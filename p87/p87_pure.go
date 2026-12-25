//go:build !arm64 && !amd64

package p87

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p86"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, A, Z, l, B, C, D, aa, E, n, aZ, o, a0, a1, a2 int32
	var ab, F, ac, ad, G, ae, af, a3, ag, ah, ai, aj, H, a4, ak, a5 int32
	var al, a6, p, h, i, I, am, j, J, an, ao, ap, g, aq, q, r int32
	var s, t, ar, as, at, au, av, K, aw, ax, L, ay, az, aA, aB, aC int32
	var u, aD, N, aE, v, a7, w, a8, a9, ba, O, P, aF, aG, aH, Q int32
	var aI, bb, aJ, aK, aL, R, S, d, T, aM, x, aN, aO, aP, aQ, aR int32
	var e, f, aS, U, aT, y, aU, V, W, X, aV, aW, bc, bd, aX, be int32
	var bf, Y, bg, bh, aY, bi, bj, bk, bl, z int32
	c = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if k&402653184 == c {
		aY = l2
		goto d
	}
	if k&268435456 != 0 {
		goto j
	}
	if 16 <= uint32(l2) {
		goto k
	}
	if l2 == 0 {
		e = l2
		f = c
		goto a
	}
	aD = l2 & 3
	if 4 <= uint32(l2) {
		goto l
	}
	aF = c
	aG = c
m:
	aH = aD
	Q = l1 + aF
	aI = aG
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = int32(*(*int8)(unsafe.Add(b, uint32(Q))))
	aJ = aI + base.B2i32(-65 < bb)
	aK = 1
	aL = aH - aK
	if aL != 0 {
		aH = aL
		Q = Q + aK
		aI = aJ
		goto n
	}
	e = l2
	f = aJ
a:
	aS = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+12)))
	if uint32(aS) <= uint32(f) {
		aY = e
		goto d
	}
	U = aS - f
	aT = 0
	switch int32(uint32(k)>>29)&3 - 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		y = aT
	}
e:
	aU = k & 2097151
	V = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(b, uint32(l0)))
	X = aT
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = 65535
	if uint32(X&aV) < uint32(y&aV) {
		goto r
	}
	aX = 1
	be = *(*int32)(unsafe.Add(b, uint32(V)+12))
	m.StepsLeft = a - 1
	bf = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, W, l1, e)
	b = m.M
	a = m.StepsLeft
	if bf != 0 {
		z = aX
		goto b
	}
	Y = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32((U-y)&65535) <= uint32(Y&65535) {
		goto t
	}
	bg = *(*int32)(unsafe.Add(b, uint32(V)+16))
	m.StepsLeft = a - 1
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, W, aU)
	b = m.M
	a = m.StepsLeft
	if bh == 0 {
		Y = Y + 1
		goto s
	}
	z = aX
b:
	m.StepsLeft = a
	return z
d:
	bi = *(*int32)(unsafe.Add(b, uint32(l0)))
	bj = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	bk = *(*int32)(unsafe.Add(b, uint32(bj)+12))
	m.StepsLeft = a - 1
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, bi, l1, aY)
	b = m.M
	a = m.StepsLeft
	z = bl
	goto b
f:
	e = aQ
	f = A - aR
	goto a
g:
	aQ = aP
	aR = 0
	goto f
u:
	R = 0
	S = A
	d = l1
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == l1+l2 {
		aQ = R
		aR = S
		goto f
	}
	T = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	if 0 <= T {
		x = d + 1
		goto h
	}
	if uint32(T) < 4294967264 {
		x = d + 2
		goto h
	}
	if 4294967279 < uint32(T) {
		goto w
	}
	aM = 3
x:
	x = d + aM
h:
	aN = R + (x - d)
	aO = S - 1
	if aO != 0 {
		R = aN
		S = aO
		d = x
		goto v
	}
	aP = aN
	goto g
j:
	A = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+14)))
	if A != 0 {
		goto u
	}
	aP = 0
	goto g
k:
	Z = 3
	l = (l1 + Z) & -4
	B = l1 - l
	C = l2 + B
	D = C & Z
	if l1 != l {
		goto y
	}
	aj = c
z:
	if D == 0 {
		p = c
		goto c
	}
	H = l + C&2147483644
	a4 = int32(*(*int8)(unsafe.Add(b, uint32(H))))
	ak = base.B2i32(-65 < a4)
	if D == 1 {
		p = ak
		goto c
	}
	a5 = int32(*(*int8)(unsafe.Add(b, uint32(H)+1)))
	al = ak + base.B2i32(-65 < a5)
	if D == 2 {
		p = al
		goto c
	}
	a6 = int32(*(*int8)(unsafe.Add(b, uint32(H)+2)))
	p = al + base.B2i32(-65 < a6)
c:
	h = l
	i = int32(uint32(C) >> 2)
	I = aj + p
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		e = l2
		f = I
		goto a
	}
	am = 192
	if uint32(am) <= uint32(i) {
		goto B
	}
	j = i
C:
	J = j & 3
	an = j << 2
	ao = an & 1008
	if ao == 0 {
		goto D
	}
	ap = 0
	g = h
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = *(*int32)(unsafe.Add(b, uint32(g)))
	q = -1
	r = 7
	s = 6
	t = 16843009
	ar = *(*int32)(unsafe.Add(b, uint32(g+4)))
	as = *(*int32)(unsafe.Add(b, uint32(g+8)))
	at = *(*int32)(unsafe.Add(b, uint32(g+12)))
	au = (int32(uint32(aq^q)>>(uint(r)%32))|int32(uint32(aq)>>(uint(s)%32)))&t + ap + (int32(uint32(ar^q)>>(uint(r)%32))|int32(uint32(ar)>>(uint(s)%32)))&t + (int32(uint32(as^q)>>(uint(r)%32))|int32(uint32(as)>>(uint(s)%32)))&t + (int32(uint32(at^q)>>(uint(r)%32))|int32(uint32(at)>>(uint(s)%32)))&t
	av = g + 16
	if av != h+ao {
		ap = au
		g = av
		goto E
	}
	K = au
F:
	aw = 16711935
	ax = int32(uint32((int32(uint32(K)>>8)&aw+K&aw)*65537)>>16) + I
	if J == 0 {
		h = h + an
		i = i - j
		I = ax
		goto A
	}
	L = h + j&252<<2
	ay = *(*int32)(unsafe.Add(b, uint32(L)))
	az = (int32(uint32(ay^-1)>>7) | int32(uint32(ay)>>6)) & 16843009
	if J == 1 {
		u = az
		goto i
	}
	aA = *(*int32)(unsafe.Add(b, uint32(L)+4))
	aB = az + (int32(uint32(aA^-1)>>7)|int32(uint32(aA)>>6))&16843009
	if J == 2 {
		u = aB
		goto i
	}
	aC = *(*int32)(unsafe.Add(b, uint32(L)+8))
	u = aB + (int32(uint32(aC^-1)>>7)|int32(uint32(aC)>>6))&16843009
i:
	e = l2
	f = int32(uint32((int32(uint32(u)>>8)&459007+u&16711935)*65537)>>16) + ax
	goto a
y:
	if uint32(B) <= 4294967292 {
		goto G
	}
	ac = c
	ad = c
H:
	G = l1 + ad
	ae = ac
	af = B
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = int32(*(*int8)(unsafe.Add(b, uint32(G))))
	ag = ae + base.B2i32(-65 < a3)
	ah = 1
	ai = af + ah
	if ai != 0 {
		G = G + ah
		ae = ag
		af = ai
		goto I
	}
	aj = ag
	goto z
G:
	aa = c
	E = c
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = l1 + E
	aZ = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	o = -65
	a0 = int32(*(*int8)(unsafe.Add(b, uint32(n+1))))
	a1 = int32(*(*int8)(unsafe.Add(b, uint32(n+2))))
	a2 = int32(*(*int8)(unsafe.Add(b, uint32(n+3))))
	ab = aa + base.B2i32(o < aZ) + base.B2i32(o < a0) + base.B2i32(o < a1) + base.B2i32(o < a2)
	F = E + 4
	if F != 0 {
		aa = ab
		E = F
		goto J
	}
	ac = ab
	ad = F
	goto H
B:
	j = am
	goto C
D:
	K = 0
	goto F
l:
	N = c
	aE = c
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = l1 + N
	a7 = int32(*(*int8)(unsafe.Add(b, uint32(v))))
	w = -65
	a8 = int32(*(*int8)(unsafe.Add(b, uint32(v+1))))
	a9 = int32(*(*int8)(unsafe.Add(b, uint32(v+2))))
	ba = int32(*(*int8)(unsafe.Add(b, uint32(v+3))))
	O = aE + base.B2i32(w < a7) + base.B2i32(w < a8) + base.B2i32(w < a9) + base.B2i32(w < ba)
	P = N + 4
	if l2&12 != P {
		N = P
		aE = O
		goto K
	}
	if aD == 0 {
		e = l2
		f = O
		goto a
	}
	aF = P
	aG = O
	goto m
w:
	aM = 4
	goto x
p:
	y = int32(uint32(U&65534) >> 1)
	goto e
o:
	y = U
	goto e
r:
	aW = 1
	bc = *(*int32)(unsafe.Add(b, uint32(V)+16))
	m.StepsLeft = a - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, W, aU)
	b = m.M
	a = m.StepsLeft
	if bd == 0 {
		X = X + aW
		goto q
	}
	z = aW
	goto b
t:
	m.StepsLeft = a
	return 0
}
func Fn333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var aj, b, y, z, A, B, C, D, ak, n, E, al, c, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, F, i, e int32
	var G, H, I, J, K, L, N, O, P, aC, o, p, Q, q, r, s int32
	var R, S, t, T, aD, U, V, W, X, Y, u, Z, j, h, k, v int32
	var w, aa, ab, l, ac, ad, x, ae, aE, aF, aG, af, ag, ah, aH, f int32
	var g, ai int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3 int64
	aj = m.G0
	b = aj - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = 255
	A = l3 & z
	if A == 10 {
		goto e
	}
	B = base.B2i32(9 < uint32(A))
f:
	if l2 == 1868 {
		goto g
	}
	C = base.B2i32(1867 < l2)
h:
	if C == 0 {
		goto a
	}
	D = l1 + 4
	if y == 0 {
		goto i
	}
	n = D
j:
	E = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if E == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	c = al + E*22
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c-16))))
	if am != 114 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c-15))))
	if an != 101 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c-14))))
	if ao != 105 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c-13))))
	if ap != 119 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c-12))))
	if aq != 97 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c-11))))
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c-10))))
	if as != 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c-9))))
	if at != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c-8))))
	if au != 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c-7))))
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c-6))))
	if aw != 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c-5))))
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if ay != 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c-3))))
	if az != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c-2))))
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	if aB != 0 {
		goto a
	}
	F = 255
	i = l4 & F
	e = l3 & F
	if e == 5 {
		goto k
	}
	G = base.B2i32(4 < uint32(e))
l:
	if l2 == 2019 {
		goto m
	}
	H = base.B2i32(2018 < l2)
n:
	if H == 0 {
		goto o
	}
	aK = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+23)) = aK
	aL = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	f = 2019
	g = 114
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+1)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+23))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	ai = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2 - f + ai
p:
	m.G0 = b + 32
	m.StepsLeft = d
	return
q:
	m.StepsLeft = d - 1
	Fn301(m, 21519933, 43, 21523332)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	P = l1 + 4
	if y == 0 {
		goto r
	}
	o = P
s:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = 0
	q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	switch q {
	case 0:
		goto c
	case 1:
		j = Q
		goto t
	default:
	}
	r = q
	s = Q
u:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	R = int32(uint32(r) >> 1)
	S = R + s
	t = p + S*22
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if l2 != T {
		goto v
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	U = 255
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	W = l3 & U
	if V == W {
		goto w
	}
	X = base.B2i32(uint32(W) < uint32(V))
x:
	Y = X
y:
	if Y != 0 {
		goto z
	}
	u = S
A:
	Z = r - R
	if 1 < uint32(Z) {
		r = Z
		s = u
		goto u
	}
	j = u
t:
	h = p + j*22
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if l2 != k {
		goto B
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	w = l3 & 255
	if v != w {
		goto C
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	ab = l4 & 255
	l = base.B2i32(uint32(ab) < uint32(aa)) - base.B2i32(uint32(aa) < uint32(ab))
d:
	if l != 0 {
		goto D
	}
	if uint32(q) <= uint32(j) {
		goto q
	}
	aU = *(*int64)(unsafe.Add(a, uint32(h)+7))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(h)+14))
	*(*int64)(unsafe.Add(a, uint32(b)+23)) = aV
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	f = k
	g = aG
	goto b
e:
	B = base.B2i32(22 < uint32(l4&z))
	goto f
g:
	C = B
	goto h
i:
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	n = ak
	goto j
E:
	aQ = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+23)) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	f = 1912
	g = 116
	goto b
F:
	aO = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+23)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	f = 1926
	g = 115
	goto b
G:
	aM = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+23)) = aM
	aN = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	f = 1989
	g = 104
	goto b
k:
	G = base.B2i32(i != 0)
	goto l
m:
	H = G
	goto n
o:
	if e == 1 {
		goto H
	}
	I = e
I:
	if l2 == 1989 {
		goto J
	}
	J = base.B2i32(1988 < l2)
K:
	if J != 0 {
		goto G
	}
	if e == 12 {
		goto L
	}
	K = base.B2i32(11 < uint32(e))
M:
	if l2 == 1926 {
		goto N
	}
	L = base.B2i32(1925 < l2)
O:
	if L != 0 {
		goto F
	}
	if e == 7 {
		goto P
	}
	N = base.B2i32(6 < uint32(e))
Q:
	if l2 == 1912 {
		goto R
	}
	O = base.B2i32(1911 < l2)
S:
	if O != 0 {
		goto E
	}
	aI = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+23)) = aI
	aJ = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	f = 1868
	g = 109
	goto b
H:
	I = base.B2i32(7 < uint32(i))
	goto I
J:
	J = I
	goto K
L:
	K = base.B2i32(24 < uint32(i))
	goto M
N:
	L = K
	goto O
P:
	N = base.B2i32(29 < uint32(i))
	goto Q
R:
	O = N
	goto S
r:
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	o = aC
	goto s
c:
	if l2 <= 0 {
		goto T
	}
	aY = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	if uint32(l2) < 1000 {
		goto U
	}
	af = base.B2i32(uint32(l2-2050) < 4294967196)
V:
	ag = l2
	ah = af
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ag
	a0 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(ah)
	goto p
v:
	Y = base.B2i32(l2 < T)
	goto y
w:
	X = base.B2i32(uint32(l4&U) < uint32(aD))
	goto x
z:
	u = s
	goto A
B:
	l = base.B2i32(l2 < k) - base.B2i32(k < l2)
	goto d
C:
	l = base.B2i32(uint32(w) < uint32(v)) - base.B2i32(uint32(v) < uint32(w))
	goto d
D:
	ac = j + base.B2i32(l == -1)
	if ac == 0 {
		goto c
	}
	ad = 22
	x = p + ac*ad
	ae = x - 15
	aS = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(ae)+7))
	*(*int64)(unsafe.Add(a, uint32(b)+23)) = aT
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(x-16))))
	aF = *(*int32)(unsafe.Add(a, uint32(x-ad)))
	f = aF
	g = aE
	goto b
T:
	aW = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	ag = 1 - l2
	ah = 3
	goto W
U:
	af = 3
	goto V
}
func Fn578(m *base.Module, l0 float64, l1 float64) float64 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var ci, i, am, n, e, an, ao, ap, aq, ar, as, cj, at, o, ck, b int32
	var au, av, aw, cl, ax, p, ay, az, C, aA, cm, aB, I, aC, aD, aE int32
	var J, j, aF, aG, aH, K int32
	var L, aI, aJ, aK, aL, D, q, aM, N, O, aN, P, aO, c, cn, f int64
	var aP, aQ, aR, Q, aS, aT, aU, aV, aW, aX, aY, R, aZ, S, a0, a1 int64
	var E, a2, a3, a4, T, U, a5, co, cp, cq, cr, a6, a7, r, h, a8 int64
	var a9, cs, ct, k, ba, bb, bc, bd, be, s, bf, bg, bh, V, bi, bj int64
	var W, bk, bl, bm, bn, t, bo, bp, bq, X, br, cu, bs, bt, F, g int64
	var u, Y, bu, bv, bw, bx, v, by, bz, bA, Z, bB, cv, cw, aa, ab int64
	var G, bC, bD, bE, bF, bG, w, bH, bI, bJ, ac, bK, cx, ad, bL, bM int64
	var bN, bO, x, bP, bQ, bR, ae, bS, cy, cz, bT, bU, y, l, bV, af int64
	var ag, ah, bW, bX, bY, bZ, z, b0, b1, b2, ai, b3, b4, cA, cB, cC int64
	var aj, b5, b6, b7, b8, b9, A, ca, cb, cc, ak, cd, ce, cf, al, B int64
	var cg int64
	var ch, H float64
	ci = m.G0
	i = ci - 32
	m.G0 = i
	L = base.I64_reinterpret_f64(l0)
	aI = 9218868437227405312
	if L&aI == aI {
		goto c
	}
	aJ = 0
	aK = base.I64_reinterpret_f64(l1)
	if (aJ-aK)&9218868437227405312 == aJ {
		goto c
	}
	aL = 9223372036854775807
	D = L & aL
	q = aK & aL
	if uint64(D) < uint64(q) {
		H = l0
		goto a
	}
	aM = D - 4503599627370496
	if uint64(aM) <= uint64(D) {
		goto k
	}
	N = 0
l:
	O = D - N&9218868437227405312
	aN = q - 4503599627370496
	if uint64(aN) <= uint64(q) {
		goto m
	}
	P = 0
n:
	aO = P & 9218868437227405312
	c = q - aO
	if uint64(c<<1) <= uint64(O) {
		goto o
	}
	f = O
p:
	aP = 52
	aQ = int64(uint64(N) >> (uint(aP) % 64))
	am = base.I32_wrap_i64(aQ)
	aR = int64(uint64(P) >> (uint(aP) % 64))
	n = base.I32_wrap_i64(aR)
	e = am - n
	if uint32(e) <= 31 {
		goto q
	}
	if 64 <= uint32(e) {
		goto d
	}
	as = i + 16
	a3 = 0
	if e&64 == 0 {
		goto r
	}
	T = 0
	U = f << (uint(base.I64_extend_i32_u(e)) % 64)
e:
	*(*int64)(unsafe.Add(a, uint32(as))) = T
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = U
	a5 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	if uint64(c) <= uint64(a5) {
		goto d
	}
	co = *(*int64)(unsafe.Add(a, uint32(i)+16))
	cj = m.G0
	at = 32
	o = cj - at
	m.G0 = o
	m.StepsLeft = d - 1
	Fn577(m, o, co, a5, c)
	a = m.M
	d = m.StepsLeft
	cp = *(*int64)(unsafe.Add(a, uint32(o)+16))
	cq = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cq
	*(*int64)(unsafe.Add(a, uint32(i))) = cp
	m.G0 = o + at
	cr = *(*int64)(unsafe.Add(a, uint32(i)))
	B = cr
f:
	cg = L & int64(-9223372036854775807-1)
	if base.B2i32(B == 0) == 0 {
		goto s
	}
	H = base.F64_reinterpret_i64(cg)
a:
	m.G0 = i + 32
	m.StepsLeft = d
	return H
d:
	ck = m.G0
	b = ck - 144
	m.G0 = b
	if base.B2i32(uint64(c<<1) <= uint64(f))|base.B2i32(4611686018427387904 <= uint64(c)) != 0 {
		goto b
	}
	a6 = c - 1
	if base.B2i32(c&a6 == 0) == 0 {
		goto t
	}
	if 64 <= uint32(e) {
		al = 0
		goto g
	}
	al = a6 & (f << (uint(base.I64_extend_i32_u(e)) % 64))
g:
	m.G0 = b + 144
	B = al
	goto f
u:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ch = base.F64_mul(l0, l1)
	H = base.F64_div(ch, ch)
	goto a
k:
	N = aM
	goto l
m:
	P = aN
	goto n
o:
	if q == aO {
		goto u
	}
	cn = base.I64_rem_u_s(O, c)
	f = cn
	goto p
q:
	if aQ == aR {
		E = f
		goto h
	}
	an = e & 3
	if uint32(n-am) <= 4294967292 {
		goto v
	}
	aZ = f
w:
	S = aZ
	aq = 0 - an
x:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint64(c) <= uint64(S) {
		goto y
	}
	a0 = 0
z:
	a1 = (S - a0) << 1
	ar = aq + 1
	if ar != 0 {
		S = a1
		aq = ar
		goto x
	}
	E = a1
h:
	if uint64(c) <= uint64(E) {
		goto A
	}
	a2 = 0
B:
	B = E - a2
	goto f
v:
	Q = f
	ao = e & 28
C:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint64(c) <= uint64(Q) {
		goto D
	}
	aS = 0
E:
	aT = (Q - aS) << 1
	if uint64(c) <= uint64(aT) {
		goto F
	}
	aU = 0
G:
	aV = (aT - aU) << 1
	if uint64(c) <= uint64(aV) {
		goto H
	}
	aW = 0
I:
	aX = (aV - aW) << 1
	if uint64(c) <= uint64(aX) {
		goto J
	}
	aY = 0
K:
	R = (aX - aY) << 1
	ap = ao - 4
	if ap != 0 {
		Q = R
		ao = ap
		goto C
	}
	if an == 0 {
		E = R
		goto h
	}
	aZ = R
	goto w
D:
	aS = c
	goto E
F:
	aU = c
	goto G
H:
	aW = c
	goto I
J:
	aY = c
	goto K
y:
	a0 = c
	goto z
A:
	a2 = c
	goto B
r:
	if e == 0 {
		T = f
		U = a3
		goto e
	}
	a4 = base.I64_extend_i32_u(e)
	T = f << (uint(a4) % 64)
	U = a3<<(uint(a4)%64) | int64(uint64(f)>>(uint(base.I64_extend_i32_u(0-e))%64))
	goto e
b:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	au = base.I32_wrap_i64(base.I64_clz(c))
	av = au - 2
	a7 = base.I64_extend_i32_u(av)
	r = c << (uint(a7) % 64)
	if base.B2i32(uint64(r) <= 2305843009213693952)|base.B2i32(4611686018427387904 <= uint64(r)) != 0 {
		goto b
	}
	h = r << 1
	if uint64(h) <= uint64(f) {
		goto b
	}
	aw = b + 128
	cl = m.G0
	ax = 32
	p = cl - ax
	m.G0 = p
	a8 = 0
	a9 = int64(-9223372036854775807-1) - h
	m.StepsLeft = d - 1
	Fn577(m, p, a8, a9, h)
	a = m.M
	d = m.StepsLeft
	cs = *(*int64)(unsafe.Add(a, uint32(p)))
	ct = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = ct
	*(*int64)(unsafe.Add(a, uint32(aw))) = cs
	m.G0 = p + ax
	ay = b + 112
	k = *(*int64)(unsafe.Add(a, uint32(b)+128))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+136))
	bb = 4294967295
	bc = h & bb
	bd = k & bb
	be = bc * bd
	s = 32
	bf = int64(uint64(h) >> (uint(s) % 64))
	bg = bd * bf
	bh = int64(uint64(k) >> (uint(s) % 64))
	V = bg + bc*bh
	bi = be + V<<(uint(s)%64)
	*(*int64)(unsafe.Add(a, uint32(ay))) = bi
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(bi) < uint64(be))) + (bf*bh + (base.I64_extend_i32_u(base.B2i32(uint64(V) < uint64(bg)))<<(uint(s)%64) | int64(uint64(V)>>(uint(s)%64)))) + (k*a8 + ba*h)
	az = b + 96
	bj = 1
	W = f << (uint(bj) % 64)
	bk = 4294967295
	bl = W & bk
	bm = k & bk
	bn = bl * bm
	t = 32
	bo = int64(uint64(W) >> (uint(t) % 64))
	bp = bm * bo
	bq = int64(uint64(k) >> (uint(t) % 64))
	X = bp + bl*bq
	br = bn + X<<(uint(t)%64)
	*(*int64)(unsafe.Add(a, uint32(az))) = br
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(br) < uint64(bn))) + (bo*bq + (base.I64_extend_i32_u(base.B2i32(uint64(X) < uint64(bp)))<<(uint(t)%64) | int64(uint64(X)>>(uint(t)%64)))) + (k*0 + (ba|bj)*W)
	cu = *(*int64)(unsafe.Add(a, uint32(b)+120))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+112))
	bt = 0
	F = a9 - cu - base.I64_extend_i32_u(base.B2i32(bs != bt))
	g = bt - bs
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	C = e + av
	if uint32(C) <= 62 {
		y = u
		l = Y
		j = C
		goto i
	}
	aA = e + au - 65
	cm = base.I32_div_u_s(aA, int32(63))
	if cm&1 == 0 {
		goto L
	}
	aa = u
	ab = Y
	I = C
M:
	if uint32(aA) < 63 {
		y = aa
		l = ab
		j = I
		goto i
	}
	G = aa
	bC = ab
	aC = I
N:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aD = b - -64
	bD = 4294967295
	bE = G & bD
	bF = g & bD
	bG = bE * bF
	w = 32
	bH = int64(uint64(G) >> (uint(w) % 64))
	bI = bF * bH
	bJ = int64(uint64(g) >> (uint(w) % 64))
	ac = bI + bE*bJ
	bK = bG + ac<<(uint(w)%64)
	*(*int64)(unsafe.Add(a, uint32(aD))) = bK
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(bK) < uint64(bG))) + (bH*bJ + (base.I64_extend_i32_u(base.B2i32(uint64(ac) < uint64(bI)))<<(uint(w)%64) | int64(uint64(ac)>>(uint(w)%64)))) + (g*0 + F*G)
	aE = b + 48
	cx = *(*int64)(unsafe.Add(a, uint32(b)+72))
	ad = cx + int64(uint64(bC)>>1)
	bL = 4294967295
	bM = ad & bL
	bN = g & bL
	bO = bM * bN
	x = 32
	bP = int64(uint64(ad) >> (uint(x) % 64))
	bQ = bN * bP
	bR = int64(uint64(g) >> (uint(x) % 64))
	ae = bQ + bM*bR
	bS = bO + ae<<(uint(x)%64)
	*(*int64)(unsafe.Add(a, uint32(aE))) = bS
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(bS) < uint64(bO))) + (bP*bR + (base.I64_extend_i32_u(base.B2i32(uint64(ae) < uint64(bQ)))<<(uint(x)%64) | int64(uint64(ae)>>(uint(x)%64)))) + (g*0 + F*ad)
	cy = *(*int64)(unsafe.Add(a, uint32(b)+56))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+64))
	bT = cy + int64(uint64(cz)>>1)
	bU = *(*int64)(unsafe.Add(a, uint32(b)+48))
	J = aC - 126
	if 62 < uint32(J) {
		G = bT
		bC = bU
		aC = J
		goto N
	}
	y = bT
	l = bU
	j = J
i:
	aF = b + 32
	if j&64 == 0 {
		goto O
	}
	af = 0
	ag = l << (uint(base.I64_extend_i32_u(j)) % 64)
j:
	*(*int64)(unsafe.Add(a, uint32(aF))) = af
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = ag
	aG = b + 16
	ah = int64(uint64(y) >> (uint(base.I64_extend_i32_u(j^63)) % 64))
	bW = 4294967295
	bX = ah & bW
	bY = g & bW
	bZ = bX * bY
	z = 32
	b0 = int64(uint64(ah) >> (uint(z) % 64))
	b1 = bY * b0
	b2 = int64(uint64(g) >> (uint(z) % 64))
	ai = b1 + bX*b2
	b3 = bZ + ai<<(uint(z)%64)
	*(*int64)(unsafe.Add(a, uint32(aG))) = b3
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(b3) < uint64(bZ))) + (b0*b2 + (base.I64_extend_i32_u(base.B2i32(uint64(ai) < uint64(b1)))<<(uint(z)%64) | int64(uint64(ai)>>(uint(z)%64)))) + (g*0 + F*ah)
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aj = base.I64_extend_i32_u(base.B2i32(uint64(b4+cA&-2) < uint64(b4))) + (cB + cC&9223372036854775807) + 2
	b5 = 0
	b6 = 4294967295
	b7 = h & b6
	b8 = aj & b6
	b9 = b7 * b8
	A = 32
	ca = int64(uint64(h) >> (uint(A) % 64))
	cb = b8 * ca
	cc = int64(uint64(aj) >> (uint(A) % 64))
	ak = cb + b7*cc
	cd = b9 + ak<<(uint(A)%64)
	*(*int64)(unsafe.Add(a, uint32(b))) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(cd) < uint64(b9))) + (ca*cc + (base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(cb)))<<(uint(A)%64) | int64(uint64(ak)>>(uint(A)%64)))) + (aj*b5 + b5*h)
	ce = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(r) <= uint64(ce) {
		goto P
	}
	cf = 0
Q:
	al = int64(uint64(ce-cf) >> (uint(a7) % 64))
	goto g
L:
	aB = b + 80
	bu = 4294967295
	bv = u & bu
	bw = g & bu
	bx = bv * bw
	v = 32
	by = int64(uint64(u) >> (uint(v) % 64))
	bz = bw * by
	bA = int64(uint64(g) >> (uint(v) % 64))
	Z = bz + bv*bA
	bB = bx + Z<<(uint(v)%64)
	*(*int64)(unsafe.Add(a, uint32(aB))) = bB
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(bB) < uint64(bx))) + (by*bA + (base.I64_extend_i32_u(base.B2i32(uint64(Z) < uint64(bz)))<<(uint(v)%64) | int64(uint64(Z)>>(uint(v)%64)))) + (g*0 + F*u)
	cv = *(*int64)(unsafe.Add(a, uint32(b)+88))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+80))
	aa = cv + int64(uint64(Y)>>1)
	ab = cw
	I = C - 63
	goto M
O:
	if j == 0 {
		af = l
		ag = y
		goto j
	}
	bV = base.I64_extend_i32_u(j)
	af = l << (uint(bV) % 64)
	ag = y<<(uint(bV)%64) | int64(uint64(l)>>(uint(base.I64_extend_i32_u(0-j))%64))
	goto j
P:
	cf = r
	goto Q
s:
	aH = 52 - (base.I32_wrap_i64(base.I64_clz(B)) ^ 63)
	if uint32(aH) < uint32(n) {
		goto R
	}
	K = n
S:
	H = base.F64_reinterpret_i64(base.I64_extend_i32_u(n-K)<<52 + cg + B<<(uint(base.I64_extend_i32_u(K))%64))
	goto a
R:
	K = aH
	goto S
}
func Fn785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, c, aD, T, aE, aF, aG, U, aH, V, k, aI, aJ, aK, aL, aM int32
	var W, X, aN, aO, aP, aQ, h, Y, aR, Z, aS, x, aa, aT, y, t int32
	var aU, aV, z, ab, ac, A, B, ad, ae, af, C, ag, ah, ai, aW, aX int32
	var aY, aZ, D, E, F, u, a0, aj, i, a1, e, ak, l, a2, j, a3 int32
	var d, f, G, p, al, q, am, an, ao, H, I, ap, aq, ar, a4, a5 int32
	var as, at, au, J, v, a6, n, a7, K, a8, g, L, a9, w, ba, N int32
	var av, aw, O, r, ax, P, Q, ay, az, aA, bb, R, bc, bd, be, S int32
	var bf, s, bg, bh, bi, bj, bk, bl, o, bm, bn, bo, bp, bq, br, bs int32
	var aB, bt int32
	_, _, _, _, _ = aD, aV, a2, a7, ba
	aC = m.G0
	c = aC - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 187
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 16
	m.StepsLeft = b - 1
	aD = Fn805(m, c+4, l4+28)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = 25946928
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aE
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[14]))))
	if aF != -1 {
		goto i
	}
j:
	aG = *(*int32)(unsafe.Add(a, _consts[15]))
	U = aG - 1
	aH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32((aH-V)>>2) <= uint32(U) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(V+U<<2)))
	if k == 0 {
		goto d
	}
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	m.StepsLeft = b - 1
	aK = Fn784(m, c+128, l2, l3, c+4, aJ, l5, c+136, k, c+8, c+140, c+116)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		goto k
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if s == 0 {
		o = 1
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bg != bh {
		o = 0
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+36))
	m.StepsLeft = b - 1
	bk = m.T0[bj].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	if bk != -1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	o = 1
b:
	if l2 == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if bm != bn {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+36))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if o^base.B2i32(bq == -1) != 0 {
		goto c
	}
e:
	br = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = br | 2
c:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+128))
	m.StepsLeft = b - 1
	Fn806(m, c+4)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	if aB != 0 {
		goto p
	}
q:
	m.G0 = c + 144
	m.StepsLeft = b
	return bs
i:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = c + 132
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = c + 140
	m.StepsLeft = b - 1
	Fn605(m, 25946928, c+136, 186)
	a = m.M
	b = m.StepsLeft
	goto j
d:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(l6)+11)))
	if aL < 0 {
		goto r
	}
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l6)+11)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(X)
s:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+136)))
	if aN == 1 {
		goto t
	}
u:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	m.StepsLeft = b - 1
	aZ = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, k, 48)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+140))
	F = E - 1
	if uint32(F) <= uint32(D) {
		i = D
		goto f
	}
	u = D
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a0 != aZ&255 {
		i = u
		goto f
	}
	aj = u + 1
	if aj != F {
		u = aj
		goto v
	}
	i = F
f:
	a1 = m.G0
	e = a1 - 16
	m.G0 = e
	if i == E {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	l = int32(*(*int8)(unsafe.Add(a, uint32(l6)+11)))
	a2 = base.B2i32(l < 0)
	if l < 0 {
		goto w
	}
	j = 10
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	if l < 0 {
		goto y
	}
	d = l
z:
	f = E - i
	G = *(*int32)(unsafe.Add(a, uint32(l6)))
	if l < 0 {
		goto A
	}
	p = l6
B:
	if uint32(p) <= uint32(i) {
		goto C
	}
D:
	q = f + d
	if uint32(f) <= uint32(j-d) {
		goto E
	}
	if 2147483639 <= uint32(q) {
		goto g
	}
	an = j << 1
	if uint32(an) < uint32(q) {
		goto F
	}
	ao = an
G:
	if 1073741811 < uint32(j) {
		goto H
	}
	H = ao&2147483640 + 8
I:
	m.StepsLeft = b - 1
	I = Fn909(m, H)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto J
	}
K:
	if l < 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l6))) = I
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = H | -2147483648
	ap = I
N:
	aq = d + ap
	if f != 0 {
		goto O
	}
P:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(f+aq))) = uint8(ar)
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(l6)+11)))
	if a4 < ar {
		goto Q
	}
	a5 = q & 127
	*(*uint8)(unsafe.Add(a, uint32(l6)+11)) = uint8(a5)
a:
	m.G0 = e + 16
	goto l
r:
	aM = *(*int32)(unsafe.Add(a, uint32(l6)))
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = W
	goto s
t:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	m.StepsLeft = b - 1
	aQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, k, 45)
	a = m.M
	b = m.StepsLeft
	h = int32(*(*int8)(unsafe.Add(a, uint32(l6)+11)))
	if 0 <= h {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	x = aS & 2147483647
	aa = x - 1
	if Z != aa {
		goto S
	}
	if 2147483639 <= uint32(x) {
		goto T
	}
	y = x
	t = aa
U:
	aU = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	aV = base.B2i32(h < 0)
	if h < 0 {
		goto V
	}
	z = 10
W:
	ab = z << 1
	if uint32(ab) < uint32(y) {
		goto X
	}
	ac = ab
Y:
	if 1073741811 < uint32(z) {
		goto Z
	}
	A = ac&2147483640 + 8
aa:
	m.StepsLeft = b - 1
	B = Fn909(m, A)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(l6)))
	if t != 0 {
		goto ab
	}
ac:
	if h < 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l6))) = B
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = A | -2147483648
	af = B
	C = t
af:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = C + 1
	ag = af
	ah = C
ag:
	ai = ag + ah
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+1)) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(aQ)
	goto u
T:
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Y = 10
	if h == Y {
		y = 11
		t = Y
		goto U
	}
	aR = (h + 1) & 127
	*(*uint8)(unsafe.Add(a, uint32(l6)+11)) = uint8(aR)
	ag = l6
	ah = h
	goto ag
S:
	aT = *(*int32)(unsafe.Add(a, uint32(l6)))
	af = aT
	C = Z
	goto af
V:
	z = aU&2147483647 - 1
	goto W
X:
	ac = y
	goto Y
Z:
	A = 2147483640
	goto aa
ab:
	if h < 0 {
		goto ah
	}
	ae = l6
ai:
	base.MemoryCopy(m, B, ae, t)
	goto ac
ah:
	ae = ad
	goto ai
ad:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto ae
g:
	m.StepsLeft = b - 1
	Fn155(m, 8493326)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	j = ak&2147483647 - 1
	goto x
y:
	d = a3
	goto z
aj:
	if 2147483639 <= uint32(f) {
		goto g
	}
	if uint32(f) <= 10 {
		goto ak
	}
	as = 2147483640
	at = f & as
	m.StepsLeft = b - 1
	au = Fn909(m, at+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = at - as
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = au
	J = au
al:
	if f != 0 {
		goto am
	}
an:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(f+J))) = uint8(v)
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = int32(*(*int8)(unsafe.Add(a, uint32(e)+15)))
	a7 = base.B2i32(n < v)
	if n < v {
		goto ao
	}
	K = e + 4
ap:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n < v {
		goto aq
	}
	g = n
ar:
	if uint32(j-d) < uint32(g) {
		goto as
	}
	if g == 0 {
		S = n
		goto h
	}
	if g != 0 {
		goto at
	}
au:
	R = g + d
	bc = int32(*(*int8)(unsafe.Add(a, uint32(l6)+11)))
	if bc < 0 {
		goto av
	}
	bd = R & 127
	*(*uint8)(unsafe.Add(a, uint32(l6)+11)) = uint8(bd)
aw:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(R+p))) = uint8(be)
	S = n
h:
	if 0 <= base.I32_extend8_s(S) {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	p = G
	goto B
C:
	al = d + p
	if uint32(i) < uint32(al+1) {
		goto aj
	}
	goto D
E:
	if ak < 0 {
		goto ax
	}
	am = l6
ay:
	ap = am
	goto N
ax:
	am = G
	goto ay
F:
	ao = q
	goto G
H:
	H = 2147483640
	goto I
J:
	base.MemoryCopy(m, I, p, d)
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto M
O:
	base.MemoryCopy(m, aq, i, f)
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = q
	goto a
ak:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(f)
	J = e + 4
	goto al
am:
	base.MemoryCopy(m, J, i, f)
	goto an
ao:
	K = a6
	goto ap
aq:
	g = a8
	goto ar
as:
	L = j + (d - j + g)
	if uint32(L) < 2147483639 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	S = bb
	goto h
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	w = int32(*(*int8)(unsafe.Add(a, uint32(l6)+11)))
	ba = base.B2i32(w < 0)
	if w < 0 {
		goto aB
	}
	N = 10
aC:
	av = N << 1
	if uint32(av) < uint32(L) {
		goto aD
	}
	aw = av
aE:
	if 1073741811 < uint32(N) {
		goto aF
	}
	O = aw&2147483640 + 8
aG:
	m.StepsLeft = b - 1
	r = Fn909(m, O)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(l6)))
	if w < 0 {
		goto aH
	}
	P = l6
aI:
	if d != 0 {
		goto aJ
	}
aK:
	if g != 0 {
		goto aL
	}
aM:
	Q = d - d
	ay = 0
	if base.B2i32(Q == ay)|base.B2i32(d == d) == ay {
		goto aN
	}
aO:
	az = d + g + Q
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(r+az))) = uint8(aA)
	if w < aA {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l6))) = r
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = O | -2147483648
	goto aA
aB:
	N = a9&2147483647 - 1
	goto aC
aD:
	aw = L
	goto aE
aF:
	O = 2147483640
	goto aG
aH:
	P = ax
	goto aI
aJ:
	base.MemoryCopy(m, r, P, d)
	goto aK
aL:
	base.MemoryCopy(m, r+d, K, g)
	goto aM
aN:
	base.MemoryCopy(m, r+d+g, P+d, Q)
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
	goto aQ
at:
	base.MemoryCopy(m, al, K, g)
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = R
	goto aw
m:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+128))
	o = base.B2i32(bl == 0)
	goto b
n:
	if o != 0 {
		goto e
	}
	goto c
o:
	if o == 0 {
		goto e
	}
	goto c
p:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	m.T0[bt].(func(*base.Module, int32))(m, aB)
	a = m.M
	b = m.StepsLeft
	goto q
}
func Fn1493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, p, C, ah, ai, aj, ak, al, f, D, am, E, an, ao, ap int32
	var aq, ar, as, d, w, at, F, au, G, H, av, aw, I, J, ax, ay int32
	var h, e, az, aA, aB, K, aC, aD, aE, aF, g, aG, x, aH, L, y int32
	var N, aI, O, aJ, P, Q, R, S, T, aK, U, aL, aM, V, W, aN int32
	var X, aO, i, q, aP, aQ, Y, Z, aa int32
	var n, aR, k, r, s, aS, t, aT, u, ab, l int64
	var z, ac, ad, ae, aU, A, aV, aW, af, v, ag, o, B float64
	j = m.G0
	c = j + -64
	m.G0 = c
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if n&-4294967296 != -498216206336 {
		k = n
		goto d
	}
	p = base.I32_wrap_i64(n)
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai == 25361976 {
		goto k
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if aj&48 != 0 {
		k = n
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if al != 25437567 {
		k = n
		goto d
	}
	f = p
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if am&48 != 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if an != 25437567 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+672))
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ap == ar {
		goto o
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if as != 0 {
		h = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d == 0 {
		h = d
		goto b
	}
	w = d & -1048576
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if at != 0 {
		h = d
		goto b
	}
	F = w - -64
	au = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(d)>>6)&16380-256)))))
	G = int32(uint32(d) >> 3)
	if int32(uint32(au)>>(uint(G)%32))&1 != 0 {
		h = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(w)+32))
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+8))))
	if av != 0 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if aw == 1 {
		h = d
		goto b
	}
	I = 1
	J = G&131071 + I
	ax = 0
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(J)>>3)&32764-256)))))
	if int32(uint32(ay)>>(uint(J)%32))&I == ax {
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
		goto q
	}
r:
	if e == 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB == 25361976 {
		x = e
		goto f
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k = aR
d:
	if 18446743528248705024 <= uint64(k) {
		goto t
	}
	K = 0
u:
	switch K {
	case 0, 2:
		g = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[16])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	m.G0 = c - -64
	m.StepsLeft = b
	return Y
f:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + 12
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = x
	L = 16
	z = *(*float64)(unsafe.Add(a, uint32(x+L)))
	if l1 != 0 {
		goto D
	}
	y = 8637704
E:
	r = *(*int64)(unsafe.Add(a, uint32(y)))
	if uint64(r) <= 18446743536838639615 {
		goto F
	}
	N = 0
	m.StepsLeft = b - 1
	aI = Fn1672(m, l0, y, j+-24)
	a = m.M
	b = m.StepsLeft
	if aI == N {
		q = N
		goto e
	}
G:
	if base.F64_eq(z, z) != 0 {
		goto H
	}
	s = 0
I:
	if uint32(l1) <= 1 {
		goto J
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if uint64(t) <= 18446743536838639615 {
		goto K
	}
	T = 0
	m.StepsLeft = b - 1
	aK = Fn1672(m, l0, l2+24, j+-32)
	a = m.M
	b = m.StepsLeft
	if aK == T {
		q = T
		goto e
	}
L:
	if l1 != 2 {
		goto M
	}
	aT = base.I64_div_u_s(s+46387767571200000, int64(86400000))
	U = 3
	aL = base.I32_rem_u_s(base.I32_wrap_i64(aT)<<2|U, int32(146097))
	aM = base.I32_div_u_s((aL|U)*2939745, int32(11758980))
	V = aM
N:
	W = 2141
	aN = base.I32_div_u_s((V*W+1305)&65535, W)
	A = base.F64_convert_i32_u(aN + 1)
h:
	aV = *(*float64)(unsafe.Add(a, uint32(c)+40))
	aW = *(*float64)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	af = Fn1377(m, aV, aW, A)
	a = m.M
	b = m.StepsLeft
	ab = base.I64_rem_s(s, int64(86400000))
	if uint64(base.I64_reinterpret_f64(af)&9223372036854775807) < 9218868437227405312 {
		goto O
	}
	v = math.Float64frombits(uint64(0x7ff8000000000000))
P:
	if base.F64_le(base.F64_abs(v), float64(8.64e+15)) == 0 {
		o = math.Float64frombits(uint64(0xffffffffffffffff))
		goto i
	}
	ag = float64(0)
	if base.F64_eq(v, ag) != 0 {
		o = ag
		goto i
	}
	o = base.F64_add(base.F64_trunc(v), float64(0))
i:
	i = *(*int32)(unsafe.Add(a, uint32(c)+60))
	l = -523986010112
	*(*int64)(unsafe.Add(a, uint32(i+72))) = l
	*(*int64)(unsafe.Add(a, uint32(i - -64))) = l
	*(*int64)(unsafe.Add(a, uint32(i+56))) = l
	*(*int64)(unsafe.Add(a, uint32(i+48))) = l
	*(*int64)(unsafe.Add(a, uint32(i+40))) = l
	*(*int64)(unsafe.Add(a, uint32(i+32))) = l
	if base.F64_ne(o, o) != 0 {
		goto Q
	}
	B = o
R:
	*(*float64)(unsafe.Add(a, uint32(i+16))) = B
	*(*float64)(unsafe.Add(a, uint32(l2))) = B
	q = 1
e:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Y = q
	Z = aP
	aa = aQ
	goto g
j:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + -12
	Y = 0
	Z = aG
	aa = l0 + 12
	goto g
k:
	x = p
	goto f
m:
	e = f
	goto c
n:
	e = f
	goto c
o:
	e = f
	goto c
p:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	e = d
	goto c
q:
	if f != e {
		f = e
		goto l
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto j
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8464847
	*(*int32)(unsafe.Add(a, uint32(c))) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 2)
	a = m.M
	b = m.StepsLeft
	goto j
x:
	g = 8477382
	goto a
y:
	g = 8534366
	goto a
z:
	aC = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	g = aF
	goto a
A:
	g = 8411591
	goto a
C:
	g = 8479425
	goto a
B:
	g = 8493787
	goto a
v:
	g = 8480040
	goto a
w:
	g = 8529440
	goto a
t:
	K = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto u
D:
	y = l2 + L
	goto E
F:
	if uint64(r) < 18446743528248705024 {
		goto S
	}
	ac = base.F64_convert_i32_s(base.I32_wrap_i64(r))
T:
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ac
	goto G
S:
	ac = base.F64_reinterpret_i64(r)
	goto T
H:
	s = base.I64_trunc_sat_f64_s(z)
	goto I
M:
	u = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	if uint64(u) <= 18446743536838639615 {
		goto U
	}
	X = 0
	m.StepsLeft = b - 1
	aO = Fn1672(m, l0, l2+32, j+-40)
	a = m.M
	b = m.StepsLeft
	if aO == X {
		q = X
		goto e
	}
	aU = *(*float64)(unsafe.Add(a, uint32(c)+24))
	A = aU
	goto h
J:
	aS = base.I64_div_u_s(s+46387767571200000, int64(86400000))
	O = 3
	aJ = base.I32_rem_u_s(base.I32_wrap_i64(aS)<<2|O, int32(146097))
	P = (aJ | O) * 2939745
	Q = base.I32_div_u_s(P, int32(11758980))
	R = int32(uint32(Q*2141+132377) >> 16)
	if 3598247879 < uint32(P) {
		goto V
	}
	S = R
W:
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_s(S)
	V = Q
	goto N
V:
	S = R - 12
	goto W
K:
	if uint64(t) < 18446743528248705024 {
		goto X
	}
	ad = base.F64_convert_i32_s(base.I32_wrap_i64(t))
Y:
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ad
	goto L
X:
	ad = base.F64_reinterpret_i64(t)
	goto Y
U:
	if uint64(u) < 18446743528248705024 {
		goto Z
	}
	ae = base.F64_convert_i32_s(base.I32_wrap_i64(u))
aa:
	A = ae
	goto h
Z:
	ae = base.F64_reinterpret_i64(u)
	goto aa
O:
	v = base.F64_add(base.F64_mul(af, float64(8.64e+07)), base.F64_convert_i32_s(base.I32_wrap_i64(ab>>63)&86400000+base.I32_wrap_i64(ab)))
	goto P
Q:
	B = math.Float64frombits(uint64(0x7ff8000000000000))
	goto R
}
func Fn1586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bf, c, bg, bh, bi, k, bj, bk, ag, ah, bl, ai, h, d, A, bm int32
	var aj, bn, bo, bp, bq, br, ak, al, I, am, s, bs, B, bt, l, J int32
	var bu, bv, bw, bx, by, an, u, ao, bz, bA, ap, aq, ar, bB, as, bC int32
	var bD, bE, at, au, av, K, bF, C, bG, bH, e, aw, bI, L, v, bJ int32
	var ax, bK, bL, bM, bN, bO, bP, N, bQ, bR, bS, ay, bT, bU, bV, bW int32
	var bX, bY, bZ, az, b0, b1, b2, b3, b4, b5, b6, b7, b8, aA, b9, O int32
	var aB, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, aC, P, aD, ck, cl int32
	var aE, aF, cm, cn, aG, co, cp, w, cq, t, i, D, cr, Q, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, R, S, cC, x, cD, cE, y, cF int32
	var cG, cH, cI, T, U, V, aH, cJ, cK, cL, cM, aI, aJ, aK, aL, cN int32
	var E, cO, n, W, aM, aN, cP, j, aO, o, p, aP, aQ, aR, cQ, cR int32
	var aS, X, cS, cT, cU, aT, aU, aV, aW, cV, aX, cW, cX, cY, F, cZ int32
	var c0, c1, aY, aZ, f, G, a0, c2, c3, q, a1, c4, a2, c5, c6, a3 int32
	var c7, c8, c9, da, db, a4, r, Y, a5, Z, g, a6, dc, dd, de, aa int32
	var a7, a8, df, dg, dh, di, dj, a9, ba, bb, H, ab, bc, dk, ac, ad int32
	var bd, ae, z, dl, dm, dn, do int32
	var dp, af, be, dq int64
	bf = m.G0
	c = bf - 48
	m.G0 = c
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	k = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bk
	ag = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ag
	ah = c + 36
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah
	bl = *(*int32)(unsafe.Add(a, uint32(ag+56)))
	ai = *(*int32)(unsafe.Add(a, uint32(bl)+804))
	if ai != 0 {
		goto u
	}
	h = m.G0
	d = h + -64
	m.G0 = d
	A = c + 44
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	aj = *(*int32)(unsafe.Add(a, uint32(bm+56)))
	bn = *(*int32)(unsafe.Add(a, uint32(aj)+656))
	if bn != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	bo = Fn6632(m, l0, A, 82, 1)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto w
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+56)))
	ak = br
x:
	al = *(*int32)(unsafe.Add(a, uint32(ak)+660))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = al
	I = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -44
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = am
	if al == 0 {
		goto y
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = s
	bs = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(bs)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 1
	B = h + -32
	bt = m.G0
	l = bt - 16
	m.G0 = l
	J = *(*int32)(unsafe.Add(a, uint32(h+-36)))
	if J == s {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+56)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if J != bx {
		goto h
	}
	m.StepsLeft = b - 1
	by = Fn5435(m, l0, B)
	a = m.M
	b = m.StepsLeft
	K = by
z:
	m.G0 = l + 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -56
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bF
	if K == 0 {
		y = s
		goto f
	}
	C = h + -48
	bG = 25371408
	bH = m.G0
	e = bH - 48
	m.G0 = e
	aw = 1
	bI = *(*int32)(unsafe.Add(a, _consts[17]))
	if bI == 0 {
		O = aw
		goto i
	}
	L = e + 44
	v = bG
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e + 36
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bJ
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ax
	m.StepsLeft = b - 1
	bK = Fn1091(m, l0, e+12, L)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		goto B
	}
C:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
D:
	O = 0
i:
	m.G0 = e + 48
	if O == 0 {
		y = s
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ca = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[18])))
	dp = int64(*(*uint32)(unsafe.Add(a, uint32(ca)+1056)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l0 + 48
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[19])))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cd | 4
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dp | -489626271744
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ce
	m.StepsLeft = b - 1
	cf = Fn6838(m, l0, C, h+-4, h+-24, 2)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	if cf == 0 {
		y = s
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aD&16384 == 0 {
		goto E
	}
	aG = aC
F:
	co = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aG
	cp = *(*int32)(unsafe.Add(a, uint32(co+56)))
	w = cp + 804
	cq = m.G0
	t = cq - 16
	m.G0 = t
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	if i == 0 {
		goto c
	}
	D = i & -1048576
	cr = *(*int32)(unsafe.Add(a, uint32(D)))
	if cr != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(D)+32))
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+8))))
	if cs == 0 {
		goto c
	}
	ct = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(ct)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if cu == 1 {
		goto G
	}
H:
	cz = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, cz, i, cB)
	a = m.M
	b = m.StepsLeft
c:
	R = *(*int32)(unsafe.Add(a, uint32(h+-32)))
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	if R == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(R&-1048576)))
	if S == 0 {
		goto j
	}
	if i != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = w
	m.StepsLeft = b - 1
	Fn1422(m, S, S+128, t+8, 20)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = t + 16
	y = 1
f:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	T = cH
	U = cI
	V = y
k:
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	m.G0 = d - -64
	if V == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+56)))
	aI = *(*int32)(unsafe.Add(a, uint32(cM)+804))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aI
	*(*int32)(unsafe.Add(a, uint32(k))) = c + 24
	if aI == 0 {
		goto L
	}
	aJ = c + 32
M:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aK
	aL = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	cN = 25376928
	E = c + 8
	cO = m.G0
	n = cO - 16
	m.G0 = n
	W = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if aM == aL {
		goto N
	}
	j = aM
O:
	switch j {
	case 0, 9, 10, 11:
		goto P
	case 1:
		goto Q
	case 2, 3, 4:
		o = 0
		p = j
		goto a
	case 5, 6, 7:
		goto R
	default:
	case 13, 14, 15:
		goto S
	case 17, 18, 19:
		goto T
	case 21, 22, 23:
		goto U
	case 25, 26, 27:
		aO = j
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	do = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	m.G0 = c + 48
	m.StepsLeft = b
	return z
V:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	z = 0
	goto d
L:
	z = 0
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(k))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	aJ = c + 32
	goto M
v:
	ak = aj
	goto x
w:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -44
	T = l0 + 12
	U = bp
	V = 0
	goto k
y:
	T = I
	U = am
	V = 0
	goto k
W:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
h:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if an == 45 {
		goto X
	}
	u = an
Y:
	if base.B2i32(28 <= uint32(u))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(u)%32))&1 == 0) != 0 {
		goto W
	}
	ao = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[21])))
	m.StepsLeft = b - 1
	ap = Fn5881(m, l0, 25377512, bz, J, bA, ao)
	a = m.M
	b = m.StepsLeft
	aq = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ap
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ar
	if ap != 0 {
		goto Z
	}
	at = ao
	au = ar
	av = aq
aa:
	*(*int32)(unsafe.Add(a, uint32(av))) = au
	K = at
	goto z
X:
	u = 2
	goto Y
Z:
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	as = 0
	m.StepsLeft = b - 1
	bC = Fn1633(m, l0, u, base.B2i32(bB != as), l+12, as)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	at = bC
	au = bE
	av = bD
	goto aa
ab:
	O = aw
	goto i
m:
	aA = v + 20
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b9 != 0 {
		v = aA
		goto A
	}
	goto ab
ac:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b2
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(az) | -498216206336
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	m.StepsLeft = b - 1
	b4 = Fn6838(m, l0, C, L, e+24, b3&64511)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	if b4 != 0 {
		goto m
	}
	goto D
B:
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+45)))
	if bR == 0 {
		goto ad
	}
ae:
	if bP&-33554432 != -1610612736 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[18])))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+184))
	if N != bX {
		goto n
	}
o:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	goto m
n:
	m.StepsLeft = b - 1
	az = Fn1092(m, l0, v, L)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto ac
	}
	goto C
ad:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ay = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[18])))
	bT = *(*int32)(unsafe.Add(a, uint32(ay)+1832))
	if N == bT {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ay)+1900))
	if N == bU {
		goto o
	}
	goto ae
E:
	ck = *(*int32)(unsafe.Add(a, uint32(P)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aF = 31
	m.StepsLeft = b - 1
	cm = Fn5878(m, l0, C, aD|16384, cl, int32(uint32(aE)>>6)&(aE<<27>>(uint(aF)%32))&aF)
	a = m.M
	b = m.StepsLeft
	if cm == 0 {
		y = s
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aG = cn
	goto F
G:
	cv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+68))
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx+172)))
	if cw != cy {
		goto c
	}
	goto H
j:
	if i == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = w
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+273)))
	if cD != 1 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(x)+156))
	if w == cE {
		goto af
	}
	m.StepsLeft = b - 1
	Fn1413(m, x+128, t+12)
	a = m.M
	b = m.StepsLeft
	goto b
I:
	cC = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if cC != 0 {
		goto b
	}
	goto J
af:
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = 0
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aH
	cJ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cJ
	z = aH
	goto d
ag:
	if f == 0 {
		goto ah
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = f & -1048576
	c2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if c2 == 0 {
		r = G
		Y = 48
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(G+96)))
	if c3 != 0 {
		r = G
		Y = 56
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+848))
	c4 = *(*int32)(unsafe.Add(a, uint32(q)+852))
	if a1 == c4 {
		goto ai
	}
	a3 = a1
aj:
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+844))
	*(*int32)(unsafe.Add(a, uint32(c7+a3<<2))) = G
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+848))
	*(*int32)(unsafe.Add(a, uint32(q)+848)) = c8 + 1
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c9+96))) = -515396075519
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	db = *(*int32)(unsafe.Add(a, uint32(a0)))
	if db != 0 {
		goto ak
	}
	a4 = 48
al:
	r = da
	Y = a4
p:
	a5 = 16
	Z = Y + r + a5
	*(*int64)(unsafe.Add(a, uint32(f+a5))) = base.I64_extend_i32_u(r) | -498216206336
	g = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if g == 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if a6 != f {
		goto am
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)+192))
	switch dc {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
am:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if df != 1 {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if dg != 0 {
		goto e
	}
	if a6 != 0 {
		goto ap
	}
aq:
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = f
	di = *(*int32)(unsafe.Add(a, uint32(g)+172))
	dj = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(di) < uint32(dj) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
e:
	af = -541165879296
	*(*int64)(unsafe.Add(a, uint32(f+40))) = af
	*(*int64)(unsafe.Add(a, uint32(f+32))) = af
	*(*int64)(unsafe.Add(a, uint32(f+24))) = base.I64_extend_i32_u(l2) | af
	be = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(f+48))) = base.I64_extend_i32_u(Z)
	*(*int64)(unsafe.Add(a, uint32(f+56))) = be & 4294967295
	*(*int64)(unsafe.Add(a, uint32(Z))) = base.I64_extend_i32_u(f)
	a9 = base.I32_wrap_i64(be)
	if a9 != 0 {
		goto ar
	}
as:
	ba = 32
	bb = f + ba
	H = *(*int32)(unsafe.Add(a, uint32(bb)))
	ab = *(*int32)(unsafe.Add(a, uint32(r+ba)))
	if uint32(ab) <= uint32(H) {
		ae = H
		goto q
	}
	bc = 24
	dk = *(*int32)(unsafe.Add(a, uint32(r+bc)))
	ac = dk + H*bc
	ad = H
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int64)(unsafe.Add(a, uint32(ac)))
	if dq != -506806140922 {
		ae = ad
		goto q
	}
	bd = ad + 1
	if ab != bd {
		ac = ac + 24
		ad = bd
		goto at
	}
	ae = ab
q:
	*(*int64)(unsafe.Add(a, uint32(bb))) = base.I64_extend_i32_u(ae) | -541165879296
	z = f
	goto d
a:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[22]))
	if aQ == aP {
		X = aP
		goto r
	}
	aR = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(aQ)+24))
	if cQ == aR {
		X = aR
		goto r
	}
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if cR&128 != 0 {
		goto au
	}
	aS = 1
av:
	X = aS
r:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	aT = Fn5881(m, l0, cN, cS, cT, o, cU)
	a = m.M
	b = m.StepsLeft
	aU = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aT
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aV
	if aT != 0 {
		goto aw
	}
	aY = aV
	aZ = aU
	f = aK
ax:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY
	m.G0 = n + 16
	goto ag
R:
	o = 2
	p = j
	goto a
l:
	o = 16
	p = aO
	goto a
N:
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if 16 < uint32(aN) {
		aO = 25
		goto l
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[25]))))
	j = cP
	goto O
U:
	o = 12
	p = j
	goto a
T:
	o = 8
	p = j
	goto a
Q:
	o = 7
	p = j
	goto a
S:
	o = 6
	p = j
	goto a
P:
	o = 4
	p = j
	goto a
au:
	aS = 2
	goto av
aw:
	aW = 1
	cV = *(*int32)(unsafe.Add(a, uint32(E)))
	if cV != 0 {
		F = aW
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, _consts[22]))
	if aX == 0 {
		goto s
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	if cW == 0 {
		goto s
	}
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if cX&16 == 0 {
		F = aW
		goto g
	}
s:
	if W == 0 {
		goto ay
	}
	cY = *(*int32)(unsafe.Add(a, uint32(W)+4))
	F = cY & 1
g:
	m.StepsLeft = b - 1
	cZ = Fn1633(m, l0, (p+X)&255, F, n+12, W)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aY = c1
	aZ = c0
	f = cZ
	goto ax
ay:
	F = 0
	goto g
ah:
	z = 0
	goto d
ai:
	a2 = 3
	m.StepsLeft = b - 1
	c5 = Fn11080(m, q+844, 1, 4, 2, a2, a2, 268435455)
	a = m.M
	b = m.StepsLeft
	if c5 == 0 {
		goto V
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+848))
	a3 = c6
	goto aj
ak:
	a4 = 56
	goto al
az:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 0
	a7 = 1
	if uint32(aa) <= uint32(a7) {
		goto aA
	}
	a8 = aa
aB:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = a8
	goto e
an:
	de = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aa = de
	goto t
ao:
	dd = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aa = dd + 1
	goto t
aA:
	a8 = a7
	goto aB
ap:
	m.StepsLeft = b - 1
	dh = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if dh == 0 {
		goto az
	}
	goto aq
ar:
	*(*int64)(unsafe.Add(a, uint32(a9+48))) = base.I64_extend_i32_u(f + 56)
	goto as
}
func Fn1634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, c, bf, bg, bh, k, bi, bj, ag, ah, bk, ai, h, d, A, bl int32
	var aj, bm, bn, bo, bp, bq, ak, al, I, am, s, br, B, bs, l, J int32
	var bt, bu, bv, bw, bx, an, u, ao, by, bz, ap, aq, ar, bA, as, bB int32
	var bC, bD, at, au, av, K, bE, C, bF, bG, e, aw, bH, L, v, bI int32
	var ax, bJ, bK, bL, bM, bN, bO, N, bP, bQ, bR, ay, bS, bT, bU, bV int32
	var bW, bX, bY, az, bZ, b0, b1, b2, b3, b4, b5, b6, b7, aA, b8, O int32
	var aB, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, aC, P, aD, cj, ck int32
	var aE, aF, cl, cm, aG, cn, co, w, cp, t, i, D, cq, Q, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, R, S, cB, x, cC, cD, y, cE int32
	var cF, cG, cH, T, U, V, aH, cI, cJ, cK, cL, aI, aJ, aK, aL, cM int32
	var E, cN, n, W, aM, aN, cO, j, aO, o, p, aP, aQ, aR, cP, cQ int32
	var aS, X, cR, cS, cT, aT, aU, aV, aW, cU, aX, cV, cW, cX, F, cY int32
	var cZ, c0, aY, aZ, f, G, a0, c1, c2, q, a1, c3, a2, c4, c5, a3 int32
	var c6, c7, c8, c9, da, a4, r, Y, a5, Z, g, a6, db, dc, dd, aa int32
	var a7, a8, de, df, dg, dh, di, a9, ba, bb, H, ab, dj, ac, ad, bc int32
	var ae, z, dk, dl, dm, dn int32
	var do, af, bd, dp int64
	be = m.G0
	c = be - 48
	m.G0 = c
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	k = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bj
	ag = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ag
	ah = c + 36
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah
	bk = *(*int32)(unsafe.Add(a, uint32(ag+56)))
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+808))
	if ai != 0 {
		goto u
	}
	h = m.G0
	d = h + -64
	m.G0 = d
	A = c + 44
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	aj = *(*int32)(unsafe.Add(a, uint32(bl+56)))
	bm = *(*int32)(unsafe.Add(a, uint32(aj)+656))
	if bm != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	bn = Fn6632(m, l0, A, 82, 1)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		goto w
	}
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+56)))
	ak = bq
x:
	al = *(*int32)(unsafe.Add(a, uint32(ak)+660))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = al
	I = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -44
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = am
	if al == 0 {
		goto y
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = s
	br = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(br)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 1
	B = h + -32
	bs = m.G0
	l = bs - 16
	m.G0 = l
	J = *(*int32)(unsafe.Add(a, uint32(h+-36)))
	if J == s {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+56)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if J != bw {
		goto h
	}
	m.StepsLeft = b - 1
	bx = Fn5435(m, l0, B)
	a = m.M
	b = m.StepsLeft
	K = bx
z:
	m.G0 = l + 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -56
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bE
	if K == 0 {
		y = s
		goto f
	}
	C = h + -48
	bF = 25372048
	bG = m.G0
	e = bG - 48
	m.G0 = e
	aw = 1
	bH = *(*int32)(unsafe.Add(a, _consts[26]))
	if bH == 0 {
		O = aw
		goto i
	}
	L = e + 44
	v = bF
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e + 36
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bI
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ax
	m.StepsLeft = b - 1
	bJ = Fn1091(m, l0, e+12, L)
	a = m.M
	b = m.StepsLeft
	if bJ != 0 {
		goto B
	}
C:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
D:
	O = 0
i:
	m.G0 = e + 48
	if O == 0 {
		y = s
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b9 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[18])))
	do = int64(*(*uint32)(unsafe.Add(a, uint32(b9)+1656)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l0 + 48
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[19])))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cc | 4
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = do | -489626271744
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cd
	m.StepsLeft = b - 1
	ce = Fn6838(m, l0, C, h+-4, h+-24, 2)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	if ce == 0 {
		y = s
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aD&16384 == 0 {
		goto E
	}
	aG = aC
F:
	cn = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aG
	co = *(*int32)(unsafe.Add(a, uint32(cn+56)))
	w = co + 808
	cp = m.G0
	t = cp - 16
	m.G0 = t
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	if i == 0 {
		goto c
	}
	D = i & -1048576
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	if cq != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(D)+32))
	cr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+8))))
	if cr == 0 {
		goto c
	}
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(cs)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if ct == 1 {
		goto G
	}
H:
	cy = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, cy, i, cA)
	a = m.M
	b = m.StepsLeft
c:
	R = *(*int32)(unsafe.Add(a, uint32(h+-32)))
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	if R == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(R&-1048576)))
	if S == 0 {
		goto j
	}
	if i != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = w
	m.StepsLeft = b - 1
	Fn1422(m, S, S+128, t+8, 20)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = t + 16
	y = 1
f:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	T = cG
	U = cH
	V = y
k:
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	m.G0 = d - -64
	if V == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	cJ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+56)))
	aI = *(*int32)(unsafe.Add(a, uint32(cL)+808))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aI
	*(*int32)(unsafe.Add(a, uint32(k))) = c + 24
	if aI == 0 {
		goto L
	}
	aJ = c + 32
M:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aK
	aL = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	cM = 25376952
	E = c + 8
	cN = m.G0
	n = cN - 16
	m.G0 = n
	W = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if aM == aL {
		goto N
	}
	j = aM
O:
	switch j {
	case 0, 9, 10, 11:
		goto P
	case 1:
		goto Q
	case 2, 3, 4:
		o = 0
		p = j
		goto a
	case 5, 6, 7:
		goto R
	default:
	case 13, 14, 15:
		goto S
	case 17, 18, 19:
		goto T
	case 21, 22, 23:
		goto U
	case 25, 26, 27:
		aO = j
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	m.G0 = c + 48
	m.StepsLeft = b
	return z
V:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	z = 0
	goto d
L:
	z = 0
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(k))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	aJ = c + 32
	goto M
v:
	ak = aj
	goto x
w:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -44
	T = l0 + 12
	U = bo
	V = 0
	goto k
y:
	T = I
	U = am
	V = 0
	goto k
W:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
h:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if an == 45 {
		goto X
	}
	u = an
Y:
	if base.B2i32(28 <= uint32(u))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(u)%32))&1 == 0) != 0 {
		goto W
	}
	ao = 0
	by = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bz = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[21])))
	m.StepsLeft = b - 1
	ap = Fn5881(m, l0, 25377512, by, J, bz, ao)
	a = m.M
	b = m.StepsLeft
	aq = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ap
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ar
	if ap != 0 {
		goto Z
	}
	at = ao
	au = ar
	av = aq
aa:
	*(*int32)(unsafe.Add(a, uint32(av))) = au
	K = at
	goto z
X:
	u = 2
	goto Y
Z:
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	as = 0
	m.StepsLeft = b - 1
	bB = Fn1633(m, l0, u, base.B2i32(bA != as), l+12, as)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	at = bB
	au = bD
	av = bC
	goto aa
ab:
	O = aw
	goto i
m:
	aA = v + 20
	b8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b8 != 0 {
		v = aA
		goto A
	}
	goto ab
ac:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b1
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(az) | -498216206336
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(v+14))))
	m.StepsLeft = b - 1
	b3 = Fn6838(m, l0, C, L, e+24, b2&64511)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	if b3 != 0 {
		goto m
	}
	goto D
B:
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+45)))
	if bQ == 0 {
		goto ad
	}
ae:
	if bO&-33554432 != -1610612736 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[18])))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+184))
	if N != bW {
		goto n
	}
o:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	goto m
n:
	m.StepsLeft = b - 1
	az = Fn1092(m, l0, v, L)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto ac
	}
	goto C
ad:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[18])))
	bS = *(*int32)(unsafe.Add(a, uint32(ay)+1832))
	if N == bS {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ay)+1900))
	if N == bT {
		goto o
	}
	goto ae
E:
	cj = *(*int32)(unsafe.Add(a, uint32(P)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aF = 31
	m.StepsLeft = b - 1
	cl = Fn5878(m, l0, C, aD|16384, ck, int32(uint32(aE)>>6)&(aE<<27>>(uint(aF)%32))&aF)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		y = s
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aG = cm
	goto F
G:
	cu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+68))
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw+172)))
	if cv != cx {
		goto c
	}
	goto H
j:
	if i == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = w
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(x)+273)))
	if cC != 1 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(x)+156))
	if w == cD {
		goto af
	}
	m.StepsLeft = b - 1
	Fn1413(m, x+128, t+12)
	a = m.M
	b = m.StepsLeft
	goto b
I:
	cB = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if cB != 0 {
		goto b
	}
	goto J
af:
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = 0
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aH
	cI = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cI
	z = aH
	goto d
ag:
	if f == 0 {
		goto ah
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = f & -1048576
	c1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if c1 == 0 {
		r = G
		Y = 48
		goto p
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(G+96)))
	if c2 != 0 {
		r = G
		Y = 56
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+860))
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+864))
	if a1 == c3 {
		goto ai
	}
	a3 = a1
aj:
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+856))
	*(*int32)(unsafe.Add(a, uint32(c6+a3<<2))) = G
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+860))
	*(*int32)(unsafe.Add(a, uint32(q)+860)) = c7 + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c8+96))) = -515396075519
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = *(*int32)(unsafe.Add(a, uint32(a0)))
	if da != 0 {
		goto ak
	}
	a4 = 48
al:
	r = c9
	Y = a4
p:
	a5 = 16
	Z = Y + r + a5
	*(*int64)(unsafe.Add(a, uint32(f+a5))) = base.I64_extend_i32_u(r) | -498216206336
	g = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if g == 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if a6 != f {
		goto am
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)+192))
	switch db {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
am:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if de != 1 {
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if df != 0 {
		goto e
	}
	if a6 != 0 {
		goto ap
	}
aq:
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = f
	dh = *(*int32)(unsafe.Add(a, uint32(g)+172))
	di = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(dh) < uint32(di) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
e:
	af = -541165879296
	*(*int64)(unsafe.Add(a, uint32(f+40))) = af
	*(*int64)(unsafe.Add(a, uint32(f+32))) = af
	*(*int64)(unsafe.Add(a, uint32(f+24))) = base.I64_extend_i32_u(l2) | af
	bd = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(f+48))) = base.I64_extend_i32_u(Z)
	*(*int64)(unsafe.Add(a, uint32(f+56))) = bd & 4294967295
	*(*int64)(unsafe.Add(a, uint32(Z))) = base.I64_extend_i32_u(f)
	a9 = base.I32_wrap_i64(bd)
	if a9 != 0 {
		goto ar
	}
as:
	ba = 32
	bb = f + ba
	H = *(*int32)(unsafe.Add(a, uint32(bb)))
	ab = *(*int32)(unsafe.Add(a, uint32(r+ba)))
	if uint32(ab) <= uint32(H) {
		ae = H
		goto q
	}
	dj = *(*int32)(unsafe.Add(a, uint32(r+24)))
	ac = dj + H<<4
	ad = H
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int64)(unsafe.Add(a, uint32(ac)))
	if dp != -506806140922 {
		ae = ad
		goto q
	}
	bc = ad + 1
	if ab != bc {
		ac = ac + 16
		ad = bc
		goto at
	}
	ae = ab
q:
	*(*int64)(unsafe.Add(a, uint32(bb))) = base.I64_extend_i32_u(ae) | -541165879296
	z = f
	goto d
a:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[27]))
	if aQ == aP {
		X = aP
		goto r
	}
	aR = 0
	cP = *(*int32)(unsafe.Add(a, uint32(aQ)+24))
	if cP == aR {
		X = aR
		goto r
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if cQ&128 != 0 {
		goto au
	}
	aS = 1
av:
	X = aS
r:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	aT = Fn5881(m, l0, cM, cR, cS, o, cT)
	a = m.M
	b = m.StepsLeft
	aU = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aT
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aV
	if aT != 0 {
		goto aw
	}
	aY = aV
	aZ = aU
	f = aK
ax:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY
	m.G0 = n + 16
	goto ag
R:
	o = 2
	p = j
	goto a
l:
	o = 16
	p = aO
	goto a
N:
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if 16 < uint32(aN) {
		aO = 25
		goto l
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[25]))))
	j = cO
	goto O
U:
	o = 12
	p = j
	goto a
T:
	o = 8
	p = j
	goto a
Q:
	o = 7
	p = j
	goto a
S:
	o = 6
	p = j
	goto a
P:
	o = 4
	p = j
	goto a
au:
	aS = 2
	goto av
aw:
	aW = 1
	cU = *(*int32)(unsafe.Add(a, uint32(E)))
	if cU != 0 {
		F = aW
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, _consts[27]))
	if aX == 0 {
		goto s
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	if cV == 0 {
		goto s
	}
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if cW&16 == 0 {
		F = aW
		goto g
	}
s:
	if W == 0 {
		goto ay
	}
	cX = *(*int32)(unsafe.Add(a, uint32(W)+4))
	F = cX & 1
g:
	m.StepsLeft = b - 1
	cY = Fn1633(m, l0, (p+X)&255, F, n+12, W)
	a = m.M
	b = m.StepsLeft
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aY = c0
	aZ = cZ
	f = cY
	goto ax
ay:
	F = 0
	goto g
ah:
	z = 0
	goto d
ai:
	a2 = 3
	m.StepsLeft = b - 1
	c4 = Fn11080(m, q+856, 1, 4, 2, a2, a2, 268435455)
	a = m.M
	b = m.StepsLeft
	if c4 == 0 {
		goto V
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(q)+860))
	a3 = c5
	goto aj
ak:
	a4 = 56
	goto al
az:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 0
	a7 = 1
	if uint32(aa) <= uint32(a7) {
		goto aA
	}
	a8 = aa
aB:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = a8
	goto e
an:
	dd = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aa = dd
	goto t
ao:
	dc = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aa = dc + 1
	goto t
aA:
	a8 = a7
	goto aB
ap:
	m.StepsLeft = b - 1
	dg = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if dg == 0 {
		goto az
	}
	goto aq
ar:
	*(*int64)(unsafe.Add(a, uint32(a9+48))) = base.I64_extend_i32_u(f + 56)
	goto as
}
func Fn1650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ah, bO, ai, G, aj, bP, ak, al, bQ, bR, H, bS, bT, l, bU int32
	var am, I, n, an, g, ao, ap, aq, J, ar, as, at, bV, bW, au, av int32
	var K, aw, ax, ay, az, aA, bX, aB, t, h, aC, aD, bY, L, N, u int32
	var aE, aF, bZ, b0, aG, aH, aI, aJ, aK, O, b1, o, P, b2, b3, aL int32
	var aM, v, aN, i, aO, p, j, b4, b5, b6, b7, b8, Q, aP, b9, R int32
	var aQ, S, T, aR, ca, cb, aS, aT, aU, aV, q, w, cc, U, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, x, cn, c, aW, y, aX, aY, aZ int32
	var a0, V, co, W, X, a1, Y, a2, a3, a4, a5, a6, z, a7, a8, a9 int32
	var ba, Z, cp, aa, ab, bb, ac, bc, cq, r, k, cr, bd, cs, ct, cu int32
	var cv, ad, cw, ae, be, af, cx, ag, bf, d int32
	var e, bg, bh, bi, bj, A, bk, bl, bm, bn, bo, bp, f, B, bq, C int64
	var br, bs, bt, bu, D, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, E, s, cy, bN, cz, cA, cB, cC, cD int64
	var cE int64
	_ = b8
	F = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = *(*int32)(unsafe.Add(a, uint32(ah+48)))
	if bO == F {
		d = F
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(l2)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+80)))
	bg = *(*int64)(unsafe.Add(a, uint32(ai)))
	bh = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	G = 0
	bi = int64(uint64(e+498216206336) >> 32)
	if uint64(bi) <= 3 {
		goto l
	}
	ay = -1640531527
	o = (base.I32_wrap_i64(int64(uint64(e)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(e)*ay, int32(5))) * ay
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(P+16)))
	b3 = *(*int32)(unsafe.Add(a, uint32(P+56)))
	aL = *(*int32)(unsafe.Add(a, uint32(b2+int32(uint32(o*-1640531527)>>(uint(b3)%32))<<2)))
	if aL == 0 {
		d = F
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	if 18446743528248705024 <= uint64(E) {
		goto m
	}
	aM = 0
n:
	v = base.I32_wrap_i64(E)
	aN = v + 8
	i = aL
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int64)(unsafe.Add(a, uint32(i)))
	if s == E {
		goto e
	}
	if 18446743528248705024 <= uint64(s) {
		goto p
	}
	aO = 0
q:
	if base.B2i32(aO != aM)|base.B2i32(s&-4294967296 != -493921239040) != 0 {
		goto d
	}
	p = base.I32_wrap_i64(s)
	if p == v {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if j != b4 {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if (b5^b6)&8 != 0 {
		goto d
	}
	if j == 0 {
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b8 = base.B2i32(uint32(j) < 3)
	if uint32(j) < 3 {
		goto r
	}
	Q = b7
s:
	if Q != 0 {
		goto t
	}
	aP = 4
u:
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(j) < 3 {
		goto v
	}
	R = b9
w:
	if R != 0 {
		goto x
	}
	aQ = 4
y:
	S = aQ
	T = aP
	aR = j
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(T)))
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	if ca != cb {
		goto d
	}
	aS = 4
	aT = aR - 1
	if aT != 0 {
		S = S + aS
		T = T + aS
		aR = aT
		goto z
	}
e:
	aV = P + 48
	cy = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = (cy-1)&4294967295 | -541165879296
	bN = *(*int64)(unsafe.Add(a, uint32(i)))
	if uint64(bN) < 18446743571198377984 {
		goto b
	}
	q = base.I32_wrap_i64(bN)
	w = q & -1048576
	cc = *(*int32)(unsafe.Add(a, uint32(w)))
	if cc != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if cd == 0 {
		goto b
	}
	ce = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(ce)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto b
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if cf == 1 {
		goto A
	}
B:
	ck = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, ck, q, cm)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(i))) = -506806140922
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	cn = *(*int32)(unsafe.Add(a, uint32(x+24)))
	c = (i - cn) >> 4
	aW = *(*int32)(unsafe.Add(a, uint32(x - -64)))
	if aW != 0 {
		goto C
	}
	a4 = x
	a5 = x + 16
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+56))
	if a6 != 0 {
		goto E
	}
	r = a4
F:
	k = 1
	cr = *(*int32)(unsafe.Add(a, uint32(r+24)))
	if cr == 0 {
		d = k
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(r+56)))
	if 4294967293 < uint32(bd-33) {
		d = k
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(r+48)))
	ct = *(*int32)(unsafe.Add(a, uint32(r+32)))
	if base.F64_lt(base.F64_convert_i32_u(cs), base.F64_mul(base.F64_convert_i32_u(ct), float64(0.25))) == 0 {
		d = k
		goto a
	}
	m.StepsLeft = b - 1
	cu = Fn1922(m, l0, l1, bd+1)
	a = m.M
	b = m.StepsLeft
	if cu != 0 {
		d = k
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if cv < 2 {
		d = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	ad = l1 + 1104
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if ad == cw {
		goto G
	}
H:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	af = l1 + 1128
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if af == cx {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	d = k
a:
	m.StepsLeft = b
	return d
f:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	o = (int32(uint32(b1)>>3)&1 ^ base.I32_rotl(O, int32(5))) * -1640531527
	goto c
g:
	if uint32(g) <= uint32(h) {
		O = t
		goto f
	}
	aC = 1
	aD = h + aC
	if h&aC != 0 {
		goto K
	}
	L = h
	N = t
L:
	if aD == g {
		O = N
		goto f
	}
	u = L + n
	aE = N
	aF = L - g
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aG = 5
	aH = -1640531527
	aI = (bZ ^ base.I32_rotl((b0^base.I32_rotl(aE, aG))*aH, aG)) * aH
	aJ = 2
	aK = aF + aJ
	if aK != 0 {
		u = u + aJ
		aE = aI
		aF = aK
		goto M
	}
	O = aI
	goto f
h:
	t = aB
	h = (g-1)&-4 + 4
	goto g
i:
	bX = *(*int32)(unsafe.Add(a, uint32(az+n)))
	aB = (bX ^ base.I32_rotl(aA, int32(5))) * -1640531527
	goto h
N:
	if aq&ap == 0 {
		aB = K
		goto h
	}
	az = aw
	aA = K
	goto i
l:
	switch base.I32_wrap_i64(bi) - 1 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
	}
	bj = bh ^ 7237128888997146477
	A = 13
	bk = bj + (bg ^ 8317987319222330741)
	bl = base.I64_rotl(bj, A) ^ bk
	bm = e & 4294967295
	bn = bm ^ bh ^ 8387220255154660723
	bo = bn + (bg ^ 7816392313619706465)
	bp = bl + bo
	f = 32
	B = 16
	bq = bo ^ base.I64_rotl(bn, B)
	C = 21
	br = bq + base.I64_rotl(bk, f)
	bs = base.I64_rotl(bq, C) ^ br
	bt = base.I64_rotl(bp, f) ^ 255 + bs
	bu = bt ^ base.I64_rotl(bs, B)
	D = 17
	bv = bp ^ base.I64_rotl(bl, D)
	bw = bv + (br ^ bm)
	bx = bu + base.I64_rotl(bw, f)
	by = base.I64_rotl(bu, C) ^ bx
	bz = base.I64_rotl(bv, A) ^ bw
	bA = bt + bz
	bB = by + base.I64_rotl(bA, f)
	bC = bA ^ base.I64_rotl(bz, D)
	bD = bC + bx
	bE = base.I64_rotl(bC, A) ^ bD
	bF = bB + bE
	bG = bF ^ base.I64_rotl(bE, D)
	bH = base.I64_rotl(by, B) ^ bB
	bI = bH + base.I64_rotl(bD, f)
	bJ = base.I64_rotl(bG, A) ^ (bG + bI)
	bK = base.I64_rotl(bH, C) ^ bI
	bL = bK + base.I64_rotl(bF, f)
	bM = bL + bJ
	o = base.I32_wrap_i64(base.I64_rotl(bJ, D) ^ int64(uint64(bM)>>(uint(f)%64)) ^ base.I64_rotl(base.I64_rotl(bK, B)^bL, C) ^ bM)
	goto c
O:
	H = base.I32_wrap_i64(e)
	bS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	if bS&1 != 0 {
		goto R
	}
	l = H
S:
	bU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(am) < 3 {
		goto T
	}
	I = bU
U:
	if I != 0 {
		goto V
	}
	n = 4
W:
	an = 0
	g = am << 2
	if g == an {
		t = G
		h = an
		goto g
	}
	ao = int32(uint32(g-1) >> 2)
	if ao == 0 {
		goto X
	}
	ap = 1
	aq = ao + ap
	J = 0
	ar = G
	as = aq & 2147483646
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = J + n
	bV = *(*int32)(unsafe.Add(a, uint32(at+4)))
	bW = *(*int32)(unsafe.Add(a, uint32(at)))
	au = 5
	av = -1640531527
	K = (bV ^ base.I32_rotl((bW^base.I32_rotl(ar, au))*av, au)) * av
	aw = J + 8
	ax = as - 2
	if ax != 0 {
		J = aw
		ar = K
		as = ax
		goto Y
	}
	goto N
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e))+8))
	o = bR
	goto c
P:
	aj = base.I32_wrap_i64(e)
	bP = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = 192
	if bP&ak == ak {
		goto Z
	}
	al = 20
aa:
	bQ = *(*int32)(unsafe.Add(a, uint32(aj+al)))
	o = bQ
	goto c
Z:
	al = 28
	goto aa
R:
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	l = bT & -8
	goto S
T:
	I = l + 8
	goto U
V:
	n = I
	goto W
X:
	az = 0
	aA = G
	goto i
K:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h+n))))
	L = aD
	N = (bY ^ base.I32_rotl(t, int32(5))) * -1640531527
	goto L
m:
	aM = base.I32_wrap_i64(int64(uint64(E)>>32)) & 15
	goto n
ab:
	m.StepsLeft = b
	return 0
d:
	aU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aU != 0 {
		i = aU
		goto o
	}
	goto ab
p:
	aO = base.I32_wrap_i64(int64(uint64(s)>>32)) & 15
	goto q
r:
	Q = p + 8
	goto s
t:
	aP = Q
	goto u
v:
	R = aN
	goto w
x:
	aQ = R
	goto y
A:
	cg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+68))
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci+172)))
	if ch != cj {
		goto b
	}
	goto B
C:
	y = aW
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = *(*int64)(unsafe.Add(a, uint32(y+56)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = y + 32
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(c) < uint32(aZ) {
		goto ad
	}
ae:
	if aZ == c {
		goto af
	}
ag:
	a2 = base.I32_wrap_i64(cz)
	if a2 != 0 {
		y = a2
		goto ac
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = a3
	a5 = a3 + 16
	goto D
ad:
	a0 = y + 40
	cA = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(a0))) = (cA-1)&4294967295 | -541165879296
	goto ae
af:
	V = *(*int32)(unsafe.Add(a, uint32(aX+32)))
	if uint32(V) <= uint32(c) {
		Y = c
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(aX+24)))
	W = c
	X = co + c<<4
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int64)(unsafe.Add(a, uint32(X)))
	if cB != -506806140922 {
		Y = W
		goto j
	}
	a1 = W + 1
	if V != a1 {
		W = a1
		X = X + 16
		goto ah
	}
	Y = V
j:
	*(*int64)(unsafe.Add(a, uint32(aY))) = base.I64_extend_i32_u(Y) | -541165879296
	goto ag
E:
	z = a6
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int64)(unsafe.Add(a, uint32(z+56)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = z + 32
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(c) < uint32(a9) {
		goto aj
	}
ak:
	if a9 == c {
		goto al
	}
am:
	bc = base.I32_wrap_i64(cC)
	if bc != 0 {
		z = bc
		goto ai
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = cq
	goto F
aj:
	ba = z + 40
	cD = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(ba))) = (cD-1)&4294967295 | -541165879296
	goto ak
al:
	Z = *(*int32)(unsafe.Add(a, uint32(a7+32)))
	if uint32(Z) <= uint32(c) {
		ac = c
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(a7+24)))
	aa = c
	ab = cp + c<<4
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int64)(unsafe.Add(a, uint32(ab)))
	if cE != -506806140922 {
		ac = aa
		goto k
	}
	bb = aa + 1
	if Z != bb {
		aa = bb
		ab = ab + 16
		goto an
	}
	ac = Z
k:
	*(*int64)(unsafe.Add(a, uint32(a8))) = base.I64_extend_i32_u(ac) | -541165879296
	goto am
G:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = ae + 3936
	be = *(*int32)(unsafe.Add(a, uint32(ae)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = be
	*(*int32)(unsafe.Add(a, uint32(be))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+3940)) = ad
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = ag + 3816
	bf = *(*int32)(unsafe.Add(a, uint32(ag)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = bf
	*(*int32)(unsafe.Add(a, uint32(bf))) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+3820)) = af
	goto J
}
func Fn2275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Y, b, g, Z, aa, ab, A, B, r, e, ac, C, ad, D, k, ae int32
	var af, E, ag, ah, ai, h, aj, ak, s, t, F, G, al, d, H, am int32
	var an, ao, I, ap, f, l, n, u, J, i, K, v, aq, L, N, o int32
	var ar, O, w, as, P, x, at, j, p, Q, au, av, R, aw, ax, S int32
	var T, ay, q, az, U, V, y, W, aA int32
	var aB, aC, X, aD, aE, aF, aG, aH, aI int64
	var z float64
	Y = m.G0
	b = Y - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g != 0 {
		goto k
	}
l:
	aa = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 272
	m.StepsLeft = c
	return
m:
	m.StepsLeft = c - 1
	ab = Fn9347(m, g, b+264, b+268)
	a = m.M
	c = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if 0 < A {
		goto n
	}
	r = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(40)))
	m.StepsLeft = c - 1
	e = Fn1061(m, r)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto g
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
	C = 0
	if base.B2i32(ac&3 == C)|base.B2i32(r == C) != 0 {
		goto g
	}
	base.MemoryFill(m, e, int32(0), r)
g:
	if e == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1430472192
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aC
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	D = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 68719476736
	k = l3
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if ae != 1430672896 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af != 1430472192 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	m.StepsLeft = c - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, E, e+8, b+268)
	a = m.M
	c = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if 0 < h {
		U = h
		goto h
	}
	if ai != 0 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+264))
	m.StepsLeft = c - 1
	au = Fn2213(m, b+28, Q, b+232, l6)
	a = m.M
	c = m.StepsLeft
	if au == 0 {
		goto t
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if D != W {
		goto u
	}
v:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if aA != 1430472192 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, e)
	a = m.M
	c = m.StepsLeft
	goto b
k:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Z == 1178881536 {
		goto m
	}
	goto l
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	if A == 7 {
		goto w
	}
	B = 4
x:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(B)
	goto b
w:
	B = 2
	goto x
o:
	ad = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
h:
	if U == 7 {
		goto y
	}
	V = 4
z:
	y = V
	goto d
A:
	T = 0
	ay = m.G0
	q = ay - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	m.StepsLeft = c - 1
	az = Fn10873(m, 8584077, q)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = az
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	if ax == 7 {
		goto B
	}
	S = 4
C:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 3
	y = 4
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 3
	y = 4
	goto d
s:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj != 1430472192 {
		goto D
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	t = *(*int32)(unsafe.Add(a, uint32(e)+20))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if G != 2 {
		goto E
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	d = b + 24
	H = b + 8
	switch F {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 7:
		goto M
	case 8:
		goto N
	default:
	case 10:
		goto O
	case 11:
		goto P
	case 12:
		goto Q
	case 13:
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
a:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if an == 0 {
		goto i
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if I == ap {
		goto S
	}
	O = I
T:
	w = O + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	if w == 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	P = 12
	x = as + w*P
	*(*uint16)(unsafe.Add(a, uint32(x-4))) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(x-8))) = s
	*(*int32)(unsafe.Add(a, uint32(x-P))) = t
	at = *(*int32)(unsafe.Add(a, uint32(b)+268))
	j = at
	p = k
e:
	if j <= 0 {
		k = p
		goto p
	}
	U = j
	goto h
D:
	ak = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 3
	goto c
E:
	if G != 4098 {
		j = h
		p = k
		goto e
	}
	if F != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+244)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = t
		aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = aF
		aG = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = aG
		j = h
		p = l5
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = t
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	j = h
	p = l3
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65536
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65537
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65552
	goto a
O:
	if k&1 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 65551
	goto a
N:
	if al != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 65550
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65538
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65544
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65540
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65541
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65542
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65539
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65543
	goto a
F:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if am == 0 {
		goto W
	}
	z = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.F64_ne(z, z) != 0 {
		goto X
	}
	if !(uint64(base.I64_reinterpret_f64(z)&9223372036854775807) < 9218868437227405312) {
		*(*int32)(unsafe.Add(a, uint32(d))) = 65545
		goto a
	}
W:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65546
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65549
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65552
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(d))) = 65548
	goto a
S:
	f = b + 28
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == b+40 {
		i = 21
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if n == 0 {
		i = 1
		goto j
	}
	if 89478485 < uint32(n) {
		goto Y
	}
	u = 1
	J = n * 24
	i = n<<(uint(u)%32) | base.B2i32(11 < uint32(u<<(uint(0-base.I32_clz(J-u))%32)-J))
j:
	K = i * 12
	if b+40 == l {
		goto Z
	}
	m.StepsLeft = c - 1
	N = Fn1064(m, l, K)
	a = m.M
	c = m.StepsLeft
	if N == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f))) = N
ab:
	o = 1
f:
	if o == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = ar
	goto T
Y:
	o = 0
	goto f
Z:
	m.StepsLeft = c - 1
	v = Fn1061(m, K)
	a = m.M
	c = m.StepsLeft
	if v == 0 {
		goto ac
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = aq * 12
	if L != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	goto ab
ac:
	o = 0
	goto f
ad:
	base.MemoryCopy(m, v, l, L)
	goto ae
aa:
	o = 0
	goto f
t:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if av == 7 {
		goto af
	}
	R = 4
ag:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(R)
	goto c
af:
	R = 2
	goto ag
B:
	S = 2
	goto C
y:
	V = 2
	goto z
u:
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
	goto v
}
func Fn2726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, aZ, a0, a1, e, b, a2, a3, a4, i, j, a5, a6, P, a7, Q int32
	var R, a8, S, k, l, T, n, U, V, a9, ba, W, X, Y, Z, f int32
	var aa, ab, ac, g, o, ad, p, q, ae, af, ag, r, ah, ai, s, aj int32
	var t, u, v, bb, ak, al, w, am, bc, an, ao, bd, be, ap, bf, bg int32
	var bh, x, d, bi, bj, bk, bl, aq, ar, y, bm, z, as, A, at, au int32
	var av, B, aw, ax, ay, C, az, D, E, aA, bn, aB, aC, bo, bp, bq int32
	var aD, br, aE, bs, bt, aF, aG, bu, F, aH, aI, bv, aJ, aK, G, bw int32
	var H, aL, I, aM, aN, aO, J, aP, aQ, aR, K, aS, L, N, aT, bx int32
	var aU, aV, by, bz, aW, bA, aX, bB, h, bC, bD, bE, aY int32
	var bF, bG, bH int64
	O = l4
	aZ = l6
	a0 = 0
	a1 = m.G0
	e = a1 - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(a0)
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(e))) = l5
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(O)
	if O&254 == 6 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if a3 == 1 {
		goto h
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+392)))
	if bh == 0 {
		goto a
	}
	x = 0
	d = l2 + 8
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bi) < 2 {
		h = x
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if bj == 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp == 1 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aF = 32 - bt
	aG = int32(1) << (uint(aF) % 32)
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bu != 0 {
		goto k
	}
	F = 0
l:
	if uint32(aE+bs) < uint32(int32(uint32(F*3)>>2)) {
		goto b
	}
	aH = 2
	if uint32(aE) < uint32(int32(uint32(F)>>(uint(aH)%32))) {
		goto m
	}
	aI = aG
n:
	m.StepsLeft = c - 1
	bv = Fn2954(m, b, aI)
	a = m.M
	c = m.StepsLeft
	switch bv - 1 {
	case 0:
		goto o
	case 1:
		h = x
		goto c
	default:
	}
b:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = bA
	bH = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = bH
	aX = 1
	bB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bB + aX
	h = aX
c:
	if h == 0 {
		goto d
	}
e:
	aY = 1
p:
	m.G0 = e + 16
	m.StepsLeft = c
	return aY
f:
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(a2)
	goto g
a:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(bD)+73)) = uint8(bE)
	aY = 0
	goto p
h:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+392)))
	if a4 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	j = b + 392
	if i == j {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l3
	bG = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bG
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg + 1
	goto e
q:
	m.StepsLeft = c - 1
	a5 = Fn2773(m, b)
	a = m.M
	c = m.StepsLeft
	if a5 == 0 {
		goto d
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if a6 == 0 {
		goto a
	}
	P = e + 12
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = 32 - S
	l = int32(1) << (uint(k) % 32)
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T != 0 {
		goto r
	}
	n = Q
s:
	if uint32(int32(uint32(n*3)>>2)) <= uint32(R+a8) {
		goto t
	}
	Y = l
	Z = S
	f = T
	aa = k
u:
	ab = -2
	ac = a7 * -1640531527
	if uint32(ac) <= 1 {
		goto v
	}
	g = ac & ab
w:
	o = int32(uint32(g) >> (uint(Z) % 32))
	ad = 2
	p = f + o<<(uint(ad)%32)
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(q) < uint32(ad) {
		goto x
	}
	af = -1
	ag = o
	r = 1
	ah = p
	ai = q
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai | s
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = int32(int64(af<<(uint(aa)%32))^int64(af)) & (ag + r)
	u = aj + t<<2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(s) < uint32(v) {
		ag = t
		r = r + s
		ah = u
		ai = v
		goto y
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ak = u
	al = v
	w = aj + int32(1)<<(uint(32-bb)%32)<<2 + t<<4
z:
	am = 1
	if al == am {
		goto A
	}
	ao = g
B:
	*(*int32)(unsafe.Add(a, uint32(ak))) = ao
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	bF = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = bF
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be + 1
	ap = am
C:
	if ap != 0 {
		goto e
	}
	goto d
r:
	n = l
	goto s
t:
	U = 2
	if uint32(R) < uint32(int32(uint32(n)>>(uint(U)%32))) {
		goto D
	}
	V = l
E:
	m.StepsLeft = c - 1
	a9 = Fn2954(m, b, V)
	a = m.M
	c = m.StepsLeft
	if a9 == 2 {
		ap = Q
		goto C
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	X = 32 - W
	Y = int32(1) << (uint(X) % 32)
	Z = W
	f = ba
	aa = X
	goto u
D:
	V = U << (uint(k) % 32)
	goto E
v:
	g = ab
	goto w
x:
	if f != 0 {
		goto F
	}
	ae = 0
G:
	ak = p
	al = q
	w = f + ae<<2 + o<<4
	goto z
F:
	ae = Y
	goto G
A:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bc - an
	ao = g | an
	goto B
i:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	m.StepsLeft = c - 1
	bl = Fn2954(m, b, int32(1)<<(uint(32-bk)%32))
	a = m.M
	c = m.StepsLeft
	if bl == 2 {
		h = x
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ar = 32 - aq
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = int32(uint32(bm) >> (uint(aq) % 32))
	as = 2
	A = y + z<<(uint(as)%32)
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(at) < uint32(as) {
		goto H
	}
	av = -1
	B = 1
	aw = z
	ax = A
	ay = at
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay | C
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = (B + aw) & int32(int64(av<<(uint(ar)%32))^int64(av))
	E = az + D<<2
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(C) < uint32(aA) {
		B = B + C
		aw = D
		ax = E
		ay = aA
		goto I
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aB = E
	aC = az + int32(1)<<(uint(32-bn)%32)<<2 + D<<4
J:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	goto b
H:
	if y != 0 {
		goto K
	}
	au = 0
L:
	aB = A
	aC = y + au<<2 + z<<4
	goto J
K:
	au = int32(1) << (uint(ar) % 32)
	goto L
j:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bq - aD
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = br | aD
	goto b
k:
	F = aG
	goto l
o:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aK = 32 - aJ
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = int32(uint32(bw) >> (uint(aJ) % 32))
	aL = 2
	I = G + H<<(uint(aL)%32)
	aM = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(aM) < uint32(aL) {
		goto M
	}
	aO = -1
	J = 1
	aP = H
	aQ = I
	aR = aM
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	K = 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR | K
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = (J + aP) & int32(int64(aO<<(uint(aK)%32))^int64(aO))
	N = aS + L<<2
	aT = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(K) < uint32(aT) {
		J = J + K
		aP = L
		aQ = N
		aR = aT
		goto N
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aU = N
	aV = aS + int32(1)<<(uint(32-bx)%32)<<2 + L<<4
O:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	goto b
m:
	aI = aH << (uint(aF) % 32)
	goto n
M:
	if G != 0 {
		goto P
	}
	aN = 0
Q:
	aU = I
	aV = G + aN<<2 + H<<4
	goto O
P:
	aN = int32(1) << (uint(aK) % 32)
	goto Q
}
func Fn2747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, af, g, s, N, O, ag, P, Q, ah, ai, R, t, aj, S, ak int32
	var i, al, am, j, u, v, w, an, ao, x, ap, aq, h, ar, y, as int32
	var at, au, av, aw, ax, ay, T, az, aA, k, aB, aC, l, z, A, B int32
	var aD, aE, C, aF, aG, c, aH, aI, aJ, aK, U, V, aL, W, X, aM int32
	var Y, aN, aO, Z, aP, aa, aQ, D, aR, aS, n, aT, aU, o, E, F int32
	var G, aV, aW, H, aX, aY, e, aZ, a0, a1, p, a2, a3, q, I, J int32
	var K, a4, a5, L, a6, a7, d, a8, ab, a9, ba, bb, bc, bd, be, ac int32
	var f int32
	var bf, ad, ae, bg, bh, bi int64
	r = 0
	af = m.G0
	g = af - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = r
	s = l0 + 948
	N = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if N != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	ah = Fn3324(m, s, g+14, 2)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		f = r
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	R = ai
l:
	if R&255 != 20 {
		goto m
	}
	t = l0 + 628
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	S = aj << 5
	bf = *(*int64)(unsafe.Add(a, uint32(t+S)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0+S+640)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	al = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if uint32(al) <= 23 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = (0-u)&7 + u
	w = v + 24
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if base.B2i32(uint32(an) < uint32(w))|base.B2i32(uint32(w) < uint32(u)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	if v != 0 {
		h = v
		goto c
	}
b:
	m.StepsLeft = b - 1
	ao = Fn2611(m, i, 24)
	a = m.M
	b = m.StepsLeft
	x = ao
o:
	if x != 0 {
		h = x
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap)+73)) = uint8(aq)
	f = 0
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
k:
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = N - O
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	P = (ag + O) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+P<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(Q)
	R = Q
	goto l
m:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 252, 0, 1)
	a = m.M
	b = m.StepsLeft
	f = r
	goto a
c:
	ar = 1036
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ar)
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = bf
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	at = as & 248
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if au != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ax = Fn3324(m, s, g+13, 1)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		f = y
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ay + T
	az = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (az - T) & 3
q:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ad = *(*int64)(unsafe.Add(a, uint32(t+aA<<5)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if uint32(aB) <= 31 {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	A = (0-z)&7 + z
	B = A + 32
	aD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if base.B2i32(uint32(aD) < uint32(B))|base.B2i32(uint32(B) < uint32(z)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	if A != 0 {
		c = A
		goto e
	}
d:
	m.StepsLeft = b - 1
	aE = Fn2611(m, k, 32)
	a = m.M
	b = m.StepsLeft
	C = aE
s:
	if C != 0 {
		c = C
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(aF)+73)) = uint8(aG)
	f = 0
	goto a
n:
	m.StepsLeft = b - 1
	am = Fn2612(m, i, 24)
	a = m.M
	b = m.StepsLeft
	x = am
	goto o
p:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(av+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(aw)
	goto q
e:
	aH = 1083
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aH)
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 16
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aJ = aI & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	if aK == 42 {
		goto t
	}
u:
	D = 0
	m.StepsLeft = b - 1
	aR = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if aR == D {
		f = D
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bg = *(*int64)(unsafe.Add(a, uint32(t+aS<<5)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if uint32(aT) <= 23 {
		goto v
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+4))
	F = (0-E)&7 + E
	G = F + 24
	aV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if base.B2i32(uint32(aV) < uint32(G))|base.B2i32(uint32(G) < uint32(E)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = G
	if F != 0 {
		e = F
		goto g
	}
f:
	m.StepsLeft = b - 1
	aW = Fn2611(m, n, 24)
	a = m.M
	b = m.StepsLeft
	H = aW
w:
	if H != 0 {
		e = H
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(aX)+73)) = uint8(aY)
	f = D
	goto a
r:
	m.StepsLeft = b - 1
	aC = Fn2612(m, k, 32)
	a = m.M
	b = m.StepsLeft
	C = aC
	goto s
t:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if U != 0 {
		goto x
	}
	X = g + 15
	m.StepsLeft = b - 1
	aM = Fn3324(m, s, X, 1)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto h
	}
	Y = X
y:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aN == 42 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aO + Z
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aP - Z) & 3
h:
	aa = 0
	m.StepsLeft = b - 1
	aQ = Fn2713(m, l0, c)
	a = m.M
	b = m.StepsLeft
	if aQ == aa {
		f = aa
		goto a
	}
	goto u
x:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = U - V
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	W = (aL + V) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = W
	Y = l0 + W<<5 + 624
	goto y
g:
	aZ = 1085
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	a1 = a0 & 248
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bg&-4294967296 | ad&4294967295
	p = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if uint32(a2) <= 23 {
		goto z
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+4))
	J = (0-I)&7 + I
	K = J + 24
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if base.B2i32(uint32(a4) < uint32(K))|base.B2i32(uint32(K) < uint32(I)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = K
	if J != 0 {
		d = J
		goto j
	}
i:
	m.StepsLeft = b - 1
	a5 = Fn2611(m, p, 24)
	a = m.M
	b = m.StepsLeft
	L = a5
A:
	if L != 0 {
		d = L
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(a6)+73)) = uint8(a7)
	f = 0
	goto a
v:
	m.StepsLeft = b - 1
	aU = Fn2612(m, n, 24)
	a = m.M
	b = m.StepsLeft
	H = aU
	goto w
j:
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bh | bi<<32
	a8 = 1087
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(a8)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ba = a9 & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+40))
	m.StepsLeft = b - 1
	be = Fn1765(m, bd, d)
	a = m.M
	b = m.StepsLeft
	if be != 0 {
		goto B
	}
	ac = ab
C:
	f = ac
	goto a
z:
	m.StepsLeft = b - 1
	a3 = Fn2612(m, p, 24)
	a = m.M
	b = m.StepsLeft
	L = a3
	goto A
B:
	ac = d
	goto C
}
func Fn2759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, d, q, as, i, at, au, j, r, s, t, av, aw, u, ax, ay int32
	var c, az, aA, aB, g, F, G, aC, H, I, aD, J, aE, aF, K, L int32
	var aG, N, k, O, P, v, Q, R, S, T, aH, U, aI, aJ, V, h int32
	var w, l, aK, aL, n, x, y, z, aM, aN, A, aO, aP, f, aQ, aR int32
	var aS, aT, B, aU, o, W, p, aV, aW, aX, X, Y, aY, Z, aa, aZ int32
	var ab, a0, a1, ac, ad, a2, ae, af, ag, a3, a4, ah, ai, a5, aj, C int32
	var D, ak, a6, E, al, am, an, ao, a7, a8, ap, a9, e int32
	var ba, aq, bb, bc, bd int64
	ar = m.G0
	d = ar - 16
	m.G0 = d
	q = l0 + 628
	as = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ba = *(*int64)(unsafe.Add(a, uint32(q+as<<5)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	at = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if uint32(at) <= 31 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s = (0-r)&7 + r
	t = s + 32
	av = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if base.B2i32(uint32(av) < uint32(t))|base.B2i32(uint32(t) < uint32(r)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	if s != 0 {
		c = s
		goto c
	}
b:
	m.StepsLeft = b - 1
	aw = Fn2611(m, i, 32)
	a = m.M
	b = m.StepsLeft
	u = aw
h:
	if u != 0 {
		c = u
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(ax)+73)) = uint8(ay)
	e = 0
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
c:
	az = 1029
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(az)
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 16
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aB = aA & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aB)
	g = l0 + 948
	F = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if F != 0 {
		goto i
	}
	I = d + 12
	m.StepsLeft = b - 1
	aD = Fn3324(m, g, I, 1)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto j
	}
	J = I
k:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aE != 16 {
		goto l
	}
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(q+a9<<5)+4)))
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(bd)
	e = c
	goto a
g:
	m.StepsLeft = b - 1
	au = Fn2612(m, i, 32)
	a = m.M
	b = m.StepsLeft
	u = au
	goto h
j:
	e = 0
	goto a
i:
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = F - G
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	H = (aC + G) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = H
	J = l0 + H<<5 + 624
	goto k
l:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	K = 1
	L = aF + K
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = L
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	N = (aG - K) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = N
	k = l0 + 624
	O = l0 + 756
	P = l0 + 752
	v = L
	Q = N
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto o
	}
	T = d + 13
	m.StepsLeft = b - 1
	aH = Fn3324(m, g, T, 1)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		goto p
	}
	U = T
q:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aI != 9 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(q+aJ<<5))))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(V)
	h = 0
	m.StepsLeft = b - 1
	w = Fn2650(m, l0, h, l1, V, l3, h)
	a = m.M
	b = m.StepsLeft
	if w == h {
		e = h
		goto a
	}
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(w)+8)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if uint32(aK) <= 19 {
		goto s
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+4))
	y = (0-x)&7 + x
	z = y + 20
	aM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(uint32(aM) < uint32(z))|base.B2i32(uint32(z) < uint32(x)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	if y != 0 {
		f = y
		goto e
	}
d:
	m.StepsLeft = b - 1
	aN = Fn2611(m, l, 20)
	a = m.M
	b = m.StepsLeft
	A = aN
t:
	if A != 0 {
		f = A
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(aO)+73)) = uint8(aP)
	e = h
	goto a
u:
	e = 0
	goto a
v:
	if E != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	a7 = Fn3324(m, g, d+15, 2)
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		goto x
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	ap = a8
y:
	if ap&255 == 16 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 259, 0, 1)
	a = m.M
	b = m.StepsLeft
x:
	e = 0
	goto a
f:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aW))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p + 12
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if X != 0 {
		goto z
	}
	aa = d + 14
	m.StepsLeft = b - 1
	aZ = Fn3324(m, g, aa, 1)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		goto u
	}
	ab = aa
A:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if a0 != 3 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if af != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	a3 = Fn3324(m, g, d+11, 1)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ah = 1
	ai = a4 + ah
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ai
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aj = (a5 - ah) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aj
	C = ai
	D = aj
	ak = d + 11
E:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a6 != 16 {
		v = C
		Q = D
		goto n
	}
	E = C
	al = D
F:
	goto v
r:
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = aT + B
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = (aU - B) & 3
	o = 0
	m.StepsLeft = b - 1
	W = Fn2650(m, l0, o, l1, B, l3, o)
	a = m.M
	b = m.StepsLeft
	if W == o {
		e = o
		goto a
	}
	p = W
	goto f
p:
	e = 0
	goto a
o:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = v - R
	S = (Q + R) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = S
	U = k + S<<5
	goto q
e:
	aQ = 1097
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	aS = aR & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(aS)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = bc<<32 | bb
	p = f
	goto f
s:
	m.StepsLeft = b - 1
	aL = Fn2612(m, l, 20)
	a = m.M
	b = m.StepsLeft
	A = aL
	goto t
z:
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = X - Y
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Z = (aY + Y) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = Z
	ab = k + Z<<5
	goto A
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ac = 1
	ad = a1 + ac
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ad
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ae = (a2 - ac) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ae
	E = ad
	al = ae
	goto F
C:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	C = af
	D = ag
	ak = k + (ag+1)&3<<5
	goto E
D:
	e = 0
	goto a
w:
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = E - am
	an = (al + am) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k+an<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ao)
	ap = ao
	goto y
}
func Fn2893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, af, g, s, N, O, ag, P, Q, ah, ai, R, t, aj, S, ak int32
	var i, al, am, j, u, v, w, an, ao, x, ap, aq, h, ar, y, as int32
	var at, au, av, aw, ax, ay, T, az, aA, k, aB, aC, l, z, A, B int32
	var aD, aE, C, aF, aG, c, aH, aI, aJ, aK, U, V, aL, W, X, aM int32
	var Y, aN, aO, Z, aP, aa, aQ, D, aR, aS, n, aT, aU, o, E, F int32
	var G, aV, aW, H, aX, aY, e, aZ, a0, a1, p, a2, a3, q, I, J int32
	var K, a4, a5, L, a6, a7, d, a8, ab, a9, ba, bb, bc, bd, be, ac int32
	var f int32
	var bf, ad, ae, bg, bh, bi int64
	r = 0
	af = m.G0
	g = af - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = r
	s = l0 + 948
	N = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if N != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	ah = Fn3351(m, s, g+14, 2)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		f = r
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	R = ai
l:
	if R&255 != 20 {
		goto m
	}
	t = l0 + 628
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	S = aj << 5
	bf = *(*int64)(unsafe.Add(a, uint32(t+S)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0+S+640)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	al = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if uint32(al) <= 23 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = (0-u)&7 + u
	w = v + 24
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if base.B2i32(uint32(an) < uint32(w))|base.B2i32(uint32(w) < uint32(u)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	if v != 0 {
		h = v
		goto c
	}
b:
	m.StepsLeft = b - 1
	ao = Fn2611(m, i, 24)
	a = m.M
	b = m.StepsLeft
	x = ao
o:
	if x != 0 {
		h = x
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap)+73)) = uint8(aq)
	f = 0
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
k:
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = N - O
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	P = (ag + O) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+P<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(Q)
	R = Q
	goto l
m:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 252, 0, 1)
	a = m.M
	b = m.StepsLeft
	f = r
	goto a
c:
	ar = 1036
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ar)
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = bf
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	at = as & 248
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if au != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ax = Fn3351(m, s, g+13, 1)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		f = y
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ay + T
	az = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (az - T) & 3
q:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ad = *(*int64)(unsafe.Add(a, uint32(t+aA<<5)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if uint32(aB) <= 31 {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	A = (0-z)&7 + z
	B = A + 32
	aD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if base.B2i32(uint32(aD) < uint32(B))|base.B2i32(uint32(B) < uint32(z)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	if A != 0 {
		c = A
		goto e
	}
d:
	m.StepsLeft = b - 1
	aE = Fn2611(m, k, 32)
	a = m.M
	b = m.StepsLeft
	C = aE
s:
	if C != 0 {
		c = C
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(aF)+73)) = uint8(aG)
	f = 0
	goto a
n:
	m.StepsLeft = b - 1
	am = Fn2612(m, i, 24)
	a = m.M
	b = m.StepsLeft
	x = am
	goto o
p:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(av+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(aw)
	goto q
e:
	aH = 1083
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aH)
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 16
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aJ = aI & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	if aK == 42 {
		goto t
	}
u:
	D = 0
	m.StepsLeft = b - 1
	aR = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if aR == D {
		f = D
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bg = *(*int64)(unsafe.Add(a, uint32(t+aS<<5)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if uint32(aT) <= 23 {
		goto v
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+4))
	F = (0-E)&7 + E
	G = F + 24
	aV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if base.B2i32(uint32(aV) < uint32(G))|base.B2i32(uint32(G) < uint32(E)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = G
	if F != 0 {
		e = F
		goto g
	}
f:
	m.StepsLeft = b - 1
	aW = Fn2611(m, n, 24)
	a = m.M
	b = m.StepsLeft
	H = aW
w:
	if H != 0 {
		e = H
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(aX)+73)) = uint8(aY)
	f = D
	goto a
r:
	m.StepsLeft = b - 1
	aC = Fn2612(m, k, 32)
	a = m.M
	b = m.StepsLeft
	C = aC
	goto s
t:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if U != 0 {
		goto x
	}
	X = g + 15
	m.StepsLeft = b - 1
	aM = Fn3351(m, s, X, 1)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto h
	}
	Y = X
y:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aN == 42 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aO + Z
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aP - Z) & 3
h:
	aa = 0
	m.StepsLeft = b - 1
	aQ = Fn2879(m, l0, c)
	a = m.M
	b = m.StepsLeft
	if aQ == aa {
		f = aa
		goto a
	}
	goto u
x:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = U - V
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	W = (aL + V) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = W
	Y = l0 + W<<5 + 624
	goto y
g:
	aZ = 1085
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	a1 = a0 & 248
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bg&-4294967296 | ad&4294967295
	p = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if uint32(a2) <= 23 {
		goto z
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+4))
	J = (0-I)&7 + I
	K = J + 24
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if base.B2i32(uint32(a4) < uint32(K))|base.B2i32(uint32(K) < uint32(I)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = K
	if J != 0 {
		d = J
		goto j
	}
i:
	m.StepsLeft = b - 1
	a5 = Fn2611(m, p, 24)
	a = m.M
	b = m.StepsLeft
	L = a5
A:
	if L != 0 {
		d = L
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(a6)+73)) = uint8(a7)
	f = 0
	goto a
v:
	m.StepsLeft = b - 1
	aU = Fn2612(m, n, 24)
	a = m.M
	b = m.StepsLeft
	H = aU
	goto w
j:
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bh | bi<<32
	a8 = 1087
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(a8)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ba = a9 & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+40))
	m.StepsLeft = b - 1
	be = Fn1765(m, bd, d)
	a = m.M
	b = m.StepsLeft
	if be != 0 {
		goto B
	}
	ac = ab
C:
	f = ac
	goto a
z:
	m.StepsLeft = b - 1
	a3 = Fn2612(m, p, 24)
	a = m.M
	b = m.StepsLeft
	L = a3
	goto A
B:
	ac = d
	goto C
}
func Fn2898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, d, q, as, i, at, au, j, r, s, t, av, aw, u, ax, ay int32
	var c, az, aA, aB, g, F, G, aC, H, I, aD, J, aE, aF, K, L int32
	var aG, N, k, O, P, v, Q, R, S, T, aH, U, aI, aJ, V, h int32
	var w, l, aK, aL, n, x, y, z, aM, aN, A, aO, aP, f, aQ, aR int32
	var aS, aT, B, aU, o, W, p, aV, aW, aX, X, Y, aY, Z, aa, aZ int32
	var ab, a0, a1, ac, ad, a2, ae, af, ag, a3, a4, ah, ai, a5, aj, C int32
	var D, ak, a6, E, al, am, an, ao, a7, a8, ap, a9, e int32
	var ba, aq, bb, bc, bd int64
	ar = m.G0
	d = ar - 16
	m.G0 = d
	q = l0 + 628
	as = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ba = *(*int64)(unsafe.Add(a, uint32(q+as<<5)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	at = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if uint32(at) <= 31 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s = (0-r)&7 + r
	t = s + 32
	av = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if base.B2i32(uint32(av) < uint32(t))|base.B2i32(uint32(t) < uint32(r)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	if s != 0 {
		c = s
		goto c
	}
b:
	m.StepsLeft = b - 1
	aw = Fn2611(m, i, 32)
	a = m.M
	b = m.StepsLeft
	u = aw
h:
	if u != 0 {
		c = u
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(ax)+73)) = uint8(ay)
	e = 0
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
c:
	az = 1029
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(az)
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 16
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aB = aA & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aB)
	g = l0 + 948
	F = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if F != 0 {
		goto i
	}
	I = d + 12
	m.StepsLeft = b - 1
	aD = Fn3351(m, g, I, 1)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto j
	}
	J = I
k:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aE != 16 {
		goto l
	}
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(q+a9<<5)+4)))
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(bd)
	e = c
	goto a
g:
	m.StepsLeft = b - 1
	au = Fn2612(m, i, 32)
	a = m.M
	b = m.StepsLeft
	u = au
	goto h
j:
	e = 0
	goto a
i:
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = F - G
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	H = (aC + G) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = H
	J = l0 + H<<5 + 624
	goto k
l:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	K = 1
	L = aF + K
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = L
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	N = (aG - K) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = N
	k = l0 + 624
	O = l0 + 756
	P = l0 + 752
	v = L
	Q = N
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto o
	}
	T = d + 13
	m.StepsLeft = b - 1
	aH = Fn3351(m, g, T, 1)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		goto p
	}
	U = T
q:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aI != 9 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(q+aJ<<5))))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(V)
	h = 0
	m.StepsLeft = b - 1
	w = Fn2839(m, l0, h, l1, V, l3, h)
	a = m.M
	b = m.StepsLeft
	if w == h {
		e = h
		goto a
	}
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(w)+8)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if uint32(aK) <= 19 {
		goto s
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+4))
	y = (0-x)&7 + x
	z = y + 20
	aM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(uint32(aM) < uint32(z))|base.B2i32(uint32(z) < uint32(x)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	if y != 0 {
		f = y
		goto e
	}
d:
	m.StepsLeft = b - 1
	aN = Fn2611(m, l, 20)
	a = m.M
	b = m.StepsLeft
	A = aN
t:
	if A != 0 {
		f = A
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(aO)+73)) = uint8(aP)
	e = h
	goto a
u:
	e = 0
	goto a
v:
	if E != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	a7 = Fn3351(m, g, d+15, 2)
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		goto x
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	ap = a8
y:
	if ap&255 == 16 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 259, 0, 1)
	a = m.M
	b = m.StepsLeft
x:
	e = 0
	goto a
f:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(aW))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p + 12
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if X != 0 {
		goto z
	}
	aa = d + 14
	m.StepsLeft = b - 1
	aZ = Fn3351(m, g, aa, 1)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		goto u
	}
	ab = aa
A:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if a0 != 3 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if af != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	a3 = Fn3351(m, g, d+11, 1)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ah = 1
	ai = a4 + ah
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ai
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aj = (a5 - ah) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aj
	C = ai
	D = aj
	ak = d + 11
E:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a6 != 16 {
		v = C
		Q = D
		goto n
	}
	E = C
	al = D
F:
	goto v
r:
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = aT + B
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = (aU - B) & 3
	o = 0
	m.StepsLeft = b - 1
	W = Fn2839(m, l0, o, l1, B, l3, o)
	a = m.M
	b = m.StepsLeft
	if W == o {
		e = o
		goto a
	}
	p = W
	goto f
p:
	e = 0
	goto a
o:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = v - R
	S = (Q + R) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = S
	U = k + S<<5
	goto q
e:
	aQ = 1097
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	aS = aR & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(aS)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = bc<<32 | bb
	p = f
	goto f
s:
	m.StepsLeft = b - 1
	aL = Fn2612(m, l, 20)
	a = m.M
	b = m.StepsLeft
	A = aL
	goto t
z:
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = X - Y
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Z = (aY + Y) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = Z
	ab = k + Z<<5
	goto A
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ac = 1
	ad = a1 + ac
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ad
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ae = (a2 - ac) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ae
	E = ad
	al = ae
	goto F
C:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	C = af
	D = ag
	ak = k + (ag+1)&3<<5
	goto E
D:
	e = 0
	goto a
w:
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = E - am
	an = (al + am) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k+an<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ao)
	ap = ao
	goto y
}
func Fn3050(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, ck, c, cl, aQ, Z, aR, cm, cn, aS, co, cp, cq, aT, cr, cs int32
	var ct, aa, cu, ab, aU, cv, cw, cx, cy, cz, aV, cA, cB, aW, cC, cD int32
	var cE, ac, d, cF, ad, cG, cH, aX, B, cI, cJ, cK, cL, cM, cN, aY int32
	var aZ, cO, cP, s, cQ, a0, cR, cS, cT, cU, cV, cW, C, cX, cY, a1 int32
	var ae, cZ, k, c0, c1, af, ag, ah, c2, a2, ai, a3, aj, a4, c3, a5 int32
	var c4, a6, ak, a7, c5, al, am, an, c6, a8, ao, a9, ap, ba, c7, bb int32
	var c8, bc, aq, bd, c9, be, da, ar, bf, db, dc, dd, de, df, bg, dg int32
	var dh, di, as, dj, bh, dk, l, dl, dm, at, au, av, dn, bi, aw, bj int32
	var ax, bk, do, bl, dp, bm, ay, bn, dq, az, aA, aB, dr, bo, aC, bp int32
	var aD, bq, ds, br, dt, bs, aE, bt, du, bu, dv, dw, dx, r, e, dy int32
	var aF, dz, dA, bv, D, dB, dC, dD, dE, dF, dG, bw, bx, dH, dI, t int32
	var dJ, by, dK, dL, dM, dN, dO, dP, E, aG, bz, dQ, dR, dS, dT, dU int32
	var bA, dV, dW, dX, bB, dY, dZ, d0, bC, F, d1, d2, d3, d4, d5, d6 int32
	var u, f, n, G, bD, bE, d7, d8, d9, ea, eb, ec, bF, ed, ee, bG int32
	var ef, eg, v, bH, bI, eh, H, bJ, bK, aH, I, bL, bM, aI, g, J int32
	var o, K, bN, bO, ei, ej, ek, el, em, en, bP, eo, ep, bQ, eq, er int32
	var w, bR, bS, es, L, bT, bU, aJ, N, bV, bW, aK, x, et, bX, O int32
	var eu, ev, ew, ex, ey, P, ez, eA, eB, bY, Q, eC, eD, eE, eF, eG int32
	var eH, y, h, p, R, bZ, b0, eI, eJ, eK, eL, eM, eN, b1, eO, eP int32
	var b2, eQ, eR, z, b3, b4, eS, S, b5, b6, aL, T, b7, b8, aM, i int32
	var U, q, V, b9, ca, eT, eU, eV, eW, eX, eY, cb, eZ, e0, cc, e1 int32
	var e2, A, cd, ce, e3, W, cf, cg, aN, X, ch, ci, aO, j, e4, e5 int32
	var cj, Y, e6, e7, e8, e9, fa int32
	var fb, fc int64
	aP = 0
	ck = m.G0
	c = ck - 96
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aP)
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if aQ&4 != 0 {
		goto y
	}
	a1 = aQ
z:
	if a1&49152 != 16384 {
		goto c
	}
	ae = 0
	cZ = m.G0
	k = cZ - 32
	m.G0 = k
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if c1&16390 == 16386 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(al) < uint32(am) {
		goto B
	}
	bd = al
C:
	m.StepsLeft = b - 1
	Fn10874(m, bd, am)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
a:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if e4 == 0 {
		goto n
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if e5 == 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cj != 0 {
		goto E
	}
F:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa
n:
	m.G0 = c + 96
	m.StepsLeft = b
	return j
c:
	bh = 0
	dk = m.G0
	l = dk - 32
	m.G0 = l
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	if dm&16390 == 16386 {
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(az) < uint32(aA) {
		goto H
	}
	bt = az
I:
	m.StepsLeft = b - 1
	Fn10874(m, bt, aA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aR = Z + 1
	if aR < 0 {
		goto J
	}
	aS = l0 + 12
	co = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Z == co {
		goto K
	}
	aT = aR
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aT
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cs = 147
	*(*uint8)(unsafe.Add(a, uint32(cr+Z))) = uint8(cs)
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aa = ct + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aa
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(cu) < uint32(aa) {
		goto M
	}
N:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aU = ab + 1
	if aU < 0 {
		goto O
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ab == cx {
		goto P
	}
	aV = aU
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aV
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cB = 148
	*(*uint8)(unsafe.Add(a, uint32(cA+ab))) = uint8(cB)
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(cC) < uint32(aW) {
		goto R
	}
S:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if cD != 0 {
		goto D
	}
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(cE)
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	d = c + 12
	cF = m.G0
	ad = cF - 16
	m.G0 = ad
	cG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cG != 0 {
		goto o
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if cH == 0 {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aX != 0 {
		goto T
	}
U:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(cN)
o:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	cO = Fn2990(m, aZ, 155, c+16)
	a = m.M
	b = m.StepsLeft
	if cO == 0 {
		C = aY
		goto d
	}
	m.StepsLeft = b - 1
	cP = Fn2991(m, aZ, ad+12)
	a = m.M
	b = m.StepsLeft
	if cP == 0 {
		C = aY
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+184))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cQ
	a0 = 1
	cR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cR != 0 {
		C = a0
		goto d
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if cS != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s + 424
	cT = *(*int32)(unsafe.Add(a, uint32(s)+424))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cT
	*(*int32)(unsafe.Add(a, uint32(s)+424)) = c + 32
	cU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+80))
	cW = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(cW)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cV
	C = a0
d:
	m.G0 = ad + 16
	if C == 0 {
		j = ac
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	a1 = cY
	goto z
J:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(cm)+74)) = uint8(cn)
	j = 0
	goto a
K:
	m.StepsLeft = b - 1
	cp = Fn11124(m, aS, 1, 128)
	a = m.M
	b = m.StepsLeft
	if cp != 0 {
		cq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		aT = cq + 1
		goto L
	}
	j = 0
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aa
	goto N
O:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(cv)+74)) = uint8(cw)
	j = 0
	goto a
P:
	m.StepsLeft = b - 1
	cy = Fn11124(m, aS, 1, 128)
	a = m.M
	b = m.StepsLeft
	if cy != 0 {
		cz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		aV = cz + 1
		goto Q
	}
	j = 0
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aW
	goto S
T:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(B)+140))
	cJ = *(*int32)(unsafe.Add(a, uint32(B)+144))
	*(*int32)(unsafe.Add(a, uint32(cI+cJ<<2))) = aX
	cK = *(*int32)(unsafe.Add(a, uint32(B)+144))
	*(*int32)(unsafe.Add(a, uint32(B)+144)) = cK + 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto U
V:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if da == 0 {
		j = ae
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bf = ar + 1
	if bf < 0 {
		goto X
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ar == dd {
		goto Y
	}
	bg = bf
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bg
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dh = 143
	*(*uint8)(unsafe.Add(a, uint32(dg+ar))) = uint8(dh)
	di = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	as = di - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = as
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(as) <= uint32(dj) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = as
	goto c
aa:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn10874(m, ap, ba)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	Fn10874(m, aj, a4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fb = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = fb
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 536871015
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(k))) = l0
	m.StepsLeft = b - 1
	da = Fn3141(m, k)
	a = m.M
	b = m.StepsLeft
	m.G0 = k + 32
	goto W
A:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(af) < uint32(ag) {
		goto ae
	}
	a7 = af
af:
	m.StepsLeft = b - 1
	Fn10874(m, a7, ag)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn3104(m, k, l1, 536871015, ai)
	a = m.M
	b = m.StepsLeft
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if c5 == 0 {
		goto ac
	}
	goto p
ae:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	a2 = af
	ai = l1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c2+a2<<2)))
	if -1879048192 <= a3 {
		goto ai
	}
	a5 = ah + 396
aj:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if c4 == 14 {
		goto ag
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	if uint32(ak) < uint32(ag) {
		a2 = ak
		ai = a6
		goto ah
	}
	a7 = ak
	goto af
ai:
	aj = a3 & 268435455
	a4 = *(*int32)(unsafe.Add(a, uint32(ah)+156))
	if uint32(a4) <= uint32(aj) {
		goto ad
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)+152))
	a5 = c3 + aj*20 + 16
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3104(m, k, l1, 536871015, ao)
	a = m.M
	b = m.StepsLeft
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if c9 == 0 {
		goto aa
	}
	goto p
B:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	a8 = al
	ao = l1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c6+a8<<2)))
	if -1879048192 <= a9 {
		goto am
	}
	bb = an + 396
an:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if c8 == 0 {
		goto ak
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bc)+56))
	if uint32(aq) < uint32(am) {
		a8 = aq
		ao = bc
		goto al
	}
	bd = aq
	goto C
am:
	ap = a9 & 268435455
	ba = *(*int32)(unsafe.Add(a, uint32(an)+156))
	if uint32(ba) <= uint32(ap) {
		goto ab
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(an)+152))
	bb = c7 + ap*20 + 16
	goto an
X:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(db)+74)) = uint8(dc)
	j = ae
	goto a
Y:
	m.StepsLeft = b - 1
	de = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if de == 0 {
		j = ae
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bg = df + 1
	goto Z
ao:
	if dv == 0 {
		j = bh
		goto a
	}
	m.StepsLeft = b - 1
	dw = Fn2961(m, l0, 146)
	a = m.M
	b = m.StepsLeft
	if dw == 0 {
		j = bh
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l0
	e = c + 56
	dy = m.G0
	aF = dy - 16
	m.G0 = aF
	dz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if dz != 0 {
		goto q
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if dA == 0 {
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if bv != 0 {
		goto ap
	}
aq:
	dE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dF = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(dG)
q:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	dH = Fn2990(m, bx, 154, c+60)
	a = m.M
	b = m.StepsLeft
	if dH == 0 {
		E = bw
		goto e
	}
	m.StepsLeft = b - 1
	dI = Fn2991(m, bx, aF+12)
	a = m.M
	b = m.StepsLeft
	if dI == 0 {
		E = bw
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+184))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dJ
	by = 1
	dK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if dK != 0 {
		E = by
		goto e
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if dL != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t + 424
	dM = *(*int32)(unsafe.Add(a, uint32(t)+424))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dM
	*(*int32)(unsafe.Add(a, uint32(t)+424)) = c + 76
	dN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+80))
	dP = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(dP)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = dO
	E = by
e:
	m.G0 = aF + 16
	if E == 0 {
		x = r
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bz = aG + 1
	if bz < 0 {
		goto as
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aG == dS {
		goto at
	}
	bA = bz
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bA
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dW = 167
	*(*uint8)(unsafe.Add(a, uint32(dV+aG))) = uint8(dW)
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bB = dX - 1
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(dY) < uint32(bB) {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = dx - 1
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if dZ != 0 {
		goto r
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if d0 == 0 {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bC != 0 {
		goto ax
	}
ay:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(d6)
r:
	u = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if u != -1 {
		goto az
	}
aA:
	g = *(*int32)(unsafe.Add(a, uint32(c)+56))
	J = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if J == -1 {
		goto aB
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+20))
	K = *(*int32)(unsafe.Add(a, uint32(g)+176))
	if K != -1 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = o
	bO = o + 5
	if bO < 0 {
		goto aE
	}
	ek = *(*int32)(unsafe.Add(a, uint32(g)+300))
	el = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(el-o) <= 4 {
		goto aF
	}
	bP = bO
aG:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bP
	eo = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ep = 151
	*(*uint8)(unsafe.Add(a, uint32(eo+o))) = uint8(ep)
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+184))
	eq = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(eq) < uint32(bQ) {
		goto aH
	}
aI:
	er = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(er+o)+1)) = ek
	w = o
aJ:
	bR = w - J
	bS = 0
	if base.B2i32(bR < w)^base.B2i32(bS < J) == bS {
		goto aK
	}
f:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.StepsLeft = b - 1
	Fn10874(m, aD, bq)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	Fn10874(m, ax, bk)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fc = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = fc
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 536871015
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(l))) = l0
	m.StepsLeft = b - 1
	dv = Fn3141(m, l)
	a = m.M
	b = m.StepsLeft
	m.G0 = l + 32
	goto ao
G:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(at) < uint32(au) {
		goto aP
	}
	bn = at
aQ:
	m.StepsLeft = b - 1
	Fn10874(m, bn, au)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	m.StepsLeft = b - 1
	Fn3104(m, l, l1, 536871015, aw)
	a = m.M
	b = m.StepsLeft
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if dq == 0 {
		goto aN
	}
	goto s
aP:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	bi = at
	aw = l1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(dn+bi<<2)))
	if -1879048192 <= bj {
		goto aT
	}
	bl = av + 396
aU:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if dp == 14 {
		goto aR
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+56))
	if uint32(ay) < uint32(au) {
		bi = ay
		aw = bm
		goto aS
	}
	bn = ay
	goto aQ
aT:
	ax = bj & 268435455
	bk = *(*int32)(unsafe.Add(a, uint32(av)+156))
	if uint32(bk) <= uint32(ax) {
		goto aO
	}
	do = *(*int32)(unsafe.Add(a, uint32(av)+152))
	bl = do + ax*20 + 16
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn3104(m, l, l1, 536871015, aC)
	a = m.M
	b = m.StepsLeft
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if du == 0 {
		goto aL
	}
	goto s
H:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	bo = az
	aC = l1
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(dr+bo<<2)))
	if -1879048192 <= bp {
		goto aX
	}
	br = aB + 396
aY:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if dt == 0 {
		goto aV
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bs)+56))
	if uint32(aE) < uint32(aA) {
		bo = aE
		aC = bs
		goto aW
	}
	bt = aE
	goto I
aX:
	aD = bp & 268435455
	bq = *(*int32)(unsafe.Add(a, uint32(aB)+156))
	if uint32(bq) <= uint32(aD) {
		goto aM
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aB)+152))
	br = ds + aD*20 + 16
	goto aY
b:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if et != 0 {
		goto aZ
	}
a0:
	P = 0
	if x == P {
		j = P
		goto a
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if ez != 0 {
		goto a1
	}
a2:
	j = 1
	goto a
ap:
	D = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dB = *(*int32)(unsafe.Add(a, uint32(D)+140))
	dC = *(*int32)(unsafe.Add(a, uint32(D)+144))
	*(*int32)(unsafe.Add(a, uint32(dB+dC<<2))) = bv
	dD = *(*int32)(unsafe.Add(a, uint32(D)+144))
	*(*int32)(unsafe.Add(a, uint32(D)+144)) = dD + 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	goto aq
ar:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
as:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(dQ)+74)) = uint8(dR)
	x = r
	goto b
at:
	m.StepsLeft = b - 1
	dT = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if dT == 0 {
		x = r
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bA = dU + 1
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bB
	goto aw
ax:
	F = *(*int32)(unsafe.Add(a, uint32(c)+84))
	d1 = *(*int32)(unsafe.Add(a, uint32(F)+140))
	d2 = *(*int32)(unsafe.Add(a, uint32(F)+144))
	*(*int32)(unsafe.Add(a, uint32(d1+d2<<2))) = bC
	d3 = *(*int32)(unsafe.Add(a, uint32(F)+144))
	*(*int32)(unsafe.Add(a, uint32(F)+144)) = d3 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	goto ay
az:
	f = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if u == -1 {
		goto a3
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	G = *(*int32)(unsafe.Add(a, uint32(f)+176))
	if G != -1 {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = n
	bE = n + 5
	if bE < 0 {
		goto a6
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+300))
	ea = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(ea-n) <= 4 {
		goto a7
	}
	bF = bE
a8:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bF
	ed = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ee = 151
	*(*uint8)(unsafe.Add(a, uint32(ed+n))) = uint8(ee)
	bG = *(*int32)(unsafe.Add(a, uint32(f)+184))
	ef = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(ef) < uint32(bG) {
		goto a9
	}
ba:
	eg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(eg+n)+1)) = d9
	v = n
bb:
	bH = v - u
	bI = 0
	if base.B2i32(bH < v)^base.B2i32(bI < u) == bI {
		goto bc
	}
g:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if aI == 0 {
		x = r
		goto b
	}
	goto aA
a3:
	aI = 1
	goto h
t:
	aI = 0
	goto h
a4:
	bD = G + 5
	if bD < G {
		goto g
	}
	if n == bD {
		v = G
		goto bb
	}
	goto a5
a6:
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d8 = 1
	*(*uint8)(unsafe.Add(a, uint32(d7)+74)) = uint8(d8)
	goto t
a7:
	m.StepsLeft = b - 1
	eb = Fn2959(m, f+12, 5)
	a = m.M
	b = m.StepsLeft
	if eb == 0 {
		goto t
	}
	ec = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bF = ec + 5
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = bG
	goto ba
bc:
	eh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	H = u
	bJ = bH
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = H + (eh + 1)
	aH = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ
	if aH == 0 {
		goto be
	}
	I = H + aH
	if base.B2i32(aH < 0) != base.B2i32(I < H) {
		goto g
	}
	bL = v - I
	bM = 0
	if base.B2i32(bL < v)^base.B2i32(bM < I) == bM {
		H = I
		bJ = bL
		goto bd
	}
	goto g
be:
	aI = 1
	goto h
i:
	x = aK
	goto b
aB:
	aK = 1
	goto i
u:
	aK = 0
	goto i
aC:
	bN = K + 5
	if bN < K {
		goto f
	}
	if o == bN {
		w = K
		goto aJ
	}
	goto aD
aE:
	ei = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ej = 1
	*(*uint8)(unsafe.Add(a, uint32(ei)+74)) = uint8(ej)
	goto u
aF:
	m.StepsLeft = b - 1
	em = Fn2959(m, g+12, 5)
	a = m.M
	b = m.StepsLeft
	if em == 0 {
		goto u
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bP = en + 5
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = bQ
	goto aI
aK:
	es = *(*int32)(unsafe.Add(a, uint32(g)+16))
	L = J
	bT = bR
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = L + (es + 1)
	aJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT
	if aJ == 0 {
		goto bg
	}
	N = L + aJ
	if base.B2i32(aJ < 0) != base.B2i32(N < L) {
		goto f
	}
	bV = w - N
	bW = 0
	if base.B2i32(bV < w)^base.B2i32(bW < N) == bW {
		L = N
		bT = bV
		goto bf
	}
	goto f
bg:
	aK = 1
	goto i
aZ:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bX != 0 {
		goto bh
	}
bi:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey
	goto a0
bh:
	O = *(*int32)(unsafe.Add(a, uint32(c)+84))
	eu = *(*int32)(unsafe.Add(a, uint32(O)+140))
	ev = *(*int32)(unsafe.Add(a, uint32(O)+144))
	*(*int32)(unsafe.Add(a, uint32(eu+ev<<2))) = bX
	ew = *(*int32)(unsafe.Add(a, uint32(O)+144))
	*(*int32)(unsafe.Add(a, uint32(O)+144)) = ew + 1
	goto bi
a1:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if eA != 0 {
		goto v
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if eB == 0 {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bY != 0 {
		goto bj
	}
bk:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eG
	eH = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(eH)
v:
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y != -1 {
		goto bl
	}
bm:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if U == -1 {
		goto bn
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	V = *(*int32)(unsafe.Add(a, uint32(i)+176))
	if V != -1 {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(i)+176)) = q
	ca = q + 5
	if ca < 0 {
		goto bq
	}
	eV = *(*int32)(unsafe.Add(a, uint32(i)+300))
	eW = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(eW-q) <= 4 {
		goto br
	}
	cb = ca
bs:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cb
	eZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	e0 = 151
	*(*uint8)(unsafe.Add(a, uint32(eZ+q))) = uint8(e0)
	cc = *(*int32)(unsafe.Add(a, uint32(i)+184))
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if uint32(e1) < uint32(cc) {
		goto bt
	}
bu:
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(e2+q)+1)) = eV
	A = q
bv:
	cd = A - U
	ce = 0
	if base.B2i32(cd < A)^base.B2i32(ce < U) == ce {
		goto bw
	}
j:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eC = *(*int32)(unsafe.Add(a, uint32(Q)+140))
	eD = *(*int32)(unsafe.Add(a, uint32(Q)+144))
	*(*int32)(unsafe.Add(a, uint32(eC+eD<<2))) = bY
	eE = *(*int32)(unsafe.Add(a, uint32(Q)+144))
	*(*int32)(unsafe.Add(a, uint32(Q)+144)) = eE + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	goto bk
bl:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == -1 {
		goto bx
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+20))
	R = *(*int32)(unsafe.Add(a, uint32(h)+176))
	if R != -1 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = p
	b0 = p + 5
	if b0 < 0 {
		goto bA
	}
	eK = *(*int32)(unsafe.Add(a, uint32(h)+300))
	eL = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(eL-p) <= 4 {
		goto bB
	}
	b1 = b0
bC:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b1
	eO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	eP = 151
	*(*uint8)(unsafe.Add(a, uint32(eO+p))) = uint8(eP)
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+184))
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(eQ) < uint32(b2) {
		goto bD
	}
bE:
	eR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(eR+p)+1)) = eK
	z = p
bF:
	b3 = z - y
	b4 = 0
	if base.B2i32(b3 < z)^base.B2i32(b4 < y) == b4 {
		goto bG
	}
k:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if aM == 0 {
		j = P
		goto a
	}
	goto bm
bx:
	aM = 1
	goto l
w:
	aM = 0
	goto l
by:
	bZ = R + 5
	if bZ < R {
		goto k
	}
	if p == bZ {
		z = R
		goto bF
	}
	goto bz
bA:
	eI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eJ = 1
	*(*uint8)(unsafe.Add(a, uint32(eI)+74)) = uint8(eJ)
	goto w
bB:
	m.StepsLeft = b - 1
	eM = Fn2959(m, h+12, 5)
	a = m.M
	b = m.StepsLeft
	if eM == 0 {
		goto w
	}
	eN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b1 = eN + 5
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = b2
	goto bE
bG:
	eS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	S = y
	b5 = b3
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = S + (eS + 1)
	aL = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5
	if aL == 0 {
		goto bI
	}
	T = S + aL
	if base.B2i32(aL < 0) != base.B2i32(T < S) {
		goto k
	}
	b7 = z - T
	b8 = 0
	if base.B2i32(b7 < z)^base.B2i32(b8 < T) == b8 {
		S = T
		b5 = b7
		goto bH
	}
	goto k
bI:
	aM = 1
	goto l
m:
	if aO == 0 {
		j = P
		goto a
	}
	goto a2
bn:
	aO = 1
	goto m
x:
	aO = 0
	goto m
bo:
	b9 = V + 5
	if b9 < V {
		goto j
	}
	if q == b9 {
		A = V
		goto bv
	}
	goto bp
bq:
	eT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eU = 1
	*(*uint8)(unsafe.Add(a, uint32(eT)+74)) = uint8(eU)
	goto x
br:
	m.StepsLeft = b - 1
	eX = Fn2959(m, i+12, 5)
	a = m.M
	b = m.StepsLeft
	if eX == 0 {
		goto x
	}
	eY = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cb = eY + 5
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = cc
	goto bu
bw:
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	W = U
	cf = cd
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = W + (e3 + 1)
	aN = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = cf
	if aN == 0 {
		goto bK
	}
	X = W + aN
	if base.B2i32(aN < 0) != base.B2i32(X < W) {
		goto j
	}
	ch = A - X
	ci = 0
	if base.B2i32(ch < A)^base.B2i32(ci < X) == ci {
		W = X
		cf = ch
		goto bJ
	}
	goto j
bK:
	aO = 1
	goto m
E:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e6 = *(*int32)(unsafe.Add(a, uint32(Y)+140))
	e7 = *(*int32)(unsafe.Add(a, uint32(Y)+144))
	*(*int32)(unsafe.Add(a, uint32(e6+e7<<2))) = cj
	e8 = *(*int32)(unsafe.Add(a, uint32(Y)+144))
	*(*int32)(unsafe.Add(a, uint32(Y)+144)) = e8 + 1
	goto F
}
func Fn3260(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bt, h, bu, ai, q, bv, bw, bx, by, bz, bA, bB, d, J, r, aj int32
	var s, ak, bC, bD, bE, bF, bG, bH, al, bI, bJ, am, bK, bL, j, bM int32
	var t, an, ao, bN, bO, u, ap, aq, K, ar, v, as, at, L, au, bP int32
	var bQ, av, w, bR, aw, ax, ay, x, N, az, bS, aA, bT, bU, aB, bV int32
	var y, bW, bX, aC, aD, aE, bY, c, aF, aG, aH, bZ, aI, b0, f, aJ int32
	var aK, aL, aM, O, b1, l, P, aN, aO, aP, Q, aQ, aR, R, b2, S int32
	var b3, z, aS, b4, aT, b5, T, U, aU, V, W, b6, aV, aW, A, aX int32
	var b7, aY, b8, b9, aZ, X, Y, Z, aa, ca, a0, a1, a2, cb, a3, a4 int32
	var a5, ab, n, cc, a6, cd, ce, cf, cg, ac, B, a7, ch, ad, ci, cj int32
	var a8, a9, ck, cl, ba, cm, cn, bb, bc, bd, o, be, co, cp, e, C int32
	var i, D, bf, bg, cq, cr, cs, ct, cu, cv, bh, cw, cx, bi, cy, cz int32
	var p, bj, bk, cA, E, bl, bm, ae, F, bn, bo, af, g, cB, ag, cC int32
	var cD, cE, bp, G, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var H, bq, k, br, cR, cS, bs, I, cT, cU, cV, cW, cX, cY, ah int32
	var cZ int64
	bt = m.G0
	h = bt - 32
	m.G0 = h
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bu != 0 {
		goto q
	}
r:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bB != 0 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	r = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if r == -1 {
		goto j
	}
	aj = r + 5
	if aj < r {
		goto a
	}
	if J != aj {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bM == 1 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	au = j - L
	if base.B2i32(0 < L) != base.B2i32(au < j) {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	av = bQ + L
	*(*int32)(unsafe.Add(a, uint32(av)+1)) = au
	w = av + 4
k:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bR != 0 {
		goto t
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if ax == aw {
		aC = aw
		goto u
	}
	ay = 0
	x = ay
	N = ay
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if uint32(az) <= uint32(x) {
		goto w
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	aA = bS + N
	bT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bT == 0 {
		goto x
	}
y:
	aB = x + 1
	if aB != ax {
		x = aB
		N = N + 4
		goto v
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aC = bX
u:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if aD != 0 {
		goto z
	}
	aE = 4
A:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aE
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cZ = *(*int64)(unsafe.Add(a, uint32(h)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cZ
	aF = h + 28
	aG = h + 8
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH == 0 {
		goto B
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bZ
	aI = *(*int32)(unsafe.Add(a, uint32(c)+260))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if aI == b0 {
		goto C
	}
	a6 = aI
D:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(cd+a6<<2))) = bY
	ce = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = ce + 1
	cf = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+244))
	ac = cf
	B = cg
	a7 = aH
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if 16777216 <= uint32(ch+B) {
		goto F
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if cj == B {
		goto G
	}
	ba = B
H:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+240))
	*(*int32)(unsafe.Add(a, uint32(cm+ba<<2))) = ci
	cn = *(*int32)(unsafe.Add(a, uint32(c)+244))
	bb = 1
	bc = cn + bb
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = bc
	bd = a7 - bb
	if bd != 0 {
		ac = ac + 4
		B = bc
		a7 = bd
		goto E
	}
	o = 1
b:
	if o == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*uint16)(unsafe.Add(a, uint32(w)+9)) = uint16(be)
	co = int32(uint32(be) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(w+11))) = uint8(co)
t:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	if cp != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if ai != 0 {
		goto J
	}
K:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bA)
	goto r
J:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+140))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+144))
	*(*int32)(unsafe.Add(a, uint32(bv+bw<<2))) = ai
	bx = *(*int32)(unsafe.Add(a, uint32(q)+144))
	*(*int32)(unsafe.Add(a, uint32(q)+144)) = bx + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	goto K
a:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = h + 32
	m.StepsLeft = b
	return ah
c:
	ah = 0
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = J
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ak = s + 5
	if ak < 0 {
		goto L
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+300))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(bF-s) <= 4 {
		goto M
	}
	al = ak
N:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = al
	bI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bJ = 151
	*(*uint8)(unsafe.Add(a, uint32(bI+s))) = uint8(bJ)
	am = *(*int32)(unsafe.Add(a, uint32(d)+184))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(bK) < uint32(am) {
		goto O
	}
P:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bL+s)+1)) = bE
	goto i
L:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(bC)+74)) = uint8(bD)
	goto c
M:
	m.StepsLeft = b - 1
	bG = Fn11124(m, d+12, 5, 128)
	a = m.M
	b = m.StepsLeft
	if bG == 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = bH + 5
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = am
	goto P
s:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if t == -1 {
		w = 0
		goto k
	}
	an = j - t
	ao = 0
	if base.B2i32(an < j)^base.B2i32(ao < t) == ao {
		goto Q
	}
R:
	goto a
Q:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	u = t
	ap = an
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = u + (bO + 1)
	K = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	ar = 0
	if K == ar {
		w = ar
		goto k
	}
	v = u + K
	if base.B2i32(K < 0) != base.B2i32(v < u) {
		goto a
	}
	as = j - v
	at = 0
	if base.B2i32(as < j)^base.B2i32(at < v) == at {
		u = v
		ap = as
		goto S
	}
	goto R
w:
	bV = m.G0
	y = bV - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	m.StepsLeft = b - 1
	bW = Fn10873(m, 8584077, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = bW
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bU
	goto y
z:
	aE = aD
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	o = 1
	goto b
C:
	f = c + 252
	aJ = 1
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aK == 4 {
		goto T
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == 0 {
		goto U
	}
	if 268435455 < uint32(l) {
		goto V
	}
	P = 1
	aN = 3
	aO = l << (uint(aN) % 32)
	aP = l
	Q = l<<(uint(P)%32) | base.B2i32(uint32(aN) < uint32(P<<(uint(0-base.I32_clz(aO-P))%32)-aO))
W:
	aQ = Q << 2
	m.StepsLeft = b - 1
	aR = Fn1061(m, aQ)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		aZ = aP
		X = aK
		Y = aR
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if R&1 != 0 {
		goto X
	}
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+73)) = uint8(b2)
	n = 0
d:
	if n == 0 {
		o = 0
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+260))
	a6 = cc
	goto D
f:
	n = ab
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a4
	ab = 1
	goto f
l:
	if aZ == 0 {
		goto Y
	}
	Z = Y
	aa = X
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ca
	a0 = 4
	a1 = aa + a0
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(a1) < uint32(a2+cb<<2) {
		Z = Z + a0
		aa = a1
		goto Z
	}
	a3 = a2
aa:
	m.StepsLeft = b - 1
	Fn1062(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = Y
	a5 = Q
	goto m
X:
	A = 0
	aX = R & -2
	b7 = *(*int32)(unsafe.Add(a, uint32(aX)+112))
	m.StepsLeft = b - 1
	aY = Fn5610(m, b7, A, aQ, A, aX)
	a = m.M
	b = m.StepsLeft
	if aY == A {
		ab = A
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aZ = b8
	X = b9
	Y = aY
	goto l
n:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aU != 0 {
		goto ab
	}
ac:
	a4 = U
	a5 = aJ
	goto m
ad:
	z = 0
	aS = O & -2
	b4 = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	m.StepsLeft = b - 1
	aT = Fn5610(m, b4, z, 4, z, aS)
	a = m.M
	b = m.StepsLeft
	if aT == z {
		ab = z
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+256)))
	T = b5
	U = aT
	goto n
T:
	aL = 4
	m.StepsLeft = b - 1
	aM = Fn1061(m, aL)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		T = aL
		U = aM
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if O&1 != 0 {
		goto ad
	}
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+73)) = uint8(b1)
	n = 0
	goto d
V:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S&1 != 0 {
		goto ae
	}
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+74)) = uint8(b3)
	n = 0
	goto d
U:
	aP = 0
	Q = aJ
	goto W
ae:
	m.StepsLeft = b - 1
	Fn6732(m, S&-2)
	a = m.M
	b = m.StepsLeft
	n = 0
	goto d
ab:
	V = U
	W = T
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = b6
	aV = 4
	aW = W + aV
	if uint32(aW) < uint32(T+aU<<2) {
		V = V + aV
		W = aW
		goto af
	}
	goto ac
Y:
	a3 = X
	goto aa
F:
	ad = 0
	m.StepsLeft = b - 1
	Fn2962(m, c, ad, 294, ad)
	a = m.M
	b = m.StepsLeft
	o = ad
	goto b
G:
	a8 = 1
	a9 = 3
	m.StepsLeft = b - 1
	ck = Fn11042(m, c+236, a8, 2, a9, a9, 268435455, 4, a8)
	a = m.M
	b = m.StepsLeft
	if ck == 0 {
		o = 0
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+244))
	ba = cl
	goto H
I:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+144)+24))
	if C == -1 {
		goto ag
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+20))
	D = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if D != -1 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = i
	bg = i + 5
	if bg < 0 {
		goto aj
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+300))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(ct-i) <= 4 {
		goto ak
	}
	bh = bg
al:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bh
	cw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cx = 151
	*(*uint8)(unsafe.Add(a, uint32(cw+i))) = uint8(cx)
	bi = *(*int32)(unsafe.Add(a, uint32(e)+184))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(cy) < uint32(bi) {
		goto am
	}
an:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(cz+i)+1)) = cs
	p = i
ao:
	bj = p - C
	bk = 0
	if base.B2i32(bj < p)^base.B2i32(bk < C) == bk {
		goto ap
	}
g:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if af == 0 {
		goto c
	}
	g = l0 + 56
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if cB != 0 {
		goto aq
	}
ar:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if cE != 0 {
		goto as
	}
at:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	if cL != 0 {
		goto au
	}
av:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+64)))
	if cP != 0 {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = 10
	ah = 1
	goto e
ag:
	af = 1
	goto h
o:
	af = 0
	goto h
ah:
	bf = D + 5
	if bf < D {
		goto g
	}
	if i == bf {
		p = D
		goto ao
	}
	goto ai
aj:
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(cq)+74)) = uint8(cr)
	goto o
ak:
	m.StepsLeft = b - 1
	cu = Fn2959(m, e+12, 5)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bh = cv + 5
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = bi
	goto an
ap:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = C
	bl = bj
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = E + (cA + 1)
	ae = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl
	if ae == 0 {
		goto az
	}
	F = E + ae
	if base.B2i32(ae < 0) != base.B2i32(F < E) {
		goto g
	}
	bn = p - F
	bo = 0
	if base.B2i32(bn < p)^base.B2i32(bo < F) == bo {
		E = F
		bl = bn
		goto ay
	}
	goto g
az:
	af = 1
	goto h
aq:
	ag = 0
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cD = Fn3103(m, g, cC, ag)
	a = m.M
	b = m.StepsLeft
	if cD == ag {
		ah = ag
		goto e
	}
	goto ar
as:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bp != 0 {
		goto aA
	}
aB:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(cK)
	goto at
aA:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cF = *(*int32)(unsafe.Add(a, uint32(G)+140))
	cG = *(*int32)(unsafe.Add(a, uint32(G)+144))
	*(*int32)(unsafe.Add(a, uint32(cF+cG<<2))) = bp
	cH = *(*int32)(unsafe.Add(a, uint32(G)+144))
	*(*int32)(unsafe.Add(a, uint32(G)+144)) = cH + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto aB
au:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(cO)
	goto av
aw:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if cQ == 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bq
	if H == bq {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
	if k != 0 {
		goto aC
	}
aD:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
p:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bs != 0 {
		goto aE
	}
aF:
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	cX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+64)) = uint8(cY)
	goto ax
aC:
	br = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if br != k+44 {
		goto aG
	}
aH:
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto aD
aG:
	m.StepsLeft = b - 1
	Fn1062(m, br)
	a = m.M
	b = m.StepsLeft
	goto aH
aE:
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(I)+140))
	cU = *(*int32)(unsafe.Add(a, uint32(I)+144))
	*(*int32)(unsafe.Add(a, uint32(cT+cU<<2))) = bs
	cV = *(*int32)(unsafe.Add(a, uint32(I)+144))
	*(*int32)(unsafe.Add(a, uint32(I)+144)) = cV + 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto aF
}
func Fn3413(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, L, r, aF, N, O, P, s, aG, Q, R, j, aH, e, aI, aJ int32
	var f, S, g, T, U, V, k, W, X, Y, aK, aL, aM, aN, Z, t int32
	var aO, aa, ab, aP, aQ, ac, ad, u, n, c, v, ae, w, x, y, aR int32
	var aS, aT, o, af, z, aU, ag, A, B, h, ah, C, ai, aV, aj, D int32
	var E, ak, al, aW, am, an, d, ao, ap, F, aq, G, ar, aX, as, H int32
	var at, au, av, aY, aw, I, J, aZ, ax, i, ay, a0, a1, a2, az, l int32
	var p, a3, K, aA, aB, a4, aC, a5, a6, a7, a8, q, a9, ba, bb, aD int32
	_, _ = a8, bb
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+295)))
	if aE != 1 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L == 0 {
		goto c
	}
	r = L
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+152)), uint32(aF))
	N = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if N&1 != 0 {
		goto c
	}
	O = N & -2
	if O != 0 {
		r = O
		goto i
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if P == 0 {
		goto d
	}
	s = P
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+152)), uint32(aG))
	Q = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if Q&1 != 0 {
		goto d
	}
	R = Q & -2
	if R != 0 {
		s = R
		goto j
	}
d:
	j = l0 + 184
	aH = m.G0
	e = aH - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	aI = *(*int32)(unsafe.Add(a, uint32(j)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+72))
	f = aI | aJ
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 1
	if f != 0 {
		goto k
	}
	S = -1
l:
	if f&1 != 0 {
		goto m
	}
	g = S
n:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	if 17 < uint32(g) {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(j+g<<2)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T
	if T == 0 {
		goto o
	}
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aM = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aL)+152)), uint32(aM))
	m.StepsLeft = b - 1
	Fn3428(m, e+12)
	a = m.M
	b = m.StepsLeft
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if aN != 0 {
		goto e
	}
a:
	m.G0 = e + 32
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if Z == 0 {
		goto f
	}
	t = Z
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+21)) = uint8(aO)
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa&1 != 0 {
		goto f
	}
	ab = aa & -2
	if ab != 0 {
		t = ab
		goto p
	}
f:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+292)))
	if aP != 2 {
		goto b
	}
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+298)) = uint8(aQ)
b:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if ac != 0 {
		goto q
	}
r:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if an != 0 {
		goto s
	}
t:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if l != 0 {
		goto u
	}
v:
	a5 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+288)), uint32(a5))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+294)))
	if a6 == 1 {
		goto w
	}
x:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+295)))
	if a9 == 1 {
		goto y
	}
z:
	m.StepsLeft = b
	return
k:
	S = base.I32_ctz(f)
	goto l
m:
	g = 0
	goto n
o:
	if g == 17 {
		goto a
	}
	U = int32(-2) << (uint(g) % 32) & f
	if U == 0 {
		goto a
	}
	V = base.I32_ctz(U)
	if 17 < uint32(V) {
		goto a
	}
	k = V
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(j+k<<2)))
	if W != 0 {
		aK = 1
		*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(aK)
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = W
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
		goto e
	}
	if k == 17 {
		goto a
	}
	X = int32(-2) << (uint(k) % 32) & f
	if X == 0 {
		goto a
	}
	Y = base.I32_ctz(X)
	if uint32(Y) <= 17 {
		k = Y
		goto A
	}
	goto a
q:
	ad = l0 + 184
	u = ac
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(u)+16))
	c = n & -2
	if u == c {
		goto C
	}
D:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = -2
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(v&ae)+12)) = w | v&x
	*(*int32)(unsafe.Add(a, uint32(w&ae)+16)) = v | w&x
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+158)))
	*(*uint8)(unsafe.Add(a, uint32(c)+157)) = uint8(y)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+298)))
	if aR == x {
		goto E
	}
F:
	if y != 0 {
		goto g
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+296)))
	if aT&1 == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if o == 0 {
		goto G
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(z&-2)+12)) = z&1 | c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = c
h:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if am != 0 {
		u = am
		goto B
	}
	goto r
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	goto D
E:
	aS = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+152)), uint32(aS))
	goto F
g:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+268))
	ag = aU & 131071
	if ag != 0 {
		goto H
	}
	A = 17
I:
	B = ad + A<<2
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	if y != 0 {
		goto J
	}
	if h == 0 {
		goto K
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aj = -2
	D = aV & aj
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(E&aj)+16)) = E&1 | c
L:
	ak = 76
M:
	al = ak + ad
	aW = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = int32(int64(aW) | int64(int32(1)<<(uint(A)%32)))
	goto h
G:
	af = n | 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = c
	goto h
H:
	A = base.I32_clz(ag) ^ 31
	goto I
J:
	if h == 0 {
		goto N
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(C&-2)+12)) = C&1 | c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
O:
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	ak = 72
	goto M
N:
	ah = n | 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	goto O
K:
	ai = n | 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	goto L
s:
	d = an
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ao&1 != 0 {
		goto Q
	}
	ap = ao & -2
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ap
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = -2
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(F&aq)+12)) = G | F&ar
	*(*int32)(unsafe.Add(a, uint32(G&aq)+16)) = F | G&ar
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(d)+268))
	as = aX & 131071
	if as != 0 {
		goto S
	}
	H = 17
T:
	at = l0 + 184 + H<<2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == 0 {
		goto U
	}
	aY = *(*int32)(unsafe.Add(a, uint32(au)+16))
	aw = -2
	I = aY & aw
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(J&aw)+16)) = J&1 | d
V:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = int32(int64(aZ) | int64(int32(1)<<(uint(H)%32)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+276))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+280))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))) = ay + a0
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))) = ax + a1
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32]))) = a2 - (ay + ax) - -1048576
	az = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if az != 0 {
		d = az
		goto P
	}
	goto t
Q:
	ap = 0
	goto R
S:
	H = base.I32_clz(as) ^ 31
	goto T
U:
	av = d | 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(at))) = d
	goto V
u:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if p != 0 {
		goto W
	}
	aC = l
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = aC
	goto v
W:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	K = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aA = -2
	*(*int32)(unsafe.Add(a, uint32(K&aA))) = K&1 | l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = K
	aB = a3 & aA
	*(*int32)(unsafe.Add(a, uint32(aB))) = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aB
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	aC = a4
	goto X
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(a7)+uint32(_consts[33]))), base.Ui32(int32(1))))
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+298)) = uint8(q)
	*(*uint16)(unsafe.Add(a, uint32(l0)+296)) = uint16(q)
	*(*uint8)(unsafe.Add(a, uint32(l0)+294)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(l0)+292)) = uint8(q)
	goto x
y:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bb = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ba)+uint32(_consts[33]))), base.Ui32(int32(1))))
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+295)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(l0)+293)) = uint8(aD)
	goto z
}
func Fn3690(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, t, b, u, f, l, v, w, n, x, k, o, y, d, g, i int32
	var e, p, z, A, B, q, C, j, r, D, E, F, G, H int32
	var I, s int64
	_ = G
	h = 0
	t = m.G0
	b = t - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+476)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+468)) = uint8(h)
	u = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 25397120
	m.StepsLeft = c - 1
	f = Fn1061(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = f
	if f == h {
		l = b + 464
		v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
		if v == 0 {
			w = 1
			*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(w)
		} else {
		}
		n = *(*int32)(unsafe.Add(a, uint32(b)+472))
		if n == 0 {
		} else {
			x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+476)))
			if x&1 == 0 {
			} else {
				m.StepsLeft = c - 1
				Fn6684(m, n)
				a = m.M
				c = m.StepsLeft
			}
		}
	} else {
		k = 0
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(k)
		*(*uint8)(unsafe.Add(a, uint32(f)+63)) = uint8(k)
		*(*int64)(unsafe.Add(a, uint32(b)+484)) = 34359738432
		o = 8573345
		if base.B2i32(uint32(f - -64) <= uint32(o))|base.B2i32(uint32(o) < uint32(f)) == k {
			I = *(*int64)(unsafe.Add(a, _consts[35]))
			s = I
		} else {
			s = 4198277834460784973
		}
		y = 0
		*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(y)
		*(*int64)(unsafe.Add(a, uint32(f))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+452)) = 8569079
		*(*int32)(unsafe.Add(a, uint32(b)+448)) = 7
		d = b + 464
		g = 8451540
		m.StepsLeft = c - 1
		Fn5445(m, d, g, b+448)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+436)) = 8510565
		*(*int32)(unsafe.Add(a, uint32(b)+432)) = 14
		m.StepsLeft = c - 1
		Fn5445(m, d, g, b+432)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+420)) = 8466751
		*(*int32)(unsafe.Add(a, uint32(b)+416)) = 10
		m.StepsLeft = c - 1
		Fn5445(m, d, g, b+416)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+404)) = 8470041
		*(*int32)(unsafe.Add(a, uint32(b)+400)) = 20
		m.StepsLeft = c - 1
		Fn5445(m, d, g, b+400)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+388)) = 8503540
		i = 6
		*(*int32)(unsafe.Add(a, uint32(b)+384)) = i
		m.StepsLeft = c - 1
		Fn5445(m, d, g, b+384)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+372)) = 8572385
		*(*int32)(unsafe.Add(a, uint32(b)+368)) = i
		m.StepsLeft = c - 1
		Fn5445(m, d, g, b+368)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+356)) = 8572357
		*(*int32)(unsafe.Add(a, uint32(b)+352)) = i
		m.StepsLeft = c - 1
		Fn5445(m, d, g, b+352)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+340)) = 8466006
		*(*int32)(unsafe.Add(a, uint32(b)+336)) = i
		m.StepsLeft = c - 1
		Fn5445(m, d, g, b+336)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+320)) = 8482294
		e = 8451473
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+320)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+304)) = 8442122
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+304)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+288)) = 8441700
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+288)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = 8433770
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+272)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+256)) = 8436341
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+256)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = 8481382
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+240)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = 8533137
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+224)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+208)) = 8441827
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+208)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = 8477664
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+192)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = 8456699
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+176)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = 8467518
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+160)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8491887
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+144)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = 8487529
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+128)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8452839
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+112)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8572433
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+96)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8466935
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+80)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8477510
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b - -64)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8433763
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+48)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8464659
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+32)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8572454
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b+16)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b))) = 8456588
		m.StepsLeft = c - 1
		Fn5445(m, d, e, b)
		a = m.M
		c = m.StepsLeft
		p = 1
		z = *(*int32)(unsafe.Add(a, uint32(b)+464))
		A = *(*int32)(unsafe.Add(a, uint32(z)))
		m.StepsLeft = c - 1
		m.T0[A].(func(*base.Module, int32, int32, int32))(m, d, 8637599, p)
		a = m.M
		c = m.StepsLeft
		B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+468)))
		if B == p {
			q = *(*int32)(unsafe.Add(a, uint32(b)+472))
			if q == 0 {
			} else {
				C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+476)))
				if C&1 == 0 {
				} else {
					m.StepsLeft = c - 1
					Fn6684(m, q)
					a = m.M
					c = m.StepsLeft
				}
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(b)+484)) = 0
			j = *(*int32)(unsafe.Add(a, uint32(b)+480))
			r = 0
			*(*int32)(unsafe.Add(a, uint32(b)+480)) = r
			if j == r {
			} else {
				D = *(*int32)(unsafe.Add(a, uint32(l0)+144))
				E = *(*int32)(unsafe.Add(a, uint32(D)+152))
				m.StepsLeft = c - 1
				F = Fn1018(m, j)
				a = m.M
				c = m.StepsLeft
				m.StepsLeft = c - 1
				G = Fn985(m, j, 1, F, E)
				a = m.M
				c = m.StepsLeft
				m.StepsLeft = c - 1
				Fn1062(m, j)
				a = m.M
				c = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 25455760
	H = *(*int32)(unsafe.Add(a, uint32(b)+480))
	m.StepsLeft = c - 1
	Fn1062(m, H)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 496
	m.StepsLeft = c
	return
}
func Fn4253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, n, b, c, v, r, s, h, y, E, F, G, az, H, I, J int32
	var K, L, N, O, aA, P, d, e, i, z, Q, R, aB, S, T, U int32
	var aC, V, A, W, X, Y, f, j, g, Z, B, aa, ab, aD, ac, ad int32
	var ae, aE, af, C, ag, ah, ai, k, l, t, aj, D, ak, al, w, aF int32
	var aG, aH, am, an, ao, ap, o, u, x, aq, ar, as, p, aI, aJ, at int32
	var au, av, aw, aK, ax, ay int32
	q = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = b + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = h - 48
	if 10 <= uint32(y) {
		goto f
	}
	F = y
g:
	if n < b {
		goto h
	}
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	P = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
	d = c
	e = P
	i = v
c:
	z = e - 48
	if 10 <= uint32(z) {
		goto i
	}
	R = z
j:
	if b <= d {
		goto k
	}
	if uint32(s) <= uint32(q) {
		goto l
	}
	if i&1 != 0 {
		goto m
	}
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	V = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = V
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(A)
	W = -1
	if 65535 < uint32(e) {
		goto n
	}
	X = W
o:
	if e == 2097152 {
		goto p
	}
	Y = X
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Y + d
	f = b
	j = A
	g = V
d:
	Z = R + F<<4
	if l1 == 2 {
		o = Z
		goto a
	}
	B = g - 48
	if 10 <= uint32(B) {
		goto r
	}
	ab = B
s:
	if b <= f {
		goto t
	}
	if uint32(s) <= uint32(q) {
		goto u
	}
	if j&1 != 0 {
		goto v
	}
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	af = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = af
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(C)
	ag = -1
	if 65535 < uint32(g) {
		goto w
	}
	ah = ag
x:
	if g == 2097152 {
		goto y
	}
	ai = ah
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai + f
	k = b
	l = af
	t = C
e:
	aj = ab + Z<<4
	if l1 == 3 {
		o = aj
		goto a
	}
	D = l - 48
	if 10 <= uint32(D) {
		goto A
	}
	al = D
B:
	w = al + aj<<4
	if b <= k {
		goto C
	}
	if uint32(s) <= uint32(q) {
		goto D
	}
	if t&1 != 0 {
		o = w
		goto a
	}
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(am)
	an = -1
	if 65535 < uint32(l) {
		goto E
	}
	ao = an
F:
	if l == 2097152 {
		goto G
	}
	ap = ao
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ap + k
	o = w
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	ay = 1
I:
	return ay
b:
	aq = -1
	if 65535 < uint32(h) {
		goto J
	}
	ar = aq
K:
	if h == 2097152 {
		goto L
	}
	as = ar
M:
	p = as + n
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = p
	aI = base.B2i32(p < b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aI)
	if p < b {
		goto N
	}
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	return ax
f:
	E = y | 32
	if 6 <= uint32(E-49) {
		u = h
		x = v
		goto b
	}
	F = E - 39
	goto g
h:
	if !(uint32(q) < uint32(s)) {
		N = int32(*(*uint8)(unsafe.Add(a, uint32(n+r))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = N
		O = n + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = O
		d = O
		e = N
		i = v
		goto c
	}
	G = 1
	if v&G != 0 {
		d = n
		e = h
		i = G
		goto c
	}
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	H = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = H
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(I)
	J = -1
	if 65535 < uint32(h) {
		goto O
	}
	K = J
P:
	if h == 2097152 {
		goto Q
	}
	L = K
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L + n
	d = b
	e = H
	i = 1
	goto c
O:
	K = -2
	goto P
Q:
	L = J
	goto R
i:
	Q = z | 32
	if !(5 < uint32(Q-49)) {
		R = Q - 39
		goto j
	}
	u = e
	x = i
	goto b
k:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	S = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S
	f = c
	j = i
	g = S
	goto d
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d+r))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = T
	U = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = U
	f = U
	j = i
	g = T
	goto d
m:
	f = d
	j = 1
	g = e
	goto d
n:
	X = -2
	goto o
p:
	Y = W
	goto q
r:
	aa = B | 32
	if !(5 < uint32(aa-49)) {
		ab = aa - 39
		goto s
	}
	u = g
	x = j
	goto b
t:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	ac = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ac
	k = c
	l = ac
	t = j
	goto e
u:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f+r))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ad
	ae = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ae
	k = ae
	l = ad
	t = j
	goto e
v:
	k = f
	l = g
	t = 1
	goto e
w:
	ah = -2
	goto x
y:
	ai = ag
	goto z
A:
	ak = D | 32
	if !(5 < uint32(ak-49)) {
		al = ak - 39
		goto B
	}
	u = l
	x = t
	goto b
C:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	o = w
	goto a
D:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k+r))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k + 1
	o = w
	goto a
E:
	ao = -2
	goto F
G:
	ap = an
	goto H
J:
	ar = -2
	goto K
L:
	as = aq
	goto M
N:
	if !(uint32(q) < uint32(s)) {
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(p+r))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aK
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = p + 1
		return 0
	}
	if x&1 != 0 {
		ay = 0
		goto I
	}
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(at)
	au = -1
	if 65535 < uint32(u) {
		goto S
	}
	av = au
T:
	if u == 2097152 {
		goto U
	}
	aw = av
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw + p
	return 0
S:
	av = -2
	goto T
U:
	aw = au
	goto V
}
func Fn4266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, am, c, D, e, k, an, ao, E, ap, F, G, H, I, aq, ar int32
	var J, x, l, K, n, L, y, z, as, o, A, N, O, f, at, au int32
	var P, Q, R, S, d, B, p, q, av, aw, T, ax, U, V, W, X int32
	var Y, g, h, ay, az, Z, aa, r, s, aA, C, t, u, aB, aC, ab int32
	var aD, ac, ad, ae, af, ag, i, j, aE, aF, ah, ai, v, w, aG, aH int32
	var aI, aj, ak, aJ, aK int32
	al = 0
	am = m.G0
	c = am - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(al)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if D != 92 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if A <= o {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = 1
	f = int32(*(*uint16)(unsafe.Add(a, uint32(N+o<<(uint(O)%32)))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	P = 0
	Q = at | base.B2i32(au&144 != P)
	if Q&O == P {
		d = f
		goto b
	}
	R = o + 1
	if base.B2i32(f&64512 != 55296)|base.B2i32(A <= R) != 0 {
		d = f
		goto b
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(N+R<<1))))
	if S&64512 != 56320 {
		d = f
		goto b
	}
	d = f<<10 + S - 56613888
b:
	if d != 45 {
		goto i
	}
	if Q&1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 45
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	t = C + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if t < u {
		goto j
	}
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = u + 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if !(e < k) {
		as = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(as)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k + 1
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(c) < uint32(an) {
		goto k
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	J = 0
	x = 1
	l = e + x
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(K+e<<(uint(x)%32)))))
	if base.B2i32((aq|base.B2i32(ar&144 != J))&x == J)|base.B2i32(k <= l)|base.B2i32(n&64512 != 55296) != 0 {
		y = n
		z = l
		goto g
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K+l<<1))))
	if L&64512 != 56320 {
		y = n
		z = l
		goto g
	}
	y = n<<10 + L - 56613888
	z = e + 2
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = z
	goto a
k:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ao != 0 {
		goto a
	}
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(E)
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	G = -1
	if 65535 < uint32(F) {
		goto l
	}
	H = G
m:
	if F == 2097152 {
		goto n
	}
	I = H
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I + e
	goto a
l:
	H = -2
	goto m
n:
	I = G
	goto o
f:
	m.StepsLeft = b - 1
	Fn4260(m, c+14, l0, d, 0, l1)
	a = m.M
	b = m.StepsLeft
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ak)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if (ak|aJ)&1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aK = Fn4263(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK
	goto a
e:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if aH != 0 {
		goto a
	}
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o - aj
	goto a
i:
	if d == 2097152 {
		goto e
	}
	if d != 98 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	p = B + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if !(p < q) {
		aA = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aA)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = q + 1
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(c) < uint32(av) {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(Y+p<<1))))
	h = B + 2
	if q <= h {
		r = h
		s = g
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	Z = 0
	if base.B2i32((ay|base.B2i32(az&144 != Z))&1 == Z)|base.B2i32(g&64512 != 55296) != 0 {
		r = h
		s = g
		goto c
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Y+h<<1))))
	if aa&64512 != 56320 {
		r = h
		s = g
		goto c
	}
	r = B + 3
	s = g<<10 + aa - 56613888
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = r
	goto a
p:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if aw != 0 {
		goto a
	}
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(T)
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = q
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	V = -1
	if 65535 < uint32(U) {
		goto q
	}
	W = V
r:
	if U == 2097152 {
		goto s
	}
	X = W
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X + p
	goto a
q:
	W = -2
	goto r
s:
	X = V
	goto t
j:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(c) < uint32(aB) {
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(ag+t<<1))))
	j = C + 2
	if u <= j {
		v = j
		w = i
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	ah = 0
	if base.B2i32((aE|base.B2i32(aF&144 != ah))&1 == ah)|base.B2i32(i&64512 != 55296) != 0 {
		v = j
		w = i
		goto d
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ag+j<<1))))
	if ai&64512 != 56320 {
		v = j
		w = i
		goto d
	}
	v = C + 3
	w = i<<10 + ai - 56613888
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = v
	goto a
u:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if aC != 0 {
		goto a
	}
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(ab)
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = u
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	ad = -1
	if 65535 < uint32(ac) {
		goto v
	}
	ae = ad
w:
	if ac == 2097152 {
		goto x
	}
	af = ae
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af + t
	goto a
v:
	ae = -2
	goto w
x:
	af = ad
	goto y
}
func Fn4308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, an, c, D, e, k, ao, ap, E, aq, F, G, H, I, ar, as int32
	var J, x, l, K, n, L, y, z, at, o, A, N, O, f, au, av int32
	var P, Q, R, S, d, B, p, q, aw, ax, T, ay, U, V, W, X int32
	var Y, g, h, az, aA, Z, aa, r, s, aB, C, t, u, aC, aD, ab int32
	var aE, ac, ad, ae, af, ag, i, j, aF, aG, ah, ai, v, w, aH, aI int32
	var aJ, aj, ak, al, aK, aL int32
	am = 0
	an = m.G0
	c = an - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(am)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if D != 92 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if A <= o {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = 1
	f = int32(*(*uint16)(unsafe.Add(a, uint32(N+o<<(uint(O)%32)))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	P = 0
	Q = au | base.B2i32(av&144 != P)
	if Q&O == P {
		d = f
		goto b
	}
	R = o + 1
	if base.B2i32(f&64512 != 55296)|base.B2i32(A <= R) != 0 {
		d = f
		goto b
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(N+R<<1))))
	if S&64512 != 56320 {
		d = f
		goto b
	}
	d = f<<10 + S - 56613888
b:
	if d != 45 {
		goto i
	}
	if Q&1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 45
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	t = C + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if t < u {
		goto j
	}
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = u + 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = D
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if !(e < k) {
		at = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(at)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k + 1
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(c) < uint32(ao) {
		goto k
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	J = 0
	x = 1
	l = e + x
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(K+e<<(uint(x)%32)))))
	if base.B2i32((ar|base.B2i32(as&144 != J))&x == J)|base.B2i32(k <= l)|base.B2i32(n&64512 != 55296) != 0 {
		y = n
		z = l
		goto g
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K+l<<1))))
	if L&64512 != 56320 {
		y = n
		z = l
		goto g
	}
	y = n<<10 + L - 56613888
	z = e + 2
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = z
	goto a
k:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ap != 0 {
		goto a
	}
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(E)
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	G = -1
	if 65535 < uint32(F) {
		goto l
	}
	H = G
m:
	if F == 2097152 {
		goto n
	}
	I = H
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I + e
	goto a
l:
	H = -2
	goto m
n:
	I = G
	goto o
f:
	ak = 0
	m.StepsLeft = b - 1
	Fn4306(m, c+8, l0, d, ak, l1, ak, l2, l3)
	a = m.M
	b = m.StepsLeft
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(al)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if (al|aK)&1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aL = Fn4263(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l4))) = aL
	goto a
e:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if aI != 0 {
		goto a
	}
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o - aj
	goto a
i:
	if d == 2097152 {
		goto e
	}
	if d != 98 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	p = B + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if !(p < q) {
		aB = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aB)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = q + 1
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(c) < uint32(aw) {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(Y+p<<1))))
	h = B + 2
	if q <= h {
		r = h
		s = g
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	Z = 0
	if base.B2i32((az|base.B2i32(aA&144 != Z))&1 == Z)|base.B2i32(g&64512 != 55296) != 0 {
		r = h
		s = g
		goto c
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Y+h<<1))))
	if aa&64512 != 56320 {
		r = h
		s = g
		goto c
	}
	r = B + 3
	s = g<<10 + aa - 56613888
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = r
	goto a
p:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ax != 0 {
		goto a
	}
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(T)
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = q
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	V = -1
	if 65535 < uint32(U) {
		goto q
	}
	W = V
r:
	if U == 2097152 {
		goto s
	}
	X = W
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X + p
	goto a
q:
	W = -2
	goto r
s:
	X = V
	goto t
j:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(c) < uint32(aC) {
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(ag+t<<1))))
	j = C + 2
	if u <= j {
		v = j
		w = i
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	ah = 0
	if base.B2i32((aF|base.B2i32(aG&144 != ah))&1 == ah)|base.B2i32(i&64512 != 55296) != 0 {
		v = j
		w = i
		goto d
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ag+j<<1))))
	if ai&64512 != 56320 {
		v = j
		w = i
		goto d
	}
	v = C + 3
	w = i<<10 + ai - 56613888
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = v
	goto a
u:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if aD != 0 {
		goto a
	}
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(ab)
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = u
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	ad = -1
	if 65535 < uint32(ac) {
		goto v
	}
	ae = ad
w:
	if ac == 2097152 {
		goto x
	}
	af = ae
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af + t
	goto a
v:
	ae = -2
	goto w
x:
	af = ad
	goto y
}
func Fn5160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var af, b, g, ag, D, ah, ai, aj, ak, E, F, h, al, am, an, ao int32
	var G, H, ap, aq, ar, as, at, au, k, I, av, l, aw, J, ax, ay int32
	var az, K, aA, n, o, i, L, aB, p, aC, N, aD, aE, aF, aG, O int32
	var aH, q, aI, r, aJ, aK, aL, aM, P, aN, Q, j, R, aO, aP, s int32
	var aQ, aR, aS, aT, t, aU, aV, S, T, aW, aX, aY, U, V, u, aZ int32
	var a0, a1, a2, a3, v, w, a4, a5, a6, a7, a8, x, a9, ba, bb, bc int32
	var W, e, bd, be, d, bf, bg, bh, bi int32
	var bj, y, X, Y, Z, bk, bl, z, aa, ab, ac, bm, f, A, B, C int64
	var ad, ae float64
	af = m.G0
	b = af - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -523986010112
	g = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = b + 72
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 48
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[19])))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak | 4
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	E = b + 96
	F = b + 68
	h = b + 80
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	G = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if G != 0 {
		goto k
	}
l:
	m.StepsLeft = c - 1
	ap = Fn6978(m, l0, l1, E, F, h)
	a = m.M
	c = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if ap != 0 {
		goto h
	}
	d = 0
a:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	m.G0 = b + 160
	m.StepsLeft = c
	return d
h:
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if y&-17179869184 != -532575944704 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	p = *(*int32)(unsafe.Add(a, uint32(aB)))
	if base.B2i32(p == 25515568)|base.B2i32(p == 25515592) != 0 {
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if aC&48 == 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if O == 0 {
		q = i
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(O)+28))
	if aH != 0 {
		goto d
	}
	q = i
i:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(q) | -498216206336
	m.StepsLeft = c - 1
	r = Fn6416(m, l0, 1, b+96, 25355324)
	a = m.M
	c = m.StepsLeft
	if r != 0 {
		goto o
	}
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	d = 0
	goto a
q:
	m.StepsLeft = c - 1
	as = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, E, F, h)
	a = m.M
	c = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	au = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if as != 0 {
		goto h
	}
	d = 0
	goto a
k:
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if H != 0 {
		goto q
	}
	goto l
e:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	P = b + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM
	X = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 144
	if X == 0 {
		goto r
	}
	Y = X | -498216206336
s:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 108
	Z = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0 + 56
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	j = b + 88
	R = b + 48
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	bl = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(aO-16))) = bl
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int64)(unsafe.Add(a, uint32(b+152)))
	*(*int64)(unsafe.Add(a, uint32(aP-8))) = z
	if z&-4294967296 != -498216206336 {
		goto f
	}
	s = base.I32_wrap_i64(z)
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+6)))
	if aT&2 == 0 {
		goto f
	}
	aa = *(*int64)(unsafe.Add(a, uint32(h)))
	if aa&-4294967296 != -498216206336 {
		goto b
	}
	t = base.I32_wrap_i64(aa)
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	S = *(*int32)(unsafe.Add(a, uint32(aV)))
	if base.B2i32(S != 25515568)&base.B2i32(S != 25515592) != 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(t+16)))
	if ab&96 != 0 {
		goto b
	}
	T = base.I32_wrap_i64(ab)
	if T&128|base.B2i32(T&7 == 6) != 0 {
		goto b
	}
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(t+32))))
	if ac == 0 {
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ac))+8)))
	if aW&14 == 0 {
		goto f
	}
b:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	aY = *(*int32)(unsafe.Add(a, uint32(s+56)))
	U = *(*int32)(unsafe.Add(a, uint32(aY)+840))
	if U != 0 {
		goto t
	}
	V = s
u:
	*(*int64)(unsafe.Add(a, uint32(aX-8))) = base.I64_extend_i32_u(V) | -498216206336
f:
	m.StepsLeft = c - 1
	u = Fn5155(m, l0, j, 0, Q)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 25362028
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	if u != 0 {
		goto x
	}
y:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	be = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	d = u
	goto a
m:
	if y&-4294967296 != -498216206336 {
		goto g
	}
	k = base.I32_wrap_i64(y)
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	l = *(*int32)(unsafe.Add(a, uint32(av)))
	if base.B2i32(l == 25515568)|base.B2i32(l == 25515592) != 0 {
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if aw&48 == 0 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if K == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if aA != 0 {
		goto e
	}
g:
	n = 0
	m.StepsLeft = c - 1
	o = Fn6416(m, l0, 1, h, 25355324)
	a = m.M
	c = m.StepsLeft
	if o == n {
		d = n
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	m.StepsLeft = c - 1
	Fn11038(m, l0, 12, b+16, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, o)
	a = m.M
	c = m.StepsLeft
	d = n
	goto a
z:
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+132))
	m.StepsLeft = c - 1
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, J, k)
	a = m.M
	c = m.StepsLeft
	if az == 0 {
		goto g
	}
	goto e
d:
	m.StepsLeft = c - 1
	aL = Fn6754(m, l0, l1, l2, l3)
	a = m.M
	c = m.StepsLeft
	d = aL
	goto a
n:
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+132))
	m.StepsLeft = c - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, N, i)
	a = m.M
	c = m.StepsLeft
	if aF != 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = aG
	goto i
o:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	m.StepsLeft = c - 1
	Fn11038(m, l0, 12, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, r)
	a = m.M
	c = m.StepsLeft
	goto p
r:
	Y = -532575944704
	goto s
t:
	V = U
	goto u
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	bm = *(*int64)(unsafe.Add(a, uint32(aZ-16)))
	*(*int64)(unsafe.Add(a, uint32(R))) = bm
	goto w
x:
	f = *(*int64)(unsafe.Add(a, uint32(b)+48))
	A = f & -4294967296
	if A != -541165879296 {
		goto A
	}
	e = base.B2i32(base.I32_wrap_i64(f) != 0)
c:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	goto y
B:
	if f&-17179869184 == -532575944704 {
		e = 0
		goto c
	}
	if uint64(f) <= 18446743528248705023 {
		goto C
	}
	if A == -485331304448 {
		e = 1
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(R)))
	C = B & -4294967296
	if C != -493921239040 {
		goto D
	}
E:
	bc = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(B))+4))
	W = base.B2i32(bc != 0)
F:
	e = W
	goto c
A:
	if A != -515396075520 {
		goto B
	}
	e = base.B2i32(base.I32_wrap_i64(f) != 0)
	goto c
C:
	ad = base.F64_reinterpret_i64(f)
	ae = float64(0)
	e = base.F64_gt(ad, ae) | base.F64_lt(ad, ae)
	goto c
G:
	v = base.I32_wrap_i64(B)
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if a4&48 != 0 {
		x = w
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if a6 != 25437567 {
		x = w
		goto j
	}
	m.StepsLeft = c - 1
	a7 = Fn5119(m, v)
	a = m.M
	c = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	x = a8
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+4)))
	W = base.B2i32(bb&64 == 0)
	goto F
D:
	if C == -489626271744 {
		goto E
	}
	if C == -498216206336 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bO, b, bP, bQ, q, at, bR, bS, O, bT, au, P, av, aw, bU, x int32
	var i, y, ax, ay, bV, bW, Q, az, bX, R, aA, S, aB, T, aC, aD int32
	var aE, aF, z, bY, bZ, b0, b1, b2, A, b3, B, d, b4, C, aG, b5 int32
	var U, r, aH, aI, l, V, aJ, aK, aL, aM, aN, aO, W, aP, aQ, aR int32
	var X, s, aS, aT, Y, aU, aV, b6, aW, aX, n, b7, Z, b8, aY, aa int32
	var aZ, a0, b9, D, j, E, a1, a2, ca, cb, ab, a3, cc, ac, a4, ad int32
	var a5, ae, a6, a7, a8, a9, F, cd, ce, cf, t, ba, cg, ch, ci, bb int32
	var af, bc, bd, ag, cj, G, k, H, be, bf, ck, cl, ah, bg, cm, ai int32
	var bh, aj, bi, ak, bj, bk, bl, bm, I, cn, co, cp, cq, cr, cs, J int32
	var e, ct, K, bn, cu, al, u, bo, bp, o, am, bq, br, bs, bt, bu int32
	var bv, an, bw, bx, by, ao, v, bz, bA, ap, bB, bC, cv, bD, bE, p int32
	var cw, aq int32
	var f, bF, w, cx, ar, bG, cy, bH, L, bI, cz, as, bJ, cA, bK, N int64
	var bL int64
	var g, bM, h, bN float64
	_, _, _ = bW, cb, cl
	bO = m.G0
	b = bO - 32
	m.G0 = b
	f = *(*int64)(unsafe.Add(a, uint32(l1)))
	bF = f & -4294967296
	if bF != -489626271744 {
		goto p
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(f)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 24
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 32
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(cz)
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cf
	m.StepsLeft = c - 1
	t = Fn5386(m, l0, b+28)
	a = m.M
	c = m.StepsLeft
	ba = t & 1
	if ba != 0 {
		goto f
	}
	if t == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = 8
	af = ci & bb
	bc = 3
	bd = int32(uint32(af) >> (uint(bc) % 32))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bd != int32(uint32(cj&bb)>>(uint(bc)%32)) {
		I = bd
		goto g
	}
	if af != 0 {
		goto r
	}
	G = t
s:
	k = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if af != 0 {
		goto t
	}
	H = ag
u:
	be = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if k != be {
		goto v
	}
	bf = k<<2 - 4
	ck = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cl = base.B2i32(uint32(k) < 3)
	if uint32(k) < 3 {
		goto w
	}
	ah = ck
x:
	if ah != 0 {
		goto y
	}
	bg = 4
z:
	cm = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(k) < 3 {
		goto A
	}
	ai = cm
B:
	if ai != 0 {
		goto C
	}
	bh = 4
D:
	aj = bf + bg
	bi = k + 1
	ak = bh + bf
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bj = bi - 1
	if bj == 0 {
		goto F
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ak)))
	bl = *(*int32)(unsafe.Add(a, uint32(aj)))
	bm = 4
	if bk == bl {
		aj = aj - bm
		bi = bj
		ak = ak - bm
		goto E
	}
	I = base.B2i32(uint32(bl) <= uint32(bk))
g:
	cn = I | 256
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(cn)
f:
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	aq = base.B2i32(ba == 0)
k:
	m.G0 = b + 32
	m.StepsLeft = c
	return aq
a:
	aq = 1
	goto k
G:
	if uint64(f) < 18446743528248705024 {
		goto H
	}
	h = base.F64_convert_i32_s(base.I32_wrap_i64(f))
I:
	if base.F64_ne(h, h) != 0 {
		goto J
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = base.I64_reinterpret_f64(h)
	if 9218868437227405312 <= uint64(as&9223372036854775807) {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if e == 0 {
		goto K
	}
	ct = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ct & 8
	bN = float64(0)
	if base.B2i32(base.B2i32(K != 0) != base.F64_lt(h, bN))|base.F64_eq(h, bN) != 0 {
		goto d
	}
	bn = base.I32_wrap_i64(int64(uint64(as)>>52)) & 2047
	if uint32(bn) <= 1022 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(e) < 3 {
		goto L
	}
	al = cu
M:
	if al != 0 {
		goto N
	}
	u = 4
O:
	bo = e - 1
	bp = *(*int32)(unsafe.Add(a, uint32(u+bo<<2)))
	o = base.I32_clz(bp)
	am = e<<5 - o
	bq = (bn - 1022) & 65535
	if am < bq {
		goto P
	}
	if uint32(bq) < uint32(am) {
		goto d
	}
	bs = 32
	bJ = base.I64_extend_i32_u(bp) << (uint(base.I64_extend_i32_u(o+bs)) % 64)
	bt = 0
	bu = bs - o
	if uint32(am) <= uint32(bu) {
		ao = bt
		v = bo
		N = bJ
		goto m
	}
	if e == 1 {
		goto Q
	}
	bv = 2
	an = e - bv
	cA = int64(*(*uint32)(unsafe.Add(a, uint32(u+an<<(uint(bv)%32)))))
	bK = cA<<(uint(base.I64_extend_i32_u(o))%64) | bJ
	bw = 0
	if base.B2i32(an == bw)|base.B2i32(o == bw) != 0 {
		ao = bt
		v = an
		N = bK
		goto m
	}
	bx = e - 3
	by = *(*int32)(unsafe.Add(a, uint32(u+bx<<2)))
	ao = base.B2i32(by<<(uint(o)%32) != 0)
	v = bx
	N = int64(uint64(base.I64_extend_i32_u(by))>>(uint(base.I64_extend_i32_u(bu))%64)) | bK
m:
	bL = as<<11 | int64(-9223372036854775807-1)
	if uint64(N) < uint64(bL) {
		goto R
	}
	if ao|base.B2i32(uint64(bL) < uint64(N)) != 0 {
		goto d
	}
	bA = 1
	ap = v<<2 + u - 4
	bB = v + bA
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bC = bB - 1
	if bC == 0 {
		goto T
	}
	if base.B2i32(uint32(v-bA) < uint32(e)) == 0 {
		goto U
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cv == 0 {
		ap = ap - 4
		bB = bC
		goto S
	}
d:
	if K != 0 {
		goto V
	}
	bE = 1
W:
	p = bE
b:
	cw = base.B2i32(0 < p) | 256
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(cw)
	goto a
p:
	if bF != -493921239040 {
		goto G
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	if w&-4294967296 == -489626271744 {
		goto X
	}
	A = base.I32_wrap_i64(w)
	if uint64(w) <= 18446743536838639615 {
		goto Y
	}
	Z = base.I32_wrap_i64(f)
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aY = 8
	aa = b8 & aY
	aZ = 3
	a0 = int32(uint32(aa) >> (uint(aZ) % 32))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a0 != int32(uint32(b9&aY)>>(uint(aZ)%32)) {
		F = a0
		goto h
	}
	if aa != 0 {
		goto Z
	}
	D = Z
aa:
	j = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if aa != 0 {
		goto ab
	}
	E = A
ac:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if j != a1 {
		goto ad
	}
	a2 = j<<2 - 4
	ca = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cb = base.B2i32(uint32(j) < 3)
	if uint32(j) < 3 {
		goto ae
	}
	ab = ca
af:
	if ab != 0 {
		goto ag
	}
	a3 = 4
ah:
	cc = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(j) < 3 {
		goto ai
	}
	ac = cc
aj:
	if ac != 0 {
		goto ak
	}
	a4 = 4
al:
	ad = a2 + a3
	a5 = j + 1
	ae = a4 + a2
am:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a6 = a5 - 1
	if a6 == 0 {
		goto an
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a9 = 4
	if a7 == a8 {
		ad = ad - a9
		a5 = a6
		ae = ae - a9
		goto am
	}
	F = base.B2i32(uint32(a8) <= uint32(a7))
h:
	cd = F | 256
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(cd)
	goto a
X:
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(f)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 32
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 24
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(cx)
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bQ
	m.StepsLeft = c - 1
	q = Fn5386(m, l0, b+16)
	a = m.M
	c = m.StepsLeft
	at = q & 1
	if at != 0 {
		goto i
	}
	if q == 0 {
		goto ao
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	au = 8
	P = bT & au
	av = 3
	aw = int32(uint32(P) >> (uint(av) % 32))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aw != int32(uint32(bU&au)>>(uint(av)%32)) {
		z = aw
		goto j
	}
	if P != 0 {
		goto ap
	}
	x = O
aq:
	i = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if P != 0 {
		goto ar
	}
	y = q
as:
	ax = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if i != ax {
		goto at
	}
	ay = i<<2 - 4
	bV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bW = base.B2i32(uint32(i) < 3)
	if uint32(i) < 3 {
		goto au
	}
	Q = bV
av:
	if Q != 0 {
		goto aw
	}
	az = 4
ax:
	bX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(i) < 3 {
		goto ay
	}
	R = bX
az:
	if R != 0 {
		goto aA
	}
	aA = 4
aB:
	S = ay + az
	aB = i + 1
	T = aA + ay
aC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aC = aB - 1
	if aC == 0 {
		goto aD
	}
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	aF = 4
	if aD == aE {
		S = S - aF
		aB = aC
		T = T - aF
		goto aC
	}
	z = base.B2i32(uint32(aE) <= uint32(aD))
j:
	bY = z | 256
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(bY)
i:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	aq = base.B2i32(at == 0)
	goto k
ao:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if bR == 0 {
		goto i
	}
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(bS)
	goto i
ap:
	x = q
	goto aq
ar:
	y = O
	goto as
at:
	z = int32(uint32(i-ax) >> 31)
	goto j
au:
	Q = x + 8
	goto av
aw:
	az = Q
	goto ax
ay:
	R = y + 8
	goto az
aA:
	aA = R
	goto aB
aD:
	z = 0
	goto j
Y:
	if uint64(w) < 18446743528248705024 {
		goto aE
	}
	g = base.F64_convert_i32_s(A)
aF:
	if base.F64_ne(g, g) != 0 {
		goto aG
	}
	B = base.I32_wrap_i64(f)
	ar = base.I64_reinterpret_f64(g)
	if 9218868437227405312 <= uint64(ar&9223372036854775807) {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if d == 0 {
		goto aH
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(B)))
	C = b4 & 8
	bM = float64(0)
	if base.B2i32(base.B2i32(C != 0) != base.F64_lt(g, bM))|base.F64_eq(g, bM) != 0 {
		goto e
	}
	aG = base.I32_wrap_i64(int64(uint64(ar)>>52)) & 2047
	if uint32(aG) <= 1022 {
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(d) < 3 {
		goto aI
	}
	U = b5
aJ:
	if U != 0 {
		goto aK
	}
	r = 4
aL:
	aH = d - 1
	aI = *(*int32)(unsafe.Add(a, uint32(r+aH<<2)))
	l = base.I32_clz(aI)
	V = d<<5 - l
	aJ = (aG - 1022) & 65535
	if V < aJ {
		goto aM
	}
	if uint32(aJ) < uint32(V) {
		goto e
	}
	aL = 32
	bG = base.I64_extend_i32_u(aI) << (uint(base.I64_extend_i32_u(l+aL)) % 64)
	aM = 0
	aN = aL - l
	if uint32(V) <= uint32(aN) {
		X = aM
		s = aH
		L = bG
		goto o
	}
	if d == 1 {
		goto aN
	}
	aO = 2
	W = d - aO
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(r+W<<(uint(aO)%32)))))
	bH = cy<<(uint(base.I64_extend_i32_u(l))%64) | bG
	aP = 0
	if base.B2i32(W == aP)|base.B2i32(l == aP) != 0 {
		X = aM
		s = W
		L = bH
		goto o
	}
	aQ = d - 3
	aR = *(*int32)(unsafe.Add(a, uint32(r+aQ<<2)))
	X = base.B2i32(aR<<(uint(l)%32) != 0)
	s = aQ
	L = int64(uint64(base.I64_extend_i32_u(aR))>>(uint(base.I64_extend_i32_u(aN))%64)) | bH
o:
	bI = ar<<11 | int64(-9223372036854775807-1)
	if uint64(L) < uint64(bI) {
		goto aO
	}
	if X|base.B2i32(uint64(bI) < uint64(L)) != 0 {
		goto e
	}
	aT = 1
	Y = s<<2 + r - 4
	aU = s + aT
aP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aV = aU - 1
	if aV == 0 {
		goto aQ
	}
	if base.B2i32(uint32(s-aT) < uint32(d)) == 0 {
		goto aR
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b6 == 0 {
		Y = Y - 4
		aU = aV
		goto aP
	}
e:
	if C != 0 {
		goto aS
	}
	aX = 1
aT:
	n = aX
c:
	b7 = int32(uint32(n&128)>>7) | 256
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(b7)
	goto a
aE:
	g = base.F64_reinterpret_i64(w)
	goto aF
aG:
	b3 = 0
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(b3)
	goto a
n:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aU
	}
	aW = 1
aV:
	n = aW
	goto c
aH:
	if base.F64_eq(g, float64(0)) == 0 {
		goto n
	}
	n = 0
	goto c
aI:
	U = B + 8
	goto aJ
aK:
	r = U
	goto aL
aM:
	if C != 0 {
		goto aW
	}
	aK = -1
aX:
	n = aK
	goto c
aW:
	aK = 1
	goto aX
aR:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	if C != 0 {
		goto aY
	}
	aS = -1
aZ:
	n = aS
	goto c
aY:
	aS = 1
	goto aZ
aQ:
	n = 0
	goto c
aU:
	aW = -1
	goto aV
aS:
	aX = -1
	goto aT
Z:
	D = A
	goto aa
ab:
	E = Z
	goto ac
ad:
	F = int32(uint32(j-a1) >> 31)
	goto h
ae:
	ab = D + 8
	goto af
ag:
	a3 = ab
	goto ah
ai:
	ac = E + 8
	goto aj
ak:
	a4 = ac
	goto al
an:
	F = 0
	goto h
q:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if cg == 0 {
		goto f
	}
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(ch)
	goto f
r:
	G = ag
	goto s
t:
	H = t
	goto u
v:
	I = int32(uint32(k-be) >> 31)
	goto g
w:
	ah = G + 8
	goto x
y:
	bg = ah
	goto z
A:
	ai = H + 8
	goto B
C:
	bh = ai
	goto D
F:
	I = 0
	goto g
H:
	h = base.F64_reinterpret_i64(f)
	goto I
J:
	cs = 0
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(cs)
	goto a
l:
	if base.F64_gt(h, float64(0)) != 0 {
		goto a0
	}
	bD = 1
a1:
	p = bD
	goto b
K:
	if base.F64_eq(h, float64(0)) == 0 {
		goto l
	}
	p = 0
	goto b
L:
	al = J + 8
	goto M
N:
	u = al
	goto O
P:
	if K != 0 {
		goto a2
	}
	br = -1
a3:
	p = br
	goto b
a2:
	br = 1
	goto a3
U:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if K != 0 {
		goto a4
	}
	bz = -1
a5:
	p = bz
	goto b
a4:
	bz = 1
	goto a5
T:
	p = 0
	goto b
a0:
	bD = -1
	goto a1
V:
	bE = -1
	goto W
}
func Fn5666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, aV, ah, ai, z, aW, aX int64
	var A, aj, aY, o, B, aZ, a0, a1, C, a2, a3, a4, a5, f, ak, al int32
	var a6, a7, a8, a9, g, am, ba, h, an, bb, ao, ap, aq, p, D, bc int32
	var E, F, ar, bd, i, as, be, j, at, bf, l, c, e, k, au, G int32
	var bg, H, av, n, aw, q, I, r, J, K, ax, ay, bh, az, aA, aB int32
	var aC, L, aD, N, O, aE, aF, aG, P, aH, Q, R, s, t, u, S int32
	var aI, aJ, aK, bi, aL, T, aM, aN, aO, U, V, W, X, Y, v, w int32
	var aP, aQ, aR, Z, aa, ab, ac, ad, x, y, aS, aT, aU, ae, af, ag int32
	_ = bb
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	switch l1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2, 3, 4, 7:
		goto h
	case 5, 6:
		goto i
	case 8:
		goto j
	default:
	case 10, 11:
		goto k
	case 12, 13:
		goto l
	case 14:
		goto m
	case 15:
		goto n
	case 16:
		goto o
	}
p:
	m.StepsLeft = b
	return l0
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if l&16 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == e {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l&7 == 0 {
		goto q
	}
	av = l & 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+42)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l&2 == 0 {
		goto r
	}
	aH = l & 8
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if av != 0 {
		goto s
	}
	if aH != 0 {
		goto t
	}
	ac = c
	ad = k + c<<2
	x = Q
	y = n
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 3 < uint32(aS) {
		goto a
	}
	if aS&1 != 0 {
		goto v
	}
	if uint32(ac) < uint32(q) {
		ae = x
		af = y
		goto c
	}
	aU = x + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aU
	ae = aU
	af = y
c:
	ag = ac + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ag
	if ag != e {
		ac = ag
		ad = ad + 4
		x = ae
		y = af
		goto u
	}
a:
	goto p
o:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2 + 8
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = -1
	at = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(at)
	bf = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	goto b
n:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2 + 24
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = -1
	as = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(as)
	be = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	goto b
m:
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2 + 32
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 21474836480
	ar = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(ar)
	bd = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bc
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	goto b
l:
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2 + 16
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = -1
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(D)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aW
	goto b
k:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2 + 8
	an = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	bb = base.B2i32(l1 != 11)
	if l1 != 11 {
		goto w
	}
	ao = 2
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ao
	if l1 != 11 {
		goto y
	}
	ap = 0
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ap
	if l1 != 11 {
		goto A
	}
	aq = 6
B:
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aq)
	goto b
g:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2 + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l3
	am = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(am)
	ba = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	goto b
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+12)))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+14)))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a4
	al = l2 + 24
	if a3&1 == ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = al
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934592
	a8 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(a8)
	a9 = 30
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(a9)
	goto b
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = C
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l3
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(C)
	a2 = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a0
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2 + 16
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 17196646400
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(B)
	aZ = 36
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	goto b
h:
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l3
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(aj)
	aY = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aV
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = al
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934592
	a6 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(a6)
	a7 = 23
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(a7)
	goto b
w:
	ao = -1
	goto x
y:
	ap = -1
	goto z
A:
	aq = 0
	goto B
q:
	au = c
	G = k + c<<2
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 3 < uint32(bg) {
		goto a
	}
	H = au + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = H
	if H != e {
		au = H
		G = G + 4
		goto D
	}
	goto a
r:
	if av != 0 {
		goto E
	}
	aD = c
	N = k + c<<2
	O = n
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 3 < uint32(aE) {
		goto a
	}
	if aE&1 != 0 {
		goto G
	}
	aG = O
H:
	P = aD + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
	if P != e {
		aD = P
		N = N + 4
		O = aG
		goto F
	}
	goto a
E:
	I = c
	r = k + c<<2
	J = n
	K = aw
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 3 < uint32(ax) {
		goto a
	}
	if uint32(I) < uint32(q) {
		goto J
	}
	az = K
	aA = ax
K:
	if aA&1 != 0 {
		goto L
	}
	aC = J
M:
	L = I + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = L
	if L != e {
		I = L
		r = r + 4
		J = aC
		K = az
		goto I
	}
	goto a
J:
	ay = K + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(ay)
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	az = ay
	aA = bh
	goto K
L:
	aB = J + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aB
	aC = aB
	goto M
G:
	aF = O + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aF
	aG = aF
	goto H
s:
	R = c
	s = k + c<<2
	t = Q
	u = n
	S = aw
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 3 < uint32(aI) {
		goto a
	}
	aJ = base.B2i32(uint32(q) <= uint32(R))
	if aJ == 0 {
		goto O
	}
	aL = S
	T = aI
P:
	if T&1 != 0 {
		goto Q
	}
	aN = 0
	if base.B2i32(aJ == aN)&(base.B2i32(aH == aN)|base.B2i32(uint32(T) < 4)) != 0 {
		U = t
		V = u
		goto d
	}
	aO = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aO
	U = aO
	V = u
d:
	W = R + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = W
	if W != e {
		R = W
		s = s + 4
		t = U
		u = V
		S = aL
		goto N
	}
	goto a
O:
	aK = S + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(aK)
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	aL = aK
	T = bi
	goto P
Q:
	aM = u + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aM
	U = t
	V = aM
	goto d
t:
	X = c
	Y = k + c<<2
	v = Q
	w = n
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 3 < uint32(aP) {
		goto a
	}
	if aP&1 != 0 {
		goto S
	}
	if uint32(X) < uint32(q) {
		Z = v
		aa = w
		goto e
	}
	aR = v + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aR
	Z = aR
	aa = w
e:
	ab = X + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ab
	if ab != e {
		X = ab
		Y = Y + 4
		v = Z
		w = aa
		goto R
	}
	goto a
S:
	aQ = w + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aQ
	Z = v
	aa = aQ
	goto e
v:
	aT = y + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aT
	ae = x
	af = aT
	goto c
}
func Fn5892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var an, b, D, E, ao, ap, F, aq, d, j, ar, G, u, z, H, v int32
	var I, as, J, at, K, au, av, L, aw, k, l, ax, N, ay, O, e int32
	var az, w, aA, aB, aC, aD, P, Q, f, n, aE, aF, R, aG, aH, aI int32
	var S, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var T, aY, aZ, o, a0, a1, g, p, a2, a3, U, a4, a5, a6, V, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, W int32
	var A, X, Y, x, bn, Z, bo, bp, bq, aa, ab, q, r, ac, ad, br int32
	var h, bs, bt, bu, ae, y, af, ag, B, bv, bw, ah, bx, by, bz, bA int32
	var ai, aj, ak, i, s, bB, bC, al, bD, bE, bF, am, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, C, bO, bP, t int32
	an = m.G0
	b = an - 32
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(E)+8)))
	if ao&18433 != 0 {
		goto k
	}
	d = E
	j = D
l:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = 48
	if ar&G == G {
		k = d
		l = j
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u == 0 {
		k = d
		l = j
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	H = int32(uint32(z)>>9) & 127
	if uint32(H) < 32 {
		k = d
		l = j
		goto a
	}
	if z&256|base.B2i32(100 <= uint32(H)) != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if z&8 != 0 {
		goto m
	}
	I = 76
n:
	as = *(*int32)(unsafe.Add(a, uint32(u+I)+4))
	if v != as&-8 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if J&256 != 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)+36))
	if J&8 != 0 {
		goto o
	}
	K = 76
p:
	au = *(*int32)(unsafe.Add(a, uint32(v+K)+4))
	if at == au&-8 {
		k = d
		l = j
		goto a
	}
g:
	m.StepsLeft = c - 1
	av = Fn5890(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if av == 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	k = aw
	l = L
a:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = 48
	if ay&O == O {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 44
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm & 15
	W = 0
	A = b + 24
	X = b + 12
	Y = b + 28
	x = *(*int32)(unsafe.Add(a, uint32(A)))
	if x != 0 {
		goto s
	}
	ab = -256
t:
	q = *(*int32)(unsafe.Add(a, uint32(Y)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r&1 == 0 {
		goto u
	}
v:
	h = q | 4
b:
	if l3&28 != 4 {
		goto w
	}
	y = h
x:
	if l3&1 != 0 {
		B = y
		goto h
	}
	af = y | 8192
	if l3&4 != 0 {
		goto y
	}
	ag = af
z:
	if l3&8 == 0 {
		B = ag
		goto h
	}
	B = af
h:
	*(*int32)(unsafe.Add(a, uint32(Y))) = B | l3<<3&16
	m.StepsLeft = c - 1
	bv = Fn5461(m, l0, A, X, l2, ab|l3&255)
	a = m.M
	c = m.StepsLeft
	if bv == 0 {
		C = W
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(ah)))
	by = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ai = 0
	m.StepsLeft = c - 1
	aj = Fn5880(m, l0, bx, int32(uint32(by)>>6)&31, A, bz, bA, ai)
	a = m.M
	c = m.StepsLeft
	if aj == ai {
		C = W
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(ak)))
	if i == 0 {
		goto c
	}
	s = i & -1048576
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	if bB == 0 {
		goto A
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i-8)))
	al = bC & -4
B:
	bD = *(*int32)(unsafe.Add(a, uint32(al)))
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bD)+8))))
	if bE == 0 {
		goto c
	}
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(bF)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)+32))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	if bG == 1 {
		goto C
	}
j:
	bL = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM<<2)+uint32(_consts[20])))
	m.StepsLeft = c - 1
	Fn3508(m, bL, i, bN)
	a = m.M
	c = m.StepsLeft
c:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ak))), uint32(aj))
	C = 1
i:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	t = C
d:
	m.G0 = b + 32
	m.StepsLeft = c
	return t
k:
	m.StepsLeft = c - 1
	ap = Fn6406(m, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	if ap != 0 {
		F = *(*int32)(unsafe.Add(a, uint32(l1)))
		aq = *(*int32)(unsafe.Add(a, uint32(F)))
		d = aq
		j = F
		goto l
	}
	t = 0
	goto d
m:
	I = 52
	goto n
o:
	K = 52
	goto p
q:
	t = 0
	goto d
r:
	m.StepsLeft = c - 1
	e = Fn3396(m, l0, 29)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	P = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(aD))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aA&1999 | 48
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	if f == P {
		goto e
	}
	n = f & -1048576
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if aE == 0 {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f-8)))
	R = aF & -4
F:
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)+8))))
	if aH == 0 {
		goto e
	}
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(aI)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if aJ == 1 {
		goto G
	}
H:
	aO = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP<<2)+uint32(_consts[20])))
	m.StepsLeft = c - 1
	Fn3508(m, aO, f, aQ)
	a = m.M
	c = m.StepsLeft
e:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Q))), uint32(e))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 44
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 16
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX & 15
	m.StepsLeft = c - 1
	T = Fn5468(m, l0, b+24, b+12, l2, l3, 16777215, b+28)
	a = m.M
	c = m.StepsLeft
	if T != 0 {
		goto I
	}
J:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	t = T
	goto d
D:
	t = 0
	goto d
E:
	R = n + 32
	goto F
G:
	aK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+68))
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM+172)))
	if aL != aN {
		goto e
	}
	goto H
I:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if g == 0 {
		goto f
	}
	p = g & -1048576
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a2 == 0 {
		goto K
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g-8)))
	U = a3 & -4
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(U)))
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4)+8))))
	if a5 == 0 {
		goto f
	}
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(a6)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)+32))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if a7 == 1 {
		goto M
	}
N:
	bc = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	be = *(*int32)(unsafe.Add(a, uint32(bd<<2)+uint32(_consts[20])))
	m.StepsLeft = c - 1
	Fn3508(m, bc, g, be)
	a = m.M
	c = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aY
	bf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bf&-16 | a1
	goto J
K:
	U = p + 32
	goto L
M:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+68))
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba+172)))
	if a9 != bb {
		goto f
	}
	goto N
s:
	bn = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = bn - 1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bo&8 != 0 {
		goto O
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x+Z<<2)+44))
	aa = bq
P:
	ab = aa & -256
	goto t
O:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(x+Z<<1)+36)))
	aa = bp
	goto P
u:
	ac = r & 6
	if ac != 0 {
		goto Q
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if br&2 == 0 {
		h = q
		goto b
	}
	goto v
Q:
	if ac != 4 {
		h = q
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r&-8)+4))
	if base.B2i32(9 < uint32(ad))|base.B2i32(int32(1)<<(uint(ad)%32)&769 == 0) != 0 {
		h = q
		goto b
	}
	h = q | 8
	goto b
w:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[18])))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+1476))
	if r == bu {
		goto R
	}
	ae = h | 512
S:
	y = ae
	goto x
R:
	ae = h
	goto S
y:
	ag = y
	goto z
A:
	al = s + 32
	goto B
C:
	bH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+68))
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+172)))
	if bI != bK {
		goto c
	}
	goto j
	goto j
}
func Fn6395(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aQ, r, U, V, aR, aS, s, Q, f, c, W, g, X, Y, Z int32
	var t, u, aa, ab, ac, ad, v, ae, af, p, w, h, d, ag, i, ah int32
	var ai, aj, x, y, ak, al, am, an, z, ao, ap, A, aT, B, aq, ar int32
	var aU, C, j, as, at, aV, D, au, av, aW, aX, aY, E, N, k, e int32
	var aw, l, ax, ay, az, F, G, aA, aB, aC, aD, H, aE, aF, aZ, a0 int32
	var aG, O, aH, P, aI, aJ, aK, n, aL, o, aM, a1, R, a2, a3, I int32
	var aN, a4, S, a5, a6, J, aO, a7, a8, T, a9, ba, K, aP, bb, L int32
	var bc, bd, be, bf int32
	switch (l1 - l0) >> 1 {
	case 0, 1:
		goto a
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	default:
	}
	aY = 4
	E = l0 + 2
	N = l0 + aY
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if 64512 < uint32(e) {
		aw = e
		goto f
	}
	if base.I32_extend16_s(e) < 0 {
		goto ab
	}
	aw = e | -32768
f:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if 64512 < uint32(k) {
		ax = k
		goto g
	}
	if base.I32_extend16_s(k) < 0 {
		ax = k ^ -1
		goto g
	}
	ax = k | -32768
g:
	if uint32(ax&65535) <= uint32(aw&65535) {
		goto ac
	}
	if 64512 < uint32(l) {
		aC = l
		goto h
	}
	if base.I32_extend16_s(l) < 0 {
		aC = l ^ -1
		goto h
	}
	aC = l | -32768
h:
	if 64512 < uint32(e) {
		aD = e
		goto i
	}
	if base.I32_extend16_s(e) < 0 {
		aD = e ^ -1
		goto i
	}
	aD = e | -32768
i:
	if uint32(aC&65535) < uint32(aD&65535) {
		goto ad
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(k)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if 64512 < uint32(H) {
		aE = H
		goto j
	}
	if base.I32_extend16_s(H) < 0 {
		goto ae
	}
	aE = H | -32768
j:
	if 64512 < uint32(k) {
		aF = k
		goto k
	}
	if base.I32_extend16_s(k) < 0 {
		aF = k ^ -1
		goto k
	}
	aF = k | -32768
k:
	if uint32(aF&65535) <= uint32(aE&65535) {
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(H)
af:
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(k)
c:
	aZ = l0 + 6
	if aZ == l1 {
		goto a
	}
	aG = N
	aH = aZ
	aI = aY
	aK = 0
	a0 = aG
	O = aH
	P = aI
	aJ = aK
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if 64512 < uint32(n) {
		aL = n
		goto l
	}
	if base.I32_extend16_s(n) < 0 {
		goto ah
	}
	aL = n | -32768
l:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	if 64512 < uint32(o&65535) {
		aM = o
		goto m
	}
	if base.I32_extend16_s(o) < 0 {
		goto ai
	}
	aM = o | -32768
m:
	a1 = 65535
	if uint32(aM&a1) <= uint32(aL&a1) {
		bd = aJ
		goto n
	}
	if 64513 <= uint32(n) {
		goto aj
	}
	if base.I32_extend16_s(n) < 0 {
		goto ak
	}
	T = P
	a9 = o
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = l0 + T
	*(*uint16)(unsafe.Add(a, uint32(ba+2))) = uint16(a9)
	if T == 0 {
		L = l0
		goto b
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(ba-2))))
	if 64512 < uint32(K) {
		aP = K
		goto o
	}
	if base.I32_extend16_s(K) < 0 {
		goto am
	}
	aP = K | -32768
o:
	bb = T - 2
	if uint32((n|-32768)&65535) < uint32(aP&65535) {
		T = bb
		a9 = K
		goto al
	}
	L = l0 + bb + 2
b:
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(n)
	bc = aJ + 1
	if bc != 8 {
		bd = bc
		goto n
	}
	m.StepsLeft = b
	return base.B2i32(O+2 == l1)
a:
	m.StepsLeft = b
	return 1
aa:
	aX = 2
	m.StepsLeft = b - 1
	Fn6394(m, l0, l0+aX, l0+4, l0+6, l1-aX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
Z:
	p = l0 + 2
	w = l0 + 4
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if 64512 < uint32(d) {
		ag = d
		goto p
	}
	if base.I32_extend16_s(d) < 0 {
		goto an
	}
	ag = d | -32768
p:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if 64512 < uint32(h) {
		ah = h
		goto q
	}
	if base.I32_extend16_s(h) < 0 {
		ah = h ^ -1
		goto q
	}
	ah = h | -32768
q:
	if uint32(ah&65535) <= uint32(ag&65535) {
		goto ao
	}
	if 64512 < uint32(i) {
		am = i
		goto r
	}
	if base.I32_extend16_s(i) < 0 {
		am = i ^ -1
		goto r
	}
	am = i | -32768
r:
	if 64512 < uint32(d) {
		an = d
		goto s
	}
	if base.I32_extend16_s(d) < 0 {
		an = d ^ -1
		goto s
	}
	an = d | -32768
s:
	if uint32(am&65535) < uint32(an&65535) {
		goto ap
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(h)
	z = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if 64512 < uint32(z) {
		ao = z
		goto t
	}
	if base.I32_extend16_s(z) < 0 {
		goto aq
	}
	ao = z | -32768
t:
	if 64512 < uint32(h) {
		ap = h
		goto u
	}
	if base.I32_extend16_s(h) < 0 {
		ap = h ^ -1
		goto u
	}
	ap = h | -32768
u:
	if uint32(ap&65535) <= uint32(ao&65535) {
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(z)
ar:
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(h)
d:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	aT = l1 - 2
	B = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if 64512 < uint32(B) {
		aq = B
		goto v
	}
	if base.I32_extend16_s(B) < 0 {
		goto as
	}
	aq = B | -32768
v:
	if 64512 < uint32(A) {
		ar = A
		goto w
	}
	if base.I32_extend16_s(A) < 0 {
		goto at
	}
	ar = A | -32768
w:
	aU = 65535
	if uint32(ar&aU) <= uint32(aq&aU) {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(B)
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(A)
	C = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if 64512 < uint32(j) {
		as = j
		goto x
	}
	if base.I32_extend16_s(j) < 0 {
		goto au
	}
	as = j | -32768
x:
	if 64512 < uint32(C) {
		at = C
		goto y
	}
	if base.I32_extend16_s(C) < 0 {
		goto av
	}
	at = C | -32768
y:
	aV = 65535
	if uint32(at&aV) <= uint32(as&aV) {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(C)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(j)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if 64512 < uint32(j) {
		au = j
		goto z
	}
	if base.I32_extend16_s(j) < 0 {
		au = j ^ -1
		goto z
	}
	au = j | -32768
z:
	if 64512 < uint32(D) {
		av = D
		goto A
	}
	if base.I32_extend16_s(D) < 0 {
		goto aw
	}
	av = D | -32768
A:
	aW = 65535
	if uint32(av&aW) <= uint32(au&aW) {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(j)
	m.StepsLeft = b
	return 1
Y:
	aS = 2
	s = l0 + aS
	Q = l1 - aS
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if 64512 < uint32(c) {
		W = c
		goto B
	}
	if base.I32_extend16_s(c) < 0 {
		goto ax
	}
	W = c | -32768
B:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if 64512 < uint32(f) {
		X = f
		goto C
	}
	if base.I32_extend16_s(f) < 0 {
		X = f ^ -1
		goto C
	}
	X = f | -32768
C:
	if uint32(X&65535) <= uint32(W&65535) {
		goto ay
	}
	if 64512 < uint32(g) {
		ac = g
		goto D
	}
	if base.I32_extend16_s(g) < 0 {
		ac = g ^ -1
		goto D
	}
	ac = g | -32768
D:
	if 64512 < uint32(c) {
		ad = c
		goto E
	}
	if base.I32_extend16_s(c) < 0 {
		ad = c ^ -1
		goto E
	}
	ad = c | -32768
E:
	if uint32(ac&65535) < uint32(ad&65535) {
		goto az
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(f)
	v = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if 64512 < uint32(v) {
		ae = v
		goto F
	}
	if base.I32_extend16_s(v) < 0 {
		goto aA
	}
	ae = v | -32768
F:
	if 64512 < uint32(f) {
		af = f
		goto G
	}
	if base.I32_extend16_s(f) < 0 {
		af = f ^ -1
		goto G
	}
	af = f | -32768
G:
	if uint32(af&65535) <= uint32(ae&65535) {
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(v)
aB:
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(f)
e:
	m.StepsLeft = b
	return 1
X:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	aQ = l1 - 2
	r = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if 64512 < uint32(r) {
		U = r
		goto H
	}
	if base.I32_extend16_s(r) < 0 {
		goto aC
	}
	U = r | -32768
H:
	if 64512 < uint32(q) {
		V = q
		goto I
	}
	if base.I32_extend16_s(q) < 0 {
		goto aD
	}
	V = q | -32768
I:
	aR = 65535
	if uint32(V&aR) <= uint32(U&aR) {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(r)
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(q)
	m.StepsLeft = b
	return 1
aC:
	U = r ^ -1
	goto H
aD:
	V = q ^ -1
	goto I
ax:
	W = c ^ -1
	goto B
ay:
	if 64512 < uint32(g) {
		Y = g
		goto J
	}
	if base.I32_extend16_s(g) < 0 {
		Y = g ^ -1
		goto J
	}
	Y = g | -32768
J:
	if 64512 < uint32(c) {
		Z = c
		goto K
	}
	if base.I32_extend16_s(c) < 0 {
		Z = c ^ -1
		goto K
	}
	Z = c | -32768
K:
	if uint32(Z&65535) <= uint32(Y&65535) {
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(c)
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if 64512 < uint32(u) {
		aa = u
		goto L
	}
	if base.I32_extend16_s(u) < 0 {
		goto aE
	}
	aa = u | -32768
L:
	if 64512 < uint32(t) {
		ab = t
		goto M
	}
	if base.I32_extend16_s(t) < 0 {
		ab = t ^ -1
		goto M
	}
	ab = t | -32768
M:
	if uint32(ab&65535) <= uint32(aa&65535) {
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(t)
	goto e
aE:
	aa = u ^ -1
	goto L
az:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(g)
	goto aB
aA:
	ae = v ^ -1
	goto F
an:
	ag = d ^ -1
	goto p
ao:
	if 64512 < uint32(i) {
		ai = i
		goto N
	}
	if base.I32_extend16_s(i) < 0 {
		ai = i ^ -1
		goto N
	}
	ai = i | -32768
N:
	if 64512 < uint32(d) {
		aj = d
		goto O
	}
	if base.I32_extend16_s(d) < 0 {
		aj = d ^ -1
		goto O
	}
	aj = d | -32768
O:
	if uint32(aj&65535) <= uint32(ai&65535) {
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(d)
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if 64512 < uint32(y) {
		ak = y
		goto P
	}
	if base.I32_extend16_s(y) < 0 {
		goto aF
	}
	ak = y | -32768
P:
	if 64512 < uint32(x) {
		al = x
		goto Q
	}
	if base.I32_extend16_s(x) < 0 {
		al = x ^ -1
		goto Q
	}
	al = x | -32768
Q:
	if uint32(al&65535) <= uint32(ak&65535) {
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(y)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(x)
	goto d
aF:
	ak = y ^ -1
	goto P
ap:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(i)
	goto ar
aq:
	ao = z ^ -1
	goto t
as:
	aq = B ^ -1
	goto v
at:
	ar = A ^ -1
	goto w
au:
	as = j ^ -1
	goto x
av:
	at = C ^ -1
	goto y
aw:
	av = D ^ -1
	goto A
ab:
	aw = e ^ -1
	goto f
ac:
	if 64512 < uint32(l) {
		ay = l
		goto R
	}
	if base.I32_extend16_s(l) < 0 {
		ay = l ^ -1
		goto R
	}
	ay = l | -32768
R:
	if 64512 < uint32(e) {
		az = e
		goto S
	}
	if base.I32_extend16_s(e) < 0 {
		az = e ^ -1
		goto S
	}
	az = e | -32768
S:
	if uint32(az&65535) <= uint32(ay&65535) {
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(e)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if 64512 < uint32(G) {
		aA = G
		goto T
	}
	if base.I32_extend16_s(G) < 0 {
		goto aG
	}
	aA = G | -32768
T:
	if 64512 < uint32(F) {
		aB = F
		goto U
	}
	if base.I32_extend16_s(F) < 0 {
		aB = F ^ -1
		goto U
	}
	aB = F | -32768
U:
	if uint32(aB&65535) <= uint32(aA&65535) {
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(G)
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(F)
	goto c
aG:
	aA = G ^ -1
	goto T
ad:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(l)
	goto af
ae:
	aE = H ^ -1
	goto j
ah:
	aL = n ^ -1
	goto l
ai:
	aM = o ^ -1
	goto m
n:
	be = 2
	bf = O + be
	if bf != l1 {
		aG = O
		aH = bf
		aI = P + be
		aK = bd
		a0 = aG
		O = aH
		P = aI
		aJ = aK
		goto ag
	}
	goto a
aj:
	R = P
	a2 = o
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = l0 + R
	*(*uint16)(unsafe.Add(a, uint32(a3+2))) = uint16(a2)
	if R == 0 {
		L = l0
		goto b
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(a3-2))))
	if 64512 < uint32(I) {
		aN = I
		goto V
	}
	if base.I32_extend16_s(I) < 0 {
		goto aI
	}
	aN = I | -32768
V:
	a4 = R - 2
	if uint32(n) < uint32(aN&65535) {
		R = a4
		a2 = I
		goto aH
	}
	L = l0 + a4 + 2
	goto b
aI:
	aN = I ^ -1
	goto V
ak:
	S = P
	a5 = o
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = l0 + S
	*(*uint16)(unsafe.Add(a, uint32(a6+2))) = uint16(a5)
	if S == 0 {
		L = l0
		goto b
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(a6-2))))
	if 64512 < uint32(J) {
		aO = J
		goto W
	}
	if base.I32_extend16_s(J) < 0 {
		goto aK
	}
	aO = J | -32768
W:
	a7 = S - 2
	a8 = 65535
	if uint32((n^-1)&a8) < uint32(aO&a8) {
		S = a7
		a5 = J
		goto aJ
	}
	L = l0 + a7 + 2
	goto b
aK:
	aO = J ^ -1
	goto W
am:
	aP = K ^ -1
	goto o
}
func Fn6754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var W, b, d, j, X, s, Y, e, Z, t, aa, ab, ac, u, ad, ae int32
	var af, v, ag, ah, f, k, l, ai, w, aj, x, ak, y, z, al, A int32
	var am, n, an, o, ao, B, C, D, ap, E, aq, ar, as, F, p, at int32
	var au, av, G, aw, H, I, J, ax, ay, az, K, L, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, q, aL, aM, aN, N, O, P, Q, aO int32
	var aP, aQ, R, aR, aS, r, aT, aU, g, S, aV, T, aW, aX, aY, aZ int32
	var U, a0, a1, h, a2, a3, i, a4, a5 int32
	var a6, a7, V, a8 int64
	W = m.G0
	b = W - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	e = *(*int32)(unsafe.Add(a, uint32(Y)))
	if base.B2i32(e == 25515568)|base.B2i32(e == 25515592) != 0 {
		f = d
		k = e
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if Z&48 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if ag != 0 {
		f = d
		k = e
		goto a
	}
d:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ah)
	i = 1
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	m.G0 = b + 80
	m.StepsLeft = c
	return i
a:
	l = b + 44
	if k == 25455664 {
		goto j
	}
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	if a7<<32 != -498216206336 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	F = b + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -523986010112
	p = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[18])))
	av = *(*int32)(unsafe.Add(a, uint32(au)+1480))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(f) | -498216206336
	G = 48
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + G
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + G
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	H = b + 76
	I = b + 56
	J = b + 24
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	K = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if K != 0 {
		goto l
	}
m:
	m.StepsLeft = c - 1
	aA = Fn6978(m, l0, l, I, H, J)
	a = m.M
	c = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	if aA != 0 {
		goto e
	}
	h = 0
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	i = h
	goto b
i:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+132))
	m.StepsLeft = c - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, t, d)
	a = m.M
	c = m.StepsLeft
	if ac == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	f = u
	k = af
	goto a
j:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	w = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = w
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	x = base.B2i32(uint32(aj) <= uint32(w))
	if x == 0 {
		goto n
	}
o:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if y != 0 {
		goto p
	}
q:
	n = 1
f:
	if x == 0 {
		goto r
	}
s:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1304)))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+1304)) = uint8(B)
	C = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 135, C, B)
	a = m.M
	c = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(D < 2)|base.B2i32(D == 3) == 0 {
		goto t
	}
u:
	*(*uint8)(unsafe.Add(a, uint32(o)+1304)) = uint8(ao)
	E = C
v:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aq - 1
	i = E
	goto b
g:
	a6 = *(*int64)(unsafe.Add(a, uint32(f+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+44)) = uint32(a6)
	m.StepsLeft = c - 1
	ap = Fn5160(m, l0, l, l2, l3)
	a = m.M
	c = m.StepsLeft
	E = ap
	goto v
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(ak) < uint32(b) {
		goto g
	}
	goto o
p:
	z = 2
	al = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	A = *(*int32)(unsafe.Add(a, uint32(al)+568))
	if A == 0 {
		n = z
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(y)+296))
	if am != A {
		n = z
		goto f
	}
	goto q
r:
	an = *(*int32)(unsafe.Add(a, uint32(l0+92+n<<2)))
	if uint32(an) < uint32(b) {
		goto g
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto u
k:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ar)
	i = 1
	goto b
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if V&-4294967296 != -498216206336 {
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = b + 68
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*uint32)(unsafe.Add(a, uint32(b)+76)) = uint32(V)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	P = b + 56
	Q = O
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if aO != 0 {
		goto y
	}
	R = Q
z:
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	r = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if r != 1 {
		goto A
	}
	m.StepsLeft = c - 1
	aT = Fn5002(m, l0, P, P)
	a = m.M
	c = m.StepsLeft
	if aT == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = aU
B:
	S = 0
	if g == S {
		T = S
		goto C
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g != aV {
		Q = g
		goto x
	}
	T = 1
C:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(T)
	U = 1
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	h = U
	goto c
E:
	m.StepsLeft = c - 1
	aF = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l, I, H, J)
	a = m.M
	c = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aF != 0 {
		goto e
	}
	h = 0
	goto c
l:
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if L != 0 {
		goto E
	}
	goto m
w:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+44)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8 | -498216206336
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	m.StepsLeft = c - 1
	q = Fn6416(m, l0, -1, b+56, 25355324)
	a = m.M
	c = m.StepsLeft
	if q != 0 {
		goto F
	}
G:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	h = 0
	goto c
F:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	m.StepsLeft = c - 1
	Fn11038(m, l0, 95, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, q)
	a = m.M
	c = m.StepsLeft
	goto G
h:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	U = 0
	goto D
y:
	m.StepsLeft = c - 1
	aP = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if aP == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	R = aQ
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	g = r
	goto B
}
func Fn6881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, X, b, Y, o, Z, aa, ab, ac, d, ad, e, ae, af, k, i int32
	var ag, ah, p, ai, aj, u, ak, v, l, w, al, am, an, x, ao, ap int32
	var y, q, r, aq, ar, z, as, A, at, au, B, s, av, aw, C, ax int32
	var ay, az, aA, aB, aC, D, aD, E, F, aE, aF, aG, aH, G, H, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, I, aU, J, aV, aW int32
	var aX, aY, K, L, N, aZ, a0, a1, O, P, a2, a3, a4, f, Q, a5 int32
	var n, a6, a7, a8, R, a9, ba, bb, bc, S, bd, g, be, bf, bg, bh int32
	var bi, bj, h, bk, bl int32
	var T, bm, bn, U, bo, V, W, t int64
	j = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	o = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[18])))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+236))
	d = b + 40
	ad = m.G0
	e = ad - 16
	m.G0 = e
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(j)
	m.StepsLeft = c - 1
	ae = Fn6859(m, l0, Z, ac, e+12, e)
	a = m.M
	c = m.StepsLeft
	if ae == j {
		l = j
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if af == 0 {
		goto h
	}
	T = *(*int64)(unsafe.Add(a, uint32(e)))
	k = base.I32_wrap_i64(T)
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch base.I32_wrap_i64(int64(uint64(T)>>32))&255 - 3 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	if k&24 != 0 {
		l = j
		goto e
	}
	p = int32(uint32(k) >> 8)
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	u = int32(uint32(aj)>>6) & 31
	if uint32(p) < uint32(u) {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	v = ak + (p-u)<<3
l:
	bn = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bn
f:
	l = 1
e:
	m.G0 = e + 16
	if l != 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[18])))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = 48
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + D
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo | -498216206336
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + D
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	E = b + 76
	F = b + 56
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	G = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	if G != 0 {
		goto n
	}
o:
	m.StepsLeft = c - 1
	aI = Fn6978(m, l0, l1, F, E, d)
	a = m.M
	c = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aI != 0 {
		goto a
	}
	h = 0
c:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	m.G0 = b + 80
	m.StepsLeft = c
	return h
a:
	V = *(*int64)(unsafe.Add(a, uint32(b)+40))
	W = V & -4294967296
	if W != -498216206336 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + 12
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	I = base.I32_wrap_i64(V)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = -523986010112
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	J = 48
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + J
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + J
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[19])))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY | 4
	K = b + 28
	L = b + 56
	N = b + 76
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	O = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if O != 0 {
		goto q
	}
r:
	m.StepsLeft = c - 1
	a2 = Fn6978(m, l0, N, d, K, L)
	a = m.M
	c = m.StepsLeft
	if a2 != 0 {
		goto g
	}
	g = 0
b:
	be = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	h = g
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(d))) = -523986010112
	goto f
j:
	m.StepsLeft = c - 1
	ah = Fn6155(m, i, k, d)
	a = m.M
	c = m.StepsLeft
	l = ah
	goto e
i:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bm = *(*int64)(unsafe.Add(a, uint32(ag+k<<3)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bm
	goto f
k:
	v = i + p<<3 + 16
	goto l
m:
	U = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if U&-4294967296 != -498216206336 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w != base.I32_wrap_i64(U) {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[19])))
	an = *(*int32)(unsafe.Add(a, uint32(am)+20))
	x = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(x)
	m.StepsLeft = c - 1
	ao = Fn6859(m, l0, w, an|4, b+68, b+48)
	a = m.M
	c = m.StepsLeft
	if ao == x {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if ap != 1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if y&8 == 0 {
		goto a
	}
	q = int32(uint32(y) >> 8)
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	z = int32(uint32(ar)>>6) & 31
	if uint32(q) < uint32(z) {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)+8))
	au = *(*int32)(unsafe.Add(a, uint32(at+(q-z)<<3)))
	B = *(*int32)(unsafe.Add(a, uint32(au)))
	if B == 0 {
		goto a
	}
	s = B
t:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	C = *(*int32)(unsafe.Add(a, uint32(aw)))
	if base.B2i32(C != 25515568)&base.B2i32(C != 25515592) != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	ax = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l0, s)
	a = m.M
	c = m.StepsLeft
	if ax == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = ay
	goto c
s:
	as = *(*int32)(unsafe.Add(a, uint32(r+q<<3+16)))
	A = *(*int32)(unsafe.Add(a, uint32(as)))
	if A != 0 {
		s = A
		goto t
	}
	goto a
u:
	m.StepsLeft = c - 1
	aN = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, F, E, d)
	a = m.M
	c = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if aN != 0 {
		goto a
	}
	h = 0
	goto c
n:
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if H != 0 {
		goto u
	}
	goto o
p:
	if W != -523986010112 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 8394900
		m.StepsLeft = c - 1
		Fn11038(m, l0, 55, b, 1)
		a = m.M
		c = m.StepsLeft
		h = 0
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = aS
	goto c
g:
	t = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if t&-17179869184 == -532575944704 {
		goto v
	}
	if t&-4294967296 != -498216206336 {
		goto d
	}
	f = base.I32_wrap_i64(t)
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	n = *(*int32)(unsafe.Add(a, uint32(a5)))
	if base.B2i32(n != 25515568)&base.B2i32(n != 25515592) == 0 {
		goto w
	}
	if n == 25455664 {
		goto x
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if a8&48 == 0 {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if S == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(S)+32))
	if bd != 0 {
		g = f
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8453498
	m.StepsLeft = c - 1
	Fn11038(m, l0, 14, b+16, 1)
	a = m.M
	c = m.StepsLeft
	g = 0
	goto b
z:
	m.StepsLeft = c - 1
	a3 = m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, N, d, K, L)
	a = m.M
	c = m.StepsLeft
	if a3 != 0 {
		goto g
	}
	g = 0
	goto b
q:
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P != 0 {
		goto z
	}
	goto r
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = a4
	goto b
w:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+17))))
	if a6&1 == 0 {
		goto d
	}
	g = f
	goto b
x:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+24))))
	if a7&1 == 0 {
		goto d
	}
	g = f
	goto b
y:
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+136))
	m.StepsLeft = c - 1
	bb = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, R, f)
	a = m.M
	c = m.StepsLeft
	if bb == 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = bc
	goto b
}
func Fn7103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cu, c, cv, C, aV, cw, D, aW, aX, af, k, aY, cx, cy, e int32
	var aZ, cz, a0, cA, ag, t, E, ah, cB, cC, cD, cE, a1, a2, a3, a4 int32
	var ai, a5, a6, cF, F, cG, cH, G, a7, cI, a8, H, a9, cJ, ba, aj int32
	var l, bb, cK, cL, f, bc, cM, bd, cN, ak, u, I, al, cO, cP, cQ int32
	var cR, be, bf, bg, bh, am, bi, bj, cS, J, cT, cU, K, bk, cV, bl int32
	var L, bm, cW, bn, an, n, bo, cX, cY, g, bp, cZ, bq, c0, ao, v int32
	var N, ap, c1, c2, c3, c4, br, bs, bt, bu, aq, bv, bw, c5, O, c6 int32
	var c7, P, bx, c8, by, Q, bz, c9, bA, ar, R, as, at, da, db, dc int32
	var bB, au, bC, bD, dd, o, w, av, bE, bF, de, x, aw, y, bG, bH int32
	var df, ax, S, dg, ay, bI, dh, az, bJ, bK, di, dj, h, bL, dk, T int32
	var bM, dl, bN, dm, bO, U, bP, dn, bQ, do, bR, V, bS, dp, bT, dq int32
	var bU, i, bV, bW, aA, aB, bX, bY, aC, aD, aE, aF, aG, W, bZ, b0 int32
	var aH, aI, b1, z, dr, ds, b2, aJ, b3, X, d, dt, j, du, aK, b4 int32
	var dv, aL, p, aM, Y, b5, aN, A, aO, b6, aP, b7, dw, aQ, b8, aR int32
	var q, b9, dx, ca, Z, cb, dy, cc, aa, cd, dz, ce, dA, B, ab, cf int32
	var dB, cg, r, ac, ch, dC, ci, ad, ae, cj, dD, ck int32
	var cl, cm, cn, co, cp, cq, cr, aS, dE, dF, dG, aT, cs, ct, aU int64
	_, _, _, _, _, _, _, _, _ = cz, cH, cM, cU, cZ, c7, da, db, dc
	s = 0
	cu = m.G0
	c = cu - 112
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	m.StepsLeft = b - 1
	cv = Fn7411(m, l0, l0+l1, c+40)
	a = m.M
	b = m.StepsLeft
	if cv == s {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aV = base.B2i32(uint32(C) <= uint32(l1))
	if aV == 0 {
		goto w
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(cw) <= uint32(l1) {
		goto x
	}
	if aV == 0 {
		goto a
	}
	cm = base.I64_extend_i32_u(C) | base.I64_extend_i32_u(l1)<<32
	D = l1
y:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = D
	if uint32(l1) < uint32(D) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = l1
	aW = D
	aX = C
z:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = af
	k = c + 88
	aY = c + 84
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	cy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cx == cy {
		goto A
	}
	m.StepsLeft = b - 1
	e = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto B
	}
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = cn
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cn
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aZ
	cz = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(aZ)))
	a0 = e + 4
	cA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	t = cA - ag
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(t) <= uint32(E) {
		goto C
	}
	ah = t - E
	cB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(cB-E) < uint32(ah) {
		goto D
	}
	a2 = t
	a3 = E
	a4 = ag
E:
	ai = a2
	a5 = a4
	a6 = a3 + ah
F:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a6
	if ai != 0 {
		goto G
	}
H:
	F = 1
	cG = 0
	cH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = e
	if G == cG {
		H = F
		goto c
	}
	a7 = 1
	cI = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(G))), base.Ui32(a7)))
	if cI != a7 {
		H = F
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if a8 != 1 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	H = F
c:
	a9 = 1
	cJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(a9)))
	if cJ == a9 {
		goto K
	}
L:
	aj = H
i:
	if aj == 0 {
		ad = s
		goto d
	}
	l = c + 96
	bb = c + 80
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	cL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cK == cL {
		goto M
	}
	m.StepsLeft = b - 1
	f = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto N
	}
	co = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = co
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = co
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bc
	cM = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(bc)))
	bd = f + 4
	cN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	u = cN - ak
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(u) <= uint32(I) {
		goto O
	}
	al = u - I
	cO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(cO-I) < uint32(al) {
		goto P
	}
	bf = u
	bg = I
	bh = ak
Q:
	am = bf
	bi = bh
	bj = bg + al
R:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bj
	if am != 0 {
		goto S
	}
T:
	J = 1
	cT = 0
	cU = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = f
	if K == cT {
		L = J
		goto e
	}
	bk = 1
	cV = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(K))), base.Ui32(bk)))
	if cV != bk {
		L = J
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if bl != 1 {
		goto U
	}
V:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	L = J
e:
	bm = 1
	cW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(bm)))
	if cW == bm {
		goto W
	}
X:
	an = L
j:
	if an == 0 {
		r = s
		goto f
	}
	n = c + 104
	bo = c + 76
	cX = *(*int32)(unsafe.Add(a, uint32(n)))
	cY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cX == cY {
		goto Y
	}
	m.StepsLeft = b - 1
	g = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto Z
	}
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = cp
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cp
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bp
	cZ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(bp)))
	bq = g + 4
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	v = c0 - ao
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(v) <= uint32(N) {
		goto aa
	}
	ap = v - N
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(c1-N) < uint32(ap) {
		goto ab
	}
	bs = v
	bt = N
	bu = ao
ac:
	aq = bs
	bv = bu
	bw = bt + ap
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bw
	if aq != 0 {
		goto ae
	}
af:
	O = 1
	c6 = 0
	c7 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = g
	if P == c6 {
		Q = O
		goto g
	}
	bx = 1
	c8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(P))), base.Ui32(bx)))
	if c8 != bx {
		Q = O
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if by != 1 {
		goto ag
	}
ah:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	Q = O
g:
	bz = 1
	c9 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(bz)))
	if c9 == bz {
		goto ai
	}
aj:
	ar = Q
k:
	R = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ar != 0 {
		goto ak
	}
	B = R
	ab = s
al:
	if B == 0 {
		r = ab
		goto f
	}
	cf = 1
	dB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(B))), base.Ui32(cf)))
	if dB != cf {
		r = ab
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if cg != 1 {
		goto am
	}
an:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	r = ab
f:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if ac == 0 {
		ad = r
		goto d
	}
	ch = 1
	dC = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ac))), base.Ui32(ch)))
	if dC != ch {
		ad = r
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ci != 1 {
		goto ao
	}
ap:
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = r
d:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if ae == 0 {
		goto l
	}
	cj = 1
	dD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ae))), base.Ui32(cj)))
	if dD != cj {
		goto l
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if ck != 1 {
		goto aq
	}
ar:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = c + 112
	m.StepsLeft = b
	return ad
a:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8620411
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8595337
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8595337
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	aW = l1
	aX = l1
	goto z
x:
	cl = *(*int64)(unsafe.Add(a, uint32(c)+40))
	cm = cl
	D = base.I32_wrap_i64(int64(uint64(cl) >> 32))
	goto y
A:
	aj = 1
	goto i
B:
	aj = 0
	goto i
C:
	ai = t
	a5 = ag
	a6 = t
	goto F
D:
	m.StepsLeft = b - 1
	cC = Fn2408(m, a0, ah)
	a = m.M
	b = m.StepsLeft
	if cC != 0 {
		cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
		cE = *(*int32)(unsafe.Add(a, uint32(k)+4))
		a1 = *(*int32)(unsafe.Add(a, uint32(k)))
		a2 = cE - a1
		a3 = cD
		a4 = a1
		goto E
	}
	H = 0
	goto c
G:
	cF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	base.MemoryCopy(m, cF, l0+a5, ai)
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	ba = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ba != 1 {
		goto at
	}
au:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto L
at:
	m.StepsLeft = b - 1
	Fn1062(m, ba)
	a = m.M
	b = m.StepsLeft
	goto au
M:
	an = 1
	goto j
N:
	an = 0
	goto j
O:
	am = u
	bi = ak
	bj = u
	goto R
P:
	m.StepsLeft = b - 1
	cP = Fn2408(m, bd, al)
	a = m.M
	b = m.StepsLeft
	if cP != 0 {
		cQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
		cR = *(*int32)(unsafe.Add(a, uint32(l)+4))
		be = *(*int32)(unsafe.Add(a, uint32(l)))
		bf = cR - be
		bg = cQ
		bh = be
		goto Q
	}
	L = 0
	goto e
S:
	cS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	base.MemoryCopy(m, cS, l0+bi, am)
	goto T
U:
	m.StepsLeft = b - 1
	Fn1062(m, bl)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	bn = *(*int32)(unsafe.Add(a, uint32(bd)))
	if bn != 1 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto X
av:
	m.StepsLeft = b - 1
	Fn1062(m, bn)
	a = m.M
	b = m.StepsLeft
	goto aw
Y:
	ar = 1
	goto k
Z:
	ar = 0
	goto k
aa:
	aq = v
	bv = ao
	bw = v
	goto ad
ab:
	m.StepsLeft = b - 1
	c2 = Fn2408(m, bq, ap)
	a = m.M
	b = m.StepsLeft
	if c2 != 0 {
		c3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
		c4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
		br = *(*int32)(unsafe.Add(a, uint32(n)))
		bs = c4 - br
		bt = c3
		bu = br
		goto ac
	}
	Q = 0
	goto g
ae:
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	base.MemoryCopy(m, c5, l0+bv, aq)
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1062(m, by)
	a = m.M
	b = m.StepsLeft
	goto ah
ai:
	bA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if bA != 1 {
		goto ax
	}
ay:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto aj
ax:
	m.StepsLeft = b - 1
	Fn1062(m, bA)
	a = m.M
	b = m.StepsLeft
	goto ay
ak:
	as = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if as != 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = at
	if at != 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = R
	if R != 0 {
		goto aD
	}
aE:
	bB = 1
	au = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if au != 0 {
		goto aF
	}
	o = 0
	w = bB
aG:
	av = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if av != 0 {
		goto aH
	}
	x = s
	aw = bB
aI:
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if y == 0 {
		goto aJ
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if bG != 0 {
		goto aK
	}
	bH = 1
aL:
	df = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ax = bH
	S = df
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	dg = Fn7411(m, w, o+w, c)
	a = m.M
	b = m.StepsLeft
	if dg == 0 {
		goto aN
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = base.B2i32(uint32(ay) <= uint32(l1))
	if bI == 0 {
		goto as
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(dh) <= uint32(l1) {
		goto aO
	}
	if bI == 0 {
		goto a
	}
	cr = base.I64_extend_i32_u(ay) | base.I64_extend_i32_u(l1)<<32
	az = l1
aP:
	if uint32(l1) < uint32(az) {
		goto a
	}
	bJ = az
	bK = ay
	aS = cr
aQ:
	if aX != bK {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if di != base.I32_wrap_i64(aS) {
		goto h
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if base.B2i32(dj != base.I32_wrap_i64(int64(uint64(aS)>>32)))|base.B2i32(bJ != aW) != 0 {
		goto h
	}
	h = c + 40
	bL = 0
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = dk
	if T == bL {
		goto m
	}
	bM = 1
	dl = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(T))), base.Ui32(bM)))
	if dl != bM {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if bN != 1 {
		goto aR
	}
aS:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
m:
	dm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bO
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dm
	if U == bO {
		goto n
	}
	bP = 1
	dn = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(U))), base.Ui32(bP)))
	if dn != bP {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if bQ != 1 {
		goto aT
	}
aU:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
n:
	do = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bR
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = do
	if V == bR {
		goto o
	}
	bS = 1
	dp = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(V))), base.Ui32(bS)))
	if dp != bS {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if bT != 1 {
		goto aV
	}
aW:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
o:
	dE = *(*int64)(unsafe.Add(a, uint32(h)+28))
	*(*int64)(unsafe.Add(a, uint32(l2)+28)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(h)+20))
	*(*int64)(unsafe.Add(a, uint32(l2)+20)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(h)+12))
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = dG
	dq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aR = 1
	q = dq
p:
	if q == 0 {
		goto q
	}
	b9 = 1
	dx = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(q))), base.Ui32(b9)))
	if dx != b9 {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ca != 1 {
		goto aX
	}
aY:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
q:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if Z == 0 {
		goto r
	}
	cb = 1
	dy = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Z))), base.Ui32(cb)))
	if dy != cb {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if cc != 1 {
		goto aZ
	}
a0:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
r:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aa == 0 {
		goto s
	}
	cd = 1
	dz = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aa))), base.Ui32(cd)))
	if dz != cd {
		goto s
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ce != 1 {
		goto a1
	}
a2:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
s:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+76))
	B = dA
	ab = aR
	goto al
az:
	da = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(as))), base.Ui32(int32(1))))
	goto aA
aB:
	db = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(at))), base.Ui32(int32(1))))
	goto aC
aD:
	dc = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(R))), base.Ui32(int32(1))))
	goto aE
aF:
	bC = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bC != 0 {
		goto a3
	}
	bD = 1
a4:
	dd = *(*int32)(unsafe.Add(a, uint32(au)+8))
	o = dd
	w = bD
	goto aG
a3:
	bD = bC
	goto a4
aH:
	bE = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bE != 0 {
		goto a5
	}
	bF = 1
a6:
	de = *(*int32)(unsafe.Add(a, uint32(av)+8))
	x = de
	aw = bF
	goto aI
a5:
	bF = bE
	goto a6
aJ:
	ax = 1
	S = 0
	goto aM
aK:
	bH = bG
	goto aL
aN:
	bJ = l1
	bK = l1
	aS = base.I64_extend_i32_u(l1) * 4294967297
	goto aQ
aO:
	cq = *(*int64)(unsafe.Add(a, uint32(c)))
	cr = cq
	az = base.I32_wrap_i64(int64(uint64(cq) >> 32))
	goto aP
h:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bU
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 1
	if l1 != 0 {
		goto a7
	}
	b2 = bU
	aJ = 1
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b2
	if o != 0 {
		goto a9
	}
ba:
	b3 = o + aJ
	if x != 0 {
		goto bb
	}
bc:
	if S != 0 {
		goto bd
	}
be:
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dt = m.G0
	j = dt - 16
	m.G0 = j
	aT = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(c))) = aT
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	m.StepsLeft = b - 1
	du = Fn7411(m, X, X+d, j+8)
	a = m.M
	b = m.StepsLeft
	if du == 0 {
		goto bf
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b4 = base.B2i32(uint32(aK) <= uint32(d))
	if b4 == 0 {
		goto bg
	}
	dv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(dv) <= uint32(d) {
		goto bh
	}
	if b4 == 0 {
		goto bi
	}
	ct = base.I64_extend_i32_u(aK) | base.I64_extend_i32_u(d)<<32
	aL = d
bj:
	if uint32(d) < uint32(aL) {
		goto bk
	}
	p = aL
	aM = aK
	aU = ct
bl:
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if X != 0 {
		goto bm
	}
	Y = 1
bn:
	if aM != 0 {
		goto bo
	}
	b5 = 1
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b5
	aN = base.I32_wrap_i64(int64(uint64(aU) >> 32))
	if uint32(d) < uint32(aN) {
		goto bq
	}
	A = base.I32_wrap_i64(aU)
	if uint32(d) < uint32(A) {
		goto br
	}
	if A != aN {
		goto bs
	}
	aO = 0
bt:
	if aO != 0 {
		goto bu
	}
	b6 = 1
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN - A
	if uint32(d) < uint32(p) {
		goto bw
	}
	if d != p {
		goto bx
	}
	aP = 0
by:
	if aP != 0 {
		goto bz
	}
	b7 = 1
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d - p
	m.G0 = j + 16
	m.StepsLeft = b - 1
	dw = Fn7101(m, c, l2)
	a = m.M
	b = m.StepsLeft
	aQ = dw
bB:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b8 == 1 {
		aR = aQ
		q = y
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, b8)
	a = m.M
	b = m.StepsLeft
	aR = aQ
	q = y
	goto p
aR:
	m.StepsLeft = b - 1
	Fn1062(m, bN)
	a = m.M
	b = m.StepsLeft
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn1062(m, bQ)
	a = m.M
	b = m.StepsLeft
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
	goto aW
a7:
	i = c + 28
	bV = 1
	if l1 != bV {
		goto bC
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if aC == 1 {
		aH = bV
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aD == 0 {
		goto bD
	}
	if 1073741823 < uint32(aD) {
		goto bE
	}
	aE = 1
	aF = aD << (uint(aE) % 32)
	aG = aC
	W = aF | base.B2i32(aF != aE<<(uint(0-base.I32_clz(aF-aE))%32))
u:
	m.StepsLeft = b - 1
	bZ = Fn1064(m, aG, W)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	b0 = 1
bG:
	z = b0
b:
	if z == 0 {
		aQ = 0
		goto bB
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b2 = dr + l1
	aJ = ds
	goto a8
t:
	m.StepsLeft = b - 1
	aI = Fn1061(m, aH)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		goto bH
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if b1 != 0 {
		goto bI
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	z = 1
	goto b
bC:
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aA = bW + l1
	if base.B2i32(uint32(aA) < uint32(bW))|base.B2i32(1073741823 < uint32(aA)) != 0 {
		b0 = 0
		goto bG
	}
	aB = 1
	bX = aB << (uint(0-base.I32_clz(aA-aB)) % 32)
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if bY != aB {
		aG = bY
		W = bX
		goto u
	}
	aH = bX
	goto t
bD:
	aG = aC
	W = 1
	goto u
bE:
	z = 0
	goto b
bF:
	z = 0
	goto b
bH:
	z = 0
	goto b
bI:
	base.MemoryCopy(m, aI, int32(1), b1)
	goto bJ
a9:
	base.MemoryCopy(m, aJ, w, o)
	goto ba
bb:
	base.MemoryCopy(m, b3, aw, x)
	goto bc
bd:
	base.MemoryCopy(m, b3+x, ax, S)
	goto be
bK:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8618601
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
br:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8618601
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8618923
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8620411
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8620411
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8595337
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	p = d
	aM = d
	aU = base.I64_extend_i32_u(d) * 4294967297
	goto bl
bh:
	cs = *(*int64)(unsafe.Add(a, uint32(j)+8))
	ct = cs
	aL = base.I32_wrap_i64(int64(uint64(cs) >> 32))
	goto bj
bm:
	Y = X
	goto bn
bo:
	b5 = Y
	goto bp
bs:
	if uint32(d) <= uint32(A) {
		goto bL
	}
	aO = A + Y
	goto bt
bu:
	b6 = aO
	goto bv
bx:
	if uint32(d) <= uint32(p) {
		goto bK
	}
	aP = p + Y
	goto by
bz:
	b7 = aP
	goto bA
aX:
	m.StepsLeft = b - 1
	Fn1062(m, ca)
	a = m.M
	b = m.StepsLeft
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn1062(m, cc)
	a = m.M
	b = m.StepsLeft
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn1062(m, ce)
	a = m.M
	b = m.StepsLeft
	goto a2
am:
	m.StepsLeft = b - 1
	Fn1062(m, cg)
	a = m.M
	b = m.StepsLeft
	goto an
ao:
	m.StepsLeft = b - 1
	Fn1062(m, ci)
	a = m.M
	b = m.StepsLeft
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1062(m, ck)
	a = m.M
	b = m.StepsLeft
	goto ar
}
func Fn7410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, r, u, f, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, v, aa, bR, l, aC, z, bS, aD, bT, bU, bV int32
	var bW, bX, bY, aE, aF, bZ, b0, A, aG, b1, b2, b3, aH, b4, B, aI int32
	var aJ, ab, s, b5, aK, b6, b7, b8, b9, ca, aL, C, aM, cb, cc, cd int32
	var aN, ce, aO, t, cf, aP, cg, ch, ci, cj, ck, aQ, D, aR, cl, cm int32
	var cn, aS, co, aT, aU, aV, E, aW, cp, cq, cr, aX, cs, F, aY, ct int32
	var cu, cv, aZ, cw, G, a0, cx, cy, cz, a1, cA, a2, cB, ac, cC, H int32
	var I, J, a3, K, a4, cD, cE, cF, a5, cG, cH, cI, h, w, cJ, g int32
	var a6, ad, cK, cL, L, a7, a8, a9, x, ae, ba, af, cM, cN, N, bb int32
	var bc, bd, e, O, be, cO, cP, cQ, bf, cR, ag, j, cS, n, bg, P int32
	var cT, bh, cU, cV, cW, cX, cY, cZ, bi, bj, c0, c1, Q, bk, c2, c3 int32
	var c4, bl, c5, R, bm, c6, o, bn, S, c7, bo, c8, c9, da, db, dc int32
	var dd, bp, bq, de, df, T, br, dg, dh, di, bs, dj, U, bt, dk, p int32
	var bu, V, dl, bv, dm, dn, do, dp, dq, dr, bw, bx, ds, dt, W, by int32
	var du, dv, dw, bz, dx, X, bA, bB, dy, ah, dz, d, bC, dA, Y, dB int32
	var bD, dC, ai, bE, bF, dD, q, bG, dE, i, y, Z, bH, bI, dF, bJ int64
	var bK, dG, aj, bL, bM, dH, ak, bN, bO, dI, al, bP, bQ int64
	k = m.G0
	c = k + -64
	m.G0 = c
	if l1 != 0 {
		goto w
	}
	bD = 254
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bD
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bD
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 510
	v = 0
	aa = k + -8
	bR = m.G0
	l = bR - 32
	m.G0 = l
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if aC != 0 {
		goto x
	}
r:
	aI = 0
	m.StepsLeft = b - 1
	Fn10874(m, aI, aI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bC = 0
	dA = m.G0
	Y = dA - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(Y))) = bC
	m.StepsLeft = b - 1
	dB = Fn10873(m, 8584077, Y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = dB
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return d
s:
	if a3 != 1 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 510
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = k + -24
	cJ = m.G0
	g = cJ - 32
	m.G0 = g
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if a6 == ad {
		goto z
	}
	x = 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ba = ad + x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ba
	Z = base.I64_extend_i32_u(ae)
	switch ae - 99 {
	case 0, 1:
		goto A
	default:
	case 6, 17:
		goto B
	case 7, 8, 9, 10, 11, 14, 15, 16:
		goto C
	case 12, 13:
		goto D
	case 25, 26, 27, 28:
		goto E
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 8508164
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cN + ba - cM
	N = 0
	m.StepsLeft = b - 1
	bb = Fn5132(m, 8452102, g+16)
	a = m.M
	b = m.StepsLeft
	if bb == N {
		e = N
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb
	if bd == 0 {
		e = N
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
	e = N
b:
	m.G0 = g + 32
	if e == 0 {
		goto F
	}
	bK = 254
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bK
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bK
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 510
	ag = 0
	j = k + -8
	cS = m.G0
	n = cS - 32
	m.G0 = n
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if bg != 0 {
		goto G
	}
t:
	bm = 0
	m.StepsLeft = b - 1
	Fn10874(m, bm, bm)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a3 = int32(int64(I<<(uint(H)%32)) | int64(J))
	goto s
f:
	*(*int64)(unsafe.Add(a, uint32(l2))) = y
	a2 = 1
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = cB + a2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ac
	if ac != 0 {
		goto H
	}
	goto c
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if a0 != 0 {
		goto I
	}
	cx = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(G)))
	a1 = cx + cy - cz
J:
	m.StepsLeft = b - 1
	cA = Fn7050(m, G, a1, 8488674)
	a = m.M
	b = m.StepsLeft
	d = cA
	goto a
w:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if u == f {
		goto d
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	an = f + 1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = an
	ao = am & 255
	if 0 <= am {
		goto K
	}
	if u == an {
		goto d
	}
	ap = ao & 127
	aq = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	ar = f + 2
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ar
	as = aq & 255
	if 0 <= aq {
		goto L
	}
	if u == ar {
		goto d
	}
	at = as<<7&16256 | ap
	au = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	av = f + 3
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = av
	aw = au & 255
	if 0 <= au {
		goto M
	}
	if u == av {
		goto d
	}
	ax = aw<<14&2080768 | at
	ay = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	az = f + 4
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = az
	aA = ay & 255
	if 0 <= ay {
		goto N
	}
	if u == az {
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = f + 5
	if 15 < uint32(aB) {
		goto d
	}
	a3 = aA<<21&266338304 | aB<<28 | ax
	goto s
K:
	H = 0
	I = ao
	J = 0
	goto e
L:
	H = 7
	I = as
	J = ap
	goto e
M:
	H = 14
	I = aw
	J = at
	goto e
N:
	H = 21
	I = aA
	J = ax
	goto e
O:
	if B == 0 {
		d = v
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if aJ == 0 {
		goto c
	}
	ab = l0 + 16
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	aK = b5 + aJ<<4
	b6 = *(*int32)(unsafe.Add(a, uint32(aK-8)))
	if s == b6 {
		goto P
	}
	if s == 0 {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dD = *(*int64)(unsafe.Add(a, uint32(ca+s<<3-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s - 1
	q = dD
p:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if aO == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	aP = cf + aO<<4
	cg = *(*int32)(unsafe.Add(a, uint32(aP-8)))
	if t == cg {
		goto Q
	}
	if t == 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dE = *(*int64)(unsafe.Add(a, uint32(ck+t<<3-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t - 1
	i = dE
q:
	if q&510 != 256 {
		goto R
	}
	if i&510 == 256 {
		y = i
		goto f
	}
	aU = base.I32_wrap_i64(i)
	if base.B2i32(uint32(aU&510) < 238)|base.B2i32(aU&504 != 248) != 0 {
		goto g
	}
	y = i
	goto f
h:
	m.G0 = l + 32
	goto O
i:
	ai = *(*int64)(unsafe.Add(a, uint32(aa)))
	if ai&510 == 256 {
		B = 1
		goto h
	}
	bE = *(*int64)(unsafe.Add(a, uint32(k+-32)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aG == 0 {
		goto S
	}
	aH = aG
T:
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bE
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l))) = bE
	m.StepsLeft = b - 1
	b4 = Fn7388(m, A, b0, aH, l+8, l)
	a = m.M
	b = m.StepsLeft
	B = b4
	goto h
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	aD = bS + aC<<4
	bT = *(*int32)(unsafe.Add(a, uint32(aD-8)))
	if z == bT {
		goto U
	}
	if z == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dC = *(*int64)(unsafe.Add(a, uint32(bY+z<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = dC
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aE == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aE - 1
	goto i
V:
	if z != 0 {
		goto W
	}
	aF = 8485692
X:
	m.StepsLeft = b - 1
	bZ = Fn7124(m, l0, aF)
	a = m.M
	b = m.StepsLeft
	if bZ != 0 {
		goto i
	}
	B = 0
	goto h
U:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aD-4))))
	if bU != 1 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(aa))) = 256
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bW+1) <= uint32(bV) {
		goto i
	}
	m.StepsLeft = b - 1
	bX = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if bX != 0 {
		goto i
	}
	B = 0
	goto h
W:
	aF = 8484990
	goto X
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	aH = b1 + b2 - b3
	goto T
Y:
	if s != 0 {
		goto Z
	}
	aL = 8485692
aa:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aM != 0 {
		goto ab
	}
	cb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(C)))
	aN = cb + cc - cd
ac:
	m.StepsLeft = b - 1
	ce = Fn7050(m, C, aN, aL)
	a = m.M
	b = m.StepsLeft
	if ce == 0 {
		d = v
		goto a
	}
	q = 510
	goto p
P:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aK-4))))
	if b7 != 1 {
		goto Y
	}
	bF = 256
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(s+1) <= uint32(b8) {
		q = bF
		goto p
	}
	m.StepsLeft = b - 1
	b9 = Fn11044(m, ab, 1, 64)
	a = m.M
	b = m.StepsLeft
	if b9 != 0 {
		q = bF
		goto p
	}
	d = v
	goto a
Z:
	aL = 8484990
	goto aa
ab:
	aN = aM
	goto ac
ad:
	if t != 0 {
		goto ae
	}
	aQ = 8485692
af:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aR != 0 {
		goto ag
	}
	cl = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(D)))
	aS = cl + cm - cn
ah:
	m.StepsLeft = b - 1
	co = Fn7050(m, D, aS, aQ)
	a = m.M
	b = m.StepsLeft
	if co == 0 {
		d = v
		goto a
	}
	i = 510
	goto q
Q:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aP-4))))
	if ch != 1 {
		goto ad
	}
	bG = 256
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(t+1) <= uint32(ci) {
		i = bG
		goto q
	}
	m.StepsLeft = b - 1
	cj = Fn11044(m, ab, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		i = bG
		goto q
	}
	d = v
	goto a
ae:
	aQ = 8484990
	goto af
ag:
	aS = aR
	goto ah
ai:
	if i == q {
		y = q
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aY != 0 {
		goto aj
	}
	ct = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	aZ = ct + cu - cv
ak:
	m.StepsLeft = b - 1
	cw = Fn7050(m, F, aZ, 8490706)
	a = m.M
	b = m.StepsLeft
	d = cw
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aW != 0 {
		goto al
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(E)))
	aX = cp + cq - cr
am:
	m.StepsLeft = b - 1
	cs = Fn7050(m, E, aX, 8425484)
	a = m.M
	b = m.StepsLeft
	d = cs
	goto a
an:
	aV = base.I32_wrap_i64(i)
	if uint32(aV&510) < 238 {
		goto g
	}
	if aV&504 == 248 {
		goto ai
	}
	goto g
R:
	aT = base.I32_wrap_i64(q)
	if base.B2i32(uint32(aT&510) < 238)|base.B2i32(aT&504 != 248) != 0 {
		goto g
	}
	if i&510 != 256 {
		goto an
	}
	y = q
	goto f
al:
	aX = aW
	goto am
aj:
	aZ = aY
	goto ak
I:
	a1 = a0
	goto J
H:
	cC = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(cC+ac<<3-8))) = y
	d = a2
	goto a
y:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if a4 != 0 {
		goto ao
	}
	cD = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(K)))
	a5 = cD + cE - cF
ap:
	m.StepsLeft = b - 1
	cG = Fn7050(m, K, a5, 8433677)
	a = m.M
	b = m.StepsLeft
	d = cG
	goto a
ao:
	a5 = a4
	goto ap
z:
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	cL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8518957
	*(*int32)(unsafe.Add(a, uint32(g))) = cL + a6 - cK
	L = 0
	m.StepsLeft = b - 1
	a7 = Fn5132(m, 8452102, g)
	a = m.M
	b = m.StepsLeft
	if a7 == L {
		e = L
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7
	if a9 == 0 {
		e = L
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, a9)
	a = m.M
	b = m.StepsLeft
	e = L
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(w))) = Z << 1
	e = x
	goto b
C:
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(w))) = Z<<(uint(bJ)%64) | bJ
	e = x
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 510
	m.StepsLeft = b - 1
	af = Fn7080(m, h, cI, base.B2i32(ae == 99), g+24)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		e = af
		goto b
	}
	dF = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(w))) = dF
	e = af
	goto b
B:
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(w))) = Z<<(uint(bI)%64) | bI
	e = x
	goto b
D:
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(w))) = Z<<(uint(bH)%64) | bH
	e = x
	goto b
F:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if be != 0 {
		goto aq
	}
	cO = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(O)))
	bf = cO + cP - cQ
ar:
	m.StepsLeft = b - 1
	cR = Fn7050(m, O, bf, 8425453)
	a = m.M
	b = m.StepsLeft
	d = cR
	goto a
aq:
	bf = be
	goto ar
as:
	if R == 0 {
		d = ag
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bM
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bM
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 510
	c6 = m.G0
	o = c6 - 32
	m.G0 = o
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if bn != 0 {
		goto at
	}
u:
	bt = 0
	m.StepsLeft = b - 1
	Fn10874(m, bt, bt)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = n + 32
	goto as
k:
	aj = *(*int64)(unsafe.Add(a, uint32(j)))
	if aj&510 == 256 {
		R = 1
		goto j
	}
	bL = *(*int64)(unsafe.Add(a, uint32(k+-40)))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if bk == 0 {
		goto au
	}
	bl = bk
av:
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bL
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(n))) = bL
	m.StepsLeft = b - 1
	c5 = Fn7388(m, Q, c1, bl, n+8, n)
	a = m.M
	b = m.StepsLeft
	R = c5
	goto j
G:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	bh = cT + bg<<4
	cU = *(*int32)(unsafe.Add(a, uint32(bh-8)))
	if P == cU {
		goto aw
	}
	if P == 0 {
		goto t
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dG = *(*int64)(unsafe.Add(a, uint32(cZ+P<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(j))) = dG
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bi == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bi - 1
	goto k
ax:
	if P != 0 {
		goto ay
	}
	bj = 8485692
az:
	m.StepsLeft = b - 1
	c0 = Fn7124(m, l0, bj)
	a = m.M
	b = m.StepsLeft
	if c0 != 0 {
		goto k
	}
	R = 0
	goto j
aw:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bh-4))))
	if cV != 1 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 256
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(cX+1) <= uint32(cW) {
		goto k
	}
	m.StepsLeft = b - 1
	cY = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if cY != 0 {
		goto k
	}
	R = 0
	goto j
ay:
	bj = 8484990
	goto az
au:
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	bl = c2 + c3 - c4
	goto av
aA:
	if U == 0 {
		d = ag
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bO
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 510
	dk = m.G0
	p = dk - 32
	m.G0 = p
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if bu != 0 {
		goto aB
	}
v:
	bA = 0
	m.StepsLeft = b - 1
	Fn10874(m, bA, bA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = o + 32
	goto aA
m:
	ak = *(*int64)(unsafe.Add(a, uint32(j)))
	if ak&510 == 256 {
		U = 1
		goto l
	}
	bN = *(*int64)(unsafe.Add(a, uint32(k+-48)))
	df = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if br == 0 {
		goto aC
	}
	bs = br
aD:
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bN
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(o))) = bN
	m.StepsLeft = b - 1
	dj = Fn7388(m, T, df, bs, o+8, o)
	a = m.M
	b = m.StepsLeft
	U = dj
	goto l
at:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	bo = c7 + bn<<4
	c8 = *(*int32)(unsafe.Add(a, uint32(bo-8)))
	if S == c8 {
		goto aE
	}
	if S == 0 {
		goto u
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dH = *(*int64)(unsafe.Add(a, uint32(dd+S<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(j))) = dH
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bp == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bp - 1
	goto m
aF:
	if S != 0 {
		goto aG
	}
	bq = 8485692
aH:
	m.StepsLeft = b - 1
	de = Fn7124(m, l0, bq)
	a = m.M
	b = m.StepsLeft
	if de != 0 {
		goto m
	}
	U = 0
	goto l
aE:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bo-4))))
	if c9 != 1 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 256
	da = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(db+1) <= uint32(da) {
		goto m
	}
	m.StepsLeft = b - 1
	dc = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if dc != 0 {
		goto m
	}
	U = 0
	goto l
aG:
	bq = 8484990
	goto aH
aC:
	dg = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(T)+8))
	di = *(*int32)(unsafe.Add(a, uint32(T)))
	bs = dg + dh - di
	goto aD
aI:
	if X == 0 {
		d = ag
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bQ
	bB = 1
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = dy + bB
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah
	if ah == 0 {
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(dz+ah<<3-8))) = bQ
	d = bB
	goto a
n:
	m.G0 = p + 32
	goto aI
o:
	al = *(*int64)(unsafe.Add(a, uint32(j)))
	if al&510 == 256 {
		X = 1
		goto n
	}
	bP = *(*int64)(unsafe.Add(a, uint32(k+-56)))
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if by == 0 {
		goto aJ
	}
	bz = by
aK:
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bP
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = al
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(p))) = bP
	m.StepsLeft = b - 1
	dx = Fn7388(m, W, dt, bz, p+8, p)
	a = m.M
	b = m.StepsLeft
	X = dx
	goto n
aB:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	bv = dl + bu<<4
	dm = *(*int32)(unsafe.Add(a, uint32(bv-8)))
	if V == dm {
		goto aL
	}
	if V == 0 {
		goto v
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dI = *(*int64)(unsafe.Add(a, uint32(dr+V<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(j))) = dI
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bw == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bw - 1
	goto o
aM:
	if V != 0 {
		goto aN
	}
	bx = 8485692
aO:
	m.StepsLeft = b - 1
	ds = Fn7124(m, l0, bx)
	a = m.M
	b = m.StepsLeft
	if ds != 0 {
		goto o
	}
	X = 0
	goto n
aL:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bv-4))))
	if dn != 1 {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 256
	do = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(dp+1) <= uint32(do) {
		goto o
	}
	m.StepsLeft = b - 1
	dq = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if dq != 0 {
		goto o
	}
	X = 0
	goto n
aN:
	bx = 8484990
	goto aO
aJ:
	du = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(W)))
	bz = du + dv - dw
	goto aK
}
func Fn7542(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c7, c, c8, c9, da, ba, t, bb, bc, bd, ai, be, u, db, bf int32
	var bg, dc, dd, de, bh, bi, aj, j, bj, bk, ak, bl, bm, bn, bo, bp int32
	var df, bq, br, dg, bs, dh, al, am, d, di, dj, dk, bt, dl, v, w int32
	var an, bu, ao, dm, x, ap, y, aq, dn, z, bv, do, bw, dp, ar, A int32
	var bx, B, C, by, bz, as, dq, D, bA, dr, bB, ds, at, au, dt, E int32
	var F, bC, bD, bE, du, bF, av, aw, k, dv, bG, ax, dw, bH, bI, bJ int32
	var ay, l, bK, bL, az, bM, bN, bO, bP, bQ, dx, bR, bS, dy, bT, dz int32
	var aA, aB, dA, dB, dC, bU, dD, G, H, aC, bV, aD, dE, I, aE, J int32
	var aF, dF, K, bW, dG, bX, dH, aG, L, bY, N, O, bZ, b0, aH, dI int32
	var P, b1, dJ, b2, dK, aI, aJ, dL, Q, R, b3, b4, b5, dM, b6, aK int32
	var aL, n, dN, b7, aM, dO, b8, b9, ca, cb, dP, dQ, dR, cc, dS, S int32
	var T, aN, cd, aO, dT, U, aP, V, aQ, dU, W, ce, dV, cf, dW, aR int32
	var X, cg, Y, Z, ch, ci, aS, dX, aa, cj, dY, ck, dZ, aT, aU, d0 int32
	var ab, ac, cl, cm, cn, d1, co, aV, aW, o, d2, cp, aX, d3, cq, ad int32
	var h, cr, cs, aY, ct, cu, cv, cw, cx, d4, cy, cz, d5, cA, d6, aZ int32
	var a0, d7, d8, d9, p, cB, ea, eb, ec, cC, a1, ed, cD, ee, cE, cF int32
	var cG, ae, ef, cH, eg, cI, cJ, af, q, cK, r, ag, eh, a2, ei, ej int32
	var ek, el, em, en, eo, ep, eq, er, e, cL, i, cM, es, et, cN, a3 int32
	var a4, a5, cO, eu, ev, ew, ex, ey, ez, eA, cP, eB, s, cQ, eC, eD int32
	var eE, cR, a6, eF, cS, eG, cT, cU, cV, eH, cW, eI, g, eJ, eK, cX int32
	var a7, eL, eM, cY, eN, ah, eO int32
	var eP, a8, cZ, c0, c1, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int64
	var e1, e2, c2, c3, c4, c5, a9, c6, e3 int64
	f = 0
	c7 = m.G0
	c = c7 - 208
	m.G0 = c
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eP = *(*int64)(unsafe.Add(a, uint32(c8-8)))
	*(*uint32)(unsafe.Add(a, uint32(c)+204)) = uint32(eP)
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = l0 + 12
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 196
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = c9
	m.StepsLeft = b - 1
	da = Fn7544(m, l0, c+204)
	a = m.M
	b = m.StepsLeft
	if da == f {
		a7 = f
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+204))
	a8 = *(*int64)(unsafe.Add(a, uint32(ba+32)))
	if a8&-4294967296 == -523986010112 {
		goto A
	}
	t = base.I32_wrap_i64(a8)
	if t&64 != 0 {
		goto B
	}
	bb = 8509385
C:
	bc = t & 3
	bd = bb
	ai = int32(uint32(t&128) >> 7)
	be = base.I32_wrap_i64(int64(uint64(a8&256) >> 8))
	u = int32(uint32(t)>>2) & 15
D:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25362088
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 | bf
	bg = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = db
	cZ = *(*int64)(unsafe.Add(a, uint32(ba+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bf
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[18])))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+1028))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = de
	c0 = -489626271744
	if cZ&-4294967296 == -523986010112 {
		goto E
	}
	c1 = cZ&4294967295 | c0
F:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = c1
	bh = 2
	bi = bc << (uint(bh) % 32)
	aj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[36])))
	j = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[37])))
	if uint32(j) <= uint32(bh) {
		goto G
	}
	if uint32(j) < 1073741823 {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = df + bq
	br = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, br)
	a = m.M
	b = m.StepsLeft
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dg - bq
	am = br
H:
	if am == 0 {
		g = f
		goto a
	}
	d = c + 40
	di = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[18])))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+1740))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bt == dl {
		goto I
	}
	bG = bt
J:
	ax = bG + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ax
	if ax == 0 {
		goto j
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bH = dw + ax<<4
	*(*int32)(unsafe.Add(a, uint32(bH-8))) = dk
	*(*int64)(unsafe.Add(a, uint32(bH-16))) = base.I64_extend_i32_u(am) | -489626271744
	if 10 <= uint32(u) {
		goto K
	}
	bI = 2
	bJ = u << (uint(bI) % 32)
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[40])))
	l = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[41])))
	if uint32(l) <= uint32(bI) {
		goto L
	}
	if uint32(l) < 1073741823 {
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dx + bR
	bS = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, bS)
	a = m.M
	b = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dy - bR
	aB = bS
M:
	if aB == 0 {
		g = f
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[18])))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+1888))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bU == dD {
		goto N
	}
	b7 = bU
O:
	aM = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aM
	if aM == 0 {
		goto j
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b8 = 4
	b9 = dO + aM<<(uint(b8)%32)
	*(*int32)(unsafe.Add(a, uint32(b9-8))) = dC
	*(*int64)(unsafe.Add(a, uint32(b9-16))) = base.I64_extend_i32_u(aB) | -489626271744
	ca = 0
	m.StepsLeft = b - 1
	cb = Fn5977(m, l0, bd, b8, ca)
	a = m.M
	b = m.StepsLeft
	if cb == ca {
		g = f
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[18])))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+540))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cc == dS {
		goto P
	}
	cp = cc
Q:
	aX = cp + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aX
	if aX == 0 {
		goto j
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cq = d3 + aX<<4
	*(*int32)(unsafe.Add(a, uint32(cq-8))) = dR
	*(*int64)(unsafe.Add(a, uint32(cq-16))) = base.I64_extend_i32_u(cb) | -489626271744
	if u == 0 {
		goto R
	}
S:
	if be != 0 {
		goto T
	}
U:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cV
	eH = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(eH)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	cW = Fn5438(m, l0, d, c)
	a = m.M
	b = m.StepsLeft
	if cW == cV {
		g = f
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(eI-16))) = base.I64_extend_i32_u(cW) | -498216206336
	g = 1
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25362088
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eK
	cX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cX == bg {
		a7 = g
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, cX)
	a = m.M
	b = m.StepsLeft
	a7 = g
r:
	eL = *(*int32)(unsafe.Add(a, uint32(c)+196))
	eM = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM
	m.G0 = c + 208
	m.StepsLeft = b
	return a7
j:
	cY = 0
	eN = m.G0
	ah = eN - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(ah))) = cY
	m.StepsLeft = b - 1
	eO = Fn10873(m, 8584077, ah)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[16])) = eO
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8599615
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bc = 2
	bd = 8519371
	ai = 1
	be = f
	u = 0
	goto D
B:
	bb = 8519371
	goto C
E:
	c1 = c0
	goto F
k:
	am = al
	goto H
b:
	m.StepsLeft = b - 1
	dh = Fn5977(m, l0, aj, j, 0)
	a = m.M
	b = m.StepsLeft
	al = dh
	goto k
V:
	bs = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[38])))
	if bs != 0 {
		al = bs
		goto k
	}
	goto b
G:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j == 0 {
		goto V
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[39])))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if j == 1 {
		goto W
	}
	if base.I32_extend8_s(ak) < 0 {
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[42]))))
	if bl == 255 {
		goto b
	}
	bm = int32(*(*int8)(unsafe.Add(a, uint32(aj)+1)))
	if bm < 0 {
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[42]))))
	if bn == 255 {
		goto b
	}
	bo = bk + bl<<8 + bn<<2
X:
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp == 0 {
		goto b
	}
	al = bp
	goto k
W:
	bo = bk + ak<<2 + 16384
	goto X
I:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v == c+64 {
		goto Y
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w == 0 {
		goto Z
	}
	if uint32(w) <= 67108863 {
		goto aa
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao&1 != 0 {
		goto ab
	}
	dm = 1
	*(*uint8)(unsafe.Add(a, uint32(ao)+74)) = uint8(dm)
	k = 0
g:
	if k == 0 {
		g = f
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bG = dv
	goto J
l:
	ap = x << 4
	m.StepsLeft = b - 1
	y = Fn1061(m, ap)
	a = m.M
	b = m.StepsLeft
	if c+64 == v {
		goto ac
	}
	if y == 0 {
		goto ad
	}
	at = v
	au = y
ae:
	dt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dt == 0 {
		goto af
	}
	E = au
	F = at
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(E))) = eT
	bC = 16
	bD = F + bC
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	du = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bD) < uint32(bE+du<<4) {
		E = E + bC
		F = bD
		goto ag
	}
	bF = bE
ah:
	m.StepsLeft = b - 1
	Fn1062(m, bF)
	a = m.M
	b = m.StepsLeft
	av = au
s:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = av
	aw = 1
t:
	k = aw
	goto g
Y:
	x = 16
	goto l
Z:
	x = 1
	goto l
aa:
	an = 1
	bu = w << 5
	x = w<<(uint(an)%32) | base.B2i32(15 < uint32(an<<(uint(0-base.I32_clz(bu-an))%32)-bu))
	goto l
ab:
	m.StepsLeft = b - 1
	Fn6732(m, ao&-2)
	a = m.M
	b = m.StepsLeft
	k = 0
	goto g
ac:
	if y == 0 {
		goto ai
	}
	ar = v
	A = y
aj:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bx == 0 {
		av = A
		goto s
	}
	B = A
	C = ar
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(B))) = eR
	by = 16
	bz = C + by
	if uint32(bz) < uint32(ar+bx<<4) {
		B = B + by
		C = bz
		goto ak
	}
	av = A
	goto s
ai:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq&1 == 0 {
		goto al
	}
	z = 0
	bv = aq & -2
	do = *(*int32)(unsafe.Add(a, uint32(bv)+112))
	m.StepsLeft = b - 1
	bw = Fn5610(m, do, z, ap, z, bv)
	a = m.M
	b = m.StepsLeft
	if bw == z {
		aw = z
		goto t
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = dp
	A = bw
	goto aj
al:
	dn = 1
	*(*uint8)(unsafe.Add(a, uint32(aq)+73)) = uint8(dn)
	k = 0
	goto g
ad:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as&1 == 0 {
		goto am
	}
	D = 0
	bA = as & -2
	dr = *(*int32)(unsafe.Add(a, uint32(bA)+112))
	m.StepsLeft = b - 1
	bB = Fn5610(m, dr, D, ap, D, bA)
	a = m.M
	b = m.StepsLeft
	if bB == D {
		aw = D
		goto t
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = ds
	au = bB
	goto ae
am:
	dq = 1
	*(*uint8)(unsafe.Add(a, uint32(as)+73)) = uint8(dq)
	k = 0
	goto g
af:
	bF = at
	goto ah
m:
	aB = aA
	goto M
c:
	m.StepsLeft = b - 1
	dz = Fn5977(m, l0, ay, l, 0)
	a = m.M
	b = m.StepsLeft
	aA = dz
	goto m
an:
	bT = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[38])))
	if bT != 0 {
		aA = bT
		goto m
	}
	goto c
L:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l == 0 {
		goto an
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[39])))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if l == 1 {
		goto ao
	}
	if base.I32_extend8_s(az) < 0 {
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[42]))))
	if bM == 255 {
		goto c
	}
	bN = int32(*(*int8)(unsafe.Add(a, uint32(ay)+1)))
	if bN < 0 {
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[42]))))
	if bO == 255 {
		goto c
	}
	bP = bL + bM<<8 + bO<<2
ap:
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bQ == 0 {
		goto c
	}
	aA = bQ
	goto m
ao:
	bP = bL + az<<2 + 16384
	goto ap
N:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G == c+64 {
		goto aq
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H == 0 {
		goto ar
	}
	if uint32(H) <= 67108863 {
		goto as
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if aD&1 != 0 {
		goto at
	}
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(aD)+74)) = uint8(dE)
	n = 0
h:
	if n == 0 {
		g = f
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b7 = dN
	goto O
n:
	aE = I << 4
	m.StepsLeft = b - 1
	J = Fn1061(m, aE)
	a = m.M
	b = m.StepsLeft
	if c+64 == G {
		goto au
	}
	if J == 0 {
		goto av
	}
	aI = G
	aJ = J
aw:
	dL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dL == 0 {
		goto ax
	}
	Q = aJ
	R = aI
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = eX
	b3 = 16
	b4 = R + b3
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(b4) < uint32(b5+dM<<4) {
		Q = Q + b3
		R = b4
		goto ay
	}
	b6 = b5
az:
	m.StepsLeft = b - 1
	Fn1062(m, b6)
	a = m.M
	b = m.StepsLeft
	aK = aJ
u:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aK
	aL = 1
v:
	n = aL
	goto h
aq:
	I = 16
	goto n
ar:
	I = 1
	goto n
as:
	aC = 1
	bV = H << 5
	I = H<<(uint(aC)%32) | base.B2i32(15 < uint32(aC<<(uint(0-base.I32_clz(bV-aC))%32)-bV))
	goto n
at:
	m.StepsLeft = b - 1
	Fn6732(m, aD&-2)
	a = m.M
	b = m.StepsLeft
	n = 0
	goto h
au:
	if J == 0 {
		goto aA
	}
	aG = G
	L = J
aB:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bY == 0 {
		aK = L
		goto u
	}
	N = L
	O = aG
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(N))) = eV
	bZ = 16
	b0 = O + bZ
	if uint32(b0) < uint32(aG+bY<<4) {
		N = N + bZ
		O = b0
		goto aC
	}
	aK = L
	goto u
aA:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF&1 == 0 {
		goto aD
	}
	K = 0
	bW = aF & -2
	dG = *(*int32)(unsafe.Add(a, uint32(bW)+112))
	m.StepsLeft = b - 1
	bX = Fn5610(m, dG, K, aE, K, bW)
	a = m.M
	b = m.StepsLeft
	if bX == K {
		aL = K
		goto v
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = dH
	L = bX
	goto aB
aD:
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(aF)+73)) = uint8(dF)
	n = 0
	goto h
av:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH&1 == 0 {
		goto aE
	}
	P = 0
	b1 = aH & -2
	dJ = *(*int32)(unsafe.Add(a, uint32(b1)+112))
	m.StepsLeft = b - 1
	b2 = Fn5610(m, dJ, P, aE, P, b1)
	a = m.M
	b = m.StepsLeft
	if b2 == P {
		aL = P
		goto v
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = dK
	aJ = b2
	goto aw
aE:
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(aH)+73)) = uint8(dI)
	n = 0
	goto h
ax:
	b6 = aI
	goto az
P:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if S == c+64 {
		goto aF
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if T == 0 {
		goto aG
	}
	if uint32(T) <= 67108863 {
		goto aH
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if aO&1 != 0 {
		goto aI
	}
	dT = 1
	*(*uint8)(unsafe.Add(a, uint32(aO)+74)) = uint8(dT)
	o = 0
i:
	if o == 0 {
		g = f
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cp = d2
	goto Q
o:
	aP = U << 4
	m.StepsLeft = b - 1
	V = Fn1061(m, aP)
	a = m.M
	b = m.StepsLeft
	if c+64 == S {
		goto aJ
	}
	if V == 0 {
		goto aK
	}
	aT = S
	aU = V
aL:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d0 == 0 {
		goto aM
	}
	ab = aU
	ac = aT
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = e1
	cl = 16
	cm = ac + cl
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(cm) < uint32(cn+d1<<4) {
		ab = ab + cl
		ac = cm
		goto aN
	}
	co = cn
aO:
	m.StepsLeft = b - 1
	Fn1062(m, co)
	a = m.M
	b = m.StepsLeft
	aV = aU
w:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aV
	aW = 1
x:
	o = aW
	goto i
aF:
	U = 16
	goto o
aG:
	U = 1
	goto o
aH:
	aN = 1
	cd = T << 5
	U = T<<(uint(aN)%32) | base.B2i32(15 < uint32(aN<<(uint(0-base.I32_clz(cd-aN))%32)-cd))
	goto o
aI:
	m.StepsLeft = b - 1
	Fn6732(m, aO&-2)
	a = m.M
	b = m.StepsLeft
	o = 0
	goto i
aJ:
	if V == 0 {
		goto aP
	}
	aR = S
	X = V
aQ:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cg == 0 {
		aV = X
		goto w
	}
	Y = X
	Z = aR
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = eZ
	ch = 16
	ci = Z + ch
	if uint32(ci) < uint32(aR+cg<<4) {
		Y = Y + ch
		Z = ci
		goto aR
	}
	aV = X
	goto w
aP:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ&1 == 0 {
		goto aS
	}
	W = 0
	ce = aQ & -2
	dV = *(*int32)(unsafe.Add(a, uint32(ce)+112))
	m.StepsLeft = b - 1
	cf = Fn5610(m, dV, W, aP, W, ce)
	a = m.M
	b = m.StepsLeft
	if cf == W {
		aW = W
		goto x
	}
	dW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = dW
	X = cf
	goto aQ
aS:
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(aQ)+73)) = uint8(dU)
	o = 0
	goto i
aK:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS&1 == 0 {
		goto aT
	}
	aa = 0
	cj = aS & -2
	dY = *(*int32)(unsafe.Add(a, uint32(cj)+112))
	m.StepsLeft = b - 1
	ck = Fn5610(m, dY, aa, aP, aa, cj)
	a = m.M
	b = m.StepsLeft
	if ck == aa {
		aW = aa
		goto x
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = dZ
	aU = ck
	goto aL
aT:
	dX = 1
	*(*uint8)(unsafe.Add(a, uint32(aS)+73)) = uint8(dX)
	o = 0
	goto i
aM:
	co = aT
	goto aO
R:
	if ai != 0 {
		goto aU
	}
	ad = 8521866
aV:
	if ai != 0 {
		goto aW
	}
	h = 8
aX:
	if uint32(h) <= 2 {
		goto aY
	}
	if uint32(h) < 1073741823 {
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = d4 + cy
	cz = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, cz)
	a = m.M
	b = m.StepsLeft
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = d5 - cy
	a0 = cz
aZ:
	if a0 == 0 {
		g = f
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[18])))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+988))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d9
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(a0) | -489626271744
	p = c + 24
	cB = *(*int32)(unsafe.Add(a, uint32(p)+24))
	ea = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if cB == ea {
		goto a0
	}
	cC = cB
a1:
	a1 = cC + 1
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = a1
	if a1 != 0 {
		goto a2
	}
	cE = 0
	m.StepsLeft = b - 1
	Fn10874(m, cE, cE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	ad = 8425549
	goto aV
aW:
	h = 7
	goto aX
p:
	a0 = aZ
	goto aZ
d:
	m.StepsLeft = b - 1
	d6 = Fn5977(m, l0, ad, h, 0)
	a = m.M
	b = m.StepsLeft
	aZ = d6
	goto p
a3:
	cA = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[38])))
	if cA != 0 {
		aZ = cA
		goto p
	}
	goto d
aY:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if h == 0 {
		goto a3
	}
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[39])))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if h == 1 {
		goto a4
	}
	if base.I32_extend8_s(aY) < 0 {
		goto d
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[42]))))
	if ct == 255 {
		goto d
	}
	cu = int32(*(*int8)(unsafe.Add(a, uint32(ad)+1)))
	if cu < 0 {
		goto d
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[42]))))
	if cv == 255 {
		goto d
	}
	cw = cs + ct<<8 + cv<<2
a5:
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if cx == 0 {
		goto d
	}
	aZ = cx
	goto p
a4:
	cw = cs + aY<<2 + 16384
	goto a5
y:
	if cF == 0 {
		g = f
		goto a
	}
	goto S
a0:
	m.StepsLeft = b - 1
	eb = Fn1550(m, c+40)
	a = m.M
	b = m.StepsLeft
	if eb != 0 {
		ec = *(*int32)(unsafe.Add(a, uint32(p)+24))
		cC = ec
		goto a1
	}
	cF = 0
	goto y
a2:
	e2 = *(*int64)(unsafe.Add(a, uint32(c)))
	ed = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cD = ed + a1<<4
	ee = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(cD-8))) = ee
	*(*int64)(unsafe.Add(a, uint32(cD-16))) = e2
	cF = 1
	goto y
T:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+204))
	c2 = *(*int64)(unsafe.Add(a, uint32(cG+24)))
	if c2&-4294967296 != -523986010112 {
		goto a6
	}
	ae = 0
a7:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cH = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[18])))
	eg = *(*int32)(unsafe.Add(a, uint32(cH)+316))
	if ae == eg {
		goto a8
	}
	if ae == 0 {
		g = f
		goto a
	}
	cP = cH
	c6 = base.I64_extend_i32_u(ae) | -489626271744
a9:
	eB = *(*int32)(unsafe.Add(a, uint32(cP)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eB
	*(*int64)(unsafe.Add(a, uint32(c))) = c6
	s = c + 24
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+24))
	eC = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if cQ == eC {
		goto ba
	}
	cR = cQ
bb:
	a6 = cR + 1
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = a6
	if a6 != 0 {
		goto bc
	}
	cT = 0
	m.StepsLeft = b - 1
	Fn10874(m, cT, cT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	ae = base.I32_wrap_i64(c2)
	goto a7
a8:
	c3 = *(*int64)(unsafe.Add(a, uint32(cG+16)))
	if c3&-4294967296 != -523986010112 {
		goto bd
	}
	cI = 0
be:
	m.StepsLeft = b - 1
	cJ = Fn7589(m, l0, cI)
	a = m.M
	b = m.StepsLeft
	if cJ == 0 {
		g = f
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+204))
	c4 = base.I64_extend_i32_u(cJ) | -489626271744
	*(*int64)(unsafe.Add(a, uint32(c))) = c4
	q = 1
	cK = af + 24
	c5 = *(*int64)(unsafe.Add(a, uint32(cK)))
	if uint64(c5) < 18446743571198377984 {
		goto f
	}
	r = base.I32_wrap_i64(c5)
	ag = r & -1048576
	eh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if eh != 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	ei = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)+8))))
	if ei == 0 {
		goto f
	}
	ej = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(ej)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto f
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+16)))
	if ek == 1 {
		goto bf
	}
bg:
	ep = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	er = *(*int32)(unsafe.Add(a, uint32(eq<<2)+uint32(_consts[20])))
	m.StepsLeft = b - 1
	Fn3508(m, ep, r, er)
	a = m.M
	b = m.StepsLeft
f:
	a9 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(cK))) = a9
	if uint64(a9) < 18446743571198377984 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a9)&-1048576)))
	if e == 0 {
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if cL != af {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(q) < uint32(i) {
		goto bh
	}
	et = *(*int32)(unsafe.Add(a, uint32(e)+196))
	cN = et + i
	if uint32(cN) < uint32(q) {
		goto q
	}
	a3 = 2
	a4 = cN
bi:
	if uint32(q) < uint32(i) {
		goto bj
	}
	a5 = i
bk:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = a5
	if uint32(a3) < uint32(a4) {
		goto bl
	}
	cO = a3
bm:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = cO - a5
bn:
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[18])))
	cP = eA
	c6 = c4
	goto a9
bd:
	cI = base.I32_wrap_i64(c3)
	goto be
bf:
	el = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	em = *(*int32)(unsafe.Add(a, uint32(el)+68))
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en+172)))
	if em != eo {
		goto f
	}
	goto bg
bo:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto bn
q:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if eu != 1 {
		goto e
	}
	ev = *(*int32)(unsafe.Add(a, uint32(af&-1048576)))
	if ev != 0 {
		goto e
	}
	if cL != 0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = af
	ex = *(*int32)(unsafe.Add(a, uint32(e)+172))
	ey = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(ex) < uint32(ey) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto e
bh:
	cM = 2
	if uint32(cM) < uint32(i) {
		goto q
	}
	es = *(*int32)(unsafe.Add(a, uint32(e)+196))
	a3 = cM
	a4 = es + i
	goto bi
bj:
	a5 = q
	goto bk
bl:
	cO = a4
	goto bm
bp:
	m.StepsLeft = b - 1
	ew = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if ew == 0 {
		goto bo
	}
	goto bq
z:
	if cU == 0 {
		g = f
		goto a
	}
	goto U
ba:
	m.StepsLeft = b - 1
	eD = Fn1550(m, c+40)
	a = m.M
	b = m.StepsLeft
	if eD != 0 {
		eE = *(*int32)(unsafe.Add(a, uint32(s)+24))
		cR = eE
		goto bb
	}
	cU = 0
	goto z
bc:
	e3 = *(*int64)(unsafe.Add(a, uint32(c)))
	eF = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cS = eF + a6<<4
	eG = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(cS-8))) = eG
	*(*int64)(unsafe.Add(a, uint32(cS-16))) = e3
	cU = 1
	goto z
}
func Fn7637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bK, c, ae, w, bL, af, ag, ah, ai, aj, ak, x, al, bM, am int32
	var an, ao, ap, i, bN, bO, bP, bQ, bR, bS, bT, bU, aq, y, ar, as int32
	var at, au, av, aw, z, bV, ax, ay, az, A, aA, bW, aB, B, aC, bX int32
	var bY, aD, aE, aF, aG, aH, aI, bZ, C, b0, b1, aJ, k, D, aK, aL int32
	var E, aM, aN, aO, aP, aQ, b2, aR, aS, b3, aT, b4, F, t, l, aU int32
	var b5, aV, aW, aX, aY, G, aZ, H, I, a0, a1, a2, a3, J, a4, a5 int32
	var a6, b6, a7, a8, a9, ba, K, j, bb, b7, b8, b9, ca, cb, cc, cd int32
	var ce, bc, bd, u, be, bf, bg, bh, L, bi, cf, N, O, bj, P, Q int32
	var cg, bk, bl, ch, bm, bn, bo, ci, v, g, bp, q, d, bq, n, br int32
	var cj, ck, bs, R, S, T, bt, cl, cm, cn, co, cp, r, e, bu, o int32
	var bv, cq, cr, bw, U, V, W, bx, cs, ct, cu, cv, cw, s, f, by int32
	var p, bz, cx, cy, bA, X, Y, Z, bB, cz, cA, cB, cC, cD, aa, cE int32
	var cF, cG, cH, bC, bD, bE, cI, cJ, bF, bG, bH, bI, bJ int32
	var cK, cL, ab, ac, ad int64
	h = 0
	bK = m.G0
	c = bK - 112
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 137438953472
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0 | ae
	w = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = w
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if af != 0 {
		goto n
	}
	ag = h
o:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+14)))
	if ah != 0 {
		goto p
	}
	ai = 0
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if aj == 0 {
		A = h
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	x = 9
	al = aj*x - x
	bM = base.I32_div_u_s(al, x)
	am = bM + 1
	an = am & 7
	if 63 <= uint32(al) {
		goto r
	}
	at = h
	au = ak
s:
	av = an * 9
	aw = at
	z = au
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ax = aw + bV + 1
	ay = 9
	az = av - ay
	if az != 0 {
		av = az
		aw = ax
		z = z + ay
		goto t
	}
	A = ax
i:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	if aA != 0 {
		goto u
	}
	aG = h
v:
	aH = A + (bL + ag + ai) + aG
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if aI != 0 {
		goto w
	}
	C = aH
x:
	if 33 <= uint32(C) {
		goto y
	}
	aJ = w
z:
	m.StepsLeft = b - 1
	k = Fn2205(m, l2, aJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
	D = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if uint32(k) <= 2 {
		goto A
	}
	if uint32(k) < 1073741823 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = b2 + aR
	aS = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, aS)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = b3 - aR
	t = aS
B:
	l = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aU
	if t != 0 {
		goto C
	}
	bF = aU
	bG = l
	bH = h
D:
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF
	bI = bH
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if w != bJ {
		goto F
	}
G:
	m.G0 = c + 112
	m.StepsLeft = b
	return bI
j:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bI = h
	goto E
n:
	ag = af + ae
	goto o
p:
	ai = ah + 1
	goto q
r:
	ao = am & 1073741816
	ap = h
	i = ak
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(i+63))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(i+54))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(i+45))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(i+36))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(i+27))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(i+18))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aq = 8
	y = bN + (bO + (bP + (bQ + (bR + (bS + (bT + (ap + bU))))))) + aq
	ar = i + 72
	as = ao - aq
	if as != 0 {
		ao = as
		ap = y
		i = ar
		goto I
	}
	if an == 0 {
		A = y
		goto i
	}
	at = y
	au = ar
	goto s
u:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	aB = aA << 2
	B = bW
	aC = h
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	bY = Fn1018(m, bX)
	a = m.M
	b = m.StepsLeft
	aD = bY + aC + 1
	aE = 4
	aF = aB - aE
	if aF != 0 {
		aB = aF
		B = B + aE
		aC = aD
		goto J
	}
	aG = aD
	goto v
w:
	m.StepsLeft = b - 1
	bZ = Fn1018(m, aI)
	a = m.M
	b = m.StepsLeft
	C = bZ + aH + 1
	goto x
y:
	m.StepsLeft = b - 1
	b0 = Fn11124(m, c - -64, C, 64)
	a = m.M
	b = m.StepsLeft
	if b0 == 0 {
		goto H
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aJ = b1
	goto z
e:
	t = F
	goto B
a:
	m.StepsLeft = b - 1
	b4 = Fn5977(m, l0, D, k, 0)
	a = m.M
	b = m.StepsLeft
	F = b4
	goto e
K:
	aT = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[38])))
	if aT != 0 {
		F = aT
		goto e
	}
	goto a
A:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if k == 0 {
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[39])))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if k == 1 {
		goto L
	}
	if base.I32_extend8_s(E) < 0 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[42]))))
	if aM == 255 {
		goto a
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(D)+1)))
	if aN < 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[42]))))
	if aO == 255 {
		goto a
	}
	aP = aL + aM<<8 + aO<<2
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ == 0 {
		goto a
	}
	F = aQ
	goto e
L:
	aP = aL + E<<2 + 16384
	goto M
C:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if aV != 0 {
		goto N
	}
	aW = 0
O:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+14)))
	if aX != 0 {
		goto P
	}
	aY = 0
Q:
	G = b5 + aW + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if aZ == 0 {
		u = G
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	I = 9
	a0 = aZ * I
	a1 = a0 - I
	a2 = base.I32_div_u_s(a1, I)
	a3 = 7
	if a2&a3 == a3 {
		goto R
	}
	J = H
	a4 = 0 - (a2+1)&7
	a5 = G
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = J + 9
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	a7 = 1
	a8 = a5 + b6 + a7
	a9 = a4 + a7
	if a9 != 0 {
		J = a6
		a4 = a9
		a5 = a8
		goto S
	}
	ba = a6
	K = a8
T:
	if uint32(a1) < 63 {
		u = K
		goto k
	}
	j = ba
	bb = K
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(j+63))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(j+54))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(j+45))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j+36))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(j+27))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(j+18))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bc = b7 + (b8 + (b9 + (ca + (cb + (cc + (cd + (bb + ce))))))) + 8
	bd = j + 72
	if bd != H+a0 {
		j = bd
		bb = bc
		goto U
	}
	u = bc
k:
	be = 0
	m.StepsLeft = b - 1
	bf = Fn5972(m, l0, t, be, u, be)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bh = c + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bg
	if bf != 0 {
		goto V
	}
	bC = bg
	bD = l
	bE = h
W:
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC
	cI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bF = cJ
	bG = cI
	bH = bE
	goto D
N:
	aW = aV + 1
	goto O
P:
	aY = aX + 1
	goto Q
R:
	ba = H
	K = G
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(l))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = L
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bh
	if bi == L {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	N = L
	O = cf
	bj = bi << 2
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Q = Fn1018(m, P)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto j
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cg != 117 {
		goto Y
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bm = 0
	m.StepsLeft = b - 1
	bn = Fn5972(m, l0, ch, N+u+1, Q, bm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bn
	if bn == bm {
		aa = h
		goto m
	}
l:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bo
	ci = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ci)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	v = c + 8
	m.StepsLeft = b - 1
	g = Fn6851(m, l0, 25529704, l1, v)
	a = m.M
	b = m.StepsLeft
	if g == bo {
		aa = h
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(c)+48)))
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(c)+60)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cL | -489626271744
	q = 0
	ab = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(g+16))) = ab
	if uint64(ab) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ab)&-1048576)))
	if d == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if bq != g {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(q) < uint32(n) {
		goto Z
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+196))
	bs = ck + n
	if uint32(bs) < uint32(q) {
		goto f
	}
	R = 1
	S = bs
aa:
	if uint32(q) < uint32(n) {
		goto ab
	}
	T = n
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = T
	if uint32(R) < uint32(S) {
		goto ad
	}
	bt = R
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = bt - T
af:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cK | -489626271744
	r = 1
	ac = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(g+24))) = ac
	if uint64(ac) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ac)&-1048576)))
	if e == 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if bu != g {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(r) < uint32(o) {
		goto ag
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)+196))
	bw = cr + o
	if uint32(bw) < uint32(r) {
		goto g
	}
	U = 2
	V = bw
ah:
	if uint32(r) < uint32(o) {
		goto ai
	}
	W = o
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = W
	if uint32(U) < uint32(V) {
		goto ak
	}
	bx = U
al:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = bx - W
am:
	if bp != 0 {
		goto an
	}
ao:
	aa = g
m:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bC = cH
	bD = cG
	bE = aa
	goto W
Y:
	bk = 4
	bl = bj - bk
	if bl != 0 {
		N = N + Q + 1
		O = O + bk
		bj = bl
		goto X
	}
	goto l
ap:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto af
f:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if cl != 1 {
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if cm != 0 {
		goto b
	}
	if bq != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = g
	co = *(*int32)(unsafe.Add(a, uint32(d)+172))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(co) < uint32(cp) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto b
Z:
	br = 1
	if uint32(br) < uint32(n) {
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)+196))
	R = br
	S = cj + n
	goto aa
ab:
	T = q
	goto ac
ad:
	bt = S
	goto ae
aq:
	m.StepsLeft = b - 1
	cn = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if cn == 0 {
		goto ap
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto am
g:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if cs != 1 {
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if ct != 0 {
		goto c
	}
	if bu != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = g
	cv = *(*int32)(unsafe.Add(a, uint32(e)+172))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(cv) < uint32(cw) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto c
ag:
	bv = 2
	if uint32(bv) < uint32(o) {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+196))
	U = bv
	V = cq + o
	goto ah
ai:
	W = r
	goto aj
ak:
	bx = V
	goto al
at:
	m.StepsLeft = b - 1
	cu = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		goto as
	}
	goto au
an:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(bp) | -489626271744
	s = 2
	ad = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(g+32))) = ad
	if uint64(ad) < 18446743571198377984 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ad)&-1048576)))
	if f == 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if by != g {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(s) < uint32(p) {
		goto av
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bA = cy + p
	if uint32(bA) < uint32(s) {
		goto h
	}
	X = 3
	Y = bA
aw:
	if uint32(s) < uint32(p) {
		goto ax
	}
	Z = p
ay:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = Z
	if uint32(X) < uint32(Y) {
		goto az
	}
	bB = X
aA:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = bB - Z
aB:
	goto ao
aC:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto aB
h:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if cz != 1 {
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if cA != 0 {
		goto d
	}
	if by != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = g
	cC = *(*int32)(unsafe.Add(a, uint32(f)+172))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(cC) < uint32(cD) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto d
av:
	bz = 3
	if uint32(bz) < uint32(p) {
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)+196))
	X = bz
	Y = cx + p
	goto aw
ax:
	Z = s
	goto ay
az:
	bB = Y
	goto aA
aD:
	m.StepsLeft = b - 1
	cB = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if cB == 0 {
		goto aC
	}
	goto aE
F:
	m.StepsLeft = b - 1
	Fn1062(m, bJ)
	a = m.M
	b = m.StepsLeft
	goto G
}
func Fn7725(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, W, aZ, X, Y, Z, e, i, j, aa, p, ab, q, ac, r int32
	var ad, a0, a1, ae, af, s, ag, t, ah, u, ai, aj, a2, v, f, w int32
	var x, y, ak, z, al, am, a3, an, ao, a4, d, A, a5, a6, a7, a8 int32
	var ap, aq, B, a9, C, ar, D, as, at, au, E, av, aw, ax, F, ay int32
	var G, H, az, ba, I, aA, aB, bb, bc, aC, bd, be, aD, bf, bg, aE int32
	var aF, bh, J, aG, aH, bi, aI, aJ, K, bj, L, aK, N, aL, aM, aN int32
	var O, aO, aP, aQ, P, aR, Q, R, aS, bk, S, aT, k, bl, aU, bm int32
	var aV, bn, l, bo, T int32
	var aW, aX, bp, bq, br, bs, bt, U, V, bu, bv, n, o, aY, bw, bx int64
	var g, by int64
	h = m.G0
	b = h + -64
	m.G0 = b
	W = -2
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	X = -1640531527
	Y = 5
	Z = (aZ ^ base.I32_rotl((base.I32_rotl(base.I32_wrap_i64(aW)*X, Y)^base.I32_wrap_i64(int64(uint64(aW)>>32)))*X, Y)) * -480352335
	if uint32(Z) <= 1 {
		goto i
	}
	e = Z & W
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j == 0 {
		goto k
	}
	aX = *(*int64)(unsafe.Add(a, uint32(i)))
	aa = base.I32_wrap_i64(aX) & 255
	p = int32(uint32(e) >> (uint(aa) % 32))
	ab = 2
	q = j + p<<(uint(ab)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	ac = 32 - aa
	r = j + int32(1)<<(uint(ac)%32)<<(uint(ab)%32) + p*10
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if ad == 0 {
		goto l
	}
	if ad&-2 != e {
		goto c
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+8)))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l1+8))))
	bq = *(*int64)(unsafe.Add(a, uint32(r)))
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	if base.I64_extend_i32_u(a0^a1)&65535|(bq^br) != 0 {
		goto c
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	g = bs
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	if base.I32_wrap_i64(g) == 0 {
		goto e
	}
	ao = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(g)>>32)))))
	if uint32(ao) < uint32(a4) {
		T = ao
		goto f
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(a5) < 2 {
		l = A
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a6 == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bb == 1 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aE = 32 - bg
	aF = int32(1) << (uint(aE) % 32)
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bh != 0 {
		goto o
	}
	J = 0
p:
	if uint32(aD+bf) < uint32(int32(uint32(J*3)>>2)) {
		k = aB
		goto b
	}
	aG = 2
	if uint32(aD) < uint32(int32(uint32(J)>>(uint(aG)%32))) {
		goto q
	}
	aH = aF
r:
	m.StepsLeft = c - 1
	bi = Fn7724(m, d, aH)
	a = m.M
	c = m.StepsLeft
	if bi == 2 {
		l = A
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aJ = 32 - aI
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = int32(uint32(bj) >> (uint(aI) % 32))
	aK = 2
	N = K + L<<(uint(aK)%32)
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(aL) < uint32(aK) {
		goto s
	}
	aN = -1
	O = 1
	aO = N
	aP = aL
	aQ = L
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP | P
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = (O + aQ) & int32(int64(aN<<(uint(aJ)%32))^int64(aN))
	R = aR + Q<<2
	aS = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(P) < uint32(aS) {
		O = O + P
		aO = R
		aP = aS
		aQ = Q
		goto t
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	S = R
	aT = aR + int32(1)<<(uint(32-bk)%32)<<2 + Q*10
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	k = S
b:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint16)(unsafe.Add(a, uint32(aU)+8)) = uint16(bm)
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aU))) = by
	aV = 1
	bn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bn + aV
	l = aV
a:
	if l != 0 {
		T = 1
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	Fn6684(m, bo)
	a = m.M
	c = m.StepsLeft
	T = 0
f:
	m.G0 = b - -64
	m.StepsLeft = c
	return T
i:
	e = W
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	goto e
l:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+24))
	g = bp
	goto d
c:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ae)
	af = -1
	bt = *(*int64)(unsafe.Add(a, uint32(b)+16))
	s = q
	ag = p
	t = 1
	ah = ae
	u = j
	U = aX
	V = bt
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ai = h + -48
	if ah != 0 {
		v = ai
		f = u
		n = U
		o = V
		w = 1
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if aj == 1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj | 1
	bv = *(*int64)(unsafe.Add(a, uint32(i)))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	v = h + -40
	f = a2
	n = bv
	o = V
	w = 0
g:
	x = (ag + t) & int32(int64(af<<(uint(ac)%32))^int64(af))
	y = f + x<<2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	if f != 0 {
		goto x
	}
	ak = 0
y:
	z = f + ak<<2 + x*10
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al != 0 {
		goto z
	}
	an = v
A:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	bx = *(*int64)(unsafe.Add(a, uint32(an)))
	g = bx
	goto d
w:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+24))
	v = ai
	f = u
	n = U
	o = bu
	w = 1
	goto g
x:
	ak = int32(1) << (uint(32-base.I32_wrap_i64(n)&255) % 32)
	goto y
h:
	s = y
	ag = x
	t = t + 1
	ah = w
	u = f
	U = n
	V = o
	goto v
z:
	if al&-2 != e {
		goto h
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(z)+8)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(am)
	aY = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l1+8))))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(base.I64_extend_i32_u(am^a3)&65535|(aY^bw) == 0) == 0 {
		goto h
	}
	an = h + -40
	goto A
m:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	m.StepsLeft = c - 1
	a8 = Fn7724(m, d, int32(1)<<(uint(32-a7)%32))
	a = m.M
	c = m.StepsLeft
	if a8 == 2 {
		l = A
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aq = 32 - ap
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = int32(uint32(a9) >> (uint(ap) % 32))
	ar = 2
	D = B + C<<(uint(ar)%32)
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(as) < uint32(ar) {
		goto B
	}
	au = -1
	E = 1
	av = D
	aw = as
	ax = C
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	F = 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw | F
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = (E + ax) & int32(int64(au<<(uint(aq)%32))^int64(au))
	H = ay + G<<2
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(F) < uint32(az) {
		E = E + F
		av = H
		aw = az
		ax = G
		goto C
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	I = H
	aA = ay + int32(1)<<(uint(32-ba)%32)<<2 + G*10
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	k = I
	goto b
B:
	if B != 0 {
		goto E
	}
	at = 0
F:
	I = D
	aA = B + at<<2 + C*10
	goto D
E:
	at = int32(1) << (uint(aq) % 32)
	goto F
n:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bc - aC
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd | aC
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = be
	goto b
o:
	J = aF
	goto p
q:
	aH = aG << (uint(aE) % 32)
	goto r
s:
	if K != 0 {
		goto G
	}
	aM = 0
H:
	S = N
	aT = K + aM<<2 + L*10
	goto u
G:
	aM = int32(1) << (uint(aJ) % 32)
	goto H
}
func Fn7735(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, bv, b, bw, bx, al, am, an, ao, by, i, bz, bA, S, bB, bC int32
	var bD, bE, T, bF, ap, o, D, I, U, bG, u, E, J, V, bH, v int32
	var bI, F, bJ, bK, bL, bM, w, bN, p, W, bO, bP, bQ, aq, ar, bR int32
	var as, bS, g, bT, bU, K, bV, bW, bX, bY, bZ, X, b0, at, b1, j int32
	var au, b2, b3, h, b4, b5, L, b6, b7, b8, b9, ca, Y, cb, av, cc int32
	var k, aw, cd, ce, cf, cg, ch, ax, Z, ay, az, d, l, ci, e, cj int32
	var ck, cl, aa, cm, cn, co, aA, cp, aB, cq, N, cr, aC, cs, ab, aD int32
	var ct, cu, cv, cw, x, cx, q, ac, cy, cz, cA, aE, aF, cB, aG, aH int32
	var aI, aJ, cC, cD, aK, aL, cE, cF, aM, aN, aO, y, f, r, O, aP int32
	var z, aQ, aR, cG, aS, cH, cI, cJ, ad, ae, aT, aU, af, aV, aW, cK int32
	var aX, aY, aZ, P, cL, a0, a1, a2, a3, a4, a5, cM, cN, a6, cO, a7 int32
	var cP, cQ, Q, cR, A, cS, cT, a8, cU, cV, a9, cW, cX int32
	var cY, cZ, ba, c0, bb, bc, B, bd, c1, G, ag, be, C, bf, c2, H int64
	var ah, bg, s, bh, t, bi, bj, bk, bl, R, ai, c3, c4, bm int64
	var bn, bo, bp, bq, br, bs, aj, ak, bt, bu float64
	_, _ = ct, cu
	n = 0
	bv = m.G0
	b = bv - 208
	m.G0 = b
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int64)(unsafe.Add(a, uint32(bw-8)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 92
	*(*uint32)(unsafe.Add(a, uint32(b)+100)) = uint32(cY)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if al != 0 {
		goto q
	}
	ao = 8409139
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8517445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8430199
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	m.StepsLeft = c - 1
	Fn11038(m, l0, 546, b, 1)
	a = m.M
	c = m.StepsLeft
	a9 = n
s:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	m.G0 = b + 208
	m.StepsLeft = c
	return a9
t:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
v:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b - -64 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25531660
	i = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bz == 0 {
		goto u
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = b + 80
	m.StepsLeft = c - 1
	bB = Fn7571(m, l0, bA, S)
	a = m.M
	c = m.StepsLeft
	if bB != 0 {
		goto w
	}
	a8 = n
x:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	a9 = a8
	goto s
q:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int64)(unsafe.Add(a, uint32(am)))
	ba = cZ & -4294967296
	if base.B2i32(al == 1)|base.B2i32(ba == -523986010112) == 0 {
		goto y
	}
z:
	if ba == -523986010112 {
		goto A
	}
	an = 8523506
B:
	ao = an
	goto r
y:
	c0 = int64(*(*uint32)(unsafe.Add(a, uint32(am)+12)))
	if c0<<32 != -523986010112 {
		goto v
	}
	goto z
A:
	an = 8409139
	goto B
w:
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b + 40 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25531660
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bD) <= 1 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = b + 56
	m.StepsLeft = c - 1
	bF = Fn7571(m, l0, bE+8, T)
	a = m.M
	c = m.StepsLeft
	if bF == 0 {
		A = n
		goto d
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if 18446743528248705023 < uint64(bb) {
		goto j
	}
	bn = base.F64_reinterpret_i64(bb)
	if base.F64_eq(bn, bn) != 0 {
		goto j
	}
	ap = 8409139
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8517445
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8430199
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	m.StepsLeft = c - 1
	Fn11038(m, l0, 548, b+16, 1)
	a = m.M
	c = m.StepsLeft
	A = n
d:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	a8 = A
	goto x
k:
	m.StepsLeft = c - 1
	o = Fn7741(m, l0, b+100)
	a = m.M
	c = m.StepsLeft
	if o == 0 {
		A = n
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(S)))
	if uint64(B) <= 18446743536838639615 {
		goto D
	}
	D = 0
	if B&-4294967296 != -493921239040 {
		u = D
		goto e
	}
	I = base.I32_wrap_i64(B)
	U = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if 2 < uint32(U) {
		u = D
		goto e
	}
	if U == 0 {
		goto E
	}
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(I)+8)))
	if U == 2 {
		goto F
	}
	G = bd
G:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bG&8 != 0 {
		goto H
	}
	if G < 0 {
		u = D
		goto e
	}
	ag = G
I:
	if 18014398509481982 < uint64(ag+9007199254740991) {
		u = D
		goto e
	}
	be = ag
J:
	bq = base.F64_convert_i64_s(be)
K:
	*(*float64)(unsafe.Add(a, uint32(b+192))) = bq
	u = 1
e:
	if u == 0 {
		goto l
	}
	C = *(*int64)(unsafe.Add(a, uint32(T)))
	if uint64(C) <= 18446743536838639615 {
		goto L
	}
	E = 0
	if C&-4294967296 != -493921239040 {
		v = E
		goto f
	}
	J = base.I32_wrap_i64(C)
	V = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if 2 < uint32(V) {
		v = E
		goto f
	}
	if V == 0 {
		goto M
	}
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(J)+8)))
	if V == 2 {
		goto N
	}
	H = bf
O:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bH&8 != 0 {
		goto P
	}
	if H < 0 {
		v = E
		goto f
	}
	ah = H
Q:
	if 18014398509481982 < uint64(ah+9007199254740991) {
		v = E
		goto f
	}
	bg = ah
R:
	bs = base.F64_convert_i64_s(bg)
S:
	*(*float64)(unsafe.Add(a, uint32(b+184))) = bs
	v = 1
f:
	if v == 0 {
		goto l
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+192))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+184))
	bI = m.G0
	F = bI - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.F64_ne(aj, aj) != 0 {
		goto T
	}
	bt = aj
U:
	if base.F64_ne(ak, ak) != 0 {
		goto V
	}
	bu = ak
W:
	bK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = c - 1
	Fn9906(m, bJ, bt, bu, bK, F+12)
	a = m.M
	c = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.G0 = F + 16
	if base.B2i32(bL <= 0) == 0 {
		goto X
	}
	w = b + 104
	bN = m.G0
	p = bN - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if W != 0 {
		goto Y
	}
Z:
	bP = 4
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(bP)
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
aa:
	m.G0 = p + 16
m:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if aO != 0 {
		goto ab
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+104))
	y = base.I32_wrap_i64(bm)
	f = base.I32_wrap_i64(int64(uint64(bm) >> 32))
	r = 0
	if y != 0 {
		goto ac
	}
	O = 2
ad:
	if uint32(f) <= 15 {
		goto ae
	}
	m.StepsLeft = c - 1
	cM = Fn330(m, O, f)
	a = m.M
	c = m.StepsLeft
	if cM != 0 {
		goto h
	}
	if uint32(f) < 1073741823 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cN + a6
	m.StepsLeft = c - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	c = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cO - a6
	a7 = r
af:
	Q = a7
n:
	if Q == 0 {
		A = n
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(cR-16))) = base.I64_extend_i32_u(Q) | -489626271744
	A = 1
	goto d
j:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if 18446743528248705023 < uint64(bc) {
		goto k
	}
	bo = base.F64_reinterpret_i64(bc)
	if base.F64_eq(bo, bo) != 0 {
		goto k
	}
	ap = 8523506
	goto C
l:
	bS = m.G0
	g = bS - 16
	m.G0 = g
	s = *(*int64)(unsafe.Add(a, uint32(S)))
	bh = s & -4294967296
	if bh == -541165879296 {
		goto ag
	}
	if uint64(s) <= 18446743528248705023 {
		goto ah
	}
	if bh == -493921239040 {
		goto ai
	}
	X = base.I32_wrap_i64(s)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if b0&16 != 0 {
		j = X
		goto b
	}
	at = X
aj:
	m.StepsLeft = c - 1
	b1 = Fn5955(m, at, l0)
	a = m.M
	c = m.StepsLeft
	j = b1
b:
	m.G0 = g + 16
	au = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 25531680
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = au
	if j == 0 {
		goto ak
	}
	b3 = m.G0
	h = b3 - 16
	m.G0 = h
	t = *(*int64)(unsafe.Add(a, uint32(T)))
	bi = t & -4294967296
	if bi == -541165879296 {
		goto al
	}
	if uint64(t) <= 18446743528248705023 {
		goto am
	}
	if bi == -493921239040 {
		goto an
	}
	Y = base.I32_wrap_i64(t)
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cb&16 != 0 {
		k = Y
		goto c
	}
	av = Y
ao:
	m.StepsLeft = c - 1
	cc = Fn5955(m, av, l0)
	a = m.M
	c = m.StepsLeft
	k = cc
c:
	m.G0 = h + 16
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 25531680
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aw
	if k == 0 {
		goto ap
	}
	m.StepsLeft = c - 1
	Fn7570(m, b+136, b+180, l0)
	a = m.M
	c = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ce == 0 {
		goto aq
	}
	m.StepsLeft = c - 1
	Fn7570(m, b+120, b+164, l0)
	a = m.M
	c = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cg == 0 {
		goto ar
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+120))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ax
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = base.I32_wrap_i64(bj)
	bl = 32
	az = base.I32_wrap_i64(bk)
	d = *(*int32)(unsafe.Add(a, uint32(o)+4))
	l = b + 204
	ci = m.G0
	e = ci - 32
	m.G0 = e
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if ax < cj {
		goto g
	}
	if Z == 0 {
		goto as
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ck != 1314014720 {
		goto at
	}
	if d == 0 {
		goto au
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cl != 1178881536 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(d)+348)) = 0
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = aa
	*(*uint8)(unsafe.Add(a, uint32(d)+328)) = uint8(aa)
	cm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cn = base.I32_div_s(cm, int32(2))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if co != 0 {
		goto aw
	}
	aA = 20
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = aA
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+368)))
	if cp == 1 {
		goto ay
	}
az:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(d)+412)) = R
	N = 0
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = N
	*(*int64)(unsafe.Add(a, uint32(d)+336)) = R
	*(*uint8)(unsafe.Add(a, uint32(d)+329)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = R
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = R
	*(*uint8)(unsafe.Add(a, uint32(d)+392)) = uint8(N)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+432)))
	if cr == 1 {
		goto aA
	}
aB:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+420)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+408)) = ab
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = ai
	*(*uint8)(unsafe.Add(a, uint32(d)+393)) = uint8(ab)
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+424)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = base.I32_wrap_i64(int64(uint64(bj) >> (uint(bl) % 64)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ay
	c3 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = c3
	aD = 8
	m.StepsLeft = c - 1
	ct = Fn9532(m, d+312, e+aD, l)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = base.I32_wrap_i64(int64(uint64(bk) >> (uint(bl) % 64)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = az
	c4 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = c4
	m.StepsLeft = c - 1
	cu = Fn9532(m, d+376, e, l)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9911(m, Z+aD, d+24, base.B2i32(ay == az), l)
	a = m.M
	c = m.StepsLeft
g:
	m.G0 = e + 32
	cv = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if 0 < cv {
		goto aC
	}
	x = b + 104
	cx = m.G0
	q = cx - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ac != 0 {
		goto aD
	}
aE:
	cz = 4
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(cz)
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
aF:
	m.G0 = q + 16
o:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aI
	if aH == aI {
		goto p
	}
	m.StepsLeft = c - 1
	Fn1062(m, aH)
	a = m.M
	c = m.StepsLeft
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	if aJ != 0 {
		goto aG
	}
aH:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aK = cC
	aL = cD
aI:
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	cE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aM = cE
	aN = cF
aJ:
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	goto m
D:
	if uint64(B) < 18446743528248705024 {
		goto aK
	}
	bp = base.F64_convert_i32_s(base.I32_wrap_i64(B))
aL:
	bq = bp
	goto K
aK:
	bp = base.F64_reinterpret_i64(B)
	goto aL
E:
	be = 0
	goto J
F:
	c1 = int64(*(*uint32)(unsafe.Add(a, uint32(I)+12)))
	G = c1<<32 | bd
	goto G
H:
	if 9223372036854775808 < uint64(G) {
		u = D
		goto e
	}
	ag = 0 - G
	goto I
L:
	if uint64(C) < 18446743528248705024 {
		goto aM
	}
	br = base.F64_convert_i32_s(base.I32_wrap_i64(C))
aN:
	bs = br
	goto S
aM:
	br = base.F64_reinterpret_i64(C)
	goto aN
M:
	bg = 0
	goto R
N:
	c2 = int64(*(*uint32)(unsafe.Add(a, uint32(J)+12)))
	H = c2<<32 | bf
	goto O
P:
	if 9223372036854775808 < uint64(H) {
		v = E
		goto f
	}
	ah = 0 - H
	goto Q
T:
	bt = math.Float64frombits(uint64(0x7ff0000000000001))
	goto U
V:
	bu = math.Float64frombits(uint64(0x7ff0000000000001))
	goto W
X:
	bM = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(bM)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	goto m
aO:
	m.StepsLeft = c - 1
	bQ = Fn9347(m, W, p+8, p+12)
	a = m.M
	c = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if 0 < aq {
		goto aP
	}
	bR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	as = 0
aQ:
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(as)
	goto aa
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if bO == 1178881536 {
		goto aO
	}
	goto Z
aP:
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	if aq == 7 {
		goto aR
	}
	ar = 4
aS:
	as = ar
	goto aQ
aR:
	ar = 2
	goto aS
ag:
	m.StepsLeft = c - 1
	bT = Fn1778(m, l0, base.I32_wrap_i64(s), 0)
	a = m.M
	c = m.StepsLeft
	j = bT
	goto b
ah:
	if s == int64(-9223372036854775807-1) {
		goto aT
	}
	m.StepsLeft = c - 1
	K = Fn1790(m, l0, base.F64_reinterpret_i64(s), 10)
	a = m.M
	c = m.StepsLeft
	if K == 0 {
		goto aU
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bV&16 == 0 {
		at = K
		goto aj
	}
	j = K
	goto b
aT:
	m.StepsLeft = c - 1
	bU = Fn5977(m, l0, 8578956, 2, 0)
	a = m.M
	c = m.StepsLeft
	j = bU
	goto b
aU:
	j = 0
	goto b
ai:
	*(*uint32)(unsafe.Add(a, uint32(g)+12)) = uint32(s)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0 + 32
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bW
	m.StepsLeft = c - 1
	bX = Fn5390(m, l0, g+12, 10)
	a = m.M
	c = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	j = bX
	goto b
ak:
	b2 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(b2)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aM = i
	aN = au
	goto aJ
al:
	m.StepsLeft = c - 1
	b4 = Fn1778(m, l0, base.I32_wrap_i64(t), 0)
	a = m.M
	c = m.StepsLeft
	k = b4
	goto c
am:
	if t == int64(-9223372036854775807-1) {
		goto aV
	}
	m.StepsLeft = c - 1
	L = Fn1790(m, l0, base.F64_reinterpret_i64(t), 10)
	a = m.M
	c = m.StepsLeft
	if L == 0 {
		goto aW
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if b6&16 == 0 {
		av = L
		goto ao
	}
	k = L
	goto c
aV:
	m.StepsLeft = c - 1
	b5 = Fn5977(m, l0, 8578956, 2, 0)
	a = m.M
	c = m.StepsLeft
	k = b5
	goto c
aW:
	k = 0
	goto c
an:
	*(*uint32)(unsafe.Add(a, uint32(h)+12)) = uint32(t)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0 + 32
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b7
	m.StepsLeft = c - 1
	b8 = Fn5390(m, l0, h+12, 10)
	a = m.M
	c = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	k = b8
	goto c
ap:
	cd = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(cd)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aK = i
	aL = aw
	goto aI
aq:
	cf = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(cf)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	goto p
ar:
	ch = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(ch)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	goto o
as:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto g
at:
	*(*int32)(unsafe.Add(a, uint32(l))) = 3
	goto g
au:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto g
av:
	*(*int32)(unsafe.Add(a, uint32(l))) = 3
	goto g
aw:
	aA = cn
	goto ax
ay:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if aB != 25542640 {
		goto aX
	}
aY:
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(cq)
	goto az
aX:
	m.StepsLeft = c - 1
	Fn1062(m, aB)
	a = m.M
	c = m.StepsLeft
	goto aY
aA:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+424))
	if aC != 25542640 {
		goto aZ
	}
a0:
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+432)) = uint8(cs)
	goto aB
aZ:
	m.StepsLeft = c - 1
	Fn1062(m, aC)
	a = m.M
	c = m.StepsLeft
	goto a0
aC:
	cw = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(cw)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	goto o
a1:
	m.StepsLeft = c - 1
	cA = Fn9347(m, ac, q+8, q+12)
	a = m.M
	c = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if 0 < aE {
		goto a2
	}
	cB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(x))) = cA
	aG = 0
a3:
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(aG)
	goto aF
aD:
	cy = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if cy == 1178881536 {
		goto a1
	}
	goto aE
a2:
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
	if aE == 7 {
		goto a4
	}
	aF = 4
a5:
	aG = aF
	goto a3
a4:
	aF = 2
	goto a5
aG:
	m.StepsLeft = c - 1
	Fn1062(m, aJ)
	a = m.M
	c = m.StepsLeft
	goto aH
ab:
	switch aO - 2 {
	case 0:
		goto a6
	default:
	case 2:
		goto a7
	case 4:
		goto a8
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
i:
	A = n
	goto d
a6:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	goto i
a8:
	m.StepsLeft = c - 1
	Fn6732(m, l0)
	a = m.M
	c = m.StepsLeft
	goto i
a7:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 532, 0)
	a = m.M
	c = m.StepsLeft
	goto i
ac:
	O = y
	goto ad
h:
	m.StepsLeft = c - 1
	cQ = Fn5975(m, l0, y, f, r)
	a = m.M
	c = m.StepsLeft
	Q = cQ
	goto n
a:
	m.StepsLeft = c - 1
	cP = Fn5976(m, l0, y, f, r)
	a = m.M
	c = m.StepsLeft
	Q = cP
	goto n
ae:
	if f == 0 {
		goto h
	}
	aP = f & 3
	if 4 <= uint32(f) {
		goto a9
	}
	aT = r
	aU = r
ba:
	af = O + aU<<1
	aV = aT
	aW = aP
bb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	aX = cK | aV
	aY = aW - 1
	if aY != 0 {
		af = af + 2
		aV = aX
		aW = aY
		goto bb
	}
	aZ = aX
bc:
	if uint32(aZ&65535) <= 255 {
		goto h
	}
	if 2 < uint32(f) {
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a0 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[39])))
	if f == 1 {
		goto bd
	}
	if 127 < uint32(P) {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[42]))))
	if a1 == 255 {
		goto a
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	if 127 < uint32(a2) {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[42]))))
	if a3 == 255 {
		goto a
	}
	a4 = a0 + a1<<8 + a3<<2
be:
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 != 0 {
		a7 = a5
		goto af
	}
	goto a
a9:
	z = O
	aQ = r
	aR = r
bf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(z+6))))
	aS = 4
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(z+aS))))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(z+2))))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	ad = cG | (cH | (cI | (cJ | aQ)))
	ae = aR + aS
	if f&12 != ae {
		z = z + 8
		aQ = ad
		aR = ae
		goto bf
	}
	if aP == 0 {
		aZ = ad
		goto bc
	}
	aT = ad
	aU = ae
	goto ba
bd:
	if 255 < uint32(P) {
		goto a
	}
	a4 = a0 + P<<2 + 16384
	goto be
}
func Fn7850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, b, w, n, Q, o, R, p, S, T, x, y, z, U, d, q int32
	var V, W, X, Y, Z, r, f, g, A, aa, B, C, D, E, ab, ac int32
	var ad, ae, af, i, ag, ah, ai, aj, F, e, ak, al, h int32
	var am, j, k, l, G, H, an int64
	var I, ao, s, J, ap, t, K, aq, u, v, L, N, O float64
	P = m.G0
	b = P - 112
	m.G0 = b
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if am != -506806140923 {
		goto g
	}
	w = l2 + 16
	if l1 != 0 {
		goto h
	}
	n = 8637704
i:
	j = *(*int64)(unsafe.Add(a, uint32(n)))
	if uint64(j) <= 18446743536838639615 {
		goto j
	}
	m.StepsLeft = c - 1
	Q = Fn1672(m, l0, n, b+56)
	a = m.M
	c = m.StepsLeft
	if Q == 0 {
		goto k
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+56))
	s = ao
l:
	if uint64(base.I64_reinterpret_f64(s)&9223372036854775807) < 9218868437227405312 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8464644
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b, 1)
	a = m.M
	c = m.StepsLeft
k:
	h = 0
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8503586
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b+48, 1)
	a = m.M
	c = m.StepsLeft
	h = 0
	goto b
m:
	if uint32(l1) <= 1 {
		goto n
	}
	o = l2 + 24
o:
	k = *(*int64)(unsafe.Add(a, uint32(o)))
	if uint64(k) <= 18446743536838639615 {
		goto p
	}
	m.StepsLeft = c - 1
	R = Fn1672(m, l0, o, b+56)
	a = m.M
	c = m.StepsLeft
	if R == 0 {
		goto q
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+56))
	t = ap
r:
	if uint64(base.I64_reinterpret_f64(t)&9223372036854775807) < 9218868437227405312 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8488334
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+16, 1)
	a = m.M
	c = m.StepsLeft
q:
	h = 0
	goto b
h:
	n = w
	goto i
j:
	if uint64(j) < 18446743528248705024 {
		goto t
	}
	I = base.F64_convert_i32_s(base.I32_wrap_i64(j))
u:
	s = I
	goto l
t:
	I = base.F64_reinterpret_i64(j)
	goto u
s:
	if uint32(l1) <= 2 {
		goto v
	}
	p = l2 + 32
w:
	l = *(*int64)(unsafe.Add(a, uint32(p)))
	if uint64(l) <= 18446743536838639615 {
		goto x
	}
	m.StepsLeft = c - 1
	S = Fn1672(m, l0, p, b+56)
	a = m.M
	c = m.StepsLeft
	if S == 0 {
		goto y
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+56))
	u = aq
z:
	if uint64(base.I64_reinterpret_f64(u)&9223372036854775807) < 9218868437227405312 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8399302
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+32, 1)
	a = m.M
	c = m.StepsLeft
y:
	h = 0
	goto b
n:
	o = 8637704
	goto o
p:
	if uint64(k) < 18446743528248705024 {
		goto B
	}
	J = base.F64_convert_i32_s(base.I32_wrap_i64(k))
C:
	t = J
	goto r
B:
	J = base.F64_reinterpret_i64(k)
	goto C
A:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = 56
	y = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + x | y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	if uint32(l1) < uint32(y) {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	H = G & -4294967296
	if H == -523986010112 {
		goto e
	}
	if H != -489626271744 {
		goto D
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+92)) = uint32(G)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0 + 24
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	m.StepsLeft = c - 1
	W = Fn7777(m, l0, b+92, b+72)
	a = m.M
	c = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if W != 0 {
		goto e
	}
	e = 0
a:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	h = e
	goto b
v:
	p = 8637704
	goto w
x:
	if uint64(l) < 18446743528248705024 {
		goto E
	}
	K = base.F64_convert_i32_s(base.I32_wrap_i64(l))
F:
	u = K
	goto z
E:
	K = base.F64_reinterpret_i64(l)
	goto F
e:
	v = float64(0)
	L = base.F64_add(base.F64_trunc(s), v)
	N = base.F64_add(base.F64_trunc(t), v)
	O = base.F64_add(base.F64_trunc(u), v)
	m.StepsLeft = c - 1
	Z = Fn7798(m, l0, L, N, O)
	a = m.M
	c = m.StepsLeft
	if Z == 0 {
		goto G
	}
	r = base.I32_trunc_sat_f64_s(O)
	f = base.I32_trunc_sat_f64_s(N)
	g = base.I32_trunc_sat_f64_s(L)
	if uint32(g+271820) < 547580 {
		goto c
	}
	if g < 0 {
		goto H
	}
	if g != 275760 {
		goto d
	}
	if f == 9 {
		goto I
	}
	A = base.B2i32(f < 10)
J:
	if A != 0 {
		goto c
	}
d:
	F = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 753, F, 1)
	a = m.M
	c = m.StepsLeft
	e = F
	goto a
D:
	z = 0
	U = m.G0
	d = U - 16
	m.G0 = d
	m.StepsLeft = c - 1
	q = Fn6416(m, l0, z, l2+40, 25355324)
	a = m.M
	c = m.StepsLeft
	if q != 0 {
		goto K
	}
L:
	m.G0 = d + 16
	e = z
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	m.StepsLeft = c - 1
	Fn1071(m, l0, 53, d)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, q)
	a = m.M
	c = m.StepsLeft
	goto L
G:
	e = 0
	goto a
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = b + 100
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	C = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	D = b + 108
	E = *(*int32)(unsafe.Add(a, uint32(w+l1<<3)))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E != ab {
		goto M
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	af = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	m.StepsLeft = c - 1
	i = Fn6851(m, l0, 25536320, D, b+84)
	a = m.M
	c = m.StepsLeft
	if i != 0 {
		goto N
	}
O:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	e = 0
	goto a
I:
	if 14 <= r {
		goto d
	}
	goto c
P:
	if r <= 18 {
		goto d
	}
	goto c
H:
	if g != -271821 {
		goto d
	}
	if f == 4 {
		goto P
	}
	A = base.B2i32(3 < f)
	goto J
N:
	*(*int64)(unsafe.Add(a, uint32(i+16))) = base.I64_extend_i32_u(f<<8|g<<12|r) | -541165879296
	an = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(i+24))) = an
	ai = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(i) | -498216206336
	e = 1
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	m.StepsLeft = c - 1
	ac = Fn6852(m, l0, b+92, 90, D)
	a = m.M
	c = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ac == 0 {
		goto O
	}
	goto f
	goto f
}
func Fn7940(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, aG, b, aH, I, aI, s, J, K, L, N, aJ, O, aK, P, aL int32
	var Q, R, S, aM, h, aN, aO, T, aP, aQ, aR, aS, l, aT, aU, aV int32
	var U, aW, aX, V, W, aY, aZ, a0, a1, X, Y, a2, a3, a4, Z, aa int32
	var a5, ab, ac, t, a6, a7, a8, ad, ae, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, f, af, bj, i, bk, bl, bm, bn, bo, u, bp, d, n int32
	var bq, br, bs, bt, ag, j, bu, ah, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, v, o, w, x, y, ai, z, e, aj, ak, al, am int32
	var bH, bI, A, an, B, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, ao, ap int32
	var aq, bS, bT int32
	var bU, ar, as, bV, p, C, at, au, D, bW, av, q, r, E, aw, bX int64
	var bY, k, ax, ay, F, az, aA, aB, g, aC, aD, bZ, G, b0, aE, aF int64
	var b1 float64
	_, _ = bk, bI
	H = 0
	aG = m.G0
	b = aG - 144
	m.G0 = b
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(aH-8)))
	bU = *(*int64)(unsafe.Add(a, uint32(I+24)))
	*(*uint32)(unsafe.Add(a, uint32(b)+104)) = uint32(bU)
	b1 = *(*float64)(unsafe.Add(a, uint32(I+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_trunc_sat_f64_s(b1)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25536236
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	s = 3
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	J = b + 92
	K = 1
	L = 11
	N = 255
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aJ == H {
		v = K
		o = s
		w = L
		x = N
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(O)))
	as = ar & -4294967296
	if as == -523986010112 {
		v = K
		o = s
		w = L
		x = N
		goto c
	}
	if as != -498216206336 {
		goto l
	}
	Q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = base.I32_wrap_i64(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	if R == 0 {
		ao = Q
		ap = S
		goto e
	}
	aM = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(aM)
	h = b + 72
	m.StepsLeft = c - 1
	aN = Fn8053(m, l0, h, b+63)
	a = m.M
	c = m.StepsLeft
	if aN == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	aO = Fn8050(m, l0, h, b+76)
	a = m.M
	c = m.StepsLeft
	if aO == 0 {
		goto f
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[18])))
	m.StepsLeft = c - 1
	aS = Fn8046(m, l0, h, aR+1688, b+120)
	a = m.M
	c = m.StepsLeft
	if aS != 0 {
		goto m
	}
n:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
o:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
d:
	aq = 0
p:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	m.G0 = b + 144
	m.StepsLeft = c
	return aq
e:
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	goto d
b:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	goto d
f:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	goto d
c:
	y = b + 112
	ai = b + 96
	z = m.G0
	e = z + -64
	m.G0 = e
	aj = w - 5
	if uint32(aj) < 7 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	m.StepsLeft = c - 1
	aK = Fn6542(m, l0, O, b+112)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8493908
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+16, 2)
	a = m.M
	c = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if P != 0 {
		goto r
	}
s:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = l0 + 12
	ap = aL
	goto e
r:
	m.StepsLeft = c - 1
	Fn1062(m, P)
	a = m.M
	c = m.StepsLeft
	goto s
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	X = b + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	Y = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[18])))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+1800))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(Z) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	aa = 48
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l0 + aa
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a5
	ab = b + 140
	ac = b + 120
	t = b + aa
	a6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ad = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	if ad != 0 {
		goto t
	}
u:
	m.StepsLeft = c - 1
	a9 = Fn6978(m, l0, h, ac, ab, t)
	a = m.M
	c = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	if a9 != 0 {
		goto h
	}
	goto b
i:
	W = 0
	m.StepsLeft = c - 1
	aY = Fn8047(m, l0, V, W, b+56)
	a = m.M
	c = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	if aY == W {
		goto o
	}
	goto g
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if l == 0 {
		goto v
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aV&16 != 0 {
		V = l
		goto i
	}
	m.StepsLeft = c - 1
	U = Fn5955(m, l, l0)
	a = m.M
	c = m.StepsLeft
	if U != 0 {
		V = U
		goto i
	}
	goto n
v:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	goto g
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	af = 1
	bj = m.G0
	i = bj - 16
	m.G0 = i
	if f == 0 {
		u = af
		goto j
	}
	bk = 4
	bl = *(*int32)(unsafe.Add(a, _consts[45]))
	if bl <= f {
		goto w
	}
x:
	if 12 <= uint32(f) {
		goto y
	}
	bn = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bo
	m.StepsLeft = c - 1
	Fn1069(m, l0, 540, i)
	a = m.M
	c = m.StepsLeft
	u = 0
j:
	m.G0 = i + 16
	if u == 0 {
		goto b
	}
	if f == 6 {
		goto z
	}
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	if bV<<32 != -523986010112 {
		goto A
	}
B:
	d = b + 112
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	switch f - 1 {
	case 0, 1, 2, 3, 4, 5:
		goto C
	case 6:
		goto D
	case 7:
		goto k
	case 8:
		goto E
	case 9:
		goto F
	case 10:
		goto G
	default:
	}
	ag = 255
	j = n & ag
	if j == ag {
		goto H
	}
	if j == 0 {
		goto k
	}
	ah = n & 255
	if uint32(ah) <= 3 {
		goto I
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n)
	if uint32(ah) <= 6 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 11
	bx = *(*int32)(unsafe.Add(a, uint32((0-j)<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bx
a:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	v = bz
	o = bG
	w = bA
	x = bB
	goto c
K:
	m.StepsLeft = c - 1
	be = m.T0[ae].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, h, ac, ab, t)
	a = m.M
	c = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	if be == 0 {
		goto b
	}
	goto h
t:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if ae != 0 {
		goto K
	}
	goto u
y:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bm = *(*int32)(unsafe.Add(a, _consts[49]))
	if f <= bm {
		u = af
		goto j
	}
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8422299
	*(*int32)(unsafe.Add(a, uint32(b))) = 8452592
	m.StepsLeft = c - 1
	Fn11038(m, l0, 723, b, 1)
	a = m.M
	c = m.StepsLeft
	goto b
A:
	m.StepsLeft = c - 1
	bp = Fn8288(m, l0, t, J)
	a = m.M
	c = m.StepsLeft
	if bp == 0 {
		goto b
	}
	goto B
k:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967304
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(by)
	goto a
C:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967307
	bt = 9
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bt)
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967306
	bs = 6
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bs)
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967305
	br = 3
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(br)
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967303
	bq = 254
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bq)
	goto a
H:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967307
	bu = 255
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bu)
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 9
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n)
	bv = *(*int32)(unsafe.Add(a, uint32((3-j)<<2)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bv
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 10
	bw = *(*int32)(unsafe.Add(a, uint32((6-j)<<2)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bw
	goto a
L:
	m.StepsLeft = c - 1
	B = Fn8294(m, l0, y, J, x)
	a = m.M
	c = m.StepsLeft
	if B != 0 {
		goto M
	}
N:
	aq = base.B2i32(B != 0)
	goto p
O:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8602406
	base.Wasm_trap_unreachable()
	for {
	}
q:
	p = *(*int64)(unsafe.Add(a, uint32(ai)))
	C = 1000000000
	at = p * C
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	au = at + base.I64_extend_i32_s(ak)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = au
	D = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(base.B2i32(uint64(au) < uint64(at))) + (base.I64_extend_i32_s(ak>>31) + p>>63&-1000000000 + int64(uint64(int64(uint64(p)>>(uint(D)%64))*C+int64(uint64(p&4294967295*C)>>(uint(D)%64)))>>(uint(D)%64)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	bW = *(*int64)(unsafe.Add(a, uint32(aj<<3)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(e))) = bW * base.I64_extend_i32_u(v)
	if 9 <= uint32(o) {
		goto O
	}
	al = z + -32
	am = z + -48
	bH = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[44])))
	m.StepsLeft = c - 1
	Fn8051(m, al, am, e, bH)
	a = m.M
	c = m.StepsLeft
	av = 0
	q = *(*int64)(unsafe.Add(a, uint32(e)))
	r = *(*int64)(unsafe.Add(a, uint32(e)+32))
	E = q * r
	if E != av {
		goto P
	}
	aw = av
Q:
	bX = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bY = *(*int64)(unsafe.Add(a, uint32(e)+40))
	k = 32
	ax = int64(uint64(q) >> (uint(k) % 64))
	ay = int64(uint64(r) >> (uint(k) % 64))
	F = 4294967295
	az = q & F
	aA = r & F
	aB = int64(uint64(az*aA)>>(uint(k)%64)) + az*ay
	g = bX*r + q*bY + ax*ay + int64(uint64(aB)>>(uint(k)%64)) + int64(uint64(aA*ax+aB&F)>>(uint(k)%64))
	bI = base.B2i32(g < 0)
	if g < 0 {
		goto R
	}
	aC = g
S:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aC
	if g < 0 {
		goto T
	}
	aD = E
U:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aD
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 1000000000
	m.StepsLeft = c - 1
	Fn4374(m, al, am, e)
	a = m.M
	c = m.StepsLeft
	bZ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	G = g >> 63
	b0 = *(*int64)(unsafe.Add(a, uint32(e)+48))
	aE = G ^ b0 - G
	A = base.I32_wrap_i64(aE)
	if A < 0 {
		goto V
	}
	an = A
W:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = an
	aF = 63
	*(*int64)(unsafe.Add(a, uint32(y))) = G ^ bZ + int64(uint64(g)>>(uint(aF)%64)) + aE<<32>>(uint(aF)%64)
	m.G0 = e - -64
	goto L
P:
	aw = -1
	goto Q
R:
	aC = aw - g
	goto S
T:
	aD = 0 - E
	goto U
V:
	an = A + 1000000000
	goto W
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bJ-16))) = base.I64_extend_i32_u(B) | -489626271744
	goto N
}
func Fn7968(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aq, b, ar, J, K, B, as, q, at, au, C, L, av, N, aw, n int32
	var O, ax, o, P, ay, i, Q, az, p, aA, D, E, aB, aC, R, S int32
	var aD, T, U, aE, f, aF, V, aG, W, X, aH, aI, aJ, Y, aK, F int32
	var aL, e, aM, d, g, G, Z, aa, ab, ac, h, r, aN, s, ad, ae int32
	var af, aO, aP, aQ, t, aR, j, u, ag, ah, ai, aS, aT, H, aU, v int32
	var aV, aW, aX, aj, w, aY, I, aZ, a0, ak, x, a1, a2, al, a3, a4 int32
	var y, a5, a6, a7, a8 int32
	var a9, am, z, k, A, l, an, ao, ap, ba, bb, bc int64
	aq = m.G0
	b = aq - 448
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = 8
	K = *(*int32)(unsafe.Add(a, uint32(ar-J)))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 25536256
	B = *(*int32)(unsafe.Add(a, uint32(K+16)))
	a9 = *(*int64)(unsafe.Add(a, uint32(K+24)))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 408 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a9
	q = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = B & 255
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = B >> 12
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = int32(uint32(B)>>(uint(J)%32)) & 15
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if au != 0 {
		goto o
	}
	C = 8637704
p:
	am = *(*int64)(unsafe.Add(a, uint32(C)))
	if am&-4294967296 != -498216206336 {
		goto q
	}
	n = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = n
	O = base.I32_wrap_i64(am)
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = O
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 396
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ax
	o = 0
	if O == o {
		y = o
		goto h
	}
	P = b + 404
	m.StepsLeft = c - 1
	ay = Fn8058(m, l0, P)
	a = m.M
	c = m.StepsLeft
	if ay == 0 {
		y = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 25536196
	i = b + 280
	Q = 0
	base.MemoryFill(m, i, Q, int32(112))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 264 | 4
	z = -1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = z
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = az
	p = b + 440
	m.StepsLeft = c - 1
	aA = Fn7794(m, l0, p, b+424, Q, i)
	a = m.M
	c = m.StepsLeft
	if aA != 0 {
		goto r
	}
	al = o
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	y = al
h:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	m.G0 = b + 448
	m.StepsLeft = c
	return y
o:
	C = at
	goto p
q:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = L
	m.StepsLeft = c - 1
	av = Fn6542(m, l0, C, b+264)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8488466
	*(*int32)(unsafe.Add(a, uint32(b))) = 8515992
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	if N != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = l0 + 12
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 396
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = aw
	y = L
	goto h
t:
	m.StepsLeft = c - 1
	Fn1062(m, N)
	a = m.M
	c = m.StepsLeft
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25536196
	D = b + 152
	E = 0
	base.MemoryFill(m, D, E, int32(112))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 136 | 4
	A = -1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aB
	m.StepsLeft = c - 1
	aC = Fn7820(m, l0, p, P, 8577, E, 1, D)
	a = m.M
	c = m.StepsLeft
	if aC == E {
		x = o
		goto b
	}
	R = b + 24
	m.StepsLeft = c - 1
	Fn7822(m, R, p, i, D)
	a = m.M
	c = m.StepsLeft
	base.MemoryCopy(m, i, R, int32(108))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aD) < 2 {
		F = S
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(T)+8))
	ao = an & -4294967296
	if ao == -523986010112 {
		F = 0
		goto k
	}
	if ao != -498216206336 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	W = base.I32_wrap_i64(an)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	if W == 0 {
		ak = X
		goto l
	}
	m.StepsLeft = c - 1
	aH = Fn8036(m, l0, b+32, b+20)
	a = m.M
	c = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	Y = 0
	if aH == Y {
		x = Y
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = aK
k:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24 | 4
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25536256
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
	e = b + 40
	aM = m.G0
	d = aM - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	G = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if G == 0 {
		goto w
	}
	if g&384 == 0 {
		h = 8519562
		goto a
	}
	if g&1 == 0 {
		h = 8399302
		goto a
	}
	Z = G & 255
	if uint32(Z-5) < 11 {
		goto m
	}
	switch Z - 1 {
	case 0, 2:
		goto m
	case 1, 3:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	al = x
	goto s
l:
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	x = 0
	goto b
v:
	U = 0
	aE = m.G0
	f = aE - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	m.StepsLeft = c - 1
	aF = Fn6542(m, l0, T+8, f+12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8488466
	*(*int32)(unsafe.Add(a, uint32(f))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, f)
	a = m.M
	c = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	if V != 0 {
		goto y
	}
z:
	m.G0 = f + 16
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = aG
	goto l
y:
	m.StepsLeft = c - 1
	Fn1062(m, V)
	a = m.M
	c = m.StepsLeft
	goto z
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	x = I
	goto b
A:
	if t == 0 {
		goto B
	}
	aR = m.G0
	j = aR - 16
	m.G0 = j
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(u+271820) < 547580 {
		goto c
	}
	if u < 0 {
		goto C
	}
	if u != 275760 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ah == 9 {
		goto D
	}
	ai = base.B2i32(ah < 10)
E:
	if ai != 0 {
		goto c
	}
d:
	aj = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 753, aj)
	a = m.M
	c = m.StepsLeft
	w = aj
n:
	m.G0 = j + 16
	if w == 0 {
		I = 0
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aY-16))) = base.I64_extend_i32_u(w) | -498216206336
	I = 1
	goto i
e:
	m.G0 = d + 16
	goto A
j:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = c - 1
	aN = Fn7796(m, l0, G, i, F, d+4)
	a = m.M
	c = m.StepsLeft
	if aN == r {
		t = r
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(s+271820) < 547580 {
		goto f
	}
	if s < 0 {
		goto F
	}
	if s != 275760 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae == 9 {
		goto G
	}
	af = base.B2i32(ae < 10)
H:
	if af != 0 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 753, 0)
	a = m.M
	c = m.StepsLeft
	t = r
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	m.StepsLeft = c - 1
	Fn1069(m, l0, 745, d)
	a = m.M
	c = m.StepsLeft
	t = 0
	goto e
w:
	if g&8192 == 0 {
		h = 8464644
		goto a
	}
	if g&1 == 0 {
		h = 8399302
		goto a
	}
	if g&384 != 0 {
		goto j
	}
	h = 8488334
	goto a
m:
	aa = 2
	ab = g & aa
	if int32(uint32(ab)>>1) != int32(uint32(g&4)>>(uint(aa)%32)) {
		goto I
	}
	if g&8196 != 0 {
		goto j
	}
	h = 8464920
	goto a
x:
	if g&8192 != 0 {
		goto j
	}
	h = 8464644
	goto a
I:
	if ab != 0 {
		goto J
	}
	ac = 8536996
K:
	h = ac
	goto a
J:
	ac = 8464920
	goto K
f:
	ba = *(*int64)(unsafe.Add(a, uint32(p)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aQ
	bb = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(e))) = bb
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ba
	t = 1
	goto e
G:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 14 <= aP {
		goto g
	}
	goto f
L:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aO <= 18 {
		goto g
	}
	goto f
F:
	if s != -271821 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad == 4 {
		goto L
	}
	af = base.B2i32(3 < ad)
	goto H
B:
	I = 0
	goto i
c:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	aU = 45
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(aU)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	m.StepsLeft = c - 1
	v = Fn6851(m, l0, 25536320, 8637760, j)
	a = m.M
	c = m.StepsLeft
	if v == H {
		w = H
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(v+16))) = base.I64_extend_i32_u(aV|(aW<<8|aX<<12)) | -541165879296
	bc = *(*int64)(unsafe.Add(a, uint32(b+56)))
	*(*int64)(unsafe.Add(a, uint32(v+24))) = bc
	w = v
	goto n
D:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 14 <= aT {
		goto d
	}
	goto c
M:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aS <= 18 {
		goto d
	}
	goto c
C:
	if u != -271821 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ag == 4 {
		goto M
	}
	ai = base.B2i32(3 < ag)
	goto E
}
func Fn8280(m *base.Module, l0 int32) int32 {
	var U uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cS, c, aQ, l, d, A, n, j, aR, cT, cU, aS, aT, cV, cW int32
	var aU, aV, cX, cY, cZ, B, c0, aW, c1, c2, aX, aY, c3, c4, aZ, V int32
	var c5, f, a0, a1, c6, c7, W, C, a2, c8, a3, a4, D, c9, a5, a6 int32
	var a7, a8, X, Y, Z, aa, ab, da, ac, E, db, ad, ae, dc, dd, af int32
	var a9, ba, de, bb, o, u, F, df, bc, bd, be, G, H, bf, bg, ag int32
	var bh, ah, bi, bj, bk, ai, bl, aj, ak, bm, bn, al, bo, am, an, dg int32
	var h, dh, v, w, bp, di, bq, I, br, bs, bt, ao, bu, bv, bw, bx int32
	var dj, dk, by, bz, bA, bB, ap, aq, ar, bC, dl, dm, bD, bE, bF, bG int32
	var dn, do, as, dp, dq, dr, ds, s, bH, p, e, J, q, k, bI, dt int32
	var du, bJ, bK, dv, dw, bL, bM, dx, dy, dz, K, dA, bN, dB, dC, bO int32
	var bP, dD, dE, bQ, at, dF, bR, dG, dH, dI, g, bS, bT, dJ, dK, bU int32
	var dL, dM, dN, au, L, bV, dO, bW, bX, N, dP, bY, bZ, b0, b1, av int32
	var aw, ax, ay, az, dQ, aA, O, dR, aB, aC, P, b2, aD, b3, Q, b4 int32
	var dS, dT, b5, b6, dU, dV, b7, R, dW, dX, dY, b8, b9, ca, S, cb int32
	var aE, cc, cd, aF, ce, cf, cg, aG, ch, ci, cj, aH, ck, cl, cm, aI int32
	var dZ, i, d0, x, y, cn, d1, co, T, cp, cq, cr, aJ, cs, ct, cu int32
	var cv, d2, d3, cw, cx, cy, cz, aK, aL, aM, cA, d4, d5, cB, cC, cD int32
	var cE, d6, d7, aN, d8, d9, ea, eb, t, cF, ec, ed, ee, r, ef, eg int32
	var eh, ei, cG, cH, ej, ek, cI, el, em, cJ, en, eo, cK, ep, eq, er int32
	var es, aO, et, eu, cL, ev, cM, ew, ex, cN, ey, ez, cO, eA, eB, eC int32
	var eD, aP, eE, eF, cP, eG int32
	var cQ, eH, cR, eI int64
	_, _, _, _, _, _ = db, dR, et, ev, eE, eG
	z = 0
	cS = m.G0
	c = cS - 112
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 137438953472
	aQ = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aQ
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if d == z {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	n = *(*int32)(unsafe.Add(a, uint32(l)+788))
	if n == 0 {
		goto v
	}
	aU = A + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if aV == 0 {
		goto w
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	cZ = Fn1015(m, cX, cY)
	a = m.M
	b = m.StepsLeft
	if cZ != 0 {
		goto x
	}
	aX = aU
y:
	aY = aX - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
d:
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+788))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = c4 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ == 0 {
		goto z
	}
A:
	V = c3
B:
	if V != 0 {
		goto C
	}
	f = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	a0 = Fn1044(m, f)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto D
	}
	a1 = f + 24
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if c6 != 0 {
		goto E
	}
F:
	m.StepsLeft = b - 1
	c7 = Fn6471(m, a1, c+48)
	a = m.M
	b = m.StepsLeft
	W = 0
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = C & 128
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a3 = C & 15
	if a3 == W {
		Y = W
		Z = W
		goto e
	}
	a4 = m.G1
	D = a4 + 52
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if c9 != a5&1073741823 {
		ad = 63
		goto f
	}
	if C&3 != 1 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if a6 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a6 - 1
	ae = 0
G:
	if ae != 0 {
		goto H
	}
	if c7 != 0 {
		goto k
	}
I:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	cG = z
J:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aQ != cH {
		goto K
	}
L:
	m.G0 = c + 112
	m.StepsLeft = b
	return cG
l:
	cM = 8530192
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew+40)))
	m.StepsLeft = b - 1
	cN = Fn927(m, ex)
	a = m.M
	b = m.StepsLeft
	ey = *(*int32)(unsafe.Add(a, _consts[52]))
	if ey < 0 {
		goto M
	}
	m.StepsLeft = b - 1
	ez = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cO = ez
N:
	eA = *(*int32)(unsafe.Add(a, _consts[53]))
	eB = *(*int32)(unsafe.Add(a, _consts[54]))
	eC = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if eC == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	eD = Fn1018(m, cM)
	a = m.M
	b = m.StepsLeft
	aP = 25925896
	m.StepsLeft = b - 1
	eE = Fn985(m, cM, eD, 1, aP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aP)
	a = m.M
	b = m.StepsLeft
O:
	m.StepsLeft = b - 1
	eF = Fn1018(m, cN)
	a = m.M
	b = m.StepsLeft
	cP = 25925896
	m.StepsLeft = b - 1
	eG = Fn985(m, cN, eF, 1, cP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[54])) = eB
	*(*int32)(unsafe.Add(a, _consts[53])) = eA
	if base.B2i32(cO == 0) == 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cI = 8530256
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el+40)))
	m.StepsLeft = b - 1
	cJ = Fn927(m, em)
	a = m.M
	b = m.StepsLeft
	en = *(*int32)(unsafe.Add(a, _consts[52]))
	if en < 0 {
		goto R
	}
	m.StepsLeft = b - 1
	eo = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	cK = eo
S:
	ep = *(*int32)(unsafe.Add(a, _consts[53]))
	eq = *(*int32)(unsafe.Add(a, _consts[54]))
	er = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if er == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	es = Fn1018(m, cI)
	a = m.M
	b = m.StepsLeft
	aO = 25925896
	m.StepsLeft = b - 1
	et = Fn985(m, cI, es, 1, aO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aO)
	a = m.M
	b = m.StepsLeft
T:
	m.StepsLeft = b - 1
	eu = Fn1018(m, cJ)
	a = m.M
	b = m.StepsLeft
	cL = 25925896
	m.StepsLeft = b - 1
	ev = Fn985(m, cJ, eu, 1, cL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, cL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[54])) = eq
	*(*int32)(unsafe.Add(a, _consts[53])) = ep
	if base.B2i32(cK == 0) == 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ek = m.G1
	*(*int32)(unsafe.Add(a, uint32(ek+40))) = aC
	goto l
X:
	ej = m.G1
	*(*int32)(unsafe.Add(a, uint32(ej+40))) = bS
	goto m
k:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = af
	a9 = 24
	ba = l0 + a9
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ba
	de = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = de
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + a9
	bb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 36
	u = *(*int32)(unsafe.Add(a, uint32(c)+52))
	F = o + 7312
	m.StepsLeft = b - 1
	df = Fn7720(m, F, l0)
	a = m.M
	b = m.StepsLeft
	if df == af {
		r = z
		goto a
	}
	bc = c + 32
	bd = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = u
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(be)
	if bb != 0 {
		goto Y
	}
	G = be
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = G
	H = 0
	if u == H {
		am = H
		goto n
	}
	bf = 0
	if u != 1 {
		goto aa
	}
	bm = H
	bn = bf
ab:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bn+G))))
	if uint32((al-97)&255) < 26 {
		goto ac
	}
	bo = al
ad:
	am = (bo&255 ^ base.I32_rotl(bm, int32(5))) * -1640531527
n:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = am
	an = c + 92
	dg = m.G0
	h = dg - 16
	m.G0 = h
	dh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	if dh == 0 {
		goto ae
	}
	v = 1
	w = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58])))
	bp = -2
	di = *(*int32)(unsafe.Add(a, uint32(an)+16))
	bq = di * -1640531527
	if uint32(bq) <= uint32(v) {
		goto af
	}
	I = bq & bp
ag:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[59]))))
	bs = int32(uint32(I) >> (uint(br) % 32))
	bt = bs << 2
	ao = *(*int32)(unsafe.Add(a, uint32(w+bt)))
	if ao == 0 {
		s = v
		goto b
	}
	bu = 32 - br
	if w != 0 {
		goto ah
	}
	bv = 0
ai:
	bw = w + bv<<2
	if I == ao&-2 {
		goto aj
	}
ak:
	by = -1
	bz = int32(int64(by<<(uint(bu)%32)) ^ int64(by))
	bA = bz & (bs + 1)
	bB = *(*int32)(unsafe.Add(a, uint32(w+bA<<2)))
	if bB == 0 {
		s = v
		goto b
	}
	ap = bB
	aq = bA
	ar = 2
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == ap&-2 {
		goto am
	}
an:
	bD = (aq + ar) & bz
	bE = *(*int32)(unsafe.Add(a, uint32(w+bD<<2)))
	if bE != 0 {
		ap = bE
		aq = bD
		ar = ar + 1
		goto al
	}
	s = v
b:
	m.G0 = h + 16
	if s == 0 {
		r = z
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bH != 0 {
		r = bH
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e = *(*int32)(unsafe.Add(a, uint32(p)+60))
	if e == 0 {
		goto ao
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
	q = *(*int32)(unsafe.Add(a, uint32(p)+788))
	if q == 0 {
		goto ap
	}
	bL = J + 2
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if bM == 0 {
		goto aq
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	dz = Fn1015(m, dx, dy)
	a = m.M
	b = m.StepsLeft
	if dz != 0 {
		goto ar
	}
	bO = bL
as:
	bP = bO - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	if bP != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
g:
	dD = *(*int32)(unsafe.Add(a, uint32(p)+788))
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	bQ = dE - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ == 0 {
		goto at
	}
au:
	at = dD
av:
	if at != 0 {
		goto aw
	}
	g = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	bS = Fn1044(m, g)
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		goto X
	}
	bT = g + 24
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if dJ != 0 {
		goto ax
	}
ay:
	m.StepsLeft = b - 1
	dK = Fn6464(m, bT)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(bU)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+32))
	m.StepsLeft = b - 1
	dN = m.T0[dM].(func(*base.Module, int32) int32)(m, bU)
	a = m.M
	b = m.StepsLeft
	au = 0
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	bV = L & 128
	dO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bW = L & 15
	if bW == au {
		aw = au
		ax = au
		goto h
	}
	bX = m.G1
	N = bX + 52
	dP = *(*int32)(unsafe.Add(a, uint32(N)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dP != bY&1073741823 {
		aB = 63
		goto i
	}
	if L&3 != 1 {
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bZ == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bZ - 1
	aC = 0
az:
	if aC != 0 {
		goto W
	}
	P = dN
aA:
	b2 = 3600000
	aD = base.I32_div_s(P, b2)
	if P-aD*b2 != 0 {
		goto p
	}
	b3 = aD >> 31
	Q = aD ^ b3 - b3
	if 23 < uint32(Q) {
		goto p
	}
	b4 = 0
	dS = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(c)+15)) = dS
	dT = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dT
	if P < b4 {
		goto aB
	}
	b5 = 45
aC:
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(b5)
	if uint32(Q) < 10 {
		goto aD
	}
	b6 = 10
	dU = base.I32_div_u_s(Q&255, b6)
	dV = dU | 48
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(dV)
	b7 = c + 21
	R = b6
aE:
	dW = base.I32_rem_u_s(Q&255, int32(10))
	dX = dW | 48
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(dX)
	m.StepsLeft = b - 1
	dY = Fn7720(m, F, l0)
	a = m.M
	b = m.StepsLeft
	if dY == 0 {
		r = b4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = R
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(b8)
	b9 = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = b9
	ca = 0
	S = b9
	cb = R & 10
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(S+1))))
	if uint32((aE-97)&255) < 26 {
		goto aG
	}
	cc = aE
aH:
	cd = 255
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if uint32((aF-97)&cd) < 26 {
		goto aI
	}
	ce = aF
aJ:
	cf = 5
	cg = -1640531527
	aG = (cc&cd ^ base.I32_rotl((ce&255^base.I32_rotl(ca, cf))*cg, cf)) * cg
	ch = 2
	ci = S + ch
	cj = cb - ch
	if cj != 0 {
		ca = aG
		S = ci
		cb = cj
		goto aF
	}
	if R&b8 != 0 {
		goto aK
	}
	cl = aG
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cl
	cm = 0
	aI = c + 92
	dZ = m.G0
	i = dZ - 16
	m.G0 = i
	d0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	if d0 == cm {
		goto aM
	}
	x = 1
	y = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58])))
	cn = -2
	d1 = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	co = d1 * -1640531527
	if uint32(co) <= uint32(x) {
		goto aN
	}
	T = co & cn
aO:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[59]))))
	cq = int32(uint32(T) >> (uint(cp) % 32))
	cr = cq << 2
	aJ = *(*int32)(unsafe.Add(a, uint32(y+cr)))
	if aJ == 0 {
		t = x
		goto c
	}
	cs = 32 - cp
	if y != 0 {
		goto aP
	}
	ct = 0
aQ:
	cu = y + ct<<2
	if T == aJ&-2 {
		goto aR
	}
aS:
	cw = -1
	cx = int32(int64(cw<<(uint(cs)%32)) ^ int64(cw))
	cy = cx & (cq + 1)
	cz = *(*int32)(unsafe.Add(a, uint32(y+cy<<2)))
	if cz == 0 {
		t = x
		goto c
	}
	aK = cz
	aL = cy
	aM = 2
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == aK&-2 {
		goto aU
	}
aV:
	cB = (aL + aM) & cx
	cC = *(*int32)(unsafe.Add(a, uint32(y+cB<<2)))
	if cC != 0 {
		aK = cC
		aL = cB
		aM = aM + 1
		goto aT
	}
	t = x
c:
	m.G0 = i + 16
	if t == 0 {
		r = cm
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cF != 0 {
		r = cF
		goto a
	}
p:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[18])))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+1972))
	r = ee
a:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei
	cG = r
	goto J
H:
	dd = m.G1
	*(*int32)(unsafe.Add(a, uint32(dd+40))) = ae
	goto l
D:
	dc = m.G1
	*(*int32)(unsafe.Add(a, uint32(dc+40))) = a0
	goto m
u:
	V = 0
	goto B
w:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8603486
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	j = Fn1061(m, 160)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(j)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 86400
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 3
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(j)+132)) = cQ
	eH = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(j)+140)) = eH
	cT = int32(*(*uint16)(unsafe.Add(a, _consts[63])))
	*(*uint16)(unsafe.Add(a, uint32(j)+148)) = uint16(cT)
	*(*int64)(unsafe.Add(a, uint32(j)+152)) = cQ
	m.StepsLeft = b - 1
	Fn6460(m, j)
	a = m.M
	b = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = cU - aR
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS == 0 {
		goto aX
	}
aY:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+788))
	*(*int32)(unsafe.Add(a, uint32(l)+788)) = j
	if aT == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	cV = Fn6462(m, aT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cV)
	a = m.M
	b = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, uint32(l)+788))
	if cW != 0 {
		goto d
	}
aZ:
	m.StepsLeft = b - 1
	Fn6691(m, 8469150)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(l)+788)) = 0
	goto aZ
aX:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto aY
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 3
	B = *(*int32)(unsafe.Add(a, uint32(n)+128))
	*(*int32)(unsafe.Add(a, uint32(n)+128)) = d
	if B == 0 {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(B)))
	aW = c0 - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
q:
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c1 + 1
	m.StepsLeft = b - 1
	Fn6460(m, n)
	a = m.M
	b = m.StepsLeft
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = c2
	goto y
z:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto A
C:
	m.StepsLeft = b - 1
	c5 = Fn6471(m, V, c+48)
	a = m.M
	b = m.StepsLeft
	if c5 == 0 {
		goto I
	}
	goto k
E:
	m.StepsLeft = b - 1
	Fn6461(m, a1)
	a = m.M
	b = m.StepsLeft
	goto F
f:
	ae = ad
	goto G
e:
	aa = f + 4
a0:
	U++
	if U&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	da = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aa))), base.Ui32(ab), base.Ui32(Y)))
	if ab != da {
		goto a0
	}
	ac = 0
	if base.B2i32(a3 == ac)|base.B2i32(a2 == ac) == ac {
		goto a1
	}
a2:
	E = 0
	if base.B2i32(c8 == E)&base.B2i32(E <= ab) != 0 {
		ad = E
		goto f
	}
	db = base.AtomicNotify(m, aa, int32(0), int32(1))
	ad = E
	goto f
j:
	if a2 != 0 {
		goto a3
	}
a4:
	a7 = a5 << 1 & (C << 29) >> 31 & 2147483647
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(a8))) = X
	if X == a4+124 {
		Y = a7
		Z = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(X-4))) = a8
	Y = a7
	Z = D
	goto e
a3:
	*(*int32)(unsafe.Add(a, uint32(D)+80)) = f + 16
	goto a4
a1:
	*(*int32)(unsafe.Add(a, uint32(Z)+80)) = 0
	goto a2
Y:
	G = bb
	goto Z
aa:
	bg = H
	ag = bf
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = ag + G
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if uint32((ah-97)&255) < 26 {
		goto a6
	}
	bi = ah
a7:
	bj = 255
	bk = 5
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bh+1))))
	if uint32((ai-97)&bj) < 26 {
		goto a8
	}
	bl = ai
a9:
	aj = (base.I32_rotl((bi&bj^base.I32_rotl(bg, bk))*-1640531527, bk) ^ bl&255) * -1640531527
	ak = ag + 2
	if u&-2 != ak {
		bg = aj
		ag = ak
		goto a5
	}
	if u&1 == 0 {
		am = aj
		goto n
	}
	bm = aj
	bn = ak
	goto ab
a6:
	bi = ah - 32
	goto a7
a8:
	bl = ai - 32
	goto a9
ac:
	bo = al - 32
	goto ad
ae:
	s = 1
	goto b
af:
	I = bp
	goto ag
ah:
	bv = int32(1) << (uint(bu) % 32)
	goto ai
r:
	if uint32(bF) < 2 {
		s = v
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = do
	m.StepsLeft = b - 1
	as = Fn7721(m, F, l0, h+12)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto ba
	}
bb:
	dr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ds
	s = base.B2i32(as != 0)
	goto b
aj:
	bx = bt + bw
	dj = *(*int32)(unsafe.Add(a, uint32(bx)))
	m.StepsLeft = b - 1
	dk = Fn7719(m, dj, an)
	a = m.M
	b = m.StepsLeft
	if dk != 0 {
		bF = ao
		bG = bx
		goto r
	}
	goto ak
am:
	bC = bw + aq<<2
	dl = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.StepsLeft = b - 1
	dm = Fn7719(m, dl, an)
	a = m.M
	b = m.StepsLeft
	if dm != 0 {
		bF = ap
		bG = bC
		goto r
	}
	goto an
ba:
	dp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn3402(m, l0, dp)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(bd))) = dq
	*(*int32)(unsafe.Add(a, uint32(bc))) = as
	goto bb
ao:
	at = 0
	goto av
aq:
	*(*int32)(unsafe.Add(a, _consts[16])) = 8603486
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.StepsLeft = b - 1
	k = Fn1061(m, 160)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(k)+128)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 86400
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 3
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(k)+132)) = cR
	eI = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(k)+140)) = eI
	dt = int32(*(*uint16)(unsafe.Add(a, _consts[63])))
	*(*uint16)(unsafe.Add(a, uint32(k)+148)) = uint16(dt)
	*(*int64)(unsafe.Add(a, uint32(k)+152)) = cR
	m.StepsLeft = b - 1
	Fn6460(m, k)
	a = m.M
	b = m.StepsLeft
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	bJ = du - bI
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ == 0 {
		goto bd
	}
be:
	bK = *(*int32)(unsafe.Add(a, uint32(p)+788))
	*(*int32)(unsafe.Add(a, uint32(p)+788)) = k
	if bK == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	dv = Fn6462(m, bK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, dv)
	a = m.M
	b = m.StepsLeft
	dw = *(*int32)(unsafe.Add(a, uint32(p)+788))
	if dw != 0 {
		goto g
	}
bf:
	m.StepsLeft = b - 1
	Fn6691(m, 8469150)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(p)+788)) = 0
	goto bf
bd:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto be
ar:
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 3
	K = *(*int32)(unsafe.Add(a, uint32(q)+128))
	*(*int32)(unsafe.Add(a, uint32(q)+128)) = e
	if K == 0 {
		goto s
	}
	dA = *(*int32)(unsafe.Add(a, uint32(K)))
	bN = dA - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	if bN != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
s:
	dB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = dB + 1
	m.StepsLeft = b - 1
	Fn6460(m, q)
	a = m.M
	b = m.StepsLeft
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	bO = dC
	goto as
at:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto au
aw:
	m.StepsLeft = b - 1
	dF = Fn6464(m, at)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(bR)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+32))
	m.StepsLeft = b - 1
	dI = m.T0[dH].(func(*base.Module, int32) int32)(m, bR)
	a = m.M
	b = m.StepsLeft
	P = dI
	goto aA
ax:
	m.StepsLeft = b - 1
	Fn6461(m, bT)
	a = m.M
	b = m.StepsLeft
	goto ay
i:
	aC = aB
	goto az
h:
	ay = g + 4
bg:
	U++
	if U&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	dQ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ay))), base.Ui32(az), base.Ui32(aw)))
	if az != dQ {
		goto bg
	}
	aA = 0
	if base.B2i32(bW == aA)|base.B2i32(bV == aA) == aA {
		goto bh
	}
bi:
	O = 0
	if base.B2i32(dO == O)&base.B2i32(O <= az) != 0 {
		aB = O
		goto i
	}
	dR = base.AtomicNotify(m, ay, int32(0), int32(1))
	aB = O
	goto i
o:
	if bV != 0 {
		goto bj
	}
bk:
	b0 = bY << 1 & (L << 29) >> 31 & 2147483647
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b1))) = av
	if av == bX+124 {
		aw = b0
		ax = N
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(av-4))) = b1
	aw = b0
	ax = N
	goto h
bj:
	*(*int32)(unsafe.Add(a, uint32(N)+80)) = g + 16
	goto bk
bh:
	*(*int32)(unsafe.Add(a, uint32(ax)+80)) = 0
	goto bi
aB:
	b5 = 43
	goto aC
aD:
	b7 = c + 20
	R = 9
	goto aE
aG:
	cc = aE - 32
	goto aH
aI:
	ce = aF - 32
	goto aJ
aK:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if uint32((aH-97)&255) < 26 {
		goto bl
	}
	ck = aH
bm:
	cl = (ck&255 ^ base.I32_rotl(aG, int32(5))) * -1640531527
	goto aL
bl:
	ck = aH - 32
	goto bm
aM:
	t = 1
	goto c
aN:
	T = cn
	goto aO
aP:
	ct = int32(1) << (uint(cs) % 32)
	goto aQ
t:
	if uint32(cD) < 2 {
		t = x
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d7
	m.StepsLeft = b - 1
	aN = Fn7721(m, F, l0, i+12)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto bn
	}
bo:
	ea = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(ea))) = eb
	t = base.B2i32(aN != 0)
	goto c
aR:
	cv = cr + cu
	d2 = *(*int32)(unsafe.Add(a, uint32(cv)))
	m.StepsLeft = b - 1
	d3 = Fn7719(m, d2, aI)
	a = m.M
	b = m.StepsLeft
	if d3 != 0 {
		cD = aJ
		cE = cv
		goto t
	}
	goto aS
aU:
	cA = cu + aL<<2
	d4 = *(*int32)(unsafe.Add(a, uint32(cA)))
	m.StepsLeft = b - 1
	d5 = Fn7719(m, d4, aI)
	a = m.M
	b = m.StepsLeft
	if d5 != 0 {
		cD = aK
		cE = cA
		goto t
	}
	goto aV
bn:
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	Fn3402(m, l0, d8)
	a = m.M
	b = m.StepsLeft
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(bd))) = d9
	*(*int32)(unsafe.Add(a, uint32(bc))) = aN
	goto bo
K:
	m.StepsLeft = b - 1
	Fn1062(m, cH)
	a = m.M
	b = m.StepsLeft
	goto L
R:
	cK = 0
	goto S
U:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto V
M:
	cO = 0
	goto N
P:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto Q
}
func Fn8580(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aB, aC, aD, c, d, e, f, g, h, i, j, k, l, n, o, p int32
	var q, r, s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	_ = aC
	aB = int32(*(*uint8)(unsafe.Add(b, _consts[64])))
	if aB != 0 {
		m.StepsLeft = a - 1
		aC = Fn8674(m, 25955128)
		b = m.M
		a = m.StepsLeft
		aD = 0
		*(*uint8)(unsafe.Add(b, _consts[64])) = uint8(aD)
	} else {
	}
	c = *(*int32)(unsafe.Add(b, _consts[65]))
	if c == 0 {
	} else {
		m.StepsLeft = a - 1
		d = Fn8674(m, c)
		b = m.M
		a = m.StepsLeft
		if d == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, d)
			b = m.M
			a = m.StepsLeft
		}
	}
	e = 0
	*(*int32)(unsafe.Add(b, _consts[65])) = e
	f = *(*int32)(unsafe.Add(b, _consts[66]))
	if f == e {
	} else {
		m.StepsLeft = a - 1
		g = Fn8674(m, f)
		b = m.M
		a = m.StepsLeft
		if g == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, g)
			b = m.M
			a = m.StepsLeft
		}
	}
	h = 0
	*(*int32)(unsafe.Add(b, _consts[66])) = h
	i = *(*int32)(unsafe.Add(b, _consts[67]))
	if i == h {
	} else {
		m.StepsLeft = a - 1
		j = Fn8674(m, i)
		b = m.M
		a = m.StepsLeft
		if j == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, j)
			b = m.M
			a = m.StepsLeft
		}
	}
	k = 0
	*(*int32)(unsafe.Add(b, _consts[67])) = k
	l = *(*int32)(unsafe.Add(b, _consts[68]))
	if l == k {
	} else {
		m.StepsLeft = a - 1
		n = Fn8674(m, l)
		b = m.M
		a = m.StepsLeft
		if n == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, n)
			b = m.M
			a = m.StepsLeft
		}
	}
	o = 0
	*(*int32)(unsafe.Add(b, _consts[68])) = o
	p = *(*int32)(unsafe.Add(b, _consts[69]))
	if p == o {
	} else {
		m.StepsLeft = a - 1
		q = Fn8674(m, p)
		b = m.M
		a = m.StepsLeft
		if q == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, q)
			b = m.M
			a = m.StepsLeft
		}
	}
	r = 0
	*(*int32)(unsafe.Add(b, _consts[69])) = r
	s = *(*int32)(unsafe.Add(b, _consts[70]))
	if s == r {
	} else {
		m.StepsLeft = a - 1
		t = Fn8674(m, s)
		b = m.M
		a = m.StepsLeft
		if t == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, t)
			b = m.M
			a = m.StepsLeft
		}
	}
	u = 0
	*(*int32)(unsafe.Add(b, _consts[70])) = u
	v = *(*int32)(unsafe.Add(b, _consts[71]))
	if v == u {
	} else {
		m.StepsLeft = a - 1
		w = Fn8674(m, v)
		b = m.M
		a = m.StepsLeft
		if w == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, w)
			b = m.M
			a = m.StepsLeft
		}
	}
	x = 0
	*(*int32)(unsafe.Add(b, _consts[71])) = x
	y = *(*int32)(unsafe.Add(b, _consts[72]))
	if y == x {
	} else {
		m.StepsLeft = a - 1
		z = Fn8674(m, y)
		b = m.M
		a = m.StepsLeft
		if z == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, z)
			b = m.M
			a = m.StepsLeft
		}
	}
	A = 0
	*(*int32)(unsafe.Add(b, _consts[72])) = A
	B = *(*int32)(unsafe.Add(b, _consts[73]))
	if B == A {
	} else {
		m.StepsLeft = a - 1
		C = Fn8674(m, B)
		b = m.M
		a = m.StepsLeft
		if C == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, C)
			b = m.M
			a = m.StepsLeft
		}
	}
	D = 0
	*(*int32)(unsafe.Add(b, _consts[73])) = D
	E = *(*int32)(unsafe.Add(b, _consts[74]))
	if E == D {
	} else {
		m.StepsLeft = a - 1
		F = Fn8674(m, E)
		b = m.M
		a = m.StepsLeft
		if F == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, F)
			b = m.M
			a = m.StepsLeft
		}
	}
	G = 0
	*(*int32)(unsafe.Add(b, _consts[74])) = G
	H = *(*int32)(unsafe.Add(b, _consts[75]))
	if H == G {
	} else {
		m.StepsLeft = a - 1
		I = Fn8674(m, H)
		b = m.M
		a = m.StepsLeft
		if I == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, I)
			b = m.M
			a = m.StepsLeft
		}
	}
	J = 0
	*(*int32)(unsafe.Add(b, _consts[75])) = J
	K = *(*int32)(unsafe.Add(b, _consts[76]))
	if K == J {
	} else {
		m.StepsLeft = a - 1
		L = Fn8674(m, K)
		b = m.M
		a = m.StepsLeft
		if L == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, L)
			b = m.M
			a = m.StepsLeft
		}
	}
	N = 0
	*(*int32)(unsafe.Add(b, _consts[76])) = N
	O = *(*int32)(unsafe.Add(b, _consts[77]))
	if O == N {
	} else {
		m.StepsLeft = a - 1
		P = Fn8674(m, O)
		b = m.M
		a = m.StepsLeft
		if P == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, P)
			b = m.M
			a = m.StepsLeft
		}
	}
	Q = 0
	*(*int32)(unsafe.Add(b, _consts[77])) = Q
	R = *(*int32)(unsafe.Add(b, _consts[78]))
	if R == Q {
	} else {
		m.StepsLeft = a - 1
		S = Fn8674(m, R)
		b = m.M
		a = m.StepsLeft
		if S == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, S)
			b = m.M
			a = m.StepsLeft
		}
	}
	T = 0
	*(*int32)(unsafe.Add(b, _consts[78])) = T
	U = *(*int32)(unsafe.Add(b, _consts[79]))
	if U == T {
	} else {
		m.StepsLeft = a - 1
		V = Fn8674(m, U)
		b = m.M
		a = m.StepsLeft
		if V == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, V)
			b = m.M
			a = m.StepsLeft
		}
	}
	W = 0
	*(*int32)(unsafe.Add(b, _consts[79])) = W
	X = *(*int32)(unsafe.Add(b, _consts[80]))
	if X == W {
	} else {
		m.StepsLeft = a - 1
		Y = Fn8674(m, X)
		b = m.M
		a = m.StepsLeft
		if Y == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, Y)
			b = m.M
			a = m.StepsLeft
		}
	}
	Z = 0
	*(*int32)(unsafe.Add(b, _consts[80])) = Z
	aa = *(*int32)(unsafe.Add(b, _consts[81]))
	if aa == Z {
	} else {
		m.StepsLeft = a - 1
		ab = Fn8674(m, aa)
		b = m.M
		a = m.StepsLeft
		if ab == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, ab)
			b = m.M
			a = m.StepsLeft
		}
	}
	ac = 0
	*(*int32)(unsafe.Add(b, _consts[81])) = ac
	ad = *(*int32)(unsafe.Add(b, _consts[82]))
	if ad == ac {
	} else {
		m.StepsLeft = a - 1
		ae = Fn8674(m, ad)
		b = m.M
		a = m.StepsLeft
		if ae == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, ae)
			b = m.M
			a = m.StepsLeft
		}
	}
	af = 0
	*(*int32)(unsafe.Add(b, _consts[82])) = af
	ag = *(*int32)(unsafe.Add(b, _consts[83]))
	if ag == af {
	} else {
		m.StepsLeft = a - 1
		ah = Fn8674(m, ag)
		b = m.M
		a = m.StepsLeft
		if ah == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, ah)
			b = m.M
			a = m.StepsLeft
		}
	}
	ai = 0
	*(*int32)(unsafe.Add(b, _consts[83])) = ai
	aj = *(*int32)(unsafe.Add(b, _consts[84]))
	if aj == ai {
	} else {
		m.StepsLeft = a - 1
		ak = Fn8674(m, aj)
		b = m.M
		a = m.StepsLeft
		if ak == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, ak)
			b = m.M
			a = m.StepsLeft
		}
	}
	al = 0
	*(*int32)(unsafe.Add(b, _consts[84])) = al
	am = *(*int32)(unsafe.Add(b, _consts[85]))
	if am == al {
	} else {
		m.StepsLeft = a - 1
		an = Fn8674(m, am)
		b = m.M
		a = m.StepsLeft
		if an == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, an)
			b = m.M
			a = m.StepsLeft
		}
	}
	ao = 0
	*(*int32)(unsafe.Add(b, _consts[85])) = ao
	ap = *(*int32)(unsafe.Add(b, _consts[86]))
	if ap == ao {
	} else {
		m.StepsLeft = a - 1
		aq = Fn8674(m, ap)
		b = m.M
		a = m.StepsLeft
		if aq == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, aq)
			b = m.M
			a = m.StepsLeft
		}
	}
	ar = 0
	*(*int32)(unsafe.Add(b, _consts[86])) = ar
	as = *(*int32)(unsafe.Add(b, _consts[87]))
	if as == ar {
	} else {
		m.StepsLeft = a - 1
		at = Fn8674(m, as)
		b = m.M
		a = m.StepsLeft
		if at == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, at)
			b = m.M
			a = m.StepsLeft
		}
	}
	au = 0
	*(*int32)(unsafe.Add(b, _consts[87])) = au
	av = *(*int32)(unsafe.Add(b, _consts[88]))
	if av == au {
	} else {
		m.StepsLeft = a - 1
		aw = Fn8674(m, av)
		b = m.M
		a = m.StepsLeft
		if aw == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, aw)
			b = m.M
			a = m.StepsLeft
		}
	}
	ax = 0
	*(*int32)(unsafe.Add(b, _consts[88])) = ax
	ay = *(*int32)(unsafe.Add(b, _consts[89]))
	if ay == ax {
	} else {
		m.StepsLeft = a - 1
		az = Fn8674(m, ay)
		b = m.M
		a = m.StepsLeft
		if az == 25542640 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, az)
			b = m.M
			a = m.StepsLeft
		}
	}
	aA = 0
	*(*uint8)(unsafe.Add(b, _consts[90])) = uint8(aA)
	*(*int32)(unsafe.Add(b, _consts[89])) = aA
	m.StepsLeft = a
	return 1
}
func Fn8637(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, bG, b, bH, aG, af, d, E, bI, aH, F, ag, G, bJ, aI, H int32
	var ah, I, bK, ai, J, aj, K, bL, aJ, aK, l, n, y, bM, L, ak int32
	var bN, aL, aM, aN, aO, al, aP, am, q, r, N, aQ, bO, aR, aS, an int32
	var ao, aT, z, s, ap, aU, aV, aW, aX, aY, aZ, a0, A, t, a1, a2 int32
	var a3, a4, a5, a6, O, aq, a7, ar, B, P, a8, a9, ba, bb, as, Q int32
	var R, bP, bc, at, bd, au, bQ, bR, bS, be, bT, bU, bV, bf, bg, bW int32
	var S, bX, bY, bh, bi, f, bZ, g, b0, e, h, T, b1, bj, U, av int32
	var V, b2, bk, W, aw, X, b3, ax, Y, ay, Z, b4, bl, bm, o, p int32
	var C, b5, aa, az, b6, bn, bo, bp, bq, aA, br, aB, u, v, ab, bs int32
	var b7, bt, bu, aC, bv, bw, b8, w, aD, b9, ca, ac, x, i, bx, cb int32
	var by, bz, aE, ad, aF, bA, bB, bC, bD, ae, cc, bE, j, cd, bF, D int32
	var ce, cf, cg, ch, ci int64
	_ = b9
	k = 0
	bG = m.G0
	b = bG - 160
	m.G0 = b
	if l1 == k {
		D = k
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bH {
		D = k
		goto b
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(aG)
	af = b + 97
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	if l0 != 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, _consts[91]))
	if bg == 0 {
		goto o
	}
	S = bg
p:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	switch bX {
	case 0:
		f = 8637602
		goto a
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	m.StepsLeft = c - 1
	Fn10871(m, 8630079)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 160
	m.StepsLeft = c
	return D
a:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	m.StepsLeft = c - 1
	bZ = Fn1018(m, f)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	ce = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ce
	g = 0
	m.StepsLeft = c - 1
	Fn8631(m, b+16, g, g, g, g, b+84, l1)
	a = m.M
	c = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < b0 {
		j = g
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m.StepsLeft = c - 1
	h = Fn1018(m, e)
	a = m.M
	c = m.StepsLeft
	T = 0
	if base.B2i32(e&3 == T)|base.B2i32(h == T) == T {
		goto s
	}
	o = e
	p = h
	C = base.B2i32(h != T)
f:
	if C == 0 {
		goto h
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(64 == b5)|base.B2i32(uint32(p) < 4) == 0 {
		goto t
	}
	br = o
	aB = p
u:
	if aB == 0 {
		goto h
	}
	u = br
	v = aB
d:
	ab = u
	bs = v
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 64 == b7 {
		goto w
	}
	bt = 1
	bu = bs - bt
	if bu != 0 {
		ab = ab + bt
		bs = bu
		goto v
	}
h:
	aC = 0
x:
	if aC == 0 {
		j = g
		goto c
	}
	bv = aC - e
	if bv == -1 {
		j = g
		goto c
	}
	bw = e + bv + 1
	m.StepsLeft = c - 1
	b8 = Fn1018(m, bw)
	a = m.M
	c = m.StepsLeft
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 37
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bw
	cf = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cf
	m.StepsLeft = c - 1
	Fn8627(m, b+8, b+144, w, l1)
	a = m.M
	c = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = base.B2i32(aD <= w)
	if aD <= w {
		goto y
	}
	ae = g
z:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if cc == 0 {
		j = ae
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bE == 25542640 {
		j = ae
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, bE)
	a = m.M
	c = m.StepsLeft
	j = ae
c:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if cd == 0 {
		D = j
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bF == 25542640 {
		D = j
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, bF)
	a = m.M
	c = m.StepsLeft
	D = j
	goto b
n:
	m.StepsLeft = c - 1
	d = Fn1018(m, l0)
	a = m.M
	c = m.StepsLeft
	E = 0
	if base.B2i32(l0&3 == E)|base.B2i32(d == E) == E {
		goto A
	}
	l = l0
	n = d
	y = base.B2i32(d != E)
g:
	if y == 0 {
		goto i
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(64 == bM)|base.B2i32(uint32(n) < 4) == 0 {
		goto B
	}
	aP = l
	am = n
C:
	if am == 0 {
		goto i
	}
	q = aP
	r = am
e:
	N = q
	aQ = r
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if 64 == bO {
		goto E
	}
	aR = 1
	aS = aQ - aR
	if aS != 0 {
		N = N + aR
		aQ = aS
		goto D
	}
i:
	an = 0
F:
	ao = 0
	if base.B2i32(base.B2i32(an == ao)|base.B2i32(an-l0 == -1) == ao)|base.B2i32(d <= ao) != 0 {
		f = l0
		goto a
	}
	if d != 1 {
		goto G
	}
	B = d
	P = k
	a8 = k
H:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+a8))))
	if base.B2i32(a9 != 95)&base.B2i32(a9 != 45) != 0 {
		as = B
		goto j
	}
	if P < B {
		goto I
	}
	ba = B
J:
	if P != 0 {
		goto K
	}
	bb = B
L:
	as = bb
j:
	if as != 1 {
		f = l0
		goto a
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(Q)
	R = b + 37
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 28
	m.StepsLeft = c - 1
	Fn8663(m, l0, -1, b+152, Q, l1)
	a = m.M
	c = m.StepsLeft
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if bP == Q {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bc == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, bc)
	a = m.M
	c = m.StepsLeft
k:
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(bd)
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if R != au {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	if at != 0 {
		goto N
	}
O:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	if bd == be {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, au)
	a = m.M
	c = m.StepsLeft
l:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bT {
		f = l0
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bV != 0 {
		goto P
	}
	bf = l0
Q:
	f = bf
	goto a
A:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bI == 64 {
		goto R
	}
	aH = 1
	F = d - aH
	ag = 0
	G = l0 + aH
	if base.B2i32(G&3 == ag)|base.B2i32(F == ag) != 0 {
		l = G
		n = F
		y = base.B2i32(F != ag)
		goto g
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bJ == 64 {
		q = G
		r = F
		goto e
	}
	aI = 2
	H = d - aI
	ah = 0
	I = l0 + aI
	if base.B2i32(I&3 == ah)|base.B2i32(H == ah) != 0 {
		l = I
		n = H
		y = base.B2i32(H != ah)
		goto g
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bK == 64 {
		q = I
		r = H
		goto e
	}
	ai = 3
	J = d - ai
	aj = 0
	K = l0 + ai
	if base.B2i32(K&ai == aj)|base.B2i32(J == aj) != 0 {
		l = K
		n = J
		y = base.B2i32(J != aj)
		goto g
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bL == 64 {
		q = K
		r = J
		goto e
	}
	aJ = 4
	aK = d - aJ
	l = l0 + aJ
	n = aK
	y = base.B2i32(aK != 0)
	goto g
R:
	q = l0
	r = d
	goto e
B:
	L = l
	ak = n
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	aL = bN ^ 1077952576
	aM = -2139062144
	if (16843008-aL|aL)&aM != aM {
		q = L
		r = ak
		goto e
	}
	aN = 4
	aO = L + aN
	al = ak - aN
	if 3 < uint32(al) {
		L = aO
		ak = al
		goto S
	}
	aP = aO
	am = al
	goto C
E:
	an = N
	goto F
G:
	aT = 1
	z = d
	s = k
	ap = k
	aU = aT
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aV = l0 + ap
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if base.B2i32(aW == 45)|base.B2i32(aW == 95) == 0 {
		goto U
	}
	if s < z {
		goto V
	}
	aZ = z
W:
	if s != 0 {
		goto X
	}
	a0 = z
Y:
	A = a0
	t = s
	a1 = 1
Z:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(aV+1))))
	if base.B2i32(a2 != 95)&base.B2i32(a2 != 45) == 0 {
		goto aa
	}
	a5 = 1
	if a1 != 0 {
		goto ab
	}
	a6 = t + a5
ac:
	O = A
	aq = a6
	a7 = 0
ad:
	ar = ap + 2
	if d&2147483646 != ar {
		z = O
		s = aq
		ap = ar
		aU = a7
		goto T
	}
	if d&aT == 0 {
		as = O
		goto j
	}
	B = O
	P = aq
	a8 = ar
	goto H
U:
	aX = 1
	if aU != 0 {
		goto ae
	}
	aY = s + aX
af:
	A = z
	t = aY
	a1 = 0
	goto Z
ae:
	aY = aX
	goto af
V:
	aZ = s
	goto W
X:
	a0 = aZ
	goto Y
aa:
	if t < A {
		goto ag
	}
	a3 = A
ah:
	if t != 0 {
		goto ai
	}
	a4 = A
aj:
	O = a4
	aq = t
	a7 = 1
	goto ad
ag:
	a3 = t
	goto ah
ai:
	a4 = a3
	goto aj
ab:
	a6 = a5
	goto ac
I:
	ba = P
	goto J
K:
	bb = ba
	goto L
M:
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	bR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	goto l
N:
	base.MemoryCopy(m, af, R, at)
	goto O
P:
	bf = bU
	goto Q
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	m.StepsLeft = c - 1
	bW = Fn8475(m, b+28)
	a = m.M
	c = m.StepsLeft
	S = bW
	goto p
q:
	f = S + 19
	goto a
r:
	bY = *(*int32)(unsafe.Add(a, uint32(S)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if bh != 0 {
		goto ak
	}
	bi = 8637602
al:
	f = bi
	goto a
ak:
	bi = bh
	goto al
s:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if b1 == 64 {
		goto am
	}
	bj = 1
	U = h - bj
	av = 0
	V = e + bj
	if base.B2i32(V&3 == av)|base.B2i32(U == av) != 0 {
		o = V
		p = U
		C = base.B2i32(U != av)
		goto f
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if b2 == 64 {
		u = V
		v = U
		goto d
	}
	bk = 2
	W = h - bk
	aw = 0
	X = e + bk
	if base.B2i32(X&3 == aw)|base.B2i32(W == aw) != 0 {
		o = X
		p = W
		C = base.B2i32(W != aw)
		goto f
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if b3 == 64 {
		u = X
		v = W
		goto d
	}
	ax = 3
	Y = h - ax
	ay = 0
	Z = e + ax
	if base.B2i32(Z&ax == ay)|base.B2i32(Y == ay) != 0 {
		o = Z
		p = Y
		C = base.B2i32(Y != ay)
		goto f
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if b4 == 64 {
		u = Z
		v = Y
		goto d
	}
	bl = 4
	bm = h - bl
	o = e + bl
	p = bm
	C = base.B2i32(bm != 0)
	goto f
am:
	u = e
	v = h
	goto d
t:
	aa = o
	az = p
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	bn = b6 ^ 1077952576
	bo = -2139062144
	if (16843008-bn|bn)&bo != bo {
		u = aa
		v = az
		goto d
	}
	bp = 4
	bq = aa + bp
	aA = az - bp
	if 3 < uint32(aA) {
		aa = bq
		az = aA
		goto an
	}
	br = bq
	aB = aA
	goto u
w:
	aC = ab
	goto x
y:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aD <= w {
		goto ao
	}
	bD = 0
ap:
	ae = bD
	goto z
ao:
	m.StepsLeft = c - 1
	x = Fn1061(m, 8)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	i = Fn1061(m, 28)
	a = m.M
	c = m.StepsLeft
	if i != 0 {
		goto aq
	}
	bx = 0
ar:
	if bx == 0 {
		goto as
	}
	cb = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = cb
	cg = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(i))) = ci
	by = ac + 1
	if by == 0 {
		goto at
	}
	m.StepsLeft = c - 1
	aE = Fn1061(m, by)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		ad = aE
		goto m
	}
as:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	bA = 0
	bB = x
	bC = i
au:
	m.StepsLeft = c - 1
	Fn1062(m, bC)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, bB)
	a = m.M
	c = m.StepsLeft
	bD = bA
	goto ap
aq:
	bx = x
	goto ar
m:
	if ac != 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ad
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+ac))) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	bA = i
	bB = aF
	bC = aF
	goto au
at:
	bz = 25542640
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	ad = bz
	goto m
av:
	base.MemoryCopy(m, ad, ca, ac)
	goto aw
}
func Fn8759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, d, D, av, g, c, E, aw, F, G, r, ax, u, ay, az, v int32
	var j, aA, k, aB, H, w, x, I, aC, l, f, J, K, h, L, N int32
	var O, n, P, aD, Q, aE, R, aF, S, aG, y, T, U, s, aH, V int32
	var W, aI, aJ, X, aK, aL, Y, aM, Z, aN, aa, aO, aP, ab, aQ, p int32
	var aR, aS, ac, aT, ad, aU, ae, i, t, af, o, ag, ah, ai, z, aV int32
	var aW, aX, q, aj, ak, al, am, an, ao, ap, aq, A, ar, as, at, B int32
	var C, aY, e int32
	_ = aJ
	au = m.G0
	d = au - 80
	m.G0 = d
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if D&17 != 0 {
		e = l0
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = base.I32_extend16_s(D)
	if g < 0 {
		goto l
	}
	c = g >> 5
m:
	E = g & 8
	if l5 != 0 {
		goto n
	}
	if E == 0 {
		goto o
	}
	if l1 == 0 {
		goto p
	}
	v = 0
	if v <= l1 {
		goto q
	}
	if c <= l2 {
		C = v
		goto g
	}
	k = v
c:
	if k == c {
		goto r
	}
	if l3 == 0 {
		goto s
	}
	w = l3 + l4<<1
	if 0 <= l5 {
		l = w
		f = l5
		goto h
	}
	x = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = x + 2
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(w+x))))
	if aC != 0 {
		x = I
		goto t
	}
	l = w
	f = (I - 2) >> 1
h:
	if k < c {
		goto u
	}
	J = c
v:
	K = 0
	if K <= k {
		goto w
	}
	h = K
x:
	L = c - h
	if l2 < L {
		goto y
	}
	N = L
z:
	O = 0
	if O <= l2 {
		goto A
	}
	n = O
B:
	P = c - n
	if P^2147483647 < f {
		goto C
	}
	y = l0 + 6
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = g & 2
	if U != 0 {
		goto D
	}
	s = T
E:
	if E != 0 {
		goto i
	}
	if g&4 != 0 {
		goto F
	}
	V = 1
G:
	W = 1
	if base.B2i32(V == 0)|base.B2i32(uint32(l+f<<(uint(W)%32)) <= uint32(s))|base.B2i32(uint32(s+c<<(uint(W)%32)) <= uint32(l)) != 0 {
		goto i
	}
	aI = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25837860
	m.StepsLeft = b - 1
	aJ = Fn8749(m, d+16, l, 0, f)
	a = m.M
	b = m.StepsLeft
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	if X&1 != 0 {
		goto H
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if X&2 != 0 {
		goto I
	}
	ab = aP
J:
	m.StepsLeft = b - 1
	aQ = Fn8759(m, l0, h, n, ab, 0, f)
	a = m.M
	b = m.StepsLeft
	p = aQ
K:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25837860
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if aR&4 == 0 {
		e = p
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ac = aS - 4
	aT = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = aT - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		e = p
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ae = aU - 4
	if ae == 25542640 {
		e = p
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	e = p
a:
	m.G0 = d + 80
	m.StepsLeft = b
	return e
l:
	c = av
	goto m
g:
	aY = g&14 | C<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	e = l0
	goto a
n:
	k = l1
	goto c
o:
	k = l1
	goto c
p:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l2 < c {
		goto L
	}
	F = c
M:
	G = 0
	if G <= l2 {
		goto N
	}
	r = G
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw - r
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax + r<<1
	u = c - r
	if u <= 1023 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	az = g | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(az)
	e = l0
	goto a
L:
	F = l2
	goto M
N:
	r = F
	goto O
P:
	ay = g&14 | u<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ay)
	e = l0
	goto a
q:
	if l1 < c {
		goto Q
	}
	j = c
R:
	if l2 < c-j {
		k = j
		goto c
	}
	if j <= 1023 {
		C = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	aA = g | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	e = l0
	goto a
Q:
	j = l1
	goto R
r:
	m.StepsLeft = b - 1
	aB = Fn8749(m, l0, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	e = aB
	goto a
s:
	H = 0
	l = H
	f = H
	goto h
u:
	J = k
	goto v
w:
	h = J
	goto x
y:
	N = l2
	goto z
A:
	n = N
	goto B
C:
	if g&4 == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = aD - 4
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aE - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = aF - 4
	if S == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
d:
	aG = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aG)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	e = l0
	goto a
D:
	s = y
	goto E
i:
	i = f + P
	if base.B2i32(U == 0)|base.B2i32(i < 30) != 0 {
		o = s
		goto e
	}
	t = d + 16
	if c <= 0 {
		o = t
		goto e
	}
	af = c << 1
	if af == 0 {
		o = t
		goto e
	}
	base.MemoryCopy(m, t, y, af)
	o = t
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	ag = 2147483637
	ah = i>>2 + 128
	if ag-i < ah {
		goto S
	}
	ai = ah + i
T:
	z = 0
	m.StepsLeft = b - 1
	aV = Fn8754(m, l0, i, ai, z, d+12, z)
	a = m.M
	b = m.StepsLeft
	if aV == z {
		e = l0
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aX&2 != 0 {
		goto U
	}
	q = aW
V:
	if o != q {
		goto W
	}
	if n == f {
		goto b
	}
	am = n + h
	an = c - am
	if an <= 0 {
		goto b
	}
	ao = an
	ap = am
X:
	aq = ao << 1
	if aq == 0 {
		goto b
	}
	A = 1
	base.MemoryCopy(m, q+h<<(uint(A)%32)+f<<(uint(A)%32), o+ap<<(uint(A)%32), aq)
b:
	if f <= 0 {
		goto j
	}
	ar = f << 1
	if ar == 0 {
		goto j
	}
	base.MemoryCopy(m, q+h<<1, l, ar)
j:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if i <= 1023 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	at = as | -32
Z:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(at)
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.B2i32(B == 0)|base.B2i32(B == 25542640) != 0 {
		e = l0
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	e = l0
	goto a
F:
	aH = *(*int32)(unsafe.Add(a, uint32(T-4)))
	V = base.B2i32(aH == 1)
	goto G
H:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aK&4 == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = aL - 4
	aM = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aM - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = aN - 4
	if aa == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
f:
	aO = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aO)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	p = l0
	goto K
I:
	ab = d + 22
	goto J
S:
	ai = ag
	goto T
U:
	q = y
	goto V
W:
	if h <= 0 {
		goto k
	}
	aj = h << 1
	if aj == 0 {
		goto k
	}
	base.MemoryCopy(m, q, o, aj)
k:
	ak = n + h
	al = c - ak
	if 0 < al {
		ao = al
		ap = ak
		goto X
	}
	goto b
Y:
	at = as&31 | i<<5
	goto Z
}
func Fn8850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, dL, c, dM, x, y, z, dN, be, g, dO, L, A, bf, h, dP int32
	var b6, b7, dQ, i, bg, N, b8, dR, b9, dS, dT, bh, dU, dV, dW, dX int32
	var dY, ca, cb, dZ, d0, d1, d2, cc, d3, d4, cd, d5, ce, d6, bi, B int32
	var cf, cg, d7, ai, d8, d9, aj, r, ch, ci, cj, C, ea, ck, cl, bj int32
	var eb, ec, bk, e, s, D, bl, ak, O, ed, ee, P, bm, ef, eg, eh int32
	var k, cm, al, Q, am, ei, cn, an, ej, co, cp, E, ao, R, ap, cq int32
	var aq, cr, ek, cs, ct, ar, bn, as, bo, cu, cv, el, at, au, em, en int32
	var cw, eo, ep, cx, av, eq, cy, bp, cz, aw, cA, cB, er, es, et, t int32
	var S, o, T, U, cC, V, cD, bq, br, cE, eu, F, cF, ev, cG, u int32
	var p, ax, ew, bs, ex, W, ey, ez, cH, eA, v, X, eB, eC, bt, eD int32
	var cI, eE, eF, eG, cJ, eH, bu, cK, eI, cL, q, Y, eJ, j, eK, eL int32
	var bv, eM, eN, G, eO, eP, eQ, eR, cM, ay, az, bw, aA, aB, eS, eT int32
	var aC, aD, aE, aF, aG, aH, cN, bx, H, aI, cO, eU, aJ, cP, eV, aK int32
	var eW, eX, cQ, cR, aL, by, cS, cT, bz, bA, bB, aM, cU, bC, bD, cV int32
	var bE, cW, bF, bG, bH, aN, cX, bI, bJ, cY, cZ, eY, eZ, e0, d, Z int32
	var bK, e1, e2, e3, l, c0, aO, aa, aP, e4, c1, aQ, e5, c2, c3, I int32
	var aR, ab, aS, c4, aT, c5, e6, c6, c7, aU, bL, aV, bM, c8, c9, e7 int32
	var aW, aX, e8, e9, da, fa, w, db, dc, fb, bN, fc, bO, ac, bP, fd int32
	var fe, ff, n, dd, aY, ad, aZ, fg, de, a0, fh, df, dg, J, a1, ae int32
	var a2, dh, a3, di, fi, dj, dk, a4, bQ, a5, bR, dl, dm, fj, a6, a7 int32
	var fk, fl, dn, fm, do, a8, fn, fo, fp, dp, fq, a9, dq, dr, fr, fs int32
	var ds, dt, du, dv, af, dw, bS, bT, dx, bU, ft, fu, fv, ba, bV, fw int32
	var bW, fx, fy, fz, dy, dz, dA, dB, ag, bX, dC, bY, dD, bZ, fA, fB int32
	var fC, bb, b0, fD, dE, b1, b2, b3, fE, dF, fF, fG, fH, b4, f, dG int32
	var bc, fI, dH, b5, dI, bd, dJ, dK, fJ, fK, ah int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dU, dX, eg, en, eo, e2, e9, fa, fe, fl, fm, fp, fq, fw, fD
	K = 0
	dL = m.G0
	c = dL - 80
	m.G0 = c
	if l3 == K {
		ah = l2
		goto e
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dM {
		ah = l2
		goto e
	}
	if l0 == 0 {
		goto U
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if base.B2i32(x&-268435456 != 536870912)&base.B2i32(x&-536870912 != 1073741824) == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
	b4 = l2
	f = K
u:
	if f == 0 {
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dG != 0 {
		goto W
	}
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dI = 0
	if base.B2i32(b5 == dI)|base.B2i32(b5 == 25542640) == dI {
		goto Y
	}
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dJ = 0
	if base.B2i32(bd == 25542640)|base.B2i32(bd == dJ)|base.B2i32(bd == f+20) == dJ {
		goto aa
	}
ab:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = dK
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dK
	fJ = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(fJ != 19700503) != 0 {
		goto f
	}
	fK = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if fK != 19641227 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
f:
	ah = b4
e:
	m.G0 = c + 80
	m.StepsLeft = b
	return ah
U:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	ah = l2
	goto e
ac:
	fF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	fH = Fn8846(m, cl, C, l1, -1, fF, fG, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	b4 = fH
	f = K
	goto u
V:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = be
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 33
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(be)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = be
	g = c + 24
	if l1 != 0 {
		goto ad
	}
	L = 0
ae:
	A = c + 20
	bf = m.G0
	h = bf + -64
	m.G0 = h
	dP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 0 < dP {
		goto a
	}
	b6 = 0
	if l1|base.B2i32(L == b6) != 0 {
		goto af
	}
	b7 = b6
ag:
	if b7 == 0 {
		goto ah
	}
	if L < 0 {
		goto ai
	}
	i = L
aj:
	if i <= 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+52))
	b8 = bg + N
	if b8 == l1 {
		goto ak
	}
	if base.B2i32(uint32(l1) < uint32(bg))|base.B2i32(uint32(b8) <= uint32(l1)) != 0 {
		goto v
	}
	dT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if i < dT-N {
		goto v
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = bh
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bf + -47
	m.StepsLeft = b - 1
	dU = Fn8440(m, bf+-56, l1, i, A)
	a = m.M
	b = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m.StepsLeft = b - 1
	dX = Fn8440(m, g, dV, dW, A)
	a = m.M
	b = m.StepsLeft
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if dY == bh {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ca == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, ca)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = h - -64
	cd = -1
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < d5 {
		C = cd
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if d6 == 0 {
		goto al
	}
	if base.B2i32(x&1879048192 != 536870912)&base.B2i32(x&1610612736 != 1073741824) != 0 {
		C = cd
		goto c
	}
	bi = x
	B = ce
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = 47
	m.StepsLeft = b - 1
	cg = Fn1014(m, B, cf)
	a = m.M
	b = m.StepsLeft
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if d7 == cf {
		goto am
	}
	ai = 0
an:
	if ai != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	d9 = Fn1018(m, B)
	a = m.M
	b = m.StepsLeft
	aj = d9 + B
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	m.StepsLeft = b - 1
	r = Fn8891(m, dN+20, bi, c+16, c+12)
	a = m.M
	b = m.StepsLeft
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ch == 0 {
		goto x
	}
	ci = -1
	if r == ci {
		goto x
	}
	if base.B2i32(r&-268435456 == 536870912)|base.B2i32(r < -1610612736) != 0 {
		bi = r
		B = aj
		goto w
	}
	if r&-536870912 != 1073741824 {
		C = ci
		goto c
	}
	bi = r
	B = aj
	goto w
ad:
	m.StepsLeft = b - 1
	dO = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	L = dO
	goto ae
af:
	b7 = base.B2i32(-1 <= L)
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	goto a
ai:
	m.StepsLeft = b - 1
	dQ = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	i = dQ
	goto aj
ak:
	dR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(dR-N <= i) {
		b9 = i + N
		*(*int32)(unsafe.Add(a, uint32(g)+52)) = b9
		dS = 0
		*(*uint8)(unsafe.Add(a, uint32(b9+bg))) = uint8(dS)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 5
	goto a
v:
	cb = 0
	m.StepsLeft = b - 1
	dZ = Fn8438(m, g, i+N+1, cb, A)
	a = m.M
	b = m.StepsLeft
	if dZ == cb {
		goto a
	}
	if i != 0 {
		goto aq
	}
ar:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	cc = d2 + i
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = cc
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(d3+cc))) = uint8(d4)
	goto a
aq:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)))
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	base.MemoryCopy(m, d0+d1, l1, i)
	goto ar
c:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if ea == 0 {
		goto y
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ck == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, ck)
	a = m.M
	b = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C != -1 {
		goto ac
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(bj)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 33
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bj
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bk = cl
	e = K
	s = ec
	D = eb
	bl = K
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if base.B2i32(ak == 0)&(bl&1) != 0 {
		goto at
	}
	if ak != 0 {
		goto au
	}
	O = bk
av:
	ed = *(*int32)(unsafe.Add(a, uint32(O)+68))
	if ed != 0 {
		aC = O
		aD = -1
		aE = e
		aF = s
		aG = D
		goto z
	}
	ee = *(*int32)(unsafe.Add(a, uint32(O)+36))
	P = c + 24
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(P)+52)) = bm
	ef = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*uint8)(unsafe.Add(a, uint32(ef))) = uint8(bm)
	if bm < D {
		goto aw
	}
	if l1 != 0 {
		au = l1
		goto g
	}
ax:
	cw = 0
	m.StepsLeft = b - 1
	eo = Fn8440(m, P, cw, cw, l3)
	a = m.M
	b = m.StepsLeft
ay:
	ep = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ep {
		goto az
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = et
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	t = O
	S = e
	o = ee
	T = s
	U = D
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = 20
	V = t + cC
	cD = 16
	bq = c + cD
	br = c + cC
	cE = 0
	eu = m.G0
	F = eu - cD
	m.G0 = F
	cF = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cE
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if ev == cE {
		j = o
		goto d
	}
	cG = int32(uint32(o) >> 28)
	if base.B2i32(cG == 2)|base.B2i32(o < -1610612736)|base.B2i32(o&-536870912 == 1073741824) == 0 {
		goto aB
	}
	u = o
	p = cF
	ax = cG
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(ew == 0)|base.B2i32(u == -1) != 0 {
		j = u
		goto d
	}
	bs = ax & 14
	ex = base.B2i32(ax == 2)
	if ax == 2 {
		goto A
	}
	switch bs - 4 {
	case 0, 4:
		goto A
	default:
		j = u
	}
d:
	m.G0 = F + 16
	if j&-268435456 == 805306368 {
		goto aD
	}
	cM = -1
	if j == cM {
		aC = t
		aD = cM
		aE = S
		aF = T
		aG = U
		goto z
	}
	ay = t
	az = S
	bw = o
	aA = T
	aB = U
B:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	if eT != 0 {
		t = ay
		S = az
		o = bw
		T = aA
		U = aB
		goto aA
	}
	aC = ay
	aD = j
	aE = az
	aF = aA
	aG = aB
z:
	if aD == -1 {
		bk = aC
		e = aE
		s = aF
		D = aG
		bl = base.B2i32(ak == 0) | bl
		goto as
	}
	aH = aC
	cN = aD
	bx = aE
	H = aF
	aI = aG
aE:
	cO = *(*int32)(unsafe.Add(a, uint32(aH)))
	eU = m.G0
	aJ = eU - 16
	m.G0 = aJ
	cP = *(*int32)(unsafe.Add(a, _consts[91]))
	if cP == 0 {
		goto aF
	}
	aK = cP
aG:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+4)))
	switch eW {
	case 0:
		aL = 8637602
		goto h
	case 1:
		goto aH
	case 2:
		goto aI
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
al:
	C = x
	goto c
aJ:
	if ch != 0 {
		goto aK
	}
	cj = r
aL:
	C = cj
	goto c
am:
	ai = cg
	goto an
ao:
	d8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(d8)
	aj = ai + 1
	goto ap
x:
	goto aJ
aK:
	cj = -1
	goto aL
i:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if fE == 0 {
		goto C
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dF == 25542640 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, dF)
	a = m.M
	b = m.StepsLeft
C:
	if b2 != 0 {
		b4 = b1
		f = b3
		goto u
	}
	ah = l2
	goto e
D:
	b1 = l2
	b2 = dE
	b3 = e
	goto i
at:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	dE = 1
	goto D
au:
	O = ak
	goto av
g:
	m.StepsLeft = b - 1
	em = Fn1018(m, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	en = Fn8440(m, P, au, em, l3)
	a = m.M
	b = m.StepsLeft
	goto ay
j:
	if at != 0 {
		au = at
		goto g
	}
	goto ax
k:
	if uint32(k) <= uint32(ao) {
		at = l1
		goto j
	}
	R = ao
	ap = l1
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cq == 0 {
		au = ap
		goto g
	}
	if uint32(k) <= uint32(R) {
		ar = R
		goto E
	}
	aq = R
	cr = k - R
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ek == 47 {
		goto aO
	}
	cs = 1
	ct = cr - cs
	if ct != 0 {
		aq = aq + cs
		cr = ct
		goto aN
	}
	ar = k
E:
	bn = cq
	as = ap
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = bn & 255
	cu = 0
	if base.B2i32(bo == cu)|base.B2i32(bo == 47) == cu {
		goto aQ
	}
	if uint32(ar) < uint32(k) {
		R = ar
		ap = as + base.B2i32(bo == 47)
		goto aM
	}
	at = as + base.B2i32(bn&255 == 47)
	goto j
aw:
	m.StepsLeft = b - 1
	eg = Fn8440(m, P, s, D, l3)
	a = m.M
	b = m.StepsLeft
	eh = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < eh {
		at = l1
		goto j
	}
	k = s + D
	if y <= 0 {
		ao = s
		goto k
	}
	cm = z + y
	al = z
	Q = s
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = al + 1
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if ei != 47 {
		goto aR
	}
aS:
	if uint32(k) <= uint32(Q) {
		E = Q
		goto G
	}
	cn = k - Q
	an = Q
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ej == 47 {
		goto aU
	}
	co = 1
	cp = cn - co
	if cp != 0 {
		cn = cp
		an = an + co
		goto aT
	}
	E = k
G:
	if uint32(cm) <= uint32(am) {
		ao = E
		goto k
	}
	if uint32(E) < uint32(k) {
		al = am
		Q = E
		goto F
	}
	ao = E
	goto k
aR:
	if uint32(am) < uint32(cm) {
		al = am
		goto F
	}
	goto aS
aU:
	E = an + 1
	goto G
aO:
	ar = aq + 1
	goto E
aQ:
	cv = as + 1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	bn = el
	as = cv
	goto aP
az:
	if e == 0 {
		goto l
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cx != 0 {
		goto aV
	}
aW:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cz = 0
	if base.B2i32(bp == cz)|base.B2i32(bp == 25542640) == cz {
		goto aX
	}
aY:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cA = 0
	if base.B2i32(aw == 25542640)|base.B2i32(aw == cA)|base.B2i32(aw == e+20) == cA {
		goto aZ
	}
a0:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = cB
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cB
	er = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(er != 19700503) != 0 {
		goto l
	}
	es = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if es != 19641227 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
l:
	dE = 0
	goto D
aV:
	av = cx
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(av)+64))
	*(*int32)(unsafe.Add(a, uint32(av)+64)) = eq - 1
	cy = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if cy != 0 {
		av = cy
		goto a1
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	goto a0
aB:
	j = -1
	goto d
a2:
	j = Y
	goto d
A:
	m.StepsLeft = b - 1
	W = Fn1013(m, p, 47)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	ez = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	cH = ez + p
a4:
	*(*int32)(unsafe.Add(a, uint32(bq))) = cH
	if base.B2i32(bs == 4)|ex != 0 {
		goto a5
	}
	v = -1
	if bs != 8 {
		Y = v
		goto H
	}
	m.StepsLeft = b - 1
	X = Fn1009(m, p, F+12, 10)
	a = m.M
	b = m.StepsLeft
	if X < 0 {
		q = v
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	if eC != 0 {
		q = v
		goto b
	}
	bt = u & 268435455
	switch int32(uint32(u)>>28) - 8 {
	case 0:
		goto a6
	case 1:
		goto a7
	default:
		q = v
	}
b:
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	Y = q
H:
	eJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if W != 0 {
		u = Y
		p = eJ
		ax = int32(uint32(Y) >> 28)
		goto aC
	}
	goto a2
a3:
	if p != W {
		ey = 0
		*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(ey)
		cH = W + 1
		goto a4
	}
	j = -1
	goto d
a5:
	*(*int32)(unsafe.Add(a, uint32(br))) = p
	m.StepsLeft = b - 1
	eA = Fn8891(m, V, u, F+8, br)
	a = m.M
	b = m.StepsLeft
	Y = eA
	goto H
a7:
	eG = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cJ = eG + bt<<1
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(cJ))))
	if uint32(eH) <= uint32(X) {
		q = v
		goto b
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(cJ+X<<1)+2)))
	cK = *(*int32)(unsafe.Add(a, uint32(V)+32))
	if cK <= bu {
		goto a8
	}
	cL = bu
a9:
	q = cL | 1610612736
	goto b
a6:
	if bt == 0 {
		q = v
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cI = eD + bt<<2
	eE = *(*int32)(unsafe.Add(a, uint32(cI)))
	if eE <= X {
		q = v
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(cI+X<<2)+4))
	q = eF
	goto b
a8:
	eI = *(*int32)(unsafe.Add(a, uint32(V)+28))
	cL = eI + (bu - cK)
	goto a9
aD:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if eL == 0 {
		ay = t
		az = S
		bw = o
		aA = T
		aB = U
		goto B
	}
	bv = 0
	eM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	G = Fn8846(m, t, j, bv, -1, eM, eN, bv, S, l3)
	a = m.M
	b = m.StepsLeft
	if G != bv {
		eO = *(*int32)(unsafe.Add(a, uint32(G)+84))
		eP = *(*int32)(unsafe.Add(a, uint32(G)+16))
		eQ = *(*int32)(unsafe.Add(a, uint32(G)+88))
		eR = *(*int32)(unsafe.Add(a, uint32(G)+4))
		ay = eR
		az = G
		bw = eQ
		aA = eP
		aB = eO
		goto B
	}
	aH = t
	cN = j
	bx = 0
	H = T
	aI = U
	goto aE
ba:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if base.B2i32(by == 0)|base.B2i32(by != cS) != 0 {
		bC = by
		bD = cS
		goto I
	}
	cT = 1
	bz = cO + cT
	bA = aL + cT
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if aM == 0 {
		bC = aM
		bD = bB
		goto I
	}
	cU = 1
	if aM == bB {
		bz = bz + cU
		bA = bA + cU
		goto bb
	}
	bC = aM
	bD = bB
I:
	if bC-bD != 0 {
		goto bc
	}
	cZ = -127
bd:
	*(*int32)(unsafe.Add(a, uint32(l3))) = cZ
	eY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	d = Fn8846(m, aH, cN, eY, -1, eZ, e0, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto be
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w == 0 {
		goto m
	}
	db = 47
	m.StepsLeft = b - 1
	dc = Fn1014(m, w, db)
	a = m.M
	b = m.StepsLeft
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if fb == db {
		goto bf
	}
	bN = 0
bg:
	if bN == 0 {
		goto m
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+1)))
	if fc == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	bO = Fn1018(m, w)
	a = m.M
	b = m.StepsLeft
	ac = c + 24
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+52)) = bP
	fd = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*uint8)(unsafe.Add(a, uint32(fd))) = uint8(bP)
	if bP < bO {
		goto bh
	}
	if l1 != 0 {
		a7 = l1
		goto n
	}
bi:
	dn = 0
	m.StepsLeft = b - 1
	fm = Fn8440(m, ac, dn, dn, l3)
	a = m.M
	b = m.StepsLeft
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dq = 0
	if base.B2i32(a9 == 25542640)|base.B2i32(a9 == dq)|base.B2i32(a9 == d+20) == dq {
		goto bj
	}
bk:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dr
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = dr
	fr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+84))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if dt != 0 {
		goto bl
	}
	du = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(du)
	dv = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dv
	af = dv
	dw = du
bm:
	bS = dw + fs
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bS
	if bS < 63 {
		bV = af
		goto J
	}
	bT = bS + 1
	dx = d + 20
	if dx == af {
		goto bn
	}
	if af == 25542640 {
		goto bo
	}
	m.StepsLeft = b - 1
	fv = Fn1064(m, af, bT)
	a = m.M
	b = m.StepsLeft
	ba = fv
bp:
	if ba == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ba
	bV = ba
J:
	m.StepsLeft = b - 1
	fw = Fn1016(m, bV+ds, fr)
	a = m.M
	b = m.StepsLeft
K:
	bW = 1
	fx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(d)+84))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(fx+fy-bW))))
	if fz == 47 {
		b1 = d
		b2 = bW
		b3 = bx
		goto i
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)+84))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if dz != 0 {
		goto br
	}
	dA = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(dA)
	dB = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dB
	ag = dB
	bX = dA
bs:
	dC = bX + 1
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = dC
	if dC < 63 {
		b0 = ag
		goto L
	}
	bY = bX + 2
	dD = d + 20
	if dD == ag {
		goto bt
	}
	if ag == 25542640 {
		goto bu
	}
	m.StepsLeft = b - 1
	fC = Fn1064(m, ag, bY)
	a = m.M
	b = m.StepsLeft
	bb = fC
bv:
	if bb == 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bb
	b0 = bb
L:
	m.StepsLeft = b - 1
	fD = Fn1016(m, b0+dy, 8579116)
	a = m.M
	b = m.StepsLeft
M:
	b1 = d
	b2 = bW
	b3 = bx
	goto i
aF:
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = 0
	m.StepsLeft = b - 1
	eV = Fn8475(m, aJ+12)
	a = m.M
	b = m.StepsLeft
	aK = eV
	goto aG
h:
	m.G0 = aJ + 16
	goto ba
aH:
	aL = aK + 19
	goto h
aI:
	eX = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	if cQ != 0 {
		goto bx
	}
	cR = 8637602
by:
	aL = cR
	goto h
bx:
	cR = cQ
	goto by
bc:
	cV = *(*int32)(unsafe.Add(a, uint32(aH)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if base.B2i32(bE == 0)|base.B2i32(bE != cW) != 0 {
		bI = bE
		bJ = cW
		goto N
	}
	bF = cV + 1
	bG = 8409832
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if aN == 0 {
		bI = aN
		bJ = bH
		goto N
	}
	cX = 1
	if aN == bH {
		bF = bF + cX
		bG = bG + cX
		goto bz
	}
	bI = aN
	bJ = bH
N:
	if bI-bJ != 0 {
		goto bA
	}
	cY = -127
bB:
	cZ = cY
	goto bd
bA:
	cY = -128
	goto bB
be:
	Z = c + 24
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+52)) = bK
	e1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*uint8)(unsafe.Add(a, uint32(e1))) = uint8(bK)
	if bK < aI {
		goto bC
	}
	if l1 != 0 {
		aX = l1
		goto p
	}
bD:
	da = 0
	m.StepsLeft = b - 1
	fa = Fn8440(m, Z, da, da, l3)
	a = m.M
	b = m.StepsLeft
bE:
	goto o
p:
	m.StepsLeft = b - 1
	e8 = Fn1018(m, aX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e9 = Fn8440(m, Z, aX, e8, l3)
	a = m.M
	b = m.StepsLeft
	goto bE
q:
	if aW != 0 {
		aX = aW
		goto p
	}
	goto bD
r:
	if uint32(l) <= uint32(aR) {
		aW = l1
		goto q
	}
	ab = aR
	aS = l1
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if c4 == 0 {
		aX = aS
		goto p
	}
	if uint32(l) <= uint32(ab) {
		aU = ab
		goto O
	}
	aT = ab
	c5 = l - ab
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if e6 == 47 {
		goto bH
	}
	c6 = 1
	c7 = c5 - c6
	if c7 != 0 {
		aT = aT + c6
		c5 = c7
		goto bG
	}
	aU = l
O:
	bL = c4
	aV = aS
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = bL & 255
	c8 = 0
	if base.B2i32(bM == c8)|base.B2i32(bM == 47) == c8 {
		goto bJ
	}
	if uint32(aU) < uint32(l) {
		ab = aU
		aS = aV + base.B2i32(bM == 47)
		goto bF
	}
	aW = aV + base.B2i32(bL&255 == 47)
	goto q
bC:
	m.StepsLeft = b - 1
	e2 = Fn8440(m, Z, H, aI, l3)
	a = m.M
	b = m.StepsLeft
	e3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < e3 {
		aW = l1
		goto q
	}
	l = H + aI
	if y <= 0 {
		aR = H
		goto r
	}
	c0 = z + y
	aO = z
	aa = H
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = aO + 1
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if e4 != 47 {
		goto bK
	}
bL:
	if uint32(l) <= uint32(aa) {
		I = aa
		goto Q
	}
	c1 = l - aa
	aQ = aa
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if e5 == 47 {
		goto bN
	}
	c2 = 1
	c3 = c1 - c2
	if c3 != 0 {
		c1 = c3
		aQ = aQ + c2
		goto bM
	}
	I = l
Q:
	if uint32(c0) <= uint32(aP) {
		aR = I
		goto r
	}
	if uint32(I) < uint32(l) {
		aO = aP
		aa = I
		goto P
	}
	aR = I
	goto r
bK:
	if uint32(aP) < uint32(c0) {
		aO = aP
		goto P
	}
	goto bL
bN:
	I = aQ + 1
	goto Q
bH:
	aU = aT + 1
	goto O
bJ:
	c9 = aV + 1
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	bL = e7
	aV = c9
	goto bI
m:
	do = 0
	a8 = c + 24
	*(*int32)(unsafe.Add(a, uint32(a8)+52)) = do
	fn = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*uint8)(unsafe.Add(a, uint32(fn))) = uint8(do)
	if l1 != 0 {
		goto bO
	}
	dp = 0
	m.StepsLeft = b - 1
	fq = Fn8440(m, a8, dp, dp, l3)
	a = m.M
	b = m.StepsLeft
bP:
	goto o
bf:
	bN = dc
	goto bg
n:
	m.StepsLeft = b - 1
	fk = Fn1018(m, a7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fl = Fn8440(m, ac, a7, fk, l3)
	a = m.M
	b = m.StepsLeft
	goto o
s:
	if a6 != 0 {
		a7 = a6
		goto n
	}
	goto bi
t:
	if uint32(n) <= uint32(a1) {
		a6 = l1
		goto s
	}
	ae = a1
	a2 = l1
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if dh == 0 {
		a7 = a2
		goto n
	}
	if uint32(n) <= uint32(ae) {
		a4 = ae
		goto R
	}
	a3 = ae
	di = n - ae
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if fi == 47 {
		goto bS
	}
	dj = 1
	dk = di - dj
	if dk != 0 {
		a3 = a3 + dj
		di = dk
		goto bR
	}
	a4 = n
R:
	bQ = dh
	a5 = a2
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = bQ & 255
	dl = 0
	if base.B2i32(bR == dl)|base.B2i32(bR == 47) == dl {
		goto bU
	}
	if uint32(a4) < uint32(n) {
		ae = a4
		a2 = a5 + base.B2i32(bR == 47)
		goto bQ
	}
	a6 = a5 + base.B2i32(bQ&255 == 47)
	goto s
bh:
	m.StepsLeft = b - 1
	fe = Fn8440(m, ac, w, bO, l3)
	a = m.M
	b = m.StepsLeft
	ff = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ff {
		a6 = l1
		goto s
	}
	n = w + bO
	if y <= 0 {
		a1 = w
		goto t
	}
	dd = z + y
	aY = z
	ad = w
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = aY + 1
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if fg != 47 {
		goto bV
	}
bW:
	if uint32(n) <= uint32(ad) {
		J = ad
		goto T
	}
	de = n - ad
	a0 = ad
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if fh == 47 {
		goto bY
	}
	df = 1
	dg = de - df
	if dg != 0 {
		de = dg
		a0 = a0 + df
		goto bX
	}
	J = n
T:
	if uint32(dd) <= uint32(aZ) {
		a1 = J
		goto t
	}
	if uint32(J) < uint32(n) {
		aY = aZ
		ad = J
		goto S
	}
	a1 = J
	goto t
bV:
	if uint32(aZ) < uint32(dd) {
		aY = aZ
		goto S
	}
	goto bW
bY:
	J = a0 + 1
	goto T
bS:
	a4 = a3 + 1
	goto R
bU:
	dm = a5 + 1
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	bQ = fj
	a5 = dm
	goto bT
bO:
	m.StepsLeft = b - 1
	fo = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fp = Fn8440(m, a8, l1, fo, l3)
	a = m.M
	b = m.StepsLeft
	goto bP
bj:
	m.StepsLeft = b - 1
	Fn1062(m, a9)
	a = m.M
	b = m.StepsLeft
	goto bk
bl:
	af = dt
	dw = ds
	goto bm
bn:
	m.StepsLeft = b - 1
	bU = Fn1061(m, bT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bU
	if bU != 0 {
		m.StepsLeft = b - 1
		ft = Fn1016(m, bU, dx)
		a = m.M
		b = m.StepsLeft
		bV = ft
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto K
bo:
	m.StepsLeft = b - 1
	fu = Fn1061(m, bT)
	a = m.M
	b = m.StepsLeft
	ba = fu
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto K
br:
	ag = dz
	bX = dy
	goto bs
bt:
	m.StepsLeft = b - 1
	bZ = Fn1061(m, bY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bZ
	if bZ != 0 {
		m.StepsLeft = b - 1
		fA = Fn1016(m, bZ, dD)
		a = m.M
		b = m.StepsLeft
		b0 = fA
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto M
bu:
	m.StepsLeft = b - 1
	fB = Fn1061(m, bY)
	a = m.M
	b = m.StepsLeft
	bb = fB
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto M
W:
	bc = dG
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bc)+64))
	*(*int32)(unsafe.Add(a, uint32(bc)+64)) = fI - 1
	dH = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if dH != 0 {
		bc = dH
		goto bZ
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1062(m, b5)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
	goto ab
}
func Fn8924(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, ae, az, H, aX, aY, aZ, a0, a1, e, l, x, aA, I, i, aB int32
	var c, f, n, af, t, aC, u, ag, a2, a3, a4, ah, aD, aE, J, o int32
	var a5, aF, aG, ai, K, aH, g, p, y, L, aj, a6, a7, aI, a8, z int32
	var a9, ak, v, al, N, O, am, ba, P, Q, aJ, aK, R, S, T, U int32
	var aL, h, q, A, V, an, bb, bc, aM, bd, B, w, ao, W, X, ap int32
	var be, Y, Z, aN, aO, bf, aq, aa, ab, ac, ad, aP, ar, as, at, au int32
	var d, r, s, C, D, aQ, aR, j, E, F, av, aS, aT, aU, bg, bh int32
	var aV, bi, bj, bk, G, aW, bl, aw, ax, ay, bm int32
	_ = bm
	k = 0
	ae = 1114112
	if l1 == k {
		goto a
	}
	az = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	H = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if H == 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(H)+uint32(_consts[97])))
	a1 = *(*int32)(unsafe.Add(b, uint32(H)+uint32(_consts[98])))
	e = k
	l = a0
	x = a1
	aA = H + 144128
o:
	I = *(*int32)(unsafe.Add(b, uint32(aA)))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if az <= 0 {
		j = k
		E = k
		F = k
		av = 1
		goto d
	}
	aB = -1
	c = 0
	f = k
	n = k
	af = aB
	t = aB
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = 1114112
	u = c + 2048
	if aC < u {
		goto q
	}
	ag = u
r:
	if c <= 65535 {
		goto s
	}
	if e != 0 {
		goto t
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	a4 = *(*int32)(unsafe.Add(b, uint32(a3+int32(uint32(c)>>9)&8388604)))
	ah = a4
u:
	if base.B2i32(ah != af)|base.B2i32(c-f <= 2047) != 0 {
		J = ag
		o = ah
		goto c
	}
	d = u
	r = f
	s = n
	C = af
	D = t
b:
	aQ = 1114112
	aR = base.B2i32(d < aQ)
	if aQ <= d {
		j = d
		E = r
		F = s
		av = aR
		goto d
	}
	if d < az {
		c = d
		f = r
		n = s
		af = C
		t = D
		goto p
	}
	j = d
	E = r
	F = s
	av = aR
d:
	if av == 0 {
		goto v
	}
	if e != 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	bi = *(*int32)(unsafe.Add(b, uint32(aV)+uint32(_consts[99])))
	bj = *(*int32)(unsafe.Add(b, uint32(aV)+uint32(_consts[100])))
	bk = *(*int32)(unsafe.Add(b, uint32(bi+bj<<2-16)))
	G = bk
e:
	if G != F {
		goto x
	}
	aW = ae
y:
	aw = F
	ax = E
	ay = aW
f:
	m.StepsLeft = a - 1
	bm = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, ax, ay-1, aw)
	b = m.M
	a = m.StepsLeft
a:
	m.StepsLeft = a
	return
n:
	aX = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+22)))
	aY = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+20)))
	aZ = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = aZ
	l = aX
	x = aY
	aA = l0 + 8
	goto o
q:
	ag = aC
	goto r
c:
	if o == x {
		goto z
	}
	aF = 5
	aG = 63
	ai = int32(uint32(c)>>(uint(aF)%32)) & aG
	if 2048 <= uint32(c^J) {
		goto A
	}
	K = int32(uint32(J)>>(uint(aF)%32)) & aG
B:
	if uint32(K) <= uint32(ai) {
		ar = c
		as = f
		at = n
		au = t
		goto g
	}
	aH = e + o<<1
	if I == 0 {
		goto C
	}
	h = c
	q = f
	A = n
	V = ai
	an = t
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto E
	}
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	aM = 2
	bd = *(*int32)(unsafe.Add(b, uint32(bc+V<<(uint(aM)%32)+o<<(uint(aM)%32)+2176)))
	B = bd
F:
	if base.B2i32(B != an)|base.B2i32(h-q < 32) == 0 {
		goto G
	}
	if B != l {
		goto H
	}
	if A == i {
		goto I
	}
	if h <= q {
		aq = h
		goto h
	}
	m.StepsLeft = a - 1
	bf = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, q, h-1, A)
	b = m.M
	a = m.StepsLeft
	if bf == 0 {
		goto a
	}
	aq = h
h:
	aa = h + 32
	ab = aq
	ac = i
	ad = l
i:
	aP = V + 1
	if aP != K {
		h = aa
		q = ab
		A = ac
		V = aP
		an = ad
		goto D
	}
	ar = aa
	as = ab
	at = ac
	au = ad
g:
	d = ar
	r = as
	s = at
	C = o
	D = au
	goto b
J:
	aD = c & 1024
	if aD != 0 {
		goto K
	}
	aE = 2048
L:
	J = aD + 56320
	o = aE
	goto c
s:
	if c&-2048 == 55296 {
		goto J
	}
	J = ag
	o = c >> 5
	goto c
t:
	a2 = int32(*(*uint16)(unsafe.Add(b, uint32(e+4160+int32(uint32(c)>>10)&4194302))))
	ah = a2
	goto u
K:
	aE = 1728
	goto L
z:
	if n == i {
		goto M
	}
	if c <= f {
		goto N
	}
	m.StepsLeft = a - 1
	a5 = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, f, c-1, n)
	b = m.M
	a = m.StepsLeft
	if a5 != 0 {
		d = u
		r = c
		s = i
		C = x
		D = l
		goto b
	}
	goto a
M:
	d = u
	r = f
	s = i
	C = x
	D = t
	goto b
N:
	d = u
	r = c
	s = i
	C = x
	D = l
	goto b
A:
	K = 64
	goto B
C:
	g = c
	p = f
	y = n
	L = ai
	aj = t
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto P
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	aI = 2
	a8 = *(*int32)(unsafe.Add(b, uint32(a7+L<<(uint(aI)%32)+o<<(uint(aI)%32)+2176)))
	z = a8
Q:
	if base.B2i32(z == aj)&base.B2i32(31 < g-p) == 0 {
		goto R
	}
	R = g + 32
	S = p
	T = y
	U = aj
j:
	aL = L + 1
	if aL != K {
		g = R
		p = S
		y = T
		L = aL
		aj = U
		goto O
	}
	ar = R
	as = S
	at = T
	au = U
	goto g
S:
	v = g
	al = 0
	N = p
	O = y
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*uint16)(unsafe.Add(b, uint32(al+(e+z<<1)))))
	if am == O {
		P = N
		Q = O
		goto k
	}
	if v <= N {
		goto U
	}
	m.StepsLeft = a - 1
	ba = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, N, v-1, O)
	b = m.M
	a = m.StepsLeft
	if ba == 0 {
		goto a
	}
	P = v
	Q = am
k:
	aJ = v + 1
	aK = al + 2
	if aK != 64 {
		v = aJ
		al = aK
		N = P
		O = Q
		goto T
	}
	R = aJ
	S = P
	T = Q
	U = z
	goto j
P:
	a6 = int32(*(*uint16)(unsafe.Add(b, uint32(aH+L<<1))))
	z = a6 << 2
	goto Q
R:
	if z != l {
		goto S
	}
	if y == i {
		goto V
	}
	if g <= p {
		ak = g
		goto l
	}
	m.StepsLeft = a - 1
	a9 = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, p, g-1, y)
	b = m.M
	a = m.StepsLeft
	if a9 == 0 {
		goto a
	}
	ak = g
l:
	R = g + 32
	S = ak
	T = i
	U = l
	goto j
V:
	ak = p
	goto l
U:
	P = v
	Q = am
	goto k
E:
	bb = int32(*(*uint16)(unsafe.Add(b, uint32(aH+V<<1))))
	B = bb << 2
	goto F
G:
	aa = h + 32
	ab = q
	ac = A
	ad = an
	goto i
H:
	w = h
	ao = 0
	W = q
	X = A
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = *(*int32)(unsafe.Add(b, uint32(ao+(I+B<<2))))
	if ap == X {
		Y = W
		Z = X
		goto m
	}
	if w <= W {
		goto X
	}
	m.StepsLeft = a - 1
	be = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, W, w-1, X)
	b = m.M
	a = m.StepsLeft
	if be == 0 {
		goto a
	}
	Y = w
	Z = ap
m:
	aN = w + 1
	aO = ao + 4
	if aO != 128 {
		w = aN
		ao = aO
		W = Y
		X = Z
		goto W
	}
	aa = aN
	ab = Y
	ac = Z
	ad = B
	goto i
X:
	Y = w
	Z = ap
	goto m
I:
	aq = q
	goto h
x:
	if j <= E {
		aw = G
		ax = j
		ay = ae
		goto f
	}
	m.StepsLeft = a - 1
	bl = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, E, j-1, F)
	b = m.M
	a = m.StepsLeft
	if bl == 0 {
		goto a
	}
	aw = G
	ax = j
	ay = ae
	goto f
v:
	aS = 1114112
	if aS <= j {
		goto Y
	}
	aT = j
Z:
	aW = aT
	goto y
Y:
	aT = aS
	goto Z
w:
	aU = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if I == 0 {
		bh = int32(*(*uint16)(unsafe.Add(b, uint32(e+aU<<1))))
		G = bh
		goto e
	}
	bg = *(*int32)(unsafe.Add(b, uint32(I+aU<<2)))
	G = bg
	goto e
}
func Fn9026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, e, aJ, aK, B, aL, q, U, aM, C, D, aN, f, E, V, F int32
	var W, aO, c, aP, d, r, aQ, s, X, t, Y, u, aR, aS, Z, aa int32
	var aT, ab, ac, aU, aV, ad, ae, G, aW, aX, af, ag, H, aY, ah, I int32
	var g, J, ai, h, aZ, aj, i, a0, j, v, a1, K, L, ak, w, al int32
	var am, an, N, a2, x, ao, ap, k, a3, a4, aq, ar, a5, as, at, a6 int32
	var a7, au, av, O, a8, a9, aw, ax, P, ba, ay, bb, az, bc, l, y int32
	var bd, aA, n, be, o, z, bf, Q, R, aB, A, aC, bg, bh, p, S int32
	var aD, T, aE, bi, bj, aF, bk, aG, bl, aH, bm int32
	aI = m.G0
	e = aI - 48
	m.G0 = e
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if aJ&1 == 0 {
		goto o
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if bi&4 == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aF = bj - 4
	bk = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = bk - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aH = bl - 4
	if aH == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
c:
	bm = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(bm)
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = 0
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return l3
o:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 25543456
	B = e + 12
	aL = m.G0
	q = aL - 32
	m.G0 = q
	U = *(*int32)(unsafe.Add(a, _consts[91]))
	if U == 0 {
		goto p
	}
	C = U
q:
	if B == C {
		goto r
	}
	D = e + 16
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aN != 2 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if f == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = 0
	if base.B2i32(E == V)|base.B2i32(E == 25542640) == V {
		goto s
	}
t:
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = 0
	if base.B2i32(F == W)|base.B2i32(F == 25542640) == W {
		goto u
	}
v:
	if f == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
d:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aO)
	m.StepsLeft = b - 1
	Fn8478(m, D, C+4)
	a = m.M
	b = m.StepsLeft
r:
	m.G0 = q + 32
	m.StepsLeft = b - 1
	c = Fn9063(m, l1, B)
	a = m.M
	b = m.StepsLeft
	aP = m.G0
	d = aP - 16
	m.G0 = d
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	m.StepsLeft = b - 1
	aQ = Fn8754(m, l3, 157, -1, 1, r, r)
	a = m.M
	b = m.StepsLeft
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if aQ == r {
		goto w
	}
	X = s&15 | 16
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(X)
	t = l3 + 6
	if s&2 != 0 {
		ab = t
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if Y != 0 {
		ab = Y
		goto j
	}
	u = X
x:
	if u&1 != 0 {
		goto y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Z = base.I32_extend16_s(u)
	if Z < 0 {
		goto z
	}
	aa = Z >> 5
A:
	if aa == 0 {
		goto a
	}
	aT = u & 30
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(aT)
a:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = 25543456
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bh != 2 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if p == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aD = 0
	if base.B2i32(S == aD)|base.B2i32(S == 25542640) == aD {
		goto B
	}
C:
	T = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aE = 0
	if base.B2i32(T == aE)|base.B2i32(T == 25542640) == aE {
		goto D
	}
E:
	if p == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 0
	m.StepsLeft = b - 1
	aM = Fn8475(m, q+28)
	a = m.M
	b = m.StepsLeft
	C = aM
	goto q
s:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto v
j:
	ac = 8637602
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch aU {
	case 0:
		G = ac
		goto e
	case 1:
		goto F
	case 2:
		goto G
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
w:
	u = s
	goto x
y:
	aR = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(aR)
	goto a
z:
	aa = aS
	goto A
g:
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if x&2 != 0 {
		goto H
	}
	ay = ba
I:
	m.StepsLeft = b - 1
	bb = Fn8435(m, O, P, as, ay, d+12)
	a = m.M
	b = m.StepsLeft
	az = 0
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bc <= az {
		goto J
	}
	l = az
K:
	if l < -1 {
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if y&16 == 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aA = y & 2
	if aA != 0 {
		goto L
	}
	n = bd
M:
	if l == -1 {
		goto N
	}
	if l < n {
		goto O
	}
	aB = n
P:
	A = aB
Q:
	if A <= 1023 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = A
	aC = y | -32
S:
	bg = aC & 65519
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(bg)
	goto a
T:
	P = l2 + 19
	goto g
e:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch aW {
	case 0:
		H = ac
		goto h
	case 1:
		goto U
	case 2:
		goto V
	default:
		goto f
	}
F:
	G = c + 19
	goto e
G:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if ad != 0 {
		goto W
	}
	ae = 8637602
X:
	G = ae
	goto e
W:
	ae = ad
	goto X
h:
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if s&2 != 0 {
		goto Y
	}
	ah = aY
Z:
	m.StepsLeft = b - 1
	I = Fn8435(m, G, H, ab, ah, d+12)
	a = m.M
	b = m.StepsLeft
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	J = 0
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ai <= J {
		goto aa
	}
	h = J
ab:
	if base.B2i32(g&16 == J)|base.B2i32(h < -1) == 0 {
		goto ac
	}
	an = g
ad:
	if ai != 15 {
		goto a
	}
	if I < -1 {
		k = an
		goto k
	}
	N = 0
	m.StepsLeft = b - 1
	a2 = Fn8754(m, l3, I, -1, 1, N, N)
	a = m.M
	b = m.StepsLeft
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if a2 == N {
		goto ae
	}
	ao = x&15 | 16
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(ao)
	if x&2 != 0 {
		as = t
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if ap != 0 {
		as = ap
		goto l
	}
	k = ao
k:
	if k&1 != 0 {
		goto af
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aq = base.I32_extend16_s(k)
	if aq < 0 {
		goto ag
	}
	ar = aq >> 5
ah:
	if ar == 0 {
		goto a
	}
	a5 = k & 30
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(a5)
	goto a
U:
	H = l2 + 19
	goto h
V:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	af = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if af != 0 {
		goto ai
	}
	ag = 8637602
aj:
	H = ag
	goto h
ai:
	ag = af
	goto aj
Y:
	ah = 29
	goto Z
aa:
	h = I
	goto ab
ac:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aj = g & 2
	if aj != 0 {
		goto ak
	}
	i = aZ
al:
	if h == -1 {
		goto am
	}
	if h < i {
		goto an
	}
	ak = i
ao:
	w = ak
ap:
	if w <= 1023 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = w
	al = g | -32
ar:
	am = al & 65519
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(am)
	an = am
	goto ad
ak:
	i = 29
	goto al
am:
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if aj != 0 {
		goto as
	}
	j = a0
at:
	if i <= 0 {
		L = j
		goto m
	}
	v = j
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if a1 == 0 {
		L = v
		goto m
	}
	K = v + 2
	if uint32(K) < uint32(j+i<<1) {
		v = K
		goto au
	}
	L = K
m:
	w = (L - j) >> 1
	goto ap
as:
	j = t
	goto at
an:
	ak = h
	goto ao
aq:
	al = g&31 | w<<5
	goto ar
l:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	at = 8637602
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch a6 {
	case 0:
		O = at
		goto i
	case 1:
		goto av
	case 2:
		goto aw
	default:
		goto f
	}
ae:
	k = x
	goto k
af:
	a3 = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(a3)
	goto a
ag:
	ar = a4
	goto ah
i:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch a8 {
	case 0:
		P = at
		goto g
	case 1:
		goto T
	case 2:
		goto ax
	default:
		goto f
	}
av:
	O = c + 19
	goto i
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	au = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if au != 0 {
		goto ay
	}
	av = 8637602
az:
	O = av
	goto i
ay:
	av = au
	goto az
ax:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if aw != 0 {
		goto aA
	}
	ax = 8637602
aB:
	P = ax
	goto g
aA:
	ax = aw
	goto aB
H:
	ay = 29
	goto I
J:
	l = bb
	goto K
L:
	n = 29
	goto M
N:
	be = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if aA != 0 {
		goto aC
	}
	o = be
aD:
	if n <= 0 {
		R = o
		goto n
	}
	z = o
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if bf == 0 {
		R = z
		goto n
	}
	Q = z + 2
	if uint32(Q) < uint32(o+n<<1) {
		z = Q
		goto aE
	}
	R = Q
n:
	A = (R - o) >> 1
	goto Q
aC:
	o = t
	goto aD
O:
	aB = l
	goto P
R:
	aC = y&31 | A<<5
	goto S
B:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto E
}
func Fn9284(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, s, b, c, d, k, l, g, t, u, n, o, i, v, p, h int32
	var w, q, r, j, x, y int32
	_, _ = x, y
	f = 0
	s = m.G0
	b = s - 3488
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+3484)) = f
	c = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+3420)) = uint16(c)
	d = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+3416)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+3356)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+3292)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+3288)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+3228)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+3164)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+3100)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+3096)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+3036)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+3032)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2972)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2908)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2904)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2844)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2780)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2776)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2716)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2712)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2652)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2648)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2588)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2524)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2520)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2460)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2396)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2332)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2328)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2268)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2204)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2200)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2140)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2076)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2072)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+2012)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+2008)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+1948)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+1944)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+1884)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+1880)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+1820)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+1816)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+1756)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+1752)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+1692)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+1628)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+1564)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+1560)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+1500)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+1436)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+1372)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+1308)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+1304)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+1244)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+1180)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+1116)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+1052)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+988)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+924)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+920)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+860)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+796)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+792)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+732)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+668)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+604)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+540)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+476)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+412)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+348)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+284)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 25870760
	*(*int32)(unsafe.Add(a, uint32(b)+3480)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = 25870780
	k = b + 68
	base.MemoryFill(m, k, f, int32(65))
	m.StepsLeft = e - 1
	Fn9282(m, b+136, l1, b+276, b)
	a = m.M
	e = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.StepsLeft = e - 1
	l = Fn9285(m, k, l0)
	a = m.M
	e = m.StepsLeft
	m.StepsLeft = e - 1
	g = Fn8750(m, l, l, f)
	a = m.M
	e = m.StepsLeft
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if t == f {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	o = base.I32_extend16_s(n)
	if o < 0 {
		goto b
	}
	i = o >> 5
c:
	if i <= 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if n&2 != 0 {
		goto d
	}
	p = v
e:
	h = 0
f:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(h+p))))
	if w != 97 {
		goto g
	}
	r = h >> 1
	if r < 0 {
		goto a
	}
	j = 0
	m.StepsLeft = e - 1
	x = Fn8759(m, g, r, 1, j, j, j)
	a = m.M
	e = m.StepsLeft
a:
	m.StepsLeft = e - 1
	y = Fn9286(m, b+276)
	a = m.M
	e = m.StepsLeft
	m.G0 = b + 3488
	m.StepsLeft = e
	return
b:
	i = u
	goto c
d:
	p = g + 6
	goto e
g:
	q = h + 2
	if i<<1 != q {
		h = q
		goto f
	}
	goto a
	goto a
}
func Fn9757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, c, al, am, an, s, ao, t, u, v, ap, aq, ar, as, w, at int32
	var x, au, y, z, av, A, B, C, aw, ax, ay, az, D, aA, E, aB int32
	var F, G, aC, H, I, aD, aE, aF, aG, J, aH, aI, K, d, L, aJ int32
	var k, e, N, O, P, Q, g, aK, R, S, T, U, V, i, aL, aM int32
	var W, X, l, aN, aO, Y, aP, n, f, Z, aa, ab, ac, h, aQ, ad int32
	var ae, af, ag, ah, j, aR, aS, ai, aj, o, aT, aU, aV int32
	var p, q, r int64
	_, _, _, _, _, _, _ = ap, aw, aD, aF, aO, aU, aV
	ak = m.G0
	c = ak - 80
	m.G0 = c
	al = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < al {
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if am == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, _consts[102]))
	if I <= 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = I
d:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aI)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25808064
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 52
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
e:
	if l3 == 1 {
		goto o
	}
	K = 2232
p:
	d = l1 + K + base.B2i32(l2 != 0)<<6
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if L&1 != 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = base.I32_extend16_s(L)
	if k < 0 {
		goto q
	}
	e = k >> 5
r:
	N = e & (e >> 31)
	O = e - N
	if e < O {
		goto s
	}
	P = O
t:
	Q = 0
	if Q <= e {
		goto u
	}
	g = Q
v:
	if g <= 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if k&2 != 0 {
		goto w
	}
	R = aK
x:
	S = N<<1 + R
	if S == 25886876 {
		goto g
	}
	T = 9
	if uint32(T) <= uint32(g) {
		goto y
	}
	U = g
z:
	V = U + 1
	i = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(i+S))))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[103]))))
	if aL != aM {
		goto f
	}
	W = 1
	X = V - W
	if W < X {
		V = X
		i = i + 2
		goto A
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25886876
	if g != 9 {
		goto h
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25808064
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 52
	aN = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	aO = Fn8670(m, l0, aN, l)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	*(*int32)(unsafe.Add(a, _consts[102])) = J
	aH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aH <= 0 {
		goto e
	}
	goto d
B:
	m.StepsLeft = b - 1
	aD = Fn8705(m, G)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	aF = Fn8705(m, aE)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(l4)))
	J = aG
	goto i
n:
	*(*int32)(unsafe.Add(a, _consts[106])) = 1363
	an = 1
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(an)
	*(*int32)(unsafe.Add(a, _consts[107])) = 5639
	m.StepsLeft = b - 1
	s = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = 0
a:
	m.StepsLeft = b - 1
	z = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto D
	}
	av = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(av)
	A = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	B = c + 16
	C = 0
	m.StepsLeft = b - 1
	aw = Fn8749(m, B, 25886896, C, 15)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ax = Fn8729(m, z, B, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[105])) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if ay&4 == C {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+32))
	D = az - 4
	aA = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aA - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	F = aB - 4
	if F == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
c:
	G = *(*int32)(unsafe.Add(a, _consts[104]))
	if G == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, _consts[105]))
	if aC != 0 {
		goto B
	}
j:
	H = 7
	*(*int32)(unsafe.Add(a, uint32(l4))) = H
	J = H
	goto i
C:
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(ao)
	t = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	u = c + 16
	v = 0
	m.StepsLeft = b - 1
	ap = Fn8749(m, u, 25886876, v, 9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aq = Fn8729(m, s, u, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[104])) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if ar&4 == v {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	w = as - 4
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	x = at - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+32))
	y = au - 4
	if y == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	*(*int32)(unsafe.Add(a, _consts[105])) = 0
	goto j
h:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if Y&1 != 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = base.I32_extend16_s(Y)
	if n < 0 {
		goto E
	}
	f = n >> 5
F:
	Z = f & (f >> 31)
	aa = f - Z
	if f < aa {
		goto G
	}
	ab = aa
H:
	ac = 0
	if ac <= f {
		goto I
	}
	h = ac
J:
	if h <= 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if n&2 != 0 {
		goto K
	}
	ad = aQ
L:
	ae = Z<<1 + ad
	if ae == 25886896 {
		goto l
	}
	af = 15
	if uint32(af) <= uint32(h) {
		goto M
	}
	ag = h
N:
	ah = ag + 1
	j = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(j+ae))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[108]))))
	if aR != aS {
		goto k
	}
	ai = 1
	aj = ah - ai
	if ai < aj {
		ah = aj
		j = j + 2
		goto O
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25886896
	if h != 15 {
		goto m
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25808064
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 52
	aT = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	aU = Fn8670(m, l0, aT, o)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25886876
	goto h
o:
	K = 2040
	goto p
q:
	e = aJ
	goto r
s:
	P = e
	goto t
u:
	g = P
	goto v
w:
	R = d + 6
	goto x
y:
	U = T
	goto z
m:
	m.StepsLeft = b - 1
	aV = Fn8729(m, l0, d, l4)
	a = m.M
	b = m.StepsLeft
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25886896
	goto m
E:
	f = aP
	goto F
G:
	ab = f
	goto H
I:
	h = ab
	goto J
K:
	ad = d + 6
	goto L
M:
	ag = af
	goto N
}
func Fn9785(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, i, c, e, j, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, g, R, S, T, U, V, W, X, Y, h, f int32
	var d int64
	k = m.G0
	i = k - 16
	m.G0 = i
	m.StepsLeft = b - 1
	c = Fn1061(m, 164)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 7
		f = 0
	} else {
		d = 0
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
		e = 25886584
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(c))) = 25888008
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(c)+28)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+36)) = d
		*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
		*(*int64)(unsafe.Add(a, uint32(c)+68)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+64)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+76)) = d
		*(*int64)(unsafe.Add(a, uint32(c)+88)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+84)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+96)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+104)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+116)) = d
		*(*int64)(unsafe.Add(a, uint32(c)+108)) = d
		*(*int64)(unsafe.Add(a, uint32(c)+128)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+124)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+136)) = d
		*(*int64)(unsafe.Add(a, uint32(c)+148)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+144)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+156)) = d
		*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
		j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		l = *(*int32)(unsafe.Add(a, uint32(j)))
		n = *(*int32)(unsafe.Add(a, uint32(l)+36))
		m.StepsLeft = b - 1
		o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, j, -8, i+12)
		a = m.M
		b = m.StepsLeft
		if o != 0 {
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 3
			m.StepsLeft = b - 1
			p = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 1
			m.StepsLeft = b - 1
			q = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 2
			m.StepsLeft = b - 1
			r = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 0
			m.StepsLeft = b - 1
			s = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 4294967299
			m.StepsLeft = b - 1
			t = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 4294967297
			m.StepsLeft = b - 1
			u = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 4294967298
			m.StepsLeft = b - 1
			v = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 4294967296
			m.StepsLeft = b - 1
			w = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
			*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
			*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
			*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 8589934595
			m.StepsLeft = b - 1
			x = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 8589934593
			m.StepsLeft = b - 1
			y = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 8589934594
			m.StepsLeft = b - 1
			z = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 8589934592
			m.StepsLeft = b - 1
			A = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(c)+60)) = x
			*(*int32)(unsafe.Add(a, uint32(c)+56)) = z
			*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
			*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 12884901891
			m.StepsLeft = b - 1
			B = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 12884901889
			m.StepsLeft = b - 1
			C = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 12884901890
			m.StepsLeft = b - 1
			D = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 12884901888
			m.StepsLeft = b - 1
			E = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(c)+80)) = B
			*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
			*(*int32)(unsafe.Add(a, uint32(c)+72)) = C
			*(*int32)(unsafe.Add(a, uint32(c)+68)) = E
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 17179869187
			m.StepsLeft = b - 1
			F = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 17179869185
			m.StepsLeft = b - 1
			G = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 17179869186
			m.StepsLeft = b - 1
			H = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 17179869184
			m.StepsLeft = b - 1
			I = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(c)+100)) = F
			*(*int32)(unsafe.Add(a, uint32(c)+96)) = H
			*(*int32)(unsafe.Add(a, uint32(c)+92)) = G
			*(*int32)(unsafe.Add(a, uint32(c)+88)) = I
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 21474836483
			m.StepsLeft = b - 1
			J = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 21474836481
			m.StepsLeft = b - 1
			K = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 21474836482
			m.StepsLeft = b - 1
			L = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 21474836480
			m.StepsLeft = b - 1
			N = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(c)+120)) = J
			*(*int32)(unsafe.Add(a, uint32(c)+116)) = L
			*(*int32)(unsafe.Add(a, uint32(c)+112)) = K
			*(*int32)(unsafe.Add(a, uint32(c)+108)) = N
			O = *(*int32)(unsafe.Add(a, uint32(l1)))
			if 0 < O {
				P = *(*int32)(unsafe.Add(a, uint32(c)))
				Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
				m.StepsLeft = b - 1
				m.T0[Q].(func(*base.Module, int32))(m, c)
				a = m.M
				b = m.StepsLeft
				f = 0
			} else {
				m.StepsLeft = b - 1
				g = Fn1061(m, 16)
				a = m.M
				b = m.StepsLeft
				if g == 0 {
					f = 0
				} else {
					*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
					*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
					*(*int32)(unsafe.Add(a, uint32(g))) = 25887764
					R = *(*int32)(unsafe.Add(a, uint32(l0)+248))
					*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
					f = g
				}
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 34359738371
			m.StepsLeft = b - 1
			S = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 34359738369
			m.StepsLeft = b - 1
			T = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 34359738370
			m.StepsLeft = b - 1
			U = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int64)(unsafe.Add(a, uint32(l0)+252)) = 34359738368
			m.StepsLeft = b - 1
			V = Fn9784(m, l0, l1)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(c)+120)) = S
			*(*int32)(unsafe.Add(a, uint32(c)+116)) = U
			*(*int32)(unsafe.Add(a, uint32(c)+112)) = T
			*(*int32)(unsafe.Add(a, uint32(c)+108)) = V
			W = *(*int32)(unsafe.Add(a, uint32(l1)))
			if 0 < W {
				X = *(*int32)(unsafe.Add(a, uint32(c)))
				Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
				m.StepsLeft = b - 1
				m.T0[Y].(func(*base.Module, int32))(m, c)
				a = m.M
				b = m.StepsLeft
				f = 0
			} else {
				m.StepsLeft = b - 1
				h = Fn1061(m, 16)
				a = m.M
				b = m.StepsLeft
				if h == 0 {
					f = 0
				} else {
					*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
					*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
					*(*int32)(unsafe.Add(a, uint32(h))) = 25887764
					f = h
				}
			}
		}
	}
	m.G0 = i + 16
	m.StepsLeft = b
	return f
}
func Fn9838(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, bN, b, Q, ao, bO, bP, ap, aq, ar, as, at, au, bQ, k, w int32
	var R, S, bR, av, aw, ax, ay, bS, T, x, r, az, bT, bU, bV, bW int32
	var aA, y, l, bX, aB, bY, U, f, V, W, aC, X, bZ, n, b0, b1 int32
	var h, z, s, aD, b2, A, aE, b3, b4, aF, b5, aG, aH, Y, B, b6 int32
	var aI, aJ, aK, aL, aM, C, D, aN, E, b7, aO, F, b8, aP, Z, aQ int32
	var b9, ca, aR, aS, aT, cb, cc, cd, aU, ce, aV, cf, aW, cg, ch, aX int32
	var ci, aY, cj, aZ, aa, G, ck, cl, d, a0, cm, e, cn, a1, co, i int32
	var cp, H, a2, cq, cr, cs, ab, ct, cu, cv, cw, cx, cy, cz, a3, cA int32
	var cB, a4, a5, I, a6, ac, cC, o, cD, a7, cE, ad, cF, a8, a9, t int32
	var ae, J, cG, cH, p, g, cI, af, ba, bb, bc, j, bd, be, bf, ag int32
	var bg, bh, bi, ah, bj, K, L, bk, cJ, ai, bl, bm, bn, bo, bp, cK int32
	var bq, br, cL, bs int32
	var u, cM, aj, bt, N, O, ak, bu, cN, al, bv, cO, bw, am, bx, cP int64
	var by, bz, bA, bB, bC, bD, bE, bF, an, bG, bH, bI, bJ, bK, bL, q int64
	var v, bM int64
	P = 0
	bN = m.G0
	b = bN - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+176)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b + 177
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+4)))
	if ao&17 != 0 {
		goto s
	}
	if ao&2 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	aq = l0 + 8
	ar = l0 + 4
	as = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = as + at<<1
	if as == 0 {
		aw = au
		ax = aq
		ay = ar
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = bQ - at
	w = au
	R = aq
	S = ar
u:
	if k < 0 {
		goto v
	}
	if uint32(k) <= 1023 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	av = 65512
x:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	T = w
	x = R
	r = S
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	if az&17 != 0 {
		goto y
	}
	if az&2 != 0 {
		goto z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25837860
	aA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aA == 0 {
		goto i
	}
	y = aA
	l = bW - bV
A:
	if l < 0 {
		goto B
	}
	if uint32(l) <= 1023 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aB = 65512
D:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	*(*uint16)(unsafe.Add(a, uint32(b)+100)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	U = y
j:
	f = b + 168
	V = b + 96
	W = b + 164
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(V)+4)))
	X = base.I32_extend16_s(aC)
	if aC&17 != 0 {
		n = 0
		goto k
	}
	if X&2 != 0 {
		n = b + 102
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(V)+16))
	n = bZ
k:
	b0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 0 < b0 {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if X < 0 {
		goto E
	}
	h = X >> 5
F:
	z = n
	s = h
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if s < 0 {
		goto H
	}
	if s == 0 {
		goto l
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	A = b2
	aE = s - 1
I:
	if uint32(A&65535) <= 127 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(W))) = 26
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25837860
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	if cc&4 == 0 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aU = cd - 4
	ce = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = ce - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	if aV != 0 {
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aW = cf - 4
	if aW == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, aW)
	a = m.M
	c = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if cg&4 == 0 {
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aX = ch - 4
	ci = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = ci - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aY != 0 {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aZ = cj - 4
	if aZ == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, aZ)
	a = m.M
	c = m.StepsLeft
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aa == 26 {
		br = 65811
		goto m
	}
	if 0 < aa {
		br = aa
		goto m
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25882208
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(G)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(G)
	ck = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	cM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cM
	d = b + 96
	a0 = b + 32
	cm = m.G0
	e = cm - 112
	m.G0 = e
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if cn == 1 {
		goto M
	}
N:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = i
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aj
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aj
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(i)
	*(*uint8)(unsafe.Add(a, uint32(e)+108)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = -999999999
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = 4294967291705032713
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 34
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 36
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = 3
	bt = *(*int64)(unsafe.Add(a, uint32(b+8)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bt
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bt
	m.StepsLeft = c - 1
	Fn9893(m, e+24, e+8, a0)
	a = m.M
	c = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if i < cp {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(H)+8)))
	if a2 < 0 {
		goto O
	}
	ab = a2
P:
	if ab&48 != 0 {
		goto Q
	}
	if ab&64 != 0 {
		goto R
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if cx == 0 {
		goto S
	}
T:
	m.StepsLeft = c - 1
	Fn9523(m, d, e+24)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9517(m, d)
	a = m.M
	c = m.StepsLeft
a:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	if cz == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a3 == 25542640 {
		goto n
	}
	m.StepsLeft = c - 1
	Fn1062(m, a3)
	a = m.M
	c = m.StepsLeft
n:
	m.G0 = e + 112
	cA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cA <= 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65811
W:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if cK != 1 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if bq == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, bq)
	a = m.M
	c = m.StepsLeft
f:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if cL == 0 {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if bs == 25542640 {
		goto o
	}
	m.StepsLeft = c - 1
	Fn1062(m, bs)
	a = m.M
	c = m.StepsLeft
o:
	m.G0 = b + 224
	m.StepsLeft = c
	return
g:
	bS = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(bS)
	T = aw
	x = ax
	r = ay
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = bO << 1
	ax = l0 + 8
	ay = l0 + 4
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25837860
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = bP - ap
	w = Q + ap<<1 + 6
	R = l0 + 8
	S = l0 + 4
	goto u
v:
	bR = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(bR)
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	T = w
	x = R
	r = S
	goto h
w:
	av = k<<5 | 8
	goto x
i:
	bY = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+100)) = uint16(bY)
	U = 0
	goto j
y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25837860
	goto i
z:
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25837860
	y = b + 38
	l = bU - bT
	goto A
B:
	bX = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+100)) = uint16(bX)
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	U = y
	goto j
C:
	aB = l<<5 | 8
	goto D
c:
	goto L
E:
	h = b1
	goto F
l:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	aF = 0
	m.StepsLeft = c - 1
	b5 = Fn8438(m, f, h+b4+1, aF, W)
	a = m.M
	c = m.StepsLeft
	if b5 == aF {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+52))
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < h {
		goto X
	}
	aR = aH
	aS = aG
Y:
	aT = aS + h
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aT
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(aT+aR))) = uint8(cb)
	goto c
H:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if aD != 0 {
		A = aD
		aE = s
		goto I
	}
	goto l
J:
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>3)&8188)+uint32(_consts[109])))
	if int32(uint32(b3)>>(uint(A)%32))&1 != 0 {
		z = z + 2
		s = aE
		goto G
	}
	goto K
X:
	Y = aG + aH
	if h&1 != 0 {
		goto Z
	}
	aK = Y
	aL = n
	aM = h
aa:
	if h != 1 {
		goto ab
	}
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+52))
	aR = b9
	aS = ca
	goto Y
Z:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if uint32(B) <= 127 {
		goto ad
	}
ae:
	aI = 0
af:
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aI)
	aJ = 1
	aK = Y + aJ
	aL = n + 2
	aM = h - aJ
	goto aa
ad:
	b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>3)&8188)+uint32(_consts[109])))
	if int32(uint32(b6)>>(uint(B)%32))&1 != 0 {
		aI = B
		goto af
	}
	goto ae
ab:
	C = aK
	D = aL
	aN = aM + 2
ag:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if uint32(E) <= 127 {
		goto ah
	}
ai:
	aO = 0
aj:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aO)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(D+2))))
	if uint32(F) <= 127 {
		goto ak
	}
al:
	aP = 0
am:
	*(*uint8)(unsafe.Add(a, uint32(C+1))) = uint8(aP)
	Z = 2
	aQ = aN - Z
	if Z < aQ {
		C = C + Z
		D = D + 4
		aN = aQ
		goto ag
	}
	goto ac
ah:
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>3)&8188)+uint32(_consts[109])))
	if int32(uint32(b7)>>(uint(E)%32))&1 != 0 {
		aO = E
		goto aj
	}
	goto ai
ak:
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>3)&8188)+uint32(_consts[109])))
	if int32(uint32(b8)>>(uint(F)%32))&1 != 0 {
		aP = F
		goto am
	}
	goto al
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = br
	goto f
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if a1 != 25542640 {
		goto an
	}
ao:
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(co)
	goto N
an:
	m.StepsLeft = c - 1
	Fn1062(m, a1)
	a = m.M
	c = m.StepsLeft
	goto ao
O:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cr = cq | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(cr)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	ab = cs
	goto P
Q:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cu = ct | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(cu)
	goto a
R:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cw = cv | 2
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(cw)
	goto a
S:
	cy = *(*int32)(unsafe.Add(a, uint32(H)))
	if cy == 1 {
		goto a
	}
	goto T
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	I = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if a5 < I {
		goto aq
	}
	a9 = r
ar:
	t = a4
	ae = a9
p:
	N = 0
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	p = cG + cH
	g = J + p - 1
	if g < 0 {
		q = N
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(d)+48))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if cI == 1 {
		goto as
	}
	ak = base.I64_extend_i32_u(g)
	if g != 0 {
		goto at
	}
	bJ = N
	bK = ak
au:
	bk = base.I32_wrap_i64(bK) - p
	if uint32(bk) <= 15 {
		goto av
	}
	bL = 0
aw:
	q = bJ*10 + bL
b:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if cJ&1 != 0 {
		goto ax
	}
	v = q
ay:
	if v == 0 {
		goto az
	}
	ai = 0
	if base.I32_extend16_s(t) <= ai {
		goto aA
	}
	bl = ai
aB:
	if v == 5 {
		goto aC
	}
	bm = 5
aD:
	if v == 1 {
		goto aE
	}
	bn = bm
aF:
	bo = bl
	bM = v
	bp = bn
aG:
	*(*int64)(unsafe.Add(a, uint32(l1)+20)) = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+18)) = uint16(bo)
	*(*uint16)(unsafe.Add(a, uint32(l1)+16)) = uint16(t)
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(l1))) = bp
	goto W
U:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if cB&6 == 0 {
		goto ap
	}
	goto V
aq:
	a6 = 0
	ac = a6 - I
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	o = a6
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(o+cC))))
	if cD == 46 {
		goto aI
	}
	a8 = o + 1
	if ac+a8 != 0 {
		o = a8
		goto aH
	}
	a9 = ac
	goto ar
aI:
	a7 = o - I + 1
	cE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cE == 0 {
		t = a7
		ae = ac
		goto p
	}
	ad = a4 + I - 1
	cF = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ad + cF - o
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad - o
	t = a7
	ae = ad
	goto p
at:
	bz = 1
	bA = ak + bz
	bj = 2
	K = g - p
	L = g<<(uint(bj)%32) - p<<(uint(bj)%32)
	bB = 0
	bC = ak
	bD = bA & 4294967294
aJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(K) <= 15 {
		goto aK
	}
	bE = 0
aL:
	if uint32(K-1) <= 15 {
		goto aM
	}
	bF = 0
aN:
	an = (bB*10+bE)*10 + bF
	bG = 2
	bH = bC - bG
	bI = bD - bG
	if base.B2i32(bI == 0) == 0 {
		K = K - 2
		L = L - 8
		bB = an
		bC = bH
		bD = bI
		goto aJ
	}
	if bA&bz == 0 {
		q = an
		goto b
	}
	bJ = an
	bK = bH
	goto au
q:
	ah = bi - p
	if base.B2i32(ah < 0)|base.B2i32(J <= ah) != 0 {
		goto aO
	}
	cP = int64(*(*int8)(unsafe.Add(a, uint32(ah+af))))
	by = cP
aP:
	q = by + bx*10
	goto b
aQ:
	ba = 1
	bb = g + ba
	bc = g
	j = p ^ -1 + g
	bd = bb & -2
	bu = N
aR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	be = j + 1
	if be < 0 {
		al = 0
		goto r
	}
	if J <= be {
		al = 0
		goto r
	}
	cN = int64(*(*int8)(unsafe.Add(a, uint32(j+af+1))))
	al = cN
r:
	bv = 10
	bf = 0
	if base.B2i32(j < bf)|base.B2i32(J <= j) == bf {
		goto aS
	}
	bw = 0
aT:
	ag = 2
	bg = bc - ag
	am = bw + (al+bu*bv)*bv
	bh = bd - ag
	if bh != 0 {
		bc = bg
		j = j - ag
		bd = bh
		bu = am
		goto aR
	}
	if bb&ba == 0 {
		q = am
		goto b
	}
	bi = bg
	bx = am
	goto q
as:
	af = base.I32_wrap_i64(O)
	if g != 0 {
		goto aQ
	}
	bi = g
	bx = N
	goto q
aS:
	cO = int64(*(*int8)(unsafe.Add(a, uint32(j+af))))
	bw = cO
	goto aT
aO:
	by = 0
	goto aP
aK:
	bE = int64(uint64(O)>>(uint(base.I64_extend_i32_u(L))%64)) & 15
	goto aL
aM:
	bF = int64(uint64(O)>>(uint(base.I64_extend_i32_u(L-4))%64)) & 15
	goto aN
av:
	bL = int64(uint64(O)>>(uint(base.I64_extend_i32_u(bk<<2))%64)) & 15
	goto aw
ax:
	v = 0 - q
	goto ay
az:
	bo = ae
	bM = 65810
	bp = 9
	goto aG
aA:
	bl = ai - t
	goto aB
aC:
	bm = 7
	goto aD
aE:
	bn = 6
	goto aF
}
func Fn10070(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, ay, az, aA, aB, b9, ca, cb, d, cc, cd, c, ce, cf, cg int32
	var ch, g, j, aC, ci, k, aD, cj, l, n, ck, o, aE, cl, aF, cm int32
	var aG, aH, p, q, r, aI, aJ, aK, s, aL, t, aM, aN, cn, aO, co int32
	var u, v, cp, w, aP, cq, aQ, cr, aR, aS, x, y, z, aT, aU, aV int32
	var A, aW, B, aX, cs, aY, ct, C, D, cu, E, aZ, cv, a0, cw, a1 int32
	var a2, F, G, H, a3, a4, a5, I, a6, J, a7, cx, a8, cy, K, L int32
	var cz, N, a9, cA, ba, cB, bb, bc, O, P, Q, bd, be, bf, R, bg int32
	var S, bh, cC, bi, cD, T, U, cE, V, bj, cF, bk, cG, bl, bm, W int32
	var X, Y, bn, bo, bp, Z, bq, aa, br, cH, bs, cI, ab, ac, cJ, ad int32
	var bt, cK, bu, cL, bv, bw, ae, af, ag, bx, by, bz, ah, bA, ai, bB int32
	var cM, bC, cN, aj, ak, cO, al, bD, cP, bE, cQ, bF, bG, am, an, ao int32
	var bH, bI, bJ, ap, bK, aq, bL, bM, bN, bO, cR, cS, bP, bQ, ar, cT int32
	var cU, bR, bS, as, cV, bT, bU, bV, bW, cW, cX, bX, bY, at, cY, cZ int32
	var bZ, b0, au, c0, b1, b2, b3, b4, c1, c2, b5, b6, av, c3, c4, b7 int32
	var b8, aw, c5, f, ax, h int32
	e = 0
	m.StepsLeft = b - 1
	i = Fn899(m, l1, 25872728, 25895488, e)
	a = m.M
	b = m.StepsLeft
	if i == e {
		h = e
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ay == 0 {
		h = e
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if az == 0 {
		h = e
		goto c
	}
	aA = 8
	aB = 0
	m.StepsLeft = b - 1
	b9 = Fn9835(m, ay+aA, az+aA, aB)
	a = m.M
	b = m.StepsLeft
	if b9 == aB {
		h = e
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+156))
	m.StepsLeft = b - 1
	d = m.T0[cb].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+156))
	m.StepsLeft = b - 1
	c = m.T0[cd].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	if d == c {
		ax = 1
		goto d
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2424)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2424)))
	if ce != cf {
		goto b
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2425)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2425)))
	if cg != ch {
		goto b
	}
	g = -1856
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = d + g
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(j+1864))))
	if aC&1 != 0 {
		goto s
	}
	k = c + g
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(k+1864))))
	if aD&1 != 0 {
		f = e
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(j+1868)))
	l = base.I32_extend16_s(aC)
	if l < 0 {
		goto t
	}
	n = l >> 5
u:
	ck = *(*int32)(unsafe.Add(a, uint32(k+1868)))
	o = base.I32_extend16_s(aD)
	if o < 0 {
		goto v
	}
	aE = o >> 5
w:
	if n != aE {
		f = e
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(j+1876)))
	if l&2 != 0 {
		goto x
	}
	aF = cl
y:
	cm = *(*int32)(unsafe.Add(a, uint32(k+1876)))
	if o&2 != 0 {
		goto z
	}
	aG = cm
A:
	aH = n << 1
	p = 0
	if aH == p {
		t = p
		goto k
	}
	q = aF
	r = aG
	aI = aH
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aJ == aK {
		goto C
	}
	t = aJ - aK
k:
	if t != 0 {
		f = e
		goto a
	}
D:
	aM = g - -64
	if aM != 0 {
		g = aM
		goto r
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2044)))
	if aN&1 != 0 {
		goto E
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2044)))
	if aO&1 != 0 {
		f = e
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+2048))
	u = base.I32_extend16_s(aN)
	if u < 0 {
		goto F
	}
	v = u >> 5
G:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+2048))
	w = base.I32_extend16_s(aO)
	if w < 0 {
		goto H
	}
	aP = w >> 5
I:
	if v != aP {
		f = e
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+2056))
	if u&2 != 0 {
		goto J
	}
	aQ = cq
K:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+2056))
	if w&2 != 0 {
		goto L
	}
	aR = cr
M:
	aS = v << 1
	x = 0
	if aS == x {
		B = x
		goto l
	}
	y = aQ
	z = aR
	aT = aS
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aU == aV {
		goto O
	}
	B = aU - aV
l:
	if B != 0 {
		f = e
		goto a
	}
P:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2236)))
	if aX&1 != 0 {
		goto Q
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2236)))
	if aY&1 != 0 {
		f = e
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	C = base.I32_extend16_s(aX)
	if C < 0 {
		goto R
	}
	D = C >> 5
S:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	E = base.I32_extend16_s(aY)
	if E < 0 {
		goto T
	}
	aZ = E >> 5
U:
	if D != aZ {
		f = e
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+2248))
	if C&2 != 0 {
		goto V
	}
	a0 = cv
W:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+2248))
	if E&2 != 0 {
		goto X
	}
	a1 = cw
Y:
	a2 = D << 1
	F = 0
	if a2 == F {
		J = F
		goto m
	}
	G = a0
	H = a1
	a3 = a2
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a4 == a5 {
		goto aa
	}
	J = a4 - a5
m:
	if J != 0 {
		f = e
		goto a
	}
ab:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2108)))
	if a7&1 != 0 {
		goto ac
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2108)))
	if a8&1 != 0 {
		f = e
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+2112))
	K = base.I32_extend16_s(a7)
	if K < 0 {
		goto ad
	}
	L = K >> 5
ae:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+2112))
	N = base.I32_extend16_s(a8)
	if N < 0 {
		goto af
	}
	a9 = N >> 5
ag:
	if L != a9 {
		f = e
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+2120))
	if K&2 != 0 {
		goto ah
	}
	ba = cA
ai:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+2120))
	if N&2 != 0 {
		goto aj
	}
	bb = cB
ak:
	bc = L << 1
	O = 0
	if bc == O {
		S = O
		goto n
	}
	P = ba
	Q = bb
	bd = bc
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if be == bf {
		goto am
	}
	S = be - bf
n:
	if S != 0 {
		f = e
		goto a
	}
an:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2300)))
	if bh&1 != 0 {
		goto ao
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2300)))
	if bi&1 != 0 {
		f = e
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+2304))
	T = base.I32_extend16_s(bh)
	if T < 0 {
		goto ap
	}
	U = T >> 5
aq:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+2304))
	V = base.I32_extend16_s(bi)
	if V < 0 {
		goto ar
	}
	bj = V >> 5
as:
	if U != bj {
		f = e
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+2312))
	if T&2 != 0 {
		goto at
	}
	bk = cF
au:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+2312))
	if V&2 != 0 {
		goto av
	}
	bl = cG
aw:
	bm = U << 1
	W = 0
	if bm == W {
		aa = W
		goto o
	}
	X = bk
	Y = bl
	bn = bm
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bo == bp {
		goto ay
	}
	aa = bo - bp
o:
	if aa != 0 {
		f = e
		goto a
	}
az:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2172)))
	if br&1 != 0 {
		goto aA
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2172)))
	if bs&1 != 0 {
		f = e
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+2176))
	ab = base.I32_extend16_s(br)
	if ab < 0 {
		goto aB
	}
	ac = ab >> 5
aC:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+2176))
	ad = base.I32_extend16_s(bs)
	if ad < 0 {
		goto aD
	}
	bt = ad >> 5
aE:
	if ac != bt {
		f = e
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)+2184))
	if ab&2 != 0 {
		goto aF
	}
	bu = cK
aG:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+2184))
	if ad&2 != 0 {
		goto aH
	}
	bv = cL
aI:
	bw = ac << 1
	ae = 0
	if bw == ae {
		ai = ae
		goto p
	}
	af = bu
	ag = bv
	bx = bw
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if by == bz {
		goto aK
	}
	ai = by - bz
p:
	if ai != 0 {
		f = e
		goto a
	}
aL:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2364)))
	if bB&1 != 0 {
		goto aM
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2364)))
	if bC&1 != 0 {
		f = e
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+2368))
	aj = base.I32_extend16_s(bB)
	if aj < 0 {
		goto aN
	}
	ak = aj >> 5
aO:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+2368))
	al = base.I32_extend16_s(bC)
	if al < 0 {
		goto aP
	}
	bD = al >> 5
aQ:
	if ak != bD {
		f = e
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)+2376))
	if aj&2 != 0 {
		goto aR
	}
	bE = cP
aS:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+2376))
	if al&2 != 0 {
		goto aT
	}
	bF = cQ
aU:
	bG = ak << 1
	am = 0
	if bG == am {
		aq = am
		goto q
	}
	an = bE
	ao = bF
	bH = bG
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bI == bJ {
		goto aW
	}
	aq = bI - bJ
q:
	if aq != 0 {
		f = e
		goto a
	}
aX:
	bL = 1928
	bM = d + bL
	bN = c + bL
	bO = 8637602
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+4)))
	switch cR {
	case 0:
		ar = bO
		goto e
	case 1:
		goto aY
	case 2:
		goto aZ
	default:
	}
a0:
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return h
d:
	h = ax
	goto c
b:
	ax = 0
	goto d
a:
	ax = f
	goto d
s:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c+g+1864))))
	if ci&1 != 0 {
		goto D
	}
	goto b
t:
	n = cj
	goto u
v:
	aE = ck
	goto w
x:
	aF = j + 1866
	goto y
z:
	aG = k + 1866
	goto A
C:
	s = 1
	aL = aI - s
	if aL != 0 {
		q = q + s
		r = r + s
		aI = aL
		goto B
	}
	t = p
	goto k
E:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2044)))
	if cn&1 != 0 {
		goto P
	}
	goto b
F:
	v = co
	goto G
H:
	aP = cp
	goto I
J:
	aQ = d + 2046
	goto K
L:
	aR = c + 2046
	goto M
O:
	A = 1
	aW = aT - A
	if aW != 0 {
		y = y + A
		z = z + A
		aT = aW
		goto N
	}
	B = x
	goto l
Q:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2236)))
	if cs&1 != 0 {
		goto ab
	}
	goto b
R:
	D = ct
	goto S
T:
	aZ = cu
	goto U
V:
	a0 = d + 2238
	goto W
X:
	a1 = c + 2238
	goto Y
aa:
	I = 1
	a6 = a3 - I
	if a6 != 0 {
		G = G + I
		H = H + I
		a3 = a6
		goto Z
	}
	J = F
	goto m
ac:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2108)))
	if cx&1 != 0 {
		goto an
	}
	goto b
ad:
	L = cy
	goto ae
af:
	a9 = cz
	goto ag
ah:
	ba = d + 2110
	goto ai
aj:
	bb = c + 2110
	goto ak
am:
	R = 1
	bg = bd - R
	if bg != 0 {
		P = P + R
		Q = Q + R
		bd = bg
		goto al
	}
	S = O
	goto n
ao:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2300)))
	if cC&1 != 0 {
		goto az
	}
	goto b
ap:
	U = cD
	goto aq
ar:
	bj = cE
	goto as
at:
	bk = d + 2302
	goto au
av:
	bl = c + 2302
	goto aw
ay:
	Z = 1
	bq = bn - Z
	if bq != 0 {
		X = X + Z
		Y = Y + Z
		bn = bq
		goto ax
	}
	aa = W
	goto o
aA:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2172)))
	if cH&1 != 0 {
		goto aL
	}
	goto b
aB:
	ac = cI
	goto aC
aD:
	bt = cJ
	goto aE
aF:
	bu = d + 2174
	goto aG
aH:
	bv = c + 2174
	goto aI
aK:
	ah = 1
	bA = bx - ah
	if bA != 0 {
		af = af + ah
		ag = ag + ah
		bx = bA
		goto aJ
	}
	ai = ae
	goto p
aM:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2364)))
	if cM&1 != 0 {
		goto aX
	}
	goto b
aN:
	ak = cN
	goto aO
aP:
	bD = cO
	goto aQ
aR:
	bE = d + 2366
	goto aS
aT:
	bF = c + 2366
	goto aU
aW:
	ap = 1
	bK = bH - ap
	if bK != 0 {
		an = an + ap
		ao = ao + ap
		bH = bK
		goto aV
	}
	aq = am
	goto q
a1:
	if base.B2i32(cV == 0) == 0 {
		goto b
	}
	bT = 1964
	bU = d + bT
	bV = c + bT
	bW = 8637602
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+4)))
	switch cW {
	case 0:
		at = bW
		goto f
	case 1:
		goto a2
	case 2:
		goto a3
	default:
	}
a4:
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b - 1
	cV = Fn1015(m, ar, as)
	a = m.M
	b = m.StepsLeft
	goto a1
a5:
	as = d + 1947
	goto g
e:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+4)))
	switch cT {
	case 0:
		as = bO
		goto g
	case 1:
		goto a5
	case 2:
		goto a6
	default:
		goto a0
	}
aY:
	ar = c + 1947
	goto e
aZ:
	cS = *(*int32)(unsafe.Add(a, uint32(bN)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if bP != 0 {
		goto a7
	}
	bQ = 8637602
a8:
	ar = bQ
	goto e
a7:
	bQ = bP
	goto a8
a6:
	cU = *(*int32)(unsafe.Add(a, uint32(bM)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if bR != 0 {
		goto a9
	}
	bS = 8637602
ba:
	as = bS
	goto g
a9:
	bS = bR
	goto ba
bb:
	if base.B2i32(c0 == 0) == 0 {
		f = e
		goto a
	}
	b1 = 2000
	b2 = d + b1
	b3 = c + b1
	b4 = 8637602
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+4)))
	switch c1 {
	case 0:
		av = b4
		goto h
	case 1:
		goto bc
	case 2:
		goto bd
	default:
	}
be:
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	c0 = Fn1015(m, at, au)
	a = m.M
	b = m.StepsLeft
	goto bb
bf:
	au = d + 1983
	goto i
f:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+4)))
	switch cY {
	case 0:
		au = bW
		goto i
	case 1:
		goto bf
	case 2:
		goto bg
	default:
		goto a4
	}
a2:
	at = c + 1983
	goto f
a3:
	cX = *(*int32)(unsafe.Add(a, uint32(bV)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	if bX != 0 {
		goto bh
	}
	bY = 8637602
bi:
	at = bY
	goto f
bh:
	bY = bX
	goto bi
bg:
	cZ = *(*int32)(unsafe.Add(a, uint32(bU)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if bZ != 0 {
		goto bj
	}
	b0 = 8637602
bk:
	au = b0
	goto i
bj:
	b0 = bZ
	goto bk
bl:
	f = base.B2i32(c5 == 0)
	goto a
j:
	m.StepsLeft = b - 1
	c5 = Fn1015(m, av, aw)
	a = m.M
	b = m.StepsLeft
	goto bl
bm:
	aw = d + 2019
	goto j
h:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+4)))
	switch c3 {
	case 0:
		aw = b4
		goto j
	case 1:
		goto bm
	case 2:
		goto bn
	default:
		goto be
	}
bc:
	av = c + 2019
	goto h
bd:
	c2 = *(*int32)(unsafe.Add(a, uint32(b3)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if b5 != 0 {
		goto bo
	}
	b6 = 8637602
bp:
	av = b6
	goto h
bo:
	b6 = b5
	goto bp
bn:
	c4 = *(*int32)(unsafe.Add(a, uint32(b2)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if b7 != 0 {
		goto bq
	}
	b8 = 8637602
br:
	aw = b8
	goto j
bq:
	b8 = b7
	goto br
}
func Fn10359(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, ba, b, bb, bc, bd, q, be, w, Q, R, bf, S, T, bg, r int32
	var x, U, bh, V, s, W, bi, bj, bk, h, y, l, bl, d, X, z int32
	var Y, A, Z, bm, B, f, n, bn, bo, aa, C, ab, D, bp, bq, ac int32
	var ad, ae, br, af, bs, E, F, ag, ah, j, bt, ai, aj, ak, bu, al int32
	var bv, am, an, bw, bx, by, ao, bz, ap, bA, aq, ar, bB, t, G, as int32
	var bC, at, u, au, bD, bE, bF, i, H, o, bG, e, av, I, aw, J int32
	var ax, bH, K, g, p, bI, bJ, ay, L, az, N, bK, bL, aA, aB, aC int32
	var bM, aD, bN, O, P, aE, aF, k, bO, aG, aH, aI, bP, aJ, bQ, aK int32
	var aL, bR, bS, bT, aM, bU, aN, bV, aO, bW, bX, aP, bY, aQ, bZ, aR int32
	var b0, b1, aS, b2, aT, b3, aU, b4, b5, aV, b6, aW, b7, aX, b8, b9 int32
	var aY, ca, aZ, cb, a0, cc, cd, a1, ce, a2, cf, a3, cg, ch, a4, ci int32
	var a5, cj, a6, ck, cl, a7, cm, a8, cn, a9 int32
	var co, cp, cq int64
	_, _, _, _, _ = bd, bj, bw, bE, bR
	v = 0
	ba = m.G0
	b = ba - 496
	m.G0 = b
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bc = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+172)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 25837860
	m.StepsLeft = c - 1
	bd = Fn8749(m, b+168, 25899484, v, 6)
	a = m.M
	c = m.StepsLeft
	if bb&1 != 0 {
		goto p
	}
	q = 25899520
q:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if be != 0 {
		goto r
	}
	S = v
s:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = q
	co = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = co
	m.StepsLeft = c - 1
	Fn8752(m, b+232, b+168, b+32)
	a = m.M
	c = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if T != 0 {
		goto t
	}
	bi = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 25837860
	m.StepsLeft = c - 1
	bj = Fn8749(m, b+104, 25899524, 0, 4)
	a = m.M
	c = m.StepsLeft
u:
	h = b + 296
	y = b + 232
	l = b + 104
	bl = m.G0
	d = bl + -64
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(l)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	Y = z >> 5
	if z < 0 {
		goto v
	}
	A = Y
w:
	Z = 0
	bm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(y)+4)))
	if B < Z {
		goto x
	}
	f = B >> 5
y:
	n = A + f
	if base.B2i32(A < Z) != base.B2i32(n < f) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	if n == 2147483647 {
		goto c
	}
	if n <= 28 {
		goto A
	}
	if 2147483636 < uint32(n) {
		goto c
	}
	aa = (n<<1 + 23) & -16
	m.StepsLeft = c - 1
	C = Fn1061(m, aa)
	a = m.M
	c = m.StepsLeft
	if C == 0 {
		goto c
	}
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ab
	D = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C + D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = int32(uint32(aa-D) >> (uint(ab) % 32))
l:
	if f == 0 {
		goto B
	}
	bq = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if B&2 != 0 {
		goto C
	}
	ac = bq
D:
	ad = 0
	if ad < f {
		goto E
	}
	ae = ad
F:
	m.StepsLeft = c - 1
	br = Fn8749(m, d, ac, f>>31&f, ae)
	a = m.M
	c = m.StepsLeft
	af = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	E = br
	F = af
	ag = bs
	ah = af >> 5
G:
	if F < 0 {
		goto H
	}
	j = ah
I:
	if j != 0 {
		goto J
	}
	al = E
K:
	bv = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(bv)
	am = 25837860
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	an = 0
	m.StepsLeft = c - 1
	bw = Fn8750(m, h, al, an)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bx&4 == an {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ao = by - 4
	bz = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bz - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	if ap != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = bA - 4
	if aq == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, aq)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = d - -64
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 25899534
	cp = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cp
	m.StepsLeft = c - 1
	Fn8752(m, b+360, h, b+16)
	a = m.M
	c = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ar != 0 {
		goto L
	}
	bD = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bD)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25837860
	m.StepsLeft = c - 1
	bE = Fn8749(m, b+40, 25899524, 0, 4)
	a = m.M
	c = m.StepsLeft
M:
	i = b + 424
	H = b + 360
	o = b + 40
	bG = m.G0
	e = bG + -64
	m.G0 = e
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	aw = I >> 5
	if I < 0 {
		goto N
	}
	J = aw
O:
	ax = 0
	bH = *(*int32)(unsafe.Add(a, uint32(H)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if K < ax {
		goto P
	}
	g = K >> 5
Q:
	p = J + g
	if base.B2i32(J < ax) != base.B2i32(p < g) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	if p == 2147483647 {
		goto d
	}
	if p <= 28 {
		goto S
	}
	if 2147483636 < uint32(p) {
		goto d
	}
	ay = (p<<1 + 23) & -16
	m.StepsLeft = c - 1
	L = Fn1061(m, ay)
	a = m.M
	c = m.StepsLeft
	if L == 0 {
		goto d
	}
	az = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = az
	N = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L + N
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = int32(uint32(ay-N) >> (uint(az) % 32))
m:
	if g == 0 {
		goto T
	}
	bL = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if K&2 != 0 {
		goto U
	}
	aA = bL
V:
	aB = 0
	if aB < g {
		goto W
	}
	aC = aB
X:
	m.StepsLeft = c - 1
	bM = Fn8749(m, e, aA, g>>31&g, aC)
	a = m.M
	c = m.StepsLeft
	aD = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	bN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	O = bM
	P = aD
	aE = bN
	aF = aD >> 5
Y:
	if P < 0 {
		goto Z
	}
	k = aF
aa:
	if k != 0 {
		goto ab
	}
	aJ = O
ac:
	bQ = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(bQ)
	aK = 25837860
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	aL = 0
	m.StepsLeft = c - 1
	bR = Fn8750(m, i, aJ, aL)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bS&4 == aL {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = bT - 4
	bU = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = bU - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = bV - 4
	if aO == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, aO)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = e - -64
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 25899538
	cq = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b))) = cq
	m.StepsLeft = c - 1
	Fn8752(m, l0, i, b)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 25837860
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+428)))
	if bW&4 == 0 {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+440))
	aP = bX - 4
	bY = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = bY - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ != 0 {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+440))
	aR = bZ - 4
	if aR == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, aR)
	a = m.M
	c = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25837860
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if b0&4 == 0 {
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aS = b1 - 4
	b2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT != 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aU = b3 - 4
	if aU == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, aU)
	a = m.M
	c = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 25837860
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+364)))
	if b4&4 == 0 {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	aV = b5 - 4
	b6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	if aW != 0 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	aX = b7 - 4
	if aX == 25542640 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, aX)
	a = m.M
	c = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 25837860
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+300)))
	if b8&4 == 0 {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	aY = b9 - 4
	ca = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = ca - 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	if aZ != 0 {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+312))
	a0 = cb - 4
	if a0 == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, a0)
	a = m.M
	c = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 25837860
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if cc&4 == 0 {
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a1 = cd - 4
	ce = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = ce - 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	if a2 != 0 {
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a3 = cf - 4
	if a3 == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, a3)
	a = m.M
	c = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 25837860
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+236)))
	if cg&4 == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+248))
	a4 = ch - 4
	ci = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = ci - 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	if a5 != 0 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	a6 = cj - 4
	if a6 == 25542640 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, a6)
	a = m.M
	c = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 25837860
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	if ck&4 == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+184))
	a7 = cl - 4
	cm = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = cm - 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	if a8 != 0 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	a9 = cn - 4
	if a9 == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, a9)
	a = m.M
	c = m.StepsLeft
k:
	m.G0 = b + 496
	m.StepsLeft = c
	return
p:
	q = 25899498
	goto q
r:
	w = q + 2
	Q = v
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = Q + 1
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if bf != 0 {
		w = w + 2
		Q = R
		goto ad
	}
	S = R
	goto s
n:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	goto u
ae:
	bk = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(bk)
	goto n
t:
	bg = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 25837860
	r = *(*int32)(unsafe.Add(a, uint32(T)+32))
	if r == 0 {
		goto ae
	}
	x = 0
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U = x + 2
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(x+r))))
	if bh != 0 {
		x = U
		goto af
	}
	V = 1
	s = (U - 2) >> (uint(V) % 32)
	if s <= 1023 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	W = 65512
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s + V
	goto n
ag:
	W = s<<5 | 8
	goto ah
v:
	A = X
	goto w
x:
	f = bm
	goto y
z:
	bn = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(bn)
	*(*int32)(unsafe.Add(a, uint32(h))) = 25837860
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	goto a
c:
	bp = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bp)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto l
A:
	bo = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bo)
	goto l
B:
	E = d
	F = z
	ag = X
	ah = Y
	goto G
C:
	ac = b + 238
	goto D
E:
	ae = f
	goto F
H:
	j = ag
	goto I
J:
	bt = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if F&2 != 0 {
		goto ai
	}
	ai = bt
aj:
	aj = 0
	if aj < j {
		goto ak
	}
	ak = aj
al:
	m.StepsLeft = c - 1
	bu = Fn8749(m, E, ai, j>>31&j, ak)
	a = m.M
	c = m.StepsLeft
	al = bu
	goto K
ai:
	ai = b + 110
	goto aj
ak:
	ak = j
	goto al
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	goto M
am:
	bF = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bF)
	goto o
L:
	bB = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bB)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25837860
	t = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	if t == 0 {
		goto am
	}
	G = 0
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	as = G + 2
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(t+G))))
	if bC != 0 {
		G = as
		goto an
	}
	at = 1
	u = (as - 2) >> (uint(at) % 32)
	if u <= 1023 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	au = 65512
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + at
	goto o
ao:
	au = u<<5 | 8
	goto ap
N:
	J = av
	goto O
P:
	g = bH
	goto Q
R:
	bI = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(bI)
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	goto b
d:
	bK = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bK)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto m
S:
	bJ = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bJ)
	goto m
T:
	O = e
	P = I
	aE = av
	aF = aw
	goto Y
U:
	aA = b + 366
	goto V
W:
	aC = g
	goto X
Z:
	k = aE
	goto aa
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if P&2 != 0 {
		goto aq
	}
	aG = bO
ar:
	aH = 0
	if aH < k {
		goto as
	}
	aI = aH
at:
	m.StepsLeft = c - 1
	bP = Fn8749(m, O, aG, k>>31&k, aI)
	a = m.M
	c = m.StepsLeft
	aJ = bP
	goto ac
aq:
	aG = b + 46
	goto ar
as:
	aI = k
	goto at
}
func Fn10524(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ac, br, d, r, bs, ad, ae, bt, f, af, g, s, bu, t, bv, ag int32
	var B, u, v, bw, ah, ai, w, C, x, bx, aj, D, y, j, by, l int32
	var bz, ak, al, E, k, bA, am, an, ao, ap, F, bB, aq, b, bC, n int32
	var bD, ar, as, bE, at, G, au, bF, av, aw, ax, H, bG, ay, az, bH int32
	var aA, I, aB, bI, aC, aD, aE, J, bJ, aF, aG, bK, aH, K, bL, aI int32
	var aJ, bM, aK, L, aL, bN, aM, aN, aO, N, bO, aP, aQ, bP, aR, O int32
	var aS, bQ, aT, aU, aV, P, bR, aW, aX, bS, aY, Q, bT, aZ, a0, bU int32
	var a1, R, bV, a2, bW, a3, S, e, a4, bX, o, T, a5, U, a6, a7 int32
	var h, V, W, a8, bY, a9, bZ, X, i, ba, bb, bc, bd, z, be, Y int32
	var bf, b0, A, Z, b1, bg, bh, aa, ab, bi, b2, b3, bj, bk, bl, bm int32
	var bn, p, b4, b5, bo, b6, bp, b7, bq, q int32
	ac = 0
	br = m.G0
	d = br - 128
	m.G0 = d
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(r) < 32 {
		q = ac
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = base.I32_extend16_s(r)
	if ad < 0 {
		goto o
	}
	ae = ad >> 5
p:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = ae
	if r&17 != 0 {
		f = 0
		goto h
	}
	if r&2 != 0 {
		f = l0 + 6
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = bt
h:
	af = d + 124
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	if g <= 0 {
		j = f
		goto e
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(s) <= 255 {
		goto q
	}
	if uint32((s-8234)&65535) < 65508 {
		goto i
	}
	if 23 < uint32((s-8208)&65535) {
		goto f
	}
i:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(f+g<<1-2))))
	if uint32(t) <= 255 {
		goto r
	}
	ag = 65535
	if base.B2i32(uint32((t-8234)&ag) < 65508)|base.B2i32(uint32((t-8208)&ag) < 24) != 0 {
		j = f
		goto e
	}
f:
	B = f
	u = ac
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if uint32(v) <= 255 {
		goto t
	}
	ah = 65535
	if base.B2i32(uint32((v-8234)&ah) < 65508)|base.B2i32(uint32((v-8208)&ah) < 24) != 0 {
		goto j
	}
u:
	ai = u + 1
	if g != ai {
		B = B + 2
		u = ai
		goto s
	}
	D = g
	y = g
k:
	*(*int32)(unsafe.Add(a, uint32(af))) = D - y
	j = f + y<<1
e:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 25837860
	if j == 0 {
		goto v
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+124))
	if l < 0 {
		goto w
	}
	if uint32(l) <= 1023 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = l
	ak = 65512
y:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = l
l:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	al = 8637602
	E = 0
	m.StepsLeft = c - 1
	k = Fn8485(m, d+24, al, E, E, E)
	a = m.M
	c = m.StepsLeft
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	switch bA {
	case 0:
		b = al
		goto d
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	m.StepsLeft = c - 1
	Fn10871(m, 8630079)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = d + 128
	m.StepsLeft = c
	return q
o:
	ae = bs
	goto p
q:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[110]))))
	if bu&4 == 0 {
		goto i
	}
	goto f
r:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[110]))))
	if bv&4 != 0 {
		goto f
	}
	j = f
	goto e
j:
	w = g
	C = g<<1 + f - 2
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if uint32(x) <= 255 {
		goto C
	}
	aj = 65535
	if base.B2i32(uint32((x-8234)&aj) < 65508)|base.B2i32(uint32((x-8208)&aj) < 24) != 0 {
		D = w
		y = u
		goto k
	}
D:
	w = w - 1
	C = C - 2
	goto B
t:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[110]))))
	if bw&4 != 0 {
		goto u
	}
	goto j
C:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[110]))))
	if bx&4 == 0 {
		D = w
		y = u
		goto k
	}
	goto D
v:
	by = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(by)
	goto l
w:
	bz = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(bz)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 0
	goto l
x:
	ak = l<<5 | 8
	goto y
d:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bC != 0 {
		goto E
	}
	a4 = 1
F:
	m.StepsLeft = c - 1
	Fn8792(m, d+60, a4)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = 25543456
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bX != 2 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if o == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = 0
	if base.B2i32(T == a5)|base.B2i32(T == 25542640) == a5 {
		goto G
	}
H:
	U = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a6 = 0
	if base.B2i32(U == a6)|base.B2i32(U == 25542640) == a6 {
		goto I
	}
J:
	if o == 25542640 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, o)
	a = m.M
	c = m.StepsLeft
g:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a7 != 0 {
		goto K
	}
L:
	p = -1
M:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 25837860
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	if b4&4 == 0 {
		q = p
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	bo = b5 - 4
	b6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	if bp != 0 {
		q = p
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	bq = b7 - 4
	if bq == 25542640 {
		q = p
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, bq)
	a = m.M
	c = m.StepsLeft
	q = p
	goto c
z:
	b = k + 19
	goto d
A:
	am = *(*int32)(unsafe.Add(a, uint32(k)+28))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if an != 0 {
		b = an
		goto d
	}
	ao = 8637602
	ap = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if ap != 0 {
		goto N
	}
	F = ao
O:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bB == 64 {
		goto P
	}
	aq = F
Q:
	b = aq
	goto d
N:
	F = ap
	goto O
P:
	aq = ao
	goto Q
E:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if n == 122 {
		e = 1
		goto b
	}
	if n == 101 {
		goto R
	}
	if 97 <= base.I32_extend8_s(n) {
		goto S
	}
	switch n - 65 {
	case 0:
		goto T
	default:
	case 4:
		goto U
	case 7:
		goto V
	case 11:
		goto W
	case 13:
		goto X
	case 19:
		goto Y
	}
a:
	e = 1
b:
	a4 = e
	goto F
R:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bD&223 != 76 {
		goto a
	}
	ar = 4
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if as&223 == 76 {
		goto Z
	}
	at = as
aa:
	G = at & 255
	if base.B2i32(G == 0)|base.B2i32(G == 45) != 0 {
		e = ar
		goto b
	}
	if G != 95 {
		goto a
	}
	e = ar
	goto b
Z:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	at = bE
	goto aa
S:
	switch n - 97 {
	case 0:
		goto ab
	default:
		goto a
	case 7:
	case 11:
		goto ac
	case 13:
		goto ad
	case 19:
		goto ae
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bL&223 != 89 {
		goto a
	}
	aI = 6
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aJ&223 == 69 {
		goto af
	}
	aK = aJ
ag:
	L = aK & 255
	if base.B2i32(L == 0)|base.B2i32(L == 45) != 0 {
		e = aI
		goto b
	}
	if L != 95 {
		goto a
	}
	e = aI
	goto b
ad:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bJ&223 != 76 {
		goto a
	}
	aF = 5
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aG&223 == 68 {
		goto ah
	}
	aH = aG
ai:
	K = aH & 255
	if base.B2i32(K == 0)|base.B2i32(K == 45) != 0 {
		e = aF
		goto b
	}
	if K != 95 {
		goto a
	}
	e = aF
	goto b
ac:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aB&223 != 73 {
		goto aj
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aC = bI
	aD = b + 3
ak:
	if aC&223 != 84 {
		goto a
	}
	aE = 3
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if base.B2i32(J == 0)|base.B2i32(J == 45) != 0 {
		e = aE
		goto b
	}
	if J != 95 {
		goto a
	}
	e = aE
	goto b
ab:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bG&223 != 90 {
		goto a
	}
	ay = 2
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if az&223 == 69 {
		goto al
	}
	aA = az
am:
	I = aA & 255
	if base.B2i32(I == 0)|base.B2i32(I == 45) != 0 {
		e = ay
		goto b
	}
	if I != 95 {
		goto a
	}
	e = ay
	goto b
ae:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if au&223 != 85 {
		goto an
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	av = bF
	aw = b + 3
ao:
	if av&223 != 82 {
		goto a
	}
	ax = 2
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if base.B2i32(H == 0)|base.B2i32(H == 45) != 0 {
		e = ax
		goto b
	}
	if H != 95 {
		goto a
	}
	e = ax
	goto b
an:
	av = au
	aw = b + 2
	goto ao
al:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aA = bH
	goto am
aj:
	aC = aB
	aD = b + 2
	goto ak
ah:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aH = bK
	goto ai
af:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aK = bM
	goto ag
V:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bV&223 != 89 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if a2&223 == 69 {
		goto ap
	}
	a3 = a2
aq:
	S = a3 & 255
	if base.B2i32(S == 0)|base.B2i32(S == 45)|base.B2i32(S == 95) != 0 {
		e = 6
		goto b
	}
	goto a
X:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bT&223 != 76 {
		goto a
	}
	aZ = 5
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if a0&223 == 68 {
		goto ar
	}
	a1 = a0
as:
	R = a1 & 255
	if base.B2i32(R == 0)|base.B2i32(R == 45) != 0 {
		e = aZ
		goto b
	}
	if R != 95 {
		goto a
	}
	e = aZ
	goto b
U:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bR&223 != 76 {
		goto a
	}
	aW = 4
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aX&223 == 76 {
		goto at
	}
	aY = aX
au:
	Q = aY & 255
	if base.B2i32(Q == 0)|base.B2i32(Q == 45) != 0 {
		e = aW
		goto b
	}
	if Q != 95 {
		goto a
	}
	e = aW
	goto b
W:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aS&223 != 73 {
		goto av
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aT = bQ
	aU = b + 3
aw:
	if aT&223 != 84 {
		goto a
	}
	aV = 3
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if base.B2i32(P == 0)|base.B2i32(P == 45) != 0 {
		e = aV
		goto b
	}
	if P != 95 {
		goto a
	}
	e = aV
	goto b
T:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bO&223 != 90 {
		goto a
	}
	aP = 2
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aQ&223 == 69 {
		goto ax
	}
	aR = aQ
ay:
	O = aR & 255
	if base.B2i32(O == 0)|base.B2i32(O == 45) != 0 {
		e = aP
		goto b
	}
	if O != 95 {
		goto a
	}
	e = aP
	goto b
Y:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aL&223 != 85 {
		goto az
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aM = bN
	aN = b + 3
aA:
	if aM&223 != 82 {
		goto a
	}
	aO = 2
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if base.B2i32(N == 0)|base.B2i32(N == 45) != 0 {
		e = aO
		goto b
	}
	if N != 95 {
		goto a
	}
	e = aO
	goto b
az:
	aM = aL
	aN = b + 2
	goto aA
ax:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aR = bP
	goto ay
av:
	aT = aS
	aU = b + 2
	goto aw
at:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aY = bS
	goto au
ar:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	a1 = bU
	goto as
ap:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	a3 = bW
	goto aq
G:
	m.StepsLeft = c - 1
	Fn1062(m, T)
	a = m.M
	c = m.StepsLeft
	goto H
I:
	m.StepsLeft = c - 1
	Fn1062(m, U)
	a = m.M
	c = m.StepsLeft
	goto J
K:
	h = a7
	V = 0
aB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	W = 0
aC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a8 = W + 2
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(W+h))))
	if bY != 0 {
		W = a8
		goto aC
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	if a9&1 != 0 {
		goto m
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+68))
	X = base.I32_extend16_s(a9)
	if X < 0 {
		goto aD
	}
	i = X >> 5
aE:
	ba = i & (i >> 31)
	bb = i - ba
	if i < bb {
		goto aF
	}
	bc = bb
aG:
	bd = 0
	if bd <= i {
		goto aH
	}
	z = bd
aI:
	be = (a8 - 2) >> 1
	if be < 0 {
		goto aJ
	}
	A = be
aK:
	if z < A {
		goto aL
	}
	Z = A
aM:
	if Z <= 0 {
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if X&2 != 0 {
		goto aN
	}
	bg = b1
aO:
	bh = ba<<1 + bg
	if bh == h {
		goto n
	}
	aa = bh
	ab = h
	bi = Z + 1
aP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if b2 != b3 {
		goto m
	}
	bj = 2
	bk = 1
	bl = bi - bk
	if bk < bl {
		aa = aa + bj
		ab = ab + bj
		bi = bl
		goto aP
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	if A == z {
		p = V
		goto M
	}
aQ:
	bm = V + 1
	bn = *(*int32)(unsafe.Add(a, uint32(l1+bm<<2)))
	if bn != 0 {
		h = bn
		V = bm
		goto aB
	}
	goto L
m:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	goto aQ
aD:
	i = bZ
	goto aE
aF:
	bc = i
	goto aG
aH:
	z = bc
	goto aI
aJ:
	Y = 0
aR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bf = Y + 2
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(Y+h))))
	if b0 != 0 {
		Y = bf
		goto aR
	}
	A = (bf - 2) >> 1
	goto aK
aL:
	Z = z
	goto aM
aN:
	bg = d + 66
	goto aO
}
func Fn10702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, aH, b, Q, aI, k, g, R, aJ, C, S, T, U, D, E, aK int32
	var aL, V, F, W, aM, h, e, X, G, Y, Z, aa, l, n, H, I int32
	var aN, ab, aO, ac, o, aP, ad, J, ae, af, ag, aQ, aR, ah, aS, aT int32
	var aU, i, K, ai, aj, f, ak, p, al, am, L, q, aV, an, ao, ap int32
	var aq, r, s, t, aW, ar, u, aX, as, at, v, w, x, j, aY, d int32
	var aZ, au, a0, a1, a2, av, aw, y, a3, ax, N, ay, z, az, a4, a5 int32
	var aA, a6, aB, a7, aC, a8, aD, a9, aE, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, aF, bj, aG, A int32
	var O, P int64
	B = 0
	aH = m.G0
	b = aH - 528
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B < Q {
		A = B
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if k < 0 {
		goto i
	}
	g = k >> 5
j:
	if 129 <= g {
		goto k
	}
	R = 1
	if k&R != 0 {
		D = R
		goto e
	}
	if g <= 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k&2 != 0 {
		goto l
	}
	C = aJ
m:
	S = b + 48
	if C == S {
		goto f
	}
	T = g << 1
	if T == 0 {
		goto g
	}
	base.MemoryCopy(m, S, C, T)
g:
	if 127 < uint32(g) {
		D = -124
		goto e
	}
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(b+48+g<<1))) = uint16(U)
	if Q != -124 {
		goto h
	}
	D = U
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
h:
	E = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	aK = 0
	*(*uint16)(unsafe.Add(a, uint32(g<<1+E))) = uint16(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = c - 1
	V = Fn8593(m, aL, E)
	a = m.M
	c = m.StepsLeft
	if V != 0 {
		A = V
		goto b
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25908112
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = O
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aM = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+464)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 25837860
	h = b + 20
	m.StepsLeft = c - 1
	e = Fn8750(m, b+460, l1, F)
	a = m.M
	c = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(b)+464)))
	if G < F {
		goto n
	}
	Y = G >> 5
o:
	if Y <= 0 {
		goto p
	}
	Z = e + 6
	aa = 0
	l = G
	n = aa
	H = aa
	I = X
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if l&2 != 0 {
		goto r
	}
	ab = aN
s:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(ab+H))))
	if aO == 47 {
		goto t
	}
	i = l
	K = I
u:
	ai = n + 1
	aj = base.I32_extend16_s(i)
	if aj < 0 {
		goto v
	}
	f = aj >> 5
w:
	if ai < f {
		l = i
		n = ai
		H = H + 2
		I = K
		goto q
	}
	if 128 < f {
		goto x
	}
	ak = 0
	if ak < f {
		goto y
	}
	p = ak
z:
	if f <= 0 {
		v = p
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = i & 2
	if am != 0 {
		goto A
	}
	L = al
B:
	if f&1 != 0 {
		goto C
	}
	ap = L
	aq = b + 320
D:
	if f == 1 {
		v = p
		goto c
	}
	r = ap
	s = aq
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if uint32(t) <= 127 {
		goto F
	}
G:
	ar = 0
H:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ar)
	u = int32(*(*uint16)(unsafe.Add(a, uint32(r+2))))
	if uint32(u) <= 127 {
		goto I
	}
J:
	as = 0
K:
	at = s + 1
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(as)
	if b+f+319 != at {
		r = r + 4
		s = s + 2
		goto E
	}
	v = p
c:
	w = b + 320
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(w+v))) = uint8(x)
	P = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = P
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = x
	j = b + 524
	aY = m.G0
	d = aY - 144
	m.G0 = d
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if x < aZ {
		goto a
	}
	if w == 0 {
		goto L
	}
	au = d + 32
	base.MemoryFill(m, au, int32(0), int32(112))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a0 != 0 {
		goto M
	}
	av = W
N:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25856216
	m.StepsLeft = c - 1
	Fn8853(m, av, d+12, b+16, j)
	a = m.M
	c = m.StepsLeft
O:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aw != 0 {
		goto P
	}
Q:
	N = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ay = 0
	if base.B2i32(N == ay)|base.B2i32(N == 25542640) == ay {
		goto R
	}
S:
	z = *(*int32)(unsafe.Add(a, uint32(d)+48))
	az = 0
	if base.B2i32(z == 25542640)|base.B2i32(z == az)|base.B2i32(z == d+52) == az {
		goto T
	}
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if a4 != 19700503 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if a5 != 19641227 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, d+32)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = d + 144
	aA = *(*int32)(unsafe.Add(a, uint32(b)+524))
	if aA <= 0 {
		goto V
	}
W:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+464)))
	aB = a6
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	if aB&4 == 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = a7 - 4
	a8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aE = a9 - 4
	if aE == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, aE)
	a = m.M
	c = m.StepsLeft
d:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ba == 25908490 {
		goto Y
	}
Z:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bb == 25908490 {
		goto aa
	}
ab:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bc == 25908490 {
		goto ac
	}
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bd == 25908490 {
		goto ae
	}
af:
	be = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if be == 25908490 {
		goto ag
	}
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bf == 25908490 {
		goto ai
	}
aj:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bh == 25908490 {
		goto ak
	}
al:
	m.StepsLeft = c - 1
	bi = Fn10704(m, bg, h, l1, l2)
	a = m.M
	c = m.StepsLeft
	aF = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bj <= aF {
		goto am
	}
	aG = aF
an:
	A = aG
b:
	m.G0 = b + 528
	m.StepsLeft = c
	return A
i:
	g = aI
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	A = B
	goto b
f:
	if g < 0 {
		goto h
	}
	goto g
l:
	C = l1 + 6
	goto m
n:
	Y = X
	goto o
p:
	v = 0
	goto c
r:
	ab = Z
	goto s
t:
	ac = -1
	o = 0
	m.StepsLeft = c - 1
	aP = Fn8754(m, e, ac, ac, 1, o, o)
	a = m.M
	c = m.StepsLeft
	ad = base.I32_extend16_s(l)
	if ad < o {
		goto ao
	}
	J = ad >> 5
ap:
	ae = 0
	if base.B2i32(aP == o)|base.B2i32(J <= ae) == ae {
		goto aq
	}
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+464)))
	i = aU
	K = aT
	goto u
ao:
	J = I
	goto ap
aq:
	af = J - 1
	if uint32(n) < uint32(af) {
		goto as
	}
	ag = af
at:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+464)))
	if aR&2 != 0 {
		goto au
	}
	ah = aQ
av:
	aS = 58
	*(*uint16)(unsafe.Add(a, uint32(ag<<1+ah))) = uint16(aS)
	goto ar
as:
	ag = n
	goto at
au:
	ah = Z
	goto av
v:
	f = K
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	aB = i
	goto X
y:
	p = f
	goto z
A:
	L = e + 6
	goto B
C:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if uint32(q) <= 127 {
		goto aw
	}
ax:
	an = 0
ay:
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(an)
	if am != 0 {
		goto az
	}
	ao = al + 2
aA:
	ap = ao
	aq = b + 320 | 1
	goto D
aw:
	aV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>3)&8188)+uint32(_consts[109])))
	if int32(uint32(aV)>>(uint(q)%32))&1 != 0 {
		an = q
		goto ay
	}
	goto ax
az:
	ao = e + 8
	goto aA
F:
	aW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>3)&8188)+uint32(_consts[109])))
	if int32(uint32(aW)>>(uint(t)%32))&1 != 0 {
		ar = t
		goto H
	}
	goto G
I:
	aX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>3)&8188)+uint32(_consts[109])))
	if int32(uint32(aX)>>(uint(u)%32))&1 != 0 {
		as = u
		goto K
	}
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto a
M:
	m.StepsLeft = c - 1
	a1 = Fn8850(m, W, w, au, j)
	a = m.M
	c = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < a2 {
		goto O
	}
	av = a1
	goto N
P:
	y = aw
aB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+64))
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = a3 - 1
	ax = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ax != 0 {
		y = ax
		goto aB
	}
	goto Q
R:
	m.StepsLeft = c - 1
	Fn1062(m, N)
	a = m.M
	c = m.StepsLeft
	goto S
T:
	m.StepsLeft = c - 1
	Fn1062(m, z)
	a = m.M
	c = m.StepsLeft
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aA
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto al
am:
	aG = bi
	goto an
}
func Fn10741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, bT, c, bU, bV, bW, ao, o, bX, ap, t, aq, S, bY, bZ, E int32
	var b0, T, b1, b2, u, f, ar, U, as, b3, at, b4, b5, au, b6, b7 int32
	var b8, b9, ca, av, aw, cb, cc, d, ax, F, ay, cd, ce, h, V, cf int32
	var W, cg, X, az, Y, Z, aA, ch, aB, aC, aD, aE, aF, aG, aH, i int32
	var j, aI, ci, aJ, cj, aK, ck, aL, cl, G, cm, cn, co, cp, aM, aN int32
	var aO, cq, cr, cs, aP, ct, aQ, cu, aR, cv, cw, cx, aS, aT, aU, cy int32
	var v, r, cz, aV, aW, aX, w, cA, cB, H, aY, cC, cD, cE, aZ, I int32
	var cF, x, cG, p, y, cH, cI, a0, cJ, a1, cK, a2, cL, cM, a3, cN int32
	var a4, cO, a5, e, cP, k, aa, cQ, ab, cR, ac, a6, ad, ae, a7, cS int32
	var a8, a9, ba, bb, bc, bd, be, l, n, bf, cT, bg, cU, bh, cV, bi int32
	var cW, J, cX, cY, cZ, c0, bj, bk, bl, c1, c2, c3, bm, c4, bn, c5 int32
	var bo, c6, bp, af, bq, br, K, ag, L, ah, c7, bs, c8, bt, N, c9 int32
	var bu, ai, bv, bw, bx, da, db, by, dc, dd, de, aj, ak, bz, bA, bB int32
	var df, dg, bC, bD, bE, dh, z, s, di, bF, bG, bH, A, dj, dk, O int32
	var bI, dl, dm, dn, bJ, P, do, B, dp, q, C, dq, dr, bK, ds, bL int32
	var dt, bM, du, dv, bN, dw, bO, dx, bP, g, bQ, Q, bR, D, bS, dy int32
	var dz, dA, dB, dC, R, dD, dE, dF int32
	var al, am int64
	an = 0
	bT = m.G0
	c = bT - 112
	m.G0 = c
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+44))
	m.StepsLeft = b - 1
	m.T0[bV].(func(*base.Module, int32, int32, int32))(m, c+16, l2, l4)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if an < bW {
		goto c
	}
	ao = c + 46
	o = an
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bX <= o {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ap != 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	T = *(*int32)(unsafe.Add(a, uint32(b0+o<<2)))
	if 0 <= T {
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	u = E
	f = b2 + T&2147483647
f:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ar != 0 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+o<<2)))
	au = b5
v:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = au
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	m.StepsLeft = b - 1
	b8 = m.T0[b7].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if b8 != 2 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < b9 {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	av = Fn8593(m, ca, f)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto w
	}
	R = av
x:
	if R == 25908492 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(R)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	m.StepsLeft = b - 1
	m.T0[dE].(func(*base.Module, int32, int32, int32, int32, int32))(m, R, f, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
a:
	dF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dF <= 0 {
		o = o + 1
		goto r
	}
c:
	m.G0 = c + 112
	m.StepsLeft = b
	return
s:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+20))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(ap+o<<1))))
	if !(S < aq) {
		bZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
		u = t
		f = bZ + S - aq
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = t
	f = bY + S
	goto f
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	u = E
	f = b1 + T
	goto f
u:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(ar+o<<1))))
	as = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if as <= U {
		goto y
	}
	at = U
z:
	au = at | 1610612736
	goto v
y:
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	at = b3 + (U - as)
	goto z
w:
	m.StepsLeft = b - 1
	aw = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	if uint32(aw) < 5 {
		goto l
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if cb^1635018093|(cc^58) != 0 {
		goto l
	}
	d = c + 40
	ax = 5
	F = f + ax
	ay = aw - ax
	cd = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cd)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	if F != 0 {
		goto A
	}
g:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+48))
	aS = 0
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aT&17 != 0 {
		x = aS
		goto d
	}
	aU = c + 46
	cy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = base.I32_extend16_s(aT)
	if v < 0 {
		goto B
	}
	r = v >> 5
C:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = v & 2
	if aV != 0 {
		goto D
	}
	aW = cz
E:
	if r < aW {
		goto F
	}
	if r == 2147483647 {
		x = aS
		goto d
	}
m:
	H = 0
	aY = 1
	m.StepsLeft = b - 1
	cC = Fn8754(m, d, r+aY, -1, aY, H, H)
	a = m.M
	b = m.StepsLeft
	if cC == H {
		x = H
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cE&2 != 0 {
		goto G
	}
	aZ = cD
H:
	I = aZ
n:
	cF = 0
	*(*uint16)(unsafe.Add(a, uint32(I+r<<1))) = uint16(cF)
	x = I
d:
	m.StepsLeft = b - 1
	cG = Fn8593(m, cx, x)
	a = m.M
	b = m.StepsLeft
	if cG == 0 {
		goto I
	}
	y = 25908492
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if cH&4 == 0 {
		g = y
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a0 = cI - 4
	cJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = cJ - 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	if a1 != 0 {
		g = y
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a2 = cK - 4
	if a2 == 25542640 {
		g = y
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
	g = y
b:
	m.StepsLeft = b - 1
	bQ = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	Q = bQ + 1
	if Q == 0 {
		D = 25542640
		goto o
	}
	m.StepsLeft = b - 1
	bR = Fn1061(m, Q)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		D = bR
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
K:
	if g == 25908492 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	m.StepsLeft = b - 1
	m.T0[dA].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	e = c + 40
	cP = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cP)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	if f != 0 {
		goto L
	}
h:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	af = int32(*(*int16)(unsafe.Add(a, uint32(c)+44)))
	if af < 0 {
		goto M
	}
	bq = af >> 5
N:
	if 0 < bq {
		goto O
	}
P:
	df = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+44))
	bC = 0
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if bD&17 != 0 {
		B = bC
		goto e
	}
	bE = c + 46
	dh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = base.I32_extend16_s(bD)
	if z < 0 {
		goto Q
	}
	s = z >> 5
R:
	di = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = z & 2
	if bF != 0 {
		goto S
	}
	bG = di
T:
	if s < bG {
		goto U
	}
	if s == 2147483647 {
		B = bC
		goto e
	}
p:
	O = 0
	bI = 1
	m.StepsLeft = b - 1
	dl = Fn8754(m, e, s+bI, -1, bI, O, O)
	a = m.M
	b = m.StepsLeft
	if dl == O {
		B = O
		goto e
	}
	dm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dn&2 != 0 {
		goto V
	}
	bJ = dm
W:
	P = bJ
q:
	do = 0
	*(*uint16)(unsafe.Add(a, uint32(P+s<<1))) = uint16(do)
	B = P
e:
	m.StepsLeft = b - 1
	dp = Fn8593(m, dg, B)
	a = m.M
	b = m.StepsLeft
	if dp == 0 {
		goto X
	}
	C = 25908492
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if dq&4 == 0 {
		g = C
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bK = dr - 4
	ds = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = ds - 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	if bL != 0 {
		g = C
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bM = dt - 4
	if bM == 25542640 {
		g = C
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bM)
	a = m.M
	b = m.StepsLeft
	g = C
	goto b
A:
	if ay < 0 {
		goto Z
	}
	h = ay
aa:
	V = 0
	m.StepsLeft = b - 1
	cf = Fn8754(m, d, h, h, V, V, V)
	a = m.M
	b = m.StepsLeft
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if cf != 0 {
		goto ab
	}
	if W&4 == 0 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = cs - 4
	ct = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = ct - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ != 0 {
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = cu - 4
	if aR == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
i:
	cv = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cv)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto g
Z:
	m.StepsLeft = b - 1
	ce = Fn1018(m, F)
	a = m.M
	b = m.StepsLeft
	h = ce
	goto aa
ab:
	if 0 < h {
		goto ac
	}
	aO = W
ad:
	cq = aO&31 | h<<5
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cq)
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	cr = aN | 65504
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cr)
	goto g
ac:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if W&2 != 0 {
		goto af
	}
	X = cg
ag:
	az = h & 7
	if az == 0 {
		goto ah
	}
	Y = F
	Z = X
	aA = az
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(ch)
	aB = Z + 2
	aC = 1
	aD = Y + aC
	aE = aA - aC
	if aE != 0 {
		Y = aD
		Z = aB
		aA = aE
		goto ai
	}
	aF = aD
	aG = aB
	aH = h & -8
aj:
	if 8 <= uint32(h) {
		goto ak
	}
al:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if 1023 < uint32(h) {
		goto ae
	}
	aO = aN
	goto ad
af:
	X = c + 46
	goto ag
ah:
	aF = F
	aG = X
	aH = h
	goto aj
ak:
	i = aF
	j = aG
	aI = aH + 8
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ci)
	aJ = 2
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	*(*uint16)(unsafe.Add(a, uint32(j+aJ))) = uint16(cj)
	aK = 4
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(i+aJ))))
	*(*uint16)(unsafe.Add(a, uint32(j+aK))) = uint16(ck)
	aL = 6
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	*(*uint16)(unsafe.Add(a, uint32(j+aL))) = uint16(cl)
	G = 8
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(i+aK))))
	*(*uint16)(unsafe.Add(a, uint32(j+G))) = uint16(cm)
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	*(*uint16)(unsafe.Add(a, uint32(j+10))) = uint16(cn)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(i+aL))))
	*(*uint16)(unsafe.Add(a, uint32(j+12))) = uint16(co)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	*(*uint16)(unsafe.Add(a, uint32(j+14))) = uint16(cp)
	aM = aI - G
	if G < aM {
		i = i + G
		j = j + 16
		aI = aM
		goto am
	}
	goto al
an:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cL&4 == 0 {
		goto j
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = cM - 4
	cN = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cN - 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	if a4 != 0 {
		goto j
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = cO - 4
	if a5 == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, a5)
	a = m.M
	b = m.StepsLeft
j:
	goto a
B:
	r = cy
	goto C
D:
	aW = 29
	goto E
F:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aV != 0 {
		goto ao
	}
	w = aX
ap:
	if v&8 != 0 {
		goto aq
	}
	if v&4 == 0 {
		I = w
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aX-4)))
	if cB != 1 {
		goto m
	}
	I = w
	goto n
ao:
	w = aU
	goto ap
aq:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(w+r<<1))))
	if cA != 0 {
		goto m
	}
	x = w
	goto d
G:
	aZ = aU
	goto H
I:
	m.StepsLeft = b - 1
	p = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto an
	}
	al = 0
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(p))) = 25908112
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = al
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = 0
	y = p
	goto J
L:
	m.StepsLeft = b - 1
	k = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	aa = 0
	m.StepsLeft = b - 1
	cQ = Fn8754(m, e, k, k, aa, aa, aa)
	a = m.M
	b = m.StepsLeft
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if cQ != 0 {
		goto ar
	}
	if ab&4 == 0 {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bm = c3 - 4
	c4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = c4 - 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	if bn != 0 {
		goto k
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bo = c5 - 4
	if bo == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
k:
	c6 = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(c6)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto h
ar:
	if 0 < k {
		goto as
	}
	bl = ab
at:
	c1 = bl&31 | k<<5
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(c1)
	goto h
au:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	c2 = bk | 65504
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(c2)
	goto h
as:
	cR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ab&2 != 0 {
		goto av
	}
	ac = cR
aw:
	a6 = k & 7
	if a6 == 0 {
		goto ax
	}
	ad = f
	ae = ac
	a7 = a6
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(cS)
	a8 = ae + 2
	a9 = 1
	ba = ad + a9
	bb = a7 - a9
	if bb != 0 {
		ad = ba
		ae = a8
		a7 = bb
		goto ay
	}
	bc = ba
	bd = a8
	be = k & -8
az:
	if 8 <= uint32(k) {
		goto aA
	}
aB:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if 1023 < uint32(k) {
		goto au
	}
	bl = bk
	goto at
av:
	ac = c + 46
	goto aw
ax:
	bc = f
	bd = ac
	be = k
	goto az
aA:
	l = bc
	n = bd
	bf = be + 8
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(cT)
	bg = 2
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	*(*uint16)(unsafe.Add(a, uint32(n+bg))) = uint16(cU)
	bh = 4
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l+bg))))
	*(*uint16)(unsafe.Add(a, uint32(n+bh))) = uint16(cV)
	bi = 6
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	*(*uint16)(unsafe.Add(a, uint32(n+bi))) = uint16(cW)
	J = 8
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l+bh))))
	*(*uint16)(unsafe.Add(a, uint32(n+J))) = uint16(cX)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	*(*uint16)(unsafe.Add(a, uint32(n+10))) = uint16(cY)
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l+bi))))
	*(*uint16)(unsafe.Add(a, uint32(n+12))) = uint16(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	*(*uint16)(unsafe.Add(a, uint32(n+14))) = uint16(c0)
	bj = bf - J
	if J < bj {
		l = l + J
		n = n + 16
		bf = bj
		goto aC
	}
	goto aB
M:
	bq = bp
	goto N
O:
	br = 0
	K = af
	ag = br
	L = br
	ah = bp
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if K&2 != 0 {
		goto aE
	}
	bs = c7
aF:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(bs+ag))))
	if c8 == 58 {
		goto aG
	}
	aj = K
	ak = ah
aH:
	bz = L + 1
	bA = base.I32_extend16_s(aj)
	if bA < 0 {
		goto aI
	}
	bB = bA >> 5
aJ:
	if bz < bB {
		K = aj
		ag = ag + 2
		L = bz
		ah = ak
		goto aD
	}
	goto P
aE:
	bs = ao
	goto aF
aG:
	bt = -1
	N = 0
	m.StepsLeft = b - 1
	c9 = Fn8754(m, e, bt, bt, 1, N, N)
	a = m.M
	b = m.StepsLeft
	bu = base.I32_extend16_s(K)
	if bu < N {
		goto aK
	}
	ai = bu >> 5
aL:
	bv = 0
	if base.B2i32(c9 == N)|base.B2i32(ai <= bv) == bv {
		goto aM
	}
aN:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	de = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	aj = de
	ak = dd
	goto aH
aK:
	ai = ah
	goto aL
aM:
	bw = ai - 1
	if uint32(L) < uint32(bw) {
		goto aO
	}
	bx = bw
aP:
	da = *(*int32)(unsafe.Add(a, uint32(c)+56))
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	if db&2 != 0 {
		goto aQ
	}
	by = da
aR:
	dc = 47
	*(*uint16)(unsafe.Add(a, uint32(bx<<1+by))) = uint16(dc)
	goto aN
aO:
	bx = L
	goto aP
aQ:
	by = ao
	goto aR
aI:
	bB = ak
	goto aJ
aS:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	du = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if du&4 == 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bN = dv - 4
	dw = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = dw - 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	if bO != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bP = dx - 4
	if bP == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
	goto a
Q:
	s = dh
	goto R
S:
	bG = 29
	goto T
U:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bF != 0 {
		goto aT
	}
	A = bH
aU:
	if z&8 != 0 {
		goto aV
	}
	if z&4 == 0 {
		P = A
		goto q
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bH-4)))
	if dk != 1 {
		goto p
	}
	P = A
	goto q
aT:
	A = bE
	goto aU
aV:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(A+s<<1))))
	if dj != 0 {
		goto p
	}
	B = A
	goto e
V:
	bJ = bE
	goto W
X:
	m.StepsLeft = b - 1
	q = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto aS
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(q))) = 25908112
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = am
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 0
	C = q
	goto Y
aW:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = g
	m.StepsLeft = b - 1
	Fn8594(m, c+40, dB, c+12, c+8, 3, l4)
	a = m.M
	b = m.StepsLeft
	dC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dC {
		goto c
	}
	R = g
	goto x
o:
	if Q != 0 {
		goto aX
	}
aY:
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(D+bQ))) = uint8(bS)
	dy = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dy <= bS {
		goto aW
	}
	goto K
aX:
	base.MemoryCopy(m, D, f, Q)
	goto aY
}
func Fn10849(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var v, eY, be, eZ, bf, ap, e0, bg, bh, e1, e2, aq, e3, e4, J, bi int32
	var e5, bj, j, bk, bl, bm, V, bn, bo, bp, bq, br, bs, bt, w, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var e6, bL, bM, bN, bO, W, bP, bQ, bR, bS, bT, bU, bV, x, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, X, l int32
	var Y, c, cc, e7, e8, g, e9, fa, fb, cd, B, C, fc, ar, as, ce int32
	var cf, cg, at, ch, ci, cj, ck, cl, au, i, fd, cm, fe, cn, ff, co int32
	var fg, cp, fh, cq, fi, cr, fj, cs, fk, ct, fl, cu, fm, cv, fn, cw int32
	var fo, cx, fp, cy, fq, cz, fr, cA, fs, av, cB, cC, cD, Z, aa, cE int32
	var aw, D, cF, cG, ax, cH, cI, cJ, ay, cK, cL, ft, az, cM, cN, cO int32
	var cP, aA, aB, cQ, E, cR, cS, fu, cT, fv, cU, fw, cV, fx, aC, cW int32
	var cX, cY, K, aD, cZ, fy, c0, c1, c2, c3, c4, h, c5, c6, c7, fz int32
	var c8, fA, c9, fB, da, fC, db, fD, dc, fE, dd, fF, de, fG, df, fH int32
	var dg, fI, dh, fJ, di, fK, dj, fL, dk, fM, dl, fN, dm, dn, fO, ab int32
	var aE, do, dp, ac, aF, L, aG, aH, dq, dr, aI, ds, dt, du, aJ, dv int32
	var dw, fP, aK, dx, dy, dz, dA, aL, aM, dB, F, dC, dD, fQ, dE, fR int32
	var dF, fS, dG, fT, aN, dH, dI, dJ, aO, aP, dK, fU, fV, dL, dM, dN int32
	var aQ, fW, p, ad, fX, fY, aR, dO, dP, aS, dQ, fZ, aT, f0, aU, dR int32
	var aV, dS, f1, f2, aW, aX, dT, aY, dU, f3, f4, dV, G, y, H, aZ int32
	var dW, dX, z, dY, dZ, d0, d1, d2, f5, ae, N, k, f6, O, P, f7 int32
	var Q, f8, R, f9, d3, ga, af, gb, gc, gd, ge, d4, gf, ag, gg, gh int32
	var gi, gj, d5, gk, ah, gl, gm, gn, gp, d6, gq, ai, gr, gs, gt, gu int32
	var d7, d8, d9, ea, A, eb, ec, ed, ee, gv, gw, gx, gy, gz, ef, d int32
	var e, f, gA, eg, gB, eh, gC, ei, gD, ej, gE, ek, gF, el, gG, em int32
	var gH, en, gI, eo, gJ, ep, gK, eq, gL, er, gM, es, gN, et, gO, eu int32
	var gP, ev, gQ, ew, gR, ex, gS, ey, gT, a0, a1, aj, a2, n, ez, gU int32
	var r, q, gV, o, eA, gW, gX, eB, gY, gZ, eC, g0, g1, eD, g2, g3 int32
	var eE, g4, g5, eF, g6, g7, eG, eH, g8, g9, eI, eJ, a3, ak, s, t int32
	var ha, hb, a4, hc, eK, hd, a5, he, hf, a6, hg, hh, a7, hi, hj, a8 int32
	var hk, hl, a9, hm, hn, u, eL, ho, hp, hq, eM, al, ba, hr, eN, hs int32
	var eO, eP, ht, hu, hv, S, hw, hx, eQ, hy, hz, hA, eR, hB, hC, am int32
	var hD, hE, hF, hG, hH, bb, bc, T, hI, hJ, bd, I, hK, hL, U, eS int32
	var eT, an, hM, eU, eV, eW, ao, hN, hO, eX int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	be = eY
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ap = eZ - (be + bf)
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(v-262+e0) <= uint32(bf) {
		goto n
	}
	X = ap
o:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if Y == 0 {
		goto e
	}
	if uint32(Y) < uint32(X) {
		goto p
	}
	c = X
q:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if X != 0 {
		goto r
	}
	eM = cc
s:
	al = eM + c
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = al
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[111])))
	if uint32(ba+al) < 3 {
		T = al
		goto c
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	eN = hr - ba
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	eO = eN + hs
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eP
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(eO+1))))
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ht & int32(int64(hu)^int64(eP<<(uint(hv)%32)))
	if ba == 0 {
		T = al
		goto c
	}
	S = eN
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	eQ = 2
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hx+S+eQ))))
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eR = hw & int32(int64(hy)^int64(hz<<(uint(hA)%32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eR
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	am = 1
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(hD+eR<<(uint(am)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(hB+hC&S<<(uint(am)%32)))) = uint16(hE)
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*uint16)(unsafe.Add(a, uint32(hF+hG<<(uint(am)%32)))) = uint16(S)
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[111])))
	bb = hH - am
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[111]))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(bc+bb) <= uint32(eQ) {
		T = bc
		goto c
	}
	if bb != 0 {
		S = S + 1
		goto t
	}
	T = bc
c:
	if 261 < uint32(T) {
		goto e
	}
	hI = *(*int32)(unsafe.Add(a, uint32(l0)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	if hJ != 0 {
		be = T
		goto m
	}
e:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112])))
	if uint32(bd) <= uint32(I) {
		goto f
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	U = hK + hL
	if uint32(I) < uint32(U) {
		goto u
	}
	eU = U + 258
	if uint32(eU) <= uint32(I) {
		goto f
	}
	eV = eU - I
	eW = bd - I
	if uint32(eV) < uint32(eW) {
		goto v
	}
	ao = eW
w:
	if ao != 0 {
		goto x
	}
y:
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112])))
	eX = hO + ao
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112]))) = eX
f:
	m.StepsLeft = b
	return
n:
	bg = v - ap
	if bg != 0 {
		goto A
	}
B:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = e1 - v
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aq = e2 - v
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aq
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = e3 - v
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[111])))
	if uint32(aq) < uint32(e4) {
		goto C
	}
D:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bi = 1
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bj = e5 + J<<(uint(bi)%32)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bk = J & 3
	if bk != 0 {
		goto E
	}
	br = J
	bs = bj
F:
	if 3 <= uint32(J-bi) {
		goto G
	}
H:
	bK = 1
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bL = e6 + j<<(uint(bK)%32)
	bM = j & 3
	if bM == 0 {
		goto I
	}
	bN = bM
	bO = bL
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = bO - 2
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	bQ = bP - j
	if uint32(bQ) <= uint32(bP) {
		goto K
	}
	bR = 0
L:
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bR)
	bS = bN - 1
	if bS != 0 {
		bN = bS
		bO = W
		goto J
	}
	bT = j & -4
	bU = W
M:
	if 3 <= uint32(j-bK) {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[113]))) = 1
	X = ap + v
	goto o
A:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, bh, bh+v, bg)
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[111]))) = aq
	goto D
E:
	bl = bk
	bm = bj
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = bm - 2
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	bo = bn - j
	if uint32(bo) <= uint32(bn) {
		goto Q
	}
	bp = 0
R:
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(bp)
	bq = bl - 1
	if bq != 0 {
		bl = bq
		bm = V
		goto P
	}
	br = J & -4
	bs = V
	goto F
Q:
	bp = bo
	goto R
G:
	bt = br
	w = bs - 8
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	bv = bu - j
	if uint32(bv) <= uint32(bu) {
		goto T
	}
	bw = 0
U:
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bw)
	bx = w + 6
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	bz = by - j
	if uint32(bz) <= uint32(by) {
		goto V
	}
	bA = 0
W:
	*(*uint16)(unsafe.Add(a, uint32(bx))) = uint16(bA)
	bB = w + 4
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	bD = bC - j
	if uint32(bD) <= uint32(bC) {
		goto X
	}
	bE = 0
Y:
	*(*uint16)(unsafe.Add(a, uint32(bB))) = uint16(bE)
	bF = w + 2
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	bH = bG - j
	if uint32(bH) <= uint32(bG) {
		goto Z
	}
	bI = 0
aa:
	*(*uint16)(unsafe.Add(a, uint32(bF))) = uint16(bI)
	bJ = bt - 4
	if bJ != 0 {
		bt = bJ
		w = w - 8
		goto S
	}
	goto H
T:
	bw = bv
	goto U
V:
	bA = bz
	goto W
X:
	bE = bD
	goto Y
Z:
	bI = bH
	goto aa
I:
	bT = j
	bU = bL
	goto M
K:
	bR = bQ
	goto L
N:
	bV = bT
	x = bU - 8
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	bX = bW - j
	if uint32(bX) <= uint32(bW) {
		goto ac
	}
	bY = 0
ad:
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(bY)
	bZ = x + 6
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ))))
	b1 = b0 - j
	if uint32(b1) <= uint32(b0) {
		goto ae
	}
	b2 = 0
af:
	*(*uint16)(unsafe.Add(a, uint32(bZ))) = uint16(b2)
	b3 = x + 4
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b3))))
	b5 = b4 - j
	if uint32(b5) <= uint32(b4) {
		goto ag
	}
	b6 = 0
ah:
	*(*uint16)(unsafe.Add(a, uint32(b3))) = uint16(b6)
	b7 = x + 2
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	b9 = b8 - j
	if uint32(b9) <= uint32(b8) {
		goto ai
	}
	ca = 0
aj:
	*(*uint16)(unsafe.Add(a, uint32(b7))) = uint16(ca)
	cb = bV - 4
	if cb != 0 {
		bV = cb
		x = x - 8
		goto ab
	}
	goto O
ac:
	bY = bX
	goto ad
ae:
	b2 = b1
	goto af
ag:
	b6 = b5
	goto ah
ai:
	ca = b9
	goto aj
p:
	c = Y
	goto q
r:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	g = e7 + e8 + cc
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Y - c
	if c != 0 {
		goto ak
	}
al:
	fa = *(*int32)(unsafe.Add(a, uint32(l)+28))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+24))
	switch fb - 1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
g:
	ho = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ho + c
	hp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = hp + c
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	eM = hq
	goto s
ak:
	e9 = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, g, e9, c)
	goto al
an:
	fW = *(*int32)(unsafe.Add(a, uint32(l)+48))
	p = 0
	if g == p {
		goto ao
	}
	ad = fW ^ -1
	if 23 <= uint32(c) {
		goto ap
	}
	a0 = ad
	a1 = g
	aj = c
aq:
	if 8 <= uint32(aj) {
		goto ar
	}
	ak = a0
	s = a1
	t = aj
as:
	if t == 0 {
		u = ak
		goto a
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	hb = *(*int32)(unsafe.Add(a, uint32((ha^ak)&255<<2)+uint32(_consts[114])))
	a4 = hb ^ int32(uint32(ak)>>8)
	if t == 1 {
		u = a4
		goto a
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	eK = 2
	hd = *(*int32)(unsafe.Add(a, uint32((hc^a4)&255<<(uint(eK)%32))+uint32(_consts[114])))
	a5 = hd ^ int32(uint32(a4)>>8)
	if t == eK {
		u = a5
		goto a
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	hf = *(*int32)(unsafe.Add(a, uint32((he^a5)&255<<2)+uint32(_consts[114])))
	a6 = hf ^ int32(uint32(a5)>>8)
	if t == 3 {
		u = a6
		goto a
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	hh = *(*int32)(unsafe.Add(a, uint32((hg^a6)&255<<2)+uint32(_consts[114])))
	a7 = hh ^ int32(uint32(a6)>>8)
	if t == 4 {
		u = a7
		goto a
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	hj = *(*int32)(unsafe.Add(a, uint32((hi^a7)&255<<2)+uint32(_consts[114])))
	a8 = hj ^ int32(uint32(a7)>>8)
	if t == 5 {
		u = a8
		goto a
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	hl = *(*int32)(unsafe.Add(a, uint32((hk^a8)&255<<2)+uint32(_consts[114])))
	a9 = hl ^ int32(uint32(a8)>>8)
	if t == 6 {
		u = a9
		goto a
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	hn = *(*int32)(unsafe.Add(a, uint32((hm^a9)&255<<2)+uint32(_consts[114])))
	u = hn ^ int32(uint32(a9)>>8)
a:
	eL = u ^ -1
at:
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = eL
	goto g
am:
	cd = *(*int32)(unsafe.Add(a, uint32(l)+48))
	B = cd & 65535
	C = int32(uint32(cd) >> 16)
	if c == 1 {
		goto au
	}
	if g != 0 {
		goto av
	}
	dN = 1
aw:
	aQ = dN
h:
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = aQ
	goto g
au:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ar = B + fc
	if 65520 < uint32(ar) {
		goto ax
	}
	as = ar
ay:
	ce = as + C
	cf = ce << 16
	if 65520 < uint32(ce) {
		goto az
	}
	cg = cf
aA:
	aQ = cg | as
	goto h
ax:
	as = ar - 65521
	goto ay
az:
	cg = cf + 983040
	goto aA
av:
	if 16 <= uint32(c) {
		goto aB
	}
	if c == 0 {
		K = B
		aD = C
		goto i
	}
	cF = c & 3
	if cF == 0 {
		goto aC
	}
	cG = c
	ax = g
	cH = B
	cI = C
	cJ = cF
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 1
	cK = ax + ay
	cL = cG - ay
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	az = cH + ft
	cM = az + cI
	cN = cJ - ay
	if cN != 0 {
		cG = cL
		ax = cK
		cH = az
		cI = cM
		cJ = cN
		goto aD
	}
	cO = cL
	cP = cK
	aA = az
	aB = cM
aE:
	if uint32(c) < 4 {
		K = aA
		aD = aB
		goto i
	}
	cQ = cO
	E = cP
	cR = aA
	cS = aB
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	cT = cR + fu
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	cU = cT + fv
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	cV = cU + fw
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	aC = cV + fx
	cW = aC + (cV + (cU + (cT + cS)))
	cX = 4
	cY = cQ - cX
	if cY != 0 {
		cQ = cY
		E = E + cX
		cR = aC
		cS = cW
		goto aF
	}
	K = aC
	aD = cW
i:
	cZ = 65521
	fy = base.I32_rem_u_s(aD, cZ)
	if 65520 < uint32(K) {
		goto aG
	}
	c0 = K
aH:
	aQ = fy<<16 | c0
	goto h
j:
	dN = dM<<16 | dL
	goto aw
d:
	dK = 65521
	fU = base.I32_rem_u_s(aP, dK)
	fV = base.I32_rem_u_s(aO, dK)
	dL = fV
	dM = fU
	goto j
k:
	dq = L & 3
	if dq == 0 {
		goto aI
	}
	dr = L
	aI = aF
	ds = aG
	dt = aH
	du = dq
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 1
	dv = aI + aJ
	dw = dr - aJ
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	aK = ds + fP
	dx = aK + dt
	dy = du - aJ
	if dy != 0 {
		dr = dw
		aI = dv
		ds = aK
		dt = dx
		du = dy
		goto aJ
	}
	dz = dw
	dA = dv
	aL = aK
	aM = dx
aK:
	if uint32(L) < 4 {
		aO = aL
		aP = aM
		goto d
	}
	dB = dz
	F = dA
	dC = aL
	dD = aM
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	dE = dC + fQ
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(F+1))))
	dF = dE + fR
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(F+2))))
	dG = dF + fS
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(F+3))))
	aN = dG + fT
	dH = aN + (dG + (dF + (dE + dD)))
	dI = 4
	dJ = dB - dI
	if dJ != 0 {
		dB = dJ
		F = F + dI
		dC = aN
		dD = dH
		goto aL
	}
	aO = aN
	aP = dH
	goto d
l:
	h = c1
	c5 = c2
	c6 = c3
	c7 = c4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	c8 = c6 + fz
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	c9 = c8 + fA
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	da = c9 + fB
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	db = da + fC
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	dc = db + fD
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	dd = dc + fE
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	de = dd + fF
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	df = de + fG
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	dg = df + fH
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	dh = dg + fI
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+10))))
	di = dh + fJ
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(h+11))))
	dj = di + fK
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(h+12))))
	dk = dj + fL
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(h+13))))
	dl = dk + fM
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(h+14))))
	dm = dl + fN
	dn = 15
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(h+dn))))
	ab = dm + fO
	aE = c8 + c7 + c9 + da + db + dc + dd + de + df + dg + dh + di + dj + dk + dl + dm + ab
	do = 16
	dp = h + do
	ac = c5 - do
	if uint32(dn) < uint32(ac) {
		h = dp
		c5 = ac
		c6 = ab
		c7 = aE
		goto aM
	}
	if ac == 0 {
		aO = ab
		aP = aE
		goto d
	}
	aF = dp
	L = ac
	aG = ab
	aH = aE
	goto k
aB:
	if uint32(c) < 5552 {
		c1 = g
		c2 = c
		c3 = B
		c4 = C
		goto l
	}
	at = g
	ch = c
	ci = B
	cj = C
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = ci
	cl = cj
	au = 0
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = at + au
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	cm = ck + fd
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	cn = cm + fe
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	co = cn + ff
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	cp = co + fg
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	cq = cp + fh
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	cr = cq + fi
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	cs = cr + fj
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	ct = cs + fk
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	cu = ct + fl
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	cv = cu + fm
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(i+10))))
	cw = cv + fn
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(i+11))))
	cx = cw + fo
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(i+12))))
	cy = cx + fp
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(i+13))))
	cz = cy + fq
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(i+14))))
	cA = cz + fr
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(i+15))))
	av = cA + fs
	cB = cm + cl + cn + co + cp + cq + cr + cs + ct + cu + cv + cw + cx + cy + cz + cA + av
	cC = au + 16
	if cC != 5552 {
		ck = av
		cl = cB
		au = cC
		goto aO
	}
	cD = 65521
	Z = base.I32_rem_u_s(cB, cD)
	aa = base.I32_rem_u_s(av, cD)
	cE = 5552
	aw = at + cE
	D = ch - cE
	if 5551 < uint32(D) {
		at = aw
		ch = D
		ci = aa
		cj = Z
		goto aN
	}
	if D == 0 {
		dL = aa
		dM = Z
		goto j
	}
	if 15 < uint32(D) {
		c1 = aw
		c2 = D
		c3 = aa
		c4 = Z
		goto l
	}
	aF = aw
	L = D
	aG = aa
	aH = Z
	goto k
aC:
	cO = c
	cP = g
	aA = B
	aB = C
	goto aE
aG:
	c0 = K - cZ
	goto aH
aI:
	dz = L
	dA = aF
	aL = aG
	aM = aH
	goto aK
ao:
	eL = 0
	goto at
ap:
	if g&3 == 0 {
		G = ad
		y = g
		H = c
		goto b
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	fY = *(*int32)(unsafe.Add(a, uint32((fX^ad)&255<<2)+uint32(_consts[114])))
	aR = fY ^ int32(uint32(ad)>>8)
	dO = 1
	dP = c - dO
	aS = 0
	dQ = g + dO
	if base.B2i32(dP == aS)|base.B2i32(dQ&3 == aS) == aS {
		goto aP
	}
	G = aR
	y = dQ
	H = dP
b:
	aZ = base.I32_div_u_s(H, int32(20))
	dW = aZ - 1
	if dW != 0 {
		goto aQ
	}
	ea = G
	A = y
	eb = p
	ec = p
	ed = p
	ee = p
aR:
	gv = *(*int32)(unsafe.Add(a, uint32(A)+16))
	gw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(A)))
	ef = gz ^ ea
	d = 8
	e = 255
	f = 2
	gA = *(*int32)(unsafe.Add(a, uint32(ef&e<<(uint(f)%32))+uint32(_consts[114])))
	eg = int32(uint32(ef)>>(uint(d)%32)) ^ gA
	gB = *(*int32)(unsafe.Add(a, uint32(eg&e<<(uint(f)%32))+uint32(_consts[114])))
	eh = int32(uint32(eg)>>(uint(d)%32)) ^ gB
	gC = *(*int32)(unsafe.Add(a, uint32(eh&e<<(uint(f)%32))+uint32(_consts[114])))
	ei = int32(uint32(eh)>>(uint(d)%32)) ^ gC
	gD = *(*int32)(unsafe.Add(a, uint32(ei&e<<(uint(f)%32))+uint32(_consts[114])))
	ej = gy ^ (gD ^ ee) ^ int32(uint32(ei)>>(uint(d)%32))
	gE = *(*int32)(unsafe.Add(a, uint32(ej&e<<(uint(f)%32))+uint32(_consts[114])))
	ek = int32(uint32(ej)>>(uint(d)%32)) ^ gE
	gF = *(*int32)(unsafe.Add(a, uint32(ek&e<<(uint(f)%32))+uint32(_consts[114])))
	el = int32(uint32(ek)>>(uint(d)%32)) ^ gF
	gG = *(*int32)(unsafe.Add(a, uint32(el&e<<(uint(f)%32))+uint32(_consts[114])))
	em = int32(uint32(el)>>(uint(d)%32)) ^ gG
	gH = *(*int32)(unsafe.Add(a, uint32(em&e<<(uint(f)%32))+uint32(_consts[114])))
	en = gx ^ (gH ^ ed) ^ int32(uint32(em)>>(uint(d)%32))
	gI = *(*int32)(unsafe.Add(a, uint32(en&e<<(uint(f)%32))+uint32(_consts[114])))
	eo = int32(uint32(en)>>(uint(d)%32)) ^ gI
	gJ = *(*int32)(unsafe.Add(a, uint32(eo&e<<(uint(f)%32))+uint32(_consts[114])))
	ep = int32(uint32(eo)>>(uint(d)%32)) ^ gJ
	gK = *(*int32)(unsafe.Add(a, uint32(ep&e<<(uint(f)%32))+uint32(_consts[114])))
	eq = int32(uint32(ep)>>(uint(d)%32)) ^ gK
	gL = *(*int32)(unsafe.Add(a, uint32(eq&e<<(uint(f)%32))+uint32(_consts[114])))
	er = gw ^ (gL ^ ec) ^ int32(uint32(eq)>>(uint(d)%32))
	gM = *(*int32)(unsafe.Add(a, uint32(er&e<<(uint(f)%32))+uint32(_consts[114])))
	es = int32(uint32(er)>>(uint(d)%32)) ^ gM
	gN = *(*int32)(unsafe.Add(a, uint32(es&e<<(uint(f)%32))+uint32(_consts[114])))
	et = int32(uint32(es)>>(uint(d)%32)) ^ gN
	gO = *(*int32)(unsafe.Add(a, uint32(et&e<<(uint(f)%32))+uint32(_consts[114])))
	eu = int32(uint32(et)>>(uint(d)%32)) ^ gO
	gP = *(*int32)(unsafe.Add(a, uint32(eu&e<<(uint(f)%32))+uint32(_consts[114])))
	ev = gv ^ (gP ^ eb) ^ int32(uint32(eu)>>(uint(d)%32))
	gQ = *(*int32)(unsafe.Add(a, uint32(ev&e<<(uint(f)%32))+uint32(_consts[114])))
	ew = int32(uint32(ev)>>(uint(d)%32)) ^ gQ
	gR = *(*int32)(unsafe.Add(a, uint32(ew&e<<(uint(f)%32))+uint32(_consts[114])))
	ex = int32(uint32(ew)>>(uint(d)%32)) ^ gR
	gS = *(*int32)(unsafe.Add(a, uint32(ex&e<<(uint(f)%32))+uint32(_consts[114])))
	ey = int32(uint32(ex)>>(uint(d)%32)) ^ gS
	gT = *(*int32)(unsafe.Add(a, uint32(ey&e<<(uint(f)%32))+uint32(_consts[114])))
	a0 = int32(uint32(ey)>>(uint(d)%32)) ^ gT
	a1 = A + 20
	aj = aZ*-20 + H
	goto aq
aP:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aT = 2
	f0 = *(*int32)(unsafe.Add(a, uint32((fZ^aR)&255<<(uint(aT)%32))+uint32(_consts[114])))
	aU = f0 ^ int32(uint32(aR)>>8)
	dR = c - aT
	aV = 0
	dS = g + aT
	if base.B2i32(dR == aV)|base.B2i32(dS&3 == aV) != aV {
		G = aU
		y = dS
		H = dR
		goto b
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	f2 = *(*int32)(unsafe.Add(a, uint32((f1^aU)&255<<2)+uint32(_consts[114])))
	aW = f2 ^ int32(uint32(aU)>>8)
	aX = 3
	dT = c - aX
	aY = 0
	dU = g + aX
	if base.B2i32(dT == aY)|base.B2i32(dU&aX == aY) != aY {
		G = aW
		y = dU
		H = dT
		goto b
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	f4 = *(*int32)(unsafe.Add(a, uint32((f3^aW)&255<<2)+uint32(_consts[114])))
	dV = 4
	G = f4 ^ int32(uint32(aW)>>8)
	y = g + dV
	H = c - dV
	goto b
aQ:
	dX = G
	z = y
	dY = dW
	dZ = p
	d0 = p
	d1 = p
	d2 = p
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(z)))
	ae = f5 ^ dX
	N = 6
	k = 1020
	f6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(N)%32))&k)+uint32(_consts[115])))
	O = 255
	P = 2
	f7 = *(*int32)(unsafe.Add(a, uint32(ae&O<<(uint(P)%32))+uint32(_consts[116])))
	Q = 14
	f8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(Q)%32))&k)+uint32(_consts[117])))
	R = 22
	f9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(R)%32))&k)+uint32(_consts[118])))
	d3 = f6 ^ f7 ^ f8 ^ f9
	ga = *(*int32)(unsafe.Add(a, uint32(z+16)))
	af = ga ^ dZ
	gb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(N)%32))&k)+uint32(_consts[115])))
	gc = *(*int32)(unsafe.Add(a, uint32(af&O<<(uint(P)%32))+uint32(_consts[116])))
	gd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(Q)%32))&k)+uint32(_consts[117])))
	ge = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(R)%32))&k)+uint32(_consts[118])))
	d4 = gb ^ gc ^ gd ^ ge
	gf = *(*int32)(unsafe.Add(a, uint32(z+12)))
	ag = gf ^ d0
	gg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(N)%32))&k)+uint32(_consts[115])))
	gh = *(*int32)(unsafe.Add(a, uint32(ag&O<<(uint(P)%32))+uint32(_consts[116])))
	gi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(Q)%32))&k)+uint32(_consts[117])))
	gj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(R)%32))&k)+uint32(_consts[118])))
	d5 = gg ^ gh ^ gi ^ gj
	gk = *(*int32)(unsafe.Add(a, uint32(z+8)))
	ah = gk ^ d1
	gl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(N)%32))&k)+uint32(_consts[115])))
	gm = *(*int32)(unsafe.Add(a, uint32(ah&O<<(uint(P)%32))+uint32(_consts[116])))
	gn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(Q)%32))&k)+uint32(_consts[117])))
	gp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(R)%32))&k)+uint32(_consts[118])))
	d6 = gl ^ gm ^ gn ^ gp
	gq = *(*int32)(unsafe.Add(a, uint32(z+4)))
	ai = gq ^ d2
	gr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(N)%32))&k)+uint32(_consts[115])))
	gs = *(*int32)(unsafe.Add(a, uint32(ai&O<<(uint(P)%32))+uint32(_consts[116])))
	gt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(Q)%32))&k)+uint32(_consts[117])))
	gu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(R)%32))&k)+uint32(_consts[118])))
	d7 = gr ^ gs ^ gt ^ gu
	d8 = dY - 1
	if d8 != 0 {
		dX = d3
		z = z + 20
		dY = d8
		dZ = d4
		d0 = d5
		d1 = d6
		d2 = d7
		goto aS
	}
	d9 = 20
	ea = d3
	A = y + aZ*d9 - d9
	eb = d4
	ec = d5
	ed = d6
	ee = d7
	goto aR
ar:
	a2 = a0
	n = a1
	ez = aj
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	r = 255
	q = 2
	gV = *(*int32)(unsafe.Add(a, uint32((gU^a2)&r<<(uint(q)%32))+uint32(_consts[114])))
	o = 8
	eA = gV ^ int32(uint32(a2)>>(uint(o)%32))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	gX = *(*int32)(unsafe.Add(a, uint32((gW^eA)&r<<(uint(q)%32))+uint32(_consts[114])))
	eB = int32(uint32(eA)>>(uint(o)%32)) ^ gX
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(n+q))))
	gZ = *(*int32)(unsafe.Add(a, uint32((gY^eB)&r<<(uint(q)%32))+uint32(_consts[114])))
	eC = int32(uint32(eB)>>(uint(o)%32)) ^ gZ
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	g1 = *(*int32)(unsafe.Add(a, uint32((g0^eC)&r<<(uint(q)%32))+uint32(_consts[114])))
	eD = int32(uint32(eC)>>(uint(o)%32)) ^ g1
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(n+4))))
	g3 = *(*int32)(unsafe.Add(a, uint32((g2^eD)&r<<(uint(q)%32))+uint32(_consts[114])))
	eE = int32(uint32(eD)>>(uint(o)%32)) ^ g3
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(n+5))))
	g5 = *(*int32)(unsafe.Add(a, uint32((g4^eE)&r<<(uint(q)%32))+uint32(_consts[114])))
	eF = int32(uint32(eE)>>(uint(o)%32)) ^ g5
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(n+6))))
	g7 = *(*int32)(unsafe.Add(a, uint32((g6^eF)&r<<(uint(q)%32))+uint32(_consts[114])))
	eG = int32(uint32(eF)>>(uint(o)%32)) ^ g7
	eH = 7
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(n+eH))))
	g9 = *(*int32)(unsafe.Add(a, uint32((g8^eG)&r<<(uint(q)%32))+uint32(_consts[114])))
	eI = int32(uint32(eG)>>(uint(o)%32)) ^ g9
	eJ = n + o
	a3 = ez - o
	if uint32(eH) < uint32(a3) {
		a2 = eI
		n = eJ
		ez = a3
		goto aT
	}
	ak = eI
	s = eJ
	t = a3
	goto as
u:
	eS = 258
	eT = bd - U
	if uint32(eS) <= uint32(eT) {
		goto aU
	}
	an = eT
aV:
	if an != 0 {
		goto aW
	}
aX:
	eX = an + U
	goto z
aU:
	an = eS
	goto aV
aW:
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryFill(m, hM+U, int32(0), an)
	goto aX
v:
	ao = eV
	goto w
x:
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryFill(m, hN+I, int32(0), ao)
	goto y
}
func Fn10871(m *base.Module, l0 int32) {
	var l uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, i, d, p, q, j, r, e, s, t, u, v, k, w int32
	var f, x, y, g, h, z, A, B int32
	_, _, _, _, _ = o, t, v, y, B
	c = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	n = Fn1018(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o = Fn985(m, l0, 1, n, c)
	a = m.M
	b = m.StepsLeft
	i = 10
	d = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if 0 <= d {
		goto e
	}
f:
	j = 10
	r = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if j == r {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e == s {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e + 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(i)
b:
	*(*int32)(unsafe.Add(a, _consts[16])) = l0
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(c)+68)), base.Ui32(int32(0)), base.Ui32(int32(1073741823))))
	if u != 0 {
		goto g
	}
h:
	k = 10
	w = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if k == w {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == x {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f + 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(i)
i:
	g = c + 68
j:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	z = 0
	A = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(h), base.Ui32(z)))
	if h != A {
		goto j
	}
	if h&1073741824 != 0 {
		goto k
	}
l:
	goto b
e:
	if d == 0 {
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p+52)+20))
	if q != d&1073741823 {
		goto c
	}
	goto f
a:
	m.StepsLeft = b - 1
	t = Fn975(m, c, j)
	a = m.M
	b = m.StepsLeft
	goto b
g:
	m.StepsLeft = b - 1
	v = Fn1027(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
d:
	m.StepsLeft = b - 1
	y = Fn975(m, c, k)
	a = m.M
	b = m.StepsLeft
	goto i
k:
	B = base.AtomicNotify(m, g, int32(0), int32(1))
	goto l
}
