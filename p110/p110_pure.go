//go:build !arm64 && !amd64

package p110

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p109"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ag, h, e, ah, ai, t, aj, E, ak, F, al, am, an, ao, u int32
	var ap, aq, ar, as, q, at, r, au, G, av, s, H, I, aw, ax, f int32
	var ay, J, az, d, aA, k, aB, K, L, N, O, aC, v, aD, P, l int32
	var aE, c, Q, aF, R, aG, aH, aI, aJ, S, T, aK, aL, aM, w, U int32
	var aN, aO, V, W, X, aP, n, aQ, i, Y, Z, x, aa, y, aR, ab int32
	var aS, z, aT, aU, aV, aW, aX, ac, aY, aZ, g, A, a0, B, ad, C int32
	var a1, D, ae, af, a2, a3 int32
	var o, j int64
	_, _ = au, aU
	p = 0
	ag = m.G0
	h = ag - 80
	m.G0 = h
	e = h + 16
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	o = 0
	*(*int64)(unsafe.Add(a, uint32(e)+15)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	*(*uint16)(unsafe.Add(a, uint32(e)+27)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(e)+23)) = 16777217
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+29)))
	E = aj | 1
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(E)
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+37)) = o
	*(*uint16)(unsafe.Add(a, uint32(e)+60)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 4294967297
	if ak != 0 {
		goto e
	}
	F = p
f:
	al = E&249 | F
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+118)))
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if an == 1 {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(t)+88))
	if u != 0 {
		goto i
	}
j:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t)+117)))
	if ar&1 != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = 8572970
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(q)
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	au = base.B2i32(r < q)
	if r < q {
		goto m
	}
	G = r
n:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r < q {
		goto o
	}
	s = l1
p:
	if s != 0 {
		goto q
	}
	H = 0
r:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	if s != 0 {
		goto s
	}
	I = 8637777
t:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	f = *(*int32)(unsafe.Add(a, uint32(ax)))
	if l2 != 0 {
		goto u
	}
	J = 4
	az = m.G0
	d = az - 128
	m.G0 = d
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = f + 16
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = k
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d + 116
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = aB
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 52
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = k
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = f + 184
	K = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = K + 7456
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + J
	L = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if L != 0 {
		goto v
	}
w:
	v = 1
a:
	aD = *(*int32)(unsafe.Add(a, uint32(f+v<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = aD
	P = d + 4
	l = 0
	aE = m.G0
	c = aE - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 25380828
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(l)
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l
	Q = f + 56
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Q
	aF = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = c + 8
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	R = 25396552
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(c))) = 25398364
	m.StepsLeft = b - 1
	aG = Fn2963(m, f, P, f+1044, c+72, c, h+J, (aA|12)&255, l, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if S != 0 {
		goto x
	}
y:
	T = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if T != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 25380828
	aK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if uint32(aM) < 3 {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = 2
	goto f
g:
	ao = 4
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(ao)
	goto h
i:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(u)+48)))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+66)))
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(aq)
	goto j
k:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(as)
	goto l
m:
	G = at
	goto n
o:
	s = av
	goto p
q:
	H = G
	goto r
s:
	I = s
	goto t
b:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	g = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(g)+1100)) = 0
	A = g + 1104
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+1104))
	if A == a0 {
		goto C
	}
D:
	*(*int64)(unsafe.Add(a, uint32(g)+1120)) = -523986010112
	C = g + 1128
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+1128))
	if C == a1 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(g)+1140)) = 0
	af = h + 4
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if a2 == 1 {
		goto G
	}
H:
	m.G0 = h + 80
	m.StepsLeft = b
	return base.B2i32(ac != 0)
u:
	m.StepsLeft = b - 1
	ay = Fn6954(m, f, e, h+4)
	a = m.M
	b = m.StepsLeft
	ac = ay
	goto b
v:
	N = 2
	O = *(*int32)(unsafe.Add(a, uint32(K)+568))
	if O == 0 {
		v = N
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(L)+296))
	if aC != O {
		v = N
		goto a
	}
	goto w
I:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if X != 0 {
		goto J
	}
K:
	n = d + 4
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+84)))
	if aQ != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(n)+80))
	if i == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3108(m, i+560)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3108(m, i+280)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3109(m, i)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(i)+140))
	if Y != i+152 {
		goto L
	}
M:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if Z != i+12 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
c:
	x = *(*int32)(unsafe.Add(a, uint32(n)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+64))
	if aa != 0 {
		goto P
	}
	z = x
Q:
	if z != 52 {
		goto R
	}
S:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+56)))
	if aT != 0 {
		goto T
	}
U:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+124))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+116))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+120))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	m.G0 = d + 128
	ac = aV
	goto b
x:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	goto y
z:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	w = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if w == 0 {
		goto d
	}
	U = 1
	aN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(w))), base.Ui32(U)))
	if aN != U {
		goto d
	}
	m.StepsLeft = b - 1
	aO = Fn1119(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
d:
	V = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if V != 4 {
		goto V
	}
W:
	m.G0 = c + 128
	if aG != 0 {
		goto X
	}
	W = 0
Y:
	goto I
V:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto W
X:
	W = aH
	goto Y
J:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+112))
	m.StepsLeft = b - 1
	Fn3111(m, P, X, aP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = 0
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	y = x
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aR = Fn3110(m, y)
	a = m.M
	b = m.StepsLeft
	ab = 52
	if uint32(aR+ab) < uint32(x+aa*52) {
		y = y + ab
		goto Z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+60))
	z = aS
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	m.StepsLeft = b - 1
	aU = Fn3110(m, d+8)
	a = m.M
	b = m.StepsLeft
	goto U
C:
	*(*int64)(unsafe.Add(a, uint32(g)+1120)) = -523986010112
	B = *(*int32)(unsafe.Add(a, uint32(g)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+1104)) = B + 3936
	ad = *(*int32)(unsafe.Add(a, uint32(B)+3940))
	*(*int32)(unsafe.Add(a, uint32(g)+1108)) = ad
	*(*int32)(unsafe.Add(a, uint32(ad))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+3940)) = A
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(g)+1140)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(g)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+1128)) = D + 3816
	ae = *(*int32)(unsafe.Add(a, uint32(D)+3820))
	*(*int32)(unsafe.Add(a, uint32(g)+1132)) = ae
	*(*int32)(unsafe.Add(a, uint32(ae))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+3820)) = C
	goto F
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	Fn1062(m, a3)
	a = m.M
	b = m.StepsLeft
	goto H
}
func Fn217(m *base.Module, l0 float64) float64 {
	h := m.M
	var p, c, e, i int32
	var j int64
	var d, a, f, b, k, l, q, r, n, o, g float64
	p = m.G0
	j = base.I64_reinterpret_f64(l0)
	c = base.I32_wrap_i64(int64(uint64(j)>>32)) & 2147483647
	if uint32(c) <= 1141899263 {
		goto c
	}
	if base.F64_ne(l0, l0) != 0 {
		g = l0
		goto b
	}
	return base.F64_copysign(float64(1.5707963267948966), l0)
b:
	return g
a:
	f = base.F64_mul(a, a)
	b = base.F64_mul(f, f)
	k = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	l = base.F64_mul(f, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if 1071382528 <= uint32(c) {
		goto d
	}
	g = base.F64_sub(a, base.F64_mul(a, base.F64_add(k, l)))
	goto b
e:
	if 1072037888 <= uint32(c) {
		goto f
	}
	a = base.F64_div(base.F64_add(base.F64_add(d, d), float64(-1)), base.F64_add(d, float64(2)))
	e = 0
	goto a
g:
	a = base.F64_div(base.F64_add(d, float64(-1.5)), base.F64_add(base.F64_mul(d, float64(1.5)), float64(1)))
	e = 2
	goto a
h:
	if 1044381696 <= uint32(c) {
		a = l0
		e = -1
		goto a
	}
	if 1048576 <= uint32(c) {
		g = l0
		goto b
	}
	*(*float32)(unsafe.Add(h, uint32(p-16)+12)) = base.F32_demote_f64(l0)
	return l0
c:
	if uint32(c) < 1071382528 {
		goto h
	}
	d = base.F64_abs(l0)
	if uint32(c) < 1072889856 {
		goto e
	}
	if uint32(c) < 1073971200 {
		goto g
	}
	a = base.F64_div(float64(-1), d)
	e = 3
	goto a
f:
	a = base.F64_div(base.F64_add(d, float64(-1)), base.F64_add(d, float64(1)))
	e = 1
	goto a
d:
	i = e << 3
	q = *(*float64)(unsafe.Add(h, uint32(i)+uint32(_consts[3])))
	r = *(*float64)(unsafe.Add(h, uint32(i)+uint32(_consts[4])))
	n = base.F64_sub(q, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(k, l)), r), a))
	if j < 0 {
		goto i
	}
	o = n
j:
	return o
i:
	o = base.F64_neg(n)
	goto j
}
func Fn336(m *base.Module, l0 int32) int64 {
	i := m.M
	var h, j, p, q, r, e, a, s, b, t, u, v, w, x, y, z int32
	var A, B, c, d, C, f, g, D, E, F, G, l, n, H, k int32
	var R, S, T, I, J, K, L, N, o, O, P, Q int64
	h = int32(*(*uint8)(unsafe.Add(i, uint32(l0)+4)))
	R = *(*int64)(unsafe.Add(i, uint32(h<<3)+uint32(_consts[5])))
	j = int32(*(*uint8)(unsafe.Add(i, uint32(l0)+8)))
	S = int64(*(*int32)(unsafe.Add(i, uint32(l0))))
	if uint32(h) <= 6 {
		e = j
		goto d
	}
	p = 255
	q = j & p
	r = 6
	switch (base.B2i32(uint32(r) < uint32(q)) - base.B2i32(uint32(q) < uint32(r))) & p {
	case 0:
		goto n
	case 1:
		goto o
	default:
		e = j
	}
d:
	a = 1
	s = a << (uint(h) % 32)
	if s&10578 != 0 {
		goto p
	}
	if s&5281 != 0 {
		goto q
	}
	b = 0
r:
	switch e&255 - 1 {
	case 0:
		f = 0
		g = b
		goto b
	case 1:
		C = b
		goto e
	case 2:
		z = b
		A = 59
		goto f
	case 3:
		t = b
		goto g
	case 4:
		u = b
		goto h
	case 5:
		c = 148
		d = b
		goto a
	case 6:
		B = b
		goto i
	case 7:
		v = b
		goto j
	case 8:
		w = b
		goto k
	case 9:
		x = b
		goto l
	case 10:
		y = b
		goto m
	default:
		E = b
	}
s:
	F = 325
	G = e & 255
	if uint32(G) <= 3 {
		goto t
	}
	l = base.I32_extend8_s(E) + F
u:
	if uint32(G) < 6 {
		k = l
		goto c
	}
	n = l
v:
	if 6 < uint32(h) {
		goto w
	}
	H = n
x:
	k = H
c:
	T = int64(*(*uint8)(unsafe.Add(i, uint32(l0)+9)))
	I = S*235 - 234
	J = 19
	K = base.I64_div_s(I, J)
	L = 63
	N = ((I-K*J)>>(uint(L)%64)+K)*765433 + 31524
	o = 181440
	O = base.I64_div_s(N, o)
	P = N - O*o
	Q = P >> (uint(L) % 64)
	return T + (R + (Q+O+base.I64_extend_i32_u(base.B2i32(174959 < Q&o+P)))*7 + base.I64_extend_i32_u(k)&65535) - 1373430
b:
	if 3 < uint32(e&255) {
		goto y
	}
	D = 0
z:
	k = f + base.I32_extend8_s(D)
	goto c
e:
	f = 30
	g = C
	goto b
a:
	n = c + base.I32_extend8_s(d)
	goto v
i:
	c = 177
	d = B
	goto a
f:
	f = A
	g = z
	goto b
m:
	c = 295
	d = y
	goto a
l:
	c = 266
	d = x
	goto a
k:
	c = 236
	d = w
	goto a
j:
	c = 207
	d = v
	goto a
h:
	f = 118
	g = u
	goto b
g:
	f = 89
	g = t
	goto b
p:
	switch e&255 - 1 {
	case 0:
		f = 0
		g = a
		goto b
	case 1:
		C = a
		goto e
	case 2:
		z = a
		A = 60
		goto f
	case 3:
		t = a
		goto g
	case 4:
		u = a
		goto h
	case 5:
		c = 148
		d = a
		goto a
	case 6:
		B = a
		goto i
	case 7:
		v = a
		goto j
	case 8:
		w = a
		goto k
	case 9:
		x = a
		goto l
	case 10:
		y = a
		goto m
	default:
		E = a
		goto s
	}
n:
	k = base.I32_extend8_s(base.I32_wrap_i64(int64(base.Ui64(int64(561859014951423))>>(uint(base.I64_extend_i32_u(h-7)&255<<3)%64)))) + 148
	goto c
o:
	e = j - 1
	goto d
q:
	b = 255
	goto r
y:
	D = g
	goto z
t:
	l = F
	goto u
w:
	H = n + 30
	goto x
}
func Fn378(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var p, ah, q, i, j, n, ai, aj, k, r, g, s, h, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, b, c, Q, l, o, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, e, f, ag int32
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	q = p - ah
	if q&255 != 0 {
		goto c
	}
	if p&1 != 0 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if o != 128 {
		goto e
	}
	if l != 128 {
		goto f
	}
	R = 0
g:
	m.StepsLeft = d
	return R
c:
	ag = q
h:
	m.StepsLeft = d
	return ag
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(i) < uint32(j) {
		goto i
	}
	n = j
j:
	if n != 0 {
		goto k
	}
l:
	m.StepsLeft = d
	return base.B2i32(uint32(i) < uint32(j)) - base.B2i32(uint32(j) < uint32(i))
m:
	m.StepsLeft = d
	return base.B2i32(uint32(c) < uint32(b)) - base.B2i32(uint32(b) < uint32(c))
i:
	n = i
	goto j
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = 0
	r = n
n:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	g = k + aj
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = k + ai
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if s != t {
		b = s
		c = t
		goto b
	}
	u = 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g+u))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h+u))))
	if v != w {
		b = v
		c = w
		goto b
	}
	x = 2
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g+x))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h+x))))
	if y != z {
		b = y
		c = z
		goto b
	}
	A = 3
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g+A))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h+A))))
	if B != C {
		b = B
		c = C
		goto b
	}
	D = 4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g+D))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h+D))))
	if E != F {
		b = E
		c = F
		goto b
	}
	G = 5
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g+G))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h+G))))
	if H != I {
		b = H
		c = I
		goto b
	}
	J = 6
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g+J))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h+J))))
	if K != L {
		b = K
		c = L
		goto b
	}
	N = 7
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g+N))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h+N))))
	if O == P {
		goto o
	}
	b = O
	c = P
b:
	if b != c {
		goto m
	}
o:
	Q = r - 1
	if Q != 0 {
		k = k + 8
		r = Q
		goto n
	}
	goto l
p:
	if l != o {
		e = l
		f = o
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if S != T {
		e = T
		f = S
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if U != V {
		e = V
		f = U
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if W != X {
		e = X
		f = W
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if Y != Z {
		e = Z
		f = Y
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if aa != ab {
		e = ab
		f = aa
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if ac != ad {
		e = ad
		f = ac
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ae != af {
		e = af
		f = ae
		goto a
	}
	m.StepsLeft = d
	return 0
e:
	if l != 128 {
		goto p
	}
	m.StepsLeft = d
	return 1
f:
	R = -1
	goto g
a:
	ag = base.B2i32(uint32(e) < uint32(f)) - base.B2i32(uint32(f) < uint32(e))
	goto h
}
func Fn407(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, d, i, az, C, r, V, aA, s, D, E, W, aB, X, Y, Z int32
	var g, F, aa, ab, aC, o, G, f, k, p, t, u, ac, H, l, ad int32
	var ae, af, ag, ah, ai, aj, v, ak, w, aD, aE, al, x, q, j, am int32
	var aF, y, aG, n, e, aH, an, h, aI, I, ao, J, K, z, L, N int32
	var A, O, P, Q, R, S, ap, aq, aJ, B, T, ar, aK, as, at, au int32
	var U, aL, c int32
	var aM, aN, av, aw, ax int64
	_, _ = az, aG
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	d = l0 + 116
	i = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	az = base.B2i32(10 < uint32(i))
	if 10 < uint32(i) {
		goto i
	}
	C = d
j:
	r = l0 + 120
	V = l0 + 196
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if 10 < uint32(i) {
		goto k
	}
	s = i
l:
	if s != 0 {
		goto m
	}
	g = 1
n:
	if 10 < uint32(i) {
		goto o
	}
	F = V
p:
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 10 < uint32(i) {
		goto q
	}
	ab = 10
r:
	if aa == ab {
		goto s
	}
	al = F
	x = aa
	q = C
t:
	j = base.B2i32(l2&1073741312 == 55296)
	if x == 0 {
		goto e
	}
	am = x << 3
	if am == 0 {
		goto e
	}
	base.MemoryCopy(m, q+8, q, am)
e:
	*(*int32)(unsafe.Add(a, uint32(al))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(q))) = l1
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	aG = base.B2i32(10 < uint32(y))
	if 10 < uint32(y) {
		goto u
	}
	n = y
v:
	if base.B2i32(uint32(g) < uint32(j))|base.B2i32(uint32(n) < uint32(g)) == 0 {
		goto w
	}
	U = 21663972
	aL = m.G0
	c = aL - 32
	m.G0 = c
	if uint32(j) <= uint32(n) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	aw = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | aw
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | aw
	m.StepsLeft = b - 1
	Fn197(m, 8389200, c+16, U)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	C = ay
	goto j
k:
	s = aA
	goto l
m:
	D = C + 4
	E = 0
	W = s << 3
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if aB&1073741312 != 55296 {
		Z = E
		goto z
	}
	X = 8
	Y = W - X
	if Y != 0 {
		D = D + X
		E = E + 1
		W = Y
		goto y
	}
	Z = s
z:
	g = Z + 1
	goto n
o:
	F = r
	goto p
q:
	ab = i
	goto r
s:
	aC = m.G0
	o = aC - 16
	m.G0 = o
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if 10 < uint32(f) {
		goto A
	}
	k = f
B:
	if k == -1 {
		goto f
	}
	if k != 0 {
		goto C
	}
	p = 0
D:
	if p == -1 {
		goto f
	}
	t = p + 1
	if uint32(t) < uint32(k) {
		goto E
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = 10
	if uint32(f) <= uint32(ac) {
		goto F
	}
	H = f
G:
	if 10 <= uint32(p) {
		goto H
	}
	if 11 <= uint32(f) {
		goto I
	}
c:
	m.G0 = o + 16
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	al = r
	x = aE
	q = aD
	goto t
a:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	goto c
g:
	ak = f << 3
	if ak == 0 {
		w = v
		goto a
	}
	base.MemoryCopy(m, v, d, ak)
	w = v
	goto a
I:
	ai = G << 3
	if ai != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = G
	aj = H << 3
	if base.B2i32(536870911 < uint32(f))|base.B2i32(2147483645 <= uint32(aj)) == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, o+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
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
A:
	k = G
	goto B
C:
	p = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(k)) % 32))
	goto D
F:
	H = ac
	goto G
H:
	if f == t {
		goto c
	}
	if 536870910 < uint32(p) {
		goto d
	}
	l = t << 3
	if 2147483644 < uint32(l) {
		goto d
	}
	if uint32(f) < 11 {
		goto M
	}
	if 536870911 < uint32(f) {
		goto d
	}
	if uint32(H<<3) < 2147483645 {
		goto N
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
	Fn193(m, 4, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	ah = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		v = ah
		goto g
	}
	goto b
N:
	if l == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	ag = Fn1064(m, u, l)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto b
	}
	w = ag
	goto a
M:
	if l == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	ad = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto b
	}
	v = ad
	goto g
P:
	ae = 0
	m.StepsLeft = b - 1
	af = Fn10868(m, 4, ae)
	a = m.M
	b = m.StepsLeft
	if af == ae {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	w = af
	goto a
J:
	base.MemoryCopy(m, d, u, ai)
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto c
u:
	n = aF
	goto v
w:
	e = g - j
	if 2 <= uint32(e) {
		goto Q
	}
R:
	m.StepsLeft = b
	return
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 10 < uint32(y) {
		goto S
	}
	an = d
T:
	h = j<<3 + an
	if 21 <= uint32(e) {
		goto U
	}
	O = h
	Q = h + 8
	S = 0
	A = O
	P = Q
	R = S
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aq = int32(uint32(ap) >> 24)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	if uint32(aq) < uint32(aJ) {
		goto W
	}
X:
	at = 8
	au = P + at
	if au != h+e<<3 {
		O = P
		Q = au
		S = R + at
		A = O
		P = Q
		R = S
		goto V
	}
	goto R
S:
	an = aH
	goto T
U:
	aI = m.G0
	I = aI - 4096
	m.G0 = I
	ao = 1000000
	if uint32(ao) <= uint32(e) {
		goto Y
	}
	J = e
Z:
	K = e - int32(uint32(e)>>1)
	if uint32(K) < uint32(J) {
		goto aa
	}
	z = K
ab:
	if 513 <= uint32(z) {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn435(m, h, e, I, 512, base.B2i32(uint32(e) < 65))
	a = m.M
	b = m.StepsLeft
ad:
	m.G0 = I + 4096
	m.StepsLeft = b
	return
ae:
	m.StepsLeft = b - 1
	Fn193(m, 4, L)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	J = ao
	goto Z
aa:
	z = J
	goto ab
ac:
	if 536870911 < uint32(K) {
		goto h
	}
	L = z << 3
	if 2147483645 <= uint32(L) {
		goto h
	}
	m.StepsLeft = b - 1
	N = Fn1061(m, L)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn435(m, h, e, N, z, base.B2i32(uint32(e) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto ad
W:
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(A)+12)))
	B = R
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = h + B
	aN = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(T+8))) = aN
	if B == 0 {
		as = h
		goto ag
	}
	ar = B - 8
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(T-5))))
	if uint32(aq) < uint32(aK) {
		B = ar
		goto af
	}
	as = h + ar + 8
ag:
	*(*int64)(unsafe.Add(a, uint32(as))) = base.I64_extend_i32_u(ap) | aM<<32
	goto X
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	ax = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | ax
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | ax
	m.StepsLeft = b - 1
	Fn197(m, 8389257, c+16, U)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if base.B2i32(uint32(j) <= uint32(g))|base.B2i32(uint32(n) < uint32(g)) != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	av = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | av
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | av
	m.StepsLeft = b - 1
	Fn197(m, 8389105, c+16, U)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn411(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, h, f, w, T, g, i, x, q, U, j, y, V, W, X, Y int32
	var Z, z, A, B, aa, ab, ac, n, ad, r, ae, C, D, E, k, F int32
	var s, af, G, ag, H, ah, I, ai, aj, ak, al, J, K, am, an, o int32
	var l, L, N, ao, p, ap, t, aq, O, u, v, ar, c, as, d, at int32
	var e int32
	var au, P, Q, R int64
	_, _, _ = Z, ad, ap
	S = m.G0
	h = S - 16
	m.G0 = h
	f = l1 + 116
	w = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	if 10 < uint32(g) {
		goto e
	}
	i = g
f:
	if i != l2+1 {
		goto g
	}
	if l2 == -1 {
		goto h
	}
	Z = base.B2i32(10 < uint32(g))
	if 10 < uint32(g) {
		goto i
	}
	z = 196
j:
	*(*int32)(unsafe.Add(a, uint32(l1+z))) = l2
	if 10 < uint32(g) {
		goto k
	}
	A = f
l:
	B = l2<<3 + A
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	ab = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	Fn422(m, l1, aa, ab)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	ad = base.B2i32(10 < uint32(n))
	if 10 < uint32(n) {
		goto m
	}
	r = n
n:
	if uint32(r) <= uint32(l2) {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 10 < uint32(n) {
		goto p
	}
	C = f
q:
	u = C
b:
	au = *(*int64)(unsafe.Add(a, uint32(u+l2<<3)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = au
	v = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = h + 16
	m.StepsLeft = b
	return
r:
	at = m.G0
	e = at - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	R = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+8) | R
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+12) | R
	m.StepsLeft = b - 1
	Fn197(m, 8389145, e+16, 21663840)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	as = m.G0
	d = as - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	Q = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+8) | Q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+12) | Q
	m.StepsLeft = b - 1
	Fn197(m, 8389145, d+16, 21663824)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ar = m.G0
	c = ar - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	P = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+8) | P
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+12) | P
	m.StepsLeft = b - 1
	Fn197(m, 8389145, c+16, 21663856)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn197(m, 25311940, 59, 25311972)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if o == 1114112 {
		v = x
		goto c
	}
	if l&1073741312 == 55296 {
		goto t
	}
	L = 0
u:
	if l&1073741568 == 55552 {
		goto v
	}
	N = L | o
w:
	m.StepsLeft = b - 1
	Fn422(m, l1, N, l)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	ap = base.B2i32(10 < uint32(p))
	if 10 < uint32(p) {
		goto x
	}
	t = p
y:
	if uint32(t) <= uint32(l2) {
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 10 < uint32(p) {
		goto z
	}
	O = f
A:
	u = O
	goto b
B:
	E = h + 8
	k = l1 + 88
	F = j & 65535
	if 56319 < uint32(F) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if s == af {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if G&64512 != 56320 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 2
	ag = *(*int32)(unsafe.Add(a, uint32(k)+8))
	H = F<<10 + G - 56613888
	m.StepsLeft = b - 1
	ah = Fn256(m, ag, H)
	a = m.M
	b = m.StepsLeft
	J = H
	K = ah
C:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(E))) = J
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	o = am
	l = an
	goto d
D:
	if uint32(i) <= uint32(l2) {
		goto s
	}
	if 10 < uint32(g) {
		goto E
	}
	D = f
F:
	u = D
	goto b
e:
	i = T
	goto f
g:
	if l2 != i {
		goto D
	}
	x = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if q == U {
		v = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = q + 2
	j = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if 63487 < uint32((j - -8192)&65535) {
		goto B
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	V = *(*int32)(unsafe.Add(a, uint32(y)+16))
	W = *(*int32)(unsafe.Add(a, uint32(y)+4))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W+int32(uint32(j)>>5)&2046))))
	Y = *(*int32)(unsafe.Add(a, uint32(V+(X+j&63)<<2)))
	o = j
	l = Y
	goto d
i:
	z = 120
	goto j
k:
	A = w
	goto l
m:
	r = ac
	goto n
p:
	C = ae
	goto q
E:
	D = w
	goto F
a:
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+2046)))
	ak = *(*int32)(unsafe.Add(a, uint32(I)+16))
	al = *(*int32)(unsafe.Add(a, uint32(aj<<2+ak+244)))
	J = 65533
	K = al
	goto C
t:
	L = l << 24
	goto u
v:
	N = o | -16777216
	goto w
x:
	t = ao
	goto y
z:
	O = aq
	goto A
}
func Fn442(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, d, i, az, C, r, V, aA, s, D, E, W, aB, X, Y, Z int32
	var g, F, aa, ab, aC, o, G, f, k, p, t, u, ac, H, l, ad int32
	var ae, af, ag, ah, ai, aj, v, ak, w, aD, aE, al, x, q, j, am int32
	var aF, y, aG, n, e, aH, an, h, aI, I, ao, J, K, z, L, N int32
	var A, O, P, Q, R, S, ap, aq, aJ, B, T, ar, aK, as, at, au int32
	var U, aL, c int32
	var aM, aN, av, aw, ax int64
	_, _ = az, aG
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	d = l0 + 116
	i = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	az = base.B2i32(10 < uint32(i))
	if 10 < uint32(i) {
		goto i
	}
	C = d
j:
	r = l0 + 120
	V = l0 + 196
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if 10 < uint32(i) {
		goto k
	}
	s = i
l:
	if s != 0 {
		goto m
	}
	g = 1
n:
	if 10 < uint32(i) {
		goto o
	}
	F = V
p:
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 10 < uint32(i) {
		goto q
	}
	ab = 10
r:
	if aa == ab {
		goto s
	}
	al = F
	x = aa
	q = C
t:
	j = base.B2i32(l2&1073741312 == 55296)
	if x == 0 {
		goto e
	}
	am = x << 3
	if am == 0 {
		goto e
	}
	base.MemoryCopy(m, q+8, q, am)
e:
	*(*int32)(unsafe.Add(a, uint32(al))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(q))) = l1
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	aG = base.B2i32(10 < uint32(y))
	if 10 < uint32(y) {
		goto u
	}
	n = y
v:
	if base.B2i32(uint32(g) < uint32(j))|base.B2i32(uint32(n) < uint32(g)) == 0 {
		goto w
	}
	U = 21663972
	aL = m.G0
	c = aL - 32
	m.G0 = c
	if uint32(j) <= uint32(n) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	aw = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | aw
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | aw
	m.StepsLeft = b - 1
	Fn197(m, 8389200, c+16, U)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	C = ay
	goto j
k:
	s = aA
	goto l
m:
	D = C + 4
	E = 0
	W = s << 3
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if aB&1073741312 != 55296 {
		Z = E
		goto z
	}
	X = 8
	Y = W - X
	if Y != 0 {
		D = D + X
		E = E + 1
		W = Y
		goto y
	}
	Z = s
z:
	g = Z + 1
	goto n
o:
	F = r
	goto p
q:
	ab = i
	goto r
s:
	aC = m.G0
	o = aC - 16
	m.G0 = o
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if 10 < uint32(f) {
		goto A
	}
	k = f
B:
	if k == -1 {
		goto f
	}
	if k != 0 {
		goto C
	}
	p = 0
D:
	if p == -1 {
		goto f
	}
	t = p + 1
	if uint32(t) < uint32(k) {
		goto E
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = 10
	if uint32(f) <= uint32(ac) {
		goto F
	}
	H = f
G:
	if 10 <= uint32(p) {
		goto H
	}
	if 11 <= uint32(f) {
		goto I
	}
c:
	m.G0 = o + 16
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	al = r
	x = aE
	q = aD
	goto t
a:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	goto c
g:
	ak = f << 3
	if ak == 0 {
		w = v
		goto a
	}
	base.MemoryCopy(m, v, d, ak)
	w = v
	goto a
I:
	ai = G << 3
	if ai != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = G
	aj = H << 3
	if base.B2i32(536870911 < uint32(f))|base.B2i32(2147483645 <= uint32(aj)) == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, o+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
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
A:
	k = G
	goto B
C:
	p = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(k)) % 32))
	goto D
F:
	H = ac
	goto G
H:
	if f == t {
		goto c
	}
	if 536870910 < uint32(p) {
		goto d
	}
	l = t << 3
	if 2147483644 < uint32(l) {
		goto d
	}
	if uint32(f) < 11 {
		goto M
	}
	if 536870911 < uint32(f) {
		goto d
	}
	if uint32(H<<3) < 2147483645 {
		goto N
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
	Fn193(m, 4, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	ah = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		v = ah
		goto g
	}
	goto b
N:
	if l == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	ag = Fn1064(m, u, l)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto b
	}
	w = ag
	goto a
M:
	if l == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	ad = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto b
	}
	v = ad
	goto g
P:
	ae = 0
	m.StepsLeft = b - 1
	af = Fn10868(m, 4, ae)
	a = m.M
	b = m.StepsLeft
	if af == ae {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	w = af
	goto a
J:
	base.MemoryCopy(m, d, u, ai)
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto c
u:
	n = aF
	goto v
w:
	e = g - j
	if 2 <= uint32(e) {
		goto Q
	}
R:
	m.StepsLeft = b
	return
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 10 < uint32(y) {
		goto S
	}
	an = d
T:
	h = j<<3 + an
	if 21 <= uint32(e) {
		goto U
	}
	O = h
	Q = h + 8
	S = 0
	A = O
	P = Q
	R = S
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aq = int32(uint32(ap) >> 24)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	if uint32(aq) < uint32(aJ) {
		goto W
	}
X:
	at = 8
	au = P + at
	if au != h+e<<3 {
		O = P
		Q = au
		S = R + at
		A = O
		P = Q
		R = S
		goto V
	}
	goto R
S:
	an = aH
	goto T
U:
	aI = m.G0
	I = aI - 4096
	m.G0 = I
	ao = 1000000
	if uint32(ao) <= uint32(e) {
		goto Y
	}
	J = e
Z:
	K = e - int32(uint32(e)>>1)
	if uint32(K) < uint32(J) {
		goto aa
	}
	z = K
ab:
	if 513 <= uint32(z) {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn460(m, h, e, I, 512, base.B2i32(uint32(e) < 65))
	a = m.M
	b = m.StepsLeft
ad:
	m.G0 = I + 4096
	m.StepsLeft = b
	return
ae:
	m.StepsLeft = b - 1
	Fn193(m, 4, L)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	J = ao
	goto Z
aa:
	z = J
	goto ab
ac:
	if 536870911 < uint32(K) {
		goto h
	}
	L = z << 3
	if 2147483645 <= uint32(L) {
		goto h
	}
	m.StepsLeft = b - 1
	N = Fn1061(m, L)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn460(m, h, e, N, z, base.B2i32(uint32(e) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto ad
W:
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(A)+12)))
	B = R
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = h + B
	aN = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(T+8))) = aN
	if B == 0 {
		as = h
		goto ag
	}
	ar = B - 8
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(T-5))))
	if uint32(aq) < uint32(aK) {
		B = ar
		goto af
	}
	as = h + ar + 8
ag:
	*(*int64)(unsafe.Add(a, uint32(as))) = base.I64_extend_i32_u(ap) | aM<<32
	goto X
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	ax = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | ax
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | ax
	m.StepsLeft = b - 1
	Fn197(m, 8389257, c+16, U)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if base.B2i32(uint32(j) <= uint32(g))|base.B2i32(uint32(n) < uint32(g)) != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	av = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | av
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | av
	m.StepsLeft = b - 1
	Fn197(m, 8389105, c+16, U)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn485(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, e, j, w, q, r, s, t, x, u, k, N, y, z, A int32
	var d, B, v, O, f, C, P, l, D, Q, h, i, E, F, R, S int32
	var G, T, U, V, H, W, X, Y, g, Z, aa, n, o, p, I, ab int32
	var ac int32
	var ad, ae, af, J, ag, K int64
	L = m.G0
	c = L - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w != 0 {
		goto c
	}
	q = base.B2i32(j != 128)
d:
	if uint32(l1) <= uint32(q) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	B = 12
	J = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+B) | J
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | J
	v = 16
	O = m.G0
	f = O - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c + v
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 8623441
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 22688996
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + B
	P = m.G0
	l = P - v
	m.G0 = l
	D = f + 20
	ag = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = ag
	Q = m.G0
	h = Q - v
	m.G0 = h
	i = l + 4
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F&C != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	m.StepsLeft = b - 1
	Fn535(m, h, 25335264, V, W, X)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	I = l0 + 1
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(ac)
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn193(m, 1, 16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn193(m, 1, 16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+3))
	n = Z
	o = aa
	p = 0
	goto a
j:
	Y = m.G0
	g = Y - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	K = 154618822656
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(g+12) | K
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(g+8) | K
	m.StepsLeft = b - 1
	Fn197(m, 8623441, g+16, 22689012)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = e
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w != 0 {
		goto k
	}
	if j == 128 {
		goto i
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	m.StepsLeft = b - 1
	d = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if l1 == 0 {
		goto l
	}
	if d == 0 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(d)+3)) = r
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(A)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(j)
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = af
m:
	n = 2
	o = d
	p = 1
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	if uint32(e) < uint32(l1) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11168(m, c+16, 8, 1)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = s + l1<<3
	if uint32(e) <= uint32(l1) {
		goto b
	}
	x = (e - l1) << 3
	if x == 0 {
		goto b
	}
	base.MemoryCopy(m, t+8, t, x)
b:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(t))) = ad
	u = 1
	k = e + u
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(N) <= uint32(k) {
		n = k
		o = s
		p = u
		goto a
	}
	y = k << 3
	m.StepsLeft = b - 1
	z = Fn1064(m, s, y)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		n = k
		o = z
		p = u
		goto a
	}
	m.StepsLeft = b - 1
	Fn193(m, 1, y)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if d == 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(d)+11)) = r
	*(*uint16)(unsafe.Add(a, uint32(d)+9)) = uint16(A)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(j)
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ae
	goto m
f:
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = int32(uint32(F) >> 1)
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	m.StepsLeft = b - 1
	Fn535(m, h, 25335236, S, T, U)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn502(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bi, c, r, ao, bj, bk, bl, ap, s, bm, aq, ar, bn, bo, bp, as int32
	var o, bq, d, t, at, j, au, av, aw, br, u, v, ax, ay, az, bs int32
	var w, bt, bu, x, y, aA, bv, z, aB, bw, bx, A, B, aC, by, C int32
	var aD, bz, D, bA, bB, bC, bD, bE, e, E, aE, k, aF, aG, aH, bF int32
	var F, G, aI, aJ, aK, bG, H, bH, bI, I, J, aL, bJ, K, aM, bK int32
	var bL, L, N, aN, bM, O, aO, bN, P, h, aP, Q, aQ, aR, p, bO int32
	var bP, aS, q, bQ, f, R, aT, l, aU, aV, aW, bR, S, T, aX, aY int32
	var aZ, bS, U, bT, bU, V, W, a0, bV, X, a1, bW, bX, Y, Z, a2 int32
	var bY, aa, a3, bZ, ab, b0, b1, b2, b3, b4, g, ac, a4, n, a5, a6 int32
	var a7, b5, ad, ae, a8, a9, ba, b6, af, b7, b8, ag, ah, bb, b9, ai int32
	var bc, ca, cb, aj, ak, bd, cc, al, be, cd, am, ce, cf, cg, ch, i int32
	var bf, bg, an, ci, cj, ck, cl, bh int32
	var cm, cn, co int64
	bi = m.G0
	c = bi - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	m.StepsLeft = b - 1
	ap = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, bj, 21520176, 1)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		an = ap
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
		s = 1
		if ap != 0 {
			h = s
		} else {
			bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if bm&128 != 0 {
				aq = *(*int32)(unsafe.Add(a, uint32(l1)))
				ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				bn = *(*int32)(unsafe.Add(a, uint32(ar)+12))
				m.StepsLeft = b - 1
				bo = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, aq, 21519898, 1)
				a = m.M
				b = m.StepsLeft
				if bo != 0 {
					h = s
				} else {
					bp = 1
					*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(bp)
					*(*int32)(unsafe.Add(a, uint32(c)+20)) = ar
					*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
					*(*int32)(unsafe.Add(a, uint32(c)+36)) = 21519904
					cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(c)+40)) = cm
					*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
					as = 16
					*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + as
					o = c + 32
					bq = m.G0
					d = bq - as
					m.G0 = d
					t = *(*int32)(unsafe.Add(a, uint32(c+12)))
					at = *(*int32)(unsafe.Add(a, uint32(o)+8))
					if at&33554432 == 0 {
						if at&67108864 != 0 {
							bx = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
							A = 3
							B = bx
							for {
								b--
								if b < 0 {
									b = base.StepsOut(m, b)
								}
								aC = 15
								by = int32(*(*uint8)(unsafe.Add(a, uint32(B&aC)+uint32(_consts[6]))))
								*(*uint8)(unsafe.Add(a, uint32(A+d+12))) = uint8(by)
								C = A - 1
								aD = int32(uint32(B)>>4) & aC
								if aD != 0 {
									A = C
									B = aD
									continue
								}
								break
								break
							}
							m.StepsLeft = b - 1
							bz = Fn255(m, o, 25338920, 2, C+d+13, 3-C)
							a = m.M
							b = m.StepsLeft
							D = bz
						} else {
							j = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
							if 10 <= uint32(j) {
								au = 100
								av = base.I32_div_u_s(j, au)
								aw = 1
								br = int32(*(*uint16)(unsafe.Add(a, uint32((j-av*au)&255<<(uint(aw)%32))+uint32(_consts[7]))))
								*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(br)
								u = aw
								v = av
							} else {
								u = 3
								v = j
							}
							if v != 0 {
								ax = 0
							} else {
								ax = j
							}
							if ax == 0 {
								ay = 1
								az = u - ay
								bs = int32(*(*uint8)(unsafe.Add(a, uint32(v<<(uint(ay)%32))+uint32(_consts[8]))))
								*(*uint8)(unsafe.Add(a, uint32(az+(d+11)))) = uint8(bs)
								w = az
							} else {
								w = u
							}
							m.StepsLeft = b - 1
							bt = Fn255(m, o, 1, 0, d+11+w, 3-w)
							a = m.M
							b = m.StepsLeft
							D = bt
						}
					} else {
						bu = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
						x = 3
						y = bu
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							aA = 15
							bv = int32(*(*uint8)(unsafe.Add(a, uint32(y&aA)+uint32(_consts[9]))))
							*(*uint8)(unsafe.Add(a, uint32(x+d+7))) = uint8(bv)
							z = x - 1
							aB = int32(uint32(y)>>4) & aA
							if aB != 0 {
								x = z
								y = aB
								continue
							}
							break
							break
						}
						m.StepsLeft = b - 1
						bw = Fn255(m, o, 25338920, 2, z+d+8, 3-z)
						a = m.M
						b = m.StepsLeft
						D = bw
					}
					m.G0 = d + 16
					if D != 0 {
						h = s
					} else {
						bA = *(*int32)(unsafe.Add(a, uint32(c)+32))
						bB = *(*int32)(unsafe.Add(a, uint32(c)+36))
						bC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
						m.StepsLeft = b - 1
						bD = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, bA, 21519893, 2)
						a = m.M
						b = m.StepsLeft
						h = bD
					}
				}
			} else {
				bE = m.G0
				e = bE - 16
				m.G0 = e
				E = *(*int32)(unsafe.Add(a, uint32(c+12)))
				aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				if aE&33554432 == 0 {
					if aE&67108864 != 0 {
						bL = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
						L = 3
						N = bL
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							aN = 15
							bM = int32(*(*uint8)(unsafe.Add(a, uint32(N&aN)+uint32(_consts[6]))))
							*(*uint8)(unsafe.Add(a, uint32(L+e+12))) = uint8(bM)
							O = L - 1
							aO = int32(uint32(N)>>4) & aN
							if aO != 0 {
								L = O
								N = aO
								continue
							}
							break
							break
						}
						m.StepsLeft = b - 1
						bN = Fn255(m, l1, 25338920, 2, O+e+13, 3-O)
						a = m.M
						b = m.StepsLeft
						P = bN
					} else {
						k = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
						if 10 <= uint32(k) {
							aF = 100
							aG = base.I32_div_u_s(k, aF)
							aH = 1
							bF = int32(*(*uint16)(unsafe.Add(a, uint32((k-aG*aF)&255<<(uint(aH)%32))+uint32(_consts[7]))))
							*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(bF)
							F = aH
							G = aG
						} else {
							F = 3
							G = k
						}
						if G != 0 {
							aI = 0
						} else {
							aI = k
						}
						if aI == 0 {
							aJ = 1
							aK = F - aJ
							bG = int32(*(*uint8)(unsafe.Add(a, uint32(G<<(uint(aJ)%32))+uint32(_consts[8]))))
							*(*uint8)(unsafe.Add(a, uint32(aK+(e+11)))) = uint8(bG)
							H = aK
						} else {
							H = F
						}
						m.StepsLeft = b - 1
						bH = Fn255(m, l1, 1, 0, e+11+H, 3-H)
						a = m.M
						b = m.StepsLeft
						P = bH
					}
				} else {
					bI = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
					I = 3
					J = bI
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						aL = 15
						bJ = int32(*(*uint8)(unsafe.Add(a, uint32(J&aL)+uint32(_consts[9]))))
						*(*uint8)(unsafe.Add(a, uint32(I+e+7))) = uint8(bJ)
						K = I - 1
						aM = int32(uint32(J)>>4) & aL
						if aM != 0 {
							I = K
							J = aM
							continue
						}
						break
						break
					}
					m.StepsLeft = b - 1
					bK = Fn255(m, l1, 25338920, 2, K+e+8, 3-K)
					a = m.M
					b = m.StepsLeft
					P = bK
				}
				m.G0 = e + 16
				h = P
			}
		}
		if r == 1 {
			an = h
		} else {
			aP = 1
			Q = ao + aP
			aQ = h
			aR = r - aP
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
				p = 1
				if aQ&p != 0 {
					i = p
				} else {
					bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if bO&128 != 0 {
						cn = *(*int64)(unsafe.Add(a, uint32(l1)))
						bP = 1
						*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(bP)
						*(*int64)(unsafe.Add(a, uint32(c)+16)) = cn
						*(*int32)(unsafe.Add(a, uint32(c)+36)) = 21519904
						co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(c)+40)) = co
						*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 31
						aS = 16
						*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + aS
						q = c + 32
						bQ = m.G0
						f = bQ - aS
						m.G0 = f
						R = *(*int32)(unsafe.Add(a, uint32(c+12)))
						aT = *(*int32)(unsafe.Add(a, uint32(q)+8))
						if aT&33554432 == 0 {
							if aT&67108864 != 0 {
								bX = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
								Y = 3
								Z = bX
								for {
									b--
									if b < 0 {
										b = base.StepsOut(m, b)
									}
									a2 = 15
									bY = int32(*(*uint8)(unsafe.Add(a, uint32(Z&a2)+uint32(_consts[6]))))
									*(*uint8)(unsafe.Add(a, uint32(Y+f+12))) = uint8(bY)
									aa = Y - 1
									a3 = int32(uint32(Z)>>4) & a2
									if a3 != 0 {
										Y = aa
										Z = a3
										continue
									}
									break
									break
								}
								m.StepsLeft = b - 1
								bZ = Fn255(m, q, 25338920, 2, aa+f+13, 3-aa)
								a = m.M
								b = m.StepsLeft
								ab = bZ
							} else {
								l = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
								if 10 <= uint32(l) {
									aU = 100
									aV = base.I32_div_u_s(l, aU)
									aW = 1
									bR = int32(*(*uint16)(unsafe.Add(a, uint32((l-aV*aU)&255<<(uint(aW)%32))+uint32(_consts[7]))))
									*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(bR)
									S = aW
									T = aV
								} else {
									S = 3
									T = l
								}
								if T != 0 {
									aX = 0
								} else {
									aX = l
								}
								if aX == 0 {
									aY = 1
									aZ = S - aY
									bS = int32(*(*uint8)(unsafe.Add(a, uint32(T<<(uint(aY)%32))+uint32(_consts[8]))))
									*(*uint8)(unsafe.Add(a, uint32(aZ+(f+11)))) = uint8(bS)
									U = aZ
								} else {
									U = S
								}
								m.StepsLeft = b - 1
								bT = Fn255(m, q, 1, 0, f+11+U, 3-U)
								a = m.M
								b = m.StepsLeft
								ab = bT
							}
						} else {
							bU = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
							V = 3
							W = bU
							for {
								b--
								if b < 0 {
									b = base.StepsOut(m, b)
								}
								a0 = 15
								bV = int32(*(*uint8)(unsafe.Add(a, uint32(W&a0)+uint32(_consts[9]))))
								*(*uint8)(unsafe.Add(a, uint32(V+f+7))) = uint8(bV)
								X = V - 1
								a1 = int32(uint32(W)>>4) & a0
								if a1 != 0 {
									V = X
									W = a1
									continue
								}
								break
								break
							}
							m.StepsLeft = b - 1
							bW = Fn255(m, q, 25338920, 2, X+f+8, 3-X)
							a = m.M
							b = m.StepsLeft
							ab = bW
						}
						m.G0 = f + 16
						if ab == 0 {
							ce = *(*int32)(unsafe.Add(a, uint32(c)+32))
							cf = *(*int32)(unsafe.Add(a, uint32(c)+36))
							cg = *(*int32)(unsafe.Add(a, uint32(cf)+12))
							m.StepsLeft = b - 1
							ch = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, ce, 21519893, 2)
							a = m.M
							b = m.StepsLeft
							i = ch
						} else {
							i = p
						}
					} else {
						b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
						b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						b2 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
						m.StepsLeft = b - 1
						b3 = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, b0, 21519886, 2)
						a = m.M
						b = m.StepsLeft
						if b3 != 0 {
							i = p
						} else {
							b4 = m.G0
							g = b4 - 16
							m.G0 = g
							ac = *(*int32)(unsafe.Add(a, uint32(c+12)))
							a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
							if a4&33554432 == 0 {
								if a4&67108864 != 0 {
									cb = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
									aj = 3
									ak = cb
									for {
										b--
										if b < 0 {
											b = base.StepsOut(m, b)
										}
										bd = 15
										cc = int32(*(*uint8)(unsafe.Add(a, uint32(ak&bd)+uint32(_consts[6]))))
										*(*uint8)(unsafe.Add(a, uint32(aj+g+12))) = uint8(cc)
										al = aj - 1
										be = int32(uint32(ak)>>4) & bd
										if be != 0 {
											aj = al
											ak = be
											continue
										}
										break
										break
									}
									m.StepsLeft = b - 1
									cd = Fn255(m, l1, 25338920, 2, al+g+13, 3-al)
									a = m.M
									b = m.StepsLeft
									am = cd
								} else {
									n = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
									if 10 <= uint32(n) {
										a5 = 100
										a6 = base.I32_div_u_s(n, a5)
										a7 = 1
										b5 = int32(*(*uint16)(unsafe.Add(a, uint32((n-a6*a5)&255<<(uint(a7)%32))+uint32(_consts[7]))))
										*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(b5)
										ad = a7
										ae = a6
									} else {
										ad = 3
										ae = n
									}
									if ae != 0 {
										a8 = 0
									} else {
										a8 = n
									}
									if a8 == 0 {
										a9 = 1
										ba = ad - a9
										b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae<<(uint(a9)%32))+uint32(_consts[8]))))
										*(*uint8)(unsafe.Add(a, uint32(ba+(g+11)))) = uint8(b6)
										af = ba
									} else {
										af = ad
									}
									m.StepsLeft = b - 1
									b7 = Fn255(m, l1, 1, 0, g+11+af, 3-af)
									a = m.M
									b = m.StepsLeft
									am = b7
								}
							} else {
								b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
								ag = 3
								ah = b8
								for {
									b--
									if b < 0 {
										b = base.StepsOut(m, b)
									}
									bb = 15
									b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ah&bb)+uint32(_consts[9]))))
									*(*uint8)(unsafe.Add(a, uint32(ag+g+7))) = uint8(b9)
									ai = ag - 1
									bc = int32(uint32(ah)>>4) & bb
									if bc != 0 {
										ag = ai
										ah = bc
										continue
									}
									break
									break
								}
								m.StepsLeft = b - 1
								ca = Fn255(m, l1, 25338920, 2, ai+g+8, 3-ai)
								a = m.M
								b = m.StepsLeft
								am = ca
							}
							m.G0 = g + 16
							i = am
						}
					}
				}
				bf = 1
				bg = aR - bf
				if bg != 0 {
					Q = Q + bf
					aQ = i
					aR = bg
					continue
				}
				break
				break
			}
			an = i
		}
	}
	if an == 0 {
		ci = *(*int32)(unsafe.Add(a, uint32(l1)))
		cj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ck = *(*int32)(unsafe.Add(a, uint32(cj)+12))
		m.StepsLeft = b - 1
		cl = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, ci, 21519901, 1)
		a = m.M
		b = m.StepsLeft
		bh = cl
	} else {
		bh = 1
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return bh
}
func Fn509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float32 {
	i := m.StepsLeft
	a := m.M
	var b, ad, ae, l, af, ag, n, ah, ai, o, aj, ak, p, al, am, q float32
	var an, ao, r, ap, aq, c, s, t, u, v, w, x, y, z, ar, as float32
	var A, at, au, B, av, aw, C, ax, ay, D, az, aA, E, aB, aC, F float32
	var aD, aE, G, aF, aG, H, I, J, K, L float32
	var N, O, P, Q, d, R, g, h, S, T, U, k, j, e, f, V int32
	var W, X, Y, Z, aa, ab, ac int32
	b = float32(0)
	N = l3 & 536870904
	O = 7
	P = l3 & O
	Q = l1 & O
	if uint32(P) < uint32(Q) {
		d = P
	} else {
		d = Q
	}
	if d == 0 {
		c = math.Float32frombits(uint32(0x80000000))
	} else {
		R = 2
		g = l2 + N<<(uint(R)%32)
		ad = *(*float32)(unsafe.Add(a, uint32(g)))
		h = l0 + l1&536870904<<(uint(R)%32)
		ae = *(*float32)(unsafe.Add(a, uint32(h)))
		l = base.F32_mul(ad, ae)
		if d == 1 {
			c = l
		} else {
			af = *(*float32)(unsafe.Add(a, uint32(g)+4))
			ag = *(*float32)(unsafe.Add(a, uint32(h)+4))
			n = base.F32_add(l, base.F32_mul(af, ag))
			if d == 2 {
				c = n
			} else {
				ah = *(*float32)(unsafe.Add(a, uint32(g)+8))
				ai = *(*float32)(unsafe.Add(a, uint32(h)+8))
				o = base.F32_add(n, base.F32_mul(ah, ai))
				if d == 3 {
					c = o
				} else {
					aj = *(*float32)(unsafe.Add(a, uint32(g)+12))
					ak = *(*float32)(unsafe.Add(a, uint32(h)+12))
					p = base.F32_add(o, base.F32_mul(aj, ak))
					if d == 4 {
						c = p
					} else {
						al = *(*float32)(unsafe.Add(a, uint32(g)+16))
						am = *(*float32)(unsafe.Add(a, uint32(h)+16))
						q = base.F32_add(p, base.F32_mul(al, am))
						if d == 5 {
							c = q
						} else {
							an = *(*float32)(unsafe.Add(a, uint32(g)+20))
							ao = *(*float32)(unsafe.Add(a, uint32(h)+20))
							r = base.F32_add(q, base.F32_mul(an, ao))
							if d == 6 {
								c = r
							} else {
								ap = *(*float32)(unsafe.Add(a, uint32(g)+24))
								aq = *(*float32)(unsafe.Add(a, uint32(h)+24))
								c = base.F32_add(r, base.F32_mul(ap, aq))
							}
						}
					}
				}
			}
		}
	}
	S = 3
	T = int32(uint32(N) >> (uint(S) % 32))
	U = int32(uint32(l1) >> (uint(S) % 32))
	if uint32(T) < uint32(U) {
		k = T
	} else {
		k = U
	}
	if k != 0 {
		j = 0
		s = b
		t = b
		u = b
		v = b
		w = b
		x = b
		y = b
		z = b
		for {
			i--
			if i < 0 {
				i = base.StepsOut(m, i)
			}
			e = l0 + j
			ar = *(*float32)(unsafe.Add(a, uint32(e)))
			f = l2 + j
			as = *(*float32)(unsafe.Add(a, uint32(f)))
			A = base.F32_add(s, base.F32_mul(ar, as))
			V = 28
			at = *(*float32)(unsafe.Add(a, uint32(e+V)))
			au = *(*float32)(unsafe.Add(a, uint32(f+V)))
			B = base.F32_add(w, base.F32_mul(at, au))
			W = 24
			av = *(*float32)(unsafe.Add(a, uint32(e+W)))
			aw = *(*float32)(unsafe.Add(a, uint32(f+W)))
			C = base.F32_add(x, base.F32_mul(av, aw))
			X = 20
			ax = *(*float32)(unsafe.Add(a, uint32(e+X)))
			ay = *(*float32)(unsafe.Add(a, uint32(f+X)))
			D = base.F32_add(y, base.F32_mul(ax, ay))
			Y = 16
			az = *(*float32)(unsafe.Add(a, uint32(e+Y)))
			aA = *(*float32)(unsafe.Add(a, uint32(f+Y)))
			E = base.F32_add(z, base.F32_mul(az, aA))
			Z = 12
			aB = *(*float32)(unsafe.Add(a, uint32(e+Z)))
			aC = *(*float32)(unsafe.Add(a, uint32(f+Z)))
			F = base.F32_add(t, base.F32_mul(aB, aC))
			aa = 8
			aD = *(*float32)(unsafe.Add(a, uint32(e+aa)))
			aE = *(*float32)(unsafe.Add(a, uint32(f+aa)))
			G = base.F32_add(u, base.F32_mul(aD, aE))
			ab = 4
			aF = *(*float32)(unsafe.Add(a, uint32(e+ab)))
			aG = *(*float32)(unsafe.Add(a, uint32(f+ab)))
			H = base.F32_add(v, base.F32_mul(aF, aG))
			ac = j + 32
			if k<<5 != ac {
				j = ac
				s = A
				t = F
				u = G
				v = H
				w = B
				x = C
				y = D
				z = E
				continue
			}
			break
			break
		}
		I = base.F32_add(B, F)
		J = base.F32_add(C, G)
		K = base.F32_add(D, H)
		L = base.F32_add(E, A)
	} else {
		I = b
		J = b
		K = b
		L = float32(0)
	}
	m.StepsLeft = i
	return base.F32_add(I, base.F32_add(J, base.F32_add(K, base.F32_add(c, L))))
}
func Fn695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, b, r, s, t, f, u, v, w, x, y, g, z, A, B, h int32
	var C, i, j, k, D, l, E, F, G, n, H, o, d, I, J, K int32
	var L, N, p, O, P, Q, R, e int32
	_, _ = y, D
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if r&1 == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	y = Fn805(m, b+32, l3+28)
	a = m.M
	c = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = 25946928
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[10]))))
	if A != -1 {
		goto d
	}
e:
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	h = B - 1
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32((C-i)>>2) <= uint32(h) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i+h<<2)))
	if j == 0 {
		goto a
	}
	k = b + 32
	m.StepsLeft = c - 1
	Fn806(m, k)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	D = Fn805(m, k, l3+28)
	a = m.M
	c = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = 25946984
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[12]))))
	if F != -1 {
		goto f
	}
g:
	G = *(*int32)(unsafe.Add(a, _consts[13]))
	n = G - 1
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32((H-o)>>2) <= uint32(n) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(o+n<<2)))
	if d == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn806(m, b+32)
	a = m.M
	c = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+24))
	m.StepsLeft = c - 1
	m.T0[J].(func(*base.Module, int32, int32))(m, b, d)
	a = m.M
	c = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+28))
	m.StepsLeft = c - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, b|12, d)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	N = Fn697(m, b+36, l2, b, b+24, j, l4, 1)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(base.B2i32(N == b))
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = int32(*(*int8)(unsafe.Add(a, uint32(b)+23)))
	if O < 0 {
		goto h
	}
i:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	if 0 <= Q {
		e = p
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn1062(m, R)
	a = m.M
	c = m.StepsLeft
	e = p
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return e
a:
	m.StepsLeft = c - 1
	Fn624(m, 8518371, 0)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	m.StepsLeft = c - 1
	f = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, b)
	a = m.M
	c = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	switch u {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(x)
	e = f
	goto b
k:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(w)
	e = f
	goto b
j:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(v)
	e = f
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b
	m.StepsLeft = c - 1
	Fn605(m, 25946928, b+44, 186)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b
	m.StepsLeft = c - 1
	Fn605(m, 25946984, b+44, 186)
	a = m.M
	c = m.StepsLeft
	goto g
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn1062(m, P)
	a = m.M
	c = m.StepsLeft
	goto i
}
func Fn714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, b, r, s, t, f, u, v, w, x, y, g, z, A, B, h int32
	var C, i, j, k, D, l, E, F, G, n, H, o, d, I, J, K int32
	var L, N, p, O, P, Q, R, e int32
	_, _ = y, D
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if r&1 == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	y = Fn805(m, b+32, l3+28)
	a = m.M
	c = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = 25946920
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[14]))))
	if A != -1 {
		goto d
	}
e:
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	h = B - 1
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32((C-i)>>2) <= uint32(h) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i+h<<2)))
	if j == 0 {
		goto a
	}
	k = b + 32
	m.StepsLeft = c - 1
	Fn806(m, k)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	D = Fn805(m, k, l3+28)
	a = m.M
	c = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = 25946992
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[16]))))
	if F != -1 {
		goto f
	}
g:
	G = *(*int32)(unsafe.Add(a, _consts[17]))
	n = G - 1
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32((H-o)>>2) <= uint32(n) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(o+n<<2)))
	if d == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn806(m, b+32)
	a = m.M
	c = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+24))
	m.StepsLeft = c - 1
	m.T0[J].(func(*base.Module, int32, int32))(m, b, d)
	a = m.M
	c = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+28))
	m.StepsLeft = c - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, b|12, d)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	N = Fn715(m, b+36, l2, b, b+24, j, l4, 1)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(base.B2i32(N == b))
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = int32(*(*int8)(unsafe.Add(a, uint32(b)+23)))
	if O < 0 {
		goto h
	}
i:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	if 0 <= Q {
		e = p
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn1062(m, R)
	a = m.M
	c = m.StepsLeft
	e = p
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return e
a:
	m.StepsLeft = c - 1
	Fn624(m, 8518371, 0)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	m.StepsLeft = c - 1
	f = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, b)
	a = m.M
	c = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	switch u {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(x)
	e = f
	goto b
k:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(w)
	e = f
	goto b
j:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(v)
	e = f
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b
	m.StepsLeft = c - 1
	Fn605(m, 25946920, b+44, 186)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b
	m.StepsLeft = c - 1
	Fn605(m, 25946992, b+44, 186)
	a = m.M
	c = m.StepsLeft
	goto g
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn1062(m, P)
	a = m.M
	c = m.StepsLeft
	goto i
}
func Fn726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var I, f, q, J, K, r, s, i, L, N, t, u, O, j, P, v int32
	var g, w, Q, x, k, y, z, l, c, h, n, A, o, B, R, d int32
	var S, C, T, D, U, E, F, p, V, G, H, W, e int32
	if l0 == l5 {
		goto d
	}
	if l0 != l6 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	t = int32(*(*int8)(unsafe.Add(a, uint32(l7)+11)))
	if t < 0 {
		goto e
	}
	u = t
f:
	if u == 0 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if O != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 159 < j-l8 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l10)))
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	*(*int32)(unsafe.Add(a, uint32(l9))) = j + 4
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l10))) = v
	m.StepsLeft = b
	return v
a:
	m.StepsLeft = b
	return e
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if I != 1 {
		goto i
	}
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(f)
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = q + 1
	J = 46
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	r = int32(*(*int8)(unsafe.Add(a, uint32(l7)+11)))
	if r < f {
		goto j
	}
	s = r
k:
	if s == 0 {
		e = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 159 < i-l8 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = i + 4
	L = *(*int32)(unsafe.Add(a, uint32(l10)))
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b
	return -1
j:
	s = K
	goto k
c:
	g = l11
	w = 28
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if l0 == Q {
		goto m
	}
	x = w - 1
	if x != 0 {
		g = g + 4
		w = x
		goto l
	}
	k = 0
n:
	if k != 0 {
		goto o
	}
	y = l11 + 112
p:
	z = y - l11
	l = z >> 2
	if 27 < l {
		goto q
	}
	c = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[18]))))
	switch z&-5 - 88 {
	case 0:
		goto r
	default:
	case 8:
		goto s
	}
	if uint32(c-97) < 26 {
		goto t
	}
	d = c
u:
	S = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if d != S {
		goto b
	}
	if uint32(d-65) < 26 {
		goto v
	}
	C = d
w:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(C)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if T != 1 {
		goto b
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(D)
	U = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	E = int32(*(*int8)(unsafe.Add(a, uint32(l7)+11)))
	if E < D {
		goto x
	}
	F = E
y:
	if F == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 159 < p-l8 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = p + 4
	V = *(*int32)(unsafe.Add(a, uint32(l10)))
	*(*int32)(unsafe.Add(a, uint32(p))) = V
b:
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = G + 1
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(c)
	H = 0
	if 21 < l {
		e = H
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l10)))
	*(*int32)(unsafe.Add(a, uint32(l10))) = W + 1
	e = H
	goto a
e:
	u = N
	goto f
g:
	m.StepsLeft = b
	return -1
h:
	m.StepsLeft = b
	return 0
m:
	k = g
	goto n
o:
	y = k
	goto p
q:
	m.StepsLeft = b
	return -1
r:
	R = 80
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(R)
	goto b
s:
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l3 != h {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l4))) = h + 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(c)
	m.StepsLeft = b
	return 0
z:
	n = int32(*(*int8)(unsafe.Add(a, uint32(h-1))))
	if uint32(n-97) < 26 {
		goto B
	}
	A = n
C:
	o = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if uint32(o-97) < 26 {
		goto D
	}
	B = o
E:
	if A != B {
		e = -1
		goto a
	}
	goto A
B:
	A = n & 95
	goto C
D:
	B = o & 95
	goto E
t:
	d = c & 95
	goto u
v:
	C = d | 32
	goto w
x:
	F = U
	goto y
}
func Fn1024(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, P, e, ar, g, Q, t, as, u, v, R, at, S, T, U, w int32
	var x, au, y, V, z, A, W, av, B, c, aw, X, ax, d, C, ay int32
	var h, Y, Z, az, j, aa, k, ab, ac, l, ad, f, D, ae, E, af int32
	var ag, ah, F, G, ai, H, aj, n, ak, i, o, I, J, al, aA, am int32
	var an, ao, K, L, aB, N, ap, p, O, aC, aD, aq int32
	var q, r int64
	s = 0
	if l0 == s {
		goto h
	}
	e = l0
i:
	ar = m.G0
	g = ar - 32
	q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(g))) = q
	Q = 0
	t = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if t == Q {
		B = Q
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if as != 0 {
		goto j
	}
	A = s
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = A + 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e+A))))
	if av == t {
		A = W
		goto k
	}
	B = W - 1
e:
	c = B + e
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aw == 0 {
		goto l
	}
	ax = m.G0
	d = ax - 32
	m.G0 = d
	C = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if C != 0 {
		goto m
	}
n:
	h = base.I32_extend8_s(C)
	Y = h & 255
	if Y != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	az = Fn1018(m, c)
	a = m.M
	b = m.StepsLeft
	o = az + c
c:
	p = o
d:
	m.G0 = d + 32
	O = c + (p - c)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aC != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
	aq = c
q:
	m.StepsLeft = b
	return aq
h:
	P = *(*int32)(unsafe.Add(a, _consts[21]))
	if P == 0 {
		aq = s
		goto q
	}
	e = P
	goto i
j:
	u = 8582552
	v = t
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = g + int32(uint32(v)>>3)&28
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = int32(int64(at) | int64(S<<(uint(v)%32)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if T != 0 {
		u = u + S
		v = T
		goto r
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if U == 0 {
		z = e
		goto f
	}
	w = e
	x = U
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(x)>>3)&28)))
	if int32(uint32(au)>>(uint(x)%32))&1 == 0 {
		z = w
		goto f
	}
	y = w + 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if V != 0 {
		w = y
		x = V
		goto s
	}
	z = y
f:
	B = z - e
	goto e
l:
	X = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = X
	m.StepsLeft = b
	return X
t:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	I = 8582552
	J = C
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = d + int32(uint32(J)>>3)&28
	aA = *(*int32)(unsafe.Add(a, uint32(al)))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = int32(int64(aA) | int64(am<<(uint(J)%32)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if an != 0 {
		I = I + am
		J = an
		goto u
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ao == 0 {
		p = c
		goto d
	}
	K = c
	L = ao
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(L)>>3)&28)))
	if int32(uint32(aB)>>(uint(L)%32))&1 != 0 {
		p = K
		goto d
	}
	N = K + 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ap != 0 {
		K = N
		L = ap
		goto v
	}
	p = N
	goto d
m:
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if ay != 0 {
		goto t
	}
	goto n
a:
	o = i
	goto c
b:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = -2139062144
	if (16843008-D|D)&ae != ae {
		H = f
		goto g
	}
	E = f
	af = D
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = af ^ Y*16843009
	ah = -2139062144
	if (16843008-ag|ag)&ah != ah {
		H = E
		goto g
	}
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	ai = -2139062144
	if (16843008-G|G)&ai == ai {
		E = F
		af = G
		goto w
	}
	H = F
g:
	aj = H - 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = aj + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ak == 0 {
		i = n
		goto a
	}
	if ak != h&255 {
		aj = n
		goto x
	}
	i = n
	goto a
y:
	j = c + 1
	if j&3 == 0 {
		goto z
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(aa == 0)|base.B2i32(aa == h&255) != 0 {
		i = j
		goto a
	}
	k = c + 2
	if k&3 == 0 {
		goto A
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(ab == 0)|base.B2i32(ab == h&255) != 0 {
		i = k
		goto a
	}
	ac = 3
	l = c + ac
	if l&ac == 0 {
		goto B
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(ad == 0)|base.B2i32(ad == h&255) != 0 {
		i = l
		goto a
	}
	f = c + 4
	goto b
o:
	if c&3 == 0 {
		f = c
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Z == 0 {
		goto C
	}
	if Z != h&255 {
		goto y
	}
	o = c
	goto c
C:
	o = c
	goto c
z:
	f = j
	goto b
A:
	f = k
	goto b
B:
	f = l
	goto b
p:
	*(*int32)(unsafe.Add(a, _consts[21])) = O + 1
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aD)
	m.StepsLeft = b
	return c
}
func Fn1058(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a7, a8, V, W, X, n, a9, ba, o, Y, c, p, q, Z, aa int32
	var d, r, bb, bc, ab, ac, ad, s, bd, be, t, ae, e, u, v, af int32
	var ag, w, ah, bf, ai, x, aj, ak, al, y, bg, bh, am, an, ao, z int32
	var bi, bj, A, ap, f, B, C, aq, ar, j, as, D, at, au, E, bk int32
	var bl, av, aw, ax, F, bm, bn, G, ay, g, H, I, az, aA, J, aB int32
	var K, bo, bp, aC, aD, aE, L, bq, br, N, aF, h, O, P, aG, aH int32
	var aI, bs, bt int32
	var aJ, bu, Q, aK, aL, aM, aN, bv, R, aO, aP, aQ, bw, aR, bx, S int64
	var aS, aT, aU, aV, aW, aX, by, T, aY, aZ, a0, k, a1, bz, U, a2 int64
	var a3, a4, i, bA, a5, bB, a6 int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if l != a7 {
		goto h
	}
	V = 0
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Q = bu + base.I64_extend_i32_s(W-X)
	if base.B2i32(base.B2i32(aJ == 0) == V)&base.B2i32(aJ <= Q) == V {
		goto i
	}
	o = W
	Y = X
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = Q + base.I64_extend_i32_s(Y-o)
	aa = -1
k:
	d = aa
l:
	switch d - 43 {
	case 0, 2:
		goto m
	default:
	}
	ai = d - 58
	x = d
	aj = 0
n:
	if uint32(ai) < 4294967286 {
		goto a
	}
	if 9 < uint32(x-48) {
		i = 0
		goto b
	}
	ak = x
	al = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if y != bg {
		goto p
	}
	am = 0
	aR = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = bx + base.I64_extend_i32_s(an-ao)
	if base.B2i32(base.B2i32(aR == 0) == am)&base.B2i32(aR <= S) == am {
		goto q
	}
	A = an
	ap = ao
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = S + base.I64_extend_i32_s(ap-A)
	ar = -1
s:
	j = ar
t:
	as = 48
	D = ak + al*10 - as
	at = j - as
	if base.B2i32(D < 214748364)&base.B2i32(uint32(at) <= 9) != 0 {
		ak = j
		al = D
		goto o
	}
	aV = base.I64_extend_i32_s(D)
	if 9 < uint32(at) {
		i = aV
		goto b
	}
	au = j
	aW = aV
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if E != bk {
		goto v
	}
	av = 0
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	by = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = by + base.I64_extend_i32_s(aw-ax)
	if base.B2i32(base.B2i32(aX == 0) == av)&base.B2i32(aX <= T) == av {
		goto w
	}
	G = aw
	ay = ax
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = G
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = T + base.I64_extend_i32_s(ay-G)
	aA = -1
y:
	J = aA
z:
	aB = J - 48
	k = base.I64_extend_i32_u(au) + aW*10 - 48
	if base.B2i32(uint32(aB) <= 9)&base.B2i32(k < 92233720368547758) != 0 {
		au = J
		aW = k
		goto u
	}
	if 9 < uint32(aB) {
		i = k
		goto b
	}
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if K != bo {
		goto B
	}
	aC = 0
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bz = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = bz + base.I64_extend_i32_s(aD-aE)
	if base.B2i32(base.B2i32(a1 == 0) == aC)&base.B2i32(a1 <= U) == aC {
		goto C
	}
	N = aD
	aF = aE
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = U + base.I64_extend_i32_s(aF-N)
	aH = -1
E:
	aI = aH
F:
	if uint32(aI-48) < 10 {
		goto A
	}
	i = k
b:
	bA = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if 0 <= bA {
		goto G
	}
H:
	if aj != 0 {
		goto I
	}
	a5 = i
J:
	a6 = a5
K:
	m.StepsLeft = b
	return a6
a:
	bB = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if bB < 0 {
		a6 = int64(-9223372036854775807 - 1)
		goto K
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bt - 1
	m.StepsLeft = b
	return int64(-9223372036854775807 - 1)
m:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if r != bb {
		goto L
	}
	ab = 0
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = bv + base.I64_extend_i32_s(ac-ad)
	if base.B2i32(base.B2i32(aN == 0) == ab)&base.B2i32(aN <= R) == ab {
		goto M
	}
	t = ac
	ae = ad
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = R + base.I64_extend_i32_s(ae-t)
	ag = -1
O:
	w = ag
P:
	ah = w - 58
	if base.B2i32(l1 == 0)|base.B2i32(4294967285 < uint32(ah)) != 0 {
		ai = ah
		x = w
		aj = base.B2i32(d == 45)
		goto n
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if bw < 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bf - 1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l + 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	d = a8
	goto l
Q:
	aK = Q + 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if aL == 0 {
		q = p
		goto c
	}
	aM = aL - aK
	if base.I64_extend_i32_s(p-c) <= aM {
		q = p
		goto c
	}
	q = c + base.I32_wrap_i64(aM)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = q
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = aK + base.I64_extend_i32_s(Z-c)
	if uint32(c) <= uint32(Z) {
		goto R
	}
S:
	aa = n
	goto k
i:
	m.StepsLeft = b - 1
	n = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= n {
		goto Q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = a9
	Y = ba
	goto j
R:
	*(*uint8)(unsafe.Add(a, uint32(c-1))) = uint8(n)
	goto S
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r + 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	w = bc
	goto P
T:
	aO = R + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if aP == 0 {
		v = u
		goto d
	}
	aQ = aP - aO
	if base.I64_extend_i32_s(u-e) <= aQ {
		v = u
		goto d
	}
	v = e + base.I32_wrap_i64(aQ)
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = v
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = aO + base.I64_extend_i32_s(af-e)
	if uint32(e) <= uint32(af) {
		goto U
	}
V:
	ag = s
	goto O
M:
	m.StepsLeft = b - 1
	s = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= s {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = bd
	ae = be
	goto N
U:
	*(*uint8)(unsafe.Add(a, uint32(e-1))) = uint8(s)
	goto V
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y + 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	j = bh
	goto t
W:
	aS = S + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if aT == 0 {
		C = B
		goto e
	}
	aU = aT - aS
	if base.I64_extend_i32_s(B-f) <= aU {
		C = B
		goto e
	}
	C = f + base.I32_wrap_i64(aU)
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = C
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = aS + base.I64_extend_i32_s(aq-f)
	if uint32(f) <= uint32(aq) {
		goto X
	}
Y:
	ar = z
	goto s
q:
	m.StepsLeft = b - 1
	z = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= z {
		goto W
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = bi
	ap = bj
	goto r
X:
	*(*uint8)(unsafe.Add(a, uint32(f-1))) = uint8(z)
	goto Y
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E + 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	J = bl
	goto z
Z:
	aY = T + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if aZ == 0 {
		I = H
		goto f
	}
	a0 = aZ - aY
	if base.I64_extend_i32_s(H-g) <= a0 {
		I = H
		goto f
	}
	I = g + base.I32_wrap_i64(a0)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = I
	az = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = aY + base.I64_extend_i32_s(az-g)
	if uint32(g) <= uint32(az) {
		goto aa
	}
ab:
	aA = F
	goto y
w:
	m.StepsLeft = b - 1
	F = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= F {
		goto Z
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = bm
	ay = bn
	goto x
aa:
	*(*uint8)(unsafe.Add(a, uint32(g-1))) = uint8(F)
	goto ab
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K + 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aI = bp
	goto F
ac:
	a2 = U + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if a3 == 0 {
		P = O
		goto g
	}
	a4 = a3 - a2
	if base.I64_extend_i32_s(O-h) <= a4 {
		P = O
		goto g
	}
	P = h + base.I32_wrap_i64(a4)
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = P
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = a2 + base.I64_extend_i32_s(aG-h)
	if uint32(h) <= uint32(aG) {
		goto ad
	}
ae:
	aH = L
	goto E
C:
	m.StepsLeft = b - 1
	L = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= L {
		goto ac
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	N = bq
	aF = br
	goto D
ad:
	*(*uint8)(unsafe.Add(a, uint32(h-1))) = uint8(L)
	goto ae
G:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bs - 1
	goto H
I:
	a5 = 0 - i
	goto J
}
func Fn1080(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var ae, c, t, af, ag, ah, h, u, f, v, i, j, w, x, y, z int32
	var ai, A, B, C, D, k, l, n, E, aj, F, G, H, d, ak, e int32
	var I, J, g, K, o, L, p, N, O, P, Q, al, R, S, T, U int32
	var V, q, r, s, W, X, am, Y, Z, aa, ab, ac, ad int32
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ae == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = -2
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	h = *(*int32)(unsafe.Add(a, uint32(ah)))
	u = h * -480352335
	if uint32(u) <= 1 {
		goto e
	}
	f = u & t
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	i = int32(uint32(f) >> (uint(v) % 32))
	j = *(*int32)(unsafe.Add(a, uint32(c+i<<2)))
	if j == 0 {
		goto a
	}
	w = 32 - v
	if c != 0 {
		goto g
	}
	x = 0
h:
	y = c + x<<2
	if f == j&-2 {
		goto i
	}
j:
	A = -1
	B = int32(int64(A<<(uint(w)%32)) ^ int64(A))
	C = B & (i + 1)
	D = *(*int32)(unsafe.Add(a, uint32(c+C<<2)))
	if D == 0 {
		goto a
	}
	k = 2
	l = D
	n = C
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == l&-2 {
		goto l
	}
m:
	F = (k + n) & B
	G = *(*int32)(unsafe.Add(a, uint32(c+F<<2)))
	if G != 0 {
		k = k + 1
		l = G
		n = F
		goto k
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
e:
	f = t
	goto f
g:
	x = int32(1) << (uint(w) % 32)
	goto h
b:
	if uint32(H) < 2 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ak == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = -2
	J = l2 * -480352335
	if uint32(J) <= 1 {
		goto n
	}
	g = J & I
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	o = int32(uint32(g) >> (uint(K) % 32))
	L = e + o<<2
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if p == 0 {
		goto a
	}
	N = 32 - K
	if e != 0 {
		goto p
	}
	O = 0
q:
	P = e + O<<2
	if g == p&-2 {
		goto r
	}
s:
	R = -1
	S = int32(int64(R<<(uint(N)%32)) ^ int64(R))
	T = S & (o + 1)
	U = e + T<<2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 0 {
		goto a
	}
	q = 2
	r = V
	s = T
	W = U
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == r&-2 {
		goto u
	}
c:
	Y = (q + s) & S
	Z = e + Y<<2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa != 0 {
		q = q + 1
		r = aa
		s = Y
		W = Z
		goto t
	}
	goto a
i:
	z = y + i*56
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if ai == h {
		H = j
		d = z
		goto b
	}
	goto j
l:
	E = y + n*56
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if aj == h {
		H = l
		d = E
		goto b
	}
	goto m
n:
	g = I
	goto o
p:
	O = int32(1) << (uint(N) % 32)
	goto q
d:
	if uint32(ab) < 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	m.StepsLeft = b
	return
r:
	Q = P + o<<3
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if al == l2 {
		ab = p
		ac = L
		ad = Q
		goto d
	}
	goto s
u:
	X = P + s<<3
	am = *(*int32)(unsafe.Add(a, uint32(X)))
	if am == l2 {
		ab = r
		ac = W
		ad = X
		goto d
	}
	goto c
	goto c
}
func Fn1084(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, n, I, J, W, K, g, h, o, L, N, p, d, X, O, Y int32
	var Z, e, f, c, i, q, aa, r, s, ab, ac, ad, ae, af, ag, ah int32
	var ai, j, t, aj, u, k, P, v, w, ak, Q, R, x, al, y, z int32
	var am, an, ao, ap, aq, ar, as, at, l, A, au, B, C, av, D, E int32
	var aw, S, T, U, ax, V, F, G int32
	if l1 != 1 {
		goto k
	}
	K = 16
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == l0+K {
		e = g
		f = K
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto l
	}
	if 268435455 < uint32(h) {
		goto b
	}
	o = 1
	L = 3
	N = h << (uint(L) % 32)
	e = g
	f = h<<(uint(o)%32) | base.B2i32(uint32(L) < uint32(o<<(uint(0-base.I32_clz(N-o))%32)-N))
a:
	c = f << 2
	m.StepsLeft = b - 1
	i = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	if l0+16 == e {
		goto m
	}
	if i == 0 {
		goto n
	}
	B = e
	C = i
o:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av == 0 {
		goto p
	}
	D = B
	E = C
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aw
	S = 4
	T = D + S
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(T) < uint32(U+ax<<2) {
		D = T
		E = E + S
		goto q
	}
	V = U
r:
	m.StepsLeft = b - 1
	Fn1062(m, V)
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
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p&1 != 0 {
		goto s
	}
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+74)) = uint8(Z)
	m.StepsLeft = b
	return 0
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = l1 + H
	if base.B2i32(uint32(n) < uint32(H))|base.B2i32(268435455 < uint32(n)) != 0 {
		goto b
	}
	I = 2
	J = (0 - base.I32_clz(n<<(uint(I)%32)-1)) & 31
	if uint32(J) < uint32(I) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = W
	f = int32(uint32(int32(1)<<(uint(J)%32)) >> 2)
	goto a
l:
	e = g
	f = 1
	goto a
s:
	d = p & -2
	if d != 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return 0
t:
	X = *(*int32)(unsafe.Add(a, uint32(d)+160))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = X + O
	m.StepsLeft = b - 1
	Fn1069(m, d, 129, 0)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = Y - O
	goto u
m:
	if i == 0 {
		goto v
	}
	u = e
	k = i
w:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P == 0 {
		F = k
		goto g
	}
	v = u
	w = k
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	Q = 4
	R = v + Q
	if uint32(R) < uint32(u+P<<2) {
		v = R
		w = w + Q
		goto x
	}
	F = k
	goto g
v:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q&1 == 0 {
		goto y
	}
	r = 0
	s = q & -2
	ab = *(*int32)(unsafe.Add(a, uint32(s)+112))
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
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+73)) = uint8(aa)
	m.StepsLeft = b
	return 0
C:
	if t == 0 {
		G = r
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = aj
	k = t
	goto w
i:
	goto C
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
z:
	m.StepsLeft = b - 1
	ai = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	j = ai
	goto d
B:
	m.StepsLeft = b - 1
	ah = Fn1064(m, r, c)
	a = m.M
	b = m.StepsLeft
	j = ah
	goto d
A:
	m.StepsLeft = b - 1
	ag = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	j = ag
	goto d
n:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x&1 == 0 {
		goto D
	}
	y = 0
	z = x & -2
	am = *(*int32)(unsafe.Add(a, uint32(z)+112))
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an+172)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+112))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+968))
	if aq != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, am+832)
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
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
D:
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+73)) = uint8(al)
	m.StepsLeft = b
	return 0
H:
	if A == 0 {
		G = y
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = au
	C = A
	goto o
j:
	goto H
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
E:
	m.StepsLeft = b - 1
	at = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	l = at
	goto f
G:
	m.StepsLeft = b - 1
	as = Fn1064(m, y, c)
	a = m.M
	b = m.StepsLeft
	l = as
	goto f
F:
	m.StepsLeft = b - 1
	ar = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	l = ar
	goto f
p:
	V = B
	goto r
}
func Fn1105(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, f, d, Q, k, D, l, R, n, E, S, g, F, G, o, T int32
	var p, q, r, e, U, H, V, W, s, t, c, h, I, u, X, v int32
	var Y, J, Z, aa, ab, ac, ad, ae, af, i, w, ag, x, K, L, N int32
	var y, ah, z, ai, aj, ak, al, am, an, ao, ap, j, A, O, P, B int32
	_ = Q
	C = 0
	if l1 != 1 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if S == l0+20 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(g-1073741821) < 3221225474 {
		goto a
	}
	F = g + 1
	if F == 0 {
		goto a
	}
	G = 0
	o = G - base.I32_clz(F-1)
	T = base.B2i32(28 < uint32(o&31))
	if T == G {
		goto m
	}
n:
	if g != 0 {
		goto o
	}
	c = 1
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == l0+20 {
		goto p
	}
	m.StepsLeft = b - 1
	N = Fn1064(m, h, c)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto q
	}
	O = N
r:
	P = O
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	B = 1
g:
	m.StepsLeft = b
	return B
o:
	s = 1
	t = g << (uint(s) % 32)
	c = t | base.B2i32(t != s<<(uint(0-base.I32_clz(t-s))%32))
	goto b
a:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r&1 != 0 {
		goto t
	}
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+74)) = uint8(W)
	m.StepsLeft = b
	return 0
h:
	if q != 0 {
		c = q
		goto b
	}
	goto a
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = l1 + f
	if 1073741821 < uint32(d) {
		goto a
	}
	Q = base.B2i32(uint32(d) < uint32(f))
	if uint32(d) < uint32(f) {
		goto a
	}
	if uint32(d) < uint32(f) {
		goto u
	}
	k = d
v:
	if k < 0 {
		goto a
	}
	D = 0
	l = D - base.I32_clz(k-1)
	R = base.B2i32(28 < uint32(l&31))
	if R == D {
		goto w
	}
x:
	if 1073741823 < uint32(d) {
		goto a
	}
	E = 1
	c = E << (uint(0-base.I32_clz(d-E)) % 32)
	goto b
u:
	k = 0
	goto v
w:
	if 28 < uint32(l&31) {
		goto y
	}
	n = int32(8) << (uint(l) % 32)
z:
	if uint32(n) < 134217729 {
		q = n
		goto h
	}
	goto x
y:
	n = 0
	goto z
l:
	c = 128
	goto b
m:
	if 28 < uint32(o&31) {
		goto A
	}
	p = int32(8) << (uint(o) % 32)
B:
	if uint32(p) < 134217729 {
		q = p
		goto h
	}
	goto n
A:
	p = 0
	goto B
t:
	e = r & -2
	if e != 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return 0
C:
	U = *(*int32)(unsafe.Add(a, uint32(e)+160))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = U + H
	m.StepsLeft = b - 1
	Fn1069(m, e, 129, 0)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(e)+160))
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = V - H
	goto D
p:
	m.StepsLeft = b - 1
	I = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto E
	}
	x = I
	K = h
F:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if L != 0 {
		goto G
	}
H:
	P = x
	goto s
E:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u&1 == 0 {
		goto I
	}
	v = u & -2
	Y = *(*int32)(unsafe.Add(a, uint32(v)+112))
	J = 0
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z+172)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+112))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+968))
	if ac != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, Y+832)
	a = m.M
	b = m.StepsLeft
	switch J {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
I:
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+73)) = uint8(X)
	m.StepsLeft = b
	return 0
M:
	if w == 0 {
		B = C
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = w
	K = ag
	goto F
i:
	goto M
c:
	w = 0
	goto i
d:
	if i != 0 {
		w = i
		goto i
	}
	if v == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, v)
	a = m.M
	b = m.StepsLeft
	goto c
J:
	m.StepsLeft = b - 1
	af = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	i = af
	goto d
L:
	m.StepsLeft = b - 1
	ae = Fn1064(m, J, c)
	a = m.M
	b = m.StepsLeft
	i = ae
	goto d
K:
	m.StepsLeft = b - 1
	ad = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	i = ad
	goto d
G:
	base.MemoryCopy(m, x, K, L)
	goto H
q:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y&1 == 0 {
		goto N
	}
	z = y & -2
	ai = *(*int32)(unsafe.Add(a, uint32(z)+112))
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj+172)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+112))
	am = *(*int32)(unsafe.Add(a, uint32(al)+968))
	if am != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, ai+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+73)) = uint8(ah)
	m.StepsLeft = b
	return 0
R:
	if A == 0 {
		B = C
		goto g
	}
	O = A
	goto r
j:
	goto R
e:
	A = 0
	goto j
f:
	if j != 0 {
		A = j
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
O:
	m.StepsLeft = b - 1
	ap = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	j = ap
	goto f
Q:
	m.StepsLeft = b - 1
	ao = Fn1064(m, h, c)
	a = m.M
	b = m.StepsLeft
	j = ao
	goto f
P:
	m.StepsLeft = b - 1
	an = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	j = an
	goto f
}
func Fn1182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, N, v, i, O, w, P, x, Q, R, y, z, S, A, j int32
	var T, f, g, U, k, V, W, X, Y, Z, aa, ab, ac, ad, B, ae int32
	var C, D, af, ag, E, h, l, c, ah, d, n, F, o, e, G, ai int32
	var aj, H, p, q, r, I, ak, al, am, an, ao, J int32
	var s, K, L int64
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = t + l2<<3
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t-16))))
	if N&128 == 0 {
		goto d
	}
	if 30 < uint32(l3) {
		goto e
	}
	v = l3
	i = u
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int64)(unsafe.Add(a, uint32(i)))
	O = base.B2i32(s&-4294967296 == -506806140928)
	if O&base.B2i32(base.I32_wrap_i64(s) != 1) != 0 {
		goto i
	}
	if s&-4294967296 == -506806140928 {
		goto e
	}
	w = v - 1
	if w != 0 {
		v = w
		i = i + 8
		goto h
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = R - 16
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(l3) < uint32(z) {
		goto j
	}
	C = y
k:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l3
	D = l3 << 3
	if D != 0 {
		goto l
	}
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if ag == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = P - 16
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Q | 128
	goto d
j:
	S = m.G1
	A = z - l3
	j = l3 << 3
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int64)(unsafe.Add(a, uint32(T+j)))
	if uint64(K) < 18446743571198377984 {
		goto a
	}
	f = base.I32_wrap_i64(K)
	g = f & -1048576
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if U != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+32))
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	if V == 0 {
		goto a
	}
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(W)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if X == 1 {
		goto q
	}
r:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[22])))
	m.StepsLeft = b - 1
	Fn3508(m, ab, f, ad)
	a = m.M
	b = m.StepsLeft
a:
	B = A - 1
	if B != 0 {
		A = B
		j = j + 8
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = ae - 16
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	aa = *(*int32)(unsafe.Add(a, uint32(S+172)))
	if Z != aa {
		goto a
	}
	goto r
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, af, u, D)
	goto m
n:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = 0
	l = E
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int64)(unsafe.Add(a, uint32(l)))
	if uint64(L) < 18446743571198377984 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(L)&-1048576)))
	if c == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(E-16)))
	d = int32(uint32(ah)>>21) + h
	n = l3 - h
	F = *(*int32)(unsafe.Add(a, uint32(c)+188))
	o = l0 | 1
	if F != o {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(d) < uint32(e) {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+196))
	H = aj + e
	if uint32(H) < uint32(d) {
		goto b
	}
	p = d + n
	q = H
u:
	if uint32(d) < uint32(e) {
		goto v
	}
	r = e
w:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = r
	if uint32(p) < uint32(q) {
		goto x
	}
	I = p
y:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = I - r
z:
	m.StepsLeft = b
	return
f:
	J = h + 1
	if l3 != J {
		h = J
		l = l + 8
		goto s
	}
	goto o
b:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if ak != 1 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if al != 0 {
		goto c
	}
	if F != 0 {
		goto A
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = o
	an = *(*int32)(unsafe.Add(a, uint32(c)+172))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(an) < uint32(ao) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
c:
	goto z
t:
	G = d + n
	if uint32(G) < uint32(e) {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+196))
	p = G
	q = ai + e
	goto u
v:
	r = d
	goto w
x:
	I = q
	goto y
B:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	am = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto B
	}
	goto g
	goto g
}
func Fn1405(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, g, ad, y, d, h, z, n, o, p, q, A, i, r, s, B int32
	var j, t, C, D, E, F, G, u, H, ae, af, I, J, v, K, L int32
	var N, O, ag, P, k, e, Q, R, ah, w, x, l, S, T, ai, aj int32
	var U, V, W, X, Y, Z, aa, f, ak, al, ab, ac int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	ad = *(*int32)(unsafe.Add(b, uint32(g)+8))
	y = *(*int32)(unsafe.Add(b, uint32(g)))
	if y&64 != 0 {
		goto b
	}
	d = ad
c:
	h = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if y&1024 != 0 {
		goto d
	}
	j = h << 1
	t = j & -4
	if t != 0 {
		goto e
	}
	k = c
	e = 0
f:
	if uint32(j) <= uint32(e) {
		f = k
		goto a
	}
	Q = 1
	R = e + Q
	if e&Q != 0 {
		goto g
	}
	w = e
	x = k
h:
	if R == j {
		f = x
		goto a
	}
	l = w + d
	S = x
	T = w - j
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l+1))))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	U = 5
	V = -1640531527
	W = (ai ^ base.I32_rotl((aj^base.I32_rotl(S, U))*V, U)) * V
	X = 2
	Y = T + X
	if Y != 0 {
		l = l + X
		S = W
		T = Y
		goto i
	}
	f = W
a:
	ak = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	al = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	ab = 5
	ac = -1640531527
	m.StepsLeft = a
	return (ak ^ base.I32_rotl((al^base.I32_rotl(f, ab))*ac, ab)) * ac
b:
	d = g + 8
	goto c
j:
	if h&1 == 0 {
		f = i
		goto a
	}
	Z = 5
	aa = -1640531527
	f = base.I32_rotl((r&65535^base.I32_rotl(i, Z))*aa, Z) * aa
	goto a
d:
	if h == 0 {
		f = c
		goto a
	}
	z = h
	n = d
	o = c
	p = 0
	q = c
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if q&1 == 0 {
		goto l
	}
	i = (p&65535 | A<<16 ^ base.I32_rotl(o, int32(5))) * -1640531527
	r = p
m:
	s = 1
	B = z - s
	if B != 0 {
		z = B
		n = n + s
		o = i
		p = r
		q = q ^ s
		goto k
	}
	goto j
l:
	i = o
	r = A
	goto m
e:
	C = int32(uint32(t-1) >> 2)
	if C != 0 {
		goto n
	}
	N = c
	O = c
o:
	ag = *(*int32)(unsafe.Add(b, uint32(d+O)))
	P = (ag ^ base.I32_rotl(N, int32(5))) * -1640531527
p:
	k = P
	e = (t-1)&-4 + 4
	goto f
n:
	D = 1
	E = C + D
	F = E & 2147483646
	G = c
	u = c
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = d + u
	ae = *(*int32)(unsafe.Add(b, uint32(H+4)))
	af = *(*int32)(unsafe.Add(b, uint32(H)))
	I = 5
	J = -1640531527
	v = (ae ^ base.I32_rotl((af^base.I32_rotl(G, I))*J, I)) * J
	K = u + 8
	L = F - 2
	if L != 0 {
		F = L
		G = v
		u = K
		goto q
	}
	if E&D == 0 {
		P = v
		goto p
	}
	N = v
	O = K
	goto o
g:
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(e+d))))
	w = R
	x = (ah ^ base.I32_rotl(k, int32(5))) * -1640531527
	goto h
}
func Fn1480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, h, k, q, I, J, K, L, N, e, r, O, s, P, Q, R int32
	var S, T, U, c, l, V, t, W, u, v, X, Y, w, x, Z, aa int32
	var g, d, y, ab, ac, ad, z, A, ae, af, ag, ah, f, B, C, n int32
	var D, o int32
	var j, ai, i, E, F, G int64
	var p float64
	H = m.G0
	h = H - 16
	m.G0 = h
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j&-4294967296 != -498216206336 {
		i = j
		goto d
	}
	k = base.I32_wrap_i64(j)
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 25361976 {
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if K&48 != 0 {
		i = j
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if N != 25437567 {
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if O&48 != 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if P != 25437567 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+672))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if R == T {
		goto k
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if U != 0 {
		g = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		g = c
		goto b
	}
	l = c & -1048576
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if V != 0 {
		g = c
		goto b
	}
	t = l - -64
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(c)>>6)&16380-256)))))
	u = int32(uint32(c) >> 3)
	if int32(uint32(W)>>(uint(u)%32))&1 != 0 {
		g = c
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+32))
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if X != 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if Y == 1 {
		g = c
		goto b
	}
	w = 1
	x = u&131071 + w
	Z = 0
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(x)>>3)&32764-256)))))
	if int32(uint32(aa)>>(uint(x)%32))&w == Z {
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
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 25361976 {
		B = d
		goto f
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = ai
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
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = h + 16
	m.StepsLeft = b
	return o
f:
	p = *(*float64)(unsafe.Add(a, uint32(B+16)))
	if base.F64_ne(p, p) != 0 {
		goto z
	}
	E = base.I64_trunc_sat_f64_s(p)
	F = 86400000
	G = base.I64_div_s(E, F)
	C = 7
	n = base.I32_rem_s(base.I32_wrap_i64((E-G*F)>>63+G)+4, C)
	if n < 0 {
		goto A
	}
	D = n
B:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(D) | -541165879296
C:
	o = 1
	goto e
g:
	B = k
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
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8399402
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
	ae = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i))))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	f = ah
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
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	goto C
A:
	D = n + C
	goto B
}
func Fn1631(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, d, ay, Q, az, aA, x, aB, i, E, R, S, aC, h, T, l int32
	var n, U, V, W, aD, aE, X, F, aF, aG, aH, Y, Z, aa, ab, aI int32
	var ac, aJ, aK, aL, y, aM, aN, aO, ad, ae, f, aP, aQ, G, af, aR int32
	var j, aS, ag, ah, t, aT, H, o, I, aU, aV, ai, aj, aW, aX, aY int32
	var aZ, a0, a1, J, a2, c, ak, a3, z, al, a4, am, a5, a6, a7, a8 int32
	var an, ao, a9, ba, e, bb, bc, ap, K, u, bd, be, A, bf, bg, aq int32
	var bh, ar, g, bi, bj, bk, bl, L, as, bm, k, bn, at, au, v, bo int32
	var N, p, O, bp, bq, av, aw, br, bs, bt, bu, bv, bw, P, w int32
	var q, B, r, C, s, D int64
	ax = m.G0
	d = ax - 32
	m.G0 = d
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ay != 0 {
		goto l
	}
	a2 = m.G0
	c = a2 - 32
	m.G0 = c
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	z = *(*int32)(unsafe.Add(a, uint32(a3+56)))
	al = *(*int32)(unsafe.Add(a, uint32(z)+1016))
	if al == 0 {
		goto m
	}
	A = al
n:
	m.G0 = c + 32
	if A == 0 {
		goto o
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l0
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	aq = 20
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 + aq
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bh
	ar = 0
	m.StepsLeft = b - 1
	g = Fn1633(m, l0, bf, ar, d+aq, ar)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto p
	}
q:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+796))
	if bl == 0 {
		w = g
		goto b
	}
	L = d + 28
	as = 0
	bm = m.G0
	k = bm - 16
	m.G0 = k
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	at = *(*int32)(unsafe.Add(a, uint32(bn)+88))
	au = *(*int32)(unsafe.Add(a, uint32(at)+248))
	*(*int32)(unsafe.Add(a, uint32(at)+248)) = as
	if au == as {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(L)))
	bo = *(*int32)(unsafe.Add(a, uint32(v)+1100))
	if 1 < bo {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(v)+160))
	*(*int32)(unsafe.Add(a, uint32(v)+160)) = N + 1
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(p)+84))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1304)))
	if bp != 0 {
		P = N
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if bq == 4 {
		P = N
		goto f
	}
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+1304)) = uint8(av)
	aw = 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p + aw
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = au
	br = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(p)+88))
	m.StepsLeft = b - 1
	Fn5501(m, bs, p, k+aw)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+1304)) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(v)+160))
	P = bw - av
f:
	*(*int32)(unsafe.Add(a, uint32(v)+160)) = P
e:
	m.G0 = k + 16
	w = g
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return w
l:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l0
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	az = 21
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	aA = 25377296
	x = d + 12
	aB = m.G0
	i = aB - 16
	m.G0 = i
	E = *(*int32)(unsafe.Add(a, uint32(x)+12))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if R == 45 {
		goto r
	}
	h = R
s:
	switch h {
	case 0, 9, 10, 11:
		goto t
	case 1:
		goto u
	case 2, 3, 4:
		l = 0
		n = h
		goto a
	case 5, 6, 7:
		goto v
	default:
	case 13, 14, 15:
		goto w
	case 17, 18, 19:
		goto x
	case 21, 22, 23:
		goto y
	case 25, 26, 27:
		T = h
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if f != 0 {
		goto A
	}
B:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+796))
	if aQ == 0 {
		w = f
		goto b
	}
	G = d + 28
	af = 0
	aR = m.G0
	j = aR - 16
	m.G0 = j
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	ag = *(*int32)(unsafe.Add(a, uint32(aS)+88))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+248))
	*(*int32)(unsafe.Add(a, uint32(ag)+248)) = af
	if ah == af {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(G)))
	aT = *(*int32)(unsafe.Add(a, uint32(t)+1100))
	if 1 < aT {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)+160))
	*(*int32)(unsafe.Add(a, uint32(t)+160)) = H + 1
	o = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(o)+84))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1304)))
	if aU != 0 {
		J = H
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+1100))
	if aV == 4 {
		J = H
		goto i
	}
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+1304)) = uint8(ai)
	aj = 12
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o + aj
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ah
	aW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j + 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(o)+88))
	m.StepsLeft = b - 1
	Fn5501(m, aX, o, j+aj)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+1304)) = uint8(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+160))
	J = a1 - ai
i:
	*(*int32)(unsafe.Add(a, uint32(t)+160)) = J
h:
	m.G0 = j + 16
	w = f
	goto b
a:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[24]))
	if V == U {
		F = U
		goto j
	}
	W = 0
	aD = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if aD == W {
		F = W
		goto j
	}
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if aE&128 != 0 {
		goto C
	}
	X = 1
D:
	F = X
j:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	Y = Fn5881(m, l0, aA, aF, aG, l, aH)
	a = m.M
	b = m.StepsLeft
	Z = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aa
	if Y != 0 {
		goto E
	}
	ad = aa
	ae = Z
	f = Q
F:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	m.G0 = i + 16
	goto z
v:
	l = 2
	n = h
	goto a
g:
	l = 16
	n = T
	goto a
r:
	S = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if 16 < uint32(S) {
		T = 25
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[26]))))
	h = aC
	goto s
y:
	l = 12
	n = h
	goto a
x:
	l = 8
	n = h
	goto a
u:
	l = 7
	n = h
	goto a
w:
	l = 6
	n = h
	goto a
t:
	l = 4
	n = h
	goto a
C:
	X = 2
	goto D
E:
	ab = 1
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if aI != 0 {
		y = ab
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[24]))
	if ac == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	if aJ == 0 {
		goto k
	}
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if aK&16 == 0 {
		y = ab
		goto d
	}
k:
	if E == 0 {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	y = aL & 1
d:
	m.StepsLeft = b - 1
	aM = Fn1633(m, l0, (n+F)&255, y, i+12, E)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ad = aO
	ae = aN
	f = aM
	goto F
G:
	y = 0
	goto d
A:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(f+24))) = q
	*(*int64)(unsafe.Add(a, uint32(f+16))) = q
	*(*int64)(unsafe.Add(a, uint32(f - -64))) = q
	B = -541165879296
	*(*int64)(unsafe.Add(a, uint32(f+56))) = B
	*(*int64)(unsafe.Add(a, uint32(f+48))) = B
	*(*int64)(unsafe.Add(a, uint32(f+40))) = B
	*(*int64)(unsafe.Add(a, uint32(f+32))) = B
	*(*int64)(unsafe.Add(a, uint32(f+72))) = q
	*(*int64)(unsafe.Add(a, uint32(f+80))) = q
	*(*int64)(unsafe.Add(a, uint32(f+88))) = q
	*(*int64)(unsafe.Add(a, uint32(f+96))) = -515396075520
	goto B
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+344))
	if a4 != 0 {
		goto H
	}
	am = ak + 72
	m.StepsLeft = b - 1
	a5 = Fn6632(m, l0, am, 43, 1)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		goto I
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+56)))
	an = a8
J:
	ao = *(*int32)(unsafe.Add(a, uint32(an)+348))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a9
	if ao == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	ba = 21
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ba)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 1
	m.StepsLeft = b - 1
	e = Fn6850(m, l0, 25377296, c+8, c+12)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto L
	}
M:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+796))
	if bc != 0 {
		goto N
	}
O:
	if e == 0 {
		goto P
	}
	ap = z + 1016
	*(*int32)(unsafe.Add(a, uint32(ap))) = e
	K = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if K == 0 {
		u = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	m.StepsLeft = b - 1
	Fn1422(m, K, K+128, c+12, 20)
	a = m.M
	b = m.StepsLeft
	u = e
c:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	A = u
	goto n
H:
	an = z
	goto J
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a6
	u = 0
	goto c
K:
	u = 0
	goto c
L:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e+24))) = r
	*(*int64)(unsafe.Add(a, uint32(e+16))) = r
	*(*int64)(unsafe.Add(a, uint32(e - -64))) = r
	C = -541165879296
	*(*int64)(unsafe.Add(a, uint32(e+56))) = C
	*(*int64)(unsafe.Add(a, uint32(e+48))) = C
	*(*int64)(unsafe.Add(a, uint32(e+40))) = C
	*(*int64)(unsafe.Add(a, uint32(e+32))) = C
	*(*int64)(unsafe.Add(a, uint32(e+72))) = r
	*(*int64)(unsafe.Add(a, uint32(e+80))) = r
	*(*int64)(unsafe.Add(a, uint32(e+88))) = r
	*(*int64)(unsafe.Add(a, uint32(e+96))) = -515396075520
	goto M
N:
	m.StepsLeft = b - 1
	Fn5496(m, c+28)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	u = 0
	goto c
o:
	w = 0
	goto b
p:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(g+24))) = s
	*(*int64)(unsafe.Add(a, uint32(g+16))) = s
	*(*int64)(unsafe.Add(a, uint32(g - -64))) = s
	D = -541165879296
	*(*int64)(unsafe.Add(a, uint32(g+56))) = D
	*(*int64)(unsafe.Add(a, uint32(g+48))) = D
	*(*int64)(unsafe.Add(a, uint32(g+40))) = D
	*(*int64)(unsafe.Add(a, uint32(g+32))) = D
	*(*int64)(unsafe.Add(a, uint32(g+72))) = s
	*(*int64)(unsafe.Add(a, uint32(g+80))) = s
	*(*int64)(unsafe.Add(a, uint32(g+88))) = s
	*(*int64)(unsafe.Add(a, uint32(g+96))) = -515396075520
	goto q
}
func Fn1659(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, d, ay, Q, az, aA, x, aB, i, E, R, S, aC, h, T, l int32
	var n, U, V, W, aD, aE, X, F, aF, aG, aH, Y, Z, aa, ab, aI int32
	var ac, aJ, aK, aL, y, aM, aN, aO, ad, ae, f, aP, aQ, G, af, aR int32
	var j, aS, ag, ah, t, aT, H, o, I, aU, aV, ai, aj, aW, aX, aY int32
	var aZ, a0, a1, J, a2, c, ak, a3, z, al, a4, am, a5, a6, a7, a8 int32
	var an, ao, a9, ba, e, bb, bc, ap, K, u, bd, be, A, bf, bg, aq int32
	var bh, ar, g, bi, bj, bk, bl, L, as, bm, k, bn, at, au, v, bo int32
	var N, p, O, bp, bq, av, aw, br, bs, bt, bu, bv, bw, P, w int32
	var q, B, r, C, s, D int64
	ax = m.G0
	d = ax - 32
	m.G0 = d
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ay != 0 {
		goto l
	}
	a2 = m.G0
	c = a2 - 32
	m.G0 = c
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	z = *(*int32)(unsafe.Add(a, uint32(a3+56)))
	al = *(*int32)(unsafe.Add(a, uint32(z)+1020))
	if al == 0 {
		goto m
	}
	A = al
n:
	m.G0 = c + 32
	if A == 0 {
		goto o
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l0
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	aq = 20
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 + aq
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bh
	ar = 0
	m.StepsLeft = b - 1
	g = Fn1633(m, l0, bf, ar, d+aq, ar)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto p
	}
q:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+796))
	if bl == 0 {
		w = g
		goto b
	}
	L = d + 28
	as = 0
	bm = m.G0
	k = bm - 16
	m.G0 = k
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	at = *(*int32)(unsafe.Add(a, uint32(bn)+88))
	au = *(*int32)(unsafe.Add(a, uint32(at)+248))
	*(*int32)(unsafe.Add(a, uint32(at)+248)) = as
	if au == as {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(L)))
	bo = *(*int32)(unsafe.Add(a, uint32(v)+1100))
	if 1 < bo {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(v)+160))
	*(*int32)(unsafe.Add(a, uint32(v)+160)) = N + 1
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(p)+84))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1304)))
	if bp != 0 {
		P = N
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if bq == 4 {
		P = N
		goto f
	}
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+1304)) = uint8(av)
	aw = 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p + aw
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = au
	br = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(p)+88))
	m.StepsLeft = b - 1
	Fn5501(m, bs, p, k+aw)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+1304)) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(v)+160))
	P = bw - av
f:
	*(*int32)(unsafe.Add(a, uint32(v)+160)) = P
e:
	m.G0 = k + 16
	w = g
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return w
l:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l0
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	az = 21
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	aA = 25377320
	x = d + 12
	aB = m.G0
	i = aB - 16
	m.G0 = i
	E = *(*int32)(unsafe.Add(a, uint32(x)+12))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if R == 45 {
		goto r
	}
	h = R
s:
	switch h {
	case 0, 9, 10, 11:
		goto t
	case 1:
		goto u
	case 2, 3, 4:
		l = 0
		n = h
		goto a
	case 5, 6, 7:
		goto v
	default:
	case 13, 14, 15:
		goto w
	case 17, 18, 19:
		goto x
	case 21, 22, 23:
		goto y
	case 25, 26, 27:
		T = h
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if f != 0 {
		goto A
	}
B:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+796))
	if aQ == 0 {
		w = f
		goto b
	}
	G = d + 28
	af = 0
	aR = m.G0
	j = aR - 16
	m.G0 = j
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	ag = *(*int32)(unsafe.Add(a, uint32(aS)+88))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+248))
	*(*int32)(unsafe.Add(a, uint32(ag)+248)) = af
	if ah == af {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(G)))
	aT = *(*int32)(unsafe.Add(a, uint32(t)+1100))
	if 1 < aT {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)+160))
	*(*int32)(unsafe.Add(a, uint32(t)+160)) = H + 1
	o = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(o)+84))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1304)))
	if aU != 0 {
		J = H
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+1100))
	if aV == 4 {
		J = H
		goto i
	}
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+1304)) = uint8(ai)
	aj = 12
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o + aj
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ah
	aW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j + 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(o)+88))
	m.StepsLeft = b - 1
	Fn5501(m, aX, o, j+aj)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+1304)) = uint8(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+160))
	J = a1 - ai
i:
	*(*int32)(unsafe.Add(a, uint32(t)+160)) = J
h:
	m.G0 = j + 16
	w = f
	goto b
a:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[28]))
	if V == U {
		F = U
		goto j
	}
	W = 0
	aD = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if aD == W {
		F = W
		goto j
	}
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if aE&128 != 0 {
		goto C
	}
	X = 1
D:
	F = X
j:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	Y = Fn5881(m, l0, aA, aF, aG, l, aH)
	a = m.M
	b = m.StepsLeft
	Z = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aa
	if Y != 0 {
		goto E
	}
	ad = aa
	ae = Z
	f = Q
F:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	m.G0 = i + 16
	goto z
v:
	l = 2
	n = h
	goto a
g:
	l = 16
	n = T
	goto a
r:
	S = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if 16 < uint32(S) {
		T = 25
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[26]))))
	h = aC
	goto s
y:
	l = 12
	n = h
	goto a
x:
	l = 8
	n = h
	goto a
u:
	l = 7
	n = h
	goto a
w:
	l = 6
	n = h
	goto a
t:
	l = 4
	n = h
	goto a
C:
	X = 2
	goto D
E:
	ab = 1
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if aI != 0 {
		y = ab
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[28]))
	if ac == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	if aJ == 0 {
		goto k
	}
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if aK&16 == 0 {
		y = ab
		goto d
	}
k:
	if E == 0 {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	y = aL & 1
d:
	m.StepsLeft = b - 1
	aM = Fn1633(m, l0, (n+F)&255, y, i+12, E)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ad = aO
	ae = aN
	f = aM
	goto F
G:
	y = 0
	goto d
A:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(f+24))) = q
	*(*int64)(unsafe.Add(a, uint32(f+16))) = q
	*(*int64)(unsafe.Add(a, uint32(f - -64))) = q
	B = -541165879296
	*(*int64)(unsafe.Add(a, uint32(f+56))) = B
	*(*int64)(unsafe.Add(a, uint32(f+48))) = B
	*(*int64)(unsafe.Add(a, uint32(f+40))) = B
	*(*int64)(unsafe.Add(a, uint32(f+32))) = B
	*(*int64)(unsafe.Add(a, uint32(f+72))) = q
	*(*int64)(unsafe.Add(a, uint32(f+80))) = q
	*(*int64)(unsafe.Add(a, uint32(f+88))) = q
	*(*int64)(unsafe.Add(a, uint32(f+96))) = -515396075520
	goto B
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+352))
	if a4 != 0 {
		goto H
	}
	am = ak + 72
	m.StepsLeft = b - 1
	a5 = Fn6632(m, l0, am, 44, 1)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		goto I
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+56)))
	an = a8
J:
	ao = *(*int32)(unsafe.Add(a, uint32(an)+356))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a9
	if ao == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	ba = 21
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ba)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 1
	m.StepsLeft = b - 1
	e = Fn6850(m, l0, 25377320, c+8, c+12)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto L
	}
M:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+796))
	if bc != 0 {
		goto N
	}
O:
	if e == 0 {
		goto P
	}
	ap = z + 1020
	*(*int32)(unsafe.Add(a, uint32(ap))) = e
	K = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if K == 0 {
		u = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	m.StepsLeft = b - 1
	Fn1422(m, K, K+128, c+12, 20)
	a = m.M
	b = m.StepsLeft
	u = e
c:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	A = u
	goto n
H:
	an = z
	goto J
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a6
	u = 0
	goto c
K:
	u = 0
	goto c
L:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e+24))) = r
	*(*int64)(unsafe.Add(a, uint32(e+16))) = r
	*(*int64)(unsafe.Add(a, uint32(e - -64))) = r
	C = -541165879296
	*(*int64)(unsafe.Add(a, uint32(e+56))) = C
	*(*int64)(unsafe.Add(a, uint32(e+48))) = C
	*(*int64)(unsafe.Add(a, uint32(e+40))) = C
	*(*int64)(unsafe.Add(a, uint32(e+32))) = C
	*(*int64)(unsafe.Add(a, uint32(e+72))) = r
	*(*int64)(unsafe.Add(a, uint32(e+80))) = r
	*(*int64)(unsafe.Add(a, uint32(e+88))) = r
	*(*int64)(unsafe.Add(a, uint32(e+96))) = -515396075520
	goto M
N:
	m.StepsLeft = b - 1
	Fn5496(m, c+28)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	u = 0
	goto c
o:
	w = 0
	goto b
p:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(g+24))) = s
	*(*int64)(unsafe.Add(a, uint32(g+16))) = s
	*(*int64)(unsafe.Add(a, uint32(g - -64))) = s
	D = -541165879296
	*(*int64)(unsafe.Add(a, uint32(g+56))) = D
	*(*int64)(unsafe.Add(a, uint32(g+48))) = D
	*(*int64)(unsafe.Add(a, uint32(g+40))) = D
	*(*int64)(unsafe.Add(a, uint32(g+32))) = D
	*(*int64)(unsafe.Add(a, uint32(g+72))) = s
	*(*int64)(unsafe.Add(a, uint32(g+80))) = s
	*(*int64)(unsafe.Add(a, uint32(g+88))) = s
	*(*int64)(unsafe.Add(a, uint32(g+96))) = -515396075520
	goto q
}
func Fn1731(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, i, e, j, aa, p, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var f, k, al, q, am, an, ao, ap, aq, ar, as, at, au, av, d, l int32
	var A, r, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, B, s, C, g int32
	var aG, aH, c, aI, h, D, t, E, n, F, G, H, I, u, J, K int32
	var L, aJ, N, O, P, Q, R, v, w, x, S, aK, T, U, V, y int32
	var z, W, aL, aM, X, Y, aN, aO, o, aP int32
	_ = aP
	Z = m.G0
	i = Z - 16
	m.G0 = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	j = e & -1048576
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if ab == 0 {
		goto b
	}
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(ac)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if ad == 1 {
		goto f
	}
g:
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[22])))
	m.StepsLeft = b - 1
	Fn3508(m, ai, e, ak)
	a = m.M
	b = m.StepsLeft
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto c
	}
	k = f & -1048576
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if al != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+32))
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+8))))
	if am == 0 {
		goto c
	}
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(an)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if ao == 1 {
		goto h
	}
i:
	at = *(*int32)(unsafe.Add(a, uint32(q)+4))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	av = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[22])))
	m.StepsLeft = b - 1
	Fn3508(m, at, f, av)
	a = m.M
	b = m.StepsLeft
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto a
	}
	l = d & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if A == 0 {
		goto j
	}
	g = A
k:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if aG != 1 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if l0 == aH {
		goto l
	}
	c = g + 128
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aI == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = -2
	t = *(*int32)(unsafe.Add(a, uint32(i+12)))
	E = t * -480352335
	if uint32(E) <= 1 {
		goto m
	}
	n = E & D
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	G = int32(uint32(n) >> (uint(F) % 32))
	H = G << 2
	I = h + H
	u = *(*int32)(unsafe.Add(a, uint32(I)))
	if u == 0 {
		goto a
	}
	J = 32 - F
	if h != 0 {
		goto o
	}
	K = 0
p:
	L = h + K<<2
	if n == u&-2 {
		goto q
	}
r:
	N = -1
	O = int32(int64(N<<(uint(J)%32)) ^ int64(N))
	P = O & (G + 1)
	Q = h + P<<2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == 0 {
		goto a
	}
	v = 2
	w = R
	x = P
	S = Q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == w&-2 {
		goto t
	}
u:
	T = (v + x) & O
	U = h + T<<2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V != 0 {
		v = v + 1
		w = V
		x = T
		S = U
		goto s
	}
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return l0
f:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+68))
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag+172)))
	if af != ah {
		goto b
	}
	goto g
h:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar+172)))
	if aq != as {
		goto c
	}
	goto i
j:
	r = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	if aw == 0 {
		goto a
	}
	ax = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(ax)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		s = d
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if ay == 1 {
		goto v
	}
w:
	aD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[22])))
	m.StepsLeft = b - 1
	Fn3508(m, aD, d, aF)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
		goto a
	}
	s = B
d:
	C = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if C == 0 {
		goto a
	}
	g = C
	goto k
v:
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+68))
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB+172)))
	if aA != aC {
		s = d
		goto d
	}
	goto w
l:
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = 0
	goto a
m:
	n = D
	goto n
o:
	K = int32(1) << (uint(J) % 32)
	goto p
e:
	if uint32(y) < 2 {
		goto a
	}
	if y&1 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
y:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = 1
	Y = aM - X
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO != 0 {
		goto z
	}
	o = 0
A:
	if base.B2i32(uint32(o) < 5)|base.B2i32(uint32(int32(uint32(o)>>2)) < uint32(Y)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aP = Fn1135(m, c, int32(uint32(o)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(H+L)))
	if aJ == t {
		y = u
		z = I
		goto e
	}
	goto r
t:
	aK = *(*int32)(unsafe.Add(a, uint32(L+x<<2)))
	if aK == t {
		y = w
		z = S
		goto e
	}
	goto u
x:
	W = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = W
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aL + W
	goto y
z:
	o = X << (uint(32-aN) % 32)
	goto A
}
func Fn1734(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, q, f, g, B, C, T, U, i, V, j, W, X, Y, Z, r int32
	var aa, D, ab, E, F, ac, k, s, l, ad, ae, G, t, H, I, J int32
	var K, L, af, N, h, n, ag, u, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, v, c, o, d, O, w, e, P, ar, as, Q, x, y, z int32
	var R, at, au, av, aw, ax, p int32
	var S int64
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = A - 16
	f = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = f + 1
	B = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(B) < uint32(g) {
		goto h
	}
	k = q
	s = A
	l = f
i:
	if uint32(l) < uint32(g) {
		goto j
	}
	K = s
	L = k
k:
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	N = K + f<<3
	S = *(*int64)(unsafe.Add(a, uint32(N)))
	if uint64(S) < 18446743571198377984 {
		goto a
	}
	h = base.I32_wrap_i64(S)
	n = h & -1048576
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if ag != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+32))
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if ah == 0 {
		goto a
	}
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(ai)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if aj == 1 {
		goto l
	}
m:
	ao = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap<<2)+uint32(_consts[22])))
	m.StepsLeft = b - 1
	Fn3508(m, ao, h, aq)
	a = m.M
	b = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(N))) = l2
	v = 1
	if uint64(l2) < 18446743571198377984 {
		p = v
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l2)&-1048576)))
	if c == 0 {
		p = v
		goto c
	}
	o = 1
	d = int32(uint32(af)>>21) + f
	O = *(*int32)(unsafe.Add(a, uint32(c)+188))
	w = l0 | o
	if O != w {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(d) < uint32(e) {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+196))
	Q = as + e
	if uint32(Q) < uint32(d) {
		goto d
	}
	x = d + o
	y = Q
o:
	if uint32(d) < uint32(e) {
		goto p
	}
	z = e
q:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = z
	if uint32(x) < uint32(y) {
		goto r
	}
	R = x
s:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = R - z
t:
	p = v
c:
	m.StepsLeft = b
	return p
h:
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if T&64 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	i = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = *(*int32)(unsafe.Add(a, uint32(i)+72))
	j = *(*int32)(unsafe.Add(a, uint32(V+56)))
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if W != l0 {
		goto u
	}
	r = i + 1140
f:
	aa = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aa != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6407(m, l1, l0)
	a = m.M
	b = m.StepsLeft
b:
	D = 0
	m.StepsLeft = b - 1
	ab = Fn6989(m, l0, l1, g)
	a = m.M
	b = m.StepsLeft
	if ab == D {
		p = D
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = E - 16
	ac = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k = F
	s = E
	l = ac
	goto i
v:
	r = i + 1148
	goto f
u:
	X = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if X != 0 {
		goto w
	}
x:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if l0 != Z {
		goto b
	}
	r = i + 1156
	goto f
w:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if l0 == Y {
		goto v
	}
	goto x
j:
	if uint32(l) < uint32(f) {
		goto y
	}
	G = s
z:
	t = G + l<<3
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = -506806140927
	H = t + 8
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if H != I+g<<3 {
		t = H
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I-12))) = g
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = J
	L = J - 16
	goto k
y:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ad | 128
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = ae
	goto z
l:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am+172)))
	if al != an {
		goto a
	}
	goto m
d:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if at != 1 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if au != 0 {
		goto e
	}
	if O != 0 {
		goto B
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = w
	aw = *(*int32)(unsafe.Add(a, uint32(c)+172))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(aw) < uint32(ax) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
e:
	goto t
n:
	P = d + o
	if uint32(P) < uint32(e) {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+196))
	x = P
	y = ar + e
	goto o
p:
	z = d
	goto q
r:
	R = y
	goto s
C:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	av = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto C
	}
	goto g
	goto g
}
func Fn2063(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, e, K, L, f, N, O, g, P int64
	_, _, _, _, _, _, _ = j, n, q, t, w, z, G
	d = m.G0
	b = d + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = c - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+16, l2)
	a = m.M
	c = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = c - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+20, l2)
	a = m.M
	c = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = c - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+24, l2)
	a = m.M
	c = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = c - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+28, l2)
	a = m.M
	c = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = c - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+32, l2)
	a = m.M
	c = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = c - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+36, l2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	J = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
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
		e = *(*int64)(unsafe.Add(a, uint32(b)+24))
		K = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if e == K {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	L = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
	m.StepsLeft = c - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	c = m.StepsLeft
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if D == 0 {
	} else {
		f = *(*int64)(unsafe.Add(a, uint32(b)+24))
		N = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if f == N {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+48)) = f
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.StepsLeft = c - 1
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+56, l2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	O = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -4
	m.StepsLeft = c - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	c = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if I == 0 {
	} else {
		g = *(*int64)(unsafe.Add(a, uint32(b)+24))
		P = *(*int64)(unsafe.Add(a, uint32(b)+48))
		if g == P {
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+64)) = g
		}
	}
	m.G0 = b - -64
	m.StepsLeft = c
	return
}
func Fn2320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, b, l, x, y, z, d, i, n, o, p, q, j, r, f, s int32
	var g, t, A, u, B, C, D, E int32
	var F, G, h, H, e, v, I, k int64
	w = m.G0
	b = w - 128
	m.G0 = b
	if l1 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(F)
	l = 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + l
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if l1 == 1 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(G)
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 24
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	if uint32(l1) <= 2 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	if h&-4294967296 == -541165879296 {
		goto f
	}
	if 18446743528248705024 <= uint64(h) {
		goto g
	}
	e = h
h:
	d = base.I32_wrap_i64(int64(uint64(e)>>52)) & 2047
	if base.B2i32(uint32(d) < 1023)|base.B2i32(1106 < uint32(d)) != 0 {
		f = 0
		goto a
	}
	i = (d - 1023) & 65535
	n = 52
	if 1076 <= uint32(d) {
		goto i
	}
	v = int64(uint64(e) >> (uint(base.I64_extend_i32_u(n-i)) % 64))
j:
	o = base.I32_wrap_i64(v)
	p = 1
	q = p << (uint(i) % 32)
	if uint32(d) < 1055 {
		goto k
	}
	j = o
l:
	if e < 0 {
		goto m
	}
	r = j
n:
	f = r
a:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	s = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	m.StepsLeft = c - 1
	g = Fn2319(m, l0, b+20, b+8, f, b+24)
	a = m.M
	c = m.StepsLeft
	if g == -1 {
		k = -541165879296
		goto c
	}
	if g == 0 {
		k = -536870912001
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = A
	I = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	k = I | -541165879296
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if s != u {
		goto o
	}
p:
	if g != -1 {
		goto q
	}
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	m.G0 = b + 128
	m.StepsLeft = c
	return base.B2i32(g != -1)
b:
	goto e
f:
	f = base.I32_wrap_i64(h)
	goto a
g:
	m.StepsLeft = c - 1
	z = Fn1672(m, l0, l2+32, b+24)
	a = m.M
	c = m.StepsLeft
	if z == 0 {
		f = l1
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	e = H
	goto h
i:
	v = e << (uint(base.I64_extend_i32_u(i-n)) % 64)
	goto j
k:
	j = int32(int64(o&(q-p)) + int64(q))
	goto l
m:
	r = 0 - j
	goto n
o:
	m.StepsLeft = c - 1
	Fn1062(m, u)
	a = m.M
	c = m.StepsLeft
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(l2))) = k
	goto r
}
func Fn2324(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, n, I, J, U, g, h, o, K, p, d, V, L, W, X, e int32
	var f, c, i, q, Y, r, s, Z, aa, ab, ac, ad, ae, af, ag, j int32
	var t, ah, u, k, N, v, w, O, P, x, ai, y, z, aj, ak, al int32
	var am, an, ao, ap, aq, l, A, ar, B, C, as, D, E, Q, R, S int32
	var at, T, F, G int32
	var au, av int64
	if l1 != 1 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == l0+24 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto m
	}
	if 134217727 < uint32(h) {
		goto a
	}
	o = 1
	K = h << 4
	e = g
	f = h<<(uint(o)%32) | base.B2i32(7 < uint32(o<<(uint(0-base.I32_clz(K-o))%32)-K))
b:
	c = f << 3
	m.StepsLeft = b - 1
	i = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	if l0+24 == e {
		goto n
	}
	if i == 0 {
		goto o
	}
	B = e
	C = i
p:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if as == 0 {
		goto q
	}
	D = B
	E = C
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(E))) = av
	Q = 8
	R = D + Q
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(R) < uint32(S+at<<3) {
		D = R
		E = E + Q
		goto r
	}
	T = S
s:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	F = C
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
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
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+74)) = uint8(X)
	m.StepsLeft = b
	return 0
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = l1 + H
	if base.B2i32(uint32(n) < uint32(H))|base.B2i32(134217727 < uint32(n)) != 0 {
		goto a
	}
	I = 3
	J = (0 - base.I32_clz(n<<(uint(I)%32)-1)) & 31
	if uint32(J) < uint32(I) {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = U
	f = int32(uint32(int32(1)<<(uint(J)%32)) >> 3)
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
	V = *(*int32)(unsafe.Add(a, uint32(d)+160))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = V + L
	m.StepsLeft = b - 1
	Fn1069(m, d, 129, 0)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = W - L
	goto v
n:
	if i == 0 {
		goto w
	}
	u = e
	k = i
x:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if N == 0 {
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
	au = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(w))) = au
	O = 8
	P = v + O
	if uint32(P) < uint32(u+N<<3) {
		v = P
		w = w + O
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
	Z = *(*int32)(unsafe.Add(a, uint32(s)+112))
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa+172)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+968))
	if ad != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, Z+832)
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
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+73)) = uint8(Y)
	m.StepsLeft = b
	return 0
D:
	if t == 0 {
		G = r
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = ah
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
	ag = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	j = ag
	goto d
C:
	m.StepsLeft = b - 1
	af = Fn1064(m, r, c)
	a = m.M
	b = m.StepsLeft
	j = af
	goto d
B:
	m.StepsLeft = b - 1
	ae = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	j = ae
	goto d
o:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x&1 == 0 {
		goto E
	}
	y = 0
	z = x & -2
	aj = *(*int32)(unsafe.Add(a, uint32(z)+112))
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak+172)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+112))
	an = *(*int32)(unsafe.Add(a, uint32(am)+968))
	if an != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, aj+832)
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
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+73)) = uint8(ai)
	m.StepsLeft = b
	return 0
I:
	if A == 0 {
		G = y
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = ar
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
	aq = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	l = aq
	goto f
H:
	m.StepsLeft = b - 1
	ap = Fn1064(m, y, c)
	a = m.M
	b = m.StepsLeft
	l = ap
	goto f
G:
	m.StepsLeft = b - 1
	ao = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	l = ao
	goto f
q:
	T = B
	goto s
}
func Fn2496(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, B, u, C, aa, ab, n, D, v, o, ac, ad, f, a0, a1, a2 int32
	var a3, ae, af, a4, ag, ah, E, g, a5, a6, F, a7, a8, a9, ai, aj int32
	var ba, G, bb, bc, bd, ak, w, be, al, H, am, I, an, J, ao, bf int32
	var ap, aq, ar, as, c, bg, i, bh, bi, bj, bk, bl, bm, bn, at, bo int32
	var bp, bq, br, bs, K, bt, bu, bv, au, bw, av, aw, bx, by, bz, bA int32
	var bB, bC, L, q, j, bD, bE, bF, bG, ax, ay, bH, az, aA, N, p int32
	var x, r, d, bI, bJ, bK, bL, aB, aC, bM, aD, aE, O, h, bN, bO int32
	var P, bP, bQ, bR, aF, aG, bS, Q, bT, bU, bV, aH, y, bW, aI, R int32
	var aJ, S, aK, T, aL, bX, aM, aN, aO, aP, e, bY, k, bZ, b0, b1 int32
	var b2, b3, b4, b5, aQ, b6, b7, b8, b9, ca, U, cb, cc, s, V, cd int32
	var aR, aS, ce, cf, cg, ch, ci, cj, W, z, l, ck, cl, cm, cn, aT int32
	var aU, co, aV, aW, X, t, A, cp, aX, cq, aY, aZ, Y int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a0, a1, a2, be, bo, bt, bD, bE, bF, bI, bJ, bK, bW, b6, cb, ck
	_, _ = cl, cm
	Z = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B == 4 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == 0 {
		n = 1
		goto t
	}
	if 268435455 < uint32(u) {
		goto u
	}
	C = 1
	aa = 3
	ab = u << (uint(aa) % 32)
	n = u<<(uint(C)%32) | base.B2i32(uint32(aa) < uint32(C<<(uint(0-base.I32_clz(ab-C))%32)-ab))
t:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741823 < uint32(n) {
		x = 0
		goto c
	}
	v = n << 2
	m.StepsLeft = b - 1
	o = Fn1064(m, B, v)
	a = m.M
	b = m.StepsLeft
	ac = base.B2i32(uint32(n) <= uint32(D))
	ad = 0
	if ac|base.B2i32(o == ad) == ad {
		goto v
	}
	if o != 0 {
		p = o
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = 0
	bw = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bw+172)))
	aw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(aw)+68))
	if av != bx {
		L = au
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(av)+112))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+968))
	if bz != 0 {
		L = au
		goto d
	}
	m.StepsLeft = b - 1
	Fn3511(m, aw+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b
	return Y
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY
	Y = 1
	goto e
s:
	m.StepsLeft = b - 1
	r = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto z
	}
	s = 0
	V = 4
	cd = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cd+172)))
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	ce = *(*int32)(unsafe.Add(a, uint32(aS)+68))
	if aR != ce {
		W = s
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+968))
	if cg != 0 {
		W = s
		goto f
	}
	m.StepsLeft = b - 1
	Fn3511(m, aS+832)
	a = m.M
	b = m.StepsLeft
	switch s {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b
	return 0
c:
	if x == 0 {
		Y = Z
		goto e
	}
	aY = x
	aZ = n
	goto m
a:
	x = p
	goto c
v:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = 48
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	a2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f)+48)), base.Ui32((n-D)<<2)))
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if uint32(a3) < uint32(ae) {
		p = o
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(af)+968))
	if a4 != 0 {
		p = o
		goto a
	}
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if ah == -1 {
		goto D
	}
	E = ah
E:
	if uint32(ag) < uint32(E) {
		p = o
		goto a
	}
	g = af + 832
	a5 = 5
	a6 = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(a6+172)))
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+968))
	if a8 != 0 {
		goto g
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	ai = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+2349)) = uint16(ai)
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2348)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(g)+2351)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(g)+2340)) = base.I64_extend_i32_u(ag) | base.I64_extend_i32_u(E)<<32
	if a9 == aj {
		goto F
	}
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2316)) = uint8(bq)
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+3196))))
	if br != 99 {
		goto g
	}
G:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+3196)), uint32(a5))
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(bs)+68))
	bt = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(K)+1260)), base.Ui32(int32(2))))
	bu = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K)+1276)), uint32(bu))
	m.StepsLeft = b - 1
	Fn7353(m, K)
	a = m.M
	b = m.StepsLeft
g:
	x = o
	goto c
D:
	E = ae
	goto E
F:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(ba)+68))
	if G != F {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)+112))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+968))
	if bc&-2 == 2 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(G)+112))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(bd)+3668)) = uint8(ak)
	w = *(*int32)(unsafe.Add(a, uint32(G)+112))
	be = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(w)+4020)), base.Ui32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(w)+944))
	if al == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(w)+940))
	am = al << 2
	I = am - 4
	an = 28
	if I&an != an {
		goto H
	}
	as = H
I:
	if uint32(I) < 28 {
		goto o
	}
	c = as
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(bg)+2316)) = uint8(i)
	bh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*uint8)(unsafe.Add(a, uint32(bh)+2316)) = uint8(i)
	bi = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*uint8)(unsafe.Add(a, uint32(bi)+2316)) = uint8(i)
	bj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*uint8)(unsafe.Add(a, uint32(bj)+2316)) = uint8(i)
	bk = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*uint8)(unsafe.Add(a, uint32(bk)+2316)) = uint8(i)
	bl = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*uint8)(unsafe.Add(a, uint32(bl)+2316)) = uint8(i)
	bm = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*uint8)(unsafe.Add(a, uint32(bm)+2316)) = uint8(i)
	bn = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*uint8)(unsafe.Add(a, uint32(bn)+2316)) = uint8(i)
	at = c + 32
	if at != H+am {
		c = at
		goto J
	}
o:
	bo = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(w)+4020)), base.Ui32(int32(1))))
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+3196))))
	if bp == 99 {
		goto G
	}
	goto g
n:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
H:
	J = H
	ao = 0 - (int32(uint32(I)>>2)+1)&7
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(bf)+2316)) = uint8(ap)
	aq = J + 4
	ar = ao + ap
	if ar != 0 {
		J = aq
		ao = ar
		goto K
	}
	as = aq
	goto I
h:
	if ac|base.B2i32(q == 0) != 0 {
		p = q
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = 48
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	bF = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j)+48)), base.Ui32((n-D)<<2)))
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if uint32(bG) < uint32(ax) {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	bH = *(*int32)(unsafe.Add(a, uint32(ay)+968))
	if bH != 0 {
		goto i
	}
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if aA == -1 {
		goto L
	}
	N = aA
M:
	if uint32(az) < uint32(N) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3485(m, ay+832, j, 5, az, N)
	a = m.M
	b = m.StepsLeft
i:
	p = q
	goto a
d:
	q = L
	goto h
w:
	m.StepsLeft = b - 1
	bC = Fn1061(m, v)
	a = m.M
	b = m.StepsLeft
	L = bC
	goto d
y:
	m.StepsLeft = b - 1
	bB = Fn1064(m, B, v)
	a = m.M
	b = m.StepsLeft
	q = bB
	goto h
x:
	m.StepsLeft = b - 1
	bA = Fn1063(m, v, 1)
	a = m.M
	b = m.StepsLeft
	q = bA
	goto h
L:
	N = ax
	goto M
p:
	if A == 0 {
		Y = Z
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aX = cp << 2
	if aX != 0 {
		goto N
	}
O:
	aY = A
	aZ = 1
	goto m
b:
	A = t
	goto p
z:
	bI = 48
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+48))))
	bK = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d)+48)), base.Ui32(int32(4))))
	bL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+48))))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(bL) < uint32(aB) {
		t = r
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	bM = *(*int32)(unsafe.Add(a, uint32(aC)+968))
	if bM != 0 {
		t = r
		goto b
	}
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+48))))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if aE == -1 {
		goto P
	}
	O = aE
Q:
	if uint32(aD) < uint32(O) {
		t = r
		goto b
	}
	h = aC + 832
	bN = 5
	bO = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bO+172)))
	bP = *(*int32)(unsafe.Add(a, uint32(P)+112))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+968))
	if bQ != 0 {
		goto j
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aF = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+2349)) = uint16(aF)
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2348)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(h)+2351)) = uint8(aF)
	*(*int64)(unsafe.Add(a, uint32(h)+2340)) = base.I64_extend_i32_u(aD) | base.I64_extend_i32_u(O)<<32
	if bR == aG {
		goto R
	}
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2316)) = uint8(b8)
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if b9 != 99 {
		goto j
	}
S:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+3196)), uint32(bN))
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(ca)+68))
	cb = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(U)+1260)), base.Ui32(int32(2))))
	cc = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(U)+1276)), uint32(cc))
	m.StepsLeft = b - 1
	Fn7353(m, U)
	a = m.M
	b = m.StepsLeft
j:
	A = r
	goto p
P:
	O = aB
	goto Q
R:
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(bS)+68))
	if Q != P {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(P)+112))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+968))
	if bU&-2 == 2 {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(bV)+3668)) = uint8(aH)
	y = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	bW = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(y)+4020)), base.Ui32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(y)+944))
	if aI == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+940))
	aJ = aI << 2
	S = aJ - 4
	aK = 28
	if S&aK != aK {
		goto T
	}
	aP = R
U:
	if uint32(S) < 28 {
		goto r
	}
	e = aP
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(bY)+2316)) = uint8(k)
	bZ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*uint8)(unsafe.Add(a, uint32(bZ)+2316)) = uint8(k)
	b0 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*uint8)(unsafe.Add(a, uint32(b0)+2316)) = uint8(k)
	b1 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*uint8)(unsafe.Add(a, uint32(b1)+2316)) = uint8(k)
	b2 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*uint8)(unsafe.Add(a, uint32(b2)+2316)) = uint8(k)
	b3 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*uint8)(unsafe.Add(a, uint32(b3)+2316)) = uint8(k)
	b4 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*uint8)(unsafe.Add(a, uint32(b4)+2316)) = uint8(k)
	b5 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*uint8)(unsafe.Add(a, uint32(b5)+2316)) = uint8(k)
	aQ = e + 32
	if aQ != R+aJ {
		e = aQ
		goto V
	}
r:
	b6 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(y)+4020)), base.Ui32(int32(1))))
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if b7 == 99 {
		goto S
	}
	goto j
q:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
T:
	T = R
	aL = 0 - (int32(uint32(S)>>2)+1)&7
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(bX)+2316)) = uint8(aM)
	aN = T + 4
	aO = aL + aM
	if aO != 0 {
		T = aN
		aL = aO
		goto W
	}
	aP = aN
	goto U
k:
	if z == 0 {
		t = s
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = 48
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	cm = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l)+48)), base.Ui32(int32(4))))
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if uint32(cn) < uint32(aT) {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	co = *(*int32)(unsafe.Add(a, uint32(aU)+968))
	if co != 0 {
		goto l
	}
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if aW == -1 {
		goto X
	}
	X = aW
Y:
	if uint32(aV) < uint32(X) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3485(m, aU+832, l, 5, aV, X)
	a = m.M
	b = m.StepsLeft
l:
	t = z
	goto b
f:
	z = W
	goto k
A:
	m.StepsLeft = b - 1
	cj = Fn1061(m, V)
	a = m.M
	b = m.StepsLeft
	W = cj
	goto f
C:
	m.StepsLeft = b - 1
	ci = Fn1064(m, s, V)
	a = m.M
	b = m.StepsLeft
	z = ci
	goto k
B:
	m.StepsLeft = b - 1
	ch = Fn1063(m, V, 1)
	a = m.M
	b = m.StepsLeft
	z = ch
	goto k
X:
	X = aT
	goto Y
N:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, A, cq, aX)
	goto O
}
func Fn2535(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var F, G, H, h, t, u, I, J, K, i, j, v, d, w, L, e int32
	var k, N, x, O, P, l, y, Q, R, n, z, o, c, p, A, B int32
	var f, C, S, g, q, T, D, U, V, W, r, E, X, s int32
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if F != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if G == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = H + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if uint32(u) <= uint32(h) {
		goto g
	}
h:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = K + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(j)+1752))
	if uint32(i) < uint32(v) {
		goto c
	}
	d = i
	w = v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+1756))
	if uint32(w+L<<2) <= uint32(d) {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	k = *(*int32)(unsafe.Add(a, uint32(e)+60))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	x = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if uint32(x) <= uint32(k) {
		goto j
	}
k:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(P)
	l = d + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	y = *(*int32)(unsafe.Add(a, uint32(j)+1752))
	if uint32(y) <= uint32(l) {
		d = l
		w = y
		goto i
	}
c:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = R + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == z {
		goto a
	}
	o = n
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	p = *(*int32)(unsafe.Add(a, uint32(c)+1752))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	B = *(*int32)(unsafe.Add(a, uint32(c)+1752))
	if uint32(p) < uint32(B) {
		goto b
	}
	f = p
	C = B
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+1756))
	if uint32(C+S<<2) <= uint32(f) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	q = *(*int32)(unsafe.Add(a, uint32(g)+60))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	D = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(q) < uint32(D) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if uint32(D+U<<2) <= uint32(q) {
		goto d
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(V)
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	I = *(*int32)(unsafe.Add(a, uint32(t)+64))
	if uint32(h) < uint32(u+I<<2) {
		goto a
	}
	goto h
j:
	O = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if uint32(k) < uint32(x+O<<2) {
		goto a
	}
	goto k
b:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(X)
	s = o + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	if s != z {
		o = s
		goto l
	}
	goto a
d:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(W)
	r = f + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	E = *(*int32)(unsafe.Add(a, uint32(c)+1752))
	if uint32(E) <= uint32(r) {
		f = r
		C = E
		goto m
	}
	goto b
	goto b
}
func Fn2558(m *base.Module, l0 int32, l1 int32) int32 {
	var at uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, p, A, av, e, aw, q, B, r, ax, g, h, ay, i, s, C int32
	var S, j, d, T, az, aA, aB, aC, aD, aE, aF, t, aG, aH, D, U int32
	var aI, aJ, V, E, W, aK, aL, X, F, aM, aN, k, G, aO, c, Y int32
	var Z, aa, f, H, ab, ac, ad, u, ae, af, I, aP, ag, ah, ai, J int32
	var K, L, aj, ak, al, aQ, N, l, O, am, v, an, ao, P, aR, aS int32
	var ap, aq, aT, aU, ar, n, w, aV, x int32
	var as, aW, aX, aY, Q, R, aZ, a0, y, z, a1, o int64
	au = m.G0
	p = au - 16
	m.G0 = p
	A = 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if av != A {
		x = A
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if e != 0 {
		goto j
	}
	q = 0
k:
	B = e + q<<2
	r = B + q<<3
	if e == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(ax) {
		i = B
		s = e
		goto c
	}
	g = e + 4
	h = q<<2 + e + 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(h) {
		i = h
		s = g
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ay) < 2 {
		g = g + 4
		h = h + 8
		goto m
	}
	i = h
	s = g
c:
	if i == r {
		x = A
		goto b
	}
	C = i
	S = s
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	if j == 0 {
		goto a
	}
	d = j
o:
	at++
	if at&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if az&48 != 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if aB != 25437567 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d&-1048576)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+672))
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aD == aF {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if t == 0 {
		goto a
	}
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	if aG&1 != 0 {
		goto p
	}
	D = t
q:
	if D != 0 {
		d = D
		goto o
	}
a:
	n = C + 8
	w = S + 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(n) {
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aV) < 2 {
		n = n + 8
		w = w + 4
		goto r
	}
s:
	if n != r {
		C = n
		S = w
		goto n
	}
	x = 1
b:
	m.G0 = p + 16
	m.StepsLeft = b
	return x
j:
	q = int32(1) << (uint(32-aw) % 32)
	goto k
l:
	i = B
	s = 0
	goto c
t:
	if d == j {
		goto a
	}
	U = d & -1048576
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	if aI == 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d-8)))
	V = aJ & -4
v:
	E = *(*int32)(unsafe.Add(a, uint32(V)))
	W = j & -1048576
	aK = *(*int32)(unsafe.Add(a, uint32(W)))
	if aK == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j-8)))
	X = aL & -4
x:
	F = *(*int32)(unsafe.Add(a, uint32(X)))
	if E == F {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if int32(1)<<(uint(aM)%32)&12 == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if int32(1)<<(uint(aN)%32)&12 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = F
	k = E + 168
	G = p + 12
	aO = m.G0
	c = aO - 32
	m.G0 = c
	Y = -2
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	aa = Z * -480352335
	if uint32(aa) <= 1 {
		goto y
	}
	f = aa & Y
z:
	H = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if H == 0 {
		goto A
	}
	as = *(*int64)(unsafe.Add(a, uint32(k)))
	ab = base.I32_wrap_i64(as) & 255
	ac = int32(uint32(f) >> (uint(ab) % 32))
	ad = 2
	u = H + ac<<(uint(ad)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	ae = 32 - ab
	af = u + int32(1)<<(uint(ae)%32)<<(uint(ad)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if I == 0 {
		goto B
	}
	if I&-2 != f {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(af)))
	if aP != Z {
		goto e
	}
	aX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	o = aX
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	if base.I32_wrap_i64(o) == 0 {
		goto g
	}
	aq = 1
	aT = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(o)>>32)))))
	if uint32(aq) < uint32(aT) {
		ar = aq
		goto C
	}
g:
	m.StepsLeft = b - 1
	aU = Fn1536(m, k, c+8, G)
	a = m.M
	b = m.StepsLeft
	ar = aU
C:
	m.G0 = c + 32
	if ar != 0 {
		goto a
	}
	x = 0
	goto b
d:
	goto t
p:
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	D = aH & -8
	goto q
u:
	V = U + 32
	goto v
w:
	X = W + 32
	goto x
y:
	f = Y
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	goto g
B:
	aW = *(*int64)(unsafe.Add(a, uint32(c)+24))
	o = aW
	goto f
e:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ag)
	ah = -1
	aY = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ai = u
	J = I
	K = 1
	L = H
	aj = ag
	ak = ac
	Q = as
	R = aY
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = c + 8
	if aj != 0 {
		N = al
		l = L
		y = Q
		z = R
		O = 1
		goto h
	}
	if J == 1 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = J | 1
	a0 = *(*int64)(unsafe.Add(a, uint32(k)))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	N = c + 24
	l = aQ
	y = a0
	z = R
	O = 0
h:
	am = (K + ak) & int32(int64(ah<<(uint(ae)%32))^int64(ah))
	v = l + am<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	if l != 0 {
		goto F
	}
	an = 0
G:
	ao = v + an<<2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if P != 0 {
		goto H
	}
	ap = N
I:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	a1 = *(*int64)(unsafe.Add(a, uint32(ap)))
	o = a1
	goto f
E:
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	N = al
	l = L
	y = Q
	z = aZ
	O = 1
	goto h
F:
	an = int32(1) << (uint(32-base.I32_wrap_i64(y)&255) % 32)
	goto G
i:
	ai = v
	J = P
	K = K + 1
	L = l
	aj = O
	ak = am
	Q = y
	R = z
	goto D
H:
	if P&-2 != f {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if aR != aS {
		goto i
	}
	ap = c + 24
	goto I
}
func Fn2596(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, e, k, l, n, o, p, q, r, s, t, u, v, f, g int32
	var w, x, y, z, A int32
	var B, h, C, D, i, E, F, j, G int64
	_, _, _ = s, v, y
	c = m.G0
	b = c + -64
	m.G0 = b
	e = l0 + 16
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	switch k {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto a
	case 3:
		goto f
	case 4:
		f = 8417230
		g = 8428911
		goto b
	case 5:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b - -64
	m.StepsLeft = d
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = d - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l1, e, g)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if A == 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+24))
	G = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if j == G {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = j
	goto a
g:
	f = 8517866
	g = 8428826
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = d - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, e, 8428865)
	a = m.M
	d = m.StepsLeft
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8470224
	D = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if p == 0 {
		goto c
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+24))
	E = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if i == E {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = i
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = d - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+24, 8485620)
	a = m.M
	d = m.StepsLeft
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8500605
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if n == 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+24))
	C = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if h == C {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	goto a
}
func Fn2975(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, g, r, s, K, L, N, h, t, O, c, P, Q, R, S, u int32
	var T, v, w, U, V, d, W, X, i, x, j, y, Y, k, Z, aa int32
	var l, z, ab, A, ac, B, C, D, ad, E, ae, af, F, G, n, ag int32
	var H, o, I, ah, ai, J, aj, ak, al, am, an, ao, ap, e, aq, ar int32
	var f, as int32
	var p int64
	_, _, _, _, _, _, _ = N, P, Q, R, S, T, U
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	if l2 == q {
		goto d
	}
	L = 0
	N = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l2))), base.Ui32(int32(1))))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l2
	if h == L {
		goto a
	}
	t = 1
	O = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(t)))
	if O != t {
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
	u = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if u != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	v = Fn932(m, c+20)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto h
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V+40))) = v
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605839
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
	F = *(*int32)(unsafe.Add(a, uint32(af+32)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if G&3 == 2 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(F)+48))
	if n == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if ag == 0 {
		goto b
	}
	H = n + 8
	if H != 0 {
		goto k
	}
	o = 4
l:
	if o != 0 {
		goto m
	}
	I = 4
n:
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah&-8)+12))
	J = ai
o:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if 3 <= uint32(aj) {
		goto c
	}
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = J
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r
	if g == r {
		goto a
	}
	s = 1
	K = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(s)))
	if K == s {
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
	if uint32(u) <= 2 {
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if 8 <= uint32(w) {
		goto s
	}
	m.StepsLeft = b - 1
	U = Fn5928(m, c+8)
	a = m.M
	b = m.StepsLeft
t:
	goto p
s:
	if uint32(w) < 11 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ar = m.G0
	f = ar - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	m.StepsLeft = b - 1
	as = Fn10873(m, 8584077, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = as
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ap = m.G0
	e = ap - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	m.StepsLeft = b - 1
	aq = Fn10873(m, 8584077, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = aq
	base.Wasm_trap_unreachable()
	for {
	}
w:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if 3 <= uint32(al) {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(E)+12))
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
	x = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if uint32(x) <= uint32(i) {
		goto v
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+68))
	p = *(*int64)(unsafe.Add(a, uint32(Y+i<<3)))
	k = base.I32_wrap_i64(p)
	if uint32(y) <= uint32(k) {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+80))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+k*20)+18)))
	if aa&4 == 0 {
		goto x
	}
	B = j
	C = y
y:
	D = base.I32_wrap_i64(int64(uint64(p) >> 32))
	if uint32(C) <= uint32(D) {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(B)+80))
	E = ad + D*20
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E)+18)))
	if ae&4 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8621362
	base.Wasm_trap_unreachable()
	for {
	}
x:
	l = k - 1
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(z) <= uint32(l) {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab+l<<2)))))
	ac = *(*int32)(unsafe.Add(a, uint32(A)+76))
	B = A
	C = ac
	goto y
j:
	J = G & -4
	goto o
k:
	o = H
	goto l
m:
	I = o
	goto n
}
func Fn3086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var R, e, S, x, f, T, U, V, W, X, Y, Z, g, b, y, z int32
	var r, h, A, i, B, aa, ab, ac, ad, ae, af, C, ag, ah, D, ai int32
	var aj, j, k, E, F, ak, l, G, H, s, n, I, J, t, al, K int32
	var c, am, an, o, L, ao, ap, aq, ar, as, N, at, au, av, aw, O int32
	var P, ax, ay, Q, az, aA, u, aB, v, aC, aD, p, aE, aF, aG, aH int32
	var w, aI, aJ, aK, aL, q int32
	_ = at
	R = m.G0
	e = R - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if S != 0 {
		goto h
	}
i:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if Z != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if x != 0 {
		goto k
	}
l:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(Y)
	goto i
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	T = *(*int32)(unsafe.Add(a, uint32(f)+140))
	U = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(T+U<<2))) = x
	V = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = V + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	goto l
m:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g == -1 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	z = e + 12
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if h == y {
		goto d
	}
	A = h + 5
	if A < h {
		goto o
	}
	if r != A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	j = 1
b:
	if j == 0 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = k - g
	F = 0
	if base.B2i32(E < k)^base.B2i32(F < g) == F {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 16
	m.StepsLeft = d
	return q
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if t == 0 {
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t)+28)))
	if al != 1 {
		goto e
	}
	K = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = 213
	an = *(*int32)(unsafe.Add(a, uint32(t)+56))
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = o + 5
	if L < K {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(aq-o) <= 4 {
		goto t
	}
	N = L
u:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	at = 25498664
	au = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if au&1 != 0 {
		goto v
	}
w:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = aw + o
	*(*int32)(unsafe.Add(a, uint32(O)+1)) = an
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(am)
	P = int32(*(*int8)(unsafe.Add(a, _consts[31])))
	if 0 <= P {
		Q = P
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax+o)+1)))
	Q = ay + 2
x:
	az = int32(*(*int8)(unsafe.Add(a, _consts[32])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+184))
	u = az + (aA - Q)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = u
	aB = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(aB) < uint32(u) {
		goto y
	}
z:
	v = 1
f:
	if v == 0 {
		q = K
		goto a
	}
e:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aC != 1 {
		goto g
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if aD != 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = p + 424
	aE = *(*int32)(unsafe.Add(a, uint32(p)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aE
	*(*int32)(unsafe.Add(a, uint32(p)+424)) = l0 + 76
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+80))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(aH)
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aG
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if aI == w {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = d - 1
	aL = Fn2985(m, aJ, aK)
	a = m.M
	d = m.StepsLeft
	if aL == 0 {
		q = w
		goto a
	}
g:
	q = 1
	goto a
o:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(z))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = r
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = i + 5
	if B < 0 {
		goto A
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+300))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(ad-i) <= 4 {
		goto B
	}
	C = B
C:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ah = 151
	*(*uint8)(unsafe.Add(a, uint32(ag+i))) = uint8(ah)
	D = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(ai) < uint32(D) {
		goto D
	}
E:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aj+i)+1)) = ac
	j = 1
	goto b
A:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+74)) = uint8(ab)
	j = 0
	goto b
B:
	m.StepsLeft = d - 1
	ae = Fn2959(m, b+12, 5)
	a = m.M
	d = m.StepsLeft
	if ae != 0 {
		af = *(*int32)(unsafe.Add(a, uint32(b)+20))
		C = af + 5
		goto C
	}
	j = 0
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	goto E
p:
	q = 0
	goto a
q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = g
	G = E
F:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	H = l + (ak + 1)
	s = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if s == 0 {
		goto c
	}
	n = l + s
	if base.B2i32(s < 0) != base.B2i32(n < l) {
		goto n
	}
	I = k - n
	J = 0
	if base.B2i32(I < k)^base.B2i32(J < n) == J {
		l = n
		G = I
		goto F
	}
	goto r
s:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(ao)+74)) = uint8(ap)
	v = 0
	goto f
t:
	m.StepsLeft = d - 1
	ar = Fn2959(m, c+12, 5)
	a = m.M
	d = m.StepsLeft
	if ar != 0 {
		as = *(*int32)(unsafe.Add(a, uint32(c)+20))
		N = as + 5
		goto u
	}
	v = 0
	goto f
v:
	av = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = av + 1
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = u
	goto z
}
func Fn3109(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, d, h, c, p, i, j, k, q, e, l, n, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		d = f
		h = g << 2
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			c = *(*int32)(unsafe.Add(a, uint32(d)))
			if c != 0 {
				p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
				if p == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(c)+8))
					if i == 0 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, i)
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
			j = 4
			k = h - j
			if k != 0 {
				d = d + j
				h = k
				continue
			}
			break
			break
		}
		q = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = q
	} else {
		e = f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	l = l0 + 12
	if l != e {
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 32
		*(*int32)(unsafe.Add(a, uint32(l0))) = l
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	o = l0 + 152
	if n != o {
		m.StepsLeft = b - 1
		Fn1062(m, n)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 32
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = o
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn3184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, C, D, o, p, E, d, q, r, s, t, F, G, e, f, g int32
	var H, u, I, J, v, K, w, h, x, y, z, A, L, l, N, i int32
	var n, O, P, Q, R, S, T, U, V, B, W, j, X, Y, k, Z int32
	var aa int32
	if l3&-268435456 == 268435456 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	n = l3 & -268238848
	if n != 537001984 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	T = *(*int32)(unsafe.Add(a, uint32(S+l3&65535<<2)))
	m.StepsLeft = b
	return T
a:
	aa = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(aa+c<<2))) = e
	m.StepsLeft = b
	return e
e:
	Y = m.G0
	k = Y - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	m.StepsLeft = b - 1
	Z = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = Z
	base.Wasm_trap_unreachable()
	for {
	}
f:
	W = m.G0
	j = W - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	m.StepsLeft = b - 1
	X = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = X
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return B
c:
	c = l3 & 268435455
	C = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(c) < uint32(C) {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(p) <= uint32(c) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = *(*int32)(unsafe.Add(a, uint32(E+c<<2)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q | 4
	r = d + 12
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if q&1 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	G = Fn6723(m, l1, t, r, s)
	a = m.M
	b = m.StepsLeft
	e = G
j:
	if e == 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if uint32(c) < uint32(f) {
		goto a
	}
	g = c - f + 1
	H = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if uint32(H-f) < uint32(g) {
		goto l
	}
	v = f
m:
	K = *(*int32)(unsafe.Add(a, uint32(l4)))
	w = 2
	h = K + v<<(uint(w)%32)
	x = h + g<<(uint(w)%32)
	y = h + 4
	if uint32(y) < uint32(x) {
		goto n
	}
	z = y
o:
	A = (z+(h^-1))&-4 + 4
	if A != 0 {
		goto p
	}
q:
	L = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	l = L + g
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = l
	if uint32(l) <= uint32(c) {
		goto e
	}
	goto a
g:
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	o = *(*int32)(unsafe.Add(a, uint32(D+c<<2)))
	if o != 0 {
		B = o
		goto b
	}
	goto h
i:
	m.StepsLeft = b - 1
	F = Fn6722(m, l1, t, r, s)
	a = m.M
	b = m.StepsLeft
	e = F
	goto j
k:
	m.StepsLeft = b
	return 0
r:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+73)) = uint8(N)
	m.StepsLeft = b
	return 0
l:
	u = 3
	m.StepsLeft = b - 1
	I = Fn11080(m, l4, g, 4, 2, u, u, 268435455)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	v = J
	goto m
n:
	z = x
	goto o
p:
	base.MemoryFill(m, h, int32(0), A)
	goto q
s:
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	V = *(*int32)(unsafe.Add(a, uint32(U+l3&255<<2)+uint32(_consts[34])))
	B = V
	goto b
d:
	if n == 536936448 {
		Q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
		R = *(*int32)(unsafe.Add(a, uint32(Q+l3&255<<2)+uint32(_consts[35])))
		m.StepsLeft = b
		return R
	}
	if n != 536870912 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	P = *(*int32)(unsafe.Add(a, uint32(O+l3&65535<<2)))
	m.StepsLeft = b
	return P
}
func Fn3202(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var O, P, v, l, w, x, b, n, o, y, Q, R, i, c, z, A int32
	var S, p, j, q, r, B, C, D, s, E, F, t, G, H, u, e int32
	var f, I, g, h, k, J, K, L, N int32
	_ = S
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if O != P {
		goto c
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x == 0 {
		goto f
	}
	b = w
	n = v
	o = 0
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	y = n & 65535
	if y|base.B2i32(uint32(b) < uint32(l)) == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = int32(*(*int8)(unsafe.Add(a, uint32(Q+o))))
	if y != 0 {
		goto i
	}
	i = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	z = base.I32_extend8_s(c)
	if 0 <= z {
		goto j
	}
	A = 0
	S = base.B2i32(c&224 == 192)
	if c&224 == 192 {
		goto k
	}
	if c&240 == 224 {
		goto l
	}
	if c&248 != 240 {
		goto a
	}
	p = 7
	j = 3
	q = A
	r = 65536
d:
	if l-i < j {
		goto a
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if -65 < B {
		goto a
	}
	C = c & p
	D = C << 6
	s = D | B&63
	if c&224 == 192 {
		goto m
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -65 < E {
		goto a
	}
	F = s << 6
	t = F | E&63
	if q != 0 {
		goto n
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	if -65 < G {
		goto a
	}
	H = t << 6
	u = t
	e = H | G&63
	f = H
e:
	if base.B2i32(u&32736 == 864)|base.B2i32(1114111 < uint32(f))|base.B2i32(uint32(e) < uint32(r)) != 0 {
		goto a
	}
	I = i + j
	if uint32(f) <= 65535 {
		goto o
	}
	g = I
	h = e&1023 | -9216
	k = int32(uint32(f)>>10) - 10304
b:
	J = 65535
	if k&J != R&J {
		goto c
	}
	K = o + 1
	if K != x {
		b = g
		n = h
		o = K
		goto g
	}
	L = g
	N = h
p:
	m.StepsLeft = d
	return base.B2i32(N&65535 == 0) & base.B2i32(uint32(l) <= uint32(L))
a:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = d
	return 0
f:
	L = w
	N = v
	goto p
h:
	m.StepsLeft = d
	return 0
i:
	g = b
	h = 0
	k = n
	goto b
j:
	g = i
	h = 0
	k = z
	goto b
k:
	p = 31
	j = 1
	q = A
	r = 128
	goto d
l:
	p = 15
	j = 2
	q = 1
	r = 2048
	goto d
m:
	u = C
	e = s
	f = D
	goto e
n:
	u = s
	e = t
	f = F
	goto e
o:
	g = I
	h = 0
	k = e
	goto b
}
func Fn3234(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, ab, o, ac, p, q, ad, r, s, ae, t, u, af, v, w, ag int32
	var x, y, ah, z, A, ai, B, C, aj, D, E, ak, F, e, f, G int32
	var H, al, am, an, g, I, ao, c, ap, aq, ar, as, J, at, K, L int32
	var au, av, h, i, N, O, aw, ax, ay, j, P, az, d, Q, R, S int32
	var T, U, V, k, W, l, X, Y, Z, aA, n int32
	_, _, _, _, _, _, _, _ = an, ap, aq, ar, as, at, au, ay
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ab
	o = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ac
	if o != 0 {
		goto c
	}
	p = 4
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ad
	if q != 0 {
		goto e
	}
	r = 4
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ae
	if s != 0 {
		goto g
	}
	t = 4
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = af
	if u != 0 {
		goto i
	}
	v = 4
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ag
	if w != 0 {
		goto k
	}
	x = 4
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ah
	if y != 0 {
		goto m
	}
	z = 4
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = ai
	if A != 0 {
		goto o
	}
	B = 8
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aj
	if C != 0 {
		goto q
	}
	D = 4
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = l1 + 291
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = ak
	if E != 0 {
		goto s
	}
	F = 4
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = F
	e = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if e == 0 {
		goto u
	}
	am = 0
	an = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(int32(1))))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e
	if g == am {
		goto a
	}
	I = 1
	ao = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(I)))
	if ao != I {
		goto a
	}
	c = g
v:
	m.StepsLeft = b - 1
	ap = Fn5928(m, c+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aq = Fn5928(m, c+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ar = Fn5928(m, c+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	as = Fn5928(m, c+60)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if J != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	K = Fn932(m, c+20)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto y
	}
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(av+40))) = K
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = o
	goto d
e:
	r = q
	goto f
g:
	t = s
	goto h
i:
	v = u
	goto j
k:
	x = w
	goto l
m:
	z = y
	goto n
o:
	B = A
	goto p
q:
	D = C
	goto r
s:
	F = E
	goto t
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+292))
	if h == 0 {
		goto z
	}
	ax = 0
	ay = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(int32(1))))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = h
	if j == ax {
		goto b
	}
	P = 1
	az = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(P)))
	if az != P {
		goto b
	}
	d = j
A:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if Q != 4 {
		goto B
	}
C:
	R = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if R != 28 {
		goto D
	}
E:
	S = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if S != 28 {
		goto F
	}
G:
	T = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if T != 28 {
		goto H
	}
I:
	U = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if U != 28 {
		goto J
	}
K:
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if V != 28 {
		goto L
	}
M:
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W != 0 {
		goto N
	}
	n = k
O:
	if n != 24 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return
u:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = G
	if f == G {
		goto a
	}
	H = 1
	al = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(H)))
	if al == H {
		c = f
		goto v
	}
	goto a
R:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
w:
	if uint32(J) <= 2 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	goto x
S:
	m.StepsLeft = b - 1
	at = Fn5928(m, c+48)
	a = m.M
	b = m.StepsLeft
	goto T
y:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if 8 <= uint32(L) {
		goto U
	}
	m.StepsLeft = b - 1
	au = Fn5928(m, c+8)
	a = m.M
	b = m.StepsLeft
V:
	goto R
U:
	if uint32(L) < 11 {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
z:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = N
	if i == N {
		goto b
	}
	O = 1
	aw = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(O)))
	if aw == O {
		d = i
		goto A
	}
	goto b
B:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	l = k
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 8
	Y = *(*int32)(unsafe.Add(a, uint32(l+X)))
	if Y != X {
		goto X
	}
Y:
	Z = l + 24
	if uint32(Z) < uint32(k+W*24) {
		l = Z
		goto W
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = aA
	goto O
X:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto Y
P:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto Q
}
func Fn3257(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, z, d, A, B, C, D, E, l, F, h, e, f, G, H, I int32
	var n, J, o, g, p, q, r, s, K, L, b, t, i, u, N, O int32
	var P, Q, R, v, S, T, U, j, V, w, x, W, X, y, Y, Z int32
	var aa, ab, ac int32
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	if z == k {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+73)) = uint8(ac)
	m.StepsLeft = c
	return 0
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = d + 416
	A = *(*int32)(unsafe.Add(a, uint32(d)+416))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = l0 + 144
	B = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+152)) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(d)+420))
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(l0)+164)) = -4294967296
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = C
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	h = *(*int32)(unsafe.Add(a, uint32(l1)+536))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if uint32(e) < uint32(h) {
		goto d
	}
	b = l
	t = h
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = t
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = i + 16
	if u < 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(P-i) <= 15 {
		goto g
	}
	v = u
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = 161
	*(*uint8)(unsafe.Add(a, uint32(S+i))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(b)+184))
	j = U - 1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = j
	V = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(V) < uint32(j) {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = w + 4
	if x < w {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	y = X + x
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+540))
	*(*int32)(unsafe.Add(a, uint32(y)+1)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+544))
	*(*int32)(unsafe.Add(a, uint32(y)+5)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = 5
	m.StepsLeft = c
	return 1
d:
	f = h - e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if uint32(G-e) < uint32(f) {
		goto k
	}
	n = e
l:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	o = 2
	g = J + n<<(uint(o)%32)
	p = g + f<<(uint(o)%32)
	q = g + 4
	if uint32(q) < uint32(p) {
		goto m
	}
	r = q
n:
	s = (r+(g^-1))&-4 + 4
	if s != 0 {
		goto o
	}
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = L
	t = K + f
	goto e
k:
	m.StepsLeft = c - 1
	H = Fn11128(m, l0+180, f, 64)
	a = m.M
	c = m.StepsLeft
	if H == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	n = I
	goto l
m:
	r = p
	goto n
o:
	base.MemoryFill(m, g, int32(0), s)
	goto p
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+74)) = uint8(O)
	m.StepsLeft = c
	return 0
g:
	m.StepsLeft = c - 1
	Q = Fn11124(m, b+12, 16, 128)
	a = m.M
	c = m.StepsLeft
	if Q != 0 {
		R = *(*int32)(unsafe.Add(a, uint32(b)+20))
		v = R + 16
		goto h
	}
	m.StepsLeft = c
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	goto j
}
func Fn3507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, I, J, h, K, w, x, i, l, n, L, N, y, O, z int32
	var P, A, g, e, B, o, Q, R, S, T, C, f, D, p, U, V int32
	var W, X, E, q, j, F, G, r, Y, s, t, Z, u, aa, v, H int32
	var ab, k, ac int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	h = l2 & 255
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	w = base.B2i32(I == d) | (base.B2i32(l1 != J) | base.B2i32(h != K))
	if w != 0 {
		x = d
	} else {
		x = c + 4460
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	if w == 0 {
		i = d
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			l = l0 + i
			n = i + c
			L = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
			*(*int32)(unsafe.Add(a, uint32(l+4))) = L
			N = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[41])))
			*(*int32)(unsafe.Add(a, uint32(l+8))) = N
			y = 12
			O = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42])))
			*(*int32)(unsafe.Add(a, uint32(l+y))) = O
			z = i + y
			if z != 516 {
				i = z
				continue
			}
			break
			break
		}
		P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
		A = 1
		g = 0
		e = c + 4468
		B = int32(uint32(P)>>(uint(A)%32)) + A
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			o = *(*int32)(unsafe.Add(a, uint32(e)))
			if o != 0 {
				if g != 0 {
					Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
					R = *(*int32)(unsafe.Add(a, uint32(o)+8))
					*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
					S = *(*int32)(unsafe.Add(a, uint32(e)))
					*(*int32)(unsafe.Add(a, uint32(S)+8)) = Q
					T = *(*int32)(unsafe.Add(a, uint32(e)))
					C = T
				} else {
					C = o
				}
				*(*int32)(unsafe.Add(a, uint32(e))) = 0
				f = C
			} else {
				f = g
			}
			D = B - 1
			if D != 0 {
				g = f
				e = e + 4
				B = D
				continue
			}
			break
			break
		}
		p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
		if p == 0 {
			q = f
		} else {
			if f != 0 {
				U = *(*int32)(unsafe.Add(a, uint32(f)+8))
				V = *(*int32)(unsafe.Add(a, uint32(p)+8))
				*(*int32)(unsafe.Add(a, uint32(f)+8)) = V
				W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
				*(*int32)(unsafe.Add(a, uint32(W)+8)) = U
				X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
				E = X
			} else {
				E = p
			}
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = 0
			q = E
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+520)) = q
		j = q
	} else {
		j = d
	}
	if uint32(h) < 45 {
		F = l1 + h<<2
		G = 0
		r = *(*int32)(unsafe.Add(a, uint32(F)+572))
		if r != 0 {
			Y = *(*int32)(unsafe.Add(a, uint32(r)+8))
			s = Y
		} else {
			s = G
		}
		t = *(*int32)(unsafe.Add(a, uint32(F+752)))
		if t != 0 {
			Z = *(*int32)(unsafe.Add(a, uint32(t)+8))
			u = Z
		} else {
			u = G
		}
		if j != 0 {
			aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
			v = aa
		} else {
			v = 0
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+548)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+544)) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+540)) = v
		*(*int32)(unsafe.Add(a, uint32(l0)+536)) = t
		*(*int32)(unsafe.Add(a, uint32(l0)+532)) = u
		*(*int32)(unsafe.Add(a, uint32(l0)+528)) = r
		*(*int32)(unsafe.Add(a, uint32(l0)+524)) = s
		if s != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+548)) = 1
			if u != 0 {
			} else {
				if v != 0 {
					H = 2
				} else {
					H = 3
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+548)) = H
			}
		}
		m.StepsLeft = b
		return l0
	}
	ab = m.G0
	k = ab - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	m.StepsLeft = b - 1
	ac = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = ac
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, am, x, an, y, r, e, z, A, ao, B, ap, C, D, h int32
	var i, E, F, aq, j, G, g, s, c, H, I, ar, as, k, at, au int32
	var av, aw, ax, ay, J, az, aA, K, L, N, O, P, t, Q, R, aB int32
	var S, l, T, U, aC, V, u, f, W, X, aD, Y, aE, Z, aa, n int32
	var o, ab, ac, aF, aG, aH, ad, ae, af, ag, aI, ah, aJ, p int32
	var ai, q, aj, ak, v, al int64
	w = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if base.B2i32(l3 == w)|base.B2i32(30 < uint32(d)) == w {
		goto e
	}
	O = 4096
	P = int32(uint32(d) >> 1)
	if uint32(O) <= uint32(P) {
		goto f
	}
	t = P
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = d - t
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Q+R<<2))))
	S = base.B2i32(aB&7 == 0)
	l = t + S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = l + T
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aC) < uint32(U) {
		goto h
	}
	ad = Q
	ae = T
i:
	af = R - S
	ag = l << 2
	if ag != 0 {
		goto j
	}
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aJ + l
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = af
	p = l
a:
	m.StepsLeft = b
	return p
e:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = am + d
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(an) < uint32(x) {
		goto l
	}
m:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = j
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = q
	aj = ai ^ ai<<23
	ak = q ^ (int64(uint64(q)>>26) ^ int64(uint64(aj)>>17)) ^ aj
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ak
	if d == j {
		p = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = j
	s = 0
	v = ak + q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = base.I64_extend_i32_u(s & 1)
	if al == v&1 {
		goto o
	}
	c = l1
p:
	if uint32(d-1) <= uint32(g) {
		goto d
	}
	H = G + g<<2
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I&7 != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = 2
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(ar+as<<(uint(k)%32)))) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(au+av<<(uint(k)%32))+4)) = I
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw + k
	L = k
q:
	N = L + g
	if uint32(N) < uint32(d) {
		g = N
		s = s + 1
		v = int64(uint64(v) >> (uint(al) % 64))
		goto n
	}
	m.StepsLeft = b
	return d
l:
	y = 0
	r = 1
	e = r << (uint(y-base.I32_clz(x-r)) % 32)
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e == z {
		h = e
		i = r
		goto b
	}
	A = 0
	if 1073741823 < uint32(e) {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	B = Fn1064(m, ao, e<<2)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(e) < uint32(C) {
		goto t
	}
	D = e
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	h = e
	i = 1
b:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = h - E
	if F != 0 {
		goto v
	}
w:
	if i == 0 {
		p = y
		goto a
	}
	goto m
r:
	h = z
	i = A
	goto b
s:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = ap
	i = A
	goto b
t:
	D = C
	goto u
v:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryFill(m, aq+E<<2, int32(159), F)
	goto w
o:
	c = l2
	goto p
d:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = 2
	az = *(*int32)(unsafe.Add(a, uint32(G+g<<(uint(J)%32))))
	*(*int32)(unsafe.Add(a, uint32(ax+ay<<(uint(J)%32)))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA + K
	L = K
	goto q
f:
	t = O
	goto g
h:
	V = 0
	u = 1
	f = u << (uint(V-base.I32_clz(U-u)) % 32)
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == W {
		n = f
		o = u
		goto c
	}
	X = 0
	if 1073741823 < uint32(f) {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Y = Fn1064(m, aD, f<<2)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(f) < uint32(Z) {
		goto z
	}
	aa = f
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
	n = f
	o = 1
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = n - ab
	if ac != 0 {
		goto B
	}
C:
	if o == 0 {
		p = V
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	ad = aH
	ae = aG
	goto i
x:
	n = W
	o = X
	goto c
y:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = aE
	o = X
	goto c
z:
	aa = Z
	goto A
B:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryFill(m, aF+ab<<2, int32(159), ac)
	goto C
j:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = 2
	base.MemoryCopy(m, aI+ae<<(uint(ah)%32), ad+af<<(uint(ah)%32), ag)
	goto k
}
func Fn3678(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var ad uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, af, i, ag, ah, x, y, ai, aj, z, A, B, ak, j, C int32
	var al, am, e, D, an, E, ao, ap, F, aq, ar, G, as, d, k, f int32
	var H, at, I, J, g, au, K, L, N, O, l, n, o, p, q, av int32
	var r, h, aw, s, t, ax, P, u, Q, ay, az, aA, aB, R, aC, S int32
	var aD, T, U, aE, aF, V, aG, aH, W, aI, aJ, aK, aL, v, aM, aN int32
	var X, aO, aP, Y, Z, aQ, aR, aa, aS, aT, ab, aU, aV, aW, aX, w int32
	var aY, aZ, ac, a0 int32
	_, _, _, _, _ = aw, aM, aO, aY, a0
	ae = m.G0
	c = ae - 32
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(l2) < uint32(af) {
		goto e
	}
f:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	aP = m.G1
	Y = 40
	*(*int32)(unsafe.Add(a, uint32(aP+Y))) = t
	Z = 8530192
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+Y)))
	m.StepsLeft = b - 1
	aa = Fn927(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, _consts[44]))
	if aS < 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aT = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	ab = aT
i:
	aU = *(*int32)(unsafe.Add(a, _consts[45]))
	aV = *(*int32)(unsafe.Add(a, _consts[46]))
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if aW == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aX = Fn1018(m, Z)
	a = m.M
	b = m.StepsLeft
	w = 25925896
	m.StepsLeft = b - 1
	aY = Fn985(m, Z, aX, 1, w)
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
j:
	m.StepsLeft = b - 1
	aZ = Fn1018(m, aa)
	a = m.M
	b = m.StepsLeft
	ac = 25925896
	m.StepsLeft = b - 1
	a0 = Fn985(m, aa, aZ, 1, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = aV
	*(*int32)(unsafe.Add(a, _consts[45])) = aU
	if base.B2i32(ab == 0) == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aD = m.G1
	T = 40
	*(*int32)(unsafe.Add(a, uint32(aD+T))) = B
	U = 8530256
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE+T)))
	m.StepsLeft = b - 1
	V = Fn927(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, _consts[44]))
	if aG < 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aH = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	W = aH
o:
	aI = *(*int32)(unsafe.Add(a, _consts[45]))
	aJ = *(*int32)(unsafe.Add(a, _consts[46]))
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if aK == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aL = Fn1018(m, U)
	a = m.M
	b = m.StepsLeft
	v = 25925896
	m.StepsLeft = b - 1
	aM = Fn985(m, U, aL, 1, v)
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
p:
	m.StepsLeft = b - 1
	aN = Fn1018(m, V)
	a = m.M
	b = m.StepsLeft
	X = 25925896
	m.StepsLeft = b - 1
	aO = Fn985(m, V, aN, 1, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = aJ
	*(*int32)(unsafe.Add(a, _consts[45])) = aI
	if base.B2i32(W == 0) == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8593420
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if l2 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if 1048560 < uint32(i) {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	x = i + ah
	if x == 0 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, _consts[49]))
	ai = base.I32_rem_u_s(x, y)
	if ai != 0 {
		goto t
	}
	aj = base.I32_rem_u_s(1048576-i, y)
	if aj != 0 {
		goto s
	}
c:
	z = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	A = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	m.StepsLeft = b - 1
	B = Fn1044(m, z)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(l2) < uint32(ak) {
		goto v
	}
w:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = 0
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	H = f & 128
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = f & 15
	if I == k {
		n = k
		o = k
		goto a
	}
	J = m.G1
	g = J + 52
	au = *(*int32)(unsafe.Add(a, uint32(g)+20))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if au != K&1073741823 {
		s = 63
		goto b
	}
	if f&3 != 1 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if L == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = L - 1
	t = 0
x:
	if t != 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ax != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A != S {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l2
	goto f
v:
	j = l2 << 2
	C = l2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(al+j)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	D = *(*int32)(unsafe.Add(a, uint32(e)+64))
	an = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if D == an {
		goto D
	}
	F = D
E:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(aq+F<<2))) = am
	ar = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ar + 1
F:
	G = C + 1
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(G) < uint32(as) {
		j = j + 4
		C = G
		goto C
	}
	goto w
D:
	E = 3
	m.StepsLeft = b - 1
	ao = Fn11080(m, e+60, 1, 4, 2, E, E, 268435455)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+64))
	F = ap
	goto E
b:
	t = s
	goto x
a:
	p = d + 4
G:
	ad++
	if ad&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	av = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(q), base.Ui32(n)))
	if q != av {
		goto G
	}
	r = 0
	if base.B2i32(I == r)|base.B2i32(H == r) == r {
		goto H
	}
I:
	h = 0
	if base.B2i32(at == h)&base.B2i32(h <= q) != 0 {
		s = h
		goto b
	}
	aw = base.AtomicNotify(m, p, int32(0), int32(1))
	s = h
	goto b
d:
	if H != 0 {
		goto J
	}
K:
	N = K << 1 & (f << 29) >> 31 & 2147483647
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(O))) = l
	if l == J+124 {
		n = N
		o = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l-4))) = O
	n = N
	o = g
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = d + 16
	goto K
H:
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = 0
	goto I
y:
	P = 0
	u = P
	Q = P
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(ay+u)))
	aA = *(*int32)(unsafe.Add(a, _consts[50]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+324))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, az)
	a = m.M
	b = m.StepsLeft
	R = Q + 1
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(R) < uint32(aC) {
		u = u + 4
		Q = R
		goto L
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto B
n:
	W = 0
	goto o
q:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto r
h:
	ab = 0
	goto i
k:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto l
}
func Fn3713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var R, S, T, U, V, p, q, W, X, Y, Z, r, aa, ab, e, s int32
	var ac, ad, f, g, h, t, u, b, v, ae, w, x, y, c, z, af float64
	var ag, A, ah, B, C, D, E, F, G, i, H, I, ai, J, K, d float64
	var j, k, L, N, l float64
	var n, aj, O, P, o, Q int64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+104)))
	if R == 0 {
		if uint32(l1) <= 1048575 {
			ac = *(*float64)(unsafe.Add(a, uint32(l4)+48))
			b = ac
		} else {
			S = 0
			T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l5)))))
			if T == S {
				ad = *(*float64)(unsafe.Add(a, uint32(l4)+48))
				b = ad
			} else {
				f = *(*float64)(unsafe.Add(a, uint32(l4)+56))
				g = base.F64_convert_i32_u(l1)
				U = *(*int32)(unsafe.Add(a, uint32(l4)+16))
				h = base.F64_convert_i32_u(U)
				if base.F64_lt(g, h) != 0 {
					b = f
				} else {
					t = *(*float64)(unsafe.Add(a, uint32(l4)+64))
					V = *(*int32)(unsafe.Add(a, uint32(l4)+20))
					u = base.F64_convert_i32_u(V)
					if base.F64_lt(g, u) == 0 {
						b = t
					} else {
						b = base.F64_add(f, base.F64_mul(base.F64_sub(t, f), base.F64_div(base.F64_sub(g, h), base.F64_sub(u, h))))
					}
				}
			}
		}
		p = *(*int32)(unsafe.Add(a, uint32(l4)+12))
		if uint32(p) < uint32(l1) {
			q = l1
		} else {
			q = p
		}
		v = base.F64_mul(b, base.F64_convert_i32_u(q))
		W = *(*int32)(unsafe.Add(a, uint32(l4)))
		ae = *(*float64)(unsafe.Add(a, uint32(l4)+32))
		w = base.F64_div(base.F64_convert_i32_u(W), ae)
		if base.F64_gt(w, v) != 0 {
			x = v
		} else {
			x = w
		}
		d = base.F64_convert_i32_u(l1)
		n = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x))
	} else {
		y = base.F64_convert_i32_u(l1)
		c = base.F64_mul(y, float64(9.5367431640625e-07))
		z = base.F64_mul(c, float64(3))
		af = *(*float64)(unsafe.Add(a, uint32(l4)+112))
		ag = *(*float64)(unsafe.Add(a, uint32(l2)))
		X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
		if X != 0 {
			A = ag
		} else {
			A = float64(0)
		}
		ah = *(*float64)(unsafe.Add(a, uint32(l3)))
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
		if Y != 0 {
			B = ah
		} else {
			B = float64(200)
		}
		C = base.F64_mul(af, base.F64_sqrt(base.F64_mul(base.F64_add(c, float64(5)), base.F64_div(A, B))))
		if base.F64_lt(z, C) != 0 {
			D = z
		} else {
			D = C
		}
		E = base.F64_add(c, D)
		F = base.F64_add(c, float64(3))
		G = float64(10)
		if base.F64_gt(F, G) != 0 {
			i = F
		} else {
			i = G
		}
		if base.F64_lt(i, E) != 0 {
			H = E
		} else {
			H = i
		}
		I = base.F64_mul(H, float64(1.048576e+06))
		Z = *(*int32)(unsafe.Add(a, uint32(l4)))
		ai = *(*float64)(unsafe.Add(a, uint32(l4)+32))
		J = base.F64_div(base.F64_convert_i32_u(Z), ai)
		if base.F64_lt(I, J) != 0 {
			K = I
		} else {
			K = J
		}
		d = y
		n = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(K))
	}
	r = base.I32_wrap_i64(n)
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	O = n + aj
	j = *(*float64)(unsafe.Add(a, uint32(l4)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	k = base.F64_convert_i32_u(aa)
	if base.F64_lt(d, k) != 0 {
		l = j
	} else {
		L = *(*float64)(unsafe.Add(a, uint32(l4)+32))
		ab = *(*int32)(unsafe.Add(a, uint32(l4)+20))
		N = base.F64_convert_i32_u(ab)
		if base.F64_lt(d, N) == 0 {
			l = L
		} else {
			l = base.F64_add(j, base.F64_mul(base.F64_sub(L, j), base.F64_div(base.F64_sub(d, k), base.F64_sub(N, k))))
		}
	}
	P = base.I64_trunc_sat_f64_u(base.F64_mul(l, base.F64_convert_i32_u(r)))
	if uint64(P) < uint64(O) {
		o = O
	} else {
		o = P
	}
	if 4294967295 <= uint64(o) {
		Q = 4294967295
	} else {
		Q = o
	}
	e = base.I32_wrap_i64(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(s == -1)|base.B2i32(uint32(s) <= uint32(e)) == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	} else {
	}
	return
}
func Fn3741(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, j, v, k, w, x, U, y, z, c, e, l, f, n, A int32
	var d, o, B, V, W, C, D, E, X, Y, p, F, G, q, H, Z int32
	var I, aa, ab, ac, g, h, i, J, K, L, N, ad, O, r, ae, af int32
	var s, P, Q, R, S, T int32
	_, _ = ab, ac
	t = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[51]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[52]))))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == k&65535 {
		goto b
	}
	y = k
	z = v
c:
	c = l0
	e = y
	l = z
	f = 48
	n = t
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = l & 65535
	d = l0 + A
	o = d & -1048576
	B = o | 64
	V = 0
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B+int32(uint32(d)>>6)&16380-256)))))
	C = int32(uint32(d) >> 3)
	if int32(uint32(W)>>(uint(C)%32))&1 == V {
		goto e
	}
f:
	p = A & 4095
	if p != f&65535 {
		goto g
	}
	G = c
h:
	g = G
	h = p + 88
	i = n + 1
i:
	J = l + j
	K = 65535
	L = J & K
	if base.B2i32(4095 < uint32(L))|base.B2i32(L != e&K) == 0 {
		goto j
	}
	O = e
	r = J
k:
	if r&65535 != 4096 {
		c = g
		e = O
		l = r
		f = h
		n = i
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ae & -2
	if h&65535 != 4096 {
		s = g
		P = h
		Q = i
		goto a
	}
	S = g
	T = i
l:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	m.StepsLeft = b
	return T
a:
	R = 4008
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(R)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(P)
	S = l0 | R
	T = Q
	goto l
m:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af & -2
	s = l0
	P = 48
	Q = t
	goto a
b:
	w = int32(uint32(k) >> 16)
	x = j + w
	if x&65535 == 4096 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	y = U
	z = x
	goto c
n:
	q = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if q != 0 {
		goto o
	}
p:
	base.MemoryFill(m, d, int32(75), int32(88))
	g = c
	h = f
	i = n
	goto i
e:
	D = 1
	E = C&131071 + D
	X = 0
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B+int32(uint32(E)>>3)&32764-256)))))
	if int32(uint32(Y)>>(uint(E)%32))&D == X {
		goto n
	}
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	F = p - 88
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(F)
	G = F&65535 + l0
	goto h
o:
	H = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if H != 0 {
		goto q
	}
r:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if Z == 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	I = *(*int32)(unsafe.Add(a, uint32(o)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aa == 5 {
		goto u
	}
v:
	ac = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(I)+48)), base.Ui32(int32(40))))
	goto t
u:
	ab = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(I)+56)), base.Ui32(int32(40))))
	goto v
j:
	N = int32(uint32(e) >> 16)
	ad = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	O = ad
	r = j + N
	goto k
}
func Fn3750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aa, c, ab, g, x, y, i, z, p, q, A, B, C, D, ac int32
	var E, F, G, H, r, s, t, I, ad, J, K, L, j, N, d, ae int32
	var k, u, O, P, af, l, n, ag, Q, R, h, ah, S, e, T, ai int32
	var aj, U, V, ak, v, W, X, al, am, o, an, Y, Z, ao, w, ap int32
	var aq, ar int32
	var as, at, au int64
	_ = ar
	f = 0
	aa = m.G0
	c = aa - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ab == f {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = -2
	y = l2 * -480352335
	if uint32(y) <= 1 {
		goto f
	}
	i = y & x
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	p = int32(uint32(i) >> (uint(z) % 32))
	q = *(*int32)(unsafe.Add(a, uint32(g+p<<2)))
	if q == 0 {
		goto a
	}
	A = 32 - z
	if g != 0 {
		goto h
	}
	B = 0
i:
	C = g + B<<2
	if i == q&-2 {
		goto j
	}
k:
	E = -1
	F = int32(int64(E<<(uint(A)%32)) ^ int64(E))
	G = F & (p + 1)
	H = *(*int32)(unsafe.Add(a, uint32(g+G<<2)))
	if H == 0 {
		goto a
	}
	r = 2
	s = H
	t = G
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == s&-2 {
		goto m
	}
n:
	J = (r + t) & F
	K = *(*int32)(unsafe.Add(a, uint32(g+J<<2)))
	if K != 0 {
		r = r + 1
		s = K
		t = J
		goto l
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return l0
f:
	i = x
	goto g
h:
	B = int32(1) << (uint(A) % 32)
	goto i
d:
	if uint32(L) < 2 {
		goto a
	}
	N = l0 + 20
	d = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if d != 0 {
		goto o
	}
	k = 0
p:
	u = d + k<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	O = u + k<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	P = j + 8
	if d == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1 < uint32(af) {
		goto e
	}
	l = k<<2 + d + 8
	n = d + 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(O) <= uint32(l) {
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ag) < 2 {
		l = l + 8
		n = n + 4
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
e:
	as = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(N))) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = at
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+40)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(Q)
	h = c + 8
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	if ah != R {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	au = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = au + 256
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	T = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	U = 32 - aj
	V = int32(1) << (uint(U) % 32)
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ak != 0 {
		goto s
	}
	v = 0
t:
	if uint32(T+ai) < uint32(int32(uint32(v*3)>>2)) {
		goto b
	}
	W = 2
	if uint32(T) < uint32(int32(uint32(v)>>(uint(W)%32))) {
		goto u
	}
	X = V
v:
	m.StepsLeft = b - 1
	al = Fn1130(m, e, X, 0)
	a = m.M
	b = m.StepsLeft
	if al != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1131(m, e)
	a = m.M
	b = m.StepsLeft
b:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+21)))
	if am != 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	an = *(*int32)(unsafe.Add(a, uint32(o)+20))
	Y = an << 2
	if 12 <= uint32(Y) {
		goto w
	}
	w = 4
x:
	ap = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ap == 0 {
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if int32(uint32(w)>>(uint(32-aq)%32)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ar = Fn1130(m, o, w, 0)
	a = m.M
	b = m.StepsLeft
c:
	goto a
j:
	D = C + p*56
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if ac == l2 {
		L = q
		j = D
		goto d
	}
	goto k
m:
	I = C + t*56
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if ad == l2 {
		L = s
		j = I
		goto d
	}
	goto n
o:
	k = int32(1) << (uint(32-ae) % 32)
	goto p
s:
	v = V
	goto t
u:
	X = W << (uint(U) % 32)
	goto v
w:
	Z = 1
	ao = base.I32_div_u_s(Y|2, int32(3))
	w = Z << (uint(0-base.I32_clz(ao-Z)) % 32)
	goto x
}
func Fn3772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var aC uint32
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, aD, d, aE, O, g, w, P, n, Q, b, aF, e, R, S, x int32
	var T, y, U, V, aG, W, X, z, h, o, p, A, B, Y, q, Z int32
	var aH, aI, aa, ab, ac, aJ, aK, C, ad, ae, D, E, F, G, af, ag int32
	var ah, ai, aL, H, aj, r, I, f, ak, al, s, aM, aN, aO, am, an int32
	var ao, t, aP, ap, J, aq, K, ar, aQ, aR, L, i, as, aS, aT, aU int32
	var at, aV, j, aW, N, au, av, aX, aY, aZ, a0, a1, u, a2, aw, a3 int32
	var a4, ax, k, l, a5 int32
	var a6, ay, az, aA, aB, a7, a8, a9, ba int64
	_ = a5
	v = 0
	aD = m.G0
	d = aD - 16
	m.G0 = d
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O == v {
		goto f
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[51]))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[53]))))
	P = l2 + 4
	n = O
	Q = v
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if n == b {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aF
i:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[52]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[51]))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[52]))))
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if T == y&65535 {
		goto j
	}
	W = T
	X = y
k:
	z = W
	h = b
	o = X
	p = R
	A = e
	B = e
l:
	aC++
	if aC&2047 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = z & 65535
	q = b + Y
	Z = q&-1048576 | 64
	aH = 0
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z+int32(uint32(q)>>6)&16380-256)))))
	aa = int32(uint32(q) >> 3)
	if int32(uint32(aI)>>(uint(aa)%32))&1 == aH {
		goto m
	}
n:
	C = Y & 4095
	if C != p&65535 {
		goto o
	}
	ae = h
p:
	D = ae
	E = g + C
	F = A + 1
	G = B
q:
	af = z + x
	ag = 65535
	ah = af & ag
	if base.B2i32(4095 < uint32(ah))|base.B2i32(ah != o&ag) == 0 {
		goto r
	}
	H = af
	aj = o
s:
	if H&65535 != 4096 {
		z = H
		h = D
		o = aj
		p = E
		A = F
		B = G
		goto l
	}
	r = D
	I = E
	f = F
	ak = G
t:
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if al&1 != 0 {
		goto u
	}
	am = al
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am & -2
	if I&65535 != 4096 {
		goto w
	}
	ao = r
x:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	if w == f {
		L = e
		goto b
	}
	t = w - f
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t == aP {
		goto y
	}
	J = 1
	aq = int32(uint32(t+J) >> (uint(J) % 32))
	if t&J == 0 {
		L = aq
		goto b
	}
	K = P + aq<<2
	ar = *(*int32)(unsafe.Add(a, uint32(K)))
	if ar == 0 {
		goto z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = b
c:
	j = f + Q
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	ay = a6 - base.I64_extend_i32_u(w)
	*(*int64)(unsafe.Add(a, uint32(l4))) = ay
	if 0 < ay {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if aW&1 != 0 {
		goto d
	}
	N = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if au == 1 {
		k = N
		l = j
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if av == 0 {
		goto e
	}
	aX = 0
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av)))))
	if aY == aX {
		goto e
	}
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(aZ)
e:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if a0 != 0 {
		k = N
		l = j
		goto a
	}
	if au == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax != 0 {
		n = ax
		Q = j
		goto g
	}
	k = 1
	l = j
a:
	a5 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aE)+2292)), base.Ui32(l)))
	m.G0 = d + 16
	m.StepsLeft = c
	return k
C:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = 1
	l = v
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto i
b:
	i = P + L<<2
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if as == 0 {
		goto D
	}
	aS = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = b
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	at = aU
E:
	aV = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	goto c
j:
	U = int32(uint32(y) >> 16)
	V = x + U
	if V&65535 != 4096 {
		aG = *(*int32)(unsafe.Add(a, uint32(b+U)))
		W = V
		X = aG
		goto k
	}
	r = b
	I = R
	f = e
	ak = e
	goto t
F:
	if g != 0 {
		goto G
	}
H:
	D = h
	E = p
	F = A
	G = B + 1
	goto q
m:
	ab = 1
	ac = aa&131071 + ab
	aJ = 0
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z+int32(uint32(ac)>>3)&32764-256)))))
	if int32(uint32(aK)>>(uint(ac)%32))&ab == aJ {
		goto F
	}
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(p)
	ad = C - g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(ad)
	ae = ad&65535 + b
	goto p
G:
	base.MemoryFill(m, q, int32(75), g)
	goto H
r:
	ai = int32(uint32(o) >> 16)
	aL = *(*int32)(unsafe.Add(a, uint32(b+ai)))
	H = x + ai
	aj = aL
	goto s
u:
	s = *(*int32)(unsafe.Add(a, uint32(b&-1048576)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+1640))
	*(*int32)(unsafe.Add(a, uint32(s)+1640)) = aM + (f + ak)
	aN = *(*int32)(unsafe.Add(a, uint32(s)+1644))
	*(*int32)(unsafe.Add(a, uint32(s)+1644)) = aN + f
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = aO
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(I)
	an = 4096 - g
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(an)
	ao = b + an
	goto x
y:
	ap = 1
	L = int32(uint32(t)>>(uint(ap)%32)) + ap
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(K))) = b
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	at = b
	goto E
A:
	a1 = m.G0
	u = a1 - 16
	m.G0 = u
	a2 = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = c - 1
	aw = Fn918(m, a2, 1, u+8)
	a = m.M
	c = m.StepsLeft
	if aw != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	az = *(*int64)(unsafe.Add(a, uint32(u)+8))
	aA = 1000000000
	aB = base.I64_div_u_s(az, aA)
	*(*int64)(unsafe.Add(a, uint32(d))) = aB
	a7 = az - aB*aA
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(a7)
J:
	m.G0 = u + 16
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if a4 != 0 {
		goto C
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	a9 = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	ba = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(a8) <= uint64(a9+ba*1000000000) {
		k = N
		l = j
		goto a
	}
	goto B
I:
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a3+40))) = aw
	goto J
}
func Fn3773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, K, d, L, t, N, n, u, i, v, b, O, w, o, j, P int32
	var x, p, y, q, z, Q, R, r, e, A, S, T, U, B, V, f int32
	var W, s, C, D, X, Y, Z, aa, ab, k, ac, E, ad, ae, F, g int32
	var h, af int32
	var ag, G, H, I, J, ah, ai, aj, ak int64
	_ = af
	l = 0
	K = m.G0
	d = K - 16
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t == l {
		goto f
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[51]))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+uint32(_consts[53]))))
	u = l2 + 4
	i = t
	v = l
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if i == b {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
i:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	m.StepsLeft = c - 1
	o = Fn3819(m, b, l0, l3, N)
	a = m.M
	c = m.StepsLeft
	if n == o {
		r = w
		goto b
	}
	j = n - o
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j == P {
		goto j
	}
	p = 1
	y = int32(uint32(j+p) >> (uint(p) % 32))
	if j&p == 0 {
		r = y
		goto b
	}
	q = u + y<<2
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if z == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b
c:
	f = o + v
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	G = ag - base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(l4))) = G
	if 0 < G {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+43)))
	if W&1 != 0 {
		goto d
	}
	s = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if C == 1 {
		g = s
		h = f
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if D == 0 {
		goto e
	}
	X = 0
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if Y == X {
		goto e
	}
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+40)) = uint8(Z)
e:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+40)))
	if aa != 0 {
		g = s
		h = f
		goto a
	}
	if C == 0 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 1000
d:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F != 0 {
		i = F
		v = f
		goto g
	}
	g = 1
	h = f
a:
	af = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(L)+2292)), base.Ui32(h)))
	m.G0 = d + 16
	m.StepsLeft = c
	return g
n:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = 1
	h = l
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto i
b:
	e = u + r<<2
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if A == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = b
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	B = U
p:
	V = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	goto c
j:
	x = 1
	r = int32(uint32(j)>>(uint(x)%32)) + x
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	B = b
	goto p
l:
	ab = m.G0
	k = ab - 16
	m.G0 = k
	ac = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = c - 1
	E = Fn918(m, ac, 1, k+8)
	a = m.M
	c = m.StepsLeft
	if E != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	H = *(*int64)(unsafe.Add(a, uint32(k)+8))
	I = 1000000000
	J = base.I64_div_u_s(H, I)
	*(*int64)(unsafe.Add(a, uint32(d))) = J
	ah = H - J*I
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(ah)
r:
	m.G0 = k + 16
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+32)))
	if ae != 0 {
		goto n
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	aj = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	ak = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(ai) <= uint64(aj+ak*1000000000) {
		g = s
		h = f
		goto a
	}
	goto m
q:
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(ad+40))) = E
	goto r
}
func Fn3789(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, i, r, k, K, L, g, N, O, P, d, n, s, Q, t, R int32
	var u, v, S, T, U, w, h, V, o, x, y, W, X, z, Y, j int32
	var f, l, A, Z, B, aa, ab, C, D, E, c, ac, ad, F, ae, G int32
	var af, H, ag, ah, ai, p, aj, ak, I, al, am, e, q, an int32
	var ao, ap int64
	J = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	i = J & -4
	r = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = (r+1)&16777215 | r&-16777216
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+82)))
	if K != 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1309)))
	if L != 1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	N = *(*int32)(unsafe.Add(a, uint32(g)+152))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-1048576)+9)))
	if uint32(l1&1048575|O<<20) <= uint32(N) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if P&-536870912 == 1073741824 {
		goto e
	}
	d = k + 1568
f:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	s = n + 24
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(s) <= uint32(Q) {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+68))
	w = 0
	h = *(*int32)(unsafe.Add(a, uint32(U)+80))
	m.StepsLeft = b - 1
	V = Fn3680(m, h)
	a = m.M
	b = m.StepsLeft
	if V != 99 {
		j = w
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	x = o + 8
	y = o + 24
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(W) < uint32(y) {
		j = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	*(*int32)(unsafe.Add(a, uint32(o))) = 1 | d
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = X + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	if z != 200 {
		j = x
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = d
	j = x
c:
	if j != 0 {
		c = j
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(k)+560))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if uint32(l) < uint32(A) {
		goto h
	}
	if l == 0 {
		goto i
	}
	B = f + A
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aa)
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(B)+2)))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(ab)
j:
	C = f + l
	if C != 0 {
		c = C
		goto a
	}
i:
	D = 0
	m.StepsLeft = b - 1
	E = Fn3394(m, k+208, 42, D)
	a = m.M
	b = m.StepsLeft
	if E == D {
		goto k
	}
	c = E
a:
	ac = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if ac != 0 {
		goto l
	}
m:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	F = 16
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ae) < 3 {
		p = F
		goto d
	}
	G = c + 8
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = af << 2
	m.StepsLeft = b - 1
	ag = Fn3700(m, G, c, H)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		p = F
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	p = H + 16
d:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aj + p
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ak + I
	al = c | I
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(al))
	m.StepsLeft = b
	return c
k:
	am = m.G0
	e = am - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8572203
	q = e + 32
	m.StepsLeft = b - 1
	Fn3720(m, q, 8452071, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	an = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	Fn973(m, an, 8631474, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = q
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = i
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	t = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = d | t
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = R + t
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	v = n + 8
	if u != 200 {
		c = v
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = d
	c = v
	goto a
h:
	Z = l + 16
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Z)
	goto j
l:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(ad)
	goto m
}
func Fn3819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, x, y, k, z, l, A, B, W, C, D, n, d, f, g, o int32
	var p, E, c, F, X, Y, G, H, I, Z, aa, q, J, K, ab, ac int32
	var ad, ae, af, r, s, t, u, L, N, O, P, ag, v, Q, h, w int32
	var i, R, S, j, ah, ai, aj, T, U, V int32
	e = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[52]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[51]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[52]))))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == l&65535 {
		goto a
	}
	C = z
	D = l
b:
	n = C
	d = l0
	f = D
	g = x
	o = e
	p = e
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = n & 65535
	c = l0 + E
	F = c&-1048576 | 64
	X = 0
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(c)>>6)&16380-256)))))
	G = int32(uint32(c) >> 3)
	if int32(uint32(Y)>>(uint(G)%32))&1 == X {
		goto d
	}
e:
	q = E & 4095
	if q != g&65535 {
		goto f
	}
	K = d
g:
	r = K
	s = l3 + q
	t = o + 1
	u = p
h:
	L = n + k
	N = 65535
	O = L & N
	if base.B2i32(4095 < uint32(O))|base.B2i32(O != f&N) == 0 {
		goto i
	}
	v = L
	Q = f
j:
	if v&65535 != 4096 {
		n = v
		d = r
		f = Q
		g = s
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
	m.StepsLeft = b
	return i
a:
	A = int32(uint32(l) >> 16)
	B = k + A
	if B&65535 != 4096 {
		W = *(*int32)(unsafe.Add(a, uint32(l0+A)))
		C = B
		D = W
		goto b
	}
	h = l0
	w = x
	i = e
	R = e
	goto k
p:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	b = m.StepsLeft
	if l3 != 0 {
		goto q
	}
r:
	r = d
	s = g
	t = o
	u = p + 1
	goto h
d:
	H = 1
	I = G&131071 + H
	Z = 0
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(I)>>3)&32764-256)))))
	if int32(uint32(aa)>>(uint(I)%32))&H == Z {
		goto p
	}
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(g)
	J = q - l3
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(J)
	K = J&65535 + l0
	goto g
q:
	base.MemoryFill(m, c, int32(75), l3)
	goto r
i:
	P = int32(uint32(f) >> 16)
	ag = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	v = k + P
	Q = ag
	goto j
l:
	j = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+1640))
	*(*int32)(unsafe.Add(a, uint32(j)+1640)) = ah + (i + R)
	ai = *(*int32)(unsafe.Add(a, uint32(j)+1644))
	*(*int32)(unsafe.Add(a, uint32(j)+1644)) = ai + i
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = aj
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(w)
	U = 4096 - l3
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(U)
	V = l0 + U
	goto o
}
func Fn3882(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, S, o, z, T, p, q, U, h, e, d, V, r, W, A int32
	var X, B, i, s, Y, t, C, Z, u, v, aa, j, f, c, ab, k int32
	var w, ac, D, ad, E, F, l, G, H, ae, x, I, af, y, ag, ah int32
	var J, K, L, N, O, ai, P, Q, R int32
	g = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == g {
		h = g
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if S&1 != 0 {
		h = g
		goto c
	}
	o = n
	z = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = T + z
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	if q == 0 {
		h = p
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if U&1 == 0 {
		o = q
		z = p
		goto f
	}
	h = p
c:
	e = h - l1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if V&1 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(r) <= uint32(e) {
		goto h
	}
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r - e
a:
	i = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == i {
		j = i
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if Y&1 != 0 {
		j = i
		goto d
	}
	t = s
	C = i
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = Z + C
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if v == 0 {
		j = u
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if aa&1 == 0 {
		t = v
		C = u
		goto i
	}
	j = u
d:
	f = j - l2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ab&1 != 0 {
		goto b
	}
	k = c + 12
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(w) <= uint32(f) {
		goto k
	}
	if f == 0 {
		goto b
	}
	K = f
	L = w
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = k + L<<2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	if O != 0 {
		goto m
	}
n:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	P = 1
	Q = ai - P
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	R = K - P
	if R != 0 {
		K = R
		L = Q
		goto l
	}
b:
	m.StepsLeft = b
	return
h:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(W))) = A
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = X
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	B = e - r
	if B != 0 {
		e = B
		goto g
	}
	goto a
k:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = D
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E != 0 {
		goto o
	}
p:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if af != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == c {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ah
e:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	J = f - w
	if J != 0 {
		f = J
		goto j
	}
	goto b
o:
	F = 0
	l = c + 16
	G = E
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	if H != 0 {
		goto r
	}
	x = G
s:
	I = F + 1
	if uint32(I) < uint32(x) {
		F = I
		l = l + 4
		G = x
		goto q
	}
	goto p
r:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	x = ae
	goto s
m:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto n
}
func Fn3984(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var g, e, l, y, i, z, A, n, B, C, D, E, F, G, j, o int32
	var p, q, H, I, J, r, K, d, s, h, f, t, L, N, u, O int32
	var P, k, Q, R, S, T, U, v, V, W, X, w, Y, b, x int32
	if 2 <= l1 {
		goto g
	}
	h = l0
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if f == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+44))
	L = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if uint32(L-t) < uint32(l1-t) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+64))
	switch N {
	case 0:
		goto i
	case 1:
		goto j
	case 2, 3:
		goto k
	default:
	case 8:
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = c
	return
g:
	g = l0
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if e == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+44))
	y = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if uint32(y-l) < uint32(l1-l) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+64))
	switch i {
	case 0:
		goto o
	case 1:
		goto p
	case 2, 3:
		goto q
	default:
		goto m
	case 8:
		goto r
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if s != 0 {
		g = s
		goto n
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	goto d
s:
	J = *(*int32)(unsafe.Add(a, uint32(e)+52))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+8)) = uint8(r)
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = J + K
	d = r
	goto b
r:
	q = 1
	H = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if H != -2147483648 {
		d = q
		goto b
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+9)) = uint8(I)
	d = q
	goto b
q:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if C != 0 {
		j = i
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if D != -2147483648 {
		j = i
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+92))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+64))
	j = G
f:
	o = 2
	if j == o {
		goto t
	}
	p = 1
u:
	d = p
	goto b
p:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if A != 0 {
		goto v
	}
	n = 1
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = B + n
	d = n
	goto b
o:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if z == 0 {
		goto s
	}
	d = 1
	goto b
v:
	d = 1
	goto b
t:
	p = o
	goto u
c:
	x = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if x != 0 {
		h = x
		goto h
	}
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	goto c
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if W != 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+52))
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+8)) = uint8(w)
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = X + Y
	b = w
	goto a
j:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if U != 0 {
		goto x
	}
	v = 1
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = V + v
	b = v
	goto a
k:
	k = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if Q != 0 {
		b = k
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if R != -2147483648 {
		b = k
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+92))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = T
	b = k
	goto a
l:
	u = 1
	O = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if O != -2147483648 {
		b = u
		goto a
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+9)) = uint8(P)
	b = u
	goto a
x:
	b = 1
	goto a
w:
	b = 1
	goto a
}
func Fn4025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, t, V, u, W, v, k, w, X, Y, x, Z, y, z, A int32
	var B, C, l, g, aa, ab, D, E, ac, ad, F, n, o, G, h, H int32
	var p, i, j, ae, af, ag, q, I, J, K, L, N, d, ah, O, ai int32
	var r, s, P, Q, R, S, T, U int32
	var e, aj int64
	c = m.G0
	f = c + -64
	m.G0 = f
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(V)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	v = (l4 | W) & 1
	k = *(*int32)(unsafe.Add(a, uint32(t)+8))
	w = base.I32_div_s(l5, k)
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, u, l1, l2, l3, v, w)
	a = m.M
	b = m.StepsLeft
	if 2 <= k {
		goto c
	}
d:
	m.G0 = f - -64
	m.StepsLeft = b
	return
c:
	x = l3 * 12
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = c + -20
	z = c + -32
	A = c + -44
	B = c + -56
	C = Z
	l = 1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = e
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(B)+8)) = uint16(g)
	*(*int64)(unsafe.Add(a, uint32(A))) = e
	*(*uint16)(unsafe.Add(a, uint32(A)+8)) = uint16(g)
	*(*int64)(unsafe.Add(a, uint32(z))) = e
	*(*uint16)(unsafe.Add(a, uint32(z)+8)) = uint16(g)
	*(*int64)(unsafe.Add(a, uint32(y))) = e
	*(*uint16)(unsafe.Add(a, uint32(y)+8)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = e
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	D = *(*int32)(unsafe.Add(a, uint32(ab+l<<3)))
	E = c + -60
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, D, E, l2, l3, v, w)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l3 < F {
		goto f
	}
	T = F
g:
	U = l + 1
	if U != k {
		C = T
		l = U
		goto e
	}
	goto d
f:
	n = l1
	o = E
	G = l3
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = o + x
	H = 4
	p = h + H
	i = n + x
	j = i + H
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i+13))))
	if ae == 1 {
		goto i
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h+13))))
	if ag != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	J = 8
	K = h + J
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = i + J
	d = *(*int32)(unsafe.Add(a, uint32(N)))
	if base.B2i32(q != I)|base.B2i32(L != d) != 0 {
		O = L
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h+12))))
	if ah == 0 {
		O = d
		goto b
	}
	r = d
	s = q
j:
	P = r & s
	*(*int32)(unsafe.Add(a, uint32(K))) = P
	*(*int32)(unsafe.Add(a, uint32(N))) = d & P
	*(*int32)(unsafe.Add(a, uint32(j))) = s & (r ^ d ^ -1)
a:
	Q = 12
	R = G + 1
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R < S {
		n = n + Q
		o = o + Q
		G = R
		goto h
	}
	T = S
	goto g
i:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(p)+8)))
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(af)
	aj = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aj
	goto a
b:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(i+12))) = uint8(ai)
	r = O
	s = q & I
	goto j
}
func Fn4080(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bB, d, ab, ac, bC, bD, C, ad, D, c, bE, ae, af, E, ag, bF int32
	var i, s, h, ah, F, t, ai, u, v, bG, aj, ak, bH, bI, bJ, bK int32
	var al, bL, am, bM, an, ao, bN, ap, aq, bO, bP, ar, bQ, G, bR, as int32
	var bS, bT, bU, bV, bW, H, at, bX, au, bY, av, aw, I, ax, bZ, ay int32
	var az, J, K, aA, b0, b1, L, aB, b2, b3, w, aC, b4, aD, N, l int32
	var aE, f, O, n, o, p, e, q, g, P, aF, aG, aH, j, Q, R int32
	var aI, S, b5, aJ, aK, aL, T, aM, aN, k, b6, aO, aP, aQ, b7, aR int32
	var aS, b8, aT, aU, b9, aV, aW, aX, ca, aY, aZ, U, V, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, r, a8, a9, ba, bb, W, bc, bd, be, x, y int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, z, A, bq, br, bs int32
	var bt, X, bu, Y, bv, bw, cb, B, bx, cc int32
	var Z, by, aa, bz, cd, ce, cf, cg, ch, bA, ci, cj, ck, cl, cm, cn int64
	_, _ = bR, cc
	bB = m.G0
	d = bB - 160
	m.G0 = d
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ab != 1 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bC != 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if 1114110 < uint32(bD) {
		goto i
	}
f:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Z
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25808064
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 60
	if C < ab {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
k:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if bV&1 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn8711(m, d+8)
	a = m.M
	b = m.StepsLeft
g:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if 2 <= bW {
		goto l
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w < 2 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = b4
	N = aC + 8
	l = 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int64)(unsafe.Add(a, uint32(N)))
	if uint32(aD+1) < uint32(base.I32_wrap_i64(by)) {
		goto o
	}
	if l == w {
		goto e
	}
	f = l
	O = l
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int64)(unsafe.Add(a, uint32(n+O<<3)))
	o = base.I32_wrap_i64(int64(uint64(aa) >> 32))
	p = base.I32_wrap_i64(aa)
	e = f
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = e << 3
	g = e
	P = n - 8 + q
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 0
	if g <= aF {
		j = aF
		goto s
	}
	bz = *(*int64)(unsafe.Add(a, uint32(P)))
	if uint32(o+1) < uint32(base.I32_wrap_i64(bz)) {
		goto t
	}
	aG = 1
	aH = g - aG
	if uint32(p) <= uint32(base.I32_wrap_i64(int64(uint64(bz)>>32))+aG) {
		g = aH
		P = P - 8
		goto r
	}
	j = aH + 1
s:
	if e == j {
		goto u
	}
	aZ = j << 3
	U = n + aZ
	V = j + 1
	if e == V {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q+n-4)))
	if uint32(o) < uint32(a4) {
		goto w
	}
	a5 = o
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(p) < uint32(a6) {
		goto y
	}
	a7 = a6
z:
	if f <= e {
		goto b
	}
	r = f - e
	if e <= j {
		goto A
	}
	bm = 0
	if e+1 != f {
		goto B
	}
	bu = bm
C:
	Y = 3
	bv = bu << (uint(Y) % 32)
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	cn = *(*int64)(unsafe.Add(a, uint32(bw+e<<(uint(Y)%32)+bv)))
	*(*int64)(unsafe.Add(a, uint32(bv+(bw+V<<(uint(Y)%32))))) = cn
b:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(cb+aZ))) = base.I64_extend_i32_u(a7) | base.I64_extend_i32_u(a5)<<32
	B = f - e + j + 1
h:
	bx = O + 1
	if bx < w {
		f = B
		O = bx
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
e:
	m.StepsLeft = b - 1
	cc = Fn8674(m, d+8)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = d + 160
	m.StepsLeft = b
	return
j:
	ad = C
	D = 4
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = d + 8
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = bE + D
	af = *(*int32)(unsafe.Add(a, uint32(ae-4)))
	E = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = 0
	bF = m.G0
	i = bF - 16
	m.G0 = i
	if ag < af {
		goto E
	}
	s = ag
F:
	if 1114111 <= s {
		goto G
	}
	h = s
H:
	ah = 0
	if ah < E {
		goto I
	}
	F = ah
J:
	if 1114111 <= F {
		goto K
	}
	t = F
L:
	if uint32(s) < uint32(t) {
		goto M
	}
	if h != t {
		goto c
	}
	m.StepsLeft = b - 1
	bR = Fn8669(m, c, h)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = i + 16
	as = ad + 1
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if as < bS {
		ad = as
		D = D + 8
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if bT|bU != 0 {
		goto g
	}
	goto k
E:
	s = af
	goto F
G:
	h = 1114111
	goto H
I:
	F = E
	goto J
K:
	t = 1114111
	goto L
M:
	ai = 1
	u = t + ai
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v&ai == 0 {
		goto d
	}
	if v != 1 {
		goto N
	}
	ak = -2
O:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bH|bI != 0 {
		goto d
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bJ&1 != 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = bK + v<<2
	if h == ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(al-4))) = h
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E <= 1114110 {
		goto Q
	}
	m.StepsLeft = b - 1
	bP = Fn8667(m, c, am+1)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(bQ+ar<<2))) = 1114112
a:
	G = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if G == 0 {
		goto c
	}
	if G != 25542640 {
		goto R
	}
S:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	m.StepsLeft = b - 1
	Fn8668(m, c, i+4, 2)
	a = m.M
	b = m.StepsLeft
	goto c
N:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(bG+v<<2-8)))
	if h < aj {
		goto d
	}
	ak = aj
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(al-8))) = u
	if u != 1114112 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bL - 1
	goto a
Q:
	m.StepsLeft = b - 1
	bM = Fn8667(m, c, am+2)
	a = m.M
	b = m.StepsLeft
	if bM == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an + ao
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = 2
	*(*int32)(unsafe.Add(a, uint32(bN+an<<(uint(ap)%32)))) = u
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq + ao
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(bO+aq<<(uint(ap)%32)))) = 1114112
	goto a
R:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto S
l:
	H = 4
	at = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = bX + H
	bY = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bY - 1
	aw = *(*int32)(unsafe.Add(a, uint32(au-4)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I < ax {
		goto U
	}
	ay = 1
	az = ax<<(uint(ay)%32) | ay
	m.StepsLeft = b - 1
	J = Fn11164(m, l1, az, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < K {
		goto V
	}
	L = K
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L + 1
	*(*int64)(unsafe.Add(a, uint32(J+L<<3))) = base.I64_extend_i32_u(aw) | base.I64_extend_i32_u(av)<<32
X:
	aB = at + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b3 = base.I32_div_s(b2, int32(2))
	if aB < b3 {
		H = H + 8
		at = aB
		goto T
	}
	goto m
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bZ+I<<3))) = base.I64_extend_i32_u(aw) | base.I64_extend_i32_u(av)<<32
	goto X
V:
	aA = K << 3
	if aA != 0 {
		goto Y
	}
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = b1
	goto W
Y:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, J, b0, aA)
	goto Z
o:
	aE = l + 1
	if w != aE {
		aD = base.I32_wrap_i64(int64(uint64(by) >> 32))
		N = N + 8
		l = aE
		goto n
	}
	goto e
t:
	e = g - 1
	goto q
u:
	if e < f {
		goto aa
	}
	aY = n
ab:
	*(*int64)(unsafe.Add(a, uint32(aY+e<<3))) = aa
	B = f + 1
	goto h
aa:
	Q = f - e
	R = Q & 3
	if R != 0 {
		goto ac
	}
	T = Q
ad:
	if uint32(e-f) <= 4294967292 {
		goto ae
	}
af:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = ca
	goto ab
ac:
	aI = R
	S = f << 3
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = b5 + S
	aK = 8
	cd = *(*int64)(unsafe.Add(a, uint32(aJ-aK)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = cd
	aL = aI - 1
	if aL != 0 {
		aI = aL
		S = S - aK
		goto ag
	}
	T = Q - R
	goto ad
ae:
	aM = 3
	aN = T + 4
	k = T<<(uint(aM)%32) + e<<(uint(aM)%32) - 32
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = b6 + k
	aP = 32
	aQ = 24
	ce = *(*int64)(unsafe.Add(a, uint32(aO+aQ)))
	*(*int64)(unsafe.Add(a, uint32(aO+aP))) = ce
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = b7 + k
	aS = 16
	cf = *(*int64)(unsafe.Add(a, uint32(aR+aS)))
	*(*int64)(unsafe.Add(a, uint32(aR+aQ))) = cf
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = b8 + k
	aU = 8
	cg = *(*int64)(unsafe.Add(a, uint32(aT+aU)))
	*(*int64)(unsafe.Add(a, uint32(aT+aS))) = cg
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = b9 + k
	ch = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(aV+aU))) = ch
	aW = 4
	aX = aN - aW
	if aW < aX {
		aN = aX
		k = k - aP
		goto ah
	}
	goto af
v:
	bA = *(*int64)(unsafe.Add(a, uint32(U)))
	a0 = base.I32_wrap_i64(int64(uint64(bA) >> 32))
	if uint32(a0) < uint32(o) {
		goto ai
	}
	a1 = a0
aj:
	a2 = base.I32_wrap_i64(bA)
	if uint32(p) < uint32(a2) {
		goto ak
	}
	a3 = a2
al:
	*(*int64)(unsafe.Add(a, uint32(U))) = base.I64_extend_i32_u(a1)<<32 | base.I64_extend_i32_u(a3)
	B = f
	goto h
ai:
	a1 = o
	goto aj
ak:
	a3 = p
	goto al
w:
	a5 = a4
	goto x
y:
	a7 = p
	goto z
A:
	if r&1 != 0 {
		goto am
	}
	W = r
an:
	if f == e+1 {
		goto b
	}
	bc = W << 3
	bd = 0
	if bd < g {
		goto ao
	}
	be = bd
ap:
	x = bc + be<<3
	y = bc + q - 8
	bf = W + 2
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = *(*int64)(unsafe.Add(a, uint32(y+bg)))
	*(*int64)(unsafe.Add(a, uint32(bg+x))) = cj
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = 8
	ck = *(*int64)(unsafe.Add(a, uint32(y+bh-bi)))
	*(*int64)(unsafe.Add(a, uint32(bh+x-bi))) = ck
	bj = 16
	bk = 2
	bl = bf - bk
	if bk < bl {
		x = x - bj
		y = y - bj
		bf = bl
		goto aq
	}
	goto b
am:
	a8 = r - 1
	a9 = 3
	ba = a8 << (uint(a9) % 32)
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	ci = *(*int64)(unsafe.Add(a, uint32(bb+q+ba)))
	*(*int64)(unsafe.Add(a, uint32(ba+(bb+V<<(uint(a9)%32))))) = ci
	W = a8
	goto an
ao:
	be = g
	goto ap
B:
	bn = 0
	if bn < g {
		goto ar
	}
	bo = bn
as:
	bp = bm
	z = bo<<3 + 16
	A = q
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = 8
	cl = *(*int64)(unsafe.Add(a, uint32(bq+A)))
	*(*int64)(unsafe.Add(a, uint32(bq+z-br))) = cl
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	cm = *(*int64)(unsafe.Add(a, uint32(bs+A+br)))
	*(*int64)(unsafe.Add(a, uint32(bs+z))) = cm
	bt = 16
	X = bp + 2
	if r&-2 != X {
		bp = X
		z = z + bt
		A = A + bt
		goto at
	}
	if r&1 == 0 {
		goto b
	}
	bu = X
	goto C
ar:
	bo = g
	goto as
}
func Fn4277(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bp, dc, i, h, bq, br, bs, H, dd, de, I, am, an, ao, df, dg int32
	var ap, o, dh, aq, ar, di, bt, dj, dk, dl, dm, d, J, bu, dn, bv int32
	var as, r, bw, g, at, s, t, u, e, v, k, au, bx, by, bz, p int32
	var av, aw, bA, ax, do, bB, bC, bD, ay, bE, bF, q, dp, bG, bH, bI int32
	var dq, bJ, bK, dr, bL, bM, ds, bN, bO, bP, dt, bQ, bR, az, aA, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, w, b0, b1, b2, b3, aB, b4, b5, b6 int32
	var K, L, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, N, O, ci int32
	var cj, ck, cl, aC, cm, aD, cn, co, du, P, cp, dv, cq, dw, Q, dx int32
	var dy, R, aE, aF, aG, dz, dA, aH, c, dB, aI, aJ, dC, cr, cs, S int32
	var aK, ct, dD, dE, cu, T, x, aL, aM, cv, dF, cw, aN, cx, dG, cy int32
	var cz, aO, aP, cA, dH, dI, aQ, cB, cC, cD, U, aR, cE, dJ, cF, cG int32
	var aS, aT, cH, dK, dL, aU, aV, cI, V, aW, aX, dM, cJ, cK, cL, dN int32
	var f, dO, cM, cN, W, X, dP, dQ, Y, aY, aZ, a0, dR, dS, y, dT int32
	var cO, dU, a1, cP, cQ, z, a2, Z, aa, dV, dW, ab, a3, a4, a5, dX int32
	var dY, A, cR, cS, B, dZ, cT, a6, cU, d0, ac, d1, d2, l, a7, d3 int32
	var d4, a8, d5, d6, d7, ad, d8, d9, ae, a9, ba, bb, ea, eb, bc, C int32
	var cV, ec, ed, ee, cW, bd, cX, ef, cY, eg, j, cZ, af, ag, eh, ei int32
	var ah, be, bf, bg, ej, ek, D, el, c0, em, bh, c1, c2, E, bi, ai int32
	var aj, en, eo, ak, bj, bk, bl, ep, eq, F, c3, c4, G, er, c5, bm int32
	var c6, es, al, et, eu, n, bn, ev, ew, c7 int32
	var c8, bo, c9, ex, ey, ez, eA, eB, da, eC, eD, eE, eF, eG, eH, db int64
	bp = 0
	dc = m.G0
	i = dc - 16
	m.G0 = i
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bp)
	h = l0 + 104
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	if bq&144 == bp {
		goto e
	}
	if bq&1 != 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bs == 0 {
		goto A
	}
	d = bs
B:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J < 2 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	dn = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	bv = dn
	as = bu + 8
	r = 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(as)))
	if uint32(bv+1) < uint32(base.I32_wrap_i64(c8)) {
		goto D
	}
	if r == J {
		goto d
	}
	g = r
	at = r
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int64)(unsafe.Add(a, uint32(s+at<<3)))
	t = base.I32_wrap_i64(int64(uint64(bo) >> 32))
	u = base.I32_wrap_i64(bo)
	e = g
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = e << 3
	k = e
	au = s - 8 + v
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = 0
	if k <= bx {
		p = bx
		goto H
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(au)))
	if uint32(t+1) < uint32(base.I32_wrap_i64(c9)) {
		goto I
	}
	by = 1
	bz = k - by
	if uint32(u) <= uint32(base.I32_wrap_i64(int64(uint64(c9)>>32))+by) {
		k = bz
		au = au - 8
		goto G
	}
	p = bz + 1
H:
	if e == p {
		goto J
	}
	bR = p << 3
	az = s + bR
	aA = p + 1
	if e == aA {
		goto K
	}
	bW = *(*int32)(unsafe.Add(a, uint32(v+s-4)))
	if uint32(t) < uint32(bW) {
		goto L
	}
	bX = t
M:
	bY = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(u) < uint32(bY) {
		goto N
	}
	bZ = bY
O:
	if g <= e {
		goto a
	}
	w = g - e
	if e <= p {
		goto P
	}
	ce = 0
	if e+1 != g {
		goto Q
	}
	cm = ce
R:
	aD = 3
	cn = cm << (uint(aD) % 32)
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	eH = *(*int64)(unsafe.Add(a, uint32(co+e<<(uint(aD)%32)+cn)))
	*(*int64)(unsafe.Add(a, uint32(cn+(co+aA<<(uint(aD)%32))))) = eH
a:
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(du+bR))) = base.I64_extend_i32_u(bZ) | base.I64_extend_i32_u(bX)<<32
	P = g - e + p + 1
g:
	cp = at + 1
	if cp < J {
		g = P
		at = cp
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
d:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if dv&1 == 0 {
		goto S
	}
	cq = *(*int32)(unsafe.Add(a, uint32(h)))
	dw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dw
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cq
	Q = *(*int32)(unsafe.Add(a, uint32(cq)))
	dx = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if uint32(dx) <= 11 {
		goto T
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aF = (0-aE)&7 + aE
	aG = aF + 12
	dz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if base.B2i32(uint32(dz) < uint32(aG))|base.B2i32(uint32(aG) < uint32(aE)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aG
	if aF != 0 {
		c = aF
		goto U
	}
h:
	m.StepsLeft = b - 1
	dA = Fn2611(m, Q, 12)
	a = m.M
	b = m.StepsLeft
	aH = dA
V:
	if aH == 0 {
		goto W
	}
	c = aH
U:
	dB = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ < aI {
		goto X
	}
	cr = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	S = 0
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK <= S {
		T = S
		x = S
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	dD = *(*int32)(unsafe.Add(a, uint32(ct)))
	if dD != 0 {
		T = S
		x = 0
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	cu = 1
	T = dE + cu
	x = cu
i:
	if x < aK {
		goto Z
	}
	U = T
aa:
	if uint32(U) <= 1114110 {
		goto ab
	}
j:
	aV = c
ac:
	cI = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	V = cI<<3 - 4
	aW = cI + 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = aW - 1
	if aX <= 0 {
		goto e
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aV)))
	cJ = dM + V
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 65535 < uint32(cK) {
		goto f
	}
	cL = V - 8
	if uint32(cK) < 55296 {
		V = cL
		aW = aX
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(cJ-4)))
	if 57343 < uint32(dN) {
		V = cL
		aW = aX
		goto k
	}
f:
	m.StepsLeft = b - 1
	Fn4274(m, h)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	dO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dO == cM {
		goto ad
	}
	cT = cM
ae:
	a6 = cT + 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a6
	if a6 != 0 {
		goto af
	}
	cU = 0
	d0 = m.G0
	ac = d0 - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(ac))) = cU
	m.StepsLeft = b - 1
	d1 = Fn10873(m, 8584077, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = d1
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn624(m, 8518415, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c7-4))) = l1
	m.G0 = i + 16
	m.StepsLeft = b
	return
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if a8 != 0 {
		goto ah
	}
ai:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cY == eg {
		goto aj
	}
	c5 = cY
ak:
	bm = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bm
	if bm != 0 {
		goto al
	}
	c6 = 0
	es = m.G0
	al = es - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(al))) = c6
	m.StepsLeft = b - 1
	et = Fn10873(m, 8584077, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = et
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 2
	H = *(*int32)(unsafe.Add(a, uint32(br)))
	dd = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if uint32(dd) <= 11 {
		goto am
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I == 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	an = (0-am)&7 + am
	ao = an + 12
	df = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if base.B2i32(uint32(df) < uint32(ao))|base.B2i32(uint32(ao) < uint32(am)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ao
	if an != 0 {
		o = an
		goto an
	}
m:
	m.StepsLeft = b - 1
	dg = Fn2611(m, H, 12)
	a = m.M
	b = m.StepsLeft
	ap = dg
ao:
	if ap == 0 {
		goto ap
	}
	o = ap
an:
	dh = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar < aq {
		goto aq
	}
	bt = 0
ar:
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if dj == 0 {
		goto ag
	}
	dk = int32(*(*int8)(unsafe.Add(a, uint32(l1)+8)))
	dl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	Fn4079(m, dk, o, 0, dl)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = dm
	goto B
ap:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	de = Fn2612(m, H, 12)
	a = m.M
	b = m.StepsLeft
	ap = de
	goto ao
aq:
	m.StepsLeft = b - 1
	di = Fn4037(m, dh, aq)
	a = m.M
	b = m.StepsLeft
	bt = di
	goto ar
D:
	bw = r + 1
	if J != bw {
		bv = base.I32_wrap_i64(int64(uint64(c8) >> 32))
		as = as + 8
		r = bw
		goto C
	}
	goto d
I:
	e = k - 1
	goto F
J:
	if e < g {
		goto as
	}
	bQ = s
at:
	*(*int64)(unsafe.Add(a, uint32(bQ+e<<3))) = bo
	P = g + 1
	goto g
as:
	av = g - e
	aw = av & 3
	if aw != 0 {
		goto au
	}
	ay = av
av:
	if uint32(e-g) <= 4294967292 {
		goto aw
	}
ax:
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	bQ = dt
	goto at
au:
	bA = aw
	ax = g << 3
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	bB = do + ax
	bC = 8
	ex = *(*int64)(unsafe.Add(a, uint32(bB-bC)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = ex
	bD = bA - 1
	if bD != 0 {
		bA = bD
		ax = ax - bC
		goto ay
	}
	ay = av - aw
	goto av
aw:
	bE = 3
	bF = ay + 4
	q = ay<<(uint(bE)%32) + e<<(uint(bE)%32) - 32
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	bG = dp + q
	bH = 32
	bI = 24
	ey = *(*int64)(unsafe.Add(a, uint32(bG+bI)))
	*(*int64)(unsafe.Add(a, uint32(bG+bH))) = ey
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	bJ = dq + q
	bK = 16
	ez = *(*int64)(unsafe.Add(a, uint32(bJ+bK)))
	*(*int64)(unsafe.Add(a, uint32(bJ+bI))) = ez
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	bL = dr + q
	bM = 8
	eA = *(*int64)(unsafe.Add(a, uint32(bL+bM)))
	*(*int64)(unsafe.Add(a, uint32(bL+bK))) = eA
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = ds + q
	eB = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(bN+bM))) = eB
	bO = 4
	bP = bF - bO
	if bO < bP {
		bF = bP
		q = q - bH
		goto az
	}
	goto ax
K:
	da = *(*int64)(unsafe.Add(a, uint32(az)))
	bS = base.I32_wrap_i64(int64(uint64(da) >> 32))
	if uint32(bS) < uint32(t) {
		goto aA
	}
	bT = bS
aB:
	bU = base.I32_wrap_i64(da)
	if uint32(u) < uint32(bU) {
		goto aC
	}
	bV = bU
aD:
	*(*int64)(unsafe.Add(a, uint32(az))) = base.I64_extend_i32_u(bT)<<32 | base.I64_extend_i32_u(bV)
	P = g
	goto g
aA:
	bT = t
	goto aB
aC:
	bV = u
	goto aD
L:
	bX = bW
	goto M
N:
	bZ = u
	goto O
P:
	if w&1 != 0 {
		goto aE
	}
	aB = w
aF:
	if g == e+1 {
		goto a
	}
	b4 = aB << 3
	b5 = 0
	if b5 < k {
		goto aG
	}
	b6 = b5
aH:
	K = b4 + b6<<3
	L = b4 + v - 8
	b7 = aB + 2
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	eD = *(*int64)(unsafe.Add(a, uint32(L+b8)))
	*(*int64)(unsafe.Add(a, uint32(b8+K))) = eD
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = 8
	eE = *(*int64)(unsafe.Add(a, uint32(L+b9-ca)))
	*(*int64)(unsafe.Add(a, uint32(b9+K-ca))) = eE
	cb = 16
	cc = 2
	cd = b7 - cc
	if cc < cd {
		K = K - cb
		L = L - cb
		b7 = cd
		goto aI
	}
	goto a
aE:
	b0 = w - 1
	b1 = 3
	b2 = b0 << (uint(b1) % 32)
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	eC = *(*int64)(unsafe.Add(a, uint32(b3+v+b2)))
	*(*int64)(unsafe.Add(a, uint32(b2+(b3+aA<<(uint(b1)%32))))) = eC
	aB = b0
	goto aF
aG:
	b6 = k
	goto aH
Q:
	cf = 0
	if cf < k {
		goto aJ
	}
	cg = cf
aK:
	ch = ce
	N = cg<<3 + 16
	O = v
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	cj = 8
	eF = *(*int64)(unsafe.Add(a, uint32(ci+O)))
	*(*int64)(unsafe.Add(a, uint32(ci+N-cj))) = eF
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	eG = *(*int64)(unsafe.Add(a, uint32(ck+O+cj)))
	*(*int64)(unsafe.Add(a, uint32(ck+N))) = eG
	cl = 16
	aC = ch + 2
	if w&-2 != aC {
		ch = aC
		N = N + cl
		O = O + cl
		goto aL
	}
	if w&1 == 0 {
		goto a
	}
	cm = aC
	goto R
aJ:
	cg = k
	goto aK
S:
	aV = d
	goto ac
W:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	dy = Fn2612(m, Q, 12)
	a = m.M
	b = m.StepsLeft
	aH = dy
	goto V
X:
	m.StepsLeft = b - 1
	dC = Fn4037(m, dB, aI)
	a = m.M
	b = m.StepsLeft
	cr = dC
	goto Y
Z:
	aL = T
	aM = x << 3
	cv = aK - x
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	db = *(*int64)(unsafe.Add(a, uint32(dF+aM)))
	cw = base.I32_wrap_i64(db) - 1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aN < cx {
		goto aN
	}
	cy = 1
	cz = cx<<(uint(cy)%32) | cy
	m.StepsLeft = b - 1
	aO = Fn4037(m, cs, cz)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < aP {
		goto aO
	}
	aQ = aP
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ + 1
	*(*int64)(unsafe.Add(a, uint32(aO+aQ<<3))) = base.I64_extend_i32_u(aL) | base.I64_extend_i32_u(cw)<<32
aQ:
	cB = 1
	cC = base.I32_wrap_i64(int64(uint64(db)>>32)) + cB
	cD = cv - cB
	if cD != 0 {
		aL = cC
		aM = aM + 8
		cv = cD
		goto aM
	}
	U = cC
	goto aa
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN + 1
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(dG+aN<<3))) = base.I64_extend_i32_u(aL) | base.I64_extend_i32_u(cw)<<32
	goto aQ
aO:
	cA = aP << 3
	if cA != 0 {
		goto aR
	}
aS:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = dI
	goto aP
aR:
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, aO, dH, cA)
	goto aS
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aR < cE {
		goto aT
	}
	cF = 1
	cG = cE<<(uint(cF)%32) | cF
	m.StepsLeft = b - 1
	aS = Fn4037(m, cs, cG)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < aT {
		goto aU
	}
	aU = aT
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU + 1
	*(*int64)(unsafe.Add(a, uint32(aS+aU<<3))) = base.I64_extend_i32_u(U) | 4785070309113856
	goto j
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aR + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(dJ+aR<<3))) = base.I64_extend_i32_u(U) | 4785070309113856
	goto j
aU:
	cH = aT << 3
	if cH != 0 {
		goto aW
	}
aX:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aU = dL
	goto aV
aW:
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, aS, dK, cH)
	goto aX
af:
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c7 = d4 + a6<<2
	goto l
aY:
	d2 = m.G0
	l = d2 - 1056
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 8487058
	a7 = l + 32
	m.StepsLeft = b - 1
	Fn3720(m, a7, 8452071, l+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	d3 = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	Fn973(m, d3, 8631474, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = a7
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cN != f+16 {
		goto aZ
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	dP = *(*int32)(unsafe.Add(a, uint32(X)+32))
	if uint32(dP) <= 63 {
		goto a0
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aZ = (0-aY)&7 + aY
	a0 = aZ - -64
	dR = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if base.B2i32(uint32(dR) < uint32(a0))|base.B2i32(uint32(a0) < uint32(aY)) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = a0
	if aZ != 0 {
		y = aZ
		goto o
	}
n:
	m.StepsLeft = b - 1
	dS = Fn2611(m, X, 64)
	a = m.M
	b = m.StepsLeft
	y = dS
o:
	if y == 0 {
		goto a1
	}
	dT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cO = dT << 2
	if cO != 0 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	B = 1
b:
	if B == 0 {
		goto aY
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cT = dZ
	goto ae
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = z << 2
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	dV = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if uint32(dV) < uint32(Z) {
		goto a4
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ab == 0 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	a4 = (0-a3)&7 + a3
	a5 = a4 + Z
	dX = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if base.B2i32(uint32(dX) < uint32(a5))|base.B2i32(uint32(a5) < uint32(a3)) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = a5
	if a4 != 0 {
		A = a4
		goto r
	}
q:
	m.StepsLeft = b - 1
	dY = Fn2611(m, aa, Z)
	a = m.M
	b = m.StepsLeft
	A = dY
r:
	if A == 0 {
		goto a5
	}
	if a2 == 0 {
		goto s
	}
	if uint32(z) < uint32(a2) {
		goto a6
	}
	cR = a2
a7:
	cS = cR << 2
	if cS == 0 {
		goto s
	}
	base.MemoryCopy(m, A, cN, cS)
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	B = 1
	goto b
a8:
	a1 = 1
	cP = 3
	cQ = W << (uint(cP) % 32)
	z = W<<(uint(a1)%32) | base.B2i32(uint32(cP) < uint32(a1<<(uint(0-base.I32_clz(cQ-a1))%32)-cQ))
	goto p
aZ:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if W == 0 {
		z = 1
		goto p
	}
	if uint32(W) <= 268435455 {
		goto a8
	}
	B = 0
	goto b
a0:
	m.StepsLeft = b - 1
	dQ = Fn2612(m, X, 64)
	a = m.M
	b = m.StepsLeft
	y = dQ
	goto o
a1:
	B = 0
	goto b
a2:
	dU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	base.MemoryCopy(m, y, dU, cO)
	goto a3
a4:
	m.StepsLeft = b - 1
	dW = Fn2612(m, aa, Z)
	a = m.M
	b = m.StepsLeft
	A = dW
	goto r
a5:
	B = 0
	goto b
a6:
	cR = z
	goto a7
a9:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	d5 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	d7 = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	if uint32(d8) <= 11 {
		goto ba
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ae == 0 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ba = (0-a9)&7 + a9
	bb = ba + 12
	ea = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if base.B2i32(uint32(ea) < uint32(bb))|base.B2i32(uint32(bb) < uint32(a9)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bb
	if ba != 0 {
		C = ba
		goto bb
	}
t:
	m.StepsLeft = b - 1
	eb = Fn2611(m, ad, 12)
	a = m.M
	b = m.StepsLeft
	bc = eb
bc:
	if bc == 0 {
		goto a9
	}
	C = bc
bb:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(C))) = 25409348
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ec = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if cV == ec {
		goto bd
	}
	cW = cV
be:
	bd = cW + 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = bd
	if bd != 0 {
		goto bf
	}
	cX = 0
	m.StepsLeft = b - 1
	Fn10874(m, cX, cX)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	m.StepsLeft = b - 1
	d9 = Fn2612(m, ad, 12)
	a = m.M
	b = m.StepsLeft
	bc = d9
	goto bc
bf:
	ef = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(ef+bd<<2-4))) = C
	goto ai
bg:
	m.StepsLeft = b - 1
	Fn6691(m, 8487058)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	m.StepsLeft = b - 1
	ed = Fn4275(m, l0+120)
	a = m.M
	b = m.StepsLeft
	if ed == 0 {
		goto bg
	}
	ee = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cW = ee
	goto be
al:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	c7 = ew + bm<<2
	goto l
bh:
	eu = m.G0
	n = eu - 1056
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 8487058
	bn = n + 32
	m.StepsLeft = b - 1
	Fn3720(m, bn, 8452071, n+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	ev = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	Fn973(m, ev, 8631474, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = bn
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	j = l0 + 120
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cZ != l0+136 {
		goto bi
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	eh = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	if uint32(eh) <= 63 {
		goto bj
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah == 0 {
		goto u
	}
	be = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bf = (0-be)&7 + be
	bg = bf - -64
	ej = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if base.B2i32(uint32(ej) < uint32(bg))|base.B2i32(uint32(bg) < uint32(be)) != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bg
	if bf != 0 {
		D = bf
		goto v
	}
u:
	m.StepsLeft = b - 1
	ek = Fn2611(m, ag, 64)
	a = m.M
	b = m.StepsLeft
	D = ek
v:
	if D == 0 {
		goto bk
	}
	el = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c0 = el << 2
	if c0 != 0 {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	G = 1
c:
	if G == 0 {
		goto bh
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	c5 = er
	goto ak
w:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ai = E << 2
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	en = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	if uint32(en) < uint32(ai) {
		goto bn
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ak == 0 {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bk = (0-bj)&7 + bj
	bl = bk + ai
	ep = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if base.B2i32(uint32(ep) < uint32(bl))|base.B2i32(uint32(bl) < uint32(bj)) != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bl
	if bk != 0 {
		F = bk
		goto y
	}
x:
	m.StepsLeft = b - 1
	eq = Fn2611(m, aj, ai)
	a = m.M
	b = m.StepsLeft
	F = eq
y:
	if F == 0 {
		goto bo
	}
	if bi == 0 {
		goto z
	}
	if uint32(E) < uint32(bi) {
		goto bp
	}
	c3 = bi
bq:
	c4 = c3 << 2
	if c4 == 0 {
		goto z
	}
	base.MemoryCopy(m, F, cZ, c4)
z:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = F
	G = 1
	goto c
br:
	bh = 1
	c1 = 3
	c2 = af << (uint(c1) % 32)
	E = af<<(uint(bh)%32) | base.B2i32(uint32(c1) < uint32(bh<<(uint(0-base.I32_clz(c2-bh))%32)-c2))
	goto w
bi:
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if af == 0 {
		E = 1
		goto w
	}
	if uint32(af) <= 268435455 {
		goto br
	}
	G = 0
	goto c
bj:
	m.StepsLeft = b - 1
	ei = Fn2612(m, ag, 64)
	a = m.M
	b = m.StepsLeft
	D = ei
	goto v
bk:
	G = 0
	goto c
bl:
	em = *(*int32)(unsafe.Add(a, uint32(j)+4))
	base.MemoryCopy(m, D, em, c0)
	goto bm
bn:
	m.StepsLeft = b - 1
	eo = Fn2612(m, aj, ai)
	a = m.M
	b = m.StepsLeft
	F = eo
	goto y
bo:
	G = 0
	goto c
bp:
	c3 = E
	goto bq
}
func Fn4696(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, B, h, d, f, i, o, C, D, E, F, G, p, k, q int32
	var r, s, t, e, H, u, l, I, g, j, J, n, K, L, N, O int32
	var P, Q, R, S, T, v, U, w, x int32
	var V, W, y, z int64
	A = m.G0
	c = A - 16
	m.G0 = c
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if B != 1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if d == 0 {
		goto b
	}
	if d&1 != 0 {
		goto d
	}
	f = h
	i = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	V = int64(*(*uint32)(unsafe.Add(a, uint32(i+8))))
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(C)
	if o == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8508852)
	a = m.M
	b = m.StepsLeft
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(p)
	if G == p {
		k = f
		goto g
	}
	W = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	y = W
h:
	*(*int64)(unsafe.Add(a, uint32(f))) = y
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = V | -541165879296
	k = f + 16
g:
	q = i + 16
	if uint32(q) < uint32(h+d<<3) {
		f = k
		i = q
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = r - 16
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = (k - r) >> 3
	if uint32(e) < uint32(t) {
		goto i
	}
	w = s
j:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = e
	if e == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	x = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(d) >> (uint(x) % 32))
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(d-e) >> (uint(x) % 32))
	m.StepsLeft = b - 1
	Fn4977(m, 25, 8467732, c)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8588059
	base.Wasm_trap_unreachable()
	for {
	}
f:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(D)
	y = 0
	goto h
i:
	H = m.G1
	u = t - e
	l = e << 3
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = *(*int64)(unsafe.Add(a, uint32(I+l)))
	if uint64(z) < 18446743571198377984 {
		goto a
	}
	g = base.I32_wrap_i64(z)
	j = g & -1048576
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)+32))
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if K == 0 {
		goto a
	}
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(L)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if N == 1 {
		goto l
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(n)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[22])))
	m.StepsLeft = b - 1
	Fn3508(m, R, g, T)
	a = m.M
	b = m.StepsLeft
a:
	v = u - 1
	if v != 0 {
		u = v
		l = l + 8
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = U - 16
	goto j
l:
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+68))
	Q = *(*int32)(unsafe.Add(a, uint32(H+172)))
	if P != Q {
		goto a
	}
	goto c
	goto c
}
func Fn4712(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, C, D, E, F, G, H, I, J, t, K, u, o, L, c, N int32
	var e, j, O, P, Q, R, S, T, v, w, U, x, k, f, V, p int32
	var W, q, y, r, X, s, z, A, g int32
	var l, B, n int64
	var h, d, Y float64
	i = 0
	l = l1 & -4294967296
	if l != -515396075520 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	if base.I32_wrap_i64(l1) != 0 {
		goto h
	}
	t = 544
i:
	K = *(*int32)(unsafe.Add(a, uint32(J+t)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
c:
	g = 1
a:
	m.StepsLeft = b
	return g
j:
	if 18446743536838639615 < uint64(l1) {
		g = i
		goto a
	}
	h = base.F64_reinterpret_i64(l1)
	if l == -541165879296 {
		goto k
	}
	u = 0
	if base.B2i32(18446743528248705023 < uint64(l1))|base.B2i32(9218868437227405311 < uint64(l1&9223372036854775807))|(base.B2i32(base.F64_ge(h, float64(-9.223372036854776e+18)) == u)|base.B2i32(base.F64_le(h, float64(9.223372036854775e+18)) == u)) != 0 {
		goto d
	}
	B = base.I64_trunc_sat_f64_s(h)
	if 4294967294 < uint64(B) {
		goto d
	}
	if base.F64_eq(h, base.F64_convert_i64_s(B)) != 0 {
		g = i
		goto a
	}
d:
	if uint64(l1) < 18446743528248705024 {
		goto l
	}
	d = base.F64_convert_i32_s(base.I32_wrap_i64(l1))
m:
	o = 0
	L = m.G0
	c = L - 48
	m.G0 = c
	if base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == o)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(d)&9223372036854775807))|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == o)|base.F64_ne(d, base.F64_trunc(d))) == o {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	j = *(*int32)(unsafe.Add(a, uint32(e)+892))
	if j == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+888))
	if O != 10 {
		goto e
	}
	Y = *(*float64)(unsafe.Add(a, uint32(e)+880))
	if base.F64_ne(d, Y) != 0 {
		goto e
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if P&8 != 0 {
		f = j
		goto b
	}
	m.StepsLeft = b - 1
	Q = Fn6706(m, l0, j)
	a = m.M
	b = m.StepsLeft
	f = Q
b:
	m.G0 = c + 48
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	goto c
g:
	if l == -523986010112 {
		F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[36])))
		H = *(*int32)(unsafe.Add(a, uint32(G)+2112))
		*(*int32)(unsafe.Add(a, uint32(l2))) = H
		goto c
	}
	if l != -532575944704 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[36])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+1300))
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	goto c
h:
	t = 1876
	goto i
k:
	if base.B2i32(l1&2147483648 == 0) == 0 {
		goto d
	}
	g = i
	goto a
l:
	d = h
	goto m
n:
	m.StepsLeft = b - 1
	N = Fn1780(m, l0, base.I32_trunc_sat_f64_s(d))
	a = m.M
	b = m.StepsLeft
	f = N
	goto b
e:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	R = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if R&1 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	S = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, _consts[56])) = 6
	*(*int64)(unsafe.Add(a, _consts[57])) = 94489280506
	T = 101
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(T)
	*(*int32)(unsafe.Add(a, _consts[59])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[60])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[61])) = 9
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c
	v = c + 32
	m.StepsLeft = b - 1
	Fn10886(m, d, v)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(c)+40))
	U = *(*int32)(unsafe.Add(a, uint32(c)+32))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(w+U))) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	m.StepsLeft = b - 1
	k = Fn6707(m, l0, c, w, v)
	a = m.M
	b = m.StepsLeft
	if k == x {
		f = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+892)) = k
	*(*float64)(unsafe.Add(a, uint32(e)+880)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+888)) = 10
	f = k
	goto b
o:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if V < 2 {
		g = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	p = l0 + 1104
	W = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if p == W {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	r = l0 + 1128
	X = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if r == X {
		goto r
	}
s:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = A
	m.StepsLeft = b
	return A
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = q + 3936
	y = *(*int32)(unsafe.Add(a, uint32(q)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = y
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	*(*int32)(unsafe.Add(a, uint32(q)+3940)) = p
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = s + 3816
	z = *(*int32)(unsafe.Add(a, uint32(s)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = z
	*(*int32)(unsafe.Add(a, uint32(z))) = r
	*(*int32)(unsafe.Add(a, uint32(s)+3820)) = r
	goto s
}
func Fn4915(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, g, aa, p, ab, ac, q, r, ad, c, f, ae, k, s, af, l int32
	var ag, ah, ai, t, aj, ak, u, i, v, al, w, x, y, z, A, B int32
	var C, D, E, F, G, am, H, I, J, K, d, L, N, O, P, Q int32
	var R, S, T, U, V, W, n, X, j, Y, Z, an, o, ao, ap, aq int32
	var h int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = e + 160
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+196)))
	if aa == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(e)+168))
		if p == 0 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, p)
			a = m.M
			b = m.StepsLeft
		}
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(g)+29)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(g))) = h
	ab = *(*int32)(unsafe.Add(a, uint32(e)+104))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, e+104)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if q != 12 {
		m.StepsLeft = b - 1
		Fn1062(m, q)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e)+116)) = 0
		*(*int32)(unsafe.Add(a, uint32(e)+108)) = 12
	} else {
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+136))
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = 0
	if r != 0 {
		m.StepsLeft = b - 1
		Fn1062(m, r)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+124)) = uint8(ad)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c)+2336))
		if f != 0 {
			ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
			if ae != 0 {
				k = 32
				s = 0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					af = *(*int32)(unsafe.Add(a, uint32(f)+8))
					l = af + k
					ag = *(*int32)(unsafe.Add(a, uint32(l-24)))
					m.StepsLeft = b - 1
					Fn1062(m, ag)
					a = m.M
					b = m.StepsLeft
					ah = *(*int32)(unsafe.Add(a, uint32(l-16)))
					m.StepsLeft = b - 1
					Fn1062(m, ah)
					a = m.M
					b = m.StepsLeft
					ai = *(*int32)(unsafe.Add(a, uint32(l)))
					m.StepsLeft = b - 1
					Fn1062(m, ai)
					a = m.M
					b = m.StepsLeft
					t = s + 1
					aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
					if uint32(t) < uint32(aj) {
						k = k + 40
						s = t
						continue
					}
					break
					break
				}
			} else {
			}
			ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
			m.StepsLeft = b - 1
			Fn1062(m, ak)
			a = m.M
			b = m.StepsLeft
			u = *(*int32)(unsafe.Add(a, uint32(f)))
			if u != 0 {
				i = u
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					v = *(*int32)(unsafe.Add(a, uint32(i)))
					*(*int32)(unsafe.Add(a, uint32(i))) = 0
					m.StepsLeft = b - 1
					al = Fn3870(m, i)
					a = m.M
					b = m.StepsLeft
					m.StepsLeft = b - 1
					Fn1062(m, al)
					a = m.M
					b = m.StepsLeft
					if v != 0 {
						i = v
						continue
					}
					break
					break
				}
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, f)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		w = *(*int32)(unsafe.Add(a, uint32(c)+2248))
		*(*int32)(unsafe.Add(a, uint32(c)+2248)) = 0
		if w != 0 {
			m.StepsLeft = b - 1
			Fn1062(m, w)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		x = *(*int32)(unsafe.Add(a, uint32(c)+2236))
		if x != 12 {
			m.StepsLeft = b - 1
			Fn1062(m, x)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		y = *(*int32)(unsafe.Add(a, uint32(c)+2224))
		if y != 8 {
			m.StepsLeft = b - 1
			Fn1062(m, y)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		z = *(*int32)(unsafe.Add(a, uint32(c)+2212))
		if z != 4 {
			m.StepsLeft = b - 1
			Fn1062(m, z)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		A = *(*int32)(unsafe.Add(a, uint32(c)+2200))
		if A != 1 {
			m.StepsLeft = b - 1
			Fn1062(m, A)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		B = *(*int32)(unsafe.Add(a, uint32(c)+2188))
		if B != 8 {
			m.StepsLeft = b - 1
			Fn1062(m, B)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		C = *(*int32)(unsafe.Add(a, uint32(c)+2084))
		if C != c+2096 {
			m.StepsLeft = b - 1
			Fn1062(m, C)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		D = *(*int32)(unsafe.Add(a, uint32(c)+2024))
		if D != c+2036 {
			m.StepsLeft = b - 1
			Fn1062(m, D)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		E = *(*int32)(unsafe.Add(a, uint32(c)+2000))
		if E != 0 {
			m.StepsLeft = b - 1
			Fn1062(m, E)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		F = *(*int32)(unsafe.Add(a, uint32(c)+1944))
		if F != c+1956 {
			m.StepsLeft = b - 1
			Fn1062(m, F)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		G = *(*int32)(unsafe.Add(a, uint32(c)+1896))
		if G != c+1908 {
			m.StepsLeft = b - 1
			Fn1062(m, G)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1864)))
		if am != 0 {
			H = *(*int32)(unsafe.Add(a, uint32(c)+1848))
			if H != 4 {
				m.StepsLeft = b - 1
				Fn1062(m, H)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			I = *(*int32)(unsafe.Add(a, uint32(c)+1356))
			if I != c+1368 {
				m.StepsLeft = b - 1
				Fn1062(m, I)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			J = *(*int32)(unsafe.Add(a, uint32(c)+852))
			if J != c+864 {
				m.StepsLeft = b - 1
				Fn1062(m, J)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			K = 8
			d = c + K
			L = *(*int32)(unsafe.Add(a, uint32(d)+828))
			if L != K {
				m.StepsLeft = b - 1
				Fn1062(m, L)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			N = *(*int32)(unsafe.Add(a, uint32(d)+816))
			if N != 4 {
				m.StepsLeft = b - 1
				Fn1062(m, N)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			O = *(*int32)(unsafe.Add(a, uint32(d)+804))
			if O != 4 {
				m.StepsLeft = b - 1
				Fn1062(m, O)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			P = *(*int32)(unsafe.Add(a, uint32(d)+792))
			if P != 8 {
				m.StepsLeft = b - 1
				Fn1062(m, P)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			Q = *(*int32)(unsafe.Add(a, uint32(d)+780))
			if Q != 16 {
				m.StepsLeft = b - 1
				Fn1062(m, Q)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			R = *(*int32)(unsafe.Add(a, uint32(d)+768))
			if R != 8 {
				m.StepsLeft = b - 1
				Fn1062(m, R)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn4726(m, c+104)
			a = m.M
			b = m.StepsLeft
			S = *(*int32)(unsafe.Add(a, uint32(d)+80))
			if S != 4 {
				m.StepsLeft = b - 1
				Fn1062(m, S)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			T = *(*int32)(unsafe.Add(a, uint32(d)+64))
			if T != 0 {
				m.StepsLeft = b - 1
				Fn1062(m, T)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			U = *(*int32)(unsafe.Add(a, uint32(d)+40))
			if U != 4 {
				m.StepsLeft = b - 1
				Fn1062(m, U)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			V = *(*int32)(unsafe.Add(a, uint32(d)+28))
			if V != 4 {
				m.StepsLeft = b - 1
				Fn1062(m, V)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			W = *(*int32)(unsafe.Add(a, uint32(d)+16))
			if W != 1 {
				m.StepsLeft = b - 1
				Fn1062(m, W)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			n = *(*int32)(unsafe.Add(a, uint32(d)))
			X = *(*int32)(unsafe.Add(a, uint32(d)+4))
			if X != 0 {
				j = n
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					Y = *(*int32)(unsafe.Add(a, uint32(j)))
					if Y != j+12 {
						m.StepsLeft = b - 1
						Fn1062(m, Y)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					Z = j + 28
					if uint32(Z) < uint32(n+X*28) {
						j = Z
						continue
					}
					break
					break
				}
				an = *(*int32)(unsafe.Add(a, uint32(d)))
				o = an
			} else {
				o = n
			}
			if o != 28 {
				m.StepsLeft = b - 1
				Fn1062(m, o)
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
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b
	return aq
}
func Fn4944(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aZ, g, e, z, p, Y, A, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, Z, B, aa, i, ba, bb, d, bc, j, ab, C, ac, q, ad, ae int32
	var af, ag, D, ah, ai, aj, bd, ak, al, am, an, ao, E, F, G, ap int32
	var be, aq, ar, as, H, I, at, bf, bg, au, av, bh, bi, r, bj, J int32
	var k, s, aw, K, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, ax, c int32
	var bu, bv, bw, l, ay, L, az, t, aA, aB, aC, aD, N, aE, aF, aG int32
	var bx, aH, aI, aJ, aK, aL, O, P, Q, aM, by, aN, aO, aP, R, S int32
	var aQ, bz, bA, aR, aS, bB, bC, u, bD, f, bE, v, T, aT, bF, h int32
	var n, w, aU, U, bG, bH, bI, bJ, bK, bL, bM, bN, bO, aV, o, bP int32
	var bQ, aW, bR, V int32
	var x, aX, W, y, aY, X int64
	_, _ = bj, bD
	aZ = m.G0
	g = aZ - 16
	m.G0 = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e == 0 {
		goto a
	}
	z = l0 + 32
	p = e & -1048576
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if Y == 0 {
		goto i
	}
	i = Y
j:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if ba != 1 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)+156))
	if z == bb {
		goto k
	}
	d = i + 128
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bc == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = -2
	C = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ac = C * -480352335
	if uint32(ac) <= 1 {
		goto l
	}
	q = ac & ab
m:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ae = int32(uint32(q) >> (uint(ad) % 32))
	af = ae << 2
	ag = j + af
	D = *(*int32)(unsafe.Add(a, uint32(ag)))
	if D == 0 {
		goto a
	}
	ah = 32 - ad
	if j != 0 {
		goto n
	}
	ai = 0
o:
	aj = j + ai<<2
	if q == D&-2 {
		goto p
	}
q:
	ak = -1
	al = int32(int64(ak<<(uint(ah)%32)) ^ int64(ak))
	am = al & (ae + 1)
	an = j + am<<2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao == 0 {
		goto a
	}
	E = 2
	F = ao
	G = am
	ap = an
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == F&-2 {
		goto s
	}
t:
	aq = (E + G) & al
	ar = j + aq<<2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 0 {
		E = E + 1
		F = as
		G = aq
		ap = ar
		goto r
	}
a:
	x = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if uint64(x) < 18446743571198377984 {
		goto b
	}
	J = l0 + 24
	k = base.I32_wrap_i64(x)
	s = k & -1048576
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if aw == 0 {
		goto u
	}
	c = aw
v:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if bu != 1 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if J == bv {
		goto w
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bw == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = -2
	L = *(*int32)(unsafe.Add(a, uint32(g+12)))
	az = L * -480352335
	if uint32(az) <= 1 {
		goto x
	}
	t = az & ay
y:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aB = int32(uint32(t) >> (uint(aA) % 32))
	aC = aB << 2
	aD = l + aC
	N = *(*int32)(unsafe.Add(a, uint32(aD)))
	if N == 0 {
		goto b
	}
	aE = 32 - aA
	if l != 0 {
		goto z
	}
	aF = 0
A:
	aG = l + aF<<2
	if t == N&-2 {
		goto B
	}
C:
	aH = -1
	aI = int32(int64(aH<<(uint(aE)%32)) ^ int64(aH))
	aJ = aI & (aB + 1)
	aK = l + aJ<<2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL == 0 {
		goto b
	}
	O = 2
	P = aL
	Q = aJ
	aM = aK
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == P&-2 {
		goto E
	}
F:
	aN = (O + Q) & aI
	aO = l + aN<<2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP != 0 {
		O = O + 1
		P = aP
		Q = aN
		aM = aO
		goto D
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if f != 0 {
		goto G
	}
H:
	m.G0 = g + 16
	m.StepsLeft = b
	return l0
i:
	A = *(*int32)(unsafe.Add(a, uint32(p)+32))
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	if a0 == 0 {
		goto a
	}
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(a1)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		B = e
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if a2 == 1 {
		goto I
	}
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[22])))
	m.StepsLeft = b - 1
	Fn3508(m, a7, e, a9)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if Z == 0 {
		goto a
	}
	B = Z
d:
	aa = *(*int32)(unsafe.Add(a, uint32(B&-1048576)))
	if aa == 0 {
		goto a
	}
	i = aa
	goto j
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+68))
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+172)))
	if a4 != a6 {
		B = e
		goto d
	}
	goto J
k:
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = 0
	goto a
l:
	q = ab
	goto m
n:
	ai = int32(1) << (uint(ah) % 32)
	goto o
e:
	if uint32(H) < 2 {
		goto a
	}
	if H&1 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
L:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = 1
	av = bg - au
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = av
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bi != 0 {
		goto M
	}
	r = 0
N:
	if base.B2i32(uint32(r) < 5)|base.B2i32(uint32(int32(uint32(r)>>2)) < uint32(av)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bj = Fn1135(m, d, int32(uint32(r)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
p:
	bd = *(*int32)(unsafe.Add(a, uint32(af+aj)))
	if bd == C {
		H = D
		I = ag
		goto e
	}
	goto q
s:
	be = *(*int32)(unsafe.Add(a, uint32(aj+G<<2)))
	if be == C {
		H = F
		I = ap
		goto e
	}
	goto t
K:
	at = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = at
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bf + at
	goto L
M:
	r = au << (uint(32-bh) % 32)
	goto N
u:
	K = *(*int32)(unsafe.Add(a, uint32(s)+32))
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	if bk == 0 {
		goto b
	}
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(bl)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		W = x
		goto f
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if bm == 1 {
		goto O
	}
P:
	br = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs<<2)+uint32(_consts[22])))
	m.StepsLeft = b - 1
	Fn3508(m, br, k, bt)
	a = m.M
	b = m.StepsLeft
	aX = *(*int64)(unsafe.Add(a, uint32(J)))
	if uint64(aX) < 18446743571198377984 {
		goto b
	}
	W = aX
f:
	ax = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(W)&-1048576)))
	if ax == 0 {
		goto b
	}
	c = ax
	goto v
O:
	bn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+68))
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp+172)))
	if bo != bq {
		W = x
		goto f
	}
	goto P
w:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto b
x:
	t = ay
	goto y
z:
	aF = int32(1) << (uint(aE) % 32)
	goto A
g:
	if uint32(R) < 2 {
		goto b
	}
	if R&1 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
R:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = 1
	aS = bA - aR
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aS
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bC != 0 {
		goto S
	}
	u = 0
T:
	if base.B2i32(uint32(u) < 5)|base.B2i32(uint32(int32(uint32(u)>>2)) < uint32(aS)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bD = Fn1135(m, c, int32(uint32(u)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
B:
	bx = *(*int32)(unsafe.Add(a, uint32(aC+aG)))
	if bx == L {
		R = N
		S = aD
		goto g
	}
	goto C
E:
	by = *(*int32)(unsafe.Add(a, uint32(aG+Q<<2)))
	if by == L {
		R = P
		S = aM
		goto g
	}
	goto F
Q:
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bz + aQ
	goto R
S:
	u = aR << (uint(32-bB) % 32)
	goto T
G:
	bE = m.G0
	v = bE - 16
	m.G0 = v
	if f != 0 {
		goto U
	}
V:
	m.G0 = v + 16
	goto H
U:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aT != 0 {
		goto W
	}
	V = T
X:
	if f+16 != V {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	bF = m.G1
	h = T
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(y) < 18446743571198377984 {
		goto c
	}
	n = base.I32_wrap_i64(y)
	w = n & -1048576
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if aU == 0 {
		goto ab
	}
	o = aU
ac:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = h
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if bP != 1 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if bQ == h {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn1413(m, o, v+12)
	a = m.M
	b = m.StepsLeft
c:
	aW = h + 8
	if uint32(aW) < uint32(T+aT<<3) {
		h = aW
		goto aa
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	V = bR
	goto X
ab:
	U = *(*int32)(unsafe.Add(a, uint32(w)+32))
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if bG == 0 {
		goto c
	}
	bH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(bH)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		X = y
		goto h
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if bI == 1 {
		goto ae
	}
af:
	bM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN<<2)+uint32(_consts[22])))
	m.StepsLeft = b - 1
	Fn3508(m, bM, n, bO)
	a = m.M
	b = m.StepsLeft
	aY = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(aY) < 18446743571198377984 {
		goto c
	}
	X = aY
h:
	aV = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(X)&-1048576)))
	if aV == 0 {
		goto c
	}
	o = aV
	goto ac
ae:
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+68))
	bL = *(*int32)(unsafe.Add(a, uint32(bF+172)))
	if bK != bL {
		X = y
		goto h
	}
	goto af
ad:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 0
	goto c
Y:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto Z
}
func Fn4948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, b, z, g, p, h, A, B, C, i, D, E, d, F, G, q int32
	var H, e, I, J, K, r, L, s, t, j, k, u, l, N, O, P int32
	var n, Q, R, f, S, T, v, U, o, V, W, X, Y, Z, aa, ab int32
	var w, ac, x, ad, ae int32
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(z)+12))
	p = g & 3
	if 2 <= uint32(p) {
		goto c
	}
	i = g & -4
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if D&1 != 0 {
		goto d
	}
	d = i
e:
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	if F&1 != 0 {
		goto f
	}
	q = d
g:
	H = *(*int32)(unsafe.Add(a, uint32(q+32)))
	e = H
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 16
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= J {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	u = k & 3
	if 2 <= uint32(u) {
		goto j
	}
	n = k & -4
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if Q&1 != 0 {
		goto k
	}
	f = n
l:
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if S&1 != 0 {
		goto m
	}
	v = f
n:
	U = *(*int32)(unsafe.Add(a, uint32(v+32)))
	o = U
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(o)+52))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = j - (V+Y)<<3 - 48
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	if w != 0 {
		goto o
	}
	x = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l5))) = aa + (x + Z)
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	m.G0 = b + 16
	m.StepsLeft = c
	return
q:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if p == 3 {
		goto r
	}
	h = g & -4
	A = 0
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if B&1 == A {
		e = h
		goto a
	}
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	e = C & -8
	goto a
d:
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	d = E & -8
	goto e
f:
	G = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)))))
	q = G & -8
	goto g
h:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if r != 0 {
		goto s
	}
	s = 0
t:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	m.StepsLeft = c - 1
	Fn5165(m, l0, l3, s+K-(base.B2i32(uint32(t) < 2)|base.B2i32(t == 3)))
	a = m.M
	c = m.StepsLeft
	goto i
s:
	L = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = L + 33
	goto t
j:
	if u == 3 {
		goto q
	}
	l = k & -4
	N = 0
	O = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if O&1 == N {
		o = l
		goto b
	}
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	o = P & -8
	goto b
k:
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	f = R & -8
	goto l
m:
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	v = T & -8
	goto n
o:
	ac = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = ac + 33
	goto p
}
func Fn4990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bn, b, al, bo, am, bp, bq, br, bs, bt, bu, an, ao, l, o, ap int32
	var I, aq, bv, y, bw, bx, ar, by, as, z, bz, bA, bB, at, J, K int32
	var bC, u, bD, bE, au, bF, L, av, aw, p, bG, bH, bI, ax, A, B int32
	var bJ, bK, ay, az, bL, bM, aA, aB, v, d, bN, aC, bO, aD, aE, aF int32
	var bP, aG, bQ, aH, aI, N, bR, bS, bT, bU, aJ, bV, bW, O, bX, C int32
	var aK, bY, bZ, P, s, b0, b1, Q, b2, aL, b3, aM, R, S, T, b4 int32
	var b5, aN, aO, h, e, b6, j, b7, aP, b8, b9, ca, cb, cc, aQ, aR int32
	var aS, cd, ce, cf, U, cg, ch, ci, cj, aT, w, f, ck, aU, cl, aV int32
	var aW, aX, cm, aY, cn, aZ, a0, V, co, cp, cq, cr, a1, cs, ct, W int32
	var cu, D, a2, cv, cw, X, t, cx, cy, Y, cz, a3, cA, a4, Z, aa int32
	var ab, cB, cC, ac, ad, cD, i, g, cE, k, a5, cF, cG, cH, cI, a6 int32
	var a7, a8, cJ, cK, cL, cM, ae, cN, cO, cP, cQ, a9, n, q, ba, af int32
	var bb, cR, E, cS, cT, bc, cU, bd, F, cV, cW, cX, be, ag, ah, cY int32
	var x, cZ, c0, bf, c1, ai, bg, bh, r, c2, c3, c4, bi, G, H, c5 int32
	var c6, aj, ak, c7 int32
	var c8, bj, c9, bk, da, bl, db, bm int64
	bn = m.G0
	b = bn - 32
	m.G0 = b
	if l2 == 0 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	bo = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(bp) < uint32(bo) {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = c - 1
	Fn4990(m, b+8, l1, bL, l3)
	a = m.M
	c = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bM
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aA == 2 {
		goto v
	}
	aN = l2
	aO = aA
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return
t:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
x:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if h != 0 {
		goto y
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = cD & -4
	if i != 0 {
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l2
	goto a
u:
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	br = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if uint32(bq) < uint32(br) {
		goto x
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = c - 1
	Fn4990(m, b+8, l1, bs&-4, l3)
	a = m.M
	c = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bt | bu&3
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if an == 2 {
		goto A
	}
	ay = l2
	az = an
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
	goto a
A:
	ao = b + 24
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch l&3 - 1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ay = bK
	az = bJ
	goto B
b:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(ao))) = A
	goto F
n:
	A = l2
	B = ax
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = l&-4 | 1
	ax = 2
	goto n
C:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = l&-4 | 2
	ax = 1
	goto n
D:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	switch ap&3 - 1 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ap&-4)+8))
	switch bB&3 - 1 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ar = -4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = l&ar | 2
	by = *(*int32)(unsafe.Add(a, uint32(o)+8))
	as = 3
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = by | as
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bz & ar
	bA = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bA&as | l2
	A = z
	B = 1
	goto b
H:
	I = -4
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = l&I | aq
	bv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bv&I | aq
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bw & I
	bx = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bx&3 | l2
	A = y
	B = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = K
	bC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	u = -4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bC&u | J
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	au = bE & u
	bF = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bF&u | 1
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aw = 3
	p = av & u
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = av&aw | bG
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	bH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bH & u
	bI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bI&aw | l2
	A = p
	B = 2
	goto b
J:
	J = 1
	K = l | 3
	goto d
I:
	at = 1
	J = at
	K = l&-4 | at
	goto d
K:
	J = 2
	K = l&-4 | 1
	goto d
v:
	aB = b + 24
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch v&3 - 1 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
O:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aN = b5
	aO = b4
	goto w
e:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(aB))) = S
	goto O
o:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = l2
	S = R
	T = 2
	goto e
p:
	S = l2
	T = aM
	goto e
M:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = v&-4 | 1
	aM = 2
	goto p
L:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = v | 3
	aM = 1
	goto p
N:
	d = v & -4
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch bN&3 - 1 {
	case 0:
		goto P
	default:
	case 2:
		goto Q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	switch bT&3 - 1 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aG = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = v | aG
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = -4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bQ&aH | 2
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	N = aI & aH
	bR = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aI&aG | bR
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = l2
	S = N
	T = 1
	goto e
Q:
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d | aC
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = -4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bO&aD | aC
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aF = aE & aD
	bP = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aE&3 | bP
	R = aF
	goto o
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = -4
	aK = *(*int32)(unsafe.Add(a, uint32(bX&C)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bY&C | 1
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	P = bZ & C
	s = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = b0 & C
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	Q = 3
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b1&Q | P
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aL = s | b2&Q
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aL
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b3 | aL&Q
	R = s
	goto o
S:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d | 1
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = bW | 3
	goto f
R:
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d | aJ
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = bV&-4 | aJ
	goto f
T:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d | 2
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = bU&-4 | 1
	goto f
y:
	e = b + 8
	b6 = m.G0
	j = b6 - 32
	m.G0 = j
	if h == 0 {
		goto U
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = b7 & -4
	if aP != 0 {
		goto V
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	cg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cf
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(U)
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ch)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(e))) = cg
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
g:
	m.G0 = j + 32
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ci == 0 {
		ac = l2
		ad = 2
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cj
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bk = int64(uint64(c9) >> 32)
	if bk != 2 {
		goto W
	}
	aT = b + 24
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch w&3 - 1 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto g
V:
	m.StepsLeft = c - 1
	Fn4998(m, j+16, l1, l2, aP)
	a = m.M
	c = m.StepsLeft
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if b8 == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(e))) = 0
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b9 | ca&3
	c8 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	bj = int64(uint64(c8) >> 32)
	if bj != 2 {
		goto aa
	}
	m.StepsLeft = c - 1
	Fn4996(m, j+8, h)
	a = m.M
	c = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = cb
	aR = cc
ab:
	aS = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(aS)
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(aS)
	goto g
aa:
	aQ = h
	aR = base.I32_wrap_i64(bj)
	goto ab
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	goto a
W:
	ac = l2
	ad = base.I32_wrap_i64(bk)
	goto h
ac:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ac = cB
	ad = cC
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aT))) = aa
	goto ac
q:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = l2
	aa = Z
	ab = 2
	goto i
r:
	aa = l2
	ab = a4
	goto i
Y:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = w&-4 | 1
	a4 = 2
	goto r
X:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = w | 3
	a4 = 1
	goto r
Z:
	f = w & -4
	ck = *(*int32)(unsafe.Add(a, uint32(f)+8))
	switch ck&3 - 1 {
	case 0:
		goto ad
	default:
	case 2:
		goto ae
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	switch cq&3 - 1 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aY = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = w | aY
	cn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = -4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cn&aZ | 2
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	V = a0 & aZ
	co = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = a0&aY | co
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = l2
	aa = V
	ab = 1
	goto i
ae:
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f | aU
	cl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = -4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cl&aV | aU
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aX = aW & aV
	cm = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aW&3 | cm
	Z = aX
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = W
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = -4
	a2 = *(*int32)(unsafe.Add(a, uint32(cu&D)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = cv&D | 1
	cw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	X = cw & D
	t = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cx & D
	cy = *(*int32)(unsafe.Add(a, uint32(t)+8))
	Y = 3
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cy&Y | X
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a3 = t | cz&Y
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = a3
	cA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cA | a3&Y
	Z = t
	goto q
ag:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f | 1
	ct = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = ct | 3
	goto j
af:
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f | a1
	cs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = cs&-4 | a1
	goto j
ah:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f | 2
	cr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = cr&-4 | 1
	goto j
z:
	g = b + 8
	cE = m.G0
	k = cE - 32
	m.G0 = k
	if i == 0 {
		goto ai
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a5 != 0 {
		goto aj
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cM
	*(*uint16)(unsafe.Add(a, uint32(g)+9)) = uint16(ae)
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(cN)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(g))) = cL & -4
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
k:
	m.G0 = k + 32
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cO == 0 {
		aj = l2
		ak = 2
		goto l
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cP | cQ&3
	db = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bm = int64(uint64(db) >> 32)
	if bm != 2 {
		goto ak
	}
	a9 = b + 24
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch n&3 - 1 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto k
aj:
	m.StepsLeft = c - 1
	Fn4999(m, k+16, l1, l2, a5)
	a = m.M
	c = m.StepsLeft
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if cF == 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(g))) = 0
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cG
	da = *(*int64)(unsafe.Add(a, uint32(k)+16))
	bl = int64(uint64(da) >> 32)
	if bl != 2 {
		goto ao
	}
	m.StepsLeft = c - 1
	Fn4997(m, k+8, i)
	a = m.M
	c = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a6 = cH
	a7 = cI
ap:
	a8 = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+9)) = uint16(a8)
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(cJ)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(a8)
	goto k
ao:
	a6 = i
	a7 = base.I32_wrap_i64(bl)
	goto ap
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	goto a
ak:
	aj = l2
	ak = base.I32_wrap_i64(bm)
	goto l
aq:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aj = c5
	ak = c6
	goto l
c:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(a9))) = G
	goto aq
s:
	G = l2
	H = bi
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = n&-4 | 1
	bi = 2
	goto s
al:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = n&-4 | 2
	bi = 1
	goto s
am:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(q)+8))
	switch ba&3 - 1 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ba&-4)+8))
	switch cX&3 - 1 {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	bc = -4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = n&bc | 2
	cU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bd = 3
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cU | bd
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cV & bc
	cW = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cW&bd | l2
	G = F
	H = 1
	goto c
as:
	af = -4
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = n&af | bb
	cR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cR&af | bb
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cS & af
	cT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cT&3 | l2
	G = E
	H = 2
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ah
	cY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	x = -4
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cY&x | ag
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	bf = c0 & x
	c1 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = c1&x | 1
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	bh = 3
	r = bg & x
	c2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bg&bh | c2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = r
	c3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c3 & x
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c4&bh | l2
	G = r
	H = 2
	goto c
au:
	ag = 1
	ah = n | 3
	goto m
at:
	be = 1
	ag = be
	ah = n&-4 | be
	goto m
av:
	ag = 2
	ah = n&-4 | 1
	goto m
}
func Fn5007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, E, F, G, H, I, s, h, d, o, t, J, u, v int32
	var K, L, N, O, P, w, Q, R, e, x, i, j, S, y, T, U int32
	var z, V, A, B, p, C, W, q, r, X, Y, Z, aa, D, ab, k int32
	var ac, ad, l, ae int32
	var n int64
	f = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto d
	}
	D = f
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return D
f:
	ad = m.G0
	l = ad - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	m.StepsLeft = b - 1
	ae = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = ae
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ab = m.G0
	k = ab - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	m.StepsLeft = b - 1
	ac = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = ac
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l1 + 48
	H = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = g + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c | 4
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 25377396
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == 0 {
		q = f
		goto b
	}
	h = 0
	d = f
	o = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(t) <= uint32(h) {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	u = *(*int32)(unsafe.Add(a, uint32(J+o)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u
	if u&7 == 4 {
		e = d
		goto a
	}
	v = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, g+-4, g+-48)
	a = m.M
	b = m.StepsLeft
	if N == v {
		r = v
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if O == 0 {
		e = d
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if P&8 == 0 {
		e = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(w) <= uint32(d) {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	R = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(Q+d<<2))) = R
	e = d + 1
a:
	x = h + 1
	if s != x {
		h = x
		d = e
		o = o + 4
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(e) <= uint32(i) {
		q = e
		goto b
	}
	j = e - i
	S = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(S-i) < uint32(j) {
		goto i
	}
	z = i
j:
	V = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	A = 2
	B = V + z<<(uint(A)%32)
	p = B
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
	C = p + 4
	if uint32(C) < uint32(B+j<<(uint(A)%32)) {
		p = C
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	q = W + j
b:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = q
	r = 1
c:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	D = r
	goto e
i:
	y = 0
	m.StepsLeft = b - 1
	T = Fn1084(m, l3, j)
	a = m.M
	b = m.StepsLeft
	if T == y {
		r = y
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = U
	goto j
}
func Fn5083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, v, c, O, P, Q, w, x, R, S, T, U, y, z, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, h, n, A, af, o, ag, B, ah int32
	var ai, aj, C, ak, p, al, D, i, q, am, E, e, F, r, an, f int32
	var j, ao, s, ap, aq, k, G, H, ar, t, I, as, l, J, at, K int32
	var au, g, d int32
	var av, L, u int64
	N = m.G0
	v = 48
	c = N - v
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 52
	av = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = av | -498216206336
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + v
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Q
	w = c + 44
	x = c + 24
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	y = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if y != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	V = Fn6978(m, l0, l1, x, w, l3)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(c)+36))
	X = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if V != 0 {
		goto d
	}
	d = 0
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
d:
	h = 1
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	u = L & -4294967296
	if u != -498216206336 {
		goto h
	}
	n = base.I32_wrap_i64(L)
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	o = *(*int32)(unsafe.Add(a, uint32(af)))
	if base.B2i32(o == 25515568)|base.B2i32(o == 25515592) != 0 {
		d = h
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if ag&48 == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if C == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if ak != 0 {
		d = h
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if al&16 != 0 {
		i = p
		goto e
	}
	m.StepsLeft = b - 1
	D = Fn5955(m, p, l0)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		i = D
		goto e
	}
	d = 0
	goto a
j:
	m.StepsLeft = b - 1
	aa = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, x, w, l3)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if aa != 0 {
		goto d
	}
	d = 0
	goto a
f:
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z != 0 {
		goto j
	}
	goto g
h:
	if u == -523986010112 {
		d = h
		goto a
	}
	if u != -532575944704 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = -523986010112
	d = h
	goto a
i:
	B = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+132))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, B, n)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto b
	}
	d = h
	goto a
e:
	q = 0
	am = m.G0
	E = 16
	e = am - E
	m.G0 = e
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if F&E == q {
		goto k
	}
	f = i
	j = F
l:
	if j&1024 == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = k + 1
	m.StepsLeft = b - 1
	H = Fn1061(m, G)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto n
	}
	l = H
	J = j
o:
	if k != 0 {
		goto p
	}
q:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l+k))) = uint8(au)
	g = l
c:
	m.G0 = e + 16
	if g == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	Fn11038(m, l0, 470, c, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
k:
	m.StepsLeft = b - 1
	r = Fn5955(m, i, l0)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		g = q
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	f = r
	j = an
	goto l
m:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j&64 != 0 {
		goto s
	}
	s = ao
t:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s + ap<<1
	m.StepsLeft = b - 1
	Fn6423(m, e+12, l0, e+4)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = aq
	goto c
s:
	s = f + 8
	goto t
n:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	t = 0
	m.StepsLeft = b - 1
	I = Fn5610(m, ar, t, G, t, l0)
	a = m.M
	b = m.StepsLeft
	if I == t {
		g = q
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	l = I
	J = as
	goto o
p:
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if J&64 != 0 {
		goto u
	}
	K = at
v:
	base.MemoryCopy(m, l, K, k)
	goto q
u:
	K = f + 8
	goto v
r:
	d = 0
	goto a
}
func Fn5156(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ak, b, z, A, n, B, C, al, D, am, an, ao, E, F, f, ap int32
	var aq, ar, i, as, e, G, at, au, H, av, aw, I, ax, ay, az, aA int32
	var o, aB, aC, p, J, K, aD, j, q, L, aE, aF, aG, r, aH, aI int32
	var h, aJ, aK, aL, N, aM, g, aN, aO, O, P, aP, Q, aQ, R, S int32
	var T, U, V, W, X, Y, aR, aS, d, s, aT, aU, aV, k, aW, aX int32
	var Z, aY, aZ, aa, t, ab, a0, a1, ac, a2, a3, ad, a4, u, a5, a6 int32
	var a7, a8, v, w, x, y, a9, ae, ba, bb, bc, bd, l, be, bf, bg int32
	var bh, af int32
	var bi, bj, ag, ah, ai, bk, aj int64
	ak = m.G0
	b = ak - 48
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(z-4))))
	if bi<<32 != -498216206336 {
		goto j
	}
	af = 1
k:
	m.G0 = b + 48
	m.StepsLeft = c
	return af
j:
	A = 16
	n = *(*int32)(unsafe.Add(a, uint32(z-A)))
	B = 12
	C = l0 + B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = b + 24
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int64)(unsafe.Add(a, uint32(am+an<<3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + B
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(bj)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = ao - 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	F = 32
	f = b + F
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n+A))))
	if ap&F == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n+32)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+42)))
	if ar&8 == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(E))) = -506806140928
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(Y+16))))
	if aR&64 != 0 {
		goto m
	}
	ai = *(*int64)(unsafe.Add(a, uint32(Y+32)))
	bb = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ai)+52)))
	if bb != 0 {
		goto n
	}
	m.StepsLeft = c - 1
	bc = Fn6760(m, l0, f)
	a = m.M
	c = m.StepsLeft
	if bc != 0 {
		goto e
	}
	l = 0
c:
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	af = l
	goto k
d:
	i = 0
	as = m.G0
	e = as - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	G = 12
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + G
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = at
	m.StepsLeft = c - 1
	au = Fn6852(m, l0, b+20, 1, e+G)
	a = m.M
	c = m.StepsLeft
	if au == i {
		g = i
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(H+16))))
	if av&64 != 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(H+32)))
	ax = *(*int32)(unsafe.Add(a, uint32(I)+52))
	if ax != 0 {
		o = I
		goto p
	}
	m.StepsLeft = c - 1
	ay = Fn6760(m, l0, f)
	a = m.M
	c = m.StepsLeft
	if ay == 0 {
		g = i
		goto b
	}
q:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+32)))
	o = aA
p:
	if o == 0 {
		g = i
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)+52))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+30)))
	if uint32(p) <= 16 {
		goto r
	}
	j = 25
s:
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aE = *(*int32)(unsafe.Add(a, uint32(L)+72))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+56)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if q == aG {
		goto f
	}
	r = j & 255
	if base.B2i32(28 <= uint32(r))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(r)%32))&1 == 0) != 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[63])))
	m.StepsLeft = c - 1
	aI = Fn5881(m, l0, 25377512, L, q, aH, 0)
	a = m.M
	c = m.StepsLeft
	g = aI
b:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	m.G0 = e + 16
	O = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	if g != 0 {
		goto u
	}
	W = P
	X = O
v:
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	l = 0
	goto c
t:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = c - 1
	aw = Fn6762(m, l0, f)
	a = m.M
	c = m.StepsLeft
	if aw != 0 {
		goto q
	}
	g = i
	goto b
r:
	J = 4
	if uint32(p) <= uint32(J) {
		goto w
	}
	K = p
x:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[26]))))
	j = aD
	goto s
w:
	K = J
	goto x
f:
	switch j&255 - 2 {
	case 0:
		h = 0
		goto a
	default:
	case 3:
		goto y
	case 7:
		goto z
	case 11:
		goto A
	case 15:
		goto B
	case 19:
		goto C
	case 23:
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+56)))
	N = *(*int32)(unsafe.Add(a, uint32(aL+h<<2)+876))
	if N != 0 {
		g = N
		goto b
	}
	m.StepsLeft = c - 1
	aM = Fn5434(m, l0, j&255)
	a = m.M
	c = m.StepsLeft
	g = aM
	goto b
y:
	h = 1
	goto a
D:
	h = 6
	goto a
C:
	h = 5
	goto a
B:
	h = 4
	goto a
A:
	h = 3
	goto a
z:
	h = 2
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(T) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	goto l
u:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = int32(uint32(aP)>>6) & 31
	if uint32(Q) <= 16 {
		goto F
	}
	R = 25
G:
	S = 0
	m.StepsLeft = c - 1
	T = Fn1633(m, l0, R&255, S, b+44, S)
	a = m.M
	c = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if T != 0 {
		goto E
	}
	W = V
	X = U
	goto v
F:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[26]))))
	R = aQ
	goto G
g:
	l = base.B2i32(base.I32_wrap_i64(aj) != 0)
	goto c
e:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bk = int64(*(*uint32)(unsafe.Add(a, uint32(bd+32))))
	aj = bk
	goto g
m:
	aS = m.G0
	d = aS - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	k = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+792))
	*(*int32)(unsafe.Add(a, uint32(k)+792)) = aW + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = k
	aX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aX
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if aY&8 != 0 {
		goto H
	}
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 12
	v = aZ
	w = l0 + 24
	x = 0
h:
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = s
	if s != 0 {
		goto J
	}
	ae = 0
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ae
	if y != 0 {
		goto L
	}
M:
	m.G0 = d + 48
	if x != 0 {
		goto e
	}
	l = 0
	goto c
N:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aa = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	t = base.I32_wrap_i64(ag)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ab
	if t == 0 {
		goto P
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = c - 1
	Fn5688(m, d+32, a0, t)
	a = m.M
	c = m.StepsLeft
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if a1 == 0 {
		goto N
	}
	ah = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)+376))
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)+372))
	*(*int64)(unsafe.Add(a, uint32(d))) = ah
	m.StepsLeft = c - 1
	ad = Fn3242(m, a2, l0, a3+8, d, f)
	a = m.M
	c = m.StepsLeft
	if ad == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(a4+32)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+41)))
	if a5&236 != 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+44))
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = a6 | 16384
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = a8
	w = a7
	x = ad
	goto h
H:
	ag = *(*int64)(unsafe.Add(a, uint32(Z+48)))
	if ag&-4294967296 == -489626271744 {
		goto O
	}
	goto I
P:
	v = ab
	w = aa
	x = 0
	goto h
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ae = a9
	goto K
L:
	ba = *(*int32)(unsafe.Add(a, uint32(y)+792))
	*(*int32)(unsafe.Add(a, uint32(y)+792)) = ba - 1
	goto M
n:
	aj = ai & 4294967295
	goto g
}
func Fn5159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, b, d, e, B, o, p, C, q, f, r, D, s, E, F, g int32
	var G, H, I, t, J, u, K, L, N, O, P, Q, R, S, T, U int32
	var v, h, V, w, i, x, W, X, j, k, Y, l, Z, aa, y, ab int32
	var ac, z, ad, ae, af, n int32
	var ag int64
	A = m.G0
	b = A - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+52))
	o = *(*int32)(unsafe.Add(a, uint32(B)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(C) <= uint32(p) {
		goto a
	}
	q = e + 8
	if q != 0 {
		goto e
	}
	f = 4
f:
	if f != 0 {
		goto g
	}
	r = 4
h:
	D = *(*int32)(unsafe.Add(a, uint32(p<<2+r)))
	s = D & -8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if E == 14 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 25511608 {
		goto j
	}
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if T&32 == 0 {
		goto l
	}
b:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if U&128 != 0 {
		goto m
	}
	j = d
	k = o
n:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 3 < uint32(Y) {
		goto c
	}
	l = k + 33
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if Z&64 != 0 {
		goto o
	}
	y = l
p:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ab != 165 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = -523986010112
	n = 1
d:
	m.G0 = b + 32
	m.StepsLeft = c
	return n
l:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8588778
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = q
	goto f
g:
	r = f
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	g = *(*int32)(unsafe.Add(a, uint32(F)+24))
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(g+60))))
	if ag<<32 == -523986010112 {
		goto q
	}
r:
	I = *(*int32)(unsafe.Add(a, uint32(g+24)))
	t = I
s:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t == J {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8585663
	base.Wasm_trap_unreachable()
	for {
	}
q:
	G = *(*int32)(unsafe.Add(a, uint32(g+48)))
	H = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if H < 3 {
		t = 0
		goto s
	}
	goto r
j:
	O = *(*int32)(unsafe.Add(a, uint32(u+16)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+6)))
	if S&2 != 0 {
		goto b
	}
	goto k
m:
	v = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if v&256 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = v | 256
		x = *(*int32)(unsafe.Add(a, uint32(l1)))
		W = *(*int32)(unsafe.Add(a, uint32(x)+52))
		X = *(*int32)(unsafe.Add(a, uint32(W)+8))
		j = x
		k = X
		goto n
	}
	h = 0
	V = m.G0
	w = 16
	i = V - w
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	m.StepsLeft = c - 1
	Fn6549(m, l0, 8445757, 1, h)
	a = m.M
	c = m.StepsLeft
	m.G0 = i + w
	n = h
	goto d
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	m.StepsLeft = c - 1
	ad = Fn5154(m, l0, b+4)
	a = m.M
	c = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	n = ad
	goto d
o:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	y = l + base.B2i32(aa == 2)
	goto p
}
func Fn5210(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, l, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, e, F, G, H, I, g, h, J, K, L, N int32
	var i, f, O, P, Q, R, S, T int32
	var U, j, V, W, k, X int64
	_, _, _, _, _, _, _ = s, v, y, B, E, Q, T
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	U = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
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
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+24))
	V = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if j == V {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j
a:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	W = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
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
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+24))
	X = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if k == X {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = k
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = c - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+32, l2)
	a = m.M
	c = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = c - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+36, l2)
	a = m.M
	c = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = c - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+40, l2)
	a = m.M
	c = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	m.StepsLeft = c - 1
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+44, l2)
	a = m.M
	c = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	m.StepsLeft = c - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+48, l2)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	switch e & 7 {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	m.StepsLeft = c - 1
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+56, l2)
	a = m.M
	c = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	m.StepsLeft = c - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+60, l2)
	a = m.M
	c = m.StepsLeft
	m.G0 = b - -64
	m.StepsLeft = c
	return
d:
	if f == e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	goto c
f:
	h = 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e ^ h
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+28))
	m.StepsLeft = c - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, l2)
	a = m.M
	c = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L != 0 {
		goto g
	}
	i = 2
h:
	f = i
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	m.StepsLeft = c - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, l2)
	a = m.M
	c = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if H != 0 {
		goto i
	}
	g = 2
j:
	f = g
	goto d
i:
	g = I
	goto j
g:
	i = N | h
	goto h
}
func Fn5282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aA, n, S, T, U, V, W, s, t, aB, X, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, Y, w, Z, f, o, c, y, u, d, aa, p, ab int32
	var aK, aL, ac, z, A, B, ad, aM, aN, aO, aP, aQ, ae, aR, j, aS int32
	var aT, aU, aV, af, ag, aW, ah, ai, C, k, aX, aY, D, aZ, a0, a1 int32
	var aj, ak, a2, E, a3, a4, a5, al, x, a6, am, F, an, G, ao, H int32
	var ap, a7, aq, ar, as, at, g, a8, l, a9, ba, bb, bc, bd, be, bf int32
	var au, bg, bh, bi, bj, bk, I, bl, bm, J, K, L, v, e, av, q int32
	var aw, bn, bo, ax, N, O, P, ay, bp, bq, br, bs, bt, h, i int32
	var az, Q, bu, R, bv int64
	_, _, _, _, _, _ = aS, aT, aU, a6, bg, bl
	r = 0
	aA = m.G0
	n = aA - 16
	m.G0 = n
	if 97 <= uint32(l2) {
		goto n
	}
	if l2 == 0 {
		goto o
	}
	if uint32(l2) < 17 {
		goto p
	}
	if uint32(l2) < 33 {
		goto q
	}
	if uint32(l2) < 65 {
		goto r
	}
	Z = 24
s:
	f = r
	o = Z
d:
	m.StepsLeft = b - 1
	c = Fn11186(m, l1, l3, o, 4, 25454032)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto t
	}
	J = 0
	if f == J {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	h = 0
	i = J
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = n + 16
	m.StepsLeft = b
	return
n:
	S = 8
	T = 1
	U = 0
	if l2 == U {
		s = U
		goto i
	}
	az = base.I64_extend_i32_u(l2) * base.I64_extend_i32_u(T)
	V = base.I32_wrap_i64(az)
	if uint32(l2|T) < 65536 {
		s = V
		goto i
	}
	if base.I32_wrap_i64(int64(uint64(az)>>32)) != 0 {
		goto v
	}
	W = V
w:
	s = W
i:
	m.StepsLeft = b - 1
	t = Fn1061(m, s)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto j
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(t-4))))
	X = 0
	if base.B2i32(aB&3 == X)|base.B2i32(s == X) != 0 {
		goto j
	}
	base.MemoryFill(m, t, int32(0), s)
j:
	if t != 0 {
		f = t
		o = S
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD+172)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+968))
	if aG != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn3511(m, aC+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
v:
	W = -1
	goto w
e:
	if w != 0 {
		f = w
		o = S
		goto d
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	h = 0
	i = r
	goto a
x:
	Y = 0
B:
	w = Y
	goto e
y:
	m.StepsLeft = b - 1
	aJ = Fn1061(m, l2)
	a = m.M
	b = m.StepsLeft
	Y = aJ
	goto B
A:
	m.StepsLeft = b - 1
	aI = Fn1064(m, 0, l2)
	a = m.M
	b = m.StepsLeft
	w = aI
	goto e
z:
	m.StepsLeft = b - 1
	aH = Fn1063(m, l2, 1)
	a = m.M
	b = m.StepsLeft
	w = aH
	goto e
o:
	f = r
	o = 8
	goto d
p:
	f = r
	o = 12
	goto d
q:
	f = r
	o = 16
	goto d
r:
	Z = 20
	goto s
C:
	K = c + 48
	if l2 != 0 {
		goto D
	}
E:
	L = c + 40
	*(*int64)(unsafe.Add(a, uint32(L))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = -532575944704
	v = 2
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
	q = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(v) < uint32(q) {
		goto F
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ax = bo + q
	if uint32(ax) < uint32(v) {
		goto f
	}
	N = 3
	O = ax
G:
	if uint32(v) < uint32(q) {
		goto H
	}
	P = q
I:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = P
	if uint32(N) < uint32(O) {
		goto J
	}
	ay = N
K:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ay - P
L:
	*(*int64)(unsafe.Add(a, uint32(c+16))) = base.I64_extend_i32_u(K)
	bv = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(L))) = bv&4294967288 | -541165879296
	h = K
	i = c
	goto a
t:
	if f == 0 {
		goto C
	}
	y = c + 40
	*(*int64)(unsafe.Add(a, uint32(y))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = -532575944704
	u = 2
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
	p = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(u) < uint32(p) {
		goto M
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ac = aL + p
	if uint32(ac) < uint32(u) {
		goto g
	}
	z = 3
	A = ac
N:
	if uint32(u) < uint32(p) {
		goto O
	}
	B = p
P:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = B
	if uint32(z) < uint32(A) {
		goto Q
	}
	ad = z
R:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ad - B
S:
	*(*int64)(unsafe.Add(a, uint32(c+16))) = base.I64_extend_i32_u(f)
	bu = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(y))) = bu&4294967288 | -541165879295
	if l2 == 0 {
		h = f
		i = c
		goto a
	}
	ae = c & -1048576
	aR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aR != 0 {
		h = f
		i = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	aS = 48
	aT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	aU = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j)+48)), base.Ui32(l2)))
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	af = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if uint32(aV) < uint32(af) {
		h = f
		i = c
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)+968))
	if aW != 0 {
		h = f
		i = c
		goto a
	}
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if ai == -1 {
		goto T
	}
	C = ai
U:
	if uint32(ah) < uint32(C) {
		h = f
		i = c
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
		goto V
	}
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2316)) = uint8(bi)
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+3196))))
	if bj != 99 {
		goto h
	}
W:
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
	h = f
	i = c
	goto a
X:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto S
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
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = u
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
M:
	ab = 3
	if uint32(ab) < uint32(p) {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+196))
	z = ab
	A = aK + p
	goto N
O:
	B = u
	goto P
Q:
	ad = A
	goto R
Y:
	m.StepsLeft = b - 1
	aO = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto X
	}
	goto Z
T:
	C = af
	goto U
V:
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
		goto aa
	}
	at = F
ab:
	if uint32(G) < 28 {
		goto l
	}
	g = at
ac:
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
		goto ac
	}
l:
	bg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(x)+4020)), base.Ui32(int32(1))))
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+3196))))
	if bh == 99 {
		goto W
	}
	goto h
k:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	H = F
	ap = 0 - (int32(uint32(G)>>2)+1)&7
ad:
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
		goto ad
	}
	at = ar
	goto ab
u:
	h = 0
	i = J
	goto a
D:
	base.MemoryFill(m, K, int32(0), l2)
	goto E
ae:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto L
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
		goto af
	}
m:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = v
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
F:
	aw = 3
	if uint32(aw) < uint32(q) {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+196))
	N = aw
	O = bn + q
	goto G
H:
	P = v
	goto I
J:
	ay = O
	goto K
af:
	m.StepsLeft = b - 1
	br = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		goto ae
	}
	goto m
	goto m
}
func Fn5288(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bP, c, bQ, j, ao, ap, bR, bS, bT, aq, bU, bV, bW, bX, ar int32
	var K, bY, k, as, at, v, au, w, L, av, aw, N, bZ, ax, ay, az int32
	var aA, x, O, P, b0, aB, aC, aD, aE, l, Q, aF, aG, aH, y, z int32
	var aI, aJ, aK, aL, aM, R, A, B, aN, d, aO, n, aP, aQ, b1, b2 int32
	var b3, aR, b4, b5, b6, b7, aS, S, b8, o, aT, aU, C, aV, D, T int32
	var aW, aX, U, b9, aY, aZ, a0, a1, E, V, W, ca, a2, a3, a4, a5 int32
	var p, X, cb, a6, cc, q, a7, a8, a9, ba, bb, bc, Y, bd, Z, be int32
	var bf, F, bg, aa, bh, ab, e, bi, r, bj, bk, cd, ce, cf, bl, cg int32
	var ch, ci, cj, bm, ac, ck, s, bn, bo, G, bp, H, ad, bq, br, ae int32
	var cl, bs, bt, bu, bv, I, af, ag, cm, bw, bx, by, bz, t, ah, cn int32
	var co, u, bA, bB, ai, bC, aj, bD, h, i, cp, bE, ak, cq, f, al int32
	var cr, cs, g, am, ct int32
	var bF, cu, bG, cv, bH, bI, cw, bJ, cx, cy, bK, bL, bM, bN, cz, bO int64
	var cA, cB, cC, an int64
	J = 0
	bP = m.G0
	c = bP - 16
	m.G0 = c
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bQ == J {
		ak = J
		goto e
	}
	if l1 != 0 {
		goto t
	}
	y = -2
u:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aI = base.I32_wrap_i64(bH) & 255
	aJ = 32 - aI
	aK = int32(1) << (uint(aJ) % 32)
	if z != 0 {
		goto v
	}
	aL = 0
w:
	aM = 2
	R = int32(uint32(y) >> (uint(aI) % 32))
	A = z + aL<<(uint(aM)%32) + R*28
	B = z + R<<(uint(aM)%32)
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if aN == 0 {
		h = A
		i = B
		goto a
	}
	if y == aN&-2 {
		goto x
	}
	q = z
	a7 = aJ
	a8 = aK
	bL = bH
y:
	if q != 0 {
		goto z
	}
	a9 = 0
A:
	ba = 2
	bb = -1
	bc = int32(int64(bb<<(uint(a7)%32)) ^ int64(bb))
	Y = bc & (R + 1)
	bd = q + a9<<(uint(ba)%32) + Y*28
	Z = q + Y<<(uint(ba)%32)
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	if be == 0 {
		h = bd
		i = Z
		goto a
	}
	bf = q
	F = bd
	bg = Y
	aa = 2
	bh = be
	ab = Z
	bM = bL
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == bh&-2 {
		goto C
	}
	u = bf
	an = bM
D:
	if u != 0 {
		goto E
	}
	bA = 0
F:
	bB = 2
	ai = (bg + aa) & bc
	bC = u + bA<<(uint(bB)%32) + ai*28
	aj = u + ai<<(uint(bB)%32)
	bD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bD != 0 {
		bf = u
		F = bC
		bg = ai
		aa = aa + 1
		bh = bD
		ab = aj
		bM = an
		goto B
	}
	h = bC
	i = aj
a:
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1 < uint32(cp) {
		goto G
	}
	bE = 0
H:
	ak = bE
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return ak
I:
	cs = m.G0
	g = cs - 1056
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
	ct = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	Fn973(m, ct, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = am
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cq = m.G0
	f = cq - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8524949
	al = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, al, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	cr = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	Fn973(m, cr, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = al
	base.Wasm_trap_unreachable()
	for {
	}
t:
	j = 0
	ao = l1 & -1048576
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == j {
		goto K
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	aq = bT & 3
L:
	if aq != 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+4)))
	if bV&16 == 0 {
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(bW-8)))
	if 1 < uint64(bF) {
		bG = bF
		goto g
	}
	Q = 0
h:
	if Q == 0 {
		ak = J
		goto e
	}
	aF = -2
	cv = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aG = base.I32_wrap_i64(cv) * -1640531527
	if uint32(aG) <= 1 {
		goto M
	}
	aH = aG & aF
N:
	y = aH
	goto u
b:
	Q = l
	goto h
g:
	*(*int64)(unsafe.Add(a, uint32(c+8))) = bG
	l = 1
	goto b
f:
	if ap != 0 {
		goto O
	}
	ar = ao + 32
P:
	K = *(*int32)(unsafe.Add(a, uint32(ar)))
	bY = *(*int32)(unsafe.Add(a, uint32(K)+1724))
	if bY == 0 {
		goto Q
	}
	k = *(*int32)(unsafe.Add(a, uint32(K)+1720))
	as = -2
	at = l1 * -480352335
	if uint32(at) <= 1 {
		goto R
	}
	v = at & as
S:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1712)))
	w = int32(uint32(v) >> (uint(au) % 32))
	L = *(*int32)(unsafe.Add(a, uint32(k+w<<2)))
	if L == 0 {
		l = j
		goto b
	}
	av = 32 - au
	if k != 0 {
		goto T
	}
	aw = 0
U:
	N = k + aw<<2
	if v == L&-2 {
		goto V
	}
W:
	ax = -1
	ay = int32(int64(ax<<(uint(av)%32)) ^ int64(ax))
	az = ay & (w + 1)
	aA = *(*int32)(unsafe.Add(a, uint32(k+az<<2)))
	if aA == 0 {
		l = j
		goto b
	}
	x = az
	O = aA
	P = 2
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == O&-2 {
		goto Y
	}
Z:
	aB = (x + P) & ay
	aC = *(*int32)(unsafe.Add(a, uint32(k+aB<<2)))
	if aC != 0 {
		x = aB
		O = aC
		P = P + 1
		goto X
	}
	l = j
	goto b
K:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-4096)+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR<<2)+uint32(_consts[64])))
	aq = bS
	goto L
O:
	bX = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	ar = bX & -4
	goto P
Q:
	Q = 0
	goto h
R:
	v = as
	goto S
T:
	aw = int32(1) << (uint(av) % 32)
	goto U
i:
	if uint32(aE) < 2 {
		l = j
		goto b
	}
	cu = *(*int64)(unsafe.Add(a, uint32(N+aD<<4)+8))
	bG = cu
	goto g
V:
	bZ = *(*int32)(unsafe.Add(a, uint32(N+w<<4)))
	if bZ == l1 {
		aD = w
		aE = L
		goto i
	}
	goto W
Y:
	b0 = *(*int32)(unsafe.Add(a, uint32(N+x<<4)))
	if b0 == l1 {
		aD = x
		aE = O
		goto i
	}
	goto Z
M:
	aH = aF
	goto N
v:
	aL = aK
	goto w
x:
	d = *(*int32)(unsafe.Add(a, uint32(A)))
	if d == l1 {
		h = A
		i = B
		goto a
	}
	aO = 0
	if base.B2i32(l1 == aO)|base.B2i32(d == aO) != 0 {
		goto j
	}
	n = 0
	aP = d & -1048576
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ == n {
		goto aa
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d-8)))
	aR = b3 & 3
ab:
	if aR != 0 {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+4)))
	if b5&16 == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bI = *(*int64)(unsafe.Add(a, uint32(b6-8)))
	if 1 < uint64(bI) {
		bJ = bI
		goto l
	}
	X = 0
m:
	if X == 0 {
		goto j
	}
	cx = *(*int64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	cb = Fn1423(m, l1, c+8)
	a = m.M
	b = m.StepsLeft
	if cb == 0 {
		goto J
	}
	cy = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if cx == cy {
		h = A
		i = B
		goto a
	}
j:
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	a6 = 32 - base.I32_wrap_i64(bK)&255
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = cc
	a7 = a6
	a8 = int32(1) << (uint(a6) % 32)
	bL = bK
	goto y
c:
	X = p
	goto m
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = bJ
	p = 1
	goto c
k:
	if aQ != 0 {
		goto ac
	}
	aS = aP + 32
ad:
	S = *(*int32)(unsafe.Add(a, uint32(aS)))
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+1724))
	if b8 == 0 {
		goto ae
	}
	o = *(*int32)(unsafe.Add(a, uint32(S)+1720))
	aT = -2
	aU = d * -480352335
	if uint32(aU) <= 1 {
		goto af
	}
	C = aU & aT
ag:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1712)))
	D = int32(uint32(C) >> (uint(aV) % 32))
	T = *(*int32)(unsafe.Add(a, uint32(o+D<<2)))
	if T == 0 {
		p = n
		goto c
	}
	aW = 32 - aV
	if o != 0 {
		goto ah
	}
	aX = 0
ai:
	U = o + aX<<2
	if C == T&-2 {
		goto aj
	}
ak:
	aY = -1
	aZ = int32(int64(aY<<(uint(aW)%32)) ^ int64(aY))
	a0 = aZ & (D + 1)
	a1 = *(*int32)(unsafe.Add(a, uint32(o+a0<<2)))
	if a1 == 0 {
		p = n
		goto c
	}
	E = a0
	V = a1
	W = 2
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == V&-2 {
		goto am
	}
an:
	a2 = (E + W) & aZ
	a3 = *(*int32)(unsafe.Add(a, uint32(o+a2<<2)))
	if a3 != 0 {
		E = a2
		V = a3
		W = W + 1
		goto al
	}
	p = n
	goto c
aa:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1<<2)+uint32(_consts[64])))
	aR = b2
	goto ab
ac:
	b7 = *(*int32)(unsafe.Add(a, uint32(d-8)))
	aS = b7 & -4
	goto ad
ae:
	X = 0
	goto m
af:
	C = aT
	goto ag
ah:
	aX = int32(1) << (uint(aW) % 32)
	goto ai
n:
	if uint32(a5) < 2 {
		p = n
		goto c
	}
	cw = *(*int64)(unsafe.Add(a, uint32(U+a4<<4)+8))
	bJ = cw
	goto l
aj:
	b9 = *(*int32)(unsafe.Add(a, uint32(U+D<<4)))
	if b9 == d {
		a4 = D
		a5 = T
		goto n
	}
	goto ak
am:
	ca = *(*int32)(unsafe.Add(a, uint32(U+E<<4)))
	if ca == d {
		a4 = E
		a5 = V
		goto n
	}
	goto an
z:
	a9 = a8
	goto A
C:
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	if e == l1 {
		h = F
		i = ab
		goto a
	}
	bi = 0
	if base.B2i32(l1 == bi)|base.B2i32(e == bi) != 0 {
		goto o
	}
	r = 0
	bj = e & -1048576
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk == r {
		goto ao
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e-8)))
	bl = cf & 3
ap:
	if bl != 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+4)))
	if ch&16 == 0 {
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(ci-8)))
	if 1 < uint64(bN) {
		bO = bN
		goto q
	}
	ah = 0
r:
	if ah == 0 {
		goto o
	}
	cA = *(*int64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	cn = Fn1423(m, l1, c+8)
	a = m.M
	b = m.StepsLeft
	if cn == 0 {
		goto I
	}
	cB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if cA == cB {
		h = F
		i = ab
		goto a
	}
o:
	cC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = co
	an = cC
	goto D
d:
	ah = t
	goto r
q:
	*(*int64)(unsafe.Add(a, uint32(c))) = bO
	t = 1
	goto d
p:
	if bk != 0 {
		goto aq
	}
	bm = bj + 32
ar:
	ac = *(*int32)(unsafe.Add(a, uint32(bm)))
	ck = *(*int32)(unsafe.Add(a, uint32(ac)+1724))
	if ck == 0 {
		goto as
	}
	s = *(*int32)(unsafe.Add(a, uint32(ac)+1720))
	bn = -2
	bo = e * -480352335
	if uint32(bo) <= 1 {
		goto at
	}
	G = bo & bn
au:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1712)))
	H = int32(uint32(G) >> (uint(bp) % 32))
	ad = *(*int32)(unsafe.Add(a, uint32(s+H<<2)))
	if ad == 0 {
		t = r
		goto d
	}
	bq = 32 - bp
	if s != 0 {
		goto av
	}
	br = 0
aw:
	ae = s + br<<2
	if G == ad&-2 {
		goto ax
	}
ay:
	bs = -1
	bt = int32(int64(bs<<(uint(bq)%32)) ^ int64(bs))
	bu = bt & (H + 1)
	bv = *(*int32)(unsafe.Add(a, uint32(s+bu<<2)))
	if bv == 0 {
		t = r
		goto d
	}
	I = bu
	af = bv
	ag = 2
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == af&-2 {
		goto aA
	}
aB:
	bw = (I + ag) & bt
	bx = *(*int32)(unsafe.Add(a, uint32(s+bw<<2)))
	if bx != 0 {
		I = bw
		af = bx
		ag = ag + 1
		goto az
	}
	t = r
	goto d
ao:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd<<2)+uint32(_consts[64])))
	bl = ce
	goto ap
aq:
	cj = *(*int32)(unsafe.Add(a, uint32(e-8)))
	bm = cj & -4
	goto ar
as:
	ah = 0
	goto r
at:
	G = bn
	goto au
av:
	br = int32(1) << (uint(bq) % 32)
	goto aw
s:
	if uint32(bz) < 2 {
		t = r
		goto d
	}
	cz = *(*int64)(unsafe.Add(a, uint32(ae+by<<4)+8))
	bO = cz
	goto q
ax:
	cl = *(*int32)(unsafe.Add(a, uint32(ae+H<<4)))
	if cl == e {
		by = H
		bz = ad
		goto s
	}
	goto ay
aA:
	cm = *(*int32)(unsafe.Add(a, uint32(ae+I<<4)))
	if cm == e {
		by = I
		bz = af
		goto s
	}
	goto aB
E:
	bA = int32(1) << (uint(32-base.I32_wrap_i64(an)&255) % 32)
	goto F
G:
	bE = h + 4
	goto H
}
func Fn5304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ax, d, u, r, O, P, ay, s, o, e, Q, R, v, S, az int32
	var aA, p, c, T, l, U, aB, aC, V, w, x, y, W, aD, aE, aF int32
	var aG, aH, aI, X, aJ, Y, aK, g, aL, aM, aN, aO, Z, aa, aP, ab int32
	var ac, z, h, aQ, aR, A, aS, aT, aU, ad, ae, aV, B, aW, aX, aY int32
	var af, t, aZ, ag, C, ah, D, ai, E, aj, a0, ak, al, am, an, f int32
	var a1, j, a2, a3, a4, a5, a6, a7, a8, ao, a9, ba, bb, bc, bd, F int32
	var be, bf, bg, bh, bi, ap, aq, G, bj, bk, H, ar, bl, i, bm, as int32
	var at, q, bn, I, k, J, bo, bp, au, av, bq, br, bs, bt, bu, bv int32
	var K, L int32
	var bw, N, aw int64
	_, _, _, _, _, _ = aL, aM, aN, aZ, a9, be
	n = 0
	ax = m.G0
	d = ax - 32
	m.G0 = d
	if l1 < n {
		goto j
	}
	u = 8
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch r - 3 {
	case 0:
		s = u
		o = n
		goto c
	default:
	case 2:
		goto k
	case 3:
		goto l
	}
	s = u
	o = l1
c:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	m.StepsLeft = b - 1
	e = Fn11186(m, l0, 8637760, s, 4, 25454032)
	a = m.M
	b = m.StepsLeft
	Q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	if e != 0 {
		goto m
	}
	ap = R
	aq = Q
	G = n
n:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+796))
	if bk == 0 {
		L = G
		goto e
	}
	H = d + 20
	ar = 0
	bl = m.G0
	i = bl - 16
	m.G0 = i
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	as = *(*int32)(unsafe.Add(a, uint32(bm)+88))
	at = *(*int32)(unsafe.Add(a, uint32(as)+248))
	*(*int32)(unsafe.Add(a, uint32(as)+248)) = ar
	if at == ar {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+1100))
	if 1 < bn {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+160))
	*(*int32)(unsafe.Add(a, uint32(q)+160)) = I + 1
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(k)+84))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1304)))
	if bo != 0 {
		K = I
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)+1100))
	if bp == 4 {
		K = I
		goto g
	}
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+1304)) = uint8(au)
	av = 12
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k + av
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = at
	bq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(k)+88))
	m.StepsLeft = b - 1
	Fn5501(m, br, k, i+av)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+1304)) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(q)+160))
	K = bv - au
g:
	*(*int32)(unsafe.Add(a, uint32(q)+160)) = K
f:
	m.G0 = i + 16
	L = G
e:
	m.G0 = d + 32
	m.StepsLeft = b
	return L
j:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
	L = n
	goto e
l:
	s = 12
	o = n
	goto c
k:
	O = *(*int32)(unsafe.Add(a, _consts[49]))
	P = l1 + O - 1
	ay = base.I32_rem_u_s(P, O)
	s = u
	o = P - ay
	goto c
m:
	v = e + 40
	*(*int64)(unsafe.Add(a, uint32(v))) = -541165879296
	S = 24
	*(*int64)(unsafe.Add(a, uint32(e+S))) = base.I64_extend_i32_u(l1)
	az = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -532575944704
	p = 2
	N = *(*int64)(unsafe.Add(a, uint32(d+S)))
	*(*int64)(unsafe.Add(a, uint32(e+32))) = N
	if uint64(N) < 18446743571198377984 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(N)&-1048576)))
	if c == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if T != e {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(p) < uint32(l) {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+196))
	V = aC + l
	if uint32(V) < uint32(p) {
		goto d
	}
	w = 3
	x = V
p:
	if uint32(p) < uint32(l) {
		goto q
	}
	y = l
r:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = y
	if uint32(w) < uint32(x) {
		goto s
	}
	W = w
t:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = W - y
u:
	*(*int64)(unsafe.Add(a, uint32(e+16))) = bw
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = base.I64_extend_i32_u(aI&-8 | r)
	*(*int64)(unsafe.Add(a, uint32(v))) = aw | -541165879296
	if aw&7 == 6 {
		goto v
	}
w:
	X = 0
	if base.B2i32(o == X)|(base.B2i32(int32(1)<<(uint(r)%32)&162 == X)|base.B2i32(7 < uint32(r))) != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = aJ & -1048576
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aK != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	aL = 48
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	aN = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g)+48)), base.Ui32(o)))
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(aO) < uint32(Z) {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(aa)+968))
	if aP != 0 {
		goto a
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if ac == -1 {
		goto x
	}
	z = ac
y:
	if uint32(ab) < uint32(z) {
		goto a
	}
	h = aa + 832
	aQ = 5
	aR = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aR+172)))
	aS = *(*int32)(unsafe.Add(a, uint32(A)+112))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+968))
	if aT != 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+2349)) = uint16(ad)
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2348)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(h)+2351)) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(h)+2340)) = base.I64_extend_i32_u(ab) | base.I64_extend_i32_u(z)<<32
	if aU == ae {
		goto z
	}
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2316)) = uint8(bb)
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if bc != 99 {
		goto a
	}
A:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+3196)), uint32(aQ))
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(bd)+68))
	be = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(F)+1260)), base.Ui32(int32(2))))
	bf = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(F)+1276)), uint32(bf))
	m.StepsLeft = b - 1
	Fn7353(m, F)
	a = m.M
	b = m.StepsLeft
a:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = bi
	aq = bg
	G = bh
	goto n
B:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto u
d:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aD != 1 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if aE != 0 {
		goto b
	}
	if T != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = e
	aG = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(aG) < uint32(aH) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
	goto b
o:
	U = 3
	if uint32(U) < uint32(l) {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+196))
	w = U
	x = aB + l
	goto p
q:
	y = p
	goto r
s:
	W = x
	goto t
C:
	m.StepsLeft = b - 1
	aF = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto B
	}
	goto D
v:
	*(*int32)(unsafe.Add(a, uint32(e+52))) = az
	*(*int32)(unsafe.Add(a, uint32(e+48))) = aA
	goto w
x:
	z = Z
	goto y
z:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(aV)+68))
	if B != A {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)+112))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+968))
	if aX&-2 == 2 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)+112))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(aY)+3668)) = uint8(af)
	t = *(*int32)(unsafe.Add(a, uint32(B)+112))
	aZ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(t)+4020)), base.Ui32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(t)+944))
	if ag == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(t)+940))
	ah = ag << 2
	D = ah - 4
	ai = 28
	if D&ai != ai {
		goto E
	}
	an = C
F:
	if uint32(D) < 28 {
		goto i
	}
	f = an
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(a1)+2316)) = uint8(j)
	a2 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*uint8)(unsafe.Add(a, uint32(a2)+2316)) = uint8(j)
	a3 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*uint8)(unsafe.Add(a, uint32(a3)+2316)) = uint8(j)
	a4 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*uint8)(unsafe.Add(a, uint32(a4)+2316)) = uint8(j)
	a5 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*uint8)(unsafe.Add(a, uint32(a5)+2316)) = uint8(j)
	a6 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*uint8)(unsafe.Add(a, uint32(a6)+2316)) = uint8(j)
	a7 = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*uint8)(unsafe.Add(a, uint32(a7)+2316)) = uint8(j)
	a8 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*uint8)(unsafe.Add(a, uint32(a8)+2316)) = uint8(j)
	ao = f + 32
	if ao != C+ah {
		f = ao
		goto G
	}
i:
	a9 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(t)+4020)), base.Ui32(int32(1))))
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if ba == 99 {
		goto A
	}
	goto a
h:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
E:
	E = C
	aj = 0 - (int32(uint32(D)>>2)+1)&7
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(a0)+2316)) = uint8(ak)
	al = E + 4
	am = aj + ak
	if am != 0 {
		E = al
		aj = am
		goto H
	}
	an = al
	goto F
}
func Fn5324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, b, q, K, L, r, h, N, O, P, f, s, Q, t, R, S int32
	var T, U, V, W, d, i, X, u, Y, v, w, Z, aa, x, y, ab int32
	var ac, g, e, ad, ae, af, z, j, ag, A, ah, B, ai, C, k, D int32
	var aj, ak, l, al, n, E, o, am, p, F, an, ao, ap, G, H, aq int32
	var ar, as, at int32
	var I int64
	J = m.G0
	b = J - 32
	m.G0 = b
	q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(L+56)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	if I&-4294967296 == -498216206336 {
		goto e
	}
	A = r
f:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if ah&1 != 0 {
		goto g
	}
	m.StepsLeft = c - 1
	ao = Fn1950(m, l0, b+28, l2, 2, b+16)
	a = m.M
	c = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ao != 0 {
		goto h
	}
	G = 0
i:
	H = G
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	m.G0 = b + 32
	m.StepsLeft = c
	return H
e:
	h = base.I32_wrap_i64(I)
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 25488168 {
		j = h
		goto c
	}
	f = h
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if Q&48 != 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if R != 25437567 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+672))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if T == V {
		goto n
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if W != 0 {
		g = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d == 0 {
		g = d
		goto a
	}
	i = d & -1048576
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if X != 0 {
		g = d
		goto a
	}
	u = i - -64
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(d)>>6)&16380-256)))))
	v = int32(uint32(d) >> 3)
	if int32(uint32(Y)>>(uint(v)%32))&1 != 0 {
		g = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+32))
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+8))))
	if Z != 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aa == 1 {
		g = d
		goto a
	}
	x = 1
	y = v&131071 + x
	ab = 0
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(y)>>3)&32764-256)))))
	if int32(uint32(ac)>>(uint(y)%32))&x == ab {
		g = d
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, d)
	a = m.M
	c = m.StepsLeft
	g = d
a:
	e = g
b:
	if e != 0 {
		goto p
	}
q:
	if e == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == 25488168 {
		goto s
	}
	z = 0
t:
	j = z
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = ag
	goto f
l:
	e = f
	goto b
m:
	e = f
	goto b
n:
	e = f
	goto b
o:
	m.StepsLeft = c - 1
	Fn3537(m, d)
	a = m.M
	c = m.StepsLeft
	e = d
	goto b
p:
	if f != e {
		f = e
		goto k
	}
	goto q
r:
	j = 0
	goto c
s:
	z = e
	goto t
g:
	B = 0
	ai = m.G0
	C = 16
	k = ai - C
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	D = 1
	m.StepsLeft = c - 1
	aj = Fn6547(m, l0, D, 681, D, B)
	a = m.M
	c = m.StepsLeft
	m.G0 = k + C
	if aj != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if ak < 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	l = l0 + 1104
	al = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if l == al {
		goto u
	}
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	o = l0 + 1128
	am = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if o == am {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
d:
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = an
	goto j
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = n + 3936
	E = *(*int32)(unsafe.Add(a, uint32(n)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = E
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+3940)) = l
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = p + 3816
	F = *(*int32)(unsafe.Add(a, uint32(p)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = F
	*(*int32)(unsafe.Add(a, uint32(F))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+3820)) = o
	goto x
h:
	G = ap
	goto i
}
func Fn5493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, D, d, f, E, e, g, F, n, o, i, G, p, q, H int32
	var r, s, j, I, t, u, k, h, v, l, J, K, w, x, L, N int32
	var O, P, y, z, Q, R, A, S, T, U, V, B int32
	var W int64
	C = m.G0
	c = C - 32
	m.G0 = c
	m.StepsLeft = b - 1
	D = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	d = Fn6707(m, l0, l2, D, c+16)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f&512 == 0 {
		l = d
		goto b
	}
	if f&2048 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f&64 != 0 {
		goto f
	}
	e = E
g:
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f&1024 != 0 {
		goto h
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	r = (H + 208) & 255
	if uint32(g) < 2 {
		h = r
		goto a
	}
	s = r
	j = e + 2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	t = s*10 + (I+208)&255
	u = j + 2
	if uint32(u) < uint32(e+g<<1) {
		s = t
		j = u
		goto i
	}
	k = t
j:
	if k < 0 {
		l = d
		goto b
	}
	h = k
a:
	v = 1
	l = h<<(uint(v)%32) | v
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 48
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = W | -498216206336
	w = c + 24
	x = c + 12
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	y = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if y == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Q = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, w, x, l3)
	a = m.M
	b = m.StepsLeft
	A = Q
k:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	B = A
l:
	m.G0 = c + 32
	m.StepsLeft = b
	return B
d:
	B = 0
	goto l
e:
	h = int32(uint32(f) >> 16)
	goto a
f:
	e = d + 8
	goto g
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	n = (F - 48) & 255
	if uint32(g) < 2 {
		h = n
		goto a
	}
	o = n
	i = e + 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	p = o*10 + (G-48)&255
	q = i + 1
	if uint32(q) < uint32(e+g) {
		o = p
		i = q
		goto m
	}
	k = p
	goto j
c:
	m.StepsLeft = b - 1
	R = Fn6978(m, l0, l1, w, x, l3)
	a = m.M
	b = m.StepsLeft
	A = R
	goto k
}
func Fn5649(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, aa, ab, t, ac, ad, ae, af, ag, ah, ai, u, aj, v, w int32
	var x, ak, al, y, am, z, A, i, j, an, e, ao, B, k, C, D int32
	var E, l, ap, aq, F, ar, as, G, at, au, av, aw, H, n, ax, ay int32
	var az, I, d, h, aA, aB, J, aC, aD, aE, aF, aG, aH, aI, K, aJ int32
	var L, N, O, aK, aL, P, aM, Q, R, o, p, aN, f, aO, S, q int32
	var T, U, V, r, aP, aQ, W, aR, aS, X, aT, aU, aV, aW, Y, s int32
	var aX, aY, aZ, Z, a0, a1, a2, a3 int32
	_, _ = ax, aX
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto a
	}
	g = c & -1048576
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if aa == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c-8)))
	t = ab & -4
f:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)+8))))
	if ad != 0 {
		goto g
	}
	u = g - -64
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(c)>>6)&16380-256)))))
	v = int32(uint32(c) >> 3)
	if int32(uint32(aj)>>(uint(v)%32))&1 != 0 {
		goto a
	}
	w = 1
	x = v&131071 + w
	ak = 0
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(x)>>3)&32764-256)))))
	if int32(uint32(al)>>(uint(x)%32))&w == ak {
		goto a
	}
	y = 7
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	z = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[22])))
	if uint32(y) <= uint32(z) {
		goto h
	}
	A = z
i:
	i = c | A
	j = 0
	an = m.G0
	e = an - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(j)
	ao = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ao+172)))
	if B != 0 {
		goto j
	}
	E = j
k:
	l = i & -1048576
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if ap == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i&-8-8)))
	F = aq & -4
m:
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if as != 1 {
		goto n
	}
	H = E
o:
	if H == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n == 0 {
		goto c
	}
	ax = 8
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	az = ay - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(az))
c:
	m.G0 = e + 16
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto b
	}
	h = d & -1048576
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if aA == 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d-8)))
	J = aB & -4
q:
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC)+8))))
	if aD != 0 {
		goto r
	}
	K = h - -64
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(d)>>6)&16380-256)))))
	L = int32(uint32(d) >> 3)
	if int32(uint32(aJ)>>(uint(L)%32))&1 != 0 {
		goto b
	}
	N = 1
	O = L&131071 + N
	aK = 0
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(O)>>3)&32764-256)))))
	if int32(uint32(aL)>>(uint(O)%32))&N == aK {
		goto b
	}
	P = 7
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[22])))
	if uint32(P) <= uint32(Q) {
		goto s
	}
	R = Q
t:
	o = d | R
	p = 0
	aN = m.G0
	f = aN - 16
	m.G0 = f
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(p)
	aO = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aO+172)))
	if S != 0 {
		goto u
	}
	V = p
v:
	r = o & -1048576
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if aP == 0 {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o&-8-8)))
	W = aQ & -4
x:
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if aS != 1 {
		goto y
	}
	Y = V
z:
	if Y == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if s == 0 {
		goto d
	}
	aX = 8
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+8))))
	aZ = aY - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+8)), uint32(aZ))
d:
	m.G0 = f + 16
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b
	return base.B2i32(a0 == a1) & base.B2i32(a2 == a3)
e:
	t = g + 32
	goto f
g:
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(ae)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[22])))
	m.StepsLeft = b - 1
	Fn3508(m, ag, c, ai)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	A = y
	goto i
j:
	k = *(*int32)(unsafe.Add(a, uint32(B)+76))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	if k != 0 {
		goto A
	}
B:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(D)
	E = D
	goto k
A:
	C = 0
	m.StepsLeft = b - 1
	Fn1154(m, k, 8495374, C, e+8, 31, C)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	I = 0
	m.StepsLeft = b - 1
	Fn10874(m, I, I)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	F = l + 32
	goto m
n:
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	at = *(*int32)(unsafe.Add(a, uint32(G)+3444))
	if at == 0 {
		goto C
	}
	au = *(*int32)(unsafe.Add(a, uint32(G)+3440))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	m.StepsLeft = b - 1
	Fn3524(m, av, i)
	a = m.M
	b = m.StepsLeft
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	H = aw
	goto o
p:
	J = h + 32
	goto q
r:
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(aE)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH<<2)+uint32(_consts[22])))
	m.StepsLeft = b - 1
	Fn3508(m, aG, d, aI)
	a = m.M
	b = m.StepsLeft
	goto b
s:
	R = P
	goto t
u:
	q = *(*int32)(unsafe.Add(a, uint32(S)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	if q != 0 {
		goto D
	}
E:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(U)
	V = U
	goto v
D:
	T = 0
	m.StepsLeft = b - 1
	Fn1154(m, q, 8495374, T, f+8, 31, T)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	Z = 0
	m.StepsLeft = b - 1
	Fn10874(m, Z, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	W = r + 32
	goto x
y:
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(X)+3444))
	if aT == 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(X)+3440))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.StepsLeft = b - 1
	Fn3524(m, aV, o)
	a = m.M
	b = m.StepsLeft
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	Y = aW
	goto z
}
func Fn5835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, i, g, p, j, e, f, q, r, h, k, l, n, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, d, F, G, H, I int32
	var J int64
	o = m.G0
	c = o - 32
	m.G0 = c
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = c + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	if l1 == 1 {
		goto d
	}
	e = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	J = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(J)
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	f = c + 16
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	k = 25494368
	if uint32(h) < uint32(k) {
		goto e
	}
	l = k
f:
	if uint32(h) < 25494080 {
		goto g
	}
	n = l
h:
	s = base.I32_div_s(h-n, int32(24))
	switch s {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	case 10:
		goto s
	case 11:
		goto t
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599507
	base.Wasm_trap_unreachable()
	for {
	}
a:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	m.G0 = c + 32
	m.StepsLeft = b
	return d
b:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	d = 1
	goto a
t:
	m.StepsLeft = b - 1
	E = Fn5845(m, l0, e, f)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto b
	}
	d = 0
	goto a
s:
	m.StepsLeft = b - 1
	D = Fn5844(m, l0, e, f)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto b
	}
	d = 0
	goto a
r:
	m.StepsLeft = b - 1
	C = Fn5844(m, l0, e, f)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto b
	}
	d = 0
	goto a
q:
	m.StepsLeft = b - 1
	B = Fn5843(m, l0, e, f)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto b
	}
	d = 0
	goto a
p:
	m.StepsLeft = b - 1
	A = Fn5842(m, l0, e, f)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto b
	}
	d = 0
	goto a
o:
	m.StepsLeft = b - 1
	z = Fn5841(m, l0, e, f)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		goto b
	}
	d = 0
	goto a
n:
	m.StepsLeft = b - 1
	y = Fn5840(m, l0, e, f)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto b
	}
	d = 0
	goto a
m:
	m.StepsLeft = b - 1
	x = Fn5840(m, l0, e, f)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto b
	}
	d = 0
	goto a
l:
	m.StepsLeft = b - 1
	w = Fn5839(m, l0, e, f)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto b
	}
	d = 0
	goto a
k:
	m.StepsLeft = b - 1
	v = Fn5838(m, l0, e, f)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto b
	}
	d = 0
	goto a
j:
	m.StepsLeft = b - 1
	u = Fn5837(m, l0, e, f)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto b
	}
	d = 0
	goto a
i:
	m.StepsLeft = b - 1
	t = Fn5836(m, l0, e, f)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto b
	}
	d = 0
	goto a
e:
	l = 25494080
	goto f
g:
	n = 25493792
	goto h
}
func Fn6028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, D, b, E, h, F, l, d, G, n, H, I, j, o, p, J int32
	var K, L, e, N, O, q, r, s, P, Q, t, R, S, u, v, w int32
	var x, T, U, y, V, i, W int32
	var z, A, X, Y, k, f, B, C, Z int64
	g = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h == g {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if F&8 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	l = Fn6706(m, l0, h)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l != 0 {
		goto a
	}
	x = g
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	m.G0 = b + 32
	m.StepsLeft = c
	return x
e:
	y = 0
	V = m.G0
	i = V - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	m.StepsLeft = c - 1
	W = Fn10873(m, 8584077, i)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = W
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+824)))
	if G == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(d)+816))
	Y = *(*int64)(unsafe.Add(a, uint32(d)+808))
	k = Y
	f = X
g:
	*(*int64)(unsafe.Add(a, uint32(d)+808)) = f
	B = k<<23 ^ k
	C = int64(uint64(f)>>26) ^ int64(uint64(B)>>17) ^ f ^ B
	*(*int64)(unsafe.Add(a, uint32(d)+816)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	J = *(*int32)(unsafe.Add(a, uint32(p)+944))
	if J == o {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)+940))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = L
	m.StepsLeft = c - 1
	e = Fn3396(m, l0, 38)
	a = m.M
	c = m.StepsLeft
	if e != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = j
	if j != 0 {
		goto j
	}
	q = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	r = l0 + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if e != 0 {
		goto l
	}
	u = s
	v = g
	w = r
m:
	*(*int32)(unsafe.Add(a, uint32(w))) = u
	x = v
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	goto a
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = b + 16
	m.StepsLeft = c - 1
	Fn943(m, n)
	a = m.M
	c = m.StepsLeft
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn943(m, n)
	a = m.M
	c = m.StepsLeft
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if z|A == 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+824)))
	if H != 0 {
		goto f
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+824)) = uint8(I)
	k = z
	f = A
	goto g
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(N))
	Z = C + f
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(Z)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	goto i
j:
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	q = O
	goto k
l:
	if l1 == -3 {
		goto n
	}
	m.StepsLeft = c - 1
	Q = Fn6029(m, l0, b+24)
	a = m.M
	c = m.StepsLeft
	t = Q
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = R
	v = t
	w = S
	goto m
n:
	m.StepsLeft = c - 1
	Fn3403(m, l0, e)
	a = m.M
	c = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = P
	goto o
}
func Fn6031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, ag, b, ah, u, A, d, ai, B, l, aj, ak, al, am, C, an int32
	var D, ao, ap, aq, ar, as, at, E, F, G, H, h, au, av, aw, ax int32
	var ay, az, aA, p, aB, aC, aD, I, f, v, aE, J, aF, aG, K, n int32
	var aH, aI, L, aJ, N, aK, aL, aM, O, q, i, e, aN, aO, aP, P int32
	var w, r, Q, R, S, x, y, aQ, T, aR, aS, aT, U, V, aU, aV int32
	var g, W, X, s, aW, aX, aY, Y, aZ, a0, a1, a2, Z, a3, a4, a5 int32
	var z, aa, a6, a7, a8, a9, o, ba, ab, bb, ac, bc, bd, be, t, j int32
	var bf, ad, ae, af int32
	_ = ai
	k = 0
	ag = m.G0
	b = ag - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25954168
	ah = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 343597383688
	u = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 | A
	d = b + 12
	ai = 8623555
	B = b + 16
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if aj == A {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ar-l) <= 6 {
		goto i
	}
	E = l
j:
	F = E + 7
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	if uint32(l) <= uint32(F) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	switch bf - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
c:
	m.G0 = b + 128
	m.StepsLeft = c
	return j
d:
	if p == 0 {
		j = k
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)+32))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	if aD == 1 {
		goto n
	}
	I = aB
o:
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	if f != 0 {
		goto p
	}
q:
	W = b + 16
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aW == 1 {
		goto r
	}
	if s == X {
		goto s
	}
	Z = s
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a4 = 41
	*(*uint16)(unsafe.Add(a, uint32(a3+Z<<1))) = uint16(a4)
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if aa == z {
		goto v
	}
	if 1073741823 <= uint32(z-aa) {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bc == 1 {
		goto x
	}
	m.StepsLeft = c - 1
	be = Fn5138(m, b+12, ac, 0)
	a = m.M
	c = m.StepsLeft
	t = be
e:
	if t == 0 {
		j = k
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(t) | -489626271744
	j = 1
	goto a
h:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ak) < uint32(l+7) {
		goto y
	}
	C = l
z:
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = C + an
	ao = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(D)+3)) = ao
	ap = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq + 7
	p = 1
	goto d
y:
	m.StepsLeft = c - 1
	al = Fn1105(m, B, 7)
	a = m.M
	c = m.StepsLeft
	if al != 0 {
		am = *(*int32)(unsafe.Add(a, uint32(d)+16))
		C = am
		goto z
	}
	p = 0
	goto d
i:
	m.StepsLeft = c - 1
	as = Fn1106(m, B, 7)
	a = m.M
	c = m.StepsLeft
	if as != 0 {
		at = *(*int32)(unsafe.Add(a, uint32(d)+16))
		E = at
		goto j
	}
	p = 0
	goto d
k:
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if G != 0 {
		goto A
	}
	H = 2
B:
	h = l<<1 + H
	au = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(au)
	av = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(av)
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(ay)
	az = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(az)
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(aA)
	p = 1
	goto d
A:
	H = G
	goto B
n:
	I = l1
	goto o
p:
	v = b + 16
	aE = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if aE != 1 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J&1024 != 0 {
		goto C
	}
	m.StepsLeft = c - 1
	aL = Fn5134(m, d)
	a = m.M
	c = m.StepsLeft
	if aL != 0 {
		goto f
	}
	g = 0
b:
	if g == 0 {
		j = k
		goto a
	}
	goto q
f:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if O&64 != 0 {
		goto D
	}
	q = aM
E:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if O&1024 != 0 {
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aR) < uint32(e+i) {
		goto G
	}
	U = i
H:
	V = e << 1
	if V != 0 {
		goto I
	}
J:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aV + e
K:
	g = 1
	goto b
C:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(aG) < uint32(K+n) {
		goto L
	}
	L = K
M:
	if n != 0 {
		goto N
	}
O:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aK + n
	g = 1
	goto b
L:
	m.StepsLeft = c - 1
	aH = Fn1105(m, v, n)
	a = m.M
	c = m.StepsLeft
	if aH != 0 {
		aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
		L = aI
		goto M
	}
	g = 0
	goto b
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J&64 != 0 {
		goto P
	}
	N = aF
Q:
	base.MemoryCopy(m, aJ+L, N, n)
	goto O
P:
	N = f + 8
	goto Q
D:
	q = f + 8
	goto E
R:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aN-i) < uint32(e) {
		goto S
	}
	P = i
T:
	w = P + e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	if uint32(w) < uint32(i) {
		goto R
	}
	if q != 0 {
		goto U
	}
	r = 1
V:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q != 0 {
		goto W
	}
	R = 2
X:
	S = i<<1 + R
	if uint32(e) <= 15 {
		goto Y
	}
	m.StepsLeft = c - 1
	Fn315(m, r, e, S, w-i)
	a = m.M
	c = m.StepsLeft
	g = 1
	goto b
S:
	m.StepsLeft = c - 1
	aO = Fn1106(m, v, e)
	a = m.M
	c = m.StepsLeft
	if aO != 0 {
		aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
		P = aP
		goto T
	}
	g = 0
	goto b
U:
	r = q
	goto V
W:
	R = Q
	goto X
Y:
	if e == 0 {
		goto Z
	}
	x = S
	y = r
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(aQ)
	T = y + 1
	if uint32(T) < uint32(r+e) {
		x = x + 2
		y = T
		goto aa
	}
	goto K
Z:
	g = 1
	goto b
G:
	m.StepsLeft = c - 1
	aS = Fn1106(m, v, e)
	a = m.M
	c = m.StepsLeft
	if aS != 0 {
		aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
		U = aT
		goto H
	}
	g = 0
	goto b
I:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, aU+U<<1, q, V)
	goto J
r:
	if s == X {
		goto ab
	}
	Y = s
ac:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a0 = 41
	*(*uint8)(unsafe.Add(a, uint32(Y+aZ))) = uint8(a0)
	goto u
ab:
	m.StepsLeft = c - 1
	aX = Fn1105(m, W, 1)
	a = m.M
	c = m.StepsLeft
	if aX == 0 {
		j = k
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Y = aY
	goto ac
s:
	m.StepsLeft = c - 1
	a1 = Fn1106(m, W, 1)
	a = m.M
	c = m.StepsLeft
	if a1 == 0 {
		j = k
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Z = a2
	goto t
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[36])))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+448))
	t = a9
	goto e
w:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+160))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(o)+160)) = ba + ab
	m.StepsLeft = c - 1
	Fn11038(m, o, 129, 0, ab)
	a = m.M
	c = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(o)+160))
	*(*int32)(unsafe.Add(a, uint32(o)+160)) = bb - 1
	j = k
	goto a
x:
	m.StepsLeft = c - 1
	bd = Fn5137(m, b+12, ac, 0)
	a = m.M
	c = m.StepsLeft
	t = bd
	goto e
g:
	m.StepsLeft = c - 1
	Fn1062(m, af)
	a = m.M
	c = m.StepsLeft
	goto c
m:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ae == u {
		goto c
	}
	af = ae
	goto g
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad != u {
		af = ad
		goto g
	}
	goto c
	goto c
}
func Fn6368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, A, o, p, q, B, ab, r, C, j, ac, h, s, D, ad int32
	var ae, af, E, ag, e, ah, F, G, i, ai, t, g, u, aj, ak, H int32
	var I, al, am, an, ao, ap, aq, v, J, K, ar, d, as, L, w, N int32
	var at, k, O, P, au, Q, R, S, T, U, av, aw, ax, V, W, X int32
	var ay, l, az, aA, Y, Z, aB, aC, n, aD, aE, aF, x, aG, aH, y int32
	var aI, aJ, aa, aK, aL, z int32
	var aM, aN int64
	f = m.G0
	c = f + -64
	m.G0 = c
	A = l2 + 16
	if l1 != 0 {
		goto f
	}
	o = 8637704
g:
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(o)+4)))
	if aM<<32 != -489626271744 {
		goto h
	}
	if l1 == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = B
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + -28
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 24
	r = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if r&1 != 0 {
		goto j
	}
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ac
	h = int32(uint32(r) >> 1)
	if 194 <= uint32(r) {
		goto k
	}
l:
	K = f + -8
	ar = m.G0
	d = ar - 16
	m.G0 = d
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	if as != 0 {
		k = 9
		goto a
	}
	L = 1
	if uint32(h) <= uint32(L) {
		goto m
	}
	w = h
n:
	N = (0-w)&7 + w
	if 103 < uint32(N) {
		k = 25
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N)>>3))+uint32(_consts[72]))))
	k = at
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	O = *(*int32)(unsafe.Add(a, _consts[73]))
	if O != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	ay = Fn6082(m, l0, k, 0)
	a = m.M
	b = m.StepsLeft
	l = ay
p:
	if l != 0 {
		goto q
	}
	Z = 0
r:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+796))
	if aC != 0 {
		goto s
	}
t:
	m.G0 = d + 16
	n = Z
u:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f + -40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aF
	x = 0
	if n == x {
		y = x
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	aH = Fn6369(m, l0, aG, h, n)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		y = x
		goto b
	}
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aN | -498216206336
	y = 1
b:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	aa = y
v:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	z = aa
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return z
i:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = A
	goto g
h:
	p = 0
	m.StepsLeft = b - 1
	q = Fn6416(m, l0, 1, o, 25355324)
	a = m.M
	b = m.StepsLeft
	if q == p {
		z = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	Fn11038(m, l0, 53, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	z = p
	goto c
j:
	C = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 611, C, 1)
	a = m.M
	b = m.StepsLeft
	aa = C
	goto v
k:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0
	s = f + -4
	m.StepsLeft = b - 1
	Fn5282(m, f+-40, l0, h, 8637760)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+796))
	if af != 0 {
		goto w
	}
x:
	J = 0
	if D == J {
		n = J
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = D
	goto l
w:
	E = 0
	ag = m.G0
	e = ag - 16
	m.G0 = e
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	F = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	G = *(*int32)(unsafe.Add(a, uint32(F)+248))
	*(*int32)(unsafe.Add(a, uint32(F)+248)) = E
	if G == E {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if 1 < ai {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+160))
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = t + 1
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+84))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1304)))
	if aj != 0 {
		v = t
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+1100))
	if ak == 4 {
		v = t
		goto e
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+1304)) = uint8(H)
	I = 12
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g + I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al
	am = *(*int32)(unsafe.Add(a, uint32(g)+88))
	m.StepsLeft = b - 1
	Fn5501(m, am, g, e+I)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+1304)) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(i)+160))
	v = aq - H
e:
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = v
d:
	m.G0 = e + 16
	goto x
m:
	w = L
	goto n
o:
	P = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Q = 4
	m.StepsLeft = b - 1
	R = Fn5881(m, l0, 25493816, au, O, Q, P)
	a = m.M
	b = m.StepsLeft
	S = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	if R != 0 {
		goto y
	}
	V = P
	W = T
	X = S
z:
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	l = V
	goto p
y:
	U = 0
	m.StepsLeft = b - 1
	av = Fn1633(m, l0, (k+2)&255, U, d+12, U)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = av
	W = ax
	X = aw
	goto z
q:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	aA = Fn5318(m, l, l0, az, 0, h, 1)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		goto A
	}
	Y = 0
B:
	Z = Y
	goto r
A:
	Y = l
	goto B
s:
	m.StepsLeft = b - 1
	Fn5496(m, d)
	a = m.M
	b = m.StepsLeft
	goto t
}
func Fn6544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, e, u, v, I, J, K, L, c, N, O, w, P, Q, x int32
	var g, p, y, k, l, R, S, z, T, q, U, V, W, X, Y, d int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, A, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, B, at, C, au, D, av, aw, ax, ay, f, az int32
	var E, aA, aB, F, h, r, G, n, o, aC, aD, H, aE, s, aF, aG int32
	var aH, aI int32
	var t, aJ, aK int64
	i = 0
	j = m.G0
	e = j + -64
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+55)) = i
	t = 0
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = i
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l3
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint8)(unsafe.Add(a, uint32(e)+58)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = l2
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = aJ
	if u != 0 {
		goto c
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	L = Fn6541(m, l0, l3, 2, j+-56, K)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto e
	}
f:
	f = j + -56
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+50)))
	if az&4 == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if E == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+50)))
	aB = aA & 251
	*(*uint8)(unsafe.Add(a, uint32(f)+50)) = uint8(aB)
a:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = F
	h = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = F
	if h != 0 {
		goto g
	}
h:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if aF&1 != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	m.G0 = e - -64
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = u
	J = v | 4
	*(*uint8)(unsafe.Add(a, uint32(e)+58)) = uint8(J)
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = aK
	goto d
e:
	c = l0 + 4
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N != 0 {
		goto k
	}
l:
	d = j + -56
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if Z == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if O&4 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if w == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	Q = P & 251
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(Q)
b:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
	if g != 0 {
		goto n
	}
o:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if U&1 != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(Y)
	goto l
n:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y != 0 {
		goto r
	}
	q = p
s:
	if g+12 != q {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto o
r:
	k = p
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	if l != 0 {
		goto w
	}
x:
	z = k + 4
	if uint32(z) < uint32(p+y<<2) {
		k = z
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	q = T
	goto s
w:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+28)))
	if R&1 != 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto z
t:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto u
p:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	X = W & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(X)
	goto q
m:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	A = ah & 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	aj = A | ai&254
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(aj)
	if A != 0 {
		goto A
	}
B:
	am = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ap
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+48)))
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	B = ar&-2 | as&1
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(B)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	C = B&-3 | at&2
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(C)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	D = au & 4
	av = D | C&251
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(av)
	if D != 0 {
		goto C
	}
D:
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(ay)
	goto f
A:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	al = ak & 254
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(al)
	goto B
C:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	ax = aw & 251
	*(*uint8)(unsafe.Add(a, uint32(d)+50)) = uint8(ax)
	goto D
g:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if G != 0 {
		goto E
	}
	s = r
F:
	if h+12 != s {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto h
E:
	n = r
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	if o != 0 {
		goto J
	}
K:
	H = n + 4
	if uint32(H) < uint32(r+G<<2) {
		n = H
		goto I
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	s = aE
	goto F
J:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	if aC&1 != 0 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto M
G:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto H
i:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	aI = aH & 254
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(aI)
	goto j
}
func Fn6594(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, au, av, aw, ax, ay, az, c, aA, v, aB, aC, aD, aE, I, g int32
	var J, aF, aG, aH, aI, K, aJ, w, aK, L, aL, N, aM, aN, aO, O int32
	var P, aP, aQ, Q, aR, R, d, x, S, e, aS, h, aT, i, y, T int32
	var U, V, W, aU, f, aV, aW, aX, X, aY, aZ, Y, a0, z, a1, a2 int32
	var Z, a3, a4, a5, A, a6, a7, aa, a8, a9, ba, bb, bc, bd, j, be int32
	var bf, ab, B, C, ac, D, bg, bh, bi, E, bj, bk, k, bl, bm, ad int32
	var bn, l, ae, bo, af, bp, bq, br, ag, ah, bs, ai, n, aj, ak, bt int32
	var al, bu, bv, bw, o, am, an, F, bx, ao, ap, by, bz, p, q, G int32
	var r, s, bA, t, H, u, aq, bB, ar, bC, as, bD, bE, bF, bG int32
	_, _, _ = aM, a4, bA
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at != 2 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if au != 1 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	switch av {
	case 0, 7:
		goto q
	default:
	}
b:
	c = l0 + 40
	aA = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch aA - 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if aw == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if uint32(ay) <= uint32(ax) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4946(m, l0+120)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = az
	m.StepsLeft = b
	return
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if R != 1 {
		A = R
		goto i
	}
	d = l0 + 44
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if int32(1)<<(uint(x)%32)&395 != 0 {
		goto u
	}
	S = 0
v:
	if S == 0 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	switch Y - 1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		A = Y
	}
i:
	switch A {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+68))
	switch aH - 1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
c:
	goto h
j:
	m.StepsLeft = b - 1
	Fn4934(m, v)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, l0+44, aG)
	a = m.M
	b = m.StepsLeft
	goto a
r:
	v = l0 + 44
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if aB != 1 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch aC {
	case 0, 1:
		I = v
	default:
		goto j
	case 7:
		goto B
	}
C:
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn4934(m, v)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if aF == g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(g-4))) = 9
	goto a
B:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+120))
	I = aE + 20
	goto C
A:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aN != 0 {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if aO&1 == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if aP == 1 {
		goto D
	}
	Q = O
E:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aR)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto c
z:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aI != 8 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if aK == 1 {
		goto F
	}
	N = K
G:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	m.StepsLeft = b - 1
	aM = Fn7120(m, l0+44, N, w)
	a = m.M
	b = m.StepsLeft
	goto h
F:
	if w != 0 {
		goto H
	}
	L = 0
I:
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = L
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	N = aL
	goto G
H:
	L = w | 1
	goto I
D:
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = P
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = aQ
	goto E
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+53)) = uint8(bG)
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bF
	m.StepsLeft = b - 1
	Fn6591(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
g:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if bD != 0 {
		goto k
	}
	goto e
J:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bd != 2 {
		goto k
	}
	j = l0 + 44
	be = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	switch be {
	case 0, 7:
		goto K
	default:
	}
	ab = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ac = C & 3
	if 2 <= uint32(ac) {
		goto L
	}
	E = C & -4
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	if bj&1 != 0 {
		goto M
	}
	k = E
N:
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if bl&1 != 0 {
		goto O
	}
	ad = k
P:
	bn = *(*int32)(unsafe.Add(a, uint32(ad+32)))
	l = bn
l:
	ae = *(*int32)(unsafe.Add(a, uint32(B-16)))
	if ae&2 != 0 {
		goto Q
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ae&256 != 0 {
		goto R
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o = *(*int32)(unsafe.Add(a, uint32(bw&-4)+24))
	am = *(*int32)(unsafe.Add(a, uint32(o)+28))
	an = am + o
	if an != 0 {
		goto S
	}
	F = 4
T:
	bx = *(*int32)(unsafe.Add(a, uint32(o)+32))
	ao = bx - am
	ap = int32(uint32(ao) >> 3)
	if uint32(ao) < 8 {
		u = 0
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	p = af - bz
	q = 0
	G = ap
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(uint32(G-q)>>1) + q
	s = *(*int32)(unsafe.Add(a, uint32(F+r<<3)))
	if s == p {
		goto V
	}
	bA = base.B2i32(uint32(p) < uint32(s))
	if uint32(p) < uint32(s) {
		goto W
	}
	t = G
X:
	if uint32(p) < uint32(s) {
		goto Y
	}
	H = r + 1
Z:
	if t != H {
		q = H
		G = t
		goto U
	}
	u = t
m:
	if uint32(ap) <= uint32(u) {
		goto aa
	}
	aq = F + u<<3
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if ar != 0 {
		goto ac
	}
	as = 0
ad:
	*(*int32)(unsafe.Add(a, uint32(ab))) = bB&268435455 + as
ae:
	m.StepsLeft = b
	return
f:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	switch bc - 3 {
	case 0, 5:
		goto e
	default:
		goto J
	}
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if a6 != 0 {
		goto g
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if a7&1 == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	if a8 == 1 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 0
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(ba)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aa
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bb
	goto f
u:
	S = base.B2i32(uint32(x) <= 8)
	goto v
w:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aS&15 == 1 {
		goto ah
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aV == 0 {
		goto n
	}
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aW)
n:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = aX & 15
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	switch X - 3 {
	case 0, 5:
		goto ai
	default:
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
ai:
	goto t
ah:
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 7 < uint32(h) {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	i = aT - e
	if int32(1)<<(uint(h)%32)&147 != 0 {
		goto p
	}
	if h == 2 {
		goto aj
	}
	if h != 6 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(e-4)))
	switch y - 7 {
	case 0, 3, 4:
		goto ak
	default:
	case 2:
		goto p
	}
	T = i - 12
	if uint32(y) < 13 {
		f = T
		goto d
	}
	U = -1
	V = y << 5
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[74]))))
	aU = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[75])))
	f = T - (base.I32_popcnt(int32(int64(U<<(uint(W<<1)%32))^int64(U))&aU&357913941)+W)<<2
d:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = base.I64_extend_i32_u(f) | 4294967296
	goto n
aj:
	f = i - 12
	goto d
o:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8600828
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	f = i - 16
	goto d
p:
	f = i - 16
	goto d
x:
	if x != 8 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	if a1 == 1 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 2
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	a4 = Fn7120(m, d, a3, z)
	a = m.M
	b = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	A = a5
	goto i
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != 0 {
		goto an
	}
	Z = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(a2)+36)) = Z
	goto am
an:
	Z = z | 1
	goto ao
af:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(a9)+36)) = aa
	goto ag
K:
	m.StepsLeft = b - 1
	Fn4940(m, l0+120, j)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bf
	m.StepsLeft = b
	return
aa:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if ac == 3 {
		goto ap
	}
	D = C & -4
	bg = 0
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if bh&1 == bg {
		l = D
		goto l
	}
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	l = bi & -8
	goto l
M:
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	k = bk & -8
	goto N
O:
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	ad = bm & -8
	goto P
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(B-44)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bo
	goto ae
R:
	bp = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+112))
	ag = *(*int32)(unsafe.Add(a, uint32(br)+776))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+152))
	bs = *(*int32)(unsafe.Add(a, uint32(ag)+148))
	ai = 20
	n = bs + ah*ai - ai
	aj = ah + 1
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = aj - 1
	if ak == 0 {
		goto ar
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	al = n - 20
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bu+bv != af {
		n = al
		aj = ak
		goto aq
	}
	aq = al + 24
	goto ab
ar:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598208
	base.Wasm_trap_unreachable()
	for {
	}
S:
	F = an
	goto T
V:
	u = r
	goto m
W:
	t = r
	goto X
Y:
	H = q
	goto Z
ac:
	bC = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	as = bC + 33
	goto ad
}
func Fn6696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, aj, u, ak, al, am, an, ao, ap, J, K, v, L, l, N int32
	var aq, n, ar, h, w, O, P, as, f, Q, i, j, R, S, T, at int32
	var au, U, x, av, aw, ax, V, W, X, Y, ay, Z, az, aA, aB, r int32
	var aC, aD, aE, aa, ab, y, aF, z, aG, aH, d, ac, aI, A, o, aJ int32
	var ad, aK, aL, aM, aN, aO, aP, B, aQ, aR, aS, ae, aT, aU, aV, aW int32
	var aX, aY, aZ, af, a0, a1, a2, a3, a4, a5, a6, a7, a8, ag, a9, C int32
	var ah, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, p, bn int32
	var k, g, s, bo, D, bp, bq, br, bs, bt, bu, bv, bw, bx, by, E int32
	var F, bz, q, bA, bB, t, bC, bD, bE, bF, G, H, I, ai int32
	e = m.G0
	c = e + -64
	m.G0 = c
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(aj+56)))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+780))
	if ak == 0 {
		goto o
	}
	ai = 1
p:
	m.G0 = c - -64
	m.StepsLeft = b
	return ai
o:
	al = *(*int32)(unsafe.Add(a, uint32(u)+656))
	if al != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	am = Fn6632(m, l0, l1, 82, 1)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+56)))
	J = ap
s:
	K = *(*int32)(unsafe.Add(a, uint32(J)+660))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	v = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -44
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	if K == 0 {
		goto t
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	N = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 1
	aq = 25515016
	n = e + -32
	ar = m.G0
	h = ar - 16
	m.G0 = h
	w = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if O == N {
		goto u
	}
	f = O
v:
	switch f {
	case 0, 9, 10, 11:
		goto w
	case 1:
		goto x
	case 2, 3, 4:
		i = 0
		j = f
		goto a
	case 5, 6, 7:
		goto y
	default:
	case 13, 14, 15:
		goto z
	case 17, 18, 19:
		goto A
	case 21, 22, 23:
		goto B
	case 25, 26, 27:
		Q = f
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	ai = I
	goto p
q:
	J = u
	goto s
r:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -44
	G = an
	H = l0 + 12
	I = 0
	goto d
t:
	G = L
	H = v
	I = 0
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	if y == 0 {
		t = l
		goto e
	}
	z = e + -48
	aG = 25515040
	aH = m.G0
	d = aH - 48
	m.G0 = d
	ac = 1
	aI = *(*int32)(unsafe.Add(a, _consts[76]))
	if aI == 0 {
		C = ac
		goto h
	}
	A = d + 44
	o = aG
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aJ
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ad
	m.StepsLeft = b - 1
	aK = Fn1091(m, l0, d+12, A)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		goto E
	}
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
G:
	C = 0
h:
	m.G0 = d + 48
	if C == 0 {
		t = l
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah != 0 {
		goto H
	}
I:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(bk+56)))
	p = bm + 780
	bn = m.G0
	k = bn - 16
	m.G0 = k
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	if g == 0 {
		goto c
	}
	s = g & -1048576
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if bo != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)+32))
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+8))))
	if bp == 0 {
		goto c
	}
	bq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(bq)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if br == 1 {
		goto J
	}
K:
	bw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	by = *(*int32)(unsafe.Add(a, uint32(bx<<2)+uint32(_consts[22])))
	m.StepsLeft = b - 1
	Fn3508(m, bw, g, by)
	a = m.M
	b = m.StepsLeft
c:
	E = *(*int32)(unsafe.Add(a, uint32(e+-32)))
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	if E == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(E&-1048576)))
	if F == 0 {
		goto i
	}
	if g != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	m.StepsLeft = b - 1
	Fn1422(m, F, F+128, k+8, 20)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = k + 16
	t = 1
e:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	G = bF
	H = bE
	I = t
	goto d
a:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[77]))
	if S == R {
		x = R
		goto j
	}
	T = 0
	at = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if at == T {
		x = T
		goto j
	}
	au = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if au&128 != 0 {
		goto N
	}
	U = 1
O:
	x = U
j:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aw = *(*int32)(unsafe.Add(a, uint32(e+-36)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	V = Fn5881(m, l0, aq, av, aw, i, ax)
	a = m.M
	b = m.StepsLeft
	W = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = V
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	if V != 0 {
		goto P
	}
	aa = X
	ab = W
	y = l
Q:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	m.G0 = h + 16
	goto C
y:
	i = 2
	j = f
	goto a
g:
	i = 16
	j = Q
	goto a
u:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if 16 < uint32(P) {
		Q = 25
		goto g
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[26]))))
	f = as
	goto v
B:
	i = 12
	j = f
	goto a
A:
	i = 8
	j = f
	goto a
x:
	i = 7
	j = f
	goto a
z:
	i = 6
	j = f
	goto a
w:
	i = 4
	j = f
	goto a
N:
	U = 2
	goto O
P:
	Y = 1
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if ay != 0 {
		r = Y
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[77]))
	if Z == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if az == 0 {
		goto k
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if aA&16 == 0 {
		r = Y
		goto f
	}
k:
	if w == 0 {
		goto R
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	r = aB & 1
f:
	m.StepsLeft = b - 1
	aC = Fn1633(m, l0, (j+x)&255, r, h+12, w)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aa = aE
	ab = aD
	y = aC
	goto Q
R:
	r = 0
	goto f
S:
	C = ac
	goto h
l:
	ag = o + 20
	a9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a9 != 0 {
		o = ag
		goto D
	}
	goto S
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a2
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(af) | -498216206336
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(o+14))))
	m.StepsLeft = b - 1
	a4 = Fn6838(m, l0, z, A, d+24, a3&64511)
	a = m.M
	b = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	if a4 != 0 {
		goto l
	}
	goto G
E:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+45)))
	if aR == 0 {
		goto U
	}
V:
	if aP&-33554432 != -1610612736 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[36])))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+184))
	if B != aX {
		goto m
	}
n:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	goto l
m:
	m.StepsLeft = b - 1
	af = Fn1092(m, l0, o, A)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto T
	}
	goto F
U:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ae = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[36])))
	aT = *(*int32)(unsafe.Add(a, uint32(ae)+1832))
	if B == aT {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+1900))
	if B == aU {
		goto n
	}
	goto V
H:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + 48
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[80])))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e + -12
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bd | 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(ah) | -489626271744
	be = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = be
	m.StepsLeft = b - 1
	bf = Fn6838(m, l0, z, e+-4, e+-24, 2)
	a = m.M
	b = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	if bf == 0 {
		t = l
		goto e
	}
	goto I
J:
	bs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+68))
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu+172)))
	if bt != bv {
		goto c
	}
	goto K
i:
	if g == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if bA != 1 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(q)+156))
	if p == bB {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1413(m, q+128, k+12)
	a = m.M
	b = m.StepsLeft
	goto b
L:
	bz = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if bz != 0 {
		goto b
	}
	goto M
W:
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = 0
	goto b
}
func Fn6698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, aj, u, ak, al, am, an, ao, ap, J, K, v, L, l, N int32
	var aq, n, ar, h, w, O, P, as, f, Q, i, j, R, S, T, at int32
	var au, U, x, av, aw, ax, V, W, X, Y, ay, Z, az, aA, aB, r int32
	var aC, aD, aE, aa, ab, y, aF, z, aG, aH, d, ac, aI, A, o, aJ int32
	var ad, aK, aL, aM, aN, aO, aP, B, aQ, aR, aS, ae, aT, aU, aV, aW int32
	var aX, aY, aZ, af, a0, a1, a2, a3, a4, a5, a6, a7, a8, ag, a9, C int32
	var ah, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, p, bn int32
	var k, g, s, bo, D, bp, bq, br, bs, bt, bu, bv, bw, bx, by, E int32
	var F, bz, q, bA, bB, t, bC, bD, bE, bF, G, H, I, ai int32
	e = m.G0
	c = e + -64
	m.G0 = c
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(aj+56)))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+784))
	if ak == 0 {
		goto o
	}
	ai = 1
p:
	m.G0 = c - -64
	m.StepsLeft = b
	return ai
o:
	al = *(*int32)(unsafe.Add(a, uint32(u)+656))
	if al != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	am = Fn6632(m, l0, l1, 82, 1)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+56)))
	J = ap
s:
	K = *(*int32)(unsafe.Add(a, uint32(J)+660))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	v = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -44
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	if K == 0 {
		goto t
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	N = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 1
	aq = 25515080
	n = e + -32
	ar = m.G0
	h = ar - 16
	m.G0 = h
	w = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if O == N {
		goto u
	}
	f = O
v:
	switch f {
	case 0, 9, 10, 11:
		goto w
	case 1:
		goto x
	case 2, 3, 4:
		i = 0
		j = f
		goto a
	case 5, 6, 7:
		goto y
	default:
	case 13, 14, 15:
		goto z
	case 17, 18, 19:
		goto A
	case 21, 22, 23:
		goto B
	case 25, 26, 27:
		Q = f
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	ai = I
	goto p
q:
	J = u
	goto s
r:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -44
	G = an
	H = l0 + 12
	I = 0
	goto d
t:
	G = L
	H = v
	I = 0
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	if y == 0 {
		t = l
		goto e
	}
	z = e + -48
	aG = 25515104
	aH = m.G0
	d = aH - 48
	m.G0 = d
	ac = 1
	aI = *(*int32)(unsafe.Add(a, _consts[81]))
	if aI == 0 {
		C = ac
		goto h
	}
	A = d + 44
	o = aG
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aJ
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ad
	m.StepsLeft = b - 1
	aK = Fn1091(m, l0, d+12, A)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		goto E
	}
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
G:
	C = 0
h:
	m.G0 = d + 48
	if C == 0 {
		t = l
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah != 0 {
		goto H
	}
I:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(bk+56)))
	p = bm + 784
	bn = m.G0
	k = bn - 16
	m.G0 = k
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	if g == 0 {
		goto c
	}
	s = g & -1048576
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if bo != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)+32))
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+8))))
	if bp == 0 {
		goto c
	}
	bq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(bq)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if br == 1 {
		goto J
	}
K:
	bw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	by = *(*int32)(unsafe.Add(a, uint32(bx<<2)+uint32(_consts[22])))
	m.StepsLeft = b - 1
	Fn3508(m, bw, g, by)
	a = m.M
	b = m.StepsLeft
c:
	E = *(*int32)(unsafe.Add(a, uint32(e+-32)))
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	if E == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(E&-1048576)))
	if F == 0 {
		goto i
	}
	if g != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	m.StepsLeft = b - 1
	Fn1422(m, F, F+128, k+8, 20)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = k + 16
	t = 1
e:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	G = bF
	H = bE
	I = t
	goto d
a:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[82]))
	if S == R {
		x = R
		goto j
	}
	T = 0
	at = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if at == T {
		x = T
		goto j
	}
	au = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if au&128 != 0 {
		goto N
	}
	U = 1
O:
	x = U
j:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aw = *(*int32)(unsafe.Add(a, uint32(e+-36)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	V = Fn5881(m, l0, aq, av, aw, i, ax)
	a = m.M
	b = m.StepsLeft
	W = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = V
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	if V != 0 {
		goto P
	}
	aa = X
	ab = W
	y = l
Q:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	m.G0 = h + 16
	goto C
y:
	i = 2
	j = f
	goto a
g:
	i = 16
	j = Q
	goto a
u:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if 16 < uint32(P) {
		Q = 25
		goto g
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[26]))))
	f = as
	goto v
B:
	i = 12
	j = f
	goto a
A:
	i = 8
	j = f
	goto a
x:
	i = 7
	j = f
	goto a
z:
	i = 6
	j = f
	goto a
w:
	i = 4
	j = f
	goto a
N:
	U = 2
	goto O
P:
	Y = 1
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if ay != 0 {
		r = Y
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[82]))
	if Z == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if az == 0 {
		goto k
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if aA&16 == 0 {
		r = Y
		goto f
	}
k:
	if w == 0 {
		goto R
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	r = aB & 1
f:
	m.StepsLeft = b - 1
	aC = Fn1633(m, l0, (j+x)&255, r, h+12, w)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aa = aE
	ab = aD
	y = aC
	goto Q
R:
	r = 0
	goto f
S:
	C = ac
	goto h
l:
	ag = o + 20
	a9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a9 != 0 {
		o = ag
		goto D
	}
	goto S
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a2
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(af) | -498216206336
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(o+14))))
	m.StepsLeft = b - 1
	a4 = Fn6838(m, l0, z, A, d+24, a3&64511)
	a = m.M
	b = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	if a4 != 0 {
		goto l
	}
	goto G
E:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+45)))
	if aR == 0 {
		goto U
	}
V:
	if aP&-33554432 != -1610612736 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[36])))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+184))
	if B != aX {
		goto m
	}
n:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	goto l
m:
	m.StepsLeft = b - 1
	af = Fn1092(m, l0, o, A)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto T
	}
	goto F
U:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ae = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[36])))
	aT = *(*int32)(unsafe.Add(a, uint32(ae)+1832))
	if B == aT {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+1900))
	if B == aU {
		goto n
	}
	goto V
H:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + 48
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[80])))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e + -12
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bd | 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(ah) | -489626271744
	be = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = be
	m.StepsLeft = b - 1
	bf = Fn6838(m, l0, z, e+-4, e+-24, 2)
	a = m.M
	b = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	if bf == 0 {
		t = l
		goto e
	}
	goto I
J:
	bs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+68))
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu+172)))
	if bt != bv {
		goto c
	}
	goto K
i:
	if g == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if bA != 1 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(q)+156))
	if p == bB {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1413(m, q+128, k+12)
	a = m.M
	b = m.StepsLeft
	goto b
L:
	bz = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if bz != 0 {
		goto b
	}
	goto M
W:
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = 0
	goto b
}
func Fn6761(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, n, Y, o, Z, aa, h, ab, ac, y, ad, ae, z, e, A int32
	var d, af, f, B, ag, g, C, D, i, E, j, p, F, G, q, ah int32
	var H, I, J, K, r, k, s, ai, L, N, O, P, Q, aj, ak, R int32
	var al, am, S, an, t, ao, ap, aq, ar, u, v, w, x, as, T, at int32
	var U, au, av, aw, ax, l int32
	var V, ay, W int64
	X = m.G0
	c = X - 48
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	if Y&64 != 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(n+32)))
	au = *(*int32)(unsafe.Add(a, uint32(U)+52))
	if au != 0 {
		l = U
		goto b
	}
	m.StepsLeft = b - 1
	av = Fn6760(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto c
	}
	l = 0
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return l
h:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+32)))
	l = ax
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	h = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+792))
	*(*int32)(unsafe.Add(a, uint32(h)+792)) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = h
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ac
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if ad&8 != 0 {
		goto i
	}
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 12
	u = ae
	v = l0 + 24
	w = 0
d:
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	x = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = o
	if o != 0 {
		goto k
	}
	T = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = T
	if x != 0 {
		goto m
	}
n:
	if w != 0 {
		goto c
	}
	l = 0
	goto b
o:
	z = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	e = base.I32_wrap_i64(V)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	if e == 0 {
		goto p
	}
	d = c + 32
	af = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	f = af
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if B != 0 {
		f = B
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+396))
	if ag == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+392))
	C = -2
	D = e * -480352335
	if uint32(D) <= 1 {
		goto r
	}
	i = D & C
s:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+384)))
	j = int32(uint32(i) >> (uint(E) % 32))
	p = *(*int32)(unsafe.Add(a, uint32(g+j<<2)))
	if p == 0 {
		goto a
	}
	F = 32 - E
	if g != 0 {
		goto t
	}
	G = 0
u:
	q = g + G<<2
	if i == p&-2 {
		goto v
	}
w:
	H = -1
	I = int32(int64(H<<(uint(F)%32)) ^ int64(H))
	J = I & (j + 1)
	K = *(*int32)(unsafe.Add(a, uint32(g+J<<2)))
	if K == 0 {
		goto a
	}
	r = 2
	k = J
	s = K
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == s&-2 {
		goto y
	}
z:
	L = (r + k) & I
	N = *(*int32)(unsafe.Add(a, uint32(g+L<<2)))
	if N != 0 {
		r = r + 1
		k = L
		s = N
		goto x
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
A:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ak == 0 {
		goto h
	}
	W = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = W
	R = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	al = *(*int32)(unsafe.Add(a, uint32(R)+376))
	am = *(*int32)(unsafe.Add(a, uint32(R)+372))
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	m.StepsLeft = b - 1
	S = Fn3242(m, al, l0, am+8, c, l1)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(an+32)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(t)+41)))
	if ao&236 != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)+44))
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = ap | 16384
e:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = ar
	v = aq
	w = S
	goto d
i:
	V = *(*int64)(unsafe.Add(a, uint32(y+48)))
	if V&-4294967296 == -489626271744 {
		goto o
	}
	goto j
p:
	u = A
	v = z
	w = 0
	goto d
r:
	i = C
	goto s
t:
	G = int32(1) << (uint(F) % 32)
	goto u
f:
	if uint32(P) < 2 {
		goto a
	}
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+9)) = uint16(Q)
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(Q)
	ay = *(*int64)(unsafe.Add(a, uint32(q+O*12)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = ay
	goto A
v:
	ah = *(*int32)(unsafe.Add(a, uint32(q+j*12)))
	if ah == e {
		O = j
		P = p
		goto f
	}
	goto w
y:
	ai = *(*int32)(unsafe.Add(a, uint32(q+k*12)))
	if ai == e {
		O = k
		P = s
		goto f
	}
	goto z
k:
	as = *(*int32)(unsafe.Add(a, uint32(o)+4))
	T = as
	goto l
m:
	at = *(*int32)(unsafe.Add(a, uint32(x)+792))
	*(*int32)(unsafe.Add(a, uint32(x)+792)) = at - 1
	goto n
}
func Fn6787(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, V, b, W, o, p, h, q, w, x, X, Y, d, y, i, e int32
	var z, Z, f, A, B, j, C, k, r, D, E, s, aa, F, G, H int32
	var I, t, l, u, ab, J, K, L, N, O, ac, ad, P, Q, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, R, ap, aq, ar, as, at, au int32
	var n, av, aw int32
	var g, S, ax, T, ay, U int64
	v = 0
	V = m.G0
	b = V - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 48
	W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	o = 16
	p = b + o
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int64)(unsafe.Add(a, uint32(h+o)))
	q = base.I32_wrap_i64(g)
	w = q & 96
	if w != 0 {
		goto g
	}
	x = v
h:
	if base.B2i32(w == v)&base.B2i32(q&7 != 6)|x != 0 {
		goto a
	}
	if g&256 != 0 {
		goto d
	}
	if base.B2i32(g&32 == 0) == 0 {
		goto i
	}
	if g&64 == 0 {
		goto a
	}
	if g&8 == 0 {
		goto j
	}
	d = b + 20
	y = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	S = *(*int64)(unsafe.Add(a, uint32(h+48)))
	if S&-4294967296 == -489626271744 {
		goto k
	}
	i = 0
l:
	e = y
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if z != 0 {
		e = z
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+396))
	if Z == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+392))
	A = -2
	B = i * -480352335
	if uint32(B) <= 1 {
		goto n
	}
	j = B & A
o:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+384)))
	k = int32(uint32(j) >> (uint(C) % 32))
	r = *(*int32)(unsafe.Add(a, uint32(f+k<<2)))
	if r == 0 {
		goto b
	}
	D = 32 - C
	if f != 0 {
		goto p
	}
	E = 0
q:
	s = f + E<<2
	if j == r&-2 {
		goto r
	}
s:
	F = -1
	G = int32(int64(F<<(uint(D)%32)) ^ int64(F))
	H = G & (k + 1)
	I = *(*int32)(unsafe.Add(a, uint32(f+H<<2)))
	if I == 0 {
		goto b
	}
	t = 2
	l = H
	u = I
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if j == u&-2 {
		goto u
	}
v:
	J = (t + l) & G
	K = *(*int32)(unsafe.Add(a, uint32(f+J<<2)))
	if K != 0 {
		t = t + 1
		l = J
		u = K
		goto t
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
w:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if ad == 0 {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(y)+376))
	ae = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	if uint32(ae) <= uint32(P) {
		goto y
	}
	af = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+P*36)+1)))
	if ag&128 == 0 {
		goto a
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[36])))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+1480))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	m.StepsLeft = c - 1
	ak = Fn6849(m, l0, l1, p, b+20)
	a = m.M
	c = m.StepsLeft
	if ak != 0 {
		goto a
	}
	n = 0
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	m.G0 = b + 32
	m.StepsLeft = c
	return n
a:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int64)(unsafe.Add(a, uint32(al+16)))
	if T&16384 == 0 {
		goto z
	}
	U = T
A:
	if U&8192 != 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[36])))
	at = *(*int32)(unsafe.Add(a, uint32(as)+1212))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	m.StepsLeft = c - 1
	au = Fn6849(m, l0, l1, p, b+20)
	a = m.M
	c = m.StepsLeft
	if au != 0 {
		goto e
	}
	n = 0
	goto c
g:
	x = q & o
	goto h
y:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8620896
	base.Wasm_trap_unreachable()
	for {
	}
i:
	X = *(*int32)(unsafe.Add(a, uint32(h+32)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+41)))
	if Y&128 != 0 {
		goto d
	}
	goto a
k:
	i = base.I32_wrap_i64(S)
	goto l
n:
	j = A
	goto o
p:
	E = int32(1) << (uint(D) % 32)
	goto q
f:
	if uint32(N) < 2 {
		goto b
	}
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+9)) = uint16(O)
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(O)
	ax = *(*int64)(unsafe.Add(a, uint32(s+L*12)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = ax
	goto w
r:
	aa = *(*int32)(unsafe.Add(a, uint32(s+k*12)))
	if aa == i {
		L = k
		N = r
		goto f
	}
	goto s
u:
	ab = *(*int32)(unsafe.Add(a, uint32(s+l*12)))
	if ab == i {
		L = l
		N = u
		goto f
	}
	goto v
e:
	n = 1
	goto c
z:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[36])))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+1004))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	R = 0
	m.StepsLeft = c - 1
	ap = Fn6849(m, l0, l1, p, b+20)
	a = m.M
	c = m.StepsLeft
	if ap == R {
		n = R
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int64)(unsafe.Add(a, uint32(aq+16)))
	U = ay
	goto A
}
func Fn6818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, b, B, g, e, n, o, p, q, C, i, D, r, E, F, s int32
	var G, t, h, u, v, H, f, I, d, w, x, j, y, k, J, z int32
	var K, l, L, N, O int32
	_ = N
	A = m.G0
	b = A - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	m.StepsLeft = c - 1
	Fn11121(m, b+213, 8406691, b+48, 10, 11)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	m.StepsLeft = c - 1
	Fn11121(m, b+202, 8406691, b+32, 10, 11)
	a = m.M
	c = m.StepsLeft
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if B == 1 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 213
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 202
	m.StepsLeft = c - 1
	Fn11038(m, O, 87, b+16, 1)
	a = m.M
	c = m.StepsLeft
d:
	m.G0 = b + 224
	m.StepsLeft = c
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	n = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = n + 7456
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e + 184
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 88
	o = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if o != 0 {
		goto e
	}
f:
	i = 1
a:
	D = *(*int32)(unsafe.Add(a, uint32(e+i<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if E != 0 {
		goto g
	}
	s = 8637602
h:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 202
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 213
	G = m.G0
	t = 16
	h = G - t
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	m.StepsLeft = c - 1
	Fn6544(m, b+88, b+60, 0, 87, h+12)
	a = m.M
	c = m.StepsLeft
	m.G0 = h + t
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u != 0 {
		goto i
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if v != 0 {
		goto k
	}
l:
	f = b + 88
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	if I != 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if d == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3108(m, d+560)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn3108(m, d+280)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn3109(m, d)
	a = m.M
	c = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if w != d+152 {
		goto m
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x != d+12 {
		goto o
	}
p:
	m.StepsLeft = c - 1
	Fn1062(m, d)
	a = m.M
	c = m.StepsLeft
b:
	j = *(*int32)(unsafe.Add(a, uint32(f)+60))
	y = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if y != 0 {
		goto q
	}
	l = j
r:
	if l != 52 {
		goto s
	}
t:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if L != 0 {
		goto u
	}
v:
	goto d
e:
	p = 2
	q = *(*int32)(unsafe.Add(a, uint32(n)+568))
	if q == 0 {
		i = p
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+296))
	if C != q {
		i = p
		goto a
	}
	goto f
g:
	s = F
	goto h
i:
	m.StepsLeft = c - 1
	Fn1062(m, u)
	a = m.M
	c = m.StepsLeft
	goto j
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+196))
	m.StepsLeft = c - 1
	Fn3111(m, b+88, v, H)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	goto l
m:
	m.StepsLeft = c - 1
	Fn1062(m, w)
	a = m.M
	c = m.StepsLeft
	goto n
o:
	m.StepsLeft = c - 1
	Fn1062(m, x)
	a = m.M
	c = m.StepsLeft
	goto p
q:
	k = j
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	J = Fn3110(m, k)
	a = m.M
	c = m.StepsLeft
	z = 52
	if uint32(J+z) < uint32(j+y*52) {
		k = k + z
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+60))
	l = K
	goto r
s:
	m.StepsLeft = c - 1
	Fn1062(m, l)
	a = m.M
	c = m.StepsLeft
	goto t
u:
	m.StepsLeft = c - 1
	N = Fn3110(m, b+92)
	a = m.M
	c = m.StepsLeft
	goto v
}
func Fn6848(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, C, b, D, E, F, f, g, o, G, p, h, H, I, J, e int32
	var i, K, L, N, q, r, O, s, j, t, P, Q, R, u, S, T int32
	var U, V, W, v, w, X, Y, x, y, Z, aa, z, A, ab, ac, B int32
	var k, l, d int32
	n = 0
	C = m.G0
	b = C - 80
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == n {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if o == 0 {
		h = g
		goto b
	}
	m.StepsLeft = c - 1
	G = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if G == 0 {
		d = n
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if p != 0 {
		h = p
		goto b
	}
	d = 1
a:
	m.G0 = b + 80
	m.StepsLeft = c
	return d
e:
	d = 1
	goto a
b:
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if H == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if I == 0 {
		d = 1
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 | 1
	e = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25358704
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + 56
	i = 0
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = c - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, b+32, i)
	a = m.M
	c = m.StepsLeft
	if N != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25358724
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if B == e {
		d = i
		goto a
	}
	k = B
	l = i
c:
	m.StepsLeft = c - 1
	Fn1062(m, k)
	a = m.M
	c = m.StepsLeft
	d = l
	goto a
f:
	d = 1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	q = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O != 0 {
		goto h
	}
	x = r
	y = q
i:
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25358724
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	z = 1
	A = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if A != e {
		k = A
		l = z
		goto c
	}
	d = z
	goto a
h:
	s = 0
	j = s
	t = s
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(P+j)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	m.StepsLeft = c - 1
	R = Fn6849(m, l0, l1, b+16, b+7)
	a = m.M
	c = m.StepsLeft
	if R == 0 {
		goto d
	}
	u = t + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(u) < uint32(S) {
		j = j + 4
		t = u
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = Y
	y = X
	goto i
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25358724
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if w != e {
		k = w
		l = v
		goto c
	}
	d = v
	goto a
	goto d
}
func Fn6960(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, u, X, Y, Z, j, aa, v, w, x, y, ab, d, ac, ad int32
	var z, k, A, ae, l, af, B, ag, ah, C, ai, n, D, E, F, aj int32
	var e, ak, al, G, o, H, am, I, an, p, ao, ap, q, J, K, aq int32
	var f, ar, as, L, r, N, at, O, P, au, av, Q, aw, s, R, S int32
	var T, ax, g, ay, az, U, t, V, aA int32
	var h, W int64
	_, _, _, _ = ad, al, as, az
	i = m.G0
	b = i + -64
	m.G0 = b
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	W = int64(uint64(h+498216206336) >> 32)
	if 3 < uint64(W) {
		goto a
	}
	switch base.I32_wrap_i64(W) - 1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	u = base.I32_wrap_i64(h)
	if u == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	j = *(*int32)(unsafe.Add(a, uint32(Z)))
	if j == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	if v != 0 {
		goto e
	}
	x = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = 0
	ab = m.G0
	d = ab - 32
	m.G0 = d
	ac = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[85])), base.Ui32(y), base.Ui32(int32(1))))
	if ac == y {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	S = i + -16
	T = 0
	ax = m.G0
	g = ax - 32
	m.G0 = g
	ay = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[85])), base.Ui32(T), base.Ui32(int32(1))))
	if ay == T {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8617676
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b - -64
	m.StepsLeft = c
	return
b:
	O = base.I32_wrap_i64(h)
	P = O & -1048576
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if au == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(O-8)))
	Q = av & -4
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	if s == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != s {
		goto h
	}
	goto a
d:
	I = base.I32_wrap_i64(h)
	an = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if an != -1 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(I&-1048576)+32))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if ao == 1 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	if base.B2i32(q == 0)|base.B2i32(q == p) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	J = i + -32
	K = 0
	aq = m.G0
	f = aq - 32
	m.G0 = f
	ar = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[85])), base.Ui32(K), base.Ui32(int32(1))))
	if ar == K {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = base.I32_wrap_i64(h)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if af&8 != 0 {
		goto a
	}
	B = l & -1048576
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	if ag == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l-8)))
	C = ah & -4
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(ai)+84))
	if n == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	E = i + -48
	F = 0
	aj = m.G0
	e = aj - 32
	m.G0 = e
	ak = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[85])), base.Ui32(F), base.Ui32(int32(1))))
	if ak == F {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if j == w {
		goto a
	}
	x = w
	goto f
q:
	*(*int32)(unsafe.Add(a, _consts[2])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 1024
	m.StepsLeft = c - 1
	ad = Fn10906(m, d+16, 8532912, b)
	a = m.M
	c = m.StepsLeft
	z = 1023
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(z) <= uint32(k) {
		goto s
	}
	A = k
t:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[86]))) = uint8(ae)
	if 1024 <= uint32(k) {
		goto r
	}
	m.G0 = d + 32
	goto q
s:
	A = z
	goto t
n:
	C = B + 32
	goto o
u:
	*(*int32)(unsafe.Add(a, _consts[2])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 1024
	m.StepsLeft = c - 1
	al = Fn10906(m, e+16, 8532962, E)
	a = m.M
	c = m.StepsLeft
	G = 1023
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(G) <= uint32(o) {
		goto w
	}
	H = o
x:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[86]))) = uint8(am)
	if 1024 <= uint32(o) {
		goto v
	}
	m.G0 = e + 32
	goto u
w:
	H = G
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[2])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 1024
	m.StepsLeft = c - 1
	as = Fn10906(m, f+16, 8532962, J)
	a = m.M
	c = m.StepsLeft
	L = 1023
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(L) <= uint32(r) {
		goto A
	}
	N = r
B:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[86]))) = uint8(at)
	if 1024 <= uint32(r) {
		goto z
	}
	m.G0 = f + 32
	goto y
A:
	N = L
	goto B
k:
	Q = P + 32
	goto l
C:
	*(*int32)(unsafe.Add(a, _consts[2])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 1024
	m.StepsLeft = c - 1
	az = Fn10906(m, g+16, 8532962, S)
	a = m.M
	c = m.StepsLeft
	U = 1023
	t = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(U) <= uint32(t) {
		goto E
	}
	V = t
F:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[86]))) = uint8(aA)
	if 1024 <= uint32(t) {
		goto D
	}
	m.G0 = g + 32
	goto C
E:
	V = U
	goto F
}
func Fn6968(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var R, e, S, b, f, g, T, s, t, U, u, h, i, v, d, w int32
	var j, k, x, y, l, z, A, n, B, V, W, C, D, E, F, G int32
	var o, p, q, H, r, I, X, Y, J, K, L, N, Z int32
	var O, P, Q int64
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(R+48)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if S == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int64)(unsafe.Add(a, uint32(f+16)))
	g = base.I32_wrap_i64(O)
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	s = 192
	if T&s == s {
		goto e
	}
	t = 20
f:
	U = *(*int32)(unsafe.Add(a, uint32(g+t)))
	u = 5
	h = *(*int32)(unsafe.Add(a, uint32(f+32)))
	i = *(*int32)(unsafe.Add(a, uint32(f+40)))
	v = (base.I32_rotl((base.I32_rotl(U, u)^h)*-1640531527, u) ^ i&255) * -480352335
	if uint32(v) <= 1 {
		goto g
	}
	d = v & -2
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	j = int32(uint32(d) >> (uint(w) % 32))
	k = *(*int32)(unsafe.Add(a, uint32(b+j<<2)))
	if k == 0 {
		goto a
	}
	x = 32 - w
	y = int32(1) << (uint(x) % 32)
	if O&-4294967296 != -532575944704 {
		goto i
	}
	l = 0
j:
	if k&-2 != d {
		goto b
	}
	if b != 0 {
		goto k
	}
	z = 0
l:
	A = b + z<<2 + j<<3
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	P = *(*int64)(unsafe.Add(a, uint32(n+16)))
	if P&-4294967296 != -532575944704 {
		goto m
	}
	B = 0
n:
	if B != l {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n+32)))
	if V != h {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n+40))))
	if W == i&255 {
		L = k
		N = A
		goto d
	}
b:
	C = -1
	D = int32(int64(C<<(uint(x)%32)) ^ int64(C))
	E = D & (j + 1)
	F = *(*int32)(unsafe.Add(a, uint32(b+E<<2)))
	if F == 0 {
		goto a
	}
	G = 2
	o = G
	p = E
	q = F
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if q&-2 != d {
		goto c
	}
	H = b + y<<(uint(G)%32) + p<<3
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	Q = *(*int64)(unsafe.Add(a, uint32(r+16)))
	if Q&-4294967296 != -532575944704 {
		goto p
	}
	I = 0
q:
	if I != l {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(r+32)))
	if X != h {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r+40))))
	if Y == i&255 {
		L = q
		N = H
		goto d
	}
c:
	J = (p + o) & D
	K = *(*int32)(unsafe.Add(a, uint32(b+J<<2)))
	if K != 0 {
		o = o + 1
		p = J
		q = K
		goto o
	}
a:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8603598
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Z = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.StepsLeft = c
	return Z
e:
	t = 28
	goto f
g:
	d = -2
	goto h
i:
	l = g
	goto j
d:
	if 1 < uint32(L) {
		goto r
	}
	goto a
k:
	z = y
	goto l
m:
	B = base.I32_wrap_i64(P)
	goto n
p:
	I = base.I32_wrap_i64(Q)
	goto q
}
func Fn7034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var h, f, aj, r, s, ak, J, al, K, t, k, i, am, an, ao, ap int32
	var l, aq, L, u, ar, as, at, b, v, au, N, O, av, aw, P, ax int32
	var ay, az, aA, aB, aC, aD, aE, w, x, aF, g, aG, aH, j, aI, y int32
	var Q, aJ, z, aK, A, R, aL, B, S, T, aM, aN, C, aO, aP, aQ int32
	var c, D, E, aR, U, V, aS, aT, W, aU, aV, aW, aX, aY, aZ, a0 int32
	var n, X, a1, a2, Y, Z, a3, d, aa, a4, a5, ab, a6, ac, F, a7 int32
	var a8, a9, ba, ad, bb, bc, ae, bd, be, bf, bg, bh, bi, G, bj, bk int32
	var bl, bm, o, bn, bo, bp, bq, br, bs int32
	var bt, af, ag, bu, bv, p, bw, H, bx, q, by, I, bz, ah, ai int64
	_, _, _ = au, ax, a9
	h = m.G0
	f = h + -64
	m.G0 = f
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(aj+56)))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = r
	s = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = s
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = h + -28
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	bt = *(*int64)(unsafe.Add(a, uint32(al+48)))
	*(*uint32)(unsafe.Add(a, uint32(f)+32)) = uint32(bt)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	K = h + -40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = J
	af = *(*int64)(unsafe.Add(a, uint32(r+24)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -52
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	t = base.I32_wrap_i64(af)
	if af&-4294967296 != -523986010112 {
		goto g
	}
	k = 0
h:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	ag = *(*int64)(unsafe.Add(a, uint32(r+32)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = K
	i = h + -32
	if base.B2i32(ag&255 == 2)&base.B2i32(ag&-4294967296 != -523986010112) != 0 {
		goto a
	}
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(t+60))))
	if bu<<32 == -523986010112 {
		goto i
	}
j:
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(k+60))))
	if bv<<32 != -523986010112 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k+48)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ap&254 == 6 {
		goto a
	}
	l = 0
	aq = m.G0
	L = 16
	u = aq - L
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	m.StepsLeft = e - 1
	Fn6549(m, l0, 8484283, 1, l)
	a = m.M
	e = m.StepsLeft
	m.G0 = u + L
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if ar <= 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = l0 + 52
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h + -16
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aE
	w = h + -8
	x = 0
	aF = m.G0
	g = aF - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0 + 12
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aG
	m.StepsLeft = e - 1
	aH = Fn6741(m, l0, w)
	a = m.M
	e = m.StepsLeft
	if aH == x {
		C = x
		goto e
	}
	j = l0 + 1128
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if j == aI {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aJ
	z = l0 + 1104
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if z == aK {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if j == aL {
		goto p
	}
q:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = T
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if aM == T {
		C = 1
		goto e
	}
	m.StepsLeft = e - 1
	aN = Fn5615(m, l0)
	a = m.M
	e = m.StepsLeft
	C = aN
e:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	m.G0 = g + 16
	if C != 0 {
		goto r
	}
	X = l
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	o = X
b:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	m.G0 = f - -64
	m.StepsLeft = e
	return o
g:
	k = t
	goto h
a:
	Y = 0
	Z = h + -20
	a3 = m.G0
	d = a3 - 48
	m.G0 = d
	aa = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aa
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	ah = *(*int64)(unsafe.Add(a, uint32(a5+24)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	if ah&-4294967296 != -523986010112 {
		goto t
	}
	ab = Y
u:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ab
	a6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	ai = *(*int64)(unsafe.Add(a, uint32(a6+32)))
	if ai&-4294967296 == -523986010112 {
		goto v
	}
	ac = base.I32_wrap_i64(ai)
w:
	m.StepsLeft = e - 1
	F = Fn6963(m, l0, d+28, ac&255)
	a = m.M
	e = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a7
	if F == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0 + 52
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bf
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(F) | -498216206336
	m.StepsLeft = e - 1
	bg = Fn1963(m, l0, i, d+40)
	a = m.M
	e = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	G = bg
f:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	m.G0 = d + 48
	if G == 0 {
		o = Y
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	o = 1
	goto b
i:
	am = *(*int32)(unsafe.Add(a, uint32(t+48)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if an == 5 {
		goto a
	}
	goto j
k:
	as = 8637704
	at = m.G0
	b = at - 96
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	p = *(*int64)(unsafe.Add(a, uint32(v+16)))
	if base.I32_wrap_i64(p)&1 != 0 {
		goto c
	}
	if base.B2i32(p&8 == 0) == 0 {
		goto y
	}
	N = 32
	bw = *(*int64)(unsafe.Add(a, uint32(v+N)))
	O = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	av = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	H = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 56
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	bx = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	m.StepsLeft = e - 1
	ax = Fn5157(m, l0, b+N, 8637704, b+40, b+16, P)
	a = m.M
	e = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
c:
	m.G0 = b + 96
	o = l
	goto b
y:
	if p&16 != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(v+16))) = p&4294967278 | -541165879280
	m.StepsLeft = e - 1
	au = Fn1950(m, l0, i, as, 2, 25355320)
	a = m.M
	e = m.StepsLeft
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = y + 3816
	Q = *(*int32)(unsafe.Add(a, uint32(y)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = Q
	*(*int32)(unsafe.Add(a, uint32(Q))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+3820)) = j
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = A + 3936
	R = *(*int32)(unsafe.Add(a, uint32(A)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = R
	*(*int32)(unsafe.Add(a, uint32(R))) = z
	*(*int32)(unsafe.Add(a, uint32(A)+3940)) = z
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = B + 3816
	S = *(*int32)(unsafe.Add(a, uint32(B)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = S
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+3820)) = j
	goto q
r:
	aQ = m.G0
	c = aQ - 96
	m.G0 = c
	D = 1
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int64)(unsafe.Add(a, uint32(E+16)))
	if base.I32_wrap_i64(q)&D != 0 {
		n = D
		goto d
	}
	if base.B2i32(q&8 == 0) == 0 {
		goto z
	}
	U = 32
	by = *(*int64)(unsafe.Add(a, uint32(E+U)))
	V = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = by
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	I = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 60
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0 + 56
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aT
	bz = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bz
	m.StepsLeft = e - 1
	aU = Fn5157(m, l0, c+U, 8637704, c+40, c+16, W)
	a = m.M
	e = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	n = aU
d:
	m.G0 = c + 96
	X = n
	goto s
z:
	if q&16 != 0 {
		n = D
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(E+16))) = q&4294967278 | -541165879280
	m.StepsLeft = e - 1
	aR = Fn1950(m, l0, i, w, 2, 25355320)
	a = m.M
	e = m.StepsLeft
	n = aR
	goto d
t:
	ab = base.I32_wrap_i64(ah)
	goto u
v:
	ac = 3
	goto w
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if a8 <= 1 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0 + 52
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ba
	ad = d + 40
	m.StepsLeft = e - 1
	bb = Fn5187(m, l0, ad)
	a = m.M
	e = m.StepsLeft
	if bb != 0 {
		goto B
	}
	ae = 0
C:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	be = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	G = ae
	goto f
A:
	m.StepsLeft = e - 1
	a9 = Fn1981(m, l0, i, 8637704)
	a = m.M
	e = m.StepsLeft
	G = 0
	goto f
B:
	m.StepsLeft = e - 1
	bc = Fn1981(m, l0, i, ad)
	a = m.M
	e = m.StepsLeft
	ae = bc
	goto C
}
func Fn7054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, k, l, y, z, A, B, C, n, c, d, D, E, e, o, f int32
	var p, g, q, U, F, G, r, H, I, h, J, K, V, s, t, u int32
	var L, N, v, i, W, O, P, Q, R, j, S, T, w int32
	x = 1
	if l1 != x {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n == 4 {
		t = x
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c == 0 {
		e = n
		o = 0
		f = 1
		goto b
	}
	if 268435455 < uint32(c) {
		goto g
	}
	d = 1
	D = 3
	E = c << (uint(D) % 32)
	e = n
	o = d
	f = c<<(uint(d)%32) | base.B2i32(uint32(D) < uint32(d<<(uint(0-base.I32_clz(E-d))%32)-E))
b:
	m.StepsLeft = a - 1
	p = Fn1061(m, f<<2)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto h
	}
	if o == 0 {
		s = e
		goto c
	}
	g = e
	q = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(g))) = 0
	*(*int32)(unsafe.Add(b, uint32(q))) = U
	F = 4
	G = g + F
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	H = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	I = r + H<<2
	if uint32(G) < uint32(I) {
		g = G
		q = q + F
		goto i
	}
	if H == 0 {
		goto j
	}
	h = r
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(h))) = 0
	if J != 0 {
		goto l
	}
m:
	K = h + 4
	if uint32(K) < uint32(I) {
		h = K
		goto k
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = V
c:
	m.StepsLeft = a - 1
	Fn1062(m, s)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = p
n:
	w = 1
d:
	m.StepsLeft = a
	return w
a:
	m.StepsLeft = a - 1
	u = Fn1061(m, t<<2)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if L == 0 {
		goto e
	}
	N = 4
	v = u
	i = N
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
	*(*int32)(unsafe.Add(b, uint32(v))) = W
	O = 4
	P = i + O
	if uint32(P) < uint32(L<<2+N) {
		v = v + O
		i = P
		goto p
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if Q == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = R
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(j))) = 0
	if S != 0 {
		goto r
	}
s:
	T = j + 4
	if uint32(T) < uint32(R+Q<<2) {
		j = T
		goto q
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(b, uint32(l0))) = u
	goto n
f:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	l = k + l1
	if base.B2i32(uint32(l) < uint32(k))|base.B2i32(268435455 < uint32(l)) != 0 {
		w = 0
		goto d
	}
	y = 0
	z = 2
	A = (y - base.I32_clz(l<<(uint(z)%32)-1)) & 31
	if uint32(A) < uint32(z) {
		w = y
		goto d
	}
	B = int32(uint32(int32(1)<<(uint(A)%32)) >> 2)
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	if C != 4 {
		e = C
		o = k
		f = B
		goto b
	}
	t = B
	goto a
g:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return 0
j:
	s = r
	goto c
l:
	m.StepsLeft = a - 1
	Fn1062(m, J)
	b = m.M
	a = m.StepsLeft
	goto m
o:
	m.StepsLeft = a
	return 0
r:
	m.StepsLeft = a - 1
	Fn1062(m, S)
	b = m.M
	a = m.StepsLeft
	goto s
}
func Fn7080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, c, k, av, aw, ax, t, ay, C, u, D, E, F, h, G, H int32
	var l, I, az, aA, v, w, J, aB, x, K, L, N, f, i, e, O int32
	var P, n, Q, R, S, T, U, y, V, W, X, Y, Z, z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, o, p, q, r, s, al, am int32
	var g, an, A, ao, aC, j, aD, aE, aF, ap, aG, aq, B, ar, as, at int32
	var aH, d int32
	var aI int64
	au = m.G0
	c = au - 48
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == av {
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if h&192 == 64 {
		goto e
	}
	f = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == e {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	P = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	n = O & 127
	Q = base.I32_extend8_s(O)
	if 0 <= Q {
		goto g
	}
	if P == i {
		g = f
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	S = e + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	T = 7
	U = R & 127
	y = U<<(uint(T)%32) | n
	V = base.I32_extend8_s(R)
	if 0 <= V {
		goto h
	}
	if S == i {
		g = f
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	X = e + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = 14
	Z = W & 127
	z = Z<<(uint(Y)%32) | y
	aa = base.I32_extend8_s(W)
	if 0 <= aa {
		goto i
	}
	if X == i {
		g = f
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	ac = e + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = 21
	ae = ab & 127
	af = ae<<(uint(ad)%32) | z
	ag = base.I32_extend8_s(ab)
	if 0 <= ag {
		goto j
	}
	if ac == i {
		g = f
		goto b
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(e)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + 5
	if ah < 0 {
		g = f
		goto b
	}
	ai = ah & 255
	aj = 112
	ak = ai << 28
	if ai&aj != ak>>31&aj {
		g = f
		goto b
	}
	am = ak | af
k:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = am
	g = 1
b:
	an = g
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ao = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	j = an & base.B2i32(ao <= A) & base.B2i32(uint32(A) < uint32(aC))
	if j == ao {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(aH+A<<2))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(l2) | aI<<9 | 200
	d = j
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
d:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8518933
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + k - aw
	t = 0
	ay = m.G0
	C = 16
	u = ay - C
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	m.StepsLeft = b - 1
	D = Fn5133(m, 8452102, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = u + C
	if D == 0 {
		d = t
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	if F == 0 {
		d = t
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	d = t
	goto a
e:
	G = k + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	H = h - 105
	if uint32(H) <= 11 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8507669
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G + aA - az
	v = 0
	w = 16
	J = c + w
	aB = m.G0
	x = aB - w
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = J
	m.StepsLeft = b - 1
	K = Fn5133(m, 8452102, J)
	a = m.M
	b = m.StepsLeft
	m.G0 = x + w
	if K == 0 {
		d = v
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if N == 0 {
		d = v
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	d = v
	goto a
n:
	l = 1
	I = l << (uint(H) % 32)
	if I&1854 != 0 {
		*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(h<<1|l2) & 255
		d = l
		goto a
	}
	if I&192 == 0 {
		*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(h<<1|l2) & 255
		d = l
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(h<<1|l2) & 255
	d = l
	goto a
f:
	an = 0
	goto l
c:
	if uint32(o) < 64 {
		goto o
	}
	al = int32(int64((q|-128)<<(uint(s)%32)) | int64(r))
p:
	am = al
	goto k
g:
	o = Q
	p = n
	q = n
	r = f
	s = f
	goto c
h:
	o = V
	p = y
	q = U
	r = n
	s = T
	goto c
i:
	o = aa
	p = z
	q = Z
	r = y
	s = Y
	goto c
j:
	o = ag
	p = af
	q = ae
	r = z
	s = ad
	goto c
o:
	al = p
	goto p
m:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 8400594
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE + aF - aD
	ap = c + 32
	aG = m.G0
	aq = 16
	B = aG - aq
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ap
	m.StepsLeft = b - 1
	ar = Fn5133(m, 8452102, ap)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + aq
	if ar == 0 {
		d = j
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	if at == 0 {
		d = j
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
	d = j
	goto a
}
func Fn7387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, g, c, h, w, f, i, d, Q, x, R, y, z, A, o, B int32
	var e, j, S, p, C, D, T, E, U, V, W, k, X, Y, l, Z int32
	var aa, F, ab, G, H, ac, I, q, r, J, K, ad, s, L, N, O int32
	var n int32
	var P, ae, t, af, u int64
	v = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	h = base.I32_wrap_i64(l4)
	w = 3
	f = h & w
	i = base.I32_wrap_i64(l3)
	d = i & w
	if 2 <= uint32(d) {
		goto f
	}
	x = d
g:
	if 2 <= uint32(f) {
		goto h
	}
	y = f
i:
	if x == y {
		goto j
	}
	if f == 2 {
		goto k
	}
	F = f
l:
	if d == 2 {
		goto m
	}
	G = d
n:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	H = g + -32
	ac = m.G0
	I = 16
	q = ac - I
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = H
	m.StepsLeft = b - 1
	r = Fn5133(m, 8444198, H)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + I
	if r == 0 {
		n = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	J = 16
	K = g + -48
	ad = m.G0
	s = ad - J
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = K
	m.StepsLeft = b - 1
	L = Fn5133(m, 8452102, K)
	a = m.M
	b = m.StepsLeft
	m.G0 = s + J
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if O == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	n = v
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return n
a:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if d == 3 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i&-4)+4))
	x = Q
	goto g
h:
	if f == 3 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(h&-4)+4))
	y = R
	goto i
j:
	P = 2
	z = -4
	A = h & z
	o = i & z
	B = 0
	e = B
	j = B
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 2 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = S
q:
	C = base.B2i32(uint32(p) <= uint32(e))
	if uint32(p) <= uint32(e) {
		n = C
		goto b
	}
	switch d - 1 {
	case 0:
		t = int64(uint64(l3) >> (uint(P) % 64))
		goto d
	case 1:
		goto r
	default:
		goto a
	}
s:
	goto a
t:
	Y = m.G0
	l = Y - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	m.StepsLeft = b - 1
	Z = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = Z
	base.Wasm_trap_unreachable()
	for {
	}
u:
	W = m.G0
	k = W - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	m.StepsLeft = b - 1
	X = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = X
	base.Wasm_trap_unreachable()
	for {
	}
p:
	p = d
	goto q
d:
	switch f - 1 {
	case 0:
		u = int64(uint64(l4) >> (uint(P) % 64))
		goto e
	case 1:
		goto v
	default:
		goto s
	}
r:
	D = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(D) <= uint32(e) {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = *(*int64)(unsafe.Add(a, uint32(T+j)))
	t = ae
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	m.StepsLeft = b - 1
	V = Fn7388(m, l0, l1, l2, g+-56, c)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		n = C
		goto b
	}
	e = e + 1
	j = j + 8
	goto o
v:
	E = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(E) <= uint32(e) {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	af = *(*int64)(unsafe.Add(a, uint32(U+j)))
	u = af
	goto e
k:
	aa = *(*int32)(unsafe.Add(a, uint32(h&-4)+4))
	F = aa
	goto l
m:
	ab = *(*int32)(unsafe.Add(a, uint32(i&-4)+4))
	G = ab
	goto n
}
func Fn7396(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, q, e, E, r, F, G, H, I, J, K, s, t, f, u int32
	var L, N, O, v, P, c, g, h, Q, R, S, w, l, T, x, n int32
	var o, i, y, U, V, W, z, X, A, p, B, Y, j, Z int32
	var aa, k, C int64
	D = m.G0
	d = D - 32
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if q != 0 {
		goto g
	}
e:
	B = 0
	Y = m.G0
	j = Y - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	m.StepsLeft = b - 1
	Z = Fn10873(m, 8584077, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = Z
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = d + 32
	m.StepsLeft = b
	return p
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	T = m.G0
	x = 16
	n = T - x
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	m.StepsLeft = b - 1
	o = Fn5133(m, 8507981, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + x
	if o != 0 {
		goto h
	}
	A = 0
i:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	p = A
	goto d
b:
	p = 0
	goto d
c:
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	C = k & 510
	if base.B2i32(C == 256)|base.B2i32(uint64(C) < 238) != 0 {
		p = 1
		goto d
	}
	switch int32(uint32(base.I32_wrap_i64(k))>>1)&255 - 111 {
	case 0:
		goto j
	default:
		c = 0
	case 8:
		goto k
	case 9:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	case 15:
		goto p
	case 16:
		goto q
	}
a:
	m.StepsLeft = b - 1
	g = Fn1018(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn1061(m, g+1)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	if g != 0 {
		goto r
	}
s:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(h+g))) = uint8(Q)
	l = h
	goto f
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	r = E + q<<4
	F = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if e == F {
		goto t
	}
	if e == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int64)(unsafe.Add(a, uint32(K+e<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aa
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s - 1
	goto c
u:
	if e != 0 {
		goto v
	}
	t = 8485692
w:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if u != 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	v = L + N - O
y:
	m.StepsLeft = b - 1
	P = Fn7050(m, f, v, t)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto c
	}
	goto b
t:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r-4))))
	if G != 1 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = 256
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(I+1) <= uint32(H) {
		goto c
	}
	m.StepsLeft = b - 1
	J = Fn11044(m, l0+16, 1, 64)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		goto c
	}
	goto b
v:
	t = 8484990
	goto w
x:
	v = u
	goto y
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = k
	m.StepsLeft = b - 1
	w = Fn7385(m, d+16, S)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		l = w
		goto f
	}
	goto b
n:
	c = 8575914
	goto a
o:
	c = 8577980
	goto a
m:
	c = 8573949
	goto a
p:
	c = 8575879
	goto a
q:
	c = 8577944
	goto a
k:
	c = 8574876
	goto a
l:
	c = 8573820
	goto a
r:
	base.MemoryCopy(m, h, c, g)
	goto s
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if y != 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	z = U + V - W
A:
	m.StepsLeft = b - 1
	X = Fn7050(m, i, z, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	A = X
	goto i
z:
	z = y
	goto A
}
func Fn7411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, am, c, d, o, g, C, j, D, an, ao, p, E, F, G, ap int32
	var q, H, aq, ar, r, I, J, K, as, at, s, L, N, O, P, Q int32
	var au, h, R, i, av, aw, e, S, ax, T, U, V, W, l, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, z, ag, ah, ai, t, u, v, w, x int32
	var aj, n, y, A, B, ak, f, al int32
	k = 0
	am = m.G0
	c = am - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 28
	d = c + 4
	o = m.G0
	g = o + -64
	m.G0 = g
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = C - j
	if 1073741825 <= uint32(D) {
		goto d
	}
	if 4 <= uint32(D) {
		goto e
	}
	H = j
f:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = 8463797
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = H + ar - aq
	r = 0
	m.StepsLeft = b - 1
	I = Fn5132(m, 8452102, o+-16)
	a = m.M
	b = m.StepsLeft
	if I == r {
		h = r
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	if K == 0 {
		h = r
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	h = r
b:
	m.G0 = g - -64
	if h == 0 {
		f = k
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R == i {
		f = k
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = R
	S = k
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(e == i)|base.B2i32(e+1 == i) != 0 {
		f = S
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	T = e + 2
	U = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	V = U & 255
	W = 0
	if W <= U {
		goto h
	}
	l = 0
	if T == i {
		f = l
		goto a
	}
	X = V & 127
	Y = e + 3
	Z = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	aa = Z & 255
	if 0 <= Z {
		goto i
	}
	if Y == i {
		f = l
		goto a
	}
	ab = aa<<7&16256 | X
	ac = e + 4
	ad = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	ae = ad & 255
	if 0 <= ad {
		goto j
	}
	if ac == i {
		f = l
		goto a
	}
	af = ae<<14&2080768 | ab
	z = e + 5
	ag = int32(*(*int8)(unsafe.Add(a, uint32(e)+4)))
	ah = ag & 255
	if 0 <= ag {
		goto k
	}
	if z == i {
		f = l
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if 15 < uint32(ai) {
		f = l
		goto a
	}
	x = e + 6
	aj = ah<<21&266338304 | ai<<28 | af
l:
	n = 0
	y = x + (av - aw)
	A = aj + y
	if uint32(A) < uint32(y) {
		f = n
		goto a
	}
	B = A - y
	if ax == 10 {
		goto m
	}
	if uint32(i-x) < uint32(B) {
		f = n
		goto a
	}
	ak = x + B
	if ak != i {
		e = ak
		S = n
		goto g
	}
	f = n
a:
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if al != 0 {
		goto n
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
d:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8496400
	*(*int32)(unsafe.Add(a, uint32(g))) = j + ao - an
	p = 0
	m.StepsLeft = b - 1
	E = Fn5132(m, 8452102, g)
	a = m.M
	b = m.StepsLeft
	if E == p {
		h = p
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if G == 0 {
		h = p
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	h = p
	goto b
p:
	if uint32(C-q) <= 3 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j + 8
	Q = 1
	if P == Q {
		h = Q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = P
	m.StepsLeft = b - 1
	au = Fn7052(m, d, 8401544, o+-48)
	a = m.M
	b = m.StepsLeft
	h = au
	goto b
e:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	q = j + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	if ap == 1836278016 {
		goto p
	}
	H = q
	goto f
q:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 8475432
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = q + at - as
	s = 0
	m.StepsLeft = b - 1
	L = Fn5132(m, 8452102, o+-32)
	a = m.M
	b = m.StepsLeft
	if L == s {
		h = s
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if O == 0 {
		h = s
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	h = s
	goto b
c:
	x = u
	aj = int32(int64(v<<(uint(t)%32)) | int64(w))
	goto l
h:
	t = 0
	u = T
	v = V
	w = W
	goto c
i:
	t = 7
	u = Y
	v = aa
	w = X
	goto c
j:
	t = 14
	u = ac
	v = ae
	w = ab
	goto c
k:
	t = 21
	u = z
	v = ah
	w = af
	goto c
m:
	if 1073741824 < uint32(B) {
		f = n
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(y) | base.I64_extend_i32_u(A)<<32
	f = 1
	goto a
n:
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
	goto o
}
func Fn7419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var O, g, h, c, b, q, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, i, j, k, l, H, P, Q, I, R, S int32
	var T, U, d, e, V, W, o, X, J, p, K, L, N, n int32
	O = m.G0
	g = O - 16
	m.G0 = g
	h = 8400518
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == b {
		d = c
		e = h
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	r = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	s = q & 255
	if 0 <= q {
		goto d
	}
	if c == r {
		d = c
		e = h
		goto a
	}
	t = s & 127
	u = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	v = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	w = u & 255
	if 0 <= u {
		goto e
	}
	if c == v {
		d = c
		e = h
		goto a
	}
	x = w<<7&16256 | t
	y = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	z = b + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	A = y & 255
	if 0 <= y {
		goto f
	}
	if c == z {
		d = c
		e = h
		goto a
	}
	B = A<<14&2080768 | x
	C = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	D = b + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	E = C & 255
	if 0 <= C {
		goto g
	}
	if c == D {
		d = c
		e = h
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	G = b + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	if 15 < uint32(F) {
		d = G
		e = h
		goto a
	}
	l = E<<21&266338304 | F<<28 | B
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if uint32(P) <= uint32(l) {
		goto i
	}
	I = 1
	R = *(*int32)(unsafe.Add(a, uint32(H)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R+l<<2)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+15)))
	if T == I {
		n = I
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = U
	e = 8505670
a:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g))) = W + d - V
	o = 0
	X = m.G0
	J = 16
	p = X - J
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	m.StepsLeft = f - 1
	K = Fn5133(m, 8452102, g)
	a = m.M
	f = m.StepsLeft
	m.G0 = p + J
	if K == 0 {
		n = o
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if N == 0 {
		n = o
		goto c
	}
	m.StepsLeft = f - 1
	Fn1062(m, N)
	a = m.M
	f = m.StepsLeft
	n = o
c:
	m.G0 = g + 16
	m.StepsLeft = f
	return n
b:
	l = int32(int64(j<<(uint(i)%32)) | int64(k))
	goto h
d:
	i = 0
	j = s
	k = 0
	goto b
e:
	i = 7
	j = w
	k = t
	goto b
f:
	i = 14
	j = A
	k = x
	goto b
g:
	i = 21
	j = E
	k = B
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = Q
	e = 8517048
	goto a
}
func Fn7779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, au, av, aw, n, I, ax, J, ay, az, aA, aB, aC, aD, c, z int32
	var aE, K, aF, L, N, aG, aH, O, P, aI, aJ, s, h, aK, aL, aM int32
	var A, aN, aO, aP, o, Q, aQ, R, aR, aS, aT, aU, aV, aW, d, B int32
	var aX, S, aY, T, U, aZ, a0, V, W, a1, a2, t, i, a3, a4, a5 int32
	var X, C, a6, a7, a8, p, Y, a9, Z, ba, bb, bc, bd, be, bf, e int32
	var D, bg, aa, bh, ab, ac, bi, bj, ad, ae, bk, bl, u, j, bm, bn int32
	var bo, E, bp, bq, br, q, af, bs, ag, bt, bu, bv, bw, bx, by, f int32
	var F, bz, ah, bA, ai, aj, bB, bC, ak, al, bD, bE, v, k, bF, bG int32
	var bH, G, bI, bJ, bK, r, am, bL, an, bM, bN, bO, bP, bQ, bR, g int32
	var H, bS, ao, bT, ap, aq, bU, bV, ar, as, bW, bX, w, l, bY, bZ int32
	var b0, at, x, b1, b2, b3 int32
	var b4, b5, b6 int64
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw == 25536320 {
		goto s
	}
	n = y
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if ax&48 != 0 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ay != 25437567 {
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(n&-1048576)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+672))
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aA == aC {
		goto w
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if aD != 0 {
		s = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if c == 0 {
		s = c
		goto a
	}
	z = c & -1048576
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if aE != 0 {
		s = c
		goto a
	}
	K = z - -64
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(c)>>6)&16380-256)))))
	L = int32(uint32(c) >> 3)
	if int32(uint32(aF)>>(uint(L)%32))&1 != 0 {
		s = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(z)+32))
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)+8))))
	if aG != 0 {
		goto x
	}
	aH = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if aH == 1 {
		s = c
		goto a
	}
	O = 1
	P = L&131071 + O
	aI = 0
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(P)>>3)&32764-256)))))
	if int32(uint32(aJ)>>(uint(P)%32))&O == aI {
		s = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	s = c
a:
	h = s
g:
	if h != 0 {
		goto y
	}
z:
	if h == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM != 25536320 {
		goto l
	}
	x = h
f:
	b6 = *(*int64)(unsafe.Add(a, uint32(x+24)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b6
m:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	m.StepsLeft = b - 1
	b3 = Fn1079(m, b2, l0, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return b3
s:
	x = y
	goto f
u:
	h = n
	goto g
v:
	h = n
	goto g
w:
	h = n
	goto g
x:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	h = c
	goto g
y:
	if h != n {
		n = h
		goto t
	}
	goto z
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP == 25540488 {
		goto A
	}
	o = A
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if aQ&48 != 0 {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aR != 25437567 {
		goto D
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o&-1048576)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+672))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aT == aV {
		goto E
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if aW != 0 {
		t = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if d == 0 {
		t = d
		goto b
	}
	B = d & -1048576
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if aX != 0 {
		t = d
		goto b
	}
	S = B - -64
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(d)>>6)&16380-256)))))
	T = int32(uint32(d) >> 3)
	if int32(uint32(aY)>>(uint(T)%32))&1 != 0 {
		t = d
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(B)+32))
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if aZ != 0 {
		goto F
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if a0 == 1 {
		t = d
		goto b
	}
	V = 1
	W = T&131071 + V
	a1 = 0
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(W)>>3)&32764-256)))))
	if int32(uint32(a2)>>(uint(W)%32))&V == a1 {
		t = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	t = d
b:
	i = t
h:
	if i != 0 {
		goto G
	}
H:
	if i == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 != 25540488 {
		goto n
	}
	X = i
I:
	b4 = *(*int64)(unsafe.Add(a, uint32(X+32)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b4
	goto m
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 == 25540512 {
		goto J
	}
	p = C
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if a9&48 != 0 {
		goto L
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if ba != 25437567 {
		goto M
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p&-1048576)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+672))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if bc == be {
		goto N
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+9)))
	if bf != 0 {
		u = 0
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if e == 0 {
		u = e
		goto c
	}
	D = e & -1048576
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if bg != 0 {
		u = e
		goto c
	}
	aa = D - -64
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa+int32(uint32(e)>>6)&16380-256)))))
	ab = int32(uint32(e) >> 3)
	if int32(uint32(bh)>>(uint(ab)%32))&1 != 0 {
		u = e
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)+32))
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)+8))))
	if bi != 0 {
		goto O
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if bj == 1 {
		u = e
		goto c
	}
	ad = 1
	ae = ab&131071 + ad
	bk = 0
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa+int32(uint32(ae)>>3)&32764-256)))))
	if int32(uint32(bl)>>(uint(ae)%32))&ad == bk {
		u = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
	u = e
c:
	j = u
i:
	if j != 0 {
		goto P
	}
Q:
	if j == 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo != 25540512 {
		goto o
	}
	x = j
	goto f
A:
	X = A
	goto I
C:
	i = o
	goto h
D:
	i = o
	goto h
E:
	i = o
	goto h
F:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
	goto h
G:
	if i != o {
		o = i
		goto B
	}
	goto H
J:
	x = C
	goto f
L:
	j = p
	goto i
M:
	j = p
	goto i
N:
	j = p
	goto i
O:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	j = e
	goto i
P:
	if j != p {
		p = j
		goto K
	}
	goto Q
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br == 25540536 {
		goto R
	}
	q = E
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if bs&48 != 0 {
		goto T
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if bt != 25437567 {
		goto U
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q&-1048576)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+672))
	bw = *(*int32)(unsafe.Add(a, uint32(af)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if bv == bx {
		goto V
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+9)))
	if by != 0 {
		v = 0
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if f == 0 {
		v = f
		goto d
	}
	F = f & -1048576
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if bz != 0 {
		v = f
		goto d
	}
	ah = F - -64
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah+int32(uint32(f)>>6)&16380-256)))))
	ai = int32(uint32(f) >> 3)
	if int32(uint32(bA)>>(uint(ai)%32))&1 != 0 {
		v = f
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(F)+32))
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)+8))))
	if bB != 0 {
		goto W
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if bC == 1 {
		v = f
		goto d
	}
	ak = 1
	al = ai&131071 + ak
	bD = 0
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah+int32(uint32(al)>>3)&32764-256)))))
	if int32(uint32(bE)>>(uint(al)%32))&ak == bD {
		v = f
		goto d
	}
	m.StepsLeft = b - 1
	Fn3593(m, f)
	a = m.M
	b = m.StepsLeft
	v = f
d:
	k = v
j:
	if k != 0 {
		goto X
	}
Y:
	if k == 0 {
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH != 25540536 {
		goto p
	}
	x = k
	goto f
R:
	x = E
	goto f
T:
	k = q
	goto j
U:
	k = q
	goto j
V:
	k = q
	goto j
W:
	m.StepsLeft = b - 1
	Fn3537(m, f)
	a = m.M
	b = m.StepsLeft
	k = f
	goto j
X:
	if k != q {
		q = k
		goto S
	}
	goto Y
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(G)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bK == 25542440 {
		goto Z
	}
	r = G
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if bL&48 != 0 {
		goto ab
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if bM != 25437567 {
		goto ac
	}
	bN = *(*int32)(unsafe.Add(a, uint32(r&-1048576)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+672))
	bP = *(*int32)(unsafe.Add(a, uint32(am)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bO == bQ {
		goto ad
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(an)+9)))
	if bR != 0 {
		w = 0
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if g == 0 {
		w = g
		goto e
	}
	H = g & -1048576
	bS = *(*int32)(unsafe.Add(a, uint32(H)))
	if bS != 0 {
		w = g
		goto e
	}
	ao = H - -64
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao+int32(uint32(g)>>6)&16380-256)))))
	ap = int32(uint32(g) >> 3)
	if int32(uint32(bT)>>(uint(ap)%32))&1 != 0 {
		w = g
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(H)+32))
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)+8))))
	if bU != 0 {
		goto ae
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if bV == 1 {
		w = g
		goto e
	}
	ar = 1
	as = ap&131071 + ar
	bW = 0
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao+int32(uint32(as)>>3)&32764-256)))))
	if int32(uint32(bX)>>(uint(as)%32))&ar == bW {
		w = g
		goto e
	}
	m.StepsLeft = b - 1
	Fn3593(m, g)
	a = m.M
	b = m.StepsLeft
	w = g
e:
	l = w
k:
	if l != 0 {
		goto af
	}
q:
	if l == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if b0 != 25542440 {
		goto r
	}
	at = l
ag:
	b5 = int64(*(*int8)(unsafe.Add(a, uint32(at+40))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b5&4294967295 | -541165879296
	goto m
r:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	m.StepsLeft = b
	return 1
Z:
	at = G
	goto ag
ab:
	l = r
	goto k
ac:
	l = r
	goto k
ad:
	l = r
	goto k
ae:
	m.StepsLeft = b - 1
	Fn3537(m, g)
	a = m.M
	b = m.StepsLeft
	l = g
	goto k
af:
	if l != r {
		r = l
		goto aa
	}
	goto q
	goto q
}
func Fn7780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, q, b, r, s, t, h, i, u, v, w, j, x, k, l, e int32
	var y, z, A, B, n, o, C, D, E, F, G, H, I, J, K, L int32
	var N, d, O, P, f, Q, R int32
	var p, S, T int64
	g = 0
	q = m.G0
	b = q - 80
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	m.StepsLeft = c - 1
	s = Fn7779(m, l0, l1, b+40)
	a = m.M
	c = m.StepsLeft
	if s == g {
		f = g
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if p&-4294967296 != -523986010112 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = b + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	i = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[36])))
	w = *(*int32)(unsafe.Add(a, uint32(v)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	S = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	j = 48
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	k = b + 76
	l = b + 56
	e = b + 16
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	n = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if n != 0 {
		goto e
	}
f:
	m.StepsLeft = c - 1
	C = Fn6978(m, l0, l1, l, k, e)
	a = m.M
	c = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+48))
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if C != 0 {
		goto c
	}
	d = 0
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	f = d
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	m.G0 = b + 80
	m.StepsLeft = c
	return f
d:
	*(*int64)(unsafe.Add(a, uint32(l2))) = p
	f = 1
	goto b
c:
	T = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	if T<<32 == -523986010112 {
		goto g
	}
	m.StepsLeft = c - 1
	N = Fn7778(m, l0, e, l2)
	a = m.M
	c = m.StepsLeft
	d = N
	goto a
h:
	m.StepsLeft = c - 1
	H = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l, k, e)
	a = m.M
	c = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+48))
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if H != 0 {
		goto c
	}
	d = 0
	goto a
e:
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if o != 0 {
		goto h
	}
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -541165879296
	d = 1
	goto a
}
func Fn7793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, d, v, w, R, x, c, S, T, U, f, y, g, z, k, A int32
	var l, B, n, V, h, C, r, W, o, s, D, E, F, X, Y, G int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, H, e, I, aj, J, K int32
	var ak, al, L, am, an, ao, ap, N, p, aq, t, ar, O, as, at, j int32
	var au, P, av, aw, u int32
	var q int64
	var i float64
	Q = m.G0
	d = Q - 48
	m.G0 = d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch v {
	case 0:
		goto h
	case 1:
		c = 2
		goto a
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return u
a:
	S = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[88])))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))))
	m.StepsLeft = b - 1
	f = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = 10
	goto a
v:
	c = 17
	goto a
u:
	c = 16
	goto a
t:
	c = 3
	goto a
s:
	c = 15
	goto a
r:
	c = 14
	goto a
q:
	c = 12
	goto a
p:
	c = 7
	goto a
o:
	c = 11
	goto a
n:
	c = 1
	goto a
m:
	c = 6
	goto a
l:
	c = 5
	goto a
k:
	c = 9
	goto a
j:
	c = 8
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = base.I32_rem_s(w, int32(100))
	if R != 0 {
		goto x
	}
	x = 15
y:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(base.B2i32(x&w == 0)) | -515396075520
	u = 1
	goto b
x:
	x = 3
	goto y
z:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = k >> 31
	if 300001 <= uint32(k^A-A) {
		goto A
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b - 1
	Fn362(m, d+16, k, ag, ah, g)
	a = m.M
	b = m.StepsLeft
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if ai == 0 {
		goto B
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e == 0 {
		goto C
	}
	I = int32(1) << (uint(v) % 32)
	if I&58090 == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aq = Fn357(m, e)
	a = m.M
	b = m.StepsLeft
	t = base.B2i32(aq == 366)
e:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(t) | -515396075520
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = 1
	as = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ar))), base.Ui32(O)))
	if as == O {
		goto E
	}
F:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	j = 1
c:
	if g == 0 {
		u = j
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	P = 1
	av = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(au))), base.Ui32(P)))
	if av == P {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	u = j
	goto b
I:
	z = 4
	m.StepsLeft = b - 1
	Fn193(m, z, z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = S
	y = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	m.StepsLeft = b - 1
	g = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if g == y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	goto z
A:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	l = 0
	B = 16
	n = d + B
	i = base.F64_convert_i32_s(k)
	V = m.G0
	h = V - B
	m.G0 = h
	if base.B2i32(base.F64_ge(i, float64(-2.147483648e+09)) == l)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(i)&9223372036854775807))|(base.B2i32(base.F64_le(i, float64(2.147483647e+09)) == l)|base.F64_ne(i, base.F64_trunc(i))) == l {
		goto J
	}
	aa = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if aa&1 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ab = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, _consts[56])) = 6
	*(*int64)(unsafe.Add(a, _consts[57])) = 94489280506
	ac = 101
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(ac)
	*(*int32)(unsafe.Add(a, _consts[59])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[60])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[61])) = 9
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	m.StepsLeft = b - 1
	Fn10886(m, i, h+4)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+ae))) = uint8(af)
K:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = 8464644
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, d, 1)
	a = m.M
	b = m.StepsLeft
	j = l
	goto c
J:
	C = d + 47
	r = base.I32_trunc_sat_f64_s(i)
	if 0 <= r {
		goto L
	}
	W = 45
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(W)
	o = 0 - r
	s = d + 17
M:
	D = C - s
	if D <= 9 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	Y = Fn622(m, s, o)
	a = m.M
	b = m.StepsLeft
	G = Y
P:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(Z)
	goto K
L:
	o = r
	s = n
	goto M
N:
	E = 1
	F = int32(uint32((32-base.I32_clz(o|E))*1233) >> 12)
	X = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[91])))
	if D < F-base.B2i32(uint32(o) < uint32(X))+E {
		G = C
		goto P
	}
	goto O
B:
	H = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, H, 1)
	a = m.M
	b = m.StepsLeft
	j = H
	goto c
C:
	j = 0
	goto c
D:
	if I&276 == 0 {
		goto Q
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if K != ak {
		goto g
	}
	switch K - 1 {
	case 0, 2:
		goto R
	case 1, 3:
		goto S
	default:
	case 5:
		goto T
	case 7:
		goto U
	}
V:
	p = 12
d:
	t = base.B2i32(p == 13)
	goto e
Q:
	m.StepsLeft = b - 1
	aj = Fn357(m, e)
	a = m.M
	b = m.StepsLeft
	t = base.B2i32(aj == 355)
	goto e
R:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ao<<3&8|int32(uint32(ap)>>5) != 0 {
		goto W
	}
	N = 12
X:
	p = N
	goto d
g:
	m.StepsLeft = b - 1
	Fn197(m, 21525133, 75, 21525252)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(J+9))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if am != an {
		goto g
	}
	goto V
T:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if 6 < uint32(al) {
		goto Y
	}
	L = 12
Z:
	p = L
	goto d
S:
	p = 13
	goto d
Y:
	L = 13
	goto Z
W:
	N = 13
	goto X
E:
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn349(m, at)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn349(m, aw)
	a = m.M
	b = m.StepsLeft
	goto H
}
func Fn7808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var r, b, f, g, h, i, j, k, l, s, t, c, d, u, n, o int32
	var p, v, w, x, q, y int32
	var z, A int64
	_ = u
	r = m.G0
	b = r - 48
	m.G0 = b
	switch l1 {
	case 0:
		c = 7
		d = 8421925
		goto a
	case 1:
		goto c
	case 2, 4:
		goto d
	case 3, 8:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 9:
		goto i
	case 10, 11, 12:
		goto j
	case 13:
		goto k
	case 14:
		goto l
	case 15:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606891
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	u = base.B2i32(13 < l5)
	if 13 < l5 {
		goto o
	}
	n = 3
p:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	o = l5 << 2
	if 13 < l5 {
		goto q
	}
	p = o
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p + 8576803
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	m.StepsLeft = e - 1
	Fn361(m, b+40, b+16, l4, b+8, l6&255, l2)
	a = m.M
	e = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if v == 1 {
		goto s
	}
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(q)
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch y - q {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 48
	m.StepsLeft = e
	return
k:
	if 7 <= uint32(l3) {
		goto n
	}
	l = l3 << 2
	s = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	t = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	c = s
	d = t
	goto a
m:
	if l3 != 0 {
		goto w
	}
	j = 3
x:
	if l3 != 0 {
		goto y
	}
	k = 8533223
z:
	c = j
	d = k
	goto a
l:
	c = 2
	d = 8467428
	goto a
j:
	if l3 != 0 {
		goto A
	}
	i = 8491920
B:
	c = 2
	d = i
	goto a
i:
	c = 5
	d = 8537290
	goto a
h:
	if l3 != 0 {
		goto C
	}
	g = 2
D:
	if l3 != 0 {
		goto E
	}
	h = 8521376
F:
	c = g
	d = h
	goto a
g:
	c = 2
	d = 8537648
	goto a
f:
	if l3 != 0 {
		goto G
	}
	f = 8478639
H:
	c = 2
	d = f
	goto a
e:
	c = 2
	d = 8478639
	goto a
d:
	c = 0
	d = 8637602
	goto a
c:
	c = 2
	d = 8521379
	goto a
G:
	f = 8537648
	goto H
C:
	g = 3
	goto D
E:
	h = 8521045
	goto F
A:
	i = 8491894
	goto B
w:
	j = 4
	goto x
y:
	k = 8533208
	goto z
o:
	n = 4
	goto p
q:
	p = o - 52
	goto r
s:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
}
func Fn7810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aC, d, D, r, i, o, E, s, t, aD, F, G, H, I, J, u int32
	var aE, b, v, j, K, aF, L, aG, aH, w, N, aI, O, P, Q, e int32
	var R, aJ, S, aK, aL, x, aM, k, T, U, V, aN, aO, W, y, z int32
	var aP, l, aQ, f, aR, aS, X, Y, Z, aT, aa, ab, ac, ad, aU, ae int32
	var af, A, aV, ag, ah, ai, aj, ak, B, aW, al, aX, am, an, aY, p int32
	var aZ, ao, n int32
	var a0, a1, ap, aq, ar, a2, a3, as, at, au, g, h, av, a4, a5, aw int64
	var ax, C, ay, a6, q, az, aA, a7, aB, a8 int64
	aC = m.G0
	d = aC - 32
	m.G0 = d
	a0 = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ap = a0 + a1 - 1
	aq = 12
	ar = base.I64_div_s(ap, aq)
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a3 = int64(*(*int32)(unsafe.Add(a, uint32(l1))))
	as = ap - ar*aq
	at = as >> 63
	au = ar + (a2 + a3) + at
	if 4294967296 <= uint64(au+2147483648) {
		goto f
	}
	r = base.I32_wrap_i64(as) + base.I32_wrap_i64(at)&12 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	i = base.I32_wrap_i64(au)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	if l3 == 0 {
		goto g
	}
	u = d + 4
	aE = m.G0
	b = aE - 96
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if 12 <= uint32(v-1) {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(u)+8))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	aI = base.I32_rem_s(N, int32(100))
	if aI != 0 {
		goto i
	}
	O = 15
j:
	if O&N != 0 {
		goto k
	}
	P = 25534637
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v+P))))
	if base.B2i32(0 < w)&base.B2i32(w <= Q) != 0 {
		x = 1
		goto d
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	R = b + 80
	m.StepsLeft = c - 1
	aJ = Fn622(m, R, 1)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	S = b - -64
	m.StepsLeft = c - 1
	aK = Fn622(m, S, Q)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	m.StepsLeft = c - 1
	aL = Fn1788(m, b+32, base.F64_convert_i32_s(w), e)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(b))) = 8399302
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	m.StepsLeft = c - 1
	Fn1069(m, l0, 754, b)
	a = m.M
	c = m.StepsLeft
	x = e
d:
	m.G0 = b + 96
	if x == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aM
	av = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = av
	k = base.I32_wrap_i64(av)
n:
	if uint32(k+271820) < 547580 {
		goto a
	}
	if k < 0 {
		goto o
	}
	if k != 275760 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if U == 9 {
		goto p
	}
	V = base.B2i32(U < 10)
q:
	if V != 0 {
		goto a
	}
b:
	ao = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 753, ao, 1)
	a = m.M
	c = m.StepsLeft
	n = ao
c:
	m.G0 = d + 32
	m.StepsLeft = c
	return n
f:
	D = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 753, D, 1)
	a = m.M
	c = m.StepsLeft
	n = D
	goto c
a:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	W = 16
	y = d + W
	aw = a4 + a5*7
	z = d + 4
	aP = m.G0
	l = aP - W
	m.G0 = l
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	aR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aS = base.I32_rem_s(f, int32(100))
	if aS != 0 {
		goto r
	}
	X = 15
s:
	if X&f != 0 {
		goto t
	}
	Y = 25534708
u:
	Z = 4
	aT = *(*int32)(unsafe.Add(a, uint32(aR<<2+Y-Z)))
	aa = f - 1601
	ab = 400
	ac = base.I32_div_s(aa, ab)
	ad = f - 1901
	aU = base.I32_div_s(ad, int32(-100))
	ae = f - 1969
	af = base.I32_div_s(ae, Z)
	A = 31
	aV = base.I32_rem_s(ad, int32(100))
	ax = base.I64_extend_i32_s(aQ + (f*365 + aT + ac + aU + af) + (aa-ac*ab)>>(uint(A)%32) + int32(uint32(aV)>>(uint(A)%32)) + (ae-af<<2)>>(uint(A)%32) - 719051)
	C = ax + aw
	ay = 0
	m.StepsLeft = c - 1
	Fn580(m, l, C, C>>63, 86400000, ay)
	a = m.M
	c = m.StepsLeft
	if base.B2i32(aw < ay)^base.B2i32(C < ax) != 0 {
		goto e
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	q = *(*int64)(unsafe.Add(a, uint32(l)))
	if a6 != q>>63 {
		goto e
	}
	az = 1000
	aA = base.I64_div_s(q, az)
	if uint64(aA+(q-aA*az)>>63+8640000086400) < 17280000172800 {
		goto v
	}
e:
	ag = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 753, ag)
	a = m.M
	c = m.StepsLeft
	p = ag
w:
	m.G0 = l + 16
	if p == 0 {
		n = p
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = aZ
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(l4))) = a8
	n = p
	goto c
p:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if 14 <= aO {
		goto b
	}
	goto a
m:
	n = 0
	goto c
g:
	E = 1
	if r <= E {
		goto x
	}
	s = r
y:
	if 12 <= s {
		goto z
	}
	t = s
A:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	aD = base.I32_rem_s(i, int32(100))
	if aD != 0 {
		goto B
	}
	F = 15
C:
	if F&i != 0 {
		goto D
	}
	G = 25534637
E:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+t))))
	if o < H {
		goto F
	}
	I = H
G:
	if o <= 0 {
		goto H
	}
	J = I
I:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	k = i
	goto n
x:
	s = E
	goto y
z:
	t = 12
	goto A
B:
	F = 3
	goto C
D:
	G = 25534624
	goto E
F:
	I = o
	goto G
H:
	J = 1
	goto I
h:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	K = b + 80
	m.StepsLeft = c - 1
	aF = Fn622(m, K, 1)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	L = b - -64
	m.StepsLeft = c - 1
	aG = Fn622(m, L, 12)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	m.StepsLeft = c - 1
	aH = Fn1788(m, b+32, base.F64_convert_i32_s(v), j)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8488334
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	m.StepsLeft = c - 1
	Fn1069(m, l0, 754, b+16)
	a = m.M
	c = m.StepsLeft
	x = 0
	goto d
i:
	O = 3
	goto j
k:
	P = 25534624
	goto l
J:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aN <= 18 {
		goto b
	}
	goto a
o:
	if k != -271821 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if T == 4 {
		goto J
	}
	V = base.B2i32(3 < T)
	goto q
r:
	X = 3
	goto s
t:
	Y = 25534656
	goto u
v:
	a7 = base.I64_div_u_s(q+46387767571200000, int64(86400000))
	ah = 3
	ai = base.I32_wrap_i64(a7)<<2 | ah
	aj = 146097
	ak = base.I32_div_u_s(ai, aj)
	aB = base.I64_extend_i32_u(ai-ak*aj|ah) * 2939745
	B = base.I32_wrap_i64(aB)
	aW = base.B2i32(3598247879 < uint32(B))
	*(*int32)(unsafe.Add(a, uint32(z))) = ak*100 + base.I32_wrap_i64(int64(uint64(aB)>>32)) + aW - 1468000
	al = 1
	aX = base.I32_div_u_s(B, int32(11758980))
	am = aX*2141 + 132377
	if 3598247879 < uint32(B) {
		goto K
	}
	an = al
L:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = int32(uint32(am)>>16) + an
	aY = base.I32_div_u_s(am&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aY + 1
	p = al
	goto w
K:
	an = -11
	goto L
}
func Fn7821(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var d, e, a, f, b int32
	d = 0
	*(*int32)(unsafe.Add(c, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(c, uint32(l0))) = l1
	e = 1
	a = *(*int32)(unsafe.Add(c, uint32(l1)))
	if a&e == d {
		if a&2 != 0 {
			b = e
		} else {
			if a&4 != 0 {
				b = 2
			} else {
				if a&8 != 0 {
					b = 3
				} else {
					if a&16 != 0 {
						b = 4
					} else {
						if a&32 != 0 {
							b = 5
						} else {
							if a&64 != 0 {
								b = 6
							} else {
								if a&128 != 0 {
									b = 7
								} else {
									if a&256 != 0 {
										b = 8
									} else {
										if a&512 != 0 {
											b = 9
										} else {
											if a&1024 != 0 {
												b = 10
											} else {
												if a&2048 != 0 {
													b = 11
												} else {
													if a&4096 != 0 {
														b = 12
													} else {
														if a&8192 != 0 {
															b = 13
														} else {
															if a&16384 != 0 {
																b = 14
															} else {
																if a&32768 != 0 {
																	b = 15
																} else {
																	if a&65536 != 0 {
																		b = 16
																	} else {
																		if a&131072 != 0 {
																			b = 17
																		} else {
																			if a&262144 != 0 {
																				b = 18
																			} else {
																				if a&524288 != 0 {
																					b = 19
																				} else {
																					if a&1048576 != 0 {
																						b = 20
																					} else {
																						if a&2097152 != 0 {
																							b = 21
																						} else {
																							if a&4194304 != 0 {
																								b = 22
																							} else {
																								if a&8388608 != 0 {
																									b = 23
																								} else {
																									if a&16777216 != 0 {
																										b = 24
																									} else {
																										if a&33554432 != 0 {
																											b = 25
																										} else {
																											if a&67108864 != 0 {
																												b = 26
																											} else {
																												if a&134217728 != 0 {
																													b = 27
																												} else {
																													if a&268435456 != 0 {
																														b = 28
																													} else {
																														if a&536870912 != 0 {
																															b = 29
																														} else {
																															if a&1073741824 != 0 {
																																b = 30
																															} else {
																																if a != 0 {
																																	f = 31
																																} else {
																																	f = 32
																																}
																																b = f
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
									}
								}
							}
						}
					}
				}
			}
		}
		*(*int32)(unsafe.Add(c, uint32(l0)+4)) = b
	} else {
	}
	return
}
func Fn7822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	f := m.StepsLeft
	a := m.M
	var U, g, j, h, A, k, B, l, C, D, n, r, V, E, F, b int32
	var G, d, H, W, o, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, I, J, s, t, ao, K, u, v, L, N int32
	var O, c, P, e, Q, ap, p, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, R, S, w, x, aH, T, y, z int32
	var q, i, aI, aJ int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ float64
	var a0, a1, a2, a3 float64
	U = m.G0
	g = U - 16
	m.G0 = g
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	if j == 0 {
		goto g
	}
	A = 384
	if h&A != 0 {
		goto h
	}
	k = h
i:
	if uint32(j-5) < 11 {
		goto f
	}
	switch j - 1 {
	case 0, 2:
		goto f
	case 1, 3:
		n = k
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = 0
	base.MemoryFill(m, l0, r, int32(112))
	q = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = int64(-9223372036854775807 - 1)
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = V & (n ^ -1)
	E = g + 8
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	F = 1
	b = *(*int32)(unsafe.Add(a, uint32(E)))
	if b&F == r {
		goto j
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if H != 32 {
		goto l
	}
m:
	L = g + 12
	N = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	O = 1
	c = *(*int32)(unsafe.Add(a, uint32(L)))
	if c&O == N {
		goto n
	}
o:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if Q != 32 {
		goto p
	}
q:
	m.G0 = g + 16
	m.StepsLeft = f
	return
g:
	if h&128 == 0 {
		n = int32(uint32(h)>>1)&128 | h
		goto e
	}
	n = h | 256
	goto e
h:
	k = h | A
	goto i
f:
	B = 8198
	if h&B != 0 {
		goto r
	}
	l = k
s:
	if h&385 != 0 {
		goto t
	}
	C = l
u:
	if j != 13 {
		goto v
	}
	D = C
w:
	n = D
	goto e
r:
	l = k | B
	goto s
t:
	C = l | 6
	goto u
v:
	D = l
	goto w
j:
	if b&2 != 0 {
		d = F
		goto a
	}
	if b&4 != 0 {
		d = 2
		goto a
	}
	if b&8 != 0 {
		goto x
	}
	if b&16 != 0 {
		goto y
	}
	if b&32 != 0 {
		goto z
	}
	if b&64 != 0 {
		goto A
	}
	if b&128 != 0 {
		goto B
	}
	if b&256 != 0 {
		goto C
	}
	if b&512 != 0 {
		goto D
	}
	if b&1024 != 0 {
		goto E
	}
	if b&2048 != 0 {
		goto F
	}
	if b&4096 != 0 {
		goto G
	}
	if b&8192 != 0 {
		goto H
	}
	if b&16384 != 0 {
		goto I
	}
	if b&32768 != 0 {
		goto J
	}
	if b&65536 != 0 {
		goto K
	}
	if b&131072 != 0 {
		goto L
	}
	if b&262144 != 0 {
		goto M
	}
	if b&524288 != 0 {
		goto N
	}
	if b&1048576 != 0 {
		goto O
	}
	if b&2097152 != 0 {
		goto P
	}
	if b&4194304 != 0 {
		goto Q
	}
	if b&8388608 != 0 {
		goto R
	}
	if b&16777216 != 0 {
		goto S
	}
	if b&33554432 != 0 {
		goto T
	}
	if b&67108864 != 0 {
		goto U
	}
	if b&134217728 != 0 {
		goto V
	}
	if b&268435456 != 0 {
		goto W
	}
	if b&536870912 != 0 {
		goto X
	}
	if b&1073741824 != 0 {
		goto Y
	}
	if b != 0 {
		goto Z
	}
	G = 32
aa:
	d = G
a:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	goto k
x:
	d = 3
	goto a
y:
	d = 4
	goto a
z:
	d = 5
	goto a
A:
	d = 6
	goto a
B:
	d = 7
	goto a
C:
	d = 8
	goto a
D:
	d = 9
	goto a
E:
	d = 10
	goto a
F:
	d = 11
	goto a
G:
	d = 12
	goto a
H:
	d = 13
	goto a
I:
	d = 14
	goto a
J:
	d = 15
	goto a
K:
	d = 16
	goto a
L:
	d = 17
	goto a
M:
	d = 18
	goto a
N:
	d = 19
	goto a
O:
	d = 20
	goto a
P:
	d = 21
	goto a
Q:
	d = 22
	goto a
R:
	d = 23
	goto a
S:
	d = 24
	goto a
T:
	d = 25
	goto a
U:
	d = 26
	goto a
V:
	d = 27
	goto a
W:
	d = 28
	goto a
X:
	d = 29
	goto a
Y:
	d = 30
	goto a
Z:
	G = 31
	goto aa
l:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	o = H
ab:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	switch o {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto ah
	case 6:
		goto ai
	case 7:
		goto aj
	case 8:
		goto ak
	case 9:
		goto al
	case 10:
		goto am
	case 11:
		goto an
	case 12:
		goto ao
	case 13:
		goto ap
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605528
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	goto m
c:
	I = 32
	J = o + 1
	if uint32(J) <= uint32(I) {
		goto ar
	}
	s = J
as:
	t = o
at:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if t == s-1 {
		goto au
	}
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	K = 1
	u = t + K
	if int32(uint32(ao)>>(uint(u)%32))&K == 0 {
		t = u
		goto at
	}
	v = u
av:
	if v != 32 {
		o = v
		goto ab
	}
	goto aq
ad:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = an | 2
	goto c
ao:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak | 4096
	al = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = al
	goto c
am:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aI
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj | 1024
	goto c
al:
	aT = *(*float64)(unsafe.Add(a, uint32(l2)+88))
	*(*float64)(unsafe.Add(a, uint32(l0)+88)) = aT
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai | 512
	goto c
ag:
	aS = *(*float64)(unsafe.Add(a, uint32(l2)+80))
	*(*float64)(unsafe.Add(a, uint32(l0)+80)) = aS
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah | 16
	goto c
ah:
	aR = *(*float64)(unsafe.Add(a, uint32(l2)+72))
	*(*float64)(unsafe.Add(a, uint32(l0)+72)) = aR
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag | 32
	goto c
an:
	aQ = *(*float64)(unsafe.Add(a, uint32(l2)+64))
	*(*float64)(unsafe.Add(a, uint32(l0)+64)) = aQ
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = af | 2048
	goto c
ai:
	aP = *(*float64)(unsafe.Add(a, uint32(l2)+56))
	*(*float64)(unsafe.Add(a, uint32(l0)+56)) = aP
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae | 64
	goto c
af:
	aO = *(*float64)(unsafe.Add(a, uint32(l2)+48))
	*(*float64)(unsafe.Add(a, uint32(l0)+48)) = aO
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad | 8
	goto c
ac:
	aN = *(*float64)(unsafe.Add(a, uint32(l2)+40))
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = aN
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac | 1
	goto c
ak:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab | 256
	goto c
aj:
	aM = *(*float64)(unsafe.Add(a, uint32(l2)+24))
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = aM
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z | 128
	goto c
ap:
	aL = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = aL
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y | 8192
	goto c
ae:
	aK = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = aK
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = X | 4
	goto c
ar:
	s = I
	goto as
au:
	v = s
	goto av
n:
	if c&2 != 0 {
		e = O
		goto b
	}
	if c&4 != 0 {
		e = 2
		goto b
	}
	if c&8 != 0 {
		goto aw
	}
	if c&16 != 0 {
		goto ax
	}
	if c&32 != 0 {
		goto ay
	}
	if c&64 != 0 {
		goto az
	}
	if c&128 != 0 {
		goto aA
	}
	if c&256 != 0 {
		goto aB
	}
	if c&512 != 0 {
		goto aC
	}
	if c&1024 != 0 {
		goto aD
	}
	if c&2048 != 0 {
		goto aE
	}
	if c&4096 != 0 {
		goto aF
	}
	if c&8192 != 0 {
		goto aG
	}
	if c&16384 != 0 {
		goto aH
	}
	if c&32768 != 0 {
		goto aI
	}
	if c&65536 != 0 {
		goto aJ
	}
	if c&131072 != 0 {
		goto aK
	}
	if c&262144 != 0 {
		goto aL
	}
	if c&524288 != 0 {
		goto aM
	}
	if c&1048576 != 0 {
		goto aN
	}
	if c&2097152 != 0 {
		goto aO
	}
	if c&4194304 != 0 {
		goto aP
	}
	if c&8388608 != 0 {
		goto aQ
	}
	if c&16777216 != 0 {
		goto aR
	}
	if c&33554432 != 0 {
		goto aS
	}
	if c&67108864 != 0 {
		goto aT
	}
	if c&134217728 != 0 {
		goto aU
	}
	if c&268435456 != 0 {
		goto aV
	}
	if c&536870912 != 0 {
		goto aW
	}
	if c&1073741824 != 0 {
		goto aX
	}
	if c != 0 {
		goto aY
	}
	P = 32
aZ:
	e = P
b:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	goto o
aw:
	e = 3
	goto b
ax:
	e = 4
	goto b
ay:
	e = 5
	goto b
az:
	e = 6
	goto b
aA:
	e = 7
	goto b
aB:
	e = 8
	goto b
aC:
	e = 9
	goto b
aD:
	e = 10
	goto b
aE:
	e = 11
	goto b
aF:
	e = 12
	goto b
aG:
	e = 13
	goto b
aH:
	e = 14
	goto b
aI:
	e = 15
	goto b
aJ:
	e = 16
	goto b
aK:
	e = 17
	goto b
aL:
	e = 18
	goto b
aM:
	e = 19
	goto b
aN:
	e = 20
	goto b
aO:
	e = 21
	goto b
aP:
	e = 22
	goto b
aQ:
	e = 23
	goto b
aR:
	e = 24
	goto b
aS:
	e = 25
	goto b
aT:
	e = 26
	goto b
aU:
	e = 27
	goto b
aV:
	e = 28
	goto b
aW:
	e = 29
	goto b
aX:
	e = 30
	goto b
aY:
	P = 31
	goto aZ
p:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	p = Q
a0:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	switch p {
	case 0:
		goto a1
	case 1:
		goto a2
	case 2:
		goto a3
	case 3:
		goto a4
	case 4:
		goto a5
	case 5:
		goto a6
	case 6:
		goto a7
	case 7:
		goto a8
	case 8:
		goto a9
	case 9:
		goto ba
	case 10:
		goto bb
	case 11:
		goto bc
	case 12:
		goto bd
	case 13:
		goto be
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605528
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	goto q
d:
	R = 32
	S = p + 1
	if uint32(S) <= uint32(R) {
		goto bg
	}
	w = S
bh:
	x = p
bi:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if x == w-1 {
		goto bj
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ap)))
	T = 1
	y = x + T
	if int32(uint32(aH)>>(uint(y)%32))&T == 0 {
		x = y
		goto bi
	}
	z = y
bk:
	if z != 32 {
		p = z
		goto a0
	}
	goto bf
a2:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG | 2
	goto d
bd:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aD | 4096
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aE
	goto d
bb:
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aJ
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC | 1024
	goto d
ba:
	a3 = *(*float64)(unsafe.Add(a, uint32(l3)+88))
	*(*float64)(unsafe.Add(a, uint32(l0)+88)) = a3
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aB | 512
	goto d
a5:
	a2 = *(*float64)(unsafe.Add(a, uint32(l3)+80))
	*(*float64)(unsafe.Add(a, uint32(l0)+80)) = a2
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aA | 16
	goto d
a6:
	a1 = *(*float64)(unsafe.Add(a, uint32(l3)+72))
	*(*float64)(unsafe.Add(a, uint32(l0)+72)) = a1
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = az | 32
	goto d
bc:
	a0 = *(*float64)(unsafe.Add(a, uint32(l3)+64))
	*(*float64)(unsafe.Add(a, uint32(l0)+64)) = a0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay | 2048
	goto d
a7:
	aZ = *(*float64)(unsafe.Add(a, uint32(l3)+56))
	*(*float64)(unsafe.Add(a, uint32(l0)+56)) = aZ
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax | 64
	goto d
a4:
	aY = *(*float64)(unsafe.Add(a, uint32(l3)+48))
	*(*float64)(unsafe.Add(a, uint32(l0)+48)) = aY
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw | 8
	goto d
a1:
	aX = *(*float64)(unsafe.Add(a, uint32(l3)+40))
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = aX
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = av | 1
	goto d
a9:
	at = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = au | 256
	goto d
a8:
	aW = *(*float64)(unsafe.Add(a, uint32(l3)+24))
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = aW
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = as | 128
	goto d
be:
	aV = *(*float64)(unsafe.Add(a, uint32(l3)+16))
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = aV
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar | 8192
	goto d
a3:
	aU = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq | 4
	goto d
bg:
	w = R
	goto bh
bj:
	z = w
	goto bk
}
func Fn7874(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = base.F64_sub(float64(0), r)
	if uint64(o) < 18446743528248705024 {
		s = base.F64_reinterpret_i64(o)
	} else {
		s = base.F64_convert_i32_s(base.I32_wrap_i64(o))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_sub(float64(0), s)
	if uint64(n) < 18446743528248705024 {
		t = base.F64_reinterpret_i64(n)
	} else {
		t = base.F64_convert_i32_s(base.I32_wrap_i64(n))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_sub(float64(0), t)
	if uint64(l) < 18446743528248705024 {
		u = base.F64_reinterpret_i64(l)
	} else {
		u = base.F64_convert_i32_s(base.I32_wrap_i64(l))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_sub(float64(0), u)
	if uint64(k) < 18446743528248705024 {
		v = base.F64_reinterpret_i64(k)
	} else {
		v = base.F64_convert_i32_s(base.I32_wrap_i64(k))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = base.F64_sub(float64(0), v)
	if uint64(j) < 18446743528248705024 {
		w = base.F64_reinterpret_i64(j)
	} else {
		w = base.F64_convert_i32_s(base.I32_wrap_i64(j))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_sub(float64(0), w)
	if uint64(i) < 18446743528248705024 {
		x = base.F64_reinterpret_i64(i)
	} else {
		x = base.F64_convert_i32_s(base.I32_wrap_i64(i))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_sub(float64(0), x)
	if uint64(h) < 18446743528248705024 {
		y = base.F64_reinterpret_i64(h)
	} else {
		y = base.F64_convert_i32_s(base.I32_wrap_i64(h))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_sub(float64(0), y)
	if uint64(g) < 18446743528248705024 {
		z = base.F64_reinterpret_i64(g)
	} else {
		z = base.F64_convert_i32_s(base.I32_wrap_i64(g))
	}
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_sub(float64(0), z)
	if uint64(f) < 18446743528248705024 {
		A = base.F64_reinterpret_i64(f)
	} else {
		A = base.F64_convert_i32_s(base.I32_wrap_i64(f))
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_sub(float64(0), A)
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
func Fn8323(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, g, b, H, o, I, p, q, J, c, h, i, j, r, s, t int32
	var u, v, w, k, K, l, L, f, n, x, y, z, A, B, C, D int32
	var E, F, G, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = e + 2
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(b) < uint32(g) {
		goto c
	}
	if uint32(b) <= uint32(e) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = H + e<<1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if I != 45 {
		goto c
	}
	p = b - e
	if uint32(p) <= uint32(b) {
		goto f
	}
	q = 0
g:
	if q == 1 {
		goto d
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if J != 45 {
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
	r = j + h<<1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if 9 < uint32((s-48)&65535) {
		d = i
		goto a
	}
	t = b - h
	if uint32(t) <= uint32(b) {
		goto i
	}
	u = 0
j:
	if u == 1 {
		goto b
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(r+2))))
	if 9 < uint32((v-48)&65535) {
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	w = 15
	k = s&w*10 + v&w
	K = base.B2i32(uint32(k-1) < 12)
	if K == 0 {
		d = 773
		goto a
	}
	l = c + 1
	if uint32(b) < uint32(l) {
		f = c
		goto e
	}
	if uint32(b) <= uint32(c) {
		goto b
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(j+c<<1))))
	if L != 45 {
		f = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	f = l
e:
	n = 768
	x = f + 2
	if uint32(b) < uint32(x) {
		d = n
		goto a
	}
	if uint32(b) <= uint32(f) {
		goto b
	}
	y = j + f<<1
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if 9 < uint32((z-48)&65535) {
		d = n
		goto a
	}
	A = b - f
	if uint32(A) <= uint32(b) {
		goto k
	}
	B = 0
l:
	if B == 1 {
		goto b
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(y+2))))
	if 9 < uint32((C-48)&65535) {
		d = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	D = 15
	E = z&D*10 + C&D
	if 31 <= uint32(E-1) {
		d = 774
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	if uint32(k-1) < 12 {
		goto m
	}
	G = F
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2147483647
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	return
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = g
	h = e
	goto h
f:
	q = p
	goto g
b:
	goto d
i:
	u = t
	goto j
k:
	B = A
	goto l
m:
	G = k
	goto n
}
func Fn8442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, r, aa, e, ab, ac, c, i, h, E, ad, j, F, ae, af, d int32
	var G, ag, f, s, k, g, t, u, v, ah, ai, H, I, w, x, y int32
	var aj, ak, J, K, z, A, L, N, B, l, al, O, P, Q, R, S int32
	var n, o, T, p, am, U, q, an, V, C, W, ao, ap, X, Y, Z int32
	var aq int32
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	r = base.I32_extend16_s(D)
	if D&17 != 0 {
		e = 0
		goto c
	}
	if r&2 != 0 {
		e = l1 + 6
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = aa
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ab {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r < 0 {
		goto m
	}
	c = r >> 5
n:
	i = e
	h = c
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h < 0 {
		goto p
	}
	if h == 0 {
		goto d
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	j = ad
	F = h - 1
q:
	if uint32(j&65535) <= 127 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 26
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return l0
m:
	c = ac
	goto n
d:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = c + af + 1
	G = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if G < ag {
		z = G
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d <= f {
		z = 1
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	k = s + 1
	g = d + f
	if base.B2i32(g <= d)|base.B2i32(g <= 0) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	t = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto e
	}
	if s < 0 {
		goto f
	}
	if k < f {
		goto t
	}
	u = f
u:
	if u < g {
		goto v
	}
	v = g
w:
	if v == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, t, ah, v)
f:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ai == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
g:
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	A = I
h:
	if A == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < c {
		goto x
	}
	X = N
	Y = L
y:
	Z = Y + c
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = Z
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+X))) = uint8(aq)
	goto a
p:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if E != 0 {
		j = E
		F = h
		goto q
	}
	goto d
r:
	ae = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[94])))
	if int32(uint32(ae)>>(uint(j)%32))&1 != 0 {
		i = i + 2
		h = F
		goto o
	}
	goto s
b:
	A = z
	goto h
e:
	if d <= 0 {
		goto i
	}
	m.StepsLeft = b - 1
	w = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto i
	}
	if s < 0 {
		goto j
	}
	if k < f {
		goto z
	}
	x = f
A:
	if x < d {
		goto B
	}
	y = d
C:
	if y == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, w, aj, y)
j:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ak == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
k:
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	A = K
	goto h
t:
	u = k
	goto u
v:
	v = u
	goto w
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	z = 0
	goto b
z:
	x = k
	goto A
B:
	y = x
	goto C
x:
	B = L + N
	if c&1 != 0 {
		goto D
	}
	Q = B
	R = e
	S = c
E:
	if c != 1 {
		goto F
	}
G:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	X = ao
	Y = ap
	goto y
D:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if uint32(l) <= 127 {
		goto H
	}
I:
	O = 0
J:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(O)
	P = 1
	Q = B + P
	R = e + 2
	S = c - P
	goto E
H:
	al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>3)&8188)+uint32(_consts[94])))
	if int32(uint32(al)>>(uint(l)%32))&1 != 0 {
		O = l
		goto J
	}
	goto I
F:
	n = Q
	o = R
	T = S + 2
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if uint32(p) <= 127 {
		goto L
	}
M:
	U = 0
N:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(U)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(o+2))))
	if uint32(q) <= 127 {
		goto O
	}
l:
	V = 0
P:
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(V)
	C = 2
	W = T - C
	if C < W {
		n = n + C
		o = o + 4
		T = W
		goto K
	}
	goto G
L:
	am = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>3)&8188)+uint32(_consts[94])))
	if int32(uint32(am)>>(uint(p)%32))&1 != 0 {
		U = p
		goto N
	}
	goto M
O:
	an = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>3)&8188)+uint32(_consts[94])))
	if int32(uint32(an)>>(uint(q)%32))&1 != 0 {
		V = q
		goto P
	}
	goto l
	goto l
}
func Fn8539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, s, t, h, j, u, v, k, w, x, y, z, l int32
	var n, A, B, C, i, o, I, D, E, p, J, q, F, G, r, K int32
	var H, b int32
	d = 0
	if l0 < d {
		b = d
		goto a
	}
	if uint32(l0) < 76 {
		e = d
		f = 4
		goto b
	}
	if uint32(l0) < 4096 {
		b = d
		goto a
	}
	if uint32(l0) < 4123 {
		goto e
	}
	if uint32(l0) < 8192 {
		b = d
		goto a
	}
	if l0 == 8192 {
		goto f
	}
	if uint32(l0) < 12288 {
		b = d
		goto a
	}
	if l0 == 12288 {
		goto g
	}
	if uint32(l0) < 16384 {
		b = d
		goto a
	}
	if uint32(l0) < 16398 {
		goto h
	}
	if l0&2147483646 != 28672 {
		b = d
		goto a
	}
	e = -28672
	f = 252
b:
	g = *(*int32)(unsafe.Add(c, uint32(f<<2+(l0+e)<<3)+uint32(_consts[95])))
	if g == 0 {
		goto c
	}
	s = 2
	t = g + s
	h = *(*int32)(unsafe.Add(c, uint32(g<<(uint(s)%32))+uint32(_consts[96])))
	if h <= 15 {
		goto i
	}
	l = t
	n = g<<2 + 25544888
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(c, uint32(n)))
	if l1 < A {
		goto c
	}
	if l1 == A {
		goto k
	}
	B = l + 1
	if B < g+h-14 {
		l = B
		n = n + 4
		goto j
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return b
e:
	e = -4096
	f = 158
	goto b
f:
	e = -8192
	f = 214
	goto b
g:
	e = -12288
	f = 218
	goto b
h:
	e = -16384
	f = 222
	goto b
d:
	i = 0
	o = *(*int32)(unsafe.Add(c, uint32(C<<2)+uint32(_consts[95])))
	if base.B2i32(o == i)|base.B2i32(l2 < i) != 0 {
		b = i
		goto a
	}
	I = int32(*(*int8)(unsafe.Add(c, uint32(o)+uint32(_consts[97]))))
	if I <= l2 {
		b = i
		goto a
	}
	D = o + 25567233
	if l2 != 0 {
		goto l
	}
	r = D
m:
	K = int32(*(*uint8)(unsafe.Add(c, uint32(r))))
	if K != 0 {
		goto n
	}
	H = 0
o:
	b = H
	goto a
i:
	if h <= 0 {
		goto c
	}
	j = t
	u = h + 1
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = j << 2
	k = *(*int32)(unsafe.Add(c, uint32(v)+uint32(_consts[95])))
	if l1 < k {
		goto c
	}
	w = j + 2
	x = *(*int32)(unsafe.Add(c, uint32(v)+uint32(_consts[96])))
	if l1 < x {
		C = w + l1 - k
		goto d
	}
	y = 1
	z = u - y
	if y < z {
		j = w - k + x
		u = z
		goto p
	}
	goto c
k:
	C = l + h - 16
	goto d
l:
	E = l2 + 1
	p = D
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	J = Fn1018(m, p)
	c = m.M
	a = m.StepsLeft
	q = 1
	F = J + p + q
	G = E - q
	if uint32(q) < uint32(G) {
		E = G
		p = F
		goto q
	}
	r = F
	goto m
n:
	H = r
	goto o
}
func Fn8555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, h, u, v, w, c, d, i, j, b, f, k, l, n, x, o int32
	var y, z, g, p, q, r, A, s, B, C, e int32
	if uint32(l0) <= 55295 {
		goto e
	}
	if uint32(l0) <= 65535 {
		goto f
	}
	if 1114111 < uint32(l0) {
		c = 3596
		goto b
	}
	if 919551 < uint32(l0) {
		c = 13540
		goto b
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[99]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+v<<1)+uint32(_consts[98]))))
	c = l0&31 + w<<2
b:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[98]))))
	if d&8 == 0 {
		goto g
	}
	i = int32(uint32(d)>>3) & 8190
	j = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[100]))))
	if 0 <= j {
		goto c
	}
	if l1&7 == 0 {
		goto h
	}
	if l0 == 73 {
		goto i
	}
	if l0 != 304 {
		goto c
	}
	return 105
a:
	return e
e:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[98]))))
	c = l0&31 + t<<2
	goto b
f:
	if uint32(l0) < 56320 {
		goto j
	}
	h = 0
k:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+h)+uint32(_consts[98]))))
	c = l0&31 + u<<2
	goto b
j:
	h = 640
	goto k
g:
	if d&2 == 0 {
		e = l0
		goto a
	}
	return l0 + base.I32_extend16_s(d)>>7
c:
	b = j & 65535
	if b&512 != 0 {
		e = l0
		goto a
	}
	f = i + 25593970
	if b&16 != 0 {
		goto l
	}
	k = 0
m:
	if k == 0 {
		goto n
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b&15)+uint32(_consts[101]))))
	n = 0
	if b&256 == n {
		goto o
	}
	o = f + l<<2
	y = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	g = y<<16 | z
p:
	if b&1024 != 0 {
		goto q
	}
	p = g
r:
	return l0 + p
h:
	if l0 == 73 {
		goto s
	}
	if l0 == 304 {
		e = l0
		goto a
	}
	goto c
s:
	return 105
i:
	return 305
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(q)%32))^int64(int32(-1)))&b)+uint32(_consts[101]))))
	if b&256 == 0 {
		goto t
	}
	s = f + r<<2
	B = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	e = B<<16 | C
	goto a
u:
	if b&1 == 0 {
		e = l0
		goto a
	}
	q = 0
	goto d
l:
	k = d & 2
	goto m
n:
	if b&2 == 0 {
		goto u
	}
	q = 1
	goto d
o:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(f+l<<1))))
	g = x
	goto p
q:
	p = n - g
	goto r
t:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(f+r<<1))))
	return A
}
func Fn8654(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	b := m.M
	var D, c, g, h, d, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, f, E, x, y, z, A, B, C, a int32
	if l1 < 0 {
		goto c
	}
	c = l1
d:
	if 3 < uint32(c-5) {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	h = 255
	if base.B2i32(10 <= uint32((g-48)&h))&base.B2i32(25 < uint32((g&-33-65)&h)) != 0 {
		goto b
	}
	d = 1
	if c == d {
		a = d
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	j = 255
	if base.B2i32(10 <= uint32((i-48)&j))&base.B2i32(25 < uint32((i&-33-65)&j)) != 0 {
		goto b
	}
	if c == 2 {
		a = d
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	l = 255
	if base.B2i32(10 <= uint32((k-48)&l))&base.B2i32(25 < uint32((k&-33-65)&l)) != 0 {
		goto b
	}
	if c == 3 {
		a = d
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	o = 255
	if base.B2i32(10 <= uint32((n-48)&o))&base.B2i32(25 < uint32((n&-33-65)&o)) != 0 {
		goto b
	}
	if c == 4 {
		a = d
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	q = 255
	if base.B2i32(10 <= uint32((p-48)&q))&base.B2i32(25 < uint32((p&-33-65)&q)) != 0 {
		goto b
	}
	if c == 5 {
		a = d
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	s = 255
	if base.B2i32(10 <= uint32((r-48)&s))&base.B2i32(25 < uint32((r&-33-65)&s)) != 0 {
		goto b
	}
	if c == 6 {
		a = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+6)))
	u = 255
	if base.B2i32(10 <= uint32((t-48)&u))&base.B2i32(25 < uint32((t&-33-65)&u)) != 0 {
		goto b
	}
	if c == 7 {
		a = d
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+7)))
	w = 255
	if base.B2i32(uint32((v-48)&w) < 10)|base.B2i32(uint32((v&-33-65)&w) < 26) != 0 {
		a = d
		goto a
	}
b:
	f = 0
	if c != 4 {
		a = f
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if 9 < uint32((E-48)&255) {
		a = f
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	y = 255
	if base.B2i32(10 <= uint32((x-48)&y))&base.B2i32(25 < uint32((x&-33-65)&y)) != 0 {
		a = f
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	A = 255
	if base.B2i32(10 <= uint32((z-48)&A))&base.B2i32(25 < uint32((z&-33-65)&A)) != 0 {
		a = f
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	C = 255
	a = base.B2i32(uint32((B-48)&C) < 10) | base.B2i32(uint32((B&223-65)&C) < 26)
a:
	m.StepsLeft = e
	return a
c:
	m.StepsLeft = e - 1
	D = Fn1018(m, l0)
	b = m.M
	e = m.StepsLeft
	c = D
	goto d
}
func Fn8726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var J, j, k, s, l, b, t, K, h, L, N, O, n, o, p, u int32
	var e, g, v, w, x, c, P, y, i, z, Q, R, S, q, r, A int32
	var B, C, D, T, E, f, F, U, G, H, I int32
	if l2 != 0 {
		goto e
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	j = J
	k = l1 + 2
f:
	s = j + 1
	if 5 <= uint32(j) {
		goto g
	}
	v = s
	w = k
h:
	x = v + 1
	c = w
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if P == l3 {
		goto j
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	E = T & 32767
	if uint32(E) < 16384 {
		f = c + 4
		goto b
	}
	if E != 32767 {
		f = c + 6
		goto b
	}
	f = c + 8
b:
	F = x - 1
	if 2 < F {
		x = F
		c = f
		goto i
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if U == l3 {
		goto k
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	I = H
l:
	m.StepsLeft = d
	return I
e:
	j = l2
	k = l1
	goto f
g:
	l = s
	b = k
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	t = int32(uint32(l) >> 1)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if l3 < K {
		goto n
	}
	p = l - t
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(u) < 64512 {
		goto o
	}
	if u == 65535 {
		goto p
	}
	e = p
	g = b + 6
a:
	if 5 < e {
		l = e
		b = g
		goto m
	}
	v = e
	w = g
	goto h
n:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(h) < 64512 {
		n = h
		o = b + 4
		goto c
	}
	if h == 65535 {
		goto q
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	n = O | h<<16 + 67108864
	o = b + 6
c:
	e = t
	g = o + n<<1
	goto a
q:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	n = L | N<<16
	o = b + 8
	goto c
o:
	e = p
	g = b + 4
	goto a
p:
	e = p
	g = b + 8
	goto a
j:
	y = c + 2
	i = int32(*(*int16)(unsafe.Add(a, uint32(y))))
	if i < 0 {
		goto r
	}
	z = i & 65535
	if uint32(i) < 16384 {
		q = z
		r = c + 4
		goto d
	}
	if i != 32767 {
		goto s
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = R | S<<16
	r = c + 8
d:
	A = 1
	B = r + q<<(uint(A)%32)
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if 64 <= uint32(C) {
		goto t
	}
	D = A
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	m.StepsLeft = d
	return D
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	m.StepsLeft = d
	return 2
s:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = Q | z<<16 - 1073741824
	r = c + 6
	goto d
t:
	D = int32(uint32(C)>>15) ^ 3
	goto u
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f + 2
	G = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if uint32(G) < 64 {
		I = 1
		goto l
	}
	m.StepsLeft = d
	return int32(uint32(G)>>15) ^ 3
}
func Fn8752(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, D, c, n, o, E, i, e, f, F, G, p, j, q, k, H int32
	var I, r, s, t, J, d, u, K, v, L, w, N, x, O, P, g int32
	var Q, y, z, R, S, T, A, U, B, V, C int32
	var h int64
	_ = R
	l = 0
	D = m.G0
	c = D + -64
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = base.B2i32(n < l)
	if o == l {
		goto f
	}
g:
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if f == 2147483647 {
		goto b
	}
	if f <= 28 {
		goto i
	}
	if 2147483636 < uint32(f) {
		goto b
	}
	p = (f<<1 + 23) & -16
	m.StepsLeft = b - 1
	j = Fn1061(m, p)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto b
	}
	q = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	k = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j + k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32(p-k) >> (uint(q) % 32))
e:
	if e != 0 {
		goto j
	}
	d = c
k:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if u&17 != 0 {
		g = d
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(h) < 4294967296 {
		g = d
		goto c
	}
	if h < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	P = Fn8749(m, d, base.I32_wrap_i64(h), 0, base.I32_wrap_i64(int64(uint64(h)>>32)))
	a = m.M
	b = m.StepsLeft
	g = P
c:
	Q = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(Q)
	y = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	z = 0
	m.StepsLeft = b - 1
	R = Fn8750(m, l0, g, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if S&4 == z {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = T - 4
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	B = U - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = V - 4
	if C == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if i < 0 {
		goto m
	}
	e = i >> 5
n:
	f = n + e
	if o == base.B2i32(f < e) {
		goto h
	}
	goto g
m:
	e = E
	goto n
b:
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(H)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto e
i:
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(G)
	goto e
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i&2 != 0 {
		goto o
	}
	r = I
p:
	s = 0
	if s < e {
		goto q
	}
	t = s
r:
	m.StepsLeft = b - 1
	J = Fn8749(m, c, r, e>>31&e, t)
	a = m.M
	b = m.StepsLeft
	d = J
	goto k
o:
	r = l1 + 6
	goto p
q:
	t = e
	goto r
l:
	if u&4 == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = K - 4
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	w = L - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = N - 4
	if x == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
d:
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(O)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	g = d
	goto c
}
func Fn8860(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, e, w, L, i, j, k, x, l, y, z, A, N, f, n int32
	var d, O, P, B, C, D, E, o, F, c, p, Q, g, G, q, H int32
	var r, R, I, h, J, S, K, s, T, U int32
	var t int64
	u = *(*int32)(unsafe.Add(a, _consts[102]))
	if u != 0 {
		goto d
	}
e:
	U = 0
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(U)
	m.StepsLeft = b
	return 1
d:
	v = 0
	e = u
	w = -1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+28))
	i = v
	j = w
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = j * 12
	x = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = x + 1
	if L <= l {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = 12
	A = k + z
	N = *(*int32)(unsafe.Add(a, uint32(y+k+z)))
	if N < 0 {
		k = A
		x = l
		goto h
	}
	f = A + y
	n = f + 4
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if O != 0 {
		s = i
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P - 1
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if D == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
b:
	E = *(*int32)(unsafe.Add(a, uint32(e)+20))
	o = 0
	if base.B2i32(E == o)|base.B2i32(B == o) == o {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483648
	F = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	*(*int32)(unsafe.Add(a, uint32(f+8))) = F
	c = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if c != 0 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	G = 0
	if base.B2i32(g == 25542640)|base.B2i32(g == G)|base.B2i32(g == d+60) == G {
		goto n
	}
o:
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = 0
	if base.B2i32(q == H)|base.B2i32(q == 25542640) == H {
		goto p
	}
q:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r != 0 {
		goto r
	}
s:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if I != 0 {
		goto t
	}
u:
	K = 1
	if d == 25542640 {
		s = K
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	s = K
a:
	T = *(*int32)(unsafe.Add(a, _consts[102]))
	v = s
	e = T
	w = l
	goto f
v:
	m.StepsLeft = b - 1
	Fn8591(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[102])) = 0
	goto e
i:
	if i != 0 {
		i = 0
		j = -1
		goto g
	}
	goto v
j:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p != 0 {
		goto w
	}
x:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Q != 0 {
		goto y
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
c:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto m
w:
	if p != 25542640 {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto x
z:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto A
y:
	if c == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	R = *(*int32)(unsafe.Add(a, uint32(r)+64))
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = R - 1
	goto s
t:
	h = I
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if J != 0 {
		h = J
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+64))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = S - 1
	goto u
}
func Fn8888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, R, l, S, h, n, w, r, x, T, y, U, V, i, s, z int32
	var W, X, d, j, A, t, Y, B, Z, aa, ab, ac, u, ad, k, e int32
	var c, p, q, ae, C, af, D, ag, E, ah, F, G, ai, aj, H, ak int32
	var I, al, J, am, an, K, ao, L, ap, N, v, O, aq, o, P, Q int32
	var f int32
	g = 0
	R = m.G0
	l = R - 16
	m.G0 = l
	S = *(*int32)(unsafe.Add(a, uint32(l4)))
	if g < S {
		f = g
		goto a
	}
	if l2 == 0 {
		goto i
	}
	if 0 <= l3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	f = g
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return f
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		f = g
		goto a
	}
	if l3 < h {
		goto j
	}
	if 0 < h {
		goto k
	}
l:
	f = h
	goto a
i:
	if l3 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	f = g
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 15
	f = h
	goto a
k:
	n = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w != 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U+n<<2)))
	i = V
o:
	if i&-268435456 == 1610612736 {
		goto p
	}
	if 268435455 < uint32(i) {
		goto q
	}
	if i != 0 {
		goto r
	}
	u = 25856192
s:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	k = u + 4
	e = ad
b:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	c = l2 + n<<6
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if p&16 == 0 {
		goto t
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	Q = n + 1
	if Q != h {
		n = Q
		goto m
	}
	goto l
n:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(w+n<<1))))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if x <= r {
		goto u
	}
	y = r
v:
	i = y | 1610612736
	goto o
u:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = T + (r - x)
	goto v
p:
	s = i & 268435455
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s < z {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = X + (s-z)<<1
x:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if j&64512 != 56320 {
		goto y
	}
	if uint32(j) <= 57326 {
		goto z
	}
	if uint32(j) <= 57342 {
		goto A
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	k = d + 6
	e = aa | ab<<16
	goto b
w:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = W + s<<1
	goto x
y:
	if j != 0 {
		goto B
	}
	B = d
C:
	k = d
	e = (B - d) >> 1
	goto b
B:
	A = d
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = A + 2
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if Y != 0 {
		A = t
		goto D
	}
	B = t
	goto C
z:
	k = d + 2
	e = j & 1023
	goto b
A:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	k = d + 4
	e = Z | j<<16 + 537985024
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 17
	f = 0
	goto a
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = ac + i<<2
	goto s
t:
	q = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if q == 0 {
		goto E
	}
	F = -1
	G = base.B2i32(e == F)
	if G&0|base.B2i32(e < F) == 0 {
		goto F
	}
G:
	if p&4 == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = aj - 4
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ak - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = al - 4
	if J == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
d:
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto c
E:
	if p&4 == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = ae - 4
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	D = af - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = ag - 4
	if E == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
e:
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ah)
	goto c
h:
	if p&4 == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = an - 4
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ao - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = ap - 4
	if N == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
f:
	if e == -1 {
		goto H
	}
	o = e
I:
	if o <= 1023 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	P = 65512
K:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o + 1
	goto c
F:
	if G|0 != 0 {
		goto h
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(q+e<<1))))
	if ai == 0 {
		goto h
	}
	goto G
H:
	v = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = v + 2
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(q+v))))
	if aq != 0 {
		v = O
		goto L
	}
	o = (O - 2) >> 1
	goto I
J:
	P = o<<5 | 8
	goto K
}
func Fn8920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, j, k, l, z, n, g, c, o, A, d, p, q, r int32
	var s, B, t, u, C, v, w, h, x, i, y int32
	if l2&192 != 128 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e <= 0 {
		goto a
	}
	f = e - 1
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f))))
	if uint32((b+62)&255) <= 50 {
		goto d
	}
	if base.B2i32(f <= 0)|base.B2i32(-65 < base.I32_extend8_s(b)) != 0 {
		goto a
	}
	n = l2 & 63
	g = e - 2
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	if uint32((c+32)&255) <= 20 {
		goto e
	}
	if base.B2i32(g <= 0)|base.B2i32(-65 < base.I32_extend8_s(c)) != 0 {
		goto a
	}
	t = e - 3
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+t))))
	if 4 < uint32((u+16)&255) {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[104]))))
	v = u & 7
	if int32(uint32(C)>>(uint(v)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	w = c<<12&258048 | v<<18
	h = w | (b<<6&4032 | n)
	x = 65534
	if base.B2i32(uint32(h) < 64976)|1|(base.B2i32(h&x != x)|base.B2i32(1114111 < uint32(w)))&base.B2i32(65008 <= uint32(h)) != 0 {
		i = h
		goto b
	}
	return 1114111
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	return 65533
b:
	return i
a:
	i = 65533
	goto b
d:
	if uint32(b) <= 223 {
		goto f
	}
	if uint32(b) <= 239 {
		goto g
	}
	k = b & 7
	l = int32(uint32(l2)>>4)&11 + 25857296
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if int32(uint32(z)>>(uint(k)%32))&1 == 0 {
		goto a
	}
	y = f
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return l2&63 | b<<6 - 12288
g:
	j = 5
	k = int32(uint32(l2)>>(uint(j)%32)) & j
	l = b&15 + 8578932
	goto h
e:
	if uint32(c) <= 239 {
		goto i
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>4))+uint32(_consts[104]))))
	if int32(uint32(B)>>(uint(c&7)%32))&1 == 0 {
		goto a
	}
	y = g
	goto c
i:
	o = c & 15
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[105]))))
	if int32(uint32(A)>>(uint(int32(uint32(b)>>5))%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	d = b<<6&4032 | o<<12 | n
	if base.B2i32(uint32(d) < 64976)|1 != 0 {
		i = d
		goto b
	}
	p = 65535
	q = 65534
	if d&q == q {
		goto j
	}
	r = d
k:
	if uint32(d) < 65008 {
		goto l
	}
	s = r
m:
	return s
j:
	r = p
	goto k
l:
	s = p
	goto m
}
func Fn9004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, b1, ay, az, C, D, b2, b3, aA, E, F, aB, aC, c, q, G int32
	var H, g, b4, aD, aE, I, aF, J, K, L, aG, r, N, O, aH, aI int32
	var aJ, d, P, aK, aL, aM, aN, aO, Q, R, aP, aQ, h, aR, S, T int32
	var U, b5, aS, aT, aU, aV, V, W, aW, aX, s, X, aY, aZ, i, t int32
	var a0, a1, j, a2, a3, a4, a5, a6, u, a7, a8, a9, Y, Z, b6, b7 int32
	var ba, aa, ab, bb, bc, e, v, ac, ad, k, b8, bd, be, ae, bf, af int32
	var ag, ah, bg, w, ai, aj, bh, bi, bj, f, ak, bk, bl, bm, bn, bo int32
	var al, am, bp, bq, l, br, an, ao, ap, b9, bs, bt, bu, bv, aq, ar int32
	var bw, bx, x, as, by, bz, n, y, bA, bB, o, bC, bD, bE, bF, bG int32
	var z, bH, bI, ca, bJ, bK, bL, bM, bN, bO, bP, at, bQ, au, cb, bR int32
	var cc, cd, bS, A, ce, cf, cg, bT, av, aw, ax, bU, ch, ci, cj, bV int32
	var ck, cl, bW, bX, cm, cn, co, cp, p int32
	var bY, cq, bZ, b0 int64
	B = 0
	b1 = *(*int32)(unsafe.Add(b, uint32(l3)))
	if B < b1 {
		p = B
		goto a
	}
	ay = 25858272
	az = 0
	C = *(*int32)(unsafe.Add(b, _consts[106]))
	if C == -1 {
		goto k
	}
	D = l0 + 100
	b2 = int32(*(*int8)(unsafe.Add(b, uint32(l0)+104)))
	b3 = int32(*(*int8)(unsafe.Add(b, uint32(l0)+105)))
	if b3 <= b2 {
		goto l
	}
	aO = C
	Q = az
	R = 25858276
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = ay + Q*384
	aQ = 0
	h = aO
	aR = 24
	S = R
	T = aQ
	U = aQ
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b5 = base.B2i32(31 < h)
	aS = b5 << 2
	aT = *(*int32)(unsafe.Add(b, uint32(aS+(aP+T<<5))))
	if aT == -1 {
		goto o
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(aT+D))))
	if aU == 0 {
		goto p
	}
	V = 0
	W = aS + S
	aW = aU
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = base.I32_extend8_s(aW)
	if aX < V {
		goto r
	}
	s = aX
s:
	X = *(*int32)(unsafe.Add(b, uint32(W)))
	aY = base.B2i32(X == -1)
	if X == -1 {
		i = s
		t = aY
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(X+D))))
	if aZ != 0 {
		V = s
		W = W + 4
		aW = aZ
		goto q
	}
	i = s
	t = aY
b:
	if 31 < h {
		goto t
	}
	a0 = h
u:
	a1 = t & base.B2i32(U < i)
	if a1 != 0 {
		goto v
	}
	j = aR
w:
	if a1 != 0 {
		goto x
	}
	a2 = U
y:
	a3 = T + 1
	a4 = *(*int32)(unsafe.Add(b, uint32(aP+a3<<5)))
	if a4 != -1 {
		h = a4
		aR = j
		S = S + 32
		T = a3
		U = a2
		goto n
	}
	a5 = Q + 1
	a6 = *(*int32)(unsafe.Add(b, uint32(a5*384)+uint32(_consts[106])))
	if a6 == -1 {
		u = j
		goto c
	}
	if j == 24 {
		aO = a6
		Q = a5
		R = R + 384
		goto m
	}
	u = j
c:
	a7 = u
z:
	a8 = 25859424
	a9 = 0
	Y = *(*int32)(unsafe.Add(b, _consts[107]))
	if Y == -1 {
		goto A
	}
	Z = l0 + 100
	b6 = int32(*(*int8)(unsafe.Add(b, uint32(l0)+104)))
	b7 = int32(*(*int8)(unsafe.Add(b, uint32(l0)+105)))
	if b7 <= b6 {
		goto B
	}
	bo = Y
	al = a9
	am = 25859428
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = a8 + al*384
	bq = 0
	l = bo
	br = 24
	an = am
	ao = bq
	ap = bq
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b9 = base.B2i32(31 < l)
	bs = b9 << 2
	bt = *(*int32)(unsafe.Add(b, uint32(bs+(bp+ao<<5))))
	if bt == -1 {
		goto E
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(bt+Z))))
	if bu == 0 {
		goto F
	}
	aq = 0
	ar = bs + an
	bw = bu
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bx = base.I32_extend8_s(bw)
	if bx < aq {
		goto H
	}
	x = bx
I:
	as = *(*int32)(unsafe.Add(b, uint32(ar)))
	by = base.B2i32(as == -1)
	if as == -1 {
		n = x
		y = by
		goto d
	}
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(as+Z))))
	if bz != 0 {
		aq = x
		ar = ar + 4
		bw = bz
		goto G
	}
	n = x
	y = by
d:
	if 31 < l {
		goto J
	}
	bA = l
K:
	bB = y & base.B2i32(ap < n)
	if bB != 0 {
		goto L
	}
	o = br
M:
	if bB != 0 {
		goto N
	}
	bC = ap
O:
	bD = ao + 1
	bE = *(*int32)(unsafe.Add(b, uint32(bp+bD<<5)))
	if bE != -1 {
		l = bE
		br = o
		an = an + 32
		ao = bD
		ap = bC
		goto D
	}
	bF = al + 1
	bG = *(*int32)(unsafe.Add(b, uint32(bF*384)+uint32(_consts[107])))
	if bG == -1 {
		z = o
		goto e
	}
	if o == 24 {
		bo = bG
		al = bF
		am = am + 384
		goto C
	}
	z = o
e:
	bH = z
P:
	switch bH - 7 {
	case 0:
		goto Q
	default:
		au = B
	case 11:
		goto R
	}
S:
	cb = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+141)))
	bR = 0
	cc = *(*int32)(unsafe.Add(b, uint32(l0)))
	cd = *(*int32)(unsafe.Add(b, uint32(cc)+160))
	m.StepsLeft = a - 1
	bY = m.T0[cd].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, l1, bR, bR, l3)
	b = m.M
	a = m.StepsLeft
	bS = l1 + 1
	if bS < l1 {
		goto f
	}
	A = 0
	ce = *(*int32)(unsafe.Add(b, uint32(l0)))
	cf = *(*int32)(unsafe.Add(b, uint32(ce)+160))
	m.StepsLeft = a - 1
	cq = m.T0[cf].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, bS, A, A, l3)
	b = m.M
	a = m.StepsLeft
	cg = *(*int32)(unsafe.Add(b, uint32(l3)))
	if A < cg {
		p = A
		goto a
	}
	bZ = 32
	b0 = base.I64_rem_s((bY<<(uint(bZ)%64)+4294967296)>>(uint(bZ)%64)+1, int64(7))
	switch a7 - 3 {
	case 0:
		goto T
	default:
		p = l1
	case 2:
		goto U
	}
a:
	m.StepsLeft = a
	return p
f:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 1
	m.StepsLeft = a
	return 0
k:
	a7 = 24
	goto z
l:
	aA = C
	E = 25858276
	F = az
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = ay + F*384
	aC = 0
	c = aA
	q = 24
	G = E
	H = aC
	g = aC
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b4 = base.B2i32(31 < c)
	aD = b4 << 2
	aE = *(*int32)(unsafe.Add(b, uint32(aD+(aB+H<<5))))
	if aE == -1 {
		goto X
	}
	I = 0
	aF = aE
	J = aD + G
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*int8)(unsafe.Add(b, uint32(aF+D))))
	if K == 0 {
		d = q
		P = g
		goto g
	}
	if K < I {
		goto Z
	}
	L = K
aa:
	aG = *(*int32)(unsafe.Add(b, uint32(J)))
	if aG != -1 {
		I = L
		aF = aG
		J = J + 4
		goto Y
	}
	r = L
ab:
	if r <= g {
		d = q
		P = g
		goto g
	}
	N = c & 31
	if N == 5 {
		goto ac
	}
	O = N
ad:
	if 31 < c {
		goto ae
	}
	aH = c
af:
	if O != N {
		goto ag
	}
	aI = r
ah:
	if 31 < c {
		goto ai
	}
	aJ = r
aj:
	d = aH
	P = aJ
g:
	aK = H + 1
	aL = *(*int32)(unsafe.Add(b, uint32(aB+aK<<5)))
	if aL != -1 {
		c = aL
		q = d
		G = G + 32
		H = aK
		g = P
		goto W
	}
	aM = F + 1
	aN = *(*int32)(unsafe.Add(b, uint32(aM*384)+uint32(_consts[106])))
	if aN == -1 {
		u = d
		goto c
	}
	if d == 24 {
		aA = aN
		E = E + 384
		F = aM
		goto V
	}
	u = d
	goto c
X:
	r = 0
	goto ab
Z:
	L = I
	goto aa
ac:
	O = q
	goto ad
ae:
	aH = O
	goto af
ag:
	aI = g
	goto ah
ai:
	aJ = aI
	goto aj
o:
	i = 0
	t = 1
	goto b
p:
	aV = 0
	i = aV
	t = aV
	goto b
r:
	s = V
	goto s
t:
	a0 = h & 31
	goto u
v:
	j = a0
	goto w
x:
	a2 = i
	goto y
h:
	bP = 7
	at = base.I32_rem_s(bO, bP)
	if at < 0 {
		goto ak
	}
	bQ = at
al:
	au = bQ
	goto S
R:
	bM = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	bN = bM - 1
	if bN < bM {
		bO = bN
		goto h
	}
	goto f
Q:
	bI = 0
	ca = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+141)))
	bJ = int32(uint32(ca)>>3) & 15
	bK = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	bL = bK - bJ
	if base.B2i32(bI-bJ < bI) == base.B2i32(bL < bK) {
		bO = bL
		goto h
	}
	goto f
A:
	bH = 24
	goto P
B:
	ba = Y
	aa = 25859428
	ab = a9
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = a8 + ab*384
	bc = 0
	e = ba
	v = 24
	ac = aa
	ad = bc
	k = bc
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b8 = base.B2i32(31 < e)
	bd = b8 << 2
	be = *(*int32)(unsafe.Add(b, uint32(bd+(bb+ad<<5))))
	if be == -1 {
		goto ao
	}
	ae = 0
	bf = be
	af = bd + ac
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = int32(*(*int8)(unsafe.Add(b, uint32(bf+Z))))
	if ag == 0 {
		f = v
		ak = k
		goto i
	}
	if ag < ae {
		goto aq
	}
	ah = ag
ar:
	bg = *(*int32)(unsafe.Add(b, uint32(af)))
	if bg != -1 {
		ae = ah
		bf = bg
		af = af + 4
		goto ap
	}
	w = ah
as:
	if w <= k {
		f = v
		ak = k
		goto i
	}
	ai = e & 31
	if ai == 5 {
		goto at
	}
	aj = ai
au:
	if 31 < e {
		goto av
	}
	bh = e
aw:
	if aj != ai {
		goto ax
	}
	bi = w
ay:
	if 31 < e {
		goto az
	}
	bj = w
aA:
	f = bh
	ak = bj
i:
	bk = ad + 1
	bl = *(*int32)(unsafe.Add(b, uint32(bb+bk<<5)))
	if bl != -1 {
		e = bl
		v = f
		ac = ac + 32
		ad = bk
		k = ak
		goto an
	}
	bm = ab + 1
	bn = *(*int32)(unsafe.Add(b, uint32(bm*384)+uint32(_consts[107])))
	if bn == -1 {
		z = f
		goto e
	}
	if f == 24 {
		ba = bn
		aa = aa + 384
		ab = bm
		goto am
	}
	z = f
	goto e
ao:
	w = 0
	goto as
aq:
	ah = ae
	goto ar
at:
	aj = v
	goto au
av:
	bh = aj
	goto aw
ax:
	bi = k
	goto ay
az:
	bj = bi
	goto aA
E:
	n = 0
	y = 1
	goto d
F:
	bv = 0
	n = bv
	y = bv
	goto d
H:
	x = aq
	goto I
J:
	bA = l & 31
	goto K
L:
	o = bA
	goto M
N:
	bC = n
	goto O
ak:
	bQ = at + bP
	goto al
U:
	ck = *(*int32)(unsafe.Add(b, uint32(l0)))
	cl = *(*int32)(unsafe.Add(b, uint32(ck)+140))
	m.StepsLeft = a - 1
	bW = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	bX = 0
	cm = *(*int32)(unsafe.Add(b, uint32(l3)))
	if bX < cm {
		p = bX
		goto a
	}
	if bW != 0 {
		goto j
	}
	cn = *(*int32)(unsafe.Add(b, uint32(l0)))
	co = *(*int32)(unsafe.Add(b, uint32(cn)+80))
	m.StepsLeft = a - 1
	cp = m.T0[co].(func(*base.Module, int32, int32) int32)(m, l0, 3)
	b = m.M
	a = m.StepsLeft
	if l2 < cp {
		goto j
	}
	m.StepsLeft = a
	return l1 + 1
T:
	if b0 < 0 {
		goto aB
	}
	bT = 1
aC:
	av = (base.I32_wrap_i64(b0)+bT)&255 - int32(uint32(cb)>>3)&15
	if av < 0 {
		goto aD
	}
	aw = av
aE:
	ax = 7 - aw
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+143)))
	if l2 == 1 {
		goto aF
	}
	ch = *(*int32)(unsafe.Add(b, uint32(l0)))
	ci = *(*int32)(unsafe.Add(b, uint32(ch)+80))
	m.StepsLeft = a - 1
	cj = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, l0, 3)
	b = m.M
	a = m.StepsLeft
	if l2 < cj {
		goto aG
	}
	if bU <= ax {
		goto aH
	}
	bV = 1
aI:
	m.StepsLeft = a
	return l1 + base.B2i32(base.I32_wrap_i64(cq) <= base.I32_wrap_i64(bY)+(l2*7+au)+ax+bV-7)
aB:
	bT = 8
	goto aC
aD:
	aw = av + 7
	goto aE
aF:
	m.StepsLeft = a
	return l1 - base.B2i32(au < aw)&base.B2i32(bU <= ax)
aG:
	m.StepsLeft = a
	return l1
aH:
	bV = -6
	goto aI
j:
	if l2 == 1 {
		p = l1 - base.B2i32(bW != 0)
		goto a
	}
	m.StepsLeft = a
	return l1
}
func Fn9013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, as, d, at, F, G, i, au, o, H, av, s, t, aw, k, u int32
	var I, v, J, ax, ay, az, aA, e, aB, aC, K, aD, L, aE, aF, aG int32
	var N, O, w, c, aH, P, p, f, x, aI, y, aJ, z, Q, A, B int32
	var R, aK, S, T, U, V, W, X, Y, g, h, Z, aL, aa, aM, ab int32
	var aN, ac, aO, q, aP, aQ, aR, aS, ad, ae, af, aT, aU, aV, ag, aW int32
	var ah, aX, ai, aY, aZ, r, j, a0, aj, ak, al, a1, a2, am, a3, an int32
	var a4, ao, a5, ap, a6, l, C, aq, D, ar, n int32
	_, _, _, _ = aA, aD, aE, a1
	E = 0
	as = m.G0
	d = as - 112
	m.G0 = d
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	if E < at {
		n = E
		goto a
	}
	F = 0
	m.StepsLeft = b - 1
	G = Fn899(m, l1, 25862796, 25863612, F)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 25543456
	i = d + 76
	au = m.G0
	o = au - 32
	m.G0 = o
	H = *(*int32)(unsafe.Add(a, _consts[108]))
	if H == 0 {
		goto g
	}
	s = H
h:
	if i == s {
		goto i
	}
	t = d + 80
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aw != 2 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if k == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+8))
	I = 0
	if base.B2i32(u == I)|base.B2i32(u == 25542640) == I {
		goto j
	}
k:
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = 0
	if base.B2i32(v == J)|base.B2i32(v == 25542640) == J {
		goto l
	}
m:
	if k == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
c:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ax)
	m.StepsLeft = b - 1
	Fn8478(m, t, s+4)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = o + 32
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+48))
	m.StepsLeft = b - 1
	aA = m.T0[az].(func(*base.Module, int32, int32) int32)(m, G, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto n
	}
	aB = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	aC = 64
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(aC)
	K = 0
	m.StepsLeft = b - 1
	aD = Fn8749(m, e, d+12, K, 1)
	a = m.M
	b = m.StepsLeft
	L = 25861446
	m.StepsLeft = b - 1
	aE = Fn8749(m, e, L, K, 9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	switch aF {
	case 0:
		w = 8637602
		goto d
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
a:
	m.G0 = d + 112
	m.StepsLeft = b
	return n
g:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 0
	m.StepsLeft = b - 1
	av = Fn8475(m, o+28)
	a = m.M
	b = m.StepsLeft
	s = av
	goto h
j:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25543456
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if a6 != 2 {
		n = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if l == 0 {
		n = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = 0
	if base.B2i32(C == aq)|base.B2i32(C == 25542640) == aq {
		goto q
	}
r:
	D = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ar = 0
	if base.B2i32(D == ar)|base.B2i32(D == 25542640) == ar {
		goto s
	}
t:
	if l == 25542640 {
		n = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	n = e
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto b
d:
	c = d + 12
	m.StepsLeft = b - 1
	aH = Fn8947(m, w)
	a = m.M
	b = m.StepsLeft
	P = 2
	p = *(*int32)(unsafe.Add(a, uint32(aH<<(uint(P)%32))+uint32(_consts[109])))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if p != 0 {
		goto u
	}
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if r < 0 {
		goto v
	}
	j = r >> 5
w:
	if j != 0 {
		goto x
	}
	am = r
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if am&4 == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = a3 - 4
	a4 = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	if ao != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = a5 - 4
	if ap == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	goto b
o:
	w = d + 95
	goto d
p:
	aG = *(*int32)(unsafe.Add(a, uint32(i)+28))
	N = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if N != 0 {
		goto z
	}
	O = 8637602
A:
	w = O
	goto d
z:
	O = N
	goto A
u:
	m.StepsLeft = b - 1
	f = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	x = 0
	m.StepsLeft = b - 1
	aI = Fn8754(m, c, f, f, x, x, x)
	a = m.M
	b = m.StepsLeft
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if aI != 0 {
		goto B
	}
	if y&4 == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = aV - 4
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = aW - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = aX - 4
	if ai == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
f:
	aY = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aY)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto e
B:
	if 0 < f {
		goto C
	}
	af = y
D:
	aT = af&31 | f<<5
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aT)
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	aU = ae | 65504
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aU)
	goto e
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y&2 != 0 {
		goto F
	}
	z = aJ
G:
	Q = f & 7
	if Q == 0 {
		goto H
	}
	A = p
	B = z
	R = Q
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(aK)
	S = B + 2
	T = 1
	U = A + T
	V = R - T
	if V != 0 {
		A = U
		B = S
		R = V
		goto I
	}
	W = U
	X = S
	Y = f & -8
J:
	if 8 <= uint32(f) {
		goto K
	}
L:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if 1023 < uint32(f) {
		goto E
	}
	af = ae
	goto D
F:
	z = d + 18
	goto G
H:
	W = p
	X = z
	Y = f
	goto J
K:
	g = W
	h = X
	Z = Y + 8
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aL)
	aa = 2
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	*(*uint16)(unsafe.Add(a, uint32(h+aa))) = uint16(aM)
	ab = 4
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(g+aa))))
	*(*uint16)(unsafe.Add(a, uint32(h+ab))) = uint16(aN)
	ac = 6
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	*(*uint16)(unsafe.Add(a, uint32(h+ac))) = uint16(aO)
	q = 8
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g+ab))))
	*(*uint16)(unsafe.Add(a, uint32(h+q))) = uint16(aP)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	*(*uint16)(unsafe.Add(a, uint32(h+10))) = uint16(aQ)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g+ac))))
	*(*uint16)(unsafe.Add(a, uint32(h+12))) = uint16(aR)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	*(*uint16)(unsafe.Add(a, uint32(h+14))) = uint16(aS)
	ad = Z - q
	if q < ad {
		g = g + q
		h = h + 16
		Z = ad
		goto M
	}
	goto L
v:
	j = aZ
	goto w
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r&2 != 0 {
		goto N
	}
	aj = a0
O:
	ak = 0
	if ak < j {
		goto P
	}
	al = ak
Q:
	m.StepsLeft = b - 1
	a1 = Fn8749(m, e, aj, j>>31&j, al)
	a = m.M
	b = m.StepsLeft
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	am = a2
	goto y
N:
	aj = d + 18
	goto O
P:
	al = j
	goto Q
q:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto t
}
func Fn9074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ag, d, ah, ai, aj, y, z, h, c, ak, e, s, al, t, am int32
	var u, A, v, w, B, an, C, D, E, F, G, H, I, f, g, J int32
	var ao, K, ap, L, aq, N, ar, p, as, at, au, av, O, P, Q, aw int32
	var ax, ay, R, az, S, aA, T, aB, aC, aD, aE, j, aF, aG, aH, aI int32
	var aJ, aK, k, U, aL, V, W, x, aM, X, q, aN, Y, Z, r, aO int32
	var aP, aQ, aR, aa, aS, ab, aT, ac, l, aU, aV, i, aW, aX, ad, aY int32
	var ae, aZ, af, n int32
	_, _ = aO, aP
	o = 0
	ag = m.G0
	d = ag - 128
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o < ah {
		n = o
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch ai {
	case 0:
		h = 8637602
		goto d
	case 1:
		goto h
	case 2:
		goto i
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
	m.G0 = d + 128
	m.StepsLeft = b
	return n
d:
	c = d - -64
	ak = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if h != 0 {
		goto j
	}
e:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aC&1 != 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	m.StepsLeft = b - 1
	j = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, -1, l3)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		i = o
		goto g
	}
	if l2 == 0 {
		goto l
	}
	aI = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	m.StepsLeft = b - 1
	k = m.T0[aK].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, j, d, l3)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aQ&4 == 0 {
		l = k
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = aR - 4
	aS = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aS - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		l = k
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = aT - 4
	if ac == 25542640 {
		l = k
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	l = k
b:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	i = l
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aW&4 == 0 {
		n = i
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = aX - 4
	aY = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = aY - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		n = i
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = aZ - 4
	if af == 25542640 {
		n = i
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	n = i
	goto a
h:
	h = l1 + 19
	goto d
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	y = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if y != 0 {
		goto o
	}
	z = 8637602
p:
	h = z
	goto d
o:
	z = y
	goto p
j:
	m.StepsLeft = b - 1
	e = Fn1018(m, h)
	a = m.M
	b = m.StepsLeft
	s = 0
	m.StepsLeft = b - 1
	al = Fn8754(m, c, e, e, s, s, s)
	a = m.M
	b = m.StepsLeft
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if al != 0 {
		goto q
	}
	if t&4 == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = ay - 4
	az = *(*int32)(unsafe.Add(a, uint32(R)))
	S = az - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = aA - 4
	if T == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
f:
	aB = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aB)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto e
q:
	if 0 < e {
		goto r
	}
	Q = t
s:
	aw = Q&31 | e<<5
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aw)
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	ax = P | 65504
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ax)
	goto e
r:
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t&2 != 0 {
		goto u
	}
	u = am
v:
	A = e & 7
	if A == 0 {
		goto w
	}
	v = h
	w = u
	B = A
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(an)
	C = w + 2
	D = 1
	E = v + D
	F = B - D
	if F != 0 {
		v = E
		w = C
		B = F
		goto x
	}
	G = E
	H = C
	I = e & -8
y:
	if 8 <= uint32(e) {
		goto z
	}
A:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if 1023 < uint32(e) {
		goto t
	}
	Q = P
	goto s
u:
	u = c + 6
	goto v
w:
	G = h
	H = u
	I = e
	goto y
z:
	f = G
	g = H
	J = I + 8
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ao)
	K = 2
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	*(*uint16)(unsafe.Add(a, uint32(g+K))) = uint16(ap)
	L = 4
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f+K))))
	*(*uint16)(unsafe.Add(a, uint32(g+L))) = uint16(aq)
	N = 6
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	*(*uint16)(unsafe.Add(a, uint32(g+N))) = uint16(ar)
	p = 8
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+L))))
	*(*uint16)(unsafe.Add(a, uint32(g+p))) = uint16(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f+N))))
	*(*uint16)(unsafe.Add(a, uint32(g+12))) = uint16(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+14))) = uint16(av)
	O = J - p
	if p < O {
		f = f + p
		g = g + 16
		J = O
		goto B
	}
	goto A
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	i = o
	goto g
l:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	m.StepsLeft = b - 1
	aH = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, j, 0, l3)
	a = m.M
	b = m.StepsLeft
	l = aH
	goto b
m:
	U = 0
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	W = base.I32_extend16_s(V)
	if W < U {
		goto C
	}
	x = W >> 5
D:
	if x <= 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if V&2 != 0 {
		goto E
	}
	X = aM
F:
	q = U
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(X+q))))
	if aN != 47 {
		goto H
	}
	Z = q >> 1
	if Z < 0 {
		goto c
	}
	r = 0
	m.StepsLeft = b - 1
	aO = Fn8759(m, d, r, Z+1, r, r, r)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	aP = Fn9063(m, d, l2)
	a = m.M
	b = m.StepsLeft
	goto n
C:
	x = aL
	goto D
E:
	X = d + 6
	goto F
H:
	Y = q + 2
	if x<<1 != Y {
		q = Y
		goto G
	}
	goto c
	goto c
}
func Fn9125(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, o, P, p, q, r, s, f, t, u, c, Q, h, v, i int32
	var R, w, x, S, y, j, z, A, k, l, B, T, C, U, D, e int32
	var d, E, V, W, X, Y, Z, aa, ab, F, G, H, I, n, ac, J int32
	var ad, ae, af, ag, K, g, L int32
	var ah int64
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = base.I32_div_s(o*P, int32(100))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q < p {
		goto f
	}
	r = q
g:
	s = O - (o + r)
	if s <= 0 {
		goto a
	}
	f = s
	t = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = u * 12
	v = u
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = v + 1
	if Q <= i {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	w = 12
	x = h + w
	S = *(*int32)(unsafe.Add(a, uint32(R+h+w)))
	if S < 0 {
		h = x
		v = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto c
	}
	e = x + y
j:
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if V == 0 {
		goto k
	}
l:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if X != 0 {
		goto m
	}
n:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 <= aa {
		goto o
	}
p:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = ac - 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	if J != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad - 1
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
d:
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ah + 1
	K = f - 1
	if K == 0 {
		goto a
	}
	g = K
b:
	L = t + 1
	if L != 10 {
		f = g
		t = L
		goto h
	}
a:
	m.StepsLeft = b
	return
f:
	r = p
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	j = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j < z {
		goto r
	}
	A = j
s:
	k = 0
	l = j
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == A {
		goto a
	}
	B = k + 1
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	C = l + 12
	U = *(*int32)(unsafe.Add(a, uint32(T+l)))
	if U < 0 {
		k = B
		l = C
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B - 1
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D == 0 {
		goto a
	}
	e = D + C - 12
	goto j
r:
	A = z
	goto s
k:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d == W {
		g = f
		goto b
	}
	goto l
m:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Y != 1 {
		g = f
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Z != 0 {
		g = f
		goto b
	}
	goto n
o:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ab - 1
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
e:
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = 0
	if base.B2i32(I == n)|base.B2i32(F == n) == n {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 2147483648
	goto p
u:
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	goto v
q:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn9415(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, r, G, H, h, I, s, J, t, K, L, u, i, j, k, N int32
	var O, v, e, P, Q, w, l, n, o, c, f, x, y, z, A, B int32
	var g, p, d, C int32
	var q, D, E, F, R int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	q = base.I64_extend_i32_s(b) - 1
	D = q * 365
	if 0 < b {
		r = base.I32_wrap_i64(q)
		G = base.I32_div_u_s(r, int32(400))
		H = base.I32_div_u_s(r, int32(100))
		E = base.I64_extend_i32_u(G) + (D + int64(uint64(q)>>2)&1073741823) + 1721423
		F = base.I64_extend_i32_u(H)
	} else {
		h = 0 - b
		I = base.I32_div_u_s(h, int32(400))
		s = -1
		J = base.I32_div_u_s(h, int32(100))
		E = base.I64_extend_i32_s(1721422-int32(uint32(h)>>2)) + base.I64_extend_i32_s(I^s) + D
		F = base.I64_extend_i32_s(J ^ s)
	}
	t = b & 3
	if t != 0 {
		i = 0
	} else {
		K = base.I32_rem_s(b, int32(100))
		if K != 0 {
			i = 12
		} else {
			L = base.I32_rem_s(b, int32(400))
			if L != 0 {
				u = 0
			} else {
				u = 12
			}
			i = u
		}
	}
	R = int64(*(*int16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[110]))))
	j = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_convert_i32_s(l1), base.F64_add(base.F64_convert_i64_s(R+(E-F)+3), float64(-0.5))))
	if j <= 79 {
		k = b - 1
		if k&3 != 0 {
			e = 30
		} else {
			N = base.I32_rem_s(k, int32(100))
			if N != 0 {
				e = 31
			} else {
				O = base.I32_rem_s(k, int32(400))
				if O != 0 {
					v = 30
				} else {
					v = 31
				}
				e = v
			}
		}
		n = e
		o = b - 79
		c = j + e + 255
	} else {
		if t != 0 {
			l = 30
		} else {
			P = base.I32_rem_s(b, int32(100))
			if P != 0 {
				l = 31
			} else {
				Q = base.I32_rem_s(b, int32(400))
				if Q != 0 {
					w = 30
				} else {
					w = 31
				}
				l = w
			}
		}
		n = l
		o = b - 78
		c = j - 80
	}
	if c < n {
		g = 0
		p = c
	} else {
		f = c - n
		if f <= 154 {
			x = 31
			y = base.I32_div_s(base.I32_extend16_s(f), x)
			g = y&65535 + 1
			p = base.I32_extend16_s(f - y*x)
		} else {
			z = f - 155
			A = 30
			B = base.I32_div_u_s(z, A)
			g = B + 6
			p = z - B*A
		}
	}
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	C = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+101)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = g
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p + d
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c + d
	return
}
func Fn9480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, J, K, c, e, L, f, g, N, v, h, i, w, x, y, j int32
	var k, O, z, l, n, o, P, A, B, p, q, C, D, E, F, r int32
	var s, Q, G, H, t, R, I, u, S, T int32
	d = 0
	J = *(*int32)(unsafe.Add(b, uint32(l4)))
	if J <= d {
		goto e
	}
	I = -1
f:
	m.StepsLeft = a
	return I
a:
	T = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a
	return T
c:
	S = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a
	return S + u
e:
	if base.B2i32(4294967264 < uint32(l3-32))&base.B2i32(4294967284 <= uint32(l2-13)) == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if base.B2i32(K < 2)|base.B2i32(c <= 0) != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	L = *(*int32)(unsafe.Add(b, uint32(e+c<<2-4)))
	if L != -2147483391 {
		goto b
	}
	if l1 <= -32769 {
		goto h
	}
	if l1 <= 32767 {
		goto i
	}
	j = e
	k = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*int32)(unsafe.Add(b, uint32(j)))
	if O != 0 {
		u = k
		goto c
	}
	z = k + 1
	if c != z {
		j = j + 4
		k = z
		goto j
	}
b:
	if c <= 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l1 <= -32769 {
		goto k
	}
	if l1 <= 32767 {
		goto l
	}
	r = c<<2 + l - 4
	s = c + 1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = *(*int32)(unsafe.Add(b, uint32(r)))
	if Q != 0 {
		goto n
	}
	G = 1
	H = s - G
	if uint32(G) < uint32(H) {
		r = r - 4
		s = H
		goto m
	}
	goto a
g:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
	m.StepsLeft = a
	return -1
h:
	f = e
	g = d
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(f)))
	if N == -2147483391 {
		u = g
		goto c
	}
	v = g + 1
	if c != v {
		f = f + 4
		g = v
		goto o
	}
	goto b
i:
	h = e
	i = d
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(h)))
	if w <= l2<<8|l1<<16|l3 {
		goto q
	}
	x = 0
r:
	if x != 0 {
		u = i
		goto c
	}
	y = i + 1
	if c != y {
		h = h + 4
		i = y
		goto p
	}
	goto b
q:
	x = w
	goto r
d:
	R = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	I = t + R
	goto f
s:
	t = q - 2
	goto d
n:
	t = s - 2
	goto d
t:
	t = o - 2
	goto d
k:
	n = c<<2 + l - 4
	o = c + 1
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = *(*int32)(unsafe.Add(b, uint32(n)))
	if P == -2147483391 {
		goto t
	}
	A = 1
	B = o - A
	if uint32(A) < uint32(B) {
		n = n - 4
		o = B
		goto u
	}
	goto a
l:
	p = c<<2 + l - 4
	q = c + 1
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(p)))
	if C <= l2<<8|l1<<16|l3 {
		goto w
	}
	D = 0
x:
	if D != 0 {
		goto s
	}
	E = 1
	F = q - E
	if uint32(E) < uint32(F) {
		p = p - 4
		q = F
		goto v
	}
	goto a
w:
	D = C
	goto x
}
func Fn9504(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, d, e, q, I, J, r, K, L, au, s, N, av, t, O, aw int32
	var P, g, Q, c, k, ax, l, u, j, R, S, v, w, T, ay, x int32
	var U, az, V, h, aA, i, W, X, y, Y, Z, aB, aC, aa, aD, n int32
	var aE, ab, ac, aF, ad, aG, ae, aH, aI, aJ, o, z, af, ag, A, ah int32
	var ai, aK, B, aj, aL, C, ak, aM, al, aN, aO, aP, aQ, p, aR, D int32
	var f, E, am, an, F, ao, ap, aS, G, aq, aT, H, ar, aU, as int32
	var aV, aW int64
	at = m.G0
	d = at - 32
	m.G0 = d
	if l0 == l1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+52))
	I = 0
	if base.B2i32(q == I)|base.B2i32(q == 25542640) == I {
		goto l
	}
m:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 0 < J {
		goto n
	}
o:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aw == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if P == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
d:
	if e == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
q:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(aN)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aO)
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return l0
l:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	r = 0
	K = J
	L = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(au+r)))
	N = 0
	if base.B2i32(s == N)|base.B2i32(s == 25542640) == N {
		goto s
	}
	t = K
t:
	O = L + 1
	if O < t {
		r = r + 4
		K = t
		L = O
		goto r
	}
	goto o
s:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = av
	goto t
e:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	aR = 17
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(aR)
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	D = d + 12
	*(*int32)(unsafe.Add(a, uint32(D))) = 25879776
	f = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if f != 0 {
		goto u
	}
v:
	goto b
w:
	aP = 17
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(aP)
	aQ = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(aQ)
	goto e
p:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	m.StepsLeft = b - 1
	c = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if c == Q {
		goto w
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	l = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if l != 0 {
		goto x
	}
	u = 8637602
y:
	m.StepsLeft = b - 1
	j = Fn1018(m, u)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto z
	}
A:
	if l != 0 {
		goto a
	}
B:
	aV = *(*int64)(unsafe.Add(a, uint32(g)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aV
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ay <= 0 {
		goto f
	}
	x = 0
	U = k
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(az+x)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h == aA {
		goto D
	}
E:
	m.StepsLeft = b - 1
	n = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aH+ae<<2))) = 0
a:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = 7
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	aI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aI <= 0 {
		goto q
	}
	aJ = 17
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(aJ)
	o = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25879776
	z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if base.B2i32(z == o)|base.B2i32(z == 25542640) == o {
		goto G
	}
H:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < af {
		goto I
	}
J:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aM == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if al == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto e
h:
	if j != 0 {
		goto K
	}
L:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(j+w))) = uint8(T)
	if l == T {
		goto a
	}
	goto B
x:
	u = l
	goto y
z:
	R = j + 1
	if R == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	v = Fn1061(m, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	if v != 0 {
		w = v
		goto h
	}
	goto A
M:
	S = 25542640
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = S
	w = S
	goto h
K:
	base.MemoryCopy(m, w, u, j)
	goto L
D:
	if h == 8 {
		goto N
	}
	i = h << 1
O:
	if i <= 0 {
		goto a
	}
	W = i << 2
	if W == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	X = Fn1061(m, W)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto a
	}
	y = X
Q:
	if h <= 0 {
		goto i
	}
	if uint32(h) < uint32(i) {
		goto R
	}
	Y = i
S:
	Z = Y << 2
	if Z == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, y, aB, Z)
i:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aC == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
j:
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	goto E
N:
	i = 32
	goto O
P:
	y = 25542640
	goto Q
R:
	Y = h
	goto S
F:
	aE = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aE
	aW = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(n))) = aW
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab + ac
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aF+ab<<2))) = n
	ad = U + ac
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aG <= ad {
		goto f
	}
	x = x + 4
	U = ad
	goto C
G:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	ag = 0
	A = ag
	ah = af
	ai = ag
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(aK+A)))
	aj = 0
	if base.B2i32(B == aj)|base.B2i32(B == 25542640) == aj {
		goto U
	}
	C = ah
V:
	ak = ai + 1
	if ak < C {
		A = A + 4
		ah = C
		ai = ak
		goto T
	}
	goto J
U:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = aL
	goto V
u:
	E = *(*int32)(unsafe.Add(a, uint32(f)+52))
	am = 0
	if base.B2i32(E == am)|base.B2i32(E == 25542640) == am {
		goto W
	}
X:
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 0 < an {
		goto Y
	}
Z:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aU == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if as == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
k:
	if f != 25542640 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 0
	goto v
W:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	F = 0
	ao = an
	ap = p
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(aS+F)))
	aq = 0
	if base.B2i32(G == aq)|base.B2i32(G == 25542640) == aq {
		goto ad
	}
	H = ao
ae:
	ar = ap + 1
	if ar < H {
		F = F + 4
		ao = H
		ap = ar
		goto ac
	}
	goto Z
ad:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = aT
	goto ae
aa:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto ab
}
func Fn9646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var ao, b, y, ap, aq, I, s, c, ar, J, as, t, at, z, K, L int32
	var au, A, N, av, aw, ax, ay, az, aA, aB, aC, aD, aE, O, aF, P int32
	var Q, aG, aH, aI, aJ, aK, aL, aM, u, aN, aO, R, S, aP, aQ, aR int32
	var e, T, aS, f, aT, g, U, aU, V, W, X, Y, aV, v, aW, aX int32
	var Z, aY, B, n, aZ, aa, C, a0, a1, a2, p, a3, a4, a5, ab, a6 int32
	var D, i, a7, ac, w, a8, a9, ba, ad, bb, E, j, bc, ae, x, bd int32
	var be, bf, af, bg, o, bh, bi, bj, bk, ag, bl, F, h, bm, ah, q int32
	var bn, bo, bp, bq, br, k, bs, bt, bu, bv, bw, r, l, ai, bx, by int32
	var aj, bz, ak, bA, al, am, G, bB, an, bC int32
	var H, bD int64
	var bE float64
	_ = aR
	ao = m.G0
	b = ao - 144
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if y != 0 {
		goto z
	}
A:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25882208
	c = b + 16
	if c != l1 {
		goto B
	}
C:
	m.StepsLeft = d - 1
	Fn9841(m, l2+96, c, l3)
	a = m.M
	d = m.StepsLeft
	O = 5
	if I == 0 {
		G = O
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aF {
		G = O
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if P == 0 {
		goto D
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	m.StepsLeft = d - 1
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = m.StepsLeft
	if aJ != 0 {
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	m.StepsLeft = d - 1
	aM = m.T0[aL].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = m.StepsLeft
	if aM != 0 {
		goto p
	}
	u = P
E:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)+72))
	m.StepsLeft = d - 1
	aO = Fn9976(m, aN, c)
	a = m.M
	d = m.StepsLeft
	if aO != 0 {
		goto F
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+68))
	if R != 0 {
		u = R
		goto E
	}
p:
	S = 25893106
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	aP = 168
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
q:
	e = b + 80
	T = 0
	aS = m.G0
	f = aS + -64
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if g < T {
		goto G
	}
	U = g >> 5
H:
	switch U - 1 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	default:
	}
a:
	r = -1
g:
	l = r
c:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	ai = 0
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if bx&4 == ai {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aj = by - 4
	bz = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bz - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	al = bA - 4
	if al == 25542640 {
		goto k
	}
	m.StepsLeft = d - 1
	Fn1062(m, al)
	a = m.M
	d = m.StepsLeft
k:
	if ai <= l {
		goto N
	}
	am = 5
O:
	G = am
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25882208
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if bB != 1 {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if an == 25542640 {
		goto r
	}
	m.StepsLeft = d - 1
	Fn1062(m, an)
	a = m.M
	d = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = l0 + G*96 + 8
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = bC
	m.G0 = b + 144
	m.StepsLeft = d
	return
z:
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	m.StepsLeft = d - 1
	m.T0[aq].(func(*base.Module, int32, int32, int32, int32))(m, y, l1, l2, l3)
	a = m.M
	d = m.StepsLeft
	goto A
B:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if ar == 1 {
		goto P
	}
Q:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	H = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = H
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if at == 1 {
		goto R
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bD
s:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aB)
	bE = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bE
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aE
	goto C
P:
	J = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if J != 25542640 {
		goto S
	}
T:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(as)
	goto Q
S:
	m.StepsLeft = d - 1
	Fn1062(m, J)
	a = m.M
	d = m.StepsLeft
	goto T
R:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z != 0 {
		goto U
	}
	A = t
	N = s
V:
	if A == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	base.MemoryCopy(m, N, av, A)
	goto s
U:
	K = 1
	m.StepsLeft = d - 1
	L = Fn1063(m, K, z)
	a = m.M
	d = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = au
	N = L
	goto V
D:
	Q = 25893088
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	aG = 264
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	goto q
F:
	aQ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	m.StepsLeft = d - 1
	aR = Fn8750(m, b+80, u+4, 0)
	a = m.M
	d = m.StepsLeft
	goto q
t:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 25905956
	l = 4
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 25905932
	l = 1
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25905920
	l = 6
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 25905926
	if n == 2 {
		r = 7
		goto g
	}
	goto a
M:
	if g&1 != 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g&2 != 0 {
		goto W
	}
	k = br
X:
	if k == 25905976 {
		goto w
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if bs != 111 {
		goto d
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	if bt != 116 {
		goto d
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if bu != 104 {
		goto d
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if bv != 101 {
		goto d
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(k)+8)))
	if bw == 114 {
		goto w
	}
d:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = 25905976
	goto a
L:
	if g&1 != 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g&2 != 0 {
		goto Y
	}
	o = bg
Z:
	if o == 25905956 {
		goto t
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if bh != 109 {
		goto i
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if bi != 97 {
		goto i
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if bj != 110 {
		goto i
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	if bk == 121 {
		goto t
	}
i:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 25905956
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ag&1 != 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = base.I32_extend16_s(ag)
	if F < 0 {
		goto aa
	}
	h = F >> 5
ab:
	if h <= 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if F&2 != 0 {
		goto ac
	}
	ah = bm
ad:
	q = h>>31&h<<1 + ah
	if q == 25905966 {
		goto b
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if bn != 122 {
		goto j
	}
	if uint32(h) < 2 {
		goto b
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	if bo != 101 {
		goto j
	}
	if h == 2 {
		goto b
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if bp != 114 {
		goto j
	}
	if uint32(h) < 4 {
		goto b
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(q)+6)))
	if bq == 111 {
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 25905966
	goto a
K:
	if g&1 != 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g&2 != 0 {
		goto ae
	}
	p = a2
af:
	if p == 25905932 {
		goto u
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if a3 != 111 {
		goto l
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	if a4 != 110 {
		goto l
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if a5 == 101 {
		goto u
	}
l:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 25905932
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ab&1 != 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = base.I32_extend16_s(ab)
	if D < 0 {
		goto ag
	}
	i = D >> 5
ah:
	if i <= 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if D&2 != 0 {
		goto ai
	}
	ac = a7
aj:
	w = i>>31&i<<1 + ac
	if w == 25905940 {
		goto e
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if a8 != 116 {
		goto m
	}
	if uint32(i) < 2 {
		goto e
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	if a9 != 119 {
		goto m
	}
	if i == 2 {
		goto e
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if ba == 111 {
		goto e
	}
m:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 25905940
ak:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ad&1 != 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = base.I32_extend16_s(ad)
	if E < 0 {
		goto al
	}
	j = E >> 5
am:
	if j <= 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if E&2 != 0 {
		goto an
	}
	ae = bc
ao:
	x = j>>31&j<<1 + ae
	if x == 25905948 {
		goto f
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if bd != 102 {
		goto n
	}
	if uint32(j) < 2 {
		goto f
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(x)+2)))
	if be != 101 {
		goto n
	}
	if j == 2 {
		goto f
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if bf == 119 {
		goto f
	}
n:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 25905948
	goto a
J:
	if g&1 != 0 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g&2 != 0 {
		goto ap
	}
	v = aV
aq:
	if v == 25905920 {
		goto v
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if aW != 61 {
		goto x
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(v)+2)))
	if aX == 48 {
		goto v
	}
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 25905920
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if Z&1 != 0 {
		goto y
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = base.I32_extend16_s(Z)
	if B < 0 {
		goto ar
	}
	n = B >> 5
as:
	if n <= 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if B&2 != 0 {
		goto at
	}
	aa = aZ
au:
	C = n>>31&n<<1 + aa
	if C == 25905926 {
		goto h
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if a0 != 61 {
		goto y
	}
	if uint32(n) < 2 {
		goto h
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(C)+2)))
	if a1 == 49 {
		goto h
	}
y:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25905926
	goto a
I:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g&2 != 0 {
		goto av
	}
	V = aU
aw:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if W == 49 {
		goto ax
	}
	X = -1
ay:
	if W == 48 {
		goto az
	}
	Y = X
aA:
	l = Y
	goto c
G:
	U = aT
	goto H
av:
	V = b + 86
	goto aw
ax:
	X = 7
	goto ay
az:
	Y = 6
	goto aA
ap:
	v = b + 86
	goto aq
ar:
	n = aY
	goto as
at:
	aa = b + 86
	goto au
ae:
	p = b + 86
	goto af
e:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 25905940
	if i == 3 {
		r = 2
		goto g
	}
	goto ak
ag:
	i = a6
	goto ah
ai:
	ac = b + 86
	goto aj
f:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 25905948
	af = 3
	if j != af {
		goto a
	}
	r = af
	goto g
al:
	j = bb
	goto am
an:
	ae = b + 86
	goto ao
Y:
	o = b + 86
	goto Z
b:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 25905966
	if h != 4 {
		goto a
	}
	r = T
	goto g
aa:
	h = bl
	goto ab
ac:
	ah = b + 86
	goto ad
w:
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 25905976
	l = 5
	goto c
W:
	k = b + 86
	goto X
N:
	am = l
	goto O
}
func Fn9951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ai, aj, I, ak, c, al, J, am, t, K, an, ao, L, u, ap int32
	var aq, ar, N, O, e, v, P, w, as, at, au, x, av, f, g, Q int32
	var aw, h, R, S, y, ax, i, j, T, k, U, ay, V, az, d, aA int32
	var W, aB, z, X, aC, aD, Y, A, aE, aF, aG, Z, aa, l, B, ab int32
	var C, aH, aI, aJ, D, aK, n, o, ac, aL, p, ad, ae, E, aM, q int32
	var r, af, s, ag, ah int32
	var F, G, aN int64
	_, _, _, _, _, _, _, _ = ao, ap, ar, ax, aD, aE, aG, aM
	H = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ai <= H {
		goto e
	}
	ah = 0
f:
	m.StepsLeft = b
	return ah
e:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if aj != 0 {
		goto g
	}
	I = 0
h:
	if l1 < I {
		goto a
	}
	ak = m.G0
	c = ak - 160
	m.G0 = c
	al = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if al == 0 {
		goto i
	}
j:
	N = *(*int32)(unsafe.Add(a, _consts[113]))
	m.G0 = c + 160
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if O == 0 {
		goto k
	}
	w = O
l:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+8))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, w, l1)
	a = m.M
	b = m.StepsLeft
	U = au
m:
	if U != 0 {
		goto d
	}
n:
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if ay != 0 {
		goto o
	}
	V = 0
p:
	if l1 <= V {
		goto a
	}
	az = m.G0
	d = az - 160
	m.G0 = d
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if aA == 0 {
		goto q
	}
r:
	Z = *(*int32)(unsafe.Add(a, _consts[113]))
	m.G0 = d + 160
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if aa == 0 {
		goto s
	}
	C = aa
t:
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, C, l1-1)
	a = m.M
	b = m.StepsLeft
	ag = aJ
u:
	if ag == 0 {
		goto a
	}
	m.StepsLeft = b
	return 366
d:
	ah = 365
	goto f
a:
	aN = base.I64_rem_s(base.I64_extend_i32_s(l1)*25+11, int64(33))
	if 8 <= aN {
		goto d
	}
	m.StepsLeft = b
	return 366
g:
	I = 1502
	goto h
v:
	if 1114111 < l1 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if l1 < av {
		k = H
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = f - 1
	Q = 2
	if base.B2i32(f == Q)|base.B2i32(f < Q) != 0 {
		k = g
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x+f<<2-8)))
	if aw <= l1 {
		k = g
		goto b
	}
	h = int32(uint32(g) >> 1)
	R = 0
	S = g
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x+h<<2)))
	ax = base.B2i32(l1 < y)
	if l1 < y {
		goto x
	}
	i = h
y:
	if l1 < y {
		goto z
	}
	j = S
A:
	T = int32(uint32(i+j) >> 1)
	if i != T {
		h = T
		R = i
		S = j
		goto w
	}
	k = j
b:
	U = k & 1
	goto m
i:
	J = 1
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(J)
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(J)
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = F
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25808064
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4785074604081152
	t = -156
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = c + 8
	an = int32(*(*int16)(unsafe.Add(a, uint32(t)+uint32(_consts[114]))))
	m.StepsLeft = b - 1
	ao = Fn8669(m, K, an)
	a = m.M
	b = m.StepsLeft
	L = t + 2
	if L != 0 {
		t = L
		goto B
	}
	m.StepsLeft = b - 1
	u = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	aq = Fn8705(m, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[115])) = 1363
	*(*int32)(unsafe.Add(a, _consts[113])) = aq
	*(*int32)(unsafe.Add(a, _consts[116])) = 5798
	m.StepsLeft = b - 1
	ar = Fn8674(m, c+8)
	a = m.M
	b = m.StepsLeft
	goto j
C:
	m.StepsLeft = b - 1
	ap = Fn8671(m, u, K)
	a = m.M
	b = m.StepsLeft
	goto D
k:
	e = N
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if v == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if P == 0 {
		e = v + 4
		goto E
	}
	w = P
	goto l
x:
	i = R
	goto y
z:
	j = h
	goto A
o:
	V = 1502
	goto p
F:
	if 1114112 < l1 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if l1 <= aK {
		s = 0
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	o = n - 1
	ac = 2
	if base.B2i32(n == ac)|base.B2i32(n < ac) != 0 {
		s = o
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(D+n<<2-8)))
	if aL < l1 {
		s = o
		goto c
	}
	p = int32(uint32(o) >> 1)
	ad = 0
	ae = o
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D+p<<2)))
	aM = base.B2i32(E < l1)
	if E < l1 {
		goto H
	}
	q = ad
I:
	if E < l1 {
		goto J
	}
	r = p
K:
	af = int32(uint32(q+r) >> 1)
	if q != af {
		p = af
		ad = q
		ae = r
		goto G
	}
	s = r
c:
	ag = s & 1
	goto u
q:
	W = 1
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(W)
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(W)
	G = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = G
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 60
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25808064
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 4785074604081152
	z = -156
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = d + 8
	aC = int32(*(*int16)(unsafe.Add(a, uint32(z)+uint32(_consts[114]))))
	m.StepsLeft = b - 1
	aD = Fn8669(m, X, aC)
	a = m.M
	b = m.StepsLeft
	Y = z + 2
	if Y != 0 {
		z = Y
		goto L
	}
	m.StepsLeft = b - 1
	A = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	aF = Fn8705(m, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[115])) = 1363
	*(*int32)(unsafe.Add(a, _consts[113])) = aF
	*(*int32)(unsafe.Add(a, _consts[116])) = 5798
	m.StepsLeft = b - 1
	aG = Fn8674(m, d+8)
	a = m.M
	b = m.StepsLeft
	goto r
M:
	m.StepsLeft = b - 1
	aE = Fn8671(m, A, X)
	a = m.M
	b = m.StepsLeft
	goto N
s:
	l = Z
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if B == 0 {
		goto F
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if ab == 0 {
		l = B + 4
		goto O
	}
	C = ab
	goto t
H:
	q = p
	goto I
J:
	r = ae
	goto K
}
func Fn10178(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var p, z, k, A, g, q, b, r, s, B, d, l, C, t, D, e int32
	var E, u, F, f, G, v, H, h, n, w, o, x, I, i, y, J int32
	var j int32
	var K, L, N, O, P, Q, R, S, T, U, V, W int64
	_ = C
	p = 0
	z = m.G0
	k = z - 16
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = p
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if A == p {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 25896346
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 25896386
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 25896418
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q != 0 {
		goto d
	}
	o = g
e:
	x = *(*int32)(unsafe.Add(a, uint32(o-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = x
	I = int32(*(*uint8)(unsafe.Add(a, uint32(x)+121)))
	if I != 0 {
		goto a
	}
	i = o - 8
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if i+4 == g {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(y)+121)))
	if J == 0 {
		i = i - 4
		goto f
	}
	j = y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = j
a:
	m.StepsLeft = c
	return
d:
	b = q
	r = g
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if s&1 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = base.I32_extend16_s(s)
	l = d >> 5
	C = base.B2i32(d < 0)
	if d < 0 {
		goto h
	}
	t = l
i:
	if t == 19 {
		goto j
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d < 0 {
		goto l
	}
	u = l
m:
	if u == 15 {
		goto n
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d < 0 {
		goto p
	}
	v = l
q:
	if v != 9 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d&2 != 0 {
		goto r
	}
	h = H
s:
	U = *(*int64)(unsafe.Add(a, uint32(h)))
	V = *(*int64)(unsafe.Add(a, uint32(h+8)))
	W = int64(*(*uint16)(unsafe.Add(a, uint32(h+16))))
	if U^32088649862742053|(V^31244173394051169)|(W^110) == 0 {
		j = b
		goto b
	}
c:
	n = r + 4
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if w != 0 {
		b = w
		r = n
		goto g
	}
	o = n
	goto e
h:
	t = B
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d&2 != 0 {
		goto t
	}
	e = D
u:
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	L = *(*int64)(unsafe.Add(a, uint32(e+8)))
	N = *(*int64)(unsafe.Add(a, uint32(e+16)))
	O = *(*int64)(unsafe.Add(a, uint32(e+24)))
	P = *(*int64)(unsafe.Add(a, uint32(e+30)))
	if K^28429453691650085|(L^32933049023594604)|(N^32933044724498548|(O^32088581143134317))|(P^28992395054481522) == 0 {
		j = b
		goto b
	}
	goto k
t:
	e = b + 10
	goto u
l:
	u = E
	goto m
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d&2 != 0 {
		goto v
	}
	f = F
w:
	Q = *(*int64)(unsafe.Add(a, uint32(f)))
	R = *(*int64)(unsafe.Add(a, uint32(f+8)))
	S = *(*int64)(unsafe.Add(a, uint32(f+16)))
	T = *(*int64)(unsafe.Add(a, uint32(f+22)))
	if Q^28992373579317285|(R^12666867880820841)|(S^29555302058819695|(T^30399714103787625)) == 0 {
		j = b
		goto b
	}
	goto o
v:
	f = b + 10
	goto w
p:
	v = G
	goto q
r:
	h = b + 10
	goto s
}
func Fn10299(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, x, y, z, ac, A, k, e, l, B, C, ad, D, ae, E, n int32
	var b, f, o, p, g, F, G, q, r, af, H, I, h, J, K, L int32
	var s, N, O, ag, i, c, P, ah, t, Q, R, ai, S, u, d, T int32
	var U, v, V, W, j, X, Y, Z, w, aa, aj int32
	if l1 != 0 {
		ab = m.G0
		x = ab - 16
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l2
		y = 15
		if l2 <= y {
			z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
			ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			n = z >> 5
			b = l2
			f = z
			o = ac
		} else {
			A = l2 - 15
			k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
			l = e >> 5
			if e < 0 {
				B = k
			} else {
				B = l
			}
			if uint32(B) <= uint32(A) {
				n = l
				b = y
				f = e
				o = k
			} else {
				C = 14
				ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				if e&2 != 0 {
					D = l0 + C
				} else {
					D = ad
				}
				ae = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1+D))))
				if ae&64512 == 56320 {
					E = C
				} else {
					E = 15
				}
				n = l
				b = E
				f = e
				o = k
			}
		}
		p = l2 - b
		if f < 0 {
			g = o
		} else {
			g = n
		}
		if p < g {
			F = p
		} else {
			F = g
		}
		G = 0
		if G <= p {
			q = F
		} else {
			q = G
		}
		r = l0 + 14
		af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if f&2 != 0 {
			H = r
		} else {
			H = af
		}
		I = q<<1 + H
		h = l1 + 8
		if I == h {
		} else {
			J = g - q
			if b < J {
				K = b
			} else {
				K = J
			}
			L = 0
			if L <= b {
				s = K
			} else {
				s = L
			}
			if s <= 0 {
			} else {
				N = s << 1
				if N == 0 {
				} else {
					base.MemoryCopy(m, h, I, N)
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
		O = 0
		*(*uint16)(unsafe.Add(a, uint32(h+b<<1))) = uint16(O)
		ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
		if i < O {
			c = ag
		} else {
			c = i >> 5
		}
		P = c - l2
		if P <= 15 {
			ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			u = ah
			d = P
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			Q = l2 + 14
			if uint32(c) <= uint32(Q) {
				u = t
				d = 15
			} else {
				if i&2 != 0 {
					R = r
				} else {
					R = t
				}
				ai = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1+R))))
				if ai&64512 == 55296 {
					S = 14
				} else {
					S = 15
				}
				u = t
				d = S
			}
		}
		if l2 < c {
			T = l2
		} else {
			T = c
		}
		U = 0
		if U <= l2 {
			v = T
		} else {
			v = U
		}
		if i&2 != 0 {
			V = r
		} else {
			V = u
		}
		W = v<<1 + V
		j = l1 + 40
		if W == j {
		} else {
			X = c - v
			if d < X {
				Y = d
			} else {
				Y = X
			}
			Z = 0
			if Z <= d {
				w = Y
			} else {
				w = Z
			}
			if w <= 0 {
			} else {
				aa = w << 1
				if aa == 0 {
				} else {
					base.MemoryCopy(m, j, W, aa)
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(x)+8)) = j
		aj = 0
		*(*uint16)(unsafe.Add(a, uint32(j+d<<1))) = uint16(aj)
	} else {
	}
	return
}
func Fn10446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.StepsLeft
	var d, x, y, W, z, l, X, A, Y, n, o, p, q, B, i, C int32
	var r, s, D, Z, j, aa, t, E, F, G, ab, H, ac, I, J, K int32
	var L, u, v, ad, w, M, N, ae, O, k, b, e, g, P, Q, c int32
	var R, S, af, T, U, ag, ah, ai, f, V, h int32
	d = l5 + l6
	if 86400000 <= d {
		goto d
	}
	if 0 <= d {
		k = l0
		b = l3
		e = l4
		g = d
		goto c
	}
	J = l0
	K = l3
	L = l4
	u = d
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = K - 1
	ad = base.B2i32(base.I32_extend8_s(v) <= 0)
	if base.I32_extend8_s(v) <= 0 {
		goto f
	}
	w = v
g:
	M = u + 86400000
	N = J - ad
	ae = base.I32_rem_s(base.I32_extend8_s(L)+5, int32(7))
	O = ae + 1
	if uint32(u) < 4208567296 {
		J = N
		K = w
		L = O
		u = M
		goto e
	}
	k = N
	b = w
	e = O
	g = M
c:
	P = base.I32_extend8_s(k)
	if P < l8 {
		h = -1
		goto b
	}
	Q = 1
	if l8 < P {
		h = Q
		goto b
	}
	if l10 < l1 {
		goto h
	}
	c = l1
i:
	switch l7 - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
		f = 0
	}
a:
	V = base.I32_extend8_s(b)
	if V < f {
		goto n
	}
	if f < V {
		h = Q
		goto b
	}
	if g < l11 {
		h = -1
		goto b
	}
	h = base.B2i32(l11 < g)
b:
	m.StepsLeft = a
	return h
d:
	x = 86400000
	y = d - x
	W = base.I32_div_u_s(y, x)
	if W&1 == 0 {
		goto o
	}
	n = l0
	o = l3
	p = l4
	q = d
p:
	if uint32(y) < 86400000 {
		k = n
		b = o
		e = p
		g = q
		goto c
	}
	B = n
	i = o
	C = p
	r = q
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 1
	D = 2
	Z = base.B2i32(l1 < base.I32_extend8_s(i+s))
	if l1 < base.I32_extend8_s(i+s) {
		goto r
	}
	j = i + D
s:
	aa = base.B2i32(l1 < base.I32_extend8_s(j))
	if l1 < base.I32_extend8_s(j) {
		goto t
	}
	t = j
u:
	E = B + Z + aa
	F = r - 172800000
	G = 7
	ab = base.I32_rem_s(base.I32_extend8_s(C), G)
	H = 1
	ac = base.I32_rem_s(base.I32_extend8_s(ab+H), G)
	I = ac + H
	if 259199999 < r {
		B = E
		i = t
		C = I
		r = F
		goto q
	}
	k = E
	b = t
	e = I
	g = F
	goto c
o:
	z = 1
	l = l3 + z
	X = base.B2i32(l1 < base.I32_extend8_s(l))
	if l1 < base.I32_extend8_s(l) {
		goto v
	}
	A = l
w:
	Y = base.I32_rem_s(l4, int32(7))
	n = l0 + X
	o = A
	p = Y + 1
	q = d - 86400000
	goto p
v:
	A = z
	goto w
r:
	j = D
	goto s
t:
	t = s
	goto u
f:
	w = l2
	goto g
h:
	c = l10
	goto i
m:
	ai = base.I32_rem_s(base.I32_extend8_s(e)+(c-l9)-base.I32_extend8_s(b)+49, int32(7))
	f = c - ai
	goto a
l:
	ah = base.I32_rem_s(base.I32_extend8_s(b)+(l9-(c+base.I32_extend8_s(e)))+49, int32(7))
	f = ah + c
	goto a
k:
	R = c * 7
	if 0 < c {
		goto x
	}
	T = 7
	U = l1 + T
	ag = base.I32_rem_s(U+base.I32_extend8_s(e)-(l9+base.I32_extend8_s(b)), T)
	f = R + U - ag
	goto a
j:
	f = c
	goto a
x:
	S = 7
	af = base.I32_rem_s(base.I32_extend8_s(b)+(l9+base.I32_extend8_s(e^-1))+S, S)
	f = R + af - 6
	goto a
n:
	m.StepsLeft = a
	return -1
}
func Fn10518(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aG, L, aH, aI, aJ, aK, aL, N, f, e, h, aM, aN, O, aO int32
	var P, aP, s, t, aQ, u, Q, aR, R, aS, S, aT, v, aU, w, aV int32
	var T, aW, U, l, V, i, aX, j, aY, W, aZ, a0, X, a1, a2, Y int32
	var a3, a4, Z, a5, a6, aa, c, g, ab, a7, a8, ac, ad, n, a9, ba int32
	var ae, af, o, x, ag, ah, y, z, A, p, ai, B, C, aj, D, ak int32
	var al, am, E, bb, an, q, r, ao, ap, bc, F, aq, G, ar, as, at int32
	var bd, au, av, aw, be, ax, H, ay, I, J, az, aA, aB, bf, aC, K int32
	var bg, bh, aD, bi, bj, bk, bl, bm, bn, aE, aF, d int32
	k = 0
	if l0 == l1 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = 4
	aH = *(*int32)(unsafe.Add(a, uint32(aG-L)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ-L)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if aI != aL {
		d = k
		goto a
	}
	N = 112
	f = l0 + N
	e = l1 + N
	h = 0
	if f == e {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aM != aN {
		c = h
		goto b
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	if O&1 != 0 {
		goto i
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if P&1 != 0 {
		c = h
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = base.I32_extend16_s(O)
	if s < 0 {
		goto j
	}
	t = s >> 5
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	u = base.I32_extend16_s(P)
	if u < 0 {
		goto l
	}
	Q = u >> 5
m:
	if t != Q {
		c = h
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if s&2 != 0 {
		goto n
	}
	R = aR
o:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if u&2 != 0 {
		goto p
	}
	S = aS
q:
	m.StepsLeft = b - 1
	aT = Fn1011(m, R, S, t<<1)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		c = h
		goto b
	}
r:
	v = *(*int32)(unsafe.Add(a, uint32(f)+80))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if v != aU {
		c = h
		goto b
	}
	w = 1
	if v <= 0 {
		c = w
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+72))
	T = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+72))
	U = *(*int32)(unsafe.Add(a, uint32(aW)))
	if T == U {
		c = w
		goto b
	}
	l = 0
	V = v
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = l + T
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	j = l + U
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if aX != aY {
		goto t
	}
	W = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(i+W)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j+W)))
	if aZ != a0 {
		goto u
	}
	X = 8
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(i+X))))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(j+X))))
	if a1 != a2 {
		goto v
	}
	Y = 10
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(i+Y))))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(j+Y))))
	if a3 != a4 {
		goto w
	}
	Z = 12
	a5 = *(*int32)(unsafe.Add(a, uint32(i+Z)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j+Z)))
	if a5 != a6 {
		goto x
	}
	aa = V - 1
	if aa != 0 {
		l = l + 16
		V = aa
		goto s
	}
	c = w
b:
	g = c
c:
	if g == 0 {
		d = k
		goto a
	}
	ab = 8637602
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	switch a7 {
	case 0:
		n = ab
		goto d
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
A:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return d
h:
	g = 1
	goto c
i:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if aO&1 != 0 {
		goto r
	}
	c = h
	goto b
j:
	t = aP
	goto k
l:
	Q = aQ
	goto m
n:
	R = l0 + 126
	goto o
p:
	S = l1 + 126
	goto q
t:
	g = 0
	goto c
u:
	g = 0
	goto c
v:
	g = 0
	goto c
w:
	g = 0
	goto c
x:
	g = 0
	goto c
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(x == 0)|base.B2i32(x != ag) != 0 {
		B = x
		C = ag
		goto f
	}
	ah = 1
	y = n + ah
	z = o + ah
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if p == 0 {
		B = p
		C = A
		goto f
	}
	ai = 1
	if p == A {
		y = y + ai
		z = z + ai
		goto B
	}
	B = p
	C = A
f:
	if B-C != 0 {
		d = k
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	D = 0
	ak = base.B2i32(aj == D)
	al = *(*int32)(unsafe.Add(a, uint32(l1)+248))
	am = base.B2i32(al == D)
	if ak|am != 0 {
		d = base.B2i32(ak^am == D)
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(al)+24))
	if E != bb {
		d = 0
		goto a
	}
	if E <= 0 {
		d = 1
		goto a
	}
	an = -1
	q = an
	r = an
	ao = k
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	bc = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	F = r * 12
	aq = r
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = aq + 1
	if bc <= G {
		au = r
		av = 0
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(ap)))
	as = 12
	at = F + as
	bd = *(*int32)(unsafe.Add(a, uint32(ar+F+as)))
	if bd < 0 {
		F = at
		aq = G
		goto D
	}
	au = G
	av = at + ar
E:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+248))
	be = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(av)+8))
	H = q * 12
	ay = q
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 0
	J = ay + 1
	if be <= J {
		aC = q
		K = I
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(aw)))
	aA = 12
	aB = H + aA
	bf = *(*int32)(unsafe.Add(a, uint32(az+H+aA)))
	if bf < 0 {
		H = aB
		ay = J
		goto F
	}
	aC = J
	K = aB + az
G:
	bg = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if ax != bg {
		d = I
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	m.StepsLeft = b - 1
	aD = Fn8593(m, bh, ax)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+244))
	bj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	bk = Fn8593(m, bi, bj)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(aD)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	m.StepsLeft = b - 1
	bn = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, aD, bk)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		d = I
		goto a
	}
	aE = 1
	aF = ao + aE
	if aF != E {
		q = aC
		r = au
		ao = aF
		goto C
	}
	d = aE
	goto a
H:
	o = l0 + 95
	goto e
d:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	switch a9 {
	case 0:
		o = ab
		goto e
	case 1:
		goto H
	case 2:
		goto I
	default:
		goto A
	}
y:
	n = l1 + 95
	goto d
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if ac != 0 {
		goto J
	}
	ad = 8637602
K:
	n = ad
	goto d
J:
	ad = ac
	goto K
I:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ae = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if ae != 0 {
		goto L
	}
	af = 8637602
M:
	o = af
	goto e
L:
	af = ae
	goto M
}
func Fn10535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, u, d, c, v, w, i, x, j, N, y, k, z, f, A, B int32
	var O, g, l, P, Q, n, o, e, C, D, E, p, F, q, R, G int32
	var h, S, H, I, r, J, T, s, U, K, L int32
	t = 0
	u = *(*int32)(unsafe.Add(b, uint32(l0)+188))
	d = t
	c = t
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto i
	}
	i = 0
j:
	x = i
	j = u + 16 + i<<4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(j)))
	y = 1
	k = x + y
	switch N - y {
	case 0:
		goto b
	default:
		x = k
		j = j + 16
		goto k
	case 4:
		goto l
	}
i:
	v = *(*int32)(unsafe.Add(b, uint32(u+d<<4)+12))
	if d < v {
		goto m
	}
	w = d
n:
	i = w
	goto j
m:
	w = v
	goto n
o:
	d = k
	c = c + 1
	goto h
b:
	z = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = z
	f = *(*int32)(unsafe.Add(b, uint32(l0)+212))
	if f == z {
		goto p
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)+216))
	if c <= O {
		goto a
	}
	g = c << 2
	l = 25542640
	if f == l {
		goto q
	}
	if g == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	Q = Fn1064(m, f, g)
	b = m.M
	a = m.StepsLeft
	n = Q
s:
	if n == 0 {
		goto c
	}
	o = n
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+216)) = c
	*(*int32)(unsafe.Add(b, uint32(l0)+212)) = o
a:
	e = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+188))
	if e != 0 {
		goto u
	}
	p = 0
v:
	F = p
	q = C + p<<4 + 16
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(q)))
	G = 1
	h = F + G
	switch R - G {
	case 0:
		goto e
	default:
		F = h
		q = q + 16
		goto w
	case 4:
		goto x
	}
l:
	if -2 < k-1 {
		goto o
	}
	goto b
c:
	L = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+216)) = L
	m.StepsLeft = a
	return L
p:
	*(*int32)(unsafe.Add(b, uint32(l0)+216)) = c
	A = c << 2
	if A == 0 {
		goto y
	}
	m.StepsLeft = a - 1
	B = Fn1061(m, A)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+212)) = B
	goto a
y:
	*(*int32)(unsafe.Add(b, uint32(l0)+212)) = 25542640
	goto a
q:
	if g == 0 {
		o = l
		goto d
	}
	m.StepsLeft = a - 1
	P = Fn1061(m, g)
	b = m.M
	a = m.StepsLeft
	n = P
	goto s
r:
	m.StepsLeft = a - 1
	Fn1062(m, f)
	b = m.M
	a = m.StepsLeft
	o = l
	goto d
u:
	D = *(*int32)(unsafe.Add(b, uint32(C+e<<4)+12))
	if e < D {
		goto z
	}
	E = e
A:
	p = E
	goto v
z:
	E = D
	goto A
B:
	H = 0
	I = *(*int32)(unsafe.Add(b, uint32(l0)+244))
	if I == H {
		s = H
		goto f
	}
	m.StepsLeft = a - 1
	r = Fn8593(m, I, h)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		goto C
	}
g:
	s = 0
f:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+212))
	K = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = K + 1
	*(*int32)(unsafe.Add(b, uint32(U+K<<2))) = s
	e = h
	goto t
e:
	S = *(*int32)(unsafe.Add(b, uint32(l0)+212))
	m.StepsLeft = a
	return S
x:
	if -2 < h-1 {
		goto B
	}
	goto e
C:
	J = 0
	m.StepsLeft = a - 1
	T = Fn899(m, r, 25872728, 25904896, J)
	b = m.M
	a = m.StepsLeft
	if T == J {
		s = r
		goto f
	}
	goto g
	goto g
}
func Fn10601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, d, u, v, w, aa, x, ab, l, e, ac, y, z, A, B, g int32
	var C, ad, ae, D, E, af, ag, n, ah, ai, aj, F, ak, G, al, H int32
	var am, o, p, an, I, ao, J, ap, K, aq, ar, L, as, N, at, O int32
	var q, P, au, h, Q, av, aw, R, S, ax, ay, i, j, f, az, aA int32
	var c, T, aB, aC, U, V, W, X, aD, aE, aF, aG, aH, aI, aJ, k int32
	var r, s, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, t int32
	var Y, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = af, aD, aG, aK, aN, aP, aR, aU, aX, aZ, a1, a4, a7
	Z = m.G0
	d = Z - 32
	m.G0 = d
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if u&1 != 0 {
		goto j
	}
	v = u & 30
k:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(v)
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(w)
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	if w < aa {
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if x&1 != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = base.I32_extend16_s(x)
	if l < 0 {
		goto l
	}
	e = l >> 5
m:
	if e <= 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l&2 != 0 {
		goto n
	}
	y = ac
o:
	z = e>>31&e<<1 + y
	if z == 25906352 {
		goto f
	}
	A = 11
	if uint32(A) <= uint32(e) {
		goto p
	}
	B = e
q:
	g = 0
	C = B + 1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(g+z))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[117]))))
	if ad != ae {
		goto e
	}
	D = 1
	E = C - D
	if D < E {
		g = g + 2
		C = E
		goto r
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25906352
	if e != 11 {
		goto g
	}
	m.StepsLeft = b - 1
	af = Fn8750(m, l1, l0, 1)
	a = m.M
	b = m.StepsLeft
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ag)
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return l1
j:
	v = 2
	goto k
g:
	m.StepsLeft = b - 1
	n = Fn10816(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto s
	}
t:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ai&4 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aj - 4
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ak - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = al - 4
	if H == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
b:
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
u:
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	if av <= 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if R&1 != 0 {
		goto w
	}
	S = R & 30
x:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(S)
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ax {
		goto a
	}
	m.StepsLeft = b - 1
	ay = Fn10585(m, l0, d+28, d+24, d+20, d+16)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25906352
	goto g
l:
	e = ab
	goto m
n:
	y = l0 + 6
	goto o
p:
	B = A
	goto q
z:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if o&16 == 0 {
		goto A
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	goto u
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ah <= 0 {
		goto z
	}
	goto t
A:
	p = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if p == 0 {
		goto B
	}
	if o&4 == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = ar - 4
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	N = as - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = at - 4
	if O == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
c:
	q = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = q + 2
	au = int32(*(*uint16)(unsafe.Add(a, uint32(p+q))))
	if au != 0 {
		q = P
		goto C
	}
	h = (P - 2) >> 1
	if h <= 1023 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	Q = 65512
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = p
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = h + 1
	goto h
B:
	if o&4 == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = an - 4
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ao - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = ap - 4
	if K == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
d:
	aq = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(aq)
	goto h
D:
	Q = h<<5 | 8
	goto E
v:
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aw)
	goto a
w:
	S = 2
	goto x
y:
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aA = m.G0
	c = aA - 16
	m.G0 = c
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if T&1 != 0 {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = base.I32_extend16_s(T)
	if U < 0 {
		goto G
	}
	V = U >> 5
H:
	W = V
I:
	X = 0
	m.StepsLeft = b - 1
	aD = Fn8759(m, l1, 0, W, 25906428, X, 3)
	a = m.M
	b = m.StepsLeft
	if i|j|f == X {
		goto i
	}
	if int32(uint32(az)>>31) != 0 {
		goto J
	}
	aF = 43
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aF)
K:
	m.StepsLeft = b - 1
	aG = Fn8749(m, l1, c+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	if i <= 9 {
		goto L
	}
	aI = base.I32_div_u_s(i, int32(10))
	aJ = aI + 48
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aJ)
M:
	k = c + 14
	r = 0
	s = 1
	m.StepsLeft = b - 1
	aK = Fn8749(m, l1, k, r, s)
	a = m.M
	b = m.StepsLeft
	aL = base.I32_rem_s(i, int32(10))
	aM = aL + 48
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aM)
	m.StepsLeft = b - 1
	aN = Fn8749(m, l1, k, r, s)
	a = m.M
	b = m.StepsLeft
	aO = 58
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aO)
	m.StepsLeft = b - 1
	aP = Fn8749(m, l1, k, r, s)
	a = m.M
	b = m.StepsLeft
	if j <= 9 {
		goto N
	}
	aS = base.I32_div_u_s(j, int32(10))
	aT = aS + 48
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aT)
	m.StepsLeft = b - 1
	aU = Fn8749(m, l1, c+14, 0, 1)
	a = m.M
	b = m.StepsLeft
O:
	aV = base.I32_rem_s(j, int32(10))
	aW = aV + 48
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aW)
	t = c + 14
	Y = 0
	m.StepsLeft = b - 1
	aX = Fn8749(m, l1, t, Y, 1)
	a = m.M
	b = m.StepsLeft
	if f == Y {
		goto i
	}
	aY = 58
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aY)
	m.StepsLeft = b - 1
	aZ = Fn8749(m, l1, t, 0, 1)
	a = m.M
	b = m.StepsLeft
	if f <= 9 {
		goto P
	}
	a2 = base.I32_div_u_s(f, int32(10))
	a3 = a2 + 48
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(a3)
	m.StepsLeft = b - 1
	a4 = Fn8749(m, l1, c+14, 0, 1)
	a = m.M
	b = m.StepsLeft
Q:
	a5 = base.I32_rem_s(f, int32(10))
	a6 = a5 + 48
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(a6)
	m.StepsLeft = b - 1
	a7 = Fn8749(m, l1, c+14, 0, 1)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = c + 16
	goto a
F:
	aB = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(aB)
	W = 0
	goto I
G:
	V = aC
	goto H
J:
	aE = 45
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aE)
	goto K
L:
	aH = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aH)
	goto M
N:
	aQ = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aQ)
	m.StepsLeft = b - 1
	aR = Fn8749(m, l1, k, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	a0 = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(a0)
	m.StepsLeft = b - 1
	a1 = Fn8749(m, l1, t, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto Q
}
func Fn10785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, q, N, O, P, r, d, h, Q, s, R, t, S, u, T int32
	var U, v, V, w, W, x, X, Y, y, Z, z, aa, A, ab, j, ac int32
	var B, k, ad, ae, af, ag, ah, ai, i, e, l, C, D, aj, n, E int32
	var ak, o, F, G, al, H, p, g, am, an, I, ao, J, ap, K, f int32
	_, _ = af, ah
	L = m.G0
	c = L - 80
	m.G0 = c
	q = -1
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < N {
		f = q
		goto a
	}
	if l1 == 0 {
		goto k
	}
	if 0 <= l2 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	f = q
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return f
g:
	if l0 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	j = Fn899(m, l0, 25868596, 25904588, 0)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto n
	}
	B = 0
	m.StepsLeft = b - 1
	k = Fn899(m, l0, 25868596, 25902868, B)
	a = m.M
	b = m.StepsLeft
	if k == B {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+116))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, k, c+16, l3)
	a = m.M
	b = m.StepsLeft
o:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if i < 0 {
		goto p
	}
	e = i >> 5
q:
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < l {
		goto b
	}
	C = 1
	D = 0
	if base.B2i32(l1 == D)&base.B2i32(l2 != D)|i&C != 0 {
		p = C
		goto i
	}
	if base.B2i32(l2 < e)|base.B2i32(e <= 0) != 0 {
		o = l
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if i&2 != 0 {
		goto r
	}
	n = aj
s:
	if n == l1 {
		o = l
		goto j
	}
	E = e << 1
	if E != 0 {
		goto t
	}
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = ak
j:
	F = 0
	if base.B2i32(e < F)|base.B2i32(F < o) != 0 {
		goto b
	}
	if uint32(e) < uint32(l2) {
		goto v
	}
	if l2 == e {
		goto w
	}
	H = 15
x:
	p = H
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	g = e
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if am&4 == 0 {
		f = g
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+32))
	I = an - 4
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ao - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		f = g
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+32))
	K = ap - 4
	if K == 25542640 {
		f = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	f = g
	goto a
l:
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	r = 16
	d = c + r
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if h&r == 0 {
		goto z
	}
c:
	goto g
k:
	if l2 != 0 {
		goto m
	}
	O = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	goto g
z:
	if l1 == 0 {
		goto A
	}
	if l2 < 0 {
		goto B
	}
	if h&4 == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = Y - 4
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	z = Z - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = aa - 4
	if A == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	goto c
A:
	if h&4 == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = Q - 4
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	t = R - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = S - 4
	if u == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
e:
	T = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(T)
	goto c
B:
	if h&4 == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = U - 4
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	w = V - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = W - 4
	if x == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
f:
	X = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto c
C:
	ag = *(*int32)(unsafe.Add(a, uint32(ac)+120))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, j, c+16)
	a = m.M
	b = m.StepsLeft
	goto o
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	g = -1
	goto y
n:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	goto C
p:
	e = ai
	goto q
r:
	n = c + 22
	goto s
t:
	base.MemoryCopy(m, l1, n, E)
	goto u
v:
	G = 0
	*(*uint16)(unsafe.Add(a, uint32(l1+e<<1))) = uint16(G)
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	if al == -124 {
		p = G
		goto i
	}
	goto b
w:
	H = -124
	goto x
}
func Fn10833(m *base.Module, l0 float64, l1 float64) float64 {
	var v, w, x, y, z, A int64
	var B, a, b, S, C, D, k, f, E, F, G, l, d, n, H, I int32
	var J, o, r, p int32
	var K, g, L, h, M, N, i, j, O, e, c, s, q, P, t, Q float64
	var R, u float64
	_ = S
	v = 32
	B = 2147483647
	a = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l1))>>(uint(v)%64))) & B
	b = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>(uint(v)%64))) & B
	S = base.B2i32(uint32(b) < uint32(a))
	if uint32(b) < uint32(a) {
		goto c
	}
	K = l1
d:
	g = base.F64_abs(K)
	if uint32(b) < uint32(a) {
		goto e
	}
	L = l0
f:
	h = base.F64_abs(L)
	C = a - b
	D = C >> 31
	if 62914561 <= C^D-D {
		goto g
	}
	if uint32(a) < uint32(b) {
		goto h
	}
	k = b
i:
	if uint32(b) < uint32(a) {
		goto j
	}
	f = b
k:
	if 1596981249 <= uint32(f) {
		goto l
	}
	i = h
	j = g
	l = f
	d = k
	n = 0
m:
	if 548405247 < d {
		e = i
		c = j
		o = l
		r = d
		p = n
		goto a
	}
	if d <= 1048575 {
		goto n
	}
	y = 4294967295
	H = 629145600
	I = d + H
	z = 32
	J = l + H
	e = base.F64_reinterpret_i64(base.I64_reinterpret_f64(i)&y | base.I64_extend_i32_u(J)<<(uint(z)%64))
	c = base.F64_reinterpret_i64(base.I64_reinterpret_f64(j)&y | base.I64_extend_i32_u(I)<<(uint(z)%64))
	o = J
	r = I
	p = n - 600
a:
	s = base.F64_sub(e, c)
	if base.F64_lt(c, s) != 0 {
		goto o
	}
	A = 32
	P = base.F64_reinterpret_i64(base.I64_extend_i32_u(r) << (uint(A) % 64))
	t = base.F64_reinterpret_i64(base.I64_extend_i32_u(o - -1048576) << (uint(A) % 64))
	Q = base.F64_sub(base.F64_mul(P, t), base.F64_sub(base.F64_mul(s, base.F64_neg(s)), base.F64_add(base.F64_mul(base.F64_sub(c, P), t), base.F64_mul(c, base.F64_sub(base.F64_add(e, e), t)))))
p:
	R = base.F64_sqrt(Q)
	if p == 0 {
		u = R
		goto b
	}
	u = base.F64_mul(R, base.F64_reinterpret_i64(base.I64_extend_i32_u(p<<20+1072693248)<<32))
b:
	return u
c:
	K = l0
	goto d
e:
	L = l1
	goto f
g:
	return base.F64_add(h, g)
h:
	k = a
	goto i
j:
	f = a
	goto k
l:
	if !(2146435072 <= uint32(f)) {
		w = 4294967295
		E = 629145600
		F = k - E
		x = 32
		G = f - E
		i = base.F64_reinterpret_i64(base.I64_reinterpret_f64(h)&w | base.I64_extend_i32_u(G)<<(uint(x)%64))
		j = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g)&w | base.I64_extend_i32_u(F)<<(uint(x)%64))
		l = G
		d = F
		n = 600
		goto m
	}
	if base.I32_wrap_i64(base.I64_reinterpret_f64(h))|f&1048575 != 0 {
		goto q
	}
	M = h
r:
	if base.I32_wrap_i64(base.I64_reinterpret_f64(g))|(k^2146435072) != 0 {
		goto s
	}
	N = g
t:
	return N
q:
	M = base.F64_sub(base.F64_abs(l0), base.F64_abs(l1))
	goto r
s:
	N = M
	goto t
n:
	if d|base.I32_wrap_i64(base.I64_reinterpret_f64(j)) == 0 {
		u = i
		goto b
	}
	O = float64(4.49423283715579e+307)
	e = base.F64_mul(i, O)
	c = base.F64_mul(j, O)
	o = l
	r = d
	p = n | -1022
	goto a
o:
	q = base.F64_reinterpret_i64(base.I64_extend_i32_u(o) << 32)
	Q = base.F64_add(base.F64_mul(q, q), base.F64_add(base.F64_mul(c, c), base.F64_mul(base.F64_sub(e, q), base.F64_add(e, q))))
	goto p
}
func Fn10879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, A, ao, B, a8, a9, g, C, j, ap, aq, ar, D, as, at, ba int32
	var au, bb, bc, bd, t, E, k, F, av, G, aw, H, l, h, n, ax int32
	var I, ay, u, az, e, be, aA, aB, J, v, aC, c, K, L, N, aD int32
	var bf, O, bg, P, bh, aE, Q, R, aF, S, aG, aH, T, o, aI, U int32
	var aJ, aK, w, bi, aL, bj, aM, aN, bk, bl, bm, x, V, p, W, aO int32
	var X, aP, Y, q, i, r, aQ, Z, aR, y, aS, f, bn, aT, aU, aa int32
	var z, aV, d, ab, ac, ad, aW, bo, ae, bp, af, bq, aX, ag, ah, aY int32
	var ai, aZ, a0, aj, s, br, bs, bt, bu int32
	var a1, bv, a2, a3, bw, a4, ak, al, a5, bx, am, a6, a7 int64
	an = 0
	if l0 == an {
		goto d
	}
	A = l0 - 1
	if 2 <= l0 {
		goto l
	}
	m.StepsLeft = b - 1
	bk = Fn10878(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	V = l2
	W = l2
	X = bl
	Y = bm
	x = V
	p = W
	aO = X
	aP = Y
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = base.I32_extend16_s(aO)
	i = int32(*(*int16)(unsafe.Add(a, uint32(p)+2)))
	r = base.I32_extend16_s(aP) + q
	aQ = int32(*(*int16)(unsafe.Add(a, uint32(p))))
	Z = aQ + i
	if r < Z {
		V = p
		W = x
		X = i
		Y = aQ
		x = V
		p = W
		aO = X
		aP = Y
		goto m
	}
	aR = 1
	y = int32(*(*int16)(unsafe.Add(a, uint32(l3)+2)))
	aS = int32(*(*int16)(unsafe.Add(a, uint32(l3))))
	f = y + aS
	if r+aR < f {
		goto n
	}
	if f < r {
		aj = aR
		goto e
	}
	if Z <= q {
		goto o
	}
p:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(x)+2)))
	if i < q {
		goto q
	}
	aT = bn
r:
	aU = base.I32_extend16_s(aT)
	if y < aU {
		goto s
	}
	aa = aU
t:
	if f <= aa {
		goto u
	}
	z = 2
	aV = f << (uint(z) % 32)
	d = f
	ab = x + aV - q<<(uint(z)%32)
	ac = l3 + aS<<(uint(z)%32)
	ad = p + aV - i<<(uint(z)%32)
	aW = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d <= q {
		ae = 0
		goto f
	}
	if r < d {
		ae = 0
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ab)))
	ae = bo
f:
	if d <= i {
		af = 0
		goto g
	}
	if Z < d {
		af = 0
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = bp
g:
	if base.B2i32(d <= y)|base.B2i32(f < d) != 0 {
		goto w
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ac)))
	aX = bq
x:
	ag = aX + aW
	ah = ae + af
	if uint32(ag) < uint32(ah) {
		goto y
	}
	aY = ag - ah
	if 1 < uint32(aY) {
		goto z
	}
	ai = 4
	aZ = d - 1
	if aa < aZ {
		d = aZ
		ab = ab - ai
		ac = ac - ai
		ad = ad - ai
		aW = aY << 28
		goto v
	}
	if ag != ah {
		goto A
	}
	a0 = 0
B:
	aj = a0
e:
	s = aj
a:
	br = bk + base.B2i32(0 <= s) + 48
	*(*uint8)(unsafe.Add(a, uint32(l4+A))) = uint8(br)
h:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if bs != 58 {
		goto d
	}
	bt = 49
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bu + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l0
	m.StepsLeft = b
	return
l:
	ao = l2 + 4
	B = an
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a8 = Fn10878(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	a9 = a8 + 48
	*(*uint8)(unsafe.Add(a, uint32(l4+B))) = uint8(a9)
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if g == 0 {
		goto c
	}
	C = base.I32_extend16_s(g)
	if C <= 0 {
		goto c
	}
	if g == 1 {
		goto D
	}
	j = l2 + 8
	ap = 0
	a1 = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = j - 4
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(aq))))
	a2 = 10
	a3 = bv*a2 + a1
	ar = 268435455
	*(*int32)(unsafe.Add(a, uint32(aq))) = base.I32_wrap_i64(a3) & ar
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	a4 = 28
	ak = bw*a2 + int64(uint64(a3)>>(uint(a4)%64))
	*(*int32)(unsafe.Add(a, uint32(j))) = base.I32_wrap_i64(ak) & ar
	al = int64(uint64(ak) >> (uint(a4) % 64))
	D = ap + 2
	if C&32766 != D {
		j = j + 8
		ap = D
		a1 = al
		goto E
	}
	if g&1 == 0 {
		a6 = al
		a7 = ak
		goto F
	}
	as = D
	a5 = al
G:
	at = ao + as<<2
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(at))))
	am = bx*10 + a5
	*(*int32)(unsafe.Add(a, uint32(at))) = base.I32_wrap_i64(am) & 268435455
	a6 = int64(uint64(am) >> 28)
	a7 = am
F:
	if uint64(a7) < 268435456 {
		goto c
	}
	if 128 <= uint32(g) {
		goto H
	}
	ba = g + 1
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(ba)
	*(*uint32)(unsafe.Add(a, uint32(ao+C<<2))) = uint32(a6)
c:
	au = B + 1
	if au != A {
		B = au
		goto C
	}
	m.StepsLeft = b - 1
	bb = Fn10878(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	E = l2
	F = l2
	G = bc
	H = bd
	t = E
	k = F
	av = G
	aw = H
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = base.I32_extend16_s(av)
	h = int32(*(*int16)(unsafe.Add(a, uint32(k)+2)))
	n = base.I32_extend16_s(aw) + l
	ax = int32(*(*int16)(unsafe.Add(a, uint32(k))))
	I = ax + h
	if n < I {
		E = k
		F = t
		G = h
		H = ax
		t = E
		k = F
		av = G
		aw = H
		goto I
	}
	ay = 1
	u = int32(*(*int16)(unsafe.Add(a, uint32(l3)+2)))
	az = int32(*(*int16)(unsafe.Add(a, uint32(l3))))
	e = u + az
	if n+ay < e {
		goto J
	}
	if e < n {
		T = ay
		goto i
	}
	if I <= l {
		goto K
	}
L:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(t)+2)))
	if h < l {
		goto M
	}
	aA = be
N:
	aB = base.I32_extend16_s(aA)
	if u < aB {
		goto O
	}
	J = aB
P:
	if e <= J {
		goto Q
	}
	v = 2
	aC = e << (uint(v) % 32)
	c = e
	K = t + aC - l<<(uint(v)%32)
	L = l3 + az<<(uint(v)%32)
	N = k + aC - h<<(uint(v)%32)
	aD = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c <= l {
		O = 0
		goto j
	}
	if n < c {
		O = 0
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	O = bf
j:
	if c <= h {
		P = 0
		goto k
	}
	if I < c {
		P = 0
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	P = bg
k:
	if base.B2i32(c <= u)|base.B2i32(e < c) != 0 {
		goto S
	}
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	aE = bh
T:
	Q = aE + aD
	R = O + P
	if uint32(Q) < uint32(R) {
		goto U
	}
	aF = Q - R
	if 1 < uint32(aF) {
		goto V
	}
	S = 4
	aG = c - 1
	if J < aG {
		c = aG
		K = K - S
		L = L - S
		N = N - S
		aD = aF << 28
		goto R
	}
	if Q != R {
		goto W
	}
	aH = 0
X:
	T = aH
i:
	o = T
b:
	aI = bb + base.B2i32(0 <= o) + 48
	*(*uint8)(unsafe.Add(a, uint32(l4+A))) = uint8(aI)
	U = l0
	aJ = aI
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ&255 != 58 {
		goto h
	}
	aK = l4 + U
	w = 1
	bi = 48
	*(*uint8)(unsafe.Add(a, uint32(aK-w))) = uint8(bi)
	aL = aK - 2
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aM = bj + w
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(aM)
	aN = U - w
	if w < aN {
		U = aN
		aJ = aM
		goto Y
	}
	goto h
H:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
D:
	as = 0
	a5 = 0
	goto G
J:
	o = -1
	goto b
K:
	if n < e {
		T = -1
		goto i
	}
	goto L
M:
	aA = h
	goto N
O:
	J = u
	goto P
Q:
	o = 0
	goto b
S:
	aE = 0
	goto T
U:
	o = 1
	goto b
V:
	o = -1
	goto b
W:
	aH = -1
	goto X
n:
	s = -1
	goto a
o:
	if r < f {
		aj = -1
		goto e
	}
	goto p
q:
	aT = i
	goto r
s:
	aa = y
	goto t
u:
	s = 0
	goto a
w:
	aX = 0
	goto x
y:
	s = 1
	goto a
z:
	s = -1
	goto a
A:
	a0 = -1
	goto B
}
