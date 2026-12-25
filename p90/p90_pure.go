//go:build !arm64 && !amd64

package p90

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p89"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn327(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, v, o, w, x, p, b, q, J, K, y, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, z, l, r, s, A, t, ao, B, C int32
	var D, d, h, ap, aq, e, i, n, ar, u, k, E, F, G, as, f int32
	var j int32
	var H, I int64
	g = 0
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	v = 1
	o = l0 + g<<(uint(v)%32)
	w = l1 - g
	x = w << (uint(v) % 32)
	p = x & 2147483616
	if p != 0 {
		goto g
	}
	l = g
h:
	r = x & 30
	if r == 0 {
		j = l
		goto c
	}
	s = o + w&1073741808<<1
	A = r
	t = l
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if ao&63488 == 55296 {
		h = t
		goto d
	}
	B = 2
	C = A - B
	if C != 0 {
		s = s + B
		A = C
		t = t + 1
		goto i
	}
	D = 1
	j = l + int32(uint32(r-2)>>(uint(D)%32)) + D
c:
	m.StepsLeft = c
	return j
j:
	i = h
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = i + 1
	if n == l1 {
		j = i
		goto c
	}
	if uint32(n) < uint32(l1) {
		goto l
	}
	as = m.G0
	f = as - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	I = 154618822656
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(f+8) | I
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(f+12) | I
	m.StepsLeft = c - 1
	Fn197(m, 8389145, f+16, 21522044)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if uint32(h) < uint32(l1) {
		goto m
	}
	aq = m.G0
	e = aq - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	H = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+8) | H
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+12) | H
	m.StepsLeft = c - 1
	Fn197(m, 8389145, e+16, 21522028)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = d + q
	goto d
g:
	b = o
	q = g
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if J&63488 == 55296 {
		goto o
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	if K&63488 == 55296 {
		goto p
	}
	y = b + 4
	L = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if L&63488 == 55296 {
		goto b
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b+6))))
	if N&63488 == 55296 {
		goto b
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b+8))))
	if O&63488 == 55296 {
		goto b
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	if P&63488 == 55296 {
		goto b
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	if Q&63488 == 55296 {
		goto b
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b+14))))
	if R&63488 == 55296 {
		goto b
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(b+16))))
	if S&63488 == 55296 {
		goto b
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(b+18))))
	if T&63488 == 55296 {
		goto b
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b+20))))
	if U&63488 == 55296 {
		goto b
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b+22))))
	if V&63488 == 55296 {
		goto b
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	if W&63488 == 55296 {
		goto b
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b+26))))
	if X&63488 == 55296 {
		goto b
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b+28))))
	if Y&63488 == 55296 {
		goto b
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(b+30))))
	if Z&63488 != 55296 {
		goto e
	}
b:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if aa&63488 == 55296 {
		goto q
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(b+6))))
	if ab&63488 == 55296 {
		goto r
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b+8))))
	if ac&63488 == 55296 {
		goto s
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	if ad&63488 == 55296 {
		goto t
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	if ae&63488 == 55296 {
		goto u
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b+14))))
	if af&63488 == 55296 {
		goto v
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b+16))))
	if ag&63488 == 55296 {
		goto w
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(b+18))))
	if ah&63488 == 55296 {
		goto x
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(b+20))))
	if ai&63488 == 55296 {
		goto y
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b+22))))
	if aj&63488 == 55296 {
		goto z
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	if ak&63488 == 55296 {
		goto A
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(b+26))))
	if al&63488 == 55296 {
		goto B
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(b+28))))
	if am&63488 == 55296 {
		goto C
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b+30))))
	if an&63488 != 55296 {
		goto e
	}
	d = 15
	goto a
D:
	l = g + int32(uint32(p-32)>>1) + 16
	goto h
o:
	d = 0
	goto a
p:
	d = 1
	goto a
e:
	z = b + 32
	if z != p+o {
		b = z
		q = q + 16
		goto n
	}
	goto D
q:
	d = 2
	goto a
r:
	d = 3
	goto a
s:
	d = 4
	goto a
t:
	d = 5
	goto a
u:
	d = 6
	goto a
v:
	d = 7
	goto a
w:
	d = 8
	goto a
x:
	d = 9
	goto a
y:
	d = 10
	goto a
z:
	d = 11
	goto a
A:
	d = 12
	goto a
B:
	d = 13
	goto a
C:
	d = 14
	goto a
m:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l0+h<<1))))
	if ap&64512 == 55296 {
		goto j
	}
	j = h
	goto c
E:
	j = k
	goto c
F:
	if uint32(F) <= 1023 {
		i = k
		goto k
	}
	goto E
l:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l0+n<<1))))
	if ar&64512 != 56320 {
		j = i
		goto c
	}
	u = l0 + 4 + i<<1
	k = i + 2
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if l1 == k {
		goto H
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	F = (E + 10240) & 65535
	if uint32(F) < 2048 {
		goto F
	}
	G = k + 1
	if E == 32 {
		u = u + 2
		k = G
		goto G
	}
	g = G
	goto f
H:
	m.StepsLeft = c
	return l1
}
func Fn795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, ab, e, c, I, aS, aT, aU, aV, ac, ad, aW, r, aX, ae, aY int32
	var af, ag, aZ, a0, s, a1, J, K, a2, ah, ai, i, t, a3, a4, a5 int32
	var a6, L, k, a7, N, u, v, a8, aj, ak, al, O, am, l, w, a9 int32
	var ba, g, P, an, Q, ao, ap, aq, R, ar, f, as, S, at, au, o int32
	var x, T, bb, bc, bd, av, aw, be, y, bf, ax, bg, ay, bh, az, aA int32
	var z, U, aB, V, W, A, j, n, bi, p, bj, aC, aD, aE, bk, aF int32
	var bl, q, B, C, D, aG, aH, X, bm, E, aI, F, G, bn, bo, aJ int32
	var aK, aL, h, d, aM, bp, H, bq, Y, Z, br, aN, aO, aP, aQ, aR int32
	_, _, _, _, _ = aX, a1, bf, bj, bq
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	if l7 != 0 {
		goto f
	}
	ab = aa
g:
	e = l4
	c = l0
	I = aa
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l8+I))))
	switch aS {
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
	default:
		h = e
		d = c
	}
a:
	aM = I + 1
	if aM != 4 {
		e = h
		c = d
		I = aM
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l13)+4))
	H = int32(*(*int8)(unsafe.Add(a, uint32(l13)+11)))
	bq = base.B2i32(H < 0)
	if H < 0 {
		goto n
	}
	Y = H
o:
	if 1 < uint32(Y) {
		goto p
	}
	aP = d
q:
	aQ = l3&176 - 16
	if aQ != 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
f:
	ab = 4
	goto g
m:
	i = e + ab
	if uint32(l5) <= uint32(i) {
		k = i
		goto d
	}
	t = i
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	m.StepsLeft = b - 1
	a6 = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, l6, 64, a3)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		k = t
		goto d
	}
	L = t + 4
	if uint32(L) < uint32(l5) {
		t = L
		goto t
	}
	k = L
d:
	if 0 < l14 {
		goto u
	}
	T = k
v:
	if i == T {
		goto w
	}
	be = *(*int32)(unsafe.Add(a, uint32(l11)+4))
	y = int32(*(*int8)(unsafe.Add(a, uint32(l11)+11)))
	bf = base.B2i32(y < 0)
	if y < 0 {
		goto x
	}
	ax = y
y:
	if ax != 0 {
		goto z
	}
	az = -1
A:
	aA = 0
	z = az
	U = aA
	aB = T
	V = aA
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z != U {
		q = W
		B = z
		C = U
		D = V
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = l10
	A = W + 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	j = 0
	n = V + 1
	bi = *(*int32)(unsafe.Add(a, uint32(l11)+4))
	p = int32(*(*int8)(unsafe.Add(a, uint32(l11)+11)))
	bj = base.B2i32(p < j)
	if p < j {
		goto C
	}
	aC = p
D:
	if uint32(aC) <= uint32(n) {
		q = A
		B = z
		C = j
		D = n
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l11)))
	if p < j {
		goto E
	}
	aE = l11
F:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aE+n))))
	if bk == 127 {
		q = A
		B = -1
		C = j
		D = n
		goto b
	}
	if p < j {
		goto G
	}
	aF = l11
H:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(aF+n))))
	q = A
	B = bl
	C = j
	D = n
b:
	aG = 4
	aH = q + aG
	*(*int32)(unsafe.Add(a, uint32(l2))) = aH
	X = aB - aG
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	if i != X {
		z = B
		U = C + 1
		aB = X
		V = D
		goto B
	}
	E = aH
I:
	if c == E {
		goto e
	}
	aI = E - 4
	if uint32(aI) <= uint32(c) {
		goto e
	}
	F = aI
	G = c
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	bo = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	aJ = 4
	aK = G + aJ
	aL = F - aJ
	if uint32(aK) < uint32(aL) {
		F = aL
		G = aK
		goto J
	}
e:
	h = i
	d = E
	goto a
k:
	if l3&512 == 0 {
		h = e
		d = c
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l12)+4))
	s = int32(*(*int8)(unsafe.Add(a, uint32(l12)+11)))
	a1 = base.B2i32(s < 0)
	if s < 0 {
		goto K
	}
	J = s
L:
	if J == 0 {
		h = e
		d = c
		goto a
	}
	K = J << 2
	if K != 0 {
		goto M
	}
N:
	ai = K + c
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai
	h = e
	d = ai
	goto a
l:
	aW = *(*int32)(unsafe.Add(a, uint32(l13)+4))
	r = int32(*(*int8)(unsafe.Add(a, uint32(l13)+11)))
	aX = base.B2i32(r < 0)
	if r < 0 {
		goto O
	}
	ae = r
P:
	if ae == 0 {
		h = e
		d = c
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l13)))
	af = c + 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	if r < 0 {
		goto Q
	}
	ag = l13
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	h = e
	d = af
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	aT = *(*int32)(unsafe.Add(a, uint32(l6)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+44))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l6, 32)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aV
	ad = ac + 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad
	h = e
	d = ad
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	h = e
	d = c
	goto a
O:
	ae = aW
	goto P
Q:
	ag = aY
	goto R
K:
	J = a0
	goto L
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(l12)))
	if s < 0 {
		goto S
	}
	ah = l12
T:
	base.MemoryCopy(m, c, ah, K)
	goto N
S:
	ah = a2
	goto T
u:
	if uint32(k) <= uint32(i) {
		goto U
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = a7
	u = l14
	v = k - 4
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a8
	aj = 4
	ak = v - aj
	al = u - 1
	O = N + aj
	if uint32(v) <= uint32(i) {
		goto W
	}
	if u != 1 {
		N = O
		u = al
		v = ak
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
	am = ak + 4
	if u == 1 {
		o = O
		x = am
		goto c
	}
	l = al
	w = am
X:
	a9 = *(*int32)(unsafe.Add(a, uint32(l6)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+44))
	m.StepsLeft = b - 1
	g = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, l6, 48)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l <= 0 {
		o = P
		x = w
		goto c
	}
	an = l & 7
	if an == 0 {
		goto Y
	}
	Q = P
	ao = an
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = g
	ap = Q + 4
	aq = ao - 1
	if aq != 0 {
		Q = ap
		ao = aq
		goto Z
	}
	R = ap
	ar = l & -8
aa:
	if uint32(l) < 8 {
		o = R
		x = w
		goto c
	}
	f = R
	as = ar + 8
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f+28))) = g
	*(*int32)(unsafe.Add(a, uint32(f+24))) = g
	*(*int32)(unsafe.Add(a, uint32(f+20))) = g
	*(*int32)(unsafe.Add(a, uint32(f+16))) = g
	*(*int32)(unsafe.Add(a, uint32(f+12))) = g
	S = 8
	*(*int32)(unsafe.Add(a, uint32(f+S))) = g
	*(*int32)(unsafe.Add(a, uint32(f+4))) = g
	at = f + 32
	au = as - S
	if S < au {
		f = at
		as = au
		goto ab
	}
	o = at
	x = w
c:
	*(*int32)(unsafe.Add(a, uint32(o))) = l9
	*(*int32)(unsafe.Add(a, uint32(l2))) = o + 4
	T = x
	goto v
U:
	l = l14
	w = k
	goto X
Y:
	R = P
	ar = l
	goto aa
w:
	bb = *(*int32)(unsafe.Add(a, uint32(l6)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+44))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, l6, 48)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bd
	aw = av + 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = aw
	E = aw
	goto I
x:
	ax = be
	goto y
z:
	bg = *(*int32)(unsafe.Add(a, uint32(l11)))
	if y < 0 {
		goto ac
	}
	ay = l11
ad:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	az = bh
	goto A
ac:
	ay = bg
	goto ad
C:
	aC = bi
	goto D
E:
	aE = aD
	goto F
G:
	aF = aD
	goto H
n:
	Y = bp
	goto o
p:
	Z = Y<<2 - 4
	if Z != 0 {
		goto ae
	}
af:
	aO = Z + d
	*(*int32)(unsafe.Add(a, uint32(l2))) = aO
	aP = aO
	goto q
ae:
	br = *(*int32)(unsafe.Add(a, uint32(l13)))
	if H < 0 {
		goto ag
	}
	aN = l13
ah:
	base.MemoryCopy(m, d, aN+4, Z)
	goto af
ag:
	aN = br
	goto ah
r:
	if aQ != 16 {
		goto ai
	}
	aR = aP
aj:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aR
	goto s
ai:
	aR = l0
	goto aj
}
func Fn1009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, h int64
	var i, a, j, e, f, g, k, l, n int32
	d = 0
	i = m.G0
	a = i - 128
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = -1
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	j = *(*int32)(unsafe.Add(b, uint32(a)+40))
	e = *(*int32)(unsafe.Add(b, uint32(a)+4))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = base.I64_extend_i32_s(j - e)
	f = *(*int32)(unsafe.Add(b, uint32(a)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(f-e) <= d) != 0 {
		g = f
	} else {
		g = e + base.I32_wrap_i64(d)
	}
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = g
	m.StepsLeft = c - 1
	h = Fn1007(m, a, l2, 1, 2147483648)
	b = m.M
	c = m.StepsLeft
	if l1 != 0 {
		k = *(*int32)(unsafe.Add(b, uint32(a)+104))
		l = *(*int32)(unsafe.Add(b, uint32(a)+4))
		n = *(*int32)(unsafe.Add(b, uint32(a)+40))
		*(*int32)(unsafe.Add(b, uint32(l1))) = k + (l0 + (l - n))
	} else {
	}
	m.G0 = a + 128
	m.StepsLeft = c
	return base.I32_wrap_i64(h)
}
func Fn1039(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var d uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, bf, c, bg, bh, bi, bj, bk, bl, ao, bm, F, bn, bo, e, bp int32
	var bq, q, br, k, ap, bs, G, bt, bu, H, bv, aq, bw, bx, by, bz int32
	var bA, ar, as, at, bB, au, I, bC, bD, J, bE, i, l, K, v, av int32
	var bF, aw, ax, w, bG, ay, az, aA, aB, L, N, O, P, Q, bH, R int32
	var aC, bI, bJ, aD, bK, aE, bL, bM, bN, bO, bP, g, aF, bQ, bR, bS int32
	var bT, x, aG, aH, S, aI, aJ, aK, r, bU, y, aL, bV, h, aM, bW int32
	var bX, bY, bZ, z, aN, aO, T, aP, aQ, aR, s, b0, A, j, b1, aS int32
	var U, V, B, b2, aT, b3, b4, f, b5, b6, t, b7, n, aU, b8, W int32
	var b9, ca, X, cb, aV, cc, cd, ce, cf, cg, ch, ci, aW, cj, ck, cl int32
	var aX, cm, Y, cn, co, cp, Z, C, cq, cr, cs, ct, o, cu, u, cv int32
	var p, aY, cw, aa, cx, cy, ab, cz, aZ, cA, cB, cC, cD, a0, cE, cF int32
	var ac, cG, ad, a1, ae, cH, cI, a2, af, a3, cJ, cK, cL, cM, ag, cN int32
	var a4, cO, a5, a6, cP, D, a7, a8, cQ, ah, a9, ai, cR, E int32
	var ba, cS, cT, aj, bb, ak, bc, cU, cV, al, bd, am, be int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bq, bt, bv, bx, bE, bI, b6, b9, cb, cd, cp, cu, cx, cz, cB, cH
	_, _ = cL, cP
	an = 0
	bf = m.G0
	c = bf - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ba
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ba
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bh&15 == an {
		goto k
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi+52)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bj == bk&2147483647 {
		goto k
	}
	E = 63
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return E
k:
	if l2 == 0 {
		goto v
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if !(uint32(bl) <= 999999999) {
		E = 28
		goto b
	}
v:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao != 0 {
		goto w
	}
	bo = 32
	e = l0 + bo
	bp = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+32)), base.Ui32(int32(0)), base.Ui32(int32(1))))
	if bp != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = c + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bB == ar {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = c + 8
A:
	au = c + 20
B:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	bC = 0
	bD = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(I), base.Ui32(bC)))
	if I != bD {
		goto B
	}
	J = 2
	if I != J {
		i = J
		l = au
		goto l
	}
	bE = base.AtomicNotify(m, e, int32(0), int32(1))
	i = J
	l = au
l:
	K = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = v & 128
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = v & 15
	if aw == K {
		N = K
		O = K
		goto c
	}
	ax = m.G1
	w = ax + 52
	bG = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bG != ay&1073741823 {
		goto d
	}
	if v&3 != 1 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if az == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = az - 1
C:
	bJ = 2
	aD = c + 4
	bK = m.G1
	aE = bK + 52
	if aD != 0 {
		goto D
	}
E:
	*(*uint8)(unsafe.Add(a, uint32(aE)+36)) = uint8(bJ)
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bM == 1 {
		goto F
	}
G:
	bP = m.G0
	g = bP - 16
	m.G0 = g
	if l2 != 0 {
		goto H
	}
	bc = -1
I:
	m.StepsLeft = b - 1
	S = Fn1031(m, l, i, bc)
	a = m.M
	b = m.StepsLeft
	aI = 0 - S
	if S&-17 == -27 {
		goto J
	}
	aJ = 0
K:
	if S != -73 {
		goto L
	}
	aK = aI
M:
	r = aK
e:
	m.G0 = g + 16
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if bU != i {
		A = r
		goto n
	}
	y = r
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y != 0 {
		goto O
	}
	aL = 0
P:
	if aL != 0 {
		A = y
		goto n
	}
	bV = m.G0
	h = bV - 16
	m.G0 = h
	if l2 != 0 {
		goto Q
	}
	be = -1
R:
	m.StepsLeft = b - 1
	T = Fn1031(m, l, i, be)
	a = m.M
	b = m.StepsLeft
	aP = 0 - T
	if T&-17 == -27 {
		goto S
	}
	aQ = 0
T:
	if T != -73 {
		goto U
	}
	aR = aP
V:
	s = aR
f:
	m.G0 = h + 16
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b0 == i {
		y = s
		goto N
	}
	A = s
n:
	if A != 27 {
		goto W
	}
	j = 0
X:
	if ao != 0 {
		goto Y
	}
	aT = 0
	b3 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(c)+16)), base.Ui32(aT), base.Ui32(int32(2))))
	if b3 == aT {
		goto Z
	}
	cs = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(c)+20)), base.Ui32(int32(0)), base.Ui32(int32(1))))
	if cs != 0 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	a0 = Fn1044(m, l1)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cE != 0 {
		goto o
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cF&8 != 0 {
		goto o
	}
ac:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cG = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l1)+8)), base.Ui32(ac), base.Ui32(ac+1)))
	if ac != cG {
		goto ac
	}
o:
	if a0 != 0 {
		goto ad
	}
	ad = j
ae:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 != 0 {
		goto af
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cM&8 != 0 {
		goto p
	}
ag:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cN = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l1)+8)), base.Ui32(ag), base.Ui32(ag-1)))
	if ag != cN {
		goto ag
	}
p:
	if ad != 11 {
		goto ah
	}
	a4 = 0
ai:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = a4
	ai = cO
aj:
	if uint32(ai) <= 2 {
		goto ak
	}
al:
	E = a9
	goto b
w:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
am:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bn = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+12)), base.Ui32(F), base.Ui32(F+1)))
	if F != bn {
		goto am
	}
	i = bm
	l = l0 + 8
	goto l
x:
	bq = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(int32(1)), base.Ui32(int32(2))))
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = 2
	br = m.G0
	k = br - 16
	m.G0 = k
	ap = -100
ao:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if bs != q {
		goto g
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
	bt = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(k)+12)), base.Ui32(G), base.Ui32(G)))
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if bu != q {
		goto g
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = H
	bv = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(k)+12)), base.Ui32(H), base.Ui32(H)))
	aq = ap + 2
	if aq != 0 {
		ap = aq
		goto ao
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == bw {
		goto q
	}
g:
	m.G0 = k + 16
	bz = 0
	bA = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(bz), base.Ui32(int32(2))))
	if bA != 0 {
		goto an
	}
	goto y
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e&3 == 0 {
		goto ap
	}
aq:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if by == q {
		goto q
	}
	goto g
ap:
	bx = base.AtomicWait32(m, e, int32(0), q, int64(-1))
	goto aq
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = at
	goto A
d:
	goto C
c:
	P = l1 + 4
ar:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	bH = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(P))), base.Ui32(Q), base.Ui32(N)))
	if Q != bH {
		goto ar
	}
	R = 0
	if base.B2i32(aw == R)|base.B2i32(av == R) == R {
		goto as
	}
at:
	aC = 0
	if base.B2i32(bF == aC)&base.B2i32(aC <= Q) != 0 {
		goto d
	}
	bI = base.AtomicNotify(m, P, int32(0), int32(1))
	goto d
m:
	if av != 0 {
		goto au
	}
av:
	aA = ay << 1 & (v << 29) >> 31 & 2147483647
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(aB))) = L
	if L == ax+124 {
		N = aA
		O = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(L-4))) = aB
	N = aA
	O = w
	goto c
au:
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = l1 + 16
	goto av
as:
	*(*int32)(unsafe.Add(a, uint32(O)+80)) = 0
	goto at
D:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+36)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bL
	goto E
F:
	bN = 1
	bO = m.G1
	*(*uint8)(unsafe.Add(a, uint32(bO+52)+36)) = uint8(bN)
	goto G
H:
	aF = 28
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 999999999 < uint32(bQ) {
		r = aF
		goto e
	}
	m.StepsLeft = b - 1
	bR = Fn914(m, c, g)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		r = aF
		goto e
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	cT = *(*int64)(unsafe.Add(a, uint32(g)))
	aj = cS - cT
	*(*int64)(unsafe.Add(a, uint32(g))) = aj
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = bS - bT
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	if x < 0 {
		goto aw
	}
	aH = x
	ak = aj
ax:
	if ak < 0 {
		goto ay
	}
	bc = base.I64_extend_i32_s(aH) + ak*1000000000
	goto I
aw:
	aG = x + 1000000000
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aG
	bb = aj - 1
	*(*int64)(unsafe.Add(a, uint32(g))) = bb
	aH = aG
	ak = bb
	goto ax
ay:
	r = 73
	goto e
J:
	aJ = aI
	goto K
L:
	aK = aJ
	goto M
O:
	aL = base.B2i32(y != 27)
	goto P
Q:
	aM = 28
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 999999999 < uint32(bW) {
		s = aM
		goto f
	}
	m.StepsLeft = b - 1
	bX = Fn914(m, c, h)
	a = m.M
	b = m.StepsLeft
	if bX != 0 {
		s = aM
		goto f
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	cV = *(*int64)(unsafe.Add(a, uint32(h)))
	al = cU - cV
	*(*int64)(unsafe.Add(a, uint32(h))) = al
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = bY - bZ
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	if z < 0 {
		goto az
	}
	aO = z
	am = al
aA:
	if am < 0 {
		goto aB
	}
	be = base.I64_extend_i32_s(aO) + am*1000000000
	goto R
az:
	aN = z + 1000000000
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aN
	bd = al - 1
	*(*int64)(unsafe.Add(a, uint32(h))) = bd
	aO = aN
	am = bd
	goto aA
aB:
	s = 73
	goto f
S:
	aQ = aP
	goto T
U:
	aR = aQ
	goto V
W:
	j = A
	goto X
a:
	m.StepsLeft = b - 1
	a7 = Fn1044(m, l1)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(a8) <= 2 {
		goto aC
	}
aD:
	if a7 != 0 {
		goto aE
	}
	ah = D
aF:
	if ah != 11 {
		E = ah
		goto b
	}
	a9 = 11
	ai = 1
	goto aj
r:
	cP = base.AtomicNotify(m, a5, int32(0), int32(1))
	D = a6
	goto a
Y:
	if j == 11 {
		goto aG
	}
	U = j
aH:
	V = l0 + 12
aI:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(V)))
	b2 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(V))), base.Ui32(B), base.Ui32(B-1)))
	if B != b2 {
		goto aI
	}
	if B != -2147483647 {
		D = U
		goto a
	}
	a5 = V
	a6 = U
	goto r
aG:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b1 == i {
		goto aJ
	}
	aS = 0
aK:
	U = aS
	goto aH
aJ:
	aS = 11
	goto aK
Z:
	b4 = 32
	f = l0 + b4
	b5 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+32)), base.Ui32(int32(0)), base.Ui32(int32(1))))
	if b5 != 0 {
		goto aL
	}
aM:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ch == c+8 {
		goto aN
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aW == 0 {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = cj
s:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ck == c+8 {
		goto aO
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aX == 0 {
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cm
h:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	cn = 0
	co = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(Y), base.Ui32(cn)))
	if Y != co {
		goto h
	}
	if Y == 2 {
		goto aP
	}
aQ:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Z == 0 {
		D = j
		goto a
	}
aR:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(Z)))
	cq = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(Z))), base.Ui32(C), base.Ui32(C-1)))
	if C != cq {
		goto aR
	}
	if C != 1 {
		D = j
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a5 = cr
	a6 = j
	goto r
aL:
	b6 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(int32(1)), base.Ui32(int32(2))))
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 2
	b7 = m.G0
	n = b7 - 16
	m.G0 = n
	aU = -100
aT:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b8 != t {
		goto i
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = W
	b9 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(n)+12)), base.Ui32(W), base.Ui32(W)))
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if ca != t {
		goto i
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = X
	cb = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(n)+12)), base.Ui32(X), base.Ui32(X)))
	aV = aU + 2
	if aV != 0 {
		aU = aV
		goto aT
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if t == cc {
		goto t
	}
i:
	m.G0 = n + 16
	cf = 0
	cg = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(cf), base.Ui32(int32(2))))
	if cg != 0 {
		goto aS
	}
	goto aM
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f&3 == 0 {
		goto aU
	}
aV:
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if ce == t {
		goto t
	}
	goto i
aU:
	cd = base.AtomicWait32(m, f, int32(0), t, int64(-1))
	goto aV
aN:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ci
	goto s
aO:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cl
	goto h
aP:
	cp = base.AtomicNotify(m, f, int32(0), int32(1))
	goto aQ
aa:
	ct = 20
	o = c + ct
	cu = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(c)+20)), base.Ui32(int32(1)), base.Ui32(int32(2))))
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 2
	cv = m.G0
	p = cv - 16
	m.G0 = p
	aY = -100
aX:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	if cw != u {
		goto j
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aa
	cx = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(p)+12)), base.Ui32(aa), base.Ui32(aa)))
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if cy != u {
		goto j
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ab
	cz = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(p)+12)), base.Ui32(ab), base.Ui32(ab)))
	aZ = aY + 2
	if aZ != 0 {
		aY = aZ
		goto aX
	}
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	if u == cA {
		goto u
	}
j:
	m.G0 = p + 16
	cD = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(c)+20)), base.Ui32(int32(0)), base.Ui32(int32(2))))
	if cD != 0 {
		goto aW
	}
	goto ab
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o&3 == 0 {
		goto aY
	}
aZ:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if cC == u {
		goto u
	}
	goto j
aY:
	cB = base.AtomicWait32(m, o, int32(0), u, int64(-1))
	goto aZ
ad:
	ad = a0
	goto ae
af:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < ae {
		goto a0
	}
	a2 = a1
a1:
	af = a2 + 12
a2:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(af)))
	cJ = 0
	cK = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(af))), base.Ui32(a3), base.Ui32(cJ)))
	if a3 != cK {
		goto a2
	}
	cL = base.AtomicNotify(m, af, int32(0), int32(1))
	goto p
a0:
	cH = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l1)+4)), base.Ui32(ae), base.Ui32(ae|-2147483648)))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a2 = cI
	goto a1
ah:
	a4 = ad
	goto ai
aC:
	cQ = m.G1
	*(*uint8)(unsafe.Add(a, uint32(cQ+52)+36)) = uint8(a8)
	goto aD
aE:
	ah = a7
	goto aF
ak:
	cR = m.G1
	*(*uint8)(unsafe.Add(a, uint32(cR+52)+36)) = uint8(ai)
	goto al
}
func Fn1281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, j, aw, ax, ay, az, N, x, y, z, O, aA, aB, aC, A, B int32
	var C, aD, p, k, q, P, Q, R, D, S, T, U, V, e, W, aE int32
	var X, E, F, aF, aG, aH, aI, aJ, G, aK, aL, aM, aN, Y, f, c int32
	var Z, l, aO, aP, aa, aQ, aR, aS, aT, d, ab, v, aU, aV, ac, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, r, ad, ae, af, H, a5, ag, a6 int32
	var s, ah, a7, a8, ai, aj, ak, a9, ba, al, bb, am, n int32
	var g, I, t, w, an, bc, u, o, J, K, L, ao, ap, aq, ar int64
	var bd, h, as, i, at, au float64
	av = m.G0
	j = av - 16
	m.G0 = j
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == 25358440 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if y != 0 {
		goto l
	}
	z = 8637704
m:
	g = *(*int64)(unsafe.Add(a, uint32(z)))
	if g&-2147483648 == -541165879296 {
		goto n
	}
	I = g & -4294967296
	if I == -523986010112 {
		A = x
		B = y
		t = 0
		goto g
	}
	if I == -541165879296 {
		i = base.F64_convert_i32_s(base.I32_wrap_i64(g))
		goto d
	}
	if uint64(g) < 18446743528248705024 {
		goto o
	}
	if I != -489626271744 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g))))
	if O&2048 == 0 {
		goto i
	}
	i = base.F64_convert_i32_u(int32(uint32(O) >> 16))
d:
	if base.F64_lt(i, float64(0))|base.F64_ge(i, float64(9.007199254740992e+15)) == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	b = m.StepsLeft
q:
	n = 0
c:
	m.G0 = j + 16
	m.StepsLeft = b
	return n
k:
	N = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 603, N, 1)
	a = m.M
	b = m.StepsLeft
	n = N
	goto c
g:
	if uint32(B) <= 1 {
		goto r
	}
	C = A + 8
s:
	w = *(*int64)(unsafe.Add(a, uint32(C)))
	if uint64(w) <= 18446743536838639615 {
		goto t
	}
	m.StepsLeft = b - 1
	aD = Fn1672(m, l0, C, j+8)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto u
	}
	bc = *(*int64)(unsafe.Add(a, uint32(j)+8))
	u = bc
v:
	p = base.I32_wrap_i64(int64(uint64(u)>>48)) & 32768
	k = base.I32_wrap_i64(int64(uint64(u) >> 32))
	q = k & 2147483647
	if 2146435072 <= uint32(q) {
		goto w
	}
	if 1089470464 <= uint32(q) {
		goto x
	}
	Q = base.I32_wrap_i64(u)
	if 1058013184 <= uint32(q) {
		goto y
	}
	if uint32(q) < 1046478848 {
		e = p
		goto e
	}
	D = k&1048575 | 1048576
	S = int32(uint32(q) >> 20)
	T = 1018 - S
	U = int32(uint32(D) >> (uint(1019-S) % 32))
	V = -1
	e = int32(uint32(D)>>(uint(T)%32))&(U|base.B2i32(D&int32(int64(V<<(uint(T)%32))^int64(V))|Q != 0))&1 + (U | p)
e:
	W = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aE) < 3 {
		f = W
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int64)(unsafe.Add(a, uint32(X)+16))
	J = o & -4294967296
	if J != -541165879296 {
		goto z
	}
	f = base.B2i32(base.I32_wrap_i64(o) != 0)
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if Z != 0 {
		s = Z
		goto f
	}
	l = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO-16))))
	if aP&8 != 0 {
		d = l
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if ao&-4294967296 == -515396075520 {
		d = l
		goto a
	}
	aa = base.I32_wrap_i64(ao)
	if aa == 0 {
		d = l
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(aa+40)))
	if base.B2i32(ap&8 == 0) == 0 {
		goto A
	}
	if ap&16 == 0 {
		d = l
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aQ != 0 {
		d = l
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if aR != 0 {
		d = l
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if aS != 0 {
		d = 1
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	d = base.B2i32(aT != 0)
a:
	ab = d
B:
	if ab != 0 {
		goto C
	}
	v = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU-16))))
	if aV&8 == v {
		s = v
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY != 25489056 {
		s = v
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aZ == 0 {
		s = v
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a0)+8))))
	a2 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	r = *(*int32)(unsafe.Add(a, uint32(a4)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto D
	}
	ad = 25494368
	if uint32(r) < uint32(ad) {
		goto E
	}
	ae = ad
F:
	if uint32(r) < 25494080 {
		goto G
	}
	af = ae
H:
	H = base.I32_div_s(r-af, int32(24))
	if base.B2i32(14 < uint32(H))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(H)%32))&1 == 0) != 0 {
		goto I
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[0])))
	ag = a5
J:
	a6 = base.I32_div_u_s(a1-a2, ag)
	s = a6
f:
	aq = t + 2
	if base.B2i32(uint64(t) <= uint64(aq))&base.B2i32(uint64(aq) <= uint64(base.I64_extend_i32_u(s))) == 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+40)))
	ai = 8
	if f != 0 {
		goto L
	}
	aj = e<<(uint(ai)%32) | int32(uint32(e&65280)>>(uint(ai)%32))
M:
	*(*uint16)(unsafe.Add(a, uint32(a8+base.I32_wrap_i64(t)))) = uint16(aj)
	n = 1
	goto c
l:
	z = x
	goto m
n:
	A = x
	B = y
	t = g & 2147483647
	goto g
p:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = aB
	B = aC
	t = base.I64_trunc_sat_f64_u(i)
	goto g
o:
	h = base.F64_reinterpret_i64(g)
N:
	if base.F64_eq(h, float64(0)) != 0 {
		i = float64(0)
		goto d
	}
	if base.F64_eq(h, h) != 0 {
		goto O
	}
	as = float64(0)
P:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(h)&9223372036854775807) {
		i = as
		goto d
	}
	i = base.F64_add(base.F64_trunc(h), float64(0))
	goto d
i:
	m.StepsLeft = b - 1
	aA = Fn1672(m, l0, z, j+8)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto q
	}
	bd = *(*float64)(unsafe.Add(a, uint32(j)+8))
	h = bd
	goto N
O:
	as = h
	goto P
C:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9-16))))
	if ba&8 != 0 {
		goto h
	}
	ar = *(*int64)(unsafe.Add(a, uint32(ak+16)))
	if ar&-4294967296 == -515396075520 {
		goto h
	}
	al = base.I32_wrap_i64(ar)
	if al == 0 {
		goto h
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(al+40))))
	if bb&8 != 0 {
		am = 602
		goto Q
	}
h:
	am = 605
Q:
	m.StepsLeft = b - 1
	Fn1069(m, l0, am, 0)
	a = m.M
	b = m.StepsLeft
	n = 0
	goto c
u:
	n = 0
	goto c
r:
	C = 8637704
	goto s
t:
	if uint64(w) < 18446743528248705024 {
		goto R
	}
	an = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(w)))
S:
	u = an
	goto v
R:
	an = w
	goto S
w:
	if u&4503599627370495 == 0 {
		goto T
	}
	P = int32(uint32(k)>>10)&511 | 512
U:
	e = p | P | 31744
	goto e
T:
	P = 0
	goto U
x:
	e = p | 31744
	goto e
y:
	R = int32(uint32(k) >> 10)
	e = (R|base.B2i32(k&511|Q != 0))&int32(uint32(k)>>9)&1 + (R&2097151 - 1032192 | p)
	goto e
V:
	if o&-17179869184 == -532575944704 {
		f = W
		goto b
	}
	if uint64(o) <= 18446743528248705023 {
		goto W
	}
	if J == -485331304448 {
		f = 1
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(X+16)))
	L = K & -4294967296
	if L != -493921239040 {
		goto X
	}
Y:
	aN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(K))+4))
	Y = base.B2i32(aN != 0)
Z:
	f = Y
	goto b
z:
	if J != -515396075520 {
		goto V
	}
	f = base.B2i32(base.I32_wrap_i64(o) != 0)
	goto b
W:
	at = base.F64_reinterpret_i64(o)
	au = float64(0)
	f = base.F64_gt(at, au) | base.F64_lt(at, au)
	goto b
aa:
	E = base.I32_wrap_i64(K)
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if aF&48 != 0 {
		G = F
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aH != 25437567 {
		G = F
		goto j
	}
	m.StepsLeft = b - 1
	aI = Fn5119(m, E)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	G = aJ
j:
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	Y = base.B2i32(aM&64 == 0)
	goto Z
X:
	if L == -489626271744 {
		goto Y
	}
	if L == -498216206336 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ab = 1
	goto B
I:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ag = 1
	goto J
E:
	ae = 25494080
	goto F
G:
	af = 25493792
	goto H
K:
	ah = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 26, ah, 1)
	a = m.M
	b = m.StepsLeft
	n = ah
	goto c
L:
	aj = e
	goto M
}
func Fn1391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bc, c, af, bd, C, be, l, I, ag, ah, bf, k, ai, p, q int32
	var aj, ak, al, bg, bh, am, J, bi, bj, bk, an, ao, ap, aq, bl, ar int32
	var bm, bn, bo, D, bp, bq, br, as, at, t, bs, e, au, bt, bu, bv int32
	var K, av, aw, bw, bx, by, bz, bA, bB, ax, bC, bD, n, ay, bE, bF int32
	var bG, bH, bI, L, az, bJ, bK, bL, N, bM, bN, E, f, aA, F, bO int32
	var bP, aB, O, aC, aD, aE, bQ, bR, bS, bT, bU, bV, aF, bW, bX, o int32
	var aG, bY, bZ, b0, b1, b2, P, aH, b3, b4, b5, Q, b6, b7, R, aI int32
	var b8, S, b9, ca, aJ, d, cb, cc, T, cd, ce, aK, U, u, aL, j int32
	var aM, V, cf, g, cg, aN, ch, ci, cj, ck, cl, cm, aO, cn, co, aP int32
	var cp, cq, cr, cs, aQ, aR, aS, v, y, ct, cu, aT, cv, cw, cx, aU int32
	var cy, cz, cA, cB, cC, cD, cE, cF, W, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, X, cO, h, cP, aV, cQ, cR, cS, cT, cU, cV, aW, cW, cX, aX int32
	var cY, cZ, c0, c1, aY, aZ, a0, w, z, c2, c3, a1, c4, c5, c6, a2 int32
	var c7, c8, c9, da, db, dc, dd, de, Y, df, dg, dh, di, dj, dk, dl int32
	var dm, Z, dn, i, do, a3, dp, dq, dr, ds, dt, du, a4, dv, dw, a5 int32
	var dx, dy, dz, dA, a6, a7, a8, x, A, dB, dC, a9, dD, dE, dF, ba int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, aa, dO, dP, dQ, dR, dS, dT, B int32
	var bb, dU, dV, dW, dX, dY, dZ, d0, G, d1, d2, d3, r, ab, d4, d5 int32
	var s, ac, d6 int32
	var ad, ae int64
	_, _, _, _ = bD, bM, bX, b6
	H = 0
	bc = m.G0
	c = bc - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	af = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(af)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	bd = 25498992
	C = c + 8
	be = m.G0
	l = be - 16
	m.G0 = l
	I = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ag == af {
		goto s
	}
	k = ag
t:
	switch k {
	case 0, 9, 10, 11:
		goto u
	case 1:
		goto v
	case 2, 3, 4:
		p = 0
		q = k
		goto a
	case 5, 6, 7:
		goto w
	default:
	case 13, 14, 15:
		goto x
	case 17, 18, 19:
		goto y
	case 21, 22, 23:
		goto z
	case 25, 26, 27:
		ai = k
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bs
	if t == 0 {
		G = H
		goto g
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(t+16))) = ad
	if uint64(ad) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ad)&-1048576)))
	if e == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if au != t {
		goto B
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+192))
	switch bt {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
B:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bw != 1 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t&-1048576)))
	if bx != 0 {
		goto b
	}
	if au != 0 {
		goto E
	}
F:
	*(*int64)(unsafe.Add(a, uint32(e)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = t
	bz = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bz) < uint32(bA) {
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+272)))
	if bB == 0 {
		goto G
	}
H:
	n = *(*int32)(unsafe.Add(a, uint32(e)+256))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+144))
	bE = *(*int32)(unsafe.Add(a, uint32(ay)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+968))
	if bF == 3 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n)+204))
	if bG != 99 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n)+208)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(n)+20))
	L = bI - 1
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(az) <= uint32(L) {
		goto I
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+L<<2)))
	*(*int32)(unsafe.Add(a, uint32(n)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(n))) = bK - -1048576
	bL = *(*int32)(unsafe.Add(a, uint32(ay)))
	N = *(*int32)(unsafe.Add(a, uint32(bL)+68))
	bM = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(N)+1260)), base.Ui32(int32(1))))
	bN = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(N)+1276)), uint32(bN))
	m.StepsLeft = b - 1
	Fn7353(m, N)
	a = m.M
	b = m.StepsLeft
b:
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(E+24))) = ae
	if uint64(ae) < 18446743571198377984 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ae)&-1048576)))
	if f == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if aA != E {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if 2 <= uint32(F) {
		goto J
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aB = bP + F
	if aB == 0 {
		goto h
	}
	O = aB
K:
	aC = base.B2i32(F != 0)
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = aC
	aD = 2
	if uint32(O) <= uint32(aD) {
		goto L
	}
	aE = O
M:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aE - aC
c:
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(R+32))) = base.I64_extend_i32_u(l3) | -541165879296
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	if b8&15 != 0 {
		G = R
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI
	S = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b9
	ca = m.G0
	aJ = 16
	d = ca - aJ
	m.G0 = d
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[6])))
	T = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+1976))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aK = 4
	U = d + aK
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ce
	u = 0
	aL = 32
	j = c + aL
	aM = 12
	V = d + aM
	cf = m.G0
	g = cf - aL
	m.G0 = g
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	aN = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ch
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l0 + 44
	ci = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g + aJ
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cm & 15
	aO = g + 24
	m.StepsLeft = b - 1
	cn = Fn5464(m, l0, aO, g+aM, V, aK, u, g+28)
	a = m.M
	b = m.StepsLeft
	if cn == u {
		W = u
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	aP = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aP)))
	cq = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aQ = 0
	m.StepsLeft = b - 1
	aR = Fn5880(m, l0, cp, int32(uint32(cq)>>6)&31, aO, cr, cs, aQ)
	a = m.M
	b = m.StepsLeft
	if aR == aQ {
		W = u
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	v = *(*int32)(unsafe.Add(a, uint32(aS)))
	if v == 0 {
		goto d
	}
	y = v & -1048576
	ct = *(*int32)(unsafe.Add(a, uint32(y)))
	if ct == 0 {
		goto N
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v-8)))
	aT = cu & -4
O:
	cv = *(*int32)(unsafe.Add(a, uint32(aT)))
	cw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cv)+8))))
	if cw == 0 {
		goto d
	}
	cx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(cx)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)+32))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+16)))
	if cy == 1 {
		goto P
	}
Q:
	cD = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, cD, v, cF)
	a = m.M
	b = m.StepsLeft
d:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aS))), uint32(aR))
	W = 1
l:
	cG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH
	m.G0 = g + 32
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	if W == 0 {
		B = u
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+1092))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cN
	X = 0
	cO = m.G0
	h = cO - 32
	m.G0 = h
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = cQ
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l0 + 44
	cR = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(j)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cV & 15
	aW = h + 24
	m.StepsLeft = b - 1
	cW = Fn5464(m, l0, aW, h+12, V, 4, 1, h+28)
	a = m.M
	b = m.StepsLeft
	if cW == X {
		Y = X
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	aX = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aY = 0
	m.StepsLeft = b - 1
	aZ = Fn5880(m, l0, cY, int32(uint32(cZ)>>6)&31, aW, c0, c1, aY)
	a = m.M
	b = m.StepsLeft
	if aZ == aY {
		Y = X
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	w = *(*int32)(unsafe.Add(a, uint32(a0)))
	if w == 0 {
		goto e
	}
	z = w & -1048576
	c2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if c2 == 0 {
		goto R
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(w-8)))
	a1 = c3 & -4
S:
	c4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c4)+8))))
	if c5 == 0 {
		goto e
	}
	c6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(c6)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+16)))
	if c7 == 1 {
		goto T
	}
U:
	dc = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	de = *(*int32)(unsafe.Add(a, uint32(dd<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, dc, w, de)
	a = m.M
	b = m.StepsLeft
e:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a0))), uint32(aZ))
	Y = 1
m:
	df = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	m.G0 = h + 32
	dh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	di = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	if Y == 0 {
		B = u
		goto i
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+784))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dm
	Z = 0
	dn = m.G0
	i = dn - 32
	m.G0 = i
	do = *(*int32)(unsafe.Add(a, uint32(j)))
	a3 = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = dp
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l0 + 44
	dq = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(j)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = du & 15
	a4 = i + 24
	m.StepsLeft = b - 1
	dv = Fn5464(m, l0, a4, i+12, V, 4, 2, i+28)
	a = m.M
	b = m.StepsLeft
	if dv == Z {
		aa = Z
		goto n
	}
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(a5)))
	dy = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(i)+28))
	a6 = 0
	m.StepsLeft = b - 1
	a7 = Fn5880(m, l0, dx, int32(uint32(dy)>>6)&31, a4, dz, dA, a6)
	a = m.M
	b = m.StepsLeft
	if a7 == a6 {
		aa = Z
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(a8)))
	if x == 0 {
		goto f
	}
	A = x & -1048576
	dB = *(*int32)(unsafe.Add(a, uint32(A)))
	if dB == 0 {
		goto V
	}
	dC = *(*int32)(unsafe.Add(a, uint32(x-8)))
	a9 = dC & -4
W:
	dD = *(*int32)(unsafe.Add(a, uint32(a9)))
	dE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dD)+8))))
	if dE == 0 {
		goto f
	}
	dF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(x)>>6)&16380-192)))))
	if int32(uint32(dF)>>(uint(int32(uint32(x)>>3))%32))&1 != 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(A)+32))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+16)))
	if dG == 1 {
		goto X
	}
Y:
	dL = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(x&-4096)+4)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, dL, x, dN)
	a = m.M
	b = m.StepsLeft
f:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a8))), uint32(a7))
	aa = 1
n:
	dO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dP
	m.G0 = i + 32
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR
	if aa == 0 {
		B = u
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(j)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	B = dT
i:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = B
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bb
	if B != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bb
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0
	G = 0
g:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	m.G0 = c + 48
	m.StepsLeft = b
	return G
a:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	if ak == aj {
		J = aj
		goto o
	}
	al = 0
	bg = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	if bg == al {
		J = al
		goto o
	}
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if bh&128 != 0 {
		goto aa
	}
	am = 1
ab:
	J = am
o:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bj = *(*int32)(unsafe.Add(a, _consts[5]))
	bk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	an = Fn5881(m, l0, bd, bi, bj, p, bk)
	a = m.M
	b = m.StepsLeft
	ao = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = an
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ap
	if an != 0 {
		goto ac
	}
	as = ap
	at = ao
	t = H
ad:
	*(*int32)(unsafe.Add(a, uint32(at))) = as
	m.G0 = l + 16
	goto A
w:
	p = 2
	q = k
	goto a
k:
	p = 16
	q = ai
	goto a
s:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if 16 < uint32(ah) {
		ai = 25
		goto k
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[8]))))
	k = bf
	goto t
z:
	p = 12
	q = k
	goto a
y:
	p = 8
	q = k
	goto a
v:
	p = 7
	q = k
	goto a
x:
	p = 6
	q = k
	goto a
u:
	p = 4
	q = k
	goto a
aa:
	am = 2
	goto ab
ac:
	aq = 1
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if bl != 0 {
		D = aq
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	if ar == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	if bm == 0 {
		goto p
	}
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if bn&16 == 0 {
		D = aq
		goto j
	}
p:
	if I == 0 {
		goto ae
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)+4))
	D = bo & 1
j:
	m.StepsLeft = b - 1
	bp = Fn1633(m, l0, (q+J)&255, D, l+12, I)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	br = *(*int32)(unsafe.Add(a, uint32(l)+8))
	as = br
	at = bq
	t = bp
	goto ad
ae:
	D = 0
	goto j
af:
	d5 = m.G0
	s = d5 - 1056
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 8579281
	ac = s + 32
	m.StepsLeft = b - 1
	Fn3720(m, ac, 8452071, s+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	d6 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn973(m, d6, 8631474, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = ac
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	d3 = m.G0
	r = d3 - 1056
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 8579281
	ab = r + 32
	m.StepsLeft = b - 1
	Fn3720(m, ab, 8452071, r+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	d4 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn973(m, d4, 8631474, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = ab
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 0
	av = 1
	if uint32(K) <= uint32(av) {
		goto ah
	}
	aw = K
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = aw
	goto b
C:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+196))
	K = bv
	goto q
D:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+196))
	K = bu + 1
	goto q
ah:
	aw = av
	goto ai
E:
	m.StepsLeft = b - 1
	by = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		goto ag
	}
	goto F
G:
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+272)) = uint8(ax)
	bC = *(*int32)(unsafe.Add(a, uint32(e)+252))
	bD = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bC)+2284)), base.Ui32(ax)))
	goto H
I:
	m.StepsLeft = b - 1
	Fn10874(m, L, az)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if bQ != 1 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E&-1048576)))
	if bR != 0 {
		goto c
	}
	if aA != 0 {
		goto aj
	}
ak:
	*(*int64)(unsafe.Add(a, uint32(f)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = E
	bT = *(*int32)(unsafe.Add(a, uint32(f)+172))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(bT) < uint32(bU) {
		goto c
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+272)))
	if bV == 0 {
		goto al
	}
am:
	o = *(*int32)(unsafe.Add(a, uint32(f)+256))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+144))
	bY = *(*int32)(unsafe.Add(a, uint32(aG)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+968))
	if bZ == 3 {
		goto r
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+204))
	if b0 != 99 {
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o)+208)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	P = b2 - 1
	aH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(aH) <= uint32(P) {
		goto an
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+P<<2)))
	*(*int32)(unsafe.Add(a, uint32(o)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(o))) = b4 - -1048576
	b5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	Q = *(*int32)(unsafe.Add(a, uint32(b5)+68))
	b6 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(Q)+1260)), base.Ui32(int32(1))))
	b7 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Q)+1276)), uint32(b7))
	m.StepsLeft = b - 1
	Fn7353(m, Q)
	a = m.M
	b = m.StepsLeft
r:
	goto c
J:
	if F != 2 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+196))
	O = bO + 2
	goto K
L:
	aE = aD
	goto M
aj:
	m.StepsLeft = b - 1
	bS = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto af
	}
	goto ak
al:
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+272)) = uint8(aF)
	bW = *(*int32)(unsafe.Add(a, uint32(f)+252))
	bX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bW)+2284)), base.Ui32(aF)))
	goto am
an:
	m.StepsLeft = b - 1
	Fn10874(m, P, aH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aT = y + 32
	goto O
P:
	cz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+68))
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB+172)))
	if cA != cC {
		goto d
	}
	goto Q
R:
	a1 = z + 32
	goto S
T:
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+68))
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da+172)))
	if c9 != db {
		goto e
	}
	goto U
V:
	a9 = A + 32
	goto W
X:
	dH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+68))
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+172)))
	if dI != dK {
		goto f
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5903(m, l0, c+44)
	a = m.M
	b = m.StepsLeft
	dU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	G = dY
	goto g
}
func Fn1505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, c, q, B, aj, ak, al, am, an, f, C, ao, D, ap, aq, ar int32
	var as, at, au, d, t, av, E, aw, F, G, ax, ay, H, I, az, aA int32
	var i, e, aB, aC, aD, J, aE, aF, aG, aH, g, aI, u, aJ, K, v int32
	var L, aK, N, j, O, aL, aM, P, Q, R int32
	var o, aN, k, r, h, S, T, l, U, V, W, X, Y, Z, aa, ab int64
	var n, ac, ad int64
	var w, ae, x, y, af, z, ag, s, ah, p, A float64
	ai = m.G0
	c = ai - 48
	m.G0 = c
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o&-4294967296 != -498216206336 {
		k = o
		goto d
	}
	q = base.I32_wrap_i64(o)
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == 25361976 {
		goto i
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if al&48 != 0 {
		k = o
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+8))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if an != 25437567 {
		k = o
		goto d
	}
	f = q
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if ao&48 != 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ap != 25437567 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+672))
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if ar == at {
		goto m
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if au != 0 {
		i = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d == 0 {
		i = d
		goto b
	}
	t = d & -1048576
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if av != 0 {
		i = d
		goto b
	}
	E = t - -64
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(d)>>6)&16380-256)))))
	F = int32(uint32(d) >> 3)
	if int32(uint32(aw)>>(uint(F)%32))&1 != 0 {
		i = d
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)+32))
	ax = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	if ax != 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if ay == 1 {
		i = d
		goto b
	}
	H = 1
	I = F&131071 + H
	az = 0
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(I)>>3)&32764-256)))))
	if int32(uint32(aA)>>(uint(I)%32))&H == az {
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
		goto o
	}
p:
	if e == 0 {
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 25361976 {
		u = e
		goto e
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k = aN
d:
	if 18446743528248705024 <= uint64(k) {
		goto r
	}
	J = 0
s:
	switch J {
	case 0, 2:
		g = 8463970
		goto a
	default:
	case 4:
		goto t
	case 6:
		goto u
	case 8:
		goto v
	case 10:
		goto w
	case 12:
		goto x
	case 13:
		goto y
	case 14:
		goto z
	case 15:
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	m.G0 = c + 48
	m.StepsLeft = b
	return P
e:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	K = 16
	w = *(*float64)(unsafe.Add(a, uint32(u+K)))
	if l1 != 0 {
		goto B
	}
	v = 8637704
C:
	r = *(*int64)(unsafe.Add(a, uint32(v)))
	if uint64(r) <= 18446743536838639615 {
		goto D
	}
	L = 0
	m.StepsLeft = b - 1
	aK = Fn1672(m, l0, v, c+24)
	a = m.M
	b = m.StepsLeft
	if aK == L {
		O = L
		goto E
	}
F:
	if base.F64_ne(w, w) != 0 {
		goto G
	}
	h = base.I64_trunc_sat_f64_s(w)
	x = *(*float64)(unsafe.Add(a, uint32(c)+24))
	if uint64(base.I64_reinterpret_f64(x)&9223372036854775807) <= 9218868437227405311 {
		goto H
	}
	z = math.Float64frombits(uint64(0x7ff8000000000000))
I:
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	n = -523986010112
	*(*int64)(unsafe.Add(a, uint32(j+72))) = n
	*(*int64)(unsafe.Add(a, uint32(j - -64))) = n
	*(*int64)(unsafe.Add(a, uint32(j+56))) = n
	*(*int64)(unsafe.Add(a, uint32(j+48))) = n
	*(*int64)(unsafe.Add(a, uint32(j+40))) = n
	*(*int64)(unsafe.Add(a, uint32(j+32))) = n
	ag = math.Float64frombits(uint64(0x7ff8000000000000))
	ac = 86400000
	ad = base.I64_div_s(h, ac)
	if uint64(base.I64_reinterpret_f64(z)&9223372036854775807) < 9218868437227405312 {
		goto J
	}
	s = ag
K:
	if base.F64_le(base.F64_abs(s), float64(8.64e+15)) == 0 {
		p = math.Float64frombits(uint64(0xffffffffffffffff))
		goto g
	}
	ah = float64(0)
	if base.F64_eq(s, ah) != 0 {
		p = ah
		goto g
	}
	p = base.F64_add(base.F64_trunc(s), float64(0))
g:
	if base.F64_ne(p, p) != 0 {
		goto L
	}
	A = p
M:
	*(*float64)(unsafe.Add(a, uint32(j+16))) = A
	*(*float64)(unsafe.Add(a, uint32(l2))) = A
N:
	O = 1
E:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	P = O
	Q = aL
	R = aM
	goto f
h:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	P = 0
	Q = aI
	R = l0 + 12
	goto f
i:
	u = q
	goto e
k:
	e = f
	goto c
l:
	e = f
	goto c
m:
	e = f
	goto c
n:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	e = d
	goto c
o:
	if f != e {
		f = e
		goto j
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8448851
	*(*int32)(unsafe.Add(a, uint32(c))) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 2)
	a = m.M
	b = m.StepsLeft
	goto h
v:
	g = 8477382
	goto a
w:
	g = 8534366
	goto a
x:
	aE = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	g = aH
	goto a
y:
	g = 8411591
	goto a
A:
	g = 8479425
	goto a
z:
	g = 8493787
	goto a
t:
	g = 8480040
	goto a
u:
	g = 8529440
	goto a
r:
	J = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto s
B:
	v = l2 + K
	goto C
D:
	if uint64(r) < 18446743528248705024 {
		goto O
	}
	ae = base.F64_convert_i32_s(base.I32_wrap_i64(r))
P:
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ae
	goto F
O:
	ae = base.F64_reinterpret_i64(r)
	goto P
G:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	goto N
H:
	S = 1000
	T = base.I64_div_s(h, S)
	l = 63
	U = 60
	V = base.I64_rem_s((h-T*S)>>(uint(l)%64)+T, U)
	N = 60
	W = 3600000
	X = base.I64_div_s(h, W)
	Y = base.I64_rem_s((h-X*W)>>(uint(l)%64)+X, int64(24))
	Z = 60000
	aa = base.I64_div_s(h, Z)
	ab = base.I64_rem_s((h-aa*Z)>>(uint(l)%64)+aa, U)
	y = float64(0)
	if base.F64_eq(x, y) != 0 {
		goto Q
	}
	af = base.F64_add(base.F64_trunc(x), y)
R:
	z = base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64(V>>(uint(l)%64))&N+base.I32_wrap_i64(V)), float64(1000)), base.F64_add(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64(Y>>(uint(l)%64))&24+base.I32_wrap_i64(Y)), float64(3.6e+06)), base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64(ab>>(uint(l)%64))&N+base.I32_wrap_i64(ab)), float64(60000)))), af)
	goto I
Q:
	af = y
	goto R
J:
	s = base.F64_add(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64((h-ad*ac)>>63+ad)), float64(8.64e+07)), z)
	goto K
L:
	A = ag
	goto M
}
func Fn1567(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, P, c, e, aS, Q, w, o, g, aT, h, R, aU, x, p, aV int32
	var S, q, r, aW, aX, aY, aZ, T, U, a0, a1, a2, a3, V, y, W int32
	var j, k, X, a4, l, a5, Y, d, Z, a6, a7, aa, ab, a8, z, ac int32
	var ad, a9, A, B, ae, af, f, ag, ba, s, ah, ai, bb, aj, bc, ak int32
	var bd, al, t, am, be, an, ao, ap, aq, ar, i, n, as, at, au, av int32
	var C, u, aw, D, ax, ay, az, E, aA, aB, F, aC, aD, G, H, I int32
	var J, aE, aF, aG, bf, bg, bh, bi, aH, aI, bj, K, L, aJ, aK, aL int32
	var bk, v, bl, aM, aN, bm, N, bn, bo, bp int32
	var bq, aO, aP, aQ, br, O int64
	_ = bp
	aR = m.G0
	P = 32
	c = aR - P
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if e != 0 {
		goto f
	}
	Q = 0
g:
	w = Q << 2
	o = e + w
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	g = o + w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	if e == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(aT) {
		x = e
		p = o
		goto c
	}
	h = e + 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = h + w
	if uint32(R) < uint32(g) {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	x = h
	p = R
c:
	aV = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 16
	if p != g {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	l = c + 4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if a5 != 1 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bq = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = bq + 256
	d = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	aa = 32 - a7
	ab = int32(1) << (uint(aa) % 32)
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a8 != 0 {
		goto n
	}
	z = 0
o:
	if uint32(Z+a6) < uint32(int32(uint32(z*3)>>2)) {
		goto a
	}
	ac = 2
	if uint32(Z) < uint32(int32(uint32(z)>>(uint(ac)%32))) {
		goto p
	}
	ad = ab
q:
	m.StepsLeft = b - 1
	a9 = Fn1442(m, d, ad, 0)
	a = m.M
	b = m.StepsLeft
	if a9 != 2 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	aO = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aO + 256
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if B == A {
		goto a
	}
	ae = 32 - base.I32_wrap_i64(aO)&255
	af = int32(1) << (uint(ae) % 32)
	if 2 <= uint32(ae) {
		goto r
	}
	t = B
	am = af
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = be & -2
	an = am - 1
	if an != 0 {
		t = t + 4
		am = an
		goto s
	}
t:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ao == 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ap = base.I32_wrap_i64(aP) & 255
	aq = 32 - ap
	ar = ap
	i = ao
	n = A
	as = aq
	at = int32(1) << (uint(aq) % 32)
	aQ = aP
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 2
	av = n << (uint(au) % 32)
	C = i + av
	u = *(*int32)(unsafe.Add(a, uint32(C)))
	aw = 0
	if base.B2i32(uint32(au) <= uint32(u))&base.B2i32(u&1 == aw) == aw {
		goto v
	}
	D = int32(uint32(u) >> (uint(ar) % 32))
	ax = i + D<<2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay&1 != 0 {
		goto w
	}
	G = D
	H = ay
	I = ax
x:
	if G != n {
		goto y
	}
	aH = u
	aI = H
z:
	*(*int32)(unsafe.Add(a, uint32(C))) = aI
	*(*int32)(unsafe.Add(a, uint32(I))) = aH | 1
	br = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = bj
	L = n
	O = br
A:
	if K == 0 {
		goto a
	}
	aJ = base.I32_wrap_i64(O) & 255
	aK = 32 - aJ
	aL = int32(1) << (uint(aK) % 32)
	if uint32(L) < uint32(aL) {
		ar = aJ
		i = K
		n = L
		as = aK
		at = aL
		aQ = O
		goto u
	}
a:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l)+21)))
	if bk != 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aM = bl << 2
	if 12 <= uint32(aM) {
		goto B
	}
	N = 4
C:
	bn = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bn == 0 {
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if int32(uint32(N)>>(uint(32-bo)%32)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bp = Fn1442(m, v, N, 0)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	Q = int32(1) << (uint(P-aS) % 32)
	goto g
h:
	x = 0
	p = o
	goto c
j:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aU) < 2 {
		h = h + 4
		goto i
	}
	goto k
l:
	S = x
	q = p
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	switch r & 7 {
	case 0:
		goto E
	default:
	case 4:
		goto F
	}
d:
	W = 4
	j = q + W
	k = S + W
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	if uint32(g) <= uint32(j) {
		goto H
	}
	X = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(a4) < 2 {
		j = j + X
		k = k + X
		goto G
	}
H:
	if j != g {
		S = k
		q = j
		goto D
	}
	goto m
e:
	if y == r {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y
	goto d
F:
	U = 4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r ^ U
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+28))
	m.StepsLeft = b - 1
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+28, 8413402)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a2 != 0 {
		goto I
	}
	V = 2
J:
	y = V
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	m.StepsLeft = b - 1
	aY = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+28, 8413402)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aY != 0 {
		goto K
	}
	T = 2
L:
	y = T
	goto e
K:
	T = aZ
	goto L
I:
	V = a3 | U
	goto J
n:
	z = ab
	goto o
p:
	ad = ac << (uint(aa) % 32)
	goto q
r:
	f = B
	ag = af & -4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	s = -2
	*(*int32)(unsafe.Add(a, uint32(f))) = ba & s
	ah = 4
	ai = f + ah
	bb = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bb & s
	aj = f + 8
	bc = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bc & s
	ak = f + 12
	bd = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bd & s
	al = ag - ah
	if al != 0 {
		f = f + 16
		ag = al
		goto M
	}
	goto t
v:
	K = i
	L = n + 1
	O = aQ
	goto A
w:
	az = -1
	E = 1
	aA = D
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 1
	F = (E + aA) & int32(int64(az<<(uint(as)%32))^int64(az))
	aC = i + F<<2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD&aB != 0 {
		E = E + aB
		aA = F
		goto N
	}
	G = F
	H = aD
	I = aC
	goto x
y:
	J = 2
	aE = i + at<<(uint(J)%32)
	aF = aE + G<<(uint(J)%32)
	aG = aE + av
	bf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(J) <= uint32(H) {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bf
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	aH = bi
	aI = bh
	goto z
O:
	bg = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bg
	goto P
B:
	aN = 1
	bm = base.I32_div_u_s(aM|2, int32(3))
	N = aN << (uint(0-base.I32_clz(bm-aN)) % 32)
	goto C
}
func Fn1759(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, l, j, A, B, b, g, C, e, D, E, F, G, H, I, J int32
	var i, n, K, L, N, O, P, k, f, Q, R, S, T, o, U, p int32
	var V, q, W, X, Y, r, Z, aa, ab, s, ac, t, u, ad, an, ae int32
	var h, ao, ap, aq, ar, af, ag, ah, v, w, ai, aj, as, at, au, ak int32
	var al, x int32
	var am, d, y, av int64
	z = 2
	if 134217727 < uint32(l1) {
		x = z
		goto c
	}
	am = *(*int64)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = c - 1
	j = Fn1061(m, l1<<5)
	a = m.M
	c = m.StepsLeft
	if j == 0 {
		x = z
		goto c
	}
	if l1 == 0 {
		goto d
	}
	A = l1 & 7
	B = j + l1<<2
	if uint32(l1) < 8 {
		goto e
	}
	b = B
	g = j
	C = l1 & 134217720
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(g+4))) = e
	*(*int32)(unsafe.Add(a, uint32(b+52))) = e
	*(*int64)(unsafe.Add(a, uint32(b+44))) = d
	*(*int64)(unsafe.Add(a, uint32(b+36))) = d
	D = 28
	*(*int64)(unsafe.Add(a, uint32(b+D))) = d
	E = 8
	*(*int32)(unsafe.Add(a, uint32(g+E))) = e
	*(*int32)(unsafe.Add(a, uint32(b+80))) = e
	*(*int64)(unsafe.Add(a, uint32(b+72))) = d
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = d
	*(*int64)(unsafe.Add(a, uint32(b+56))) = d
	*(*int32)(unsafe.Add(a, uint32(g+12))) = e
	*(*int32)(unsafe.Add(a, uint32(b+108))) = e
	*(*int64)(unsafe.Add(a, uint32(b+100))) = d
	*(*int64)(unsafe.Add(a, uint32(b+92))) = d
	*(*int64)(unsafe.Add(a, uint32(b+84))) = d
	*(*int32)(unsafe.Add(a, uint32(g+16))) = e
	*(*int32)(unsafe.Add(a, uint32(b+136))) = e
	*(*int64)(unsafe.Add(a, uint32(b+128))) = d
	*(*int64)(unsafe.Add(a, uint32(b+120))) = d
	*(*int64)(unsafe.Add(a, uint32(b+112))) = d
	*(*int32)(unsafe.Add(a, uint32(g+20))) = e
	*(*int32)(unsafe.Add(a, uint32(b+164))) = e
	*(*int64)(unsafe.Add(a, uint32(b+156))) = d
	*(*int64)(unsafe.Add(a, uint32(b+148))) = d
	*(*int64)(unsafe.Add(a, uint32(b+140))) = d
	*(*int32)(unsafe.Add(a, uint32(g+24))) = e
	*(*int32)(unsafe.Add(a, uint32(b+192))) = e
	*(*int64)(unsafe.Add(a, uint32(b+184))) = d
	*(*int64)(unsafe.Add(a, uint32(b+176))) = d
	*(*int64)(unsafe.Add(a, uint32(b+168))) = d
	*(*int32)(unsafe.Add(a, uint32(g+D))) = e
	*(*int32)(unsafe.Add(a, uint32(b+220))) = e
	*(*int64)(unsafe.Add(a, uint32(b+212))) = d
	*(*int64)(unsafe.Add(a, uint32(b+204))) = d
	*(*int64)(unsafe.Add(a, uint32(b+196))) = d
	F = g + 32
	G = b + 224
	H = C - E
	if H != 0 {
		b = G
		g = F
		C = H
		goto f
	}
	if A == 0 {
		goto d
	}
	I = G
	J = F
g:
	i = I
	n = J
	K = A
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = L
	y = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(i))) = y
	N = K - 1
	if N != 0 {
		i = i + 28
		n = n + 4
		K = N
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto i
	}
	O = base.I32_clz(l1 - 1)
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(O) | am&-256 + 256
	if l != 0 {
		goto k
	}
l:
	m.StepsLeft = c - 1
	Fn1062(m, l)
	a = m.M
	c = m.StepsLeft
	x = 1
c:
	m.StepsLeft = c
	return x
e:
	I = B
	J = j
	goto g
i:
	O = 32
	goto j
k:
	P = int32(1) << (uint(32-base.I32_wrap_i64(am)&255) % 32)
	k = l
	f = l + P<<2
	Q = 0
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(R) < 2 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	T = 32 - S
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = R & -2
	p = int32(uint32(U) >> (uint(S) % 32))
	V = 2
	q = o + p<<(uint(V)%32)
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(W) < uint32(V) {
		goto n
	}
	Y = -1
	r = 1
	Z = q
	aa = p
	ab = W
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab | s
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = (r + aa) & int32(int64(Y<<(uint(T)%32))^int64(Y))
	u = ac + t<<2
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(s) < uint32(ad) {
		r = r + s
		Z = u
		aa = t
		ab = ad
		goto o
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ae = u
	h = ac + int32(1)<<(uint(32-an)%32)<<2 + t*28
p:
	*(*int32)(unsafe.Add(a, uint32(ae))) = U
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ar
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if af == 8 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 8
b:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(au) < 2 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ak == 8 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, ak)
	a = m.M
	c = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	al = Q + 1
	if al != P {
		k = k + 4
		f = f + 28
		Q = al
		goto m
	}
	goto l
n:
	if o != 0 {
		goto r
	}
	X = 0
s:
	ae = q
	h = o + X<<2 + p*28
	goto p
r:
	X = int32(1) << (uint(T) % 32)
	goto s
q:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 8
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ag == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = ah
	w = 8
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	av = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(w))) = av
	ai = 8
	aj = v + ai
	if uint32(aj) < uint32(ah+ag<<3) {
		v = aj
		w = w + ai
		goto t
	}
	goto b
	goto b
}
func Fn1879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ap, b, t, B, aq, ar, as, at, au, i, C, av, D, aw, ax, ay int32
	var az, aA, aB, d, x, aC, E, aD, F, G, aE, aF, H, I, aG, aH int32
	var k, g, J, aI, aJ, aK, K, L, aL, aM, aN, aO, j, N, aP, y int32
	var O, f, aQ, P, o, aR, aS, aT, aU, Q, aV, R, aW, aX, aY, aZ int32
	var a0, S, T, U, V, e, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, u, z, bd, W, p, be, bf, bg, bh, X, bi, bj, bk, Y int32
	var bl, bm, bn, Z, aa, ab, ac, bo, A, ad, bp, bq, br, bs, s, bt int32
	var ae, af, bu, ag, bv, bw, bx, v, l, by, ah, ai, aj, q int32
	var n, bz, r, bA, w, bB, ak, al, am, an int64
	var h, ao float64
	_ = aQ
	ap = m.G0
	b = ap - 144
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 18446743536838639616 <= uint64(n) {
		goto l
	}
	w = n
m:
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 25954168
	aP = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 343597383688
	y = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	O = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 | O
	f = b + 28
	aQ = 8623528
	P = b + 32
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if aR == O {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aY-o) <= 11 {
		goto o
	}
	S = o
p:
	T = S + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	if uint32(o) <= uint32(T) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 144
	m.StepsLeft = c
	return q
l:
	if n&-4294967296 != -498216206336 {
		r = n
		goto h
	}
	t = base.I32_wrap_i64(n)
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar == 25377272 {
		goto r
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if as&48 != 0 {
		r = n
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)+8))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if au != 25437567 {
		r = n
		goto h
	}
	i = t
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if av&48 != 0 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if aw != 25437567 {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+672))
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if ay == aA {
		goto v
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if aB != 0 {
		k = 0
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if d == 0 {
		k = d
		goto c
	}
	x = d & -1048576
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC != 0 {
		k = d
		goto c
	}
	E = x - -64
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(d)>>6)&16380-256)))))
	F = int32(uint32(d) >> 3)
	if int32(uint32(aD)>>(uint(F)%32))&1 != 0 {
		k = d
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(x)+32))
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	if aE != 0 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if aF == 1 {
		k = d
		goto c
	}
	H = 1
	I = F&131071 + H
	aG = 0
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(I)>>3)&32764-256)))))
	if int32(uint32(aH)>>(uint(I)%32))&H == aG {
		k = d
		goto c
	}
	m.StepsLeft = c - 1
	Fn3593(m, d)
	a = m.M
	c = m.StepsLeft
	k = d
c:
	g = k
d:
	if g != 0 {
		goto x
	}
y:
	if g == 0 {
		goto z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK == 25377272 {
		N = g
		goto i
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r = bz
h:
	K = 0
	if 18446743528248705024 <= uint64(r) {
		goto A
	}
	L = K
B:
	switch L {
	case 0, 2:
		j = 8463970
		goto a
	default:
	case 4:
		goto C
	case 6:
		goto D
	case 8:
		goto E
	case 10:
		goto F
	case 12:
		goto G
	case 13:
		goto H
	case 14:
		goto I
	case 15:
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bA = *(*int64)(unsafe.Add(a, uint32(N+16)))
	w = bA
	goto m
r:
	N = t
	goto i
t:
	g = i
	goto d
u:
	g = i
	goto d
v:
	g = i
	goto d
w:
	m.StepsLeft = c - 1
	Fn3537(m, d)
	a = m.M
	c = m.StepsLeft
	g = d
	goto d
x:
	if i != g {
		i = g
		goto s
	}
	goto y
z:
	J = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, J, 1)
	a = m.M
	c = m.StepsLeft
	q = J
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8519969
	*(*int32)(unsafe.Add(a, uint32(b))) = 8464366
	m.StepsLeft = c - 1
	Fn11038(m, l0, 3, b, 2)
	a = m.M
	c = m.StepsLeft
	q = K
	goto b
E:
	j = 8477382
	goto a
F:
	j = 8534366
	goto a
G:
	aL = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r))))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	j = aO
	goto a
H:
	j = 8411591
	goto a
J:
	j = 8479425
	goto a
I:
	j = 8493787
	goto a
C:
	j = 8480040
	goto a
D:
	j = 8529440
	goto a
A:
	L = base.I32_wrap_i64(int64(uint64(r)>>32)) & 15
	goto B
e:
	by = *(*int32)(unsafe.Add(a, uint32(b)+132))
	switch by - 1 {
	case 0:
		goto K
	case 1:
		goto L
	default:
		q = l
		goto b
	}
f:
	l = 0
	goto e
g:
	if u == 0 {
		goto f
	}
	if uint64(w) < 18446743528248705024 {
		goto M
	}
	h = base.F64_convert_i32_s(base.I32_wrap_i64(w))
N:
	ak = base.I64_reinterpret_f64(h)
	al = ak & 9223372036854775807
	am = 9218868437227405312
	z = 0
	if base.B2i32(ak == int64(-9223372036854775807-1))|base.B2i32(al == am)|base.B2i32(uint64(am) < uint64(al))|base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == z)|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == z)|base.F64_ne(h, base.F64_trunc(h))) == z {
		goto O
	}
	if base.F64_ne(h, h) != 0 {
		goto P
	}
	ao = h
Q:
	an = base.I64_reinterpret_f64(ao)
R:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	m.StepsLeft = c - 1
	bd = Fn1798(m, b+16, b+28)
	a = m.M
	c = m.StepsLeft
	if bd == 0 {
		goto f
	}
	W = b + 32
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	be = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if be == 1 {
		goto S
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(bl-p) <= 1 {
		goto T
	}
	Z = p
U:
	aa = Z + 2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	if uint32(aa) < uint32(p) {
		goto V
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ab != 0 {
		goto W
	}
	ac = 2
X:
	*(*int32)(unsafe.Add(a, uint32(p<<1+ac))) = 2687017
	bo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = bo
Y:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if ad == A {
		goto Z
	}
	if 1073741823 <= uint32(A-ad) {
		goto aa
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bv == 1 {
		goto ab
	}
	m.StepsLeft = c - 1
	bx = Fn5138(m, b+28, ag, 0)
	a = m.M
	c = m.StepsLeft
	v = bx
j:
	if v == 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(v) | -489626271744
	l = 1
	goto e
n:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aS) < uint32(o+12) {
		goto ad
	}
	Q = o
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = Q + aV
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aW
	bB = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(R))) = bB
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aX + 12
	u = 1
	goto g
ad:
	m.StepsLeft = c - 1
	aT = Fn1105(m, P, 12)
	a = m.M
	c = m.StepsLeft
	if aT != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(f)+16))
		Q = aU
		goto ae
	}
	u = 0
	goto g
o:
	m.StepsLeft = c - 1
	aZ = Fn1106(m, P, 12)
	a = m.M
	c = m.StepsLeft
	if aZ != 0 {
		a0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
		S = a0
		goto p
	}
	u = 0
	goto g
q:
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if U != 0 {
		goto af
	}
	V = 2
ag:
	e = o<<1 + V
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(a2)
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(a5)
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(a6)
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(a7)
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(a9)
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(ba)
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(bb)
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(bc)
	u = 1
	goto g
af:
	V = U
	goto ag
M:
	h = base.F64_reinterpret_i64(w)
	goto N
O:
	an = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(h)) | -541165879296
	goto R
P:
	ao = math.Float64frombits(uint64(0x7ff8000000000000))
	goto Q
V:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(bf) < uint32(p+2) {
		goto ah
	}
	X = p
ai:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bj = 10537
	*(*uint16)(unsafe.Add(a, uint32(X+bi))) = uint16(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Y = bk + 2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	A = Y
	goto Y
ah:
	m.StepsLeft = c - 1
	bg = Fn1105(m, W, 2)
	a = m.M
	c = m.StepsLeft
	if bg == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	X = bh
	goto ai
T:
	m.StepsLeft = c - 1
	bm = Fn1106(m, W, 2)
	a = m.M
	c = m.StepsLeft
	if bm == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Z = bn
	goto U
W:
	ac = ab
	goto X
Z:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+112))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[6])))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+448))
	v = bs
	goto j
aa:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(s)+160))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = bt + ae
	af = 0
	m.StepsLeft = c - 1
	Fn11038(m, s, 129, af, ae)
	a = m.M
	c = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(s)+160))
	*(*int32)(unsafe.Add(a, uint32(s)+160)) = bu - 1
	l = af
	goto e
ab:
	m.StepsLeft = c - 1
	bw = Fn5137(m, b+28, ag, 0)
	a = m.M
	c = m.StepsLeft
	v = bw
	goto j
ac:
	l = 0
	goto e
k:
	m.StepsLeft = c - 1
	Fn1062(m, aj)
	a = m.M
	c = m.StepsLeft
	q = l
	goto b
L:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ai == y {
		q = l
		goto b
	}
	aj = ai
	goto k
K:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ah != y {
		aj = ah
		goto k
	}
	q = l
	goto b
}
func Fn1934(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bR, d, aj, o, k, ak, al, am, an, H, u, g, c, h, ao, ap int32
	var aq, ar, as, at, au, v, av, aw, I, J, ax, ay, az, aA, aB, aC int32
	var bS, i, p, bT, aD, w, aE, aF, aG, aH, aI, aJ, x, aK, aL, aM int32
	var K, aN, aO, aP, L, aQ, N, O, aR, bU, aS, aT, y, z, P, aU int32
	var q, bV, bW, e, bX, r, aV, Q, aW, A, aX, aY, aZ, a0, R, a1 int32
	var a2, a3, bY, a4, a5, a6, a7, a8, S, T, U, a9, bZ, ba, bb, bc int32
	var V, W, bd, b0, b1, be, bf, b2, b3, B, b4, l, n, bg, b5, bh int32
	var C, bi, b6, X, bj, b7, bk, bl, bm, b8, Y, bn, b9, bo, bp, ca int32
	var cb, cc, cd, ce, cf, cg, D, j, E, bq, Z, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, br, aa, bs, s, cr, cs, f, ct, t, bt, ab int32
	var bu, F, bv, bw, bx, by, ac, bz, bA, bB, cu, bC, bD, bE, bF, bG int32
	var ad, ae, af, bH, cv, bI, bJ, bK, ag, ah, bL, cw, cx, bM, bN, cy int32
	var cz, G, cA, cB, cC, bO, cD, bP, ai int32
	var bQ int64
	_, _ = b4, cA
	bR = m.G0
	d = bR - 16
	m.G0 = d
	aj = 2
	if 536870911 < uint32(l1) {
		ai = aj
		goto e
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	k = Fn1061(m, l1<<3)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		ai = aj
		goto e
	}
	ak = int32(1) << (uint(32-base.I32_wrap_i64(bQ)&255) % 32)
	if o != 0 {
		goto j
	}
	al = 0
k:
	if l1 == 0 {
		goto f
	}
	am = l1 & 7
	an = l1 << 2
	H = k + an
	if uint32(l1) < 8 {
		goto l
	}
	u = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = u + k
	c = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	h = u + H
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(g+ao))) = c
	*(*int32)(unsafe.Add(a, uint32(h+ao))) = c
	ap = 8
	*(*int32)(unsafe.Add(a, uint32(g+ap))) = c
	*(*int32)(unsafe.Add(a, uint32(h+ap))) = c
	aq = 12
	*(*int32)(unsafe.Add(a, uint32(g+aq))) = c
	*(*int32)(unsafe.Add(a, uint32(h+aq))) = c
	ar = 16
	*(*int32)(unsafe.Add(a, uint32(g+ar))) = c
	*(*int32)(unsafe.Add(a, uint32(h+ar))) = c
	as = 20
	*(*int32)(unsafe.Add(a, uint32(g+as))) = c
	*(*int32)(unsafe.Add(a, uint32(h+as))) = c
	at = 24
	*(*int32)(unsafe.Add(a, uint32(g+at))) = c
	*(*int32)(unsafe.Add(a, uint32(h+at))) = c
	au = 28
	*(*int32)(unsafe.Add(a, uint32(g+au))) = c
	*(*int32)(unsafe.Add(a, uint32(h+au))) = c
	v = u + 32
	if an&2147483616 != v {
		u = v
		goto m
	}
	if am == 0 {
		goto f
	}
	av = v + H
	aw = v + k
n:
	I = aw
	J = av
	ax = am
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = ay
	*(*int32)(unsafe.Add(a, uint32(J))) = ay
	az = 4
	aA = ax - 1
	if aA != 0 {
		I = I + az
		J = J + az
		ax = aA
		goto o
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto p
	}
	aB = base.I32_clz(l1 - 1)
q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(aB) | bQ&-256 + 256
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o + al<<2
	if o != 0 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	ai = 1
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return ai
j:
	al = ak
	goto k
l:
	av = H
	aw = k
	goto n
p:
	aB = 32
	goto q
r:
	aC = ak
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = m.G0
	i = bS - 16
	m.G0 = i
	p = d + 8
	bT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if uint32(aD) < 2 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aF = 32 - aE
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aH = aD & -2
	aI = int32(uint32(aH) >> (uint(aE) % 32))
	aJ = 2
	x = aG + aI<<(uint(aJ)%32)
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(aK) < uint32(aJ) {
		goto u
	}
	aM = -1
	K = 1
	aN = aI
	aO = x
	aP = aK
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP | L
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	N = (K + aN) & int32(int64(aM<<(uint(aF)%32))^int64(aM))
	O = aQ + N<<2
	aR = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(L) < uint32(aR) {
		K = K + L
		aN = N
		aO = O
		aP = aR
		goto v
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aS = 2
	aT = O
	y = aQ + int32(1)<<(uint(32-bU)%32)<<(uint(aS)%32) + N<<(uint(aS)%32)
w:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aH
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	if P != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
d:
	cf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if uint32(cg) < 2 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	if j == 0 {
		goto a
	}
	E = j & -1048576
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	if bq == 0 {
		goto y
	}
	s = bq
z:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(s)+273)))
	if cr != 1 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(s)+156))
	if D == cs {
		goto A
	}
	f = s + 128
	ct = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ct == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bt = -2
	ab = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bu = ab * -480352335
	if uint32(bu) <= 1 {
		goto B
	}
	F = bu & bt
C:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bw = int32(uint32(F) >> (uint(bv) % 32))
	bx = bw << 2
	by = t + bx
	ac = *(*int32)(unsafe.Add(a, uint32(by)))
	if ac == 0 {
		goto a
	}
	bz = 32 - bv
	if t != 0 {
		goto D
	}
	bA = 0
E:
	bB = t + bA<<2
	if F == ac&-2 {
		goto F
	}
G:
	bC = -1
	bD = int32(int64(bC<<(uint(bz)%32)) ^ int64(bC))
	bE = bD & (bw + 1)
	bF = t + bE<<2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if bG == 0 {
		goto a
	}
	ad = 2
	ae = bG
	af = bE
	bH = bF
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == ae&-2 {
		goto I
	}
J:
	bI = (ad + af) & bD
	bJ = t + bI<<2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bK != 0 {
		ad = ad + 1
		ae = bK
		af = bI
		bH = bJ
		goto H
	}
a:
	cB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	m.G0 = i + 16
	cC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bO = 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cC + bO
	cD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cD + bO
	bP = aC - 1
	if bP != 0 {
		aC = bP
		goto t
	}
	goto s
u:
	if aG != 0 {
		goto K
	}
	aL = 0
L:
	aT = x
	y = x + aL<<2
	goto w
K:
	aL = int32(1) << (uint(aF) % 32)
	goto L
x:
	aU = P & -1048576
	q = *(*int32)(unsafe.Add(a, uint32(aU)))
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if bV != 1 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(q)+156))
	if z == bW {
		goto M
	}
	e = q + 128
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bX == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aV = -2
	Q = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aW = Q * -480352335
	if uint32(aW) <= 1 {
		goto N
	}
	A = aW & aV
O:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aY = int32(uint32(A) >> (uint(aX) % 32))
	aZ = aY << 2
	a0 = r + aZ
	R = *(*int32)(unsafe.Add(a, uint32(a0)))
	if R == 0 {
		goto b
	}
	a1 = 32 - aX
	if r != 0 {
		goto P
	}
	a2 = 0
Q:
	a3 = r + a2<<2
	if A == R&-2 {
		goto R
	}
S:
	a4 = -1
	a5 = int32(int64(a4<<(uint(a1)%32)) ^ int64(a4))
	a6 = a5 & (aY + 1)
	a7 = r + a6<<2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 == 0 {
		goto b
	}
	S = 2
	T = a8
	U = a6
	a9 = a7
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == T&-2 {
		goto U
	}
V:
	ba = (S + U) & a5
	bb = r + ba<<2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc != 0 {
		S = S + 1
		T = bc
		U = ba
		a9 = bb
		goto T
	}
b:
	*(*int32)(unsafe.Add(a, uint32(y))) = P
	l = *(*int32)(unsafe.Add(a, uint32(aU)))
	if l == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	n = l + 128
	bg = i + 8
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if b5 != 1 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	C = *(*int32)(unsafe.Add(a, uint32(l)+256))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bi != 0 {
		goto W
	}
X:
	bm = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if bm != 0 {
		goto Y
	}
Z:
	ca = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if ca != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if uint32(cd) < uint32(ce) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, l, 20)
	a = m.M
	b = m.StepsLeft
c:
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = 0
	goto b
N:
	A = aV
	goto O
P:
	a2 = int32(1) << (uint(a1) % 32)
	goto Q
g:
	if uint32(V) < 2 {
		goto b
	}
	if V&1 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
ad:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	be = 1
	bf = b1 - be
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bf
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b3 != 0 {
		goto ae
	}
	B = 0
af:
	if base.B2i32(uint32(B) < 5)|base.B2i32(uint32(int32(uint32(B)>>2)) < uint32(bf)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	b4 = Fn1135(m, e, int32(uint32(B)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
R:
	bY = *(*int32)(unsafe.Add(a, uint32(aZ+a3)))
	if bY == Q {
		V = R
		W = a0
		goto g
	}
	goto S
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(a3+U<<2)))
	if bZ == Q {
		V = T
		W = a9
		goto g
	}
	goto V
ac:
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = bd
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b0 + bd
	goto ad
ae:
	B = be << (uint(32-b2) % 32)
	goto af
ag:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	X = b6
	bj = bi << 2
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(bh-b7) <= 1048575 {
		goto c
	}
	bk = 4
	bl = bj - bk
	if bl != 0 {
		X = X + bk
		bj = bl
		goto ah
	}
	goto X
Y:
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+80))
	Y = b8
	bn = bm << 2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(bh-b9) <= 1048575 {
		goto c
	}
	bo = 4
	bp = bn - bo
	if bp != 0 {
		Y = Y + bo
		bn = bp
		goto ai
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	cb = Fn1535(m, n, l+156)
	a = m.M
	b = m.StepsLeft
	if cb == 0 {
		goto ag
	}
	goto ab
y:
	Z = *(*int32)(unsafe.Add(a, uint32(E)+32))
	ch = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)+8))))
	if ch == 0 {
		goto a
	}
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(ci)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		aa = j
		goto h
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	if cj == 1 {
		goto aj
	}
ak:
	co = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, co, j, cq)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if br == 0 {
		goto a
	}
	aa = br
h:
	bs = *(*int32)(unsafe.Add(a, uint32(aa&-1048576)))
	if bs == 0 {
		goto a
	}
	s = bs
	goto z
aj:
	ck = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+68))
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm+172)))
	if cl != cn {
		aa = j
		goto h
	}
	goto ak
A:
	*(*int32)(unsafe.Add(a, uint32(s)+156)) = 0
	goto a
B:
	F = bt
	goto C
D:
	bA = int32(1) << (uint(bz) % 32)
	goto E
i:
	if uint32(ag) < 2 {
		goto a
	}
	if ag&1 != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
am:
	cx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bM = 1
	bN = cx - bM
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bN
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cz != 0 {
		goto an
	}
	G = 0
ao:
	if base.B2i32(uint32(G) < 5)|base.B2i32(uint32(int32(uint32(G)>>2)) < uint32(bN)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cA = Fn1135(m, f, int32(uint32(G)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
F:
	cu = *(*int32)(unsafe.Add(a, uint32(bx+bB)))
	if cu == ab {
		ag = ac
		ah = by
		goto i
	}
	goto G
I:
	cv = *(*int32)(unsafe.Add(a, uint32(bB+af<<2)))
	if cv == ab {
		ag = ae
		ah = bH
		goto i
	}
	goto J
al:
	bL = 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bL
	cw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cw + bL
	goto am
an:
	G = bM << (uint(32-cy) % 32)
	goto ao
}
func Fn1945(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, i, ao, E, ap, aq, F, ar, l, n, G, s, as, t, at, H int32
	var au, av, aw, ax, ay, az, aA, o, u, k, I, J, c, e, K, h int32
	var L, N, O, P, Q, R, S, j, v, T, U, V, W, p, f, X int32
	var Y, Z, aa, w, ab, x, ac, y, ad, ae, af, z, ag, ah, ai, A int32
	var aj, B, C, ak, aB, al, g, aC, aD, aE, aF, aG, aH, aI, aJ, am int32
	var D int32
	var an, d, q, aK int64
	if 1073741825 <= uint32(l1) {
		goto f
	}
	F = 2
	an = base.I64_extend_i32_u(l1) * 36
	if base.I32_wrap_i64(int64(uint64(an)>>32)) != 0 {
		D = F
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = base.I32_wrap_i64(an)
	m.StepsLeft = b - 1
	G = Fn1061(m, n)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto g
	}
	k = G
h:
	if l1 == 0 {
		goto d
	}
	I = l1 & 7
	J = k + l1<<2
	if uint32(l1) < 8 {
		goto i
	}
	c = J
	e = k
	K = l1 & 2147483640
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(e+4))) = h
	*(*int64)(unsafe.Add(a, uint32(c+56))) = d
	*(*int64)(unsafe.Add(a, uint32(c+48))) = d
	*(*int64)(unsafe.Add(a, uint32(c+40))) = d
	L = 32
	*(*int64)(unsafe.Add(a, uint32(c+L))) = d
	N = 8
	*(*int32)(unsafe.Add(a, uint32(e+N))) = h
	*(*int64)(unsafe.Add(a, uint32(c+88))) = d
	*(*int64)(unsafe.Add(a, uint32(c+80))) = d
	*(*int64)(unsafe.Add(a, uint32(c+72))) = d
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = d
	*(*int32)(unsafe.Add(a, uint32(e+12))) = h
	*(*int64)(unsafe.Add(a, uint32(c+120))) = d
	*(*int64)(unsafe.Add(a, uint32(c+112))) = d
	*(*int64)(unsafe.Add(a, uint32(c+104))) = d
	*(*int64)(unsafe.Add(a, uint32(c+96))) = d
	*(*int32)(unsafe.Add(a, uint32(e+16))) = h
	*(*int64)(unsafe.Add(a, uint32(c+152))) = d
	*(*int64)(unsafe.Add(a, uint32(c+144))) = d
	*(*int64)(unsafe.Add(a, uint32(c+136))) = d
	*(*int64)(unsafe.Add(a, uint32(c+128))) = d
	*(*int32)(unsafe.Add(a, uint32(e+20))) = h
	*(*int64)(unsafe.Add(a, uint32(c+184))) = d
	*(*int64)(unsafe.Add(a, uint32(c+176))) = d
	*(*int64)(unsafe.Add(a, uint32(c+168))) = d
	*(*int64)(unsafe.Add(a, uint32(c+160))) = d
	*(*int32)(unsafe.Add(a, uint32(e+24))) = h
	*(*int64)(unsafe.Add(a, uint32(c+216))) = d
	*(*int64)(unsafe.Add(a, uint32(c+208))) = d
	*(*int64)(unsafe.Add(a, uint32(c+200))) = d
	*(*int64)(unsafe.Add(a, uint32(c+192))) = d
	*(*int32)(unsafe.Add(a, uint32(e+28))) = h
	*(*int64)(unsafe.Add(a, uint32(c+248))) = d
	*(*int64)(unsafe.Add(a, uint32(c+240))) = d
	*(*int64)(unsafe.Add(a, uint32(c+232))) = d
	*(*int64)(unsafe.Add(a, uint32(c+224))) = d
	O = e + L
	P = c + 256
	Q = K - N
	if Q != 0 {
		c = P
		e = O
		K = Q
		goto j
	}
	if I == 0 {
		goto d
	}
	R = P
	S = O
k:
	j = R
	v = S
	T = I
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(j))) = q
	U = T - 1
	if U != 0 {
		j = j + 32
		v = v + 4
		T = U
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	if uint32(l1) < 2 {
		goto m
	}
	V = base.I32_clz(l1 - 1)
n:
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(V) | aK&-256 + 256
	if l != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	D = 1
c:
	m.StepsLeft = b
	return D
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r&1 == 0 {
		aq = 1
		*(*uint8)(unsafe.Add(a, uint32(r)+74)) = uint8(aq)
		m.StepsLeft = b
		return 2
	}
	i = r & -2
	if i != 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return 2
q:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+160))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = ao + E
	m.StepsLeft = b - 1
	Fn1069(m, i, 129, 0)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(i)+160))
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = ap - E
	goto r
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s&1 == 0 {
		goto s
	}
	t = s & -2
	at = *(*int32)(unsafe.Add(a, uint32(t)+112))
	H = 0
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au+172)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+112))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+968))
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3511(m, at+832)
	a = m.M
	b = m.StepsLeft
	switch H {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
s:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+73)) = uint8(as)
	m.StepsLeft = b
	return 2
w:
	if u == 0 {
		D = F
		goto c
	}
	k = u
	goto h
e:
	goto w
a:
	u = 0
	goto e
b:
	if o != 0 {
		u = o
		goto e
	}
	if t == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6684(m, t)
	a = m.M
	b = m.StepsLeft
	goto a
t:
	m.StepsLeft = b - 1
	aA = Fn1061(m, n)
	a = m.M
	b = m.StepsLeft
	o = aA
	goto b
v:
	m.StepsLeft = b - 1
	az = Fn1064(m, H, n)
	a = m.M
	b = m.StepsLeft
	o = az
	goto b
u:
	m.StepsLeft = b - 1
	ay = Fn1063(m, n, 1)
	a = m.M
	b = m.StepsLeft
	o = ay
	goto b
i:
	R = J
	S = k
	goto k
m:
	V = 32
	goto n
o:
	W = int32(1) << (uint(32-ar) % 32)
	p = l
	f = l + W<<2
	X = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 2 <= uint32(Y) {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	am = X + 1
	if W != am {
		p = p + 4
		f = f + 32
		X = am
		goto x
	}
	goto p
y:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aa = 32 - Z
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = Y & -2
	x = int32(uint32(ab) >> (uint(Z) % 32))
	ac = 2
	y = w + x<<(uint(ac)%32)
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(ad) < uint32(ac) {
		goto A
	}
	af = -1
	z = 1
	ag = y
	ah = x
	ai = ad
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai | A
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = (z + ah) & int32(int64(af<<(uint(aa)%32))^int64(af))
	C = aj + B<<2
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(A) < uint32(ak) {
		z = z + A
		ag = C
		ah = B
		ai = ak
		goto B
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	al = C
	g = aj + int32(1)<<(uint(32-aB)%32)<<2 + B<<5
C:
	*(*int32)(unsafe.Add(a, uint32(al))) = ab
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aG
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aJ
	goto z
A:
	if w != 0 {
		goto D
	}
	ae = 0
E:
	al = y
	g = w + ae<<2 + x<<5
	goto C
D:
	ae = int32(1) << (uint(aa) % 32)
	goto E
}
func Fn2493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bd, c, be, ai, l, aj, bf, ak, e, al, am, an, j, n, s, bg int32
	var bh, bi, ao, t, bj, u, I, o, h, v, bk, bl, J, K, bm, bn int32
	var w, bo, x, bp, y, L, k, z, bq, N, O, ap, aq, P, ar, as int32
	var A, br, bs, bt, bu, bv, bw, bx, Q, at, R, by, bz, bA, S, bB int32
	var bC, B, bD, bE, au, bF, bG, p, bH, bI, bJ, bK, bL, av, bM, bN int32
	var aw, ax, bO, ay, az, aA, C, T, i, D, bP, d, E, bQ, aB, bR int32
	var bS, bT, bU, bV, aC, bW, aD, aE, aF, bX, bY, aG, bZ, aH, aI, U int32
	var V, b0, f, b1, aJ, W, aK, aL, aM, X, b2, b3, aN, b4, b5, aO int32
	var b6, b7, b8, b9, aP, Y, ca, cb, cc, aQ, q, cd, r, aR, F, Z int32
	var aS, aT, aa, ce, aU, aV, aW, aX, ab, G, ac, cf, aY, aZ, a0, ad int32
	var cg, a1, a2, a3, ch, ae, ci, cj, H, ck, cl, a4, cm, a5, a6, cn int32
	var af, ag, ah, co, a7, cp, cq, cr, g, a8, a9, ba, bb, bc int32
	var cs int64
	_, _, _, _, _ = bi, bm, bn, bq, ca
	bd = m.G0
	c = bd - 48
	m.G0 = c
	be = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = be + ai
	l = l1 & -4
	switch l1&3 - ai {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	p = bx
c:
	bH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	av = bL
l:
	bM = *(*int32)(unsafe.Add(a, uint32(av)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+824))
	if ax == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(aw)+820))
	az = -2
	aA = l1 * -480352335
	if uint32(aA) <= 1 {
		goto n
	}
	C = aA & az
o:
	T = c + 44
	i = 1
	D = ay
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	d = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if d == 0 {
		goto a
	}
	E = d & -1048576
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if bQ != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(E)+32))
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB)+8))))
	if bR != 0 {
		goto q
	}
	aC = E - -64
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC+int32(uint32(d)>>6)&16380-256)))))
	aD = int32(uint32(d) >> 3)
	if int32(uint32(bW)>>(uint(aD)%32))&1 != 0 {
		goto a
	}
	aE = 1
	aF = aD&131071 + aE
	bX = 0
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC+int32(uint32(aF)>>3)&32764-256)))))
	if int32(uint32(bY)>>(uint(aF)%32))&aE == bX {
		goto a
	}
	aG = 7
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(bZ<<2)+uint32(_consts[7])))
	if uint32(aG) <= uint32(aH) {
		goto r
	}
	aI = aH
s:
	U = d | aI
	V = 0
	b0 = m.G0
	f = b0 - 16
	m.G0 = f
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(V)
	b1 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b1+172)))
	if aJ != 0 {
		goto t
	}
	aM = V
u:
	X = U & -1048576
	b2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if b2 == 0 {
		goto v
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(U&-8-8)))
	aN = b3 & -4
w:
	b4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	if b5 != 1 {
		goto x
	}
	aP = aM
y:
	if aP == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Y == 0 {
		goto f
	}
	ca = 8
	cb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)+8))))
	cc = cb - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Y)+8)), uint32(cc))
f:
	m.G0 = f + 16
a:
	q = *(*int32)(unsafe.Add(a, uint32(D)))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+220))
	if cd == 0 {
		g = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+216))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+208)))
	F = int32(uint32(C) >> (uint(aR) % 32))
	Z = *(*int32)(unsafe.Add(a, uint32(r+F<<2)))
	if Z == 0 {
		g = i
		goto b
	}
	aS = 32 - aR
	if r != 0 {
		goto z
	}
	aT = 0
A:
	aa = r + aT<<2
	if C == Z&-2 {
		goto B
	}
C:
	aU = -1
	aV = int32(int64(aU<<(uint(aS)%32)) ^ int64(aU))
	aW = aV & (F + 1)
	aX = *(*int32)(unsafe.Add(a, uint32(r+aW<<2)))
	if aX == 0 {
		g = i
		goto b
	}
	ab = 2
	G = aW
	ac = aX
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == ac&-2 {
		goto E
	}
F:
	aY = (ab + G) & aV
	aZ = *(*int32)(unsafe.Add(a, uint32(r+aY<<2)))
	if aZ != 0 {
		ab = ab + 1
		G = aY
		ac = aZ
		goto D
	}
	g = i
b:
	a8 = D + 8
	if a8 != ay+ax<<3 {
		i = g
		D = a8
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if g&1 == 0 {
		goto G
	}
	ba = a9
H:
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ba - bb
	bc = bb
I:
	m.G0 = c + 48
	m.StepsLeft = b
	return bc
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = a9 - 1
	m.StepsLeft = b - 1
	Fn2485(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bc = 0
	goto I
j:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+24))
	p = bG
	goto c
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+60))
	at = Q & 3
	if 2 <= uint32(at) {
		goto J
	}
	S = Q & -4
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	if bB&1 != 0 {
		goto K
	}
	B = S
L:
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	if bD&1 != 0 {
		goto M
	}
	au = B
N:
	bF = *(*int32)(unsafe.Add(a, uint32(au+32)))
	p = bF
	goto c
k:
	aj = 0
	bf = m.G0
	ak = 32
	e = bf - ak
	m.G0 = e
	al = *(*int32)(unsafe.Add(a, uint32(l)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj
	am = l + ak
	m.StepsLeft = b - 1
	an = Fn7352(m, al, e+8)
	a = m.M
	b = m.StepsLeft
	if an == aj {
		A = am
		goto e
	}
	j = al
	n = an
	s = am
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+24)))
	if uint32((bh-1)&255) < 2 {
		A = s
		goto e
	}
	bi = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(n)+280)), base.Ui32(int32(1))))
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+276))))
	t = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if t != 0 {
		goto P
	}
Q:
	bm = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n)+280)), base.Ui32(int32(1))))
d:
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	ar = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	m.StepsLeft = b - 1
	as = Fn7352(m, ar, e+8)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		j = ar
		n = as
		s = P
		goto O
	}
	A = P
e:
	br = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.StepsLeft = b - 1
	bs = Fn7170(m, br)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	m.G0 = e + 32
	av = bw
	goto l
R:
	m.StepsLeft = b - 1
	Fn10874(m, k, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn10874(m, o, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bn = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n)+280)), base.Ui32(int32(1))))
	w = *(*int32)(unsafe.Add(a, uint32(h)+132))
	if w == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	x = j - bo
	bp = *(*int32)(unsafe.Add(a, uint32(h)+128))
	y = 0
	L = w
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(uint32(L-y)>>1) + y
	if uint32(w) <= uint32(k) {
		goto R
	}
	z = *(*int32)(unsafe.Add(a, uint32(bp+k<<2)))
	if z != x {
		goto V
	}
	ap = 12
	m.StepsLeft = b - 1
	Fn7090(m, e+ap, h+104, k, h+84)
	a = m.M
	b = m.StepsLeft
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if uint32(ap) < uint32(aq) {
		goto d
	}
	if int32(1)<<(uint(aq)%32)&4246 != 0 {
		A = s
		goto e
	}
	goto d
P:
	bj = *(*int32)(unsafe.Add(a, uint32(ao)))
	u = 0
	I = t
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(uint32(I-u)>>1) + u
	if uint32(t) <= uint32(o) {
		goto S
	}
	h = *(*int32)(unsafe.Add(a, uint32(bj+o<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bk = base.B2i32(uint32(j) < uint32(v))
	if bk == 0 {
		goto X
	}
Y:
	if uint32(j) < uint32(v) {
		goto Z
	}
	J = I
aa:
	if uint32(j) < uint32(v) {
		goto ab
	}
	K = o + 1
ac:
	if J != K {
		u = K
		I = J
		goto W
	}
	goto Q
X:
	bl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(j) < uint32(v+bl) {
		goto T
	}
	goto Y
Z:
	J = o
	goto aa
ab:
	K = u
	goto ac
V:
	bq = base.B2i32(uint32(x) < uint32(z))
	if uint32(x) < uint32(z) {
		goto ad
	}
	N = L
ae:
	if uint32(x) < uint32(z) {
		goto af
	}
	O = k + 1
ag:
	if N != O {
		y = O
		L = N
		goto U
	}
	goto d
ad:
	N = k
	goto ae
af:
	O = y
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if at == 3 {
		goto ah
	}
	R = Q & -4
	by = 0
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	if bz&1 == by {
		p = R
		goto c
	}
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	p = bA & -8
	goto c
K:
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	B = bC & -8
	goto L
M:
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	au = bE & -8
	goto N
m:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ba = bO
	goto H
n:
	C = az
	goto o
q:
	bS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(bS)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bT, d, bV)
	a = m.M
	b = m.StepsLeft
	goto a
r:
	aI = aG
	goto s
t:
	W = *(*int32)(unsafe.Add(a, uint32(aJ)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = W
	if W != 0 {
		goto ai
	}
aj:
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(aL)
	aM = aL
	goto u
ai:
	aK = 0
	m.StepsLeft = b - 1
	Fn1154(m, W, 8495374, aK, f+8, 31, aK)
	a = m.M
	b = m.StepsLeft
	goto aj
ak:
	aQ = 0
	m.StepsLeft = b - 1
	Fn10874(m, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aN = X + 32
	goto w
x:
	aO = *(*int32)(unsafe.Add(a, uint32(X)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(aO)+3444))
	if b6 == 0 {
		goto ak
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)+3440))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.StepsLeft = b - 1
	Fn3524(m, b8, U)
	a = m.M
	b = m.StepsLeft
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	aP = b9
	goto y
z:
	aT = int32(1) << (uint(aS) % 32)
	goto A
g:
	cg = base.B2i32(uint32(ad) < 2)
	a1 = cg & i
	if uint32(ad) < 2 {
		goto al
	}
	a2 = 1
	if (i^a2)&a2 != 0 {
		g = a1
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aa+a0<<3)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a3
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ch
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ci = *(*int32)(unsafe.Add(a, uint32(a3)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	H = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(H)+792))
	*(*int32)(unsafe.Add(a, uint32(H)+792)) = ck + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = H
	cl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cl
	a4 = 0
	m.StepsLeft = b - 1
	cm = Fn2461(m, l0, T, l2)
	a = m.M
	b = m.StepsLeft
	if cm == a4 {
		ag = a4
		goto h
	}
	a5 = c + 8
	a6 = q + 232
	m.StepsLeft = b - 1
	Fn2462(m, a5, a6, l2)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cs = *(*int64)(unsafe.Add(a, uint32(cn)+4048))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cs
	m.StepsLeft = b - 1
	Fn2463(m, a6, l2, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	af = Fn2464(m, q+264, a5, l2, l2, T)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		ag = af
		goto h
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = af
h:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ae
	if ae != 0 {
		goto am
	}
	a7 = 0
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = a7
	if ah != 0 {
		goto ao
	}
ap:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	g = ag
	goto b
B:
	ce = *(*int32)(unsafe.Add(a, uint32(aa+F<<3)))
	if ce == l1 {
		a0 = F
		ad = Z
		goto g
	}
	goto C
E:
	cf = *(*int32)(unsafe.Add(a, uint32(aa+G<<3)))
	if cf == l1 {
		a0 = G
		ad = ac
		goto g
	}
	goto F
al:
	g = a1
	goto b
am:
	co = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	a7 = co
	goto an
ao:
	cp = *(*int32)(unsafe.Add(a, uint32(ah)+792))
	*(*int32)(unsafe.Add(a, uint32(ah)+792)) = cp - 1
	goto ap
}
func Fn2567(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aR, q, R, o, f, aS, aT, aU, aV, S, T, aW, U, V, w int32
	var g, aX, aY, x, aZ, a0, a1, W, X, a2, y, a3, a4, a5, Y, r int32
	var a6, Z, z, aa, A, ab, B, ac, a7, ad, ae, af, ag, c, a8, h int32
	var a9, ba, bb, bc, bd, be, bf, ah, bg, bh, bi, bj, bk, C, bl, bm int32
	var ai, aj, d, e, ak, i, D, al, am, an, ao, ap, aq, ar, as, E int32
	var F, at, au, av, bn, aw, ax, ay, p, j, az, aA, aB, aC, G, aD int32
	var H, aE, I, aF, aG, aH, aI, J, aJ, aK, K, aL, L, N, aM, bo int32
	var aN, O, bp, aO, bq, br, l, s, bs, P, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, n, t, bC, Q, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var aP, bM, bN, u int32
	var aQ, k, bO int64
	_, _, _, _, _, _, _ = aS, aT, aU, a6, bg, bl, bN
	v = 2
	if 1073741824 < uint32(l1) {
		u = v
		goto d
	}
	aQ = base.I64_extend_i32_u(l1) * 12
	if base.I32_wrap_i64(int64(uint64(aQ)>>32)) != 0 {
		u = v
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = base.I32_wrap_i64(aQ)
	m.StepsLeft = b - 1
	o = Fn1061(m, R)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		u = v
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = 48
	aT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	aU = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f)+48)), base.Ui32(R)))
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	S = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if uint32(aV) < uint32(S) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(T)+968))
	if aW != 0 {
		goto b
	}
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	V = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if V == -1 {
		goto i
	}
	w = V
j:
	if uint32(U) < uint32(w) {
		goto b
	}
	g = T + 832
	aX = 5
	aY = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aY+172)))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+112))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+968))
	if a0 != 0 {
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+2349)) = uint16(W)
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2348)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(g)+2351)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(g)+2340)) = base.I64_extend_i32_u(U) | base.I64_extend_i32_u(w)<<32
	if a1 == X {
		goto k
	}
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2316)) = uint8(bi)
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+3196))))
	if bj != 99 {
		goto b
	}
l:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+3196)), uint32(aX))
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(bk)+68))
	bl = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(C)+1260)), base.Ui32(int32(2))))
	bm = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C)+1276)), uint32(bm))
	m.StepsLeft = b - 1
	Fn7353(m, C)
	a = m.M
	b = m.StepsLeft
b:
	if l1 == 0 {
		goto e
	}
	ai = l1 & 7
	aj = o + l1<<2
	if uint32(l1) < 8 {
		goto m
	}
	d = o
	e = aj
	ak = l1 & 2147483640
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	k = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(d+4))) = i
	D = 8
	*(*int64)(unsafe.Add(a, uint32(e+D))) = k
	*(*int32)(unsafe.Add(a, uint32(d+D))) = i
	al = 16
	*(*int64)(unsafe.Add(a, uint32(e+al))) = k
	*(*int32)(unsafe.Add(a, uint32(d+12))) = i
	am = 24
	*(*int64)(unsafe.Add(a, uint32(e+am))) = k
	*(*int32)(unsafe.Add(a, uint32(d+al))) = i
	an = 32
	*(*int64)(unsafe.Add(a, uint32(e+an))) = k
	*(*int32)(unsafe.Add(a, uint32(d+20))) = i
	*(*int64)(unsafe.Add(a, uint32(e+40))) = k
	*(*int32)(unsafe.Add(a, uint32(d+am))) = i
	*(*int64)(unsafe.Add(a, uint32(e+48))) = k
	*(*int32)(unsafe.Add(a, uint32(d+28))) = i
	*(*int64)(unsafe.Add(a, uint32(e+56))) = k
	ao = d + an
	ap = e - -64
	aq = ak - D
	if aq != 0 {
		d = ao
		e = ap
		ak = aq
		goto n
	}
	if ai == 0 {
		goto e
	}
	ar = ao
	as = ap
o:
	E = ar
	F = as
	at = ai
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = 0
	au = at - 1
	if au != 0 {
		E = E + 4
		F = F + 8
		at = au
		goto p
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	if uint32(l1) < 2 {
		goto q
	}
	av = base.I32_clz(l1 - 1)
r:
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(av) | bO&-256 + 256
	if q != 0 {
		goto s
	}
t:
	u = 1
d:
	m.StepsLeft = b
	return u
i:
	w = S
	goto j
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(a2)+68))
	if y != x {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+112))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+968))
	if a4&-2 == 2 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+112))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(a5)+3668)) = uint8(Y)
	r = *(*int32)(unsafe.Add(a, uint32(y)+112))
	a6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(r)+4020)), base.Ui32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+944))
	if Z == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)+940))
	aa = Z << 2
	A = aa - 4
	ab = 28
	if A&ab != ab {
		goto u
	}
	ag = z
v:
	if uint32(A) < 28 {
		goto g
	}
	c = ag
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(a8)+2316)) = uint8(h)
	a9 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*uint8)(unsafe.Add(a, uint32(a9)+2316)) = uint8(h)
	ba = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*uint8)(unsafe.Add(a, uint32(ba)+2316)) = uint8(h)
	bb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*uint8)(unsafe.Add(a, uint32(bb)+2316)) = uint8(h)
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*uint8)(unsafe.Add(a, uint32(bc)+2316)) = uint8(h)
	bd = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*uint8)(unsafe.Add(a, uint32(bd)+2316)) = uint8(h)
	be = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*uint8)(unsafe.Add(a, uint32(be)+2316)) = uint8(h)
	bf = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*uint8)(unsafe.Add(a, uint32(bf)+2316)) = uint8(h)
	ah = c + 32
	if ah != z+aa {
		c = ah
		goto w
	}
g:
	bg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r)+4020)), base.Ui32(int32(1))))
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+3196))))
	if bh == 99 {
		goto l
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
u:
	B = z
	ac = 0 - (int32(uint32(A)>>2)+1)&7
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(a7)+2316)) = uint8(ad)
	ae = B + 4
	af = ac + ad
	if af != 0 {
		B = ae
		ac = af
		goto x
	}
	ag = ae
	goto v
m:
	ar = o
	as = aj
	goto o
q:
	av = 32
	goto r
s:
	bn = m.G1
	aw = bn + 172
	ax = 32 - aR
	ay = int32(1) << (uint(ax) % 32)
	p = q
	j = q + ay<<2
	az = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(aA) < 2 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aC = 32 - aB
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = aA & -2
	H = int32(uint32(aD) >> (uint(aB) % 32))
	aE = 2
	I = G + H<<(uint(aE)%32)
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(aF) < uint32(aE) {
		goto z
	}
	aH = -1
	aI = I
	J = 1
	aJ = H
	aK = aF
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK | K
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = (J + aJ) & int32(int64(aH<<(uint(aC)%32))^int64(aH))
	N = aL + L<<2
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(K) < uint32(aM) {
		aI = N
		J = J + K
		aJ = L
		aK = aM
		goto A
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aN = N
	O = aL + int32(1)<<(uint(32-bo)%32)<<2 + L<<3
B:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aD
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	*(*int32)(unsafe.Add(a, uint32(O))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(br) < 2 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if l == 0 {
		goto c
	}
	s = l & -1048576
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	if bs != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+32))
	bt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+8))))
	if bt == 0 {
		goto c
	}
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(bu)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if bv == 1 {
		goto C
	}
D:
	bz = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bz, l, bB)
	a = m.M
	b = m.StepsLeft
c:
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	if n == 0 {
		goto a
	}
	t = n & -1048576
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if bC != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)+32))
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+8))))
	if bD == 0 {
		goto a
	}
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(bE)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if bF == 1 {
		goto E
	}
h:
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bJ, n, bL)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	aP = az + 1
	if aP != ay {
		p = p + 4
		j = j + 8
		az = aP
		goto y
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	bN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bM)+48)), base.Ui32(int32(12)<<(uint(ax)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto t
z:
	if G != 0 {
		goto F
	}
	aG = 0
G:
	aN = I
	O = G + aG<<2 + H<<3
	goto B
F:
	aG = int32(1) << (uint(aC) % 32)
	goto G
C:
	bw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+68))
	by = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bx != by {
		goto c
	}
	goto D
E:
	bG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+68))
	bI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bH != bI {
		goto a
	}
	goto h
	goto h
}
func Fn3015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, i, B, C, f, r, j, D, E, k, l, d, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, s int32
	var n, g, Y, t, Z, aa, ab, ac, ad, o, ae, af, ag, ah, ai, aj int32
	var u, ak, al, h, am, an, ao, v, ap, aq, w, ar, x, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, y, aF, z, A, aG, c int32
	var p, aH int32
	q = m.G0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if i == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+104))
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = C + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(f)+92))
	j = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if j == 0 {
		k = r
		l = f
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+104))
	E = *(*int32)(unsafe.Add(a, uint32(j)+108))
	if uint32(E) <= uint32(D) {
		A = f
		goto d
	}
	k = r
	l = f
c:
	if uint32(q) <= uint32(k) {
		A = l
		goto d
	}
	d = l1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	switch F - 1000 {
	case 0, 164:
		goto i
	case 1, 24, 42, 43, 44, 45, 73:
		goto j
	case 2:
		goto k
	case 3, 23, 25, 27, 122, 123, 124, 128, 130:
		goto l
	case 4, 49:
		goto m
	case 5, 51:
		goto n
	case 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 28, 29, 30, 33, 39, 52, 53, 54, 55, 56, 57, 58, 61, 62, 63, 64, 65, 66, 67, 71, 72, 74, 75, 76, 78, 79, 86, 87, 88, 96, 97, 99, 110, 111, 113, 114, 115, 116, 120, 121, 125, 126, 127, 129, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163:
		goto o
	case 13, 40, 80, 81, 82, 83, 84, 85, 89, 90, 91, 92, 93, 94, 95, 100, 101, 102, 103, 104, 105, 106, 108, 109:
		goto p
	case 26:
		goto q
	case 31, 32, 36, 38:
		goto r
	case 34:
		goto s
	case 35:
		goto t
	case 37:
		goto u
	case 41:
		goto v
	case 46:
		goto w
	case 47:
		goto x
	case 48:
		goto y
	case 50:
		goto z
	case 59, 60:
		goto A
	case 68:
		goto B
	case 69:
		goto C
	case 70:
		goto D
	case 77:
		goto E
	case 98:
		goto F
	case 107:
		goto G
	case 112:
		goto H
	case 117, 118, 119:
		goto I
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8587730
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if p != 0 {
		goto J
	}
K:
	m.G0 = q
	m.StepsLeft = b
	return c
b:
	c = 0
	goto a
d:
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+72)) = uint8(aG)
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)+92))
	k = B
	l = e
	goto c
i:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604618
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8590154
	base.Wasm_trap_unreachable()
	for {
	}
o:
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(z)
	c = z
	goto a
u:
	y = 1
	aF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(base.B2i32(uint32(y) < uint32(aF)))
	c = y
	goto a
E:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	aE = Fn3015(m, l0, aD, l2)
	a = m.M
	b = m.StepsLeft
	c = aE
	goto a
q:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aC = Fn3015(m, l0, aB, l2)
	a = m.M
	b = m.StepsLeft
	c = aC
	goto a
z:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	ax = Fn3015(m, l0, aw, l2)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ay != 0 {
		goto L
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	aA = Fn3015(m, l0, az, l2)
	a = m.M
	b = m.StepsLeft
	c = aA
	goto a
D:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if x == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	as = Fn3015(m, l0, x, l2)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if at == 0 {
		goto e
	}
	c = 1
	goto a
C:
	h = 0
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	an = Fn3015(m, l0, am, l2)
	a = m.M
	b = m.StepsLeft
	if an == h {
		c = h
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ao != 0 {
		goto M
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if v == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ap = Fn3015(m, l0, v, l2)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		c = h
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aq == 0 {
		goto f
	}
	c = 1
	goto a
y:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(al)
	c = 1
	goto a
x:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ak)
	c = 1
	goto a
m:
	o = 0
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	af = Fn3015(m, l0, ae, l2)
	a = m.M
	b = m.StepsLeft
	if af == o {
		c = o
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ag != 0 {
		goto N
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	ai = Fn3015(m, l0, ah, l2)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		c = o
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aj != 0 {
		goto O
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if u != 0 {
		d = u
		goto h
	}
	c = 1
	goto a
n:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	aa = Fn3015(m, l0, Z, l2)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ab != 0 {
		goto P
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	ad = Fn3015(m, l0, ac, l2)
	a = m.M
	b = m.StepsLeft
	c = ad
	goto a
A:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8586509
	base.Wasm_trap_unreachable()
	for {
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s == 0 {
		goto Q
	}
	n = s
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	g = Fn3015(m, l0, n, l2)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		c = g
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if Y != 0 {
		c = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if t != 0 {
		n = t
		goto R
	}
	c = g
	goto a
k:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	X = Fn3015(m, l0, W, l2)
	a = m.M
	b = m.StepsLeft
	c = X
	goto a
B:
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	V = Fn3015(m, l0, U, l2)
	a = m.M
	b = m.StepsLeft
	c = V
	goto a
F:
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	T = Fn3015(m, l0, S, l2)
	a = m.M
	b = m.StepsLeft
	c = T
	goto a
I:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	R = Fn3015(m, l0, Q, l2)
	a = m.M
	b = m.StepsLeft
	c = R
	goto a
H:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(P)
	c = 1
	goto a
G:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(O)
	c = 1
	goto a
w:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+32)))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(base.B2i32(N == 3))
	c = 1
	goto a
t:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(K)
	c = 1
	goto a
s:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(J)
	c = 1
	goto a
v:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(I)
	c = 1
	goto a
r:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(H)
	c = 1
	goto a
j:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(G)
	c = 1
	goto a
Q:
	c = 1
	goto a
P:
	c = 1
	goto a
N:
	c = 1
	goto a
O:
	c = 1
	goto a
M:
	c = 1
	goto a
f:
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if w != 0 {
		goto S
	}
T:
	c = 1
	goto a
S:
	m.StepsLeft = b - 1
	ar = Fn3015(m, l0, w, l2)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		c = h
		goto a
	}
	goto T
e:
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	av = Fn3015(m, l0, au, l2)
	a = m.M
	b = m.StepsLeft
	c = av
	goto a
L:
	c = 1
	goto a
J:
	aH = *(*int32)(unsafe.Add(a, uint32(p)+104))
	*(*int32)(unsafe.Add(a, uint32(p)+104)) = aH - 1
	goto K
}
func Fn3164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, g, b7, d, aE, aF, aG, p, aH, G, aI, aJ, aK, aL, aM, b8 int32
	var aN, aO, aP, aQ, H, aR, I, aS, b9, aT, aU, J, aV, ca, cb, K int32
	var aW, cc, aX, aY, cd, L, q, aZ, N, a0, a1, a2, a3, a4, ce, a5 int32
	var a6, a7, a8, O, a9, P, ba, cf, bb, bc, Q, bd, cg, ch, ci, cj int32
	var be, R, bf, bg, bh, i, bi, z, ck, S, bj, bk, cl, j, k, T int32
	var e, U, l, n, cm, cn, r, bl, bm, bn, V, W, X, Y, Z, aa int32
	var co, bo, bp, ab, bq, ac, br, bs, ad, ae, af, bt, cp, ag, bu, ah int32
	var bv, ai, bw, bx, by, s, t, u, bz, bA, v, bB, cq, cr, bC, bD int32
	var cs, ct, cu, cv, cw, cx, bE, cy, bF, cz, bG, cA, cB, A, cC, c int32
	var aj, ak, cD, f, h, cE, B, bH, C, bI, al, bJ, am, bK, bL, an int32
	var cF, cG, bM, ao, bN, ap, aq, bO, bP, cH, o, ar, as, at, au, bQ int32
	var bR, av, cI, bS, bT, bU, bV, w, cJ, cK, bW, bX, bY, cL, bZ, b0 int32
	var aw, ax, b1, cM, b2, ay, az, aA, b3, cN, cO, cP, cQ, cR, aB, cS int32
	var b4, x int32
	var b5, b6, cT, cU, cV, aC, aD, cW, cX, D, E, cY, F int64
	y = m.G0
	g = y + -64
	m.G0 = g
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if b7 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g - -64
	m.StepsLeft = b
	return x
j:
	c = y + -52
	aj = 536870925
	ak = 0
	cD = m.G0
	f = cD - 16
	h = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+392)))
	if cE != 0 {
		goto v
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	bU = bT << 4
	if bT != 0 {
		goto w
	}
x:
	cL = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(cL)
	bZ = bU + h + 8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bZ
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
k:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	if cN == 1 {
		goto y
	}
	cP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if cP == 0 {
		goto l
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1 < uint32(cR) {
		goto e
	}
l:
	aB = 0
	m.StepsLeft = b - 1
	cS = Fn2726(m, T, l0, y+-52, 536870925, 3, -1, aB)
	a = m.M
	b = m.StepsLeft
	if cS == aB {
		x = aB
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b4 | 33554432
	if j == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b4 | 100663296
e:
	x = 1
	goto c
f:
	if k == 0 {
		x = 1
		goto c
	}
	goto j
z:
	cB = m.G0
	A = cB - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(A))) = S
	m.StepsLeft = b - 1
	cC = Fn10873(m, 8584077, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = cC
	base.Wasm_trap_unreachable()
	for {
	}
a:
	T = l0 + 60
	e = y + -24
	U = 536870925
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+392)))
	if cm != 0 {
		goto A
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if bA != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(e))) = b5
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(cs)
m:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(g)+60)))
	if ct == 1 {
		goto D
	}
	cv = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if cv == 0 {
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)+52))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if uint32(cx) < 2 {
		goto f
	}
E:
	bE = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if bE != 0 {
		goto F
	}
	bF = cy
G:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+12)))
	if cz != 3 {
		goto f
	}
	if T != aE {
		goto j
	}
	bG = 1
	if j == 0 {
		x = bG
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cA | 67108864
	x = bG
	goto c
n:
	if aG == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	N = int32(base.Ui32(int32(684797540)) >> (uint(aZ) % 32))
	a0 = *(*int32)(unsafe.Add(a, uint32(q+N<<2)))
	if a0 == 0 {
		goto d
	}
	a1 = 32 - aZ
	if q != 0 {
		goto H
	}
	a2 = 0
I:
	a3 = q + a2<<2
	if a0&-2 == 684797540 {
		goto J
	}
K:
	a5 = -1
	a6 = int32(int64(a5<<(uint(a1)%32)) ^ int64(a5))
	a7 = a6 & (N + 1)
	a8 = *(*int32)(unsafe.Add(a, uint32(q+a7<<2)))
	if a8 == 0 {
		goto d
	}
	O = 2
	a9 = a8
	P = a7
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a9&-2 == 684797540 {
		goto M
	}
N:
	bb = (O + P) & a6
	bc = *(*int32)(unsafe.Add(a, uint32(q+bb<<2)))
	if bc != 0 {
		O = O + 1
		a9 = bc
		P = bb
		goto L
	}
d:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = be
	bf = base.B2i32(be&4096 == 0)
O:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+33)))
	bh = base.B2i32(bg&512 == 0) | int32(uint32(R&4096)>>12)
	i = L | bh
	if bf|L != 0 {
		goto P
	}
	if bh != 0 {
		goto Q
	}
	bi = R | 1073741824
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bi
	z = 0
	if bg&256 == z {
		j = z
		k = i
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+89)))
	if ck&2 == 0 {
		j = z
		k = i
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+100))
	if uint32(bk) <= uint32(S) {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(bj)+96))
	*(*int32)(unsafe.Add(a, uint32(cl+S*36))) = bi
	j = z
	k = i
	goto a
b:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	L = int32(uint32(cd&16) >> 4)
	goto n
u:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if l2 != 0 {
		goto R
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aG == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	G = int32(base.Ui32(int32(684797540)) >> (uint(aH) % 32))
	aI = *(*int32)(unsafe.Add(a, uint32(p+G<<2)))
	if aI == 0 {
		goto b
	}
	aJ = 32 - aH
	if p != 0 {
		goto S
	}
	aK = 0
T:
	aL = p + aK<<2
	if aI&-2 == 684797540 {
		goto U
	}
V:
	aN = -1
	aO = int32(int64(aN<<(uint(aJ)%32)) ^ int64(aN))
	aP = aO & (G + 1)
	aQ = *(*int32)(unsafe.Add(a, uint32(p+aP<<2)))
	if aQ == 0 {
		goto b
	}
	H = 2
	aR = aQ
	I = aP
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aR&-2 == 684797540 {
		goto X
	}
Y:
	aT = (H + I) & aO
	aU = *(*int32)(unsafe.Add(a, uint32(p+aT<<2)))
	if aU != 0 {
		H = H + 1
		aR = aU
		I = aT
		goto W
	}
	goto b
R:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = int32(uint32(aF&67108864) >> 26)
	k = int32(uint32(aF&33554432) >> 25)
	goto a
S:
	aK = int32(1) << (uint(aJ) % 32)
	goto T
o:
	aV = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if aV == 0 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	K = ca
	aW = aV << 3
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(cc) <= uint32(cb) {
		goto aa
	}
	L = 1
	goto n
U:
	aM = aL + G*84
	b8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if b8 == 536870925 {
		J = aM
		goto o
	}
	goto V
X:
	aS = aL + I*84
	b9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if b9 == 536870925 {
		J = aS
		goto o
	}
	goto Y
aa:
	aX = 8
	aY = aW - aX
	if aY != 0 {
		K = K + aX
		aW = aY
		goto Z
	}
	goto b
H:
	a2 = int32(1) << (uint(a1) % 32)
	goto I
p:
	bd = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bd == 0 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+bd<<3-8)))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if uint32(ch) < uint32(ci) {
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = cj
	bf = 0
	goto O
J:
	a4 = a3 + N*84
	ce = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ce == 536870925 {
		Q = a4
		goto p
	}
	goto K
M:
	ba = a3 + P*84
	cf = *(*int32)(unsafe.Add(a, uint32(ba)))
	if cf == 536870925 {
		Q = ba
		goto p
	}
	goto N
P:
	j = i
	k = i
	goto a
Q:
	j = i
	k = i
	goto a
A:
	cn = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cn == 0 {
		s = l
		t = l
		u = l
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bm = 32 - bl
	if r != 0 {
		goto ab
	}
	bn = 0
ac:
	V = r + bn<<2
	W = 684797540
	X = int32(uint32(W) >> (uint(bl) % 32))
	Y = V + X<<4
	Z = r + X<<2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == 0 {
		s = Y
		t = Z
		u = l
		goto g
	}
	if W == aa&-2 {
		goto ad
	}
ae:
	bo = -1
	bp = int32(int64(bo<<(uint(bm)%32)) ^ int64(bo))
	ab = bp & (X + 1)
	bq = V + ab<<4
	ac = r + ab<<2
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if br == 0 {
		s = bq
		t = ac
		u = l
		goto g
	}
	bs = ab
	ad = bq
	ae = 2
	af = br
	bt = ac
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == af&-2 {
		goto ag
	}
ah:
	ag = (bs + ae) & bp
	bu = V + ag<<4
	ah = r + ag<<2
	bv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bv != 0 {
		bs = ag
		ad = bu
		ae = ae + 1
		af = bv
		bt = ah
		goto af
	}
	s = bu
	t = ah
	u = l
g:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	goto m
ab:
	bn = int32(1) << (uint(bm) % 32)
	goto ac
q:
	if 1 < uint32(bw) {
		goto ai
	}
	by = 0
aj:
	s = ai
	t = bx
	u = by
	goto g
ad:
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if U == co {
		ai = Y
		bw = aa
		bx = Z
		goto q
	}
	goto ae
ag:
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if U == cp {
		ai = ad
		bw = af
		bx = bt
		goto q
	}
	goto ah
ai:
	by = ai
	goto aj
B:
	v = n + 8
	bB = bA << 4
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(v)))
	if cq == U {
		goto al
	}
	bC = 16
	bD = bB - bC
	if bD != 0 {
		v = v + bC
		bB = bD
		goto ak
	}
	goto C
al:
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(cr)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto m
D:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if cu != 0 {
		goto E
	}
	goto f
F:
	bF = bE
	goto G
h:
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(b3)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	goto k
i:
	aw = base.I32_wrap_i64(int64(uint64(F) >> 32))
	ax = base.I32_wrap_i64(F)
	if ax == 0 {
		goto am
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1 < uint32(cM) {
		goto an
	}
	b2 = 0
ao:
	ay = ax
	az = aw
	aA = b2
	goto h
v:
	B = 684797540
	bH = 0
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if C == bH {
		ay = ak
		az = ak
		aA = bH
		goto h
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(h)))
	bI = base.I32_wrap_i64(b6) & 255
	al = int32(uint32(B) >> (uint(bI) % 32))
	bJ = 2
	am = C + al<<(uint(bJ)%32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = am
	bK = 32 - bI
	bL = C + int32(1)<<(uint(bK)%32)<<(uint(bJ)%32) + al<<4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bL
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an == 0 {
		goto ap
	}
	if an&-2 != B {
		goto r
	}
	cF = *(*int32)(unsafe.Add(a, uint32(bL)))
	if aj != cF {
		goto r
	}
	cU = *(*int64)(unsafe.Add(a, uint32(f)+8))
	F = cU
	goto i
ap:
	cT = *(*int64)(unsafe.Add(a, uint32(f)+8))
	F = cT
	goto i
r:
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cG)
	bM = -1
	cV = *(*int64)(unsafe.Add(a, uint32(f)))
	ao = C
	bN = al
	ap = 1
	aq = an
	bO = am
	bP = ak
	aC = b6
	aD = cV
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bP != 0 {
		o = ao
		ar = f
		D = aC
		E = aD
		as = 1
		goto s
	}
	if aq == 1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = aq | 1
	cX = *(*int64)(unsafe.Add(a, uint32(h)))
	cH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	o = cH
	ar = f + 8
	D = cX
	E = aD
	as = 0
s:
	at = (bN + ap) & int32(int64(bM<<(uint(bK)%32))^int64(bM))
	au = o + at<<2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = au
	if o != 0 {
		goto as
	}
	bQ = 0
at:
	bR = o + bQ<<2 + at<<4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bR
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av != 0 {
		goto au
	}
	bS = ar
av:
	*(*int64)(unsafe.Add(a, uint32(f))) = E
	cY = *(*int64)(unsafe.Add(a, uint32(bS)))
	F = cY
	goto i
ar:
	cW = *(*int64)(unsafe.Add(a, uint32(f)+8))
	o = ao
	ar = f
	D = aC
	E = cW
	as = 1
	goto s
as:
	bQ = int32(1) << (uint(32-base.I32_wrap_i64(D)&255) % 32)
	goto at
t:
	ao = o
	bN = at
	ap = ap + 1
	aq = av
	bO = au
	bP = as
	aC = D
	aD = E
	goto aq
au:
	if av&-2 != B {
		goto t
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bR)))
	if aj != cI {
		goto t
	}
	bS = f + 8
	goto av
w:
	bV = bU
	w = h + 8
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if cJ == aj {
		goto ax
	}
	bX = 16
	bY = bV - bX
	if bY != 0 {
		bV = bY
		w = w + bX
		goto aw
	}
	goto x
ax:
	cK = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(cK)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bW
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	goto k
am:
	b1 = 0
	ay = b1
	az = aw
	aA = b1
	goto h
an:
	b2 = ax
	goto ao
y:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+37)))
	if cO == 0 {
		goto l
	}
	goto e
	goto e
}
func Fn3175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, c, V, u, v, W, X, Y, Z, d, w, aa, x, ab, y, ac int32
	var ad, ae, j, aG, z, e, af, f, aH, k, ag, A, aI, aJ, ah, ai int32
	var l, aj, B, aK, aL, ak, al, n, am, an, ao, ap, C, D, aq, ar int32
	var E, F, G, H, I, aM, as, at, au, aN, aO, aP, aQ, av, aw, aR int32
	var ax, J, ay, aS, az, aT, aU, aV, o, aW, K, aX, aY, p, q, aZ int32
	var a0, r, L, N, O, a1, a2, P, a3, g, Q, R, a4, aA, aB, S int32
	var T, aC, a5, aD, a6, a7, h, a8, s, a9 int32
	var ba, aE, bb, bc, U, bd, t, be, i int64
	aF = m.G0
	c = aF - 48
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = l2 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25397004
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	W = 1
	X = u + V<<(uint(W)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X
	Y = -2
	Z = v * -1640531527
	if uint32(Z) <= uint32(W) {
		goto j
	}
	d = Z & Y
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto l
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	x = int32(uint32(d) >> (uint(aa) % 32))
	ab = 2
	y = w + x<<(uint(ab)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	ac = 32 - aa
	ad = w + int32(1)<<(uint(ac)%32)<<(uint(ab)%32) + x<<3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	if ae == 0 {
		goto m
	}
	if ae&-2 != d {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(ad)))
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if aG != v {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(c)+32))
	z = base.I32_wrap_i64(int64(uint64(aE) >> 32))
	e = base.I32_wrap_i64(aE)
	af = j + 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aH&1 != 0 {
		goto n
	}
	if f == 0 {
		n = e
		goto c
	}
	l = e
	aj = f
	B = af
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) <= uint32(l) {
		goto a
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aK != aL {
		goto a
	}
	ak = 1
	al = aj - ak
	if al != 0 {
		l = l + 2
		aj = al
		B = B + ak
		goto o
	}
	n = e + f<<1
c:
	if uint32(n) < uint32(z) {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(c)+40))
	i = bb
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	aw = base.I32_wrap_i64(i)
	if aw == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(i)>>32)))))
	if uint32(aR) < 2 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	J = ax & 268435455
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(J) < uint32(ay) {
		goto p
	}
	aV = m.G0
	o = aV - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	m.StepsLeft = b - 1
	aW = Fn10873(m, 8584077, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = aW
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d = Y
	goto k
q:
	a8 = m.G0
	s = a8 - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(s))) = T
	m.StepsLeft = b - 1
	a9 = Fn10873(m, 8584077, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = a9
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return h
d:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 1073741823 <= uint32(K) {
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = K<<1 + 12
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if uint32(aZ) < uint32(p) {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	N = (0-L)&7 + L
	O = N + p
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(a1) < uint32(O))|base.B2i32(uint32(O) < uint32(L)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	if N != 0 {
		g = N
		goto g
	}
f:
	m.StepsLeft = b - 1
	a2 = Fn2611(m, q, p)
	a = m.M
	b = m.StepsLeft
	P = a2
t:
	if P != 0 {
		g = P
		goto g
	}
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(a3)
	h = 0
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	goto d
m:
	ba = *(*int64)(unsafe.Add(a, uint32(c)+40))
	i = ba
	goto e
a:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(am)
	an = -1
	bc = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ao = am
	ap = x
	C = 1
	D = y
	U = bc
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = c + 8
	if ao != 0 {
		E = aq
		t = U
		F = 1
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	if ar == 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ar | 1
	E = c + 40
	t = U
	F = 0
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = (ap + C) & int32(int64(an<<(uint(ac)%32))^int64(an))
	I = G + H<<2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = I
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if G != 0 {
		goto w
	}
	as = 0
x:
	at = G + as<<2 + H<<3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = at
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if au != 0 {
		goto y
	}
	av = E
z:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	be = *(*int64)(unsafe.Add(a, uint32(av)))
	i = be
	goto e
n:
	if f == 0 {
		n = e
		goto c
	}
	k = e
	ag = f
	A = af
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) <= uint32(k) {
		goto a
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if aI != aJ {
		goto a
	}
	ah = 2
	ai = ag - 1
	if ai != 0 {
		k = k + ah
		ag = ai
		A = A + ah
		goto A
	}
	n = e + f<<1
	goto c
v:
	bd = *(*int64)(unsafe.Add(a, uint32(c)+40))
	E = aq
	t = bd
	F = 1
	goto h
w:
	as = int32(1) << (uint(32-aM) % 32)
	goto x
i:
	ao = F
	ap = H
	C = C + 1
	D = I
	U = t
	goto u
y:
	if au&-2 != d {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(at)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.StepsLeft = b - 1
	aQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c+24, aN)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		goto i
	}
	av = c + 40
	goto z
p:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	az = *(*int32)(unsafe.Add(a, uint32(aS+J<<2)))
	aT = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = aT | aU
	h = ax
	goto b
r:
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+74)) = uint8(aX)
	h = 0
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if V != 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	S = Fn3172(m, l0, l1, c+8, g)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto D
	}
	T = S & 268435455
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(aC) <= uint32(T) {
		goto q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(a5+T<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = a6 | a7
	h = S
	goto b
s:
	m.StepsLeft = b - 1
	a0 = Fn2612(m, q, p)
	a = m.M
	b = m.StepsLeft
	P = a0
	goto t
B:
	Q = g + 12
	R = u
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(a4)
	aA = 2
	aB = R + aA
	if uint32(aB) < uint32(X) {
		Q = Q + aA
		R = aB
		goto E
	}
	goto C
D:
	h = 0
	goto b
}
func Fn3362(m *base.Module, l0 int32) int32 {
	var a int32
	if l0 <= 537002839 {
		goto c
	}
	switch l0 - 537003151 {
	case 0:
		goto d
	case 1, 2, 3, 4, 5, 6, 7:
		goto a
	case 8:
		goto e
	default:
	}
	if l0 == 537002840 {
		goto f
	}
	if l0 != 537003535 {
		goto a
	}
	return 25398120
g:
	return 25398056
b:
	return a
a:
	a = 0
	goto b
h:
	if l0 == 537002652 {
		goto g
	}
	goto a
i:
	return 25398160
j:
	return 25398152
k:
	return 25398144
l:
	return 25398136
m:
	return 25398128
n:
	return 25398112
o:
	return 25398104
p:
	return 25398096
q:
	return 25398088
r:
	return 25398080
s:
	return 25398072
t:
	return 25398064
u:
	return 25398048
v:
	return 25398040
w:
	return 25398032
x:
	return 25398024
y:
	return 25398016
z:
	return 25398008
A:
	return 25398000
B:
	return 25397992
C:
	return 25397984
D:
	return 25397976
E:
	return 25397968
F:
	return 25397960
G:
	return 25397952
H:
	return 25397944
I:
	return 25397936
J:
	return 25397928
K:
	return 25397920
L:
	return 25397912
M:
	return 25397904
N:
	return 25397896
O:
	return 25397888
P:
	return 25397880
Q:
	return 25397872
R:
	return 25397864
S:
	return 25397856
e:
	return 25397848
d:
	return 25397840
T:
	return 25397832
U:
	return 25397824
V:
	return 25397816
W:
	return 25397808
f:
	return 25397800
X:
	return 25397792
Y:
	return 25397784
Z:
	return 25397776
aa:
	return 25397768
ab:
	return 25397760
ac:
	return 25397752
ad:
	return 25397744
ae:
	return 25397736
af:
	return 25397728
ag:
	return 25397720
c:
	switch l0 - 536870934 {
	case 0:
		goto t
	case 1, 2, 3, 5, 6, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 54, 55, 56, 59, 60, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 90, 91, 92, 93, 94, 95, 96, 97, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 113, 115, 116, 117, 119, 120, 121, 122, 123, 124, 125, 126, 127, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 167, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 187, 188, 189, 190, 191, 192, 193, 194, 195, 196, 198, 200, 201, 202, 203, 204, 205, 206, 207, 208, 209, 210, 211, 212, 213, 214, 215, 216, 217, 218, 219, 220, 221, 222, 223, 224, 225, 226, 227, 228, 229, 231, 232, 233, 234, 235, 236, 237, 238, 239, 240, 241, 242, 243, 244, 245, 246, 247, 248, 249, 250, 251, 253, 254, 255, 256, 257, 258, 259, 260, 261, 262, 263, 264, 265, 266, 267, 268, 269, 270, 271, 272, 273, 274, 275, 276, 277, 278, 279, 280, 281, 282, 283, 284, 285, 286, 287, 289, 290, 291, 292, 293, 294, 295, 296, 297, 298, 299, 300, 301, 302, 304, 305, 306, 307, 308, 309, 310, 311, 312, 313, 314, 315, 316, 317, 318, 319, 320, 321, 322, 323, 324, 325, 326, 327, 328, 329, 330, 331, 333, 334, 335, 336, 337, 338, 339, 340, 341, 342, 343, 345, 347, 348, 349, 351, 352, 353, 354, 355, 356, 357, 358, 359, 360, 361, 362, 363, 364, 365, 366, 367, 368, 369, 370, 371, 372, 373, 375, 376, 377, 378, 379, 380, 381, 382, 383, 384, 385, 386, 388, 389, 390, 391, 392, 393, 394, 395, 396, 397, 398, 399, 400, 402, 403, 404, 405, 406, 407, 409, 410, 411, 412, 413, 414, 416, 419, 420, 421, 424, 425, 426, 427, 428, 429, 430, 431, 432, 433, 434, 435, 436, 437, 438, 439, 440, 441, 442, 443, 444, 445, 446, 449, 450, 452, 453, 454, 455, 456, 457, 458, 459, 460, 461, 462, 463, 464, 465, 466, 467, 468, 469, 471, 472, 473, 474, 476, 478, 479, 480, 481, 482, 483, 484, 485, 486, 487, 488, 490, 492, 493, 494, 495, 496, 497, 498, 499, 500, 501, 503, 504, 505, 506, 507:
		goto a
	case 4:
		goto s
	case 7:
		goto ae
	case 18:
		goto ad
	case 20:
		goto ac
	case 23:
		goto D
	case 34:
		goto ab
	case 38:
		goto aa
	case 53:
		goto Z
	case 57:
		goto Y
	case 58:
		goto r
	case 61:
		goto X
	case 89:
		goto W
	case 98:
		goto A
	case 111:
		goto E
	case 112:
		goto C
	case 114:
		a = 25397712
		goto b
	case 118:
		goto V
	case 128:
		goto U
	case 136:
		goto q
	case 142:
		goto p
	case 185:
		goto z
	case 186:
		goto F
	case 197:
		goto S
	case 199:
		goto y
	case 230:
		goto o
	case 252:
		goto n
	case 288:
		goto R
	case 303:
		goto af
	case 332:
		goto x
	case 344:
		goto w
	case 346:
		goto v
	case 350:
		goto u
	case 374:
		goto Q
	case 387:
		goto m
	case 401:
		goto k
	case 408:
		goto l
	case 415:
		goto B
	case 417:
		goto P
	case 418:
		goto j
	case 422:
		goto O
	case 423:
		goto N
	case 447:
		goto ag
	case 448:
		goto M
	case 451:
		goto L
	case 470:
		goto K
	case 475:
		goto J
	case 477:
		goto I
	case 489:
		goto H
	case 491:
		goto G
	case 502:
		goto i
	case 508:
		goto T
	default:
		goto h
	}
}
func Fn3369(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, o, c, ab, a2, l, a3, E, ac, ad, a4, a5, a6, ae, a7, af int32
	var a8, F, a9, G, ag, ba, bb, bc, ah, bd, be, bf, H, bg, bh, r int32
	var bi, bj, ai, bk, bl, aj, k, ak, bm, bn, bo, bp, bq, al, br, bs int32
	var bt, bu, I, am, an, bv, ao, bw, bx, ap, by, bz, J, bA, K, d int32
	var bB, n, bC, L, aq, ar, bD, bE, bF, as, bG, at, bH, N, bI, O int32
	var au, bJ, bK, bL, av, bM, bN, bO, P, bP, bQ, s, bR, bS, aw, bT int32
	var e, Q, t, ax, u, ay, bU, bV, bW, bX, az, bY, bZ, aA, b0, b1 int32
	var b2, b3, f, R, v, aB, w, aC, b4, b5, b6, b7, aD, b8, b9, aE int32
	var ca, cb, S, x, y, aF, aG, cc, cd, z, aH, aI, T, A, aJ, aK int32
	var ce, aL, cf, aM, cg, ch, ci, cj, j, U, aN, ck, cl, cm, aO, cn int32
	var co, aP, cp, cq, i, cr, cs, V, aQ, ct, cu, cv, aR, cw, cx, cy int32
	var W, cz, B, g, C, aS, cA, cB, cC, cD, cE, aT, cF, cG, cH, cI int32
	var aU, cJ, cK, aV, cL, cM, X, cN, Y, h, cO, D, aW, cP, cQ, cR int32
	var cS, cT, aX, cU, cV, cW, cX, aY, cY, cZ, aZ, c0, c1, Z, c2, aa int32
	var p, a0, c3, c4, a1, c5, c6 int32
	_, _, _ = bv, cF, cU
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q|o == 0 {
		goto r
	}
	if 2 <= uint32(q) {
		goto s
	}
	if base.B2i32(o == 0)|base.B2i32(q != 1) != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+184))
	n = 0
	m.StepsLeft = b - 1
	bC = Fn3000(m, d, base.F64_convert_i32_u(n))
	a = m.M
	b = m.StepsLeft
	if bC == n {
		s = n
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aq = L + 1
	if aq < 0 {
		goto g
	}
	ar = d + 12
	bD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if L == bD {
		goto t
	}
	as = aq
u:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = as
	bG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(bG+L))) = uint8(at)
	bH = *(*int32)(unsafe.Add(a, uint32(d)+184))
	N = bH + at
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = N
	bI = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(bI) < uint32(N) {
		goto v
	}
w:
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	au = O + 1
	if au < 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if O == bJ {
		goto x
	}
	av = au
y:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = av
	bM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bN = 2
	*(*uint8)(unsafe.Add(a, uint32(bM+O))) = uint8(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(d)+184))
	P = bO + 1
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = P
	bP = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(bP) < uint32(P) {
		goto z
	}
A:
	m.StepsLeft = b - 1
	bQ = Fn2990(m, d, 153, o+28)
	a = m.M
	b = m.StepsLeft
	s = bQ
e:
	aw = s
B:
	if aw == 0 {
		p = n
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bT)+184)) = bB
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b2)+184)) = b3 + 3
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+20))
	v = *(*int32)(unsafe.Add(a, uint32(f)+176))
	if v == -1 {
		goto h
	}
	aB = v + 5
	if aB < v {
		goto d
	}
	if R != aB {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
C:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if S != 0 {
		goto D
	}
E:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cg != 0 {
		goto F
	}
	j = aM
G:
	U = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aN = U + 1
	if aN < 0 {
		a1 = j
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if U == ck {
		goto H
	}
	aO = aN
I:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aO
	cn = *(*int32)(unsafe.Add(a, uint32(j)+16))
	co = 176
	*(*uint8)(unsafe.Add(a, uint32(cn+U))) = uint8(co)
	aP = *(*int32)(unsafe.Add(a, uint32(j)+184))
	cp = *(*int32)(unsafe.Add(a, uint32(j)+180))
	if uint32(cp) < uint32(aP) {
		goto J
	}
K:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cq&-3 != 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+4)))
	if cs&64 != 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aQ = V + 1
	if aQ < 0 {
		a1 = i
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if V == ct {
		goto L
	}
	aR = aQ
M:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aR
	cw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cx = 163
	*(*uint8)(unsafe.Add(a, uint32(cw+V))) = uint8(cx)
	cy = *(*int32)(unsafe.Add(a, uint32(i)+184))
	W = cy + 1
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = W
	cz = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if uint32(cz) < uint32(W) {
		goto N
	}
O:
	B = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aS = C + 1
	if aS < B {
		goto P
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if C == cC {
		goto Q
	}
	aT = aS
R:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aT
	cF = 25496960
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if cG&1 != 0 {
		goto S
	}
T:
	cI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*uint8)(unsafe.Add(a, uint32(cI+C))) = uint8(B)
	aU = int32(*(*int8)(unsafe.Add(a, _consts[23])))
	if 0 <= aU {
		aV = aU
		goto U
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(cJ+C)+1)))
	aV = cK + 2
U:
	cL = int32(*(*int8)(unsafe.Add(a, _consts[24])))
	cM = *(*int32)(unsafe.Add(a, uint32(g)+184))
	X = cL + (cM - aV)
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = X
	cN = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(cN) < uint32(X) {
		goto V
	}
W:
	Y = 1
k:
	if Y == 0 {
		p = B
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = 164
	D = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aW = D + 1
	if aW < 0 {
		goto X
	}
	cR = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if D == cR {
		goto Y
	}
	aX = aW
Z:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aX
	cU = 25498272
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if cV&1 != 0 {
		goto aa
	}
ab:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*uint8)(unsafe.Add(a, uint32(cX+D))) = uint8(cO)
	aY = int32(*(*int8)(unsafe.Add(a, _consts[26])))
	if 0 <= aY {
		aZ = aY
		goto ac
	}
	cY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(cY+D)+1)))
	aZ = cZ + 2
ac:
	c0 = int32(*(*int8)(unsafe.Add(a, _consts[27])))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+184))
	Z = c0 + (c1 - aZ)
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = Z
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(c2) < uint32(Z) {
		goto ad
	}
ae:
	aa = 1
l:
	if aa == 0 {
		p = B
		goto c
	}
j:
	p = 1
c:
	m.StepsLeft = b
	return p
a:
	m.StepsLeft = b
	return 0
i:
	c5 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	c6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c5)+74)) = uint8(c6)
	goto a
m:
	c3 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	c4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c3)+74)) = uint8(c4)
	goto a
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	goto b
n:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	t = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if t == -1 {
		goto o
	}
	ax = t + 5
	if ax < t {
		goto d
	}
	if Q != ax {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t
	goto b
s:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = 0
	if base.B2i32(o == ab)|base.B2i32(q != 2) == ab {
		goto af
	}
	bl = 153
	aj = l0 + 24
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = k + 5
	if ak < 0 {
		goto ag
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(bo-k) <= 4 {
		goto ah
	}
	al = ak
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = al
	br = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if br&1 != 0 {
		goto aj
	}
ak:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(bt+k))) = uint8(bl)
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(aj)))
	if I != -1 {
		goto al
	}
	an = 0
am:
	*(*int32)(unsafe.Add(a, uint32(k+bu)+1)) = an
	*(*int32)(unsafe.Add(a, uint32(aj))) = k
	bv = 25498184
	ao = int32(*(*int8)(unsafe.Add(a, _consts[29])))
	if 0 <= ao {
		ap = ao
		goto an
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bw+k)+1)))
	ap = bx + 2
an:
	by = int32(*(*int8)(unsafe.Add(a, _consts[30])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+184))
	J = by + (bz - ap)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = J
	bA = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(bA) < uint32(J) {
		goto ao
	}
ap:
	K = 1
p:
	if K != 0 {
		goto n
	}
	goto a
af:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	l = 0
	m.StepsLeft = b - 1
	a3 = Fn3000(m, c, base.F64_convert_i32_u(l))
	a = m.M
	b = m.StepsLeft
	if a3 == l {
		r = l
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = E + 1
	if ac < 0 {
		goto q
	}
	ad = c + 12
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if E == a4 {
		goto aq
	}
	ae = ac
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(a7+E))) = uint8(af)
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	F = a8 + af
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = F
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(a9) < uint32(F) {
		goto as
	}
at:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = G + 1
	if ag < 0 {
		goto q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if G == ba {
		goto au
	}
	ah = ag
av:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah
	bd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	be = 2
	*(*uint8)(unsafe.Add(a, uint32(bd+G))) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(c)+184))
	H = bf + 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = H
	bg = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(bg) < uint32(H) {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	bh = Fn2990(m, c, 153, o+28)
	a = m.M
	b = m.StepsLeft
	r = bh
f:
	ai = r
ay:
	if ai == 0 {
		p = l
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bk)+184)) = a2
	goto n
q:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(bi)+74)) = uint8(bj)
	ai = 0
	goto ay
aq:
	m.StepsLeft = b - 1
	a5 = Fn2959(m, ad, 1)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		r = l
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ae = a6 + 1
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = F
	goto at
au:
	m.StepsLeft = b - 1
	bb = Fn2959(m, ad, 1)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		r = l
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ah = bc + 1
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = H
	goto ax
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(bm)+74)) = uint8(bn)
	K = 0
	goto p
ah:
	m.StepsLeft = b - 1
	bp = Fn2959(m, c+12, 5)
	a = m.M
	b = m.StepsLeft
	if bp != 0 {
		bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
		al = bq + 5
		goto ai
	}
	K = 0
	goto p
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = bs + 1
	goto ak
az:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
al:
	am = I - k
	if base.B2i32(am < I) != base.B2i32(0 < k) {
		goto az
	}
	an = am
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = J
	goto ap
g:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(bR)+74)) = uint8(bS)
	aw = 0
	goto B
t:
	m.StepsLeft = b - 1
	bE = Fn2959(m, ar, 1)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		s = n
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = bF + 1
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = N
	goto w
x:
	m.StepsLeft = b - 1
	bK = Fn2959(m, ar, 1)
	a = m.M
	b = m.StepsLeft
	if bK == 0 {
		s = n
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	av = bL + 1
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = P
	goto A
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = Q
	u = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ay = u + 5
	if ay < 0 {
		a0 = e
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+300))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(bV-u) <= 4 {
		goto aA
	}
	az = ay
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = az
	bY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bZ = 151
	*(*uint8)(unsafe.Add(a, uint32(bY+u))) = uint8(bZ)
	aA = *(*int32)(unsafe.Add(a, uint32(e)+184))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(b0) < uint32(aA) {
		goto aC
	}
aD:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b1+u)+1)) = bU
	goto b
aA:
	m.StepsLeft = b - 1
	bW = Fn11124(m, e+12, 5, 128)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	az = bX + 5
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = aA
	goto aD
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = R
	w = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aC = w + 5
	if aC < 0 {
		a0 = f
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+300))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(b5-w) <= 4 {
		goto aE
	}
	aD = aC
aF:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aD
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b9 = 151
	*(*uint8)(unsafe.Add(a, uint32(b8+w))) = uint8(b9)
	aE = *(*int32)(unsafe.Add(a, uint32(f)+184))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(ca) < uint32(aE) {
		goto aG
	}
aH:
	cb = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(cb+w)+1)) = b4
	goto C
aE:
	m.StepsLeft = b - 1
	b6 = Fn11124(m, f+12, 5, 128)
	a = m.M
	b = m.StepsLeft
	if b6 == 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aD = b7 + 5
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = aE
	goto aH
D:
	x = *(*int32)(unsafe.Add(a, uint32(S)+28))
	if x != -1 {
		goto aI
	}
	aL = S
aJ:
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(aL)+24)) = uint8(cf)
	goto E
aI:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aF = y - x
	aG = 0
	if base.B2i32(aF < y)^base.B2i32(aG < x) == aG {
		goto aK
	}
aL:
	goto d
aM:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = ce
	goto aJ
aK:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	z = x
	aH = aF
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = z + (cd + 1)
	T = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	if T == 0 {
		goto aM
	}
	A = z + T
	if base.B2i32(T < 0) != base.B2i32(A < z) {
		goto d
	}
	aJ = y - A
	aK = 0
	if base.B2i32(aJ < y)^base.B2i32(aK < A) == aK {
		z = A
		aH = aJ
		goto aN
	}
	goto aL
F:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ci = Fn2985(m, aM, ch)
	a = m.M
	b = m.StepsLeft
	if ci == 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = cj
	goto G
H:
	m.StepsLeft = b - 1
	cl = Fn11124(m, j+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aO = cm + 1
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = aP
	goto K
L:
	m.StepsLeft = b - 1
	cu = Fn11124(m, i+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aR = cv + 1
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = W
	goto O
P:
	cA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cB = 1
	*(*uint8)(unsafe.Add(a, uint32(cA)+74)) = uint8(cB)
	Y = 0
	goto k
Q:
	m.StepsLeft = b - 1
	cD = Fn2959(m, g+12, 1)
	a = m.M
	b = m.StepsLeft
	if cD != 0 {
		cE = *(*int32)(unsafe.Add(a, uint32(g)+20))
		aT = cE + 1
		goto R
	}
	Y = 0
	goto k
S:
	cH = *(*int32)(unsafe.Add(a, uint32(g)+300))
	*(*int32)(unsafe.Add(a, uint32(g)+300)) = cH + 1
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = X
	goto W
X:
	cP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(cP)+74)) = uint8(cQ)
	aa = 0
	goto l
Y:
	m.StepsLeft = b - 1
	cS = Fn2959(m, h+12, 1)
	a = m.M
	b = m.StepsLeft
	if cS != 0 {
		cT = *(*int32)(unsafe.Add(a, uint32(h)+20))
		aX = cT + 1
		goto Z
	}
	aa = 0
	goto l
aa:
	cW = *(*int32)(unsafe.Add(a, uint32(h)+300))
	*(*int32)(unsafe.Add(a, uint32(h)+300)) = cW + 1
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = Z
	goto ae
}
func Fn3604(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, e, q, j, k, E, F, G, H, c, f, I, h, J, K, L int32
	var N, O, P, Q, R, l, r, S, T, U, V, n, ax, W, o, X int32
	var Y, s, Z, t, aa, u, ab, ac, ad, v, ae, af, ag, w, ah, x int32
	var y, ai, ay, aj, i, g, az, aA, aB, ak, al, am, an, ao, z, A int32
	var aC, ap, aq, B, aD, ar, as, aE, C, aF, aG, at, p int32
	var au, av, d, D int64
	aw = m.G0
	e = aw - 16
	m.G0 = e
	q = 2
	if 1073741824 < uint32(l1) {
		p = q
		goto b
	}
	au = base.I64_extend_i32_u(l1) * 28
	if base.I32_wrap_i64(int64(uint64(au)>>32)) != 0 {
		p = q
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	k = Fn1061(m, base.I32_wrap_i64(au))
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		p = q
		goto b
	}
	E = int32(1) << (uint(32-base.I32_wrap_i64(av)&255) % 32)
	if j != 0 {
		goto e
	}
	F = 0
f:
	if l1 == 0 {
		goto c
	}
	G = l1 & 7
	H = k + l1<<2
	if uint32(l1) < 8 {
		goto g
	}
	c = H
	f = k
	I = l1 & 2147483640
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(f+4))) = h
	*(*int64)(unsafe.Add(a, uint32(c+40))) = d
	J = 32
	*(*int64)(unsafe.Add(a, uint32(c+J))) = d
	K = 24
	*(*int64)(unsafe.Add(a, uint32(c+K))) = d
	L = 8
	*(*int32)(unsafe.Add(a, uint32(f+L))) = h
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = d
	*(*int64)(unsafe.Add(a, uint32(c+56))) = d
	*(*int64)(unsafe.Add(a, uint32(c+48))) = d
	*(*int32)(unsafe.Add(a, uint32(f+12))) = h
	*(*int64)(unsafe.Add(a, uint32(c+88))) = d
	*(*int64)(unsafe.Add(a, uint32(c+80))) = d
	*(*int64)(unsafe.Add(a, uint32(c+72))) = d
	*(*int32)(unsafe.Add(a, uint32(f+16))) = h
	*(*int64)(unsafe.Add(a, uint32(c+112))) = d
	*(*int64)(unsafe.Add(a, uint32(c+104))) = d
	*(*int64)(unsafe.Add(a, uint32(c+96))) = d
	*(*int32)(unsafe.Add(a, uint32(f+20))) = h
	*(*int64)(unsafe.Add(a, uint32(c+136))) = d
	*(*int64)(unsafe.Add(a, uint32(c+128))) = d
	*(*int64)(unsafe.Add(a, uint32(c+120))) = d
	*(*int32)(unsafe.Add(a, uint32(f+K))) = h
	*(*int64)(unsafe.Add(a, uint32(c+160))) = d
	*(*int64)(unsafe.Add(a, uint32(c+152))) = d
	*(*int64)(unsafe.Add(a, uint32(c+144))) = d
	*(*int32)(unsafe.Add(a, uint32(f+28))) = h
	*(*int64)(unsafe.Add(a, uint32(c+184))) = d
	*(*int64)(unsafe.Add(a, uint32(c+176))) = d
	*(*int64)(unsafe.Add(a, uint32(c+168))) = d
	N = f + J
	O = c + 192
	P = I - L
	if P != 0 {
		c = O
		f = N
		I = P
		goto h
	}
	if G == 0 {
		goto c
	}
	Q = O
	R = N
i:
	l = Q
	r = R
	S = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l))) = D
	T = S - 1
	if T != 0 {
		l = l + 24
		r = r + 4
		S = T
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto k
	}
	U = base.I32_clz(l1 - 1)
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(U) | av&-256 + 256
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j + F<<2
	if j != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	p = 1
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return p
e:
	F = E
	goto f
g:
	Q = H
	R = k
	goto i
k:
	U = 32
	goto l
m:
	V = E
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = e + 8
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	W = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(W) < 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	Y = 32 - X
	s = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Z = W & -2
	t = int32(uint32(Z) >> (uint(X) % 32))
	aa = 2
	u = s + t<<(uint(aa)%32)
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ab) < uint32(aa) {
		goto p
	}
	ad = -1
	v = 1
	ae = t
	af = u
	ag = ab
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag | w
	ah = *(*int32)(unsafe.Add(a, uint32(o)+8))
	x = (v + ae) & int32(int64(ad<<(uint(Y)%32))^int64(ad))
	y = ah + x<<2
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(w) < uint32(ai) {
		v = v + w
		ae = x
		af = y
		ag = ai
		goto q
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aj = y
	i = ah + int32(1)<<(uint(32-ay)%32)<<2 + x*24
r:
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = Z
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aB
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = g + 16
	if ak == al {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = al
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 8589934592
a:
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(aD) < 2 {
		C = B
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if as == ar+16 {
		C = B
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	C = aE
d:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aF + 24
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aG + 4
	at = V - 1
	if at != 0 {
		V = at
		goto o
	}
	goto n
p:
	if s != 0 {
		goto t
	}
	ac = 0
u:
	aj = u
	i = s + ac<<2 + t*24
	goto r
t:
	ac = int32(1) << (uint(Y) % 32)
	goto u
s:
	am = i + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = am
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if an == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = am
	A = ao
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	ap = 4
	aq = A + ap
	if uint32(aq) < uint32(ao+an<<2) {
		z = z + ap
		A = aq
		goto v
	}
	goto a
	goto a
}
func Fn3738(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, v, O, w, P, Q, aI, R, S, e, h, x, i, y, T int32
	var c, U, aJ, aK, V, W, X, aL, aM, z, Y, Z, aN, aO, aP, aQ int32
	var aa, aR, d, j, f, A, ab, B, C, ac, D, k, l, aS, ad, ae int32
	var af, E, ag, F, n, o, aT, ah, ai, aj, p, aU, ak, aV, G, al int32
	var aW, am, an, ao, ap, H, aq, g, ar, aX, aY, I, as, at, au, aZ int32
	var av, aw, a0, a1, ax, a2, a3, a4, q, a5, r, s, t, ay, az, aA int32
	var aB, a6, aC, J, a7, a8, K, aD, aE, aF, aG, aH int32
	var a9, ba, u int64
	_, _ = a2, a3
	L = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[31]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[32]))))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == w&65535 {
		goto c
	}
	R = w
	S = O
d:
	e = l0
	h = R
	x = S
	i = 32
	y = L
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = x & 65535
	c = l0 + T
	U = c&-1048576 | 64
	aJ = 0
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(c)>>6)&16380-256)))))
	V = int32(uint32(c) >> 3)
	if int32(uint32(aK)>>(uint(V)%32))&1 == aJ {
		goto f
	}
g:
	z = T & 4095
	if z != i&65535 {
		goto h
	}
	Z = e
i:
	r = Z
	s = z + 32
	t = y + 1
j:
	ay = x + v
	az = 65535
	aA = ay & az
	if base.B2i32(4095 < uint32(aA))|base.B2i32(aA != h&az) == 0 {
		goto k
	}
	aC = h
	J = ay
l:
	if J&65535 != 4096 {
		e = r
		h = aC
		x = J
		i = s
		y = t
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a7 & -2
	if s&65535 != 4096 {
		K = r
		aD = s
		aE = t
		goto b
	}
	aG = r
	aH = t
m:
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	m.StepsLeft = b
	return aH
b:
	aF = 4064
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(aF)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(aD)
	aG = l0 | aF
	aH = aE
	goto m
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a8 & -2
	K = l0
	aD = 32
	aE = L
	goto b
c:
	P = int32(uint32(w) >> 16)
	Q = v + P
	if Q&65535 == 4096 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	R = aI
	S = Q
	goto d
o:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aa == aR {
		goto p
	}
	ak = aa
q:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = aV + ak*12
	al = aN & 31
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aO + al
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aP - al
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aW + am
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+20))
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = (ao+am)&2147483647 | ao&-2147483648
r:
	ap = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(ap))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	aq = int32(uint32(H&224) >> 5)
	if ap <= base.I32_extend8_s(H) {
		goto s
	}
	a4 = m.G0
	q = a4 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	m.StepsLeft = b - 1
	a5 = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = a5
	base.Wasm_trap_unreachable()
	for {
	}
f:
	W = 1
	X = V&131071 + W
	aL = 0
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(X)>>3)&32764-256)))))
	if int32(uint32(aM)>>(uint(X)%32))&W == aL {
		goto o
	}
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(i)
	Y = z - 32
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(Y)
	Z = Y&65535 + l0
	goto i
p:
	d = l1 + 4
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 12 {
		goto t
	}
	af = 0
	m.StepsLeft = b - 1
	E = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if E == af {
		p = af
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ag != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	aj = E
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	p = 1
a:
	if p == 0 {
		goto r
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = aU
	goto q
t:
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f == 0 {
		goto x
	}
	if 89478485 < uint32(f) {
		p = 0
		goto a
	}
	A = 1
	ab = f * 24
	B = f
	C = f<<(uint(A)%32) | base.B2i32(11 < uint32(A<<(uint(0-base.I32_clz(ab-A))%32)-ab))
y:
	ac = 0
	m.StepsLeft = b - 1
	D = Fn1061(m, C*12)
	a = m.M
	b = m.StepsLeft
	if D == ac {
		p = ac
		goto a
	}
	if B != 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	aj = D
	goto w
x:
	B = 0
	C = 1
	goto y
z:
	k = D
	l = j
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aS
	a9 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(k))) = a9
	ad = 12
	ae = l + ad
	if uint32(ae) < uint32(j+B*12) {
		k = k + ad
		l = ae
		goto B
	}
	goto A
u:
	F = 12
	n = E
	o = F
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aT
	ba = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(n))) = ba
	ah = 12
	ai = o + ah
	if uint32(ai) < uint32(ag*F+F) {
		n = n + ah
		o = ai
		goto C
	}
	goto v
D:
	u = 5425512962855750475
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	r = e
	s = i
	t = y
	goto j
s:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = g + aq<<2
	aX = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = aX - (aY + H&31)
	I = *(*int32)(unsafe.Add(a, uint32(g)+20))
	as = 1
	at = 2147483647
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = (I-as)&at | I&-2147483648
	if I&at != as {
		aw = *(*int32)(unsafe.Add(a, uint32(c&-1048576)+32))
		a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
		ax = a0 + a1&31
		a2 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aw)+80)), base.Ui32(ax)))
		a3 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aw)+72)), base.Ui32(ax)))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
		goto D
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	av = *(*int32)(unsafe.Add(a, _consts[33]))
	if base.B2i32(uint32(av) <= uint32(au))&base.B2i32(uint32(au+aZ) <= uint32(av+146800640)) == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8611925
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8587849
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aB = int32(uint32(h) >> 16)
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+aB)))
	aC = a6
	J = v + aB
	goto l
}
func Fn3796(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a7, c, a8, X, l, Y, a9, x, Z, ba, aa, ab, ac, bb, y, ad int32
	var bc, ae, af, z, ag, ah, d, A, ai, aj, ak, n, al, am, B, bd int32
	var an, ao, ap, C, D, E, aq, ar, be, F, j, G, as, o, at, au int32
	var H, bf, bg, av, p, q, bh, bi, bj, aw, bk, ax, ay, az, aA, aB int32
	var r, aC, aD, aE, I, aF, aG, aH, J, aI, K, L, aJ, bl, aK, aL int32
	var bm, N, aM, aN, aO, bn, aP, aQ, aR, aS, aT, s, aU, aV, aW, O int32
	var aX, aY, aZ, P, a0, Q, R, a1, bo, a2, g, h, i, bp, bq, br int32
	var bs, bt, bu, a3, bv, bw, e, a4, bx, by, bz, bA, bB, S, a5, bC int32
	var bD, bE, T, bF, bG, bH, f, U, bI int32
	var t, bJ, bK, bL, V, W, bM, bN, u, k, bO, bP, v, w, a6 int64
	_, _ = bw, bF
	a7 = m.G0
	c = a7 - 16
	m.G0 = c
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+273)))
	if a8 != 1 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Y != 0 {
		goto i
	}
j:
	ac = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if ac != 0 {
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if z == 0 {
		goto e
	}
	ag = -2
	ah = z * -480352335
	if uint32(ah) <= 1 {
		goto m
	}
	d = ah & ag
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A != 0 {
		goto o
	}
	if d == 0 {
		goto c
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	a6 = bP
p:
	m.StepsLeft = b - 1
	bk = Fn1135(m, l1, int32(1)<<(uint(32-base.I32_wrap_i64(a6)&255)%32))
	a = m.M
	b = m.StepsLeft
	if bk == 2 {
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ay = 32 - ax
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = int32(uint32(d) >> (uint(ax) % 32))
	aB = 2
	r = az + aA<<(uint(aB)%32)
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aC) < uint32(aB) {
		goto q
	}
	aE = -1
	I = 1
	aF = r
	aG = aA
	aH = aC
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH | J
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = (I + aG) & int32(int64(aE<<(uint(ay)%32))^int64(aE))
	L = aI + K<<2
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(J) < uint32(aJ) {
		I = I + J
		aF = L
		aG = K
		aH = aJ
		goto r
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aK = 2
	g = aI + int32(1)<<(uint(32-bl)%32)<<(uint(aK)%32) + K<<(uint(aK)%32)
	h = L
	i = d
b:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bq + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(bs) < uint32(bt) {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	if bu == 0 {
		goto s
	}
t:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+144))
	bx = *(*int32)(unsafe.Add(a, uint32(a4)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+968))
	if by == 3 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if bz != 99 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	S = bB - 1
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(a5) <= uint32(S) {
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+S<<2)))
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = 12
	*(*int32)(unsafe.Add(a, uint32(e))) = bD - -1048576
	bE = *(*int32)(unsafe.Add(a, uint32(a4)))
	T = *(*int32)(unsafe.Add(a, uint32(bE)+68))
	bF = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(T)+1260)), base.Ui32(int32(1))))
	bG = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(T)+1276)), uint32(bG))
	m.StepsLeft = b - 1
	Fn7353(m, T)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	bH = m.G0
	f = bH - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8579281
	U = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, U, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	bI = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn973(m, bI, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = U
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	x = a9
	Z = Y << 2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(X-ba) <= 1048575 {
		goto a
	}
	aa = 4
	ab = Z - aa
	if ab != 0 {
		x = x + aa
		Z = ab
		goto v
	}
	goto j
k:
	bb = *(*int32)(unsafe.Add(a, uint32(l)+80))
	y = bb
	ad = ac << 2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(X-bc) <= 1048575 {
		goto a
	}
	ae = 4
	af = ad - ae
	if af != 0 {
		y = y + ae
		ad = af
		goto w
	}
	goto l
m:
	d = ag
	goto n
x:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = 32 - base.I32_wrap_i64(w)&255
	if uint32(aL+bm) < uint32(int32(uint32(int32(3)<<(uint(N)%32))>>2)) {
		g = q
		h = p
		i = d
		goto b
	}
	aM = 2
	aN = int32(1) << (uint(N) % 32)
	if uint32(aL) < uint32(int32(uint32(aN)>>(uint(aM)%32))) {
		goto y
	}
	aO = aN
z:
	m.StepsLeft = b - 1
	bn = Fn1135(m, l1, aO)
	a = m.M
	b = m.StepsLeft
	if bn == 2 {
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aQ = 32 - aP
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = int32(uint32(d) >> (uint(aP) % 32))
	aT = 2
	s = aR + aS<<(uint(aT)%32)
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aU) < uint32(aT) {
		goto A
	}
	aW = -1
	O = 1
	aX = s
	aY = aS
	aZ = aU
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ | P
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = (O + aY) & int32(int64(aW<<(uint(aQ)%32))^int64(aW))
	R = a0 + Q<<2
	a1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(P) < uint32(a1) {
		O = O + P
		aX = R
		aY = Q
		aZ = a1
		goto B
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	a2 = 2
	g = a0 + int32(1)<<(uint(32-bo)%32)<<(uint(a2)%32) + Q<<(uint(a2)%32)
	h = R
	i = d
	goto b
d:
	p = base.I32_wrap_i64(int64(uint64(v) >> 32))
	q = base.I32_wrap_i64(v)
	if q != 0 {
		goto C
	}
D:
	if d == 0 {
		goto c
	}
	if q == 0 {
		a6 = w
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if bi != 1 {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bj - aw
	g = q
	h = p
	i = d | aw
	goto b
o:
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	ai = base.I32_wrap_i64(t) & 255
	aj = int32(uint32(d) >> (uint(ai) % 32))
	ak = 2
	n = A + aj<<(uint(ak)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	al = 32 - ai
	am = n + int32(1)<<(uint(al)%32)<<(uint(ak)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if B == 0 {
		goto E
	}
	if B&-2 != d {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	if bd != z {
		goto f
	}
	bK = *(*int64)(unsafe.Add(a, uint32(c)+8))
	v = bK
	w = t
	goto d
E:
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	v = bJ
	w = t
	goto d
f:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(an)
	ao = -1
	bL = *(*int64)(unsafe.Add(a, uint32(c)))
	ap = n
	C = 1
	D = B
	E = A
	aq = aj
	ar = an
	V = bL
	W = t
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar != 0 {
		F = c
		j = E
		u = V
		k = W
		G = 1
		goto g
	}
	if D == 1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = D | 1
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = c + 8
	j = be
	u = V
	k = bN
	G = 0
g:
	as = (C + aq) & int32(int64(ao<<(uint(al)%32))^int64(ao))
	o = j + as<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	if j != 0 {
		goto H
	}
	at = 0
I:
	au = o + at<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if H != 0 {
		goto J
	}
	av = F
K:
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	bO = *(*int64)(unsafe.Add(a, uint32(av)))
	v = bO
	w = k
	goto d
G:
	bM = *(*int64)(unsafe.Add(a, uint32(c)+8))
	F = c
	j = E
	u = bM
	k = W
	G = 1
	goto g
H:
	at = int32(1) << (uint(32-base.I32_wrap_i64(k)&255) % 32)
	goto I
h:
	ap = o
	C = C + 1
	D = H
	E = j
	aq = as
	ar = G
	V = u
	W = k
	goto F
J:
	if H&-2 != d {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(au)))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if bf != bg {
		goto h
	}
	av = c + 8
	goto K
C:
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1 < uint32(bh) {
		goto e
	}
	goto D
q:
	if az != 0 {
		goto L
	}
	aD = 0
M:
	g = r + aD<<2
	h = r
	i = d
	goto b
L:
	aD = int32(1) << (uint(ay) % 32)
	goto M
y:
	aO = aM << (uint(N) % 32)
	goto z
A:
	if aR != 0 {
		goto N
	}
	aV = 0
O:
	g = s + aV<<2
	h = s
	i = d
	goto b
N:
	aV = int32(1) << (uint(aQ) % 32)
	goto O
s:
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+272)) = uint8(a3)
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	bw = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bv)+2284)), base.Ui32(a3)))
	goto t
u:
	m.StepsLeft = b - 1
	Fn10874(m, S, a5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bj, c, am, an, d, l, n, ao, z, ap, A, aq, ar, B, bk int32
	var bl, as, C, D, at, E, au, av, bm, F, i, G, H, I, aw, ax int32
	var J, bn, ay, u, K, L, bo, q, N, r, bp, bq, az, aA, O, P int32
	var aB, Q, aC, aD, aE, aF, R, aG, aH, S, aI, T, U, aJ, br, bs int32
	var bt, aK, aL, bu, bv, aM, aN, V, aO, aP, bw, aQ, aR, W, X, aS int32
	var Y, aT, aU, aV, aW, Z, aX, aY, aa, aZ, ab, ac, a0, bx, g, o int32
	var p, by, s, t, bz, a1, bA, bB, bC, bD, a2, a3, bE, a4, a5, ad int32
	var f, bF, bG, ae, bH, bI, bJ, a6, a7, bK, af, bL, bM, bN, a8, v int32
	var bO, a9, ag, ba, ah, bb, ai, bc, bP, bd, be, bf, bg, e, bQ, h int32
	var bR, bS, bT, bU, bV, bW, bX, bh, bY, bZ, b0, b1, b2, aj, b3, b4 int32
	var j int32
	var bi, b5, b6, b7, ak, al, b8, b9, w, x, ca, y int64
	_, _, _, _, _, _ = bA, bB, bC, bO, bY, b3
	k = 0
	bj = m.G0
	c = bj - 16
	m.G0 = c
	am = -2
	an = l1 * -480352335
	if uint32(an) <= 1 {
		goto k
	}
	d = an & am
l:
	l = l0 + 96
	n = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if n == 0 {
		goto m
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l)))
	ao = base.I32_wrap_i64(bi) & 255
	z = int32(uint32(d) >> (uint(ao) % 32))
	ap = 2
	A = n + z<<(uint(ap)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	aq = 32 - ao
	ar = n + int32(1)<<(uint(aq)%32)<<(uint(ap)%32) + z*12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto n
	}
	if B&-2 != d {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bk != l1 {
		goto d
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	u = n
	y = b6
e:
	K = base.I32_wrap_i64(int64(uint64(y) >> 32))
	L = base.I32_wrap_i64(y)
	if L == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 2 <= uint32(bo) {
		s = L
		goto p
	}
	q = L
	N = u
	r = K
f:
	if d == 0 {
		j = k
		goto a
	}
	if q == 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if bs == 1 {
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	aM = 32 - bv
	aN = int32(1) << (uint(aM) % 32)
	if N != 0 {
		goto s
	}
	V = 0
t:
	if uint32(aL+bu) < uint32(int32(uint32(V*3)>>2)) {
		g = q
		o = r
		p = d
		goto b
	}
	aO = 2
	if uint32(aL) < uint32(int32(uint32(V)>>(uint(aO)%32))) {
		goto u
	}
	aP = aN
v:
	m.StepsLeft = b - 1
	bw = Fn1127(m, l, aP)
	a = m.M
	b = m.StepsLeft
	if bw == 2 {
		j = k
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	aR = 32 - aQ
	W = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	X = int32(uint32(d) >> (uint(aQ) % 32))
	aS = 2
	Y = W + X<<(uint(aS)%32)
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(aT) < uint32(aS) {
		goto w
	}
	aV = -1
	aW = X
	Z = 1
	aX = Y
	aY = aT
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY | aa
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ab = (aW + Z) & int32(int64(aV<<(uint(aR)%32))^int64(aV))
	ac = aZ + ab<<2
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(aa) < uint32(a0) {
		aW = ab
		Z = Z + aa
		aX = ac
		aY = a0
		goto x
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	g = aZ + int32(1)<<(uint(32-bx)%32)<<2 + ab*12
	o = ac
	p = d
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	by = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = by + 1
	s = g
p:
	t = 1
	bz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bz + t
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(a1) < uint32(l2) {
		goto y
	}
z:
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+48))))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(bD) < uint32(a2) {
		j = t
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(a3)+968))
	if bE != 0 {
		j = t
		goto a
	}
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+48))))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if a5 == -1 {
		goto A
	}
	ad = a5
B:
	if uint32(a4) < uint32(ad) {
		j = t
		goto a
	}
	f = a3 + 832
	bF = 5
	bG = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bG+172)))
	bH = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+968))
	if bI != 0 {
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	a6 = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+2349)) = uint16(a6)
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2348)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(f)+2351)) = uint8(a6)
	*(*int64)(unsafe.Add(a, uint32(f)+2340)) = base.I64_extend_i32_u(a4) | base.I64_extend_i32_u(ad)<<32
	if bJ == a7 {
		goto C
	}
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2316)) = uint8(b0)
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+3196))))
	if b1 != 99 {
		goto c
	}
D:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+3196)), uint32(bF))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(b2)+68))
	b3 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aj)+1260)), base.Ui32(int32(2))))
	b4 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aj)+1276)), uint32(b4))
	m.StepsLeft = b - 1
	Fn7353(m, aj)
	a = m.M
	b = m.StepsLeft
c:
	j = t
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
k:
	d = am
	goto l
m:
	q = k
	N = 0
	r = k
	goto f
n:
	b5 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	u = n
	y = b5
	goto e
d:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bl)
	as = -1
	b7 = *(*int64)(unsafe.Add(a, uint32(c)))
	C = 1
	D = n
	at = z
	E = B
	au = A
	av = k
	ak = bi
	al = b7
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av != 0 {
		F = c
		i = D
		w = ak
		x = al
		G = 1
		goto g
	}
	if E == 1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = E | 1
	b9 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	F = c + 8
	i = bm
	w = b9
	x = al
	G = 0
g:
	H = (C + at) & int32(int64(as<<(uint(aq)%32))^int64(as))
	I = i + H<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	if i != 0 {
		goto G
	}
	aw = 0
H:
	ax = i + aw<<2 + H*12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 0 {
		goto I
	}
	ay = F
J:
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	ca = *(*int64)(unsafe.Add(a, uint32(ay)))
	u = i
	y = ca
	goto e
F:
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	F = c
	i = D
	w = ak
	x = b8
	G = 1
	goto g
G:
	aw = int32(1) << (uint(32-base.I32_wrap_i64(w)&255) % 32)
	goto H
h:
	C = C + 1
	D = i
	at = H
	E = J
	au = I
	av = G
	ak = w
	al = x
	goto E
I:
	if J&-2 != d {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bn != l1 {
		goto h
	}
	ay = c + 8
	goto J
o:
	q = 0
	N = u
	r = K
	goto f
q:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	m.StepsLeft = b - 1
	bq = Fn1127(m, l, int32(1)<<(uint(32-bp)%32))
	a = m.M
	b = m.StepsLeft
	if bq == 2 {
		j = k
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	aA = 32 - az
	O = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	P = int32(uint32(d) >> (uint(az) % 32))
	aB = 2
	Q = O + P<<(uint(aB)%32)
	aC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(aC) < uint32(aB) {
		goto K
	}
	aE = -1
	aF = P
	R = 1
	aG = Q
	aH = aC
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH | S
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	T = (aF + R) & int32(int64(aE<<(uint(aA)%32))^int64(aE))
	U = aI + T<<2
	aJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(S) < uint32(aJ) {
		aF = T
		R = R + S
		aG = U
		aH = aJ
		goto L
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	g = aI + int32(1)<<(uint(32-br)%32)<<2 + T*12
	o = U
	p = d
	goto b
K:
	if O != 0 {
		goto M
	}
	aD = 0
N:
	g = O + aD<<2 + P*12
	o = Q
	p = d
	goto b
M:
	aD = int32(1) << (uint(aA) % 32)
	goto N
r:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bt - aK
	g = q
	o = r
	p = d | aK
	goto b
s:
	V = aN
	goto t
u:
	aP = aO << (uint(aM) % 32)
	goto v
w:
	if W != 0 {
		goto O
	}
	aU = 0
P:
	g = W + aU<<2 + X*12
	o = Y
	p = d
	goto b
O:
	aU = int32(1) << (uint(aR) % 32)
	goto P
y:
	bA = 48
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+48))))
	bC = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0)+48)), base.Ui32(l2-a1)))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l2
	goto z
A:
	ad = a2
	goto B
C:
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(bK)+68))
	if af != ae {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+968))
	if bM&-2 == 2 {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(af)+112))
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(bN)+3668)) = uint8(a8)
	v = *(*int32)(unsafe.Add(a, uint32(af)+112))
	bO = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(v)+4020)), base.Ui32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+944))
	if a9 == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)+940))
	ba = a9 << 2
	ah = ba - 4
	bb = 28
	if ah&bb != bb {
		goto Q
	}
	bg = ag
R:
	if uint32(ah) < 28 {
		goto j
	}
	e = bg
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ)+2316)) = uint8(h)
	bR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*uint8)(unsafe.Add(a, uint32(bR)+2316)) = uint8(h)
	bS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*uint8)(unsafe.Add(a, uint32(bS)+2316)) = uint8(h)
	bT = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*uint8)(unsafe.Add(a, uint32(bT)+2316)) = uint8(h)
	bU = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*uint8)(unsafe.Add(a, uint32(bU)+2316)) = uint8(h)
	bV = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*uint8)(unsafe.Add(a, uint32(bV)+2316)) = uint8(h)
	bW = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*uint8)(unsafe.Add(a, uint32(bW)+2316)) = uint8(h)
	bX = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*uint8)(unsafe.Add(a, uint32(bX)+2316)) = uint8(h)
	bh = e + 32
	if bh != ag+ba {
		e = bh
		goto S
	}
j:
	bY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(v)+4020)), base.Ui32(int32(1))))
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+3196))))
	if bZ == 99 {
		goto D
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ai = ag
	bc = 0 - (int32(uint32(ah)>>2)+1)&7
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ai)))
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(bP)+2316)) = uint8(bd)
	be = ai + 4
	bf = bc + bd
	if bf != 0 {
		ai = be
		bc = bf
		goto T
	}
	bg = be
	goto R
}
func Fn4100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bh, t, bi, at, bj, bk, bl, bm, bn, bo, bp, u, bq, br, v, G int32
	var H, I, bs, bt, J, d, bu, au, av, g, aw, ax, k, ay, az, aA int32
	var K, w, q, bv, bw, aB, bx, aC, by, bz, aD, bA, bB, bC, aE, x int32
	var y, bD, bE, z, L, N, O, bF, bG, P, c, aF, A, bH, bI, B int32
	var Q, R, S, bJ, bK, T, f, bL, U, V, bM, aG, bN, W, aH, bO int32
	var bP, aI, aJ, X, Y, aK, bQ, bR, Z, j, aa, aL, bS, bT, aM, aN int32
	var ab, ac, aO, bU, bV, ad, aP, h, aQ, aR, l, aS, aT, aU, ae, C int32
	var r, bW, bX, aV, bY, aW, bZ, b0, aX, b1, af, b2, b3, ag, aY, b4 int32
	var aZ, b5, a0, b6, a1, b7, b8, b9, ca, cb, cc, cd, ce, D, cf, cg int32
	var E, ah, ai, aj, ch, ci, ak, cj, o, al, ck, e, cl, am, a2, i int32
	var a3, a4, n, a5, a6, a7, an, F, s, cm, cn, a8, co, a9, cp, cq int32
	var ba, cr, cs, ao, ap, ct, aq, bb, cu, bc, cv, bd, cw, be, cx, cy int32
	var cz, cA, ar, cB, p, as, cC int32
	var bf, bg int64
	_, _, _, _ = b6, b8, cw, cy
	bh = m.G0
	t = bh - 16
	m.G0 = t
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bi == 1 {
		goto v
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(aE)+36))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	bD = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if uint32(bD) <= 47 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(z)+4))
	N = (0-L)&7 + L
	O = N + 48
	bF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if base.B2i32(uint32(bF) < uint32(O))|base.B2i32(uint32(O) < uint32(L)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = O
	if N != 0 {
		c = N
		goto x
	}
e:
	m.StepsLeft = b - 1
	bG = Fn2611(m, y, 48)
	a = m.M
	b = m.StepsLeft
	P = bG
y:
	if P == 0 {
		goto z
	}
	c = P
x:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aF
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = aF
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = 25407544
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	bH = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if uint32(bH) <= 11 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B)+4))
	R = (0-Q)&7 + Q
	S = R + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if base.B2i32(uint32(bJ) < uint32(S))|base.B2i32(uint32(S) < uint32(Q)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = S
	if R != 0 {
		f = R
		goto B
	}
f:
	m.StepsLeft = b - 1
	bK = Fn2611(m, A, 12)
	a = m.M
	b = m.StepsLeft
	T = bK
C:
	if T == 0 {
		goto D
	}
	f = T
B:
	bL = *(*int32)(unsafe.Add(a, uint32(t+8)))
	U = *(*int32)(unsafe.Add(a, uint32(t+12)))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V < U {
		goto E
	}
	aG = 0
F:
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	bN = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(bN)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = 25407816
	bf = base.I64_extend_i32_u(l2)
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if W < aH {
		goto G
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aI = 1
	aJ = aH<<(uint(aI)%32) | aI
	m.StepsLeft = b - 1
	X = Fn11164(m, bP, aJ, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < Y {
		goto H
	}
	Z = Y
I:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z + 1
	*(*int64)(unsafe.Add(a, uint32(X+Z<<3))) = bf
J:
	bg = base.I64_extend_i32_u(aE)
	j = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aa < aL {
		goto K
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aM = 1
	aN = aL<<(uint(aM)%32) | aM
	m.StepsLeft = b - 1
	ab = Fn11164(m, bT, aN, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 0 < ac {
		goto L
	}
	ad = ac
M:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ad + 1
	*(*int64)(unsafe.Add(a, uint32(ab+ad<<3))) = bg
N:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if aP == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(aP)))
	if h == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aQ == 0 {
		goto O
	}
	l = aQ
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(c) < uint32(aS) {
		goto P
	}
	if uint32(c) <= uint32(aS) {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aU != 0 {
		l = aU
		goto g
	}
	ae = l
	C = l + 4
i:
	m.StepsLeft = b - 1
	r = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cB = m.G0
	p = cB - 1056
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 8402548
	as = p + 32
	m.StepsLeft = b - 1
	Fn3720(m, as, 8452071, p+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	cC = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn973(m, cC, 8631474, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = as
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = t + 16
	m.StepsLeft = b
	return ar
j:
	ct = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	bb = 0
	cu = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(cu)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bb < cv {
		goto R
	}
k:
	m.StepsLeft = b - 1
	cy = Fn3887(m, bc, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(ao)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	m.StepsLeft = b - 1
	Fn4070(m, cA, ap)
	a = m.M
	b = m.StepsLeft
	ar = ap
	goto b
v:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(at)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+36))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	u = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if uint32(bq) <= 67 {
		goto S
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(v)+4))
	H = (0-G)&7 + G
	I = H + 68
	bs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if base.B2i32(uint32(bs) < uint32(I))|base.B2i32(uint32(I) < uint32(G)) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = I
	if H != 0 {
		d = H
		goto m
	}
l:
	m.StepsLeft = b - 1
	bt = Fn2611(m, u, 68)
	a = m.M
	b = m.StepsLeft
	J = bt
T:
	if J != 0 {
		d = J
		goto m
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if av == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	if g == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aw == 0 {
		goto V
	}
	k = aw
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(d) < uint32(ay) {
		goto W
	}
	if uint32(d) <= uint32(ay) {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aA != 0 {
		k = aA
		goto n
	}
	K = k
	w = k + 4
p:
	m.StepsLeft = b - 1
	q = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = au
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bu
	*(*int32)(unsafe.Add(a, uint32(d)+17)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 25407052
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bl
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bn
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bm
	goto U
S:
	m.StepsLeft = b - 1
	br = Fn2612(m, u, 68)
	a = m.M
	b = m.StepsLeft
	J = br
	goto T
c:
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if bB == 0 {
		ar = d
		goto b
	}
	ao = l1 + 1076
	ap = d
	goto j
o:
	goto c
V:
	ax = g + 4
	K = ax
	w = ax
	goto p
W:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if az != 0 {
		k = az
		goto n
	}
	K = k
	w = k
	goto p
X:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = *(*int32)(unsafe.Add(a, uint32(bw)))
	if aB != 0 {
		goto Y
	}
	aC = q
Z:
	by = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn3977(m, by, aC)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bz + aD
	bA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bA + aD
	goto o
Y:
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	aC = bx
	goto Z
w:
	m.StepsLeft = b - 1
	bE = Fn2612(m, y, 48)
	a = m.M
	b = m.StepsLeft
	P = bE
	goto y
D:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	bI = Fn2612(m, A, 12)
	a = m.M
	b = m.StepsLeft
	T = bI
	goto C
E:
	m.StepsLeft = b - 1
	bM = Fn4037(m, bL, U)
	a = m.M
	b = m.StepsLeft
	aG = bM
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = W + 1
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(bO+W<<3))) = bf
	goto J
H:
	aK = Y << 3
	if aK != 0 {
		goto aa
	}
ab:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = bR
	goto I
aa:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, X, bQ, aK)
	goto ab
K:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa + 1
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(bS+aa<<3))) = bg
	goto N
L:
	aO = ac << 3
	if aO != 0 {
		goto ac
	}
ad:
	bV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = bV
	goto M
ac:
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	base.MemoryCopy(m, ab, bU, aO)
	goto ad
a:
	af = l1 + 1076
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if b2 == 1 {
		goto ae
	}
af:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+36))
	D = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if uint32(cf) <= 67 {
		goto ag
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E == 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ai = (0-ah)&7 + ah
	aj = ai + 68
	ch = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if base.B2i32(uint32(ch) < uint32(aj))|base.B2i32(uint32(aj) < uint32(ah)) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aj
	if ai != 0 {
		e = ai
		goto r
	}
q:
	m.StepsLeft = b - 1
	ci = Fn2611(m, D, 68)
	a = m.M
	b = m.StepsLeft
	ak = ci
ah:
	if ak != 0 {
		e = ak
		goto r
	}
	cj = m.G0
	o = cj - 1056
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 8402548
	al = o + 32
	m.StepsLeft = b - 1
	Fn3720(m, al, 8452071, o+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	ck = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn973(m, ck, 8631474, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = al
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto a
O:
	aR = h + 4
	ae = aR
	C = aR
	goto i
P:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if aT != 0 {
		l = aT
		goto g
	}
	ae = l
	C = l
	goto i
Q:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bW
	*(*int32)(unsafe.Add(a, uint32(C))) = r
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = *(*int32)(unsafe.Add(a, uint32(bX)))
	if aV != 0 {
		goto ai
	}
	aW = r
aj:
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bZ, aW)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b0 + aX
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b1 + aX
	goto h
ai:
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	bY = *(*int32)(unsafe.Add(a, uint32(C)))
	aW = bY
	goto aj
ae:
	b3 = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	aY = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(b4)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if aY < b5 {
		goto ak
	}
al:
	m.StepsLeft = b - 1
	b8 = Fn3887(m, aZ, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(af)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	m.StepsLeft = b - 1
	Fn4070(m, ca, c)
	a = m.M
	b = m.StepsLeft
	goto af
ak:
	a0 = aY
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	b6 = Fn3887(m, aZ, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	a1 = a0 + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if a1 < b7 {
		a0 = a1
		goto am
	}
	goto al
r:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = am
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cl
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 25407052
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cc
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cb
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if a2 == am {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	if i == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a3 == 0 {
		goto an
	}
	n = a3
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if uint32(e) < uint32(a5) {
		goto ao
	}
	if uint32(e) <= uint32(a5) {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a7 != 0 {
		n = a7
		goto s
	}
	an = n
	F = n + 4
u:
	m.StepsLeft = b - 1
	s = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	cg = Fn2612(m, D, 68)
	a = m.M
	b = m.StepsLeft
	ak = cg
	goto ah
d:
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if cs != 1 {
		ar = e
		goto b
	}
	ao = af
	ap = e
	goto j
t:
	goto d
an:
	a4 = i + 4
	an = a4
	F = a4
	goto u
ao:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a6 != 0 {
		n = a6
		goto s
	}
	an = n
	F = n
	goto u
ap:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = cm
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	a8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if a8 != 0 {
		goto aq
	}
	a9 = s
ar:
	cp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	Fn3977(m, cp, a9)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cq + ba
	cr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cr + ba
	goto t
aq:
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	co = *(*int32)(unsafe.Add(a, uint32(F)))
	a9 = co
	goto ar
R:
	bd = bb
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cw = Fn3887(m, bc, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	be = bd + 1
	cx = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if be < cx {
		bd = be
		goto as
	}
	goto k
	goto k
}
func Fn4110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, e, aK, aL, aM, d, aN, aO, aP, Y, aQ, aR, q, aS, Z, r int32
	var aa, aT, aU, ab, aV, aW, aX, aY, aZ, ac, a0, i, a1, a2, a3, s int32
	var ad, a4, ae, af, t, u, ag, a5, a6, v, w, ah, a7, ai, aj, x int32
	var y, ak, a8, a9, z, h, ba, bb, bc, al, bd, am, an, ao, ap, j int32
	var be, bf, k, A, B, C, bg, bh, D, c, bi, E, F, bj, aq, ar int32
	var l, bk, bl, n, G, H, I, bm, bn, J, bo, f, as, o, bp, at int32
	var bq, au, av, K, L, aw, br, bs, N, bt, ax, O, ay, bu, az, P int32
	var bv, aA, Q, aB, bw, bx, aC, aD, R, S, aE, by, bz, T, p, aF int32
	var bA, aG, aH, U, V, aI, bB, bC, W, bD, g, X, bE int32
	aJ = m.G0
	e = aJ - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+64))
	m.StepsLeft = b - 1
	aM = m.T0[aL].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		h = l1
		goto b
	}
	d = l1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+56))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if aP != 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+120))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+116))
	m.StepsLeft = b - 1
	ac = m.T0[aZ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if l2&255 == a0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = -1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s < ad {
		goto j
	}
	ae = 1
	af = ad<<(uint(ae)%32) | ae
	m.StepsLeft = b - 1
	t = Fn11164(m, l3, af, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < u {
		goto k
	}
	v = u
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v + 1
	*(*int32)(unsafe.Add(a, uint32(t+v<<2))) = d
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
m:
	bD = m.G0
	g = bD - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8402548
	X = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, X, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	bE = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn973(m, bE, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = X
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+60))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(l4)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	am = int32(1) << (uint(bd) % 32)
	if al&am != 0 {
		goto a
	}
	an = int32(int64(am) | int64(al))
	*(*int32)(unsafe.Add(a, uint32(l4))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l5)))
	ap = 96
	if an&ap == ap {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ao == -1 {
		goto o
	}
p:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p < aF {
		goto q
	}
	aG = 1
	aH = aF<<(uint(aG)%32) | aG
	m.StepsLeft = b - 1
	U = Fn11164(m, l3, aH, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < V {
		goto r
	}
	W = V
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W + 1
	*(*int32)(unsafe.Add(a, uint32(U+W<<2))) = h
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w < ah {
		goto t
	}
	ai = 1
	aj = ah<<(uint(ai)%32) | ai
	m.StepsLeft = b - 1
	x = Fn11164(m, l3, aj, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < y {
		goto u
	}
	z = y
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z + 1
	*(*int32)(unsafe.Add(a, uint32(x+z<<2))) = d
	goto a
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	m.StepsLeft = b - 1
	aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aS <= 0 {
		goto a
	}
	Z = 0
	r = Z
	aa = Z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+r)))
	m.StepsLeft = b - 1
	Fn4110(m, l0, aU, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	ab = aa + 1
	aV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ab < aV {
		r = r + 4
		aa = ab
		goto w
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	i = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+64))
	m.StepsLeft = b - 1
	a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		d = i
		goto f
	}
	h = i
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a4+s<<2))) = d
	goto a
k:
	ag = u << 2
	if ag != 0 {
		goto x
	}
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = a6
	goto l
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, t, a5, ag)
	goto y
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a7+w<<2))) = d
	goto a
u:
	ak = y << 2
	if ak != 0 {
		goto z
	}
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = a9
	goto v
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, x, a8, ak)
	goto A
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	be = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if uint32(be) <= 11 {
		goto B
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	B = (0-A)&7 + A
	C = B + 12
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if base.B2i32(uint32(bg) < uint32(C))|base.B2i32(uint32(C) < uint32(A)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	if B != 0 {
		c = B
		goto C
	}
c:
	m.StepsLeft = b - 1
	bh = Fn2611(m, j, 12)
	a = m.M
	b = m.StepsLeft
	D = bh
D:
	if D == 0 {
		goto E
	}
	c = D
C:
	bi = *(*int32)(unsafe.Add(a, uint32(e+12)))
	E = *(*int32)(unsafe.Add(a, uint32(e+8)))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F < E {
		goto F
	}
	aq = 0
G:
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = *(*int32)(unsafe.Add(a, uint32(ar)))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if uint32(bk) <= 15 {
		goto H
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)+4))
	H = (0-G)&7 + G
	I = H + 16
	bm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(uint32(bm) < uint32(I))|base.B2i32(uint32(I) < uint32(G)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = I
	if H != 0 {
		f = H
		as = ar
		goto I
	}
d:
	m.StepsLeft = b - 1
	bn = Fn2611(m, l, 16)
	a = m.M
	b = m.StepsLeft
	J = bn
J:
	if J == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = J
	as = bo
I:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f))) = 25409020
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp == o {
		goto K
	}
	O = o
L:
	if O&21 != 4 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < ay {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O | 16
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Q < aB {
		goto O
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = 1
	aD = aB<<(uint(aC)%32) | aC
	m.StepsLeft = b - 1
	R = Fn11164(m, bx, aD, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < S {
		goto P
	}
	T = S
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T + 1
	*(*int32)(unsafe.Add(a, uint32(R+T<<2))) = f
	goto a
E:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	bf = Fn2612(m, j, 12)
	a = m.M
	b = m.StepsLeft
	D = bf
	goto D
F:
	m.StepsLeft = b - 1
	bj = Fn4037(m, bi, E)
	a = m.M
	b = m.StepsLeft
	aq = bj
	goto G
H:
	m.StepsLeft = b - 1
	bl = Fn2612(m, l, 16)
	a = m.M
	b = m.StepsLeft
	J = bl
	goto J
K:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < at {
		goto R
	}
	au = 1
	av = at<<(uint(au)%32) | au
	m.StepsLeft = b - 1
	K = Fn4037(m, as, av)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < L {
		goto S
	}
	N = L
T:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	*(*int64)(unsafe.Add(a, uint32(K+N<<3))) = 4785070309113856
U:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = bt ^ 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	O = ax
	goto L
R:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(bq))) = 4785070309113856
	goto U
S:
	aw = L << 3
	if aw != 0 {
		goto V
	}
W:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = bs
	goto T
V:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, K, br, aw)
	goto W
M:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	az = ay
	P = bu
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(bv) < 65536 {
		goto e
	}
	aA = az - 1
	if aA != 0 {
		az = aA
		P = P + 8
		goto X
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q + 1
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bw+Q<<2))) = f
	goto a
P:
	aE = S << 2
	if aE != 0 {
		goto Y
	}
Z:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = bz
	goto Q
Y:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, R, by, aE)
	goto Z
o:
	*(*int32)(unsafe.Add(a, uint32(l5))) = p
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + 1
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bA+p<<2))) = h
	goto a
r:
	aI = V << 2
	if aI != 0 {
		goto aa
	}
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = bC
	goto s
aa:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, U, bB, aI)
	goto ab
}
func Fn4327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aS, d, aT, aU, aV, V, D, E, aW, aX, W, aY, X, F, Y int32
	var v, aZ, Z, i, aa, l, n, a0, e, a1, a2, ab, ac, ad, q, a3 int32
	var a4, a5, ae, af, g, ag, a6, a7, a8, a9, ba, bb, bc, w, bd, be int32
	var ah, ai, G, aj, bf, bg, bh, b, bi, x, ak, bj, H, bk, al, bl int32
	var bm, bn, bo, bp, am, an, bq, br, bs, bt, ao, ap, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, I, bE, J, aq, K, ar, bF, as, j, at int32
	var au, bG, av, bH, bI, aw, bJ, h, y, z, L, N, bK, bL, ax, bM int32
	var ay, az, O, P, bN, bO, aA, bP, aB, bQ, bR, bS, bT, bU, A, B int32
	var C, bV, bW, bX, bY, aC, aD, bZ, b0, b1, b2, aE, b3, f, r, aF int32
	var aG, b4, b5, s, Q, aH, R, b6, o, S, aI, aJ, b7, T, b8, aK int32
	var b9, U, ca, aL, aM, cb, t, cc, cd, ce, cf, k, aN, cg, ch, ci int32
	var cj, aO int32
	var aP, aQ, aR, ck, cl, cm, cn, co, p int64
	u = 0
	aS = m.G0
	d = aS - 48
	m.G0 = d
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	aT = *(*int32)(unsafe.Add(a, uint32(l2)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	aV = Fn6855(m, l0, aT, aU, d+12, d+24)
	a = m.M
	c = m.StepsLeft
	if aV == u {
		goto b
	}
	aP = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if aP&1095216660480 == 0 {
		goto b
	}
	V = base.I32_wrap_i64(aP)
	if V&24 != 0 {
		goto b
	}
	D = int32(uint32(V) >> 8)
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	W = int32(uint32(aX)>>6) & 31
	if uint32(D) < uint32(W) {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	X = aY + (D-W)<<3
n:
	aQ = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aQ
	if aQ == -506806140928 {
		goto b
	}
	aO = 1
o:
	m.G0 = d + 48
	m.StepsLeft = c
	return aO
b:
	F = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(F)
	Y = 12
	v = l0 + Y
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = F
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + Y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 24
	Z = 32
	i = d + Z
	aa = 20
	l = d + aa
	n = d + 40
	a0 = m.G0
	e = a0 - Z
	m.G0 = e
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0 + 48
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e + aa
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	if ab != 0 {
		goto g
	}
	ah = ac
	ai = v
p:
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	G = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(G)
	aj = 1
q:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	m.G0 = e + 32
	if aj != 0 {
		goto r
	}
	aN = u
s:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	aO = aN
	goto o
m:
	X = E + D<<3 + 16
	goto n
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	ad = Fn6853(m, l0, e+16, e+28, l, n)
	a = m.M
	c = m.StepsLeft
	if ad != 0 {
		goto t
	}
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	aj = ad
	goto q
v:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = be
	ai = bd
	goto p
w:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = 0
	if base.B2i32(base.B2i32(g == 25511560)|base.B2i32(g == 25511672)|(base.B2i32(g == 25511648)|base.B2i32(g == 25511608))|(base.B2i32(g == 25511536)|base.B2i32(g == 25511512)|(base.B2i32(g == 25511488)|base.B2i32(g == 25511584))) == ag)&base.B2i32(g != 25511464) == ag {
		goto x
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if a7&48 != 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if a8 != 25500332 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(q+24)))
	w = a9
i:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	if w != 0 {
		goto g
	}
y:
	goto v
t:
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if a3 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	goto u
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	w = a6
	goto i
h:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if ba&2 != 0 {
		goto y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	w = bc
	goto i
r:
	bh = m.G0
	b = bh - 32
	m.G0 = b
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bi == 0 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if bj&16 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	al = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if al&16 == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ak)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bm != 25511648 {
		goto A
	}
	aR = *(*int64)(unsafe.Add(a, uint32(x+40)))
	if aR == -515396075519 {
		goto d
	}
	if aR&-4294967296 != -502511173632 {
		goto B
	}
d:
	bn = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 48
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck | -498216206336
	am = b + 24
	an = b + 12
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ao = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	if ao != 0 {
		goto C
	}
D:
	m.StepsLeft = c - 1
	bu = Fn6978(m, l0, i, am, an, l3)
	a = m.M
	c = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	by = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	if bu != 0 {
		goto c
	}
	k = 0
a:
	m.G0 = b + 32
	aN = k
	goto s
z:
	*(*int64)(unsafe.Add(a, uint32(l3))) = -523986010112
	k = 1
	goto a
c:
	aC = 1
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[6])))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+436))
	if aD == b1 {
		k = aC
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	if co != -506806140928 {
		k = aC
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 48
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b2
	aE = 0
	b3 = m.G0
	f = b3 - 32
	m.G0 = f
	r = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aF = r & 7
	if aF == aE {
		goto E
	}
	aG = 1
	if r&aG != 0 {
		p = base.I64_extend_i32_u(int32(uint32(r)>>(uint(aG)%32))) | -541165879296
		goto e
	}
	if aF != 4 {
		p = -523986010112
		goto e
	}
	p = base.I64_extend_i32_u(r&-8) | -485331304448
e:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 52
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b4
	if p&-4294967296 == -489626271744 {
		s = base.I32_wrap_i64(p)
		goto F
	}
	m.StepsLeft = c - 1
	b5 = Fn5996(m, l0, f+8)
	a = m.M
	c = m.StepsLeft
	s = b5
F:
	Q = 0
	if s == Q {
		t = Q
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if aH&16 == 0 {
		goto G
	}
	o = s
	S = aH
H:
	aI = o + 8
	aJ = S & 64
	if S&1024 != 0 {
		goto I
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aJ != 0 {
		goto J
	}
	U = b9
K:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	ca = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = U + ca<<1
	aL = f + 28
	m.StepsLeft = c - 1
	Fn6418(m, aL, l0, f+20)
	a = m.M
	c = m.StepsLeft
	aM = aL
L:
	cb = *(*int32)(unsafe.Add(a, uint32(aM)))
	t = cb
j:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	m.G0 = f + 32
	if t != 0 {
		goto M
	}
N:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	k = aE
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	au = 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + au
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + av
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 48
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	aw = 24
	bJ = m.G0
	h = bJ - av
	m.G0 = h
	y = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(b+aw))))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cm | -498216206336
	if j&aw == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = -523986010112
	if j&16 == 0 {
		goto P
	}
Q:
	m.StepsLeft = c - 1
	bS = Fn7009(m, l0, l, h+8, b+au, j, l3)
	a = m.M
	c = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = bU
	B = bS
	C = bT
f:
	*(*int32)(unsafe.Add(a, uint32(C))) = A
	m.G0 = h + 16
	bV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	if B != 0 {
		goto c
	}
	k = 0
	goto a
l:
	K = int32(uint32(aq) >> 8)
	ar = int32(uint32(al)>>6) & 31
	if uint32(K) < uint32(ar) {
		goto R
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)+8))
	as = bF + (K-ar)<<3
S:
	cl = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cl
	goto c
A:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if J&24 != 0 {
		j = J
		at = x
		goto k
	}
	aq = J
	goto l
B:
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if I&24 == 0 {
		aq = I
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(x+24)))
	j = I
	at = bE
	goto k
T:
	m.StepsLeft = c - 1
	bz = m.T0[ap].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, am, an, l3)
	a = m.M
	c = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	if bz != 0 {
		goto c
	}
	k = 0
	goto a
C:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if ap != 0 {
		goto T
	}
	goto D
R:
	as = H + K<<3 + 16
	goto S
O:
	L = int32(uint32(j) >> 8)
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ax = int32(uint32(bL)>>6) & 31
	if uint32(L) < uint32(ax) {
		goto U
	}
	bM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ay = bM + (L-ax)<<3
V:
	cn = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cn
	A = z
	B = 1
	C = y
	goto f
U:
	ay = N + L<<3 + 16
	goto V
P:
	az = 1
	if j&8 == 0 {
		A = z
		B = az
		C = y
		goto f
	}
	O = int32(uint32(j) >> 8)
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	aA = int32(uint32(bO)>>6) & 31
	if uint32(O) < uint32(aA) {
		goto W
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aB = bP + (O-aA)<<3
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR == 0 {
		A = z
		B = az
		C = y
		goto f
	}
	goto Q
W:
	aB = P + O<<3 + 16
	goto X
E:
	p = base.I64_extend_i32_u(r) | -489626271744
	goto e
G:
	m.StepsLeft = c - 1
	R = Fn5955(m, s, l0)
	a = m.M
	c = m.StepsLeft
	if R == 0 {
		t = Q
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	o = R
	S = b6
	goto H
I:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aJ != 0 {
		goto Y
	}
	T = b7
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = T
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = T + b8
	aK = f + 28
	m.StepsLeft = c - 1
	Fn6424(m, aK, l0, f+20)
	a = m.M
	c = m.StepsLeft
	aM = aK
	goto L
Y:
	T = aI
	goto Z
J:
	U = aI
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	m.StepsLeft = c - 1
	Fn11038(m, l0, 100, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, t)
	a = m.M
	c = m.StepsLeft
	goto N
}
func Fn4768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ab, j, v, ac, ad, ae, w, af, ag, ah, x, ai, aj, k, ak int32
	var al, am, y, an, ao, ap, aq, ar, z, l, A, as, at, au, B, av int32
	var aw, ax, f, ay, az, n, C, aA, D, c, o, d, aB, aC, E, aD int32
	var aE, aF, F, aG, aH, p, G, aI, aJ, aK, H, aL, aM, aN, aO, aP int32
	var aQ, I, aR, aS, aT, J, aU, aV, q, K, aW, aX, aY, L, aZ, a0 int32
	var a1, a2, g, a3, h, N, i, a4, a5, O, a6, a7, a8, P, a9, ba int32
	var r, bb, bc, bd, Q, be, R, bf, bg, bh, bi, bj, S, bk, bl, bm int32
	var T, bn, bo, s, bp, bq, br, U, bs, V, bt, bu, bv, bw, bx, W int32
	var by, bz, bA, X, bB, bC, t, bD, bE, bF, Y, bG, Z, bH, bI, bJ int32
	var e, aa int64
	u = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if u != -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8620486
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8621065
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	j = l0 + 16
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v == ac {
		goto d
	}
	w = v
e:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = 28
	*(*uint8)(unsafe.Add(a, uint32(w+af))) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = ah + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	k = x
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ak == k {
		goto g
	}
	y = k
h:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(y+an))) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ap + 1
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ar + z
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l1), 6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l4), z)
	a = m.M
	b = m.StepsLeft
	l = 0
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(u), l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(int32(uint32(l3)>>12)), l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(int32(2)<<(uint(int32(uint32(l3)>>7)&30)%32)), l)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == as {
		goto j
	}
	B = A
k:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(B+av))) = uint8(base.B2i32(ab == 0))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw + 1
l:
	f = int32(uint32(l3) >> 8)
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	n = int32(uint32(az)>>6) & 31
	C = base.B2i32(uint32(n) <= uint32(f))
	if C == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = aA + (f-n)<<3
n:
	e = *(*int64)(unsafe.Add(a, uint32(D)))
	aa = e & -4294967296
	if aa == -506806140928 {
		goto c
	}
	c = l0 + 16
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 18446743571198377984 <= uint64(e) {
		goto o
	}
	if d == o {
		goto p
	}
	W = d
q:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bz = 137
	*(*uint8)(unsafe.Add(a, uint32(W+by))) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = bA + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X
	t = X
r:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bD == t {
		goto s
	}
	Y = t
t:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(Y+bG))) = uint8(Z)
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bH + Z
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bJ + 1
	m.StepsLeft = b - 1
	Fn4707(m, l0, e, 14)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
v:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = aj
	goto f
d:
	m.StepsLeft = b - 1
	ad = Fn1773(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = ae
	goto e
w:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	goto i
g:
	m.StepsLeft = b - 1
	al = Fn1773(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = am
	goto h
x:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ax)
	goto l
j:
	m.StepsLeft = b - 1
	at = Fn1773(m, j, 1)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = au
	goto k
m:
	D = l1 + f<<3 + 16
	goto n
o:
	if C == 0 {
		goto y
	}
	if d == o {
		goto z
	}
	I = d
A:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aS = 84
	*(*uint8)(unsafe.Add(a, uint32(I+aR))) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = aT + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	q = J
B:
	K = (f - n) << 3
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aW == q {
		goto C
	}
	L = q
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(L+aZ))) = uint8(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a1 + 1
	g = K
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a3 + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(g), 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, e, 15)
	a = m.M
	b = m.StepsLeft
	h = l0 + 16
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aa == -498216206336 {
		goto E
	}
	if i == N {
		goto F
	}
	S = i
G:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bl = 138
	*(*uint8)(unsafe.Add(a, uint32(S+bk))) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = bm + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = T
	s = T
H:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bp == s {
		goto I
	}
	U = s
J:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(U+bs))) = uint8(V)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bt + V
K:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bv + 1
	m.StepsLeft = b - 1
	Fn4707(m, l0, e, 15)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
y:
	if d == o {
		goto L
	}
	E = d
M:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = 83
	*(*uint8)(unsafe.Add(a, uint32(E+aD))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = aF + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	p = F
N:
	G = f<<3 + 16
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aI == p {
		goto O
	}
	H = p
P:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(H+aL))) = uint8(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aN + 1
	g = G
	goto a
Q:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = aH
	goto N
L:
	m.StepsLeft = b - 1
	aB = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		goto Q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = aC
	goto M
R:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aO)
	g = G
	goto a
O:
	m.StepsLeft = b - 1
	aJ = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		goto R
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = aK
	goto P
S:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = aV
	goto B
z:
	m.StepsLeft = b - 1
	aP = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto S
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = aQ
	goto A
T:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a2)
	g = K
	goto a
C:
	m.StepsLeft = b - 1
	aX = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		goto T
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = aY
	goto D
E:
	if i == N {
		goto U
	}
	O = i
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a7 = 139
	*(*uint8)(unsafe.Add(a, uint32(O+a6))) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = P
	r = P
W:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bb == r {
		goto X
	}
	Q = r
Y:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(Q+be))) = uint8(R)
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bf + R
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bh + 1
	m.StepsLeft = b - 1
	Fn4707(m, l0, e&4294967295, 6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
aa:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = ba
	goto W
U:
	m.StepsLeft = b - 1
	a4 = Fn11088(m, h, 1, 64)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto aa
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = a5
	goto V
ab:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bg)
	goto Z
X:
	m.StepsLeft = b - 1
	bc = Fn11088(m, h, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		goto ab
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = bd
	goto Y
ac:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = bo
	goto H
F:
	m.StepsLeft = b - 1
	bi = Fn11088(m, h, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		goto ac
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = bj
	goto G
ad:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bu)
	goto K
I:
	m.StepsLeft = b - 1
	bq = Fn11088(m, h, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		goto ad
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = br
	goto J
ae:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = bC
	goto r
p:
	m.StepsLeft = b - 1
	bw = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		goto ae
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = bx
	goto q
af:
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bI)
	goto u
s:
	m.StepsLeft = b - 1
	bE = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto af
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = bF
	goto t
}
func Fn4918(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, l, j, B, C, b, g, D, e, E, F, G, H, I, J, K int32
	var i, p, L, N, O, P, Q, k, f, R, S, T, U, q, V, r int32
	var W, s, X, Y, Z, t, aa, ab, ac, u, ad, v, w, ae, ap, af int32
	var h, aq, ar, as, ag, x, ah, ai, aj, n, o, at, ak, al, au, am int32
	var an, y int32
	var ao, d, z, av int64
	A = 2
	if 134217727 < uint32(l1) {
		y = A
		goto c
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = c - 1
	j = Fn1061(m, l1<<5)
	a = m.M
	c = m.StepsLeft
	if j == 0 {
		y = A
		goto c
	}
	if l1 == 0 {
		goto d
	}
	B = l1 & 7
	C = j + l1<<2
	if uint32(l1) < 8 {
		goto e
	}
	b = C
	g = j
	D = l1 & 134217720
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(g+4))) = e
	*(*int32)(unsafe.Add(a, uint32(b+52))) = e
	*(*int64)(unsafe.Add(a, uint32(b+44))) = d
	*(*int64)(unsafe.Add(a, uint32(b+36))) = d
	E = 28
	*(*int64)(unsafe.Add(a, uint32(b+E))) = d
	F = 8
	*(*int32)(unsafe.Add(a, uint32(g+F))) = e
	*(*int32)(unsafe.Add(a, uint32(b+80))) = e
	*(*int64)(unsafe.Add(a, uint32(b+72))) = d
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = d
	*(*int64)(unsafe.Add(a, uint32(b+56))) = d
	*(*int32)(unsafe.Add(a, uint32(g+12))) = e
	*(*int32)(unsafe.Add(a, uint32(b+108))) = e
	*(*int64)(unsafe.Add(a, uint32(b+100))) = d
	*(*int64)(unsafe.Add(a, uint32(b+92))) = d
	*(*int64)(unsafe.Add(a, uint32(b+84))) = d
	*(*int32)(unsafe.Add(a, uint32(g+16))) = e
	*(*int32)(unsafe.Add(a, uint32(b+136))) = e
	*(*int64)(unsafe.Add(a, uint32(b+128))) = d
	*(*int64)(unsafe.Add(a, uint32(b+120))) = d
	*(*int64)(unsafe.Add(a, uint32(b+112))) = d
	*(*int32)(unsafe.Add(a, uint32(g+20))) = e
	*(*int32)(unsafe.Add(a, uint32(b+164))) = e
	*(*int64)(unsafe.Add(a, uint32(b+156))) = d
	*(*int64)(unsafe.Add(a, uint32(b+148))) = d
	*(*int64)(unsafe.Add(a, uint32(b+140))) = d
	*(*int32)(unsafe.Add(a, uint32(g+24))) = e
	*(*int32)(unsafe.Add(a, uint32(b+192))) = e
	*(*int64)(unsafe.Add(a, uint32(b+184))) = d
	*(*int64)(unsafe.Add(a, uint32(b+176))) = d
	*(*int64)(unsafe.Add(a, uint32(b+168))) = d
	*(*int32)(unsafe.Add(a, uint32(g+E))) = e
	*(*int32)(unsafe.Add(a, uint32(b+220))) = e
	*(*int64)(unsafe.Add(a, uint32(b+212))) = d
	*(*int64)(unsafe.Add(a, uint32(b+204))) = d
	*(*int64)(unsafe.Add(a, uint32(b+196))) = d
	G = g + 32
	H = b + 224
	I = D - F
	if I != 0 {
		b = H
		g = G
		D = I
		goto f
	}
	if B == 0 {
		goto d
	}
	J = H
	K = G
g:
	i = J
	p = K
	L = B
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = N
	z = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(i))) = z
	O = L - 1
	if O != 0 {
		i = i + 28
		p = p + 4
		L = O
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto i
	}
	P = base.I32_clz(l1 - 1)
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(P) | ao&-256 + 256
	if l != 0 {
		goto k
	}
l:
	m.StepsLeft = c - 1
	Fn1062(m, l)
	a = m.M
	c = m.StepsLeft
	y = 1
c:
	m.StepsLeft = c
	return y
e:
	J = C
	K = j
	goto g
i:
	P = 32
	goto j
k:
	Q = int32(1) << (uint(32-base.I32_wrap_i64(ao)&255) % 32)
	k = l
	f = l + Q<<2
	R = 0
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(S) < 2 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	U = 32 - T
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = S & -2
	r = int32(uint32(V) >> (uint(T) % 32))
	W = 2
	s = q + r<<(uint(W)%32)
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(X) < uint32(W) {
		goto n
	}
	Z = -1
	t = 1
	aa = s
	ab = r
	ac = X
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac | u
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = (t + ab) & int32(int64(Z<<(uint(U)%32))^int64(Z))
	w = ad + v<<2
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(u) < uint32(ae) {
		t = t + u
		aa = w
		ab = v
		ac = ae
		goto o
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	af = w
	h = ad + int32(1)<<(uint(32-ap)%32)<<2 + v*28
p:
	*(*int32)(unsafe.Add(a, uint32(af))) = V
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = as
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = f + 16
	if ag == x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 4294967296
b:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(au) < 2 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if am == x {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, am)
	a = m.M
	c = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	an = R + 1
	if an != Q {
		k = k + 4
		f = f + 28
		R = an
		goto m
	}
	goto l
n:
	if q != 0 {
		goto r
	}
	Y = 0
s:
	af = s
	h = q + Y<<2 + r*28
	goto p
r:
	Y = int32(1) << (uint(U) % 32)
	goto s
q:
	ah = h + 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ai == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = ah
	o = aj
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = at
	av = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(n))) = av
	ak = 12
	al = o + ak
	if uint32(al) < uint32(aj+ai*12) {
		n = n + ak
		o = al
		goto t
	}
	goto b
	goto b
}
func Fn5062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ag, b, k, ah, ai, aj, ak, al, D, E, F, am, G, an, ao, H int32
	var ap, I, J, aq, K, ar, r, as, s, at, L, N, O, au, e, av int32
	var aw, ax, ay, P, az, aA, aB, aC, d, h, Q, R, aD, l, t, S int32
	var u, aE, f, v, T, U, aF, w, aG, V, aH, x, aI, W, X, aJ int32
	var i, aK, aL, aM, aN, y, Y, aO, aP, aQ, aR, aS, aT, z, Z, A int32
	var aU, B, aV, aW, aX, aa, ab, aY, aZ, a0, ac, a1, n, a2, a3, ad int32
	var a4, a5, a6, a7, ae, a8, a9, ba, bb, af, bc, bd, be, bf, bg, g int32
	var bh, bi, bj int32
	var j, bk, C, o, p, q int64
	ag = m.G0
	b = ag - 96
	m.G0 = b
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	if j&-4294967296 != -498216206336 {
		C = j
		goto f
	}
	bk = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	if j == bk|-498216206336 {
		C = j
		goto f
	}
	k = base.I32_wrap_i64(j)
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+6)))
	if ak&2 != 0 {
		goto k
	}
	F = k
l:
	C = base.I64_extend_i32_u(F) | -498216206336
f:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	G = am + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	an = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	H = base.B2i32(uint32(ao) <= uint32(G))
	if H == 0 {
		goto m
	}
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if I != 0 {
		goto o
	}
p:
	r = 1
g:
	if H == 0 {
		goto q
	}
r:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1304)))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+1304)) = uint8(L)
	N = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 135, N, L)
	a = m.M
	c = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(O < 2)|base.B2i32(O == 3) == 0 {
		goto s
	}
t:
	*(*uint8)(unsafe.Add(a, uint32(s)+1304)) = uint8(at)
	g = N
b:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bh - 1
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	m.G0 = b + 96
	m.StepsLeft = c
	return g
k:
	al = *(*int32)(unsafe.Add(a, uint32(k+56)))
	D = *(*int32)(unsafe.Add(a, uint32(al)+840))
	if D != 0 {
		goto u
	}
	E = k
v:
	F = E
	goto l
u:
	E = D
	goto v
h:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25436380
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if av == 0 {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	m.StepsLeft = c - 1
	P = m.T0[ay].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, e, l0, l1, l2, 2, 1, b+29)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(P)
	if P != 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if az&1 != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 1 < aA {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aB == 2 {
		goto x
	}
	aC = m.G0
	d = aC - 32
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = h & 7
	if Q == 0 {
		goto y
	}
	R = 1
	if h&R != 0 {
		o = base.I64_extend_i32_u(int32(uint32(h)>>(uint(R)%32))) | -541165879296
		goto c
	}
	if Q != 4 {
		o = -523986010112
		goto c
	}
	o = base.I64_extend_i32_u(h&-8) | -485331304448
c:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aD
	m.StepsLeft = c - 1
	l = Fn6046(m, l0, d+8)
	a = m.M
	c = m.StepsLeft
	t = 0
	if l == t {
		i = t
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if S&16 == 0 {
		goto z
	}
	f = l
	v = S
A:
	T = f + 8
	U = v & 64
	if v&1024 != 0 {
		goto B
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if U != 0 {
		goto C
	}
	x = aH
D:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x + aI<<1
	W = d + 28
	m.StepsLeft = c - 1
	Fn6418(m, W, l0, d+20)
	a = m.M
	c = m.StepsLeft
	X = W
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	i = aJ
i:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	m.G0 = d + 32
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	m.StepsLeft = c - 1
	Fn11038(m, l0, 125, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, i)
	a = m.M
	c = m.StepsLeft
a:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if aM == 0 {
		goto F
	}
	y = b + 16
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Y&7 != 4 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Y&-8)+4))
	if aO != -3 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+64))
	m.StepsLeft = c - 1
	aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	if aR == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0 + 12
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 84
	if z == 0 {
		goto G
	}
	A = b + 92
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 32 | 4
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25377396
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	B = b + 48
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if aa != 0 {
		goto H
	}
I:
	m.StepsLeft = c - 1
	aY = Fn7007(m, l0, A, l2, B)
	a = m.M
	c = m.StepsLeft
	if aY != 0 {
		goto j
	}
	n = 0
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	ad = n
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	g = ad
	goto b
m:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(ap) < uint32(b) {
		goto h
	}
	goto n
o:
	J = 2
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	K = *(*int32)(unsafe.Add(a, uint32(aq)+568))
	if K == 0 {
		r = J
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(I)+296))
	if ar != K {
		r = J
		goto g
	}
	goto p
q:
	as = *(*int32)(unsafe.Add(a, uint32(l0+92+r<<2)))
	if uint32(as) < uint32(b) {
		goto h
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto t
w:
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aw)
	goto a
x:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto a
y:
	o = base.I64_extend_i32_u(h) | -489626271744
	goto c
z:
	m.StepsLeft = c - 1
	u = Fn5955(m, l, l0)
	a = m.M
	c = m.StepsLeft
	if u == 0 {
		i = t
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	f = u
	v = aE
	goto A
B:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if U != 0 {
		goto K
	}
	w = aF
L:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w + aG
	V = d + 28
	m.StepsLeft = c - 1
	Fn6424(m, V, l0, d+20)
	a = m.M
	c = m.StepsLeft
	X = V
	goto E
K:
	w = T
	goto L
C:
	x = T
	goto D
F:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if aN != 1 {
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	g = 1
	goto b
d:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a6 == 1 {
		goto M
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+60))
	m.StepsLeft = c - 1
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, e, l0, l1, l2, l3, y, l5)
	a = m.M
	c = m.StepsLeft
	g = bg
	goto b
G:
	Z = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 40, Z, 1)
	a = m.M
	c = m.StepsLeft
	ad = Z
	goto J
j:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if a0 == 0 {
		goto N
	}
	m.StepsLeft = c - 1
	a1 = Fn5006(m, l0, A, l2, l3, y, B, l5)
	a = m.M
	c = m.StepsLeft
	n = a1
	goto e
O:
	m.StepsLeft = c - 1
	aZ = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, A, l2, B)
	a = m.M
	c = m.StepsLeft
	if aZ != 0 {
		goto j
	}
	n = 0
	goto e
H:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if ab != 0 {
		goto O
	}
	goto I
N:
	ac = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 40, ac, 1)
	a = m.M
	c = m.StepsLeft
	n = ac
	goto e
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 32 | 4
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25377396
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	ae = b + 48
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	m.StepsLeft = c - 1
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, l0, l1, l2, ae)
	a = m.M
	c = m.StepsLeft
	if ba != 0 {
		goto P
	}
	af = 0
Q:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	g = af
	goto b
P:
	m.StepsLeft = c - 1
	bb = Fn5006(m, l0, l1, l2, l3, y, ae, l5)
	a = m.M
	c = m.StepsLeft
	af = bb
	goto Q
}
func Fn5381(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, x, bG, d, y, bH, I, as, at, bI, au, av, bJ, J, bK int32
	var z, aw, K, ax, ay, bL, bM, az, bN, bO, bP, bQ, i, bR, L, aA int32
	var aB, bS, aC, bT, N, aD, aE, bU, bV, aF, aG, bW, E, O, aH, bX int32
	var P, bY, j, aI, bZ, b0, b1, Q, R, A, b2, S, B, b3, T, aJ int32
	var aK, b4, aL, aM, b5, b6, b7, k, aN, b8, aO, aP, l, aQ, b9, ca int32
	var aR, cb, cc, aS, aT, aU, aV, aW, U, cd, V, W, ce, aX, X, aY int32
	var aZ, a0, a1, cf, Y, Z, a2, cg, e, F, ch, a3, a4, ci, C, cj int32
	var aa, D, ck, ab, a5, a6, cl, a7, a8, cm, cn, co, c, cp, cq, a9 int32
	var G, q, cr, ba, bb, cs, bc, bd, ct, be, bf, bg, ac, bh, n, cu int32
	var ad, ae, o, af, cv, H, ag, p, f, bi, cw, ah, bj, ai, aj, bk int32
	var cx, bl, bm, ak, bn, bo, r, s, bp, cy, bq, cz, al, cA, cB, br int32
	var bs, bt, cC, am, bu, an, ao, bv, cD, bw, bx, ap, by, bz, t, u int32
	var bA, cE, bB, cF, aq, cG, cH, bC, bD, v int32
	var bE, cI, ar, bF, w int64
	_ = b8
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		v = g
		goto a
	}
	if l2 == 0 {
		goto n
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bZ&8 != 0 {
		goto o
	}
	if uint64(l2) <= 64 {
		goto p
	}
	if 1048575 < uint64(l2) {
		v = g
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(h) < 3 {
		goto q
	}
	V = cd
r:
	if V != 0 {
		goto s
	}
	W = 4
t:
	ce = *(*int32)(unsafe.Add(a, uint32(W+h<<2-4)))
	if uint64(base.I64_extend_i32_u(h<<5-base.I32_clz(ce))) <= uint64(l2) {
		v = g
		goto a
	}
	aX = base.I32_wrap_i64(l2)
	X = int32(uint32(aX-1) >> 5)
	if uint32(X) < uint32(h) {
		goto u
	}
e:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return v
n:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1313)))
	if bG != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	bY = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	j = bY
f:
	if j == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	aI = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(aI))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aI
	m.StepsLeft = b
	return j
v:
	d = x + 1424
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	as = I + 24
	if uint32(as) <= uint32(bH) {
		goto x
	}
	J = 1
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	aw = Fn3680(m, z)
	a = m.M
	b = m.StepsLeft
	if aw == 99 {
		goto y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if bN != 0 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, bO+832, aw)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, _consts[35]))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bK+bP))))
	if bQ != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	aA = L + 8
	aB = L + 24
	if uint32(aB) <= uint32(bR) {
		goto z
	}
	m.StepsLeft = b - 1
	bT = Fn3680(m, i)
	a = m.M
	b = m.StepsLeft
	if bT != 99 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = N + 8
	aE = N + 24
	bU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(bU) < uint32(aE) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	*(*int32)(unsafe.Add(a, uint32(N))) = J | d
	bV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aF = bV + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aF
	if aF != 200 {
		E = aD
		goto d
	}
	aG = aD
A:
	O = i
	aH = aG
B:
	bX = *(*int32)(unsafe.Add(a, uint32(O)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(O)+156)) = d
	P = aH
k:
	j = P
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(y))) = as
	at = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = d | at
	bI = *(*int32)(unsafe.Add(a, uint32(x)+1440))
	au = bI + at
	*(*int32)(unsafe.Add(a, uint32(x)+1440)) = au
	av = I + 8
	if au != 200 {
		j = av
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+156))
	*(*int32)(unsafe.Add(a, uint32(x)+1432)) = bJ
	*(*int32)(unsafe.Add(a, uint32(y)+156)) = d
	j = av
	goto f
d:
	P = E
	goto k
y:
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	ax = K + 8
	ay = K + 24
	bL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(bL) < uint32(ay) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	*(*int32)(unsafe.Add(a, uint32(K))) = J | d
	bM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = bM + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = az
	if az != 200 {
		E = ax
		goto d
	}
	O = z
	aH = ax
	goto B
C:
	P = 0
	goto k
c:
	m.StepsLeft = b - 1
	bW = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	E = bW
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	*(*int32)(unsafe.Add(a, uint32(L))) = J | d
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aC = bS + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aC
	if aC == 200 {
		aG = aA
		goto A
	}
	E = aA
	goto d
w:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	b0 = Fn5380(m, l0, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	v = b0
	goto a
p:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(h) < 3 {
		goto D
	}
	Q = b1
E:
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(Q))))
	if h != 1 {
		goto F
	}
	ar = bE
G:
	bF = int64(base.Ui64(int64(-1)) >> (uint(64-l2) % 64))
	if base.B2i32(uint32(h) <= 2)&base.B2i32(uint64(ar) <= uint64(bF)) != 0 {
		v = g
		goto a
	}
	w = bF & ar
	R = 0
	if w == 0 {
		goto H
	}
	b8 = base.B2i32(uint64(w) < 4294967296)
	if uint64(w) < 4294967296 {
		goto I
	}
	aO = 2
J:
	aP = 0
	m.StepsLeft = b - 1
	l = Fn5350(m, l0, aO, aP, R)
	a = m.M
	b = m.StepsLeft
	if l == aP {
		aW = R
		goto K
	}
	aQ = l + 8
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(ca) < 3 {
		goto L
	}
	aR = b9
M:
	*(*uint32)(unsafe.Add(a, uint32(aR))) = uint32(w)
	if uint64(w) < 4294967296 {
		goto N
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(cc) < 3 {
		goto O
	}
	aS = cb
P:
	aT = aS
	aU = base.I32_wrap_i64(int64(uint64(w) >> 32))
	aV = l
Q:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aU
	aW = aV
K:
	U = aW
l:
	m.StepsLeft = b
	return U
D:
	Q = g + 8
	goto E
F:
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(Q)+4)))
	ar = cI<<32 | bE
	goto G
H:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1313)))
	if uint32(R) < uint32(b2) {
		goto R
	}
	m.StepsLeft = b - 1
	b7 = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	k = b7
g:
	if k == 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	aN = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(aN))
	aT = k
	aU = aN
	aV = k
	goto Q
R:
	S = A + 1424
	B = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	aJ = T + 24
	if !(uint32(aJ) <= uint32(b3)) {
		m.StepsLeft = b - 1
		b6 = Fn3395(m, l0, 1, 42, 16, S)
		a = m.M
		b = m.StepsLeft
		k = b6
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = S | aK
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+1440))
	aL = b4 + aK
	*(*int32)(unsafe.Add(a, uint32(A)+1440)) = aL
	aM = T + 8
	if aL != 200 {
		k = aM
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+156))
	*(*int32)(unsafe.Add(a, uint32(A)+1432)) = b5
	*(*int32)(unsafe.Add(a, uint32(B)+156)) = S
	k = aM
	goto g
S:
	U = 0
	goto l
I:
	aO = 1
	goto J
L:
	aR = aQ
	goto M
N:
	U = l
	goto l
O:
	aS = aQ
	goto P
q:
	V = g + 8
	goto r
s:
	W = V
	goto t
u:
	aY = 0
	aZ = X + 1
	a0 = int32(base.Ui32(int32(-1)) >> (uint(aY-aX) % 32))
	a1 = W + X<<2
	cf = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a0&cf != 0 {
		e = aZ
		F = a0
		goto m
	}
	Y = aZ
	Z = a1 - 4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 1 {
		goto U
	}
	a2 = Y - 1
	cg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cg == 0 {
		Y = a2
		Z = Z - 4
		goto T
	}
	e = a2
	F = -1
m:
	if 32769 <= uint32(e) {
		goto V
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1313)))
	if 0 < uint32(cj) {
		goto W
	}
	m.StepsLeft = b - 1
	co = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	c = co
h:
	if c != 0 {
		goto X
	}
Y:
	bh = 0
Z:
	n = bh
i:
	if n == 0 {
		v = aY
		goto a
	}
	if e == 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(ad) < 3 {
		goto aa
	}
	ae = cu
ab:
	if ae != 0 {
		goto ac
	}
	o = 4
ad:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(af)+8))
	H = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if uint32(H) < 3 {
		goto ae
	}
	ag = cv
af:
	if ag != 0 {
		goto ag
	}
	p = 4
ah:
	f = e - 1
	if uint32(ad) < uint32(H) {
		goto ai
	}
	if uint32(H) <= uint32(f) {
		goto e
	}
	bt = f << 2
	cC = *(*int32)(unsafe.Add(a, uint32(bt+p)))
	*(*int32)(unsafe.Add(a, uint32(o+bt))) = cC & F
	if f == 0 {
		goto b
	}
	am = f & 3
	if am != 0 {
		goto aj
	}
	ap = f
ak:
	if uint32(e-2) < 3 {
		goto b
	}
	by = ap<<2 - 16
	bz = ap
	t = by + o
	u = p + by
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = 12
	cE = *(*int32)(unsafe.Add(a, uint32(u+bA)))
	*(*int32)(unsafe.Add(a, uint32(t+bA))) = cE
	bB = 8
	cF = *(*int32)(unsafe.Add(a, uint32(u+bB)))
	*(*int32)(unsafe.Add(a, uint32(t+bB))) = cF
	aq = 4
	cG = *(*int32)(unsafe.Add(a, uint32(u+aq)))
	*(*int32)(unsafe.Add(a, uint32(t+aq))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cH
	bC = 16
	bD = bz - aq
	if bD != 0 {
		bz = bD
		t = t - bC
		u = u - bC
		goto al
	}
b:
	m.StepsLeft = b
	return n
U:
	e = 0
	F = -1
	goto m
V:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ch + a3
	a4 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, a4)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ci - a3
	n = a4
	goto i
W:
	aa = C + 1424
	D = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ck = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	a5 = ab + 24
	if !(uint32(a5) <= uint32(ck)) {
		m.StepsLeft = b - 1
		cn = Fn3395(m, l0, 1, 42, 16, aa)
		a = m.M
		b = m.StepsLeft
		c = cn
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a5
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa | a6
	cl = *(*int32)(unsafe.Add(a, uint32(C)+1440))
	a7 = cl + a6
	*(*int32)(unsafe.Add(a, uint32(C)+1440)) = a7
	a8 = ab + 8
	if a7 != 200 {
		c = a8
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(D)+156))
	*(*int32)(unsafe.Add(a, uint32(C)+1432)) = cm
	*(*int32)(unsafe.Add(a, uint32(D)+156)) = aa
	c = a8
	goto h
X:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	cp = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(cp))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if uint32(e) < 3 {
		bh = c
		goto Z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a9 = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	G = (e<<2 + 7) & 524280
	if base.B2i32(a9 == 0)|base.B2i32(1024 < uint32(G)) != 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	bb = ba + G
	if uint32(cr) < uint32(bb) {
		goto am
	}
	be = ba
	bf = bb
an:
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = be
	n = c
	goto i
j:
	m.StepsLeft = b - 1
	bg = Fn3406(m, cq+996, G, base.B2i32(a9 != 0))
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(ac))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	goto Y
am:
	m.StepsLeft = b - 1
	cs = Fn3680(m, q)
	a = m.M
	b = m.StepsLeft
	if cs != 99 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	bd = bc + G
	ct = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(ct) < uint32(bd) {
		goto j
	}
	be = bc
	bf = bd
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bg
	n = c
	goto i
aa:
	ae = n + 8
	goto ab
ac:
	o = ae
	goto ad
ae:
	ag = af + 8
	goto af
ag:
	p = ag
	goto ah
ai:
	if uint32(H) <= uint32(f) {
		goto e
	}
	if uint32(ad) <= uint32(f) {
		goto e
	}
	bi = f << 2
	cw = *(*int32)(unsafe.Add(a, uint32(bi+p)))
	*(*int32)(unsafe.Add(a, uint32(o+bi))) = cw & F
	if f == 0 {
		goto b
	}
	ah = f & 3
	if ah != 0 {
		goto ap
	}
	ak = f
aq:
	if uint32(e-2) < 3 {
		goto b
	}
	bn = ak<<2 - 16
	bo = ak
	r = bn + o
	s = p + bn
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = 12
	cy = *(*int32)(unsafe.Add(a, uint32(s+bp)))
	*(*int32)(unsafe.Add(a, uint32(r+bp))) = cy
	bq = 8
	cz = *(*int32)(unsafe.Add(a, uint32(s+bq)))
	*(*int32)(unsafe.Add(a, uint32(r+bq))) = cz
	al = 4
	cA = *(*int32)(unsafe.Add(a, uint32(s+al)))
	*(*int32)(unsafe.Add(a, uint32(r+al))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cB
	br = 16
	bs = bo - al
	if bs != 0 {
		bo = bs
		r = r - br
		s = s - br
		goto ar
	}
	goto b
ap:
	bj = e<<2 - 8
	ai = bj + o
	aj = p + bj
	bk = ah
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = cx
	bl = 4
	bm = bk - 1
	if bm != 0 {
		ai = ai - bl
		aj = aj - bl
		bk = bm
		goto as
	}
	ak = ah ^ -1 + e
	goto aq
aj:
	bu = e<<2 - 8
	an = bu + o
	ao = p + bu
	bv = am
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = cD
	bw = 4
	bx = bv - 1
	if bx != 0 {
		an = an - bw
		ao = ao - bw
		bv = bx
		goto at
	}
	ap = am ^ -1 + e
	goto ak
}
func Fn5544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, e, b, ax, D, u, ay, k, E, az, g, aA, aB, aC, aD, aE int32
	var r, aF, d, aG, F, aH, aI, aJ, aK, aL, aM, G, aN, aO, H, aP int32
	var aQ, aR, aS, I, J, K, i, l, aT, aU, L, aV, aW, aX, N, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, v, a6, a7, a8, a9, ba, bb, n, bc int32
	var bd, w, O, be, bf, j, o, bg, bh, P, bi, bj, bk, Q, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, R, S, bu, bv, bw, bx, by, T, f int32
	var s, bz, U, bA, bB, bC, bD, bE, V, bF, W, X, Y, bG, bH, Z int32
	var bI, aa, ab, x, y, bJ, h, bK, ac, z, ad, ae, af, A, bL, bM int32
	var ag, bN, bO, ah, bP, bQ, bR, bS, ai, B, bT, bU, bV, aj, ak, bW int32
	var bX, bY, bZ, C, al, am, b0, b1, an, ao, b2, ap, aq, ar, b3, b4 int32
	var t, b5, b6 int32
	var as, at, p, au, av, aw int64
	_ = bT
	q = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	ax = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	D = e + -52
	m.StepsLeft = c - 1
	u = Fn6851(m, l0, 25457472, l2, D)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -36
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	if u == q {
		t = q
		goto e
	}
	k = e + -28
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if az&15 == 0 {
		goto i
	}
j:
	by = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if by != 1 {
		p = -541165879296
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if f == 0 {
		goto a
	}
	s = f & -1048576
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	if bz != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)+32))
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if bA != 0 {
		goto k
	}
	V = s - -64
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V+int32(uint32(f)>>6)&16380-256)))))
	W = int32(uint32(f) >> 3)
	if int32(uint32(bF)>>(uint(W)%32))&1 != 0 {
		goto a
	}
	X = 1
	Y = W&131071 + X
	bG = 0
	bH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V+int32(uint32(Y)>>3)&32764-256)))))
	if int32(uint32(bH)>>(uint(Y)%32))&X == bG {
		goto a
	}
	Z = 7
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(bI<<2)+uint32(_consts[7])))
	if uint32(Z) <= uint32(aa) {
		goto l
	}
	ab = aa
m:
	x = f | ab
	y = 0
	bJ = m.G0
	h = bJ - 16
	m.G0 = h
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(y)
	bK = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bK+172)))
	if ac != 0 {
		goto n
	}
	af = y
o:
	A = x & -1048576
	bL = *(*int32)(unsafe.Add(a, uint32(A)))
	if bL == 0 {
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x&-8-8)))
	ag = bM & -4
q:
	bN = *(*int32)(unsafe.Add(a, uint32(ag)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	if bO != 1 {
		goto r
	}
	ai = af
s:
	if ai == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if B == 0 {
		goto f
	}
	bT = 8
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+8))))
	bV = bU - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+8)), uint32(bV))
f:
	m.G0 = h + 16
a:
	as = -541165879040
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ak == 0 {
		p = as
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(T)+72))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+56)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+88))
	if ak == bY {
		p = as
		goto b
	}
	at = -541165879296
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	C = *(*int32)(unsafe.Add(a, uint32(bZ)))
	al = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if al&262144 != 0 {
		p = at
		goto b
	}
	am = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	an = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ao = 31
	m.StepsLeft = c - 1
	b2 = Fn5878(m, l0, k, al|262144, b1, int32(uint32(an)>>6)&(an<<27>>(uint(ao)%32))&ao)
	a = m.M
	c = m.StepsLeft
	if b2 == am {
		t = am
		goto e
	}
	p = at
b:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aq = ap + 32
	au = -541165879296
	av = *(*int64)(unsafe.Add(a, uint32(aq)))
	if av&-4294967296 != au {
		goto t
	}
	aw = av & 4294967039
u:
	*(*int64)(unsafe.Add(a, uint32(aq))) = p | aw
	t = ap
e:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	m.G0 = b - -64
	m.StepsLeft = c
	return t
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	t = 0
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	g = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + -12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 48
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+1000))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	r = 0
	aF = m.G0
	d = aF - 32
	m.G0 = d
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + 44
	aI = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM & 15
	G = d + 24
	m.StepsLeft = c - 1
	aN = Fn5464(m, l0, G, d+12, e+-44, 4, r, d+28)
	a = m.M
	c = m.StepsLeft
	if aN == r {
		v = r
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	aQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	I = 0
	m.StepsLeft = c - 1
	J = Fn5880(m, l0, aP, int32(uint32(aQ)>>6)&31, G, aR, aS, I)
	a = m.M
	c = m.StepsLeft
	if J == I {
		v = r
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	if i == 0 {
		goto c
	}
	l = i & -1048576
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if aT == 0 {
		goto v
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i-8)))
	L = aU & -4
w:
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV)+8))))
	if aW == 0 {
		goto c
	}
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(aX)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if aY == 1 {
		goto x
	}
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, a3, i, a5)
	a = m.M
	c = m.StepsLeft
c:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K))), uint32(J))
	v = 1
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	m.G0 = d + 32
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	if v == 0 {
		goto z
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	n = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	w = *(*int32)(unsafe.Add(a, uint32(bd+56)))
	O = *(*int32)(unsafe.Add(a, uint32(w)+92))
	if O != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e + -24
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	if n == 0 {
		ar = R
		goto g
	}
	S = e + -16
B:
	m.StepsLeft = c - 1
	Fn5903(m, l0, S)
	a = m.M
	c = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	goto j
v:
	L = l + 32
	goto w
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+68))
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+172)))
	if a0 != a2 {
		goto c
	}
	goto y
z:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = ba
	goto g
A:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if O == bf {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e + -24
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt
	S = e + -16
	goto B
C:
	j = *(*int32)(unsafe.Add(a, uint32(w)+916))
	if j == 0 {
		goto d
	}
	o = j & -1048576
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if bg == 0 {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j-8)))
	P = bh & -4
F:
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)+8))))
	if bj == 0 {
		goto d
	}
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(bk)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+32))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if bl == 1 {
		goto G
	}
H:
	bq = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(br<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, bq, j, bs)
	a = m.M
	c = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(w)+916)) = n
	goto D
E:
	P = o + 32
	goto F
G:
	bm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+68))
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo+172)))
	if bn != bp {
		goto d
	}
	goto H
k:
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(bB)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, bC, f, bE)
	a = m.M
	c = m.StepsLeft
	goto a
l:
	ab = Z
	goto m
n:
	z = *(*int32)(unsafe.Add(a, uint32(ac)+76))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	if z != 0 {
		goto I
	}
J:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(ae)
	af = ae
	goto o
I:
	ad = 0
	m.StepsLeft = c - 1
	Fn1154(m, z, 8495374, ad, h+8, 31, ad)
	a = m.M
	c = m.StepsLeft
	goto J
K:
	aj = 0
	m.StepsLeft = c - 1
	Fn10874(m, aj, aj)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ag = A + 32
	goto q
r:
	ah = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ah)+3444))
	if bP == 0 {
		goto K
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ah)+3440))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.StepsLeft = c - 1
	Fn3524(m, bR, x)
	a = m.M
	c = m.StepsLeft
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	ai = bS
	goto s
t:
	aw = au
	goto u
}
func Fn5776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, B, bd, be, w, ar, C, bf, as, at, t, x, bg, D, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, E, au, br, y, bs, F, bt int32
	var k, av, bu, bv, bw, G, bx, aw, by, bz, bA, bB, bC, bD, bE, bF int32
	var c, z, i, ax, H, l, ay, bG, bH, az, I, J, K, aA, bI, bJ int32
	var bK, bL, bM, L, bN, n, aB, bO, bP, bQ, N, bR, aC, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, d, O, P, u, aD, Q, o, aE, b0, b1, aF int32
	var R, S, T, aG, b2, b3, b4, b5, b6, U, b7, p, aH, b8, b9, ca int32
	var V, cb, aI, cc, cd, ce, cf, cg, ch, ci, cj, e, A, j, aJ, W int32
	var q, aK, ck, cl, aL, X, Y, Z, aM, cm, cn, co, cp, cq, aa, cr int32
	var r, aN, cs, ct, cu, ab, cv, aO, cw, cx, cy, cz, cA, cB, cC, cD int32
	var f, ac, ad, v, aP, ae, s, aQ, cE, cF, aR, af, ag, ah, aS, cG int32
	var cH, cI, cJ, cK, aT, aU, aV, ai, aj, cL, aW, ak, al, aX, am, aY int32
	var aZ int32
	var a0, a1, a2, a3, a4, an, a5, a6, ao, ap, a7, a8, aq, a9, ba, bb int64
	var bc, cM, cN int64
	switch l1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	a0 = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if a0&-4294967296 == -498216206336 {
		goto t
	}
	aY = 1
u:
	aZ = aY
v:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aZ) | -515396075520
	m.StepsLeft = b
	return 1
s:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
t:
	B = base.I32_wrap_i64(a0)
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	if bd&1 != 0 {
		goto w
	}
	w = B
x:
	ar = 32
	a1 = *(*int64)(unsafe.Add(a, uint32(h+ar)))
	C = base.I32_wrap_i64(a1)
	bf = *(*int32)(unsafe.Add(a, uint32(w+ar)))
	if uint32(bf) <= uint32(C) {
		goto y
	}
	E = 24
	au = w + E
	br = *(*int32)(unsafe.Add(a, uint32(au)))
	y = br + C*E
	bs = *(*int32)(unsafe.Add(a, uint32(h+E)))
	switch bs {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
a:
	aT = 32
	aU = h + aT
	a9 = 1
	ba = a1 + a9
	bb = 4294967295
	bc = -541165879296
	*(*int64)(unsafe.Add(a, uint32(aU))) = ba&bb | bc
	aV = h + 40
	cM = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = (cM+a9)&bb | bc
	ai = base.I32_wrap_i64(ba)
	aj = *(*int32)(unsafe.Add(a, uint32(w+aT)))
	if uint32(aj) <= uint32(ai) {
		am = ai
		goto p
	}
	cL = *(*int32)(unsafe.Add(a, uint32(au)))
	aW = 24
	ak = ai
	al = cL + C*aW + aW
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int64)(unsafe.Add(a, uint32(al)))
	if cN != -506806140922 {
		am = ak
		goto p
	}
	aX = ak + 1
	if aj != aX {
		ak = aX
		al = al + 24
		goto C
	}
	am = aj
p:
	*(*int64)(unsafe.Add(a, uint32(aU))) = base.I64_extend_i32_u(am) | -541165879296
	aY = 0
	goto u
w:
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	w = be & -8
	goto x
y:
	a2 = *(*int64)(unsafe.Add(a, uint32(h+48)))
	a3 = *(*int64)(unsafe.Add(a, uint32(h+56)))
	*(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(a2)))) = a3 & 4294967295
	as = base.I32_wrap_i64(a3)
	if as != 0 {
		goto D
	}
E:
	at = h + 16
	a4 = *(*int64)(unsafe.Add(a, uint32(at)))
	if uint64(a4) < 18446743571198377984 {
		goto b
	}
	t = base.I32_wrap_i64(a4)
	x = t & -1048576
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	if bg != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(x)+32))
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+8))))
	if bh == 0 {
		goto b
	}
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(t)>>6)&16380-192)))))
	if int32(uint32(bi)>>(uint(int32(uint32(t)>>3))%32))&1 != 0 {
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if bj == 1 {
		goto F
	}
G:
	bo = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(t&-4096)+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bo, t, bq)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(at))) = -523986010112
	aZ = 1
	goto v
D:
	*(*int64)(unsafe.Add(a, uint32(as+48))) = a2 & 4294967295
	goto E
F:
	bk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+68))
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm+172)))
	if bl != bn {
		goto b
	}
	goto G
B:
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(U-16)))
	ap = *(*int64)(unsafe.Add(a, uint32(y)))
	a7 = *(*int64)(unsafe.Add(a, uint32(U)))
	if uint64(a7) < 18446743571198377984 {
		goto c
	}
	p = base.I32_wrap_i64(a7)
	aH = p & -1048576
	b8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if b8 != 0 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aH)+32))
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b9)+8))))
	if ca == 0 {
		goto c
	}
	V = p & -1048576
	cb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V|int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(cb)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(V)+32))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+16)))
	if cc == 1 {
		goto H
	}
I:
	ch = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, ch, p, cj)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(U))) = ap
	if uint64(ap) < 18446743571198377984 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ap)&-1048576)))
	if e == 0 {
		goto g
	}
	A = 1
	j = int32(uint32(b7) >> 21)
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+188))
	W = g | A
	if aJ != W {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(j) < uint32(q) {
		goto J
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aL = cl + q
	if uint32(aL) < uint32(j) {
		goto h
	}
	X = j + A
	Y = aL
K:
	if uint32(j) < uint32(q) {
		goto L
	}
	Z = q
M:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = Z
	if uint32(X) < uint32(Y) {
		goto N
	}
	aM = X
O:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = aM - Z
g:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aa-16)))
	a8 = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if uint64(a8) < 18446743571198377984 {
		goto d
	}
	r = base.I32_wrap_i64(a8)
	aN = r & -1048576
	cs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cs != 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aN)+32))
	cu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ct)+8))))
	if cu == 0 {
		goto d
	}
	ab = r & -1048576
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab|int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(cv)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+16)))
	if cw == 1 {
		goto P
	}
Q:
	cB = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, cB, r, cD)
	a = m.M
	b = m.StepsLeft
d:
	aq = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = aq
	if uint64(aq) < 18446743571198377984 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aq)&-1048576)))
	if f == 0 {
		goto a
	}
	ac = 1
	ad = int32(uint32(cr) >> 21)
	v = ad + ac
	aP = *(*int32)(unsafe.Add(a, uint32(f)+188))
	ae = g | ac
	if aP != ae {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(v) < uint32(s) {
		goto R
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aR = cF + s
	if uint32(aR) < uint32(v) {
		goto i
	}
	af = ad + 2
	ag = aR
S:
	if uint32(v) < uint32(s) {
		goto T
	}
	ah = s
U:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = ah
	if uint32(af) < uint32(ag) {
		goto V
	}
	aS = af
W:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aS - ah
X:
	goto a
A:
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(L-16)))
	a6 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if uint64(a6) < 18446743571198377984 {
		goto e
	}
	n = base.I32_wrap_i64(a6)
	aB = n & -1048576
	bO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bO != 0 {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bP)+8))))
	if bQ == 0 {
		goto e
	}
	N = n & -1048576
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N|int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(bR)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(N)+32))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	if bS == 1 {
		goto Y
	}
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bX, n, bZ)
	a = m.M
	b = m.StepsLeft
e:
	ao = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = ao
	if uint64(ao) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ao)&-1048576)))
	if d == 0 {
		goto a
	}
	O = 1
	P = int32(uint32(bN) >> 21)
	u = P + O
	aD = *(*int32)(unsafe.Add(a, uint32(d)+188))
	Q = g | O
	if aD != Q {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(u) < uint32(o) {
		goto aa
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	aF = b1 + o
	if uint32(aF) < uint32(u) {
		goto j
	}
	R = P + 2
	S = aF
ab:
	if uint32(u) < uint32(o) {
		goto ac
	}
	T = o
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = T
	if uint32(R) < uint32(S) {
		goto ae
	}
	aG = R
af:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aG - T
ag:
	goto a
z:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(F-16)))
	an = *(*int64)(unsafe.Add(a, uint32(y)))
	a5 = *(*int64)(unsafe.Add(a, uint32(F)))
	if uint64(a5) < 18446743571198377984 {
		goto f
	}
	k = base.I32_wrap_i64(a5)
	av = k & -1048576
	bu = *(*int32)(unsafe.Add(a, uint32(av)))
	if bu != 0 {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(av)+32))
	bw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bv)+8))))
	if bw == 0 {
		goto f
	}
	G = k & -1048576
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G|int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(bx)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(G)+32))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	if by == 1 {
		goto ah
	}
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bD, k, bF)
	a = m.M
	b = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(F))) = an
	if uint64(an) < 18446743571198377984 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(an)&-1048576)))
	if c == 0 {
		goto a
	}
	z = 1
	i = int32(uint32(bt) >> 21)
	ax = *(*int32)(unsafe.Add(a, uint32(c)+188))
	H = g | z
	if ax != H {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(i) < uint32(l) {
		goto aj
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+196))
	az = bH + l
	if uint32(az) < uint32(i) {
		goto k
	}
	I = i + z
	J = az
ak:
	if uint32(i) < uint32(l) {
		goto al
	}
	K = l
am:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = K
	if uint32(I) < uint32(J) {
		goto an
	}
	aA = I
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = aA - K
ap:
	goto a
ah:
	bz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+68))
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB+172)))
	if bA != bC {
		goto f
	}
	goto ai
k:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if bI != 1 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(H&-1048576)))
	if bJ != 0 {
		goto l
	}
	if ax != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = H
	bL = *(*int32)(unsafe.Add(a, uint32(c)+172))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(bL) < uint32(bM) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
l:
	goto ap
aj:
	ay = i + z
	if uint32(ay) < uint32(l) {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+196))
	I = ay
	J = bG + l
	goto ak
al:
	K = i
	goto am
an:
	aA = J
	goto ao
as:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	bK = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if bK == 0 {
		goto as
	}
	goto ar
Y:
	bT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+68))
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV+172)))
	if bU != bW {
		goto e
	}
	goto Z
j:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if b2 != 1 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Q&-1048576)))
	if b3 != 0 {
		goto m
	}
	if aD != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = Q
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(b5) < uint32(b6) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
m:
	goto ag
aa:
	aE = P + 2
	if uint32(aE) < uint32(o) {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	R = aE
	S = b0 + o
	goto ab
ac:
	T = u
	goto ad
ae:
	aG = S
	goto af
av:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	b4 = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if b4 == 0 {
		goto av
	}
	goto au
H:
	cd = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+68))
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf+172)))
	if ce != cg {
		goto c
	}
	goto I
h:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if cm != 1 {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, uint32(W&-1048576)))
	if cn != 0 {
		goto n
	}
	if aJ != 0 {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = W
	cp = *(*int32)(unsafe.Add(a, uint32(e)+172))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(cp) < uint32(cq) {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
n:
	goto g
J:
	aK = j + A
	if uint32(aK) < uint32(q) {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)+196))
	X = aK
	Y = ck + q
	goto K
L:
	Z = j
	goto M
N:
	aM = Y
	goto O
ay:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	co = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if co == 0 {
		goto ay
	}
	goto ax
P:
	cx = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+68))
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz+172)))
	if cy != cA {
		goto d
	}
	goto Q
i:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if cG != 1 {
		goto o
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ae&-1048576)))
	if cH != 0 {
		goto o
	}
	if aP != 0 {
		goto az
	}
q:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = ae
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+172))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(cJ) < uint32(cK) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
o:
	goto X
R:
	aQ = ad + 2
	if uint32(aQ) < uint32(s) {
		goto i
	}
	cE = *(*int32)(unsafe.Add(a, uint32(f)+196))
	af = aQ
	ag = cE + s
	goto S
T:
	ah = v
	goto U
V:
	aS = ag
	goto W
aA:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = b - 1
	cI = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if cI == 0 {
		goto aA
	}
	goto q
	goto q
}
func Fn5991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cy, k, aL, F, aM, aN, aO, aP, aQ, aR, aS, w, cz, e, x, cA int32
	var R, aT, cB, aU, aV, cC, S, cD, y, aW, T, aX, aY, cE, cF, aZ int32
	var cG, cH, cI, cJ, p, cK, U, a0, a1, cL, a2, cM, V, a3, a4, cN int32
	var cO, a5, a6, cP, G, W, a7, cQ, X, cR, q, z, cS, f, A, cT int32
	var Y, a8, cU, a9, ba, cV, Z, cW, B, bb, aa, bc, bd, cX, cY, be int32
	var cZ, c0, c1, c2, r, c3, ab, bf, bg, c4, bh, c5, ac, bi, bj, c6 int32
	var c7, bk, bl, c8, H, ad, bm, c9, ae, da, i, db, dc, C, dd, af int32
	var D, de, ag, bn, df, bo, bp, dg, dh, di, d, t, I, dj, bq, dk int32
	var ah, ai, br, bs, dl, dm, aj, dn, c, u, bt, bu, do, v, J, ak int32
	var bv, K, E, bw, al, am, bx, by, bz, an, ao, bA, bB, L, dp, bC int32
	var ap, dq, bD, bE, bF, dr, ds, dt, bG, du, bH, dv, dw, dx, dy, dz int32
	var aq, bI, dA, dB, dC, ar, dD, dE, dF, g, dG, h, bJ, bK, dH, bL int32
	var dI, bM, as, at, bN, au, bO, bP, dJ, dK, bQ, bR, bS, bT, bU, av int32
	var bV, bW, N, bX, bY, O, aw, bZ, b0, ax, b1, b2, b3, ay, b4, az int32
	var aA, aB, dL, b5, b6, b7, b8, b9, dM, ca, cb, dN, dO, cc, dP, cd int32
	var dQ, ce, dR, dS, dT, dU, dV, aC, cf, dW, dX, dY, aD, dZ, d0, d1 int32
	var d2, d3, d4, l, d5, d6, d7, d8, cg, ch, d9, ci, cj, aE, n, ea int32
	var eb, aF, ec, ed, ee, ck, cl, ef, aG, eg, eh, ei, cm, P, ej, cn int32
	var aH, co, aI, cp, aJ, cq, ek, cr, cs, ct, cu, j, el, s, em, en int32
	var eo, ep, eq, er, es, cv, et, eu, ev, ew, ex, aK, ey, ez, cw, o int32
	var cx, eA, Q, eB int32
	var eC, eD, eE, eF, eG, eH int64
	_, _, _, _, _, _, _, _ = dD, dZ, d5, d6, d7, ej, et, ey
	cy = m.G0
	k = cy - 16
	m.G0 = k
	if uint32(l2) <= 12 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l0 + 36
	C = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1312)))
	if uint32(l3) < uint32(dd) {
		goto w
	}
	m.StepsLeft = b - 1
	di = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	d = di
h:
	if d != 0 {
		goto x
	}
y:
	if d == 0 {
		goto z
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if dm != 0 {
		goto A
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	d5 = 48
	d6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	d7 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l)+48)), base.Ui32(d4<<1)))
	d8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	cg = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if uint32(d8) < uint32(cg) {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ch)+968))
	if d9 != 0 {
		goto a
	}
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if cj == -1 {
		goto B
	}
	aE = cj
C:
	if uint32(ci) < uint32(aE) {
		goto a
	}
	n = ch + 832
	ea = 5
	eb = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(eb+172)))
	ec = *(*int32)(unsafe.Add(a, uint32(aF)+112))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+968))
	if ed != 0 {
		goto a
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	ck = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+2349)) = uint16(ck)
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2348)) = uint8(cl)
	*(*uint8)(unsafe.Add(a, uint32(n)+2351)) = uint8(ck)
	*(*int64)(unsafe.Add(a, uint32(n)+2340)) = base.I64_extend_i32_u(ci) | base.I64_extend_i32_u(aE)<<32
	if ee == cl {
		goto D
	}
	ev = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+2316)) = uint8(ev)
	ew = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+3196))))
	if ew != 99 {
		goto a
	}
E:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+3196)), uint32(ea))
	ex = *(*int32)(unsafe.Add(a, uint32(n)))
	aK = *(*int32)(unsafe.Add(a, uint32(ex)+68))
	ey = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aK)+1260)), base.Ui32(int32(2))))
	ez = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aK)+1276)), uint32(ez))
	m.StepsLeft = b - 1
	Fn7353(m, aK)
	a = m.M
	b = m.StepsLeft
a:
	cw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(cw)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	o = d
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return o
F:
	cx = 0
	eA = m.G0
	Q = eA - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	m.StepsLeft = b - 1
	eB = Fn10873(m, 8584077, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = eB
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if uint32(l2) <= 2 {
		goto G
	}
	if 4 < uint32(l2) {
		goto H
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1312)))
	if uint32(l3) < uint32(cz) {
		goto I
	}
	m.StepsLeft = b - 1
	cR = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	q = cR
i:
	if q == 0 {
		o = 0
		goto b
	}
	dc = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q))), uint32(dc))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l2
	eF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = eF
	o = q
	goto b
H:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1312)))
	if uint32(l3) < uint32(cS) {
		goto J
	}
	m.StepsLeft = b - 1
	da = Fn3396(m, l1, 43)
	a = m.M
	b = m.StepsLeft
	i = da
j:
	if i == 0 {
		goto K
	}
	db = 208
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(db))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l2
	eC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = eE
	o = i
	goto b
G:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if l2 != 0 {
		goto L
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[38])))
	if aS == 0 {
		goto c
	}
	o = aS
	goto b
L:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[37])))
	if l2 == 1 {
		goto M
	}
	if 127 < uint32(F) {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[39]))))
	if aN == 255 {
		goto c
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if 127 < uint32(aO) {
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[39]))))
	if aP == 255 {
		goto c
	}
	aQ = aM + aN<<8 + aP<<2
N:
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR == 0 {
		goto c
	}
	o = aR
	goto b
M:
	if 255 < uint32(F) {
		goto c
	}
	aQ = aM + F<<2 + 16384
	goto N
I:
	e = w + 1448
	x = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	aT = R + 24
	if uint32(aT) <= uint32(cA) {
		goto O
	}
	S = 2
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	m.StepsLeft = b - 1
	aW = Fn3680(m, y)
	a = m.M
	b = m.StepsLeft
	if aW == 99 {
		goto P
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if cG != 0 {
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = b - 1
	Fn3483(m, cH+832, aW)
	a = m.M
	b = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, _consts[40]))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cD+cI))))
	if cJ != 1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = U + 8
	a1 = U + 24
	if uint32(a1) <= uint32(cK) {
		goto Q
	}
	m.StepsLeft = b - 1
	cM = Fn3680(m, p)
	a = m.M
	b = m.StepsLeft
	if cM != 99 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	a3 = V + 8
	a4 = V + 24
	cN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(cN) < uint32(a4) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	*(*int32)(unsafe.Add(a, uint32(V))) = S | e
	cO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a5 = cO + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a5
	if a5 != 200 {
		G = a3
		goto e
	}
	a6 = a3
R:
	W = p
	a7 = a6
S:
	cQ = *(*int32)(unsafe.Add(a, uint32(W)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(W)+156)) = e
	X = a7
l:
	q = X
	goto i
O:
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	*(*int32)(unsafe.Add(a, uint32(R))) = e | 2
	cB = *(*int32)(unsafe.Add(a, uint32(w)+1464))
	aU = cB + 1
	*(*int32)(unsafe.Add(a, uint32(w)+1464)) = aU
	aV = R + 8
	if aU != 200 {
		q = aV
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(x)+156))
	*(*int32)(unsafe.Add(a, uint32(w)+1456)) = cC
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = e
	q = aV
	goto i
e:
	X = G
	goto l
P:
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	aX = T + 8
	aY = T + 24
	cE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(cE) < uint32(aY) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	*(*int32)(unsafe.Add(a, uint32(T))) = S | e
	cF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aZ = cF + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aZ
	if aZ != 200 {
		G = aX
		goto e
	}
	W = y
	a7 = aX
	goto S
T:
	X = 0
	goto l
d:
	m.StepsLeft = b - 1
	cP = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	G = cP
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	*(*int32)(unsafe.Add(a, uint32(U))) = S | e
	cL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a2 = cL + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a2
	if a2 == 200 {
		a6 = a0
		goto R
	}
	G = a0
	goto e
J:
	f = z + 1448
	A = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	a8 = Y + 40
	if uint32(a8) <= uint32(cT) {
		goto U
	}
	Z = 2
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	m.StepsLeft = b - 1
	bb = Fn3680(m, B)
	a = m.M
	b = m.StepsLeft
	if bb == 99 {
		goto V
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if cZ != 0 {
		goto f
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = b - 1
	Fn3483(m, c0+832, bb)
	a = m.M
	b = m.StepsLeft
	c1 = *(*int32)(unsafe.Add(a, _consts[40]))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(cW+c1))))
	if c2 != 1 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	c3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	bf = ab + 8
	bg = ab + 40
	if uint32(bg) <= uint32(c3) {
		goto W
	}
	m.StepsLeft = b - 1
	c5 = Fn3680(m, r)
	a = m.M
	b = m.StepsLeft
	if c5 != 99 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	bi = ac + 8
	bj = ac + 40
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(c6) < uint32(bj) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	*(*int32)(unsafe.Add(a, uint32(ac))) = Z | f
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bk = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bk
	if bk != 200 {
		H = bi
		goto g
	}
	bl = bi
X:
	ad = r
	bm = bl
Y:
	c9 = *(*int32)(unsafe.Add(a, uint32(ad)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(ad)+156)) = f
	ae = bm
m:
	i = ae
	goto j
U:
	*(*int32)(unsafe.Add(a, uint32(A))) = a8
	*(*int32)(unsafe.Add(a, uint32(Y))) = f | 2
	cU = *(*int32)(unsafe.Add(a, uint32(z)+1464))
	a9 = cU + 1
	*(*int32)(unsafe.Add(a, uint32(z)+1464)) = a9
	ba = Y + 8
	if a9 != 200 {
		i = ba
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, uint32(A)+156))
	*(*int32)(unsafe.Add(a, uint32(z)+1456)) = cV
	*(*int32)(unsafe.Add(a, uint32(A)+156)) = f
	i = ba
	goto j
g:
	ae = H
	goto m
V:
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	bc = aa + 8
	bd = aa + 40
	cX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(cX) < uint32(bd) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z | f
	cY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	be = cY + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = be
	if be != 200 {
		H = bc
		goto g
	}
	ad = B
	bm = bc
	goto Y
Z:
	ae = 0
	goto m
f:
	m.StepsLeft = b - 1
	c8 = Fn3396(m, l1, 43)
	a = m.M
	b = m.StepsLeft
	H = c8
	goto g
W:
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	*(*int32)(unsafe.Add(a, uint32(ab))) = Z | f
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bh = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bh
	if bh == 200 {
		bl = bf
		goto X
	}
	H = bf
	goto g
K:
	o = 0
	goto b
w:
	af = C + 1448
	D = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	de = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	bn = ag + 24
	if !(uint32(bn) <= uint32(de)) {
		m.StepsLeft = b - 1
		dh = Fn3395(m, l1, 2, 44, 16, af)
		a = m.M
		b = m.StepsLeft
		d = dh
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | 2
	df = *(*int32)(unsafe.Add(a, uint32(C)+1464))
	bo = df + 1
	*(*int32)(unsafe.Add(a, uint32(C)+1464)) = bo
	bp = ag + 8
	if bo != 200 {
		d = bp
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(D)+156))
	*(*int32)(unsafe.Add(a, uint32(C)+1456)) = dg
	*(*int32)(unsafe.Add(a, uint32(D)+156)) = af
	d = bp
	goto h
n:
	m.StepsLeft = b - 1
	Fn6691(m, 8467171)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	t = *(*int32)(unsafe.Add(a, uint32(k+8)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	dj = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if dj|base.B2i32(bq != 1) == 0 {
		goto aa
	}
	if bq == 3 {
		goto ab
	}
	br = 16
ac:
	bs = br
ad:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(bs))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	dl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dl
	goto y
aa:
	if I < 0 {
		goto n
	}
	dk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ah = I << 1
	m.StepsLeft = b - 1
	ai = Fn1061(m, ah)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		goto n
	}
	if ah != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(t))) = I
	bs = 16
	goto ad
ae:
	base.MemoryCopy(m, ai, dk, ah)
	goto af
ab:
	br = 4112
	goto ac
z:
	o = 0
	goto b
A:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	switch dn - 2 {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
		goto a
	}
o:
	d1 = 1040
	d2 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(d1))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	o = d2
	goto b
ag:
	dF = *(*int32)(unsafe.Add(a, uint32(aj)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	dG = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dG
	h = g + 40
	bJ = k + 12
	bK = 0
	dH = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	as = 32 - bM
	at = int32(1) << (uint(as) % 32)
	bN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bN != 0 {
		goto ai
	}
	au = bK
aj:
	if uint32(int32(uint32(au*3)>>2)) <= uint32(bL+dI) {
		goto ak
	}
	bS = bM
	bT = as
	bU = at
	av = bN
al:
	bV = -2
	bW = dH * -480352335
	if uint32(bW) <= 1 {
		goto am
	}
	N = bW & bV
an:
	bX = int32(uint32(N) >> (uint(bS) % 32))
	bY = 2
	O = av + bX<<(uint(bY)%32)
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(aw) < uint32(bY) {
		goto ao
	}
	b0 = -1
	ax = 1
	b1 = O
	b2 = bX
	b3 = aw
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 | ay
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	az = (ax + b2) & int32(int64(b0<<(uint(bT)%32))^int64(b0))
	aA = b4 + az<<2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(ay) < uint32(aB) {
		ax = ax + ay
		b1 = aA
		b2 = az
		b3 = aB
		goto ap
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	b5 = 2
	b6 = aA
	b7 = aB
	b8 = b4 + int32(1)<<(uint(32-dL)%32)<<(uint(b5)%32) + az<<(uint(b5)%32)
aq:
	b9 = 1
	if b7 == b9 {
		goto ar
	}
	cb = N
as:
	*(*int32)(unsafe.Add(a, uint32(b6))) = cb
	dN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dO + 1
	cc = b9
at:
	if cc == 0 {
		goto o
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)+64))
	cd = dP + dF<<1
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = cd
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if uint32(cd) <= uint32(dQ<<3) {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)+144))
	dR = *(*int32)(unsafe.Add(a, uint32(ce)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+968))
	if dS == 3 {
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(g)+204))
	if dT != 99 {
		goto p
	}
	dU = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aC = dV - 1
	cf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(cf) <= uint32(aC) {
		goto au
	}
	dW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+aC<<2)))
	*(*int32)(unsafe.Add(a, uint32(g)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(g))) = dX - -1048576
	dY = *(*int32)(unsafe.Add(a, uint32(ce)))
	aD = *(*int32)(unsafe.Add(a, uint32(dY)+68))
	dZ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aD)+1260)), base.Ui32(int32(1))))
	d0 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aD)+1276)), uint32(d0))
	m.StepsLeft = b - 1
	Fn7353(m, aD)
	a = m.M
	b = m.StepsLeft
p:
	goto a
ah:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	u = c + 868
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+872))
	do = *(*int32)(unsafe.Add(a, uint32(c)+876))
	if bu == do {
		goto av
	}
	bC = bu
aw:
	ap = bC + 1
	*(*int32)(unsafe.Add(a, uint32(c)+872)) = ap
	if ap == 0 {
		goto F
	}
	dq = *(*int32)(unsafe.Add(a, uint32(u)))
	bD = dq + ap<<3
	bE = 8
	bF = bt - bE
	*(*int32)(unsafe.Add(a, uint32(bD-4))) = bF
	*(*int32)(unsafe.Add(a, uint32(bD-bE))) = d
	dr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bF)))))
	if 1 < uint32(dr) {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bt-4)))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bG = ds + dt + 8
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bG
	du = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if uint32(bG) <= uint32(du<<3) {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+144))
	dv = *(*int32)(unsafe.Add(a, uint32(bH)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+968))
	if dw == 3 {
		goto q
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if dx != 99 {
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = dz - 1
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bI) <= uint32(aq) {
		goto ax
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(dA+aq<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(c))) = dB - -1048576
	dC = *(*int32)(unsafe.Add(a, uint32(bH)))
	ar = *(*int32)(unsafe.Add(a, uint32(dC)+68))
	dD = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ar)+1260)), base.Ui32(int32(1))))
	dE = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ar)+1276)), uint32(dE))
	m.StepsLeft = b - 1
	Fn7353(m, ar)
	a = m.M
	b = m.StepsLeft
q:
	goto a
av:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == c+880 {
		K = 16
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if J == 0 {
		K = 1
		goto r
	}
	if 134217727 < uint32(J) {
		goto ay
	}
	ak = 1
	bv = J << 4
	K = J<<(uint(ak)%32) | base.B2i32(7 < uint32(ak<<(uint(0-base.I32_clz(bv-ak))%32)-bv))
r:
	m.StepsLeft = b - 1
	E = Fn1061(m, K<<3)
	a = m.M
	b = m.StepsLeft
	if c+880 == v {
		goto az
	}
	if E == 0 {
		goto aA
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bz != 0 {
		goto aB
	}
aC:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	L = 1
k:
	if L == 0 {
		goto o
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+872))
	bC = dp
	goto aw
ay:
	L = 0
	goto k
az:
	if E == 0 {
		goto aD
	}
	bw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bw == 0 {
		goto s
	}
	al = E
	am = v
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(al))) = eG
	bx = 8
	by = am + bx
	if uint32(by) < uint32(v+bw<<3) {
		al = al + bx
		am = by
		goto aE
	}
	goto s
aD:
	L = 0
	goto k
aA:
	L = 0
	goto k
aB:
	an = E
	ao = v
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(an))) = eH
	bA = 8
	bB = ao + bA
	if uint32(bB) < uint32(v+bz<<3) {
		an = an + bA
		ao = bB
		goto aF
	}
	goto aC
ax:
	m.StepsLeft = b - 1
	Fn10874(m, aq, bI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	au = at
	goto aj
ak:
	bO = 2
	if uint32(bL) < uint32(int32(uint32(au)>>(uint(bO)%32))) {
		goto aG
	}
	bP = at
aH:
	m.StepsLeft = b - 1
	dJ = Fn1135(m, h, bP)
	a = m.M
	b = m.StepsLeft
	if dJ == 2 {
		cc = bK
		goto at
	}
	dK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bR = 32 - bQ
	bS = bQ
	bT = bR
	bU = int32(1) << (uint(bR) % 32)
	av = dK
	goto al
aG:
	bP = bO << (uint(as) % 32)
	goto aH
am:
	N = bV
	goto an
ao:
	if av != 0 {
		goto aI
	}
	bZ = 0
aJ:
	b6 = O
	b7 = aw
	b8 = O + bZ<<2
	goto aq
aI:
	bZ = bU
	goto aJ
ar:
	dM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ca = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dM - ca
	cb = N | ca
	goto as
au:
	m.StepsLeft = b - 1
	Fn10874(m, aC, cf)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aE = cg
	goto C
D:
	ef = *(*int32)(unsafe.Add(a, uint32(n)))
	aG = *(*int32)(unsafe.Add(a, uint32(ef)+68))
	if aG != aF {
		goto t
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aF)+112))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+968))
	if eh&-2 == 2 {
		goto t
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aG)+112))
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(ei)+3668)) = uint8(cm)
	P = *(*int32)(unsafe.Add(a, uint32(aG)+112))
	ej = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(P)+4020)), base.Ui32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(P)+944))
	if cn == 0 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(P)+940))
	co = cn << 2
	aI = co - 4
	cp = 28
	if aI&cp != cp {
		goto aK
	}
	cu = aH
aL:
	if uint32(aI) < 28 {
		goto u
	}
	j = cu
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(j)))
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(el)+2316)) = uint8(s)
	em = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*uint8)(unsafe.Add(a, uint32(em)+2316)) = uint8(s)
	en = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*uint8)(unsafe.Add(a, uint32(en)+2316)) = uint8(s)
	eo = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*uint8)(unsafe.Add(a, uint32(eo)+2316)) = uint8(s)
	ep = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*uint8)(unsafe.Add(a, uint32(ep)+2316)) = uint8(s)
	eq = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*uint8)(unsafe.Add(a, uint32(eq)+2316)) = uint8(s)
	er = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*uint8)(unsafe.Add(a, uint32(er)+2316)) = uint8(s)
	es = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*uint8)(unsafe.Add(a, uint32(es)+2316)) = uint8(s)
	cv = j + 32
	if cv != aH+co {
		j = cv
		goto aM
	}
u:
	et = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(P)+4020)), base.Ui32(int32(1))))
	eu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+3196))))
	if eu == 99 {
		goto E
	}
	goto a
t:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	aJ = aH
	cq = 0 - (int32(uint32(aI)>>2)+1)&7
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(ek)+2316)) = uint8(cr)
	cs = aJ + 4
	ct = cq + cr
	if ct != 0 {
		aJ = cs
		cq = ct
		goto aN
	}
	cu = cs
	goto aL
}
func Fn6219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var aa, cJ, b, cK, cL, cM, h, aD, o, cN, cO, aE, cP, cQ, cR, cS int32
	var q, aF, cT, cU, aG, cV, cW, cX, cY, cZ, c0, c1, c2, c3, A, aH int32
	var aI, aJ, ab, c4, aK, c5, u, c6, aL, aM, O, c7, c8, P, ac, ad int32
	var aN, B, l, aO, aP, ae, aQ, aR, aS, aT, C, v, D, aU, aV, aW int32
	var af, aX, aY, aZ, a0, i, a1, a2, ag, a3, a4, a5, a6, ah, f, a7 int32
	var Q, E, R, c9, S, a8, ai, a9, ba, d, T, da, db, c, dc, dd int32
	var bb, aj, de, df, dg, bc, dh, di, ak, dj, bd, be, bf, bg, dk, dl int32
	var al, dm, bh, bi, bj, bk, dn, do, am, dp, bl, bm, bn, an, dq, bo int32
	var bp, bq, br, dr, ds, U, dt, bs, bt, bu, du, bv, bw, bx, by, dv int32
	var dw, ao, dx, bz, bA, bB, V, dy, bC, bD, bE, dz, bF, bG, bH, bI int32
	var dA, dB, F, dC, bJ, bK, bL, dD, bM, bN, bO, dE, bP, bQ, bR, bS int32
	var dF, dG, p, bT, dH, dI, dJ, dK, bU, bV, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, bW, G, n, bX, bY, ap, bZ, b0, b1, b2, H, w int32
	var I, b3, b4, b5, aq, b6, b7, b8, b9, j, ca, cb, ar, cc, cd, ce int32
	var cf, as, g, at, cg, au, dV, W, J, dW, av, ch, ci, dX, K, x int32
	var L, cj, ck, cl, aw, cm, cn, co, cp, cq, X, cr, k, cs, y, dY int32
	var dZ, ct, d0, d1, d2, d3, r, cu, d4, d5, cv, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ee, N, cw, cx, cy, ax, ef, cz, eg, cA, eh, ei, cB int32
	var cC, ej, ek, el, em, z, en, eo, cD int32
	var cE, cF, cG, ay, s, az, ep, aA, Y, t, aB, Z, cH, cI int64
	var eq, er, aC, es float64
	aa = 0
	cJ = m.G0
	b = cJ - 80
	m.G0 = b
	cK = *(*int32)(unsafe.Add(a, uint32(l2)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+4)))
	if cM&16 == aa {
		E = aa
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if aD != 0 {
		u = aD
		goto f
	}
	o = 0
	cN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN-16))))
	if cO&8 != 0 {
		q = o
		goto d
	}
	cE = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if cE&-4294967296 == -515396075520 {
		q = o
		goto d
	}
	aE = base.I32_wrap_i64(cE)
	if aE == 0 {
		q = o
		goto d
	}
	cF = *(*int64)(unsafe.Add(a, uint32(aE+40)))
	if base.B2i32(cF&8 == 0) == 0 {
		goto s
	}
	if cF&16 == 0 {
		q = o
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if cP != 0 {
		q = o
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if cQ != 0 {
		q = o
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(h+56)))
	if cR != 0 {
		q = 1
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	q = base.B2i32(cS != 0)
d:
	aF = q
t:
	if aF != 0 {
		u = o
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT-16))))
	if cU&8 == 0 {
		u = o
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h+16)))
	cV = *(*int32)(unsafe.Add(a, uint32(aG)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if cX != 25489056 {
		u = o
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if cY == 0 {
		u = o
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	c0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cZ)+8))))
	c1 = *(*int32)(unsafe.Add(a, uint32(h+32)))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	A = *(*int32)(unsafe.Add(a, uint32(c3)))
	if base.B2i32(uint32(A) < 25493792)|base.B2i32(25494656 <= uint32(A)) != 0 {
		goto u
	}
	aH = 25494368
	if uint32(A) < uint32(aH) {
		goto v
	}
	aI = aH
w:
	if uint32(A) < 25494080 {
		goto x
	}
	aJ = aI
y:
	ab = base.I32_div_s(A-aJ, int32(24))
	if base.B2i32(14 < uint32(ab))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ab)%32))&1 == 0) != 0 {
		goto z
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[0])))
	aK = c4
A:
	c5 = base.I32_div_u_s(c0-c1, aK)
	u = c5
f:
	if base.B2i32(uint32(u-l4) < uint32(l3))|base.B2i32(uint32(u) < uint32(l4)) != 0 {
		E = aa
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	aL = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aL-12)))
	if uint32(l3) < uint32(aM) {
		goto B
	}
	O = aM
C:
	if O == 0 {
		goto D
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+40)))
	P = aL
	ac = 0
	ad = c8 + l4<<1
E:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	cG = *(*int64)(unsafe.Add(a, uint32(P)))
	if uint64(cG) < 18446743536838639616 {
		goto k
	}
	ay = cG & -4294967296
	if base.B2i32(ay == -532575944704)|base.B2i32(ay == -515396075520) != 0 {
		goto k
	}
	if ay != -523986010112 {
		Q = ac
		goto l
	}
k:
	s = *(*int64)(unsafe.Add(a, uint32(P)))
	az = s & -4294967296
	if az == -541165879296 {
		goto F
	}
	if uint64(s) <= 18446743528248705023 {
		goto G
	}
	if az == -532575944704 {
		goto H
	}
	if az == -515396075520 {
		goto I
	}
	ah = 32256
m:
	f = ah
a:
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(f)
	a7 = ac + 1
	if O != a7 {
		P = P + 8
		ac = a7
		ad = ad + 2
		goto E
	}
	Q = O
l:
	if l3 == Q {
		cD = 1
		goto J
	}
	E = Q
j:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	R = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c9
	if uint32(l3) <= uint32(E) {
		goto K
	}
	S = b + 16
	a8 = 1
	ai = l0 + 48
	a9 = b + 52
	ba = b + 32
	d = E
	T = E << (uint(a8) % 32)
L:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	ep = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	da = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ep | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	db = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = db
	if 0 <= d {
		goto M
	}
	c = b + 70
	if uint32(d) <= 999999 {
		goto N
	}
	if uint32(d) <= 99999999 {
		goto O
	}
	ao = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto P
	}
	F = 1
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<(uint(F)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dC)
	bJ = d - ao*100000000
	bK = 1000000
	bL = base.I32_div_u_s(bJ, bK)
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(bL<<(uint(F)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(dD)
	bM = bJ - bL*bK
	bN = 10000
	bO = base.I32_div_u_s(bM, bN)
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<(uint(F)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(dE)
	bP = bM - bO*bN
	bQ = 65535
	bR = 100
	bS = base.I32_div_u_s(bP&bQ, bR)
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(bS<<(uint(F)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(dF)
	dG = int32(*(*uint16)(unsafe.Add(a, uint32((bP-bS*bR)&bQ<<(uint(F)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(dG)
	p = b + 80
c:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	m.StepsLeft = e - 1
	bT = Fn6707(m, l0, c, p-c, b+56)
	a = m.M
	e = m.StepsLeft
	if bT == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bT
R:
	dH = *(*int32)(unsafe.Add(a, uint32(l2)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bU = *(*int32)(unsafe.Add(a, uint32(dK)+20))
	if bU != 0 {
		goto S
	}
T:
	m.StepsLeft = e - 1
	dL = Fn6978(m, l0, l2, ba, a9, S)
	a = m.M
	e = m.StepsLeft
	dM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dP
	if dL != 0 {
		goto n
	}
	z = 0
g:
	en = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(en))) = eo
	cD = z
J:
	m.G0 = b + 80
	m.StepsLeft = e
	return cD
s:
	aF = 1
	goto t
z:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aK = 1
	goto A
v:
	aI = 25494080
	goto w
x:
	aJ = 25493792
	goto y
B:
	O = l3
	goto C
D:
	Q = 0
	goto l
F:
	aN = base.I32_reinterpret_f32(base.F32_convert_i32_s(base.I32_wrap_i64(s)))
	B = int32(uint32(aN)>>16) & 32768
	l = aN & 2147483647
	if 2139095040 <= uint32(l) {
		goto U
	}
	if 1199570944 <= uint32(l) {
		goto V
	}
	if 947912704 <= uint32(l) {
		goto W
	}
	if uint32(l) < 855638016 {
		ah = B
		goto m
	}
	ae = l&8388607 | 8388608
	aQ = int32(uint32(l) >> 23)
	aR = 125 - aQ
	aS = int32(uint32(ae) >> (uint(126-aQ) % 32))
	aT = -1
	f = int32(uint32(ae)>>(uint(aR)%32))&(aS|base.B2i32(ae&int32(int64(aT<<(uint(aR)%32))^int64(aT)) != 0))&1 + (B | aS)
	goto a
U:
	if l != 2139095040 {
		goto X
	}
	aO = 0
Y:
	f = B | aO | 31744
	goto a
X:
	aO = int32(uint32(l)>>13)&511 | 512
	goto Y
V:
	f = B | 31744
	goto a
W:
	aP = int32(uint32(l) >> 13)
	f = (aP|base.B2i32(l&4095 != 0))&int32(uint32(l)>>12)&1 + (aP - 114688 | B)
	goto a
G:
	C = base.I32_wrap_i64(int64(uint64(s)>>48)) & 32768
	v = base.I32_wrap_i64(int64(uint64(s) >> 32))
	D = v & 2147483647
	if 2146435072 <= uint32(D) {
		goto Z
	}
	if 1089470464 <= uint32(D) {
		goto aa
	}
	aV = base.I32_wrap_i64(s)
	if 1058013184 <= uint32(D) {
		goto ab
	}
	if uint32(D) < 1046478848 {
		ah = C
		goto m
	}
	af = v&1048575 | 1048576
	aX = int32(uint32(D) >> 20)
	aY = 1018 - aX
	aZ = int32(uint32(af) >> (uint(1019-aX) % 32))
	a0 = -1
	f = int32(uint32(af)>>(uint(aY)%32))&(aZ|base.B2i32(af&int32(int64(a0<<(uint(aY)%32))^int64(a0))|aV != 0))&1 + (C | aZ)
	goto a
Z:
	if s&4503599627370495 == 0 {
		goto ac
	}
	aU = int32(uint32(v)>>10)&511 | 512
ad:
	f = C | aU | 31744
	goto a
ac:
	aU = 0
	goto ad
aa:
	f = C | 31744
	goto a
ab:
	aW = int32(uint32(v) >> 10)
	f = (aW|base.B2i32(v&511|aV != 0))&int32(uint32(v)>>9)&1 + (aW&2097151 - 1032192 | C)
	goto a
H:
	f = 0
	goto a
I:
	if base.I32_wrap_i64(s) != 0 {
		goto ae
	}
	i = 0
af:
	if 2139095040 <= uint32(i) {
		goto ag
	}
	if 1199570943 < uint32(i) {
		goto ah
	}
	if 947912704 <= uint32(i) {
		goto ai
	}
	if uint32(i) < 855638016 {
		goto aj
	}
	ag = i&8388607 | 8388608
	a3 = int32(uint32(i) >> 23)
	a4 = 125 - a3
	a5 = int32(uint32(ag) >> (uint(126-a3) % 32))
	a6 = -1
	f = int32(uint32(ag)>>(uint(a4)%32))&(a5|base.B2i32(ag&int32(int64(a6<<(uint(a4)%32))^int64(a6)) != 0))&1 + a5
	goto a
ae:
	i = 1065353216
	goto af
ag:
	if i == 2139095040 {
		goto ak
	}
	a1 = int32(uint32(i)>>13)&511 | 32256
al:
	f = a1
	goto a
ak:
	a1 = 31744
	goto al
ah:
	f = 31744
	goto a
ai:
	a2 = int32(uint32(i) >> 13)
	f = a2 + (a2|base.B2i32(i&4095 != 0))&int32(uint32(i)>>12)&1 - 114688
	goto a
aj:
	f = 0
	goto a
K:
	z = 1
	goto g
o:
	z = 0
	goto g
Q:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(ej))) = ek
	el = *(*int32)(unsafe.Add(a, uint32(b)+24))
	em = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(el))) = em
	z = 0
	goto g
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T + 1
	goto R
N:
	if uint32(d) <= 9999 {
		goto am
	}
	ak = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto an
	}
	al = 1
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<(uint(al)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dm)
	bh = d - ak*10000
	bi = 65535
	bj = 100
	bk = base.I32_div_u_s(bh&bi, bj)
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<(uint(al)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(dn)
	do = int32(*(*uint16)(unsafe.Add(a, uint32((bh-bk*bj)&bi<<(uint(al)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(do)
	p = b + 76
	goto c
am:
	if uint32(d) <= 99 {
		goto ao
	}
	bb = d & 65535
	aj = base.I32_div_u_s(bb, int32(100))
	if uint32(d) <= 999 {
		goto ap
	}
	bc = 1
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<(uint(bc)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dh)
	di = int32(*(*uint16)(unsafe.Add(a, uint32((d-aj*100)&65535<<(uint(bc)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(di)
	p = b + 74
	goto c
ao:
	if !(uint32(d) <= 9) {
		dd = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[41]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dd)
		p = b + 72
		goto c
	}
	dc = d | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dc)
	p = b + 71
	goto c
ap:
	de = aj | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(de)
	df = base.I32_rem_u_s(bb, int32(100))
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(df<<1)+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(dg)
	p = b + 73
	goto c
an:
	dj = ak | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dj)
	bd = base.I32_rem_u_s(d, int32(10000))
	be = 100
	bf = base.I32_div_u_s(bd, be)
	bg = 1
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<(uint(bg)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(dk)
	dl = int32(*(*uint16)(unsafe.Add(a, uint32((bd-bf*be)&65535<<(uint(bg)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(dl)
	p = b + 75
	goto c
O:
	am = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		U = 1
		dt = int32(*(*uint16)(unsafe.Add(a, uint32(am<<(uint(U)%32))+uint32(_consts[41]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dt)
		bs = d - am*1000000
		bt = 10000
		bu = base.I32_div_u_s(bs, bt)
		du = int32(*(*uint16)(unsafe.Add(a, uint32(bu<<(uint(U)%32))+uint32(_consts[41]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(du)
		bv = bs - bu*bt
		bw = 65535
		bx = 100
		by = base.I32_div_u_s(bv&bw, bx)
		dv = int32(*(*uint16)(unsafe.Add(a, uint32(by<<(uint(U)%32))+uint32(_consts[41]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(dv)
		dw = int32(*(*uint16)(unsafe.Add(a, uint32((bv-by*bx)&bw<<(uint(U)%32))+uint32(_consts[41]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(dw)
		p = b + 78
		goto c
	}
	dp = am + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dp)
	bl = base.I32_rem_u_s(d, int32(1000000))
	bm = 10000
	bn = base.I32_div_u_s(bl, bm)
	an = 1
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<(uint(an)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(dq)
	bo = bl - bn*bm
	bp = 65535
	bq = 100
	br = base.I32_div_u_s(bo&bp, bq)
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(br<<(uint(an)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(dr)
	ds = int32(*(*uint16)(unsafe.Add(a, uint32((bo-br*bq)&bp<<(uint(an)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(ds)
	p = b + 77
	goto c
P:
	dx = ao | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dx)
	bz = base.I32_rem_u_s(d, int32(100000000))
	bA = 1000000
	bB = base.I32_div_u_s(bz, bA)
	V = 1
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(bB<<(uint(V)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(dy)
	bC = bz - bB*bA
	bD = 10000
	bE = base.I32_div_u_s(bC, bD)
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<(uint(V)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(dz)
	bF = bC - bE*bD
	bG = 65535
	bH = 100
	bI = base.I32_div_u_s(bF&bG, bH)
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(bI<<(uint(V)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(dA)
	dB = int32(*(*uint16)(unsafe.Add(a, uint32((bF-bI*bH)&bG<<(uint(V)%32))+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(dB)
	p = b + 79
	goto c
n:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(aA) < 18446743536838639616 {
		goto p
	}
	Y = aA & -4294967296
	if base.B2i32(Y == -532575944704)|base.B2i32(Y == -515396075520) != 0 {
		goto p
	}
	if Y != -523986010112 {
		goto aq
	}
p:
	t = *(*int64)(unsafe.Add(a, uint32(S)))
	aB = t & -4294967296
	if aB == -541165879296 {
		goto ar
	}
	if uint64(t) <= 18446743528248705023 {
		goto as
	}
	if aB == -532575944704 {
		goto at
	}
	if aB == -515396075520 {
		goto au
	}
	as = 32256
q:
	g = as
b:
	cr = g
av:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if cs != 0 {
		goto aw
	}
	y = 0
	dY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY-16))))
	if dZ&8 != 0 {
		r = y
		goto e
	}
	cH = *(*int64)(unsafe.Add(a, uint32(k+16)))
	if cH&-4294967296 == -515396075520 {
		r = y
		goto e
	}
	ct = base.I32_wrap_i64(cH)
	if ct == 0 {
		r = y
		goto e
	}
	cI = *(*int64)(unsafe.Add(a, uint32(ct+40)))
	if base.B2i32(cI&8 == 0) == 0 {
		goto ax
	}
	if cI&16 == 0 {
		r = y
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if d0 != 0 {
		r = y
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if d1 != 0 {
		r = y
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(k+56)))
	if d2 != 0 {
		r = 1
		goto e
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(k - -64)))
	r = base.B2i32(d3 != 0)
e:
	cu = r
ay:
	if cu != 0 {
		goto h
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4-16))))
	if d5&8 == 0 {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(k+16)))
	d6 = *(*int32)(unsafe.Add(a, uint32(cv)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if d8 != 25489056 {
		goto h
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if d9 == 0 {
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(cv+16)))
	eb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ea)+8))))
	ec = *(*int32)(unsafe.Add(a, uint32(k+32)))
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	N = *(*int32)(unsafe.Add(a, uint32(ee)))
	if base.B2i32(uint32(N) < 25493792)|base.B2i32(25494656 <= uint32(N)) != 0 {
		goto az
	}
	cw = 25494368
	if uint32(N) < uint32(cw) {
		goto aA
	}
	cx = cw
aB:
	if uint32(N) < 25494080 {
		goto aC
	}
	cy = cx
aD:
	ax = base.I32_div_s(N-cy, int32(24))
	if base.B2i32(14 < uint32(ax))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ax)%32))&1 == 0) != 0 {
		goto aE
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ax<<2)+uint32(_consts[0])))
	cz = ef
aF:
	eg = base.I32_div_u_s(eb-ec, cz)
	cA = eg
aG:
	if uint32(cA) <= uint32(l4+d) {
		goto h
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l1)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh+40)))
	*(*uint16)(unsafe.Add(a, uint32(ei+l4<<(uint(a8)%32)+T))) = uint16(cr)
h:
	cB = 1
	cC = d + cB
	if l3 != cC {
		d = cC
		T = T + 2
		goto L
	}
	z = cB
	goto g
aH:
	m.StepsLeft = e - 1
	dQ = m.T0[bV].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, ba, a9, S)
	a = m.M
	e = m.StepsLeft
	dR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	if dQ != 0 {
		goto n
	}
	z = 0
	goto g
S:
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	if bV != 0 {
		goto aH
	}
	goto T
aq:
	if Y == -489626271744 {
		goto aI
	}
	m.StepsLeft = e - 1
	dX = Fn1672(m, l0, S, b+24)
	a = m.M
	e = m.StepsLeft
	if dX == 0 {
		goto o
	}
aJ:
	es = *(*float64)(unsafe.Add(a, uint32(b)+24))
	Z = base.I64_reinterpret_f64(es)
	K = base.I32_wrap_i64(int64(uint64(Z)>>48)) & 32768
	x = base.I32_wrap_i64(int64(uint64(Z) >> 32))
	L = x & 2147483647
	if 2146435072 <= uint32(L) {
		goto aK
	}
	if 1089470464 <= uint32(L) {
		goto aL
	}
	ck = base.I32_wrap_i64(Z)
	if 1058013184 <= uint32(L) {
		goto aM
	}
	if 1046478848 <= uint32(L) {
		goto aN
	}
	cq = K
aO:
	X = cq
i:
	cr = X
	goto av
ar:
	bW = base.I32_reinterpret_f32(base.F32_convert_i32_s(base.I32_wrap_i64(t)))
	G = int32(uint32(bW)>>16) & 32768
	n = bW & 2147483647
	if 2139095040 <= uint32(n) {
		goto aP
	}
	if 1199570944 <= uint32(n) {
		goto aQ
	}
	if 947912704 <= uint32(n) {
		goto aR
	}
	if uint32(n) < 855638016 {
		as = G
		goto q
	}
	ap = n&8388607 | 8388608
	bZ = int32(uint32(n) >> 23)
	b0 = 125 - bZ
	b1 = int32(uint32(ap) >> (uint(126-bZ) % 32))
	b2 = -1
	g = int32(uint32(ap)>>(uint(b0)%32))&(b1|base.B2i32(ap&int32(int64(b2<<(uint(b0)%32))^int64(b2)) != 0))&1 + (G | b1)
	goto b
aP:
	if n != 2139095040 {
		goto aS
	}
	bX = 0
aT:
	g = G | bX | 31744
	goto b
aS:
	bX = int32(uint32(n)>>13)&511 | 512
	goto aT
aQ:
	g = G | 31744
	goto b
aR:
	bY = int32(uint32(n) >> 13)
	g = (bY|base.B2i32(n&4095 != 0))&int32(uint32(n)>>12)&1 + (bY - 114688 | G)
	goto b
as:
	H = base.I32_wrap_i64(int64(uint64(t)>>48)) & 32768
	w = base.I32_wrap_i64(int64(uint64(t) >> 32))
	I = w & 2147483647
	if 2146435072 <= uint32(I) {
		goto aU
	}
	if 1089470464 <= uint32(I) {
		goto aV
	}
	b4 = base.I32_wrap_i64(t)
	if 1058013184 <= uint32(I) {
		goto aW
	}
	if uint32(I) < 1046478848 {
		as = H
		goto q
	}
	aq = w&1048575 | 1048576
	b6 = int32(uint32(I) >> 20)
	b7 = 1018 - b6
	b8 = int32(uint32(aq) >> (uint(1019-b6) % 32))
	b9 = -1
	g = int32(uint32(aq)>>(uint(b7)%32))&(b8|base.B2i32(aq&int32(int64(b9<<(uint(b7)%32))^int64(b9))|b4 != 0))&1 + (H | b8)
	goto b
aU:
	if t&4503599627370495 == 0 {
		goto aX
	}
	b3 = int32(uint32(w)>>10)&511 | 512
aY:
	g = H | b3 | 31744
	goto b
aX:
	b3 = 0
	goto aY
aV:
	g = H | 31744
	goto b
aW:
	b5 = int32(uint32(w) >> 10)
	g = (b5|base.B2i32(w&511|b4 != 0))&int32(uint32(w)>>9)&1 + (b5&2097151 - 1032192 | H)
	goto b
at:
	g = 0
	goto b
au:
	if base.I32_wrap_i64(t) != 0 {
		goto aZ
	}
	j = 0
a0:
	if 2139095040 <= uint32(j) {
		goto a1
	}
	if 1199570943 < uint32(j) {
		goto a2
	}
	if 947912704 <= uint32(j) {
		goto a3
	}
	if uint32(j) < 855638016 {
		goto a4
	}
	ar = j&8388607 | 8388608
	cc = int32(uint32(j) >> 23)
	cd = 125 - cc
	ce = int32(uint32(ar) >> (uint(126-cc) % 32))
	cf = -1
	g = int32(uint32(ar)>>(uint(cd)%32))&(ce|base.B2i32(ar&int32(int64(cf<<(uint(cd)%32))^int64(cf)) != 0))&1 + ce
	goto b
aZ:
	j = 1065353216
	goto a0
a1:
	if j == 2139095040 {
		goto a5
	}
	ca = int32(uint32(j)>>13)&511 | 32256
a6:
	g = ca
	goto b
a5:
	ca = 31744
	goto a6
a2:
	g = 31744
	goto b
a3:
	cb = int32(uint32(j) >> 13)
	g = cb + (cb|base.B2i32(j&4095 != 0))&int32(uint32(j)>>12)&1 - 114688
	goto b
a4:
	g = 0
	goto b
aI:
	at = base.I32_wrap_i64(aA)
	cg = *(*int32)(unsafe.Add(a, uint32(at)))
	if cg&16 == 0 {
		goto a7
	}
	W = at
	J = cg
a8:
	if J&2048 != 0 {
		aC = base.F64_convert_i32_u(int32(uint32(J) >> 16))
		goto r
	}
	dW = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if J&64 != 0 {
		goto a9
	}
	av = dW
ba:
	ch = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if J&1024 != 0 {
		goto bb
	}
	m.StepsLeft = e - 1
	er = Fn1803(m, av, ch)
	a = m.M
	e = m.StepsLeft
	aC = er
r:
	*(*float64)(unsafe.Add(a, uint32(b+24))) = aC
	ci = 1
bc:
	if ci != 0 {
		goto aJ
	}
	goto o
a7:
	m.StepsLeft = e - 1
	au = Fn5955(m, at, l0)
	a = m.M
	e = m.StepsLeft
	if au != 0 {
		dV = *(*int32)(unsafe.Add(a, uint32(au)))
		W = au
		J = dV
		goto a8
	}
	ci = 0
	goto bc
a9:
	av = W + 8
	goto ba
bb:
	m.StepsLeft = e - 1
	eq = Fn1801(m, av, ch)
	a = m.M
	e = m.StepsLeft
	aC = eq
	goto r
aK:
	if Z&4503599627370495 == 0 {
		goto bd
	}
	cj = int32(uint32(x)>>10)&511 | 512
be:
	X = K | cj | 31744
	goto i
bd:
	cj = 0
	goto be
aL:
	X = K | 31744
	goto i
aM:
	cl = int32(uint32(x) >> 10)
	X = (cl|base.B2i32(x&511|ck != 0))&int32(uint32(x)>>9)&1 + (cl&2097151 - 1032192 | K)
	goto i
aN:
	aw = x&1048575 | 1048576
	cm = int32(uint32(L) >> 20)
	cn = 1018 - cm
	co = int32(uint32(aw) >> (uint(1019-cm) % 32))
	cp = -1
	cq = int32(uint32(aw)>>(uint(cn)%32))&(co|base.B2i32(aw&int32(int64(cp<<(uint(cn)%32))^int64(cp))|ck != 0))&1 + (co | K)
	goto aO
aw:
	cA = cs
	goto aG
ax:
	cu = 1
	goto ay
aE:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
az:
	cz = 1
	goto aF
aA:
	cx = 25494080
	goto aB
aC:
	cy = 25493792
	goto aD
}
func Fn6591(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aE, b, L, d, e, f, aF, w, aG, N, aH, O, aI, aJ, aK, aL int32
	var aM, x, P, aN, Q, aO, aP, aQ, R, S, aR, aS, aT, aU, aV, aW int32
	var aX, y, T, g, aY, j, aZ, k, z, U, V, W, X, a0, i, a1 int32
	var a2, a3, Y, a4, a5, Z, aa, a6, A, a7, ab, a8, ac, a9, ba, ad int32
	var B, bb, ae, af, bc, bd, ag, be, ah, bf, C, bg, bh, ai, D, E int32
	var aj, F, bi, bj, bk, G, bl, bm, l, bn, bo, ak, bp, n, al, bq int32
	var am, br, bs, bt, an, ao, bu, ap, o, aq, ar, bv, as, bw, bx, by int32
	var p, at, au, H, bz, av, aw, bA, bB, q, r, I, s, t, bC, u int32
	var J, v, ax, bD, ay, bE, az, h, aA, bF, bG, bH, aB, bI, aC, aD int32
	var bJ, K int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int64
	_, _, _ = aO, a9, bC
	aE = m.G0
	b = aE - 80
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if L != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
c:
	m.G0 = b + 80
	m.StepsLeft = c
	return
m:
	d = l0 + 44
	e = b + 8
	f = L
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+34)))
	if aF == 1 {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+44))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if bG&1 != 0 {
		goto q
	}
	aD = aA
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aD
	goto c
a:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	K = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = K
	if K != 0 {
		f = K
		goto o
	}
	goto n
p:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if aG&1 == w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	m.StepsLeft = c - 1
	aJ = Fn7120(m, e, f, 0)
	a = m.M
	c = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	switch aK - 1 {
	case 0:
		goto f
	case 1:
		goto t
	default:
	}
b:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aT
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+112)) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if aV != 0 {
		goto u
	}
v:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	switch aW {
	case 0:
		goto a
	case 1:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 2
	bN = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = bU
x:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	C = bf
g:
	if C == 0 {
		goto a
	}
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+53)) = uint8(bg)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 2
	goto c
t:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aP != 0 {
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if aQ&1 == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if aR == 1 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(aS)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 6
	goto b
f:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aL != 8 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(aM)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if aN == 1 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	m.StepsLeft = c - 1
	aO = Fn7120(m, e, P, x)
	a = m.M
	c = m.StepsLeft
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	aH = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	O = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if O == N {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	aI = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	goto b
A:
	if x != 0 {
		goto C
	}
	Q = 0
D:
	*(*int32)(unsafe.Add(a, uint32(P)+36)) = Q
	goto B
C:
	Q = x | 1
	goto D
y:
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = S
	goto z
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	goto v
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	switch ah {
	case 0, 7:
		goto F
	default:
	}
	ai = l0 + 16
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aj = E & 3
	if 2 <= uint32(aj) {
		goto G
	}
	G = E & -4
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	if bl&1 != 0 {
		goto H
	}
	l = G
I:
	bn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	if bn&1 != 0 {
		goto J
	}
	ak = l
K:
	bp = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	n = bp
h:
	al = *(*int32)(unsafe.Add(a, uint32(D-16)))
	if al&2 != 0 {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if al&256 != 0 {
		goto M
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)+4))
	p = *(*int32)(unsafe.Add(a, uint32(by&-4)+24))
	at = *(*int32)(unsafe.Add(a, uint32(p)+28))
	au = at + p
	if au != 0 {
		goto N
	}
	H = 4
O:
	bz = *(*int32)(unsafe.Add(a, uint32(p)+32))
	av = bz - at
	aw = int32(uint32(av) >> 3)
	if uint32(av) < 8 {
		v = 0
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	q = am - bB
	r = 0
	I = aw
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = int32(uint32(I-r)>>1) + r
	t = *(*int32)(unsafe.Add(a, uint32(H+s<<3)))
	if t == q {
		goto Q
	}
	bC = base.B2i32(uint32(q) < uint32(t))
	if uint32(q) < uint32(t) {
		goto R
	}
	u = I
S:
	if uint32(q) < uint32(t) {
		goto T
	}
	J = s + 1
U:
	if u != J {
		r = J
		I = u
		goto P
	}
	v = u
i:
	if uint32(aw) <= uint32(v) {
		goto V
	}
	ax = H + v<<3
W:
	bD = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if ay != 0 {
		goto X
	}
	az = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(ai))) = bD&268435455 + az
Z:
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 1
	bK = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bM
	aX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aX
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if int32(1)<<(uint(y)%32)&395 != 0 {
		goto ab
	}
	T = 0
ac:
	if T == 0 {
		goto ad
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	switch Z - 1 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
		ad = Z
	}
ag:
	switch ad {
	case 0:
		goto a
	case 1:
		goto e
	case 2:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	T = base.B2i32(uint32(y) <= 8)
	goto ac
ad:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aY&15 == 1 {
		goto ah
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if a1 == 0 {
		goto j
	}
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(a2)
j:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = a3 & 15
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y
	switch Y - 3 {
	case 0, 5:
		goto ai
	default:
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
ai:
	goto aa
ah:
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 7 < uint32(j) {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	k = aZ - g
	if int32(1)<<(uint(j)%32)&147 != 0 {
		goto l
	}
	if j == 2 {
		goto aj
	}
	if j != 6 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(g-4)))
	switch z - 7 {
	case 0, 3, 4:
		goto ak
	default:
	case 2:
		goto l
	}
	U = k - 12
	if uint32(z) < 13 {
		i = U
		goto d
	}
	V = -1
	W = z << 5
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[42]))))
	a0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[43])))
	i = U - (base.I32_popcnt(int32(int64(V<<(uint(X<<1)%32))^int64(V))&a0&357913941)+X)<<2
d:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = base.I64_extend_i32_u(i) | 4294967296
	goto j
aj:
	i = k - 12
	goto d
k:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8600828
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	i = k - 16
	goto d
l:
	i = k - 16
	goto d
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	switch ah - 3 {
	case 0, 5:
		goto a
	default:
		goto E
	}
af:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if B != 0 {
		C = B
		goto g
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bb&1 == 0 {
		C = B
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	if bc == 1 {
		goto al
	}
	ag = ae
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 0
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(be)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 1
	goto e
ae:
	if y != 8 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	A = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	if a7 == 1 {
		goto an
	}
	ac = aa
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 2
	m.StepsLeft = c - 1
	a9 = Fn7120(m, d, ac, A)
	a = m.M
	c = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ad = ba
	goto ag
an:
	if A != 0 {
		goto ap
	}
	ab = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(aa)+36)) = ab
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ac = a8
	goto ao
ap:
	ab = A | 1
	goto aq
al:
	*(*int32)(unsafe.Add(a, uint32(ae)+36)) = af
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ag = bd
	goto am
F:
	m.StepsLeft = c - 1
	Fn4940(m, l0+120, d)
	a = m.M
	c = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bh
	goto c
V:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if aj == 3 {
		goto ar
	}
	F = E & -4
	bi = 0
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	if bj&1 == bi {
		n = F
		goto h
	}
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	n = bk & -8
	goto h
H:
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	l = bm & -8
	goto I
J:
	bo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)))))
	ak = bo & -8
	goto K
L:
	bq = *(*int32)(unsafe.Add(a, uint32(D-44)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bq
	goto Z
M:
	br = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+112))
	an = *(*int32)(unsafe.Add(a, uint32(bt)+776))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+152))
	bu = *(*int32)(unsafe.Add(a, uint32(an)+148))
	ap = 20
	o = bu + ao*ap - ap
	aq = ao + 1
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ar = aq - 1
	if ar == 0 {
		goto at
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	as = o - 20
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bw+bx != am {
		o = as
		aq = ar
		goto as
	}
	ax = as + 24
	goto W
at:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8598208
	base.Wasm_trap_unreachable()
	for {
	}
N:
	H = au
	goto O
Q:
	v = s
	goto i
R:
	u = s
	goto S
T:
	J = r
	goto U
X:
	bE = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	az = bE + 33
	goto Y
q:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if bH == h {
		goto au
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aB
	bI = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bI
	aC = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aC
	if aC == 0 {
		goto a
	}
	aD = aB
	goto r
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto a
}
func Fn6904(m *base.Module, l0 int32, l1 int32) int32 {
	var C uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bv, k, h, bw, c, ak, al, am, an, bx, D, o, ao, by, ap, aq int32
	var p, bz, ar, as, at, au, E, F, G, H, I, bA, J, q, bB, K int32
	var L, N, bC, bD, bE, bF, bG, bH, bI, bJ, r, av, bK, bL, bM, i int32
	var bN, aw, ax, g, n, s, ay, O, az, t, u, aA, aB, bO, aC, aD int32
	var aE, aF, P, d, aG, bP, bQ, bR, bS, bT, aH, bU, aI, aJ, bV, bW int32
	var aK, aL, Q, aM, aN, R, v, w, aO, S, aP, aQ, bX, aR, T, aS int32
	var aT, U, e, aU, bY, bZ, b0, b1, b2, aV, b3, aW, aX, b4, b5, aY int32
	var b6, V, W, X, aZ, x, b7, a0, Y, b8, a1, a2, b9, j, a3, f int32
	var ca, l, cb, a4, cc, a5, a6, a7, a8, cd, a9, ce, cf, cg, ba, ch int32
	var ci, bb, cj, ck, cl, bc, cm, bd, Z, y, be, cn, bf, bg, z, co int32
	var bh, bi, bj, bk, aa, ab, ac, ad, ae, cp, af, A, cq, ag, ah, bl int32
	var cr, cs, bm, ct, B, cu, cv, cw, bn, cx, cy, bo, cz, cA, bp, cB int32
	var cC, cD, cE, ai, cF, cG, bq, cH, br, cI, cJ, bs, cK, cL, bt, cM int32
	var cN, cO, cP, aj, cQ, cR, bu, cS int32
	var cT, cU, cV int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bB, bQ, bR, bS, bT, bU, bV, bZ, b0, b1, b2, b3, b4, b9, cf, ch
	_, _, _, _, _, _, _ = ck, cm, cq, cF, cH, cQ, cS
	bv = m.G0
	k = bv - 16
	m.G0 = k
	h = 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	if bw == 0 {
		goto s
	}
	bl = h
t:
	m.G0 = k + 16
	m.StepsLeft = b
	return bl
m:
	br = 8530192
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+40)))
	m.StepsLeft = b - 1
	bs = Fn927(m, cJ)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, _consts[44]))
	if cK < 0 {
		goto u
	}
	m.StepsLeft = b - 1
	cL = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bt = cL
v:
	cM = *(*int32)(unsafe.Add(a, _consts[45]))
	cN = *(*int32)(unsafe.Add(a, _consts[46]))
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if cO == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	cP = Fn1018(m, br)
	a = m.M
	b = m.StepsLeft
	aj = 25925896
	m.StepsLeft = b - 1
	cQ = Fn985(m, br, cP, 1, aj)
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
w:
	m.StepsLeft = b - 1
	cR = Fn1018(m, bs)
	a = m.M
	b = m.StepsLeft
	bu = 25925896
	m.StepsLeft = b - 1
	cS = Fn985(m, bs, cR, 1, bu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = cN
	*(*int32)(unsafe.Add(a, _consts[45])) = cM
	if base.B2i32(bt == 0) == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bn = 8530256
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx+40)))
	m.StepsLeft = b - 1
	bo = Fn927(m, cy)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, _consts[44]))
	if cz < 0 {
		goto z
	}
	m.StepsLeft = b - 1
	cA = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bp = cA
A:
	cB = *(*int32)(unsafe.Add(a, _consts[45]))
	cC = *(*int32)(unsafe.Add(a, _consts[46]))
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if cD == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	cE = Fn1018(m, bn)
	a = m.M
	b = m.StepsLeft
	ai = 25925896
	m.StepsLeft = b - 1
	cF = Fn985(m, bn, cE, 1, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ai)
	a = m.M
	b = m.StepsLeft
B:
	m.StepsLeft = b - 1
	cG = Fn1018(m, bo)
	a = m.M
	b = m.StepsLeft
	bq = 25925896
	m.StepsLeft = b - 1
	cH = Fn985(m, bo, cG, 1, bq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = cC
	*(*int32)(unsafe.Add(a, _consts[45])) = cB
	if base.B2i32(bp == 0) == 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cw = m.G1
	*(*int32)(unsafe.Add(a, uint32(cw+40))) = ah
	goto m
F:
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(cv+40))) = a3
	goto n
G:
	bm = 0
	ct = m.G0
	B = ct - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(B))) = bm
	m.StepsLeft = b - 1
	cu = Fn10873(m, 8584077, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = cu
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cs = m.G1
	*(*int32)(unsafe.Add(a, uint32(cs+40))) = L
	goto m
J:
	cr = m.G1
	*(*int32)(unsafe.Add(a, uint32(cr+40))) = ak
	goto n
s:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l0
	c = l0 + 20
	m.StepsLeft = b - 1
	ak = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		goto J
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if 4 <= uint32(al) {
		goto K
	}
	am = 0
L:
	an = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+12)) = uint16(an)
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bx + an
	*(*uint8)(unsafe.Add(a, uint32(k)+14)) = uint8(am)
	D = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = o & 128
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = o & 15
	if ap == D {
		F = D
		G = D
		goto c
	}
	aq = m.G1
	p = aq + 52
	bz = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bz != ar&1073741823 {
		K = 63
		goto d
	}
	if o&3 != 1 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if as == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as - 1
	L = 0
M:
	if L != 0 {
		goto I
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	switch N {
	case 0, 2, 4, 6:
		j = h
		goto a
	case 1:
		goto N
	case 3:
		goto O
	case 5:
		goto P
	default:
	}
	if 4 <= uint32((N-7)&255) {
		goto H
	}
	if N != 7 {
		j = h
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	r = int32(uint32(bD) >> 1)
e:
	if uint32(r) < 256 {
		j = h
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[49]))
	bK = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(bK) < 2 {
		j = h
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if uint32(bL) < 2 {
		j = h
		goto a
	}
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if bM&1 == 0 {
		j = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+600))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+596))
	if bN == aw {
		goto Q
	}
	a0 = aw
R:
	Y = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(i)+596)) = Y
	if Y == 0 {
		goto G
	}
	cV = *(*int64)(unsafe.Add(a, uint32(i)+4040))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+592))
	a1 = b8 + Y<<4
	*(*int32)(unsafe.Add(a, uint32(a1-8))) = l0
	*(*int64)(unsafe.Add(a, uint32(a1-16))) = cV
	a2 = 1
	b9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0))), base.Ui32(a2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+106)) = uint8(a2)
	j = h
a:
	m.StepsLeft = b - 1
	a3 = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		goto F
	}
	f = l0 + 44
	ca = m.G0
	l = ca - 16
	m.G0 = l
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = cb - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cc == 0 {
		goto f
	}
	a5 = l0 + 48
	a6 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	a7 = a6 + 8
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+16)))
	if 4 <= uint32(a8) {
		goto S
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cd
	a9 = l + 8
	ce = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn6900(m, a7, a9, ce)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cf = Fn5928(m, a9)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ba = 1
	if uint32(cg-ba) <= uint32(ba) {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
f:
	m.G0 = l + 16
	bd = j
V:
	Z = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	be = y & 128
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bf = y & 15
	if bf == Z {
		ab = Z
		ac = Z
		goto g
	}
	bg = m.G1
	z = bg + 52
	co = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if co != bh&1073741823 {
		ag = 63
		goto h
	}
	if y&3 != 1 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bi == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bi - 1
	ah = 0
W:
	if ah != 0 {
		goto E
	}
	bl = bd
	goto t
K:
	switch al - 4 {
	case 0, 1, 2, 3:
		goto X
	case 4, 5, 6:
		bd = h
		goto V
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
X:
	am = 1
	goto L
d:
	L = K
	goto M
c:
	H = l0 + 24
Y:
	C++
	if C&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	bA = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(H))), base.Ui32(I), base.Ui32(F)))
	if I != bA {
		goto Y
	}
	J = 0
	if base.B2i32(ap == J)|base.B2i32(ao == J) == J {
		goto Z
	}
aa:
	q = 0
	if base.B2i32(by == q)&base.B2i32(q <= I) != 0 {
		K = q
		goto d
	}
	bB = base.AtomicNotify(m, H, int32(0), int32(1))
	K = q
	goto d
o:
	if ao != 0 {
		goto ab
	}
ac:
	at = ar << 1 & (o << 29) >> 31 & 2147483647
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(au))) = E
	if E == aq+124 {
		F = at
		G = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(E-4))) = au
	F = at
	G = p
	goto c
ab:
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = l0 + 36
	goto ac
Z:
	*(*int32)(unsafe.Add(a, uint32(G)+80)) = 0
	goto aa
P:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	r = int32(uint32(bJ) >> 1)
	goto e
O:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	r = bH
	goto e
N:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	r = bF
	goto e
ad:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto a
Q:
	ax = 0
	g = i + 592
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n != i+608 {
		goto ae
	}
	ay = 0
	m.StepsLeft = b - 1
	O = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if O == ay {
		x = ay
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if az == 0 {
		goto i
	}
	t = O
	u = n
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(t))) = cT
	aA = 8
	aB = u + aA
	bO = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(t+aA))) = bO
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = 16
	aD = u + aC
	if uint32(aD) < uint32(n+az<<4) {
		t = t + aC
		u = aD
		goto af
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aE == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	P = aF
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if d == 0 {
		goto j
	}
	aG = 1
	bP = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(aG)))
	if bP != aG {
		goto j
	}
	m.StepsLeft = b - 1
	bQ = Fn5928(m, d+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bR = Fn5928(m, d+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bS = Fn5928(m, d+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bT = Fn5928(m, d+60)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if aH != 0 {
		goto ah
	}
ai:
	m.StepsLeft = b - 1
	aI = Fn932(m, d+20)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		goto aj
	}
	bW = m.G1
	*(*int32)(unsafe.Add(a, uint32(bW+40))) = aI
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if x == 0 {
		goto ad
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+596))
	a0 = b7
	goto R
q:
	x = aZ
	goto b
r:
	aZ = 1
	goto q
k:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	goto r
ak:
	Q = 1
	aM = 0
	aN = s << 5
	R = s<<(uint(Q)%32) | base.B2i32(15 < uint32(Q<<(uint(aM-base.I32_clz(aN-Q))%32)-aN))
	m.StepsLeft = b - 1
	v = Fn1061(m, R<<4)
	a = m.M
	b = m.StepsLeft
	if v == aM {
		aZ = ax
		goto q
	}
	w = ax
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = w + v
	S = w + n
	cU = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(aO))) = cU
	aP = 8
	aQ = S + aP
	bX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aO+aP))) = bX
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = 16
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aT = T + aS<<4
	if uint32(S+aR) < uint32(aT) {
		w = w + aR
		goto al
	}
	if aS == 0 {
		goto am
	}
	U = T
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if e == 0 {
		goto l
	}
	aU = 1
	bY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(aU)))
	if bY != aU {
		goto l
	}
	m.StepsLeft = b - 1
	bZ = Fn5928(m, e+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b0 = Fn5928(m, e+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b1 = Fn5928(m, e+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b2 = Fn5928(m, e+60)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if aV != 0 {
		goto ao
	}
ap:
	m.StepsLeft = b - 1
	aW = Fn932(m, e+20)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		goto aq
	}
	b5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b5+40))) = aW
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = b - 1
	aL = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		V = n
		W = aL
		X = 1
		goto k
	}
	x = 0
	goto b
ae:
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s == 0 {
		goto ar
	}
	if uint32(s) < 67108864 {
		goto ak
	}
	x = 0
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	goto r
j:
	aK = P + 16
	if uint32(aK) < uint32(aF+aE<<4) {
		P = aK
		goto ag
	}
	goto i
as:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto j
ah:
	if uint32(aH) <= 2 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	goto ai
at:
	m.StepsLeft = b - 1
	bU = Fn5928(m, d+48)
	a = m.M
	b = m.StepsLeft
	goto au
aj:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if 8 <= uint32(aJ) {
		goto av
	}
	m.StepsLeft = b - 1
	bV = Fn5928(m, d+8)
	a = m.M
	b = m.StepsLeft
aw:
	goto as
av:
	if uint32(aJ) < 11 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
am:
	V = T
	W = v
	X = R
	goto k
ax:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	V = b6
	W = v
	X = R
	goto k
l:
	aY = U + 16
	if uint32(aY) < uint32(aT) {
		U = aY
		goto an
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto l
ao:
	if uint32(aV) <= 2 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	goto ap
az:
	m.StepsLeft = b - 1
	b3 = Fn5928(m, e+48)
	a = m.M
	b = m.StepsLeft
	goto aA
aq:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if 8 <= uint32(aX) {
		goto aB
	}
	m.StepsLeft = b - 1
	b4 = Fn5928(m, e+8)
	a = m.M
	b = m.StepsLeft
aC:
	goto ay
aB:
	if uint32(aX) < 11 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	ci = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ci
	bb = l + 12
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn6901(m, a7, bb, cj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ck = Fn5928(m, bb)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bc = 1
	if uint32(cl-bc) <= uint32(bc) {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	goto f
S:
	switch a8 - 4 {
	case 0, 1, 2, 3, 5:
		goto aD
	case 4:
		goto aG
	case 6:
		goto aH
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596313
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8601643
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	ch = Fn5928(m, a5)
	a = m.M
	b = m.StepsLeft
	goto U
aE:
	m.StepsLeft = b - 1
	cm = Fn5928(m, a5)
	a = m.M
	b = m.StepsLeft
	goto aF
h:
	ah = ag
	goto W
g:
	ad = l0 + 24
aI:
	C++
	if C&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	cp = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ad))), base.Ui32(ae), base.Ui32(ab)))
	if ae != cp {
		goto aI
	}
	af = 0
	if base.B2i32(bf == af)|base.B2i32(be == af) == af {
		goto aJ
	}
aK:
	A = 0
	if base.B2i32(cn == A)&base.B2i32(A <= ae) != 0 {
		ag = A
		goto h
	}
	cq = base.AtomicNotify(m, ad, int32(0), int32(1))
	ag = A
	goto h
p:
	if be != 0 {
		goto aL
	}
aM:
	bj = bh << 1 & (y << 29) >> 31 & 2147483647
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aa
	if aa == bg+124 {
		ab = bj
		ac = z
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aa-4))) = bk
	ab = bj
	ac = z
	goto g
aL:
	*(*int32)(unsafe.Add(a, uint32(z)+80)) = l0 + 36
	goto aM
aJ:
	*(*int32)(unsafe.Add(a, uint32(ac)+80)) = 0
	goto aK
z:
	bp = 0
	goto A
C:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto D
u:
	bt = 0
	goto v
x:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto y
}
func Fn7101(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bN, c, bO, e, az, r, i, aA, aB, L, N, aC, aD, O, P int32
	var Q, R, S, z, aE, aF, T, U, aG, u, bP, bQ, aH, aI, bR, bS int32
	var j, aJ, V, A, aK, d, aL, s, k, aM, aN, W, X, aO, aP, Y int32
	var Z, aa, ab, ac, B, aQ, aR, ad, ae, aS, v, bT, bU, aT, aU, bV int32
	var bW, bX, aV, bY, aW, w, aX, af, bZ, aY, f, aZ, t, l, a0, a1 int32
	var ag, ah, a2, a3, ai, aj, ak, al, am, C, a4, a5, an, ao, a6, x int32
	var b0, b1, a7, a8, b2, b3, g, h, b4, b5, b6, a9, ap, b7, ba, bb int32
	var bc, bd, aq, be, bf, b8, bg, bh, ar, bi, bj, b9, bk, bl, n, bm int32
	var ca, D, bn, cb, bo, cc, bp, E, bq, cd, br, ce, bs, F, bt, cf int32
	var bu, G, bv, cg, bw, H, bx, ch, by, I, bz, ci, bA, J, bB, cj int32
	var bC, as, at, au, p, o, bD, ck, bE, av, aw, q, bF, cl, bG, ax int32
	var ay, K int32
	var bH, bI, bJ, bK, bL, bM, cm, cn, co int64
	_, _, _, _, _, _ = bS, bX, b3, b4, b5, b6
	y = 0
	bN = m.G0
	c = bN - 48
	m.G0 = c
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bO != 0 {
		goto w
	}
	j = y
x:
	aJ = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if V == aJ {
		g = aJ
		h = y
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = A + V
	if uint32(aK) < uint32(A) {
		goto y
	}
	if A != aK {
		goto z
	}
	aW = V
	w = y
	aX = A
A:
	af = aX + aW
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = af + bZ
	if uint32(aY) < uint32(af) {
		goto B
	}
	if af == aY {
		goto C
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	f = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto D
	}
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = bM
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bM
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aZ
	t = base.I32_wrap_i64(bL)
	if t != 0 {
		goto E
	}
	a7 = aZ
	a8 = 0
F:
	if t != 0 {
		goto G
	}
H:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b2 + t
	b3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(int32(1))))
	g = f
	h = w
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	if h != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	if g != 0 {
		goto M
	}
N:
	a9 = 1
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap != 0 {
		goto O
	}
	bc = a9
	bd = y
P:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aq != 0 {
		goto Q
	}
	bg = 0
	bh = a9
R:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ar == 0 {
		goto S
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bi != 0 {
		goto T
	}
	bj = 1
U:
	b9 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	bk = bj
	bl = b9
V:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bd
	n = c + 12
	bm = 0
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ca
	if D == bm {
		goto h
	}
	bn = 1
	cb = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(D))), base.Ui32(bn)))
	if cb != bn {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bo != 1 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
h:
	cc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bp
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cc
	if E == bp {
		goto i
	}
	bq = 1
	cd = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(E))), base.Ui32(bq)))
	if cd != bq {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if br != 1 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
i:
	ce = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bs
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ce
	if F == bs {
		goto j
	}
	bt = 1
	cf = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(F))), base.Ui32(bt)))
	if cf != bt {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if bu != 1 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
j:
	cm = *(*int64)(unsafe.Add(a, uint32(n)+28))
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(n)+20))
	*(*int64)(unsafe.Add(a, uint32(l1)+20)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(n)+12))
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = co
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if G == 0 {
		goto k
	}
	bv = 1
	cg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(G))), base.Ui32(bv)))
	if cg != bv {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bw != 1 {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
k:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if H == 0 {
		goto l
	}
	bx = 1
	ch = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(H))), base.Ui32(bx)))
	if ch != bx {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if by != 1 {
		goto ae
	}
af:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
l:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I == 0 {
		goto m
	}
	bz = 1
	ci = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(I))), base.Ui32(bz)))
	if ci != bz {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if bA != 1 {
		goto ag
	}
ah:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
m:
	J = 1
	if g == 0 {
		p = J
		o = h
		goto e
	}
	bB = 1
	cj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(bB)))
	if cj != bB {
		p = J
		o = h
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bC == 1 {
		as = J
		at = g
		au = h
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, bC)
	a = m.M
	b = m.StepsLeft
	as = J
	at = g
	au = h
n:
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
	p = as
	o = au
e:
	if o == 0 {
		q = p
		goto f
	}
	bD = 1
	ck = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(bD)))
	if ck != bD {
		q = p
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bE == 1 {
		av = p
		aw = o
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, bE)
	a = m.M
	b = m.StepsLeft
	av = p
	aw = o
o:
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	q = av
f:
	if j == 0 {
		K = q
		goto g
	}
	bF = 1
	cl = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(bF)))
	if cl != bF {
		K = q
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bG == 1 {
		ax = q
		ay = j
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
	ax = q
	ay = j
p:
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	K = ax
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return K
B:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8620411
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8620411
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bH = *(*int64)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	e = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto ai
	}
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = bI
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bI
	az = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az
	r = base.I32_wrap_i64(bH)
	if r != 0 {
		goto aj
	}
	aH = az
	aI = 0
ak:
	if r != 0 {
		goto al
	}
am:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bR + r
	bS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(int32(1))))
	j = e
	goto x
ai:
	K = 0
	goto g
aj:
	i = e + 4
	aA = 1
	if r != aA {
		goto an
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O == 1 {
		T = aA
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if P == 0 {
		goto ao
	}
	if 1073741823 < uint32(P) {
		goto ap
	}
	Q = 1
	R = P << (uint(Q) % 32)
	S = O
	z = R | base.B2i32(R != Q<<(uint(0-base.I32_clz(R-Q))%32))
r:
	m.StepsLeft = b - 1
	aE = Fn1064(m, S, z)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	aF = 1
ar:
	u = aF
a:
	if u == 0 {
		goto as
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = bP
	aI = bQ
	goto ak
q:
	m.StepsLeft = b - 1
	U = Fn1061(m, T)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto at
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aG != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	u = 1
	goto a
an:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	L = aB + r
	if base.B2i32(uint32(L) < uint32(aB))|base.B2i32(1073741823 < uint32(L)) != 0 {
		aF = 0
		goto ar
	}
	N = 1
	aC = N << (uint(0-base.I32_clz(L-N)) % 32)
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if aD != N {
		S = aD
		z = aC
		goto r
	}
	T = aC
	goto q
ao:
	S = O
	z = 1
	goto r
ap:
	u = 0
	goto a
aq:
	u = 0
	goto a
at:
	u = 0
	goto a
au:
	base.MemoryCopy(m, U, int32(1), aG)
	goto av
as:
	ax = 0
	ay = e
	goto p
al:
	base.MemoryCopy(m, aH+aI, base.I32_wrap_i64(int64(uint64(bH)>>32)), r)
	goto am
z:
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	d = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto aw
	}
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = bK
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bK
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aL
	s = base.I32_wrap_i64(bJ)
	if s != 0 {
		goto ax
	}
	aT = aL
	aU = 0
ay:
	if s != 0 {
		goto az
	}
aA:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bV + s
	bW = 0
	bX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(int32(1))))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aV == bW {
		goto aB
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = aV
	w = d
	aX = bY
	goto A
aw:
	q = 0
	goto f
ax:
	k = d + 4
	aM = 1
	if s != aM {
		goto aC
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if Y == 1 {
		ad = aM
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Z == 0 {
		goto aD
	}
	if 1073741823 < uint32(Z) {
		goto aE
	}
	aa = 1
	ab = Z << (uint(aa) % 32)
	ac = Y
	B = ab | base.B2i32(ab != aa<<(uint(0-base.I32_clz(ab-aa))%32))
t:
	m.StepsLeft = b - 1
	aQ = Fn1064(m, ac, B)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	aR = 1
aG:
	v = aR
b:
	if v == 0 {
		goto aH
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aT = bT
	aU = bU
	goto ay
s:
	m.StepsLeft = b - 1
	ae = Fn1061(m, ad)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto aI
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aS != 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	v = 1
	goto b
aC:
	aN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	W = aN + s
	if base.B2i32(uint32(W) < uint32(aN))|base.B2i32(1073741823 < uint32(W)) != 0 {
		aR = 0
		goto aG
	}
	X = 1
	aO = X << (uint(0-base.I32_clz(W-X)) % 32)
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if aP != X {
		ac = aP
		B = aO
		goto t
	}
	ad = aO
	goto s
aD:
	ac = Y
	B = 1
	goto t
aE:
	v = 0
	goto b
aF:
	v = 0
	goto b
aI:
	v = 0
	goto b
aJ:
	base.MemoryCopy(m, ae, int32(1), aS)
	goto aK
aH:
	av = 0
	aw = d
	goto o
az:
	base.MemoryCopy(m, aT+aU, base.I32_wrap_i64(int64(uint64(bJ)>>32)), s)
	goto aA
aB:
	g = 0
	h = d
	goto d
C:
	g = 0
	h = w
	goto d
D:
	p = 0
	o = w
	goto e
E:
	l = f + 4
	a0 = 1
	if t != a0 {
		goto aL
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if ai == 1 {
		an = a0
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aj == 0 {
		goto aM
	}
	if 1073741823 < uint32(aj) {
		goto aN
	}
	ak = 1
	al = aj << (uint(ak) % 32)
	am = ai
	C = al | base.B2i32(al != ak<<(uint(0-base.I32_clz(al-ak))%32))
v:
	m.StepsLeft = b - 1
	a4 = Fn1064(m, am, C)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	a5 = 1
aP:
	x = a5
c:
	if x == 0 {
		goto aQ
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a7 = b0
	a8 = b1
	goto F
u:
	m.StepsLeft = b - 1
	ao = Fn1061(m, an)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto aR
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a6 != 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	x = 1
	goto c
aL:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ag = a1 + t
	if base.B2i32(uint32(ag) < uint32(a1))|base.B2i32(1073741823 < uint32(ag)) != 0 {
		a5 = 0
		goto aP
	}
	ah = 1
	a2 = ah << (uint(0-base.I32_clz(ag-ah)) % 32)
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a3 != ah {
		am = a3
		C = a2
		goto v
	}
	an = a2
	goto u
aM:
	am = ai
	C = 1
	goto v
aN:
	x = 0
	goto c
aO:
	x = 0
	goto c
aR:
	x = 0
	goto c
aS:
	base.MemoryCopy(m, ao, int32(1), a6)
	goto aT
aQ:
	as = 0
	at = f
	au = w
	goto n
G:
	base.MemoryCopy(m, a7+a8, base.I32_wrap_i64(int64(uint64(bL)>>32)), t)
	goto H
I:
	b4 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(int32(1))))
	goto J
K:
	b5 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(int32(1))))
	goto L
M:
	b6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(int32(1))))
	goto N
O:
	b7 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if ba != 0 {
		goto aU
	}
	bb = 1
aV:
	bc = bb
	bd = b7
	goto P
aU:
	bb = ba
	goto aV
Q:
	be = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if be != 0 {
		goto aW
	}
	bf = 1
aX:
	b8 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	bg = b8
	bh = bf
	goto R
aW:
	bf = be
	goto aX
S:
	bk = 1
	bl = 0
	goto V
T:
	bj = bi
	goto U
W:
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1062(m, br)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, bu)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1062(m, by)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1062(m, bA)
	a = m.M
	b = m.StepsLeft
	goto ah
}
func Fn7242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aB, b, G, H, I, aC, f, J, K, L, aD, t, aE, N, O, aF int32
	var aG, p, P, aH, aI, u, v, aJ, aK, aL, aM, aN, w, aO, aP, aQ int32
	var aR, Q, i, aS, R, aT, S, T, U, aU, V, W, aV, x, X, Y int32
	var aW, d, aX, Z, aa, aY, ab, aZ, ac, a0, a1, a2, a3, ad, ae, a4 int32
	var af, ag, a5, ah, a6, a7, a8, ai, a9, k, ba, bb, bc, l, bd, e int32
	var be, y, bf, n, aj, ak, bg, h, bh, bi, bj, bk, al, am, bl, an int32
	var ao, z, A, bm, bn, ap, bo, aq, bp, bq, br, o, bs, bt, B, bu int32
	var bv, C, bw, bx, by, bz, q, bA, bB, ar, bC, bD, bE, bF, r int32
	var bG, as, g, s, j, D, E, F, at, au, bH, av, aw, ax, ay int64
	var az, aA float64
	_, _, _, _ = bh, bi, bj, bq
	aB = m.G0
	b = aB - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l1
	G = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = base.B2i32(bG == -506806140923)
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(H)
	if H == 0 {
		goto l
	}
	if l1 == 0 {
		goto m
	}
	as = *(*int64)(unsafe.Add(a, uint32(G)))
	if as&-4294967296 != -498216206336 {
		goto n
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+160)) = uint32(as)
	L = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 152
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aD
	t = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = -523986010112
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	N = b + 160
	O = b + 144
	m.StepsLeft = c - 1
	aF = Fn5493(m, l0, N, 8514492, O)
	a = m.M
	c = m.StepsLeft
	if aF != 0 {
		goto o
	}
	ar = 0
p:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	r = ar
c:
	m.G0 = b + 176
	m.StepsLeft = c
	return r
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25518924
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b+32, 1)
	a = m.M
	c = m.StepsLeft
	r = 0
	goto c
m:
	I = 0
	aC = m.G0
	f = aC - 144
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 1
	J = f + 96
	m.StepsLeft = c - 1
	Fn1068(m, J, f+32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	K = f + 48
	m.StepsLeft = c - 1
	Fn1068(m, K, f+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(f))) = 8483616
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	m.StepsLeft = c - 1
	Fn1069(m, l0, 2, f)
	a = m.M
	c = m.StepsLeft
	m.G0 = f + 144
	r = I
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8483554
	m.StepsLeft = c - 1
	Fn11038(m, l0, 387, b+16, 3)
	a = m.M
	c = m.StepsLeft
	r = 0
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = -523986010112
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aG
	p = 0
	P = b + 128
	m.StepsLeft = c - 1
	aH = Fn5493(m, l0, N, 8501439, P)
	a = m.M
	c = m.StepsLeft
	if aH == p {
		q = p
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 510
	m.StepsLeft = c - 1
	aI = Fn7383(m, l0, P, b+112)
	a = m.M
	c = m.StepsLeft
	if aI == 0 {
		q = p
		goto d
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+112))
	s = g & 510
	if base.B2i32(s != 232)&base.B2i32(s != 210) == 0 {
		goto q
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+144))
	D = j & -4294967296
	if D != -541165879296 {
		goto r
	}
	i = base.B2i32(base.I32_wrap_i64(j) != 0)
a:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 72 | 4
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25394872
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	R = 56
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + R
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + R
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	S = b - -64
	T = b + 96
	if uint64(s) <= 237 {
		goto s
	}
	if l1 == 1 {
		goto t
	}
	V = l2 + 24
u:
	aw = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if aw&-4294967296 == -523986010112 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	W = 0
	m.StepsLeft = c - 1
	aV = Fn7431(m, l0, S, b+8, T, base.B2i32(g&506 == 248))
	a = m.M
	c = m.StepsLeft
	if aV == W {
		C = W
		goto h
	}
g:
	x = b + 164
	X = 75
	Y = 0
	aW = m.G0
	d = aW - 32
	m.G0 = d
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = d + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Y
	aa = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aY&1 == Y {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+aZ<<3)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ab-16)))
	if ac == a0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	m.StepsLeft = c - 1
	a1 = Fn6852(m, l0, d+28, X, d+16)
	a = m.M
	c = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	if a1 == 0 {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ad != 0 {
		k = ad
		goto e
	}
i:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	af = *(*int32)(unsafe.Add(a, uint32(a4+56)))
	ag = 600
	a5 = *(*int32)(unsafe.Add(a, uint32(af+ag)))
	if a5 != 0 {
		goto w
	}
	ah = ae + 72
	m.StepsLeft = c - 1
	a6 = Fn6632(m, l0, ah, X, 1)
	a = m.M
	c = m.StepsLeft
	if a6 == 0 {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+56)))
	ai = a8
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(ai+ag)+4))
	k = a9
e:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	m.G0 = d + 32
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc
	if k == 0 {
		goto z
	}
	l = 0
	bd = m.G0
	e = bd - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	be = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(be)
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	m.StepsLeft = c - 1
	y = Fn6850(m, l0, 25520536, b+48, e+4)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = y
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bf
	if y == l {
		o = l
		goto f
	}
	m.StepsLeft = c - 1
	n = Fn1061(m, 24)
	a = m.M
	c = m.StepsLeft
	if n == 0 {
		goto A
	}
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(n))) = 510
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(y+16))) = base.I64_extend_i32_u(i) | -515396075520
	aj = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ak = aj & -1048576
	bg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bg != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	bh = 48
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	bj = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h)+48)), base.Ui32(int32(24))))
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	al = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if uint32(bk) < uint32(al) {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	bl = *(*int32)(unsafe.Add(a, uint32(am)+968))
	if bl != 0 {
		goto b
	}
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if ao == -1 {
		goto B
	}
	z = ao
C:
	if uint32(an) < uint32(z) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3485(m, am+832, h, 5, an, z)
	a = m.M
	c = m.StepsLeft
b:
	A = 24
	*(*int64)(unsafe.Add(a, uint32(aj+A))) = base.I64_extend_i32_u(n)
	bm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+A)))
	m.StepsLeft = c - 1
	Fn7174(m, bn, b+88)
	a = m.M
	c = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(ap+A)))
	ay = *(*int64)(unsafe.Add(a, uint32(bo)))
	if ay&510 != 200 {
		o = ap
		goto f
	}
	aq = base.I32_wrap_i64(int64(uint64(ay) >> 9))
	bp = *(*int32)(unsafe.Add(a, uint32(aq)))
	bq = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aq-bp))), base.Ui32(int32(1))))
	br = *(*int32)(unsafe.Add(a, uint32(e)+28))
	o = br
f:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	m.G0 = e + 32
	if o == 0 {
		B = l
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(o) | -498216206336
	B = 1
j:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	C = B
h:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	q = C
d:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	ar = q
	goto p
q:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 402, 0, 3)
	a = m.M
	c = m.StepsLeft
	q = p
	goto d
D:
	if j&-17179869184 == -532575944704 {
		i = 0
		goto a
	}
	if uint64(j) <= 18446743528248705023 {
		goto E
	}
	if D == -485331304448 {
		i = 1
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(O)))
	F = E & -4294967296
	if F != -493921239040 {
		goto F
	}
G:
	aR = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E))+4))
	Q = base.B2i32(aR != 0)
H:
	i = Q
	goto a
r:
	if D != -515396075520 {
		goto D
	}
	i = base.B2i32(base.I32_wrap_i64(j) != 0)
	goto a
E:
	az = base.F64_reinterpret_i64(j)
	aA = float64(0)
	i = base.F64_gt(az, aA) | base.F64_lt(az, aA)
	goto a
I:
	u = base.I32_wrap_i64(E)
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if aJ&48 != 0 {
		w = v
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if aL != 25437567 {
		w = v
		goto k
	}
	m.StepsLeft = c - 1
	aM = Fn5119(m, u)
	a = m.M
	c = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	w = aN
k:
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+4)))
	Q = base.B2i32(aQ&64 == 0)
	goto H
F:
	if F == -489626271744 {
		goto G
	}
	if F == -498216206336 {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if l1 == 1 {
		goto J
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	av = bH
K:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	U = 0
	m.StepsLeft = c - 1
	aU = Fn7431(m, l0, S, b, T, U)
	a = m.M
	c = m.StepsLeft
	if aU != 0 {
		goto g
	}
	C = U
	goto h
J:
	if s == 222 {
		goto L
	}
	au = -532575944704
M:
	av = au
	goto K
L:
	au = -523986010112
	goto M
t:
	V = 8637704
	goto u
v:
	k = 0
	goto e
w:
	ai = af
	goto y
x:
	k = 0
	goto e
z:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	B = 0
	goto j
A:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	o = l
	goto f
B:
	z = al
	goto C
}
func Fn7361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, H, ap, I, i, y, h, z, aq, J, K, A, n, L, N int32
	var ar, O, as, at, P, au, Q, j, B, av, R, S, aw, ax, ay, r int32
	var d, C, T, U, az, aA, V, W, aB, aC, X, Y, aD, Z, aE, aF int32
	var s, aG, aH, t, aI, aa, aJ, ab, k, D, f, ac, g, ad, ae, aK int32
	var af, aL, ag, aM, ah, aN, ai, l, E, aj, F, ak, al, aO, am, aP int32
	var aQ, e, o, p, aR, u, aS, q, an, aT, v, aU, w, ao, aV, x int32
	var aW int32
	if base.I32_popcnt(l1) == 1 {
		goto i
	}
g:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if uint32(c) < uint32(w) {
		goto j
	}
	ao = c
k:
	aV = m.G0
	x = aV - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(x))) = ao
	m.StepsLeft = b - 1
	aW = Fn10873(m, 8584077, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = aW
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if uint32(c) < uint32(q) {
		goto l
	}
	an = c
m:
	aT = m.G0
	v = aT - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	m.StepsLeft = b - 1
	aU = Fn10873(m, 8584077, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = aU
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aR = m.G0
	u = aR - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	m.StepsLeft = b - 1
	aS = Fn10873(m, 8584077, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = aS
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return e
e:
	e = 1
	goto a
n:
	ah = 2
	if uint32(l3) <= uint32(c) {
		e = ah
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = c
	E = c << 3
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ai) <= uint32(l) {
		w = ai
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l+aN))))
	if aj&15 != 0 {
		goto p
	}
	F = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = F + E
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(ak) {
		goto r
	}
	o = l
	p = ak
	goto c
s:
	aa = 2
	if uint32(l3) <= uint32(c) {
		e = aa
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = c
	D = c << 3
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ab) <= uint32(k) {
		q = ab
		goto d
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(k+aJ))))
	if f != 255 {
		goto u
	}
	ae = k + 1
	if uint32(ae) < uint32(l3) {
		k = ae
		D = D + 8
		goto t
	}
	e = aa
	goto a
v:
	if uint32(l3) <= uint32(c+1) {
		e = 2
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = c
	C = c << 3
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(d) {
		q = r
		goto d
	}
	T = d + 1
	U = d + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if az == 0 {
		goto x
	}
y:
	V = 2
	if uint32(l3) <= uint32(d+V) {
		e = V
		goto a
	}
	d = T
	C = C + 8
	goto w
z:
	P = 2
	if uint32(l3) <= uint32(c) {
		e = P
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = c
	B = c << 3
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Q) <= uint32(j) {
		goto B
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j+au))))
	if av == 0 {
		goto C
	}
	S = j + 1
	if uint32(S) < uint32(l3) {
		j = S
		B = B + 8
		goto A
	}
	e = P
	goto a
i:
	G = 24
	if uint32(G) < uint32(l3-l2) {
		goto D
	}
	c = l2
E:
	switch base.I32_ctz(l1) - 1 {
	case 0:
		goto F
	case 1:
		goto n
	case 2:
		goto z
	case 3:
		goto v
	default:
		goto s
	}
D:
	c = l3 - G
	goto E
F:
	H = 2
	if uint32(l3) <= uint32(c) {
		e = H
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = c
	y = c << 3
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(I) <= uint32(i) {
		q = I
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(i+ap))))
	z = 0
	aq = base.B2i32(h&3 == z)
	if h&12 != 0 {
		goto H
	}
	J = 1
I:
	if J != 0 {
		goto J
	}
	N = i + 1
	if uint32(N) < uint32(l3) {
		i = N
		y = y + 8
		goto G
	}
	e = H
	goto a
K:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = ar + i
	as = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	at = int32(int64(as) | int64(int32(3)<<(uint(n)%32)))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(at)
	goto e
H:
	J = base.B2i32(uint32(h) < 64) | base.B2i32(h&48 == z) | aq
	goto I
J:
	if h&3 == z {
		goto L
	}
	if h&12 == 0 {
		goto M
	}
	K = h & 48
	if K != 0 {
		goto N
	}
	A = 4
O:
	if uint32(h) < 64 {
		n = A
		goto f
	}
	if K != 0 {
		goto g
	}
	n = A
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = n + y
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(L) {
		goto K
	}
	o = i
	p = L
	goto c
L:
	n = 0
	goto f
M:
	n = 2
	goto f
N:
	A = 6
	goto O
B:
	w = Q
	goto h
P:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = 255
	*(*uint8)(unsafe.Add(a, uint32(aw+j))) = uint8(ax)
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(l4))) = B
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(R) {
		goto P
	}
	o = j
	p = R
	goto c
Q:
	aH = m.G0
	t = aH - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(t))) = X
	m.StepsLeft = b - 1
	aI = Fn10873(m, 8584077, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = aI
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aF = m.G0
	s = aF - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = d + 1
	m.StepsLeft = b - 1
	aG = Fn10873(m, 8584077, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = aG
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l4))) = C
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(W) <= uint32(d) {
		o = d
		p = W
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = 255
	*(*uint8)(unsafe.Add(a, uint32(aB+d))) = uint8(aC)
	X = d + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Y) <= uint32(X) {
		goto Q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = 1
	aE = 255
	*(*uint8)(unsafe.Add(a, uint32(aD+d+Z))) = uint8(aE)
	m.StepsLeft = b
	return Z
x:
	if uint32(r) <= uint32(T) {
		goto R
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(U+1))))
	if aA == 0 {
		goto S
	}
	goto y
T:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = aK + k
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ag = 1
	aM = int32(int64(aL) | int64(ag<<(uint(g)%32)))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aM)
	m.StepsLeft = b
	return ag
u:
	ac = 1
	if f&ac == 0 {
		goto U
	}
	if f&2 == 0 {
		g = ac
		goto b
	}
	if f&4 == 0 {
		g = 2
		goto b
	}
	if f&8 == 0 {
		goto V
	}
	if f&16 == 0 {
		goto W
	}
	if f&32 == 0 {
		goto X
	}
	if f&64 == 0 {
		goto Y
	}
	if base.I32_extend8_s(f) < 0 {
		goto g
	}
	g = 7
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = D + g
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(ad) {
		goto T
	}
	o = k
	p = ad
	goto c
U:
	g = 0
	goto b
V:
	g = 3
	goto b
W:
	g = 4
	goto b
X:
	g = 5
	goto b
Y:
	g = 6
	goto b
r:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = aO + l
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	aQ = int32(int64(aP) | int64(int32(15)<<(uint(F)%32)))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(aQ)
	goto e
Z:
	al = l + 1
	if uint32(al) < uint32(l3) {
		l = al
		E = E + 8
		goto o
	}
	e = ah
	goto a
p:
	if 15 < uint32(aj) {
		goto Z
	}
	F = 4
	goto q
l:
	an = q
	goto m
j:
	ao = w
	goto k
}
func Fn7384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, k, i, d, aZ, a0, a1, a2, a3, a4, a5, f, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, l, bf, bg, bh, Z, c, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, n, j, e, br, bs, bt, bu, bv, bw, h, bx, by int32
	var bz, bA, bB, bC, bD, bE, o, bF, bG, bH, aa, g, bI, bJ, bK, bL int32
	var bM, bN, bO, ab, ac, bP, p, bQ, ad, bR, bS, ae, q, r, s, af int32
	var ag, ah, t, ai, aj, bT, u, bU, ak, bV, bW, al, v, w, x, am int32
	var an, ao, y, ap, aq, bX, z, bY, ar, bZ, b0, as, A, B, C, at int32
	var au, av, D, aw, ax, b1, E, b2, ay, b3, b4, az, F, G, H, aA int32
	var aB, aC, I, aD, aE, b5, J, b6, aF, b7, b8, aG, K, L, N, aH int32
	var aI, aJ, O, aK, aL, b9, P, ca, aM, cb, cc, aN, Q, R, S, aO int32
	var aP, aQ, T, aR, aS, cd, U, ce, aT, cf, cg, aU, V, W, X, aV int32
	var aW, aX, Y int32
	var ch, ci int64
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch aY - 5 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	case 4:
		goto q
	}
a:
	ab = 8497946
	ac = 6
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bP != ac {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p&1024 != 0 {
		goto s
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&64 != 0 {
		goto t
	}
	ae = bS
u:
	q = ae
	r = ab
	s = 5
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if af != ag {
		goto w
	}
	ah = 1
	if s != 0 {
		q = q + 2
		r = r + ah
		s = s - ah
		goto v
	}
w:
	t = base.B2i32(af == ag)
f:
	if t != 0 {
		goto x
	}
	ai = 8497629
	aj = 9
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bT != aj {
		goto y
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u&1024 != 0 {
		goto z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u&64 != 0 {
		goto A
	}
	al = bW
B:
	v = al
	w = ai
	x = 8
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if am != an {
		goto D
	}
	ao = 1
	if x != 0 {
		v = v + 2
		w = w + ao
		x = x - ao
		goto C
	}
D:
	y = base.B2i32(am == an)
g:
	if y != 0 {
		goto E
	}
	ap = 8497539
	aq = 8
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bX != aq {
		goto F
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z&1024 != 0 {
		goto G
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z&64 != 0 {
		goto H
	}
	as = b0
I:
	A = as
	B = ap
	C = 7
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if at != au {
		goto K
	}
	av = 1
	if C != 0 {
		A = A + 2
		B = B + av
		C = C - av
		goto J
	}
K:
	D = base.B2i32(at == au)
h:
	if D != 0 {
		goto L
	}
	aw = 8497816
	ax = 11
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b1 != ax {
		goto M
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E&1024 != 0 {
		goto N
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E&64 != 0 {
		goto O
	}
	az = b4
P:
	F = az
	G = aw
	H = 10
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aA != aB {
		goto R
	}
	aC = 1
	if H != 0 {
		F = F + 2
		G = G + aC
		H = H - aC
		goto Q
	}
R:
	I = base.B2i32(aA == aB)
i:
	if I != 0 {
		goto S
	}
	aD = 8497744
	aE = 13
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b5 != aE {
		goto T
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J&1024 != 0 {
		goto U
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J&64 != 0 {
		goto V
	}
	aG = b8
W:
	K = aG
	L = aD
	N = 12
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aH != aI {
		goto Y
	}
	aJ = 1
	if N != 0 {
		K = K + 2
		L = L + aJ
		N = N - aJ
		goto X
	}
Y:
	O = base.B2i32(aH == aI)
j:
	if O != 0 {
		goto Z
	}
	aK = 8497711
	aL = 10
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b9 != aL {
		goto aa
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P&1024 != 0 {
		goto ab
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P&64 != 0 {
		goto ac
	}
	aN = cc
ad:
	Q = aN
	R = aK
	S = 9
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aO != aP {
		goto af
	}
	aQ = 1
	if S != 0 {
		Q = Q + 2
		R = R + aQ
		S = S - aQ
		goto ae
	}
af:
	T = base.B2i32(aO == aP)
k:
	if T != 0 {
		goto ag
	}
	aR = 8497780
	aS = 7
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cd != aS {
		goto ah
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U&1024 != 0 {
		goto ai
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U&64 != 0 {
		goto aj
	}
	aU = cg
ak:
	V = aU
	W = aR
	X = 6
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aV != aW {
		goto am
	}
	aX = 1
	if X != 0 {
		V = V + 2
		W = W + aX
		X = X - aX
		goto al
	}
am:
	Y = base.B2i32(aV == aW)
l:
	if Y != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 403, 0, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 1
n:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aa&64 != 0 {
		goto ao
	}
	g = bH
ap:
	if aa&1024 == 0 {
		goto aq
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if bN^1701998949|(bO^102) != 0 {
		goto a
	}
ar:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 219
	goto b
o:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j&64 != 0 {
		goto as
	}
	e = n
at:
	if j&1024 == 0 {
		goto au
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(e+4))))
	if bD^1919842405|(bE^26213) != 0 {
		goto av
	}
aw:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 211
	goto b
q:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Z&64 != 0 {
		goto ax
	}
	c = bh
ay:
	if Z&1024 == 0 {
		goto az
	}
	ch = *(*int64)(unsafe.Add(a, uint32(c)))
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if ch^7310026582783195237|(ci^102) != 0 {
		goto a
	}
aA:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 223
	goto b
p:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i&64 != 0 {
		goto aB
	}
	d = k
aC:
	if i&1024 == 0 {
		goto aD
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	be = *(*int32)(unsafe.Add(a, uint32(d+3)))
	if bd^1719234145|(be^1668183398) == 0 {
		goto e
	}
	if i&64 != 0 {
		goto aE
	}
	l = k
aF:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	bg = *(*int32)(unsafe.Add(a, uint32(l+3)))
	if bf^1668183398|(bg^1717924451) != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 225
	goto b
aB:
	d = l1 + 8
	goto aC
aD:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if aZ != 97 {
		goto c
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if a0 != 110 {
		goto c
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if a1 != 121 {
		goto c
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if a2 != 102 {
		goto c
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	if a3 != 117 {
		goto c
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if a4 != 110 {
		goto c
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if a5 == 99 {
		goto e
	}
c:
	if i&64 != 0 {
		goto aG
	}
	f = k
aH:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if a6 != 102 {
		goto a
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if a7 != 117 {
		goto a
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if a8 != 110 {
		goto a
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if a9 != 99 {
		goto a
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	if ba != 114 {
		goto a
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if bb != 101 {
		goto a
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	if bc == 102 {
		goto e
	}
	goto a
aG:
	f = l1 + 8
	goto aH
aE:
	l = l1 + 8
	goto aF
ax:
	c = l1 + 8
	goto ay
az:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bi != 101 {
		goto a
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if bj != 120 {
		goto a
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if bk != 116 {
		goto a
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if bl != 101 {
		goto a
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if bm != 114 {
		goto a
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if bn != 110 {
		goto a
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if bo != 114 {
		goto a
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	if bp != 101 {
		goto a
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if bq == 102 {
		goto aA
	}
	goto a
as:
	e = l1 + 8
	goto at
m:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 221
	goto b
av:
	if j&64 != 0 {
		goto aI
	}
	o = n
aJ:
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(o+4))))
	if bF^1920560737|(bG^26213) != 0 {
		goto a
	}
	goto m
au:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if br != 101 {
		goto d
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if bs != 120 {
		goto d
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if bt != 110 {
		goto d
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if bu != 114 {
		goto d
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if bv != 101 {
		goto d
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if bw == 102 {
		goto aw
	}
d:
	if j&64 != 0 {
		goto aK
	}
	h = n
aL:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if bx != 97 {
		goto a
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if by != 110 {
		goto a
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if bz != 121 {
		goto a
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if bA != 114 {
		goto a
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	if bB != 101 {
		goto a
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	if bC == 102 {
		goto m
	}
	goto a
aK:
	h = l1 + 8
	goto aL
aI:
	o = l1 + 8
	goto aJ
ao:
	g = l1 + 8
	goto ap
aq:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if bI != 101 {
		goto a
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if bJ != 113 {
		goto a
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if bK != 114 {
		goto a
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if bL != 101 {
		goto a
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if bM == 102 {
		goto ar
	}
	goto a
r:
	t = 0
	goto f
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&64 != 0 {
		goto aM
	}
	ad = bQ
aN:
	m.StepsLeft = b - 1
	bR = Fn1011(m, ab, ad, ac)
	a = m.M
	b = m.StepsLeft
	t = base.B2i32(bR == 0)
	goto f
aM:
	ad = l1 + 8
	goto aN
t:
	ae = l1 + 8
	goto u
x:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 217
	goto b
y:
	y = 0
	goto g
z:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u&64 != 0 {
		goto aO
	}
	ak = bU
aP:
	m.StepsLeft = b - 1
	bV = Fn1011(m, ai, ak, aj)
	a = m.M
	b = m.StepsLeft
	y = base.B2i32(bV == 0)
	goto g
aO:
	ak = l1 + 8
	goto aP
A:
	al = l1 + 8
	goto B
E:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 215
	goto b
F:
	D = 0
	goto h
G:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z&64 != 0 {
		goto aQ
	}
	ar = bY
aR:
	m.StepsLeft = b - 1
	bZ = Fn1011(m, ap, ar, aq)
	a = m.M
	b = m.StepsLeft
	D = base.B2i32(bZ == 0)
	goto h
aQ:
	ar = l1 + 8
	goto aR
H:
	as = l1 + 8
	goto I
L:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 213
	goto b
M:
	I = 0
	goto i
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E&64 != 0 {
		goto aS
	}
	ay = b2
aT:
	m.StepsLeft = b - 1
	b3 = Fn1011(m, aw, ay, ax)
	a = m.M
	b = m.StepsLeft
	I = base.B2i32(b3 == 0)
	goto i
aS:
	ay = l1 + 8
	goto aT
O:
	az = l1 + 8
	goto P
S:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 231
	goto b
T:
	O = 0
	goto j
U:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J&64 != 0 {
		goto aU
	}
	aF = b6
aV:
	m.StepsLeft = b - 1
	b7 = Fn1011(m, aD, aF, aE)
	a = m.M
	b = m.StepsLeft
	O = base.B2i32(b7 == 0)
	goto j
aU:
	aF = l1 + 8
	goto aV
V:
	aG = l1 + 8
	goto W
Z:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 229
	goto b
aa:
	T = 0
	goto k
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P&64 != 0 {
		goto aW
	}
	aM = ca
aX:
	m.StepsLeft = b - 1
	cb = Fn1011(m, aK, aM, aL)
	a = m.M
	b = m.StepsLeft
	T = base.B2i32(cb == 0)
	goto k
aW:
	aM = l1 + 8
	goto aX
ac:
	aN = l1 + 8
	goto ad
ag:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 233
	goto b
ah:
	Y = 0
	goto l
ai:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U&64 != 0 {
		goto aY
	}
	aT = ce
aZ:
	m.StepsLeft = b - 1
	cf = Fn1011(m, aR, aT, aS)
	a = m.M
	b = m.StepsLeft
	Y = base.B2i32(cf == 0)
	goto l
aY:
	aT = l1 + 8
	goto aZ
aj:
	aU = l1 + 8
	goto ak
an:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 227
	goto b
}
func Fn7936(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aG, b, u, H, I, J, K, v, l, aH, aI, L, N, O, aJ, P int32
	var aK, aL, h, aM, aN, aO, Q, aP, R, aQ, w, aR, aS, aT, aU, aV int32
	var aW, n, aX, aY, aZ, S, a0, a1, T, U, a2, a3, a4, f, V, W int32
	var a5, i, a6, a7, a8, a9, ba, x, X, o, bb, e, Y, Z, aa, bc int32
	var p, y, ab, ac, ad, bd, be, ae, af, ag, bf, bg, bh, bi, z, ah int32
	var ai, A, d, aj, ak, al, am, bj, bk, B, an, bl, j, ao, bm, bn int32
	var bo, bp, bq, q int32
	var br, ap, aq, ar, as, bs, r, C, at, au, D, bt, av, s, t, E int64
	var aw, bu, bv, k, ax, ay, F, az, aA, aB, g, aC, aD, bw, G, bx int64
	var aE, aF, by, bz int64
	var bA float64
	_, _ = a6, bk
	aG = m.G0
	b = aG - 112
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u-8)))
	br = *(*int64)(unsafe.Add(a, uint32(H+24)))
	*(*uint32)(unsafe.Add(a, uint32(b)+88)) = uint32(br)
	bA = *(*float64)(unsafe.Add(a, uint32(H+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_trunc_sat_f64_s(bA)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1
	I = b + 48
	J = b + 80
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if K != 0 {
		goto i
	}
	v = 8637704
j:
	ap = *(*int64)(unsafe.Add(a, uint32(v)))
	aq = ap & -4294967296
	if aq == -489626271744 {
		goto k
	}
	if aq != -498216206336 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0 + 12
	R = base.I32_wrap_i64(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	if R == 0 {
		goto a
	}
	w = b + 56
	m.StepsLeft = c - 1
	aR = Fn8042(m, l0, w, b+68)
	a = m.M
	c = m.StepsLeft
	if aR == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	aS = Fn8050(m, l0, w, b+72)
	a = m.M
	c = m.StepsLeft
	if aS == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[6])))
	m.StepsLeft = c - 1
	aW = Fn8046(m, l0, w, aV+1688, b+104)
	a = m.M
	c = m.StepsLeft
	if aW != 0 {
		goto m
	}
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
a:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
o:
	q = 0
c:
	m.G0 = b + 112
	m.StepsLeft = c
	return q
p:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	goto o
e:
	A = m.G0
	d = A + -64
	m.G0 = d
	aj = ah - 5
	if uint32(aj) < 7 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
i:
	v = u
	goto j
k:
	if K == 0 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aI&16 == 0 {
		goto r
	}
	N = l
s:
	O = 0
	m.StepsLeft = c - 1
	aJ = Fn8047(m, l0, N, O, b+76)
	a = m.M
	c = m.StepsLeft
	if aJ == O {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	switch P {
	case 0, 6, 7, 8, 9, 10, 11:
		goto t
	case 1:
		h = 8468080
		goto b
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = c - 1
	L = Fn5955(m, l, l0)
	a = m.M
	c = m.StepsLeft
	if L == 0 {
		goto d
	}
	N = L
	goto s
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 8422299
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, b, 1)
	a = m.M
	c = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	q = 0
	goto c
u:
	h = 8464644
	goto b
t:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	z = 6
	ah = P
	ai = 1
	goto e
x:
	h = 8399302
	goto b
w:
	h = 8484506
	goto b
v:
	h = 8488334
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	m.StepsLeft = c - 1
	aO = Fn6542(m, l0, v, b+96)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8522300
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8469305
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+32, 2)
	a = m.M
	c = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	if Q != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0 + 12
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	goto a
y:
	m.StepsLeft = c - 1
	Fn1062(m, Q)
	a = m.M
	c = m.StepsLeft
	goto z
A:
	V = 0
	W = 1
	a5 = m.G0
	i = a5 - 16
	m.G0 = i
	if f == V {
		x = W
		goto f
	}
	a6 = 4
	a7 = *(*int32)(unsafe.Add(a, _consts[51]))
	if a7 <= f {
		goto B
	}
C:
	if 12 <= uint32(f) {
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ba
	m.StepsLeft = c - 1
	Fn1069(m, l0, 540, i)
	a = m.M
	c = m.StepsLeft
	x = 0
f:
	m.G0 = i + 16
	if x == 0 {
		goto a
	}
	X = f - 5
	if 7 <= uint32(X) {
		goto E
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ar = *(*int64)(unsafe.Add(a, uint32(X<<3)+uint32(_consts[54])))
	bb = m.G0
	e = bb - 32
	m.G0 = e
	as = base.I64_extend_i32_u(o)
	if as <= ar-base.I64_extend_i32_u(int32(0)) {
		goto F
	}
G:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	Z = e + 27
	aa = e + 16
	if o < Y {
		goto H
	}
	p = o
	y = aa
I:
	ab = Z - y
	if ab <= 9 {
		goto J
	}
K:
	m.StepsLeft = c - 1
	be = Fn622(m, y, p)
	a = m.M
	c = m.StepsLeft
	ae = be
L:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(e))) = 8413265
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 16
	m.StepsLeft = c - 1
	Fn1069(m, l0, 540, e)
	a = m.M
	c = m.StepsLeft
	ag = af
M:
	m.G0 = e + 32
	bf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	if ag == 0 {
		q = V
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = bh
	ah = f
	ai = bi
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8422299
	m.StepsLeft = c - 1
	Fn11038(m, l0, 726, b+16, 1)
	a = m.M
	c = m.StepsLeft
	goto a
h:
	U = 0
	m.StepsLeft = c - 1
	a2 = Fn8047(m, l0, T, U, b+76)
	a = m.M
	c = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	if a2 == U {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f != 0 {
		goto A
	}
	goto g
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto N
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aZ&16 != 0 {
		T = n
		goto h
	}
	m.StepsLeft = c - 1
	S = Fn5955(m, n, l0)
	a = m.M
	c = m.StepsLeft
	if S != 0 {
		T = S
		goto h
	}
	goto n
N:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	goto g
D:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a8 = *(*int32)(unsafe.Add(a, _consts[55]))
	if f <= a8 {
		x = W
		goto f
	}
	goto C
E:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bs = base.I64_rem_s(ar, as)
	if bs == 0 {
		ag = 1
		goto M
	}
	goto G
H:
	bc = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bc)
	p = 0 - o
	y = aa | 1
	goto I
J:
	ac = 1
	ad = int32(uint32((32-base.I32_clz(p|ac))*1233) >> 12)
	bd = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[56])))
	if ab < ad-base.B2i32(uint32(p) < uint32(bd))+ac {
		ae = Z
		goto L
	}
	goto K
O:
	bl = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(bl)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	m.StepsLeft = c - 1
	j = Fn6851(m, l0, 25536296, 8637760, b+96)
	a = m.M
	c = m.StepsLeft
	if j != 0 {
		goto P
	}
Q:
	q = base.B2i32(j != 0)
	goto c
R:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8602406
	base.Wasm_trap_unreachable()
	for {
	}
q:
	r = *(*int64)(unsafe.Add(a, uint32(J)))
	C = 1000000000
	at = r * C
	ak = *(*int32)(unsafe.Add(a, uint32(J)+8))
	au = at + base.I64_extend_i32_s(ak)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = au
	D = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(base.B2i32(uint64(au) < uint64(at))) + (base.I64_extend_i32_s(ak>>31) + r>>63&-1000000000 + int64(uint64(int64(uint64(r)>>(uint(D)%64))*C+int64(uint64(r&4294967295*C)>>(uint(D)%64)))>>(uint(D)%64)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	bt = *(*int64)(unsafe.Add(a, uint32(aj<<3)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(d))) = bt * base.I64_extend_i32_u(ai)
	if 9 <= uint32(z) {
		goto R
	}
	al = A + -32
	am = A + -48
	bj = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[58])))
	m.StepsLeft = c - 1
	Fn8051(m, al, am, d, bj)
	a = m.M
	c = m.StepsLeft
	av = 0
	s = *(*int64)(unsafe.Add(a, uint32(d)))
	t = *(*int64)(unsafe.Add(a, uint32(d)+32))
	E = s * t
	if E != av {
		goto S
	}
	aw = av
T:
	bu = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bv = *(*int64)(unsafe.Add(a, uint32(d)+40))
	k = 32
	ax = int64(uint64(s) >> (uint(k) % 64))
	ay = int64(uint64(t) >> (uint(k) % 64))
	F = 4294967295
	az = s & F
	aA = t & F
	aB = int64(uint64(az*aA)>>(uint(k)%64)) + az*ay
	g = bu*t + s*bv + ax*ay + int64(uint64(aB)>>(uint(k)%64)) + int64(uint64(aA*ax+aB&F)>>(uint(k)%64))
	bk = base.B2i32(g < 0)
	if g < 0 {
		goto U
	}
	aC = g
V:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aC
	if g < 0 {
		goto W
	}
	aD = E
X:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aD
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 1000000000
	m.StepsLeft = c - 1
	Fn4374(m, al, am, d)
	a = m.M
	c = m.StepsLeft
	bw = *(*int64)(unsafe.Add(a, uint32(d)+32))
	G = g >> 63
	bx = *(*int64)(unsafe.Add(a, uint32(d)+48))
	aE = G ^ bx - G
	B = base.I32_wrap_i64(aE)
	if B < 0 {
		goto Y
	}
	an = B
Z:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = an
	aF = 63
	*(*int64)(unsafe.Add(a, uint32(I))) = G ^ bw + int64(uint64(g)>>(uint(aF)%64)) + aE<<32>>(uint(aF)%64)
	m.G0 = d - -64
	goto O
S:
	aw = -1
	goto T
U:
	aC = aw - g
	goto V
W:
	aD = 0 - E
	goto X
Y:
	an = B + 1000000000
	goto Z
P:
	ao = 16
	by = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*float64)(unsafe.Add(a, uint32(j+ao))) = base.F64_convert_i64_s(by)
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+56)))
	*(*int64)(unsafe.Add(a, uint32(j+24))) = bz | -541165879296
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bm-ao))) = base.I64_extend_i32_u(j) | -498216206336
	goto Q
}
func Fn8025(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64, l5 float64, l6 float64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aX, b, aa, aY, ab, ac, aZ, l, n, a0, d, ad, K, a1, o int32
	var L, ae, af, ag, a2, a3, ah, a4, a5, a6, a7, a8, a9, ba, ai, bb int32
	var aj, ak, bc, p, q, bd, e, al, N, be, r, O, am, an, ao, bf int32
	var bg, ap, bh, bi, bj, bk, bl, bm, bn, aq, bo, ar, as, bp, s, t int32
	var bq, f, at, P, br, u, Q, au, av, aw, bs, bt, ax, bu, bv, bw int32
	var bx, by, bz, bA, ay, bB, az, R, aA, bC, bD, bE, bF, v, w, bG int32
	var g, aB, S, bH, x, T, aC, aD, aE, bI, bJ, aF, bK, bL, bM, bN int32
	var bO, bP, bQ, aG, bR, aH, U, aI, bS, bT, bU, bV, y, z, bW, h int32
	var aJ, V, bX, A, W, aK, aL, aM, bY, bZ, aN, b0, b1, b2, b3, b4 int32
	var b5, b6, aO, aP, b7, aQ, X, aR, b8, b9, ca, cb, B, C, cc, i int32
	var aS, Y, cd, D, Z, aT, aU, aV, ce, cf, aW, cg, ch, ci, cj, ck int32
	var cl, cm, j int32
	var E, F, G, H, I, J int64
	k = 0
	aX = m.G0
	b = aX - 160
	m.G0 = b
	if base.F64_le(l1, float64(23))&base.F64_ge(l1, float64(0)) == k {
		goto i
	}
	if base.F64_le(l2, float64(59))&base.F64_ge(l2, float64(0)) == 0 {
		goto j
	}
	if base.F64_le(l3, float64(59))&base.F64_ge(l3, float64(0)) == 0 {
		goto k
	}
	if base.F64_le(l4, float64(999))&base.F64_ge(l4, float64(0)) == 0 {
		goto l
	}
	if base.F64_le(l5, float64(999))&base.F64_ge(l5, float64(0)) == 0 {
		goto m
	}
	if base.F64_ge(l6, float64(0)) != 0 {
		goto n
	}
o:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	aP = b + 144
	b7 = 48
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(b7)
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b+145))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	X = b + 128
	aR = 999
	b8 = base.I32_div_u_s(aR, int32(100))
	b9 = b8 | 48
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(b9)
	ca = base.I32_rem_u_s(aR, int32(100))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ca<<1)+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(X)+1)) = uint16(cb)
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(b+131))) = uint8(B)
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	C = b + 96
	cc = m.G0
	i = cc - 16
	m.G0 = i
	if base.B2i32(base.F64_ge(l6, float64(-2.147483648e+09)) == B)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l6)&9223372036854775807))|(base.B2i32(base.F64_le(l6, float64(2.147483647e+09)) == B)|base.F64_ne(l6, base.F64_trunc(l6))) == B {
		goto p
	}
	ch = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if ch&1 != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	ci = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if ci == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 6
	*(*int64)(unsafe.Add(a, _consts[61])) = 94489280506
	cj = 101
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(cj)
	*(*int32)(unsafe.Add(a, _consts[63])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[64])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[65])) = 9
	*(*int32)(unsafe.Add(a, _consts[66])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	m.StepsLeft = c - 1
	Fn10886(m, l6, i+4)
	a = m.M
	c = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(ck+cl))) = uint8(cm)
q:
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = 8522538
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	m.StepsLeft = c - 1
	Fn11038(m, l0, 757, b, 1)
	a = m.M
	c = m.StepsLeft
	j = aO
a:
	m.G0 = b + 160
	m.StepsLeft = c
	return j
i:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	aa = b + 144
	aY = 48
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aY)
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(b+145))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	ac = b + 128
	aZ = int32(*(*uint16)(unsafe.Add(a, _consts[59])))
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(aZ)
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b+130))) = uint8(l)
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	n = b + 96
	a0 = m.G0
	d = a0 - 16
	m.G0 = d
	if base.B2i32(base.F64_ge(l1, float64(-2.147483648e+09)) == l)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807))|(base.B2i32(base.F64_le(l1, float64(2.147483647e+09)) == l)|base.F64_ne(l1, base.F64_trunc(l1))) == l {
		goto r
	}
	a5 = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if a5&1 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	a6 = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if a6 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 6
	*(*int64)(unsafe.Add(a, _consts[61])) = 94489280506
	a7 = 101
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(a7)
	*(*int32)(unsafe.Add(a, _consts[63])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[64])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[65])) = 9
	*(*int32)(unsafe.Add(a, _consts[66])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	m.StepsLeft = c - 1
	Fn10886(m, l1, d+4)
	a = m.M
	c = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(a8+a9))) = uint8(ba)
s:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8452592
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	m.StepsLeft = c - 1
	Fn11038(m, l0, 757, b+80, 1)
	a = m.M
	c = m.StepsLeft
	j = k
	goto a
r:
	ad = b + 127
	K = base.I32_trunc_sat_f64_s(l1)
	if 0 <= K {
		goto t
	}
	a1 = 45
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(a1)
	o = 0 - K
	L = b + 97
u:
	ae = ad - L
	if ae <= 9 {
		goto v
	}
w:
	m.StepsLeft = c - 1
	a3 = Fn622(m, L, o)
	a = m.M
	c = m.StepsLeft
	ah = a3
x:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(a4)
	goto s
t:
	o = K
	L = n
	goto u
v:
	af = 1
	ag = int32(uint32((32-base.I32_clz(o|af))*1233) >> 12)
	a2 = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[56])))
	if ae < ag-base.B2i32(uint32(o) < uint32(a2))+af {
		ah = ad
		goto x
	}
	goto w
j:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	ai = b + 144
	bb = 48
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bb)
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(b+145))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	ak = b + 128
	bc = int32(*(*uint16)(unsafe.Add(a, _consts[67])))
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(bc)
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b+130))) = uint8(p)
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	q = b + 96
	bd = m.G0
	e = bd - 16
	m.G0 = e
	if base.B2i32(base.F64_ge(l2, float64(-2.147483648e+09)) == p)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l2)&9223372036854775807))|(base.B2i32(base.F64_le(l2, float64(2.147483647e+09)) == p)|base.F64_ne(l2, base.F64_trunc(l2))) == p {
		goto y
	}
	bi = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if bi&1 != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	bj = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if bj == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 6
	*(*int64)(unsafe.Add(a, _consts[61])) = 94489280506
	bk = 101
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(bk)
	*(*int32)(unsafe.Add(a, _consts[63])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[64])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[65])) = 9
	*(*int32)(unsafe.Add(a, _consts[66])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	m.StepsLeft = c - 1
	Fn10886(m, l2, e+4)
	a = m.M
	c = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(bl+bm))) = uint8(bn)
z:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8502130
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	m.StepsLeft = c - 1
	Fn11038(m, l0, 757, b - -64, 1)
	a = m.M
	c = m.StepsLeft
	j = k
	goto a
y:
	al = b + 127
	N = base.I32_trunc_sat_f64_s(l2)
	if 0 <= N {
		goto A
	}
	be = 45
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(be)
	r = 0 - N
	O = b + 97
B:
	am = al - O
	if am <= 9 {
		goto C
	}
D:
	m.StepsLeft = c - 1
	bg = Fn622(m, O, r)
	a = m.M
	c = m.StepsLeft
	ap = bg
E:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bh)
	goto z
A:
	r = N
	O = q
	goto B
C:
	an = 1
	ao = int32(uint32((32-base.I32_clz(r|an))*1233) >> 12)
	bf = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[56])))
	if am < ao-base.B2i32(uint32(r) < uint32(bf))+an {
		ap = al
		goto E
	}
	goto D
k:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	aq = b + 144
	bo = 48
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bo)
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(b+145))) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	as = b + 128
	bp = int32(*(*uint16)(unsafe.Add(a, _consts[67])))
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(bp)
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b+130))) = uint8(s)
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	t = b + 96
	bq = m.G0
	f = bq - 16
	m.G0 = f
	if base.B2i32(base.F64_ge(l3, float64(-2.147483648e+09)) == s)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l3)&9223372036854775807))|(base.B2i32(base.F64_le(l3, float64(2.147483647e+09)) == s)|base.F64_ne(l3, base.F64_trunc(l3))) == s {
		goto F
	}
	bv = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if bv&1 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	bw = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if bw == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 6
	*(*int64)(unsafe.Add(a, _consts[61])) = 94489280506
	bx = 101
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(bx)
	*(*int32)(unsafe.Add(a, _consts[63])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[64])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[65])) = 9
	*(*int32)(unsafe.Add(a, _consts[66])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
e:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	m.StepsLeft = c - 1
	Fn10886(m, l3, f+4)
	a = m.M
	c = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(by+bz))) = uint8(bA)
G:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8522771
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	m.StepsLeft = c - 1
	Fn11038(m, l0, 757, b+48, 1)
	a = m.M
	c = m.StepsLeft
	j = k
	goto a
F:
	at = b + 127
	P = base.I32_trunc_sat_f64_s(l3)
	if 0 <= P {
		goto H
	}
	br = 45
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(br)
	u = 0 - P
	Q = b + 97
I:
	au = at - Q
	if au <= 9 {
		goto J
	}
K:
	m.StepsLeft = c - 1
	bt = Fn622(m, Q, u)
	a = m.M
	c = m.StepsLeft
	ax = bt
L:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bu)
	goto G
H:
	u = P
	Q = t
	goto I
J:
	av = 1
	aw = int32(uint32((32-base.I32_clz(u|av))*1233) >> 12)
	bs = *(*int32)(unsafe.Add(a, uint32(aw<<2)+uint32(_consts[56])))
	if au < aw-base.B2i32(uint32(u) < uint32(bs))+av {
		ax = at
		goto L
	}
	goto K
l:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	ay = b + 144
	bB = 48
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(bB)
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(b+145))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	R = b + 128
	aA = 999
	bC = base.I32_div_u_s(aA, int32(100))
	bD = bC | 48
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bD)
	bE = base.I32_rem_u_s(aA, int32(100))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<1)+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(R)+1)) = uint16(bF)
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b+131))) = uint8(v)
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	w = b + 96
	bG = m.G0
	g = bG - 16
	m.G0 = g
	if base.B2i32(base.F64_ge(l4, float64(-2.147483648e+09)) == v)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l4)&9223372036854775807))|(base.B2i32(base.F64_le(l4, float64(2.147483647e+09)) == v)|base.F64_ne(l4, base.F64_trunc(l4))) == v {
		goto M
	}
	bL = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if bL&1 != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	bM = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if bM == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 6
	*(*int64)(unsafe.Add(a, _consts[61])) = 94489280506
	bN = 101
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(bN)
	*(*int32)(unsafe.Add(a, _consts[63])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[64])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[65])) = 9
	*(*int32)(unsafe.Add(a, _consts[66])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	m.StepsLeft = c - 1
	Fn10886(m, l4, g+4)
	a = m.M
	c = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(bO+bP))) = uint8(bQ)
N:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8522593
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay
	m.StepsLeft = c - 1
	Fn11038(m, l0, 757, b+32, 1)
	a = m.M
	c = m.StepsLeft
	j = k
	goto a
M:
	aB = b + 127
	S = base.I32_trunc_sat_f64_s(l4)
	if 0 <= S {
		goto O
	}
	bH = 45
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bH)
	x = 0 - S
	T = b + 97
P:
	aC = aB - T
	if aC <= 9 {
		goto Q
	}
R:
	m.StepsLeft = c - 1
	bJ = Fn622(m, T, x)
	a = m.M
	c = m.StepsLeft
	aF = bJ
S:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(bK)
	goto N
O:
	x = S
	T = w
	goto P
Q:
	aD = 1
	aE = int32(uint32((32-base.I32_clz(x|aD))*1233) >> 12)
	bI = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[56])))
	if aC < aE-base.B2i32(uint32(x) < uint32(bI))+aD {
		aF = aB
		goto S
	}
	goto R
m:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	aG = b + 144
	bR = 48
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bR)
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(b+145))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	U = b + 128
	aI = 999
	bS = base.I32_div_u_s(aI, int32(100))
	bT = bS | 48
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bT)
	bU = base.I32_rem_u_s(aI, int32(100))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bU<<1)+uint32(_consts[41]))))
	*(*uint16)(unsafe.Add(a, uint32(U)+1)) = uint16(bV)
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b+131))) = uint8(y)
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	z = b + 96
	bW = m.G0
	h = bW - 16
	m.G0 = h
	if base.B2i32(base.F64_ge(l5, float64(-2.147483648e+09)) == y)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l5)&9223372036854775807))|(base.B2i32(base.F64_le(l5, float64(2.147483647e+09)) == y)|base.F64_ne(l5, base.F64_trunc(l5))) == y {
		goto T
	}
	b1 = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if b1&1 != 0 {
		goto g
	}
	m.StepsLeft = c - 1
	b2 = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if b2 == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 6
	*(*int64)(unsafe.Add(a, _consts[61])) = 94489280506
	b3 = 101
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(b3)
	*(*int32)(unsafe.Add(a, _consts[63])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[64])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[65])) = 9
	*(*int32)(unsafe.Add(a, _consts[66])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
g:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	m.StepsLeft = c - 1
	Fn10886(m, l5, h+4)
	a = m.M
	c = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b4+b5))) = uint8(b6)
U:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8522480
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aG
	m.StepsLeft = c - 1
	Fn11038(m, l0, 757, b+16, 1)
	a = m.M
	c = m.StepsLeft
	j = k
	goto a
T:
	aJ = b + 127
	V = base.I32_trunc_sat_f64_s(l5)
	if 0 <= V {
		goto V
	}
	bX = 45
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bX)
	A = 0 - V
	W = b + 97
W:
	aK = aJ - W
	if aK <= 9 {
		goto X
	}
Y:
	m.StepsLeft = c - 1
	bZ = Fn622(m, W, A)
	a = m.M
	c = m.StepsLeft
	aN = bZ
Z:
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(b0)
	goto U
V:
	A = V
	W = z
	goto W
X:
	aL = 1
	aM = int32(uint32((32-base.I32_clz(A|aL))*1233) >> 12)
	bY = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[56])))
	if aK < aM-base.B2i32(uint32(A) < uint32(bY))+aL {
		aN = aJ
		goto Z
	}
	goto Y
n:
	if base.F64_le(l6, float64(999)) != 0 {
		j = 1
		goto a
	}
	goto o
p:
	aS = b + 127
	Y = base.I32_trunc_sat_f64_s(l6)
	if 0 <= Y {
		goto aa
	}
	cd = 45
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cd)
	D = 0 - Y
	Z = b + 97
ab:
	aT = aS - Z
	if aT <= 9 {
		goto ac
	}
h:
	m.StepsLeft = c - 1
	cf = Fn622(m, Z, D)
	a = m.M
	c = m.StepsLeft
	aW = cf
ad:
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(cg)
	goto q
aa:
	D = Y
	Z = C
	goto ab
ac:
	aU = 1
	aV = int32(uint32((32-base.I32_clz(D|aU))*1233) >> 12)
	ce = *(*int32)(unsafe.Add(a, uint32(aV<<2)+uint32(_consts[56])))
	if aT < aV-base.B2i32(uint32(D) < uint32(ce))+aU {
		aW = aS
		goto ad
	}
	goto h
	goto h
}
func Fn8244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, q, d, bj, ar, as, bk, bl, O, E, at, bm, c, bn, au, bo int32
	var bp, av, bq, br, r, aw, bs, s, i, F, bt, P, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, Q, R, bE, y, bF, bG, ax, ay, az, aA int32
	var aB, bH, aC, G, bI, n, S, aD, aE, bJ, j, aF, o, p, aG, aH int32
	var aI, bK, bL, aJ, T, bM, bN, bO, aK, aL, aM, aN, bP, aO, bQ, bR int32
	var bS, H, bT, bU, bV, aP, aQ, h, bW, bX, U, V, z, aR, W, e int32
	var aS, t, aT, bY, bZ, aU, X, Y, Z, aV, b0, b1, b2, b3, b4, A int32
	var f, aW, u, aX, b5, b6, aY, aa, ab, ac, aZ, b7, b8, b9, ca, cb int32
	var v, cc, w, k, I, cd, ad, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, ae, af, co, B, cp, cq, cr, cs, ct, C, cu, ag, cv, J, cw int32
	var a0, cx, cy, cz, a1, cA, cB, a2, a3, cC, cD, a4, l, D, g, a5 int32
	var x, a6, cE, cF, a7, ah, ai, aj, a8, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, ak, cO, cP int32
	var cQ, cR, al, cS, am, a9, ba, bb, cT, cU, bc, an, bd, be, ao, bf int64
	var K, bg, cV, ap int64
	var cW, aq, bh, bi, L float64
	N = 0
	q = m.G0
	d = q + -64
	m.G0 = d
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = q + -28
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25536236
	ar = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bj
	if l1 != 0 {
		goto y
	}
z:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	O = *(*int32)(unsafe.Add(a, uint32(bl+56)))
	E = O + 936
	at = 0
	bm = m.G0
	c = bm - 32
	m.G0 = c
	m.StepsLeft = b - 1
	bn = Fn7458(m, E, l0)
	a = m.M
	b = m.StepsLeft
	if bn == at {
		C = at
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if au != 0 {
		C = au
		goto i
	}
	m.StepsLeft = b - 1
	bo = Fn7458(m, E, l0)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if av != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	br = Fn8280(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = br
	r = O + 960
	aw = 16
	bs = m.G0
	s = bs - aw
	m.G0 = s
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	if i == 0 {
		goto g
	}
	F = i & -1048576
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if bt != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(F)+32))
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+8))))
	if bu == 0 {
		goto g
	}
	bv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(bv)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto g
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if bw == 1 {
		goto C
	}
D:
	bB = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bB, i, bD)
	a = m.M
	b = m.StepsLeft
g:
	Q = *(*int32)(unsafe.Add(a, uint32(c+aw)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	if Q == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q&-1048576)))
	if R == 0 {
		goto q
	}
	if i != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = r
	m.StepsLeft = b - 1
	Fn1422(m, R, R+32, s+8, 28)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = s + 16
	ax = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az
	if ay == 0 {
		U = az
		V = ax
		goto j
	}
G:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aA
	aB = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bH = 25541144
	aC = 16
	G = c + aC
	bI = m.G0
	n = bI - aC
	m.G0 = n
	S = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if aD == aB {
		goto H
	}
	j = aD
I:
	switch j {
	case 0, 9, 10, 11:
		goto J
	case 1:
		goto K
	case 2, 3, 4:
		o = 0
		p = j
		goto a
	case 5, 6, 7:
		goto L
	default:
	case 13, 14, 15:
		goto M
	case 17, 18, 19:
		goto N
	case 21, 22, 23:
		goto O
	case 25, 26, 27:
		aF = j
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	m.G0 = d - -64
	m.StepsLeft = b
	return ak
s:
	ag = q + -56
	cv = m.G0
	J = cv - 16
	m.G0 = J
	cw = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	a0 = Fn918(m, cw, 1, J+8)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 0
	a9 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	ba = 1000000000
	bb = base.I64_div_u_s(a9, ba)
	*(*int64)(unsafe.Add(a, uint32(ag))) = bb
	cT = a9 - bb*ba
	*(*uint32)(unsafe.Add(a, uint32(ag)+8)) = uint32(cT)
R:
	m.G0 = J + 16
	cy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cz = base.I32_div_s(cy, int32(1000))
	cU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bc = base.I64_extend_i32_s(cz) + cU*1000000
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+67)))
	if cA != 1 {
		goto t
	}
	cB = 0
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[69]))))
	if a2 == cB {
		goto t
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+64)))
	if uint32(a3) <= 255 {
		goto P
	}
	m.StepsLeft = b - 1
	cW = m.T0[a2].(func(*base.Module, float64, int32, int32) float64)(m, base.F64_convert_i64_s(bc), a3, l0)
	a = m.M
	b = m.StepsLeft
	aq = base.F64_div(cW, float64(1000))
	if base.F64_le(base.F64_abs(aq), float64(8.64e+15)) == 0 {
		L = math.Float64frombits(uint64(0xffffffffffffffff))
		goto l
	}
	bh = float64(0)
	if base.F64_eq(aq, bh) != 0 {
		L = bh
		goto l
	}
	L = base.F64_add(base.F64_trunc(aq), float64(0))
l:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = q + -56 | 4
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -541165879296
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cC
	cD = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(cD)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	a4 = q + -16
	m.StepsLeft = b - 1
	l = Fn6851(m, l0, 25542440, 8637760, a4)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto S
	}
T:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	ak = base.B2i32(l != 0)
	goto k
U:
	m.StepsLeft = b - 1
	cu = Fn8288(m, l0, as, q+-20)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		ak = N
		goto k
	}
	goto s
y:
	as = l2 + 16
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(as)+4)))
	if cQ<<32 != -523986010112 {
		goto U
	}
	goto z
i:
	m.G0 = c + 32
	if C == 0 {
		ak = N
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = C
	goto s
V:
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cR | -489626271744
	z = 0
	aR = 16
	W = c + aR
	al = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(h+aR))) = al
	if uint64(al) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(al)&-1048576)))
	if e == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aS != h {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(z) < uint32(t) {
		goto W
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aU = bZ + t
	if uint32(aU) < uint32(z) {
		goto m
	}
	X = 1
	Y = aU
X:
	if uint32(z) < uint32(t) {
		goto Y
	}
	Z = t
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = Z
	if uint32(X) < uint32(Y) {
		goto aa
	}
	aV = X
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = aV - Z
ac:
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cS | -489626271744
	A = 1
	am = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(h+24))) = am
	if uint64(am) < 18446743571198377984 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(am)&-1048576)))
	if f == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if aW != h {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(A) < uint32(u) {
		goto ad
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aY = b6 + u
	if uint32(aY) < uint32(A) {
		goto n
	}
	aa = 2
	ab = aY
ae:
	if uint32(A) < uint32(u) {
		goto af
	}
	ac = u
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = ac
	if uint32(aa) < uint32(ab) {
		goto ah
	}
	aZ = aa
ai:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aZ - ac
aj:
	*(*int64)(unsafe.Add(a, uint32(h+32))) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	v = O + 964
	cc = m.G0
	w = cc - 16
	m.G0 = w
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	if k == 0 {
		goto h
	}
	I = k & -1048576
	cd = *(*int32)(unsafe.Add(a, uint32(I)))
	if cd != 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(I)+32))
	ce = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)+8))))
	if ce == 0 {
		goto h
	}
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(cf)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto h
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	if cg == 1 {
		goto ak
	}
al:
	cl = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, cl, k, cn)
	a = m.M
	b = m.StepsLeft
h:
	ae = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ae
	if ae == 0 {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae&-1048576)))
	if af == 0 {
		goto u
	}
	if k != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	m.StepsLeft = b - 1
	Fn1422(m, af, af+128, w+8, 20)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = w + 16
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	C = ct
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	C = 0
	goto i
A:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 4
	U = bp
	V = l0 + 24
	goto j
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 24
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bq
	goto G
C:
	bx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+68))
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz+172)))
	if by != bA {
		goto g
	}
	goto D
q:
	if i == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if y == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(y)+273)))
	if bF != 1 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)+60))
	if r == bG {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn1413(m, y+32, s+12)
	a = m.M
	b = m.StepsLeft
	goto b
E:
	bE = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if bE != 0 {
		goto b
	}
	goto F
ao:
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = 0
	goto b
ap:
	if h != 0 {
		goto V
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = bX
	V = bW
	goto j
a:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[70]))
	if aH == aG {
		T = aG
		goto v
	}
	aI = 0
	bK = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	if bK == aI {
		T = aI
		goto v
	}
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if bL&128 != 0 {
		goto aq
	}
	aJ = 1
ar:
	T = aJ
v:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bN = *(*int32)(unsafe.Add(a, _consts[5]))
	bO = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.StepsLeft = b - 1
	aK = Fn5881(m, l0, bH, bM, bN, o, bO)
	a = m.M
	b = m.StepsLeft
	aL = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aK
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aM
	if aK != 0 {
		goto as
	}
	aP = aM
	aQ = aL
	h = aA
at:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP
	m.G0 = n + 16
	goto ap
L:
	o = 2
	p = j
	goto a
r:
	o = 16
	p = aF
	goto a
H:
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if 16 < uint32(aE) {
		aF = 25
		goto r
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[8]))))
	j = bJ
	goto I
O:
	o = 12
	p = j
	goto a
N:
	o = 8
	p = j
	goto a
K:
	o = 7
	p = j
	goto a
M:
	o = 6
	p = j
	goto a
J:
	o = 4
	p = j
	goto a
aq:
	aJ = 2
	goto ar
as:
	aN = 1
	bP = *(*int32)(unsafe.Add(a, uint32(G)))
	if bP != 0 {
		H = aN
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, _consts[70]))
	if aO == 0 {
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	if bQ == 0 {
		goto w
	}
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if bR&16 == 0 {
		H = aN
		goto o
	}
w:
	if S == 0 {
		goto au
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)+4))
	H = bS & 1
o:
	m.StepsLeft = b - 1
	bT = Fn1633(m, l0, (p+T)&255, H, n+12, S)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aP = bV
	aQ = bU
	h = bT
	goto at
au:
	H = 0
	goto o
av:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto ac
m:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if b0 != 1 {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if b1 != 0 {
		goto c
	}
	if aS != 0 {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = h
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(b3) < uint32(b4) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto c
W:
	aT = 1
	if uint32(aT) < uint32(t) {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+196))
	X = aT
	Y = bY + t
	goto X
Y:
	Z = z
	goto Z
aa:
	aV = Y
	goto ab
aw:
	m.StepsLeft = b - 1
	b2 = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if b2 == 0 {
		goto av
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto aj
n:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if b7 != 1 {
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if b8 != 0 {
		goto d
	}
	if aW != 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = h
	ca = *(*int32)(unsafe.Add(a, uint32(f)+172))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(ca) < uint32(cb) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto d
ad:
	aX = 2
	if uint32(aX) < uint32(u) {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aa = aX
	ab = b5 + u
	goto ae
af:
	ac = A
	goto ag
ah:
	aZ = ab
	goto ai
az:
	m.StepsLeft = b - 1
	b9 = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if b9 == 0 {
		goto ay
	}
	goto aA
ak:
	ch = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+68))
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj+172)))
	if ci != ck {
		goto h
	}
	goto al
u:
	if k == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if B == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = v
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(B)+273)))
	if cp != 1 {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(B)+156))
	if v == cq {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn1413(m, B+128, w+12)
	a = m.M
	b = m.StepsLeft
	goto e
am:
	co = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if co != 0 {
		goto e
	}
	goto an
aB:
	*(*int32)(unsafe.Add(a, uint32(B)+156)) = 0
	goto e
Q:
	cx = m.G1
	*(*int32)(unsafe.Add(a, uint32(cx+40))) = a0
	goto R
t:
	an = base.I64_div_s(bc, int64(1000))
	bd = an >> 63
	if 8640000000000000 < uint64(an^bd-bd) {
		goto aC
	}
	bi = base.F64_convert_i64_s(an)
aD:
	L = bi
	goto l
aC:
	bi = math.Float64frombits(uint64(0xffffffffffffffff))
	goto aD
S:
	be = base.I64_trunc_sat_f64_s(L)
	ao = 1000
	bf = base.I64_div_s(be, ao)
	K = be - bf*ao
	*(*float64)(unsafe.Add(a, uint32(l+16))) = base.F64_convert_i64_s(K>>63 + bf)
	if K < 0 {
		goto aE
	}
	bg = K
aF:
	*(*int64)(unsafe.Add(a, uint32(l+24))) = bg*1000000&4294967232 | -541165879296
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(d)+44)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cV | -498216206336
	D = 2
	ap = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(l+32))) = ap
	if uint64(ap) < 18446743571198377984 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ap)&-1048576)))
	if g == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if a5 != l {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(D) < uint32(x) {
		goto aG
	}
	cF = *(*int32)(unsafe.Add(a, uint32(g)+196))
	a7 = cF + x
	if uint32(a7) < uint32(D) {
		goto p
	}
	ah = 3
	ai = a7
aH:
	if uint32(D) < uint32(x) {
		goto aI
	}
	aj = x
aJ:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = aj
	if uint32(ah) < uint32(ai) {
		goto aK
	}
	a8 = ah
aL:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = a8 - aj
aM:
	cL = int32(*(*int8)(unsafe.Add(a, uint32(d)+24)))
	*(*int64)(unsafe.Add(a, uint32(l+40))) = base.I64_extend_i32_u(cL) | -539018395648
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(l) | -498216206336
	goto T
aE:
	bg = K + ao
	goto aF
aN:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto aM
p:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if cG != 1 {
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if cH != 0 {
		goto f
	}
	if a5 != 0 {
		goto aO
	}
x:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = l
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+172))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(cJ) < uint32(cK) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto f
aG:
	a6 = 3
	if uint32(a6) < uint32(x) {
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)+196))
	ah = a6
	ai = cE + x
	goto aH
aI:
	aj = D
	goto aJ
aK:
	a8 = ai
	goto aL
aO:
	m.StepsLeft = b - 1
	cI = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if cI == 0 {
		goto aN
	}
	goto x
	goto x
}
func Fn8255(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, f, b, aE, aF, bv, bw, bx, by, bz, af, aG, aH, bA, ag, O int32
	var aI, bB, bC, bD, bE, bF, bG, y, ah, P, bH, ai, z, aJ, aK, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, aL, bV, bW, l int32
	var n, r, A, B, C, D, aj, ak, al, am, an, ao, ap, E, bX, aM int32
	var bY, aN, aq, aO, aP, g, aQ, bZ, h, Q, s, t, ar, b0, as, b1 int32
	var F, b2, at, aR, b3, b4, b5, aS, aT, aU, aV, au, aW, aX, b6, b7 int32
	var aY, aZ, b8, b9, ca, cb, cc, a0, cd, G, H, R, S, T, U, V int32
	var W, ce, cf, a1, av, e, a2, o, u, I, aw, X, cg, J, a3, ax int32
	var ch, p, K, a4, Y, a5, a6, a7, L, ay, Z, a8, a9, az, ba, v int32
	var bb, w, ci, aA, aa, ab, bc, ac, aB, bd, be, bf, bg, q, x, bh int32
	var cj, bi, bj, N, ck, cl, cm, cn, bk, ad, aC, ae, bl, bm, i, bn int32
	var co, cp, bo int32
	var bp, bq, cq, br, bs, bt, j, bu, k, cr, aD int64
	d = 0
	bp = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	aE = f + -56
	m.StepsLeft = c - 1
	Fn8317(m, aE, l1)
	a = m.M
	c = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aF == d {
		goto v
	}
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aF
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return
e:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bn
	goto b
x:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aZ
	goto b
y:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aK
	goto b
z:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aI
	goto b
v:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	by = 116
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(by)
	bz = 21536
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bz)
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = af + 1
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aG) <= uint32(aH) {
		goto A
	}
B:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 796
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aG
	m.StepsLeft = c - 1
	Fn8318(m, f+-56, l1)
	a = m.M
	c = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aI != 0 {
		goto z
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = y + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(P) < uint32(ah) {
		l = P
		n = y
		r = ah
		A = d
		B = d
		C = d
		D = d
		aj = d
		ak = d
		al = d
		am = d
		an = d
		ao = d
		ap = d
		E = 0
		goto l
	}
	if uint32(P) <= uint32(y) {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(bH+y<<1))))
	switch ai - 43 {
	case 0:
		goto D
	case 1:
		goto m
	case 2:
		goto E
	default:
	}
	if ai == 90 {
		z = f + -56
		goto f
	}
	if ai != 122 {
		goto m
	}
	z = f + -55
f:
	aJ = f + -56
	if z-aJ == 4 {
		l = P
		n = y
		r = ah
		A = d
		B = d
		C = d
		D = d
		aj = d
		ak = d
		al = d
		am = d
		an = d
		ao = d
		ap = d
		E = 0
		goto l
	}
	m.StepsLeft = c - 1
	Fn8319(m, aJ, l1, 0)
	a = m.M
	c = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aK != 0 {
		goto y
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+29)))
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(bI)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(bJ)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	l = bV
	n = aL
	r = aL + 1
	A = bQ
	B = bR
	C = bS
	D = bT
	aj = bK
	ak = bL
	al = bM
	am = bN
	an = bO
	ao = bP
	ap = bU
	E = bW
l:
	if uint32(l) < uint32(r) {
		G = l
		H = n
		R = r
		S = A
		T = B
		U = C
		V = D
		W = E
		goto h
	}
	if uint32(l) <= uint32(n) {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = bX + n<<1
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if bY != 91 {
		G = l
		H = n
		R = r
		S = A
		T = B
		U = C
		V = D
		W = E
		goto h
	}
	aN = l
	aq = aM + 2
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aO = aN - 1
	if aO != n {
		goto G
	}
H:
	g = f + -56
	aQ = 0
	bZ = m.G0
	h = bZ - 16
	m.G0 = h
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = Q + 1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(s) <= uint32(t) {
		goto I
	}
J:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(g))) = bq
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 3345779523584
i:
	m.G0 = h + 16
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aZ != 0 {
		goto x
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = cd
	H = a0
	R = a0 + 1
	S = cc
	T = cb
	U = ca
	V = b9
	W = b8
h:
	if uint32(G) < uint32(R) {
		aD = bp
		goto n
	}
	if uint32(G) <= uint32(H) {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(ce+H<<1))))
	if cf != 91 {
		aD = bp
		goto n
	}
	a1 = f + -56
	av = 0
	j = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(a2+1) <= uint32(e) {
		goto K
	}
	bu = j
L:
	i = 0
	k = bu
a:
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(a1))) = k
	bn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bn != 0 {
		goto w
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aD = cr
n:
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bE
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(l0))) = bx
	co = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+57)) = uint16(co)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+59)) = uint8(cp)
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bo
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(bo)
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = aD
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = S
	goto b
A:
	if uint32(aH) <= uint32(af) {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(bA+af<<1))))
	if ag == 32 {
		O = aE
		goto j
	}
	if ag == 84 {
		O = f + -55
		goto j
	}
	if ag != 116 {
		O = f + -53
		goto j
	}
	O = f + -54
j:
	if O-(f+-56) != 3 {
		goto C
	}
	goto B
E:
	z = f + -53
	goto f
D:
	z = f + -54
	goto f
m:
	z = f + -52
	goto f
G:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if aP == 61 {
		G = l
		H = n
		R = r
		S = A
		T = B
		U = C
		V = D
		W = E
		goto h
	}
	if aP != 93 {
		aN = aO
		aq = aq + 2
		goto F
	}
	goto H
g:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	as = Q + 2
	if uint32(t) < uint32(as) {
		F = s
		goto o
	}
	if uint32(t) <= uint32(s) {
		goto g
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(ar+s<<1))))
	if b1 != 33 {
		F = s
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = as
	F = as
o:
	if uint32(t) < uint32(F+1) {
		goto p
	}
	if uint32(t) <= uint32(F) {
		goto g
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(ar+F<<1))))
	switch b2 - 43 {
	case 0:
		at = h
		goto q
	default:
	case 2:
		goto N
	}
	at = h + 2
q:
	if at-h == 2 {
		goto p
	}
	m.StepsLeft = c - 1
	Fn8251(m, h, l1)
	a = m.M
	c = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aR != 0 {
		aY = aR
		goto r
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aT = b3
	aU = b4
	br = 0
	aV = b5
O:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = au + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aW) <= uint32(aX) {
		goto P
	}
Q:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(g))) = bs
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 3350074490880
	goto i
I:
	if uint32(t) <= uint32(Q) {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(ar+Q<<1))))
	if b0 == 91 {
		goto M
	}
	goto J
r:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(g))) = bt
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aY
	goto i
p:
	m.StepsLeft = c - 1
	Fn8252(m, h, l1)
	a = m.M
	c = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aS != 0 {
		aY = aS
		goto r
	}
	cq = *(*int64)(unsafe.Add(a, uint32(h)))
	aT = aQ
	aU = aQ
	br = cq
	aV = 0
	goto O
N:
	at = h + 1
	goto q
R:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	goto i
P:
	if uint32(aX) <= uint32(au) {
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(b6+au<<1))))
	if b7 == 93 {
		goto R
	}
	goto Q
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
K:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = a2
	I = av
	aw = av
	X = av
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(u) < uint32(e) {
		goto T
	}
	goto c
U:
	bu = base.I64_extend_i32_u(bm) | base.I64_extend_i32_u(bl)<<32
	goto L
s:
	goto U
k:
	if uint32(q+2) <= uint32(e) {
		u = x
		I = ad
		aw = aC
		X = ae
		goto S
	}
	bl = ad
	bm = ae
	goto s
V:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(o+u<<1))))
	if cg != 91 {
		bl = I
		bm = X
		goto s
	}
	if uint32(e) <= uint32(u) {
		goto W
	}
	J = u + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	a3 = 0
	ax = u + 2
	if uint32(e) < uint32(ax) {
		p = J
		K = a3
		goto t
	}
	if uint32(e) <= uint32(J) {
		goto c
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(o+J<<1))))
	if ch != 33 {
		p = J
		K = a3
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ax
	p = ax
	K = 1
t:
	a4 = 790
	Y = p + 1
	if uint32(e) < uint32(Y) {
		i = a4
		k = j
		goto a
	}
	if uint32(e) <= uint32(p) {
		goto c
	}
	a5 = p << 1
	a6 = o + a5
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if base.B2i32(a7 != 95)&base.B2i32(25 < uint32((a7-97)&65535)) != 0 {
		i = a4
		k = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
	if uint32(e) < uint32(p+2) {
		v = Y
		goto u
	}
	L = Y
	ay = a5 + (o + 2)
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) <= uint32(L) {
		goto c
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	a8 = 65535
	a9 = 0
	if base.B2i32(base.B2i32(uint32((Z-97)&a8) < 26)|base.B2i32(uint32((Z-48)&a8) < 10)|base.B2i32(Z == 95) == a9)&base.B2i32(Z != 45) == a9 {
		goto Y
	}
	v = L
u:
	bb = 794
	w = v + 1
	if uint32(e) < uint32(w) {
		i = bb
		k = j
		goto a
	}
	if uint32(e) <= uint32(v) {
		goto c
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(o+v<<1))))
	if ci != 61 {
		i = bb
		k = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	aA = 791
	if uint32(e) <= uint32(w) {
		i = aA
		k = j
		goto a
	}
	aa = v - p
	ab = w
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bc = e - ab
	ac = 0
	aB = o + ab<<1
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	be = 65535
	if base.B2i32(10 <= uint32((bd-48)&be))&base.B2i32(25 < uint32((bd&-33-65)&be)) != 0 {
		goto ab
	}
	bf = ac + 1
	if bc != bf {
		ac = bf
		aB = aB + 2
		goto aa
	}
	bg = bc
	q = e
ac:
	if bg == 0 {
		i = aA
		k = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	x = q + 1
	if uint32(e) < uint32(x) {
		goto ad
	}
	if uint32(e) <= uint32(q) {
		goto c
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(o+q<<1))))
	if bh != 45 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	if uint32(x) < uint32(e) {
		ab = x
		goto Z
	}
	i = aA
	k = j
	goto a
W:
	i = 792
	k = j
	goto a
Y:
	az = L + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = az
	ba = 2
	if uint32(L+ba) <= uint32(e) {
		L = az
		ay = ay + ba
		goto X
	}
	v = az
	goto u
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	cj = base.B2i32(aa == -1)
	bi = e - p
	if base.B2i32(cj == 0)&base.B2i32(uint32(bi) < uint32(aa)) != 0 {
		goto V
	}
	if aa == -1 {
		goto ag
	}
	bj = aa
ah:
	if bj != 4 {
		goto d
	}
	if o != 0 {
		goto ai
	}
	N = 2
aj:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if ck != 117 {
		goto d
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(N)+2)))
	if cl != 45 {
		goto d
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	if cm != 99 {
		goto d
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	if cn != 97 {
		goto d
	}
	if I == 0 {
		goto ak
	}
	bk = 0
	if (K|aw)&1 == bk {
		ad = I
		aC = bk
		ae = X
		goto k
	}
al:
	i = 795
	k = j
	goto a
ab:
	bg = ac
	q = ab + ac
	goto ac
ad:
	i = 793
	k = j
	goto a
ae:
	if bh == 93 {
		goto af
	}
	i = 793
	k = j
	goto a
d:
	if K == 0 {
		ad = I
		aC = aw
		ae = X
		goto k
	}
	goto al
ag:
	bj = bi
	goto ah
ai:
	N = a6
	goto aj
ak:
	ad = q - w
	aC = K
	ae = w
	goto k
}
func Fn8259(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, f, b, H, b4, aV, aW, b5, aX, at, au, aY, b6, b7, b8, b9 int32
	var ca, cb, aZ, I, cc, av, J, a0, a1, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, n, K, L, N, O, aw, ax, ay int32
	var az, aA, aB, aC, P, t, v, ab, h, cs, a2, ct, a3, a4, cu, p int32
	var ac, aD, aE, a5, cv, a6, a7, a8, cw, a9, ba, aF, cx, w, aG, bb int32
	var bc, cy, bd, be, bf, cz, bg, bh, bi, q, cA, cB, cC, cD, cE, o int32
	var cF, Q, bj, cG, R, aH, x, cH, cI, y, aI, bk, cJ, bl, cK, bm int32
	var bn, bo, cL, bp, bq, ad, cM, cN, S, z, br, cO, ae, bs, g, bt int32
	var cP, i, af, A, B, aJ, cQ, aK, cR, T, cS, aL, bu, cT, cU, cV int32
	var bv, bw, bx, by, aM, bz, bA, cW, cX, bB, bC, cY, cZ, c0, c1, c2 int32
	var bD, c3, ag, U, V, ah, ai, aj, ak, al, c4, c5, bE, aN, e, bF int32
	var r, C, W, aO, am, c6, X, bG, aP, c7, s, Y, bH, an, bI, bJ int32
	var D, ao, bK, bL, aQ, E, bM, F, c8, aR, ap, aq, bN, Z, bO, bP int32
	var bQ, bR, u, G, bS, c9, bT, bU, aa, da, db, dc, dd, bV, ar, aS int32
	var as, bW, bX, j, bY, aT, de, df int32
	var bZ, dg, b0, b1, b2, k, b3, l, dh, aU int64
	d = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b4 = 29780
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(b4)
	aV = H + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aW) < uint32(aV) {
		au = d
		goto q
	}
	if uint32(aW) <= uint32(H) {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b5+H))))
	if aX == 84 {
		at = f + -56
		goto r
	}
	if aX != 116 {
		at = f + -54
		goto r
	}
	at = f + -55
r:
	if at-(f+-56) == 2 {
		au = d
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aV
	au = 1
q:
	m.StepsLeft = c - 1
	Fn8314(m, f+-56, l1)
	a = m.M
	c = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aY == 0 {
		goto H
	}
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aY
c:
	m.G0 = b - -64
	m.StepsLeft = c
	return
g:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bY
	goto c
J:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bC
	goto c
K:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = a1
	goto c
H:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aZ) < uint32(I+1) {
		n = I
		K = d
		L = d
		N = d
		O = d
		aw = d
		ax = d
		ay = d
		az = d
		aA = d
		aB = d
		aC = d
		P = 0
		goto s
	}
	if uint32(aZ) <= uint32(I) {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(cc+I))))
	switch av - 43 {
	case 0:
		goto L
	case 1:
		goto t
	case 2:
		goto M
	default:
	}
	if av == 90 {
		J = f + -56
		goto h
	}
	if av != 122 {
		goto t
	}
	J = f + -55
h:
	a0 = f + -56
	if J-a0 == 4 {
		n = I
		K = d
		L = d
		N = d
		O = d
		aw = d
		ax = d
		ay = d
		az = d
		aA = d
		aB = d
		aC = d
		P = 0
		goto s
	}
	m.StepsLeft = c - 1
	Fn8315(m, a0, l1, 0)
	a = m.M
	c = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a1 != 0 {
		goto K
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+29)))
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(cd)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(ce)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	co = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	n = cq
	K = cl
	L = cm
	N = cn
	O = co
	aw = cf
	ax = cg
	ay = ch
	az = ci
	aA = cj
	aB = ck
	aC = cp
	P = cr
s:
	if au == 0 {
		goto N
	}
O:
	S = n + 1
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(z) < uint32(S) {
		ag = S
		U = n
		V = z
		ah = K
		ai = L
		aj = N
		ak = O
		al = P
		goto j
	}
	if uint32(z) <= uint32(n) {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(br+n))))
	if cO != 91 {
		ag = S
		U = n
		V = z
		ah = K
		ai = L
		aj = N
		ak = O
		al = P
		goto j
	}
	ae = S
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ae != z {
		goto Q
	}
R:
	g = f + -56
	bt = 0
	cP = m.G0
	i = cP - 16
	m.G0 = i
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = af + 1
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(A) <= uint32(B) {
		goto S
	}
T:
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bZ
	*(*int64)(unsafe.Add(a, uint32(g))) = bZ
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 3345779523584
k:
	m.G0 = i + 16
	bC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bC != 0 {
		goto J
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = bD + 1
	U = bD
	V = c3
	ah = c2
	ai = c1
	aj = c0
	ak = cZ
	al = cY
j:
	if uint32(V) < uint32(ag) {
		aU = 0
		goto u
	}
	if uint32(V) <= uint32(U) {
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4+U))))
	if c5 != 91 {
		aU = 0
		goto u
	}
	bE = f + -56
	aN = 0
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(bF+1) <= uint32(e) {
		goto U
	}
	b3 = k
V:
	j = 0
	l = b3
a:
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(bE))) = l
	bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bY != 0 {
		goto I
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aU = dh
u:
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b6
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b7
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b8
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b9
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ca
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cb
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	de = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+57)) = uint16(de)
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+59)) = uint8(df)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aT
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(aT)
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = aU
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ah
	goto c
M:
	J = f + -53
	goto h
L:
	J = f + -54
	goto h
t:
	J = f + -52
	goto h
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	t = f + -56
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = v + 2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(ab) {
		goto l
	}
	if uint32(h) <= uint32(v) {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = cs + v
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if ct != 45 {
		goto l
	}
	a3 = h - v
	if uint32(a3) <= uint32(h) {
		goto W
	}
	a4 = 0
X:
	if a4 == 1 {
		goto m
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+1)))
	if cu != 45 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	p = v + 4
	ac = ab
Y:
	aD = 767
	if uint32(h) < uint32(p) {
		q = aD
		goto b
	}
	if uint32(h) <= uint32(ac) {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = aE + ac
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a6 = cv - 48
	if 9 < uint32(a6&255) {
		q = aD
		goto b
	}
	a7 = h - ac
	if uint32(a7) <= uint32(h) {
		goto Z
	}
	a8 = 0
aa:
	if a8 == 1 {
		goto e
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(a5+1))))
	a9 = cw - 48
	if 9 < uint32(a9&255) {
		q = aD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	ba = a9 + a6*10
	if 12 <= uint32((ba-1)&255) {
		q = 773
		goto b
	}
	aF = p + 1
	if uint32(h) < uint32(aF) {
		w = p
		goto v
	}
	if uint32(h) <= uint32(p) {
		goto e
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(p+aE))))
	if cx != 45 {
		w = p
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aF
	w = aF
v:
	aG = 768
	bb = w + 2
	if uint32(h) < uint32(bb) {
		q = aG
		goto b
	}
	if uint32(h) <= uint32(w) {
		goto e
	}
	bc = w + aE
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	bd = cy - 48
	if 9 < uint32(bd&255) {
		q = aG
		goto b
	}
	be = h - w
	if uint32(be) <= uint32(h) {
		goto ab
	}
	bf = 0
ac:
	if bf == 1 {
		goto e
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(bc+1))))
	bg = cz - 48
	if 9 < uint32(bg&255) {
		q = aG
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bb
	bh = bg + bd*10
	if 31 <= uint32((bh-1)&255) {
		q = 774
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	bi = 255
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ba & bi
	*(*int32)(unsafe.Add(a, uint32(t))) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bh & bi
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cA != 0 {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cB != n {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[73]))))
	if cE < cC {
		goto n
	}
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 797
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	goto ad
m:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
l:
	p = ab
	ac = v
	goto Y
W:
	a4 = a3
	goto X
e:
	goto m
Z:
	a8 = a7
	goto aa
ab:
	bf = be
	goto ac
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	o = f + -56
	cF = m.G0
	Q = cF - 16
	m.G0 = Q
	m.StepsLeft = c - 1
	Fn8316(m, Q+8, l1)
	a = m.M
	c = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bj != 0 {
		goto ae
	}
	cG = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = R + 1
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(x) < uint32(aH) {
		y = R
		goto w
	}
	if uint32(x) <= uint32(R) {
		goto af
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH+R))))
	if cI != 45 {
		y = R
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aH
	y = aH
w:
	aI = 767
	bk = y + 2
	if uint32(x) < uint32(bk) {
		ad = aI
		goto o
	}
	if uint32(x) <= uint32(y) {
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = cJ + y
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	bm = cK - 48
	if 9 < uint32(bm&255) {
		ad = aI
		goto o
	}
	bn = x - y
	if uint32(bn) <= uint32(x) {
		goto ag
	}
	bo = 0
ah:
	if bo == 1 {
		goto x
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bl+1))))
	bp = cL - 48
	if 9 < uint32(bp&255) {
		ad = aI
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bk
	bq = bp + bm*10
	if uint32((bq-1)&255) < 12 {
		goto ai
	}
	ad = 773
o:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ad
y:
	m.G0 = Q + 16
	cM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cM != 0 {
		goto z
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cN != n {
		goto z
	}
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 798
	goto c
x:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bj
	goto y
ai:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = cG
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bq & 255
	goto y
ag:
	bo = bn
	goto ah
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	goto O
Q:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ae+br))))
	if bs == 61 {
		ag = S
		U = n
		V = z
		ah = K
		ai = L
		aj = N
		ak = O
		al = P
		goto j
	}
	if bs != 93 {
		ae = ae + 1
		goto P
	}
	goto R
i:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	aK = af + 2
	if uint32(B) < uint32(aK) {
		T = A
		goto A
	}
	if uint32(B) <= uint32(A) {
		goto i
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(A+aJ))))
	if cR != 33 {
		T = A
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aK
	T = aK
A:
	if uint32(B) < uint32(T+1) {
		goto B
	}
	if uint32(B) <= uint32(T) {
		goto i
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(T+aJ))))
	switch cS - 43 {
	case 0:
		aL = i
		goto C
	default:
	case 2:
		goto ak
	}
	aL = i + 2
C:
	if aL-i == 2 {
		goto B
	}
	m.StepsLeft = c - 1
	Fn8249(m, i, l1)
	a = m.M
	c = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bu != 0 {
		bB = bu
		goto D
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bw = cT
	bx = cU
	b0 = 0
	by = cV
al:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = aM + 1
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(bz) <= uint32(bA) {
		goto am
	}
an:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b1
	*(*int64)(unsafe.Add(a, uint32(g))) = b1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 3350074490880
	goto k
S:
	if uint32(B) <= uint32(af) {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+af))))
	if cQ == 91 {
		goto aj
	}
	goto T
D:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b2
	*(*int64)(unsafe.Add(a, uint32(g))) = b2
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bB
	goto k
B:
	m.StepsLeft = c - 1
	Fn8250(m, i, l1)
	a = m.M
	c = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bv != 0 {
		bB = bv
		goto D
	}
	dg = *(*int64)(unsafe.Add(a, uint32(i)))
	bw = bt
	bx = bt
	b0 = dg
	by = 0
	goto al
ak:
	aL = i + 1
	goto C
ao:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	goto k
am:
	if uint32(bA) <= uint32(aM) {
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW+aM))))
	if cX == 93 {
		goto ao
	}
	goto an
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
U:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = bF
	W = aN
	aO = aN
	am = aN
ap:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(C) < uint32(e) {
		goto aq
	}
	goto d
ar:
	b3 = base.I64_extend_i32_u(bX) | base.I64_extend_i32_u(bW)<<32
	goto V
E:
	goto ar
p:
	if uint32(u+2) <= uint32(e) {
		C = G
		W = ar
		aO = aS
		am = as
		goto ap
	}
	bW = ar
	bX = as
	goto E
as:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(C+r))))
	if c6 != 91 {
		bW = W
		bX = am
		goto E
	}
	if uint32(e) <= uint32(C) {
		goto at
	}
	X = C + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	bG = 0
	aP = C + 2
	if uint32(e) < uint32(aP) {
		s = X
		Y = bG
		goto F
	}
	if uint32(e) <= uint32(X) {
		goto d
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(X+r))))
	if c7 != 33 {
		s = X
		Y = bG
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aP
	s = aP
	Y = 1
F:
	bH = 790
	an = s + 1
	if uint32(e) < uint32(an) {
		j = bH
		l = k
		goto a
	}
	if uint32(e) <= uint32(s) {
		goto d
	}
	bI = s + r
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if base.B2i32(bJ != 95)&base.B2i32(25 < uint32((bJ-97)&255)) != 0 {
		j = bH
		l = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = an
	if uint32(e) < uint32(s+2) {
		E = an
		goto G
	}
	D = an
au:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) <= uint32(D) {
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D+r))))
	bK = 255
	bL = 0
	if base.B2i32(base.B2i32(uint32((ao-97)&bK) < 26)|base.B2i32(uint32((ao-48)&bK) < 10)|base.B2i32(ao == 95) == bL)&base.B2i32(ao != 45) == bL {
		goto av
	}
	E = D
G:
	bM = 794
	F = E + 1
	if uint32(e) < uint32(F) {
		j = bM
		l = k
		goto a
	}
	if uint32(e) <= uint32(E) {
		goto d
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(E+r))))
	if c8 != 61 {
		j = bM
		l = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	aR = 791
	if uint32(e) <= uint32(F) {
		j = aR
		l = k
		goto a
	}
	ap = E - s
	aq = F
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bN = e - aq
	Z = 0
ax:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(Z+(aq+r)))))
	bP = 255
	if base.B2i32(10 <= uint32((bO-48)&bP))&base.B2i32(25 < uint32((bO&-33-65)&bP)) != 0 {
		goto ay
	}
	bQ = Z + 1
	if bN != bQ {
		Z = bQ
		goto ax
	}
	bR = bN
	u = e
az:
	if bR == 0 {
		j = aR
		l = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	G = u + 1
	if uint32(e) < uint32(G) {
		goto aA
	}
	if uint32(e) <= uint32(u) {
		goto d
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(u+r))))
	if bS != 45 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	if uint32(G) < uint32(e) {
		aq = G
		goto aw
	}
	j = aR
	l = k
	goto a
at:
	j = 792
	l = k
	goto a
av:
	aQ = D + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aQ
	if uint32(D+2) <= uint32(e) {
		D = aQ
		goto au
	}
	E = aQ
	goto G
aC:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	c9 = base.B2i32(ap == -1)
	bT = e - s
	if base.B2i32(c9 == 0)&base.B2i32(uint32(bT) < uint32(ap)) != 0 {
		goto as
	}
	if ap == -1 {
		goto aD
	}
	bU = ap
aE:
	if bU != 4 {
		goto f
	}
	if r != 0 {
		goto aF
	}
	aa = 1
aG:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if da != 117 {
		goto f
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if db != 45 {
		goto f
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	if dc != 99 {
		goto f
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3)))
	if dd != 97 {
		goto f
	}
	if W == 0 {
		goto aH
	}
	bV = 0
	if (Y|aO)&1 == bV {
		ar = W
		aS = bV
		as = am
		goto p
	}
aI:
	j = 795
	l = k
	goto a
ay:
	bR = Z
	u = aq + Z
	goto az
aA:
	j = 793
	l = k
	goto a
aB:
	if bS == 93 {
		goto aC
	}
	j = 793
	l = k
	goto a
f:
	if Y == 0 {
		ar = W
		aS = aO
		as = am
		goto p
	}
	goto aI
aD:
	bU = bT
	goto aE
aF:
	aa = bI
	goto aG
aH:
	ar = u - F
	aS = Y
	as = F
	goto p
}
func Fn8917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, af, g, h, i, c, G, H, I, ag, ah, J, v, w, K, ai int32
	var x, y, L, aj, N, j, k, l, O, z, P, Q, R, e, S, A int32
	var ak, T, B, C, U, q, r, D, al, n, am, f, o, V, W, X int32
	var Y, Z, an, E, ao, ap, aq, ar, aa, as, s, at, F, p, ab, ac int32
	var au, t, ad, ae, av, d int32
	u = 0
	af = m.G0
	g = af - 16
	m.G0 = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(h < u)|base.B2i32(l2 <= h) != 0 {
		goto b
	}
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + i
	m.StepsLeft = b - 1
	c = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, h, l3)
	a = m.M
	b = m.StepsLeft
	switch c - 117 {
	case 0:
		goto k
	case 1, 2:
		goto l
	case 3:
		goto m
	default:
	}
	J = 8
	if c == 85 {
		j = J
		k = J
		l = i
		goto c
	}
l:
	if c&65528 != 48 {
		goto n
	}
	v = c - 48
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 <= w {
		f = v
		o = w
		goto o
	}
	m.StepsLeft = b - 1
	K = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, w, l3)
	a = m.M
	b = m.StepsLeft
	if uint32((K-56)&65535) < 65528 {
		n = v
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	y = K + v<<3 - 48
	if l2 <= x {
		n = y
		goto e
	}
	m.StepsLeft = b - 1
	L = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, x, l3)
	a = m.M
	b = m.StepsLeft
	if uint32((L-56)&65535) < 65528 {
		n = y
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj + 1
	n = L + y<<3 - 48
e:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = n
	o = am
o:
	if base.B2i32(f&2096128 != 55296)|base.B2i32(l2 <= o) != 0 {
		d = f
		goto a
	}
	V = o + 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V
	m.StepsLeft = b - 1
	W = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, o, l3)
	a = m.M
	b = m.StepsLeft
	if W == 92 {
		goto p
	}
	E = W
q:
	if E&-1024 != 56320 {
		d = f
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao
	d = f<<10 + E - 56613888
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	d = -1
	goto a
n:
	if c == 97 {
		goto r
	}
	if uint32(c) < 97 {
		goto d
	}
	switch c - 98 {
	case 0:
		s = 25857268
		goto f
	default:
	case 3:
		goto s
	}
	if uint32(c) < 101 {
		goto d
	}
	switch c - 102 {
	case 0:
		s = 25857276
		goto f
	default:
	case 8:
		goto t
	}
	if uint32(c) < 110 {
		goto d
	}
	if c == 114 {
		goto u
	}
	if uint32(c) < 114 {
		goto d
	}
	if c == 116 {
		goto v
	}
	if uint32(c) < 116 {
		goto d
	}
	aa = c - 99
	if aa == 0 {
		goto h
	}
	if aa == 19 {
		s = 25857292
		goto f
	}
w:
	if c&64512 != 55296 {
		d = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 <= ad {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	ae = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, ad, l3)
	a = m.M
	b = m.StepsLeft
	if ae&64512 != 56320 {
		d = c
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = av + 1
	d = c<<10 + ae - 56613888
	goto a
c:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 <= O {
		goto b
	}
	z = 0
	P = O
	Q = u
	R = u
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	e = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, P, l3)
	a = m.M
	b = m.StepsLeft
	S = e - 48
	if uint32(S&65535) <= 9 {
		A = S
		goto i
	}
	if uint32((e-65)&65535) <= 5 {
		goto y
	}
	if uint32((e-103)&65535) < 65530 {
		r = z
		D = Q
		goto j
	}
	A = e - 87
i:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = 1
	B = ak + T
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	C = A | z<<4
	U = R + T
	q = base.I32_extend8_s(U)
	if l2 <= B {
		r = C
		D = q
		goto j
	}
	if q < j {
		z = C
		P = B
		Q = q
		R = U
		goto x
	}
	r = C
	D = q
j:
	if D < k {
		goto b
	}
	if l == 0 {
		goto z
	}
A:
	if 1114111 < uint32(r) {
		goto b
	}
	n = r
	goto e
k:
	N = 4
	j = N
	k = N
	l = i
	goto c
m:
	G = 2
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 <= H {
		goto B
	}
	I = 1
	m.StepsLeft = b - 1
	ag = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, H, l3)
	a = m.M
	b = m.StepsLeft
	if ag != 123 {
		j = G
		k = I
		l = i
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah + 1
	j = 8
	k = I
	l = 0
	goto c
B:
	j = G
	k = 1
	l = i
	goto c
y:
	A = e - 55
	goto i
z:
	if e != 125 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = al + 1
	goto A
p:
	if l2 <= V {
		d = f
		goto a
	}
	X = 12
	Y = o + X
	if Y < l2 {
		goto C
	}
	Z = l2
D:
	m.StepsLeft = b - 1
	an = Fn8917(m, l0, g+X, Z, l3)
	a = m.M
	b = m.StepsLeft
	E = an
	goto q
C:
	Z = Y
	goto D
r:
	ap = int32(*(*uint16)(unsafe.Add(a, _consts[74])))
	d = ap
	goto a
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 <= F {
		d = 99
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + 1
	m.StepsLeft = b - 1
	p = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, F, l3)
	a = m.M
	b = m.StepsLeft
	if p&64512 != 55296 {
		t = p
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 <= ab {
		t = p
		goto g
	}
	m.StepsLeft = b - 1
	ac = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, ab, l3)
	a = m.M
	b = m.StepsLeft
	if ac&64512 != 56320 {
		t = p
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = au + 1
	t = p<<10 + ac - 56613888
g:
	d = t & 31
	goto a
d:
	if c != 99 {
		goto w
	}
	goto h
f:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	d = at
	goto a
t:
	s = 25857280
	goto f
s:
	as = int32(*(*uint16)(unsafe.Add(a, _consts[75])))
	d = as
	goto a
u:
	aq = int32(*(*uint16)(unsafe.Add(a, _consts[76])))
	d = aq
	goto a
v:
	ar = int32(*(*uint16)(unsafe.Add(a, _consts[77])))
	d = ar
	goto a
}
func Fn9353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aU, u, aV, c, p, ai, aj, ak, al, v, am, w, R, x, an int32
	var aW, aX, ao, y, aY, S, aZ, a0, f, z, i, a1, q, ap, aq, ar int32
	var as, A, at, B, T, C, au, a2, a3, av, D, a4, U, a5, a6, a7 int32
	var g, E, j, a8, r, aw, ax, ay, az, F, aA, G, V, H, aB, a9 int32
	var ba, aC, I, bb, W, bc, bd, be, h, J, k, bf, aD, s, aE, aF int32
	var aG, aH, K, aI, L, X, N, aJ, bg, bh, aK, O, Y, bi, Z, bj int32
	var bk, bl, d, aL, aa, t, aM, P, aN, n, aO, ab, ac, bm, bn, ad int32
	var ae, bo, l, af, ag, aP, bp, aQ, ah, o, aR, bq, Q, br, aS, bs int32
	var bt, aT int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(e == 0)|base.B2i32(l3 <= l2) != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < aU {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if -1 <= c {
		goto q
	}
r:
	if c <= -2 {
		goto s
	}
	if c < u {
		S = c
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = 0
	if base.B2i32(p <= ai)|base.B2i32(c < p) == ai {
		goto t
	}
	if 1073741824 <= u {
		goto u
	}
	aj = 1
	ak = u << (uint(aj) % 32)
	al = c + aj
	if al < ak {
		goto v
	}
	v = al
w:
	if v < p {
		goto x
	}
	am = p
y:
	if 0 < p {
		goto z
	}
	w = v
A:
	if 536870912 <= w {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	x = w << 2
	an = 25542640
	if R == an {
		goto C
	}
	if x == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aX = Fn1064(m, R, x)
	a = m.M
	b = m.StepsLeft
	ao = aX
E:
	y = ao
i:
	if y == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = aY
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(aZ+S<<2))) = aV
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a0 + 1
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if base.B2i32(-1 <= i)&base.B2i32(i < z) != 0 {
		U = i
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < a1 {
		goto b
	}
	if i <= -2 {
		goto G
	}
	if i < z {
		U = i
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = 0
	if base.B2i32(q <= ap)|base.B2i32(i < q) == ap {
		goto H
	}
	if 1073741824 <= z {
		goto I
	}
	aq = 1
	ar = z << (uint(aq) % 32)
	as = i + aq
	if as < ar {
		goto J
	}
	A = as
K:
	if A < q {
		goto L
	}
	at = q
M:
	if 0 < q {
		goto N
	}
	B = A
O:
	if 536870912 <= B {
		goto P
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	C = B << 2
	au = 25542640
	if T == au {
		goto Q
	}
	if C == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	a3 = Fn1064(m, T, C)
	a = m.M
	b = m.StepsLeft
	av = a3
S:
	D = av
k:
	if D == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = a4
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(a5+U<<2))) = l1
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a6 + 1
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.B2i32(-1 <= j)&base.B2i32(j < E) != 0 {
		W = j
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < a8 {
		goto c
	}
	if j <= -2 {
		goto U
	}
	if j < E {
		W = j
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aw = 0
	if base.B2i32(r <= aw)|base.B2i32(j < r) == aw {
		goto V
	}
	if 1073741824 <= E {
		goto W
	}
	ax = 1
	ay = E << (uint(ax) % 32)
	az = j + ax
	if az < ay {
		goto X
	}
	F = az
Y:
	if F < r {
		goto Z
	}
	aA = r
aa:
	if 0 < r {
		goto ab
	}
	G = F
ac:
	if 536870912 <= G {
		goto ad
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	H = G << 2
	aB = 25542640
	if V == aB {
		goto ae
	}
	if H == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	ba = Fn1064(m, V, H)
	a = m.M
	b = m.StepsLeft
	aC = ba
ag:
	I = aC
m:
	if I == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = bb
l:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(bc+W<<2))) = l2 + a7
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bd + 1
c:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if base.B2i32(-1 <= k)&base.B2i32(k < J) != 0 {
		Z = k
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < bf {
		goto e
	}
	if k < -1 {
		goto ai
	}
	if k < J {
		Z = k
		goto f
	}
	aD = 1
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aE = 0
	if base.B2i32(s <= aE)|base.B2i32(k < s) == aE {
		goto aj
	}
	if 1073741823 < J {
		Y = aD
		goto n
	}
	aF = 1
	aG = J << (uint(aF) % 32)
	aH = k + aF
	if aH < aG {
		goto ak
	}
	K = aH
al:
	if K < s {
		goto am
	}
	aI = s
an:
	if 0 < s {
		goto ao
	}
	L = K
ap:
	if 536870911 < L {
		Y = aD
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+16))
	N = L << 2
	aJ = 25542640
	if X == aJ {
		goto aq
	}
	if N == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	bh = Fn1064(m, X, N)
	a = m.M
	b = m.StepsLeft
	aK = bh
as:
	O = aK
o:
	if O != 0 {
		goto at
	}
	Y = 7
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Y
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c < 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c <= aL {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aa < c {
		goto au
	}
	l = aL
av:
	if c <= l {
		goto g
	}
	af = (c - l) & 3
	if af != 0 {
		goto aw
	}
	ah = l
ax:
	if 4294967292 < uint32(l-c) {
		goto g
	}
	o = ah << 2
	aR = c - ah
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(bq+o))) = Q
	br = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(br+o+aS))) = Q
	bs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bs+o+8))) = Q
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bt+o+12))) = Q
	aT = aR - aS
	if aT != 0 {
		o = o + 16
		aR = aT
		goto ay
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
a:
	m.StepsLeft = b
	return
q:
	if c < u {
		S = c
		goto h
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 15
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto d
v:
	v = ak
	goto w
x:
	am = v
	goto y
z:
	w = am
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto d
C:
	if x == 0 {
		ao = an
		goto E
	}
	m.StepsLeft = b - 1
	aW = Fn1061(m, x)
	a = m.M
	b = m.StepsLeft
	y = aW
	goto i
D:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	y = 25542640
	goto i
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 7
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 15
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto b
J:
	A = ar
	goto K
L:
	at = A
	goto M
N:
	B = at
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto b
Q:
	if C == 0 {
		av = au
		goto S
	}
	m.StepsLeft = b - 1
	a2 = Fn1061(m, C)
	a = m.M
	b = m.StepsLeft
	D = a2
	goto k
R:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	D = 25542640
	goto k
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 7
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 15
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto c
X:
	F = ay
	goto Y
Z:
	aA = F
	goto aa
ab:
	G = aA
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto c
ae:
	if H == 0 {
		aC = aB
		goto ag
	}
	m.StepsLeft = b - 1
	a9 = Fn1061(m, H)
	a = m.M
	b = m.StepsLeft
	I = a9
	goto m
af:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	I = 25542640
	goto m
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 7
	goto c
f:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(bj+Z<<2))) = l3 + be
	bk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bk + 1
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bl <= 0 {
		goto a
	}
	goto e
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto e
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 15
	goto e
at:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = O
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Z = bi
	goto f
ak:
	K = aG
	goto al
am:
	aI = K
	goto an
ao:
	L = aI
	goto ap
aq:
	if N == 0 {
		aK = aJ
		goto as
	}
	m.StepsLeft = b - 1
	bg = Fn1061(m, N)
	a = m.M
	b = m.StepsLeft
	O = bg
	goto o
ar:
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	O = 25542640
	goto o
au:
	if 1073741823 < aa {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.B2i32(0 < t)&base.B2i32(t < c) != 0 {
		goto a
	}
	aM = aa << 1
	if c < aM {
		goto az
	}
	P = c
aA:
	if P < t {
		goto aB
	}
	aN = t
aC:
	if 0 < t {
		goto aD
	}
	n = P
aE:
	if 536870911 < n {
		goto a
	}
	aO = n << 2
	ab = 25542640
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ac == ab {
		goto aF
	}
	if n == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	bn = Fn1064(m, ac, aO)
	a = m.M
	b = m.StepsLeft
	ad = bn
aH:
	if ad == 0 {
		goto a
	}
	ae = ad
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = bo
	goto av
az:
	P = aM
	goto aA
aB:
	aN = P
	goto aC
aD:
	n = aN
	goto aE
aF:
	if n == 0 {
		ae = ab
		goto p
	}
	m.StepsLeft = b - 1
	bm = Fn1061(m, aO)
	a = m.M
	b = m.StepsLeft
	ad = bm
	goto aH
aG:
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	ae = ab
	goto p
aw:
	ag = l << 2
	aP = af
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bp+ag))) = 0
	aQ = aP - 1
	if aQ != 0 {
		ag = ag + 4
		aP = aQ
		goto aI
	}
	ah = l + af
	goto ax
}
func Fn9375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, cr, n, t, cs, ct, cu, b, af, ag, cv, cw, cx, cy, ah, ai int32
	var aj, cz, u, cA, cB, cC, ak, cD, cE, al, am, o, cF, cG, cH, an int32
	var ao, cI, cJ, v, g, ap, w, x, cK, cL, cM, p, aq, cN, ar, cO int32
	var d, q, cP, as, at, au, y, av, aw, ax, ay, z, az, aA, aB, aC int32
	var A, aD, aE, aF, aG, B, aH, aI, aJ, aK, C, aL, aM, aN, aO, D int32
	var aP, aQ, aR, aS, E, aT, aU, aV, aW, F, aX, aY, aZ, a0, G, a1 int32
	var a2, a3, a4, H, a5, a6, a7, a8, I, a9, ba, bb, bc, J, bd, be int32
	var bf, bg, K, bh, bi, bj, bk, L, bl, bm, bn, bo, N, bp, bq, br int32
	var bs, O, bt, bu, bv, bw, P, bx, by, bz, bA, Q, bB, bC, bD, bE int32
	var R, bF, bG, bH, bI, S, bJ, bK, bL, bM, T, bN, bO, bP, bQ, U int32
	var bR, V, cQ, bS, bT, bU, W, bV, bW, bX, cR, cS, cT, X, cU, cV int32
	var cW, bY, bZ, cX, cY, b0, b1, b2, b3, b4, cZ, b5, Y, c0, c1, b6 int32
	var b7, c2, c3, b8, Z, b9, c4, f, i, ca, cb, c5, c6, cc, cd, ce int32
	var cf, cg, ch, aa, ci, cj, c7, c8, ck, cl, c9, da, cm, ab, cn, db int32
	var j, k, co, cp, cq, dc, ac, dd, de, r, ad, df, dg, dh, s int32
	var h, di, e, ae float64
	l = 0
	h = float64(0)
	cr = m.G0
	n = cr - 16
	m.G0 = n
	if l1 == 1 {
		goto j
	}
	m.StepsLeft = c - 1
	dh = Fn9007(m, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	s = dh
d:
	m.G0 = n + 16
	m.StepsLeft = c
	return s
j:
	t = 0
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t < cs {
		s = t
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	m.StepsLeft = c - 1
	b = m.T0[cu].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	ag = af | 16
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(ag)
	cv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cv {
		g = l
		e = h
		goto a
	}
	if af&1 == 0 {
		goto l
	}
	u = ag
m:
	if u&2 == 0 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u&1 != 0 {
		v = am
		goto f
	}
	o = am
o:
	cF = *(*int32)(unsafe.Add(a, uint32(b)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+124))
	m.StepsLeft = c - 1
	m.T0[cG].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cH {
		g = o
		e = h
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if an&20 == 4 {
		goto p
	}
	ao = -12
q:
	cI = ao&an | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cJ {
		g = o
		e = h
		goto a
	}
	v = o
f:
	di = *(*float64)(unsafe.Add(a, uint32(b)+128))
	g = v
	e = di
a:
	ap = b + 4
	w = 1
	x = 140743
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if cK&8 != 0 {
		goto s
	}
t:
	p = int32(uint32(w+x) >> 1)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if aq == 127 {
		goto u
	}
	X = aq
v:
	*(*uint8)(unsafe.Add(a, uint32(b)+101)) = uint8(X)
	cU = X + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	cW = cV & 244
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(cW)
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bY < bZ {
		f = bZ
		i = bY
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+124))
	m.StepsLeft = c - 1
	m.T0[cY].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b0 < b1 {
		f = b1
		i = b0
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if b2&20 == 4 {
		goto w
	}
	b3 = -12
x:
	b4 = b3 & b2
	cZ = b4 | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(cZ)
	b5 = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b5 < Y {
		f = Y
		i = b5
		goto b
	}
	if b4&2 == 0 {
		goto y
	}
	b9 = Y
z:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = b9
	i = c4
b:
	if i != p {
		co = f
		goto g
	}
	ca = 0
	if ca < f {
		j = f
		k = ca
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if cb&1 == 0 {
		goto A
	}
	ci = f
	cj = cb
B:
	if cj&2 == 0 {
		goto C
	}
	cn = ci
D:
	db = *(*int32)(unsafe.Add(a, uint32(ap)))
	j = cn
	k = db
c:
	if k != g {
		co = j
		goto g
	}
	r = p
	ad = x
E:
	if uint32(r+1) < uint32(ad) {
		w = r
		x = ad
		goto r
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+4))
	m.StepsLeft = c - 1
	m.T0[dg].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	s = r
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	s = t
	goto d
l:
	cw = *(*int32)(unsafe.Add(a, uint32(b)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+124))
	m.StepsLeft = c - 1
	m.T0[cx].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cy {
		g = l
		e = h
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if ah&20 == 4 {
		goto F
	}
	ai = -12
G:
	aj = ai&ah | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(aj)
	cz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cz {
		g = l
		e = h
		goto a
	}
	u = aj
	goto m
F:
	ai = -10
	goto G
n:
	cA = *(*int32)(unsafe.Add(a, uint32(b)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+128))
	m.StepsLeft = c - 1
	m.T0[cB].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	cC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cC {
		g = l
		e = h
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	cD = ak | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cE {
		g = l
		e = h
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ak&1 == 0 {
		o = al
		goto o
	}
	v = al
	goto f
p:
	ao = -10
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(b)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	m.StepsLeft = c - 1
	m.T0[cM].(func(*base.Module, int32, int32))(m, b, n+12)
	a = m.M
	c = m.StepsLeft
	goto t
u:
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(cN)
	ar = 24
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	d = base.I32_extend8_s(cO)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	cP = base.B2i32(base.I32_extend8_s(q) <= d)
	as = 127
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+101)))
	au = base.I32_extend8_s(at)
	if base.I32_extend8_s(q) <= d {
		goto I
	}
	y = q
J:
	av = base.B2i32(d < au) & base.B2i32(au < base.I32_extend8_s(y))
	if av != 0 {
		goto K
	}
	aw = 0 - (cP | base.B2i32(q == as))
L:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+102)))
	ay = base.I32_extend8_s(ax)
	if av != 0 {
		goto M
	}
	z = y
N:
	az = base.B2i32(d < ay) & base.B2i32(ay < base.I32_extend8_s(z))
	if az != 0 {
		goto O
	}
	aA = aw
P:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+103)))
	aC = base.I32_extend8_s(aB)
	if az != 0 {
		goto Q
	}
	A = z
R:
	aD = base.B2i32(d < aC) & base.B2i32(aC < base.I32_extend8_s(A))
	if aD != 0 {
		goto S
	}
	aE = aA
T:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	aG = base.I32_extend8_s(aF)
	if aD != 0 {
		goto U
	}
	B = A
V:
	aH = base.B2i32(d < aG) & base.B2i32(aG < base.I32_extend8_s(B))
	if aH != 0 {
		goto W
	}
	aI = aE
X:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	aK = base.I32_extend8_s(aJ)
	if aH != 0 {
		goto Y
	}
	C = B
Z:
	aL = base.B2i32(d < aK) & base.B2i32(aK < base.I32_extend8_s(C))
	if aL != 0 {
		goto aa
	}
	aM = aI
ab:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+106)))
	aO = base.I32_extend8_s(aN)
	if aL != 0 {
		goto ac
	}
	D = C
ad:
	aP = base.B2i32(d < aO) & base.B2i32(aO < base.I32_extend8_s(D))
	if aP != 0 {
		goto ae
	}
	aQ = aM
af:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	aS = base.I32_extend8_s(aR)
	if aP != 0 {
		goto ag
	}
	E = D
ah:
	aT = base.B2i32(d < aS) & base.B2i32(aS < base.I32_extend8_s(E))
	if aT != 0 {
		goto ai
	}
	aU = aQ
aj:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	aW = base.I32_extend8_s(aV)
	if aT != 0 {
		goto ak
	}
	F = E
al:
	aX = base.B2i32(d < aW) & base.B2i32(aW < base.I32_extend8_s(F))
	if aX != 0 {
		goto am
	}
	aY = aU
an:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+109)))
	a0 = base.I32_extend8_s(aZ)
	if aX != 0 {
		goto ao
	}
	G = F
ap:
	a1 = base.B2i32(d < a0) & base.B2i32(a0 < base.I32_extend8_s(G))
	if a1 != 0 {
		goto aq
	}
	a2 = aY
ar:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+110)))
	a4 = base.I32_extend8_s(a3)
	if a1 != 0 {
		goto as
	}
	H = G
at:
	a5 = base.B2i32(d < a4) & base.B2i32(a4 < base.I32_extend8_s(H))
	if a5 != 0 {
		goto au
	}
	a6 = a2
av:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+111)))
	a8 = base.I32_extend8_s(a7)
	if a5 != 0 {
		goto aw
	}
	I = H
ax:
	a9 = base.B2i32(d < a8) & base.B2i32(a8 < base.I32_extend8_s(I))
	if a9 != 0 {
		goto ay
	}
	ba = a6
az:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	bc = base.I32_extend8_s(bb)
	if a9 != 0 {
		goto aA
	}
	J = I
aB:
	bd = base.B2i32(d < bc) & base.B2i32(bc < base.I32_extend8_s(J))
	if bd != 0 {
		goto aC
	}
	be = ba
aD:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	bg = base.I32_extend8_s(bf)
	if bd != 0 {
		goto aE
	}
	K = J
aF:
	bh = base.B2i32(d < bg) & base.B2i32(bg < base.I32_extend8_s(K))
	if bh != 0 {
		goto aG
	}
	bi = be
aH:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	bk = base.I32_extend8_s(bj)
	if bh != 0 {
		goto aI
	}
	L = K
aJ:
	bl = base.B2i32(d < bk) & base.B2i32(bk < base.I32_extend8_s(L))
	if bl != 0 {
		goto aK
	}
	bm = bi
aL:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	bo = base.I32_extend8_s(bn)
	if bl != 0 {
		goto aM
	}
	N = L
aN:
	bp = base.B2i32(d < bo) & base.B2i32(bo < base.I32_extend8_s(N))
	if bp != 0 {
		goto aO
	}
	bq = bm
aP:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	bs = base.I32_extend8_s(br)
	if bp != 0 {
		goto aQ
	}
	O = N
aR:
	bt = base.B2i32(d < bs) & base.B2i32(bs < base.I32_extend8_s(O))
	if bt != 0 {
		goto aS
	}
	bu = bq
aT:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+117)))
	bw = base.I32_extend8_s(bv)
	if bt != 0 {
		goto aU
	}
	P = O
aV:
	bx = base.B2i32(d < bw) & base.B2i32(bw < base.I32_extend8_s(P))
	if bx != 0 {
		goto aW
	}
	by = bu
aX:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+118)))
	bA = base.I32_extend8_s(bz)
	if bx != 0 {
		goto aY
	}
	Q = P
aZ:
	bB = base.B2i32(d < bA) & base.B2i32(bA < base.I32_extend8_s(Q))
	if bB != 0 {
		goto a0
	}
	bC = by
a1:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+119)))
	bE = base.I32_extend8_s(bD)
	if bB != 0 {
		goto a2
	}
	R = Q
a3:
	bF = base.B2i32(d < bE) & base.B2i32(bE < base.I32_extend8_s(R))
	if bF != 0 {
		goto a4
	}
	bG = bC
a5:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	bI = base.I32_extend8_s(bH)
	if bF != 0 {
		goto a6
	}
	S = R
a7:
	bJ = base.B2i32(d < bI) & base.B2i32(bI < base.I32_extend8_s(S))
	if bJ != 0 {
		goto a8
	}
	bK = bG
a9:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	bM = base.I32_extend8_s(bL)
	if bJ != 0 {
		goto ba
	}
	T = S
bb:
	bN = base.B2i32(d < bM) & base.B2i32(bM < base.I32_extend8_s(T))
	if bN != 0 {
		goto bc
	}
	bO = bK
bd:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+122)))
	bQ = base.I32_extend8_s(bP)
	if bN != 0 {
		goto be
	}
	U = T
bf:
	bR = base.B2i32(d < bQ) & base.B2i32(bQ < base.I32_extend8_s(U))
	if bR != 0 {
		goto bg
	}
	V = bO
bh:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+123)))
	bS = base.I32_extend8_s(cQ)
	if bR != 0 {
		goto bi
	}
	bT = U
bj:
	if bS < base.I32_extend8_s(bT) {
		goto bk
	}
	bU = V
bl:
	if d < bS {
		goto bm
	}
	W = V
bn:
	if 0 <= W {
		goto bo
	}
bp:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	cS = cR + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(cS)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	X = cT
	goto v
I:
	y = as
	goto J
K:
	aw = 1
	goto L
M:
	z = at
	goto N
O:
	aA = 2
	goto P
Q:
	A = ax
	goto R
S:
	aE = 3
	goto T
U:
	B = aB
	goto V
W:
	aI = 4
	goto X
Y:
	C = aF
	goto Z
aa:
	aM = 5
	goto ab
ac:
	D = aJ
	goto ad
ae:
	aQ = 6
	goto af
ag:
	E = aN
	goto ah
ai:
	aU = 7
	goto aj
ak:
	F = aR
	goto al
am:
	aY = 8
	goto an
ao:
	G = aV
	goto ap
aq:
	a2 = 9
	goto ar
as:
	H = aZ
	goto at
au:
	a6 = 10
	goto av
aw:
	I = a3
	goto ax
ay:
	ba = 11
	goto az
aA:
	J = a7
	goto aB
aC:
	be = 12
	goto aD
aE:
	K = bb
	goto aF
aG:
	bi = 13
	goto aH
aI:
	L = bf
	goto aJ
aK:
	bm = 14
	goto aL
aM:
	N = bj
	goto aN
aO:
	bq = 15
	goto aP
aQ:
	O = bn
	goto aR
aS:
	bu = 16
	goto aT
aU:
	P = br
	goto aV
aW:
	by = 17
	goto aX
aY:
	Q = bv
	goto aZ
a0:
	bC = 18
	goto a1
a2:
	R = bz
	goto a3
a4:
	bG = 19
	goto a5
a6:
	S = bD
	goto a7
a8:
	bK = 20
	goto a9
ba:
	T = bH
	goto bb
bc:
	bO = 21
	goto bd
be:
	U = bL
	goto bf
bg:
	V = 22
	goto bh
bi:
	bT = bP
	goto bj
bk:
	bU = 23
	goto bl
bm:
	W = bU
	goto bn
bo:
	bV = 1
	bW = d + bV
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(bW)
	*(*uint8)(unsafe.Add(a, uint32(W+(b+100)))) = uint8(bW)
	bX = ar - bV
	if bX != 0 {
		ar = bX
		goto H
	}
	goto bp
g:
	if 0 < co {
		goto h
	}
	if base.F64_gt(e, float64(1.838821689216e+17)) != 0 {
		goto bq
	}
	if base.F64_lt(e, float64(-1.84303902528e+17)) != 0 {
		goto br
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(e)&9223372036854775807) {
		goto e
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	ac = dc
	ae = e
i:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ae
	dd = ac&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(dd)
	base.MemoryFill(m, ap, int32(0), int32(120))
	de = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(de)
h:
	r = w
	ad = p
	goto E
w:
	b3 = -10
	goto x
y:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+128))
	m.StepsLeft = c - 1
	m.T0[c1].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b6 < b7 {
		f = b7
		i = b6
		goto b
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	c3 = c2 | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(c3)
	b8 = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b8 < Z {
		f = Z
		i = b8
		goto b
	}
	b9 = Z
	goto z
A:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+124))
	m.StepsLeft = c - 1
	m.T0[c6].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	cc = 0
	cd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cc < cd {
		j = cd
		k = cc
		goto c
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if ce&20 == 4 {
		goto bs
	}
	cf = -12
bt:
	cg = cf&ce | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(cg)
	ch = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ch < aa {
		j = aa
		k = ch
		goto c
	}
	ci = aa
	cj = cg
	goto B
bs:
	cf = -10
	goto bt
C:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+128))
	m.StepsLeft = c - 1
	m.T0[c8].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	ck = 0
	cl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ck < cl {
		j = cl
		k = ck
		goto c
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	da = c9 | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(da)
	cm = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cm < ab {
		j = ab
		k = cm
		goto c
	}
	cn = ab
	goto D
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto h
bq:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if cp&16 == 0 {
		goto e
	}
	ac = cp
	ae = float64(1.838821689216e+17)
	goto i
br:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if cq&16 == 0 {
		goto e
	}
	ac = cq
	ae = float64(-1.84303902528e+17)
	goto i
}
func Fn9397(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bU, af, l, ag, bV, ah, bW, u, ai, aj, bX, ak, al, am, bY int32
	var an, K, L, bZ, k, ao, c, p, ap, b0, aq, b1, v, ar, as, b2 int32
	var at, au, av, b3, aw, N, O, b4, w, ax, b5, ay, b6, x, az, aA int32
	var b7, aB, aC, aD, b8, aE, P, Q, aF, b9, aG, ca, y, aH, aI, cb int32
	var aJ, aK, aL, cc, aM, R, S, cd, T, U, aN, g, ce, aO, D, cf int32
	var i, cg, ch, aP, E, ci, j, cj, ck, cl, aQ, cm, cn, aR, co, cp int32
	var n, cq, cr, cs, ct, cu, cv, cw, aS, cx, cy, aT, cz, cA, o, cB int32
	var cC, cD, cE, cF, cG, aU, aV, aW, d, e, f, V, aX, F, cH, cI int32
	var cJ, aY, cK, W, cL, cM, aZ, cN, X, a0, a1, a2, a3 int32
	var a4, a5, a6, cO, cP, Y, a7, a8, q, G, a9, ba, bb, bc, bd, be int64
	var bf, bg, z, Z, bh, bi, bj, cQ, cR, aa, bk, bl, r, H, bm, bn int64
	var bo, bp, bq, br, bs, bt, A, bu, bv, bw, cS, cT, ab, bx, by, s int64
	var I, bz, bA, bB, bC, bD, bE, bF, bG, B, bH, bI, bJ, cU, cV, ac int64
	var bK, bL, t, J, bM, bN, bO, bP, bQ, bR, bS, bT, C, ad, ae int64
	h = 0
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < bU {
		goto b
	}
	af = l1 - 347997
	l = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(base.F64_mul(base.F64_convert_i32_s(af), float64(25920)), float64(765433))), float64(19)), float64(234)), float64(235))), float64(1)))
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = 5345
	*(*int32)(unsafe.Add(a, _consts[79])) = 1363
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ag < bV {
		K = ag
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, _consts[80]))
	if ah != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 5111
	m.StepsLeft = b - 1
	u = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
z:
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = ak
	L = ak
l:
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bZ {
		goto b
	}
	k = l
	ao = L
	Z = base.I64_extend_i32_s(l)*12 + 17
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = af - ao
	if c <= 0 {
		goto B
	}
	w = k + 1
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = 5345
	*(*int32)(unsafe.Add(a, _consts[79])) = 1363
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ax < b5 {
		P = ax
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, _consts[80]))
	if ay != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 5111
	m.StepsLeft = b - 1
	x = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
E:
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = aB
	Q = aB
m:
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = 5345
	*(*int32)(unsafe.Add(a, _consts[79])) = 1363
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aF < b9 {
		R = aF
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, _consts[80]))
	if aG != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 5111
	m.StepsLeft = b - 1
	y = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
H:
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = aJ
	S = aJ
n:
	cd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cd {
		goto b
	}
	T = Q - S
	if 380 < T {
		goto I
	}
	U = T
J:
	if U == 355 {
		goto K
	}
	aN = 1
L:
	if U != 353 {
		goto M
	}
	g = 0
N:
	ad = base.I64_rem_s(Z, int64(19))
	if ad < 0 {
		goto O
	}
	ae = 12
P:
	ce = base.B2i32(ad < ae)
	if ce == 0 {
		goto Q
	}
	aP = 1
	E = g << (uint(aP) % 32)
	ci = int32(*(*int16)(unsafe.Add(a, uint32(E)+uint32(_consts[82]))))
	if c <= ci {
		goto c
	}
	j = 25874800
	cj = int32(*(*int16)(unsafe.Add(a, uint32(E)+uint32(_consts[83]))))
	if c <= cj {
		d = aP
		e = j
		f = h
		goto a
	}
	ck = int32(*(*int16)(unsafe.Add(a, uint32(E)+uint32(_consts[84]))))
	if c <= ck {
		goto R
	}
	cl = int32(*(*int16)(unsafe.Add(a, uint32(E)+uint32(_consts[85]))))
	if c <= cl {
		goto S
	}
	aQ = g << 1
	cm = int32(*(*int16)(unsafe.Add(a, uint32(aQ)+uint32(_consts[86]))))
	if c <= cm {
		goto T
	}
	cn = int32(*(*int16)(unsafe.Add(a, uint32(aQ)+uint32(_consts[87]))))
	if c <= cn {
		goto U
	}
	aR = g << 1
	co = int32(*(*int16)(unsafe.Add(a, uint32(aR)+uint32(_consts[88]))))
	if c <= co {
		goto V
	}
	cp = int32(*(*int16)(unsafe.Add(a, uint32(aR)+uint32(_consts[89]))))
	if c <= cp {
		aW = j
		goto o
	}
	n = 1
	cq = int32(*(*int16)(unsafe.Add(a, uint32(g<<(uint(n)%32))+uint32(_consts[90]))))
	if c <= cq {
		goto W
	}
	cr = int32(*(*int16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[91]))))
	if c <= cr {
		goto X
	}
	cs = int32(*(*int16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[92]))))
	if c <= cs {
		goto Y
	}
	ct = int32(*(*int16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[93]))))
	if c <= ct {
		goto Z
	}
	cu = int32(*(*int16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[94]))))
	if c <= cu {
		goto aa
	}
	cv = int32(*(*int16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[95]))))
	if c <= cv {
		aU = j
		aV = n
		goto p
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	L = K
	goto l
q:
	m.StepsLeft = b - 1
	am = Fn8593(m, al, l)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bY <= 0 {
		goto ab
	}
ac:
	K = 0
	goto d
x:
	bW = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	al = bW
	goto q
y:
	*(*int32)(unsafe.Add(a, uint32(u))) = 25866080
	ai = 0
	m.StepsLeft = b - 1
	aj = Fn8588(m, 5112, 4746, ai, 3, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[80])) = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aj
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bX <= ai {
		al = aj
		goto q
	}
	m.StepsLeft = b - 1
	Fn9166(m, u)
	a = m.M
	b = m.StepsLeft
	goto z
ab:
	if am != 0 {
		K = am
		goto d
	}
	a4 = base.I64_extend_i32_s(l)
	a5 = a4 * 235
	a6 = 19
	cO = base.I64_div_u_s(a5-234, a6)
	cP = base.I64_div_u_s(233-a5, a6)
	if 0 < l {
		goto ad
	}
	Y = cP ^ -1
ae:
	a7 = Y*13753 + 12084
	a8 = base.I64_div_s(a7, int64(25920))
	q = a8 + Y*29
	G = base.I64_rem_s(q, int64(7))
	if base.B2i32(6 < uint64(G))|base.B2i32(int64(1)<<(uint(G)%64)&84 == 0) == 0 {
		goto af
	}
	a9 = a7 - a8*25920
	if base.B2i32(G != 1)|base.B2i32(a9 < 16405) == 0 {
		goto ag
	}
	if base.B2i32(G != 0)|base.B2i32(a9 < 23270) != 0 {
		z = q
		goto g
	}
	be = 12
	bf = base.I64_rem_s(base.I64_extend_i32_s(l-1)*be+17, int64(19))
	if bf < 0 {
		goto ah
	}
	bg = be
ai:
	z = q + base.I64_extend_i32_u(base.B2i32(bg <= bf))
g:
	if uint64(z+2147483648) <= 4294967295 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto ac
ad:
	Y = cO
	goto ae
af:
	z = q + 1
	goto g
ag:
	ba = 12
	bb = base.I64_rem_s(a4*ba+17, int64(19))
	if bb < 0 {
		goto ak
	}
	bc = ba
al:
	if bb < bc {
		goto am
	}
	bd = q
an:
	z = bd
	goto g
ak:
	bc = -7
	goto al
am:
	bd = q + 2
	goto an
ah:
	bg = -7
	goto ai
aj:
	an = base.I32_wrap_i64(z)
	m.StepsLeft = b - 1
	Fn9164(m, 25956752, l, an, l2)
	a = m.M
	b = m.StepsLeft
	L = an
	goto l
B:
	p = k - 1
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = 5345
	*(*int32)(unsafe.Add(a, _consts[79])) = 1363
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ap < b0 {
		N = ap
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, _consts[80]))
	if aq != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 5111
	m.StepsLeft = b - 1
	v = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
aq:
	at = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = at
	O = at
r:
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b4 <= 0 {
		k = p
		ao = O
		Z = Z - 12
		goto A
	}
	goto b
h:
	O = N
	goto r
s:
	m.StepsLeft = b - 1
	av = Fn8593(m, au, p)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b3 <= 0 {
		goto ar
	}
as:
	N = 0
	goto h
ao:
	b1 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	au = b1
	goto s
ap:
	*(*int32)(unsafe.Add(a, uint32(v))) = 25866080
	ar = 0
	m.StepsLeft = b - 1
	as = Fn8588(m, 5112, 4746, ar, 3, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[80])) = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = as
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b2 <= ar {
		au = as
		goto s
	}
	m.StepsLeft = b - 1
	Fn9166(m, v)
	a = m.M
	b = m.StepsLeft
	goto aq
ar:
	if av != 0 {
		N = av
		goto h
	}
	bh = base.I64_extend_i32_s(p)
	bi = bh * 235
	bj = 19
	cQ = base.I64_div_u_s(bi-234, bj)
	cR = base.I64_div_u_s(233-bi, bj)
	if 0 < p {
		goto at
	}
	aa = cR ^ -1
au:
	bk = aa*13753 + 12084
	bl = base.I64_div_s(bk, int64(25920))
	r = bl + aa*29
	H = base.I64_rem_s(r, int64(7))
	if base.B2i32(6 < uint64(H))|base.B2i32(int64(1)<<(uint(H)%64)&84 == 0) == 0 {
		goto av
	}
	bm = bk - bl*25920
	if base.B2i32(H != 1)|base.B2i32(bm < 16405) == 0 {
		goto aw
	}
	if base.B2i32(H != 0)|base.B2i32(bm < 23270) != 0 {
		A = r
		goto i
	}
	br = 12
	bs = base.I64_rem_s(base.I64_extend_i32_s(p-1)*br+17, int64(19))
	if bs < 0 {
		goto ax
	}
	bt = br
ay:
	A = r + base.I64_extend_i32_u(base.B2i32(bt <= bs))
i:
	if uint64(A+2147483648) <= 4294967295 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto as
at:
	aa = cQ
	goto au
av:
	A = r + 1
	goto i
aw:
	bn = 12
	bo = base.I64_rem_s(bh*bn+17, int64(19))
	if bo < 0 {
		goto aA
	}
	bp = bn
aB:
	if bo < bp {
		goto aC
	}
	bq = r
aD:
	A = bq
	goto i
aA:
	bp = -7
	goto aB
aC:
	bq = r + 2
	goto aD
ax:
	bt = -7
	goto ay
az:
	aw = base.I32_wrap_i64(A)
	m.StepsLeft = b - 1
	Fn9164(m, 25956752, p, aw, l2)
	a = m.M
	b = m.StepsLeft
	O = aw
	goto r
e:
	Q = P
	goto m
t:
	m.StepsLeft = b - 1
	aD = Fn8593(m, aC, w)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b8 <= 0 {
		goto aE
	}
aF:
	P = 0
	goto e
C:
	b6 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	aC = b6
	goto t
D:
	*(*int32)(unsafe.Add(a, uint32(x))) = 25866080
	az = 0
	m.StepsLeft = b - 1
	aA = Fn8588(m, 5112, 4746, az, 3, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[80])) = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aA
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b7 <= az {
		aC = aA
		goto t
	}
	m.StepsLeft = b - 1
	Fn9166(m, x)
	a = m.M
	b = m.StepsLeft
	goto E
aE:
	if aD != 0 {
		P = aD
		goto e
	}
	bu = base.I64_extend_i32_s(w)
	bv = bu * 235
	bw = 19
	cS = base.I64_div_u_s(bv-234, bw)
	cT = base.I64_div_u_s(233-bv, bw)
	if 0 < w {
		goto aG
	}
	ab = cT ^ -1
aH:
	bx = ab*13753 + 12084
	by = base.I64_div_s(bx, int64(25920))
	s = by + ab*29
	I = base.I64_rem_s(s, int64(7))
	if base.B2i32(6 < uint64(I))|base.B2i32(int64(1)<<(uint(I)%64)&84 == 0) == 0 {
		goto aI
	}
	bz = bx - by*25920
	if base.B2i32(I != 1)|base.B2i32(bz < 16405) == 0 {
		goto aJ
	}
	if base.B2i32(I != 0)|base.B2i32(bz < 23270) != 0 {
		B = s
		goto j
	}
	bE = 12
	bF = base.I64_rem_s(base.I64_extend_i32_s(w-1)*bE+17, int64(19))
	if bF < 0 {
		goto aK
	}
	bG = bE
aL:
	B = s + base.I64_extend_i32_u(base.B2i32(bG <= bF))
j:
	if uint64(B+2147483648) <= 4294967295 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto aF
aG:
	ab = cS
	goto aH
aI:
	B = s + 1
	goto j
aJ:
	bA = 12
	bB = base.I64_rem_s(bu*bA+17, int64(19))
	if bB < 0 {
		goto aN
	}
	bC = bA
aO:
	if bB < bC {
		goto aP
	}
	bD = s
aQ:
	B = bD
	goto j
aN:
	bC = -7
	goto aO
aP:
	bD = s + 2
	goto aQ
aK:
	bG = -7
	goto aL
aM:
	aE = base.I32_wrap_i64(B)
	m.StepsLeft = b - 1
	Fn9164(m, 25956752, w, aE, l2)
	a = m.M
	b = m.StepsLeft
	Q = aE
	goto m
f:
	S = R
	goto n
u:
	m.StepsLeft = b - 1
	aL = Fn8593(m, aK, k)
	a = m.M
	b = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cc <= 0 {
		goto aR
	}
aS:
	R = 0
	goto f
F:
	ca = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aK = ca
	goto u
G:
	*(*int32)(unsafe.Add(a, uint32(y))) = 25866080
	aH = 0
	m.StepsLeft = b - 1
	aI = Fn8588(m, 5112, 4746, aH, 3, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[80])) = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aI
	cb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cb <= aH {
		aK = aI
		goto u
	}
	m.StepsLeft = b - 1
	Fn9166(m, y)
	a = m.M
	b = m.StepsLeft
	goto H
aR:
	if aL != 0 {
		R = aL
		goto f
	}
	bH = base.I64_extend_i32_s(k)
	bI = bH * 235
	bJ = 19
	cU = base.I64_div_u_s(bI-234, bJ)
	cV = base.I64_div_u_s(233-bI, bJ)
	if 0 < k {
		goto aT
	}
	ac = cV ^ -1
aU:
	bK = ac*13753 + 12084
	bL = base.I64_div_s(bK, int64(25920))
	t = bL + ac*29
	J = base.I64_rem_s(t, int64(7))
	if base.B2i32(6 < uint64(J))|base.B2i32(int64(1)<<(uint(J)%64)&84 == 0) == 0 {
		goto aV
	}
	bM = bK - bL*25920
	if base.B2i32(J != 1)|base.B2i32(bM < 16405) == 0 {
		goto aW
	}
	if base.B2i32(J != 0)|base.B2i32(bM < 23270) != 0 {
		C = t
		goto k
	}
	bR = 12
	bS = base.I64_rem_s(base.I64_extend_i32_s(k-1)*bR+17, int64(19))
	if bS < 0 {
		goto aX
	}
	bT = bR
aY:
	C = t + base.I64_extend_i32_u(base.B2i32(bT <= bS))
k:
	if uint64(C+2147483648) <= 4294967295 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto aS
aT:
	ac = cU
	goto aU
aV:
	C = t + 1
	goto k
aW:
	bN = 12
	bO = base.I64_rem_s(bH*bN+17, int64(19))
	if bO < 0 {
		goto a0
	}
	bP = bN
a1:
	if bO < bP {
		goto a2
	}
	bQ = t
a3:
	C = bQ
	goto k
a0:
	bP = -7
	goto a1
a2:
	bQ = t + 2
	goto a3
aX:
	bT = -7
	goto aY
aZ:
	aM = base.I32_wrap_i64(C)
	m.StepsLeft = b - 1
	Fn9164(m, 25956752, k, aM, l2)
	a = m.M
	b = m.StepsLeft
	S = aM
	goto n
I:
	U = T - 30
	goto J
K:
	aN = 2
	goto L
M:
	g = aN
	goto N
a:
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(V)
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX
	F = d - V
	cH = int32(*(*int16)(unsafe.Add(a, uint32(e+F*6+g<<(uint(V)%32)))))
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+152))
	m.StepsLeft = b - 1
	aY = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, l0, 19, aX)
	a = m.M
	b = m.StepsLeft
	if aY <= k {
		W = k
		goto v
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if cK&16 != 0 {
		W = aY
		goto v
	}
	goto c
o:
	d = 7
	e = aW
	f = 1
	goto a
p:
	d = 13
	e = aU
	f = aV
	goto a
a4:
	cw = int32(*(*int16)(unsafe.Add(a, uint32(D)+uint32(_consts[96]))))
	if c <= cw {
		goto a5
	}
	aS = g << 1
	cx = int32(*(*int16)(unsafe.Add(a, uint32(aS)+uint32(_consts[97]))))
	if c <= cx {
		goto a6
	}
	cy = int32(*(*int16)(unsafe.Add(a, uint32(aS)+uint32(_consts[98]))))
	if c <= cy {
		goto a7
	}
	aT = g << 1
	cz = int32(*(*int16)(unsafe.Add(a, uint32(aT)+uint32(_consts[99]))))
	if c <= cz {
		goto a8
	}
	cA = int32(*(*int16)(unsafe.Add(a, uint32(aT)+uint32(_consts[100]))))
	if c <= cA {
		aW = i
		goto o
	}
	o = 1
	cB = int32(*(*int16)(unsafe.Add(a, uint32(g<<(uint(o)%32))+uint32(_consts[101]))))
	if c <= cB {
		goto a9
	}
	cC = int32(*(*int16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[102]))))
	if c <= cC {
		goto ba
	}
	cD = int32(*(*int16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[103]))))
	if c <= cD {
		goto bb
	}
	cE = int32(*(*int16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[104]))))
	if c <= cE {
		goto bc
	}
	cF = int32(*(*int16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[105]))))
	if c <= cF {
		goto bd
	}
	cG = int32(*(*int16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[106]))))
	if cG < c {
		goto c
	}
	aU = i
	aV = o
	goto p
O:
	ae = -7
	goto P
Q:
	aO = 1
	D = g << (uint(aO) % 32)
	cf = int32(*(*int16)(unsafe.Add(a, uint32(D)+uint32(_consts[107]))))
	if c <= cf {
		goto c
	}
	i = 25874704
	cg = int32(*(*int16)(unsafe.Add(a, uint32(D)+uint32(_consts[108]))))
	if c <= cg {
		d = aO
		e = i
		f = h
		goto a
	}
	ch = int32(*(*int16)(unsafe.Add(a, uint32(D)+uint32(_consts[109]))))
	if ch < c {
		goto a4
	}
	d = 2
	e = i
	f = h
	goto a
R:
	d = 2
	e = j
	f = h
	goto a
S:
	d = 3
	e = j
	f = h
	goto a
T:
	d = 4
	e = j
	f = h
	goto a
U:
	d = 5
	e = j
	f = h
	goto a
V:
	d = 6
	e = j
	f = h
	goto a
W:
	d = 8
	e = j
	f = n
	goto a
X:
	d = 9
	e = j
	f = n
	goto a
Y:
	d = 10
	e = j
	f = n
	goto a
Z:
	d = 11
	e = j
	f = n
	goto a
aa:
	d = 12
	e = j
	f = n
	goto a
a5:
	d = 3
	e = i
	f = h
	goto a
a6:
	d = 4
	e = i
	f = h
	goto a
a7:
	d = 5
	e = i
	f = h
	goto a
a8:
	d = 6
	e = i
	f = h
	goto a
a9:
	d = 8
	e = i
	f = o
	goto a
ba:
	d = 9
	e = i
	f = o
	goto a
bb:
	d = 10
	e = i
	f = o
	goto a
bc:
	d = 11
	e = i
	f = o
	goto a
bd:
	d = 12
	e = i
	f = o
	goto a
v:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+152))
	m.StepsLeft = b - 1
	aZ = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, l0, 19, 3)
	a = m.M
	b = m.StepsLeft
	if W <= aZ {
		X = W
		goto w
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if cN&16 != 0 {
		X = aZ
		goto w
	}
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = X
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(a0)
	a1 = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+101)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c - cH
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	if f != 0 {
		goto be
	}
	a2 = F
bf:
	if ad < ae {
		goto bg
	}
	a3 = F
bh:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = a3
	goto b
be:
	a2 = d - 2
	goto bf
bg:
	a3 = a2
	goto bh
}
func Fn10080(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ao, b, ap, q, aq, ar, C, as, D, at, E, au, av, F, aw, e int32
	var ax, ay, G, az, H, I, r, aA, J, K, L, s, i, N, t, u int32
	var O, P, v, w, x, aB, aC, aD, aE, aF, Q, R, aG, j, aH, f int32
	var aI, aJ, S, aK, T, U, aL, V, W, X, h, Y, Z, y, aM, aN int32
	var aO, aP, aQ, aR, aS, aa, n, g, ab, ac, k, aT, o, z, aU, ad int32
	var aV, ae, aW, aX, aY, aZ, af, a0, p, A, a1, a2, ag, a3, a4, a5 int32
	var ah, a6, a7, a8, d, a9, ba, ai, aj, bb, ak, bc, al, am int32
	var l, an, B int64
	_, _, _, _ = az, aH, a8, a9
	ao = m.G0
	b = ao - 432
	m.G0 = b
	ap = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ap {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if q == 0 {
		goto m
	}
	if l3|base.B2i32(4294967294 < uint64(l1+2147483647)) != 0 {
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[110]))))
	if av&1 == 0 {
		goto e
	}
	F = base.I32_wrap_i64(l1)
	aw = m.G0
	e = aw - 48
	m.G0 = e
	if base.I32_wrap_i64(int64(uint64(l1)>>63)) != 0 {
		goto n
	}
	H = F
o:
	I = e + 42
	r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aA = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[111]))))
	if aA <= 0 {
		j = I
		goto f
	}
	J = 1
	K = int32(*(*int8)(unsafe.Add(a, uint32(r)+uint32(_consts[112]))))
	if K <= J {
		goto p
	}
	L = K
q:
	s = H
	i = I
	N = r
	t = 0
	u = 0
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if base.B2i32(s == 0)&base.B2i32(uint32(L&255) <= uint32(u&255)) != 0 {
		j = i
		goto f
	}
	if t&255 != 3 {
		v = i
		w = t + 1
		goto g
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N)+uint32(_consts[113]))))
	if O == 0 {
		v = i
		w = 4
		goto g
	}
	P = i - 2
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(O)
	v = P
	w = 1
g:
	m.StepsLeft = c - 1
	Fn1000(m, e+8, s)
	a = m.M
	c = m.StepsLeft
	x = v - 2
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+uint32(_consts[114]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	aE = aC + aD
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = base.I32_extend8_s(u + 1)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(R)+uint32(_consts[111]))))
	if Q < aG {
		s = aF
		i = x
		N = R
		t = w
		u = Q
		goto r
	}
	j = x
f:
	m.StepsLeft = c - 1
	aH = Fn8749(m, l2, j, 0, 13-(j-(e+16))>>1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	m.G0 = e + 48
b:
	m.G0 = b + 432
	m.StepsLeft = c
	return l2
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if aq&4 == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	C = ar - 4
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	D = as - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	E = at - 4
	if E == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, E)
	a = m.M
	c = m.StepsLeft
c:
	au = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(au)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
	goto b
e:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 20
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(f)
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+300)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25887292
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+352)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = 8637602
	aI = 17
	*(*uint8)(unsafe.Add(a, uint32(b)+370)) = uint8(aI)
	*(*uint16)(unsafe.Add(a, uint32(b)+368)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 25879776
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+312)) = uint16(f)
	if 9223372036854775809 <= uint64(l1) {
		goto s
	}
	if l1 == 0 {
		T = q
		goto t
	}
	an = l1
u:
	S = b + 296
	m.StepsLeft = c - 1
	Fn9518(m, S, an)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9517(m, S)
	a = m.M
	c = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T = aK
t:
	m.StepsLeft = c - 1
	Fn9548(m, T+752, b+8, l4)
	a = m.M
	c = m.StepsLeft
	if l3 == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < U {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	V = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 25872948
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = W
	if V < W {
		goto v
	}
	X = V >> 5
w:
	m.StepsLeft = c - 1
	h = Fn1061(m, 20)
	a = m.M
	c = m.StepsLeft
	if h == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 25857492
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Y
	m.StepsLeft = c - 1
	Z = Fn1061(m, 32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Z
	if Z == Y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 8
h:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = h
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+424)) = uint8(y)
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = B
	m.StepsLeft = c - 1
	aM = Fn9495(m, b+8, b+400, y)
	a = m.M
	c = m.StepsLeft
	if aM == y {
		goto y
	}
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+408))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+376))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	m.StepsLeft = c - 1
	m.T0[aR].(func(*base.Module, int32, int32, int32, int32))(m, b+376, aN, aO, aP)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	aS = Fn9495(m, b+8, b+400, 0)
	a = m.M
	c = m.StepsLeft
	if aS != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 25872948
	aa = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if aa == 0 {
		goto a
	}
	n = aa
A:
	g = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if base.B2i32(g == ab)|base.B2i32(ab < ac) != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if k == 0 {
		goto B
	}
	if k&3 == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 1
D:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	m.StepsLeft = c - 1
	m.T0[aX].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 25837912
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if a5 != 0 {
		goto E
	}
	ah = b + 16
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a7 = *(*int32)(unsafe.Add(a, uint32(b+400)+4))
	m.StepsLeft = c - 1
	a8 = Fn8749(m, a7, a3<<1+ah, 0, a6)
	a = m.M
	c = m.StepsLeft
	d = b + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = 25887292
	m.StepsLeft = c - 1
	a9 = Fn9506(m, b+360)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = 25882208
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+344)))
	if ba == 1 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25879664
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+148)))
	if bb == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if ak == 25542640 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, ak)
	a = m.M
	c = m.StepsLeft
j:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bc != 1 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if al != 25542640 {
		goto I
	}
J:
	am = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if am == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, am)
	a = m.M
	c = m.StepsLeft
k:
	goto b
n:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+uint32(_consts[115]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(ay)
	G = 0
	m.StepsLeft = c - 1
	az = Fn8749(m, l2, e+16, G, 1)
	a = m.M
	c = m.StepsLeft
	H = G - F
	goto o
p:
	L = J
	goto q
s:
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(aJ)
	an = 0 - l1
	goto u
v:
	X = aL
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 7
	goto h
y:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 25872948
	n = l3
	goto A
d:
	A = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if A != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = p
	if p != 0 {
		goto M
	}
	ag = -1
N:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ag
	goto a
B:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	m.StepsLeft = c - 1
	m.T0[aZ].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
	af = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if af < a0 {
		goto a
	}
	p = af
	goto d
l:
	if g == 0 {
		goto a
	}
	goto D
i:
	if ac <= 0 {
		p = g
		goto d
	}
	goto l
O:
	o = aT + 12
	z = 2
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if z+1 < k {
		goto Q
	}
	ad = 0
R:
	aV = *(*int32)(unsafe.Add(a, uint32(o-4)))
	if aV < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 1
	goto l
C:
	if k < 3 {
		p = g
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	goto O
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = aU
	goto R
S:
	ae = z + 4
	if k <= ae {
		goto i
	}
	o = o + 16
	z = ae
	goto P
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	m.StepsLeft = c - 1
	m.T0[a2].(func(*base.Module, int32))(m, A)
	a = m.M
	c = m.StepsLeft
	goto L
M:
	ag = 0
	goto N
E:
	ah = a4
	goto F
G:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+336))
	if ai != 25542640 {
		goto T
	}
U:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+344)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = aj
	goto H
T:
	m.StepsLeft = c - 1
	Fn1062(m, ai)
	a = m.M
	c = m.StepsLeft
	goto U
I:
	m.StepsLeft = c - 1
	Fn1062(m, al)
	a = m.M
	c = m.StepsLeft
	goto J
}
func Fn10200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var am, b, an, ao, h, r, ap, i, aq, g, s, A, B, n, C, t int32
	var D, ar, E, F, G, H, I, as, at, J, K, au, u, o, j, p int32
	var av, aw, ax, L, q, N, ay, O, P, k, l, az, aA, Q, aB, R int32
	var aC, S, e, f, T, aD, aE, U, aF, V, aG, W, v, X, Y, Z int32
	var w, aa, ab, ac, aH, ad, aI, aJ, ae, aK, af, aL, ag, aM, aN, ah int32
	var aO, ai, aP, aj int32
	var x, y, ak int64
	var d, al, z float64
	_ = as
	am = m.G0
	b = am - 272
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if an == 0 {
		goto g
	}
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+212)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 25837860
	h = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if r < 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h < 0 {
		goto i
	}
	g = h >> 5
j:
	if r < g {
		goto k
	}
	s = g
l:
	A = 0
	if A <= g {
		goto m
	}
	B = A
n:
	n = g - s
	C = g
	t = B
o:
	D = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h&2 != 0 {
		goto p
	}
	E = ar
q:
	F = C - t
	if n < F {
		goto r
	}
	G = F
s:
	H = 0
	if H <= n {
		goto t
	}
	I = H
u:
	m.StepsLeft = c - 1
	as = Fn8759(m, b+208, D, D, E, t, I)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25872580
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	at = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(at)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	J = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 0 {
		goto v
	}
	u = J + 4
	o = K
	j = 0
	p = -1
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(o)+121)))
	if av == 0 {
		e = j
		f = p
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+122)))
	if aw == 0 {
		e = j
		f = p
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 25808856
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	ax = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(ax)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	L = 0
	m.StepsLeft = c - 1
	Fn10214(m, o, b+208, b+100, float64(1.7592186044416e+13), L, L, b)
	a = m.M
	c = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if j < q {
		goto x
	}
	k = j
	l = p
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
	m.StepsLeft = c - 1
	Fn9332(m, b)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if az&4 == 0 {
		e = k
		f = l
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Q = aA - 4
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aB - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		e = k
		f = l
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = aC - 4
	if S == 25542640 {
		e = k
		f = l
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, S)
	a = m.M
	c = m.StepsLeft
	e = k
	f = l
a:
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if T != 0 {
		u = u + 4
		o = T
		j = e
		p = f
		goto w
	}
	v = e
	X = f
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = Y + v
	if 0 < v {
		ac = -1
		goto A
	}
	Z = Y
	w = X
B:
	aa = 0
	if aa < w {
		goto C
	}
	ab = aa
D:
	ac = ab + Z
A:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ac
	m.StepsLeft = c - 1
	Fn9333(m, l2, b+112)
	a = m.M
	c = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if aH != 1 {
		goto e
	}
	d = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	ak = base.I64_reinterpret_f64(d)
	ad = 0
	al = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(base.F64_abs(d), al) != 0 {
		z = al
		goto f
	}
	if ak < 0 {
		z = base.F64_ceil(d)
		goto f
	}
	z = base.F64_floor(d)
f:
	if base.B2i32(9218868437227405312 < uint64(ak&9223372036854775807))|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == ad)|base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == ad)|base.F64_ne(z, d)) != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn9332(m, l2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 2
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(d))
e:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25872580
	m.StepsLeft = c - 1
	Fn9332(m, b+112)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 25837860
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if aI&4 == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ae = aJ - 4
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = aK - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ag = aL - 4
	if ag == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, ag)
	a = m.M
	c = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 25837860
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+212)))
	if aM&4 == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ah = aN - 4
	aO = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = aO - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+224))
	aj = aP - 4
	if aj == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, aj)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = b + 272
	m.StepsLeft = c
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	goto b
h:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h < 0 {
		goto E
	}
	i = h >> 5
F:
	n = i
	C = i
	t = i >> 31 & i
	goto o
E:
	i = ap
	goto F
i:
	g = aq
	goto j
k:
	s = r
	goto l
m:
	B = s
	goto n
p:
	E = l1 + 6
	goto q
r:
	G = n
	goto s
t:
	I = G
	goto u
v:
	au = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Z = au
	w = -1
	goto B
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
	m.StepsLeft = c - 1
	Fn9332(m, b)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if aD&4 == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	U = aE - 4
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aF - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = aG - 4
	if W == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
d:
	v = q
	X = N
	goto z
x:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m.StepsLeft = c - 1
	Fn9333(m, b+112, b)
	a = m.M
	c = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(b)+216))
	O = int32(*(*int16)(unsafe.Add(a, uint32(b)+212)))
	if O < 0 {
		goto H
	}
	P = O >> 5
I:
	if q == P {
		goto G
	}
	k = q
	l = N
	goto y
H:
	P = ay
	goto I
C:
	ab = w
	goto D
}
func Fn10477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, at, b, au, av, d, f, aw, ax, C, ay, D, az, E, o, F int32
	var aA, G, aB, s, H, I, J, aC, K, t, aD, aE, aF, L, N, O int32
	var u, P, p, h, Q, e, R, S, T, U, V, W, X, Y, v, w int32
	var aG, aH, aI, aJ, Z, q, x, aa, ab, ac, aK, aL, ad, ae, aM, r int32
	var af, aN, aO, ag, aP, aQ, aR, ah, ai, aS, aj, aT, ak, j, k, y int32
	var aU, aV, aW, z, aX, aY, aZ, a0, g, a1, a2, al, am, a3, an, a4 int32
	var ao, ap, A, a5, a6, a7, a8, a9, i, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi int32
	var n, aq, ar, B, bj, as int64
	_, _, _, _, _ = aJ, a0, a1, a7, bg
	l = 0
	at = m.G0
	b = at - 416
	m.G0 = b
	au = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l1 != au {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if av == 0 {
		goto d
	}
	d = b + 328
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+188)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b + 192
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 20
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(f)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+332)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25887292
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+384)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = 8637602
	aw = 17
	*(*uint8)(unsafe.Add(a, uint32(b)+402)) = uint8(aw)
	*(*uint16)(unsafe.Add(a, uint32(b)+400)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 25879776
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+344)) = uint16(f)
	aq = base.I64_extend_i32_s(l3)
	if l3 < f {
		goto h
	}
	if l3 == 0 {
		goto i
	}
	ar = aq
j:
	m.StepsLeft = c - 1
	Fn9518(m, d, ar)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9517(m, d)
	a = m.M
	c = m.StepsLeft
i:
	C = 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+344)))
	if ay&C != 0 {
		goto k
	}
	D = C
l:
	az = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if base.B2i32(l4 == az)&base.B2i32(uint32(l4) <= uint32(l5)) == 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l5 <= F {
		goto o
	}
	H = F + o - 1
	if H < l5 {
		goto c
	}
	I = 1
	J = H - l5 + I
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if aC == I {
		goto p
	}
	bj = *(*int64)(unsafe.Add(a, uint32(d)+48))
	as = -1
	N = o - J
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bj & (as<<(uint(base.I64_extend_i32_u(N<<2))%64) ^ as)
	O = N
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	m.StepsLeft = c - 1
	Fn9517(m, d)
	a = m.M
	c = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	u = b + 28
	P = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	p = b + 20
	h = b + 412
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < Q {
		j = Q
		k = l
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if S != 0 {
		goto s
	}
t:
	U = 27
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	j = U
	k = l
a:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u))) = 25887260
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y != 0 {
		goto u
	}
v:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+412))
	if 0 < aW {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25837912
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if z == 0 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	m.StepsLeft = c - 1
	a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, z, b+12, b+412)
	a = m.M
	c = m.StepsLeft
e:
	g = b + 40
	*(*int32)(unsafe.Add(a, uint32(g))) = 25887292
	m.StepsLeft = c - 1
	a1 = Fn9506(m, b+392)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+288)) = 25882208
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+344)))
	if a2 == 1 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25879664
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+148)))
	if a3 == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if an == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, an)
	a = m.M
	c = m.StepsLeft
f:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a4 != 1 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ao != 25542640 {
		goto z
	}
A:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if ap == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, ap)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = b + 416
	m.StepsLeft = c
	return
d:
	m.StepsLeft = c - 1
	A = Fn899(m, l1, 25896052, 25896512, 0)
	a = m.M
	c = m.StepsLeft
	if A != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25872676
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	m.StepsLeft = c - 1
	i = m.T0[a9].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	c = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+112))
	m.StepsLeft = c - 1
	m.T0[bb].(func(*base.Module, int32, int32))(m, i, l4)
	a = m.M
	c = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+108))
	m.StepsLeft = c - 1
	m.T0[bd].(func(*base.Module, int32, int32))(m, i, l5)
	a = m.M
	c = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+44))
	m.StepsLeft = c - 1
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l3, l2, b+40)
	a = m.M
	c = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	m.StepsLeft = c - 1
	m.T0[bi].(func(*base.Module, int32))(m, i)
	a = m.M
	c = m.StepsLeft
	goto b
h:
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(ax)
	ar = 0 - aq
	goto j
k:
	D = 2
	goto l
m:
	if uint32(l4) < uint32(l5) {
		goto C
	}
	E = l5
D:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = E
	goto n
C:
	E = l4
	goto D
o:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if aA == 1 {
		goto E
	}
F:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s
	B = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = B
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = B
	goto c
E:
	G = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if G != 25542640 {
		goto G
	}
H:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(aB)
	goto F
G:
	m.StepsLeft = c - 1
	Fn1062(m, G)
	a = m.M
	c = m.StepsLeft
	goto H
p:
	K = o
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	t = K - 1
	aD = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(t+aD))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = aF - J
	if L < t {
		K = t
		goto I
	}
	O = L
	goto q
r:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	j = R
	k = l
	goto a
J:
	V = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if V != 0 {
		goto K
	}
	W = 3
L:
	if V != 2 {
		goto M
	}
	X = 0
N:
	Y = *(*int32)(unsafe.Add(a, uint32(S+X<<2)+4))
	v = e + 4
	w = 0
	m.StepsLeft = c - 1
	aG = Fn9554(m, T, e+288, v, w, h)
	a = m.M
	c = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	m.StepsLeft = c - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, Y, v, w, aG, h)
	a = m.M
	c = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if w < Z {
		j = Z
		k = l
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+132))
	x = *(*int32)(unsafe.Add(a, uint32(e)+128))
	aa = 0
	if q|base.B2i32(x <= aa) == aa {
		goto O
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aL != 0 {
		goto P
	}
	ad = 40
Q:
	ae = q + x
	if 0 < ad-ae {
		goto R
	}
	m.StepsLeft = c - 1
	aM = Fn9499(m, v, q, 1, h)
	a = m.M
	c = m.StepsLeft
	r = aM
g:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < af {
		j = af
		k = l
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aO != 0 {
		goto S
	}
	ag = e + 8
T:
	aP = 0
	*(*uint16)(unsafe.Add(a, uint32(r<<1+ag))) = uint16(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+88))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aR != 0 {
		goto U
	}
	ah = e + 88
V:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+r))) = uint8(ai)
	aS = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = aS - 1
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if ai < aj {
		j = aj
		k = l
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	j = ak
	k = aT
	goto a
s:
	T = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if T != 0 {
		goto J
	}
	goto t
K:
	W = 2
	goto L
M:
	X = W
	goto N
O:
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = ab
	ac = x - ab
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = ac
	r = ac
	goto g
P:
	ad = aK
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = q + 1
	r = ae
	goto g
S:
	ag = aN
	goto T
U:
	ah = aQ
	goto V
u:
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	m.StepsLeft = c - 1
	m.T0[aV].(func(*base.Module, int32))(m, y)
	a = m.M
	c = m.StepsLeft
	goto v
w:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aX
	goto e
x:
	al = *(*int32)(unsafe.Add(a, uint32(g)+336))
	if al != 25542640 {
		goto W
	}
X:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+344)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(g)+336)) = am
	goto y
W:
	m.StepsLeft = c - 1
	Fn1062(m, al)
	a = m.M
	c = m.StepsLeft
	goto X
z:
	m.StepsLeft = c - 1
	Fn1062(m, ao)
	a = m.M
	c = m.StepsLeft
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25872676
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+44))
	m.StepsLeft = c - 1
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, l3, l2, b+40)
	a = m.M
	c = m.StepsLeft
	goto b
}
func Fn10519(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, d, c, g, ad, aV, aW, v, ae, w, aX, h, x, af, y, ag int32
	var aY, aZ, i, z, ah, A, ai, a0, n, aj, a1, a2, ak, a3, a4, a5 int32
	var al, a6, B, am, an, C, ao, a7, j, ap, D, aq, ar, E, as, a8 int32
	var a9, ba, o, bb, e, F, G, at, H, I, p, au, J, bc, bd, q int32
	var av, be, aw, K, ax, bf, bg, L, ay, az, N, bh, aA, bi, bj, O int32
	var bk, aB, P, aC, k, aD, bl, aE, bm, r, bn, f, Q, R, aF, S int32
	var T, s, aG, U, bo, bp, V, bq, br, W, aH, aI, aJ, X, aK, bs int32
	var bt, aL, Y, aM, aN, bu, Z, aO, bv, aP, aQ, aa, aR, t, ab, aS int32
	var aT, bw, u, bx int32
	var ac, l int64
	_, _, _ = aV, aW, a3
	aU = m.G0
	d = aU - 32
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn1061(m, 284)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto f
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(g)
	ad = 25543456
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(c))) = 25872636
	m.StepsLeft = b - 1
	aV = Fn8480(m, c+4, g, g)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ad
	m.StepsLeft = b - 1
	aW = Fn8480(m, c+40, g, g)
	a = m.M
	b = m.StepsLeft
	if c != l0 {
		goto l
	}
m:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(c))) = 25904796
	aj = 80
	m.StepsLeft = b - 1
	Fn8478(m, c+aj, l0+aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 25897936
	a1 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+124)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25837860
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = a2
	ak = 120
	m.StepsLeft = b - 1
	a3 = Fn8750(m, c+ak, l0+ak, n)
	a = m.M
	b = m.StepsLeft
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = ac
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(a4)
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+209)))
	*(*uint16)(unsafe.Add(a, uint32(c)+209)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	al = 112
	m.StepsLeft = b - 1
	a6 = Fn10296(m, c+al, l0+al, d+28)
	a = m.M
	b = m.StepsLeft
	if a6 == n {
		goto n
	}
o:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = C
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+220)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+212)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+236)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+244)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+276)) = 4294967296
	ao = 25905152
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ao
	*(*int64)(unsafe.Add(a, uint32(c)+260)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = ao
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+232)))
	*(*uint8)(unsafe.Add(a, uint32(c)+232)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	if j <= C {
		goto g
	}
	ap = 10
	if uint32(j) <= uint32(ap) {
		goto p
	}
	D = j
q:
	aq = D << 2
	if aq == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	ar = Fn1061(m, aq)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto a
	}
	E = ar
s:
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = E
	as = j << 2
	if as == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	base.MemoryCopy(m, E, a8, as)
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if a9 == 0 {
		goto t
	}
	ba = 4
	o = d + 16
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if bb <= 0 {
		goto u
	}
v:
	q = 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = q
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 0 < av {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 4771
	be = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	aw = *(*int32)(unsafe.Add(a, uint32(be)+24))
	if aw <= 0 {
		k = av
		goto b
	}
	K = -1
	ax = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	L = bg + K*12 + 8
	ay = K
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = ay + 1
	N = L + 12
	bh = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if bh < 0 {
		L = N
		ay = az
		goto x
	}
	aA = *(*int32)(unsafe.Add(a, uint32(N-4)))
	bi = *(*int32)(unsafe.Add(a, uint32(aA)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	m.StepsLeft = b - 1
	O = m.T0[bj].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+244))
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O
	m.StepsLeft = b - 1
	Fn8594(m, d+28, bk, d+12, d+8, 2, d+16)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aC = ax + 1
	if aw <= aC {
		k = P
		goto b
	}
	if P <= 0 {
		K = az
		ax = aC
		goto w
	}
	k = P
b:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if aD == 0 {
		t = k
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if bl == 0 {
		goto y
	}
	W = k
	aH = aD
z:
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	aJ = 0
	if base.B2i32(aI <= aJ)|base.B2i32(aJ < W) != 0 {
		t = W
		goto c
	}
	X = -1
	aK = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	aL = 12
	Y = bt + X*aL + aL
	aM = X
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = aM + 1
	bu = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = Y + 12
	if bu < 0 {
		Y = Z
		aM = aN
		goto B
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Z-8)))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+248))
	aP = 4
	aQ = *(*int32)(unsafe.Add(a, uint32(Z-aP)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aO
	m.StepsLeft = b - 1
	Fn8594(m, d+28, bv, d+aP, d, 0, d+16)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = aK + 1
	if aI <= aR {
		t = aa
		goto c
	}
	if aa <= 0 {
		X = aN
		aK = aR
		goto A
	}
	t = aa
c:
	if t <= 0 {
		goto f
	}
a:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+207)) = ab
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+124)))
	if aS&1 != 0 {
		goto C
	}
	aT = aS & 30
D:
	*(*uint16)(unsafe.Add(a, uint32(c)+124)) = uint16(aT)
	bw = *(*int32)(unsafe.Add(a, uint32(c)+244))
	m.StepsLeft = b - 1
	Fn8591(m, bw)
	a = m.M
	b = m.StepsLeft
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = u
	bx = *(*int32)(unsafe.Add(a, uint32(c)+248))
	m.StepsLeft = b - 1
	Fn8591(m, bx)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+232)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = u
f:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
l:
	v = c + 44
	ae = 8
	w = c + ae
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aX != 2 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if h == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	af = 0
	if base.B2i32(x == af)|base.B2i32(x == 25542640) == af {
		goto E
	}
F:
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = 0
	if base.B2i32(y == ag)|base.B2i32(y == 25542640) == ag {
		goto G
	}
H:
	if h == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
d:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aY)
	m.StepsLeft = b - 1
	Fn8478(m, w, l0+ae)
	a = m.M
	b = m.StepsLeft
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aZ != 2 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if i == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = 0
	if base.B2i32(z == ah)|base.B2i32(z == 25542640) == ah {
		goto I
	}
J:
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = 0
	if base.B2i32(A == ai)|base.B2i32(A == 25542640) == ai {
		goto K
	}
L:
	if i == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
e:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(a0)
	m.StepsLeft = b - 1
	Fn8478(m, v, l0+44)
	a = m.M
	b = m.StepsLeft
	goto m
E:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto L
n:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+207)) = B
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c)+124)))
	if am&1 != 0 {
		goto M
	}
	an = am & 30
N:
	*(*uint16)(unsafe.Add(a, uint32(c)+124)) = uint16(an)
	goto o
M:
	an = 2
	goto N
p:
	D = ap
	goto q
r:
	E = 25542640
	goto s
t:
	k = 0
	goto b
u:
	m.StepsLeft = b - 1
	e = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 6326
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4746
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5112
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(ba)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1056964608
	F = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = F
	G = F * 12
	if G == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	H = Fn1061(m, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H == 0 {
		goto Q
	}
	I = H
R:
	p = I
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 0
	au = p + 12
	if uint32(au) < uint32(G+I) {
		p = au
		goto S
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+49)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(F), float32(0.5)))
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if J < bd {
		goto i
	}
	q = e
	goto h
O:
	*(*int32)(unsafe.Add(a, uint32(o))) = 7
	q = 0
	goto h
i:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto v
Q:
	*(*int32)(unsafe.Add(a, uint32(o))) = 7
	goto i
P:
	at = 25542640
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	I = at
	goto R
y:
	aE = 0
	bm = 4
	r = d + 16
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if bn <= aE {
		goto T
	}
U:
	V = 0
j:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = V
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	br = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = br
	aH = bq
	goto z
T:
	m.StepsLeft = b - 1
	f = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4746
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5112
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(bm)
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1056964608
	Q = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Q
	R = Q * 12
	if R == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	S = Fn1061(m, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S == 0 {
		goto X
	}
	T = S
Y:
	s = T
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(s))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(s+8))) = 0
	aG = s + 12
	if uint32(aG) < uint32(R+T) {
		s = aG
		goto Z
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = U
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+49)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(Q), float32(0.5)))
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if U < bp {
		goto k
	}
	V = f
	goto j
V:
	*(*int32)(unsafe.Add(a, uint32(r))) = 7
	V = 0
	goto j
k:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto U
X:
	*(*int32)(unsafe.Add(a, uint32(r))) = 7
	goto k
W:
	aF = 25542640
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	T = aF
	goto Y
C:
	aT = 2
	goto D
}
func Fn10616(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ag, ah, g, ai, aj, h, ak, al, i, am, an, j, ao, ap, k int32
	var aq, ar, l, as, at, n, au, av, o, aw, ax, ay, az, v, aA, w int32
	var aB, x, aC, aD, y, aE, z, aF, A, aG, aH, B, aI, C, aJ, D int32
	var aK, aL, E, aM, F, aN, G, aO, aP, H, aQ, I, aR, J, aS, aT int32
	var K, aU, L, aV, N, aW, aX, O, aY, P, aZ, Q, a0, a1, R, a2 int32
	var S, a3, T, a4, a5, U, a6, V, a7, W, a8, a9, X, ba, Y, bb int32
	var Z, bc, c, p, aa, q, ab, bd, d, r, ac, s, ad, be, e, t int32
	var ae, u, af int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25906540
	f = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if f != 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(f)))
		ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
		m.StepsLeft = b - 1
		m.T0[ah].(func(*base.Module, int32))(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if g != 0 {
		ai = *(*int32)(unsafe.Add(a, uint32(g)))
		aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
		m.StepsLeft = b - 1
		m.T0[aj].(func(*base.Module, int32))(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+836))
	if h != 0 {
		ak = *(*int32)(unsafe.Add(a, uint32(h)))
		al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
		m.StepsLeft = b - 1
		m.T0[al].(func(*base.Module, int32))(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	if i != 0 {
		am = *(*int32)(unsafe.Add(a, uint32(i)))
		an = *(*int32)(unsafe.Add(a, uint32(am)+4))
		m.StepsLeft = b - 1
		m.T0[an].(func(*base.Module, int32))(m, i)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+812))
	if j != 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(j)))
		ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
		m.StepsLeft = b - 1
		m.T0[ap].(func(*base.Module, int32))(m, j)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+816))
	if k != 0 {
		aq = *(*int32)(unsafe.Add(a, uint32(k)))
		ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
		m.StepsLeft = b - 1
		m.T0[ar].(func(*base.Module, int32))(m, k)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if l != 0 {
		as = *(*int32)(unsafe.Add(a, uint32(l)))
		at = *(*int32)(unsafe.Add(a, uint32(as)+4))
		m.StepsLeft = b - 1
		m.T0[at].(func(*base.Module, int32))(m, l)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if n != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(n)))
		av = *(*int32)(unsafe.Add(a, uint32(au)+4))
		m.StepsLeft = b - 1
		m.T0[av].(func(*base.Module, int32))(m, n)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	if o != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(o)))
		ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
		m.StepsLeft = b - 1
		m.T0[ax].(func(*base.Module, int32))(m, o)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+744)) = 25837860
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+748)))
	if ay&4 == 0 {
	} else {
		az = *(*int32)(unsafe.Add(a, uint32(l0)+760))
		v = az - 4
		aA = *(*int32)(unsafe.Add(a, uint32(v)))
		w = aA - 1
		*(*int32)(unsafe.Add(a, uint32(v))) = w
		if w != 0 {
		} else {
			aB = *(*int32)(unsafe.Add(a, uint32(l0)+760))
			x = aB - 4
			if x == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, x)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = 25837860
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+684)))
	if aC&4 == 0 {
	} else {
		aD = *(*int32)(unsafe.Add(a, uint32(l0)+696))
		y = aD - 4
		aE = *(*int32)(unsafe.Add(a, uint32(y)))
		z = aE - 1
		*(*int32)(unsafe.Add(a, uint32(y))) = z
		if z != 0 {
		} else {
			aF = *(*int32)(unsafe.Add(a, uint32(l0)+696))
			A = aF - 4
			if A == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, A)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = 25837860
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+616)))
	if aG&4 == 0 {
	} else {
		aH = *(*int32)(unsafe.Add(a, uint32(l0)+628))
		B = aH - 4
		aI = *(*int32)(unsafe.Add(a, uint32(B)))
		C = aI - 1
		*(*int32)(unsafe.Add(a, uint32(B))) = C
		if C != 0 {
		} else {
			aJ = *(*int32)(unsafe.Add(a, uint32(l0)+628))
			D = aJ - 4
			if D == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, D)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+508)) = 25837860
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+512)))
	if aK&4 == 0 {
	} else {
		aL = *(*int32)(unsafe.Add(a, uint32(l0)+524))
		E = aL - 4
		aM = *(*int32)(unsafe.Add(a, uint32(E)))
		F = aM - 1
		*(*int32)(unsafe.Add(a, uint32(E))) = F
		if F != 0 {
		} else {
			aN = *(*int32)(unsafe.Add(a, uint32(l0)+524))
			G = aN - 4
			if G == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, G)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = 25837860
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+448)))
	if aO&4 == 0 {
	} else {
		aP = *(*int32)(unsafe.Add(a, uint32(l0)+460))
		H = aP - 4
		aQ = *(*int32)(unsafe.Add(a, uint32(H)))
		I = aQ - 1
		*(*int32)(unsafe.Add(a, uint32(H))) = I
		if I != 0 {
		} else {
			aR = *(*int32)(unsafe.Add(a, uint32(l0)+460))
			J = aR - 4
			if J == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, J)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 25837860
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+384)))
	if aS&4 == 0 {
	} else {
		aT = *(*int32)(unsafe.Add(a, uint32(l0)+396))
		K = aT - 4
		aU = *(*int32)(unsafe.Add(a, uint32(K)))
		L = aU - 1
		*(*int32)(unsafe.Add(a, uint32(K))) = L
		if L != 0 {
		} else {
			aV = *(*int32)(unsafe.Add(a, uint32(l0)+396))
			N = aV - 4
			if N == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, N)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = 25837860
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+320)))
	if aW&4 == 0 {
	} else {
		aX = *(*int32)(unsafe.Add(a, uint32(l0)+332))
		O = aX - 4
		aY = *(*int32)(unsafe.Add(a, uint32(O)))
		P = aY - 1
		*(*int32)(unsafe.Add(a, uint32(O))) = P
		if P != 0 {
		} else {
			aZ = *(*int32)(unsafe.Add(a, uint32(l0)+332))
			Q = aZ - 4
			if Q == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, Q)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = 25837860
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+256)))
	if a0&4 == 0 {
	} else {
		a1 = *(*int32)(unsafe.Add(a, uint32(l0)+268))
		R = a1 - 4
		a2 = *(*int32)(unsafe.Add(a, uint32(R)))
		S = a2 - 1
		*(*int32)(unsafe.Add(a, uint32(R))) = S
		if S != 0 {
		} else {
			a3 = *(*int32)(unsafe.Add(a, uint32(l0)+268))
			T = a3 - 4
			if T == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, T)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = 25837860
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+192)))
	if a4&4 == 0 {
	} else {
		a5 = *(*int32)(unsafe.Add(a, uint32(l0)+204))
		U = a5 - 4
		a6 = *(*int32)(unsafe.Add(a, uint32(U)))
		V = a6 - 1
		*(*int32)(unsafe.Add(a, uint32(U))) = V
		if V != 0 {
		} else {
			a7 = *(*int32)(unsafe.Add(a, uint32(l0)+204))
			W = a7 - 4
			if W == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, W)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 25837860
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if a8&4 == 0 {
	} else {
		a9 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		X = a9 - 4
		ba = *(*int32)(unsafe.Add(a, uint32(X)))
		Y = ba - 1
		*(*int32)(unsafe.Add(a, uint32(X))) = Y
		if Y != 0 {
		} else {
			bb = *(*int32)(unsafe.Add(a, uint32(l0)+140))
			Z = bb - 4
			if Z == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, Z)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 25543456
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if bc != 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		if c == 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(c)+8))
			aa = 0
			if base.B2i32(p == aa)|base.B2i32(p == 25542640) == aa {
				m.StepsLeft = b - 1
				Fn1062(m, p)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			q = *(*int32)(unsafe.Add(a, uint32(c)+4))
			ab = 0
			if base.B2i32(q == ab)|base.B2i32(q == 25542640) == ab {
				m.StepsLeft = b - 1
				Fn1062(m, q)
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
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if bd != 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		if d == 0 {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(d)+8))
			ac = 0
			if base.B2i32(r == ac)|base.B2i32(r == 25542640) == ac {
				m.StepsLeft = b - 1
				Fn1062(m, r)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			s = *(*int32)(unsafe.Add(a, uint32(d)+4))
			ad = 0
			if base.B2i32(s == ad)|base.B2i32(s == 25542640) == ad {
				m.StepsLeft = b - 1
				Fn1062(m, s)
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
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if be != 2 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if e == 0 {
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(e)+8))
			ae = 0
			if base.B2i32(t == ae)|base.B2i32(t == 25542640) == ae {
				m.StepsLeft = b - 1
				Fn1062(m, t)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			u = *(*int32)(unsafe.Add(a, uint32(e)+4))
			af = 0
			if base.B2i32(u == af)|base.B2i32(u == 25542640) == af {
				m.StepsLeft = b - 1
				Fn1062(m, u)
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
func Fn10700(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, e, aF, aG, aH, Q, R, w, x, S, y, aI, T, f, U, l int32
	var aJ, V, z, W, n, X, Y, aK, aL, Z, aa, ab, aM, aN, c, A int32
	var B, ac, C, D, o, ad, E, aO, aP, F, ae, aQ, aR, d, G, H int32
	var af, I, J, p, ag, K, aS, aT, L, aU, g, ah, q, aV, ai, N int32
	var aj, r, ak, al, aW, aX, am, an, aY, ao, aZ, a0, ap, aq, a1, s int32
	var a2, a3, k, a4, h, a5, a6, O, a7, ar, as, t, u, a8, a9, at int32
	var ba, au, bb, av, i, bc, bd, P, aw, v, be, bf, bg, ax, bh, bi int32
	var bj, j, bk, bl, bm, ay, bn, az, bo, bp, bq, aA, br, bs, bt, bu int32
	var bv, aB, bw, aC, bx, aD, by, bz int32
	_, _, _ = bg, bh, bo
	aE = m.G0
	e = aE - 80
	m.G0 = e
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aF {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 0
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch aG {
	case 0:
		w = 8637602
		goto e
	case 1:
		goto n
	case 2:
		goto o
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
	m.G0 = e + 80
	m.StepsLeft = b
	return
e:
	x = 0
	S = e + 76
	m.StepsLeft = b - 1
	y = Fn8848(m, x, 8509199, w, x, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y
	m.StepsLeft = b - 1
	aI = Fn8850(m, y, 25907816, y, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aI
	T = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if x < T {
		goto p
	}
	ab = 0
	aM = 4
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aN <= ab {
		goto q
	}
r:
	F = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = F
	ae = 0
	aQ = 4
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aR <= ae {
		goto s
	}
t:
	L = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = L
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aU {
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ao = 6452
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = ao
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(aZ)+20)) = ao
	a0 = *(*int32)(unsafe.Add(a, _consts[117]))
	if a0 == 0 {
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[118]))
	s = a1
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+48))
	m.StepsLeft = b - 1
	k = m.T0[a3].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	a4 = m.G0
	h = a4 - 80
	m.G0 = h
	m.StepsLeft = b - 1
	a5 = Fn899(m, k, 25906504, 25891924, 0)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		goto w
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = O
	a7 = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(a7)
	ar = 25837860
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ar
	as = 4
	m.StepsLeft = b - 1
	t = Fn8750(m, h+12, k+as, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn10816(m, t, h+76)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if a8&as == O {
		i = u
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	at = a9 - 4
	ba = *(*int32)(unsafe.Add(a, uint32(at)))
	au = ba - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if au != 0 {
		i = u
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)+16))
	av = bb - 4
	if av == 25542640 {
		i = u
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
	i = u
c:
	m.G0 = h + 80
	if i == 0 {
		goto d
	}
	bc = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 25837860
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if bd == 0 {
		goto f
	}
	P = i + 2
	aw = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = aw + 1
	be = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if be != 0 {
		P = P + 2
		aw = v
		goto x
	}
	if v == 0 {
		goto f
	}
	if v < 0 {
		goto y
	}
	m.StepsLeft = b - 1
	bg = Fn8749(m, e+12, i, 0, v)
	a = m.M
	b = m.StepsLeft
f:
	ax = e + 12
	m.StepsLeft = b - 1
	bh = Fn10702(m, l0, ax, l2)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+24))
	m.StepsLeft = b - 1
	j = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, l0, ax, l2)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bk <= 0 {
		goto z
	}
	if j == 0 {
		goto A
	}
b:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	m.StepsLeft = b - 1
	m.T0[bt].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
A:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 25837860
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bu&4 == 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aB = bv - 4
	bw = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bw - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aD = bx - 4
	if aD == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
d:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	m.StepsLeft = b - 1
	m.T0[bz].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	w = l1 + 19
	goto e
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if Q != 0 {
		goto B
	}
	R = 8637602
C:
	w = R
	goto e
B:
	R = Q
	goto C
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = T
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f != 0 {
		goto D
	}
E:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if Z != 0 {
		goto F
	}
G:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aa == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8591(m, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto a
D:
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if U != 0 {
		goto H
	}
I:
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = 0
	if base.B2i32(z == W)|base.B2i32(z == 25542640) == W {
		goto J
	}
K:
	n = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = 0
	if base.B2i32(n == 25542640)|base.B2i32(n == X)|base.B2i32(n == f+20) == X {
		goto L
	}
M:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Y
	aK = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(aK != 19700503) != 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if aL != 19641227 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto E
H:
	l = U
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+64))
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = aJ - 1
	V = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if V != 0 {
		l = V
		goto N
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto M
F:
	m.StepsLeft = b - 1
	Fn8591(m, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto G
q:
	m.StepsLeft = b - 1
	c = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4745
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4744
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1056964608
	A = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	B = A * 12
	if B == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	C = Fn1061(m, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		goto Q
	}
	D = C
R:
	o = D
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 0
	ad = o + 12
	if uint32(ad) < uint32(B+D) {
		o = ad
		goto S
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(A), float32(0.5)))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E < aP {
		goto k
	}
	F = c
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	F = 0
	goto g
k:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto r
Q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto k
P:
	ac = 25542640
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	D = ac
	goto R
s:
	m.StepsLeft = b - 1
	d = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4745
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4744
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(aQ)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1056964608
	G = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = G
	H = G * 12
	if H == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	I = Fn1061(m, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I == 0 {
		goto V
	}
	J = I
W:
	p = J
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 0
	ag = p + 12
	if uint32(ag) < uint32(H+J) {
		p = ag
		goto X
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+49)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(G), float32(0.5)))
	aT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if K < aT {
		goto l
	}
	L = d
	goto h
T:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	L = 0
	goto h
l:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto t
V:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto l
U:
	af = 25542640
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	J = af
	goto W
u:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g != 0 {
		goto Y
	}
Z:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if am != 0 {
		goto aa
	}
ab:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if an == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8591(m, an)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto a
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ah != 0 {
		goto ac
	}
ad:
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = 0
	if base.B2i32(N == aj)|base.B2i32(N == 25542640) == aj {
		goto ae
	}
af:
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ak = 0
	if base.B2i32(r == 25542640)|base.B2i32(r == ak)|base.B2i32(r == g+20) == ak {
		goto ag
	}
ah:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = al
	aW = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if base.B2i32(g == 25542640)|base.B2i32(aW != 19700503) != 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if aX != 19641227 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto Z
ac:
	q = ah
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)+64))
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = aV - 1
	ai = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ai != 0 {
		q = ai
		goto ai
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto ah
aa:
	m.StepsLeft = b - 1
	Fn8591(m, am)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto ab
v:
	*(*int32)(unsafe.Add(a, _consts[79])) = 1363
	*(*int32)(unsafe.Add(a, _consts[117])) = 1
	*(*int32)(unsafe.Add(a, _consts[119])) = 1364
	ap = *(*int32)(unsafe.Add(a, _consts[118]))
	if ap != 0 {
		s = ap
		goto i
	}
	m.StepsLeft = b - 1
	aq = Fn10587(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[118])) = aq
	s = aq
	goto i
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+116))
	i = a6
	goto c
y:
	bf = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bf)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	goto f
z:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	m.StepsLeft = b - 1
	ay = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bn {
		goto b
	}
	az = ay
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bo = Fn10703(m, l0, az, l2)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+28))
	m.StepsLeft = b - 1
	aA = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	if br <= 0 {
		az = aA
		goto aj
	}
	goto b
	goto b
}
func Fn10791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ak, b, o, al, j, k, w, am, an, ao, d, l, ap, x, aq, y int32
	var ar, z, as, at, A, au, B, av, C, aw, ax, D, ay, E, az, F int32
	var aA, G, g, H, aB, aC, aD, aE, aF, aG, i, aH, n, e, I, J int32
	var aI, p, K, aJ, q, L, N, aK, O, r, aL, aM, P, aN, Q, aO int32
	var R, f, s, t, S, u, v, aP, T, aQ, U, aR, V, aS, W, X int32
	var aT, aU, Y, aV, Z, aW, aa, aX, aY, ab, aZ, ac, a0, ad, a1, a2 int32
	var ae, a3, af, a4, ag, a5, a6, ah, a7, ai, a8, aj, h int32
	_ = aD
	ak = m.G0
	b = ak - 368
	m.G0 = b
	o = -1
	al = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < al {
		h = o
		goto a
	}
	if l4 == 0 {
		goto r
	}
	if 0 <= l5 {
		goto l
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	h = o
a:
	m.G0 = b + 368
	m.StepsLeft = c
	return h
l:
	j = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+276)) = uint16(j)
	k = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+212)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	m.StepsLeft = c - 1
	am = Fn10792(m, l1, l2, l3, b+80, b+76, l6)
	a = m.M
	c = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(l6)))
	if w < an {
		f = o
		goto b
	}
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25837860
	if l4 != 0 {
		goto t
	}
u:
	m.StepsLeft = c - 1
	Fn9678(m, b+356, l0, am, l3, l6)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 25837912
	G = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b + 12
	g = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if G <= 0 {
		goto v
	}
	if g == 0 {
		i = G
		goto m
	}
w:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	m.StepsLeft = c - 1
	m.T0[aF].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(l6)))
	i = aG
m:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if n < 0 {
		goto x
	}
	e = n >> 5
y:
	if 0 < i {
		goto c
	}
	I = 1
	J = 0
	if base.B2i32(l4 == J)&base.B2i32(l5 != J)|n&I != 0 {
		r = I
		goto n
	}
	if base.B2i32(l5 < e)|base.B2i32(e <= 0) != 0 {
		q = i
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n&2 != 0 {
		goto z
	}
	p = aI
A:
	if p == l4 {
		q = i
		goto o
	}
	K = e << 1
	if K != 0 {
		goto B
	}
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(l6)))
	q = aJ
o:
	L = 0
	if base.B2i32(e < L)|base.B2i32(L < q) != 0 {
		goto c
	}
	if uint32(e) < uint32(l5) {
		goto D
	}
	if l5 == e {
		goto E
	}
	O = 15
F:
	r = O
n:
	*(*int32)(unsafe.Add(a, uint32(l6))) = r
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25837860
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aL&4 == 0 {
		f = e
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	P = aM - 4
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aN - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		f = e
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = aO - 4
	if R == 25542640 {
		f = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, R)
	a = m.M
	c = m.StepsLeft
	f = e
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto p
	}
	t = s - 4
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if S != 0 {
		goto G
	}
q:
	if t == 25542640 {
		goto p
	}
	m.StepsLeft = c - 1
	Fn1062(m, t)
	a = m.M
	c = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 25837860
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+276)))
	if aT&4 == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+288))
	Y = aU - 4
	aV = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aV - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+288))
	aa = aW - 4
	if aa == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, aa)
	a = m.M
	c = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 25837860
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+212)))
	if aX&4 == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ab = aY - 4
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ad = a0 - 4
	if ad == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, ad)
	a = m.M
	c = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 25837860
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	if a1&4 == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ae = a2 - 4
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ag = a4 - 4
	if ag == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, ag)
	a = m.M
	c = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if a5&4 == 0 {
		h = f
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = a6 - 4
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		h = f
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aj = a8 - 4
	if aj == 25542640 {
		h = f
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, aj)
	a = m.M
	c = m.StepsLeft
	h = f
	goto a
r:
	if l5 != 0 {
		goto s
	}
	goto l
t:
	d = b + 12
	l = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if l&16 == 0 {
		goto H
	}
g:
	goto u
H:
	if l4 == 0 {
		goto I
	}
	if l5 < 0 {
		goto J
	}
	if l&4 == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = ax - 4
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ay - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = az - 4
	if F == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, F)
	a = m.M
	c = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l4
	aA = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l5
	goto g
I:
	if l&4 == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = ap - 4
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aq - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = ar - 4
	if z == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, z)
	a = m.M
	c = m.StepsLeft
i:
	as = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(as)
	goto g
J:
	if l&4 == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = at - 4
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	B = au - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = av - 4
	if C == 25542640 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, C)
	a = m.M
	c = m.StepsLeft
j:
	aw = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aw)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto g
v:
	if g != 0 {
		aB = *(*int32)(unsafe.Add(a, uint32(g)))
		aC = *(*int32)(unsafe.Add(a, uint32(aB)+16))
		m.StepsLeft = c - 1
		aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, g, b+348, l6)
		a = m.M
		c = m.StepsLeft
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+364))
	*(*int32)(unsafe.Add(a, uint32(l6))) = H
	i = H
	goto m
x:
	e = aH
	goto y
z:
	p = b + 18
	goto A
B:
	base.MemoryCopy(m, l4, p, K)
	goto C
D:
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(l4+e<<1))) = uint16(N)
	aK = *(*int32)(unsafe.Add(a, uint32(l6)))
	if aK == -124 {
		r = N
		goto n
	}
	goto c
E:
	O = -124
	goto F
G:
	u = S << 6
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	v = s + u
	*(*int32)(unsafe.Add(a, uint32(v+-64))) = 25837860
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(v-60))))
	if aP&4 == 0 {
		goto k
	}
	T = v - 48
	aQ = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aQ - 4
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aR - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	W = aS - 4
	if W == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
k:
	X = u + -64
	if X != 0 {
		u = X
		goto K
	}
	goto q
	goto q
}
func Fn10822(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, a6, d, a7, u, a8, f, G, H, Z, I, J, v, aa, K, a9 int32
	var ba, r, bb, h, ab, bc, ac, ad, j, k, e, ae, bd, l, be, L int32
	var af, ag, ah, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, c int32
	var ai, br, bs, bt, aj, N, q, ak, bu, t, bv, al, bw, w, O, am int32
	var P, an, bx, ao, by, bz, bA, bB, bC, ap, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, Q, s, aq, ar, as, g, at, R, S, au, bL, av, aw, ax int32
	var ay, az, aA, aB, n, o, aC, bM, aD, bN, aE, bO, aF, bP, x, bQ int32
	var bR, bS, bT, aG, bU, i, bV, bW, aH, T, y, bX, bY, aI, bZ, b0 int32
	var aJ, b1, b2, b3, aK, b4, aL, b5, b6, U, aM, aN, aO, b7, aP, z int32
	var b8, aQ, V, aR, A, aS, aT, b9, ca, aU, B, cb, aV, W, aW, C int32
	var aX, aY, cc, cd, ce, cf, X, cg, ch, aZ, p, a0, D, ci, a1, Y int32
	var a2, E, a3, a4, cj, ck int32
	var a5 int64
	_, _, _, _ = bA, bB, bJ, bZ
	F = 0
	a6 = m.G0
	d = a6 - 144
	m.G0 = d
	*(*int32)(unsafe.Add(a, _consts[120])) = 6563
	*(*int32)(unsafe.Add(a, _consts[79])) = 1363
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = F
	a7 = 4
	u = d + 128
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a8 <= F {
		goto o
	}
p:
	r = 0
g:
	*(*int32)(unsafe.Add(a, _consts[121])) = r
	if r != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, _consts[121])) = 0
h:
	m.G0 = d + 144
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	f = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4770
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4776
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(a7)
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1056964608
	G = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = G
	H = G * 12
	if H == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	I = Fn1061(m, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I == 0 {
		goto u
	}
	J = I
v:
	v = J
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(v+8))) = 0
	aa = v + 12
	if uint32(aa) < uint32(H+J) {
		v = aa
		goto w
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = K
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+49)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(G), float32(0.5)))
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if K < ba {
		goto i
	}
	r = f
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(u))) = 7
	r = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto p
u:
	*(*int32)(unsafe.Add(a, uint32(u))) = 7
	goto i
t:
	Z = 25542640
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	J = Z
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 4771
	m.StepsLeft = b - 1
	h = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto y
	}
	ac = r
z:
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[122])) = ad
	m.StepsLeft = b - 1
	Fn8591(m, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[121])) = ad
	goto h
q:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if bb <= 0 {
		goto x
	}
	goto r
A:
	*(*int32)(unsafe.Add(a, _consts[122])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 6414
	j = 0
	k = d + 128
	m.StepsLeft = b - 1
	e = Fn8848(m, j, j, 25910087, 2, k)
	a = m.M
	b = m.StepsLeft
	ae = 25910210
	bd = m.G0
	l = bd - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ae
	if k == j {
		c = j
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < be {
		c = j
		goto b
	}
	if e == 0 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(L&-268435456 != 536870912)&base.B2i32(L&-536870912 != 1073741824) == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 17
	c = j
b:
	m.G0 = l + 16
	ai = 0
	base.MemoryFill(m, d+16, ai, int32(112))
	if c == ai {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if 0 < br {
		goto c
	}
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bt-1 <= bs {
		goto c
	}
	aj = 16
	N = d + aj
	q = d + 128
	ak = 0
	bu = m.G0
	t = bu - aj
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ak
	if q == ak {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 0 < bv {
		goto a
	}
	if c == 0 {
		goto E
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if al == bw-1 {
		goto F
	}
	w = al + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = w
	O = *(*int32)(unsafe.Add(a, uint32(c)+88))
	am = int32(uint32(O) >> 28)
	if 14 < uint32(am) {
		goto a
	}
	P = int32(1) << (uint(am) % 32)
	if P&16579 == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	bB = Fn8839(m, N, c, q)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = t + 16
	bK = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if 0 < bK {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	s = Fn1018(m, Q)
	a = m.M
	b = m.StepsLeft
	aq = s << 1
	ar = aq + 2
	if ar == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	as = Fn1061(m, ar)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		g = as
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 7
c:
	if c == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aP != 0 {
		goto I
	}
J:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = 0
	if base.B2i32(V == aR)|base.B2i32(V == 25542640) == aR {
		goto K
	}
L:
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = 0
	if base.B2i32(A == 25542640)|base.B2i32(A == aS)|base.B2i32(A == c+20) == aS {
		goto M
	}
N:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aT
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(b9 != 19700503) != 0 {
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if ca != 19641227 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
d:
	if e == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aU != 0 {
		goto O
	}
P:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aW = 0
	if base.B2i32(W == aW)|base.B2i32(W == 25542640) == aW {
		goto Q
	}
R:
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aX = 0
	if base.B2i32(C == 25542640)|base.B2i32(C == aX)|base.B2i32(C == e+20) == aX {
		goto S
	}
T:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = aY
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aY
	cc = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(cc != 19700503) != 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if cd != 19641227 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
e:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if 0 < ce {
		goto U
	}
V:
	p = d + 16
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a0 != 0 {
		goto W
	}
X:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a2 = 0
	if base.B2i32(Y == a2)|base.B2i32(Y == 25542640) == a2 {
		goto Y
	}
Z:
	E = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a3 = 0
	if base.B2i32(E == 25542640)|base.B2i32(E == a3)|base.B2i32(E == d+36) == a3 {
		goto aa
	}
ab:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = a4
	cj = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if base.B2i32(p == 25542640)|base.B2i32(cj != 19700503) != 0 {
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)+100))
	if ck != 19641227 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
k:
	goto h
y:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(h))) = 25857440
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 4745
	m.StepsLeft = b - 1
	ab = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ab
	if ab != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = h
	m.StepsLeft = b - 1
	Fn8930(m, h)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, _consts[121]))
	ac = bc
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	c = j
	goto b
C:
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = l + 8
	m.StepsLeft = b - 1
	ah = Fn8891(m, af+20, L, l+4, ag)
	a = m.M
	b = m.StepsLeft
	if ah == -1 {
		goto ac
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bp = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	bq = Fn8846(m, af, ah, bn, -1, bo, bp, 0, j, k)
	a = m.M
	b = m.StepsLeft
	c = bq
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	c = j
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ae
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if bf == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	bg = Fn8856(m, e, ag, l+12, k)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < bh {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bl = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	bm = Fn8846(m, bg, bi, bj, -1, bk, bl, 0, j, k)
	a = m.M
	b = m.StepsLeft
	c = bm
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(q))) = 8
	goto a
ad:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = 12
	m.StepsLeft = b - 1
	bD = Fn8892(m, bC+20, O, w, t+ap)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bH = *(*int32)(unsafe.Add(a, uint32(c+ap)))
	bI = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	bJ = Fn8846(m, bE, bD, bF, bG, bH, bI, 0, N, q)
	a = m.M
	b = m.StepsLeft
	goto a
G:
	if P&52 != 0 {
		goto ad
	}
	if P&768 == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bx = Fn8894(m, an+20, O, w)
	a = m.M
	b = m.StepsLeft
	ao = 0
	by = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bz = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	bA = Fn8846(m, an, bx, ao, w, by, bz, ao, N, q)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	if s <= 0 {
		goto m
	}
	at = s & 7
	if at == 0 {
		goto ae
	}
	R = g
	S = Q
	au = at
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(bL)
	av = R + 2
	aw = 1
	ax = S + aw
	ay = au - aw
	if ay != 0 {
		R = av
		S = ax
		au = ay
		goto af
	}
	az = av
	aA = ax
	aB = s & -8
ag:
	if uint32(s) < 8 {
		goto m
	}
	n = az
	o = aA
	aC = aB + 8
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bM)
	aD = 2
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	*(*uint16)(unsafe.Add(a, uint32(n+aD))) = uint16(bN)
	aE = 4
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(o+aD))))
	*(*uint16)(unsafe.Add(a, uint32(n+aE))) = uint16(bO)
	aF = 6
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	*(*uint16)(unsafe.Add(a, uint32(n+aF))) = uint16(bP)
	x = 8
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(o+aE))))
	*(*uint16)(unsafe.Add(a, uint32(n+x))) = uint16(bQ)
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	*(*uint16)(unsafe.Add(a, uint32(n+10))) = uint16(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(o+aF))))
	*(*uint16)(unsafe.Add(a, uint32(n+12))) = uint16(bS)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(o+7))))
	*(*uint16)(unsafe.Add(a, uint32(n+14))) = uint16(bT)
	aG = aC - x
	if x < aG {
		n = n + 16
		o = o + x
		aC = aG
		goto ah
	}
m:
	bU = 0
	*(*uint16)(unsafe.Add(a, uint32(g+aq))) = uint16(bU)
	m.StepsLeft = b - 1
	i = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 7
	U = 1
aj:
	if g == 25542640 {
		aO = U
		goto ak
	}
	aM = U
	aN = g
al:
	m.StepsLeft = b - 1
	Fn1062(m, aN)
	a = m.M
	b = m.StepsLeft
	aO = aM
ak:
	if aO != 0 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if b7 <= 0 {
		goto D
	}
	goto c
H:
	g = 25542640
	goto j
ae:
	az = g
	aA = Q
	aB = s
	goto ag
ai:
	bV = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(bV)
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if bW == 0 {
		goto f
	}
	aH = 0
	T = g + 2
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = aH + 1
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if bX != 0 {
		aH = y
		T = T + 2
		goto am
	}
	if y == 0 {
		goto f
	}
	if y < 0 {
		goto an
	}
	aI = 0
	m.StepsLeft = b - 1
	bZ = Fn8749(m, i, g, aI, y)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if aI < b0 {
		aL = 1
		goto n
	}
f:
	aJ = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	b2 = Fn8593(m, b1, i)
	a = m.M
	b = m.StepsLeft
	if b2 != 0 {
		aL = aJ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b3 = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = g
	aK = d + 128
	m.StepsLeft = b - 1
	Fn8594(m, d+140, b3, d+12, d+8, 3, aK)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	Fn8933(m, b4, g, aK)
	a = m.M
	b = m.StepsLeft
	aM = aJ
	aN = 0
	goto al
n:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	m.StepsLeft = b - 1
	m.T0[b6].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	U = aL
	goto aj
an:
	bY = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(bY)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	goto f
I:
	z = aP
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(z)+64))
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = b8 - 1
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if aQ != 0 {
		z = aQ
		goto ao
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	B = aU
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(B)+64))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = cb - 1
	aV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aV != 0 {
		B = aV
		goto ap
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	cf = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	Fn8591(m, cf)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, _consts[122]))
	if X != 0 {
		goto aq
	}
ar:
	aZ = 0
	*(*int32)(unsafe.Add(a, _consts[122])) = aZ
	*(*int32)(unsafe.Add(a, _consts[121])) = aZ
	goto V
aq:
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	m.StepsLeft = b - 1
	m.T0[ch].(func(*base.Module, int32))(m, X)
	a = m.M
	b = m.StepsLeft
	goto ar
W:
	D = a0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(D)+64))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = ci - 1
	a1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if a1 != 0 {
		D = a1
		goto as
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto ab
}
func Fn10865(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var G, aK, aL, aM, k, aN, H, l, n, I, o, aO, J, p, q, K int32
	var L, aP, N, aQ, aR, O, P, Q, R, r, S, s, aS, T, t, u int32
	var U, V, aT, W, aU, aV, X, Y, Z, f, b, aW, v, w, aa, ab int32
	var ac, aX, ad, aY, aZ, ae, af, x, y, ag, g, z, ah, ai, A, aj int32
	var B, ak, C, al, am, a0, an, a1, a2, ao, ap, aq, h, c, a3, D int32
	var E, ar, as, at, a4, au, a5, a6, av, aw, ax, ay, i, e, az, aA int32
	var aB, a7, j, aC, F, aD, aE, aF, aG, a8, aH, a9, ba, aI, aJ, bb int32
	G = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[123])))
	if aK == G {
		goto b
	}
	k = G
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	H = aN + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(H+2))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if n == 0 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[128]))))
	r = R << 2
	S = l1 + r
	s = int32(*(*uint16)(unsafe.Add(a, uint32(S)+1030)))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S)+1028)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	u = int32(int64(aS) | int64(T<<(uint(t)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = uint16(u)
	if 16-s < t {
		goto e
	}
	f = u
	b = s + t
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))) = b
	if 236 <= uint32((R-28)&255) {
		goto g
	}
	ag = f
	g = b
h:
	z = n - 1
	if uint32(n) < 257 {
		goto i
	}
	ah = int32(uint32(z)>>7) + 256
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[131]))))
	A = ai << 2
	aj = l2 + A
	B = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	C = int32(int64(ag) | int64(ak<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = uint16(C)
	if 16-B < g {
		goto k
	}
	h = C
	c = g + B
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))) = c
	if uint32(ai) < 4 {
		az = c
		aA = h
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[132])))
	D = z - a3
	E = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[133])))
	if 16-E < c {
		goto n
	}
	ay = int32(int64(h) | int64(D<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = uint16(ay)
	i = ay
	e = c + E
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))) = e
	az = e
	aA = i
m:
	aB = k + 3
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[123])))
	if uint32(aB) < uint32(a7) {
		k = aB
		goto c
	}
	j = az
	aC = aA
o:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1026)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1024)))
	aE = int32(int64(aC) | int64(aD<<(uint(j)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = uint16(aE)
	if 16-F < j {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))) = F + j
	m.StepsLeft = d
	return
b:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	j = aM
	aC = aL
	goto o
d:
	I = l1 + l<<2
	o = int32(*(*uint16)(unsafe.Add(a, uint32(I)+2)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	q = int32(int64(aO) | int64(J<<(uint(p)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = uint16(q)
	if !(16-o < p) {
		i = q
		e = o + p
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K + L
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(K+aP))) = uint8(q)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N + L
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[127]))))
	*(*uint8)(unsafe.Add(a, uint32(N+aQ))) = uint8(aR)
	O = 16
	P = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	Q = int32(uint32(J) >> (uint(O-P) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = uint16(Q)
	i = Q
	e = o + P - O
	goto a
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = U + V
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(U+aT))) = uint8(u)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W + V
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[127]))))
	*(*uint8)(unsafe.Add(a, uint32(W+aU))) = uint8(aV)
	X = 16
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	Z = int32(uint32(T) >> (uint(X-Y) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = uint16(Z)
	f = Z
	b = s + Y - X
	goto f
g:
	aW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[129])))
	v = l - aW
	w = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[130])))
	if 16-w < b {
		goto q
	}
	x = int32(int64(f) | int64(v<<(uint(b)%32)))
	y = b + w
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))) = y
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = uint16(x)
	ag = x
	g = y
	goto h
q:
	aa = int32(int64(f) | int64(v<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ab + ac
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ab+aX))) = uint8(aa)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ad + ac
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[127]))))
	*(*uint8)(unsafe.Add(a, uint32(ad+aY))) = uint8(aZ)
	ae = 16
	af = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	x = int32(uint32(v&65535) >> (uint(ae-af) % 32))
	y = af + w - ae
	goto r
i:
	ah = z
	goto j
k:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al + am
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(al+a0))) = uint8(C)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = an + am
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[127]))))
	*(*uint8)(unsafe.Add(a, uint32(an+a1))) = uint8(a2)
	ao = 16
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	aq = int32(uint32(ak) >> (uint(ao-ap) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = uint16(aq)
	h = aq
	c = ap + B - ao
	goto l
n:
	ar = int32(int64(h) | int64(D<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + at
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(as+a4))) = uint8(ar)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au + at
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[127]))))
	*(*uint8)(unsafe.Add(a, uint32(au+a5))) = uint8(a6)
	av = 16
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	ax = int32(uint32(D&65535) >> (uint(av-aw) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = uint16(ax)
	i = ax
	e = aw + E - av
	goto a
p:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aF + aG
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aF+a8))) = uint8(aE)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH + aG
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[127]))))
	*(*uint8)(unsafe.Add(a, uint32(aH+a9))) = uint8(ba)
	aI = 16
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	bb = int32(uint32(aD) >> (uint(aI-aJ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = uint16(bb)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))) = aJ + F - aI
	m.StepsLeft = d
	return
}
func Fn11129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, t, N, al, am, e, an, O, ao, ap, aq, u, n, P, f, v int32
	var w, ar, x, o, Q, g, y, as, z, h, A, R, at, au, S, T int32
	var p, av, aw, U, V, W, X, i, q, Y, Z, r, B, c, C, j int32
	var D, ax, E, aa, ab, ac, F, ay, az, aA, aB, ad, ae, aC, af, ag int32
	var G, H, s, ah, k, I, aD, J, ai, K, L, aj, ak, l int32
	_ = ax
	d = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(t) <= uint32(d) {
		goto j
	}
	e = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = e
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if an != 117 {
		goto k
	}
	if uint32(t) <= uint32(e) {
		goto l
	}
	u = d + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = u
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	P = n - 48
	if uint32(P&255) < 10 {
		goto d
	}
	switch n - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto d
	default:
		l = e
	case 58:
		goto m
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l - 1
	m.StepsLeft = b
	return 0
j:
	N = l0 - l3
	al = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	am = al | 1
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(am)
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d
	m.StepsLeft = b
	return 0
l:
	O = l0 - l3
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ap = ao | 1
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	l = aq
	goto a
b:
	s = 255
	ah = H | G&s
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	I = k - 48
	aD = base.B2i32(uint32(I&s) < 10)
	if aD|base.B2i32(uint32((k-97)&s) < 6) == 0 {
		goto n
	}
	J = ah << 4
	if uint32(I&s) < 10 {
		K = I
		L = J
		goto e
	}
	if uint32((k-65)&255) < 26 {
		ai = J
		goto f
	}
	K = k - 87
	L = J
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d + 5
	if uint32((n-65)&255) < 26 {
		goto o
	}
	aj = 169
p:
	if uint32(P&255) < 10 {
		goto q
	}
	ak = aj
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = (ak+n)<<12&1044480 | (L | K&255)
	m.StepsLeft = b
	return 5
g:
	G = g - 55
	H = ag
	goto b
m:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(A) <= uint32(h) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = h + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if S != 48 {
		goto t
	}
	T = l0 - l2
	p = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == h^-1+A {
		goto v
	}
	U = p + h
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = U + 2
	V = 1
	W = p + V
	X = int32(*(*uint8)(unsafe.Add(a, uint32(U+V))))
	if X == 48 {
		p = W
		goto u
	}
	i = W
	q = X
c:
	Y = l0 - l2
	Z = 0
	B = Z
	C = q
	D = Z
	r = B
	c = C
	j = D
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = base.B2i32(uint32(c-48) < 10)
	if uint32(c-48) < 10 {
		E = 1
		goto h
	}
	if uint32(c-97) < 6 {
		E = 1
		goto h
	}
	E = base.B2i32(uint32(c-65) < 6)
h:
	if uint32(j) <= 5 {
		goto x
	}
	aa = 0
y:
	if aa != 0 {
		goto z
	}
	ae = base.B2i32(c != -1)
	if base.B2i32(i|j == 0)|base.B2i32(c != 125)|base.B2i32(1114111 < uint32(r)) != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	af = i + ae + j + 2
B:
	m.StepsLeft = b
	return af
d:
	if uint32(t-u) < 3 {
		l = e
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = f - 48
	w = 255
	ar = base.B2i32(uint32(v&w) < 10)
	if ar|base.B2i32(uint32((f-97)&w) < 6) == 0 {
		goto C
	}
	if uint32(v&w) < 10 {
		x = v
		goto i
	}
	if 25 < uint32((f-65)&255) {
		goto D
	}
E:
	x = f - 55
i:
	o = 255
	Q = x & o
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	y = g - 48
	as = base.B2i32(uint32(y&o) < 10)
	if as|base.B2i32(uint32((g-97)&o) < 6) == 0 {
		goto F
	}
	z = Q << 4
	if uint32(y&o) < 10 {
		G = y
		H = z
		goto b
	}
	if uint32((g-65)&255) < 26 {
		ag = z
		goto g
	}
	G = g - 87
	H = z
	goto b
D:
	x = f - 87
	goto i
C:
	if 6 <= uint32((f-65)&255) {
		l = e
		goto a
	}
	goto E
F:
	if 5 < uint32((g-65)&255) {
		l = e
		goto a
	}
	ag = Q << 4
	goto g
s:
	R = l0 - l3
	at = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	au = at | 1
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(au)
	i = 0
	q = -1
	goto c
t:
	i = 0
	q = S
	goto c
v:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(T)+764)))
	aw = av | 1
	*(*uint8)(unsafe.Add(a, uint32(T)+764)) = uint8(aw)
	i = A - h
	q = -1
	goto c
A:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aC - ae - i - j - 2
	af = 0
	goto B
x:
	aa = E
	goto y
z:
	if uint32(c-65) < 26 {
		goto G
	}
	ab = 169
H:
	if uint32(c-48) < 10 {
		goto I
	}
	ac = ab
J:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(F) < uint32(ay) {
		goto K
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+764)))
	aB = aA | 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+764)) = uint8(aB)
	ad = -1
L:
	B = (ac+c)&255 | r<<4
	C = ad
	D = j + 1
	r = B
	c = C
	j = D
	goto w
G:
	ab = 201
	goto H
I:
	ac = 208
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = F + 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ad = az
	goto L
f:
	K = k - 55
	L = ai
	goto e
n:
	if 5 < uint32((k-65)&255) {
		l = e
		goto a
	}
	ai = ah << 4
	goto f
o:
	aj = 201
	goto p
q:
	ak = 208
	goto r
}
func Fn11133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, r, I, ao, ap, e, aq, J, ar, as, at, s, l, K, f, L int32
	var N, t, O, g, P, Q, u, R, v, S, T, au, av, U, V, W int32
	var n, o, aw, ax, X, Y, p, i, Z, aa, k, w, x, y, c, z int32
	var q, A, ay, B, ab, ac, ad, C, az, aA, aB, aC, ae, af, aD, ag int32
	var ah, D, E, ai, h, aj, ak, F, al, G, H, am, an, j int32
	_ = ay
	d = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(r) <= uint32(d) {
		goto j
	}
	e = d + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = e
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if aq != 117 {
		goto k
	}
	if uint32(r) <= uint32(e) {
		goto l
	}
	s = d + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = s
	l = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	K = l - 48
	if uint32(K&65535) < 10 {
		goto d
	}
	switch l - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto d
	default:
		j = e
	case 58:
		goto m
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = j - 2
	m.StepsLeft = b
	return 0
j:
	I = l0 - l3
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ap = ao | 1
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ap)
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d
	m.StepsLeft = b
	return 0
l:
	J = l0 - l3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	as = ar | 1
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	j = at
	goto a
b:
	ai = E&255 | D
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	aj = 65535
	ak = base.B2i32(uint32((h-48)&aj) < 10)
	if ak|base.B2i32(uint32((h-97)&aj) < 6) == 0 {
		goto n
	}
	F = ai << 4
	if ak == 0 {
		goto o
	}
	G = F
	H = h - 48
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d + 10
	if uint32((l-65)&65535) < 26 {
		goto p
	}
	am = 169
q:
	if uint32(K&65535) < 10 {
		goto r
	}
	an = am
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = (an+l)<<12&1044480 | (G | H&255)
	m.StepsLeft = b
	return 5
f:
	D = ah
	E = g - 55
	goto b
m:
	R = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(S) <= uint32(v) {
		goto t
	}
	U = v + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = U
	V = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if V != 48 {
		p = V
		i = R
		goto c
	}
	W = l0 - l2
	n = 1
	o = U
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(S) <= uint32(o) {
		goto v
	}
	X = o + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = X
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if Y == 48 {
		n = n + 1
		o = X
		goto u
	}
	p = Y
	i = n
c:
	Z = l0 - l2
	aa = 0
	w = aa
	y = i<<1 + 4
	z = p
	A = aa
	k = w
	x = y
	c = z
	q = A
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = base.B2i32(uint32(c-48) < 10)
	if uint32(c-48) < 10 {
		B = 1
		goto g
	}
	if uint32(c-97) < 6 {
		B = 1
		goto g
	}
	B = base.B2i32(uint32(c-65) < 6)
g:
	if uint32(k) <= 5 {
		goto x
	}
	ab = 0
y:
	if ab != 0 {
		goto z
	}
	af = base.B2i32(c != -1)
	if base.B2i32(k|i == 0)|base.B2i32(c != 125)|base.B2i32(1114111 < uint32(q)) != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	ag = af + i + k + 2
B:
	m.StepsLeft = b
	return ag
d:
	if uint32(r-s) < 6 {
		j = e
		goto a
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	L = 65535
	N = (f - 48) & L
	if base.B2i32(uint32(N) < 10)|base.B2i32(uint32((f-97)&L) < 6) == 0 {
		goto C
	}
	if uint32(N) <= 9 {
		t = f - 48
		goto h
	}
	if 25 < uint32((f-65)&65535) {
		goto D
	}
E:
	t = f - 55
h:
	O = t & 255
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	P = 65535
	Q = base.B2i32(uint32((g-48)&P) < 10)
	if Q|base.B2i32(uint32((g-97)&P) < 6) == 0 {
		goto F
	}
	u = O << 4
	if Q == 0 {
		goto G
	}
	D = u
	E = g - 48
	goto b
D:
	t = f - 87
	goto h
C:
	if 5 < uint32((f-65)&65535) {
		j = e
		goto a
	}
	goto E
F:
	if 5 < uint32((g-65)&65535) {
		j = e
		goto a
	}
	ah = O << 4
	goto f
G:
	if uint32((g-65)&65535) < 26 {
		ah = u
		goto f
	}
	D = u
	E = g - 87
	goto b
t:
	T = l0 - l3
	au = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	av = au | 1
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(av)
	p = -1
	i = R
	goto c
v:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(W)+764)))
	ax = aw | 1
	*(*uint8)(unsafe.Add(a, uint32(W)+764)) = uint8(ax)
	p = -1
	i = n
	goto c
A:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aD - af<<1 - x
	ag = 0
	goto B
x:
	ab = B
	goto y
z:
	if uint32(c-65) < 26 {
		goto H
	}
	ac = 169
I:
	if uint32(c-48) < 10 {
		goto J
	}
	ad = ac
K:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(C) < uint32(az) {
		goto L
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+764)))
	aC = aB | 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+764)) = uint8(aC)
	ae = -1
M:
	w = k + 1
	y = x + 2
	z = ae
	A = (ad+c)&255 | q<<4
	k = w
	x = y
	c = z
	q = A
	goto w
H:
	ac = 201
	goto I
J:
	ad = 208
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = C + 2
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	ae = aA
	goto M
i:
	G = al
	H = h - 55
	goto e
n:
	if 5 < uint32((h-65)&65535) {
		j = e
		goto a
	}
	al = ai << 4
	goto i
o:
	if uint32((h-65)&65535) < 26 {
		al = F
		goto i
	}
	G = F
	H = h - 87
	goto e
p:
	am = 201
	goto q
r:
	an = 208
	goto s
}
