//go:build !arm64 && !amd64

package p112

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p111"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn49(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, k, q, J, al, am, an, ao, ap, y, z, aq, K, L int64
	var i, h, N, O, P, l, ar, r, as, at, A, B, au, av, Q, n int32
	var aw, ax, R, o, ay, f, az, aA, aB, aC, aD, aE, p, S, T, aF int32
	var aG, e, aH, c, j, U, s, V, aI, aJ, aK, W, t, u, aL, aM int32
	var aN, v, aO, aP, C, aQ, aR, X, aS, aT, aU, Y, D, Z, E, aV int32
	var aW, aX, aY, aZ, F, G, H, a0, aa, a1, a2, a3, ab, g, d, a4 int32
	var a5, a6, a7, a8, ac, ad, a9, ae, af, ba, w, bb, ag, bc, ah, bd int32
	var be, I, ai, aj, ak, bf, bg int32
	_, _, _, _, _, _ = ao, aw, ay, aV, aW, bb
	x = 0
	i = m.G0
	h = i + -64
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = l0
	N = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = N
	O = l0
	P = N
	k = x
	q = x
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(P) <= uint32(O) {
		goto b
	}
	l = i + -16
	ar = m.G0
	r = ar - 16
	m.G0 = r
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(at) <= uint32(as) {
		B = 0
		goto c
	}
	m.StepsLeft = b - 1
	A = Fn33(m, l, r+8)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		B = A
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(r)+8))
	al = int64(uint64(J) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(l)+8)) = uint32(al)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = base.I32_wrap_i64(J) & 7
	B = A
c:
	m.G0 = r + 16
	if B == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)+56))
	switch au - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	f = i + -16
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch az {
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
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = aE
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	S = p
l:
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(T) < uint32(S) {
		goto m
	}
n:
	y = k
	z = q
d:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+48))
	O = aG
	P = aF
	k = y
	q = z
	goto e
o:
	e = i + -28
	aH = m.G0
	c = aH - 48
	m.G0 = c
	j = base.I32_wrap_i64(q)
	U = 0
	if base.B2i32(j == U)|base.B2i32(k == 0) == U {
		goto p
	}
q:
	V = 8393747
	m.StepsLeft = b - 1
	aI = Fn1018(m, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, e, V, aI)
	a = m.M
	b = m.StepsLeft
r:
	m.G0 = c + 48
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 0
	g = i + -40
	d = i + -52
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if ab <= a4 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn618(m, d, a6, a7)
	a = m.M
	b = m.StepsLeft
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if ac < 0 {
		goto u
	}
	ad = ac
v:
	if ad != 0 {
		goto w
	}
x:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if bd < 0 {
		goto y
	}
z:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ai == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	K = base.I64_extend_i32_u(ai) | base.I64_extend_i32_u(I)<<32
B:
	L = K
C:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if ak != 0 {
		goto D
	}
E:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if bf < 0 {
		goto F
	}
G:
	m.G0 = h - -64
	m.StepsLeft = b
	return L
b:
	goto o
g:
	ax = m.G0
	R = 16
	o = ax - R
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	m.StepsLeft = b - 1
	ay = Fn33(m, i+-16, o+8)
	a = m.M
	b = m.StepsLeft
	an = *(*int64)(unsafe.Add(a, uint32(o)+8))
	m.G0 = o + R
	y = an
	z = q
	goto d
f:
	av = m.G0
	Q = 16
	n = av - Q
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	m.StepsLeft = b - 1
	aw = Fn33(m, i+-16, n+8)
	a = m.M
	b = m.StepsLeft
	am = *(*int64)(unsafe.Add(a, uint32(n)+8))
	m.G0 = n + Q
	y = k
	z = am
	goto d
k:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	p = aD + 4
	goto a
j:
	m.StepsLeft = b - 1
	ap = Fn28(m, f)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	p = aC + base.I32_wrap_i64(ap)
	goto a
i:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	p = aB + 8
	goto a
h:
	m.StepsLeft = b - 1
	ao = Fn28(m, f)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	S = aA
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	goto n
H:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aK
	W = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = W
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c + 36
	t = c + 28
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	aL = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(W)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	v = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(v)+792))
	*(*int32)(unsafe.Add(a, uint32(v)+792)) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = v
	aP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+84)) = aP
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C + 52
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+52))
	*(*int32)(unsafe.Add(a, uint32(C)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	X = c + 16
	m.StepsLeft = b - 1
	aS = Fn105(m, aR, k, X)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn90(m, aX, X, e)
	a = m.M
	b = m.StepsLeft
J:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+88))
	H = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = H
	if H != 0 {
		goto K
	}
	aa = 0
L:
	*(*int32)(unsafe.Add(a, uint32(F)+84)) = aa
	if G != 0 {
		goto M
	}
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	goto r
p:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s != 0 {
		goto H
	}
	goto q
I:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	aU = m.G0
	Y = 16
	D = aU - Y
	m.G0 = D
	m.StepsLeft = b - 1
	Z = Fn40(m, e, 8627935)
	a = m.M
	b = m.StepsLeft
	E = D + 4
	m.StepsLeft = b - 1
	Fn84(m, E, aT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn96(m, E, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aV = Fn610(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aW = Fn612(m, Z, 8393828)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + Y
	goto J
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aa = a0
	goto L
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+792))
	*(*int32)(unsafe.Add(a, uint32(G)+792)) = a1 - 1
	goto N
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a5
	aq = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aq
	goto t
u:
	ad = a8
	goto v
w:
	m.StepsLeft = b - 1
	Fn34(m, g, 1, 2)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if ae < 0 {
		goto O
	}
	af = ae
P:
	m.StepsLeft = b - 1
	Fn35(m, g, base.I64_extend_i32_u(af))
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	bb = base.B2i32(w < 0)
	if w < 0 {
		goto Q
	}
	ag = d
R:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w < 0 {
		goto S
	}
	ah = w
T:
	m.StepsLeft = b - 1
	Fn46(m, g, ag, ah)
	a = m.M
	b = m.StepsLeft
	goto x
O:
	af = a9
	goto P
Q:
	ag = ba
	goto R
S:
	ah = bc
	goto T
y:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn1062(m, be)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	if I == 0 {
		K = 0
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	L = 0
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto E
F:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
	goto G
}
func Fn222(m *base.Module, l0 int32, l1 int64) {
	d := m.M
	var s, e, t, u, v, w, a, f, P, Q int64
	var x, y, z, A, B, C, D, E, R, F, g, h, i, b, j, k int32
	var G, H, I, l, n, S, c, J, K, o, L, N, O, p, q, r int32
	s = l1 - 1
	e = 146097
	t = base.I64_div_s(s, e)
	u = s - t*e
	v = u >> 63
	w = v&e + u
	x = base.I32_wrap_i64(w)
	y = 36524
	z = base.I32_div_u_s(x, y)
	A = x - z*y
	B = 65535
	C = 1461
	D = base.I32_div_u_s(A&B, C)
	E = (A - D*C) & B
	R = base.I32_div_u_s(E, int32(365))
	a = (v+t)*400 + base.I64_extend_i32_u(z*100) + base.I64_extend_i32_u(D<<2) + base.I64_extend_i32_u(R) + base.I64_extend_i32_u(base.B2i32(uint32(E) < 1460)&base.B2i32(uint64(w) < 146096))
	if a < -2147483648 {
		goto d
	}
	g = 1
	if 2147483647 < a {
		p = g
		q = g
		r = g
		goto a
	}
	f = a + 2147483999
	P = base.I64_div_u_s(f, int64(100))
	Q = base.I64_div_u_s(f, int64(400))
	h = base.I32_wrap_i64(l1 + a*-365 + P - (Q + int64(uint64(f)>>2)) - 49357)
	i = h & 65535
	b = base.I32_wrap_i64(a)
	j = b & 3
	k = b & 15
	G = base.I32_rem_s(b, int32(25))
	if G != 0 {
		goto e
	}
	H = k
f:
	if H != 0 {
		goto g
	}
	I = 60
h:
	if uint32(I) <= uint32(i) {
		goto i
	}
	S = base.I32_div_u_s((h*12+361)&65533, int32(367))
	c = S
b:
	if c&255 != 1 {
		goto j
	}
	J = 0
k:
	N = c
	O = J
l:
	*(*uint8)(unsafe.Add(d, uint32(l0)+8)) = uint8(N)
	*(*int32)(unsafe.Add(d, uint32(l0)+4)) = b
	p = 9
	q = h - O
	r = 0
a:
	*(*uint8)(unsafe.Add(d, uint32(l0))) = uint8(r)
	*(*uint8)(unsafe.Add(d, uint32(l0+p))) = uint8(q)
	return
d:
	F = 1
	p = F
	q = 0
	r = F
	goto a
c:
	if K != 0 {
		goto m
	}
	L = 60
n:
	N = o
	O = int32(uint32(o&255*979+2094233)>>5) + L
	goto l
e:
	H = j
	goto f
g:
	I = 59
	goto h
i:
	if G == 0 {
		goto o
	}
	n = base.I32_div_u_s((i+base.B2i32(j != 0))*12+373, int32(367))
	if 2 < uint32(n&255) {
		K = j
		o = n
		goto c
	}
	c = n
	goto b
o:
	l = base.I32_div_u_s((i+base.B2i32(k != 0))*12+373, int32(367))
	if uint32(l&255) < 3 {
		c = l
		goto b
	}
	K = k
	o = l
	goto c
j:
	J = 31
	goto k
m:
	L = 59
	goto n
}
func Fn258(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, h, q, c, e, i, j, k, u, r, f, v, w, G, x, l int32
	var H, I, s, y, z, J, A, n, K, L, t, N, g, B, C, D int32
	var O, d, o, E, p int32
	F = m.G0
	h = F - 16
	m.G0 = h
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 10 < uint32(c) {
		goto g
	}
	e = c
h:
	if e == -1 {
		goto e
	}
	if e != 0 {
		goto i
	}
	i = 0
j:
	if i == -1 {
		goto e
	}
	j = i + 1
	if uint32(j) < uint32(e) {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 10
	if uint32(c) <= uint32(u) {
		goto l
	}
	r = c
m:
	if 10 <= uint32(i) {
		goto n
	}
	if 11 <= uint32(c) {
		goto o
	}
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto c
f:
	E = c << 3
	if E == 0 {
		p = o
		goto a
	}
	base.MemoryCopy(m, o, l0, E)
	p = o
	goto a
o:
	B = q << 3
	if B != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = q
	C = r << 3
	if base.B2i32(536870911 < uint32(c))|base.B2i32(2147483645 <= uint32(C)) == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	D = 8
	O = m.G0
	d = O - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 25338922
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 22688760
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h + D
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+D) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d) | 163208757248
	m.StepsLeft = b - 1
	Fn197(m, 8389312, d+16, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn197(m, 25336048, 65, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = m.G0
	g = N - 16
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
g:
	e = q
	goto h
i:
	i = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(e)) % 32))
	goto j
l:
	r = u
	goto m
n:
	if c == j {
		goto c
	}
	if 536870910 < uint32(i) {
		goto d
	}
	f = j << 3
	if 2147483644 < uint32(f) {
		goto d
	}
	if uint32(c) < 11 {
		goto s
	}
	if 536870911 < uint32(c) {
		goto d
	}
	if uint32(r<<3) < 2147483645 {
		goto t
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
	Fn193(m, 4, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	z = 0
	J = m.G0
	A = 16
	n = J - A
	m.G0 = n
	m.StepsLeft = b - 1
	K = Fn1066(m, n+12, 4, z)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.G0 = n + A
	if K != 0 {
		goto v
	}
	t = L
w:
	if t != 0 {
		o = t
		goto f
	}
	goto b
t:
	if f == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	y = Fn1064(m, k, f)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto b
	}
	p = y
	goto a
s:
	if f == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	v = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto b
	}
	o = v
	goto f
x:
	w = 0
	G = m.G0
	x = 16
	l = G - x
	m.G0 = l
	m.StepsLeft = b - 1
	H = Fn1066(m, l+12, 4, w)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.G0 = l + x
	if H != 0 {
		goto y
	}
	s = I
z:
	if s == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	p = s
	goto a
y:
	s = w
	goto z
v:
	t = z
	goto w
p:
	base.MemoryCopy(m, l0, k, B)
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn261(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, h, q, c, e, i, j, k, u, r, f, v, w, G, x, l int32
	var H, I, s, y, z, J, A, n, K, L, t, N, g, B, C, D int32
	var O, d, o, E, p int32
	F = m.G0
	h = F - 16
	m.G0 = h
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if 8 < uint32(c) {
		goto g
	}
	e = c
h:
	if e == -1 {
		goto e
	}
	if e != 0 {
		goto i
	}
	i = 0
j:
	if i == -1 {
		goto e
	}
	j = i + 1
	if uint32(j) < uint32(e) {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 8
	if uint32(c) <= uint32(u) {
		goto l
	}
	r = c
m:
	if 8 <= uint32(i) {
		goto n
	}
	if 9 <= uint32(c) {
		goto o
	}
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto c
f:
	E = c << 3
	if E == 0 {
		p = o
		goto a
	}
	base.MemoryCopy(m, o, l0, E)
	p = o
	goto a
o:
	B = q << 3
	if B != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	C = r << 3
	if base.B2i32(536870911 < uint32(c))|base.B2i32(2147483641 <= uint32(C)) == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	D = 8
	O = m.G0
	d = O - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 25338922
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 22688760
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h + D
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+D) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d) | 163208757248
	m.StepsLeft = b - 1
	Fn197(m, 8389312, d+16, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn197(m, 25336048, 65, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = m.G0
	g = N - 16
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
g:
	e = q
	goto h
i:
	i = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(e)) % 32))
	goto j
l:
	r = u
	goto m
n:
	if c == j {
		goto c
	}
	if 536870910 < uint32(i) {
		goto d
	}
	f = j << 3
	if 2147483640 < uint32(f) {
		goto d
	}
	if uint32(c) < 9 {
		goto s
	}
	if 536870911 < uint32(c) {
		goto d
	}
	if uint32(r<<3) < 2147483641 {
		goto t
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
	Fn193(m, 8, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	z = 0
	J = m.G0
	A = 16
	n = J - A
	m.G0 = n
	m.StepsLeft = b - 1
	K = Fn1066(m, n+12, 8, z)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.G0 = n + A
	if K != 0 {
		goto v
	}
	t = L
w:
	if t != 0 {
		o = t
		goto f
	}
	goto b
t:
	if f == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	y = Fn1064(m, k, f)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto b
	}
	p = y
	goto a
s:
	if f == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	v = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto b
	}
	o = v
	goto f
x:
	w = 0
	G = m.G0
	x = 16
	l = G - x
	m.G0 = l
	m.StepsLeft = b - 1
	H = Fn1066(m, l+12, 8, w)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.G0 = l + x
	if H != 0 {
		goto y
	}
	s = I
z:
	if s == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	p = s
	goto a
y:
	s = w
	goto z
v:
	t = z
	goto w
p:
	base.MemoryCopy(m, l0, k, B)
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn304(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aB, c, N, aC, e, O, i, j, n, P, Q, R, o, S, T, U int32
	var V, W, aD, aE, X, g, p, Y, Z, aa, ab, aF, q, r, ac, ad int32
	var ae, aG, s, aH, aI, t, u, aJ, v, af, aK, aL, w, x, aM, y int32
	var ag, aN, aO, aP, aQ, aR, z, ah, aS, f, ai, k, l, A, aj, ak int32
	var al, B, am, an, ao, ap, aq, aT, aU, ar, h, C, as, at, au, av int32
	var aV, D, E, aw, ax, ay, aW, F, aX, aY, G, H, aZ, I, az, a0 int32
	var a1, J, K, a2, L, aA, a3, d int32
	aB = m.G0
	c = aB - 16
	m.G0 = c
	N = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if N&33554432 == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = 9
	u = aI
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(u&15)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(b, uint32(t+c+6))) = uint8(aJ)
	v = t - 1
	af = int32(uint32(u) >> 4)
	if af != 0 {
		t = v
		u = af
		goto d
	}
	m.StepsLeft = a - 1
	aK = Fn255(m, l1, 25338920, 2, v+c+7, 9-v)
	b = m.M
	a = m.StepsLeft
	if aK == 0 {
		goto b
	}
	d = 1
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	aO = *(*int32)(unsafe.Add(b, uint32(l1)))
	aP = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(b, uint32(aP)+12))
	m.StepsLeft = a - 1
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, aO, 21521896, 2)
	b = m.M
	a = m.StepsLeft
	if aR != 0 {
		d = 1
		goto a
	}
	z = l0 + 4
	ah = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if ah&33554432 == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(b, uint32(z)))
	G = 9
	H = aY
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(H&15)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(b, uint32(G+c+6))) = uint8(aZ)
	I = G - 1
	az = int32(uint32(H) >> 4)
	if az != 0 {
		G = I
		H = az
		goto f
	}
	m.StepsLeft = a - 1
	a0 = Fn255(m, l1, 25338920, 2, I+c+7, 9-I)
	b = m.M
	a = m.StepsLeft
	d = a0
	goto a
g:
	aL = *(*int32)(unsafe.Add(b, uint32(l0)))
	w = 9
	x = aL
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(x&15)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(b, uint32(w+c+6))) = uint8(aM)
	y = w - 1
	ag = int32(uint32(x) >> 4)
	if ag != 0 {
		w = y
		x = ag
		goto h
	}
	m.StepsLeft = a - 1
	aN = Fn255(m, l1, 25338920, 2, y+c+7, 9-y)
	b = m.M
	a = m.StepsLeft
	if aN == 0 {
		goto b
	}
	d = 1
	goto a
c:
	if N&67108864 != 0 {
		goto g
	}
	aC = m.G0
	e = aC - 16
	m.G0 = e
	O = 10
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1000 <= uint32(i) {
		goto i
	}
	g = i
	p = O
j:
	if 9 < uint32(g) {
		goto k
	}
	q = g
	r = p
l:
	if q != 0 {
		goto m
	}
	ac = i
n:
	if ac == 0 {
		goto o
	}
	s = r
p:
	m.StepsLeft = a - 1
	aH = Fn255(m, l1, 1, 0, e+6+s, 10-s)
	b = m.M
	a = m.StepsLeft
	m.G0 = e + 16
	if aH == 0 {
		goto b
	}
	d = 1
	goto a
i:
	j = i
	n = O
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = e + 6 + n
	Q = 4
	R = 10000
	o = base.I32_div_u_s(j, R)
	S = j - o*R
	T = 65535
	U = 100
	V = base.I32_div_u_s(S&T, U)
	W = 1
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(V<<(uint(W)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(b, uint32(P-Q))) = uint16(aD)
	aE = int32(*(*uint16)(unsafe.Add(b, uint32((S-V*U)&T<<(uint(W)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(b, uint32(P-2))) = uint16(aE)
	X = n - Q
	if 9999999 < uint32(j) {
		j = o
		n = X
		goto q
	}
	g = o
	p = X
	goto j
k:
	Y = p - 2
	Z = 65535
	aa = 100
	ab = base.I32_div_u_s(g&Z, aa)
	aF = int32(*(*uint16)(unsafe.Add(b, uint32((g-ab*aa)&Z<<1)+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(b, uint32(Y+(e+6)))) = uint16(aF)
	q = ab
	r = Y
	goto l
m:
	ac = 0
	goto n
o:
	ad = 1
	ae = r - ad
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(q<<(uint(ad)%32))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(b, uint32(ae+(e+6)))) = uint8(aG)
	s = ae
	goto p
r:
	a1 = *(*int32)(unsafe.Add(b, uint32(z)))
	J = 9
	K = a1
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(K&15)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(b, uint32(J+c+6))) = uint8(a2)
	L = J - 1
	aA = int32(uint32(K) >> 4)
	if aA != 0 {
		J = L
		K = aA
		goto s
	}
	m.StepsLeft = a - 1
	a3 = Fn255(m, l1, 25338920, 2, L+c+7, 9-L)
	b = m.M
	a = m.StepsLeft
	d = a3
	goto a
e:
	if ah&67108864 != 0 {
		goto r
	}
	aS = m.G0
	f = aS - 16
	m.G0 = f
	ai = 10
	k = *(*int32)(unsafe.Add(b, uint32(z)))
	if 1000 <= uint32(k) {
		goto t
	}
	h = k
	C = ai
u:
	if 9 < uint32(h) {
		goto v
	}
	D = h
	E = C
w:
	if D != 0 {
		goto x
	}
	aw = k
y:
	if aw == 0 {
		goto z
	}
	F = E
A:
	m.StepsLeft = a - 1
	aX = Fn255(m, l1, 1, 0, f+6+F, 10-F)
	b = m.M
	a = m.StepsLeft
	m.G0 = f + 16
	d = aX
	goto a
t:
	l = k
	A = ai
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = f + 6 + A
	ak = 4
	al = 10000
	B = base.I32_div_u_s(l, al)
	am = l - B*al
	an = 65535
	ao = 100
	ap = base.I32_div_u_s(am&an, ao)
	aq = 1
	aT = int32(*(*uint16)(unsafe.Add(b, uint32(ap<<(uint(aq)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(b, uint32(aj-ak))) = uint16(aT)
	aU = int32(*(*uint16)(unsafe.Add(b, uint32((am-ap*ao)&an<<(uint(aq)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(b, uint32(aj-2))) = uint16(aU)
	ar = A - ak
	if 9999999 < uint32(l) {
		l = B
		A = ar
		goto B
	}
	h = B
	C = ar
	goto u
v:
	as = C - 2
	at = 65535
	au = 100
	av = base.I32_div_u_s(h&at, au)
	aV = int32(*(*uint16)(unsafe.Add(b, uint32((h-av*au)&at<<1)+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(b, uint32(as+(f+6)))) = uint16(aV)
	D = av
	E = as
	goto w
x:
	aw = 0
	goto y
z:
	ax = 1
	ay = E - ax
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(D<<(uint(ax)%32))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(b, uint32(ay+(f+6)))) = uint8(aW)
	F = ay
	goto A
}
func Fn345(m *base.Module, l0 int32, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, c, e, r, i, s, f, t, d, u, j, k, l, g, v, w int32
	var x, y, z, h, A, B, C, W int32
	var D, X, n, o, E, F, Y, G, H, p, I, J, K, Z, L, N int64
	var O, P, Q, R, q, S, T, U int64
	V = m.G0
	c = V - 16
	m.G0 = c
	D = -2147483648
	X = base.I64_div_s(l1*30-6810450, int64(10631))
	n = base.I64_extend_i32_u(base.B2i32(227014 < l1)) + X
	if n <= D {
		o = D
	} else {
		o = n
	}
	if 2147483647 <= o {
		E = 2147483647
	} else {
		E = o
	}
	m.StepsLeft = a - 1
	Fn334(m, c+8, base.I32_wrap_i64(E))
	b = m.M
	a = m.StepsLeft
	e = int32(*(*uint16)(unsafe.Add(b, uint32(c)+12)))
	r = e & 4096
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	F = 10631
	Y = base.I64_div_s(base.I64_extend_i32_s(i)*F-F, int64(30))
	G = Y + 227015
	H = G + base.I64_extend_i32_u(base.I32_popcnt(e&4095)+348)
	p = base.I64_extend_i32_u(int32(uint32(e) >> 13))
	I = 0 - p
	if r != 0 {
		J = I
	} else {
		J = p
	}
	if base.B2i32(2147483646 < n)|base.B2i32(l1 < H+J) == 0 {
		m.StepsLeft = a - 1
		Fn334(m, c, i+1)
		b = m.M
		a = m.StepsLeft
		s = *(*int32)(unsafe.Add(b, uint32(c)))
		K = 10631
		Z = base.I64_div_s(base.I64_extend_i32_s(s)*K-K, int64(30))
		L = Z + 227015
		f = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
		N = base.I64_extend_i32_u(int32(uint32(f) >> 13))
		O = N
		P = L
		Q = L + base.I64_extend_i32_u(base.I32_popcnt(f&4095)+348)
		R = 0 - N
		t = f & 4096
		d = f
		u = s
	} else {
		O = p
		P = G
		Q = H
		R = I
		t = r
		d = e
		u = i
	}
	if t != 0 {
		q = R
	} else {
		q = O
	}
	S = Q + q
	if l1 < S {
		T = l1
	} else {
		T = S
	}
	U = q + P
	if U <= l1 {
		j = base.I32_wrap_i64(T - U)
	} else {
		j = 0
	}
	k = j & 65535
	l = base.I32_div_u_s(k, int32(30))
	g = l + 1
	v = base.I32_popcnt(d&int32(int64(int32(-1)<<(uint(g&15)%32))^int64(int32(-1)))) + g&255*29
	if uint32(k) < uint32(v) {
		w = -1
		B = g
		C = base.I32_popcnt(d&int32(int64(w<<(uint(l&15)%32))^int64(w))) + l*29
	} else {
		x = g
		y = v
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			z = -1
			h = x + 1
			A = base.I32_popcnt(d&int32(int64(z<<(uint(h&15)%32))^int64(z))) + h&255*29
			if uint32(A) <= uint32(k) {
				x = h
				y = A
				continue
			}
			break
			break
		}
		B = h
		C = y
	}
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(B)
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	W = j - C + 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+9)) = uint8(W)
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn398(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, h, q, c, e, i, j, k, u, r, f, v, w, G, x, l int32
	var H, I, s, y, z, J, A, n, K, L, t, N, g, B, C, D int32
	var O, d, o, E, p int32
	F = m.G0
	h = F - 16
	m.G0 = h
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if 6 < uint32(c) {
		goto g
	}
	e = c
h:
	if e == -1 {
		goto e
	}
	if e != 0 {
		goto i
	}
	i = 0
j:
	if i == -1 {
		goto e
	}
	j = i + 1
	if uint32(j) < uint32(e) {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 6
	if uint32(c) <= uint32(u) {
		goto l
	}
	r = c
m:
	if 6 <= uint32(i) {
		goto n
	}
	if 7 <= uint32(c) {
		goto o
	}
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto c
f:
	E = c << 3
	if E == 0 {
		p = o
		goto a
	}
	base.MemoryCopy(m, o, l0, E)
	p = o
	goto a
o:
	B = q << 3
	if B != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = q
	C = r << 3
	if base.B2i32(536870911 < uint32(c))|base.B2i32(2147483641 <= uint32(C)) == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	D = 8
	O = m.G0
	d = O - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 25338922
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 22688760
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h + D
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+D) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d) | 163208757248
	m.StepsLeft = b - 1
	Fn197(m, 8389312, d+16, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn197(m, 25336048, 65, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = m.G0
	g = N - 16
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
g:
	e = q
	goto h
i:
	i = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(e)) % 32))
	goto j
l:
	r = u
	goto m
n:
	if c == j {
		goto c
	}
	if 536870910 < uint32(i) {
		goto d
	}
	f = j << 3
	if 2147483640 < uint32(f) {
		goto d
	}
	if uint32(c) < 7 {
		goto s
	}
	if 536870911 < uint32(c) {
		goto d
	}
	if uint32(r<<3) < 2147483641 {
		goto t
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
	Fn193(m, 8, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	z = 0
	J = m.G0
	A = 16
	n = J - A
	m.G0 = n
	m.StepsLeft = b - 1
	K = Fn1066(m, n+12, 8, z)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.G0 = n + A
	if K != 0 {
		goto v
	}
	t = L
w:
	if t != 0 {
		o = t
		goto f
	}
	goto b
t:
	if f == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	y = Fn1064(m, k, f)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto b
	}
	p = y
	goto a
s:
	if f == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	v = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto b
	}
	o = v
	goto f
x:
	w = 0
	G = m.G0
	x = 16
	l = G - x
	m.G0 = l
	m.StepsLeft = b - 1
	H = Fn1066(m, l+12, 8, w)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.G0 = l + x
	if H != 0 {
		goto y
	}
	s = I
z:
	if s == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	p = s
	goto a
y:
	s = w
	goto z
v:
	t = z
	goto w
p:
	base.MemoryCopy(m, l0, k, B)
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn401(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, h, p, c, e, u, q, i, j, v, r, f, w, x, H, y int32
	var k, I, J, s, z, A, K, B, l, L, N, t, O, g, C, D int32
	var E, P, d, n, F, o int32
	G = m.G0
	h = G - 16
	m.G0 = h
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint32(c) {
		goto g
	}
	e = c
h:
	if e == -1 {
		goto e
	}
	u = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(e)) % 32))
	if e != 0 {
		goto i
	}
	q = 0
j:
	if q == -1 {
		goto e
	}
	i = q + 1
	if uint32(i) < uint32(e) {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 1
	if uint32(c) <= uint32(v) {
		goto l
	}
	r = c
m:
	if e != 0 {
		goto n
	}
	if 2 <= uint32(c) {
		goto o
	}
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto c
f:
	F = c << 2
	if F == 0 {
		o = n
		goto a
	}
	base.MemoryCopy(m, n, l0, F)
	o = n
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	C = p << 2
	if C != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	D = r << 2
	if base.B2i32(1073741823 < uint32(c))|base.B2i32(2147483645 <= uint32(D)) == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	E = 8
	P = m.G0
	d = P - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 25338922
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 22688760
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h + E
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+E) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d) | 163208757248
	m.StepsLeft = b - 1
	Fn197(m, 8389312, d+16, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn197(m, 25336048, 65, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = m.G0
	g = O - 16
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
g:
	e = p
	goto h
i:
	q = u
	goto j
l:
	r = v
	goto m
n:
	if c == i {
		goto c
	}
	if 1073741822 < uint32(u) {
		goto d
	}
	f = i << 2
	if 2147483644 < uint32(f) {
		goto d
	}
	if uint32(c) < 2 {
		goto s
	}
	if 1073741823 < uint32(c) {
		goto d
	}
	if uint32(r<<2) < 2147483645 {
		goto t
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
	Fn193(m, 4, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	A = 0
	K = m.G0
	B = 16
	l = K - B
	m.G0 = l
	m.StepsLeft = b - 1
	L = Fn1066(m, l+12, 4, A)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.G0 = l + B
	if L != 0 {
		goto v
	}
	t = N
w:
	if t != 0 {
		n = t
		goto f
	}
	goto b
t:
	if f == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	z = Fn1064(m, j, f)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto b
	}
	o = z
	goto a
s:
	if f == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	w = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto b
	}
	n = w
	goto f
x:
	x = 0
	H = m.G0
	y = 16
	k = H - y
	m.G0 = k
	m.StepsLeft = b - 1
	I = Fn1066(m, k+12, 4, x)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.G0 = k + y
	if I != 0 {
		goto y
	}
	s = J
z:
	if s == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	o = s
	goto a
y:
	s = x
	goto z
v:
	t = A
	goto w
p:
	base.MemoryCopy(m, l0, j, C)
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn405(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, g, al, h, am, x, i, r, E, F, c, an, j, ao, ap, G int32
	var aq, H, I, y, ar, k, J, as, at, au, av, K, l, L, z, aw int32
	var N, ax, O, ay, P, az, aA, aB, aC, Q, R, aD, aE, s, n, S int32
	var T, o, aF, A, U, V, aG, W, aH, p, B, d, e, q, t, u int32
	var X, C, f, Y, Z, aa, ab, ac, ad, ae, v, af, w, aI, aJ, D int32
	var ag, ah, ai, aK, aj int32
	_, _ = am, aF
	ak = m.G0
	g = ak - 16
	m.G0 = g
	al = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	am = base.B2i32(10 < uint32(h))
	if 10 < uint32(h) {
		goto i
	}
	x = h
j:
	if x != 0 {
		goto k
	}
	aj = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	m.G0 = g + 16
	m.StepsLeft = b
	return
i:
	x = al
	goto j
k:
	i = l1 + 120
	r = l1 + 196
	if 10 < uint32(h) {
		goto m
	}
	E = r
n:
	F = x - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	c = l1 + 116
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 10 < uint32(h) {
		goto o
	}
	j = c
p:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	G = F << 3
	if G != 0 {
		goto q
	}
r:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 10 < uint32(H) {
		goto s
	}
	I = H
t:
	if I != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if y == ar {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = y + 2
	k = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if uint32((k - -8192)&65535) <= 63487 {
		goto u
	}
	K = g + 8
	l = l1 + 88
	L = k & 65535
	if 56319 < uint32(L) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if z == aw {
		goto d
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if N&64512 != 56320 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 2
	ax = *(*int32)(unsafe.Add(a, uint32(l)+8))
	O = L<<10 + N - 56613888
	m.StepsLeft = b - 1
	ay = Fn256(m, ax, O)
	a = m.M
	b = m.StepsLeft
	Q = O
	R = ay
v:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(K))) = Q
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = aD
	n = aE
w:
	if s == 1114112 {
		goto c
	}
	if n&1073741312 == 55296 {
		goto x
	}
	S = 0
y:
	if n&1073741568 == 55552 {
		goto z
	}
	T = S | s
A:
	o = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = base.B2i32(10 < uint32(o))
	if 10 < uint32(o) {
		goto B
	}
	A = r
C:
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 10 < uint32(o) {
		goto D
	}
	V = 10
E:
	if U != V {
		goto F
	}
	aH = m.G0
	p = aH - 16
	m.G0 = p
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 10 < uint32(d) {
		goto G
	}
	e = d
H:
	if e == -1 {
		goto g
	}
	if e != 0 {
		goto I
	}
	q = 0
J:
	if q == -1 {
		goto g
	}
	t = q + 1
	if uint32(t) < uint32(e) {
		goto K
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	X = 10
	if uint32(d) <= uint32(X) {
		goto L
	}
	C = d
M:
	if 10 <= uint32(q) {
		goto N
	}
	if 11 <= uint32(d) {
		goto O
	}
e:
	m.G0 = p + 16
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	D = i
	ag = aI
	ah = aJ
P:
	ai = ah + ag<<3
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ai))) = T
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aK + 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao
	aj = 1
	goto l
m:
	E = i
	goto n
o:
	j = an
	goto p
q:
	base.MemoryCopy(m, j, j+8, G)
	goto r
s:
	I = aq
	goto t
u:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	as = *(*int32)(unsafe.Add(a, uint32(J)+16))
	at = *(*int32)(unsafe.Add(a, uint32(J)+4))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at+int32(uint32(k)>>5)&2046))))
	av = *(*int32)(unsafe.Add(a, uint32(as+(au+k&63)<<2)))
	s = k
	n = av
	goto w
d:
	P = *(*int32)(unsafe.Add(a, uint32(l)+8))
	az = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az)+2046)))
	aB = *(*int32)(unsafe.Add(a, uint32(P)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(aA<<2+aB+244)))
	Q = 65533
	R = aC
	goto v
x:
	S = n << 24
	goto y
z:
	T = s | -16777216
	goto A
B:
	A = i
	goto C
D:
	V = o
	goto E
F:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 10 < uint32(o) {
		goto Q
	}
	W = c
R:
	D = A
	ag = U
	ah = W
	goto P
Q:
	W = aG
	goto R
a:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	goto e
h:
	af = d << 3
	if af == 0 {
		w = v
		goto a
	}
	base.MemoryCopy(m, v, c, af)
	w = v
	goto a
O:
	ad = B << 3
	if ad != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = B
	ae = C << 3
	if base.B2i32(536870911 < uint32(d))|base.B2i32(2147483645 <= uint32(ae)) == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, p+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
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
G:
	e = B
	goto H
I:
	q = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(e)) % 32))
	goto J
L:
	C = X
	goto M
N:
	if d == t {
		goto e
	}
	if 536870910 < uint32(q) {
		goto f
	}
	f = t << 3
	if 2147483644 < uint32(f) {
		goto f
	}
	if uint32(d) < 11 {
		goto V
	}
	if 536870911 < uint32(d) {
		goto f
	}
	if uint32(C<<3) < 2147483645 {
		goto W
	}
f:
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
X:
	m.StepsLeft = b - 1
	ac = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		v = ac
		goto h
	}
	goto b
W:
	if f == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	ab = Fn1064(m, u, f)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto b
	}
	w = ab
	goto a
V:
	if f == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Y = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto b
	}
	v = Y
	goto h
Y:
	Z = 0
	m.StepsLeft = b - 1
	aa = Fn10868(m, 4, Z)
	a = m.M
	b = m.StepsLeft
	if aa == Z {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	w = aa
	goto a
S:
	base.MemoryCopy(m, c, u, ad)
	goto T
U:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto e
}
func Fn489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	e := m.StepsLeft
	a := m.M
	var d, X, Y, Z, aa, j, ab, ac, p, ad, A, B, h, i, ae, C int32
	var q, D, E, F, G, af, H, r, I, J, s, ag, ah, K, f, L int32
	var ai, g, aj, t, k, N, ak, u, v, w, O, P, Q, R, l, al int32
	var S, x, am, n, y, o, z, an, ao, T, ap, aq, U, V, W, b int32
	var c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < 65536 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(l2) < uint32(ac) {
		goto e
	}
	f = j - 2
b:
	if uint32(f) < uint32(j) {
		goto f
	}
	L = d + 44
g:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	g = ai
h:
	if uint32(g&65535) <= 54950 {
		goto i
	}
	W = l3 - 4449
	if uint32(W) < 21 {
		goto j
	}
	b = l1
	c = 1114112
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	m.StepsLeft = e
	return
d:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y+int32(uint32(l2)>>5)&134217726))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(X+(Z+l2&63)<<1))))
	g = aa
	goto h
c:
	f = K + l2&15
	goto b
e:
	p = j - 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if ad != 0 {
		goto k
	}
	A = 1020
l:
	B = int32(uint32(l2)>>14) + A
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(h) <= uint32(B) {
		f = p
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(i+B<<1))))
	C = ae + int32(uint32(l2)>>9)&31
	if uint32(h) <= uint32(C) {
		f = p
		goto b
	}
	q = int32(uint32(l2) >> 4)
	D = q & 31
	E = int32(*(*int16)(unsafe.Add(a, uint32(i+C<<1))))
	F = E & 65535
	if 0 <= E {
		goto m
	}
	H = j - 1
	r = F&32767 + (q&24 | int32(uint32(D)>>3))
	if uint32(h) <= uint32(r) {
		f = H
		goto b
	}
	I = q & 7
	J = I + r + 1
	if uint32(h) <= uint32(J) {
		f = H
		goto b
	}
	s = 1
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(i+J<<(uint(s)%32)))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(i+r<<(uint(s)%32)))))
	K = ag | ah<<(uint(I<<(uint(s)%32)+2)%32)&196608
	goto c
k:
	A = 64
	goto l
m:
	G = F + D
	if uint32(h) <= uint32(G) {
		f = p
		goto b
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(i+G<<1))))
	K = af
	goto c
f:
	L = ab + f<<1
	goto g
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(uint32(g)>>4) & 4095
	k = g & 15
	if uint32(t+k) <= uint32(aj) {
		goto n
	}
	l = 1114112
	if 0 <= base.I32_extend16_s(g) {
		b = l1
		c = l
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = t & 2047
	if uint32(S+k) <= uint32(al) {
		goto o
	}
	if 27 <= uint32(l3-4520) {
		b = l1
		c = l
		goto a
	}
	U = l2 + l3 - 4519
	if 55296 <= uint32(U) {
		goto p
	}
	V = U
q:
	b = 0
	c = V
	goto a
n:
	N = 2
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = k << (uint(N) % 32)
	v = ak + t<<(uint(N)%32)
r:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	w = 0
	if u == w {
		goto s
	}
	O = 4
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if l3 != P&65535 {
		u = u - O
		v = v + O
		goto r
	}
	Q = int32(uint32(P) >> 16)
	if uint32(Q^-1058816) < 4293855232 {
		goto t
	}
	R = Q
u:
	b = w
	c = R
	goto a
s:
	b = w
	c = 1114112
	goto a
t:
	R = 65533
	goto u
o:
	x = 6
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = am + S*x - x
	y = k * x
v:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	o = 0
	if y == o {
		b = o
		c = l
		goto a
	}
	z = n + 6
	an = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	T = an | ao<<16
	if T == 1114112 {
		b = o
		c = l
		goto a
	}
	if l3 != T {
		n = z
		y = y - 6
		goto v
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(z)+3)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n+11))))
	b = o
	c = ap | aq<<16
	goto a
p:
	V = 1114112
	goto q
j:
	b = 1
	c = W*28 + (g+10585)&65535 + 44032
	goto a
}
func Fn683(m *base.Module, l0 int32, l1 int32) int32 {
	var o uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, g, a7, al, a8, a9, am, c, ba, bb, d, bc, B, bd, be, bf int32
	var C, an, D, t, ao, ap, bg, bh, aq, ar, E, bi, bj, as, bk, bl int32
	var at, au, bm, bn, bo, bp, u, bq, F, br, p, av, bs, aw, ax, ay int32
	var n, az, bt, aA, bu, aB, aC, bv, e, bw, G, bx, by, bz, H, aD int32
	var I, v, aE, aF, bA, bB, aG, aH, J, bC, bD, aI, bE, bF, aJ, aK int32
	var bG, bH, bI, bJ, w, K, L, bK, bL, bM, l, f, aL, bN, x, bO int32
	var N, bP, bQ, bR, O, P, bS, bT, bU, bV, bW, bX, aM, Q, q, R int32
	var bY, aN, aO, bZ, aP, S, aQ, aR, T, U, r, h, V, b0, b1, W int32
	var b2, b3, b4, b5, b6, X, b7, b8, b9, aS, Y, Z, ca, cb, cc, y int32
	var aT, aU, s, aV, aW, aX, aY, cd, ce, aZ, cf, i, aa, cg, ch, ab int32
	var ci, cj, ck, cl, cm, ac, cn, co, cp, a0, ad, ae, cq, cr, cs, z int32
	var ct, A, af, k, ag, cu, cv, ah, ai, cw, a1, cx, a2, aj, cy, a3 int32
	var cz, ak, a4, a5, cA, j int32
	var cB int64
	_, _, _, _, _, _, _, _, _ = bo, bI, bM, bW, b6, cc, cm, cs, cx
	a6 = m.G0
	g = a6 - 32
	m.G0 = g
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if a7 == 1 {
		goto y
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	if a9 == 1 {
		goto z
	}
	aQ = 1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aR <= aQ {
		goto A
	}
	T = aR
B:
	U = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	V = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if 0 <= V {
		goto D
	}
E:
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if W != b2 {
		goto F
	}
	m.StepsLeft = b - 1
	b4 = Fn986(m, h)
	a = m.M
	b = m.StepsLeft
	y = b4
e:
	if y == -1 {
		j = r
		goto a
	}
	aT = g + 24
	*(*uint8)(unsafe.Add(a, uint32(aT+U))) = uint8(y)
	aU = U + 1
	if T != aU {
		U = aU
		goto C
	}
	s = T
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cB = *(*int64)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aX = g + 24
	aY = s + aX
	cd = *(*int32)(unsafe.Add(a, uint32(aW)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	m.StepsLeft = b - 1
	aZ = m.T0[ce].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, aW, aV, aX, aY, g+16, g+20, aT, g+12)
	a = m.M
	b = m.StepsLeft
	if aZ != 1 {
		goto H
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(cf))) = cB
	if s == 8 {
		j = r
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if 0 <= aa {
		goto I
	}
J:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ab != ci {
		goto K
	}
	m.StepsLeft = b - 1
	ck = Fn986(m, i)
	a = m.M
	b = m.StepsLeft
	z = ck
f:
	if z == -1 {
		j = r
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(z)
	s = s + 1
	goto G
a:
	m.G0 = g + 32
	m.StepsLeft = b
	return j
y:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 == 0 {
		j = al
		goto a
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = -1
	j = al
	goto a
z:
	am = -1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ba < 0 {
		goto L
	}
	bq = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(bq+52)+20))
	br = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if F == br&-1073741825 {
		goto M
	}
	p = c + 68
	av = 0
	bs = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(av), base.Ui32(F)))
	if bs == av {
		goto g
	}
	aw = 0
	ax = F | 1073741824
	ay = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(aw), base.Ui32(ax)))
	if ay == aw {
		goto g
	}
	n = ay
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n&1073741824 == 0 {
		goto O
	}
	aA = n
P:
	m.StepsLeft = b - 1
	Fn1032(m, p, 0, aA)
	a = m.M
	b = m.StepsLeft
Q:
	bu = 0
	aB = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(bu), base.Ui32(ax)))
	if aB != 0 {
		n = aB
		goto N
	}
g:
	aC = 1
R:
	bv = m.G0
	e = bv - 32
	m.G0 = e
	bw = m.G1
	G = bw + 52
	bx = *(*int32)(unsafe.Add(a, uint32(G)+92))
	by = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if by <= 0 {
		goto S
	}
T:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(G)+92)) = bz
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H == aD {
		goto U
	}
	m.StepsLeft = b - 1
	I = Fn962(m, e+28, H, aD-H)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I != -1 {
		goto V
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	if v == bA {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v + 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(bB)
W:
	m.StepsLeft = b - 1
	aH = Fn960(m, e+28, e+15, 1, e+16)
	a = m.M
	b = m.StepsLeft
	switch aH + 2 {
	case 0:
		goto i
	case 1:
		w = aH
		goto b
	default:
	}
j:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	w = bJ
b:
	*(*int32)(unsafe.Add(a, uint32(G)+92)) = bx
	m.G0 = e + 32
	if aC != 0 {
		goto X
	}
Y:
	l = w
Z:
	if l == -1 {
		j = am
		goto a
	}
	if l1 == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l
ab:
	j = l
	goto a
L:
	bb = m.G0
	d = bb - 32
	m.G0 = d
	bc = m.G1
	B = bc + 52
	bd = *(*int32)(unsafe.Add(a, uint32(B)+92))
	be = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if be <= 0 {
		goto ac
	}
ad:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(B)+92)) = bf
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C == an {
		goto ae
	}
	m.StepsLeft = b - 1
	D = Fn962(m, d+28, C, an-C)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if D != -1 {
		goto af
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	if t == bg {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t + 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(bh)
ag:
	m.StepsLeft = b - 1
	ar = Fn960(m, d+28, d+15, 1, d+16)
	a = m.M
	b = m.StepsLeft
	switch ar + 2 {
	case 0:
		goto l
	case 1:
		u = ar
		goto c
	default:
	}
m:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	u = bp
c:
	*(*int32)(unsafe.Add(a, uint32(B)+92)) = bd
	m.G0 = d + 32
	l = u
	goto Z
ac:
	m.StepsLeft = b - 1
	Fn983(m, c)
	a = m.M
	b = m.StepsLeft
	goto ad
n:
	u = -1
	goto c
k:
	m.StepsLeft = b - 1
	aq = Fn986(m, c)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aq)
	if aq < 0 {
		goto n
	}
	goto ag
ae:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	goto k
af:
	ao = 1
	if uint32(D) <= uint32(ao) {
		goto ah
	}
	ap = D
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t + ap
	goto m
ah:
	ap = ao
	goto ai
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E != bi {
		goto aj
	}
	m.StepsLeft = b - 1
	as = Fn986(m, c)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(as)
	if 0 <= as {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bk | 32
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(bl+40))) = 25
	goto n
ak:
	au = -1
	if at != au {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bm | 32
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	m.StepsLeft = b - 1
	bo = Fn994(m, bn, c)
	a = m.M
	b = m.StepsLeft
	u = au
	goto c
o:
	m.StepsLeft = b - 1
	at = Fn960(m, d+28, d+15, 1, d+16)
	a = m.M
	b = m.StepsLeft
	if at == -2 {
		goto l
	}
	goto ak
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E + 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(bj)
	goto o
M:
	aC = 0
	goto R
O:
	az = n | 1073741824
	bt = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(n), base.Ui32(az)))
	if n != bt {
		goto Q
	}
	aA = az
	goto P
S:
	m.StepsLeft = b - 1
	Fn983(m, c)
	a = m.M
	b = m.StepsLeft
	goto T
p:
	w = -1
	goto b
h:
	m.StepsLeft = b - 1
	aG = Fn986(m, c)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(aG)
	if aG < 0 {
		goto p
	}
	goto W
U:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	goto h
V:
	aE = 1
	if uint32(I) <= uint32(aE) {
		goto al
	}
	aF = I
am:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v + aF
	goto j
al:
	aF = aE
	goto am
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J != bC {
		goto an
	}
	m.StepsLeft = b - 1
	aI = Fn986(m, c)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(aI)
	if 0 <= aI {
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bE | 32
	bF = m.G1
	*(*int32)(unsafe.Add(a, uint32(bF+40))) = 25
	goto p
ao:
	aK = -1
	if aJ != aK {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bG | 32
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	m.StepsLeft = b - 1
	bI = Fn994(m, bH, c)
	a = m.M
	b = m.StepsLeft
	w = aK
	goto b
q:
	m.StepsLeft = b - 1
	aJ = Fn960(m, e+28, e+15, 1, e+16)
	a = m.M
	b = m.StepsLeft
	if aJ == -2 {
		goto i
	}
	goto ao
an:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J + 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(bD)
	goto q
X:
	K = c + 68
ap:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	bK = 0
	bL = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(K))), base.Ui32(L), base.Ui32(bK)))
	if L != bL {
		goto ap
	}
	if L&1073741824 != 0 {
		goto aq
	}
ar:
	goto Y
aq:
	bM = base.AtomicNotify(m, K, int32(0), int32(1))
	goto ar
aa:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aL = 0
	bN = m.G0
	x = bN - 16
	m.G0 = x
	bO = m.G1
	N = bO + 52
	bP = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if bQ < aL {
		goto as
	}
	m.StepsLeft = b - 1
	bR = Fn1027(m, f)
	a = m.M
	b = m.StepsLeft
	O = bR
at:
	P = 0
	bS = base.B2i32(O == P)
	bT = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if bT <= P {
		goto au
	}
av:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+120))
	*(*int32)(unsafe.Add(a, uint32(N)+92)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bV == 0 {
		goto aw
	}
	aM = aL
ax:
	Q = -1
	if base.B2i32(l == Q)|aM != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	q = Fn963(m, x+12, l)
	a = m.M
	b = m.StepsLeft
	if q < 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint32(bY+q-8) <= uint32(R) {
		goto ay
	}
r:
	if bS == 0 {
		aP = Q
		goto s
	}
	S = Q
t:
	*(*int32)(unsafe.Add(a, uint32(N)+92)) = bP
	m.G0 = x + 16
	if S != -1 {
		goto ab
	}
	j = am
	goto a
as:
	O = 0
	goto at
au:
	m.StepsLeft = b - 1
	Fn983(m, f)
	a = m.M
	b = m.StepsLeft
	goto av
aw:
	m.StepsLeft = b - 1
	bW = Fn980(m, f)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = base.B2i32(bX == 0)
	goto ax
s:
	m.StepsLeft = b - 1
	Fn1028(m, f)
	a = m.M
	b = m.StepsLeft
	S = aP
	goto t
ay:
	if uint32(l) <= 127 {
		goto az
	}
	aO = R - q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aO
	if q == 0 {
		goto u
	}
	base.MemoryCopy(m, aO, x+12, q)
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ & -17
	if O == P {
		S = l
		goto t
	}
	aP = l
	goto s
az:
	aN = R - 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aN
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(l)
	goto u
A:
	T = aQ
	goto B
v:
	b5 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(h)+68)), base.Ui32(int32(0)), base.Ui32(int32(1073741823))))
	if b5 != 0 {
		goto aA
	}
aB:
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if X != b7 {
		goto aC
	}
	m.StepsLeft = b - 1
	b9 = Fn986(m, h)
	a = m.M
	b = m.StepsLeft
	aS = b9
aD:
	Y = h + 68
aE:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	ca = 0
	cb = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(Y))), base.Ui32(Z), base.Ui32(ca)))
	if Z != cb {
		goto aE
	}
	if Z&1073741824 != 0 {
		goto aF
	}
aG:
	y = aS
	goto e
D:
	if V == 0 {
		goto v
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+52)+20))
	if b1 != V&1073741823 {
		goto v
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = W + 1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	y = b3
	goto e
aA:
	m.StepsLeft = b - 1
	b6 = Fn1027(m, h)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = X + 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aS = b8
	goto aD
aF:
	cc = base.AtomicNotify(m, Y, int32(0), int32(1))
	goto aG
w:
	if l1 == 0 {
		goto aH
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = a5
	j = a5
	goto a
aI:
	ct = int32(*(*int8)(unsafe.Add(a, uint32(g)+24)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ct
	goto w
H:
	switch aZ - 2 {
	case 0:
		j = r
		goto a
	case 1:
		goto aI
	default:
		goto w
	}
x:
	cl = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(i)+68)), base.Ui32(int32(0)), base.Ui32(int32(1073741823))))
	if cl != 0 {
		goto aJ
	}
aK:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ac != cn {
		goto aL
	}
	m.StepsLeft = b - 1
	cp = Fn986(m, i)
	a = m.M
	b = m.StepsLeft
	a0 = cp
aM:
	ad = i + 68
aN:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	cq = 0
	cr = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ad))), base.Ui32(ae), base.Ui32(cq)))
	if ae != cr {
		goto aN
	}
	if ae&1073741824 != 0 {
		goto aO
	}
aP:
	z = a0
	goto f
I:
	if aa == 0 {
		goto x
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg+52)+20))
	if ch != aa&1073741823 {
		goto x
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ab + 1
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	z = cj
	goto f
aJ:
	m.StepsLeft = b - 1
	cm = Fn1027(m, i)
	a = m.M
	b = m.StepsLeft
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ac + 1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	a0 = co
	goto aM
aO:
	cs = base.AtomicNotify(m, ad, int32(0), int32(1))
	goto aP
aQ:
	cA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	j = cA
	goto a
aH:
	A = s
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A <= 0 {
		goto aQ
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(g+23+A))))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ag = -1
	if af == ag {
		ak = ag
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if cu < 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	cv = Fn1027(m, k)
	a = m.M
	b = m.StepsLeft
	ah = cv
aT:
	ai = 0
	cw = base.B2i32(ah == ai)
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a1 == ai {
		goto aU
	}
	aj = a1
aV:
	cy = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if uint32(cy-8) < uint32(aj) {
		goto aW
	}
aX:
	if ah == ai {
		ak = ag
		goto d
	}
	m.StepsLeft = b - 1
	Fn1028(m, k)
	a = m.M
	b = m.StepsLeft
	a4 = -1
aY:
	if a4 != -1 {
		A = A - 1
		goto aR
	}
	j = r
	goto a
d:
	a4 = ak
	goto aY
aS:
	ah = 0
	goto aT
aW:
	a3 = aj - 1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a3
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(af)
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cz & -17
	if cw == 0 {
		goto aZ
	}
a0:
	ak = af & 255
	goto d
aU:
	m.StepsLeft = b - 1
	cx = Fn980(m, k)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a2 == 0 {
		goto aX
	}
	aj = a2
	goto aV
aZ:
	m.StepsLeft = b - 1
	Fn1028(m, k)
	a = m.M
	b = m.StepsLeft
	goto a0
}
func Fn843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	h := m.StepsLeft
	c := m.M
	var u, v, w, l, f, a, g, d, x, y, k, n, o, p, i, q int32
	var r, s, j, e, t, b int32
	if base.B2i32(l3-l2 < 3)|1 != 0 {
		f = l2
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(c, uint32(l2))))
	if u != 239 {
		f = l2
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(c, uint32(l2)+1)))
	if v != 187 {
		f = l2
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(c, uint32(l2)+2)))
	if w == 191 {
		goto f
	}
	l = 0
g:
	f = l2 + l
b:
	if base.B2i32(l4 == 0)|base.B2i32(uint32(l3) <= uint32(f)) != 0 {
		b = f
		goto a
	}
	a = f
	g = 0
h:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	d = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if 0 <= base.I32_extend8_s(d) {
		j = g
		e = a + 1
		goto c
	}
	if uint32(d) < 194 {
		b = a
		goto a
	}
	if uint32(d) <= 223 {
		goto i
	}
	if uint32(d) <= 239 {
		goto j
	}
	if base.B2i32(l3-a < 4)|base.B2i32(244 < uint32(d))|base.B2i32(uint32(l4-g) < 2) != 0 {
		b = a
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(c, uint32(a)+3)))
	p = int32(*(*uint8)(unsafe.Add(c, uint32(a)+2)))
	i = int32(*(*int8)(unsafe.Add(c, uint32(a)+1)))
	switch d - 240 {
	case 0:
		goto k
	default:
	case 4:
		goto l
	}
	if -65 < i {
		b = a
		goto a
	}
d:
	q = 192
	r = 128
	s = 63
	if base.B2i32(p&q != r)|base.B2i32(o&q != r)|base.B2i32(1114111 < uint32(o&s|(p<<6&4032|(d<<18&1835008|i&s<<12)))) != 0 {
		b = a
		goto a
	}
	j = g + 1
	e = a + 4
c:
	if uint32(l3) <= uint32(e) {
		b = e
		goto a
	}
	t = j + 1
	if uint32(t) < uint32(l4) {
		a = e
		g = t
		goto h
	}
	b = e
a:
	m.StepsLeft = h
	return b - l2
f:
	l = 3
	goto g
i:
	if l3-a < 2 {
		b = a
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(a)+1)))
	if x&192 != 128 {
		b = a
		goto a
	}
	j = g
	e = a + 2
	goto c
j:
	if l3-a < 3 {
		b = a
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(c, uint32(a)+2)))
	k = int32(*(*int8)(unsafe.Add(c, uint32(a)+1)))
	n = d - 224
	if n != 0 {
		goto m
	}
	if k&-32 != -96 {
		b = a
		goto a
	}
e:
	if y&192 != 128 {
		b = a
		goto a
	}
	j = g
	e = a + 3
	goto c
n:
	if -65 < k {
		b = a
		goto a
	}
	goto e
o:
	if k < -96 {
		goto e
	}
	b = a
	goto a
m:
	if n == 13 {
		goto o
	}
	goto n
l:
	if i < -112 {
		goto d
	}
	b = a
	goto a
k:
	if uint32((i+112)&255) < 48 {
		goto d
	}
	b = a
	goto a
}
func Fn847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	c := m.M
	var u, v, w, n, d, a, j, e, k, x, y, l, o, p, q, g int32
	var r, s, t, h, i, b int32
	if base.B2i32(l3-l2 < 3)|1 != 0 {
		d = l2
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(c, uint32(l2))))
	if u != 239 {
		d = l2
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(c, uint32(l2)+1)))
	if v != 187 {
		d = l2
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(c, uint32(l2)+2)))
	if w == 191 {
		goto f
	}
	n = 0
g:
	d = l2 + n
b:
	if base.B2i32(l4 == 0)|base.B2i32(uint32(l3) <= uint32(d)) != 0 {
		b = d
		goto a
	}
	a = d
	j = 1
h:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	e = int32(*(*int8)(unsafe.Add(c, uint32(a))))
	k = e & 255
	if 0 <= e {
		h = 1
		goto c
	}
	if uint32(e) < 4294967234 {
		b = a
		goto a
	}
	if uint32(e) <= 4294967263 {
		goto i
	}
	if uint32(e) <= 4294967279 {
		goto j
	}
	if base.B2i32(l3-a < 4)|base.B2i32(4294967284 < uint32(e)) != 0 {
		b = a
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(c, uint32(a)+3)))
	q = int32(*(*uint8)(unsafe.Add(c, uint32(a)+2)))
	g = int32(*(*int8)(unsafe.Add(c, uint32(a)+1)))
	switch k - 240 {
	case 0:
		goto k
	default:
	case 4:
		goto l
	}
	if -65 < g {
		b = a
		goto a
	}
d:
	r = 192
	s = 128
	t = 63
	if base.B2i32(q&r != s)|base.B2i32(p&r != s)|base.B2i32(1114111 < uint32(p&t|(q<<6&4032|(k<<18&1835008|g&t<<12)))) != 0 {
		b = a
		goto a
	}
	h = 4
c:
	i = h + a
	if uint32(l3) <= uint32(i) {
		b = i
		goto a
	}
	if uint32(j) < uint32(l4) {
		a = i
		j = j + 1
		goto h
	}
	b = i
a:
	m.StepsLeft = f
	return b - l2
f:
	n = 3
	goto g
i:
	if l3-a < 2 {
		b = a
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(a)+1)))
	if x&192 != 128 {
		b = a
		goto a
	}
	h = 2
	goto c
j:
	if l3-a < 3 {
		b = a
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(c, uint32(a)+2)))
	l = int32(*(*int8)(unsafe.Add(c, uint32(a)+1)))
	o = k - 224
	if o != 0 {
		goto m
	}
	if l&-32 != -96 {
		b = a
		goto a
	}
e:
	if y&192 != 128 {
		b = a
		goto a
	}
	h = 3
	goto c
n:
	if -65 < l {
		b = a
		goto a
	}
	goto e
o:
	if l < -96 {
		goto e
	}
	b = a
	goto a
m:
	if o == 13 {
		goto o
	}
	goto n
l:
	if g < -112 {
		goto d
	}
	b = a
	goto a
k:
	if uint32((g+112)&255) < 48 {
		goto d
	}
	b = a
	goto a
}
func Fn902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, k, F, G, H, I, J, l, j, n, d, o, p, K int32
	var q, L, N, O, P, e, f, r, s, t, Q, R, c, g, u, v int32
	var S, w, T, U, V, W, x, h, i, y, z, A, X, Y, Z, B int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if C == E {
		goto e
	}
	j = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = 1
	p = d & o
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+55)))
	if K == o {
		goto f
	}
	if p == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = P
	e = 0
	f = 0
a:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	s = 2
	if d&s != 0 {
		goto h
	}
	t = s
i:
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32, int32, int32, int32))(m, r, l1, e+f, t)
	a = m.M
	b = m.StepsLeft
	if uint32(n) < 2 {
		goto b
	}
	c = l0 + 24
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	u = 1
	v = g & u
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+55)))
	if S == u {
		goto k
	}
	if v == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = W
	x = 0
	h = x
	i = x
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = 2
	if g&z != 0 {
		goto m
	}
	A = z
n:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+28))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32, int32, int32, int32))(m, y, l1, h+i, A)
	a = m.M
	b = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	if Z != 0 {
		goto b
	}
	B = c + 8
	if uint32(B) < uint32(j+n<<3) {
		c = B
		goto j
	}
b:
	m.StepsLeft = b
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if G != H {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if I != l2 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if J != 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l3
	m.StepsLeft = b
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = F
	m.StepsLeft = b
	return
d:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = k + l
	m.StepsLeft = b
	return
f:
	q = d >> 8
	if p == 0 {
		e = q
		f = l2
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(L+q)))
	e = N
	f = l2
	goto a
g:
	e = d >> 8
	f = l2
	goto a
h:
	t = l3
	goto i
k:
	w = g >> 8
	if v == 0 {
		h = w
		i = l2
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = *(*int32)(unsafe.Add(a, uint32(T+w)))
	h = U
	i = l2
	goto c
l:
	h = g >> 8
	i = l2
	goto c
m:
	A = l3
	goto n
}
func Fn934(m *base.Module, l0 int64, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, u, v, d, w, W, e, j, x, X, f, k, y, Y, g, z int32
	var b, A, B, l, C, n, D, E, h, Z, o, F, G, H, I, J int32
	var i, aa, K, L, ab, N, p int32
	var O, P, Q, q, R, r, S, T, s, U, V int64
	t = 0
	u = -1
	if uint64(l0-67908586878892801) < 18310926899920143615 {
		p = u
	} else {
		O = l0 - 951868800
		P = 86400
		Q = base.I64_div_s(O, P)
		q = O - Q*P
		R = 63
		r = q>>(uint(R)%64) + Q
		S = 146097
		T = base.I64_div_s(r, S)
		s = r - T*S
		v = base.I32_wrap_i64(s)
		if s < 0 {
			d = v + 146097
		} else {
			d = v
		}
		w = 36524
		W = base.I32_div_u_s(d, w)
		if uint32(d-146096) < uint32(w) {
			e = 3
		} else {
			e = W
		}
		j = e*-36524 + d
		x = 1461
		X = base.I32_div_s(j, x)
		if uint32(j-36525) < uint32(x) {
			f = 24
		} else {
			f = X
		}
		k = f*-1461 + j
		y = 365
		Y = base.I32_div_s(k, y)
		if uint32(k-1460) < uint32(y) {
			g = 3
		} else {
			g = Y
		}
		z = 31
		b = g*-365 + k
		if z <= b {
			A = b
			B = z
			l = t
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				C = l + 1
				n = A - B
				D = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[4]))))
				if D <= n {
					A = n
					B = D
					l = C
					continue
				}
				break
				break
			}
			E = n
			h = C
		} else {
			E = b
			h = t
		}
		Z = base.B2i32(9 < uint32(h))
		U = (s>>(uint(R)%64)+T)*400 + base.I64_extend_i32_s(f<<2+e*100+g) + base.I64_extend_i32_u(Z)
		if uint64(U-2147483548) < 18446744069414584320 {
			p = u
		} else {
			o = 0
			F = 306
			if b < F {
				G = b + base.B2i32(g == o)&(base.B2i32(e == o)|base.B2i32(f != o)) + 59
			} else {
				G = b - F
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+28)) = G
			V = base.I64_rem_s(r+3, int64(7))
			H = base.I32_wrap_i64(V)
			if V < 0 {
				I = H + 7
			} else {
				I = H
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = I
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = E + 1
			J = base.I32_wrap_i64(q)
			if q < 0 {
				i = J + 86400
			} else {
				i = J
			}
			aa = base.I32_div_u_s(i, int32(3600))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(U) + 100
			K = 60
			L = base.I32_div_u_s(i, K)
			ab = base.I32_rem_u_s(L, K)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab
			if 9 < uint32(h) {
				N = -10
			} else {
				N = 2
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = N + h
			*(*int32)(unsafe.Add(a, uint32(l1))) = i - L*60
			p = 0
		}
	}
	m.StepsLeft = c
	return p
}
func Fn1109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, v, c, k, l, n, o, w, g, x, p, y, z, q, A, e int32
	var B, d, r, s, h, t, i, C, u, D, j, E, F int32
	_ = F
	f = 0
	v = m.G0
	c = v - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l3
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 52
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l0 + 184
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = k + 7456
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 12
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if l != 0 {
		goto c
	}
d:
	g = 1
a:
	x = *(*int32)(unsafe.Add(a, uint32(l0+g<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = x
	p = c + 12
	y = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	z = Fn6541(m, p, l1, 1, l2, y)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if q != 0 {
		goto e
	}
f:
	e = c + 12
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if B != 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if d == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3108(m, d+560)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3108(m, d+280)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3109(m, d)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if r != d+152 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s != d+12 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
b:
	h = *(*int32)(unsafe.Add(a, uint32(e)+60))
	t = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if t != 0 {
		goto k
	}
	j = h
l:
	if j != 52 {
		goto m
	}
n:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if E != 0 {
		goto o
	}
p:
	m.G0 = c + 128
	m.StepsLeft = b
	return z
c:
	n = 2
	o = *(*int32)(unsafe.Add(a, uint32(k)+568))
	if o == 0 {
		g = n
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+296))
	if w != o {
		g = n
		goto a
	}
	goto d
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn3111(m, p, q, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 0
	goto f
g:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto j
k:
	i = h
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	C = Fn3110(m, i)
	a = m.M
	b = m.StepsLeft
	u = 52
	if uint32(C+u) < uint32(h+t*52) {
		i = i + u
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+60))
	j = D
	goto l
m:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	m.StepsLeft = b - 1
	F = Fn3110(m, c+16)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn1142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, X, Y, B, Z, aa, e, n, C, o, ab, D, i, k, ac, p int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, c, l, E, q, g, F, am int32
	var an, G, r, s, t, H, ao, ap, aq, ar, as, I, J, K, L, at int32
	var N, u, j, v, d, au, f, O, w, h, P, av, aw, Q, x, y int32
	var z, R, ax, ay, az, aA, aB, S, T int32
	var U, A, V int64
	if l3 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W&-1048576)+32))
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Y != 0 {
		goto j
	}
	L = l3 << 3
	if L != 0 {
		goto k
	}
l:
	at = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if at != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = N + l1<<3
	j = l3
	v = 0 - l1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int64)(unsafe.Add(a, uint32(u)))
	if uint64(V) < 18446743571198377984 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(V)&-1048576)))
	if d == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(N-16)))
	f = int32(uint32(au)>>21) - v
	O = *(*int32)(unsafe.Add(a, uint32(d)+188))
	w = l0 | 1
	if O != w {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(f) < uint32(h) {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+196))
	Q = aw + h
	if uint32(Q) < uint32(f) {
		goto c
	}
	x = f + j
	y = Q
o:
	if uint32(f) < uint32(h) {
		goto p
	}
	z = h
q:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = z
	if uint32(x) < uint32(y) {
		goto r
	}
	R = x
s:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = R - z
t:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(B-16)))
	e = l1 + int32(uint32(aa)>>21)
	n = l2
	C = l3
	o = l1 << 3
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = ab + o
	U = *(*int64)(unsafe.Add(a, uint32(D)))
	if uint64(U) < 18446743571198377984 {
		goto a
	}
	i = base.I32_wrap_i64(U)
	k = i & -1048576
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if ac != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+32))
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if ad == 0 {
		goto a
	}
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(ae)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if af == 1 {
		goto v
	}
w:
	aj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, aj, i, al)
	a = m.M
	b = m.StepsLeft
a:
	A = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(D))) = A
	if uint64(A) < 18446743571198377984 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(A)&-1048576)))
	if c == 0 {
		goto d
	}
	l = 1
	E = *(*int32)(unsafe.Add(a, uint32(c)+188))
	q = l0 | l
	if E != q {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(e) < uint32(g) {
		goto x
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+196))
	G = an + g
	if uint32(G) < uint32(e) {
		goto e
	}
	r = e + l
	s = G
y:
	if uint32(e) < uint32(g) {
		goto z
	}
	t = g
A:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = t
	if uint32(r) < uint32(s) {
		goto B
	}
	H = r
C:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = H - t
d:
	I = 8
	J = 1
	K = C - J
	if K != 0 {
		e = e + J
		n = n + I
		C = K
		o = o + I
		goto u
	}
	goto b
v:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(Z+172)))
	if ah != ai {
		goto a
	}
	goto w
e:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if ao != 1 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if ap != 0 {
		goto f
	}
	if E != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = q
	ar = *(*int32)(unsafe.Add(a, uint32(c)+172))
	as = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(ar) < uint32(as) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
f:
	goto d
x:
	F = e + l
	if uint32(F) < uint32(g) {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+196))
	r = F
	s = am + g
	goto y
z:
	t = e
	goto A
B:
	H = s
	goto C
F:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	aq = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto F
	}
	goto E
k:
	base.MemoryCopy(m, B+l1<<3, l2, L)
	goto l
h:
	S = 1
	T = j - S
	if T != 0 {
		u = u + 8
		j = T
		v = v - S
		goto m
	}
	goto b
c:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if ax != 1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if ay != 0 {
		goto g
	}
	if O != 0 {
		goto G
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = w
	aA = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aA) < uint32(aB) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
g:
	goto t
n:
	P = f + j
	if uint32(P) < uint32(h) {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+196))
	x = P
	y = av + h
	goto o
p:
	z = f
	goto q
r:
	R = y
	goto s
H:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	az = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto H
	}
	goto i
	goto i
}
func Fn1160(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ai, b, f, s, aj, t, u, ak, v, al, w, x, y, am, z, A int32
	var B, i, g, C, D, E, an, ao, F, G, ap, k, aq, ar, H, as int32
	var j, at, l, I, au, d, av, J, aw, e, h, ax, K, L, N, ay int32
	var O, P, Q, az, R, S, T, U, aA, aB, V, W, n, aC, X, aD int32
	var aE, aF, aG, Y, Z, aH, aI, aa, aJ, aK, ab, aL, aM, o int32
	var aN, p, ac, q, ad, aO, ae, af, r, ag, ah, aP int64
	ai = m.G0
	b = ai - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if aj&16 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(t-12))))
	if uint64(l2) < uint64(aN) {
		goto f
	}
	v = s
g:
	if 4294967295 < uint64(l2) {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(al)))
	if base.B2i32(w == 25454128)|base.B2i32(w == 25454104) == 0 {
		goto a
	}
	x = base.I32_wrap_i64(l2)
	q = *(*int64)(unsafe.Add(a, uint32(f+16)))
	y = base.B2i32(q&4 == 0) & base.B2i32(uint32(x) < uint32(int32(uint32(base.I32_wrap_i64(q))>>5)))
	if y != 0 {
		goto h
	}
i:
	if y != 0 {
		o = 1
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 48
	at = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	l = b + 12
	if uint64(l2) <= 2147483647 {
		goto j
	}
	au = m.G0
	d = au - 48
	m.G0 = d
	if uint64(l2) <= 4294967295 {
		goto k
	}
	J = d + 16
	if 10000000000 <= uint64(l2) {
		goto l
	}
	r = l2
	e = J
m:
	ag = 100000000
	ah = base.I64_div_u_s(r, ag)
	h = 1
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(ah)<<(uint(h)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ax)
	K = base.I32_wrap_i64(r - ah*ag)
	L = 1000000
	N = base.I32_div_u_s(K, L)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(N<<(uint(h)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(ay)
	O = K - N*L
	P = 10000
	Q = base.I32_div_u_s(O, P)
	az = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<(uint(h)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(az)
	R = O - Q*P
	S = 65535
	T = 100
	U = base.I32_div_u_s(R&S, T)
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(U<<(uint(h)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aA)
	aB = int32(*(*uint16)(unsafe.Add(a, uint32((R-U*T)&S<<(uint(h)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(aB)
	V = e + 10
n:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	W = d + 16
	m.StepsLeft = c - 1
	n = Fn6707(m, l0, W, V-W, d+8)
	a = m.M
	c = m.StepsLeft
	if n != 0 {
		goto o
	}
p:
	m.G0 = d + 48
	if base.B2i32(n != 0) == 0 {
		ab = 0
		goto q
	}
r:
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP | -498216206336
	X = b + 24
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	Y = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if Y == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if Z == 0 {
		goto d
	}
	m.StepsLeft = c - 1
	aH = m.T0[Z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, X, l, l3)
	a = m.M
	c = m.StepsLeft
	aa = aH
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	ab = aa
q:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	o = ab
c:
	m.G0 = b + 32
	m.StepsLeft = c
	return o
t:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
f:
	p = *(*int64)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(l2)<<3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = p
	u = 1
	ac = p & -4294967296
	if base.B2i32(base.I32_wrap_i64(p) != u)&base.B2i32(ac == -506806140928) != 0 {
		goto t
	}
	if ac != -506806140928 {
		o = u
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	v = ak
	goto g
u:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8617159
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8620856
	base.Wasm_trap_unreachable()
	for {
	}
h:
	am = *(*int32)(unsafe.Add(a, uint32(f+24)))
	z = am + x<<3
	A = z + 16
	ad = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if ad&-4294967296 != -506806140928 {
		j = A
		goto b
	}
	B = base.I32_wrap_i64(ad)
	if uint32(B) < 15 {
		j = A
		goto b
	}
	if q&16 == 0 {
		goto v
	}
	i = B - 14
	g = *(*int32)(unsafe.Add(a, uint32(f+32)))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = 48
	if D&E == E {
		goto w
	}
	F = 1023
	G = int32(uint32(D)>>11) & F
	if G != F {
		k = G
		goto e
	}
	m.StepsLeft = c - 1
	ap = Fn1125(m, C)
	a = m.M
	c = m.StepsLeft
	k = ap
e:
	if uint32(k) <= uint32(i) {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	H = int32(uint32(ar)>>6) & 31
	if uint32(i) < uint32(H) {
		goto x
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = as + (i-H)<<3
b:
	aO = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aO
	goto i
w:
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(an-12)))
	k = ao
	goto e
x:
	j = g + i<<3 + 16
	goto b
j:
	I = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_wrap_i64(l2)<<(uint(I)%32) | I
	goto r
k:
	m.StepsLeft = c - 1
	av = Fn622(m, d+16, base.I32_wrap_i64(l2))
	a = m.M
	c = m.StepsLeft
	V = av
	goto n
l:
	ae = 10000000000
	af = base.I64_div_u_s(l2, ae)
	m.StepsLeft = c - 1
	aw = Fn622(m, J, base.I32_wrap_i64(af))
	a = m.M
	c = m.StepsLeft
	r = l2 - af*ae
	e = aw
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	goto p
d:
	m.StepsLeft = c - 1
	aI = Fn6978(m, l0, l1, X, l, l3)
	a = m.M
	c = m.StepsLeft
	aa = aI
	goto s
}
func Fn1210(m *base.Module, l0 int32) {
	var o uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, c, L, N, O, aC, d, P, p, e, g, Q, aD, R, aE, S int32
	var T, U, V, W, aF, q, h, X, aG, Y, Z, i, aH, aa, ab, ac int32
	var ad, r, s, t, u, v, aI, w, j, aJ, x, y, f, z, k, ae int32
	var aK, af, ag, l, aL, ah, ai, aj, ak, A, B, C, D, E, aM, F int32
	var n, aN, G, H, aO, al, am, I, aP, aQ, aR, aS, an, aT, ao, ap int32
	var aU, aq, ar, aV, aW, as, aX, aY, at, aZ, a0, a1, a2, J, a3, a4 int32
	var au, a5, av, a6, aw, ax, a7, a8, ay, a9, ba, az, bb, bc, bd, be int32
	var K, bf, bg, aA, bh int32
	_, _, _, _, _, _ = aJ, aN, a3, a5, bf, bh
	aB = m.G0
	c = aB - 32
	m.G0 = c
	L = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	N = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	m.StepsLeft = b - 1
	O = Fn1044(m, L)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto i
	}
	ap = O
j:
	aU = m.G1
	aq = 40
	*(*int32)(unsafe.Add(a, uint32(aU+aq))) = ap
	ar = 8530256
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV+aq)))
	m.StepsLeft = b - 1
	as = Fn927(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, _consts[8]))
	if aX < 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aY = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	at = aY
l:
	aZ = *(*int32)(unsafe.Add(a, _consts[9]))
	a0 = *(*int32)(unsafe.Add(a, _consts[10]))
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if a1 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	a2 = Fn1018(m, ar)
	a = m.M
	b = m.StepsLeft
	J = 25925896
	m.StepsLeft = b - 1
	a3 = Fn985(m, ar, a2, 1, J)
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
m:
	m.StepsLeft = b - 1
	a4 = Fn1018(m, as)
	a = m.M
	b = m.StepsLeft
	au = 25925896
	m.StepsLeft = b - 1
	a5 = Fn985(m, as, a4, 1, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, au)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = a0
	*(*int32)(unsafe.Add(a, _consts[9])) = aZ
	if base.B2i32(at == 0) == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a6 = m.G1
	aw = 40
	*(*int32)(unsafe.Add(a, uint32(a6+aw))) = av
	ax = 8530192
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+aw)))
	m.StepsLeft = b - 1
	ay = Fn927(m, a8)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a9 < 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ba = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	az = ba
q:
	bb = *(*int32)(unsafe.Add(a, _consts[9]))
	bc = *(*int32)(unsafe.Add(a, _consts[10]))
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if bd == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	be = Fn1018(m, ax)
	a = m.M
	b = m.StepsLeft
	K = 25925896
	m.StepsLeft = b - 1
	bf = Fn985(m, ax, be, 1, K)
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
	bg = Fn1018(m, ay)
	a = m.M
	b = m.StepsLeft
	aA = 25925896
	m.StepsLeft = b - 1
	bh = Fn985(m, ay, bg, 1, aA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = bc
	*(*int32)(unsafe.Add(a, _consts[9])) = bb
	if base.B2i32(az == 0) == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aC = 0
	d = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[13]))))
	m.StepsLeft = b - 1
	P = Fn1044(m, d)
	a = m.M
	b = m.StepsLeft
	if P != aC {
		ap = P
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(p == 0)|base.B2i32(l0 == p) != 0 {
		goto f
	}
	e = p
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q != 0 {
		goto v
	}
w:
	R = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if R != 0 {
		goto x
	}
y:
	S = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = 2
	m.StepsLeft = b - 1
	Fn5424(m, S)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if T != 0 {
		goto z
	}
A:
	U = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if U != 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
D:
	if g == 0 {
		goto f
	}
	if g != l0 {
		e = g
		goto u
	}
f:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if V != 0 {
		goto E
	}
F:
	q = 0
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	X = h & 128
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = h & 15
	if Y == q {
		s = q
		t = q
		goto a
	}
	Z = m.G1
	i = Z + 52
	aH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aH != aa&1073741823 {
		x = 63
		goto b
	}
	if h&3 != 1 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ab == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ab - 1
	y = 0
G:
	if y != 0 {
		av = y
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	z = 0
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = k & 128
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = k & 15
	if af == z {
		B = z
		C = z
		goto c
	}
	ag = m.G1
	l = ag + 52
	aL = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aL != ah&1073741823 {
		G = 63
		goto d
	}
	if k&3 != 1 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ai == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ai - 1
	H = 0
H:
	if H != 0 {
		av = H
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aO != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != ao {
		goto K
	}
L:
	m.G0 = c + 32
	m.StepsLeft = b
	return
v:
	*(*int32)(unsafe.Add(a, uint32(Q))) = g
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aD
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto w
x:
	aE = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if aE != 0 {
		goto D
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(T)+36)) = 0
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 0
	goto C
E:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto F
b:
	y = x
	goto G
a:
	u = d + 4
M:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	aI = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(u))), base.Ui32(v), base.Ui32(s)))
	if v != aI {
		goto M
	}
	w = 0
	if base.B2i32(Y == w)|base.B2i32(X == w) == w {
		goto N
	}
O:
	j = 0
	if base.B2i32(aG == j)&base.B2i32(j <= v) != 0 {
		x = j
		goto b
	}
	aJ = base.AtomicNotify(m, u, int32(0), int32(1))
	x = j
	goto b
g:
	if X != 0 {
		goto P
	}
Q:
	ac = aa << 1 & (h << 29) >> 31 & 2147483647
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(ad))) = r
	if r == Z+124 {
		s = ac
		t = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r-4))) = ad
	s = ac
	t = i
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = d + 16
	goto Q
N:
	*(*int32)(unsafe.Add(a, uint32(t)+80)) = 0
	goto O
d:
	H = G
	goto H
c:
	D = f + 4
R:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	aM = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(D))), base.Ui32(E), base.Ui32(B)))
	if E != aM {
		goto R
	}
	F = 0
	if base.B2i32(af == F)|base.B2i32(ae == F) == F {
		goto S
	}
T:
	n = 0
	if base.B2i32(aK == n)&base.B2i32(n <= E) != 0 {
		G = n
		goto d
	}
	aN = base.AtomicNotify(m, D, int32(0), int32(1))
	G = n
	goto d
h:
	if ae != 0 {
		goto U
	}
V:
	aj = ah << 1 & (k << 29) >> 31 & 2147483647
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(ak))) = A
	if A == ag+124 {
		B = aj
		C = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A-4))) = ak
	B = aj
	C = l
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = f + 16
	goto V
S:
	*(*int32)(unsafe.Add(a, uint32(C)+80)) = 0
	goto T
I:
	al = 0
	am = al
	I = al
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+I)))
	aR = *(*int32)(unsafe.Add(a, _consts[14]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+324))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32))(m, aQ)
	a = m.M
	b = m.StepsLeft
	an = am + 1
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(an) < uint32(aT) {
		am = an
		I = I + 4
		goto W
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	goto L
k:
	at = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	az = 0
	goto q
s:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto t
}
func Fn1225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, l, c, g, n, u, o, p, v, h, q, i, w, x, r int32
	var d, j, k int64
	var y, e, s, f float64
	t = m.G0
	l = 16
	c = t - l
	m.G0 = c
	if l1 != 0 {
		goto e
	}
	g = 8637704
f:
	d = *(*int64)(unsafe.Add(a, uint32(g)))
	if d&-2147483648 == -541165879296 {
		goto g
	}
	j = d & -4294967296
	if j == -523986010112 {
		k = 0
		goto b
	}
	if j == -541165879296 {
		f = base.F64_convert_i32_s(base.I32_wrap_i64(d))
		goto a
	}
	if uint64(d) < 18446743528248705024 {
		goto h
	}
	if j != -489626271744 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d))))
	if n&2048 == 0 {
		goto c
	}
	f = base.F64_convert_i32_u(int32(uint32(n) >> 16))
a:
	if base.F64_lt(f, float64(0))|base.F64_ge(f, float64(9.007199254740992e+15)) == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	b = m.StepsLeft
j:
	r = 0
k:
	m.G0 = c + 16
	m.StepsLeft = b
	return r
b:
	if uint32(l1) <= 1 {
		goto l
	}
	o = l2 + 24
m:
	m.StepsLeft = b - 1
	p = Fn5385(m, l0, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	h = 0
	if p == h {
		i = h
		goto d
	}
	m.StepsLeft = b - 1
	q = Fn5381(m, l0, c+8, k)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		i = h
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(q) | -493921239040
	i = 1
d:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	r = i
	goto k
e:
	g = l2 + l
	goto f
g:
	k = d & 2147483647
	goto b
i:
	k = base.I64_trunc_sat_f64_u(f)
	goto b
h:
	e = base.F64_reinterpret_i64(d)
n:
	if base.F64_eq(e, float64(0)) != 0 {
		f = float64(0)
		goto a
	}
	if base.F64_eq(e, e) != 0 {
		goto o
	}
	s = float64(0)
p:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(e)&9223372036854775807) {
		f = s
		goto a
	}
	f = base.F64_add(base.F64_trunc(e), float64(0))
	goto a
c:
	m.StepsLeft = b - 1
	u = Fn1672(m, l0, g, c)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto j
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	e = y
	goto n
o:
	s = e
	goto p
l:
	o = 8637704
	goto m
}
func Fn1226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, l, c, g, n, u, o, p, v, h, q, i, w, x, r int32
	var d, j, k int64
	var y, e, s, f float64
	t = m.G0
	l = 16
	c = t - l
	m.G0 = c
	if l1 != 0 {
		goto e
	}
	g = 8637704
f:
	d = *(*int64)(unsafe.Add(a, uint32(g)))
	if d&-2147483648 == -541165879296 {
		goto g
	}
	j = d & -4294967296
	if j == -523986010112 {
		k = 0
		goto b
	}
	if j == -541165879296 {
		f = base.F64_convert_i32_s(base.I32_wrap_i64(d))
		goto a
	}
	if uint64(d) < 18446743528248705024 {
		goto h
	}
	if j != -489626271744 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d))))
	if n&2048 == 0 {
		goto c
	}
	f = base.F64_convert_i32_u(int32(uint32(n) >> 16))
a:
	if base.F64_lt(f, float64(0))|base.F64_ge(f, float64(9.007199254740992e+15)) == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	b = m.StepsLeft
j:
	r = 0
k:
	m.G0 = c + 16
	m.StepsLeft = b
	return r
b:
	if uint32(l1) <= 1 {
		goto l
	}
	o = l2 + 24
m:
	m.StepsLeft = b - 1
	p = Fn5385(m, l0, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	h = 0
	if p == h {
		i = h
		goto d
	}
	m.StepsLeft = b - 1
	q = Fn5382(m, l0, c+8, k)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		i = h
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(q) | -493921239040
	i = 1
d:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	r = i
	goto k
e:
	g = l2 + l
	goto f
g:
	k = d & 2147483647
	goto b
i:
	k = base.I64_trunc_sat_f64_u(f)
	goto b
h:
	e = base.F64_reinterpret_i64(d)
n:
	if base.F64_eq(e, float64(0)) != 0 {
		f = float64(0)
		goto a
	}
	if base.F64_eq(e, e) != 0 {
		goto o
	}
	s = float64(0)
p:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(e)&9223372036854775807) {
		f = s
		goto a
	}
	f = base.F64_add(base.F64_trunc(e), float64(0))
	goto a
c:
	m.StepsLeft = b - 1
	u = Fn1672(m, l0, g, c)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto j
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	e = y
	goto n
o:
	s = e
	goto p
l:
	o = 8637704
	goto m
}
func Fn1380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, f, g, h, e, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, d, a int32
	c = 0
	if uint32(l1) < 3 {
		a = c
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[15]))))
	switch g - 97 {
	case 0:
		goto c
	default:
		a = c
	case 3:
		goto d
	case 5:
		goto e
	case 9:
		goto f
	case 12:
		goto g
	case 13:
		goto h
	case 14:
		goto i
	case 18:
		goto j
	}
a:
	return a
b:
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	a = 1
	goto a
k:
	d = 5
	goto b
l:
	d = 7
	goto b
d:
	y = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	if y&223 != 69 {
		a = c
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if z&223 != 67 {
		a = c
		goto a
	}
	d = 12
	goto b
h:
	w = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	if w&223 != 79 {
		a = c
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if x&223 != 86 {
		a = c
		goto a
	}
	d = 11
	goto b
i:
	u = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	if u&223 != 67 {
		a = c
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if v&223 != 84 {
		a = c
		goto a
	}
	d = 10
	goto b
j:
	s = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	if s&223 != 69 {
		a = c
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if t&223 != 80 {
		a = c
		goto a
	}
	d = 9
	goto b
m:
	r = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if r&223 != 71 {
		a = c
		goto a
	}
	d = 8
	goto b
n:
	q = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	switch q&223 - 76 {
	case 0:
		goto l
	default:
		a = c
		goto a
	case 2:
		d = 6
		goto b
	}
c:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	switch o&223 - 80 {
	case 0:
		goto o
	default:
		a = c
		goto a
	case 5:
		goto m
	}
g:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	if l&223 != 65 {
		a = c
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	switch n&223 - 82 {
	case 0:
		d = 3
		goto b
	default:
		a = c
		goto a
	case 7:
		goto k
	}
e:
	j = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	if j&223 != 69 {
		a = c
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if k&223 != 66 {
		a = c
		goto a
	}
	d = 2
	goto b
f:
	h = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+2)))
	e = h & 223
	if e == 85 {
		goto n
	}
	if e != 65 {
		a = c
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if i&223 != 78 {
		a = c
		goto a
	}
	d = 1
	goto b
o:
	p = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if p&223 != 82 {
		a = c
		goto a
	}
	d = 4
	goto b
}
func Fn1382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, f, g, h, e, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, d, a int32
	c = 0
	if uint32(l1) < 3 {
		a = c
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[15]))))
	switch g - 97 {
	case 0:
		goto c
	default:
		a = c
	case 3:
		goto d
	case 5:
		goto e
	case 9:
		goto f
	case 12:
		goto g
	case 13:
		goto h
	case 14:
		goto i
	case 18:
		goto j
	}
a:
	return a
b:
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	a = 1
	goto a
k:
	d = 5
	goto b
l:
	d = 7
	goto b
d:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if y&223 != 69 {
		a = c
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if z&223 != 67 {
		a = c
		goto a
	}
	d = 12
	goto b
h:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if w&223 != 79 {
		a = c
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if x&223 != 86 {
		a = c
		goto a
	}
	d = 11
	goto b
i:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if u&223 != 67 {
		a = c
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if v&223 != 84 {
		a = c
		goto a
	}
	d = 10
	goto b
j:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if s&223 != 69 {
		a = c
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if t&223 != 80 {
		a = c
		goto a
	}
	d = 9
	goto b
m:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if r&223 != 71 {
		a = c
		goto a
	}
	d = 8
	goto b
n:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	switch q&223 - 76 {
	case 0:
		goto l
	default:
		a = c
		goto a
	case 2:
		d = 6
		goto b
	}
c:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	switch o&223 - 80 {
	case 0:
		goto o
	default:
		a = c
		goto a
	case 5:
		goto m
	}
g:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if l&223 != 65 {
		a = c
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	switch n&223 - 82 {
	case 0:
		d = 3
		goto b
	default:
		a = c
		goto a
	case 7:
		goto k
	}
e:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if j&223 != 69 {
		a = c
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if k&223 != 66 {
		a = c
		goto a
	}
	d = 2
	goto b
f:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	e = h & 223
	if e == 85 {
		goto n
	}
	if e != 65 {
		a = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if i&223 != 78 {
		a = c
		goto a
	}
	d = 1
	goto b
o:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if p&223 != 82 {
		a = c
		goto a
	}
	d = 4
	goto b
}
func Fn1472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, h, k, q, C, D, E, F, G, e, r, H, s, I, J, K int32
	var L, N, O, c, l, P, t, Q, u, v, R, S, w, x, T, U int32
	var g, d, y, V, W, X, z, A, Y, Z, aa, ab, f, n, o int32
	var j, ac, i, p int64
	B = m.G0
	h = B - 16
	m.G0 = h
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j&-4294967296 != -498216206336 {
		i = j
		goto d
	}
	k = base.I32_wrap_i64(j)
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 25361976 {
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if E&48 != 0 {
		i = j
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if G != 25437567 {
		i = j
		goto d
	}
	e = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if H&48 != 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if I != 25437567 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+672))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if K == N {
		goto k
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if O != 0 {
		g = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		g = c
		goto b
	}
	l = c & -1048576
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if P != 0 {
		g = c
		goto b
	}
	t = l - -64
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(c)>>6)&16380-256)))))
	u = int32(uint32(c) >> 3)
	if int32(uint32(Q)>>(uint(u)%32))&1 != 0 {
		g = c
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+32))
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if R != 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if S == 1 {
		g = c
		goto b
	}
	w = 1
	x = u&131071 + w
	T = 0
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(x)>>3)&32764-256)))))
	if int32(uint32(U)>>(uint(x)%32))&w == T {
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
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == 25361976 {
		n = d
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = ac
d:
	z = 0
	if 18446743528248705024 <= uint64(i) {
		goto p
	}
	A = z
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
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = h + 16
	m.StepsLeft = b
	return o
f:
	m.StepsLeft = b - 1
	Fn1383(m, n)
	a = m.M
	b = m.StepsLeft
	p = *(*int64)(unsafe.Add(a, uint32(n+40)))
	if p&-4294967296 == -541165879296 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = p
A:
	o = 1
	goto e
g:
	n = k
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
	y = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, y, 1)
	a = m.M
	b = m.StepsLeft
	o = y
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8464673
	*(*int32)(unsafe.Add(a, uint32(h))) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, h, 2)
	a = m.M
	b = m.StepsLeft
	o = z
	goto e
t:
	f = 8477382
	goto a
u:
	f = 8534366
	goto a
v:
	Y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i))))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	f = ab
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
	A = base.I32_wrap_i64(int64(uint64(i)>>32)) & 15
	goto q
z:
	*(*int64)(unsafe.Add(a, uint32(l2))) = (p + 4294965396) & -536870912001
	goto A
}
func Fn1485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, h, k, q, C, D, E, F, G, e, r, H, s, I, J, K int32
	var L, N, O, c, l, P, t, Q, u, v, R, S, w, x, T, U int32
	var g, d, y, V, W, X, z, A, Y, Z, aa, ab, f, n, ac, o int32
	var j, ad, i, p int64
	B = m.G0
	h = B - 16
	m.G0 = h
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j&-4294967296 != -498216206336 {
		i = j
		goto d
	}
	k = base.I32_wrap_i64(j)
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 25361976 {
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if E&48 != 0 {
		i = j
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if G != 25437567 {
		i = j
		goto d
	}
	e = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if H&48 != 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if I != 25437567 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+672))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if K == N {
		goto k
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if O != 0 {
		g = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		g = c
		goto b
	}
	l = c & -1048576
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if P != 0 {
		g = c
		goto b
	}
	t = l - -64
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(c)>>6)&16380-256)))))
	u = int32(uint32(c) >> 3)
	if int32(uint32(Q)>>(uint(u)%32))&1 != 0 {
		g = c
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+32))
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if R != 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if S == 1 {
		g = c
		goto b
	}
	w = 1
	x = u&131071 + w
	T = 0
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(x)>>3)&32764-256)))))
	if int32(uint32(U)>>(uint(x)%32))&w == T {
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
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == 25361976 {
		n = d
		goto f
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = ad
d:
	z = 0
	if 18446743528248705024 <= uint64(i) {
		goto p
	}
	A = z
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
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = h + 16
	m.StepsLeft = b
	return o
f:
	m.StepsLeft = b - 1
	Fn1383(m, n)
	a = m.M
	b = m.StepsLeft
	p = *(*int64)(unsafe.Add(a, uint32(n+72)))
	if uint64(p) <= 18446743528248705023 {
		goto z
	}
	ac = base.I32_rem_s(base.I32_wrap_i64(p), int32(60))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(ac) | -541165879296
A:
	o = 1
	goto e
g:
	n = k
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
	y = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, y, 1)
	a = m.M
	b = m.StepsLeft
	o = y
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8448956
	*(*int32)(unsafe.Add(a, uint32(h))) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, h, 2)
	a = m.M
	b = m.StepsLeft
	o = z
	goto e
t:
	f = 8477382
	goto a
u:
	f = 8534366
	goto a
v:
	Y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i))))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	f = ab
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
	A = base.I32_wrap_i64(int64(uint64(i)>>32)) & 15
	goto q
z:
	*(*int64)(unsafe.Add(a, uint32(l2))) = p
	goto A
}
func Fn1523(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, n, o, p, e, q, r, s, f, t, u int32
	var g, h, v, i, j, w, k, l, x int64
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	g = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if 18446743571198377984 <= uint64(g) {
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8398115
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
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
			h = *(*int64)(unsafe.Add(a, uint32(b)+24))
			v = *(*int64)(unsafe.Add(a, uint32(b)+48))
			if h == v {
			} else {
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
			}
		}
		p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		e = p + 1
	} else {
		e = 1
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	i = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if 18446743571198377984 <= uint64(i) {
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8398115
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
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
			j = *(*int64)(unsafe.Add(a, uint32(b)+24))
			w = *(*int64)(unsafe.Add(a, uint32(b)+48))
			if j == w {
			} else {
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = j
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		f = s
	} else {
		f = e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f + 1
	k = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if uint64(k) < 18446743571198377984 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8398115
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
		t = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(t)
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
		m.StepsLeft = d - 1
		Fn3522(m, c+-40, c+-16, c+-52)
		a = m.M
		d = m.StepsLeft
		u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
		if u == 0 {
		} else {
			l = *(*int64)(unsafe.Add(a, uint32(b)+24))
			x = *(*int64)(unsafe.Add(a, uint32(b)+48))
			if l == x {
			} else {
				*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn1535(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, b, v, w, x, d, k, y, z, A, g, B, C, l, S, D int32
	var E, F, n, o, p, G, H, I, T, q, e, r, J, h, K, L int32
	var s, U, V, N, O, W, X, P int32
	var Q, Y, Z, aa, t, u, ab, ac, i, j, ad, f int64
	R = m.G0
	b = R - 32
	m.G0 = b
	v = -2
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = w * -480352335
	if uint32(x) <= 1 {
		goto f
	}
	d = x & v
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto h
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	y = base.I32_wrap_i64(Q) & 255
	z = int32(uint32(d) >> (uint(y) % 32))
	A = 2
	g = k + z<<(uint(A)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	B = 32 - y
	C = g + int32(1)<<(uint(B)%32)<<(uint(A)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		goto i
	}
	if l&-2 != d {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if S != w {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	f = Z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	if base.I32_wrap_i64(f) == 0 {
		goto c
	}
	O = 1
	W = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(f)>>32)))))
	if uint32(O) < uint32(W) {
		P = O
		goto j
	}
c:
	m.StepsLeft = c - 1
	X = Fn1536(m, l0, b+8, l1)
	a = m.M
	c = m.StepsLeft
	P = X
j:
	m.G0 = b + 32
	m.StepsLeft = c
	return P
f:
	d = v
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	goto c
i:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	f = Y
	goto b
a:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(D)
	E = -1
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	F = g
	n = l
	o = 1
	p = k
	G = D
	H = z
	t = Q
	u = aa
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = b + 8
	if G != 0 {
		q = I
		e = p
		i = t
		j = u
		r = 1
		goto d
	}
	if n == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = n | 1
	ac = *(*int64)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = b + 24
	e = T
	i = ac
	j = u
	r = 0
d:
	J = (o + H) & int32(int64(E<<(uint(B)%32))^int64(E))
	h = e + J<<2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if e != 0 {
		goto m
	}
	K = 0
n:
	L = h + K<<2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s != 0 {
		goto o
	}
	N = q
p:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	ad = *(*int64)(unsafe.Add(a, uint32(N)))
	f = ad
	goto b
l:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+24))
	q = I
	e = p
	i = t
	j = ab
	r = 1
	goto d
m:
	K = int32(1) << (uint(32-base.I32_wrap_i64(i)&255) % 32)
	goto n
e:
	F = h
	n = s
	o = o + 1
	p = e
	G = r
	H = J
	t = i
	u = j
	goto k
o:
	if s&-2 != d {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(L)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U != V {
		goto e
	}
	N = b + 24
	goto p
}
func Fn1550(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, q, F, r, d, P, G, Q, R, g, c, h, s, S, t int32
	var u, T, U, V, W, X, Y, Z, aa, i, v, ab, w, j, H, k int32
	var l, I, J, x, ac, y, z, ad, ae, af, ag, ah, ai, aj, ak, n int32
	var A, al, B, C, am, o, p, K, L, N, an, O, D, E int32
	var ao, ap, aq, ar int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == l0+24 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto k
	}
	if uint32(f) <= 67108863 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r&1 != 0 {
		goto m
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+74)) = uint8(R)
	m.StepsLeft = b
	return 0
a:
	c = g << 4
	m.StepsLeft = b - 1
	h = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	if l0+24 == e {
		goto n
	}
	if h == 0 {
		goto o
	}
	B = e
	C = h
p:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if am == 0 {
		goto q
	}
	o = C
	p = B
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = ar
	K = 16
	L = p + K
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(L) < uint32(N+an<<4) {
		o = o + K
		p = L
		goto r
	}
	O = N
s:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	D = C
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	E = 1
g:
	m.StepsLeft = b
	return E
j:
	g = 16
	goto a
k:
	g = 1
	goto a
l:
	q = 1
	F = f << 5
	g = f<<(uint(q)%32) | base.B2i32(15 < uint32(q<<(uint(0-base.I32_clz(F-q))%32)-F))
	goto a
m:
	d = r & -2
	if d != 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return 0
t:
	P = *(*int32)(unsafe.Add(a, uint32(d)+160))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = P + G
	m.StepsLeft = b - 1
	Fn1069(m, d, 129, 0)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = Q - G
	goto u
n:
	if h == 0 {
		goto v
	}
	w = e
	j = h
w:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H == 0 {
		D = j
		goto f
	}
	k = j
	l = w
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(k))) = ap
	I = 16
	J = l + I
	if uint32(J) < uint32(w+H<<4) {
		k = k + I
		l = J
		goto x
	}
	D = j
	goto f
v:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s&1 == 0 {
		goto y
	}
	t = 0
	u = s & -2
	T = *(*int32)(unsafe.Add(a, uint32(u)+112))
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U+172)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+112))
	X = *(*int32)(unsafe.Add(a, uint32(W)+968))
	if X != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, T+832)
	a = m.M
	b = m.StepsLeft
	switch t {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
y:
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+73)) = uint8(S)
	m.StepsLeft = b
	return 0
C:
	if v == 0 {
		E = t
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = ab
	j = v
	goto w
h:
	goto C
b:
	v = 0
	goto h
c:
	if i != 0 {
		v = i
		goto h
	}
	if u == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
z:
	m.StepsLeft = b - 1
	aa = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	i = aa
	goto c
B:
	m.StepsLeft = b - 1
	Z = Fn1064(m, t, c)
	a = m.M
	b = m.StepsLeft
	i = Z
	goto c
A:
	m.StepsLeft = b - 1
	Y = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	i = Y
	goto c
o:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x&1 == 0 {
		goto D
	}
	y = 0
	z = x & -2
	ad = *(*int32)(unsafe.Add(a, uint32(z)+112))
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae+172)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+112))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+968))
	if ah != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3511(m, ad+832)
	a = m.M
	b = m.StepsLeft
	switch y {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+73)) = uint8(ac)
	m.StepsLeft = b
	return 0
H:
	if A == 0 {
		E = y
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = al
	C = A
	goto p
i:
	goto H
d:
	A = 0
	goto i
e:
	if n != 0 {
		A = n
		goto i
	}
	if z == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6684(m, z)
	a = m.M
	b = m.StepsLeft
	goto d
E:
	m.StepsLeft = b - 1
	ak = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	n = ak
	goto e
G:
	m.StepsLeft = b - 1
	aj = Fn1064(m, y, c)
	a = m.M
	b = m.StepsLeft
	n = aj
	goto e
F:
	m.StepsLeft = b - 1
	ai = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	n = ai
	goto e
q:
	O = B
	goto s
}
func Fn1617(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, n, U, V, g, W, w, c, x, d, h, y, o, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, z, e, ag, ah, f, i, ai, p, aj, ak int32
	var al, am, an, ao, ap, aq, ar, A, B, as, C, at, D, au, E, F int32
	var av, G, H, j, I, aw, J, K, k, L, ax, ay, q, az, r, N int32
	var s, aA, t, O int32
	var l, P, u, Q, R, S, T int64
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(v+32)))
	if n == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(v+24)))
	V = m.G0
	g = V - 16
	m.G0 = g
	if n != 0 {
		goto e
	}
f:
	m.G0 = g + 16
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = 32
	R = -541165879296
	*(*int64)(unsafe.Add(a, uint32(as+C))) = R
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(at+48))) = R
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(D+56)))
	E = C - au
	F = int32(4) << (uint(E) % 32)
	if F != 0 {
		goto g
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G - -64)))
	if H == 0 {
		goto i
	}
	j = H
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = -541165879296
	*(*int64)(unsafe.Add(a, uint32(j+40))) = S
	*(*int64)(unsafe.Add(a, uint32(j+32))) = S
	I = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if I != 0 {
		j = I
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = aw + 16
k:
	K = *(*int32)(unsafe.Add(a, uint32(J)+56))
	if K != 0 {
		goto l
	}
m:
	if uint32(E) < 2 {
		goto c
	}
	m.StepsLeft = b - 1
	ax = Fn1629(m, l0, l1, 31)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if ay < 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	q = l1 + 1104
	az = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if q == az {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	s = l1 + 1128
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if s == aA {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
c:
	m.StepsLeft = b
	return
e:
	W = m.G1
	w = W + 172
	c = U + 8
	x = n * 24
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(l) < 18446743571198377984 {
		goto a
	}
	d = base.I32_wrap_i64(l)
	h = d & -1048576
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if y == 0 {
		goto s
	}
	e = y
t:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if ag != 1 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ah == c {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1413(m, e, g+12)
	a = m.M
	b = m.StepsLeft
a:
	Q = *(*int64)(unsafe.Add(a, uint32(c-8)))
	if uint64(Q) < 18446743571198377984 {
		goto b
	}
	f = base.I32_wrap_i64(Q)
	i = f & -1048576
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+32))
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if aj == 0 {
		goto b
	}
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(ak)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if al == 1 {
		goto v
	}
w:
	ap = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, ap, f, ar)
	a = m.M
	b = m.StepsLeft
b:
	A = 24
	B = x - A
	if B != 0 {
		c = c + A
		x = B
		goto r
	}
	goto f
s:
	o = *(*int32)(unsafe.Add(a, uint32(h)+32))
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if X == 0 {
		goto a
	}
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(Y)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		u = l
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if Z == 1 {
		goto x
	}
y:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	af = *(*int32)(unsafe.Add(a, uint32(ae<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, ad, d, af)
	a = m.M
	b = m.StepsLeft
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(P) < 18446743571198377984 {
		goto a
	}
	u = P
d:
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u)&-1048576)))
	if z == 0 {
		goto a
	}
	e = z
	goto t
x:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if ab != ac {
		u = l
		goto d
	}
	goto y
u:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	goto a
v:
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+68))
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if an != ao {
		goto b
	}
	goto w
g:
	av = *(*int32)(unsafe.Add(a, uint32(D+16)))
	base.MemoryFill(m, av, int32(0), F)
	goto h
i:
	J = G + 16
	goto k
l:
	k = K
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = -541165879296
	*(*int64)(unsafe.Add(a, uint32(k+40))) = T
	*(*int64)(unsafe.Add(a, uint32(k+32))) = T
	L = *(*int32)(unsafe.Add(a, uint32(k+56)))
	if L != 0 {
		k = L
		goto z
	}
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	r = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = r + 3936
	N = *(*int32)(unsafe.Add(a, uint32(r)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = N
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+3940)) = q
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = t + 3816
	O = *(*int32)(unsafe.Add(a, uint32(t)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = O
	*(*int32)(unsafe.Add(a, uint32(O))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+3820)) = s
	goto q
}
func Fn1646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, d, f, I, J, K, s, L, N, O, j, P, Q, R, S, T int32
	var t, l, U, V, W, u, v, X, w, n, x, Y, Z, aa, ab, y int32
	var ac, c, ad, z, A, ae, af, B, o, C, ag, D, ah, ai, aj, ak int32
	var e, E, F, k, p, al, am, an int32
	var q, g, i, ao, G, r int64
	var h float64
	_, _, _ = N, Q, al
	H = m.G0
	d = H - 32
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
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 25377320 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if aa&48 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ab = Fn5044(m, l0, 814, 817, d+8)
	a = m.M
	b = m.StepsLeft
	k = ab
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
	I = 8506455
	J = 8531878
	K = d + 20
	s = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(L) <= uint32(s) {
		goto l
	}
m:
	N = 4
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	j = O + s*40
	P = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(I))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+4)), uint32(J))
	Q = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(K))
	R = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+32)), uint32(R))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+24)), uint32(P))
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	T = S + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(T))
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
	y = d + 8
	ac = m.G0
	c = ac - 32
	m.G0 = c
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ad - 16
	G = *(*int64)(unsafe.Add(a, uint32(z)))
	if G&-4294967296 == -498216206336 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	o = Fn6416(m, l0, 1, z, 25355324)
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
	x = 0
	m.StepsLeft = b - 1
	Y = Fn1647(m, l, l0, d+24)
	a = m.M
	b = m.StepsLeft
	if Y == x {
		k = x
		goto c
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ao
	k = 1
	goto c
p:
	u = t
	goto q
r:
	v = base.I32_wrap_i64(g)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if X&8 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	C = Fn5683(m, l0, A, c+28)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto u
	}
v:
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F
	if E == F {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto d
n:
	A = base.I32_wrap_i64(G)
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	B = *(*int32)(unsafe.Add(a, uint32(af)))
	if base.B2i32(B == 25515568)|base.B2i32(B == 25515592) != 0 {
		goto t
	}
	goto o
u:
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	r = *(*int64)(unsafe.Add(a, uint32(ag-8)))
	if 18446743528248705024 <= uint64(r) {
		goto w
	}
	D = 0
x:
	switch D {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, c)
	a = m.M
	b = m.StepsLeft
	goto v
A:
	e = 8477382
	goto a
B:
	e = 8534366
	goto a
C:
	ah = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r))))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	e = ak
	goto a
D:
	e = 8411591
	goto a
F:
	e = 8479425
	goto a
E:
	e = 8493787
	goto a
y:
	e = 8480040
	goto a
z:
	e = 8529440
	goto a
w:
	D = base.I32_wrap_i64(int64(uint64(r)>>32)) & 15
	goto x
j:
	al = 8
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	an = am - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+8)), uint32(an))
	goto k
}
func Fn1649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, f, H, I, J, s, K, L, N, j, O, P, Q, R, S int32
	var t, k, T, U, V, u, v, W, w, l, X, Y, Z, aa, x, ab int32
	var d, ac, y, z, ad, ae, A, n, B, af, C, ag, ah, ai, aj, e int32
	var D, E, o, p, ak, al, am int32
	var q, g, i, F, r int64
	var h float64
	_, _, _ = L, P, ak
	G = m.G0
	c = G - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if f != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	t = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(base.B2i32(q == -506806140923))
	if q&-4294967296 != -498216206336 {
		goto d
	}
	k = base.I32_wrap_i64(q)
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 25377320 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if Z&48 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aa = Fn5044(m, l0, 814, 818, c+4)
	a = m.M
	b = m.StepsLeft
	o = aa
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p != 0 {
		goto j
	}
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
g:
	H = 8506455
	I = 8502333
	J = c + 16
	s = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(K) <= uint32(s) {
		goto l
	}
m:
	L = 4
	N = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	j = N + s*40
	O = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(H))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+4)), uint32(I))
	P = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(J))
	Q = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+32)), uint32(Q))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+24)), uint32(O))
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	S = R + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(S))
	goto h
l:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto m
f:
	o = 0
	goto e
d:
	x = c + 4
	ab = m.G0
	d = ab - 32
	m.G0 = d
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ac - 16
	F = *(*int64)(unsafe.Add(a, uint32(y)))
	if F&-4294967296 == -498216206336 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	n = Fn6416(m, l0, 1, y, 25355324)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = d + 32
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
	l = 0
	if base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == l)|base.B2i32(9218868437227405311 < uint64(g&9223372036854775807))|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == l)|base.F64_ne(h, base.F64_trunc(h))) == l {
		goto s
	}
	if base.F64_eq(h, h) != 0 {
		i = g
		goto b
	}
	i = 9221120237041090560
b:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	m.StepsLeft = b - 1
	X = Fn1650(m, c+20, l0, c+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(X) | -515396075520
	o = 1
	goto e
p:
	u = t
	goto q
r:
	v = base.I32_wrap_i64(g)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if W&8 != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	B = Fn5683(m, l0, z, d+28)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto u
	}
v:
	D = *(*int32)(unsafe.Add(a, uint32(d)+28))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = E
	if D == E {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	z = base.I32_wrap_i64(F)
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	A = *(*int32)(unsafe.Add(a, uint32(ae)))
	if base.B2i32(A == 25515568)|base.B2i32(A == 25515592) != 0 {
		goto t
	}
	goto o
u:
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	r = *(*int64)(unsafe.Add(a, uint32(af-8)))
	if 18446743528248705024 <= uint64(r) {
		goto w
	}
	C = 0
x:
	switch C {
	case 0, 2:
		e = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599859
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
	goto v
A:
	e = 8477382
	goto a
B:
	e = 8534366
	goto a
C:
	ag = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r))))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	e = aj
	goto a
D:
	e = 8411591
	goto a
F:
	e = 8479425
	goto a
E:
	e = 8493787
	goto a
y:
	e = 8480040
	goto a
z:
	e = 8529440
	goto a
w:
	C = base.I32_wrap_i64(int64(uint64(r)>>32)) & 15
	goto x
j:
	ak = 8
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	am = al - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+8)), uint32(am))
	goto k
}
func Fn1698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bn, h, ai, aj, bo, ak, bp, bq, v, al, br, w, bs, am, an, E int32
	var F, G, bt, c, ao, ap, aq, ar, H, e, I, bu, bv, bw, p, as int32
	var at, k, x, bx, au, by, av, bz, bA, aw, bB, ax, J, K, L, ay int32
	var az, aA, aB, bC, N, bD, aC, bE, bF, aD, O, P, Q, aE, aF, aG int32
	var aH, y, q, aI, f, bG, bH, bI, r, aJ, aK, l, z, bJ, aL, bK int32
	var aM, bL, bM, aN, bN, aO, R, S, T, aP, aQ, aR, aS, bO, U, bP int32
	var aT, bQ, bR, aU, V, W, X, aV, aW, aX, aY, A, s, g, Y, bS int32
	var bT, bU, t, aZ, a0, n, B, bV, a1, bW, a2, bX, bY, a3, bZ, a4 int32
	var Z, aa, ab, a5, a6, a7, a8, b0, ac, b1, a9, b2, b3, ba, ad, ae int32
	var af, bb, bc, bd, be, C, u, i, bf, bg, ag, b4, o, b5, j, D int32
	var d, bh, b6, b7, b8, ah, bi, bj, b9, ca, cb, cc, cd, bk int32
	var bl, bm int64
	bn = m.G0
	h = bn - 16
	m.G0 = h
	ai = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aj == 0 {
		ag = ai
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bp = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[16])))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+1888))
	v = bo
	al = aj << 3
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if bq == br {
		goto o
	}
	bf = 8
	bg = al - bf
	if bg != 0 {
		v = v + bf
		al = bg
		goto n
	}
	ag = ai
i:
	b4 = m.G0
	o = b4 - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	b5 = 45
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(b5)
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	m.StepsLeft = b - 1
	j = Fn6850(m, l0, 25372728, 8637760, o)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto p
	}
q:
	m.G0 = o + 16
	bk = j
r:
	m.G0 = h + 16
	m.StepsLeft = b
	return bk
s:
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	bk = 0
	goto r
o:
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bs&16 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	E = Fn5955(m, w, l0)
	a = m.M
	b = m.StepsLeft
	F = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	if E == 0 {
		goto s
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c = E
	ao = bt
	ap = G
	aq = F
u:
	ar = 2
	H = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[16])))
	e = *(*int32)(unsafe.Add(a, uint32(H)+972))
	if c == e {
		i = ar
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I != bu {
		goto j
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bv&8 != 0 {
		goto v
	}
w:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	as = 1024
	at = p & as
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x&as == 0 {
		goto x
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x&64 != 0 {
		goto y
	}
	N = bC
z:
	if at != 0 {
		goto A
	}
	if k == 0 {
		goto B
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p&64 != 0 {
		goto C
	}
	aD = bF
D:
	O = aD
	P = k - 1
	Q = N
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aG = base.B2i32(aE == aF)
	if aE != aF {
		y = aG
		goto f
	}
	aH = 1
	if P != 0 {
		O = O + 2
		P = P - aH
		Q = Q + aH
		goto E
	}
	y = aG
f:
	q = y
c:
	if q != 0 {
		i = ar
		goto a
	}
j:
	aI = 3
	f = *(*int32)(unsafe.Add(a, uint32(H)+272))
	if c == f {
		i = aI
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if I != bG {
		goto k
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bH&8 != 0 {
		goto F
	}
G:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = 1024
	aK = r & aJ
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&aJ == 0 {
		goto H
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z&64 != 0 {
		goto I
	}
	U = bO
J:
	if aK != 0 {
		goto K
	}
	if l == 0 {
		goto L
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if r&64 != 0 {
		goto M
	}
	aU = bR
N:
	V = aU
	W = l - 1
	X = U
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aX = base.B2i32(aV == aW)
	if aV != aW {
		A = aX
		goto g
	}
	aY = 1
	if W != 0 {
		V = V + 2
		W = W - aY
		X = X + aY
		goto O
	}
	A = aX
g:
	s = A
d:
	if s != 0 {
		i = aI
		goto a
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(H)+1768))
	if g != c {
		goto P
	}
Q:
	i = 5
a:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	ag = i
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	am = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = an
	c = w
	ao = ak
	ap = an
	aq = am
	goto u
v:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bw&8 != 0 {
		goto j
	}
	goto w
x:
	if at == 0 {
		goto R
	}
	if k == 0 {
		goto S
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p&64 != 0 {
		goto T
	}
	aw = bA
U:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x&64 != 0 {
		goto V
	}
	ax = bB
W:
	J = ax
	K = k - 1
	L = aw
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aA = base.B2i32(ay == az)
	if ay != az {
		y = aA
		goto f
	}
	aB = 1
	if K != 0 {
		J = J + 2
		K = K - aB
		L = L + aB
		goto X
	}
	y = aA
	goto f
R:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x&64 != 0 {
		goto Y
	}
	au = bx
Z:
	by = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p&64 != 0 {
		goto aa
	}
	av = by
ab:
	m.StepsLeft = b - 1
	bz = Fn1011(m, au, av, k<<1)
	a = m.M
	b = m.StepsLeft
	q = base.B2i32(bz == 0)
	goto c
Y:
	au = c + 8
	goto Z
aa:
	av = e + 8
	goto ab
S:
	q = 1
	goto c
T:
	aw = e + 8
	goto U
V:
	ax = c + 8
	goto W
y:
	N = c + 8
	goto z
A:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p&64 != 0 {
		goto ac
	}
	aC = bD
ad:
	m.StepsLeft = b - 1
	bE = Fn1011(m, N, aC, k)
	a = m.M
	b = m.StepsLeft
	q = base.B2i32(bE == 0)
	goto c
ac:
	aC = e + 8
	goto ad
B:
	q = 1
	goto c
C:
	aD = e + 8
	goto D
F:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bI&8 != 0 {
		goto k
	}
	goto G
H:
	if aK == 0 {
		goto ae
	}
	if l == 0 {
		goto af
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if r&64 != 0 {
		goto ag
	}
	aN = bM
ah:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z&64 != 0 {
		goto ai
	}
	aO = bN
aj:
	R = aO
	S = l - 1
	T = aN
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aR = base.B2i32(aP == aQ)
	if aP != aQ {
		A = aR
		goto g
	}
	aS = 1
	if S != 0 {
		R = R + 2
		S = S - aS
		T = T + aS
		goto ak
	}
	A = aR
	goto g
ae:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z&64 != 0 {
		goto al
	}
	aL = bJ
am:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if r&64 != 0 {
		goto an
	}
	aM = bK
ao:
	m.StepsLeft = b - 1
	bL = Fn1011(m, aL, aM, l<<1)
	a = m.M
	b = m.StepsLeft
	s = base.B2i32(bL == 0)
	goto d
al:
	aL = c + 8
	goto am
an:
	aM = f + 8
	goto ao
af:
	s = 1
	goto d
ag:
	aN = f + 8
	goto ah
ai:
	aO = c + 8
	goto aj
I:
	U = c + 8
	goto J
K:
	bP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if r&64 != 0 {
		goto ap
	}
	aT = bP
aq:
	m.StepsLeft = b - 1
	bQ = Fn1011(m, U, aT, l)
	a = m.M
	b = m.StepsLeft
	s = base.B2i32(bQ == 0)
	goto d
ap:
	aT = f + 8
	goto aq
L:
	s = 1
	goto d
M:
	aU = f + 8
	goto N
P:
	Y = 0
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if I != bS {
		i = Y
		goto a
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bT&8 != 0 {
		goto ar
	}
as:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = 1024
	a0 = t & aZ
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B&aZ == 0 {
		goto at
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B&64 != 0 {
		goto au
	}
	ac = b0
av:
	if a0 != 0 {
		goto aw
	}
	if n == 0 {
		goto ax
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if t&64 != 0 {
		goto ay
	}
	ba = b3
az:
	ad = ba
	ae = n - 1
	af = ac
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bd = base.B2i32(bb == bc)
	if bb != bc {
		C = bd
		goto h
	}
	be = 1
	if ae != 0 {
		ad = ad + 2
		ae = ae - be
		af = af + be
		goto aA
	}
	C = bd
h:
	u = C
e:
	if u == 0 {
		i = Y
		goto a
	}
	goto Q
ar:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bU&8 != 0 {
		i = Y
		goto a
	}
	goto as
at:
	if a0 == 0 {
		goto aB
	}
	if n == 0 {
		goto aC
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if t&64 != 0 {
		goto aD
	}
	a3 = bY
aE:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B&64 != 0 {
		goto aF
	}
	a4 = bZ
aG:
	Z = a4
	aa = n - 1
	ab = a3
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	a7 = base.B2i32(a5 == a6)
	if a5 != a6 {
		C = a7
		goto h
	}
	a8 = 1
	if aa != 0 {
		Z = Z + 2
		aa = aa - a8
		ab = ab + a8
		goto aH
	}
	C = a7
	goto h
aB:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B&64 != 0 {
		goto aI
	}
	a1 = bV
aJ:
	bW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if t&64 != 0 {
		goto aK
	}
	a2 = bW
aL:
	m.StepsLeft = b - 1
	bX = Fn1011(m, a1, a2, n<<1)
	a = m.M
	b = m.StepsLeft
	u = base.B2i32(bX == 0)
	goto e
aI:
	a1 = c + 8
	goto aJ
aK:
	a2 = g + 8
	goto aL
aC:
	u = 1
	goto e
aD:
	a3 = g + 8
	goto aE
aF:
	a4 = c + 8
	goto aG
au:
	ac = c + 8
	goto av
aw:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if t&64 != 0 {
		goto aM
	}
	a9 = b1
aN:
	m.StepsLeft = b - 1
	b2 = Fn1011(m, ac, a9, n)
	a = m.M
	b = m.StepsLeft
	u = base.B2i32(b2 == 0)
	goto e
aM:
	a9 = g + 8
	goto aN
ax:
	u = 1
	goto e
ay:
	ba = g + 8
	goto az
aO:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D != 0 {
		goto aP
	}
	bl = -532575944704
aQ:
	*(*int64)(unsafe.Add(a, uint32(j+16))) = bl
	if D == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(D&-1048576)))
	if d == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if bh != j {
		goto aR
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+192))
	switch b6 {
	case 0:
		goto aS
	case 1:
		goto aT
	default:
	}
aR:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if b9 != 1 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if ca != 0 {
		goto b
	}
	if bh != 0 {
		goto aU
	}
l:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = j
	cc = *(*int32)(unsafe.Add(a, uint32(d)+172))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(cc) < uint32(cd) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
b:
	bm = -541165879296
	*(*int64)(unsafe.Add(a, uint32(j+40))) = base.I64_extend_i32_u(l3) | bm
	*(*int64)(unsafe.Add(a, uint32(j+32))) = base.I64_extend_i32_u(ag) | bm
	goto q
aP:
	bl = base.I64_extend_i32_u(D) | -489626271744
	goto aQ
m:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	bi = 1
	if uint32(ah) <= uint32(bi) {
		goto aV
	}
	bj = ah
aW:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = bj
	goto b
aS:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ah = b8
	goto m
aT:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ah = b7 + 1
	goto m
aV:
	bj = bi
	goto aW
aU:
	m.StepsLeft = b - 1
	cb = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if cb == 0 {
		goto aO
	}
	goto l
	goto l
}
func Fn1738(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, C, s, D, i, g, h, E, j, F, G, H, I, J, K, L int32
	var N, O, P, b, t, f, u, Q, R, v, k, l, n, w, S, T int32
	var U, V, W, X, x, Y, Z, d, y, aa, ab, ac, ad, ae, o, z int32
	var af, ag, ah, p, ai, aj, ak, e, q, al int32
	var A, r int64
	_, _ = Z, ai
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	s = int32(uint32(C)>>6) & 31
	if uint32(l1) < uint32(s) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = D + (l1-s)<<3
f:
	A = *(*int64)(unsafe.Add(a, uint32(i)))
	if uint64(A) < 18446743571198377984 {
		goto b
	}
	g = base.I32_wrap_i64(A)
	h = g & -1048576
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+32))
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	if F == 0 {
		goto b
	}
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(G)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if H == 1 {
		goto g
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[5])))
	m.StepsLeft = c - 1
	Fn3508(m, N, g, P)
	a = m.M
	c = m.StepsLeft
b:
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(i))) = r
	if uint64(r) < 18446743571198377984 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)&-1048576)))
	if b == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if t != l0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if uint32(l1) < uint32(f) {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+196))
	v = R + f
	if uint32(v) < uint32(l1) {
		goto c
	}
	k = l1 + 1
	l = v
j:
	if uint32(l1) < uint32(f) {
		goto k
	}
	n = f
l:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n
	if uint32(k) < uint32(l) {
		goto m
	}
	w = k
n:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = w - n
	m.StepsLeft = c
	return
e:
	i = l0 + l1<<3 + 16
	goto f
g:
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+68))
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K+172)))
	if J != L {
		goto b
	}
	goto h
o:
	ak = m.G0
	e = ak - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8579281
	q = e + 32
	m.StepsLeft = c - 1
	Fn3720(m, q, 8452071, e+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	al = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = c - 1
	Fn973(m, al, 8631474, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = q
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return
c:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if S != 1 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if T != 0 {
		goto a
	}
	if t != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l0
	V = *(*int32)(unsafe.Add(a, uint32(b)+172))
	W = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(V) < uint32(W) {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if X == 0 {
		goto r
	}
s:
	d = *(*int32)(unsafe.Add(a, uint32(b)+256))
	y = *(*int32)(unsafe.Add(a, uint32(d)+144))
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+968))
	if ab == 3 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if ac != 99 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = ae - 1
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(z) <= uint32(o) {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(af+o<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = ag - -1048576
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	p = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	ai = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(p)+1260)), base.Ui32(int32(1))))
	aj = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+1276)), uint32(aj))
	m.StepsLeft = c - 1
	Fn7353(m, p)
	a = m.M
	c = m.StepsLeft
d:
	goto a
i:
	u = l1 + 1
	if uint32(u) < uint32(f) {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+196))
	k = u
	l = Q + f
	goto j
k:
	n = l1
	goto l
m:
	w = l
	goto n
p:
	m.StepsLeft = c - 1
	U = Fn1126(m, b+160, b+188)
	a = m.M
	c = m.StepsLeft
	if U == 0 {
		goto o
	}
	goto q
r:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(x)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Z = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(Y)+2284)), base.Ui32(x)))
	goto s
t:
	m.StepsLeft = c - 1
	Fn10874(m, o, z)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1796(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bf, b, bg, bh, bi, bj, bk, S, w, bl, bm, bn, T, bo, bp, x int32
	var bq, U, V, W, X, br, bs, y, bt, Y, Z, aa, ab, bu, bv, z int32
	var bw, ac, ad, ae, A, bx, af, ag, ah, ai, by, bz, s, bA, aj, ak int32
	var al, bB, am, an, ao, ap, bC, bD, B, bE, aq, ar, as, t, bF, at int32
	var au, av, bG, aw, ax, ay, az, bH, bI, l, bJ, aA, aB, aC, bK, aD int32
	var aE, aF, bL, aG, aH, aI, aJ, bM, bN, f, h, aK, C, d, n, bO int32
	var D, aL, bP, aM, aN, bQ, E, bR, o, aO, F, aP, aQ, bS, bT, aR int32
	var bU, bV, bW, bX, i, bY, G, aS, aT, bZ, aU, b0, H, aV, aW, b1 int32
	var b2, aX, aY, b3, u, I, aZ, b4, J, b5, j, e, p, b6, K, a0 int32
	var b7, a1, a2, b8, L, b9, q, a3, N, a4, a5, ca, cb, a6, cc, cd int32
	var ce, cf, k, cg, O, a7, a8, ch, a9, ci, P, ba, bb, cj, ck, bc int32
	var bd, cl, v, Q, be, cm, R, cn, g, co, cp, r int32
	var cq, cr, cs, ct int64
	bf = m.G0
	b = bf - 32
	m.G0 = b
	if uint32(l1) <= 255 {
		goto k
	}
	if uint32(l1) <= 999999 {
		goto l
	}
	if uint32(l1) <= 99999999 {
		goto m
	}
	B = base.I32_div_u_s(l1, int32(100000000))
	if uint32(l1) <= 999999999 {
		goto n
	}
	l = 1
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(l)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bJ)
	aA = l1 - B*100000000
	aB = 1000000
	aC = base.I32_div_u_s(aA, aB)
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<(uint(l)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bK)
	aD = aA - aC*aB
	aE = 10000
	aF = base.I32_div_u_s(aD, aE)
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<(uint(l)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bL)
	aG = aD - aF*aE
	aH = 65535
	aI = 100
	aJ = base.I32_div_u_s(aG&aH, aI)
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<(uint(l)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bM)
	bN = int32(*(*uint16)(unsafe.Add(a, uint32((aG-aJ*aI)&aH<<(uint(l)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bN)
	f = b + 10
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1312)))
	C = f - b
	if uint32(C) <= 8 {
		goto o
	}
	if aK != 0 {
		goto p
	}
	m.StepsLeft = c - 1
	cn = Fn3396(m, l0, 43)
	a = m.M
	c = m.StepsLeft
	g = cn
g:
	if g != 0 {
		goto q
	}
	r = 0
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return r
k:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[18])))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+l1<<2)+uint32(_consts[19])))
	r = bi
	goto b
l:
	if uint32(l1) <= 9999 {
		goto r
	}
	x = base.I32_div_u_s(l1, int32(10000))
	if uint32(l1) <= 99999 {
		goto s
	}
	y = 1
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(x<<(uint(y)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bt)
	Y = l1 - x*10000
	Z = 65535
	aa = 100
	ab = base.I32_div_u_s(Y&Z, aa)
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<(uint(y)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bu)
	bv = int32(*(*uint16)(unsafe.Add(a, uint32((Y-ab*aa)&Z<<(uint(y)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bv)
	f = b + 6
	goto a
r:
	if uint32(l1) <= 99 {
		goto t
	}
	S = l1 & 65535
	w = base.I32_div_u_s(S, int32(100))
	if uint32(l1) <= 999 {
		goto u
	}
	T = 1
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(w<<(uint(T)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bo)
	bp = int32(*(*uint16)(unsafe.Add(a, uint32((l1-w*100)&65535<<(uint(T)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bp)
	f = b + 4
	goto a
t:
	if !(uint32(l1) <= 9) {
		bk = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<1)+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bk)
		f = b + 2
		goto a
	}
	bj = l1 | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bj)
	f = b + 1
	goto a
u:
	bl = w | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bl)
	bm = base.I32_rem_u_s(S, int32(100))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(bm<<1)+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bn)
	f = b + 3
	goto a
s:
	bq = x | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bq)
	U = base.I32_rem_u_s(l1, int32(10000))
	V = 100
	W = base.I32_div_u_s(U, V)
	X = 1
	br = int32(*(*uint16)(unsafe.Add(a, uint32(W<<(uint(X)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(br)
	bs = int32(*(*uint16)(unsafe.Add(a, uint32((U-W*V)&65535<<(uint(X)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bs)
	f = b + 5
	goto a
m:
	z = base.I32_div_u_s(l1, int32(1000000))
	if !(uint32(l1) <= 9999999) {
		s = 1
		bA = int32(*(*uint16)(unsafe.Add(a, uint32(z<<(uint(s)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bA)
		aj = l1 - z*1000000
		ak = 10000
		al = base.I32_div_u_s(aj, ak)
		bB = int32(*(*uint16)(unsafe.Add(a, uint32(al<<(uint(s)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bB)
		am = aj - al*ak
		an = 65535
		ao = 100
		ap = base.I32_div_u_s(am&an, ao)
		bC = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<(uint(s)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bC)
		bD = int32(*(*uint16)(unsafe.Add(a, uint32((am-ap*ao)&an<<(uint(s)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bD)
		f = b + 8
		goto a
	}
	bw = z + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bw)
	ac = base.I32_rem_u_s(l1, int32(1000000))
	ad = 10000
	ae = base.I32_div_u_s(ac, ad)
	A = 1
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<(uint(A)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bx)
	af = ac - ae*ad
	ag = 65535
	ah = 100
	ai = base.I32_div_u_s(af&ag, ah)
	by = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<(uint(A)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(by)
	bz = int32(*(*uint16)(unsafe.Add(a, uint32((af-ai*ah)&ag<<(uint(A)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(bz)
	f = b + 7
	goto a
n:
	bE = B | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bE)
	aq = base.I32_rem_u_s(l1, int32(100000000))
	ar = 1000000
	as = base.I32_div_u_s(aq, ar)
	t = 1
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(as<<(uint(t)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bF)
	at = aq - as*ar
	au = 10000
	av = base.I32_div_u_s(at, au)
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(av<<(uint(t)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bG)
	aw = at - av*au
	ax = 65535
	ay = 100
	az = base.I32_div_u_s(aw&ax, ay)
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(az<<(uint(t)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(bH)
	bI = int32(*(*uint16)(unsafe.Add(a, uint32((aw-az*ay)&ax<<(uint(t)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(bI)
	f = b + 9
	goto a
q:
	cp = 1232
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(cp))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	cr = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ct
	r = g
	goto b
v:
	co = 1104
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(co))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	cq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cq
	r = j
	goto b
o:
	if aK != 0 {
		goto w
	}
	m.StepsLeft = c - 1
	b5 = Fn3396(m, l0, 44)
	a = m.M
	c = m.StepsLeft
	j = b5
h:
	if j != 0 {
		goto v
	}
	r = 0
	goto b
w:
	d = h + 1448
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = D + 24
	if uint32(aL) <= uint32(bO) {
		goto x
	}
	E = 2
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = c - 1
	aO = Fn3680(m, o)
	a = m.M
	c = m.StepsLeft
	if aO == 99 {
		goto y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if bU != 0 {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = c - 1
	Fn3483(m, bV+832, aO)
	a = m.M
	c = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, _consts[20]))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bR+bW))))
	if bX != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = G + 8
	aT = G + 24
	if uint32(aT) <= uint32(bY) {
		goto z
	}
	m.StepsLeft = c - 1
	b0 = Fn3680(m, i)
	a = m.M
	c = m.StepsLeft
	if b0 != 99 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	aV = H + 8
	aW = H + 24
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(b1) < uint32(aW) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	*(*int32)(unsafe.Add(a, uint32(H))) = E | d
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aX
	if aX != 200 {
		u = aV
		goto d
	}
	aY = aV
A:
	I = i
	aZ = aY
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(I)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(I)+156)) = d
	J = aZ
i:
	j = J
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	*(*int32)(unsafe.Add(a, uint32(D))) = d | 2
	bP = *(*int32)(unsafe.Add(a, uint32(h)+1464))
	aM = bP + 1
	*(*int32)(unsafe.Add(a, uint32(h)+1464)) = aM
	aN = D + 8
	if aM != 200 {
		j = aN
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+156))
	*(*int32)(unsafe.Add(a, uint32(h)+1456)) = bQ
	*(*int32)(unsafe.Add(a, uint32(n)+156)) = d
	j = aN
	goto h
d:
	J = u
	goto i
y:
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	aP = F + 8
	aQ = F + 24
	bS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(bS) < uint32(aQ) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	*(*int32)(unsafe.Add(a, uint32(F))) = E | d
	bT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = bT + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aR
	if aR != 200 {
		u = aP
		goto d
	}
	I = o
	aZ = aP
	goto B
C:
	J = 0
	goto i
c:
	m.StepsLeft = c - 1
	b3 = Fn3396(m, l0, 44)
	a = m.M
	c = m.StepsLeft
	u = b3
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	*(*int32)(unsafe.Add(a, uint32(G))) = E | d
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aU
	if aU == 200 {
		aY = aS
		goto A
	}
	u = aS
	goto d
p:
	e = h + 1448
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = K + 40
	if uint32(a0) <= uint32(b6) {
		goto D
	}
	L = 2
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = c - 1
	a3 = Fn3680(m, q)
	a = m.M
	c = m.StepsLeft
	if a3 == 99 {
		goto E
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if cc != 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = c - 1
	Fn3483(m, cd+832, a3)
	a = m.M
	c = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, _consts[20]))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b9+ce))))
	if cf != 1 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	a7 = O + 8
	a8 = O + 40
	if uint32(a8) <= uint32(cg) {
		goto F
	}
	m.StepsLeft = c - 1
	ci = Fn3680(m, k)
	a = m.M
	c = m.StepsLeft
	if ci != 99 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = P + 8
	bb = P + 40
	cj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(cj) < uint32(bb) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	*(*int32)(unsafe.Add(a, uint32(P))) = L | e
	ck = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bc = ck + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bc
	if bc != 200 {
		v = ba
		goto f
	}
	bd = ba
G:
	Q = k
	be = bd
H:
	cm = *(*int32)(unsafe.Add(a, uint32(Q)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(Q)+156)) = e
	R = be
j:
	g = R
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	*(*int32)(unsafe.Add(a, uint32(K))) = e | 2
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+1464))
	a1 = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(h)+1464)) = a1
	a2 = K + 8
	if a1 != 200 {
		g = a2
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+156))
	*(*int32)(unsafe.Add(a, uint32(h)+1456)) = b8
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = e
	g = a2
	goto g
f:
	R = v
	goto j
E:
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	a4 = N + 8
	a5 = N + 40
	ca = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(ca) < uint32(a5) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	*(*int32)(unsafe.Add(a, uint32(N))) = L | e
	cb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a6 = cb + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a6
	if a6 != 200 {
		v = a4
		goto f
	}
	Q = q
	be = a4
	goto H
I:
	R = 0
	goto j
e:
	m.StepsLeft = c - 1
	cl = Fn3396(m, l0, 43)
	a = m.M
	c = m.StepsLeft
	v = cl
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	*(*int32)(unsafe.Add(a, uint32(O))) = L | e
	ch = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a9 = ch + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a9
	if a9 == 200 {
		bd = a7
		goto G
	}
	v = a7
	goto f
}
func Fn1926(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, g, e, s, l, L, t, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, N, u, O, h, aT, aU, c, aV, i, P, v, Q, n, R, S int32
	var T, U, w, V, W, X, aW, Y, Z, aa, ab, ac, x, y, z, ad int32
	var aX, ae, af, ag, A, B, ah, aY, aZ, ai, aj, a0, a1, o, a2, f int32
	var p, ak, C, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, al, D, am int32
	var j, bd, be, d, bf, k, an, E, ao, q, ap, aq, ar, as, F, at int32
	var au, av, bg, aw, ax, ay, az, aA, G, H, I, aB, bh, aC, aD, aE int32
	var J, K, aF, bi, bj, aG, aH, bk, bl, r, bm int32
	_, _ = a2, bm
	aI = m.G0
	g = aI - 16
	m.G0 = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto a
	}
	s = l0 + 4
	l = e & -1048576
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if L == 0 {
		goto g
	}
	h = L
h:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if aT != 1 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)+156))
	if s == aU {
		goto i
	}
	c = h + 128
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aV == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = -2
	v = *(*int32)(unsafe.Add(a, uint32(g+8)))
	Q = v * -480352335
	if uint32(Q) <= 1 {
		goto j
	}
	n = Q & P
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	S = int32(uint32(n) >> (uint(R) % 32))
	T = S << 2
	U = i + T
	w = *(*int32)(unsafe.Add(a, uint32(U)))
	if w == 0 {
		goto a
	}
	V = 32 - R
	if i != 0 {
		goto l
	}
	W = 0
m:
	X = i + W<<2
	if n == w&-2 {
		goto n
	}
o:
	Y = -1
	Z = int32(int64(Y<<(uint(V)%32)) ^ int64(Y))
	aa = Z & (S + 1)
	ab = i + aa<<2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == 0 {
		goto a
	}
	x = 2
	y = ac
	z = aa
	ad = ab
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == y&-2 {
		goto q
	}
r:
	ae = (x + z) & Z
	af = i + ae<<2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag != 0 {
		x = x + 1
		y = ag
		z = ae
		ad = af
		goto p
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto b
	}
	p = f & -1048576
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if ak == 0 {
		goto s
	}
	j = ak
t:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if bd != 1 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)+156))
	if l0 == be {
		goto u
	}
	d = j + 128
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bf == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = -2
	E = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ao = E * -480352335
	if uint32(ao) <= 1 {
		goto v
	}
	q = ao & an
w:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aq = int32(uint32(q) >> (uint(ap) % 32))
	ar = aq << 2
	as = k + ar
	F = *(*int32)(unsafe.Add(a, uint32(as)))
	if F == 0 {
		goto b
	}
	at = 32 - ap
	if k != 0 {
		goto x
	}
	au = 0
y:
	av = k + au<<2
	if q == F&-2 {
		goto z
	}
A:
	aw = -1
	ax = int32(int64(aw<<(uint(at)%32)) ^ int64(aw))
	ay = ax & (aq + 1)
	az = k + ay<<2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == 0 {
		goto b
	}
	G = 2
	H = aA
	I = ay
	aB = az
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == H&-2 {
		goto C
	}
D:
	aC = (G + I) & ax
	aD = k + aC<<2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE != 0 {
		G = G + 1
		H = aE
		I = aC
		aB = aD
		goto B
	}
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
g:
	t = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if aJ == 0 {
		goto a
	}
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(aK)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		u = e
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if aL == 1 {
		goto E
	}
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, aQ, e, aS)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N == 0 {
		goto a
	}
	u = N
c:
	O = *(*int32)(unsafe.Add(a, uint32(u&-1048576)))
	if O == 0 {
		goto a
	}
	h = O
	goto h
E:
	aM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO+172)))
	if aN != aP {
		u = e
		goto c
	}
	goto F
i:
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = 0
	goto a
j:
	n = P
	goto k
l:
	W = int32(1) << (uint(V) % 32)
	goto m
d:
	if uint32(A) < 2 {
		goto a
	}
	if A&1 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = 1
	aj = aZ - ai
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 != 0 {
		goto I
	}
	o = 0
J:
	if base.B2i32(uint32(o) < 5)|base.B2i32(uint32(int32(uint32(o)>>2)) < uint32(aj)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a2 = Fn1135(m, c, int32(uint32(o)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
n:
	aW = *(*int32)(unsafe.Add(a, uint32(T+X)))
	if aW == v {
		A = w
		B = U
		goto d
	}
	goto o
q:
	aX = *(*int32)(unsafe.Add(a, uint32(X+z<<2)))
	if aX == v {
		A = y
		B = ad
		goto d
	}
	goto r
G:
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ah
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aY + ah
	goto H
I:
	o = ai << (uint(32-a0) % 32)
	goto J
s:
	C = *(*int32)(unsafe.Add(a, uint32(p)+32))
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	if a3 == 0 {
		goto b
	}
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(a4)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		D = f
		goto e
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if a5 == 1 {
		goto K
	}
L:
	ba = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, ba, f, bc)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al == 0 {
		goto b
	}
	D = al
e:
	am = *(*int32)(unsafe.Add(a, uint32(D&-1048576)))
	if am == 0 {
		goto b
	}
	j = am
	goto t
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+68))
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+172)))
	if a7 != a9 {
		D = f
		goto e
	}
	goto L
u:
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = 0
	goto b
v:
	q = an
	goto w
x:
	au = int32(1) << (uint(at) % 32)
	goto y
f:
	if uint32(J) < 2 {
		goto b
	}
	if J&1 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
N:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = 1
	aH = bj - aG
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aH
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bl != 0 {
		goto O
	}
	r = 0
P:
	if base.B2i32(uint32(r) < 5)|base.B2i32(uint32(int32(uint32(r)>>2)) < uint32(aH)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bm = Fn1135(m, d, int32(uint32(r)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
z:
	bg = *(*int32)(unsafe.Add(a, uint32(ar+av)))
	if bg == E {
		J = F
		K = as
		goto f
	}
	goto A
C:
	bh = *(*int32)(unsafe.Add(a, uint32(av+I<<2)))
	if bh == E {
		J = H
		K = aB
		goto f
	}
	goto D
M:
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = aF
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bi + aF
	goto N
O:
	r = aG << (uint(32-bk) % 32)
	goto P
}
func Fn2011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, y, r, G, i, s, H, j, c, z, k, t, I, A, d, l int32
	var u, J, B, p, v, n, K, C, L, N, D, e, q, w, o, O int32
	var E, P, Q, F, x, g, f, R int32
	h = 0
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	if y&16 == h {
		goto f
	}
	i = l1
	s = y
g:
	H = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if s&64 != 0 {
		goto h
	}
	j = H
i:
	c = *(*int32)(unsafe.Add(b, uint32(i)+4))
	z = l2 & base.B2i32(c != 0)
	if s&1024 != 0 {
		goto j
	}
	if z == 0 {
		e = h
		goto b
	}
	p = h
	v = j
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint16)(unsafe.Add(b, uint32(v))))
	if uint32(n) <= 127 {
		goto l
	}
	if n == 160 {
		goto d
	}
	C = 6
	L = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(n)>>(uint(C)%32)))+uint32(_consts[21]))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(n&63|L<<(uint(C)%32))+uint32(_consts[22]))))
	if N != 1 {
		e = p
		goto b
	}
d:
	D = p + 1
	if c != D {
		p = D
		v = v + 2
		goto k
	}
	e = c
b:
	if base.B2i32(l3 == 0)|base.B2i32(uint32(c) <= uint32(e)) != 0 {
		g = c
		f = e
		goto a
	}
	q = c
	w = c<<1 + j - 2
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(w))))
	if uint32(o) <= 127 {
		goto n
	}
	if o == 160 {
		goto e
	}
	E = 6
	P = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(o)>>(uint(E)%32)))+uint32(_consts[21]))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(o&63|P<<(uint(E)%32))+uint32(_consts[22]))))
	if Q != 1 {
		g = q
		f = e
		goto a
	}
e:
	F = q - 1
	if uint32(e) < uint32(F) {
		q = F
		w = w - 2
		goto m
	}
	x = e
o:
	g = x
	f = x
a:
	m.StepsLeft = a - 1
	R = Fn5972(m, l0, i, f, g-f, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return R
f:
	m.StepsLeft = a - 1
	r = Fn5955(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		G = *(*int32)(unsafe.Add(b, uint32(r)))
		i = r
		s = G
		goto g
	}
	m.StepsLeft = a
	return 0
h:
	j = i + 8
	goto i
j:
	if z == 0 {
		d = h
		goto c
	}
	k = h
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*int8)(unsafe.Add(b, uint32(k+j))))
	if 0 <= t {
		goto q
	}
	if t != -96 {
		d = k
		goto c
	}
r:
	A = k + 1
	if c != A {
		k = A
		goto p
	}
	d = c
c:
	if base.B2i32(l3 == 0)|base.B2i32(uint32(c) <= uint32(d)) != 0 {
		g = c
		f = d
		goto a
	}
	l = c
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*int8)(unsafe.Add(b, uint32(j-1+l))))
	if 0 <= u {
		goto t
	}
	if u != -96 {
		g = l
		f = d
		goto a
	}
u:
	B = l - 1
	if uint32(d) < uint32(B) {
		l = B
		goto s
	}
	x = d
	goto o
q:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(t)+uint32(_consts[23]))))
	if I != 0 {
		goto r
	}
	d = k
	goto c
t:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[23]))))
	if J != 0 {
		goto u
	}
	g = l
	f = d
	goto a
l:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[23]))))
	if K != 0 {
		goto d
	}
	e = p
	goto b
n:
	O = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[23]))))
	if O != 0 {
		goto e
	}
	g = q
	f = e
	goto a
}
func Fn2230(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, G, c, H, I, e, J, r, s, t, K, h, u, i, j, k int32
	var g, v, l, n, w, x, L, d, y, z, A, N, B, C, D, O int32
	var f, o, E, p, F int32
	var P, Q int64
	q = 0
	G = m.G0
	c = G - 80
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+92))
	m.StepsLeft = b - 1
	e = m.T0[I].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25543456
	m.StepsLeft = b - 1
	Fn8478(m, c+28, l1+200)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8465092
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = e
	if e != 0 {
		goto d
	}
	r = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = r
	P = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	m.StepsLeft = b - 1
	Fn8497(m, c+24, c+16, c+8, c+60)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 0 < s {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if base.B2i32(h == 0)|base.B2i32(h != u) != 0 {
		l = h
		n = u
		goto c
	}
	i = e + 1
	j = 8505264
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if g == 0 {
		l = g
		n = k
		goto c
	}
	v = 1
	if g == k {
		i = i + v
		j = j + v
		goto g
	}
	l = g
	n = k
c:
	w = l - n
	m.StepsLeft = b - 1
	x = Fn1061(m, 240)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	d = Fn8958(m, x, K, c+24, c+60)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto i
	}
	y = 10
j:
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = 0
	if w != 0 {
		goto k
	}
	z = 25390136
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if A <= 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if A == 7 {
		goto n
	}
	B = 4
o:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25388240
	C = *(*int32)(unsafe.Add(a, uint32(d)+232))
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = 0
	if C != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	D = Fn8959(m, d)
	a = m.M
	b = m.StepsLeft
	if D != 25542640 {
		goto r
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25543456
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if O != 2 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = 0
	if base.B2i32(o == E)|base.B2i32(o == 25542640) == E {
		goto s
	}
t:
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = 0
	if base.B2i32(p == F)|base.B2i32(p == 25542640) == F {
		goto u
	}
v:
	if f == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	J = Fn1018(m, e)
	a = m.M
	b = m.StepsLeft
	r = J
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if s == 7 {
		goto w
	}
	t = 4
x:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(t)
	goto a
w:
	t = 2
	goto x
h:
	L = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	y = 9
	goto j
k:
	z = 25390384
	goto l
m:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto a
n:
	B = 2
	goto o
p:
	m.StepsLeft = b - 1
	Fn353(m, C)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto v
}
func Fn2242(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, J, b, o, p, q, K, d, L, r, h, s, N, O, t, u int32
	var v, P, w, x, l, f, Q, R, S, T, U, y, i, z, V, W int32
	var X, A, B, Y, Z, C, aa, ab, ac, ad, D, j, n, ae, E, F int32
	var af, ag, G, k, H, ah, I, ai, aj, e int32
	var ak, al, am, an, ao int64
	_, _ = P, ae
	g = 0
	J = m.G0
	b = J - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 3
	o = 12
	if o <= l3 {
		goto e
	}
	p = l3
f:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p<<2 + 8576803
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l1
	ak = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	q = 1
	m.StepsLeft = c - 1
	Fn361(m, b+72, b+48, l2, b+40, q, l0)
	a = m.M
	c = m.StepsLeft
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if K != q {
		e = g
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d == 0 {
		e = g
		goto a
	}
	L = m.G0
	r = 16
	h = L - r
	m.G0 = h
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s+9))))
	m.StepsLeft = c - 1
	Fn347(m, h+3, N, O, d)
	a = m.M
	c = m.StepsLeft
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	m.G0 = h + r
	if t == l3 {
		goto g
	}
	u = base.I32_wrap_i64(int64(uint64(l1) >> 32))
	v = base.I32_wrap_i64(l1)
	if l3 < t {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if B != Y {
		goto c
	}
	switch B - 1 {
	case 0, 2:
		goto i
	case 1, 3:
		goto j
	default:
	case 5:
		goto k
	case 7:
		goto l
	}
m:
	j = 12
b:
	if j != 13 {
		k = d
		H = g
		goto n
	}
	n = d
d:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	ae = base.B2i32(1 < l3)
	if 1 < l3 {
		goto o
	}
	E = 3
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	if 1 < l3 {
		goto q
	}
	F = 48
r:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3<<2 + F + 8576803
	an = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	m.StepsLeft = c - 1
	Fn361(m, b+72, b+16, l2, b+8, 1, l0)
	a = m.M
	c = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if ag != 0 {
		goto s
	}
	G = 0
t:
	k = n
	H = G
n:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+16))
	I = 1
	ai = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ah))), base.Ui32(I)))
	if ai == I {
		goto u
	}
v:
	m.StepsLeft = c - 1
	Fn1062(m, k)
	a = m.M
	c = m.StepsLeft
	e = H
a:
	m.G0 = b + 80
	m.StepsLeft = c
	return e
e:
	p = o
	goto f
g:
	e = d
	goto a
h:
	if l3 < 3 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	P = base.B2i32(14 < uint32(l3))
	if 14 < uint32(l3) {
		goto x
	}
	w = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	if 14 < uint32(l3) {
		goto z
	}
	x = -4
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3<<2 + x + 8576803
	al = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	l = 1
	m.StepsLeft = c - 1
	Fn361(m, b+72, b+32, l2, b+24, l, l0)
	a = m.M
	c = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(R))), base.Ui32(l)))
	if S == l {
		goto B
	}
C:
	m.StepsLeft = c - 1
	Fn1062(m, d)
	a = m.M
	c = m.StepsLeft
	if base.B2i32(f == 0)|base.B2i32(Q != 1) != 0 {
		e = g
		goto a
	}
	U = m.G0
	y = 16
	i = U - y
	m.G0 = i
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(z+9))))
	m.StepsLeft = c - 1
	Fn347(m, i+3, V, W, f)
	a = m.M
	c = m.StepsLeft
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	m.G0 = i + y
	if X != l3 {
		n = f
		goto d
	}
	e = f
	goto a
w:
	n = d
	goto d
x:
	w = 4
	goto y
z:
	x = -56
	goto A
B:
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = c - 1
	Fn349(m, T)
	a = m.M
	c = m.StepsLeft
	goto C
i:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ac<<3&8|int32(uint32(ad)>>5) != 0 {
		goto D
	}
	D = 12
E:
	j = D
	goto b
c:
	m.StepsLeft = c - 1
	Fn197(m, 21525133, 75, 21525252)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(A+9))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aa != ab {
		goto c
	}
	goto m
k:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if 6 < uint32(Z) {
		goto F
	}
	C = 12
G:
	j = C
	goto b
j:
	j = 13
	goto b
F:
	C = 13
	goto G
D:
	D = 13
	goto E
o:
	E = 4
	goto p
q:
	F = -4
	goto r
s:
	G = af
	goto t
u:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = c - 1
	Fn349(m, aj)
	a = m.M
	c = m.StepsLeft
	goto v
}
func Fn2325(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, h, G, i, X, d, j, H, I, J, k, e, K, l, Y int32
	var n, c, Z, L, aa, ab, o, p, ac, q, ad, ae, af, ag, ah, ai int32
	var aj, f, r, ak, s, t, N, u, v, al, O, P, w, x, am, an int32
	var ao, ap, aq, ar, as, at, g, y, au, av, Q, z, A, B, C, aw int32
	var R, S, T, ax, U, V, W, D int32
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F == 4 {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto l
	}
	if 268435455 < uint32(d) {
		goto m
	}
	j = 1
	H = 3
	I = d << (uint(H) % 32)
	J = d
	k = d<<(uint(j)%32) | base.B2i32(uint32(H) < uint32(j<<(uint(0-base.I32_clz(I-j))%32)-I))
n:
	e = k << 2
	m.StepsLeft = b - 1
	K = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		Q = J
		z = F
		A = K
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l&1 != 0 {
		goto o
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+73)) = uint8(Y)
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return D
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	D = 1
	goto a
f:
	if Q == 0 {
		goto p
	}
	B = A
	C = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aw
	R = 4
	S = C + R
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(S) < uint32(T+ax<<2) {
		B = B + R
		C = S
		goto q
	}
	U = T
r:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	V = A
	W = k
	goto g
o:
	w = 0
	x = l & -2
	am = *(*int32)(unsafe.Add(a, uint32(x)+112))
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an+172)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+112))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+968))
	if aq != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, am+832)
	a = m.M
	b = m.StepsLeft
	switch w {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if N != 0 {
		goto v
	}
w:
	V = t
	W = E
	goto g
x:
	o = 0
	p = i & -2
	ac = *(*int32)(unsafe.Add(a, uint32(p)+112))
	q = 4
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+968))
	if ag != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, ac+832)
	a = m.M
	b = m.StepsLeft
	switch o {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h = 4
	m.StepsLeft = b - 1
	G = Fn1061(m, h)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		s = h
		t = G
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i&1 != 0 {
		goto x
	}
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+73)) = uint8(X)
	m.StepsLeft = b
	return 0
m:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n&1 != 0 {
		goto B
	}
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+74)) = uint8(ab)
	m.StepsLeft = b
	return 0
l:
	J = 0
	k = E
	goto n
B:
	c = n & -2
	if c != 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return 0
C:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+160))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = Z + L
	m.StepsLeft = b - 1
	Fn1069(m, c, 129, 0)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aa - L
	goto D
E:
	if r == 0 {
		D = o
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	s = ak
	t = r
	goto h
i:
	goto E
c:
	r = 0
	goto i
d:
	if f != 0 {
		r = f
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
y:
	m.StepsLeft = b - 1
	aj = Fn1061(m, q)
	a = m.M
	b = m.StepsLeft
	f = aj
	goto d
A:
	m.StepsLeft = b - 1
	ai = Fn1064(m, o, q)
	a = m.M
	b = m.StepsLeft
	f = ai
	goto d
z:
	m.StepsLeft = b - 1
	ah = Fn1063(m, q, 1)
	a = m.M
	b = m.StepsLeft
	f = ah
	goto d
v:
	u = t
	v = s
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	O = 4
	P = v + O
	if uint32(P) < uint32(s+N<<2) {
		u = u + O
		v = P
		goto F
	}
	goto w
G:
	if y == 0 {
		D = w
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = au
	z = av
	A = y
	goto f
j:
	goto G
b:
	y = 0
	goto j
e:
	if g != 0 {
		y = g
		goto j
	}
	if x == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, x)
	a = m.M
	b = m.StepsLeft
	goto b
s:
	m.StepsLeft = b - 1
	at = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	g = at
	goto e
u:
	m.StepsLeft = b - 1
	as = Fn1064(m, w, e)
	a = m.M
	b = m.StepsLeft
	g = as
	goto e
t:
	m.StepsLeft = b - 1
	ar = Fn1063(m, e, 1)
	a = m.M
	b = m.StepsLeft
	g = ar
	goto e
p:
	U = z
	goto r
}
func Fn2365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, c, o, p, ao, ap, aq, E, ar, f, F, q, as, G, i, H int32
	var I, J, r, at, K, L, N, l, s, t, u, O, P, Q, v, R int32
	var w, S, T, x, y, U, V, z, W, A, X, g, h, au, av, aw int32
	var Y, Z, aa, ax, ay, n, az, aA, aB, aC, aD, ab, aE, d, aF, ac int32
	var ad, aG, aH, ae, B, af, aI, ag, aJ, aK, aL, aM, e, ah, ai, j int32
	var C, aj, ak, al, aN, k, aO, aP, aQ, am, D int64
	_ = aA
	an = m.G0
	c = an - 48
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
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == 25394792 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	if aC&48 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aD = Fn5044(m, l0, 1301, 1304, c+12)
	a = m.M
	b = m.StepsLeft
	j = aD
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return j
j:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = c + 12
	aE = m.G0
	d = aE - 32
	m.G0 = d
	aF = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aF - 16
	am = *(*int64)(unsafe.Add(a, uint32(ac)))
	if am&-4294967296 == -498216206336 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	B = Fn6416(m, l0, 1, ac, 25355324)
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
	goto c
i:
	if l1 != 0 {
		goto m
	}
	E = 8637704
n:
	aj = *(*int64)(unsafe.Add(a, uint32(E)))
	ak = aj & -4294967296
	if ak == -498216206336 {
		goto g
	}
	if ak == -485331304448 {
		goto o
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075520
	j = 1
	goto c
g:
	al = *(*int64)(unsafe.Add(a, uint32(p+16)))
	if al&-4294967296 == -523986010112 {
		goto d
	}
	f = base.I32_wrap_i64(al)
	if f == 0 {
		goto d
	}
	if l1 == 0 {
		goto j
	}
	aN = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aN
	F = c + 24
	q = 0
	as = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if as == q {
		g = q
		h = q
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(c+32)))
	G = base.I32_wrap_i64(k)
	i = *(*int32)(unsafe.Add(a, uint32(f)+48))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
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
		goto b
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
		goto b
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
b:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if au == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(aw) < 2 {
		goto d
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aQ
	Y = 32
	Z = f + Y
	m.StepsLeft = b - 1
	Fn2366(m, Z, c+40)
	a = m.M
	b = m.StepsLeft
	aa = 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if ay != 0 {
		goto B
	}
	n = 0
C:
	if uint32(n) < 5 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if uint32(int32(uint32(n)>>2)) < uint32(az) {
		goto h
	}
	m.StepsLeft = b - 1
	aA = Fn2367(m, Z, int32(uint32(n)>>1))
	a = m.M
	b = m.StepsLeft
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075519
	j = aa
	goto c
m:
	E = o
	goto n
o:
	ar = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aj))+4))
	if ar != -2 {
		goto g
	}
	goto p
d:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075520
	j = 1
	goto c
q:
	J = int32(1) << (uint(I) % 32)
	goto r
s:
	at = *(*int32)(unsafe.Add(a, uint32(G)+8))
	L = at
	goto t
u:
	l = -2
	goto v
w:
	aO = *(*int64)(unsafe.Add(a, uint32(t)))
	if aO == k {
		g = t
		h = u
		goto b
	}
	goto x
z:
	aP = *(*int64)(unsafe.Add(a, uint32(y)))
	if aP == k {
		g = y
		h = V
		goto b
	}
	goto A
B:
	n = aa << (uint(Y-ax) % 32)
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	m.StepsLeft = b - 1
	af = Fn5683(m, l0, ad, d+28)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto E
	}
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ai
	if ah == ai {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	goto e
k:
	ad = base.I32_wrap_i64(am)
	aG = *(*int32)(unsafe.Add(a, uint32(ad)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	ae = *(*int32)(unsafe.Add(a, uint32(aH)))
	if base.B2i32(ae == 25515568)|base.B2i32(ae == 25515592) != 0 {
		goto D
	}
	goto l
E:
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	D = *(*int64)(unsafe.Add(a, uint32(aI-8)))
	if 18446743528248705024 <= uint64(D) {
		goto G
	}
	ag = 0
H:
	switch ag {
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
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, d)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(D))))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	e = aM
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
	ag = base.I32_wrap_i64(int64(uint64(D)>>32)) & 15
	goto H
}
func Fn2454(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, e, D, E, F, g, G, h, H, f, i, j, k, l, aj, I int32
	var J, n, K, o, L, N, p, q, r, O, ak, s, P, t, Q, u int32
	var v, w, R, S, c, x, al, T, am, U, y, an, ao, V, W, ap int32
	var aq, X, ar, Y, Z, as, at, z, au, d, av, aa, A, ab, ac, ad int32
	var B, aw, ax, ae, ay, az, af, aA, aB, aC, aD, ag, C, aE, aF, aG int32
	var ah int32
	_ = aE
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ai == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	E = 32 - D
	if e != 0 {
		goto f
	}
	F = 0
g:
	g = e + F<<2
	G = -2
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = h * -480352335
	if uint32(H) <= 1 {
		goto h
	}
	f = H & G
i:
	i = int32(uint32(f) >> (uint(D) % 32))
	j = g + i<<3
	k = e + i<<2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		u = j
		v = k
		goto b
	}
	if f == l&-2 {
		goto j
	}
k:
	I = -1
	J = int32(int64(I<<(uint(E)%32)) ^ int64(I))
	n = J & (i + 1)
	K = g + n<<3
	o = e + n<<2
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if L == 0 {
		u = K
		v = o
		goto b
	}
	N = n
	p = 2
	q = K
	r = L
	O = o
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == r&-2 {
		goto m
	}
n:
	s = (N + p) & J
	P = g + s<<3
	t = e + s<<2
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if Q != 0 {
		N = s
		p = p + 1
		q = P
		r = Q
		O = t
		goto l
	}
	u = P
	v = t
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	m.StepsLeft = b
	return
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
f:
	F = int32(1) << (uint(E) % 32)
	goto g
h:
	f = G
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	if uint32(R) < 2 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = c & -1048576
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if al != 0 {
		goto a
	}
	T = x - -64
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(c)>>6)&16380-256)))))
	U = int32(uint32(c) >> 3)
	if int32(uint32(am)>>(uint(U)%32))&1 != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+32))
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	if an != 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ar == 1 {
		goto a
	}
	Y = 1
	Z = U&131071 + Y
	as = 0
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(Z)>>3)&32764-256)))))
	if int32(uint32(at)>>(uint(Z)%32))&Y == as {
		goto a
	}
	z = 0
	au = m.G0
	d = au - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(z)
	av = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(av+172)))
	if aa != 0 {
		goto p
	}
	ad = z
q:
	B = c & -1048576
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	if aw == 0 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c&-8-8)))
	ae = ax & -4
s:
	ay = *(*int32)(unsafe.Add(a, uint32(ae)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if az != 1 {
		goto t
	}
	ag = ad
u:
	if ag == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C == 0 {
		goto d
	}
	aE = 8
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	aG = aF - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C)+8)), uint32(aG))
d:
	m.G0 = d + 16
a:
	m.StepsLeft = b
	return
j:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj == h {
		w = j
		R = l
		S = k
		goto c
	}
	goto k
m:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if ak == h {
		w = q
		R = r
		S = O
		goto c
	}
	goto n
o:
	ao = *(*int32)(unsafe.Add(a, uint32(y)+4))
	V = 7
	W = c & V
	if W == V {
		goto v
	}
	X = W
w:
	m.StepsLeft = b - 1
	Fn3508(m, ao, c&-8, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
v:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap<<2)+uint32(_consts[5])))
	X = aq
	goto w
p:
	A = *(*int32)(unsafe.Add(a, uint32(aa)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	if A != 0 {
		goto x
	}
y:
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ac)
	ad = ac
	goto q
x:
	ab = 0
	m.StepsLeft = b - 1
	Fn1154(m, A, 8495374, ab, d+8, 31, ab)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	ah = 0
	m.StepsLeft = b - 1
	Fn10874(m, ah, ah)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ae = B + 32
	goto s
t:
	af = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(af)+3444))
	if aA == 0 {
		goto z
	}
	aB = *(*int32)(unsafe.Add(a, uint32(af)+3440))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.StepsLeft = b - 1
	Fn3524(m, aC, c)
	a = m.M
	b = m.StepsLeft
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	ag = aD
	goto u
}
func Fn2458(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, g, e, s, l, N, t, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, O, u, P, h, aU, aV, c, aW, i, Q, v, R, n, S, T int32
	var U, V, w, W, X, Y, aX, Z, aa, ab, ac, ad, x, y, z, ae int32
	var aY, af, ag, ah, A, B, ai, aZ, a0, aj, ak, a1, a2, o, a3, f int32
	var C, p, al, D, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, am, E int32
	var an, j, be, bf, d, bg, k, ao, F, ap, q, aq, ar, as, at, G int32
	var au, av, aw, bh, ax, ay, az, aA, aB, H, I, J, aC, bi, aD, aE int32
	var aF, K, L, aG, bj, bk, aH, aI, bl, bm, r, bn int32
	_, _ = a3, bn
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto a
	}
	s = l0 + 12
	l = e & -1048576
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if N == 0 {
		goto g
	}
	h = N
h:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if aU != 1 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)+156))
	if s == aV {
		goto i
	}
	c = h + 128
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aW == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = -2
	v = *(*int32)(unsafe.Add(a, uint32(g+8)))
	R = v * -480352335
	if uint32(R) <= 1 {
		goto j
	}
	n = R & Q
k:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	T = int32(uint32(n) >> (uint(S) % 32))
	U = T << 2
	V = i + U
	w = *(*int32)(unsafe.Add(a, uint32(V)))
	if w == 0 {
		goto a
	}
	W = 32 - S
	if i != 0 {
		goto l
	}
	X = 0
m:
	Y = i + X<<2
	if n == w&-2 {
		goto n
	}
o:
	Z = -1
	aa = int32(int64(Z<<(uint(W)%32)) ^ int64(Z))
	ab = aa & (T + 1)
	ac = i + ab<<2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		goto a
	}
	x = 2
	y = ad
	z = ab
	ae = ac
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == y&-2 {
		goto q
	}
r:
	af = (x + z) & aa
	ag = i + af<<2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah != 0 {
		x = x + 1
		y = ah
		z = af
		ae = ag
		goto p
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto b
	}
	C = l0 + 4
	p = f & -1048576
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if al == 0 {
		goto s
	}
	j = al
t:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	be = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if be != 1 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+156))
	if C == bf {
		goto u
	}
	d = j + 128
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bg == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = -2
	F = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ap = F * -480352335
	if uint32(ap) <= 1 {
		goto v
	}
	q = ap & ao
w:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ar = int32(uint32(q) >> (uint(aq) % 32))
	as = ar << 2
	at = k + as
	G = *(*int32)(unsafe.Add(a, uint32(at)))
	if G == 0 {
		goto b
	}
	au = 32 - aq
	if k != 0 {
		goto x
	}
	av = 0
y:
	aw = k + av<<2
	if q == G&-2 {
		goto z
	}
A:
	ax = -1
	ay = int32(int64(ax<<(uint(au)%32)) ^ int64(ax))
	az = ay & (ar + 1)
	aA = k + az<<2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB == 0 {
		goto b
	}
	H = 2
	I = aB
	J = az
	aC = aA
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == I&-2 {
		goto C
	}
D:
	aD = (H + J) & ay
	aE = k + aD<<2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF != 0 {
		H = H + 1
		I = aF
		J = aD
		aC = aE
		goto B
	}
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return l0
g:
	t = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if aK == 0 {
		goto a
	}
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(aL)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		u = e
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if aM == 1 {
		goto E
	}
F:
	aR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, aR, e, aT)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if O == 0 {
		goto a
	}
	u = O
c:
	P = *(*int32)(unsafe.Add(a, uint32(u&-1048576)))
	if P == 0 {
		goto a
	}
	h = P
	goto h
E:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+68))
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+172)))
	if aO != aQ {
		u = e
		goto c
	}
	goto F
i:
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = 0
	goto a
j:
	n = Q
	goto k
l:
	X = int32(1) << (uint(W) % 32)
	goto m
d:
	if uint32(A) < 2 {
		goto a
	}
	if A&1 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = 1
	ak = a0 - aj
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a2 != 0 {
		goto I
	}
	o = 0
J:
	if base.B2i32(uint32(o) < 5)|base.B2i32(uint32(int32(uint32(o)>>2)) < uint32(ak)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a3 = Fn1135(m, c, int32(uint32(o)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
n:
	aX = *(*int32)(unsafe.Add(a, uint32(U+Y)))
	if aX == v {
		A = w
		B = V
		goto d
	}
	goto o
q:
	aY = *(*int32)(unsafe.Add(a, uint32(Y+z<<2)))
	if aY == v {
		A = y
		B = ae
		goto d
	}
	goto r
G:
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ai
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aZ + ai
	goto H
I:
	o = aj << (uint(32-a1) % 32)
	goto J
s:
	D = *(*int32)(unsafe.Add(a, uint32(p)+32))
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+8))))
	if a4 == 0 {
		goto b
	}
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(a5)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		E = f
		goto e
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if a6 == 1 {
		goto K
	}
L:
	bb = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, bb, f, bd)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if am == 0 {
		goto b
	}
	E = am
e:
	an = *(*int32)(unsafe.Add(a, uint32(E&-1048576)))
	if an == 0 {
		goto b
	}
	j = an
	goto t
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+68))
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9+172)))
	if a8 != ba {
		E = f
		goto e
	}
	goto L
u:
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = 0
	goto b
v:
	q = ao
	goto w
x:
	av = int32(1) << (uint(au) % 32)
	goto y
f:
	if uint32(K) < 2 {
		goto b
	}
	if K&1 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
N:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = 1
	aI = bk - aH
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aI
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bm != 0 {
		goto O
	}
	r = 0
P:
	if base.B2i32(uint32(r) < 5)|base.B2i32(uint32(int32(uint32(r)>>2)) < uint32(aI)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bn = Fn1135(m, d, int32(uint32(r)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
z:
	bh = *(*int32)(unsafe.Add(a, uint32(as+aw)))
	if bh == F {
		K = G
		L = at
		goto f
	}
	goto A
C:
	bi = *(*int32)(unsafe.Add(a, uint32(aw+J<<2)))
	if bi == F {
		K = I
		L = aC
		goto f
	}
	goto D
M:
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = aG
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bj + aG
	goto N
O:
	r = aH << (uint(32-bl) % 32)
	goto P
}
func Fn2477(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bB, c, bC, f, j, af, ag, bD, bE, bF, ah, bG, bH, bI, bJ int32
	var ai, G, bK, k, aj, ak, u, al, v, H, am, an, I, bL, ao, ap int32
	var aq, ar, w, J, K, bM, as, at, au, av, l, L, aw, ax, ay, x int32
	var az, aA, aB, n, aC, aD, d, aE, aF, o, aG, aH, bN, bO, bP, aI int32
	var bQ, bR, bS, bT, aJ, N, bU, p, aK, aL, y, aM, z, O, aN, aO int32
	var P, bV, aP, aQ, aR, aS, A, Q, R, bW, aT, aU, aV, aW, q, S int32
	var bX, bY, aX, aY, bZ, aZ, a0, a1, a2, T, a3, a4, U, V, a5, a6 int32
	var a7, e, a8, a9, r, ba, bb, b0, b1, b2, bc, b3, b4, b5, b6, bd int32
	var W, b7, s, be, bf, B, bg, C, X, bh, bi, Y, b8, bj, bk, bl int32
	var bm, D, Z, aa, b9, bn, bo, bp, bq, t, ab, ca, cb, br, bs, E int32
	var cc, bt, bu, i, cd, ac, ce, g, ad, cf, cg, h, ae, ch int32
	var bv, ci, bw, cj, bx, ck, by, cl, cm, bz, cn, bA, co, cp int64
	F = 0
	bB = m.G0
	c = bB - 16
	m.G0 = c
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bC == F {
		ac = F
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		goto t
	}
	x = -2
u:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aB = int32(uint32(x) >> (uint(aA) % 32))
	n = az + aB<<2
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if aC == 0 {
		i = n
		goto a
	}
	if aC&-2 != x {
		goto e
	}
	if az != 0 {
		goto v
	}
	aD = 0
w:
	d = *(*int32)(unsafe.Add(a, uint32(n+aD<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == aE {
		i = n
		goto a
	}
	aF = 0
	if base.B2i32(d == aF)|base.B2i32(aE == aF) != 0 {
		goto e
	}
	o = 0
	aG = d & -1048576
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH == o {
		goto x
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d-8)))
	aI = bP & 3
y:
	if aI != 0 {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+4)))
	if bR&16 == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(bS-8)))
	if 1 < uint64(bx) {
		by = bx
		goto i
	}
	S = 0
j:
	if S == 0 {
		goto e
	}
	cl = *(*int64)(unsafe.Add(a, uint32(c)))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	bY = Fn1423(m, bX, c+8)
	a = m.M
	b = m.StepsLeft
	if bY == 0 {
		goto z
	}
	cm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if cl == cm {
		i = n
		goto a
	}
e:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = -1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aZ = 32 - bZ
	a0 = int32(int64(aY<<(uint(aZ)%32)) ^ int64(aY))
	a1 = a0 & (aB + 1)
	a2 = a1 << 2
	T = aX + a2
	a3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if a3 == 0 {
		i = T
		goto a
	}
	a4 = 2
	U = a4
	V = T
	a5 = a3
	a6 = aX + int32(1)<<(uint(aZ)%32)<<(uint(a4)%32) + a2
	a7 = a1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a5&-2 != x {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == a8 {
		i = V
		goto a
	}
	a9 = 0
	if base.B2i32(e == a9)|base.B2i32(a8 == a9) != 0 {
		goto f
	}
	r = 0
	ba = e & -1048576
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bb == r {
		goto B
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e-8)))
	bc = b2 & 3
C:
	if bc != 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+4)))
	if b4&16 == 0 {
		goto k
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bz = *(*int64)(unsafe.Add(a, uint32(b5-8)))
	if 1 < uint64(bz) {
		bA = bz
		goto l
	}
	ab = 0
m:
	if ab == 0 {
		goto f
	}
	co = *(*int64)(unsafe.Add(a, uint32(c)))
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	cb = Fn1423(m, ca, c+8)
	a = m.M
	b = m.StepsLeft
	if cb == 0 {
		goto D
	}
	cp = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if co == cp {
		i = V
		goto a
	}
f:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bs = (U + a7) & a0
	E = br + bs<<2
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if br != 0 {
		goto E
	}
	bt = 0
F:
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if bu != 0 {
		U = U + 1
		V = E
		a5 = bu
		a6 = E + bt<<2
		a7 = bs
		goto A
	}
	i = E
a:
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = base.B2i32(1 < uint32(cd))
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return ac
D:
	cg = m.G0
	h = cg - 1056
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8524949
	ae = h + 32
	m.StepsLeft = b - 1
	Fn3720(m, ae, 8452071, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	ch = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	Fn973(m, ch, 8631474, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = ae
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ce = m.G0
	g = ce - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8524949
	ad = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, ad, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	cf = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	Fn973(m, cf, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = ad
	base.Wasm_trap_unreachable()
	for {
	}
t:
	j = 0
	af = f & -1048576
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == j {
		goto G
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f-8)))
	ah = bF & 3
H:
	if ah != 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+4)))
	if bH&16 == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bv = *(*int64)(unsafe.Add(a, uint32(bI-8)))
	if 1 < uint64(bv) {
		bw = bv
		goto o
	}
	L = 0
p:
	if L == 0 {
		ac = F
		goto g
	}
	aw = -2
	cj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ax = base.I32_wrap_i64(cj) * -1640531527
	if uint32(ax) <= 1 {
		goto I
	}
	ay = ax & aw
J:
	x = ay
	goto u
b:
	L = l
	goto p
o:
	*(*int64)(unsafe.Add(a, uint32(c+8))) = bw
	l = 1
	goto b
n:
	if ag != 0 {
		goto K
	}
	ai = af + 32
L:
	G = *(*int32)(unsafe.Add(a, uint32(ai)))
	bK = *(*int32)(unsafe.Add(a, uint32(G)+1724))
	if bK == 0 {
		goto M
	}
	k = *(*int32)(unsafe.Add(a, uint32(G)+1720))
	aj = -2
	ak = f * -480352335
	if uint32(ak) <= 1 {
		goto N
	}
	u = ak & aj
O:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1712)))
	v = int32(uint32(u) >> (uint(al) % 32))
	H = *(*int32)(unsafe.Add(a, uint32(k+v<<2)))
	if H == 0 {
		l = j
		goto b
	}
	am = 32 - al
	if k != 0 {
		goto P
	}
	an = 0
Q:
	I = k + an<<2
	if u == H&-2 {
		goto R
	}
S:
	ao = -1
	ap = int32(int64(ao<<(uint(am)%32)) ^ int64(ao))
	aq = ap & (v + 1)
	ar = *(*int32)(unsafe.Add(a, uint32(k+aq<<2)))
	if ar == 0 {
		l = j
		goto b
	}
	w = aq
	J = ar
	K = 2
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == J&-2 {
		goto U
	}
V:
	as = (w + K) & ap
	at = *(*int32)(unsafe.Add(a, uint32(k+as<<2)))
	if at != 0 {
		w = as
		J = at
		K = K + 1
		goto T
	}
	l = j
	goto b
G:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD<<2)+uint32(_consts[25])))
	ah = bE
	goto H
K:
	bJ = *(*int32)(unsafe.Add(a, uint32(f-8)))
	ai = bJ & -4
	goto L
M:
	L = 0
	goto p
N:
	u = aj
	goto O
P:
	an = int32(1) << (uint(am) % 32)
	goto Q
q:
	if uint32(av) < 2 {
		l = j
		goto b
	}
	ci = *(*int64)(unsafe.Add(a, uint32(I+au<<4)+8))
	bw = ci
	goto o
R:
	bL = *(*int32)(unsafe.Add(a, uint32(I+v<<4)))
	if bL == f {
		au = v
		av = H
		goto q
	}
	goto S
U:
	bM = *(*int32)(unsafe.Add(a, uint32(I+w<<4)))
	if bM == f {
		au = w
		av = J
		goto q
	}
	goto V
I:
	ay = aw
	goto J
v:
	aD = int32(1) << (uint(32-aA) % 32)
	goto w
c:
	S = q
	goto j
i:
	*(*int64)(unsafe.Add(a, uint32(c))) = by
	q = 1
	goto c
h:
	if aH != 0 {
		goto W
	}
	aJ = aG + 32
X:
	N = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bU = *(*int32)(unsafe.Add(a, uint32(N)+1724))
	if bU == 0 {
		goto Y
	}
	p = *(*int32)(unsafe.Add(a, uint32(N)+1720))
	aK = -2
	aL = d * -480352335
	if uint32(aL) <= 1 {
		goto Z
	}
	y = aL & aK
aa:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1712)))
	z = int32(uint32(y) >> (uint(aM) % 32))
	O = *(*int32)(unsafe.Add(a, uint32(p+z<<2)))
	if O == 0 {
		q = o
		goto c
	}
	aN = 32 - aM
	if p != 0 {
		goto ab
	}
	aO = 0
ac:
	P = p + aO<<2
	if y == O&-2 {
		goto ad
	}
ae:
	aP = -1
	aQ = int32(int64(aP<<(uint(aN)%32)) ^ int64(aP))
	aR = aQ & (z + 1)
	aS = *(*int32)(unsafe.Add(a, uint32(p+aR<<2)))
	if aS == 0 {
		q = o
		goto c
	}
	A = aR
	Q = aS
	R = 2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == Q&-2 {
		goto ag
	}
ah:
	aT = (A + R) & aQ
	aU = *(*int32)(unsafe.Add(a, uint32(p+aT<<2)))
	if aU != 0 {
		A = aT
		Q = aU
		R = R + 1
		goto af
	}
	q = o
	goto c
x:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN<<2)+uint32(_consts[25])))
	aI = bO
	goto y
W:
	bT = *(*int32)(unsafe.Add(a, uint32(d-8)))
	aJ = bT & -4
	goto X
Y:
	S = 0
	goto j
Z:
	y = aK
	goto aa
ab:
	aO = int32(1) << (uint(aN) % 32)
	goto ac
r:
	if uint32(aW) < 2 {
		q = o
		goto c
	}
	ck = *(*int64)(unsafe.Add(a, uint32(P+aV<<4)+8))
	by = ck
	goto i
ad:
	bV = *(*int32)(unsafe.Add(a, uint32(P+z<<4)))
	if bV == d {
		aV = z
		aW = O
		goto r
	}
	goto ae
ag:
	bW = *(*int32)(unsafe.Add(a, uint32(P+A<<4)))
	if bW == d {
		aV = A
		aW = Q
		goto r
	}
	goto ah
d:
	ab = t
	goto m
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = bA
	t = 1
	goto d
k:
	if bb != 0 {
		goto ai
	}
	bd = ba + 32
aj:
	W = *(*int32)(unsafe.Add(a, uint32(bd)))
	b7 = *(*int32)(unsafe.Add(a, uint32(W)+1724))
	if b7 == 0 {
		goto ak
	}
	s = *(*int32)(unsafe.Add(a, uint32(W)+1720))
	be = -2
	bf = e * -480352335
	if uint32(bf) <= 1 {
		goto al
	}
	B = bf & be
am:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1712)))
	C = int32(uint32(B) >> (uint(bg) % 32))
	X = *(*int32)(unsafe.Add(a, uint32(s+C<<2)))
	if X == 0 {
		t = r
		goto d
	}
	bh = 32 - bg
	if s != 0 {
		goto an
	}
	bi = 0
ao:
	Y = s + bi<<2
	if B == X&-2 {
		goto ap
	}
aq:
	bj = -1
	bk = int32(int64(bj<<(uint(bh)%32)) ^ int64(bj))
	bl = bk & (C + 1)
	bm = *(*int32)(unsafe.Add(a, uint32(s+bl<<2)))
	if bm == 0 {
		t = r
		goto d
	}
	D = bl
	Z = bm
	aa = 2
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == Z&-2 {
		goto as
	}
at:
	bn = (D + aa) & bk
	bo = *(*int32)(unsafe.Add(a, uint32(s+bn<<2)))
	if bo != 0 {
		D = bn
		Z = bo
		aa = aa + 1
		goto ar
	}
	t = r
	goto d
B:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0<<2)+uint32(_consts[25])))
	bc = b1
	goto C
ai:
	b6 = *(*int32)(unsafe.Add(a, uint32(e-8)))
	bd = b6 & -4
	goto aj
ak:
	ab = 0
	goto m
al:
	B = be
	goto am
an:
	bi = int32(1) << (uint(bh) % 32)
	goto ao
s:
	if uint32(bq) < 2 {
		t = r
		goto d
	}
	cn = *(*int64)(unsafe.Add(a, uint32(Y+bp<<4)+8))
	bA = cn
	goto l
ap:
	b8 = *(*int32)(unsafe.Add(a, uint32(Y+C<<4)))
	if b8 == e {
		bp = C
		bq = X
		goto s
	}
	goto aq
as:
	b9 = *(*int32)(unsafe.Add(a, uint32(Y+D<<4)))
	if b9 == e {
		bp = D
		bq = Z
		goto s
	}
	goto at
E:
	bt = int32(1) << (uint(32-cc) % 32)
	goto F
}
func Fn2498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, f, b, q, r, g, h, s, t, u, v, i, j, w, x, y int32
	var z, A, B, d, C, D, E, F, G, k, l, H, I, J, K, n int32
	var o, L, N, O, P, Q, R, S, T, U, V, e int32
	var W int64
	p = m.G0
	f = 48
	b = p - f
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 16
	g = l0 + f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	h = b + 24
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	i = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if i != 0 {
		goto e
	}
f:
	m.StepsLeft = c - 1
	w = Fn7006(m, l0, l1, h, b+15)
	a = m.M
	c = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if w != 0 {
		goto c
	}
a:
	e = 0
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return e
c:
	d = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if C != d {
		e = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 52
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W | -498216206336
	G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	k = b + 44
	l = b + 24
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	n = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if n != 0 {
		goto g
	}
d:
	m.StepsLeft = c - 1
	L = Fn6978(m, l0, l1, l, k, l5)
	a = m.M
	c = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if L == 0 {
		goto a
	}
	e = d
	goto b
h:
	m.StepsLeft = c - 1
	z = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, h, b+15)
	a = m.M
	c = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if z == 0 {
		goto a
	}
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j != 0 {
		goto h
	}
	goto f
i:
	m.StepsLeft = c - 1
	R = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l, k, l5)
	a = m.M
	c = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if R != 0 {
		e = d
		goto b
	}
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if o != 0 {
		goto i
	}
	goto d
	goto d
}
func Fn2666(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, C, f, s, D, E, F, i, l, n, t, u, v, g, w, x int32
	var y, z, A, h, G, H, I, J, j, K, L, k, o, p, q, N int32
	var O, r, P, Q, c, R, S, T, e int32
	var B, U int64
	d = 0
	C = m.G0
	f = C - 16
	m.G0 = f
	s = l0 + 628
	D = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	B = *(*int64)(unsafe.Add(a, uint32(s+D<<5)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	m.StepsLeft = b - 1
	E = Fn2692(m, l0, l1, f+12)
	a = m.M
	b = m.StepsLeft
	if E == d {
		e = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(F)+16))
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		goto g
	}
	if i == 0 {
		goto b
	}
	g = i
	w = d
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if int32(1)<<(uint(x)%32)&212480 != 0 {
		goto h
	}
	y = 0
i:
	if y == 0 {
		goto j
	}
	A = g
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if h == 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if G != 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if H != l {
		A = h
		goto k
	}
m:
	m.StepsLeft = b - 1
	I = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		e = d
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	U = *(*int64)(unsafe.Add(a, uint32(s+J<<5)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	K = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if uint32(K) <= 19 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)+4))
	p = (0-o)&7 + o
	q = p + 20
	N = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if base.B2i32(uint32(N) < uint32(q))|base.B2i32(uint32(q) < uint32(o)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	if p != 0 {
		c = p
		goto f
	}
e:
	m.StepsLeft = b - 1
	O = Fn2611(m, j, 20)
	a = m.M
	b = m.StepsLeft
	r = O
o:
	if r != 0 {
		c = r
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+73)) = uint8(Q)
	e = 0
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b - 1
	Fn2623(m, l0, base.I32_wrap_i64(B), 156, 0)
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
d:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 238, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
g:
	if i == 0 {
		goto b
	}
	n = i
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if int32(1)<<(uint(t)%32)&212480 != 0 {
		goto q
	}
	u = 0
r:
	if u != 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if v != 0 {
		n = v
		goto p
	}
	goto b
q:
	u = base.B2i32(uint32(t) <= 17)
	goto r
h:
	y = base.B2i32(uint32(x) <= 17)
	goto i
j:
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if z != 0 {
		g = z
		goto c
	}
	if w != 0 {
		goto d
	}
	goto b
l:
	g = h
	w = 1
	goto c
f:
	R = 1056
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	T = S & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = U&-4294967296 | B&4294967295
	e = c
	goto a
n:
	m.StepsLeft = b - 1
	L = Fn2612(m, j, 20)
	a = m.M
	b = m.StepsLeft
	r = L
	goto o
}
func Fn2702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, g, bn, b, d, bo, H, bp, e, h, bq, ap, aq, n, ar, v int32
	var as, I, at, J, au, av, K, br, bs, aw, L, ax, N, O, ay, az int32
	var bt, i, P, Q, R, S, aA, aB, T, bu, aC, aD, aE, aF, o, bv int32
	var bw, aG, aH, aI, bx, aJ, aK, U, V, aL, by, aM, W, X, Y, aN int32
	var w, aO, aP, aQ, aR, aS, aT, aU, p, x, y, z, A, bz, bA, bB int32
	var bC, bD, aV, bE, j, aW, bF, aX, bG, bH, aY, bI, bJ, bK, f, k int32
	var l, bL, bM, q, aZ, a0, a1, Z, a2, a3, B, aa, ab, ac, ad, bN int32
	var a4, a5, ae, a6, af, a7, a8, ag, ah, ai, a9, bO, aj, ba, ak, bb int32
	var al, bc, bd, be, r, s, t, bf, bg, u, bh, bP, bQ, bi, bj, bR int32
	var bk, bS, am, C int32
	var bl, bT, bU, bV, an, ao, bW, bX, D, E, bY, F, bZ, bm int64
	G = l4
	g = 0
	bn = m.G0
	b = bn - 80
	m.G0 = b
	d = b + 32
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	bp = m.G0
	e = bp - 16
	h = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+392)))
	if bq != 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = aD << 4
	if aD != 0 {
		goto p
	}
q:
	bx = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(bx)
	aJ = aE + h + 8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aJ
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
g:
	w = 17
	switch l3 - 3 {
	case 0:
		goto r
	case 1:
		goto s
	case 2, 3, 4, 5:
		goto t
	default:
	case 8:
		p = 1
		x = g
		y = g
		z = w
		A = g
		goto a
	case 9:
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8601008
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	goto g
d:
	U = base.I32_wrap_i64(int64(uint64(F) >> 32))
	V = base.I32_wrap_i64(F)
	if V == 0 {
		goto v
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1 < uint32(by) {
		goto w
	}
	aM = 0
x:
	W = V
	X = U
	Y = aM
	goto c
o:
	ap = -2
	aq = l2 * -1640531527
	if uint32(aq) <= 1 {
		goto y
	}
	n = aq & ap
z:
	ar = 0
	v = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if v == ar {
		W = g
		X = g
		Y = ar
		goto c
	}
	bl = *(*int64)(unsafe.Add(a, uint32(h)))
	as = base.I32_wrap_i64(bl) & 255
	I = int32(uint32(n) >> (uint(as) % 32))
	at = 2
	J = v + I<<(uint(at)%32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	au = 32 - as
	av = v + int32(1)<<(uint(au)%32)<<(uint(at)%32) + I<<4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 0 {
		goto A
	}
	if K&-2 != n {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(av)))
	if l2 != br {
		goto h
	}
	bU = *(*int64)(unsafe.Add(a, uint32(e)+8))
	F = bU
	goto d
y:
	n = ap
	goto z
A:
	bT = *(*int64)(unsafe.Add(a, uint32(e)+8))
	F = bT
	goto d
h:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bs)
	aw = -1
	bV = *(*int64)(unsafe.Add(a, uint32(e)))
	L = v
	ax = I
	N = 1
	O = K
	ay = J
	az = g
	an = bl
	ao = bV
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if az != 0 {
		i = L
		P = e
		D = an
		E = ao
		Q = 1
		goto i
	}
	if O == 1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = O | 1
	bX = *(*int64)(unsafe.Add(a, uint32(h)))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = bt
	P = e + 8
	D = bX
	E = ao
	Q = 0
i:
	R = (ax + N) & int32(int64(aw<<(uint(au)%32))^int64(aw))
	S = i + R<<2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	if i != 0 {
		goto D
	}
	aA = 0
E:
	aB = i + aA<<2 + R<<4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		goto F
	}
	aC = P
G:
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	bY = *(*int64)(unsafe.Add(a, uint32(aC)))
	F = bY
	goto d
C:
	bW = *(*int64)(unsafe.Add(a, uint32(e)+8))
	i = L
	P = e
	D = an
	E = bW
	Q = 1
	goto i
D:
	aA = int32(1) << (uint(32-base.I32_wrap_i64(D)&255) % 32)
	goto E
j:
	L = i
	ax = R
	N = N + 1
	O = T
	ay = S
	az = Q
	an = D
	ao = E
	goto B
F:
	if T&-2 != n {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aB)))
	if l2 != bu {
		goto j
	}
	aC = e + 8
	goto G
p:
	aF = aE
	o = h + 8
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	if bv == l2 {
		goto I
	}
	aH = 16
	aI = aF - aH
	if aI != 0 {
		aF = aI
		o = o + aH
		goto H
	}
	goto q
I:
	bw = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	goto g
v:
	aL = 0
	W = aL
	X = U
	Y = aL
	goto c
w:
	aM = V
	goto x
a:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if bz == 1 {
		goto J
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bB == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if uint32(bD) < 2 {
		goto e
	}
K:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aV != 0 {
		goto L
	}
	j = bE
M:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	if x&base.B2i32(aW == 3)|A&base.B2i32(aW == 4) == 0 {
		goto k
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
	if G != bF {
		goto k
	}
	aX = 5
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(aX)
	C = 1
f:
	m.G0 = b + 80
	m.StepsLeft = c
	return C
l:
	p = aU
	x = g
	y = aS
	z = aT
	A = g
	goto a
u:
	aS = 1
	aT = w
	aU = 5
	goto l
s:
	aR = 1
	p = 4
	x = aR
	y = aR
	z = w
	A = g
	goto a
r:
	aQ = 1
	p = 3
	x = g
	y = aQ
	z = w
	A = aQ
	goto a
t:
	aO = 1
	if G == aO {
		goto N
	}
	aP = 17
O:
	aS = aO
	aT = aP
	aU = 2
	goto l
N:
	aP = 19
	goto O
e:
	aY = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	m.StepsLeft = c - 1
	bK = Fn2726(m, H, bI, b+32, l2, z, bJ, y)
	a = m.M
	c = m.StepsLeft
	if bK == aY {
		C = aY
		goto f
	}
	f = b + 8
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+392)))
	if bL != 0 {
		goto P
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if bg != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(f))) = bm
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bR)
m:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bk != 0 {
		goto S
	}
	am = bS
T:
	*(*uint8)(unsafe.Add(a, uint32(am)+15)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(am)+14)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(p)
	C = 1
	goto f
J:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if bA != 0 {
		goto K
	}
	goto e
k:
	bG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 35
	m.StepsLeft = c - 1
	Fn11122(m, l0, b+76, b+75, b+8, b+68, b - -64, b+60, 1040)
	a = m.M
	c = m.StepsLeft
	C = 0
	goto f
L:
	j = aV
	goto M
P:
	bM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bM == 0 {
		r = k
		s = k
		t = k
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	a0 = 32 - aZ
	if q != 0 {
		goto U
	}
	a1 = 0
V:
	Z = q + a1<<2
	a2 = -2
	a3 = l2 * -1640531527
	if uint32(a3) <= 1 {
		goto W
	}
	B = a3 & a2
X:
	aa = int32(uint32(B) >> (uint(aZ) % 32))
	ab = Z + aa<<4
	ac = q + aa<<2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		r = ab
		s = ac
		t = k
		goto b
	}
	if B == ad&-2 {
		goto Y
	}
Z:
	a4 = -1
	a5 = int32(int64(a4<<(uint(a0)%32)) ^ int64(a4))
	ae = a5 & (aa + 1)
	a6 = Z + ae<<4
	af = q + ae<<2
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a7 == 0 {
		r = a6
		s = af
		t = k
		goto b
	}
	a8 = ae
	ag = a6
	ah = 2
	ai = a7
	a9 = af
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B == ai&-2 {
		goto ab
	}
ac:
	aj = (a8 + ah) & a5
	ba = Z + aj<<4
	ak = q + aj<<2
	bb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bb != 0 {
		a8 = aj
		ag = ba
		ah = ah + 1
		ai = bb
		a9 = ak
		goto aa
	}
	r = ba
	s = ak
	t = k
b:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	goto m
U:
	a1 = int32(1) << (uint(a0) % 32)
	goto V
W:
	B = a2
	goto X
n:
	if 1 < uint32(bc) {
		goto ad
	}
	be = 0
ae:
	r = al
	s = bd
	t = be
	goto b
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if l2 == bN {
		al = ab
		bc = ad
		bd = ac
		goto n
	}
	goto Z
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if l2 == bO {
		al = ag
		bc = ai
		bd = a9
		goto n
	}
	goto ac
ad:
	be = al
	goto ae
Q:
	u = l + 8
	bh = bg << 4
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if bP == l2 {
		goto ag
	}
	bi = 16
	bj = bh - bi
	if bj != 0 {
		u = u + bi
		bh = bj
		goto af
	}
	goto R
ag:
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto m
S:
	am = bk
	goto T
}
func Fn2757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, e, n, o, p, w, q, r, x, y, s, z, t, A, B int32
	var C, D, g, E, F, h, i, j, k, G, H, l, I, J, c, K int32
	var L, N, O, f int32
	var P, Q, R, u int64
	d = 0
	v = m.G0
	e = v - 16
	m.G0 = e
	m.StepsLeft = b - 1
	n = Fn2649(m, l0, d, l2, 1, d, d)
	a = m.M
	b = m.StepsLeft
	if n == d {
		f = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	x = Fn3324(m, l0+948, e+15, 2)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		f = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	s = y
e:
	if s&255 != 12 {
		goto f
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if z == 1109 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	P = *(*int64)(unsafe.Add(a, uint32(l0+D<<5+628)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	E = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if uint32(E) <= 23 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = (0-i)&7 + i
	k = j + 24
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if base.B2i32(uint32(G) < uint32(k))|base.B2i32(uint32(k) < uint32(i)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	if j != 0 {
		c = j
		goto c
	}
b:
	m.StepsLeft = b - 1
	H = Fn2611(m, g, 24)
	a = m.M
	b = m.StepsLeft
	l = H
j:
	if l != 0 {
		c = l
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+73)) = uint8(J)
	c = 0
c:
	if l3 != 0 {
		goto k
	}
	if c == 0 {
		f = d
		goto a
	}
	R = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	L = 1016
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(L)
	u = R
l:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	O = N & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = u | P&-4294967296
	f = c
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
d:
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = o - p
	w = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	q = (w + p) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+q<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(r)
	s = r
	goto e
f:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 181, 0, 1)
	a = m.M
	b = m.StepsLeft
	f = d
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464383
	m.StepsLeft = b - 1
	Fn11114(m, l0, 176, e, 1)
	a = m.M
	b = m.StepsLeft
	f = d
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(t)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+33)))
	if B&2 == 0 {
		goto m
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+164)) = uint8(C)
	goto h
i:
	m.StepsLeft = b - 1
	F = Fn2612(m, g, 24)
	a = m.M
	b = m.StepsLeft
	l = F
	goto j
k:
	if c == 0 {
		f = d
		goto a
	}
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	K = 1020
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(K)
	u = Q
	goto l
}
func Fn2763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, d, n, o, p, q, r, s, t, e, u, v, w, x, y int32
	var z, A, B, C, D, E, c, F, G, f, H, I, g, h, i, J int32
	var K, j, L int32
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if k == 1015 {
		goto f
	}
g:
	if l4 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if q != 1 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = 0
	m.StepsLeft = b - 1
	Fn2623(m, r, s, t, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return e
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+33)))
	o = n & 65023
	*(*uint16)(unsafe.Add(a, uint32(d)+33)) = uint16(o)
	goto g
b:
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = j
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = L
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 1
j:
	u = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if u != 1 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if v == 1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = y
c:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if z != 1 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if A == 1 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = D
d:
	E = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if E == 1 {
		goto a
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if c == 1030 {
		goto k
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if J&1 == 0 {
		goto l
	}
	if l5|base.B2i32(base.B2i32(c == 1027)|base.B2i32(c == 1023) == 0) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = 159
	goto b
h:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if 3 < uint32((p-1014)&65535) {
		goto j
	}
	goto i
k:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if H&1 == 0 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g == 536870925 {
		goto o
	}
	if g != 536871040 {
		goto a
	}
	h = 173
p:
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = F
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = i
	m.StepsLeft = b
	return i
m:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(f)+33)))
	if I&64 == 0 {
		goto a
	}
	goto n
o:
	h = 172
	goto p
e:
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = 158
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = 1
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = K
	goto a
l:
	switch c - 1023 {
	case 0, 4:
	default:
		goto e
	}
	if l5 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l4)+24)) = 158
		goto b
	}
	m.StepsLeft = b
	return 1
}
func Fn2813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, g, bm, b, d, bn, H, bo, e, h, bp, ap, aq, n, ar, u int32
	var as, I, at, J, au, av, K, bq, br, aw, L, ax, N, O, ay, az int32
	var bs, i, P, Q, R, S, aA, aB, T, bt, aC, aD, aE, aF, o, bu int32
	var bv, aG, aH, aI, bw, aJ, aK, U, V, aL, bx, aM, W, X, Y, aN int32
	var v, aO, aP, aQ, aR, aS, aT, aU, w, x, y, z, A, by, bz, bA int32
	var bB, bC, aV, bD, j, aW, bE, bF, bG, bH, aX, bI, bJ, bK, f, k int32
	var l, bL, bM, p, aY, aZ, a0, Z, a1, a2, B, aa, ab, ac, ad, bN int32
	var a3, a4, ae, a5, af, a6, a7, ag, ah, ai, a8, bO, aj, a9, ak, ba int32
	var al, bb, bc, bd, q, r, s, be, bf, t, bg, bP, bQ, bh, bi, bR int32
	var bj, bS, am, C int32
	var bk, bT, bU, bV, an, ao, bW, bX, D, E, bY, F, bZ, bl int64
	G = l3
	g = 0
	bm = m.G0
	b = bm - 80
	m.G0 = b
	d = b + 32
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	bo = m.G0
	e = bo - 16
	h = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+392)))
	if bp != 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = aD << 4
	if aD != 0 {
		goto p
	}
q:
	bw = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(bw)
	aJ = aE + h + 8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aJ
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
g:
	v = 17
	switch l2 - 3 {
	case 0:
		goto r
	case 1:
		goto s
	case 2, 3, 4, 5:
		goto t
	default:
	case 8:
		w = 1
		x = g
		y = g
		z = v
		A = g
		goto a
	case 9:
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8601008
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	goto g
d:
	U = base.I32_wrap_i64(int64(uint64(F) >> 32))
	V = base.I32_wrap_i64(F)
	if V == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1 < uint32(bx) {
		goto w
	}
	aM = 0
x:
	W = V
	X = U
	Y = aM
	goto c
o:
	ap = -2
	aq = l1 * -1640531527
	if uint32(aq) <= 1 {
		goto y
	}
	n = aq & ap
z:
	ar = 0
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if u == ar {
		W = g
		X = g
		Y = ar
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(h)))
	as = base.I32_wrap_i64(bk) & 255
	I = int32(uint32(n) >> (uint(as) % 32))
	at = 2
	J = u + I<<(uint(at)%32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	au = 32 - as
	av = u + int32(1)<<(uint(au)%32)<<(uint(at)%32) + I<<4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 0 {
		goto A
	}
	if K&-2 != n {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(av)))
	if l1 != bq {
		goto h
	}
	bU = *(*int64)(unsafe.Add(a, uint32(e)+8))
	F = bU
	goto d
y:
	n = ap
	goto z
A:
	bT = *(*int64)(unsafe.Add(a, uint32(e)+8))
	F = bT
	goto d
h:
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(br)
	aw = -1
	bV = *(*int64)(unsafe.Add(a, uint32(e)))
	L = u
	ax = I
	N = 1
	O = K
	ay = J
	az = g
	an = bk
	ao = bV
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if az != 0 {
		i = L
		P = e
		D = an
		E = ao
		Q = 1
		goto i
	}
	if O == 1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = O | 1
	bX = *(*int64)(unsafe.Add(a, uint32(h)))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = bs
	P = e + 8
	D = bX
	E = ao
	Q = 0
i:
	R = (ax + N) & int32(int64(aw<<(uint(au)%32))^int64(aw))
	S = i + R<<2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	if i != 0 {
		goto D
	}
	aA = 0
E:
	aB = i + aA<<2 + R<<4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		goto F
	}
	aC = P
G:
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	bY = *(*int64)(unsafe.Add(a, uint32(aC)))
	F = bY
	goto d
C:
	bW = *(*int64)(unsafe.Add(a, uint32(e)+8))
	i = L
	P = e
	D = an
	E = bW
	Q = 1
	goto i
D:
	aA = int32(1) << (uint(32-base.I32_wrap_i64(D)&255) % 32)
	goto E
j:
	L = i
	ax = R
	N = N + 1
	O = T
	ay = S
	az = Q
	an = D
	ao = E
	goto B
F:
	if T&-2 != n {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if l1 != bt {
		goto j
	}
	aC = e + 8
	goto G
p:
	aF = aE
	o = h + 8
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if bu == l1 {
		goto I
	}
	aH = 16
	aI = aF - aH
	if aI != 0 {
		aF = aI
		o = o + aH
		goto H
	}
	goto q
I:
	bv = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(bv)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	goto g
v:
	aL = 0
	W = aL
	X = U
	Y = aL
	goto c
w:
	aM = V
	goto x
a:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if by == 1 {
		goto J
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bA == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uint32(bC) < 2 {
		goto e
	}
K:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aV != 0 {
		goto L
	}
	j = bD
M:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	if x&base.B2i32(aW == 3)|A&base.B2i32(aW == 4) == 0 {
		goto k
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
	if G != bE {
		goto k
	}
	bF = 5
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(bF)
	C = 1
f:
	m.G0 = b + 80
	m.StepsLeft = c
	return C
l:
	w = aU
	x = g
	y = aS
	z = aT
	A = g
	goto a
u:
	aS = 1
	aT = v
	aU = 5
	goto l
s:
	aR = 1
	w = 4
	x = aR
	y = aR
	z = v
	A = g
	goto a
r:
	aQ = 1
	w = 3
	x = g
	y = aQ
	z = v
	A = aQ
	goto a
t:
	aO = 1
	if G == aO {
		goto N
	}
	aP = 17
O:
	aS = aO
	aT = aP
	aU = 2
	goto l
N:
	aP = 19
	goto O
e:
	aX = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = c - 1
	bK = Fn2726(m, H, bI, b+32, l1, z, bJ, y)
	a = m.M
	c = m.StepsLeft
	if bK == aX {
		C = aX
		goto f
	}
	f = b + 8
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+392)))
	if bL != 0 {
		goto P
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if bf != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(f))) = bl
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bR)
m:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bj != 0 {
		goto S
	}
	am = bS
T:
	*(*uint8)(unsafe.Add(a, uint32(am)+15)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(am)+14)) = uint8(w)
	C = 1
	goto f
J:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if bz != 0 {
		goto K
	}
	goto e
k:
	bG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 35
	m.StepsLeft = c - 1
	Fn11122(m, l0, b+76, b+75, b+8, b+68, b - -64, b+60, 1028)
	a = m.M
	c = m.StepsLeft
	C = 0
	goto f
L:
	j = aV
	goto M
P:
	bM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bM == 0 {
		q = k
		r = k
		s = k
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aZ = 32 - aY
	if p != 0 {
		goto U
	}
	a0 = 0
V:
	Z = p + a0<<2
	a1 = -2
	a2 = l1 * -1640531527
	if uint32(a2) <= 1 {
		goto W
	}
	B = a2 & a1
X:
	aa = int32(uint32(B) >> (uint(aY) % 32))
	ab = Z + aa<<4
	ac = p + aa<<2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		q = ab
		r = ac
		s = k
		goto b
	}
	if B == ad&-2 {
		goto Y
	}
Z:
	a3 = -1
	a4 = int32(int64(a3<<(uint(aZ)%32)) ^ int64(a3))
	ae = a4 & (aa + 1)
	a5 = Z + ae<<4
	af = p + ae<<2
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a6 == 0 {
		q = a5
		r = af
		s = k
		goto b
	}
	a7 = ae
	ag = a5
	ah = 2
	ai = a6
	a8 = af
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B == ai&-2 {
		goto ab
	}
ac:
	aj = (a7 + ah) & a4
	a9 = Z + aj<<4
	ak = p + aj<<2
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	if ba != 0 {
		a7 = aj
		ag = a9
		ah = ah + 1
		ai = ba
		a8 = ak
		goto aa
	}
	q = a9
	r = ak
	s = k
b:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	goto m
U:
	a0 = int32(1) << (uint(aZ) % 32)
	goto V
W:
	B = a1
	goto X
n:
	if 1 < uint32(bb) {
		goto ad
	}
	bd = 0
ae:
	q = al
	r = bc
	s = bd
	goto b
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if l1 == bN {
		al = ab
		bb = ad
		bc = ac
		goto n
	}
	goto Z
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if l1 == bO {
		al = ag
		bb = ai
		bc = a8
		goto n
	}
	goto ac
ad:
	bd = al
	goto ae
Q:
	t = l + 8
	bg = bf << 4
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(t)))
	if bP == l1 {
		goto ag
	}
	bh = 16
	bi = bg - bh
	if bi != 0 {
		t = t + bh
		bg = bi
		goto af
	}
	goto R
ag:
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto m
S:
	am = bj
	goto T
}
func Fn2854(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, C, f, s, D, E, F, i, l, n, t, u, v, g, w, x int32
	var y, z, A, h, G, H, I, J, j, K, L, k, o, p, q, N int32
	var O, r, P, Q, c, R, S, T, e int32
	var B, U int64
	d = 0
	C = m.G0
	f = C - 16
	m.G0 = f
	s = l0 + 628
	D = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	B = *(*int64)(unsafe.Add(a, uint32(s+D<<5)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	m.StepsLeft = b - 1
	E = Fn2871(m, l0, l1, f+12)
	a = m.M
	b = m.StepsLeft
	if E == d {
		e = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(F)+16))
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		goto g
	}
	if i == 0 {
		goto b
	}
	g = i
	w = d
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if int32(1)<<(uint(x)%32)&212480 != 0 {
		goto h
	}
	y = 0
i:
	if y == 0 {
		goto j
	}
	A = g
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if h == 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if G != 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if H != l {
		A = h
		goto k
	}
m:
	m.StepsLeft = b - 1
	I = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		e = d
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	U = *(*int64)(unsafe.Add(a, uint32(s+J<<5)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	K = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if uint32(K) <= 19 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)+4))
	p = (0-o)&7 + o
	q = p + 20
	N = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if base.B2i32(uint32(N) < uint32(q))|base.B2i32(uint32(q) < uint32(o)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	if p != 0 {
		c = p
		goto f
	}
e:
	m.StepsLeft = b - 1
	O = Fn2611(m, j, 20)
	a = m.M
	b = m.StepsLeft
	r = O
o:
	if r != 0 {
		c = r
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+73)) = uint8(Q)
	e = 0
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b - 1
	Fn2623(m, l0, base.I32_wrap_i64(B), 156, 0)
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
d:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 238, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
g:
	if i == 0 {
		goto b
	}
	n = i
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if int32(1)<<(uint(t)%32)&212480 != 0 {
		goto q
	}
	u = 0
r:
	if u != 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if v != 0 {
		n = v
		goto p
	}
	goto b
q:
	u = base.B2i32(uint32(t) <= 17)
	goto r
h:
	y = base.B2i32(uint32(x) <= 17)
	goto i
j:
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if z != 0 {
		g = z
		goto c
	}
	if w != 0 {
		goto d
	}
	goto b
l:
	g = h
	w = 1
	goto c
f:
	R = 1056
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	T = S & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = U&-4294967296 | B&4294967295
	e = c
	goto a
n:
	m.StepsLeft = b - 1
	L = Fn2612(m, j, 20)
	a = m.M
	b = m.StepsLeft
	r = L
	goto o
}
func Fn2875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, g, bn, b, d, bo, H, bp, e, h, bq, ap, aq, n, ar, v int32
	var as, I, at, J, au, av, K, br, bs, aw, L, ax, N, O, ay, az int32
	var bt, i, P, Q, R, S, aA, aB, T, bu, aC, aD, aE, aF, o, bv int32
	var bw, aG, aH, aI, bx, aJ, aK, U, V, aL, by, aM, W, X, Y, aN int32
	var w, aO, aP, aQ, aR, aS, aT, aU, p, x, y, z, A, bz, bA, bB int32
	var bC, bD, aV, bE, j, aW, bF, aX, bG, bH, aY, bI, bJ, bK, f, k int32
	var l, bL, bM, q, aZ, a0, a1, Z, a2, a3, B, aa, ab, ac, ad, bN int32
	var a4, a5, ae, a6, af, a7, a8, ag, ah, ai, a9, bO, aj, ba, ak, bb int32
	var al, bc, bd, be, r, s, t, bf, bg, u, bh, bP, bQ, bi, bj, bR int32
	var bk, bS, am, C int32
	var bl, bT, bU, bV, an, ao, bW, bX, D, E, bY, F, bZ, bm int64
	G = l4
	g = 0
	bn = m.G0
	b = bn - 80
	m.G0 = b
	d = b + 32
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	bp = m.G0
	e = bp - 16
	h = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+392)))
	if bq != 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = aD << 4
	if aD != 0 {
		goto p
	}
q:
	bx = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(bx)
	aJ = aE + h + 8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aJ
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
g:
	w = 17
	switch l3 - 3 {
	case 0:
		goto r
	case 1:
		goto s
	case 2, 3, 4, 5:
		goto t
	default:
	case 8:
		p = 1
		x = g
		y = g
		z = w
		A = g
		goto a
	case 9:
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8601008
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	goto g
d:
	U = base.I32_wrap_i64(int64(uint64(F) >> 32))
	V = base.I32_wrap_i64(F)
	if V == 0 {
		goto v
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1 < uint32(by) {
		goto w
	}
	aM = 0
x:
	W = V
	X = U
	Y = aM
	goto c
o:
	ap = -2
	aq = l2 * -1640531527
	if uint32(aq) <= 1 {
		goto y
	}
	n = aq & ap
z:
	ar = 0
	v = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if v == ar {
		W = g
		X = g
		Y = ar
		goto c
	}
	bl = *(*int64)(unsafe.Add(a, uint32(h)))
	as = base.I32_wrap_i64(bl) & 255
	I = int32(uint32(n) >> (uint(as) % 32))
	at = 2
	J = v + I<<(uint(at)%32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	au = 32 - as
	av = v + int32(1)<<(uint(au)%32)<<(uint(at)%32) + I<<4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 0 {
		goto A
	}
	if K&-2 != n {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(av)))
	if l2 != br {
		goto h
	}
	bU = *(*int64)(unsafe.Add(a, uint32(e)+8))
	F = bU
	goto d
y:
	n = ap
	goto z
A:
	bT = *(*int64)(unsafe.Add(a, uint32(e)+8))
	F = bT
	goto d
h:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bs)
	aw = -1
	bV = *(*int64)(unsafe.Add(a, uint32(e)))
	L = v
	ax = I
	N = 1
	O = K
	ay = J
	az = g
	an = bl
	ao = bV
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if az != 0 {
		i = L
		P = e
		D = an
		E = ao
		Q = 1
		goto i
	}
	if O == 1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = O | 1
	bX = *(*int64)(unsafe.Add(a, uint32(h)))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = bt
	P = e + 8
	D = bX
	E = ao
	Q = 0
i:
	R = (ax + N) & int32(int64(aw<<(uint(au)%32))^int64(aw))
	S = i + R<<2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	if i != 0 {
		goto D
	}
	aA = 0
E:
	aB = i + aA<<2 + R<<4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		goto F
	}
	aC = P
G:
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	bY = *(*int64)(unsafe.Add(a, uint32(aC)))
	F = bY
	goto d
C:
	bW = *(*int64)(unsafe.Add(a, uint32(e)+8))
	i = L
	P = e
	D = an
	E = bW
	Q = 1
	goto i
D:
	aA = int32(1) << (uint(32-base.I32_wrap_i64(D)&255) % 32)
	goto E
j:
	L = i
	ax = R
	N = N + 1
	O = T
	ay = S
	az = Q
	an = D
	ao = E
	goto B
F:
	if T&-2 != n {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aB)))
	if l2 != bu {
		goto j
	}
	aC = e + 8
	goto G
p:
	aF = aE
	o = h + 8
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	if bv == l2 {
		goto I
	}
	aH = 16
	aI = aF - aH
	if aI != 0 {
		aF = aI
		o = o + aH
		goto H
	}
	goto q
I:
	bw = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	goto g
v:
	aL = 0
	W = aL
	X = U
	Y = aL
	goto c
w:
	aM = V
	goto x
a:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if bz == 1 {
		goto J
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bB == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if uint32(bD) < 2 {
		goto e
	}
K:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aV != 0 {
		goto L
	}
	j = bE
M:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	if x&base.B2i32(aW == 3)|A&base.B2i32(aW == 4) == 0 {
		goto k
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
	if G != bF {
		goto k
	}
	aX = 5
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(aX)
	C = 1
f:
	m.G0 = b + 80
	m.StepsLeft = c
	return C
l:
	p = aU
	x = g
	y = aS
	z = aT
	A = g
	goto a
u:
	aS = 1
	aT = w
	aU = 5
	goto l
s:
	aR = 1
	p = 4
	x = aR
	y = aR
	z = w
	A = g
	goto a
r:
	aQ = 1
	p = 3
	x = g
	y = aQ
	z = w
	A = aQ
	goto a
t:
	aO = 1
	if G == aO {
		goto N
	}
	aP = 17
O:
	aS = aO
	aT = aP
	aU = 2
	goto l
N:
	aP = 19
	goto O
e:
	aY = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	m.StepsLeft = c - 1
	bK = Fn2726(m, H, bI, b+32, l2, z, bJ, y)
	a = m.M
	c = m.StepsLeft
	if bK == aY {
		C = aY
		goto f
	}
	f = b + 8
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+392)))
	if bL != 0 {
		goto P
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if bg != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(f))) = bm
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bR)
m:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bk != 0 {
		goto S
	}
	am = bS
T:
	*(*uint8)(unsafe.Add(a, uint32(am)+15)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(am)+14)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(p)
	C = 1
	goto f
J:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if bA != 0 {
		goto K
	}
	goto e
k:
	bG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 35
	m.StepsLeft = c - 1
	Fn2886(m, l0, b+76, b+75, b+8, b+68, b - -64, b+60)
	a = m.M
	c = m.StepsLeft
	C = 0
	goto f
L:
	j = aV
	goto M
P:
	bM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bM == 0 {
		r = k
		s = k
		t = k
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	a0 = 32 - aZ
	if q != 0 {
		goto U
	}
	a1 = 0
V:
	Z = q + a1<<2
	a2 = -2
	a3 = l2 * -1640531527
	if uint32(a3) <= 1 {
		goto W
	}
	B = a3 & a2
X:
	aa = int32(uint32(B) >> (uint(aZ) % 32))
	ab = Z + aa<<4
	ac = q + aa<<2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		r = ab
		s = ac
		t = k
		goto b
	}
	if B == ad&-2 {
		goto Y
	}
Z:
	a4 = -1
	a5 = int32(int64(a4<<(uint(a0)%32)) ^ int64(a4))
	ae = a5 & (aa + 1)
	a6 = Z + ae<<4
	af = q + ae<<2
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a7 == 0 {
		r = a6
		s = af
		t = k
		goto b
	}
	a8 = ae
	ag = a6
	ah = 2
	ai = a7
	a9 = af
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B == ai&-2 {
		goto ab
	}
ac:
	aj = (a8 + ah) & a5
	ba = Z + aj<<4
	ak = q + aj<<2
	bb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bb != 0 {
		a8 = aj
		ag = ba
		ah = ah + 1
		ai = bb
		a9 = ak
		goto aa
	}
	r = ba
	s = ak
	t = k
b:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	goto m
U:
	a1 = int32(1) << (uint(a0) % 32)
	goto V
W:
	B = a2
	goto X
n:
	if 1 < uint32(bc) {
		goto ad
	}
	be = 0
ae:
	r = al
	s = bd
	t = be
	goto b
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if l2 == bN {
		al = ab
		bc = ad
		bd = ac
		goto n
	}
	goto Z
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if l2 == bO {
		al = ag
		bc = ai
		bd = a9
		goto n
	}
	goto ac
ad:
	be = al
	goto ae
Q:
	u = l + 8
	bh = bg << 4
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if bP == l2 {
		goto ag
	}
	bi = 16
	bj = bh - bi
	if bj != 0 {
		u = u + bi
		bh = bj
		goto af
	}
	goto R
ag:
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto m
S:
	am = bk
	goto T
}
func Fn2896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, e, n, o, p, w, q, r, x, y, s, z, t, A, B int32
	var C, D, g, E, F, h, i, j, k, G, H, l, I, J, c, K int32
	var L, N, O, f int32
	var P, Q, R, u int64
	d = 0
	v = m.G0
	e = v - 16
	m.G0 = e
	m.StepsLeft = b - 1
	n = Fn2838(m, l0, d, l2, 1, d, d)
	a = m.M
	b = m.StepsLeft
	if n == d {
		f = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	x = Fn3351(m, l0+948, e+15, 2)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		f = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	s = y
e:
	if s&255 != 12 {
		goto f
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if z == 1109 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	P = *(*int64)(unsafe.Add(a, uint32(l0+D<<5+628)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	E = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if uint32(E) <= 23 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = (0-i)&7 + i
	k = j + 24
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if base.B2i32(uint32(G) < uint32(k))|base.B2i32(uint32(k) < uint32(i)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	if j != 0 {
		c = j
		goto c
	}
b:
	m.StepsLeft = b - 1
	H = Fn2611(m, g, 24)
	a = m.M
	b = m.StepsLeft
	l = H
j:
	if l != 0 {
		c = l
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+73)) = uint8(J)
	c = 0
c:
	if l3 != 0 {
		goto k
	}
	if c == 0 {
		f = d
		goto a
	}
	R = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	L = 1016
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(L)
	u = R
l:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	O = N & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = u | P&-4294967296
	f = c
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
d:
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = o - p
	w = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	q = (w + p) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+q<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(r)
	s = r
	goto e
f:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 181, 0, 1)
	a = m.M
	b = m.StepsLeft
	f = d
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8464383
	m.StepsLeft = b - 1
	Fn11114(m, l0, 176, e, 1)
	a = m.M
	b = m.StepsLeft
	f = d
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(t)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+33)))
	if B&2 == 0 {
		goto m
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+164)) = uint8(C)
	goto h
i:
	m.StepsLeft = b - 1
	F = Fn2612(m, g, 24)
	a = m.M
	b = m.StepsLeft
	l = F
	goto j
k:
	if c == 0 {
		f = d
		goto a
	}
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	K = 1020
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(K)
	u = Q
	goto l
}
func Fn2937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, g, bm, b, d, bn, H, bo, e, h, bp, ap, aq, n, ar, u int32
	var as, I, at, J, au, av, K, bq, br, aw, L, ax, N, O, ay, az int32
	var bs, i, P, Q, R, S, aA, aB, T, bt, aC, aD, aE, aF, o, bu int32
	var bv, aG, aH, aI, bw, aJ, aK, U, V, aL, bx, aM, W, X, Y, aN int32
	var v, aO, aP, aQ, aR, aS, aT, aU, w, x, y, z, A, by, bz, bA int32
	var bB, bC, aV, bD, j, aW, bE, bF, bG, bH, aX, bI, bJ, bK, f, k int32
	var l, bL, bM, p, aY, aZ, a0, Z, a1, a2, B, aa, ab, ac, ad, bN int32
	var a3, a4, ae, a5, af, a6, a7, ag, ah, ai, a8, bO, aj, a9, ak, ba int32
	var al, bb, bc, bd, q, r, s, be, bf, t, bg, bP, bQ, bh, bi, bR int32
	var bj, bS, am, C int32
	var bk, bT, bU, bV, an, ao, bW, bX, D, E, bY, F, bZ, bl int64
	G = l3
	g = 0
	bm = m.G0
	b = bm - 80
	m.G0 = b
	d = b + 32
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	bo = m.G0
	e = bo - 16
	h = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+392)))
	if bp != 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = aD << 4
	if aD != 0 {
		goto p
	}
q:
	bw = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(bw)
	aJ = aE + h + 8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aJ
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
g:
	v = 17
	switch l2 - 3 {
	case 0:
		goto r
	case 1:
		goto s
	case 2, 3, 4, 5:
		goto t
	default:
	case 8:
		w = 1
		x = g
		y = g
		z = v
		A = g
		goto a
	case 9:
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8601008
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	goto g
d:
	U = base.I32_wrap_i64(int64(uint64(F) >> 32))
	V = base.I32_wrap_i64(F)
	if V == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1 < uint32(bx) {
		goto w
	}
	aM = 0
x:
	W = V
	X = U
	Y = aM
	goto c
o:
	ap = -2
	aq = l1 * -1640531527
	if uint32(aq) <= 1 {
		goto y
	}
	n = aq & ap
z:
	ar = 0
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if u == ar {
		W = g
		X = g
		Y = ar
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(h)))
	as = base.I32_wrap_i64(bk) & 255
	I = int32(uint32(n) >> (uint(as) % 32))
	at = 2
	J = u + I<<(uint(at)%32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	au = 32 - as
	av = u + int32(1)<<(uint(au)%32)<<(uint(at)%32) + I<<4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 0 {
		goto A
	}
	if K&-2 != n {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(av)))
	if l1 != bq {
		goto h
	}
	bU = *(*int64)(unsafe.Add(a, uint32(e)+8))
	F = bU
	goto d
y:
	n = ap
	goto z
A:
	bT = *(*int64)(unsafe.Add(a, uint32(e)+8))
	F = bT
	goto d
h:
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(br)
	aw = -1
	bV = *(*int64)(unsafe.Add(a, uint32(e)))
	L = u
	ax = I
	N = 1
	O = K
	ay = J
	az = g
	an = bk
	ao = bV
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if az != 0 {
		i = L
		P = e
		D = an
		E = ao
		Q = 1
		goto i
	}
	if O == 1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = O | 1
	bX = *(*int64)(unsafe.Add(a, uint32(h)))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = bs
	P = e + 8
	D = bX
	E = ao
	Q = 0
i:
	R = (ax + N) & int32(int64(aw<<(uint(au)%32))^int64(aw))
	S = i + R<<2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	if i != 0 {
		goto D
	}
	aA = 0
E:
	aB = i + aA<<2 + R<<4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		goto F
	}
	aC = P
G:
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	bY = *(*int64)(unsafe.Add(a, uint32(aC)))
	F = bY
	goto d
C:
	bW = *(*int64)(unsafe.Add(a, uint32(e)+8))
	i = L
	P = e
	D = an
	E = bW
	Q = 1
	goto i
D:
	aA = int32(1) << (uint(32-base.I32_wrap_i64(D)&255) % 32)
	goto E
j:
	L = i
	ax = R
	N = N + 1
	O = T
	ay = S
	az = Q
	an = D
	ao = E
	goto B
F:
	if T&-2 != n {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if l1 != bt {
		goto j
	}
	aC = e + 8
	goto G
p:
	aF = aE
	o = h + 8
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if bu == l1 {
		goto I
	}
	aH = 16
	aI = aF - aH
	if aI != 0 {
		aF = aI
		o = o + aH
		goto H
	}
	goto q
I:
	bv = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(bv)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	goto g
v:
	aL = 0
	W = aL
	X = U
	Y = aL
	goto c
w:
	aM = V
	goto x
a:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if by == 1 {
		goto J
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bA == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uint32(bC) < 2 {
		goto e
	}
K:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aV != 0 {
		goto L
	}
	j = bD
M:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	if x&base.B2i32(aW == 3)|A&base.B2i32(aW == 4) == 0 {
		goto k
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
	if G != bE {
		goto k
	}
	bF = 5
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(bF)
	C = 1
f:
	m.G0 = b + 80
	m.StepsLeft = c
	return C
l:
	w = aU
	x = g
	y = aS
	z = aT
	A = g
	goto a
u:
	aS = 1
	aT = v
	aU = 5
	goto l
s:
	aR = 1
	w = 4
	x = aR
	y = aR
	z = v
	A = g
	goto a
r:
	aQ = 1
	w = 3
	x = g
	y = aQ
	z = v
	A = aQ
	goto a
t:
	aO = 1
	if G == aO {
		goto N
	}
	aP = 17
O:
	aS = aO
	aT = aP
	aU = 2
	goto l
N:
	aP = 19
	goto O
e:
	aX = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = c - 1
	bK = Fn2726(m, H, bI, b+32, l1, z, bJ, y)
	a = m.M
	c = m.StepsLeft
	if bK == aX {
		C = aX
		goto f
	}
	f = b + 8
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+392)))
	if bL != 0 {
		goto P
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if bf != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(f))) = bl
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bR)
m:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bj != 0 {
		goto S
	}
	am = bS
T:
	*(*uint8)(unsafe.Add(a, uint32(am)+15)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(am)+14)) = uint8(w)
	C = 1
	goto f
J:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if bz != 0 {
		goto K
	}
	goto e
k:
	bG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 35
	m.StepsLeft = c - 1
	Fn2886(m, l0, b+76, b+75, b+8, b+68, b - -64, b+60)
	a = m.M
	c = m.StepsLeft
	C = 0
	goto f
L:
	j = aV
	goto M
P:
	bM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bM == 0 {
		q = k
		r = k
		s = k
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aZ = 32 - aY
	if p != 0 {
		goto U
	}
	a0 = 0
V:
	Z = p + a0<<2
	a1 = -2
	a2 = l1 * -1640531527
	if uint32(a2) <= 1 {
		goto W
	}
	B = a2 & a1
X:
	aa = int32(uint32(B) >> (uint(aY) % 32))
	ab = Z + aa<<4
	ac = p + aa<<2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		q = ab
		r = ac
		s = k
		goto b
	}
	if B == ad&-2 {
		goto Y
	}
Z:
	a3 = -1
	a4 = int32(int64(a3<<(uint(aZ)%32)) ^ int64(a3))
	ae = a4 & (aa + 1)
	a5 = Z + ae<<4
	af = p + ae<<2
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a6 == 0 {
		q = a5
		r = af
		s = k
		goto b
	}
	a7 = ae
	ag = a5
	ah = 2
	ai = a6
	a8 = af
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B == ai&-2 {
		goto ab
	}
ac:
	aj = (a7 + ah) & a4
	a9 = Z + aj<<4
	ak = p + aj<<2
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	if ba != 0 {
		a7 = aj
		ag = a9
		ah = ah + 1
		ai = ba
		a8 = ak
		goto aa
	}
	q = a9
	r = ak
	s = k
b:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	goto m
U:
	a0 = int32(1) << (uint(aZ) % 32)
	goto V
W:
	B = a1
	goto X
n:
	if 1 < uint32(bb) {
		goto ad
	}
	bd = 0
ae:
	q = al
	r = bc
	s = bd
	goto b
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if l1 == bN {
		al = ab
		bb = ad
		bc = ac
		goto n
	}
	goto Z
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if l1 == bO {
		al = ag
		bb = ai
		bc = a8
		goto n
	}
	goto ac
ad:
	bd = al
	goto ae
Q:
	t = l + 8
	bg = bf << 4
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(t)))
	if bP == l1 {
		goto ag
	}
	bh = 16
	bi = bg - bh
	if bi != 0 {
		t = t + bh
		bg = bi
		goto af
	}
	goto R
ag:
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto m
S:
	am = bj
	goto T
}
func Fn3182(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, e, j, n, y, k, o, p, z, l, q, A, B, r, s, C int32
	var f, t, u, v, g, d, w, h, D, i, E int32
	var F, G, H, I, c float64
	x = m.G0
	e = x - 16
	m.G0 = e
	if l1&-268435456 == 268435456 {
		goto e
	}
	l = l1 & -268238848
	if l != 537001984 {
		goto f
	}
	f = int32(uint32(l1) >> 6)
	t = f & 255
	if uint32(t) <= 9 {
		goto g
	}
	if uint32(t) <= 35 {
		g = f + 87
		goto b
	}
	u = f & 255
	if uint32(u) <= 61 {
		g = f + 29
		goto b
	}
	if u == 62 {
		goto h
	}
	v = 95
i:
	g = v
b:
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(g)
	d = l1 & 63
	if uint32(d) <= 9 {
		goto j
	}
	if uint32(d) <= 35 {
		h = d + 87
		goto c
	}
	if uint32(d) <= 61 {
		h = d + 29
		goto c
	}
	if d == 62 {
		goto k
	}
	w = 95
l:
	h = w
c:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(h)
	m.StepsLeft = b - 1
	I = Fn1801(m, e+14, 2)
	a = m.M
	b = m.StepsLeft
	c = I
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
m:
	D = m.G0
	i = D - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	m.StepsLeft = b - 1
	E = Fn10873(m, 8584077, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = E
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = l1 & 268435455
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(n) <= uint32(j) {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = *(*int32)(unsafe.Add(a, uint32(y+j<<2)))
	o = k + 12
	p = *(*int32)(unsafe.Add(a, uint32(k)+4))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if z&1 != 0 {
		m.StepsLeft = b - 1
		G = Fn1803(m, o, p)
		a = m.M
		b = m.StepsLeft
		c = G
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn1801(m, o, p)
	a = m.M
	b = m.StepsLeft
	c = F
	goto a
n:
	c = base.F64_convert_i32_u(l1 & 255)
	goto a
f:
	if l != 536936448 {
		goto o
	}
	r = 255
	s = 48
	if uint32((l1-s)&r) <= 9 {
		c = base.F64_convert_i32_u(l1&r - s)
		goto a
	}
	if 0 <= base.I32_extend8_s(l1) {
		goto p
	}
	if l1&255 != 160 {
		goto d
	}
	c = float64(0)
	goto a
o:
	if l != 536870912 {
		goto n
	}
	q = l1 & 65535 * 12
	A = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	B = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	H = Fn1801(m, A, B)
	a = m.M
	b = m.StepsLeft
	c = H
	goto a
d:
	c = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a
p:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1&127)+uint32(_consts[23]))))
	if C == 0 {
		goto d
	}
	c = float64(0)
	goto a
g:
	g = f | 48
	goto b
h:
	v = 36
	goto i
j:
	h = d | 48
	goto c
k:
	w = 36
	goto l
}
func Fn3258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, j, e, t, u, v, w, x, y, b, d, f, k, l, z, A int32
	var B, C, D, E, n, F, G, o, H, I, p, J, i, q, K, L int32
	var g, N, O, P, r, Q, h, R int32
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if s != 0 {
		goto a
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if f != -1 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	l = d + 5
	if l < 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+300))
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(C-d) <= 4 {
		goto f
	}
	n = l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = 151
	*(*uint8)(unsafe.Add(a, uint32(F+d))) = uint8(G)
	o = *(*int32)(unsafe.Add(a, uint32(b)+184))
	H = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(H) < uint32(o) {
		goto h
	}
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(I+d)+1)) = B
	p = d
j:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+540))
	i = l1 - J
	q = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if uint32(q) <= uint32(i) {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	*(*int32)(unsafe.Add(a, uint32(K+i<<2))) = p
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if L != 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = g + 424
	N = *(*int32)(unsafe.Add(a, uint32(g)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+424)) = l0 + 124
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = 8
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = P
	m.StepsLeft = c
	return r
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if j != 0 {
		goto m
	}
n:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(y)
	goto b
m:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	t = *(*int32)(unsafe.Add(a, uint32(e)+140))
	u = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(t+u<<2))) = j
	v = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = v + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	goto n
l:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Q = m.G0
	h = Q - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	m.StepsLeft = c - 1
	R = Fn10873(m, 8584077, h)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = R
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = f + 5
	if k < f {
		goto o
	}
	if d == k {
		p = f
		goto j
	}
	goto d
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+74)) = uint8(A)
	m.StepsLeft = c
	return 0
f:
	m.StepsLeft = c - 1
	D = Fn11124(m, b+12, 5, 128)
	a = m.M
	c = m.StepsLeft
	if D != 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)+20))
		n = E + 5
		goto g
	}
	m.StepsLeft = c
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = o
	goto i
}
func Fn3296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, D, E, q, f, r, j, F, G, H, I, d, J, K int32
	var L, s, g, k, l, t, u, n, N, O, v, P, Q, w, R, S int32
	var T, U, V, W, X, x, e, o, y, h, i, Y, Z, z, aa, p int32
	var A int32
	B = m.G0
	c = B - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l3
	C = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	q = 952
	f = l0 - q
	r = c + 48
	j = C + (E - D)
	m.StepsLeft = b - 1
	F = Fn11131(m, l0, r, j, q, 928)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+52))
	H = *(*int32)(unsafe.Add(a, uint32(f)+760))
	if G != H {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn3264(m, l0, r, j)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	d = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	L = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	s = l1
	g = c + 15
	k = L
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 1
	t = k + l
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	n = g + 5
	N = 32
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(N)
	O = 30768
	*(*uint16)(unsafe.Add(a, uint32(g+l))) = uint16(O)
	v = 4
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u&15)+uint32(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint32(g+v))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(v)%32)))+uint32(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(Q)
	w = s - l
	if w&255 != 0 {
		s = w
		g = n
		k = t
		goto e
	}
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	m.StepsLeft = b - 1
	Fn11130(m, l0, j, c+12, c+8, 952, 864)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(f)+36))
	T = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 16
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	W = Fn1116(m, d, T, S, U, V, 338, c)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	Fn6544(m, X, c+48, d, l2, c+76)
	a = m.M
	b = m.StepsLeft
c:
	x = c + 44
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	if e != 0 {
		goto f
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	if A != 0 {
		goto g
	}
h:
	m.G0 = c + 80
	m.StepsLeft = b
	return
d:
	J = *(*int32)(unsafe.Add(a, uint32(f)+24))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+73)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	goto c
f:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y != 0 {
		goto i
	}
	p = o
j:
	if e+12 != p {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	h = o
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if i != 0 {
		goto n
	}
o:
	z = h + 4
	if uint32(z) < uint32(o+y<<2) {
		h = z
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	p = aa
	goto j
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if Y&1 != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto q
k:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto l
g:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto h
}
func Fn3305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, D, E, q, f, r, j, F, G, H, I, d, J, K int32
	var L, s, g, k, l, t, u, n, N, O, v, P, Q, w, R, S int32
	var T, U, V, W, X, x, e, o, y, h, i, Y, Z, z, aa, p int32
	var A int32
	B = m.G0
	c = B - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l3
	C = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	q = 940
	f = l0 - q
	r = c + 48
	j = C + (E - D)
	m.StepsLeft = b - 1
	F = Fn11131(m, l0, r, j, q, 916)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+52))
	H = *(*int32)(unsafe.Add(a, uint32(f)+760))
	if G != H {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn3264(m, l0, r, j)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	d = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	L = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	s = l1
	g = c + 15
	k = L
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 1
	t = k + l
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	n = g + 5
	N = 32
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(N)
	O = 30768
	*(*uint16)(unsafe.Add(a, uint32(g+l))) = uint16(O)
	v = 4
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u&15)+uint32(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint32(g+v))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(v)%32)))+uint32(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(Q)
	w = s - l
	if w&255 != 0 {
		s = w
		g = n
		k = t
		goto e
	}
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	m.StepsLeft = b - 1
	Fn11130(m, l0, j, c+12, c+8, 940, 852)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(f)+36))
	T = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 16
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	W = Fn1116(m, d, T, S, U, V, 338, c)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	Fn6544(m, X, c+48, d, l2, c+76)
	a = m.M
	b = m.StepsLeft
c:
	x = c + 44
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	if e != 0 {
		goto f
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	if A != 0 {
		goto g
	}
h:
	m.G0 = c + 80
	m.StepsLeft = b
	return
d:
	J = *(*int32)(unsafe.Add(a, uint32(f)+24))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+73)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	goto c
f:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y != 0 {
		goto i
	}
	p = o
j:
	if e+12 != p {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	h = o
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if i != 0 {
		goto n
	}
o:
	z = h + 4
	if uint32(z) < uint32(o+y<<2) {
		h = z
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	p = aa
	goto j
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if Y&1 != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto q
k:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto l
g:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto h
}
func Fn3367(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, z, f, A, b, B, C, D, k, E, h, e, l, F, G, H int32
	var i, n, o, j, p, q, r, s, t, I, u, J, d, g, v, K int32
	var L, N, O, P, w, Q, R, x, S int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y&-3 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(j)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == 0 {
		d = j
		goto a
	}
	r = j
	s = q
	t = p
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = 1
	if uint32(u) < uint32(I-u) {
		d = r
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = base.I64_extend_i32_u(t) | 4294967296
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = J
a:
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	v = g + 1
	if v < 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if g == N {
		goto e
	}
	w = v
f:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = 172
	*(*uint8)(unsafe.Add(a, uint32(Q+g))) = uint8(R)
	x = *(*int32)(unsafe.Add(a, uint32(d)+184))
	S = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(S) < uint32(x) {
		goto g
	}
h:
	m.StepsLeft = c
	return 1
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = c - 1
	b = Fn1061(m, 76)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 416
	D = *(*int32)(unsafe.Add(a, uint32(f)+416))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+416)) = b
	if uint32(z-1) < 2 {
		goto j
	}
	k = 6
k:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(k)
	E = *(*int32)(unsafe.Add(a, uint32(f)+420))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
l:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	if e != 0 {
		goto m
	}
	i = b
n:
	if i == 0 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	r = n
	s = i
	t = o
	goto c
i:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+73)) = uint8(C)
	goto l
j:
	k = 7
	goto k
m:
	l = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if l != e+44 {
		goto p
	}
q:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	m.StepsLeft = c - 1
	Fn1062(m, e)
	a = m.M
	c = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = H
	goto n
p:
	m.StepsLeft = c - 1
	Fn1062(m, l)
	a = m.M
	c = m.StepsLeft
	goto q
o:
	m.StepsLeft = c
	return 0
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+74)) = uint8(L)
	m.StepsLeft = c
	return 0
e:
	m.StepsLeft = c - 1
	O = Fn11124(m, d+12, 1, 128)
	a = m.M
	c = m.StepsLeft
	if O != 0 {
		P = *(*int32)(unsafe.Add(a, uint32(d)+20))
		w = P + 1
		goto f
	}
	m.StepsLeft = c
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = x
	goto h
}
func Fn3379(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, d, I, r, e, J, K, L, N, O, P, Q, f, b, s, t int32
	var p, g, u, h, v, R, S, T, U, V, W, w, X, Y, x, Z int32
	var aa, i, j, y, z, ab, k, A, B, q, l, C, D, ac, E, ad int32
	var ae, F, af, G, n, ag, ah, ai, aj, ak, al, am, an, o int32
	H = m.G0
	d = H - 16
	m.G0 = d
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if I != 0 {
		goto d
	}
e:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if Q != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if r != 0 {
		goto g
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(P)
	goto e
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	J = *(*int32)(unsafe.Add(a, uint32(e)+140))
	K = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(J+K<<2))) = r
	L = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = L + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f != -1 {
		goto k
	}
l:
	E = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	ae = Fn2989(m, l0+4, ad, 153, 5)
	a = m.M
	c = m.StepsLeft
	if ae == E {
		o = E
		goto a
	}
	F = 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if af == 0 {
		o = F
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if G != 0 {
		goto m
	}
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(an)
	o = F
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return o
k:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	t = d + 12
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if g == s {
		goto c
	}
	u = g + 5
	if u < g {
		goto o
	}
	if p != u {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	i = 1
b:
	if i == 0 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = j - f
	z = 0
	if base.B2i32(y < j)^base.B2i32(z < f) == z {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = p
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = h + 5
	if v < 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+300))
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(U-h) <= 4 {
		goto t
	}
	w = v
u:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = 151
	*(*uint8)(unsafe.Add(a, uint32(X+h))) = uint8(Y)
	x = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(Z) < uint32(x) {
		goto v
	}
w:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aa+h)+1)) = T
	i = 1
	goto b
s:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+74)) = uint8(S)
	i = 0
	goto b
t:
	m.StepsLeft = c - 1
	V = Fn2959(m, b+12, 5)
	a = m.M
	c = m.StepsLeft
	if V != 0 {
		W = *(*int32)(unsafe.Add(a, uint32(b)+20))
		w = W + 5
		goto u
	}
	i = 0
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = x
	goto w
p:
	o = 0
	goto a
x:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if ac == 0 {
		goto i
	}
	goto l
q:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = f
	A = y
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = k + (ab + 1)
	q = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	if q == 0 {
		goto x
	}
	l = k + q
	if base.B2i32(q < 0) != base.B2i32(l < k) {
		goto j
	}
	C = j - l
	D = 0
	if base.B2i32(C < j)^base.B2i32(D < l) == D {
		k = l
		A = C
		goto y
	}
	goto r
m:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+140))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+144))
	*(*int32)(unsafe.Add(a, uint32(ag+ah<<2))) = G
	ai = *(*int32)(unsafe.Add(a, uint32(n)+144))
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto n
}
func Fn3387(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, g, Z, k, aa, ab, l, v, w, x, ac, ad, y, h, n, o int32
	var z, ae, af, ag, p, I, q, J, ah, K, L, N, ai, aj, O, ak int32
	var al, c, P, am, an, ao, ap, aq, A, Q, ar, as, at, B, au, av int32
	var C, R, S, e, aw, T, D, E, r, ax, f, F, ay, s, i, U int32
	var G, az, aA, V, j, t, W, aB, X, aC, aD, aE, d, H, aF, aG int32
	var u, aH int32
	_, _ = al, au
	Y = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)+32))
	g = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	if Z == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if uint32(aa) <= 71 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	w = (0-v)&7 + v
	x = w + 72
	ac = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if base.B2i32(uint32(ac) < uint32(x))|base.B2i32(uint32(x) < uint32(v)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	if w != 0 {
		h = w
		goto h
	}
c:
	m.StepsLeft = b - 1
	ad = Fn2611(m, k, 72)
	a = m.M
	b = m.StepsLeft
	y = ad
i:
	if y == 0 {
		goto j
	}
	h = y
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	base.MemoryFill(m, h+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = h
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o != 0 {
		goto k
	}
l:
	af = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if af == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	p = ag
d:
	I = 0
	if p != 0 {
		goto m
	}
	N = I
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(N) < uint32(ai) {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))))
	if aj == 0 {
		goto o
	}
p:
	c = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	P = *(*int32)(unsafe.Add(a, uint32(c)+144))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+968))
	if an == 3 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if ao != 99 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	A = aq - 1
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(Q) <= uint32(A) {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(ar+A<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(c))) = as - -1048576
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	B = *(*int32)(unsafe.Add(a, uint32(at)+68))
	au = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(B)+1260)), base.Ui32(int32(1))))
	av = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+1276)), uint32(av))
	C = *(*int32)(unsafe.Add(a, uint32(B)+112))
	R = C + 24168
	m.StepsLeft = b - 1
	S = Fn1044(m, R)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto r
	}
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(aC+40))) = S
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b
	return 0
q:
	aG = m.G0
	u = aG - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(u))) = A
	m.StepsLeft = b - 1
	aH = Fn10873(m, 8584077, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = aH
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aE = m.G0
	d = aE - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8424931
	H = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, H, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	aF = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	Fn973(m, aF, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = H
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b - 1
	ab = Fn2612(m, k, 72)
	a = m.M
	b = m.StepsLeft
	y = ab
	goto i
a:
	m.StepsLeft = b
	return h
k:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z != o {
		p = z
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ae != o+16 {
		p = z
		goto d
	}
	goto l
m:
	q = p
	J = I
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = ah + (J - q) - 16
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if L != 0 {
		q = L
		J = K
		goto s
	}
	N = K
	goto n
o:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))) = uint8(O)
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	al = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ak)+2284)), base.Ui32(O)))
	goto p
t:
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(aD+40))) = X
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
r:
	e = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[33])))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[34]))))
	if e != 0 {
		goto u
	}
	T = 0
v:
	D = T << 2
	E = e + D
	r = E + D
	if e == 0 {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(ax) {
		s = e
		i = E
		goto b
	}
	f = e + 4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = f + D
	if uint32(r) <= uint32(F) {
		s = f
		i = F
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(ay) < 2 {
		f = f + 4
		goto x
	}
	s = f
	i = F
b:
	if i != r {
		goto y
	}
e:
	m.StepsLeft = b - 1
	X = Fn1046(m, R)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto t
	}
	goto a
u:
	T = int32(1) << (uint(32-aw) % 32)
	goto v
w:
	s = 0
	i = E
	goto b
y:
	U = s
	G = i
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	aA = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(az)+28)), uint32(aA))
	V = 4
	j = G + V
	t = U + V
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(j) {
		goto B
	}
	W = 4
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aB) < 2 {
		j = j + W
		t = t + W
		goto A
	}
B:
	if j != r {
		U = t
		G = j
		goto z
	}
	goto e
	goto e
}
func Fn3420(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, d, p, q, e, H, I, J, K, L, r, s, f, t, g, u int32
	var v, b, N, w, O, x, P, Q, R, S, T, h, y, U, V, W int32
	var i, X, Y, z, A, B, Z, aa, ab, j, ac, C, D, ad, E, k int32
	var l, ae, F, n, o int32
	_, _, _, _, _, _ = I, K, X, Z, aa, ab
	G = 0
	d = int32(1) << (uint(int32(uint32(l1)>>4)) % 32)
	p = l1 & -16384
	q = int32(uint32(l1)>>9) & 31
	e = p | q<<2
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if d&H == G {
		goto c
	}
d:
	m.StepsLeft = c
	return
c:
	if l2 == 0 {
		goto e
	}
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if J&d != 0 {
		goto a
	}
	K = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(d)))
a:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if L == l1 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = -2
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(f&t))) = g | f&u
	*(*int32)(unsafe.Add(a, uint32(g&t)+4)) = f | g&u
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l2 != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = 48
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+48))))
	ab = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(B)+48)), base.Ui32(v)))
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(j)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+293)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+21)) = uint8(base.B2i32(ac != j))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if C == j {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = -2
	k = ad & E
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l&E)+4)) = l&1 | l1
	m.StepsLeft = c
	return
e:
	I = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(p+q<<2)+384)), base.Ui32(int32(int64(d)^int64(int32(-1))))))
	goto a
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r&1 != 0 {
		goto j
	}
	s = r & -2
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = s
	goto g
j:
	s = 0
	goto k
l:
	ae = *(*int32)(unsafe.Add(a, uint32(z)+4))
	F = -2
	n = ae & F
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(o&F)+4)) = o&1 | l1
	goto d
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	w = N + v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = w
	O = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if uint32(O<<3) < uint32(w) {
		goto m
	}
n:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if z != 0 {
		goto l
	}
	A = l1 | 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = l1
	m.StepsLeft = c
	return
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+968))
	if Q == 3 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if R != 99 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	h = T - 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if uint32(y) <= uint32(h) {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	V = *(*int32)(unsafe.Add(a, uint32(U+h<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = V - -1048576
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	i = *(*int32)(unsafe.Add(a, uint32(W)+68))
	X = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(i)+1260)), base.Ui32(int32(1))))
	Y = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+1276)), uint32(Y))
	m.StepsLeft = c - 1
	Fn7353(m, i)
	a = m.M
	c = m.StepsLeft
b:
	goto n
o:
	m.StepsLeft = c - 1
	Fn10874(m, h, y)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	D = l1 | 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = l1
	m.StepsLeft = c
	return
}
func Fn3421(m *base.Module, l0 int32, l1 int32, l2 int32) {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var j, d, k, v, c, O, w, i, l, x, n, y, o, z, p, A int32
	var q, B, r, C, s, D, E, P, e, f, g, F, G, b, Q, H int32
	var R, I, S, T, U, V, W, t, J, X, Y, Z, u, aa, ab, K int32
	var L, ac, ad, ae, N, af, ag, ah, ai int32
	_, _, _, _, _, _ = aa, ae, af, ag, ah, ai
	j = l1 & -1048576
	d = j | 84
	k = int32(uint32(l1) >> 12)
	v = k & 255
	c = int32(uint32(v) >> 5)
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+c<<2)))))
	w = O & (int32(-1) << (uint(k) % 32))
	if w != 0 {
		goto d
	}
	i = 256
	l = c + 1
	if l == 8 {
		g = i
		goto a
	}
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+l<<2)))))
	if x != 0 {
		e = l
		f = x
		goto b
	}
	n = c + 2
	if n == 8 {
		g = i
		goto a
	}
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+n<<2)))))
	if y != 0 {
		e = n
		f = y
		goto b
	}
	o = c + 3
	if o == 8 {
		g = i
		goto a
	}
	z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+o<<2)))))
	if z != 0 {
		e = o
		f = z
		goto b
	}
	p = c + 4
	if p == 8 {
		g = i
		goto a
	}
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+p<<2)))))
	if A != 0 {
		e = p
		f = A
		goto b
	}
	q = c + 5
	if q == 8 {
		g = i
		goto a
	}
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+q<<2)))))
	if B != 0 {
		e = q
		f = B
		goto b
	}
	r = c + 6
	if r == 8 {
		g = i
		goto a
	}
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+r<<2)))))
	if C != 0 {
		e = r
		f = C
		goto b
	}
	s = c + 7
	if s == 8 {
		g = i
		goto a
	}
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+s<<2)))))
	if D != 0 {
		e = s
		f = D
		goto b
	}
	if c == 0 {
		g = i
		goto a
	}
	E = c | 8
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d+E<<2)))))
	e = E
	f = P
b:
	g = base.I32_ctz(f) | e<<5
a:
	F = k & 31
	G = (g-v)<<12 + 4096
	if l2 != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = 48
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)+48))))
	ah = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(N)+48)), base.Ui32(G)))
	ai = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(l1)>>15)&28)+116)), base.Ui32(base.I32_rotl(int32(-2), F))))
	m.StepsLeft = h
	return
d:
	e = c
	f = w
	goto b
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	H = Q + G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = H
	R = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if uint32(R<<3) < uint32(H) {
		goto f
	}
g:
	K = int32(1) << (uint(F) % 32)
	L = int32(uint32(l1)>>15)&28 + (j | 20)
	ac = 0
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	if K&ad == ac {
		goto h
	}
i:
	m.StepsLeft = h
	return
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	S = *(*int32)(unsafe.Add(a, uint32(I)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+968))
	if T == 3 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if U != 99 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	t = W - 1
	J = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if uint32(J) <= uint32(t) {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	Y = *(*int32)(unsafe.Add(a, uint32(X+t<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = Y - -1048576
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	u = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	aa = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(u)+1260)), base.Ui32(int32(1))))
	ab = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+1276)), uint32(ab))
	m.StepsLeft = h - 1
	Fn7353(m, u)
	a = m.M
	h = m.StepsLeft
c:
	goto g
j:
	m.StepsLeft = h - 1
	Fn10874(m, t, J)
	a = m.M
	h = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ae = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(L))), base.Ui32(K)))
	goto i
}
func Fn3476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bD, c, o, H, aN, I, J, K, s, aO, L, N, bE, p, d int32
	var t, O, aP, P, q, bF, aQ, bG, bH, bI, aR, Q, bJ, aS, bK, u int32
	var R, aT, aU, aV, aW, bL, bM, bN, aX, S, bO, aY, aZ, a0, T, a1 int32
	var a2, r, v, bP, n, bQ, bR, bS, a3, bT, w, U, a4, V, W, X int32
	var x, a5, Y, Z, bU, aa, a6, ab, ac, ad, y, a7, ae, af, a8, ag int32
	var z, bV, ah, bW, e, ai, bX, a9, aj, ba, bY, ak, bZ, b0, b1, b2 int32
	var bb, b3, bc, al, b4, f, am, b5, bd, an, be, b6, ao, b7, b8, b9 int32
	var ca, bf, A, cb, bg, ap, cc, g, aq, cd, bh, ar, bi, ce, as, cf int32
	var cg, ch, ci, bj, B, cj, bk, at, ck, h, au, cl, bl, av, bm, cm int32
	var aw, cn, co, cp, cq, bn, C, cr, bo, ax, cs, i, ay, ct, bp, az int32
	var bq, cu, aA, cv, cw, cx, cy, br, D, cz, bs, aB, cA, j, aC, cB int32
	var bt, aD, bu, cC, aE, cD, cE, cF, cG, bv, E, cH, bw, aF, cI, k int32
	var aG, cJ, bx, aH, by, cK, aI, cL, cM, cN, cO, bz, F, cP, bA, aJ int32
	var cQ, l, aK, cR, bB, aL, bC, cS, aM, cT, cU, cV, cW int32
	var cX int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bX, bZ, b1, b2, b5, b7, b9, ca, cd, cf, ch, ci, cl, cn, cp, cq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ct, cv, cx, cy, cB, cD, cF, cG, cJ, cL, cN, cO, cR, cT, cV, cW
	G = 0
	bD = m.G0
	c = bD - 144
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	m.StepsLeft = b - 1
	o = Fn926(m, l0)
	a = m.M
	b = m.StepsLeft
	if o == G {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if base.B2i32(H == 0)|base.B2i32(H != aN) != 0 {
		L = H
		N = aN
		goto c
	}
	I = o + 1
	J = 8466762
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if s == 0 {
		L = s
		N = K
		goto c
	}
	aO = 1
	if s == K {
		I = I + aO
		J = J + aO
		goto i
	}
	L = s
	N = K
c:
	if L-N == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = 8
	m.StepsLeft = b - 1
	bE = Fn1018(m, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = o + bE
	p = c + 136
	d = c + 124
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if t != O {
		goto k
	}
	aU = O
	aV = t
l:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aW == bL {
		goto m
	}
	aX = aW
n:
	S = aX + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	if S == 0 {
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = bO + S<<3
	*(*int32)(unsafe.Add(a, uint32(aY-4))) = aU
	*(*int32)(unsafe.Add(a, uint32(aY-8))) = aV
	T = 1
d:
	if T == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if uint32(a1-3) <= 4294967293 {
		goto q
	}
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a2)
	r = *(*int32)(unsafe.Add(a, uint32(c)+124))
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	bP = m.G0
	n = bP - 128
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, n, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cX = Fn1007(m, n, 10, a2, 2147483648)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto r
	}
s:
	m.G0 = n + 128
	*(*int64)(unsafe.Add(a, uint32(l4))) = base.I64_extend_i32_s(base.I32_wrap_i64(cX)) * 1000000
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if v == a3 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if a3 != bT {
		goto e
	}
	if a1 != 2 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(r)+8))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if base.B2i32(U == 0)|base.B2i32(U != a4) != 0 {
		Y = U
		Z = a4
		goto g
	}
	V = w + 1
	W = 8481379
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if x == 0 {
		Y = x
		Z = X
		goto g
	}
	a5 = 1
	if x == X {
		V = V + a5
		W = W + a5
		goto t
	}
	Y = x
	Z = X
g:
	if Y-Z == 0 {
		goto u
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if base.B2i32(aa == 0)|base.B2i32(aa != a6) != 0 {
		ae = aa
		af = a6
		goto h
	}
	ab = w + 1
	ac = 8476350
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if y == 0 {
		ae = y
		af = ad
		goto h
	}
	a7 = 1
	if y == ad {
		ab = ab + a7
		ac = ac + a7
		goto v
	}
	ae = y
	af = ad
h:
	if ae-af != 0 {
		goto w
	}
f:
	if r == 8 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 144
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn929(m, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l0
	bv = 8632177
	E = c + 80
	cH = m.G0
	bw = 16
	aF = cH - bw
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = E
	cI = m.G0
	k = cI - 1072
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+1052)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+1068)) = 1024
	*(*int32)(unsafe.Add(a, uint32(k)+1056)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(k)+1060)) = 0
	aG = k + bw
	*(*int32)(unsafe.Add(a, uint32(k)+1064)) = aG
	m.StepsLeft = b - 1
	cJ = Fn10906(m, k+1056, bv, E)
	a = m.M
	b = m.StepsLeft
	bx = 1023
	aH = *(*int32)(unsafe.Add(a, uint32(k)+1060))
	if uint32(bx) <= uint32(aH) {
		goto x
	}
	by = aH
y:
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(by+aG))) = uint8(cK)
	aI = *(*int32)(unsafe.Add(a, _consts[17]))
	if aH <= 1023 {
		goto z
	}
	cM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	cN = Fn1052(m, aI, bv, cM)
	a = m.M
	b = m.StepsLeft
A:
	m.StepsLeft = b - 1
	cO = Fn965(m, aI)
	a = m.M
	b = m.StepsLeft
	m.G0 = k + 1072
	m.G0 = aF + 16
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1
	bz = 8452465
	F = c - -64
	cP = m.G0
	bA = 16
	aJ = cP - bA
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = F
	cQ = m.G0
	l = cQ - 1072
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+1052)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+1068)) = 1024
	*(*int32)(unsafe.Add(a, uint32(l)+1056)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(l)+1060)) = 0
	aK = l + bA
	*(*int32)(unsafe.Add(a, uint32(l)+1064)) = aK
	m.StepsLeft = b - 1
	cR = Fn10906(m, l+1056, bz, F)
	a = m.M
	b = m.StepsLeft
	bB = 1023
	aL = *(*int32)(unsafe.Add(a, uint32(l)+1060))
	if uint32(bB) <= uint32(aL) {
		goto B
	}
	bC = aL
C:
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(bC+aK))) = uint8(cS)
	aM = *(*int32)(unsafe.Add(a, _consts[17]))
	if aL <= 1023 {
		goto D
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	cV = Fn1052(m, aM, bz, cU)
	a = m.M
	b = m.StepsLeft
E:
	m.StepsLeft = b - 1
	cW = Fn965(m, aM)
	a = m.M
	b = m.StepsLeft
	m.G0 = l + 1072
	m.G0 = aJ + 16
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l0
	bn = 8632177
	C = c + 112
	cr = m.G0
	bo = 16
	ax = cr - bo
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = C
	cs = m.G0
	i = cs - 1072
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+1052)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+1068)) = 1024
	*(*int32)(unsafe.Add(a, uint32(i)+1056)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(i)+1060)) = 0
	ay = i + bo
	*(*int32)(unsafe.Add(a, uint32(i)+1064)) = ay
	m.StepsLeft = b - 1
	ct = Fn10906(m, i+1056, bn, C)
	a = m.M
	b = m.StepsLeft
	bp = 1023
	az = *(*int32)(unsafe.Add(a, uint32(i)+1060))
	if uint32(bp) <= uint32(az) {
		goto F
	}
	bq = az
G:
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(bq+ay))) = uint8(cu)
	aA = *(*int32)(unsafe.Add(a, _consts[17]))
	if az <= 1023 {
		goto H
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	cx = Fn1052(m, aA, bn, cw)
	a = m.M
	b = m.StepsLeft
I:
	m.StepsLeft = b - 1
	cy = Fn965(m, aA)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + 1072
	m.G0 = ax + 16
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l1
	br = 8452465
	D = c + 96
	cz = m.G0
	bs = 16
	aB = cz - bs
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = D
	cA = m.G0
	j = cA - 1072
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+1052)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+1068)) = 1024
	*(*int32)(unsafe.Add(a, uint32(j)+1056)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(j)+1060)) = 0
	aC = j + bs
	*(*int32)(unsafe.Add(a, uint32(j)+1064)) = aC
	m.StepsLeft = b - 1
	cB = Fn10906(m, j+1056, br, D)
	a = m.M
	b = m.StepsLeft
	bt = 1023
	aD = *(*int32)(unsafe.Add(a, uint32(j)+1060))
	if uint32(bt) <= uint32(aD) {
		goto J
	}
	bu = aD
K:
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(bu+aC))) = uint8(cC)
	aE = *(*int32)(unsafe.Add(a, _consts[17]))
	if aD <= 1023 {
		goto L
	}
	cE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	cF = Fn1052(m, aE, br, cE)
	a = m.M
	b = m.StepsLeft
M:
	m.StepsLeft = b - 1
	cG = Fn965(m, aE)
	a = m.M
	b = m.StepsLeft
	m.G0 = j + 1072
	m.G0 = aB + 16
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0
	bf = 8632177
	A = c + 48
	cb = m.G0
	bg = 16
	ap = cb - bg
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = A
	cc = m.G0
	g = cc - 1072
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+1052)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+1068)) = 1024
	*(*int32)(unsafe.Add(a, uint32(g)+1056)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(g)+1060)) = 0
	aq = g + bg
	*(*int32)(unsafe.Add(a, uint32(g)+1064)) = aq
	m.StepsLeft = b - 1
	cd = Fn10906(m, g+1056, bf, A)
	a = m.M
	b = m.StepsLeft
	bh = 1023
	ar = *(*int32)(unsafe.Add(a, uint32(g)+1060))
	if uint32(bh) <= uint32(ar) {
		goto N
	}
	bi = ar
O:
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(bi+aq))) = uint8(ce)
	as = *(*int32)(unsafe.Add(a, _consts[17]))
	if ar <= 1023 {
		goto P
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	ch = Fn1052(m, as, bf, cg)
	a = m.M
	b = m.StepsLeft
Q:
	m.StepsLeft = b - 1
	ci = Fn965(m, as)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + 1072
	m.G0 = ap + 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	bj = 8452465
	B = c + 32
	cj = m.G0
	bk = 16
	at = cj - bk
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = B
	ck = m.G0
	h = ck - 1072
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+1052)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+1068)) = 1024
	*(*int32)(unsafe.Add(a, uint32(h)+1056)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(h)+1060)) = 0
	au = h + bk
	*(*int32)(unsafe.Add(a, uint32(h)+1064)) = au
	m.StepsLeft = b - 1
	cl = Fn10906(m, h+1056, bj, B)
	a = m.M
	b = m.StepsLeft
	bl = 1023
	av = *(*int32)(unsafe.Add(a, uint32(h)+1060))
	if uint32(bl) <= uint32(av) {
		goto R
	}
	bm = av
S:
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(bm+au))) = uint8(cm)
	aw = *(*int32)(unsafe.Add(a, _consts[17]))
	if av <= 1023 {
		goto T
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	cp = Fn1052(m, aw, bj, co)
	a = m.M
	b = m.StepsLeft
U:
	m.StepsLeft = b - 1
	cq = Fn965(m, aw)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + 1072
	m.G0 = at + 16
	goto a
p:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8601710
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	a8 = 8632177
	ag = 16
	z = c + ag
	bV = m.G0
	ah = bV - ag
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = z
	bW = m.G0
	e = bW - 1072
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+1052)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+1068)) = 1024
	*(*int32)(unsafe.Add(a, uint32(e)+1056)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(e)+1060)) = 0
	ai = e + ag
	*(*int32)(unsafe.Add(a, uint32(e)+1064)) = ai
	m.StepsLeft = b - 1
	bX = Fn10906(m, e+1056, a8, z)
	a = m.M
	b = m.StepsLeft
	a9 = 1023
	aj = *(*int32)(unsafe.Add(a, uint32(e)+1060))
	if uint32(a9) <= uint32(aj) {
		goto V
	}
	ba = aj
W:
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(ba+ai))) = uint8(bY)
	ak = *(*int32)(unsafe.Add(a, _consts[17]))
	if aj <= 1023 {
		goto X
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	b1 = Fn1052(m, ak, a8, b0)
	a = m.M
	b = m.StepsLeft
Y:
	m.StepsLeft = b - 1
	b2 = Fn965(m, ak)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + 1072
	m.G0 = ah + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	bb = 8452465
	b3 = m.G0
	bc = 16
	al = b3 - bc
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = c
	b4 = m.G0
	f = b4 - 1072
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+1052)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+1068)) = 1024
	*(*int32)(unsafe.Add(a, uint32(f)+1056)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(f)+1060)) = 0
	am = f + bc
	*(*int32)(unsafe.Add(a, uint32(f)+1064)) = am
	m.StepsLeft = b - 1
	b5 = Fn10906(m, f+1056, bb, c)
	a = m.M
	b = m.StepsLeft
	bd = 1023
	an = *(*int32)(unsafe.Add(a, uint32(f)+1060))
	if uint32(bd) <= uint32(an) {
		goto Z
	}
	be = an
aa:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(be+am))) = uint8(b6)
	ao = *(*int32)(unsafe.Add(a, _consts[17]))
	if an <= 1023 {
		goto ab
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	b9 = Fn1052(m, ao, bb, b8)
	a = m.M
	b = m.StepsLeft
ac:
	m.StepsLeft = b - 1
	ca = Fn965(m, ao)
	a = m.M
	b = m.StepsLeft
	m.G0 = f + 1072
	m.G0 = al + 16
	goto a
o:
	a0 = 0
	m.StepsLeft = b - 1
	Fn10874(m, a0, a0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aZ = 0
	m.StepsLeft = b - 1
	Fn10874(m, aZ, aZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aP = O
	P = t
	q = t
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bF == 44 {
		goto af
	}
	u = aP
	R = P
ag:
	aT = q + 1
	if aT != u {
		aP = u
		P = R
		q = aT
		goto ae
	}
	aU = u
	aV = R
	goto l
af:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aQ == bG {
		goto ah
	}
	aR = aQ
ai:
	Q = aR + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	if Q == 0 {
		goto ad
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = bJ + Q<<3
	*(*int32)(unsafe.Add(a, uint32(aS-4))) = q
	*(*int32)(unsafe.Add(a, uint32(aS-8))) = P
	bK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	u = bK
	R = q + 1
	goto ag
ah:
	m.StepsLeft = b - 1
	bH = Fn3475(m, d)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
		aR = bI
		goto ai
	}
	T = 0
	goto d
m:
	m.StepsLeft = b - 1
	bM = Fn3475(m, d)
	a = m.M
	b = m.StepsLeft
	if bM != 0 {
		bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
		aX = bN
		goto n
	}
	T = 0
	goto d
r:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+104))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(n)+40))
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ + (v + (bR - bS))
	goto s
u:
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(bU)
	goto f
V:
	ba = a9
	goto W
X:
	m.StepsLeft = b - 1
	bZ = Fn977(m, ai, ak)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	be = bd
	goto aa
ab:
	m.StepsLeft = b - 1
	b7 = Fn977(m, am, ao)
	a = m.M
	b = m.StepsLeft
	goto ac
N:
	bi = bh
	goto O
P:
	m.StepsLeft = b - 1
	cf = Fn977(m, aq, as)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	bm = bl
	goto S
T:
	m.StepsLeft = b - 1
	cn = Fn977(m, au, aw)
	a = m.M
	b = m.StepsLeft
	goto U
F:
	bq = bp
	goto G
H:
	m.StepsLeft = b - 1
	cv = Fn977(m, ay, aA)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	bu = bt
	goto K
L:
	m.StepsLeft = b - 1
	cD = Fn977(m, aC, aE)
	a = m.M
	b = m.StepsLeft
	goto M
x:
	by = bx
	goto y
z:
	m.StepsLeft = b - 1
	cL = Fn977(m, aG, aI)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	bC = bB
	goto C
D:
	m.StepsLeft = b - 1
	cT = Fn977(m, aK, aM)
	a = m.M
	b = m.StepsLeft
	goto E
}
func Fn3487(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var W, b, v, X, Y, Z, aa, w, ab, h, x, f, y, ac, z, k int32
	var ad, d, ae, A, af, B, l, C, ag, D, n, E, F, ah, ai, g int32
	var G, H, aj, o, p, ak, i, al, I, am, an, ao, ap, aq, ar, J int32
	var as, at int32
	var au, e, K, q, r, L, N, j, O, P, s, Q, av, R, t, S int64
	var u, T, U, V, aw, ax, ay int64
	_, _ = aa, ah
	W = m.G0
	b = W - 112
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38])))
	if v != 99 {
		goto e
	}
f:
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+3196))))
	if ai != 99 {
		goto g
	}
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+160))
	if Z == 0 {
		goto h
	}
i:
	goto f
h:
	au = *(*int64)(unsafe.Add(a, uint32(l0)+3216))
	*(*int64)(unsafe.Add(a, uint32(l0)+3216)) = au + 1
	m.StepsLeft = c - 1
	Fn3484(m, l0, 0, v, 63)
	a = m.M
	c = m.StepsLeft
	aa = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if w != 0 {
		goto j
	}
k:
	ah = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(int32(1))))
	goto i
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	h = ab
	x = w << 2
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+20))))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+36))
	z = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if z == -1 {
		goto m
	}
	k = z
n:
	if uint32(k) <= uint32(y) {
		goto o
	}
	d = f
p:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if ae != 0 {
		goto a
	}
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+48))))
	af = *(*int32)(unsafe.Add(a, uint32(d)+60))
	B = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if B == -1 {
		goto q
	}
	l = B
r:
	if uint32(l) <= uint32(A) {
		goto s
	}
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+72))))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+84))
	D = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if D == -1 {
		goto t
	}
	n = D
u:
	if uint32(C) < uint32(n) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3485(m, l0, d, 29, C, n)
	a = m.M
	c = m.StepsLeft
a:
	E = 4
	F = x - E
	if F != 0 {
		h = h + E
		x = F
		goto l
	}
	goto k
m:
	k = ac
	goto n
o:
	m.StepsLeft = c - 1
	Fn3485(m, l0, f, 6, y, k)
	a = m.M
	c = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	d = ad
	goto p
q:
	l = af
	goto r
s:
	m.StepsLeft = c - 1
	Fn3485(m, l0, d, 5, A, l)
	a = m.M
	c = m.StepsLeft
	goto a
t:
	n = ag
	goto u
v:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if g == 99 {
		goto b
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[47])))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+2924))
	if G != 0 {
		goto x
	}
	if e == 0 {
		goto y
	}
	K = e >> 63
	q = 1000000
	r = 0
	L = e & 4294967295
	N = q * L
	j = 32
	O = L * r
	P = int64(uint64(e) >> (uint(j) % 64))
	s = O + q*P
	Q = N + s<<(uint(j)%64)
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(Q) < uint64(N))) + (r*P + (base.I64_extend_i32_u(base.B2i32(uint64(s) < uint64(O)))<<(uint(j)%64) | int64(uint64(s)>>(uint(j)%64)))) + (e*r + K*q)
	av = *(*int64)(unsafe.Add(a, uint32(b)+8))
	R = *(*int64)(unsafe.Add(a, uint32(b)))
	if av != R>>63 {
		goto z
	}
	t = R
A:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1000
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	S = 1000000
	if t <= S {
		goto B
	}
	u = t
C:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	p = b - -64
	ak = m.G0
	i = ak - 16
	m.G0 = i
	al = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = c - 1
	I = Fn918(m, al, 1, i+8)
	a = m.M
	c = m.StepsLeft
	if I != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	T = *(*int64)(unsafe.Add(a, uint32(i)+8))
	U = 1000000000
	V = base.I64_div_u_s(T, U)
	*(*int64)(unsafe.Add(a, uint32(p))) = V
	aw = T - V*U
	*(*uint32)(unsafe.Add(a, uint32(p)+8)) = uint32(aw)
E:
	m.G0 = i + 16
	ax = int64(*(*int32)(unsafe.Add(a, uint32(b)+72)))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax + (ay*1000000000 + u)
c:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+3260))
	if an == 0 {
		goto F
	}
	m.StepsLeft = c - 1
	Fn3488(m, l0, 0, b+16, g)
	a = m.M
	c = m.StepsLeft
d:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if 3 <= uint32(at) {
		goto v
	}
	goto b
g:
	g = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+3196))))
	goto w
x:
	m.StepsLeft = c - 1
	m.T0[G].(func(*base.Module, int32, int32, int64))(m, b+16, g, e)
	a = m.M
	c = m.StepsLeft
	goto c
y:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	aj = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 9223372036854775807
	goto c
z:
	t = K ^ 9223372036854775807
	goto A
B:
	u = S
	goto C
D:
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(am+40))) = I
	goto E
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+3244)) = 4294967296
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+68))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+112))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4017)))
	if ar != 0 {
		m.StepsLeft = c - 1
		Fn3488(m, l0, 0, b+16, g)
		a = m.M
		c = m.StepsLeft
		goto d
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	as = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 9223372036854775807
	m.StepsLeft = c - 1
	Fn3488(m, l0, 1, b - -64, g)
	a = m.M
	c = m.StepsLeft
	goto d
}
func Fn3525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q int32
	_, _, _, _, _, _, _, _, _, _, _, _ = g, j, n, q, t, w, z, C, F, I, L, P
	d = m.G0
	c = d - 16
	m.G0 = c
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
	default:
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8611737
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	m.StepsLeft = b
	return Q
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, l3)
	a = m.M
	b = m.StepsLeft
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+44))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, l3)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+40))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, l3)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+36))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, l3)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+32))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, l3)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+28))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, l3)
	a = m.M
	b = m.StepsLeft
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, l3)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, l3)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, l3)
	a = m.M
	b = m.StepsLeft
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, l3)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, l3)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, l3)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn3553(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, v, w, x, y, z, A, B, h, C, i, b, j, k, d, l int32
	var e, n, D, E, F, o, p, q, G, r, f, g, s, H, I, J int32
	var K, L, N, O, P, t, Q int32
	_, _, _ = A, F, O
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if u == 3 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 0 {
		goto c
	}
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if H == 4 {
		goto e
	}
f:
	m.StepsLeft = c
	return
g:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if 5 <= uint32(w) {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+52))
	m.StepsLeft = c - 1
	A = m.T0[z].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	B = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(B)
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(h)
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+25)) = uint16(C)
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25400816
	goto b
c:
	b = i
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j&1 != 0 {
		goto j
	}
	k = j & -2
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = -2
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(d&l)+4)) = e | d&n
	*(*int32)(unsafe.Add(a, uint32(e&l)+8)) = d | e&n
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+32))
	m.StepsLeft = c - 1
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, b, l0)
	a = m.M
	c = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+1748))
	if p == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	r = -2
	f = G & r
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g&r)+8)) = g&1 | b
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s != 0 {
		b = s
		goto i
	}
	goto d
j:
	k = 0
	goto k
l:
	q = b | 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+1748)) = b
	goto m
e:
	I = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if 5 <= uint32(J) {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+52))
	m.StepsLeft = c - 1
	O = m.T0[N].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	P = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(P)
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(t)
	Q = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+25)) = uint16(Q)
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25400816
	goto f
}
func Fn3781(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, l, u, v, n, e, N, w, x, y, z, f, g, O, P int32
	var Q, A, B, C, o, D, E, F, p, h, i, G, R, q, H, I int32
	var J, j, k, S, T, U, K, V, r, s, t, L int32
	_, _ = Q, U
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 4 {
		goto d
	}
	m.StepsLeft = a - 1
	l = Fn1061(m, 4)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if u == 0 {
		goto b
	}
	v = 4
	n = l
	e = v
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	*(*int32)(unsafe.Add(b, uint32(n))) = N
	w = 4
	x = e + w
	if uint32(x) < uint32(u<<2+v) {
		n = n + w
		e = x
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if y == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = z
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	if g != 0 {
		goto h
	}
i:
	A = f + 4
	if uint32(A) < uint32(z+y<<2) {
		f = A
		goto g
	}
b:
	B = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	m.StepsLeft = a
	return B
c:
	m.StepsLeft = a
	return L
a:
	m.StepsLeft = a - 1
	Fn1062(m, r)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(b, uint32(l0))) = s
	L = 1
	goto c
j:
	o = 1
	D = 0
	E = 3
	F = d << (uint(E) % 32)
	p = d<<(uint(o)%32) | base.B2i32(uint32(E) < uint32(o<<(uint(D-base.I32_clz(F-o))%32)-F))
	m.StepsLeft = a - 1
	h = Fn1061(m, p<<2)
	b = m.M
	a = m.StepsLeft
	if h == D {
		L = 0
		goto c
	}
	i = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = i + c
	R = *(*int32)(unsafe.Add(b, uint32(G)))
	*(*int32)(unsafe.Add(b, uint32(G))) = 0
	*(*int32)(unsafe.Add(b, uint32(i+h))) = R
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	H = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	I = q + H<<2
	J = i + 4
	if uint32(c+J) < uint32(I) {
		i = J
		goto k
	}
	if H == 0 {
		goto l
	}
	j = q
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(j))) = 0
	if k != 0 {
		goto n
	}
o:
	K = j + 4
	if uint32(K) < uint32(I) {
		j = K
		goto m
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = V
	s = h
	t = p
	goto a
p:
	m.StepsLeft = a - 1
	C = Fn1061(m, 4)
	b = m.M
	a = m.StepsLeft
	if C != 0 {
		r = c
		s = C
		t = 1
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == 0 {
		goto p
	}
	if uint32(d) < 268435456 {
		goto j
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
h:
	O = *(*int32)(unsafe.Add(b, uint32(g)))
	P = *(*int32)(unsafe.Add(b, uint32(O)))
	m.StepsLeft = a - 1
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1062(m, g)
	b = m.M
	a = m.StepsLeft
	goto i
l:
	r = q
	s = h
	t = p
	goto a
n:
	S = *(*int32)(unsafe.Add(b, uint32(k)))
	T = *(*int32)(unsafe.Add(b, uint32(S)))
	m.StepsLeft = a - 1
	U = m.T0[T].(func(*base.Module, int32) int32)(m, k)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1062(m, k)
	b = m.M
	a = m.StepsLeft
	goto o
}
func Fn3798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, f, g, z, o, p, i, q, h, A, B, C, D, E, r int32
	var s, F, t, G, H, u, I, J, d, j, K, v, L, N, k, O int32
	var w, P, Q, x, R, l, S, e, n, T int32
	y = m.G0
	c = y - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if base.B2i32(f == 25516576)|base.B2i32(f == 25516600) != 0 {
		l = 0
		goto b
	}
	g = f - 16
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = g - int32(uint32(o)>>18)&16376
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	i = int32(uint32(o) >> 21)
	q = z + i + 2
	h = q << 3
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C != 25358736 {
		goto c
	}
	if base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(l3)%32))&1 == 0)|base.B2i32(28 <= uint32(l3)) != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3<<2)+uint32(_consts[49])))
	if uint32(D) < uint32(q) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l1 + 32
	if h != 0 {
		goto e
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = E + i<<3
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = r
	s = r - 16
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = F | 1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if G != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = c + 12
	m.StepsLeft = b - 1
	I = Fn3688(m, H+776, u, u, c+8)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto a
	}
	J = m.G0
	d = J - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8458847
	j = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, j, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	K = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	Fn973(m, K, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = j
	base.Wasm_trap_unreachable()
	for {
	}
h:
	S = m.G0
	e = S - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8458847
	n = e + 32
	m.StepsLeft = b - 1
	Fn3720(m, n, 8452071, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	T = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	Fn973(m, T, 8631474, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = n
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return l
a:
	l = h
	goto b
c:
	v = 0
	m.StepsLeft = b - 1
	L = Fn3700(m, c+4, l1, h)
	a = m.M
	b = m.StepsLeft
	if L == v {
		l = v
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = N + i<<3
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = k + 16
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = O & -2
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if P != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	x = c + 12
	m.StepsLeft = b - 1
	R = Fn3688(m, Q+776, x, x, c+8)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto h
	}
	goto a
e:
	base.MemoryCopy(m, l1+16, p, h)
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	goto a
}
func Fn3940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, aQ, aR, aS, c, Q, z, n, A, aT, R, f, S, g, aU, B int32
	var o, C, p, j, T, U, V, W, X, q, Y, aV, D, Z, aa, ab int32
	var aW, aX, ac, ad, E, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, ae int32
	var r, af, ag, k, ah, ai, aj, ak, d, al, am, an, F, s, a8, t int32
	var a9, ba, u, G, H, I, bb, bc, J, h, bd, be, bf, ao, bg, ap int32
	var bh, bi, aq, ar, as, at, au, av, bj, bk, bl, aw, v, ax, ay, l int32
	var az, aA, aB, aC, e, aD, aE, aF, K, w, bm, x, bn, bo, y, L int32
	var N, O, bp, bq, P, i, br, bs, bt, aG, bu, aH, bv, bw, aI, aJ int32
	var aK, aL, aM, aN, bx, by, aO, bz int32
	var bA int64
	aP = l1
	aQ = l2
	aR = l3
	aS = m.G0
	c = aS - 16
	m.G0 = c
	Q = l0 + 72
	if l5 != 0 {
		goto i
	}
	z = Q
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	A = n + 20
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(aT-R) < uint32(A) {
		goto k
	}
	ac = R
	ad = n
l:
	if l6 != 0 {
		goto m
	}
	E = Q
n:
	aY = 56
	*(*uint8)(unsafe.Add(a, uint32(ac+ad))) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(aZ+a0+2))) = uint16(aP)
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(a1+a2+4))) = uint16(aQ)
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(a3+a4+6))) = uint16(aR)
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(a5+a6+8))) = l4
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ae = a7 + 12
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
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bj+bk+12))) = av
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aw = bl + 16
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
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(bx+by+aO))) = aN
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bz + 20
	m.G0 = c + aO
	m.StepsLeft = b
	return
i:
	z = l5
	goto j
k:
	f = l0 + 32
	S = 1024
	if uint32(A) < uint32(S) {
		g = S
		goto b
	}
	if uint32(A) <= 1048576 {
		g = int32(1) << (uint(0-base.I32_clz(n+19)) % 32)
		goto b
	}
	g = (n + 1048595) & -1048576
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
	bA = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bA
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
	E = l6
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
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	t = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if uint32(a9) <= 23 {
		goto M
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)+4))
	H = (0-G)&7 + G
	I = H + 24
	bb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if base.B2i32(uint32(bb) < uint32(I))|base.B2i32(uint32(I) < uint32(G)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = I
	if H != 0 {
		h = H
		goto N
	}
e:
	m.StepsLeft = b - 1
	bc = Fn2611(m, t, 24)
	a = m.M
	b = m.StepsLeft
	J = bc
O:
	if J == 0 {
		goto P
	}
	h = J
N:
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = *(*int32)(unsafe.Add(a, uint32(bf)))
	if ao != 0 {
		goto Q
	}
	ap = h
R:
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bh, ap)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bi + aq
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
	ba = Fn2612(m, t, 24)
	a = m.M
	b = m.StepsLeft
	J = ba
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	ap = bg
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
	bm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	x = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if uint32(bn) <= 23 {
		goto W
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(y)+4))
	N = (0-L)&7 + L
	O = N + 24
	bp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if base.B2i32(uint32(bp) < uint32(O))|base.B2i32(uint32(O) < uint32(L)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = O
	if N != 0 {
		i = N
		goto X
	}
h:
	m.StepsLeft = b - 1
	bq = Fn2611(m, x, 24)
	a = m.M
	b = m.StepsLeft
	P = bq
Y:
	if P == 0 {
		goto Z
	}
	i = P
X:
	br = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bs
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	aG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if aG != 0 {
		goto aa
	}
	aH = i
ab:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bv, aH)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bw + aI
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
	bo = Fn2612(m, x, 24)
	a = m.M
	b = m.StepsLeft
	P = bo
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	aH = bu
	goto ab
t:
	aM = int32(uint32(v) >> (uint(aL) % 32))
	goto u
}
func Fn4043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var V, d, C, D, e, c, W, X, E, j, t, F, u, k, l, G int32
	var H, I, v, f, g, Y, J, K, n, w, Z, L, x, o, p, N int32
	var O, P, y, h, i, aa, Q, R, q, r, S, z, T, ab, U, A int32
	var B int32
	var s int64
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_wrap_i64(s)
	C = (V - d) << 3
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = base.I32_wrap_i64(int64(uint64(s) >> 32))
	c = C + (D - e)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if W == 1 {
		goto e
	}
	if 4294967296 <= uint64(s) {
		goto f
	}
	x = d
	o = c
g:
	if 32 <= uint32(o) {
		goto h
	}
	h = x
	i = o
i:
	if i == 0 {
		q = h
		r = i
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = -1
	R = (aa ^ Q) & int32(uint32(Q)>>(uint(32-i)%32))
	if R == 0 {
		q = h
		r = i
		goto a
	}
	A = h
	B = R
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_ctz(B)
	m.StepsLeft = b
	return
c:
	z = C + D
	T = 31
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z & T
	ab = base.I32_div_s(z-T, int32(32))
	if 0 <= c {
		goto j
	}
	U = ab
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + U<<2
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_ctz(S)
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	m.StepsLeft = b
	return
e:
	if 4294967296 <= uint64(s) {
		goto l
	}
	u = d
	k = c
m:
	if 32 <= uint32(k) {
		goto n
	}
	f = u
	g = k
o:
	if g == 0 {
		q = f
		r = g
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	J = Y & int32(base.Ui32(int32(-1))>>(uint(32-g)%32))
	if J == 0 {
		q = f
		r = g
		goto a
	}
	A = f
	B = J
	goto b
l:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	E = -1
	j = 32 - e
	if uint32(c) < uint32(j) {
		goto p
	}
	t = j
q:
	F = X & (E << (uint(e) % 32) & int32(uint32(E)>>(uint(j-t)%32)))
	if F != 0 {
		S = F
		goto d
	}
	if uint32(c) <= uint32(j) {
		goto c
	}
	u = d + 4
	k = c - t
	goto m
p:
	t = c
	goto q
n:
	l = u
	G = k
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H != 0 {
		A = l
		B = H
		goto b
	}
	I = l + 4
	v = G - 32
	if 31 < uint32(v) {
		l = I
		G = v
		goto r
	}
	f = I
	g = v
	goto o
f:
	K = -1
	n = 32 - e
	if uint32(c) < uint32(n) {
		goto s
	}
	w = n
t:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	L = K << (uint(e) % 32) & int32(uint32(K)>>(uint(n-w)%32)) & (Z ^ -1)
	if L != 0 {
		S = L
		goto d
	}
	if uint32(c) <= uint32(n) {
		goto c
	}
	x = d + 4
	o = c - w
	goto g
s:
	w = c
	goto t
h:
	p = x
	N = o
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if O != -1 {
		goto v
	}
	P = p + 4
	y = N - 32
	if 31 < uint32(y) {
		p = P
		N = y
		goto u
	}
	h = P
	i = y
	goto i
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_ctz(O ^ -1)
	m.StepsLeft = b
	return
j:
	U = int32(uint32(z) >> 5)
	goto k
}
func Fn4062(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, d, D, b, h, i, n, E, o, p, F, q, G, j, H, r int32
	var I, J, K, L, N, O, k, f, P, s, t, Q, u, R, S, T int32
	var U, V, W, v, w, x, l, y, z, g, A, B, C, X, Y int32
	e = m.G0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(D)+24))
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uint32(n) <= uint32(i) {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if uint32(e) <= uint32(E) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if r&3 != 0 {
		goto b
	}
	I = r | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	m.StepsLeft = c - 1
	m.T0[K].(func(*base.Module, int32, int32))(m, d, l0)
	a = m.M
	c = m.StepsLeft
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	N = L&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(N)
b:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O != 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	s = 4
	t = k | P&s
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(t)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	u = (k|Q)&8 | t&-9
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(u)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	S = u&239 | (k|R)&16
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	switch T - s {
	case 0:
		goto f
	default:
	case 2:
		goto c
	case 5:
		goto g
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(f)+19)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+19)) = uint16(Y)
c:
	m.G0 = e
	m.StepsLeft = c
	return
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o != 0 {
		goto h
	}
i:
	j = 1
d:
	if uint32(n) <= uint32(i) {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+92+j<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	if uint32(H) < uint32(e) {
		goto e
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	goto b
h:
	p = 2
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	q = *(*int32)(unsafe.Add(a, uint32(F)+568))
	if q == 0 {
		j = p
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)+296))
	if G != q {
		j = p
		goto d
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	goto k
g:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(f)+19)))
	w = int32(uint32(v) >> 8)
	x = 255
	l = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if uint32(x) <= uint32(l) {
		goto l
	}
	y = l
m:
	z = 0
	if z <= l {
		goto n
	}
	g = z
o:
	if uint32(g) < uint32(w) {
		goto p
	}
	A = g
q:
	B = v & 255
	if uint32(g) < uint32(B) {
		goto r
	}
	C = g
s:
	X = A<<8 | C
	*(*uint16)(unsafe.Add(a, uint32(l1)+19)) = uint16(X)
	m.G0 = e
	m.StepsLeft = c
	return
f:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	V = *(*int32)(unsafe.Add(a, uint32(U)+40))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V)+19)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+19)) = uint16(W)
	m.G0 = e
	m.StepsLeft = c
	return
l:
	y = x
	goto m
n:
	g = y
	goto o
p:
	A = w
	goto q
r:
	C = B
	goto s
}
func Fn4083(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, s, I, J, t, e, c, h, i, u, K, v, j, w, L int32
	var x, y, k, l, z, N, O, n, A, B, C, f, o, D, P, E int32
	var F, p, q, G, Q, R, r int32
	var H int64
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g <= d {
		e = d
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if I != 0 {
		e = d
		c = 0
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = 1
	e = J + t
	c = t
a:
	if c < g {
		goto b
	}
	f = e
c:
	if uint32(f) <= 1114110 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	h = e
	i = c << 3
	u = g - c
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int64)(unsafe.Add(a, uint32(K+i)))
	v = base.I32_wrap_i64(H) - 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j < w {
		goto g
	}
	x = 1
	y = w<<(uint(x)%32) | x
	m.StepsLeft = b - 1
	k = Fn11164(m, l2, y, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < l {
		goto h
	}
	n = l
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n + 1
	*(*int64)(unsafe.Add(a, uint32(k+n<<3))) = base.I64_extend_i32_u(h) | base.I64_extend_i32_u(v)<<32
j:
	A = 1
	B = base.I32_wrap_i64(int64(uint64(H)>>32)) + A
	C = u - A
	if C != 0 {
		h = B
		i = i + 8
		u = C
		goto f
	}
	f = B
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j + 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(L+j<<3))) = base.I64_extend_i32_u(h) | base.I64_extend_i32_u(v)<<32
	goto j
h:
	z = l << 3
	if z != 0 {
		goto k
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = O
	goto i
k:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, k, N, z)
	goto l
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o < D {
		goto m
	}
	E = 1
	F = D<<(uint(E)%32) | E
	m.StepsLeft = b - 1
	p = Fn11164(m, l2, F, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < q {
		goto n
	}
	r = q
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r + 1
	*(*int64)(unsafe.Add(a, uint32(p+r<<3))) = base.I64_extend_i32_u(f) | 4785070309113856
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(P+o<<3))) = base.I64_extend_i32_u(f) | 4785070309113856
	m.StepsLeft = b
	return
n:
	G = q << 3
	if G != 0 {
		goto p
	}
q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = R
	goto o
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, p, Q, G)
	goto q
}
func Fn4117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, X, Y, j, Z, aa, ab, J, x, q, aA, aB, ac, aC, t, y int32
	var aD, z, c, aE, g, A, K, aF, aG, o, L, aH, u, aI, aJ, ad int32
	var k, aK, aL, r, N, B, aM, aN, ae, af, l, O, aO, v, aP, aQ int32
	var ag, n, aR, aS, s, P, C, aT, aU, ah, aV, e, aW, D, f, E int32
	var Q, F, ai, R, aX, w, aj, ak, aY, h, al, am, an, S, G, p int32
	var aZ, a0, ao, a1, ap, a2, a3, aq, a4, T, a5, a6, a7, a8, U, a9 int32
	var ba, bb, bc, bd, be, bf, ar, bg, bh, bi, bj, bk, V, bl, bm, bn int32
	var bo, bp, as, bq, at, br, bs, bt, bu, bv, bw, bx, au, by, bz, av int32
	var bA, bB, bC, bD, bE, aw, W, bF, ax, bG, bH, bI, ay, bJ, bK, bL int32
	var az, bM, bN, bO, bP, bQ, i, bR, H, I, bS int32
	var bT, bU, bV, bW, bX, bY int64
	_, _, _, _, _, _, _, _, _, _, _ = aX, bd, bh, bp, bs, bv, bx, bC, bG, bL, bP
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X == 0 {
		goto k
	}
	j = X
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(l1) < uint32(Z) {
		goto l
	}
	if uint32(l1) <= uint32(Z) {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ab != 0 {
		j = ab
		goto c
	}
	J = j
	x = j + 4
d:
	m.StepsLeft = b - 1
	q = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l1
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(x))) = q
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(aB)))
	if ac != 0 {
		goto n
	}
	t = q
o:
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = base.B2i32(y == t)
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(aD)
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
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aE != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A == c {
		goto q
	}
	if A == 0 {
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if aN != 0 {
		goto e
	}
	ae = A
r:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(base.B2i32(y == g))
	*(*uint8)(unsafe.Add(a, uint32(ae)+12)) = uint8(af)
	if g != y {
		z = g
		goto p
	}
a:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aU + ah
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aV + ah
b:
	e = l0 + 4
	aW = m.G0
	D = aW - 16
	m.G0 = D
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto f
	}
	E = f + 4
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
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
	aX = base.B2i32(uint32(R) < uint32(l1))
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
	h = Q
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(l1) < uint32(al) {
		goto A
	}
	if uint32(l1) <= uint32(al) {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if an != 0 {
		h = an
		goto g
	}
	S = h
	G = h + 4
h:
	m.StepsLeft = b - 1
	p = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l1
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aZ
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ao != 0 {
		goto D
	}
	ap = p
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn3977(m, a2, ap)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a3 + aq
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a4 + aq
	T = p
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if a6 == 1 {
		goto F
	}
G:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*uint8)(unsafe.Add(a, uint32(D)+15)) = uint8(bf)
	ar = 1
	m.StepsLeft = b - 1
	bg = Fn3887(m, be, D+15, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bh = Fn658(m, bg, a5)
	a = m.M
	b = m.StepsLeft
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if bi != ar {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	bk = Fn3887(m, bj, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	V = 1
	m.StepsLeft = b - 1
	bl = Fn3887(m, bk, 8578998, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bm = Fn3887(m, bl, 8573190, V)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	bo = Fn658(m, bm, bn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bp = Fn3887(m, bo, 8478658, V)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = D + 16
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(as) <= 2 {
		goto H
	}
I:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bt == 1 {
		goto J
	}
K:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	bx = Fn3887(m, bw, 8539854, 1)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	by = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if by <= 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	m.StepsLeft = b - 1
	bC = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, av, l0, l2)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if bE < 2 {
		goto j
	}
	aw = 1
	W = 4
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = 1
	m.StepsLeft = b - 1
	bG = Fn3887(m, bF, 8629913, ax)
	a = m.M
	b = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	ay = *(*int32)(unsafe.Add(a, uint32(bI+W)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	m.StepsLeft = b - 1
	bL = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, ay, l0, l2)
	a = m.M
	b = m.StepsLeft
	az = aw + ax
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if az < bN {
		aw = az
		W = W + 4
		goto L
	}
j:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	bP = Fn3887(m, bO, 8539784, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
m:
	bQ = m.G0
	i = bQ + -64
	m.G0 = i
	bR = int32(*(*uint16)(unsafe.Add(a, _consts[51])))
	*(*uint16)(unsafe.Add(a, uint32(i)+48)) = uint16(bR)
	bT = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bT
	bU = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(i))) = bY
	H = 24
	I = 32
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(H&15)+uint32(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint32(i+I))) = uint8(bS)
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
	Fn10871(m, i)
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
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa != 0 {
		j = aa
		goto c
	}
	J = j
	x = j
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	t = aC
	goto o
O:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != z {
		goto P
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto Q
	}
	v = g
R:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if aP == c {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
T:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ag = l
	n = aQ
U:
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+12)) = uint8(aR)
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(aS)
	s = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = P
	if P != 0 {
		goto V
	}
W:
	C = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = C
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if aT == n {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
Y:
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	goto a
e:
	goto O
q:
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if K == 0 {
		goto Z
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	if aF == 0 {
		ae = K
		goto r
	}
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG == z {
		goto aa
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	if L != 0 {
		goto ab
	}
	u = g
ac:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if aI == c {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
ae:
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ad = o
	k = aJ
af:
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+12)) = uint8(aK)
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(aL)
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		goto ag
	}
ah:
	B = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if aM == k {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = r
aj:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	goto a
aa:
	ad = c
	k = g
	goto af
ab:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = aH
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = k
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	goto aj
P:
	ag = c
	n = g
	goto U
Q:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = aO
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = n
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	goto Y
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
	aY = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if uint32(aY) <= uint32(l1) {
		T = w
		goto i
	}
	goto z
A:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if am != 0 {
		h = am
		goto g
	}
	S = h
	G = h
	goto h
B:
	T = h
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	ap = a1
	goto E
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	a8 = Fn3887(m, a7, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	U = 1
	m.StepsLeft = b - 1
	a9 = Fn3887(m, a8, 8578743, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ba = Fn3887(m, a9, 8573190, U)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	bc = Fn658(m, ba, bb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bd = Fn3887(m, bc, 8478658, U)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	at = 2
	br = *(*int32)(unsafe.Add(a, uint32(as<<(uint(at)%32))+uint32(_consts[58])))
	m.StepsLeft = b - 1
	bs = Fn3887(m, bq, br, at)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	bv = Fn3887(m, bu, 8539364, 1)
	a = m.M
	b = m.StepsLeft
	goto K
}
func Fn4160(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, R, B, j, S, t, i, T, U, C, V, k, D, u, l, n int32
	var W, E, X, F, o, G, Y, H, c, Z, aa, ab, ac, ad, ae, I int32
	var d, v, w, x, J, p, K, L, N, e, y, z, A, O, q, P int32
	var Q, af, ag, ah, g, ai, r, s, aj int32
	var h, ak, al, am, an, ao, ap int64
	f = l1
	R = m.G0
	B = 16
	j = R - B
	m.G0 = j
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(f)
	t = l0 + B
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	C = base.I32_popcnt(i)
	if uint32(C) <= 1 {
		k = (i + 63) & f
		goto c
	}
	if uint32(f) < uint32(i) {
		k = f
		goto c
	}
	V = base.I32_rem_u_s(f, i&255)
	k = V
c:
	D = *(*int32)(unsafe.Add(a, uint32(U+k<<2)))
	if D == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(D)))
	if u == 0 {
		goto a
	}
	if 2 <= uint32(C) {
		goto d
	}
	o = u
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if f != G {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if Y == f {
		goto b
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if H != 0 {
		o = H
		goto e
	}
a:
	m.StepsLeft = b - 1
	c = Fn1061(m, 76)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto h
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+10)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+18)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1065353216
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+65)) = h
	Z = f | 256
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aa == 1 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	I = Fn4164(m, t, j+15)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	if d != 0 {
		goto k
	}
l:
	N = j + 8
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	if e != 0 {
		goto m
	}
b:
	m.StepsLeft = b - 1
	af = Fn4164(m, t, j+15)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	m.G0 = j + 16
	m.StepsLeft = b
	return ag
h:
	ah = m.G0
	g = ah + -64
	m.G0 = g
	ai = int32(*(*uint16)(unsafe.Add(a, _consts[51])))
	*(*uint16)(unsafe.Add(a, uint32(g)+48)) = uint16(ai)
	ak = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ak
	al = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = al
	am = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = am
	an = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(g))) = ap
	r = 76
	s = 32
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r&15)+uint32(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint32(g+s))) = uint8(aj)
	if uint32(r) < 16 {
		goto o
	}
	if 17 < uint32(s) {
		r = int32(uint32(r) >> 4)
		s = s - 1
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn10871(m, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = u
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if f != n {
		goto q
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if X == f {
		goto b
	}
r:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if F != 0 {
		l = F
		goto p
	}
	goto a
q:
	if uint32(i) <= uint32(n) {
		goto s
	}
	E = n
t:
	if E == k {
		goto r
	}
	goto a
s:
	W = base.I32_rem_u_s(n, i)
	E = W
	goto t
f:
	if (i-1)&G == k {
		goto g
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[59]))))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac + ae
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if v != 0 {
		goto u
	}
v:
	w = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if w != 0 {
		goto w
	}
x:
	x = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if x != 0 {
		goto y
	}
z:
	J = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if J != 0 {
		goto A
	}
B:
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	if L != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto l
u:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = v
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = w
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = x
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	p = J
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4165(m, p+12, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		p = K
		goto E
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto D
m:
	y = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if y != 0 {
		goto F
	}
G:
	z = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if z != 0 {
		goto H
	}
I:
	A = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if A != 0 {
		goto J
	}
K:
	O = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if O != 0 {
		goto L
	}
M:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	if Q != 0 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = y
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = z
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = A
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	q = O
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4165(m, q+12, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		q = P
		goto P
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto O
}
func Fn4236(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, f, U, F, p, G, H, j, V, W, k, q, r, s, X, Y int32
	var t, e, Z, u, v, aa, I, i, J, g, h, K, ab, l, ac, ad int32
	var n, w, x, y, ae, af, z, c, A, L, ag, ah, N, O, B, C int32
	var P, ai, aj, D, o, Q, R, ak, al, am, d, E, an int32
	var S int64
	T = m.G0
	f = T - 16
	m.G0 = f
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+67)))
	if U != 0 {
		goto c
	}
	F = 48
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto e
	}
	i = G
f:
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if J < p {
		goto g
	}
	R = i
h:
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+l1<<2-4)))
	m.G0 = f + 16
	m.StepsLeft = b
	return al
c:
	F = 52
	goto d
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	j = *(*int32)(unsafe.Add(a, uint32(H)))
	V = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if uint32(V) <= 11 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	r = (0-q)&7 + q
	s = r + 12
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if base.B2i32(uint32(X) < uint32(s))|base.B2i32(uint32(s) < uint32(q)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	if r != 0 {
		e = r
		goto j
	}
a:
	m.StepsLeft = b - 1
	Y = Fn2611(m, j, 12)
	a = m.M
	b = m.StepsLeft
	t = Y
k:
	if t == 0 {
		goto l
	}
	e = t
j:
	Z = *(*int32)(unsafe.Add(a, uint32(f+8)))
	u = *(*int32)(unsafe.Add(a, uint32(f+12)))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v < u {
		goto m
	}
	I = 0
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	i = e
	goto f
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
	W = Fn2612(m, j, 12)
	a = m.M
	b = m.StepsLeft
	t = W
	goto k
m:
	m.StepsLeft = b - 1
	aa = Fn3989(m, Z, u)
	a = m.M
	b = m.StepsLeft
	I = aa
	goto n
o:
	am = m.G0
	d = am - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8402548
	E = d + 32
	m.StepsLeft = b - 1
	Fn3720(m, E, 8452071, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	an = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	Fn973(m, an, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = E
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = i
	h = i + 8
	K = J
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if uint32(ac) <= 27 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+4))
	x = (0-w)&7 + w
	y = x + 28
	ae = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(uint32(ae) < uint32(y))|base.B2i32(uint32(y) < uint32(w)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = y
	if x != 0 {
		c = x
		goto r
	}
b:
	m.StepsLeft = b - 1
	af = Fn2611(m, l, 28)
	a = m.M
	b = m.StepsLeft
	z = af
s:
	if z == 0 {
		goto o
	}
	c = z
r:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 25409840
	*(*int64)(unsafe.Add(a, uint32(c)+17)) = S
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if A < L {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = 1
	O = L<<(uint(N)%32) | N
	m.StepsLeft = b - 1
	B = Fn11164(m, ah, O, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < C {
		goto u
	}
	D = C
v:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(B+D<<2))) = c
w:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if Q < p {
		g = o
		h = o + 8
		K = Q
		goto p
	}
	R = o
	goto h
q:
	m.StepsLeft = b - 1
	ad = Fn2612(m, l, 28)
	a = m.M
	b = m.StepsLeft
	z = ad
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(ag+A<<2))) = c
	goto w
u:
	P = C << 2
	if P != 0 {
		goto x
	}
y:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	D = aj
	goto v
x:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, B, ai, P)
	goto y
}
func Fn4285(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, g, h, d, b, n, B, C, D, q, r, s, t, E, u, v int32
	var i, c, e, F, G, w, x, o, f, j, H, I, J, K, k, y int32
	var L, z, A, N, p int32
	l = m.G0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = g - 48
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d < b {
		goto e
	}
	y = h
f:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 1
	return y
b:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z - p
	return A
c:
	if i&-8 != 48 {
		k = h
		goto a
	}
	e = h<<3 + i - 48
	if c < b {
		goto g
	}
	y = e
	goto f
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(E+d))))
	v = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u
	i = u
	c = v
	goto c
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	B = base.B2i32(uint32(n) <= uint32(l))
	if uint32(n) <= uint32(l) {
		goto h
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if C != 0 {
		i = g
		c = d
		goto c
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(q)
	r = -1
	if 65535 < uint32(g) {
		goto i
	}
	s = r
j:
	if g == 2097152 {
		goto k
	}
	t = s
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + d
	return h
i:
	s = -2
	goto j
k:
	t = r
	goto l
a:
	return k
d:
	if base.B2i32(o&248 != 48)|base.B2i32(31 < uint32(e)) != 0 {
		k = e
		goto a
	}
	j = e<<3 + o - 48
	if f < b {
		goto m
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 1
	k = j
	goto a
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(G+c))))
	x = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	o = w
	f = x
	goto d
g:
	if uint32(n) <= uint32(l) {
		goto n
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if F != 0 {
		o = i
		f = c
		goto d
	}
	z = c
	A = e
	goto b
m:
	if B != 0 {
		I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		J = int32(*(*uint8)(unsafe.Add(a, uint32(I+f))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = J
		return j
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if H != 0 {
		k = j
		goto a
	}
	z = f
	A = j
	goto b
}
func Fn4291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, K, L, h, k, l, n, N, O, o, c, t, i, p, e, u int32
	var P, Q, R, v, w, x, j, y, z, A, S, B, C, D, f, T int32
	var U, q, E, V, W, X, F, Y, r, G, H, I, Z, aa, ab, ac int32
	var d, s, ad int32
	var J int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if uint32(K) <= 11 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = (0-k)&7 + k
	n = l + 12
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if base.B2i32(uint32(N) < uint32(n))|base.B2i32(uint32(n) < uint32(k)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	if l != 0 {
		c = l
		goto e
	}
a:
	m.StepsLeft = b - 1
	O = Fn2611(m, g, 12)
	a = m.M
	b = m.StepsLeft
	o = O
f:
	if o == 0 {
		goto g
	}
	c = o
e:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	p = base.I32_wrap_i64(int64(uint64(J) >> 32))
	e = p & 1073741823
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if e == i {
		goto h
	}
	m.StepsLeft = b - 1
	P = Fn11164(m, t, e, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = Q
	w = P
	x = R
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	j = e + x
	if v < j {
		goto j
	}
k:
	if e == 0 {
		goto b
	}
	B = base.I32_wrap_i64(J)
	C = 0
	if e != 1 {
		goto l
	}
	G = C
m:
	H = 2
	I = G << (uint(H) % 32)
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(I+B)))
	*(*int32)(unsafe.Add(a, uint32(I+(Z+aa<<(uint(H)%32))))) = ab
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	m.StepsLeft = b
	return c
g:
	ac = m.G0
	d = ac - 1056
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
	ad = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	Fn973(m, ad, 8631474, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = s
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	L = Fn2612(m, g, 12)
	a = m.M
	b = m.StepsLeft
	o = L
	goto f
h:
	u = 0
	v = i
	w = u
	x = u
	goto i
j:
	m.StepsLeft = b - 1
	y = Fn11164(m, t, j, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z <= 0 {
		goto c
	}
	A = z << 2
	if A == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, y, S, A)
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	goto k
l:
	D = C
	f = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = 2
	E = f + B
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(T+U<<(uint(q)%32)+f))) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = 4
	Y = *(*int32)(unsafe.Add(a, uint32(E+F)))
	*(*int32)(unsafe.Add(a, uint32(W+X<<(uint(q)%32)+f+F))) = Y
	r = D + q
	if p&1073741822 != r {
		D = r
		f = f + 8
		goto n
	}
	if p&1 == 0 {
		goto b
	}
	G = r
	goto m
}
func Fn4319(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, A, h, B, p, c, d, f, C, D, q, E, F int32
	var G, r, H, I, J, K, L, N, O, s, t, u, j, v, w, e int32
	var g, P, Q, x, R, S, T, y, U, V, W, X, Y, Z, aa, ab int32
	var z, ac, i, ad int32
	var ae, af int64
	k = 20
	l = l1 + k
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(n+o*k) {
		goto d
	}
	j = o
	v = n
e:
	if j != 0 {
		goto f
	}
	z = 0
	ac = m.G0
	i = ac - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	m.StepsLeft = b - 1
	ad = Fn10873(m, 8584077, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = ad
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = m.G1
	h = l
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	c = h - 20
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == p {
		goto a
	}
	f = d & -1048576
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if C == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d-8)))
	q = D & -4
i:
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if F == 0 {
		goto a
	}
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(G)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+32))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if H == 1 {
		goto j
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, L, d, O)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	ae = *(*int64)(unsafe.Add(a, uint32(c+32)))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c+24)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = af
	s = c + 40
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(t+u*20) {
		h = s
		goto g
	}
	j = u
	v = t
	goto e
h:
	q = f + 32
	goto i
j:
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+68))
	K = *(*int32)(unsafe.Add(a, uint32(A+172)))
	if J != K {
		goto a
	}
	goto k
f:
	w = j - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	e = *(*int32)(unsafe.Add(a, uint32(v+w*20)))
	if e == 0 {
		goto b
	}
	g = e & -1048576
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e-8)))
	x = Q & -4
m:
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)+8))))
	if S == 0 {
		goto b
	}
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(T)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+32))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if U == 1 {
		goto n
	}
c:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, Z, e, ab)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return
l:
	x = g + 32
	goto m
n:
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+68))
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X+172)))
	if W != Y {
		goto b
	}
	goto c
	goto c
}
func Fn4387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, K, L, x, y, N, g, p, z, A, B, C, q, D, d int32
	var O, P, r, s, E, Q, F, R, t, S, G, H, T, h, U, e int32
	var i, n, V, u, W, X, Y, Z, aa, ab, ac, ad, ae, af, v, ag int32
	var j, ah, ai, aj, ak, al, o, am int32
	var k, an, l, I, ao, f, w int64
	J = m.G0
	c = J - 32
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(K) < uint32(L) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = m.G0
	o = al - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	m.StepsLeft = b - 1
	am = Fn10873(m, 8584077, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = am
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = c + 16
	m.StepsLeft = b - 1
	Fn4698(m, x, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn4943(m, l2, x, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = l1 + 52
	y = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	if k&-4294967296 == -541165879296 {
		goto h
	}
	if 18446743528248705024 <= uint64(k) {
		goto i
	}
	l = k
j:
	g = base.I32_wrap_i64(int64(uint64(l)>>52)) & 2047
	if base.B2i32(uint32(g) < 1023)|base.B2i32(1106 < uint32(g)) != 0 {
		d = 0
		goto c
	}
	p = (g - 1023) & 65535
	z = 52
	if 1076 <= uint32(g) {
		goto k
	}
	I = int64(uint64(l) >> (uint(base.I64_extend_i32_u(z-p)) % 64))
l:
	A = base.I32_wrap_i64(I)
	B = 1
	C = B << (uint(p) % 32)
	if uint32(g) < 1055 {
		goto m
	}
	q = A
n:
	if l < 0 {
		goto o
	}
	D = q
p:
	d = D
c:
	O = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(P) <= uint32(O) {
		goto g
	}
	r = c + 16
	m.StepsLeft = b - 1
	Fn4698(m, r, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ao = Fn4943(m, l2, r, 0)
	a = m.M
	b = m.StepsLeft
	s = base.I32_wrap_i64(ao)
	E = 32 - s
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Q == 1 {
		goto q
	}
	F = int32(int64(d<<(uint(E)%32)) | int64(int32(uint32(d)>>(uint(s)%32))))
r:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(F) | -541165879296
	R = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	t = R - 1
	S = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	G = *(*int32)(unsafe.Add(a, uint32(S)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if uint32(H) <= uint32(t) {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	h = T + t<<3
	U = m.G0
	e = U - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(f) < 18446743571198377984 {
		goto b
	}
	i = base.I32_wrap_i64(f)
	n = i & -1048576
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if V != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+32))
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if W == 0 {
		goto b
	}
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(X)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if Y == 1 {
		goto s
	}
t:
	ad = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	af = *(*int32)(unsafe.Add(a, uint32(ae<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, ad, i, af)
	a = m.M
	b = m.StepsLeft
b:
	w = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(h))) = w
	if uint64(w) < 18446743571198377984 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w)&-1048576)))
	if v == 0 {
		goto d
	}
	if 18446743571198377984 <= uint64(f) {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	m.StepsLeft = b - 1
	Fn1422(m, v, v, e+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	m.G0 = c + 32
	m.StepsLeft = b
	return 1
h:
	d = base.I32_wrap_i64(k)
	goto c
i:
	m.StepsLeft = b - 1
	N = Fn1672(m, l1, c+8, c+16)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		d = y
		goto c
	}
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	l = an
	goto j
k:
	I = l << (uint(base.I64_extend_i32_u(p-z)) % 64)
	goto l
m:
	q = int32(int64(A&(C-B)) + int64(C))
	goto n
o:
	D = 0 - q
	goto p
q:
	F = int32(int64(d<<(uint(s)%32)) | int64(int32(uint32(d)>>(uint(E)%32))))
	goto r
s:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab+172)))
	if aa != ac {
		goto b
	}
	goto t
d:
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if ah != 1 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if h == ai {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1413(m, j, e+12)
	a = m.M
	b = m.StepsLeft
	goto a
u:
	ag = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if ag != 0 {
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	goto a
}
func Fn4391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, ai, aj, A, h, ak, al, am, B, C, O, an, q, D, ao int32
	var E, ap, aq, ar, r, as, e, at, i, F, P, Q, R, S, G, T int32
	var s, au, j, H, U, V, W, X, I, Y, t, Z, av, J, aw, aa int32
	var ab, ax, k, ay, f, l, u, az, K, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, L, aK, n, aL, aM, v, aN, aO, aP, aQ, aR, aS, aT int32
	var w, aU int32
	var aV, aW, x, y, ac, aX, o, ad, z, ae, aY, p, af, g, N int64
	var ag, aZ, ah float64
	d = m.G0
	c = d + -64
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(ai) < uint32(aj) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aT = m.G0
	w = aT - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(w))) = J
	m.StepsLeft = b - 1
	aU = Fn10873(m, 8584077, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = aU
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
i:
	A = d + -40
	m.StepsLeft = b - 1
	Fn4698(m, A, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aV = Fn4943(m, l2, A, 0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aV
	h = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d + -24
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(am) <= uint32(al) {
		goto k
	}
	B = d + -16
	C = d + -56
	m.StepsLeft = b - 1
	Fn4698(m, C, l2)
	a = m.M
	b = m.StepsLeft
	O = 0
	m.StepsLeft = b - 1
	aW = Fn4943(m, l2, C, O)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	q = d + -48
	D = d + -32
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if ao == O {
		goto l
	}
	r = 0
	as = m.G0
	e = as - 16
	m.G0 = e
	y = *(*int64)(unsafe.Add(a, uint32(B)))
	ac = y & -4294967296
	if ac == -523986010112 {
		s = r
		goto c
	}
	if ac == -541165879296 {
		s = base.I32_wrap_i64(y)
		goto c
	}
	if 18446743528248705024 <= uint64(y) {
		goto m
	}
	o = y
n:
	i = base.I32_wrap_i64(int64(uint64(o)>>52)) & 2047
	if base.B2i32(uint32(i) < 1023)|base.B2i32(1106 < uint32(i)) != 0 {
		s = 0
		goto c
	}
	F = (i - 1023) & 65535
	P = 52
	if 1076 <= uint32(i) {
		goto o
	}
	ad = int64(uint64(o) >> (uint(base.I64_extend_i32_u(P-F)) % 64))
p:
	Q = base.I32_wrap_i64(ad)
	R = 1
	S = R << (uint(F) % 32)
	if uint32(i) < 1055 {
		goto q
	}
	G = Q
r:
	if o < 0 {
		goto s
	}
	T = G
t:
	s = T
c:
	z = *(*int64)(unsafe.Add(a, uint32(D)))
	ae = z & -4294967296
	if ae == -523986010112 {
		t = r
		goto d
	}
	if ae == -541165879296 {
		goto u
	}
	if 18446743528248705024 <= uint64(z) {
		goto v
	}
	p = z
w:
	j = base.I32_wrap_i64(int64(uint64(p)>>52)) & 2047
	if base.B2i32(uint32(j) < 1023)|base.B2i32(1106 < uint32(j)) != 0 {
		t = r
		goto d
	}
	H = (j - 1023) & 65535
	U = 52
	if 1076 <= uint32(j) {
		goto x
	}
	af = int64(uint64(p) >> (uint(base.I64_extend_i32_u(U-H)) % 64))
y:
	V = base.I32_wrap_i64(af)
	W = 1
	X = W << (uint(H) % 32)
	if uint32(j) < 1055 {
		goto z
	}
	I = V
A:
	if p < 0 {
		goto B
	}
	Y = I
C:
	t = Y
d:
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(s*t) | -541165879296
	Z = 1
D:
	m.G0 = e + 16
	if Z == 0 {
		v = r
		goto e
	}
f:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	J = av - 1
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if uint32(ab) <= uint32(J) {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	k = ax + J<<3
	ay = m.G0
	f = ay - 16
	m.G0 = f
	g = *(*int64)(unsafe.Add(a, uint32(k)))
	if uint64(g) < 18446743571198377984 {
		goto b
	}
	l = base.I32_wrap_i64(g)
	u = l & -1048576
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if az != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+32))
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	if aA == 0 {
		goto b
	}
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(aB)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if aC == 1 {
		goto E
	}
F:
	aH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, aH, l, aJ)
	a = m.M
	b = m.StepsLeft
b:
	N = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(k))) = N
	if uint64(N) < 18446743571198377984 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(N)&-1048576)))
	if L == 0 {
		goto g
	}
	if 18446743571198377984 <= uint64(g) {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	m.StepsLeft = b - 1
	Fn1422(m, L, L, f+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = f + 16
	v = 1
e:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	m.G0 = c - -64
	m.StepsLeft = b
	return v
l:
	E = 0
	m.StepsLeft = b - 1
	ap = Fn5194(m, l1, B, D, q)
	a = m.M
	b = m.StepsLeft
	if ap == E {
		v = E
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aq != 1 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(x) <= 18446743536838639615 {
		goto I
	}
	m.StepsLeft = b - 1
	ar = Fn1672(m, l1, q, d+-8)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		v = E
		goto e
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(c)+56))
	ah = aZ
J:
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_promote_f32(base.F32_demote_f64(ah))
	goto f
I:
	if uint64(x) < 18446743528248705024 {
		goto K
	}
	ag = base.F64_convert_i32_s(base.I32_wrap_i64(x))
L:
	ah = ag
	goto J
K:
	ag = base.F64_reinterpret_i64(x)
	goto L
h:
	Z = 0
	goto D
m:
	m.StepsLeft = b - 1
	at = Fn1672(m, l1, B, e+8)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		goto h
	}
	aX = *(*int64)(unsafe.Add(a, uint32(e)+8))
	o = aX
	goto n
o:
	ad = o << (uint(base.I64_extend_i32_u(F-P)) % 64)
	goto p
q:
	G = int32(int64(Q&(S-R)) + int64(S))
	goto r
s:
	T = 0 - G
	goto t
u:
	t = base.I32_wrap_i64(z)
	goto d
v:
	m.StepsLeft = b - 1
	au = Fn1672(m, l1, D, e+8)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto h
	}
	aY = *(*int64)(unsafe.Add(a, uint32(e)+8))
	p = aY
	goto w
x:
	af = p << (uint(base.I64_extend_i32_u(H-U)) % 64)
	goto y
z:
	I = int32(int64(V&(X-W)) + int64(X))
	goto A
B:
	Y = 0 - I
	goto C
E:
	aD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+68))
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+172)))
	if aE != aG {
		goto b
	}
	goto F
g:
	if uint64(g) < 18446743571198377984 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if n == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if aL != 1 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if k == aM {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1413(m, n, f+12)
	a = m.M
	b = m.StepsLeft
	goto a
G:
	aK = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&-1048576)))
	if aK != 0 {
		goto a
	}
	goto H
M:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = 0
	goto a
}
func Fn4421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, c, aL, aM, l, aN, aO, ac, F, aP, ad, aQ, G, H, ae, aR int32
	var aS, aT, aU, aV, aW, h, n, aX, I, o, aY, J, af, ag, aZ, ah int32
	var ai, a0, a1, a2, f, aj, p, a3, K, q, a4, L, ak, al, a5, am int32
	var an, a6, a7, a8, d, a9, ao, A, N, r, ap, ba, bb, s, bc, bd int32
	var aq, O, be, ar, bf, P, Q, as, bg, bh, bi, bj, bk, bl, i, t int32
	var bm, R, u, bn, S, at, au, bo, av, aw, bp, bq, br, g, ax, v int32
	var bs, T, w, bt, U, ay, az, bu, aA, aB, bv, bw, bx, e, by, aC int32
	var B, C, bz, V, aD, aE, bA, bB, bC, W, bD, X, bE, aF, aG, bF int32
	var x, bG, j, y, D, bH, Y, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, Z, bS, z, bT, bU, aa, bV, bW, bX, bY, aH, aI, aJ, bZ, E int32
	var b0 int32
	var b1, b2, k, ab int64
	aK = m.G0
	c = aK - 48
	m.G0 = c
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(aL) < uint32(aM) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bZ = m.G0
	E = bZ - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(E))) = X
	m.StepsLeft = b - 1
	b0 = Fn10873(m, 8584077, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = b0
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, l, l2)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aN&380 == 12 {
		goto p
	}
	m.StepsLeft = b - 1
	b1 = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	N = base.I32_wrap_i64(b1)
q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	r = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ap
	if N == 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(bb) <= uint32(ba) {
		goto o
	}
	s = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, s, l2)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bc&380 == 12 {
		goto s
	}
	m.StepsLeft = b - 1
	b2 = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	C = base.I32_wrap_i64(b2)
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bz
	V = 0
	if C == V {
		aa = V
		goto k
	}
	aD = c + 28
	aE = c + 16
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bA&8 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	bC = Fn5374(m, l1, aD, aE)
	a = m.M
	b = m.StepsLeft
	W = bC
v:
	if W == 0 {
		aa = V
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(W) | -493921239040
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	X = bD - 1
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	aF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if uint32(aG) <= uint32(X) {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aF)))
	x = bF + X<<3
	bG = m.G0
	j = bG - 16
	m.G0 = j
	k = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(k) < 18446743571198377984 {
		goto b
	}
	y = base.I32_wrap_i64(k)
	D = y & -1048576
	bH = *(*int32)(unsafe.Add(a, uint32(D)))
	if bH != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(D)+32))
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)+8))))
	if bI == 0 {
		goto b
	}
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(bJ)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto b
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if bK == 1 {
		goto w
	}
x:
	bP = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, bP, y, bR)
	a = m.M
	b = m.StepsLeft
b:
	ab = *(*int64)(unsafe.Add(a, uint32(c+32)))
	*(*int64)(unsafe.Add(a, uint32(x))) = ab
	if uint64(ab) < 18446743571198377984 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ab)&-1048576)))
	if Z == 0 {
		goto l
	}
	if 18446743571198377984 <= uint64(k) {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	m.StepsLeft = b - 1
	Fn1422(m, Z, Z, j+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = j + 16
	aa = 1
k:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = bX
	aI = bY
	aJ = aa
A:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	m.G0 = c + 48
	m.StepsLeft = b
	return aJ
p:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	switch aO&383 - 12 {
	case 0:
		goto B
	case 1:
		goto C
	case 2, 3:
		goto D
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if h == 0 {
		goto E
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1313)))
	if a3 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	a8 = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	d = a8
d:
	if d == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	a9 = int32(uint32(h)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(a9))
	ao = h >> 31
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h ^ ao - ao
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	A = d
e:
	N = A
	goto q
D:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aU-aV)))
	h = aW
	goto c
H:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	h = aT
	goto c
C:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if ae != 1 {
		goto K
	}
	if G == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn10874(m, G, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ac = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	aP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(int32(uint32(aP-ad)>>3)) <= uint32(ac) {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F+ad+ac<<3)))
	h = aQ
	goto c
L:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if int32(uint32(aR)>>(uint(G)%32))&1 == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if ae == 2 {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
E:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1313)))
	if aX != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	a2 = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	f = a2
f:
	if f == 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	aj = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(aj))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	A = f
	goto e
M:
	I = n + 1424
	o = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	af = J + 24
	if !(uint32(af) <= uint32(aY)) {
		m.StepsLeft = b - 1
		a1 = Fn3395(m, l1, 1, 42, 16, I)
		a = m.M
		b = m.StepsLeft
		f = a1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = I | ag
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+1440))
	ah = aZ + ag
	*(*int32)(unsafe.Add(a, uint32(n)+1440)) = ah
	ai = J + 8
	if ah != 200 {
		f = ai
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(n)+1432)) = a0
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = I
	f = ai
	goto f
N:
	A = 0
	goto e
F:
	K = p + 1424
	q = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = L + 24
	if !(uint32(ak) <= uint32(a4)) {
		m.StepsLeft = b - 1
		a7 = Fn3395(m, l1, 1, 42, 16, K)
		a = m.M
		b = m.StepsLeft
		d = a7
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	al = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = K | al
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+1440))
	am = a5 + al
	*(*int32)(unsafe.Add(a, uint32(p)+1440)) = am
	an = L + 8
	if am != 200 {
		d = an
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+156))
	*(*int32)(unsafe.Add(a, uint32(p)+1432)) = a6
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = K
	d = an
	goto d
G:
	A = 0
	goto e
r:
	aH = r
	aI = ap
	aJ = 0
	goto A
s:
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	switch bd&383 - 12 {
	case 0:
		goto O
	case 1:
		goto P
	case 2, 3:
		goto Q
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if i == 0 {
		goto R
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1313)))
	if bs != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	bx = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	e = bx
h:
	if e == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	by = int32(uint32(i)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(by))
	aC = i >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i ^ aC - aC
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	B = e
i:
	C = B
	goto t
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bj-bk)))
	i = bl
	goto g
U:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bh = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	i = bi
	goto g
P:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if as != 1 {
		goto X
	}
	if P == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn10874(m, P, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	be = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(int32(uint32(be-ar)>>3)) <= uint32(aq) {
		goto V
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O+ar+aq<<3)))
	i = bf
	goto g
Y:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if int32(uint32(bg)>>(uint(P)%32))&1 == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if as == 2 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
R:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1313)))
	if bm != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	br = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	g = br
j:
	if g == 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	ax = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(ax))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ax
	B = g
	goto i
Z:
	R = t + 1424
	u = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	at = S + 24
	if !(uint32(at) <= uint32(bn)) {
		m.StepsLeft = b - 1
		bq = Fn3395(m, l1, 1, 42, 16, R)
		a = m.M
		b = m.StepsLeft
		g = bq
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	au = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = R | au
	bo = *(*int32)(unsafe.Add(a, uint32(t)+1440))
	av = bo + au
	*(*int32)(unsafe.Add(a, uint32(t)+1440)) = av
	aw = S + 8
	if av != 200 {
		g = aw
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)+156))
	*(*int32)(unsafe.Add(a, uint32(t)+1432)) = bp
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = R
	g = aw
	goto j
aa:
	B = 0
	goto i
S:
	T = v + 1424
	w = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+4))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	ay = U + 24
	if !(uint32(ay) <= uint32(bt)) {
		m.StepsLeft = b - 1
		bw = Fn3395(m, l1, 1, 42, 16, T)
		a = m.M
		b = m.StepsLeft
		e = bw
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	az = 1
	*(*int32)(unsafe.Add(a, uint32(U))) = T | az
	bu = *(*int32)(unsafe.Add(a, uint32(v)+1440))
	aA = bu + az
	*(*int32)(unsafe.Add(a, uint32(v)+1440)) = aA
	aB = U + 8
	if aA != 200 {
		e = aB
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)+156))
	*(*int32)(unsafe.Add(a, uint32(v)+1432)) = bv
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = T
	e = aB
	goto h
T:
	B = 0
	goto i
u:
	m.StepsLeft = b - 1
	bB = Fn5375(m, l1, aD, aE)
	a = m.M
	b = m.StepsLeft
	W = bB
	goto v
w:
	bL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+68))
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN+172)))
	if bM != bO {
		goto b
	}
	goto x
l:
	if uint64(k) < 18446743571198377984 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if bT != 1 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if x == bU {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1413(m, z, j+12)
	a = m.M
	b = m.StepsLeft
	goto a
y:
	bS = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if bS != 0 {
		goto a
	}
	goto z
ab:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	goto a
}
func Fn4422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, c, aL, aM, l, aN, aO, ac, F, aP, ad, aQ, G, H, ae, aR int32
	var aS, aT, aU, aV, aW, h, n, aX, I, o, aY, J, af, ag, aZ, ah int32
	var ai, a0, a1, a2, f, aj, p, a3, K, q, a4, L, ak, al, a5, am int32
	var an, a6, a7, a8, d, a9, ao, A, N, r, ap, ba, bb, s, bc, bd int32
	var aq, O, be, ar, bf, P, Q, as, bg, bh, bi, bj, bk, bl, i, t int32
	var bm, R, u, bn, S, at, au, bo, av, aw, bp, bq, br, g, ax, v int32
	var bs, T, w, bt, U, ay, az, bu, aA, aB, bv, bw, bx, e, by, aC int32
	var B, C, bz, V, aD, aE, bA, bB, bC, W, bD, X, bE, aF, aG, bF int32
	var x, bG, j, y, D, bH, Y, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, Z, bS, z, bT, bU, aa, bV, bW, bX, bY, aH, aI, aJ, bZ, E int32
	var b0 int32
	var b1, b2, k, ab int64
	aK = m.G0
	c = aK - 48
	m.G0 = c
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(aL) < uint32(aM) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bZ = m.G0
	E = bZ - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(E))) = X
	m.StepsLeft = b - 1
	b0 = Fn10873(m, 8584077, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = b0
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, l, l2)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aN&380 == 12 {
		goto p
	}
	m.StepsLeft = b - 1
	b1 = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	N = base.I32_wrap_i64(b1)
q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	r = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ap
	if N == 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(bb) <= uint32(ba) {
		goto o
	}
	s = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, s, l2)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bc&380 == 12 {
		goto s
	}
	m.StepsLeft = b - 1
	b2 = Fn4943(m, l2, c+32, 0)
	a = m.M
	b = m.StepsLeft
	C = base.I32_wrap_i64(b2)
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bz
	V = 0
	if C == V {
		aa = V
		goto k
	}
	aD = c + 28
	aE = c + 16
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bA&8 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	bC = Fn5375(m, l1, aD, aE)
	a = m.M
	b = m.StepsLeft
	W = bC
v:
	if W == 0 {
		aa = V
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(W) | -493921239040
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	X = bD - 1
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	aF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if uint32(aG) <= uint32(X) {
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aF)))
	x = bF + X<<3
	bG = m.G0
	j = bG - 16
	m.G0 = j
	k = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(k) < 18446743571198377984 {
		goto b
	}
	y = base.I32_wrap_i64(k)
	D = y & -1048576
	bH = *(*int32)(unsafe.Add(a, uint32(D)))
	if bH != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(D)+32))
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)+8))))
	if bI == 0 {
		goto b
	}
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(bJ)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto b
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if bK == 1 {
		goto w
	}
x:
	bP = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, bP, y, bR)
	a = m.M
	b = m.StepsLeft
b:
	ab = *(*int64)(unsafe.Add(a, uint32(c+32)))
	*(*int64)(unsafe.Add(a, uint32(x))) = ab
	if uint64(ab) < 18446743571198377984 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ab)&-1048576)))
	if Z == 0 {
		goto l
	}
	if 18446743571198377984 <= uint64(k) {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	m.StepsLeft = b - 1
	Fn1422(m, Z, Z, j+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = j + 16
	aa = 1
k:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = bX
	aI = bY
	aJ = aa
A:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	m.G0 = c + 48
	m.StepsLeft = b
	return aJ
p:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	switch aO&383 - 12 {
	case 0:
		goto B
	case 1:
		goto C
	case 2, 3:
		goto D
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if h == 0 {
		goto E
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1313)))
	if a3 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	a8 = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	d = a8
d:
	if d == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	a9 = int32(uint32(h)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(a9))
	ao = h >> 31
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h ^ ao - ao
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	A = d
e:
	N = A
	goto q
D:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aU-aV)))
	h = aW
	goto c
H:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	h = aT
	goto c
C:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if ae != 1 {
		goto K
	}
	if G == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn10874(m, G, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ac = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	aP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(int32(uint32(aP-ad)>>3)) <= uint32(ac) {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F+ad+ac<<3)))
	h = aQ
	goto c
L:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if int32(uint32(aR)>>(uint(G)%32))&1 == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if ae == 2 {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
E:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1313)))
	if aX != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	a2 = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	f = a2
f:
	if f == 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	aj = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(aj))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	A = f
	goto e
M:
	I = n + 1424
	o = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	af = J + 24
	if !(uint32(af) <= uint32(aY)) {
		m.StepsLeft = b - 1
		a1 = Fn3395(m, l1, 1, 42, 16, I)
		a = m.M
		b = m.StepsLeft
		f = a1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = I | ag
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+1440))
	ah = aZ + ag
	*(*int32)(unsafe.Add(a, uint32(n)+1440)) = ah
	ai = J + 8
	if ah != 200 {
		f = ai
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(n)+1432)) = a0
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = I
	f = ai
	goto f
N:
	A = 0
	goto e
F:
	K = p + 1424
	q = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = L + 24
	if !(uint32(ak) <= uint32(a4)) {
		m.StepsLeft = b - 1
		a7 = Fn3395(m, l1, 1, 42, 16, K)
		a = m.M
		b = m.StepsLeft
		d = a7
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	al = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = K | al
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+1440))
	am = a5 + al
	*(*int32)(unsafe.Add(a, uint32(p)+1440)) = am
	an = L + 8
	if am != 200 {
		d = an
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+156))
	*(*int32)(unsafe.Add(a, uint32(p)+1432)) = a6
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = K
	d = an
	goto d
G:
	A = 0
	goto e
r:
	aH = r
	aI = ap
	aJ = 0
	goto A
s:
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	switch bd&383 - 12 {
	case 0:
		goto O
	case 1:
		goto P
	case 2, 3:
		goto Q
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8593252
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if i == 0 {
		goto R
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1313)))
	if bs != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	bx = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	e = bx
h:
	if e == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	by = int32(uint32(i)>>28) & 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(by))
	aC = i >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i ^ aC - aC
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	B = e
i:
	C = B
	goto t
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bj-bk)))
	i = bl
	goto g
U:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bh = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	i = bi
	goto g
P:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if as != 1 {
		goto X
	}
	if P == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn10874(m, P, 1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	be = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(int32(uint32(be-ar)>>3)) <= uint32(aq) {
		goto V
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O+ar+aq<<3)))
	i = bf
	goto g
Y:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if int32(uint32(bg)>>(uint(P)%32))&1 == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if as == 2 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
R:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1313)))
	if bm != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	br = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	g = br
j:
	if g == 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	ax = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(ax))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ax
	B = g
	goto i
Z:
	R = t + 1424
	u = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	at = S + 24
	if !(uint32(at) <= uint32(bn)) {
		m.StepsLeft = b - 1
		bq = Fn3395(m, l1, 1, 42, 16, R)
		a = m.M
		b = m.StepsLeft
		g = bq
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	au = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = R | au
	bo = *(*int32)(unsafe.Add(a, uint32(t)+1440))
	av = bo + au
	*(*int32)(unsafe.Add(a, uint32(t)+1440)) = av
	aw = S + 8
	if av != 200 {
		g = aw
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)+156))
	*(*int32)(unsafe.Add(a, uint32(t)+1432)) = bp
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = R
	g = aw
	goto j
aa:
	B = 0
	goto i
S:
	T = v + 1424
	w = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+4))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	ay = U + 24
	if !(uint32(ay) <= uint32(bt)) {
		m.StepsLeft = b - 1
		bw = Fn3395(m, l1, 1, 42, 16, T)
		a = m.M
		b = m.StepsLeft
		e = bw
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	az = 1
	*(*int32)(unsafe.Add(a, uint32(U))) = T | az
	bu = *(*int32)(unsafe.Add(a, uint32(v)+1440))
	aA = bu + az
	*(*int32)(unsafe.Add(a, uint32(v)+1440)) = aA
	aB = U + 8
	if aA != 200 {
		e = aB
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)+156))
	*(*int32)(unsafe.Add(a, uint32(v)+1432)) = bv
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = T
	e = aB
	goto h
T:
	B = 0
	goto i
u:
	m.StepsLeft = b - 1
	bB = Fn5374(m, l1, aD, aE)
	a = m.M
	b = m.StepsLeft
	W = bB
	goto v
w:
	bL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+68))
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN+172)))
	if bM != bO {
		goto b
	}
	goto x
l:
	if uint64(k) < 18446743571198377984 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if bT != 1 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if x == bU {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1413(m, z, j+12)
	a = m.M
	b = m.StepsLeft
	goto a
y:
	bS = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if bS != 0 {
		goto a
	}
	goto z
ab:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	goto a
}
func Fn4465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, c, W, X, e, q, Y, Z, aa, ab, w, x, y, ac, ad, ae int32
	var z, f, af, d, A, ag, ah, ai, aj, ak, B, C, al, D, am, an int32
	var ao, E, F, G, H, g, I, r, ap, aq, ar, as, at, J, au, av int32
	var aw, n, ax, ay, az, s, aA, K, L, aB, j, aC, h, k, o, aD int32
	var t, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, u, aO, l, aP, aQ int32
	var aR, aS, aT, aU, aV, p, aW int32
	var N, O, aX, P, aY, Q, aZ, R, S, a0, T, U, i, v int64
	V = m.G0
	c = V - 48
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(W) < uint32(X) {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aV = m.G0
	p = aV - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	m.StepsLeft = b - 1
	aW = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = aW
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616223
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616223
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, e, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	N = Fn4943(m, l2, e, 0)
	a = m.M
	b = m.StepsLeft
	if N&-4294967296 != -498216206336 {
		goto j
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(N)
	q = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(aa) <= uint32(Z) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4698(m, e, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	O = Fn4943(m, l2, e, 0)
	a = m.M
	b = m.StepsLeft
	if O&-4294967296 != -498216206336 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = 8
	x = c + w
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	y = base.I32_wrap_i64(O)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	z = 16
	f = c + z
	af = m.G0
	d = af - 32
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A+z))))
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = d + w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	B = int32(uint32(ag)>>3) & 1
	C = *(*int32)(unsafe.Add(a, uint32(c+40)))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if C == an {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if B != 0 {
		goto l
	}
	E = 4
m:
	F = 0
	m.StepsLeft = b - 1
	G = Fn5881(m, l1, aj, ao, C, E, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	if G == F {
		goto c
	}
n:
	H = 0
	m.StepsLeft = b - 1
	g = Fn3237(m, l1, B, H, d+16)
	a = m.M
	b = m.StepsLeft
	if g == H {
		goto c
	}
	I = 16
	r = g + I
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aX = int64(*(*uint16)(unsafe.Add(a, uint32(ap+18))))
	P = aX << 16
	aY = int64(*(*uint16)(unsafe.Add(a, uint32(r))))
	Q = -541165879296
	*(*int64)(unsafe.Add(a, uint32(r))) = P | aY | Q
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = int64(*(*uint16)(unsafe.Add(a, uint32(aq+I))))
	*(*int64)(unsafe.Add(a, uint32(r))) = P | aZ | Q
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int64)(unsafe.Add(a, uint32(ar+40)))
	if R&-4294967296 == -523986010112 {
		goto d
	}
	S = R & 4294967295
	if S == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = S | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, g, 3, d+24)
	a = m.M
	b = m.StepsLeft
d:
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	J = 32
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(au+J))))
	*(*int64)(unsafe.Add(a, uint32(g+J))) = a0
	T = int64(*(*uint32)(unsafe.Add(a, uint32(c+28))))
	if T == 0 {
		goto o
	}
	U = T | -498216206336
p:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = U
	m.StepsLeft = b - 1
	Fn1206(m, g, 1, d+8)
	a = m.M
	b = m.StepsLeft
	n = g
q:
	m.G0 = d + 32
	ax = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if n != 0 {
		goto r
	}
s:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	m.G0 = c + 48
	m.StepsLeft = b
	return base.B2i32(n != 0)
c:
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	n = 0
	goto q
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	goto n
l:
	E = 7
	goto m
o:
	U = -532575944704
	goto p
r:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(n) | -498216206336
	az = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	s = az - 1
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	K = *(*int32)(unsafe.Add(a, uint32(aA)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if uint32(L) <= uint32(s) {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	j = aB + s<<3
	aC = m.G0
	h = aC - 16
	m.G0 = h
	i = *(*int64)(unsafe.Add(a, uint32(j)))
	if uint64(i) < 18446743571198377984 {
		goto b
	}
	k = base.I32_wrap_i64(i)
	o = k & -1048576
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if aD != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(o)+32))
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if aE == 0 {
		goto b
	}
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(aF)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if aG == 1 {
		goto t
	}
u:
	aL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, aL, k, aN)
	a = m.M
	b = m.StepsLeft
b:
	v = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(j))) = v
	if uint64(v) < 18446743571198377984 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)&-1048576)))
	if u == 0 {
		goto e
	}
	if 18446743571198377984 <= uint64(i) {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	m.StepsLeft = b - 1
	Fn1422(m, u, u, h+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = h + 16
	goto s
t:
	aH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+68))
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+172)))
	if aI != aK {
		goto b
	}
	goto u
e:
	if uint64(i) < 18446743571198377984 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i)&-1048576)))
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if aP != 1 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if j == aQ {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1413(m, l, h+12)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	aO = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i)&-1048576)))
	if aO != 0 {
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
	goto a
}
func Fn4466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c, V, W, e, j, X, Y, Z, aa, ab, ac, ad, f, w, x int32
	var ae, d, y, af, ag, ah, ai, aj, z, A, ak, B, al, am, an, C int32
	var D, E, F, g, G, r, ao, ap, aq, ar, as, H, at, au, av, o int32
	var aw, s, ax, I, J, ay, k, az, h, l, p, aA, t, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, u, aL, n, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, q, aV int32
	var K, L, N, aW, O, aX, P, aY, Q, R, aZ, S, T, i, v int64
	U = m.G0
	c = U - 48
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(V) < uint32(W) {
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616223
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aU = m.G0
	q = aU - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(q))) = s
	m.StepsLeft = b - 1
	aV = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = aV
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = c + 36
	m.StepsLeft = b - 1
	Fn4698(m, e, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	K = Fn4943(m, l2, e, 0)
	a = m.M
	b = m.StepsLeft
	if K&-4294967296 != -498216206336 {
		goto c
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+32)) = uint32(K)
	j = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(Z) <= uint32(Y) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4698(m, e, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	L = Fn4943(m, l2, e, 0)
	a = m.M
	b = m.StepsLeft
	if L&-4294967296 != -498216206336 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(L)
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(ac) <= uint32(ab) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4698(m, e, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	N = Fn4943(m, l2, e, 0)
	a = m.M
	b = m.StepsLeft
	if N&-4294967296 != -498216206336 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*uint32)(unsafe.Add(a, uint32(c)+44)) = uint32(N)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ad
	f = c + 44
	w = 32
	x = 20
	ae = m.G0
	d = ae - w
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1 + x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	z = int32(uint32(af)>>3) & 1
	A = *(*int32)(unsafe.Add(a, uint32(c+x)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if A == am {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if z != 0 {
		goto k
	}
	C = 4
l:
	D = 0
	m.StepsLeft = b - 1
	E = Fn5881(m, l1, ai, an, A, C, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	if E == D {
		goto e
	}
m:
	F = 0
	m.StepsLeft = b - 1
	g = Fn3237(m, l1, z, F, d+16)
	a = m.M
	b = m.StepsLeft
	if g == F {
		goto e
	}
	G = 16
	r = g + G
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = int64(*(*uint16)(unsafe.Add(a, uint32(ao+18))))
	O = aW << 16
	aX = int64(*(*uint16)(unsafe.Add(a, uint32(r))))
	P = -541165879296
	*(*int64)(unsafe.Add(a, uint32(r))) = O | aX | P
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = int64(*(*uint16)(unsafe.Add(a, uint32(ap+G))))
	*(*int64)(unsafe.Add(a, uint32(r))) = O | aY | P
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int64)(unsafe.Add(a, uint32(aq+40)))
	if Q&-4294967296 == -523986010112 {
		goto f
	}
	R = Q & 4294967295
	if R == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = R | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, g, 3, d+24)
	a = m.M
	b = m.StepsLeft
f:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	H = 32
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(at+H))))
	*(*int64)(unsafe.Add(a, uint32(g+H))) = aZ
	S = int64(*(*uint32)(unsafe.Add(a, uint32(c+w))))
	if S == 0 {
		goto n
	}
	T = S | -498216206336
o:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = T
	m.StepsLeft = b - 1
	Fn1206(m, g, 1, d+8)
	a = m.M
	b = m.StepsLeft
	o = g
p:
	m.G0 = d + 32
	if o != 0 {
		goto q
	}
r:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	m.G0 = c + 48
	m.StepsLeft = b
	return base.B2i32(o != 0)
e:
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	o = 0
	goto p
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	goto m
k:
	C = 7
	goto l
n:
	T = -532575944704
	goto o
q:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(o) | -498216206336
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	s = aw - 1
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if uint32(J) <= uint32(s) {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	k = ay + s<<3
	az = m.G0
	h = az - 16
	m.G0 = h
	i = *(*int64)(unsafe.Add(a, uint32(k)))
	if uint64(i) < 18446743571198377984 {
		goto b
	}
	l = base.I32_wrap_i64(i)
	p = l & -1048576
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if aA != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if aB == 0 {
		goto b
	}
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(aC)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if aD == 1 {
		goto s
	}
t:
	aI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, aI, l, aK)
	a = m.M
	b = m.StepsLeft
b:
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(k))) = v
	if uint64(v) < 18446743571198377984 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)&-1048576)))
	if u == 0 {
		goto g
	}
	if 18446743571198377984 <= uint64(i) {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	m.StepsLeft = b - 1
	Fn1422(m, u, u, h+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = h + 16
	goto r
s:
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+68))
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG+172)))
	if aF != aH {
		goto b
	}
	goto t
g:
	if uint64(i) < 18446743571198377984 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i)&-1048576)))
	if n == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if aM != 1 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if k == aN {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1413(m, n, h+12)
	a = m.M
	b = m.StepsLeft
	goto a
u:
	aL = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i)&-1048576)))
	if aL != 0 {
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = 0
	goto a
}
func Fn4472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, d, P, Q, R, S, q, T, r, U, s, V, W, l, t, X int32
	var Y, E, Z, c, n, e, F, u, f, G, aa, ab, H, v, w, x int32
	var I, ac, ad, ae, af, ag, J, ah, ai, y, aj, K, L, ak, i, al int32
	var g, j, o, am, z, an, ao, ap, aq, ar, as, at, au, av, aw, A int32
	var ax, k, ay, az, aA, p, aB int32
	var B, N, C, h, D int64
	O = m.G0
	d = O - 16
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(P) < uint32(Q) {
		goto h
	}
f:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aA = m.G0
	p = aA - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	m.StepsLeft = b - 1
	aB = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = aB
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8615504
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8589313
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8622456
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8616223
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn4698(m, d, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	B = Fn4943(m, l2, d, 0)
	a = m.M
	b = m.StepsLeft
	if B&-4294967296 != -498216206336 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(S) <= uint32(R) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4698(m, d, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	N = Fn4943(m, l2, d, 0)
	a = m.M
	b = m.StepsLeft
	if N&-4294967296 != -541165879296 {
		goto l
	}
	q = base.I32_wrap_i64(B)
	T = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = T - 16
	U = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if U != 0 {
		goto k
	}
	s = base.I32_wrap_i64(N)
	V = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(V) < uint32(s) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if W != 0 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(d))) = B
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	y = ai - 1
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	K = *(*int32)(unsafe.Add(a, uint32(aj)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if uint32(L) <= uint32(y) {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	i = ak + y<<3
	al = m.G0
	g = al - 16
	m.G0 = g
	h = *(*int64)(unsafe.Add(a, uint32(i)))
	if uint64(h) < 18446743571198377984 {
		goto b
	}
	j = base.I32_wrap_i64(h)
	o = j & -1048576
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if am != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+32))
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+8))))
	if an == 0 {
		goto b
	}
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(ao)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if ap == 1 {
		goto p
	}
q:
	au = *(*int32)(unsafe.Add(a, uint32(z)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, au, j, aw)
	a = m.M
	b = m.StepsLeft
b:
	D = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(i))) = D
	if uint64(D) < 18446743571198377984 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(D)&-1048576)))
	if A == 0 {
		goto g
	}
	if 18446743571198377984 <= uint64(h) {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	m.StepsLeft = b - 1
	Fn1422(m, A, A, g+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = g + 16
	m.G0 = d + 16
	m.StepsLeft = b
	return 1
n:
	l = 0
	t = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(Y) <= uint32(X) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4698(m, d, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	C = Fn4943(m, l2, d, 0)
	a = m.M
	b = m.StepsLeft
	if uint32(s) <= uint32(l) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(E-16)))
	*(*int64)(unsafe.Add(a, uint32(E+t))) = C
	if uint64(C) < 18446743571198377984 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(C)&-1048576)))
	if c == 0 {
		goto c
	}
	n = 1
	e = l + int32(uint32(Z)>>21)
	F = *(*int32)(unsafe.Add(a, uint32(c)+188))
	u = q | n
	if F != u {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(e) < uint32(f) {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+196))
	H = ab + f
	if uint32(H) < uint32(e) {
		goto d
	}
	v = e + n
	w = H
v:
	if uint32(e) < uint32(f) {
		goto w
	}
	x = f
x:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = x
	if uint32(v) < uint32(w) {
		goto y
	}
	I = v
z:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = I - x
c:
	J = l + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(J) < uint32(ah) {
		l = J
		t = t + 8
		goto t
	}
	goto o
d:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if ac != 1 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u&-1048576)))
	if ad != 0 {
		goto e
	}
	if F != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = u
	af = *(*int32)(unsafe.Add(a, uint32(c)+172))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(af) < uint32(ag) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
e:
	goto c
u:
	G = e + n
	if uint32(G) < uint32(f) {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+196))
	v = G
	w = aa + f
	goto v
w:
	x = e
	goto x
y:
	I = w
	goto z
C:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	ae = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto C
	}
	goto B
p:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+68))
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as+172)))
	if ar != at {
		goto b
	}
	goto q
g:
	if uint64(h) < 18446743571198377984 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&-1048576)))
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if ay != 1 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if i == az {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1413(m, k, g+12)
	a = m.M
	b = m.StepsLeft
	goto a
r:
	ax = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h)&-1048576)))
	if ax != 0 {
		goto a
	}
	goto s
D:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
	goto a
}
func Fn4833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bj, n, bk, z, bl, bm, R, S, T, A, U, E, V, B, bn, W int32
	var F, X, G, bo, bp, c, H, Y, bq, br, bs, Z, bt, bu, bv, aa int32
	var bw, bx, I, by, bz, bA, ab, bB, ac, bC, bD, bE, ad, J, ae, af int32
	var ag, x, C, ah, bF, bG, ai, o, aj, d, r, ak, K, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, s, g, h int32
	var aB, bH, aC, aD, L, aE, p, aF, e, t, aG, N, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, u, i, j, aX int32
	var bI, D, aY, q, aZ, f, v, a0, O, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, w, k, l, bh, bJ, y int32
	var bK, P, Q, bi int64
	bj = m.G0
	n = bj - 32
	m.G0 = n
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	R = *(*int32)(unsafe.Add(a, uint32(bm)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if S == 3 {
		goto k
	}
	if R != 25455664 {
		goto i
	}
	T = z + 16
	A = 0
l:
	P = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if P&4294967294 == 0 {
		x = l2
		C = A
		goto h
	}
	if A != 0 {
		goto m
	}
	U = -3
n:
	E = U + l2
	V = base.I32_wrap_i64(P) >> 1
	if uint32(E) < uint32(V) {
		G = E
		bi = P
		goto j
	}
	ae = E
	af = V
	ag = A
o:
	x = ae - af + 3
	C = ag
h:
	switch S - 1 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8587116
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = n + 32
	m.StepsLeft = b
	return y
j:
	if bi&4294967288 == 0 {
		goto r
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = c + 16
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Y == bq {
		goto s
	}
	Z = Y
t:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bu = 28
	*(*uint8)(unsafe.Add(a, uint32(Z+bt))) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aa = bv + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aa
	I = aa
u:
	by = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if by == I {
		goto v
	}
	ab = I
w:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+bB))) = uint8(ac)
	bC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bC + ac
x:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bE + ad
	m.StepsLeft = b - 1
	Fn4706(m, c, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4709(m, H, G)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J + ad
	m.StepsLeft = b - 1
	Fn4706(m, c, J)
	a = m.M
	b = m.StepsLeft
	y = J
	goto g
i:
	B = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	W = *(*int32)(unsafe.Add(a, uint32(bn)))
	if W == B {
		x = l2
		C = B
		goto h
	}
	Q = *(*int64)(unsafe.Add(a, uint32(W+24)))
	if Q&4294967294 == 0 {
		x = l2
		C = B
		goto h
	}
	F = l2 - 3
	X = base.I32_wrap_i64(Q) >> 1
	if uint32(X) <= uint32(F) {
		ae = F
		af = X
		ag = B
		goto o
	}
	G = F
	bi = Q
	goto j
k:
	if R != 25455664 {
		goto i
	}
	bK = *(*int64)(unsafe.Add(a, uint32(z+24)))
	T = z + 16
	A = base.B2i32(bK&4294967294 != 0)
	goto l
m:
	U = -2
	goto n
r:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bp = Fn11175(m, bo, l1, G<<3+40, 87)
	a = m.M
	b = m.StepsLeft
	y = bp
	goto g
y:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	I = bx
	goto u
s:
	m.StepsLeft = b - 1
	br = Fn1773(m, H, 1)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		goto y
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = bs
	goto t
z:
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(bD)
	goto x
v:
	m.StepsLeft = b - 1
	bz = Fn1773(m, H, 1)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		goto z
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = bA
	goto w
q:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C != 0 {
		goto A
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = D
	aY = 255
	q = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(n+16)))
	switch aZ & aY {
	case 0, 3, 4, 5, 6:
		goto B
	default:
		f = D
	case 2:
		goto C
	}
D:
	v = int32(uint32(aZ) >> 8)
	a0 = 0
	O = base.B2i32(f == a0)
	switch x & aY {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		k = a0
		l = q
		goto a
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	case 7:
		goto K
	case 8:
		goto L
	case 9:
		goto M
	case 10:
		goto N
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8604088
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ah
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ah
	ai = 255
	o = 0
	aj = *(*int32)(unsafe.Add(a, uint32(n+8)))
	switch aj & ai {
	case 0, 3, 4, 5, 6:
		goto O
	default:
		d = 1
	case 2:
		goto P
	}
Q:
	r = int32(uint32(aj) >> 8)
	ak = 0
	K = base.B2i32(d == ak)
	switch x & ai {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		g = ak
		h = o
		goto b
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	case 8:
		goto Y
	case 9:
		goto Z
	case 10:
		goto aa
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8604088
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	y = bH
	goto g
P:
	d = 0
	goto Q
O:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8601777
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aB = g + h
	if 256 <= aB {
		goto ac
	}
	m.StepsLeft = b - 1
	bH = Fn4824(m, bG, aB)
	a = m.M
	b = m.StepsLeft
	goto ab
d:
	g = s
	h = bF
	goto b
aa:
	aA = r + K | -8
	if d == 0 {
		g = aA
		h = o
		goto b
	}
	s = aA
	goto d
Z:
	if d != 0 {
		goto ad
	}
	ay = -6
ae:
	az = r&255 + ay
	if d != 0 {
		s = az
		goto d
	}
	g = az
	h = o
	goto b
Y:
	if d != 0 {
		goto af
	}
	aw = -5
ag:
	ax = r&255 + aw
	if d != 0 {
		s = ax
		goto d
	}
	g = ax
	h = o
	goto b
X:
	if d != 0 {
		goto ah
	}
	au = -4
ai:
	av = r&255 + au
	if d != 0 {
		s = av
		goto d
	}
	g = av
	h = o
	goto b
W:
	at = r + K | -4
	if d != 0 {
		s = at
		goto d
	}
	g = at
	h = o
	goto b
V:
	if d != 0 {
		goto aj
	}
	ar = -2
ak:
	as = r&255 + ar
	if d != 0 {
		s = as
		goto d
	}
	g = as
	h = o
	goto b
U:
	if d != 0 {
		goto al
	}
	ap = -1
am:
	aq = r&255 + ap
	if d != 0 {
		s = aq
		goto d
	}
	g = aq
	h = o
	goto b
T:
	ao = r&255 - d
	if d != 0 {
		s = ao
		goto d
	}
	g = ao
	h = o
	goto b
S:
	an = r&255 + K
	if d != 0 {
		s = an
		goto d
	}
	g = an
	h = o
	goto b
R:
	if d != 0 {
		goto an
	}
	al = 2
ao:
	am = r&255 + al
	if d != 0 {
		s = am
		goto d
	}
	g = am
	h = o
	goto b
an:
	al = 1
	goto ao
al:
	ap = -2
	goto am
aj:
	ar = -3
	goto ak
ah:
	au = -5
	goto ai
af:
	aw = -6
	goto ag
ad:
	ay = -7
	goto ae
ac:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8613440
	base.Wasm_trap_unreachable()
	for {
	}
A:
	L = 1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = L
	aE = 255
	p = 0
	aF = *(*int32)(unsafe.Add(a, uint32(n+12)))
	switch aF & aE {
	case 0, 3, 4, 5, 6:
		goto ap
	default:
		e = L
	case 2:
		goto aq
	}
ar:
	t = int32(uint32(aF) >> 8)
	aG = 0
	N = base.B2i32(e == aG)
	switch x & aE {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		i = aG
		j = p
		goto c
	case 3:
		goto au
	case 4:
		goto av
	case 5:
		goto aw
	case 6:
		goto ax
	case 7:
		goto ay
	case 8:
		goto az
	case 9:
		goto aA
	case 10:
		goto aB
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8604088
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	y = bI
	goto g
aq:
	e = 0
	goto ar
ap:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8601777
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aX = i + j
	if 256 <= aX {
		goto aD
	}
	m.StepsLeft = b - 1
	bI = Fn4824(m, aD, aX)
	a = m.M
	b = m.StepsLeft
	goto aC
e:
	i = u
	j = aC
	goto c
aB:
	aW = t + N | -8
	if e == 0 {
		i = aW
		j = p
		goto c
	}
	u = aW
	goto e
aA:
	if e != 0 {
		goto aE
	}
	aU = -6
aF:
	aV = t&255 + aU
	if e != 0 {
		u = aV
		goto e
	}
	i = aV
	j = p
	goto c
az:
	if e != 0 {
		goto aG
	}
	aS = -5
aH:
	aT = t&255 + aS
	if e != 0 {
		u = aT
		goto e
	}
	i = aT
	j = p
	goto c
ay:
	if e != 0 {
		goto aI
	}
	aQ = -4
aJ:
	aR = t&255 + aQ
	if e != 0 {
		u = aR
		goto e
	}
	i = aR
	j = p
	goto c
ax:
	aP = t + N | -4
	if e != 0 {
		u = aP
		goto e
	}
	i = aP
	j = p
	goto c
aw:
	if e != 0 {
		goto aK
	}
	aN = -2
aL:
	aO = t&255 + aN
	if e != 0 {
		u = aO
		goto e
	}
	i = aO
	j = p
	goto c
av:
	if e != 0 {
		goto aM
	}
	aL = -1
aN:
	aM = t&255 + aL
	if e != 0 {
		u = aM
		goto e
	}
	i = aM
	j = p
	goto c
au:
	aK = t&255 - e
	if e != 0 {
		u = aK
		goto e
	}
	i = aK
	j = p
	goto c
at:
	aJ = t&255 + N
	if e != 0 {
		u = aJ
		goto e
	}
	i = aJ
	j = p
	goto c
as:
	if e != 0 {
		goto aO
	}
	aH = 2
aP:
	aI = t&255 + aH
	if e != 0 {
		u = aI
		goto e
	}
	i = aI
	j = p
	goto c
aO:
	aH = 1
	goto aP
aM:
	aL = -2
	goto aN
aK:
	aN = -3
	goto aL
aI:
	aQ = -5
	goto aJ
aG:
	aS = -6
	goto aH
aE:
	aU = -7
	goto aF
aD:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8613440
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	y = bJ
	goto g
C:
	f = 0
	goto D
B:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8601777
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bh = k + l
	if 256 <= bh {
		goto aR
	}
	m.StepsLeft = b - 1
	bJ = Fn4824(m, aD, bh)
	a = m.M
	b = m.StepsLeft
	goto aQ
f:
	k = w
	l = aC - D
	goto a
N:
	bg = v + O | -8
	if f == 0 {
		k = bg
		l = q
		goto a
	}
	w = bg
	goto f
M:
	if f != 0 {
		goto aS
	}
	be = -6
aT:
	bf = v&255 + be
	if f != 0 {
		w = bf
		goto f
	}
	k = bf
	l = q
	goto a
L:
	if f != 0 {
		goto aU
	}
	bc = -5
aV:
	bd = v&255 + bc
	if f != 0 {
		w = bd
		goto f
	}
	k = bd
	l = q
	goto a
K:
	if f != 0 {
		goto aW
	}
	ba = -4
aX:
	bb = v&255 + ba
	if f != 0 {
		w = bb
		goto f
	}
	k = bb
	l = q
	goto a
J:
	a9 = v + O | -4
	if f != 0 {
		w = a9
		goto f
	}
	k = a9
	l = q
	goto a
I:
	if f != 0 {
		goto aY
	}
	a7 = -2
aZ:
	a8 = v&255 + a7
	if f != 0 {
		w = a8
		goto f
	}
	k = a8
	l = q
	goto a
H:
	if f != 0 {
		goto a0
	}
	a5 = -1
a1:
	a6 = v&255 + a5
	if f != 0 {
		w = a6
		goto f
	}
	k = a6
	l = q
	goto a
G:
	a4 = v&255 - f
	if f != 0 {
		w = a4
		goto f
	}
	k = a4
	l = q
	goto a
F:
	a3 = v&255 + O
	if f != 0 {
		w = a3
		goto f
	}
	k = a3
	l = q
	goto a
E:
	if f != 0 {
		goto a2
	}
	a1 = 2
a3:
	a2 = v&255 + a1
	if f != 0 {
		w = a2
		goto f
	}
	k = a2
	l = q
	goto a
a2:
	a1 = 1
	goto a3
a0:
	a5 = -2
	goto a1
aY:
	a7 = -3
	goto aZ
aW:
	ba = -5
	goto aX
aU:
	bc = -6
	goto aV
aS:
	be = -7
	goto aT
aR:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8613440
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, e, af, B, ag, C, ah, D, E, ai, F, aj, q, ak, r, al int32
	var G, H, I, am, s, an, ao, ap, aq, J, ar, as, at, au, c, g int32
	var K, L, av, i, t, N, u, aw, f, v, O, P, ax, w, ay, Q int32
	var az, x, aA, R, S, aB, h, aC, aD, aE, aF, aG, T, aH, aI, aJ int32
	var j, aK, k, aL, d, y, U, aM, aN, aO, V, z, W, aP, aQ, X int32
	var aR, aS, l, aT, aU, A, aV, aW, n, Y, Z, aX, aY, aZ, aa, ab int32
	var ac, o, ad int32
	var p int64
	ae = m.G0
	e = ae - 16
	m.G0 = e
	af = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	B = af + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = B
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	C = base.B2i32(uint32(ag) <= uint32(B))
	if C == 0 {
		goto j
	}
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if D != 0 {
		goto l
	}
m:
	q = 1
e:
	if C == 0 {
		goto n
	}
o:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1304)))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+1304)) = uint8(G)
	H = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, H, G)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(I < 2)|base.B2i32(I == 3) == 0 {
		goto p
	}
q:
	*(*uint8)(unsafe.Add(a, uint32(r)+1304)) = uint8(al)
	j = H
b:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aK - 1
	m.G0 = e + 16
	if j != 0 {
		goto r
	}
	ad = 0
s:
	m.StepsLeft = b
	return ad
f:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25436380
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if an == 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	m.StepsLeft = b - 1
	J = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, s, l0, l1, l2, 2, 1, e+13)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(J)
	if J != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if ar&1 != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 1 < as {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if at == 2 {
		goto u
	}
	au = m.G0
	c = au - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = g & 7
	if K == 0 {
		goto v
	}
	L = 1
	if g&L != 0 {
		p = base.I64_extend_i32_u(int32(uint32(g)>>(uint(L)%32))) | -541165879296
		goto c
	}
	if K != 4 {
		p = -523986010112
		goto c
	}
	p = base.I64_extend_i32_u(g&-8) | -485331304448
c:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	av = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
	m.StepsLeft = b - 1
	i = Fn6046(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	t = 0
	if i == t {
		h = t
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if N&16 == 0 {
		goto w
	}
	f = i
	v = N
x:
	O = f + 8
	P = v & 64
	if v&1024 != 0 {
		goto y
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if P != 0 {
		goto z
	}
	x = az
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x + aA<<1
	R = c + 28
	m.StepsLeft = b - 1
	Fn6418(m, R, l0, c+20)
	a = m.M
	b = m.StepsLeft
	S = R
B:
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	h = aB
g:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	m.G0 = c + 32
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	m.StepsLeft = b - 1
	Fn11038(m, l0, 125, e, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
a:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if aE == 0 {
		goto C
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, T, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	j = aJ
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(ah) < uint32(e) {
		goto f
	}
	goto k
l:
	E = 2
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	F = *(*int32)(unsafe.Add(a, uint32(ai)+568))
	if F == 0 {
		q = E
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)+296))
	if aj != F {
		q = E
		goto e
	}
	goto m
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+92+q<<2)))
	if uint32(ak) < uint32(e) {
		goto f
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto q
t:
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(ao)
	goto a
u:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	p = base.I64_extend_i32_u(g) | -489626271744
	goto c
w:
	m.StepsLeft = b - 1
	u = Fn5955(m, i, l0)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		h = t
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	f = u
	v = aw
	goto x
y:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if P != 0 {
		goto D
	}
	w = ax
E:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w + ay
	Q = c + 28
	m.StepsLeft = b - 1
	Fn6424(m, Q, l0, c+20)
	a = m.M
	b = m.StepsLeft
	S = Q
	goto B
D:
	w = O
	goto E
z:
	x = O
	goto A
C:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if aF != 1 {
		j = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	j = 1
	goto b
r:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	aL = m.G0
	d = aL - 16
	m.G0 = d
	y = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aO)))
	z = *(*int32)(unsafe.Add(a, uint32(V)+96))
	W = V + 92
	if z == W {
		o = y
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if W == aP {
		goto F
	}
G:
	X = k & 7
	if X == 4 {
		o = y
		goto d
	}
	if X == 0 {
		n = k
		goto h
	}
	if k&1 != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aS
	m.StepsLeft = b - 1
	l = Fn5996(m, l0, d+8)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto I
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aT&16 != 0 {
		A = l
		goto i
	}
	m.StepsLeft = b - 1
	aU = Fn5955(m, l, l0)
	a = m.M
	b = m.StepsLeft
	A = aU
i:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	n = A
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	Y = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	if n == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	aX = Fn6705(m, l0, l1, d+8)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = aZ
	ab = aY
	ac = aX
K:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	o = ac
d:
	m.G0 = d + 16
	ad = o
	goto s
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if aQ != U {
		o = y
		goto d
	}
	goto G
H:
	m.StepsLeft = b - 1
	aR = Fn1778(m, l0, int32(uint32(k)>>1), 0)
	a = m.M
	b = m.StepsLeft
	n = aR
	goto h
I:
	A = 0
	goto i
J:
	aa = Z
	ab = Y
	ac = 0
	goto K
}
func Fn5207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b, t, u, l, v, w, x, y, e, n, o, f, z, A, g int32
	var B, C, D, p, q, E, F, r, G, H, d, I, J, K, L, h int32
	var i, j int32
	var k int64
	s = m.G0
	b = s - 32
	m.G0 = b
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	if k&-4294967296 == -498216206336 {
		goto e
	}
	if k&-17179869184 == -532575944704 {
		goto f
	}
	m.StepsLeft = c - 1
	y = Fn6871(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	e = y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	if e == 0 {
		goto h
	}
	f = b + 28
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 48
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	g = b + 12
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	p = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if q == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	E = m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, f, g, l4, l2, b+16)
	a = m.M
	c = m.StepsLeft
	if E != 0 {
		goto c
	}
	d = 0
a:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = L
	i = d
	j = K
d:
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	m.G0 = b + 32
	m.StepsLeft = c
	return i
e:
	e = base.I32_wrap_i64(k)
	goto g
f:
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 48
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	l = b + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	m.StepsLeft = c - 1
	Fn6735(m, l0, l1, 1, b+28)
	a = m.M
	c = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	h = x
	i = 0
	j = l0 + 12
	goto d
h:
	h = o
	i = 0
	j = n
	goto d
c:
	r = 1
	if l5 == 0 {
		d = r
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if G == 0 {
		d = r
		goto a
	}
	m.StepsLeft = c - 1
	H = Fn1070(m, b+16, l0, f, g)
	a = m.M
	c = m.StepsLeft
	d = H
	goto a
b:
	m.StepsLeft = c - 1
	F = Fn7013(m, l0, f, g, l4, l2, b+16)
	a = m.M
	c = m.StepsLeft
	if F != 0 {
		goto c
	}
	d = 0
	goto a
}
func Fn5261(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Q, b, R, S, s, t, T, U, V, u, W, v, X, Y, w, i int32
	var Z, x, f, j, y, k, aa, d, ab, ac, g, ad, ae, af, l, ag int32
	var ah, z, ai, A, n, aj, B, o, C, p, D, E, ak, q, al, am int32
	var r, an, ao, ap, aq, ar, F, as, G, e, at, au, av, aw, H, I int32
	var J, ax, ay, az, aA, aB, aC, K, h, aD, aE, aF, aG, L int32
	var N, O, P, aH, aI int64
	_ = aB
	Q = m.G0
	b = Q - 80
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+16))))
	if S&2 == 0 {
		goto d
	}
	L = 1
e:
	m.G0 = b + 80
	m.StepsLeft = c
	return L
d:
	s = 48
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[60])))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	u = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U | 4
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	v = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0 + u
	X = *(*int32)(unsafe.Add(a, uint32(v)+1984))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = b + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	i = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = Z + 72
	f = v + 372
	j = b + s
	y = 16
	k = b + y
	aa = m.G0
	d = aa - y
	m.G0 = d
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+56)))
	g = *(*int32)(unsafe.Add(a, uint32(ac)+844))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = c - 1
	Fn6985(m, d, g, l0, ad)
	a = m.M
	c = m.StepsLeft
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ae != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1304)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+1304)) = uint8(am)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = c - 1
	Fn5688(m, d, r, an)
	a = m.M
	c = m.StepsLeft
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ao == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)+376))
	aq = *(*int32)(unsafe.Add(a, uint32(r)+372))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = c - 1
	F = Fn3241(m, ap, l0, aq+8, ar, j)
	a = m.M
	c = m.StepsLeft
	if F != 0 {
		goto h
	}
	G = 0
i:
	*(*uint8)(unsafe.Add(a, uint32(q)+1304)) = uint8(al)
	e = G
a:
	m.G0 = d + 16
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	au = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if e == 0 {
		h = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = w | 4
	aH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	aw = 631
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358768
	H = 56
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + H
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	I = b + 32
	J = b + 36
	m.StepsLeft = c - 1
	ax = Fn7000(m, l0, l1, I, b+H, J)
	a = m.M
	c = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(b)+44))
	az = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if ax == 0 {
		h = i
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aA != 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = aC + 16
	aI = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(K))) = aI&4294967293 | -541165879294
	h = 1
b:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	L = h
	goto e
g:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	l = int32(uint32(af) >> 8)
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	z = int32(uint32(ah)>>6) & 31
	if uint32(l) < uint32(z) {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = ai + (l-z)<<3
l:
	N = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(k))) = N
	n = base.I32_wrap_i64(N)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n+17))))
	if aj&24 == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if C != 0 {
		p = C
		D = 0
		goto c
	}
	e = 1
	goto a
k:
	A = g + l<<3 + 16
	goto l
c:
	E = 1
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if D != ak {
		e = E
		goto a
	}
	if p != 0 {
		goto n
	}
	P = -523986010112
o:
	*(*int64)(unsafe.Add(a, uint32(d))) = P
	m.StepsLeft = c - 1
	Fn1121(m, n, 3, d)
	a = m.M
	c = m.StepsLeft
	e = E
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	O = *(*int64)(unsafe.Add(a, uint32(n+40)))
	if O&-4294967296 != -523986010112 {
		goto p
	}
	o = 0
q:
	if B != o {
		p = B
		D = o
		goto c
	}
	e = 1
	goto a
p:
	o = base.I32_wrap_i64(O)
	goto q
n:
	P = base.I64_extend_i32_u(p) | -489626271744
	goto o
h:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(F) | -498216206336
	m.StepsLeft = c - 1
	as = Fn6639(m, l0, x, f, k)
	a = m.M
	c = m.StepsLeft
	G = as
	goto i
j:
	m.StepsLeft = c - 1
	aB = Fn1070(m, J, l0, l1, I)
	a = m.M
	c = m.StepsLeft
	h = i
	goto b
}
func Fn5534(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var I, c, J, K, L, e, N, O, P, Q, o, j, p, R, q, S int32
	var r, f, k, T, s, t, U, V, W, X, Y, Z, aa, ab, g, ac int32
	var u, ad, ae, af, v, l, w, ag, x, ah, y, h, n, ai, aj, z int32
	var A, B, C, i, ak, al, am, an, ao, b int32
	var D, E, F, G, H int64
	I = m.G0
	c = I - 16
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	K = *(*int32)(unsafe.Add(a, uint32(J)+72))
	L = *(*int32)(unsafe.Add(a, uint32(K+56)))
	e = *(*int32)(unsafe.Add(a, uint32(L)+348))
	if e == 0 {
		b = 1
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[60])))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = d - 1
	Fn6986(m, c+8, e, P|4)
	a = m.M
	d = m.StepsLeft
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Q == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o&24 != 0 {
		goto c
	}
	j = int32(uint32(o) >> 8)
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = int32(uint32(R)>>6) & 31
	if uint32(q) <= uint32(j) {
		goto e
	}
	r = e + j<<3 + 16
f:
	f = 0
	D = *(*int64)(unsafe.Add(a, uint32(r)))
	if D&-4294967296 != -498216206336 {
		b = f
		goto a
	}
	k = base.I32_wrap_i64(D)
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	s = *(*int32)(unsafe.Add(a, uint32(T)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t != 25515568)&base.B2i32(t != 25515592) != 0 {
		b = f
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if U&96 != 0 {
		b = f
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if V != 844 {
		b = f
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if X != Y {
		b = f
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+56)))
	g = *(*int32)(unsafe.Add(a, uint32(ab)+804))
	if g == 0 {
		b = 1
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	u = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[16])))
	ad = *(*int32)(unsafe.Add(a, uint32(u)+1052))
	ae = *(*int32)(unsafe.Add(a, uint32(u)+1244))
	m.StepsLeft = d - 1
	Fn6986(m, c+8, g, ae)
	a = m.M
	d = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if af == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v&24 != 0 {
		goto d
	}
	l = int32(uint32(v) >> 8)
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = int32(uint32(ag)>>6) & 31
	if uint32(x) <= uint32(l) {
		goto g
	}
	y = g + l<<3 + 16
h:
	E = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c))) = E
	h = 0
	F = *(*int64)(unsafe.Add(a, uint32(c)))
	if F&-4294967296 != -498216206336 {
		i = h
		goto b
	}
	n = base.I32_wrap_i64(F)
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	z = *(*int32)(unsafe.Add(a, uint32(aj)))
	if base.B2i32(z != 25515568)&base.B2i32(z != 25515592) != 0 {
		i = h
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(n+16)))
	if G&8 == 0 {
		i = h
		goto b
	}
	A = base.I32_wrap_i64(G)
	B = 0
	if base.B2i32(A&16 == B)|base.B2i32(A&96 == B) != 0 {
		i = h
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(n+48)))
	if H&-4294967296 == -489626271744 {
		goto i
	}
	C = 0
j:
	i = base.B2i32(C == ad)
b:
	if i == 0 {
		b = h
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	am = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E))))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	b = base.B2i32(al == ao)
a:
	m.G0 = c + 16
	m.StepsLeft = d
	return b
e:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = S + (j-q)<<3
	goto f
c:
	b = 0
	goto a
g:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = ah + (l-x)<<3
	goto h
d:
	b = 0
	goto a
i:
	C = base.I32_wrap_i64(H)
	goto j
}
func Fn5535(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var I, c, J, K, L, e, N, O, P, Q, o, j, p, R, q, S int32
	var r, f, k, T, s, t, U, V, W, X, Y, Z, aa, ab, g, ac int32
	var u, ad, ae, af, v, l, w, ag, x, ah, y, h, n, ai, aj, z int32
	var A, B, C, i, ak, al, am, an, ao, b int32
	var D, E, F, G, H int64
	I = m.G0
	c = I - 16
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	K = *(*int32)(unsafe.Add(a, uint32(J)+72))
	L = *(*int32)(unsafe.Add(a, uint32(K+56)))
	e = *(*int32)(unsafe.Add(a, uint32(L)+356))
	if e == 0 {
		b = 1
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[60])))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = d - 1
	Fn6986(m, c+8, e, P|4)
	a = m.M
	d = m.StepsLeft
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Q == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o&24 != 0 {
		goto c
	}
	j = int32(uint32(o) >> 8)
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = int32(uint32(R)>>6) & 31
	if uint32(q) <= uint32(j) {
		goto e
	}
	r = e + j<<3 + 16
f:
	f = 0
	D = *(*int64)(unsafe.Add(a, uint32(r)))
	if D&-4294967296 != -498216206336 {
		b = f
		goto a
	}
	k = base.I32_wrap_i64(D)
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	s = *(*int32)(unsafe.Add(a, uint32(T)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t != 25515568)&base.B2i32(t != 25515592) != 0 {
		b = f
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if U&96 != 0 {
		b = f
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if V != 857 {
		b = f
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if X != Y {
		b = f
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+56)))
	g = *(*int32)(unsafe.Add(a, uint32(ab)+808))
	if g == 0 {
		b = 1
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	u = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[16])))
	ad = *(*int32)(unsafe.Add(a, uint32(u)+1652))
	ae = *(*int32)(unsafe.Add(a, uint32(u)+1244))
	m.StepsLeft = d - 1
	Fn6986(m, c+8, g, ae)
	a = m.M
	d = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if af == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v&24 != 0 {
		goto d
	}
	l = int32(uint32(v) >> 8)
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = int32(uint32(ag)>>6) & 31
	if uint32(x) <= uint32(l) {
		goto g
	}
	y = g + l<<3 + 16
h:
	E = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c))) = E
	h = 0
	F = *(*int64)(unsafe.Add(a, uint32(c)))
	if F&-4294967296 != -498216206336 {
		i = h
		goto b
	}
	n = base.I32_wrap_i64(F)
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	z = *(*int32)(unsafe.Add(a, uint32(aj)))
	if base.B2i32(z != 25515568)&base.B2i32(z != 25515592) != 0 {
		i = h
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(n+16)))
	if G&8 == 0 {
		i = h
		goto b
	}
	A = base.I32_wrap_i64(G)
	B = 0
	if base.B2i32(A&16 == B)|base.B2i32(A&96 == B) != 0 {
		i = h
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(n+48)))
	if H&-4294967296 == -489626271744 {
		goto i
	}
	C = 0
j:
	i = base.B2i32(C == ad)
b:
	if i == 0 {
		b = h
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	am = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E))))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	b = base.B2i32(al == ao)
a:
	m.G0 = c + 16
	m.StepsLeft = d
	return b
e:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = S + (j-q)<<3
	goto f
c:
	b = 0
	goto a
g:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = ah + (l-x)<<3
	goto h
d:
	b = 0
	goto a
i:
	C = base.I32_wrap_i64(H)
	goto j
}
func Fn5588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ai uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, h, C, d, f, aj, ak, al, am, an, D, ao, o, p, ap, E int32
	var F, G, H, c, I, i, J, e, g, aq, ar, as, at, au, K, av int32
	var q, r, aw, L, N, O, P, s, j, Q, ax, R, S, k, ay, T int32
	var U, V, W, t, u, v, X, w, az, x, l, aA, y, z, aB, Y int32
	var Z, aC, aD, aa, aE, aF, ab, aG, aH, aI, aJ, A, aK, aL, ac, aM int32
	var aN, ad, ae, aO, aP, af, aQ, aR, ag, aS, aT, aU, aV, B, aW, aX int32
	var ah, aY int32
	_, _, _, _, _ = aA, aK, aM, aW, aY
	n = 0
	if l2 == n {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	I = Fn1044(m, c+5328)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto e
	}
	aB = m.G1
	Y = 40
	*(*int32)(unsafe.Add(a, uint32(aB+Y))) = I
	Z = 8530256
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC+Y)))
	m.StepsLeft = b - 1
	aa = Fn927(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	if aE < 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aF = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	ab = aF
g:
	aG = *(*int32)(unsafe.Add(a, _consts[9]))
	aH = *(*int32)(unsafe.Add(a, _consts[10]))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if aI == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aJ = Fn1018(m, Z)
	a = m.M
	b = m.StepsLeft
	A = 25925896
	m.StepsLeft = b - 1
	aK = Fn985(m, Z, aJ, 1, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, A)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	aL = Fn1018(m, aa)
	a = m.M
	b = m.StepsLeft
	ac = 25925896
	m.StepsLeft = b - 1
	aM = Fn985(m, aa, aL, 1, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = aH
	*(*int32)(unsafe.Add(a, _consts[9])) = aG
	if base.B2i32(ab == 0) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if C == 0 {
		goto k
	}
	d = h
	f = h
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj != 0 {
		goto m
	}
n:
	if d != f {
		goto o
	}
p:
	o = f + 4
q:
	p = d + 4
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if p != ap+E<<2 {
		d = p
		f = o
		goto l
	}
	F = p
	G = o
	H = E
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = H - (F-G)>>2
	m.StepsLeft = b - 1
	Fn5312(m, l0+16, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
k:
	F = h + C<<2
	G = h
	H = n
	goto r
m:
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, 8453006)
	a = m.M
	b = m.StepsLeft
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(D)
	if an == D {
		o = f
		goto q
	}
	goto n
o:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	goto p
s:
	aN = m.G1
	ad = 40
	*(*int32)(unsafe.Add(a, uint32(aN+ad))) = z
	ae = 8530192
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO+ad)))
	m.StepsLeft = b - 1
	af = Fn927(m, aP)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, _consts[8]))
	if aQ < 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aR = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	ag = aR
u:
	aS = *(*int32)(unsafe.Add(a, _consts[9]))
	aT = *(*int32)(unsafe.Add(a, _consts[10]))
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if aU == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aV = Fn1018(m, ae)
	a = m.M
	b = m.StepsLeft
	B = 25925896
	m.StepsLeft = b - 1
	aW = Fn985(m, ae, aV, 1, B)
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
v:
	m.StepsLeft = b - 1
	aX = Fn1018(m, af)
	a = m.M
	b = m.StepsLeft
	ah = 25925896
	m.StepsLeft = b - 1
	aY = Fn985(m, af, aX, 1, ah)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ah)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = aT
	*(*int32)(unsafe.Add(a, _consts[9])) = aS
	if base.B2i32(ag == 0) == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if J == 0 {
		goto y
	}
	e = i
	g = i
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq != 0 {
		goto A
	}
B:
	if e != g {
		goto C
	}
D:
	q = g + 4
E:
	r = e + 4
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if r != aw+L<<2 {
		e = r
		g = q
		goto z
	}
	N = r
	O = q
	P = L
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = P - (N-O)>>2
	m.StepsLeft = b - 1
	Fn5312(m, l0+16, l1)
	a = m.M
	b = m.StepsLeft
	s = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	Q = j & 128
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	R = j & 15
	if R == s {
		u = s
		v = s
		goto a
	}
	S = m.G1
	k = S + 52
	ay = *(*int32)(unsafe.Add(a, uint32(k)+20))
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if ay != T&1073741823 {
		y = 63
		goto b
	}
	if j&3 != 1 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	if U == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = U - 1
	z = 0
G:
	if z != 0 {
		goto s
	}
	m.StepsLeft = b
	return 0
y:
	N = i + J<<2
	O = i
	P = n
	goto F
A:
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, l1, e, 8453006)
	a = m.M
	b = m.StepsLeft
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(K)
	if au == K {
		q = g
		goto E
	}
	goto B
C:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	goto D
b:
	z = y
	goto G
a:
	X = c + 5332
H:
	ai++
	if ai&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	az = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(X))), base.Ui32(w), base.Ui32(u)))
	if w != az {
		goto H
	}
	x = 0
	if base.B2i32(R == x)|base.B2i32(Q == x) == x {
		goto I
	}
J:
	l = 0
	if base.B2i32(ax == l)&base.B2i32(l <= w) != 0 {
		y = l
		goto b
	}
	aA = base.AtomicNotify(m, X, int32(0), int32(1))
	y = l
	goto b
c:
	if Q != 0 {
		goto K
	}
L:
	V = T << 1 & (j << 29) >> 31 & 2147483647
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(W))) = t
	if t == S+124 {
		u = V
		v = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t-4))) = W
	u = V
	v = k
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = c + 5344
	goto L
I:
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = 0
	goto J
f:
	ab = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto j
t:
	ag = 0
	goto u
w:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto x
}
func Fn5611(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, b, u, v, h, i, w, j, x, y, z, k, l, n, A, B int32
	var C, f, o, d, e, D, g, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, p, q, r, T, U, s int32
	t = m.G0
	b = t - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if u == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	h = 24
	i = l1 + h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	j = 36
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b + j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	y = *(*int32)(unsafe.Add(a, uint32(x)+1856))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	m.StepsLeft = c - 1
	k = Fn5545(m, y, l1, b+44, z)
	a = m.M
	c = m.StepsLeft
	l = l1 + j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = b + h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	if k != 0 {
		goto d
	}
	p = n
	q = l
	r = 0
e:
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	s = r
f:
	m.G0 = b + 48
	m.StepsLeft = c
	return s
g:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8587949
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = 1
	goto f
d:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = c - 1
	f = Fn5553(m, l1, b+32, b+20, C, l0)
	a = m.M
	c = m.StepsLeft
	if f != -1 {
		goto h
	}
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = S
	q = R
	r = base.B2i32(f != -1)
	goto e
h:
	if f != 1 {
		goto g
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = o
	d = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if d == o {
		goto a
	}
	e = d & -1048576
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if D != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+32))
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	if E == 0 {
		goto a
	}
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(F)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if G == 1 {
		goto j
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[5])))
	m.StepsLeft = c - 1
	Fn3508(m, L, d, O)
	a = m.M
	c = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	goto i
j:
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+68))
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J+172)))
	if I != K {
		goto a
	}
	goto b
	goto b
}
func Fn5664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var J, c, aB, bA, bB, bC, aC, aD, p, K, aE, d, j, f, h, k int32
	var aF, L, bD, N, aG, q, aH, O, P, r, Q, R, aI, aJ, bE, aK int32
	var aL, aM, aN, S, aO, T, U, aP, aQ, aR, V, aS, W, s, t, u int32
	var v, aT, w, aU, aV, aW, aX, aY, aZ, X, Y, Z, aa, ab, ac, x int32
	var y, a0, a1, a2, ad, ae, af, a3, bF, l, z, a4, a5, bG, bH, bI int32
	var a6, bJ, ag, bK, e, n, g, i, o, a7, ah, bL, ai, a8, A, a9 int32
	var aj, ak, B, al, am, ba, bb, bM, bc, bd, be, bf, an, bg, ao, ap int32
	var bh, bi, bj, aq, bk, ar, C, D, E, F, bl, G, bm, bn, bo, bp int32
	var bq, br, as, at, au, av, aw, ax, H, I, bs, bt, bu, ay, az, aA int32
	var bv, bN, bO, bP, bw, bx, bQ, bR int32
	var by, bz int64
	J = m.G0
	c = J + -64
	m.G0 = c
	if uint32((l0-5)&255) <= 1 {
		goto j
	}
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = 6
	aD = bB
	p = bC
k:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l1
	K = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	aE = 16
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l2 + aE
	d = J + -56
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if j&aE == K {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+36))
	h = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if f == h {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if j&7 == 0 {
		goto l
	}
	aG = j & 1
	q = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+42)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&2 == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if aG != 0 {
		goto n
	}
	ab = f
	ac = k + f<<2
	x = q
	y = aS
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if a0&1073741823 != 0 {
		goto a
	}
	if a0&1073741824 != 0 {
		goto p
	}
	if uint32(ab) < uint32(O) {
		ad = x
		ae = y
		goto d
	}
	a2 = y + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a2
	ad = x
	ae = a2
d:
	af = ab + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = af
	if af != h {
		ab = af
		ac = ac + 4
		x = ad
		y = ae
		goto o
	}
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if a3 != bF {
		goto q
	}
r:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if bP&2 != 0 {
		goto s
	}
	bw = 16777216
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bx != 4 {
		goto u
	}
v:
	m.G0 = c - -64
	m.StepsLeft = b
	return
j:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = 36
	aD = aB
	p = aB
	goto k
l:
	aF = f
	L = k + f<<2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if bD&1073741823 != 0 {
		goto a
	}
	N = aF + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = N
	if N != h {
		aF = N
		L = L + 4
		goto w
	}
	goto a
m:
	if aG != 0 {
		goto x
	}
	aO = f
	T = k + f<<2
	U = q
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	if aP&1073741823 != 0 {
		goto a
	}
	if aP&1073741824 != 0 {
		goto z
	}
	aR = U
A:
	V = aO + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = V
	if V != h {
		aO = V
		T = T + 4
		U = aR
		goto y
	}
	goto a
x:
	P = f
	r = k + f<<2
	Q = q
	R = aH
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if aI&1073741823 != 0 {
		goto a
	}
	if uint32(P) < uint32(O) {
		goto C
	}
	aK = R
	aL = aI
D:
	if aL&1073741824 != 0 {
		goto E
	}
	aN = Q
F:
	S = P + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = S
	if S != h {
		P = S
		r = r + 4
		Q = aN
		R = aK
		goto B
	}
	goto a
C:
	aJ = R + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(aJ)
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = aJ
	aL = bE
	goto D
E:
	aM = Q + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aM
	aN = aM
	goto F
z:
	aQ = U + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aQ
	aR = aQ
	goto A
n:
	W = f
	s = k + f<<2
	t = q
	u = aH
	v = aS
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if aT&1073741823 != 0 {
		goto a
	}
	if uint32(W) < uint32(O) {
		goto H
	}
	if aT&1073741824 == 0 {
		aY = u
		goto e
	}
	aW = u
I:
	aX = t + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aX
	X = aX
	Y = aW
	Z = v
f:
	aa = W + 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aa
	if aa != h {
		W = aa
		s = s + 4
		t = X
		u = Y
		v = Z
		goto G
	}
	goto a
e:
	aZ = v + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aZ
	X = t
	Y = aY
	Z = aZ
	goto f
H:
	w = u + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+42)) = uint16(w)
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if aU&1073741824 != 0 {
		aW = w
		goto I
	}
	aV = 0
	if base.B2i32(j&8 == aV)|base.B2i32(aU&1073741823 == aV) != 0 {
		X = t
		Y = w
		Z = v
		goto f
	}
	aY = w
	goto e
p:
	a1 = x + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a1
	ad = a1
	ae = y
	goto d
q:
	l = a3
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if z&7 == 0 {
		goto c
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(z&1 == a4)|base.B2i32(uint32(a5) <= uint32(l)) == a4 {
		goto K
	}
L:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a6 = *(*int32)(unsafe.Add(a, uint32(bI+l<<2)))
	if a6&1073741824 != 0 {
		goto M
	}
	ag = 0
	if base.B2i32(z&2 == ag)|(base.B2i32(z&8 == ag)|base.B2i32(a6&1073741823 == ag))&base.B2i32(uint32(l) < uint32(a5)) != 0 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bK + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l + 1
	e = J + -56
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if n&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+36))
	i = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if g == i {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if n&7 == 0 {
		goto N
	}
	a8 = n & 1
	A = *(*int32)(unsafe.Add(a, uint32(e)+48))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+42)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n&2 == 0 {
		goto O
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if a8 != 0 {
		goto P
	}
	aw = g
	ax = o + g<<2
	H = A
	I = bk
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bs&1073741823 != 0 {
		goto b
	}
	if bs&1073741824 != 0 {
		goto R
	}
	if uint32(aw) < uint32(aj) {
		ay = H
		az = I
		goto g
	}
	bu = I + 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bu
	ay = H
	az = bu
g:
	aA = aw + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aA
	if aA != i {
		aw = aA
		ax = ax + 4
		H = ay
		I = az
		goto Q
	}
b:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bv != bN {
		l = bv
		goto J
	}
	goto r
K:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	bH = bG + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(bH)
	goto L
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bJ + 1
	goto c
N:
	a7 = g
	ah = o + g<<2
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bL&1073741823 != 0 {
		goto b
	}
	ai = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ai
	if ai != i {
		a7 = ai
		ah = ah + 4
		goto S
	}
	goto b
O:
	if a8 != 0 {
		goto T
	}
	bg = g
	ao = o + g<<2
	ap = A
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bh&1073741823 != 0 {
		goto b
	}
	if bh&1073741824 != 0 {
		goto V
	}
	bj = ap
W:
	aq = bg + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aq
	if aq != i {
		bg = aq
		ao = ao + 4
		ap = bj
		goto U
	}
	goto b
T:
	ak = g
	B = o + g<<2
	al = A
	am = a9
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if ba&1073741823 != 0 {
		goto b
	}
	if uint32(ak) < uint32(aj) {
		goto Y
	}
	bc = am
	bd = ba
Z:
	if bd&1073741824 != 0 {
		goto aa
	}
	bf = al
ab:
	an = ak + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = an
	if an != i {
		ak = an
		B = B + 4
		al = bf
		am = bc
		goto X
	}
	goto b
Y:
	bb = am + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+42)) = uint16(bb)
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	bc = bb
	bd = bM
	goto Z
aa:
	be = al + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = be
	bf = be
	goto ab
V:
	bi = ap + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bi
	bj = bi
	goto W
P:
	ar = g
	C = o + g<<2
	D = A
	E = a9
	F = bk
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if bl&1073741823 != 0 {
		goto b
	}
	if uint32(ar) < uint32(aj) {
		goto ad
	}
	if bl&1073741824 == 0 {
		bq = E
		goto h
	}
	bo = E
ae:
	bp = D + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bp
	as = bp
	at = bo
	au = F
i:
	av = ar + 1
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = av
	if av != i {
		ar = av
		C = C + 4
		D = as
		E = at
		F = au
		goto ac
	}
	goto b
h:
	br = F + 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = br
	as = D
	at = bq
	au = br
	goto i
ad:
	G = E + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+42)) = uint16(G)
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if bm&1073741824 != 0 {
		bo = G
		goto ae
	}
	bn = 0
	if base.B2i32(n&8 == bn)|base.B2i32(bm&1073741823 == bn) != 0 {
		as = D
		at = G
		au = F
		goto i
	}
	bq = G
	goto h
R:
	bt = H + 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bt
	ay = bt
	az = I
	goto g
s:
	bw = bO
	goto t
af:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if bQ != 0 {
		goto af
	}
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(l3))) = bx
	goto v
}
func Fn6327(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var i, X, Y, e, Z, aa, s, ab, ac, ad, ae, c, t, af, ag, u int32
	var ah, ai, aj, ak, al, am, an, ao, ap, g, v, w, x, q, aq, y int32
	var ar, z, j, A, k, l, as, at, B, C, D, f, au, av, E, aw int32
	var ax, ay, az, d, F, aA, aB, G, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, h, H, I, J, r, aL, K, aM, L, n, N, o, p, aN, aO int32
	var O, P, Q int32
	var R, S, T, U, V, W int64
	i = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X-16))))
	if Y&8 != 0 {
		goto f
	}
	if i != 0 {
		goto g
	}
	f = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au-16))))
	if av&8 != 0 {
		d = f
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if U&-4294967296 == -515396075520 {
		d = f
		goto a
	}
	E = base.I32_wrap_i64(U)
	if E == 0 {
		d = f
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(E+40)))
	if base.B2i32(V&8 == 0) == 0 {
		goto h
	}
	if V&16 == 0 {
		d = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aw != 0 {
		d = f
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if ax != 0 {
		d = f
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if ay != 0 {
		d = 1
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	d = base.B2i32(az != 0)
a:
	F = d
i:
	if F != 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA-16))))
	if aB&8 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE != 25489056 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aF == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(G+16)))
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)+8))))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	h = *(*int32)(unsafe.Add(a, uint32(aK)))
	if base.B2i32(uint32(h) < 25493792)|base.B2i32(25494656 <= uint32(h)) != 0 {
		goto j
	}
	H = 25494368
	if uint32(h) < uint32(H) {
		goto k
	}
	I = H
l:
	if uint32(h) < 25494080 {
		goto m
	}
	J = I
n:
	r = base.I32_div_s(h-J, int32(24))
	if base.B2i32(14 < uint32(r))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(r)%32))&1 == 0) != 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[67])))
	K = aL
p:
	aM = base.I32_div_u_s(aH-aI, K)
	L = aM
q:
	if uint32(L) < uint32(l1) {
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if W&-4294967296 != -523986010112 {
		goto r
	}
	n = 0
s:
	N = n + l1<<1 - 2
	if uint32(N) <= uint32(n) {
		goto e
	}
	o = n
	p = N
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aO)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aN)
	O = 2
	P = o + O
	Q = p - O
	if uint32(P) < uint32(Q) {
		o = P
		p = Q
		goto t
	}
e:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if i != 0 {
		goto u
	}
	e = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z-16))))
	if aa&8 != 0 {
		c = e
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if R&-4294967296 == -515396075520 {
		c = e
		goto b
	}
	s = base.I32_wrap_i64(R)
	if s == 0 {
		c = e
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(s+40)))
	if base.B2i32(S&8 == 0) == 0 {
		goto v
	}
	if S&16 == 0 {
		c = e
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ab != 0 {
		c = e
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if ac != 0 {
		c = e
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if ad != 0 {
		c = 1
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	c = base.B2i32(ae != 0)
b:
	t = c
w:
	if t != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af-16))))
	if ag&8 == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != 25489056 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ak == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(u+16)))
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)+8))))
	an = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	if base.B2i32(uint32(g) < 25493792)|base.B2i32(25494656 <= uint32(g)) != 0 {
		goto x
	}
	v = 25494368
	if uint32(g) < uint32(v) {
		goto y
	}
	w = v
z:
	if uint32(g) < 25494080 {
		goto A
	}
	x = w
B:
	q = base.I32_div_s(g-x, int32(24))
	if base.B2i32(14 < uint32(q))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(q)%32))&1 == 0) != 0 {
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[67])))
	y = aq
D:
	ar = base.I32_div_u_s(am-an, y)
	z = ar
E:
	if uint32(z) < uint32(l1) {
		goto d
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if T&-4294967296 != -523986010112 {
		goto F
	}
	j = 0
G:
	A = j + l1<<1 - 2
	if uint32(A) <= uint32(j) {
		goto e
	}
	k = j
	l = A
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(at)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(as)
	B = 2
	C = k + B
	D = l - B
	if uint32(C) < uint32(D) {
		k = C
		l = D
		goto H
	}
	goto e
u:
	z = i
	goto E
v:
	t = 1
	goto w
C:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
x:
	y = 1
	goto D
y:
	w = 25494080
	goto z
A:
	x = 25493792
	goto B
F:
	j = base.I32_wrap_i64(T)
	goto G
g:
	L = i
	goto q
h:
	F = 1
	goto i
o:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
j:
	K = 1
	goto p
k:
	I = 25494080
	goto l
m:
	J = 25493792
	goto n
r:
	n = base.I32_wrap_i64(W)
	goto s
}
func Fn6328(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var i, X, Y, e, Z, aa, s, ab, ac, ad, ae, c, t, af, ag, u int32
	var ah, ai, aj, ak, al, am, an, ao, ap, g, v, w, x, q, aq, y int32
	var ar, z, j, A, k, l, as, at, B, C, D, f, au, av, E, aw int32
	var ax, ay, az, d, F, aA, aB, G, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, h, H, I, J, r, aL, K, aM, L, n, N, o, p, aN, aO int32
	var O, P, Q int32
	var R, S, T, U, V, W int64
	i = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X-16))))
	if Y&8 != 0 {
		goto f
	}
	if i != 0 {
		goto g
	}
	f = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au-16))))
	if av&8 != 0 {
		d = f
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if U&-4294967296 == -515396075520 {
		d = f
		goto a
	}
	E = base.I32_wrap_i64(U)
	if E == 0 {
		d = f
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(E+40)))
	if base.B2i32(V&8 == 0) == 0 {
		goto h
	}
	if V&16 == 0 {
		d = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aw != 0 {
		d = f
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if ax != 0 {
		d = f
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if ay != 0 {
		d = 1
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	d = base.B2i32(az != 0)
a:
	F = d
i:
	if F != 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA-16))))
	if aB&8 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE != 25489056 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aF == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(G+16)))
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)+8))))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	h = *(*int32)(unsafe.Add(a, uint32(aK)))
	if base.B2i32(uint32(h) < 25493792)|base.B2i32(25494656 <= uint32(h)) != 0 {
		goto j
	}
	H = 25494368
	if uint32(h) < uint32(H) {
		goto k
	}
	I = H
l:
	if uint32(h) < 25494080 {
		goto m
	}
	J = I
n:
	r = base.I32_div_s(h-J, int32(24))
	if base.B2i32(14 < uint32(r))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(r)%32))&1 == 0) != 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[67])))
	K = aL
p:
	aM = base.I32_div_u_s(aH-aI, K)
	L = aM
q:
	if uint32(L) < uint32(l1) {
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if W&-4294967296 != -523986010112 {
		goto r
	}
	n = 0
s:
	N = n + l1<<2 - 4
	if uint32(N) <= uint32(n) {
		goto e
	}
	o = n
	p = N
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	O = 4
	P = o + O
	Q = p - O
	if uint32(P) < uint32(Q) {
		o = P
		p = Q
		goto t
	}
e:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if i != 0 {
		goto u
	}
	e = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z-16))))
	if aa&8 != 0 {
		c = e
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if R&-4294967296 == -515396075520 {
		c = e
		goto b
	}
	s = base.I32_wrap_i64(R)
	if s == 0 {
		c = e
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(s+40)))
	if base.B2i32(S&8 == 0) == 0 {
		goto v
	}
	if S&16 == 0 {
		c = e
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ab != 0 {
		c = e
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if ac != 0 {
		c = e
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if ad != 0 {
		c = 1
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	c = base.B2i32(ae != 0)
b:
	t = c
w:
	if t != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af-16))))
	if ag&8 == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != 25489056 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ak == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(u+16)))
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)+8))))
	an = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	if base.B2i32(uint32(g) < 25493792)|base.B2i32(25494656 <= uint32(g)) != 0 {
		goto x
	}
	v = 25494368
	if uint32(g) < uint32(v) {
		goto y
	}
	w = v
z:
	if uint32(g) < 25494080 {
		goto A
	}
	x = w
B:
	q = base.I32_div_s(g-x, int32(24))
	if base.B2i32(14 < uint32(q))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(q)%32))&1 == 0) != 0 {
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[67])))
	y = aq
D:
	ar = base.I32_div_u_s(am-an, y)
	z = ar
E:
	if uint32(z) < uint32(l1) {
		goto d
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if T&-4294967296 != -523986010112 {
		goto F
	}
	j = 0
G:
	A = j + l1<<2 - 4
	if uint32(A) <= uint32(j) {
		goto e
	}
	k = j
	l = A
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	B = 4
	C = k + B
	D = l - B
	if uint32(C) < uint32(D) {
		k = C
		l = D
		goto H
	}
	goto e
u:
	z = i
	goto E
v:
	t = 1
	goto w
C:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
x:
	y = 1
	goto D
y:
	w = 25494080
	goto z
A:
	x = 25493792
	goto B
F:
	j = base.I32_wrap_i64(T)
	goto G
g:
	L = i
	goto q
h:
	F = 1
	goto i
o:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
j:
	K = 1
	goto p
k:
	I = 25494080
	goto l
m:
	J = 25493792
	goto n
r:
	n = base.I32_wrap_i64(W)
	goto s
}
func Fn6329(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var i, X, Y, e, Z, aa, s, ab, ac, ad, ae, c, t, af, ag, u int32
	var ah, ai, aj, ak, al, am, an, ao, ap, g, v, w, x, q, aq, y int32
	var ar, z, j, A, k, l, B, C, D, f, as, at, E, au, av, aw int32
	var ax, d, F, ay, az, G, aA, aB, aC, aD, aE, aF, aG, aH, aI, h int32
	var H, I, J, r, aJ, K, aK, L, n, N, o, p, O, P, Q int32
	var R, S, T, aL, aM, U, V, W, aN, aO int64
	i = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X-16))))
	if Y&8 != 0 {
		goto f
	}
	if i != 0 {
		goto g
	}
	f = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as-16))))
	if at&8 != 0 {
		d = f
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if U&-4294967296 == -515396075520 {
		d = f
		goto a
	}
	E = base.I32_wrap_i64(U)
	if E == 0 {
		d = f
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(E+40)))
	if base.B2i32(V&8 == 0) == 0 {
		goto h
	}
	if V&16 == 0 {
		d = f
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if au != 0 {
		d = f
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if av != 0 {
		d = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aw != 0 {
		d = 1
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	d = base.B2i32(ax != 0)
a:
	F = d
i:
	if F != 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay-16))))
	if az&8 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC != 25489056 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aD == 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(G+16)))
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE)+8))))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	h = *(*int32)(unsafe.Add(a, uint32(aI)))
	if base.B2i32(uint32(h) < 25493792)|base.B2i32(25494656 <= uint32(h)) != 0 {
		goto j
	}
	H = 25494368
	if uint32(h) < uint32(H) {
		goto k
	}
	I = H
l:
	if uint32(h) < 25494080 {
		goto m
	}
	J = I
n:
	r = base.I32_div_s(h-J, int32(24))
	if base.B2i32(14 < uint32(r))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(r)%32))&1 == 0) != 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[67])))
	K = aJ
p:
	aK = base.I32_div_u_s(aF-aG, K)
	L = aK
q:
	if uint32(L) < uint32(l1) {
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if W&-4294967296 != -523986010112 {
		goto r
	}
	n = 0
s:
	N = n + l1<<3 - 8
	if uint32(N) <= uint32(n) {
		goto e
	}
	o = n
	p = N
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int64)(unsafe.Add(a, uint32(o)))
	aO = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = aO
	*(*int64)(unsafe.Add(a, uint32(p))) = aN
	O = 8
	P = o + O
	Q = p - O
	if uint32(P) < uint32(Q) {
		o = P
		p = Q
		goto t
	}
e:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if i != 0 {
		goto u
	}
	e = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z-16))))
	if aa&8 != 0 {
		c = e
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if R&-4294967296 == -515396075520 {
		c = e
		goto b
	}
	s = base.I32_wrap_i64(R)
	if s == 0 {
		c = e
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(s+40)))
	if base.B2i32(S&8 == 0) == 0 {
		goto v
	}
	if S&16 == 0 {
		c = e
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ab != 0 {
		c = e
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if ac != 0 {
		c = e
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if ad != 0 {
		c = 1
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	c = base.B2i32(ae != 0)
b:
	t = c
w:
	if t != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af-16))))
	if ag&8 == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != 25489056 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ak == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(u+16)))
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)+8))))
	an = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	if base.B2i32(uint32(g) < 25493792)|base.B2i32(25494656 <= uint32(g)) != 0 {
		goto x
	}
	v = 25494368
	if uint32(g) < uint32(v) {
		goto y
	}
	w = v
z:
	if uint32(g) < 25494080 {
		goto A
	}
	x = w
B:
	q = base.I32_div_s(g-x, int32(24))
	if base.B2i32(14 < uint32(q))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(q)%32))&1 == 0) != 0 {
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[67])))
	y = aq
D:
	ar = base.I32_div_u_s(am-an, y)
	z = ar
E:
	if uint32(z) < uint32(l1) {
		goto d
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if T&-4294967296 != -523986010112 {
		goto F
	}
	j = 0
G:
	A = j + l1<<3 - 8
	if uint32(A) <= uint32(j) {
		goto e
	}
	k = j
	l = A
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int64)(unsafe.Add(a, uint32(k)))
	aM = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(k))) = aM
	*(*int64)(unsafe.Add(a, uint32(l))) = aL
	B = 8
	C = k + B
	D = l - B
	if uint32(C) < uint32(D) {
		k = C
		l = D
		goto H
	}
	goto e
u:
	z = i
	goto E
v:
	t = 1
	goto w
C:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
x:
	y = 1
	goto D
y:
	w = 25494080
	goto z
A:
	x = 25493792
	goto B
F:
	j = base.I32_wrap_i64(T)
	goto G
g:
	L = i
	goto q
h:
	F = 1
	goto i
o:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
j:
	K = 1
	goto p
k:
	I = 25494080
	goto l
m:
	J = 25493792
	goto n
r:
	n = base.I32_wrap_i64(W)
	goto s
}
func Fn6718(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	d := m.M
	var a, f, O, A, b, P, B, C, q, D, Q, E, j, h, F, r int32
	var s, R, G, t, u, k, v, H, S, I, l, J, K, n, i, L int32
	var w, x, N, o, y, p, z, g, c int32
	a = 0
	f = *(*int32)(unsafe.Add(d, uint32(l0)+4))
	if uint32(f-11) < 4294967286 {
		c = a
		goto a
	}
	O = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(d, uint32(l0)))
	if A&64 != 0 {
		goto e
	}
	b = O
f:
	if A&1024 != 0 {
		goto g
	}
	S = int32(*(*uint16)(unsafe.Add(d, uint32(b))))
	I = S - 48
	if 9 < uint32(I&65535) {
		c = a
		goto a
	}
	l = I & 255
	if l == 0 {
		goto h
	}
	if uint32(f) < 2 {
		g = l
		goto b
	}
	J = b + f<<1
	K = int32(*(*uint16)(unsafe.Add(d, uint32(b)+2)))
	if 9 < uint32((K-48)&65535) {
		goto i
	}
	n = l
	i = b + 4
	L = K
j:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	w = L & 15
	x = w + n*10
	if uint32(J) <= uint32(i) {
		o = x
		y = i
		p = n
		z = w
		goto c
	}
	N = int32(*(*uint16)(unsafe.Add(d, uint32(i))))
	if uint32((N-48)&65535) <= 9 {
		n = x
		i = i + 2
		L = N
		goto j
	}
	o = x
	y = i
	p = n
	z = w
c:
	if y != J {
		c = a
		goto a
	}
	if uint32(p) < 429496729 {
		g = o
		goto b
	}
	if base.B2i32(p == 429496729)&base.B2i32(uint32(z) < 5) == 0 {
		c = a
		goto a
	}
	g = o
b:
	*(*int32)(unsafe.Add(d, uint32(l1))) = g
	c = 1
a:
	m.StepsLeft = e
	return c
e:
	b = l0 + 8
	goto f
h:
	if f != 1 {
		c = a
		goto a
	}
	g = 0
	goto b
k:
	if f == 1 {
		g = 0
		goto b
	}
	c = a
	goto a
g:
	P = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	B = P - 48
	C = B & 255
	if 9 < uint32(C) {
		c = a
		goto a
	}
	if C == 0 {
		goto k
	}
	q = B & 255
	if uint32(f) < 2 {
		g = q
		goto b
	}
	D = b + f
	Q = int32(*(*uint8)(unsafe.Add(d, uint32(b)+1)))
	E = Q - 48
	if 9 < uint32(E&255) {
		goto l
	}
	j = q
	h = b + 2
	F = E
m:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	r = F & 255
	s = r + j*10
	if uint32(D) <= uint32(h) {
		t = s
		u = h
		k = j
		v = r
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(d, uint32(h))))
	G = R - 48
	if uint32(G&255) <= 9 {
		j = s
		h = h + 1
		F = G
		goto m
	}
	t = s
	u = h
	k = j
	v = r
d:
	if u != D {
		c = a
		goto a
	}
	H = 429496729
	if base.B2i32(k == H)&base.B2i32(uint32(v) < 5)|base.B2i32(uint32(k) < uint32(H)) != 0 {
		g = t
		goto b
	}
	c = a
	goto a
l:
	t = q
	u = b + 1
	k = 0
	v = a
	goto d
i:
	o = l
	y = b + 2
	p = 0
	z = a
	goto c
}
func Fn6974(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, s, l, t, u, d, v, e, n, f, w, g, o, x, h int32
	var y, i, p, j, z, k, q, A, B int32
	_ = u
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	l = b + 8
	t = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= t {
		m.StepsLeft = c - 1
		u = Fn6741(m, l0, l)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
		d = l0 + 1104
		v = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
		if d == v {
			*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
			e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = e + 3936
			n = *(*int32)(unsafe.Add(a, uint32(e)+3940))
			*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = n
			*(*int32)(unsafe.Add(a, uint32(n))) = d
			*(*int32)(unsafe.Add(a, uint32(e)+3940)) = d
		} else {
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
		f = l0 + 1128
		w = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
		if f == w {
			*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
			g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = g + 3816
			o = *(*int32)(unsafe.Add(a, uint32(g)+3820))
			*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = o
			*(*int32)(unsafe.Add(a, uint32(o))) = f
			*(*int32)(unsafe.Add(a, uint32(g)+3820)) = f
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	} else {
	}
	m.StepsLeft = c - 1
	x = Fn6975(m, l0, l1, l)
	a = m.M
	c = m.StepsLeft
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
		h = l0 + 1104
		y = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
		if h == y {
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
		z = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
		if j == z {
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
	} else {
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn6991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, s, t, H, I, J, K, L, d, i, u, v, j, w, k int32
	var N, O, P, Q, g, x, y, R, S, z, A, T, B, C, U, h int32
	var e, V, l, W, n, D, o, X, p, E, Y, f, q, Z, aa int32
	var F, r int64
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = G - 16
	F = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint64(F) {
		goto d
	}
	r = 0
e:
	if l3|base.B2i32(r != 0) == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	u = 3
	v = 16
	j = l2<<(uint(u)%32) + v
	w = l3 << (uint(u) % 32)
	k = w + v
	N = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if N == 0 {
		goto g
	}
	if c&1048575 != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Q = Fn3412(m, i+996, c, k, 1)
	a = m.M
	b = m.StepsLeft
	e = Q
a:
	if e == 0 {
		goto j
	}
	f = e
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(f))) = l3
	q = f + 16
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	m.StepsLeft = b
	return
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z&-1048576)+32))
	m.StepsLeft = b - 1
	Fn3416(m, aa+996, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25516624
	m.StepsLeft = b
	return
d:
	r = F & 4294967295
	goto e
f:
	if c&1048575 == 0 {
		goto l
	}
	s = 25516624
	t = c & -1048576
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if H != 2 {
		q = s
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I&-1048576)+32))
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(c)>>17)&4)+192))))
	if int32(uint32(K)>>(uint(int32(uint32(c)>>14))%32))&1 != 0 {
		q = s
		goto c
	}
	m.StepsLeft = b - 1
	Fn3417(m, J+996, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25516624
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	O = Fn3412(m, i+996, c, k, 0)
	a = m.M
	b = m.StepsLeft
	e = O
	goto a
m:
	if uint32(k) < uint32(j) {
		goto n
	}
	g = (w + 23) & -8
	if 1024 < uint32(g) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = x + g
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(R) < uint32(y) {
		goto o
	}
	B = x
	C = y
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	h = B
q:
	if h == 0 {
		goto r
	}
	if j != 0 {
		goto s
	}
t:
	e = h
	goto a
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c&-1048576)+8)))
	if P != 2 {
		goto m
	}
	goto i
n:
	e = c
	goto a
b:
	m.StepsLeft = b - 1
	U = Fn3406(m, i+996, g, 1)
	a = m.M
	b = m.StepsLeft
	h = U
	goto q
o:
	m.StepsLeft = b - 1
	S = Fn3680(m, d)
	a = m.M
	b = m.StepsLeft
	if S != 99 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = z + g
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(T) < uint32(A) {
		goto b
	}
	B = z
	C = A
	goto p
r:
	e = 0
	goto a
s:
	base.MemoryCopy(m, h, c, j)
	goto t
j:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if 2 <= V {
		goto u
	}
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = Y - 16
	goto k
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	l = l1 + 1104
	W = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if l == W {
		goto w
	}
x:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	o = l1 + 1128
	X = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if o == X {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	goto v
w:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	n = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = n + 3936
	D = *(*int32)(unsafe.Add(a, uint32(n)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = D
	*(*int32)(unsafe.Add(a, uint32(D))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+3940)) = l
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = p + 3816
	E = *(*int32)(unsafe.Add(a, uint32(p)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = E
	*(*int32)(unsafe.Add(a, uint32(E))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+3820)) = o
	goto z
}
func Fn7100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var v, b, w, g, p, x, h, c, i, f, q, j, e, k, r, l int32
	var s int32
	var n, t, u, o int64
	v = m.G0
	b = v - 16
	m.G0 = b
	n = 4294967296
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	m.StepsLeft = d - 1
	w = Fn7411(m, l1, l1+l2, b+8)
	a = m.M
	d = m.StepsLeft
	if w == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = base.B2i32(uint32(g) <= uint32(l2))
	if p == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(x) <= uint32(l2) {
		goto c
	}
	if p == 0 {
		goto d
	}
	u = base.I64_extend_i32_u(g) | base.I64_extend_i32_u(l2)<<32
	h = l2
e:
	if uint32(l2) < uint32(h) {
		goto f
	}
	c = h
	i = g
	o = u
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if l1 != 0 {
		goto h
	}
	f = 1
i:
	if i != 0 {
		goto j
	}
	q = 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	j = base.I32_wrap_i64(int64(uint64(o) >> 32))
	if uint32(l2) < uint32(j) {
		goto l
	}
	e = base.I32_wrap_i64(o)
	if uint32(l2) < uint32(e) {
		goto m
	}
	if e != j {
		goto n
	}
	k = 0
o:
	if k != 0 {
		goto p
	}
	r = 1
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j - e
	if uint32(l2) < uint32(c) {
		goto r
	}
	if l2 != c {
		goto s
	}
	l = 0
t:
	if l != 0 {
		goto u
	}
	s = 1
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2 - c
	m.G0 = b + 16
	m.StepsLeft = d
	return l0
w:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8618601
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8618601
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8618923
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8620411
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8620411
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8595337
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = l2
	i = l2
	o = base.I64_extend_i32_u(l2) * 4294967297
	goto g
c:
	t = *(*int64)(unsafe.Add(a, uint32(b)+8))
	u = t
	h = base.I32_wrap_i64(int64(uint64(t) >> 32))
	goto e
h:
	f = l1
	goto i
j:
	q = f
	goto k
n:
	if uint32(l2) <= uint32(e) {
		goto x
	}
	k = e + f
	goto o
p:
	r = k
	goto q
s:
	if uint32(l2) <= uint32(c) {
		goto w
	}
	l = c + f
	goto t
u:
	s = l
	goto v
}
func Fn7117(m *base.Module, l0 int32) int32 {
	var bc uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, bd, aK, d, g, aL, C, n, be, aM, D, bf, ae, E, o, p int32
	var q, bg, bh, af, ag, F, G, bi, ah, H, r, ai, aj, bj, bk, ak int32
	var al, aN, bl, bm, aO, bn, am, h, s, I, bo, bp, bq, aP, J, br int32
	var K, an, t, f, L, bs, bt, ao, ap, bu, bv, N, aq, e, bw, O int32
	var bx, P, ar, c, Q, by, as, at, u, i, v, bz, w, aQ, aR, R int32
	var aS, S, au, aT, aU, av, bA, aV, aW, aX, aY, T, aw, ax, bB, aZ int32
	var a0, a1, a2, bC, U, bD, bE, j, k, a3, a4, a5, a6, bF, bG, bH int32
	var bI, bJ, bK, ay, a7, az, l, a8, V, x, bL, a9, W, bM, aA, X int32
	var y, z, A, bN, bO, aB, aC, Y, Z, bP, aD, aa, B, aE, aF, bQ int32
	var bR, aG, aH, ba, bS, bT, bb, bU, aI, ab, bV, bW, ac, bX, bY, ad int32
	var bZ int32
	_, _, _, _, _, _, _, _, _, _ = be, bl, bn, bq, bu, bv, by, bL, bS, bU
	aJ = 0
	bd = m.G0
	aK = 32
	d = bd - aK
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ
	aL = l0 + aK
	C = d + 8
	n = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[68]))))
	if n != 0 {
		goto h
	}
	aO = 0
i:
	am = aO
j:
	if am == 0 {
		ab = aL
		goto c
	}
	h = g
	s = am
	I = aL
k:
	bc++
	if bc&511 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+24)))
	if uint32((bp-1)&255) < 2 {
		ab = I
		goto c
	}
	bq = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(s)+280)), base.Ui32(int32(1))))
	aP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+276))))
	J = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if J != 0 {
		goto l
	}
m:
	bu = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s)+280)), base.Ui32(int32(1))))
b:
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	l = *(*int32)(unsafe.Add(a, uint32(az)+4))
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a8
	V = d + 8
	x = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[68]))))
	if x != 0 {
		goto n
	}
	bb = 0
o:
	aI = bb
p:
	if aI != 0 {
		h = l
		s = aI
		I = az
		goto k
	}
	ab = az
c:
	bV = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.G0 = d + 32
	m.StepsLeft = b
	return bV
q:
	bY = m.G0
	ad = bY - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ad))) = c
	m.StepsLeft = b - 1
	bZ = Fn10873(m, 8584077, ad)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = bZ
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bW = m.G0
	ac = bW - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(ac))) = t
	m.StepsLeft = b - 1
	bX = Fn10873(m, 8584077, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = bX
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bn = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n)+56)), base.Ui32(int32(1))))
	am = 0
	goto j
s:
	m.StepsLeft = b - 1
	Fn10874(m, r, F)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn10874(m, o, D)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	be = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(n)+56)), base.Ui32(int32(1))))
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+52))))
	D = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if D != 0 {
		goto u
	}
v:
	if C != 0 {
		goto w
	}
	goto e
x:
	if C != 0 {
		goto y
	}
z:
	bl = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n)+56)), base.Ui32(int32(1))))
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	aO = bm
	goto i
u:
	bf = *(*int32)(unsafe.Add(a, uint32(aM)))
	ae = D
	E = aJ
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(uint32(ae-E)>>1) + E
	if uint32(D) <= uint32(o) {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(bf+o<<2)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bg = base.B2i32(uint32(g) < uint32(q))
	if bg == 0 {
		goto B
	}
C:
	if uint32(g) < uint32(q) {
		goto D
	}
	af = ae
E:
	if uint32(g) < uint32(q) {
		goto F
	}
	ag = o + 1
G:
	if af != ag {
		ae = af
		E = ag
		goto A
	}
	goto v
B:
	bh = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(g) < uint32(q+bh) {
		goto x
	}
	goto C
D:
	af = o
	goto E
F:
	ag = E
	goto G
w:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	goto e
y:
	F = *(*int32)(unsafe.Add(a, uint32(p)+76))
	if F != 0 {
		goto H
	}
I:
	aN = 0
J:
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	goto z
H:
	G = g - q
	bi = *(*int32)(unsafe.Add(a, uint32(p)+72))
	ah = F
	H = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(uint32(ah-H)>>1) + H
	if uint32(F) <= uint32(r) {
		goto s
	}
	ai = bi + r*28
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	bj = base.B2i32(uint32(G) < uint32(aj))
	if bj == 0 {
		goto L
	}
M:
	if uint32(G) < uint32(aj) {
		goto N
	}
	ak = ah
O:
	if uint32(G) < uint32(aj) {
		goto P
	}
	al = r + 1
Q:
	if ak != al {
		ah = ak
		H = al
		goto K
	}
	goto I
L:
	bk = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(G) < uint32(bk) {
		aN = ai
		goto J
	}
	goto M
N:
	ak = r
	goto O
P:
	al = H
	goto Q
R:
	bv = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s)+280)), base.Ui32(int32(1))))
	N = *(*int32)(unsafe.Add(a, uint32(f)+132))
	if N == 0 {
		goto b
	}
	aq = f + 84
	e = f + 104
	bw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	O = h - bw
	bx = *(*int32)(unsafe.Add(a, uint32(f)+128))
	P = 0
	ar = N
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = int32(uint32(ar-P)>>1) + P
	if uint32(N) <= uint32(c) {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(bx+c<<2)))
	if Q != O {
		goto T
	}
	u = d + 12
	i = 0
	v = -1
	bz = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if bz == i {
		j = v
		k = i
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aQ = -2
	aR = c * -1640531527
	if uint32(aR) <= 1 {
		goto U
	}
	R = aR & aQ
V:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	S = int32(uint32(R) >> (uint(aS) % 32))
	au = *(*int32)(unsafe.Add(a, uint32(w+S<<2)))
	if au == 0 {
		j = v
		k = i
		goto a
	}
	aT = 32 - aS
	if w != 0 {
		goto W
	}
	aU = 0
X:
	av = w + aU<<2
	if R == au&-2 {
		goto Y
	}
Z:
	aV = -1
	aW = int32(int64(aV<<(uint(aT)%32)) ^ int64(aV))
	aX = aW & (S + 1)
	aY = *(*int32)(unsafe.Add(a, uint32(w+aX<<2)))
	if aY == 0 {
		j = v
		k = i
		goto a
	}
	T = aX
	aw = aY
	ax = 2
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == aw&-2 {
		goto ab
	}
ac:
	aZ = (T + ax) & aW
	a0 = *(*int32)(unsafe.Add(a, uint32(w+aZ<<2)))
	if a0 != 0 {
		T = aZ
		aw = a0
		ax = ax + 1
		goto aa
	}
	j = v
	k = i
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(a3) <= uint32(c) {
		ay = a3
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(a4) <= uint32(c) {
		ay = a4
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(a5) <= uint32(c) {
		ay = a5
		goto d
	}
	a6 = c << 2
	bF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(a6+bF)))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(a6+bH)))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+c))))
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(bK)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if 12 < uint32(a7) {
		goto b
	}
	if int32(1)<<(uint(a7)%32)&4246 != 0 {
		ab = I
		goto c
	}
	goto b
l:
	br = *(*int32)(unsafe.Add(a, uint32(aP)))
	K = 0
	an = J
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(uint32(an-K)>>1) + K
	if uint32(J) <= uint32(t) {
		goto r
	}
	f = *(*int32)(unsafe.Add(a, uint32(br+t<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bs = base.B2i32(uint32(h) < uint32(L))
	if bs == 0 {
		goto ae
	}
af:
	if uint32(h) < uint32(L) {
		goto ag
	}
	ao = an
ah:
	if uint32(h) < uint32(L) {
		goto ai
	}
	ap = t + 1
aj:
	if ao != ap {
		K = ap
		an = ao
		goto ad
	}
	goto m
ae:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(h) < uint32(L+bt) {
		goto R
	}
	goto af
ag:
	ao = t
	goto ah
ai:
	ap = K
	goto aj
T:
	by = base.B2i32(uint32(O) < uint32(Q))
	if uint32(O) < uint32(Q) {
		goto ak
	}
	as = ar
al:
	if uint32(O) < uint32(Q) {
		goto am
	}
	at = c + 1
an:
	if as != at {
		P = at
		ar = as
		goto S
	}
	goto b
ak:
	as = c
	goto al
am:
	at = P
	goto an
d:
	m.StepsLeft = b - 1
	Fn10874(m, c, ay)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8618556
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619786
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8607314
	base.Wasm_trap_unreachable()
	for {
	}
U:
	R = aQ
	goto V
W:
	aU = int32(1) << (uint(aT) % 32)
	goto X
f:
	if uint32(a2) < 2 {
		j = v
		k = i
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+12)))
	if bC == 1 {
		goto aq
	}
	U = *(*int32)(unsafe.Add(a, uint32(av+a1<<3)+4))
	if U == -1 {
		goto ap
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if uint32(bD) <= uint32(U) {
		goto ao
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aq)))
	j = U
	k = bE + U*28
	goto a
Y:
	bA = *(*int32)(unsafe.Add(a, uint32(av+S<<3)))
	if bA == c {
		a1 = S
		a2 = au
		goto f
	}
	goto Z
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(av+T<<3)))
	if bB == c {
		a1 = T
		a2 = aw
		goto f
	}
	goto ac
g:
	bU = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(x)+56)), base.Ui32(int32(1))))
	aI = 0
	goto p
ar:
	m.StepsLeft = b - 1
	Fn10874(m, B, Y)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = b - 1
	Fn10874(m, y, W)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bL = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(x)+56)), base.Ui32(int32(1))))
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+52))))
	W = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if W != 0 {
		goto at
	}
au:
	if V != 0 {
		goto av
	}
	goto g
aw:
	if V != 0 {
		goto ax
	}
ay:
	bS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(x)+56)), base.Ui32(int32(1))))
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	bb = bT
	goto o
at:
	bM = *(*int32)(unsafe.Add(a, uint32(a9)))
	aA = W
	X = a8
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(uint32(aA-X)>>1) + X
	if uint32(W) <= uint32(y) {
		goto as
	}
	z = *(*int32)(unsafe.Add(a, uint32(bM+y<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bN = base.B2i32(uint32(l) < uint32(A))
	if bN == 0 {
		goto aA
	}
aB:
	if uint32(l) < uint32(A) {
		goto aC
	}
	aB = aA
aD:
	if uint32(l) < uint32(A) {
		goto aE
	}
	aC = y + 1
aF:
	if aB != aC {
		aA = aB
		X = aC
		goto az
	}
	goto au
aA:
	bO = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if uint32(l) < uint32(A+bO) {
		goto aw
	}
	goto aB
aC:
	aB = y
	goto aD
aE:
	aC = X
	goto aF
av:
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	goto g
ax:
	Y = *(*int32)(unsafe.Add(a, uint32(z)+76))
	if Y != 0 {
		goto aG
	}
aH:
	ba = 0
aI:
	*(*int32)(unsafe.Add(a, uint32(V))) = ba
	goto ay
aG:
	Z = l - A
	bP = *(*int32)(unsafe.Add(a, uint32(z)+72))
	aD = Y
	aa = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(uint32(aD-aa)>>1) + aa
	if uint32(Y) <= uint32(B) {
		goto ar
	}
	aE = bP + B*28
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	bQ = base.B2i32(uint32(Z) < uint32(aF))
	if bQ == 0 {
		goto aK
	}
aL:
	if uint32(Z) < uint32(aF) {
		goto aM
	}
	aG = aD
aN:
	if uint32(Z) < uint32(aF) {
		goto aO
	}
	aH = B + 1
aP:
	if aG != aH {
		aD = aG
		aa = aH
		goto aJ
	}
	goto aH
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if uint32(Z) < uint32(bR) {
		ba = aE
		goto aI
	}
	goto aL
aM:
	aG = B
	goto aN
aO:
	aH = aa
	goto aP
}
func Fn7203(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, L, N, Z, aa, ab, ac, ad, O, v, w, ae, af, x, P, y int32
	var Q, g, h, aC, z, i, ag, ah, ai, p, aD, aE, e, aF, aG, aH int32
	var aI, aJ, aj, ak, R, al, am, j, aK, A, c, an, B, C, aL, S int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, ao, q, D, E, r, aW int32
	var aX, ap, aY, T, U, V, aq, ar, k, l, aZ, F, n, as, at, au int32
	var s, a0, a1, f, a2, a3, a4, a5, a6, av, aw, ax, ay, o, a7, G int32
	var d, az, H, I, a8, W, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var aA, t, J, K, u, bj, bk, aB, X int32
	Y = 1
	if l1 != Y {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == 4 {
		U = Y
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v == 0 {
		x = O
		P = 0
		y = 1
		goto j
	}
	if 268435455 < uint32(v) {
		goto q
	}
	w = 1
	ae = 3
	af = v << (uint(ae) % 32)
	x = O
	P = w
	y = v<<(uint(w)%32) | base.B2i32(uint32(ae) < uint32(w<<(uint(0-base.I32_clz(af-w))%32)-af))
j:
	m.StepsLeft = b - 1
	Q = Fn1061(m, y<<2)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto r
	}
	if P == 0 {
		T = x
		goto k
	}
	g = Q
	h = x
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = m.G0
	z = aC - 16
	m.G0 = z
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if i != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
a:
	m.G0 = z + 16
	aj = 4
	ak = h + aj
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = R + al<<2
	if uint32(ak) < uint32(am) {
		g = g + aj
		h = ak
		goto s
	}
	if al == 0 {
		goto u
	}
	j = R
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = m.G0
	A = aK - 16
	m.G0 = A
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if c == 0 {
		goto b
	}
	an = 1
	B = c & (c<<(uint(an)%32) ^ -1) & 3
	switch B - an {
	case 0:
		D = c
		E = B
		goto e
	default:
	case 2:
		goto w
	}
	C = c & -1048576
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if aL != 0 {
		D = c
		E = B
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(C)+32))
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)+8))))
	if aM == 0 {
		D = c
		E = B
		goto e
	}
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(aN)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		q = c
		goto l
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if aO == 1 {
		goto x
	}
y:
	aT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, aT, c&-4, aV)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if ao == 0 {
		goto b
	}
	q = ao
l:
	D = q
	E = q & (q<<1 ^ -1) & 3
e:
	switch E - 1 {
	case 0:
		goto b
	default:
	case 2:
		goto z
	}
	r = *(*int32)(unsafe.Add(a, uint32(D&-1048576)))
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if aW != 1 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)+228))
	if j == aX {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1413(m, r+200, A+12)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = A + 16
	ap = j + 4
	if uint32(ap) < uint32(am) {
		j = ap
		goto v
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = aY
k:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
B:
	X = 1
m:
	m.StepsLeft = b
	return X
i:
	m.StepsLeft = b - 1
	V = Fn1061(m, U<<2)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aq == 0 {
		goto n
	}
	ar = 4
	k = ar
	l = V
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = m.G0
	F = aZ - 16
	m.G0 = F
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	if n != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
c:
	m.G0 = F + 16
	av = 4
	aw = k + av
	if uint32(aw) < uint32(aq<<2+ar) {
		k = aw
		l = l + av
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ax == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = ay
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = m.G0
	G = a7 - 16
	m.G0 = G
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if d == 0 {
		goto d
	}
	az = 1
	H = d & (d<<(uint(az)%32) ^ -1) & 3
	switch H - az {
	case 0:
		J = d
		K = H
		goto f
	default:
	case 2:
		goto G
	}
	I = d & -1048576
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a8 != 0 {
		J = d
		K = H
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(I)+32))
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)+8))))
	if a9 == 0 {
		J = d
		K = H
		goto f
	}
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(ba)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		t = d
		goto o
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if bb == 1 {
		goto H
	}
I:
	bg = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh<<2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn3508(m, bg, d&-4, bi)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if aA == 0 {
		goto d
	}
	t = aA
o:
	J = t
	K = t & (t<<1 ^ -1) & 3
f:
	switch K - 1 {
	case 0:
		goto d
	default:
	case 2:
		goto J
	}
	u = *(*int32)(unsafe.Add(a, uint32(J&-1048576)))
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = o
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(u)+273)))
	if bj != 1 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)+228))
	if o == bk {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1413(m, u+200, G+12)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = G + 16
	aB = o + 4
	if uint32(aB) < uint32(ay+ax<<2) {
		o = aB
		goto F
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	goto B
p:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = L + l1
	if base.B2i32(uint32(N) < uint32(L))|base.B2i32(268435455 < uint32(N)) != 0 {
		X = 0
		goto m
	}
	Z = 0
	aa = 2
	ab = (Z - base.I32_clz(N<<(uint(aa)%32)-1)) & 31
	if uint32(ab) < uint32(aa) {
		X = Z
		goto m
	}
	ac = int32(uint32(int32(1)<<(uint(ab)%32)) >> 2)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad != 4 {
		x = ad
		P = L
		y = ac
		goto j
	}
	U = ac
	goto i
q:
	m.StepsLeft = b
	return 0
r:
	m.StepsLeft = b
	return 0
L:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ag = 1
	ah = i & (i<<(uint(ag)%32) ^ -1) & 3
	switch ah - ag {
	case 0:
		goto M
	default:
	case 2:
		goto N
	}
	ai = i & -1048576
	p = *(*int32)(unsafe.Add(a, uint32(ai)))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = h
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if aD != 1 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+228))
	if h == aE {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1413(m, p+200, z+12)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	if ah == 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	if e == 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aF != 1 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+228))
	if aG != 0 {
		goto P
	}
Q:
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
	goto a
N:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(p)+228)) = 0
	goto g
P:
	m.StepsLeft = b - 1
	aH = Fn1535(m, e+200, e+228)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		goto L
	}
	goto Q
u:
	T = R
	goto k
w:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+68))
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR+172)))
	if aQ != aS {
		q = c
		goto l
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(r)+228)) = 0
	goto b
C:
	m.StepsLeft = b
	return 0
R:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	as = 1
	at = n & (n<<(uint(as)%32) ^ -1) & 3
	switch at - as {
	case 0:
		goto S
	default:
	case 2:
		goto T
	}
	au = n & -1048576
	s = *(*int32)(unsafe.Add(a, uint32(au)))
	if s == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = k
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+273)))
	if a0 != 1 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+228))
	if k == a1 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1413(m, s+200, F+12)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if at == 1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(au)))
	if f == 0 {
		goto c
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if a2 != 1 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+228))
	if a3 != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(f)+228)) = l
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+212))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+224))
	if uint32(a5) < uint32(a6) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 27)
	a = m.M
	b = m.StepsLeft
	goto c
T:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(s)+228)) = 0
	goto h
V:
	m.StepsLeft = b - 1
	a4 = Fn1535(m, f+200, f+228)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto R
	}
	goto W
G:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+68))
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be+172)))
	if bd != bf {
		t = d
		goto o
	}
	goto I
J:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(u)+228)) = 0
	goto d
}
func Fn7453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, d, b, i, e, A, B, C, q, D, E, F, f, G, H, I int32
	var J, K, g, L, h, r, s, N, O, P, Q, t, R, j, k, S int32
	var u, v, w, x, l, T, U, n, V, W, y, X, Y, o, Z, aa int32
	var ab int32
	var z int64
	_, _, _ = E, H, Z
	p = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	i = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(base.B2i32(z == -506806140923))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	if e != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = d + -16
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	r = d + -8
	if z != -506806140923 {
		j = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(i+l1<<3)))
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s == N {
		j = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -44
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	m.StepsLeft = c - 1
	O = Fn6852(m, l0, d+-36, 50, r)
	a = m.M
	c = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	t = 0
	if O == t {
		y = t
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	j = R
a:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	S = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	m.StepsLeft = c - 1
	u = Fn6851(m, l0, 25524944, r, d+-44)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	if u == k {
		n = p
		goto b
	}
	v = d + -20
	if l1 != 0 {
		goto f
	}
	w = 8637704
g:
	if uint32(l1) <= 1 {
		goto h
	}
	x = l2 + 24
i:
	l = 0
	m.StepsLeft = c - 1
	T = Fn7457(m, l0, v, w, x, l, l, 25524812)
	a = m.M
	c = m.StepsLeft
	if T == l {
		n = p
		goto b
	}
	m.StepsLeft = c - 1
	U = Fn7447(m, l0, 50, d+-56, v)
	a = m.M
	c = m.StepsLeft
	n = U
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	y = n
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o != 0 {
		goto j
	}
k:
	m.G0 = b - -64
	m.StepsLeft = c
	return y
c:
	A = 8430288
	B = 8453647
	C = d + -4
	q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(D) <= uint32(q) {
		goto l
	}
m:
	E = 4
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+4))))
	f = F + q*40
	G = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(A))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+4)), uint32(B))
	H = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(C))
	I = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+32)), uint32(I))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+24)), uint32(G))
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	K = J + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+8)), uint32(K))
	goto d
l:
	m.StepsLeft = c - 1
	Fn5250(m, e)
	a = m.M
	c = m.StepsLeft
	goto m
f:
	w = i
	goto g
h:
	x = 8637704
	goto i
j:
	Z = 8
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	ab = aa - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+8)), uint32(ab))
	goto k
}
func Fn7476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, b, r, s, t, d, h, u, i, v, g, w, x, y, z, e int32
	var A, B, C, j, D, E, f, k, F, G, l, H, I, n int32
	var o, p, J int64
	q = m.G0
	b = q - 128
	m.G0 = b
	m.StepsLeft = c - 1
	r = Fn10925(m, l0, l1, 3, 25524808, 25524800)
	a = m.M
	c = m.StepsLeft
	if r != 0 {
		goto b
	}
	n = 0
c:
	m.G0 = b + 128
	m.StepsLeft = c
	return n
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int64)(unsafe.Add(a, uint32(s+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + 24
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	d = 0
	if o&-4294967296 != -523986010112 {
		goto d
	}
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 28
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 | 1
	i = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25524884
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int64)(unsafe.Add(a, uint32(v+24)))
	if p&-4294967296 != -523986010112 {
		goto f
	}
	g = 0
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+316))
	if g != y {
		goto h
	}
i:
	m.StepsLeft = c - 1
	e = Fn7574(m, l0, b+124, b+36)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		goto j
	}
	k = d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25524904
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i != l {
		goto l
	}
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	n = k
	goto c
d:
	h = base.I32_wrap_i64(o)
	goto e
f:
	g = base.I32_wrap_i64(p)
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	z = 30062
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	m.StepsLeft = c - 1
	A = Fn1018(m, e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	m.StepsLeft = c - 1
	Fn2209(m, b+16, b, l2)
	a = m.M
	c = m.StepsLeft
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	switch B {
	case 0:
		goto n
	default:
	case 2:
		goto o
	case 4:
		goto p
	case 6:
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c - 1
	Fn1062(m, e)
	a = m.M
	c = m.StepsLeft
	k = f
	goto k
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = E
	goto a
q:
	if l0 != 0 {
		goto r
	}
s:
	f = d
	goto a
p:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	c = m.StepsLeft
	f = d
	goto a
o:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	f = d
	goto a
r:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = C + j
	m.StepsLeft = c - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	c = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = D - j
	goto s
l:
	m.StepsLeft = c - 1
	Fn1062(m, l)
	a = m.M
	c = m.StepsLeft
	goto m
}
func Fn7591(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, T, c, U, e, V, j, t, W, u, X, v, w, d, Y, Z int32
	var x, aa, ab, ac, y, z, A, ad, ae, af, B, ag, k, l, h, n int32
	var ah, f, o, C, p, D, E, F, i, ai, g, G, H, q, I, J int32
	var K, L, N, aj, O, P, ak, Q, al, r, R, am, an, s int32
	S = 0
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+17)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+25)) = uint16(S)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(U)
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(e)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if V != 0 {
		goto e
	}
	if e != 0 {
		goto f
	}
	w = c + 16
g:
	d = w
h:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if Y != 0 {
		goto i
	}
	z = d
j:
	A = c + 14
	ad = z - A
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)+14))
	af = *(*int32)(unsafe.Add(a, _consts[69]))
	if ae == af {
		goto k
	}
	B = A
l:
	ag = m.G0
	k = ag - 48
	m.G0 = k
	l = 0
	m.StepsLeft = b - 1
	h = Fn8485(m, k+12, B, l, l, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn9915(m, h, c+28)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h))) = 25543456
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ah != 2 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = 0
	if base.B2i32(o == C)|base.B2i32(o == 25542640) == C {
		goto m
	}
n:
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = 0
	if base.B2i32(p == D)|base.B2i32(p == 25542640) == D {
		goto o
	}
p:
	if f == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = k + 48
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 < E {
		goto q
	}
	i = n + 73
	m.StepsLeft = b - 1
	ai = Fn909(m, 4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn1018(m, i)
	a = m.M
	b = m.StepsLeft
	if uint32(g) <= 2 {
		goto r
	}
	if uint32(g) < 1073741823 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aj + O
	P = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, P)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ak - O
	R = P
s:
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	s = R
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return s
e:
	j = c + 14
	if e != 0 {
		goto t
	}
	t = 2
u:
	W = 45
	*(*uint8)(unsafe.Add(a, uint32(j+t))) = uint8(W)
	if e != 0 {
		goto v
	}
	u = 3
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+3))
	*(*int32)(unsafe.Add(a, uint32(u+j))) = X
	if e != 0 {
		goto x
	}
	v = 7
y:
	d = v + j
	goto h
t:
	t = 3
	goto u
v:
	u = 4
	goto w
x:
	v = 8
	goto y
f:
	w = c + 17
	goto g
i:
	Z = 45
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(Z)
	x = l1 + 7
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ac != 0 {
		goto z
	}
	y = 3
A:
	z = d + y
	goto j
z:
	y = 4
	goto A
k:
	B = 8637602
	goto l
m:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	if E != 7 {
		F = 0
		m.StepsLeft = b - 1
		Fn11038(m, l0, 532, F, 1)
		a = m.M
		b = m.StepsLeft
		s = F
		goto d
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	s = 0
	goto d
c:
	R = r
	goto s
a:
	m.StepsLeft = b - 1
	al = Fn5977(m, l0, i, g, 0)
	a = m.M
	b = m.StepsLeft
	r = al
	goto c
B:
	Q = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[70])))
	if Q != 0 {
		r = Q
		goto c
	}
	goto a
r:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if g == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[18])))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if g == 1 {
		goto C
	}
	if base.I32_extend8_s(q) < 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[71]))))
	if I == 255 {
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if J < 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[71]))))
	if K == 255 {
		goto a
	}
	L = H + I<<8 + K<<2
D:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		goto a
	}
	r = N
	goto c
C:
	L = H + q<<2 + 16384
	goto D
}
func Fn7616(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, c, y, i, z, A, j, k, l, B, n, C, o, D, p int32
	var E, e, q, g, r, f, s, t, F, h, u, G, H int32
	var v, I, w int64
	d = 0
	v = 0
	x = m.G0
	c = x - 96
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 8
	z = *(*int32)(unsafe.Add(a, uint32(y-i)))
	I = *(*int64)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l0 + 24
	*(*uint32)(unsafe.Add(a, uint32(c)+92)) = uint32(I)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	w = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(d)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = w
	j = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	k = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k
	l = c + i
	m.StepsLeft = b - 1
	B = Fn7572(m, l0, c+92, l)
	a = m.M
	b = m.StepsLeft
	if B == d {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn2203(m, 0, l)
	a = m.M
	b = m.StepsLeft
	if n&1 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn7637(m, l0, 8637760, c+8)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		e = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(E-16))) = base.I64_extend_i32_u(p) | -498216206336
	e = 1
a:
	q = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	if q != 0 {
		goto c
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)+60))
	r = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if r != 0 {
		goto e
	}
	h = g
f:
	if h != k {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j != u {
		goto i
	}
j:
	G = *(*int32)(unsafe.Add(a, uint32(c)+84))
	H = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	m.G0 = c + 96
	m.StepsLeft = b
	return e
b:
	switch n&254 - 2 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	case 4:
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if l0 != 0 {
		goto n
	}
o:
	e = d
	goto a
l:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
k:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = C + o
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = D - o
	goto o
c:
	m.StepsLeft = b - 1
	Fn1062(m, q)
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
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if s != 0 {
		goto q
	}
r:
	t = f + 4
	if uint32(t) < uint32(g+r<<2) {
		f = t
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	h = F
	goto f
q:
	m.StepsLeft = b - 1
	Fn1062(m, s)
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
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto j
}
func Fn7680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, z, A, B, o, C, D, E, f, F, G, H, I, J int32
	var i, g, K, h, p, q, L, N, O, P, r, Q, j, k, R, s int32
	var t, u, v, S, T, l, U, V, w, W, X, n, Y, Z, aa int32
	var x, y int64
	_, _, _ = D, G, Y
	d = m.G0
	b = d + -64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	if e != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	i = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y = -506806140923
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(base.B2i32(x == y))
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = d + -28
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	p = d + -20
	if x != y {
		j = h
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(i+l1<<3)))
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q == L {
		j = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -56
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	m.StepsLeft = c - 1
	N = Fn6852(m, l0, d+-48, 55, p)
	a = m.M
	c = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	r = 0
	if N == r {
		w = r
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	j = Q
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -40
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	R = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	m.StepsLeft = c - 1
	s = Fn6851(m, l0, 25532888, p, d+-56)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	if s == k {
		goto f
	}
	t = d + -32
	if l1 != 0 {
		goto g
	}
	u = 8637704
h:
	if uint32(l1) <= 1 {
		goto i
	}
	v = l2 + 24
j:
	m.StepsLeft = c - 1
	S = Fn7686(m, l0, t, u, v)
	a = m.M
	c = m.StepsLeft
	if S == 0 {
		l = 0
		goto b
	}
	m.StepsLeft = c - 1
	T = Fn7447(m, l0, 55, d+-16, t)
	a = m.M
	c = m.StepsLeft
	l = T
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	w = l
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if n != 0 {
		goto k
	}
l:
	m.G0 = b - -64
	m.StepsLeft = c
	return w
c:
	z = 8430194
	A = 8453647
	B = d + -4
	o = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(C) <= uint32(o) {
		goto m
	}
n:
	D = 4
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+4))))
	f = E + o*40
	F = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(z))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+4)), uint32(A))
	G = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(B))
	H = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+32)), uint32(H))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+24)), uint32(F))
	I = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	J = I + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+8)), uint32(J))
	goto d
m:
	m.StepsLeft = c - 1
	Fn5250(m, e)
	a = m.M
	c = m.StepsLeft
	goto n
f:
	l = 0
	goto b
g:
	u = i
	goto h
i:
	v = 8637704
	goto j
k:
	Y = 8
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	aa = Z - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(aa))
	goto l
}
func Fn7789(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, V, a, W, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, X, z, c, A, Y, B, C, D, d, e, E, F, G, Z, f int32
	var H, I, J, K, L, N, O, aa, g, ab, P, h, Q, ac, R, i int32
	var S, j, T, U int32
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	W = base.I32_rem_s(a, int32(100))
	if W != 0 {
		goto d
	}
	l = 15
e:
	n = l & a
	if n != 0 {
		goto f
	}
	o = 25534708
g:
	p = 4
	q = *(*int32)(unsafe.Add(b, uint32(V<<2+o-p)))
	r = a - 1601
	s = 400
	t = base.I32_div_s(r, s)
	u = a * 365
	v = t + u
	w = a - 1969
	x = base.I32_div_s(w, p)
	y = a - 1901
	X = base.I32_div_s(y, int32(-100))
	z = x + X
	c = 31
	A = (r - t*s) >> (uint(c) % 32)
	Y = base.I32_rem_s(y, int32(100))
	B = int32(uint32(Y) >> (uint(c) % 32))
	C = (w - x<<2) >> (uint(c) % 32)
	D = 7
	d = base.I32_rem_s(k+(v+(q+z))+A+B+C-719047, D)
	if d < 0 {
		goto h
	}
	e = d
i:
	if e != 0 {
		goto j
	}
	E = 7
k:
	F = k + q - E
	G = F + 10
	Z = base.I32_div_s(G, int32(7))
	if uint32(F+16) <= 12 {
		goto l
	}
	if 6 < uint32(G-371) {
		goto a
	}
	S = 7
	j = base.I32_rem_s(v+z+A+B+C-719046, S)
	if j < 0 {
		goto m
	}
	T = j
n:
	switch T - 3 {
	case 0:
		goto o
	case 1:
		goto a
	default:
	}
p:
	U = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = U
	*(*int32)(unsafe.Add(b, uint32(l0))) = a + U
	return
d:
	l = 3
	goto e
f:
	o = 25534656
	goto g
h:
	e = d + D
	goto i
j:
	E = e
	goto k
l:
	f = a - 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	H = 52
	I = a - 1970
	J = base.I32_div_s(I, int32(4))
	K = a - 1602
	L = 400
	N = base.I32_div_s(K, L)
	O = a - 1902
	aa = base.I32_div_s(O, int32(-100))
	g = 31
	ab = base.I32_rem_s(O, int32(100))
	P = 7
	h = base.I32_rem_s(J+(u+N+aa)+(K-N*L)>>(uint(g)%32)+int32(uint32(ab)>>(uint(g)%32))+(I-J<<2)>>(uint(g)%32)-719411, P)
	if h < 0 {
		goto q
	}
	Q = h
r:
	switch Q - 3 {
	case 0:
		goto s
	case 1:
		goto b
	default:
		i = H
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = i
	return
b:
	i = 53
	goto c
s:
	ac = base.I32_rem_s(f, int32(100))
	if ac != 0 {
		goto t
	}
	R = 15
u:
	if R&f != 0 {
		i = H
		goto c
	}
	goto b
q:
	Q = h + P
	goto r
t:
	R = 3
	goto u
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = Z
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return
o:
	if n == 0 {
		goto a
	}
	goto p
m:
	T = j + S
	goto n
}
func Fn7790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, J, K, t, L, u, v, c, N, O, P, e, w, f, x int32
	var k, y, l, z, n, Q, g, A, q, R, o, r, B, C, D, S int32
	var T, E, U, V, W, X, Y, Z, aa, ab, ac, ad, F, i, ae, af int32
	var G, ag, ah, j, ai, H, aj, ak, s int32
	var al, p int64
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
	*(*int32)(unsafe.Add(a, _consts[7])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return s
a:
	N = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[72])))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))))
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
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = base.I32_rem_s(t, int32(100))
	if L != 0 {
		goto u
	}
	u = 15
v:
	if u&t != 0 {
		goto w
	}
	v = 25534637
x:
	al = int64(*(*uint8)(unsafe.Add(a, uint32(K+v))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = al | -541165879296
	s = 1
	goto b
u:
	u = 3
	goto v
w:
	v = 25534624
	goto x
y:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = k >> 31
	if 300001 <= uint32(k^y-y) {
		goto z
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b - 1
	Fn362(m, d+16, k, ab, ac, f)
	a = m.M
	b = m.StepsLeft
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if ad == 0 {
		goto A
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	ae = Fn356(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(ae) | -541165879296
	af = *(*int32)(unsafe.Add(a, uint32(i)+16))
	G = 1
	ag = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(af))), base.Ui32(G)))
	if ag == G {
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
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	H = 1
	aj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ai))), base.Ui32(H)))
	if aj == H {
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
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	w = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(O)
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
	Q = m.G0
	g = Q - z
	m.G0 = g
	if base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == l)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(h)&9223372036854775807))|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == l)|base.F64_ne(h, base.F64_trunc(h))) == l {
		goto H
	}
	V = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if V&1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	W = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[76])) = 6
	*(*int64)(unsafe.Add(a, _consts[77])) = 94489280506
	X = 101
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(X)
	*(*int32)(unsafe.Add(a, _consts[79])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[80])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[81])) = 9
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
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
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+Z))) = uint8(aa)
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
	R = 45
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(R)
	o = 0 - q
	r = d + 17
K:
	B = A - r
	if B <= 9 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	T = Fn622(m, r, o)
	a = m.M
	b = m.StepsLeft
	E = T
N:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(U)
	goto I
J:
	o = q
	r = n
	goto K
L:
	C = 1
	D = int32(uint32((32-base.I32_clz(o|C))*1233) >> 12)
	S = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[75])))
	if B < D-base.B2i32(uint32(o) < uint32(S))+C {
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
	ah = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	Fn349(m, ah)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn349(m, ak)
	a = m.M
	b = m.StepsLeft
	goto F
}
func Fn7795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, d, i, j, k, l, n, e, f, s, g, o, p, q, t int32
	var u, v, h int32
	var w, x int64
	r = m.G0
	b = r - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if i == 0 {
		goto g
	}
	if d&384 == 0 {
		e = 8519562
		goto a
	}
	if d&1 == 0 {
		e = 8399302
		goto a
	}
	j = i & 255
	if uint32(j-5) < 11 {
		goto f
	}
	switch j - 1 {
	case 0, 2:
		goto f
	case 1, 3:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return h
e:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	m.StepsLeft = c - 1
	s = Fn7796(m, l0, i, l2, l3, b+4)
	a = m.M
	c = m.StepsLeft
	if s == f {
		h = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(g+271820) < 547580 {
		goto c
	}
	if g < 0 {
		goto i
	}
	if g != 275760 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == 9 {
		goto j
	}
	q = base.B2i32(p < 10)
k:
	if q != 0 {
		goto c
	}
d:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 753, 0, 1)
	a = m.M
	c = m.StepsLeft
	h = f
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	m.StepsLeft = c - 1
	Fn11038(m, l0, 745, b, 1)
	a = m.M
	c = m.StepsLeft
	h = 0
	goto b
g:
	if d&8192 == 0 {
		e = 8464644
		goto a
	}
	if d&1 == 0 {
		e = 8399302
		goto a
	}
	if d&384 != 0 {
		goto e
	}
	e = 8488334
	goto a
f:
	k = 2
	l = d & k
	if int32(uint32(l)>>1) != int32(uint32(d&4)>>(uint(k)%32)) {
		goto l
	}
	if d&8196 != 0 {
		goto e
	}
	e = 8464920
	goto a
h:
	if d&8192 != 0 {
		goto e
	}
	e = 8464644
	goto a
l:
	if l != 0 {
		goto m
	}
	n = 8536996
n:
	e = n
	goto a
m:
	n = 8464920
	goto n
c:
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = v
	x = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l4))) = x
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = w
	h = 1
	goto b
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 14 <= u {
		goto d
	}
	goto c
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t <= 18 {
		goto d
	}
	goto c
i:
	if g != -271821 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o == 4 {
		goto o
	}
	q = base.B2i32(3 < o)
	goto k
}
func Fn7834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, b, k, g, h, l, n, f, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, i int32
	var ab, e, ac, ad int32
	d = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g = 24
	h = b + g
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(d)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	f = b + 4
	m.StepsLeft = c - 1
	o = Fn7835(m, f, n+292, l2+g)
	a = m.M
	c = m.StepsLeft
	if o == d {
		e = d
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(b)+40))
		q = *(*int32)(unsafe.Add(a, uint32(p)+112))
		r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
		m.StepsLeft = c - 1
		s = Fn7835(m, f, r+800, l2+32)
		a = m.M
		c = m.StepsLeft
		if s == 0 {
			e = d
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(b)+40))
			u = *(*int32)(unsafe.Add(a, uint32(t)+112))
			v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16])))
			m.StepsLeft = c - 1
			w = Fn7835(m, f, v+1104, l2 - -64)
			a = m.M
			c = m.StepsLeft
			if w == 0 {
				e = d
			} else {
				x = *(*int32)(unsafe.Add(a, uint32(b)+40))
				y = *(*int32)(unsafe.Add(a, uint32(x)+112))
				z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
				m.StepsLeft = c - 1
				A = Fn7835(m, f, z+1116, l2+56)
				a = m.M
				c = m.StepsLeft
				if A == 0 {
					e = d
				} else {
					B = *(*int32)(unsafe.Add(a, uint32(b)+40))
					C = *(*int32)(unsafe.Add(a, uint32(B)+112))
					D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[16])))
					m.StepsLeft = c - 1
					E = Fn7835(m, f, D+1164, l2+40)
					a = m.M
					c = m.StepsLeft
					if E == 0 {
						e = d
					} else {
						F = *(*int32)(unsafe.Add(a, uint32(b)+40))
						G = *(*int32)(unsafe.Add(a, uint32(F)+112))
						H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[16])))
						m.StepsLeft = c - 1
						I = Fn7835(m, f, H+1196, l2+8)
						a = m.M
						c = m.StepsLeft
						if I == 0 {
							e = d
						} else {
							J = *(*int32)(unsafe.Add(a, uint32(b)+40))
							K = *(*int32)(unsafe.Add(a, uint32(J)+112))
							L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[16])))
							m.StepsLeft = c - 1
							N = Fn7835(m, f, L+1228, l2+72)
							a = m.M
							c = m.StepsLeft
							if N == 0 {
								e = d
							} else {
								O = *(*int32)(unsafe.Add(a, uint32(b)+40))
								P = *(*int32)(unsafe.Add(a, uint32(O)+112))
								Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[16])))
								m.StepsLeft = c - 1
								R = Fn7835(m, f, Q+1620, l2+48)
								a = m.M
								c = m.StepsLeft
								if R == 0 {
									e = d
								} else {
									S = *(*int32)(unsafe.Add(a, uint32(b)+40))
									T = *(*int32)(unsafe.Add(a, uint32(S)+112))
									U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[16])))
									m.StepsLeft = c - 1
									V = Fn7835(m, f, U+2036, l2+16)
									a = m.M
									c = m.StepsLeft
									if V == 0 {
										e = d
									} else {
										W = *(*int32)(unsafe.Add(a, uint32(b)+40))
										X = *(*int32)(unsafe.Add(a, uint32(W)+112))
										Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[16])))
										m.StepsLeft = c - 1
										Z = Fn7835(m, f, Y+2088, l2)
										a = m.M
										c = m.StepsLeft
										if Z == 0 {
											e = d
										} else {
											aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
											if aa != 0 {
												e = 1
											} else {
												i = 0
												ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
												m.StepsLeft = c - 1
												Fn11038(m, ab, 740, i, 1)
												a = m.M
												c = m.StepsLeft
												e = i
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
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	m.G0 = b + 48
	m.StepsLeft = c
	return e
}
func Fn7837(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var b7, c, aG, w, b8, o, x, b9, ca, V, aH int32
	var W, X, p, Y, aI, aJ, aK, N, O, Z, aL, cb, cc, y, aM, aN int64
	var aa, aO, aP, aQ, g, aR, aS, ab, f, z, aT, aU, aV, h, ac, aW int64
	var q, aX, ad, P, aY, r, aZ, a0, a1, a2, a3, a4, ae, A, a5, a6 int64
	var af, ag, a7, B, ah, a8, a9, ai, ba, aj, C, e, bb, Q, s, bc int64
	var d, bd, be, bf, bg, bh, R, ak, D, bi, bj, al, am, bk, E, an int64
	var bl, bm, ao, bn, bo, bp, bq, br, bs, ap, bt, bu, bv, bw, aq, F int64
	var bx, by, ar, as, bz, G, at, bA, bB, au, bC, av, t, cd, S, aw int64
	var bD, ax, bE, H, bF, ay, az, bG, u, bH, bI, bJ, bK, bL, aA, I int64
	var bM, bN, aB, bO, bP, J, aC, bQ, bR, bS, aD, T, bT, bU, i, v int64
	var bV, K, aE, bW, bX, L, bY, bZ, b0, U, b1, b2, b3, b4, j, k int64
	var l, n, ce, aF, cf, b5, b6 int64
	_, _ = b8, b9
	b7 = m.G0
	c = b7 - 96
	m.G0 = c
	aG = l3 - 5
	if 7 <= uint32(aG) {
		goto d
	}
	W = *(*int64)(unsafe.Add(b, uint32(aG<<3)+uint32(_consts[83])))
	X = base.I64_extend_i32_u(l4)
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = W * X
	p = 32
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = int64(uint64(int64(uint64(W)>>(uint(p)%64))*X+int64(uint64(W&4227857385*X)>>(uint(p)%64))) >> (uint(p) % 64))
	Y = 1000000000
	aI = l1 * Y
	aJ = aI + base.I64_extend_i32_s(l2)
	*(*int64)(unsafe.Add(b, uint32(c))) = aJ
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(aJ) < uint64(aI))) + (base.I64_extend_i32_s(l2>>31) + l1>>63&-1000000000 + int64(uint64(int64(uint64(l1)>>(uint(p)%64))*Y+int64(uint64(l1&4294967295*Y)>>(uint(p)%64)))>>(uint(p)%64)))
	w = c - -64
	m.StepsLeft = a - 1
	Fn8051(m, w, c, c+16, l5)
	b = m.M
	a = m.StepsLeft
	aK = 0
	N = *(*int64)(unsafe.Add(b, uint32(c)+16))
	O = *(*int64)(unsafe.Add(b, uint32(c)+64))
	Z = N * O
	if Z != aK {
		goto e
	}
	aL = aK
f:
	cb = *(*int64)(unsafe.Add(b, uint32(c)+24))
	cc = *(*int64)(unsafe.Add(b, uint32(c)+72))
	y = 32
	aM = int64(uint64(N) >> (uint(y) % 64))
	aN = int64(uint64(O) >> (uint(y) % 64))
	aa = 4294967295
	aO = N & aa
	aP = O & aa
	aQ = int64(uint64(aO*aP)>>(uint(y)%64)) + aO*aN
	g = cb*O + N*cc + aM*aN + int64(uint64(aQ)>>(uint(y)%64)) + int64(uint64(aP*aM+aQ&aa)>>(uint(y)%64))
	b8 = base.B2i32(g < 0)
	if g < 0 {
		goto g
	}
	aR = g
h:
	*(*int64)(unsafe.Add(b, uint32(c)+56)) = aR
	if g < 0 {
		goto i
	}
	aS = Z
j:
	*(*int64)(unsafe.Add(b, uint32(c)+48)) = aS
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(c)+40)) = ab
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = 1000000000
	o = c + 48
	x = c + 32
	f = *(*int64)(unsafe.Add(b, uint32(x)+8))
	if f == ab {
		goto k
	}
	av = *(*int64)(unsafe.Add(b, uint32(o)))
	t = base.I64_clz(f)
	ca = base.B2i32(t == 0)
	if ca == 0 {
		goto l
	}
	S = f
m:
	aw = *(*int64)(unsafe.Add(b, uint32(o)+8))
	bD = int64(uint64(aw) >> 1)
	if uint64(bD) < uint64(S) {
		goto n
	}
	aD = -1
o:
	T = 0
	if t == 0 {
		goto p
	}
	bT = int64(uint64(aD) >> (uint(64-t) % 64))
q:
	bU = bT<<1 | int64(uint64(aD<<(uint(t)%64))>>63)
	i = bU - base.I64_extend_i32_u(base.B2i32(bU != 0))
	v = *(*int64)(unsafe.Add(b, uint32(x)))
	bV = i * v
	K = av - bV
	aE = 4294967295
	bW = i & aE
	bX = v & aE
	L = 32
	bY = int64(uint64(i) >> (uint(L) % 64))
	bZ = int64(uint64(bW*bX)>>(uint(L)%64)) + bX*bY
	b0 = int64(uint64(v) >> (uint(L) % 64))
	U = aw - base.I64_extend_i32_u(base.B2i32(uint64(av) < uint64(bV))) - (int64(uint64(bZ)>>(uint(L)%64)) + (bY*b0 + i*f) + int64(uint64(bW*b0+bZ&aE)>>(uint(L)%64)))
	if f != U {
		goto r
	}
	if uint64(v) <= uint64(K) {
		goto b
	}
	j = f
	k = K
	l = i
	n = T
a:
	*(*int64)(unsafe.Add(b, uint32(w)+24)) = j
	*(*int64)(unsafe.Add(b, uint32(w)+16)) = k
	*(*int64)(unsafe.Add(b, uint32(w)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(w))) = l
	ce = *(*int64)(unsafe.Add(b, uint32(c)+64))
	aF = g >> 63
	cf = *(*int64)(unsafe.Add(b, uint32(c)+80))
	b5 = aF ^ cf - aF
	V = base.I32_wrap_i64(b5)
	if V < 0 {
		goto s
	}
	aH = V
t:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = aH
	b6 = 63
	*(*int64)(unsafe.Add(b, uint32(l0))) = aF ^ ce + int64(uint64(g)>>(uint(b6)%64)) + b5<<32>>(uint(b6)%64)
	m.G0 = c + 96
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, _consts[7])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = -1
	goto f
g:
	aR = aL - g
	goto h
i:
	aS = 0 - Z
	goto j
c:
	b4 = 0
	j = b4
	k = b2
	l = b3
	n = b4
	goto a
k:
	z = *(*int64)(unsafe.Add(b, uint32(o)+8))
	if z == 0 {
		goto u
	}
	h = *(*int64)(unsafe.Add(b, uint32(x)))
	if uint64(z) < uint64(h) {
		goto v
	}
	if h == 0 {
		goto w
	}
	C = 0
	e = base.I64_clz(h)
	bb = C - e
	b9 = base.B2i32(e == C)
	if e == C {
		goto x
	}
	Q = int64(uint64(z) >> (uint(bb) % 64))
y:
	s = h << (uint(e) % 64)
	bc = 32
	d = int64(uint64(s) >> (uint(bc) % 64))
	bd = base.I64_div_u_s(Q, d)
	be = z << (uint(e) % 64)
	bf = 4294967295
	bg = be & bf
	bh = int64(uint64(be) >> (uint(bc) % 64))
	R = s & bf
	ak = Q - bd*d
	D = bd
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(D) <= 4294967295)&base.B2i32(uint64(D*R) <= uint64(ak<<32|bh)) == 0 {
		goto A
	}
	al = D
B:
	am = Q<<32 | bh - al*s
	bk = base.I64_div_u_s(am, d)
	E = bk
	an = am - bk*d
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(E) <= 4294967295)&base.B2i32(uint64(E*R) <= uint64(an<<32|bg)) == 0 {
		goto D
	}
	ao = E
E:
	bn = 32
	bo = ao + al<<(uint(bn)%64)
	bp = int64(uint64(am<<(uint(bn)%64)|bg-ao*s) >> (uint(e) % 64))
	if uint64(h) <= uint64(bp) {
		goto F
	}
	br = *(*int64)(unsafe.Add(b, uint32(o)))
	if e == C {
		goto G
	}
	bs = int64(uint64(br) >> (uint(bb) % 64))
H:
	ap = bp<<(uint(e)%64) | bs
	bt = base.I64_div_u_s(ap, d)
	bu = br << (uint(e) % 64)
	bv = bu & 4294967295
	bw = int64(uint64(bu) >> 32)
	aq = ap - bt*d
	F = bt
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(F) <= 4294967295)&base.B2i32(uint64(F*R) <= uint64(aq<<32|bw)) == 0 {
		goto J
	}
	ar = F
K:
	as = ap<<32 | bw - ar*s
	bz = base.I64_div_u_s(as, d)
	G = bz
	at = as - bz*d
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(G) <= 4294967295)&base.B2i32(uint64(G*R) <= uint64(at<<32|bv)) == 0 {
		goto M
	}
	au = G
N:
	bC = 32
	j = 0
	k = int64(uint64(as<<(uint(bC)%64)|bv-au*s) >> (uint(e) % 64))
	l = au + ar<<(uint(bC)%64)
	n = bo
	goto a
u:
	aT = *(*int64)(unsafe.Add(b, uint32(o)))
	aU = *(*int64)(unsafe.Add(b, uint32(x)))
	aV = base.I64_div_u_s(aT, aU)
	b2 = aT - aV*aU
	b3 = aV
	goto c
v:
	ac = 0
	aW = *(*int64)(unsafe.Add(b, uint32(o)))
	q = base.I64_clz(h)
	if q == ac {
		goto O
	}
	aX = int64(uint64(aW) >> (uint(ac-q) % 64))
P:
	ad = aX | z<<(uint(q)%64)
	P = h << (uint(q) % 64)
	aY = 32
	r = int64(uint64(P) >> (uint(aY) % 64))
	aZ = base.I64_div_u_s(ad, r)
	a0 = aW << (uint(q) % 64)
	a1 = 4294967295
	a2 = a0 & a1
	a3 = int64(uint64(a0) >> (uint(aY) % 64))
	a4 = P & a1
	ae = ad - aZ*r
	A = aZ
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(A) <= 4294967295)&base.B2i32(uint64(A*a4) <= uint64(ae<<32|a3)) == 0 {
		goto R
	}
	af = A
S:
	ag = ad<<32 | a3 - af*P
	a7 = base.I64_div_u_s(ag, r)
	B = a7
	ah = ag - a7*r
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(B) <= 4294967295)&base.B2i32(uint64(B*a4) <= uint64(ah<<32|a2)) == 0 {
		goto U
	}
	ai = B
V:
	ba = 32
	b2 = int64(uint64(ag<<(uint(ba)%64)|a2-ai*P) >> (uint(q) % 64))
	b3 = ai + af<<(uint(ba)%64)
	goto c
O:
	aX = ac
	goto P
R:
	a5 = A - 1
	a6 = ae + r
	if uint64(a6) < 4294967296 {
		ae = a6
		A = a5
		goto Q
	}
	af = a5
	goto S
U:
	a8 = B - 1
	a9 = ah + r
	if uint64(a9) < 4294967296 {
		B = a8
		ah = a9
		goto T
	}
	ai = a8
	goto V
w:
	aj = -1
	j = ab
	k = aj
	l = aj
	n = aj
	goto a
x:
	Q = C
	goto y
A:
	bi = D - 1
	bj = ak + d
	if uint64(bj) < 4294967296 {
		ak = bj
		D = bi
		goto z
	}
	al = bi
	goto B
D:
	bl = E - 1
	bm = d + an
	if uint64(bm) < 4294967296 {
		E = bl
		an = bm
		goto C
	}
	ao = bl
	goto E
F:
	bq = -1
	j = 0
	k = bq
	l = bq
	n = bo
	goto a
G:
	bs = 0
	goto H
J:
	bx = F - 1
	by = aq + d
	if uint64(by) < 4294967296 {
		aq = by
		F = bx
		goto I
	}
	ar = bx
	goto K
M:
	bA = G - 1
	bB = d + at
	if uint64(bB) < 4294967296 {
		G = bA
		at = bB
		goto L
	}
	au = bA
	goto N
l:
	cd = *(*int64)(unsafe.Add(b, uint32(x)))
	S = f<<(uint(t)%64) | int64(uint64(int64(uint64(cd)>>1))>>(uint(t^-1)%64))
	goto m
n:
	ax = 0
	bE = aw<<63 | int64(uint64(av)>>1)
	H = base.I64_clz(S)
	if H == ax {
		goto W
	}
	bF = int64(uint64(bE) >> (uint(ax-H) % 64))
X:
	ay = bF | bD<<(uint(H)%64)
	az = S << (uint(H) % 64)
	bG = 32
	u = int64(uint64(az) >> (uint(bG) % 64))
	bH = base.I64_div_u_s(ay, u)
	bI = bE << (uint(H) % 64)
	bJ = 4294967295
	bK = int64(uint64(bI) >> (uint(bG) % 64))
	bL = az & bJ
	aA = ay - bH*u
	I = bH
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(I) <= 4294967295)&base.B2i32(uint64(I*bL) <= uint64(aA<<32|bK)) == 0 {
		goto Z
	}
	aB = I
aa:
	bO = ay<<32 | bK - aB*az
	bP = base.I64_div_u_s(bO, u)
	J = bP
	aC = bO - bP*u
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(J) <= 4294967295)&base.B2i32(uint64(J*bL) <= uint64(aC<<32|bI&bJ)) == 0 {
		goto ac
	}
	bS = J
ad:
	aD = bS + aB<<32
	goto o
W:
	bF = ax
	goto X
Z:
	bM = I - 1
	bN = aA + u
	if uint64(bN) < 4294967296 {
		aA = bN
		I = bM
		goto Y
	}
	aB = bM
	goto aa
ac:
	bQ = J - 1
	bR = aC + u
	if uint64(bR) < 4294967296 {
		J = bQ
		aC = bR
		goto ab
	}
	bS = bQ
	goto ad
p:
	bT = T
	goto q
b:
	if uint64(K) < uint64(v) {
		goto ae
	}
	b1 = 0
af:
	j = b1 - f + U
	k = K - v
	l = i + 1
	n = T
	goto a
r:
	if uint64(f) <= uint64(U) {
		goto b
	}
	j = U
	k = K
	l = i
	n = T
	goto a
ae:
	b1 = -1
	goto af
s:
	aH = V + 1000000000
	goto t
}
func Fn7857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, o, p, q, r, I int64
	var J, b, h, s, i, K, L, d, N, t, u, O, e, v, P, Q int32
	var R, w, x, j, S, y, z, k, A, B, C, T, U, l, V, f int32
	var W, D, E, F, X, G, H, Y, g int32
	n = 0
	J = m.G0
	b = J - 48
	m.G0 = b
	o = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	if p|q|r == n {
		*(*int64)(unsafe.Add(a, uint32(l3))) = o
		g = 1
	} else {
		I = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
		if I<<32 == -523986010112 {
			*(*int32)(unsafe.Add(a, uint32(b))) = 8469294
			m.StepsLeft = c - 1
			Fn11038(m, l0, 743, b, 1)
			a = m.M
			c = m.StepsLeft
			g = 0
		} else {
			h = 0
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
			*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
			s = 16
			m.StepsLeft = c - 1
			i = Fn7809(m, l0, l2+s, l2, b+s, h, b+4)
			a = m.M
			c = m.StepsLeft
			if i == h {
				g = i
			} else {
				K = *(*int32)(unsafe.Add(a, uint32(b)+12))
				L = *(*int32)(unsafe.Add(a, uint32(b)+8))
				d = *(*int32)(unsafe.Add(a, uint32(b)+4))
				N = base.I32_rem_s(d, int32(100))
				if N != 0 {
					t = 3
				} else {
					t = 15
				}
				if t&d != 0 {
					u = 25534656
				} else {
					u = 25534708
				}
				O = *(*int32)(unsafe.Add(a, uint32(L<<2+u-4)))
				e = *(*int32)(unsafe.Add(a, uint32(l2)))
				v = e - 1601
				P = base.I32_div_s(v, int32(-400))
				Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
				R = base.I32_rem_s(e, int32(100))
				if R != 0 {
					w = 3
				} else {
					w = 15
				}
				if w&e != 0 {
					x = 25534656
				} else {
					x = 25534708
				}
				j = 4
				S = *(*int32)(unsafe.Add(a, uint32(Q<<2+x-j)))
				y = 1901
				z = e - y
				k = 100
				A = base.I32_div_s(z, k)
				B = 1969
				C = e - B
				T = base.I32_div_s(C, int32(-4))
				U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				l = 400
				V = base.I32_rem_s(v, l)
				f = 31
				W = base.I32_rem_s(C, j)
				D = d - 1601
				E = base.I32_div_s(D, l)
				F = d - y
				X = base.I32_div_s(F, int32(-100))
				G = d - B
				H = base.I32_div_s(G, j)
				Y = base.I32_rem_s(F, k)
				*(*int64)(unsafe.Add(a, uint32(l3))) = o + base.I64_extend_i32_s(K+(O+(P-S+A+T-U+int32(uint32(V)>>(uint(f)%32))+(z-A*k)>>(uint(f)%32)+int32(uint32(W)>>(uint(f)%32)))+E+X+H+(d-e)*365)+(D-E*l)>>(uint(f)%32)+int32(uint32(Y)>>(uint(f)%32))+(G-H<<2)>>(uint(f)%32))
				g = i
			}
		}
	}
	m.G0 = b + 48
	m.StepsLeft = c
	return g
}
func Fn8275(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	a := m.M
	var R, aB, b, r, h, i, B, aC, C, aD, k, aE, D, aF, s, l int32
	var n, c, o, S, aG, E, aH, F, j, T, aI, U, V, W, aJ, X int32
	var Y, t, Z, G, aK, f, H, u, aa, aL, ab, ac, ad, aM, ae, I int32
	var af, ag, aN, J, ah, ai, aO, aP, aQ, K, v, aj, e, L, N, p int32
	var O, ak, g, w, x, al, am, an, ao, y, q, aR, ap, z, aq, ar int32
	var as, at, P, au, av, aS, aT, aw int32
	var ax, Q, A, aU, ay, az, aA int64
	R = 0
	aB = m.G0
	b = aB - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = r + 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) <= uint32(i) {
		goto s
	}
t:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 3345779523584
d:
	m.G0 = b + 16
	m.StepsLeft = d
	return
b:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	C = r + 2
	if uint32(i) < uint32(C) {
		k = h
		goto k
	}
	if uint32(i) <= uint32(h) {
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h+B))))
	if aD != 33 {
		k = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	k = C
k:
	if uint32(i) < uint32(k+1) {
		goto l
	}
	if uint32(i) <= uint32(k) {
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k+B))))
	switch aE - 43 {
	case 0:
		D = b
		goto m
	default:
	case 2:
		goto v
	}
	D = b + 2
m:
	if D-b == 2 {
		goto l
	}
	aF = m.G0
	s = aF - 16
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l + 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(n) <= uint32(c) {
		goto w
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 3315714752512
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ai != 0 {
		aw = ai
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = aO
	as = aP
	ay = 0
	at = aQ
y:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = P + 1
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(au) <= uint32(av) {
		goto z
	}
o:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 3350074490880
	goto d
s:
	if uint32(i) <= uint32(r) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(B+r))))
	if aC == 91 {
		goto u
	}
	goto t
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw
	goto d
l:
	Q = 0
	K = 782
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = v + 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(e) < uint32(aj) {
		z = K
		A = Q
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = v
	p = aj
A:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(e) <= uint32(N) {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+L))))
	if base.B2i32(base.B2i32(uint32((O&223-65)&255) < 26)|base.B2i32(O == 95) == 0)&base.B2i32(O != 46) != 0 {
		z = K
		A = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	ak = p + 1
	if uint32(ak) <= uint32(e) {
		goto B
	}
	an = ak
	ao = p
C:
	y = an
	q = ao
D:
	if uint32(e) < uint32(y) {
		goto p
	}
	if uint32(e) <= uint32(q) {
		goto f
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(q+L))))
	if aR != 47 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	ap = q + 2
	if uint32(ap) <= uint32(e) {
		N = y
		p = ap
		goto A
	}
	z = K
	A = Q
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq != 0 {
		aw = aq
		goto n
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)))
	ar = R
	as = R
	ay = aU
	at = 0
	goto y
v:
	D = b + 1
	goto m
a:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	F = 769
	j = l + 3
	if uint32(c) < uint32(j) {
		t = F
		goto g
	}
	if uint32(c) <= uint32(n) {
		goto a
	}
	T = n + o
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = aI - 48
	if 9 < uint32(U&255) {
		t = F
		goto g
	}
	V = c - n
	if uint32(V) <= uint32(c) {
		goto F
	}
	W = 0
G:
	if W == 1 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(T+1))))
	X = aJ - 48
	if 9 < uint32(X&255) {
		t = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	Y = X + U*10
	if uint32(Y&255) < 24 {
		goto H
	}
	t = 775
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	goto c
w:
	if uint32(c) <= uint32(l) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = o + l
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	switch aG - 43 {
	case 0:
		E = s + 14
		goto q
	default:
	case 2:
		goto I
	}
	E = s + 16
q:
	if E-(s+14) != 2 {
		goto E
	}
	goto x
I:
	E = s + 15
	goto q
H:
	Z = 0
	G = l + 4
	if uint32(c) < uint32(G) {
		f = j
		H = Z
		goto r
	}
	if uint32(c) <= uint32(j) {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(j+o))))
	if aK != 58 {
		f = j
		H = Z
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	f = G
	H = 1
r:
	u = f + 2
	if uint32(c) < uint32(u) {
		goto h
	}
	if uint32(c) <= uint32(f) {
		goto a
	}
	aa = f + o
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ab = aL - 48
	if 9 < uint32(ab&255) {
		goto h
	}
	ac = c - f
	if uint32(ac) <= uint32(c) {
		goto J
	}
	ad = 0
K:
	if ad == 1 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aa+1))))
	ae = aM - 48
	if 9 < uint32(ae&255) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	I = ae + ab*10
	if uint32(I&255) < 60 {
		goto L
	}
	ag = 776
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	goto c
F:
	W = V
	goto G
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y & 255
	if aH == 43 {
		goto N
	}
	ah = -1
O:
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J & 255
	goto c
L:
	if uint32(c) < uint32(f+3) {
		J = I
		goto i
	}
	if uint32(c) <= uint32(u) {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(u+o))))
	if aN != 58 {
		J = I
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 3448858738688
	goto c
h:
	af = 0
	if H == af {
		J = af
		goto i
	}
	ag = 770
	goto M
J:
	ad = ac
	goto K
N:
	ah = 1
	goto O
f:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
P:
	z = 0
	A = base.I64_extend_i32_u(v) | base.I64_extend_i32_u(q-v)<<32
	goto e
B:
	g = p
Q:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(g) < uint32(e) {
		goto R
	}
	goto f
S:
	an = g + 2
	ao = w
	goto C
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	if uint32(g+2) <= uint32(e) {
		g = w
		goto Q
	}
	goto S
T:
	if x == 95 {
		goto j
	}
	y = w
	q = g
	goto D
R:
	w = g + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g+L))))
	al = 255
	if base.B2i32(uint32((x-48)&al) < 10)|base.B2i32(uint32((x&223-65)&al) < 26) != 0 {
		goto j
	}
	am = x - 43
	if base.B2i32(3 < uint32(am))|base.B2i32(am == 1) != 0 {
		goto T
	}
	goto j
p:
	goto P
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
	goto d
z:
	if uint32(av) <= uint32(P) {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+P))))
	if aT == 93 {
		goto U
	}
	goto o
	goto o
}
func Fn8300(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, j, A, B, C, k, b, D, l, n, E, F, G, o int32
	var c, H, I, p, q, J, K, r, d, L, N, s, t, O, P, u int32
	var e, Q, R, v, w, S, T, x, f, U, y, z, V, W int32
	g = base.I32_div_u_s(l1, int32(100000))
	h = g + 48
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 1 {
		*(*uint8)(unsafe.Add(a, uint32(i+j))) = uint8(h)
	} else {
		B = h & 255
		*(*uint16)(unsafe.Add(a, uint32(j+i<<1))) = uint16(B)
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = 1
	b = C + k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	D = base.I32_div_u_s(l1-g*100000, int32(10000))
	l = D | 48
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if E == k {
		*(*uint8)(unsafe.Add(a, uint32(b+n))) = uint8(l)
	} else {
		F = l & 255
		*(*uint16)(unsafe.Add(a, uint32(n+b<<1))) = uint16(F)
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = 1
	c = G + o
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	H = base.I32_rem_u_s(l1, int32(10000))
	I = base.I32_div_u_s(H, int32(1000))
	p = I + 48
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if J == o {
		*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(p)
	} else {
		*(*uint16)(unsafe.Add(a, uint32(q+c<<1))) = uint16(p)
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 1
	d = K + r
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	L = base.I32_rem_u_s(l1, int32(1000))
	N = base.I32_div_u_s(L, int32(100))
	s = N | 48
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if O == r {
		*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(s)
	} else {
		*(*uint16)(unsafe.Add(a, uint32(t+d<<1))) = uint16(s)
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = 1
	e = P + u
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	Q = base.I32_rem_u_s(l1, int32(100))
	R = base.I32_div_u_s(Q, int32(10))
	v = R | 48
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if S == u {
		*(*uint8)(unsafe.Add(a, uint32(e+w))) = uint8(v)
	} else {
		*(*uint16)(unsafe.Add(a, uint32(w+e<<1))) = uint16(v)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = 1
	f = T + x
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	U = base.I32_rem_u_s(l1, int32(10))
	y = U | 48
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if V == x {
		*(*uint8)(unsafe.Add(a, uint32(f+z))) = uint8(y)
	} else {
		*(*uint16)(unsafe.Add(a, uint32(z+f<<1))) = uint16(y)
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W + 1
	return
}
func Fn8361(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, aL, b, aM, o, aN, N, aO, f, r, O, x, P, s, y, aP int32
	var z, Q, A, R, S, T, U, V, W, X, Y, B, aQ, aR, Z, aa int32
	var aS, t, ab, ac, aT, c, aU, aV, aW, aX, aY, j, aZ, a0, ad, ae int32
	var af, a1, ag, ah, ai, aj, a2, ak, al, C, a3, D, a4, a5, u, am int32
	var a6, g, p, e, an, k, ao, a7, a8, ap, E, F, G, aq, a9, ba int32
	var bb, bc, bd, be, bf, v, bg, bh int32
	var w, bi, bj, bk, ar, bl, as, at, au, H, av, aw, q, I, ax, ay int64
	var az, J, i, aA, l, aB, aC, aD, aE, aF, aG, aH, aI, bm, aJ, h int64
	var bn, bo, aK, K, bp, bq, br, bs, L int64
	var bt float64
	n = 0
	w = 0
	aL = m.G0
	b = aL - 128
	m.G0 = b
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(aM-8)))
	bi = int64(*(*int8)(unsafe.Add(a, uint32(o+40))))
	bt = *(*float64)(unsafe.Add(a, uint32(o+16)))
	bj = *(*int64)(unsafe.Add(a, uint32(o+32)))
	bk = *(*int64)(unsafe.Add(a, uint32(o+24)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = 56
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + N | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(bk)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	*(*uint32)(unsafe.Add(a, uint32(b)+88)) = uint32(bj)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	ar = base.I64_trunc_sat_f64_s(bt)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	bl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	m.StepsLeft = d - 1
	aO = Fn8290(m, l0, b+72, b)
	a = m.M
	d = m.StepsLeft
	if aO == n {
		v = n
		goto b
	}
	f = b + 16
	r = b + 112
	as = *(*int64)(unsafe.Add(a, uint32(b)))
	at = 1000000000
	au = base.I64_div_s(as, at)
	H = as - au*at
	O = base.I32_wrap_i64(H)
	if H < 0 {
		goto g
	}
	x = O
h:
	P = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = P + x
	if base.B2i32(x < 0) == base.B2i32(s < P) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	m.G0 = b + 128
	m.StepsLeft = d
	return v
j:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	ab = 88
	ac = b + ab
	aT = m.G0
	c = aT - 128
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = h
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aU
	bn = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = h
	m.StepsLeft = d - 1
	aV = Fn8284(m, l0, ac, c+ab, c+48)
	a = m.M
	d = m.StepsLeft
	if aV == t {
		u = t
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if aW != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(c)+96))
	j = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	a0 = base.I32_rem_s(j, int32(100))
	if a0 != 0 {
		goto l
	}
	ad = 15
m:
	if ad&j != 0 {
		goto n
	}
	ae = 25534708
o:
	af = 4
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ<<2+ae-af)))
	ag = j - 1601
	ah = 400
	ai = base.I32_div_s(ag, ah)
	aj = j - 1901
	a2 = base.I32_div_s(aj, int32(-100))
	ak = j - 1969
	al = base.I32_div_s(ak, af)
	C = 31
	a3 = base.I32_rem_s(aj, int32(100))
	aK = 86400
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_s(aY+(j*365+a1+ai+a2+al)+(ag-ai*ah)>>(uint(C)%32)+int32(uint32(a3)>>(uint(C)%32))+(ak-al<<2)>>(uint(C)%32)-719051)*aK - aK
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K
	m.StepsLeft = d - 1
	D = Fn8281(m, l0, ac, c+32, c+8)
	a = m.M
	d = m.StepsLeft
	if D == 0 {
		u = D
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if a4 == 0 {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	bp = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	u = D
c:
	m.G0 = c + 128
	if u == 0 {
		v = n
		goto b
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	a6 = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(a6)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	m.StepsLeft = d - 1
	g = Fn6851(m, l0, 25542440, 8637760, r)
	a = m.M
	d = m.StepsLeft
	if g == am {
		v = n
		goto b
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(g+16))) = base.F64_convert_i64_s(bq)
	br = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	*(*int64)(unsafe.Add(a, uint32(g+24))) = br | -541165879296
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(b)+88)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs | -498216206336
	p = 2
	L = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(g+32))) = L
	if uint64(L) < 18446743571198377984 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(L)&-1048576)))
	if e == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if an != g {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(p) < uint32(k) {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ap = a8 + k
	if uint32(ap) < uint32(p) {
		goto d
	}
	E = 3
	F = ap
r:
	if uint32(p) < uint32(k) {
		goto s
	}
	G = k
t:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = G
	if uint32(E) < uint32(F) {
		goto u
	}
	aq = E
v:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = aq - G
w:
	be = int32(*(*int8)(unsafe.Add(a, uint32(b)+96)))
	*(*int64)(unsafe.Add(a, uint32(g+40))) = base.I64_extend_i32_u(be) | -539018395648
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bf-16))) = base.I64_extend_i32_u(g) | -498216206336
	v = 1
	goto b
e:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = O + 1000000000
	goto h
i:
	av = H>>63 + au
	aw = *(*int64)(unsafe.Add(a, uint32(r)))
	q = aw + av
	y = base.B2i32(av < 0) ^ base.B2i32(q < aw)
	if 1000000000 <= s {
		goto x
	}
	if y != 0 {
		goto e
	}
	az = q
	z = s
y:
	Q = 1000000
	A = base.I32_div_s(z, Q)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	R = z - A*Q
	S = 1000
	T = base.I32_div_s(R, S)
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = R - T*S
	J = 1000
	i = base.I64_extend_i32_s(A) + az*J
	aA = base.I64_div_s(i, J)
	l = 63
	aB = 60
	aC = base.I64_rem_s((i-aA*J)>>(uint(l)%64)+aA, aB)
	U = 60
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = base.I32_wrap_i64(aC>>(uint(l)%64))&U + base.I32_wrap_i64(aC)
	aD = 60000
	aE = base.I64_div_s(i, aD)
	aF = base.I64_rem_s((i-aE*aD)>>(uint(l)%64)+aE, aB)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = base.I32_wrap_i64(aF>>(uint(l)%64))&U + base.I32_wrap_i64(aF)
	aG = 3600000
	aH = base.I64_div_s(i, aG)
	aI = base.I64_rem_s((i-aH*aG)>>(uint(l)%64)+aH, int64(24))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = base.I32_wrap_i64(aI>>(uint(l)%64))&24 + base.I32_wrap_i64(aI)
	bm = base.I64_div_u_s(i+46387767571200000, int64(86400000))
	V = 3
	W = base.I32_wrap_i64(bm)<<2 | V
	X = 146097
	Y = base.I32_div_u_s(W, X)
	aJ = base.I64_extend_i32_u(W-Y*X|V) * 2939745
	B = base.I32_wrap_i64(aJ)
	aQ = base.B2i32(3598247879 < uint32(B))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y*100 + base.I32_wrap_i64(int64(uint64(aJ)>>32)) + aQ - 1468000
	aR = base.I32_div_u_s(B, int32(11758980))
	Z = aR*2141 + 132377
	if 3598247879 < uint32(B) {
		goto z
	}
	aa = 1
A:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = int32(uint32(Z)>>16) + aa
	aS = base.I32_div_u_s(Z&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aS + 1
	goto j
x:
	I = q + 1
	aP = base.B2i32(I < q)
	if y|aP != 0 {
		goto e
	}
	if I < q {
		goto B
	}
	ax = I
C:
	if y != 0 {
		goto D
	}
	ay = ax
E:
	az = ay
	z = s - 1000000000
	goto y
B:
	ax = 0
	goto C
D:
	ay = 1
	goto E
z:
	aa = -11
	goto A
p:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	bo = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	u = 1
	goto c
l:
	ad = 3
	goto m
n:
	ae = 25534656
	goto o
F:
	m.StepsLeft = d - 1
	Fn6691(m, 8579281)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto w
d:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if a9 != 1 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if ba != 0 {
		goto a
	}
	if an != 0 {
		goto G
	}
f:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = g
	bc = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bc) < uint32(bd) {
		goto a
	}
	m.StepsLeft = d - 1
	Fn3388(m, e, 21)
	a = m.M
	d = m.StepsLeft
	goto a
q:
	ao = 3
	if uint32(ao) < uint32(k) {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	E = ao
	F = a7 + k
	goto r
s:
	G = p
	goto t
u:
	aq = F
	goto v
G:
	m.StepsLeft = d - 1
	bb = Fn1126(m, e+160, e+188)
	a = m.M
	d = m.StepsLeft
	if bb == 0 {
		goto F
	}
	goto f
	goto f
}
func Fn8630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, R, x, y, i, l, z, h, A, d, S, e, B, T, f int32
	var n, j, g, o, p, q, U, V, C, D, r, s, t, W, X, E int32
	var F, u, v, G, Y, H, Z, aa, ab, I, J, K, L, N, w, ac int32
	var O, ad, P, ae, Q int32
	k = m.G0
	b = k + -64
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < R {
		goto l
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(y)
	i = k + -47
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	l = l1
	z = l2
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	A = 255
	if base.B2i32(10 <= uint32((h-48)&A))&base.B2i32(25 < uint32((h&-33-65)&A)) != 0 {
		goto n
	}
	d = k + -56
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = S + 2
	B = 0
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	if B < T {
		u = B
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e <= f {
		u = 1
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	j = n + 1
	g = e + f
	if base.B2i32(g <= e)|base.B2i32(g <= 0) != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	o = Fn1061(m, g)
	a = m.M
	c = m.StepsLeft
	if o == 0 {
		goto c
	}
	if n < 0 {
		goto d
	}
	if j < f {
		goto o
	}
	p = f
p:
	if p < g {
		goto q
	}
	q = g
r:
	if q == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, o, U, q)
d:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if V == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, C)
	a = m.M
	c = m.StepsLeft
e:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	v = D
f:
	if v != 0 {
		goto s
	}
t:
	I = 1
	J = z - I
	if J != 0 {
		l = l + I
		z = J
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ac)
	if N == i {
		goto v
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
h:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ae == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, Q)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return
l:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	goto b
n:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	goto h
a:
	v = u
	goto f
c:
	if e <= 0 {
		goto i
	}
	m.StepsLeft = c - 1
	r = Fn1061(m, e)
	a = m.M
	c = m.StepsLeft
	if r == 0 {
		goto i
	}
	if n < 0 {
		goto j
	}
	if j < f {
		goto w
	}
	s = f
x:
	if s < e {
		goto y
	}
	t = e
z:
	if t == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, r, W, t)
j:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if X == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, E)
	a = m.M
	c = m.StepsLeft
k:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	v = F
	goto f
o:
	p = j
	goto p
q:
	q = p
	goto r
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	u = 0
	goto a
w:
	s = j
	goto x
y:
	t = s
	goto z
s:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32((h-65)&255) < 26 {
		goto A
	}
	H = h
B:
	*(*uint8)(unsafe.Add(a, uint32(G+Y))) = uint8(H)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+aa))) = uint8(ab)
	goto t
A:
	H = h | 32
	goto B
u:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	goto h
v:
	O = l0 + 9
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	if w == 0 {
		goto g
	}
	base.MemoryCopy(m, O, i, w)
	goto g
}
func Fn8748(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, b, o, g, p, h, q, J, i, d, f, K, L, r, j, s int32
	var k, N, O, t, u, v, P, w, Q, l, n, x, y, e, R, z int32
	var A, B, S, C, T, D, E, U, V, W, F, X, G, Y, H int32
	_ = U
	I = m.G0
	b = I + -64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	p = g >> 5
	if g < 0 {
		goto d
	}
	h = p
e:
	q = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if i < q {
		goto f
	}
	d = i >> 5
g:
	f = h + d
	if base.B2i32(h < q) != base.B2i32(f < d) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	if f == 2147483647 {
		goto b
	}
	if f <= 28 {
		goto i
	}
	if 2147483636 < uint32(f) {
		goto b
	}
	r = (f<<1 + 23) & -16
	m.StepsLeft = c - 1
	j = Fn1061(m, r)
	a = m.M
	c = m.StepsLeft
	if j == 0 {
		goto b
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	k = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32(r-k) >> (uint(s) % 32))
c:
	if d == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i&2 != 0 {
		goto k
	}
	t = O
l:
	u = 0
	if u < d {
		goto m
	}
	v = u
n:
	m.StepsLeft = c - 1
	P = Fn8749(m, b, t, d>>31&d, v)
	a = m.M
	c = m.StepsLeft
	w = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = P
	n = w
	x = Q
	y = w >> 5
o:
	if n < 0 {
		goto p
	}
	e = y
q:
	if e != 0 {
		goto r
	}
	C = l
s:
	T = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(T)
	D = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	E = 0
	m.StepsLeft = c - 1
	U = Fn8750(m, l0, C, E)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if V&4 == E {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = W - 4
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	G = X - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = Y - 4
	if H == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, H)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = b - -64
	m.StepsLeft = c
	return
d:
	h = o
	goto e
f:
	d = J
	goto g
h:
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto a
b:
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto c
i:
	L = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(L)
	goto c
j:
	l = b
	n = g
	x = o
	y = p
	goto o
k:
	t = l1 + 6
	goto l
m:
	v = d
	goto n
p:
	e = x
	goto q
r:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if n&2 != 0 {
		goto t
	}
	z = R
u:
	A = 0
	if A < e {
		goto v
	}
	B = A
w:
	m.StepsLeft = c - 1
	S = Fn8749(m, l, z, e>>31&e, B)
	a = m.M
	c = m.StepsLeft
	C = S
	goto s
t:
	z = l2 + 6
	goto u
v:
	B = e
	goto w
}
func Fn8756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, c, g, H, h, I, i, l, j, k, n, J, o, p, q int32
	var r, s, t, u, d, e, v, K, w, L, x, N, y, O, f, P int32
	var Q, R, S, z, A, B, T, U, V, C, W, D, X, E, Y int32
	F = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	if l1 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return l0
c:
	if l2 < 0 {
		goto e
	}
	c = l2
f:
	g = 0
	m.StepsLeft = b - 1
	H = Fn8754(m, l0, c, c, g, g, g)
	a = m.M
	b = m.StepsLeft
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if H != 0 {
		goto g
	}
	if h&4 == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = V - 4
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	D = W - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = X - 4
	if E == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
a:
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(Y)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto d
e:
	m.StepsLeft = b - 1
	G = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	c = G
	goto f
g:
	if 0 < c {
		goto h
	}
	B = h
i:
	T = B&31 | c<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(T)
	m.StepsLeft = b
	return l0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	U = A | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(U)
	m.StepsLeft = b
	return l0
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h&2 != 0 {
		goto k
	}
	i = I
l:
	l = c & 7
	if l == 0 {
		goto m
	}
	j = l1
	k = i
	n = l
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(J)
	o = k + 2
	p = 1
	q = j + p
	r = n - p
	if r != 0 {
		j = q
		k = o
		n = r
		goto n
	}
	s = q
	t = o
	u = c & -8
o:
	if 8 <= uint32(c) {
		goto p
	}
b:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if 1023 < uint32(c) {
		goto j
	}
	B = A
	goto i
k:
	i = l0 + 6
	goto l
m:
	s = l1
	t = i
	u = c
	goto o
p:
	d = s
	e = t
	v = u + 8
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(K)
	w = 2
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	*(*uint16)(unsafe.Add(a, uint32(e+w))) = uint16(L)
	x = 4
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d+w))))
	*(*uint16)(unsafe.Add(a, uint32(e+x))) = uint16(N)
	y = 6
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	*(*uint16)(unsafe.Add(a, uint32(e+y))) = uint16(O)
	f = 8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d+x))))
	*(*uint16)(unsafe.Add(a, uint32(e+f))) = uint16(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	*(*uint16)(unsafe.Add(a, uint32(e+10))) = uint16(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d+y))))
	*(*uint16)(unsafe.Add(a, uint32(e+12))) = uint16(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	*(*uint16)(unsafe.Add(a, uint32(e+14))) = uint16(S)
	z = v - f
	if f < z {
		d = d + f
		e = e + 16
		v = z
		goto q
	}
	goto b
	goto b
}
func Fn8889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, K, e, f, L, t, N, O, P, Q, k, p, u, R, S, c int32
	var g, v, q, T, w, U, V, W, X, r, Y, d, h, l, n, Z int32
	var x, aa, y, ab, z, ac, A, B, ad, ae, C, af, D, ag, E, ah int32
	var ai, F, aj, G, ak, H, s, I, al, j, J, i int32
	o = 0
	K = m.G0
	e = K - 32
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f&-2 == 8 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < Q {
		i = o
		goto a
	}
	if l1 == 0 {
		goto j
	}
	if 0 <= l2 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	i = o
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return i
i:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = e + 16
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+40))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32, int32, int32))(m, t, l0, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	P = Fn8888(m, L, t, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	i = P
	goto a
m:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f&-268435456 == 1610612736 {
		goto n
	}
	if 268435455 < uint32(f) {
		goto o
	}
	if f != 0 {
		goto p
	}
	r = 25856192
q:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	d = Y
	h = r + 4
b:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if l&16 == 0 {
		goto r
	}
c:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	i = 1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	i = 1
	goto a
k:
	if l2 != 0 {
		goto m
	}
	goto g
j:
	if l2 != 0 {
		goto l
	}
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
	i = o
	goto a
n:
	p = f & 268435455
	u = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if p < u {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = S + (p-u)<<1
t:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if g&64512 != 56320 {
		goto u
	}
	if uint32(g) <= 57326 {
		goto v
	}
	if uint32(g) <= 57342 {
		goto w
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	d = V | W<<16
	h = c + 6
	goto b
s:
	R = *(*int32)(unsafe.Add(a, uint32(k)+24))
	c = R + p<<1
	goto t
u:
	if g != 0 {
		goto x
	}
	w = c
y:
	d = (w - c) >> 1
	h = c
	goto b
x:
	v = c
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = v + 2
	T = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if T != 0 {
		v = q
		goto z
	}
	w = q
	goto y
v:
	d = g & 1023
	h = c + 2
	goto b
w:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	d = U | g<<16 + 537985024
	h = c + 4
	goto b
p:
	X = *(*int32)(unsafe.Add(a, uint32(k)+4))
	r = X + f<<2
	goto q
r:
	n = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if n == 0 {
		goto A
	}
	A = -1
	B = base.B2i32(d == A)
	if B&0|base.B2i32(d < A) == 0 {
		goto B
	}
C:
	if l&4 == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = ae - 4
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	D = af - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = ag - 4
	if E == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
d:
	ah = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(ah)
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
	goto c
A:
	if l&4 == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = Z - 4
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aa - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = ab - 4
	if z == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
e:
	ac = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(ac)
	goto c
h:
	if l&4 == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = ai - 4
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aj - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = ak - 4
	if H == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
f:
	if d == -1 {
		goto D
	}
	j = d
E:
	if j <= 1023 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	J = 65512
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = n
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = j + 1
	goto c
B:
	if B|0 != 0 {
		goto h
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(n+d<<1))))
	if ad == 0 {
		goto h
	}
	goto C
D:
	s = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = s + 2
	al = int32(*(*uint16)(unsafe.Add(a, uint32(n+s))))
	if al != 0 {
		s = I
		goto H
	}
	j = (I - 2) >> 1
	goto E
F:
	J = j<<5 | 8
	goto G
}
func Fn9068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, D, c, E, F, p, d, i, f, G, s, q, j, H, t, u int32
	var v, k, l, n, I, w, o, J, x, y, z, g, K, L, A, B int32
	var r, C, N, h int32
	e = 0
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e < E {
		h = e
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+76)))
	if p < 0 {
		goto d
	}
	d = p >> 5
e:
	i = d & (d >> 31)
	f = d - i
	if 20 < f {
		h = e
		goto a
	}
	if f <= 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if p&2 != 0 {
		goto f
	}
	s = G
g:
	q = i<<1 + s
	if f&1 != 0 {
		goto h
	}
	u = q
	v = c
i:
	if i+1 == d {
		goto c
	}
	k = u
	l = v
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if uint32(n) <= 127 {
		goto k
	}
l:
	w = 0
m:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(w)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	if uint32(o) <= 127 {
		goto n
	}
o:
	x = 0
p:
	y = l + 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(x)
	if c+d+(i^-1) != y {
		k = k + 4
		l = l + 2
		goto j
	}
c:
	if 19 < uint32(f) {
		h = e
		goto a
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(z)
	m.StepsLeft = b - 1
	g = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if g == z {
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 25863168
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch K {
	case 0:
		r = 8637602
		goto b
	case 1:
		goto q
	case 2:
		goto r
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
	m.G0 = c + 32
	m.StepsLeft = b
	return h
d:
	d = F
	goto e
f:
	s = l0 + 78
	goto g
h:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if uint32(j) <= 127 {
		goto s
	}
t:
	t = 0
u:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(t)
	u = q + 2
	v = c | 1
	goto i
s:
	H = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[84])))
	if int32(uint32(H)>>(uint(j)%32))&1 != 0 {
		t = j
		goto u
	}
	goto t
k:
	I = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>3)&8188)+uint32(_consts[84])))
	if int32(uint32(I)>>(uint(n)%32))&1 != 0 {
		w = n
		goto m
	}
	goto l
n:
	J = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>3)&8188)+uint32(_consts[84])))
	if int32(uint32(J)>>(uint(o)%32))&1 != 0 {
		x = o
		goto p
	}
	goto o
b:
	C = 0
	m.StepsLeft = b - 1
	N = Fn8848(m, C, c, r, C, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	h = g
	goto a
q:
	r = l1 + 19
	goto b
r:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	A = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if A != 0 {
		goto v
	}
	B = 8637602
w:
	r = B
	goto b
v:
	B = A
	goto w
}
func Fn9277(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, J, b, K, f, j, d, L, e, k, g, s, N, t, O, P int32
	var l, Q, R, S, T, U, u, v, V, W, X, Y, w, Z, aa, ab int32
	var ac, ad, x, y, n, z, A, B, C, D, o, p, E, ae, F, q int32
	var G, r, af, H, ag, I, ah, h int32
	var ai int64
	_, _ = Q, T
	i = 0
	J = m.G0
	b = J - 352
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = i
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(i)
	f = 25869124
	j = m.G0
	d = j + -64
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < L {
		goto a
	}
	m.StepsLeft = c - 1
	e = Fn1018(m, f)
	a = m.M
	c = m.StepsLeft
	if e <= 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	s = k + g
	if s == f {
		goto g
	}
	if base.B2i32(uint32(f) < uint32(k))|base.B2i32(uint32(s) <= uint32(f)) != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e < P-g {
		goto d
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j + -47
	m.StepsLeft = c - 1
	Q = Fn8440(m, j+-56, f, e, l2)
	a = m.M
	c = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = c - 1
	T = Fn8440(m, l1, R, S, l2)
	a = m.M
	c = m.StepsLeft
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if U == l {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, u)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = d - -64
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ab {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch ac {
	case 0:
		n = 8637602
		goto c
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	m.StepsLeft = c - 1
	Fn10871(m, 8630079)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if !(N-g <= e) {
		t = e + g
		*(*int32)(unsafe.Add(a, uint32(l1)+52)) = t
		O = 0
		*(*uint8)(unsafe.Add(a, uint32(t+k))) = uint8(O)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto a
d:
	v = 0
	m.StepsLeft = c - 1
	V = Fn8438(m, l1, e+g+1, v, l2)
	a = m.M
	c = m.StepsLeft
	if V == v {
		goto a
	}
	if e != 0 {
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	w = Y + e
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = w
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+w))) = uint8(aa)
	goto a
j:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	base.MemoryCopy(m, W+X, f, e)
	goto k
b:
	m.G0 = b + 352
	m.StepsLeft = c
	return
c:
	z = b - -64
	A = 25869153
	B = b + 332
	m.StepsLeft = c - 1
	Fn8865(m, z, A, A, n, B)
	a = m.M
	c = m.StepsLeft
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+321)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if D <= C {
		goto l
	}
	h = D
m:
	if base.B2i32(h == 2)|base.B2i32(h <= 0) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	goto b
h:
	n = l0 + 19
	goto c
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if x != 0 {
		goto n
	}
	y = 8637602
o:
	n = y
	goto c
n:
	y = x
	goto o
l:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(o)
	p = b + 17
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 25543276
	E = 8
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = b + E
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 25869153
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	m.StepsLeft = c - 1
	Fn8629(m, z, b, b+336, B)
	a = m.M
	c = m.StepsLeft
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ae == o {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, F)
	a = m.M
	c = m.StepsLeft
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(G)
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != r {
		goto p
	}
	H = l1 + 9
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	if q != 0 {
		goto q
	}
r:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = ag
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	if G == I {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, r)
	a = m.M
	c = m.StepsLeft
f:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+332))
	h = ah
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = af
	goto f
q:
	base.MemoryCopy(m, H, p, q)
	goto r
}
func Fn9283(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, v, w, o, l, R, p, e, S, q, T, x, y, U, h, z int32
	var f, A, n, V, r, c, W, i, X, B, d, Y, s, C, D, Z int32
	var E, aa, F, G, ab, H, ac, t, g, ad, I, J, K, ae, L, N int32
	var af, O, P, ag, j, Q, u int32
	_, _, _, _, _ = U, ab, ae, af, ag
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if v&1 != 0 {
		goto e
	}
	w = v & 30
f:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(w)
	o = l0 + 4
	l = o + k<<6
	R = *(*int32)(unsafe.Add(a, uint32(l)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if p < 0 {
		goto g
	}
	e = p >> 5
h:
	if e == 0 {
		h = k
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if p&2 != 0 {
		goto i
	}
	q = S
j:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if T != 39 {
		h = k
		goto b
	}
	x = 0
	if x < e {
		goto k
	}
	y = x
l:
	m.StepsLeft = b - 1
	U = Fn8749(m, l1, q, e>>31&e, y)
	a = m.M
	b = m.StepsLeft
	h = k + 1
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+3204))
	if z <= h {
		u = h
		goto c
	}
	f = h
	A = z
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = o + f<<6
	V = *(*int32)(unsafe.Add(a, uint32(n)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if r < 0 {
		goto n
	}
	c = r >> 5
o:
	if c != 0 {
		goto p
	}
q:
	j = f + 1
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+3204))
	if j < Q {
		f = j
		A = Q
		goto m
	}
	u = j
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	m.StepsLeft = b
	return
e:
	w = 2
	goto f
g:
	e = R
	goto h
i:
	q = l + 6
	goto j
k:
	y = e
	goto l
a:
	O = 0
	if O < c {
		goto r
	}
	P = O
s:
	m.StepsLeft = b - 1
	ag = Fn8749(m, l1, i, c>>31&c, P)
	a = m.M
	b = m.StepsLeft
	u = f
	goto c
n:
	c = V
	goto o
p:
	W = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if r&2 != 0 {
		goto t
	}
	i = W
u:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if X == 39 {
		goto v
	}
	L = 0
	if L < c {
		goto w
	}
	N = L
x:
	m.StepsLeft = b - 1
	af = Fn8749(m, l1, i, c>>31&c, N)
	a = m.M
	b = m.StepsLeft
	goto q
t:
	i = n + 6
	goto u
v:
	B = f + 1
	if A <= B {
		goto a
	}
	d = o + B<<6
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if s < 0 {
		goto y
	}
	C = s >> 5
z:
	if C == 0 {
		goto a
	}
	D = d + 6
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s&2 != 0 {
		goto A
	}
	E = Z
B:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if aa != 39 {
		goto a
	}
	F = 0
	if F < c {
		goto C
	}
	G = F
D:
	m.StepsLeft = b - 1
	ab = Fn8749(m, l1, i, c>>31&c, G)
	a = m.M
	b = m.StepsLeft
	H = f + 2
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if t < 0 {
		goto E
	}
	g = t >> 5
F:
	if g == 0 {
		j = H
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if t&2 != 0 {
		goto G
	}
	I = ad
H:
	J = 0
	if J < g {
		goto I
	}
	K = J
J:
	m.StepsLeft = b - 1
	ae = Fn8749(m, l1, I, g>>31&g, K)
	a = m.M
	b = m.StepsLeft
	j = H
	goto d
y:
	C = Y
	goto z
A:
	E = D
	goto B
C:
	G = c
	goto D
E:
	g = ac
	goto F
G:
	I = D
	goto H
I:
	K = g
	goto J
w:
	N = c
	goto x
r:
	P = c
	goto s
}
func Fn9394(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, V, w, W, e, x, X, Y, c, n, o, y, p, q, i, z int32
	var r, Z, aa, j, ab, A, B, C, D, ac, ad, s, ae, d, af, E int32
	var ag, f, F, k, ah, G, t int32
	var H, I, J, ai, aj, u, K, L, g, l, N, O, P, Q, R, S int64
	var T, U, h int64
	_ = ad
	v = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = 5345
	*(*int32)(unsafe.Add(a, _consts[86])) = 1363
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v < V {
		t = v
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[87]))
	if w != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = 5111
	m.StepsLeft = b - 1
	e = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = 0
j:
	B = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = B
	m.StepsLeft = b
	return B
a:
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	D = Fn8593(m, C, l0)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac <= 0 {
		goto k
	}
l:
	t = 0
	goto a
h:
	W = *(*int32)(unsafe.Add(a, uint32(w)+4))
	C = W
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25866080
	x = 0
	X = 3
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Y <= x {
		goto m
	}
n:
	j = 0
d:
	*(*int32)(unsafe.Add(a, _consts[87])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ab <= 0 {
		C = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 25866080
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A != 0 {
		goto o
	}
p:
	if e != 25542640 {
		goto q
	}
r:
	goto j
m:
	m.StepsLeft = b - 1
	c = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4746
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5112
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1056964608
	n = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	o = n * 12
	if o == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	p = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p == 0 {
		goto u
	}
	q = p
v:
	i = q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 0
	z = i + 12
	if uint32(z) < uint32(o+q) {
		i = z
		goto w
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(n), float32(0.5)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r < aa {
		goto e
	}
	j = c
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	j = 0
	goto d
e:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto n
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto e
t:
	y = 25542640
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	q = y
	goto v
o:
	m.StepsLeft = b - 1
	Fn8591(m, A)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto r
k:
	if D != 0 {
		t = D
		goto a
	}
	H = base.I64_extend_i32_s(l0)
	I = H * 235
	J = 19
	ai = base.I64_div_u_s(I-234, J)
	aj = base.I64_div_u_s(233-I, J)
	if 0 < l0 {
		goto x
	}
	u = aj ^ -1
y:
	K = u*13753 + 12084
	L = base.I64_div_s(K, int64(25920))
	g = L + u*29
	l = base.I64_rem_s(g, int64(7))
	if base.B2i32(6 < uint64(l))|base.B2i32(int64(1)<<(uint(l)%64)&84 == 0) == 0 {
		goto z
	}
	N = K - L*25920
	if base.B2i32(l != 1)|base.B2i32(N < 16405) == 0 {
		goto A
	}
	if base.B2i32(l != 0)|base.B2i32(N < 23270) != 0 {
		h = g
		goto b
	}
	S = 12
	T = base.I64_rem_s(base.I64_extend_i32_s(l0-1)*S+17, int64(19))
	if T < 0 {
		goto B
	}
	U = S
C:
	h = g + base.I64_extend_i32_u(base.B2i32(U <= T))
b:
	if uint64(h+2147483648) <= 4294967295 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto l
x:
	u = ai
	goto y
z:
	h = g + 1
	goto b
A:
	O = 12
	P = base.I64_rem_s(H*O+17, int64(19))
	if P < 0 {
		goto E
	}
	Q = O
F:
	if P < Q {
		goto G
	}
	R = g
H:
	h = R
	goto b
E:
	Q = -7
	goto F
G:
	R = g + 2
	goto H
B:
	U = -7
	goto C
D:
	ad = 25956752
	s = base.I32_wrap_i64(h)
	ae = m.G0
	d = ae - 32
	m.G0 = d
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < af {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[87]))
	if E != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = 5111
	*(*int32)(unsafe.Add(a, _consts[86])) = 1363
	m.StepsLeft = b - 1
	f = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = 0
K:
	*(*int32)(unsafe.Add(a, _consts[87])) = 0
f:
	m.G0 = d + 32
	m.StepsLeft = b
	return s
g:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	m.StepsLeft = b - 1
	Fn8594(m, d+28, G, d+16, d+12, 0, l1)
	a = m.M
	b = m.StepsLeft
	goto f
I:
	ag = *(*int32)(unsafe.Add(a, uint32(E)+4))
	G = ag
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25866080
	F = 0
	m.StepsLeft = b - 1
	k = Fn8588(m, 5112, 4746, F, 3, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[87])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ah <= F {
		G = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 25866080
	if k != 0 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	m.StepsLeft = b - 1
	Fn8591(m, k)
	a = m.M
	b = m.StepsLeft
	goto M
}
func Fn9454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, f, ag, g, c int32
	d = 0
	if 4294966995 <= uint32(l1-1601) {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < af {
		c = d
		goto a
	}
	f = 11
	ag = base.I32_rem_s(l1*f+14, int32(30))
	if ag < f {
		goto c
	}
	g = 354
d:
	c = g
a:
	m.StepsLeft = b
	return c
b:
	e = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+164))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, e, l2)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e < k {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+164))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 1, l2)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < p {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+164))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 2, l2)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < t {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+164))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 3, l2)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < x {
		c = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+164))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 4, l2)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < B {
		c = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+164))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 5, l2)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < F {
		c = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+164))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 6, l2)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < J {
		c = d
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+164))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 7, l2)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < O {
		c = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+164))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 8, l2)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < S {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+164))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 9, l2)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < W {
		c = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+164))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 10, l2)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aa {
		c = d
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+164))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 11, l2)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ae {
		c = d
		goto a
	}
	m.StepsLeft = b
	return j + o + s + w + A + E + I + N + R + V + Z + ad
c:
	g = 355
	goto d
}
func Fn9523(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, s, t, e, u, v, P, Q, w, R, S, l, x, y, z, n int64
	var o, A, B, T, C, D, E, F int64
	var d, c, f, p, U, G, H, I, i, j, V, J, g, K, q, r int32
	var L, N, W, X, k, Y, Z, O, aa, ab, ac int32
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c <= 16 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c <= g {
		goto e
	}
	K = c << 1
	m.StepsLeft = b - 1
	q = Fn1061(m, K)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != 0 {
		goto f
	}
g:
	L = c - g
	if L != 0 {
		goto h
	}
i:
	if r != 25542640 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = q
	N = K
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = N
e:
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X <= 0 {
		goto a
	}
	k = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k+d+9))))
	*(*uint8)(unsafe.Add(a, uint32(Y+k))) = uint8(Z)
	O = k + 1
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if O < aa {
		k = O
		goto m
	}
a:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac
	m.StepsLeft = b
	return
c:
	if c <= 0 {
		goto n
	}
	s = base.I64_extend_i32_u(c)
	t = s & 3
	if 4 <= uint32(c) {
		goto o
	}
	z = h
	n = h
p:
	p = base.I32_wrap_i64(n) + d + 9
	o = n << 2
	A = z
	B = t
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int64(*(*uint8)(unsafe.Add(a, uint32(p))))
	C = T<<(uint(o)%64) | A
	D = B - 1
	if D != 0 {
		p = p + 1
		o = o + 4
		A = C
		B = D
		goto q
	}
	E = C
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = E
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto a
o:
	f = d + 12
	e = 0
	u = h
	v = h
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int64(*(*uint8)(unsafe.Add(a, uint32(f-3))))
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(f-2))))
	w = 4
	R = int64(*(*uint8)(unsafe.Add(a, uint32(f-1))))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	l = P<<(uint(e)%64) | u | Q<<(uint(e+w)%64) | R<<(uint(e+8)%64) | S<<(uint(e+12)%64)
	x = v + w
	y = e + 16
	if s<<2&8589934576 != y {
		f = f + 4
		e = y
		u = l
		v = x
		goto s
	}
	if t == 0 {
		E = l
		goto r
	}
	z = l
	n = x
	goto p
d:
	G = 1
	F = base.I64_extend_i32_u(G) * base.I64_extend_i32_u(c)
	H = base.I32_wrap_i64(F)
	if uint32(G|c) < 65536 {
		i = H
		goto t
	}
	if base.I32_wrap_i64(int64(uint64(F)>>32)) != 0 {
		goto u
	}
	I = H
v:
	i = I
t:
	m.StepsLeft = b - 1
	j = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j-4))))
	J = 0
	if base.B2i32(V&3 == J)|base.B2i32(i == J) != 0 {
		goto b
	}
	base.MemoryFill(m, j, int32(0), i)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = j
	N = c
	goto l
u:
	I = -1
	goto v
f:
	base.MemoryCopy(m, q, r, g)
	goto g
h:
	base.MemoryFill(m, g+q, int32(0), L)
	goto i
j:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn9526(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	c := m.M
	var g, h, l, t, Y, n, u, Z, v, o, w, aa, x, y, z, A int64
	var B, C, D, E, p, F, G, H, I, J, K, e, L int64
	var i, ab, ac, f, a, ad, q, N, O, P, d, Q, R, S, r, T int32
	var U, V, s, W, j, k, X, ae int32
	g = 0
	i = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(c, uint32(l0)+44))
	f = ab + ac
	a = i + f - 1
	if a < 0 {
		e = g
		goto a
	}
	h = *(*int64)(unsafe.Add(c, uint32(l0)+48))
	ad = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if ad == 1 {
		goto d
	}
	l = base.I64_extend_i32_u(a)
	if a != 0 {
		goto e
	}
	I = g
	J = l
f:
	X = base.I32_wrap_i64(J) - f
	if uint32(X) <= 15 {
		goto g
	}
	K = 0
h:
	e = I*10 + K
a:
	ae = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+16)))
	if ae&1 != 0 {
		goto i
	}
	L = e
j:
	m.StepsLeft = b
	return L
e:
	y = 1
	z = l + y
	W = 2
	j = a - f
	k = a<<(uint(W)%32) - f<<(uint(W)%32)
	A = 0
	B = l
	C = z & 4294967294
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) <= 15 {
		goto l
	}
	D = 0
m:
	if uint32(j-1) <= 15 {
		goto n
	}
	E = 0
o:
	p = (A*10+D)*10 + E
	F = 2
	G = B - F
	H = C - F
	if base.B2i32(H == 0) == 0 {
		j = j - 2
		k = k - 8
		A = p
		B = G
		C = H
		goto k
	}
	if z&y == 0 {
		e = p
		goto a
	}
	I = p
	J = G
	goto f
b:
	s = V - f
	if base.B2i32(s < 0)|base.B2i32(i <= s) != 0 {
		goto p
	}
	aa = int64(*(*int8)(unsafe.Add(c, uint32(s+q))))
	x = aa
q:
	e = x + w*10
	goto a
r:
	N = 1
	O = a + N
	P = a
	d = f ^ -1 + a
	Q = O & -2
	t = g
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = d + 1
	if R < 0 {
		n = 0
		goto c
	}
	if i <= R {
		n = 0
		goto c
	}
	Y = int64(*(*int8)(unsafe.Add(c, uint32(d+q+1))))
	n = Y
c:
	u = 10
	S = 0
	if base.B2i32(d < S)|base.B2i32(i <= d) == S {
		goto t
	}
	v = 0
u:
	r = 2
	T = P - r
	o = v + (n+t*u)*u
	U = Q - r
	if U != 0 {
		P = T
		d = d - r
		Q = U
		t = o
		goto s
	}
	if O&N == 0 {
		e = o
		goto a
	}
	V = T
	w = o
	goto b
d:
	q = base.I32_wrap_i64(h)
	if a != 0 {
		goto r
	}
	V = a
	w = g
	goto b
t:
	Z = int64(*(*int8)(unsafe.Add(c, uint32(d+q))))
	v = Z
	goto u
p:
	x = 0
	goto q
l:
	D = int64(uint64(h)>>(uint(base.I64_extend_i32_u(k))%64)) & 15
	goto m
n:
	E = int64(uint64(h)>>(uint(base.I64_extend_i32_u(k-4))%64)) & 15
	goto o
g:
	K = int64(uint64(h)>>(uint(base.I64_extend_i32_u(X<<2))%64)) & 15
	goto h
i:
	L = 0 - e
	goto j
}
func Fn9531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, s, t, e, u, L, v, N, j, k, w, l, O, x, y int64
	var z, f, P, A, B, C, g, h, Q, D, c, E, n, o, F, G int32
	var p, H, d, q, R, S, I, T, U, V, W, J, K, r, X, Y int32
	var Z int32
	i = 0
	if l2 <= 16 {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l2 <= c {
		goto e
	}
	E = l2 << 1
	m.StepsLeft = b - 1
	n = Fn1061(m, E)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c != 0 {
		goto f
	}
g:
	F = l2 - c
	if F != 0 {
		goto h
	}
i:
	if o != 25542640 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = n
	G = E
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = G
e:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(p)
	H = l1 + l2
	d = 0
	q = H - p
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	I = 48
	T = S - I
	*(*uint8)(unsafe.Add(a, uint32(R+d))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(H+(d^-2)))))
	W = V - I
	*(*uint8)(unsafe.Add(a, uint32(U+d+1))) = uint8(W)
	J = 2
	K = q - J
	r = d + J
	if l2&2147483646 != r {
		d = r
		q = K
		goto m
	}
	if l2&p == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	Z = Y - 48
	*(*uint8)(unsafe.Add(a, uint32(X+r))) = uint8(Z)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3 - l2
	m.StepsLeft = b
	return
c:
	if l2 <= 0 {
		goto n
	}
	z = l1 + l2
	if l2 != 1 {
		goto o
	}
	w = i
	l = i
p:
	O = int64(*(*int8)(unsafe.Add(a, uint32(z+(base.I32_wrap_i64(l)^-1)))))
	x = (O-48)<<(uint(l<<2)%64) | w
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = x
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto a
o:
	s = base.I64_extend_i32_u(l2)
	f = z - 2
	t = 0
	e = 4
	u = i
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int64(*(*int8)(unsafe.Add(a, uint32(f+1))))
	v = 48
	N = int64(*(*int8)(unsafe.Add(a, uint32(f))))
	j = (L-v)<<(uint(e-4)%64) | t | (N-v)<<(uint(e)%64)
	k = u + 2
	if s&2147483646 != k {
		f = f - 2
		t = j
		e = e + 8
		u = k
		goto r
	}
	if s&1 == 0 {
		x = j
		goto q
	}
	w = j
	l = k
	goto p
d:
	A = 1
	y = base.I64_extend_i32_u(A) * base.I64_extend_i32_u(l2)
	B = base.I32_wrap_i64(y)
	if uint32(A|l2) < 65536 {
		g = B
		goto s
	}
	if base.I32_wrap_i64(int64(uint64(y)>>32)) != 0 {
		goto t
	}
	C = B
u:
	g = C
s:
	m.StepsLeft = b - 1
	h = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	D = 0
	if base.B2i32(Q&3 == D)|base.B2i32(g == D) != 0 {
		goto b
	}
	base.MemoryFill(m, h, int32(0), g)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h
	G = l2
	goto l
t:
	C = -1
	goto u
f:
	base.MemoryCopy(m, n, o, c)
	goto g
h:
	base.MemoryFill(m, c+n, int32(0), F)
	goto i
j:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn9541(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, D, h, i, c, p, E, F, q, G, H, af, r, I, ag, s int32
	var J, ah, K, ai, aj, ak, L, j, k, d, t, N, O, u, P, Q int32
	var al, v, R, am, w, S, an, T, ao, ap, aq, U, ar, as, x, at int32
	var au, V, W, av, aw, l, ax, X, ay, az, Y, y, Z, aA, aB, aC int32
	var z, A, aD, aE, aF, aG, aa, e, f, n, g, aH, o, B, ab, C int32
	var ac, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, ad int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ae
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aR
	D = 16
	h = l0 + D
	i = l1 + D
	if h != i {
		goto l
	}
m:
	L = 28
	j = l0 + L
	k = l1 + L
	if j != k {
		goto n
	}
o:
	U = 40
	base.MemoryCopy(m, l0+U, l1+U, int32(69))
	ar = base.B2i32(l0 == l1)
	if l0 == l1 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	switch as - 1 {
	case 0, 1:
		goto p
	default:
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = V
	W = 1
	if uint32(W) < uint32(V-W) {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = av
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = 0
c:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = aT
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aw
	l = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if l == 0 {
		goto e
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ax == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if X == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
f:
	if l == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
e:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = az
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = Y
	if ar == Y {
		goto q
	}
r:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aG
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+172))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = aU
	aa = 184
	e = l0 + aa
	f = l1 + aa
	if e == f {
		goto a
	}
	ad = 188
	n = l1 + ad
	g = l0 + ad
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aH != 2 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if o == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ab = 0
	if base.B2i32(B == ab)|base.B2i32(B == 25542640) == ab {
		goto s
	}
t:
	C = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ac = 0
	if base.B2i32(C == ac)|base.B2i32(C == 25542640) == ac {
		goto u
	}
v:
	if o == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
b:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch aJ {
	case 0:
		goto a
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
l:
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if c == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+52))
	E = 0
	if base.B2i32(p == E)|base.B2i32(p == 25542640) == E {
		goto y
	}
z:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < F {
		goto A
	}
B:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ah == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
h:
	if c == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
g:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(aj)
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(ak)
	goto m
y:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	q = 0
	G = F
	H = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(af+q)))
	I = 0
	if base.B2i32(r == I)|base.B2i32(r == 25542640) == I {
		goto D
	}
	s = G
E:
	J = H + 1
	if J < s {
		q = q + 4
		G = s
		H = J
		goto C
	}
	goto B
D:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = ag
	goto E
n:
	d = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if d == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+52))
	N = 0
	if base.B2i32(t == N)|base.B2i32(t == 25542640) == N {
		goto F
	}
G:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < O {
		goto H
	}
I:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if an == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if T == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
j:
	if d == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
i:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k)+10)))
	*(*uint8)(unsafe.Add(a, uint32(j)+10)) = uint8(ap)
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(k)+8)))
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(aq)
	goto o
F:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	u = 0
	P = O
	Q = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(al+u)))
	R = 0
	if base.B2i32(v == R)|base.B2i32(v == 25542640) == R {
		goto K
	}
	w = P
L:
	S = Q + 1
	if S < w {
		u = u + 4
		P = w
		Q = S
		goto J
	}
	goto I
K:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = am
	goto L
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if x == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	goto d
q:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	Z = 0
	if base.B2i32(y == Z)|base.B2i32(y == 25542640) == Z {
		goto M
	}
N:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = aA
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+152)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = aC
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+148)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if base.B2i32(A == z)|base.B2i32(A == 25542640) == z {
		goto O
	}
P:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aD
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+164)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+164)) = uint16(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = aF
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = 0
	goto r
M:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto P
k:
	m.StepsLeft = b
	return
a:
	goto k
s:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	aW = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aZ
	goto a
x:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aL = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aK
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(f)+13))
	*(*int32)(unsafe.Add(a, uint32(e)+13)) = aN
	aV = *(*int64)(unsafe.Add(a, uint32(f)+5))
	*(*int64)(unsafe.Add(a, uint32(e)+5)) = aV
	aO = *(*int32)(unsafe.Add(a, uint32(f)+17))
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = aO
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+21)))
	*(*uint16)(unsafe.Add(a, uint32(e)+21)) = uint16(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+23))
	*(*int32)(unsafe.Add(a, uint32(e)+23)) = aQ
	goto k
}
func Fn9603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, A, d, B, C, D, o, p, q, r, s, E, l, t, u, v int32
	var h, F, e, g, i, j, n, f, w, k, x, y, G, z int32
	c = l1
	A = m.G0
	d = A - 16
	m.G0 = d
	if uint32(c) <= 64 {
		goto d
	}
	if 16777216 <= uint32(c) {
		goto e
	}
	if uint32(c) <= 6911 {
		goto f
	}
	p = int32(uint32(c) >> 16)
	if uint32(c) <= 1179647 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(p)
	q = 126
	r = d + 13
	s = 3
h:
	E = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(E)
	l = s
	t = q
i:
	*(*uint8)(unsafe.Add(a, uint32(d+11+l))) = uint8(c)
	u = 1
	v = t << (uint(u) % 32)
	h = l + u
j:
	F = v | l2
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(F)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = g + h
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i <= j {
		goto k
	}
	n = j
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = n << 1
	if f <= i {
		n = f
		goto l
	}
	if n == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	w = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		k = w
		goto b
	}
	if e != 25542640 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
a:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = G
p:
	m.G0 = d + 16
	m.StepsLeft = b
	return z
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+60))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, c<<1+32|l2)
	a = m.M
	b = m.StepsLeft
	z = D
	goto p
e:
	o = 16711935
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_rotr(c, int32(24))&o | base.I32_rotr(c&o, int32(8))
	v = 254
	h = 5
	goto j
f:
	l = 1
	t = int32(uint32(c)>>8) + 81
	goto i
g:
	q = p + 108
	r = d + 12
	s = 2
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	if h == 0 {
		goto a
	}
	base.MemoryCopy(m, y+(x-i), d+11, h)
	goto a
k:
	x = j
	y = e
	goto c
b:
	if g != 0 {
		goto q
	}
r:
	if e != 25542640 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	x = f
	y = k
	goto c
m:
	k = 25542640
	goto b
n:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto o
q:
	base.MemoryCopy(m, k+(f-g), e+(j-g), g)
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto t
}
func Fn9752(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, T, U, l, f, V, n, u, g, v, w, x, y, W, z, o int32
	var A, h, p, B, X, Y, C, D, E, F, d, Z, aa, q, i, ab int32
	var r, G, j, H, I, J, K, ac, L, s, N, k, t, O, ad, ae int32
	var P, Q, R, S, e int32
	c = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if U != 0 {
		goto e
	}
	l = l0 + 8
f:
	if l == 0 {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if f < -1 {
		d = c
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	n = l + V<<1
	if f < 0 {
		goto g
	}
	if f == 0 {
		d = c
		goto a
	}
	h = n
	p = f
	B = c
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 1 {
		goto c
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if X&-1024 != 55296 {
		goto c
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if Y&64512 != 56320 {
		goto c
	}
	C = 4
	D = -2
i:
	E = B + 1
	F = p + D
	if F != 0 {
		h = h + C
		p = F
		B = E
		goto h
	}
	d = E
a:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if aa != 0 {
		goto j
	}
	q = l0 + 140
k:
	if q == 0 {
		e = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if i < -1 {
		e = c
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	r = q + ab<<1
	if i < 0 {
		goto l
	}
	if i == 0 {
		e = c
		goto b
	}
	k = r
	t = i
	O = c
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 1 {
		goto d
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if ad&-1024 != 55296 {
		goto d
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	if ae&64512 != 56320 {
		goto d
	}
	P = 4
	Q = -2
n:
	R = O + 1
	S = Q + t
	if S != 0 {
		k = k + P
		t = S
		O = R
		goto m
	}
	e = R
b:
	m.StepsLeft = b
	return d + e
e:
	l = T
	goto f
g:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if u == 0 {
		d = c
		goto a
	}
	g = n
	v = u
	w = c
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = g + 2
	y = w + 1
	if v&64512 != 55296 {
		goto p
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if W&64512 == 56320 {
		goto q
	}
	z = x
r:
	o = z
s:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if A != 0 {
		g = o
		v = A
		w = y
		goto o
	}
	d = y
	goto a
p:
	o = x
	goto s
q:
	z = g + 4
	goto r
c:
	C = 2
	D = -1
	goto i
j:
	q = Z
	goto k
l:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if G == 0 {
		e = c
		goto b
	}
	j = r
	H = G
	I = c
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = j + 2
	K = I + 1
	if H&64512 != 55296 {
		goto u
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if ac&64512 == 56320 {
		goto v
	}
	L = J
w:
	s = L
x:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if N != 0 {
		j = s
		H = N
		I = K
		goto t
	}
	e = K
	goto b
u:
	s = J
	goto x
v:
	L = j + 4
	goto w
d:
	P = 2
	Q = -1
	goto n
}
func Fn9894(m *base.Module, l0 int32, l1 float64, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bZ, c, T, as, g, at, au, U, b0, V, av, aw, W, ax, ay, az int32
	var aA, aB, b1, X, b2, aC, aD, aE, aF, b3, u, b4, b5, D, n, Y int32
	var Z, aa, aG, aH, b6, b7, aI, b8, aJ, aK, b9, ca, aL, v, E, aM int32
	var cb, aN, cc, aO, aP, aQ, aR, cd, ce, F, cf, ab, G, aS, aT, aU int32
	var aV, cg, ch, ci, cj, aW, ac, aX, ck, o, w, x, cl, cm, aY, cn int32
	var aZ, a0, co, a1, cp, a2, a3, a4, a5, a6, a7, cq, cr, a8, cs, ct int32
	var a9, cu, H, y, ba, cv, I, bb, bc, bd, ad, be, bf, ae, J, bg int64
	var af, ag, bh, bi, bj, j, r, d, ah, bk, bl, p, bm, bn, bo, bp int64
	var bq, ai, aj, br, s, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, K int64
	var ak, bC, bD, bE, bF, al, bG, bH, bI, bJ, am, L, an, bK, z, h int64
	var bL, A, bM, N, bN, ao, bO, O, k, e, bP, P, B, Q, R, C int64
	var bQ, i, bR, t, q, bS, f, bT, S, ap, aq, ar, bU, bV, bW, l int64
	var bX, cw, cx int64
	var bY float64
	_, _ = b0, b8
	bZ = m.G0
	c = bZ - 80
	m.G0 = c
	a9 = base.I64_reinterpret_f64(l1)
	if 9218868437227405312 <= uint64(a9&9223372036854775807) {
		goto e
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto f
	}
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a0
	co = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(co)
	a1 = a0
g:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = cp
	a3 = a1
	a4 = 34
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = a4
	m.StepsLeft = b - 1
	Fn9895(m, a2, c+32, l0+60)
	a = m.M
	b = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if a5&1 != 0 {
		goto i
	}
	if a5 == 0 {
		goto j
	}
	a6 = 16
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a6
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = cq + (cr - a3)
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+8)))
	ct = cs | base.I32_wrap_i64(int64(uint64(a9)>>56))&128
	*(*uint8)(unsafe.Add(a, uint32(a8)+8)) = uint8(ct)
l:
	m.G0 = c + 80
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 23
	T = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = T
	cu = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cu
	bY = base.F64_abs(l1)
	as = c + 16
	g = c + 28
	at = c + 24
	H = base.I64_reinterpret_f64(bY)
	y = H & 4503599627370495
	ba = y | 4503599627370496
	au = base.I32_wrap_i64(int64(uint64(H)>>52))&2047 - 1075
	cv = *(*int64)(unsafe.Add(a, uint32(as)))
	I = H & 9218868437227405312
	if I == 0 {
		goto m
	}
	U = au
	bc = ba
n:
	bd = bc << 11
	b0 = base.B2i32(I == 0)
	if I == 0 {
		goto o
	}
	ad = ba
p:
	be = 1
	bf = ad << (uint(be) % 64)
	if I == 0 {
		goto q
	}
	V = au
r:
	av = V - 1
	aw = av
	ae = bf | be
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = aw - 10
	J = ae << 10
	if uint64(ae) < 17592186044416 {
		aw = W
		ae = J
		goto s
	}
	if 0 <= J {
		goto t
	}
	az = W
	ag = J
u:
	bh = 0
	aA = base.B2i32(y == bh) & base.B2i32(H&9214364837600034816 != bh)
	if aA != 0 {
		goto v
	}
	bi = bf
w:
	if aA != 0 {
		goto x
	}
	aB = av
y:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	b1 = base.I32_div_s(base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-50-U), float64(0.30102999566398114))))+347, int32(8))
	X = b1 << 4
	bj = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[90])))
	j = 4294967295
	r = bj & j
	d = 32
	ah = int64(uint64(ag) >> (uint(d) % 64))
	bk = r * ah
	bl = int64(uint64(bk) >> (uint(d) % 64))
	p = int64(uint64(bj) >> (uint(d) % 64))
	bm = ag & j
	bn = p * bm
	bo = int64(uint64(bn) >> (uint(d) % 64))
	bp = bl + bo
	bq = p * ah
	ai = 2147483648
	aj = int64(uint64(bk&j+int64(uint64(bm*r)>>(uint(d)%64))+bn&j+ai) >> (uint(d) % 64))
	br = bp + bq + aj
	s = 1
	bs = (bi - s) << (uint(base.I64_extend_i32_u(aB-az)) % 64)
	bt = int64(uint64(bs) >> (uint(d) % 64))
	bu = r * bt
	bv = bs & j
	bw = p * bv
	bx = int64(uint64(bu)>>(uint(d)%64)) + int64(uint64(bw)>>(uint(d)%64))
	by = bt * p
	bz = int64(uint64(bu&j+int64(uint64(bv*r)>>(uint(d)%64))+bw&j+ai) >> (uint(d) % 64))
	bA = br - (bx + by + bz)
	bB = 2
	K = bA + bB
	ak = br + s
	bC = 4294965248
	bD = bd & bC
	bE = p * bD
	bF = int64(uint64(bE) >> (uint(d) % 64))
	al = int64(uint64(bd) >> (uint(d) % 64))
	bG = r * al
	bH = int64(uint64(bG) >> (uint(d) % 64))
	bI = al * p
	bJ = int64(uint64(bE&bC+int64(uint64(bD*r)>>(uint(d)%64))+bG&j+ai) >> (uint(d) % 64))
	am = ak - (bF + (bH + bI) + bJ)
	L = am + s
	an = am - s
	bK = bH + bF + bJ
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(X)+uint32(_consts[91]))))
	aC = U + b2
	z = base.I64_extend_i32_u(-53 - aC)
	h = s << (uint(z) % 64)
	bL = h - s
	A = ak & bL
	aD = (aC*1233 + 145494) >> 12
	aE = aD + 1
	aF = base.I32_wrap_i64(int64(uint64(ak) >> (uint(z) % 64)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[92])))
	if uint32(aF) < uint32(b3) {
		goto z
	}
	u = aE
A:
	b4 = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[92])))
	b5 = int32(*(*int16)(unsafe.Add(a, uint32(X)+uint32(_consts[93]))))
	D = base.I32_wrap_i64(cv)
	n = b4
	Y = u
	Z = 0
	aa = aF
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y <= 0 {
		goto C
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = base.I32_div_u_s(aa, n)
	cc = aN + 48
	*(*uint8)(unsafe.Add(a, uint32(D+cb))) = uint8(cc)
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aO + 1
	aP = aa - n*aN
	t = base.I64_extend_i32_u(aP) << (uint(z) % 64)
	q = t + A
	if uint64(q) < uint64(K) {
		goto D
	}
	cf = base.I32_div_u_s(n, int32(10))
	ab = cf
	G = Z
c:
	aS = Y - 1
	if uint64(K) <= uint64(q) {
		n = ab
		Y = aS
		Z = G
		aa = aP
		goto B
	}
	aT = aS
	aU = G
E:
	aV = 0
	if aU&1 == aV {
		aW = aV
		goto F
	}
	cg = *(*int32)(unsafe.Add(a, uint32(as)))
	ch = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(at))) = aT - b5 + ch
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(cg+ci))) = uint8(cj)
	aW = 1
F:
	if aW == 0 {
		goto G
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o = ck
H:
	if o <= 34 {
		a1 = o
		goto g
	}
	m.StepsLeft = b - 1
	w = Fn1061(m, o+12)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto I
	}
	cl = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cl
	cx = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(w))) = cx
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aY = 0
	if base.B2i32(cm == aY)|base.B2i32(x == 25542640) == aY {
		goto J
	}
K:
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	aZ = w
L:
	a2 = aZ
	a3 = o
	a4 = o
	goto h
m:
	bb = base.I64_clz(y)
	U = -1063 - base.I32_wrap_i64(bb)
	bc = y << (uint(52-(bb^63)) % 64)
	goto n
o:
	ad = y
	goto p
q:
	V = -1074
	goto r
t:
	ax = W
	bg = J
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = ax - 1
	af = bg << 1
	if 0 <= af {
		ax = ay
		bg = af
		goto M
	}
	az = ay
	ag = af
	goto u
v:
	bi = ad << 2
	goto w
x:
	aB = V - 2
	goto y
z:
	u = aD
	goto A
C:
	bM = A
	N = 1
	bN = K
	aG = u >> 31 & u
	aH = Z
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = 10
	bO = bM * ao
	b7 = base.I32_wrap_i64(int64(uint64(bO)>>(uint(z)%64))) + 48
	*(*uint8)(unsafe.Add(a, uint32(D+b6))) = uint8(b7)
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
	O = N * ao
	k = bN * ao
	e = bO & bL
	b8 = base.B2i32(uint64(k) <= uint64(e))
	if uint64(k) <= uint64(e) {
		E = aH
		goto d
	}
	bP = O * am
	P = bP + O
	aJ = base.B2i32(uint64(k-e) < uint64(h))
	if uint64(k-e) < uint64(h) {
		goto O
	}
	B = bP - O
	if uint64(B) <= uint64(e) {
		v = aJ
		i = e
		goto a
	}
	aK = aI + D
	Q = e
	R = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = Q + h
	if base.B2i32(uint64(C) < uint64(B))|base.B2i32(uint64(Q+(h-B)) <= uint64(R+(B-e))) == 0 {
		goto Q
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	ca = b9 - 1
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(ca)
	bQ = R + (k - (e + h))
	aL = base.B2i32(uint64(bQ) < uint64(h))
	if uint64(B) <= uint64(C) {
		v = aL
		i = C
		goto a
	}
	if uint64(h) <= uint64(bQ) {
		Q = C
		R = R - h
		goto P
	}
	v = aL
	i = C
a:
	if base.B2i32(uint64(P) <= uint64(i))|v == 0 {
		goto R
	}
S:
	E = base.B2i32(uint64(N*20) <= uint64(i)) & base.B2i32(uint64(i) <= uint64(N*-40+k))
d:
	aM = aG - 1
	if uint64(k) <= uint64(e) {
		bM = e
		N = O
		bN = k
		aG = aM
		aH = E
		goto N
	}
	aT = aM
	aU = E
	goto E
O:
	v = aJ
	i = e
	goto a
Q:
	v = 0
	i = Q
	goto a
R:
	bR = i + h
	if base.B2i32(uint64(bR) < uint64(P))|base.B2i32(uint64(bR-P) < uint64(P-i)) != 0 {
		E = 0
		goto d
	}
	goto S
D:
	bS = K - q
	f = base.I64_extend_i32_u(n) << (uint(z) % 64)
	aQ = base.B2i32(uint64(bS) < uint64(f))
	if uint64(an) <= uint64(q) {
		F = aQ
		l = q
		goto b
	}
	if uint64(bS) < uint64(f) {
		F = aQ
		l = q
		goto b
	}
	aR = aO + D
	bT = A + f
	S = bp + aj + bq
	ap = bT
	aq = A
	ar = f + (bK + A + p*(al-ah) - bl - bo - aj)
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = ap + t
	if base.B2i32(uint64(S+(0-(bK+bI)-q)) < uint64(t+ar))&base.B2i32(uint64(an) <= uint64(bU)) != 0 {
		goto U
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	ce = cd - 1
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(ce)
	bV = aq + f
	bW = S + (2 - (bz + bx + by) - (bT + t))
	if uint64(bU) < uint64(an) {
		goto V
	}
W:
	F = base.B2i32(uint64(bW) < uint64(f))
	l = bV + t
b:
	if base.B2i32(uint64(L) <= uint64(l))|F == 0 {
		goto X
	}
Y:
	ab = n
	G = base.B2i32(uint64(l) <= uint64(bA-bB)) & base.B2i32(1 < uint64(l))
	goto c
U:
	F = 0
	l = aq + t
	goto b
V:
	if uint64(f) <= uint64(bW) {
		S = S - f
		ap = ap + f
		aq = bV
		ar = f + ar
		goto T
	}
	goto W
X:
	bX = l + f
	if base.B2i32(uint64(bX) < uint64(L))|base.B2i32(uint64(bX-L) < uint64(L-l)) != 0 {
		ab = n
		G = 0
		goto c
	}
	goto Y
G:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 23
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = T
	cw = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cw
	ac = 0
	m.StepsLeft = b - 1
	Fn10875(m, bY, ac, ac, c+8, g, at)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*uint8)(unsafe.Add(a, uint32(T+aX))) = uint8(ac)
	o = aX
	goto H
I:
	aZ = x
	goto L
J:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto K
i:
	a6 = 65808
	goto k
}
func Fn9907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, g, H, I, J, o, K, L, N, v, O, w, P, j, Q, x int32
	var R, e, p, f, S, c, T, y, U, h, V, k, z, W, X, Y int32
	var q, Z, aa, ab, ac, ad, ae, af, A, ag, d, ah, B, ai, i, aj int32
	var l, C, ak, al, am, r, an, ao, ap, aq, ar, as, at, D int32
	var n, s, au, t, E, av, u, F int64
	G = m.G0
	g = G - 32
	m.G0 = g
	H = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < H {
		goto a
	}
	if l0 == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I != 1314014720 {
		goto h
	}
	if l5 == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if J != 1178881536 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+348)) = 0
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+304)) = o
	*(*int32)(unsafe.Add(a, uint32(l5)+156)) = o
	*(*uint8)(unsafe.Add(a, uint32(l5)+328)) = uint8(o)
	K = *(*int32)(unsafe.Add(a, uint32(l5)+36))
	L = base.I32_div_s(K, int32(2))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+28)))
	if N != 0 {
		goto k
	}
	v = 20
l:
	*(*int32)(unsafe.Add(a, uint32(l5)+152)) = v
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+368)))
	if O == 1 {
		goto m
	}
n:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l5)+412)) = n
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+356)) = j
	*(*int32)(unsafe.Add(a, uint32(l5)+344)) = j
	*(*int64)(unsafe.Add(a, uint32(l5)+336)) = n
	*(*uint8)(unsafe.Add(a, uint32(l5)+329)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(l5)+320)) = n
	*(*int64)(unsafe.Add(a, uint32(l5)+360)) = n
	*(*uint8)(unsafe.Add(a, uint32(l5)+392)) = uint8(j)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+432)))
	if Q == 1 {
		goto o
	}
p:
	e = l5 + 376
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+420)) = p
	*(*int32)(unsafe.Add(a, uint32(l5)+408)) = p
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l5)+400)) = s
	*(*uint8)(unsafe.Add(a, uint32(l5)+393)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(l5)+384)) = s
	*(*int64)(unsafe.Add(a, uint32(l5)+424)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l1
	au = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = au
	f = l5 + 312
	S = m.G0
	c = S - 112
	m.G0 = c
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if T == 1 {
		goto q
	}
r:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = h
	t = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = t
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = -999999999
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = 4294967291705032713
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 34
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 36
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 3
	E = *(*int64)(unsafe.Add(a, uint32(g+8)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	m.StepsLeft = b - 1
	Fn9893(m, c+24, c+8, l6)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(l6)))
	if h < V {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	z = int32(*(*int8)(unsafe.Add(a, uint32(k)+8)))
	if z < 0 {
		goto s
	}
	q = z
t:
	if q&48 != 0 {
		goto u
	}
	if q&64 != 0 {
		goto v
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ad == 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn9523(m, f, c+24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, f)
	a = m.M
	b = m.StepsLeft
b:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if af == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if A == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = c + 112
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l3
	av = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = av
	ag = m.G0
	d = ag - 112
	m.G0 = d
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if ah == 1 {
		goto y
	}
z:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = i
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = -999999999
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = 4294967291705032713
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 34
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 36
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = 3
	F = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
	m.StepsLeft = b - 1
	Fn9893(m, d+24, d+8, l6)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(l6)))
	if i < aj {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	C = int32(*(*int8)(unsafe.Add(a, uint32(l)+8)))
	if C < 0 {
		goto A
	}
	r = C
B:
	if r&48 != 0 {
		goto C
	}
	if r&64 != 0 {
		goto D
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ar == 0 {
		goto E
	}
e:
	m.StepsLeft = b - 1
	Fn9523(m, e, d+24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, e)
	a = m.M
	b = m.StepsLeft
c:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if at == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if D == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = d + 112
	m.StepsLeft = b - 1
	Fn9911(m, l0+8, l5+24, base.B2i32(l1 == l3), l6)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = g + 32
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 3
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 3
	goto a
k:
	v = L
	goto l
m:
	w = *(*int32)(unsafe.Add(a, uint32(l5)+360))
	if w != 25542640 {
		goto F
	}
G:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l5)+368)) = uint8(P)
	goto n
F:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto G
o:
	x = *(*int32)(unsafe.Add(a, uint32(l5)+424))
	if x != 25542640 {
		goto H
	}
I:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l5)+432)) = uint8(R)
	goto p
H:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto I
q:
	y = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if y != 25542640 {
		goto J
	}
K:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+56)) = uint8(U)
	goto r
J:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto K
s:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	X = W | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	q = Y
	goto t
u:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	aa = Z | 4
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aa)
	goto b
v:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	ac = ab | 2
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ac)
	goto b
w:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if ae == 1 {
		goto b
	}
	goto x
y:
	B = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if B != 25542640 {
		goto L
	}
M:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(ai)
	goto z
L:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto M
A:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	al = ak | 1
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	r = am
	goto B
C:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	ao = an | 4
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ao)
	goto c
D:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aq = ap | 2
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aq)
	goto c
E:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if as == 1 {
		goto c
	}
	goto e
	goto e
}
func Fn10027(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, K, d, r, l, A, s, t, L, N, n, B, u, C, O, P int32
	var c, e, Q, R, S, T, U, V, W, X, Y, D, v, E, F, G int32
	var w, x, y, f, Z, aa, g, h, ab, ac, ad, ae, af, i int32
	var z, j, H, I, J, o, k, p float64
	q = 0
	K = m.G0
	d = K - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if r == q {
		i = q
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(r)+4))
	A = 0
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	z = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.B2i32(l2 == A)|base.F64_ne(z, l1) == A {
		goto e
	}
	if base.F64_gt(l1, z) == 0 {
		i = q
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(s+l<<2-4)))
	j = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_eq(j, l1) != 0 {
		goto f
	}
	B = 0
g:
	if B != 0 {
		f = n
		k = j
		goto b
	}
	if base.F64_gt(l1, j) != 0 {
		goto h
	}
	if uint32(l) < 2 {
		f = n
		k = j
		goto b
	}
	G = 2
	w = l - G
	x = l<<(uint(G)%32) + s - 8
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	o = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.B2i32(w == 0)|base.F64_lt(o, l1) != 0 {
		f = y
		k = o
		goto b
	}
	if base.B2i32(l2 != 0)&base.F64_eq(l1, o) == 0 {
		w = w - 1
		x = x - 4
		goto i
	}
	f = y
	k = o
b:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = Z
	p = k
	h = aa
c:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+68))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if ab != ac {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+72))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if ad != ae {
		goto d
	}
	m.StepsLeft = b - 1
	af = Fn10027(m, l0, p, 0, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	i = af
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
d:
	*(*float64)(unsafe.Add(a, uint32(l3))) = p
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	*(*int32)(unsafe.Add(a, uint32(l5))) = g
	i = 1
	goto a
e:
	L = *(*int32)(unsafe.Add(a, uint32(t)+12))
	N = *(*int32)(unsafe.Add(a, uint32(t)+8))
	g = L
	p = z
	h = N
	goto c
f:
	B = l2
	goto g
j:
	i = 0
	goto a
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if u == 0 {
		f = n
		k = j
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(u)+12))
	O = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if O <= 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	c = P
l:
	e = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+68))
	R = *(*int32)(unsafe.Add(a, uint32(e)+72))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+40))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, c, l1, Q, R, l2, d+8)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(c)+68))
	W = *(*int32)(unsafe.Add(a, uint32(c)+72))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+40))
	m.StepsLeft = b - 1
	D = m.T0[Y].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, e, l1, V, W, l2, d)
	a = m.M
	b = m.StepsLeft
	if U|D == 0 {
		goto j
	}
	H = *(*float64)(unsafe.Add(a, uint32(d)+8))
	I = *(*float64)(unsafe.Add(a, uint32(d)))
	v = base.B2i32(D == 0) | base.F64_gt(H, I)
	if v != 0 {
		goto m
	}
	E = e
n:
	if v != 0 {
		goto o
	}
	J = I
p:
	if v != 0 {
		goto q
	}
	F = c
r:
	g = E
	p = J
	h = F
	goto c
k:
	c = 0
	goto l
m:
	E = c
	goto n
o:
	J = H
	goto p
q:
	F = e
	goto r
}
func Fn10426(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, u, K, L, j, v, k, N, f, l, w, n, x, O, P int32
	var g, o, y, p, z, Q, q, R, S, T, A, r, U, V, W, B int32
	var C, D, d, E, X, F, Y, Z, G, aa, ab, s, ac, ad, ae, H int32
	var h, af, I, ag, J, i, ah, t, ai int32
	var aj int64
	_, _, _, _, _ = K, L, X, Y, ag
	m.StepsLeft = b - 1
	c = Fn1061(m, 284)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
	} else {
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e)
		u = 25543456
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
		*(*int32)(unsafe.Add(a, uint32(c))) = 25872636
		m.StepsLeft = b - 1
		K = Fn8480(m, c+4, e, e)
		a = m.M
		b = m.StepsLeft
		*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
		m.StepsLeft = b - 1
		L = Fn8480(m, c+40, e, e)
		a = m.M
		b = m.StepsLeft
		if c != l0 {
			j = c + 44
			v = 8
			k = c + v
			N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			if N != 2 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(c)+32))
				if f == 0 {
				} else {
					l = *(*int32)(unsafe.Add(a, uint32(f)+8))
					w = 0
					if base.B2i32(l == w)|base.B2i32(l == 25542640) == w {
						m.StepsLeft = b - 1
						Fn1062(m, l)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					n = *(*int32)(unsafe.Add(a, uint32(f)+4))
					x = 0
					if base.B2i32(n == x)|base.B2i32(n == 25542640) == x {
						m.StepsLeft = b - 1
						Fn1062(m, n)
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
			O = 0
			*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(O)
			m.StepsLeft = b - 1
			Fn8478(m, k, l0+v)
			a = m.M
			b = m.StepsLeft
			P = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			if P != 2 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(c)+68))
				if g == 0 {
				} else {
					o = *(*int32)(unsafe.Add(a, uint32(g)+8))
					y = 0
					if base.B2i32(o == y)|base.B2i32(o == 25542640) == y {
						m.StepsLeft = b - 1
						Fn1062(m, o)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					p = *(*int32)(unsafe.Add(a, uint32(g)+4))
					z = 0
					if base.B2i32(p == z)|base.B2i32(p == 25542640) == z {
						m.StepsLeft = b - 1
						Fn1062(m, p)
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
			Q = 0
			*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Q)
			m.StepsLeft = b - 1
			Fn8478(m, j, l0+44)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int64)(unsafe.Add(a, uint32(c)+84)) = 1099511627776
		*(*int64)(unsafe.Add(a, uint32(c)+76)) = 0
		*(*int32)(unsafe.Add(a, uint32(c))) = 25868204
		if l0 != c {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			if q != 0 {
				R = *(*int32)(unsafe.Add(a, uint32(q)))
				S = *(*int32)(unsafe.Add(a, uint32(R)+12))
				m.StepsLeft = b - 1
				T = m.T0[S].(func(*base.Module, int32) int32)(m, q)
				a = m.M
				b = m.StepsLeft
				A = T
			} else {
				A = 0
			}
			*(*int32)(unsafe.Add(a, uint32(c)+76)) = A
			r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
			if r != 0 {
				U = *(*int32)(unsafe.Add(a, uint32(r)))
				V = *(*int32)(unsafe.Add(a, uint32(U)+16))
				m.StepsLeft = b - 1
				W = m.T0[V].(func(*base.Module, int32) int32)(m, r)
				a = m.M
				b = m.StepsLeft
				B = W
			} else {
				B = 0
			}
			*(*int32)(unsafe.Add(a, uint32(c)+80)) = B
			aj = *(*int64)(unsafe.Add(a, uint32(l0)+84))
			*(*int64)(unsafe.Add(a, uint32(c)+84)) = aj
		} else {
		}
		C = 2
		*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(C)
		D = 25837860
		*(*int32)(unsafe.Add(a, uint32(c)+96)) = D
		d = 0
		*(*int32)(unsafe.Add(a, uint32(c)+92)) = d
		*(*int32)(unsafe.Add(a, uint32(c))) = 25902720
		E = 96
		m.StepsLeft = b - 1
		X = Fn8750(m, c+E, l0+E, d)
		a = m.M
		b = m.StepsLeft
		*(*uint16)(unsafe.Add(a, uint32(c)+164)) = uint16(C)
		*(*int32)(unsafe.Add(a, uint32(c)+160)) = D
		F = 160
		m.StepsLeft = b - 1
		Y = Fn8750(m, c+F, l0+F, d)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+224)) = d
		*(*uint8)(unsafe.Add(a, uint32(c)+236)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(c)+232)) = 25543456
		Z = *(*int32)(unsafe.Add(a, uint32(l0)+228))
		*(*int32)(unsafe.Add(a, uint32(c)+228)) = Z
		G = 236
		m.StepsLeft = b - 1
		Fn8478(m, c+G, l0+G)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+272)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
		aa = *(*int32)(unsafe.Add(a, uint32(l0)+268))
		*(*int32)(unsafe.Add(a, uint32(c)+268)) = aa
		ab = *(*int32)(unsafe.Add(a, uint32(l0)+276))
		*(*int32)(unsafe.Add(a, uint32(c)+276)) = ab
		s = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		if s != 0 {
			ac = *(*int32)(unsafe.Add(a, uint32(s)))
			ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
			m.StepsLeft = b - 1
			ae = m.T0[ad].(func(*base.Module, int32) int32)(m, s)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(c)+92)) = ae
		} else {
		}
		H = *(*int32)(unsafe.Add(a, uint32(l0)+224))
		if H != 0 {
			m.StepsLeft = b - 1
			h = Fn1061(m, 68)
			a = m.M
			b = m.StepsLeft
			if h != 0 {
				af = 2
				*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(af)
				*(*int32)(unsafe.Add(a, uint32(h)+4)) = 25837860
				I = 4
				m.StepsLeft = b - 1
				ag = Fn8750(m, h+I, H+I, 0)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(c)+224)) = h
		} else {
		}
		J = *(*int32)(unsafe.Add(a, uint32(c)+268))
		if J <= 0 {
		} else {
			i = J * 12
			if i != 0 {
				m.StepsLeft = b - 1
				ah = Fn1061(m, i)
				a = m.M
				b = m.StepsLeft
				t = ah
			} else {
				t = 25542640
			}
			*(*int32)(unsafe.Add(a, uint32(c)+272)) = t
			if i == 0 {
			} else {
				ai = *(*int32)(unsafe.Add(a, uint32(l0)+272))
				base.MemoryCopy(m, t, ai, i)
			}
		}
	}
	m.StepsLeft = b
	return c
}
func Fn10447(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, x, y, z, A, B, h, C, D, E, F, G, l, d, H int32
	var I, n, i, J, K, L, N, O, o, P, p, Q, R, S, T, j int32
	var U, q, V, W, X, Y, r, e, Z, aa, s, k, ab, ac, ad, ae int32
	var af int32
	var t, f, u, v, g float64
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+32))
	m.StepsLeft = c - 1
	A = m.T0[z].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l4))) = A
	B = m.G0
	h = B - 16
	m.G0 = h
	C = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < C {
		goto c
	}
	t = float64(8.64e+07)
	f = base.F64_floor(base.F64_div(l1, t))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(l1), base.F64_mul(f, t)))
	if base.F64_lt(f, float64(-2.147483648e+09))|base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn9384(m, base.I32_trunc_sat_f64_s(f), b+12, b+7, b+6, b+5, h+14, l6)
	a = m.M
	c = m.StepsLeft
c:
	m.G0 = h + 16
	D = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < D {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	G = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	l = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d&3 != 0 {
		i = 0
		goto d
	}
	H = base.I32_rem_s(d, int32(100))
	if H != 0 {
		i = 12
		goto d
	}
	I = base.I32_rem_s(d, int32(400))
	if I != 0 {
		goto h
	}
	n = 12
i:
	i = n
d:
	J = int32(*(*int8)(unsafe.Add(a, uint32(l+i)+uint32(_consts[94]))))
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	m.StepsLeft = c - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 1, d, l, G, F, E, J, l6)
	a = m.M
	c = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(l4)))
	o = N - O
	*(*int32)(unsafe.Add(a, uint32(l5))) = o
	P = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < P {
		goto a
	}
	if 0 < o {
		goto j
	}
	switch l3&3 - 1 {
	case 0:
		goto a
	default:
	case 2:
		goto b
	}
	if l3&12 != 4 {
		goto a
	}
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+52))
	m.StepsLeft = c - 1
	S = m.T0[R].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	u = base.F64_sub(l1, base.F64_convert_i32_s(S))
	T = m.G0
	j = T - 16
	m.G0 = j
	U = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < U {
		goto e
	}
	v = float64(8.64e+07)
	g = base.F64_floor(base.F64_div(u, v))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(u), base.F64_mul(g, v)))
	if base.F64_lt(g, float64(-2.147483648e+09))|base.F64_gt(g, float64(2.147483647e+09)) != 0 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn9384(m, base.I32_trunc_sat_f64_s(g), b+12, b+7, b+6, b+5, j+14, l6)
	a = m.M
	c = m.StepsLeft
e:
	m.G0 = j + 16
	q = 0
	V = *(*int32)(unsafe.Add(a, uint32(l6)))
	if q < V {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	r = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e&3 != 0 {
		k = q
		goto f
	}
	Z = base.I32_rem_s(e, int32(100))
	if Z != 0 {
		k = 12
		goto f
	}
	aa = base.I32_rem_s(e, int32(400))
	if aa != 0 {
		goto l
	}
	s = 12
m:
	k = s
f:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(k+r)+uint32(_consts[94]))))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	m.StepsLeft = c - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 1, e, r, Y, X, W, ab, l6)
	a = m.M
	c = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = ae - af
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto c
h:
	n = 0
	goto i
j:
	switch l2&3 - 1 {
	case 0:
		goto b
	default:
	case 2:
		goto a
	}
	p = 12
	if l2&p != p {
		goto b
	}
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto e
l:
	s = 0
	goto m
}
func Fn10836(m *base.Module, l0 float64) float64 {
	y := m.M
	var e int64
	var k, f, c, l, n, o, p int32
	var x, q, d, a, g, h, r, s, t, u, i, j, b, v, w float64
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
	n = c & 1048575
	o = n + 614244
	a = base.F64_add(base.F64_reinterpret_i64(base.I64_reinterpret_f64(d)&4294967295|base.I64_extend_i32_u(o&1048576|n^1072693248)<<32), float64(-1))
	g = base.F64_mul(a, base.F64_mul(a, float64(0.5)))
	h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(a, g)) & -4294967296)
	r = float64(1.4426950407214463)
	s = base.F64_mul(h, r)
	p = 20
	t = base.F64_convert_i32_s(c>>(uint(p)%32) + l + int32(uint32(o)>>(uint(p)%32)) - 1023)
	u = base.F64_add(s, t)
	i = base.F64_div(a, base.F64_add(a, float64(2)))
	j = base.F64_mul(i, i)
	b = base.F64_mul(j, j)
	v = base.F64_add(base.F64_sub(base.F64_sub(a, h), g), base.F64_mul(i, base.F64_add(g, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(j, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))))
	w = base.F64_add(u, base.F64_add(base.F64_add(s, base.F64_sub(t, u)), base.F64_add(base.F64_mul(v, r), base.F64_mul(base.F64_add(v, h), float64(1.6751713164886512e-10)))))
f:
	return w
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
	x = *(*float64)(unsafe.Add(y, _consts[95]))
	return base.F64_div(float64(-1.8014398509481984e+16), x)
h:
	return base.F64_div(base.F64_sub(l0, l0), float64(0))
d:
	return base.F64_add(d, d)
e:
	if c == 1072693248 {
		w = float64(0)
		goto f
	}
	goto a
	goto a
}
func Fn10860(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, f, g, b, h int32
	d = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		e = l0 + d
		f = 0
		*(*uint16)(unsafe.Add(a, uint32(e+152))) = uint16(f)
		*(*uint16)(unsafe.Add(a, uint32(e+148))) = uint16(f)
		g = d + 8
		if g != 1144 {
			d = g
			continue
		}
		break
		break
	}
	b = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2744)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2740)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2736)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2732)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2728)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2724)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2720)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2716)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2712)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2708)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2704)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2700)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2696)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2692)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2688)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2684)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2556)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2552)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2548)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2544)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2540)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2536)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2532)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2528)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2524)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2520)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2516)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2512)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2508)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2504)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2500)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2496)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2492)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2488)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2484)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2480)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2476)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2472)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2468)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2464)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2460)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2456)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2452)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2448)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2444)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2440)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[96]))) = 0
	h = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1172)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = b
	m.StepsLeft = c
	return
}
func Fn11070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, h, k, q, C, D, E, F, G, e, r, H, s, I, J, K int32
	var L, N, O, c, l, P, t, Q, u, v, R, S, w, x, T, U int32
	var g, d, y, V, W, X, z, A, Y, Z, aa, ab, f, n, ac, ad int32
	var o int32
	var j, ae, i, p int64
	B = m.G0
	h = B - 16
	m.G0 = h
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j&-4294967296 != -498216206336 {
		i = j
		goto d
	}
	k = base.I32_wrap_i64(j)
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 25361976 {
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if E&48 != 0 {
		i = j
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if G != 25437567 {
		i = j
		goto d
	}
	e = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if H&48 != 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if I != 25437567 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+672))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if K == N {
		goto k
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if O != 0 {
		g = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		g = c
		goto b
	}
	l = c & -1048576
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if P != 0 {
		g = c
		goto b
	}
	t = l - -64
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(c)>>6)&16380-256)))))
	u = int32(uint32(c) >> 3)
	if int32(uint32(Q)>>(uint(u)%32))&1 != 0 {
		g = c
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+32))
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if R != 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if S == 1 {
		g = c
		goto b
	}
	w = 1
	x = u&131071 + w
	T = 0
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(x)>>3)&32764-256)))))
	if int32(uint32(U)>>(uint(x)%32))&w == T {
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
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == 25361976 {
		n = d
		goto f
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	i = ae
d:
	z = 0
	if 18446743528248705024 <= uint64(i) {
		goto p
	}
	A = z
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
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = h + 16
	m.StepsLeft = b
	return o
f:
	m.StepsLeft = b - 1
	Fn1383(m, n)
	a = m.M
	b = m.StepsLeft
	p = *(*int64)(unsafe.Add(a, uint32(n+72)))
	if uint64(p) <= 18446743528248705023 {
		goto z
	}
	ac = base.I32_div_s(base.I32_wrap_i64(p), l3)
	ad = base.I32_rem_s(ac, l2)
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(ad) | -541165879296
A:
	o = 1
	goto e
g:
	n = k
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
	y = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, y, 1)
	a = m.M
	b = m.StepsLeft
	o = y
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(h))) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, h, 2)
	a = m.M
	b = m.StepsLeft
	o = z
	goto e
t:
	f = 8477382
	goto a
u:
	f = 8534366
	goto a
v:
	Y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i))))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	f = ab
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
	A = base.I32_wrap_i64(int64(uint64(i)>>32)) & 15
	goto q
z:
	*(*int64)(unsafe.Add(a, uint32(l1))) = p
	goto A
}
func Fn11182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, e, k, S, q, T, r, l, U, V, s, t, W, X, u, Y int32
	var v, w, Z, aa, n, ab, ac, g, ad, x, ae, af, b, ag, y, z int32
	var A, ah, ai, B, h, C, aj, ak, al, D, am, an, ao, ap, o, aq int32
	var E, ar, as, F, G, H, at, I, au, d, J, i, K, f, av, aw int32
	var ax, L, ay, az, aA, N, O, p, P, aB, aC, j, Q, aD int32
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(R+16)))
	if e == 0 {
		goto a
	}
	k = e & -1048576
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if S != 0 {
		goto a
	}
	q = k - -64
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(e)>>6)&16380-256)))))
	r = int32(uint32(e) >> 3)
	if int32(uint32(T)>>(uint(r)%32))&1 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+32))
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+8))))
	if U != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Y == 1 {
		goto a
	}
	v = 1
	w = r&131071 + v
	Z = 0
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(w)>>3)&32764-256)))))
	if int32(uint32(aa)>>(uint(w)%32))&v == Z {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	g = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+792))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(g)+792)) = ad + x
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = g
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ae
	af = m.G0
	b = af - 112
	m.G0 = b
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	z = 12
	A = l0 + z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	B = b + 24
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 | x
	C = 25361960
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+99)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + z
	m.StepsLeft = c - 1
	aj = Fn6680(m, B, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	ak = *(*int32)(unsafe.Add(a, uint32(b)+52))
	al = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D != 0 {
		goto f
	}
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	m.G0 = b + 112
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = n
	if n != 0 {
		goto h
	}
	E = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = E
	if o != 0 {
		goto j
	}
k:
	if aj == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as == 0 {
		goto m
	}
	F = -4
	G = 0
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	H = F + 4
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = H + at
	au = m.G0
	d = au - 16
	m.G0 = d
	J = 1
	i = *(*int32)(unsafe.Add(a, uint32(I)))
	switch i & 7 {
	case 0:
		goto o
	default:
		j = J
	case 4:
		goto p
	}
c:
	m.G0 = d + 16
	if j != 0 {
		goto q
	}
d:
	m.StepsLeft = c
	return j
e:
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	s = 7
	t = e & s
	if t == s {
		goto r
	}
	u = t
s:
	m.StepsLeft = c - 1
	Fn3508(m, V, e&-8, u)
	a = m.M
	c = m.StepsLeft
	goto a
r:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[5])))
	u = X
	goto s
f:
	m.StepsLeft = c - 1
	Fn1062(m, D)
	a = m.M
	c = m.StepsLeft
	goto g
h:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	E = aq
	goto i
j:
	ar = *(*int32)(unsafe.Add(a, uint32(o)+792))
	*(*int32)(unsafe.Add(a, uint32(o)+792)) = ar - 1
	goto k
l:
	m.StepsLeft = c
	return 0
m:
	m.StepsLeft = c
	return 1
p:
	K = 4
	f = i ^ K
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d + K
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 28
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aw != -1 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if L == ay {
		p = f
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if az != 1 {
		goto u
	}
	N = f
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	m.StepsLeft = c - 1
	O = Fn6029(m, l0, d+12)
	a = m.M
	c = m.StepsLeft
	if O != 0 {
		p = O
		goto b
	}
	P = 0
w:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	j = P
	goto c
o:
	m.StepsLeft = c - 1
	Fn3402(m, l0, i)
	a = m.M
	c = m.StepsLeft
	j = J
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(I))) = p | 4
	P = 1
	goto w
t:
	m.StepsLeft = c - 1
	Fn3403(m, l0, f)
	a = m.M
	c = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = ax
	goto b
u:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	N = aA
	goto v
q:
	Q = G + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(Q) < uint32(aD) {
		F = H
		G = Q
		goto n
	}
	goto d
	goto d
}
