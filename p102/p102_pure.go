//go:build !arm64 && !amd64

package p102

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p101"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn228(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var l, D, E, F, b, n, c, d, e, o, G, H, I, J, K, L int32
	var N, r, s, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, g, h, t, u, aG, v, w, p, k, ae, af, ag, ah int32
	var ai, aj, x, y, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, i, j, z, A, aH, B, aA, aB, aC, q, aI, C int32
	var aJ, aD, aE, aF int32
	var aK, aL, aM int64
	l = 11
	D = l1*l - l
	E = int32(uint32(l1) >> 1)
	F = l0 + E*l
	b = l0
	n = l2
	c = F
	d = l0 + D
	e = F - l
	o = l2 + D
	G = E
i:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if H != I {
		r = H
		s = I
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if J != K {
		r = J
		s = K
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if L == N {
		goto j
	}
	r = L
	s = N
c:
	if uint32(r) < uint32(s) {
		goto d
	}
e:
	t = 0
	u = b
k:
	aG = *(*int32)(unsafe.Add(a, uint32(u)+7))
	*(*int32)(unsafe.Add(a, uint32(n)+7)) = aG
	aK = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(n))) = aK
	v = 11
	w = n + v
	p = t*v + c
	k = (t^1)*v + b
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ae != af {
		x = ae
		y = af
		goto f
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ag != ah {
		x = ag
		y = ah
		goto f
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ai == aj {
		goto l
	}
	x = ai
	y = aj
f:
	if uint32(x) < uint32(y) {
		goto g
	}
h:
	z = 0
	A = d
m:
	aH = *(*int32)(unsafe.Add(a, uint32(A)+7))
	*(*int32)(unsafe.Add(a, uint32(o)+7)) = aH
	aL = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(o))) = aL
	B = 11
	aA = e + z*-11
	aB = z*B + d - B
	aC = G - 1
	if aC != 0 {
		b = k
		n = w
		c = p
		d = aB
		e = aA
		o = o - B
		G = aC
		goto i
	}
	q = aA + 11
	if l1&1 != 0 {
		goto n
	}
	aE = p
	aF = k
o:
	if base.B2i32(aF != q)|base.B2i32(aE != aB+11) == 0 {
		goto p
	}
	m.StepsLeft = f - 1
	Fn197(m, 21521804, 153, 21521880)
	a = m.M
	f = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = 1
	u = c
	goto k
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if O != P {
		g = O
		h = P
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q != R {
		g = Q
		h = R
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if S != T {
		g = S
		h = T
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if U != V {
		g = U
		h = V
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if W != X {
		g = W
		h = X
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Y != Z {
		g = Y
		h = Z
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aa != ab {
		g = aa
		h = ab
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if ac == ad {
		goto e
	}
	g = ac
	h = ad
a:
	if uint32(h) <= uint32(g) {
		goto e
	}
	goto d
g:
	z = 1
	A = e
	goto m
l:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if ak != al {
		i = ak
		j = al
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if am != an {
		i = am
		j = an
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ao != ap {
		i = ao
		j = ap
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if aq != ar {
		i = aq
		j = ar
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if as != at {
		i = as
		j = at
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if au != av {
		i = au
		j = av
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aw != ax {
		i = aw
		j = ax
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ay == az {
		goto h
	}
	i = ay
	j = az
b:
	if uint32(j) <= uint32(i) {
		goto h
	}
	goto g
n:
	aI = base.B2i32(uint32(k) < uint32(q))
	if uint32(k) < uint32(q) {
		goto q
	}
	C = p
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+7))
	*(*int32)(unsafe.Add(a, uint32(w)+7)) = aJ
	aM = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(w))) = aM
	aD = 11
	aE = p + base.B2i32(uint32(q) <= uint32(k))*aD
	aF = k + aI*aD
	goto o
q:
	C = k
	goto r
p:
	m.StepsLeft = f
	return
}
func Fn314(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, o, p, D, E, v, q, c, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, e, f, aN, aO, Z int32
	var aa, r, ab, ac, ad, ae, af, ag, w, g, l, ah, k, ai, aP, x int32
	var aQ, aR, aj, aS, ak, al, am, y, z, aT, an, aU, aV, aW, aX, A int32
	var ao, aY, B, ap, j, C, aZ, d, n, i, s, t, aq, ar, a0, a1 int32
	var a2, a3, as, a4, u, h int32
	var at, au, av int64
	aw = m.G0
	o = aw - 16
	m.G0 = o
	p = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = p + l0
	E = l1 - p
	v = E & 2147483632
	if v != 0 {
		goto h
	}
i:
	aa = E & 15
	if aa != 0 {
		goto j
	}
k:
	h = l1
b:
	m.G0 = o + 16
	m.StepsLeft = b
	return h
c:
	if uint32(l1) <= uint32(n) {
		goto l
	}
	i = n
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = i + l0
	t = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if t < 0 {
		goto n
	}
	u = i + 1
o:
	if uint32(u) < uint32(l1) {
		i = u
		goto m
	}
	h = u
	goto b
p:
	C = 21522476
	aZ = m.G0
	d = aZ - 32
	m.G0 = d
	if uint32(j) <= uint32(l1) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	au = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | au
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | au
	m.StepsLeft = b - 1
	Fn197(m, 8389200, d+16, C)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = af + p
	if uint32(l1) < uint32(w+4) {
		n = w
		goto c
	}
	g = w
	l = ag
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 30 <= uint32((l+62)&255) {
		goto r
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(g+l0+1))))
	if -64 <= aY {
		h = g
		goto b
	}
	B = g + 2
	if uint32(l1) < uint32(g+6) {
		n = B
		goto c
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(B+l0))))
	if ap < 0 {
		g = B
		l = ap
		goto d
	}
	j = g + 3
f:
	if uint32(j) <= uint32(l1) {
		p = j
		goto g
	}
	goto p
h:
	q = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = q + D
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if base.B2i32(0 <= base.I32_extend8_s(ax|(ay|(az|(aA|(aB|(aC|(aD|(aE|(aF|(aG|(aH|(aI|(aJ|(aK|(aL|aM)))))))))))))))) == 0 {
		goto t
	}
	Z = q + 16
	if v != Z {
		q = Z
		goto s
	}
	goto i
t:
	F = o + 8
	G = 0
	H = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if H < G {
		e = H
		f = G
		goto a
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if I < 0 {
		e = I
		f = 1
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if J < 0 {
		e = J
		f = 2
		goto a
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	if K < 0 {
		e = K
		f = 3
		goto a
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	if L < 0 {
		e = L
		f = 4
		goto a
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	if N < 0 {
		e = N
		f = 5
		goto a
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	if O < 0 {
		e = O
		f = 6
		goto a
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	if P < 0 {
		e = P
		f = 7
		goto a
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	if Q < 0 {
		e = Q
		f = 8
		goto a
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+9)))
	if R < 0 {
		e = R
		f = 9
		goto a
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+10)))
	if S < 0 {
		e = S
		f = 10
		goto a
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+11)))
	if T < 0 {
		e = T
		f = 11
		goto a
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+12)))
	if U < 0 {
		e = U
		f = 12
		goto a
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+13)))
	if V < 0 {
		e = V
		f = 13
		goto a
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+14)))
	if W < 0 {
		e = W
		f = 14
		goto a
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+15)))
	Y = X >> 31
	e = Y & X
	f = Y & 15
a:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = f
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(e)
	aN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	af = aN + q
	ag = aO
	goto e
j:
	r = v
	ab = aa
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(r+D))))
	if ac < 0 {
		af = r
		ag = ac
		goto e
	}
	ad = 1
	ae = ab - ad
	if ae != 0 {
		r = r + ad
		ab = ae
		goto u
	}
	goto k
r:
	ah = l & 255
	if uint32(ah) <= 239 {
		goto v
	}
	z = g + l0
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(z+3))))
	an = 2
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[0]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[1]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(z+an))))
	if aT&192<<(uint(an)%32)|(aU&aW|int32(uint32(aX)>>6)) != 514 {
		h = g
		goto b
	}
	A = g + 4
	if uint32(l1) < uint32(g+8) {
		n = A
		goto c
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(A+l0))))
	if ao < 0 {
		g = A
		l = ao
		goto d
	}
	j = g + 5
	goto f
v:
	k = g
	ai = l
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ai&255)+uint32(_consts[0]))))
	x = k + l0
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[1]))))
	aj = 2
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(x+aj))))
	if aP&aR|int32(uint32(aS)>>6) != aj {
		goto x
	}
	if uint32(l1) < uint32(k+7) {
		goto y
	}
	ak = 3
	al = k + ak
	am = int32(*(*uint8)(unsafe.Add(a, uint32(x+ak))))
	y = base.I32_extend8_s(am)
	if am&240 == 224 {
		k = al
		ai = y
		goto w
	}
	if y < 0 {
		g = al
		l = y
		goto d
	}
	j = k + 4
	goto f
y:
	n = k + 3
	goto c
x:
	h = k
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	av = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | av
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | av
	m.StepsLeft = b - 1
	Fn197(m, 8389257, d+16, C)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if base.B2i32(uint32(j) <= uint32(l1))|base.B2i32(uint32(l1) < uint32(l1)) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	at = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | at
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | at
	m.StepsLeft = b - 1
	Fn197(m, 8389105, d+16, C)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	h = n
	goto b
A:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	if -64 <= a4 {
		h = i
		goto b
	}
	u = aq
	goto o
B:
	ar = i + 3
	if uint32(l1) < uint32(ar) {
		goto C
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(t&255)+uint32(_consts[0]))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[1]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if a0&a2|int32(uint32(a3)>>6) == 2 {
		goto D
	}
	as = i
E:
	h = as
	goto b
F:
	aq = i + 2
	if uint32(aq) <= uint32(l1) {
		goto A
	}
	h = i
	goto b
n:
	if uint32((t+62)&255) < 30 {
		goto F
	}
	if uint32(t) < 4294967280 {
		goto B
	}
	h = i
	goto b
C:
	h = i
	goto b
D:
	as = ar
	goto E
}
func Fn346(m *base.Module, l0 int32, l1 int64) {
	g := m.StepsLeft
	e := m.M
	var z, ap, n, o, b, A, B, C, D, h, E, F, G, H, aq, I int64
	var J, ar, K, L, p, N, O, P, i, Q, R, S, as, T, U, at int64
	var V, W, q, X, Y int64
	var c, r, au, Z, aa, ab, s, ac, d, t, j, av, ad, ae, af, u int32
	var ag, a, f, v, w, x, y, k, ah, ai, aj, ak, al, l, am, an int32
	var ao, aw int32
	z = -2147483648
	ap = base.I64_div_s(l1*30-6810450, int64(10631))
	n = base.I64_extend_i32_u(base.B2i32(227014 < l1)) + ap
	if n <= z {
		o = z
	} else {
		o = n
	}
	if 2147483647 <= o {
		b = 2147483647
	} else {
		b = o
	}
	c = base.I32_wrap_i64(b)
	r = c - 1300
	if base.B2i32(c <= r)|base.B2i32(300 < uint32(r)) == 0 {
		A = 10631
		au = int32(*(*uint16)(unsafe.Add(e, uint32(r<<1)+uint32(_consts[2]))))
		J = b*A - A
		d = au
	} else {
		B = 11
		C = b * B
		D = C + 3
		h = 30
		E = base.I64_div_s(D, h)
		F = 63
		G = 10631
		H = b*G - G
		aq = base.I64_div_s(H, int64(-30))
		Z = base.I32_wrap_i64(E+b*98+(D-E*h)>>(uint(F)%64)+aq) - 98
		aa = base.I32_extend8_s(Z)
		ab = aa >> 7
		I = base.I64_rem_s(C+14, h)
		if uint64(I>>(uint(F)%64)&h+I) < uint64(B) {
			s = 3413
		} else {
			s = 1365
		}
		if aa < 0 {
			ac = s | 4096
		} else {
			ac = s
		}
		J = H
		d = (Z^ab-ab)<<13 | ac
	}
	ar = base.I64_div_s(J, int64(30))
	if 2147483646 < n {
		a = d
		f = c
	} else {
		K = base.I64_extend_i32_u(int32(uint32(d&57344) >> 13))
		if d&4096 != 0 {
			L = 0 - K
		} else {
			L = K
		}
		if l1 < ar+base.I64_extend_i32_u(base.I32_popcnt(d&4095)+348)+L+227015 {
			a = d
			f = c
		} else {
			t = c - 1299
			j = c + 1
			if base.B2i32(j <= t)|base.B2i32(300 < uint32(t)) == 0 {
				av = int32(*(*uint16)(unsafe.Add(e, uint32(t<<1)+uint32(_consts[2]))))
				a = av
				f = j
			} else {
				p = base.I64_extend_i32_s(j)
				N = 11
				O = p * N
				P = O + 3
				i = 30
				Q = base.I64_div_s(P, i)
				R = 63
				S = 10631
				as = base.I64_div_s(p*S-S, int64(-30))
				ad = base.I32_wrap_i64(p*98+Q+(P-Q*i)>>(uint(R)%64)+as) - 98
				ae = base.I32_extend8_s(ad)
				af = ae >> 7
				T = base.I64_rem_s(O+14, i)
				if uint64(T>>(uint(R)%64)&i+T) < uint64(N) {
					u = 3413
				} else {
					u = 1365
				}
				if ae < 0 {
					ag = u | 4096
				} else {
					ag = u
				}
				a = (ad^af-af)<<13 | ag
				f = j
			}
		}
	}
	v = a & 65535
	U = 10631
	at = base.I64_div_s(base.I64_extend_i32_s(f)*U-U, int64(30))
	V = base.I64_extend_i32_u(int32(uint32(v) >> 13))
	if a&4096 != 0 {
		W = 0 - V
	} else {
		W = V
	}
	q = at + W + 227015
	X = q + base.I64_extend_i32_u(base.I32_popcnt(a&4095)+348)
	if l1 < X {
		Y = l1
	} else {
		Y = X
	}
	if q <= l1 {
		w = base.I32_wrap_i64(Y - q)
	} else {
		w = 0
	}
	x = w & 65535
	y = base.I32_div_u_s(x, int32(30))
	k = y + 1
	ah = base.I32_popcnt(v&int32(int64(int32(-1)<<(uint(k&15)%32))^int64(int32(-1)))) + k&255*29
	if uint32(x) < uint32(ah) {
		ai = -1
		an = base.I32_popcnt(v&int32(int64(ai<<(uint(y&15)%32))^int64(ai))) + y*29
		ao = k
	} else {
		aj = ah
		ak = k
		for {
			g--
			if g < 0 {
				g = base.StepsOut(m, g)
			}
			al = -1
			l = ak + 1
			am = base.I32_popcnt(a&int32(int64(al<<(uint(l&15)%32))^int64(al))) + l&255*29
			if uint32(am) <= uint32(x) {
				aj = am
				ak = l
				continue
			}
			break
			break
		}
		an = aj
		ao = l
	}
	*(*uint8)(unsafe.Add(e, uint32(l0)+8)) = uint8(ao)
	*(*uint16)(unsafe.Add(e, uint32(l0)+4)) = uint16(a)
	*(*int32)(unsafe.Add(e, uint32(l0))) = f
	aw = w - an + 1
	*(*uint8)(unsafe.Add(e, uint32(l0)+9)) = uint8(aw)
	m.StepsLeft = g
	return
}
func Fn783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var af, b, ag, E, ah, ai, aj, F, ak, G, n, H, al, am, an, ao int32
	var ap, aq, I, u, J, v, j, w, ar, as, x, y, z, o, f, K int32
	var L, at, N, p, au, O, q, av, P, r, aw, d, e, k, Q, ax int32
	var s, A, ay, R, S, T, U, B, V, C, g, h, t, W, az, X int32
	var Y, D, Z, aA, aa, ab, ac, aB, ad, aC, aD, l, aE, aF, aG, aH int32
	var aI, aJ, i, aK, aL, aM, aN, aO, aP, aQ, ae, aR int32
	var aS int64
	_, _ = ag, aq
	af = m.G0
	b = af - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 187
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 160
	m.StepsLeft = c - 1
	ag = Fn805(m, b+144, l4+28)
	a = m.M
	c = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ah = 25946928
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[3]))))
	if ai != -1 {
		goto i
	}
j:
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	F = aj - 1
	ak = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32((ak-G)>>2) <= uint32(F) {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(G+F<<2)))
	if n == 0 {
		goto e
	}
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+143)) = uint8(H)
	al = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	m.StepsLeft = c - 1
	am = Fn784(m, b+268, l2, l3, b+144, al, l5, b+143, n, b+152, b+148, b+260)
	a = m.M
	c = m.StepsLeft
	if am == H {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+135)) = an
	aS = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	m.StepsLeft = c - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, b+128, b+138, b+116)
	a = m.M
	c = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(b)+148))
	u = *(*int32)(unsafe.Add(a, uint32(b)+152))
	J = I - u
	if 99 <= J {
		goto k
	}
	j = b + 16
	w = 0
l:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+143)))
	if ar == 1 {
		goto m
	}
	x = j
n:
	if uint32(u) < uint32(I) {
		goto o
	}
	ad = x
p:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	m.StepsLeft = c - 1
	aD = Fn992(m, j, b)
	a = m.M
	c = m.StepsLeft
	if aD != 1 {
		goto q
	}
	if w == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, w)
	a = m.M
	c = m.StepsLeft
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if l == 0 {
		i = 1
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aE != aF {
		i = 0
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+36))
	m.StepsLeft = c - 1
	aI = m.T0[aH].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	c = m.StepsLeft
	if aI != -1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	i = 1
c:
	if l2 == 0 {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aK != aL {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+36))
	m.StepsLeft = c - 1
	aO = m.T0[aN].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	c = m.StepsLeft
	if i^base.B2i32(aO == -1) != 0 {
		goto d
	}
g:
	aP = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aP | 2
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	m.StepsLeft = c - 1
	Fn806(m, b+144)
	a = m.M
	c = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if ae != 0 {
		goto u
	}
v:
	m.G0 = b + 272
	m.StepsLeft = c
	return aQ
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 16
	m.StepsLeft = c - 1
	Fn605(m, 25946928, b+128, 186)
	a = m.M
	c = m.StepsLeft
	goto j
q:
	m.StepsLeft = c - 1
	Fn11063(m, 8455811, 8627439)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = c - 1
	Fn624(m, 8518526, 0)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = c - 1
	Fn624(m, 8518371, 0)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = c - 1
	v = Fn1061(m, J+2)
	a = m.M
	c = m.StepsLeft
	if v == 0 {
		goto w
	}
	j = v
	w = v
	goto l
m:
	as = 45
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(as)
	x = j + 1
	goto n
o:
	y = x
	z = u
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = b + 116
	f = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	K = 10
	L = 0
	if base.B2i32(o&3 == L)|0 == L {
		goto y
	}
	d = o
	e = K
	k = 1
b:
	if k == 0 {
		goto h
	}
	Q = f & 255
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(Q == ax)|base.B2i32(uint32(e) < 4) == 0 {
		goto z
	}
	V = d
	C = e
A:
	if C == 0 {
		goto h
	}
	g = V
	h = C
a:
	t = g
	W = h
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if f&255 == az {
		goto C
	}
	X = 1
	Y = W - X
	if Y != 0 {
		t = t + X
		W = Y
		goto B
	}
h:
	D = 0
D:
	if D != 0 {
		goto E
	}
	Z = b + 126
F:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Z-b+b+12))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aA)
	aa = 1
	ab = y + aa
	ac = z + aa
	aB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(ac) < uint32(aB) {
		y = ab
		z = ac
		goto x
	}
	ad = ab
	goto p
y:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if at == f&255 {
		goto G
	}
	N = 9
	p = b + 117
	if base.B2i32(p&3 == 0)|0 != 0 {
		d = p
		e = N
		k = 1
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if au == f&255 {
		g = p
		h = N
		goto a
	}
	O = 8
	q = b + 118
	if base.B2i32(q&3 == 0)|0 != 0 {
		d = q
		e = O
		k = 1
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if av == f&255 {
		g = q
		h = O
		goto a
	}
	P = 7
	r = b + 119
	if base.B2i32(r&3 == 0)|0 != 0 {
		d = r
		e = P
		k = 1
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aw == f&255 {
		g = r
		h = P
		goto a
	}
	d = b + 120
	e = 6
	k = 1
	goto b
G:
	g = o
	h = K
	goto a
z:
	s = d
	A = e
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	R = ay ^ Q*16843009
	S = -2139062144
	if (16843008-R|R)&S != S {
		g = s
		h = A
		goto a
	}
	T = 4
	U = s + T
	B = A - T
	if 3 < uint32(B) {
		s = U
		A = B
		goto H
	}
	V = U
	C = B
	goto A
C:
	D = t
	goto D
E:
	Z = D
	goto F
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	i = base.B2i32(aJ == 0)
	goto c
s:
	if i != 0 {
		goto g
	}
	goto d
t:
	if i == 0 {
		goto g
	}
	goto d
u:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	m.StepsLeft = c - 1
	m.T0[aR].(func(*base.Module, int32))(m, ae)
	a = m.M
	c = m.StepsLeft
	goto v
}
func Fn792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, b, F, r, G, H, I, s, J, t, f, K, g, L, u, N int32
	var v, O, P, Q, R, i, d, S, j, h, e, T, w, x, U, y int32
	var z, V, A, B, W, C, D, k, l, n, o, X, Y, p, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var q int64
	_, _ = F, L
	E = m.G0
	b = E - 176
	m.G0 = b
	m.StepsLeft = c - 1
	F = Fn805(m, b+172, l3+28)
	a = m.M
	c = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	G = 25946928
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[3]))))
	if H != -1 {
		goto b
	}
c:
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	s = I - 1
	J = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32((J-t)>>2) <= uint32(s) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(t+s<<2)))
	if f == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	g = int32(*(*int8)(unsafe.Add(a, uint32(l5)+11)))
	L = base.B2i32(g < 0)
	if g < 0 {
		goto d
	}
	u = g
e:
	if u != 0 {
		goto f
	}
	i = 0
g:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	m.StepsLeft = c - 1
	Fn790(m, l2, i, b+172, b+168, b+167, b+166, b+152, b+136, b+120, b+116)
	a = m.M
	c = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	j = int32(*(*int8)(unsafe.Add(a, uint32(l5)+11)))
	if j < d {
		goto h
	}
	h = j
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if e < h {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+124))
	A = int32(*(*int8)(unsafe.Add(a, uint32(b)+131)))
	if A < 0 {
		goto k
	}
	B = A
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+140))
	C = int32(*(*int8)(unsafe.Add(a, uint32(b)+147)))
	if C < 0 {
		goto m
	}
	D = C
n:
	k = e + B + D + 2
o:
	if 101 <= uint32(k) {
		goto p
	}
	n = d
	o = b + 16
q:
	X = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l5)))
	if j < 0 {
		goto r
	}
	p = l5
s:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(b)+167)))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(b)+166)))
	m.StepsLeft = c - 1
	Fn791(m, o, b+12, b+8, X, p, p+h, f, i, b+168, Z, aa, b+152, b+136, b+120, e)
	a = m.M
	c = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	ad = Fn734(m, l1, o, ab, ac, l3, l4)
	a = m.M
	c = m.StepsLeft
	if n != 0 {
		goto t
	}
u:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(b)+131)))
	if ae < 0 {
		goto v
	}
w:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(b)+147)))
	if ag < 0 {
		goto x
	}
y:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(b)+163)))
	if ai < 0 {
		goto z
	}
A:
	m.StepsLeft = c - 1
	Fn806(m, b+172)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 176
	m.StepsLeft = c
	return ad
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 16
	m.StepsLeft = c - 1
	Fn605(m, 25946928, b+152, 186)
	a = m.M
	c = m.StepsLeft
	goto c
B:
	m.StepsLeft = c - 1
	Fn624(m, 8518526, 0)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c - 1
	Fn624(m, 8518371, 0)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	u = K
	goto e
f:
	N = *(*int32)(unsafe.Add(a, uint32(l5)))
	if g < 0 {
		goto C
	}
	v = l5
D:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+28))
	m.StepsLeft = c - 1
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, 45)
	a = m.M
	c = m.StepsLeft
	i = base.B2i32(O == R&255)
	goto g
C:
	v = N
	goto D
h:
	h = S
	goto i
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	w = int32(*(*int8)(unsafe.Add(a, uint32(b)+131)))
	if w < 0 {
		goto E
	}
	x = w
F:
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	y = int32(*(*int8)(unsafe.Add(a, uint32(b)+147)))
	if y < 0 {
		goto G
	}
	z = y
H:
	k = e + (h-e)<<1 + x + z + 1
	goto o
E:
	x = T
	goto F
G:
	z = U
	goto H
k:
	B = V
	goto l
m:
	D = W
	goto n
p:
	m.StepsLeft = c - 1
	l = Fn1061(m, k)
	a = m.M
	c = m.StepsLeft
	if l == 0 {
		goto B
	}
	n = l
	o = l
	goto q
r:
	p = Y
	goto s
t:
	m.StepsLeft = c - 1
	Fn1062(m, n)
	a = m.M
	c = m.StepsLeft
	goto u
v:
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	m.StepsLeft = c - 1
	Fn1062(m, af)
	a = m.M
	c = m.StepsLeft
	goto w
x:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+136))
	m.StepsLeft = c - 1
	Fn1062(m, ah)
	a = m.M
	c = m.StepsLeft
	goto y
z:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	m.StepsLeft = c - 1
	Fn1062(m, aj)
	a = m.M
	c = m.StepsLeft
	goto A
}
func Fn796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, b, F, r, G, H, I, s, J, t, f, K, g, L, u, N int32
	var v, O, P, Q, R, i, d, S, j, h, e, T, w, x, U, y int32
	var z, V, A, B, W, C, D, k, l, n, o, X, Y, p, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var q int64
	_, _ = F, L
	E = m.G0
	b = E - 496
	m.G0 = b
	m.StepsLeft = c - 1
	F = Fn805(m, b+492, l3+28)
	a = m.M
	c = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(b)+492))
	G = 25946920
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = G
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[7]))))
	if H != -1 {
		goto b
	}
c:
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	s = I - 1
	J = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32((J-t)>>2) <= uint32(s) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(t+s<<2)))
	if f == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	g = int32(*(*int8)(unsafe.Add(a, uint32(l5)+11)))
	L = base.B2i32(g < 0)
	if g < 0 {
		goto d
	}
	u = g
e:
	if u != 0 {
		goto f
	}
	i = 0
g:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = q
	m.StepsLeft = c - 1
	Fn794(m, l2, i, b+492, b+488, b+484, b+480, b+464, b+448, b+432, b+428)
	a = m.M
	c = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	j = int32(*(*int8)(unsafe.Add(a, uint32(l5)+11)))
	if j < d {
		goto h
	}
	h = j
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if e < h {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+436))
	A = int32(*(*int8)(unsafe.Add(a, uint32(b)+443)))
	if A < 0 {
		goto k
	}
	B = A
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+452))
	C = int32(*(*int8)(unsafe.Add(a, uint32(b)+459)))
	if C < 0 {
		goto m
	}
	D = C
n:
	k = e + B + D + 2
o:
	if 101 <= uint32(k) {
		goto p
	}
	n = d
	o = b + 16
q:
	X = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l5)))
	if j < 0 {
		goto r
	}
	p = l5
s:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+484))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+480))
	m.StepsLeft = c - 1
	Fn795(m, o, b+12, b+8, X, p, p+h<<2, f, i, b+488, Z, aa, b+464, b+448, b+432, e)
	a = m.M
	c = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	ad = Fn749(m, l1, o, ab, ac, l3, l4)
	a = m.M
	c = m.StepsLeft
	if n != 0 {
		goto t
	}
u:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(b)+443)))
	if ae < 0 {
		goto v
	}
w:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(b)+459)))
	if ag < 0 {
		goto x
	}
y:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(b)+475)))
	if ai < 0 {
		goto z
	}
A:
	m.StepsLeft = c - 1
	Fn806(m, b+492)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 496
	m.StepsLeft = c
	return ad
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 448
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 16
	m.StepsLeft = c - 1
	Fn605(m, 25946920, b+464, 186)
	a = m.M
	c = m.StepsLeft
	goto c
B:
	m.StepsLeft = c - 1
	Fn624(m, 8518526, 0)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c - 1
	Fn624(m, 8518371, 0)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	u = K
	goto e
f:
	N = *(*int32)(unsafe.Add(a, uint32(l5)))
	if g < 0 {
		goto C
	}
	v = l5
D:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+44))
	m.StepsLeft = c - 1
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, 45)
	a = m.M
	c = m.StepsLeft
	i = base.B2i32(O == R)
	goto g
C:
	v = N
	goto D
h:
	h = S
	goto i
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+436))
	w = int32(*(*int8)(unsafe.Add(a, uint32(b)+443)))
	if w < 0 {
		goto E
	}
	x = w
F:
	U = *(*int32)(unsafe.Add(a, uint32(b)+452))
	y = int32(*(*int8)(unsafe.Add(a, uint32(b)+459)))
	if y < 0 {
		goto G
	}
	z = y
H:
	k = e + (h-e)<<1 + x + z + 1
	goto o
E:
	x = T
	goto F
G:
	z = U
	goto H
k:
	B = V
	goto l
m:
	D = W
	goto n
p:
	m.StepsLeft = c - 1
	l = Fn1061(m, k<<2)
	a = m.M
	c = m.StepsLeft
	if l == 0 {
		goto B
	}
	n = l
	o = l
	goto q
r:
	p = Y
	goto s
t:
	m.StepsLeft = c - 1
	Fn1062(m, n)
	a = m.M
	c = m.StepsLeft
	goto u
v:
	af = *(*int32)(unsafe.Add(a, uint32(b)+432))
	m.StepsLeft = c - 1
	Fn1062(m, af)
	a = m.M
	c = m.StepsLeft
	goto w
x:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+448))
	m.StepsLeft = c - 1
	Fn1062(m, ah)
	a = m.M
	c = m.StepsLeft
	goto y
z:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+464))
	m.StepsLeft = c - 1
	Fn1062(m, aj)
	a = m.M
	c = m.StepsLeft
	goto A
}
func Fn841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	h := m.StepsLeft
	a := m.M
	var Q, e, b, i, f, c, l, n, w, R, x, S, o, p, T, y int32
	var z, A, U, B, V, C, j, q, D, E, r, g, F, G, W, H int32
	var I, J, K, s, X, L, Y, N, Z, t, u, aa, O, ab, P, ac int32
	var ad, v, k, d, ae, af int32
	Q = m.G0
	e = Q - 16
	m.G0 = e
	b = e + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	i = e + 12
	*(*int32)(unsafe.Add(a, uint32(i))) = l2
	if uint32(l2) < uint32(l3) {
		goto d
	}
e:
	k = 0
c:
	d = k
a:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l7))) = af
	m.G0 = e + 16
	m.StepsLeft = h
	return d
d:
	f = l2
f:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(c) <= 127 {
		goto g
	}
	if uint32(c) <= 2047 {
		goto h
	}
	if uint32(c) <= 55295 {
		goto i
	}
	if uint32(c) <= 56319 {
		goto j
	}
	if uint32(c) < 57344 {
		d = 2
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if l6-t < 3 {
		d = 1
		goto a
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + u
	aa = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aa)
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = O + u
	ab = int32(uint32(c)>>6) & 191
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ab)
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P + u
	ac = c&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(ac)
b:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	v = ad + 2
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if uint32(v) < uint32(l3) {
		f = v
		goto f
	}
	goto e
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l6-l <= 0 {
		k = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(c)
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if l6-n < 2 {
		d = 1
		goto a
	}
	w = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + w
	R = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(R)
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x + w
	S = c&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(S)
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if l6-o < 3 {
		d = 1
		goto a
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + p
	T = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(T)
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = y + p
	z = 63
	A = 128
	U = int32(uint32(c)>>6)&z | A
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(U)
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B + p
	V = c&z | A
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(V)
	goto b
j:
	C = 1
	if l3-f < 3 {
		k = C
		goto c
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if j&64512 != 56320 {
		d = 2
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if l6-q < 4 {
		k = C
		goto c
	}
	D = 10
	E = c & 960
	if 1048575 < uint32(j&1023|(c<<(uint(D)%32)&64512|E<<(uint(D)%32))) {
		d = 2
		goto a
	}
	r = 2
	*(*int32)(unsafe.Add(a, uint32(i))) = f + r
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + g
	F = 6
	G = int32(uint32(E)>>(uint(F)%32)) + g
	W = int32(uint32(G)>>(uint(r)%32)) | 240
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(W)
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = H + g
	I = 4
	J = 48
	K = 15
	s = 128
	X = G<<(uint(I)%32)&J | int32(uint32(c)>>(uint(r)%32))&K | s
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(X)
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = L + g
	Y = int32(uint32(j)>>(uint(F)%32))&K | c<<(uint(I)%32)&J | s
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(Y)
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = N + g
	Z = j&63 | s
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(Z)
	goto b
}
func Fn1120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, g, u, d, v, h, w, i, x, j, k, y, l, z, e, A int32
	var f, B, n, o, p, C, q, D, E, F, r, G, H, b, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if u&48 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	b = *(*int32)(unsafe.Add(a, uint32(H)))
	if b == 25377512 {
		goto e
	}
	if b == 25358736 {
		goto f
	}
	if b == 25377272 {
		goto g
	}
	if b == 25380952 {
		goto h
	}
	if b == 25358648 {
		goto i
	}
	if b == 25457472 {
		goto j
	}
	s = 0
	if base.B2i32(base.B2i32(b == 25454080)|base.B2i32(b == 25454032) == s)&base.B2i32(b != 25454056) == s {
		goto k
	}
	if base.B2i32(b != 25489032)&base.B2i32(b != 25489056) == 0 {
		goto l
	}
	if b == 25361976 {
		goto m
	}
	if b == 25377320 {
		goto n
	}
	if b == 25377296 {
		goto o
	}
	if b == 25380976 {
		goto p
	}
	if b == 25376928 {
		goto q
	}
	if b == 25376952 {
		goto r
	}
	if base.B2i32(b != 25454128)&base.B2i32(b != 25454104) == 0 {
		goto s
	}
	if base.B2i32(uint32(b) < 25511696)|base.B2i32(25512032 <= uint32(b)) == 0 {
		goto t
	}
	if b == 25358672 {
		goto u
	}
	if base.B2i32(b != 25515568)&base.B2i32(b != 25515592) == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 18
	m.StepsLeft = c
	return 1
d:
	d = m.G0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h = v + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = h
	w = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	i = base.B2i32(uint32(w) <= uint32(h))
	if i == 0 {
		goto w
	}
x:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if j != 0 {
		goto y
	}
z:
	e = 1
b:
	if i == 0 {
		goto A
	}
B:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1304)))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+1304)) = uint8(n)
	o = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 135, o, n)
	a = m.M
	c = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(p < 2)|base.B2i32(p == 3) == 0 {
		goto C
	}
D:
	*(*uint8)(unsafe.Add(a, uint32(f)+1304)) = uint8(B)
	r = o
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = G - 1
	m.G0 = d
	m.StepsLeft = c
	return r
c:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+96))
	m.StepsLeft = c - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	r = F
	goto E
w:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(x) < uint32(d) {
		goto c
	}
	goto x
y:
	k = 2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	l = *(*int32)(unsafe.Add(a, uint32(y)+568))
	if l == 0 {
		e = k
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+296))
	if z != l {
		e = k
		goto b
	}
	goto z
A:
	A = *(*int32)(unsafe.Add(a, uint32(l0+92+e<<2)))
	if uint32(A) < uint32(d) {
		goto c
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto D
a:
	m.StepsLeft = c
	return 1
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 6
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 9
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 10
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 11
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 12
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 13
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 14
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	goto a
}
func Fn1237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, n, ag, u, v, B, ah, ai, w, aj, o, ak, al, am, an, C int32
	var ao, p, D, ap, aq, ar, as, at, au, d, x, av, E, aw, F, y int32
	var ax, ay, G, H, az, aA, I, aB, J, K, aC, aD, L, aE, c, N int32
	var i, aF, aG, O, aH, aI, aJ, aK, e, P, q, aL, aM, Q, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, k, R, S, T, z, aW, U, aX, l int32
	var V, W, aY, aZ, a0, X, a1, a2, Y, a3, Z, r int32
	var f, A, s, t, j, aa, ab, ac, ad int64
	var a4, g, ae, h float64
	af = m.G0
	n = af - 16
	m.G0 = n
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if u != 0 {
		goto j
	}
	v = 8637704
k:
	f = *(*int64)(unsafe.Add(a, uint32(v)))
	if f&-2147483648 == -541165879296 {
		goto l
	}
	A = f & -4294967296
	if A == -523986010112 {
		w = u
		s = 0
		goto f
	}
	if A == -541165879296 {
		h = base.F64_convert_i32_s(base.I32_wrap_i64(f))
		goto d
	}
	if uint64(f) < 18446743528248705024 {
		goto m
	}
	if A != -489626271744 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f))))
	if B&2048 == 0 {
		goto i
	}
	h = base.F64_convert_i32_u(int32(uint32(B) >> 16))
d:
	if base.F64_lt(h, float64(0))|base.F64_ge(h, float64(9.007199254740992e+15)) == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	b = m.StepsLeft
o:
	r = 0
g:
	m.G0 = n + 16
	m.StepsLeft = b
	return r
f:
	if uint32(w) < 2 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	j = t & -4294967296
	if base.B2i32(j == -541165879296)|base.B2i32(j == -515396075520)|(base.B2i32(t&-17179869184 == -532575944704)|base.B2i32(uint64(t) < 18446743528248705024))|(base.B2i32(j == -485331304448)|base.B2i32(j == -493921239040)|base.B2i32(j == -489626271744)) != 0 {
		goto a
	}
	if j != -498216206336 {
		goto p
	}
	o = base.I32_wrap_i64(t)
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if al&48 != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+8))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if an != 25437567 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if ao&48 != 0 {
		goto a
	}
	p = o
	D = C
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aq != 25437567 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p&-1048576)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+672))
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if as == au {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if d == 0 {
		goto c
	}
	x = d & -1048576
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if av != 0 {
		goto c
	}
	E = x - -64
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(d)>>6)&16380-256)))))
	F = int32(uint32(d) >> 3)
	if int32(uint32(aw)>>(uint(F)%32))&1 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+32))
	ax = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	if ax != 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aB == 1 {
		goto c
	}
	J = 1
	K = F&131071 + J
	aC = 0
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(K)>>3)&32764-256)))))
	if int32(uint32(aD)>>(uint(K)%32))&J == aC {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
c:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if aE&48 == 0 {
		p = d
		D = L
		goto q
	}
a:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if N != 0 {
		l = N
		goto e
	}
	i = 0
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF-16))))
	if aG&8 != 0 {
		e = i
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if aa&-4294967296 == -515396075520 {
		e = i
		goto b
	}
	O = base.I32_wrap_i64(aa)
	if O == 0 {
		e = i
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(O+40)))
	if base.B2i32(ab&8 == 0) == 0 {
		goto s
	}
	if ab&16 == 0 {
		e = i
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aH != 0 {
		e = i
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if aI != 0 {
		e = i
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if aJ != 0 {
		e = 1
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	e = base.B2i32(aK != 0)
b:
	P = e
t:
	if P != 0 {
		goto u
	}
	q = 0
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL-16))))
	if aM&8 == q {
		l = q
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP != 25489056 {
		l = q
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aQ == 0 {
		l = q
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)+8))))
	aT = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	k = *(*int32)(unsafe.Add(a, uint32(aV)))
	if base.B2i32(uint32(k) < 25493792)|base.B2i32(25494656 <= uint32(k)) != 0 {
		goto v
	}
	R = 25494368
	if uint32(k) < uint32(R) {
		goto w
	}
	S = R
x:
	if uint32(k) < 25494080 {
		goto y
	}
	T = S
z:
	z = base.I32_div_s(k-T, int32(24))
	if base.B2i32(14 < uint32(z))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(z)%32))&1 == 0) != 0 {
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[9])))
	U = aW
B:
	aX = base.I32_div_u_s(aS-aT, U)
	l = aX
e:
	ac = s + 1
	V = 0
	if base.B2i32(base.B2i32(ac == 0) == V)&base.B2i32(uint64(ac) <= uint64(base.I64_extend_i32_u(l))) == V {
		goto C
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+40)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+base.I32_wrap_i64(s)))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(a0)
	r = 1
	goto g
j:
	v = ag
	goto k
l:
	w = u
	s = f & 2147483647
	goto f
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	w = ai
	s = base.I64_trunc_sat_f64_u(h)
	goto f
m:
	g = base.F64_reinterpret_i64(f)
D:
	if base.F64_eq(g, float64(0)) != 0 {
		h = float64(0)
		goto d
	}
	if base.F64_eq(g, g) != 0 {
		goto E
	}
	ae = float64(0)
F:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(g)&9223372036854775807) {
		h = ae
		goto d
	}
	h = base.F64_add(base.F64_trunc(g), float64(0))
	goto d
i:
	m.StepsLeft = b - 1
	ah = Fn1672(m, l0, v, n+8)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto o
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	g = a4
	goto D
E:
	ae = g
	goto F
u:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1-16))))
	if a2&8 != 0 {
		goto h
	}
	ad = *(*int64)(unsafe.Add(a, uint32(X+16)))
	if ad&-4294967296 == -515396075520 {
		goto h
	}
	Y = base.I32_wrap_i64(ad)
	if Y == 0 {
		goto h
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+40))))
	if a3&8 != 0 {
		Z = 602
		goto G
	}
h:
	Z = 605
G:
	m.StepsLeft = b - 1
	Fn1069(m, l0, Z, 0)
	a = m.M
	b = m.StepsLeft
	r = 0
	goto g
p:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ay = *(*int32)(unsafe.Add(a, uint32(y)+4))
	G = 7
	H = d & G
	if H == G {
		goto H
	}
	I = H
I:
	m.StepsLeft = b - 1
	Fn3508(m, ay, d&-8, I)
	a = m.M
	b = m.StepsLeft
	goto c
H:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(az<<2)+uint32(_consts[11])))
	I = aA
	goto I
s:
	P = 1
	goto t
A:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
v:
	U = 1
	goto B
w:
	S = 25494080
	goto x
y:
	T = 25493792
	goto z
C:
	W = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 26, W, 1)
	a = m.M
	b = m.StepsLeft
	r = W
	goto g
}
func Fn1356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aw, b, y, ax, ay, az, aA, z, D, i, d, E, j, aB, aC, aD int32
	var aE, F, aF, G, aG, aH, aI, aJ, H, I, J, K, r, aK, s, aL int32
	var L, k, aM, aN, aO, aP, N, aQ, aR, aS, aT, aU, aV, O, P, Q int32
	var R, t, aW, aX, aY, aZ, u, f, a0, S, l, a1, a2, a3, a4, T int32
	var a5, U, a6, a7, a8, a9, ba, bb, V, W, X, Y, p, bc, bd, be int32
	var bf, bg, v, Z, n, bh, bi, bj, bk, aa, bl, bm, bn, ab, bo, bp int32
	var bq, ac, ad, ae, af, br, A, ag, bs, bt, bu, bv, q, bw, ah, bx int32
	var ai, by, bz, bA, w, bB, g, bC, aj, ak, al, bD, bE, bF, bG, e int32
	var bH, am, an, bI, bJ, ao, B, ap, bK, aq, bL, bM, bN, bO, h, ar int32
	var as, o int32
	var x, at, bP, au, bQ, bR, av, C int64
	_, _ = aL, a0
	aw = m.G0
	b = aw - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l2 + 16
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(base.B2i32(x == -506806140923))
	at = x & -4294967296
	if at != -515396075520 {
		goto l
	}
	au = x
m:
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25954168
	aA = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 343597383688
	z = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	D = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 | D
	i = 0
	d = b + 12
	E = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if aB == D {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aH-j) <= 12 {
		goto o
	}
	H = j
p:
	I = H + 13
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	if uint32(j) <= uint32(I) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 128
	m.StepsLeft = c
	return o
h:
	bG = m.G0
	e = bG - 32
	m.G0 = e
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	am = bH - 16
	av = *(*int64)(unsafe.Add(a, uint32(am)))
	if av&-4294967296 == -498216206336 {
		goto s
	}
t:
	m.StepsLeft = c - 1
	B = Fn6416(m, l0, 1, am, 25355324)
	a = m.M
	c = m.StepsLeft
	if B == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	m.StepsLeft = c - 1
	Fn1071(m, l0, 12, e+16)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, B)
	a = m.M
	c = m.StepsLeft
g:
	m.G0 = e + 32
	o = 0
	goto c
u:
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+4)))
	if bE&48 != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	bF = Fn5044(m, l0, 525, 526, b)
	a = m.M
	c = m.StepsLeft
	o = bF
	goto c
l:
	if at != -498216206336 {
		goto h
	}
	y = base.I32_wrap_i64(x)
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az != 25358648 {
		goto u
	}
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(y+16))))
	au = bP
	goto m
b:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	switch bC - 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		o = g
		goto c
	}
d:
	if s == 0 {
		g = i
		goto b
	}
	if base.I32_wrap_i64(au) != 0 {
		goto x
	}
	f = b + 12
	a0 = 8505038
	S = b + 16
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if a1 == 1 {
		goto y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(a9-l) <= 4 {
		goto z
	}
	V = l
A:
	W = V + 5
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	if uint32(l) <= uint32(W) {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aC) < uint32(j+13) {
		goto C
	}
	F = j
D:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = F + aF
	bQ = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(G)+5)) = bQ
	bR = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(G))) = bR
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aG + 13
	s = 1
	goto d
C:
	m.StepsLeft = c - 1
	aD = Fn1105(m, E, 13)
	a = m.M
	c = m.StepsLeft
	if aD != 0 {
		aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
		F = aE
		goto D
	}
	s = 0
	goto d
o:
	m.StepsLeft = c - 1
	aI = Fn1106(m, E, 13)
	a = m.M
	c = m.StepsLeft
	if aI != 0 {
		aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
		H = aJ
		goto p
	}
	s = 0
	goto d
q:
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J != 0 {
		goto E
	}
	K = 2
F:
	r = j<<1 + K
	aK = 40
	*(*uint16)(unsafe.Add(a, uint32(r)+24)) = uint16(aK)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 30962664056619116
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 31244199160578080
	*(*int64)(unsafe.Add(a, uint32(r))) = 33495956027473960
	s = 1
	goto d
E:
	K = J
	goto F
i:
	Z = b + 16
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bh == 1 {
		goto G
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(bo-n) <= 1 {
		goto H
	}
	ac = n
I:
	ad = ac + 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	if uint32(ad) < uint32(n) {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ae != 0 {
		goto J
	}
	af = 2
K:
	*(*int32)(unsafe.Add(a, uint32(n<<1+af))) = 2687017
	br = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = br
L:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if ag == A {
		goto M
	}
	if 1073741823 <= uint32(A-ag) {
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	by = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if by == 1 {
		goto O
	}
	m.StepsLeft = c - 1
	bA = Fn5138(m, b+12, ai, 0)
	a = m.M
	c = m.StepsLeft
	w = bA
j:
	if w == 0 {
		g = i
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(bB-16))) = base.I64_extend_i32_u(w) | -489626271744
	g = 1
	goto b
x:
	aL = 8500503
	L = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if aM == 1 {
		goto P
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aT-k) <= 3 {
		goto Q
	}
	O = k
R:
	P = O + 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = P
	if uint32(k) <= uint32(P) {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if u != 0 {
		goto i
	}
	g = i
	goto b
P:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aN) < uint32(k+4) {
		goto T
	}
	N = k
U:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(N+aQ))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aS + 4
	u = 1
	goto e
T:
	m.StepsLeft = c - 1
	aO = Fn1105(m, L, 4)
	a = m.M
	c = m.StepsLeft
	if aO != 0 {
		aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
		N = aP
		goto U
	}
	u = 0
	goto e
Q:
	m.StepsLeft = c - 1
	aU = Fn1106(m, L, 4)
	a = m.M
	c = m.StepsLeft
	if aU != 0 {
		aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
		O = aV
		goto R
	}
	u = 0
	goto e
S:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q != 0 {
		goto V
	}
	R = 2
W:
	t = k<<1 + R
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(aW)
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(aX)
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(aY)
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(aZ)
	u = 1
	goto e
V:
	R = Q
	goto W
f:
	if v == 0 {
		g = i
		goto b
	}
	goto i
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(a2) < uint32(l+5) {
		goto X
	}
	T = l
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = T + a5
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(U)+4)) = uint8(a6)
	a7 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(U))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a8 + 5
	v = 1
	goto f
X:
	m.StepsLeft = c - 1
	a3 = Fn1105(m, S, 5)
	a = m.M
	c = m.StepsLeft
	if a3 != 0 {
		a4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
		T = a4
		goto Y
	}
	v = 0
	goto f
z:
	m.StepsLeft = c - 1
	ba = Fn1106(m, S, 5)
	a = m.M
	c = m.StepsLeft
	if ba != 0 {
		bb = *(*int32)(unsafe.Add(a, uint32(f)+16))
		V = bb
		goto A
	}
	v = 0
	goto f
B:
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if X != 0 {
		goto Z
	}
	Y = 2
aa:
	p = l<<1 + Y
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bc)
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(bd)
	be = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(be)
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(bf)
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*uint16)(unsafe.Add(a, uint32(p)+8)) = uint16(bg)
	v = 1
	goto f
Z:
	Y = X
	goto aa
G:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(bi) < uint32(n+2) {
		goto ab
	}
	aa = n
ac:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bm = 10537
	*(*uint16)(unsafe.Add(a, uint32(aa+bl))) = uint16(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ab = bn + 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	A = ab
	goto L
ab:
	m.StepsLeft = c - 1
	bj = Fn1105(m, Z, 2)
	a = m.M
	c = m.StepsLeft
	if bj == 0 {
		g = i
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aa = bk
	goto ac
H:
	m.StepsLeft = c - 1
	bp = Fn1106(m, Z, 2)
	a = m.M
	c = m.StepsLeft
	if bp == 0 {
		g = i
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ac = bq
	goto I
J:
	af = ae
	goto K
M:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+112))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[23])))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+448))
	w = bv
	goto j
N:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+160))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(q)+160)) = bw + ah
	m.StepsLeft = c - 1
	Fn11038(m, q, 129, 0, ah)
	a = m.M
	c = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(q)+160))
	*(*int32)(unsafe.Add(a, uint32(q)+160)) = bx - 1
	g = i
	goto b
O:
	m.StepsLeft = c - 1
	bz = Fn5137(m, b+12, ai, 0)
	a = m.M
	c = m.StepsLeft
	w = bz
	goto j
k:
	m.StepsLeft = c - 1
	Fn1062(m, al)
	a = m.M
	c = m.StepsLeft
	o = g
	goto c
w:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ak == z {
		o = g
		goto c
	}
	al = ak
	goto k
v:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aj != z {
		al = aj
		goto k
	}
	o = g
	goto c
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	m.StepsLeft = c - 1
	ap = Fn5683(m, l0, an, e+28)
	a = m.M
	c = m.StepsLeft
	if ap != 0 {
		goto ae
	}
af:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+28))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = as
	if ar == as {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, ar)
	a = m.M
	c = m.StepsLeft
	goto g
s:
	an = base.I32_wrap_i64(av)
	bI = *(*int32)(unsafe.Add(a, uint32(an)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ao = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if base.B2i32(ao == 25515568)|base.B2i32(ao == 25515592) != 0 {
		goto ad
	}
	goto t
ae:
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int64)(unsafe.Add(a, uint32(bK-8)))
	if 18446743528248705024 <= uint64(C) {
		goto ag
	}
	aq = 0
ah:
	switch aq {
	case 0, 2:
		h = 8463970
		goto a
	default:
	case 4:
		goto ai
	case 6:
		goto aj
	case 8:
		goto ak
	case 10:
		goto al
	case 12:
		goto am
	case 13:
		goto an
	case 14:
		goto ao
	case 15:
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	m.StepsLeft = c - 1
	Fn1071(m, l0, 46, e)
	a = m.M
	c = m.StepsLeft
	goto af
ak:
	h = 8477382
	goto a
al:
	h = 8534366
	goto a
am:
	bL = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(C))))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	h = bO
	goto a
an:
	h = 8411591
	goto a
ap:
	h = 8479425
	goto a
ao:
	h = 8493787
	goto a
ai:
	h = 8480040
	goto a
aj:
	h = 8529440
	goto a
ag:
	aq = base.I32_wrap_i64(int64(uint64(C)>>32)) & 15
	goto ah
}
func Fn1410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, aF, b, aG, aH, aI, F, aJ, Z, G, H, aK, aa, I, J, ab int32
	var ac, aL, aM, aN, aO, aP, aQ, K, aR, aS, ad, f, s, aT, o, ae int32
	var af, t, ag, L, N, ah, ai, aj, ak, aU, al, am, an, ao, O, P int32
	var Q, ap, aV, aq, ar, as, R, aW, aX, aY, d, at, j, p, au, aZ int32
	var av, e, aw, ax, ay, k, q, u, a0, a1, a2, az, v, a3, w, S int32
	var r, i, x, a4, a5, T, U, a6, a7, y, a8, z, a9, A, V, l int32
	var B, ba, W, X, aA, aB, Y, aC, aD, C, bb, bc, bd, be, bf, bg int32
	var bh, D, bi, aE, bj, bk, bl, bm, bn, bo, bp, bq int32
	var g, n, E int64
	_, _, _, _, _ = aL, a2, a6, a7, ba
	h = 0
	aF = m.G0
	b = aF - 416
	m.G0 = b
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + 148
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aH = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 25432296
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aG
	F = b + 208
	aJ = m.G0
	Z = aJ - 16
	m.G0 = Z
	*(*int64)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = g
	m.G0 = Z + 16
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = n
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = G
	H = b + 304
	aK = m.G0
	aa = aK - 16
	m.G0 = aa
	*(*int64)(unsafe.Add(a, uint32(H))) = n
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = n
	m.G0 = aa + 16
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = E
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+412)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = I
	m.StepsLeft = c - 1
	Fn4940(m, b+144, I)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn6591(m, b+24)
	a = m.M
	c = m.StepsLeft
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if J == 0 {
		goto h
	}
	ab = 2
	ac = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if base.B2i32(J != ab)|base.B2i32(ac != ab) == 0 {
		goto i
	}
	switch J - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
h:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = c - 1
	aL = Fn6593(m, b+24)
	a = m.M
	c = m.StepsLeft
	goto g
b:
	p = j & -4
	switch j&3 - 1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	D = p + 12
d:
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi
	aE = 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + aE
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + aE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	bl = Fn1407(m, l0, l1, 0, j, b+20, bk, l2)
	a = m.M
	c = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 25432296
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+412)))
	if 3 <= uint32(bo) {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	m.G0 = b + 416
	m.StepsLeft = c
	return bl
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+364))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+360))
	ad = aR - aS
	f = 0
	s = *(*int32)(unsafe.Add(a, uint32(aQ)+48))
	if s == f {
		d = f
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aT == 0 {
		d = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ae = -2
	af = K * -480352335
	if uint32(af) <= 1 {
		goto q
	}
	t = af & ae
r:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	L = int32(uint32(t) >> (uint(ag) % 32))
	N = *(*int32)(unsafe.Add(a, uint32(o+L<<2)))
	if N == 0 {
		d = f
		goto a
	}
	ah = 32 - ag
	if o != 0 {
		goto s
	}
	ai = 0
t:
	aj = o + ai<<2
	if t == N&-2 {
		goto u
	}
v:
	al = -1
	am = int32(int64(al<<(uint(ah)%32)) ^ int64(al))
	an = am & (L + 1)
	ao = *(*int32)(unsafe.Add(a, uint32(o+an<<2)))
	if ao == 0 {
		d = f
		goto a
	}
	O = 2
	P = ao
	Q = an
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if t == P&-2 {
		goto x
	}
y:
	aq = (O + Q) & am
	ar = *(*int32)(unsafe.Add(a, uint32(o+aq<<2)))
	if ar != 0 {
		O = O + 1
		P = ar
		Q = aq
		goto w
	}
	d = f
a:
	if d != 0 {
		goto z
	}
	at = 0
A:
	j = at
	goto b
j:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j = aP
	goto b
k:
	if ac != 1 {
		aO = *(*int32)(unsafe.Add(a, uint32(b)+104))
		j = aO - 32 | 3
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aM != 1 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	j = aN - 48 | 1
	goto b
q:
	t = ae
	goto r
s:
	ai = int32(1) << (uint(ah) % 32)
	goto t
f:
	if uint32(as) < 2 {
		d = f
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if uint32(aW) <= uint32(ad) {
		d = f
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+ad<<2)))
	d = aY
	goto a
u:
	ak = aj + L*20
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aU == K {
		as = N
		R = ak
		goto f
	}
	goto v
x:
	ap = aj + Q*20
	aV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aV == K {
		as = P
		R = ap
		goto f
	}
	goto y
z:
	at = d | 2
	goto A
m:
	D = p + 28
	goto d
n:
	au = 0
	aZ = m.G0
	av = 32
	e = aZ - av
	m.G0 = e
	aw = *(*int32)(unsafe.Add(a, uint32(p)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = au
	ax = p + av
	m.StepsLeft = c - 1
	ay = Fn7352(m, aw, e+8)
	a = m.M
	c = m.StepsLeft
	if ay == au {
		C = ax
		goto e
	}
	k = aw
	q = ay
	u = ax
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+24)))
	if uint32((a1-1)&255) < 2 {
		C = u
		goto e
	}
	a2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(q)+280)), base.Ui32(int32(1))))
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+276))))
	v = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if v != 0 {
		goto C
	}
D:
	a6 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(q)+280)), base.Ui32(int32(1))))
c:
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	m.StepsLeft = c - 1
	aD = Fn7352(m, aC, e+8)
	a = m.M
	c = m.StepsLeft
	if aD != 0 {
		k = aC
		q = aD
		u = Y
		goto B
	}
	C = Y
e:
	bb = *(*int32)(unsafe.Add(a, uint32(C+8)))
	m.StepsLeft = c - 1
	bc = Fn7170(m, bb)
	a = m.M
	c = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	m.G0 = e + 32
	bh = *(*int32)(unsafe.Add(a, uint32(bg+56)))
	D = bh + 836
	goto d
l:
	D = p + 12
	goto d
E:
	m.StepsLeft = c - 1
	Fn10874(m, l, y)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = c - 1
	Fn10874(m, r, v)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	a7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(q)+280)), base.Ui32(int32(1))))
	y = *(*int32)(unsafe.Add(a, uint32(i)+132))
	if y == 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	z = k - a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+128))
	A = 0
	V = y
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = int32(uint32(V-A)>>1) + A
	if uint32(y) <= uint32(l) {
		goto E
	}
	B = *(*int32)(unsafe.Add(a, uint32(a9+l<<2)))
	if B != z {
		goto I
	}
	aA = 12
	m.StepsLeft = c - 1
	Fn7090(m, e+aA, i+104, l, i+84)
	a = m.M
	c = m.StepsLeft
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if uint32(aA) < uint32(aB) {
		goto c
	}
	if int32(1)<<(uint(aB)%32)&4246 != 0 {
		C = u
		goto e
	}
	goto c
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(az)))
	w = 0
	S = v
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = int32(uint32(S-w)>>1) + w
	if uint32(v) <= uint32(r) {
		goto F
	}
	i = *(*int32)(unsafe.Add(a, uint32(a3+r<<2)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a4 = base.B2i32(uint32(k) < uint32(x))
	if a4 == 0 {
		goto K
	}
L:
	if uint32(k) < uint32(x) {
		goto M
	}
	T = S
N:
	if uint32(k) < uint32(x) {
		goto O
	}
	U = r + 1
P:
	if T != U {
		w = U
		S = T
		goto J
	}
	goto D
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(k) < uint32(x+a5) {
		goto G
	}
	goto L
M:
	T = r
	goto N
O:
	U = w
	goto P
I:
	ba = base.B2i32(uint32(z) < uint32(B))
	if uint32(z) < uint32(B) {
		goto Q
	}
	W = V
R:
	if uint32(z) < uint32(B) {
		goto S
	}
	X = l + 1
T:
	if W != X {
		A = X
		V = W
		goto H
	}
	goto c
Q:
	W = l
	goto R
S:
	X = A
	goto T
o:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1415(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, B int64
	var r, C, s, D, t, E, u, F, U, V, W, G, H, I, d, j int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, J, v, c, aj int32
	var k, w, l, ak, f, g, al, h, n, o, K, L, x, N, y, O int32
	var z, P, am, an, ao, Q, R, S, e, p, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, T, i, q, aB int32
	_, _, _, _, _, _, _, _, _, _ = W, Z, ac, af, ai, ao, ar, au, ax, aA
	A = *(*int64)(unsafe.Add(b, uint32(l1+32)))
	if A&-4294967296 == -523986010112 {
		goto a
	}
	r = base.I32_wrap_i64(A)
	if r == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if C == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(r)+4))
	D = C << 2
	t = D - 4
	E = 12
	if t&E != E {
		goto e
	}
	I = s
f:
	if uint32(t) < 12 {
		goto a
	}
	d = I
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 8413418
	X = *(*int32)(unsafe.Add(b, uint32(l0)))
	Y = *(*int32)(unsafe.Add(b, uint32(X)+12))
	m.StepsLeft = a - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, j)
	b = m.M
	a = m.StepsLeft
	aa = *(*int32)(unsafe.Add(b, uint32(l0)))
	ab = *(*int32)(unsafe.Add(b, uint32(aa)+12))
	m.StepsLeft = a - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+4, j)
	b = m.M
	a = m.StepsLeft
	ad = *(*int32)(unsafe.Add(b, uint32(l0)))
	ae = *(*int32)(unsafe.Add(b, uint32(ad)+12))
	m.StepsLeft = a - 1
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+8, j)
	b = m.M
	a = m.StepsLeft
	ag = *(*int32)(unsafe.Add(b, uint32(l0)))
	ah = *(*int32)(unsafe.Add(b, uint32(ag)+12))
	m.StepsLeft = a - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+12, j)
	b = m.M
	a = m.StepsLeft
	J = d + 16
	if J != s+D {
		d = J
		goto g
	}
a:
	B = *(*int64)(unsafe.Add(b, uint32(l1+24)))
	if B&-4294967296 == -523986010112 {
		goto b
	}
	v = base.I32_wrap_i64(B)
	if v == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(v)+16))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(v)+8)))
	if c != 0 {
		goto h
	}
	k = 0
i:
	w = c + k<<2
	l = w + k<<5
	if c == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1 < uint32(ak) {
		h = w
		n = c
		goto c
	}
	f = c + 4
	g = k<<2 + c + 32
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l) <= uint32(g) {
		h = g
		n = f
		goto c
	}
	al = *(*int32)(unsafe.Add(b, uint32(f)))
	if uint32(al) < 2 {
		f = f + 4
		g = g + 32
		goto k
	}
	h = g
	n = f
c:
	if h == l {
		goto b
	}
	o = h
	K = n
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = *(*int32)(unsafe.Add(b, uint32(o)+16))
	if L == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(o)+12))
	N = L << 2
	y = N - 4
	O = 12
	if y&O != O {
		goto m
	}
	S = x
n:
	if uint32(y) < 12 {
		goto d
	}
	e = S
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 8413418
	ap = *(*int32)(unsafe.Add(b, uint32(l0)))
	aq = *(*int32)(unsafe.Add(b, uint32(ap)+12))
	m.StepsLeft = a - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, p)
	b = m.M
	a = m.StepsLeft
	as = *(*int32)(unsafe.Add(b, uint32(l0)))
	at = *(*int32)(unsafe.Add(b, uint32(as)+12))
	m.StepsLeft = a - 1
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, l0, e+4, p)
	b = m.M
	a = m.StepsLeft
	av = *(*int32)(unsafe.Add(b, uint32(l0)))
	aw = *(*int32)(unsafe.Add(b, uint32(av)+12))
	m.StepsLeft = a - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, l0, e+8, p)
	b = m.M
	a = m.StepsLeft
	ay = *(*int32)(unsafe.Add(b, uint32(l0)))
	az = *(*int32)(unsafe.Add(b, uint32(ay)+12))
	m.StepsLeft = a - 1
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, l0, e+12, p)
	b = m.M
	a = m.StepsLeft
	T = e + 16
	if T != x+N {
		e = T
		goto o
	}
d:
	i = o + 32
	q = K + 4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l) <= uint32(i) {
		goto q
	}
	aB = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(aB) < 2 {
		i = i + 32
		q = q + 4
		goto p
	}
q:
	if i != l {
		o = i
		K = q
		goto l
	}
b:
	m.StepsLeft = a
	return
e:
	u = s
	F = 0 - (int32(uint32(t)>>2)+1)&3
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)))
	V = *(*int32)(unsafe.Add(b, uint32(U)+12))
	m.StepsLeft = a - 1
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, l0, u, 8413418)
	b = m.M
	a = m.StepsLeft
	G = u + 4
	H = F + 1
	if H != 0 {
		u = G
		F = H
		goto r
	}
	I = G
	goto f
h:
	k = int32(1) << (uint(32-aj) % 32)
	goto i
j:
	h = w
	n = 0
	goto c
m:
	z = x
	P = 0 - (int32(uint32(y)>>2)+1)&3
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = *(*int32)(unsafe.Add(b, uint32(l0)))
	an = *(*int32)(unsafe.Add(b, uint32(am)+12))
	m.StepsLeft = a - 1
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, l0, z, 8413418)
	b = m.M
	a = m.StepsLeft
	Q = z + 4
	R = P + 1
	if R != 0 {
		z = Q
		P = R
		goto s
	}
	S = Q
	goto n
}
func Fn1508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, h, U, V, W, t, X, Y, Z, k, aa, ab, ac, ad, ae int32
	var o, u, af, ag, ah, ai, aj, f, v, ak, w, al, am, an, ao, ap int32
	var aq, d, q, ar, x, as, y, z, at, au, A, B, av, aw, i, e int32
	var C, ax, ay, az, D, E, aA, aB, aC, aD, g, F, aE, aF, G, H int32
	var I, J, K, L, N, aG, O, aH, aI, P, Q, R, p, r, aJ, aK int32
	var aL int32
	var l, aM, j, aN int64
	var n, S, s float64
	_, _, _ = Y, ab, aJ
	T = m.G0
	c = T - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	if h != 0 {
		goto h
	}
i:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l&-4294967296 != -498216206336 {
		j = l
		goto e
	}
	o = base.I32_wrap_i64(l)
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == 25361976 {
		goto j
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if ah&48 != 0 {
		j = l
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj != 25437567 {
		j = l
		goto e
	}
	f = o
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ak&48 != 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if al != 25437567 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+672))
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if an == ap {
		goto n
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aq != 0 {
		i = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d == 0 {
		i = d
		goto b
	}
	q = d & -1048576
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if ar != 0 {
		i = d
		goto b
	}
	x = q - -64
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(d)>>6)&16380-256)))))
	y = int32(uint32(d) >> 3)
	if int32(uint32(as)>>(uint(y)%32))&1 != 0 {
		i = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+32))
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+8))))
	if at != 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if au == 1 {
		i = d
		goto b
	}
	A = 1
	B = y&131071 + A
	av = 0
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(B)>>3)&32764-256)))))
	if int32(uint32(aw)>>(uint(B)%32))&A == av {
		i = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
b:
	e = i
c:
	if e != 0 {
		goto p
	}
q:
	if e == 0 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == 25361976 {
		F = e
		goto f
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j = aM
e:
	D = 0
	if 18446743528248705024 <= uint64(j) {
		goto s
	}
	E = D
t:
	switch E {
	case 0, 2:
		g = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
h:
	U = 8506970
	V = 8494337
	W = c + 16
	t = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(X) <= uint32(t) {
		goto C
	}
D:
	Y = 4
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+4))))
	k = Z + t*40
	aa = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(U))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+4)), uint32(V))
	ab = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+8)), uint32(W))
	ac = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+32)), uint32(ac))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+24)), uint32(aa))
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	ae = ad + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+8)), uint32(ae))
	goto i
C:
	m.StepsLeft = b - 1
	Fn5250(m, h)
	a = m.M
	b = m.StepsLeft
	goto D
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r != 0 {
		goto E
	}
F:
	m.G0 = c + 32
	m.StepsLeft = b
	return p
f:
	n = *(*float64)(unsafe.Add(a, uint32(F+16)))
	if base.F64_ne(n, n) != 0 {
		goto G
	}
	G = 0
	if l1 != 0 {
		goto H
	}
	H = 8637704
I:
	if uint32(l1) <= 1 {
		goto J
	}
	I = l2 + 24
K:
	m.StepsLeft = b - 1
	J = Fn7456(m, l0, H, I, 0)
	a = m.M
	b = m.StepsLeft
	K = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	if J != 0 {
		goto L
	}
	P = L
	Q = G
	R = K
M:
	*(*int32)(unsafe.Add(a, uint32(R))) = P
	p = Q
	goto d
j:
	F = o
	goto f
l:
	e = f
	goto c
m:
	e = f
	goto c
n:
	e = f
	goto c
o:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	e = d
	goto c
p:
	if e != f {
		f = e
		goto k
	}
	goto q
r:
	C = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, C, 1)
	a = m.M
	b = m.StepsLeft
	p = C
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8494337
	*(*int32)(unsafe.Add(a, uint32(c))) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 2)
	a = m.M
	b = m.StepsLeft
	p = D
	goto d
w:
	g = 8477382
	goto a
x:
	g = 8534366
	goto a
y:
	aA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	g = aD
	goto a
z:
	g = 8411591
	goto a
B:
	g = 8479425
	goto a
A:
	g = 8493787
	goto a
u:
	g = 8480040
	goto a
v:
	g = 8529440
	goto a
s:
	E = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto t
G:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[23])))
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(aF)+892)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aN | -489626271744
	p = 1
	goto d
H:
	H = l2 + 16
	goto I
J:
	I = 8637704
	goto K
L:
	m.StepsLeft = b - 1
	N = Fn7460(m, l0, c+28, 0)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto N
	}
	O = G
O:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	P = aH
	Q = O
	R = aI
	goto M
N:
	if base.F64_le(base.F64_abs(n), float64(8.64e+15)) == 0 {
		s = math.Float64frombits(uint64(0xffffffffffffffff))
		goto g
	}
	S = float64(0)
	if base.F64_eq(n, S) != 0 {
		s = S
		goto g
	}
	s = base.F64_add(base.F64_trunc(n), float64(0))
g:
	m.StepsLeft = b - 1
	aG = Fn7461(m, l0, N, s, l2)
	a = m.M
	b = m.StepsLeft
	O = aG
	goto O
E:
	aJ = 8
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	aL = aK - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+8)), uint32(aL))
	goto F
}
func Fn1709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ax, b, ay, j, J, o, az, aA, aB, aC, aD, aE, aF, aG, K, L int32
	var N, aH, O, aI, aJ, aK, P, aL, aM, Q, f, R, p, e, aN, aO int32
	var k, S, aP, aQ, T, U, aR, v, V, q, W, w, x, X, Y, Z int32
	var aa, aS, ab, ac, ad, ae, y, z, A, af, aT, ag, ah, ai, B, aU int32
	var g, aj, aV, aW, aX, aY, C, D, aZ, a0, ak, a1, al, a2, a3, am int32
	var a4, d, l, an, ao, a5, r, E, ap, F, a6, i, G, aq, ar, a7 int32
	var H, a8, as, a9, I, ba, at, au, bb, n, bc, bd, av, be, bf, bg int32
	var bh, aw, bi, bj, h, bk, bl int32
	var bm, bn, bo, s, t, u int64
	_ = a3
	ax = m.G0
	b = ax - 48
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	J = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o&7 != 4 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o&-8)+4))
	if aD != 9 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[23])))
	aG = *(*int32)(unsafe.Add(a, uint32(j+40)))
	if aG != 0 {
		goto k
	}
	K = 1180
l:
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(aF+K))))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+25)) = L
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+24)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(l4)+4)) = 0
	aH = 85
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = L
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = bm | -489626271744
	h = N
a:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	m.G0 = b + 48
	m.StepsLeft = c
	return h
d:
	aw = 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	if bi == 0 {
		h = aw
		goto a
	}
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+24)) = uint8(bj)
	h = aw
	goto a
e:
	R = 32
	p = *(*int32)(unsafe.Add(a, uint32(Q+R)))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(e)
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+32)))
	if aN == e {
		g = e
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aO == 0 {
		g = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(p)+16))
	S = f & 7
	if S != 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	T = 192
	if aQ&T == T {
		goto n
	}
	U = 20
o:
	aR = *(*int32)(unsafe.Add(a, uint32(f+U)))
	v = aR
f:
	V = v * -1640531527
	if uint32(V) <= 1 {
		goto p
	}
	q = V & -2
q:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	w = int32(uint32(q) >> (uint(W) % 32))
	x = *(*int32)(unsafe.Add(a, uint32(k+w<<2)))
	if x == 0 {
		g = e
		goto b
	}
	X = 32 - W
	if k != 0 {
		goto r
	}
	Y = 0
s:
	Z = k + Y<<2
	if q == x&-2 {
		goto t
	}
u:
	ab = -1
	ac = int32(int64(ab<<(uint(X)%32)) ^ int64(ab))
	ad = ac & (w + 1)
	ae = *(*int32)(unsafe.Add(a, uint32(k+ad<<2)))
	if ae == 0 {
		g = e
		goto b
	}
	y = 2
	z = ae
	A = ad
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if q == z&-2 {
		goto w
	}
x:
	ag = (y + A) & ac
	ah = *(*int32)(unsafe.Add(a, uint32(k+ag<<2)))
	if ah != 0 {
		y = y + 1
		z = ah
		A = ag
		goto v
	}
	g = e
b:
	if g == 0 {
		goto y
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if aX != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
A:
	O = 16
	bn = *(*int64)(unsafe.Add(a, uint32(j+O)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(bn)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	m.StepsLeft = c - 1
	aI = Fn6979(m, l1, b+O)
	a = m.M
	c = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	P = 0
	if aI == P {
		h = P
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Q = aM
	f = aL
	goto e
j:
	az = *(*int32)(unsafe.Add(a, uint32(j+40)))
	if az == 0 {
		Q = j
		f = o
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[23])))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+1772))
	if o != aC {
		goto A
	}
	goto d
k:
	K = 1184
	goto l
m:
	if S != 4 {
		v = f * -1640531527
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f^4)+8))
	v = aP
	goto f
n:
	U = 28
	goto o
p:
	q = -2
	goto q
r:
	Y = int32(1) << (uint(X) % 32)
	goto s
g:
	if uint32(ai) < 2 {
		g = e
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b+R))) = aU
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(B)+8)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = bo | 4294967296
	g = 1
	goto b
t:
	aa = Z + w*12
	aS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aS == f {
		ai = x
		B = aa
		goto g
	}
	goto u
w:
	af = Z + A*12
	aT = *(*int32)(unsafe.Add(a, uint32(af)))
	if aT == f {
		ai = z
		B = af
		goto g
	}
	goto x
y:
	aj = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	if aV == 0 {
		h = aj
		goto a
	}
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+24)) = uint8(aW)
	h = aj
	goto a
B:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = int32(uint32(aY) >> 8)
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ak = int32(uint32(a0)>>6) & 31
	if uint32(C) < uint32(ak) {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	al = a1 + (C-ak)<<3
D:
	s = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	t = s & -4294967296
	a3 = base.B2i32(t == -506806140928)
	if t == -506806140928 {
		goto E
	}
	am = 0
F:
	if am != 0 {
		goto B
	}
	if t == -506806140928 {
		goto G
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+25)) = av
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+24)) = uint8(be)
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(l4)+4)) = 0
	bf = 125
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = av
h:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	h = base.B2i32(t != -506806140928)
	goto a
C:
	al = D + C<<3 + 16
	goto D
E:
	am = base.I32_wrap_i64(s)
	goto F
G:
	a4 = m.G0
	d = a4 - 32
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	an = l & 7
	if an == 0 {
		goto H
	}
	ao = 1
	if l&ao != 0 {
		u = base.I64_extend_i32_u(int32(uint32(l)>>(uint(ao)%32))) | -541165879296
		goto c
	}
	if an != 4 {
		u = -523986010112
		goto c
	}
	u = base.I64_extend_i32_u(l&-8) | -485331304448
c:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d))) = l1 + 52
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a5
	m.StepsLeft = c - 1
	r = Fn6046(m, l1, d+8)
	a = m.M
	c = m.StepsLeft
	E = 0
	if r == E {
		n = E
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if ap&16 == 0 {
		goto I
	}
	i = r
	G = ap
J:
	aq = i + 8
	ar = G & 64
	if G&1024 != 0 {
		goto K
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ar != 0 {
		goto L
	}
	I = a9
M:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	ba = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = I + ba<<1
	at = d + 28
	m.StepsLeft = c - 1
	Fn6418(m, at, l1, d+20)
	a = m.M
	c = m.StepsLeft
	au = at
N:
	bb = *(*int32)(unsafe.Add(a, uint32(au)))
	n = bb
i:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	m.G0 = d + 32
	if n == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	m.StepsLeft = c - 1
	Fn11038(m, l1, 100, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, n)
	a = m.M
	c = m.StepsLeft
	goto h
H:
	u = base.I64_extend_i32_u(l) | -489626271744
	goto c
I:
	m.StepsLeft = c - 1
	F = Fn5955(m, r, l1)
	a = m.M
	c = m.StepsLeft
	if F == 0 {
		n = E
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	i = F
	G = a6
	goto J
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ar != 0 {
		goto O
	}
	H = a7
P:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H + a8
	as = d + 28
	m.StepsLeft = c - 1
	Fn6424(m, as, l1, d+20)
	a = m.M
	c = m.StepsLeft
	au = as
	goto N
O:
	H = aq
	goto P
L:
	I = aq
	goto M
}
func Fn1778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var by, g, z, Y, bz, Z, bA, aa, bB, bC, ab, ac, A, b, ad, c int32
	var ae, af, ag, bD, bE, bF, ah, B, bG, bH, bI, ai, bJ, bK, C, bL int32
	var aj, ak, al, am, bM, bN, D, bO, an, ao, ap, aq, bP, bQ, E, bR int32
	var ar, as, at, F, bS, au, av, aw, ax, bT, bU, u, bV, ay, az, aA int32
	var bW, aB, aC, aD, aE, bX, bY, G, bZ, aF, aG, aH, v, b0, aI, aJ int32
	var aK, b1, aL, aM, aN, aO, b2, b3, o, b4, aP, aQ, aR, b5, aS, aT int32
	var aU, b6, aV, aW, aX, aY, b7, b8, h, aZ, j, a0, H, e, p, b9 int32
	var I, a1, ca, a2, a3, cb, J, cc, q, a4, K, a5, a6, cd, ce, a7 int32
	var cf, cg, ch, ci, k, cj, L, a8, a9, ck, ba, cl, N, bb, bc, cm int32
	var cn, bd, be, co, w, O, bf, cp, P, cq, l, f, r, cr, Q, bg int32
	var cs, bh, bi, ct, R, cu, s, bj, S, bk, bl, cv, cw, bm, cx, cy int32
	var cz, cA, n, cB, T, bn, bo, cC, bp, cD, U, bq, br, cE, cF, bs int32
	var bt, cG, x, V, bu, cH, W, cI, i, bv, bw, y, bx, cJ, X, t int32
	var cK float64
	var cL, cM, cN, cO int64
	by = m.G0
	g = by - 32
	m.G0 = g
	if 256 <= uint32(l1) {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[26])))
	ab = *(*int32)(unsafe.Add(a, uint32(bC+l1<<2)+uint32(_consts[27])))
	if ab != 0 {
		t = ab
		goto b
	}
	ac = g + 24
n:
	A = ac
	b = g
	ad = 0
	c = l1
o:
	ae = A - b
	if ae <= 9 {
		goto p
	}
q:
	if uint32(c) <= 999999 {
		goto r
	}
	if uint32(c) <= 99999999 {
		goto s
	}
	G = base.I32_div_u_s(c, int32(100000000))
	if uint32(c) <= 999999999 {
		goto t
	}
	o = 1
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(G<<(uint(o)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(b4)
	aP = c - G*100000000
	aQ = 1000000
	aR = base.I32_div_u_s(aP, aQ)
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<(uint(o)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(b5)
	aS = aP - aR*aQ
	aT = 10000
	aU = base.I32_div_u_s(aS, aT)
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<(uint(o)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(b6)
	aV = aS - aU*aT
	aW = 65535
	aX = 100
	aY = base.I32_div_u_s(aV&aW, aX)
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<(uint(o)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(b7)
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32((aV-aY*aX)&aW<<(uint(o)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(b8)
	h = b + 10
a:
	aZ = h
u:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1312)))
	H = aZ - g
	if uint32(H) <= 8 {
		goto v
	}
	if uint32(l2) < uint32(a0) {
		goto w
	}
	m.StepsLeft = d - 1
	cI = Fn3396(m, l0, 43)
	a = m.M
	d = m.StepsLeft
	i = cI
g:
	if i != 0 {
		goto x
	}
	t = 0
b:
	m.G0 = g + 32
	m.StepsLeft = d
	return t
m:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Y = *(*int32)(unsafe.Add(a, uint32(z)+892))
	if Y == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(z)+888))
	if bz != 10 {
		goto i
	}
	cK = *(*float64)(unsafe.Add(a, uint32(z)+880))
	if base.F64_eq(cK, base.F64_convert_i32_s(l1)) != 0 {
		t = Y
		goto b
	}
i:
	Z = g + 24
	if 0 <= l1 {
		ac = Z
		goto n
	}
	bA = 45
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bA)
	aa = 1
	A = Z
	b = g | aa
	ad = aa
	c = 0 - l1
	goto o
p:
	af = 1
	ag = int32(uint32((32-base.I32_clz(c|af))*1233) >> 12)
	bD = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[24])))
	if ae < ag-base.B2i32(uint32(c) < uint32(bD))+af {
		aZ = A
		goto u
	}
	goto q
r:
	if uint32(c) <= 9999 {
		goto y
	}
	C = base.I32_div_u_s(c, int32(10000))
	if uint32(c) <= 99999 {
		goto z
	}
	D = 1
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(D)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bO)
	an = c - C*10000
	ao = 65535
	ap = 100
	aq = base.I32_div_u_s(an&ao, ap)
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<(uint(D)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bP)
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32((an-aq*ap)&ao<<(uint(D)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bQ)
	h = b + 6
	goto a
y:
	if uint32(c) <= 99 {
		goto A
	}
	ah = c & 65535
	B = base.I32_div_u_s(ah, int32(100))
	if uint32(c) <= 999 {
		goto B
	}
	ai = 1
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(ai)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bJ)
	bK = int32(*(*uint16)(unsafe.Add(a, uint32((c-B*100)&65535<<(uint(ai)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bK)
	h = b + 4
	goto a
A:
	if !(uint32(c) <= 9) {
		bF = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[25]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bF)
		h = b + 2
		goto a
	}
	bE = c | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bE)
	h = b + 1
	goto a
B:
	bG = B | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bG)
	bH = base.I32_rem_u_s(ah, int32(100))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bH<<1)+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bI)
	h = b + 3
	goto a
z:
	bL = C | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bL)
	aj = base.I32_rem_u_s(c, int32(10000))
	ak = 100
	al = base.I32_div_u_s(aj, ak)
	am = 1
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(al<<(uint(am)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bM)
	bN = int32(*(*uint16)(unsafe.Add(a, uint32((aj-al*ak)&65535<<(uint(am)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bN)
	h = b + 5
	goto a
s:
	E = base.I32_div_u_s(c, int32(1000000))
	if !(uint32(c) <= 9999999) {
		u = 1
		bV = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(u)%32))+uint32(_consts[25]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bV)
		ay = c - E*1000000
		az = 10000
		aA = base.I32_div_u_s(ay, az)
		bW = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<(uint(u)%32))+uint32(_consts[25]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bW)
		aB = ay - aA*az
		aC = 65535
		aD = 100
		aE = base.I32_div_u_s(aB&aC, aD)
		bX = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<(uint(u)%32))+uint32(_consts[25]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bX)
		bY = int32(*(*uint16)(unsafe.Add(a, uint32((aB-aE*aD)&aC<<(uint(u)%32))+uint32(_consts[25]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bY)
		h = b + 8
		goto a
	}
	bR = E + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bR)
	ar = base.I32_rem_u_s(c, int32(1000000))
	as = 10000
	at = base.I32_div_u_s(ar, as)
	F = 1
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(at<<(uint(F)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bS)
	au = ar - at*as
	av = 65535
	aw = 100
	ax = base.I32_div_u_s(au&av, aw)
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<(uint(F)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bT)
	bU = int32(*(*uint16)(unsafe.Add(a, uint32((au-ax*aw)&av<<(uint(F)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(bU)
	h = b + 7
	goto a
t:
	bZ = G | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bZ)
	aF = base.I32_rem_u_s(c, int32(100000000))
	aG = 1000000
	aH = base.I32_div_u_s(aF, aG)
	v = 1
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<(uint(v)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(b0)
	aI = aF - aH*aG
	aJ = 10000
	aK = base.I32_div_u_s(aI, aJ)
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<(uint(v)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(b1)
	aL = aI - aK*aJ
	aM = 65535
	aN = 100
	aO = base.I32_div_u_s(aL&aM, aN)
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<(uint(v)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(b2)
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32((aL-aO*aN)&aM<<(uint(v)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(b3)
	h = b + 9
	goto a
j:
	if ad|base.B2i32(65535 < uint32(l1)) == 0 {
		goto C
	}
D:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(X)+892)) = y
	*(*float64)(unsafe.Add(a, uint32(X)+880)) = base.F64_convert_i32_s(l1)
	*(*int32)(unsafe.Add(a, uint32(X)+888)) = 10
	t = y
	goto b
x:
	bw = 1232
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(bw))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H
	cM = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cO
	y = i
	bx = bw
	goto j
E:
	bv = 1104
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(bv))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = H
	cL = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cL
	y = l
	bx = bv
	goto j
v:
	if uint32(l2) < uint32(a0) {
		goto F
	}
	m.StepsLeft = d - 1
	cq = Fn3396(m, l0, 44)
	a = m.M
	d = m.StepsLeft
	l = cq
h:
	if l != 0 {
		goto E
	}
	t = 0
	goto b
F:
	e = j + 1448
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	a1 = I + 24
	if uint32(a1) <= uint32(b9) {
		goto G
	}
	J = 2
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = d - 1
	a4 = Fn3680(m, q)
	a = m.M
	d = m.StepsLeft
	if a4 == 99 {
		goto H
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if cf != 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = d - 1
	Fn3483(m, cg+832, a4)
	a = m.M
	d = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, _consts[28]))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(cc+ch))))
	if ci != 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	a8 = L + 8
	a9 = L + 24
	if uint32(a9) <= uint32(cj) {
		goto I
	}
	m.StepsLeft = d - 1
	cl = Fn3680(m, k)
	a = m.M
	d = m.StepsLeft
	if cl != 99 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	bb = N + 8
	bc = N + 24
	cm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(cm) < uint32(bc) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	*(*int32)(unsafe.Add(a, uint32(N))) = J | e
	cn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bd = cn + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bd
	if bd != 200 {
		w = bb
		goto d
	}
	be = bb
J:
	O = k
	bf = be
K:
	cp = *(*int32)(unsafe.Add(a, uint32(O)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(O)+156)) = e
	P = bf
k:
	l = P
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	*(*int32)(unsafe.Add(a, uint32(I))) = e | 2
	ca = *(*int32)(unsafe.Add(a, uint32(j)+1464))
	a2 = ca + 1
	*(*int32)(unsafe.Add(a, uint32(j)+1464)) = a2
	a3 = I + 8
	if a2 != 200 {
		l = a3
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+1456)) = cb
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = e
	l = a3
	goto h
d:
	P = w
	goto k
H:
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	a5 = K + 8
	a6 = K + 24
	cd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(cd) < uint32(a6) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	*(*int32)(unsafe.Add(a, uint32(K))) = J | e
	ce = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a7 = ce + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a7
	if a7 != 200 {
		w = a5
		goto d
	}
	O = q
	bf = a5
	goto K
L:
	P = 0
	goto k
c:
	m.StepsLeft = d - 1
	co = Fn3396(m, l0, 44)
	a = m.M
	d = m.StepsLeft
	w = co
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	*(*int32)(unsafe.Add(a, uint32(L))) = J | e
	ck = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ba = ck + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ba
	if ba == 200 {
		be = a8
		goto J
	}
	w = a8
	goto d
w:
	f = j + 1448
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	bg = Q + 40
	if uint32(bg) <= uint32(cr) {
		goto M
	}
	R = 2
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = d - 1
	bj = Fn3680(m, s)
	a = m.M
	d = m.StepsLeft
	if bj == 99 {
		goto N
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if cx != 0 {
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = d - 1
	Fn3483(m, cy+832, bj)
	a = m.M
	d = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, _consts[28]))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cu+cz))))
	if cA != 1 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	bn = T + 8
	bo = T + 40
	if uint32(bo) <= uint32(cB) {
		goto O
	}
	m.StepsLeft = d - 1
	cD = Fn3680(m, n)
	a = m.M
	d = m.StepsLeft
	if cD != 99 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	bq = U + 8
	br = U + 40
	cE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(cE) < uint32(br) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	*(*int32)(unsafe.Add(a, uint32(U))) = R | f
	cF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bs = cF + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bs
	if bs != 200 {
		x = bq
		goto f
	}
	bt = bq
P:
	V = n
	bu = bt
Q:
	cH = *(*int32)(unsafe.Add(a, uint32(V)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(V)+156)) = f
	W = bu
l:
	i = W
	goto g
M:
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	*(*int32)(unsafe.Add(a, uint32(Q))) = f | 2
	cs = *(*int32)(unsafe.Add(a, uint32(j)+1464))
	bh = cs + 1
	*(*int32)(unsafe.Add(a, uint32(j)+1464)) = bh
	bi = Q + 8
	if bh != 200 {
		i = bi
		goto g
	}
	ct = *(*int32)(unsafe.Add(a, uint32(r)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+1456)) = ct
	*(*int32)(unsafe.Add(a, uint32(r)+156)) = f
	i = bi
	goto g
f:
	W = x
	goto l
N:
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	bk = S + 8
	bl = S + 40
	cv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(cv) < uint32(bl) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	*(*int32)(unsafe.Add(a, uint32(S))) = R | f
	cw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bm = cw + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bm
	if bm != 200 {
		x = bk
		goto f
	}
	V = s
	bu = bk
	goto Q
R:
	W = 0
	goto l
e:
	m.StepsLeft = d - 1
	cG = Fn3396(m, l0, 43)
	a = m.M
	d = m.StepsLeft
	x = cG
	goto f
O:
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	*(*int32)(unsafe.Add(a, uint32(T))) = R | f
	cC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bp = cC + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bp
	if bp == 200 {
		bt = bn
		goto P
	}
	x = bn
	goto f
C:
	cJ = l1<<16 | bx | 2048
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(cJ))
	goto D
}
func Fn1797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	a := m.M
	var L, N, O, P, bd, be, bf, Q, t, bg, bh, bi, R, bj, bk, u int32
	var bl, S, T, U, V, bm, bn, v, bo, W, X, Y, Z, bp, bq, w int32
	var br, aa, ab, ac, x, bs, ad, ae, af, ag, bt, bu, g, bv, ah, ai int32
	var aj, bw, ak, al, am, an, bx, by, y, bz, ao, ap, aq, h, bA, ar int32
	var as, at, bB, au, av, aw, ax, bC, bD, d, bE, ay, az, aA, bF, aB int32
	var aC, aD, bG, aE, aF, aG, aH, bH, bI, c, aI, aJ, aK, z, aL, i int32
	var aM, A, bJ, aN, aO, aP, B, j, k, bK, aQ, aR, aS, C, aT, l int32
	var D, bL, aU, aV, aW, E, n, aX, bM, aY, aZ, a0, F, a1, o, G int32
	var bN, a2, a3, a4, H, p, a5, bO, a6, a7, q, a8, e, f, a9, ba int32
	var I, r, bb, J, s, bc, bP, K int32
	L = base.I32_rotl(l4-2, int32(31))
	if L != 4 {
		goto e
	}
	N = l2 - l1
	if N <= 9 {
		goto f
	}
g:
	if uint32(l3) <= 999999 {
		goto h
	}
	if uint32(l3) <= 99999999 {
		goto i
	}
	y = base.I32_div_u_s(l3, int32(100000000))
	if uint32(l3) <= 999999999 {
		goto j
	}
	d = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(y<<(uint(d)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(bE)
	ay = l3 - y*100000000
	az = 1000000
	aA = base.I32_div_u_s(ay, az)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<(uint(d)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(bF)
	aB = ay - aA*az
	aC = 10000
	aD = base.I32_div_u_s(aB, aC)
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<(uint(d)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(bG)
	aE = aB - aD*aC
	aF = 65535
	aG = 100
	aH = base.I32_div_u_s(aE&aF, aG)
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<(uint(d)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+6)) = uint16(bH)
	bI = int32(*(*uint16)(unsafe.Add(a, uint32((aE-aH*aG)&aF<<(uint(d)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+8)) = uint16(bI)
	c = l1 + 10
a:
	aI = c
	aJ = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	m.StepsLeft = b
	return
l:
	if uint32(l3) < uint32(l4) {
		I = 1
		goto c
	}
	q = l4 * l4
	a8 = q * q
	e = l3
	f = 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(q) {
		goto n
	}
	if uint32(e) < uint32(q*l4) {
		goto o
	}
	if uint32(e) < uint32(a8) {
		I = f
		goto c
	}
	a9 = f + 4
	ba = base.I32_div_u_s(e, a8)
	if uint32(l4) <= uint32(ba) {
		e = ba
		f = a9
		goto m
	}
	I = a9 - 3
c:
	r = I
d:
	if l2-l1 < r {
		goto p
	}
	bb = l1 + r
	J = bb - 1
	s = l3
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = base.I32_div_u_s(s, l4)
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(s-bc*l4)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bP)
	if uint32(l4) <= uint32(s) {
		J = J - 1
		s = bc
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bb
	m.StepsLeft = b
	return
r:
	a0 = int32(uint32(35-base.I32_clz(l3|1)) >> 2)
	if l2-l1 < a0 {
		goto s
	}
	F = a0 + l1
	if uint32(l3) < 257 {
		goto t
	}
	a1 = F
	o = l3
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = a1 - 2
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1&510)+uint32(_consts[30]))))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(bN)
	a2 = int32(uint32(o) >> 8)
	if 65791 < uint32(o) {
		a1 = G
		o = a2
		goto u
	}
	a3 = G
	a4 = a2
v:
	H = a3 - 1
	p = a4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = 15
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(p&a5)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bO)
	if uint32(a5) < uint32(p) {
		H = H - 1
		p = int32(uint32(p) >> 4)
		goto w
	}
	a6 = F
	a7 = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a7
	K = a6
	goto b
y:
	aS = base.I32_div_u_s(34-base.I32_clz(l3|1), int32(3))
	if l2-l1 < aS {
		goto z
	}
	C = aS + l1
	if uint32(l3) < 65 {
		goto A
	}
	aT = C
	l = l3
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = aT - 2
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1&126)+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(bL)
	aU = int32(uint32(l) >> 6)
	if 4159 < uint32(l) {
		aT = D
		l = aU
		goto B
	}
	aV = D
	aW = aU
C:
	E = aV - 1
	n = aW
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 7
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(n&aX)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bM)
	if uint32(aX) < uint32(n) {
		E = E - 1
		n = int32(uint32(n) >> 3)
		goto D
	}
	aY = C
	aZ = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ
	K = aY
	goto b
F:
	aK = 32 - base.I32_clz(l3|1)
	if l2-l1 < aK {
		goto G
	}
	z = aK + l1
	if uint32(l3) < 17 {
		goto H
	}
	aL = z
	i = l3
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 4
	A = aL - aM
	bJ = *(*int32)(unsafe.Add(a, uint32(i<<2&60)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ
	aN = int32(uint32(i) >> (uint(aM) % 32))
	if 271 < uint32(i) {
		aL = A
		i = aN
		goto I
	}
	aO = A
	aP = aN
J:
	B = aO - 1
	j = aP
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(j&k)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bK)
	if uint32(k) < uint32(j) {
		B = B - k
		j = int32(uint32(j) >> (uint(k) % 32))
		goto K
	}
	aQ = z
	aR = 0
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aR
	K = aQ
	goto b
e:
	switch L {
	case 0:
		goto F
	default:
		goto l
	case 3:
		goto y
	case 7:
		goto r
	}
f:
	O = 1
	P = int32(uint32((32-base.I32_clz(l3|O))*1233) >> 12)
	bd = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[24])))
	if N < P-base.B2i32(uint32(l3) < uint32(bd))+O {
		aI = l2
		aJ = 61
		goto k
	}
	goto g
h:
	if uint32(l3) <= 9999 {
		goto M
	}
	u = base.I32_div_u_s(l3, int32(10000))
	if uint32(l3) <= 99999 {
		goto N
	}
	v = 1
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(u<<(uint(v)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(bo)
	W = l3 - u*10000
	X = 65535
	Y = 100
	Z = base.I32_div_u_s(W&X, Y)
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<(uint(v)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(bp)
	bq = int32(*(*uint16)(unsafe.Add(a, uint32((W-Z*Y)&X<<(uint(v)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(bq)
	c = l1 + 6
	goto a
M:
	if uint32(l3) <= 99 {
		goto O
	}
	Q = l3 & 65535
	t = base.I32_div_u_s(Q, int32(100))
	if uint32(l3) <= 999 {
		goto P
	}
	R = 1
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(t<<(uint(R)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(bj)
	bk = int32(*(*uint16)(unsafe.Add(a, uint32((l3-t*100)&65535<<(uint(R)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(bk)
	c = l1 + 4
	goto a
O:
	if !(uint32(l3) <= 9) {
		bf = int32(*(*uint16)(unsafe.Add(a, uint32(l3<<1)+uint32(_consts[25]))))
		*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(bf)
		c = l1 + 2
		goto a
	}
	be = l3 | 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(be)
	c = l1 + 1
	goto a
P:
	bg = t | 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bg)
	bh = base.I32_rem_u_s(Q, int32(100))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(bi)
	c = l1 + 3
	goto a
N:
	bl = u | 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bl)
	S = base.I32_rem_u_s(l3, int32(10000))
	T = 100
	U = base.I32_div_u_s(S, T)
	V = 1
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(U<<(uint(V)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(bm)
	bn = int32(*(*uint16)(unsafe.Add(a, uint32((S-U*T)&65535<<(uint(V)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+3)) = uint16(bn)
	c = l1 + 5
	goto a
i:
	w = base.I32_div_u_s(l3, int32(1000000))
	if !(uint32(l3) <= 9999999) {
		g = 1
		bv = int32(*(*uint16)(unsafe.Add(a, uint32(w<<(uint(g)%32))+uint32(_consts[25]))))
		*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(bv)
		ah = l3 - w*1000000
		ai = 10000
		aj = base.I32_div_u_s(ah, ai)
		bw = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<(uint(g)%32))+uint32(_consts[25]))))
		*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(bw)
		ak = ah - aj*ai
		al = 65535
		am = 100
		an = base.I32_div_u_s(ak&al, am)
		bx = int32(*(*uint16)(unsafe.Add(a, uint32(an<<(uint(g)%32))+uint32(_consts[25]))))
		*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(bx)
		by = int32(*(*uint16)(unsafe.Add(a, uint32((ak-an*am)&al<<(uint(g)%32))+uint32(_consts[25]))))
		*(*uint16)(unsafe.Add(a, uint32(l1)+6)) = uint16(by)
		c = l1 + 8
		goto a
	}
	br = w + 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(br)
	aa = base.I32_rem_u_s(l3, int32(1000000))
	ab = 10000
	ac = base.I32_div_u_s(aa, ab)
	x = 1
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<(uint(x)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(bs)
	ad = aa - ac*ab
	ae = 65535
	af = 100
	ag = base.I32_div_u_s(ad&ae, af)
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<(uint(x)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+3)) = uint16(bt)
	bu = int32(*(*uint16)(unsafe.Add(a, uint32((ad-ag*af)&ae<<(uint(x)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+5)) = uint16(bu)
	c = l1 + 7
	goto a
j:
	bz = y | 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bz)
	ao = base.I32_rem_u_s(l3, int32(100000000))
	ap = 1000000
	aq = base.I32_div_u_s(ao, ap)
	h = 1
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<(uint(h)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(bA)
	ar = ao - aq*ap
	as = 10000
	at = base.I32_div_u_s(ar, as)
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(at<<(uint(h)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+3)) = uint16(bB)
	au = ar - at*as
	av = 65535
	aw = 100
	ax = base.I32_div_u_s(au&av, aw)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<(uint(h)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+5)) = uint16(bC)
	bD = int32(*(*uint16)(unsafe.Add(a, uint32((au-ax*aw)&av<<(uint(h)%32))+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+7)) = uint16(bD)
	c = l1 + 9
	goto a
G:
	aQ = l2
	aR = 61
	goto L
H:
	aO = z
	aP = l3
	goto J
z:
	aY = l2
	aZ = 61
	goto E
A:
	aV = C
	aW = l3
	goto C
s:
	a6 = l2
	a7 = 61
	goto x
t:
	a3 = F
	a4 = l3
	goto v
n:
	r = f - 2
	goto d
o:
	r = f - 1
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 61
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	m.StepsLeft = b
	return
}
func Fn1962(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, i, c, bu, ax, ay, B, az, aA, S, aB, aC, aD, aE, bv, p int32
	var aF, bw, bx, aG, by, bz, T, aH, aI, U, bA, bB, bC, C, bD, bE int32
	var bF, aJ, V, bG, aK, bH, bI, bJ, D, q, r, aL, s, E, bK, W int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, d, aM, j, aN, bV, bW int32
	var aO, X, Y, Z, aP, bX, bY, bZ, b0, b1, F, t, aQ, u, G, b2 int32
	var aa, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, e, aR, k, aS, cd int32
	var ce, aT, ab, ac, ad, aU, cf, cg, ch, ci, cj, H, ck, I, cl, aV int32
	var cm, v, ae, aW, w, J, cn, af, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, f, aX, l, aY, cy, cz, aZ, ag, ah, ai, a0, cA, cB, cC int32
	var cD, cE, K, x, a1, y, L, cF, aj, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, g, a2, n, a3, cQ, cR, a4, ak, al, am, a5, cS, cT int32
	var cU, cV, cW, N, z, a6, A, O, cX, an, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, h, a7, o, a8, c8, c9, a9, ao, ap, aq, ba, da int32
	var db, dc, dd, de, df, bb, dg, dh, di, dj, bc, bd, be int32
	var bf, bg, bh, ar, bi, as, bj, bk, bl, dk, bm, dl, dm, bn, bo, P int64
	var bp, bq, Q, br, at, bs, au, dn, bt, av int64
	var aw float64
	_ = bA
	R = 0
	i = m.G0
	c = i + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = R
	bu = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bu)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	ax = i + -16
	m.StepsLeft = b - 1
	ay = Fn6851(m, l0, 25377640, 8637760, ax)
	a = m.M
	b = m.StepsLeft
	B = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = i + -40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = az
	if ay != 0 {
		goto u
	}
	bc = az
	bd = R
	be = B
v:
	*(*int32)(unsafe.Add(a, uint32(be))) = bc
	m.G0 = c - -64
	m.StepsLeft = b
	return bd
w:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8617304
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aA
	aB = i + -52
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(S)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aC == S {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + -28
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aB
	aD = aC + 664
	aE = i + -20
	bv = m.G0
	p = bv - 16
	m.G0 = p
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aF != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8617304
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if C != 0 {
		goto A
	}
B:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if uint32(aJ) < 2 {
		goto k
	}
	if aJ != 2 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if V == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aK = 1
	bH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(V)+4)), base.Ui32(aK)))
	if bH != aK {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bG)+112))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+348))
	m.StepsLeft = b - 1
	m.T0[bJ].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
k:
	if C != 0 {
		goto C
	}
	bb = R
D:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	di = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bc = di
	bd = bb
	be = dj
	goto v
y:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+72)))
	if bw != 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 1 < bx {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if aG == 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(aG+56)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if bz != 0 {
		goto E
	}
l:
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	C = 1
r:
	m.G0 = p + 16
	goto z
E:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = T
	if T != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	aI = Fn5648(m, aD, l0, aE, ax, 8637760)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if U == 0 {
		C = aI
		goto r
	}
	bA = 8
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	bC = bB - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(U)+8)), uint32(bC))
	C = aI
	goto r
F:
	aH = 0
	m.StepsLeft = b - 1
	Fn1154(m, T, 8485822, aH, p+12, 13, aH)
	a = m.M
	b = m.StepsLeft
	goto G
A:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bD
	goto B
C:
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	if bf == 0 {
		goto H
	}
	bg = bf | -498216206336
I:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bg
	q = 0
	r = i + -16
	aL = D + 16
	bh = *(*int64)(unsafe.Add(a, uint32(aL)))
	if uint64(bh) < 18446743571198377984 {
		goto f
	}
	s = base.I32_wrap_i64(bh)
	E = s & -1048576
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if bK != 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+32))
	bL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)+8))))
	if bL == 0 {
		goto f
	}
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(bM)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto f
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if bN == 1 {
		goto J
	}
K:
	bS = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, bS, s, bU)
	a = m.M
	b = m.StepsLeft
f:
	ar = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = ar
	if uint64(ar) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ar)&-1048576)))
	if d == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if aM != D {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(q) < uint32(j) {
		goto L
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+196))
	aO = bW + j
	if uint32(aO) < uint32(q) {
		goto m
	}
	X = 1
	Y = aO
M:
	if uint32(q) < uint32(j) {
		goto N
	}
	Z = j
O:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = Z
	if uint32(X) < uint32(Y) {
		goto P
	}
	aP = X
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aP - Z
R:
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = -532575944704
	t = 1
	aQ = F + 24
	bi = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if uint64(bi) < 18446743571198377984 {
		goto g
	}
	u = base.I32_wrap_i64(bi)
	G = u & -1048576
	b2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if b2 != 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(G)+32))
	b3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)+8))))
	if b3 == 0 {
		goto g
	}
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(u)>>6)&16380-192)))))
	if int32(uint32(b4)>>(uint(int32(uint32(u)>>3))%32))&1 != 0 {
		goto g
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if b5 == 1 {
		goto S
	}
T:
	ca = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, ca, u, cc)
	a = m.M
	b = m.StepsLeft
g:
	as = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = as
	if uint64(as) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(as)&-1048576)))
	if e == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aR != F {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(t) < uint32(k) {
		goto U
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aT = ce + k
	if uint32(aT) < uint32(t) {
		goto n
	}
	ab = 2
	ac = aT
V:
	if uint32(t) < uint32(k) {
		goto W
	}
	ad = k
X:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = ad
	if uint32(ab) < uint32(ac) {
		goto Y
	}
	aU = ab
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = aU - ad
aa:
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ck = m.G0
	I = ck - 16
	m.G0 = I
	cl = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	aV = Fn918(m, cl, 1, I+8)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	bj = *(*int64)(unsafe.Add(a, uint32(I)+8))
	bk = 1000000000
	bl = base.I64_div_u_s(bj, bk)
	*(*int64)(unsafe.Add(a, uint32(r))) = bl
	dk = bj - bl*bk
	*(*uint32)(unsafe.Add(a, uint32(r)+8)) = uint32(dk)
ac:
	m.G0 = I + 16
	bm = 9223372036854775807
	dl = int64(*(*int32)(unsafe.Add(a, uint32(c)+56)))
	dm = *(*int64)(unsafe.Add(a, uint32(c)+48))
	bn = dl + dm*1000000000
	bo = *(*int64)(unsafe.Add(a, _consts[37]))
	P = bn - bo
	if uint64(bm) <= uint64(P) {
		goto ad
	}
	bp = P
ae:
	if 0 < P {
		goto af
	}
	bq = P
ag:
	if uint64(bo) < uint64(bn) {
		goto ah
	}
	Q = bq
ai:
	if Q == 9223372036854775807 {
		aw = math.Float64frombits(uint64(0x7ff0000000000000))
		goto s
	}
	if Q == int64(-9223372036854775807-1) {
		aw = math.Float64frombits(uint64(0xfff0000000000000))
		goto s
	}
	aw = base.F64_mul(base.F64_div(base.F64_convert_i64_s(Q), float64(1e+09)), float64(1000))
s:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aw
	v = 2
	ae = i + -16
	aW = H + 32
	br = *(*int64)(unsafe.Add(a, uint32(aW)))
	if uint64(br) < 18446743571198377984 {
		goto h
	}
	w = base.I32_wrap_i64(br)
	J = w & -1048576
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	if cn != 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(J)+32))
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)+8))))
	if co == 0 {
		goto h
	}
	cp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(cp)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	if cq == 1 {
		goto aj
	}
ak:
	cv = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, cv, w, cx)
	a = m.M
	b = m.StepsLeft
h:
	at = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(aW))) = at
	if uint64(at) < 18446743571198377984 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(at)&-1048576)))
	if f == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if aX != H {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(v) < uint32(l) {
		goto al
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aZ = cz + l
	if uint32(aZ) < uint32(v) {
		goto o
	}
	ag = 3
	ah = aZ
am:
	if uint32(v) < uint32(l) {
		goto an
	}
	ai = l
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = ai
	if uint32(ag) < uint32(ah) {
		goto ap
	}
	a0 = ag
aq:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = a0 - ai
ar:
	K = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = -541165879296
	x = 3
	a1 = K + 40
	bs = *(*int64)(unsafe.Add(a, uint32(a1)))
	if uint64(bs) < 18446743571198377984 {
		goto i
	}
	y = base.I32_wrap_i64(bs)
	L = y & -1048576
	cF = *(*int32)(unsafe.Add(a, uint32(L)))
	if cF != 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(L)+32))
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)+8))))
	if cG == 0 {
		goto i
	}
	cH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(cH)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto i
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	if cI == 1 {
		goto as
	}
at:
	cN = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, cN, y, cP)
	a = m.M
	b = m.StepsLeft
i:
	au = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = au
	if uint64(au) < 18446743571198377984 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(au)&-1048576)))
	if g == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if a2 != K {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(x) < uint32(n) {
		goto au
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)+196))
	a4 = cR + n
	if uint32(a4) < uint32(x) {
		goto p
	}
	ak = 4
	al = a4
av:
	if uint32(x) < uint32(n) {
		goto aw
	}
	am = n
ax:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = am
	if uint32(ak) < uint32(al) {
		goto ay
	}
	a5 = ak
az:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = a5 - am
aA:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dn | -498216206336
	z = 3
	a6 = N + 40
	bt = *(*int64)(unsafe.Add(a, uint32(a6)))
	if uint64(bt) < 18446743571198377984 {
		goto j
	}
	A = base.I32_wrap_i64(bt)
	O = A & -1048576
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	if cX != 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(O)+32))
	cY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)+8))))
	if cY == 0 {
		goto j
	}
	cZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O+int32(uint32(A)>>6)&16380-192)))))
	if int32(uint32(cZ)>>(uint(int32(uint32(A)>>3))%32))&1 != 0 {
		goto j
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if c0 == 1 {
		goto aB
	}
aC:
	c5 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, c5, A, c7)
	a = m.M
	b = m.StepsLeft
j:
	av = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(a6))) = av
	if uint64(av) < 18446743571198377984 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(av)&-1048576)))
	if h == 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if a7 != N {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(z) < uint32(o) {
		goto aD
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	a9 = c9 + o
	if uint32(a9) < uint32(z) {
		goto q
	}
	ao = 4
	ap = a9
aE:
	if uint32(z) < uint32(o) {
		goto aF
	}
	aq = o
aG:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = aq
	if uint32(ao) < uint32(ap) {
		goto aH
	}
	ba = ao
aI:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = ba - aq
aJ:
	df = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bb = df
	goto D
H:
	bg = -532575944704
	goto I
J:
	bO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+68))
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+172)))
	if bP != bR {
		goto f
	}
	goto K
aK:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto R
m:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bX != 1 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(D&-1048576)))
	if bY != 0 {
		goto a
	}
	if aM != 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = D
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(b0) < uint32(b1) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto a
L:
	aN = 1
	if uint32(aN) < uint32(j) {
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+196))
	X = aN
	Y = bV + j
	goto M
N:
	Z = q
	goto O
P:
	aP = Y
	goto Q
aL:
	m.StepsLeft = b - 1
	bZ = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		goto aK
	}
	goto aM
S:
	b6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+68))
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+172)))
	if b7 != b9 {
		goto g
	}
	goto T
aN:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto aa
n:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if cf != 1 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(F&-1048576)))
	if cg != 0 {
		goto b
	}
	if aR != 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = F
	ci = *(*int32)(unsafe.Add(a, uint32(e)+172))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(ci) < uint32(cj) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto b
U:
	aS = 2
	if uint32(aS) < uint32(k) {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ab = aS
	ac = cd + k
	goto V
W:
	ad = t
	goto X
Y:
	aU = ac
	goto Z
aO:
	m.StepsLeft = b - 1
	ch = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		goto aN
	}
	goto aP
ab:
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(cm+40))) = aV
	goto ac
ad:
	bp = bm
	goto ae
af:
	bq = int64(-9223372036854775807 - 1)
	goto ag
ah:
	Q = bp
	goto ai
aj:
	cr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+68))
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct+172)))
	if cs != cu {
		goto h
	}
	goto ak
aQ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto ar
o:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if cA != 1 {
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(H&-1048576)))
	if cB != 0 {
		goto c
	}
	if aX != 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = H
	cD = *(*int32)(unsafe.Add(a, uint32(f)+172))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(cD) < uint32(cE) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto c
al:
	aY = 3
	if uint32(aY) < uint32(l) {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ag = aY
	ah = cy + l
	goto am
an:
	ai = v
	goto ao
ap:
	a0 = ah
	goto aq
aR:
	m.StepsLeft = b - 1
	cC = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if cC == 0 {
		goto aQ
	}
	goto aS
as:
	cJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+68))
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL+172)))
	if cK != cM {
		goto i
	}
	goto at
aT:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto aA
p:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if cS != 1 {
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(K&-1048576)))
	if cT != 0 {
		goto d
	}
	if a2 != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = K
	cV = *(*int32)(unsafe.Add(a, uint32(g)+172))
	cW = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(cV) < uint32(cW) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto d
au:
	a3 = 4
	if uint32(a3) < uint32(n) {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+196))
	ak = a3
	al = cQ + n
	goto av
aw:
	am = x
	goto ax
ay:
	a5 = al
	goto az
aU:
	m.StepsLeft = b - 1
	cU = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if cU == 0 {
		goto aT
	}
	goto aV
aB:
	c1 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+68))
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+172)))
	if c2 != c4 {
		goto j
	}
	goto aC
aW:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto aJ
q:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if da != 1 {
		goto e
	}
	db = *(*int32)(unsafe.Add(a, uint32(N&-1048576)))
	if db != 0 {
		goto e
	}
	if a7 != 0 {
		goto aX
	}
t:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = N
	dd = *(*int32)(unsafe.Add(a, uint32(h)+172))
	de = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(dd) < uint32(de) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto e
aD:
	a8 = 4
	if uint32(a8) < uint32(o) {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	ao = a8
	ap = c8 + o
	goto aE
aF:
	aq = z
	goto aG
aH:
	ba = ap
	goto aI
aX:
	m.StepsLeft = b - 1
	dc = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if dc == 0 {
		goto aW
	}
	goto t
	goto t
}
func Fn1976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, b, j, U, q, V, W, X, Y, Z, g, r, aa, s, ab, ac int32
	var ad, ae, af, ag, e, l, ah, t, ai, u, v, aj, ak, w, x, al int32
	var am, i, h, an, ao, ap, aq, n, y, ar, z, A, as, at, au, av int32
	var B, C, D, aw, ax, ay, E, F, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, o, aK, aL, aM, aN, aO, aP, aQ, aR, aS, G, p, aT int32
	var aU, c, H, aV, aW, I, J, aX, aY, aZ, a0, a1, K, L, N, a2 int32
	var k, a3, O, P, a4, a5, Q int32
	var R, a6, a7, S, a8, T int64
	f = m.G0
	b = f + -64
	m.G0 = b
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	if R&-4294967296 == -498216206336 {
		goto g
	}
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f + -60
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 25380696
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	p = f + -52
	m.StepsLeft = d - 1
	aT = Fn1967(m, l0, l1, p, 1)
	a = m.M
	d = m.StepsLeft
	if aT != 0 {
		goto i
	}
	P = G
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	Q = P
k:
	m.G0 = b - -64
	m.StepsLeft = d
	return Q
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0 + 12
	j = base.I32_wrap_i64(R)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + -24
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W != 25380976 {
		goto l
	}
	n = j
m:
	y = f + -16
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	z = f + -40
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
	A = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[23])))
	au = *(*int32)(unsafe.Add(a, uint32(at)+236))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(n) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f + -12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	B = f + -4
	C = f + -56
	D = f + -32
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	E = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if E != 0 {
		goto n
	}
o:
	m.StepsLeft = d - 1
	az = Fn6978(m, l0, y, C, B, D)
	a = m.M
	d = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if az != 0 {
		goto e
	}
	o = 0
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	Q = o
	goto k
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	goto h
l:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if X&48 != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if Z != 25437567 {
		goto b
	}
	g = j
p:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aa&48 != 0 {
		goto q
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ab != 25437567 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+672))
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ad == af {
		goto s
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ag != 0 {
		i = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if e == 0 {
		i = e
		goto a
	}
	l = e & -1048576
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if ah != 0 {
		i = e
		goto a
	}
	t = l - -64
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(e)>>6)&16380-256)))))
	u = int32(uint32(e) >> 3)
	if int32(uint32(ai)>>(uint(u)%32))&1 != 0 {
		i = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if aj != 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ak == 1 {
		i = e
		goto a
	}
	w = 1
	x = u&131071 + w
	al = 0
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(x)>>3)&32764-256)))))
	if int32(uint32(am)>>(uint(x)%32))&w == al {
		i = e
		goto a
	}
	m.StepsLeft = d - 1
	Fn3593(m, e)
	a = m.M
	d = m.StepsLeft
	i = e
a:
	h = i
c:
	if h != 0 {
		goto u
	}
v:
	if h == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap != 25380976 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	n = aq
	goto m
q:
	h = g
	goto c
r:
	h = g
	goto c
s:
	h = g
	goto c
t:
	m.StepsLeft = d - 1
	Fn3537(m, e)
	a = m.M
	d = m.StepsLeft
	h = e
	goto c
u:
	if g != h {
		g = h
		goto p
	}
	goto v
w:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	goto b
e:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	if a6 != a7|-498216206336 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	o = aJ
	goto f
x:
	m.StepsLeft = d - 1
	aE = m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, y, C, B, D)
	a = m.M
	d = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if aE != 0 {
		goto e
	}
	o = 0
	goto f
n:
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if F != 0 {
		goto x
	}
	goto o
i:
	aU = m.G0
	c = aU - 80
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(f+-48)))
	if H != 0 {
		goto y
	}
	K = 1
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if L == 0 {
		k = K
		goto d
	}
	N = L + 16
	T = *(*int64)(unsafe.Add(a, uint32(N)))
	if T&25 != 8 {
		k = K
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(N))) = T&4294967278 | -541165879280
	m.StepsLeft = d - 1
	a2 = Fn1951(m, l0, p, l2)
	a = m.M
	d = m.StepsLeft
	k = a2
d:
	m.G0 = c + 80
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k != 0 {
		goto z
	}
	O = 0
A:
	P = O
	goto j
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 52
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aV
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(H) | -498216206336
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 44
	S = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0 + 56
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aW
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = a8
	J = c + 16
	m.StepsLeft = d - 1
	aX = Fn5157(m, l0, J, 8637704, c+24, J, I)
	a = m.M
	d = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	k = aX
	goto d
z:
	O = a3
	goto A
}
func Fn2028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, F, b, i, G, n, o, H, p, I, J, q, K, L, r, s int32
	var t, N, O, P, Q, R, u, h, v, S, T, U, V, W, X, w int32
	var Y, Z, aa, x, ab, ac, ad, ae, af, y, ag, ah, ai, aj, ak, al int32
	var z, am, an, d, A, ao, j, g, ap, B, aq, ar, as, at, au, av int32
	var k, aw, ax, ay, C, az, aA, aB, aC, aD, aE, aF, D, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, E, aP, l, f, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ int64
	_, _ = W, ak
	e = 0
	F = m.G0
	b = F - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	i = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = b + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	o = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	H = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	I = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	J = *(*int32)(unsafe.Add(a, uint32(I)+1872))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	q = b + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	K = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	L = *(*int32)(unsafe.Add(a, uint32(K)+1864))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	r = b + 56
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	s = b + 28
	t = b + 40
	m.StepsLeft = c - 1
	N = Fn6978(m, l0, l2, b - -64, s, t)
	a = m.M
	c = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if N == e {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = r | 4
	aX = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	R = 119
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358768
	u = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	h = b + 16
	v = b + 52
	m.StepsLeft = c - 1
	S = Fn7000(m, l0, l2, h, b+72, v)
	a = m.M
	c = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if S == 0 {
		f = e
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if V != 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	w = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[23])))
	Y = *(*int32)(unsafe.Add(a, uint32(w)+1860))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(w)+1868))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = b + 56
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY | -498216206336
	m.StepsLeft = c - 1
	ab = Fn6978(m, l0, l2, b - -64, s, t)
	a = m.M
	c = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ab == 0 {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = x | 4
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	af = 119
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	y = b + 52
	m.StepsLeft = c - 1
	ag = Fn7000(m, l0, l2, h, b+72, y)
	a = m.M
	c = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ag == 0 {
		f = e
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj != 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	z = al + 72
	am = 25380144
	an = m.G0
	d = an - 48
	m.G0 = d
	A = 1
	ao = *(*int32)(unsafe.Add(a, _consts[38]))
	if ao == 0 {
		l = A
		goto b
	}
	j = d + 44
	g = am
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ap
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = B
	m.StepsLeft = c - 1
	aq = Fn1091(m, l0, d+12, j)
	a = m.M
	c = m.StepsLeft
	if aq != 0 {
		goto j
	}
k:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
l:
	l = 0
b:
	m.G0 = d + 48
	f = l
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	m.G0 = b + 96
	m.StepsLeft = c
	return f
g:
	m.StepsLeft = c - 1
	W = Fn1070(m, v, l0, l2, h)
	a = m.M
	c = m.StepsLeft
	f = e
	goto a
h:
	m.StepsLeft = c - 1
	ak = Fn1070(m, y, l0, l2, h)
	a = m.M
	c = m.StepsLeft
	f = e
	goto a
m:
	l = A
	goto b
c:
	E = g + 20
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if aP != 0 {
		g = E
		goto i
	}
	goto m
n:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aI
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(D) | -498216206336
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(g+14))))
	m.StepsLeft = c - 1
	aK = Fn6838(m, l0, z, j, d+24, aJ&64511)
	a = m.M
	c = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	if aK != 0 {
		goto c
	}
	goto l
j:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au+4)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+45)))
	if ax == 0 {
		goto o
	}
d:
	if av&-33554432 != -1610612736 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[23])))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+184))
	if k != aD {
		goto e
	}
f:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	goto c
e:
	m.StepsLeft = c - 1
	D = Fn1092(m, l0, g, j)
	a = m.M
	c = m.StepsLeft
	if D != 0 {
		goto n
	}
	goto k
o:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	C = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[23])))
	az = *(*int32)(unsafe.Add(a, uint32(C)+1832))
	if k == az {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(C)+1900))
	if k == aA {
		goto f
	}
	goto d
	goto d
}
func Fn2106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ap, b, D, aq, ar, r, s, E, as, i, F, at, au, av, aw, ax int32
	var ay, e, t, az, G, aA, H, u, aB, aC, I, J, aD, aE, K, aF int32
	var L, N, aG, aH, O, aI, k, aJ, aK, aL, aM, P, aN, Q, aO, R int32
	var l, aP, aQ, S, T, aR, aS, aT, U, aU, aV, aW, aX, aY, aZ, v int32
	var V, W, X, f, Y, a0, h, p, a1, a2, a3, a4, a5, g, a6, a7 int32
	var Z, w, n, o, q, a8, x, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, d, aa, j, ab, bj, bk, ac, y, z, A, ad, bl, bm, bn, bo int32
	var bp, bq, br, bs, ae, af, ag, bt, bu, B int32
	var ah, ai, aj, ak, al, am, an, bv, ao, C int64
	ap = m.G0
	b = ap - 80
	m.G0 = b
	D = 1
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+16))))
	if ar&D != 0 {
		B = D
		goto f
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if as&48 != 0 {
		k = s
		goto d
	}
	i = s
	F = E
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if au != 25437567 {
		k = i
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+672))
	ax = *(*int32)(unsafe.Add(a, uint32(F)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if aw == ay {
		k = i
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if e == 0 {
		goto a
	}
	t = e & -1048576
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if az != 0 {
		goto a
	}
	G = t - -64
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(e)>>6)&16380-256)))))
	H = int32(uint32(e) >> 3)
	if int32(uint32(aA)>>(uint(H)%32))&1 != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+32))
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if aB != 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aF == 1 {
		goto a
	}
	L = 1
	N = H&131071 + L
	aG = 0
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(N)>>3)&32764-256)))))
	if int32(uint32(aH)>>(uint(N)%32))&L == aG {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
a:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if aI&48 == 0 {
		i = e
		F = O
		goto k
	}
	k = e
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+4)))
	if aK&48 != 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aL != 25436536 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 123, 0, 1)
	a = m.M
	c = m.StepsLeft
	B = r
f:
	m.G0 = b + 80
	m.StepsLeft = c
	return B
g:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 4
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(b))) = 25380696
	P = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	aO = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(aO)
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ah
	m.StepsLeft = c - 1
	R = Fn6851(m, l0, 25377664, 8637760, b+60)
	a = m.M
	c = m.StepsLeft
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP
	if R == Q {
		g = r
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 25376204
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	S = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	T = b + 72
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	m.StepsLeft = c - 1
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32, int32) int32)(m, S, l0, T, b+76)
	a = m.M
	c = m.StepsLeft
	if aT == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U != 0 {
		goto m
	}
	v = 0
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if v != 0 {
		goto o
	}
	ai = -532575944704
p:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+76)))
	if aj == 0 {
		goto q
	}
	ak = aj | -498216206336
r:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Y = 25355312
	a0 = m.G0
	h = a0 - 16
	m.G0 = h
	if X != 0 {
		goto s
	}
	al = -532575944704
t:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = al
	p = h + 8
	m.StepsLeft = c - 1
	Fn1206(m, f, 0, p)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -541165879296
	m.StepsLeft = c - 1
	Fn1206(m, f, 9, p)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1206(m, f, 5, Y)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1206(m, f, 6, Y)
	a = m.M
	c = m.StepsLeft
	if W != 0 {
		goto u
	}
	am = -532575944704
v:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = am
	m.StepsLeft = c - 1
	Fn1206(m, f, 7, p)
	a = m.M
	c = m.StepsLeft
	if V != 0 {
		goto w
	}
	an = -532575944704
x:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = an
	m.StepsLeft = c - 1
	Fn1206(m, f, 8, p)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1206(m, f, 1, b+48)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1206(m, f, 2, b+40)
	a = m.M
	c = m.StepsLeft
	m.G0 = h + 16
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g = a3
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	if g == 0 {
		goto y
	}
	w = g + 88
	bv = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv&4294967263 | -541165879264
	n = 9
	ao = *(*int64)(unsafe.Add(a, uint32(w)))
	if uint64(ao) < 18446743571198377984 {
		goto c
	}
	o = base.I32_wrap_i64(ao)
	q = o & -1048576
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a8 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(q)+32))
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+8))))
	if a9 == 0 {
		goto c
	}
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(ba)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if bb == 1 {
		goto z
	}
A:
	bg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh<<2)+uint32(_consts[11])))
	m.StepsLeft = c - 1
	Fn3508(m, bg, o, bi)
	a = m.M
	c = m.StepsLeft
c:
	C = *(*int64)(unsafe.Add(a, uint32(b+24)))
	*(*int64)(unsafe.Add(a, uint32(w))) = C
	if uint64(C) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(C)&-1048576)))
	if d == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if aa != g {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(n) < uint32(j) {
		goto B
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ac = bk + j
	if uint32(ac) < uint32(n) {
		goto e
	}
	y = 10
	z = ac
C:
	if uint32(n) < uint32(j) {
		goto D
	}
	A = j
E:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = A
	if uint32(y) < uint32(z) {
		goto F
	}
	ad = y
G:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ad - A
H:
	m.StepsLeft = c - 1
	bq = Fn2075(m, l0, l1, b+68)
	a = m.M
	c = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ae = br
	af = bs
	ag = bq
I:
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	bt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	B = ag
	goto f
l:
	aC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	I = 7
	J = e & I
	if J == I {
		goto J
	}
	K = J
K:
	m.StepsLeft = c - 1
	Fn3508(m, aC, e&-8, K)
	a = m.M
	c = m.StepsLeft
	goto a
J:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD<<2)+uint32(_consts[11])))
	K = aE
	goto K
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	g = r
	goto h
m:
	aU = *(*int32)(unsafe.Add(a, uint32(U+56)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.StepsLeft = c - 1
	aY = Fn6436(m, aX, l0, T)
	a = m.M
	c = m.StepsLeft
	if aY == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	v = aZ
	goto n
o:
	ai = base.I64_extend_i32_u(v) | -498216206336
	goto p
q:
	ak = -532575944704
	goto r
s:
	al = base.I64_extend_i32_u(X) | -498216206336
	goto t
u:
	am = base.I64_extend_i32_u(W) | -498216206336
	goto v
w:
	an = base.I64_extend_i32_u(V) | -498216206336
	goto x
y:
	ae = l
	af = Z
	ag = 0
	goto I
z:
	bc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+68))
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be+172)))
	if bd != bf {
		goto c
	}
	goto A
L:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto H
e:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bl != 1 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if bm != 0 {
		goto b
	}
	if aa != 0 {
		goto M
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = g
	bo = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bo) < uint32(bp) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto b
B:
	ab = 10
	if uint32(ab) < uint32(j) {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+196))
	y = ab
	z = bj + j
	goto C
D:
	A = n
	goto E
F:
	ad = z
	goto G
M:
	m.StepsLeft = c - 1
	bn = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if bn == 0 {
		goto L
	}
	goto j
	goto j
}
func Fn2160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, f, Y, Z, aa, E, ab, ac, ad, j, ae, af, ag, ah, ai int32
	var n, aj, ak, al, am, an, ao, F, k, v, ap, aq, w, ar, x, as int32
	var G, at, au, av, aw, ax, y, H, I, ay, az, aA, aB, aC, o, p int32
	var aD, g, aE, aF, q, l, aG, aH, z, aI, aJ, J, aK, K, r, A int32
	var aL, aM, L, aN, aO, aP, N, O, aQ, aR, d, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, P, a0, Q, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, e, s, R, bd, S, T, U, t, be, bf, B, bg, bh, bi int32
	var u, C, V, bj, bk, W, D, bl, h, i int64
	_, _, _ = ac, af, bg
	X = m.G0
	c = X - 48
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	if f != 0 {
		goto j
	}
k:
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = u & -4294967296
	if C != -498216206336 {
		goto l
	}
	n = base.I32_wrap_i64(u)
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al != 25380952 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[39])))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+32))
	F = ao | 4
	k = n
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ap&16 == 0 {
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if aq&8 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if x == 0 {
		y = w
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if as == 0 {
		y = w
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if G == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[23])))
	m.StepsLeft = b - 1
	av = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, au, F, k)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	y = ax
f:
	H = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if H != 0 {
		k = H
		goto m
	}
n:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[23])))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+1836))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	o = c + 24
	p = 0
	aD = m.G0
	g = aD - 16
	m.G0 = g
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(p)
	m.StepsLeft = b - 1
	aE = Fn6859(m, l0, n, aC, g+12, g)
	a = m.M
	b = m.StepsLeft
	if aE == p {
		r = p
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aF == 0 {
		goto o
	}
	V = *(*int64)(unsafe.Add(a, uint32(g)))
	q = base.I32_wrap_i64(V)
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch base.I32_wrap_i64(int64(uint64(V)>>32))&255 - 3 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	if q&24 != 0 {
		r = p
		goto d
	}
	z = int32(uint32(q) >> 8)
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	J = int32(uint32(aJ)>>6) & 31
	if uint32(z) < uint32(J) {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	K = aK + (z-J)<<3
s:
	bk = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bk
g:
	r = 1
d:
	m.G0 = g + 16
	if r == 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if W&-4294967296 != -498216206336 {
		goto a
	}
	A = base.I32_wrap_i64(W)
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	L = *(*int32)(unsafe.Add(a, uint32(aM)))
	if base.B2i32(L != 25515568)&base.B2i32(L != 25515592) != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if aN&96 != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A+24)))
	if aO != 1021 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n+16)))
	s = aP
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	R = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + R
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + R
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bd
	if s == 0 {
		goto t
	}
	if l1 != 0 {
		goto u
	}
	S = 8637704
v:
	T = 0
	m.StepsLeft = b - 1
	U = Fn2161(m, l0, c+32, S, T)
	a = m.M
	b = m.StepsLeft
	if U == T {
		t = 0
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(U) | -489626271744
	t = 1
e:
	be = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	B = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if B != 0 {
		goto w
	}
x:
	m.G0 = c + 48
	m.StepsLeft = b
	return t
j:
	Y = 8506935
	Z = 8505418
	aa = c + 40
	E = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(ab) <= uint32(E) {
		goto y
	}
z:
	ac = 4
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	j = ad + E*40
	ae = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(Y))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+4)), uint32(Z))
	af = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(aa))
	ag = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+32)), uint32(ag))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+24)), uint32(ae))
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	ai = ah + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(ai))
	goto k
y:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto z
a:
	aR = m.G0
	d = aR - 16
	m.G0 = d
	D = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	if D&-4294967296 == -498216206336 {
		goto A
	}
	h = D
B:
	i = h & -4294967296
	if i != -541165879296 {
		goto C
	}
	m.StepsLeft = b - 1
	aW = Fn1778(m, l0, base.I32_wrap_i64(h), 0)
	a = m.M
	b = m.StepsLeft
	e = aW
b:
	m.G0 = d + 16
	s = e
	goto h
D:
	if u&-17179869184 != -532575944704 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8505418
	*(*int32)(unsafe.Add(a, uint32(c))) = 8494651
	if C == -532575944704 {
		goto E
	}
	N = 8529440
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 1)
	a = m.M
	b = m.StepsLeft
	O = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + O
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + O
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aQ
	t = 0
	goto e
l:
	if C != -489626271744 {
		goto D
	}
	s = base.I32_wrap_i64(u)
	goto h
G:
	I = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(I)
	m.StepsLeft = b - 1
	ay = Fn6859(m, l0, k, F, c+44, c+24)
	a = m.M
	b = m.StepsLeft
	if ay == I {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if az != 0 {
		goto a
	}
	goto n
c:
	goto G
o:
	*(*int64)(unsafe.Add(a, uint32(o))) = -523986010112
	goto g
q:
	m.StepsLeft = b - 1
	aH = Fn6155(m, l, q, o)
	a = m.M
	b = m.StepsLeft
	r = aH
	goto d
p:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bj = *(*int64)(unsafe.Add(a, uint32(aG+q<<3)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bj
	goto g
r:
	K = l + z<<3 + 16
	goto s
E:
	N = 8480040
	goto F
H:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[23])))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+1300))
	e = bc
	goto b
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	e = 0
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aS
	m.StepsLeft = b - 1
	aT = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto I
	}
	bl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	h = bl
	goto B
J:
	if uint64(h) <= 18446743528248705023 {
		goto K
	}
	if i <= -493921239041 {
		goto L
	}
	if i != -493921239040 {
		goto M
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(h)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a1
	m.StepsLeft = b - 1
	a2 = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	e = a2
	goto b
C:
	if i != -489626271744 {
		goto J
	}
	e = base.I32_wrap_i64(h)
	goto b
K:
	m.StepsLeft = b - 1
	aX = Fn1790(m, l0, base.F64_reinterpret_i64(h), 10)
	a = m.M
	b = m.StepsLeft
	e = aX
	goto b
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[23])))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+2112))
	e = a7
	goto b
L:
	if i == -532575944704 {
		goto H
	}
	if i != -515396075520 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[23])))
	if base.I32_wrap_i64(h) != 0 {
		goto N
	}
	P = 544
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+P)))
	e = a0
	goto b
N:
	P = 1876
	goto O
M:
	if i != -485331304448 {
		goto i
	}
	Q = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, Q)
	a = m.M
	b = m.StepsLeft
	e = Q
	goto b
t:
	t = 0
	goto e
u:
	S = l2 + 16
	goto v
w:
	bg = 8
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+8))))
	bi = bh - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+8)), uint32(bi))
	goto x
}
func Fn2162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, f, Y, Z, aa, F, ab, ac, ad, j, ae, af, ag, ah, ai int32
	var n, aj, ak, al, am, an, ao, G, k, v, ap, aq, w, ar, x, as int32
	var H, at, au, av, aw, ax, y, I, J, ay, az, aA, aB, aC, o, p int32
	var aD, g, aE, aF, q, l, aG, aH, z, aI, aJ, K, aK, L, r, A int32
	var aL, aM, N, aN, aO, aP, O, P, aQ, aR, d, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, Q, a0, R, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, e, s, S, bd, B, T, U, t, be, bf, C, bg, bh, bi int32
	var u, D, V, bj, bk, W, E, bl, h, i int64
	_, _, _ = ac, af, bg
	X = m.G0
	c = X - 48
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	if f != 0 {
		goto j
	}
k:
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	D = u & -4294967296
	if D != -498216206336 {
		goto l
	}
	n = base.I32_wrap_i64(u)
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al != 25380952 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[39])))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+32))
	G = ao | 4
	k = n
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ap&16 == 0 {
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if aq&8 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if x == 0 {
		y = w
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if as == 0 {
		y = w
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if H == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[23])))
	m.StepsLeft = b - 1
	av = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, au, G, k)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	y = ax
f:
	I = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if I != 0 {
		k = I
		goto m
	}
n:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[23])))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+1836))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	o = c + 24
	p = 0
	aD = m.G0
	g = aD - 16
	m.G0 = g
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(p)
	m.StepsLeft = b - 1
	aE = Fn6859(m, l0, n, aC, g+12, g)
	a = m.M
	b = m.StepsLeft
	if aE == p {
		r = p
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aF == 0 {
		goto o
	}
	V = *(*int64)(unsafe.Add(a, uint32(g)))
	q = base.I32_wrap_i64(V)
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch base.I32_wrap_i64(int64(uint64(V)>>32))&255 - 3 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	if q&24 != 0 {
		r = p
		goto d
	}
	z = int32(uint32(q) >> 8)
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	K = int32(uint32(aJ)>>6) & 31
	if uint32(z) < uint32(K) {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	L = aK + (z-K)<<3
s:
	bk = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bk
g:
	r = 1
d:
	m.G0 = g + 16
	if r == 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if W&-4294967296 != -498216206336 {
		goto a
	}
	A = base.I32_wrap_i64(W)
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	N = *(*int32)(unsafe.Add(a, uint32(aM)))
	if base.B2i32(N != 25515568)&base.B2i32(N != 25515592) != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if aN&96 != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A+24)))
	if aO != 1021 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n+16)))
	s = aP
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	S = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + S
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + S
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bd
	B = 0
	if s == B {
		t = B
		goto e
	}
	if l1 != 0 {
		goto t
	}
	T = 8637704
u:
	m.StepsLeft = b - 1
	U = Fn2161(m, l0, c+32, T, 1)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		t = B
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(U) | -489626271744
	t = 1
e:
	be = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	C = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if C != 0 {
		goto v
	}
w:
	m.G0 = c + 48
	m.StepsLeft = b
	return t
j:
	Y = 8506935
	Z = 8505510
	aa = c + 40
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(ab) <= uint32(F) {
		goto x
	}
y:
	ac = 4
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	j = ad + F*40
	ae = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(Y))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+4)), uint32(Z))
	af = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(aa))
	ag = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+32)), uint32(ag))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+24)), uint32(ae))
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	ai = ah + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(ai))
	goto k
x:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto y
a:
	aR = m.G0
	d = aR - 16
	m.G0 = d
	E = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	if E&-4294967296 == -498216206336 {
		goto z
	}
	h = E
A:
	i = h & -4294967296
	if i != -541165879296 {
		goto B
	}
	m.StepsLeft = b - 1
	aW = Fn1778(m, l0, base.I32_wrap_i64(h), 0)
	a = m.M
	b = m.StepsLeft
	e = aW
b:
	m.G0 = d + 16
	s = e
	goto h
C:
	if u&-17179869184 != -532575944704 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8505510
	*(*int32)(unsafe.Add(a, uint32(c))) = 8494651
	if D == -532575944704 {
		goto D
	}
	O = 8529440
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 1)
	a = m.M
	b = m.StepsLeft
	P = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + P
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + P
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aQ
	t = 0
	goto e
l:
	if D != -489626271744 {
		goto C
	}
	s = base.I32_wrap_i64(u)
	goto h
F:
	J = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(J)
	m.StepsLeft = b - 1
	ay = Fn6859(m, l0, k, G, c+44, c+24)
	a = m.M
	b = m.StepsLeft
	if ay == J {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if az != 0 {
		goto a
	}
	goto n
c:
	goto F
o:
	*(*int64)(unsafe.Add(a, uint32(o))) = -523986010112
	goto g
q:
	m.StepsLeft = b - 1
	aH = Fn6155(m, l, q, o)
	a = m.M
	b = m.StepsLeft
	r = aH
	goto d
p:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bj = *(*int64)(unsafe.Add(a, uint32(aG+q<<3)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bj
	goto g
r:
	L = l + z<<3 + 16
	goto s
D:
	O = 8480040
	goto E
G:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[23])))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+1300))
	e = bc
	goto b
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	e = 0
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aS
	m.StepsLeft = b - 1
	aT = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto H
	}
	bl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	h = bl
	goto A
I:
	if uint64(h) <= 18446743528248705023 {
		goto J
	}
	if i <= -493921239041 {
		goto K
	}
	if i != -493921239040 {
		goto L
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(h)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a1
	m.StepsLeft = b - 1
	a2 = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	e = a2
	goto b
B:
	if i != -489626271744 {
		goto I
	}
	e = base.I32_wrap_i64(h)
	goto b
J:
	m.StepsLeft = b - 1
	aX = Fn1790(m, l0, base.F64_reinterpret_i64(h), 10)
	a = m.M
	b = m.StepsLeft
	e = aX
	goto b
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[23])))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+2112))
	e = a7
	goto b
K:
	if i == -532575944704 {
		goto G
	}
	if i != -515396075520 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[23])))
	if base.I32_wrap_i64(h) != 0 {
		goto M
	}
	Q = 544
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+Q)))
	e = a0
	goto b
M:
	Q = 1876
	goto N
L:
	if i != -485331304448 {
		goto i
	}
	R = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, R)
	a = m.M
	b = m.StepsLeft
	e = R
	goto b
t:
	T = l2 + 16
	goto u
v:
	bg = 8
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	bi = bh - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C)+8)), uint32(bi))
	goto w
}
func Fn2460(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, i, z, A, S, T, j, U, V, W, X, k, Y, Z int32
	var e, aa, ab, B, C, l, ac, ad, D, ae, E, n, F, af, ag, o int32
	var G, p, ah, ai, aj, q, ak, al, f, am, an, H, ao, c, r, ap int32
	var aq, I, ar, J, s, K, as, at, t, L, au, N, av, O, u, P int32
	var v, aw, ax, ay, w, az, aA, g, aB, aC, Q, aD, d, R, h int32
	x = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = b & 3
	switch y - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		h = x
		goto c
	default:
	}
	A = b & -4
	S = *(*int32)(unsafe.Add(a, uint32(A)+8))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+40)))
	if T&4 == 0 {
		goto k
	}
	L = A
l:
	au = *(*int32)(unsafe.Add(a, uint32(L)+8))
	d = au
b:
	R = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if R&32768 != 0 {
		h = 1
		goto c
	}
	h = int32(uint32(R&16384) >> 14)
c:
	return h
d:
	u = *(*int32)(unsafe.Add(a, uint32(O)+60))
	P = u & 3
	if 2 <= uint32(P) {
		goto m
	}
	w = u & -4
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	if az&1 != 0 {
		goto n
	}
	g = w
o:
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if aB&1 != 0 {
		goto p
	}
	Q = g
q:
	aD = *(*int32)(unsafe.Add(a, uint32(Q+32)))
	d = aD
	goto b
e:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
g:
	av = *(*int32)(unsafe.Add(a, uint32(N)+24))
	d = av
	goto b
a:
	r = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if r == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	I = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(ar) <= uint32(I) {
		goto e
	}
	J = r + 8
	if J != 0 {
		goto r
	}
	s = 4
s:
	if s != 0 {
		goto t
	}
	K = 4
u:
	as = *(*int32)(unsafe.Add(a, uint32(I<<2+K)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as&-8)+4)))
	if at != 14 {
		h = x
		goto c
	}
	t = b & -4
	switch y {
	case 0:
		L = t
		goto l
	case 1:
		O = t
		goto d
	default:
		N = t
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(i)+60))
	G = o & 3
	if 2 <= uint32(G) {
		goto v
	}
	q = o & -4
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if ak&1 != 0 {
		goto w
	}
	f = q
x:
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if am&1 != 0 {
		goto y
	}
	H = f
z:
	ao = *(*int32)(unsafe.Add(a, uint32(H+32)))
	c = ao
	goto a
A:
	k = z & -4
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if Y&1 != 0 {
		goto B
	}
	e = k
C:
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	if aa&1 != 0 {
		goto D
	}
	B = e
E:
	C = *(*int32)(unsafe.Add(a, uint32(B+32)))
	l = *(*int32)(unsafe.Add(a, uint32(C)+48))
	if l == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(C)+52))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	D = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(ae) <= uint32(D) {
		goto f
	}
	E = l + 8
	if E != 0 {
		goto F
	}
	n = 4
G:
	if n != 0 {
		goto H
	}
	F = 4
I:
	af = *(*int32)(unsafe.Add(a, uint32(D<<2+F)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af&-8)+4)))
	if ag != 14 {
		O = i
		goto d
	}
	goto h
k:
	X = *(*int32)(unsafe.Add(a, uint32(b&-4)+8))
	c = X
	goto a
j:
	j = b & -4
	U = *(*int32)(unsafe.Add(a, uint32(j)+24))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+40)))
	if V&4 != 0 {
		N = j
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+24))
	c = W
	goto a
i:
	i = b & -4
	z = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if z&2 == 0 {
		goto A
	}
	goto h
B:
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	e = Z & -8
	goto C
D:
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)))))
	B = ab & -8
	goto E
F:
	n = E
	goto G
H:
	F = n
	goto I
J:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if G == 3 {
		goto J
	}
	p = o & -4
	ah = 0
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if ai&1 == ah {
		c = p
		goto a
	}
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	c = aj & -8
	goto a
w:
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	f = al & -8
	goto x
y:
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	H = an & -8
	goto z
r:
	s = J
	goto s
t:
	K = s
	goto u
K:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if P == 3 {
		goto K
	}
	v = u & -4
	aw = 0
	ax = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if ax&1 == aw {
		d = v
		goto b
	}
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	d = ay & -8
	goto b
n:
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)))))
	g = aA & -8
	goto o
p:
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	Q = aC & -8
	goto q
}
func Fn2506(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cj, c, L, aE, p, ck, cl, d, cm, q, aF, N, aG, z, aH, aI int32
	var aJ, aK, O, aL, aM, aN, cn, aO, aP, aQ, aR, aS, P, Q, R, aT int32
	var co, aU, aV, aW, S, T, aX, cp, cq, aY, aZ, cr, cs, A, ct, k int32
	var l, a0, cu, a1, B, a2, cv, U, a3, cw, a4, a5, a6, cx, V, a7 int32
	var cy, a8, a9, cz, cA, cB, cC, cD, cE, W, ba, X, r, cF, cG, e int32
	var cH, s, bb, Y, bc, C, bd, be, bf, bg, Z, bh, bi, bj, cI, bk int32
	var bl, bm, bn, bo, aa, ab, ac, bp, cJ, bq, br, bs, ad, ae, bt, cK int32
	var cL, bu, bv, cM, cN, D, cO, bw, af, cP, n, f, E, cQ, ag, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, ah, ai, c1, t, c2, c3, c4 int32
	var aj, bx, ak, u, c5, by, c6, g, c7, v, bz, al, bA, F, bB, bC int32
	var bD, bE, am, bF, bG, bH, c8, bI, bJ, bK, bL, bM, an, ao, ap, bN int32
	var c9, bO, bP, bQ, aq, ar, bR, da, db, bS, bT, dc, dd, G, de, df int32
	var o, h, H, dg, as, dh, di, dj, dk, dl, dm, dn, do, dp, dq, at int32
	var au, dr, w, ds, dt, du, j, I, bU, av, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, bV, aw, bW, x, dF, bX, dG, i, dH, y, bY, ax int32
	var bZ, J, b0, b1, b2, b3, ay, b4, b5, b6, dI, b7, b8, b9, ca, cb int32
	var az, aA, aB, cc, dJ, cd, ce, cf, aC, aD, cg, dK, dL, ch, ci, dM int32
	var dN, K, dO int32
	var dP, dQ, dR, dS, dT, dU int64
	_, _, _, _ = ct, cO, de, dO
	cj = m.G0
	c = cj - 48
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if L != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
j:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(cE)
	dP = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dQ
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = ba
	X = l0 + 8
	if W == ba {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(W&-1048576)))
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if cF != 1 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(r)+156))
	if l1 == cG {
		goto s
	}
	e = r + 128
	cH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cH == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = -2
	Y = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bc = Y * -480352335
	if uint32(bc) <= 1 {
		goto t
	}
	C = bc & bb
u:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	be = int32(uint32(C) >> (uint(bd) % 32))
	bf = be << 2
	bg = s + bf
	Z = *(*int32)(unsafe.Add(a, uint32(bg)))
	if Z == 0 {
		goto b
	}
	bh = 32 - bd
	if s != 0 {
		goto v
	}
	bi = 0
w:
	bj = s + bi<<2
	if C == Z&-2 {
		goto x
	}
y:
	bk = -1
	bl = int32(int64(bk<<(uint(bh)%32)) ^ int64(bk))
	bm = bl & (be + 1)
	bn = s + bm<<2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo == 0 {
		goto b
	}
	aa = 2
	ab = bo
	ac = bm
	bp = bn
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == ab&-2 {
		goto A
	}
B:
	bq = (aa + ac) & bl
	br = s + bq<<2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs != 0 {
		aa = aa + 1
		ab = bs
		ac = bq
		bp = br
		goto z
	}
b:
	bw = 16
	af = c + bw
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = W
	cP = m.G0
	n = cP - bw
	m.G0 = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto g
	}
	E = f & -1048576
	cQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if cQ != 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(E)+32))
	cR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)+8))))
	if cR == 0 {
		goto g
	}
	cS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(cS)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto g
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	if cT == 1 {
		goto C
	}
D:
	cY = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, cY, f, c0)
	a = m.M
	b = m.StepsLeft
g:
	ah = *(*int32)(unsafe.Add(a, uint32(c+44)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	if ah == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah&-1048576)))
	if ai == 0 {
		goto k
	}
	if f != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l0
	m.StepsLeft = b - 1
	Fn1422(m, ai, ai+128, n+8, 20)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = n + 16
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint8)(unsafe.Add(a, uint32(X)+16)) = uint8(c4)
	dR = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(X))) = dS
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bx
	ak = l1 + 8
	if aj == bx {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(aj&-1048576)))
	if u == 0 {
		goto c
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+273)))
	by = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = by
	if c5 != 1 {
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(u)+156))
	if by == c6 {
		goto G
	}
	g = u + 128
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c7 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bz = -2
	al = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bA = al * -480352335
	if uint32(bA) <= 1 {
		goto H
	}
	F = bA & bz
I:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bC = int32(uint32(F) >> (uint(bB) % 32))
	bD = bC << 2
	bE = v + bD
	am = *(*int32)(unsafe.Add(a, uint32(bE)))
	if am == 0 {
		goto c
	}
	bF = 32 - bB
	if v != 0 {
		goto J
	}
	bG = 0
K:
	bH = v + bG<<2
	if F == am&-2 {
		goto L
	}
M:
	bI = -1
	bJ = int32(int64(bI<<(uint(bF)%32)) ^ int64(bI))
	bK = bJ & (bC + 1)
	bL = v + bK<<2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if bM == 0 {
		goto c
	}
	an = 2
	ao = bM
	ap = bK
	bN = bL
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == ao&-2 {
		goto O
	}
P:
	bO = (an + ap) & bJ
	bP = v + bO<<2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bQ != 0 {
		an = an + 1
		ao = bQ
		ap = bO
		bN = bP
		goto N
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj
	df = m.G0
	o = df - 16
	m.G0 = o
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == 0 {
		goto h
	}
	H = h & -1048576
	dg = *(*int32)(unsafe.Add(a, uint32(H)))
	if dg != 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)+32))
	dh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)+8))))
	if dh == 0 {
		goto h
	}
	di = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(di)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto h
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	if dj == 1 {
		goto Q
	}
R:
	do = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, do, h, dq)
	a = m.M
	b = m.StepsLeft
h:
	at = *(*int32)(unsafe.Add(a, uint32(c+44)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at
	if at == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(at&-1048576)))
	if au == 0 {
		goto l
	}
	if h != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l1
	m.StepsLeft = b - 1
	Fn1422(m, au, au+128, o+8, 20)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = o + 16
	du = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	*(*uint8)(unsafe.Add(a, uint32(ak)+16)) = uint8(du)
	dT = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = dU
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == 0 {
		goto a
	}
	I = j & -1048576
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if bU == 0 {
		goto U
	}
	x = bU
V:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+273)))
	bX = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bX
	if dF != 1 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(x)+156))
	if bX == dG {
		goto W
	}
	i = x + 128
	dH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dH == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bY = -2
	ax = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bZ = ax * -480352335
	if uint32(bZ) <= 1 {
		goto X
	}
	J = bZ & bY
Y:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	b1 = int32(uint32(J) >> (uint(b0) % 32))
	b2 = b1 << 2
	b3 = y + b2
	ay = *(*int32)(unsafe.Add(a, uint32(b3)))
	if ay == 0 {
		goto a
	}
	b4 = 32 - b0
	if y != 0 {
		goto Z
	}
	b5 = 0
aa:
	b6 = y + b5<<2
	if J == ay&-2 {
		goto ab
	}
ac:
	b7 = -1
	b8 = int32(int64(b7<<(uint(b4)%32)) ^ int64(b7))
	b9 = b8 & (b1 + 1)
	ca = y + b9<<2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if cb == 0 {
		goto a
	}
	az = 2
	aA = cb
	aB = b9
	cc = ca
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == aA&-2 {
		goto ae
	}
af:
	cd = (az + aB) & b8
	ce = y + cd<<2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if cf != 0 {
		az = az + 1
		aA = cf
		aB = cd
		cc = ce
		goto ad
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
r:
	aE = L & -1048576
	p = *(*int32)(unsafe.Add(a, uint32(aE)))
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if ck != 1 {
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(p)+156))
	if l0 == cl {
		goto ag
	}
	d = p + 128
	cm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cm == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = -2
	N = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aG = N * -480352335
	if uint32(aG) <= 1 {
		goto ah
	}
	z = aG & aF
ai:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aI = int32(uint32(z) >> (uint(aH) % 32))
	aJ = aI << 2
	aK = q + aJ
	O = *(*int32)(unsafe.Add(a, uint32(aK)))
	if O == 0 {
		goto d
	}
	aL = 32 - aH
	if q != 0 {
		goto aj
	}
	aM = 0
ak:
	aN = q + aM<<2
	if z == O&-2 {
		goto al
	}
am:
	aO = -1
	aP = int32(int64(aO<<(uint(aL)%32)) ^ int64(aO))
	aQ = aP & (aI + 1)
	aR = q + aQ<<2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == 0 {
		goto d
	}
	P = 2
	Q = aS
	R = aQ
	aT = aR
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == Q&-2 {
		goto ao
	}
ap:
	aU = (P + R) & aP
	aV = q + aU<<2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW != 0 {
		P = P + 1
		Q = aW
		R = aU
		aT = aV
		goto an
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	k = *(*int32)(unsafe.Add(a, uint32(aE)))
	if k == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 8
	l = k + 128
	a0 = c + 44
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if cu != 1 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	B = *(*int32)(unsafe.Add(a, uint32(k)+256))
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if a2 != 0 {
		goto aq
	}
ar:
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if a6 != 0 {
		goto as
	}
at:
	cz = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if cz != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(cC) < uint32(cD) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 20)
	a = m.M
	b = m.StepsLeft
i:
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = 0
	goto d
ah:
	z = aF
	goto ai
aj:
	aM = int32(1) << (uint(aL) % 32)
	goto ak
m:
	if uint32(S) < 2 {
		goto d
	}
	if S&1 != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
ax:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = 1
	aZ = cq - aY
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cs != 0 {
		goto ay
	}
	A = 0
az:
	if base.B2i32(uint32(A) < 5)|base.B2i32(uint32(int32(uint32(A)>>2)) < uint32(aZ)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ct = Fn1135(m, d, int32(uint32(A)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
al:
	cn = *(*int32)(unsafe.Add(a, uint32(aJ+aN)))
	if cn == N {
		S = O
		T = aK
		goto m
	}
	goto am
ao:
	co = *(*int32)(unsafe.Add(a, uint32(aN+R<<2)))
	if co == N {
		S = Q
		T = aT
		goto m
	}
	goto ap
aw:
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aX
	cp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cp + aX
	goto ax
ay:
	A = aY << (uint(32-cr) % 32)
	goto az
aA:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	cv = *(*int32)(unsafe.Add(a, uint32(B)+8))
	U = cv
	a3 = a2 << 2
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(a1-cw) <= 1048575 {
		goto i
	}
	a4 = 4
	a5 = a3 - a4
	if a5 != 0 {
		U = U + a4
		a3 = a5
		goto aB
	}
	goto ar
as:
	cx = *(*int32)(unsafe.Add(a, uint32(B)+80))
	V = cx
	a7 = a6 << 2
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(a1-cy) <= 1048575 {
		goto i
	}
	a8 = 4
	a9 = a7 - a8
	if a9 != 0 {
		V = V + a8
		a7 = a9
		goto aC
	}
	goto at
au:
	m.StepsLeft = b - 1
	cA = Fn1535(m, l, k+156)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		goto aA
	}
	goto av
s:
	*(*int32)(unsafe.Add(a, uint32(r)+156)) = 0
	goto b
t:
	C = bb
	goto u
v:
	bi = int32(1) << (uint(bh) % 32)
	goto w
n:
	if uint32(ad) < 2 {
		goto b
	}
	if ad&1 != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
aE:
	cL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bu = 1
	bv = cL - bu
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bv
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cN != 0 {
		goto aF
	}
	D = 0
aG:
	if base.B2i32(uint32(D) < 5)|base.B2i32(uint32(int32(uint32(D)>>2)) < uint32(bv)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	cO = Fn1135(m, e, int32(uint32(D)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
x:
	cI = *(*int32)(unsafe.Add(a, uint32(bf+bj)))
	if cI == Y {
		ad = Z
		ae = bg
		goto n
	}
	goto y
A:
	cJ = *(*int32)(unsafe.Add(a, uint32(bj+ac<<2)))
	if cJ == Y {
		ad = ab
		ae = bp
		goto n
	}
	goto B
aD:
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bt
	cK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cK + bt
	goto aE
aF:
	D = bu << (uint(32-cM) % 32)
	goto aG
C:
	cU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+68))
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW+172)))
	if cV != cX {
		goto g
	}
	goto D
k:
	if f == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l0
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+273)))
	if c2 != 1 {
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+156))
	if l0 == c3 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn1413(m, t+128, n+12)
	a = m.M
	b = m.StepsLeft
	goto e
E:
	c1 = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if c1 != 0 {
		goto e
	}
	goto F
aH:
	*(*int32)(unsafe.Add(a, uint32(t)+156)) = 0
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = 0
	goto c
H:
	F = bz
	goto I
J:
	bG = int32(1) << (uint(bF) % 32)
	goto K
o:
	if uint32(aq) < 2 {
		goto c
	}
	if aq&1 != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
aJ:
	db = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bS = 1
	bT = db - bS
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bT
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	dd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dd != 0 {
		goto aK
	}
	G = 0
aL:
	if base.B2i32(uint32(G) < 5)|base.B2i32(uint32(int32(uint32(G)>>2)) < uint32(bT)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	de = Fn1135(m, g, int32(uint32(G)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
L:
	c8 = *(*int32)(unsafe.Add(a, uint32(bD+bH)))
	if c8 == al {
		aq = am
		ar = bE
		goto o
	}
	goto M
O:
	c9 = *(*int32)(unsafe.Add(a, uint32(bH+ap<<2)))
	if c9 == al {
		aq = ao
		ar = bN
		goto o
	}
	goto P
aI:
	bR = 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bR
	da = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = da + bR
	goto aJ
aK:
	G = bS << (uint(32-dc) % 32)
	goto aL
Q:
	dk = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+68))
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm+172)))
	if dl != dn {
		goto h
	}
	goto R
l:
	if h == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if w == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l1
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(w)+273)))
	if ds != 1 {
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(w)+156))
	if l1 == dt {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn1413(m, w+128, o+12)
	a = m.M
	b = m.StepsLeft
	goto f
S:
	dr = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if dr != 0 {
		goto f
	}
	goto T
aM:
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = 0
	goto f
U:
	av = *(*int32)(unsafe.Add(a, uint32(I)+32))
	dv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av)+8))))
	if dv == 0 {
		goto a
	}
	dw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(dw)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		aw = j
		goto p
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	if dx == 1 {
		goto aN
	}
aO:
	dC = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, dC, j, dE)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bV == 0 {
		goto a
	}
	aw = bV
p:
	bW = *(*int32)(unsafe.Add(a, uint32(aw&-1048576)))
	if bW == 0 {
		goto a
	}
	x = bW
	goto V
aN:
	dy = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+68))
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA+172)))
	if dz != dB {
		aw = j
		goto p
	}
	goto aO
W:
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = 0
	goto a
X:
	J = bY
	goto Y
Z:
	b5 = int32(1) << (uint(b4) % 32)
	goto aa
q:
	if uint32(aC) < 2 {
		goto a
	}
	if aC&1 != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
aQ:
	dL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ch = 1
	ci = dL - ch
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ci
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	dN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dN != 0 {
		goto aR
	}
	K = 0
aS:
	if base.B2i32(uint32(K) < 5)|base.B2i32(uint32(int32(uint32(K)>>2)) < uint32(ci)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dO = Fn1135(m, i, int32(uint32(K)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
ab:
	dI = *(*int32)(unsafe.Add(a, uint32(b2+b6)))
	if dI == ax {
		aC = ay
		aD = b3
		goto q
	}
	goto ac
ae:
	dJ = *(*int32)(unsafe.Add(a, uint32(b6+aB<<2)))
	if dJ == ax {
		aC = aA
		aD = cc
		goto q
	}
	goto af
aP:
	cg = 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cg
	dK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dK + cg
	goto aQ
aR:
	K = ch << (uint(32-dM) % 32)
	goto aS
}
func Fn2616(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, f, k, r, l, n, g, s, h, c, o, p, d, q, t int32
	var u, i, v, w int32
	j = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e != 0 {
		f = e
		k = j
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			r = *(*int32)(unsafe.Add(a, uint32(f)+8))
			l = r + (k - f)
			n = *(*int32)(unsafe.Add(a, uint32(f)))
			if n != 0 {
				f = n
				k = l
				continue
			}
			break
			break
		}
		g = l
	} else {
		g = j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if s != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
		if h != 0 {
			c = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = e
			if c == 0 {
			} else {
				if c != 0 {
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 16
					o = *(*int32)(unsafe.Add(a, uint32(c)))
					*(*int32)(unsafe.Add(a, uint32(c))) = 0
					if o != 0 {
						m.StepsLeft = b - 1
						Fn2133(m, o)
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
			p = l0 + 16
			d = *(*int32)(unsafe.Add(a, uint32(p)))
			*(*int32)(unsafe.Add(a, uint32(p))) = e
			if d == 0 {
			} else {
				if d != 0 {
					*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 16
					q = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(d))) = 0
					if q != 0 {
						m.StepsLeft = b - 1
						Fn2133(m, q)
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
		t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	} else {
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = u + g
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(v) < uint32(i) {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	} else {
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = w - g
	m.StepsLeft = b
	return
}
func Fn2966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, C, e, j, D, p, q, E, r, F, k, l, G, H, s int32
	var t, I, J, K, L, c, N, n, O, o, P, Q, R, S, T, f int32
	var U, V, W, X, Y, g, Z, u, h, v, w, aa, i, ab int32
	var ac, x, d, y, z int64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+468)))
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
g:
	w = 0
	aa = m.G0
	i = aa - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	m.StepsLeft = b - 1
	ab = Fn10873(m, 8584077, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = ab
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1))) = l4
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	x = 274877906944
	*(*int64)(unsafe.Add(a, uint32(l1)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(l1)+100)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l1 + 28
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+188)) = l2
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+180)) = d
	y = -4294967296
	*(*int64)(unsafe.Add(a, uint32(l1)+172)) = y
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = l1 + 108
	*(*int64)(unsafe.Add(a, uint32(l1)+212)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+204)) = l2
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = 16
	*(*int32)(unsafe.Add(a, uint32(l1)+208)) = 16
	*(*int32)(unsafe.Add(a, uint32(l1)+220)) = l2
	*(*int64)(unsafe.Add(a, uint32(l1)+228)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+244)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+236)) = l2
	j = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(l1)+260)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+252)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+240)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+256)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = e
	*(*int64)(unsafe.Add(a, uint32(l1)+272)) = ac
	*(*int64)(unsafe.Add(a, uint32(l1)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+288)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+304)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+308)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+312)) = l2
	*(*int64)(unsafe.Add(a, uint32(l1)+296)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1)+320)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(l1)+316)) = l1 + 328
	*(*int32)(unsafe.Add(a, uint32(l1)+364)) = e
	*(*uint8)(unsafe.Add(a, uint32(l1)+360)) = uint8(e)
	D = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	*(*int64)(unsafe.Add(a, uint32(l1)+372)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+368)) = D
	*(*int64)(unsafe.Add(a, uint32(l1)+380)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+388)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+412)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+404)) = y
	*(*int32)(unsafe.Add(a, uint32(l1)+400)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+396)) = C + 948
	*(*int64)(unsafe.Add(a, uint32(l1)+420)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+428)) = e
	p = 1
	q = int32(uint32(B)>>3) & p
	if q != 0 {
		k = p
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	r = 1048580
	if E&r != r {
		k = 0
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+68)))
	k = base.B2i32(F&7 == 3)
a:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+440)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+436)) = q
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+433)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(l1)+432)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(l1)+448)) = z
	*(*uint8)(unsafe.Add(a, uint32(l1)+464)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(l1)+456)) = -1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+388)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+468)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l1)+392)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l1)+384)) = H
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if t == l {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J)+16)))
	m.StepsLeft = b - 1
	L = Fn3233(m, l0+288, l2, I+base.B2i32(K == 0), t)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto h
	}
	v = 0
i:
	m.StepsLeft = b
	return v
h:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if n == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+140))
	g = *(*int32)(unsafe.Add(a, uint32(Y+n<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = n - 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+392)))
	if Z == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if u == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
b:
	base.MemoryFill(m, g, int32(0), int32(393))
	h = g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+372)) = h
	v = base.B2i32(h != 0)
	goto i
j:
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(P) < uint32(o) {
		goto k
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if uint32(R) < uint32(o) {
		goto m
	}
d:
	m.StepsLeft = b - 1
	f = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		base.MemoryFill(m, f, int32(0), int32(400))
		U = *(*int32)(unsafe.Add(a, uint32(c)))
		V = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(U+V<<2))) = f
		W = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = W + 1
		h = f
		goto c
	}
e:
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+73)) = uint8(X)
	h = 0
	goto c
k:
	m.StepsLeft = b - 1
	Q = Fn2953(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto e
	}
	goto l
m:
	S = *(*int32)(unsafe.Add(a, uint32(c)+144))
	m.StepsLeft = b - 1
	T = Fn2953(m, c+140, o-S)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto e
	}
	goto d
	goto d
}
func Fn3172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, at, au, c, D, g, i, av, E, F, j, G, H, k, I, d int32
	var aw, J, ax, K, ay, az, e, aA, aB, aC, L, N, l, aD, n, O int32
	var o, P, Q, R, p, S, T, U, q, V, r, s, W, aE, t, X int32
	var Y, aF, aG, Z, aH, aI, aa, aJ, aK, ab, ac, aL, u, ad, ae, aM int32
	var af, ag, v, aN, w, ah, x, ai, aj, ak, y, al, am, an, z, ao int32
	var A, B, ap, aO, C, aq, h, aP, ar, as, aQ, aR, aS int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 268435456 <= uint32(f) {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == au {
		goto f
	}
	J = f
g:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = 2
	*(*int32)(unsafe.Add(a, uint32(ax+J<<(uint(K)%32)))) = l3
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ay + 1
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(az) < uint32(K) {
		goto b
	}
	e = l0 + 8
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aA == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aF == 1 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	ab = 32 - aK
	ac = int32(1) << (uint(ab) % 32)
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aL != 0 {
		goto j
	}
	u = 0
k:
	if uint32(aa+aJ) < uint32(int32(uint32(u*3)>>2)) {
		h = Y
		goto c
	}
	ad = 2
	if uint32(aa) < uint32(int32(uint32(u)>>(uint(ad)%32))) {
		goto l
	}
	ae = ac
m:
	m.StepsLeft = b - 1
	aM = Fn2608(m, e, ae)
	a = m.M
	b = m.StepsLeft
	if aM == 2 {
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	ag = 32 - af
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	w = int32(uint32(aN) >> (uint(af) % 32))
	ah = 2
	x = v + w<<(uint(ah)%32)
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(ai) < uint32(ah) {
		goto n
	}
	ak = -1
	y = 1
	al = x
	am = w
	an = ai
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = an | z
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = (y + am) & int32(int64(ak<<(uint(ag)%32))^int64(ak))
	B = ao + A<<2
	ap = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(z) < uint32(ap) {
		y = y + z
		al = B
		am = A
		an = ap
		goto o
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	C = B
	aq = ao + int32(1)<<(uint(32-aO)%32)<<2 + A<<3
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq
	h = C
c:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = f | 268435456
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(ar))) = l3
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aQ + 1
	m.StepsLeft = b
	return as
e:
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+74)) = uint8(at)
	m.StepsLeft = b
	return 0
b:
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(aS)
	m.StepsLeft = b
	return 0
q:
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(aR)
	m.StepsLeft = b
	return 0
f:
	c = l0 + 32
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != 4 {
		goto r
	}
	m.StepsLeft = b - 1
	i = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = av << 2
	if E != 0 {
		goto t
	}
u:
	F = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	d = F
a:
	if d == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = aw
	goto g
d:
	m.StepsLeft = b - 1
	I = Fn1064(m, D, k<<2)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	d = 1
	goto a
w:
	j = 1
	G = 3
	H = g << (uint(G) % 32)
	k = g<<(uint(j)%32) | base.B2i32(uint32(G) < uint32(j<<(uint(0-base.I32_clz(H-j))%32)-H))
	goto d
r:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 0 {
		k = 1
		goto d
	}
	if uint32(g) <= 268435455 {
		goto w
	}
	d = 0
	goto a
s:
	d = 0
	goto a
t:
	base.MemoryCopy(m, i, int32(4), E)
	goto u
v:
	d = 0
	goto a
h:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	m.StepsLeft = b - 1
	aC = Fn2608(m, e, int32(1)<<(uint(32-aB)%32))
	a = m.M
	b = m.StepsLeft
	if aC == 2 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	N = 32 - L
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = int32(uint32(aD) >> (uint(L) % 32))
	O = 2
	o = l + n<<(uint(O)%32)
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(P) < uint32(O) {
		goto x
	}
	R = -1
	p = 1
	S = o
	T = n
	U = P
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = U | q
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = (p + T) & int32(int64(R<<(uint(N)%32))^int64(R))
	s = V + r<<2
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(q) < uint32(W) {
		p = p + q
		S = s
		T = r
		U = W
		goto y
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	t = s
	X = V + int32(1)<<(uint(32-aE)%32)<<2 + r<<3
z:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l2))) = X
	h = t
	goto c
x:
	if l != 0 {
		goto A
	}
	Q = 0
B:
	t = o
	X = l + Q<<2 + n<<3
	goto z
A:
	Q = int32(1) << (uint(N) % 32)
	goto B
i:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aG - Z
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aH | Z
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = aI
	goto c
j:
	u = ac
	goto k
l:
	ae = ad << (uint(ab) % 32)
	goto m
n:
	if v != 0 {
		goto C
	}
	aj = 0
D:
	C = x
	aq = v + aj<<2 + w<<3
	goto p
C:
	aj = int32(1) << (uint(ag) % 32)
	goto D
}
func Fn3399(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var z, f, c, A, B, i, C, r, D, E, F, G, j, d, H, o int32
	var s, t, I, u, J, b, v, K, L, k, N, w, O, P, x, Q int32
	var R, y, g, S, T, U, V, W, h int32
	var p, l, n, q int64
	_, _ = H, K
	z = m.G0
	f = z - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+2936))
	if c != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[41]))
	G = base.I32_rem_u_s(int32(1048576), F)
	if G != 0 {
		goto d
	}
	j = 1048576
	d = *(*int32)(unsafe.Add(a, _consts[42]))
	H = base.B2i32(uint32(d) <= uint32(j))
	if uint32(d) <= uint32(j) {
		goto e
	}
	o = d
f:
	s = 1048576
	if uint32(s) <= uint32(d) {
		goto g
	}
	t = d
h:
	I = base.I32_rem_u_s(o, t)
	if I != 0 {
		goto i
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	m.StepsLeft = e - 1
	J = Fn1066(m, f+12, o, 1048576)
	a = m.M
	e = m.StepsLeft
	if J != 0 {
		h = u
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(d) <= uint32(j) {
		goto j
	}
	base.MemoryFill(m, b, int32(0), int32(1048576))
k:
	v = 1
	K = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0)+2272)), base.Ui32(v)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	N = 65281
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	base.MemoryFill(m, b - -64, k, int32(16192))
	w = 252
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	O = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if O != v {
		goto b
	}
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+2832))))
	if P != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[41]))
	Q = base.I32_rem_u_s(b+16384, x)
	if Q != 0 {
		goto l
	}
	R = base.I32_rem_u_s(int32(1032192), x)
	if R != 0 {
		goto m
	}
	p = -1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 1152921504606846975
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = l
	y = 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 252
	g = b
o:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[40]))))
	if S != 1 {
		h = g
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+2940))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+2944))
	if uint32(U) <= uint32(T) {
		h = g
		goto a
	}
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+2660))))
	if uint32(V) < 4194304 {
		h = g
		goto a
	}
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(W)
	h = g
a:
	m.G0 = f + 16
	m.StepsLeft = e
	return h
m:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8610131
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = 65281
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+2936))
	if c == C {
		goto p
	}
q:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r != 0 {
		goto r
	}
s:
	if i != 0 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2940))
	*(*int32)(unsafe.Add(a, uint32(l0)+2940)) = E - 1
	g = c
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+2936)) = i
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	goto s
t:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = D
	goto u
e:
	o = j
	goto f
g:
	t = s
	goto h
j:
	base.MemoryFill(m, b, int32(0), int32(16384))
	goto k
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = n
	q = -1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 1152921504606846975
	y = w
	goto n
}
func Fn3744(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, l, z, n, A, B, aj, C, D, f, g, o, h, p, E int32
	var d, q, F, ak, al, G, H, I, am, an, r, J, K, s, t, L int32
	var ao, N, ap, aq, ar, as, e, O, at, au, av, P, aw, c, Q, ax int32
	var R, S, T, U, V, W, X, Y, ay, i, j, k, Z, aa, ab, ac int32
	var az, ad, u, aA, aB, v, ae, af, ag, ah, ai int32
	var w int64
	_, _ = aq, ar
	x = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[52]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[53]))))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == n&65535 {
		goto f
	}
	C = n
	D = z
g:
	f = l0
	g = C
	o = D
	h = 40
	p = x
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = o & 65535
	d = l0 + E
	q = d & -1048576
	F = q | 64
	ak = 0
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(d)>>6)&16380-256)))))
	G = int32(uint32(d) >> 3)
	if int32(uint32(al)>>(uint(G)%32))&1 == ak {
		goto i
	}
j:
	r = E & 4095
	if r != h&65535 {
		goto k
	}
	K = f
l:
	i = K
	j = r + 24
	k = p + 1
m:
	Z = o + l
	aa = 65535
	ab = Z & aa
	if base.B2i32(4095 < uint32(ab))|base.B2i32(ab != g&aa) == 0 {
		goto n
	}
	ad = g
	u = Z
o:
	if u&65535 != 4096 {
		f = i
		g = ad
		o = u
		h = j
		p = k
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA & -2
	if j&65535 != 4096 {
		v = i
		ae = j
		af = k
		goto b
	}
	ah = i
	ai = k
p:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	m.StepsLeft = b
	return ai
b:
	ag = 4072
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(ag)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(ae)
	ah = l0 | ag
	ai = af
	goto p
q:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB & -2
	v = l0
	ae = 40
	af = x
	goto b
f:
	A = int32(uint32(n) >> 16)
	B = l + A
	if B&65535 == 4096 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	C = aj
	D = B
	goto g
r:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		goto s
	}
t:
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if as&48 != 32 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = 1
	at = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(O)))
	if at != O {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if au == 1 {
		goto u
	}
v:
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if P != 0 {
		goto w
	}
x:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aw != 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
c:
	w = 5425512962855750475
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = w
	i = f
	j = h
	k = p
	goto m
i:
	H = 1
	I = G&131071 + H
	am = 0
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(I)>>3)&32764-256)))))
	if int32(uint32(an)>>(uint(I)%32))&H == am {
		goto r
	}
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(h)
	J = r - 24
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(J)
	K = J&65535 + l0
	goto l
s:
	if s&3 != 1 {
		goto d
	}
	t = s & -4
	if t == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if L != 0 {
		goto A
	}
B:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if ao == 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto t
A:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	N = *(*int32)(unsafe.Add(a, uint32(q)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ap == 5 {
		goto E
	}
F:
	ar = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(N)+48)), base.Ui32(int32(24))))
	goto D
E:
	aq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(N)+56)), base.Ui32(int32(24))))
	goto F
u:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(av)
	m.StepsLeft = b - 1
	Fn3820(m, e)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto x
y:
	c = e + 16
	Q = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	switch ax - 1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
a:
	Y = Q + 1
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(Y) < uint32(ay) {
		c = c + 312
		Q = Y
		goto G
	}
	goto z
e:
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	goto a
I:
	T = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if T != 4 {
		goto J
	}
K:
	U = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if U != c+60 {
		goto L
	}
M:
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if V != c+40 {
		goto N
	}
O:
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W == 16 {
		goto a
	}
	X = W
	goto e
H:
	R = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if R != c+176 {
		goto P
	}
Q:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if S != c+32 {
		X = S
		goto e
	}
	goto a
P:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto Q
J:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto O
n:
	ac = int32(uint32(g) >> 16)
	az = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	ad = az
	u = l + ac
	goto o
}
func Fn3877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, c, aI, o, aJ, y, S, T, d, aK, aL, z, A, p, q, aM int32
	var k, aN, B, aO, C, aP, aQ, e, aR, aS, aT, U, aU, V, W, X int32
	var aV, aW, aX, aY, aZ, a0, a1, D, Y, a2, a3, a4, a5, Z, aa, ab int32
	var a6, E, g, F, ac, i, ad, t, h, ae, j, a7, a8, a9, ba, af int32
	var bb, bc, bd, be, bf, ag, G, u, ah, ai, aj, H, I, bg, ak, J int32
	var f, al, v, bh, bi, bj, am, bk, bl, bm, bn, an, bo, bp, bq, br int32
	var bs, ao, bt, K, r, ap, l, w, x, aq, ar, L, as, bu, at, bv int32
	var N, au, bw, bx, O, P, av, n, aw, ax, ay, by, az, bz, aA, s int32
	var Q, R, aB, aC, bA, bB, aD, aE, aF, aG, bC int32
	var bD int64
	aH = m.G0
	c = aH - 160
	m.G0 = c
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(aI)+100))
	if o != 0 {
		goto n
	}
	y = 0
o:
	S = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	switch S {
	case 0:
		T = S
		goto h
	case 1, 2:
		goto p
	case 3, 21:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	case 13:
		goto A
	case 14:
		goto B
	case 15:
		goto C
	case 16:
		goto D
	case 17:
		goto E
	case 18:
		goto F
	case 19:
		goto G
	case 20:
		goto H
	case 22:
		goto I
	case 23:
		goto J
	case 24:
		goto K
	case 25:
		goto L
	case 26:
		goto M
	case 27:
		goto N
	case 28:
		goto O
	case 29:
		goto P
	case 30:
		goto Q
	case 31:
		goto R
	case 32:
		goto S
	case 33:
		goto T
	case 34:
		goto U
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8601810
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+160))
	*(*int32)(unsafe.Add(a, uint32(o)+160)) = aJ + 1
	y = o + 160
	goto o
V:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8610047
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if o != 0 {
		goto X
	}
Y:
	m.G0 = c + 160
	m.StepsLeft = b
	return
a:
	if d == 135 {
		goto Z
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = 1
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = A
	if A < z {
		goto aa
	}
	p = A
ab:
	q = c + 132
	aM = m.G0
	k = aM - 400
	m.G0 = k
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+760)))
	*(*uint8)(unsafe.Add(a, uint32(q)+24)) = uint8(aN)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B != 0 {
		D = B
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(aO)+100))
	if C == 0 {
		D = B
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)+88))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+296))
	m.StepsLeft = b - 1
	e = Fn6592(m, k+8, C, aQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6603(m, e)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aR == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	aS = Fn6597(m, e)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	aT = Fn6597(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	U = 1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = U
	m.StepsLeft = b - 1
	aU = Fn6598(m, e, k+4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aU
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if W < V {
		goto ac
	}
	X = W
ad:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = 25432296
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+388)))
	if 3 <= uint32(aV) {
		goto ae
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+128))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+124))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	Y = V
af:
	m.G0 = k + 400
	if Y != 0 {
		goto ag
	}
ah:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25954156
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6
	E = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	g = c + 16
	F = p + l4
	ac = 60
	if ac < z {
		goto ai
	}
	i = l4
aj:
	ad = 60
	if uint32(ad) < uint32(l5-p) {
		goto ak
	}
	t = l4 + l5
al:
	h = t - i
	ae = c + 20
	j = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if a7 == 1 {
		goto am
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(bd-j) < uint32(h) {
		goto an
	}
	ag = j
ao:
	G = ag + h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	if uint32(G) < uint32(j) {
		goto ap
	}
	if i != 0 {
		goto aq
	}
	u = 1
ar:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ah != 0 {
		goto as
	}
	ai = 2
at:
	aj = j<<1 + ai
	if uint32(h) <= 15 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn315(m, u, h, aj, G-j)
	a = m.M
	b = m.StepsLeft
f:
	J = 1
j:
	if J == 0 {
		goto b
	}
	f = c + 20
	al = *(*int32)(unsafe.Add(a, uint32(c)+36))
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if bh == 1 {
		goto av
	}
	if v == al {
		goto aw
	}
	an = v
ax:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bp = 0
	*(*uint16)(unsafe.Add(a, uint32(bo+an<<1))) = uint16(bp)
ay:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bq + 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if br != 0 {
		goto V
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if bs == 1 {
		goto az
	}
aA:
	K = 0
	bD = *(*int64)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l = base.I32_wrap_i64(bD)
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	x = c + 40
	if w != x {
		goto aB
	}
	if r < 0 {
		s = K
		goto c
	}
	aq = w
	ar = r
aC:
	L = ar << 1
	m.StepsLeft = b - 1
	as = Fn1061(m, L)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto aD
	}
	if l&1 == 0 {
		goto aE
	}
	at = l & -2
	bv = *(*int32)(unsafe.Add(a, uint32(at)+112))
	N = 0
	m.StepsLeft = b - 1
	au = Fn5610(m, bv, N, L, N, at)
	a = m.M
	b = m.StepsLeft
	if au == N {
		s = K
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = au
	P = bw << 1
	av = bx
aF:
	if P != 0 {
		goto aG
	}
aH:
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 171798691840
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	n = O
aI:
	aw = ap - r
	if uint32(aw) < 40 {
		goto aJ
	}
	if uint32(aw) <= uint32(int32(uint32(ap)>>2)) {
		goto aK
	}
	if r < 0 {
		goto k
	}
	ax = r << 1
	m.StepsLeft = b - 1
	ay = Fn1064(m, n, ax)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		s = ay
		goto c
	}
	if l&1 == 0 {
		goto aL
	}
	az = l & -2
	bz = *(*int32)(unsafe.Add(a, uint32(az)+112))
	m.StepsLeft = b - 1
	aA = Fn5610(m, bz, 2, ax, n, az)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		s = aA
		goto c
	}
k:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
aM:
	s = 0
c:
	Q = s
l:
	R = Q
aN:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = R
	if aB != 0 {
		goto aO
	}
aP:
	if R == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = t - i
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = F - i
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6544(m, bA, c+132, aC, d, c+12)
	a = m.M
	b = m.StepsLeft
b:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+120))
	switch bB - 1 {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
	}
g:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if aG == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	goto d
h:
	d = T
	goto a
p:
	T = 135
	goto h
U:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8601810
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8611670
	base.Wasm_trap_unreachable()
	for {
	}
S:
	d = 588
	goto a
R:
	d = 587
	goto a
Q:
	d = 586
	goto a
P:
	d = 557
	goto a
O:
	d = 575
	goto a
N:
	d = 570
	goto a
M:
	d = 577
	goto a
L:
	d = 583
	goto a
K:
	d = 582
	goto a
J:
	d = 581
	goto a
I:
	d = 580
	goto a
F:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8605637
	base.Wasm_trap_unreachable()
	for {
	}
E:
	d = 589
	goto a
H:
	d = 563
	goto a
G:
	d = 562
	goto a
D:
	d = 561
	goto a
C:
	d = 579
	goto a
B:
	d = 578
	goto a
A:
	d = 569
	goto a
z:
	d = 571
	goto a
y:
	d = 568
	goto a
x:
	d = 565
	goto a
w:
	d = 560
	goto a
v:
	d = 564
	goto a
u:
	d = 576
	goto a
t:
	d = 558
	goto a
s:
	d = 574
	goto a
r:
	d = 566
	goto a
q:
	d = 572
	goto a
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(aK)+72)) = uint8(aL)
	goto d
aa:
	p = z
	goto ab
aS:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	Y = 1
	goto af
i:
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = 25432296
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+388)))
	if 3 <= uint32(aY) {
		goto aS
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+128))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+124))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = a1
	goto e
ac:
	X = U
	goto ad
ag:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if a2 != 0 {
		goto aT
	}
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = Z
	aa = p + Z
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aa
	goto ah
aT:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if a4 == 0 {
		goto W
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = a5 + p
	goto aU
ai:
	i = F - ac
	goto aj
ak:
	t = F + ad
	goto al
ap:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
am:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(a8) < uint32(h+j) {
		goto aV
	}
	af = j
aW:
	if h != 0 {
		goto aX
	}
aY:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bc + h
	goto f
aV:
	m.StepsLeft = b - 1
	a9 = Fn1105(m, ae, h)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		ba = *(*int32)(unsafe.Add(a, uint32(g)+16))
		af = ba
		goto aW
	}
	J = 0
	goto j
aX:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	base.MemoryCopy(m, bb+af, i, h)
	goto aY
an:
	m.StepsLeft = b - 1
	be = Fn1106(m, ae, h)
	a = m.M
	b = m.StepsLeft
	if be != 0 {
		bf = *(*int32)(unsafe.Add(a, uint32(g)+16))
		ag = bf
		goto ao
	}
	J = 0
	goto j
aq:
	u = i
	goto ar
as:
	ai = ah
	goto at
au:
	if i == t {
		goto f
	}
	H = aj
	I = u
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(bg)
	ak = I + 1
	if uint32(ak) < uint32(h+u) {
		H = H + 2
		I = ak
		goto aZ
	}
	goto f
av:
	if v == al {
		goto a0
	}
	am = v
a1:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(am+bk))) = uint8(bl)
	goto ay
a0:
	m.StepsLeft = b - 1
	bi = Fn1105(m, f, 1)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	am = bj
	goto a1
aw:
	m.StepsLeft = b - 1
	bm = Fn1106(m, f, 1)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	an = bn
	goto ax
az:
	ao = 0
	m.StepsLeft = b - 1
	bt = Fn5134(m, c+16)
	a = m.M
	b = m.StepsLeft
	if bt == ao {
		R = ao
		goto aN
	}
	goto aA
aB:
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 171798691840
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	if w != 0 {
		n = w
		goto aI
	}
	aq = x
	ar = K
	goto aC
aD:
	O = as
	P = L
	av = aq
	goto aF
aE:
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+73)) = uint8(bu)
	goto aM
aG:
	base.MemoryCopy(m, O, av, P)
	goto aH
aJ:
	Q = n
	goto l
aK:
	Q = n
	goto l
aL:
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+73)) = uint8(by)
	goto k
aO:
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	goto aP
m:
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
	goto g
aR:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aE == E {
		goto g
	}
	aF = aE
	goto m
aQ:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aD != E {
		aF = aD
		goto m
	}
	goto g
X:
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bC - 1
	goto Y
}
func Fn3983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, l, w, S, n, d, ad, T, o, ae, af, p, x, y, z, ag int32
	var ah, A, i, q, ai, aj, r, B, C, D, ak, al, E, U, c, j int32
	var am, F, V, an, W, X, ao, Y, Z, k, s, ap, aq, t, G, H int32
	var I, ar, as, J, u, K, aa, at, au, L, av, e, N, aw, ax, f int32
	var O, ay, az, g, P, aA, aB, h, Q, aC, ab, R, ac int32
	v = l0
	l = -1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != 0 {
		goto g
	}
	R = l
h:
	ac = *(*int32)(unsafe.Add(a, uint32(v)+92))
	if ac != 0 {
		v = ac
		l = R
		goto f
	}
	m.StepsLeft = b
	return R
g:
	S = *(*int32)(unsafe.Add(a, uint32(w)+44))
	n = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if n < S {
		goto i
	}
	d = S
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= 31 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if T == 0 {
		goto l
	}
	c = T
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < j {
		goto n
	}
o:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j < X {
		goto p
	}
	Y = X << 1
	if 1073741823 < uint32(Y) {
		goto b
	}
	Z = Y | 1
	k = Z << 2
	if k < 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if uint32(ap) < uint32(k) {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)+4))
	H = (0-G)&7 + G
	I = H + k
	ar = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if base.B2i32(uint32(ar) < uint32(I))|base.B2i32(uint32(I) < uint32(G)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = I
	if H != 0 {
		u = H
		goto r
	}
c:
	m.StepsLeft = b - 1
	as = Fn2611(m, s, k)
	a = m.M
	b = m.StepsLeft
	J = as
s:
	if J == 0 {
		goto t
	}
	u = J
r:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < K {
		goto u
	}
	L = K
v:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L + 1
	*(*int32)(unsafe.Add(a, uint32(u+L<<2))) = d
a:
	if d != n {
		d = d + 1
		goto j
	}
i:
	if l < n {
		goto w
	}
	ab = l
x:
	R = ab
	goto h
t:
	aB = m.G0
	h = aB - 1056
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8398187
	Q = h + 32
	m.StepsLeft = b - 1
	Fn3720(m, Q, 8452071, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	aC = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	Fn973(m, aC, 8631474, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = Q
	base.Wasm_trap_unreachable()
	for {
	}
b:
	az = m.G0
	g = az - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8398187
	P = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, P, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	aA = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	Fn973(m, aA, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = P
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ax = m.G0
	f = ax - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8398187
	O = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, O, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	ay = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	Fn973(m, ay, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = O
	base.Wasm_trap_unreachable()
	for {
	}
z:
	av = m.G0
	e = av - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8402548
	N = e + 32
	m.StepsLeft = b - 1
	Fn3720(m, N, 8452071, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	aw = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	Fn973(m, aw, 8631474, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = N
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto z
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(int64(ad) | int64(int32(1)<<(uint(d)%32)))
	goto a
l:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if uint32(ae) <= 11 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)+4))
	y = (0-x)&7 + x
	z = y + 12
	ag = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if base.B2i32(uint32(ag) < uint32(z))|base.B2i32(uint32(z) < uint32(x)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	if y != 0 {
		i = y
		goto C
	}
d:
	m.StepsLeft = b - 1
	ah = Fn2611(m, o, 12)
	a = m.M
	b = m.StepsLeft
	A = ah
D:
	if A == 0 {
		goto A
	}
	i = A
C:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967296
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if uint32(ai) <= 3 {
		goto E
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)+4))
	C = (0-B)&7 + B
	D = C + 4
	ak = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(ak) < uint32(D))|base.B2i32(uint32(D) < uint32(B)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = D
	if C != 0 {
		U = C
		goto F
	}
e:
	m.StepsLeft = b - 1
	al = Fn2611(m, q, 4)
	a = m.M
	b = m.StepsLeft
	E = al
G:
	if E == 0 {
		goto y
	}
	U = E
F:
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
	c = i
	goto m
B:
	m.StepsLeft = b - 1
	af = Fn2612(m, o, 12)
	a = m.M
	b = m.StepsLeft
	A = af
	goto D
E:
	m.StepsLeft = b - 1
	aj = Fn2612(m, q, 4)
	a = m.M
	b = m.StepsLeft
	E = aj
	goto G
n:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	F = am
	V = j
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	if an == d {
		goto a
	}
	W = V - 1
	if W != 0 {
		F = F + 4
		V = W
		goto H
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j + 1
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ao+j<<2))) = d
	goto a
q:
	m.StepsLeft = b - 1
	aq = Fn2612(m, s, k)
	a = m.M
	b = m.StepsLeft
	J = aq
	goto s
u:
	aa = K << 2
	if aa != 0 {
		goto I
	}
J:
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = au
	goto v
I:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, u, at, aa)
	goto J
w:
	ab = n
	goto x
}
func Fn4743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, k, d, O, P, l, Q, n, R, c, S, T, o, p, U, e int32
	var q, V, W, X, r, Y, Z, aa, s, ab, ac, f, ad, ae, af, t int32
	var ag, u, ah, ai, aj, v, ak, al, am, w, an, ao, ap, x, y, z int32
	var aq, ar, as, A, at, au, av, B, aw, ax, g, ay, az, aA, C, aB int32
	var aC, aD, aE, aF, D, h, E, aG, i, F, aH, aI, aJ, G, aK, aL int32
	var aM, H, aN, aO, j, aP, aQ, aR, I, aS, J, aT, aU, aV, K, aW int32
	var aX, aY, L, aZ, a0, a1 int32
	var a2 int64
	N = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	k = *(*int32)(unsafe.Add(a, uint32(N)+88))
	d = int32(uint32(l3) >> 8)
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	l = int32(uint32(P)>>6) & 31
	if uint32(d) < uint32(l) {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = Q + (d-l)<<3
b:
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	c = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	o = *(*int32)(unsafe.Add(a, uint32(T)+4))
	switch l1 - 3 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
e:
	m.StepsLeft = b
	return
a:
	n = l2 + d<<3 + 16
	goto b
d:
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(c+16))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+274)))
	if x == 65535 {
		goto f
	}
	E = x
g:
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+273)) = uint8(aG)
	i = l0 + 16
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if F == aH {
		goto h
	}
	G = F
i:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aL = 51
	*(*uint8)(unsafe.Add(a, uint32(G+aK))) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = aM + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H
	j = H
j:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aP == j {
		goto k
	}
	I = j
l:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(I+aS))) = uint8(J)
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aT + J
m:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aV + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, E)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if K == aW {
		goto n
	}
	L = K
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(L+aZ))) = uint8(base.B2i32(o == k))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a0 + 1
p:
	m.StepsLeft = b - 1
	Fn4707(m, l0, a2, 0)
	a = m.M
	b = m.StepsLeft
	goto e
c:
	p = 16
	U = *(*int32)(unsafe.Add(a, uint32(c+p)))
	e = l0 + p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == V {
		goto q
	}
	r = q
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = 53
	*(*uint8)(unsafe.Add(a, uint32(r+Y))) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = aa + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	f = s
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ad == f {
		goto t
	}
	t = f
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(t+ag))) = uint8(u)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah + u
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aj + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(c), 5)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v == ak {
		goto w
	}
	w = v
x:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(w+an))) = uint8(base.B2i32(o == k))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ao + 1
y:
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(U), 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
z:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = ac
	goto s
q:
	m.StepsLeft = b - 1
	W = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = X
	goto r
A:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ai)
	goto v
t:
	m.StepsLeft = b - 1
	ae = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = af
	goto u
B:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ap)
	goto y
w:
	m.StepsLeft = b - 1
	al = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = am
	goto x
f:
	y = l0 + 16
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z == aq {
		goto C
	}
	A = z
D:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = 101
	*(*uint8)(unsafe.Add(a, uint32(A+at))) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = av + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	g = B
E:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ay == g {
		goto F
	}
	C = g
G:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(C+aB))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aD + 1
H:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aF + D
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h + D
	m.StepsLeft = b - 1
	Fn4706(m, l0, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(c), 5)
	a = m.M
	b = m.StepsLeft
	E = h
	goto g
I:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = ax
	goto E
C:
	m.StepsLeft = b - 1
	ar = Fn1773(m, y, 1)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto I
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = as
	goto D
J:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto H
F:
	m.StepsLeft = b - 1
	az = Fn1773(m, y, 1)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto J
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = aA
	goto G
K:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = aO
	goto j
h:
	m.StepsLeft = b - 1
	aI = Fn11088(m, i, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		goto K
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = aJ
	goto i
L:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	goto m
k:
	m.StepsLeft = b - 1
	aQ = Fn11088(m, i, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		goto L
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = aR
	goto l
M:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a1)
	goto p
n:
	m.StepsLeft = b - 1
	aX = Fn11088(m, i, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		goto M
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = aY
	goto o
}
func Fn4885(m *base.Module, l0 int32, l1 int64, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, B, C, D, i, E, F, G, j, H, I, c, J, K, L int32
	var k, N, O, P, l, n, Q, R, S, o, T, U, V, p, W, X int32
	var d, Y, Z, aa, q, ab, ac, ad, ae, r, s, af, ag, ah, t, ai int32
	var aj, ak, u, al, am, e, an, ao, ap, v, aq, ar, as, at, w, x int32
	var au, av, aw, y, ax, ay, az, z, aA, aB, f, aC, aD, aE, A, aF int32
	var aG, aH, aI, aJ, aK int32
	if uint64(l1) <= 18446743536838639615 {
		goto b
	}
	switch base.I32_wrap_i64(int64(uint64(l1)>>32))&15 - 8 {
	case 0:
		goto c
	default:
	case 5:
		goto d
	case 6:
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aK + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
f:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aJ)
	goto a
b:
	g = l0 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == B {
		goto g
	}
	i = h
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = 10
	*(*uint8)(unsafe.Add(a, uint32(i+E))) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = G + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	c = j
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J == c {
		goto j
	}
	k = c
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(k+N))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = P + 1
	goto a
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = I
	goto i
g:
	m.StepsLeft = b - 1
	C = Fn11088(m, g, 1, 64)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = D
	goto h
j:
	m.StepsLeft = b - 1
	K = Fn11088(m, g, 1, 64)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = L
	goto k
d:
	w = l0 + 16
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x == au {
		goto m
	}
	y = x
n:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = 9
	*(*uint8)(unsafe.Add(a, uint32(y+ax))) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = az + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	f = z
o:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aC == f {
		goto p
	}
	A = f
q:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(A+aF))) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH + 1
	goto a
c:
	r = l0 + 16
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == af {
		goto r
	}
	t = s
s:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = 6
	*(*uint8)(unsafe.Add(a, uint32(t+ai))) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = ak + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	e = u
t:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if an == e {
		goto u
	}
	v = e
v:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(v+aq))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + 1
	goto a
e:
	l = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == Q {
		goto w
	}
	o = n
x:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = 7
	*(*uint8)(unsafe.Add(a, uint32(o+T))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = V + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	d = p
y:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y == d {
		goto z
	}
	q = d
A:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(q+ab))) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ad + 1
	goto a
B:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = X
	goto y
w:
	m.StepsLeft = b - 1
	R = Fn11088(m, l, 1, 64)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = S
	goto x
C:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ae)
	goto a
z:
	m.StepsLeft = b - 1
	Z = Fn11088(m, l, 1, 64)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = aa
	goto A
D:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = am
	goto t
r:
	m.StepsLeft = b - 1
	ag = Fn11088(m, r, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto D
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = ah
	goto s
E:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(at)
	goto a
u:
	m.StepsLeft = b - 1
	ao = Fn11088(m, r, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = ap
	goto v
F:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = aB
	goto o
m:
	m.StepsLeft = b - 1
	av = Fn11088(m, w, 1, 64)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = aw
	goto n
G:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aI)
	goto a
p:
	m.StepsLeft = b - 1
	aD = Fn11088(m, w, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto G
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = aE
	goto q
}
func Fn5022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, d, ae, af, ag, f, o, ah, y, ai, z, p, aj, ak, A, B int32
	var al, am, C, an, D, E, ao, ap, g, aq, ar, i, as, q, at, F int32
	var j, au, e, k, G, h, av, aw, ax, H, ay, az, aA, I, J, r int32
	var K, aB, aC, s, aD, L, aE, N, aF, aG, aH, O, P, aI, aJ, Q int32
	var aK, aL, t, aM, R, aN, S, aO, u, aP, c, aQ, aR, T, U, aS int32
	var aT, v, V, aU, aV, W, aW, X, Y, w, l, aX, aY, Z, x, aa int32
	var aZ, ab, a0, n, a1, a2 int32
	var a3, a4, ac, a5, a6, a7 int64
	ad = m.G0
	d = ad - 32
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	if f == 0 {
		goto a
	}
	o = f & -1048576
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if ah != 0 {
		goto a
	}
	y = o - -64
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+int32(uint32(f)>>6)&16380-256)))))
	z = int32(uint32(f) >> 3)
	if int32(uint32(ai)>>(uint(z)%32))&1 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+32))
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+8))))
	if aj != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if an == 1 {
		goto a
	}
	D = 1
	E = z&131071 + D
	ao = 0
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+int32(uint32(E)>>3)&32764-256)))))
	if int32(uint32(ap)>>(uint(E)%32))&D == ao {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, f)
	a = m.M
	b = m.StepsLeft
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	i = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = *(*int32)(unsafe.Add(a, uint32(i)+792))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(i)+792)) = as + q
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = i
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = at
	F = 16
	j = d + F
	au = m.G0
	e = au - F
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	switch k & 7 {
	case 0:
		goto i
	default:
		s = q
	case 4:
		goto j
	}
e:
	m.G0 = e + 16
	if s != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = g
	aa = 0
	if g != 0 {
		goto l
	}
	ab = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ab
	if x == 0 {
		n = aa
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+792))
	*(*int32)(unsafe.Add(a, uint32(x)+792)) = a0 - 1
	n = aa
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	m.G0 = d + 32
	m.StepsLeft = b
	return n
h:
	ak = *(*int32)(unsafe.Add(a, uint32(p)+4))
	A = 7
	B = f & A
	if B == A {
		goto n
	}
	C = B
o:
	m.StepsLeft = b - 1
	Fn3508(m, ak, f&-8, C)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[11])))
	C = am
	goto o
j:
	G = 4
	h = k ^ G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	av = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e + G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1 + 28
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aw != -1 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if H == ay {
		r = h
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if az != 1 {
		goto q
	}
	I = h
r:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	m.StepsLeft = b - 1
	J = Fn6029(m, l1, e+12)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		r = J
		goto c
	}
	K = 0
s:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	s = K
	goto e
i:
	m.StepsLeft = b - 1
	Fn3402(m, l1, k)
	a = m.M
	b = m.StepsLeft
	s = q
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = r | 4
	K = 1
	goto s
p:
	m.StepsLeft = b - 1
	Fn3403(m, l1, h)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = ax
	goto c
q:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	I = aA
	goto r
k:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1 + 12
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aE
	N = d + 28
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	O = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	if O == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if P == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aI = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, N, j, l4)
	a = m.M
	b = m.StepsLeft
	Q = aI
t:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	t = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = g
	if g != 0 {
		goto u
	}
	R = 0
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = R
	if t != 0 {
		goto w
	}
x:
	S = 0
	if Q == S {
		n = S
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	u = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = m.G0
	c = aP - 48
	m.G0 = c
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+24)))
	if aQ == 0 {
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+16))
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c + 8 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25358768
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a4
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR
	T = base.I32_wrap_i64(ac)
	if T&128 != 0 {
		goto z
	}
	v = T
A:
	if v&256 != 0 {
		goto B
	}
	W = v
C:
	if W&64 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aW = Fn1079(m, u, l1, c+40)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		goto g
	}
	l = 0
d:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	Z = l
D:
	m.G0 = c + 48
	n = Z
	goto b
f:
	m.StepsLeft = b - 1
	aJ = Fn7007(m, l1, N, j, l4)
	a = m.M
	b = m.StepsLeft
	Q = aJ
	goto t
u:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = aM
	goto v
w:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+792))
	*(*int32)(unsafe.Add(a, uint32(t)+792)) = aN - 1
	goto x
y:
	Z = 1
	goto D
z:
	U = 0
	m.StepsLeft = b - 1
	aS = Fn6436(m, u, l1, c+28)
	a = m.M
	b = m.StepsLeft
	if aS == U {
		l = U
		goto d
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	v = aT
	goto A
g:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+25)) = X
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+24)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = X
	w = c + 24
	a5 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = a7
	l = Y
	goto d
B:
	V = 0
	m.StepsLeft = b - 1
	aU = Fn6436(m, u, l1, c+32)
	a = m.M
	b = m.StepsLeft
	if aU == V {
		l = V
		goto d
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	W = aV
	goto C
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ab = aZ
	goto m
}
func Fn5058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, c, ar, J, as, K, at, L, N, au, O, av, v, aw, w, ax int32
	var P, Q, R, ay, i, az, aA, aB, aC, S, aD, aE, aF, aG, d, j int32
	var T, U, aH, q, x, V, y, aI, g, z, W, X, aJ, A, aK, Y int32
	var aL, B, aM, Z, aa, aN, k, aO, aP, aQ, aR, ab, aS, aT, aU, aV int32
	var aW, aX, C, D, aY, r, aZ, f, E, a0, a1, a2, a3, a4, ac, l int32
	var ad, a5, a6, ae, af, ag, a7, ah, a8, a9, ba, ai, aj, ak, s, bb int32
	var n, bc, h, e, t, bd, F, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, G, H, bo, o, bp, bq, br, al, am, bs, bt, bu, an, ao, bv int32
	var bw, I, bx, by, bz, ap, bA, bB, bC, p, bD int32
	var u int64
	aq = m.G0
	c = aq - 48
	m.G0 = c
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	J = ar + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = J
	as = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	K = base.B2i32(uint32(as) <= uint32(J))
	if K == 0 {
		goto n
	}
o:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if L != 0 {
		goto p
	}
q:
	v = 1
g:
	if K == 0 {
		goto r
	}
s:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1304)))
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+1304)) = uint8(P)
	Q = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, Q, P)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(R < 2)|base.B2i32(R == 3) == 0 {
		goto t
	}
u:
	*(*uint8)(unsafe.Add(a, uint32(w)+1304)) = uint8(ax)
	p = Q
d:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bD - 1
	m.G0 = c + 48
	m.StepsLeft = b
	return p
h:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25436380
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if az == 0 {
		goto v
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	m.StepsLeft = b - 1
	S = m.T0[aC].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, i, l0, l1, l2, 2, 1, c+17)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(S)
	if S != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if aD&1 != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 1 < aE {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aF == 2 {
		goto w
	}
	aG = m.G0
	d = aG - 32
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = j & 7
	if T == 0 {
		goto x
	}
	U = 1
	if j&U != 0 {
		u = base.I64_extend_i32_u(int32(uint32(j)>>(uint(U)%32))) | -541165879296
		goto e
	}
	if T != 4 {
		u = -523986010112
		goto e
	}
	u = base.I64_extend_i32_u(j&-8) | -485331304448
e:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aH
	m.StepsLeft = b - 1
	q = Fn6046(m, l0, d+8)
	a = m.M
	b = m.StepsLeft
	x = 0
	if q == x {
		k = x
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if V&16 == 0 {
		goto y
	}
	g = q
	z = V
z:
	W = g + 8
	X = z & 64
	if z&1024 != 0 {
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if X != 0 {
		goto B
	}
	B = aL
C:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B + aM<<1
	Z = d + 28
	m.StepsLeft = b - 1
	Fn6418(m, Z, l0, d+20)
	a = m.M
	b = m.StepsLeft
	aa = Z
D:
	aN = *(*int32)(unsafe.Add(a, uint32(aa)))
	k = aN
i:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	m.G0 = d + 32
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	Fn11038(m, l0, 125, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
a:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aQ == 0 {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ab&7 != 4 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ab&-8)+4))
	if aS != -3 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+64))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 12
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	if C == 0 {
		goto F
	}
	al = C
G:
	am = c + 44
	bs = *(*int32)(unsafe.Add(a, uint32(al)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	an = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	if an == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ao == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	bv = m.T0[ao].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, am, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	I = bv
k:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	by = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	p = I
	goto d
n:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(at) < uint32(c) {
		goto h
	}
	goto o
p:
	N = 2
	au = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	O = *(*int32)(unsafe.Add(a, uint32(au)+568))
	if O == 0 {
		v = N
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(L)+296))
	if av != O {
		v = N
		goto g
	}
	goto q
r:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+92+v<<2)))
	if uint32(aw) < uint32(c) {
		goto h
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto u
v:
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aA)
	goto a
w:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
x:
	u = base.I64_extend_i32_u(j) | -489626271744
	goto e
y:
	m.StepsLeft = b - 1
	y = Fn5955(m, q, l0)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		k = x
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	g = y
	z = aI
	goto z
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if X != 0 {
		goto H
	}
	A = aJ
I:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A + aK
	Y = d + 28
	m.StepsLeft = b - 1
	Fn6424(m, Y, l0, d+20)
	a = m.M
	b = m.StepsLeft
	aa = Y
	goto D
H:
	A = W
	goto I
B:
	B = W
	goto C
E:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if aR != 1 {
		p = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	p = 1
	goto d
f:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(ap)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	m.StepsLeft = b - 1
	bC = m.T0[bB].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, ap, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	p = bC
	goto d
F:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	aY = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	r = c + 20
	aZ = m.G0
	f = aZ - 16
	m.G0 = f
	E = *(*int32)(unsafe.Add(a, _consts[55]))
	if E == D {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+56)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if E != a3 {
		goto l
	}
	m.StepsLeft = b - 1
	a4 = Fn5435(m, l0, r)
	a = m.M
	b = m.StepsLeft
	s = a4
J:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	if s == 0 {
		I = D
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	n = bb + 12
	bc = m.G0
	h = bc - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	if e == 0 {
		goto c
	}
	t = e & -1048576
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if bd != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)+32))
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)+8))))
	if be == 0 {
		goto c
	}
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(bf)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if bg == 1 {
		goto K
	}
L:
	bl = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, bl, e, bn)
	a = m.M
	b = m.StepsLeft
c:
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(G&-1048576)))
	if H == 0 {
		goto m
	}
	if e != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	m.StepsLeft = b - 1
	Fn1422(m, H, H+128, h+8, 20)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = h + 16
	br = *(*int32)(unsafe.Add(a, uint32(c)+44))
	al = br
	goto G
O:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if ac == 45 {
		goto P
	}
	l = ac
Q:
	if base.B2i32(28 <= uint32(l))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(l)%32))&1 == 0) != 0 {
		goto O
	}
	ad = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a6 = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[56])))
	m.StepsLeft = b - 1
	ae = Fn5881(m, l0, 25377512, a5, E, a6, ad)
	a = m.M
	b = m.StepsLeft
	af = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ae
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ag
	if ae != 0 {
		goto R
	}
	ai = ad
	aj = ag
	ak = af
S:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	s = ai
	goto J
P:
	l = 2
	goto Q
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = 0
	m.StepsLeft = b - 1
	a8 = Fn1633(m, l0, l, base.B2i32(a7 != ah), f+12, ah)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = a8
	aj = ba
	ak = a9
	goto S
K:
	bh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+68))
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj+172)))
	if bi != bk {
		goto c
	}
	goto L
m:
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if bp != 1 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)+156))
	if n == bq {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1413(m, o+128, h+12)
	a = m.M
	b = m.StepsLeft
	goto b
M:
	bo = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if bo != 0 {
		goto b
	}
	goto N
T:
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = 0
	goto b
j:
	m.StepsLeft = b - 1
	bw = Fn7000(m, l0, am, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	I = bw
	goto k
}
func Fn5069(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, c, b, u, v, w, x, y, i, j, e, z, A, B, C, D int32
	var E, f, F, G, H, I, k, J, K, L, N, l, g, O, P, n int32
	var o, Q, R int32
	var p, S, q, T, U, r, V, W, s, X, Y, t, Z int64
	_ = w
	h = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = d - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1+12, 8469182)
	a = m.M
	d = m.StepsLeft
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if x == h {
		goto g
	}
	i = h
	j = h
h:
	e = l1 + 16
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(p) < 18446743571198377984 {
		goto a
	}
	m.StepsLeft = d - 1
	z = Fn3523(m, l0, l1, base.I32_wrap_i64(p))
	a = m.M
	d = m.StepsLeft
	if z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8424426
	S = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if B == 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	T = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if q == T {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = q
a:
	if i != 0 {
		goto i
	}
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(E+5))))
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8525974
	U = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if G == 0 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+24))
	V = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if r == V {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = r
d:
	if f == 1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if I&48 != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if J != 25437567 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if K&1 != 0 {
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8525974
	W = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if N == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	X = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if s == X {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = s
c:
	if f == 2 {
		goto b
	}
	l = f - 2
	g = l1 + 40
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8525974
	Y = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if P == 0 {
		goto f
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if t == Z {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = t
f:
	n = l - 1
	if n != 0 {
		l = n
		g = g + 8
		goto k
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+120))
	m.StepsLeft = d - 1
	m.T0[R].(func(*base.Module, int32, int32, int32))(m, o, l0, l1)
	a = m.M
	d = m.StepsLeft
	m.G0 = b - -64
	m.StepsLeft = d
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	i = l0
	j = y
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = j
	goto j
}
func Fn5169(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Y, b, i, Z, aa, ab, k, ac, s, e, t, d, p, ad, u, ae int32
	var af, v, ag, ah, w, ai, x, aj, ak, al, y, o, f, am, an, ao int32
	var z, q, A, B, C, ap, aq, ar, D, as, at, g, E, j, au, av int32
	var aw, ax, F, ay, G, az, aA, aB, H, aC, aD, aE, I, J, K, L int32
	var N, aF, aG, r, O, aH, aI, aJ, aK, l, aL, P, aM, Q, aN, aO int32
	var aP, h, aQ, R, S, T, aR, n, aS, aT, U, V, W, X, aU, aV int32
	Y = m.G0
	b = Y - 128
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + 24
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(aa) < 17 {
		n = i
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25954168
	ab = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 343597383688
	k = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 | 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ac&16 == 0 {
		goto i
	}
	e = i
j:
	t = 0
	d = 16
	p = b + 4
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad != 1 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u&1024 != 0 {
		goto k
	}
	m.StepsLeft = c - 1
	ak = Fn5134(m, b)
	a = m.M
	c = m.StepsLeft
	if ak != 0 {
		goto e
	}
	g = 0
a:
	if g == 0 {
		goto b
	}
	E = b + 4
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == 1 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aC-j) <= 2 {
		goto m
	}
	I = j
n:
	J = I + 3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	if uint32(J) < uint32(j) {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K != 0 {
		goto p
	}
	L = 2
q:
	N = j<<1 + L
	aF = 46
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(N))) = 3014702
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = aG
r:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if O == r {
		goto s
	}
	if 1073741823 <= uint32(r-O) {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN == 1 {
		goto u
	}
	m.StepsLeft = c - 1
	aP = Fn5138(m, b, Q, 0)
	a = m.M
	c = m.StepsLeft
	h = aP
f:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	if h == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch aQ - 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		n = h
	}
c:
	m.StepsLeft = c - 1
	aS = Fn5450(m, l0, n, 34)
	a = m.M
	c = m.StepsLeft
	X = aS
x:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	m.G0 = b + 128
	m.StepsLeft = c
	return X
b:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch aT - 1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
d:
	X = 0
	goto x
o:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = c - 1
	s = Fn5955(m, i, l0)
	a = m.M
	c = m.StepsLeft
	if s == 0 {
		goto b
	}
	e = s
	goto j
e:
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y&64 != 0 {
		goto A
	}
	o = al
B:
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if y&1024 != 0 {
		goto C
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(ap) < uint32(d+f) {
		goto D
	}
	D = f
E:
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, as+D<<1, o+0, int32(32))
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at + d
	g = 1
	goto a
k:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(af) < uint32(v+d) {
		goto F
	}
	w = v
G:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u&64 != 0 {
		goto H
	}
	x = ae
I:
	base.MemoryCopy(m, ai+w, x+t, d)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj + d
	g = 1
	goto a
F:
	m.StepsLeft = c - 1
	ag = Fn1105(m, p, d)
	a = m.M
	c = m.StepsLeft
	if ag != 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
		w = ah
		goto G
	}
	g = 0
	goto a
H:
	x = e + 8
	goto I
A:
	o = e + 8
	goto B
J:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
C:
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(am-f) < uint32(d) {
		goto K
	}
	z = f
L:
	q = z + d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if uint32(q) < uint32(f) {
		goto J
	}
	if o != 0 {
		goto M
	}
	A = 1
N:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B != 0 {
		goto O
	}
	C = 2
P:
	m.StepsLeft = c - 1
	Fn315(m, A, d, f<<1+C, q-f)
	a = m.M
	c = m.StepsLeft
	g = 1
	goto a
K:
	m.StepsLeft = c - 1
	an = Fn1106(m, p, d)
	a = m.M
	c = m.StepsLeft
	if an != 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
		z = ao
		goto L
	}
	g = 0
	goto a
M:
	A = o + t
	goto N
O:
	C = B
	goto P
D:
	m.StepsLeft = c - 1
	aq = Fn1106(m, p, d)
	a = m.M
	c = m.StepsLeft
	if aq != 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
		D = ar
		goto E
	}
	g = 0
	goto a
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(av) < uint32(j+3) {
		goto Q
	}
	F = j
R:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = F + ay
	az = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	*(*uint8)(unsafe.Add(a, uint32(G)+2)) = uint8(az)
	aA = int32(*(*uint16)(unsafe.Add(a, _consts[58])))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = aB + 3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	r = H
	goto r
Q:
	m.StepsLeft = c - 1
	aw = Fn1105(m, E, 3)
	a = m.M
	c = m.StepsLeft
	if aw == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = ax
	goto R
m:
	m.StepsLeft = c - 1
	aD = Fn1106(m, E, 3)
	a = m.M
	c = m.StepsLeft
	if aD == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = aE
	goto n
p:
	L = K
	goto q
s:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[23])))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+448))
	h = aK
	goto f
t:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+160))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l)+160)) = aL + P
	m.StepsLeft = c - 1
	Fn11038(m, l, 129, 0, P)
	a = m.M
	c = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(l)+160))
	*(*int32)(unsafe.Add(a, uint32(l)+160)) = aM - 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto b
u:
	m.StepsLeft = c - 1
	aO = Fn5137(m, b, Q, 0)
	a = m.M
	c = m.StepsLeft
	h = aO
	goto f
g:
	m.StepsLeft = c - 1
	Fn1062(m, T)
	a = m.M
	c = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	n = aR
	goto c
w:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == S {
		n = h
		goto c
	}
	T = S
	goto g
v:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k != R {
		T = R
		goto g
	}
	n = h
	goto c
h:
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
	goto d
z:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if V == k {
		goto d
	}
	W = V
	goto h
y:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if U != k {
		W = U
		goto h
	}
	goto d
	goto d
}
func Fn5312(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, x, c, d, P, o, g, p, Q, h, i, R, s, q, S, j int32
	var k, y, T, U, V, W, X, z, Y, Z, l, t, A, aa, ab, ac int32
	var ad, B, e, u, ae, af, ag, v, ah, C, ai, aj, D, E, r, n int32
	var f, ak, F, G, al, H, am, I, J, K, an, w, ao, ap, aq int32
	var L, ar, N int64
	_, _, _, _ = ac, ag, am, aq
	O = m.G0
	x = 32
	c = O - x
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if d != 0 {
		goto d
	}
	o = 0
e:
	g = d + o<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	p = g + o*28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	if d == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1 < uint32(Q) {
		s = d
		q = g
		goto b
	}
	h = o<<2 + d + 28
	i = d + 4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(h) {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(R) < 2 {
		h = h + 28
		i = i + 4
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	s = i
	q = h
b:
	S = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	if q != p {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if F == 0 {
		goto k
	}
	J = F << 2
	if 12 <= uint32(J) {
		goto l
	}
	w = 4
m:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if int32(uint32(w)>>(uint(32-ap)%32)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aq = Fn5309(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
a:
	m.StepsLeft = b - 1
	Fn5313(m, c+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	o = int32(1) << (uint(x-P) % 32)
	goto e
f:
	s = 0
	q = g
	goto b
i:
	j = s
	k = q
	y = p
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if T != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Y = Fn5311(m, k+4, l1, 0)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		D = j
		E = k
		r = y
		goto q
	}
r:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Z&1 != 0 {
		goto s
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(u == e+20)|base.B2i32(u == B) != 0 {
		v = e
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ae)+48)), base.Ui32(af<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	v = e
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah - C
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(C)
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = ai
	E = v
	r = aj
q:
	n = D + 4
	f = E + 28
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	if uint32(r) <= uint32(f) {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ak) < 2 {
		n = n + 4
		f = f + 28
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	if f != r {
		j = n
		k = f
		y = r
		goto n
	}
	goto j
o:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, l1, k, 8453006)
	a = m.M
	b = m.StepsLeft
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(z)
	if X == z {
		goto r
	}
	goto p
s:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l)+8))
	A = 0
	if base.B2i32(t == l+20)|base.B2i32(t == A) == A {
		goto v
	}
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ad + 1
	v = l
	goto c
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ac = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aa)+48)), base.Ui32(ab<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto w
k:
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G != 0 {
		goto x
	}
	N = L
y:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N&-256 + 286
	goto a
x:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = 32
	am = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(al)+48)), base.Ui32(H<<(uint(H-base.I32_wrap_i64(L)&255)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	N = ar
	goto y
l:
	K = 1
	an = base.I32_div_u_s(J|2, int32(3))
	w = K << (uint(0-base.I32_clz(an-K)) % 32)
	goto m
}
func Fn5385(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, c, az, O, aA, f, P, d, l, aB, u, Q, R, aC, S, T int32
	var aD, v, aE, n, U, w, V, W, aF, aG, X, aH, aI, aJ, aK, h int32
	var aL, x, Y, Z, aM, aa, aN, y, ab, ac, aO, aP, ad, ae, aQ, r int32
	var z, af, aR, A, aS, i, aT, e, o, aU, B, ag, ah, aV, ai, aj int32
	var aW, C, aX, p, ak, D, al, am, aY, aZ, an, a0, a1, a2, a3, j int32
	var a4, E, ao, ap, a5, aq, a6, F, ar, as, a7, a8, at, au, a9, s int32
	var G, av, ba, H, bb, k, aw, bc, I, ax, J, bd, be, t, K, g int32
	var bf, bg int32
	var L, bh, q, N int64
	ay = m.G0
	c = ay - 48
	m.G0 = c
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	az = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	O = c + 40
	if L&-4294967296 == -498216206336 {
		goto k
	}
	q = L
l:
	N = q & -4294967296
	if N != -515396075520 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1313)))
	if base.I32_wrap_i64(q) != 0 {
		goto n
	}
	if P != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	bb = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	k = bb
f:
	if k == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	aw = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(aw))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aw
	g = k
a:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	m.G0 = c + 48
	m.StepsLeft = b
	return g
k:
	m.StepsLeft = b - 1
	aA = Fn6869(m, l0, 4, O)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		bh = *(*int64)(unsafe.Add(a, uint32(c)+40))
		q = bh
		goto l
	}
	g = 0
	goto a
q:
	t = 0
	m.StepsLeft = b - 1
	K = Fn6416(m, l0, t, O, 25355324)
	a = m.M
	b = m.StepsLeft
	if K == t {
		g = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8415078
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	g = t
	goto a
r:
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(q)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 24
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bc
	m.StepsLeft = b - 1
	I = Fn5386(m, l0, c+28)
	a = m.M
	b = m.StepsLeft
	if I&1 != 0 {
		J = 0
		goto h
	}
	if I != 0 {
		J = I
		goto h
	}
	ax = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 698, ax, 1)
	a = m.M
	b = m.StepsLeft
	J = ax
h:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	g = J
	goto a
m:
	if N == -489626271744 {
		goto r
	}
	if N != -493921239040 {
		goto q
	}
	g = base.I32_wrap_i64(q)
	goto a
n:
	if P != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	aS = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	i = aS
g:
	if i == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	aT = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(aT))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 4294967297
	g = i
	goto a
s:
	d = f + 1424
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = u + 24
	if uint32(Q) <= uint32(aB) {
		goto u
	}
	v = 1
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	U = Fn3680(m, n)
	a = m.M
	b = m.StepsLeft
	if U == 99 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if aH != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, aI+832, U)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, _consts[59]))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aE+aJ))))
	if aK != 1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = x + 8
	Z = x + 24
	if uint32(Z) <= uint32(aL) {
		goto w
	}
	m.StepsLeft = b - 1
	aN = Fn3680(m, h)
	a = m.M
	b = m.StepsLeft
	if aN != 99 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = y + 8
	ac = y + 24
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(aO) < uint32(ac) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	*(*int32)(unsafe.Add(a, uint32(y))) = v | d
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = aP + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad
	if ad != 200 {
		r = ab
		goto c
	}
	ae = ab
x:
	z = h
	af = ae
y:
	aR = *(*int32)(unsafe.Add(a, uint32(z)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = d
	A = af
i:
	i = A
	goto g
u:
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	R = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = d | R
	aC = *(*int32)(unsafe.Add(a, uint32(f)+1440))
	S = aC + R
	*(*int32)(unsafe.Add(a, uint32(f)+1440)) = S
	T = u + 8
	if S != 200 {
		i = T
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+1432)) = aD
	*(*int32)(unsafe.Add(a, uint32(l)+156)) = d
	i = T
	goto g
c:
	A = r
	goto i
v:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	V = w + 8
	W = w + 24
	aF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(aF) < uint32(W) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	*(*int32)(unsafe.Add(a, uint32(w))) = v | d
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = aG + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	if X != 200 {
		r = V
		goto c
	}
	z = n
	af = V
	goto y
z:
	A = 0
	goto i
b:
	m.StepsLeft = b - 1
	aQ = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	r = aQ
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	*(*int32)(unsafe.Add(a, uint32(x))) = v | d
	aM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = aM + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aa
	if aa == 200 {
		ae = Y
		goto x
	}
	r = Y
	goto c
t:
	g = 0
	goto a
o:
	e = f + 1424
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = B + 24
	if uint32(ag) <= uint32(aU) {
		goto A
	}
	C = 1
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	ak = Fn3680(m, p)
	a = m.M
	b = m.StepsLeft
	if ak == 99 {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if a0 != 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, a1+832, ak)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, _consts[59]))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+a2))))
	if a3 != 1 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = E + 8
	ap = E + 24
	if uint32(ap) <= uint32(a4) {
		goto C
	}
	m.StepsLeft = b - 1
	a6 = Fn3680(m, j)
	a = m.M
	b = m.StepsLeft
	if a6 != 99 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = F + 8
	as = F + 24
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(a7) < uint32(as) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	*(*int32)(unsafe.Add(a, uint32(F))) = C | e
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = at
	if at != 200 {
		s = ar
		goto e
	}
	au = ar
D:
	G = j
	av = au
E:
	ba = *(*int32)(unsafe.Add(a, uint32(G)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(G)+156)) = e
	H = av
j:
	k = H
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = e | ah
	aV = *(*int32)(unsafe.Add(a, uint32(f)+1440))
	ai = aV + ah
	*(*int32)(unsafe.Add(a, uint32(f)+1440)) = ai
	aj = B + 8
	if ai != 200 {
		k = aj
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+1432)) = aW
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = e
	k = aj
	goto f
e:
	H = s
	goto j
B:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	al = D + 8
	am = D + 24
	aY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(aY) < uint32(am) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	*(*int32)(unsafe.Add(a, uint32(D))) = C | e
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = an
	if an != 200 {
		s = al
		goto e
	}
	G = p
	av = al
	goto E
F:
	H = 0
	goto j
d:
	m.StepsLeft = b - 1
	a9 = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	s = a9
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	*(*int32)(unsafe.Add(a, uint32(E))) = C | e
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aq
	if aq == 200 {
		au = ao
		goto D
	}
	s = ao
	goto e
p:
	g = 0
	goto a
}
func Fn5437(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, aM, Y, Z, aN, aO, q, r, aP, aa, aQ, aR, aS, ab, ac, ad int32
	var ae, D, h, aT, aU, aV, aW, af, s, E, i, aX, aY, ag, F, aZ int32
	var a0, G, H, ah, e, a1, ai, aj, a2, a3, t, u, a4, ak, a5, a6 int32
	var a7, al, am, an, ao, I, j, a8, a9, ba, bb, ap, v, J, k, bc int32
	var bd, aq, K, be, bf, L, N, ar, f, bg, as, at, bh, bi, w, x int32
	var bj, au, bk, bl, bm, av, aw, ax, ay, O, l, bn, bo, bp, bq, az int32
	var y, P, n, br, bs, aA, Q, bt, bu, R, S, aB, z, g, bv, aC int32
	var aD, bw, bx, A, B, by, aE, bz, bA, bB, aF, aG, aH, aI, T, o int32
	var bC, bD, bE, bF, aJ, C, U, p, bG, bH, aK, V, bI, bJ, W, X int32
	var aL, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = 1023
	Z = int32(uint32(aM)>>11) & Y
	if Z == Y {
		goto n
	}
	h = Z
o:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != aT {
		goto b
	}
	if h == 0 {
		c = d
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = h
	s = aU & 15
	E = aV + h<<4 - 8
	i = aW
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	aY = *(*int32)(unsafe.Add(a, uint32(i+s<<2)))
	if aX != aY {
		goto b
	}
	ag = 1
	if uint32(ag) < uint32(s) {
		G = i
		H = s - ag
		goto e
	}
	F = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aZ&16 == F {
		G = F
		H = F
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	G = a0
	H = 8
e:
	ah = af - 1
	if ah != 0 {
		af = ah
		s = H
		E = E - 16
		i = G
		goto p
	}
	c = d
a:
	m.StepsLeft = b
	return c
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = 1023
	aj = int32(uint32(a1)>>11) & ai
	if aj == ai {
		goto q
	}
	j = aj
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != a8 {
		goto c
	}
	if j == 0 {
		c = e
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = j
	v = a9 & 15
	J = ba + j<<4 - 8
	k = bb
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	bd = *(*int32)(unsafe.Add(a, uint32(k+v<<2)))
	if bc != bd {
		goto c
	}
	aq = 1
	if uint32(aq) < uint32(v) {
		L = k
		N = v - aq
		goto f
	}
	K = 0
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if be&16 == K {
		L = K
		N = K
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)+36))
	L = bf
	N = 8
f:
	ar = ap - 1
	if ar != 0 {
		ap = ar
		v = N
		J = J - 16
		k = L
		goto s
	}
	c = e
	goto a
n:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(aO+5))))
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r == 0 {
		D = q
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = aP&15 - 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aQ&8 != 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r+aa<<2)+44))
	ab = aS
u:
	ac = int32(uint32(ab) >> 8)
	if ac == 16777215 {
		D = q
		goto g
	}
	ad = ac + 1
	if uint32(q) < uint32(ad) {
		goto v
	}
	ae = q
w:
	D = ae
g:
	h = D
	goto o
t:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(r+aa<<1)+36)))
	ab = aR
	goto u
v:
	ae = ad
	goto w
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = 1023
	at = int32(uint32(bg)>>11) & as
	if at == as {
		goto x
	}
	l = at
y:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != bn {
		goto d
	}
	if l == 0 {
		c = f
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	az = l
	y = bo & 15
	P = bp + l<<4 - 8
	n = bq
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	bs = *(*int32)(unsafe.Add(a, uint32(n+y<<2)))
	if br != bs {
		goto d
	}
	aA = 1
	if uint32(aA) < uint32(y) {
		R = n
		S = y - aA
		goto h
	}
	Q = 0
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if bt&16 == Q {
		R = Q
		S = Q
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)+36))
	R = bu
	S = 8
h:
	aB = az - 1
	if aB != 0 {
		az = aB
		y = S
		P = P - 16
		n = R
		goto z
	}
	c = f
	goto a
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(a3+5))))
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if u == 0 {
		I = t
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = a4&15 - 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a5&8 != 0 {
		goto A
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u+ak<<2)+44))
	al = a7
B:
	am = int32(uint32(al) >> 8)
	if am == 16777215 {
		I = t
		goto i
	}
	an = am + 1
	if uint32(t) < uint32(an) {
		goto C
	}
	ao = t
D:
	I = ao
i:
	j = I
	goto r
A:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(u+ak<<1)+36)))
	al = a6
	goto B
C:
	ao = an
	goto D
d:
	z = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == z {
		c = z
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aC = 1023
	aD = int32(uint32(bv)>>11) & aC
	if aD == aC {
		goto E
	}
	o = aD
F:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != bC {
		c = z
		goto a
	}
	if o != 0 {
		goto G
	}
j:
	c = g
	goto a
x:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(bi+5))))
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if x == 0 {
		O = w
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	au = bj&15 - 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bk&8 != 0 {
		goto H
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x+au<<2)+44))
	av = bm
I:
	aw = int32(uint32(av) >> 8)
	if aw == 16777215 {
		O = w
		goto k
	}
	ax = aw + 1
	if uint32(w) < uint32(ax) {
		goto J
	}
	ay = w
K:
	O = ay
k:
	l = O
	goto y
H:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(x+au<<1)+36)))
	av = bl
	goto I
J:
	ay = ax
	goto K
E:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(bx+5))))
	B = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if B == 0 {
		T = A
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = by&15 - 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bz&8 != 0 {
		goto L
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B+aE<<2)+44))
	aF = bB
M:
	aG = int32(uint32(aF) >> 8)
	if aG == 16777215 {
		T = A
		goto l
	}
	aH = aG + 1
	if uint32(A) < uint32(aH) {
		goto N
	}
	aI = A
O:
	T = aI
l:
	o = T
	goto F
L:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(B+aE<<1)+36)))
	aF = bA
	goto M
N:
	aI = aH
	goto O
G:
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aJ = o
	C = bD & 15
	U = bE + o<<4 - 8
	p = bF
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	bH = *(*int32)(unsafe.Add(a, uint32(p+C<<2)))
	if bG != bH {
		c = z
		goto a
	}
	aK = 1
	if uint32(aK) < uint32(C) {
		W = p
		X = C - aK
		goto m
	}
	V = 0
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if bI&16 == V {
		W = V
		X = V
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+36))
	W = bJ
	X = 8
m:
	aL = aJ - 1
	if aL != 0 {
		aJ = aL
		C = X
		U = U - 16
		p = W
		goto P
	}
	goto j
	goto j
}
func Fn5533(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cY, l, cZ, c0, c1, b, c2, au, c3, c4, c5, av, R, aw, c6, ax int32
	var c7, ay, c8, Q, c9, az, aA, da, db, dc, e, aB, aC, aD, dd, de int32
	var df, dg, n, dh, aE, S, aF, di, aG, dj, aH, dk, o, dl, aI, aJ int32
	var dm, dn, do, dp, dq, aK, dr, ds, aL, T, dt, du, dv, dw, p, dx int32
	var aM, U, aN, dy, aO, dz, aP, dA, q, dB, aQ, aR, dC, dD, dE, dF int32
	var dG, aS, dH, dI, aT, V, dJ, dK, dL, dM, r, dN, aU, W, aV, dO int32
	var aW, dP, aX, dQ, s, dR, aY, aZ, dS, dT, dU, dV, dW, a0, dX, dY int32
	var a1, X, dZ, d0, d1, d2, t, d3, a2, Y, a3, d4, a4, d5, a5, d6 int32
	var u, d7, a6, a7, d8, d9, ea, eb, ec, a8, ed, ee, a9, Z, ef, eg int32
	var eh, ei, v, ej, ba, aa, bb, ek, bc, el, bd, em, w, en, be, bf int32
	var eo, ep, eq, er, es, bg, et, eu, bh, ab, ev, ew, ex, ey, x, ez int32
	var bi, ac, bj, eA, bk, eB, bl, eC, y, eD, bm, bn, eE, eF, eG, eH int32
	var eI, bo, eJ, eK, bp, ad, eL, eM, eN, eO, z, eP, bq, ae, br, eQ int32
	var bs, eR, bt, eS, A, eT, bu, bv, eU, eV, eW, eX, eY, bw, eZ, e0 int32
	var bx, af, e1, e2, e3, e4, B, e5, by, ag, bz, e6, bA, e7, bB, e8 int32
	var C, e9, bC, bD, fa, fb, fc, fd, fe, bE, ff, fg, bF, ah, fh, bG int32
	var fi, fj, fk, D, fl, bH, ai, bI, fm, bJ, fn, bK, E, aj, fo, bL int32
	var bM, bN, bO, bP, fp, fq, fr, f, bQ, fs, ft, fu, fv, fw, F, fx int32
	var bR, ak, bS, fy, bT, fz, bU, G, al, fA, bV, bW, bX, bY, bZ, fB int32
	var fC, fD, g, b0, fE, fF, fG, fH, fI, H, fJ, b1, am, b2, fK, b3 int32
	var fL, b4, I, an, fM, b5, b6, b7, b8, b9, fN, fO, fP, h, ca, fQ int32
	var fR, fS, fT, fU, J, fV, cb, ao, cc, fW, cd, fX, ce, K, ap, fY int32
	var cf, cg, ch, ci, cj, fZ, f0, f1, i, ck, f2, f3, f4, f5, f6, L int32
	var f7, cl, aq, cm, f8, cn, f9, co, N, ar, ga, cp, cq, cr, cs, ct int32
	var gb, gc, gd, j, cu, ge, gf, gg, gh, gi, O, gj, cv, as, cw, gk int32
	var cx, gl, cy, P, at, gm, cz, cA, cB, cC, cD, gn, gp, gq, k, d int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX int64
	cY = m.G0
	l = cY - 16
	m.G0 = l
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+56)))
	b = *(*int32)(unsafe.Add(a, uint32(c1)+92))
	if b == 0 {
		goto E
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	au = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[23])))
	c3 = *(*int32)(unsafe.Add(a, uint32(au)+376))
	c4 = *(*int32)(unsafe.Add(a, uint32(au)+588))
	m.StepsLeft = c - 1
	Fn6986(m, l+8, b, c4)
	a = m.M
	c = m.StepsLeft
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if c5 == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if av&8 == 0 {
		goto h
	}
	R = int32(uint32(av) >> 8)
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = int32(uint32(c6)>>6) & 31
	if uint32(R) < uint32(ax) {
		goto F
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = c7 + (R-ax)<<3
G:
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	Q = *(*int32)(unsafe.Add(a, uint32(c8)))
	if Q == 0 {
		goto h
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	az = *(*int32)(unsafe.Add(a, uint32(c9)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if base.B2i32(aA != 25515568)&base.B2i32(aA != 25515592) != 0 {
		goto h
	}
	da = *(*int32)(unsafe.Add(a, uint32(aw)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if db == dc {
		goto H
	}
h:
	d = 0
a:
	m.G0 = l + 16
	m.StepsLeft = c
	return d
E:
	d = 1
	goto a
H:
	e = 0
	cE = *(*int64)(unsafe.Add(a, uint32(Q+16)))
	if cE&8 == 0 {
		d = e
		goto a
	}
	aB = base.I32_wrap_i64(cE)
	aC = 0
	if base.B2i32(aB&16 == aC)|base.B2i32(aB&96 == aC) != 0 {
		d = e
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(Q+48)))
	if cF&-4294967296 == -489626271744 {
		goto I
	}
	aD = 0
J:
	if aD != c3 {
		d = e
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[23])))
	df = *(*int32)(unsafe.Add(a, uint32(de)+732))
	dg = m.G0
	n = dg - 16
	m.G0 = n
	m.StepsLeft = c - 1
	Fn6986(m, n+8, b, df)
	a = m.M
	c = m.StepsLeft
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if dh == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aE&8 == 0 {
		goto i
	}
	S = int32(uint32(aE) >> 8)
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	di = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aG = int32(uint32(di)>>6) & 31
	if uint32(S) < uint32(aG) {
		goto K
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aH = dj + (S-aG)<<3
L:
	dk = *(*int32)(unsafe.Add(a, uint32(aH)))
	o = *(*int32)(unsafe.Add(a, uint32(dk)))
	if o == 0 {
		goto i
	}
	dl = *(*int32)(unsafe.Add(a, uint32(o)))
	aI = *(*int32)(unsafe.Add(a, uint32(dl)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if base.B2i32(aJ != 25515568)&base.B2i32(aJ != 25515592) != 0 {
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aF)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	do = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if dn == do {
		goto M
	}
i:
	T = 0
q:
	m.G0 = n + 16
	if T == 0 {
		d = e
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[23])))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+776))
	dw = m.G0
	p = dw - 16
	m.G0 = p
	m.StepsLeft = c - 1
	Fn6986(m, p+8, b, dv)
	a = m.M
	c = m.StepsLeft
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if dx == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aM&8 == 0 {
		goto j
	}
	U = int32(uint32(aM) >> 8)
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	dy = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = int32(uint32(dy)>>6) & 31
	if uint32(U) < uint32(aO) {
		goto N
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aP = dz + (U-aO)<<3
O:
	dA = *(*int32)(unsafe.Add(a, uint32(aP)))
	q = *(*int32)(unsafe.Add(a, uint32(dA)))
	if q == 0 {
		goto j
	}
	dB = *(*int32)(unsafe.Add(a, uint32(q)))
	aQ = *(*int32)(unsafe.Add(a, uint32(dB)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if base.B2i32(aR != 25515568)&base.B2i32(aR != 25515592) != 0 {
		goto j
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aN)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if dD == dE {
		goto P
	}
j:
	V = 0
r:
	m.G0 = p + 16
	if V == 0 {
		d = e
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[23])))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+816))
	dM = m.G0
	r = dM - 16
	m.G0 = r
	m.StepsLeft = c - 1
	Fn6986(m, r+8, b, dL)
	a = m.M
	c = m.StepsLeft
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	if dN == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aU&8 == 0 {
		goto k
	}
	W = int32(uint32(aU) >> 8)
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	dO = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aW = int32(uint32(dO)>>6) & 31
	if uint32(W) < uint32(aW) {
		goto Q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = dP + (W-aW)<<3
R:
	dQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	s = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if s == 0 {
		goto k
	}
	dR = *(*int32)(unsafe.Add(a, uint32(s)))
	aY = *(*int32)(unsafe.Add(a, uint32(dR)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if base.B2i32(aZ != 25515568)&base.B2i32(aZ != 25515592) != 0 {
		goto k
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aV)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if dT == dU {
		goto S
	}
k:
	X = 0
s:
	m.G0 = r + 16
	if X == 0 {
		d = e
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[23])))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+1204))
	d2 = m.G0
	t = d2 - 16
	m.G0 = t
	m.StepsLeft = c - 1
	Fn6986(m, t+8, b, d1)
	a = m.M
	c = m.StepsLeft
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	if d3 == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if a2&8 == 0 {
		goto l
	}
	Y = int32(uint32(a2) >> 8)
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	d4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a4 = int32(uint32(d4)>>6) & 31
	if uint32(Y) < uint32(a4) {
		goto T
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a5 = d5 + (Y-a4)<<3
U:
	d6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	u = *(*int32)(unsafe.Add(a, uint32(d6)))
	if u == 0 {
		goto l
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(u)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d7)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if base.B2i32(a7 != 25515568)&base.B2i32(a7 != 25515592) != 0 {
		goto l
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a3)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if d9 == ea {
		goto V
	}
l:
	Z = 0
t:
	m.G0 = t + 16
	if Z == 0 {
		d = e
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[23])))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+1728))
	ei = m.G0
	v = ei - 16
	m.G0 = v
	m.StepsLeft = c - 1
	Fn6986(m, v+8, b, eh)
	a = m.M
	c = m.StepsLeft
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(v)+12)))
	if ej == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ba&8 == 0 {
		goto m
	}
	aa = int32(uint32(ba) >> 8)
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	ek = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = int32(uint32(ek)>>6) & 31
	if uint32(aa) < uint32(bc) {
		goto W
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = el + (aa-bc)<<3
X:
	em = *(*int32)(unsafe.Add(a, uint32(bd)))
	w = *(*int32)(unsafe.Add(a, uint32(em)))
	if w == 0 {
		goto m
	}
	en = *(*int32)(unsafe.Add(a, uint32(w)))
	be = *(*int32)(unsafe.Add(a, uint32(en)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if base.B2i32(bf != 25515568)&base.B2i32(bf != 25515592) != 0 {
		goto m
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bb)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if ep == eq {
		goto Y
	}
m:
	ab = 0
u:
	m.G0 = v + 16
	if ab == 0 {
		d = e
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[23])))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+1904))
	ey = m.G0
	x = ey - 16
	m.G0 = x
	m.StepsLeft = c - 1
	Fn6986(m, x+8, b, ex)
	a = m.M
	c = m.StepsLeft
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(x)+12)))
	if ez == 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bi&8 == 0 {
		goto n
	}
	ac = int32(uint32(bi) >> 8)
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	eA = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	bk = int32(uint32(eA)>>6) & 31
	if uint32(ac) < uint32(bk) {
		goto Z
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bl = eB + (ac-bk)<<3
aa:
	eC = *(*int32)(unsafe.Add(a, uint32(bl)))
	y = *(*int32)(unsafe.Add(a, uint32(eC)))
	if y == 0 {
		goto n
	}
	eD = *(*int32)(unsafe.Add(a, uint32(y)))
	bm = *(*int32)(unsafe.Add(a, uint32(eD)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if base.B2i32(bn != 25515568)&base.B2i32(bn != 25515592) != 0 {
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bj)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if eF == eG {
		goto ab
	}
n:
	ad = 0
v:
	m.G0 = x + 16
	if ad == 0 {
		d = e
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[23])))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+1908))
	eO = m.G0
	z = eO - 16
	m.G0 = z
	m.StepsLeft = c - 1
	Fn6986(m, z+8, b, eN)
	a = m.M
	c = m.StepsLeft
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+12)))
	if eP == 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if bq&8 == 0 {
		goto o
	}
	ae = int32(uint32(bq) >> 8)
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	eQ = *(*int32)(unsafe.Add(a, uint32(br)+4))
	bs = int32(uint32(eQ)>>6) & 31
	if uint32(ae) < uint32(bs) {
		goto ac
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bt = eR + (ae-bs)<<3
ad:
	eS = *(*int32)(unsafe.Add(a, uint32(bt)))
	A = *(*int32)(unsafe.Add(a, uint32(eS)))
	if A == 0 {
		goto o
	}
	eT = *(*int32)(unsafe.Add(a, uint32(A)))
	bu = *(*int32)(unsafe.Add(a, uint32(eT)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if base.B2i32(bv != 25515568)&base.B2i32(bv != 25515592) != 0 {
		goto o
	}
	eU = *(*int32)(unsafe.Add(a, uint32(br)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if eV == eW {
		goto ae
	}
o:
	af = 0
w:
	m.G0 = z + 16
	if af == 0 {
		d = e
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[23])))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+400))
	e4 = m.G0
	B = e4 - 16
	m.G0 = B
	m.StepsLeft = c - 1
	Fn6986(m, B+8, b, e3)
	a = m.M
	c = m.StepsLeft
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	if e5 == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if by&8 == 0 {
		goto p
	}
	ag = int32(uint32(by) >> 8)
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	e6 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	bA = int32(uint32(e6)>>6) & 31
	if uint32(ag) < uint32(bA) {
		goto af
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bB = e7 + (ag-bA)<<3
ag:
	e8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	C = *(*int32)(unsafe.Add(a, uint32(e8)))
	if C == 0 {
		goto p
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(C)))
	bC = *(*int32)(unsafe.Add(a, uint32(e9)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if base.B2i32(bD != 25515568)&base.B2i32(bD != 25515592) != 0 {
		goto p
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bz)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if fb == fc {
		goto ah
	}
p:
	ah = 0
x:
	m.G0 = B + 16
	if ah == 0 {
		d = e
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bG = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[23])))
	fi = *(*int32)(unsafe.Add(a, uint32(bG)+516))
	fj = *(*int32)(unsafe.Add(a, uint32(bG)+1540))
	fk = m.G0
	D = fk - 16
	m.G0 = D
	m.StepsLeft = c - 1
	Fn6986(m, D+8, b, fi)
	a = m.M
	c = m.StepsLeft
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(D)+12)))
	if fl == 0 {
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if bH&24 != 0 {
		goto y
	}
	ai = int32(uint32(bH) >> 8)
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	fm = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	bJ = int32(uint32(fm)>>6) & 31
	if uint32(bJ) <= uint32(ai) {
		goto ai
	}
	bK = b + ai<<3 + 16
aj:
	E = 0
	cG = *(*int64)(unsafe.Add(a, uint32(bK)))
	if cG&-4294967296 != -498216206336 {
		f = E
		goto b
	}
	aj = base.I32_wrap_i64(cG)
	fo = *(*int32)(unsafe.Add(a, uint32(aj)))
	bL = *(*int32)(unsafe.Add(a, uint32(fo)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if base.B2i32(bM != 25515568)&base.B2i32(bM != 25515592) != 0 {
		f = E
		goto b
	}
	cH = *(*int64)(unsafe.Add(a, uint32(aj+16)))
	if cH&8 == 0 {
		f = E
		goto b
	}
	bN = base.I32_wrap_i64(cH)
	bO = 0
	if base.B2i32(bN&16 == bO)|base.B2i32(bN&96 == bO) != 0 {
		f = E
		goto b
	}
	cI = *(*int64)(unsafe.Add(a, uint32(aj+48)))
	if cI&-4294967296 == -489626271744 {
		goto ak
	}
	bP = 0
al:
	if bP != fj {
		f = E
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bI)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	f = base.B2i32(fq == fr)
b:
	m.G0 = D + 16
	if f == 0 {
		d = e
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	fs = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[39])))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[23])))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+1516))
	fw = m.G0
	F = fw - 16
	m.G0 = F
	m.StepsLeft = c - 1
	Fn6986(m, F+8, b, ft|4)
	a = m.M
	c = m.StepsLeft
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(F)+12)))
	if fx == 0 {
		goto z
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bR&24 != 0 {
		goto z
	}
	ak = int32(uint32(bR) >> 8)
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	fy = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bT = int32(uint32(fy)>>6) & 31
	if uint32(bT) <= uint32(ak) {
		goto am
	}
	bU = b + ak<<3 + 16
an:
	G = 0
	cJ = *(*int64)(unsafe.Add(a, uint32(bU)))
	if cJ&-4294967296 != -498216206336 {
		g = G
		goto c
	}
	al = base.I32_wrap_i64(cJ)
	fA = *(*int32)(unsafe.Add(a, uint32(al)))
	bV = *(*int32)(unsafe.Add(a, uint32(fA)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if base.B2i32(bW != 25515568)&base.B2i32(bW != 25515592) != 0 {
		g = G
		goto c
	}
	cK = *(*int64)(unsafe.Add(a, uint32(al+16)))
	if cK&8 == 0 {
		g = G
		goto c
	}
	bX = base.I32_wrap_i64(cK)
	bY = 0
	if base.B2i32(bX&16 == bY)|base.B2i32(bX&96 == bY) != 0 {
		g = G
		goto c
	}
	cL = *(*int64)(unsafe.Add(a, uint32(al+48)))
	if cL&-4294967296 == -489626271744 {
		goto ao
	}
	bZ = 0
ap:
	if bZ != fv {
		g = G
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bS)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	g = base.B2i32(fC == fD)
c:
	m.G0 = F + 16
	if g == 0 {
		d = e
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	fE = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[39])))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+48))
	fG = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[23])))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+1520))
	fI = m.G0
	H = fI - 16
	m.G0 = H
	m.StepsLeft = c - 1
	Fn6986(m, H+8, b, fF|4)
	a = m.M
	c = m.StepsLeft
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+12)))
	if fJ == 0 {
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if b1&24 != 0 {
		goto A
	}
	am = int32(uint32(b1) >> 8)
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	fK = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b3 = int32(uint32(fK)>>6) & 31
	if uint32(b3) <= uint32(am) {
		goto aq
	}
	b4 = b + am<<3 + 16
ar:
	I = 0
	cM = *(*int64)(unsafe.Add(a, uint32(b4)))
	if cM&-4294967296 != -498216206336 {
		h = I
		goto d
	}
	an = base.I32_wrap_i64(cM)
	fM = *(*int32)(unsafe.Add(a, uint32(an)))
	b5 = *(*int32)(unsafe.Add(a, uint32(fM)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if base.B2i32(b6 != 25515568)&base.B2i32(b6 != 25515592) != 0 {
		h = I
		goto d
	}
	cN = *(*int64)(unsafe.Add(a, uint32(an+16)))
	if cN&8 == 0 {
		h = I
		goto d
	}
	b7 = base.I32_wrap_i64(cN)
	b8 = 0
	if base.B2i32(b7&16 == b8)|base.B2i32(b7&96 == b8) != 0 {
		h = I
		goto d
	}
	cO = *(*int64)(unsafe.Add(a, uint32(an+48)))
	if cO&-4294967296 == -489626271744 {
		goto as
	}
	b9 = 0
at:
	if b9 != fH {
		h = I
		goto d
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b2)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	h = base.B2i32(fO == fP)
d:
	m.G0 = H + 16
	if h == 0 {
		d = e
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	fQ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[39])))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[23])))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+1524))
	fU = m.G0
	J = fU - 16
	m.G0 = J
	m.StepsLeft = c - 1
	Fn6986(m, J+8, b, fR|4)
	a = m.M
	c = m.StepsLeft
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	if fV == 0 {
		goto B
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if cb&24 != 0 {
		goto B
	}
	ao = int32(uint32(cb) >> 8)
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	fW = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	cd = int32(uint32(fW)>>6) & 31
	if uint32(cd) <= uint32(ao) {
		goto au
	}
	ce = b + ao<<3 + 16
av:
	K = 0
	cP = *(*int64)(unsafe.Add(a, uint32(ce)))
	if cP&-4294967296 != -498216206336 {
		i = K
		goto e
	}
	ap = base.I32_wrap_i64(cP)
	fY = *(*int32)(unsafe.Add(a, uint32(ap)))
	cf = *(*int32)(unsafe.Add(a, uint32(fY)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if base.B2i32(cg != 25515568)&base.B2i32(cg != 25515592) != 0 {
		i = K
		goto e
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(ap+16)))
	if cQ&8 == 0 {
		i = K
		goto e
	}
	ch = base.I32_wrap_i64(cQ)
	ci = 0
	if base.B2i32(ch&16 == ci)|base.B2i32(ch&96 == ci) != 0 {
		i = K
		goto e
	}
	cR = *(*int64)(unsafe.Add(a, uint32(ap+48)))
	if cR&-4294967296 == -489626271744 {
		goto aw
	}
	cj = 0
ax:
	if cj != fT {
		i = K
		goto e
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(cc)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	i = base.B2i32(f0 == f1)
e:
	m.G0 = J + 16
	if i == 0 {
		d = e
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	f2 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[39])))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[23])))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+1528))
	f6 = m.G0
	L = f6 - 16
	m.G0 = L
	m.StepsLeft = c - 1
	Fn6986(m, L+8, b, f3|4)
	a = m.M
	c = m.StepsLeft
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+12)))
	if f7 == 0 {
		goto C
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if cl&24 != 0 {
		goto C
	}
	aq = int32(uint32(cl) >> 8)
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	f8 = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	cn = int32(uint32(f8)>>6) & 31
	if uint32(cn) <= uint32(aq) {
		goto ay
	}
	co = b + aq<<3 + 16
az:
	N = 0
	cS = *(*int64)(unsafe.Add(a, uint32(co)))
	if cS&-4294967296 != -498216206336 {
		j = N
		goto f
	}
	ar = base.I32_wrap_i64(cS)
	ga = *(*int32)(unsafe.Add(a, uint32(ar)))
	cp = *(*int32)(unsafe.Add(a, uint32(ga)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if base.B2i32(cq != 25515568)&base.B2i32(cq != 25515592) != 0 {
		j = N
		goto f
	}
	cT = *(*int64)(unsafe.Add(a, uint32(ar+16)))
	if cT&8 == 0 {
		j = N
		goto f
	}
	cr = base.I32_wrap_i64(cT)
	cs = 0
	if base.B2i32(cr&16 == cs)|base.B2i32(cr&96 == cs) != 0 {
		j = N
		goto f
	}
	cU = *(*int64)(unsafe.Add(a, uint32(ar+48)))
	if cU&-4294967296 == -489626271744 {
		goto aA
	}
	ct = 0
aB:
	if ct != f5 {
		j = N
		goto f
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cm)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	j = base.B2i32(gc == gd)
f:
	m.G0 = L + 16
	if j == 0 {
		d = e
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ge = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[39])))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+28))
	gg = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[23])))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+1532))
	gi = m.G0
	O = gi - 16
	m.G0 = O
	m.StepsLeft = c - 1
	Fn6986(m, O+8, b, gf|4)
	a = m.M
	c = m.StepsLeft
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(O)+12)))
	if gj == 0 {
		goto D
	}
	cv = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if cv&24 != 0 {
		goto D
	}
	as = int32(uint32(cv) >> 8)
	cw = *(*int32)(unsafe.Add(a, uint32(b)))
	gk = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	cx = int32(uint32(gk)>>6) & 31
	if uint32(cx) <= uint32(as) {
		goto aC
	}
	cy = b + as<<3 + 16
aD:
	P = 0
	cV = *(*int64)(unsafe.Add(a, uint32(cy)))
	if cV&-4294967296 != -498216206336 {
		k = P
		goto g
	}
	at = base.I32_wrap_i64(cV)
	gm = *(*int32)(unsafe.Add(a, uint32(at)))
	cz = *(*int32)(unsafe.Add(a, uint32(gm)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if base.B2i32(cA != 25515568)&base.B2i32(cA != 25515592) != 0 {
		k = P
		goto g
	}
	cW = *(*int64)(unsafe.Add(a, uint32(at+16)))
	if cW&8 == 0 {
		k = P
		goto g
	}
	cB = base.I32_wrap_i64(cW)
	cC = 0
	if base.B2i32(cB&16 == cC)|base.B2i32(cB&96 == cC) != 0 {
		k = P
		goto g
	}
	cX = *(*int64)(unsafe.Add(a, uint32(at+48)))
	if cX&-4294967296 == -489626271744 {
		goto aE
	}
	cD = 0
aF:
	if cD != gh {
		k = P
		goto g
	}
	gn = *(*int32)(unsafe.Add(a, uint32(cw)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	k = base.B2i32(gp == gq)
g:
	m.G0 = O + 16
	d = k
	goto a
F:
	ay = b + R<<3 + 16
	goto G
I:
	aD = base.I32_wrap_i64(cF)
	goto J
M:
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aK = *(*int32)(unsafe.Add(a, uint32(dq)))
	if aK != 25515568 {
		goto aG
	}
aH:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if dr&96 != 0 {
		goto aI
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o+24)))
	aL = ds
aJ:
	T = base.B2i32(aL == 1281)
	goto q
K:
	aH = b + S<<3 + 16
	goto L
aG:
	if aK != 25515592 {
		T = 0
		goto q
	}
	goto aH
aI:
	aL = 0
	goto aJ
P:
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aS = *(*int32)(unsafe.Add(a, uint32(dG)))
	if aS != 25515568 {
		goto aK
	}
aL:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if dH&96 != 0 {
		goto aM
	}
	dI = *(*int32)(unsafe.Add(a, uint32(q+24)))
	aT = dI
aN:
	V = base.B2i32(aT == 1280)
	goto r
N:
	aP = b + U<<3 + 16
	goto O
aK:
	if aS != 25515592 {
		V = 0
		goto r
	}
	goto aL
aM:
	aT = 0
	goto aN
S:
	dV = *(*int32)(unsafe.Add(a, uint32(s)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	a0 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if a0 != 25515568 {
		goto aO
	}
aP:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if dX&96 != 0 {
		goto aQ
	}
	dY = *(*int32)(unsafe.Add(a, uint32(s+24)))
	a1 = dY
aR:
	X = base.B2i32(a1 == 1282)
	goto s
Q:
	aX = b + W<<3 + 16
	goto R
aO:
	if a0 != 25515592 {
		X = 0
		goto s
	}
	goto aP
aQ:
	a1 = 0
	goto aR
V:
	eb = *(*int32)(unsafe.Add(a, uint32(u)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if a8 != 25515568 {
		goto aS
	}
aT:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(u+16))))
	if ed&96 != 0 {
		goto aU
	}
	ee = *(*int32)(unsafe.Add(a, uint32(u+24)))
	a9 = ee
aV:
	Z = base.B2i32(a9 == 1283)
	goto t
T:
	a5 = b + Y<<3 + 16
	goto U
aS:
	if a8 != 25515592 {
		Z = 0
		goto t
	}
	goto aT
aU:
	a9 = 0
	goto aV
Y:
	er = *(*int32)(unsafe.Add(a, uint32(w)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bg = *(*int32)(unsafe.Add(a, uint32(es)))
	if bg != 25515568 {
		goto aW
	}
aX:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if et&96 != 0 {
		goto aY
	}
	eu = *(*int32)(unsafe.Add(a, uint32(w+24)))
	bh = eu
aZ:
	ab = base.B2i32(bh == 1286)
	goto u
W:
	bd = b + aa<<3 + 16
	goto X
aW:
	if bg != 25515592 {
		ab = 0
		goto u
	}
	goto aX
aY:
	bh = 0
	goto aZ
ab:
	eH = *(*int32)(unsafe.Add(a, uint32(y)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bo = *(*int32)(unsafe.Add(a, uint32(eI)))
	if bo != 25515568 {
		goto a0
	}
a1:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if eJ&96 != 0 {
		goto a2
	}
	eK = *(*int32)(unsafe.Add(a, uint32(y+24)))
	bp = eK
a3:
	ad = base.B2i32(bp == 1287)
	goto v
Z:
	bl = b + ac<<3 + 16
	goto aa
a0:
	if bo != 25515592 {
		ad = 0
		goto v
	}
	goto a1
a2:
	bp = 0
	goto a3
ae:
	eX = *(*int32)(unsafe.Add(a, uint32(A)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	bw = *(*int32)(unsafe.Add(a, uint32(eY)))
	if bw != 25515568 {
		goto a4
	}
a5:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if eZ&96 != 0 {
		goto a6
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(A+24)))
	bx = e0
a7:
	af = base.B2i32(bx == 1288)
	goto w
ac:
	bt = b + ae<<3 + 16
	goto ad
a4:
	if bw != 25515592 {
		af = 0
		goto w
	}
	goto a5
a6:
	bx = 0
	goto a7
ah:
	fd = *(*int32)(unsafe.Add(a, uint32(C)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	bE = *(*int32)(unsafe.Add(a, uint32(fe)))
	if bE != 25515568 {
		goto a8
	}
a9:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(C+16))))
	if ff&96 != 0 {
		goto ba
	}
	fg = *(*int32)(unsafe.Add(a, uint32(C+24)))
	bF = fg
bb:
	ah = base.B2i32(bF == 1284)
	goto x
af:
	bB = b + ag<<3 + 16
	goto ag
a8:
	if bE != 25515592 {
		ah = 0
		goto x
	}
	goto a9
ba:
	bF = 0
	goto bb
ai:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bK = fn + (ai-bJ)<<3
	goto aj
y:
	f = 0
	goto b
ak:
	bP = base.I32_wrap_i64(cI)
	goto al
am:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bU = fz + (ak-bT)<<3
	goto an
z:
	g = 0
	goto c
ao:
	bZ = base.I32_wrap_i64(cL)
	goto ap
aq:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b4 = fL + (am-b3)<<3
	goto ar
A:
	h = 0
	goto d
as:
	b9 = base.I32_wrap_i64(cO)
	goto at
au:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ce = fX + (ao-cd)<<3
	goto av
B:
	i = 0
	goto e
aw:
	cj = base.I32_wrap_i64(cR)
	goto ax
ay:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	co = f9 + (aq-cn)<<3
	goto az
C:
	j = 0
	goto f
aA:
	ct = base.I32_wrap_i64(cU)
	goto aB
aC:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cy = gl + (as-cx)<<3
	goto aD
D:
	k = 0
	goto g
aE:
	cD = base.I32_wrap_i64(cX)
	goto aF
}
func Fn5607(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, A, c, B, av, aw, C, D, ax, k, E, F, ay, G, l, H int32
	var I, d, J, az, g, K, L, aA, N, aB, O, aC, P, h, Q, aD int32
	var R, S, T, U, V, e, f, W, X, Y, Z, n, i, aa, o, ab int32
	var ac, ad, p, ae, af, q, ag, ah, r, s, t, u, ai, aj, v, aE int32
	var aF, aG, aH, ak, al, aI, w, x, am, an, ao, aJ, j, aK, ap, aq int32
	var aL, y, aM, aN, aO int32
	var aP, ar, as, at, aQ, z int64
	_ = aO
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if au != 1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aP = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aP + 256
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	av = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	C = 32 - aw
	D = int32(1) << (uint(C) % 32)
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ax != 0 {
		goto c
	}
	k = 0
d:
	if uint32(B+av) < uint32(int32(uint32(k*3)>>2)) {
		goto a
	}
	E = 2
	if uint32(B) < uint32(int32(uint32(k)>>(uint(E)%32))) {
		goto e
	}
	F = D
f:
	m.StepsLeft = b - 1
	ay = Fn2285(m, c, F, 0)
	a = m.M
	b = m.StepsLeft
	if ay != 2 {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	ar = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar + 256
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l == G {
		goto a
	}
	H = 32 - base.I32_wrap_i64(ar)&255
	I = int32(1) << (uint(H) % 32)
	if 2 <= uint32(H) {
		goto g
	}
	h = l
	Q = I
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aD & -2
	R = Q - 1
	if R != 0 {
		h = h + 4
		Q = R
		goto h
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if S == 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(c)+8))
	T = base.I32_wrap_i64(as) & 255
	U = 32 - T
	V = T
	e = S
	f = 0
	W = U
	X = int32(1) << (uint(U) % 32)
	at = as
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 2
	Z = f << (uint(Y) % 32)
	n = e + Z
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = 0
	if base.B2i32(uint32(Y) <= uint32(i))&base.B2i32(i&1 == aa) == aa {
		goto k
	}
	o = int32(uint32(i) >> (uint(V) % 32))
	ab = e + o<<2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac&1 != 0 {
		goto l
	}
	r = o
	s = ac
	t = ab
m:
	if r != f {
		goto n
	}
	ak = i
	al = s
o:
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	*(*int32)(unsafe.Add(a, uint32(t))) = ak | 1
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = aI
	x = f
	z = aQ
p:
	if w == 0 {
		goto a
	}
	am = base.I32_wrap_i64(z) & 255
	an = 32 - am
	ao = int32(1) << (uint(an) % 32)
	if uint32(x) < uint32(ao) {
		V = am
		e = w
		f = x
		W = an
		X = ao
		at = z
		goto j
	}
a:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if aJ != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ap = aK << 2
	if 12 <= uint32(ap) {
		goto q
	}
	y = 4
r:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aM == 0 {
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if int32(uint32(y)>>(uint(32-aN)%32)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aO = Fn2285(m, j, y, 0)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return
c:
	k = D
	goto d
e:
	F = E << (uint(C) % 32)
	goto f
g:
	d = l
	J = I & -4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	g = -2
	*(*int32)(unsafe.Add(a, uint32(d))) = az & g
	K = 4
	L = d + K
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aA & g
	N = d + 8
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aB & g
	O = d + 12
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aC & g
	P = J - K
	if P != 0 {
		d = d + 16
		J = P
		goto s
	}
	goto i
k:
	w = e
	x = f + 1
	z = at
	goto p
l:
	ad = -1
	p = 1
	ae = o
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	q = (p + ae) & int32(int64(ad<<(uint(W)%32))^int64(ad))
	ag = e + q<<2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah&af != 0 {
		p = p + af
		ae = q
		goto t
	}
	r = q
	s = ah
	t = ag
	goto m
n:
	u = 2
	ai = e + X<<(uint(u)%32)
	aj = ai + r<<(uint(u)%32)
	v = ai + Z
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	if uint32(u) <= uint32(s) {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = aH
	al = aG
	goto o
u:
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	goto v
q:
	aq = 1
	aL = base.I32_div_u_s(ap|2, int32(3))
	y = aq << (uint(0-base.I32_clz(aL-aq)) % 32)
	goto r
}
func Fn5675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, aG, Q, y, d, z, A, R, S, B, T, r, U, V, C int32
	var aH, D, aI, s, W, aJ, X, aK, aL, Y, Z, E, aa, ab, ac, F int32
	var aM, ad, aN, ae, af, ag, i, aO, t, ah, G, ai, f, aj, aP, aQ int32
	var H, aR, aS, aT, aU, aV, aW, aX, aY, k, aZ, ak, a0, a1, a2, al int32
	var am, a3, I, a4, h, u, v, l, a5, a6, n, an, ao, ap, o, aq int32
	var ar, as, at, au, a7, J, av, a8, aw, a9, ba, bb, K, bc, g, ax int32
	var bd, ay, L, az, be, aA, N, aB, e, w, O, aC, p, q, aD, bf int32
	var bg, bh, aE, P, bi, bj, aF, bk, x, bl int32
	var bm int64
	_, _, _, _ = a8, a9, ba, bb
	j = m.G0
	c = j + -64
	m.G0 = c
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = j + -56
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25487844
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 | 1
	Q = j + -32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aG
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 9 <= uint32(y) {
		goto n
	}
	t = y
o:
	ah = l2 + 12
	if t != 0 {
		goto p
	}
	I = 0
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	h = a4 + 996
	u = I << 2
	v = u + 16
	l = 0
	if 1044481 <= uint32(v) {
		goto r
	}
	if uint32(v) <= 4080 {
		goto s
	}
	n = (u + 4111) & 2093056
	an = 28 - base.I32_clz(n-1)
	m.StepsLeft = b - 1
	ao = Fn3409(m, h, n, an, 16, l)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto t
	}
	o = ao
u:
	aq = o & -1048576
	ar = aq | int32(uint32(o)>>15)&28
	as = 1
	at = 12
	au = int32(uint32(o) >> (uint(at) % 32))
	a7 = *(*int32)(unsafe.Add(a, uint32(ar)+52))
	*(*int32)(unsafe.Add(a, uint32(ar)+52)) = int32(int64(as<<(uint(au)%32)) | int64(a7))
	J = au&255 + int32(uint32(n)>>(uint(at)%32)) - as
	av = int32(uint32(J) >> 5)
	if uint32(J) < 256 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn10874(m, av, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bk = m.G0
	x = bk - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	m.StepsLeft = b - 1
	bl = Fn10873(m, 8584077, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = bl
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25487864
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Q != aF {
		goto y
	}
z:
	m.G0 = c - -64
	m.StepsLeft = b
	return P
e:
	P = 0
	goto c
n:
	d = j + -48
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = y + z
	if base.B2i32(uint32(A) < uint32(z))|base.B2i32(268435455 < uint32(A)) != 0 {
		goto f
	}
	R = 2
	S = (0 - base.I32_clz(A<<(uint(R)%32)-1)) & 31
	if uint32(S) < uint32(R) {
		goto f
	}
	B = int32(1) << (uint(S) % 32)
	T = int32(uint32(B) >> 2)
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r != j+-32 {
		goto A
	}
	U = B & -4
	m.StepsLeft = b - 1
	V = Fn1061(m, U)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		Y = z
		Z = r
		E = V
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&1 != 0 {
		goto B
	}
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+73)) = uint8(aH)
	i = 0
a:
	if i == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = aO
	goto o
h:
	i = ag
	goto a
i:
	ag = 1
	goto h
A:
	ab = B & -4
	m.StepsLeft = b - 1
	ac = Fn1064(m, r, ab)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		af = ac
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&1 == 0 {
		goto C
	}
	ad = F & -2
	aN = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	m.StepsLeft = b - 1
	ae = Fn5610(m, aN, 2, ab, r, ad)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		af = ae
		goto j
	}
	i = 0
	goto a
g:
	aa = Y << 2
	if aa != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	goto i
B:
	s = 0
	W = C & -2
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+112))
	m.StepsLeft = b - 1
	X = Fn5610(m, aJ, s, U, s, W)
	a = m.M
	b = m.StepsLeft
	if X == s {
		ag = s
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = aK
	Z = aL
	E = X
	goto g
f:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&1 == 0 {
		aI = 1
		*(*uint8)(unsafe.Add(a, uint32(D)+74)) = uint8(aI)
		i = 0
		goto a
	}
	m.StepsLeft = b - 1
	Fn6732(m, D&-2)
	a = m.M
	b = m.StepsLeft
	i = 0
	goto a
D:
	base.MemoryCopy(m, E, Z, aa)
	goto E
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
	goto i
C:
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+73)) = uint8(aM)
	i = 0
	goto a
p:
	G = ah
	ai = t
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	if f&1073741823 != 0 {
		goto G
	}
	ak = 0
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(a0+a1<<2))) = ak
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a2 + al
	am = ai - al
	if am != 0 {
		G = G + 4
		ai = am
		goto F
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = a3
	goto q
I:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8618512
	base.Wasm_trap_unreachable()
	for {
	}
J:
	goto I
G:
	if f&805306368 == 268435456 {
		goto K
	}
	H = f & 805502976
	if H != 537001984 {
		goto L
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[26])))
	k = aW + f&65535<<2
b:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = aZ
	goto H
K:
	aj = f & 268435455
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aP) <= uint32(aj) {
		goto J
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = aQ + aj<<2
	goto b
M:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[26])))
	k = aY + f&255<<2 + 17408
	goto b
L:
	if H == 536936448 {
		aT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[26])))
		k = aU + f&255<<2 + 16384
		goto b
	}
	if H != 536870912 {
		goto M
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[23])))
	k = aS + f&65535<<2
	goto b
d:
	if e != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto e
r:
	m.StepsLeft = b - 1
	a5 = Fn3407(m, h, v, l, 0)
	a = m.M
	b = m.StepsLeft
	e = a5
	goto d
s:
	m.StepsLeft = b - 1
	a6 = Fn3408(m, h, v, l, 0)
	a = m.M
	b = m.StepsLeft
	e = a6
	goto d
k:
	e = aB
	goto d
t:
	m.StepsLeft = b - 1
	ap = Fn3410(m, h, n, an, l)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		aB = l
		goto k
	}
	o = ap
	goto u
l:
	aB = o
	goto k
v:
	a8 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aq+av<<2)+84)), base.Ui32(int32(1)<<(uint(J)%32))))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a9 = 48
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw)+48))))
	bb = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aw)+48)), base.Ui32(n)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(K)+136))
	if bc != 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ax = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+60))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if ay == -1 {
		goto O
	}
	L = ay
P:
	if uint32(L) <= uint32(ax) {
		goto Q
	}
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+72))))
	be = *(*int32)(unsafe.Add(a, uint32(g)+84))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if aA == -1 {
		goto R
	}
	N = aA
S:
	if uint32(az) < uint32(N) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3485(m, K, g, 29, az, N)
	a = m.M
	b = m.StepsLeft
m:
	goto l
O:
	L = bd
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3485(m, K, g, 5, ax, L)
	a = m.M
	b = m.StepsLeft
	goto l
R:
	N = be
	goto S
N:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	if base.B2i32(I == w)|base.B2i32(u == w) == w {
		goto T
	}
U:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bm
	if O == 0 {
		P = e
		goto c
	}
	aC = 0
	p = aC
	q = aC
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == t {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(aD) <= uint32(p) {
		goto w
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+q)))
	bh = *(*int32)(unsafe.Add(a, uint32(q+ah)))
	*(*int32)(unsafe.Add(a, uint32(q+e+16))) = bg | int32(uint32(bh)>>30)
	aE = p + 1
	if O != aE {
		p = aE
		q = q + 4
		goto V
	}
	P = e
	goto c
T:
	base.MemoryFill(m, e+16, int32(204), u)
	goto U
y:
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
	goto z
}
func Fn5676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, aE, Q, x, d, y, z, R, S, A, T, r, U, V, B int32
	var aF, C, aG, s, W, aH, X, aI, aJ, Y, Z, D, aa, ab, ac, E int32
	var aK, ad, aL, ae, af, ag, i, aM, t, F, ah, f, ai, aN, aO, G int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, k, aX, aj, aY, aZ, a0, ak, al int32
	var a1, H, a2, h, u, v, l, a3, a4, n, am, an, ao, o, ap, aq int32
	var ar, as, at, a5, I, au, a6, av, a7, a8, a9, J, ba, g, aw, bb int32
	var ax, K, ay, bc, az, L, aA, e, N, O, bd, p, q, aB, be, bf int32
	var bg, aC, P, bh, bi, aD, bj, w, bk int32
	_, _, _, _ = a6, a7, a8, a9
	j = m.G0
	c = j + -64
	m.G0 = c
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = j + -56
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25487844
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 | 1
	Q = j + -32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 9 <= uint32(x) {
		goto n
	}
	t = x
o:
	if t != 0 {
		goto p
	}
	H = 0
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	h = a2 + 996
	u = H << 2
	v = u + 8
	l = 0
	if 1044481 <= uint32(v) {
		goto r
	}
	if uint32(v) <= 4080 {
		goto s
	}
	n = (u + 4103) & 2093056
	am = 28 - base.I32_clz(n-1)
	m.StepsLeft = b - 1
	an = Fn3409(m, h, n, am, 16, l)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		goto t
	}
	o = an
u:
	ap = o & -1048576
	aq = ap | int32(uint32(o)>>15)&28
	ar = 1
	as = 12
	at = int32(uint32(o) >> (uint(as) % 32))
	a5 = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	*(*int32)(unsafe.Add(a, uint32(aq)+52)) = int32(int64(ar<<(uint(at)%32)) | int64(a5))
	I = at&255 + int32(uint32(n)>>(uint(as)%32)) - ar
	au = int32(uint32(I) >> 5)
	if uint32(I) < 256 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn10874(m, au, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bj = m.G0
	w = bj - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	m.StepsLeft = b - 1
	bk = Fn10873(m, 8584077, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = bk
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25487864
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	aD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Q != aD {
		goto y
	}
z:
	m.G0 = c - -64
	m.StepsLeft = b
	return P
e:
	P = 0
	goto c
n:
	d = j + -48
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = x + y
	if base.B2i32(uint32(z) < uint32(y))|base.B2i32(268435455 < uint32(z)) != 0 {
		goto f
	}
	R = 2
	S = (0 - base.I32_clz(z<<(uint(R)%32)-1)) & 31
	if uint32(S) < uint32(R) {
		goto f
	}
	A = int32(1) << (uint(S) % 32)
	T = int32(uint32(A) >> 2)
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r != j+-32 {
		goto A
	}
	U = A & -4
	m.StepsLeft = b - 1
	V = Fn1061(m, U)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		Y = y
		Z = r
		D = V
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&1 != 0 {
		goto B
	}
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+73)) = uint8(aF)
	i = 0
a:
	if i == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = aM
	goto o
h:
	i = ag
	goto a
i:
	ag = 1
	goto h
A:
	ab = A & -4
	m.StepsLeft = b - 1
	ac = Fn1064(m, r, ab)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		af = ac
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E&1 == 0 {
		goto C
	}
	ad = E & -2
	aL = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	m.StepsLeft = b - 1
	ae = Fn5610(m, aL, 2, ab, r, ad)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		af = ae
		goto j
	}
	i = 0
	goto a
g:
	aa = Y << 2
	if aa != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	goto i
B:
	s = 0
	W = B & -2
	aH = *(*int32)(unsafe.Add(a, uint32(W)+112))
	m.StepsLeft = b - 1
	X = Fn5610(m, aH, s, U, s, W)
	a = m.M
	b = m.StepsLeft
	if X == s {
		ag = s
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = aI
	Z = aJ
	D = X
	goto g
f:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&1 == 0 {
		aG = 1
		*(*uint8)(unsafe.Add(a, uint32(C)+74)) = uint8(aG)
		i = 0
		goto a
	}
	m.StepsLeft = b - 1
	Fn6732(m, C&-2)
	a = m.M
	b = m.StepsLeft
	i = 0
	goto a
D:
	base.MemoryCopy(m, D, Z, aa)
	goto E
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
	goto i
C:
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+73)) = uint8(aK)
	i = 0
	goto a
p:
	F = l2 + 8
	ah = t
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	if f&1073741823 != 0 {
		goto G
	}
	aj = 0
H:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aY+aZ<<2))) = aj
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a0 + ak
	al = ah - ak
	if al != 0 {
		F = F + 4
		ah = al
		goto F
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = a1
	goto q
I:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8618512
	base.Wasm_trap_unreachable()
	for {
	}
J:
	goto I
G:
	if f&805306368 == 268435456 {
		goto K
	}
	G = f & 805502976
	if G != 537001984 {
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[26])))
	k = aU + f&65535<<2
b:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = aX
	goto H
K:
	ai = f & 268435455
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aN) <= uint32(ai) {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = aO + ai<<2
	goto b
M:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[26])))
	k = aW + f&255<<2 + 17408
	goto b
L:
	if G == 536936448 {
		aR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[26])))
		k = aS + f&255<<2 + 16384
		goto b
	}
	if G != 536870912 {
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[23])))
	k = aQ + f&65535<<2
	goto b
d:
	if e != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto e
r:
	m.StepsLeft = b - 1
	a3 = Fn3407(m, h, v, l, 0)
	a = m.M
	b = m.StepsLeft
	e = a3
	goto d
s:
	m.StepsLeft = b - 1
	a4 = Fn3408(m, h, v, l, 0)
	a = m.M
	b = m.StepsLeft
	e = a4
	goto d
k:
	e = aA
	goto d
t:
	m.StepsLeft = b - 1
	ao = Fn3410(m, h, n, am, l)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		aA = l
		goto k
	}
	o = ao
	goto u
l:
	aA = o
	goto k
v:
	a6 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ap+au<<2)+84)), base.Ui32(int32(1)<<(uint(I)%32))))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a7 = 48
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av)+48))))
	a9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(av)+48)), base.Ui32(n)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(J)+136))
	if ba != 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+60))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if ax == -1 {
		goto O
	}
	K = ax
P:
	if uint32(K) <= uint32(aw) {
		goto Q
	}
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+72))))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+84))
	az = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if az == -1 {
		goto R
	}
	L = az
S:
	if uint32(ay) < uint32(L) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3485(m, J, g, 29, ay, L)
	a = m.M
	b = m.StepsLeft
m:
	goto l
O:
	K = bb
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3485(m, J, g, 5, aw, K)
	a = m.M
	b = m.StepsLeft
	goto l
R:
	L = bc
	goto S
N:
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	N = 0
	if base.B2i32(H == N)|base.B2i32(u == N) == N {
		goto T
	}
U:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bd
	if O == 0 {
		P = e
		goto c
	}
	p = 0
	q = 8
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == t {
		goto x
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(aB) <= uint32(p) {
		goto w
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(be+q-8)))
	bg = *(*int32)(unsafe.Add(a, uint32(l2+q)))
	*(*int32)(unsafe.Add(a, uint32(q+e))) = bf | int32(uint32(bg)>>30)
	aC = p + 1
	if O != aC {
		p = aC
		q = q + 4
		goto V
	}
	P = e
	goto c
T:
	base.MemoryFill(m, e+8, int32(204), u)
	goto U
y:
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto z
}
func Fn5809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, f, X, a5, a6, Y, a7, a8, c, q, a9, Z, ba, aa, ab, bb int32
	var bc, e, bd, ac, be, ad, ae, bf, bg, af, x, bh, ag, ah, bi, bj int32
	var bk, bl, bm, bn, bo, D, bp, bq, ai, br, E, aj, bs, bt, ak, al int32
	var am, y, an, bu, s, bv, j, F, ao, ap, bw, g, aq, l, n, ar int32
	var as, at, bx, by, au, G, bz, bA, bB, av, aw, ax, ay, bC, az, bD int32
	var bE, bF, z, bG, bH, bI, aA, aB, H, bJ, aC, bK, bL, d, aD, bM int32
	var I, t, bN, aE, bO, bP, bQ, bR, bS, bT, J, bU, bV, bW, aF, bX int32
	var bY, bZ, b0, b1, b2, b3, aG, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var aH, cd, K, ce, cf, cg, u, ch, r, h, A, ci, L, cj, ck, cl int32
	var cm, cn, co, cp, cq, cr, cs, N, O, ct, v, cu, cv, P, cw, cx int32
	var cy, cz, Q, R, S, aI, cA, aJ, aK, cB, cC, aL, aM, aN, aO, cD int32
	var B, cE, k, T, aP, aQ, cF, i, aR, o, p, aS, aT, aU, cG, cH int32
	var aV, U, cI, cJ, cK, aW, aX, aY, aZ, cL, a0, cM, cN, cO, C, cP int32
	var cQ, cR, a1, a2, a3, cS, cT, w, V, W int32
	a4 = m.G0
	f = a4 - 32
	m.G0 = f
	X = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(X)+72))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+56)))
	Y = *(*int32)(unsafe.Add(a, uint32(a6)+820))
	if Y != 0 {
		goto v
	}
	a8 = m.G0
	c = a8 - 48
	m.G0 = c
	q = X + 72
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = *(*int32)(unsafe.Add(a, uint32(a9+56)))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+820))
	if ba == 0 {
		goto w
	}
	aI = 1
x:
	m.G0 = c + 48
	if aI == 0 {
		goto y
	}
	aJ = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aK
	cB = *(*int32)(unsafe.Add(a, uint32(q)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+56)))
	aL = *(*int32)(unsafe.Add(a, uint32(cC)+820))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 20
	if aL == 0 {
		goto z
	}
	aM = f + 28
A:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aN
	aO = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(aO)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 0
	cD = 25455504
	B = f + 4
	cE = m.G0
	k = cE - 16
	m.G0 = k
	T = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aP == aO {
		goto B
	}
	i = aP
C:
	switch i {
	case 0, 9, 10, 11:
		goto D
	case 1:
		goto E
	case 2, 3, 4:
		o = 0
		p = i
		goto a
	case 5, 6, 7:
		goto F
	default:
	case 13, 14, 15:
		goto G
	case 17, 18, 19:
		goto H
	case 21, 22, 23:
		goto I
	case 25, 26, 27:
		aR = i
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	m.G0 = f + 32
	if w != 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return base.B2i32(w != 0)
z:
	w = 0
	V = aK
	W = aJ
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l0 + 12
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 20
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a7
	aM = f + 28
	goto A
w:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+792))
	if aa != 0 {
		goto L
	}
	bc = m.G0
	e = bc - 32
	m.G0 = e
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	ac = *(*int32)(unsafe.Add(a, uint32(bd+56)))
	be = *(*int32)(unsafe.Add(a, uint32(ac)+792))
	if be == 0 {
		goto M
	}
	ai = 1
N:
	m.G0 = e + 32
	if ai == 0 {
		goto O
	}
	E = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aj
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+56)))
	ak = *(*int32)(unsafe.Add(a, uint32(bt)+792))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	if ak == 0 {
		goto P
	}
	al = E
	am = c + 28
Q:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	an = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 1
	bu = 25454472
	s = c + 32
	bv = m.G0
	j = bv - 16
	m.G0 = j
	F = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if ao == an {
		goto R
	}
	g = ao
S:
	switch g {
	case 0, 9, 10, 11:
		goto T
	case 1:
		goto U
	case 2, 3, 4:
		l = 0
		n = g
		goto b
	case 5, 6, 7:
		goto V
	default:
	case 13, 14, 15:
		goto W
	case 17, 18, 19:
		goto X
	case 21, 22, 23:
		goto Y
	case 25, 26, 27:
		aq = g
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	aI = Q
	goto x
P:
	Q = 0
	R = E
	S = aj
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	ab = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ab
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bb
	al = ab
	am = c + 28
	goto Q
M:
	ad = 12
	ae = l0 + ad
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ae
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = e + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bg
	x = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = x
	bh = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(bh)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 1
	ag = e + 16
	m.StepsLeft = b - 1
	ah = Fn5436(m, l0, e+ad, ag)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ae
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bk
	if ah == x {
		D = x
		goto k
	}
	m.StepsLeft = b - 1
	bl = Fn6866(m, l0, e+24, 25454832)
	a = m.M
	b = m.StepsLeft
	if bl == 0 {
		D = x
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(bm+56)))
	m.StepsLeft = b - 1
	Fn1585(m, bo+792, af)
	a = m.M
	b = m.StepsLeft
	D = 1
k:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	ai = D
	goto N
O:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	Q = 0
	R = l0 + 12
	S = br
	goto f
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ
	if H == 0 {
		P = y
		goto l
	}
	aC = c + 16
	bK = 25454496
	bL = m.G0
	d = bL - 48
	m.G0 = d
	aD = 1
	bM = *(*int32)(unsafe.Add(a, _consts[60]))
	if bM == 0 {
		K = aD
		goto m
	}
	I = d + 44
	t = bK
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bN
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aE
	m.StepsLeft = b - 1
	bO = Fn1091(m, l0, d+12, I)
	a = m.M
	b = m.StepsLeft
	if bO != 0 {
		goto ab
	}
ac:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
ad:
	K = 0
m:
	m.G0 = d + 48
	if K == 0 {
		P = y
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(ce+56)))
	u = cg + 820
	ch = m.G0
	r = ch - 16
	m.G0 = r
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	if h == 0 {
		goto d
	}
	A = h & -1048576
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	if ci != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(A)+32))
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if cj == 0 {
		goto d
	}
	ck = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(ck)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto d
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if cl == 1 {
		goto ae
	}
af:
	cq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, cq, h, cs)
	a = m.M
	b = m.StepsLeft
d:
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	if N == 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(N&-1048576)))
	if O == 0 {
		goto n
	}
	if h != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = u
	m.StepsLeft = b - 1
	Fn1422(m, O, O+128, r+8, 20)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = r + 16
	P = 1
l:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = P
	R = cy
	S = cz
	goto f
b:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[61]))
	if as == ar {
		G = ar
		goto o
	}
	at = 0
	bx = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if bx == at {
		G = at
		goto o
	}
	by = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if by&128 != 0 {
		goto ai
	}
	au = 1
aj:
	G = au
o:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(am)))
	bB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	av = Fn5881(m, l0, bu, bz, bA, l, bB)
	a = m.M
	b = m.StepsLeft
	aw = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = av
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j + 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ax
	if av != 0 {
		goto ak
	}
	aA = ax
	aB = aw
	H = y
al:
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	m.G0 = j + 16
	goto Z
V:
	l = 2
	n = g
	goto b
j:
	l = 16
	n = aq
	goto b
R:
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if 16 < uint32(ap) {
		aq = 25
		goto j
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[64]))))
	g = bw
	goto S
Y:
	l = 12
	n = g
	goto b
X:
	l = 8
	n = g
	goto b
U:
	l = 7
	n = g
	goto b
W:
	l = 6
	n = g
	goto b
T:
	l = 4
	n = g
	goto b
ai:
	au = 2
	goto aj
ak:
	ay = 1
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	if bC != 0 {
		z = ay
		goto g
	}
	az = *(*int32)(unsafe.Add(a, _consts[61]))
	if az == 0 {
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(az)+24))
	if bD == 0 {
		goto p
	}
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if bE&16 == 0 {
		z = ay
		goto g
	}
p:
	if F == 0 {
		goto am
	}
	bF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	z = bF & 1
g:
	m.StepsLeft = b - 1
	bG = Fn1633(m, l0, (n+G)&255, z, j+12, F)
	a = m.M
	b = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aA = bI
	aB = bH
	H = bG
	goto al
am:
	z = 0
	goto g
an:
	K = aD
	goto m
q:
	aH = t + 20
	cd = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cd != 0 {
		t = aH
		goto aa
	}
	goto an
ao:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b6
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(aG) | -498216206336
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(t+14))))
	m.StepsLeft = b - 1
	b8 = Fn6838(m, l0, aC, I, d+24, b7&64511)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	if b8 != 0 {
		goto q
	}
	goto ad
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(aC)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+45)))
	if bV == 0 {
		goto ap
	}
aq:
	if bT&-33554432 != -1610612736 {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[23])))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+184))
	if J != b1 {
		goto r
	}
s:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	goto q
r:
	m.StepsLeft = b - 1
	aG = Fn1092(m, l0, t, I)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto ao
	}
	goto ac
ap:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aF = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[23])))
	bX = *(*int32)(unsafe.Add(a, uint32(aF)+1832))
	if J == bX {
		goto s
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aF)+1900))
	if J == bY {
		goto s
	}
	goto aq
ae:
	cm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+68))
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co+172)))
	if cn != cp {
		goto d
	}
	goto af
n:
	if h == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if v == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = u
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(v)+273)))
	if cu != 1 {
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(v)+156))
	if u == cv {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn1413(m, v+128, r+12)
	a = m.M
	b = m.StepsLeft
	goto c
ag:
	ct = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if ct != 0 {
		goto c
	}
	goto ah
ar:
	*(*int32)(unsafe.Add(a, uint32(v)+156)) = 0
	goto c
y:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 20
	w = 0
	V = cA
	W = l0 + 12
	goto e
as:
	cS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	w = a3
	V = cT
	W = cS
	goto e
a:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[65]))
	if aT == aS {
		U = aS
		goto t
	}
	aU = 0
	cG = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	if cG == aU {
		U = aU
		goto t
	}
	cH = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if cH&128 != 0 {
		goto at
	}
	aV = 1
au:
	U = aV
t:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	cK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	aW = Fn5881(m, l0, cD, cI, cJ, o, cK)
	a = m.M
	b = m.StepsLeft
	aX = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aW
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aY
	if aW != 0 {
		goto av
	}
	a1 = aY
	a2 = aX
	a3 = aN
aw:
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1
	m.G0 = k + 16
	goto as
F:
	o = 2
	p = i
	goto a
i:
	o = 16
	p = aR
	goto a
B:
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if 16 < uint32(aQ) {
		aR = 25
		goto i
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[64]))))
	i = cF
	goto C
I:
	o = 12
	p = i
	goto a
H:
	o = 8
	p = i
	goto a
E:
	o = 7
	p = i
	goto a
G:
	o = 6
	p = i
	goto a
D:
	o = 4
	p = i
	goto a
at:
	aV = 2
	goto au
av:
	aZ = 1
	cL = *(*int32)(unsafe.Add(a, uint32(B)))
	if cL != 0 {
		C = aZ
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[65]))
	if a0 == 0 {
		goto u
	}
	cM = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	if cM == 0 {
		goto u
	}
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if cN&16 == 0 {
		C = aZ
		goto h
	}
u:
	if T == 0 {
		goto ax
	}
	cO = *(*int32)(unsafe.Add(a, uint32(T)+4))
	C = cO & 1
h:
	m.StepsLeft = b - 1
	cP = Fn1633(m, l0, (p+U)&255, C, k+12, T)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a1 = cR
	a2 = cQ
	a3 = cP
	goto aw
ax:
	C = 0
	goto h
J:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(w) | -498216206336
	goto K
}
func Fn5908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var C, j, D, b, E, F, G, H, f, g, I, J, K, L, k, h int32
	var N, q, O, P, Q, r, R, S, l, c, s, t, n, o, T, d int32
	var u, v, i int32
	var w, x, y, z, A, B, U, V, W, X, Y, Z, p, aa, ab, ac int64
	var ad, ae, af, ag int64
	_, _, _ = N, U, X
	C = l0
	j = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l1 == E {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8597219
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8586069
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8614647
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8597160
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F != l1 {
		goto h
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if G != 0 {
		goto i
	}
j:
	w = base.I64_extend_i32_u(int32(1) << (uint(l1) % 32))
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	y = w * (x & 4294967295)
	if base.I32_wrap_i64(int64(uint64(y)>>32))|base.B2i32(4294967296 <= uint64(x)) != 0 {
		goto f
	}
	f = base.I32_wrap_i64(y)
	if f < 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[41]))
	I = base.I32_rem_u_s(f, g)
	J = base.I32_rem_u_s(g-I, g)
	if uint32(f^-1) < uint32(J) {
		i = j
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if K != 0 {
		goto k
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	A = w * (z & 4294967295)
	if base.I32_wrap_i64(int64(uint64(A)>>32))|base.B2i32(4294967296 <= uint64(z)) != 0 {
		goto d
	}
	if l1 != 16 {
		goto c
	}
	k = base.I32_wrap_i64(A) + 65536
l:
	h = g + k
	B = base.I64_extend_i32_u(h)
	N = 25954184
	U = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, _consts[68])), base.Ui64(B)))
	V = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, _consts[68]))))
	if 2147483648 <= uint64(V) {
		goto m
	}
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	O = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = e - 1
	P = Fn1066(m, b+16, O, h)
	a = m.M
	e = m.StepsLeft
	if P == q {
		goto o
	}
p:
	X = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[68])), base.Ui64(B)))
	i = j
a:
	m.G0 = b + 32
	m.StepsLeft = e
	return i
i:
	H = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if l1 != H {
		goto g
	}
	goto j
k:
	L = *(*int32)(unsafe.Add(a, uint32(l5)))
	k = L
	goto l
o:
	if h != 0 {
		goto q
	}
r:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r == 0 {
		i = j
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if S != 0 {
		goto s
	}
	l = b
t:
	Y = *(*int64)(unsafe.Add(a, uint32(l)))
	Z = *(*int64)(unsafe.Add(a, uint32(l)+8))
	c = r + R
	*(*int32)(unsafe.Add(a, uint32(c-76))) = 2
	*(*int32)(unsafe.Add(a, uint32(c-88))) = f
	s = 1
	*(*int32)(unsafe.Add(a, uint32(c-92))) = s
	t = c - 96
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(s)
	n = c - 84
	*(*int32)(unsafe.Add(a, uint32(c-80))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(n))) = n
	o = c - 72
	T = m.G0
	d = T - 32
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p
	aa = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = aa
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = p
	ab = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = p
	ac = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(c-44))) = l1
	*(*uint8)(unsafe.Add(a, uint32(c-48))) = uint8(C)
	u = c - 40
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(u))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ae
	v = c - 24
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(v))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(c-8))) = k
	i = t
	goto a
m:
	W = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, _consts[68]))))
	if 2147483647 < uint64(W) {
		goto p
	}
	goto n
q:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryFill(m, Q, int32(0), h)
	goto r
s:
	l = l4
	goto t
}
func Fn6041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b9, am, e, an, j, ao, t, ca, ap, aq, cb, ar, c, as, at, cc int32
	var au, cd, av, u, v, aw, w, ax, ay, ce, az, aA, cf, aB, k, aC int32
	var aD, aE, aF, l, x, aG, y, z, aH, aI, A, aJ, aK, aL, B, aM int32
	var C, D, E, cg, aN, aO, F, aP, ch, aQ, aR, ci, cj, ck, G, cl int32
	var cm, cn, aS, co, aT, cp, cq, cr, cs, ct, H, aU, cu, cv, cw, I int32
	var cx, cy, aV, cz, aW, J, cA, h, aX, aY, n, aZ, K, a0, L, a1 int32
	var a2, a3, cB, a4, a5, a6, a7, a8, N, O, a9, P, cC, ba, bb, bc int32
	var Q, R, bd, cD, cE, be, bf, cF, cG, o, cH, cI, cJ, cK, S, d int32
	var bg, bh, cL, bi, cM, bj, T, U, bk, V, bl, bm, cN, cO, bn, bo int32
	var bp, bq, br, W, bs, bt, p, bu, bv, q, X, bw, bx, Y, by, bz int32
	var bA, Z, bB, aa, ab, ac, cP, bC, bD, bE, bF, bG, cQ, bH, bI, cR int32
	var cS, bJ, cT, bK, cU, bL, cV, cW, cX, cY, cZ, ad, bM, c0, c1, c2 int32
	var ae, c3, c4, bN, c5, f, c6, i, bO, af, bP, r, bQ, bR, bS, bT int32
	var ag, bU, bV, bW, c7, bX, bY, bZ, b0, b1, ah, ai, aj, b2, c8, b3 int32
	var b4, b5, ak, al, b6, c9, da, b7, b8, db, dc, s, dd, g int32
	_, _, _, _ = cx, cH, c3, dd
	b9 = m.G0
	am = 16
	e = b9 - am
	m.G0 = e
	an = -1048576
	j = *(*int32)(unsafe.Add(a, uint32(l2&an)))
	ao = l1 & an
	t = *(*int32)(unsafe.Add(a, uint32(ao)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if ca&am != 0 {
		goto h
	}
	if t == 0 {
		goto i
	}
	bN = 1
	if j != 0 {
		g = bN
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c5 - l4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	f = l0 + 40
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c6 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bO = -2
	af = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bP = af * -480352335
	if uint32(bP) <= 1 {
		goto j
	}
	r = bP & bO
k:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bR = int32(uint32(r) >> (uint(bQ) % 32))
	bS = bR << 2
	bT = i + bS
	ag = *(*int32)(unsafe.Add(a, uint32(bT)))
	if ag == 0 {
		goto b
	}
	bU = 32 - bQ
	if i != 0 {
		goto l
	}
	bV = 0
m:
	bW = i + bV<<2
	if r == ag&-2 {
		goto n
	}
o:
	bX = -1
	bY = int32(int64(bX<<(uint(bU)%32)) ^ int64(bX))
	bZ = bY & (bR + 1)
	b0 = i + bZ<<2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if b1 == 0 {
		goto b
	}
	ah = 2
	ai = b1
	aj = bZ
	b2 = b0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == ai&-2 {
		goto q
	}
r:
	b3 = (ah + aj) & bY
	b4 = i + b3<<2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b5 != 0 {
		ah = ah + 1
		ai = b5
		aj = b3
		b2 = b4
		goto p
	}
b:
	g = bN
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
h:
	ap = 0
	aq = base.B2i32(t == ap) | base.B2i32(j == ap)
	if j != 0 {
		goto s
	}
	aW = t
t:
	J = 1
	if aW == 0 {
		g = J
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+956))
	if cA == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	aX = -2
	aY = l1 * -480352335
	if uint32(aY) <= 1 {
		goto u
	}
	n = aY & aX
v:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+944)))
	K = int32(uint32(n) >> (uint(aZ) % 32))
	a0 = h + K<<2
	L = *(*int32)(unsafe.Add(a, uint32(a0)))
	if L == 0 {
		goto c
	}
	a1 = 32 - aZ
	if h != 0 {
		goto w
	}
	a2 = 0
x:
	a3 = h + a2<<2
	if n == L&-2 {
		goto y
	}
z:
	a4 = -1
	a5 = int32(int64(a4<<(uint(a1)%32)) ^ int64(a4))
	a6 = a5 & (K + 1)
	a7 = h + a6<<2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 == 0 {
		goto c
	}
	N = a8
	O = a6
	a9 = a7
	P = 2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == N&-2 {
		goto B
	}
C:
	ba = (O + P) & a5
	bb = h + ba<<2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc != 0 {
		N = bc
		O = ba
		a9 = bb
		P = P + 1
		goto A
	}
c:
	if aq == 0 {
		g = J
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cI - cK - 8
	g = J
	goto a
s:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	ar = 8
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cb - ar
	c = l0 + 944
	as = e + 12
	at = 0
	cc = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	u = 32 - av
	v = int32(1) << (uint(u) % 32)
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw != 0 {
		goto D
	}
	w = at
E:
	if uint32(int32(uint32(w*3)>>2)) <= uint32(au+cd) {
		goto F
	}
	aB = av
	k = aw
	aC = u
	aD = v
G:
	aE = -2
	aF = cc * -480352335
	if uint32(aF) <= 1 {
		goto H
	}
	l = aF & aE
I:
	x = int32(uint32(l) >> (uint(aB) % 32))
	aG = 2
	y = k + x<<(uint(aG)%32)
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(z) < uint32(aG) {
		goto J
	}
	aI = -1
	A = 1
	aJ = x
	aK = y
	aL = z
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL | B
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = (A + aJ) & int32(int64(aI<<(uint(aC)%32))^int64(aI))
	D = aM + C<<2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(B) < uint32(E) {
		A = A + B
		aJ = C
		aK = D
		aL = E
		goto K
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aN = D
	aO = E
	F = aM + int32(1)<<(uint(32-cg)%32)<<2 + C<<3
L:
	aP = 1
	if aO == aP {
		goto M
	}
	aR = l
N:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aR
	ci = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(e+ar)))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ck + 1
	G = aP
O:
	if aq&G == 0 {
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aS = cm + cn + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aS
	co = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if uint32(aS) <= uint32(co<<3) {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	cp = *(*int32)(unsafe.Add(a, uint32(aT)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+968))
	if cq == 3 {
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if cr != 99 {
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = ct - 1
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aU) <= uint32(H) {
		goto P
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+H<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(l0))) = cv - -1048576
	cw = *(*int32)(unsafe.Add(a, uint32(aT)))
	I = *(*int32)(unsafe.Add(a, uint32(cw)+68))
	cx = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(I)+1260)), base.Ui32(int32(1))))
	cy = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(I)+1276)), uint32(cy))
	m.StepsLeft = b - 1
	Fn7353(m, I)
	a = m.M
	b = m.StepsLeft
d:
	aV = 0
	if G == aV {
		g = aV
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ao)))
	aW = cz
	goto t
D:
	w = v
	goto E
F:
	ax = 2
	if uint32(au) < uint32(int32(uint32(w)>>(uint(ax)%32))) {
		goto Q
	}
	ay = v
R:
	m.StepsLeft = b - 1
	ce = Fn2608(m, c, ay)
	a = m.M
	b = m.StepsLeft
	if ce == 2 {
		G = at
		goto O
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aA = 32 - az
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = az
	k = cf
	aC = aA
	aD = int32(1) << (uint(aA) % 32)
	goto G
Q:
	ay = ax << (uint(u) % 32)
	goto R
H:
	l = aE
	goto I
J:
	if k != 0 {
		goto S
	}
	aH = 0
T:
	aN = y
	aO = z
	F = k + aH<<2 + x<<3
	goto L
S:
	aH = aD
	goto T
M:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ch - aQ
	aR = l | aQ
	goto N
P:
	m.StepsLeft = b - 1
	Fn10874(m, H, aU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	n = aX
	goto v
w:
	a2 = int32(1) << (uint(a1) % 32)
	goto x
e:
	if uint32(Q) < 2 {
		goto c
	}
	if Q&1 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
V:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+956))
	be = 1
	bf = cE - be
	*(*int32)(unsafe.Add(a, uint32(l0)+956)) = bf
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+944)))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if cG != 0 {
		goto W
	}
	o = 0
X:
	if base.B2i32(uint32(o) < 5)|base.B2i32(uint32(int32(uint32(o)>>2)) < uint32(bf)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	cH = Fn2608(m, l0+944, int32(uint32(o)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
y:
	cB = *(*int32)(unsafe.Add(a, uint32(a3+K<<3)))
	if cB == l1 {
		Q = L
		R = a0
		goto e
	}
	goto z
B:
	cC = *(*int32)(unsafe.Add(a, uint32(a3+O<<3)))
	if cC == l1 {
		Q = N
		R = a9
		goto e
	}
	goto C
U:
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = bd
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+960))
	*(*int32)(unsafe.Add(a, uint32(l0)+960)) = cD + bd
	goto V
W:
	o = be << (uint(32-cF) % 32)
	goto X
i:
	S = 1
	if j == 0 {
		g = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	d = l0 + 40
	bg = e + 12
	bh = 0
	cL = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	T = 32 - bj
	U = int32(1) << (uint(T) % 32)
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bk != 0 {
		goto Y
	}
	V = bh
Z:
	if uint32(int32(uint32(V*3)>>2)) <= uint32(bi+cM) {
		goto aa
	}
	bp = bj
	bq = T
	br = U
	W = bk
ab:
	bs = -2
	bt = cL * -480352335
	if uint32(bt) <= 1 {
		goto ac
	}
	p = bt & bs
ad:
	bu = int32(uint32(p) >> (uint(bp) % 32))
	bv = 2
	q = W + bu<<(uint(bv)%32)
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(X) < uint32(bv) {
		goto ae
	}
	bx = -1
	Y = 1
	by = q
	bz = bu
	bA = X
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bA | Z
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = (Y + bz) & int32(int64(bx<<(uint(bq)%32))^int64(bx))
	ab = bB + aa<<2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(Z) < uint32(ac) {
		Y = Y + Z
		by = ab
		bz = aa
		bA = ac
		goto af
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bC = 2
	bD = ab
	bE = ac
	bF = bB + int32(1)<<(uint(32-cP)%32)<<(uint(bC)%32) + aa<<(uint(bC)%32)
ag:
	bG = 1
	if bE == bG {
		goto ah
	}
	bI = p
ai:
	*(*int32)(unsafe.Add(a, uint32(bD))) = bI
	cR = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cS + 1
	bJ = bG
aj:
	if bJ != 0 {
		goto ak
	}
	g = 0
	goto a
Y:
	V = U
	goto Z
aa:
	bl = 2
	if uint32(bi) < uint32(int32(uint32(V)>>(uint(bl)%32))) {
		goto al
	}
	bm = U
am:
	m.StepsLeft = b - 1
	cN = Fn1135(m, d, bm)
	a = m.M
	b = m.StepsLeft
	if cN == 2 {
		bJ = bh
		goto aj
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bo = 32 - bn
	bp = bn
	bq = bo
	br = int32(1) << (uint(bo) % 32)
	W = cO
	goto ab
al:
	bm = bl << (uint(T) % 32)
	goto am
ac:
	p = bs
	goto ad
ae:
	if W != 0 {
		goto an
	}
	bw = 0
ao:
	bD = q
	bE = X
	bF = q + bw<<2
	goto ag
an:
	bw = br
	goto ao
ah:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cQ - bH
	bI = p | bH
	goto ai
ak:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bK = cT + l4
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bK
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if uint32(bK) <= uint32(cU<<3) {
		g = S
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	cV = *(*int32)(unsafe.Add(a, uint32(bL)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+968))
	if cW == 3 {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if cX != 99 {
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = cZ - 1
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(bM) <= uint32(ad) {
		goto ap
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+ad<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(l0))) = c1 - -1048576
	c2 = *(*int32)(unsafe.Add(a, uint32(bL)))
	ae = *(*int32)(unsafe.Add(a, uint32(c2)+68))
	c3 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ae)+1260)), base.Ui32(int32(1))))
	c4 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ae)+1276)), uint32(c4))
	m.StepsLeft = b - 1
	Fn7353(m, ae)
	a = m.M
	b = m.StepsLeft
f:
	g = S
	goto a
ap:
	m.StepsLeft = b - 1
	Fn10874(m, ad, bM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	r = bO
	goto k
l:
	bV = int32(1) << (uint(bU) % 32)
	goto m
g:
	if uint32(ak) < 2 {
		goto b
	}
	if ak&1 != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
ar:
	da = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b7 = 1
	b8 = da - b7
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b8
	db = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	dc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dc != 0 {
		goto as
	}
	s = 0
at:
	if base.B2i32(uint32(s) < 5)|base.B2i32(uint32(int32(uint32(s)>>2)) < uint32(b8)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	dd = Fn1135(m, f, int32(uint32(s)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
n:
	c7 = *(*int32)(unsafe.Add(a, uint32(bS+bW)))
	if c7 == af {
		ak = ag
		al = bT
		goto g
	}
	goto o
q:
	c8 = *(*int32)(unsafe.Add(a, uint32(bW+aj<<2)))
	if c8 == af {
		ak = ai
		al = b2
		goto g
	}
	goto r
aq:
	b6 = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = b6
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c9 + b6
	goto ar
as:
	s = b7 << (uint(32-db) % 32)
	goto at
}
func Fn6240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, O, d7, d8, d9, ea, a3, eb, a4, a5, ec, a6, P, a7, e, d int32
	var ed, ee, Q, a8, a9, ba, R, bb, bc, g, h, bd, ef, be, eg, S int32
	var eh, ei, ej, ek, el, em, bf, bg, bh, bi, bj, T, bk, U, en, bl int32
	var bm, bn, i, j, bo, eo, bp, ep, V, eq, er, es, et, eu, ev, bq int32
	var br, bs, bt, bu, W, bv, X, ew, bw, bx, by, k, l, bz, ex, bA int32
	var ey, bB, ez, bC, eA, Y, eB, eC, eD, eE, bD, bE, bF, bG, bH, Z int32
	var bI, aa, eF, bJ, bK, bL, n, o, bM, eG, bN, eH, bO, eI, bP, eJ int32
	var ab, eK, eL, eM, eN, bQ, bR, bS, bT, bU, ac, bV, ad, eO, bW, bX int32
	var ae, af, bY, bZ, b0, x, b1, b2, b3, b4, ag, b5, A, ah, b6, b7 int32
	var b8, b9, ai, ca, cb, cc, cd, aj, ak, ce, B, al, cf, cg, ch, ci int32
	var am, cj, an, ck, cl, ao, ap, cm, C, aq, cn, co, cp, cq, ar, cr int32
	var as, cs, ct, cu, f, eP, eQ, at, cv, cw, cx, eR, eS, H, eT, eU int32
	var y, cy, D, eV, cz, cA, eW, eX, eY, eZ, e0, e1, au, I, c, cB int32
	var e2, e3, av, cC, cD, cE, e4, cF, p, q, cG, e5, cH, e6, aw, e7 int32
	var e8, e9, fa, fb, fc, cI, cJ, cK, cL, cM, ax, cN, ay, fd, cO, cP int32
	var cQ, r, s, cR, fe, cS, ff, az, fg, fh, fi, fj, fk, fl, cT, cU int32
	var cV, cW, cX, aA, cY, aB, fm, cZ, c0, c1, t, u, c2, fn, c3, fo int32
	var c4, fp, c5, fq, aC, fr, fs, ft, fu, c6, c7, c8, c9, da, aD, db int32
	var aE, fv, dc, dd, de, v, w, df, fw, dg, fx, dh, fy, di, fz, aF int32
	var fA, fB, fC, fD, dj, dk, dl, dm, dn, aG, do, aH, fE, dp, dq, aI int32
	var aJ, dr, ds, dt, z, du, dv, dw, dx, aK, dy, E, aL, dz, dA, dB int32
	var dC, aM, dD, dE, dF, dG, aN, aO, dH, F, aP, dI, dJ, dK, dL, aQ int32
	var dM, aR, dN, dO, aS, aT, dP, G, aU, dQ, dR, dS, dT, aV, dU, aW int32
	var dV, dW, aX int32
	var aY, aZ, dX, dY, a0, dZ, J, d0, K, d1, d2, d3, a1, d4, L, d5 int64
	var N, d6 int64
	var fF, fG float32
	a2 = 1
	if l2 == 0 {
		aX = a2
		goto d
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if aY&-4294967296 != -498216206336 {
		goto h
	}
	O = l1 + 16
	aZ = *(*int64)(unsafe.Add(a, uint32(O)))
	if aZ&-4294967296 != -498216206336 {
		goto h
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7-16))))
	if d8&8 == 0 {
		goto i
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9-16))))
	if ea&8 == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aY)+16)))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if eb != 0 {
		goto o
	}
	a4 = 24
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aZ)+16)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if ec != 0 {
		goto q
	}
	a6 = 24
r:
	if a3+a4 != a5+a6 {
		P = O
		goto e
	}
j:
	d2 = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if d2&-4294967296 != -523986010112 {
		goto s
	}
	cu = 0
t:
	f = cu + l3
	eP = *(*int32)(unsafe.Add(a, uint32(l1)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	at = *(*int32)(unsafe.Add(a, uint32(eQ)))
	cv = 25494368
	if uint32(at) < uint32(cv) {
		goto u
	}
	cw = cv
v:
	if uint32(at) < 25494080 {
		goto w
	}
	cx = cw
x:
	eR = base.I32_div_s(at-cx, int32(24))
	switch eR {
	case 0, 1, 8:
		goto y
	case 2, 3, 11:
		H = 2
		goto c
	case 4, 5, 6:
		goto z
	case 7, 9, 10, 13:
		goto A
	default:
	case 14:
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b
	return aX
e:
	dX = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if dX&-4294967296 != -523986010112 {
		goto C
	}
	a7 = 0
D:
	e = a7 + l3
	dY = *(*int64)(unsafe.Add(a, uint32(P)+24))
	if dY&-4294967296 != -523986010112 {
		goto E
	}
	d = 0
F:
	ed = *(*int32)(unsafe.Add(a, uint32(l1)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	Q = *(*int32)(unsafe.Add(a, uint32(ee)))
	a8 = 25494368
	if uint32(Q) < uint32(a8) {
		goto G
	}
	a9 = a8
H:
	if uint32(Q) < 25494080 {
		goto I
	}
	ba = a9
J:
	R = base.I32_div_s(Q-ba, int32(24))
	bb = 0
	if base.B2i32(8 < uint32(R))|base.B2i32(int32(1)<<(uint(R)%32)&259 == bb) == bb {
		goto K
	}
	switch R {
	case 0, 1, 8:
		goto a
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto O
	case 6:
		goto P
	case 7:
		goto Q
	default:
	case 11:
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if l0 == l1 {
		goto j
	}
	P = l1 + 16
	goto e
i:
	if base.I32_wrap_i64(aY) == base.I32_wrap_i64(aZ) {
		goto j
	}
	P = O
	goto e
o:
	a4 = 96
	goto p
q:
	a6 = 96
	goto r
C:
	a7 = base.I32_wrap_i64(dX)
	goto D
E:
	d = base.I32_wrap_i64(dY)
	goto F
G:
	a9 = 25494080
	goto H
I:
	ba = 25493792
	goto J
K:
	if l2 != 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return 1
S:
	base.MemoryCopy(m, e, d, l2)
	goto T
U:
	aX = a2
	goto d
a:
	goto U
Q:
	ao = e
	ap = d
	cm = l2
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int64)(unsafe.Add(a, uint32(ap)))
	C = base.I32_wrap_i64(int64(uint64(K)>>52)) & 2047
	if uint32(C) < 1023 {
		as = 0
		goto k
	}
	if 1082 < uint32(C) {
		as = 0
		goto k
	}
	aq = (C - 1023) & 65535
	cn = 52
	if 1076 <= uint32(C) {
		goto W
	}
	d1 = int64(uint64(K) >> (uint(base.I64_extend_i32_u(cn-aq)) % 64))
X:
	co = base.I32_wrap_i64(d1)
	cp = 1
	cq = cp << (uint(aq) % 32)
	if uint32(C) < 1031 {
		goto Y
	}
	ar = co
Z:
	if K < 0 {
		goto aa
	}
	cr = ar
ab:
	as = cr
k:
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(as)
	ct = cm - cs
	if ct != 0 {
		ao = ao + cs
		ap = ap + 8
		cm = ct
		goto V
	}
	goto a
P:
	aj = e
	ak = d
	ce = l2
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = *(*float32)(unsafe.Add(a, uint32(ak)))
	J = base.I64_reinterpret_f64(base.F64_promote_f32(fF))
	B = base.I32_wrap_i64(int64(uint64(J)>>52)) & 2047
	if uint32(B) < 1023 {
		an = 0
		goto l
	}
	if 1082 < uint32(B) {
		an = 0
		goto l
	}
	al = (B - 1023) & 65535
	cf = 52
	if 1076 <= uint32(B) {
		goto ad
	}
	d0 = int64(uint64(J) >> (uint(base.I64_extend_i32_u(cf-al)) % 64))
ae:
	cg = base.I32_wrap_i64(d0)
	ch = 1
	ci = ch << (uint(al) % 32)
	if uint32(B) < 1031 {
		goto af
	}
	am = cg
ag:
	if J < 0 {
		goto ah
	}
	cj = am
ai:
	an = cj
l:
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(an)
	cl = ce - ck
	if cl != 0 {
		aj = aj + ck
		ak = ak + 4
		ce = cl
		goto ac
	}
	goto a
R:
	ae = e
	af = d
	bY = l2
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	b0 = bZ << 16 & -2147483648
	x = bZ & 32767
	if x != 0 {
		goto ak
	}
	ag = b0
al:
	b5 = 0
	A = int32(uint32(ag)>>20) & 2047
	if base.B2i32(uint32(A) < 1023)|base.B2i32(1082 < uint32(A)) == b5 {
		goto am
	}
	cb = b5
an:
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(cb)
	cd = bY - cc
	if cd != 0 {
		ae = ae + cc
		af = af + 2
		bY = cd
		goto aj
	}
	goto a
L:
	bL = l2 & 7
	if 8 <= uint32(l2) {
		goto ao
	}
	bT = e
	bU = d
ap:
	ac = bT
	bV = bL
	ad = bU
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(eO)
	bW = 1
	bX = bV - bW
	if bX != 0 {
		ac = ac + bW
		bV = bX
		ad = ad + 2
		goto aq
	}
	goto a
M:
	by = l2 & 7
	if 8 <= uint32(l2) {
		goto ar
	}
	bG = e
	bH = d
as:
	Z = bG
	bI = by
	aa = bH
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(eF)
	bJ = 1
	bK = bI - bJ
	if bK != 0 {
		Z = Z + bJ
		bI = bK
		aa = aa + 2
		goto at
	}
	goto a
N:
	bn = l2 & 7
	if 8 <= uint32(l2) {
		goto au
	}
	bt = e
	bu = d
av:
	W = bt
	bv = bn
	X = bu
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(ew)
	bw = 1
	bx = bv - bw
	if bx != 0 {
		W = W + bw
		bv = bx
		X = X + 4
		goto aw
	}
	goto a
O:
	bc = l2 & 7
	if 8 <= uint32(l2) {
		goto ax
	}
	bi = e
	bj = d
ay:
	T = bi
	bk = bc
	U = bj
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(en)
	bl = 1
	bm = bk - bl
	if bm != 0 {
		T = T + bl
		bk = bm
		U = U + 4
		goto az
	}
	goto a
ax:
	g = e
	h = d
	bd = l2 & -8
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ef)
	be = 4
	eg = *(*int32)(unsafe.Add(a, uint32(h+be)))
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(eg)
	S = 8
	eh = *(*int32)(unsafe.Add(a, uint32(h+S)))
	*(*uint8)(unsafe.Add(a, uint32(g+2))) = uint8(eh)
	ei = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(ei)
	ej = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*uint8)(unsafe.Add(a, uint32(g+be))) = uint8(ej)
	ek = *(*int32)(unsafe.Add(a, uint32(h+20)))
	*(*uint8)(unsafe.Add(a, uint32(g+5))) = uint8(ek)
	el = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*uint8)(unsafe.Add(a, uint32(g+6))) = uint8(el)
	em = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*uint8)(unsafe.Add(a, uint32(g+7))) = uint8(em)
	bf = g + S
	bg = h + 32
	bh = bd - S
	if bh != 0 {
		g = bf
		h = bg
		bd = bh
		goto aA
	}
	if bc == 0 {
		goto a
	}
	bi = bf
	bj = bg
	goto ay
au:
	i = e
	j = d
	bo = l2 & -8
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(eo)
	bp = 4
	ep = *(*int32)(unsafe.Add(a, uint32(j+bp)))
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(ep)
	V = 8
	eq = *(*int32)(unsafe.Add(a, uint32(j+V)))
	*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(eq)
	er = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(er)
	es = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*uint8)(unsafe.Add(a, uint32(i+bp))) = uint8(es)
	et = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*uint8)(unsafe.Add(a, uint32(i+5))) = uint8(et)
	eu = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*uint8)(unsafe.Add(a, uint32(i+6))) = uint8(eu)
	ev = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*uint8)(unsafe.Add(a, uint32(i+7))) = uint8(ev)
	bq = i + V
	br = j + 32
	bs = bo - V
	if bs != 0 {
		i = bq
		j = br
		bo = bs
		goto aB
	}
	if bn == 0 {
		goto a
	}
	bt = bq
	bu = br
	goto av
ar:
	k = e
	l = d
	bz = l2 & -8
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ex)
	bA = 2
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l+bA))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(ey)
	bB = 4
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(l+bB))))
	*(*uint8)(unsafe.Add(a, uint32(k+bA))) = uint8(ez)
	bC = 6
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l+bC))))
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(eA)
	Y = 8
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l+Y))))
	*(*uint8)(unsafe.Add(a, uint32(k+bB))) = uint8(eB)
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l+10))))
	*(*uint8)(unsafe.Add(a, uint32(k+5))) = uint8(eC)
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l+12))))
	*(*uint8)(unsafe.Add(a, uint32(k+bC))) = uint8(eD)
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l+14))))
	*(*uint8)(unsafe.Add(a, uint32(k+7))) = uint8(eE)
	bD = k + Y
	bE = l + 16
	bF = bz - Y
	if bF != 0 {
		k = bD
		l = bE
		bz = bF
		goto aC
	}
	if by == 0 {
		goto a
	}
	bG = bD
	bH = bE
	goto as
ao:
	n = e
	o = d
	bM = l2 & -8
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(eG)
	bN = 2
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(o+bN))))
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(eH)
	bO = 4
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(o+bO))))
	*(*uint8)(unsafe.Add(a, uint32(n+bN))) = uint8(eI)
	bP = 6
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(o+bP))))
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(eJ)
	ab = 8
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(o+ab))))
	*(*uint8)(unsafe.Add(a, uint32(n+bO))) = uint8(eK)
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(o+10))))
	*(*uint8)(unsafe.Add(a, uint32(n+5))) = uint8(eL)
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(o+12))))
	*(*uint8)(unsafe.Add(a, uint32(n+bP))) = uint8(eM)
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(o+14))))
	*(*uint8)(unsafe.Add(a, uint32(n+7))) = uint8(eN)
	bQ = n + ab
	bR = o + 16
	bS = bM - ab
	if bS != 0 {
		n = bQ
		o = bR
		bM = bS
		goto aD
	}
	if bL == 0 {
		goto a
	}
	bT = bQ
	bU = bR
	goto ap
ak:
	b1 = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(x)))%32)) | int64(b0))
	if uint32(x) <= 1023 {
		goto aE
	}
	b3 = x
	b4 = b1
aF:
	ag = b4 + b3<<10
	goto al
aE:
	b2 = base.I32_clz(x) - 21
	b3 = x << (uint(b2) % 32)
	b4 = b1 - b2<<20
	goto aF
am:
	a0 = base.I64_extend_i32_u(ag) << 32
	ah = (A - 1023) & 65535
	b6 = 52
	if 1076 <= uint32(A) {
		goto aG
	}
	dZ = int64(uint64(a0) >> (uint(base.I64_extend_i32_u(b6-ah)) % 64))
aH:
	b7 = base.I32_wrap_i64(dZ)
	b8 = 1
	b9 = b8 << (uint(ah) % 32)
	if uint32(A) < 1031 {
		goto aI
	}
	ai = b7
aJ:
	if a0 < 0 {
		goto aK
	}
	ca = ai
aL:
	cb = ca
	goto an
aG:
	dZ = a0 << (uint(base.I64_extend_i32_u(ah-b6)) % 64)
	goto aH
aI:
	ai = int32(int64(b7&(b9-b8)) + int64(b9))
	goto aJ
aK:
	ca = 0 - ai
	goto aL
ad:
	d0 = J << (uint(base.I64_extend_i32_u(al-cf)) % 64)
	goto ae
af:
	am = int32(int64(cg&(ci-ch)) + int64(ci))
	goto ag
ah:
	cj = 0 - am
	goto ai
W:
	d1 = K << (uint(base.I64_extend_i32_u(aq-cn)) % 64)
	goto X
Y:
	ar = int32(int64(co&(cq-cp)) + int64(cq))
	goto Z
aa:
	cr = 0 - ar
	goto ab
s:
	cu = base.I32_wrap_i64(d2)
	goto t
c:
	eT = *(*int32)(unsafe.Add(a, uint32(l0)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT&-1048576)+32))
	y = l2 * H
	m.StepsLeft = b - 1
	cy = Fn1061(m, y)
	a = m.M
	b = m.StepsLeft
	if cy == 0 {
		goto aM
	}
	c = cy
aN:
	if y != 0 {
		goto aO
	}
aP:
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	av = *(*int32)(unsafe.Add(a, uint32(e3)))
	cC = 25494368
	if uint32(av) < uint32(cC) {
		goto aQ
	}
	cD = cC
aR:
	if uint32(av) < 25494080 {
		goto aS
	}
	cE = cD
aT:
	e4 = base.I32_div_s(av-cE, int32(24))
	switch e4 {
	case 0, 1, 8:
		goto b
	case 2:
		goto aU
	case 3:
		goto aV
	case 4:
		goto aW
	case 5:
		goto aX
	case 6:
		goto aY
	case 7:
		goto aZ
	default:
	case 11:
		goto a0
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
z:
	H = 4
	goto c
B:
	H = 16
	goto c
A:
	H = 8
	goto c
y:
	if l2 != 0 {
		goto a1
	}
a2:
	m.StepsLeft = b
	return 1
u:
	cw = 25494080
	goto v
w:
	cx = 25493792
	goto x
a1:
	eS = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	base.MemoryCopy(m, f, eS, l2)
	goto a2
aM:
	D = 0
	eV = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eV+172)))
	cA = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(cA)+68))
	if cz != eW {
		au = D
		goto f
	}
	eX = *(*int32)(unsafe.Add(a, uint32(cz)+112))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+968))
	if eY != 0 {
		au = D
		goto f
	}
	m.StepsLeft = b - 1
	Fn3511(m, cA+832)
	a = m.M
	b = m.StepsLeft
	switch D {
	case 0:
		goto a3
	case 1:
		goto a4
	case 2:
		goto a5
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if I == 0 {
		aX = D
		goto d
	}
	c = I
	goto aN
f:
	I = au
	goto g
a3:
	m.StepsLeft = b - 1
	e1 = Fn1061(m, y)
	a = m.M
	b = m.StepsLeft
	au = e1
	goto f
a5:
	m.StepsLeft = b - 1
	e0 = Fn1064(m, D, y)
	a = m.M
	b = m.StepsLeft
	I = e0
	goto g
a4:
	m.StepsLeft = b - 1
	eZ = Fn1063(m, y, 1)
	a = m.M
	b = m.StepsLeft
	I = eZ
	goto g
aO:
	d3 = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if d3&-4294967296 != -523986010112 {
		goto a6
	}
	cB = 0
a7:
	base.MemoryCopy(m, c, cB, y)
	goto aP
a6:
	cB = base.I32_wrap_i64(d3)
	goto a7
aQ:
	cD = 25494080
	goto aR
aS:
	cE = 25493792
	goto aT
a8:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
b:
	goto a8
aZ:
	aS = f
	aT = c
	dP = l2
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(aT)))
	G = base.I32_wrap_i64(int64(uint64(N)>>52)) & 2047
	if uint32(G) < 1023 {
		aW = 0
		goto m
	}
	if 1082 < uint32(G) {
		aW = 0
		goto m
	}
	aU = (G - 1023) & 65535
	dQ = 52
	if 1076 <= uint32(G) {
		goto ba
	}
	d6 = int64(uint64(N) >> (uint(base.I64_extend_i32_u(dQ-aU)) % 64))
bb:
	dR = base.I32_wrap_i64(d6)
	dS = 1
	dT = dS << (uint(aU) % 32)
	if uint32(G) < 1031 {
		goto bc
	}
	aV = dR
bd:
	if N < 0 {
		goto be
	}
	dU = aV
bf:
	aW = dU
m:
	dV = 1
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aW)
	dW = dP - dV
	if dW != 0 {
		aS = aS + dV
		aT = aT + 8
		dP = dW
		goto a9
	}
	goto b
aY:
	aN = f
	aO = c
	dH = l2
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = *(*float32)(unsafe.Add(a, uint32(aO)))
	L = base.I64_reinterpret_f64(base.F64_promote_f32(fG))
	F = base.I32_wrap_i64(int64(uint64(L)>>52)) & 2047
	if uint32(F) < 1023 {
		aR = 0
		goto n
	}
	if 1082 < uint32(F) {
		aR = 0
		goto n
	}
	aP = (F - 1023) & 65535
	dI = 52
	if 1076 <= uint32(F) {
		goto bh
	}
	d5 = int64(uint64(L) >> (uint(base.I64_extend_i32_u(dI-aP)) % 64))
bi:
	dJ = base.I32_wrap_i64(d5)
	dK = 1
	dL = dK << (uint(aP) % 32)
	if uint32(F) < 1031 {
		goto bj
	}
	aQ = dJ
bk:
	if L < 0 {
		goto bl
	}
	dM = aQ
bm:
	aR = dM
n:
	dN = 1
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(aR)
	dO = dH - dN
	if dO != 0 {
		aN = aN + dN
		aO = aO + 4
		dH = dO
		goto bg
	}
	goto b
a0:
	aI = f
	aJ = c
	dr = l2
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	dt = ds << 16 & -2147483648
	z = ds & 32767
	if z != 0 {
		goto bo
	}
	aK = dt
bp:
	dy = 0
	E = int32(uint32(aK)>>20) & 2047
	if base.B2i32(uint32(E) < 1023)|base.B2i32(1082 < uint32(E)) == dy {
		goto bq
	}
	dE = dy
br:
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(dE)
	dG = dr - dF
	if dG != 0 {
		aI = aI + dF
		aJ = aJ + 2
		dr = dG
		goto bn
	}
	goto b
aU:
	de = l2 & 7
	if 8 <= uint32(l2) {
		goto bs
	}
	dm = f
	dn = c
bt:
	aG = dm
	do = de
	aH = dn
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(fE)
	dp = 1
	dq = do - dp
	if dq != 0 {
		aG = aG + dp
		do = dq
		aH = aH + 2
		goto bu
	}
	goto b
aV:
	c1 = l2 & 7
	if 8 <= uint32(l2) {
		goto bv
	}
	c9 = f
	da = c
bw:
	aD = c9
	db = c1
	aE = da
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(fv)
	dc = 1
	dd = db - dc
	if dd != 0 {
		aD = aD + dc
		db = dd
		aE = aE + 2
		goto bx
	}
	goto b
aW:
	cQ = l2 & 7
	if 8 <= uint32(l2) {
		goto by
	}
	cW = f
	cX = c
bz:
	aA = cW
	cY = cQ
	aB = cX
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(fm)
	cZ = 1
	c0 = cY - cZ
	if c0 != 0 {
		aA = aA + cZ
		cY = c0
		aB = aB + 4
		goto bA
	}
	goto b
aX:
	cF = l2 & 7
	if 8 <= uint32(l2) {
		goto bB
	}
	cL = f
	cM = c
bC:
	ax = cL
	cN = cF
	ay = cM
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(fd)
	cO = 1
	cP = cN - cO
	if cP != 0 {
		ax = ax + cO
		cN = cP
		ay = ay + 4
		goto bD
	}
	goto b
bB:
	p = f
	q = c
	cG = l2 & -8
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(e5)
	cH = 4
	e6 = *(*int32)(unsafe.Add(a, uint32(q+cH)))
	*(*uint8)(unsafe.Add(a, uint32(p+1))) = uint8(e6)
	aw = 8
	e7 = *(*int32)(unsafe.Add(a, uint32(q+aw)))
	*(*uint8)(unsafe.Add(a, uint32(p+2))) = uint8(e7)
	e8 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*uint8)(unsafe.Add(a, uint32(p+3))) = uint8(e8)
	e9 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*uint8)(unsafe.Add(a, uint32(p+cH))) = uint8(e9)
	fa = *(*int32)(unsafe.Add(a, uint32(q+20)))
	*(*uint8)(unsafe.Add(a, uint32(p+5))) = uint8(fa)
	fb = *(*int32)(unsafe.Add(a, uint32(q+24)))
	*(*uint8)(unsafe.Add(a, uint32(p+6))) = uint8(fb)
	fc = *(*int32)(unsafe.Add(a, uint32(q+28)))
	*(*uint8)(unsafe.Add(a, uint32(p+7))) = uint8(fc)
	cI = p + aw
	cJ = q + 32
	cK = cG - aw
	if cK != 0 {
		p = cI
		q = cJ
		cG = cK
		goto bE
	}
	if cF == 0 {
		goto b
	}
	cL = cI
	cM = cJ
	goto bC
by:
	r = f
	s = c
	cR = l2 & -8
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(fe)
	cS = 4
	ff = *(*int32)(unsafe.Add(a, uint32(s+cS)))
	*(*uint8)(unsafe.Add(a, uint32(r+1))) = uint8(ff)
	az = 8
	fg = *(*int32)(unsafe.Add(a, uint32(s+az)))
	*(*uint8)(unsafe.Add(a, uint32(r+2))) = uint8(fg)
	fh = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*uint8)(unsafe.Add(a, uint32(r+3))) = uint8(fh)
	fi = *(*int32)(unsafe.Add(a, uint32(s+16)))
	*(*uint8)(unsafe.Add(a, uint32(r+cS))) = uint8(fi)
	fj = *(*int32)(unsafe.Add(a, uint32(s+20)))
	*(*uint8)(unsafe.Add(a, uint32(r+5))) = uint8(fj)
	fk = *(*int32)(unsafe.Add(a, uint32(s+24)))
	*(*uint8)(unsafe.Add(a, uint32(r+6))) = uint8(fk)
	fl = *(*int32)(unsafe.Add(a, uint32(s+28)))
	*(*uint8)(unsafe.Add(a, uint32(r+7))) = uint8(fl)
	cT = r + az
	cU = s + 32
	cV = cR - az
	if cV != 0 {
		r = cT
		s = cU
		cR = cV
		goto bF
	}
	if cQ == 0 {
		goto b
	}
	cW = cT
	cX = cU
	goto bz
bv:
	t = f
	u = c
	c2 = l2 & -8
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(fn)
	c3 = 2
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(u+c3))))
	*(*uint8)(unsafe.Add(a, uint32(t+1))) = uint8(fo)
	c4 = 4
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(u+c4))))
	*(*uint8)(unsafe.Add(a, uint32(t+c3))) = uint8(fp)
	c5 = 6
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(u+c5))))
	*(*uint8)(unsafe.Add(a, uint32(t+3))) = uint8(fq)
	aC = 8
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(u+aC))))
	*(*uint8)(unsafe.Add(a, uint32(t+c4))) = uint8(fr)
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(u+10))))
	*(*uint8)(unsafe.Add(a, uint32(t+5))) = uint8(fs)
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(u+12))))
	*(*uint8)(unsafe.Add(a, uint32(t+c5))) = uint8(ft)
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(u+14))))
	*(*uint8)(unsafe.Add(a, uint32(t+7))) = uint8(fu)
	c6 = t + aC
	c7 = u + 16
	c8 = c2 - aC
	if c8 != 0 {
		t = c6
		u = c7
		c2 = c8
		goto bG
	}
	if c1 == 0 {
		goto b
	}
	c9 = c6
	da = c7
	goto bw
bs:
	v = f
	w = c
	df = l2 & -8
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(fw)
	dg = 2
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(w+dg))))
	*(*uint8)(unsafe.Add(a, uint32(v+1))) = uint8(fx)
	dh = 4
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(w+dh))))
	*(*uint8)(unsafe.Add(a, uint32(v+dg))) = uint8(fy)
	di = 6
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(w+di))))
	*(*uint8)(unsafe.Add(a, uint32(v+3))) = uint8(fz)
	aF = 8
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(w+aF))))
	*(*uint8)(unsafe.Add(a, uint32(v+dh))) = uint8(fA)
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(w+10))))
	*(*uint8)(unsafe.Add(a, uint32(v+5))) = uint8(fB)
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(w+12))))
	*(*uint8)(unsafe.Add(a, uint32(v+di))) = uint8(fC)
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(w+14))))
	*(*uint8)(unsafe.Add(a, uint32(v+7))) = uint8(fD)
	dj = v + aF
	dk = w + 16
	dl = df - aF
	if dl != 0 {
		v = dj
		w = dk
		df = dl
		goto bH
	}
	if de == 0 {
		goto b
	}
	dm = dj
	dn = dk
	goto bt
bo:
	du = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(z)))%32)) | int64(dt))
	if uint32(z) <= 1023 {
		goto bI
	}
	dw = z
	dx = du
bJ:
	aK = dx + dw<<10
	goto bp
bI:
	dv = base.I32_clz(z) - 21
	dw = z << (uint(dv) % 32)
	dx = du - dv<<20
	goto bJ
bq:
	a1 = base.I64_extend_i32_u(aK) << 32
	aL = (E - 1023) & 65535
	dz = 52
	if 1076 <= uint32(E) {
		goto bK
	}
	d4 = int64(uint64(a1) >> (uint(base.I64_extend_i32_u(dz-aL)) % 64))
bL:
	dA = base.I32_wrap_i64(d4)
	dB = 1
	dC = dB << (uint(aL) % 32)
	if uint32(E) < 1031 {
		goto bM
	}
	aM = dA
bN:
	if a1 < 0 {
		goto bO
	}
	dD = aM
bP:
	dE = dD
	goto br
bK:
	d4 = a1 << (uint(base.I64_extend_i32_u(aL-dz)) % 64)
	goto bL
bM:
	aM = int32(int64(dA&(dC-dB)) + int64(dC))
	goto bN
bO:
	dD = 0 - aM
	goto bP
bh:
	d5 = L << (uint(base.I64_extend_i32_u(aP-dI)) % 64)
	goto bi
bj:
	aQ = int32(int64(dJ&(dL-dK)) + int64(dL))
	goto bk
bl:
	dM = 0 - aQ
	goto bm
ba:
	d6 = N << (uint(base.I64_extend_i32_u(aU-dQ)) % 64)
	goto bb
bc:
	aV = int32(int64(dR&(dT-dS)) + int64(dT))
	goto bd
be:
	dU = 0 - aV
	goto bf
}
func Fn6243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, a6, a7, T, a8, I, a9, J, ba, bb, bc, U, bd, K, be int64
	var L, bf int64
	var V, ed, ee, ef, eg, bg, eh, bh, bi, ei, bj, W, X, bk, e, d int32
	var ej, ek, Y, bl, bm, bn, x, bo, bp, g, h, bq, el, br, em, Z int32
	var en, bs, eo, bt, ep, eq, er, es, bu, bv, bw, bx, by, aa, ab, bz int32
	var et, bA, bB, i, j, bC, eu, bD, ev, ac, ew, bE, ex, bF, ey, ez int32
	var eA, eB, bG, bH, bI, bJ, bK, ad, ae, bL, eC, bM, bN, k, l, bO int32
	var eD, bP, eE, bQ, eF, bR, eG, af, eH, eI, eJ, eK, bS, bT, bU, bV int32
	var bW, ag, ah, bX, eL, bY, bZ, ai, aj, ak, b0, eM, b1, b2, b3, b4 int32
	var b5, b6, b7, n, o, b8, eN, b9, eO, ca, eP, cb, eQ, al, eR, eS int32
	var eT, eU, cc, am, an, cd, ce, cf, y, cg, ch, ci, cj, ao, ck, B int32
	var ap, cl, cm, cn, co, aq, cp, cq, cr, cs, ar, as, ct, C, at, cu int32
	var cv, cw, cx, au, cy, av, cz, aw, ax, cA, D, ay, cB, cC, cD, cE int32
	var az, cF, aA, cG, cH, cI, f, eV, eW, aB, cJ, cK, cL, N, cM, eX int32
	var eY, eZ, cN, e0, z, cO, O, e1, cP, cQ, e2, e3, e4, e5, e6, e7 int32
	var aC, P, c, cR, e8, e9, aD, cS, cT, cU, E, cV, p, q, cW, fa int32
	var cX, fb, aE, fc, cY, fd, cZ, fe, ff, fg, fh, c0, c1, c2, c3, c4 int32
	var aF, aG, c5, fi, c6, c7, r, s, c8, fj, c9, fk, aH, fl, da, fm int32
	var db, fn, fo, fp, fq, dc, dd, de, df, dg, aI, aJ, dh, fr, di, dj int32
	var t, u, dk, fs, dl, ft, dm, fu, dn, fv, aK, fw, fx, fy, fz, do int32
	var dp, dq, dr, ds, aL, aM, dt, fA, du, dv, aN, aO, aP, dw, fB, dx int32
	var dy, dz, dA, dB, dC, dD, v, w, dE, fC, dF, fD, dG, fE, dH, fF int32
	var aQ, fG, fH, fI, fJ, dI, aR, aS, dJ, dK, dL, A, dM, dN, dO, dP int32
	var aT, dQ, F, aU, dR, dS, dT, dU, aV, dV, dW, dX, dY, aW, aX, dZ int32
	var G, aY, d0, d1, d2, d3, aZ, d4, a0, d5, a1, a2, d6, H, a3, d7 int32
	var d8, d9, ea, a4, eb, a5, ec, Q int32
	var fK, fL float32
	if l2 == 0 {
		goto n
	}
	R = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if R&-4294967296 != -498216206336 {
		goto g
	}
	V = l1 + 16
	S = *(*int64)(unsafe.Add(a, uint32(V)))
	if S&-4294967296 != -498216206336 {
		goto g
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed-16))))
	if ee&8 == 0 {
		goto h
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef-16))))
	if eg&8 == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(R)+16)))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if eh != 0 {
		goto o
	}
	bh = 24
p:
	bi = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(S)+16)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if ei != 0 {
		goto q
	}
	bj = 24
r:
	if bg+bh != bi+bj {
		W = V
		goto d
	}
i:
	cH = 1
	bb = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if bb&-4294967296 != -523986010112 {
		goto s
	}
	cI = 0
t:
	f = l3<<(uint(cH)%32) + cI
	eV = *(*int32)(unsafe.Add(a, uint32(l1)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	aB = *(*int32)(unsafe.Add(a, uint32(eW)))
	cJ = 25494368
	if uint32(aB) < uint32(cJ) {
		goto u
	}
	cK = cJ
v:
	if uint32(aB) < 25494080 {
		goto w
	}
	cL = cK
x:
	N = base.I32_div_s(aB-cL, int32(24))
	if N&-2 == 2 {
		goto y
	}
	if base.B2i32(int32(base.Ui32(int32(28671))>>(uint(N)%32))&1 == 0)|base.B2i32(14 < uint32(N)) != 0 {
		goto z
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY&-1048576)+32))
	cN = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[69])))
	z = e0 * l2
	m.StepsLeft = b - 1
	cO = Fn1061(m, z)
	a = m.M
	b = m.StepsLeft
	if cO == cN {
		goto A
	}
	c = cO
B:
	if z != 0 {
		goto C
	}
D:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	aD = *(*int32)(unsafe.Add(a, uint32(e9)))
	cS = 25494368
	if uint32(aD) < uint32(cS) {
		goto E
	}
	cT = cS
F:
	if uint32(aD) < 25494080 {
		goto G
	}
	cU = cT
H:
	E = base.I32_div_s(aD-cU, int32(24))
	switch E {
	case 0:
		goto I
	case 1, 8:
		goto J
	case 2, 3:
		goto a
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	case 7:
		goto N
	default:
	case 11:
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b
	return 1
z:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return Q
d:
	X = 1
	a6 = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if a6&-4294967296 != -523986010112 {
		goto P
	}
	bk = 0
Q:
	e = l3<<(uint(X)%32) + bk
	a7 = *(*int64)(unsafe.Add(a, uint32(W)+24))
	if a7&-4294967296 != -523986010112 {
		goto R
	}
	d = 0
S:
	ej = *(*int32)(unsafe.Add(a, uint32(l1)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	Y = *(*int32)(unsafe.Add(a, uint32(ek)))
	bl = 25494368
	if uint32(Y) < uint32(bl) {
		goto T
	}
	bm = bl
U:
	if uint32(Y) < 25494080 {
		goto V
	}
	bn = bm
W:
	x = base.I32_div_s(Y-bn, int32(24))
	if x&-2 == 2 {
		goto X
	}
	switch x {
	case 0:
		goto Y
	case 1, 8:
		goto Z
	case 2, 3:
		goto b
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto ac
	case 7:
		goto ad
	default:
	case 11:
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if base.I32_wrap_i64(R) == base.I32_wrap_i64(S) {
		goto i
	}
	W = V
	goto d
g:
	if l0 == l1 {
		goto i
	}
	W = l1 + 16
	goto d
o:
	bh = 96
	goto p
q:
	bj = 96
	goto r
P:
	bk = base.I32_wrap_i64(a6)
	goto Q
R:
	d = base.I32_wrap_i64(a7)
	goto S
T:
	bm = 25494080
	goto U
V:
	bn = 25493792
	goto W
X:
	bo = l2 << 1
	if bo == 0 {
		Q = X
		goto c
	}
	base.MemoryCopy(m, e, d, bo)
	m.StepsLeft = b
	return 1
af:
	Q = X
	goto c
b:
	goto af
ad:
	aw = e
	ax = d
	cA = l2
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int64)(unsafe.Add(a, uint32(ax)))
	D = base.I32_wrap_i64(int64(uint64(J)>>52)) & 2047
	if uint32(D) < 1023 {
		aA = 0
		goto j
	}
	if 1090 < uint32(D) {
		aA = 0
		goto j
	}
	ay = (D - 1023) & 65535
	cB = 52
	if 1076 <= uint32(D) {
		goto ah
	}
	ba = int64(uint64(J) >> (uint(base.I64_extend_i32_u(cB-ay)) % 64))
ai:
	cC = base.I32_wrap_i64(ba)
	cD = 1
	cE = cD << (uint(ay) % 32)
	if uint32(D) < 1039 {
		goto aj
	}
	az = cC
ak:
	if J < 0 {
		goto al
	}
	cF = az
am:
	aA = cF
j:
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(aA)
	cG = cA - 1
	if cG != 0 {
		aw = aw + 2
		ax = ax + 8
		cA = cG
		goto ag
	}
	goto b
ac:
	ar = e
	as = d
	ct = l2
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = *(*float32)(unsafe.Add(a, uint32(as)))
	I = base.I64_reinterpret_f64(base.F64_promote_f32(fK))
	C = base.I32_wrap_i64(int64(uint64(I)>>52)) & 2047
	if uint32(C) < 1023 {
		av = 0
		goto k
	}
	if 1090 < uint32(C) {
		av = 0
		goto k
	}
	at = (C - 1023) & 65535
	cu = 52
	if 1076 <= uint32(C) {
		goto ao
	}
	a9 = int64(uint64(I) >> (uint(base.I64_extend_i32_u(cu-at)) % 64))
ap:
	cv = base.I32_wrap_i64(a9)
	cw = 1
	cx = cw << (uint(at) % 32)
	if uint32(C) < 1039 {
		goto aq
	}
	au = cv
ar:
	if I < 0 {
		goto as
	}
	cy = au
at:
	av = cy
k:
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(av)
	cz = ct - 1
	if cz != 0 {
		ar = ar + 2
		as = as + 4
		ct = cz
		goto an
	}
	goto b
ae:
	am = e
	an = d
	cd = l2
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	cf = ce << 16 & -2147483648
	y = ce & 32767
	if y != 0 {
		goto av
	}
	ao = cf
aw:
	ck = 0
	B = int32(uint32(ao)>>20) & 2047
	if base.B2i32(uint32(B) < 1023)|base.B2i32(1090 < uint32(B)) == ck {
		goto ax
	}
	cq = ck
ay:
	cr = 2
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(cq)
	cs = cd - 1
	if cs != 0 {
		am = am + cr
		an = an + cr
		cd = cs
		goto au
	}
	goto b
Y:
	ai = (l2 - x) & 7
	if ai == 0 {
		goto az
	}
	aj = e
	ak = d
	b0 = ai
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(eM)
	b1 = 1
	b2 = ak + b1
	b3 = aj + 2
	b4 = b0 - b1
	if b4 != 0 {
		aj = b3
		ak = b2
		b0 = b4
		goto aA
	}
	b5 = b3
	b6 = b2
	b7 = x + ai
aB:
	if 4294967288 < uint32(x-l2) {
		goto b
	}
	n = b5
	o = b6
	b8 = l2 - b7
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(eN)
	b9 = 2
	eO = int32(*(*int8)(unsafe.Add(a, uint32(o+1))))
	*(*uint16)(unsafe.Add(a, uint32(n+b9))) = uint16(eO)
	ca = 4
	eP = int32(*(*int8)(unsafe.Add(a, uint32(o+b9))))
	*(*uint16)(unsafe.Add(a, uint32(n+ca))) = uint16(eP)
	cb = 6
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(o+3))))
	*(*uint16)(unsafe.Add(a, uint32(n+cb))) = uint16(eQ)
	al = 8
	eR = int32(*(*int8)(unsafe.Add(a, uint32(o+ca))))
	*(*uint16)(unsafe.Add(a, uint32(n+al))) = uint16(eR)
	eS = int32(*(*int8)(unsafe.Add(a, uint32(o+5))))
	*(*uint16)(unsafe.Add(a, uint32(n+10))) = uint16(eS)
	eT = int32(*(*int8)(unsafe.Add(a, uint32(o+cb))))
	*(*uint16)(unsafe.Add(a, uint32(n+12))) = uint16(eT)
	eU = int32(*(*int8)(unsafe.Add(a, uint32(o+7))))
	*(*uint16)(unsafe.Add(a, uint32(n+14))) = uint16(eU)
	cc = b8 - al
	if cc != 0 {
		n = n + 16
		o = o + al
		b8 = cc
		goto aC
	}
	goto b
Z:
	bN = l2 & 7
	if 8 <= uint32(l2) {
		goto aD
	}
	bV = e
	bW = d
aE:
	ag = bV
	ah = bW
	bX = bN
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(eL)
	bY = 1
	bZ = bX - bY
	if bZ != 0 {
		ag = ag + 2
		ah = ah + bY
		bX = bZ
		goto aF
	}
	goto b
aa:
	bB = l2 & 7
	if 8 <= uint32(l2) {
		goto aG
	}
	bJ = e
	bK = d
aH:
	ad = bJ
	ae = bK
	bL = bB
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(eC)
	bM = bL - 1
	if bM != 0 {
		ad = ad + 2
		ae = ae + 4
		bL = bM
		goto aI
	}
	goto b
ab:
	bp = l2 & 7
	if 8 <= uint32(l2) {
		goto aJ
	}
	bx = e
	by = d
aK:
	aa = bx
	ab = by
	bz = bp
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(et)
	bA = bz - 1
	if bA != 0 {
		aa = aa + 2
		ab = ab + 4
		bz = bA
		goto aL
	}
	goto b
aJ:
	g = e
	h = d
	bq = l2 & -8
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(el)
	br = 4
	em = *(*int32)(unsafe.Add(a, uint32(h+br)))
	*(*uint16)(unsafe.Add(a, uint32(g+2))) = uint16(em)
	Z = 8
	en = *(*int32)(unsafe.Add(a, uint32(h+Z)))
	*(*uint16)(unsafe.Add(a, uint32(g+br))) = uint16(en)
	bs = 12
	eo = *(*int32)(unsafe.Add(a, uint32(h+bs)))
	*(*uint16)(unsafe.Add(a, uint32(g+6))) = uint16(eo)
	bt = 16
	ep = *(*int32)(unsafe.Add(a, uint32(h+bt)))
	*(*uint16)(unsafe.Add(a, uint32(g+Z))) = uint16(ep)
	eq = *(*int32)(unsafe.Add(a, uint32(h+20)))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(eq)
	er = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*uint16)(unsafe.Add(a, uint32(g+bs))) = uint16(er)
	es = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*uint16)(unsafe.Add(a, uint32(g+14))) = uint16(es)
	bu = g + bt
	bv = h + 32
	bw = bq - Z
	if bw != 0 {
		g = bu
		h = bv
		bq = bw
		goto aM
	}
	if bp == 0 {
		goto b
	}
	bx = bu
	by = bv
	goto aK
aG:
	i = e
	j = d
	bC = l2 & -8
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(eu)
	bD = 4
	ev = *(*int32)(unsafe.Add(a, uint32(j+bD)))
	*(*uint16)(unsafe.Add(a, uint32(i+2))) = uint16(ev)
	ac = 8
	ew = *(*int32)(unsafe.Add(a, uint32(j+ac)))
	*(*uint16)(unsafe.Add(a, uint32(i+bD))) = uint16(ew)
	bE = 12
	ex = *(*int32)(unsafe.Add(a, uint32(j+bE)))
	*(*uint16)(unsafe.Add(a, uint32(i+6))) = uint16(ex)
	bF = 16
	ey = *(*int32)(unsafe.Add(a, uint32(j+bF)))
	*(*uint16)(unsafe.Add(a, uint32(i+ac))) = uint16(ey)
	ez = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*uint16)(unsafe.Add(a, uint32(i+10))) = uint16(ez)
	eA = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*uint16)(unsafe.Add(a, uint32(i+bE))) = uint16(eA)
	eB = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*uint16)(unsafe.Add(a, uint32(i+14))) = uint16(eB)
	bG = i + bF
	bH = j + 32
	bI = bC - ac
	if bI != 0 {
		i = bG
		j = bH
		bC = bI
		goto aN
	}
	if bB == 0 {
		goto b
	}
	bJ = bG
	bK = bH
	goto aH
aD:
	k = e
	l = d
	bO = l2 & -8
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(eD)
	bP = 2
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	*(*uint16)(unsafe.Add(a, uint32(k+bP))) = uint16(eE)
	bQ = 4
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l+bP))))
	*(*uint16)(unsafe.Add(a, uint32(k+bQ))) = uint16(eF)
	bR = 6
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	*(*uint16)(unsafe.Add(a, uint32(k+bR))) = uint16(eG)
	af = 8
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l+bQ))))
	*(*uint16)(unsafe.Add(a, uint32(k+af))) = uint16(eH)
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	*(*uint16)(unsafe.Add(a, uint32(k+10))) = uint16(eI)
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+bR))))
	*(*uint16)(unsafe.Add(a, uint32(k+12))) = uint16(eJ)
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	*(*uint16)(unsafe.Add(a, uint32(k+14))) = uint16(eK)
	bS = k + 16
	bT = l + af
	bU = bO - af
	if bU != 0 {
		k = bS
		l = bT
		bO = bU
		goto aO
	}
	if bN == 0 {
		goto b
	}
	bV = bS
	bW = bT
	goto aE
az:
	b5 = e
	b6 = d
	b7 = x
	goto aB
av:
	cg = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(y)))%32)) | int64(cf))
	if uint32(y) <= 1023 {
		goto aP
	}
	ci = y
	cj = cg
aQ:
	ao = cj + ci<<10
	goto aw
aP:
	ch = base.I32_clz(y) - 21
	ci = y << (uint(ch) % 32)
	cj = cg - ch<<20
	goto aQ
ax:
	T = base.I64_extend_i32_u(ao) << 32
	ap = (B - 1023) & 65535
	cl = 52
	if 1076 <= uint32(B) {
		goto aR
	}
	a8 = int64(uint64(T) >> (uint(base.I64_extend_i32_u(cl-ap)) % 64))
aS:
	cm = base.I32_wrap_i64(a8)
	cn = 1
	co = cn << (uint(ap) % 32)
	if uint32(B) < 1039 {
		goto aT
	}
	aq = cm
aU:
	if T < 0 {
		goto aV
	}
	cp = aq
aW:
	cq = cp
	goto ay
aR:
	a8 = T << (uint(base.I64_extend_i32_u(ap-cl)) % 64)
	goto aS
aT:
	aq = int32(int64(cm&(co-cn)) + int64(co))
	goto aU
aV:
	cp = 0 - aq
	goto aW
ao:
	a9 = I << (uint(base.I64_extend_i32_u(at-cu)) % 64)
	goto ap
aq:
	au = int32(int64(cv&(cx-cw)) + int64(cx))
	goto ar
as:
	cy = 0 - au
	goto at
ah:
	ba = J << (uint(base.I64_extend_i32_u(ay-cB)) % 64)
	goto ai
aj:
	az = int32(int64(cC&(cE-cD)) + int64(cE))
	goto ak
al:
	cF = 0 - az
	goto am
s:
	cI = base.I32_wrap_i64(bb)
	goto t
u:
	cK = 25494080
	goto v
w:
	cL = 25493792
	goto x
y:
	cM = l2 << 1
	if cM == 0 {
		Q = cH
		goto c
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	base.MemoryCopy(m, f, eX, cM)
	m.StepsLeft = b
	return 1
A:
	O = 0
	e1 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(e1+172)))
	cQ = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e2 = *(*int32)(unsafe.Add(a, uint32(cQ)+68))
	if cP != e2 {
		aC = O
		goto e
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(cP)+112))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+968))
	if e4 != 0 {
		aC = O
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, cQ+832)
	a = m.M
	b = m.StepsLeft
	switch O {
	case 0:
		goto aX
	case 1:
		goto aY
	case 2:
		goto aZ
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if P == 0 {
		Q = cN
		goto c
	}
	c = P
	goto B
e:
	P = aC
	goto f
aX:
	m.StepsLeft = b - 1
	e7 = Fn1061(m, z)
	a = m.M
	b = m.StepsLeft
	aC = e7
	goto e
aZ:
	m.StepsLeft = b - 1
	e6 = Fn1064(m, O, z)
	a = m.M
	b = m.StepsLeft
	P = e6
	goto f
aY:
	m.StepsLeft = b - 1
	e5 = Fn1063(m, z, 1)
	a = m.M
	b = m.StepsLeft
	P = e5
	goto f
C:
	bc = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if bc&-4294967296 != -523986010112 {
		goto a0
	}
	cR = 0
a1:
	base.MemoryCopy(m, c, cR, z)
	goto D
a0:
	cR = base.I32_wrap_i64(bc)
	goto a1
E:
	cT = 25494080
	goto F
G:
	cU = 25493792
	goto H
a2:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
a:
	goto a2
N:
	a1 = f
	a2 = c
	d6 = l2
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int64)(unsafe.Add(a, uint32(a2)))
	H = base.I32_wrap_i64(int64(uint64(L)>>52)) & 2047
	if uint32(H) < 1023 {
		a5 = 0
		goto l
	}
	if 1090 < uint32(H) {
		a5 = 0
		goto l
	}
	a3 = (H - 1023) & 65535
	d7 = 52
	if 1076 <= uint32(H) {
		goto a4
	}
	bf = int64(uint64(L) >> (uint(base.I64_extend_i32_u(d7-a3)) % 64))
a5:
	d8 = base.I32_wrap_i64(bf)
	d9 = 1
	ea = d9 << (uint(a3) % 32)
	if uint32(H) < 1039 {
		goto a6
	}
	a4 = d8
a7:
	if L < 0 {
		goto a8
	}
	eb = a4
a9:
	a5 = eb
l:
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(a5)
	ec = d6 - 1
	if ec != 0 {
		a1 = a1 + 2
		a2 = a2 + 8
		d6 = ec
		goto a3
	}
	goto a
M:
	aW = f
	aX = c
	dZ = l2
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = *(*float32)(unsafe.Add(a, uint32(aX)))
	K = base.I64_reinterpret_f64(base.F64_promote_f32(fL))
	G = base.I32_wrap_i64(int64(uint64(K)>>52)) & 2047
	if uint32(G) < 1023 {
		a0 = 0
		goto m
	}
	if 1090 < uint32(G) {
		a0 = 0
		goto m
	}
	aY = (G - 1023) & 65535
	d0 = 52
	if 1076 <= uint32(G) {
		goto bb
	}
	be = int64(uint64(K) >> (uint(base.I64_extend_i32_u(d0-aY)) % 64))
bc:
	d1 = base.I32_wrap_i64(be)
	d2 = 1
	d3 = d2 << (uint(aY) % 32)
	if uint32(G) < 1039 {
		goto bd
	}
	aZ = d1
be:
	if K < 0 {
		goto bf
	}
	d4 = aZ
bg:
	a0 = d4
m:
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(a0)
	d5 = dZ - 1
	if d5 != 0 {
		aW = aW + 2
		aX = aX + 4
		dZ = d5
		goto ba
	}
	goto a
O:
	aR = f
	aS = c
	dJ = l2
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	dL = dK << 16 & -2147483648
	A = dK & 32767
	if A != 0 {
		goto bi
	}
	aT = dL
bj:
	dQ = 0
	F = int32(uint32(aT)>>20) & 2047
	if base.B2i32(uint32(F) < 1023)|base.B2i32(1090 < uint32(F)) == dQ {
		goto bk
	}
	dW = dQ
bl:
	dX = 2
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(dW)
	dY = dJ - 1
	if dY != 0 {
		aR = aR + dX
		aS = aS + dX
		dJ = dY
		goto bh
	}
	goto a
I:
	aN = (l2 - E) & 7
	if aN == 0 {
		goto bm
	}
	aO = f
	aP = c
	dw = aN
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	*(*uint16)(unsafe.Add(a, uint32(aO))) = uint16(fB)
	dx = 1
	dy = aP + dx
	dz = aO + 2
	dA = dw - dx
	if dA != 0 {
		aO = dz
		aP = dy
		dw = dA
		goto bn
	}
	dB = dz
	dC = dy
	dD = E + aN
bo:
	if 4294967288 < uint32(E-l2) {
		goto a
	}
	v = dB
	w = dC
	dE = l2 - dD
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(fC)
	dF = 2
	fD = int32(*(*int8)(unsafe.Add(a, uint32(w+1))))
	*(*uint16)(unsafe.Add(a, uint32(v+dF))) = uint16(fD)
	dG = 4
	fE = int32(*(*int8)(unsafe.Add(a, uint32(w+dF))))
	*(*uint16)(unsafe.Add(a, uint32(v+dG))) = uint16(fE)
	dH = 6
	fF = int32(*(*int8)(unsafe.Add(a, uint32(w+3))))
	*(*uint16)(unsafe.Add(a, uint32(v+dH))) = uint16(fF)
	aQ = 8
	fG = int32(*(*int8)(unsafe.Add(a, uint32(w+dG))))
	*(*uint16)(unsafe.Add(a, uint32(v+aQ))) = uint16(fG)
	fH = int32(*(*int8)(unsafe.Add(a, uint32(w+5))))
	*(*uint16)(unsafe.Add(a, uint32(v+10))) = uint16(fH)
	fI = int32(*(*int8)(unsafe.Add(a, uint32(w+dH))))
	*(*uint16)(unsafe.Add(a, uint32(v+12))) = uint16(fI)
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(w+7))))
	*(*uint16)(unsafe.Add(a, uint32(v+14))) = uint16(fJ)
	dI = dE - aQ
	if dI != 0 {
		v = v + 16
		w = w + aQ
		dE = dI
		goto bp
	}
	goto a
J:
	dj = l2 & 7
	if 8 <= uint32(l2) {
		goto bq
	}
	dr = f
	ds = c
br:
	aL = dr
	aM = ds
	dt = dj
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(fA)
	du = 1
	dv = dt - du
	if dv != 0 {
		aL = aL + 2
		aM = aM + du
		dt = dv
		goto bs
	}
	goto a
K:
	c7 = l2 & 7
	if 8 <= uint32(l2) {
		goto bt
	}
	df = f
	dg = c
bu:
	aI = df
	aJ = dg
	dh = c7
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(fr)
	di = dh - 1
	if di != 0 {
		aI = aI + 2
		aJ = aJ + 4
		dh = di
		goto bv
	}
	goto a
L:
	cV = l2 & 7
	if 8 <= uint32(l2) {
		goto bw
	}
	c3 = f
	c4 = c
bx:
	aF = c3
	aG = c4
	c5 = cV
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(fi)
	c6 = c5 - 1
	if c6 != 0 {
		aF = aF + 2
		aG = aG + 4
		c5 = c6
		goto by
	}
	goto a
bw:
	p = f
	q = c
	cW = l2 & -8
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(fa)
	cX = 4
	fb = *(*int32)(unsafe.Add(a, uint32(q+cX)))
	*(*uint16)(unsafe.Add(a, uint32(p+2))) = uint16(fb)
	aE = 8
	fc = *(*int32)(unsafe.Add(a, uint32(q+aE)))
	*(*uint16)(unsafe.Add(a, uint32(p+cX))) = uint16(fc)
	cY = 12
	fd = *(*int32)(unsafe.Add(a, uint32(q+cY)))
	*(*uint16)(unsafe.Add(a, uint32(p+6))) = uint16(fd)
	cZ = 16
	fe = *(*int32)(unsafe.Add(a, uint32(q+cZ)))
	*(*uint16)(unsafe.Add(a, uint32(p+aE))) = uint16(fe)
	ff = *(*int32)(unsafe.Add(a, uint32(q+20)))
	*(*uint16)(unsafe.Add(a, uint32(p+10))) = uint16(ff)
	fg = *(*int32)(unsafe.Add(a, uint32(q+24)))
	*(*uint16)(unsafe.Add(a, uint32(p+cY))) = uint16(fg)
	fh = *(*int32)(unsafe.Add(a, uint32(q+28)))
	*(*uint16)(unsafe.Add(a, uint32(p+14))) = uint16(fh)
	c0 = p + cZ
	c1 = q + 32
	c2 = cW - aE
	if c2 != 0 {
		p = c0
		q = c1
		cW = c2
		goto bz
	}
	if cV == 0 {
		goto a
	}
	c3 = c0
	c4 = c1
	goto bx
bt:
	r = f
	s = c
	c8 = l2 & -8
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(fj)
	c9 = 4
	fk = *(*int32)(unsafe.Add(a, uint32(s+c9)))
	*(*uint16)(unsafe.Add(a, uint32(r+2))) = uint16(fk)
	aH = 8
	fl = *(*int32)(unsafe.Add(a, uint32(s+aH)))
	*(*uint16)(unsafe.Add(a, uint32(r+c9))) = uint16(fl)
	da = 12
	fm = *(*int32)(unsafe.Add(a, uint32(s+da)))
	*(*uint16)(unsafe.Add(a, uint32(r+6))) = uint16(fm)
	db = 16
	fn = *(*int32)(unsafe.Add(a, uint32(s+db)))
	*(*uint16)(unsafe.Add(a, uint32(r+aH))) = uint16(fn)
	fo = *(*int32)(unsafe.Add(a, uint32(s+20)))
	*(*uint16)(unsafe.Add(a, uint32(r+10))) = uint16(fo)
	fp = *(*int32)(unsafe.Add(a, uint32(s+24)))
	*(*uint16)(unsafe.Add(a, uint32(r+da))) = uint16(fp)
	fq = *(*int32)(unsafe.Add(a, uint32(s+28)))
	*(*uint16)(unsafe.Add(a, uint32(r+14))) = uint16(fq)
	dc = r + db
	dd = s + 32
	de = c8 - aH
	if de != 0 {
		r = dc
		s = dd
		c8 = de
		goto bA
	}
	if c7 == 0 {
		goto a
	}
	df = dc
	dg = dd
	goto bu
bq:
	t = f
	u = c
	dk = l2 & -8
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(fs)
	dl = 2
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	*(*uint16)(unsafe.Add(a, uint32(t+dl))) = uint16(ft)
	dm = 4
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(u+dl))))
	*(*uint16)(unsafe.Add(a, uint32(t+dm))) = uint16(fu)
	dn = 6
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	*(*uint16)(unsafe.Add(a, uint32(t+dn))) = uint16(fv)
	aK = 8
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(u+dm))))
	*(*uint16)(unsafe.Add(a, uint32(t+aK))) = uint16(fw)
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(u+5))))
	*(*uint16)(unsafe.Add(a, uint32(t+10))) = uint16(fx)
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(u+dn))))
	*(*uint16)(unsafe.Add(a, uint32(t+12))) = uint16(fy)
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(u+7))))
	*(*uint16)(unsafe.Add(a, uint32(t+14))) = uint16(fz)
	do = t + 16
	dp = u + aK
	dq = dk - aK
	if dq != 0 {
		t = do
		u = dp
		dk = dq
		goto bB
	}
	if dj == 0 {
		goto a
	}
	dr = do
	ds = dp
	goto br
bm:
	dB = f
	dC = c
	dD = E
	goto bo
bi:
	dM = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(A)))%32)) | int64(dL))
	if uint32(A) <= 1023 {
		goto bC
	}
	dO = A
	dP = dM
bD:
	aT = dP + dO<<10
	goto bj
bC:
	dN = base.I32_clz(A) - 21
	dO = A << (uint(dN) % 32)
	dP = dM - dN<<20
	goto bD
bk:
	U = base.I64_extend_i32_u(aT) << 32
	aU = (F - 1023) & 65535
	dR = 52
	if 1076 <= uint32(F) {
		goto bE
	}
	bd = int64(uint64(U) >> (uint(base.I64_extend_i32_u(dR-aU)) % 64))
bF:
	dS = base.I32_wrap_i64(bd)
	dT = 1
	dU = dT << (uint(aU) % 32)
	if uint32(F) < 1039 {
		goto bG
	}
	aV = dS
bH:
	if U < 0 {
		goto bI
	}
	dV = aV
bJ:
	dW = dV
	goto bl
bE:
	bd = U << (uint(base.I64_extend_i32_u(aU-dR)) % 64)
	goto bF
bG:
	aV = int32(int64(dS&(dU-dT)) + int64(dU))
	goto bH
bI:
	dV = 0 - aV
	goto bJ
bb:
	be = K << (uint(base.I64_extend_i32_u(aY-d0)) % 64)
	goto bc
bd:
	aZ = int32(int64(d1&(d3-d2)) + int64(d3))
	goto be
bf:
	d4 = 0 - aZ
	goto bg
a4:
	bf = L << (uint(base.I64_extend_i32_u(a3-d7)) % 64)
	goto a5
a6:
	a4 = int32(int64(d8&(ea-d9)) + int64(ea))
	goto a7
a8:
	eb = 0 - a4
	goto a9
}
func Fn6246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, S, d4, d5, d6, d7, a6, d8, a7, a8, d9, a9, T, ba, e, d int32
	var ea, eb, U, bb, bc, bd, x, be, bf, g, h, bg, ec, bh, ed, V int32
	var ee, bi, ef, bj, eg, eh, ei, ej, bk, bl, bm, bn, bo, W, X, bp int32
	var ek, bq, br, i, j, bs, el, bt, em, Y, en, bu, eo, bv, ep, eq int32
	var er, es, bw, bx, by, bz, bA, Z, aa, bB, et, bC, bD, k, l, bE int32
	var eu, bF, ev, ab, ew, ex, ey, ez, eA, eB, bG, bH, bI, bJ, bK, ac int32
	var ad, bL, eC, bM, bN, ae, af, ag, bO, eD, bP, bQ, bR, bS, bT, bU int32
	var bV, n, o, bW, eE, bX, eF, ah, eG, eH, eI, eJ, eK, eL, bY, ai int32
	var aj, bZ, b0, b1, y, b2, b3, b4, b5, ak, b6, B, al, b7, b8, b9 int32
	var ca, am, cb, cc, cd, an, ao, ce, C, ap, cf, cg, ch, ci, aq, cj int32
	var ar, ck, cl, as, at, cm, D, au, cn, co, cp, cq, av, cr, aw, cs int32
	var ct, f, eM, eN, ax, cu, cv, cw, K, cx, eO, eP, eQ, cy, eR, z int32
	var cz, L, eS, cA, cB, eT, eU, eV, eW, eX, eY, ay, N, c, cC, eZ int32
	var e0, az, cD, cE, cF, E, cG, p, q, cH, e1, cI, e2, aA, e3, cJ int32
	var e4, cK, e5, e6, e7, e8, cL, cM, cN, cO, cP, aB, aC, cQ, e9, cR int32
	var cS, r, s, cT, fa, cU, fb, aD, fc, cV, fd, cW, fe, ff, fg, fh int32
	var cX, cY, cZ, c0, c1, aE, aF, c2, fi, c3, c4, t, u, c5, fj, c6 int32
	var fk, aG, fl, fm, fn, fo, fp, fq, c7, c8, c9, da, db, aH, aI, dc int32
	var fr, dd, de, aJ, aK, aL, df, fs, dg, dh, di, dj, dk, dl, dm, v int32
	var w, dn, ft, do, fu, aM, fv, fw, fx, fy, fz, fA, dp, aN, aO, dq int32
	var dr, ds, A, dt, du, dv, dw, aP, dx, F, aQ, dy, dz, dA, dB, aR int32
	var dC, dD, dE, aS, aT, dF, G, aU, dG, dH, dI, dJ, aV, dK, aW, dL int32
	var dM, aX, aY, dN, H, aZ, dO, dP, dQ, dR, a0, dS, a1, dT, I int32
	var a2, a3, dU, dV, a4, dW, O, dX, P, dY, dZ, d0, a5, d1, Q, d2 int64
	var R, d3 int64
	var fB, fC float32
	J = 1
	if l2 == 0 {
		I = J
		goto c
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if a2&-4294967296 != -498216206336 {
		goto g
	}
	S = l1 + 16
	a3 = *(*int64)(unsafe.Add(a, uint32(S)))
	if a3&-4294967296 != -498216206336 {
		goto g
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4-16))))
	if d5&8 == 0 {
		goto h
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6-16))))
	if d7&8 == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a2)+16)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if d8 != 0 {
		goto n
	}
	a7 = 24
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a3)+16)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if d9 != 0 {
		goto p
	}
	a9 = 24
q:
	if a6+a7 != a8+a9 {
		T = S
		goto d
	}
i:
	dZ = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if dZ&-4294967296 != -523986010112 {
		goto r
	}
	ct = 0
s:
	f = l3<<2 + ct
	eM = *(*int32)(unsafe.Add(a, uint32(l1)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	ax = *(*int32)(unsafe.Add(a, uint32(eN)))
	cu = 25494368
	if uint32(ax) < uint32(cu) {
		goto t
	}
	cv = cu
u:
	if uint32(ax) < 25494080 {
		goto v
	}
	cw = cv
w:
	K = base.I32_div_s(ax-cw, int32(24))
	if K&-2 == 4 {
		goto x
	}
	if base.B2i32(int32(base.Ui32(int32(28671))>>(uint(K)%32))&1 == 0)|base.B2i32(14 < uint32(K)) != 0 {
		goto y
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP&-1048576)+32))
	cy = 0
	eR = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[69])))
	z = eR * l2
	m.StepsLeft = b - 1
	cz = Fn1061(m, z)
	a = m.M
	b = m.StepsLeft
	if cz == cy {
		goto z
	}
	c = cz
A:
	if z != 0 {
		goto B
	}
C:
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	az = *(*int32)(unsafe.Add(a, uint32(e0)))
	cD = 25494368
	if uint32(az) < uint32(cD) {
		goto D
	}
	cE = cD
E:
	if uint32(az) < 25494080 {
		goto F
	}
	cF = cE
G:
	E = base.I32_div_s(az-cF, int32(24))
	switch E {
	case 0:
		goto H
	case 1, 8:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4, 5:
		goto a
	case 6:
		goto L
	case 7:
		goto M
	default:
	case 11:
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return I
d:
	dU = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if dU&-4294967296 != -523986010112 {
		goto O
	}
	ba = 0
P:
	e = l3<<2 + ba
	dV = *(*int64)(unsafe.Add(a, uint32(T)+24))
	if dV&-4294967296 != -523986010112 {
		goto Q
	}
	d = 0
R:
	ea = *(*int32)(unsafe.Add(a, uint32(l1)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	U = *(*int32)(unsafe.Add(a, uint32(eb)))
	bb = 25494368
	if uint32(U) < uint32(bb) {
		goto S
	}
	bc = bb
T:
	if uint32(U) < 25494080 {
		goto U
	}
	bd = bc
V:
	x = base.I32_div_s(U-bd, int32(24))
	if x&-2 == 4 {
		goto W
	}
	switch x {
	case 0:
		goto X
	case 1, 8:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4, 5:
		goto b
	case 6:
		goto ab
	case 7:
		goto ac
	default:
	case 11:
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if base.I32_wrap_i64(a2) == base.I32_wrap_i64(a3) {
		goto i
	}
	T = S
	goto d
g:
	if l0 == l1 {
		goto i
	}
	T = l1 + 16
	goto d
n:
	a7 = 96
	goto o
p:
	a9 = 96
	goto q
O:
	ba = base.I32_wrap_i64(dU)
	goto P
Q:
	d = base.I32_wrap_i64(dV)
	goto R
S:
	bc = 25494080
	goto T
U:
	bd = 25493792
	goto V
W:
	be = l2 << 2
	if be == 0 {
		I = J
		goto c
	}
	base.MemoryCopy(m, e, d, be)
	m.StepsLeft = b
	return 1
ae:
	I = J
	goto c
b:
	goto ae
ac:
	as = e
	at = d
	cm = l2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int64)(unsafe.Add(a, uint32(at)))
	D = base.I32_wrap_i64(int64(uint64(P)>>52)) & 2047
	if uint32(D) < 1023 {
		aw = 0
		goto j
	}
	if 1106 < uint32(D) {
		aw = 0
		goto j
	}
	au = (D - 1023) & 65535
	cn = 52
	if 1076 <= uint32(D) {
		goto ag
	}
	dY = int64(uint64(P) >> (uint(base.I64_extend_i32_u(cn-au)) % 64))
ah:
	co = base.I32_wrap_i64(dY)
	cp = 1
	cq = cp << (uint(au) % 32)
	if uint32(D) < 1055 {
		goto ai
	}
	av = co
aj:
	if P < 0 {
		goto ak
	}
	cr = av
al:
	aw = cr
j:
	*(*int32)(unsafe.Add(a, uint32(as))) = aw
	cs = cm - 1
	if cs != 0 {
		as = as + 4
		at = at + 8
		cm = cs
		goto af
	}
	goto b
ab:
	an = e
	ao = d
	ce = l2
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*float32)(unsafe.Add(a, uint32(ao)))
	O = base.I64_reinterpret_f64(base.F64_promote_f32(fB))
	C = base.I32_wrap_i64(int64(uint64(O)>>52)) & 2047
	if uint32(C) < 1023 {
		ar = 0
		goto k
	}
	if 1106 < uint32(C) {
		ar = 0
		goto k
	}
	ap = (C - 1023) & 65535
	cf = 52
	if 1076 <= uint32(C) {
		goto an
	}
	dX = int64(uint64(O) >> (uint(base.I64_extend_i32_u(cf-ap)) % 64))
ao:
	cg = base.I32_wrap_i64(dX)
	ch = 1
	ci = ch << (uint(ap) % 32)
	if uint32(C) < 1055 {
		goto ap
	}
	aq = cg
aq:
	if O < 0 {
		goto ar
	}
	cj = aq
as:
	ar = cj
k:
	ck = 4
	*(*int32)(unsafe.Add(a, uint32(an))) = ar
	cl = ce - 1
	if cl != 0 {
		an = an + ck
		ao = ao + ck
		ce = cl
		goto am
	}
	goto b
ad:
	ai = e
	aj = d
	bZ = l2
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	b1 = b0 << 16 & -2147483648
	y = b0 & 32767
	if y != 0 {
		goto au
	}
	ak = b1
av:
	b6 = 0
	B = int32(uint32(ak)>>20) & 2047
	if base.B2i32(uint32(B) < 1023)|base.B2i32(1106 < uint32(B)) == b6 {
		goto aw
	}
	cc = b6
ax:
	*(*int32)(unsafe.Add(a, uint32(ai))) = cc
	cd = bZ - 1
	if cd != 0 {
		ai = ai + 4
		aj = aj + 2
		bZ = cd
		goto at
	}
	goto b
X:
	ae = (l2 - x) & 7
	if ae == 0 {
		goto ay
	}
	af = e
	ag = d
	bO = ae
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	*(*int32)(unsafe.Add(a, uint32(af))) = eD
	bP = 1
	bQ = ag + bP
	bR = af + 4
	bS = bO - bP
	if bS != 0 {
		af = bR
		ag = bQ
		bO = bS
		goto az
	}
	bT = bR
	bU = bQ
	bV = x + ae
aA:
	if 4294967288 < uint32(x-l2) {
		goto b
	}
	n = bT
	o = bU
	bW = l2 - bV
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	*(*int32)(unsafe.Add(a, uint32(n))) = eE
	bX = 4
	eF = int32(*(*int8)(unsafe.Add(a, uint32(o+1))))
	*(*int32)(unsafe.Add(a, uint32(n+bX))) = eF
	ah = 8
	eG = int32(*(*int8)(unsafe.Add(a, uint32(o+2))))
	*(*int32)(unsafe.Add(a, uint32(n+ah))) = eG
	eH = int32(*(*int8)(unsafe.Add(a, uint32(o+3))))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = eH
	eI = int32(*(*int8)(unsafe.Add(a, uint32(o+bX))))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = eI
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(o+5))))
	*(*int32)(unsafe.Add(a, uint32(n+20))) = eJ
	eK = int32(*(*int8)(unsafe.Add(a, uint32(o+6))))
	*(*int32)(unsafe.Add(a, uint32(n+24))) = eK
	eL = int32(*(*int8)(unsafe.Add(a, uint32(o+7))))
	*(*int32)(unsafe.Add(a, uint32(n+28))) = eL
	bY = bW - ah
	if bY != 0 {
		n = n + 32
		o = o + ah
		bW = bY
		goto aB
	}
	goto b
Y:
	bD = l2 & 7
	if 8 <= uint32(l2) {
		goto aC
	}
	bJ = e
	bK = d
aD:
	ac = bJ
	ad = bK
	bL = bD
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*int32)(unsafe.Add(a, uint32(ac))) = eC
	bM = 1
	bN = bL - bM
	if bN != 0 {
		ac = ac + 4
		ad = ad + bM
		bL = bN
		goto aE
	}
	goto b
Z:
	br = l2 & 7
	if 8 <= uint32(l2) {
		goto aF
	}
	bz = e
	bA = d
aG:
	Z = bz
	aa = bA
	bB = br
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*int16)(unsafe.Add(a, uint32(aa))))
	*(*int32)(unsafe.Add(a, uint32(Z))) = et
	bC = bB - 1
	if bC != 0 {
		Z = Z + 4
		aa = aa + 2
		bB = bC
		goto aH
	}
	goto b
aa:
	bf = l2 & 7
	if 8 <= uint32(l2) {
		goto aI
	}
	bn = e
	bo = d
aJ:
	W = bn
	X = bo
	bp = bf
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	*(*int32)(unsafe.Add(a, uint32(W))) = ek
	bq = bp - 1
	if bq != 0 {
		W = W + 4
		X = X + 2
		bp = bq
		goto aK
	}
	goto b
aI:
	g = e
	h = d
	bg = l2 & -8
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(g))) = ec
	bh = 4
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	*(*int32)(unsafe.Add(a, uint32(g+bh))) = ed
	V = 8
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(h+bh))))
	*(*int32)(unsafe.Add(a, uint32(g+V))) = ee
	bi = 12
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(h+6))))
	*(*int32)(unsafe.Add(a, uint32(g+bi))) = ef
	bj = 16
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(h+V))))
	*(*int32)(unsafe.Add(a, uint32(g+bj))) = eg
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(h+10))))
	*(*int32)(unsafe.Add(a, uint32(g+20))) = eh
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(h+bi))))
	*(*int32)(unsafe.Add(a, uint32(g+24))) = ei
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(h+14))))
	*(*int32)(unsafe.Add(a, uint32(g+28))) = ej
	bk = g + 32
	bl = h + bj
	bm = bg - V
	if bm != 0 {
		g = bk
		h = bl
		bg = bm
		goto aL
	}
	if bf == 0 {
		goto b
	}
	bn = bk
	bo = bl
	goto aJ
aF:
	i = e
	j = d
	bs = l2 & -8
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = int32(*(*int16)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(i))) = el
	bt = 4
	em = int32(*(*int16)(unsafe.Add(a, uint32(j+2))))
	*(*int32)(unsafe.Add(a, uint32(i+bt))) = em
	Y = 8
	en = int32(*(*int16)(unsafe.Add(a, uint32(j+bt))))
	*(*int32)(unsafe.Add(a, uint32(i+Y))) = en
	bu = 12
	eo = int32(*(*int16)(unsafe.Add(a, uint32(j+6))))
	*(*int32)(unsafe.Add(a, uint32(i+bu))) = eo
	bv = 16
	ep = int32(*(*int16)(unsafe.Add(a, uint32(j+Y))))
	*(*int32)(unsafe.Add(a, uint32(i+bv))) = ep
	eq = int32(*(*int16)(unsafe.Add(a, uint32(j+10))))
	*(*int32)(unsafe.Add(a, uint32(i+20))) = eq
	er = int32(*(*int16)(unsafe.Add(a, uint32(j+bu))))
	*(*int32)(unsafe.Add(a, uint32(i+24))) = er
	es = int32(*(*int16)(unsafe.Add(a, uint32(j+14))))
	*(*int32)(unsafe.Add(a, uint32(i+28))) = es
	bw = i + 32
	bx = j + bv
	by = bs - Y
	if by != 0 {
		i = bw
		j = bx
		bs = by
		goto aM
	}
	if br == 0 {
		goto b
	}
	bz = bw
	bA = bx
	goto aG
aC:
	k = e
	l = d
	bE = l2 & -8
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*int32)(unsafe.Add(a, uint32(k))) = eu
	bF = 4
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	*(*int32)(unsafe.Add(a, uint32(k+bF))) = ev
	ab = 8
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	*(*int32)(unsafe.Add(a, uint32(k+ab))) = ew
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	*(*int32)(unsafe.Add(a, uint32(k+12))) = ex
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l+bF))))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = ey
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	*(*int32)(unsafe.Add(a, uint32(k+20))) = ez
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	*(*int32)(unsafe.Add(a, uint32(k+24))) = eA
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	*(*int32)(unsafe.Add(a, uint32(k+28))) = eB
	bG = k + 32
	bH = l + ab
	bI = bE - ab
	if bI != 0 {
		k = bG
		l = bH
		bE = bI
		goto aN
	}
	if bD == 0 {
		goto b
	}
	bJ = bG
	bK = bH
	goto aD
ay:
	bT = e
	bU = d
	bV = x
	goto aA
au:
	b2 = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(y)))%32)) | int64(b1))
	if uint32(y) <= 1023 {
		goto aO
	}
	b4 = y
	b5 = b2
aP:
	ak = b5 + b4<<10
	goto av
aO:
	b3 = base.I32_clz(y) - 21
	b4 = y << (uint(b3) % 32)
	b5 = b2 - b3<<20
	goto aP
aw:
	a4 = base.I64_extend_i32_u(ak) << 32
	al = (B - 1023) & 65535
	b7 = 52
	if 1076 <= uint32(B) {
		goto aQ
	}
	dW = int64(uint64(a4) >> (uint(base.I64_extend_i32_u(b7-al)) % 64))
aR:
	b8 = base.I32_wrap_i64(dW)
	b9 = 1
	ca = b9 << (uint(al) % 32)
	if uint32(B) < 1055 {
		goto aS
	}
	am = b8
aT:
	if a4 < 0 {
		goto aU
	}
	cb = am
aV:
	cc = cb
	goto ax
aQ:
	dW = a4 << (uint(base.I64_extend_i32_u(al-b7)) % 64)
	goto aR
aS:
	am = int32(int64(b8&(ca-b9)) + int64(ca))
	goto aT
aU:
	cb = 0 - am
	goto aV
an:
	dX = O << (uint(base.I64_extend_i32_u(ap-cf)) % 64)
	goto ao
ap:
	aq = int32(int64(cg&(ci-ch)) + int64(ci))
	goto aq
ar:
	cj = 0 - aq
	goto as
ag:
	dY = P << (uint(base.I64_extend_i32_u(au-cn)) % 64)
	goto ah
ai:
	av = int32(int64(co&(cq-cp)) + int64(cq))
	goto aj
ak:
	cr = 0 - av
	goto al
r:
	ct = base.I32_wrap_i64(dZ)
	goto s
t:
	cv = 25494080
	goto u
v:
	cw = 25493792
	goto w
x:
	cx = l2 << 2
	if cx == 0 {
		I = J
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	base.MemoryCopy(m, f, eO, cx)
	m.StepsLeft = b
	return 1
z:
	L = 0
	eS = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eS+172)))
	cB = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eT = *(*int32)(unsafe.Add(a, uint32(cB)+68))
	if cA != eT {
		ay = L
		goto e
	}
	eU = *(*int32)(unsafe.Add(a, uint32(cA)+112))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+968))
	if eV != 0 {
		ay = L
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, cB+832)
	a = m.M
	b = m.StepsLeft
	switch L {
	case 0:
		goto aW
	case 1:
		goto aX
	case 2:
		goto aY
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if N == 0 {
		I = cy
		goto c
	}
	c = N
	goto A
e:
	N = ay
	goto f
aW:
	m.StepsLeft = b - 1
	eY = Fn1061(m, z)
	a = m.M
	b = m.StepsLeft
	ay = eY
	goto e
aY:
	m.StepsLeft = b - 1
	eX = Fn1064(m, L, z)
	a = m.M
	b = m.StepsLeft
	N = eX
	goto f
aX:
	m.StepsLeft = b - 1
	eW = Fn1063(m, z, 1)
	a = m.M
	b = m.StepsLeft
	N = eW
	goto f
B:
	d0 = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if d0&-4294967296 != -523986010112 {
		goto aZ
	}
	cC = 0
a0:
	base.MemoryCopy(m, c, cC, z)
	goto C
aZ:
	cC = base.I32_wrap_i64(d0)
	goto a0
D:
	cE = 25494080
	goto E
F:
	cF = 25493792
	goto G
a1:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
a:
	goto a1
M:
	aX = f
	aY = c
	dN = l2
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int64)(unsafe.Add(a, uint32(aY)))
	H = base.I32_wrap_i64(int64(uint64(R)>>52)) & 2047
	if uint32(H) < 1023 {
		a1 = 0
		goto l
	}
	if 1106 < uint32(H) {
		a1 = 0
		goto l
	}
	aZ = (H - 1023) & 65535
	dO = 52
	if 1076 <= uint32(H) {
		goto a3
	}
	d3 = int64(uint64(R) >> (uint(base.I64_extend_i32_u(dO-aZ)) % 64))
a4:
	dP = base.I32_wrap_i64(d3)
	dQ = 1
	dR = dQ << (uint(aZ) % 32)
	if uint32(H) < 1055 {
		goto a5
	}
	a0 = dP
a6:
	if R < 0 {
		goto a7
	}
	dS = a0
a8:
	a1 = dS
l:
	*(*int32)(unsafe.Add(a, uint32(aX))) = a1
	dT = dN - 1
	if dT != 0 {
		aX = aX + 4
		aY = aY + 8
		dN = dT
		goto a2
	}
	goto a
L:
	aS = f
	aT = c
	dF = l2
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = *(*float32)(unsafe.Add(a, uint32(aT)))
	Q = base.I64_reinterpret_f64(base.F64_promote_f32(fC))
	G = base.I32_wrap_i64(int64(uint64(Q)>>52)) & 2047
	if uint32(G) < 1023 {
		aW = 0
		goto m
	}
	if 1106 < uint32(G) {
		aW = 0
		goto m
	}
	aU = (G - 1023) & 65535
	dG = 52
	if 1076 <= uint32(G) {
		goto ba
	}
	d2 = int64(uint64(Q) >> (uint(base.I64_extend_i32_u(dG-aU)) % 64))
bb:
	dH = base.I32_wrap_i64(d2)
	dI = 1
	dJ = dI << (uint(aU) % 32)
	if uint32(G) < 1055 {
		goto bc
	}
	aV = dH
bd:
	if Q < 0 {
		goto be
	}
	dK = aV
bf:
	aW = dK
m:
	dL = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aW
	dM = dF - 1
	if dM != 0 {
		aS = aS + dL
		aT = aT + dL
		dF = dM
		goto a9
	}
	goto a
N:
	aN = f
	aO = c
	dq = l2
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	ds = dr << 16 & -2147483648
	A = dr & 32767
	if A != 0 {
		goto bh
	}
	aP = ds
bi:
	dx = 0
	F = int32(uint32(aP)>>20) & 2047
	if base.B2i32(uint32(F) < 1023)|base.B2i32(1106 < uint32(F)) == dx {
		goto bj
	}
	dD = dx
bk:
	*(*int32)(unsafe.Add(a, uint32(aN))) = dD
	dE = dq - 1
	if dE != 0 {
		aN = aN + 4
		aO = aO + 2
		dq = dE
		goto bg
	}
	goto a
H:
	aJ = (l2 - E) & 7
	if aJ == 0 {
		goto bl
	}
	aK = f
	aL = c
	df = aJ
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	*(*int32)(unsafe.Add(a, uint32(aK))) = fs
	dg = 1
	dh = aL + dg
	di = aK + 4
	dj = df - dg
	if dj != 0 {
		aK = di
		aL = dh
		df = dj
		goto bm
	}
	dk = di
	dl = dh
	dm = E + aJ
bn:
	if 4294967288 < uint32(E-l2) {
		goto a
	}
	v = dk
	w = dl
	dn = l2 - dm
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	*(*int32)(unsafe.Add(a, uint32(v))) = ft
	do = 4
	fu = int32(*(*int8)(unsafe.Add(a, uint32(w+1))))
	*(*int32)(unsafe.Add(a, uint32(v+do))) = fu
	aM = 8
	fv = int32(*(*int8)(unsafe.Add(a, uint32(w+2))))
	*(*int32)(unsafe.Add(a, uint32(v+aM))) = fv
	fw = int32(*(*int8)(unsafe.Add(a, uint32(w+3))))
	*(*int32)(unsafe.Add(a, uint32(v+12))) = fw
	fx = int32(*(*int8)(unsafe.Add(a, uint32(w+do))))
	*(*int32)(unsafe.Add(a, uint32(v+16))) = fx
	fy = int32(*(*int8)(unsafe.Add(a, uint32(w+5))))
	*(*int32)(unsafe.Add(a, uint32(v+20))) = fy
	fz = int32(*(*int8)(unsafe.Add(a, uint32(w+6))))
	*(*int32)(unsafe.Add(a, uint32(v+24))) = fz
	fA = int32(*(*int8)(unsafe.Add(a, uint32(w+7))))
	*(*int32)(unsafe.Add(a, uint32(v+28))) = fA
	dp = dn - aM
	if dp != 0 {
		v = v + 32
		w = w + aM
		dn = dp
		goto bo
	}
	goto a
I:
	c4 = l2 & 7
	if 8 <= uint32(l2) {
		goto bp
	}
	da = f
	db = c
bq:
	aH = da
	aI = db
	dc = c4
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*int32)(unsafe.Add(a, uint32(aH))) = fr
	dd = 1
	de = dc - dd
	if de != 0 {
		aH = aH + 4
		aI = aI + dd
		dc = de
		goto br
	}
	goto a
J:
	cS = l2 & 7
	if 8 <= uint32(l2) {
		goto bs
	}
	c0 = f
	c1 = c
bt:
	aE = c0
	aF = c1
	c2 = cS
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = int32(*(*int16)(unsafe.Add(a, uint32(aF))))
	*(*int32)(unsafe.Add(a, uint32(aE))) = fi
	c3 = c2 - 1
	if c3 != 0 {
		aE = aE + 4
		aF = aF + 2
		c2 = c3
		goto bu
	}
	goto a
K:
	cG = l2 & 7
	if 8 <= uint32(l2) {
		goto bv
	}
	cO = f
	cP = c
bw:
	aB = cO
	aC = cP
	cQ = cG
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	*(*int32)(unsafe.Add(a, uint32(aB))) = e9
	cR = cQ - 1
	if cR != 0 {
		aB = aB + 4
		aC = aC + 2
		cQ = cR
		goto bx
	}
	goto a
bv:
	p = f
	q = c
	cH = l2 & -8
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	*(*int32)(unsafe.Add(a, uint32(p))) = e1
	cI = 4
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(q+2))))
	*(*int32)(unsafe.Add(a, uint32(p+cI))) = e2
	aA = 8
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(q+cI))))
	*(*int32)(unsafe.Add(a, uint32(p+aA))) = e3
	cJ = 12
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(q+6))))
	*(*int32)(unsafe.Add(a, uint32(p+cJ))) = e4
	cK = 16
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(q+aA))))
	*(*int32)(unsafe.Add(a, uint32(p+cK))) = e5
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(q+10))))
	*(*int32)(unsafe.Add(a, uint32(p+20))) = e6
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(q+cJ))))
	*(*int32)(unsafe.Add(a, uint32(p+24))) = e7
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(q+14))))
	*(*int32)(unsafe.Add(a, uint32(p+28))) = e8
	cL = p + 32
	cM = q + cK
	cN = cH - aA
	if cN != 0 {
		p = cL
		q = cM
		cH = cN
		goto by
	}
	if cG == 0 {
		goto a
	}
	cO = cL
	cP = cM
	goto bw
bs:
	r = f
	s = c
	cT = l2 & -8
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = int32(*(*int16)(unsafe.Add(a, uint32(s))))
	*(*int32)(unsafe.Add(a, uint32(r))) = fa
	cU = 4
	fb = int32(*(*int16)(unsafe.Add(a, uint32(s+2))))
	*(*int32)(unsafe.Add(a, uint32(r+cU))) = fb
	aD = 8
	fc = int32(*(*int16)(unsafe.Add(a, uint32(s+cU))))
	*(*int32)(unsafe.Add(a, uint32(r+aD))) = fc
	cV = 12
	fd = int32(*(*int16)(unsafe.Add(a, uint32(s+6))))
	*(*int32)(unsafe.Add(a, uint32(r+cV))) = fd
	cW = 16
	fe = int32(*(*int16)(unsafe.Add(a, uint32(s+aD))))
	*(*int32)(unsafe.Add(a, uint32(r+cW))) = fe
	ff = int32(*(*int16)(unsafe.Add(a, uint32(s+10))))
	*(*int32)(unsafe.Add(a, uint32(r+20))) = ff
	fg = int32(*(*int16)(unsafe.Add(a, uint32(s+cV))))
	*(*int32)(unsafe.Add(a, uint32(r+24))) = fg
	fh = int32(*(*int16)(unsafe.Add(a, uint32(s+14))))
	*(*int32)(unsafe.Add(a, uint32(r+28))) = fh
	cX = r + 32
	cY = s + cW
	cZ = cT - aD
	if cZ != 0 {
		r = cX
		s = cY
		cT = cZ
		goto bz
	}
	if cS == 0 {
		goto a
	}
	c0 = cX
	c1 = cY
	goto bt
bp:
	t = f
	u = c
	c5 = l2 & -8
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*int32)(unsafe.Add(a, uint32(t))) = fj
	c6 = 4
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	*(*int32)(unsafe.Add(a, uint32(t+c6))) = fk
	aG = 8
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	*(*int32)(unsafe.Add(a, uint32(t+aG))) = fl
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = fm
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(u+c6))))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = fn
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(u+5))))
	*(*int32)(unsafe.Add(a, uint32(t+20))) = fo
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(u+6))))
	*(*int32)(unsafe.Add(a, uint32(t+24))) = fp
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(u+7))))
	*(*int32)(unsafe.Add(a, uint32(t+28))) = fq
	c7 = t + 32
	c8 = u + aG
	c9 = c5 - aG
	if c9 != 0 {
		t = c7
		u = c8
		c5 = c9
		goto bA
	}
	if c4 == 0 {
		goto a
	}
	da = c7
	db = c8
	goto bq
bl:
	dk = f
	dl = c
	dm = E
	goto bn
bh:
	dt = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(A)))%32)) | int64(ds))
	if uint32(A) <= 1023 {
		goto bB
	}
	dv = A
	dw = dt
bC:
	aP = dw + dv<<10
	goto bi
bB:
	du = base.I32_clz(A) - 21
	dv = A << (uint(du) % 32)
	dw = dt - du<<20
	goto bC
bj:
	a5 = base.I64_extend_i32_u(aP) << 32
	aQ = (F - 1023) & 65535
	dy = 52
	if 1076 <= uint32(F) {
		goto bD
	}
	d1 = int64(uint64(a5) >> (uint(base.I64_extend_i32_u(dy-aQ)) % 64))
bE:
	dz = base.I32_wrap_i64(d1)
	dA = 1
	dB = dA << (uint(aQ) % 32)
	if uint32(F) < 1055 {
		goto bF
	}
	aR = dz
bG:
	if a5 < 0 {
		goto bH
	}
	dC = aR
bI:
	dD = dC
	goto bk
bD:
	d1 = a5 << (uint(base.I64_extend_i32_u(aQ-dy)) % 64)
	goto bE
bF:
	aR = int32(int64(dz&(dB-dA)) + int64(dB))
	goto bG
bH:
	dC = 0 - aR
	goto bI
ba:
	d2 = Q << (uint(base.I64_extend_i32_u(aU-dG)) % 64)
	goto bb
bc:
	aV = int32(int64(dH&(dJ-dI)) + int64(dJ))
	goto bd
be:
	dK = 0 - aV
	goto bf
a3:
	d3 = R << (uint(base.I64_extend_i32_u(aZ-dO)) % 64)
	goto a4
a5:
	a0 = int32(int64(dP&(dR-dQ)) + int64(dR))
	goto a6
a7:
	dS = 0 - a0
	goto a8
}
func Fn6248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, ea, eb, ec, ed, aW, ee, aX, aY, ef, aZ, V, a0, e, d int32
	var eg, eh, W, a1, a2, a3, a4, a5, N, a6, g, a7, h, a8, a9, ba int32
	var bb, bc, bd, be, bf, X, Y, bg, bh, bi, i, bj, j, ei, Z, ej int32
	var bk, ek, bl, el, bm, bn, bo, bp, bq, br, aa, ab, bs, em, bt, bu int32
	var bv, k, bw, l, en, ac, eo, bx, ep, by, eq, bz, bA, bB, bC, bD int32
	var bE, ad, ae, bF, er, bG, bH, bI, n, bJ, o, es, af, et, bK, eu int32
	var ev, bL, bM, bN, bO, bP, ag, ah, bQ, ew, bR, bS, p, bT, q, ex int32
	var ai, ey, bU, ez, eA, bV, bW, bX, bY, bZ, aj, ak, b0, eB, b1, b2 int32
	var r, b3, s, eC, al, eD, eE, eF, b4, b5, b6, b7, b8, am, an, b9 int32
	var eG, ca, cb, ao, ap, aq, cc, eH, cd, ce, cf, cg, ch, ci, cj, t int32
	var u, ck, eI, ar, eJ, eK, eL, cl, as, at, cm, cn, co, v, cp, cq int32
	var cr, cs, ct, cu, cv, f, eM, eN, au, cw, cx, cy, eO, cz, eP, O int32
	var eQ, eR, w, cA, P, eS, cB, cC, eT, eU, eV, eW, eX, eY, av, R int32
	var c, cD, eZ, e0, aw, cE, cF, cG, Q, cH, x, cI, y, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, ax, ay, cR, cS, cT, z, cU, A, e1, az, e2 int32
	var cV, e3, cW, e4, cX, cY, cZ, c0, c1, c2, aA, aB, c3, e5, c4, c5 int32
	var c6, B, c7, C, e6, aC, e7, c8, e8, c9, e9, da, db, dc, dd, de int32
	var df, aD, aE, dg, fa, dh, di, dj, D, dk, E, fb, aF, fc, dl, fd int32
	var fe, dm, dn, do, dp, dq, aG, aH, dr, ff, ds, dt, F, du, G, fg int32
	var aI, fh, dv, fi, fj, dw, dx, dy, dz, dA, aJ, aK, dB, fk, dC, dD int32
	var H, dE, I, fl, aL, fm, fn, fo, dF, dG, dH, dI, dJ, aM, aN, dK int32
	var fp, dL, dM, aO, aP, aQ, dN, fq, dO, dP, dQ, dR, dS, dT, dU, J int32
	var K, dV, fr, aR, fs, ft, fu, dW, aS, aT, dX, dY, dZ, L, d0, d1 int32
	var d2, d3, d4, d5, S int32
	var aU, aV, d6, d7, d8, d9 int64
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE float64
	T = 1
	if l2 == 0 {
		S = T
		goto d
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if aU&-4294967296 != -498216206336 {
		goto h
	}
	U = l1 + 16
	aV = *(*int64)(unsafe.Add(a, uint32(U)))
	if aV&-4294967296 != -498216206336 {
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ea-16))))
	if eb&8 == 0 {
		goto i
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec-16))))
	if ed&8 == 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aU)+16)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if ee != 0 {
		goto k
	}
	aX = 24
l:
	aY = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aV)+16)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if ef != 0 {
		goto m
	}
	aZ = 24
n:
	if aW+aX != aY+aZ {
		V = U
		goto e
	}
j:
	d8 = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if d8&-4294967296 != -523986010112 {
		goto o
	}
	cv = 0
p:
	f = l3<<2 + cv
	eM = *(*int32)(unsafe.Add(a, uint32(l1)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	au = *(*int32)(unsafe.Add(a, uint32(eN)))
	cw = 25494368
	if uint32(au) < uint32(cw) {
		goto q
	}
	cx = cw
r:
	if uint32(au) < 25494080 {
		goto s
	}
	cy = cx
t:
	eO = base.I32_div_s(au-cy, int32(24))
	switch eO {
	case 0, 1, 8:
		O = 1
		goto c
	case 2, 3, 11:
		goto u
	case 4, 5:
		goto v
	case 6:
		goto w
	case 7, 9, 10, 13:
		goto x
	default:
	case 14:
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b
	return S
e:
	d6 = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if d6&-4294967296 != -523986010112 {
		goto z
	}
	a0 = 0
A:
	e = l3<<2 + a0
	d7 = *(*int64)(unsafe.Add(a, uint32(V)+24))
	if d7&-4294967296 != -523986010112 {
		goto B
	}
	d = 0
C:
	eg = *(*int32)(unsafe.Add(a, uint32(l1)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	W = *(*int32)(unsafe.Add(a, uint32(eh)))
	a1 = 25494368
	if uint32(W) < uint32(a1) {
		goto D
	}
	a2 = a1
E:
	if uint32(W) < 25494080 {
		goto F
	}
	a3 = a2
G:
	a4 = W - a3
	if a4 == 144 {
		goto H
	}
	N = base.I32_div_s(a4, int32(24))
	switch N {
	case 0:
		goto I
	case 1, 8:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	case 6:
		goto a
	case 7:
		goto O
	default:
	case 11:
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if base.I32_wrap_i64(aU) == base.I32_wrap_i64(aV) {
		goto j
	}
	V = U
	goto e
h:
	if l0 == l1 {
		goto j
	}
	V = l1 + 16
	goto e
k:
	aX = 96
	goto l
m:
	aZ = 96
	goto n
z:
	a0 = base.I32_wrap_i64(d6)
	goto A
B:
	d = base.I32_wrap_i64(d7)
	goto C
D:
	a2 = 25494080
	goto E
F:
	a3 = 25493792
	goto G
H:
	a5 = l2 << 2
	if a5 == 0 {
		S = T
		goto d
	}
	base.MemoryCopy(m, e, d, a5)
	m.StepsLeft = b
	return 1
Q:
	S = T
	goto d
a:
	goto Q
P:
	as = e
	at = d
	cm = l2
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	co = cn << 16 & -2147483648
	v = cn & 32767
	if v != 0 {
		goto S
	}
	ct = co
T:
	*(*float32)(unsafe.Add(a, uint32(as))) = base.F32_demote_f64(base.F64_reinterpret_i64(base.I64_extend_i32_u(ct) << 32))
	cu = cm - 1
	if cu != 0 {
		as = as + 4
		at = at + 2
		cm = cu
		goto R
	}
	goto a
I:
	ao = (l2 - N) & 3
	if ao == 0 {
		goto U
	}
	ap = e
	aq = d
	cc = ao
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	*(*float32)(unsafe.Add(a, uint32(ap))) = base.F32_convert_i32_s(eH)
	cd = 1
	ce = aq + cd
	cf = ap + 4
	cg = cc - cd
	if cg != 0 {
		ap = cf
		aq = ce
		cc = cg
		goto V
	}
	ch = cf
	ci = ce
	cj = N + ao
W:
	if 4294967292 < uint32(N-l2) {
		goto a
	}
	t = ch
	u = ci
	ck = l2 - cj
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	*(*float32)(unsafe.Add(a, uint32(t))) = base.F32_convert_i32_s(eI)
	ar = 4
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(u+1))))
	*(*float32)(unsafe.Add(a, uint32(t+ar))) = base.F32_convert_i32_s(eJ)
	eK = int32(*(*int8)(unsafe.Add(a, uint32(u+2))))
	*(*float32)(unsafe.Add(a, uint32(t+8))) = base.F32_convert_i32_s(eK)
	eL = int32(*(*int8)(unsafe.Add(a, uint32(u+3))))
	*(*float32)(unsafe.Add(a, uint32(t+12))) = base.F32_convert_i32_s(eL)
	cl = ck - ar
	if cl != 0 {
		t = t + 16
		u = u + ar
		ck = cl
		goto X
	}
	goto a
J:
	b2 = l2 & 3
	if 4 <= uint32(l2) {
		goto Y
	}
	b7 = e
	b8 = d
Z:
	am = b7
	an = b8
	b9 = b2
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*float32)(unsafe.Add(a, uint32(am))) = base.F32_convert_i32_u(eG)
	ca = 1
	cb = b9 - ca
	if cb != 0 {
		am = am + 4
		an = an + ca
		b9 = cb
		goto aa
	}
	goto a
K:
	bS = l2 & 3
	if 4 <= uint32(l2) {
		goto ab
	}
	bY = e
	bZ = d
ac:
	aj = bY
	ak = bZ
	b0 = bS
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = int32(*(*int16)(unsafe.Add(a, uint32(ak))))
	*(*float32)(unsafe.Add(a, uint32(aj))) = base.F32_convert_i32_s(eB)
	b1 = b0 - 1
	if b1 != 0 {
		aj = aj + 4
		ak = ak + 2
		b0 = b1
		goto ad
	}
	goto a
L:
	bI = l2 & 3
	if 4 <= uint32(l2) {
		goto ae
	}
	bO = e
	bP = d
af:
	ag = bO
	ah = bP
	bQ = bI
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	*(*float32)(unsafe.Add(a, uint32(ag))) = base.F32_convert_i32_u(ew)
	bR = bQ - 1
	if bR != 0 {
		ag = ag + 4
		ah = ah + 2
		bQ = bR
		goto ag
	}
	goto a
M:
	bv = l2 & 3
	if 4 <= uint32(l2) {
		goto ah
	}
	bD = e
	bE = d
ai:
	ad = bD
	ae = bE
	bF = bv
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*float32)(unsafe.Add(a, uint32(ad))) = base.F32_convert_i32_s(er)
	bG = 4
	bH = bF - 1
	if bH != 0 {
		ad = ad + bG
		ae = ae + bG
		bF = bH
		goto aj
	}
	goto a
N:
	bi = l2 & 3
	if 4 <= uint32(l2) {
		goto ak
	}
	bq = e
	br = d
al:
	aa = bq
	ab = br
	bs = bi
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*float32)(unsafe.Add(a, uint32(aa))) = base.F32_convert_i32_u(em)
	bt = 4
	bu = bs - 1
	if bu != 0 {
		aa = aa + bt
		ab = ab + bt
		bs = bu
		goto am
	}
	goto a
O:
	a6 = l2 & 3
	if 4 <= uint32(l2) {
		goto an
	}
	be = e
	bf = d
ao:
	X = be
	Y = bf
	bg = a6
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = *(*float64)(unsafe.Add(a, uint32(Y)))
	*(*float32)(unsafe.Add(a, uint32(X))) = base.F32_demote_f64(fz)
	bh = bg - 1
	if bh != 0 {
		X = X + 4
		Y = Y + 8
		bg = bh
		goto ap
	}
	goto a
an:
	g = e
	a7 = l2 & -4
	h = d
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float32)(unsafe.Add(a, uint32(g))) = base.F32_demote_f64(fv)
	a8 = 4
	a9 = 8
	fw = *(*float64)(unsafe.Add(a, uint32(h+a9)))
	*(*float32)(unsafe.Add(a, uint32(g+a8))) = base.F32_demote_f64(fw)
	ba = 16
	fx = *(*float64)(unsafe.Add(a, uint32(h+ba)))
	*(*float32)(unsafe.Add(a, uint32(g+a9))) = base.F32_demote_f64(fx)
	fy = *(*float64)(unsafe.Add(a, uint32(h+24)))
	*(*float32)(unsafe.Add(a, uint32(g+12))) = base.F32_demote_f64(fy)
	bb = g + ba
	bc = h + 32
	bd = a7 - a8
	if bd != 0 {
		g = bb
		a7 = bd
		h = bc
		goto aq
	}
	if a6 == 0 {
		goto a
	}
	be = bb
	bf = bc
	goto ao
ak:
	i = e
	bj = l2 & -4
	j = d
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float32)(unsafe.Add(a, uint32(i))) = base.F32_convert_i32_u(ei)
	Z = 4
	ej = *(*int32)(unsafe.Add(a, uint32(j+Z)))
	*(*float32)(unsafe.Add(a, uint32(i+Z))) = base.F32_convert_i32_u(ej)
	bk = 8
	ek = *(*int32)(unsafe.Add(a, uint32(j+bk)))
	*(*float32)(unsafe.Add(a, uint32(i+bk))) = base.F32_convert_i32_u(ek)
	bl = 12
	el = *(*int32)(unsafe.Add(a, uint32(j+bl)))
	*(*float32)(unsafe.Add(a, uint32(i+bl))) = base.F32_convert_i32_u(el)
	bm = 16
	bn = i + bm
	bo = j + bm
	bp = bj - Z
	if bp != 0 {
		i = bn
		bj = bp
		j = bo
		goto ar
	}
	if bi == 0 {
		goto a
	}
	bq = bn
	br = bo
	goto al
ah:
	k = e
	bw = l2 & -4
	l = d
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*float32)(unsafe.Add(a, uint32(k))) = base.F32_convert_i32_s(en)
	ac = 4
	eo = *(*int32)(unsafe.Add(a, uint32(l+ac)))
	*(*float32)(unsafe.Add(a, uint32(k+ac))) = base.F32_convert_i32_s(eo)
	bx = 8
	ep = *(*int32)(unsafe.Add(a, uint32(l+bx)))
	*(*float32)(unsafe.Add(a, uint32(k+bx))) = base.F32_convert_i32_s(ep)
	by = 12
	eq = *(*int32)(unsafe.Add(a, uint32(l+by)))
	*(*float32)(unsafe.Add(a, uint32(k+by))) = base.F32_convert_i32_s(eq)
	bz = 16
	bA = k + bz
	bB = l + bz
	bC = bw - ac
	if bC != 0 {
		k = bA
		bw = bC
		l = bB
		goto as
	}
	if bv == 0 {
		goto a
	}
	bD = bA
	bE = bB
	goto ai
ae:
	n = e
	bJ = l2 & -4
	o = d
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	*(*float32)(unsafe.Add(a, uint32(n))) = base.F32_convert_i32_u(es)
	af = 4
	et = int32(*(*uint16)(unsafe.Add(a, uint32(o+2))))
	*(*float32)(unsafe.Add(a, uint32(n+af))) = base.F32_convert_i32_u(et)
	bK = 8
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(o+af))))
	*(*float32)(unsafe.Add(a, uint32(n+bK))) = base.F32_convert_i32_u(eu)
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(o+6))))
	*(*float32)(unsafe.Add(a, uint32(n+12))) = base.F32_convert_i32_u(ev)
	bL = n + 16
	bM = o + bK
	bN = bJ - af
	if bN != 0 {
		n = bL
		bJ = bN
		o = bM
		goto at
	}
	if bI == 0 {
		goto a
	}
	bO = bL
	bP = bM
	goto af
ab:
	p = e
	bT = l2 & -4
	q = d
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = int32(*(*int16)(unsafe.Add(a, uint32(q))))
	*(*float32)(unsafe.Add(a, uint32(p))) = base.F32_convert_i32_s(ex)
	ai = 4
	ey = int32(*(*int16)(unsafe.Add(a, uint32(q+2))))
	*(*float32)(unsafe.Add(a, uint32(p+ai))) = base.F32_convert_i32_s(ey)
	bU = 8
	ez = int32(*(*int16)(unsafe.Add(a, uint32(q+ai))))
	*(*float32)(unsafe.Add(a, uint32(p+bU))) = base.F32_convert_i32_s(ez)
	eA = int32(*(*int16)(unsafe.Add(a, uint32(q+6))))
	*(*float32)(unsafe.Add(a, uint32(p+12))) = base.F32_convert_i32_s(eA)
	bV = p + 16
	bW = q + bU
	bX = bT - ai
	if bX != 0 {
		p = bV
		bT = bX
		q = bW
		goto au
	}
	if bS == 0 {
		goto a
	}
	bY = bV
	bZ = bW
	goto ac
Y:
	r = e
	b3 = l2 & -4
	s = d
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*float32)(unsafe.Add(a, uint32(r))) = base.F32_convert_i32_u(eC)
	al = 4
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	*(*float32)(unsafe.Add(a, uint32(r+al))) = base.F32_convert_i32_u(eD)
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	*(*float32)(unsafe.Add(a, uint32(r+8))) = base.F32_convert_i32_u(eE)
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(s+3))))
	*(*float32)(unsafe.Add(a, uint32(r+12))) = base.F32_convert_i32_u(eF)
	b4 = r + 16
	b5 = s + al
	b6 = b3 - al
	if b6 != 0 {
		r = b4
		b3 = b6
		s = b5
		goto av
	}
	if b2 == 0 {
		goto a
	}
	b7 = b4
	b8 = b5
	goto Z
U:
	ch = e
	ci = d
	cj = N
	goto W
S:
	cp = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(v)))%32)) | int64(co))
	if uint32(v) <= 1023 {
		goto aw
	}
	cr = cp
	cs = v
ax:
	ct = cr + cs<<10
	goto T
aw:
	cq = base.I32_clz(v) - 21
	cr = cp - cq<<20
	cs = v << (uint(cq) % 32)
	goto ax
o:
	cv = base.I32_wrap_i64(d8)
	goto p
c:
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ&-1048576)+32))
	w = l2 * O
	m.StepsLeft = b - 1
	cA = Fn1061(m, w)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		goto ay
	}
	c = cA
az:
	if w != 0 {
		goto aA
	}
aB:
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aw = *(*int32)(unsafe.Add(a, uint32(e0)))
	cE = 25494368
	if uint32(aw) < uint32(cE) {
		goto aC
	}
	cF = cE
aD:
	if uint32(aw) < 25494080 {
		goto aE
	}
	cG = cF
aF:
	Q = base.I32_div_s(aw-cG, int32(24))
	switch Q {
	case 0:
		goto aG
	case 1, 8:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	case 4:
		goto aK
	case 5:
		goto aL
	case 6:
		goto b
	case 7:
		goto aM
	default:
	case 11:
		goto aN
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
u:
	O = 2
	goto c
y:
	O = 16
	goto c
x:
	O = 8
	goto c
v:
	O = 4
	goto c
w:
	cz = l2 << 2
	if cz != 0 {
		goto aO
	}
aP:
	m.StepsLeft = b
	return 1
q:
	cx = 25494080
	goto r
s:
	cy = 25493792
	goto t
aO:
	eP = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	base.MemoryCopy(m, f, eP, cz)
	goto aP
ay:
	P = 0
	eS = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(eS+172)))
	cC = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(cC)+68))
	if cB != eT {
		av = P
		goto f
	}
	eU = *(*int32)(unsafe.Add(a, uint32(cB)+112))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+968))
	if eV != 0 {
		av = P
		goto f
	}
	m.StepsLeft = b - 1
	Fn3511(m, cC+832)
	a = m.M
	b = m.StepsLeft
	switch P {
	case 0:
		goto aQ
	case 1:
		goto aR
	case 2:
		goto aS
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if R == 0 {
		S = P
		goto d
	}
	c = R
	goto az
f:
	R = av
	goto g
aQ:
	m.StepsLeft = b - 1
	eY = Fn1061(m, w)
	a = m.M
	b = m.StepsLeft
	av = eY
	goto f
aS:
	m.StepsLeft = b - 1
	eX = Fn1064(m, P, w)
	a = m.M
	b = m.StepsLeft
	R = eX
	goto g
aR:
	m.StepsLeft = b - 1
	eW = Fn1063(m, w, 1)
	a = m.M
	b = m.StepsLeft
	R = eW
	goto g
aA:
	d9 = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if d9&-4294967296 != -523986010112 {
		goto aT
	}
	cD = 0
aU:
	base.MemoryCopy(m, c, cD, w)
	goto aB
aT:
	cD = base.I32_wrap_i64(d9)
	goto aU
aC:
	cF = 25494080
	goto aD
aE:
	cG = 25493792
	goto aF
aV:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
b:
	goto aV
aN:
	aS = f
	aT = c
	dX = l2
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	dZ = dY << 16 & -2147483648
	L = dY & 32767
	if L != 0 {
		goto aX
	}
	d4 = dZ
aY:
	*(*float32)(unsafe.Add(a, uint32(aS))) = base.F32_demote_f64(base.F64_reinterpret_i64(base.I64_extend_i32_u(d4) << 32))
	d5 = dX - 1
	if d5 != 0 {
		aS = aS + 4
		aT = aT + 2
		dX = d5
		goto aW
	}
	goto b
aG:
	aO = (l2 - Q) & 3
	if aO == 0 {
		goto aZ
	}
	aP = f
	aQ = c
	dN = aO
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	*(*float32)(unsafe.Add(a, uint32(aP))) = base.F32_convert_i32_s(fq)
	dO = 1
	dP = aQ + dO
	dQ = aP + 4
	dR = dN - dO
	if dR != 0 {
		aP = dQ
		aQ = dP
		dN = dR
		goto a0
	}
	dS = dQ
	dT = dP
	dU = Q + aO
a1:
	if 4294967292 < uint32(Q-l2) {
		goto b
	}
	J = dS
	K = dT
	dV = l2 - dU
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	*(*float32)(unsafe.Add(a, uint32(J))) = base.F32_convert_i32_s(fr)
	aR = 4
	fs = int32(*(*int8)(unsafe.Add(a, uint32(K+1))))
	*(*float32)(unsafe.Add(a, uint32(J+aR))) = base.F32_convert_i32_s(fs)
	ft = int32(*(*int8)(unsafe.Add(a, uint32(K+2))))
	*(*float32)(unsafe.Add(a, uint32(J+8))) = base.F32_convert_i32_s(ft)
	fu = int32(*(*int8)(unsafe.Add(a, uint32(K+3))))
	*(*float32)(unsafe.Add(a, uint32(J+12))) = base.F32_convert_i32_s(fu)
	dW = dV - aR
	if dW != 0 {
		J = J + 16
		K = K + aR
		dV = dW
		goto a2
	}
	goto b
aH:
	dD = l2 & 3
	if 4 <= uint32(l2) {
		goto a3
	}
	dI = f
	dJ = c
a4:
	aM = dI
	aN = dJ
	dK = dD
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*float32)(unsafe.Add(a, uint32(aM))) = base.F32_convert_i32_u(fp)
	dL = 1
	dM = dK - dL
	if dM != 0 {
		aM = aM + 4
		aN = aN + dL
		dK = dM
		goto a5
	}
	goto b
aI:
	dt = l2 & 3
	if 4 <= uint32(l2) {
		goto a6
	}
	dz = f
	dA = c
a7:
	aJ = dz
	aK = dA
	dB = dt
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*int16)(unsafe.Add(a, uint32(aK))))
	*(*float32)(unsafe.Add(a, uint32(aJ))) = base.F32_convert_i32_s(fk)
	dC = dB - 1
	if dC != 0 {
		aJ = aJ + 4
		aK = aK + 2
		dB = dC
		goto a8
	}
	goto b
aJ:
	dj = l2 & 3
	if 4 <= uint32(l2) {
		goto a9
	}
	dp = f
	dq = c
ba:
	aG = dp
	aH = dq
	dr = dj
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	*(*float32)(unsafe.Add(a, uint32(aG))) = base.F32_convert_i32_u(ff)
	ds = dr - 1
	if ds != 0 {
		aG = aG + 4
		aH = aH + 2
		dr = ds
		goto bb
	}
	goto b
aK:
	c6 = l2 & 3
	if 4 <= uint32(l2) {
		goto bc
	}
	de = f
	df = c
bd:
	aD = de
	aE = df
	dg = c6
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*float32)(unsafe.Add(a, uint32(aD))) = base.F32_convert_i32_s(fa)
	dh = 4
	di = dg - 1
	if di != 0 {
		aD = aD + dh
		aE = aE + dh
		dg = di
		goto be
	}
	goto b
aL:
	cT = l2 & 3
	if 4 <= uint32(l2) {
		goto bf
	}
	c1 = f
	c2 = c
bg:
	aA = c1
	aB = c2
	c3 = cT
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*float32)(unsafe.Add(a, uint32(aA))) = base.F32_convert_i32_u(e5)
	c4 = 4
	c5 = c3 - 1
	if c5 != 0 {
		aA = aA + c4
		aB = aB + c4
		c3 = c5
		goto bh
	}
	goto b
aM:
	cH = l2 & 3
	if 4 <= uint32(l2) {
		goto bi
	}
	cP = f
	cQ = c
bj:
	ax = cP
	ay = cQ
	cR = cH
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = *(*float64)(unsafe.Add(a, uint32(ay)))
	*(*float32)(unsafe.Add(a, uint32(ax))) = base.F32_demote_f64(fE)
	cS = cR - 1
	if cS != 0 {
		ax = ax + 4
		ay = ay + 8
		cR = cS
		goto bk
	}
	goto b
bi:
	x = f
	cI = l2 & -4
	y = c
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = *(*float64)(unsafe.Add(a, uint32(y)))
	*(*float32)(unsafe.Add(a, uint32(x))) = base.F32_demote_f64(fA)
	cJ = 4
	cK = 8
	fB = *(*float64)(unsafe.Add(a, uint32(y+cK)))
	*(*float32)(unsafe.Add(a, uint32(x+cJ))) = base.F32_demote_f64(fB)
	cL = 16
	fC = *(*float64)(unsafe.Add(a, uint32(y+cL)))
	*(*float32)(unsafe.Add(a, uint32(x+cK))) = base.F32_demote_f64(fC)
	fD = *(*float64)(unsafe.Add(a, uint32(y+24)))
	*(*float32)(unsafe.Add(a, uint32(x+12))) = base.F32_demote_f64(fD)
	cM = x + cL
	cN = y + 32
	cO = cI - cJ
	if cO != 0 {
		x = cM
		cI = cO
		y = cN
		goto bl
	}
	if cH == 0 {
		goto b
	}
	cP = cM
	cQ = cN
	goto bj
bf:
	z = f
	cU = l2 & -4
	A = c
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*float32)(unsafe.Add(a, uint32(z))) = base.F32_convert_i32_u(e1)
	az = 4
	e2 = *(*int32)(unsafe.Add(a, uint32(A+az)))
	*(*float32)(unsafe.Add(a, uint32(z+az))) = base.F32_convert_i32_u(e2)
	cV = 8
	e3 = *(*int32)(unsafe.Add(a, uint32(A+cV)))
	*(*float32)(unsafe.Add(a, uint32(z+cV))) = base.F32_convert_i32_u(e3)
	cW = 12
	e4 = *(*int32)(unsafe.Add(a, uint32(A+cW)))
	*(*float32)(unsafe.Add(a, uint32(z+cW))) = base.F32_convert_i32_u(e4)
	cX = 16
	cY = z + cX
	cZ = A + cX
	c0 = cU - az
	if c0 != 0 {
		z = cY
		cU = c0
		A = cZ
		goto bm
	}
	if cT == 0 {
		goto b
	}
	c1 = cY
	c2 = cZ
	goto bg
bc:
	B = f
	c7 = l2 & -4
	C = c
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*float32)(unsafe.Add(a, uint32(B))) = base.F32_convert_i32_s(e6)
	aC = 4
	e7 = *(*int32)(unsafe.Add(a, uint32(C+aC)))
	*(*float32)(unsafe.Add(a, uint32(B+aC))) = base.F32_convert_i32_s(e7)
	c8 = 8
	e8 = *(*int32)(unsafe.Add(a, uint32(C+c8)))
	*(*float32)(unsafe.Add(a, uint32(B+c8))) = base.F32_convert_i32_s(e8)
	c9 = 12
	e9 = *(*int32)(unsafe.Add(a, uint32(C+c9)))
	*(*float32)(unsafe.Add(a, uint32(B+c9))) = base.F32_convert_i32_s(e9)
	da = 16
	db = B + da
	dc = C + da
	dd = c7 - aC
	if dd != 0 {
		B = db
		c7 = dd
		C = dc
		goto bn
	}
	if c6 == 0 {
		goto b
	}
	de = db
	df = dc
	goto bd
a9:
	D = f
	dk = l2 & -4
	E = c
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	*(*float32)(unsafe.Add(a, uint32(D))) = base.F32_convert_i32_u(fb)
	aF = 4
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(E+2))))
	*(*float32)(unsafe.Add(a, uint32(D+aF))) = base.F32_convert_i32_u(fc)
	dl = 8
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(E+aF))))
	*(*float32)(unsafe.Add(a, uint32(D+dl))) = base.F32_convert_i32_u(fd)
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(E+6))))
	*(*float32)(unsafe.Add(a, uint32(D+12))) = base.F32_convert_i32_u(fe)
	dm = D + 16
	dn = E + dl
	do = dk - aF
	if do != 0 {
		D = dm
		dk = do
		E = dn
		goto bo
	}
	if dj == 0 {
		goto b
	}
	dp = dm
	dq = dn
	goto ba
a6:
	F = f
	du = l2 & -4
	G = c
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = int32(*(*int16)(unsafe.Add(a, uint32(G))))
	*(*float32)(unsafe.Add(a, uint32(F))) = base.F32_convert_i32_s(fg)
	aI = 4
	fh = int32(*(*int16)(unsafe.Add(a, uint32(G+2))))
	*(*float32)(unsafe.Add(a, uint32(F+aI))) = base.F32_convert_i32_s(fh)
	dv = 8
	fi = int32(*(*int16)(unsafe.Add(a, uint32(G+aI))))
	*(*float32)(unsafe.Add(a, uint32(F+dv))) = base.F32_convert_i32_s(fi)
	fj = int32(*(*int16)(unsafe.Add(a, uint32(G+6))))
	*(*float32)(unsafe.Add(a, uint32(F+12))) = base.F32_convert_i32_s(fj)
	dw = F + 16
	dx = G + dv
	dy = du - aI
	if dy != 0 {
		F = dw
		du = dy
		G = dx
		goto bp
	}
	if dt == 0 {
		goto b
	}
	dz = dw
	dA = dx
	goto a7
a3:
	H = f
	dE = l2 & -4
	I = c
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*float32)(unsafe.Add(a, uint32(H))) = base.F32_convert_i32_u(fl)
	aL = 4
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(I+1))))
	*(*float32)(unsafe.Add(a, uint32(H+aL))) = base.F32_convert_i32_u(fm)
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(I+2))))
	*(*float32)(unsafe.Add(a, uint32(H+8))) = base.F32_convert_i32_u(fn)
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(I+3))))
	*(*float32)(unsafe.Add(a, uint32(H+12))) = base.F32_convert_i32_u(fo)
	dF = H + 16
	dG = I + aL
	dH = dE - aL
	if dH != 0 {
		H = dF
		dE = dH
		I = dG
		goto bq
	}
	if dD == 0 {
		goto b
	}
	dI = dF
	dJ = dG
	goto a4
aZ:
	dS = f
	dT = c
	dU = Q
	goto a1
aX:
	d0 = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(L)))%32)) | int64(dZ))
	if uint32(L) <= 1023 {
		goto br
	}
	d2 = d0
	d3 = L
bs:
	d4 = d2 + d3<<10
	goto aY
br:
	d1 = base.I32_clz(L) - 21
	d2 = d0 - d1<<20
	d3 = L << (uint(d1) % 32)
	goto bs
}
func Fn6250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, d2, d3, d4, d5, aK, d6, aL, aM, d7, aN, V, aO, e, d int32
	var d8, d9, W, aP, aQ, aR, aS, aT, N, aU, g, aV, h, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, X, Y, a4, a5, a6, i, a7, j, ea, a8, a9 int32
	var eb, ba, ec, ed, bb, bc, bd, be, bf, Z, aa, bg, ee, bh, bi, k int32
	var bj, l, ef, bk, bl, eg, bm, eh, ei, bn, bo, bp, bq, br, ab, ac int32
	var bs, ej, bt, bu, n, bv, o, ek, bw, el, bx, em, en, by, bz, bA int32
	var bB, bC, ad, ae, bD, eo, bE, bF, p, bG, q, ep, bH, eq, bI, er int32
	var es, bJ, bK, bL, bM, bN, af, ag, bO, et, bP, bQ, r, bR, s, eu int32
	var ev, ew, ex, bS, bT, bU, bV, bW, bX, ah, ai, bY, ey, bZ, b0, aj int32
	var ak, al, b1, ez, b2, b3, b4, b5, b6, b7, b8, t, u, b9, eA, eB int32
	var eC, eD, ca, cb, am, an, cc, cd, ce, v, cf, cg, ch, ci, cj, ck int32
	var cl, f, eE, eF, ao, cm, cn, co, eG, cp, eH, O, eI, eJ, w, cq int32
	var P, eK, cr, cs, eL, eM, eN, eO, eP, eQ, ap, R, c, ct, eR, eS int32
	var aq, cu, cv, cw, Q, cx, x, cy, y, cz, cA, cB, cC, cD, cE, cF int32
	var cG, ar, as, cH, cI, cJ, z, cK, A, eT, cL, cM, eU, cN, eV, eW int32
	var cO, cP, cQ, cR, cS, at, au, cT, eX, cU, cV, B, cW, C, eY, cX int32
	var cY, eZ, cZ, e0, e1, c0, c1, c2, c3, c4, av, aw, c5, e2, c6, c7 int32
	var D, c8, E, e3, c9, e4, da, e5, e6, db, dc, dd, de, df, ax, ay int32
	var dg, e7, dh, di, F, dj, G, e8, dk, e9, dl, fa, fb, dm, dn, do int32
	var dp, dq, az, aA, dr, fc, ds, dt, H, du, I, fd, fe, ff, fg, dv int32
	var dw, dx, dy, dz, dA, aB, aC, dB, fh, dC, dD, aD, aE, aF, dE, fi int32
	var dF, dG, dH, dI, dJ, dK, dL, J, K, dM, fj, fk, fl, fm, dN, dO int32
	var aG, aH, dP, dQ, dR, L, dS, dT, dU, dV, dW, dX, S int32
	var aI, aJ, dY, dZ, d0, d1 int64
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw float32
	T = 1
	if l2 == 0 {
		S = T
		goto d
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if aI&-4294967296 != -498216206336 {
		goto h
	}
	U = l1 + 16
	aJ = *(*int64)(unsafe.Add(a, uint32(U)))
	if aJ&-4294967296 != -498216206336 {
		goto h
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2-16))))
	if d3&8 == 0 {
		goto i
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4-16))))
	if d5&8 == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aI)+16)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if d6 != 0 {
		goto k
	}
	aL = 24
l:
	aM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aJ)+16)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if d7 != 0 {
		goto m
	}
	aN = 24
n:
	if aK+aL != aM+aN {
		V = U
		goto e
	}
j:
	d0 = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if d0&-4294967296 != -523986010112 {
		goto o
	}
	cl = 0
p:
	f = l3<<3 + cl
	eE = *(*int32)(unsafe.Add(a, uint32(l1)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	ao = *(*int32)(unsafe.Add(a, uint32(eF)))
	cm = 25494368
	if uint32(ao) < uint32(cm) {
		goto q
	}
	cn = cm
r:
	if uint32(ao) < 25494080 {
		goto s
	}
	co = cn
t:
	eG = base.I32_div_s(ao-co, int32(24))
	switch eG {
	case 0, 1, 8:
		O = 1
		goto c
	case 2, 3, 11:
		goto u
	case 4, 5, 6:
		goto v
	case 7:
		goto w
	case 9, 10, 13:
		goto x
	default:
	case 14:
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b
	return S
e:
	dY = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if dY&-4294967296 != -523986010112 {
		goto z
	}
	aO = 0
A:
	e = l3<<3 + aO
	dZ = *(*int64)(unsafe.Add(a, uint32(V)+24))
	if dZ&-4294967296 != -523986010112 {
		goto B
	}
	d = 0
C:
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	W = *(*int32)(unsafe.Add(a, uint32(d9)))
	aP = 25494368
	if uint32(W) < uint32(aP) {
		goto D
	}
	aQ = aP
E:
	if uint32(W) < 25494080 {
		goto F
	}
	aR = aQ
G:
	aS = W - aR
	if aS == 168 {
		goto H
	}
	N = base.I32_div_s(aS, int32(24))
	switch N {
	case 0:
		goto I
	case 1, 8:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	case 6:
		goto O
	case 7:
		goto a
	default:
	case 11:
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if base.I32_wrap_i64(aI) == base.I32_wrap_i64(aJ) {
		goto j
	}
	V = U
	goto e
h:
	if l0 == l1 {
		goto j
	}
	V = l1 + 16
	goto e
k:
	aL = 96
	goto l
m:
	aN = 96
	goto n
z:
	aO = base.I32_wrap_i64(dY)
	goto A
B:
	d = base.I32_wrap_i64(dZ)
	goto C
D:
	aQ = 25494080
	goto E
F:
	aR = 25493792
	goto G
H:
	aT = l2 << 3
	if aT == 0 {
		S = T
		goto d
	}
	base.MemoryCopy(m, e, d, aT)
	m.StepsLeft = b
	return 1
Q:
	S = T
	goto d
a:
	goto Q
P:
	am = e
	an = d
	cc = l2
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	ce = cd << 16 & -2147483648
	v = cd & 32767
	if v != 0 {
		goto S
	}
	cj = ce
T:
	*(*int64)(unsafe.Add(a, uint32(am))) = base.I64_extend_i32_u(cj) << 32
	ck = cc - 1
	if ck != 0 {
		am = am + 8
		an = an + 2
		cc = ck
		goto R
	}
	goto a
I:
	aj = (l2 - N) & 3
	if aj == 0 {
		goto U
	}
	ak = e
	al = d
	b1 = aj
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_convert_i32_s(ez)
	b2 = 1
	b3 = al + b2
	b4 = ak + 8
	b5 = b1 - b2
	if b5 != 0 {
		ak = b4
		al = b3
		b1 = b5
		goto V
	}
	b6 = b4
	b7 = b3
	b8 = N + aj
W:
	if 4294967292 < uint32(N-l2) {
		goto a
	}
	t = b6
	u = b7
	b9 = l2 - b8
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_s(eA)
	eB = int32(*(*int8)(unsafe.Add(a, uint32(u+1))))
	*(*float64)(unsafe.Add(a, uint32(t+8))) = base.F64_convert_i32_s(eB)
	eC = int32(*(*int8)(unsafe.Add(a, uint32(u+2))))
	*(*float64)(unsafe.Add(a, uint32(t+16))) = base.F64_convert_i32_s(eC)
	eD = int32(*(*int8)(unsafe.Add(a, uint32(u+3))))
	*(*float64)(unsafe.Add(a, uint32(t+24))) = base.F64_convert_i32_s(eD)
	ca = 4
	cb = b9 - ca
	if cb != 0 {
		t = t + 32
		u = u + ca
		b9 = cb
		goto X
	}
	goto a
J:
	bQ = l2 & 3
	if 4 <= uint32(l2) {
		goto Y
	}
	bW = e
	bX = d
Z:
	ah = bW
	ai = bX
	bY = bQ
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_convert_i32_u(ey)
	bZ = 1
	b0 = bY - bZ
	if b0 != 0 {
		ah = ah + 8
		ai = ai + bZ
		bY = b0
		goto aa
	}
	goto a
K:
	bF = l2 & 3
	if 4 <= uint32(l2) {
		goto ab
	}
	bM = e
	bN = d
ac:
	af = bM
	ag = bN
	bO = bF
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = int32(*(*int16)(unsafe.Add(a, uint32(ag))))
	*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_convert_i32_s(et)
	bP = bO - 1
	if bP != 0 {
		af = af + 8
		ag = ag + 2
		bO = bP
		goto ad
	}
	goto a
L:
	bu = l2 & 3
	if 4 <= uint32(l2) {
		goto ae
	}
	bB = e
	bC = d
af:
	ad = bB
	ae = bC
	bD = bu
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_convert_i32_u(eo)
	bE = bD - 1
	if bE != 0 {
		ad = ad + 8
		ae = ae + 2
		bD = bE
		goto ag
	}
	goto a
M:
	bi = l2 & 3
	if 4 <= uint32(l2) {
		goto ah
	}
	bq = e
	br = d
ai:
	ab = bq
	ac = br
	bs = bi
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_convert_i32_s(ej)
	bt = bs - 1
	if bt != 0 {
		ab = ab + 8
		ac = ac + 4
		bs = bt
		goto aj
	}
	goto a
N:
	a6 = l2 & 3
	if 4 <= uint32(l2) {
		goto ak
	}
	be = e
	bf = d
al:
	Z = be
	aa = bf
	bg = a6
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_convert_i32_u(ee)
	bh = bg - 1
	if bh != 0 {
		Z = Z + 8
		aa = aa + 4
		bg = bh
		goto am
	}
	goto a
O:
	aU = l2 & 3
	if 4 <= uint32(l2) {
		goto an
	}
	a2 = e
	a3 = d
ao:
	X = a2
	Y = a3
	a4 = aU
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = *(*float32)(unsafe.Add(a, uint32(Y)))
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_promote_f32(fr)
	a5 = a4 - 1
	if a5 != 0 {
		X = X + 8
		Y = Y + 4
		a4 = a5
		goto ap
	}
	goto a
an:
	g = e
	aV = l2 & -4
	h = d
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = *(*float32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_promote_f32(fn)
	aW = 8
	aX = 4
	fo = *(*float32)(unsafe.Add(a, uint32(h+aX)))
	*(*float64)(unsafe.Add(a, uint32(g+aW))) = base.F64_promote_f32(fo)
	aY = 16
	fp = *(*float32)(unsafe.Add(a, uint32(h+aW)))
	*(*float64)(unsafe.Add(a, uint32(g+aY))) = base.F64_promote_f32(fp)
	fq = *(*float32)(unsafe.Add(a, uint32(h+12)))
	*(*float64)(unsafe.Add(a, uint32(g+24))) = base.F64_promote_f32(fq)
	aZ = g + 32
	a0 = h + aY
	a1 = aV - aX
	if a1 != 0 {
		g = aZ
		aV = a1
		h = a0
		goto aq
	}
	if aU == 0 {
		goto a
	}
	a2 = aZ
	a3 = a0
	goto ao
ak:
	i = e
	a7 = l2 & -4
	j = d
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(ea)
	a8 = 8
	a9 = 4
	eb = *(*int32)(unsafe.Add(a, uint32(j+a9)))
	*(*float64)(unsafe.Add(a, uint32(i+a8))) = base.F64_convert_i32_u(eb)
	ba = 16
	ec = *(*int32)(unsafe.Add(a, uint32(j+a8)))
	*(*float64)(unsafe.Add(a, uint32(i+ba))) = base.F64_convert_i32_u(ec)
	ed = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*float64)(unsafe.Add(a, uint32(i+24))) = base.F64_convert_i32_u(ed)
	bb = i + 32
	bc = j + ba
	bd = a7 - a9
	if bd != 0 {
		i = bb
		a7 = bd
		j = bc
		goto ar
	}
	if a6 == 0 {
		goto a
	}
	be = bb
	bf = bc
	goto al
ah:
	k = e
	bj = l2 & -4
	l = d
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_s(ef)
	bk = 8
	bl = 4
	eg = *(*int32)(unsafe.Add(a, uint32(l+bl)))
	*(*float64)(unsafe.Add(a, uint32(k+bk))) = base.F64_convert_i32_s(eg)
	bm = 16
	eh = *(*int32)(unsafe.Add(a, uint32(l+bk)))
	*(*float64)(unsafe.Add(a, uint32(k+bm))) = base.F64_convert_i32_s(eh)
	ei = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*float64)(unsafe.Add(a, uint32(k+24))) = base.F64_convert_i32_s(ei)
	bn = k + 32
	bo = l + bm
	bp = bj - bl
	if bp != 0 {
		k = bn
		bj = bp
		l = bo
		goto as
	}
	if bi == 0 {
		goto a
	}
	bq = bn
	br = bo
	goto ai
ae:
	n = e
	bv = l2 & -4
	o = d
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(ek)
	bw = 8
	el = int32(*(*uint16)(unsafe.Add(a, uint32(o+2))))
	*(*float64)(unsafe.Add(a, uint32(n+bw))) = base.F64_convert_i32_u(el)
	bx = 4
	em = int32(*(*uint16)(unsafe.Add(a, uint32(o+bx))))
	*(*float64)(unsafe.Add(a, uint32(n+16))) = base.F64_convert_i32_u(em)
	en = int32(*(*uint16)(unsafe.Add(a, uint32(o+6))))
	*(*float64)(unsafe.Add(a, uint32(n+24))) = base.F64_convert_i32_u(en)
	by = n + 32
	bz = o + bw
	bA = bv - bx
	if bA != 0 {
		n = by
		bv = bA
		o = bz
		goto at
	}
	if bu == 0 {
		goto a
	}
	bB = by
	bC = bz
	goto af
ab:
	p = e
	bG = l2 & -4
	q = d
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = int32(*(*int16)(unsafe.Add(a, uint32(q))))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_s(ep)
	bH = 8
	eq = int32(*(*int16)(unsafe.Add(a, uint32(q+2))))
	*(*float64)(unsafe.Add(a, uint32(p+bH))) = base.F64_convert_i32_s(eq)
	bI = 4
	er = int32(*(*int16)(unsafe.Add(a, uint32(q+bI))))
	*(*float64)(unsafe.Add(a, uint32(p+16))) = base.F64_convert_i32_s(er)
	es = int32(*(*int16)(unsafe.Add(a, uint32(q+6))))
	*(*float64)(unsafe.Add(a, uint32(p+24))) = base.F64_convert_i32_s(es)
	bJ = p + 32
	bK = q + bH
	bL = bG - bI
	if bL != 0 {
		p = bJ
		bG = bL
		q = bK
		goto au
	}
	if bF == 0 {
		goto a
	}
	bM = bJ
	bN = bK
	goto ac
Y:
	r = e
	bR = l2 & -4
	s = d
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(eu)
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	*(*float64)(unsafe.Add(a, uint32(r+8))) = base.F64_convert_i32_u(ev)
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	*(*float64)(unsafe.Add(a, uint32(r+16))) = base.F64_convert_i32_u(ew)
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(s+3))))
	*(*float64)(unsafe.Add(a, uint32(r+24))) = base.F64_convert_i32_u(ex)
	bS = r + 32
	bT = 4
	bU = s + bT
	bV = bR - bT
	if bV != 0 {
		r = bS
		bR = bV
		s = bU
		goto av
	}
	if bQ == 0 {
		goto a
	}
	bW = bS
	bX = bU
	goto Z
U:
	b6 = e
	b7 = d
	b8 = N
	goto W
S:
	cf = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(v)))%32)) | int64(ce))
	if uint32(v) <= 1023 {
		goto aw
	}
	ch = cf
	ci = v
ax:
	cj = ch + ci<<10
	goto T
aw:
	cg = base.I32_clz(v) - 21
	ch = cf - cg<<20
	ci = v << (uint(cg) % 32)
	goto ax
o:
	cl = base.I32_wrap_i64(d0)
	goto p
c:
	eI = *(*int32)(unsafe.Add(a, uint32(l0)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI&-1048576)+32))
	w = l2 * O
	m.StepsLeft = b - 1
	cq = Fn1061(m, w)
	a = m.M
	b = m.StepsLeft
	if cq == 0 {
		goto ay
	}
	c = cq
az:
	if w != 0 {
		goto aA
	}
aB:
	eR = *(*int32)(unsafe.Add(a, uint32(l1)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	aq = *(*int32)(unsafe.Add(a, uint32(eS)))
	cu = 25494368
	if uint32(aq) < uint32(cu) {
		goto aC
	}
	cv = cu
aD:
	if uint32(aq) < 25494080 {
		goto aE
	}
	cw = cv
aF:
	Q = base.I32_div_s(aq-cw, int32(24))
	switch Q {
	case 0:
		goto aG
	case 1, 8:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	case 4:
		goto aK
	case 5:
		goto aL
	case 6:
		goto aM
	case 7:
		goto b
	default:
	case 11:
		goto aN
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
u:
	O = 2
	goto c
y:
	O = 16
	goto c
x:
	O = 8
	goto c
v:
	O = 4
	goto c
w:
	cp = l2 << 3
	if cp != 0 {
		goto aO
	}
aP:
	m.StepsLeft = b
	return 1
q:
	cn = 25494080
	goto r
s:
	co = 25493792
	goto t
aO:
	eH = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	base.MemoryCopy(m, f, eH, cp)
	goto aP
ay:
	P = 0
	eK = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(eK+172)))
	cs = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(cs)+68))
	if cr != eL {
		ap = P
		goto f
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cr)+112))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+968))
	if eN != 0 {
		ap = P
		goto f
	}
	m.StepsLeft = b - 1
	Fn3511(m, cs+832)
	a = m.M
	b = m.StepsLeft
	switch P {
	case 0:
		goto aQ
	case 1:
		goto aR
	case 2:
		goto aS
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if R == 0 {
		S = P
		goto d
	}
	c = R
	goto az
f:
	R = ap
	goto g
aQ:
	m.StepsLeft = b - 1
	eQ = Fn1061(m, w)
	a = m.M
	b = m.StepsLeft
	ap = eQ
	goto f
aS:
	m.StepsLeft = b - 1
	eP = Fn1064(m, P, w)
	a = m.M
	b = m.StepsLeft
	R = eP
	goto g
aR:
	m.StepsLeft = b - 1
	eO = Fn1063(m, w, 1)
	a = m.M
	b = m.StepsLeft
	R = eO
	goto g
aA:
	d1 = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if d1&-4294967296 != -523986010112 {
		goto aT
	}
	ct = 0
aU:
	base.MemoryCopy(m, c, ct, w)
	goto aB
aT:
	ct = base.I32_wrap_i64(d1)
	goto aU
aC:
	cv = 25494080
	goto aD
aE:
	cw = 25493792
	goto aF
aV:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
b:
	goto aV
aN:
	aG = f
	aH = c
	dP = l2
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	dR = dQ << 16 & -2147483648
	L = dQ & 32767
	if L != 0 {
		goto aX
	}
	dW = dR
aY:
	*(*int64)(unsafe.Add(a, uint32(aG))) = base.I64_extend_i32_u(dW) << 32
	dX = dP - 1
	if dX != 0 {
		aG = aG + 8
		aH = aH + 2
		dP = dX
		goto aW
	}
	goto b
aG:
	aD = (l2 - Q) & 3
	if aD == 0 {
		goto aZ
	}
	aE = f
	aF = c
	dE = aD
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_convert_i32_s(fi)
	dF = 1
	dG = aF + dF
	dH = aE + 8
	dI = dE - dF
	if dI != 0 {
		aE = dH
		aF = dG
		dE = dI
		goto a0
	}
	dJ = dH
	dK = dG
	dL = Q + aD
a1:
	if 4294967292 < uint32(Q-l2) {
		goto b
	}
	J = dJ
	K = dK
	dM = l2 - dL
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_convert_i32_s(fj)
	fk = int32(*(*int8)(unsafe.Add(a, uint32(K+1))))
	*(*float64)(unsafe.Add(a, uint32(J+8))) = base.F64_convert_i32_s(fk)
	fl = int32(*(*int8)(unsafe.Add(a, uint32(K+2))))
	*(*float64)(unsafe.Add(a, uint32(J+16))) = base.F64_convert_i32_s(fl)
	fm = int32(*(*int8)(unsafe.Add(a, uint32(K+3))))
	*(*float64)(unsafe.Add(a, uint32(J+24))) = base.F64_convert_i32_s(fm)
	dN = 4
	dO = dM - dN
	if dO != 0 {
		J = J + 32
		K = K + dN
		dM = dO
		goto a2
	}
	goto b
aH:
	dt = l2 & 3
	if 4 <= uint32(l2) {
		goto a3
	}
	dz = f
	dA = c
a4:
	aB = dz
	aC = dA
	dB = dt
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_convert_i32_u(fh)
	dC = 1
	dD = dB - dC
	if dD != 0 {
		aB = aB + 8
		aC = aC + dC
		dB = dD
		goto a5
	}
	goto b
aI:
	di = l2 & 3
	if 4 <= uint32(l2) {
		goto a6
	}
	dp = f
	dq = c
a7:
	az = dp
	aA = dq
	dr = di
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = int32(*(*int16)(unsafe.Add(a, uint32(aA))))
	*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_convert_i32_s(fc)
	ds = dr - 1
	if ds != 0 {
		az = az + 8
		aA = aA + 2
		dr = ds
		goto a8
	}
	goto b
aJ:
	c7 = l2 & 3
	if 4 <= uint32(l2) {
		goto a9
	}
	de = f
	df = c
ba:
	ax = de
	ay = df
	dg = c7
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_convert_i32_u(e7)
	dh = dg - 1
	if dh != 0 {
		ax = ax + 8
		ay = ay + 2
		dg = dh
		goto bb
	}
	goto b
aK:
	cV = l2 & 3
	if 4 <= uint32(l2) {
		goto bc
	}
	c3 = f
	c4 = c
bd:
	av = c3
	aw = c4
	c5 = cV
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_convert_i32_s(e2)
	c6 = c5 - 1
	if c6 != 0 {
		av = av + 8
		aw = aw + 4
		c5 = c6
		goto be
	}
	goto b
aL:
	cJ = l2 & 3
	if 4 <= uint32(l2) {
		goto bf
	}
	cR = f
	cS = c
bg:
	at = cR
	au = cS
	cT = cJ
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_convert_i32_u(eX)
	cU = cT - 1
	if cU != 0 {
		at = at + 8
		au = au + 4
		cT = cU
		goto bh
	}
	goto b
aM:
	cx = l2 & 3
	if 4 <= uint32(l2) {
		goto bi
	}
	cF = f
	cG = c
bj:
	ar = cF
	as = cG
	cH = cx
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = *(*float32)(unsafe.Add(a, uint32(as)))
	*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_promote_f32(fw)
	cI = cH - 1
	if cI != 0 {
		ar = ar + 8
		as = as + 4
		cH = cI
		goto bk
	}
	goto b
bi:
	x = f
	cy = l2 & -4
	y = c
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = *(*float32)(unsafe.Add(a, uint32(y)))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_promote_f32(fs)
	cz = 8
	cA = 4
	ft = *(*float32)(unsafe.Add(a, uint32(y+cA)))
	*(*float64)(unsafe.Add(a, uint32(x+cz))) = base.F64_promote_f32(ft)
	cB = 16
	fu = *(*float32)(unsafe.Add(a, uint32(y+cz)))
	*(*float64)(unsafe.Add(a, uint32(x+cB))) = base.F64_promote_f32(fu)
	fv = *(*float32)(unsafe.Add(a, uint32(y+12)))
	*(*float64)(unsafe.Add(a, uint32(x+24))) = base.F64_promote_f32(fv)
	cC = x + 32
	cD = y + cB
	cE = cy - cA
	if cE != 0 {
		x = cC
		cy = cE
		y = cD
		goto bl
	}
	if cx == 0 {
		goto b
	}
	cF = cC
	cG = cD
	goto bj
bf:
	z = f
	cK = l2 & -4
	A = c
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(eT)
	cL = 8
	cM = 4
	eU = *(*int32)(unsafe.Add(a, uint32(A+cM)))
	*(*float64)(unsafe.Add(a, uint32(z+cL))) = base.F64_convert_i32_u(eU)
	cN = 16
	eV = *(*int32)(unsafe.Add(a, uint32(A+cL)))
	*(*float64)(unsafe.Add(a, uint32(z+cN))) = base.F64_convert_i32_u(eV)
	eW = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*float64)(unsafe.Add(a, uint32(z+24))) = base.F64_convert_i32_u(eW)
	cO = z + 32
	cP = A + cN
	cQ = cK - cM
	if cQ != 0 {
		z = cO
		cK = cQ
		A = cP
		goto bm
	}
	if cJ == 0 {
		goto b
	}
	cR = cO
	cS = cP
	goto bg
bc:
	B = f
	cW = l2 & -4
	C = c
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_s(eY)
	cX = 8
	cY = 4
	eZ = *(*int32)(unsafe.Add(a, uint32(C+cY)))
	*(*float64)(unsafe.Add(a, uint32(B+cX))) = base.F64_convert_i32_s(eZ)
	cZ = 16
	e0 = *(*int32)(unsafe.Add(a, uint32(C+cX)))
	*(*float64)(unsafe.Add(a, uint32(B+cZ))) = base.F64_convert_i32_s(e0)
	e1 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	*(*float64)(unsafe.Add(a, uint32(B+24))) = base.F64_convert_i32_s(e1)
	c0 = B + 32
	c1 = C + cZ
	c2 = cW - cY
	if c2 != 0 {
		B = c0
		cW = c2
		C = c1
		goto bn
	}
	if cV == 0 {
		goto b
	}
	c3 = c0
	c4 = c1
	goto bd
a9:
	D = f
	c8 = l2 & -4
	E = c
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_convert_i32_u(e3)
	c9 = 8
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(E+2))))
	*(*float64)(unsafe.Add(a, uint32(D+c9))) = base.F64_convert_i32_u(e4)
	da = 4
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(E+da))))
	*(*float64)(unsafe.Add(a, uint32(D+16))) = base.F64_convert_i32_u(e5)
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(E+6))))
	*(*float64)(unsafe.Add(a, uint32(D+24))) = base.F64_convert_i32_u(e6)
	db = D + 32
	dc = E + c9
	dd = c8 - da
	if dd != 0 {
		D = db
		c8 = dd
		E = dc
		goto bo
	}
	if c7 == 0 {
		goto b
	}
	de = db
	df = dc
	goto ba
a6:
	F = f
	dj = l2 & -4
	G = c
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = int32(*(*int16)(unsafe.Add(a, uint32(G))))
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_convert_i32_s(e8)
	dk = 8
	e9 = int32(*(*int16)(unsafe.Add(a, uint32(G+2))))
	*(*float64)(unsafe.Add(a, uint32(F+dk))) = base.F64_convert_i32_s(e9)
	dl = 4
	fa = int32(*(*int16)(unsafe.Add(a, uint32(G+dl))))
	*(*float64)(unsafe.Add(a, uint32(F+16))) = base.F64_convert_i32_s(fa)
	fb = int32(*(*int16)(unsafe.Add(a, uint32(G+6))))
	*(*float64)(unsafe.Add(a, uint32(F+24))) = base.F64_convert_i32_s(fb)
	dm = F + 32
	dn = G + dk
	do = dj - dl
	if do != 0 {
		F = dm
		dj = do
		G = dn
		goto bp
	}
	if di == 0 {
		goto b
	}
	dp = dm
	dq = dn
	goto a7
a3:
	H = f
	du = l2 & -4
	I = c
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_convert_i32_u(fd)
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(I+1))))
	*(*float64)(unsafe.Add(a, uint32(H+8))) = base.F64_convert_i32_u(fe)
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(I+2))))
	*(*float64)(unsafe.Add(a, uint32(H+16))) = base.F64_convert_i32_u(ff)
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(I+3))))
	*(*float64)(unsafe.Add(a, uint32(H+24))) = base.F64_convert_i32_u(fg)
	dv = H + 32
	dw = 4
	dx = I + dw
	dy = du - dw
	if dy != 0 {
		H = dv
		du = dy
		I = dx
		goto bq
	}
	if dt == 0 {
		goto b
	}
	dz = dv
	dA = dx
	goto a4
aZ:
	dJ = f
	dK = c
	dL = Q
	goto a1
aX:
	dS = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(L)))%32)) | int64(dR))
	if uint32(L) <= 1023 {
		goto br
	}
	dU = dS
	dV = L
bs:
	dW = dU + dV<<10
	goto aY
br:
	dT = base.I32_clz(L) - 21
	dU = dS - dT<<20
	dV = L << (uint(dT) % 32)
	goto bs
}
func Fn6252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, ae, gA, gB, gC, gD, bi, gE, bj, bk, gF, bl, af, bm, e, d int32
	var gG, gH, ag, bn, bo, bp, g, bq, h, i, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ah, ai, bK int32
	var bL, bM, bN, bO, bP, bQ, j, k, bR, bS, bT, aj, bU, bV, bW, ak int32
	var bX, bY, bZ, al, b0, b1, b2, am, b3, b4, b5, b6, b7, b8, b9, an int32
	var ao, ca, cb, cc, ap, cd, ce, cf, cg, l, n, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, aq, ar int32
	var cA, cB, cC, cD, cE, cF, cG, o, p, cH, cI, cJ, as, cK, cL, cM int32
	var at, cN, cO, cP, au, cQ, cR, cS, av, cT, cU, cV, cW, cX, cY, cZ int32
	var aw, ax, c0, c1, c2, ay, c3, c4, c5, az, aA, aB, c6, c7, c8, c9 int32
	var aC, da, db, dc, dd, de, df, q, r, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, aD, dw, aE, aF, dx, dy, dz int32
	var s, dA, dB, dC, dD, dE, J, K, dF, dG, aG, aH, dH, dI, L, N int32
	var dJ, dK, aI, aJ, dL, dM, O, P, dN, dO, dP, f, gI, gJ, aK, dQ int32
	var dR, dS, gK, gL, F, gM, gN, t, dT, G, gO, dU, dV, gP, gQ, gR int32
	var gS, gT, gU, aL, Q, c, dW, gV, gW, aM, dX, dY, dZ, H, d0, u int32
	var v, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int32
	var eg, eh, ei, ej, aN, aO, ek, el, em, en, eo, ep, eq, w, x, er int32
	var es, et, aP, eu, ev, ew, aQ, ex, ey, ez, aR, eA, eB, eC, aS, eD int32
	var eE, eF, eG, eH, eI, eJ, aT, aU, eK, eL, eM, aV, eN, eO, eP, eQ int32
	var y, z, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, aW, aX, fa, fb, fc, fd, fe, ff, fg, A, B int32
	var fh, fi, fj, aY, fk, fl, fm, aZ, fn, fo, fp, a0, fq, fr, fs, a1 int32
	var ft, fu, fv, fw, fx, fy, fz, a2, a3, fA, fB, fC, a4, fD, fE, fF int32
	var a5, a6, a7, fG, fH, fI, fJ, a8, fK, fL, fM, fN, fO, fP, C, D int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var a9, f6, ba, bb, f7, f8, f9, E, ga, gb, gc, gd, ge, R, S, gf int32
	var gg, bc, bd, gh, gi, T, U, gj, gk, be, bf, gl, gm, V, W, gn int32
	var gp, X int32
	var bg, bh, gq, gr, gs, gt int64
	var Y, gu, gv, Z, gw, aa, gx, gy, ab, gz float64
	var ac, ad float32
	I = 1
	if l2 == 0 {
		X = I
		goto d
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if bg&-4294967296 != -498216206336 {
		goto n
	}
	ae = l1 + 16
	bh = *(*int64)(unsafe.Add(a, uint32(ae)))
	if bh&-4294967296 != -498216206336 {
		goto n
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(gA-16))))
	if gB&8 == 0 {
		goto o
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC-16))))
	if gD&8 == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bg)+16)))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if gE != 0 {
		goto q
	}
	bj = 24
r:
	bk = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bh)+16)))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if gF != 0 {
		goto s
	}
	bl = 24
t:
	if bi+bj != bk+bl {
		af = ae
		goto e
	}
p:
	gs = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if gs&-4294967296 != -523986010112 {
		goto u
	}
	dP = 0
v:
	f = dP + l3
	gI = *(*int32)(unsafe.Add(a, uint32(l1)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	aK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	dQ = 25494368
	if uint32(aK) < uint32(dQ) {
		goto w
	}
	dR = dQ
x:
	if uint32(aK) < 25494080 {
		goto y
	}
	dS = dR
z:
	gK = base.I32_div_s(aK-dS, int32(24))
	switch gK {
	case 0:
		F = I
		goto c
	case 1, 8:
		goto A
	case 2, 3, 11:
		goto B
	case 4, 5, 6:
		goto C
	case 7, 9, 10, 13:
		goto D
	default:
	case 14:
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b
	return X
e:
	gq = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if gq&-4294967296 != -523986010112 {
		goto F
	}
	bm = 0
G:
	e = bm + l3
	gr = *(*int64)(unsafe.Add(a, uint32(af)+24))
	if gr&-4294967296 != -523986010112 {
		goto H
	}
	d = 0
I:
	gG = *(*int32)(unsafe.Add(a, uint32(l1)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	ag = *(*int32)(unsafe.Add(a, uint32(gH)))
	bn = 25494368
	if uint32(ag) < uint32(bn) {
		goto J
	}
	bo = bn
K:
	if uint32(ag) < 25494080 {
		goto L
	}
	bp = bo
M:
	g = base.I32_div_s(ag-bp, int32(24))
	switch g - 1 {
	case 0, 7:
		goto N
	default:
	}
	switch g {
	case 0:
		goto O
	case 1, 8:
		goto a
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	case 7:
		goto U
	default:
	case 11:
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if l0 == l1 {
		goto p
	}
	af = l1 + 16
	goto e
o:
	if base.I32_wrap_i64(bg) == base.I32_wrap_i64(bh) {
		goto p
	}
	af = ae
	goto e
q:
	bj = 96
	goto r
s:
	bl = 96
	goto t
F:
	bm = base.I32_wrap_i64(gq)
	goto G
H:
	d = base.I32_wrap_i64(gr)
	goto I
N:
	if l2 == 0 {
		X = I
		goto d
	}
	base.MemoryCopy(m, e, d, l2)
	m.StepsLeft = b
	return 1
J:
	bo = 25494080
	goto K
L:
	bp = 25493792
	goto M
W:
	X = I
	goto d
a:
	goto W
U:
	aI = e
	aJ = d
	dL = l2
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = 0
	Z = *(*float64)(unsafe.Add(a, uint32(aJ)))
	if base.F64_gt(Z, float64(0)) == dM {
		P = dM
		goto f
	}
	if base.F64_ge(Z, float64(255)) != 0 {
		P = 255
		goto f
	}
	O = base.I32_trunc_sat_f64_u(Z)
	gw = base.F64_sub(Z, base.F64_convert_i32_u(O))
	if base.F64_eq(gw, float64(0.5)) != 0 {
		goto Y
	}
	P = base.F64_gt(gw, float64(0.5)) + O
f:
	dN = 1
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(P)
	dO = dL - dN
	if dO != 0 {
		aI = aI + dN
		aJ = aJ + 8
		dL = dO
		goto X
	}
	goto a
T:
	aG = e
	aH = d
	dH = l2
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = 0
	ac = *(*float32)(unsafe.Add(a, uint32(aH)))
	if base.F32_gt(ac, float32(0)) == dI {
		N = dI
		goto g
	}
	if base.F32_ge(ac, float32(255)) != 0 {
		N = 255
		goto g
	}
	L = base.I32_trunc_sat_f32_u(ac)
	gv = base.F64_sub(base.F64_promote_f32(ac), base.F64_convert_i32_u(L))
	if base.F64_eq(gv, float64(0.5)) != 0 {
		goto aa
	}
	N = base.F64_gt(gv, float64(0.5)) + L
g:
	dJ = 1
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(N)
	dK = dH - dJ
	if dK != 0 {
		aG = aG + dJ
		aH = aH + 4
		dH = dK
		goto Z
	}
	goto a
V:
	aE = e
	aF = d
	dx = l2
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	dz = dy << 16 & -2147483648
	s = dy & 32767
	if s != 0 {
		goto ac
	}
	dE = dz
ad:
	Y = base.F64_reinterpret_i64(base.I64_extend_i32_u(dE) << 32)
	if base.F64_gt(Y, float64(0)) == 0 {
		K = 0
		goto h
	}
	if base.F64_ge(Y, float64(255)) != 0 {
		K = 255
		goto h
	}
	J = base.I32_trunc_sat_f64_u(Y)
	gu = base.F64_sub(Y, base.F64_convert_i32_u(J))
	if base.F64_eq(gu, float64(0.5)) != 0 {
		goto ae
	}
	K = base.F64_gt(gu, float64(0.5)) + J
h:
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(K)
	dG = dx - dF
	if dG != 0 {
		aE = aE + dF
		aF = aF + 2
		dx = dG
		goto ab
	}
	goto a
O:
	az = (l2 - g) & 3
	if az == 0 {
		goto af
	}
	aA = e
	aB = d
	c6 = az
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	c8 = 0
	if c8 < c7 {
		goto ah
	}
	c9 = c8
ai:
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(c9)
	aC = 1
	da = aB + aC
	db = aA + aC
	dc = c6 - aC
	if dc != 0 {
		aA = db
		aB = da
		c6 = dc
		goto ag
	}
	dd = db
	de = da
	df = g + az
aj:
	if 4294967292 < uint32(g-l2) {
		goto a
	}
	q = dd
	r = de
	dg = l2 - df
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	di = 0
	if di < dh {
		goto al
	}
	dj = di
am:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dj)
	dk = 1
	dl = int32(*(*int8)(unsafe.Add(a, uint32(r+dk))))
	dm = 0
	if dm < dl {
		goto an
	}
	dn = dm
ao:
	*(*uint8)(unsafe.Add(a, uint32(q+dk))) = uint8(dn)
	do = 2
	dp = int32(*(*int8)(unsafe.Add(a, uint32(r+do))))
	dq = 0
	if dq < dp {
		goto ap
	}
	dr = dq
aq:
	*(*uint8)(unsafe.Add(a, uint32(q+do))) = uint8(dr)
	ds = 3
	dt = int32(*(*int8)(unsafe.Add(a, uint32(r+ds))))
	du = 0
	if du < dt {
		goto ar
	}
	dv = du
as:
	*(*uint8)(unsafe.Add(a, uint32(q+ds))) = uint8(dv)
	aD = 4
	dw = dg - aD
	if dw != 0 {
		q = q + aD
		r = r + aD
		dg = dw
		goto ak
	}
	goto a
P:
	cG = l2 & 3
	if 4 <= uint32(l2) {
		goto at
	}
	cY = e
	cZ = d
au:
	aw = cY
	ax = cZ
	c0 = cG
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = int32(*(*int16)(unsafe.Add(a, uint32(ax))))
	c2 = 0
	if c2 < c1 {
		goto aw
	}
	ay = c2
ax:
	if 255 <= ay {
		goto ay
	}
	c3 = ay
az:
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(c3)
	c4 = 1
	c5 = c0 - c4
	if c5 != 0 {
		aw = aw + c4
		ax = ax + 2
		c0 = c5
		goto av
	}
	goto a
Q:
	cg = l2 & 3
	if 4 <= uint32(l2) {
		goto aA
	}
	cy = e
	cz = d
aB:
	aq = cy
	ar = cz
	cA = cg
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = 255
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if uint32(cB) <= uint32(cC) {
		goto aD
	}
	cD = cC
aE:
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(cD)
	cE = 1
	cF = cA - cE
	if cF != 0 {
		aq = aq + cE
		ar = ar + 2
		cA = cF
		goto aC
	}
	goto a
R:
	bQ = l2 & 3
	if 4 <= uint32(l2) {
		goto aF
	}
	b8 = e
	b9 = d
aG:
	an = b8
	ao = b9
	ca = bQ
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ao)))
	cc = 0
	if cc < cb {
		goto aI
	}
	ap = cc
aJ:
	if 255 <= ap {
		goto aK
	}
	cd = ap
aL:
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(cd)
	ce = 1
	cf = ca - ce
	if cf != 0 {
		an = an + ce
		ao = ao + 4
		ca = cf
		goto aH
	}
	goto a
S:
	bq = l2 & 3
	if 4 <= uint32(l2) {
		goto aM
	}
	bI = e
	bJ = d
aN:
	ah = bI
	ai = bJ
	bK = bq
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = 255
	bM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(bL) <= uint32(bM) {
		goto aP
	}
	bN = bM
aQ:
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bN)
	bO = 1
	bP = bK - bO
	if bP != 0 {
		ah = ah + bO
		ai = ai + 4
		bK = bP
		goto aO
	}
	goto a
aM:
	h = e
	i = d
	br = l2 & -4
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 255
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bs) <= uint32(bt) {
		goto aS
	}
	bu = bt
aT:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bu)
	bv = 255
	bw = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(bv) <= uint32(bw) {
		goto aU
	}
	bx = bw
aV:
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(bx)
	by = 255
	bz = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if uint32(by) <= uint32(bz) {
		goto aW
	}
	bA = bz
aX:
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(bA)
	bB = 255
	bC = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if uint32(bB) <= uint32(bC) {
		goto aY
	}
	bD = bC
aZ:
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(bD)
	bE = 4
	bF = h + bE
	bG = i + 16
	bH = br - bE
	if bH != 0 {
		h = bF
		i = bG
		br = bH
		goto aR
	}
	if bq == 0 {
		goto a
	}
	bI = bF
	bJ = bG
	goto aN
aS:
	bu = bs
	goto aT
aU:
	bx = bv
	goto aV
aW:
	bA = by
	goto aX
aY:
	bD = bB
	goto aZ
aP:
	bN = bL
	goto aQ
aF:
	j = e
	k = d
	bR = l2 & -4
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	bT = 0
	if bT < bS {
		goto a1
	}
	aj = bT
a2:
	if 255 <= aj {
		goto a3
	}
	bU = aj
a4:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bW = 0
	if bW < bV {
		goto a5
	}
	ak = bW
a6:
	if 255 <= ak {
		goto a7
	}
	bX = ak
a8:
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(bX)
	bY = *(*int32)(unsafe.Add(a, uint32(k+8)))
	bZ = 0
	if bZ < bY {
		goto a9
	}
	al = bZ
ba:
	if 255 <= al {
		goto bb
	}
	b0 = al
bc:
	*(*uint8)(unsafe.Add(a, uint32(j+2))) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	b2 = 0
	if b2 < b1 {
		goto bd
	}
	am = b2
be:
	if 255 <= am {
		goto bf
	}
	b3 = am
bg:
	*(*uint8)(unsafe.Add(a, uint32(j+3))) = uint8(b3)
	b4 = 4
	b5 = j + b4
	b6 = k + 16
	b7 = bR - b4
	if b7 != 0 {
		j = b5
		k = b6
		bR = b7
		goto a0
	}
	if bQ == 0 {
		goto a
	}
	b8 = b5
	b9 = b6
	goto aG
a1:
	aj = bS
	goto a2
a3:
	bU = 255
	goto a4
a5:
	ak = bV
	goto a6
a7:
	bX = 255
	goto a8
a9:
	al = bY
	goto ba
bb:
	b0 = 255
	goto bc
bd:
	am = b1
	goto be
bf:
	b3 = 255
	goto bg
aI:
	ap = cb
	goto aJ
aK:
	cd = 255
	goto aL
aA:
	l = e
	n = d
	ch = l2 & -4
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = 255
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if uint32(ci) <= uint32(cj) {
		goto bi
	}
	ck = cj
bj:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ck)
	cl = 255
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(n+2))))
	if uint32(cl) <= uint32(cm) {
		goto bk
	}
	cn = cm
bl:
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(cn)
	co = 255
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(n+4))))
	if uint32(co) <= uint32(cp) {
		goto bm
	}
	cq = cp
bn:
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(cq)
	cr = 255
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(n+6))))
	if uint32(cr) <= uint32(cs) {
		goto bo
	}
	ct = cs
bp:
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(ct)
	cu = 4
	cv = l + cu
	cw = n + 8
	cx = ch - cu
	if cx != 0 {
		l = cv
		n = cw
		ch = cx
		goto bh
	}
	if cg == 0 {
		goto a
	}
	cy = cv
	cz = cw
	goto aB
bi:
	ck = ci
	goto bj
bk:
	cn = cl
	goto bl
bm:
	cq = co
	goto bn
bo:
	ct = cr
	goto bp
aD:
	cD = cB
	goto aE
at:
	o = e
	p = d
	cH = l2 & -4
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*int16)(unsafe.Add(a, uint32(p))))
	cJ = 0
	if cJ < cI {
		goto br
	}
	as = cJ
bs:
	if 255 <= as {
		goto bt
	}
	cK = as
bu:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(cK)
	cL = int32(*(*int16)(unsafe.Add(a, uint32(p+2))))
	cM = 0
	if cM < cL {
		goto bv
	}
	at = cM
bw:
	if 255 <= at {
		goto bx
	}
	cN = at
by:
	*(*uint8)(unsafe.Add(a, uint32(o+1))) = uint8(cN)
	cO = int32(*(*int16)(unsafe.Add(a, uint32(p+4))))
	cP = 0
	if cP < cO {
		goto bz
	}
	au = cP
bA:
	if 255 <= au {
		goto bB
	}
	cQ = au
bC:
	*(*uint8)(unsafe.Add(a, uint32(o+2))) = uint8(cQ)
	cR = int32(*(*int16)(unsafe.Add(a, uint32(p+6))))
	cS = 0
	if cS < cR {
		goto bD
	}
	av = cS
bE:
	if 255 <= av {
		goto bF
	}
	cT = av
bG:
	*(*uint8)(unsafe.Add(a, uint32(o+3))) = uint8(cT)
	cU = 4
	cV = o + cU
	cW = p + 8
	cX = cH - cU
	if cX != 0 {
		o = cV
		p = cW
		cH = cX
		goto bq
	}
	if cG == 0 {
		goto a
	}
	cY = cV
	cZ = cW
	goto au
br:
	as = cI
	goto bs
bt:
	cK = 255
	goto bu
bv:
	at = cL
	goto bw
bx:
	cN = 255
	goto by
bz:
	au = cO
	goto bA
bB:
	cQ = 255
	goto bC
bD:
	av = cR
	goto bE
bF:
	cT = 255
	goto bG
aw:
	ay = c1
	goto ax
ay:
	c3 = 255
	goto az
af:
	dd = e
	de = d
	df = g
	goto aj
ah:
	c9 = c7
	goto ai
al:
	dj = dh
	goto am
an:
	dn = dl
	goto ao
ap:
	dr = dp
	goto aq
ar:
	dv = dt
	goto as
ac:
	dA = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(s)))%32)) | int64(dz))
	if uint32(s) <= 1023 {
		goto bH
	}
	dC = s
	dD = dA
bI:
	dE = dD + dC<<10
	goto ad
bH:
	dB = base.I32_clz(s) - 21
	dC = s << (uint(dB) % 32)
	dD = dA - dB<<20
	goto bI
ae:
	K = J&1 + J
	goto h
aa:
	N = L&1 + L
	goto g
Y:
	P = O&1 + O
	goto f
u:
	dP = base.I32_wrap_i64(gs)
	goto v
c:
	gM = *(*int32)(unsafe.Add(a, uint32(l0)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM&-1048576)+32))
	t = l2 * F
	m.StepsLeft = b - 1
	dT = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	if dT == 0 {
		goto bJ
	}
	c = dT
bK:
	if t != 0 {
		goto bL
	}
bM:
	gV = *(*int32)(unsafe.Add(a, uint32(l1)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	aM = *(*int32)(unsafe.Add(a, uint32(gW)))
	dX = 25494368
	if uint32(aM) < uint32(dX) {
		goto bN
	}
	dY = dX
bO:
	if uint32(aM) < 25494080 {
		goto bP
	}
	dZ = dY
bQ:
	H = base.I32_div_s(aM-dZ, int32(24))
	switch H {
	case 0:
		goto bR
	case 1, 8:
		goto b
	case 2:
		goto bS
	case 3:
		goto bT
	case 4:
		goto bU
	case 5:
		goto bV
	case 6:
		goto bW
	case 7:
		goto bX
	default:
	case 11:
		goto bY
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
B:
	F = 2
	goto c
E:
	F = 16
	goto c
D:
	F = 8
	goto c
C:
	F = 4
	goto c
A:
	if l2 != 0 {
		goto bZ
	}
b0:
	m.StepsLeft = b
	return 1
w:
	dR = 25494080
	goto x
y:
	dS = 25493792
	goto z
bZ:
	gL = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	base.MemoryCopy(m, f, gL, l2)
	goto b0
bJ:
	G = 0
	gO = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(gO+172)))
	dV = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(dV)+68))
	if dU != gP {
		aL = G
		goto i
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(dU)+112))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+968))
	if gR != 0 {
		aL = G
		goto i
	}
	m.StepsLeft = b - 1
	Fn3511(m, dV+832)
	a = m.M
	b = m.StepsLeft
	switch G {
	case 0:
		goto b1
	case 1:
		goto b2
	case 2:
		goto b3
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if Q == 0 {
		X = G
		goto d
	}
	c = Q
	goto bK
i:
	Q = aL
	goto j
b1:
	m.StepsLeft = b - 1
	gU = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	aL = gU
	goto i
b3:
	m.StepsLeft = b - 1
	gT = Fn1064(m, G, t)
	a = m.M
	b = m.StepsLeft
	Q = gT
	goto j
b2:
	m.StepsLeft = b - 1
	gS = Fn1063(m, t, 1)
	a = m.M
	b = m.StepsLeft
	Q = gS
	goto j
bL:
	gt = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if gt&-4294967296 != -523986010112 {
		goto b4
	}
	dW = 0
b5:
	base.MemoryCopy(m, c, dW, t)
	goto bM
b4:
	dW = base.I32_wrap_i64(gt)
	goto b5
bN:
	dY = 25494080
	goto bO
bP:
	dZ = 25493792
	goto bQ
b6:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
b:
	goto b6
bX:
	be = f
	bf = c
	gl = l2
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = 0
	ab = *(*float64)(unsafe.Add(a, uint32(bf)))
	if base.F64_gt(ab, float64(0)) == gm {
		W = gm
		goto k
	}
	if base.F64_ge(ab, float64(255)) != 0 {
		W = 255
		goto k
	}
	V = base.I32_trunc_sat_f64_u(ab)
	gz = base.F64_sub(ab, base.F64_convert_i32_u(V))
	if base.F64_eq(gz, float64(0.5)) != 0 {
		goto b8
	}
	W = base.F64_gt(gz, float64(0.5)) + V
k:
	gn = 1
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(W)
	gp = gl - gn
	if gp != 0 {
		be = be + gn
		bf = bf + 8
		gl = gp
		goto b7
	}
	goto b
bW:
	bc = f
	bd = c
	gh = l2
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = 0
	ad = *(*float32)(unsafe.Add(a, uint32(bd)))
	if base.F32_gt(ad, float32(0)) == gi {
		U = gi
		goto l
	}
	if base.F32_ge(ad, float32(255)) != 0 {
		U = 255
		goto l
	}
	T = base.I32_trunc_sat_f32_u(ad)
	gy = base.F64_sub(base.F64_promote_f32(ad), base.F64_convert_i32_u(T))
	if base.F64_eq(gy, float64(0.5)) != 0 {
		goto ca
	}
	U = base.F64_gt(gy, float64(0.5)) + T
l:
	gj = 1
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(U)
	gk = gh - gj
	if gk != 0 {
		bc = bc + gj
		bd = bd + 4
		gh = gk
		goto b9
	}
	goto b
bY:
	ba = f
	bb = c
	f7 = l2
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	f9 = f8 << 16 & -2147483648
	E = f8 & 32767
	if E != 0 {
		goto cc
	}
	ge = f9
cd:
	aa = base.F64_reinterpret_i64(base.I64_extend_i32_u(ge) << 32)
	if base.F64_gt(aa, float64(0)) == 0 {
		S = 0
		goto m
	}
	if base.F64_ge(aa, float64(255)) != 0 {
		S = 255
		goto m
	}
	R = base.I32_trunc_sat_f64_u(aa)
	gx = base.F64_sub(aa, base.F64_convert_i32_u(R))
	if base.F64_eq(gx, float64(0.5)) != 0 {
		goto ce
	}
	S = base.F64_gt(gx, float64(0.5)) + R
m:
	gf = 1
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(S)
	gg = f7 - gf
	if gg != 0 {
		ba = ba + gf
		bb = bb + 2
		f7 = gg
		goto cb
	}
	goto b
bR:
	a5 = (l2 - H) & 3
	if a5 == 0 {
		goto cf
	}
	a6 = f
	a7 = c
	fG = a5
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	fI = 0
	if fI < fH {
		goto ch
	}
	fJ = fI
ci:
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(fJ)
	a8 = 1
	fK = a7 + a8
	fL = a6 + a8
	fM = fG - a8
	if fM != 0 {
		a6 = fL
		a7 = fK
		fG = fM
		goto cg
	}
	fN = fL
	fO = fK
	fP = H + a5
cj:
	if 4294967292 < uint32(H-l2) {
		goto b
	}
	C = fN
	D = fO
	fQ = l2 - fP
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	fS = 0
	if fS < fR {
		goto cl
	}
	fT = fS
cm:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(fT)
	fU = 1
	fV = int32(*(*int8)(unsafe.Add(a, uint32(D+fU))))
	fW = 0
	if fW < fV {
		goto cn
	}
	fX = fW
co:
	*(*uint8)(unsafe.Add(a, uint32(C+fU))) = uint8(fX)
	fY = 2
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(D+fY))))
	f0 = 0
	if f0 < fZ {
		goto cp
	}
	f1 = f0
cq:
	*(*uint8)(unsafe.Add(a, uint32(C+fY))) = uint8(f1)
	f2 = 3
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(D+f2))))
	f4 = 0
	if f4 < f3 {
		goto cr
	}
	f5 = f4
cs:
	*(*uint8)(unsafe.Add(a, uint32(C+f2))) = uint8(f5)
	a9 = 4
	f6 = fQ - a9
	if f6 != 0 {
		C = C + a9
		D = D + a9
		fQ = f6
		goto ck
	}
	goto b
bS:
	fg = l2 & 3
	if 4 <= uint32(l2) {
		goto ct
	}
	fy = f
	fz = c
cu:
	a2 = fy
	a3 = fz
	fA = fg
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = int32(*(*int16)(unsafe.Add(a, uint32(a3))))
	fC = 0
	if fC < fB {
		goto cw
	}
	a4 = fC
cx:
	if 255 <= a4 {
		goto cy
	}
	fD = a4
cz:
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(fD)
	fE = 1
	fF = fA - fE
	if fF != 0 {
		a2 = a2 + fE
		a3 = a3 + 2
		fA = fF
		goto cv
	}
	goto b
bT:
	eQ = l2 & 3
	if 4 <= uint32(l2) {
		goto cA
	}
	e8 = f
	e9 = c
cB:
	aW = e8
	aX = e9
	fa = eQ
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = 255
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if uint32(fb) <= uint32(fc) {
		goto cD
	}
	fd = fc
cE:
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(fd)
	fe = 1
	ff = fa - fe
	if ff != 0 {
		aW = aW + fe
		aX = aX + 2
		fa = ff
		goto cC
	}
	goto b
bU:
	eq = l2 & 3
	if 4 <= uint32(l2) {
		goto cF
	}
	eI = f
	eJ = c
cG:
	aT = eI
	aU = eJ
	eK = eq
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aU)))
	eM = 0
	if eM < eL {
		goto cI
	}
	aV = eM
cJ:
	if 255 <= aV {
		goto cK
	}
	eN = aV
cL:
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(eN)
	eO = 1
	eP = eK - eO
	if eP != 0 {
		aT = aT + eO
		aU = aU + 4
		eK = eP
		goto cH
	}
	goto b
bV:
	d0 = l2 & 3
	if 4 <= uint32(l2) {
		goto cM
	}
	ei = f
	ej = c
cN:
	aN = ei
	aO = ej
	ek = d0
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = 255
	em = *(*int32)(unsafe.Add(a, uint32(aO)))
	if uint32(el) <= uint32(em) {
		goto cP
	}
	en = em
cQ:
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(en)
	eo = 1
	ep = ek - eo
	if ep != 0 {
		aN = aN + eo
		aO = aO + 4
		ek = ep
		goto cO
	}
	goto b
cM:
	u = f
	v = c
	d1 = l2 & -4
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = 255
	d3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(d2) <= uint32(d3) {
		goto cS
	}
	d4 = d3
cT:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(d4)
	d5 = 255
	d6 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if uint32(d5) <= uint32(d6) {
		goto cU
	}
	d7 = d6
cV:
	*(*uint8)(unsafe.Add(a, uint32(u+1))) = uint8(d7)
	d8 = 255
	d9 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if uint32(d8) <= uint32(d9) {
		goto cW
	}
	ea = d9
cX:
	*(*uint8)(unsafe.Add(a, uint32(u+2))) = uint8(ea)
	eb = 255
	ec = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if uint32(eb) <= uint32(ec) {
		goto cY
	}
	ed = ec
cZ:
	*(*uint8)(unsafe.Add(a, uint32(u+3))) = uint8(ed)
	ee = 4
	ef = u + ee
	eg = v + 16
	eh = d1 - ee
	if eh != 0 {
		u = ef
		v = eg
		d1 = eh
		goto cR
	}
	if d0 == 0 {
		goto b
	}
	ei = ef
	ej = eg
	goto cN
cS:
	d4 = d2
	goto cT
cU:
	d7 = d5
	goto cV
cW:
	ea = d8
	goto cX
cY:
	ed = eb
	goto cZ
cP:
	en = el
	goto cQ
cF:
	w = f
	x = c
	er = l2 & -4
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(x)))
	et = 0
	if et < es {
		goto c1
	}
	aP = et
c2:
	if 255 <= aP {
		goto c3
	}
	eu = aP
c4:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(eu)
	ev = *(*int32)(unsafe.Add(a, uint32(x+4)))
	ew = 0
	if ew < ev {
		goto c5
	}
	aQ = ew
c6:
	if 255 <= aQ {
		goto c7
	}
	ex = aQ
c8:
	*(*uint8)(unsafe.Add(a, uint32(w+1))) = uint8(ex)
	ey = *(*int32)(unsafe.Add(a, uint32(x+8)))
	ez = 0
	if ez < ey {
		goto c9
	}
	aR = ez
da:
	if 255 <= aR {
		goto db
	}
	eA = aR
dc:
	*(*uint8)(unsafe.Add(a, uint32(w+2))) = uint8(eA)
	eB = *(*int32)(unsafe.Add(a, uint32(x+12)))
	eC = 0
	if eC < eB {
		goto dd
	}
	aS = eC
de:
	if 255 <= aS {
		goto df
	}
	eD = aS
dg:
	*(*uint8)(unsafe.Add(a, uint32(w+3))) = uint8(eD)
	eE = 4
	eF = w + eE
	eG = x + 16
	eH = er - eE
	if eH != 0 {
		w = eF
		x = eG
		er = eH
		goto c0
	}
	if eq == 0 {
		goto b
	}
	eI = eF
	eJ = eG
	goto cG
c1:
	aP = es
	goto c2
c3:
	eu = 255
	goto c4
c5:
	aQ = ev
	goto c6
c7:
	ex = 255
	goto c8
c9:
	aR = ey
	goto da
db:
	eA = 255
	goto dc
dd:
	aS = eB
	goto de
df:
	eD = 255
	goto dg
cI:
	aV = eL
	goto cJ
cK:
	eN = 255
	goto cL
cA:
	y = f
	z = c
	eR = l2 & -4
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = 255
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if uint32(eS) <= uint32(eT) {
		goto di
	}
	eU = eT
dj:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(eU)
	eV = 255
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(z+2))))
	if uint32(eV) <= uint32(eW) {
		goto dk
	}
	eX = eW
dl:
	*(*uint8)(unsafe.Add(a, uint32(y+1))) = uint8(eX)
	eY = 255
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(z+4))))
	if uint32(eY) <= uint32(eZ) {
		goto dm
	}
	e0 = eZ
dn:
	*(*uint8)(unsafe.Add(a, uint32(y+2))) = uint8(e0)
	e1 = 255
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(z+6))))
	if uint32(e1) <= uint32(e2) {
		goto do
	}
	e3 = e2
dp:
	*(*uint8)(unsafe.Add(a, uint32(y+3))) = uint8(e3)
	e4 = 4
	e5 = y + e4
	e6 = z + 8
	e7 = eR - e4
	if e7 != 0 {
		y = e5
		z = e6
		eR = e7
		goto dh
	}
	if eQ == 0 {
		goto b
	}
	e8 = e5
	e9 = e6
	goto cB
di:
	eU = eS
	goto dj
dk:
	eX = eV
	goto dl
dm:
	e0 = eY
	goto dn
do:
	e3 = e1
	goto dp
cD:
	fd = fb
	goto cE
ct:
	A = f
	B = c
	fh = l2 & -4
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = int32(*(*int16)(unsafe.Add(a, uint32(B))))
	fj = 0
	if fj < fi {
		goto dr
	}
	aY = fj
ds:
	if 255 <= aY {
		goto dt
	}
	fk = aY
du:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(fk)
	fl = int32(*(*int16)(unsafe.Add(a, uint32(B+2))))
	fm = 0
	if fm < fl {
		goto dv
	}
	aZ = fm
dw:
	if 255 <= aZ {
		goto dx
	}
	fn = aZ
dy:
	*(*uint8)(unsafe.Add(a, uint32(A+1))) = uint8(fn)
	fo = int32(*(*int16)(unsafe.Add(a, uint32(B+4))))
	fp = 0
	if fp < fo {
		goto dz
	}
	a0 = fp
dA:
	if 255 <= a0 {
		goto dB
	}
	fq = a0
dC:
	*(*uint8)(unsafe.Add(a, uint32(A+2))) = uint8(fq)
	fr = int32(*(*int16)(unsafe.Add(a, uint32(B+6))))
	fs = 0
	if fs < fr {
		goto dD
	}
	a1 = fs
dE:
	if 255 <= a1 {
		goto dF
	}
	ft = a1
dG:
	*(*uint8)(unsafe.Add(a, uint32(A+3))) = uint8(ft)
	fu = 4
	fv = A + fu
	fw = B + 8
	fx = fh - fu
	if fx != 0 {
		A = fv
		B = fw
		fh = fx
		goto dq
	}
	if fg == 0 {
		goto b
	}
	fy = fv
	fz = fw
	goto cu
dr:
	aY = fi
	goto ds
dt:
	fk = 255
	goto du
dv:
	aZ = fl
	goto dw
dx:
	fn = 255
	goto dy
dz:
	a0 = fo
	goto dA
dB:
	fq = 255
	goto dC
dD:
	a1 = fr
	goto dE
dF:
	ft = 255
	goto dG
cw:
	a4 = fB
	goto cx
cy:
	fD = 255
	goto cz
cf:
	fN = f
	fO = c
	fP = H
	goto cj
ch:
	fJ = fH
	goto ci
cl:
	fT = fR
	goto cm
cn:
	fX = fV
	goto co
cp:
	f1 = fZ
	goto cq
cr:
	f5 = f3
	goto cs
cc:
	ga = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(E)))%32)) | int64(f9))
	if uint32(E) <= 1023 {
		goto dH
	}
	gc = E
	gd = ga
dI:
	ge = gd + gc<<10
	goto cd
dH:
	gb = base.I32_clz(E) - 21
	gc = E << (uint(gb) % 32)
	gd = ga - gb<<20
	goto dI
ce:
	S = R&1 + R
	goto m
ca:
	U = T&1 + T
	goto l
b8:
	W = V&1 + V
	goto k
}
func Fn6427(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var q, A, r, i, f, j, k, l, e, c, an, B, d, C, D, h int32
	var E, F, G, n, H, ao, ap, aq, I, J, s, K, L, t, N, O int32
	var P, u, v, ar, Q, R, S, T, w, U, V, W, X, as, g, Y int32
	var Z, at, o, au, av, x, aa, ab, aw, ac, ad, ae, y, p, z, af int32
	var ag, ah, ax, ai, aj, ak, al, am int32
	q = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == r {
		goto e
	}
	i = A - r
	f = 0
	j = q
	k = q
	l = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = f + r
	c = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= c {
		goto g
	}
	B = 255
	if uint32((base.I32_clz((c^-1)&B)-29)&B) <= 252 {
		goto a
	}
	d = base.I32_clz(c<<24 ^ -1)
	C = f + d
	if uint32(i) < uint32(C) {
		goto h
	}
	F = -32
	G = e + 1
	n = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if base.B2i32(c == F)&base.B2i32(n&F != -96)|base.B2i32(c == -19)&base.B2i32(-97 < n)|(base.B2i32(c == -16)&base.B2i32(n < -112)|base.B2i32(c == -12)&base.B2i32(-113 < n)) != 0 {
		goto a
	}
	H = c & 255
	if uint32(c) <= 4294967231 {
		goto b
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if -64 <= ao {
		goto a
	}
	if d == 2 {
		goto b
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	if -65 < ap {
		goto a
	}
	if d == 3 {
		goto b
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	if -65 < aq {
		goto a
	}
	if d == 1 {
		af = H
		ag = k
		ah = l
		goto i
	}
b:
	I = -1
	J = int32(int64(I<<(uint(7-d)%32))^int64(I)) & H
	s = d - 1
	K = s & 3
	if K != 0 {
		goto j
	}
	T = e
	w = J
	U = s
	V = k
	W = l
k:
	X = 2
	as = *(*int32)(unsafe.Add(a, uint32(d<<(uint(X)%32))+uint32(_consts[70])))
	if 3 <= uint32(d-X) {
		goto l
	}
	y = w
	p = V
	z = W
m:
	if base.B2i32(z&67108832 == 864)|base.B2i32(uint32(y) < uint32(as)) != 0 {
		goto c
	}
	if 65536 <= uint32(p) {
		goto n
	}
	af = y
	ag = p
	ah = z
i:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	if af == ax {
		goto o
	}
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return 1
a:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b
	return 1
d:
	al = 1
	am = ai + al
	if uint32(am) < uint32(i) {
		f = am
		j = j + al
		k = aj
		l = ak
		goto f
	}
	goto r
g:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	if an == c&255 {
		ai = f
		aj = k
		ak = l
		goto d
	}
	m.StepsLeft = b
	return 0
h:
	if uint32(i) < uint32(f+2) {
		goto q
	}
	D = -32
	h = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	E = -112
	if base.B2i32(c == D)&base.B2i32(h&D != -96)|base.B2i32(c == -19)&base.B2i32(-97 < h)|(base.B2i32(c == -16)&base.B2i32(h < E)|base.B2i32(c == -12)&base.B2i32(E <= h))|(base.B2i32(d == 3)|base.B2i32(-64 <= h)) != 0 {
		goto a
	}
	if uint32(i) < uint32(f+3) {
		goto p
	}
	goto a
o:
	ai = C - 1
	aj = ag
	ak = ah
	goto d
c:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if 1114112 <= uint32(p) {
		goto c
	}
	m.StepsLeft = b
	return 0
j:
	L = e
	t = J
	N = s
	O = K
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = t << 6
	u = 1
	v = L + u
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Q = P | ar&63
	R = N - u
	S = O - u
	if S != 0 {
		L = v
		t = Q
		N = R
		O = S
		goto s
	}
	T = v
	w = Q
	U = R
	V = P
	W = t
	goto k
l:
	g = T + 4
	Y = w
	Z = U
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g-1))))
	o = 63
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g-2))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g-3))))
	x = 6
	aa = at&o | (au&o|(Y<<12|av&o<<(uint(x)%32)))<<(uint(x)%32)
	ab = aa << (uint(x) % 32)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ac = ab | aw&o
	ad = 4
	ae = Z - ad
	if ae != 0 {
		g = g + ad
		Y = ac
		Z = ae
		goto t
	}
	y = ac
	p = ab
	z = aa
	goto m
}
func Fn6587(m *base.Module, l0 int32) {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var A, c, B, b, s, C, D, f, E, i, t, g, F, j, u, G int32
	var H, k, v, I, l, w, J, K, d, L, n, o, N, p, x, y int32
	var e, O, q, r, z, P, Q, R, S int32
	var T, U int64
	_ = K
	A = m.G0
	c = A - 48
	m.G0 = c
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if B != 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		s = *(*int32)(unsafe.Add(a, uint32(b)+1100))
		if s < 2 {
		} else {
			C = *(*int32)(unsafe.Add(a, uint32(b)+52))
			*(*int32)(unsafe.Add(a, uint32(b)+52)) = c + 16
			*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
			*(*int32)(unsafe.Add(a, uint32(c)+32)) = b + 12
			D = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 32
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 52
			f = b + 1104
			E = *(*int32)(unsafe.Add(a, uint32(b)+1104))
			if f == E {
				*(*int64)(unsafe.Add(a, uint32(b)+1120)) = -523986010112
				i = *(*int32)(unsafe.Add(a, uint32(b)+112))
				*(*int32)(unsafe.Add(a, uint32(b)+1104)) = i + 3936
				t = *(*int32)(unsafe.Add(a, uint32(i)+3940))
				*(*int32)(unsafe.Add(a, uint32(b)+1108)) = t
				*(*int32)(unsafe.Add(a, uint32(t))) = f
				*(*int32)(unsafe.Add(a, uint32(i)+3940)) = f
			} else {
			}
			T = *(*int64)(unsafe.Add(a, uint32(b)+1120))
			*(*int64)(unsafe.Add(a, uint32(c)+24)) = T
			g = b + 1128
			F = *(*int32)(unsafe.Add(a, uint32(b)+1128))
			if g == F {
				*(*int32)(unsafe.Add(a, uint32(b)+1140)) = 0
				j = *(*int32)(unsafe.Add(a, uint32(b)+112))
				*(*int32)(unsafe.Add(a, uint32(b)+1128)) = j + 3816
				u = *(*int32)(unsafe.Add(a, uint32(j)+3820))
				*(*int32)(unsafe.Add(a, uint32(b)+1132)) = u
				*(*int32)(unsafe.Add(a, uint32(u))) = g
				*(*int32)(unsafe.Add(a, uint32(j)+3820)) = g
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(b)+1100)) = 0
			G = *(*int32)(unsafe.Add(a, uint32(b)+1140))
			*(*int32)(unsafe.Add(a, uint32(c)+40)) = G
			H = *(*int32)(unsafe.Add(a, uint32(b)+1104))
			if f == H {
				*(*int64)(unsafe.Add(a, uint32(b)+1120)) = -523986010112
				k = *(*int32)(unsafe.Add(a, uint32(b)+112))
				*(*int32)(unsafe.Add(a, uint32(b)+1104)) = k + 3936
				v = *(*int32)(unsafe.Add(a, uint32(k)+3940))
				*(*int32)(unsafe.Add(a, uint32(b)+1108)) = v
				*(*int32)(unsafe.Add(a, uint32(v))) = f
				*(*int32)(unsafe.Add(a, uint32(k)+3940)) = f
			} else {
			}
			*(*int64)(unsafe.Add(a, uint32(b)+1120)) = -523986010112
			I = *(*int32)(unsafe.Add(a, uint32(b)+1128))
			if g == I {
				*(*int32)(unsafe.Add(a, uint32(b)+1140)) = 0
				l = *(*int32)(unsafe.Add(a, uint32(b)+112))
				*(*int32)(unsafe.Add(a, uint32(b)+1128)) = l + 3816
				w = *(*int32)(unsafe.Add(a, uint32(l)+3820))
				*(*int32)(unsafe.Add(a, uint32(b)+1132)) = w
				*(*int32)(unsafe.Add(a, uint32(w))) = g
				*(*int32)(unsafe.Add(a, uint32(l)+3820)) = g
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(b)+1140)) = 0
			J = *(*int32)(unsafe.Add(a, uint32(l0)))
			m.StepsLeft = h - 1
			K = Fn5173(m, J, l0+12, 2)
			a = m.M
			h = m.StepsLeft
			d = *(*int32)(unsafe.Add(a, uint32(c)+8))
			L = *(*int32)(unsafe.Add(a, uint32(d)+1100))
			if 1 < L {
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(c)+12))
				if n == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(d)+1100)) = n
					if n < 2 {
					} else {
						o = d + 1104
						N = *(*int32)(unsafe.Add(a, uint32(d)+1104))
						if o == N {
							*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
							p = *(*int32)(unsafe.Add(a, uint32(d)+112))
							*(*int32)(unsafe.Add(a, uint32(d)+1104)) = p + 3936
							x = *(*int32)(unsafe.Add(a, uint32(p)+3940))
							*(*int32)(unsafe.Add(a, uint32(d)+1108)) = x
							*(*int32)(unsafe.Add(a, uint32(x))) = o
							*(*int32)(unsafe.Add(a, uint32(p)+3940)) = o
						} else {
						}
						U = *(*int64)(unsafe.Add(a, uint32(c)+24))
						*(*int64)(unsafe.Add(a, uint32(d)+1120)) = U
						y = *(*int32)(unsafe.Add(a, uint32(c)+40))
						if y == 0 {
						} else {
							e = *(*int32)(unsafe.Add(a, uint32(c)+8))
							O = *(*int32)(unsafe.Add(a, uint32(e)+1128))
							q = e + 1128
							if O == q {
								*(*int32)(unsafe.Add(a, uint32(e)+1140)) = 0
								r = *(*int32)(unsafe.Add(a, uint32(e)+112))
								*(*int32)(unsafe.Add(a, uint32(e)+1128)) = r + 3816
								z = *(*int32)(unsafe.Add(a, uint32(r)+3820))
								*(*int32)(unsafe.Add(a, uint32(e)+1132)) = z
								*(*int32)(unsafe.Add(a, uint32(z))) = q
								*(*int32)(unsafe.Add(a, uint32(r)+3820)) = q
							} else {
							}
							*(*int32)(unsafe.Add(a, uint32(e)+1140)) = y
						}
					}
				}
			}
			P = *(*int32)(unsafe.Add(a, uint32(c)+32))
			Q = *(*int32)(unsafe.Add(a, uint32(c)+36))
			*(*int32)(unsafe.Add(a, uint32(P))) = Q
			R = *(*int32)(unsafe.Add(a, uint32(c)+16))
			S = *(*int32)(unsafe.Add(a, uint32(c)+20))
			*(*int32)(unsafe.Add(a, uint32(R))) = S
		}
	}
	m.G0 = c + 48
	m.StepsLeft = h
	return
}
func Fn6615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, P, Q, n, R, S, o, T, U, d, p, V, W, q, r, s int32
	var g, t, u, v, X, w, Y, Z, aa, ab, ac, x, y, ad, i, z int32
	var ae, e, h, af, j, ag, ah, ai, aj, ak, al, am, an, ao, A, ap int32
	var B, aq, f, C, k, ar, D, E, as, l, F, at, G, au int32
	var H, av, aw, I, J, K, L, N, O, ax int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P | 2
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = Q + 48
	H = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = -539018395649
	av = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+40)))
	if S&4 != 0 {
		goto c
	}
	d = b - 32
d:
	I = -541165879296
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = H&4294967295 | I
	*(*int64)(unsafe.Add(a, uint32(d))) = aw
	J = base.I64_extend_i32_u(l3) | I
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = J
	K = -498216206336
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = av | K
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(p+32)))
	if L&-4294967296 != K {
		goto e
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(L)
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = V | 8
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = W + 16
f:
	r = base.I32_wrap_i64(H)
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int64)(unsafe.Add(a, uint32(q)+24))
	if N&-4294967296 != -498216206336 {
		goto b
	}
	g = base.I32_wrap_i64(N)
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	u = t - 16
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = X << 3
	if w != 0 {
		goto g
	}
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(s)+52))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Y + (v-ab)<<3
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	x = ac - 16
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y != 0 {
		goto i
	}
	B = x
j:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 0
b:
	aq = *(*int32)(unsafe.Add(a, uint32(s)+52))
	f = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	k = C + f
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f+32))))
	D = ar & 3
	if D != 0 {
		goto k
	}
	E = f
l:
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32((as-C)>>2) <= uint32(r) {
		goto m
	}
	if k != 0 {
		goto n
	}
	l = 4
o:
	if l != 0 {
		goto p
	}
	F = 4
q:
	at = *(*int32)(unsafe.Add(a, uint32(r<<2+F)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = G + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f + at + 33
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(G))) = ax
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int64)(unsafe.Add(a, uint32(au-8))) = J
	m.StepsLeft = c
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	T = *(*int32)(unsafe.Add(a, uint32(o-16)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T+18))))
	d = o + U<<3
	goto d
e:
	q = p + 16
	goto f
g:
	base.MemoryCopy(m, b - -64, t, w)
	goto h
i:
	ad = m.G1
	i = 0
	z = y
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = *(*int64)(unsafe.Add(a, uint32(ae+i)))
	if uint64(O) < 18446743571198377984 {
		goto a
	}
	e = base.I32_wrap_i64(O)
	h = e & -1048576
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if af != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	if ag == 0 {
		goto a
	}
	ah = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(ah)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if ai == 1 {
		goto s
	}
t:
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[11])))
	m.StepsLeft = c - 1
	Fn3508(m, am, e, ao)
	a = m.M
	c = m.StepsLeft
a:
	A = z - 1
	if A != 0 {
		i = i + 8
		z = A
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = ap - 16
	goto j
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+68))
	al = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	if ak != al {
		goto a
	}
	goto t
k:
	E = k - D<<2
	goto l
m:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
n:
	l = k
	goto o
p:
	F = l
	goto q
}
func Fn6646(m *base.Module, l0 int32, l1 int32) {
	var j uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, c, aZ, a0, X, a1, a2, Y, Z, aa, a3, ab, d, ac, a4, a5 int32
	var ad, n, ae, a6, x, k, af, o, h, ag, ah, p, ai, i, a7, g int32
	var y, a8, a9, aj, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, ak int32
	var bl, al, bm, bn, l, bo, am, bp, bq, an, br, bs, bt, bu, z, bv int32
	var bw, bx, by, bz, ao, q, bA, bB, bC, e, r, ap, bD, aq, ar, s int32
	var bE, as, at, au, av, A, B, C, D, E, bF, F, t, bG, G, H int32
	var bH, aw, I, ax, bI, bJ, bK, bL, ay, bM, az, bN, aA, bO, bP, f int32
	var J, u, aB, bQ, aC, aD, v, bR, aE, aF, aG, aH, K, L, N, O int32
	var P, bS, Q, w, bT, R, S, bU, aI, T, aJ, bV, bW, bX, bY, aK int32
	var bZ, aL, b0, b1, aM, b2, aN, b3, aO, aP, b4, b5, aQ, b6, b7, aR int32
	var b8, b9, ca, cb, U, cc, cd, aS, ce, aT, cf, cg, aU, ch, ci, aV int32
	var cj, ck, cl, cm, V, cn, co, aW, cp int32
	var aX, W, cq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ba, bc, be, bg, bh, bj, bl, bm, bv, by, bG, bT, cc, ce, cn, cp
	aY = m.G0
	c = aY - 32
	m.G0 = c
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if aZ != 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[71]))
	X = *(*int32)(unsafe.Add(a, uint32(a0)+80))
	if X == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	a2 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, 8460634, a1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = a2
e:
	Y = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	Z = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	m.StepsLeft = b - 1
	aa = Fn1044(m, Y)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto l
	}
	aN = aa
m:
	b3 = m.G1
	aO = 40
	*(*int32)(unsafe.Add(a, uint32(b3+aO))) = aN
	aP = 8530256
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+aO)))
	m.StepsLeft = b - 1
	aQ = Fn927(m, b5)
	a = m.M
	b = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, _consts[74]))
	if b6 < 0 {
		goto n
	}
	m.StepsLeft = b - 1
	b7 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aR = b7
o:
	b8 = *(*int32)(unsafe.Add(a, _consts[75]))
	b9 = *(*int32)(unsafe.Add(a, _consts[76]))
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if ca == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	cb = Fn1018(m, aP)
	a = m.M
	b = m.StepsLeft
	U = 25925896
	m.StepsLeft = b - 1
	cc = Fn985(m, aP, cb, 1, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, U)
	a = m.M
	b = m.StepsLeft
p:
	m.StepsLeft = b - 1
	cd = Fn1018(m, aQ)
	a = m.M
	b = m.StepsLeft
	aS = 25925896
	m.StepsLeft = b - 1
	ce = Fn985(m, aQ, cd, 1, aS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[76])) = b9
	*(*int32)(unsafe.Add(a, _consts[75])) = b8
	if base.B2i32(aR == 0) == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aT = 8530192
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf+40)))
	m.StepsLeft = b - 1
	aU = Fn927(m, cg)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, _consts[74]))
	if ch < 0 {
		goto s
	}
	m.StepsLeft = b - 1
	ci = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aV = ci
t:
	cj = *(*int32)(unsafe.Add(a, _consts[75]))
	ck = *(*int32)(unsafe.Add(a, _consts[76]))
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if cl == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	cm = Fn1018(m, aT)
	a = m.M
	b = m.StepsLeft
	V = 25925896
	m.StepsLeft = b - 1
	cn = Fn985(m, aT, cm, 1, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, V)
	a = m.M
	b = m.StepsLeft
u:
	m.StepsLeft = b - 1
	co = Fn1018(m, aU)
	a = m.M
	b = m.StepsLeft
	aW = 25925896
	m.StepsLeft = b - 1
	cp = Fn985(m, aU, co, 1, aW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[76])) = ck
	*(*int32)(unsafe.Add(a, _consts[75])) = cj
	if base.B2i32(aV == 0) == 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if a3 == 0 {
		goto g
	}
x:
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	J = 0
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = u & 128
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = u & 15
	if aC == J {
		L = J
		N = J
		goto a
	}
	aD = m.G1
	v = aD + 52
	bR = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bR != aE&1073741823 {
		R = 63
		goto b
	}
	if u&3 != 1 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aF == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aF - 1
	S = 0
y:
	if S == 0 {
		goto z
	}
	b2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b2+40))) = S
	goto f
A:
	aN = aA
	goto m
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if ab == 0 {
		goto B
	}
	by = 25954320
	bz = *(*int32)(unsafe.Add(a, _consts[71]))
	ao = c + 12
	m.StepsLeft = b - 1
	Fn6651(m, bz, ab, ao)
	a = m.M
	b = m.StepsLeft
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = q
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = int32(int64(bA) | int64(int32(1)<<(uint(bB)%32)))
	bC = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	Fn6647(m, bC, ao)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = r & 128
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = r & 15
	if aq == q {
		B = q
		C = q
		goto c
	}
	ar = m.G1
	s = ar + 52
	bE = *(*int32)(unsafe.Add(a, uint32(s)+20))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bE != as&1073741823 {
		G = 63
		goto d
	}
	if r&3 != 1 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if at == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = at - 1
	H = 0
C:
	if H != 0 {
		goto D
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bH != 0 {
		goto E
	}
F:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az
	bN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	aA = Fn1044(m, bN)
	a = m.M
	b = m.StepsLeft
	if aA != az {
		goto A
	}
j:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bP == 0 {
		goto g
	}
	goto x
D:
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(bO+40))) = H
	goto f
G:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
B:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	if d != 0 {
		goto H
	}
I:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	bu = Fn1039(m, l1+12, bt, 0)
	a = m.M
	b = m.StepsLeft
	if bu != 0 {
		goto G
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z == 0 {
		goto j
	}
	bv = 8
	bw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+8))))
	bx = bw - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(z)+8)), uint32(bx))
	goto j
H:
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(a4) <= uint32(ac) {
		goto J
	}
K:
	bm = 4
	bn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+4))))
	l = bn + ac*40
	bo = 8422814
	am = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(bo))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+4)), uint32(am))
	bp = 8
	bq = c + bp
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+8)), uint32(bq))
	an = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+32)), uint32(an))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+24)), uint32(am))
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	bs = br + an
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+8)), uint32(bs))
	goto I
J:
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+8))))
	ad = a5 + 1
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n != 0 {
		goto L
	}
	x = 102
M:
	if uint32(x) < uint32(ad) {
		goto N
	}
	k = x
O:
	aX = base.I64_extend_i32_u(k) * 40
	if base.I32_wrap_i64(int64(uint64(aX)>>32)) != 0 {
		goto P
	}
	af = base.I32_wrap_i64(aX)
Q:
	m.StepsLeft = b - 1
	o = Fn909(m, af)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto R
	}
S:
	if n != 0 {
		goto T
	}
U:
	bl = 4
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+4))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+4)), uint32(o))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if al != 0 {
		goto V
	}
W:
	goto K
L:
	ae = 1
	a6 = base.I32_div_u_s(ae<<(uint(0-base.I32_clz(n*80-ae))%32), int32(40))
	x = a6
	goto M
N:
	k = ad
	goto O
P:
	af = -1
	goto Q
R:
	h = o
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = W
	*(*int64)(unsafe.Add(a, uint32(h+16))) = W
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ag
	*(*int64)(unsafe.Add(a, uint32(h+24))) = W
	*(*int32)(unsafe.Add(a, uint32(h+32))) = ag
	ah = h + 40
	if ah != o+k*40 {
		h = ah
		goto X
	}
	goto S
T:
	p = 0
	ai = n
Y:
	j++
	if j&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = p + o
	a7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d)+4))))
	g = a7 + p
	y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+32))))
	if y&256 != 0 {
		goto Z
	}
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	aj = a9
aa:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(aj))
	ba = 4
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+4))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+4)), uint32(bb))
	bc = 8
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+8)), uint32(bd))
	be = 28
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+28))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+28)), uint32(bf))
	bg = 16
	cq = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, uint32(g)+16))))
	atomic.StoreUint64((*uint64)(unsafe.Add(a, uint32(i)+16)), uint64(cq))
	bh = 24
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+24))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+24)), uint32(bi))
	bj = 32
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+32))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+32)), uint32(bk))
	ak = ai - 1
	if ak != 0 {
		p = p + 40
		ai = ak
		goto Y
	}
	goto U
ab:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8613916
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if 4784128 <= uint32(y) {
		goto ab
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>16)*12)+uint32(_consts[73])))
	aj = a8
	goto aa
V:
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
	goto W
d:
	H = G
	goto C
c:
	D = e + 4
ac:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	bF = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(D))), base.Ui32(E), base.Ui32(B)))
	if E != bF {
		goto ac
	}
	F = 0
	if base.B2i32(aq == F)|base.B2i32(ap == F) == F {
		goto ad
	}
ae:
	t = 0
	if base.B2i32(bD == t)&base.B2i32(t <= E) != 0 {
		G = t
		goto d
	}
	bG = base.AtomicNotify(m, D, int32(0), int32(1))
	G = t
	goto d
i:
	if ap != 0 {
		goto af
	}
ag:
	au = as << 1 & (r << 29) >> 31 & 2147483647
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(av))) = A
	if A == ar+124 {
		B = au
		C = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A-4))) = av
	B = au
	C = s
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(s)+80)) = e + 16
	goto ag
ad:
	*(*int32)(unsafe.Add(a, uint32(C)+80)) = 0
	goto ae
E:
	aw = 0
	I = aw
	ax = aw
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+I)))
	bK = *(*int32)(unsafe.Add(a, _consts[71]))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+324))
	m.StepsLeft = b - 1
	m.T0[bL].(func(*base.Module, int32))(m, bJ)
	a = m.M
	b = m.StepsLeft
	ay = ax + 1
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(ay) < uint32(bM) {
		I = I + 4
		ax = ay
		goto ah
	}
	goto F
b:
	S = R
	goto y
a:
	O = f + 4
ai:
	j++
	if j&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	bS = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(O))), base.Ui32(P), base.Ui32(L)))
	if P != bS {
		goto ai
	}
	Q = 0
	if base.B2i32(aC == Q)|base.B2i32(aB == Q) == Q {
		goto aj
	}
ak:
	w = 0
	if base.B2i32(bQ == w)&base.B2i32(w <= P) != 0 {
		R = w
		goto b
	}
	bT = base.AtomicNotify(m, O, int32(0), int32(1))
	R = w
	goto b
h:
	if aB != 0 {
		goto al
	}
am:
	aG = aE << 1 & (u << 29) >> 31 & 2147483647
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(aH))) = K
	if K == aD+124 {
		L = aG
		N = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K-4))) = aH
	L = aG
	N = v
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = f + 16
	goto am
aj:
	*(*int32)(unsafe.Add(a, uint32(N)+80)) = 0
	goto ak
z:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bU != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z != aL {
		goto ap
	}
aq:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if b0 == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[71]))
	aM = *(*int32)(unsafe.Add(a, uint32(b1)+84))
	if aM == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 0
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
an:
	aI = 0
	T = aI
	aJ = aI
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+T)))
	bX = *(*int32)(unsafe.Add(a, _consts[71]))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+324))
	m.StepsLeft = b - 1
	m.T0[bY].(func(*base.Module, int32))(m, bW)
	a = m.M
	b = m.StepsLeft
	aK = aJ + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(aK) < uint32(bZ) {
		T = T + 4
		aJ = aK
		goto ar
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
	goto aq
n:
	aR = 0
	goto o
q:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	aV = 0
	goto t
v:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto w
}
func Fn6727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, f, O, A, B, C, P, as, D, at, d, au, k, p, av, aw int32
	var ax, ay, az, aA, Q, R, aB, S, q, o, aC, aD, T, aE, aF, aG int32
	var aH, aI, aJ, aK, U, aL, r, aM, aN, E, aO, aP, h, aQ, c, F int32
	var V, aR, aS, aT, W, X, Y, Z, aa, aU, G, H, ab, s, ac, ad int32
	var ae, aV, aW, af, ag, aX, ah, t, I, u, aY, aZ, v, g, a0, l int32
	var n, a1, j, w, a2, ai, aj, J, a3, ak, al, a4, am, an, K, a5 int32
	var ao, ap, L, x, aq, N, y int32
	var i, z int64
	var e, a6, a7 float64
	ar = m.G0
	f = ar - 16
	m.G0 = f
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	e = base.F64_reinterpret_i64(i)
	if uint64(i) <= 18446743528248705023 {
		goto n
	}
	switch base.I32_wrap_i64(int64(uint64(i)>>32)) & 15 {
	case 0:
		goto d
	default:
	case 2:
		goto o
	case 4:
		goto p
	case 6:
		goto q
	case 8:
		goto r
	case 13:
		goto s
	case 14:
		goto t
	case 15:
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599886
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return y
i:
	if n&512 == 0 {
		N = l
		goto j
	}
	if n&2048 != 0 {
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n&64 != 0 {
		goto w
	}
	j = a1
x:
	w = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n&1024 != 0 {
		goto y
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	am = (a4 + 208) & 255
	if uint32(w) < 2 {
		x = am
		goto e
	}
	an = am
	K = j + 2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	ao = an*10 + (a5+208)&255
	ap = K + 2
	if uint32(ap) < uint32(j+w<<1) {
		an = ao
		K = ap
		goto z
	}
	L = ao
A:
	if L < 0 {
		N = l
		goto j
	}
	x = L
e:
	aq = 1
	N = x<<(uint(aq)%32) | aq
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	y = 1
	goto b
a:
	if g == 0 {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	l = g
	n = a0
	goto i
o:
	h = base.I32_wrap_i64(i)
	aQ = m.G0
	c = aQ - 32
	m.G0 = c
	if 256 <= uint32(h) {
		goto C
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[26])))
	W = *(*int32)(unsafe.Add(a, uint32(aT+h<<2)+uint32(_consts[27])))
	if W != 0 {
		u = W
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	Z = c + 28
	aa = c + 16
D:
	G = Z
	H = aa
	ab = 1
	s = h
E:
	ac = G - H
	if ac <= 9 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	aW = Fn622(m, H, s)
	a = m.M
	b = m.StepsLeft
	af = aW
H:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ag)
	if ab != 0 {
		goto I
	}
J:
	ah = c + 16
	m.StepsLeft = b - 1
	t = Fn6707(m, l0, ah, af-ah, c+8)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		v = t
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+892)) = t
	*(*float64)(unsafe.Add(a, uint32(I)+880)) = base.F64_convert_i32_s(h)
	*(*int32)(unsafe.Add(a, uint32(I)+888)) = 10
	v = t
f:
	m.G0 = c + 32
	g = v
	goto a
s:
	*(*uint32)(unsafe.Add(a, uint32(f)+12)) = uint32(i)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 32
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aL
	m.StepsLeft = b - 1
	r = Fn5390(m, l0, f+12, 10)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto K
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aM&8 != 0 {
		E = r
		goto l
	}
	m.StepsLeft = b - 1
	aN = Fn6706(m, l0, r)
	a = m.M
	b = m.StepsLeft
	E = aN
l:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	g = E
	goto a
u:
	U = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 634, U, 1)
	a = m.M
	b = m.StepsLeft
	y = U
	goto b
q:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[23])))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+2112))
	g = aK
	goto a
p:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[23])))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+1300))
	g = aH
	goto a
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[23])))
	if base.I32_wrap_i64(i) != 0 {
		goto L
	}
	T = 544
M:
	aE = *(*int32)(unsafe.Add(a, uint32(aD+T)))
	g = aE
	goto a
d:
	D = 0
	at = m.G0
	d = at - 48
	m.G0 = d
	if base.B2i32(base.F64_ge(e, float64(-2.147483648e+09)) == D)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(e)&9223372036854775807))|(base.B2i32(base.F64_le(e, float64(2.147483647e+09)) == D)|base.F64_ne(e, base.F64_trunc(e))) == D {
		goto N
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	p = *(*int32)(unsafe.Add(a, uint32(k)+892))
	if p == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+888))
	if av != 10 {
		goto g
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(k)+880))
	if base.F64_ne(e, a6) != 0 {
		goto g
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aw&8 != 0 {
		o = p
		goto c
	}
	m.StepsLeft = b - 1
	ax = Fn6706(m, l0, p)
	a = m.M
	b = m.StepsLeft
	o = ax
c:
	m.G0 = d + 48
	g = o
	goto a
n:
	O = 0
	if base.B2i32(base.F64_le(e, float64(2.147483647e+09)) == O)|(base.B2i32(base.F64_ge(e, float64(-2.147483648e+09)) == O)|base.B2i32(9218868437227405311 < uint64(i&9223372036854775807))) != 0 {
		goto d
	}
	A = base.I32_trunc_sat_f64_s(e)
	if base.B2i32(A < 0)|base.F64_ne(e, base.F64_convert_i32_s(A)) != 0 {
		goto d
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = A<<(uint(B)%32) | B
	y = B
	goto b
t:
	C = base.I32_wrap_i64(i)
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if P&8 != 0 {
		l = C
		n = P
		goto i
	}
	m.StepsLeft = b - 1
	as = Fn6706(m, l0, C)
	a = m.M
	b = m.StepsLeft
	g = as
	goto a
N:
	m.StepsLeft = b - 1
	au = Fn1780(m, l0, base.I32_trunc_sat_f64_s(e))
	a = m.M
	b = m.StepsLeft
	o = au
	goto c
g:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(d))) = z
	ay = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if ay&1 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	az = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, _consts[79])) = 6
	*(*int64)(unsafe.Add(a, _consts[80])) = 94489280506
	aA = 101
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(aA)
	*(*int32)(unsafe.Add(a, _consts[82])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[83])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[84])) = 9
	*(*int32)(unsafe.Add(a, _consts[85])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
m:
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 32
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d
	Q = d + 32
	m.StepsLeft = b - 1
	Fn10886(m, e, Q)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(R+aB))) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	m.StepsLeft = b - 1
	q = Fn6707(m, l0, d, R, Q)
	a = m.M
	b = m.StepsLeft
	if q == S {
		o = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+892)) = q
	*(*float64)(unsafe.Add(a, uint32(k)+880)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+888)) = 10
	o = q
	goto c
L:
	T = 1876
	goto M
K:
	E = 0
	goto l
k:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aY&8 != 0 {
		v = u
		goto f
	}
	m.StepsLeft = b - 1
	aZ = Fn6706(m, l0, u)
	a = m.M
	b = m.StepsLeft
	v = aZ
	goto f
O:
	aU = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aU)
	G = Y
	H = c + 16 | 1
	ab = 0
	s = 0 - h
	goto E
h:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	Y = c + 28
	if h < X {
		goto O
	}
	Z = Y
	aa = c + 16
	goto D
C:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	V = *(*int32)(unsafe.Add(a, uint32(F)+892))
	if V == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)+888))
	if aR != 10 {
		goto h
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(F)+880))
	if base.F64_ne(a7, base.F64_convert_i32_s(h)) != 0 {
		goto h
	}
	u = V
	goto k
F:
	ad = 1
	ae = int32(uint32((32-base.I32_clz(s|ad))*1233) >> 12)
	aV = *(*int32)(unsafe.Add(a, uint32(ae<<2)+uint32(_consts[24])))
	if ac < ae-base.B2i32(uint32(s) < uint32(aV))+ad {
		af = G
		goto H
	}
	goto G
I:
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	goto J
B:
	y = 0
	goto b
v:
	x = int32(uint32(n) >> 16)
	goto e
w:
	j = l + 8
	goto x
y:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ai = (a2 - 48) & 255
	if uint32(w) < 2 {
		x = ai
		goto e
	}
	aj = ai
	J = j + 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ak = aj*10 + (a3-48)&255
	al = J + 1
	if uint32(al) < uint32(w+j) {
		aj = ak
		J = al
		goto P
	}
	L = ak
	goto A
}
func Fn6741(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var C, b, c, D, f, l, n, o, p, E, F, d, G, g, q, H int32
	var I, J, K, h, r, L, i, s, N, O, t, P, j, u, Q, R int32
	var k, v, S, T, U, V, w, x, y int32
	var z, A, W, B int64
	C = m.G0
	b = C - 32
	m.G0 = b
	c = l0 + 1104
	D = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if c == D {
		*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
		f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = f + 3936
		l = *(*int32)(unsafe.Add(a, uint32(f)+3940))
		*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = l
		*(*int32)(unsafe.Add(a, uint32(l))) = c
		*(*int32)(unsafe.Add(a, uint32(f)+3940)) = c
	} else {
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	z = *(*int64)(unsafe.Add(a, uint32(l0)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	o = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	p = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if F == p {
		*(*int64)(unsafe.Add(a, uint32(l1))) = z
		w = o
		x = n
		y = p
	} else {
		d = l0 + 1128
		G = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
		if d == G {
			*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
			g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = g + 3816
			q = *(*int32)(unsafe.Add(a, uint32(g)+3820))
			*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = q
			*(*int32)(unsafe.Add(a, uint32(q))) = d
			*(*int32)(unsafe.Add(a, uint32(g)+3820)) = d
		} else {
		}
		H = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
		*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
		J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
		K = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
		if c == K {
			*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
			h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = h + 3936
			r = *(*int32)(unsafe.Add(a, uint32(h)+3940))
			*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = r
			*(*int32)(unsafe.Add(a, uint32(r))) = c
			*(*int32)(unsafe.Add(a, uint32(h)+3940)) = c
		} else {
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
		L = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
		if d == L {
			*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = i + 3816
			s = *(*int32)(unsafe.Add(a, uint32(i)+3820))
			*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = s
			*(*int32)(unsafe.Add(a, uint32(s))) = d
			*(*int32)(unsafe.Add(a, uint32(i)+3820)) = d
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
		N = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		O = *(*int32)(unsafe.Add(a, uint32(N)))
		m.StepsLeft = e - 1
		t = Fn1079(m, O, l0, b+24)
		a = m.M
		e = m.StepsLeft
		if t != 0 {
			*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 2
			P = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
			if c == P {
				*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
				j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
				*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = j + 3936
				u = *(*int32)(unsafe.Add(a, uint32(j)+3940))
				*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = u
				*(*int32)(unsafe.Add(a, uint32(u))) = c
				*(*int32)(unsafe.Add(a, uint32(j)+3940)) = c
			} else {
			}
			A = *(*int64)(unsafe.Add(a, uint32(b)+24))
			*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = A
			Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
			R = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
			if d == R {
				*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
				k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
				*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = k + 3816
				v = *(*int32)(unsafe.Add(a, uint32(k)+3820))
				*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = v
				*(*int32)(unsafe.Add(a, uint32(v))) = d
				*(*int32)(unsafe.Add(a, uint32(k)+3820)) = d
				W = *(*int64)(unsafe.Add(a, uint32(b)+24))
				B = W
			} else {
				B = A
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = H
			*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = Q
			*(*int64)(unsafe.Add(a, uint32(l1))) = B
		} else {
		}
		S = *(*int32)(unsafe.Add(a, uint32(b)+4))
		T = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(S))) = T
		U = *(*int32)(unsafe.Add(a, uint32(b)+16))
		V = *(*int32)(unsafe.Add(a, uint32(b)+20))
		w = U
		x = V
		y = t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	m.G0 = b + 32
	m.StepsLeft = e
	return y
}
func Fn6750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var l, D, b, v, E, e, F, n, G, w, o, p, H, x, i, q int32
	var I, J, K, L, N, O, r, y, s, P, Q, R, t, S, T, j int32
	var U, V, z, W, f, X, Y, Z, A, B, aa, u, ab, h, ac, ad int32
	var ae, C int32
	var c, g, k int64
	l = 0
	D = m.G0
	b = D - 400
	m.G0 = b
	if l1 != 0 {
		goto c
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if v != 0 {
		goto e
	}
	C = l
f:
	m.G0 = b + 400
	m.StepsLeft = d
	return C
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto d
g:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + 132
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = c
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 25432296
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	n = b + 192
	G = m.G0
	w = G - 16
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = c
	m.G0 = w + 16
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = g
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = o
	p = b + 288
	H = m.G0
	x = H - 16
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = g
	m.G0 = x + 16
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = k
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+396)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = i
	m.StepsLeft = d - 1
	Fn4940(m, b+128, i)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn6591(m, b+8)
	a = m.M
	d = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if q == i {
		h = l
		goto a
	}
	if q == 2 {
		goto i
	}
j:
	if q == 1 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = *(*int32)(unsafe.Add(a, uint32(O)+12))
	y = r & 3
	if 2 <= uint32(y) {
		goto m
	}
	t = r & -4
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	if S&1 != 0 {
		goto n
	}
	j = t
o:
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if U&1 != 0 {
		goto p
	}
	z = j
q:
	W = *(*int32)(unsafe.Add(a, uint32(z+32)))
	f = W
b:
	if l2 == 0 {
		goto r
	}
	if l1 == 0 {
		goto s
	}
t:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
s:
	h = f
a:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 25432296
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+396)))
	if 3 <= uint32(ac) {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	C = h
	goto f
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if I == 2 {
		h = l
		goto a
	}
	goto j
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	f = K
	goto b
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+368))
	f = N
	goto b
m:
	if y == 3 {
		goto h
	}
	s = r & -4
	P = 0
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if Q&1 == P {
		f = s
		goto b
	}
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	f = R & -8
	goto b
n:
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	j = T & -8
	goto o
p:
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	z = V & -8
	goto q
r:
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	A = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aa = base.B2i32(A != B)
	if A != B {
		goto u
	}
	u = f
v:
	if l1 == 0 {
		h = u
		goto a
	}
	if aa == 0 {
		goto t
	}
	h = u
	goto a
u:
	u = 0
	goto v
}
func Fn6871(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var u, aj, b, ak, I, J, al, v, w, K, am, x, an, ao, L, k int32
	var q, e, N, l, O, ap, aq, P, y, z, A, Q, ar, as, at, au int32
	var av, aw, ax, ay, az, R, n, r, f, S, o, T, aA, aB, U, B int32
	var C, D, V, aC, aD, aE, aF, aG, aH, aI, W, aJ, s, i, c, aK int32
	var X, t, aL, Y, aM, p, aN, aO, aP, aQ, aR, Z, aS, aT, aU, aV int32
	var aW, aa, ab, aX, aY, aZ, a0, a1, E, ac, a2, ad, a3, a4, F, a5 int32
	var a6, a7, a8, j int32
	var g, ae, af, ag, ah, a9, G, ba, H, bb int64
	var h, ai float64
	_ = ak
	u = 0
	aj = m.G0
	b = aj - 32
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	ak = base.B2i32(uint64(g) < 18446743528248705024)
	if uint64(g) < 18446743528248705024 {
		goto h
	}
	I = base.I32_wrap_i64(int64(uint64(g)>>32)) & 15
i:
	switch I {
	case 0, 2:
		goto j
	default:
	case 8:
		goto k
	case 13:
		goto l
	case 14:
		goto m
	case 15:
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	m.StepsLeft = d
	return j
m:
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(g)
	W = 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + W
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	s = 0
	i = m.G0
	c = i + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	aK = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8704
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	X = i + -56
	m.StepsLeft = d - 1
	t = Fn6851(m, l0, 25380952, 8637760, X)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + -36
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aL
	if t == s {
		F = s
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if aM&15 == 0 {
		goto o
	}
	E = t
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b+W)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(ac) | -489626271744
	m.StepsLeft = d - 1
	Fn1206(m, E, 0, i+-56)
	a = m.M
	d = m.StepsLeft
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(ac)+4)))
	*(*int64)(unsafe.Add(a, uint32(E+24))) = bb | -541165879296
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	F = a2
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	m.G0 = c - -64
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	j = F
	goto a
l:
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 32
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	az = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	R = b + 16
	m.StepsLeft = d - 1
	n = Fn6851(m, l0, 25358672, 8637760, R)
	a = m.M
	d = m.StepsLeft
	if n != 0 {
		goto q
	}
r:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	j = n
	goto a
n:
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 28
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ao = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	L = b + 16
	m.StepsLeft = d - 1
	k = Fn6851(m, l0, 25394840, 8637760, L)
	a = m.M
	d = m.StepsLeft
	if k != 0 {
		goto s
	}
t:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	j = k
	goto a
k:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	am = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	m.StepsLeft = d - 1
	x = Fn6851(m, l0, 25358648, 8637760, b+16)
	a = m.M
	d = m.StepsLeft
	if x == K {
		j = u
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x+16))) = base.I64_extend_i32_u(base.B2i32(base.I32_wrap_i64(g) != 0)) | -515396075520
	j = x
	goto a
j:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	al = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	m.StepsLeft = d - 1
	v = Fn6851(m, l0, 25377272, 8637760, b+16)
	a = m.M
	d = m.StepsLeft
	if v == J {
		j = u
		goto a
	}
	if uint64(g) < 18446743528248705024 {
		goto u
	}
	h = base.F64_convert_i32_s(base.I32_wrap_i64(g))
v:
	ae = base.I64_reinterpret_f64(h)
	af = ae & 9223372036854775807
	ag = 9218868437227405312
	w = 0
	if base.B2i32(ae == int64(-9223372036854775807-1))|base.B2i32(af == ag)|base.B2i32(uint64(ag) < uint64(af))|base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == w)|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == w)|base.F64_ne(h, base.F64_trunc(h))) == w {
		goto w
	}
	if base.F64_ne(h, h) != 0 {
		goto x
	}
	ai = h
y:
	ah = base.I64_reinterpret_f64(ai)
z:
	*(*int64)(unsafe.Add(a, uint32(v+16))) = ah
	j = v
	goto a
h:
	I = u
	goto i
u:
	h = base.F64_reinterpret_i64(g)
	goto v
w:
	ah = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(h)) | -541165879296
	goto z
x:
	ai = math.Float64frombits(uint64(0x7ff8000000000000))
	goto y
s:
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9 | -485331304448
	q = 0
	G = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(k+16))) = G
	if uint64(G) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(G)&-1048576)))
	if e == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if N != k {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(q) < uint32(l) {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+196))
	P = aq + l
	if uint32(P) < uint32(q) {
		goto d
	}
	y = 1
	z = P
B:
	if uint32(q) < uint32(l) {
		goto C
	}
	A = l
D:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = A
	if uint32(y) < uint32(z) {
		goto E
	}
	Q = y
F:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = Q - A
G:
	goto t
H:
	m.StepsLeft = d - 1
	Fn6691(m, 8579281)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto G
d:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if ar != 1 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if as != 0 {
		goto b
	}
	if N != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = k
	au = *(*int32)(unsafe.Add(a, uint32(e)+172))
	av = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(au) < uint32(av) {
		goto b
	}
	m.StepsLeft = d - 1
	Fn3388(m, e, 21)
	a = m.M
	d = m.StepsLeft
	goto b
A:
	O = 1
	if uint32(O) < uint32(l) {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+196))
	y = O
	z = ap + l
	goto B
C:
	A = q
	goto D
E:
	Q = z
	goto F
I:
	m.StepsLeft = d - 1
	at = Fn1126(m, e+160, e+188)
	a = m.M
	d = m.StepsLeft
	if at == 0 {
		goto H
	}
	goto J
q:
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba | -493921239040
	r = 0
	H = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(n+16))) = H
	if uint64(H) < 18446743571198377984 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(H)&-1048576)))
	if f == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if S != n {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(r) < uint32(o) {
		goto K
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+196))
	U = aB + o
	if uint32(U) < uint32(r) {
		goto e
	}
	B = 1
	C = U
L:
	if uint32(r) < uint32(o) {
		goto M
	}
	D = o
N:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = D
	if uint32(B) < uint32(C) {
		goto O
	}
	V = B
P:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = V - D
Q:
	goto r
R:
	m.StepsLeft = d - 1
	Fn6691(m, 8579281)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto Q
e:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if aC != 1 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if aD != 0 {
		goto c
	}
	if S != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = n
	aF = *(*int32)(unsafe.Add(a, uint32(f)+172))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(aF) < uint32(aG) {
		goto c
	}
	m.StepsLeft = d - 1
	Fn3388(m, f, 21)
	a = m.M
	d = m.StepsLeft
	goto c
K:
	T = 1
	if uint32(T) < uint32(o) {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+196))
	B = T
	C = aA + o
	goto L
M:
	D = r
	goto N
O:
	V = C
	goto P
S:
	m.StepsLeft = d - 1
	aE = Fn1126(m, f+160, f+188)
	a = m.M
	d = m.StepsLeft
	if aE == 0 {
		goto R
	}
	goto T
g:
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	F = 0
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Y
	p = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = p
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 48
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+1004))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aR
	Z = 0
	m.StepsLeft = d - 1
	aS = Fn5896(m, l0, i+-28, i+-48, 1, Z)
	a = m.M
	d = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	if aS == Z {
		goto U
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i + -24
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ab
	if aa == 0 {
		ad = ab
		goto g
	}
	m.StepsLeft = d - 1
	Fn5903(m, l0, i+-16)
	a = m.M
	d = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	E = a1
	goto p
U:
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = aV
	goto g
}
func Fn6980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aw, b, ax, D, ay, E, az, F, G, aA, H, aB, h, aC, i int32
	var aD, I, J, K, aE, aF, aG, aH, j, k, L, l, aI, aJ, aK, aL int32
	var N, aM, aN, O, P, aO, aP, Q, R, S, T, n, U, aQ, aR, o int32
	var aS, d, p, q, aT, V, W, aU, X, r, s, Y, f, Z, t, u int32
	var aa, ab, v, ac, ad, w, ae, aV, aW, af, ag, ah, ai, aj, x, y int32
	var z, ak, A, al, aX, aY, am, an, ao, ap, aZ, B, a0, aq, ar, C int32
	var a1, a2, a3, a4, as, e, a5 int32
	var a6, a7, a8, at, au, av int64
	g = 0
	aw = m.G0
	b = aw - 48
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	D = ax + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	E = base.B2i32(uint32(ay) <= uint32(D))
	if E == g {
		goto k
	}
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if F != 0 {
		goto m
	}
n:
	h = 1
f:
	if E == 0 {
		goto o
	}
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1304)))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+1304)) = uint8(I)
	m.StepsLeft = c - 1
	Fn11038(m, l0, 135, 0, I)
	a = m.M
	c = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(J < 2)|base.B2i32(J == 3) == 0 {
		goto q
	}
r:
	*(*uint8)(unsafe.Add(a, uint32(i)+1304)) = uint8(aD)
	e = g
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = a5 - 1
	m.G0 = b + 48
	m.StepsLeft = c
	return e
g:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(K+52))))
	if a6<<32 == -523986010112 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	m.StepsLeft = c - 1
	Fn6981(m, b+28, b+40, b+16)
	a = m.M
	c = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aE != 0 {
		goto s
	}
t:
	m.StepsLeft = c - 1
	aH = Fn6971(m, l2, b+28, b+44)
	a = m.M
	c = m.StepsLeft
	if aH == 0 {
		goto u
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j+48)))
	L = *(*int32)(unsafe.Add(a, uint32(k)+160))
	if L != 0 {
		goto v
	}
	l = j
w:
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(l+60))))
	if a7<<32 != -523986010112 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l+48)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if aJ&254 == 6 {
		goto b
	}
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(j+60))))
	if a8<<32 != -523986010112 {
		goto h
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aK&254 != 4 {
		goto h
	}
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aL)
	e = 1
	goto a
k:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(az) < uint32(b) {
		goto g
	}
	goto l
m:
	G = 2
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	H = *(*int32)(unsafe.Add(a, uint32(aA)+568))
	if H == 0 {
		h = G
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(F)+296))
	if aB != H {
		h = G
		goto f
	}
	goto n
o:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+92+h<<2)))
	if uint32(aC) < uint32(b) {
		goto g
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto r
b:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(as)
	e = as
	goto a
s:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 2 <= uint32(aG) {
		goto b
	}
	goto t
u:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	e = g
	goto a
v:
	l = L
	goto w
h:
	N = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if aM&N != 0 {
		goto x
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	P = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(aP+48)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	S = *(*int32)(unsafe.Add(a, uint32(Q)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 16
	if S != 0 {
		goto y
	}
z:
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ar)
	C = ar
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	e = C
	goto a
x:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aN)
	e = N
	goto a
y:
	if R != 0 {
		goto A
	}
	T = 4
B:
	n = T
	U = S
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(aR+48)))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if aS == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(o)+64))
	p = *(*int32)(unsafe.Add(a, uint32(b+12)))
	at = *(*int64)(unsafe.Add(a, uint32(p+16)))
	q = base.I32_wrap_i64(at)
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	V = 192
	if aT&V == V {
		goto D
	}
	W = 20
E:
	aU = *(*int32)(unsafe.Add(a, uint32(q+W)))
	X = 5
	r = *(*int32)(unsafe.Add(a, uint32(p+32)))
	s = *(*int32)(unsafe.Add(a, uint32(p+40)))
	Y = (base.I32_rotl((base.I32_rotl(aU, X)^r)*-1640531527, X) ^ s&255) * -480352335
	if uint32(Y) <= 1 {
		goto F
	}
	f = Y & -2
G:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+56)))
	t = int32(uint32(f) >> (uint(Z) % 32))
	u = *(*int32)(unsafe.Add(a, uint32(d+t<<2)))
	if u == 0 {
		goto c
	}
	aa = 32 - Z
	ab = int32(1) << (uint(aa) % 32)
	if at&-4294967296 != -532575944704 {
		goto H
	}
	v = 0
I:
	if u&-2 != f {
		goto d
	}
	if d != 0 {
		goto J
	}
	ac = 0
K:
	ad = d + ac<<2 + t<<3
	w = *(*int32)(unsafe.Add(a, uint32(ad)))
	au = *(*int64)(unsafe.Add(a, uint32(w+16)))
	if au&-4294967296 != -532575944704 {
		goto L
	}
	ae = 0
M:
	if ae != v {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w+32)))
	if aV != r {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(w+40))))
	if aW == s&255 {
		ao = u
		ap = ad
		goto j
	}
d:
	af = -1
	ag = int32(int64(af<<(uint(aa)%32)) ^ int64(af))
	ah = ag & (t + 1)
	ai = *(*int32)(unsafe.Add(a, uint32(d+ah<<2)))
	if ai == 0 {
		goto c
	}
	aj = 2
	x = aj
	y = ah
	z = ai
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if z&-2 != f {
		goto e
	}
	ak = d + ab<<(uint(aj)%32) + y<<3
	A = *(*int32)(unsafe.Add(a, uint32(ak)))
	av = *(*int64)(unsafe.Add(a, uint32(A+16)))
	if av&-4294967296 != -532575944704 {
		goto O
	}
	al = 0
P:
	if al != v {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A+32)))
	if aX != r {
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(A+40))))
	if aY == s&255 {
		ao = z
		ap = ak
		goto j
	}
e:
	am = (y + x) & ag
	an = *(*int32)(unsafe.Add(a, uint32(d+am<<2)))
	if an != 0 {
		x = x + 1
		y = am
		z = an
		goto N
	}
c:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8603598
	base.Wasm_trap_unreachable()
	for {
	}
A:
	T = R
	goto B
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ
	m.StepsLeft = c - 1
	B = Fn6980(m, l0, b+24, l2, l3)
	a = m.M
	c = m.StepsLeft
	if B == 0 {
		C = B
		goto i
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if a0 == 0 {
		C = B
		goto i
	}
	aq = U - 1
	if aq != 0 {
		n = n + 12
		U = aq
		goto C
	}
	goto z
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	goto Q
D:
	W = 28
	goto E
F:
	f = -2
	goto G
H:
	v = q
	goto I
j:
	if 1 < uint32(ao) {
		goto R
	}
	goto c
J:
	ac = ab
	goto K
L:
	ae = base.I32_wrap_i64(au)
	goto M
O:
	al = base.I32_wrap_i64(av)
	goto P
}
func Fn6987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a0, e, W, a1, X, a2, B, Y, h, j, a3, Z, aa, a4, ab, ac int32
	var a5, ad, ae, f, C, q, a6, a7, k, af, ag, ah, n, D, ai, aj int32
	var ak, al, am, an, a8, E, ao, a9, ba, r, bb, ap, bc, aq, bd, be int32
	var bf, F, bg, g, ar, bh, as, G, at, bi, au, H, av, s, o, l int32
	var I, aw, ax, J, ay, K, bj, bk, bl, bm, t, az, aA, bn, bo, aB int32
	var aC, bp, aD, aE, bq, u, d, br, aF, bs, bt, bu, bv, bw, bx, c int32
	var v, by, L, bz, bA, aG, i, bB, w, bC, x, N, aH, aI, aJ, aK int32
	var bD, p, bE, bF, bG, aL, bH, bI, bJ, bK, O, aM, P, bL, bM, bN int32
	var Q, bO, bP, y, bQ, bR, aN, bS, z, bT, bU, bV, aO, aP, aQ, aR int32
	var aS, aT, aU, bW, aV, R, bX, S, aW, T, bY, bZ, b0, U, b1, b2 int32
	var A, b3, b4, aX, b5, V, aY int32
	var aZ int64
	_, _, _, _, _ = a9, ba, bd, be, bf
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = a0 - 16
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if aZ == 1 {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aw = 3
	ax = 16
	J = l2<<(uint(aw)%32) + ax
	ay = l3 << (uint(aw) % 32)
	K = ay + ax
	bj = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if bj == 0 {
		goto s
	}
	if e&1048575 != 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	bm = Fn3412(m, I+996, e, K, 1)
	a = m.M
	b = m.StepsLeft
	d = bm
a:
	if d == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aZ & 4294967295
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 16
	br = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aF = *(*int32)(unsafe.Add(a, uint32(br)+776))
	if aF == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aF)+496))
	if bs == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+6)))
	if bw&2 == 0 {
		goto b
	}
	bx = m.G0
	c = bx - 32
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(v)+34)))
	if by != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8616064
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = -1048576
	a2 = *(*int32)(unsafe.Add(a, uint32(a1&X)+32))
	B = *(*int32)(unsafe.Add(a, uint32(l0&X)))
	Y = l3 << 3
	h = Y + 16
	if base.B2i32(B == 0)|base.B2i32(1024 < uint32(h)) != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = Z + h
	if uint32(a3) < uint32(aa) {
		goto x
	}
	ad = Z
	ae = aa
y:
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	o = ad
z:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(o))) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o + 16
	m.StepsLeft = b
	return 1
A:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
e:
	f = a2 + 996
	C = 0
	q = base.B2i32(B != C)
	if 1044481 <= uint32(h) {
		goto B
	}
	if uint32(h) <= 4080 {
		goto C
	}
	k = (Y + 4111) & 2093056
	af = 28 - base.I32_clz(k-1)
	m.StepsLeft = b - 1
	ag = Fn3409(m, f, k, af, 16, q)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto D
	}
	n = ag
E:
	D = n & -1048576
	ai = int32(uint32(n)>>15) & 28
	aj = D | ai
	ak = 1
	al = 12
	am = int32(uint32(n) >> (uint(al) % 32))
	an = ak << (uint(am) % 32)
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)+52))
	*(*int32)(unsafe.Add(a, uint32(aj)+52)) = int32(int64(an) | int64(a8))
	E = am&255 + int32(uint32(k)>>(uint(al)%32)) - ak
	ao = int32(uint32(E) >> 5)
	if uint32(E) < 256 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn10874(m, ao, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	a4 = Fn3680(m, j)
	a = m.M
	b = m.StepsLeft
	if a4 != 99 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = ab + h
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(a5) < uint32(ac) {
		goto e
	}
	ad = ab
	ae = ac
	goto y
f:
	if s == 0 {
		goto A
	}
	o = s
	goto z
B:
	m.StepsLeft = b - 1
	a6 = Fn3407(m, f, h, q, 0)
	a = m.M
	b = m.StepsLeft
	s = a6
	goto f
C:
	m.StepsLeft = b - 1
	a7 = Fn3408(m, f, h, q, 0)
	a = m.M
	b = m.StepsLeft
	s = a7
	goto f
j:
	s = av
	goto f
D:
	m.StepsLeft = b - 1
	ah = Fn3410(m, f, k, af, q)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		av = C
		goto j
	}
	n = ah
	goto E
g:
	av = n
	goto j
F:
	a9 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(D+ao<<2)+84)), base.Ui32(int32(1)<<(uint(E)%32))))
	if B != C {
		goto G
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bd = 48
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)+48))))
	bf = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aq)+48)), base.Ui32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(F)+136))
	if bg != 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+60))
	as = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if as == -1 {
		goto H
	}
	G = as
I:
	if uint32(G) <= uint32(ar) {
		goto J
	}
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+72))))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+84))
	au = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if au == -1 {
		goto K
	}
	H = au
L:
	if uint32(at) < uint32(H) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3485(m, F, g, 29, at, H)
	a = m.M
	b = m.StepsLeft
h:
	goto g
G:
	ba = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(D+ai)+116)), base.Ui32(an)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86])))
	ap = bb + k
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86]))) = ap
	bc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87])))
	if uint32(ap) <= uint32(bc<<3) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3683(m, r+4992)
	a = m.M
	b = m.StepsLeft
	goto g
H:
	G = bh
	goto I
J:
	m.StepsLeft = b - 1
	Fn3485(m, F, g, 5, ar, G)
	a = m.M
	b = m.StepsLeft
	goto g
K:
	H = bi
	goto L
s:
	m.StepsLeft = b - 1
	bk = Fn3412(m, I+996, e, K, 0)
	a = m.M
	b = m.StepsLeft
	d = bk
	goto a
M:
	if uint32(K) < uint32(J) {
		goto N
	}
	t = (ay + 23) & -8
	if 1024 < uint32(t) {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = az + t
	bn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(bn) < uint32(aA) {
		goto O
	}
	aD = az
	aE = aA
P:
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	u = aD
Q:
	if u == 0 {
		goto R
	}
	if J != 0 {
		goto S
	}
T:
	d = u
	goto a
t:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e&-1048576)+8)))
	if bl != 2 {
		goto M
	}
	goto u
N:
	d = e
	goto a
i:
	m.StepsLeft = b - 1
	bq = Fn3406(m, I+996, t, 1)
	a = m.M
	b = m.StepsLeft
	u = bq
	goto Q
O:
	m.StepsLeft = b - 1
	bo = Fn3680(m, l)
	a = m.M
	b = m.StepsLeft
	if bo != 99 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	aC = aB + t
	bp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(bp) < uint32(aC) {
		goto i
	}
	aD = aB
	aE = aC
	goto P
R:
	d = 0
	goto a
S:
	base.MemoryCopy(m, u, e, J)
	goto T
v:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 1
U:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8621410
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8621602
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8621558
	base.Wasm_trap_unreachable()
	for {
	}
w:
	L = *(*int32)(unsafe.Add(a, uint32(v)+36))
	if L == 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bz)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	bA = *(*int32)(unsafe.Add(a, uint32(v)+120))
	if bA != 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(L-4)))
	if base.B2i32(12 < uint32(aG))|base.B2i32(3 <= uint32((aG-2)&255)) != 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bB&15 == 1 {
		goto X
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bE == 0 {
		goto l
	}
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bF)
l:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aL = bG & 15
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aL
	switch aL - 3 {
	case 0, 5:
		goto Y
	default:
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
Y:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bJ != 0 {
		goto V
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aM = O & 3
	if 2 <= uint32(aM) {
		goto Z
	}
	Q = O & -4
	bO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	if bO&1 != 0 {
		goto aa
	}
	y = Q
ab:
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if bQ&1 != 0 {
		goto ac
	}
	aN = y
ad:
	bS = *(*int32)(unsafe.Add(a, uint32(aN+32)))
	z = bS
m:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bT == 7 {
		goto ae
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aQ&3 != 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+28))
	if aR == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(aS) < uint32(aU) {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if uint32(aU+bW) < uint32(aS) {
		goto c
	}
	R = 0
n:
	if R == 0 {
		goto af
	}
ag:
	m.G0 = c + 32
	goto b
X:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 7 < uint32(w) {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	x = bC - i
	if int32(1)<<(uint(w)%32)&147 != 0 {
		goto p
	}
	if w == 2 {
		goto ah
	}
	if w != 6 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(i-4)))
	switch N - 7 {
	case 0, 3, 4:
		goto ai
	default:
	case 2:
		goto p
	}
	aH = x - 12
	if uint32(N) < 13 {
		p = aH
		goto d
	}
	aI = -1
	aJ = N << 5
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[88]))))
	bD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[89])))
	p = aH - (base.I32_popcnt(int32(int64(aI<<(uint(aK<<1)%32))^int64(aI))&bD&357913941)+aK)<<2
d:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = base.I64_extend_i32_u(p) | 4294967296
	goto l
ah:
	p = x - 12
	goto d
o:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8600828
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	p = x - 16
	goto d
p:
	p = x - 16
	goto d
aj:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if aM == 3 {
		goto aj
	}
	P = O & -4
	bL = 0
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if bM&1 == bL {
		z = P
		goto m
	}
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	z = bN & -8
	goto m
aa:
	bP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	y = bP & -8
	goto ab
ac:
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	aN = bR & -8
	goto ad
ak:
	aV = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	R = base.B2i32(aV == 0) | base.B2i32(aO != aV)
	goto n
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+120))
	aO = *(*int32)(unsafe.Add(a, uint32(bV)+24))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aP&3 == 0 {
		goto ak
	}
	R = 1
	goto n
c:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8480891, 0)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aW = S & 3
	if 2 <= uint32(aW) {
		goto al
	}
	U = S & -4
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	if b1&1 != 0 {
		goto am
	}
	A = U
an:
	b3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if b3&1 != 0 {
		goto ao
	}
	aX = A
ap:
	b5 = *(*int32)(unsafe.Add(a, uint32(aX+32)))
	V = b5
q:
	aY = 1
	m.StepsLeft = b - 1
	Fn4916(m, l1, V, aY, aY)
	a = m.M
	b = m.StepsLeft
	goto ag
al:
	if aW == 3 {
		goto U
	}
	T = S & -4
	bY = 0
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	if bZ&1 == bY {
		V = T
		goto q
	}
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	V = b0 & -8
	goto q
am:
	b2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	A = b2 & -8
	goto an
ao:
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	aX = b4 & -8
	goto ap
}
func Fn7031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, aG, b, aH, G, aI, H, aJ, I, J, aK, K, aL, i, aM, j int32
	var aN, L, N, aO, aP, O, aQ, aR, aS, f, k, l, aT, P, n, aU int32
	var aV, aW, e, Q, aX, aY, aZ, R, a0, a1, a2, a3, S, T, U, V int32
	var o, a4, a5, W, X, Y, Z, aa, p, ab, a6, a7, q, a8, g, r int32
	var s, a9, ac, ad, ba, ae, t, u, af, h, ag, v, w, ah, ai, x int32
	var aj, ak, y, al, bb, bc, am, an, ao, ap, aq, z, A, B, ar, C int32
	var as, bd, be, at, au, av, aw, ax, D, bf, ay, E, bg, bh, az, aA int32
	var aB, bi, bj, d, bk int32
	var aC, bl, bm, aD, aE, aF int64
	F = 0
	aG = m.G0
	b = aG - 48
	m.G0 = b
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	G = aH + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	H = base.B2i32(uint32(aI) <= uint32(G))
	if H == F {
		goto j
	}
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if I != 0 {
		goto l
	}
m:
	i = 1
f:
	if H == 0 {
		goto n
	}
o:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1304)))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+1304)) = uint8(L)
	m.StepsLeft = c - 1
	Fn11038(m, l0, 135, 0, L)
	a = m.M
	c = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(N < 2)|base.B2i32(N == 3) == 0 {
		goto p
	}
q:
	*(*uint8)(unsafe.Add(a, uint32(j)+1304)) = uint8(aN)
	d = F
a:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bk - 1
	m.G0 = b + 48
	m.StepsLeft = c
	return d
g:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO
	m.StepsLeft = c - 1
	Fn6981(m, b+24, b+40, b+12)
	a = m.M
	c = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aP != 0 {
		goto r
	}
s:
	m.StepsLeft = c - 1
	aS = Fn6971(m, l2, b+24, b+44)
	a = m.M
	c = m.StepsLeft
	if aS == 0 {
		goto h
	}
	f = 1
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int64)(unsafe.Add(a, uint32(k+48)))
	if aC&-4294967296 == -523986010112 {
		d = f
		goto a
	}
	l = base.I32_wrap_i64(aC)
	bl = int64(*(*uint32)(unsafe.Add(a, uint32(k+60))))
	if bl<<32 == -523986010112 {
		goto t
	}
u:
	P = *(*int32)(unsafe.Add(a, uint32(l)+160))
	if P != 0 {
		goto v
	}
	n = k
w:
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(n+60))))
	if bm<<32 != -523986010112 {
		d = f
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n+48)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if aV&254 == 6 {
		d = f
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if aW&1 != 0 {
		goto x
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	V = 12
	o = l0 + V
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(a5+48)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(W)+44))
	Z = b + V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	if Y != 0 {
		goto y
	}
	az = Z
	aA = f
	aB = o
z:
	*(*int32)(unsafe.Add(a, uint32(aB))) = az
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	d = aA
	goto a
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(aJ) < uint32(b) {
		goto g
	}
	goto k
l:
	J = 2
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	K = *(*int32)(unsafe.Add(a, uint32(aK)+568))
	if K == 0 {
		i = J
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(I)+296))
	if aL != K {
		i = J
		goto f
	}
	goto m
n:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+92+i<<2)))
	if uint32(aM) < uint32(b) {
		goto g
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto q
r:
	O = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(O) < uint32(aR) {
		d = O
		goto a
	}
	goto s
h:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	d = 0
	goto a
t:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aT == 4 {
		d = f
		goto a
	}
	goto u
v:
	n = P
	goto w
x:
	e = *(*int32)(unsafe.Add(a, uint32(b+36)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Q == aX {
		goto A
	}
	R = Q
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+44)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0+R<<2))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a3 + S
	T = S
C:
	if T == 0 {
		goto h
	}
	d = f
	goto a
A:
	m.StepsLeft = c - 1
	aY = Fn1587(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if aY != 0 {
		aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
		R = aZ
		goto B
	}
	T = 0
	goto C
y:
	if X != 0 {
		goto D
	}
	aa = 4
E:
	p = aa
	ab = Y
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(a7+48)))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if a8 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(q)+64))
	r = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aD = *(*int64)(unsafe.Add(a, uint32(r+16)))
	s = base.I32_wrap_i64(aD)
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	ac = 192
	if a9&ac == ac {
		goto G
	}
	ad = 20
H:
	ba = *(*int32)(unsafe.Add(a, uint32(s+ad)))
	ae = 5
	t = *(*int32)(unsafe.Add(a, uint32(r+32)))
	u = *(*int32)(unsafe.Add(a, uint32(r+40)))
	af = (base.I32_rotl((base.I32_rotl(ba, ae)^t)*-1640531527, ae) ^ u&255) * -480352335
	if uint32(af) <= 1 {
		goto I
	}
	h = af & -2
J:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q)+56)))
	v = int32(uint32(h) >> (uint(ag) % 32))
	w = *(*int32)(unsafe.Add(a, uint32(g+v<<2)))
	if w == 0 {
		goto b
	}
	ah = 32 - ag
	ai = int32(1) << (uint(ah) % 32)
	if aD&-4294967296 != -532575944704 {
		goto K
	}
	x = 0
L:
	if w&-2 != h {
		goto c
	}
	if g != 0 {
		goto M
	}
	aj = 0
N:
	ak = g + aj<<2 + v<<3
	y = *(*int32)(unsafe.Add(a, uint32(ak)))
	aE = *(*int64)(unsafe.Add(a, uint32(y+16)))
	if aE&-4294967296 != -532575944704 {
		goto O
	}
	al = 0
P:
	if al != x {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y+32)))
	if bb != t {
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(y+40))))
	if bc == u&255 {
		av = w
		aw = ak
		goto i
	}
c:
	am = -1
	an = int32(int64(am<<(uint(ah)%32)) ^ int64(am))
	ao = an & (v + 1)
	ap = *(*int32)(unsafe.Add(a, uint32(g+ao<<2)))
	if ap == 0 {
		goto b
	}
	aq = 2
	z = aq
	A = ao
	B = ap
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B&-2 != h {
		goto d
	}
	ar = g + ai<<(uint(aq)%32) + A<<3
	C = *(*int32)(unsafe.Add(a, uint32(ar)))
	aF = *(*int64)(unsafe.Add(a, uint32(C+16)))
	if aF&-4294967296 != -532575944704 {
		goto R
	}
	as = 0
S:
	if as != x {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C+32)))
	if bd != t {
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(C+40))))
	if be == u&255 {
		av = B
		aw = ar
		goto i
	}
d:
	at = (A + z) & an
	au = *(*int32)(unsafe.Add(a, uint32(g+at<<2)))
	if au != 0 {
		z = z + 1
		A = at
		B = au
		goto Q
	}
b:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8603598
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aa = X
	goto E
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	az = bg
	aA = E
	aB = bh
	goto z
T:
	E = 1
	goto e
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	D = 0
	if ax == D {
		E = D
		goto e
	}
	m.StepsLeft = c - 1
	bf = Fn7031(m, l0, b+8, l2, l3)
	a = m.M
	c = m.StepsLeft
	if bf == 0 {
		E = D
		goto e
	}
	ay = ab - 1
	if ay != 0 {
		p = p + 12
		ab = ay
		goto F
	}
	goto T
V:
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	goto U
G:
	ad = 28
	goto H
I:
	h = -2
	goto J
K:
	x = s
	goto L
i:
	if 1 < uint32(av) {
		goto V
	}
	goto b
M:
	aj = ai
	goto N
O:
	al = base.I32_wrap_i64(aE)
	goto P
R:
	as = base.I32_wrap_i64(aF)
	goto S
}
func Fn7158(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, c, i, h, k, d, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, Y, Z, o, p, q, l, aD, B, aa, aE, aF, aG int32
	var e, r, ab, aH, aI, aJ, ac, aK, aL, aM, ad, aN, s, C, ae, aO int32
	var D, aP, E, j, aQ, f, af, t, aR, ag, aS, aT, aU, aV, aW, aX int32
	var ah, ai, aY, aZ, u, aj, a0, a1, a2, ak, a3, v, al, a4, g, am int32
	var w, a5, an, a6, a7, a8, a9, ba, bb, ao, ap, bc, bd, x, aq, be int32
	var bf, bg, ar, bh, y, as, at, au, bi, bj, bk, av, aw, F, bl, n int32
	var bm, z, bn, ax, bo, A, bp int32
	var ay, bq, G, az, aA, H, br, I, aB int64
	aC = m.G0
	c = aC - 32
	m.G0 = c
	i = 8400648
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if k == d {
		e = i
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	K = d + 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	L = J & 255
	if 0 <= J {
		goto j
	}
	if k == K {
		e = i
		goto a
	}
	N = L & 127
	O = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	P = d + 2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	Q = O & 255
	if 0 <= O {
		goto k
	}
	if k == P {
		e = i
		goto a
	}
	R = Q<<7&16256 | N
	S = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	T = d + 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = T
	U = S & 255
	if 0 <= S {
		goto l
	}
	if k == T {
		e = i
		goto a
	}
	V = U<<14&2080768 | R
	W = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	X = d + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	Y = W & 255
	if 0 <= W {
		goto m
	}
	if k == X {
		e = i
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d + 5
	if 15 < uint32(Z) {
		e = i
		goto a
	}
	l = Y<<21&266338304 | Z<<28 | V
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if uint32(aa) <= uint32(l) {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+l<<2)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+15)))
	if aG == 3 {
		s = l
		C = aa
		ae = B
		goto p
	}
	e = 8507291
a:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if ab != 0 {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	ac = aH + aI - aJ
r:
	m.StepsLeft = b - 1
	aK = Fn7050(m, r, ac, e)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		n = 0
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	s = aL
	C = aN
	ae = ad
p:
	if uint32(C) <= uint32(s) {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	D = *(*int32)(unsafe.Add(a, uint32(aO+s<<2)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(D)+15)))
	if aP != 3 {
		goto t
	}
	ay = 254
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 510
	E = 0
	j = c + 24
	aQ = m.G0
	f = aQ - 32
	m.G0 = f
	af = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if af != 0 {
		goto u
	}
h:
	al = 0
	m.StepsLeft = b - 1
	Fn10874(m, al, al)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ax = 0
	bo = m.G0
	A = bo - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(A))) = ax
	m.StepsLeft = b - 1
	bp = Fn10873(m, 8584077, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = bp
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619459
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bm = m.G0
	z = bm - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(z))) = s
	m.StepsLeft = b - 1
	bn = Fn10873(m, 8584077, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = bn
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return n
c:
	l = int32(int64(p<<(uint(o)%32)) | int64(q))
	goto n
j:
	o = 0
	p = L
	q = 0
	goto c
k:
	o = 7
	p = Q
	q = N
	goto c
l:
	o = 14
	p = U
	q = R
	goto c
m:
	o = 21
	p = Y
	q = V
	goto c
o:
	e = 8517077
	goto a
q:
	ac = ab
	goto r
w:
	if v == 0 {
		n = E
		goto b
	}
	aA = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 510
	if uint32(int32(uint32(base.I32_wrap_i64(aA))>>1)&255-119) < 2 {
		goto x
	}
	H = aA
y:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	a4 = m.G0
	g = a4 - 32
	m.G0 = g
	am = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if am != 0 {
		goto z
	}
i:
	as = 0
	m.StepsLeft = b - 1
	Fn10874(m, as, as)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = f + 32
	goto w
e:
	G = *(*int64)(unsafe.Add(a, uint32(j)))
	if G&510 == 256 {
		v = 1
		goto d
	}
	az = *(*int64)(unsafe.Add(a, uint32(c+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aj == 0 {
		goto A
	}
	ak = aj
B:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(f))) = az
	m.StepsLeft = b - 1
	a3 = Fn7388(m, u, aZ, ak, f+8, f)
	a = m.M
	b = m.StepsLeft
	v = a3
	goto d
u:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	ag = aR + af<<4
	aS = *(*int32)(unsafe.Add(a, uint32(ag-8)))
	if t == aS {
		goto C
	}
	if t == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = *(*int64)(unsafe.Add(a, uint32(aX+t<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bq
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ah == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah - 1
	goto e
D:
	if t != 0 {
		goto E
	}
	ai = 8485692
F:
	m.StepsLeft = b - 1
	aY = Fn7124(m, l0, ai)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto e
	}
	v = 0
	goto d
C:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ag-4))))
	if aT != 1 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 256
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aV+1) <= uint32(aU) {
		goto e
	}
	m.StepsLeft = b - 1
	aW = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		goto e
	}
	v = 0
	goto d
E:
	ai = 8484990
	goto F
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	ak = a0 + a1 - a2
	goto B
x:
	H = 254
	goto y
G:
	if y == 0 {
		n = E
		goto b
	}
	at = l0 + 16
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if au == bi {
		goto H
	}
	av = au
I:
	aw = 1
	F = av + aw
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	if F == 0 {
		goto v
	}
	bl = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(bl+F<<3-8))) = base.I64_extend_i32_u(D)<<9 | 200
	n = aw
	goto b
f:
	m.G0 = g + 32
	goto G
g:
	I = *(*int64)(unsafe.Add(a, uint32(j)))
	if I&510 == 256 {
		y = 1
		goto f
	}
	aB = *(*int64)(unsafe.Add(a, uint32(c)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aq == 0 {
		goto J
	}
	ar = aq
K:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(g))) = aB
	m.StepsLeft = b - 1
	bh = Fn7388(m, x, bd, ar, g+8, g)
	a = m.M
	b = m.StepsLeft
	y = bh
	goto f
z:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	an = a5 + am<<4
	a6 = *(*int32)(unsafe.Add(a, uint32(an-8)))
	if w == a6 {
		goto L
	}
	if w == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	br = *(*int64)(unsafe.Add(a, uint32(bb+w<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(j))) = br
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ao == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ao - 1
	goto g
M:
	if w != 0 {
		goto N
	}
	ap = 8485692
O:
	m.StepsLeft = b - 1
	bc = Fn7124(m, l0, ap)
	a = m.M
	b = m.StepsLeft
	if bc != 0 {
		goto g
	}
	y = 0
	goto f
L:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(an-4))))
	if a7 != 1 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 256
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(a9+1) <= uint32(a8) {
		goto g
	}
	m.StepsLeft = b - 1
	ba = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		goto g
	}
	y = 0
	goto f
N:
	ap = 8484990
	goto O
J:
	be = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	ar = be + bf - bg
	goto K
H:
	m.StepsLeft = b - 1
	bj = Fn11044(m, at, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bj == 0 {
		n = E
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	av = bk
	goto I
}
func Fn7228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, aR, b, Q, aS, R, r, aT, f, x, S, T, aU, d, U, j int32
	var k, V, W, X, aV, aW, Y, y, aX, aY, aZ, Z, aa, ab, ac, a0 int32
	var ad, a1, a2, a3, u, a4, a5, a6, ae, af, z, ag, ah, a7, ai, o int32
	var A, aj, ak, al, am, B, an, v, a8, ao, ap, a9, g, ba, bb, bc int32
	var bd, aq, be, ar, bf, as, at, C, bg, h, bh, bi, D, bj, bk, bl int32
	var au, av, bm, E, bn, bo, bp, aw, w, bq, ax, F, ay, G, az, H int32
	var aA, br, aB, aC, aD, aE, e, bs, l, bt, bu, bv, bw, bx, by, bz int32
	var aF, bA, bB, bC, bD, bE, I, bF, bG, J, K, aG, bH, bI, p, bJ int32
	var aH, bK, bL, aI, aJ, aK, bM, bN, L, aL, bO, i, bP, aM, aN, s int32
	var bQ, N, n, O, bR, bS, aO, aP, bT, bU, bV, bW, bX, bY, P int32
	var q, bZ, b0, b1, b2, b3, b4, aQ int64
	_, _, _, _, _, _ = ba, bb, bc, bq, bA, bF
	t = 0
	aR = m.G0
	b = aR - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	Q = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	aS = 25520344
	R = 16
	r = b + R
	aT = m.G0
	f = aT - R
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, uint32(r)+12))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if S == Q {
		goto r
	}
	d = S
s:
	switch d {
	case 0, 9, 10, 11:
		goto t
	case 1:
		goto u
	case 2, 3, 4:
		j = 0
		k = d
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
		U = d
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ag = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	if z != 0 {
		goto A
	}
	aI = ah
	aJ = t
	aK = ag
B:
	*(*int32)(unsafe.Add(a, uint32(aK))) = aI
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+796))
	if bN != 0 {
		goto C
	}
g:
	m.G0 = b + 144
	m.StepsLeft = c
	return aJ
a:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[91]))
	if W == V {
		y = V
		goto h
	}
	X = 0
	aV = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if aV == X {
		y = X
		goto h
	}
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if aW&128 != 0 {
		goto D
	}
	Y = 1
E:
	y = Y
h:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = c - 1
	Z = Fn5881(m, l0, aS, aX, aY, j, aZ)
	a = m.M
	c = m.StepsLeft
	aa = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ab
	if Z != 0 {
		goto F
	}
	ae = ab
	af = aa
	z = t
G:
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	m.G0 = f + 16
	goto z
v:
	j = 2
	k = d
	goto a
f:
	j = 16
	k = U
	goto a
r:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if 16 < uint32(T) {
		U = 25
		goto f
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[64]))))
	d = aU
	goto s
y:
	j = 12
	k = d
	goto a
x:
	j = 8
	k = d
	goto a
u:
	j = 7
	k = d
	goto a
w:
	j = 6
	k = d
	goto a
t:
	j = 4
	k = d
	goto a
D:
	Y = 2
	goto E
F:
	ac = 1
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a0 != 0 {
		u = ac
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[91]))
	if ad == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if a1 == 0 {
		goto i
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if a2&16 == 0 {
		u = ac
		goto c
	}
i:
	if x == 0 {
		goto H
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	u = a3 & 1
c:
	m.StepsLeft = c - 1
	a4 = Fn1633(m, l0, (k+y)&255, u, f+12, x)
	a = m.M
	c = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = a6
	af = a5
	z = a4
	goto G
H:
	u = 0
	goto c
A:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	a7 = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(a7)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(ai)
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b4
	m.StepsLeft = c - 1
	Fn7366(m, b+12, l0, r, b+136)
	a = m.M
	c = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == ai {
		p = t
		goto b
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(o)+88))
	A = int32(uint32(base.I32_wrap_i64(aQ))>>1)&255 - 100
	if 16 < uint32(A) {
		goto j
	}
	aj = int32(1) << (uint(A) % 32)
	if aj&94176 != 0 {
		goto k
	}
	ak = 3
	if aj&36864 != 0 {
		B = ak
		goto d
	}
	if A != 0 {
		goto j
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>9)))+15)))
	am = 2
	if uint32(al-am) < uint32(am) {
		goto k
	}
	switch al {
	case 0:
		goto I
	case 1:
		B = ak
		goto d
	default:
	}
j:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if bJ == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aH == 1 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, aH)
	a = m.M
	c = m.StepsLeft
l:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aI = bL
	aJ = p
	aK = bK
	goto B
d:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	v = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+96))
	ao = int32(int64(a8<<(uint(B)%32)) + int64(int32(120)))
	if ao == an {
		goto m
	}
	ap = v & -1048576
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if a9 != 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	ba = 48
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	bc = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g)+48)), base.Ui32(ao)))
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(aq) <= uint32(bd) {
		goto J
	}
m:
	*(*int64)(unsafe.Add(a, uint32(v+16))) = base.I64_extend_i32_u(o)
	be = *(*int32)(unsafe.Add(a, uint32(b)+136))
	p = be
	goto b
k:
	B = 2
	goto d
I:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = *(*int32)(unsafe.Add(a, uint32(ar)+968))
	if bf == 0 {
		goto K
	}
L:
	*(*int64)(unsafe.Add(a, uint32(v+16))) = base.I64_extend_i32_u(o)
	bg = *(*int32)(unsafe.Add(a, uint32(b)+136))
	p = bg
	goto b
M:
	h = ar + 832
	bh = 5
	bi = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(bi+172)))
	bj = *(*int32)(unsafe.Add(a, uint32(D)+112))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+968))
	if bk != 0 {
		goto e
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	au = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+2349)) = uint16(au)
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2348)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(h)+2351)) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(h)+2340)) = base.I64_extend_i32_u(as) | base.I64_extend_i32_u(C)<<32
	if bl == av {
		goto N
	}
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2316)) = uint8(bC)
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if bD != 99 {
		goto e
	}
O:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+3196)), uint32(bh))
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(bE)+68))
	bF = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(I)+1260)), base.Ui32(int32(2))))
	bG = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(I)+1276)), uint32(bG))
	m.StepsLeft = c - 1
	Fn7353(m, I)
	a = m.M
	c = m.StepsLeft
e:
	*(*int64)(unsafe.Add(a, uint32(v+16))) = base.I64_extend_i32_u(o)
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K == 0 {
		p = J
		goto b
	}
	aG = 1
	bH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(K))), base.Ui32(aG)))
	if bH != aG {
		p = J
		goto b
	}
	m.StepsLeft = c - 1
	bI = Fn7364(m, K)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, bI)
	a = m.M
	c = m.StepsLeft
	p = J
	goto b
K:
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	at = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if at == -1 {
		goto P
	}
	C = at
Q:
	if uint32(C) <= uint32(as) {
		goto M
	}
	goto L
P:
	C = aq
	goto Q
N:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(bm)+68))
	if E != D {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)+112))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+968))
	if bo&-2 == 2 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)+112))
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(bp)+3668)) = uint8(aw)
	w = *(*int32)(unsafe.Add(a, uint32(E)+112))
	bq = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(w)+4020)), base.Ui32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+944))
	if ax == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(w)+940))
	ay = ax << 2
	G = ay - 4
	az = 28
	if G&az != az {
		goto R
	}
	aE = F
S:
	if uint32(G) < 28 {
		goto o
	}
	e = aE
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(bs)+2316)) = uint8(l)
	bt = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*uint8)(unsafe.Add(a, uint32(bt)+2316)) = uint8(l)
	bu = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*uint8)(unsafe.Add(a, uint32(bu)+2316)) = uint8(l)
	bv = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*uint8)(unsafe.Add(a, uint32(bv)+2316)) = uint8(l)
	bw = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*uint8)(unsafe.Add(a, uint32(bw)+2316)) = uint8(l)
	bx = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*uint8)(unsafe.Add(a, uint32(bx)+2316)) = uint8(l)
	by = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*uint8)(unsafe.Add(a, uint32(by)+2316)) = uint8(l)
	bz = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*uint8)(unsafe.Add(a, uint32(bz)+2316)) = uint8(l)
	aF = e + 32
	if aF != F+ay {
		e = aF
		goto T
	}
o:
	bA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(w)+4020)), base.Ui32(int32(1))))
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if bB == 99 {
		goto O
	}
	goto e
n:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
R:
	H = F
	aA = 0 - (int32(uint32(G)>>2)+1)&7
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(br)+2316)) = uint8(aB)
	aC = H + 4
	aD = aA + aB
	if aD != 0 {
		H = aC
		aA = aD
		goto U
	}
	aE = aC
	goto S
C:
	L = b + 140
	aL = 0
	bO = m.G0
	i = bO - 16
	m.G0 = i
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	aM = *(*int32)(unsafe.Add(a, uint32(bP)+88))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+248))
	*(*int32)(unsafe.Add(a, uint32(aM)+248)) = aL
	if aN == aL {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(L)))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if 1 < bQ {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)+160))
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = N + 1
	n = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(n)+84))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1304)))
	if bR != 0 {
		P = N
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)+1100))
	if bS == 4 {
		P = N
		goto q
	}
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+1304)) = uint8(aO)
	aP = 12
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n + aP
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aN
	bT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(n)+88))
	m.StepsLeft = c - 1
	Fn5501(m, bU, n, i+aP)
	a = m.M
	c = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+1304)) = uint8(bX)
	bY = *(*int32)(unsafe.Add(a, uint32(s)+160))
	P = bY - aO
q:
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = P
p:
	m.G0 = i + 16
	goto g
	goto g
}
func Fn7359(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, g, L, N, i, h, j, c, k, O, P, Q, l, f, n, R int32
	var S, T, o, U, d, p, V, q, r, s, t, u, v, w, x, W int32
	var y, X, Y, Z, z, aa, e, A, ab, B, C, D, E, F, G, H int32
	var I, ac, J int32
	_, _, _ = O, P, Q
	K = m.G0
	g = K - 16
	m.G0 = g
	L = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = L
	N = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
	i = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+8+i)))
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	c = h - j
	if h == j {
		goto h
	}
	k = 1
	O = 0
	P = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(k)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	Q = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(k)))
i:
	m.StepsLeft = b - 1
	l = Fn7068(m, l0, g+4)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if f == 0 {
		goto c
	}
	n = 1
	R = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(n)))
	if R != n {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if S == 1 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o != 0 {
		goto l
	}
m:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if U != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
c:
	if h == j {
		goto d
	}
	y = 1
	X = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c))), base.Ui32(y)))
	if X != y {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Y == 1 {
		goto p
	}
q:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 0 {
		goto r
	}
s:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa != 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
d:
	J = i + 4
	if l&base.B2i32(J != 8) != 0 {
		i = J
		goto g
	}
	m.G0 = g + 16
	m.StepsLeft = b
	return l
h:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	goto i
j:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(T)
	m.StepsLeft = b - 1
	Fn3820(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
l:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	goto m
n:
	d = f
	p = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d+31))))
	switch V - 1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
a:
	x = p + 1
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(x) < uint32(W) {
		d = d + 312
		p = x
		goto v
	}
	goto o
e:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto a
x:
	s = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if s != 4 {
		goto y
	}
z:
	t = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	if t != d+76 {
		goto A
	}
B:
	u = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if u != d+56 {
		goto C
	}
D:
	v = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if v == 16 {
		goto a
	}
	w = v
	goto e
w:
	q = *(*int32)(unsafe.Add(a, uint32(d+176)))
	if q != d+192 {
		goto E
	}
F:
	r = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if r != d+48 {
		w = r
		goto e
	}
	goto a
E:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto F
y:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto D
p:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(Z)
	m.StepsLeft = b - 1
	Fn3820(m, c)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto s
t:
	e = c
	A = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e+31))))
	switch ab - 1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
b:
	I = A + 1
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(I) < uint32(ac) {
		e = e + 312
		A = I
		goto G
	}
	goto u
f:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto b
I:
	D = *(*int32)(unsafe.Add(a, uint32(e+84)))
	if D != 4 {
		goto J
	}
K:
	E = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	if E != e+76 {
		goto L
	}
M:
	F = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if F != e+56 {
		goto N
	}
O:
	G = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if G == 16 {
		goto b
	}
	H = G
	goto f
H:
	B = *(*int32)(unsafe.Add(a, uint32(e+176)))
	if B != e+192 {
		goto P
	}
Q:
	C = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if C != e+48 {
		H = C
		goto f
	}
	goto b
P:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto Q
J:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto O
}
func Fn7383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var C, b, D, c, E, F, G, H, I, J, K, L, u, N, v, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, f, h, o, w, aa int32
	var r, ab, e, ac, ad, x, k, ae, af, ag, ah, ai, s, q, l, aj int32
	var ak, al, i, am, an, ao, ap, aq, ar, as, at, p, au, av, aw, ax int32
	var ay, n, az, aA, aB, aC, y, z, A int32
	var B, t, aD, g, j, aE int64
	C = m.G0
	b = C - 32
	m.G0 = b
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	if B&-4294967296 == -489626271744 {
		goto k
	}
	D = m.G0
	c = D - 16
	m.G0 = c
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	if t&-4294967296 == -498216206336 {
		goto l
	}
	g = t
m:
	j = g & -4294967296
	if j != -541165879296 {
		goto n
	}
	m.StepsLeft = d - 1
	I = Fn1778(m, l0, base.I32_wrap_i64(g), 0)
	a = m.M
	d = m.StepsLeft
	f = I
a:
	m.G0 = c + 16
	h = f
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	o = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	if h == 0 {
		goto p
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aa&16 != 0 {
		goto q
	}
	m.StepsLeft = d - 1
	r = Fn5955(m, h, l0)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	if r == 0 {
		goto e
	}
	e = r
r:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ac != 3 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x&64 != 0 {
		goto s
	}
	k = ad
t:
	if x&1024 == 0 {
		goto u
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if ah^13161|(ai^50) != 0 {
		goto d
	}
v:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 254
	n = 1
c:
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = n
	z = aB
	A = aC
w:
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	m.G0 = b + 32
	m.StepsLeft = d
	return y
k:
	h = base.I32_wrap_i64(B)
	goto o
x:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[23])))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+1300))
	f = Z
	goto a
y:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	f = 0
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	m.StepsLeft = d - 1
	F = Fn6869(m, l0, 3, c+8)
	a = m.M
	d = m.StepsLeft
	if F == 0 {
		goto y
	}
	aD = *(*int64)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	g = aD
	goto m
z:
	if uint64(g) <= 18446743528248705023 {
		goto A
	}
	if j <= -493921239041 {
		goto B
	}
	if j != -493921239040 {
		goto C
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(g)
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 32
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	m.StepsLeft = d - 1
	P = Fn5390(m, l0, c+8, 10)
	a = m.M
	d = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	f = P
	goto a
n:
	if j != -489626271744 {
		goto z
	}
	f = base.I32_wrap_i64(g)
	goto a
A:
	m.StepsLeft = d - 1
	J = Fn1790(m, l0, base.F64_reinterpret_i64(g), 10)
	a = m.M
	d = m.StepsLeft
	f = J
	goto a
f:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[23])))
	U = *(*int32)(unsafe.Add(a, uint32(T)+2112))
	f = U
	goto a
B:
	if j == -532575944704 {
		goto x
	}
	if j != -515396075520 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[23])))
	if base.I32_wrap_i64(g) != 0 {
		goto D
	}
	u = 544
E:
	N = *(*int32)(unsafe.Add(a, uint32(L+u)))
	f = N
	goto a
D:
	u = 1876
	goto E
C:
	if j != -485331304448 {
		goto f
	}
	v = 0
	m.StepsLeft = d - 1
	Fn1069(m, l0, 634, v)
	a = m.M
	d = m.StepsLeft
	f = v
	goto a
p:
	y = 0
	z = o
	A = w
	goto w
e:
	n = 0
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(o))) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	e = h
	goto r
b:
	*(*int64)(unsafe.Add(a, uint32(b))) = 510
	m.StepsLeft = d - 1
	ay = Fn7384(m, l0, e, b)
	a = m.M
	d = m.StepsLeft
	if ay == 0 {
		goto e
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aE
	n = 1
	goto c
s:
	k = e + 8
	goto t
d:
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q&64 != 0 {
		goto F
	}
	l = s
G:
	if q&1024 == 0 {
		goto H
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if as^13929|(at^52) != 0 {
		goto I
	}
J:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 252
	n = 1
	goto c
u:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if ae != 105 {
		goto d
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	if af != 51 {
		goto d
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if ag == 50 {
		goto v
	}
	goto d
F:
	l = e + 8
	goto G
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 248
	n = 1
	goto c
K:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if aw^13926|(ax^52) != 0 {
		goto b
	}
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 250
	n = 1
	goto c
I:
	if q&64 != 0 {
		goto L
	}
	p = s
M:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if au^13158|(av^50) != 0 {
		goto K
	}
	goto h
H:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aj != 105 {
		goto i
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if ak != 54 {
		goto i
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if al == 52 {
		goto J
	}
i:
	if q&64 != 0 {
		goto N
	}
	i = s
O:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if am != 102 {
		goto j
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if an != 51 {
		goto j
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if ao == 50 {
		goto h
	}
j:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if ap != 102 {
		goto b
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if aq != 54 {
		goto b
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if ar == 52 {
		goto g
	}
	goto b
N:
	i = e + 8
	goto O
L:
	p = e + 8
	goto M
}
func Fn7408(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, r, ad, ae, c, w int64
	var e, f, d, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, h, O, af, ag, ah, P, ai, i, j, k, l, n, s int32
	var aj, Q, t, R, ak, S, al, am, T, U, an, ao, V, u, ap, W int32
	var X, v, aq, Y, o, Z, ar, as, at, aa, au, av, aw, p, ax, q int32
	var ab, ay, az, aA, ac, aB int32
	_ = aB
	g = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f == d {
		goto b
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	y = d + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	z = x & 255
	if 0 <= x {
		goto e
	}
	if f == y {
		goto b
	}
	A = z & 127
	B = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	C = d + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	D = B & 255
	if 0 <= B {
		goto f
	}
	if f == C {
		goto b
	}
	E = D<<7&16256 | A
	F = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	G = d + 3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	H = F & 255
	if 0 <= F {
		goto g
	}
	if f == G {
		goto b
	}
	I = H<<14&2080768 | E
	J = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	K = d + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	L = J & 255
	if 0 <= J {
		goto h
	}
	if f == K {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d + 5
	if 15 < uint32(N) {
		goto b
	}
	l = L<<21&266338304 | N<<28 | I
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if uint32(l) < uint32(n) {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if ab != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	ac = ay + az - aA
l:
	m.StepsLeft = b - 1
	aB = Fn7050(m, q, ac, 8481756)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
c:
	l = int32(int64(j<<(uint(i)%32)) | int64(k))
	goto i
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if O != 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	P = af + ag - ah
n:
	m.StepsLeft = b - 1
	ai = Fn7050(m, h, P, 8488204)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ai
e:
	i = 0
	j = z
	k = 0
	goto c
f:
	i = 7
	j = D
	k = A
	goto c
g:
	i = 14
	j = H
	k = E
	goto c
h:
	i = 21
	j = L
	k = I
	goto c
m:
	P = O
	goto n
j:
	s = n + (l ^ -1)
	if uint32(s) < uint32(n) {
		goto o
	}
	aw = m.G0
	p = aw - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	m.StepsLeft = b - 1
	ax = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[10])) = ax
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	Q = aj + s<<4
	r = *(*int64)(unsafe.Add(a, uint32(Q)))
	t = base.I32_wrap_i64(r)
	R = t & 3
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+13)))
	if ak == 2 {
		goto p
	}
	switch R - 1 {
	case 0:
		goto q
	case 1, 2:
		goto r
	default:
		c = g
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l3))) = c
	w = 3
	if l2&w == w {
		goto d
	}
	V = base.I32_wrap_i64(l2)
	u = V & 3
	if 2 <= uint32(u) {
		goto s
	}
	W = u
t:
	X = base.I32_wrap_i64(c)
	v = X & 3
	if 2 <= uint32(v) {
		goto u
	}
	Y = v
v:
	if Y == W {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if Z != 0 {
		goto w
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)+12))
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = ar + as - at
x:
	m.StepsLeft = b - 1
	au = Fn7050(m, o, aa, 8395463)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return au
p:
	if R != 2 {
		c = g
		goto a
	}
	S = t & -4
	al = *(*int32)(unsafe.Add(a, uint32(S)+4))
	switch al {
	case 0:
		c = g
		goto a
	case 1:
		goto y
	default:
	}
	c = r & 4294967295
	goto a
y:
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	ad = *(*int64)(unsafe.Add(a, uint32(am)))
	c = ad<<2 | 1
	goto a
r:
	T = t & -4
	U = T + 144
	an = *(*int32)(unsafe.Add(a, uint32(T)+148))
	switch an {
	case 0:
		c = g
		goto a
	case 1:
		goto z
	default:
	}
	c = base.I64_extend_i32_u(U | 2)
	goto a
q:
	c = r&-4 | 1
	goto a
z:
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	ae = *(*int64)(unsafe.Add(a, uint32(ao)))
	c = ae<<2 | 1
	goto a
d:
	m.StepsLeft = b - 1
	av = Fn7123(m, l0, c, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return av
s:
	if u != 3 {
		ap = *(*int32)(unsafe.Add(a, uint32(V&-4)+4))
		W = ap
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if v != 3 {
		aq = *(*int32)(unsafe.Add(a, uint32(X&-4)+4))
		Y = aq
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aa = Z
	goto x
k:
	ac = ab
	goto l
}
func Fn7572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bt, c, q, bu, ai, l, d, h, aj, ak, al, y, r, bv, bw int32
	var bx, by, z, A, am, an, ao, B, ap, bz, aq, ar, as, at, s, au int32
	var C, bA, av, aw, t, ax, D, ay, az, aA, aB, E, aC, u, aD, bB int32
	var bC, bD, bE, F, G, aE, aF, aG, H, aH, bF, aI, aJ, aK, I, J int32
	var g, aL, aM, i, aN, aO, bG, aP, bH, bI, bJ, K, L, aQ, aR, N int32
	var aS, aT, bK, aU, aV, aW, O, aX, aY, P, aZ, bL, a0, a1, Q, R int32
	var a2, S, a3, a4, j, a5, a6, bM, bN, a7, bO, bP, T, U, a8, a9 int32
	var ba, V, bb, bc, bQ, bd, be, W, bf, bg, X, bR, e, Y, bS, bT int32
	var bh, Z, k, bU, bV, bW, bi, bj, bX, bY, bZ, b0, v, f, aa, bk int32
	var b1, bl, b2, ab, w, ac, n, ad, ae, b3, bm, o, x, bn, b4, bo int32
	var b5, b6, bp, af, bq, b7, b8, br, b9, bs, ca, ag, ah int32
	var cb int64
	p = 0
	bt = m.G0
	c = bt - 80
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if ai&64 != 0 {
		goto l
	}
	l = bu
m:
	d = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ai&1024 != 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	g = 2
p:
	if uint32(d) <= 15 {
		goto q
	}
	O = 0
	aX = d << 1
	aY = aX & 2147483616
	if aY == O {
		goto e
	}
	P = g
	aZ = aY
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bL = Fn326(m, P)
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		goto s
	}
	bg = 0
t:
	if bg == 0 {
		goto a
	}
b:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(X)
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bR
	e = c + 28
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if bS&4 != 0 {
		goto u
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	if bT == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
l:
	l = q + 8
	goto m
w:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 80
	m.StepsLeft = b
	return ah
a:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ag = Fn5450(m, l0, ca, 34)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	m.StepsLeft = b - 1
	Fn11038(m, l0, 537, c, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = 0
	goto d
n:
	if l != 0 {
		goto y
	}
	h = 1
z:
	if uint32(d) <= 15 {
		goto A
	}
	s = d & 2147483632
	if s == 0 {
		goto f
	}
	au = s
	C = h
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bA = Fn311(m, C)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto C
	}
	J = 0
g:
	if J != 0 {
		goto b
	}
	goto a
y:
	h = l
	goto z
A:
	if d == 0 {
		goto b
	}
	aj = d & 3
	ak = 0
	if 4 <= uint32(d) {
		goto D
	}
	am = ak
	an = p
E:
	ao = am
	B = h + an
	ap = aj
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aq = bz | ao
	ar = 1
	as = ap - ar
	if as != 0 {
		ao = aq
		B = B + ar
		ap = as
		goto F
	}
	at = aq
G:
	if 0 <= base.I32_extend8_s(at) {
		goto b
	}
	goto a
D:
	al = ak
	y = p
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = h + y
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	z = bv | (bw | (bx | (by | al)))
	A = y + 4
	if d&12 != A {
		al = z
		y = A
		goto H
	}
	if aj == 0 {
		at = z
		goto G
	}
	am = z
	an = A
	goto E
f:
	t = d & 15
	if t == 0 {
		goto I
	}
	ax = h + s
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if t == 1 {
		I = D
		goto h
	}
	ay = t - 1
	az = 3
	aA = ay & az
	aB = 0
	if uint32(az) <= uint32(t-2) {
		goto J
	}
	aE = aB
	aF = D
K:
	aG = aA
	H = aE + s + h + 1
	aH = aF
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aI = bF | aH
	aJ = 1
	aK = aG - aJ
	if aK != 0 {
		aG = aK
		H = H + aJ
		aH = aI
		goto L
	}
	I = aI
h:
	J = base.B2i32(0 <= base.I32_extend8_s(I))
	goto g
C:
	av = 16
	aw = au - av
	if aw != 0 {
		au = aw
		C = C + av
		goto B
	}
	goto f
I:
	J = 1
	goto g
J:
	E = aB
	aC = D
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = E + ax
	aD = 4
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(u+aD))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	F = bB | (bC | (bD | (bE | aC)))
	G = E + aD
	if ay&-4 != G {
		E = G
		aC = F
		goto M
	}
	if aA == 0 {
		I = F
		goto h
	}
	aE = G
	aF = F
	goto K
o:
	g = l
	goto p
q:
	if d == 0 {
		goto b
	}
	aL = d & 3
	aM = 0
	if 4 <= uint32(d) {
		goto N
	}
	aQ = aM
	aR = p
O:
	N = g + aR<<1
	aS = aQ
	aT = aL
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	aU = bK | aS
	aV = aT - 1
	if aV != 0 {
		N = N + 2
		aS = aU
		aT = aV
		goto P
	}
	aW = aU
Q:
	if 127 < uint32(aW&65535) {
		goto a
	}
	goto b
N:
	i = g
	aN = aM
	aO = p
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(i+6))))
	aP = 4
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(i+aP))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(i+2))))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	K = bG | (bH | (bI | (bJ | aN)))
	L = aO + aP
	if d&12 != L {
		i = i + 8
		aN = K
		aO = L
		goto R
	}
	if aL == 0 {
		aW = K
		goto Q
	}
	aQ = K
	aR = L
	goto O
e:
	Q = aX & 30
	if Q != 0 {
		goto S
	}
	bf = 1
T:
	bg = bf
	goto t
s:
	a0 = 32
	a1 = aZ - a0
	if a1 != 0 {
		P = P + a0
		aZ = a1
		goto r
	}
	goto e
S:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(g+d&1073741808<<1))))
	if Q == 2 {
		W = R
		goto i
	}
	a2 = 1
	S = int32(uint32(Q-2) >> (uint(a2) % 32))
	a3 = 3
	a4 = S & a3
	if uint32(a3) <= uint32(S-a2) {
		goto U
	}
	a8 = R
	a9 = O
V:
	ba = 1
	V = d<<(uint(ba)%32)&2147483616 + a9<<(uint(ba)%32) + g + 2
	bb = a8
	bc = a4
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	bd = bQ | bb
	be = bc - 1
	if be != 0 {
		V = V + 2
		bb = bd
		bc = be
		goto W
	}
	W = bd
i:
	bf = base.B2i32(uint32(W&65535) < 128)
	goto T
U:
	j = d<<1&2147483616 + g + 8
	a5 = R
	a6 = O
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(j-2))))
	a7 = 4
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(j-a7))))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(j-6))))
	T = bM | (bN | (bO | (bP | a5)))
	U = a6 + a7
	if S&2147483644 != U {
		j = j + 8
		a5 = T
		a6 = U
		goto X
	}
	if a4 == 0 {
		W = T
		goto i
	}
	a8 = T
	a9 = U
	goto V
c:
	if o != 0 {
		goto Y
	}
	br = X
Z:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if b9 == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bs == c+52 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
j:
	if br&1 == 0 {
		ah = o
		goto d
	}
	goto a
u:
	o = 1
	goto c
aa:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 103079215104
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 | bh
	Z = c + 52
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Z
	k = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if k != 0 {
		goto ab
	}
	v = Z
	f = Y
ac:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa&1024 != 0 {
		goto ad
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aa&64 != 0 {
		goto ae
	}
	ab = b2
af:
	if ab != 0 {
		goto ag
	}
	w = 2
ah:
	if v != 0 {
		goto ai
	}
	ac = 1
aj:
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(n) <= 15 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn320(m, w, n, ac, n)
	a = m.M
	b = m.StepsLeft
k:
	o = 1
	goto c
ab:
	if 25 <= uint32(k) {
		goto al
	}
	bi = Z
	bj = 0
am:
	if k != 0 {
		goto an
	}
ao:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bX + k
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	if bY == 0 {
		goto aa
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = b0
	f = bZ
	goto ac
al:
	m.StepsLeft = b - 1
	bU = Fn5970(m, c+36, k)
	a = m.M
	b = m.StepsLeft
	if bU != 0 {
		bV = *(*int32)(unsafe.Add(a, uint32(e)+16))
		bW = *(*int32)(unsafe.Add(a, uint32(e)+12))
		bi = bW
		bj = bV
		goto am
	}
	o = 0
	goto c
an:
	base.MemoryFill(m, bi+bj, int32(0), k)
	goto ao
ad:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bk != 0 {
		goto ap
	}
aq:
	o = 1
	goto c
ap:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aa&64 != 0 {
		goto ar
	}
	bl = b1
as:
	base.MemoryCopy(m, v, bl, bk)
	goto aq
ar:
	bl = f + 8
	goto as
ae:
	ab = f + 8
	goto af
ag:
	w = ab
	goto ah
ai:
	ac = v
	goto aj
ak:
	if n == 0 {
		goto k
	}
	ad = w
	ae = ac
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(b3)
	bm = ad + 2
	if uint32(bm) < uint32(w+n<<1) {
		ad = bm
		ae = ae + 1
		goto at
	}
	goto k
Y:
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(x)))
	if bn&1024 != 0 {
		goto au
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if b5 == 0 {
		goto w
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bp = c + 44
	af = b6
av:
	if af != 0 {
		goto aw
	}
	bq = 1
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bq
	b7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b7
	cb = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cb
	m.StepsLeft = b - 1
	Fn2207(m, c+25, c+8, l2)
	a = m.M
	b = m.StepsLeft
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	br = b8 ^ 1
	goto Z
au:
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bn&64 != 0 {
		goto ay
	}
	bo = b4
az:
	bp = x + 4
	af = bo
	goto av
ay:
	bo = x + 8
	goto az
aw:
	bq = af
	goto ax
x:
	ah = 0
	goto d
}
func Fn7685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, au, O, P, av, aw, Q, R, x, ax, ay, az, aA, S, T int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, d, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, U, aV, V, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, e, o, l, a8, W, p, X, s, q, a9, t, Y int32
	var ba, Z, y, bb, aa, z, ab, A, bc, bd, ac, ad, be, ae, B, C int32
	var D, af, ag, ah, E, ai, F, aj, G, bf, ak, r, H, bg, al, i int32
	var am, I, bh, j, u, bi, J, bj, bk, v, an, ao, bl, K, ap, bm int32
	var w, aq, bn, ar, bo, n, L, f, bp, bq int32
	var br, as, at, N, bs, g, k int64
	h = m.G0
	c = h + -64
	m.G0 = c
	au = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	O = h + -48
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	P = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	br = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h + -32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = br | -498216206336
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aw
	Q = h + -4
	R = h + -24
	x = h + -40
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	S = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if S != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	aB = Fn6978(m, l0, l1, R, Q, x)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	if aB != 0 {
		goto e
	}
	f = 0
a:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	m.G0 = c - -64
	m.StepsLeft = b
	return f
e:
	as = *(*int64)(unsafe.Add(a, uint32(c)+24))
	at = as & -4294967296
	if at != -489626271744 {
		goto k
	}
	o = base.I32_wrap_i64(as)
l:
	l = 0
	if o == l {
		f = l
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a8&16 == 0 {
		goto m
	}
	p = o
n:
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	if X != 0 {
		goto o
	}
p:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bf&16 == 0 {
		goto q
	}
	r = G
r:
	H = 0
	bg = m.G0
	al = 16
	i = bg - al
	m.G0 = i
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if am&al == H {
		goto s
	}
	j = r
	u = am
t:
	if u&1024 == 0 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(r)+4))
	an = v + 1
	m.StepsLeft = b - 1
	ao = Fn1061(m, an)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto v
	}
	w = ao
	aq = u
w:
	if v != 0 {
		goto x
	}
y:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(w+v))) = uint8(bo)
	n = w
c:
	m.G0 = i + 16
	if n == 0 {
		f = l
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn5450(m, l0, p, 34)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	f = l
	goto a
B:
	m.StepsLeft = b - 1
	aG = m.T0[T].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, R, Q, x)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aG != 0 {
		goto e
	}
	f = 0
	goto a
i:
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if T != 0 {
		goto B
	}
	goto j
C:
	aM = m.G0
	d = aM - 16
	m.G0 = d
	N = *(*int64)(unsafe.Add(a, uint32(x)))
	if N&-4294967296 == -498216206336 {
		goto D
	}
	g = N
E:
	k = g & -4294967296
	if k != -541165879296 {
		goto F
	}
	m.StepsLeft = b - 1
	aR = Fn1778(m, l0, base.I32_wrap_i64(g), 0)
	a = m.M
	b = m.StepsLeft
	e = aR
b:
	m.G0 = d + 16
	o = e
	goto l
k:
	if at != -523986010112 {
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aL
	f = 1
	goto a
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[23])))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+1300))
	e = a7
	goto b
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	e = 0
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aN
	m.StepsLeft = b - 1
	aO = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto H
	}
	bs = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	g = bs
	goto E
I:
	if uint64(g) <= 18446743528248705023 {
		goto J
	}
	if k <= -493921239041 {
		goto K
	}
	if k != -493921239040 {
		goto L
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(g)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aW
	m.StepsLeft = b - 1
	aX = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	e = aX
	goto b
F:
	if k != -489626271744 {
		goto I
	}
	e = base.I32_wrap_i64(g)
	goto b
J:
	m.StepsLeft = b - 1
	aS = Fn1790(m, l0, base.F64_reinterpret_i64(g), 10)
	a = m.M
	b = m.StepsLeft
	e = aS
	goto b
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[23])))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+2112))
	e = a2
	goto b
K:
	if k == -532575944704 {
		goto G
	}
	if k != -515396075520 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[23])))
	if base.I32_wrap_i64(g) != 0 {
		goto M
	}
	U = 544
N:
	aV = *(*int32)(unsafe.Add(a, uint32(aU+U)))
	e = aV
	goto b
M:
	U = 1876
	goto N
L:
	if k != -485331304448 {
		goto f
	}
	V = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, V)
	a = m.M
	b = m.StepsLeft
	e = V
	goto b
m:
	m.StepsLeft = b - 1
	W = Fn5955(m, o, l0)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		f = l
		goto a
	}
	p = W
	goto n
d:
	*(*int32)(unsafe.Add(a, uint32(l5))) = t
	f = 1
	goto a
o:
	s = p + 8
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	t = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = a9 + t<<3
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if ba != q {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if y&1024 == 0 {
		goto P
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if y&64 != 0 {
		goto Q
	}
	ae = be
R:
	B = 0
	if q == B {
		F = B
		goto h
	}
	C = Z
	D = ae
	af = q
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ag == ah {
		goto T
	}
	F = ag - ah
h:
	if F == 0 {
		goto d
	}
g:
	aj = t + 1
	if aj != X {
		t = aj
		goto O
	}
	goto p
P:
	if q == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if y&64 != 0 {
		goto U
	}
	aa = bb
V:
	z = Z
	ab = q
	A = aa
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bc != bd {
		goto g
	}
	ac = 1
	ad = ab - ac
	if ad != 0 {
		z = z + ac
		ab = ad
		A = A + 2
		goto W
	}
	goto d
U:
	aa = s
	goto V
Q:
	ae = s
	goto R
T:
	E = 1
	ai = af - E
	if ai != 0 {
		C = C + E
		D = D + E
		af = ai
		goto S
	}
	F = B
	goto h
q:
	m.StepsLeft = b - 1
	ak = Fn5955(m, G, l0)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		f = l
		goto a
	}
	r = ak
	goto r
s:
	m.StepsLeft = b - 1
	I = Fn5955(m, r, l0)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		n = H
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	j = I
	u = bh
	goto t
u:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if u&64 != 0 {
		goto X
	}
	J = bi
Y:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = J
	bj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J + bj<<1
	m.StepsLeft = b - 1
	Fn6423(m, i+12, l0, i+4)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = bk
	goto c
X:
	J = j + 8
	goto Y
v:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	K = 0
	m.StepsLeft = b - 1
	ap = Fn5610(m, bl, K, an, K, l0)
	a = m.M
	b = m.StepsLeft
	if ap == K {
		n = H
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	w = ap
	aq = bm
	goto w
x:
	bn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aq&64 != 0 {
		goto Z
	}
	ar = bn
aa:
	base.MemoryCopy(m, w, ar, v)
	goto y
Z:
	ar = j + 8
	goto aa
z:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn11038(m, l0, l4, c, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto A
}
func Fn7693(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var av, b, aw, K, ax, L, q, ay, e, r, u, N, n, az, O, w int32
	var aA, s, aB, P, aC, aD, aE, aF, x, Q, R, S, y, z, aG, aH int32
	var aI, T, aJ, aK, aL, d, aM, U, V, W, A, aN, aO, aP, aQ, aR int32
	var X, t, aS, aT, aU, aV, Y, f, Z, aW, aX, aY, aa, aZ, B, a0 int32
	var a1, ab, a2, h, a3, a4, a5, a6, ac, ad, a7, ae, af, C, i, a8 int32
	var a9, D, ba, bb, bc, ag, ah, bd, E, be, bf, bg, ai, v, bh, aj int32
	var F, ak, G, al, H, am, bi, an, ao, ap, aq, g, bj, k, bk, bl int32
	var bm, bn, bo, bp, bq, ar, br, bs, bt, bu, bv, I, bw, bx, o int32
	var as, j, p, J, by, bz, at, au, l, bA int64
	_, _, _, _, _, _ = a3, a4, a5, bh, br, bw
	av = m.G0
	b = av - 240
	m.G0 = b
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int64)(unsafe.Add(a, uint32(aw+48)))
	if as&-4294967296 != -523986010112 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	ax = Fn10925(m, l0, l1, 5, 25531456, 25531448)
	a = m.M
	c = m.StepsLeft
	if ax == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int64)(unsafe.Add(a, uint32(L+32)))
	if j&-4294967296 != -523986010112 {
		goto i
	}
j:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+187)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = q
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = J
	*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+219)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(q)
	ay = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+223)) = uint16(ay)
k:
	aL = m.G0
	d = aL - 112
	m.G0 = d
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	U = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + U
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0 | 1
	V = d + 48
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 25524884
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l0 + 56
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int64)(unsafe.Add(a, uint32(W+U)))
	if at&-4294967296 != -523986010112 {
		goto l
	}
	A = 0
m:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[23])))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+316))
	if A != aP {
		goto n
	}
o:
	au = *(*int64)(unsafe.Add(a, uint32(W+16)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 24
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aR
	if au&-4294967296 != -523986010112 {
		goto p
	}
	X = 0
q:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	m.StepsLeft = c - 1
	t = Fn7574(m, l0, d+16, d+32)
	a = m.M
	c = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 25524904
	aU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	Y = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if V != Y {
		goto r
	}
s:
	m.G0 = d + 112
	if t == 0 {
		goto t
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = l
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+175)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 6
	Z = b + 32
	m.StepsLeft = c - 1
	Fn7696(m, b+184, Z)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	m.StepsLeft = c - 1
	aW = Fn1018(m, t)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	bA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	m.StepsLeft = c - 1
	Fn2209(m, b+24, b+8, Z)
	a = m.M
	c = m.StepsLeft
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	switch aX {
	case 0:
		goto u
	default:
	case 2:
		goto v
	case 4:
		goto w
	case 6:
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 240
	m.StepsLeft = c
	return o
f:
	K = base.I32_wrap_i64(as)
	if K != 0 {
		o = K
		goto b
	}
	goto g
h:
	o = 0
	goto b
y:
	e = b + 184
	r = base.I32_wrap_i64(j)
	u = 3
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r & u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = int32(uint32(r)>>5) & u
	N = 4
	n = 1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = int32(uint32(r)>>(uint(N)%32)) & n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = int32(uint32(r)>>2) & u
	az = base.I32_wrap_i64(int64(uint64(p)>>39)) & n
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_wrap_i64(int64(uint64(p)>>37)) & u
	O = 15
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.I32_wrap_i64(int64(uint64(p)>>33)) & O
	w = 31
	aA = base.I32_wrap_i64(int64(uint64(p)>>28)) & w
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(aA)
	s = base.I32_wrap_i64(p)
	aB = int32(uint32(s)>>23) & w
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(aB)
	P = 127
	aC = int32(uint32(s)>>16)&P - n
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(aC)
	aD = int32(uint32(s)>>9)&P - n
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(aD)
	aE = int32(uint32(s)>>(uint(N)%32))&w + n
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aE)
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(s&O<<(uint(n)%32))+uint32(_consts[95]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aF)
	x = base.I32_wrap_i64(int64(uint64(j) >> 7))
	Q = 65535
	if x&Q == Q {
		goto z
	}
	y = 31
	z = 65
	aG = x&y + z
	*(*uint8)(unsafe.Add(a, uint32(e)+38)) = uint8(aG)
	aH = int32(uint32(x)>>10)&y + z
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aH)
	aI = int32(uint32(r)>>12)&y + z
	*(*uint8)(unsafe.Add(a, uint32(e)+37)) = uint8(aI)
A:
	by = int64(uint64(j) >> 23)
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(by)
	bz = int64(uint64(j) >> 31)
	*(*uint8)(unsafe.Add(a, uint32(e)+39)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = base.I32_wrap_i64(int64(uint64(j)>>44)) & 7
	T = 3
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = base.I32_wrap_i64(int64(uint64(j)>>42)) & T
	aJ = base.I32_wrap_i64(int64(uint64(j)>>41)) & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+45)) = uint8(aJ)
	aK = base.I32_wrap_i64(int64(uint64(j)>>39)) & T
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(aK)
	goto k
i:
	p = *(*int64)(unsafe.Add(a, uint32(L+40)))
	if p&-4294967296 != -523986010112 {
		goto y
	}
	goto j
z:
	R = b + 220
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+2)) = uint8(S)
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(S)
	goto A
l:
	A = base.I32_wrap_i64(at)
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = A
	aQ = 30062
	*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	goto o
p:
	X = base.I32_wrap_i64(au)
	goto q
r:
	m.StepsLeft = c - 1
	Fn1062(m, Y)
	a = m.M
	c = m.StepsLeft
	goto s
t:
	o = 0
	goto b
u:
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn1062(m, t)
	a = m.M
	c = m.StepsLeft
	if B == 0 {
		o = f
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(a0+48))) = base.I64_extend_i32_u(B)
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = a1 & -1048576
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a2 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	a3 = 48
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	a5 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h)+48)), base.Ui32(int32(972))))
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if uint32(a6) < uint32(ac) {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)+968))
	if a7 != 0 {
		goto a
	}
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	af = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if af == -1 {
		goto B
	}
	C = af
C:
	if uint32(ae) < uint32(C) {
		goto a
	}
	i = ad + 832
	a8 = 5
	a9 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(a9+172)))
	ba = *(*int32)(unsafe.Add(a, uint32(D)+112))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+968))
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+2349)) = uint16(ag)
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2348)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(i)+2351)) = uint8(ag)
	*(*int64)(unsafe.Add(a, uint32(i)+2340)) = base.I64_extend_i32_u(ae) | base.I64_extend_i32_u(C)<<32
	if bc == ah {
		goto D
	}
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2316)) = uint8(bt)
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+3196))))
	if bu != 99 {
		goto a
	}
E:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+3196)), uint32(a8))
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(bv)+68))
	bw = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(I)+1260)), base.Ui32(int32(2))))
	bx = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(I)+1276)), uint32(bx))
	m.StepsLeft = c - 1
	Fn7353(m, I)
	a = m.M
	c = m.StepsLeft
a:
	o = B
	goto b
c:
	m.StepsLeft = c - 1
	Fn1062(m, t)
	a = m.M
	c = m.StepsLeft
	o = f
	goto b
v:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	goto c
x:
	if l0 != 0 {
		goto F
	}
G:
	goto c
w:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto c
F:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aY + aa
	m.StepsLeft = c - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	c = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aZ - aa
	goto G
B:
	C = ac
	goto C
D:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(bd)+68))
	if E != D {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)+112))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+968))
	if bf&-2 == 2 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)+112))
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(bg)+3668)) = uint8(ai)
	v = *(*int32)(unsafe.Add(a, uint32(E)+112))
	bh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(v)+4020)), base.Ui32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(v)+944))
	if aj == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+940))
	ak = aj << 2
	G = ak - 4
	al = 28
	if G&al != al {
		goto H
	}
	aq = F
I:
	if uint32(G) < 28 {
		goto e
	}
	g = aq
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(bj)+2316)) = uint8(k)
	bk = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*uint8)(unsafe.Add(a, uint32(bk)+2316)) = uint8(k)
	bl = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*uint8)(unsafe.Add(a, uint32(bl)+2316)) = uint8(k)
	bm = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*uint8)(unsafe.Add(a, uint32(bm)+2316)) = uint8(k)
	bn = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*uint8)(unsafe.Add(a, uint32(bn)+2316)) = uint8(k)
	bo = *(*int32)(unsafe.Add(a, uint32(g+20)))
	*(*uint8)(unsafe.Add(a, uint32(bo)+2316)) = uint8(k)
	bp = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*uint8)(unsafe.Add(a, uint32(bp)+2316)) = uint8(k)
	bq = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*uint8)(unsafe.Add(a, uint32(bq)+2316)) = uint8(k)
	ar = g + 32
	if ar != F+ak {
		g = ar
		goto J
	}
e:
	br = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(v)+4020)), base.Ui32(int32(1))))
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+3196))))
	if bs == 99 {
		goto E
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
H:
	H = F
	am = 0 - (int32(uint32(G)>>2)+1)&7
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(bi)+2316)) = uint8(an)
	ao = H + 4
	ap = am + an
	if ap != 0 {
		H = ao
		am = ap
		goto K
	}
	aq = ao
	goto I
}
func Fn7812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aB, b, d, Q, R, S, T, U, aC, aD, V, W, X, Y, C, aE int32
	var D, Z, E, aa, F, ab, G, H, ac, p, q, aF, g, ad, I, aG int32
	var r, J, ae, af, ag, aH, aI, ah, aJ, aK, aL, aM, aN, aO, aP, s int32
	var K, ai, t, u, aQ, h, aj, L, aR, v, N, ak, al, am, aS, aT int32
	var an, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, n, ao, ap, aq, ar int32
	var as, at, a4, w, x, a5, i, au, O, a6, y, P, av, aw, ax, a7 int32
	var a8, ay, a9, ba, bb, bc, bd, be, bf, o, bg, bh, bi, az, bj, bk int32
	var aA, bl, e int32
	var z, A, f, B int64
	var j, k, l float64
	_ = a3
	aB = m.G0
	b = aB - 144
	m.G0 = b
	d = b + 112
	switch l1 {
	case 0, 1, 7, 13, 15:
		goto j
	case 2, 4:
		goto k
	case 3, 5, 6:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 10, 11:
		goto o
	case 12:
		goto d
	case 14:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
a:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if l6 == 0 {
		goto q
	}
	if l5 <= H {
		s = l5
		goto e
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	p = 0
	q = b + 112
	j = base.F64_convert_i32_s(l5)
	aF = m.G0
	g = aF - 16
	m.G0 = g
	if base.B2i32(base.F64_ge(j, float64(-2.147483648e+09)) == p)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(j)&9223372036854775807))|(base.B2i32(base.F64_le(j, float64(2.147483647e+09)) == p)|base.F64_ne(j, base.F64_trunc(j))) == p {
		goto r
	}
	aK = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if aK&1 != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	aL = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if aL == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, _consts[79])) = 6
	*(*int64)(unsafe.Add(a, _consts[80])) = 94489280506
	aM = 101
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(aM)
	*(*int32)(unsafe.Add(a, _consts[82])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[83])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[84])) = 9
	*(*int32)(unsafe.Add(a, _consts[85])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	m.StepsLeft = c - 1
	Fn10886(m, j, g+4)
	a = m.M
	c = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(aN+aO))) = uint8(aP)
s:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8399302
	m.StepsLeft = c - 1
	Fn11038(m, l0, 746, b - -64, 1)
	a = m.M
	c = m.StepsLeft
	e = p
b:
	m.G0 = b + 144
	m.StepsLeft = c
	return e
d:
	*(*int64)(unsafe.Add(a, uint32(d))) = 128849018909
	goto a
c:
	*(*int64)(unsafe.Add(a, uint32(d))) = 128849018910
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(d))) = 128849018909
	goto a
p:
	ab = 13
	if ab < l4 {
		goto t
	}
	G = l4
u:
	if G <= 6 {
		goto v
	}
	if uint32(G) <= 11 {
		goto c
	}
	goto d
o:
	aa = 13
	if aa < l4 {
		goto w
	}
	F = l4
x:
	if F&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 29
	if F <= 11 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 30
	goto a
n:
	Z = 13
	if Z < l4 {
		goto z
	}
	E = l4
A:
	if E == 1 {
		goto B
	}
	if E <= 6 {
		goto C
	}
	goto c
m:
	C = 13
	aE = base.B2i32(C < l4)
	if C < l4 {
		goto D
	}
	D = l4
E:
	if D&-2 == 2 {
		goto d
	}
	if aE|D&1 != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 124554051613
	goto a
l:
	X = 13
	if X < l4 {
		goto F
	}
	Y = l4
G:
	if Y <= 12 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 25769803781
	goto a
j:
	Q = 31
	R = 13
	if R < l4 {
		goto H
	}
	S = l4
I:
	T = S - 2
	if uint32(T) <= 9 {
		goto J
	}
	V = Q
	W = Q
K:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	goto a
H:
	S = l4 - R
	goto I
J:
	U = T << 2
	aC = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[96])))
	aD = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[97])))
	V = aD
	W = aC
	goto K
F:
	Y = l4 - X
	goto G
D:
	D = l4 - C
	goto E
z:
	E = l4 - Z
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(d))) = 133143986206
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(d))) = 133143986207
	goto a
w:
	F = l4 - aa
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 29
	goto a
t:
	G = l4 - ab
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(d))) = 133143986207
	goto a
e:
	K = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ai = K >> 31
	if 300001 <= uint32(K^ai-ai) {
		goto L
	}
	f = *(*int64)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	Fn7808(m, b+104, l1, l2, base.I32_wrap_i64(f), base.I32_wrap_i64(int64(uint64(f)>>32)), l4, s)
	a = m.M
	c = m.StepsLeft
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if a1 != 0 {
		goto M
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e = bl
	goto b
q:
	if H < l5 {
		goto N
	}
	ac = l5
O:
	s = ac
	goto e
N:
	ac = H
	goto O
r:
	ad = b + 143
	I = base.I32_trunc_sat_f64_s(j)
	if 0 <= I {
		goto P
	}
	aG = 45
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aG)
	r = 0 - I
	J = b + 113
Q:
	ae = ad - J
	if ae <= 9 {
		goto R
	}
S:
	m.StepsLeft = c - 1
	aI = Fn622(m, J, r)
	a = m.M
	c = m.StepsLeft
	ah = aI
T:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(aJ)
	goto s
P:
	r = I
	J = q
	goto Q
R:
	af = 1
	ag = int32(uint32((32-base.I32_clz(r|af))*1233) >> 12)
	aH = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[24])))
	if ae < ag-base.B2i32(uint32(r) < uint32(aH))+af {
		ah = ad
		goto T
	}
	goto S
L:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	t = 0
	u = b + 112
	k = base.F64_convert_i32_s(K)
	aQ = m.G0
	h = aQ - 16
	m.G0 = h
	if base.B2i32(base.F64_ge(k, float64(-2.147483648e+09)) == t)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(k)&9223372036854775807))|(base.B2i32(base.F64_le(k, float64(2.147483647e+09)) == t)|base.F64_ne(k, base.F64_trunc(k))) == t {
		goto U
	}
	aV = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if aV&1 != 0 {
		goto g
	}
	m.StepsLeft = c - 1
	aW = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if aW == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, _consts[79])) = 6
	*(*int64)(unsafe.Add(a, _consts[80])) = 94489280506
	aX = 101
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(aX)
	*(*int32)(unsafe.Add(a, _consts[82])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[83])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[84])) = 9
	*(*int32)(unsafe.Add(a, _consts[85])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
g:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	m.StepsLeft = c - 1
	Fn10886(m, k, h+4)
	a = m.M
	c = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(aY+aZ))) = uint8(a0)
V:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = 8464644
	m.StepsLeft = c - 1
	Fn11038(m, l0, 746, b, 1)
	a = m.M
	c = m.StepsLeft
	e = t
	goto b
U:
	aj = b + 143
	L = base.I32_trunc_sat_f64_s(k)
	if 0 <= L {
		goto W
	}
	aR = 45
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aR)
	v = 0 - L
	N = b + 113
X:
	ak = aj - N
	if ak <= 9 {
		goto Y
	}
Z:
	m.StepsLeft = c - 1
	aT = Fn622(m, N, v)
	a = m.M
	c = m.StepsLeft
	an = aT
aa:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(aU)
	goto V
W:
	v = L
	N = u
	goto X
Y:
	al = 1
	am = int32(uint32((32-base.I32_clz(v|al))*1233) >> 12)
	aS = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[24])))
	if ak < am-base.B2i32(uint32(v) < uint32(aS))+al {
		an = aj
		goto aa
	}
	goto Z
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch a2 - 1 {
	case 0:
		goto ab
	default:
	case 2:
		goto ac
	}
	aA = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 752, aA, 1)
	a = m.M
	c = m.StepsLeft
	e = aA
	goto b
ab:
	if l6 == 1 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	m.StepsLeft = c - 1
	o = Fn7812(m, l0, l1, l2, b+56, l4, 1, l6)
	a = m.M
	c = m.StepsLeft
	if o == 0 {
		goto ae
	}
	m.StepsLeft = c - 1
	bg = Fn356(m, o)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	m.StepsLeft = c - 1
	bh = Fn7812(m, l0, l1, l2, b+48, l4, bg, l6)
	a = m.M
	c = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(o)+16))
	az = 1
	bj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bi))), base.Ui32(az)))
	if bj == az {
		goto af
	}
ag:
	m.StepsLeft = c - 1
	Fn1062(m, o)
	a = m.M
	c = m.StepsLeft
	e = bh
	goto b
ac:
	if l6 != 1 {
		goto ah
	}
	a3 = base.B2i32(13 < l4)
	if 13 < l4 {
		goto ai
	}
	n = 3
aj:
	ao = 5 - n
	if ao != 0 {
		goto ak
	}
al:
	if n != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 112
	m.StepsLeft = c - 1
	Fn11038(m, l0, 747, b+16, 3)
	a = m.M
	c = m.StepsLeft
	e = 0
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	m.StepsLeft = c - 1
	a4 = Fn7812(m, l0, l1, l2, b+24, at, s, l6)
	a = m.M
	c = m.StepsLeft
	e = a4
	goto b
ao:
	ar = 13
	if ar < l4 {
		goto ap
	}
	as = l4
aq:
	at = as
	goto h
ah:
	switch l1 - 2 {
	case 0, 2:
		goto ao
	default:
		at = 6
		goto h
	}
ai:
	n = 4
	goto aj
ak:
	base.MemoryFill(m, b+112+n, int32(0), ao)
	goto al
am:
	ap = l4 << 2
	if 13 < l4 {
		goto ar
	}
	aq = ap
as:
	base.MemoryCopy(m, b+112, aq+8576803, n)
	goto an
ar:
	aq = ap - 52
	goto as
ap:
	as = l4 - ar
	goto aq
ad:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	w = 0
	x = b + 112
	l = base.F64_convert_i32_s(s)
	a5 = m.G0
	i = a5 - 16
	m.G0 = i
	if base.B2i32(base.F64_ge(l, float64(-2.147483648e+09)) == w)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l)&9223372036854775807))|(base.B2i32(base.F64_le(l, float64(2.147483647e+09)) == w)|base.F64_ne(l, base.F64_trunc(l))) == w {
		goto at
	}
	ba = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if ba&1 != 0 {
		goto i
	}
	m.StepsLeft = c - 1
	bb = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if bb == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, _consts[79])) = 6
	*(*int64)(unsafe.Add(a, _consts[80])) = 94489280506
	bc = 101
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(bc)
	*(*int32)(unsafe.Add(a, _consts[82])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[83])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[84])) = 9
	*(*int32)(unsafe.Add(a, _consts[85])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
i:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	m.StepsLeft = c - 1
	Fn10886(m, l, i+4)
	a = m.M
	c = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(bd+be))) = uint8(bf)
au:
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8399302
	m.StepsLeft = c - 1
	Fn11038(m, l0, 746, b+32, 1)
	a = m.M
	c = m.StepsLeft
	e = w
	goto b
at:
	au = b + 143
	O = base.I32_trunc_sat_f64_s(l)
	if 0 <= O {
		goto av
	}
	a6 = 45
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(a6)
	y = 0 - O
	P = b + 113
aw:
	av = au - P
	if av <= 9 {
		goto ax
	}
ay:
	m.StepsLeft = c - 1
	a8 = Fn622(m, P, y)
	a = m.M
	c = m.StepsLeft
	ay = a8
az:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(a9)
	goto au
av:
	y = O
	P = x
	goto aw
ax:
	aw = 1
	ax = int32(uint32((32-base.I32_clz(y|aw))*1233) >> 12)
	a7 = *(*int32)(unsafe.Add(a, uint32(ax<<2)+uint32(_consts[24])))
	if av < ax-base.B2i32(uint32(y) < uint32(a7))+aw {
		ay = au
		goto az
	}
	goto ay
ae:
	e = 0
	goto b
af:
	bk = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = c - 1
	Fn349(m, bk)
	a = m.M
	c = m.StepsLeft
	goto ag
}
func Fn8272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, aW, b, D, aX, aY, K, X, Y, s, aZ, Z, t, L, N, aa int32
	var g, i, a0, e, ab, a1, l, u, n, ac, a2, E, ad, ae, a3, af int32
	var a4, v, w, F, a5, a6, ag, O, ah, h, j, a7, f, ai, a8, k int32
	var G, o, a9, aj, ba, ak, P, al, am, an, bb, ao, bc, x, y, H int32
	var bd, be, ap, Q, aq, bf, bg, ar, bh, bi, as, at, z, A, I, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, R, bj, d, S, B, aE, bk int32
	var aF, bl, bm, T, aG, bn, aH, aI, aJ, p, aK, bo, aL, bp, bq, U int32
	var br, bs, aM, aN, J, bt, bu, aO, aP, aQ int32
	var aR, aS, bv, bw, bx, V, aT, by, bz, bA, W, aU, aV, bB, bC, q int64
	var r, bD, bE, bF, bG int64
	C = 0
	aW = m.G0
	b = aW - 224
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aX&16 != 0 {
		goto m
	}
	m.StepsLeft = c - 1
	K = Fn5955(m, D, l0)
	a = m.M
	c = m.StepsLeft
	X = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	if K != 0 {
		s = K
		goto g
	}
	aO = X
	aP = Y
	aQ = C
n:
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	m.G0 = b + 224
	m.StepsLeft = c
	return aQ
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z&64 != 0 {
		goto o
	}
	t = aZ
p:
	L = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aR = base.I64_extend_i32_u(L)
	if Z&1024 != 0 {
		goto q
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	if t != 0 {
		goto r
	}
	ah = 2
s:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(ah)<<32 | aR
	if L == 0 {
		as = O
		goto h
	}
	h = b + 120
	j = b + 104
	a7 = m.G0
	f = a7 - 208
	m.G0 = f
	m.StepsLeft = c - 1
	Fn8277(m, f+24, j, 0)
	a = m.M
	c = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if ai != 0 {
		goto t
	}
	base.MemoryCopy(m, f+124, f+24, int32(84))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+116))
	aT = *(*int64)(unsafe.Add(a, uint32(f)+108))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	G = k + 1
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(o) < uint32(G) {
		x = o
		y = k
		H = G
		goto a
	}
	if uint32(o) <= uint32(k) {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aj = a9 + k<<1
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if ba != 91 {
		x = o
		y = k
		H = G
		goto a
	}
	ak = o
	P = aj + 2
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	al = ak - 1
	if al != k {
		goto w
	}
x:
	m.StepsLeft = c - 1
	Fn8278(m, f+24, j)
	a = m.M
	c = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if an != 0 {
		goto y
	}
	by = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+184)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+192)) = bz
	bb = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+200)) = bb
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	x = bc
	y = ao
	H = ao + 1
a:
	if uint32(x) < uint32(H) {
		W = aT
		goto i
	}
	if uint32(x) <= uint32(y) {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd+y<<1))))
	if be != 91 {
		W = aT
		goto i
	}
	m.StepsLeft = c - 1
	Fn8279(m, f+24, j)
	a = m.M
	c = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if ap != 0 {
		goto A
	}
	bA = *(*int64)(unsafe.Add(a, uint32(f)+24))
	W = bA
i:
	base.MemoryCopy(m, h, f+124, int32(84))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = a8
	*(*int64)(unsafe.Add(a, uint32(h)+84)) = W
b:
	m.G0 = f + 208
	Q = O
B:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aq == 0 {
		goto C
	}
	ar = 0
	base.MemoryFill(m, b+8, ar, int32(84))
	z = aq
	A = Q
	I = ar
c:
	if z != 0 {
		goto D
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aV
	bB = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bC
	au = 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(av) <= uint32(au) {
		goto E
	}
	aw = av
F:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aw
	ax = base.I32_wrap_i64(aU)
	if ax == 60 {
		goto G
	}
	ay = ax
H:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ay
	az = base.I32_wrap_i64(aV)
	if az != 2147483647 {
		goto I
	}
	aA = 0
J:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(aC) <= uint32(aB) {
		goto K
	}
	aD = aC
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	R = b + 120
	bj = m.G0
	d = bj - 96
	m.G0 = d
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if 12 <= uint32(S-1) {
		goto M
	}
	T = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	bn = base.I32_rem_s(aG, int32(100))
	if bn != 0 {
		goto N
	}
	aH = 15
O:
	if aH&aG != 0 {
		goto P
	}
	aI = 25534637
Q:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(S+aI))))
	if base.B2i32(0 < T)&base.B2i32(T <= aJ) != 0 {
		U = 1
		goto j
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = p
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = r
	aK = d + 80
	m.StepsLeft = c - 1
	bo = Fn622(m, aK, 1)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = r
	aL = d - -64
	m.StepsLeft = c - 1
	bp = Fn622(m, aL, aJ)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
	m.StepsLeft = c - 1
	bq = Fn1788(m, d+32, base.F64_convert_i32_s(T), p)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(d))) = 8399302
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aK
	m.StepsLeft = c - 1
	Fn1069(m, l0, 754, d)
	a = m.M
	c = m.StepsLeft
	U = p
j:
	m.G0 = d + 96
	if U == 0 {
		J = C
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = br
	bD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bG
	if A != 0 {
		goto R
	}
k:
	J = 1
d:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aO = bt
	aP = bu
	aQ = J
	goto n
m:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 24
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	s = D
	goto g
o:
	t = s + 8
	goto p
h:
	at = 0
	base.MemoryFill(m, b+8, at, int32(84))
	z = 806
	A = as
	I = at
	goto c
q:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	if t != 0 {
		goto S
	}
	aa = 1
T:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(aa)<<32 | aR
	if L == 0 {
		as = N
		goto h
	}
	g = b + 120
	i = b + 104
	a0 = m.G0
	e = a0 - 208
	m.G0 = e
	m.StepsLeft = c - 1
	Fn8274(m, e+24, i, 0)
	a = m.M
	c = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if ab != 0 {
		goto U
	}
	base.MemoryCopy(m, e+124, e+24, int32(84))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+116))
	aS = *(*int64)(unsafe.Add(a, uint32(e)+108))
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	u = l + 1
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(n) < uint32(u) {
		v = l
		w = n
		F = u
		goto e
	}
	if uint32(n) <= uint32(l) {
		goto V
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+l))))
	if a2 != 91 {
		v = l
		w = n
		F = u
		goto e
	}
	E = u
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if E != n {
		goto X
	}
Y:
	m.StepsLeft = c - 1
	Fn8275(m, e+24, i)
	a = m.M
	c = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ae != 0 {
		goto Z
	}
	bv = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+184)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+192)) = bw
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = a3
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	v = af
	w = a4
	F = af + 1
e:
	if uint32(w) < uint32(F) {
		V = aS
		goto l
	}
	if uint32(w) <= uint32(v) {
		goto aa
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+v))))
	if a6 != 91 {
		V = aS
		goto l
	}
	m.StepsLeft = c - 1
	Fn8276(m, e+24, i)
	a = m.M
	c = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ag != 0 {
		goto ab
	}
	bx = *(*int64)(unsafe.Add(a, uint32(e)+24))
	V = bx
l:
	base.MemoryCopy(m, g, e+124, int32(84))
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = a1
	*(*int64)(unsafe.Add(a, uint32(g)+84)) = V
f:
	m.G0 = e + 208
	Q = N
	goto B
S:
	aa = t
	goto T
aa:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.MemoryFill(m, g, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = ab
	goto f
ab:
	base.MemoryFill(m, g, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = ag
	goto f
Z:
	base.MemoryFill(m, g, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = ae
	goto f
X:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E+ac))))
	if ad == 61 {
		v = l
		w = n
		F = u
		goto e
	}
	if ad != 93 {
		E = E + 1
		goto W
	}
	goto Y
r:
	ah = t
	goto s
z:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, _consts[10])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.MemoryFill(m, h, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = ai
	goto b
A:
	base.MemoryFill(m, h, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = ap
	goto b
y:
	base.MemoryFill(m, h, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = an
	goto b
w:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if am == 61 {
		x = o
		y = k
		H = G
		goto a
	}
	if am != 93 {
		ak = al
		P = P + 2
		goto v
	}
	goto x
ac:
	z = 783
	A = Q
	I = 0
	goto c
ad:
	base.MemoryCopy(m, b+8, b+120, int32(84))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+204))
	z = 0
	A = bh
	I = bi
	goto c
C:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bf == bg {
		goto ad
	}
	base.MemoryFill(m, b+8, int32(0), int32(84))
	goto ac
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8510598
	m.StepsLeft = c - 1
	Fn11038(m, l0, z, b, 1)
	a = m.M
	c = m.StepsLeft
	J = C
	goto d
E:
	aw = au
	goto F
G:
	ay = 59
	goto H
I:
	aA = az
	goto J
K:
	aD = aB
	goto L
M:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = B
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = q
	aE = d + 80
	m.StepsLeft = c - 1
	bk = Fn622(m, aE, 1)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = q
	aF = d - -64
	m.StepsLeft = c - 1
	bl = Fn622(m, aF, 12)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
	m.StepsLeft = c - 1
	bm = Fn1788(m, d+32, base.F64_convert_i32_s(S), B)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bm
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8488334
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE
	m.StepsLeft = c - 1
	Fn1069(m, l0, 754, d+16)
	a = m.M
	c = m.StepsLeft
	U = 0
	goto j
N:
	aH = 3
	goto O
P:
	aI = 25534624
	goto Q
R:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aM = 0
	m.StepsLeft = c - 1
	aN = Fn5972(m, l0, bs, I, A, aM)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3))) = aN
	if aN == aM {
		J = C
		goto d
	}
	goto k
	goto k
}
func Fn8287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aF, K, c, L, aG, n, aH, g, N, aI, o, f, O, P, aJ int32
	var h, Q, s, R, S, t, T, U, V, u, W, v, w, X, Y, x int32
	var Z, p, aa, ab, y, ac, ad, z, ae, af, ag, A, B, ah, ai, C int32
	var aj, i, D, aK, e, aL, k, l, ak, aM, al, q, am, an, ao, E int32
	var ap, aq, ar, as, aN, aO, at, au, av, aw, F, G, H, ax, aP, aQ int32
	var ay, az, aA, aB, aR, aS, I, aT, aU, aV, aW, j, aC, aD, aX, aE int32
	var J, aY, r, aZ, a0, a1, a2 int32
	d = 0
	aF = m.G0
	K = 32
	c = aF - K
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	L = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 8
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 20
	aH = m.G0
	g = aH - K
	m.G0 = g
	N = n + 7312
	m.StepsLeft = b - 1
	aI = Fn7720(m, N, l0)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto e
	}
	aC = d
f:
	m.G0 = g + 32
	if aC == 0 {
		r = d
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aD == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aY
	*(*int32)(unsafe.Add(a, uint32(l3))) = aD
	r = 1
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	m.G0 = c + 32
	m.StepsLeft = b
	return r
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	P = int32(uint32(O)>>10) & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(P)
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if O&64 != 0 {
		goto h
	}
	h = aJ
i:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	if P != 0 {
		goto j
	}
	if f == 0 {
		i = d
		goto a
	}
	if f != 1 {
		goto k
	}
	ah = d
	ai = d
l:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(h+ai<<1))))
	if uint32((C-97)&65535) < 26 {
		goto m
	}
	aj = C
n:
	i = (aj&65535 ^ base.I32_rotl(ah, int32(5))) * -1640531527
a:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = i
	D = g + 12
	aK = m.G0
	e = aK - 16
	m.G0 = e
	aL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	if aL == 0 {
		goto o
	}
	k = 1
	l = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	ak = -2
	aM = *(*int32)(unsafe.Add(a, uint32(D)+16))
	al = aM * -1640531527
	if uint32(al) <= uint32(k) {
		goto p
	}
	q = al & ak
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[100]))))
	an = int32(uint32(q) >> (uint(am) % 32))
	ao = an << 2
	E = *(*int32)(unsafe.Add(a, uint32(l+ao)))
	if E == 0 {
		j = k
		goto b
	}
	ap = 32 - am
	if l != 0 {
		goto r
	}
	aq = 0
s:
	ar = l + aq<<2
	if q == E&-2 {
		goto t
	}
u:
	at = -1
	au = int32(int64(at<<(uint(ap)%32)) ^ int64(at))
	av = au & (an + 1)
	aw = *(*int32)(unsafe.Add(a, uint32(l+av<<2)))
	if aw == 0 {
		j = k
		goto b
	}
	F = aw
	G = av
	H = 2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == F&-2 {
		goto w
	}
x:
	ay = (G + H) & au
	az = *(*int32)(unsafe.Add(a, uint32(l+ay<<2)))
	if az != 0 {
		F = az
		G = ay
		H = H + 1
		goto v
	}
	j = k
b:
	m.G0 = e + 16
	aC = j
	goto f
h:
	h = o + 8
	goto i
j:
	if f == 0 {
		i = d
		goto a
	}
	Q = 0
	if f != 1 {
		goto y
	}
	X = Q
	Y = d
z:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(X+h))))
	if uint32((x-97)&255) < 26 {
		goto A
	}
	Z = x
B:
	i = (Z&255 ^ base.I32_rotl(Y, int32(5))) * -1640531527
	goto a
y:
	s = Q
	R = d
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = s + h
	t = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if uint32((t-97)&255) < 26 {
		goto D
	}
	T = t
E:
	U = 255
	V = 5
	u = int32(*(*uint8)(unsafe.Add(a, uint32(S+1))))
	if uint32((u-97)&U) < 26 {
		goto F
	}
	W = u
G:
	v = (base.I32_rotl((T&U^base.I32_rotl(R, V))*-1640531527, V) ^ W&255) * -1640531527
	w = s + 2
	if f&-2 != w {
		s = w
		R = v
		goto C
	}
	if f&1 == 0 {
		i = v
		goto a
	}
	X = w
	Y = v
	goto z
D:
	T = t - 32
	goto E
F:
	W = u - 32
	goto G
A:
	Z = x - 32
	goto B
k:
	p = h
	aa = d
	ab = d
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if uint32((y-97)&65535) < 26 {
		goto I
	}
	ac = y
J:
	ad = 65535
	z = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if uint32((z-97)&ad) < 26 {
		goto K
	}
	ae = z
L:
	af = 5
	ag = -1640531527
	A = (ac&ad ^ base.I32_rotl((ae&65535^base.I32_rotl(aa, af))*ag, af)) * ag
	B = ab + 2
	if f&-2 != B {
		p = p + 4
		aa = A
		ab = B
		goto H
	}
	if f&1 == 0 {
		i = A
		goto a
	}
	ah = A
	ai = B
	goto l
I:
	ac = y - 32
	goto J
K:
	ae = z - 32
	goto L
m:
	aj = C - 32
	goto n
o:
	j = 1
	goto b
p:
	q = ak
	goto q
r:
	aq = int32(1) << (uint(ap) % 32)
	goto s
d:
	if uint32(aA) < 2 {
		j = k
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aS
	m.StepsLeft = b - 1
	I = Fn7721(m, N, l0, e+12)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto M
	}
N:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	j = base.B2i32(I != 0)
	goto b
t:
	as = ao + ar
	aN = *(*int32)(unsafe.Add(a, uint32(as)))
	m.StepsLeft = b - 1
	aO = Fn7719(m, aN, D)
	a = m.M
	b = m.StepsLeft
	if aO != 0 {
		aA = E
		aB = as
		goto d
	}
	goto u
w:
	ax = ar + G<<2
	aP = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	aQ = Fn7719(m, aP, D)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		aA = F
		aB = ax
		goto d
	}
	goto x
M:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn3402(m, l0, aT)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = aU
	*(*int32)(unsafe.Add(a, uint32(c+16))) = I
	goto N
g:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = 0
	m.StepsLeft = b - 1
	J = Fn5450(m, l0, aX, aE)
	a = m.M
	b = m.StepsLeft
	if J == aE {
		r = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	m.StepsLeft = b - 1
	Fn11038(m, l0, 733, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	r = d
	goto c
}
func Fn8518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var T, b, U, v, w, V, W, g, x, X, h, Y, Z, y, z, n int32
	var aa, o, A, ab, p, i, j, ac, B, q, C, r, ad, ae, D, af int32
	var E, F, ag, ah, e, ai, G, aj, ak, H, s, I, J, al, am, an int32
	var K, ao, ap, k, d, aq, ar, as, t, at, f, au, l, av, L, aw int32
	var ax, N, u, O, P, ay, az, aA, Q, aB, R int32
	var aC, aD, S int64
	T = m.G0
	b = T - 144
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < U {
		goto k
	}
	m.StepsLeft = c - 1
	Fn8519(m, l0, l1, 8598426875, l3)
	a = m.M
	c = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < w {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if V != 0 {
		goto a
	}
	if l1 == 0 {
		goto l
	}
	o = l1
	A = w
m:
	m.StepsLeft = c - 1
	ab = Fn1018(m, o)
	a = m.M
	c = m.StepsLeft
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 40
	i = b + 89
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(p)
	if A <= p {
		goto n
	}
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ac == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, B)
	a = m.M
	c = m.StepsLeft
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(C)
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i != r {
		goto p
	}
	D = l0 + 9
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	if q != 0 {
		goto q
	}
r:
	af = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = af
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	if C == E {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, r)
	a = m.M
	c = m.StepsLeft
e:
	F = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(l2 == F)|base.B2i32(F < ag) != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if ah != 0 {
		goto a
	}
	e = b + 80
	m.StepsLeft = c - 1
	Fn8519(m, e, l1, 8598456052, l3)
	a = m.M
	c = m.StepsLeft
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ai == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, G)
	a = m.M
	c = m.StepsLeft
f:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ak)
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	s = b + 89
	if H == s {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(e))) = s
g:
	am = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if an == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, K)
	a = m.M
	c = m.StepsLeft
h:
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ao {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if ap != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 89
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 80
	d = b + 24
	m.StepsLeft = c - 1
	Fn8515(m, l1, d, b+136)
	a = m.M
	c = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if k < aq {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	aD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	t = 0
	at = m.G0
	f = at - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 33
	au = *(*int32)(unsafe.Add(a, uint32(l3)))
	if au <= t {
		goto t
	}
u:
	m.G0 = f + 32
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if av == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, L)
	a = m.M
	c = m.StepsLeft
i:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ax)
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	u = b + 33
	if N == u {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(d))) = u
j:
	az = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if aA == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, Q)
	a = m.M
	c = m.StepsLeft
b:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if aB == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, R)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = b + 144
	m.StepsLeft = c
	return
k:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	goto a
l:
	W = m.G0
	g = W - 16
	m.G0 = g
	x = *(*int32)(unsafe.Add(a, _consts[101]))
	if x == 0 {
		goto w
	}
	h = x
x:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	switch Y {
	case 0:
		n = 8637602
		goto c
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	m.StepsLeft = c - 1
	Fn10872(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = n
	A = aa
	goto m
w:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	m.StepsLeft = c - 1
	X = Fn8475(m, g+12)
	a = m.M
	c = m.StepsLeft
	h = X
	goto x
c:
	m.G0 = g + 16
	goto A
y:
	n = h + 19
	goto c
z:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+28))
	y = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if y != 0 {
		goto B
	}
	z = 8637602
C:
	n = z
	goto c
B:
	z = y
	goto C
n:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	aC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	j = 0
	m.StepsLeft = c - 1
	Fn8631(m, b+8, j, j, b+136, j, j, l3)
	a = m.M
	c = m.StepsLeft
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	ad = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ad
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	goto e
q:
	base.MemoryCopy(m, D, i, q)
	goto r
s:
	I = l0 + 9
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if J == 0 {
		goto g
	}
	base.MemoryCopy(m, I, s, J)
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 25543276
	S = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = S
	l = 0
	m.StepsLeft = c - 1
	Fn8631(m, f+8, l, l, f+16, l, l, l3)
	a = m.M
	c = m.StepsLeft
	goto u
v:
	O = l0 + 9
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P == 0 {
		goto j
	}
	base.MemoryCopy(m, O, u, P)
	goto j
}
func Fn9154(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bo, gV, p, gW, bp, bq, z, A, gX, gY, br, B, C, bs, bt, h int32
	var q, D, E, j, gZ, bu, bv, F, bw, G, H, I, bx, r, J, K int32
	var by, bz, bA, i, L, bB, bC, bD, bE, bF, N, O, bG, bH, k, bI int32
	var P, Q, R, g0, bJ, bK, bL, bM, S, T, bN, bO, s, U, bP, bQ int32
	var l, t, bR, bS, n, bT, bU, bV, bW, bX, u, bY, g1, g2, g3, b int32
	var g4, g5, g6, bZ, g7, b0, g8, d, v, g9, b1, b2, b3, V, b4, b5 int32
	var b6, b7, W, b8, b9, ca, cb, X, cc, cd, ce, cf, Y, cg, ch, ci int32
	var cj, Z, ck, cl, cm, cn, aa, co, cp, cq, cr, ab, cs, ct, cu, cv int32
	var ac, cw, cx, cy, cz, ad, cA, cB, cC, cD, ae, cE, cF, cG, cH, af int32
	var cI, cJ, cK, cL, ag, cM, cN, cO, cP, ah, cQ, cR, cS, cT, ai, cU int32
	var cV, cW, cX, aj, cY, cZ, c0, c1, ak, c2, c3, c4, c5, al, c6, c7 int32
	var c8, c9, am, da, db, dc, dd, an, de, df, dg, dh, ao, di, dj, dk int32
	var dl, ap, dm, dn, do, dp, aq, dq, ar, ha, dr, ds, dt, as, du, dv int32
	var dw, hb, hc, hd, at, au, he, dx, hf, dy, hg, e, w, hh, dz, dA int32
	var dB, av, dC, dD, dE, dF, aw, dG, dH, dI, dJ, ax, dK, dL, dM, dN int32
	var ay, dO, dP, dQ, dR, az, dS, dT, dU, dV, aA, dW, dX, dY, dZ, aB int32
	var d0, d1, d2, d3, aC, d4, d5, d6, d7, aD, d8, d9, ea, eb, aE, ec int32
	var ed, ee, ef, aF, eg, eh, ei, ej, aG, ek, el, em, en, aH, eo, ep int32
	var eq, er, aI, es, et, eu, ev, aJ, ew, ex, ey, ez, aK, eA, eB, eC int32
	var eD, aL, eE, eF, eG, eH, aM, eI, eJ, eK, eL, aN, eM, eN, eO, eP int32
	var aO, eQ, eR, eS, eT, aP, eU, eV, eW, eX, aQ, eY, aR, hi, eZ, e0 int32
	var e1, aS, e2, e3, e4, hj, hk, hl, hm, aT, aU, e5, aV, hn, e6, ho int32
	var f, x, hp, e7, e8, e9, aW, fa, fb, fc, fd, aX, fe, ff, fg, fh int32
	var aY, fi, fj, fk, fl, aZ, fm, fn, fo, fp, a0, fq, fr, fs, ft, a1 int32
	var fu, fv, fw, fx, a2, fy, fz, fA, fB, a3, fC, fD, fE, fF, a4, fG int32
	var fH, fI, fJ, a5, fK, fL, fM, fN, a6, fO, fP, fQ, fR, a7, fS, fT int32
	var fU, fV, a8, fW, fX, fY, fZ, a9, f0, f1, f2, f3, ba, f4, f5, f6 int32
	var f7, bb, f8, f9, ga, gb, bc, gc, gd, ge, gf, bd, gg, gh, gi, gj int32
	var be, gk, gl, gm, gn, bf, gp, gq, gr, gs, bg, gt, gu, gv, gw, bh int32
	var gx, bi, hq, gy, gz, gA, bj, gB, gC, gD, hr, hs, ht, hu, bk, gE int32
	var hv, hw, hx, hy, hz, gF, hA, gG, hB, hC, gH, hD, gI, gJ, gK, gL int32
	var hE, gM, hF, hG, gN, hH, hI, hJ, gO, hK, hL, o, hM, y, hN, gP int32
	var hO, hP, hQ, gQ, gR, gS, bl, hR, bm, gT, hS, hT, hU, hV, hW, hX int32
	var gU, hY, g, hZ, h0, bn int32
	bo = 0
	gV = m.G0
	p = gV - 16
	m.G0 = p
	gW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bo < gW {
		bn = bo
		goto e
	}
	bp = 25861632
	bq = 0
	z = *(*int32)(unsafe.Add(a, _consts[102]))
	if z == -1 {
		goto h
	}
	A = l0 + 100
	gX = int32(*(*int8)(unsafe.Add(a, uint32(l0)+104)))
	gY = int32(*(*int8)(unsafe.Add(a, uint32(l0)+105)))
	if gY <= gX {
		goto i
	}
	bF = z
	N = bq
	O = 25861636
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bG = bp + N*384
	bH = 0
	k = bF
	bI = 24
	P = O
	Q = bH
	R = bH
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g0 = base.B2i32(31 < k)
	bJ = g0 << 2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+(bG+Q<<5))))
	if bK == -1 {
		goto l
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+A))))
	if bL == 0 {
		goto m
	}
	S = 0
	T = bJ + P
	bN = bL
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bO = base.I32_extend8_s(bN)
	if bO < S {
		goto o
	}
	s = bO
p:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	bP = base.B2i32(U == -1)
	if U == -1 {
		l = s
		t = bP
		goto c
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(U+A))))
	if bQ != 0 {
		S = s
		T = T + 4
		bN = bQ
		goto n
	}
	l = s
	t = bP
c:
	if 31 < k {
		goto q
	}
	bR = k
r:
	bS = t & base.B2i32(R < l)
	if bS != 0 {
		goto s
	}
	n = bI
t:
	if bS != 0 {
		goto u
	}
	bT = R
v:
	bU = Q + 1
	bV = *(*int32)(unsafe.Add(a, uint32(bG+bU<<5)))
	if bV != -1 {
		k = bV
		bI = n
		P = P + 32
		Q = bU
		R = bT
		goto k
	}
	bW = N + 1
	bX = *(*int32)(unsafe.Add(a, uint32(bW*384)+uint32(_consts[102])))
	if bX == -1 {
		u = n
		goto d
	}
	if n == 24 {
		bF = bX
		N = bW
		O = O + 384
		goto j
	}
	u = n
d:
	bY = u
w:
	if bY == 2 {
		goto x
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+12))
	m.StepsLeft = c - 1
	b = m.T0[g3].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if g4&8 != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if bZ == 127 {
		goto A
	}
	at = bZ
B:
	*(*uint8)(unsafe.Add(a, uint32(b)+102)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	au = at + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(au)
	he = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	dx = he & -12
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(dx)
	if au&255 == 127 {
		goto C
	}
	aT = au
	aU = dx
D:
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(b)+122)) = uint8(aT)
	e5 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e5
	aV = aT + e5
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(aV)
	if aV&255 == 127 {
		goto E
	}
	bk = aV
	gE = aU
F:
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(bk)
	hv = gE & 244
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(hv)
	hw = bk + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(hw)
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	hy = *(*int32)(unsafe.Add(a, uint32(b)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+36))
	m.StepsLeft = c - 1
	m.T0[hz].(func(*base.Module, int32, int32, int32, int32))(m, b, 2, hx, l1)
	a = m.M
	c = m.StepsLeft
	gF = 0
	hA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gF < hA {
		g = gF
		goto a
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if gG&1 == 0 {
		goto G
	}
	gM = gG
H:
	if gM&2 == 0 {
		goto I
	}
J:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	o = hL
b:
	hM = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+122)) = uint8(hM)
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = o
	y = 0
	hN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y < hN {
		g = y
		goto a
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if gP&1 == 0 {
		goto K
	}
	bm = y
	gT = gP
L:
	if gT&2 == 0 {
		goto M
	}
f:
	gU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hY = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(hY)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gU
	g = gU
a:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	m.StepsLeft = c - 1
	m.T0[h0].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	bn = g
e:
	m.G0 = p + 16
	m.StepsLeft = c
	return bn
h:
	bY = 24
	goto w
i:
	br = z
	B = 25861636
	C = bq
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bs = bp + C*384
	bt = 0
	h = br
	q = 24
	D = B
	E = bt
	j = bt
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gZ = base.B2i32(31 < h)
	bu = gZ << 2
	bv = *(*int32)(unsafe.Add(a, uint32(bu+(bs+E<<5))))
	if bv == -1 {
		goto P
	}
	F = 0
	bw = bv
	G = bu + D
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(bw+A))))
	if H == 0 {
		i = q
		L = j
		goto g
	}
	if H < F {
		goto R
	}
	I = H
S:
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if bx != -1 {
		F = I
		bw = bx
		G = G + 4
		goto Q
	}
	r = I
T:
	if r <= j {
		i = q
		L = j
		goto g
	}
	J = h & 31
	if J == 5 {
		goto U
	}
	K = J
V:
	if 31 < h {
		goto W
	}
	by = h
X:
	if K != J {
		goto Y
	}
	bz = r
Z:
	if 31 < h {
		goto aa
	}
	bA = r
ab:
	i = by
	L = bA
g:
	bB = E + 1
	bC = *(*int32)(unsafe.Add(a, uint32(bs+bB<<5)))
	if bC != -1 {
		h = bC
		q = i
		D = D + 32
		E = bB
		j = L
		goto O
	}
	bD = C + 1
	bE = *(*int32)(unsafe.Add(a, uint32(bD*384)+uint32(_consts[102])))
	if bE == -1 {
		u = i
		goto d
	}
	if i == 24 {
		br = bE
		B = B + 384
		C = bD
		goto N
	}
	u = i
	goto d
P:
	r = 0
	goto T
R:
	I = F
	goto S
U:
	K = q
	goto V
W:
	by = K
	goto X
Y:
	bz = j
	goto Z
aa:
	bA = bz
	goto ab
l:
	l = 0
	t = 1
	goto c
m:
	bM = 0
	l = bM
	t = bM
	goto c
o:
	s = S
	goto p
q:
	bR = k & 31
	goto r
s:
	n = bR
	goto t
u:
	bT = l
	goto v
x:
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bn = g1
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	g5 = *(*int32)(unsafe.Add(a, uint32(b)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+128))
	m.StepsLeft = c - 1
	m.T0[g6].(func(*base.Module, int32, int32))(m, b, p+12)
	a = m.M
	c = m.StepsLeft
	goto z
A:
	g7 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(g7)
	b0 = 24
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	d = base.I32_extend8_s(g8)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	g9 = base.B2i32(base.I32_extend8_s(v) <= d)
	b1 = 127
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+101)))
	b3 = base.I32_extend8_s(b2)
	if base.I32_extend8_s(v) <= d {
		goto ad
	}
	V = v
ae:
	b4 = base.B2i32(d < b3) & base.B2i32(b3 < base.I32_extend8_s(V))
	if b4 != 0 {
		goto af
	}
	b5 = 0 - (g9 | base.B2i32(v == b1))
ag:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+102)))
	b7 = base.I32_extend8_s(b6)
	if b4 != 0 {
		goto ah
	}
	W = V
ai:
	b8 = base.B2i32(d < b7) & base.B2i32(b7 < base.I32_extend8_s(W))
	if b8 != 0 {
		goto aj
	}
	b9 = b5
ak:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+103)))
	cb = base.I32_extend8_s(ca)
	if b8 != 0 {
		goto al
	}
	X = W
am:
	cc = base.B2i32(d < cb) & base.B2i32(cb < base.I32_extend8_s(X))
	if cc != 0 {
		goto an
	}
	cd = b9
ao:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	cf = base.I32_extend8_s(ce)
	if cc != 0 {
		goto ap
	}
	Y = X
aq:
	cg = base.B2i32(d < cf) & base.B2i32(cf < base.I32_extend8_s(Y))
	if cg != 0 {
		goto ar
	}
	ch = cd
as:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	cj = base.I32_extend8_s(ci)
	if cg != 0 {
		goto at
	}
	Z = Y
au:
	ck = base.B2i32(d < cj) & base.B2i32(cj < base.I32_extend8_s(Z))
	if ck != 0 {
		goto av
	}
	cl = ch
aw:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+106)))
	cn = base.I32_extend8_s(cm)
	if ck != 0 {
		goto ax
	}
	aa = Z
ay:
	co = base.B2i32(d < cn) & base.B2i32(cn < base.I32_extend8_s(aa))
	if co != 0 {
		goto az
	}
	cp = cl
aA:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	cr = base.I32_extend8_s(cq)
	if co != 0 {
		goto aB
	}
	ab = aa
aC:
	cs = base.B2i32(d < cr) & base.B2i32(cr < base.I32_extend8_s(ab))
	if cs != 0 {
		goto aD
	}
	ct = cp
aE:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	cv = base.I32_extend8_s(cu)
	if cs != 0 {
		goto aF
	}
	ac = ab
aG:
	cw = base.B2i32(d < cv) & base.B2i32(cv < base.I32_extend8_s(ac))
	if cw != 0 {
		goto aH
	}
	cx = ct
aI:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+109)))
	cz = base.I32_extend8_s(cy)
	if cw != 0 {
		goto aJ
	}
	ad = ac
aK:
	cA = base.B2i32(d < cz) & base.B2i32(cz < base.I32_extend8_s(ad))
	if cA != 0 {
		goto aL
	}
	cB = cx
aM:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+110)))
	cD = base.I32_extend8_s(cC)
	if cA != 0 {
		goto aN
	}
	ae = ad
aO:
	cE = base.B2i32(d < cD) & base.B2i32(cD < base.I32_extend8_s(ae))
	if cE != 0 {
		goto aP
	}
	cF = cB
aQ:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+111)))
	cH = base.I32_extend8_s(cG)
	if cE != 0 {
		goto aR
	}
	af = ae
aS:
	cI = base.B2i32(d < cH) & base.B2i32(cH < base.I32_extend8_s(af))
	if cI != 0 {
		goto aT
	}
	cJ = cF
aU:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	cL = base.I32_extend8_s(cK)
	if cI != 0 {
		goto aV
	}
	ag = af
aW:
	cM = base.B2i32(d < cL) & base.B2i32(cL < base.I32_extend8_s(ag))
	if cM != 0 {
		goto aX
	}
	cN = cJ
aY:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	cP = base.I32_extend8_s(cO)
	if cM != 0 {
		goto aZ
	}
	ah = ag
a0:
	cQ = base.B2i32(d < cP) & base.B2i32(cP < base.I32_extend8_s(ah))
	if cQ != 0 {
		goto a1
	}
	cR = cN
a2:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	cT = base.I32_extend8_s(cS)
	if cQ != 0 {
		goto a3
	}
	ai = ah
a4:
	cU = base.B2i32(d < cT) & base.B2i32(cT < base.I32_extend8_s(ai))
	if cU != 0 {
		goto a5
	}
	cV = cR
a6:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	cX = base.I32_extend8_s(cW)
	if cU != 0 {
		goto a7
	}
	aj = ai
a8:
	cY = base.B2i32(d < cX) & base.B2i32(cX < base.I32_extend8_s(aj))
	if cY != 0 {
		goto a9
	}
	cZ = cV
ba:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	c1 = base.I32_extend8_s(c0)
	if cY != 0 {
		goto bb
	}
	ak = aj
bc:
	c2 = base.B2i32(d < c1) & base.B2i32(c1 < base.I32_extend8_s(ak))
	if c2 != 0 {
		goto bd
	}
	c3 = cZ
be:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+117)))
	c5 = base.I32_extend8_s(c4)
	if c2 != 0 {
		goto bf
	}
	al = ak
bg:
	c6 = base.B2i32(d < c5) & base.B2i32(c5 < base.I32_extend8_s(al))
	if c6 != 0 {
		goto bh
	}
	c7 = c3
bi:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+118)))
	c9 = base.I32_extend8_s(c8)
	if c6 != 0 {
		goto bj
	}
	am = al
bk:
	da = base.B2i32(d < c9) & base.B2i32(c9 < base.I32_extend8_s(am))
	if da != 0 {
		goto bl
	}
	db = c7
bm:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+119)))
	dd = base.I32_extend8_s(dc)
	if da != 0 {
		goto bn
	}
	an = am
bo:
	de = base.B2i32(d < dd) & base.B2i32(dd < base.I32_extend8_s(an))
	if de != 0 {
		goto bp
	}
	df = db
bq:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	dh = base.I32_extend8_s(dg)
	if de != 0 {
		goto br
	}
	ao = an
bs:
	di = base.B2i32(d < dh) & base.B2i32(dh < base.I32_extend8_s(ao))
	if di != 0 {
		goto bt
	}
	dj = df
bu:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	dl = base.I32_extend8_s(dk)
	if di != 0 {
		goto bv
	}
	ap = ao
bw:
	dm = base.B2i32(d < dl) & base.B2i32(dl < base.I32_extend8_s(ap))
	if dm != 0 {
		goto bx
	}
	dn = dj
by:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(b)+122)))
	dp = base.I32_extend8_s(do)
	if dm != 0 {
		goto bz
	}
	aq = ap
bA:
	dq = base.B2i32(d < dp) & base.B2i32(dp < base.I32_extend8_s(aq))
	if dq != 0 {
		goto bB
	}
	ar = dn
bC:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(b)+123)))
	dr = base.I32_extend8_s(ha)
	if dq != 0 {
		goto bD
	}
	ds = aq
bE:
	if dr < base.I32_extend8_s(ds) {
		goto bF
	}
	dt = ar
bG:
	if d < dr {
		goto bH
	}
	as = ar
bI:
	if 0 <= as {
		goto bJ
	}
bK:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	hc = hb + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(hc)
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	at = hd
	goto B
ad:
	V = b1
	goto ae
af:
	b5 = 1
	goto ag
ah:
	W = b2
	goto ai
aj:
	b9 = 2
	goto ak
al:
	X = b6
	goto am
an:
	cd = 3
	goto ao
ap:
	Y = ca
	goto aq
ar:
	ch = 4
	goto as
at:
	Z = ce
	goto au
av:
	cl = 5
	goto aw
ax:
	aa = ci
	goto ay
az:
	cp = 6
	goto aA
aB:
	ab = cm
	goto aC
aD:
	ct = 7
	goto aE
aF:
	ac = cq
	goto aG
aH:
	cx = 8
	goto aI
aJ:
	ad = cu
	goto aK
aL:
	cB = 9
	goto aM
aN:
	ae = cy
	goto aO
aP:
	cF = 10
	goto aQ
aR:
	af = cC
	goto aS
aT:
	cJ = 11
	goto aU
aV:
	ag = cG
	goto aW
aX:
	cN = 12
	goto aY
aZ:
	ah = cK
	goto a0
a1:
	cR = 13
	goto a2
a3:
	ai = cO
	goto a4
a5:
	cV = 14
	goto a6
a7:
	aj = cS
	goto a8
a9:
	cZ = 15
	goto ba
bb:
	ak = cW
	goto bc
bd:
	c3 = 16
	goto be
bf:
	al = c0
	goto bg
bh:
	c7 = 17
	goto bi
bj:
	am = c4
	goto bk
bl:
	db = 18
	goto bm
bn:
	an = c8
	goto bo
bp:
	df = 19
	goto bq
br:
	ao = dc
	goto bs
bt:
	dj = 20
	goto bu
bv:
	ap = dg
	goto bw
bx:
	dn = 21
	goto by
bz:
	aq = dk
	goto bA
bB:
	ar = 22
	goto bC
bD:
	ds = do
	goto bE
bF:
	dt = 23
	goto bG
bH:
	as = dt
	goto bI
bJ:
	du = 1
	dv = d + du
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(dv)
	*(*uint8)(unsafe.Add(a, uint32(as+(b+100)))) = uint8(dv)
	dw = b0 - du
	if dw != 0 {
		b0 = dw
		goto ac
	}
	goto bK
C:
	hf = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(hf)
	dy = 24
bL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	e = base.I32_extend8_s(hg)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	hh = base.B2i32(base.I32_extend8_s(w) <= e)
	dz = 127
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+101)))
	dB = base.I32_extend8_s(dA)
	if base.I32_extend8_s(w) <= e {
		goto bM
	}
	av = w
bN:
	dC = base.B2i32(e < dB) & base.B2i32(dB < base.I32_extend8_s(av))
	if dC != 0 {
		goto bO
	}
	dD = 0 - (hh | base.B2i32(w == dz))
bP:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+102)))
	dF = base.I32_extend8_s(dE)
	if dC != 0 {
		goto bQ
	}
	aw = av
bR:
	dG = base.B2i32(e < dF) & base.B2i32(dF < base.I32_extend8_s(aw))
	if dG != 0 {
		goto bS
	}
	dH = dD
bT:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+103)))
	dJ = base.I32_extend8_s(dI)
	if dG != 0 {
		goto bU
	}
	ax = aw
bV:
	dK = base.B2i32(e < dJ) & base.B2i32(dJ < base.I32_extend8_s(ax))
	if dK != 0 {
		goto bW
	}
	dL = dH
bX:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	dN = base.I32_extend8_s(dM)
	if dK != 0 {
		goto bY
	}
	ay = ax
bZ:
	dO = base.B2i32(e < dN) & base.B2i32(dN < base.I32_extend8_s(ay))
	if dO != 0 {
		goto b0
	}
	dP = dL
b1:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	dR = base.I32_extend8_s(dQ)
	if dO != 0 {
		goto b2
	}
	az = ay
b3:
	dS = base.B2i32(e < dR) & base.B2i32(dR < base.I32_extend8_s(az))
	if dS != 0 {
		goto b4
	}
	dT = dP
b5:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+106)))
	dV = base.I32_extend8_s(dU)
	if dS != 0 {
		goto b6
	}
	aA = az
b7:
	dW = base.B2i32(e < dV) & base.B2i32(dV < base.I32_extend8_s(aA))
	if dW != 0 {
		goto b8
	}
	dX = dT
b9:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	dZ = base.I32_extend8_s(dY)
	if dW != 0 {
		goto ca
	}
	aB = aA
cb:
	d0 = base.B2i32(e < dZ) & base.B2i32(dZ < base.I32_extend8_s(aB))
	if d0 != 0 {
		goto cc
	}
	d1 = dX
cd:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	d3 = base.I32_extend8_s(d2)
	if d0 != 0 {
		goto ce
	}
	aC = aB
cf:
	d4 = base.B2i32(e < d3) & base.B2i32(d3 < base.I32_extend8_s(aC))
	if d4 != 0 {
		goto cg
	}
	d5 = d1
ch:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+109)))
	d7 = base.I32_extend8_s(d6)
	if d4 != 0 {
		goto ci
	}
	aD = aC
cj:
	d8 = base.B2i32(e < d7) & base.B2i32(d7 < base.I32_extend8_s(aD))
	if d8 != 0 {
		goto ck
	}
	d9 = d5
cl:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b)+110)))
	eb = base.I32_extend8_s(ea)
	if d8 != 0 {
		goto cm
	}
	aE = aD
cn:
	ec = base.B2i32(e < eb) & base.B2i32(eb < base.I32_extend8_s(aE))
	if ec != 0 {
		goto co
	}
	ed = d9
cp:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b)+111)))
	ef = base.I32_extend8_s(ee)
	if ec != 0 {
		goto cq
	}
	aF = aE
cr:
	eg = base.B2i32(e < ef) & base.B2i32(ef < base.I32_extend8_s(aF))
	if eg != 0 {
		goto cs
	}
	eh = ed
ct:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	ej = base.I32_extend8_s(ei)
	if eg != 0 {
		goto cu
	}
	aG = aF
cv:
	ek = base.B2i32(e < ej) & base.B2i32(ej < base.I32_extend8_s(aG))
	if ek != 0 {
		goto cw
	}
	el = eh
cx:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	en = base.I32_extend8_s(em)
	if ek != 0 {
		goto cy
	}
	aH = aG
cz:
	eo = base.B2i32(e < en) & base.B2i32(en < base.I32_extend8_s(aH))
	if eo != 0 {
		goto cA
	}
	ep = el
cB:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	er = base.I32_extend8_s(eq)
	if eo != 0 {
		goto cC
	}
	aI = aH
cD:
	es = base.B2i32(e < er) & base.B2i32(er < base.I32_extend8_s(aI))
	if es != 0 {
		goto cE
	}
	et = ep
cF:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	ev = base.I32_extend8_s(eu)
	if es != 0 {
		goto cG
	}
	aJ = aI
cH:
	ew = base.B2i32(e < ev) & base.B2i32(ev < base.I32_extend8_s(aJ))
	if ew != 0 {
		goto cI
	}
	ex = et
cJ:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	ez = base.I32_extend8_s(ey)
	if ew != 0 {
		goto cK
	}
	aK = aJ
cL:
	eA = base.B2i32(e < ez) & base.B2i32(ez < base.I32_extend8_s(aK))
	if eA != 0 {
		goto cM
	}
	eB = ex
cN:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+117)))
	eD = base.I32_extend8_s(eC)
	if eA != 0 {
		goto cO
	}
	aL = aK
cP:
	eE = base.B2i32(e < eD) & base.B2i32(eD < base.I32_extend8_s(aL))
	if eE != 0 {
		goto cQ
	}
	eF = eB
cR:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+118)))
	eH = base.I32_extend8_s(eG)
	if eE != 0 {
		goto cS
	}
	aM = aL
cT:
	eI = base.B2i32(e < eH) & base.B2i32(eH < base.I32_extend8_s(aM))
	if eI != 0 {
		goto cU
	}
	eJ = eF
cV:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+119)))
	eL = base.I32_extend8_s(eK)
	if eI != 0 {
		goto cW
	}
	aN = aM
cX:
	eM = base.B2i32(e < eL) & base.B2i32(eL < base.I32_extend8_s(aN))
	if eM != 0 {
		goto cY
	}
	eN = eJ
cZ:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	eP = base.I32_extend8_s(eO)
	if eM != 0 {
		goto c0
	}
	aO = aN
c1:
	eQ = base.B2i32(e < eP) & base.B2i32(eP < base.I32_extend8_s(aO))
	if eQ != 0 {
		goto c2
	}
	eR = eN
c3:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	eT = base.I32_extend8_s(eS)
	if eQ != 0 {
		goto c4
	}
	aP = aO
c5:
	eU = base.B2i32(e < eT) & base.B2i32(eT < base.I32_extend8_s(aP))
	if eU != 0 {
		goto c6
	}
	eV = eR
c7:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+122)))
	eX = base.I32_extend8_s(eW)
	if eU != 0 {
		goto c8
	}
	aQ = aP
c9:
	eY = base.B2i32(e < eX) & base.B2i32(eX < base.I32_extend8_s(aQ))
	if eY != 0 {
		goto da
	}
	aR = eV
db:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+123)))
	eZ = base.I32_extend8_s(hi)
	if eY != 0 {
		goto dc
	}
	e0 = aQ
dd:
	if eZ < base.I32_extend8_s(e0) {
		goto de
	}
	e1 = aR
df:
	if e < eZ {
		goto dg
	}
	aS = aR
dh:
	if 0 <= aS {
		goto di
	}
dj:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	hk = hj + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(hk)
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	aT = hm
	aU = hl & -12
	goto D
bM:
	av = dz
	goto bN
bO:
	dD = 1
	goto bP
bQ:
	aw = dA
	goto bR
bS:
	dH = 2
	goto bT
bU:
	ax = dE
	goto bV
bW:
	dL = 3
	goto bX
bY:
	ay = dI
	goto bZ
b0:
	dP = 4
	goto b1
b2:
	az = dM
	goto b3
b4:
	dT = 5
	goto b5
b6:
	aA = dQ
	goto b7
b8:
	dX = 6
	goto b9
ca:
	aB = dU
	goto cb
cc:
	d1 = 7
	goto cd
ce:
	aC = dY
	goto cf
cg:
	d5 = 8
	goto ch
ci:
	aD = d2
	goto cj
ck:
	d9 = 9
	goto cl
cm:
	aE = d6
	goto cn
co:
	ed = 10
	goto cp
cq:
	aF = ea
	goto cr
cs:
	eh = 11
	goto ct
cu:
	aG = ee
	goto cv
cw:
	el = 12
	goto cx
cy:
	aH = ei
	goto cz
cA:
	ep = 13
	goto cB
cC:
	aI = em
	goto cD
cE:
	et = 14
	goto cF
cG:
	aJ = eq
	goto cH
cI:
	ex = 15
	goto cJ
cK:
	aK = eu
	goto cL
cM:
	eB = 16
	goto cN
cO:
	aL = ey
	goto cP
cQ:
	eF = 17
	goto cR
cS:
	aM = eC
	goto cT
cU:
	eJ = 18
	goto cV
cW:
	aN = eG
	goto cX
cY:
	eN = 19
	goto cZ
c0:
	aO = eK
	goto c1
c2:
	eR = 20
	goto c3
c4:
	aP = eO
	goto c5
c6:
	eV = 21
	goto c7
c8:
	aQ = eS
	goto c9
da:
	aR = 22
	goto db
dc:
	e0 = eW
	goto dd
de:
	e1 = 23
	goto df
dg:
	aS = e1
	goto dh
di:
	e2 = 1
	e3 = e + e2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(e3)
	*(*uint8)(unsafe.Add(a, uint32(aS+(b+100)))) = uint8(e3)
	e4 = dy - e2
	if e4 != 0 {
		dy = e4
		goto bL
	}
	goto dj
E:
	hn = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(hn)
	e6 = 24
dk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	f = base.I32_extend8_s(ho)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	hp = base.B2i32(base.I32_extend8_s(x) <= f)
	e7 = 127
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+101)))
	e9 = base.I32_extend8_s(e8)
	if base.I32_extend8_s(x) <= f {
		goto dl
	}
	aW = x
dm:
	fa = base.B2i32(f < e9) & base.B2i32(e9 < base.I32_extend8_s(aW))
	if fa != 0 {
		goto dn
	}
	fb = 0 - (hp | base.B2i32(x == e7))
do:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+102)))
	fd = base.I32_extend8_s(fc)
	if fa != 0 {
		goto dp
	}
	aX = aW
dq:
	fe = base.B2i32(f < fd) & base.B2i32(fd < base.I32_extend8_s(aX))
	if fe != 0 {
		goto dr
	}
	ff = fb
ds:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+103)))
	fh = base.I32_extend8_s(fg)
	if fe != 0 {
		goto dt
	}
	aY = aX
du:
	fi = base.B2i32(f < fh) & base.B2i32(fh < base.I32_extend8_s(aY))
	if fi != 0 {
		goto dv
	}
	fj = ff
dw:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	fl = base.I32_extend8_s(fk)
	if fi != 0 {
		goto dx
	}
	aZ = aY
dy:
	fm = base.B2i32(f < fl) & base.B2i32(fl < base.I32_extend8_s(aZ))
	if fm != 0 {
		goto dz
	}
	fn = fj
dA:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	fp = base.I32_extend8_s(fo)
	if fm != 0 {
		goto dB
	}
	a0 = aZ
dC:
	fq = base.B2i32(f < fp) & base.B2i32(fp < base.I32_extend8_s(a0))
	if fq != 0 {
		goto dD
	}
	fr = fn
dE:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+106)))
	ft = base.I32_extend8_s(fs)
	if fq != 0 {
		goto dF
	}
	a1 = a0
dG:
	fu = base.B2i32(f < ft) & base.B2i32(ft < base.I32_extend8_s(a1))
	if fu != 0 {
		goto dH
	}
	fv = fr
dI:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	fx = base.I32_extend8_s(fw)
	if fu != 0 {
		goto dJ
	}
	a2 = a1
dK:
	fy = base.B2i32(f < fx) & base.B2i32(fx < base.I32_extend8_s(a2))
	if fy != 0 {
		goto dL
	}
	fz = fv
dM:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	fB = base.I32_extend8_s(fA)
	if fy != 0 {
		goto dN
	}
	a3 = a2
dO:
	fC = base.B2i32(f < fB) & base.B2i32(fB < base.I32_extend8_s(a3))
	if fC != 0 {
		goto dP
	}
	fD = fz
dQ:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+109)))
	fF = base.I32_extend8_s(fE)
	if fC != 0 {
		goto dR
	}
	a4 = a3
dS:
	fG = base.B2i32(f < fF) & base.B2i32(fF < base.I32_extend8_s(a4))
	if fG != 0 {
		goto dT
	}
	fH = fD
dU:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+110)))
	fJ = base.I32_extend8_s(fI)
	if fG != 0 {
		goto dV
	}
	a5 = a4
dW:
	fK = base.B2i32(f < fJ) & base.B2i32(fJ < base.I32_extend8_s(a5))
	if fK != 0 {
		goto dX
	}
	fL = fH
dY:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+111)))
	fN = base.I32_extend8_s(fM)
	if fK != 0 {
		goto dZ
	}
	a6 = a5
d0:
	fO = base.B2i32(f < fN) & base.B2i32(fN < base.I32_extend8_s(a6))
	if fO != 0 {
		goto d1
	}
	fP = fL
d2:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	fR = base.I32_extend8_s(fQ)
	if fO != 0 {
		goto d3
	}
	a7 = a6
d4:
	fS = base.B2i32(f < fR) & base.B2i32(fR < base.I32_extend8_s(a7))
	if fS != 0 {
		goto d5
	}
	fT = fP
d6:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	fV = base.I32_extend8_s(fU)
	if fS != 0 {
		goto d7
	}
	a8 = a7
d8:
	fW = base.B2i32(f < fV) & base.B2i32(fV < base.I32_extend8_s(a8))
	if fW != 0 {
		goto d9
	}
	fX = fT
ea:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	fZ = base.I32_extend8_s(fY)
	if fW != 0 {
		goto eb
	}
	a9 = a8
ec:
	f0 = base.B2i32(f < fZ) & base.B2i32(fZ < base.I32_extend8_s(a9))
	if f0 != 0 {
		goto ed
	}
	f1 = fX
ee:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	f3 = base.I32_extend8_s(f2)
	if f0 != 0 {
		goto ef
	}
	ba = a9
eg:
	f4 = base.B2i32(f < f3) & base.B2i32(f3 < base.I32_extend8_s(ba))
	if f4 != 0 {
		goto eh
	}
	f5 = f1
ei:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	f7 = base.I32_extend8_s(f6)
	if f4 != 0 {
		goto ej
	}
	bb = ba
ek:
	f8 = base.B2i32(f < f7) & base.B2i32(f7 < base.I32_extend8_s(bb))
	if f8 != 0 {
		goto el
	}
	f9 = f5
em:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(b)+117)))
	gb = base.I32_extend8_s(ga)
	if f8 != 0 {
		goto en
	}
	bc = bb
eo:
	gc = base.B2i32(f < gb) & base.B2i32(gb < base.I32_extend8_s(bc))
	if gc != 0 {
		goto ep
	}
	gd = f9
eq:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(b)+118)))
	gf = base.I32_extend8_s(ge)
	if gc != 0 {
		goto er
	}
	bd = bc
es:
	gg = base.B2i32(f < gf) & base.B2i32(gf < base.I32_extend8_s(bd))
	if gg != 0 {
		goto et
	}
	gh = gd
eu:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+119)))
	gj = base.I32_extend8_s(gi)
	if gg != 0 {
		goto ev
	}
	be = bd
ew:
	gk = base.B2i32(f < gj) & base.B2i32(gj < base.I32_extend8_s(be))
	if gk != 0 {
		goto ex
	}
	gl = gh
ey:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	gn = base.I32_extend8_s(gm)
	if gk != 0 {
		goto ez
	}
	bf = be
eA:
	gp = base.B2i32(f < gn) & base.B2i32(gn < base.I32_extend8_s(bf))
	if gp != 0 {
		goto eB
	}
	gq = gl
eC:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	gs = base.I32_extend8_s(gr)
	if gp != 0 {
		goto eD
	}
	bg = bf
eE:
	gt = base.B2i32(f < gs) & base.B2i32(gs < base.I32_extend8_s(bg))
	if gt != 0 {
		goto eF
	}
	gu = gq
eG:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+122)))
	gw = base.I32_extend8_s(gv)
	if gt != 0 {
		goto eH
	}
	bh = bg
eI:
	gx = base.B2i32(f < gw) & base.B2i32(gw < base.I32_extend8_s(bh))
	if gx != 0 {
		goto eJ
	}
	bi = gu
eK:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+123)))
	gy = base.I32_extend8_s(hq)
	if gx != 0 {
		goto eL
	}
	gz = bh
eM:
	if gy < base.I32_extend8_s(gz) {
		goto eN
	}
	gA = bi
eO:
	if f < gy {
		goto eP
	}
	bj = bi
eQ:
	if 0 <= bj {
		goto eR
	}
eS:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	hs = hr + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(hs)
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	bk = hu
	gE = ht
	goto F
dl:
	aW = e7
	goto dm
dn:
	fb = 1
	goto do
dp:
	aX = e8
	goto dq
dr:
	ff = 2
	goto ds
dt:
	aY = fc
	goto du
dv:
	fj = 3
	goto dw
dx:
	aZ = fg
	goto dy
dz:
	fn = 4
	goto dA
dB:
	a0 = fk
	goto dC
dD:
	fr = 5
	goto dE
dF:
	a1 = fo
	goto dG
dH:
	fv = 6
	goto dI
dJ:
	a2 = fs
	goto dK
dL:
	fz = 7
	goto dM
dN:
	a3 = fw
	goto dO
dP:
	fD = 8
	goto dQ
dR:
	a4 = fA
	goto dS
dT:
	fH = 9
	goto dU
dV:
	a5 = fE
	goto dW
dX:
	fL = 10
	goto dY
dZ:
	a6 = fI
	goto d0
d1:
	fP = 11
	goto d2
d3:
	a7 = fM
	goto d4
d5:
	fT = 12
	goto d6
d7:
	a8 = fQ
	goto d8
d9:
	fX = 13
	goto ea
eb:
	a9 = fU
	goto ec
ed:
	f1 = 14
	goto ee
ef:
	ba = fY
	goto eg
eh:
	f5 = 15
	goto ei
ej:
	bb = f2
	goto ek
el:
	f9 = 16
	goto em
en:
	bc = f6
	goto eo
ep:
	gd = 17
	goto eq
er:
	bd = ga
	goto es
et:
	gh = 18
	goto eu
ev:
	be = ge
	goto ew
ex:
	gl = 19
	goto ey
ez:
	bf = gi
	goto eA
eB:
	gq = 20
	goto eC
eD:
	bg = gm
	goto eE
eF:
	gu = 21
	goto eG
eH:
	bh = gr
	goto eI
eJ:
	bi = 22
	goto eK
eL:
	gz = gv
	goto eM
eN:
	gA = 23
	goto eO
eP:
	bj = gA
	goto eQ
eR:
	gB = 1
	gC = f + gB
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(gC)
	*(*uint8)(unsafe.Add(a, uint32(bj+(b+100)))) = uint8(gC)
	gD = e6 - gB
	if gD != 0 {
		e6 = gD
		goto dk
	}
	goto eS
G:
	hB = *(*int32)(unsafe.Add(a, uint32(b)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+124))
	m.StepsLeft = c - 1
	m.T0[hC].(func(*base.Module, int32, int32))(m, b, l1)
	a = m.M
	c = m.StepsLeft
	gH = 0
	hD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gH < hD {
		o = gH
		goto b
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if gI&20 == 4 {
		goto eT
	}
	gJ = -12
eU:
	gK = gJ&gI | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(gK)
	gL = 0
	hE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gL < hE {
		o = gL
		goto b
	}
	gM = gK
	goto H
eT:
	gJ = -10
	goto eU
I:
	hF = *(*int32)(unsafe.Add(a, uint32(b)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+128))
	m.StepsLeft = c - 1
	m.T0[hG].(func(*base.Module, int32, int32))(m, b, l1)
	a = m.M
	c = m.StepsLeft
	gN = 0
	hH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gN < hH {
		o = gN
		goto b
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	hJ = hI | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(hJ)
	gO = 0
	hK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gO < hK {
		o = gO
		goto b
	}
	goto J
K:
	hO = *(*int32)(unsafe.Add(a, uint32(b)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+124))
	m.StepsLeft = c - 1
	m.T0[hP].(func(*base.Module, int32, int32))(m, b, l1)
	a = m.M
	c = m.StepsLeft
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < hQ {
		g = y
		goto a
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if gQ&20 == 4 {
		goto eV
	}
	gR = -12
eW:
	gS = gR&gQ | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(gS)
	bl = 0
	hR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bl < hR {
		g = bl
		goto a
	}
	bm = bl
	gT = gS
	goto L
eV:
	gR = -10
	goto eW
M:
	hS = *(*int32)(unsafe.Add(a, uint32(b)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+128))
	m.StepsLeft = c - 1
	m.T0[hT].(func(*base.Module, int32, int32))(m, b, l1)
	a = m.M
	c = m.StepsLeft
	hU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < hU {
		g = bm
		goto a
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	hW = hV | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(hW)
	hX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < hX {
		g = bm
		goto a
	}
	goto f
	goto f
}
func Fn9228(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c, f, x, S, T, y, U, z, V, i, A, W, k, l, X int32
	var g, n, B, o, C, Y, Z, D, aa, j, E, ab, p, q, ac, h int32
	var r, F, s, G, ad, d, ae, af, ag, ah, H, I, ai, t, aj, ak int32
	var al, am, an, ao, ap, e, aq, J, K, ar, u, as, L, at, au, av int32
	var aw, ax, ay, az int32
	var aA, N, O, v, P, Q, w float64
	_, _, _ = an, ao, ax
	R = m.G0
	c = R - 256
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(x-4)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if T == 25873916 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	e = m.T0[ap].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aq {
		goto a
	}
	P = float64(1.838821689216e+17)
	if base.F64_gt(l1, P) != 0 {
		goto i
	}
	Q = float64(-1.84303902528e+17)
	if base.F64_lt(l1, Q) != 0 {
		goto j
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807) {
		goto k
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+140)))
	u = ar
	w = l1
f:
	*(*float64)(unsafe.Add(a, uint32(e)+128)) = w
	as = u&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(e)+140)) = uint8(as)
	L = 0
	base.MemoryFill(m, e+4, L, int32(120))
	at = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+124)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l4)))
	if L < au {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+36))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
a:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 256
	m.StepsLeft = b
	return l2
h:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 0
	U = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25857564
	z = c + 160
	V = m.G0
	i = V - 32
	m.G0 = i
	A = *(*int32)(unsafe.Add(a, _consts[101]))
	if A == 0 {
		goto l
	}
	k = A
m:
	if z == k {
		goto n
	}
	l = c + 164
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if X != 2 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if g == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = 0
	if base.B2i32(n == B)|base.B2i32(n == 25542640) == B {
		goto o
	}
p:
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = 0
	if base.B2i32(o == C)|base.B2i32(o == 25542640) == C {
		goto q
	}
r:
	if g == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
c:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(Y)
	m.StepsLeft = b - 1
	Fn8478(m, l, k+4)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = i + 32
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+200)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 25543456
	D = c + 196
	aa = m.G0
	j = aa - 32
	m.G0 = j
	E = *(*int32)(unsafe.Add(a, _consts[101]))
	if E == 0 {
		goto s
	}
	p = E
t:
	if D == p {
		goto u
	}
	q = c + 200
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ac != 2 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if h == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	F = 0
	if base.B2i32(r == F)|base.B2i32(r == 25542640) == F {
		goto v
	}
w:
	s = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = 0
	if base.B2i32(s == G)|base.B2i32(s == 25542640) == G {
		goto x
	}
y:
	if h == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
d:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ad)
	m.StepsLeft = b - 1
	Fn8478(m, q, p+4)
	a = m.M
	b = m.StepsLeft
u:
	m.G0 = j + 32
	m.StepsLeft = b - 1
	d = Fn8960(m, c, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = 25873188
	aA = *(*float64)(unsafe.Add(a, uint32(f)+232))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+240))
	af = *(*int32)(unsafe.Add(a, uint32(f)+244))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+248)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+249)))
	*(*uint8)(unsafe.Add(a, uint32(d)+249)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(d)+248)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = ae
	*(*float64)(unsafe.Add(a, uint32(d)+232)) = aA
	N = float64(1.838821689216e+17)
	if base.F64_gt(l1, N) != 0 {
		goto z
	}
	O = float64(-1.84303902528e+17)
	if base.F64_lt(l1, O) != 0 {
		goto A
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807) {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	t = ai
	v = l1
g:
	aj = t&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = v
	base.MemoryFill(m, d+4, int32(0), int32(120))
	ak = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+36))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b - 1
	ao = Fn8959(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	m.StepsLeft = b - 1
	W = Fn8475(m, i+28)
	a = m.M
	b = m.StepsLeft
	k = W
	goto m
o:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	m.StepsLeft = b - 1
	ab = Fn8475(m, j+28)
	a = m.M
	b = m.StepsLeft
	p = ab
	goto t
v:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if H&16 != 0 {
		t = H
		v = N
		goto g
	}
	goto e
A:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if I&16 != 0 {
		t = I
		v = O
		goto g
	}
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
i:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+140)))
	if J&16 != 0 {
		u = J
		w = P
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+140)))
	if K&16 != 0 {
		u = K
		w = Q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
}
func Fn9401(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, L, d, e, N, c, O, f, k, s, l, t, P, n, o, Q int32
	var g, R, S, T, u, v, U, p, V, w, W, x, X, y, Y, Z int32
	var aa, z, A, B, q, ab, ac, ad, C, D, E, F, ae, af, ag, ah int32
	var ai, aj, i, ak int32
	var G, H, I, al, am, an int64
	var J, j, K, r, ao float64
	_, _ = R, ak
	h = 0
	L = m.G0
	d = L - 288
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = h
	m.StepsLeft = b - 1
	e = Fn8485(m, d+8, 8402391, h, h, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	N = Fn10589(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn8957(m, d+48, N, e, d+284)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = 25543456
	*(*int32)(unsafe.Add(a, uint32(c))) = 25874032
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if O != 2 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = 0
	if base.B2i32(k == s)|base.B2i32(k == 25542640) == s {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = 0
	if base.B2i32(l == t)|base.B2i32(l == 25542640) == t {
		goto h
	}
i:
	if f == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
b:
	P = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if P <= 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	ak = Fn8959(m, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 288
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	n = 0
	o = d + 8
	Q = m.G0
	g = Q - 16
	m.G0 = g
	if o != 0 {
		goto l
	}
m:
	m.G0 = g + 16
	al = *(*int64)(unsafe.Add(a, uint32(d)+16))
	am = base.I64_div_s(al, int64(1000))
	T = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if 0 < T {
		goto a
	}
	J = float64(1.838821689216e+17)
	an = *(*int64)(unsafe.Add(a, uint32(d)+8))
	j = base.F64_convert_i64_s(am + an*1000)
	if base.F64_gt(j, J) != 0 {
		goto n
	}
	K = float64(-1.84303902528e+17)
	if base.F64_lt(j, K) != 0 {
		goto o
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	p = U
	r = j
e:
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = r
	V = p&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(V)
	w = 0
	base.MemoryFill(m, c+4, w, int32(120))
	W = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(W)
	x = d + 284
	m.StepsLeft = b - 1
	Fn8980(m, c, 1, -80, x)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if w < X {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if y&1 == 0 {
		goto p
	}
	q = y
q:
	ao = *(*float64)(unsafe.Add(a, uint32(c)+128))
	*(*float64)(unsafe.Add(a, _consts[103])) = ao
	if q&1 == 0 {
		goto r
	}
	F = q
s:
	if F&2 == 0 {
		goto t
	}
u:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = aj
d:
	*(*int32)(unsafe.Add(a, _consts[104])) = i
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	m.StepsLeft = b - 1
	R = Fn918(m, 0, 1000, g+8)
	a = m.M
	b = m.StepsLeft
	G = *(*int64)(unsafe.Add(a, uint32(g)+8))
	H = 1000000000
	I = base.I64_div_u_s(G, H)
	*(*int64)(unsafe.Add(a, uint32(o))) = I
	S = base.I32_div_u_s(base.I32_wrap_i64(G-I*H), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(S)
	goto m
a:
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	i = n
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = 1
	goto a
n:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if u&16 == 0 {
		goto c
	}
	p = u
	r = J
	goto e
o:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if v&16 != 0 {
		p = v
		r = K
		goto e
	}
	goto c
p:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+124))
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32, int32))(m, c, x)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if 0 < aa {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if z&20 == 4 {
		goto v
	}
	A = -12
w:
	B = A&z | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(B)
	q = B
	goto q
v:
	A = -10
	goto w
r:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+124))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32))(m, c, d+284)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if 0 < ad {
		i = n
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if C&20 == 4 {
		goto x
	}
	D = -12
y:
	E = D&C | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(E)
	F = E
	goto s
x:
	D = -10
	goto y
t:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32, int32))(m, c, d+284)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if 0 < ag {
		i = n
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	ai = ah | 6
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(ai)
	goto u
}
func Fn9547(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, c, h, ae, af, ag, ah, ai, A, aj, B, ak, C, al, am int32
	var D, an, E, ao, F, ap, aq, G, ar, H, as, I, at, au, J, av int32
	var K, aw, L, ax, f, i, N, j, O, k, l, g, ay, P, az, n int32
	var aA, aB, o, d, p, Q, R, q, S, T, aC, r, U, aD, s, V int32
	var aE, W, t, e, u, X, Y, v, Z, aa, aF, w, ab, aG, x, ac int32
	var aH, ad int32
	_ = ag
	y = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if y == 0 {
	} else {
		m.StepsLeft = b - 1
		z = Fn9543(m, y)
		a = m.M
		b = m.StepsLeft
		if z == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, z)
			a = m.M
			b = m.StepsLeft
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)+2388))
		if h != 0 {
			ae = *(*int32)(unsafe.Add(a, uint32(h)))
			af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
			m.StepsLeft = b - 1
			m.T0[af].(func(*base.Module, int32))(m, h)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		m.StepsLeft = b - 1
		ag = Fn9544(m, c+268)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+200)) = 25837860
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25886168
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+204)))
		if ah&4 == 0 {
		} else {
			ai = *(*int32)(unsafe.Add(a, uint32(c)+216))
			A = ai - 4
			aj = *(*int32)(unsafe.Add(a, uint32(A)))
			B = aj - 1
			*(*int32)(unsafe.Add(a, uint32(A))) = B
			if B != 0 {
			} else {
				ak = *(*int32)(unsafe.Add(a, uint32(c)+216))
				C = ak - 4
				if C == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, C)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(c)+136)) = 25837860
		al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
		if al&4 == 0 {
		} else {
			am = *(*int32)(unsafe.Add(a, uint32(c)+152))
			D = am - 4
			an = *(*int32)(unsafe.Add(a, uint32(D)))
			E = an - 1
			*(*int32)(unsafe.Add(a, uint32(D))) = E
			if E != 0 {
			} else {
				ao = *(*int32)(unsafe.Add(a, uint32(c)+152))
				F = ao - 4
				if F == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, F)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25837860
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
		if ap&4 == 0 {
		} else {
			aq = *(*int32)(unsafe.Add(a, uint32(c)+88))
			G = aq - 4
			ar = *(*int32)(unsafe.Add(a, uint32(G)))
			H = ar - 1
			*(*int32)(unsafe.Add(a, uint32(G))) = H
			if H != 0 {
			} else {
				as = *(*int32)(unsafe.Add(a, uint32(c)+88))
				I = as - 4
				if I == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, I)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25837860
		at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
		if at&4 == 0 {
		} else {
			au = *(*int32)(unsafe.Add(a, uint32(c)+24))
			J = au - 4
			av = *(*int32)(unsafe.Add(a, uint32(J)))
			K = av - 1
			*(*int32)(unsafe.Add(a, uint32(J))) = K
			if K != 0 {
			} else {
				aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
				L = aw - 4
				if L == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, L)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 25543456
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if ax != 2 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if f == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(f)+8))
			N = 0
			if base.B2i32(i == N)|base.B2i32(i == 25542640) == N {
				m.StepsLeft = b - 1
				Fn1062(m, i)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			j = *(*int32)(unsafe.Add(a, uint32(f)+4))
			O = 0
			if base.B2i32(j == O)|base.B2i32(j == 25542640) == O {
				m.StepsLeft = b - 1
				Fn1062(m, j)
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if k != 0 {
		if k != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, k)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if l != 0 {
		if l != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, l)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if g == 0 {
	} else {
		ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
		if ay == 0 {
		} else {
			P = *(*int32)(unsafe.Add(a, uint32(g)))
			if P == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, P)
				a = m.M
				b = m.StepsLeft
			}
		}
		if g == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, g)
			a = m.M
			b = m.StepsLeft
		}
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	switch az - 1 {
	case 0, 1:
		n = *(*int32)(unsafe.Add(a, uint32(l0)+116))
		if n == 0 {
		} else {
			aA = *(*int32)(unsafe.Add(a, uint32(n)))
			aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
			m.StepsLeft = b - 1
			m.T0[aB].(func(*base.Module, int32))(m, n)
			a = m.M
			b = m.StepsLeft
		}
	default:
	}
	o = l0 + 28
	*(*int32)(unsafe.Add(a, uint32(o))) = 25879776
	d = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if d != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(d)+52))
		Q = 0
		if base.B2i32(p == Q)|base.B2i32(p == 25542640) == Q {
			m.StepsLeft = b - 1
			Fn1062(m, p)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		R = *(*int32)(unsafe.Add(a, uint32(d)+4))
		if 0 < R {
			q = 0
			S = R
			T = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
				r = *(*int32)(unsafe.Add(a, uint32(aC+q)))
				U = 0
				if base.B2i32(r == U)|base.B2i32(r == 25542640) == U {
					m.StepsLeft = b - 1
					Fn1062(m, r)
					a = m.M
					b = m.StepsLeft
					aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
					s = aD
				} else {
					s = S
				}
				V = T + 1
				if V < s {
					q = q + 4
					S = s
					T = V
					continue
				}
				break
				break
			}
		} else {
		}
		aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
		if aE == 0 {
		} else {
			W = *(*int32)(unsafe.Add(a, uint32(d)+8))
			if W == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, W)
				a = m.M
				b = m.StepsLeft
			}
		}
		if d != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, d)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	} else {
	}
	t = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(t))) = 25879776
	e = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if e != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(e)+52))
		X = 0
		if base.B2i32(u == X)|base.B2i32(u == 25542640) == X {
			m.StepsLeft = b - 1
			Fn1062(m, u)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
		if 0 < Y {
			v = 0
			Z = Y
			aa = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
				w = *(*int32)(unsafe.Add(a, uint32(aF+v)))
				ab = 0
				if base.B2i32(w == ab)|base.B2i32(w == 25542640) == ab {
					m.StepsLeft = b - 1
					Fn1062(m, w)
					a = m.M
					b = m.StepsLeft
					aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
					x = aG
				} else {
					x = Z
				}
				ac = aa + 1
				if ac < x {
					v = v + 4
					Z = x
					aa = ac
					continue
				}
				break
				break
			}
		} else {
		}
		aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
		if aH == 0 {
		} else {
			ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
			if ad == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ad)
				a = m.M
				b = m.StepsLeft
			}
		}
		if e != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn9576(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ao, C, e, ap, D, aq, f, ar, g, E, F, s, G, H, as int32
	var at, I, au, h, av, J, c, p, aw, q, t, o, K, L, u, v int32
	var N, ax, w, O, ay, P, i, az, j, Q, R, x, S, T, aA, aB int32
	var U, aC, r, aD, V, W, aE, X, aF, Y, aG, Z, aH, y, aI, aa int32
	var aJ, aK, ab, aL, aM, ac, k, aN, l, ad, ae, z, af, ag, aO, aP int32
	var ah, aQ, d, ai, aj, aR, aS, ak, aT, A, al, am, aU, B, aV int32
	var aW, aX, an int64
	_ = aS
	n = 0
	ao = m.G0
	C = 16
	e = ao - C
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + C
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap != 2 {
		goto m
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aJ <= aa {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aK {
		goto a
	}
	ab = n
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+ab<<2)))
	ac = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == aN {
		goto o
	}
p:
	m.StepsLeft = b - 1
	d = Fn1061(m, 72)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto q
	}
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak + 1
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aT+ak<<2))) = d
	A = d
c:
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	am = 0
	if A|base.B2i32(am < al) == am {
		goto s
	}
	if 0 < al {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = aU + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if B < aV {
		ab = B
		goto n
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
m:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D < aq {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == ar {
		goto t
	}
u:
	m.StepsLeft = b - 1
	h = Fn1061(m, 72)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto v
	}
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z + 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aH+Z<<2))) = h
	y = h
d:
	if y != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aI {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto a
t:
	if f == 8 {
		goto x
	}
	g = f << 1
y:
	if g <= 0 {
		y = n
		goto d
	}
	E = g << 2
	if E == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	F = Fn1061(m, E)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		y = n
		goto d
	}
	s = F
A:
	if f <= 0 {
		goto e
	}
	if uint32(f) < uint32(g) {
		goto B
	}
	G = g
C:
	H = G << 2
	if H == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s, as, H)
e:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if at == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
f:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	goto u
x:
	g = 32
	goto y
z:
	s = 25542640
	goto A
B:
	G = f
	goto C
v:
	av = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	J = 8
	c = h + J
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h + 28
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	q = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if q != 0 {
		goto D
	}
	t = 8637602
E:
	m.StepsLeft = b - 1
	o = Fn1018(m, t)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto F
	}
G:
	if q != 0 {
		goto b
	}
H:
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aW
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ax <= 0 {
		goto g
	}
	w = 0
	O = p
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(ay+w)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i == az {
		goto J
	}
K:
	m.StepsLeft = b - 1
	r = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y + 1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aG+Y<<2))) = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
g:
	goto w
h:
	if o != 0 {
		goto M
	}
N:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(o+v))) = uint8(N)
	if q == N {
		goto b
	}
	goto H
D:
	t = q
	goto E
F:
	K = o + 1
	if K == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	u = Fn1061(m, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = u
	if u != 0 {
		v = u
		goto h
	}
	goto G
O:
	L = 25542640
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = L
	v = L
	goto h
M:
	base.MemoryCopy(m, v, t, o)
	goto N
J:
	if i == 8 {
		goto P
	}
	j = i << 1
Q:
	if j <= 0 {
		goto b
	}
	Q = j << 2
	if Q == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	R = Fn1061(m, Q)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto b
	}
	x = R
S:
	if i <= 0 {
		goto i
	}
	if uint32(i) < uint32(j) {
		goto T
	}
	S = j
U:
	T = S << 2
	if T == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, x, aA, T)
i:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aB == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
j:
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	goto K
P:
	j = 32
	goto Q
R:
	x = 25542640
	goto S
T:
	S = i
	goto U
L:
	aD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aD
	aX = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(r))) = aX
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V + W
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aE+V<<2))) = r
	X = O + W
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aF <= X {
		goto g
	}
	w = w + 4
	O = X
	goto I
o:
	if k == 8 {
		goto V
	}
	l = k << 1
W:
	if l <= 0 {
		A = ac
		goto c
	}
	ad = l << 2
	if ad == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	ae = Fn1061(m, ad)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		A = ac
		goto c
	}
	z = ae
Y:
	if k <= 0 {
		goto k
	}
	if uint32(k) < uint32(l) {
		goto Z
	}
	af = l
aa:
	ag = af << 2
	if ag == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, z, aO, ag)
k:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if aP == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ah == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
l:
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	goto p
V:
	l = 32
	goto W
X:
	z = 25542640
	goto Y
Z:
	af = k
	goto aa
q:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = an
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ai
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ai)
	aj = 8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aj
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 28
	aR = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	m.StepsLeft = b - 1
	aS = Fn9564(m, d+aj, aM, l2)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto a
}
func Fn9653(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, c, D, d, E, e, F, G, f, H, g, I, h, J, K int32
	var i, L, j, N, k, O, P, l, Q, n, R, o, S, T, p, U int32
	var q, V, r, W, X, s, Y, t, Z, u, aa, ab, v, ac, w, ad int32
	var x, ae, af, y, ag, z, ah, A int32
	*(*int32)(unsafe.Add(a, uint32(l0)+684)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = 25886640
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25884764
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25884740
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+688)))
	if B&4 == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+700))
		c = C - 4
		D = *(*int32)(unsafe.Add(a, uint32(c)))
		d = D - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		if d != 0 {
		} else {
			E = *(*int32)(unsafe.Add(a, uint32(l0)+700))
			e = E - 4
			if e == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, e)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+588)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = 25886640
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+592)))
	if F&4 == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+604))
		f = G - 4
		H = *(*int32)(unsafe.Add(a, uint32(f)))
		g = H - 1
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		if g != 0 {
		} else {
			I = *(*int32)(unsafe.Add(a, uint32(l0)+604))
			h = I - 4
			if h == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+488)) = 25886640
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+496)))
	if J&4 == 0 {
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(l0)+508))
		i = K - 4
		L = *(*int32)(unsafe.Add(a, uint32(i)))
		j = L - 1
		*(*int32)(unsafe.Add(a, uint32(i))) = j
		if j != 0 {
		} else {
			N = *(*int32)(unsafe.Add(a, uint32(l0)+508))
			k = N - 4
			if k == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = 25886640
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+400)))
	if O&4 == 0 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(l0)+412))
		l = P - 4
		Q = *(*int32)(unsafe.Add(a, uint32(l)))
		n = Q - 1
		*(*int32)(unsafe.Add(a, uint32(l))) = n
		if n != 0 {
		} else {
			R = *(*int32)(unsafe.Add(a, uint32(l0)+412))
			o = R - 4
			if o == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 25886640
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if S&4 == 0 {
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(l0)+316))
		p = T - 4
		U = *(*int32)(unsafe.Add(a, uint32(p)))
		q = U - 1
		*(*int32)(unsafe.Add(a, uint32(p))) = q
		if q != 0 {
		} else {
			V = *(*int32)(unsafe.Add(a, uint32(l0)+316))
			r = V - 4
			if r == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, r)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 25886640
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	if W&4 == 0 {
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(l0)+220))
		s = X - 4
		Y = *(*int32)(unsafe.Add(a, uint32(s)))
		t = Y - 1
		*(*int32)(unsafe.Add(a, uint32(s))) = t
		if t != 0 {
		} else {
			Z = *(*int32)(unsafe.Add(a, uint32(l0)+220))
			u = Z - 4
			if u == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, u)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 25886640
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	if aa&4 == 0 {
	} else {
		ab = *(*int32)(unsafe.Add(a, uint32(l0)+124))
		v = ab - 4
		ac = *(*int32)(unsafe.Add(a, uint32(v)))
		w = ac - 1
		*(*int32)(unsafe.Add(a, uint32(v))) = w
		if w != 0 {
		} else {
			ad = *(*int32)(unsafe.Add(a, uint32(l0)+124))
			x = ad - 4
			if x == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, x)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25886640
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ae&4 == 0 {
	} else {
		af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		y = af - 4
		ag = *(*int32)(unsafe.Add(a, uint32(y)))
		z = ag - 1
		*(*int32)(unsafe.Add(a, uint32(y))) = z
		if z != 0 {
		} else {
			ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			A = ah - 4
			if A == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, A)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn10510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, e, f, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, b, aa int32
	var c, d int32
	_ = aa
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g <= 0 {
		goto c
	}
d:
	d = -1
a:
	return d
c:
	switch l1 {
	case 0:
		d = l1
		goto a
	case 1:
		goto e
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if base.B2i32(l1 == e)&base.B2i32(f == l1) == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if l1 != h {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if l1 != i {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if l1 != j {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l1 != k {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l1 != l {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l1 != n {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l1 != o {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l1 != p {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l1 != q {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l1 != r {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l1 != s {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 != t {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l1 != u {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l1 != v {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 != w {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 != x {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l1 != y {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l1 != z {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 != A {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l1 != B {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 != C {
		goto A
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if D == l1 {
		goto b
	}
	return 2
e:
	return 12
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto d
B:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == E {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 == F {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l1 == G {
		goto E
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 == H {
		goto F
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l1 == I {
		goto G
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l1 == J {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 == K {
		goto I
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 == L {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l1 == N {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l1 == O {
		goto L
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 == P {
		goto M
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l1 == Q {
		goto N
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l1 == R {
		goto O
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l1 == S {
		goto P
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l1 == T {
		goto Q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l1 == U {
		goto R
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l1 == V {
		goto S
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l1 == W {
		goto T
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l1 == X {
		goto U
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if l1 == Y {
		goto V
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if l1 == Z {
		goto W
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aa = base.B2i32(b == l1)
	if b == l1 {
		goto X
	}
	c = 23
Y:
	if b == l1 {
		goto Z
	}
	if l1 == f {
		d = c
		goto a
	}
	goto b
f:
	if l1 != e {
		goto B
	}
	return 0
g:
	return 23
h:
	return 22
i:
	return 21
j:
	return 20
k:
	return 19
l:
	return 18
m:
	return 17
n:
	return 16
o:
	return 15
p:
	return 14
q:
	return 13
r:
	return 12
s:
	return 11
t:
	return 10
u:
	return 9
v:
	return 8
w:
	return 7
x:
	return 6
y:
	return 5
z:
	return 4
A:
	return 3
C:
	return 1
D:
	return 2
E:
	return 3
F:
	return 4
G:
	return 5
H:
	return 6
I:
	return 7
J:
	return 8
K:
	return 9
L:
	return 10
M:
	return 11
N:
	return 12
O:
	return 13
P:
	return 14
Q:
	return 15
R:
	return 16
S:
	return 17
T:
	return 18
U:
	return 19
V:
	return 20
W:
	return 21
X:
	c = 22
	goto Y
Z:
	return c
}
func Fn10511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, e, f, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, b, aa int32
	var c, d int32
	_ = aa
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g <= 0 {
		goto c
	}
d:
	d = -1
a:
	return d
c:
	switch l1 {
	case 0:
		d = l1
		goto a
	case 1:
		goto e
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if base.B2i32(l1 == e)&base.B2i32(f == l1) == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 != h {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 != i {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l1 != j {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 != k {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l1 != l {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l1 != n {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 != o {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 != p {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l1 != q {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l1 != r {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 != s {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l1 != t {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l1 != u {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l1 != v {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l1 != w {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l1 != x {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l1 != y {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l1 != z {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l1 != A {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if l1 != B {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if l1 != C {
		goto A
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if D == l1 {
		goto b
	}
	return 22
e:
	return 12
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto d
B:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if l1 == E {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if l1 == F {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if l1 == G {
		goto E
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l1 == H {
		goto F
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l1 == I {
		goto G
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l1 == J {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l1 == K {
		goto I
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l1 == L {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l1 == N {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l1 == O {
		goto L
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l1 == P {
		goto M
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 == Q {
		goto N
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l1 == R {
		goto O
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l1 == S {
		goto P
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 == T {
		goto Q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 == U {
		goto R
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l1 == V {
		goto S
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l1 == W {
		goto T
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 == X {
		goto U
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l1 == Y {
		goto V
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 == Z {
		goto W
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = base.B2i32(b == l1)
	if b == l1 {
		goto X
	}
	c = 1
Y:
	if l1 == e {
		goto Z
	}
	if b == l1 {
		d = c
		goto a
	}
	goto b
f:
	if l1 != f {
		goto B
	}
	return 24
g:
	return 1
h:
	return 2
i:
	return 3
j:
	return 4
k:
	return 5
l:
	return 6
m:
	return 7
n:
	return 8
o:
	return 9
p:
	return 10
q:
	return 11
r:
	return 12
s:
	return 13
t:
	return 14
u:
	return 15
v:
	return 16
w:
	return 17
x:
	return 18
y:
	return 19
z:
	return 20
A:
	return 21
C:
	return 23
D:
	return 22
E:
	return 21
F:
	return 20
G:
	return 19
H:
	return 18
I:
	return 17
J:
	return 16
K:
	return 15
L:
	return 14
M:
	return 13
N:
	return 12
O:
	return 11
P:
	return 10
Q:
	return 9
R:
	return 8
S:
	return 7
T:
	return 6
U:
	return 5
V:
	return 4
W:
	return 3
X:
	c = 2
	goto Y
Z:
	return c
}
func Fn10618(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, V, aO, aP, W, X, f, aQ, aR, Y, Z, g, k, aa, ab, l int32
	var n, o, h, ac, p, q, ad, aS, ae, aT, r, s, aU, t, af, aV int32
	var ag, aW, ah, ai, u, v, w, aj, ak, al, x, am, y, an, aX, ao int32
	var aY, z, A, aZ, B, ap, a0, aq, a1, ar, as, C, D, E, at, au int32
	var av, F, aw, G, ax, a2, a3, a4, a5, ay, e, H, i, az, a6, j int32
	var aA, a7, I, J, a8, K, aB, a9, aC, ba, aD, aE, L, N, O, aF int32
	var aG, aH, P, aI, Q, R, aJ, S, T, U, aK, aL, aM, aN, c int32
	d = 0
	V = 8637602
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	switch aO {
	case 0:
		f = V
		goto b
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
k:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(k == 0)|base.B2i32(k != aa) != 0 {
		p = k
		q = aa
		goto d
	}
	ab = 1
	l = f + ab
	n = g + ab
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if h == 0 {
		p = h
		q = o
		goto d
	}
	ac = 1
	if h == o {
		l = l + ac
		n = n + ac
		goto l
	}
	p = h
	q = o
d:
	if p-q != 0 {
		goto m
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+128)))
	if ad&1 != 0 {
		goto n
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+128)))
	if ae&1 != 0 {
		c = d
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	r = base.I32_extend16_s(ad)
	if r < 0 {
		goto o
	}
	s = r >> 5
p:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	t = base.I32_extend16_s(ae)
	if t < 0 {
		goto q
	}
	af = t >> 5
r:
	if s != af {
		c = d
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if r&2 != 0 {
		goto s
	}
	ag = aV
t:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if t&2 != 0 {
		goto u
	}
	ah = aW
v:
	ai = s << 1
	u = 0
	if ai == u {
		y = u
		goto e
	}
	v = ag
	w = ah
	aj = ai
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ak == al {
		goto x
	}
	y = ak - al
e:
	if y != 0 {
		c = d
		goto a
	}
y:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+616)))
	if an&1 != 0 {
		goto z
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+616)))
	if ao&1 != 0 {
		c = d
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+620))
	z = base.I32_extend16_s(an)
	if z < 0 {
		goto A
	}
	A = z >> 5
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+620))
	B = base.I32_extend16_s(ao)
	if B < 0 {
		goto C
	}
	ap = B >> 5
D:
	if A != ap {
		c = d
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	if z&2 != 0 {
		goto E
	}
	aq = a0
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+628))
	if B&2 != 0 {
		goto G
	}
	ar = a1
H:
	as = A << 1
	C = 0
	if as == C {
		G = C
		goto f
	}
	D = aq
	E = ar
	at = as
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if au == av {
		goto J
	}
	G = au - av
f:
	if G != 0 {
		c = d
		goto a
	}
K:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	a3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	m.StepsLeft = b - 1
	a5 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, ax, a2)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		c = d
		goto a
	}
	ay = 0
	e = ay
	H = ay
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = l0 + e
	az = int32(*(*uint16)(unsafe.Add(a, uint32(i+192))))
	if az&1 != 0 {
		goto M
	}
	j = l1 + e
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(j+192))))
	if aA&1 != 0 {
		c = d
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i+196)))
	I = base.I32_extend16_s(az)
	if I < 0 {
		goto N
	}
	J = I >> 5
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(j+196)))
	K = base.I32_extend16_s(aA)
	if K < 0 {
		goto P
	}
	aB = K >> 5
Q:
	if J != aB {
		c = d
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i+204)))
	if I&2 != 0 {
		goto R
	}
	aC = a9
S:
	ba = *(*int32)(unsafe.Add(a, uint32(j+204)))
	if K&2 != 0 {
		goto T
	}
	aD = ba
U:
	aE = J << 1
	L = 0
	if aE == L {
		Q = L
		goto g
	}
	N = aC
	O = aD
	aF = aE
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aG == aH {
		goto W
	}
	Q = aG - aH
g:
	R = base.B2i32(Q == 0)
X:
	if uint32(H) <= 4 {
		goto Y
	}
h:
	if R == 0 {
		c = d
		goto a
	}
	aJ = 572
	S = l0 + aJ
	T = l1 + aJ
	U = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	aM = base.B2i32(aK == aL)
	if 8 < uint32(U) {
		c = aM
		goto a
	}
	aN = 4
	if aK == aL {
		S = S + aN
		T = T + aN
		U = U + 1
		goto Z
	}
	c = aM
a:
	m.StepsLeft = b
	return c
aa:
	g = l0 + 95
	goto c
b:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	switch aQ {
	case 0:
		g = V
		goto c
	case 1:
		goto aa
	case 2:
		goto ab
	default:
		goto k
	}
i:
	f = l1 + 95
	goto b
j:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if W != 0 {
		goto ac
	}
	X = 8637602
ad:
	f = X
	goto b
ac:
	X = W
	goto ad
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if Y != 0 {
		goto ae
	}
	Z = 8637602
af:
	g = Z
	goto c
ae:
	Z = Y
	goto af
m:
	m.StepsLeft = b
	return 0
n:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+128)))
	if aS&1 != 0 {
		goto y
	}
	m.StepsLeft = b
	return 0
o:
	s = aT
	goto p
q:
	af = aU
	goto r
s:
	ag = l0 + 130
	goto t
u:
	ah = l1 + 130
	goto v
x:
	x = 1
	am = aj - x
	if am != 0 {
		v = v + x
		w = w + x
		aj = am
		goto w
	}
	y = u
	goto e
z:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+616)))
	if aX&1 != 0 {
		goto K
	}
	m.StepsLeft = b
	return 0
A:
	A = aY
	goto B
C:
	ap = aZ
	goto D
E:
	aq = l0 + 618
	goto F
G:
	ar = l1 + 618
	goto H
J:
	F = 1
	aw = at - F
	if aw != 0 {
		D = D + F
		E = E + F
		at = aw
		goto I
	}
	G = C
	goto f
M:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+e+192))))
	R = a6 & 1
	goto X
N:
	J = a7
	goto O
P:
	aB = a8
	goto Q
R:
	aC = i + 194
	goto S
T:
	aD = j + 194
	goto U
W:
	P = 1
	aI = aF - P
	if aI != 0 {
		N = N + P
		O = O + P
		aF = aI
		goto V
	}
	Q = L
	goto g
Y:
	if R != 0 {
		e = e - -64
		H = H + 1
		goto L
	}
	goto h
	goto h
}
func Fn10621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, Q, R, S, o, T, p, U, q, V, r, W, X, s, Y int32
	var e, Z, aa, k, ab, t, u, f, g, ac, ad, v, ae, w, af, x int32
	var d, ag, ah, ai, y, aj, z, ak, A, al, h, l, B, am, C, i int32
	var D, an, ao, ap, aq, ar, E, as, F, at, G, n, H, au, I, j int32
	var J, av, aw, ax, ay, az, K, aA, L, aB, N, aC, O int32
	_, _ = ap, ax
	P = m.G0
	c = P - 80
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if Q == 0 {
		goto g
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = r
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+40))
	m.StepsLeft = b - 1
	s = m.T0[X].(func(*base.Module, int32, float64, int32) int32)(m, l1, l4, c+76)
	a = m.M
	b = m.StepsLeft
	Y = m.G0
	e = Y - 80
	m.G0 = e
	m.StepsLeft = b - 1
	Z = Fn899(m, l1, 25906504, 25891924, r)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto h
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = k
	ab = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(ab)
	t = 25837860
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	u = 4
	m.StepsLeft = b - 1
	f = Fn8750(m, e+12, l1+u, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn10816(m, f, e+76)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ac&u == k {
		d = g
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	v = ad - 4
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ae - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		d = g
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	x = af - 4
	if x == 25542640 {
		d = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	d = g
a:
	m.G0 = e + 80
	if d != 0 {
		goto i
	}
j:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if ah&4 == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	y = ai - 4
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aj - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	A = ak - 4
	if A == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
c:
	al = 1
	*(*uint16)(unsafe.Add(a, uint32(l5)+4)) = uint16(al)
	*(*int64)(unsafe.Add(a, uint32(l5)+12)) = 0
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
g:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if R&4 == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	o = S - 4
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	p = T - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	q = U - 4
	if q == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
d:
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(l5)+4)) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(l5)+12)) = 0
	goto b
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if s != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	n = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = n + 2
	au = int32(*(*uint16)(unsafe.Add(a, uint32(n+d))))
	if au != 0 {
		n = H
		goto m
	}
	I = 1
	j = (H - 2) >> (uint(I) % 32)
	if j <= 1023 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	J = 65512
o:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j + I
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+48))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32, float64, int32) int32)(m, h, c+12, l2, l4, l5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ay&4 == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = az - 4
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aA - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = aB - 4
	if N == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
p:
	if l6 == 0 {
		goto b
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+4)))
	if uint32(aC) < 32 {
		goto b
	}
	if s != 0 {
		goto q
	}
	O = 1
r:
	*(*int32)(unsafe.Add(a, uint32(l6))) = O
	goto b
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	d = aa
	goto a
i:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ag <= 0 {
		goto k
	}
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	l = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = l + 2
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l+d))))
	if am != 0 {
		l = B
		goto s
	}
	C = 1
	i = (B - 2) >> (uint(C) % 32)
	if i <= 1023 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	D = 65512
u:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i + C
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+48))
	m.StepsLeft = b - 1
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32, float64, int32) int32)(m, h, c+12, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aq&4 == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	E = ar - 4
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	F = as - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+28))
	G = at - 4
	if G == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	goto p
t:
	D = i<<5 | 8
	goto u
n:
	J = j<<5 | 8
	goto o
q:
	O = 2
	goto r
}
func Fn10826(m *base.Module, l0 float64) float64 {
	f := m.M
	var g int64
	var i, d int32
	var j, k, s, t, c, l, b, n, u, o, p, a, h, e, q, r float64
	g = base.I64_reinterpret_f64(l0)
	i = base.I32_wrap_i64(int64(uint64(g) >> 32))
	d = i & 2147483647
	if 1072693248 <= uint32(d) {
		goto a
	}
	if uint32(d) <= 1071644671 {
		goto b
	}
	if g < 0 {
		goto c
	}
	p = float64(1)
	a = base.F64_mul(base.F64_sub(p, l0), float64(0.5))
	h = base.F64_sqrt(a)
	e = base.F64_reinterpret_i64(base.I64_reinterpret_f64(h) & -4294967296)
	q = base.F64_add(base.F64_add(base.F64_div(base.F64_sub(a, base.F64_mul(e, e)), base.F64_add(h, e)), base.F64_mul(h, base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), p)))), e)
	r = base.F64_add(q, q)
d:
	return r
a:
	if base.I32_wrap_i64(g)|(d-1072693248) != 0 {
		k = base.F64_sub(l0, l0)
		return base.F64_div(k, k)
	}
	if 0 < i {
		r = float64(0)
		goto d
	}
	j = *(*float64)(unsafe.Add(f, _consts[105]))
	return base.F64_add(base.F64_add(j, j), float64(3.141592653589793))
b:
	if !(uint32(d) <= 1012924416) {
		t = *(*float64)(unsafe.Add(f, _consts[105]))
		c = base.F64_mul(l0, l0)
		return base.F64_add(base.F64_sub(base.F64_sub(t, base.F64_mul(l0, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), l0), float64(1.5707963267948966))
	}
	s = *(*float64)(unsafe.Add(f, _consts[105]))
	return base.F64_add(s, float64(1.5707963267948966))
c:
	l = float64(1)
	b = base.F64_mul(base.F64_add(l0, l), float64(0.5))
	n = base.F64_sqrt(b)
	u = *(*float64)(unsafe.Add(f, _consts[105]))
	o = base.F64_add(n, base.F64_sub(base.F64_mul(n, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), l))), u))
	return base.F64_sub(float64(3.141592653589793), base.F64_add(o, o))
}
func Fn10857(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, s, t, u, v, I, J, h, p, i, l, K, f, L, N, w int32
	var q, n, x, y, z, O, P, g, Q, A, d, R, S, B, T, C int32
	var U, V, D, E, W, X, Y, b, Z, aa, o, F, r, e, ab, j int32
	var k, ac, G int32
	H = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if H == 49 {
		goto d
	}
	G = -6
e:
	m.StepsLeft = c
	return G
d:
	if l0 == 0 {
		goto f
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if t == s {
		goto g
	}
	v = t
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if I == 0 {
		goto i
	}
j:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = c - 1
	h = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, J, 1, 7128)
	a = m.M
	c = m.StepsLeft
	if h == 0 {
		goto k
	}
	p = 0
	base.MemoryFill(m, h+8, p, int32(7120))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(h))) = l0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16180
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = -2
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if K == p {
		j = l
		k = i
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		j = l
		k = i
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if L != l0 {
		j = l
		k = i
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 31 < uint32(N-16180) {
		j = l
		k = i
		goto b
	}
	if l1 < 0 {
		goto l
	}
	if uint32(l1) < 48 {
		goto m
	}
	w = l1
n:
	q = int32(uint32(l1)>>4) + 5
	n = w
o:
	x = 8
	if n != 0 {
		goto p
	}
	y = 0
q:
	if y != 0 {
		j = l
		k = i
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if z == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if O == n {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = c - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, P, z)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 0
c:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = n
	g = -2
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Q == 0 {
		e = g
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if A == 0 {
		e = g
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		e = g
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R != l0 {
		e = g
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 31 < uint32(S-16180) {
		e = g
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+44))
	T = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if B != T {
		goto r
	}
s:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if X == E {
		e = g
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Y == 0 {
		e = g
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		e = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z != l0 {
		e = g
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 31 < uint32(aa-16180) {
		e = g
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if F != 0 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 32768
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 16180
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = -4294967295
	r = b + 1340
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	e = o
a:
	if e == 0 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = e
	k = ab
b:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = c - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, ac, h)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	G = j
	goto e
f:
	m.StepsLeft = c
	return -2
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	u = 6566
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = u
	v = u
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 6567
	goto j
k:
	m.StepsLeft = c
	return -4
l:
	if uint32(l1) < 4294967281 {
		j = l
		k = i
		goto b
	}
	q = 0
	n = 0 - l1
	goto o
m:
	w = l1 & 15
	goto n
p:
	y = base.B2i32(uint32(x) <= uint32(n-x))
	goto q
r:
	C = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if C != 0 {
		goto w
	}
	D = B
x:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = D
	goto s
w:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = c - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, U, C)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(d)+44))
	D = V
	goto x
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = F & 1
	goto u
v:
	m.StepsLeft = c
	return 0
}
func Fn10892(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	a := m.M
	var k, an, x, y, ao, l, n, ap, aq, z, A, d, B, C, D, ar int32
	var as, E, o, F, G, at, au, H, av, I, aw, J, ax, ay, az, aA int32
	var p, aB, aC, aD, K, L, c, aE, N, e, O, P, Q, aF, aG, R int32
	var q, S, T, aH, aI, U, aJ, V, aK, W, aL, aM, aN, X, aO, Y int32
	var r, Z, aa, ab, ac, s, ad, f, g, h, t, i, u, j, ae, af int64
	var ag, ah, ai, aj, ak, al, v, w, am int64
	_ = aE
	k = 0 - l1
	if uint32(k) <= 64 {
		goto f
	}
	if l1 == -64 {
		goto g
	}
	if l1 == -128 {
		f = 0
		g = l0
		goto b
	}
	f = int64(uint64(l0) >> (uint(base.I64_extend_i32_u(-64-l1)) % 64))
	g = l0 << (uint(base.I64_extend_i32_u(l1+128)) % 64)
b:
	if l2 <= 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = 63
	t = f
	i = g
	p = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(t|i == 0) == 0 {
		goto j
	}
	al = 0
	c = 128 - p
	v = al
	w = al
c:
	aE = base.B2i32(64 < c)
	if 64 < c {
		goto k
	}
	am = w
l:
	if 64 < c {
		goto m
	}
	N = -1
n:
	if int64(uint64(am)>>(uint(base.I64_extend_i32_u(N+c))%64))&1 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	O = *(*int32)(unsafe.Add(a, uint32(l4)))
	if O == 0 {
		X = e
		goto d
	}
	P = 1
	Q = e + O - P
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aG = aF + P
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(aG)
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 2 <= R {
		goto o
	}
e:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aL != 58 {
		goto a
	}
	aM = 49
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aN + 1
a:
	m.StepsLeft = b
	return
d:
	aO = 49
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aO)
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = Y
	*(*int32)(unsafe.Add(a, uint32(l4))) = Y
	m.StepsLeft = b
	return
f:
	if 0 < l2 {
		goto p
	}
	s = l0
	A = k
q:
	ad = 0
	if base.B2i32(s == ad)|base.B2i32(int64(uint64(s)>>(uint(base.I64_extend_i32_u(A-1))%64))&1 == ad) != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	if B == 0 {
		X = d
		goto d
	}
	C = 1
	D = d + B - C
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	as = ar + C
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(as)
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 2 <= E {
		goto r
	}
s:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ax != 58 {
		goto a
	}
	ay = 49
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = az + 1
	m.StepsLeft = b
	return
p:
	an = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = l0
	x = l2
	y = k
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l4)))
	Z = r * 5
	l = 1
	n = y - l
	aa = base.I64_extend_i32_u(n)
	ab = int64(uint64(Z) >> (uint(aa) % 64))
	ap = base.I32_wrap_i64(ab) + 48
	*(*uint8)(unsafe.Add(a, uint32(an+ao))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aq + l
	ac = Z - base.I64_extend32_s(ab)<<(uint(aa)%64)
	z = x - l
	if z != 0 {
		r = ac
		x = z
		y = n
		goto t
	}
	s = ac
	A = n
	goto q
r:
	o = E + 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = d + o
	G = F - 2
	at = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if at != 58 {
		goto a
	}
	au = 48
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(au)
	H = F - 3
	av = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = 1
	aw = av + I
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aw)
	J = o - I
	if 2 < uint32(J) {
		o = J
		goto u
	}
	goto s
g:
	f = l0
	g = 0
	goto b
h:
	c = 128
	v = f
	w = g
	goto c
j:
	aB = *(*int32)(unsafe.Add(a, uint32(l4)))
	u = 5
	j = 32
	ae = 4294967295
	af = i & ae * u
	ag = int64(uint64(i)>>(uint(j)%64))*u + int64(uint64(af)>>(uint(j)%64))
	ah = t*u + int64(uint64(ag)>>(uint(j)%64))
	ai = int64(uint64(ah) >> (uint(h) % 64))
	aC = base.I32_wrap_i64(ai) + 48
	*(*uint8)(unsafe.Add(a, uint32(aA+aB))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l4)))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = aD + K
	aj = ah - base.I64_extend32_s(ai)<<(uint(h)%64)
	ak = af&ae | ag<<(uint(j)%64)
	L = p + K
	if l2 != L {
		h = h - 1
		t = aj
		i = ak
		p = L
		goto i
	}
	c = 128 - l2
	v = aj
	w = ak
	goto c
k:
	am = v
	goto l
m:
	N = -65
	goto n
o:
	q = R + 1
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = e + q
	T = S - 2
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aH != 58 {
		goto a
	}
	aI = 48
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aI)
	U = S - 3
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	V = 1
	aK = aJ + V
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aK)
	W = q - V
	if 2 < uint32(W) {
		q = W
		goto v
	}
	goto e
	goto e
}
func Fn11008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, T, d, f, g, U, h, V, b, W, X, w, x, Y, o, Z int32
	var aa, ab, i, p, y, q, z, ac, ad, j, ae, af, ag, A, B, ah int32
	var r, ai, aj, C, ak, D, al, am, an, E, F, G, s, t, ao, ap int32
	var aq, H, I, J, K, ar, as, at, au, av, aw, k, ax int32
	var ay, az, aA, L, N, O, aB, aC, aD int64
	var P, l, Q, u, R, n, S, v, aE float64
	_, _ = ae, ax
	e = 0
	T = m.G0
	d = T - 304
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = e
	m.StepsLeft = c - 1
	f = Fn8485(m, d, l3, e, e, e)
	a = m.M
	c = m.StepsLeft
	g = d + 300
	U = m.G0
	h = U - 16
	m.G0 = h
	m.StepsLeft = c - 1
	V = Fn10589(m, f)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	b = Fn8957(m, d+40, V, f, g)
	a = m.M
	c = m.StepsLeft
	W = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+248)) = uint16(W)
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 6794640561433
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = -4420782155791597568
	*(*int32)(unsafe.Add(a, uint32(b))) = 25873188
	m.StepsLeft = c - 1
	Fn913(m, h)
	a = m.M
	c = m.StepsLeft
	ay = *(*int64)(unsafe.Add(a, uint32(h)+8))
	az = base.I64_div_s(ay, int64(1000))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if e < X {
		goto a
	}
	P = float64(1.838821689216e+17)
	aA = *(*int64)(unsafe.Add(a, uint32(h)))
	l = base.F64_convert_i64_s(az + aA*1000)
	if base.F64_gt(l, P) != 0 {
		goto h
	}
	Q = float64(-1.84303902528e+17)
	if base.F64_lt(l, Q) != 0 {
		goto i
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l)&9223372036854775807) {
		goto j
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	o = Y
	u = l
e:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = u
	Z = o&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(Z)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	aa = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(aa)
a:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 25543456
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ab != 2 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if i == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	y = 0
	if base.B2i32(p == y)|base.B2i32(p == 25542640) == y {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	z = 0
	if base.B2i32(q == z)|base.B2i32(q == 25542640) == z {
		goto m
	}
n:
	if i == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, i)
	a = m.M
	c = m.StepsLeft
c:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+300))
	if ac <= 0 {
		goto o
	}
p:
	m.StepsLeft = c - 1
	ax = Fn8959(m, b)
	a = m.M
	c = m.StepsLeft
	m.G0 = d + 304
	m.StepsLeft = c
	return
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto a
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if w&16 != 0 {
		o = w
		u = P
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto a
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if x&16 != 0 {
		o = x
		u = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto a
k:
	m.StepsLeft = c - 1
	Fn1062(m, p)
	a = m.M
	c = m.StepsLeft
	goto l
m:
	m.StepsLeft = c - 1
	Fn1062(m, q)
	a = m.M
	c = m.StepsLeft
	goto n
o:
	ad = m.G0
	j = ad - 16
	m.G0 = j
	if d != 0 {
		goto q
	}
r:
	m.G0 = j + 16
	aB = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aC = base.I64_div_s(aB, int64(1000))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+300))
	if 0 < ag {
		goto b
	}
	R = float64(1.838821689216e+17)
	aD = *(*int64)(unsafe.Add(a, uint32(d)))
	n = base.F64_convert_i64_s(aC + aD*1000)
	if base.F64_gt(n, R) != 0 {
		goto s
	}
	S = float64(-1.84303902528e+17)
	if base.F64_lt(n, S) != 0 {
		goto t
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(n)&9223372036854775807) {
		goto u
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	r = ah
	v = n
f:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = v
	ai = r&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(ai)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	aj = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(aj)
b:
	C = d + 300
	m.StepsLeft = c - 1
	Fn8980(m, b, 1, -80, C)
	a = m.M
	c = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(d)+300))
	if 0 < ak {
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if D&1 == 0 {
		goto v
	}
	s = D
w:
	t = 0
	aE = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(l1))) = aE
	if s&1 == t {
		goto x
	}
	K = s
y:
	if K&2 == 0 {
		goto z
	}
A:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = aw
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	m.StepsLeft = c - 1
	ae = Fn918(m, 0, 1000, j+8)
	a = m.M
	c = m.StepsLeft
	L = *(*int64)(unsafe.Add(a, uint32(j)+8))
	N = 1000000000
	O = base.I64_div_u_s(L, N)
	*(*int64)(unsafe.Add(a, uint32(d))) = O
	af = base.I32_div_u_s(base.I32_wrap_i64(L-O*N), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(af)
	goto r
u:
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = 1
	goto b
s:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if A&16 != 0 {
		r = A
		v = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = 1
	goto b
t:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if B&16 != 0 {
		r = B
		v = S
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = 1
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	k = 0
	goto d
v:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+124))
	m.StepsLeft = c - 1
	m.T0[am].(func(*base.Module, int32, int32))(m, b, C)
	a = m.M
	c = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(d)+300))
	if 0 < an {
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if E&20 == 4 {
		goto B
	}
	F = -12
C:
	G = F&E | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(G)
	s = G
	goto w
B:
	F = -10
	goto C
x:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+124))
	m.StepsLeft = c - 1
	m.T0[ap].(func(*base.Module, int32, int32))(m, b, d+300)
	a = m.M
	c = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(d)+300))
	if 0 < aq {
		k = t
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if H&20 == 4 {
		goto D
	}
	I = -12
E:
	J = I&H | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(J)
	K = J
	goto y
D:
	I = -10
	goto E
z:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	m.StepsLeft = c - 1
	m.T0[as].(func(*base.Module, int32, int32))(m, b, d+300)
	a = m.M
	c = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(d)+300))
	if 0 < at {
		k = t
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	av = au | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(av)
	goto A
}
func Fn11012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, K, d, e, L, c, N, f, k, s, l, t, O, n, P, g int32
	var Q, R, S, u, v, T, o, U, V, w, W, x, X, Y, Z, y int32
	var z, A, p, q, aa, ab, ac, B, C, D, E, ad, ae, af, ag, ah int32
	var ai, i, aj int32
	var F, G, H, ak, al, am int64
	var I, j, J, r, an float64
	_, _ = Q, aj
	h = 0
	K = m.G0
	d = K - 288
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = h
	m.StepsLeft = b - 1
	e = Fn8485(m, d+8, l3, h, h, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	L = Fn10589(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn8957(m, d+48, L, e, d+284)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = 25543456
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if N != 2 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = 0
	if base.B2i32(k == s)|base.B2i32(k == 25542640) == s {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = 0
	if base.B2i32(l == t)|base.B2i32(l == 25542640) == t {
		goto h
	}
i:
	if f == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
b:
	O = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if O <= 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	aj = Fn8959(m, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 288
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto i
j:
	n = d + 8
	P = m.G0
	g = P - 16
	m.G0 = g
	if n != 0 {
		goto l
	}
m:
	m.G0 = g + 16
	ak = *(*int64)(unsafe.Add(a, uint32(d)+16))
	al = base.I64_div_s(ak, int64(1000))
	S = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if 0 < S {
		goto a
	}
	I = float64(1.838821689216e+17)
	am = *(*int64)(unsafe.Add(a, uint32(d)+8))
	j = base.F64_convert_i64_s(al + am*1000)
	if base.F64_gt(j, I) != 0 {
		goto n
	}
	J = float64(-1.84303902528e+17)
	if base.F64_lt(j, J) != 0 {
		goto o
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		goto p
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	o = T
	r = j
d:
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = r
	U = o&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(U)
	base.MemoryFill(m, c+4, int32(0), int32(120))
	V = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(V)
a:
	w = d + 284
	m.StepsLeft = b - 1
	Fn8980(m, c, 1, -80, w)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if 0 < W {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if x&1 == 0 {
		goto q
	}
	p = x
r:
	q = 0
	an = *(*float64)(unsafe.Add(a, uint32(c)+128))
	*(*float64)(unsafe.Add(a, uint32(l1))) = an
	if p&1 == q {
		goto s
	}
	E = p
t:
	if E&2 == 0 {
		goto u
	}
v:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = ai
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	m.StepsLeft = b - 1
	Q = Fn918(m, 0, 1000, g+8)
	a = m.M
	b = m.StepsLeft
	F = *(*int64)(unsafe.Add(a, uint32(g)+8))
	G = 1000000000
	H = base.I64_div_u_s(F, G)
	*(*int64)(unsafe.Add(a, uint32(n))) = H
	R = base.I32_div_u_s(base.I32_wrap_i64(F-H*G), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(R)
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = 1
	goto a
n:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if u&16 != 0 {
		o = u
		r = I
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = 1
	goto a
o:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if v&16 != 0 {
		o = v
		r = J
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = 1
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	i = 0
	goto c
q:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+124))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32, int32))(m, c, w)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if 0 < Z {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if y&20 == 4 {
		goto w
	}
	z = -12
x:
	A = z&y | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(A)
	p = A
	goto r
w:
	z = -10
	goto x
s:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+124))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32, int32))(m, c, d+284)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if 0 < ac {
		i = q
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if B&20 == 4 {
		goto y
	}
	C = -12
z:
	D = C&B | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(D)
	E = D
	goto t
y:
	C = -10
	goto z
u:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+128))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32, int32))(m, c, d+284)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(d)+284))
	if 0 < af {
		i = q
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	ah = ag | 6
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(ah)
	goto v
}
func Fn11072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, U, c, h, V, W, u, X, Y, Z, k, aa, ab, ac, ad, ae int32
	var o, v, af, ag, ah, ai, aj, f, w, ak, x, al, am, an, ao, ap int32
	var aq, d, q, ar, y, as, z, A, at, au, B, C, av, aw, i, e int32
	var D, ax, ay, az, E, F, aA, aB, aC, aD, g, G, aE, aF, H, I int32
	var J, K, L, N, O, aG, P, aH, aI, Q, R, S, p, r, aJ, aK int32
	var aL int32
	var l, aM, j, aN int64
	var n, T, s float64
	_, _, _ = Y, ab, aJ
	t = l4
	U = m.G0
	c = U - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	if h != 0 {
		goto h
	}
i:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l&-4294967296 != -498216206336 {
		j = l
		goto e
	}
	o = base.I32_wrap_i64(l)
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == 25361976 {
		goto j
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ah&48 != 0 {
		j = l
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj != 25437567 {
		j = l
		goto e
	}
	f = o
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if ak&48 != 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if al != 25437567 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+672))
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if an == ap {
		goto n
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aq != 0 {
		i = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d == 0 {
		i = d
		goto b
	}
	q = d & -1048576
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if ar != 0 {
		i = d
		goto b
	}
	y = q - -64
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+int32(uint32(d)>>6)&16380-256)))))
	z = int32(uint32(d) >> 3)
	if int32(uint32(as)>>(uint(z)%32))&1 != 0 {
		i = d
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)+32))
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	if at != 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if au == 1 {
		i = d
		goto b
	}
	B = 1
	C = z&131071 + B
	av = 0
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+int32(uint32(C)>>3)&32764-256)))))
	if int32(uint32(aw)>>(uint(C)%32))&B == av {
		i = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
b:
	e = i
c:
	if e != 0 {
		goto p
	}
q:
	if e == 0 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == 25361976 {
		G = e
		goto f
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j = aM
e:
	E = 0
	if 18446743528248705024 <= uint64(j) {
		goto s
	}
	F = E
t:
	switch F {
	case 0, 2:
		g = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[10])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
h:
	V = 8506970
	W = c + 16
	u = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(X) <= uint32(u) {
		goto C
	}
D:
	Y = 4
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+4))))
	k = Z + u*40
	aa = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(V))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+4)), uint32(t))
	ab = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+8)), uint32(W))
	ac = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+32)), uint32(ac))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+24)), uint32(aa))
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	ae = ad + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+8)), uint32(ae))
	goto i
C:
	m.StepsLeft = b - 1
	Fn5250(m, h)
	a = m.M
	b = m.StepsLeft
	goto D
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r != 0 {
		goto E
	}
F:
	m.G0 = c + 32
	m.StepsLeft = b
	return p
f:
	n = *(*float64)(unsafe.Add(a, uint32(G+16)))
	if base.F64_ne(n, n) != 0 {
		goto G
	}
	if l1 != 0 {
		goto H
	}
	H = 8637704
I:
	if uint32(l1) <= 1 {
		goto J
	}
	I = l2 + 24
K:
	m.StepsLeft = b - 1
	J = Fn7456(m, l0, H, I, l3)
	a = m.M
	b = m.StepsLeft
	K = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	if J == 0 {
		goto L
	}
	N = 0
	m.StepsLeft = b - 1
	O = Fn7460(m, l0, c+28, N)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto M
	}
	P = N
N:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = aH
	R = aI
	S = P
O:
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	p = S
	goto d
j:
	G = o
	goto f
l:
	e = f
	goto c
m:
	e = f
	goto c
n:
	e = f
	goto c
o:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	e = d
	goto c
p:
	if e != f {
		f = e
		goto k
	}
	goto q
r:
	D = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, D, 1)
	a = m.M
	b = m.StepsLeft
	p = D
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 2)
	a = m.M
	b = m.StepsLeft
	p = E
	goto d
w:
	g = 8477382
	goto a
x:
	g = 8534366
	goto a
y:
	aA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	g = aD
	goto a
z:
	g = 8411591
	goto a
B:
	g = 8479425
	goto a
A:
	g = 8493787
	goto a
u:
	g = 8480040
	goto a
v:
	g = 8529440
	goto a
s:
	F = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto t
G:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[23])))
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(aF)+892)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aN | -489626271744
	p = 1
	goto d
H:
	H = l2 + 16
	goto I
J:
	I = 8637704
	goto K
L:
	Q = K
	R = L
	S = 0
	goto O
M:
	if base.F64_le(base.F64_abs(n), float64(8.64e+15)) == 0 {
		s = math.Float64frombits(uint64(0xffffffffffffffff))
		goto g
	}
	T = float64(0)
	if base.F64_eq(n, T) != 0 {
		s = T
		goto g
	}
	s = base.F64_add(base.F64_trunc(n), float64(0))
g:
	m.StepsLeft = b - 1
	aG = Fn7461(m, l0, O, s, l2)
	a = m.M
	b = m.StepsLeft
	P = aG
	goto N
E:
	aJ = 8
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	aL = aK - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+8)), uint32(aL))
	goto F
}
