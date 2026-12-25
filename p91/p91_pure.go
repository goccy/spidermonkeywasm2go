//go:build !arm64 && !amd64

package p91

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p90"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn246(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, c, t, e, d, u, aq, ar, as, v, w, x, y, z, f, A int32
	var at, au, B, av, aw, ax, ay, C, D, o, E, F, g, G, az, aA int32
	var H, I, J, K, h, L, aB, aC, N, aD, O, p, P, Q, i, R int32
	var aE, aF, S, T, U, V, j, W, aG, aH, X, aI, aJ, aK, Y, Z int32
	var q, r, aa, ab, k, ac, aL, aM, ad, ae, af, ag, l, ah, aN, aO int32
	var ai, aj, ak, n, al, aP, aQ, am, aR, aS, aT, aU, an, ao, aV, s int32
	var aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	ap = m.G0
	c = ap - 128
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if t != -2147483647 {
		goto l
	}
m:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aR != -2147483648 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
c:
	bk = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bm
	aW = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	bn = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bp
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aZ
	goto b
l:
	e = l1 + 24
	d = l1 + 48
	u = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if u != -2147483647 {
		goto o
	}
	O = t
p:
	if O == -2147483648 {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn249(m, c+40, e)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aK == -2147483648 {
		goto s
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = a9
	Y = c + 72
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32, int32))(m, c+56, Y)
	a = m.M
	b = m.StepsLeft
	ba = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = bb
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32, int32))(m, Y, c+112)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if Z == 2 {
		goto r
	}
	s = Z
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	goto m
o:
	if u != -2147483648 {
		goto t
	}
u:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if av == -2147483648 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+88))
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn249(m, c+40, l1+72)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ay == -2147483648 {
		goto g
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = a5
	C = c + 72
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32))(m, c+56, C)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = a7
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32, int32))(m, C, c+112)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if D == 2 {
		goto v
	}
	s = D
	goto c
t:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+64))
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn249(m, c+40, d)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if as == -2147483648 {
		goto x
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = a1
	v = c + 72
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32, int32))(m, c+56, v)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = a3
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int32))(m, v, c+112)
	a = m.M
	b = m.StepsLeft
	w = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if w == 2 {
		goto w
	}
	s = w
	goto c
x:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x == -2147483648 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if z != 0 {
		goto y
	}
z:
	if x == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
	goto u
y:
	f = y
	A = z
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at != 0 {
		goto B
	}
C:
	B = A - 1
	if B != 0 {
		f = f + 24
		A = B
		goto A
	}
	goto z
B:
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
	goto C
g:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == -2147483647 {
		goto d
	}
	if o == -2147483648 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F != 0 {
		goto D
	}
E:
	if o == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if I == -2147483648 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+28))
	K = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if K != 0 {
		goto F
	}
G:
	if I == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	O = aD
	goto p
D:
	g = E
	G = F
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if az != 0 {
		goto I
	}
J:
	H = G - 1
	if H != 0 {
		g = g + 24
		G = H
		goto H
	}
	goto E
I:
	aA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	m.StepsLeft = b - 1
	Fn1062(m, aA)
	a = m.M
	b = m.StepsLeft
	goto J
F:
	h = J
	L = K
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if aB != 0 {
		goto L
	}
M:
	N = L - 1
	if N != 0 {
		h = h + 24
		L = N
		goto K
	}
	goto G
L:
	aC = *(*int32)(unsafe.Add(a, uint32(h+4)))
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	goto M
q:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p == -2147483647 {
		goto e
	}
	if p == -2147483648 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q != 0 {
		goto N
	}
O:
	if p == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
j:
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if T == -2147483648 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+28))
	V = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if V != 0 {
		goto P
	}
Q:
	if T == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
e:
	goto a
N:
	i = P
	R = Q
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if aE != 0 {
		goto S
	}
T:
	S = R - 1
	if S != 0 {
		i = i + 24
		R = S
		goto R
	}
	goto O
S:
	aF = *(*int32)(unsafe.Add(a, uint32(i+4)))
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
	goto T
P:
	j = U
	W = V
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if aG != 0 {
		goto V
	}
W:
	X = W - 1
	if X != 0 {
		j = j + 24
		W = X
		goto U
	}
	goto Q
V:
	aH = *(*int32)(unsafe.Add(a, uint32(j+4)))
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto W
s:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == -2147483647 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == -2147483647 {
		goto f
	}
	if r == -2147483648 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ab != 0 {
		goto X
	}
Y:
	if r == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
k:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ae == -2147483648 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ag != 0 {
		goto Z
	}
aa:
	if ae == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
f:
	if q == -2147483648 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if ak != 0 {
		goto ab
	}
ac:
	if q == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto a
X:
	k = aa
	ac = ab
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if aL != 0 {
		goto ae
	}
af:
	ad = ac - 1
	if ad != 0 {
		k = k + 24
		ac = ad
		goto ad
	}
	goto Y
ae:
	aM = *(*int32)(unsafe.Add(a, uint32(k+4)))
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	goto af
Z:
	l = af
	ah = ag
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if aN != 0 {
		goto ah
	}
ai:
	ai = ah - 1
	if ai != 0 {
		l = l + 24
		ah = ai
		goto ag
	}
	goto aa
ah:
	aO = *(*int32)(unsafe.Add(a, uint32(l+4)))
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	goto ai
ab:
	n = aj
	al = ak
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if aP != 0 {
		goto ak
	}
al:
	am = al - 1
	if am != 0 {
		n = n + 24
		al = am
		goto aj
	}
	goto ac
ak:
	aQ = *(*int32)(unsafe.Add(a, uint32(n+4)))
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
	goto al
n:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn249(m, c+40, l1)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aU == -2147483648 {
		goto an
	}
	bc = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bd
	an = c + 72
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32, int32))(m, c+56, an)
	a = m.M
	b = m.StepsLeft
	be = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = bf
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32, int32))(m, an, c+112)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ao == 2 {
		goto am
	}
	bg = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bi
	aV = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aV
	bj = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
}
func Fn291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, N, c, s, O, P, Q, R, S, T, t, u, g, p, q, v int32
	var U, w, V, x, y, j, d, W, X, h, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, e, k, ah, ai, aj, ak, al, am, z, A, l, B, an int32
	var ao, ap, C, D, aq, ar, as, at, au, av, E, F, n, G, aw, ax int32
	var ay, H, az, aA, aB, aC, I, J, o, K, aD, aE, aF, L, aG, r int32
	var aH, aI, i int64
	f = 0
	N = m.G0
	c = N - 224
	m.G0 = c
	if base.B2i32(l1 == f)|base.B2i32(l3 == f) != 0 {
		r = f
		goto f
	}
	s = c + 112
	m.StepsLeft = b - 1
	Fn271(m, s, l0, l1)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if O == -2147483648 {
		r = f
		goto f
	}
	base.MemoryCopy(m, c, s, int32(112))
	switch l3 - 3 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if uint32(l3) <= 8 {
		goto c
	}
	k = f
b:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if ah == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if ai == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
g:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	switch ak - 1 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
d:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if aq == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ar == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
h:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if at != 1 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if au == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F != 0 {
		goto t
	}
u:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az != 0 {
		goto v
	}
w:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if aA == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aB == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)+40))
	J = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if J != 0 {
		goto x
	}
y:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aG != 0 {
		goto z
	}
A:
	r = k
f:
	m.G0 = c + 224
	m.StepsLeft = b
	return r
e:
	k = 1
	goto b
c:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+106)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+105)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 0
	t = l3 - 1
	u = 0
	g = u
	p = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(g+l2))))
	if q != 0 {
		goto B
	}
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(c+112+g))) = uint8(U)
	if g == t {
		k = f
		goto b
	}
	w = 1
	g = g + w
	p = w
	goto k
q:
	aH = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(l2+4))))
	if aH|aI<<32 == 452757253477 {
		goto e
	}
	goto c
p:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2+2))))
	if P|Q<<16 != 7499621 {
		goto c
	}
	goto e
C:
	i = *(*int64)(unsafe.Add(a, uint32(c)+112))
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	if V != 0 {
		goto D
	}
E:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if x == 0 {
		k = f
		goto b
	}
	y = 25925648
	j = 255
	d = y
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if T == W {
		goto G
	}
H:
	e = d + 11
a:
	if e != x*11+y {
		d = e
		goto F
	}
	k = f
	goto b
I:
	*(*uint8)(unsafe.Add(a, uint32(c+112+g))) = uint8(q)
	if g != t {
		goto J
	}
	goto C
B:
	v = 0
	if (p|base.B2i32(q < v))&1 == v {
		goto I
	}
	k = f
	goto b
J:
	g = g + 1
	p = 0
	goto k
D:
	m.StepsLeft = b - 1
	Fn241(m)
	a = m.M
	b = m.StepsLeft
	goto E
K:
	h = d + 11
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if R != Y {
		goto L
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if base.I32_wrap_i64(i)&j != Z {
		goto M
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if base.I32_wrap_i64(int64(uint64(i)>>8))&j != aa {
		goto N
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if base.I32_wrap_i64(int64(uint64(i)>>16))&j != ab {
		goto O
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if base.I32_wrap_i64(int64(uint64(i)>>24))&j != ac {
		goto P
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if base.I32_wrap_i64(int64(uint64(i)>>32))&j != ad {
		goto Q
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if base.I32_wrap_i64(int64(uint64(i)>>40))&j != ae {
		goto R
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if base.I32_wrap_i64(int64(uint64(i)>>48))&j != af {
		goto S
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if base.I32_wrap_i64(int64(uint64(i)>>56)) == ag {
		goto e
	}
	e = h
	goto a
G:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if X == S {
		goto K
	}
	goto H
L:
	e = h
	goto a
M:
	e = h
	goto a
N:
	e = h
	goto a
O:
	e = h
	goto a
P:
	e = h
	goto a
Q:
	e = h
	goto a
R:
	e = h
	goto a
S:
	e = h
	goto a
l:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto d
s:
	z = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if z == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+68))
	l = A + 8
	B = z
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l-4))))
	if an == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ao == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
m:
	C = B - 1
	if C != 0 {
		l = l + 16
		B = C
		goto T
	}
	D = A
	goto l
r:
	al = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if al == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+68))
	D = am
	goto l
t:
	n = E + 8
	G = F
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n-4))))
	if aw == 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ax == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
n:
	H = G - 1
	if H != 0 {
		n = n + 16
		G = H
		goto U
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	o = I
	K = J
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aD == 0 {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if aE == 0 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o+4)))
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
o:
	L = K - 1
	if L != 0 {
		o = o + 16
		K = L
		goto V
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto A
}
func Fn413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, ar, as, at, J, bj, bk, au, l, h, K, i, y, d, L, av int32
	var N, z, bl, bm, e, f, bn, bo, bp, bq, n, br, aw, bs, ax, ay int32
	var o, az, aA, p, bt, aB, O, aC, aD, aE, aF, bu, aG, P, aH, aI int32
	var Q, bv, bw, aJ, g, aK, bx, R, q, by, S, aL, aM, bz, aN, bA int32
	var r, bB, aO, A, T, U, bC, bD, bE, V, aP, aQ, bF, s, bG, W int32
	var aR, aS, bH, aT, bI, t, bJ, aU, B, X, Y, bK, bL, bM, Z, aV int32
	var aW, bN, aa, aX, aY, bO, u, c, ab, aZ, C, a0, j, D, bP, ac int32
	var bQ, E, ad, ae, af, a1, ag, a2, F, v, ah, bR, ai, a3, G, bS int32
	var a4, aj, ak, w, bT, bU, a5, a6, a7, al, a8, H, bV, bW, a9, k int32
	var bX, ba, bb, bc, bY, bd, be, bZ, x, b0, bf, I, am, an, b1, b2 int32
	var b3, bg, bh, ao, b4, bi, b5, ap int32
	_, _, _, _, _ = by, bG, bP, bR, bX
	aq = 0
	ar = 1
	as = 65533
	at = l2 + l3
	if base.B2i32(uint32(at) < uint32(l3))|base.B2i32(uint32(l6) < uint32(at)) != 0 {
		l = aq
		h = ar
		K = as
		goto c
	}
	J = l5 + l2*3
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(J+2))))
	au = bj | bk<<16
	if au == 1114112 {
		l = aq
		h = ar
		K = as
		goto c
	}
	l = l3 - 1
	h = J + 3
	K = au
c:
	if l4 == 0 {
		goto k
	}
	bO = m.G0
	u = bO - 16
	m.G0 = u
	c = l1 + 52
	ab = l1 + 60
	aZ = 3
	C = h + l*aZ
	a0 = base.I32_div_u_s(C-h, aZ)
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = 2
	bP = base.B2i32(uint32(D) < uint32(j))
	if uint32(D) < uint32(j) {
		goto l
	}
	ac = D
m:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(D) < uint32(j) {
		goto n
	}
	E = j
o:
	if uint32(ac-E) < uint32(a0) {
		goto p
	}
	F = ac
	v = j
q:
	ah = l1 + 56
	bR = base.B2i32(2 < uint32(v))
	if 2 < uint32(v) {
		goto r
	}
	ai = ab
s:
	if 2 < uint32(v) {
		goto t
	}
	a3 = 8
u:
	G = *(*int32)(unsafe.Add(a, uint32(c+a3)))
	if uint32(G) < uint32(F) {
		goto v
	}
	al = h
	a8 = G
w:
	*(*int32)(unsafe.Add(a, uint32(ai))) = a8
	if C == al {
		goto b
	}
	H = al
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(H+2))))
	a9 = bV | bW<<16
	if a9 == 1114112 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bX = base.B2i32(2 < uint32(k))
	if 2 < uint32(k) {
		goto y
	}
	ba = 8
z:
	bb = *(*int32)(unsafe.Add(a, uint32(c+ba)))
	if 2 < uint32(k) {
		goto A
	}
	bc = 2
B:
	if bb != bc {
		goto C
	}
	bZ = m.G0
	x = bZ - 16
	m.G0 = x
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(bf) {
		goto D
	}
	I = bf
E:
	if I == -1 {
		goto d
	}
	if I != 0 {
		goto F
	}
	am = 0
G:
	if am == -1 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn394(m, x+8, c, am+1)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if an != -2147483647 {
		goto H
	}
	m.G0 = x + 16
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = b2
	bh = b3
	ao = ah
I:
	*(*int32)(unsafe.Add(a, uint32(bh+bg<<2))) = a9 | -16777216
	b4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = b4 + 1
	bi = H + 3
	if bi != C {
		H = bi
		goto x
	}
b:
	m.G0 = u + 16
J:
	ap = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	m.StepsLeft = b
	return
k:
	if l == 0 {
		goto J
	}
	i = l1 + 56
	y = l1 + 60
	d = l1 + 52
	L = 0
	av = l * 3
	N = 1
	z = h
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(z+2))))
	e = bl | bm<<16
	if e == 1114112 {
		ap = L
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(e) <= 65535 {
		goto L
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	br = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if uint32(e) < uint32(aw) {
		goto M
	}
	g = n - 2
a:
	if uint32(g) < uint32(n) {
		goto N
	}
	aK = f
O:
	bx = *(*int32)(unsafe.Add(a, uint32(aK)))
	R = bx
P:
	if R&1073741312 == 55296 {
		goto Q
	}
	s = *(*int32)(unsafe.Add(a, uint32(y)))
	bG = base.B2i32(2 < uint32(s))
	if 2 < uint32(s) {
		goto R
	}
	W = y
S:
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 2 < uint32(s) {
		goto T
	}
	aS = 2
U:
	if aR != aS {
		goto V
	}
	bI = m.G0
	t = bI - 16
	m.G0 = t
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2 < uint32(aU) {
		goto W
	}
	B = aU
X:
	if B == -1 {
		goto f
	}
	if B != 0 {
		goto Y
	}
	X = 0
Z:
	if X == -1 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn394(m, t+8, d, X+1)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if Y != -2147483647 {
		goto aa
	}
	m.G0 = t + 16
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = i
	aV = bL
	aW = bM
ab:
	*(*int32)(unsafe.Add(a, uint32(aW+aV<<2))) = e
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bN + 1
	aa = N
ac:
	aX = 3
	aY = av - aX
	if aY != 0 {
		L = aa
		av = aY
		N = N + 1
		z = z + aX
		goto K
	}
	ap = aa
	goto e
L:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bo+int32(uint32(e)>>5)&524286))))
	bq = *(*int32)(unsafe.Add(a, uint32(bn+(bp+e&63)<<2)))
	R = bq
	goto P
g:
	g = aJ + e&15
	goto a
ad:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if bs != 0 {
		goto ae
	}
	ax = 1020
af:
	ay = ax + int32(uint32(e)>>14)
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(o) <= uint32(ay) {
		g = n - 1
		goto a
	}
	az = 1
	aA = n - az
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(p+ay<<(uint(az)%32)))))
	aB = bt + int32(uint32(e)>>9)&31
	if uint32(o) <= uint32(aB) {
		g = aA
		goto a
	}
	O = int32(uint32(e) >> 4)
	aC = O & 31
	aD = int32(*(*int16)(unsafe.Add(a, uint32(p+aB<<1))))
	aE = aD & 65535
	if 0 <= aD {
		goto ag
	}
	aG = n - 1
	P = aE&32767 + (O&24 | int32(uint32(aC)>>3))
	if uint32(o) <= uint32(P) {
		g = aG
		goto a
	}
	aH = O & 7
	aI = aH + P + 1
	if uint32(o) <= uint32(aI) {
		g = aG
		goto a
	}
	Q = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(p+aI<<(uint(Q)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(p+P<<(uint(Q)%32)))))
	aJ = bv | bw<<(uint(aH<<(uint(Q)%32)+2)%32)&196608
	goto g
ae:
	if uint32(aw) < 4097 {
		goto ad
	}
	ax = 64
	goto af
ag:
	aF = aE + aC
	if uint32(o) <= uint32(aF) {
		g = aA
		goto a
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(p+aF<<1))))
	aJ = bu
	goto g
N:
	aK = br + g<<2
	goto O
Q:
	q = *(*int32)(unsafe.Add(a, uint32(y)))
	by = base.B2i32(2 < uint32(q))
	if 2 < uint32(q) {
		goto ah
	}
	S = y
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 2 < uint32(q) {
		goto aj
	}
	aM = 2
ak:
	if aL != aM {
		goto al
	}
	bA = m.G0
	r = bA - 16
	m.G0 = r
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2 < uint32(aO) {
		goto am
	}
	A = aO
an:
	if A == -1 {
		goto h
	}
	if A != 0 {
		goto ao
	}
	T = 0
ap:
	if T == -1 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn394(m, r+8, d, T+1)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if U != -2147483647 {
		goto aq
	}
	m.G0 = r + 16
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	V = i
	aP = bD
	aQ = bE
ar:
	*(*int32)(unsafe.Add(a, uint32(aQ+aP<<2))) = R<<24 | e
	bF = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bF + 1
	aa = L
	goto ac
ah:
	S = i
	goto ai
aj:
	aM = q
	goto ak
al:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 < uint32(q) {
		goto as
	}
	aN = d
at:
	V = S
	aP = aL
	aQ = aN
	goto ar
as:
	aN = bz
	goto at
au:
	bC = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	Fn193(m, U, bC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	A = bB
	goto an
ao:
	T = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(A)) % 32))
	goto ap
aq:
	if U != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	W = i
	goto S
T:
	aS = s
	goto U
V:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 < uint32(s) {
		goto av
	}
	aT = d
aw:
	Z = W
	aV = aR
	aW = aT
	goto ab
av:
	aT = bH
	goto aw
ax:
	bK = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	Fn193(m, Y, bK)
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
W:
	B = bJ
	goto X
Y:
	X = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(B)) % 32))
	goto Z
aa:
	if Y != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	Fn193(m, af, b5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ac = j
	goto m
n:
	E = bQ
	goto o
p:
	ad = E + a0
	if uint32(ad) < uint32(E) {
		goto i
	}
	if 2 <= uint32(ad) {
		goto az
	}
	ae = 0
aA:
	if ae == -1 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn11165(m, u+8, c, ae+1, 22688760)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if af == -2147483647 {
		goto aB
	}
	if af != 0 {
		goto ay
	}
i:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	a1 = 2
	ag = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(ag) <= uint32(a1) {
		goto aC
	}
	a2 = ag
aD:
	F = a2
	v = ag
	goto q
az:
	ae = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ad-1)) % 32))
	goto aA
aC:
	a2 = a1
	goto aD
j:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	goto b
r:
	ai = ah
	goto s
t:
	a3 = 4
	goto u
v:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(v) {
		goto aE
	}
	a4 = c
aF:
	aj = G
	ak = G<<2 + a4
	w = h
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == w {
		goto j
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	a5 = bT | bU<<16
	if a5 == 1114112 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5 | -16777216
	a6 = w + 3
	a7 = aj + 1
	if F != a7 {
		aj = a7
		ak = ak + 4
		w = a6
		goto aG
	}
	al = a6
	a8 = F
	goto w
aE:
	a4 = bS
	goto aF
y:
	ba = 4
	goto z
A:
	bc = k
	goto B
C:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(k) {
		goto aH
	}
	bd = c
aI:
	if 2 < uint32(k) {
		goto aJ
	}
	be = ab
aK:
	bg = bb
	bh = bd
	ao = be
	goto I
aH:
	bd = bY
	goto aI
aJ:
	be = ah
	goto aK
aL:
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	Fn193(m, an, b1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	I = b0
	goto E
F:
	am = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(I)) % 32))
	goto G
H:
	if an != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, az, n, u, aA, C, D, E, F, R, G, S, T, U, V int32
	var W, X, H, Y, I, v, Z, aa, ab, ac, J, ad, f, aB, d, w int32
	var x, y, g, r, K, h, o, L, ae, s, i, af, aC, aD, ag, N int32
	var z, ah, p, aE, O, P, A, ai, aF, aG, aH, aj, c, aI, aJ, aK int32
	var aL, ak, Q, aM, j, al, aN, B, am, aO, l, q, an, ao, aP, aQ int32
	var ap, aR, aS, aT, aq, aU, aV, aW, k, aX, aY, aZ, a0, ar, as, at int32
	var au, a1, a2, av, aw, a3, a4 int32
	var ax, a5, ay, a6, a7, a8 int64
	e = l2
	t = 0
	az = m.G0
	n = az - 16
	m.G0 = n
	u = int32(uint32(e&65280) >> 8)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch aA - 2 {
	case 0:
		f = t
		goto a
	case 1:
		goto k
	default:
		I = l1
		v = t
	}
b:
	Z = I + v<<4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aa == e&255 {
		goto l
	}
	ac = e
	J = aa
m:
	ad = ac & 255
	if J == ad {
		goto c
	}
	f = v + base.B2i32(uint32(J) < uint32(ad))
a:
	aB = m.G0
	d = aB - 32
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if r == 3 {
		goto n
	}
	K = base.B2i32(r != 2)
o:
	if uint32(f) <= uint32(K) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	ak = 12
	ax = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+ak) | ax
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | ax
	Q = 16
	aM = m.G0
	j = aM - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d + Q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 8623441
	al = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 22688996
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + ak
	aN = m.G0
	B = aN - Q
	m.G0 = B
	am = j + 20
	a5 = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = am
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = a5
	aO = m.G0
	l = aO - Q
	m.G0 = l
	q = B + 4
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ao&al != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	aT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+9)))
	m.StepsLeft = b - 1
	Fn535(m, l, 25335264, aT, aU, aV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = n + 16
	m.StepsLeft = b
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(e)
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(n)+2))
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = a7
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a4
	a8 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	goto d
k:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch D {
	case 0:
		f = D
		goto a
	case 1:
		I = C
		v = t
		goto b
	default:
	}
	E = D
	F = t
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(uint32(E) >> 1)
	G = R + F
	S = C + G<<4
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if T != e&255 {
		V = e
		W = T
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if u != U {
		V = u
		W = U
		goto e
	}
	H = G
s:
	Y = E - R
	if 1 < uint32(Y) {
		E = Y
		F = H
		goto r
	}
	I = C
	v = H
	goto b
e:
	if uint32(V&255) < uint32(W) {
		goto t
	}
	X = G
u:
	H = X
	goto s
t:
	X = F
	goto u
l:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if u == ab {
		goto c
	}
	ac = u
	J = ab
	goto m
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = av
	m.G0 = d + 32
	a3 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(a3)
	goto d
g:
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(a2)
	av = as
	aw = at
	goto f
v:
	m.StepsLeft = b - 1
	Fn193(m, 4, 32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ar = c
	as = c
	at = 2
	au = 3
	goto g
w:
	if c == 0 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = e & 65535
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(aX)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(aY)
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(aZ)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(a0)
	goto h
x:
	m.StepsLeft = b - 1
	Fn193(m, 4, 32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn193(m, 4, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aW = m.G0
	k = aW - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	ay = 154618822656
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(k+12) | ay
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(k+8) | ay
	m.StepsLeft = b - 1
	Fn197(m, 8623441, k+16, 22689012)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	K = g
	goto o
p:
	h = l3 + 1
	o = l1 + 5
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch r - 2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	c = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto w
	}
	if c == 0 {
		goto x
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e & 65535
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(aK)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(aL)
	goto h
A:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aG)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(aH)
	ar = e & 65535
	as = x
	at = w
	au = y
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	if uint32(g) < uint32(f) {
		goto z
	}
	ae = 16
	m.StepsLeft = b - 1
	Fn11168(m, d+ae, ae, 4)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = s + f<<4
	if uint32(g) <= uint32(f) {
		goto i
	}
	af = (g - f) << 4
	if af == 0 {
		goto i
	}
	base.MemoryCopy(m, i+16, i, af)
i:
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(i))) = e & 65535
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(i)+5)) = uint16(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(aD)
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = g + 1
	if uint32(ag) <= uint32(N) {
		goto C
	}
	z = 4
	ah = ag << (uint(z) % 32)
	p = N << (uint(z) % 32)
	if uint32(z) <= uint32(p) {
		goto D
	}
	m.StepsLeft = b - 1
	O = Fn10868(m, z, p)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto E
	}
	if uint32(p) < uint32(ah) {
		goto F
	}
	P = ah
G:
	if P != 0 {
		goto H
	}
I:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	A = O
j:
	if A == 0 {
		goto y
	}
	ai = A
J:
	aF = 3
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(aF)
	av = ai
	aw = N
	goto f
C:
	ai = s
	goto J
D:
	m.StepsLeft = b - 1
	aE = Fn1064(m, s, p)
	a = m.M
	b = m.StepsLeft
	A = aE
	goto j
E:
	A = 0
	goto j
F:
	P = p
	goto G
H:
	base.MemoryCopy(m, O, s, P)
	goto I
q:
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = int32(uint32(ao) >> 1)
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+9)))
	m.StepsLeft = b - 1
	Fn535(m, l, 25335236, aQ, aR, aS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, bi, n, at, au, av, O, bj, bk, aw, g, i, P, j, x, c int32
	var Q, ax, y, R, bl, bm, d, e, bn, bo, bp, bq, o, br, ay, bs int32
	var az, aA, p, aB, aC, q, bt, aD, S, aE, aF, aG, aH, bu, aI, T int32
	var aJ, aK, U, bv, bw, aL, h, aM, bx, V, r, by, W, aN, aO, bz int32
	var aP, bA, s, bB, aQ, z, X, Y, bC, bD, bE, Z, aR, aS, bF, t int32
	var bG, aa, aT, aU, bH, aV, bI, u, bJ, aW, A, ab, ac, bK, bL, bM int32
	var ad, aX, aY, bN, ae, aZ, a0, B, f, k, C, bO, af, bP, D, ag int32
	var ah, ai, a1, aj, a2, E, F, G, bQ, H, I, bR, a3, ak, J, al int32
	var am, bS, bT, a4, a5, a6, a7, bU, an, a8, ao, a9, K, bV, bW, ba int32
	var v, bX, ap, bb, bc, bY, bd, bZ, w, b0, be, L, aq, ar, b1, b2 int32
	var b3, bf, as, bg, b4, bh, l int32
	_, _, _, _, _ = by, bG, bO, bQ, bX
	N = 0
	bi = m.G0
	n = bi - 16
	m.G0 = n
	at = 1
	au = 65533
	av = l2 + l3
	if base.B2i32(uint32(av) < uint32(l3))|base.B2i32(uint32(l6) < uint32(av)) != 0 {
		g = N
		i = at
		P = au
		goto c
	}
	O = l5 + l2*3
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	aw = bj | bk<<16
	if aw == 1114112 {
		g = N
		i = at
		P = au
		goto c
	}
	g = l3 - 1
	i = O + 3
	P = aw
c:
	if l4 == 0 {
		goto k
	}
	B = l1 + 60
	f = l1 + 52
	k = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	C = 2
	bO = base.B2i32(uint32(C) < uint32(k))
	if uint32(C) < uint32(k) {
		goto l
	}
	af = C
m:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(C) < uint32(k) {
		goto n
	}
	D = k
o:
	if uint32(af-D) < uint32(g) {
		goto p
	}
	E = k
	F = af
q:
	G = l1 + 56
	bQ = base.B2i32(2 < uint32(E))
	if 2 < uint32(E) {
		goto r
	}
	H = B
s:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(F) <= uint32(I) {
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 2 < uint32(E) {
		goto u
	}
	a3 = f
v:
	ak = g * 3
	J = i
	al = I<<2 + a3
	am = I
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 0 {
		goto d
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(J+2))))
	a4 = bS | bT<<16
	if a4 == 1114112 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a4 | -16777216
	a5 = 3
	a6 = J + a5
	a7 = am + 1
	if F != a7 {
		ak = ak - a5
		J = a6
		al = al + 4
		am = a7
		goto w
	}
	an = a6
	a8 = F
x:
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	ao = 0
	a9 = i + g*3
	if an == a9 {
		l = ao
		goto b
	}
	K = an
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(K+2))))
	ba = bV | bW<<16
	if ba == 1114112 {
		l = ao
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(B)))
	bX = base.B2i32(2 < uint32(v))
	if 2 < uint32(v) {
		goto z
	}
	ap = B
A:
	bb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 2 < uint32(v) {
		goto B
	}
	bc = 2
C:
	if bb != bc {
		goto D
	}
	bZ = m.G0
	w = bZ - 16
	m.G0 = w
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 2 < uint32(be) {
		goto E
	}
	L = be
F:
	if L == -1 {
		goto e
	}
	if L != 0 {
		goto G
	}
	aq = 0
H:
	if aq == -1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn493(m, w+8, f, aq+1)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ar != -2147483647 {
		goto I
	}
	m.G0 = w + 16
	b2 = *(*int32)(unsafe.Add(a, uint32(G)))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = b2
	as = G
	bg = b3
J:
	*(*int32)(unsafe.Add(a, uint32(bg+bf<<2))) = ba | -16777216
	b4 = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = b4 + 1
	bh = K + 3
	if bh != a9 {
		K = bh
		goto y
	}
	l = ao
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = n + 16
	m.StepsLeft = b
	return
K:
	bU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	Fn193(m, ai, bU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = 0
	goto b
k:
	if g == 0 {
		goto f
	}
	j = l1 + 56
	x = l1 + 60
	c = l1 + 52
	Q = 1
	ax = g * 3
	y = i
	R = N
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	d = bl | bm<<16
	if d == 1114112 {
		l = R
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(d) <= 65535 {
		goto M
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	br = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(d) < uint32(ay) {
		goto N
	}
	h = o - 2
a:
	if uint32(h) < uint32(o) {
		goto O
	}
	aM = e
P:
	bx = *(*int32)(unsafe.Add(a, uint32(aM)))
	V = bx
Q:
	if V&1073741312 == 55296 {
		goto R
	}
	t = *(*int32)(unsafe.Add(a, uint32(x)))
	bG = base.B2i32(2 < uint32(t))
	if 2 < uint32(t) {
		goto S
	}
	aa = x
T:
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 2 < uint32(t) {
		goto U
	}
	aU = 2
V:
	if aT != aU {
		goto W
	}
	bI = m.G0
	u = bI - 16
	m.G0 = u
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(aW) {
		goto X
	}
	A = aW
Y:
	if A == -1 {
		goto g
	}
	if A != 0 {
		goto Z
	}
	ab = 0
aa:
	if ab == -1 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn493(m, u+8, c, ab+1)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ac != -2147483647 {
		goto ab
	}
	m.G0 = u + 16
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = j
	aX = bL
	aY = bM
ac:
	*(*int32)(unsafe.Add(a, uint32(aY+aX<<2))) = d
	bN = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bN + 1
	ae = Q
ad:
	aZ = 3
	a0 = ax - aZ
	if a0 != 0 {
		Q = Q + 1
		ax = a0
		y = y + aZ
		R = ae
		goto L
	}
	l = ae
	goto b
M:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bo+int32(uint32(d)>>5)&524286))))
	bq = *(*int32)(unsafe.Add(a, uint32(bn+(bp+d&63)<<2)))
	V = bq
	goto Q
h:
	h = aL + d&15
	goto a
ae:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if bs != 0 {
		goto af
	}
	az = 1020
ag:
	aA = az + int32(uint32(d)>>14)
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(p) <= uint32(aA) {
		h = o - 1
		goto a
	}
	aB = 1
	aC = o - aB
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(q+aA<<(uint(aB)%32)))))
	aD = bt + int32(uint32(d)>>9)&31
	if uint32(p) <= uint32(aD) {
		h = aC
		goto a
	}
	S = int32(uint32(d) >> 4)
	aE = S & 31
	aF = int32(*(*int16)(unsafe.Add(a, uint32(q+aD<<1))))
	aG = aF & 65535
	if 0 <= aF {
		goto ah
	}
	aI = o - 1
	T = aG&32767 + (S&24 | int32(uint32(aE)>>3))
	if uint32(p) <= uint32(T) {
		h = aI
		goto a
	}
	aJ = S & 7
	aK = aJ + T + 1
	if uint32(p) <= uint32(aK) {
		h = aI
		goto a
	}
	U = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(q+aK<<(uint(U)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(q+T<<(uint(U)%32)))))
	aL = bv | bw<<(uint(aJ<<(uint(U)%32)+2)%32)&196608
	goto h
af:
	if uint32(ay) < 4097 {
		goto ae
	}
	az = 64
	goto ag
ah:
	aH = aG + aE
	if uint32(p) <= uint32(aH) {
		h = aC
		goto a
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(q+aH<<1))))
	aL = bu
	goto h
O:
	aM = br + h<<2
	goto P
R:
	r = *(*int32)(unsafe.Add(a, uint32(x)))
	by = base.B2i32(2 < uint32(r))
	if 2 < uint32(r) {
		goto ai
	}
	W = x
aj:
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 2 < uint32(r) {
		goto ak
	}
	aO = 2
al:
	if aN != aO {
		goto am
	}
	bA = m.G0
	s = bA - 16
	m.G0 = s
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(aQ) {
		goto an
	}
	z = aQ
ao:
	if z == -1 {
		goto i
	}
	if z != 0 {
		goto ap
	}
	X = 0
aq:
	if X == -1 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn493(m, s+8, c, X+1)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if Y != -2147483647 {
		goto ar
	}
	m.G0 = s + 16
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = j
	aR = bD
	aS = bE
as:
	*(*int32)(unsafe.Add(a, uint32(aS+aR<<2))) = V<<24 | d
	bF = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bF + 1
	ae = R
	goto ad
ai:
	W = j
	goto aj
ak:
	aO = r
	goto al
am:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(r) {
		goto at
	}
	aP = c
au:
	Z = W
	aR = aN
	aS = aP
	goto as
at:
	aP = bz
	goto au
av:
	bC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	Fn193(m, Y, bC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
an:
	z = bB
	goto ao
ap:
	X = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(z)) % 32))
	goto aq
ar:
	if Y != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aa = j
	goto T
U:
	aU = t
	goto V
W:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(t) {
		goto aw
	}
	aV = c
ax:
	ad = aa
	aX = aT
	aY = aV
	goto ac
aw:
	aV = bH
	goto ax
ay:
	bK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	Fn193(m, ac, bK)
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
X:
	A = bJ
	goto Y
Z:
	ab = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(A)) % 32))
	goto aa
ab:
	if ac != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	af = k
	goto m
n:
	D = bP
	goto o
p:
	ag = D + g
	if uint32(ag) < uint32(D) {
		goto j
	}
	if 2 <= uint32(ag) {
		goto az
	}
	ah = 0
aA:
	if ah == -1 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11165(m, n+8, f, ah+1, 22689136)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ai == -2147483647 {
		goto aB
	}
	if ai != 0 {
		goto K
	}
j:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	a1 = 2
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(aj) <= uint32(a1) {
		goto aC
	}
	a2 = aj
aD:
	E = aj
	F = a2
	goto q
az:
	ah = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ag-1)) % 32))
	goto aA
aC:
	a2 = a1
	goto aD
r:
	H = G
	goto s
t:
	an = i
	a8 = I
	goto x
u:
	a3 = bR
	goto v
d:
	*(*int32)(unsafe.Add(a, uint32(H))) = am
	goto f
z:
	ap = G
	goto A
B:
	bc = v
	goto C
D:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 2 < uint32(v) {
		goto aE
	}
	bd = f
aF:
	bf = bb
	as = ap
	bg = bd
	goto J
aE:
	bd = bY
	goto aF
aG:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	Fn193(m, ar, b1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	L = b0
	goto F
G:
	aq = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(L)) % 32))
	goto H
I:
	if ar != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, bi, n, at, au, av, O, bj, bk, aw, g, i, P, j, x, c int32
	var Q, ax, y, R, bl, bm, d, e, bn, bo, bp, bq, o, br, ay, bs int32
	var az, aA, p, aB, aC, q, bt, aD, S, aE, aF, aG, aH, bu, aI, T int32
	var aJ, aK, U, bv, bw, aL, h, aM, bx, V, r, by, W, aN, aO, bz int32
	var aP, bA, s, bB, aQ, z, X, Y, bC, bD, bE, Z, aR, aS, bF, t int32
	var bG, aa, aT, aU, bH, aV, bI, u, bJ, aW, A, ab, ac, bK, bL, bM int32
	var ad, aX, aY, bN, ae, aZ, a0, B, f, k, C, bO, af, bP, D, ag int32
	var ah, ai, a1, aj, a2, E, F, G, bQ, H, I, bR, a3, ak, J, al int32
	var am, bS, bT, a4, a5, a6, a7, bU, an, a8, ao, a9, K, bV, bW, ba int32
	var v, bX, ap, bb, bc, bY, bd, bZ, w, b0, be, L, aq, ar, b1, b2 int32
	var b3, bf, as, bg, b4, bh, l int32
	_, _, _, _, _ = by, bG, bO, bQ, bX
	N = 0
	bi = m.G0
	n = bi - 16
	m.G0 = n
	at = 1
	au = 65533
	av = l2 + l3
	if base.B2i32(uint32(av) < uint32(l3))|base.B2i32(uint32(l6) < uint32(av)) != 0 {
		g = N
		i = at
		P = au
		goto c
	}
	O = l5 + l2*3
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	aw = bj | bk<<16
	if aw == 1114112 {
		g = N
		i = at
		P = au
		goto c
	}
	g = l3 - 1
	i = O + 3
	P = aw
c:
	if l4 == 0 {
		goto k
	}
	B = l1 + 60
	f = l1 + 52
	k = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	C = 2
	bO = base.B2i32(uint32(C) < uint32(k))
	if uint32(C) < uint32(k) {
		goto l
	}
	af = C
m:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(C) < uint32(k) {
		goto n
	}
	D = k
o:
	if uint32(af-D) < uint32(g) {
		goto p
	}
	E = k
	F = af
q:
	G = l1 + 56
	bQ = base.B2i32(2 < uint32(E))
	if 2 < uint32(E) {
		goto r
	}
	H = B
s:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(F) <= uint32(I) {
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 2 < uint32(E) {
		goto u
	}
	a3 = f
v:
	ak = g * 3
	J = i
	al = I<<2 + a3
	am = I
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 0 {
		goto d
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(J+2))))
	a4 = bS | bT<<16
	if a4 == 1114112 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a4 | -16777216
	a5 = 3
	a6 = J + a5
	a7 = am + 1
	if F != a7 {
		ak = ak - a5
		J = a6
		al = al + 4
		am = a7
		goto w
	}
	an = a6
	a8 = F
x:
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	ao = 0
	a9 = i + g*3
	if an == a9 {
		l = ao
		goto b
	}
	K = an
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(K+2))))
	ba = bV | bW<<16
	if ba == 1114112 {
		l = ao
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(B)))
	bX = base.B2i32(2 < uint32(v))
	if 2 < uint32(v) {
		goto z
	}
	ap = B
A:
	bb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 2 < uint32(v) {
		goto B
	}
	bc = 2
C:
	if bb != bc {
		goto D
	}
	bZ = m.G0
	w = bZ - 16
	m.G0 = w
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 2 < uint32(be) {
		goto E
	}
	L = be
F:
	if L == -1 {
		goto e
	}
	if L != 0 {
		goto G
	}
	aq = 0
H:
	if aq == -1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn530(m, w+8, f, aq+1)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ar != -2147483647 {
		goto I
	}
	m.G0 = w + 16
	b2 = *(*int32)(unsafe.Add(a, uint32(G)))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = b2
	as = G
	bg = b3
J:
	*(*int32)(unsafe.Add(a, uint32(bg+bf<<2))) = ba | -16777216
	b4 = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = b4 + 1
	bh = K + 3
	if bh != a9 {
		K = bh
		goto y
	}
	l = ao
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	m.G0 = n + 16
	m.StepsLeft = b
	return
K:
	bU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	Fn193(m, ai, bU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = 0
	goto b
k:
	if g == 0 {
		goto f
	}
	j = l1 + 56
	x = l1 + 60
	c = l1 + 52
	Q = 1
	ax = g * 3
	y = i
	R = N
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	d = bl | bm<<16
	if d == 1114112 {
		l = R
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(d) <= 65535 {
		goto M
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	br = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(d) < uint32(ay) {
		goto N
	}
	h = o - 2
a:
	if uint32(h) < uint32(o) {
		goto O
	}
	aM = e
P:
	bx = *(*int32)(unsafe.Add(a, uint32(aM)))
	V = bx
Q:
	if V&1073741312 == 55296 {
		goto R
	}
	t = *(*int32)(unsafe.Add(a, uint32(x)))
	bG = base.B2i32(2 < uint32(t))
	if 2 < uint32(t) {
		goto S
	}
	aa = x
T:
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 2 < uint32(t) {
		goto U
	}
	aU = 2
V:
	if aT != aU {
		goto W
	}
	bI = m.G0
	u = bI - 16
	m.G0 = u
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(aW) {
		goto X
	}
	A = aW
Y:
	if A == -1 {
		goto g
	}
	if A != 0 {
		goto Z
	}
	ab = 0
aa:
	if ab == -1 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn530(m, u+8, c, ab+1)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ac != -2147483647 {
		goto ab
	}
	m.G0 = u + 16
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = j
	aX = bL
	aY = bM
ac:
	*(*int32)(unsafe.Add(a, uint32(aY+aX<<2))) = d
	bN = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bN + 1
	ae = Q
ad:
	aZ = 3
	a0 = ax - aZ
	if a0 != 0 {
		Q = Q + 1
		ax = a0
		y = y + aZ
		R = ae
		goto L
	}
	l = ae
	goto b
M:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bo+int32(uint32(d)>>5)&524286))))
	bq = *(*int32)(unsafe.Add(a, uint32(bn+(bp+d&63)<<2)))
	V = bq
	goto Q
h:
	h = aL + d&15
	goto a
ae:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if bs != 0 {
		goto af
	}
	az = 1020
ag:
	aA = az + int32(uint32(d)>>14)
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(p) <= uint32(aA) {
		h = o - 1
		goto a
	}
	aB = 1
	aC = o - aB
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(q+aA<<(uint(aB)%32)))))
	aD = bt + int32(uint32(d)>>9)&31
	if uint32(p) <= uint32(aD) {
		h = aC
		goto a
	}
	S = int32(uint32(d) >> 4)
	aE = S & 31
	aF = int32(*(*int16)(unsafe.Add(a, uint32(q+aD<<1))))
	aG = aF & 65535
	if 0 <= aF {
		goto ah
	}
	aI = o - 1
	T = aG&32767 + (S&24 | int32(uint32(aE)>>3))
	if uint32(p) <= uint32(T) {
		h = aI
		goto a
	}
	aJ = S & 7
	aK = aJ + T + 1
	if uint32(p) <= uint32(aK) {
		h = aI
		goto a
	}
	U = 1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(q+aK<<(uint(U)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(q+T<<(uint(U)%32)))))
	aL = bv | bw<<(uint(aJ<<(uint(U)%32)+2)%32)&196608
	goto h
af:
	if uint32(ay) < 4097 {
		goto ae
	}
	az = 64
	goto ag
ah:
	aH = aG + aE
	if uint32(p) <= uint32(aH) {
		h = aC
		goto a
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(q+aH<<1))))
	aL = bu
	goto h
O:
	aM = br + h<<2
	goto P
R:
	r = *(*int32)(unsafe.Add(a, uint32(x)))
	by = base.B2i32(2 < uint32(r))
	if 2 < uint32(r) {
		goto ai
	}
	W = x
aj:
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 2 < uint32(r) {
		goto ak
	}
	aO = 2
al:
	if aN != aO {
		goto am
	}
	bA = m.G0
	s = bA - 16
	m.G0 = s
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(aQ) {
		goto an
	}
	z = aQ
ao:
	if z == -1 {
		goto i
	}
	if z != 0 {
		goto ap
	}
	X = 0
aq:
	if X == -1 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn530(m, s+8, c, X+1)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if Y != -2147483647 {
		goto ar
	}
	m.G0 = s + 16
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = j
	aR = bD
	aS = bE
as:
	*(*int32)(unsafe.Add(a, uint32(aS+aR<<2))) = V<<24 | d
	bF = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bF + 1
	ae = R
	goto ad
ai:
	W = j
	goto aj
ak:
	aO = r
	goto al
am:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(r) {
		goto at
	}
	aP = c
au:
	Z = W
	aR = aN
	aS = aP
	goto as
at:
	aP = bz
	goto au
av:
	bC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	Fn193(m, Y, bC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
an:
	z = bB
	goto ao
ap:
	X = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(z)) % 32))
	goto aq
ar:
	if Y != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aa = j
	goto T
U:
	aU = t
	goto V
W:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(t) {
		goto aw
	}
	aV = c
ax:
	ad = aa
	aX = aT
	aY = aV
	goto ac
aw:
	aV = bH
	goto ax
ay:
	bK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	Fn193(m, ac, bK)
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
X:
	A = bJ
	goto Y
Z:
	ab = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(A)) % 32))
	goto aa
ab:
	if ac != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	af = k
	goto m
n:
	D = bP
	goto o
p:
	ag = D + g
	if uint32(ag) < uint32(D) {
		goto j
	}
	if 2 <= uint32(ag) {
		goto az
	}
	ah = 0
aA:
	if ah == -1 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11165(m, n+8, f, ah+1, 25311832)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ai == -2147483647 {
		goto aB
	}
	if ai != 0 {
		goto K
	}
j:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	a1 = 2
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(aj) <= uint32(a1) {
		goto aC
	}
	a2 = aj
aD:
	E = aj
	F = a2
	goto q
az:
	ah = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ag-1)) % 32))
	goto aA
aC:
	a2 = a1
	goto aD
r:
	H = G
	goto s
t:
	an = i
	a8 = I
	goto x
u:
	a3 = bR
	goto v
d:
	*(*int32)(unsafe.Add(a, uint32(H))) = am
	goto f
z:
	ap = G
	goto A
B:
	bc = v
	goto C
D:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 2 < uint32(v) {
		goto aE
	}
	bd = f
aF:
	bf = bb
	as = ap
	bg = bd
	goto J
aE:
	bd = bY
	goto aF
aG:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	Fn193(m, ar, b1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	L = b0
	goto F
G:
	aq = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(L)) % 32))
	goto H
I:
	if ar != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) {
	b := m.StepsLeft
	a := m.M
	var ae, af, ag, c, cq, cr, ah, x, cs, ct, cu, ai, cv, cw, y, cx int32
	var aj, ak, al, am, cy, cz, z, cA, an, ao, ap, aq, cB, cC, A, cD int32
	var ar, as, at, B, cE, au, av, aw, ax, cF, cG, n, cH, ay, az, aA int32
	var cI, aB, aC, aD, aE, cJ, cK, C, cL, aF, aG, aH, o, cM, aI, aJ int32
	var aK, cN, aL, aM, aN, aO, cO, cP, h, cQ, aP, aQ, aR, cR, aS, aT int32
	var aU, cS, aV, aW, aX, aY, cT, cU, e, d, cV, cW, aZ, D, cX, cY int32
	var cZ, a0, c0, c1, E, c2, a1, a2, a3, a4, c3, c4, F, c5, a5, a6 int32
	var a7, a8, c6, c7, G, c8, a9, ba, bb, H, c9, bc, bd, be, bf, da int32
	var db, p, dc, bg, bh, bi, dd, bj, bk, bl, bm, de, df, I, dg, bn int32
	var bo, bp, q, dh, bq, br, bs, di, bt, bu, bv, bw, dj, dk, i, dl int32
	var bx, by, bz, dm, bA, bB, bC, dn, bD, bE, bF, bG, do, dp, f, g int32
	var j, dq, bH, bI, bJ, dr, bK, bL, bM, ds, bN, bO, bP, bQ, dt, du int32
	var J, K, bR, L, bS, N, dv, bT, O, bU, dw, bV, bW, bX, P, bY int32
	var Q, dx, bZ, R, dy, b0, b1, b2, S, b3, T, dz, b4, U, dA, b5 int32
	var b6, r, k, b7, V, s, b8, W, dB, X, Y int32
	var dC, b9, ca, Z, cb, cc, t, cd, ce, aa, cf, u, cg, ch, ab, ci int64
	var v, cj, ck, ac, cl, cm, cn, l, co, ad, w, cp int64
	ae = base.I32_rotl(l4-2, int32(31))
	if ae != 4 {
		goto h
	}
	af = l2 - l1
	if af <= 19 {
		goto i
	}
j:
	if uint64(l3) <= 4294967295 {
		goto k
	}
	if 10000000000 <= uint64(l3) {
		goto l
	}
	g = l1
	Z = l3
m:
	cb = 100000000
	cc = base.I64_div_u_s(Z, cb)
	j = 1
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(cc)<<(uint(j)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(dq)
	bH = base.I32_wrap_i64(Z - cc*cb)
	bI = 1000000
	bJ = base.I32_div_u_s(bH, bI)
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<(uint(j)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(dr)
	bK = bH - bJ*bI
	bL = 10000
	bM = base.I32_div_u_s(bK, bL)
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bM<<(uint(j)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(ds)
	bN = bK - bM*bL
	bO = 65535
	bP = 100
	bQ = base.I32_div_u_s(bN&bO, bP)
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(bQ<<(uint(j)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(dt)
	du = int32(*(*uint16)(unsafe.Add(a, uint32((bN-bQ*bP)&bO<<(uint(j)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(du)
	J = g + 10
	K = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	Y = J
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	m.StepsLeft = b
	return
n:
	cm = base.I64_extend_i32_u(l4)
	if uint64(l3) < uint64(cm) {
		V = 1
		goto f
	}
	r = l4 * l4
	cn = base.I64_extend_i32_u(r * r)
	k = 4
	l = l3
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(l) < uint64(base.I64_extend_i32_u(r)) {
		s = k - 2
		goto g
	}
	if uint64(l) < uint64(base.I64_extend_i32_u(l4*r)) {
		s = k - 1
		goto g
	}
	if uint64(l) < uint64(cn) {
		V = k
		goto f
	}
	b7 = k + 4
	co = base.I64_div_u_s(l, cn)
	if uint64(cm) <= uint64(co) {
		k = b7
		l = co
		goto o
	}
	V = b7 - 3
f:
	s = V
g:
	if l2-l1 < s {
		goto p
	}
	b8 = l1 + s
	ad = base.I64_extend_i32_s(l4)
	W = b8 - 1
	w = l3
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = base.I64_div_u_s(w, ad)
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(w-cp*ad))+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(dB)
	if uint64(ad) <= uint64(w) {
		W = W - 1
		w = cp
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	Y = b8
	goto e
r:
	b2 = int32(uint32(67-base.I32_wrap_i64(base.I64_clz(l3|1))) >> 2)
	if l2-l1 < b2 {
		goto s
	}
	S = b2 + l1
	if uint64(l3) < 257 {
		goto t
	}
	b3 = S
	v = l3
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = b3 - 2
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)<<1&510)+uint32(_consts[4]))))
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(dz)
	cj = int64(uint64(v) >> 8)
	if 65791 < uint64(v) {
		b3 = T
		v = cj
		goto u
	}
	b4 = T
	ck = cj
v:
	U = b4 - 1
	ac = ck
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ac)&15)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(dA)
	cl = int64(uint64(ac) >> 4)
	if cl != 0 {
		U = U - 1
		ac = cl
		goto w
	}
	b5 = S
	b6 = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b6
	X = b5
	goto c
y:
	bX = base.I32_div_u_s(66-base.I32_wrap_i64(base.I64_clz(l3|1)), int32(3))
	if l2-l1 < bX {
		goto z
	}
	P = bX + l1
	if uint64(l3) < 65 {
		goto A
	}
	bY = P
	u = l3
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = bY - 2
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(u)<<1&126)+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(dx)
	cg = int64(uint64(u) >> 6)
	if 4159 < uint64(u) {
		bY = Q
		u = cg
		goto B
	}
	bZ = Q
	ch = cg
C:
	R = bZ - 1
	ab = ch
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ab)&7)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(dy)
	ci = int64(uint64(ab) >> 3)
	if ci != 0 {
		R = R - 1
		ab = ci
		goto D
	}
	b0 = P
	b1 = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b1
	X = b0
	goto c
F:
	bR = 64 - base.I32_wrap_i64(base.I64_clz(l3|1))
	if l2-l1 < bR {
		goto G
	}
	L = bR + l1
	if uint64(l3) < 17 {
		goto H
	}
	bS = L
	t = l3
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = bS - 4
	dv = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)<<2&60)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(N))) = dv
	cd = int64(uint64(t) >> 4)
	if 271 < uint64(t) {
		bS = N
		t = cd
		goto I
	}
	bT = N
	ce = cd
J:
	O = bT - 1
	aa = ce
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = 1
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(aa)&bU)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(dw)
	cf = int64(uint64(aa) >> 1)
	if cf != 0 {
		O = O - bU
		aa = cf
		goto K
	}
	bV = L
	bW = 0
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bW
	X = bV
	goto c
h:
	switch ae {
	case 0:
		goto F
	default:
		goto n
	case 3:
		goto y
	case 7:
		goto r
	}
i:
	ag = int32(uint32((64-base.I32_wrap_i64(base.I64_clz(l3|1)))*1233) >> 12)
	dC = *(*int64)(unsafe.Add(a, uint32(ag<<3)+uint32(_consts[10])))
	if af < ag-base.B2i32(uint64(l3) < uint64(dC))+1 {
		J = l2
		K = 61
		goto d
	}
	goto j
k:
	c = base.I32_wrap_i64(l3)
	if uint32(c) <= 999999 {
		goto M
	}
	if uint32(c) <= 99999999 {
		goto N
	}
	C = base.I32_div_u_s(c, int32(100000000))
	if uint32(c) <= 999999999 {
		goto O
	}
	h = 1
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(h)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(cQ)
	aP = c - C*100000000
	aQ = 1000000
	aR = base.I32_div_u_s(aP, aQ)
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<(uint(h)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(cR)
	aS = aP - aR*aQ
	aT = 10000
	aU = base.I32_div_u_s(aS, aT)
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<(uint(h)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(cS)
	aV = aS - aU*aT
	aW = 65535
	aX = 100
	aY = base.I32_div_u_s(aV&aW, aX)
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<(uint(h)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+6)) = uint16(cT)
	cU = int32(*(*uint16)(unsafe.Add(a, uint32((aV-aY*aX)&aW<<(uint(h)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+8)) = uint16(cU)
	e = l1 + 10
a:
	J = e
	K = 0
	goto d
M:
	if uint32(c) <= 9999 {
		goto P
	}
	y = base.I32_div_u_s(c, int32(10000))
	if uint32(c) <= 99999 {
		goto Q
	}
	z = 1
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(y<<(uint(z)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(cA)
	an = c - y*10000
	ao = 65535
	ap = 100
	aq = base.I32_div_u_s(an&ao, ap)
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<(uint(z)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(cB)
	cC = int32(*(*uint16)(unsafe.Add(a, uint32((an-aq*ap)&ao<<(uint(z)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(cC)
	e = l1 + 6
	goto a
P:
	if uint32(c) <= 99 {
		goto R
	}
	ah = c & 65535
	x = base.I32_div_u_s(ah, int32(100))
	if uint32(c) <= 999 {
		goto S
	}
	ai = 1
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(x<<(uint(ai)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(cv)
	cw = int32(*(*uint16)(unsafe.Add(a, uint32((c-x*100)&65535<<(uint(ai)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(cw)
	e = l1 + 4
	goto a
R:
	if !(uint32(c) <= 9) {
		cr = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(cr)
		e = l1 + 2
		goto a
	}
	cq = c | 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cq)
	e = l1 + 1
	goto a
S:
	cs = x | 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cs)
	ct = base.I32_rem_u_s(ah, int32(100))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ct<<1)+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(cu)
	e = l1 + 3
	goto a
Q:
	cx = y | 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cx)
	aj = base.I32_rem_u_s(c, int32(10000))
	ak = 100
	al = base.I32_div_u_s(aj, ak)
	am = 1
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(al<<(uint(am)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(cy)
	cz = int32(*(*uint16)(unsafe.Add(a, uint32((aj-al*ak)&65535<<(uint(am)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+3)) = uint16(cz)
	e = l1 + 5
	goto a
N:
	A = base.I32_div_u_s(c, int32(1000000))
	if !(uint32(c) <= 9999999) {
		n = 1
		cH = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(n)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(cH)
		ay = c - A*1000000
		az = 10000
		aA = base.I32_div_u_s(ay, az)
		cI = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<(uint(n)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(cI)
		aB = ay - aA*az
		aC = 65535
		aD = 100
		aE = base.I32_div_u_s(aB&aC, aD)
		cJ = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<(uint(n)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(cJ)
		cK = int32(*(*uint16)(unsafe.Add(a, uint32((aB-aE*aD)&aC<<(uint(n)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(l1)+6)) = uint16(cK)
		e = l1 + 8
		goto a
	}
	cD = A + 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cD)
	ar = base.I32_rem_u_s(c, int32(1000000))
	as = 10000
	at = base.I32_div_u_s(ar, as)
	B = 1
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(at<<(uint(B)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(cE)
	au = ar - at*as
	av = 65535
	aw = 100
	ax = base.I32_div_u_s(au&av, aw)
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<(uint(B)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+3)) = uint16(cF)
	cG = int32(*(*uint16)(unsafe.Add(a, uint32((au-ax*aw)&av<<(uint(B)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+5)) = uint16(cG)
	e = l1 + 7
	goto a
O:
	cL = C | 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cL)
	aF = base.I32_rem_u_s(c, int32(100000000))
	aG = 1000000
	aH = base.I32_div_u_s(aF, aG)
	o = 1
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<(uint(o)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(cM)
	aI = aF - aH*aG
	aJ = 10000
	aK = base.I32_div_u_s(aI, aJ)
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<(uint(o)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+3)) = uint16(cN)
	aL = aI - aK*aJ
	aM = 65535
	aN = 100
	aO = base.I32_div_u_s(aL&aM, aN)
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<(uint(o)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+5)) = uint16(cO)
	cP = int32(*(*uint16)(unsafe.Add(a, uint32((aL-aO*aN)&aM<<(uint(o)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+7)) = uint16(cP)
	e = l1 + 9
	goto a
l:
	b9 = 10000000000
	ca = base.I64_div_u_s(l3, b9)
	d = base.I32_wrap_i64(ca)
	if uint32(d) <= 999999 {
		goto T
	}
	if uint32(d) <= 99999999 {
		goto U
	}
	I = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto V
	}
	i = 1
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(I<<(uint(i)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(dl)
	bx = d - I*100000000
	by = 1000000
	bz = base.I32_div_u_s(bx, by)
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(bz<<(uint(i)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(dm)
	bA = bx - bz*by
	bB = 10000
	bC = base.I32_div_u_s(bA, bB)
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(bC<<(uint(i)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(dn)
	bD = bA - bC*bB
	bE = 65535
	bF = 100
	bG = base.I32_div_u_s(bD&bE, bF)
	do = int32(*(*uint16)(unsafe.Add(a, uint32(bG<<(uint(i)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+6)) = uint16(do)
	dp = int32(*(*uint16)(unsafe.Add(a, uint32((bD-bG*bF)&bE<<(uint(i)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+8)) = uint16(dp)
	f = l1 + 10
b:
	g = f
	Z = l3 - ca*b9
	goto m
T:
	if uint32(d) <= 9999 {
		goto W
	}
	E = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto X
	}
	F = 1
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(F)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(c5)
	a5 = d - E*10000
	a6 = 65535
	a7 = 100
	a8 = base.I32_div_u_s(a5&a6, a7)
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<(uint(F)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(c6)
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32((a5-a8*a7)&a6<<(uint(F)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(c7)
	f = l1 + 6
	goto b
W:
	if uint32(d) <= 99 {
		goto Y
	}
	aZ = d & 65535
	D = base.I32_div_u_s(aZ, int32(100))
	if uint32(d) <= 999 {
		goto Z
	}
	a0 = 1
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(D<<(uint(a0)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(c0)
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32((d-D*100)&65535<<(uint(a0)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(c1)
	f = l1 + 4
	goto b
Y:
	if !(uint32(d) <= 9) {
		cW = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(cW)
		f = l1 + 2
		goto b
	}
	cV = d | 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cV)
	f = l1 + 1
	goto b
Z:
	cX = D | 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cX)
	cY = base.I32_rem_u_s(aZ, int32(100))
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(cY<<1)+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(cZ)
	f = l1 + 3
	goto b
X:
	c2 = E | 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c2)
	a1 = base.I32_rem_u_s(d, int32(10000))
	a2 = 100
	a3 = base.I32_div_u_s(a1, a2)
	a4 = 1
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<(uint(a4)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(c3)
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32((a1-a3*a2)&65535<<(uint(a4)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+3)) = uint16(c4)
	f = l1 + 5
	goto b
U:
	G = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		p = 1
		dc = int32(*(*uint16)(unsafe.Add(a, uint32(G<<(uint(p)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(dc)
		bg = d - G*1000000
		bh = 10000
		bi = base.I32_div_u_s(bg, bh)
		dd = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<(uint(p)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(dd)
		bj = bg - bi*bh
		bk = 65535
		bl = 100
		bm = base.I32_div_u_s(bj&bk, bl)
		de = int32(*(*uint16)(unsafe.Add(a, uint32(bm<<(uint(p)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(de)
		df = int32(*(*uint16)(unsafe.Add(a, uint32((bj-bm*bl)&bk<<(uint(p)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(l1)+6)) = uint16(df)
		f = l1 + 8
		goto b
	}
	c8 = G + 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c8)
	a9 = base.I32_rem_u_s(d, int32(1000000))
	ba = 10000
	bb = base.I32_div_u_s(a9, ba)
	H = 1
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<(uint(H)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(c9)
	bc = a9 - bb*ba
	bd = 65535
	be = 100
	bf = base.I32_div_u_s(bc&bd, be)
	da = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<(uint(H)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+3)) = uint16(da)
	db = int32(*(*uint16)(unsafe.Add(a, uint32((bc-bf*be)&bd<<(uint(H)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+5)) = uint16(db)
	f = l1 + 7
	goto b
V:
	dg = I | 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(dg)
	bn = base.I32_rem_u_s(d, int32(100000000))
	bo = 1000000
	bp = base.I32_div_u_s(bn, bo)
	q = 1
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<(uint(q)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+1)) = uint16(dh)
	bq = bn - bp*bo
	br = 10000
	bs = base.I32_div_u_s(bq, br)
	di = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<(uint(q)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+3)) = uint16(di)
	bt = bq - bs*br
	bu = 65535
	bv = 100
	bw = base.I32_div_u_s(bt&bu, bv)
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<(uint(q)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+5)) = uint16(dj)
	dk = int32(*(*uint16)(unsafe.Add(a, uint32((bt-bw*bv)&bu<<(uint(q)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+7)) = uint16(dk)
	f = l1 + 9
	goto b
G:
	bV = l2
	bW = 61
	goto L
H:
	bT = L
	ce = l3
	goto J
z:
	b0 = l2
	b1 = 61
	goto E
A:
	bZ = P
	ch = l3
	goto C
s:
	b5 = l2
	b6 = 61
	goto x
t:
	b4 = S
	ck = l3
	goto v
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 61
	Y = l2
	goto e
}
func Fn961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, h, t, F, a0, a1, a2, u, v, ah, G, ai, aj, a3, ak, al int32
	var l, c, n, H, a4, am, an, a5, ao, a6, I, ap, w, e, aq, J int32
	var ar, as, at, au, K, L, o, p, q, av, aw, a7, ax, ay, i, j int32
	var d, x, N, y, r, k, O, az, f, P, g, z, A, a8, a9, ba int32
	var aA, Q, R, bb, S, T, U, B, aB, V, aC, aD, aE, aF, aG, aH int32
	var aI, W, X, Y, aJ, aK, aL, aM, bc, aN, aO, aP, Z, bd, aQ, aR int32
	var aS, aT, be, aU, aa, ab, bf, ac, aV, aW, aX, ad, bg, s, ae, af int32
	var ag, aY, C, D, bh, aZ int32
	E = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l3 == E {
		F = E
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t == 0 {
		F = t
		goto c
	}
	if l0 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	ax = t
	ay = 1
p:
	i = l0
	j = l2
	d = h
	x = ax
	N = ay
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto q
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aO = int32(uint32(aN) >> 3)
	if 7 < uint32(aO-16|(aO+x>>26)) {
		ac = i
		aV = j
		aW = d
		aX = x
		goto e
	}
	aP = d + 1
	Z = aN - 128 | x<<6
	if 0 <= Z {
		aa = Z
		ab = aP
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aQ = bd - 128
	if 63 < uint32(aQ) {
		goto g
	}
	aR = Z << 6
	aS = aQ | aR
	aT = d + 2
	if 0 <= aR {
		aa = aS
		ab = aT
		goto f
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aU = be - 128
	if 63 < uint32(aU) {
		goto g
	}
	aa = aU | aS<<6
	ab = d + 3
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	i = i + 4
	j = j - 1
	d = ab
	N = 0
	goto d
h:
	m.StepsLeft = b
	return -1
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aZ
	goto h
a:
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(bh+40))) = 25
	if C == 0 {
		goto h
	}
	aZ = D
	goto i
b:
	if ag&255 != 0 {
		C = s
		D = af
		goto a
	}
	if s != 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return l2 - ae
e:
	ad = aW - 1
	if aX != 0 {
		C = ac
		D = ad
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	s = ac
	ae = aV
	af = ad
	ag = bg
	goto b
j:
	l = l2
	c = h
	n = ak
	H = al
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto t
	}
	w = l
	e = c
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if e&3|base.B2i32(aq <= 0) != 0 {
		o = w
		p = e
		q = aq
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if (J-16843009|J)&-2139062144 != 0 {
		o = w
		p = e
		q = J
		goto l
	}
	ar = w
	as = e
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 4
	au = ar - at
	K = as + at
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if (L-16843009|L)&-2139062144 == 0 {
		ar = au
		as = K
		goto v
	}
	o = au
	p = K
	q = L
l:
	if 0 < base.I32_extend8_s(q) {
		goto w
	}
	aw = q&255 - 194
	if 50 < uint32(aw) {
		s = l0
		ae = o
		af = p
		ag = q
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aw<<2)+uint32(_consts[11])))
	l = o
	c = p + 1
	n = a7
	H = 0
	goto k
x:
	ak = F
	al = 1
	goto j
o:
	ak = t
	al = 0
	goto j
c:
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+52)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 == 0 {
		goto y
	}
	if l0 == 0 {
		goto x
	}
	ax = F
	ay = E
	goto p
z:
	m.StepsLeft = b - 1
	a3 = Fn1018(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return a3
y:
	if l0 == 0 {
		goto z
	}
	if l2 != 0 {
		goto A
	}
	ai = h
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	m.StepsLeft = b
	return l2
C:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	m.StepsLeft = b
	return v
A:
	u = l0
	v = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(h+v))))
	if ah == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ah & 57343
	G = v + 1
	if l2 != G {
		u = u + 4
		v = G
		goto D
	}
	ai = h + G
	goto B
t:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	am = int32(uint32(a4) >> 3)
	if 7 < uint32(am-16|(n>>26+am)) {
		ac = l0
		aV = l
		aW = c
		aX = n
		goto e
	}
	an = c + 1
	if n&33554432 == 0 {
		I = an
		goto m
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	if -64 <= a5 {
		goto E
	}
	ao = c + 2
	if n&524288 == 0 {
		I = ao
		goto m
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	if -64 <= a6 {
		goto F
	}
	I = c + 3
m:
	ap = 1
	l = l - ap
	c = I
	H = ap
	goto k
E:
	C = l0
	D = c - 1
	goto a
F:
	C = l0
	D = c - 1
	goto a
w:
	av = 1
	w = o - av
	e = p + av
	goto u
q:
	if j != 0 {
		goto G
	}
	aI = d
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aI
	m.StepsLeft = b
	return l2
n:
	aL = aK - 194
	if 50 < uint32(aL) {
		s = W
		ae = X
		af = Y
		ag = aJ
		goto b
	}
	aM = 1
	bc = *(*int32)(unsafe.Add(a, uint32(aL<<2)+uint32(_consts[11])))
	i = W
	j = X
	d = Y + aM
	x = bc
	N = aM
	goto d
G:
	y = i
	r = j
	k = d
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	az = base.I32_extend8_s(O)
	if az <= 0 {
		W = y
		X = r
		Y = k
		aJ = az
		aK = O
		goto n
	}
	if k&3|base.B2i32(uint32(r) < 5) == 0 {
		goto J
	}
	V = y
	aC = r
	aD = k
	aE = O
K:
	*(*int32)(unsafe.Add(a, uint32(V))) = aE
	aF = 1
	aG = aD + aF
	aH = aC - aF
	if aH != 0 {
		y = V + 4
		r = aH
		k = aG
		goto I
	}
	aI = aG
	goto H
J:
	f = y
	P = r
	g = k
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if (z-16843009|z)&-2139062144 != 0 {
		S = f
		T = P
		U = g
		B = z
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z & 255
	A = 4
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	*(*int32)(unsafe.Add(a, uint32(f+A))) = a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = a9
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = ba
	aA = f + 16
	Q = g + A
	R = P - A
	if uint32(A) < uint32(R) {
		f = aA
		P = R
		g = Q
		goto L
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	S = aA
	T = R
	U = Q
	B = bb
M:
	aB = B & 255
	if base.I32_extend8_s(B) <= 0 {
		W = S
		X = T
		Y = U
		aJ = B
		aK = aB
		goto n
	}
	V = S
	aC = T
	aD = U
	aE = aB
	goto K
g:
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(bf+40))) = 25
	aZ = d - 1
	goto i
r:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = aY
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	goto s
}
func Fn1385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bE, d, aq, bF, e, bG, ar, as, bH, bI, at, O, au, bJ, av, bK int32
	var bL, bM, bN, j, aw, ax, P, bO, c, G, bP, bQ, ay, az, bR, bS int32
	var bT, bU, k, bV, q, bW, Q, s, bX, bY, aA, bZ, aB, l, b0, aC int32
	var g, y, aD, aE, t, H, b1, aF, b2, aG, b3, b4, aH, b5, aI, R int32
	var S, T, aJ, aK, aL, aM, b6, U, b7, aN, b8, b9, aO, V, W, X int32
	var aP, aQ, aR, aS, I, z, ca, cb, cc, n, A, u, cd, ce, aT, cf int32
	var aU, o, cg, aV, h, B, aW, aX, v, J, ch, aY, ci, aZ, cj, ck int32
	var a0, cl, a1, Y, Z, aa, a2, a3, a4, a5, cm, ab, cn, a6, co, cp int32
	var a7, ac, ad, ae, a8, a9, ba, bb, K, C, cq, cr, cs, r, af, w int32
	var ct, cu, bc, cv, bd, p, cw, be, i, D, bf, bg, x, L, cx, bh int32
	var cy, bi, cz, cA, bj, cB, bk, ag, ah, ai, bl, bm, bn, bo, cC, aj int32
	var cD, bp, cE, cF, bq, ak, al, am, br, bs, bt, bu, N, E, an, cG int32
	var cH, bv, cI, bw, bx, f, cJ, cK, by, bz, bA, cL, bB, cM, cN, cO int32
	var ao int32
	var bC, bD, ap, F, cP int64
	bE = m.G0
	d = bE - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l2 + 16
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(base.B2i32(bC == -506806140923))
	if bC&-4294967296 != -498216206336 {
		goto w
	}
	P = d + 16
	bO = m.G0
	c = bO - 48
	m.G0 = c
	G = d + 20
	bP = *(*int32)(unsafe.Add(a, uint32(G)))
	bQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bQ != 0 {
		goto x
	}
	ay = 8637704
y:
	F = *(*int64)(unsafe.Add(a, uint32(ay)))
	if F&-4294967296 != -489626271744 {
		goto z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 24
	q = base.I32_wrap_i64(F)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[12])))
	s = *(*int32)(unsafe.Add(a, uint32(Q)+316))
	if s == q {
		goto n
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bX != bY {
		n = q
		A = Q
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if aA&8 != 0 {
		goto A
	}
B:
	if aA&16 != 0 {
		l = q
		goto o
	}
	m.StepsLeft = b - 1
	aB = Fn5955(m, q, l0)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		l = aB
		goto o
	}
	f = 0
a:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	by = f
C:
	m.G0 = c + 48
	if by == 0 {
		ao = 0
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bA = 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + bA
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint32)(unsafe.Add(a, uint32(d)+12)) = uint32(cP)
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cL
	if bz != 0 {
		goto D
	}
	bB = 3
E:
	m.StepsLeft = b - 1
	cM = Fn6867(m, l0, d+bA, bB, l2)
	a = m.M
	b = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	ao = cM
p:
	m.G0 = d + 32
	m.StepsLeft = b
	return ao
w:
	aq = d + 20
	bF = m.G0
	e = bF - 32
	m.G0 = e
	bG = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bG - 16
	bD = *(*int64)(unsafe.Add(a, uint32(ar)))
	if bD&-4294967296 == -498216206336 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	O = Fn6416(m, l0, 1, ar, 25355324)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, e+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = e + 32
	ao = 0
	goto p
H:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	m.StepsLeft = b - 1
	au = Fn5683(m, l0, as, e+28)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		goto I
	}
J:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ax
	if aw == ax {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	goto h
F:
	as = base.I32_wrap_i64(bD)
	bH = *(*int32)(unsafe.Add(a, uint32(as)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	at = *(*int32)(unsafe.Add(a, uint32(bI)))
	if base.B2i32(at == 25515568)|base.B2i32(at == 25515592) != 0 {
		goto H
	}
	goto G
I:
	bJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	ap = *(*int64)(unsafe.Add(a, uint32(bJ-8)))
	if 18446743528248705024 <= uint64(ap) {
		goto K
	}
	av = 0
L:
	switch av {
	case 0, 2:
		j = 8463970
		goto b
	default:
	case 4:
		goto M
	case 6:
		goto N
	case 8:
		goto O
	case 10:
		goto P
	case 12:
		goto Q
	case 13:
		goto R
	case 14:
		goto S
	case 15:
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, e)
	a = m.M
	b = m.StepsLeft
	goto J
O:
	j = 8477382
	goto b
P:
	j = 8534366
	goto b
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ap))))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	j = bN
	goto b
R:
	j = 8411591
	goto b
T:
	j = 8479425
	goto b
S:
	j = 8493787
	goto b
M:
	j = 8480040
	goto b
N:
	j = 8529440
	goto b
K:
	av = base.I32_wrap_i64(int64(uint64(ap)>>32)) & 15
	goto L
x:
	ay = bP
	goto y
z:
	if 18446743528248705024 <= uint64(F) {
		goto U
	}
	az = 0
V:
	switch az {
	case 0, 2:
		k = 8463970
		goto c
	default:
	case 4:
		goto W
	case 6:
		goto X
	case 8:
		goto Y
	case 10:
		goto Z
	case 12:
		goto aa
	case 13:
		goto ab
	case 14:
		goto ac
	case 15:
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8627208
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8499543
	m.StepsLeft = b - 1
	Fn11038(m, l0, 69, c+16, 1)
	a = m.M
	b = m.StepsLeft
	by = 0
	goto C
Y:
	k = 8477382
	goto c
Z:
	k = 8534366
	goto c
aa:
	bR = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(F))))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	k = bU
	goto c
ab:
	k = 8411591
	goto c
ad:
	k = 8479425
	goto c
ac:
	k = 8493787
	goto c
W:
	k = 8480040
	goto c
X:
	k = 8529440
	goto c
U:
	az = base.I32_wrap_i64(int64(uint64(F)>>32)) & 15
	goto V
q:
	*(*int32)(unsafe.Add(a, uint32(P))) = 3
	f = 1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	f = 1
	goto a
g:
	u = *(*int32)(unsafe.Add(a, uint32(A)+2124))
	if n == u {
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cd != ce {
		r = n
		af = A
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if aT&8 != 0 {
		goto ae
	}
af:
	if aT&16 != 0 {
		o = n
		goto r
	}
	m.StepsLeft = b - 1
	aU = Fn5955(m, n, l0)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		o = aU
		goto r
	}
	f = 0
	goto a
A:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bZ&8 != 0 {
		n = q
		A = Q
		goto g
	}
	goto B
o:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if b0&16 != 0 {
		g = s
		goto s
	}
	m.StepsLeft = b - 1
	aC = Fn5955(m, s, l0)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		g = aC
		goto s
	}
	f = 0
	goto a
s:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = 1024
	aE = y & aD
	t = *(*int32)(unsafe.Add(a, uint32(l)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H&aD == 0 {
		goto ag
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if H&64 != 0 {
		goto ah
	}
	U = b6
ai:
	if aE != 0 {
		goto aj
	}
	if t == 0 {
		goto ak
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if y&64 != 0 {
		goto al
	}
	aO = b9
am:
	V = aO
	W = t - 1
	X = U
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aR = base.B2i32(aP == aQ)
	if aP != aQ {
		I = aR
		goto j
	}
	aS = 1
	if W != 0 {
		V = V + 2
		W = W - aS
		X = X + aS
		goto an
	}
	I = aR
j:
	z = I
d:
	if z != 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[12])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	n = cc
	A = cb
	goto g
ag:
	if aE == 0 {
		goto ao
	}
	if t == 0 {
		goto ap
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if y&64 != 0 {
		goto aq
	}
	aH = b4
ar:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if H&64 != 0 {
		goto as
	}
	aI = b5
at:
	R = aI
	S = t - 1
	T = aH
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aL = base.B2i32(aJ == aK)
	if aJ != aK {
		I = aL
		goto j
	}
	aM = 1
	if S != 0 {
		R = R + 2
		S = S - aM
		T = T + aM
		goto au
	}
	I = aL
	goto j
ao:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if H&64 != 0 {
		goto av
	}
	aF = b1
aw:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if y&64 != 0 {
		goto ax
	}
	aG = b2
ay:
	m.StepsLeft = b - 1
	b3 = Fn1011(m, aF, aG, t<<1)
	a = m.M
	b = m.StepsLeft
	z = base.B2i32(b3 == 0)
	goto d
av:
	aF = l + 8
	goto aw
ax:
	aG = g + 8
	goto ay
ap:
	z = 1
	goto d
aq:
	aH = g + 8
	goto ar
as:
	aI = l + 8
	goto at
ah:
	U = l + 8
	goto ai
aj:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if y&64 != 0 {
		goto az
	}
	aN = b7
aA:
	m.StepsLeft = b - 1
	b8 = Fn1011(m, U, aN, t)
	a = m.M
	b = m.StepsLeft
	z = base.B2i32(b8 == 0)
	goto d
az:
	aN = g + 8
	goto aA
ak:
	z = 1
	goto d
al:
	aO = g + 8
	goto am
i:
	w = *(*int32)(unsafe.Add(a, uint32(af)+2128))
	if w != r {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(P))) = 4
	f = 1
	goto a
ae:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if cf&8 != 0 {
		r = n
		af = A
		goto i
	}
	goto af
r:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if cg&16 != 0 {
		h = u
		goto t
	}
	m.StepsLeft = b - 1
	aV = Fn5955(m, u, l0)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		h = aV
		goto t
	}
	f = 0
	goto a
t:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = 1024
	aX = B & aW
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if J&aW == 0 {
		goto aD
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if J&64 != 0 {
		goto aE
	}
	ab = cm
aF:
	if aX != 0 {
		goto aG
	}
	if v == 0 {
		goto aH
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if B&64 != 0 {
		goto aI
	}
	a7 = cp
aJ:
	ac = a7
	ad = v - 1
	ae = ab
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	ba = base.B2i32(a8 == a9)
	if a8 != a9 {
		K = ba
		goto k
	}
	bb = 1
	if ad != 0 {
		ac = ac + 2
		ad = ad - bb
		ae = ae + bb
		goto aK
	}
	K = ba
k:
	C = K
e:
	if C != 0 {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[12])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	r = cs
	af = cr
	goto i
aD:
	if aX == 0 {
		goto aL
	}
	if v == 0 {
		goto aM
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if B&64 != 0 {
		goto aN
	}
	a0 = ck
aO:
	cl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if J&64 != 0 {
		goto aP
	}
	a1 = cl
aQ:
	Y = a1
	Z = v - 1
	aa = a0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	a4 = base.B2i32(a2 == a3)
	if a2 != a3 {
		K = a4
		goto k
	}
	a5 = 1
	if Z != 0 {
		Y = Y + 2
		Z = Z - a5
		aa = aa + a5
		goto aR
	}
	K = a4
	goto k
aL:
	ch = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if J&64 != 0 {
		goto aS
	}
	aY = ch
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if B&64 != 0 {
		goto aU
	}
	aZ = ci
aV:
	m.StepsLeft = b - 1
	cj = Fn1011(m, aY, aZ, v<<1)
	a = m.M
	b = m.StepsLeft
	C = base.B2i32(cj == 0)
	goto e
aS:
	aY = o + 8
	goto aT
aU:
	aZ = h + 8
	goto aV
aM:
	C = 1
	goto e
aN:
	a0 = h + 8
	goto aO
aP:
	a1 = o + 8
	goto aQ
aE:
	ab = o + 8
	goto aF
aG:
	cn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if B&64 != 0 {
		goto aW
	}
	a6 = cn
aX:
	m.StepsLeft = b - 1
	co = Fn1011(m, ab, a6, v)
	a = m.M
	b = m.StepsLeft
	C = base.B2i32(co == 0)
	goto e
aW:
	a6 = h + 8
	goto aX
aH:
	C = 1
	goto e
aI:
	a7 = h + 8
	goto aJ
l:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = an
	cG = *(*int32)(unsafe.Add(a, uint32(G)))
	cH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if cH != 0 {
		goto aY
	}
	bv = 8637704
aZ:
	m.StepsLeft = b - 1
	cI = Fn6542(m, l0, bv, c+32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8627208
	*(*int32)(unsafe.Add(a, uint32(c))) = 8499543
	m.StepsLeft = b - 1
	Fn11038(m, l0, 69, c, 3)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bx
	if bw == bx {
		f = an
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
	f = an
	goto a
aB:
	ct = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ct != cu {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if bc&8 != 0 {
		goto a0
	}
a1:
	if bc&16 != 0 {
		p = r
		goto u
	}
	m.StepsLeft = b - 1
	bd = Fn5955(m, r, l0)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		p = bd
		goto u
	}
	f = 0
	goto a
a0:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if cv&8 != 0 {
		goto l
	}
	goto a1
u:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if cw&16 != 0 {
		i = w
		goto v
	}
	m.StepsLeft = b - 1
	be = Fn5955(m, w, l0)
	a = m.M
	b = m.StepsLeft
	if be != 0 {
		i = be
		goto v
	}
	f = 0
	goto a
v:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = 1024
	bg = D & bf
	x = *(*int32)(unsafe.Add(a, uint32(p)+4))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if L&bf == 0 {
		goto a2
	}
	cC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if L&64 != 0 {
		goto a3
	}
	aj = cC
a4:
	if bg != 0 {
		goto a5
	}
	if x == 0 {
		goto a6
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if D&64 != 0 {
		goto a7
	}
	bq = cF
a8:
	ak = bq
	al = x - 1
	am = aj
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bt = base.B2i32(br == bs)
	if br != bs {
		N = bt
		goto m
	}
	bu = 1
	if al != 0 {
		ak = ak + 2
		al = al - bu
		am = am + bu
		goto a9
	}
	N = bt
m:
	E = N
f:
	if E == 0 {
		goto l
	}
	goto aC
a2:
	if bg == 0 {
		goto ba
	}
	if x == 0 {
		goto bb
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if D&64 != 0 {
		goto bc
	}
	bj = cA
bd:
	cB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if L&64 != 0 {
		goto be
	}
	bk = cB
bf:
	ag = bk
	ah = x - 1
	ai = bj
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bn = base.B2i32(bl == bm)
	if bl != bm {
		N = bn
		goto m
	}
	bo = 1
	if ah != 0 {
		ag = ag + 2
		ah = ah - bo
		ai = ai + bo
		goto bg
	}
	N = bn
	goto m
ba:
	cx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if L&64 != 0 {
		goto bh
	}
	bh = cx
bi:
	cy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if D&64 != 0 {
		goto bj
	}
	bi = cy
bk:
	m.StepsLeft = b - 1
	cz = Fn1011(m, bh, bi, x<<1)
	a = m.M
	b = m.StepsLeft
	E = base.B2i32(cz == 0)
	goto f
bh:
	bh = p + 8
	goto bi
bj:
	bi = i + 8
	goto bk
bb:
	E = 1
	goto f
bc:
	bj = i + 8
	goto bd
be:
	bk = p + 8
	goto bf
a3:
	aj = p + 8
	goto a4
a5:
	cD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if D&64 != 0 {
		goto bl
	}
	bp = cD
bm:
	m.StepsLeft = b - 1
	cE = Fn1011(m, aj, bp, x)
	a = m.M
	b = m.StepsLeft
	E = base.B2i32(cE == 0)
	goto f
bl:
	bp = i + 8
	goto bm
a6:
	E = 1
	goto f
a7:
	bq = i + 8
	goto a8
aY:
	bv = cG
	goto aZ
D:
	bB = bz
	goto E
}
func Fn1757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aT, c, X, Y, Z, d, g, aa, t, ab, u, ac, ad, v, aU int32
	var ae, af, w, x, ag, y, ah, ai, aV, z, f, A, B, C, aj, ak int32
	var D, aW, aX, al, n, E, h, aY, aZ, am, an, o, ao, p, a0, a1 int32
	var ap, aq, F, G, ar, H, as, at, au, av, I, aw, ax, J, ay, K int32
	var L, az, a2, a3, a4, aA, aB, a5, a6, aC, aD, N, aE, aF, a7, aG int32
	var aH, O, P, aI, Q, aJ, aK, aL, aM, R, aN, aO, S, aP, T, U int32
	var aQ, a8, e, i, j, a9, ba, aR, bb, k int32
	var aS, bc, bd, be, V, W, bf, bg, q, r, bh, s, bi, bj, bk, bl int64
	var bm, bn int64
	l = 0
	aT = m.G0
	c = aT - 16
	m.G0 = c
	X = -2
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Y * -1640531527
	if uint32(Z) <= 1 {
		goto i
	}
	d = Z & X
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto k
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aa = base.I32_wrap_i64(aS) & 255
	t = int32(uint32(d) >> (uint(aa) % 32))
	ab = 2
	u = g + t<<(uint(ab)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	ac = 32 - aa
	ad = g + int32(1)<<(uint(ac)%32)<<(uint(ab)%32) + t<<5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		goto l
	}
	if v&-2 != d {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if Y != aU {
		goto c
	}
	bd = *(*int64)(unsafe.Add(a, uint32(c)+8))
	n = g
	s = bd
d:
	E = base.I32_wrap_i64(int64(uint64(s) >> 32))
	h = base.I32_wrap_i64(s)
	if h == 0 {
		am = n
		an = E
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(aY) < 2 {
		o = h
		ao = n
		p = E
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aZ
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = bk
	k = 1
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return k
i:
	d = X
	goto j
f:
	if d == 0 {
		k = l
		goto b
	}
	if o == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a3 == 1 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aC = 32 - a6
	aD = int32(1) << (uint(aC) % 32)
	if ao != 0 {
		goto o
	}
	N = 0
p:
	if uint32(aB+a5) < uint32(int32(uint32(N*3)>>2)) {
		e = o
		i = p
		j = d
		goto a
	}
	aE = 2
	if uint32(aB) < uint32(int32(uint32(N)>>(uint(aE)%32))) {
		goto q
	}
	aF = aD
r:
	m.StepsLeft = b - 1
	a7 = Fn1945(m, l0, aF)
	a = m.M
	b = m.StepsLeft
	if a7 == 2 {
		k = l
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aH = 32 - aG
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = int32(uint32(d) >> (uint(aG) % 32))
	aI = 2
	Q = O + P<<(uint(aI)%32)
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(aJ) < uint32(aI) {
		goto s
	}
	aL = -1
	aM = P
	R = 1
	aN = Q
	aO = aJ
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO | S
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = int32(int64(aL<<(uint(aH)%32))^int64(aL)) & (aM + R)
	U = aP + T<<2
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(S) < uint32(aQ) {
		aM = T
		R = R + S
		aN = U
		aO = aQ
		goto t
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	e = aP + int32(1)<<(uint(32-a8)%32)<<2 + T<<5
	i = U
	j = d
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = bn
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ba
	aR = 1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bb + aR
	k = aR
	goto b
e:
	o = 0
	ao = am
	p = an
	goto f
k:
	am = 0
	an = l
	goto e
l:
	bc = *(*int64)(unsafe.Add(a, uint32(c)+8))
	n = g
	s = bc
	goto d
c:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ae)
	af = -1
	be = *(*int64)(unsafe.Add(a, uint32(c)))
	w = 1
	x = g
	ag = t
	y = v
	ah = u
	ai = ae
	V = aS
	W = be
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai != 0 {
		z = c
		f = x
		q = V
		r = W
		A = 1
		goto g
	}
	if y == 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = y | 1
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = c + 8
	f = aV
	q = bg
	r = W
	A = 0
g:
	B = (w + ag) & int32(int64(af<<(uint(ac)%32))^int64(af))
	C = f + B<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	if f != 0 {
		goto w
	}
	aj = 0
x:
	ak = f + aj<<2 + B<<5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 0 {
		goto y
	}
	al = z
z:
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	bh = *(*int64)(unsafe.Add(a, uint32(al)))
	n = f
	s = bh
	goto d
v:
	bf = *(*int64)(unsafe.Add(a, uint32(c)+8))
	z = c
	f = x
	q = V
	r = bf
	A = 1
	goto g
w:
	aj = int32(1) << (uint(32-base.I32_wrap_i64(q)&255) % 32)
	goto x
h:
	w = w + 1
	x = f
	ag = B
	y = D
	ah = C
	ai = A
	V = q
	W = r
	goto u
y:
	if D&-2 != d {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aW != aX {
		goto h
	}
	al = c + 8
	goto z
m:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	m.StepsLeft = b - 1
	a1 = Fn1945(m, l0, int32(1)<<(uint(32-a0)%32))
	a = m.M
	b = m.StepsLeft
	if a1 == 2 {
		k = l
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aq = 32 - ap
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = int32(uint32(d) >> (uint(ap) % 32))
	ar = 2
	H = F + G<<(uint(ar)%32)
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(as) < uint32(ar) {
		goto A
	}
	au = -1
	av = G
	I = 1
	aw = H
	ax = as
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax | J
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = int32(int64(au<<(uint(aq)%32))^int64(au)) & (av + I)
	L = ay + K<<2
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(J) < uint32(az) {
		av = K
		I = I + J
		aw = L
		ax = az
		goto B
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	e = ay + int32(1)<<(uint(32-a2)%32)<<2 + K<<5
	i = L
	j = d
	goto a
A:
	if F != 0 {
		goto C
	}
	at = 0
D:
	e = F + at<<2 + G<<5
	i = H
	j = d
	goto a
C:
	at = int32(1) << (uint(aq) % 32)
	goto D
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a4 - aA
	e = o
	i = p
	j = d | aA
	goto a
o:
	N = aD
	goto p
q:
	aF = aE << (uint(aC) % 32)
	goto r
s:
	if O != 0 {
		goto E
	}
	aK = 0
F:
	e = O + aK<<2 + P<<5
	i = Q
	j = d
	goto a
E:
	aK = int32(1) << (uint(aH) % 32)
	goto F
}
func Fn2109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ay, b, J, g, K, h, o, L, N, p, r, az, v, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, e, O, k, P, aK, aL, Q, w, x int32
	var y, R, aM, aN, aO, aP, aQ, S, aR, T, U, aS, z, aT, V, aU int32
	var W, q, s, aV, A, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, f int32
	var t, j, X, B, l, Y, a6, a7, Z, C, D, E, aa, a8, a9, ba int32
	var bb, bc, bd, ab, be, ac, bf, F, ad, ae, G, af, bg, ag, ah, bh int32
	var d, ai, bi, bj, aj, ak, bk, bl, bm, bn, bo, al, am, an, bp, u int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, ao, bA, bB, bC, bD, bE int32
	var bF, H, bG, bH, bI, bJ, bK, bL, ap, aq, ar int32
	var as, bM, at, au, I, n, av, bN, i, bO, bP, bQ, aw, bR, ax int64
	ay = m.G0
	b = ay - 112
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(K+48)))
	if as&-4294967296 == -498216206336 {
		goto j
	}
	h = K
k:
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(h+52))))
	if bM<<32 == -541165879296 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8622642
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = base.I32_wrap_i64(as)
	goto k
l:
	at = *(*int64)(unsafe.Add(a, uint32(h+56)))
	if at&-4294967296 == -523986010112 {
		goto m
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+108)) = uint32(at)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -523986010112
	o = 5
	L = b + 80
	N = h + 56
	au = *(*int64)(unsafe.Add(a, uint32(N)))
	if uint64(au) < 18446743571198377984 {
		goto b
	}
	p = base.I32_wrap_i64(au)
	r = p & -1048576
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if az != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(r)+32))
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if aA == 0 {
		goto b
	}
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(aB)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if aC == 1 {
		goto n
	}
o:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[14])))
	m.StepsLeft = c - 1
	Fn3508(m, aH, p, aJ)
	a = m.M
	c = m.StepsLeft
b:
	I = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(N))) = I
	if uint64(I) < 18446743571198377984 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(I)&-1048576)))
	if e == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if O != h {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(o) < uint32(k) {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+196))
	Q = aL + k
	if uint32(Q) < uint32(o) {
		goto d
	}
	w = 6
	x = Q
q:
	if uint32(o) < uint32(k) {
		goto r
	}
	y = k
s:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = y
	if uint32(w) < uint32(x) {
		goto t
	}
	R = w
u:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = R - y
v:
	S = *(*int32)(unsafe.Add(a, uint32(h+48)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = L
	T = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	if l1 != 0 {
		goto w
	}
	U = 8637704
x:
	n = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	aS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	z = *(*int32)(unsafe.Add(a, uint32(aS+32)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	V = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(V-16)))
	W = V + S<<3
	av = *(*int64)(unsafe.Add(a, uint32(W)))
	if uint64(av) < 18446743571198377984 {
		i = n
		goto c
	}
	q = base.I32_wrap_i64(av)
	s = q & -1048576
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if aV != 0 {
		i = n
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	if aW == 0 {
		i = n
		goto c
	}
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(aX)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		i = n
		goto c
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if aY == 1 {
		goto y
	}
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4<<2)+uint32(_consts[14])))
	m.StepsLeft = c - 1
	Fn3508(m, a3, q, a5)
	a = m.M
	c = m.StepsLeft
	bN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	i = bN
c:
	*(*int64)(unsafe.Add(a, uint32(W))) = i
	if uint64(i) < 18446743571198377984 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i)&-1048576)))
	if f == 0 {
		goto e
	}
	t = 1
	j = int32(uint32(aU)>>21) + S
	X = *(*int32)(unsafe.Add(a, uint32(f)+188))
	B = z | t
	if X != B {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(j) < uint32(l) {
		goto A
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	Z = a7 + l
	if uint32(Z) < uint32(j) {
		goto f
	}
	C = j + t
	D = Z
B:
	if uint32(j) < uint32(l) {
		goto C
	}
	E = l
D:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = E
	if uint32(C) < uint32(D) {
		goto E
	}
	aa = C
F:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aa - E
e:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ab = bd + 24
	be = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = be - 1
	*(*int64)(unsafe.Add(a, uint32(ab))) = base.I64_extend_i32_u(ac) | -541165879296
	if ac == 0 {
		goto G
	}
H:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	H = 1
i:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ap = H
	aq = bL
	ar = bK
I:
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	m.G0 = b + 112
	m.StepsLeft = c
	return ap
m:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	ap = 1
	aq = J
	ar = g
	goto I
n:
	aD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+68))
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+172)))
	if aE != aG {
		goto b
	}
	goto o
J:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto v
d:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aM != 1 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if aN != 0 {
		goto a
	}
	if O != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = h
	aP = *(*int32)(unsafe.Add(a, uint32(e)+172))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(aP) < uint32(aQ) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto a
p:
	P = 6
	if uint32(P) < uint32(k) {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+196))
	w = P
	x = aK + k
	goto q
r:
	y = o
	goto s
t:
	R = x
	goto u
K:
	m.StepsLeft = c - 1
	aO = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if aO == 0 {
		goto J
	}
	goto L
w:
	U = l2 + 16
	goto x
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+68))
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+172)))
	if a0 != a2 {
		i = n
		goto c
	}
	goto z
f:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if a8 != 1 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B&-1048576)))
	if a9 != 0 {
		goto g
	}
	if X != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = B
	bb = *(*int32)(unsafe.Add(a, uint32(f)+172))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(bb) < uint32(bc) {
		goto g
	}
	m.StepsLeft = c - 1
	Fn3388(m, f, 21)
	a = m.M
	c = m.StepsLeft
g:
	goto e
A:
	Y = j + t
	if uint32(Y) < uint32(l) {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	C = Y
	D = a6 + l
	goto B
C:
	E = j
	goto D
E:
	aa = D
	goto F
O:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = c - 1
	ba = Fn1126(m, f+160, f+188)
	a = m.M
	c = m.StepsLeft
	if ba == 0 {
		goto O
	}
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	bA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	H = 0
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bO = *(*int64)(unsafe.Add(a, uint32(F+48)))
	*(*uint32)(unsafe.Add(a, uint32(b)+64)) = uint32(bO)
	ad = b + 56
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	bP = *(*int64)(unsafe.Add(a, uint32(F+40)))
	*(*uint32)(unsafe.Add(a, uint32(b)+52)) = uint32(bP)
	ae = b + 44
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	bQ = *(*int64)(unsafe.Add(a, uint32(F+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(bQ)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	m.StepsLeft = c - 1
	G = Fn2110(m, l0, b - -64, b+76)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	if G == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(G) | -498216206336
	ag = b + 8
	ah = b + 40
	bh = m.G0
	d = bh - 80
	m.G0 = d
	ai = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if ai != 0 {
		goto Q
	}
	al = 1
	am = *(*int32)(unsafe.Add(a, uint32(ah)))
	if am == 0 {
		u = al
		goto h
	}
	an = am + 16
	ax = *(*int64)(unsafe.Add(a, uint32(an)))
	if ax&25 != 8 {
		u = al
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(an))) = ax&4294967278 | -541165879280
	m.StepsLeft = c - 1
	bp = Fn1951(m, l0, ah, ag)
	a = m.M
	c = m.StepsLeft
	u = bp
h:
	m.G0 = d + 80
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	ao = 0
	if u == ao {
		H = ao
		goto i
	}
	goto H
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bi
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(ai) | -498216206336
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 44
	aw = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aw
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l0 + 56
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 72
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bj
	bR = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = bR
	ak = d + 16
	m.StepsLeft = c - 1
	bk = Fn5157(m, l0, ak, 8637704, d+24, ak, aj)
	a = m.M
	c = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	u = bk
	goto h
}
func Fn2196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ag, s, t, u, ah, ai, v, w, x, i, aj, y, z, ak, A, B int32
	var C, D, E, F, d, G, H, al, am, I, J, K, j, an, L, N int32
	var ao, k, ap, aq, O, P, ar, as, Q, R, S, l, at, T, U, au int32
	var av, aw, e, V, ax, f, g, W, n, c, h, X, Y, Z, ay, az int32
	var aa, ab, ac, o, aA, ad, ae, p, aK, aB, af, aC, aD, aE, aF, aG int32
	var q, aL, aH, aI, r, aM, aJ int32
	_ = aK
	switch l2 {
	case 0, 1:
		goto a
	case 2:
		goto f
	default:
	}
	if l2 <= 128 {
		goto g
	}
	e = int32(uint32(l2) >> 1)
	V = l2 - e
	ax = e << 2
	f = l0 + ax
	if l2 <= l4 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn2196(m, l0, f, e, l3, l4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2196(m, f, l1, V, l3, l4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2221(m, l0, f, l1, e, V, l3, l4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
f:
	ag = l1 - 4
	s = *(*int32)(unsafe.Add(b, uint32(ag)))
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if base.B2i32(u == 0)|base.B2i32(u != ah) != 0 {
		y = u
		z = ah
		goto b
	}
	ai = 1
	v = s + ai
	w = t + ai
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if i == 0 {
		y = i
		z = x
		goto b
	}
	aj = 1
	if i == x {
		v = v + aj
		w = w + aj
		goto i
	}
	y = i
	z = x
b:
	if 0 <= y-z {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = s
	*(*int32)(unsafe.Add(b, uint32(ag))) = t
	m.StepsLeft = a
	return
g:
	if l0 == l1 {
		goto a
	}
	ak = l0 + 4
	if ak == l1 {
		goto a
	}
	B = ak
	D = l0
	F = 0
	A = B
	C = D
	E = F
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(C)+4))
	G = *(*int32)(unsafe.Add(b, uint32(C)))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if base.B2i32(H == 0)|base.B2i32(H != al) != 0 {
		L = H
		N = al
		goto c
	}
	am = 1
	I = d + am
	J = G + am
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if j == 0 {
		L = j
		N = K
		goto c
	}
	an = 1
	if j == K {
		I = I + an
		J = J + an
		goto k
	}
	L = j
	N = K
c:
	if L-N < 0 {
		goto l
	}
m:
	av = 4
	aw = A + av
	if aw != l1 {
		B = aw
		D = A
		F = E + av
		A = B
		C = D
		E = F
		goto j
	}
	goto a
l:
	ao = G
	k = E
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l0+k+4))) = ao
	if k == 0 {
		au = l0
		goto o
	}
	ap = k - 4
	aq = ap + l0
	O = *(*int32)(unsafe.Add(b, uint32(aq)))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if base.B2i32(P == 0)|base.B2i32(P != ar) != 0 {
		T = P
		U = ar
		goto d
	}
	as = 1
	Q = d + as
	R = O + as
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if l == 0 {
		T = l
		U = S
		goto d
	}
	at = 1
	if l == S {
		Q = Q + at
		R = R + at
		goto p
	}
	T = l
	U = S
d:
	if T-U < 0 {
		ao = O
		k = ap
		goto n
	}
	au = aq + 4
o:
	*(*int32)(unsafe.Add(b, uint32(au))) = d
	goto m
q:
	if aE == W {
		goto a
	}
	aI = h + aD
	r = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = *(*int32)(unsafe.Add(b, uint32(aI+r)))
	*(*int32)(unsafe.Add(b, uint32(aC+r))) = aM
	aJ = r + 4
	if aI+aJ != W {
		r = aJ
		goto r
	}
	goto a
h:
	m.StepsLeft = a - 1
	Fn2220(m, l0, f, e, l3)
	b = m.M
	a = m.StepsLeft
	g = l3 + ax
	m.StepsLeft = a - 1
	Fn2220(m, f, l1, V, g)
	b = m.M
	a = m.StepsLeft
	W = l3 + l2<<2
	n = l0
	c = l3
	h = g
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W != h {
		goto t
	}
	if g == c {
		goto a
	}
	q = 0
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = *(*int32)(unsafe.Add(b, uint32(q+c)))
	*(*int32)(unsafe.Add(b, uint32(n+q))) = aL
	aH = q + 4
	if c+aH != g {
		q = aH
		goto u
	}
	goto a
t:
	X = *(*int32)(unsafe.Add(b, uint32(h)))
	Y = *(*int32)(unsafe.Add(b, uint32(c)))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if base.B2i32(Z == 0)|base.B2i32(Z != ay) != 0 {
		ad = Z
		ae = ay
		goto e
	}
	az = 1
	aa = X + az
	ab = Y + az
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if o == 0 {
		ad = o
		ae = ac
		goto e
	}
	aA = 1
	if o == ac {
		aa = aa + aA
		ab = ab + aA
		goto v
	}
	ad = o
	ae = ac
e:
	p = ad - ae
	aK = base.B2i32(p < 0)
	if p < 0 {
		goto w
	}
	aB = Y
x:
	*(*int32)(unsafe.Add(b, uint32(n))) = aB
	af = 4
	aC = n + af
	aD = int32(uint32(p)>>29) & af
	aE = h + aD
	if p < 0 {
		goto y
	}
	aF = af
z:
	aG = c + aF
	if g != aG {
		n = aC
		c = aG
		h = aE
		goto s
	}
	goto q
w:
	aB = X
	goto x
y:
	aF = 0
	goto z
}
func Fn2220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ac, r, s, t, ad, ae, u, v, w, h, af, x, y, aG, aH, aI int32
	var ag, e, f, z, ah, A, B, C, ai, aj, D, E, F, i, ak, G int32
	var H, I, al, J, K, L, am, an, N, O, P, j, ao, Q, R, ap int32
	var S, aJ, aq, ar, k, as, c, at, d, g, l, T, U, V, au, av int32
	var W, X, Y, n, aw, Z, aa, o, aK, ax, ab, ay, az, aA, aB, aC int32
	var aD, p, aL, aE, q, aM, aF, aN int32
	_ = aK
	switch l2 {
	case 0:
		goto a
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	if l2 <= 8 {
		goto i
	}
	k = int32(uint32(l2) >> 1)
	as = k << 2
	c = l0 + as
	m.StepsLeft = a - 1
	Fn2196(m, l0, c, k, l3, k)
	b = m.M
	a = m.StepsLeft
	at = l2 - k
	m.StepsLeft = a - 1
	Fn2196(m, c, l1, at, l3+as, at)
	b = m.M
	a = m.StepsLeft
	d = l0
	g = c
	l = l3
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == l1 {
		goto k
	}
	T = *(*int32)(unsafe.Add(b, uint32(g)))
	U = *(*int32)(unsafe.Add(b, uint32(d)))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if base.B2i32(V == 0)|base.B2i32(V != au) != 0 {
		Z = V
		aa = au
		goto b
	}
	av = 1
	W = T + av
	X = U + av
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if n == 0 {
		Z = n
		aa = Y
		goto b
	}
	aw = 1
	if n == Y {
		W = W + aw
		X = X + aw
		goto l
	}
	Z = n
	aa = Y
b:
	o = Z - aa
	aK = base.B2i32(o < 0)
	if o < 0 {
		goto m
	}
	ax = U
n:
	*(*int32)(unsafe.Add(b, uint32(l))) = ax
	ab = 4
	ay = l + ab
	az = int32(uint32(o)>>29) & ab
	aA = g + az
	if o < 0 {
		goto o
	}
	aB = ab
p:
	aC = d + aB
	if aC != c {
		d = aC
		g = aA
		l = ay
		goto j
	}
	if l1 == aA {
		goto a
	}
	aD = g + az
	p = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = *(*int32)(unsafe.Add(b, uint32(p+aD)))
	*(*int32)(unsafe.Add(b, uint32(p+ay))) = aL
	aE = p + 4
	if aD+aE != l1 {
		p = aE
		goto q
	}
a:
	m.StepsLeft = a
	return
g:
	aN = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l3))) = aN
	goto a
h:
	ac = l1 - 4
	r = *(*int32)(unsafe.Add(b, uint32(ac)))
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if base.B2i32(t == 0)|base.B2i32(t != ad) != 0 {
		x = t
		y = ad
		goto c
	}
	ae = 1
	u = r + ae
	v = s + ae
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if h == 0 {
		x = h
		y = w
		goto c
	}
	af = 1
	if h == w {
		u = u + af
		v = v + af
		goto r
	}
	x = h
	y = w
c:
	if !(x-y < 0) {
		*(*int32)(unsafe.Add(b, uint32(l3))) = s
		aH = *(*int32)(unsafe.Add(b, uint32(ac)))
		*(*int32)(unsafe.Add(b, uint32(l3)+4)) = aH
		m.StepsLeft = a
		return
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = r
	aG = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = aG
	m.StepsLeft = a
	return
i:
	if l0 == l1 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l3))) = aI
	ag = l0 + 4
	if ag == l1 {
		goto a
	}
	e = l3
	f = ag
	z = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = e + 4
	A = *(*int32)(unsafe.Add(b, uint32(f)))
	B = *(*int32)(unsafe.Add(b, uint32(e)))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if base.B2i32(C == 0)|base.B2i32(C != ai) != 0 {
		G = C
		H = ai
		goto d
	}
	aj = 1
	D = A + aj
	E = B + aj
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if i == 0 {
		G = i
		H = F
		goto d
	}
	ak = 1
	if i == F {
		D = D + ak
		E = E + ak
		goto t
	}
	G = i
	H = F
d:
	if G-H < 0 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(ah))) = A
v:
	aq = 4
	ar = f + aq
	if ar != l1 {
		e = ah
		f = ar
		z = z + aq
		goto s
	}
	goto a
u:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = B
	if l3 == e {
		S = l3
		goto e
	}
	I = z
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = *(*int32)(unsafe.Add(b, uint32(f)))
	J = I + l3
	K = *(*int32)(unsafe.Add(b, uint32(J-4)))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if base.B2i32(L == 0)|base.B2i32(L != am) != 0 {
		Q = L
		R = am
		goto f
	}
	an = 1
	N = al + an
	O = K + an
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if j == 0 {
		Q = j
		R = P
		goto f
	}
	ao = 1
	if j == P {
		N = N + ao
		O = O + ao
		goto x
	}
	Q = j
	R = P
f:
	if 0 <= Q-R {
		S = J
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(J))) = K
	ap = I - 4
	if ap != 0 {
		I = ap
		goto w
	}
	S = l3
e:
	aJ = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(S))) = aJ
	goto v
k:
	if d == c {
		goto a
	}
	q = 0
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = *(*int32)(unsafe.Add(b, uint32(d+q)))
	*(*int32)(unsafe.Add(b, uint32(q+l))) = aM
	aF = q + 4
	if d+aF != c {
		q = aF
		goto y
	}
	goto a
m:
	ax = T
	goto n
o:
	aB = 0
	goto p
}
func Fn2319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bs, c, aL, aM, bt, bu, bv, bw, bx, ab, J, z, aN, A, K, by int32
	var ac, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, f, aO, q, aP, bJ int32
	var bK, aQ, ad, ae, af, aR, bL, bM, bN, bO, bP, bQ, bR, ag, bS, ah int32
	var ai, bT, bU, bV, aS, bW, r, aT, bX, aj, aU, e, B, s, L, bY int32
	var ak, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, N, al, b9, aV, aW int32
	var ca, cb, cc, d, am, cd, ce, aX, cf, aY, aZ, cg, ch, a0, ci, cj int32
	var ck, cl, a1, a2, t, O, cm, an, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, a3, g, cx, u, h, P, cy, ao, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, ap, aq, cJ, C, cK, cL, i, cM, v, j, Q, cN int32
	var ar, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, as, at, cY, D, cZ int32
	var c0, E, R, S, c1, o, a4, au, a5, a6, a7, c2, T, U, av, a8 int32
	var n, F, G, a9, aw, ax, ba, bb, bc, ay, az, bd, be, aA, V, c3 int32
	var bf, aB, bg, c4, W, c5, bh, c6, w, k, X, c7, aC, c8, c9, da int32
	var db, dc, dd, de, df, dg, dh, aD, aE, di, H, dj, dk, p, bi, dl int32
	var dm, dn, aF, do, bj, dp, dq, dr, ds, dt, du, dv, dw, bk, Y, dx int32
	var x, l, Z, dy, aG, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, aH int32
	var aI, dJ, I, dK, dL, bl, bm, dM, aJ, dN, dO, bn, y, dP, dQ, aa int32
	var dR, dS int32
	var bo, dT, bp, bq, aK, br, dU, dV int64
	bs = m.G0
	c = bs - 32
	m.G0 = c
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int64)(unsafe.Add(a, uint32(aL+40)))
	if bo&-4294967296 != -523986010112 {
		goto A
	}
	aM = 24
	dT = *(*int64)(unsafe.Add(a, uint32(aL+aM)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + aM
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(dT)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+1856))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw+32))))
	m.StepsLeft = b - 1
	ab = Fn5545(m, bv, l0, c+20, bx)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto B
	}
C:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	ag = ab
D:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + 36
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bS
	ah = -1
	if ag == 0 {
		aa = ah
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bT = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+56)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+920))
	if bV != 0 {
		goto s
	}
	aS = 0
	bW = m.G0
	r = bW - 16
	m.G0 = r
	m.StepsLeft = b - 1
	aT = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if aT == aS {
		goto E
	}
	e = aT
F:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+124)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 42949672960
	br = 0
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = br
	*(*int64)(unsafe.Add(a, uint32(e))) = br
	*(*uint8)(unsafe.Add(a, uint32(e)+108)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = B
	m.StepsLeft = b - 1
	Fn2303(m, e+100, r+12)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if s == B {
		goto g
	}
	L = s & -1048576
	bY = *(*int32)(unsafe.Add(a, uint32(L)))
	if bY != 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(L)+32))
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)+8))))
	if bZ == 0 {
		goto g
	}
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(b0)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto g
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	if b1 == 1 {
		goto G
	}
H:
	b6 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, b6, s, b8)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = -1
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+108)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = N
	m.StepsLeft = b - 1
	Fn2303(m, e+116, r+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = N
	al = e
I:
	m.G0 = r + 16
	if al == 0 {
		aa = ah
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	aV = *(*int32)(unsafe.Add(a, uint32(b9+56)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+920))
	*(*int32)(unsafe.Add(a, uint32(aV)+920)) = al
	if aW == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	ca = Fn6637(m, aW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ca)
	a = m.M
	b = m.StepsLeft
s:
	cb = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+56)))
	d = *(*int32)(unsafe.Add(a, uint32(cc)+920))
	if d == 0 {
		aa = ah
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cd&16 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	aX = Fn5955(m, am, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aX
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cf
	if aX == 0 {
		goto K
	}
	aY = c + 8
L:
	m.StepsLeft = b - 1
	aZ = Fn5553(m, l0, c+20, aY, l3, l4)
	a = m.M
	b = m.StepsLeft
	if aZ != 1 {
		y = aZ
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if cg == 1 {
		goto M
	}
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a1
	t = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if t == a2 {
		goto h
	}
	O = t & -1048576
	cm = *(*int32)(unsafe.Add(a, uint32(O)))
	if cm != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(O)+32))
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)+8))))
	if cn == 0 {
		goto h
	}
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O+int32(uint32(t)>>6)&16380-192)))))
	if int32(uint32(co)>>(uint(int32(uint32(t)>>3))%32))&1 != 0 {
		goto h
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if cp == 1 {
		goto O
	}
P:
	cu = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(t&-4096)+4)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, cu, t, cw)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = -1
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a1
	g = d + 116
	cx = m.G0
	u = cx - 16
	m.G0 = u
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == a3 {
		goto i
	}
	P = h & -1048576
	cy = *(*int32)(unsafe.Add(a, uint32(P)))
	if cy != 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(P)+32))
	cz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)+8))))
	if cz == 0 {
		goto i
	}
	cA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(cA)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto i
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+16)))
	if cB == 1 {
		goto Q
	}
R:
	cG = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, cG, h, cI)
	a = m.M
	b = m.StepsLeft
i:
	ap = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap == 0 {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap&-1048576)))
	if aq == 0 {
		goto t
	}
	if h != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, aq, aq+32, u+8, 28)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = u + 16
	i = d + 100
	cM = m.G0
	v = cM - 16
	m.G0 = v
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto j
	}
	Q = j & -1048576
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cN != 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	cO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)+8))))
	if cO == 0 {
		goto j
	}
	cP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(cP)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto j
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	if cQ == 1 {
		goto U
	}
V:
	cV = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, cV, j, cX)
	a = m.M
	b = m.StepsLeft
j:
	as = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as == 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(as&-1048576)))
	if at == 0 {
		goto u
	}
	if j != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	m.StepsLeft = b - 1
	Fn1422(m, at, at+32, v+8, 28)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = v + 16
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(R) < uint32(E) {
		goto Y
	}
	aB = E
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB
	if aB != 0 {
		goto aa
	}
	bg = 0
	c4 = m.G0
	W = c4 - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(W))) = bg
	m.StepsLeft = b - 1
	c5 = Fn10873(m, 8584077, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = c5
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ag = base.I32_wrap_i64(bo)
	goto D
B:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = -502511173632
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(ab) | bp
	z = 3
	aN = J + 40
	bq = *(*int64)(unsafe.Add(a, uint32(aN)))
	if uint64(bq) < uint64(bp) {
		goto k
	}
	A = base.I32_wrap_i64(bq)
	K = A & -1048576
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if by != 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(K)+32))
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)+8))))
	if bz == 0 {
		goto k
	}
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(A)>>6)&16380-192)))))
	if int32(uint32(bA)>>(uint(int32(uint32(A)>>3))%32))&1 != 0 {
		goto k
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	if bB == 1 {
		goto ab
	}
ac:
	bG = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, bG, A, bI)
	a = m.M
	b = m.StepsLeft
k:
	aK = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(aN))) = aK
	if uint64(aK) < 18446743571198377984 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aK)&-1048576)))
	if f == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if aO != J {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(z) < uint32(q) {
		goto ad
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aQ = bK + q
	if uint32(aQ) < uint32(z) {
		goto p
	}
	ad = 4
	ae = aQ
ae:
	if uint32(z) < uint32(q) {
		goto af
	}
	af = q
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = af
	if uint32(ad) < uint32(ae) {
		goto ah
	}
	aR = ad
ai:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aR - af
aj:
	goto C
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+68))
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE+172)))
	if bD != bF {
		goto k
	}
	goto ac
ak:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto aj
p:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if bL != 1 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J&-1048576)))
	if bM != 0 {
		goto d
	}
	if aO != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = J
	bO = *(*int32)(unsafe.Add(a, uint32(f)+172))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(bO) < uint32(bP) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto d
ad:
	aP = 4
	if uint32(aP) < uint32(q) {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ad = aP
	ae = bJ + q
	goto ae
af:
	af = z
	goto ag
ah:
	aR = ae
	goto ai
al:
	m.StepsLeft = b - 1
	bN = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if bN == 0 {
		goto ak
	}
	goto am
o:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	m.G0 = c + 32
	m.StepsLeft = b
	return aa
E:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aj = 0
	m.StepsLeft = b - 1
	aU = Fn5610(m, bX, aj, 128, aj, l0)
	a = m.M
	b = m.StepsLeft
	if aU == aj {
		al = aS
		goto I
	}
	e = aU
	goto F
G:
	b2 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+68))
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+172)))
	if b3 != b5 {
		goto g
	}
	goto H
a:
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
	aa = y
	goto o
K:
	y = -1
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 24
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ce
	aY = c + 8
	goto L
v:
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(bn)
	y = bn
	goto a
M:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(a0)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if ch != ck {
		goto v
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(a0+33))))
	if cl&1 == 0 {
		goto v
	}
	goto N
O:
	cq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+68))
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs+172)))
	if cr != ct {
		goto h
	}
	goto P
Q:
	cC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+68))
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE+172)))
	if cD != cF {
		goto i
	}
	goto R
t:
	if h == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if C == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(C)+273)))
	if cK != 1 {
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(C)+60))
	if g == cL {
		goto an
	}
	m.StepsLeft = b - 1
	Fn1413(m, C+32, u+12)
	a = m.M
	b = m.StepsLeft
	goto b
S:
	cJ = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if cJ != 0 {
		goto b
	}
	goto T
an:
	*(*int32)(unsafe.Add(a, uint32(C)+60)) = 0
	goto b
U:
	cR = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+68))
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT+172)))
	if cS != cU {
		goto j
	}
	goto V
u:
	if j == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if D == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+273)))
	if cZ != 1 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(D)+60))
	if i == c0 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn1413(m, D+32, v+12)
	a = m.M
	b = m.StepsLeft
	goto c
W:
	cY = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if cY != 0 {
		goto c
	}
	goto X
ao:
	*(*int32)(unsafe.Add(a, uint32(D)+60)) = 0
	goto c
aa:
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bl
	bm = E << 3
	if bm != 0 {
		goto ap
	}
aq:
	aJ = 1
	dN = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if dN != aJ {
		y = aJ
		goto a
	}
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(dO)
	y = aJ
	goto a
ar:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bh
	c6 = m.G0
	w = c6 - 16
	m.G0 = w
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == bh {
		goto l
	}
	X = k & -1048576
	c7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if c7 != 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(X)+32))
	c8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC)+8))))
	if c8 == 0 {
		goto l
	}
	c9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(c9)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto l
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	if da == 1 {
		goto as
	}
at:
	df = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, df, k, dh)
	a = m.M
	b = m.StepsLeft
l:
	aD = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD == 0 {
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD&-1048576)))
	if aE == 0 {
		goto w
	}
	if k != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	m.StepsLeft = b - 1
	Fn1422(m, aE, aE+32, w+8, 28)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = w + 16
	p = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if p == 0 {
		goto m
	}
	bi = p & -1048576
	dl = *(*int32)(unsafe.Add(a, uint32(bi)))
	if dl != 0 {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bi)+32))
	dn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dm)+8))))
	if dn == 0 {
		goto m
	}
	aF = p & -1048576
	do = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF|int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(do)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aF)+32))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+16)))
	if dp == 1 {
		goto aw
	}
ax:
	du = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, du, p, dw)
	a = m.M
	b = m.StepsLeft
m:
	bk = -1
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = bk
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Y
	dx = m.G0
	x = dx - 16
	m.G0 = x
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == Y {
		goto n
	}
	Z = l & -1048576
	dy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dy != 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	dz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)+8))))
	if dz == 0 {
		goto n
	}
	dA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(dA)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto n
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	if dB == 1 {
		goto ay
	}
az:
	dG = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, dG, l, dI)
	a = m.M
	b = m.StepsLeft
n:
	aH = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH == 0 {
		goto x
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH&-1048576)))
	if aI == 0 {
		goto x
	}
	if l != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, aI, aI+32, x+8, 28)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = x + 16
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = 0
	y = bk
	goto a
Y:
	S = E - R
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(c1-R) < uint32(S) {
		goto aC
	}
	bf = R
aD:
	aB = bf + S
	goto Z
aC:
	o = d + 8
	if S != 1 {
		goto aE
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if T == d+20 {
		n = T
		F = 16
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if U == 0 {
		n = T
		F = 1
		goto q
	}
	if 134217727 < uint32(U) {
		goto aF
	}
	av = 1
	a8 = U << 4
	n = T
	F = U<<(uint(av)%32) | base.B2i32(7 < uint32(av<<(uint(0-base.I32_clz(a8-av))%32)-a8))
q:
	m.StepsLeft = b - 1
	G = Fn1061(m, F<<3)
	a = m.M
	b = m.StepsLeft
	if d+20 == n {
		goto aG
	}
	if G == 0 {
		goto aH
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bc != 0 {
		goto aI
	}
aJ:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	aA = 1
z:
	V = aA
r:
	if V == 0 {
		goto ar
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bf = c3
	goto aD
aE:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	au = S + a4
	if base.B2i32(uint32(au) < uint32(a4))|base.B2i32(134217727 < uint32(au)) != 0 {
		aA = 0
		goto z
	}
	a5 = 0
	a6 = 3
	a7 = (a5 - base.I32_clz(au<<(uint(a6)%32)-1)) & 31
	if uint32(a7) < uint32(a6) {
		aA = a5
		goto z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(o)))
	n = c2
	F = int32(uint32(int32(1)<<(uint(a7)%32)) >> 3)
	goto q
aF:
	V = 0
	goto r
aG:
	if G == 0 {
		goto aK
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a9 == 0 {
		goto y
	}
	aw = G
	ax = n
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = dU
	ba = 8
	bb = ax + ba
	if uint32(bb) < uint32(n+a9<<3) {
		aw = aw + ba
		ax = bb
		goto aL
	}
	goto y
aK:
	V = 0
	goto r
aH:
	V = 0
	goto r
aI:
	ay = G
	az = n
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = dV
	bd = 8
	be = az + bd
	if uint32(be) < uint32(n+bc<<3) {
		ay = ay + bd
		az = be
		goto aM
	}
	goto aJ
as:
	db = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+68))
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd+172)))
	if dc != de {
		goto l
	}
	goto at
w:
	if k == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if H == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(H)+273)))
	if dj != 1 {
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if i == dk {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn1413(m, H+32, w+12)
	a = m.M
	b = m.StepsLeft
	goto e
au:
	di = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if di != 0 {
		goto e
	}
	goto av
aN:
	*(*int32)(unsafe.Add(a, uint32(H)+60)) = 0
	goto e
aw:
	dq = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+68))
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds+172)))
	if dr != dt {
		goto m
	}
	goto ax
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+68))
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE+172)))
	if dD != dF {
		goto n
	}
	goto az
x:
	if l == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if I == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = g
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(I)+273)))
	if dK != 1 {
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, uint32(I)+60))
	if g == dL {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn1413(m, I+32, x+12)
	a = m.M
	b = m.StepsLeft
	goto f
aA:
	dJ = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if dJ != 0 {
		goto f
	}
	goto aB
aO:
	*(*int32)(unsafe.Add(a, uint32(I)+60)) = 0
	goto f
ap:
	dM = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	base.MemoryCopy(m, bl, dM, bm)
	goto aq
}
func Fn2370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var aj uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ak, d, al, H, q, h, I, J, am, K, an, r, c, s, ao int32
	var k, L, t, N, O, P, ap, aq, ar, as, Q, R, S, l, T, u int32
	var at, n, au, i, v, av, U, aw, ax, ay, e, V, W, az, w, aA int32
	var X, x, y, aB, z, Y, aC, aD, Z, f, aa, aE, aF, aG, aH, aI int32
	var aJ, aK, o, aL, aM, A, aN, aO, ab, aP, aQ, aR, g, ac, ad, aS int32
	var B, aT, ae, C, D, aU, af, E, aV, aW, aX, aY, aZ, a0, a1, ag int32
	var a2, j int32
	var F, ah, ai, a3, G int64
	p = 0
	ak = m.G0
	d = ak - 48
	m.G0 = d
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	ah = F & -4294967296
	if ah == -498216206336 {
		goto d
	}
	if ah == -485331304448 {
		goto j
	}
k:
	H = 0
	m.StepsLeft = b - 1
	q = Fn6416(m, l0, H, l2, 25355324)
	a = m.M
	b = m.StepsLeft
	if q == H {
		j = p
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	m.StepsLeft = b - 1
	Fn11038(m, l0, 28, d, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	j = p
a:
	m.G0 = d + 48
	m.StepsLeft = b
	return j
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if base.B2i32(ai&-4294967296 != -523986010112)&base.B2i32(ai&4294967295 != 0) == 0 {
		goto l
	}
	G = F
m:
	if G&-4294967296 == -498216206336 {
		goto n
	}
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(a1+16)))
	m.StepsLeft = b - 1
	Fn2376(m, ag, l2, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a2 = Fn2377(m, ag+32, l2, l2, l3)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		j = 1
		goto a
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto a
j:
	al = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(F))+4))
	if al != -2 {
		goto d
	}
	goto k
p:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	j = p
	goto a
l:
	I = h & -1048576
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(h-8)))
	K = am & -4
r:
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	r = 0
	m.StepsLeft = b - 1
	c = Fn3408(m, an+996, 88, base.B2i32(J != r), r)
	a = m.M
	b = m.StepsLeft
	if c == r {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ao = m.G0
	k = ao - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = 25394716
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	L = c + 12
	if h == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = L
	m.StepsLeft = b - 1
	Fn1422(m, t, t+128, k+12, 20)
	a = m.M
	b = m.StepsLeft
e:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = N
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(O)
	P = c + 20
	ap = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if O<<(uint(ap)%32)&12 != 0 {
		goto s
	}
t:
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if ar != 0 {
		goto u
	}
	R = 1740
v:
	S = R + s
	l = *(*int32)(unsafe.Add(a, uint32(S)))
	if l == 0 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(u&-2)+4)) = u&1 | c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
x:
	*(*int32)(unsafe.Add(a, uint32(S))) = c
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = 25394624
	at = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 30
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = n
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 8
	*(*int32)(unsafe.Add(a, uint32(c))) = 25394572
	*(*int64)(unsafe.Add(a, uint32(h+16))) = base.I64_extend_i32_u(c)
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	G = a3
	goto m
q:
	K = I + 32
	goto r
s:
	aq = 2
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P))), uint32(aq))
	goto t
u:
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if as&255 != 0 {
		goto y
	}
	Q = 1744
z:
	R = Q
	goto v
y:
	Q = 1748
	goto z
w:
	T = c | 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	goto x
n:
	i = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = i
	v = base.I32_wrap_i64(G)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = av
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	if ay&16 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(U&-1048576)+32))
	V = *(*int32)(unsafe.Add(a, uint32(e)+2328))
	W = *(*int32)(unsafe.Add(a, uint32(e)+2332))
	if uint32(V) < uint32(W) {
		goto A
	}
	w = W << 1
	if 8192 < uint32(w) {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+2324))
	X = 8
	if uint32(w) <= uint32(X) {
		goto B
	}
	x = w
C:
	m.StepsLeft = b - 1
	y = Fn1064(m, aA, x<<2)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2324)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+2332)) = x
	aB = *(*int32)(unsafe.Add(a, uint32(e)+2328))
	z = aB
	Y = y
D:
	*(*int32)(unsafe.Add(a, uint32(e)+2328)) = z + 1
	*(*int32)(unsafe.Add(a, uint32(Y+z<<2))) = v
f:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if Z == 0 {
		goto h
	}
	f = Z
E:
	aj++
	if aj&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if aE&48 != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG != 25437567 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+672))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aI == aK {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if o == 0 {
		goto h
	}
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	if aL&1 != 0 {
		goto F
	}
	A = o
G:
	if A != 0 {
		f = A
		goto E
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aN
c:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	goto o
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+576))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32, int32))(m, l0, d+44)
	a = m.M
	b = m.StepsLeft
	goto f
A:
	az = *(*int32)(unsafe.Add(a, uint32(e)+2324))
	z = V
	Y = az
	goto D
B:
	x = X
	goto C
b:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(ab)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+4)))
	if aR&16 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(ab&-1048576)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+2328))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+2332))
	if uint32(ac) < uint32(ad) {
		goto H
	}
	B = ad << 1
	if 8192 < uint32(B) {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+2324))
	ae = 8
	if uint32(B) <= uint32(ae) {
		goto I
	}
	C = B
J:
	m.StepsLeft = b - 1
	D = Fn1064(m, aT, C<<2)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+2324)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+2332)) = C
	aU = *(*int32)(unsafe.Add(a, uint32(g)+2328))
	af = D
	E = aU
K:
	*(*int32)(unsafe.Add(a, uint32(g)+2328)) = E + 1
	*(*int32)(unsafe.Add(a, uint32(af+E<<2))) = f
	goto c
F:
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	A = aM & -8
	goto G
i:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+576))
	m.StepsLeft = b - 1
	m.T0[aW].(func(*base.Module, int32, int32))(m, l0, d+32)
	a = m.M
	b = m.StepsLeft
	goto c
H:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+2324))
	af = aS
	E = ac
	goto K
I:
	C = ae
	goto J
}
func Fn2389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ak uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, al, d, am, H, q, h, I, J, an, K, ao, r, c, s, ap int32
	var k, L, t, N, O, P, aq, ar, as, at, Q, R, S, l, T, u int32
	var au, n, av, i, v, aw, U, ax, ay, az, e, V, W, aA, w, aB int32
	var X, x, y, aC, z, Y, aD, aE, Z, f, aa, aF, aG, aH, aI, aJ int32
	var aK, aL, o, aM, aN, A, aO, aP, ab, aQ, aR, aS, g, ac, ad, aT int32
	var B, aU, ae, C, D, aV, af, E, aW, aX, aY, aZ, a0, a1, a2, ag int32
	var ah, a3, j int32
	var F, ai, aj, a4, G int64
	p = 0
	al = m.G0
	d = al - 48
	m.G0 = d
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	ai = F & -4294967296
	if ai == -498216206336 {
		goto d
	}
	if ai == -485331304448 {
		goto j
	}
k:
	H = 0
	m.StepsLeft = b - 1
	q = Fn6416(m, l0, H, l2, 25355324)
	a = m.M
	b = m.StepsLeft
	if q == H {
		j = p
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	m.StepsLeft = b - 1
	Fn11038(m, l0, 29, d, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	j = p
a:
	m.G0 = d + 48
	m.StepsLeft = b
	return j
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if base.B2i32(aj&-4294967296 != -523986010112)&base.B2i32(aj&4294967295 != 0) == 0 {
		goto l
	}
	G = F
m:
	if G&-4294967296 == -498216206336 {
		goto n
	}
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(a2+16)))
	ah = 25394784
	m.StepsLeft = b - 1
	Fn2376(m, ag, l2, ah)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a3 = Fn2377(m, ag+32, l2, l2, ah)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		j = 1
		goto a
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto a
j:
	am = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(F))+4))
	if am != -2 {
		goto d
	}
	goto k
p:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	j = p
	goto a
l:
	I = h & -1048576
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(h-8)))
	K = an & -4
r:
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	r = 0
	m.StepsLeft = b - 1
	c = Fn3408(m, ao+996, 88, base.B2i32(J != r), r)
	a = m.M
	b = m.StepsLeft
	if c == r {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ap = m.G0
	k = ap - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = 25394716
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	L = c + 12
	if h == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = L
	m.StepsLeft = b - 1
	Fn1422(m, t, t+128, k+12, 20)
	a = m.M
	b = m.StepsLeft
e:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = N
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(O)
	P = c + 20
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if O<<(uint(aq)%32)&12 != 0 {
		goto s
	}
t:
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if as != 0 {
		goto u
	}
	R = 1740
v:
	S = R + s
	l = *(*int32)(unsafe.Add(a, uint32(S)))
	if l == 0 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(u&-2)+4)) = u&1 | c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
x:
	*(*int32)(unsafe.Add(a, uint32(S))) = c
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = 25394624
	au = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 30
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = n
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = av
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 8
	*(*int32)(unsafe.Add(a, uint32(c))) = 25394572
	*(*int64)(unsafe.Add(a, uint32(h+16))) = base.I64_extend_i32_u(c)
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	G = a4
	goto m
q:
	K = I + 32
	goto r
s:
	ar = 2
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P))), uint32(ar))
	goto t
u:
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if at&255 != 0 {
		goto y
	}
	Q = 1744
z:
	R = Q
	goto v
y:
	Q = 1748
	goto z
w:
	T = c | 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	goto x
n:
	i = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = i
	v = base.I32_wrap_i64(G)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aw
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	if az&16 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(U&-1048576)+32))
	V = *(*int32)(unsafe.Add(a, uint32(e)+2328))
	W = *(*int32)(unsafe.Add(a, uint32(e)+2332))
	if uint32(V) < uint32(W) {
		goto A
	}
	w = W << 1
	if 8192 < uint32(w) {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+2324))
	X = 8
	if uint32(w) <= uint32(X) {
		goto B
	}
	x = w
C:
	m.StepsLeft = b - 1
	y = Fn1064(m, aB, x<<2)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2324)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+2332)) = x
	aC = *(*int32)(unsafe.Add(a, uint32(e)+2328))
	z = aC
	Y = y
D:
	*(*int32)(unsafe.Add(a, uint32(e)+2328)) = z + 1
	*(*int32)(unsafe.Add(a, uint32(Y+z<<2))) = v
f:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if Z == 0 {
		goto h
	}
	f = Z
E:
	ak++
	if ak&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if aF&48 != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aH != 25437567 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+672))
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aJ == aL {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if o == 0 {
		goto h
	}
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	if aM&1 != 0 {
		goto F
	}
	A = o
G:
	if A != 0 {
		f = A
		goto E
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aO
c:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	goto o
g:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+576))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32, int32))(m, l0, d+44)
	a = m.M
	b = m.StepsLeft
	goto f
A:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+2324))
	z = V
	Y = aA
	goto D
B:
	x = X
	goto C
b:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+4)))
	if aS&16 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(ab&-1048576)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+2328))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+2332))
	if uint32(ac) < uint32(ad) {
		goto H
	}
	B = ad << 1
	if 8192 < uint32(B) {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+2324))
	ae = 8
	if uint32(B) <= uint32(ae) {
		goto I
	}
	C = B
J:
	m.StepsLeft = b - 1
	D = Fn1064(m, aU, C<<2)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+2324)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+2332)) = C
	aV = *(*int32)(unsafe.Add(a, uint32(g)+2328))
	af = D
	E = aV
K:
	*(*int32)(unsafe.Add(a, uint32(g)+2328)) = E + 1
	*(*int32)(unsafe.Add(a, uint32(af+E<<2))) = f
	goto c
F:
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	A = aN & -8
	goto G
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+576))
	m.StepsLeft = b - 1
	m.T0[aX].(func(*base.Module, int32, int32))(m, l0, d+32)
	a = m.M
	b = m.StepsLeft
	goto c
H:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+2324))
	af = aT
	E = ac
	goto K
I:
	C = ae
	goto J
}
func Fn2464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aP, c, g, h, T, n, U, o, V, W, p, aQ, aR, aS, X int32
	var q, Y, r, s, Z, aa, aT, e, t, u, v, w, ab, ac, x, aU int32
	var aV, ad, aW, y, ae, af, aX, aY, ag, aZ, a0, ah, ai, z, a1, A int32
	var aj, B, ak, al, am, an, C, ao, ap, D, aq, E, F, ar, a2, G int32
	var as, a3, a4, at, a5, a6, au, av, a7, a8, aw, ax, a9, H, ay, az int32
	var ba, aA, aB, I, bb, J, aC, K, aD, aE, aF, aG, L, aH, aI, N int32
	var aJ, O, P, aK, bc, Q, aL, i, bd, aM, be, bf, aN, bg, d int32
	var aO, bh, bi, bj, R, S, bk, bl, j, k, bm, f int64
	l = 0
	aP = m.G0
	c = aP - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(g) < 2 {
		d = l
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint32(aW) {
		goto d
	}
	d = l
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bf
	aN = 1
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bg + aN
	d = aN
	goto a
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a3 == 1 {
		goto j
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aw = 32 - a8
	ax = int32(1) << (uint(aw) % 32)
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a9 != 0 {
		goto k
	}
	H = au
l:
	if uint32(av+a7) < uint32(int32(uint32(H*3)>>2)) {
		i = y
		goto b
	}
	ay = 2
	if uint32(av) < uint32(int32(uint32(H)>>(uint(ay)%32))) {
		goto m
	}
	az = ax
n:
	m.StepsLeft = b - 1
	ba = Fn2497(m, l0, az, 1)
	a = m.M
	b = m.StepsLeft
	if ba == 2 {
		d = au
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aB = 32 - aA
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = int32(uint32(bb) >> (uint(aA) % 32))
	aC = 2
	K = I + J<<(uint(aC)%32)
	aD = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(aD) < uint32(aC) {
		goto o
	}
	aF = -1
	aG = K
	L = 1
	aH = J
	aI = aD
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI | N
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = int32(int64(aF<<(uint(aB)%32))^int64(aF)) & (L + aH)
	P = aJ + O<<2
	aK = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(N) < uint32(aK) {
		aG = P
		L = L + N
		aH = O
		aI = aK
		goto p
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	Q = P
	aL = aJ + int32(1)<<(uint(32-bc)%32)<<2 + O<<3
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL
	i = Q
	goto b
d:
	ag = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	m.StepsLeft = b - 1
	a0 = Fn2497(m, l0, ag<<(uint(32-aZ)%32), ag)
	a = m.M
	b = m.StepsLeft
	if a0 == 2 {
		d = 0
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	ai = 32 - ah
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = int32(uint32(a1) >> (uint(ah) % 32))
	aj = 2
	B = z + A<<(uint(aj)%32)
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(ak) < uint32(aj) {
		goto r
	}
	am = -1
	an = B
	C = 1
	ao = A
	ap = ak
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ap | D
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = int32(int64(am<<(uint(ai)%32))^int64(am)) & (C + ao)
	F = aq + E<<2
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(D) < uint32(ar) {
		an = F
		C = C + D
		ao = E
		ap = ar
		goto s
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	G = F
	as = aq + int32(1)<<(uint(32-a2)%32)<<2 + E<<3
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	i = G
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(l1))) = f
	y = base.I32_wrap_i64(int64(uint64(f) >> 32))
	ae = base.I32_wrap_i64(f)
	if ae != 0 {
		goto u
	}
v:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aY) <= 1 {
		goto w
	}
	if ae != 0 {
		goto i
	}
	goto d
h:
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	T = base.I32_wrap_i64(aO) & 255
	n = int32(uint32(g) >> (uint(T) % 32))
	U = 2
	o = h + n<<(uint(U)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	V = 32 - T
	W = h + int32(1)<<(uint(V)%32)<<(uint(U)%32) + n<<3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto x
	}
	if p&-2 != g {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(W)))
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aQ != aR {
		goto e
	}
	bi = *(*int64)(unsafe.Add(a, uint32(c)+8))
	f = bi
	goto c
x:
	bh = *(*int64)(unsafe.Add(a, uint32(c)+8))
	f = bh
	goto c
e:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aS)
	X = -1
	bj = *(*int64)(unsafe.Add(a, uint32(c)))
	q = h
	Y = n
	r = 1
	s = p
	Z = o
	aa = l
	R = aO
	S = bj
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa != 0 {
		e = q
		t = c
		j = R
		k = S
		u = 1
		goto f
	}
	if s == 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = s | 1
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = aT
	t = c + 8
	j = bl
	k = S
	u = 0
f:
	v = (Y + r) & int32(int64(X<<(uint(V)%32))^int64(X))
	w = e + v<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	if e != 0 {
		goto A
	}
	ab = 0
B:
	ac = e + ab<<2 + v<<3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != 0 {
		goto C
	}
	ad = t
D:
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	bm = *(*int64)(unsafe.Add(a, uint32(ad)))
	f = bm
	goto c
z:
	bk = *(*int64)(unsafe.Add(a, uint32(c)+8))
	e = q
	t = c
	j = R
	k = bk
	u = 1
	goto f
A:
	ab = int32(1) << (uint(32-base.I32_wrap_i64(j)&255) % 32)
	goto B
g:
	q = e
	Y = v
	r = r + 1
	s = x
	Z = w
	aa = u
	R = j
	S = k
	goto y
C:
	if x&-2 != g {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aU != aV {
		goto g
	}
	ad = c + 8
	goto D
u:
	af = 1
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(af) < uint32(aX) {
		d = af
		goto a
	}
	goto v
w:
	d = 0
	goto a
r:
	if z != 0 {
		goto E
	}
	al = 0
F:
	G = B
	as = z + al<<2 + A<<3
	goto t
E:
	al = int32(1) << (uint(ai) % 32)
	goto F
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a4 - at
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a5 | at
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = a6
	goto b
k:
	H = ax
	goto l
m:
	az = ay << (uint(aw) % 32)
	goto n
o:
	if I != 0 {
		goto G
	}
	aE = 0
H:
	Q = K
	aL = I + aE<<2 + J<<3
	goto q
G:
	aE = int32(1) << (uint(aB) % 32)
	goto H
}
func Fn2651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, j, al, am, an, n, ao, ap, aq, ar, d, w, o, J, as, i int32
	var p, x, K, at, L, au, av, N, aw, ax, ay, az, aA, O, aB, aC int32
	var aD, P, aE, aF, aG, Q, y, aH, aI, q, R, aJ, aK, S, aL, aM int32
	var aN, c, f, z, T, U, V, g, A, r, aO, aP, aQ, W, B, C int32
	var aR, aS, aT, X, aU, aV, aW, D, aX, aY, Y, s, Z, aa, aZ, ab int32
	var ac, E, ad, F, G, ae, af, e, a0, a1, H, a2, I, a3, a4, a5 int32
	var a6, a7, k, a8, a9, ba, bb, bc, ag, l, h, ah, bd, be, bf, ai int32
	var bg, bh, aj, ak, bi, t, bj, bk, u, bl, bm, bn, bo int32
	var bp, bq int64
	v = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = v + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+928))
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(v) < uint32(al) {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bm = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(bn)+73)) = uint8(bo)
	m.StepsLeft = b
	return 0
k:
	bk = m.G0
	u = bk - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(u))) = x
	m.StepsLeft = b - 1
	bl = Fn10873(m, 8584077, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = bl
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bi = m.G0
	t = bi - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(t))) = w
	m.StepsLeft = b - 1
	bj = Fn10873(m, 8584077, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = bj
	base.Wasm_trap_unreachable()
	for {
	}
i:
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am+v<<2)))
	n = an & 268435455
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(ao) <= uint32(n) {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(ap) <= uint32(n) {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+20))
	m.StepsLeft = b - 1
	d = Fn2632(m, l0, l1, aq+n*20, ar+n*36)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+64))
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	J = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if uint32(J) <= uint32(w) {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)+64))
	i = as + w*20
	p = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if p != 0 {
		goto n
	}
o:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+68)))
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if ax != 0 {
		goto p
	}
q:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	if O&2 != 0 {
		goto r
	}
	P = O
s:
	aE = P | 256
	*(*uint16)(unsafe.Add(a, uint32(d)+88)) = uint16(aE)
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+68)))
	if aF&7 == 3 {
		goto t
	}
u:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R&4096 != 0 {
		goto v
	}
	S = R
w:
	if S&2048 != 0 {
		goto x
	}
y:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = m.G0
	c = aN - 48
	m.G0 = c
	f = l0 + 948
	z = *(*int32)(unsafe.Add(a, uint32(f)+104))
	T = *(*int32)(unsafe.Add(a, uint32(f)+92))
	U = *(*int32)(unsafe.Add(a, uint32(f)+96))
	V = T + (aM - U)
	if uint32(V) <= uint32(z) {
		goto z
	}
	g = l0 + 952
	A = f - 948
	r = z
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if uint32(aO) <= uint32(r) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = r + 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	B = base.I32_extend8_s(W)
	if 0 <= B {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 + 1040
	X = c + 47
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	bp = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = X
	bq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bq
	m.StepsLeft = b - 1
	Fn3304(m, c+32, B, c+40, c+8, c, g, g, g)
	a = m.M
	b = m.StepsLeft
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if aU == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aV&-2 != 8232 {
		goto a
	}
	m.StepsLeft = b - 1
	aW = Fn11132(m, g, 952)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		goto a
	}
c:
	E = 0
D:
	m.G0 = c + 48
	ad = 0
	if base.B2i32(E == ad)|base.B2i32(l2 == ad) != 0 {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ae != 0 {
		h = ae
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(G)+16))
	e = af + 560
	a0 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if H == 0 {
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+140))
	ag = *(*int32)(unsafe.Add(a, uint32(bc+H<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = H - 1
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 0
	l = ag
e:
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = l
	if l != 0 {
		h = l
		goto d
	}
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b
	return 0
n:
	if p&-268435456 == 268435456 {
		goto G
	}
	N = p
H:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	goto o
G:
	x = p & 268435455
	K = *(*int32)(unsafe.Add(a, uint32(o)+276))
	if uint32(K) <= uint32(x) {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)+272))
	L = *(*int32)(unsafe.Add(a, uint32(at+x<<2)))
	au = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = au | 6
	av = *(*int32)(unsafe.Add(a, uint32(d)+60))
	N = av
	goto H
p:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ay | 1610612736
	az = int32(*(*uint16)(unsafe.Add(a, uint32(i)+18)))
	aA = az | 8
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(aA)
	goto q
r:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(i)+18)))
	aC = aB | 1
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(aC)
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	P = aD
	goto s
t:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = aG + 16
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(Q)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if aH != 14 {
		Q = y + 4
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = d
	goto u
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aJ | 4096
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = aK
	goto w
x:
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aL | 2048
	goto y
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+752))
	ab = s + aZ<<5
	ac = aa - Y + Z
	*(*int32)(unsafe.Add(a, uint32(ab)+628)) = ac
	*(*int32)(unsafe.Add(a, uint32(ab)+632)) = ac
	*(*int32)(unsafe.Add(a, uint32(s)+756)) = 0
	E = 1
	goto D
z:
	Y = T
	s = f - 948
	Z = z
	aa = U
	goto f
J:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+92))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+96))
	Y = aX
	s = A
	Z = D
	aa = aY
	goto f
a:
	D = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if uint32(D) < uint32(V) {
		r = D
		goto A
	}
	goto J
B:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(A)+764)))
	aQ = aP | 1
	*(*uint8)(unsafe.Add(a, uint32(A)+764)) = uint8(aQ)
	goto a
C:
	switch W - 10 {
	case 0:
	default:
		goto a
	case 3:
		goto K
	}
L:
	m.StepsLeft = b - 1
	aT = Fn11132(m, g, 952)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto a
	}
	goto c
K:
	C = *(*int32)(unsafe.Add(a, uint32(g)+100))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if uint32(aR) <= uint32(C) {
		goto g
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aS != 10 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = C + 1
g:
	goto L
E:
	ak = E
M:
	m.StepsLeft = b
	return ak
d:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ah == bd {
		goto N
	}
	ai = ah
O:
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(bg+ai<<2))) = d
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bh + aj
	ak = aj
	goto M
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = a2 + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(a3) < uint32(I) {
		goto P
	}
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if uint32(a5) < uint32(I) {
		goto R
	}
S:
	m.StepsLeft = b - 1
	k = Fn1061(m, 108)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		*(*int64)(unsafe.Add(a, uint32(k)+4)) = 103079215104
		*(*int32)(unsafe.Add(a, uint32(k))) = k + 12
		a8 = *(*int32)(unsafe.Add(a, uint32(e)))
		a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(a8+a9<<2))) = k
		ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = ba + 1
		l = k
		goto e
	}
h:
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(a1)+73)) = uint8(bb)
	l = 0
	goto e
P:
	m.StepsLeft = b - 1
	a4 = Fn2953(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto h
	}
	goto Q
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+144))
	m.StepsLeft = b - 1
	a7 = Fn2953(m, af+700, I-a6)
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		goto h
	}
	goto S
N:
	m.StepsLeft = b - 1
	be = Fn11123(m, h, 1, 32)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ai = bf
	goto O
}
func Fn2755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, h, L, N, O, X, P, Y, Q, r, Z, R, aa, ab, ac, ad int32
	var S, i, ae, af, j, s, t, u, ag, ah, v, ai, aj, c, ak, T int32
	var al, am, k, an, ao, l, w, x, y, ap, aq, z, ar, as, d, at int32
	var au, av, aw, ax, U, ay, az, A, B, V, C, aA, aB, n, aC, aD int32
	var o, D, E, F, aE, aF, G, aG, aH, e, aI, aJ, aK, p, aL, aM int32
	var q, H, I, J, aN, aO, K, aP, aQ, f, aR, aS, aT, g int32
	var aU, aV, aW, aX, aY, aZ, a0 int64
	W = m.G0
	h = W - 16
	m.G0 = h
	L = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	N = l0 + L<<5
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+624)))
	if uint32((O-17)&255) <= 1 {
		goto k
	}
	P = (O - 25) & 255
	if uint32(P) <= 81 {
		goto l
	}
	Q = 0
m:
	r = Q
n:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if Z == 1109 {
		goto o
	}
	S = L
p:
	aU = *(*int64)(unsafe.Add(a, uint32(l0+S<<5+628)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if uint32(ae) <= 23 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = (0-s)&7 + s
	u = t + 24
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if base.B2i32(uint32(ag) < uint32(u))|base.B2i32(uint32(u) < uint32(s)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	if t != 0 {
		c = t
		goto c
	}
b:
	m.StepsLeft = b - 1
	ah = Fn2611(m, i, 24)
	a = m.M
	b = m.StepsLeft
	v = ah
r:
	if v != 0 {
		c = v
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+73)) = uint8(aj)
	g = 0
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return g
k:
	X = *(*int32)(unsafe.Add(a, uint32(N+624)+16))
	r = X
	goto n
l:
	Y = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[16])))
	Q = Y
	goto m
s:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8395006
	m.StepsLeft = b - 1
	Fn11114(m, l0, 176, h, 1)
	a = m.M
	b = m.StepsLeft
	g = 0
	goto a
o:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+33)))
	if ab&2 == 0 {
		goto s
	}
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+164)) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	S = ad
	goto p
c:
	ak = 1013
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ak)
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aU
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	am = al & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(am)
	if l2 != 0 {
		goto t
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if aw != 1030 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if base.B2i32(ax != 536870925)|base.B2i32(r != 536871163) != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(U)+168))
	*(*int32)(unsafe.Add(a, uint32(U)+168)) = ay - 1
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(az)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	V = 32772
	C = 0
	if base.B2i32(B&V != V)&(base.B2i32(B&6 == C)|base.B2i32(B&16384 == C)) == C {
		goto u
	}
v:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if uint32(aC) <= 23 {
		goto w
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+4))
	E = (0-D)&7 + D
	F = E + 24
	aE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if base.B2i32(uint32(aE) < uint32(F))|base.B2i32(uint32(F) < uint32(D)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	if E != 0 {
		e = E
		goto f
	}
e:
	m.StepsLeft = b - 1
	aF = Fn2611(m, n, 24)
	a = m.M
	b = m.StepsLeft
	G = aF
x:
	if G != 0 {
		e = G
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(aG)+73)) = uint8(aH)
	g = 0
	goto a
q:
	m.StepsLeft = b - 1
	af = Fn2612(m, i, 24)
	a = m.M
	b = m.StepsLeft
	v = af
	goto r
t:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	an = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if uint32(an) <= 23 {
		goto y
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+4))
	x = (0-w)&7 + w
	y = x + 24
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if base.B2i32(uint32(ap) < uint32(y))|base.B2i32(uint32(y) < uint32(w)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = y
	if x != 0 {
		d = x
		goto h
	}
g:
	m.StepsLeft = b - 1
	aq = Fn2611(m, k, 24)
	a = m.M
	b = m.StepsLeft
	z = aq
z:
	if z != 0 {
		d = z
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(ar)+73)) = uint8(as)
	g = 0
	goto a
h:
	aV = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	at = 1018
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	av = au & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = aV | aW<<32
	g = d
	goto a
y:
	m.StepsLeft = b - 1
	ao = Fn2612(m, k, 24)
	a = m.M
	b = m.StepsLeft
	z = ao
	goto z
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if uint32(aL) <= 23 {
		goto A
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = (0-H)&7 + H
	J = I + 24
	aN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if base.B2i32(uint32(aN) < uint32(J))|base.B2i32(uint32(J) < uint32(H)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = J
	if I != 0 {
		f = I
		goto j
	}
i:
	m.StepsLeft = b - 1
	aO = Fn2611(m, p, 24)
	a = m.M
	b = m.StepsLeft
	K = aO
B:
	if K != 0 {
		f = K
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(aP)+73)) = uint8(aQ)
	g = 0
	goto a
u:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(A)+33)))
	aB = aA & 65023
	*(*uint16)(unsafe.Add(a, uint32(A)+33)) = uint16(aB)
	goto v
f:
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	aI = 1015
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	aK = aJ & 248
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = aX | aY<<32
	g = e
	goto a
w:
	m.StepsLeft = b - 1
	aD = Fn2612(m, n, 24)
	a = m.M
	b = m.StepsLeft
	G = aD
	goto x
j:
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	aR = 1014
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	aT = aS & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(aT)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = aZ | a0<<32
	g = f
	goto a
A:
	m.StepsLeft = b - 1
	aM = Fn2612(m, p, 24)
	a = m.M
	b = m.StepsLeft
	K = aM
	goto B
}
func Fn3039(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var P, d, Q, j, z, R, S, T, U, V, A, W, X, k, Y, l int32
	var Z, n, B, aa, ab, ac, ad, ae, C, af, ag, o, ah, p, ai, q int32
	var D, aj, ak, al, am, an, E, g, ao, ap, r, aq, s, F, ar, as int32
	var at, au, av, G, aw, ax, t, ay, u, az, h, H, aA, aB, aC, aD int32
	var aE, I, v, aF, aG, aH, aI, w, aJ, aK, e, J, aL, aM, x, K int32
	var aN, aO, aP, aQ, aR, aS, L, i, aT, aU, N, aV, aW, y, aX, f int32
	var O, aY, b int32
	var aZ float64
	P = m.G0
	d = P - 608
	m.G0 = d
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	switch Q {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8605164
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 608
	m.StepsLeft = c
	return b
c:
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = c - 1
	aY = Fn3000(m, l0, aZ)
	a = m.M
	c = m.StepsLeft
	b = aY
	goto a
i:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+82)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 274877906944
	J = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	base.MemoryFill(m, d+84, e, int32(524))
	aL = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+81)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = c - 1
	aM = Fn3017(m, l0, d+4, d)
	a = m.M
	c = m.StepsLeft
	if aM == e {
		f = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = x + 5
	if K < 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(aQ-x) <= 4 {
		goto k
	}
	L = K
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L
	i = 1
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = aT + i
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = aU + x
	*(*int32)(unsafe.Add(a, uint32(N)+1)) = aP
	aV = 59
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	y = aW + i
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = y
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(y) <= uint32(aX) {
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = y
	f = i
b:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O == J {
		b = f
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, O)
	a = m.M
	c = m.StepsLeft
	b = f
	goto a
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = h + 5
	if H < 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(aC-h) <= 4 {
		goto n
	}
	I = H
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I
	v = 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = aF + v
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = 106
	*(*uint8)(unsafe.Add(a, uint32(aG+h))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	w = aI + v
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = w
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aJ) < uint32(w) {
		goto p
	}
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aK+h)+1)) = 0
	b = v
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = s + 1
	if F < 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == at {
		goto s
	}
	G = F
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+s))) = uint8(ax)
	t = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	u = ay + t
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = u
	az = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(u) <= uint32(az) {
		b = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = u
	b = t
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = q + 1
	if D < 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == al {
		goto v
	}
	E = D
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E
	g = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(ao+q))) = uint8(g)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	r = ap + g
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = r
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(r) <= uint32(aq) {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = r
	b = g
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = n + 1
	if B < 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == ac {
		goto y
	}
	C = B
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = 2
	*(*uint8)(unsafe.Add(a, uint32(af+n))) = uint8(ag)
	o = 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	p = ah + o
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = p
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(p) <= uint32(ai) {
		b = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = p
	b = o
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = j + 1
	if z < 0 {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == T {
		goto B
	}
	A = z
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = 3
	*(*uint8)(unsafe.Add(a, uint32(W+j))) = uint8(X)
	k = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	l = Y + k
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = l
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(l) <= uint32(Z) {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = l
	b = k
	goto a
A:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+74)) = uint8(S)
	b = 0
	goto a
B:
	m.StepsLeft = c - 1
	U = Fn11124(m, l0+12, 1, 128)
	a = m.M
	c = m.StepsLeft
	if U != 0 {
		V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		A = V + 1
		goto C
	}
	b = 0
	goto a
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+74)) = uint8(ab)
	b = 0
	goto a
y:
	m.StepsLeft = c - 1
	ad = Fn11124(m, l0+12, 1, 128)
	a = m.M
	c = m.StepsLeft
	if ad != 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		C = ae + 1
		goto z
	}
	b = 0
	goto a
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+74)) = uint8(ak)
	b = 0
	goto a
v:
	m.StepsLeft = c - 1
	am = Fn11124(m, l0+12, 1, 128)
	a = m.M
	c = m.StepsLeft
	if am != 0 {
		an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		E = an + 1
		goto w
	}
	b = 0
	goto a
r:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(ar)+74)) = uint8(as)
	b = 0
	goto a
s:
	m.StepsLeft = c - 1
	au = Fn11124(m, l0+12, 1, 128)
	a = m.M
	c = m.StepsLeft
	if au != 0 {
		av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		G = av + 1
		goto t
	}
	b = 0
	goto a
m:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(aA)+74)) = uint8(aB)
	b = 0
	goto a
n:
	m.StepsLeft = c - 1
	aD = Fn11124(m, l0+12, 5, 128)
	a = m.M
	c = m.StepsLeft
	if aD != 0 {
		aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		I = aE + 5
		goto o
	}
	b = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = w
	goto q
j:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(aN)+74)) = uint8(aO)
	f = e
	goto b
k:
	m.StepsLeft = c - 1
	aR = Fn11124(m, l0+12, 5, 128)
	a = m.M
	c = m.StepsLeft
	if aR == 0 {
		f = e
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = aS + 5
	goto l
}
func Fn3057(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, c, aS, v, aT, aU, aV, aW, k, O, P, Q, aX, w, R int32
	var S, aY, aZ, a0, a1, T, a2, a3, U, a4, a5, a6, a7, h, V, a8 int32
	var a9, ba, bb, bc, bd, W, be, bf, X, bg, bh, bi, Y, Z, aa, j int32
	var l, ab, n, bj, bk, bl, ac, bm, bn, bo, x, bp, bq, ad, ae, af int32
	var o, ag, br, bs, bt, ah, bu, bv, bw, y, bx, by, ai, aj, p, bz int32
	var bA, bB, bC, ak, z, bD, A, al, bE, bF, bG, bH, bI, am, bJ, bK int32
	var an, bL, q, ao, B, ap, bM, bN, bO, bP, bQ, aq, bR, bS, bT, C int32
	var bU, bV, bW, ar, f, as, bX, bY, bZ, b0, b1, at, b2, b3, b4, b5 int32
	var D, au, av, b6, aw, b7, b8, ax, b9, ca, E, cb, F, i, G, ay int32
	var az, cc, cd, ce, cf, cg, ch, aA, ci, cj, aB, ck, cl, cm, cn, r int32
	var aC, co, cp, cq, cr, cs, aD, ct, cu, cv, cw, aE, cx, cy, aF, cz int32
	var cA, H, cB, I, cC, cD, cE, cF, s, aG, cG, cH, cI, cJ, cK, aH int32
	var cL, cM, cN, cO, aI, aJ, cP, cQ, aK, cR, cS, J, cT, K, cU, cV int32
	var t, aL, cW, cX, cY, cZ, c0, aM, c1, c2, c3, c4, aN, aO, c5, c6 int32
	var aP, c7, c8, L, c9, N, da, db, dc, e, aQ, u, dd, de, df, dg int32
	var dh, di, dj int32
	var aR int64
	_, _, _, _ = b6, ct, cL, c1
	d = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+424)) = g + -28
	v = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = g + -56
	aT = 16
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aT)
	aR = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aR
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 416
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 424
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aS
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aW
	if v == d {
		w = 1
		goto d
	}
	k = v
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if int32(1)<<(uint(O)%32)&212480 != 0 {
		goto m
	}
	P = 0
n:
	if P != 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Q != 0 {
		k = Q
		goto l
	}
	w = 1
d:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	R = g + -56
	S = l0 + 12
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aY != 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aZ != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	a0 = Fn2959(m, S, 1)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = a1 + 1
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = T
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = 234
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(a3)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(U) <= uint32(a4) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = U
e:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a5 == 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	a7 = Fn2985(m, l0, a6)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		goto f
	}
	j = 0
b:
	if j == 0 {
		e = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = l + 4
	if ab < 0 {
		goto g
	}
	n = l0 + 12
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(bj-l) <= 3 {
		goto s
	}
	ac = ab
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ac
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bn = 230
	*(*uint8)(unsafe.Add(a, uint32(bm+l))) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	x = bo + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = x
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(bp) < uint32(x) {
		goto u
	}
v:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = bq + l
	ae = 3
	*(*uint16)(unsafe.Add(a, uint32(ad)+1)) = uint16(ae)
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+ae))) = uint8(af)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = o + 4
	if ag < af {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(br-o) <= 3 {
		goto w
	}
	ah = ag
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bv = 230
	*(*uint8)(unsafe.Add(a, uint32(bu+o))) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	y = bw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = y
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(bx) < uint32(y) {
		goto y
	}
z:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = by + o
	aj = 3
	*(*uint16)(unsafe.Add(a, uint32(ai)+1)) = uint16(aj)
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+aj))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bA != 0 {
		goto A
	}
B:
	if bz == 1 {
		goto C
	}
	ak = 117
D:
	z = 0
	m.StepsLeft = b - 1
	bD = Fn3005(m, l0, ak, z, z)
	a = m.M
	b = m.StepsLeft
	if bD == z {
		q = p
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = A + 2
	if al < 0 {
		goto E
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(bG-A) <= 1 {
		goto F
	}
	am = al
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bK = 102
	*(*uint16)(unsafe.Add(a, uint32(bJ+A))) = uint16(bK)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(bL) < uint32(an) {
		goto H
	}
I:
	q = 1
c:
	ao = q
J:
	if ao == 0 {
		e = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = B + 1
	if ap < 0 {
		goto K
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if B == bO {
		goto L
	}
	aq = ap
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = 228
	*(*uint8)(unsafe.Add(a, uint32(bR+B))) = uint8(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	C = bT + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = C
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(bU) < uint32(C) {
		goto N
	}
O:
	m.StepsLeft = b - 1
	bV = Fn3011(m, l0, 76, 536871011)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		e = d
		goto a
	}
	bW = 155
	ar = g + -32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	as = f + 5
	if as < 0 {
		goto P
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(bZ-f) <= 4 {
		goto Q
	}
	at = as
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = at
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if b2&1 != 0 {
		goto S
	}
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(b4+f))) = uint8(bW)
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(ar)))
	if D != -1 {
		goto U
	}
	av = 0
V:
	*(*int32)(unsafe.Add(a, uint32(f+b5)+1)) = av
	*(*int32)(unsafe.Add(a, uint32(ar))) = f
	b6 = 25498200
	aw = int32(*(*int8)(unsafe.Add(a, _consts[18])))
	if 0 <= aw {
		ax = aw
		goto W
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b7+f)+1)))
	ax = b8 + 2
W:
	b9 = int32(*(*int8)(unsafe.Add(a, _consts[19])))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	E = b9 + (ca - ax)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = E
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(cb) < uint32(E) {
		goto X
	}
Y:
	F = 1
h:
	if F == 0 {
		e = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if G != -1 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = i
	az = i + 5
	if az < 0 {
		goto ab
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(cf-i) <= 4 {
		goto ac
	}
	aA = az
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aA
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cj = 151
	*(*uint8)(unsafe.Add(a, uint32(ci+i))) = uint8(cj)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ck) < uint32(aB) {
		goto ae
	}
af:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cl+i)+1)) = ce
ag:
	m.StepsLeft = b - 1
	cm = Fn3011(m, l0, 76, 536871406)
	a = m.M
	b = m.StepsLeft
	if cm == 0 {
		e = d
		goto a
	}
	cn = 108
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = r + 1
	if aC < 0 {
		goto ah
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == cq {
		goto ai
	}
	aD = aC
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aD
	ct = 25497824
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if cu&1 != 0 {
		goto ak
	}
al:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(cw+r))) = uint8(cn)
	aE = int32(*(*int8)(unsafe.Add(a, _consts[21])))
	if 0 <= aE {
		aF = aE
		goto am
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx+r)+1)))
	aF = cy + 2
am:
	cz = int32(*(*int8)(unsafe.Add(a, _consts[22])))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	H = cz + (cA - aF)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = H
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(cB) < uint32(H) {
		goto an
	}
ao:
	I = 1
i:
	if I == 0 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	cC = Fn2989(m, g+-56, l0, 153, 4)
	a = m.M
	b = m.StepsLeft
	if cC == 0 {
		e = d
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = cD + 1
	cE = 232
	cF = 4
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aG = s + 2
	if aG < 0 {
		goto ap
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(cI-s) <= 1 {
		goto aq
	}
	aH = aG
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH
	cL = 25498816
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if cM&1 != 0 {
		goto as
	}
at:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = cO + s
	*(*uint8)(unsafe.Add(a, uint32(aI)+1)) = uint8(cF)
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(cE)
	aJ = int32(*(*int8)(unsafe.Add(a, _consts[24])))
	if 0 <= aJ {
		aK = aJ
		goto au
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(cP+s)+1)))
	aK = cQ + 2
au:
	cR = int32(*(*int8)(unsafe.Add(a, _consts[25])))
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	J = cR + (cS - aK)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = J
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(cT) < uint32(J) {
		goto av
	}
aw:
	K = 1
j:
	if K == 0 {
		e = d
		goto a
	}
	cU = 232
	cV = 4
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aL = t + 2
	if aL < 0 {
		goto ax
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(cY-t) <= 1 {
		goto ay
	}
	aM = aL
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aM
	c1 = 25498816
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if c2&1 != 0 {
		goto aA
	}
aB:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = c4 + t
	*(*uint8)(unsafe.Add(a, uint32(aN)+1)) = uint8(cV)
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(cU)
	aO = int32(*(*int8)(unsafe.Add(a, _consts[24])))
	if 0 <= aO {
		aP = aO
		goto aC
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c5+t)+1)))
	aP = c6 + 2
aC:
	c7 = int32(*(*int8)(unsafe.Add(a, _consts[25])))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	L = c7 + (c8 - aP)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = L
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(c9) < uint32(L) {
		goto aD
	}
aE:
	N = 1
k:
	if N == 0 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	da = Fn2994(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	e = da
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aQ != 0 {
		goto aF
	}
aG:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	di = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	m.G0 = c - -64
	m.StepsLeft = b
	return e
o:
	aX = *(*int32)(unsafe.Add(a, uint32(k)+48))
	w = aX + 1
	goto d
m:
	P = base.B2i32(uint32(O) <= 17)
	goto n
p:
	T = 1
	goto r
q:
	j = 0
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(R)+44)) = h
	V = h + 6
	if V < 0 {
		goto aH
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(bb-h) <= 5 {
		goto aI
	}
	W = V
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bf = 152
	*(*uint8)(unsafe.Add(a, uint32(be+h))) = uint8(bf)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(bg) < uint32(X) {
		goto aK
	}
aL:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bh+h)+1)) = ba
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = 255
	Z = *(*int32)(unsafe.Add(a, uint32(R)+48))
	if uint32(Y) <= uint32(Z) {
		goto aM
	}
	aa = Z
aN:
	*(*uint8)(unsafe.Add(a, uint32(bi+h)+5)) = uint8(aa)
	j = 1
	goto b
aH:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(a8)+74)) = uint8(a9)
	j = 0
	goto b
aI:
	m.StepsLeft = b - 1
	bc = Fn2959(m, S, 6)
	a = m.M
	b = m.StepsLeft
	if bc != 0 {
		bd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		W = bd + 6
		goto aJ
	}
	j = 0
	goto b
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = X
	goto aL
aM:
	aa = Y
	goto aN
g:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(db)+74)) = uint8(dc)
	e = d
	goto a
s:
	m.StepsLeft = b - 1
	bk = Fn11124(m, n, 4, 128)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		e = d
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = bl + 4
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = x
	goto v
w:
	m.StepsLeft = b - 1
	bs = Fn11124(m, n, 4, 128)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		e = d
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = bt + 4
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = y
	goto z
A:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bC = Fn2985(m, l0, bB)
	a = m.M
	b = m.StepsLeft
	if bC == 0 {
		q = p
		goto c
	}
	goto B
C:
	ak = 118
	goto D
E:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(bE)+74)) = uint8(bF)
	ao = 0
	goto J
F:
	m.StepsLeft = b - 1
	bH = Fn2959(m, l0+12, 2)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		q = p
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = bI + 2
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = an
	goto I
K:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(bM)+74)) = uint8(bN)
	e = d
	goto a
L:
	m.StepsLeft = b - 1
	bP = Fn11124(m, n, 1, 128)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		e = d
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = bQ + 1
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = C
	goto O
P:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(bX)+74)) = uint8(bY)
	F = 0
	goto h
Q:
	m.StepsLeft = b - 1
	b0 = Fn2959(m, l0+12, 5)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		b1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		at = b1 + 5
		goto R
	}
	F = 0
	goto h
S:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = b3 + 1
	goto T
aO:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
U:
	au = D - f
	if base.B2i32(au < D) != base.B2i32(0 < f) {
		goto aO
	}
	av = au
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = E
	goto Y
aP:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ay = G + 5
	if ay < G {
		goto aP
	}
	if i == ay {
		goto ag
	}
	goto aa
ab:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(cc)+74)) = uint8(cd)
	e = d
	goto a
ac:
	m.StepsLeft = b - 1
	cg = Fn11124(m, n, 5, 128)
	a = m.M
	b = m.StepsLeft
	if cg == 0 {
		e = d
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aA = ch + 5
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aB
	goto af
ah:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(co)+74)) = uint8(cp)
	I = 0
	goto i
ai:
	m.StepsLeft = b - 1
	cr = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if cr != 0 {
		cs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		aD = cs + 1
		goto aj
	}
	I = 0
	goto i
ak:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = cv + 1
	goto al
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = H
	goto ao
ap:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(cG)+74)) = uint8(cH)
	K = 0
	goto j
aq:
	m.StepsLeft = b - 1
	cJ = Fn2959(m, l0+12, 2)
	a = m.M
	b = m.StepsLeft
	if cJ != 0 {
		cK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		aH = cK + 2
		goto ar
	}
	K = 0
	goto j
as:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = cN + 1
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = J
	goto aw
ax:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(cW)+74)) = uint8(cX)
	N = 0
	goto k
ay:
	m.StepsLeft = b - 1
	cZ = Fn2959(m, l0+12, 2)
	a = m.M
	b = m.StepsLeft
	if cZ != 0 {
		c0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		aM = c0 + 2
		goto az
	}
	N = 0
	goto k
aA:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = c3 + 1
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = L
	goto aE
aF:
	u = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dd = *(*int32)(unsafe.Add(a, uint32(u)+140))
	de = *(*int32)(unsafe.Add(a, uint32(u)+144))
	*(*int32)(unsafe.Add(a, uint32(dd+de<<2))) = aQ
	df = *(*int32)(unsafe.Add(a, uint32(u)+144))
	*(*int32)(unsafe.Add(a, uint32(u)+144)) = df + 1
	goto aG
}
func Fn3380(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a0, r, ah, c, P, ai, a1, a2, aj, a3, a4, a5, ak, a6, a7, a8 int32
	var Q, a9, R, al, ba, bb, bc, bd, be, am, bf, bg, bh, S, bi, an int32
	var bj, bk, bl, e, h, T, ao, bm, bn, bo, bp, bq, ap, br, bs, bt int32
	var U, bu, i, V, aq, bv, bw, bx, by, bz, ar, bA, bB, bC, W, bD int32
	var l, bE, f, bF, X, bG, bH, as, u, bI, bJ, bK, bL, bM, bN, at int32
	var au, bO, bP, s, bQ, av, bR, bS, bT, bU, bV, bW, v, j, Y, aw int32
	var bX, bY, bZ, b0, b1, ax, b2, b3, b4, Z, b5, d, ay, b6, t, b7 int32
	var b8, az, w, b9, ca, cb, cc, cd, ce, cf, cg, aa, x, ch, y, aA int32
	var aB, ci, z, aC, aD, ab, A, aE, aF, cj, aG, ck, aH, cl, cm, B int32
	var cn, co, cp, cq, C, k, ac, aI, cr, cs, ct, cu, cv, aJ, cw, cx int32
	var cy, ad, cz, cA, cB, g, cC, o, cD, cE, aK, D, cF, cG, cH, cI int32
	var cJ, cK, E, aL, cL, F, aM, aN, cM, G, aO, aP, ae, H, aQ, aR int32
	var I, aS, af, J, aT, aU, cN, K, aV, aW, ag, L, aX, aY, N, n int32
	var cO, aZ, O, cP, cQ, cR, cS, cT, q, cU, p int32
	a0 = m.G0
	r = a0 - 16
	m.G0 = r
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(ah)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	if ah == 1 {
		goto l
	}
m:
	bl = m.G0
	e = bl - 48
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ao = T + 1
	if ao < 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if T == bo {
		goto o
	}
	ap = ao
p:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ap
	br = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bs = 219
	*(*uint8)(unsafe.Add(a, uint32(br+T))) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(h)+184))
	U = bt + 1
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = U
	bu = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(bu) < uint32(U) {
		goto q
	}
r:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aq = V + 1
	if aq < 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if V == bx {
		goto t
	}
	ar = aq
u:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ar
	bA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bB = 52
	*(*uint8)(unsafe.Add(a, uint32(bA+V))) = uint8(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(i)+184))
	W = bC + 1
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = W
	bD = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if uint32(bD) < uint32(W) {
		goto v
	}
w:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -1
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bE
	f = e + 8
	bF = m.G0
	X = bF - 16
	m.G0 = X
	bG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bG != 0 {
		goto h
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if bH == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if as != 0 {
		goto x
	}
y:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bN)
h:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	bO = Fn2990(m, au, 154, e+12)
	a = m.M
	b = m.StepsLeft
	if bO == 0 {
		v = at
		goto f
	}
	m.StepsLeft = b - 1
	bP = Fn2991(m, au, X+12)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		v = at
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+184))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bQ
	av = 1
	bR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bR != 0 {
		v = av
		goto f
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if bS != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s + 424
	bT = *(*int32)(unsafe.Add(a, uint32(s)+424))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bT
	*(*int32)(unsafe.Add(a, uint32(s)+424)) = e + 28
	bU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+80))
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bV
	v = av
f:
	m.G0 = X + 16
	if v == 0 {
		n = l
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aw = Y + 1
	if aw < 0 {
		goto A
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if Y == bZ {
		goto B
	}
	ax = aw
C:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ax
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b3 = 5
	*(*uint8)(unsafe.Add(a, uint32(b2+Y))) = uint8(b3)
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+184))
	Z = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = Z
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+180))
	if uint32(b5) < uint32(Z) {
		goto D
	}
E:
	d = e + 8
	ay = 0
	b6 = m.G0
	t = b6 - 16
	m.G0 = t
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if b7 != 0 {
		goto i
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if b8 == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if az != 0 {
		goto F
	}
G:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ce)
i:
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	cg = Fn2990(m, cf, 153, e+16)
	a = m.M
	b = m.StepsLeft
	if cg == 0 {
		C = ay
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != -1 {
		goto H
	}
	aG = aa
I:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aG)+184)) = ck
	aH = 1
	cl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cl != 0 {
		C = aH
		goto g
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if cm != 0 {
		goto J
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B + 424
	cn = *(*int32)(unsafe.Add(a, uint32(B)+424))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cn
	*(*int32)(unsafe.Add(a, uint32(B)+424)) = e + 28
	co = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+80))
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(cq)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cp
	C = aH
g:
	m.G0 = t + 16
	if C == 0 {
		n = l
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aI = ac + 1
	if aI < 0 {
		goto K
	}
	ct = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ac == ct {
		goto L
	}
	aJ = aI
M:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aJ
	cw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cx = 228
	*(*uint8)(unsafe.Add(a, uint32(cw+ac))) = uint8(cx)
	cy = *(*int32)(unsafe.Add(a, uint32(k)+184))
	ad = cy + 1
	*(*int32)(unsafe.Add(a, uint32(k)+184)) = ad
	cz = *(*int32)(unsafe.Add(a, uint32(k)+180))
	if uint32(cz) < uint32(ad) {
		goto N
	}
O:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	cB = Fn3011(m, cA, 76, 536871163)
	a = m.M
	b = m.StepsLeft
	if cB == 0 {
		n = l
		goto a
	}
	g = e + 8
	cC = m.G0
	o = cC - 16
	m.G0 = o
	cD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cD != 0 {
		goto j
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	if cE == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if aK != 0 {
		goto P
	}
Q:
	cI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(cK)
j:
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if E == -1 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = -1
	m.StepsLeft = b - 1
	cL = Fn2991(m, aL, o+8)
	a = m.M
	b = m.StepsLeft
	if cL == 0 {
		goto R
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aM = F - E
	aN = 0
	if base.B2i32(aM < F)^base.B2i32(aN < E) == aN {
		goto S
	}
d:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = r + 16
	m.StepsLeft = b
	return p
l:
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ai = P + 1
	if ai < 0 {
		goto T
	}
	aj = c + 12
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if P == a3 {
		goto U
	}
	ak = ai
V:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ak
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = 2
	*(*uint8)(unsafe.Add(a, uint32(a6+P))) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	Q = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = Q
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(a9) < uint32(Q) {
		goto W
	}
X:
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	al = R + 1
	if al < 0 {
		goto Y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if R == bc {
		goto Z
	}
	am = al
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = am
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = 2
	*(*uint8)(unsafe.Add(a, uint32(bf+R))) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(c)+184))
	S = bh + 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = S
	bi = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(bi) < uint32(S) {
		goto ab
	}
ac:
	an = 0
	m.StepsLeft = b - 1
	bj = Fn11126(m, c, 3, 232)
	a = m.M
	b = m.StepsLeft
	if bj == 0 {
		p = an
		goto b
	}
	m.StepsLeft = b - 1
	bk = Fn11126(m, c, 3, 232)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		p = an
		goto b
	}
	goto m
T:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(a1)+74)) = uint8(a2)
	p = 0
	goto b
U:
	m.StepsLeft = b - 1
	a4 = Fn11124(m, aj, 1, 128)
	a = m.M
	b = m.StepsLeft
	if a4 != 0 {
		a5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
		ak = a5 + 1
		goto V
	}
	p = 0
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = Q
	goto X
Y:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(ba)+74)) = uint8(bb)
	p = 0
	goto b
Z:
	m.StepsLeft = b - 1
	bd = Fn11124(m, aj, 1, 128)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		be = *(*int32)(unsafe.Add(a, uint32(c)+20))
		am = be + 1
		goto aa
	}
	p = 0
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = S
	goto ac
c:
	m.G0 = e + 48
	if q == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	cU = Fn3378(m, r+8, l1)
	a = m.M
	b = m.StepsLeft
	p = cU
	goto b
n:
	bm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(bm)+74)) = uint8(bn)
	q = 0
	goto c
o:
	m.StepsLeft = b - 1
	bp = Fn11124(m, h+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if bp != 0 {
		bq = *(*int32)(unsafe.Add(a, uint32(h)+20))
		ap = bq + 1
		goto p
	}
	q = 0
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = U
	goto r
s:
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(bv)+74)) = uint8(bw)
	q = 0
	goto c
t:
	m.StepsLeft = b - 1
	by = Fn11124(m, i+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if by != 0 {
		bz = *(*int32)(unsafe.Add(a, uint32(i)+20))
		ar = bz + 1
		goto u
	}
	q = 0
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = W
	goto w
a:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if cO == 0 {
		q = n
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if aZ != 0 {
		goto ae
	}
af:
	cS = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	q = n
	goto c
x:
	u = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+140))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+144))
	*(*int32)(unsafe.Add(a, uint32(bI+bJ<<2))) = as
	bK = *(*int32)(unsafe.Add(a, uint32(u)+144))
	*(*int32)(unsafe.Add(a, uint32(u)+144)) = bK + 1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(bX)+74)) = uint8(bY)
	n = l
	goto a
B:
	m.StepsLeft = b - 1
	b0 = Fn11124(m, j+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if b0 == 0 {
		n = l
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ax = b1 + 1
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = Z
	goto E
F:
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+140))
	ca = *(*int32)(unsafe.Add(a, uint32(w)+144))
	*(*int32)(unsafe.Add(a, uint32(b9+ca<<2))) = az
	cb = *(*int32)(unsafe.Add(a, uint32(w)+144))
	*(*int32)(unsafe.Add(a, uint32(w)+144)) = cb + 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto G
J:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = -1
	m.StepsLeft = b - 1
	ch = Fn2991(m, aa, t+12)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		C = ay
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aA = y - x
	aB = 0
	if base.B2i32(aA < y)^base.B2i32(aB < x) == aB {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = cj
	goto I
ah:
	ci = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	z = x
	aC = aA
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = z + (ci + 1)
	ab = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	if ab == 0 {
		goto aj
	}
	A = z + ab
	if base.B2i32(ab < 0) != base.B2i32(A < z) {
		goto ag
	}
	aE = y - A
	aF = 0
	if base.B2i32(aE < y)^base.B2i32(aF < A) == aF {
		z = A
		aC = aE
		goto ak
	}
	goto ai
K:
	cr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(cr)+74)) = uint8(cs)
	n = l
	goto a
L:
	m.StepsLeft = b - 1
	cu = Fn11124(m, k+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		n = l
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aJ = cv + 1
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(k)+180)) = ad
	goto O
al:
	n = N
	goto a
P:
	D = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(D)+140))
	cG = *(*int32)(unsafe.Add(a, uint32(D)+144))
	*(*int32)(unsafe.Add(a, uint32(cF+cG<<2))) = aK
	cH = *(*int32)(unsafe.Add(a, uint32(D)+144))
	*(*int32)(unsafe.Add(a, uint32(D)+144)) = cH + 1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	goto Q
e:
	m.G0 = o + 16
	goto al
k:
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I == -1 {
		goto am
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = -1
	m.StepsLeft = b - 1
	af = Fn2991(m, aS, o+12)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		N = af
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aT = J - I
	aU = 0
	if base.B2i32(aT < J)^base.B2i32(aU < I) == aU {
		goto an
	}
ao:
	goto d
R:
	N = 0
	goto e
S:
	cM = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	G = E
	aO = aM
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = G + (cM + 1)
	ae = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO
	if ae == 0 {
		goto k
	}
	H = G + ae
	if base.B2i32(ae < 0) != base.B2i32(H < G) {
		goto d
	}
	aQ = F - H
	aR = 0
	if base.B2i32(aQ < F)^base.B2i32(aR < H) == aR {
		G = H
		aO = aQ
		goto ap
	}
	goto d
am:
	N = 1
	goto e
an:
	cN = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	K = I
	aV = aT
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = K + (cN + 1)
	ag = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	if ag == 0 {
		N = af
		goto e
	}
	L = K + ag
	if base.B2i32(ag < 0) != base.B2i32(L < K) {
		goto d
	}
	aX = J - L
	aY = 0
	if base.B2i32(aX < J)^base.B2i32(aY < L) == aY {
		K = L
		aV = aX
		goto aq
	}
	goto ao
ae:
	O = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cP = *(*int32)(unsafe.Add(a, uint32(O)+140))
	cQ = *(*int32)(unsafe.Add(a, uint32(O)+144))
	*(*int32)(unsafe.Add(a, uint32(cP+cQ<<2))) = aZ
	cR = *(*int32)(unsafe.Add(a, uint32(O)+144))
	*(*int32)(unsafe.Add(a, uint32(O)+144)) = cR + 1
	goto af
ad:
	p = 0
	goto b
}
func Fn3430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ap uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, bz, u, dU, bA, aq, bB, bC, dV, bD, ar, bE, dW, E, as, bF int32
	var S, B, bG, dX, bH, F, bI, dY, j, bJ, bK, dZ, bL, at, au, av int32
	var T, U, G, bM, d0, aw, ax, ay, d1, bN, d2, bO, bP, bQ, d3, o int32
	var bR, az, V, bS, d4, bT, bU, W, d5, bV, bW, bX, bY, aA, aB, aC int32
	var bZ, aD, d6, aE, X, d7, aF, aG, d8, d9, ea, eb, b0, ec, ed, ee int32
	var ef, b1, eg, z, eh, b2, c, ei, ej, ek, el, em, en, eo, ep, eq int32
	var b3, b4, er, b5, H, b6, es, k, b7, b8, et, b9, aH, aI, aJ, Y int32
	var Z, I, ca, eu, aK, aL, aM, ev, cb, ew, cc, cd, ce, aN, C, t int32
	var cf, ex, cg, J, l, ch, ci, ey, cj, aO, aP, aQ, aa, ab, K, ck int32
	var ez, aR, aS, aT, eA, cl, eB, cm, cn, co, cp, cq, eC, cr, L, cs int32
	var eD, i, eE, ct, cu, eF, cv, aU, aV, aW, ac, ad, N, cw, eG, aX int32
	var aY, aZ, eH, cx, eI, cy, cz, cA, eJ, p, cB, a0, ae, cC, eK, cD int32
	var cE, af, eL, cF, cG, cH, cI, a1, a2, a3, cJ, a4, eM, a5, ag, eN int32
	var a6, a7, eO, eP, cK, eQ, eR, eS, eT, cL, eU, A, eV, cM, d, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, cN, cO, e5, cP, O, n, cQ, cR int32
	var e6, cS, a8, a9, ba, ah, ai, P, cT, e7, bb, bc, bd, e8, cU, e9 int32
	var cV, cW, cX, aj, cY, v, fa, cZ, be, c0, c1, fb, c2, bf, c3, fc int32
	var Q, c4, D, c5, fd, c6, c7, fe, ff, c8, fg, fh, c9, fi, fj, fk int32
	var fl, bg, fm, fn, da, fo, db, fp, dc, dd, fq, fr, de, fs, ft, df int32
	var fu, fv, fw, fx, bh, fy, fz, dg, fA, g, bi, dh, fB, di, dj, dk int32
	var dl, fC, dm, fD, fE, fF, h, fG, q, dn, fH, do, bj, fI, fJ, bk int32
	var fK, fL, fM, dp, dq, fN, bl, fO, fP, fQ, dr, ak, fR, ds, bm, dt int32
	var bn, du, bo, dv, fS, dw, dx, dy, dz, r, fT, w, fU, fV, fW, fX int32
	var fY, fZ, f0, dA, f1, f2, f3, f4, f5, bp, f6, f7, dB, f8, dC, bq int32
	var f9, ga, br, gb, gc, gd, dD, dE, ge, bs, gf, gg, gh, dF, al, gi int32
	var dG, bt, dH, bu, dI, bv, dJ, gj, dK, dL, dM, dN, s, gk, x, gl int32
	var gm, gn, gp, gq, gr, gs, dO, gt, gu, gv, gw, gx, bw, gy, gz, dP int32
	var gA, y, am, dQ, bx, an, dR, by, dS, dT, gB, gC, ao, gD int32
	var e, f int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d7, eN, fm, fo, fy, fA, fC, fD, fE, fF, fR, f1, f6, gi, gt, gy
	_ = gA
	R = 0
	if l1 != 0 {
		goto x
	}
	bz = 96
y:
	u = l0 + bz
	dU = *(*int32)(unsafe.Add(a, uint32(u)+68))
	bA = dU & -1024
	if bA == 0 {
		E = R
		goto c
	}
	aq = base.I32_ctz(bA)
	if 16 < uint32(aq) {
		E = R
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u+aq<<2)))
	m.StepsLeft = b - 1
	bC = Fn3434(m, bB, u)
	a = m.M
	b = m.StepsLeft
	if bC != 0 {
		goto z
	}
	dV = *(*int32)(unsafe.Add(a, uint32(u)+68))
	bD = dV & -2048
	if bD == 0 {
		E = R
		goto c
	}
	ar = base.I32_ctz(bD)
	if 16 < uint32(ar) {
		E = R
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u+ar<<2)))
	m.StepsLeft = b - 1
	dW = Fn3434(m, bE, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3415(m, u, bE, ar)
	a = m.M
	b = m.StepsLeft
	E = dW
c:
	as = E
A:
	if as != 0 {
		g = as
		goto m
	}
	if l1 == 0 {
		goto B
	}
	aN = 16
	C = l0 + aN
	t = l0 + 24
	cf = l0 + 184
	ex = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	cg = ex & -2048
	if cg != 0 {
		goto C
	}
	J = -1
D:
	if uint32(J) <= uint32(aN) {
		goto E
	}
F:
	if uint32(J) <= uint32(aN) {
		goto a
	}
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = 16
	cq = l0 + 184
	eC = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	cr = eC & -2048
	if cr != 0 {
		goto H
	}
	L = -1
I:
	if uint32(L) <= uint32(cp) {
		goto J
	}
K:
	if uint32(L) <= uint32(cp) {
		goto a
	}
	eJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+288))))
	if eJ != 0 {
		goto L
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+293)))
	if eO != 1 {
		goto f
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if eP == 0 {
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+3248)))
	if eQ == 0 {
		goto n
	}
	eR = *(*int32)(unsafe.Add(a, uint32(cK)+3244))
	if eR != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	eS = Fn3432(m, l0, 1, 11)
	a = m.M
	b = m.StepsLeft
	if eS != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	eT = Fn3433(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if eT != 0 {
		goto a
	}
	cL = 0
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if eU != 0 {
		D = cL
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eV = m.G0
	cM = 176
	d = eV - cM
	m.G0 = d
	m.StepsLeft = b - 1
	eW = Fn3481(m, A+4544)
	a = m.M
	b = m.StepsLeft
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = f
	eX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = f
	m.StepsLeft = b - 1
	eY = Fn3480(m, eX, d+80)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = f
	eZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = f
	m.StepsLeft = b - 1
	e0 = Fn3480(m, eZ, d - -64)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = f
	m.StepsLeft = b - 1
	e1 = Fn3480(m, A+4616, d+48)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	m.StepsLeft = b - 1
	e2 = Fn3480(m, A+4800, d+32)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	m.StepsLeft = b - 1
	e3 = Fn3480(m, A+4864, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	m.StepsLeft = b - 1
	e4 = Fn3480(m, A+4928, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + cM
	if (e4|(e3|(e2|(e1|(e0|(eY|eW))))))&1 == 0 {
		D = cL
		goto d
	}
M:
	cN = 16
	cO = l0 + 184
	e5 = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	cP = e5 & -2048
	if cP != 0 {
		goto N
	}
	O = -1
O:
	if uint32(O) <= uint32(cN) {
		goto P
	}
Q:
	if base.B2i32(uint32(O) <= uint32(cN)) == 0 {
		goto G
	}
a:
	aj = 0
	if l1 != 0 {
		goto R
	}
	cY = 96
S:
	v = l0 + cY
	fa = *(*int32)(unsafe.Add(a, uint32(v)+68))
	cZ = fa & -1024
	if cZ == 0 {
		Q = aj
		goto e
	}
	be = base.I32_ctz(cZ)
	if 16 < uint32(be) {
		Q = aj
		goto e
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(v+be<<2)))
	m.StepsLeft = b - 1
	c1 = Fn3434(m, c0, v)
	a = m.M
	b = m.StepsLeft
	if c1 != 0 {
		goto T
	}
	fb = *(*int32)(unsafe.Add(a, uint32(v)+68))
	c2 = fb & -2048
	if c2 == 0 {
		Q = aj
		goto e
	}
	bf = base.I32_ctz(c2)
	if 16 < uint32(bf) {
		Q = aj
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(v+bf<<2)))
	m.StepsLeft = b - 1
	fc = Fn3434(m, c3, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3415(m, v, c3, bf)
	a = m.M
	b = m.StepsLeft
	Q = fc
e:
	c4 = Q
U:
	D = c4
d:
	if D != 0 {
		g = D
		goto m
	}
	m.StepsLeft = b
	return 0
m:
	bi = g & -1048576
	dh = bi | int32(uint32(g)>>15)&28
	fB = *(*int32)(unsafe.Add(a, uint32(dh)+52))
	di = int32(uint32(g) >> 12)
	*(*int32)(unsafe.Add(a, uint32(dh)+52)) = int32(int64(fB) | int64(int32(1)<<(uint(di)%32)))
	dj = di & 255
	dk = dj + 3
	dl = int32(uint32(dk) >> 5)
	if uint32(dj) < 253 {
		goto V
	}
	gC = m.G0
	ao = gC - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(ao))) = dl
	m.StepsLeft = b - 1
	gD = Fn10873(m, 8584077, ao)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = gD
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bz = 24
	goto y
z:
	m.StepsLeft = b - 1
	Fn3415(m, u, bB, aq)
	a = m.M
	b = m.StepsLeft
	as = bC
	goto A
o:
	fp = m.G1
	dc = 40
	*(*int32)(unsafe.Add(a, uint32(fp+dc))) = db
	dd = 8530256
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq+dc)))
	m.StepsLeft = b - 1
	de = Fn927(m, fr)
	a = m.M
	b = m.StepsLeft
	fs = *(*int32)(unsafe.Add(a, _consts[28]))
	if fs < 0 {
		goto W
	}
	m.StepsLeft = b - 1
	ft = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	df = ft
X:
	fu = *(*int32)(unsafe.Add(a, _consts[29]))
	fv = *(*int32)(unsafe.Add(a, _consts[30]))
	fw = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if fw == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	fx = Fn1018(m, dd)
	a = m.M
	b = m.StepsLeft
	bh = 25925896
	m.StepsLeft = b - 1
	fy = Fn985(m, dd, fx, 1, bh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bh)
	a = m.M
	b = m.StepsLeft
Y:
	m.StepsLeft = b - 1
	fz = Fn1018(m, de)
	a = m.M
	b = m.StepsLeft
	dg = 25925896
	m.StepsLeft = b - 1
	fA = Fn985(m, de, fz, 1, dg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, dg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[30])) = fv
	*(*int32)(unsafe.Add(a, _consts[29])) = fu
	if base.B2i32(df == 0) == 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fd = m.G1
	c6 = 40
	*(*int32)(unsafe.Add(a, uint32(fd+c6))) = c5
	c7 = 8530192
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe+c6)))
	m.StepsLeft = b - 1
	c8 = Fn927(m, ff)
	a = m.M
	b = m.StepsLeft
	fg = *(*int32)(unsafe.Add(a, _consts[28]))
	if fg < 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	fh = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	c9 = fh
ac:
	fi = *(*int32)(unsafe.Add(a, _consts[29]))
	fj = *(*int32)(unsafe.Add(a, _consts[30]))
	fk = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if fk == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	fl = Fn1018(m, c7)
	a = m.M
	b = m.StepsLeft
	bg = 25925896
	m.StepsLeft = b - 1
	fm = Fn985(m, c7, fl, 1, bg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bg)
	a = m.M
	b = m.StepsLeft
ad:
	m.StepsLeft = b - 1
	fn = Fn1018(m, c8)
	a = m.M
	b = m.StepsLeft
	da = 25925896
	m.StepsLeft = b - 1
	fo = Fn985(m, c8, fn, 1, da)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, da)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[30])) = fj
	*(*int32)(unsafe.Add(a, _consts[29])) = fi
	if base.B2i32(c9 == 0) == 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bF = 16
	S = l0 + 20
	B = l0 + 96
	bG = l0 + 184
	dX = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	bH = dX & -2048
	if bH != 0 {
		goto ag
	}
	F = -1
ah:
	if uint32(F) <= uint32(bF) {
		goto ai
	}
aj:
	if uint32(F) <= uint32(bF) {
		goto a
	}
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+288))))
	if d3 != 0 {
		goto al
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+299)))
	if d8 == 0 {
		goto am
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+293)))
	if ea != 1 {
		goto g
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if eb == 0 {
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+3248)))
	if ec == 0 {
		goto n
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b0)+3244))
	if ed != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ee = Fn3432(m, l0, 0, 11)
	a = m.M
	b = m.StepsLeft
	if ee != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	ef = Fn3433(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	if ef != 0 {
		goto a
	}
	b1 = 0
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if eg != 0 {
		D = b1
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eh = m.G0
	b2 = 176
	c = eh - b2
	m.G0 = c
	m.StepsLeft = b - 1
	ei = Fn3481(m, z+4544)
	a = m.M
	b = m.StepsLeft
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = e
	ej = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = e
	m.StepsLeft = b - 1
	ek = Fn3480(m, ej, c+80)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = e
	el = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = e
	m.StepsLeft = b - 1
	em = Fn3480(m, el, c - -64)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	m.StepsLeft = b - 1
	en = Fn3480(m, z+4616, c+48)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	m.StepsLeft = b - 1
	eo = Fn3480(m, z+4800, c+32)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	m.StepsLeft = b - 1
	ep = Fn3480(m, z+4864, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	m.StepsLeft = b - 1
	eq = Fn3480(m, z+4928, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + b2
	if (eq|(ep|(eo|(en|(em|(ek|ei))))))&1 == 0 {
		D = b1
		goto d
	}
q:
	b3 = 16
	b4 = l0 + 184
	er = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	b5 = er & -2048
	if b5 != 0 {
		goto an
	}
	H = -1
ao:
	if uint32(H) <= uint32(b3) {
		goto ap
	}
aq:
	if base.B2i32(uint32(H) <= uint32(b3)) == 0 {
		goto ak
	}
	goto a
ag:
	F = base.I32_ctz(bH)
	goto ah
ai:
	bI = *(*int32)(unsafe.Add(a, uint32(bG+F<<2)))
	if bI != 0 {
		goto ar
	}
	j = 0
as:
	m.StepsLeft = b - 1
	Fn3404(m, bG, F, j)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if bJ == 0 {
		goto at
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	bL = -2
	at = dZ & bL
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(au&bL)+16)) = au&1 | j
au:
	av = 0
	T = j + 200
	U = B
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(T)))
	if G != 0 {
		goto aw
	}
ax:
	bO = 4
	bP = av + 1
	if bP != 17 {
		av = bP
		T = T + bO
		U = U + bO
		goto av
	}
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+272)) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(j)+268)) = bQ
	goto aj
ar:
	dY = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	j = dY & -2
	goto as
at:
	bK = j | 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	goto au
aw:
	bM = *(*int32)(unsafe.Add(a, uint32(U)))
	if bM == 0 {
		goto ay
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	aw = -2
	ax = d0 & aw
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	d1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(ax))) = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ax
	bN = d1 & aw
	*(*int32)(unsafe.Add(a, uint32(bN))) = ay
	*(*int32)(unsafe.Add(a, uint32(ay&aw)+4)) = ay&1 | bN
az:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(B)+68))
	*(*int32)(unsafe.Add(a, uint32(B)+68)) = int32(int64(d2) | int64(int32(1)<<(uint(av)%32)))
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(U))) = G
	goto az
aA:
	db = bR
	goto o
al:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	bR = Fn1044(m, o+6328)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn3413(m, l0)
	a = m.M
	b = m.StepsLeft
	az = 0
	V = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	bS = V & 128
	d4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	bT = V & 15
	if bT == az {
		aB = az
		aC = az
		goto h
	}
	bU = m.G1
	W = bU + 52
	d5 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	if d5 != bV&1073741823 {
		aF = 63
		goto i
	}
	if V&3 != 1 {
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	if bW == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36]))) = bW - 1
	aG = 0
aB:
	if aG == 0 {
		goto q
	}
	c5 = aG
	goto p
i:
	aG = aF
	goto aB
h:
	bZ = o + 6332
aC:
	ap++
	if ap&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	d6 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bZ))), base.Ui32(aD), base.Ui32(aB)))
	if aD != d6 {
		goto aC
	}
	aE = 0
	if base.B2i32(bT == aE)|base.B2i32(bS == aE) == aE {
		goto aD
	}
aE:
	X = 0
	if base.B2i32(d4 == X)&base.B2i32(X <= aD) != 0 {
		aF = X
		goto i
	}
	d7 = base.AtomicNotify(m, bZ, int32(0), int32(1))
	aF = X
	goto i
r:
	if bS != 0 {
		goto aF
	}
aG:
	bX = bV << 1 & (V << 29) >> 31 & 2147483647
	bY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aA
	if aA == bU+124 {
		aB = bX
		aC = W
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aA-4))) = bY
	aB = bX
	aC = W
	goto h
aF:
	*(*int32)(unsafe.Add(a, uint32(W)+80)) = o + 6344
	goto aG
aD:
	*(*int32)(unsafe.Add(a, uint32(aC)+80)) = 0
	goto aE
am:
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+299)) = uint8(d9)
	goto q
an:
	H = base.I32_ctz(b5)
	goto ao
ap:
	b6 = *(*int32)(unsafe.Add(a, uint32(b4+H<<2)))
	if b6 != 0 {
		goto aH
	}
	k = 0
aI:
	m.StepsLeft = b - 1
	Fn3404(m, b4, H, k)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if b7 == 0 {
		goto aJ
	}
	et = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	b9 = -2
	aH = et & b9
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(aI&b9)+16)) = aI&1 | k
aK:
	aJ = 0
	Y = k + 200
	Z = B
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(Y)))
	if I != 0 {
		goto aM
	}
aN:
	cc = 4
	cd = aJ + 1
	if cd != 17 {
		aJ = cd
		Y = Y + cc
		Z = Z + cc
		goto aL
	}
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+272)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(k)+268)) = ce
	goto aq
aH:
	es = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	k = es & -2
	goto aI
aJ:
	b8 = k | 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b8
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(S))) = k
	goto aK
aM:
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ca == 0 {
		goto aO
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	aK = -2
	aL = eu & aK
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	ev = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(aL))) = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aL
	cb = ev & aK
	*(*int32)(unsafe.Add(a, uint32(cb))) = aM
	*(*int32)(unsafe.Add(a, uint32(aM&aK)+4)) = aM&1 | cb
aP:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(B)+68))
	*(*int32)(unsafe.Add(a, uint32(B)+68)) = int32(int64(ew) | int64(int32(1)<<(uint(aJ)%32)))
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(Z))) = I
	goto aP
C:
	J = base.I32_ctz(cg)
	goto D
E:
	l = *(*int32)(unsafe.Add(a, uint32(cf+J<<2)))
	m.StepsLeft = b - 1
	Fn3404(m, cf, J, l)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(C)))
	if ch == 0 {
		goto aQ
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	cj = -2
	aO = ey & cj
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(aP&cj)+16)) = aP&1 | l
aR:
	aQ = 0
	aa = l + 200
	ab = t
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(aa)))
	if K != 0 {
		goto aT
	}
aU:
	cm = 4
	cn = aQ + 1
	if cn != 17 {
		aQ = cn
		aa = aa + cm
		ab = ab + cm
		goto aS
	}
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+272)) = uint8(co)
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = co
	goto F
aQ:
	ci = l | 1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ci
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	goto aR
aT:
	ck = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ck == 0 {
		goto aV
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	aR = -2
	aS = ez & aR
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	eA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(aS))) = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aS
	cl = eA & aR
	*(*int32)(unsafe.Add(a, uint32(cl))) = aT
	*(*int32)(unsafe.Add(a, uint32(aT&aR)+4)) = aT&1 | cl
aW:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(t)+68))
	*(*int32)(unsafe.Add(a, uint32(t)+68)) = int32(int64(eB) | int64(int32(1)<<(uint(aQ)%32)))
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(ab))) = K
	goto aW
H:
	L = base.I32_ctz(cr)
	goto I
J:
	cs = *(*int32)(unsafe.Add(a, uint32(cq+L<<2)))
	if cs != 0 {
		goto aX
	}
	i = 0
aY:
	m.StepsLeft = b - 1
	Fn3404(m, cq, L, i)
	a = m.M
	b = m.StepsLeft
	eE = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+157)) = uint8(eE)
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	if ct == 0 {
		goto aZ
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	cv = -2
	aU = eF & cv
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(aV&cv)+16)) = aV&1 | i
a0:
	aW = 0
	ac = i + 200
	ad = t
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(ac)))
	if N != 0 {
		goto a2
	}
a3:
	cy = 4
	cz = aW + 1
	if cz != 17 {
		aW = cz
		ac = ac + cy
		ad = ad + cy
		goto a1
	}
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+272)) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(i)+268)) = cA
	goto K
aX:
	eD = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	i = eD & -2
	goto aY
aZ:
	cu = i | 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cu
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	goto a0
a2:
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cw == 0 {
		goto a4
	}
	eG = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	aX = -2
	aY = eG & aX
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	eH = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(aY))) = N
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aY
	cx = eH & aX
	*(*int32)(unsafe.Add(a, uint32(cx))) = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ&aX)+4)) = aZ&1 | cx
a5:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(t)+68))
	*(*int32)(unsafe.Add(a, uint32(t)+68)) = int32(int64(eI) | int64(int32(1)<<(uint(aW)%32)))
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(ad))) = N
	goto a5
L:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	cB = Fn1044(m, p+6328)
	a = m.M
	b = m.StepsLeft
	if cB != 0 {
		db = cB
		goto o
	}
	m.StepsLeft = b - 1
	Fn3413(m, l0)
	a = m.M
	b = m.StepsLeft
	a0 = 0
	ae = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	cC = ae & 128
	eK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[34])))
	cD = ae & 15
	if cD == a0 {
		a2 = a0
		a3 = a0
		goto j
	}
	cE = m.G1
	af = cE + 52
	eL = *(*int32)(unsafe.Add(a, uint32(af)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	if eL != cF&1073741823 {
		a6 = 63
		goto k
	}
	if ae&3 != 1 {
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	if cG == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36]))) = cG - 1
	a7 = 0
a6:
	if a7 == 0 {
		goto M
	}
	c5 = a7
	goto p
k:
	a7 = a6
	goto a6
j:
	cJ = p + 6332
a7:
	ap++
	if ap&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	eM = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(cJ))), base.Ui32(a4), base.Ui32(a2)))
	if a4 != eM {
		goto a7
	}
	a5 = 0
	if base.B2i32(cD == a5)|base.B2i32(cC == a5) == a5 {
		goto a8
	}
a9:
	ag = 0
	if base.B2i32(eK == ag)&base.B2i32(ag <= a4) != 0 {
		a6 = ag
		goto k
	}
	eN = base.AtomicNotify(m, cJ, int32(0), int32(1))
	a6 = ag
	goto k
s:
	if cC != 0 {
		goto ba
	}
bb:
	cH = cF << 1 & (ae << 29) >> 31 & 2147483647
	cI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[37])))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(cI))) = a1
	if a1 == cE+124 {
		a2 = cH
		a3 = af
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(a1-4))) = cI
	a2 = cH
	a3 = af
	goto j
ba:
	*(*int32)(unsafe.Add(a, uint32(af)+80)) = p + 6344
	goto bb
a8:
	*(*int32)(unsafe.Add(a, uint32(a3)+80)) = 0
	goto a9
N:
	O = base.I32_ctz(cP)
	goto O
P:
	n = *(*int32)(unsafe.Add(a, uint32(cO+O<<2)))
	m.StepsLeft = b - 1
	Fn3404(m, cO, O, n)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if cQ == 0 {
		goto bc
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(cQ)+16))
	cS = -2
	a8 = e6 & cS
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(a9&cS)+16)) = a9&1 | n
bd:
	ba = 0
	ah = n + 200
	ai = t
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(ah)))
	if P != 0 {
		goto bf
	}
bg:
	cV = 4
	cW = ba + 1
	if cW != 17 {
		ba = cW
		ah = ah + cV
		ai = ai + cV
		goto be
	}
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+272)) = uint8(cX)
	*(*int32)(unsafe.Add(a, uint32(n)+268)) = cX
	goto Q
bc:
	cR = n | 1
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = cR
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cR
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	goto bd
bf:
	cT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cT == 0 {
		goto bh
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	bb = -2
	bc = e7 & bb
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	e8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(bc))) = P
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bc
	cU = e8 & bb
	*(*int32)(unsafe.Add(a, uint32(cU))) = bd
	*(*int32)(unsafe.Add(a, uint32(bd&bb)+4)) = bd&1 | cU
bi:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(t)+68))
	*(*int32)(unsafe.Add(a, uint32(t)+68)) = int32(int64(e9) | int64(int32(1)<<(uint(ba)%32)))
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(ai))) = P
	goto bi
R:
	cY = 24
	goto S
T:
	m.StepsLeft = b - 1
	Fn3415(m, v, c0, be)
	a = m.M
	b = m.StepsLeft
	c4 = c1
	goto U
ab:
	c9 = 0
	goto ac
ae:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto af
W:
	df = 0
	goto X
Z:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto aa
V:
	fC = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bi+dl<<2)+84)), base.Ui32(int32(1)<<(uint(dk)%32))))
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fD = 48
	fE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dm)+48))))
	fF = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dm)+48)), base.Ui32(int32(16384))))
	if l2 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(h)+136))
	if fG != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+48))))
	fH = *(*int32)(unsafe.Add(a, uint32(q)+60))
	do = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if do == -1 {
		goto bj
	}
	bj = do
bk:
	if uint32(bj) <= uint32(dn) {
		goto bl
	}
	dB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+72))))
	f8 = *(*int32)(unsafe.Add(a, uint32(q)+84))
	dC = *(*int32)(unsafe.Add(a, uint32(q)+92))
	if dC == -1 {
		goto bm
	}
	bq = dC
bn:
	if uint32(dB) < uint32(bq) {
		goto b
	}
	f9 = 29
	ga = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ga+172)))
	gb = *(*int32)(unsafe.Add(a, uint32(br)+112))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+968))
	if gc != 0 {
		goto b
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	dD = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+2349)) = uint16(dD)
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2348)) = uint8(dE)
	*(*uint8)(unsafe.Add(a, uint32(h)+2351)) = uint8(dD)
	*(*int64)(unsafe.Add(a, uint32(h)+2340)) = base.I64_extend_i32_u(dB) | base.I64_extend_i32_u(bq)<<32
	if gd == dE {
		goto bo
	}
	gv = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+2316)) = uint8(gv)
	gw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if gw != 99 {
		goto b
	}
bp:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+3196)), uint32(f9))
	gx = *(*int32)(unsafe.Add(a, uint32(h)))
	bw = *(*int32)(unsafe.Add(a, uint32(gx)+68))
	gy = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bw)+1260)), base.Ui32(int32(2))))
	gz = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bw)+1276)), uint32(gz))
	m.StepsLeft = b - 1
	Fn7353(m, bw)
	a = m.M
	b = m.StepsLeft
b:
	dP = 0
	base.MemoryFill(m, g, dP, int32(513))
	gA = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bi+int32(uint32(g)>>17)&4)+192)), base.Ui32(int32(1)<<(uint(int32(uint32(g)>>14))%32))))
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[39]))) = uint8(dP)
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40]))) = g + 528
	y = g + 16368
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = 0
	if l1 != 0 {
		goto bq
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if an == 0 {
		goto br
	}
	by = *(*int32)(unsafe.Add(a, uint32(an)+4))
	*(*int32)(unsafe.Add(a, uint32(by&-2))) = by&1 | y
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = an
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42]))) = by
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = y
bs:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = y
	dS = 164
bt:
	dT = dS + l0
	gB = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = gB | 128
	m.StepsLeft = b
	return 1
bj:
	bj = fH
	goto bk
bl:
	fI = 5
	fJ = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(fJ+172)))
	fK = *(*int32)(unsafe.Add(a, uint32(bk)+112))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+968))
	if fL != 0 {
		goto l
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	dp = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+2349)) = uint16(dp)
	dq = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2348)) = uint8(dq)
	*(*uint8)(unsafe.Add(a, uint32(h)+2351)) = uint8(dp)
	*(*int64)(unsafe.Add(a, uint32(h)+2340)) = base.I64_extend_i32_u(dn) | base.I64_extend_i32_u(bj)<<32
	if fM == dq {
		goto bu
	}
	f3 = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+2316)) = uint8(f3)
	f4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if f4 != 99 {
		goto l
	}
bv:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+3196)), uint32(fI))
	f5 = *(*int32)(unsafe.Add(a, uint32(h)))
	bp = *(*int32)(unsafe.Add(a, uint32(f5)+68))
	f6 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bp)+1260)), base.Ui32(int32(2))))
	f7 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bp)+1276)), uint32(f7))
	m.StepsLeft = b - 1
	Fn7353(m, bp)
	a = m.M
	b = m.StepsLeft
l:
	goto b
bu:
	fN = *(*int32)(unsafe.Add(a, uint32(h)))
	bl = *(*int32)(unsafe.Add(a, uint32(fN)+68))
	if bl != bk {
		goto t
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bk)+112))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+968))
	if fP&-2 == 2 {
		goto t
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bl)+112))
	dr = 1
	*(*uint8)(unsafe.Add(a, uint32(fQ)+3668)) = uint8(dr)
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+112))
	fR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ak)+4020)), base.Ui32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(ak)+944))
	if ds == 0 {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ak)+940))
	dt = ds << 2
	bn = dt - 4
	du = 28
	if bn&du != du {
		goto bw
	}
	dz = bm
bx:
	if uint32(bn) < 28 {
		goto u
	}
	r = dz
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = *(*int32)(unsafe.Add(a, uint32(r)))
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(fT)+2316)) = uint8(w)
	fU = *(*int32)(unsafe.Add(a, uint32(r+4)))
	*(*uint8)(unsafe.Add(a, uint32(fU)+2316)) = uint8(w)
	fV = *(*int32)(unsafe.Add(a, uint32(r+8)))
	*(*uint8)(unsafe.Add(a, uint32(fV)+2316)) = uint8(w)
	fW = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*uint8)(unsafe.Add(a, uint32(fW)+2316)) = uint8(w)
	fX = *(*int32)(unsafe.Add(a, uint32(r+16)))
	*(*uint8)(unsafe.Add(a, uint32(fX)+2316)) = uint8(w)
	fY = *(*int32)(unsafe.Add(a, uint32(r+20)))
	*(*uint8)(unsafe.Add(a, uint32(fY)+2316)) = uint8(w)
	fZ = *(*int32)(unsafe.Add(a, uint32(r+24)))
	*(*uint8)(unsafe.Add(a, uint32(fZ)+2316)) = uint8(w)
	f0 = *(*int32)(unsafe.Add(a, uint32(r+28)))
	*(*uint8)(unsafe.Add(a, uint32(f0)+2316)) = uint8(w)
	dA = r + 32
	if dA != bm+dt {
		r = dA
		goto by
	}
u:
	f1 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ak)+4020)), base.Ui32(int32(1))))
	f2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if f2 == 99 {
		goto bv
	}
	goto l
t:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	bo = bm
	dv = 0 - (int32(uint32(bn)>>2)+1)&7
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bo)))
	dw = 1
	*(*uint8)(unsafe.Add(a, uint32(fS)+2316)) = uint8(dw)
	dx = bo + 4
	dy = dv + dw
	if dy != 0 {
		bo = dx
		dv = dy
		goto bz
	}
	dz = dx
	goto bx
bm:
	bq = f8
	goto bn
bo:
	ge = *(*int32)(unsafe.Add(a, uint32(h)))
	bs = *(*int32)(unsafe.Add(a, uint32(ge)+68))
	if bs != br {
		goto v
	}
	gf = *(*int32)(unsafe.Add(a, uint32(br)+112))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+968))
	if gg&-2 == 2 {
		goto v
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bs)+112))
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(gh)+3668)) = uint8(dF)
	al = *(*int32)(unsafe.Add(a, uint32(bs)+112))
	gi = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(al)+4020)), base.Ui32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(al)+944))
	if dG == 0 {
		goto w
	}
	bt = *(*int32)(unsafe.Add(a, uint32(al)+940))
	dH = dG << 2
	bu = dH - 4
	dI = 28
	if bu&dI != dI {
		goto bA
	}
	dN = bt
bB:
	if uint32(bu) < 28 {
		goto w
	}
	s = dN
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = *(*int32)(unsafe.Add(a, uint32(s)))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(gk)+2316)) = uint8(x)
	gl = *(*int32)(unsafe.Add(a, uint32(s+4)))
	*(*uint8)(unsafe.Add(a, uint32(gl)+2316)) = uint8(x)
	gm = *(*int32)(unsafe.Add(a, uint32(s+8)))
	*(*uint8)(unsafe.Add(a, uint32(gm)+2316)) = uint8(x)
	gn = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*uint8)(unsafe.Add(a, uint32(gn)+2316)) = uint8(x)
	gp = *(*int32)(unsafe.Add(a, uint32(s+16)))
	*(*uint8)(unsafe.Add(a, uint32(gp)+2316)) = uint8(x)
	gq = *(*int32)(unsafe.Add(a, uint32(s+20)))
	*(*uint8)(unsafe.Add(a, uint32(gq)+2316)) = uint8(x)
	gr = *(*int32)(unsafe.Add(a, uint32(s+24)))
	*(*uint8)(unsafe.Add(a, uint32(gr)+2316)) = uint8(x)
	gs = *(*int32)(unsafe.Add(a, uint32(s+28)))
	*(*uint8)(unsafe.Add(a, uint32(gs)+2316)) = uint8(x)
	dO = s + 32
	if dO != bt+dH {
		s = dO
		goto bC
	}
w:
	gt = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(al)+4020)), base.Ui32(int32(1))))
	gu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if gu == 99 {
		goto bp
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	bv = bt
	dJ = 0 - (int32(uint32(bu)>>2)+1)&7
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bv)))
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(gj)+2316)) = uint8(dK)
	dL = bv + 4
	dM = dJ + dK
	if dM != 0 {
		bv = dL
		dJ = dM
		goto bD
	}
	dN = dL
	goto bB
bq:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if am == 0 {
		goto bE
	}
	bx = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(bx&-2))) = bx&1 | y
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = am
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42]))) = bx
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = y
bF:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = y
	dS = 92
	goto bt
bE:
	dQ = y | 1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42]))) = dQ
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = dQ
	goto bF
br:
	dR = y | 1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42]))) = dR
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = dR
	goto bs
}
func Fn3503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, W, X, bi, bj, s, bk, Y, Z, aa, ab, bl, bm, ac, bn, E int32
	var t, ad, ae, af, ag, ah, ai, bo, bp, aj, ak, al, bq, am, F, G int32
	var an, ao, br, bs, bt, ap, bu, bv, aq, bw, H, u, ar, as, at, au int32
	var av, bx, by, aw, bz, ax, I, J, ay, bA, az, aA, aB, aC, aD, bB int32
	var bC, aE, aF, bD, bE, e, aG, bF, k, bG, bH, i, c, bI, l, aH int32
	var bJ, bK, aI, bL, n, aJ, bM, aK, bN, aL, aM, bO, o, bP, K, bQ int32
	var bR, j, bS, f, aN, bT, bU, bV, bW, bX, aO, p, bY, L, bZ, v int32
	var b0, b1, aP, b2, aQ, b3, b4, g, b5, q, b6, aR, b7, aS, aT, aU int32
	var b8, aV, aW, aX, aY, b9, aZ, ca, cb, cc, d, a0, N, O, cd, P int32
	var ce, a1, cf, cg, ch, ci, cj, r, ck, Q, cl, w, cm, cn, co, a2 int32
	var a3, a4, cp, cq, cr, cs, ct, x, cu, a5, cv, y, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, R, a6, z, cF, cG, a7, S, A int64
	var cH, T, a8, B, a9, ba, U, cI, cJ, bb, cK, bc, cL, cM, bd, C int64
	var be, bf, bg, cN, cO, cP, cQ, V, bh, D int64
	_, _, _, _, _, _ = bT, bX, b6, ce, cf, cj
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if W == 2 {
		goto s
	}
	X = 52
t:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+X)+12))
	if bi == 0 {
		goto u
	}
v:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if s == 2 {
		goto h
	}
	bk = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bk)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if Z|aa != 0 {
		goto w
	}
	if Y&1 == 0 {
		goto h
	}
	ab = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aa
	cx = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	cy = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = cy
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = cx
	bl = ab & 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(bl)
h:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if uint32(bm) < 5 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if aE == 1 {
		goto z
	}
	aF = 52
A:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+aF)+12))
	if bD == 0 {
		goto B
	}
C:
	if l2 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	bH = Fn3602(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
s:
	X = 36
	goto t
u:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	if bj == 0 {
		aE = W
		goto i
	}
	goto v
E:
	if base.B2i32(ao == 0) == 0 {
		goto F
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	aE = bC
	goto i
w:
	ab = Y ^ 1
	goto x
G:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ac != 0 {
		goto H
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ao != 0 {
		goto I
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if bt == 2 {
		goto J
	}
	ap = 3544
K:
	m.StepsLeft = b - 1
	Fn3553(m, l0, bs+ap+832)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bu != 0 {
		goto c
	}
L:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if 5 <= uint32(bv) {
		goto G
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aq != 0 {
		goto M
	}
N:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if bA == s {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(s)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aA|aB != 0 {
		goto O
	}
	if s != 2 {
		goto d
	}
	aC = 0
	if az&1 == aC {
		goto d
	}
	aD = aC
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aB
	cz = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	cA = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = cA
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = cz
	bB = aD & 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(bB)
d:
	goto E
H:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	E = ac
	t = bn
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = E << 2
	ae = t + ad
	af = *(*int32)(unsafe.Add(a, uint32(ae-4)))
	if af&7 != 0 {
		F = t
		G = -1
		goto j
	}
	ag = ae - 8
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah&3 != 1 {
		F = t
		G = -2
		goto j
	}
	ai = int32(uint32(ah) >> 2)
	bo = *(*int32)(unsafe.Add(a, uint32(af)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(bo-16)))
	aj = ai - int32(uint32(bp)>>21)
	if uint32(aj) <= uint32(ai) {
		goto R
	}
	ak = 0
S:
	*(*int32)(unsafe.Add(a, uint32(ag))) = ak<<2 | 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(al+ad-4))))
	if bq&7 != 0 {
		goto T
	}
	am = -2
U:
	F = al
	G = am
j:
	an = G + E
	if an != 0 {
		E = an
		t = F
		goto Q
	}
	goto c
R:
	ak = aj
	goto S
T:
	am = -1
	goto U
I:
	m.StepsLeft = b - 1
	br = Fn3562(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		goto c
	}
	goto L
J:
	ap = 3540
	goto K
M:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	H = aq
	u = bw
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = H << 2
	as = u + ar
	at = *(*int32)(unsafe.Add(a, uint32(as-4)))
	if at&7 != 0 {
		I = u
		J = -1
		goto k
	}
	au = as - 8
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av&3 != 1 {
		I = u
		J = -2
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(at)+12))
	by = *(*int32)(unsafe.Add(a, uint32(bx-16)))
	*(*int32)(unsafe.Add(a, uint32(au))) = int32(uint32(by)>>19)&8188 + av
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aw+ar-4))))
	if bz&7 != 0 {
		goto W
	}
	ax = -2
X:
	I = aw
	J = ax
k:
	ay = J + H
	if ay != 0 {
		H = ay
		u = I
		goto V
	}
	goto N
W:
	ax = -1
	goto X
O:
	aD = az ^ 1
	goto P
F:
	m.StepsLeft = b
	return 0
Y:
	a5 = 0
	cv = m.G0
	y = cv - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	m.StepsLeft = b - 1
	cw = Fn10873(m, 8584077, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = cw
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ct = m.G0
	x = ct - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 127
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	m.StepsLeft = b - 1
	cu = Fn10873(m, 8584077, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = cu
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cp = *(*int32)(unsafe.Add(a, uint32(h)+3444))
	if cp == 0 {
		goto Y
	}
	cq = *(*int32)(unsafe.Add(a, uint32(h)+3440))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if l0 != cr {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)+3456))
	if cs == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3565(m, h+832, l2)
	a = m.M
	b = m.StepsLeft
l:
	m.StepsLeft = b
	return 1
z:
	aF = 36
	goto A
B:
	bE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	if bE == 0 {
		goto b
	}
	goto C
m:
	c = e + 976
	bI = m.G0
	l = bI - 16
	m.G0 = l
	switch i - 66 {
	case 0:
		goto aa
	case 1:
		j = 128
		goto e
	default:
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aH != 0 {
		goto ab
	}
	aI = 127
ac:
	if 66 <= uint32(i) {
		goto ad
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[45]))))
	n = bL
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(n) {
		goto af
	}
	aJ = n << 4
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[46]))))
	if bM == aI {
		j = n
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[47]))))
	if aK != 127 {
		n = aK
		goto ae
	}
	m.StepsLeft = b - 1
	bN = Fn3719(m, i)
	a = m.M
	b = m.StepsLeft
	aL = 66
	aM = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aM == 0 {
		K = aL
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(bO+aM-1))))
	if base.B2i32(o == 0)|base.B2i32(o == 127) != 0 {
		K = aL
		goto n
	}
	if 127 <= uint32(o) {
		goto ag
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(o<<4)+uint32(_consts[48]))))
	K = bP
n:
	m.StepsLeft = b - 1
	bQ = Fn3719(m, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	m.StepsLeft = b - 1
	bR = Fn10873(m, 8451942, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = bR
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	i = 22
	goto m
D:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+3220))
	if aG == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+3216))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(bF+aG-1))))
	if base.B2i32(k == 0)|base.B2i32(k == 127) != 0 {
		goto o
	}
	if 127 <= uint32(k) {
		goto Z
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(k<<4)+uint32(_consts[48]))))
	switch bG - 23 {
	case 0:
		goto ah
	default:
	case 7:
		i = 25
		goto m
	}
o:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8598627
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bS = m.G0
	f = bS - 16
	m.G0 = f
	aN = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aN == 0 {
		goto aj
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+aN-1))))
	m.StepsLeft = b - 1
	bX = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	cD = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	cE = *(*int64)(unsafe.Add(a, uint32(f)))
	R = cD + cE*1000000000
	aO = 127
	p = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bW == aO {
		goto ak
	}
	if p == 0 {
		aP = aO
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(bY+p-1))))
	if 127 <= uint32(L) {
		aP = L
		goto p
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(c - -64 + L<<3)))
	if uint64(a6) <= uint64(R) {
		goto al
	}
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(bZ)
	v = p
	z = a6
f:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(b0+v))) = uint8(j)
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = b1 + 1
	if 127 <= uint32(j) {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(c+j<<3)+64)) = z
	m.G0 = f + 16
	m.StepsLeft = b - 1
	b2 = Fn3602(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+3220))
	if aQ != 0 {
		goto an
	}
	g = 127
ao:
	b5 = m.G0
	q = b5 - 16
	m.G0 = q
	m.StepsLeft = b - 1
	b6 = Fn914(m, 25349928, q)
	a = m.M
	b = m.StepsLeft
	if uint32(g) < 127 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn10874(m, g, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	Fn10874(m, n, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	Fn10874(m, i, 66)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = l + 16
	goto ai
aa:
	j = 127
	goto e
ab:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+aH-1))))
	aI = bK
	goto ac
ag:
	m.StepsLeft = b - 1
	Fn10874(m, o, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	Fn10874(m, j, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	Fn10874(m, aP, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	bT = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	cB = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	cC = *(*int64)(unsafe.Add(a, uint32(f)))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	v = bU
	z = cB + cC*1000000000
	goto f
ak:
	v = p
	z = R
	goto f
al:
	v = p
	z = R
	goto f
an:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+3216))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+aQ-1))))
	g = b4
	goto ao
aq:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+3220))
	if b9 != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+3236))
	if aZ == 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+3232))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca+aZ-1))))
	if cb != 128 {
		goto a
	}
	cc = m.G0
	d = cc - 16
	m.G0 = d
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if a0 != 0 {
		goto ar
	}
	a3 = 0
	m.StepsLeft = b - 1
	Fn10874(m, a3, a3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	aY = 0
	m.StepsLeft = b - 1
	Fn10874(m, aY, aY)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aX = 0
	m.StepsLeft = b - 1
	Fn10874(m, aX, aX)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cF = int64(*(*int32)(unsafe.Add(a, uint32(q)+8)))
	cG = *(*int64)(unsafe.Add(a, uint32(q)))
	a7 = cF + cG*1000000000
	aR = c - -64 + g<<3
	S = *(*int64)(unsafe.Add(a, uint32(aR)))
	if uint64(a7) < uint64(S) {
		goto au
	}
	A = a7
av:
	if g != 0 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = A
	aT = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aT == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aT - 1
	cH = *(*int64)(unsafe.Add(a, uint32(c)+64))
	T = cH
ax:
	a8 = 9223372036854775807
	B = A - T
	if uint64(a8) <= uint64(B) {
		goto ay
	}
	a9 = B
az:
	if 0 < B {
		goto aA
	}
	ba = B
aB:
	if uint64(T) < uint64(A) {
		goto aC
	}
	U = ba
aD:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aU != 0 {
		goto aE
	}
aF:
	*(*int64)(unsafe.Add(a, uint32(aR))) = 0
	aW = c + g<<3
	cJ = *(*int64)(unsafe.Add(a, uint32(aW)+1104))
	*(*int64)(unsafe.Add(a, uint32(aW)+1104)) = cJ + U
	m.G0 = q + 16
	goto aq
au:
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(b7)
	A = S
	goto av
aw:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aS == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aS - 1
	T = S
	goto ax
ay:
	a9 = a8
	goto az
aA:
	ba = int64(-9223372036854775807 - 1)
	goto aB
aC:
	U = a9
	goto aD
aE:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aV = b8 + aU*2176 + g<<3 - 2072
	cI = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = cI + U
	goto aF
a:
	if b2 != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	Fn10874(m, a4, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	N = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = N
	if N == 0 {
		goto r
	}
	O = N
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(cd+O-1))))
	if uint32((P-127)&255) < 2 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = O - 1
	if P != 0 {
		goto aH
	}
	bb = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	ce = Fn914(m, 25349928, d)
	a = m.M
	b = m.StepsLeft
	cK = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	bc = 9223372036854775807
	cL = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	cM = *(*int64)(unsafe.Add(a, uint32(d)))
	bd = cL + cM*1000000000
	C = bd - bb
	if uint64(bc) <= uint64(C) {
		goto aI
	}
	be = C
aJ:
	if 0 < C {
		goto aK
	}
	bf = C
aL:
	if uint64(bb) < uint64(bd) {
		goto aM
	}
	bg = bf
aN:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = cK + bg
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if a1 == 0 {
		goto aO
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch+a1-1))))
	m.StepsLeft = b - 1
	cj = Fn914(m, 25349928, d)
	a = m.M
	b = m.StepsLeft
	cP = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	cQ = *(*int64)(unsafe.Add(a, uint32(d)))
	V = cP + cQ*1000000000
	r = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ci == 127 {
		goto aP
	}
	if r == 0 {
		goto aQ
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(ck+r-1))))
	if 127 <= uint32(Q) {
		a4 = Q
		goto q
	}
	bh = *(*int64)(unsafe.Add(a, uint32(c - -64 + Q<<3)))
	if uint64(bh) <= uint64(V) {
		goto aR
	}
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(cl)
	w = r
	D = bh
g:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(cm+w))) = uint8(cn)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = D
	co = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = co + 1
aS:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if a2 != 0 {
		O = a2
		goto aG
	}
r:
	m.G0 = d + 16
	goto a
aH:
	m.StepsLeft = b - 1
	Fn3730(m, c, P)
	a = m.M
	b = m.StepsLeft
	goto aS
aI:
	be = bc
	goto aJ
aK:
	bf = int64(-9223372036854775807 - 1)
	goto aL
aM:
	bg = be
	goto aN
aO:
	m.StepsLeft = b - 1
	cf = Fn914(m, 25349928, d)
	a = m.M
	b = m.StepsLeft
	cN = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	cO = *(*int64)(unsafe.Add(a, uint32(d)))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	w = cg
	D = cN + cO*1000000000
	goto g
aP:
	w = r
	D = V
	goto g
aQ:
	a4 = 127
	goto q
aR:
	w = r
	D = V
	goto g
}
func Fn4081(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var o, H, aR, I, u, h, J, d, v, i, j, k, c, l, e, w int32
	var K, L, N, f, x, y, O, z, aS, P, Q, R, A, S, T, g int32
	var aT, U, V, W, aU, X, Y, aV, Z, aa, aW, ab, ac, ad, aX, ae int32
	var af, B, C, ag, ah, ai, aj, ak, al, am, an, n, ao, ap, aq, ar int32
	var D, as, at, au, p, q, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, r, s, aG, aH, aI, aJ, E, aK, F, aL, aM, aY, t, aN int32
	var aO, G, aP, aZ, a0, a1, a2, a3, aQ, a4, a5, a6, a7, a8, a9 int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o < 2 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = aR
	u = H + 8
	h = 1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int64)(unsafe.Add(a, uint32(u)))
	if uint32(I+1) < uint32(base.I32_wrap_i64(aO)) {
		goto e
	}
	if h == o {
		goto b
	}
	d = h
	v = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int64)(unsafe.Add(a, uint32(i+v<<3)))
	j = base.I32_wrap_i64(int64(uint64(G) >> 32))
	k = base.I32_wrap_i64(G)
	c = d
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = c << 3
	e = c
	w = i - 8 + l
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 0
	if e <= K {
		f = K
		goto i
	}
	aP = *(*int64)(unsafe.Add(a, uint32(w)))
	if uint32(j+1) < uint32(base.I32_wrap_i64(aP)) {
		goto j
	}
	L = 1
	N = e - L
	if uint32(k) <= uint32(base.I32_wrap_i64(int64(uint64(aP)>>32))+L) {
		e = N
		w = w - 8
		goto h
	}
	f = N + 1
i:
	if c == f {
		goto k
	}
	af = f << 3
	B = i + af
	C = f + 1
	if c == C {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l+i-4)))
	if uint32(j) < uint32(ak) {
		goto m
	}
	al = j
n:
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(k) < uint32(am) {
		goto o
	}
	an = am
p:
	if d <= c {
		goto a
	}
	n = d - c
	if c <= f {
		goto q
	}
	aC = 0
	if c+1 != d {
		goto r
	}
	aK = aC
s:
	F = 3
	aL = aK << (uint(F) % 32)
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int64)(unsafe.Add(a, uint32(aM+c<<(uint(F)%32)+aL)))
	*(*int64)(unsafe.Add(a, uint32(aL+(aM+C<<(uint(F)%32))))) = a9
a:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(aY+af))) = base.I64_extend_i32_u(an) | base.I64_extend_i32_u(al)<<32
	t = d - c + f + 1
c:
	aN = v + 1
	if aN < o {
		d = t
		v = aN
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
b:
	m.StepsLeft = b
	return
e:
	J = h + 1
	if o != J {
		I = base.I32_wrap_i64(int64(uint64(aO) >> 32))
		u = u + 8
		h = J
		goto d
	}
	goto b
j:
	c = e - 1
	goto g
k:
	if c < d {
		goto t
	}
	ae = i
u:
	*(*int64)(unsafe.Add(a, uint32(ae+c<<3))) = G
	t = d + 1
	goto c
t:
	x = d - c
	y = x & 3
	if y != 0 {
		goto v
	}
	A = x
w:
	if uint32(c-d) <= 4294967292 {
		goto x
	}
y:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = aX
	goto u
v:
	O = y
	z = d << 3
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = aS + z
	Q = 8
	aZ = *(*int64)(unsafe.Add(a, uint32(P-Q)))
	*(*int64)(unsafe.Add(a, uint32(P))) = aZ
	R = O - 1
	if R != 0 {
		O = R
		z = z - Q
		goto z
	}
	A = x - y
	goto w
x:
	S = 3
	T = A + 4
	g = A<<(uint(S)%32) + c<<(uint(S)%32) - 32
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = aT + g
	V = 32
	W = 24
	a0 = *(*int64)(unsafe.Add(a, uint32(U+W)))
	*(*int64)(unsafe.Add(a, uint32(U+V))) = a0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = aU + g
	Y = 16
	a1 = *(*int64)(unsafe.Add(a, uint32(X+Y)))
	*(*int64)(unsafe.Add(a, uint32(X+W))) = a1
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = aV + g
	aa = 8
	a2 = *(*int64)(unsafe.Add(a, uint32(Z+aa)))
	*(*int64)(unsafe.Add(a, uint32(Z+Y))) = a2
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = aW + g
	a3 = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(ab+aa))) = a3
	ac = 4
	ad = T - ac
	if ac < ad {
		T = ad
		g = g - V
		goto A
	}
	goto y
l:
	aQ = *(*int64)(unsafe.Add(a, uint32(B)))
	ag = base.I32_wrap_i64(int64(uint64(aQ) >> 32))
	if uint32(ag) < uint32(j) {
		goto B
	}
	ah = ag
C:
	ai = base.I32_wrap_i64(aQ)
	if uint32(k) < uint32(ai) {
		goto D
	}
	aj = ai
E:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(ah)<<32 | base.I64_extend_i32_u(aj)
	t = d
	goto c
B:
	ah = j
	goto C
D:
	aj = k
	goto E
m:
	al = ak
	goto n
o:
	an = k
	goto p
q:
	if n&1 != 0 {
		goto F
	}
	D = n
G:
	if d == c+1 {
		goto a
	}
	as = D << 3
	at = 0
	if at < e {
		goto H
	}
	au = at
I:
	p = as + au<<3
	q = as + l - 8
	av = D + 2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int64)(unsafe.Add(a, uint32(q+aw)))
	*(*int64)(unsafe.Add(a, uint32(aw+p))) = a5
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = 8
	a6 = *(*int64)(unsafe.Add(a, uint32(q+ax-ay)))
	*(*int64)(unsafe.Add(a, uint32(ax+p-ay))) = a6
	az = 16
	aA = 2
	aB = av - aA
	if aA < aB {
		p = p - az
		q = q - az
		av = aB
		goto J
	}
	goto a
F:
	ao = n - 1
	ap = 3
	aq = ao << (uint(ap) % 32)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int64)(unsafe.Add(a, uint32(ar+l+aq)))
	*(*int64)(unsafe.Add(a, uint32(aq+(ar+C<<(uint(ap)%32))))) = a4
	D = ao
	goto G
H:
	au = e
	goto I
r:
	aD = 0
	if aD < e {
		goto K
	}
	aE = aD
L:
	aF = aC
	r = aE<<3 + 16
	s = l
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = 8
	a7 = *(*int64)(unsafe.Add(a, uint32(aG+s)))
	*(*int64)(unsafe.Add(a, uint32(aG+r-aH))) = a7
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int64)(unsafe.Add(a, uint32(aI+s+aH)))
	*(*int64)(unsafe.Add(a, uint32(aI+r))) = a8
	aJ = 16
	E = aF + 2
	if n&-2 != E {
		aF = E
		r = r + aJ
		s = s + aJ
		goto M
	}
	if n&1 == 0 {
		goto a
	}
	aK = E
	goto s
K:
	aE = e
	goto L
}
func Fn4116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bQ, d, f, aL, aM, o, aN, aO, aP, ae, H, y, bR, bS, aQ, bT int32
	var C, I, bU, J, c, bV, h, K, af, bW, bX, s, ag, bY, D, bZ int32
	var b0, aR, p, b1, b2, A, ah, L, b3, b4, aS, aT, q, ai, b5, E int32
	var b6, b7, aU, r, b8, b9, B, aj, N, ca, cb, aV, cc, e, cd, O int32
	var g, P, ak, Q, aW, al, ce, F, aX, aY, cf, i, aZ, a0, a1, am int32
	var R, t, cg, ch, a2, ci, a3, cj, ck, a4, cl, an, cm, cn, co, cp int32
	var ao, cq, cr, cs, ct, cu, cv, cw, a5, cx, cy, cz, cA, cB, ap, cC int32
	var cD, cE, cF, cG, cH, cI, a6, cJ, a7, cK, a8, a9, cL, u, S, ba int32
	var aq, bb, bc, cM, cN, ar, cO, cP, bd, cQ, be, cR, v, T, bf, as int32
	var bg, bh, cS, cT, at, cU, cV, cW, cX, au, bi, cY, cZ, bj, c0, c1 int32
	var bk, bl, c2, w, U, bm, av, bn, bo, c3, c4, aw, c5, c6, bp, c7 int32
	var bq, c8, x, V, br, ax, bs, bt, c9, da, ay, db, dc, bu, dd, de int32
	var W, df, bv, bw, G, az, z, dg, dh, di, X, aA, bx, aB, by, aC int32
	var bz, aD, aE, bA, dj, bB, bC, bD, bE, aF, bF, j, k, dk, bG, dl int32
	var bH, dm, dn, do, dp, dq, dr, bI, bJ, aG, Y, ds, Z, dt, bK, du int32
	var bL, dv, dw, dx, dy, dz, bM, aH, bN, aI, aJ, dA, aK, dB, dC, dD int32
	var l, dE, aa, ab, dF, dG, n, dH, ac, ad, dI int32
	var bO, bP, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ce, cu, cy, cG, cI, cN, cP, cT, cV, cZ, c4, c6, da, dc, dh, dt
	_, _, _ = dv, dz, dC
	bQ = m.G0
	d = bQ - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aL == 0 {
		goto n
	}
	o = aL
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if uint32(l1) < uint32(aN) {
		goto o
	}
	if uint32(l1) <= uint32(aN) {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aP != 0 {
		o = aP
		goto d
	}
	ae = o
	H = o + 4
e:
	m.StepsLeft = b - 1
	y = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l1
	bR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(H))) = y
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if aQ != 0 {
		goto q
	}
	C = y
r:
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bU = base.B2i32(I == C)
	*(*uint8)(unsafe.Add(a, uint32(C)+12)) = uint8(bU)
	if I == C {
		goto a
	}
	J = C
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if bV != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K == c {
		goto t
	}
	if K == 0 {
		goto f
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	if b4 != 0 {
		goto f
	}
	aS = K
u:
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(base.B2i32(I == h))
	*(*uint8)(unsafe.Add(a, uint32(aS)+12)) = uint8(aT)
	if h != I {
		J = h
		goto s
	}
a:
	cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cb + aV
	cc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cc + aV
c:
	e = l0 + 4
	cd = m.G0
	O = cd - 16
	m.G0 = O
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == 0 {
		goto g
	}
	P = g + 4
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ak == 0 {
		goto v
	}
	Q = ak
	aW = P
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	ce = base.B2i32(uint32(al) < uint32(l1))
	if uint32(al) < uint32(l1) {
		goto x
	}
	F = Q
y:
	if uint32(al) < uint32(l1) {
		goto z
	}
	aX = 0
A:
	aY = *(*int32)(unsafe.Add(a, uint32(Q+aX)))
	if aY != 0 {
		Q = aY
		aW = F
		goto w
	}
	if F != P {
		goto B
	}
C:
	i = ak
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(l1) < uint32(aZ) {
		goto D
	}
	if uint32(l1) <= uint32(aZ) {
		goto E
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a1 != 0 {
		i = a1
		goto h
	}
	am = i
	R = i + 4
i:
	m.StepsLeft = b - 1
	t = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l1
	cg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = cg
	*(*int32)(unsafe.Add(a, uint32(R))) = t
	ch = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if a2 != 0 {
		goto G
	}
	a3 = t
H:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn3977(m, cj, a3)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ck + a4
	cl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cl + a4
	an = t
j:
	cm = *(*int32)(unsafe.Add(a, uint32(an)+20))
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if cn == 1 {
		goto I
	}
J:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*uint8)(unsafe.Add(a, uint32(O)+15)) = uint8(cw)
	a5 = 1
	m.StepsLeft = b - 1
	cx = Fn3887(m, cv, O+15, a5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cy = Fn658(m, cx, cm)
	a = m.M
	b = m.StepsLeft
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if cz != a5 {
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	cB = Fn3887(m, cA, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	ap = 1
	m.StepsLeft = b - 1
	cC = Fn3887(m, cB, 8578998, ap)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cD = Fn3887(m, cC, 8573190, ap)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	cF = Fn658(m, cD, cE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cG = Fn3887(m, cF, 8478658, ap)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = O + 16
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	cI = Fn3887(m, cH, 8539830, 2)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if cJ <= 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	cK = *(*int32)(unsafe.Add(a, uint32(a6)))
	bO = *(*int64)(unsafe.Add(a, uint32(cK)))
	a8 = base.I32_wrap_i64(bO)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a8
	a9 = d + 4
	cL = m.G0
	u = cL - 48
	m.G0 = u
	S = *(*int32)(unsafe.Add(a, uint32(a9)))
	if S <= 65535 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = S
	ar = u + 35
	m.StepsLeft = b - 1
	Fn3707(m, ar, 8389327, u+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cO = Fn1018(m, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cP = Fn3887(m, a7, ar, cO)
	a = m.M
	b = m.StepsLeft
L:
	m.G0 = u + 48
	bd = base.I32_wrap_i64(int64(uint64(bO) >> 32))
	if a8 != bd {
		goto M
	}
N:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if cX < 2 {
		goto k
	}
	au = 8
	bi = 1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	cZ = Fn3887(m, cY, 8629913, 1)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	bP = *(*int64)(unsafe.Add(a, uint32(c1+au)))
	bk = base.I32_wrap_i64(bP)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bk
	bl = d + 4
	c2 = m.G0
	w = c2 - 48
	m.G0 = w
	U = *(*int32)(unsafe.Add(a, uint32(bl)))
	if U <= 65535 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = U
	aw = w + 35
	m.StepsLeft = b - 1
	Fn3707(m, aw, 8389327, w+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c5 = Fn1018(m, aw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c6 = Fn3887(m, bj, aw, c5)
	a = m.M
	b = m.StepsLeft
Q:
	m.G0 = w + 48
	bp = base.I32_wrap_i64(int64(uint64(bP) >> 32))
	if bk != bp {
		goto R
	}
S:
	bu = bi + 1
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	if bu < de {
		au = au + 8
		bi = bu
		goto O
	}
k:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == 0 {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if df == 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(W)))
	bw = W + 4
	if bv == bw {
		goto b
	}
	G = bv
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(G)+16))
	z = *(*int32)(unsafe.Add(a, uint32(G)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	dh = Fn3887(m, dg, 8627149, 2)
	a = m.M
	b = m.StepsLeft
	if 2147483639 <= uint32(z) {
		goto U
	}
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	if 11 <= uint32(z) {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(z)
	bx = d + 4
	if z == 0 {
		aG = bx
		goto l
	}
	aB = bx
W:
	by = z << 2
	aC = by - 4
	bz = 28
	if aC&bz == bz {
		goto X
	}
	aD = aB
	aE = az
	bA = 0 - (int32(uint32(aC)>>2)+1)&7
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(dj)
	bB = aE + 4
	bC = 1
	bD = aD + bC
	bE = bA + bC
	if bE != 0 {
		aD = bD
		aE = bB
		bA = bE
		goto Y
	}
	aF = bD
	bF = bB
Z:
	if uint32(aC) < 28 {
		aG = aF
		goto l
	}
	j = aF
	k = bF
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(dk)
	bG = 4
	dl = *(*int32)(unsafe.Add(a, uint32(k+bG)))
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(dl)
	bH = 8
	dm = *(*int32)(unsafe.Add(a, uint32(k+bH)))
	*(*uint8)(unsafe.Add(a, uint32(j+2))) = uint8(dm)
	dn = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*uint8)(unsafe.Add(a, uint32(j+3))) = uint8(dn)
	do = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*uint8)(unsafe.Add(a, uint32(j+bG))) = uint8(do)
	dp = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*uint8)(unsafe.Add(a, uint32(j+5))) = uint8(dp)
	dq = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*uint8)(unsafe.Add(a, uint32(j+6))) = uint8(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*uint8)(unsafe.Add(a, uint32(j+7))) = uint8(dr)
	bI = j + bH
	bJ = k + 32
	if bJ != az+by {
		j = bI
		k = bJ
		goto aa
	}
	aG = bI
l:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(Y)
	ds = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d)+15)))
	dt = base.B2i32(Z < Y)
	if Z < Y {
		goto ab
	}
	bK = d + 4
ac:
	du = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Z < Y {
		goto ad
	}
	bL = Z
ae:
	m.StepsLeft = b - 1
	dv = Fn3887(m, di, bK, bL)
	a = m.M
	b = m.StepsLeft
	dw = int32(*(*int8)(unsafe.Add(a, uint32(d)+15)))
	if dw < 0 {
		goto af
	}
ag:
	dy = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	dz = Fn3887(m, dy, 8627150, 1)
	a = m.M
	b = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bM != 0 {
		goto ah
	}
	aI = G
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aI != dA {
		aI = aJ
		goto ai
	}
	aK = aJ
aj:
	if aK != bw {
		G = aK
		goto T
	}
b:
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	dC = Fn3887(m, dB, 8539784, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 16
	m.StepsLeft = b
	return 0
ak:
	dG = m.G0
	n = dG + -64
	m.G0 = n
	dH = int32(*(*uint16)(unsafe.Add(a, _consts[50])))
	*(*uint16)(unsafe.Add(a, uint32(n)+48)) = uint16(dH)
	dP = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = dP
	dQ = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = dQ
	dR = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = dR
	dS = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = dS
	dT = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dT
	dU = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(n))) = dU
	if X == 0 {
		goto m
	}
	ac = X
	ad = 32
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(ac&15)+uint32(_consts[57]))))
	*(*uint8)(unsafe.Add(a, uint32(n+ad))) = uint8(dI)
	if uint32(ac) < 16 {
		goto m
	}
	if 17 < uint32(ad) {
		ac = int32(uint32(ac) >> 4)
		ad = ad - 1
		goto al
	}
m:
	m.StepsLeft = b - 1
	Fn10871(m, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn155(m, 8493326)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dD = m.G0
	l = dD + -64
	m.G0 = l
	dE = int32(*(*uint16)(unsafe.Add(a, _consts[50])))
	*(*uint16)(unsafe.Add(a, uint32(l)+48)) = uint16(dE)
	dJ = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = dJ
	dK = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = dK
	dL = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = dM
	dN = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = dN
	dO = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(l))) = dO
	aa = 24
	ab = 32
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aa&15)+uint32(_consts[57]))))
	*(*uint8)(unsafe.Add(a, uint32(l+ab))) = uint8(dF)
	if uint32(aa) < 16 {
		goto an
	}
	if 17 < uint32(ab) {
		aa = int32(uint32(aa) >> 4)
		ab = ab - 1
		goto am
	}
an:
	m.StepsLeft = b - 1
	Fn10871(m, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aM = f + 4
	ae = aM
	H = aM
	goto e
o:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if aO != 0 {
		o = aO
		goto d
	}
	ae = o
	H = o
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	C = bT
	goto r
ao:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q != J {
		goto ap
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto aq
	}
	E = h
ar:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = E
	b6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if b6 == c {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = q
at:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aU = q
	r = b7
au:
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(aU)+12)) = uint8(b8)
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(b9)
	B = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aj
	if aj != 0 {
		goto av
	}
aw:
	N = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = N
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	if ca == r {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = B
ay:
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	goto a
f:
	goto ao
t:
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if af == 0 {
		goto az
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(af)+12)))
	if bW == 0 {
		aS = af
		goto u
	}
az:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if bX == J {
		goto aA
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	if ag != 0 {
		goto aB
	}
	D = h
aC:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = D
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if bZ == c {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s
aE:
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aR = s
	p = b0
aF:
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(aR)+12)) = uint8(b1)
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(b2)
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto aG
	}
aH:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = L
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if b3 == p {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = A
aJ:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = A
	goto a
aA:
	aR = c
	p = h
	goto aF
aB:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = c
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = bY
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(D))) = s
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = p
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(L))) = A
	goto aJ
ap:
	aU = c
	r = h
	goto au
aq:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = c
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = b5
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = r
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(N))) = B
	goto ay
F:
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	am = P
	R = P
	goto i
x:
	F = aW
	goto y
z:
	aX = 4
	goto A
B:
	cf = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if uint32(cf) <= uint32(l1) {
		an = F
		goto j
	}
	goto C
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a0 != 0 {
		i = a0
		goto h
	}
	am = i
	R = i
	goto i
E:
	an = i
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	a3 = ci
	goto H
I:
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	cp = Fn3887(m, co, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	ao = 1
	m.StepsLeft = b - 1
	cq = Fn3887(m, cp, 8578743, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cr = Fn3887(m, cq, 8573190, ao)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	ct = Fn658(m, cr, cs)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cu = Fn3887(m, ct, 8478658, ao)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	ba = S & 65535
	*(*int32)(unsafe.Add(a, uint32(u))) = ba
	aq = u + 35
	if uint32(ba) < 256 {
		goto aK
	}
	bb = 8401501
aL:
	if uint32((S-33)&65535) < 94 {
		goto aM
	}
	bc = bb
aN:
	m.StepsLeft = b - 1
	Fn3886(m, aq, bc, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cM = Fn1018(m, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cN = Fn3887(m, a7, aq, cM)
	a = m.M
	b = m.StepsLeft
	goto L
aK:
	bb = 8401508
	goto aL
aM:
	bc = 8534825
	goto aN
M:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	be = Fn3887(m, cQ, 8582501, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bd
	cR = m.G0
	v = cR - 48
	m.G0 = v
	T = *(*int32)(unsafe.Add(a, uint32(a9)))
	if T <= 65535 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = T
	at = v + 35
	m.StepsLeft = b - 1
	Fn3707(m, at, 8389327, v+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cU = Fn1018(m, at)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cV = Fn3887(m, be, at, cU)
	a = m.M
	b = m.StepsLeft
aP:
	m.G0 = v + 48
	goto N
aO:
	bf = T & 65535
	*(*int32)(unsafe.Add(a, uint32(v))) = bf
	as = v + 35
	if uint32(bf) < 256 {
		goto aQ
	}
	bg = 8401501
aR:
	if uint32((T-33)&65535) < 94 {
		goto aS
	}
	bh = bg
aT:
	m.StepsLeft = b - 1
	Fn3886(m, as, bh, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cS = Fn1018(m, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cT = Fn3887(m, be, as, cS)
	a = m.M
	b = m.StepsLeft
	goto aP
aQ:
	bg = 8401508
	goto aR
aS:
	bh = 8534825
	goto aT
P:
	bm = U & 65535
	*(*int32)(unsafe.Add(a, uint32(w))) = bm
	av = w + 35
	if uint32(bm) < 256 {
		goto aU
	}
	bn = 8401501
aV:
	if uint32((U-33)&65535) < 94 {
		goto aW
	}
	bo = bn
aX:
	m.StepsLeft = b - 1
	Fn3886(m, av, bo, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c3 = Fn1018(m, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c4 = Fn3887(m, bj, av, c3)
	a = m.M
	b = m.StepsLeft
	goto Q
aU:
	bn = 8401508
	goto aV
aW:
	bo = 8534825
	goto aX
R:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	bq = Fn3887(m, c7, 8582501, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bp
	c8 = m.G0
	x = c8 - 48
	m.G0 = x
	V = *(*int32)(unsafe.Add(a, uint32(bl)))
	if V <= 65535 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = V
	ay = x + 35
	m.StepsLeft = b - 1
	Fn3707(m, ay, 8389327, x+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	db = Fn1018(m, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dc = Fn3887(m, bq, ay, db)
	a = m.M
	b = m.StepsLeft
aZ:
	m.G0 = x + 48
	goto S
aY:
	br = V & 65535
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	ax = x + 35
	if uint32(br) < 256 {
		goto a0
	}
	bs = 8401501
a1:
	if uint32((V-33)&65535) < 94 {
		goto a2
	}
	bt = bs
a3:
	m.StepsLeft = b - 1
	Fn3886(m, ax, bt, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c9 = Fn1018(m, ax)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	da = Fn3887(m, bq, ax, c9)
	a = m.M
	b = m.StepsLeft
	goto aZ
a0:
	bs = 8401508
	goto a1
a2:
	bt = 8534825
	goto a3
V:
	X = z | 7 + 1
	m.StepsLeft = b - 1
	aA = Fn1061(m, X)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X | -2147483648
	aB = aA
	goto W
X:
	aF = aB
	bF = az
	goto Z
ab:
	bK = ds
	goto ac
ad:
	bL = du
	goto ae
af:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn1062(m, dx)
	a = m.M
	b = m.StepsLeft
	goto ag
ah:
	aH = bM
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bN != 0 {
		aH = bN
		goto a4
	}
	aK = aH
	goto aj
}
func Fn5085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ab, b, f, ac, ad, y, z, ae, af, A, i, ag, ah, j, ai, aj int32
	var ak, al, am, B, C, k, g, an, ao, l, ap, aq, ar, as, n, at int32
	var au, D, E, av, aw, ax, F, G, H, ay, o, p, az, aA, aB, aC int32
	var aD, q, aE, aF, aG, aH, I, h, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, J, K, aU, L, aV, aW, aX, aY, N, aZ, a0, a1 int32
	var a2, O, r, a3, a4, a5, s, a6, a7, P, a8, t, a9, ba, d, bb int32
	var bc, bd, be, Q, bf, bg int32
	var bh, bi, R, bj, S, T, U, bk, V, bl, u, W, X, Y, bm, e int64
	var v, w, x int64
	var Z, aa float64
	ab = m.G0
	b = ab - 128
	m.G0 = b
	f = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(ad+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 116
	if y == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	bh = *(*int64)(unsafe.Add(a, uint32(ae+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(bh)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 116
	af = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 88
	A = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	i = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	j = b + 96
	m.StepsLeft = c - 1
	ai = Fn5083(m, l1, b+124, ah+1668, j)
	a = m.M
	c = m.StepsLeft
	if ai == i {
		d = i
		goto a
	}
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(b)+100)))
	if bi<<32 == -523986010112 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 44
	R = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358400
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 72
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+112)))
	S = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj | S
	T = int64(*(*uint32)(unsafe.Add(a, uint32(l3))))
	if T == 0 {
		goto k
	}
	U = T | S
l:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	bk = int64(*(*uint32)(unsafe.Add(a, uint32(b)+124)))
	V = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk | V
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	am = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	B = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	C = 16
	k = b + C
	g = b + 24
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(an-C))) = bl
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(ao-B))) = u
	if u&-4294967296 != V {
		goto c
	}
	l = base.I32_wrap_i64(u)
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+6)))
	if as&2 == 0 {
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(j)))
	if W&-4294967296 != -498216206336 {
		goto b
	}
	n = base.I32_wrap_i64(W)
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	D = *(*int32)(unsafe.Add(a, uint32(au)))
	if base.B2i32(D != 25515568)&base.B2i32(D != 25515592) != 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(n+16)))
	if X&96 != 0 {
		goto b
	}
	E = base.I32_wrap_i64(X)
	if E&128|base.B2i32(E&7 == 6) != 0 {
		goto b
	}
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(n+32))))
	if Y == 0 {
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Y))+8)))
	if av&14 == 0 {
		goto c
	}
b:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(l+56)))
	F = *(*int32)(unsafe.Add(a, uint32(ax)+840))
	if F != 0 {
		goto m
	}
	G = l
n:
	*(*int64)(unsafe.Add(a, uint32(aw-8))) = base.I64_extend_i32_u(G) | -498216206336
c:
	m.StepsLeft = c - 1
	H = Fn5155(m, l1, g, 0, 0)
	a = m.M
	c = m.StepsLeft
	if H != 0 {
		goto o
	}
p:
	if H != 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	d = i
a:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	Q = d
r:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	m.G0 = b + 128
	m.StepsLeft = c
	return Q
i:
	z = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 469, z, 1)
	a = m.M
	c = m.StepsLeft
	Q = z
	goto r
j:
	m.StepsLeft = c - 1
	aj = Fn6863(m, l1, b+112, l3, l4)
	a = m.M
	c = m.StepsLeft
	d = aj
	goto a
k:
	U = -532575944704
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(O)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	s = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if s != 1 {
		goto s
	}
	m.StepsLeft = c - 1
	a6 = Fn5002(m, l1, b+112, b+32)
	a = m.M
	c = m.StepsLeft
	if a6 == 0 {
		t = r
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	P = a7
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if P != a8 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	t = 1
f:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	d = t
	goto a
m:
	G = F
	goto n
o:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	bm = *(*int64)(unsafe.Add(a, uint32(ay-16)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bm
	goto p
q:
	e = *(*int64)(unsafe.Add(a, uint32(b)+16))
	v = e & -4294967296
	if v != -541165879296 {
		goto v
	}
	h = base.B2i32(base.I32_wrap_i64(e) != 0)
d:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358400
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if h == 0 {
		goto g
	}
w:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if aU&48 == 0 {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(K)+8))
	N = aY & 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(base.B2i32(N == 0))
	if N != 0 {
		O = J
		goto e
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	d = 1
	goto a
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358400
	aS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	goto w
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 440
	d = 1
	goto a
A:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	goto g
B:
	if e&-17179869184 == -532575944704 {
		goto A
	}
	if uint64(e) <= 18446743528248705023 {
		goto C
	}
	if v == -485331304448 {
		goto z
	}
	w = *(*int64)(unsafe.Add(a, uint32(k)))
	x = w & -4294967296
	if x != -493921239040 {
		goto D
	}
E:
	aH = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w))+4))
	I = base.B2i32(aH != 0)
F:
	h = I
	goto d
v:
	if v != -515396075520 {
		goto B
	}
	h = base.B2i32(base.I32_wrap_i64(e) != 0)
	goto d
C:
	Z = base.F64_reinterpret_i64(e)
	aa = float64(0)
	h = base.F64_gt(Z, aa) | base.F64_lt(Z, aa)
	goto d
G:
	o = base.I32_wrap_i64(w)
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if az&48 != 0 {
		q = p
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if aB != 25437567 {
		q = p
		goto h
	}
	m.StepsLeft = c - 1
	aC = Fn5119(m, o)
	a = m.M
	c = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	q = aD
h:
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	I = base.B2i32(aG&64 == 0)
	goto F
D:
	if x == -489626271744 {
		goto E
	}
	if x == -498216206336 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
x:
	L = 0
	m.StepsLeft = c - 1
	aV = Fn5034(m, l1, b+112, b+8)
	a = m.M
	c = m.StepsLeft
	if aV == L {
		d = L
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aW != 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	O = aX
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	P = s
	goto t
u:
	m.StepsLeft = c - 1
	Fn11038(m, l1, 441, 0, 1)
	a = m.M
	c = m.StepsLeft
	t = r
	goto f
}
func Fn5087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var V, b, t, W, X, u, v, Y, Z, g, h, aa, ab, i, ac, ad int32
	var ae, af, w, f, x, y, ag, ah, j, ai, aj, ak, al, k, am, an int32
	var z, A, ao, ap, aq, B, C, D, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, l, n, aU, aV, aW, aX, aY, o, aZ, a0, a1 int32
	var a2, E, a3, a4, a5, a6, a7, F, a8, G, a9, ba, bb, H, I, d int32
	var bc, bd, be, bf, J, bg, bh int32
	var bi, bj, bk, K, L, N, O, P, bl, p, Q, R, S, bm, e, q int64
	var r, s int64
	var T, U float64
	V = m.G0
	b = V - 144
	m.G0 = b
	t = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(X+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 60
	if u == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	bi = *(*int64)(unsafe.Add(a, uint32(Y+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(bi)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 60
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 32
	g = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	h = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[12])))
	i = b + 40
	m.StepsLeft = c - 1
	ac = Fn5083(m, l1, b+68, ab+1460, i)
	a = m.M
	c = m.StepsLeft
	if ac == h {
		d = h
		goto a
	}
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+44)))
	if bj<<32 == -523986010112 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	bk = int64(*(*uint32)(unsafe.Add(a, uint32(b)+56)))
	K = -498216206336
	L = bk | K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	N = int64(*(*uint32)(unsafe.Add(a, uint32(b)+68)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	if N == 0 {
		goto k
	}
	O = N | K
l:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b
	af = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 92
	P = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l1 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	f = b + 72
	x = 8
	y = b + x
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(ag-16))) = bl
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int64)(unsafe.Add(a, uint32(b+136)))
	*(*int64)(unsafe.Add(a, uint32(ah-x))) = p
	if p&-4294967296 != -498216206336 {
		goto e
	}
	j = base.I32_wrap_i64(p)
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+6)))
	if al&2 == 0 {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(i)))
	if Q&-4294967296 != -498216206336 {
		goto b
	}
	k = base.I32_wrap_i64(Q)
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	z = *(*int32)(unsafe.Add(a, uint32(an)))
	if base.B2i32(z != 25515568)&base.B2i32(z != 25515592) != 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(k+16)))
	if R&96 != 0 {
		goto b
	}
	A = base.I32_wrap_i64(R)
	if A&128|base.B2i32(A&7 == 6) != 0 {
		goto b
	}
	S = int64(*(*uint32)(unsafe.Add(a, uint32(k+32))))
	if S == 0 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(S))+8)))
	if ao&14 == 0 {
		goto e
	}
b:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(j+56)))
	B = *(*int32)(unsafe.Add(a, uint32(aq)+840))
	if B != 0 {
		goto m
	}
	C = j
n:
	*(*int64)(unsafe.Add(a, uint32(ap-8))) = base.I64_extend_i32_u(C) | -498216206336
e:
	m.StepsLeft = c - 1
	D = Fn5155(m, l1, f, 0, w)
	a = m.M
	c = m.StepsLeft
	if D != 0 {
		goto o
	}
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	at = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	au = *(*int32)(unsafe.Add(a, uint32(b)+128))
	av = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if D != 0 {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	d = h
a:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	J = d
r:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	m.G0 = b + 144
	m.StepsLeft = c
	return J
i:
	v = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 469, v, 1)
	a = m.M
	c = m.StepsLeft
	J = v
	goto r
j:
	m.StepsLeft = c - 1
	ad = Fn6845(m, l1, b+56, l3)
	a = m.M
	c = m.StepsLeft
	d = ad
	goto a
k:
	O = -532575944704
	goto l
m:
	C = B
	goto n
o:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	bm = *(*int64)(unsafe.Add(a, uint32(ar-16)))
	*(*int64)(unsafe.Add(a, uint32(y))) = bm
	goto p
g:
	d = 1
	goto a
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	F = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if a8&48 == 0 {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = bb & 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(base.B2i32(H == 0))
	if H != 0 {
		goto f
	}
t:
	I = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 450, I, 1)
	a = m.M
	c = m.StepsLeft
	d = I
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 448
	goto g
u:
	r = *(*int64)(unsafe.Add(a, uint32(y)))
	s = r & -4294967296
	if s != -493921239040 {
		goto v
	}
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r))+4))
	E = base.B2i32(a2 != 0)
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	if E != 0 {
		goto c
	}
	goto d
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if base.I32_wrap_i64(e) == 0 {
		goto d
	}
	goto c
q:
	e = *(*int64)(unsafe.Add(a, uint32(b)+8))
	q = e & -4294967296
	if q == -515396075520 {
		goto y
	}
	if q == -541165879296 {
		goto z
	}
	if e&-17179869184 == -532575944704 {
		goto A
	}
	if uint64(e) <= 18446743528248705023 {
		goto B
	}
	if q != -485331304448 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	goto c
z:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if base.I32_wrap_i64(e) != 0 {
		goto c
	}
	goto d
A:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	goto d
B:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	T = base.F64_reinterpret_i64(e)
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) != 0 {
		goto c
	}
	goto d
C:
	l = base.I32_wrap_i64(r)
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aU&48 != 0 {
		o = n
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if aW != 25437567 {
		o = n
		goto h
	}
	m.StepsLeft = c - 1
	aX = Fn5119(m, l)
	a = m.M
	c = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	o = aY
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+4)))
	E = base.B2i32(a1&64 == 0)
	goto x
v:
	if s == -489626271744 {
		goto w
	}
	if s == -498216206336 {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto g
s:
	G = 0
	m.StepsLeft = c - 1
	a9 = Fn5034(m, l1, b+56, b+72)
	a = m.M
	c = m.StepsLeft
	if a9 == G {
		d = G
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if ba != 0 {
		goto t
	}
	goto f
	goto f
}
func Fn5102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ak, b, h, al, am, C, D, an, ao, q, e, ap, aq, r, ar, as int32
	var E, F, d, f, G, s, i, j, at, au, av, H, aw, I, J, t int32
	var K, ax, L, ay, N, O, k, l, az, aA, aB, aC, P, u, aD, Q int32
	var aE, R, aF, aG, aH, aI, aJ, S, T, aK, U, aL, aM, aN, aO, aP int32
	var v, aQ, aR, V, aS, aT, W, w, aU, aV, X, Y, aW, aX, aY, x int32
	var g, aZ, a0, a1, y, a2, a3, a4, a5, z, a6, a7, Z, aa, a8, a9 int32
	var ba, ab, ac, ad, bb, bc, bd, be, bf, bg, ae, n, bh, bi, o, bj int32
	var bk, bl, bm, af, bn, bo int32
	var bp, bq, br, bs, ag, bt, bu, A, bv, p, bw, bx, by, B, ah, ai int64
	var aj, bz, bA int64
	ak = m.G0
	b = ak - 192
	m.G0 = b
	h = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(am+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 180
	if C == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	bp = *(*int64)(unsafe.Add(a, uint32(an+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+176)) = uint32(bp)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b + 180
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 152
	q = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ao
	e = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[12])))
	r = b + 160
	m.StepsLeft = c - 1
	ar = Fn5083(m, l1, b+188, aq+228, r)
	a = m.M
	c = m.StepsLeft
	if ar == e {
		o = e
		goto b
	}
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+164)))
	if bq<<32 == -523986010112 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = 0
	m.StepsLeft = c - 1
	w = Fn1191(m, l1, aS, aT, W)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	if w == W {
		n = e
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 52
	A = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25358608
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 80
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+176)))
	p = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv | p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(w) | p
	Y = 3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	aW = *(*int32)(unsafe.Add(a, uint32(l3)))
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bw = *(*int64)(unsafe.Add(a, uint32(aW+aX<<(uint(Y)%32))))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	x = 16
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(b)+188)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx | p
	g = b + 32
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	by = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(a0-x))) = by
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int64)(unsafe.Add(a, uint32(b+24)))
	*(*int64)(unsafe.Add(a, uint32(a1-8))) = B
	if B&-4294967296 != p {
		goto d
	}
	y = base.I32_wrap_i64(B)
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+6)))
	if a5&2 == 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(r)))
	if ah&-4294967296 != -498216206336 {
		goto a
	}
	z = base.I32_wrap_i64(ah)
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Z = *(*int32)(unsafe.Add(a, uint32(a7)))
	if base.B2i32(Z != 25515568)&base.B2i32(Z != 25515592) != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(z+16)))
	if ai&96 != 0 {
		goto a
	}
	aa = base.I32_wrap_i64(ai)
	if aa&128|base.B2i32(aa&7 == 6) != 0 {
		goto a
	}
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(z+32))))
	if aj == 0 {
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(aj))+8)))
	if a8&14 == 0 {
		goto d
	}
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = *(*int32)(unsafe.Add(a, uint32(y+56)))
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+840))
	if ab != 0 {
		goto h
	}
	ac = y
i:
	*(*int64)(unsafe.Add(a, uint32(a9-8))) = base.I64_extend_i32_u(ac) | -498216206336
d:
	m.StepsLeft = c - 1
	ad = Fn5155(m, l1, g, 0, X)
	a = m.M
	c = m.StepsLeft
	if ad != 0 {
		goto j
	}
k:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25358608
	be = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	if ad == 0 {
		n = e
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)))
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(bg-12))))
	if bA<<32 == -498216206336 {
		n = 1
		goto c
	}
	ae = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 466, ae, 1)
	a = m.M
	c = m.StepsLeft
	n = ae
c:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	o = n
b:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	af = o
l:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	m.G0 = b + 192
	m.StepsLeft = c
	return af
f:
	D = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 469, D, 1)
	a = m.M
	c = m.StepsLeft
	af = D
	goto l
g:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 52
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1 | 1
	F = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	d = b + 32
	f = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 500001 <= uint32(f) {
		goto m
	}
	s = f + 3
	i = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if uint32(i) < uint32(s) {
		goto n
	}
	L = s
o:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = L
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	N = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 16
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = -506806140923
	if f != 0 {
		goto p
	}
q:
	u = 1
e:
	if u != 0 {
		goto r
	}
	v = e
s:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8637672
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == F {
		o = v
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, V)
	a = m.M
	c = m.StepsLeft
	o = v
	goto b
m:
	G = 0
	m.StepsLeft = c - 1
	Fn1069(m, l1, 118, G)
	a = m.M
	c = m.StepsLeft
	u = G
	goto e
n:
	j = s - i
	at = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if uint32(at-i) < uint32(j) {
		goto t
	}
	H = i
u:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	I = 3
	J = aw + H<<(uint(I)%32)
	t = J
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = -523986010112
	K = t + 8
	if uint32(K) < uint32(J+j<<(uint(I)%32)) {
		t = K
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+40))
	L = ax + j
	goto o
t:
	m.StepsLeft = c - 1
	au = Fn162(m, b+64, j)
	a = m.M
	c = m.StepsLeft
	if au != 0 {
		av = *(*int32)(unsafe.Add(a, uint32(d)+40))
		H = av
		goto u
	}
	u = 0
	goto e
w:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
p:
	O = 0
	k = O
	l = O
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(az) <= uint32(k) {
		goto x
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if uint32(aA) <= uint32(k) {
		goto w
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(l3)))
	br = *(*int64)(unsafe.Add(a, uint32(aC+l)))
	*(*int64)(unsafe.Add(a, uint32(aB+l))) = br
	P = k + 1
	if f != P {
		k = P
		l = l + 8
		goto y
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(b)+176)))
	ag = bs | -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	Q = 16
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(aH-Q))) = ag
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = 3
	bt = *(*int64)(unsafe.Add(a, uint32(aF+aG<<(uint(S)%32))))
	*(*int64)(unsafe.Add(a, uint32(aI+aJ<<(uint(S)%32)))) = bt
	m.StepsLeft = c - 1
	T = Fn5158(m, l1, d, R)
	a = m.M
	c = m.StepsLeft
	if T != 0 {
		goto z
	}
A:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	v = T
	goto s
z:
	aK = *(*int32)(unsafe.Add(a, uint32(l3)))
	U = 16
	aL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(aL-U))))
	*(*int64)(unsafe.Add(a, uint32(aK-U))) = bu | -498216206336
	goto A
h:
	ac = ab
	goto i
j:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	bz = *(*int64)(unsafe.Add(a, uint32(bb-16)))
	*(*int64)(unsafe.Add(a, uint32(aZ-x))) = bz
	goto k
}
func Fn5173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Y, b, Z, y, d, aa, ab, ac, ad, z, A, B, f, ae, af, ag int32
	var ah, C, D, ai, aj, E, ak, al, am, an, ao, h, F, i, G, ap int32
	var j, aq, H, ar, as, at, au, I, av, k, aw, J, l, g, ax, ay int32
	var n, az, aA, aB, aC, o, aD, aE, K, L, aF, aG, aH, N, O, P int32
	var aI, aJ, aK, aL, aM, p, q, r, Q, aN, s, aO, t, R, u, aP int32
	var v, S, e, aQ, aR, aS, aT int32
	var aU, w, aV, T, U, aW, x, V, W, X, aX, aY int64
	Y = m.G0
	b = Y - 128
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	y = b - -64
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -523986010112
	d = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[12])))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+1584))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 80
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aU | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	z = 48
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0 + z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	A = b + 56
	B = b + 88
	f = b + 72
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	C = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if C == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	ai = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, B, A, f)
	a = m.M
	c = m.StepsLeft
	E = ai
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+48))
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = -523986010112
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	h = b + 48
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	if E != 0 {
		goto j
	}
	if l2 == 2 {
		goto f
	}
	e = 0
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	m.G0 = b + 128
	m.StepsLeft = c
	return e
e:
	m.StepsLeft = c - 1
	aj = Fn6978(m, l0, l1, B, A, f)
	a = m.M
	c = m.StepsLeft
	E = aj
	goto i
f:
	Q = 1
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if aN < 2 {
		e = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	s = l0 + 1104
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if s == aO {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	u = l0 + 1128
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if u == aP {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	e = Q
	goto a
o:
	if r == 0 {
		goto p
	}
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+60)))
	if aY<<32 == -498216206336 {
		e = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8469615
	m.StepsLeft = c - 1
	Fn11038(m, l0, 73, b, 1)
	a = m.M
	c = m.StepsLeft
	e = 0
	goto a
j:
	F = 1
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if w&-17179869184 == -532575944704 {
		e = F
		goto a
	}
	if w&-4294967296 != -498216206336 {
		goto c
	}
	i = base.I32_wrap_i64(w)
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	j = *(*int32)(unsafe.Add(a, uint32(ap)))
	if base.B2i32(j == 25515568)|base.B2i32(j == 25515592) != 0 {
		k = h
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if aq&48 == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if I == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if av == 0 {
		goto c
	}
	k = h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	aV = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	T = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV | T
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 100
	U = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25362008
	J = 56
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0 + J
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	g = b + 80
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(ax-16))) = aW
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int64)(unsafe.Add(a, uint32(b+40)))
	*(*int64)(unsafe.Add(a, uint32(ay-8))) = x
	if x&-4294967296 != T {
		goto d
	}
	n = base.I32_wrap_i64(x)
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+6)))
	if aC&2 == 0 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(f)))
	if V&-4294967296 != -498216206336 {
		goto b
	}
	o = base.I32_wrap_i64(V)
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	K = *(*int32)(unsafe.Add(a, uint32(aE)))
	if base.B2i32(K != 25515568)&base.B2i32(K != 25515592) != 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(o+16)))
	if W&96 != 0 {
		goto b
	}
	L = base.I32_wrap_i64(W)
	if L&128|base.B2i32(L&7 == 6) != 0 {
		goto b
	}
	X = int64(*(*uint32)(unsafe.Add(a, uint32(o+32))))
	if X == 0 {
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(X))+8)))
	if aF&14 == 0 {
		goto d
	}
b:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = *(*int32)(unsafe.Add(a, uint32(n+56)))
	N = *(*int32)(unsafe.Add(a, uint32(aH)+840))
	if N != 0 {
		goto r
	}
	O = n
s:
	*(*int64)(unsafe.Add(a, uint32(aG-8))) = base.I64_extend_i32_u(O) | -498216206336
d:
	m.StepsLeft = c - 1
	P = Fn5155(m, l0, g, 0, l)
	a = m.M
	c = m.StepsLeft
	if P != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25362008
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	r = P
h:
	if l2 != 2 {
		goto o
	}
	goto f
c:
	p = 0
	m.StepsLeft = c - 1
	q = Fn6416(m, l0, 1, f, 25355324)
	a = m.M
	c = m.StepsLeft
	if q == p {
		r = p
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	m.StepsLeft = c - 1
	Fn11038(m, l0, 12, b+16, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, q)
	a = m.M
	c = m.StepsLeft
	r = p
	goto h
q:
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(H)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+132))
	m.StepsLeft = c - 1
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, H, i)
	a = m.M
	c = m.StepsLeft
	if at == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	k = au
	goto g
r:
	O = N
	goto s
t:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int64)(unsafe.Add(a, uint32(aI-16)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = aX
	goto u
p:
	e = 0
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = t + 3936
	R = *(*int32)(unsafe.Add(a, uint32(t)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = R
	*(*int32)(unsafe.Add(a, uint32(R))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+3940)) = s
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = v + 3816
	S = *(*int32)(unsafe.Add(a, uint32(v)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = S
	*(*int32)(unsafe.Add(a, uint32(S))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+3820)) = u
	goto n
}
func Fn5195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, b, S, T, n, U, V, o, t, u, W, v, p, X, Y, Z int32
	var aa, w, h int32
	var x, y, z, A, B, C, k, D, q, E, F, G, r, g, H, I int64
	var i, ab, s, J, K, L int64
	var d, N, e, O, j, l, P, Q, f float64
	R = m.G0
	b = R - 32
	m.G0 = b
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(x) < 18446743536838639616 {
		goto b
	}
	y = x & -4294967296
	if y == -493921239040 {
		goto b
	}
	if y == -498216206336 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	T = Fn1672(m, l0, l1, b+16)
	a = m.M
	c = m.StepsLeft
	if T == 0 {
		goto e
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+16))
	A = base.I64_reinterpret_f64(d)
	B = A & 9223372036854775807
	C = 9218868437227405312
	n = 0
	if base.B2i32(A == int64(-9223372036854775807-1))|base.B2i32(B == C)|base.B2i32(uint64(C) < uint64(B))|base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == n)|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == n)|base.F64_ne(d, base.F64_trunc(d))) == n {
		goto h
	}
	if base.F64_ne(d, d) != 0 {
		goto i
	}
	N = d
j:
	*(*float64)(unsafe.Add(a, uint32(l1))) = N
b:
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(k) < 18446743536838639616 {
		g = k
		goto c
	}
	D = k & -4294967296
	if D == -493921239040 {
		g = k
		goto c
	}
	if D == -498216206336 {
		goto k
	}
l:
	m.StepsLeft = c - 1
	V = Fn1672(m, l0, l2, b+16)
	a = m.M
	c = m.StepsLeft
	if V == 0 {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+16))
	E = base.I64_reinterpret_f64(e)
	F = E & 9223372036854775807
	G = 9218868437227405312
	o = 0
	if base.B2i32(E == int64(-9223372036854775807-1))|base.B2i32(F == G)|base.B2i32(uint64(G) < uint64(F))|base.B2i32(base.F64_ge(e, float64(-2.147483648e+09)) == o)|(base.B2i32(base.F64_le(e, float64(2.147483647e+09)) == o)|base.F64_ne(e, base.F64_trunc(e))) == o {
		goto m
	}
	if base.F64_ne(e, e) != 0 {
		goto n
	}
	O = e
o:
	r = base.I64_reinterpret_f64(O)
p:
	*(*int64)(unsafe.Add(a, uint32(l2))) = r
	g = r
c:
	H = -4294967296
	I = g & H
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	if i&H != -493921239040 {
		goto q
	}
	if I == -493921239040 {
		goto r
	}
s:
	t = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 693, t, 1)
	a = m.M
	c = m.StepsLeft
	h = t
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return h
e:
	h = 0
	goto a
f:
	m.StepsLeft = c - 1
	S = Fn6869(m, l0, 4, l1)
	a = m.M
	c = m.StepsLeft
	if S == 0 {
		goto t
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(uint64(z) < 18446743536838639616)|base.B2i32(z&-4294967296 == -493921239040) != 0 {
		goto b
	}
	goto g
t:
	h = 0
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(d)) | -541165879296
	goto b
i:
	N = math.Float64frombits(uint64(0x7ff8000000000000))
	goto j
k:
	m.StepsLeft = c - 1
	U = Fn6869(m, l0, 4, l2)
	a = m.M
	c = m.StepsLeft
	if U == 0 {
		goto u
	}
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(uint64(q) < 18446743536838639616)|base.B2i32(q&-4294967296 == -493921239040) != 0 {
		g = q
		goto c
	}
	goto l
u:
	h = 0
	goto a
m:
	r = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(e)) | -541165879296
	goto p
n:
	O = math.Float64frombits(uint64(0x7ff8000000000000))
	goto o
d:
	w = 0
	s = base.I64_reinterpret_f64(f)
	J = s & 9223372036854775807
	K = 9218868437227405312
	if base.B2i32(base.F64_ge(f, float64(-2.147483648e+09)) == w)|(base.B2i32(s == int64(-9223372036854775807-1))|base.B2i32(J == K)|base.B2i32(uint64(K) < uint64(J)))|(base.B2i32(base.F64_le(f, float64(2.147483647e+09)) == w)|base.F64_ne(f, base.F64_trunc(f))) != 0 {
		goto v
	}
	L = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(f)) | -541165879296
w:
	*(*int64)(unsafe.Add(a, uint32(l3))) = L
	h = 1
	goto a
x:
	f = base.F64_div(j, l)
	goto d
y:
	if base.I64_reinterpret_f64(l)^base.I64_reinterpret_f64(j) < 0 {
		goto z
	}
	Q = math.Float64frombits(uint64(0x7ff0000000000000))
A:
	f = Q
	goto d
r:
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(i)
	u = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = b + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(ab)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	m.StepsLeft = c - 1
	p = Fn5371(m, l0, b+24, b+12)
	a = m.M
	c = m.StepsLeft
	if p != 0 {
		goto B
	}
C:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	h = base.B2i32(p != 0)
	goto a
q:
	if I == -493921239040 {
		goto s
	}
	if uint64(i) < 18446743528248705024 {
		goto D
	}
	j = base.F64_convert_i32_s(base.I32_wrap_i64(i))
E:
	if uint64(g) < 18446743528248705024 {
		goto F
	}
	l = base.F64_convert_i32_s(base.I32_wrap_i64(g))
G:
	if base.F64_ne(l, float64(0)) != 0 {
		goto x
	}
	P = float64(0)
	if base.F64_lt(j, P)|base.F64_gt(j, P) != 0 {
		goto y
	}
	f = math.Float64frombits(uint64(0x7ff8000000000000))
	goto d
D:
	j = base.F64_reinterpret_i64(i)
	goto E
F:
	l = base.F64_reinterpret_i64(g)
	goto G
B:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(p) | -493921239040
	goto C
z:
	Q = math.Float64frombits(uint64(0xfff0000000000000))
	goto A
v:
	L = s
	goto w
}
func Fn5264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, bi, c, E, W, X, bj, bk, Y, bl, f, bm, F, G, bn, bo int32
	var Z, aa, ab, ac, bp, r, k, s, ad, ae, bq, br, af, ag, bs, bt int32
	var t, u, bu, ah, bv, bw, bx, ai, aj, ak, al, H, I, by, bz, am int32
	var bA, v, bB, bC, an, l, bD, ao, bE, ap, bF, J, w, g, bG, aq int32
	var ar, bH, as, at, bI, au, av, K, aw, x, ax, bJ, ay, bK, bL, az int32
	var aA, y, bM, d, z, e, aB, aC, L, aD, aE, aF, aG, aH, bN, bO int32
	var aI, aJ, n, o, aK, aL, bP, N, aM, aN, aO, aP, O, p, bQ, aQ int32
	var bR, aR, bS, P, A, h, bT, aS, aT, bU, aU, aV, bV, aW, aX, Q int32
	var aY, B, aZ, bW, a0, bX, bY, a1, R, bZ, b0, a2, q, b1, a3, b2 int32
	var a4, b3, S, C, i, b4, a5, a6, b5, a7, a8, b6, a9, ba, T, bb int32
	var D, bc, b7, bd, b8, b9, be, U, bf, bg, ca, j, cb, cc int32
	var cd, ce, cf, bh, cg, ch, ci, cj int64
	V = 0
	bi = m.G0
	c = bi - 48
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E&1 == V {
		f = V
		goto d
	}
	W = int32(uint32(E) >> 1)
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(X+16)))
	if uint32(int32(uint32(bj)>>5)) <= uint32(W) {
		f = 0
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(X+24)))
	Y = *(*int32)(unsafe.Add(a, uint32(bk)))
	if Y == 0 {
		f = 1
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(Y+int32(uint32(E)>>4)&268435452)))
	f = base.B2i32(int32(uint32(bl)>>(uint(W)%32))&1 == 0)
d:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c | 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 25358768
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cf
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ce
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bm
	if f == 0 {
		goto e
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if F&384 != 0 {
		goto e
	}
	if F&48 != 16 {
		an = 1
		goto s
	}
	if F&64 != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(G+24)))
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = bn + bo<<2&-8
	aa = Z + 16
	bh = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	if bh&-4294967296 != -506806140928 {
		v = aa
		goto f
	}
	ab = base.I32_wrap_i64(bh)
	if uint32(ab) < 15 {
		v = aa
		goto f
	}
	ac = 16
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(G+ac))))
	if bp&ac == 0 {
		goto t
	}
	r = ab - 14
	k = *(*int32)(unsafe.Add(a, uint32(G+32)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ae = 48
	if ad&ae == ae {
		goto u
	}
	af = 1023
	ag = int32(uint32(ad)>>11) & af
	if ag != af {
		I = ag
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(bt+5))))
	u = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if u == 0 {
		H = t
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = bu&15 - 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bv&8 != 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(u+ah<<2)+44))
	ai = bx
w:
	aj = int32(uint32(ai) >> 8)
	if aj == 16777215 {
		H = t
		goto k
	}
	ak = aj + 1
	if uint32(t) < uint32(ak) {
		goto x
	}
	al = t
y:
	H = al
k:
	I = H
j:
	if uint32(I) <= uint32(r) {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	am = int32(uint32(bz)>>6) & 31
	if uint32(r) < uint32(am) {
		goto A
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	v = bA + (r-am)<<3
f:
	cg = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cg
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	bC = bB | 64
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bC)
e:
	an = 0
s:
	if f == 0 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(l+24)))
	ao = *(*int32)(unsafe.Add(a, uint32(bD)))
	if ao == 0 {
		goto B
	}
	az = ao
C:
	aA = az
D:
	if aA != 0 {
		goto l
	}
	j = 0
a:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	m.G0 = c + 48
	m.StepsLeft = b
	return j
E:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8606825
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aN = 1
	if aM != 0 {
		j = aN
		goto a
	}
	if f == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	aP = int32(uint32(aO) >> 1)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if O&384 != 0 {
		goto F
	}
	if O&64 != 0 {
		goto G
	}
	a2 = O
H:
	if a2&48 != 16 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(q+24)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if a3 == 0 {
		goto I
	}
	be = a3
J:
	U = be
K:
	if U == 0 {
		goto E
	}
	bf = U
L:
	bg = bf + int32(uint32(aO)>>4)&268435452
	ca = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = int32(int64(ca) | int64(int32(1)<<(uint(aP)%32)))
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	j = aN
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = N
	aM = N
	goto m
p:
	aL = 0
	m.StepsLeft = b - 1
	bP = Fn5898(m, l0, l1, l2, aK)
	a = m.M
	b = m.StepsLeft
	if bP == aL {
		j = y
		goto a
	}
	N = aL
	goto o
b:
	aK = o & 253
	goto p
c:
	aK = n | 2
	goto p
q:
	aJ = d | 1
	if aI == 0 {
		o = aJ
		goto b
	}
	n = aJ
	goto c
z:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8617159
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8620856
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	br = *(*int32)(unsafe.Add(a, uint32(bq-12)))
	I = br
	goto j
v:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(u+ah<<1)+36)))
	ai = bw
	goto w
x:
	al = ak
	goto y
A:
	v = k + r<<3 + 16
	goto f
l:
	if an != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	bN = Fn7000(m, l0, l1, l2, c+16, l4)
	a = m.M
	b = m.StepsLeft
	if bN == 0 {
		goto N
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l4)))
	aM = bO
	goto m
B:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ap = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	bF = *(*int32)(unsafe.Add(a, uint32(l+16)))
	J = int32(uint32(int32(uint32(bF)>>5)+31)>>3) & 33554428
	w = (J + 7) & 67108856
	if base.B2i32(ap == 0)|base.B2i32(1024 < uint32(w)) != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = aq + w
	if uint32(bG) < uint32(ar) {
		goto O
	}
	au = aq
	av = ar
P:
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	x = au
Q:
	if J != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	ax = l + 24
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = x
	ay = l + 16
	ch = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = ch&4294967291 | -541165879292
	bK = *(*int32)(unsafe.Add(a, uint32(ax)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aA = bL
	goto D
T:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	az = K
	goto C
g:
	K = 0
	m.StepsLeft = b - 1
	aw = Fn3406(m, bE+996, w, base.B2i32(ap != K))
	a = m.M
	b = m.StepsLeft
	if aw == K {
		goto T
	}
	x = aw
	goto Q
O:
	m.StepsLeft = b - 1
	bH = Fn3680(m, g)
	a = m.M
	b = m.StepsLeft
	if bH != 99 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	at = as + w
	bI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(bI) < uint32(at) {
		goto g
	}
	au = as
	av = at
	goto P
R:
	base.MemoryFill(m, x, int32(0), J)
	goto S
M:
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(y)
	m.StepsLeft = b - 1
	bM = Fn6997(m, l0, l1, l2, c+40)
	a = m.M
	b = m.StepsLeft
	if bM == y {
		j = y
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	z = d & 2
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if d&1 != 0 {
		goto U
	}
	L = 3
	aD = 0
	if int32(uint32(e&8)>>(uint(L)%32))^base.B2i32(z != aD) != 0 {
		goto V
	}
	aE = aD
W:
	if base.B2i32(e&L == L)|aE != 0 {
		N = 64
		goto o
	}
	if z != 0 {
		n = d
		goto c
	}
	o = d
	goto b
X:
	if e&8 != 0 {
		n = d
		goto c
	}
	o = d
	goto b
r:
	aH = d & 254
	if aG == 0 {
		o = aH
		goto b
	}
	n = aH
	goto c
Y:
	aF = int32(uint32(z) >> 1)
	if aB != 0 {
		aI = aF
		goto q
	}
	aG = aF
	goto r
U:
	if e&1 != 0 {
		goto Z
	}
	if e&4 != 0 {
		goto X
	}
	if z != 0 {
		n = d
		goto c
	}
	o = d
	goto b
Z:
	aB = e & 2
	if e&4 == 0 {
		goto Y
	}
	aC = int32(uint32(e&8) >> 3)
	if aB == 0 {
		aG = aC
		goto r
	}
	aI = aC
	goto q
V:
	aE = e & 4
	goto W
N:
	j = 0
	goto a
F:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(p+24)))
	aQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if aQ == 0 {
		goto aa
	}
	a1 = aQ
ab:
	R = a1
ac:
	if R != 0 {
		bf = R
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8606825
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aR = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	bS = *(*int32)(unsafe.Add(a, uint32(p+16)))
	P = int32(uint32(int32(uint32(bS)>>5)+31)>>3) & 33554428
	A = (P + 7) & 67108856
	if base.B2i32(aR == 0)|base.B2i32(1024 < uint32(A)) != 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	aT = aS + A
	if uint32(bT) < uint32(aT) {
		goto ad
	}
	aW = aS
	aX = aT
ae:
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	B = aW
af:
	if P != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	aZ = p + 24
	bW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = B
	a0 = p + 16
	ci = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(a0))) = ci&4294967291 | -541165879292
	bX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	R = bY
	goto ac
ai:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	a1 = Q
	goto ab
h:
	Q = 0
	m.StepsLeft = b - 1
	aY = Fn3406(m, bR+996, A, base.B2i32(aR != Q))
	a = m.M
	b = m.StepsLeft
	if aY == Q {
		goto ai
	}
	B = aY
	goto af
ad:
	m.StepsLeft = b - 1
	bU = Fn3680(m, h)
	a = m.M
	b = m.StepsLeft
	if bU != 99 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = aU + A
	bV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(bV) < uint32(aV) {
		goto h
	}
	aW = aU
	aX = aV
	goto ae
ag:
	base.MemoryFill(m, B, int32(0), P)
	goto ah
G:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5260(m, bZ, aP, l3+16)
	a = m.M
	b = m.StepsLeft
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	a2 = b0
	goto H
I:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a4 = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	b3 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	S = int32(uint32(int32(uint32(b3)>>5)+31)>>3) & 33554428
	C = (S + 7) & 67108856
	if base.B2i32(a4 == 0)|base.B2i32(1024 < uint32(C)) != 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	a6 = a5 + C
	if uint32(b4) < uint32(a6) {
		goto aj
	}
	a9 = a5
	ba = a6
ak:
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	D = a9
al:
	if S != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	bc = q + 24
	b7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = D
	bd = q + 16
	cj = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(bd))) = cj&4294967291 | -541165879292
	b8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	U = b9
	goto K
ao:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	be = T
	goto J
i:
	T = 0
	m.StepsLeft = b - 1
	bb = Fn3406(m, b2+996, C, base.B2i32(a4 != T))
	a = m.M
	b = m.StepsLeft
	if bb == T {
		goto ao
	}
	D = bb
	goto al
aj:
	m.StepsLeft = b - 1
	b5 = Fn3680(m, i)
	a = m.M
	b = m.StepsLeft
	if b5 != 99 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	a8 = a7 + C
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(b6) < uint32(a8) {
		goto i
	}
	a9 = a7
	ba = a8
	goto ak
am:
	base.MemoryFill(m, D, int32(0), S)
	goto an
}
func Fn5266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, i, x, aA, aB, aC, aD, d, aE, aF, G, H, aG, aH, aI int32
	var I, aJ, J, aK, aL, K, q, aM, aN, aO, aP, aQ, aR, L, N, O int32
	var aS, aT, aU, aV, aW, aX, P, r, aY, aZ, a0, a1, Q, a2, R, a3 int32
	var a4, S, a5, c, a6, a7, T, j, a8, a9, f, ba, U, bb, bc, bd int32
	var V, be, bf, bg, bh, bi, y, W, h, X, Y, s, bj, bk, bl, z int32
	var bm, Z, bn, aa, bo, ab, bp, bq, br, bs, A, ac, bt, bu, bv, bw int32
	var bx, by, bz, ad, t, k, l, ae, bA, af, u, ag, bB, B, ah, bC int32
	var ai, aj, ak, bD, C, al, bE, am, an, bF, bG, bH, bI, bJ, bK, v int32
	var bL, bM, ao, bN, bO, bP, bQ, w, bR, bS, p, bT, D, bU, bV, ap int32
	var bW, bX, bY, bZ, b0, b1, b2, aq, E, b3, b4, n, ar, as, b5, at int32
	var b6, au, b7, b8, b9, ca, F, cb, av, cc, g int32
	var cd, ce, aw, ax, ay, az int64
	_, _, _ = aW, a8, bY
	o = m.G0
	e = o + -64
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i&7 != 4 {
		goto f
	}
	x = 1
	aA = *(*int32)(unsafe.Add(a, uint32(i&-8)+4))
	if aA != x {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+16))))
	if aC&2 != 0 {
		g = x
		goto a
	}
	aD = m.G0
	d = aD - 80
	m.G0 = d
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+16))))
	if aF&2 == 0 {
		goto l
	}
	Q = 1
m:
	m.G0 = d + 80
	if Q != 0 {
		av = x
		goto g
	}
	g = 0
a:
	m.G0 = e - -64
	m.StepsLeft = b
	return g
g:
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(cc)
	g = av
	goto a
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	R = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[12])))
	a3 = *(*int32)(unsafe.Add(a, uint32(R)+148))
	if a3 == i {
		goto n
	}
	n = 1
	if i&n != 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(R)+1004))
	if i != b8 {
		g = n
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9+16))))
	if ca&1 != 0 {
		g = n
		goto a
	}
	F = 21
h:
	m.StepsLeft = b - 1
	cb = Fn5892(m, l0, l1, l2, F)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		av = n
		goto g
	}
	g = 0
	goto a
l:
	G = 48
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l0 + G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[58])))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	I = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + I
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aH | 4
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aJ
	J = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l0 + I
	aK = *(*int32)(unsafe.Add(a, uint32(J)+1984))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = d + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aL
	q = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	aN = Fn6638(m, l0, aM+72, J+372, d+G, d+16)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aN == q {
		r = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = K | 4
	cd = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cd
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = 0
	aR = 631
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25358768
	L = 56
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l0 + L
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aQ
	N = d + 32
	O = d + 36
	m.StepsLeft = b - 1
	aS = Fn7000(m, l0, l1, N, d+L, O)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	if aS == 0 {
		r = q
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aV != 0 {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = aX + 16
	ce = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(P))) = ce&4294967293 | -541165879294
	r = 1
c:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	Q = r
	goto m
p:
	m.StepsLeft = b - 1
	aW = Fn1070(m, O, l0, l1, N)
	a = m.M
	b = m.StepsLeft
	r = q
	goto c
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	S = a4 + 72
	a5 = m.G0
	c = a5 - 96
	m.G0 = c
	a6 = *(*int32)(unsafe.Add(a, uint32(S)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+56)))
	T = *(*int32)(unsafe.Add(a, uint32(a7)+860))
	if T == 0 {
		goto q
	}
	p = T
r:
	m.G0 = c + 96
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + -56
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bT
	D = 0
	if p == D {
		E = D
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = o + -40 | 4
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = p
	bV = 901
	*(*uint16)(unsafe.Add(a, uint32(e)+40)) = uint16(bV)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bU
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = -1
	ap = o + -44
	m.StepsLeft = b - 1
	bW = Fn7000(m, l0, l1, l2, o+-24, ap)
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		goto s
	}
t:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	E = D
i:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	g = E
	goto a
q:
	j = 0
	a8 = 8637760
	a9 = m.G0
	f = a9 - 32
	m.G0 = f
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ba
	U = *(*int32)(unsafe.Add(a, _consts[59]))
	if U == j {
		goto u
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	bi = Fn5881(m, l0, 25515568, bf, U, bh, bg)
	a = m.M
	b = m.StepsLeft
	y = bi
v:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	if y != 0 {
		goto j
	}
	s = 0
k:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	m.G0 = f + 32
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = s
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bl
	if s == 0 {
		w = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	z = c + 88
	m.StepsLeft = b - 1
	bm = Fn6845(m, l0, z, c+40)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		w = j
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Z != 0 {
		goto w
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 40 | 4
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25358768
	aa = 56
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0 + aa
	bo = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bn
	ab = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ab
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[12])))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+1004))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	A = 0
	ac = c + aa
	m.StepsLeft = b - 1
	bt = Fn7000(m, l0, z, c+36, ac, c+24)
	a = m.M
	b = m.StepsLeft
	if bt != 0 {
		goto x
	}
	ao = A
y:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	w = ao
d:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	p = w
	goto r
j:
	W = 0
	m.StepsLeft = b - 1
	h = Fn3237(m, l0, j, 1, f+20)
	a = m.M
	b = m.StepsLeft
	if h == W {
		s = W
		goto k
	}
	X = 0
	aw = base.I64_extend_i32_u(X)
	*(*int64)(unsafe.Add(a, uint32(h+16))) = aw | -541165879296
	if base.B2i32(aw&96 == 0) == X {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(3708))
	m.StepsLeft = b - 1
	Fn1206(m, h, 1, f+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(h+32))) = 0
A:
	Y = *(*int32)(unsafe.Add(a, _consts[61]))
	if Y != 0 {
		goto B
	}
C:
	s = h
	goto k
u:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+56)))
	V = *(*int32)(unsafe.Add(a, uint32(bd+904)))
	if V == 0 {
		m.StepsLeft = b - 1
		be = Fn6768(m, l0, 0)
		a = m.M
		b = m.StepsLeft
		y = be
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = V
	goto j
z:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(h+32))) = ax
	ay = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	if ay == ax {
		goto D
	}
	az = ay | -498216206336
E:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = az
	m.StepsLeft = b - 1
	Fn1206(m, h, 1, f+24)
	a = m.M
	b = m.StepsLeft
	goto A
D:
	az = -532575944704
	goto E
B:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(Y) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, h, 3, f+24)
	a = m.M
	b = m.StepsLeft
	goto C
w:
	m.StepsLeft = b - 1
	Fn11038(m, l0, Z, 0, 1)
	a = m.M
	b = m.StepsLeft
	w = j
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[12])))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+1212))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	m.StepsLeft = b - 1
	by = Fn7000(m, l0, z, c+20, ac, c+8)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		v = A
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	ad = *(*int32)(unsafe.Add(a, uint32(bz+56)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(ad)+860)) = t
	if t == 0 {
		v = A
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(t&-1048576)))
	if k == 0 {
		v = t
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ad + 860
	l = k + 128
	ae = c + 92
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if bA != 1 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	u = *(*int32)(unsafe.Add(a, uint32(k)+256))
	ag = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ag != 0 {
		goto F
	}
G:
	ak = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if ak != 0 {
		goto H
	}
I:
	bF = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if bF != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(bI) < uint32(bJ) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 20)
	a = m.M
	b = m.StepsLeft
b:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+88))
	v = bK
e:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	ao = v
	goto y
L:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	B = bB
	ah = ag << 2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(af-bC) <= 1048575 {
		goto b
	}
	ai = 4
	aj = ah - ai
	if aj != 0 {
		B = B + ai
		ah = aj
		goto M
	}
	goto G
H:
	bD = *(*int32)(unsafe.Add(a, uint32(u)+80))
	C = bD
	al = ak << 2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(af-bE) <= 1048575 {
		goto b
	}
	am = 4
	an = al - am
	if an != 0 {
		C = C + am
		al = an
		goto N
	}
	goto I
J:
	m.StepsLeft = b - 1
	bG = Fn1535(m, l, k+156)
	a = m.M
	b = m.StepsLeft
	if bG == 0 {
		goto L
	}
	goto K
O:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aq)
	E = aq
	goto i
s:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bX == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	bY = Fn1070(m, ap, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	goto t
o:
	ar = int32(uint32(i) >> 1)
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(as+16)))
	if uint32(int32(uint32(b5)>>5)) <= uint32(ar) {
		g = n
		goto a
	}
	at = 23
	b6 = *(*int32)(unsafe.Add(a, uint32(as+24)))
	au = *(*int32)(unsafe.Add(a, uint32(b6)))
	if au == 0 {
		F = at
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(au+int32(uint32(i)>>4)&268435452)))
	if int32(uint32(b7)>>(uint(ar)%32))&1 == 0 {
		F = at
		goto h
	}
	g = n
	goto a
}
func Fn5637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ak, b, al, d, w, am, an, ao, ap, h, r, aq, ar, as, i, x int32
	var at, y, au, av, aw, ax, ay, az, e, s, aA, z, aB, A, B, aC int32
	var aD, C, D, aE, aF, l, j, aG, aH, aI, aJ, aK, o, E, aL, F int32
	var G, H, aM, aN, aO, k, I, aP, J, aQ, aR, aS, aT, aU, aV, f int32
	var t, aW, K, aX, L, N, aY, aZ, O, P, a0, a1, n, g, a2, a3 int32
	var a4, a5, Q, R, a6, a7, a8, a9, q, S, T, U, V, W, X, Y int32
	var ba, Z, bb, u, aa, ab, ac, bc, bd, be, bf, ad, ae, bg, bh, af int32
	var bi, bj, v, bk, bl int32
	var p, ag, ah, ai, aj int64
	ak = m.G0
	b = ak - 96
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	d = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p&-4294967296 != -498216206336 {
		goto h
	}
	r = base.I32_wrap_i64(p)
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 25488168 {
		goto i
	}
	o = r
	E = b + 44
j:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = *(*int32)(unsafe.Add(a, uint32(aL)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	H = b + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	if o == G {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == 25488168 {
		goto l
	}
	k = o
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if aP&48 != 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aQ != 25437567 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+672))
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aS == aU {
		goto p
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if aV != 0 {
		n = 0
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if f == 0 {
		n = f
		goto b
	}
	t = f & -1048576
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if aW != 0 {
		n = f
		goto b
	}
	K = t - -64
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(f)>>6)&16380-256)))))
	L = int32(uint32(f) >> 3)
	if int32(uint32(aX)>>(uint(L)%32))&1 != 0 {
		n = f
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(t)+32))
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)+8))))
	if aY != 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if aZ == 1 {
		n = f
		goto b
	}
	O = 1
	P = L&131071 + O
	a0 = 0
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(P)>>3)&32764-256)))))
	if int32(uint32(a1)>>(uint(P)%32))&O == a0 {
		n = f
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, f)
	a = m.M
	c = m.StepsLeft
	n = f
b:
	g = n
d:
	if g != 0 {
		goto r
	}
s:
	if g == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4 != 25488168 {
		goto u
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = g
	R = a5
v:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 84
	m.StepsLeft = c - 1
	a6 = Fn5631(m, l0, F, b+92, 0, b+83)
	a = m.M
	c = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	q = a6
	S = a7
	T = a8
w:
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	if q != 0 {
		goto x
	}
	V = U
y:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ad = V
	ae = d
z:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.StepsLeft = c - 1
	af = Fn6436(m, bh, l0, b+40)
	a = m.M
	c = m.StepsLeft
	if af != 0 {
		goto A
	}
B:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	v = af
f:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	m.G0 = b + 96
	m.StepsLeft = c
	return v
h:
	if 18446743528248705024 <= uint64(p) {
		goto C
	}
	w = 0
D:
	switch w {
	case 0, 2:
		h = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[13])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	m.StepsLeft = c - 1
	Fn11038(m, l0, 55, b+16, 1)
	a = m.M
	c = m.StepsLeft
	v = 0
	goto f
G:
	h = 8477382
	goto a
H:
	h = 8534366
	goto a
I:
	am = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	h = ap
	goto a
J:
	h = 8411591
	goto a
L:
	h = 8479425
	goto a
K:
	h = 8493787
	goto a
E:
	h = 8480040
	goto a
F:
	h = 8529440
	goto a
C:
	w = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto D
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8428180
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8585540
	*(*int32)(unsafe.Add(a, uint32(b))) = 8511202
	m.StepsLeft = c - 1
	Fn11038(m, l0, 3, b, 1)
	a = m.M
	c = m.StepsLeft
	v = 0
	goto f
i:
	i = r
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if at&48 != 0 {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	au = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if au != 25437567 {
		goto O
	}
	av = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+672))
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if aw == ay {
		goto P
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if az != 0 {
		l = 0
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if e == 0 {
		l = e
		goto c
	}
	s = e & -1048576
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if aA != 0 {
		l = e
		goto c
	}
	z = s - -64
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(e)>>6)&16380-256)))))
	A = int32(uint32(e) >> 3)
	if int32(uint32(aB)>>(uint(A)%32))&1 != 0 {
		l = e
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+8))))
	if aC != 0 {
		goto Q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aD == 1 {
		l = e
		goto c
	}
	C = 1
	D = A&131071 + C
	aE = 0
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(D)>>3)&32764-256)))))
	if int32(uint32(aF)>>(uint(D)%32))&C == aE {
		l = e
		goto c
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	l = e
c:
	j = l
e:
	if j != 0 {
		goto R
	}
S:
	if j == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI != 25488168 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = aK
	E = aJ
	goto j
N:
	j = i
	goto e
O:
	j = i
	goto e
P:
	j = i
	goto e
Q:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	j = e
	goto e
R:
	if i != j {
		i = j
		goto M
	}
	goto S
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	ag = *(*int64)(unsafe.Add(a, uint32(q - -64)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 84
	W = 0
	if ag&-4294967296 == -498216206336 {
		goto T
	}
	X = W
U:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 68
	m.StepsLeft = c - 1
	Y = Fn5631(m, l0, F, b+92, 0, b+83)
	a = m.M
	c = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 56
	if Y != 0 {
		goto V
	}
	ac = W
W:
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	bc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ad = bf
	ae = be
	goto z
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 68
	V = H
	goto y
t:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 84
	q = 0
	S = a9
	T = d
	goto w
u:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Q = o
	R = b + 32
	goto v
n:
	g = k
	goto d
o:
	g = k
	goto d
p:
	g = k
	goto d
q:
	m.StepsLeft = c - 1
	Fn3537(m, f)
	a = m.M
	c = m.StepsLeft
	g = f
	goto d
r:
	if k != g {
		k = g
		goto m
	}
	goto s
T:
	X = base.I32_wrap_i64(ag)
	goto U
V:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if bb&1 != 0 {
		goto X
	}
	u = 0
Y:
	ah = *(*int64)(unsafe.Add(a, uint32(Y+56)))
	if base.I32_wrap_i64(ah) != 0 {
		goto Z
	}
	aa = u
aa:
	if ah&-4294967296 != -532575944704 {
		goto ab
	}
	ab = u
ac:
	ac = ab
	goto W
X:
	u = Z
	goto Y
Z:
	aa = Z
	goto aa
ab:
	ab = aa
	goto ac
A:
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(b)+40)))
	if ai == 0 {
		goto ad
	}
	aj = ai | -498216206336
ae:
	*(*int64)(unsafe.Add(a, uint32(l2))) = aj
	goto B
ad:
	aj = -532575944704
	goto ae
}
func Fn5638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ak, b, al, d, w, am, an, ao, ap, h, r, aq, ar, as, i, x int32
	var at, y, au, av, aw, ax, ay, az, e, s, aA, z, aB, A, B, aC int32
	var aD, C, D, aE, aF, l, j, aG, aH, aI, aJ, aK, o, E, aL, F int32
	var G, H, aM, aN, aO, k, I, aP, J, aQ, aR, aS, aT, aU, aV, f int32
	var t, aW, K, aX, L, N, aY, aZ, O, P, a0, a1, n, g, a2, a3 int32
	var a4, a5, Q, R, a6, a7, a8, a9, q, S, T, U, V, W, X, Y int32
	var ba, Z, bb, bc, u, aa, ab, ac, bd, be, bf, bg, ad, ae, bh, bi int32
	var af, bj, bk, v, bl, bm int32
	var p, ag, ah, ai, aj int64
	ak = m.G0
	b = ak - 96
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	d = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p&-4294967296 != -498216206336 {
		goto h
	}
	r = base.I32_wrap_i64(p)
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 25488168 {
		goto i
	}
	o = r
	E = b + 44
j:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = *(*int32)(unsafe.Add(a, uint32(aL)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	H = b + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	if o == G {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == 25488168 {
		goto l
	}
	k = o
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if aP&48 != 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aQ != 25437567 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+672))
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aS == aU {
		goto p
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if aV != 0 {
		n = 0
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if f == 0 {
		n = f
		goto b
	}
	t = f & -1048576
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if aW != 0 {
		n = f
		goto b
	}
	K = t - -64
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(f)>>6)&16380-256)))))
	L = int32(uint32(f) >> 3)
	if int32(uint32(aX)>>(uint(L)%32))&1 != 0 {
		n = f
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(t)+32))
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)+8))))
	if aY != 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if aZ == 1 {
		n = f
		goto b
	}
	O = 1
	P = L&131071 + O
	a0 = 0
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(P)>>3)&32764-256)))))
	if int32(uint32(a1)>>(uint(P)%32))&O == a0 {
		n = f
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, f)
	a = m.M
	c = m.StepsLeft
	n = f
b:
	g = n
d:
	if g != 0 {
		goto r
	}
s:
	if g == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4 != 25488168 {
		goto u
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = g
	R = a5
v:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 84
	m.StepsLeft = c - 1
	a6 = Fn5631(m, l0, F, b+92, 0, b+83)
	a = m.M
	c = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	q = a6
	S = a7
	T = a8
w:
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	if q != 0 {
		goto x
	}
	V = U
y:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ad = V
	ae = d
z:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.StepsLeft = c - 1
	af = Fn6436(m, bi, l0, b+40)
	a = m.M
	c = m.StepsLeft
	if af != 0 {
		goto A
	}
B:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	v = af
f:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	m.G0 = b + 96
	m.StepsLeft = c
	return v
h:
	if 18446743528248705024 <= uint64(p) {
		goto C
	}
	w = 0
D:
	switch w {
	case 0, 2:
		h = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[13])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	m.StepsLeft = c - 1
	Fn11038(m, l0, 55, b+16, 1)
	a = m.M
	c = m.StepsLeft
	v = 0
	goto f
G:
	h = 8477382
	goto a
H:
	h = 8534366
	goto a
I:
	am = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	h = ap
	goto a
J:
	h = 8411591
	goto a
L:
	h = 8479425
	goto a
K:
	h = 8493787
	goto a
E:
	h = 8480040
	goto a
F:
	h = 8529440
	goto a
C:
	w = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto D
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8428180
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8585527
	*(*int32)(unsafe.Add(a, uint32(b))) = 8511202
	m.StepsLeft = c - 1
	Fn11038(m, l0, 3, b, 1)
	a = m.M
	c = m.StepsLeft
	v = 0
	goto f
i:
	i = r
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if at&48 != 0 {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	au = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if au != 25437567 {
		goto O
	}
	av = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+672))
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if aw == ay {
		goto P
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if az != 0 {
		l = 0
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if e == 0 {
		l = e
		goto c
	}
	s = e & -1048576
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if aA != 0 {
		l = e
		goto c
	}
	z = s - -64
	aB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(e)>>6)&16380-256)))))
	A = int32(uint32(e) >> 3)
	if int32(uint32(aB)>>(uint(A)%32))&1 != 0 {
		l = e
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+8))))
	if aC != 0 {
		goto Q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aD == 1 {
		l = e
		goto c
	}
	C = 1
	D = A&131071 + C
	aE = 0
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(D)>>3)&32764-256)))))
	if int32(uint32(aF)>>(uint(D)%32))&C == aE {
		l = e
		goto c
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	l = e
c:
	j = l
e:
	if j != 0 {
		goto R
	}
S:
	if j == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI != 25488168 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = aK
	E = aJ
	goto j
N:
	j = i
	goto e
O:
	j = i
	goto e
P:
	j = i
	goto e
Q:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	j = e
	goto e
R:
	if i != j {
		i = j
		goto M
	}
	goto S
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	ag = *(*int64)(unsafe.Add(a, uint32(q - -64)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 84
	W = 0
	if ag&-4294967296 == -498216206336 {
		goto T
	}
	X = W
U:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 68
	m.StepsLeft = c - 1
	Y = Fn5631(m, l0, F, b+92, 0, b+83)
	a = m.M
	c = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 56
	if Y != 0 {
		goto V
	}
	ac = W
W:
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	be = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ad = bg
	ae = bf
	goto z
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 68
	V = H
	goto y
t:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 84
	q = 0
	S = a9
	T = d
	goto w
u:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Q = o
	R = b + 32
	goto v
n:
	g = k
	goto d
o:
	g = k
	goto d
p:
	g = k
	goto d
q:
	m.StepsLeft = c - 1
	Fn3537(m, f)
	a = m.M
	c = m.StepsLeft
	g = f
	goto d
r:
	if k != g {
		k = g
		goto m
	}
	goto s
T:
	X = base.I32_wrap_i64(ag)
	goto U
V:
	Z = 0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if bc&1 != 0 {
		goto X
	}
	u = bb
Y:
	ah = *(*int64)(unsafe.Add(a, uint32(Y+56)))
	if base.I32_wrap_i64(ah) != 0 {
		goto Z
	}
	aa = u
aa:
	if ah&-4294967296 != -532575944704 {
		goto ab
	}
	ab = u
ac:
	ac = ab
	goto W
X:
	u = Z
	goto Y
Z:
	aa = Z
	goto aa
ab:
	ab = aa
	goto ac
A:
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(b)+40)))
	if ai == 0 {
		goto ad
	}
	aj = ai | -498216206336
ae:
	*(*int64)(unsafe.Add(a, uint32(l2))) = aj
	goto B
ad:
	aj = -532575944704
	goto ae
}
func Fn5843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, c, aS, F, o, aT, aU, p, G, ae, af, H, ag, ah, q, f int32
	var ai, aj, k, aV, ak, al, I, h, d, am, aW, r, an, J, ao, ap int32
	var K, aq, ar, L, i, N, aX, aY, O, s, as, aZ, t, at, u, au int32
	var v, P, av, a0, a1, Q, a2, a3, aw, ax, R, ay, S, T, az, aA int32
	var a4, aB, a5, aC, U, V, a6, W, aD, aE, X, aF, aG, w, Y, aH int32
	var Z, a7, x, l, a8, aa, aI, aJ, a9, y, z, e, ba, bb, aK, aL int32
	var bc, ab, aM, bd, be, ac, bf, bg, aN, A int32
	var j, B, bh, bi, bj, g, n int64
	var C, aO, D, aP, bk, bl, ad, E, aQ float64
	aR = m.G0
	c = aR - 128
	m.G0 = c
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	o = *(*int32)(unsafe.Add(a, uint32(F-12)))
	if o == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+40)))
	p = 0
	G = F
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int64)(unsafe.Add(a, uint32(G)))
	B = j & -4294967296
	if 18446743536838639616 <= uint64(j) {
		goto m
	}
	if B == -541165879296 {
		goto n
	}
	ah = 0
	if 18446743528248705023 < uint64(j) {
		f = ah
		goto b
	}
	C = base.F64_reinterpret_i64(j)
	if base.F64_gt(C, float64(0)) == 0 {
		f = ah
		goto b
	}
	if base.F64_ge(C, float64(255)) != 0 {
		f = 255
		goto b
	}
	q = base.I32_trunc_sat_f64_u(C)
	aO = base.F64_sub(C, base.F64_convert_i32_u(q))
	if base.F64_eq(aO, float64(0.5)) != 0 {
		goto o
	}
	f = base.F64_gt(aO, float64(0.5)) + q
b:
	*(*uint8)(unsafe.Add(a, uint32(p+aU))) = uint8(f)
	ai = 1
	aj = p + ai
	if o != aj {
		p = aj
		G = G + 8
		goto l
	}
	A = ai
c:
	m.G0 = c + 128
	m.StepsLeft = b
	return A
e:
	if k == o {
		A = 1
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 16 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 | 1
	al = 56
	I = c + al
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + al
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aV
	h = o - k
	if 9 <= uint32(h) {
		goto p
	}
	aw = I
	ax = ak
q:
	R = 3
	ay = F + k<<(uint(R)%32)
	S = ay
	T = aw + ax<<(uint(R)%32)
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(T))) = bj
	az = 8
	aA = S + az
	if uint32(aA) < uint32(ay+h<<(uint(R)%32)) {
		S = aA
		T = T + az
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aB = a4 + h
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a5
	if aB == 0 {
		goto s
	}
	aC = 0
	U = aC
	V = aC
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	g = *(*int64)(unsafe.Add(a, uint32(a6+U)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	n = g & -4294967296
	if 18446743536838639616 <= uint64(g) {
		goto u
	}
	if n == -541165879296 {
		goto v
	}
	aG = 0
	if 18446743528248705023 < uint64(g) {
		e = aG
		goto a
	}
	D = base.F64_reinterpret_i64(g)
	if base.F64_gt(D, float64(0)) == 0 {
		e = aG
		goto a
	}
	if base.F64_ge(D, float64(255)) != 0 {
		e = 255
		goto a
	}
	w = base.I32_trunc_sat_f64_u(D)
	aP = base.F64_sub(D, base.F64_convert_i32_u(w))
	if base.F64_eq(aP, float64(0.5)) != 0 {
		goto w
	}
	e = base.F64_gt(aP, float64(0.5)) + w
a:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+40)))
	*(*uint8)(unsafe.Add(a, uint32(bb+k+V))) = uint8(e)
	aK = 1
	aL = V + aK
	bc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(aL) < uint32(bc) {
		U = U + 8
		V = aL
		goto t
	}
	ab = aK
f:
	aM = ab
x:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	ac = aM
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8637672
	bf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	aN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aN == I {
		A = ac
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aN)
	a = m.M
	b = m.StepsLeft
	A = ac
	goto c
k:
	k = 0
	goto e
m:
	if base.B2i32(B == -532575944704)|base.B2i32(B == -523986010112) != 0 {
		f = 0
		goto b
	}
	if B != -515396075520 {
		k = p
		goto e
	}
	f = base.B2i32(base.I32_wrap_i64(j) != 0)
	goto b
n:
	ae = base.I32_wrap_i64(j)
	af = 0
	if af < ae {
		goto z
	}
	H = af
A:
	if 255 <= H {
		goto B
	}
	ag = H
C:
	f = ag
	goto b
z:
	H = ae
	goto A
B:
	ag = 255
	goto C
o:
	f = q&1 + q
	goto b
p:
	d = c + 32
	am = c + 56
	if h == 1 {
		goto D
	}
E:
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = 1
	if h == an {
		goto F
	}
	K = h + r
	if base.B2i32(uint32(K) < uint32(h))|base.B2i32(134217727 < uint32(K)) != 0 {
		L = 0
		goto g
	}
	aq = 1
	ar = 3
	L = int32(uint32(aq<<(uint(0-base.I32_clz(K<<(uint(ar)%32)-aq))%32)) >> (uint(ar) % 32))
g:
	i = L
h:
	if i == 0 {
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aY != am {
		goto H
	}
	O = i
I:
	m.StepsLeft = b - 1
	s = Fn163(m, d, O)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto J
	}
K:
	Q = base.B2i32(s != 0)
i:
	if Q == 0 {
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aw = a3
	ax = a2
	goto q
H:
	m.StepsLeft = b - 1
	u = Fn163(m, d, i)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto M
	}
N:
	Q = base.B2i32(u != 0)
	goto i
D:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aW == am {
		O = 16
		goto I
	}
	goto E
F:
	if r == 0 {
		L = an
		goto g
	}
	if 134217727 < uint32(r) {
		i = 0
		goto h
	}
	J = 1
	ao = r << (uint(J) % 32)
	ap = ao << 3
	i = base.B2i32(7 < uint32(J<<(uint(0-base.I32_clz(ap-J))%32)-ap)) | ao
	goto h
G:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N&1 != 0 {
		goto O
	}
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+74)) = uint8(aX)
P:
	Q = 0
	goto i
O:
	m.StepsLeft = b - 1
	Fn6732(m, N&-2)
	a = m.M
	b = m.StepsLeft
	goto P
J:
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = t + as
	if !(uint32(at) < uint32(as+aZ<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
		goto K
	}
	bh = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(t+s))) = bh
	t = t + 8
	goto Q
M:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = 0
	P = au
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = v + au
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(av) < uint32(P+a0<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, P)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
		goto N
	}
	bi = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(v+u))) = bi
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = v + 8
	P = a1
	goto R
L:
	ac = 0
	goto y
s:
	aM = 1
	goto x
S:
	if n == -489626271744 {
		goto T
	}
	m.StepsLeft = b - 1
	a9 = Fn1672(m, l0, c+8, c+120)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		ab = W
		goto f
	}
U:
	E = *(*float64)(unsafe.Add(a, uint32(c)+120))
	if base.F64_gt(E, float64(0)) == 0 {
		goto V
	}
	if base.F64_ge(E, float64(255)) != 0 {
		goto W
	}
	y = base.I32_trunc_sat_f64_u(E)
	aQ = base.F64_sub(E, base.F64_convert_i32_u(y))
	if base.F64_eq(aQ, float64(0.5)) != 0 {
		goto X
	}
	z = base.F64_gt(aQ, float64(0.5)) + y
d:
	e = z
	goto a
u:
	W = 0
	if base.B2i32(n == -532575944704)|base.B2i32(n == -523986010112) != 0 {
		e = W
		goto a
	}
	if n != -515396075520 {
		goto S
	}
	e = base.B2i32(base.I32_wrap_i64(g) != 0)
	goto a
v:
	aD = base.I32_wrap_i64(g)
	aE = 0
	if aE < aD {
		goto Y
	}
	X = aE
Z:
	if 255 <= X {
		goto aa
	}
	aF = X
ab:
	e = aF
	goto a
Y:
	X = aD
	goto Z
aa:
	aF = 255
	goto ab
w:
	e = w&1 + w
	goto a
T:
	Y = base.I32_wrap_i64(g)
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aH&16 == 0 {
		goto ac
	}
	x = Y
	l = aH
ad:
	if l&2048 != 0 {
		ad = base.F64_convert_i32_u(int32(uint32(l) >> 16))
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if l&64 != 0 {
		goto ae
	}
	aa = a8
af:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if l&1024 != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	bl = Fn1803(m, aa, aI)
	a = m.M
	b = m.StepsLeft
	ad = bl
j:
	*(*float64)(unsafe.Add(a, uint32(c+120))) = ad
	aJ = 1
ah:
	if aJ != 0 {
		goto U
	}
	ab = W
	goto f
ac:
	m.StepsLeft = b - 1
	Z = Fn5955(m, Y, l0)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
		x = Z
		l = a7
		goto ad
	}
	aJ = 0
	goto ah
ae:
	aa = x + 8
	goto af
ag:
	m.StepsLeft = b - 1
	bk = Fn1801(m, aa, aI)
	a = m.M
	b = m.StepsLeft
	ad = bk
	goto j
V:
	z = 0
	goto d
W:
	z = 255
	goto d
X:
	z = y&1 + y
	goto d
}
func Fn5990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cx, k, aK, aL, Q, aM, aN, aO, aP, aQ, aR, w, cy, e, x, cz int32
	var R, aS, cA, aT, aU, cB, S, cC, y, aV, T, aW, aX, cD, cE, aY int32
	var cF, cG, cH, cI, p, cJ, U, aZ, a0, cK, a1, cL, V, a2, a3, cM int32
	var cN, a4, a5, cO, G, W, a6, cP, X, cQ, q, z, cR, f, A, cS int32
	var Y, a7, cT, a8, a9, cU, Z, cV, B, ba, aa, bb, bc, cW, cX, bd int32
	var cY, cZ, c0, c1, r, c2, ab, be, bf, c3, bg, c4, ac, bh, bi, c5 int32
	var c6, bj, bk, c7, H, ad, bl, c8, ae, c9, i, da, db, C, dc, af int32
	var D, dd, ag, bm, de, bn, bo, df, dg, dh, d, t, E, di, bp, dj int32
	var ah, bq, br, dk, dl, ai, dm, c, u, bs, bt, dn, v, I, aj, bu int32
	var J, F, bv, ak, al, bw, bx, by, am, an, bz, bA, K, do, bB, ao int32
	var dp, bC, bD, bE, dq, dr, ds, bF, dt, bG, du, dv, dw, dx, dy, ap int32
	var bH, dz, dA, dB, aq, dC, dD, dE, g, dF, h, bI, bJ, dG, bK, dH int32
	var bL, ar, as, bM, at, bN, bO, dI, dJ, bP, bQ, bR, bS, bT, au, bU int32
	var bV, L, bW, bX, N, av, bY, bZ, aw, b0, b1, b2, ax, b3, ay, az int32
	var aA, dK, b4, b5, b6, b7, b8, dL, b9, ca, dM, dN, cb, dO, cc, dP int32
	var cd, dQ, dR, dS, dT, dU, aB, ce, dV, dW, dX, aC, dY, dZ, d0, d1 int32
	var d2, d3, l, d4, d5, d6, d7, cf, cg, d8, ch, ci, aD, n, d9, ea int32
	var aE, eb, ec, ed, cj, ck, ee, aF, ef, eg, eh, cl, O, ei, cm, aG int32
	var cn, aH, co, aI, cp, ej, cq, cr, cs, ct, j, ek, s, el, em, en int32
	var eo, ep, eq, er, cu, es, et, eu, ev, ew, aJ, ex, ey, cv, o, cw int32
	var ez, P, eA int32
	var eB, eC, eD, eE, eF, eG int64
	_, _, _, _, _, _, _, _ = dC, dY, d4, d5, d6, ei, es, ex
	cx = m.G0
	k = cx - 16
	m.G0 = k
	if uint32(l2) <= 24 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l0 + 36
	C = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1312)))
	if uint32(l3) < uint32(dc) {
		goto v
	}
	m.StepsLeft = b - 1
	dh = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	d = dh
h:
	if d != 0 {
		goto w
	}
x:
	if d == 0 {
		goto y
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if dl != 0 {
		goto z
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	d4 = 48
	d5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	d6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l)+48)), base.Ui32(d3)))
	d7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if uint32(d7) < uint32(cf) {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	d8 = *(*int32)(unsafe.Add(a, uint32(cg)+968))
	if d8 != 0 {
		goto a
	}
	ch = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	ci = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if ci == -1 {
		goto A
	}
	aD = ci
B:
	if uint32(ch) < uint32(aD) {
		goto a
	}
	n = cg + 832
	d9 = 5
	ea = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ea+172)))
	eb = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+968))
	if ec != 0 {
		goto a
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	cj = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+2349)) = uint16(cj)
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2348)) = uint8(ck)
	*(*uint8)(unsafe.Add(a, uint32(n)+2351)) = uint8(cj)
	*(*int64)(unsafe.Add(a, uint32(n)+2340)) = base.I64_extend_i32_u(ch) | base.I64_extend_i32_u(aD)<<32
	if ed == ck {
		goto C
	}
	eu = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+2316)) = uint8(eu)
	ev = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+3196))))
	if ev != 99 {
		goto a
	}
D:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+3196)), uint32(d9))
	ew = *(*int32)(unsafe.Add(a, uint32(n)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ew)+68))
	ex = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aJ)+1260)), base.Ui32(int32(2))))
	ey = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aJ)+1276)), uint32(ey))
	m.StepsLeft = b - 1
	Fn7353(m, aJ)
	a = m.M
	b = m.StepsLeft
a:
	cv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(cv)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	o = d
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return o
E:
	cw = 0
	ez = m.G0
	P = ez - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(P))) = cw
	m.StepsLeft = b - 1
	eA = Fn10873(m, 8584077, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = eA
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if uint32(l2) <= 2 {
		goto F
	}
	if 8 < uint32(l2) {
		goto G
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1312)))
	if uint32(l3) < uint32(cy) {
		goto H
	}
	m.StepsLeft = b - 1
	cQ = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	q = cQ
i:
	if q == 0 {
		o = 0
		goto b
	}
	db = 1104
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q))), uint32(db))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l2
	eE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = eE
	o = q
	goto b
G:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1312)))
	if uint32(l3) < uint32(cR) {
		goto I
	}
	m.StepsLeft = b - 1
	c9 = Fn3396(m, l1, 43)
	a = m.M
	b = m.StepsLeft
	i = c9
j:
	if i == 0 {
		goto J
	}
	da = 1232
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(da))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l2
	eB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = eD
	o = i
	goto b
F:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if l2 != 0 {
		goto K
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[63])))
	if aR == 0 {
		goto c
	}
	o = aR
	goto b
K:
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[62])))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l2 == 1 {
		goto L
	}
	if base.I32_extend8_s(Q) < 0 {
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[64]))))
	if aM == 255 {
		goto c
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	if aN < 0 {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[64]))))
	if aO == 255 {
		goto c
	}
	aP = aL + aM<<8 + aO<<2
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ == 0 {
		goto c
	}
	o = aQ
	goto b
L:
	aP = aL + Q<<2 + 16384
	goto M
H:
	e = w + 1448
	x = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	aS = R + 24
	if uint32(aS) <= uint32(cz) {
		goto N
	}
	S = 2
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	m.StepsLeft = b - 1
	aV = Fn3680(m, y)
	a = m.M
	b = m.StepsLeft
	if aV == 99 {
		goto O
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if cF != 0 {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = b - 1
	Fn3483(m, cG+832, aV)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, _consts[65]))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cC+cH))))
	if cI != 1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	aZ = U + 8
	a0 = U + 24
	if uint32(a0) <= uint32(cJ) {
		goto P
	}
	m.StepsLeft = b - 1
	cL = Fn3680(m, p)
	a = m.M
	b = m.StepsLeft
	if cL != 99 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	a2 = V + 8
	a3 = V + 24
	cM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(cM) < uint32(a3) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	*(*int32)(unsafe.Add(a, uint32(V))) = S | e
	cN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a4 = cN + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a4
	if a4 != 200 {
		G = a2
		goto e
	}
	a5 = a2
Q:
	W = p
	a6 = a5
R:
	cP = *(*int32)(unsafe.Add(a, uint32(W)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(W)+156)) = e
	X = a6
l:
	q = X
	goto i
N:
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	*(*int32)(unsafe.Add(a, uint32(R))) = e | 2
	cA = *(*int32)(unsafe.Add(a, uint32(w)+1464))
	aT = cA + 1
	*(*int32)(unsafe.Add(a, uint32(w)+1464)) = aT
	aU = R + 8
	if aT != 200 {
		q = aU
		goto i
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)+156))
	*(*int32)(unsafe.Add(a, uint32(w)+1456)) = cB
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = e
	q = aU
	goto i
e:
	X = G
	goto l
O:
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	aW = T + 8
	aX = T + 24
	cD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(cD) < uint32(aX) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	*(*int32)(unsafe.Add(a, uint32(T))) = S | e
	cE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aY = cE + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aY
	if aY != 200 {
		G = aW
		goto e
	}
	W = y
	a6 = aW
	goto R
S:
	X = 0
	goto l
d:
	m.StepsLeft = b - 1
	cO = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	G = cO
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	*(*int32)(unsafe.Add(a, uint32(U))) = S | e
	cK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a1 = cK + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a1
	if a1 == 200 {
		a5 = aZ
		goto Q
	}
	G = aZ
	goto e
I:
	f = z + 1448
	A = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	a7 = Y + 40
	if uint32(a7) <= uint32(cS) {
		goto T
	}
	Z = 2
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	m.StepsLeft = b - 1
	ba = Fn3680(m, B)
	a = m.M
	b = m.StepsLeft
	if ba == 99 {
		goto U
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if cY != 0 {
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = b - 1
	Fn3483(m, cZ+832, ba)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, _consts[65]))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(cV+c0))))
	if c1 != 1 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	c2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	be = ab + 8
	bf = ab + 40
	if uint32(bf) <= uint32(c2) {
		goto V
	}
	m.StepsLeft = b - 1
	c4 = Fn3680(m, r)
	a = m.M
	b = m.StepsLeft
	if c4 != 99 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	bh = ac + 8
	bi = ac + 40
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(c5) < uint32(bi) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bi
	*(*int32)(unsafe.Add(a, uint32(ac))) = Z | f
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bj = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bj
	if bj != 200 {
		H = bh
		goto g
	}
	bk = bh
W:
	ad = r
	bl = bk
X:
	c8 = *(*int32)(unsafe.Add(a, uint32(ad)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(ad)+156)) = f
	ae = bl
m:
	i = ae
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	*(*int32)(unsafe.Add(a, uint32(Y))) = f | 2
	cT = *(*int32)(unsafe.Add(a, uint32(z)+1464))
	a8 = cT + 1
	*(*int32)(unsafe.Add(a, uint32(z)+1464)) = a8
	a9 = Y + 8
	if a8 != 200 {
		i = a9
		goto j
	}
	cU = *(*int32)(unsafe.Add(a, uint32(A)+156))
	*(*int32)(unsafe.Add(a, uint32(z)+1456)) = cU
	*(*int32)(unsafe.Add(a, uint32(A)+156)) = f
	i = a9
	goto j
g:
	ae = H
	goto m
U:
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	bb = aa + 8
	bc = aa + 40
	cW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(cW) < uint32(bc) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z | f
	cX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bd = cX + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bd
	if bd != 200 {
		H = bb
		goto g
	}
	ad = B
	bl = bb
	goto X
Y:
	ae = 0
	goto m
f:
	m.StepsLeft = b - 1
	c7 = Fn3396(m, l1, 43)
	a = m.M
	b = m.StepsLeft
	H = c7
	goto g
V:
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	*(*int32)(unsafe.Add(a, uint32(ab))) = Z | f
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bg = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bg
	if bg == 200 {
		bk = be
		goto W
	}
	H = be
	goto g
J:
	o = 0
	goto b
v:
	af = C + 1448
	D = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	dd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	bm = ag + 24
	if !(uint32(bm) <= uint32(dd)) {
		m.StepsLeft = b - 1
		dg = Fn3395(m, l1, 2, 44, 16, af)
		a = m.M
		b = m.StepsLeft
		d = dg
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | 2
	de = *(*int32)(unsafe.Add(a, uint32(C)+1464))
	bn = de + 1
	*(*int32)(unsafe.Add(a, uint32(C)+1464)) = bn
	bo = ag + 8
	if bn != 200 {
		d = bo
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(D)+156))
	*(*int32)(unsafe.Add(a, uint32(C)+1456)) = df
	*(*int32)(unsafe.Add(a, uint32(D)+156)) = af
	d = bo
	goto h
Z:
	m.StepsLeft = b - 1
	Fn6691(m, 8467171)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	t = *(*int32)(unsafe.Add(a, uint32(k+8)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	di = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if di|base.B2i32(bp != 1) == 0 {
		goto aa
	}
	if bp == 3 {
		goto ab
	}
	bq = 1040
ac:
	br = bq
ad:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(br))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	dk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dk
	goto x
aa:
	dj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	ah = Fn1061(m, E)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto Z
	}
	if E != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(t))) = E
	br = 1040
	goto ad
ae:
	base.MemoryCopy(m, ah, dj, E)
	goto af
ab:
	bq = 5136
	goto ac
y:
	o = 0
	goto b
z:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	switch dm - 2 {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
		goto a
	}
n:
	d0 = 1040
	d1 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(d0))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	o = d1
	goto b
ag:
	dE = *(*int32)(unsafe.Add(a, uint32(ai)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	dF = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dF
	h = g + 40
	bI = k + 12
	bJ = 0
	dG = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ar = 32 - bL
	as = int32(1) << (uint(ar) % 32)
	bM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bM != 0 {
		goto ai
	}
	at = bJ
aj:
	if uint32(int32(uint32(at*3)>>2)) <= uint32(bK+dH) {
		goto ak
	}
	bR = bL
	bS = ar
	bT = as
	au = bM
al:
	bU = -2
	bV = dG * -480352335
	if uint32(bV) <= 1 {
		goto am
	}
	L = bV & bU
an:
	bW = int32(uint32(L) >> (uint(bR) % 32))
	bX = 2
	N = au + bW<<(uint(bX)%32)
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(av) < uint32(bX) {
		goto ao
	}
	bZ = -1
	aw = 1
	b0 = N
	b1 = bW
	b2 = av
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 | ax
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ay = (aw + b1) & int32(int64(bZ<<(uint(bS)%32))^int64(bZ))
	az = b3 + ay<<2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(ax) < uint32(aA) {
		aw = aw + ax
		b0 = az
		b1 = ay
		b2 = aA
		goto ap
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	b4 = 2
	b5 = az
	b6 = aA
	b7 = b3 + int32(1)<<(uint(32-dK)%32)<<(uint(b4)%32) + ay<<(uint(b4)%32)
aq:
	b8 = 1
	if b6 == b8 {
		goto ar
	}
	ca = L
as:
	*(*int32)(unsafe.Add(a, uint32(b5))) = ca
	dM = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dN + 1
	cb = b8
at:
	if cb == 0 {
		goto n
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g)+64))
	cc = dO + dE
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = cc
	dP = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if uint32(cc) <= uint32(dP<<3) {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)+144))
	dQ = *(*int32)(unsafe.Add(a, uint32(cd)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+968))
	if dR == 3 {
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(g)+204))
	if dS != 99 {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aB = dU - 1
	ce = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(ce) <= uint32(aB) {
		goto au
	}
	dV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(dV+aB<<2)))
	*(*int32)(unsafe.Add(a, uint32(g)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(g))) = dW - -1048576
	dX = *(*int32)(unsafe.Add(a, uint32(cd)))
	aC = *(*int32)(unsafe.Add(a, uint32(dX)+68))
	dY = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aC)+1260)), base.Ui32(int32(1))))
	dZ = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aC)+1276)), uint32(dZ))
	m.StepsLeft = b - 1
	Fn7353(m, aC)
	a = m.M
	b = m.StepsLeft
o:
	goto a
ah:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	u = c + 868
	bs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+872))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+876))
	if bt == dn {
		goto av
	}
	bB = bt
aw:
	ao = bB + 1
	*(*int32)(unsafe.Add(a, uint32(c)+872)) = ao
	if ao == 0 {
		goto E
	}
	dp = *(*int32)(unsafe.Add(a, uint32(u)))
	bC = dp + ao<<3
	bD = 8
	bE = bs - bD
	*(*int32)(unsafe.Add(a, uint32(bC-4))) = bE
	*(*int32)(unsafe.Add(a, uint32(bC-bD))) = d
	dq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bE)))))
	if 1 < uint32(dq) {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bs-4)))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bF = dr + ds + 8
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bF
	dt = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if uint32(bF) <= uint32(dt<<3) {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+144))
	du = *(*int32)(unsafe.Add(a, uint32(bG)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+968))
	if dv == 3 {
		goto p
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if dw != 99 {
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = dy - 1
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bH) <= uint32(ap) {
		goto ax
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+ap<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(c))) = dA - -1048576
	dB = *(*int32)(unsafe.Add(a, uint32(bG)))
	aq = *(*int32)(unsafe.Add(a, uint32(dB)+68))
	dC = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aq)+1260)), base.Ui32(int32(1))))
	dD = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aq)+1276)), uint32(dD))
	m.StepsLeft = b - 1
	Fn7353(m, aq)
	a = m.M
	b = m.StepsLeft
p:
	goto a
av:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == c+880 {
		J = 16
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if I == 0 {
		J = 1
		goto q
	}
	if 134217727 < uint32(I) {
		goto ay
	}
	aj = 1
	bu = I << 4
	J = I<<(uint(aj)%32) | base.B2i32(7 < uint32(aj<<(uint(0-base.I32_clz(bu-aj))%32)-bu))
q:
	m.StepsLeft = b - 1
	F = Fn1061(m, J<<3)
	a = m.M
	b = m.StepsLeft
	if c+880 == v {
		goto az
	}
	if F == 0 {
		goto aA
	}
	by = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if by != 0 {
		goto aB
	}
aC:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	K = 1
k:
	if K == 0 {
		goto n
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+872))
	bB = do
	goto aw
ay:
	K = 0
	goto k
az:
	if F == 0 {
		goto aD
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bv == 0 {
		goto r
	}
	ak = F
	al = v
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = eF
	bw = 8
	bx = al + bw
	if uint32(bx) < uint32(v+bv<<3) {
		ak = ak + bw
		al = bx
		goto aE
	}
	goto r
aD:
	K = 0
	goto k
aA:
	K = 0
	goto k
aB:
	am = F
	an = v
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(am))) = eG
	bz = 8
	bA = an + bz
	if uint32(bA) < uint32(v+by<<3) {
		am = am + bz
		an = bA
		goto aF
	}
	goto aC
ax:
	m.StepsLeft = b - 1
	Fn10874(m, ap, bH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	at = as
	goto aj
ak:
	bN = 2
	if uint32(bK) < uint32(int32(uint32(at)>>(uint(bN)%32))) {
		goto aG
	}
	bO = as
aH:
	m.StepsLeft = b - 1
	dI = Fn1135(m, h, bO)
	a = m.M
	b = m.StepsLeft
	if dI == 2 {
		cb = bJ
		goto at
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bQ = 32 - bP
	bR = bP
	bS = bQ
	bT = int32(1) << (uint(bQ) % 32)
	au = dJ
	goto al
aG:
	bO = bN << (uint(ar) % 32)
	goto aH
am:
	L = bU
	goto an
ao:
	if au != 0 {
		goto aI
	}
	bY = 0
aJ:
	b5 = N
	b6 = av
	b7 = N + bY<<2
	goto aq
aI:
	bY = bT
	goto aJ
ar:
	dL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b9 = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dL - b9
	ca = L | b9
	goto as
au:
	m.StepsLeft = b - 1
	Fn10874(m, aB, ce)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aD = cf
	goto B
C:
	ee = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = *(*int32)(unsafe.Add(a, uint32(ee)+68))
	if aF != aE {
		goto s
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+968))
	if eg&-2 == 2 {
		goto s
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aF)+112))
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(eh)+3668)) = uint8(cl)
	O = *(*int32)(unsafe.Add(a, uint32(aF)+112))
	ei = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(O)+4020)), base.Ui32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(O)+944))
	if cm == 0 {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(O)+940))
	cn = cm << 2
	aH = cn - 4
	co = 28
	if aH&co != co {
		goto aK
	}
	ct = aG
aL:
	if uint32(aH) < 28 {
		goto t
	}
	j = ct
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = *(*int32)(unsafe.Add(a, uint32(j)))
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(ek)+2316)) = uint8(s)
	el = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*uint8)(unsafe.Add(a, uint32(el)+2316)) = uint8(s)
	em = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*uint8)(unsafe.Add(a, uint32(em)+2316)) = uint8(s)
	en = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*uint8)(unsafe.Add(a, uint32(en)+2316)) = uint8(s)
	eo = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*uint8)(unsafe.Add(a, uint32(eo)+2316)) = uint8(s)
	ep = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*uint8)(unsafe.Add(a, uint32(ep)+2316)) = uint8(s)
	eq = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*uint8)(unsafe.Add(a, uint32(eq)+2316)) = uint8(s)
	er = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*uint8)(unsafe.Add(a, uint32(er)+2316)) = uint8(s)
	cu = j + 32
	if cu != aG+cn {
		j = cu
		goto aM
	}
t:
	es = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(O)+4020)), base.Ui32(int32(1))))
	et = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+3196))))
	if et == 99 {
		goto D
	}
	goto a
s:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	aI = aG
	cp = 0 - (int32(uint32(aH)>>2)+1)&7
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aI)))
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(ej)+2316)) = uint8(cq)
	cr = aI + 4
	cs = cp + cq
	if cs != 0 {
		aI = cr
		cp = cs
		goto aN
	}
	ct = cr
	goto aL
}
func Fn6441(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, c, f, aZ, u, l, F, a0, n, v, a1, w, a2, o, e, a3 int32
	var G, ad, p, H, a4, q, r, a5, I, x, a6, ae, y, af, a7, a8 int32
	var a9, ba, ag, ah, bb, bc, bd, be, bf, bg, ai, bh, J, bi, bj, d int32
	var aj, ak, al, bk, bl, K, bm, am, bn, bo, an, ao, ap, L, aq, bp int32
	var ar, z, N, as, O, P, at, au, Q, av, aw, ax, R, ay, S, T int32
	var U, bq, az, aA, V, br, aB, aC, bs, bt, bu, A, B, bv, aD, bw int32
	var bx, aE, by, W, bz, aF, g, s, bA, t, bB, aG, h, aH, bC, bD int32
	var aI, aJ, bE, X, aK, aL, bF, bG, C, bH, aM, aN, bI, Y, bJ, bK int32
	var bL, bM, D, Z, aa, bN, i, aO, bO, bP, bQ, aP, bR, bS, bT, bU int32
	var j, aQ, bV, bW, bX, aR, bY, bZ, b0, b1, b2, b3, b4, aS, E, k int32
	var b5, aT, aU, b6, b7, b8, aV, aW, aX, b9, ab, ca, cb, cc int32
	var ac, cd, ce int64
	_, _, _, _, _, _, _ = bL, bQ, bT, bX, b0, b8, cc
	aY = m.G0
	c = aY - 80
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if f != 0 {
		goto i
	}
	u = 0
j:
	l = f + u<<2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	F = l + u*56
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F
	if f == 0 {
		w = l
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1 < uint32(a0) {
		w = l
		goto d
	}
	n = u<<2 + f + 56
	v = f + 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(F) <= uint32(n) {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(a1) < 2 {
		n = n + 56
		v = v + 4
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	w = n
d:
	a2 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	if F != w {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn6440(m, c+20)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aT == 0 {
		goto o
	}
	aW = aT << 2
	if 12 <= uint32(aW) {
		goto p
	}
	ab = 4
q:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ca == 0 {
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if int32(uint32(ab)>>(uint(32-cb)%32)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cc = Fn6434(m, l0, ab, 0)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return
i:
	u = int32(1) << (uint(32-aZ) % 32)
	goto j
m:
	o = w
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if e != 0 {
		goto s
	}
	G = 0
t:
	ad = G << 2
	p = e + ad
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	H = p + G<<3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = H
	if e == 0 {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(a4) {
		I = e
		x = p
		goto e
	}
	q = e + 4
	r = e + ad + 8
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(H) <= uint32(r) {
		goto w
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(a5) < 2 {
		q = q + 4
		r = r + 8
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = r
	I = q
	x = r
e:
	a6 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(a6)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o + 8
	if x != H {
		goto x
	}
y:
	t = c + 48
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(t)+20)))
	if bB != 1 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cd = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = cd + 256
	h = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	aI = 32 - bD
	aJ = int32(1) << (uint(aI) % 32)
	bE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bE != 0 {
		goto z
	}
	X = 0
A:
	if uint32(aH+bC) < uint32(int32(uint32(X*3)>>2)) {
		goto b
	}
	aK = 2
	if uint32(aH) < uint32(int32(uint32(X)>>(uint(aK)%32))) {
		goto B
	}
	aL = aJ
C:
	m.StepsLeft = b - 1
	bF = Fn1130(m, h, aL, 0)
	a = m.M
	b = m.StepsLeft
	if bF != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1131(m, h)
	a = m.M
	b = m.StepsLeft
b:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(t)+21)))
	if bG != 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(C)+20))
	aM = bH << 2
	if 12 <= uint32(aM) {
		goto D
	}
	Y = 4
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bJ == 0 {
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if int32(uint32(Y)>>(uint(32-bK)%32)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bL = Fn1130(m, C, Y, 0)
	a = m.M
	b = m.StepsLeft
c:
	bM = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if bM == 0 {
		goto F
	}
G:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	E = b4 + 4
	k = b3 + 56
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aS) <= uint32(k) {
		goto I
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(b5) < 2 {
		E = E + 4
		k = k + 56
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	if aS != k {
		o = k
		goto r
	}
	goto n
s:
	G = int32(1) << (uint(32-a3) % 32)
	goto t
u:
	I = 0
	x = p
	goto e
x:
	ae = I
	y = x
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = af
	if af != 0 {
		goto K
	}
L:
	ah = y + 4
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bc)
	if bb == 0 {
		goto M
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+12))
	m.StepsLeft = b - 1
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, l1, ah, 8452984)
	a = m.M
	b = m.StepsLeft
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ai)
	if bg == ai {
		goto N
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	J = bh
O:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if bi == bj {
		W = J
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aj = c + 8
	ak = c + 44
	al = *(*int32)(unsafe.Add(a, uint32(aj)))
	bk = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(ak)))
	K = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bm&1 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+20))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bo - an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	ap = 32 - ao
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = -2
	bp = *(*int32)(unsafe.Add(a, uint32(ak)))
	ar = bp * -480352335
	if uint32(ar) <= uint32(an) {
		goto R
	}
	z = ar & aq
S:
	N = int32(uint32(z) >> (uint(ao) % 32))
	as = 2
	O = L + N<<(uint(as)%32)
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(P) < uint32(as) {
		goto T
	}
	au = -1
	Q = 1
	av = O
	aw = N
	ax = P
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 1
	*(*int32)(unsafe.Add(a, uint32(av))) = ax | R
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = (Q + aw) & int32(int64(au<<(uint(ap)%32))^int64(au))
	T = ay + S<<2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(R) < uint32(U) {
		Q = Q + R
		av = T
		aw = S
		ax = U
		goto U
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	az = T
	aA = U
	V = ay + int32(1)<<(uint(32-bq)%32)<<2 + S<<3
V:
	if aA == 1 {
		goto W
	}
	aC = z
X:
	*(*int32)(unsafe.Add(a, uint32(az))) = aC
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(V))) = bl
	bs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bs + 1
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(bt)
	W = base.I32_wrap_i64(ac)
f:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g = W + 8
	s = bz + 4
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = s
	if uint32(aF) <= uint32(g) {
		goto Z
	}
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(bA) < 2 {
		g = g + 8
		s = s + 4
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	if g != aF {
		ae = s
		y = g
		goto J
	}
	goto y
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bv&1 != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
ab:
	bx = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = bx - aE
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(aE)
	by = *(*int32)(unsafe.Add(a, uint32(c)+48))
	W = by
	goto f
K:
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	m.StepsLeft = b - 1
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+44, 8453006)
	a = m.M
	b = m.StepsLeft
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ag)
	if ba == ag {
		A = ae
		goto g
	}
	goto L
N:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	A = bu
	goto g
M:
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bd)
	J = y
	goto O
P:
	am = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = am
	bn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bn + am
	goto Q
R:
	z = aq
	goto S
T:
	if L != 0 {
		goto ac
	}
	at = 0
ad:
	az = O
	aA = P
	V = L + at<<2 + N<<3
	goto V
ac:
	at = int32(1) << (uint(ap) % 32)
	goto ad
W:
	br = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = br - aB
	aC = z | aB
	goto X
aa:
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	bw = *(*int32)(unsafe.Add(a, uint32(B)+24))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = bw + aD
	goto ab
z:
	X = aJ
	goto A
B:
	aL = aK << (uint(aI) % 32)
	goto C
D:
	aN = 1
	bI = base.I32_div_u_s(aM|2, int32(3))
	Y = aN << (uint(0-base.I32_clz(bI-aN)) % 32)
	goto E
F:
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Z = c + 20
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bN&1 != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(Z)))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+44))
	switch aQ {
	case 0, 4:
		goto af
	default:
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)+40))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+52))
	bX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bV)+48)), base.Ui32(bW<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
af:
	aR = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aR == 0 {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	b0 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bY)+48)), base.Ui32(int32(12)<<(uint(32-bZ)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
h:
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = b1 - 1
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(b2)
	goto G
ae:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	i = *(*int32)(unsafe.Add(a, uint32(Z)))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+44))
	switch aO {
	case 0, 4:
		goto ag
	default:
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i)+40))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+52))
	bQ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bO)+48)), base.Ui32(bP<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
ag:
	aP = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aP != 0 {
		goto ah
	}
ai:
	bU = *(*int32)(unsafe.Add(a, uint32(D)+24))
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = bU + 1
	goto h
ah:
	bR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	bT = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bR)+48)), base.Ui32(int32(12)<<(uint(32-bS)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, aP)
	a = m.M
	b = m.StepsLeft
	goto ai
o:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aU != 0 {
		goto aj
	}
ak:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aV
	ce = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce&-256 + 286
	goto a
aj:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	b8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b6)+48)), base.Ui32(int32(60)<<(uint(32-b7)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	goto ak
p:
	aX = 1
	b9 = base.I32_div_u_s(aW|2, int32(3))
	ab = aX << (uint(0-base.I32_clz(b9-aX)) % 32)
	goto q
}
func Fn6634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, d, l, e, n, o, p, q, f, r, g, h, s, t, u int32
	var v, w, x, y, z, A, B, i, C, D, E, F, G, H, I, J int32
	var j int64
	k = m.G0
	b = k - 80
	m.G0 = b
	d = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	e = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	j = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(l2) | j
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(l1) | j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	q = *(*int32)(unsafe.Add(a, uint32(p)+1480))
	f = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g = b + 68
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	h = b + 76
	m.StepsLeft = c - 1
	s = Fn6838(m, l0, b - -64, h, b+32, l3)
	a = m.M
	c = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if s != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[12])))
		x = *(*int32)(unsafe.Add(a, uint32(w)+236))
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
		y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
		m.StepsLeft = c - 1
		z = Fn6838(m, l0, b+52, h, b+16, l4)
		a = m.M
		c = m.StepsLeft
		A = *(*int32)(unsafe.Add(a, uint32(b)+68))
		B = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(A))) = B
		i = z
	} else {
		i = 0
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	m.G0 = b + 80
	m.StepsLeft = c
	return i
}
func Fn6652(m *base.Module, l0 int32, l1 int32) {
	var bd uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, be, c, l, e, bf, A, B, n, aa, ab, ac, ad, bg, C, ae int32
	var bh, f, af, ag, ah, ai, aj, ak, al, am, an, ao, i, ap, bi, d int32
	var o, p, aq, D, ar, as, E, q, bj, at, au, av, aw, r, s, bk int32
	var bl, bm, ax, ay, az, F, aA, aB, aC, G, t, u, aD, bn, H, aE int32
	var aF, aG, v, w, bo, bp, bq, aH, br, I, J, K, aI, j, bs, aJ int32
	var bt, bu, aK, bv, L, aL, bw, g, aM, aN, aO, aP, aQ, k, aR, h int32
	var N, x, aS, bx, aT, aU, y, by, aV, aW, aX, aY, O, P, Q, R int32
	var S, bz, T, z, bA, U, V, bB, aZ, W, a0, bC, bD, bE, bF, a1 int32
	var bG, a2, bH, bI, bJ, bK, a3, a4, bL, bM, a5, bN, bO, a6, bP, bQ int32
	var bR, bS, X, bT, bU, a7, bV, bW, a8, a9, bX, bY, ba, bZ, b0, bb int32
	var b1, b2, b3, b4, Y, b5, b6, bc, b7 int32
	_, _, _, _, _, _, _, _ = bm, bq, bA, bJ, bT, bV, b5, b7
	Z = 0
	be = m.G0
	c = be - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if base.B2i32(l == Z)|base.B2i32(l1|base.B2i32(7 < uint32(l)) == Z) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn1061(m, 48)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto j
	}
	ac = l0 + 16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ad != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = l0 + 28
	if ak == al {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = al
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
m:
	bW = m.G1
	a8 = 40
	*(*int32)(unsafe.Add(a, uint32(bW+a8))) = V
	a9 = 8530192
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX+a8)))
	m.StepsLeft = b - 1
	ba = Fn927(m, bY)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, _consts[28]))
	if bZ < 0 {
		goto n
	}
	m.StepsLeft = b - 1
	b0 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bb = b0
o:
	b1 = *(*int32)(unsafe.Add(a, _consts[29]))
	b2 = *(*int32)(unsafe.Add(a, _consts[30]))
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if b3 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	b4 = Fn1018(m, a9)
	a = m.M
	b = m.StepsLeft
	Y = 25925896
	m.StepsLeft = b - 1
	b5 = Fn985(m, a9, b4, 1, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, Y)
	a = m.M
	b = m.StepsLeft
p:
	m.StepsLeft = b - 1
	b6 = Fn1018(m, ba)
	a = m.M
	b = m.StepsLeft
	bc = 25925896
	m.StepsLeft = b - 1
	b7 = Fn985(m, ba, b6, 1, bc)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[30])) = b2
	*(*int32)(unsafe.Add(a, _consts[29])) = b1
	if base.B2i32(bb == 0) == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bK = m.G1
	a3 = 40
	*(*int32)(unsafe.Add(a, uint32(bK+a3))) = ao
	a4 = 8530256
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL+a3)))
	m.StepsLeft = b - 1
	a5 = Fn927(m, bM)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, _consts[28]))
	if bN < 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bO = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	a6 = bO
u:
	bP = *(*int32)(unsafe.Add(a, _consts[29]))
	bQ = *(*int32)(unsafe.Add(a, _consts[30]))
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if bR == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	bS = Fn1018(m, a4)
	a = m.M
	b = m.StepsLeft
	X = 25925896
	m.StepsLeft = b - 1
	bT = Fn985(m, a4, bS, 1, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, X)
	a = m.M
	b = m.StepsLeft
v:
	m.StepsLeft = b - 1
	bU = Fn1018(m, a5)
	a = m.M
	b = m.StepsLeft
	a7 = 25925896
	m.StepsLeft = b - 1
	bV = Fn985(m, a5, bU, 1, a7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, a7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[30])) = bQ
	*(*int32)(unsafe.Add(a, _consts[29])) = bP
	if base.B2i32(a6 == 0) == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	an = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = an
	m.StepsLeft = b - 1
	ao = Fn1044(m, am)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, _consts[66]))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+152))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+156))
	if ap == bi {
		goto y
	}
	aJ = ap
z:
	bt = *(*int32)(unsafe.Add(a, uint32(i)+148))
	*(*int32)(unsafe.Add(a, uint32(bt+aJ<<2))) = e
	bu = *(*int32)(unsafe.Add(a, uint32(i)+152))
	*(*int32)(unsafe.Add(a, uint32(i)+152)) = bu + 1
	m.StepsLeft = b - 1
	Fn6647(m, i, c+12)
	a = m.M
	b = m.StepsLeft
	k = 0
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n != aR {
		goto B
	}
C:
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = 0
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = x & 128
	bx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aT = x & 15
	if aT == N {
		P = N
		Q = N
		goto d
	}
	aU = m.G1
	y = aU + 52
	by = *(*int32)(unsafe.Add(a, uint32(y)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if by != aV&1073741823 {
		U = 63
		goto e
	}
	if x&3 != 1 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aW == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aW - 1
	V = 0
D:
	if V != 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bB != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an != a2 {
		goto G
	}
H:
	if k == 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	m.StepsLeft = b - 1
	bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 34359738368
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = 25432224
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bf
	A = e + 4
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = l0 + 28
	if B != n {
		goto I
	}
	aa = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	ab = l << 2
	if ab == 0 {
		goto c
	}
	base.MemoryCopy(m, aa, B, ab)
	goto c
k:
	bg = *(*int32)(unsafe.Add(a, uint32(ac)))
	C = bg
	ae = ad << 2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	f = Fn4915(m, bh)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto K
	}
L:
	ai = 4
	aj = ae - ai
	if aj != 0 {
		C = C + ai
		ae = aj
		goto J
	}
	goto l
K:
	m.StepsLeft = b - 1
	Fn2610(m, f)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	if af != 0 {
		goto M
	}
N:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	if ag != 0 {
		goto O
	}
P:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if ah != 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	m.StepsLeft = b - 1
	Fn2133(m, af)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	m.StepsLeft = b - 1
	Fn2133(m, ag)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2133(m, ah)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	aK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aK != 0 {
		goto T
	}
U:
	k = e
	goto A
y:
	d = i + 148
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o != 4 {
		goto V
	}
	aq = 0
	m.StepsLeft = b - 1
	D = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if D == aq {
		j = aq
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ar == 0 {
		goto h
	}
	as = 4
	E = D
	q = as
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	at = 4
	au = q + at
	if uint32(au) < uint32(ar<<2+as) {
		E = E + at
		q = au
		goto W
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if av == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aw
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	if s != 0 {
		goto Y
	}
Z:
	ax = r + 4
	if uint32(ax) < uint32(aw+av<<2) {
		r = ax
		goto X
	}
h:
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	j = ay
b:
	if j == 0 {
		goto S
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)+152))
	aJ = bs
	goto z
i:
	j = aI
	goto b
f:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	aI = 1
	goto i
aa:
	F = 1
	aA = 0
	aB = 3
	aC = p << (uint(aB) % 32)
	G = p<<(uint(F)%32) | base.B2i32(uint32(aB) < uint32(F<<(uint(aA-base.I32_clz(aC-F))%32)-aC))
	m.StepsLeft = b - 1
	t = Fn1061(m, G<<2)
	a = m.M
	b = m.StepsLeft
	if t == aA {
		aI = 0
		goto i
	}
	u = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = u + o
	bn = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	*(*int32)(unsafe.Add(a, uint32(u+t))) = bn
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = H + aE<<2
	aG = u + 4
	if uint32(o+aG) < uint32(aF) {
		u = aG
		goto ab
	}
	if aE == 0 {
		goto ac
	}
	v = H
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	if w != 0 {
		goto ae
	}
af:
	aH = v + 4
	if uint32(aH) < uint32(aF) {
		v = aH
		goto ad
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	I = br
	J = t
	K = G
	goto f
ag:
	m.StepsLeft = b - 1
	az = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		I = o
		J = az
		K = 1
		goto f
	}
	j = 0
	goto b
V:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p == 0 {
		goto ag
	}
	if uint32(p) < 268435456 {
		goto aa
	}
	j = 0
	goto b
Y:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	m.StepsLeft = b - 1
	bm = m.T0[bl].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto Z
ac:
	I = H
	J = t
	K = G
	goto f
ae:
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto af
T:
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	L = bv
	aL = aK << 2
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	g = Fn4915(m, bw)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto ai
	}
aj:
	aP = 4
	aQ = aL - aP
	if aQ != 0 {
		L = L + aP
		aL = aQ
		goto ah
	}
	goto U
ai:
	m.StepsLeft = b - 1
	Fn2610(m, g)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	if aM != 0 {
		goto ak
	}
al:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	if aN != 0 {
		goto am
	}
an:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	if aO != 0 {
		goto ao
	}
ap:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2133(m, aM)
	a = m.M
	b = m.StepsLeft
	goto al
am:
	m.StepsLeft = b - 1
	Fn2133(m, aN)
	a = m.M
	b = m.StepsLeft
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2133(m, aO)
	a = m.M
	b = m.StepsLeft
	goto ap
B:
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	goto C
e:
	V = U
	goto D
d:
	R = h + 4
aq:
	bd++
	if bd&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	bz = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(R))), base.Ui32(S), base.Ui32(P)))
	if S != bz {
		goto aq
	}
	T = 0
	if base.B2i32(aT == T)|base.B2i32(aS == T) == T {
		goto ar
	}
as:
	z = 0
	if base.B2i32(bx == z)&base.B2i32(z <= S) != 0 {
		U = z
		goto e
	}
	bA = base.AtomicNotify(m, R, int32(0), int32(1))
	U = z
	goto e
g:
	if aS != 0 {
		goto at
	}
au:
	aX = aV << 1 & (x << 29) >> 31 & 2147483647
	aY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	O = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(aY))) = O
	if O == aU+124 {
		P = aX
		Q = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(O-4))) = aY
	P = aX
	Q = y
	goto d
at:
	*(*int32)(unsafe.Add(a, uint32(y)+80)) = h + 16
	goto au
ar:
	*(*int32)(unsafe.Add(a, uint32(Q)+80)) = 0
	goto as
E:
	aZ = 0
	W = aZ
	a0 = aZ
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+W)))
	bE = *(*int32)(unsafe.Add(a, _consts[66]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+324))
	m.StepsLeft = b - 1
	m.T0[bF].(func(*base.Module, int32))(m, bD)
	a = m.M
	b = m.StepsLeft
	a1 = a0 + 1
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(a1) < uint32(bG) {
		W = W + 4
		a0 = a1
		goto av
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
	goto H
t:
	a6 = 0
	goto u
w:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto x
n:
	bb = 0
	goto o
q:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto r
}
func Fn7047(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cQ, d, cR, aG, e, aH, cS, cT, aI, aJ, cU, V, aK, aL, cV, aM int32
	var W, aN, aO, j, aP, cW, B, aQ, aR, cX, aS, cY, aT, cZ, aU, C int32
	var aV, c0, aW, aX, aY, aZ, a0, k, a1, a2, l, a3, X, Y, a4, Z int32
	var a5, a6, a7, aa, a8, a9, ab, ba, bb, ac, ad, bc, bd, be, bf, c int32
	var f, ae, bg, bh, v, c1, c2, g, c3, w, bi, af, bj, D, bk, bl int32
	var bm, bn, ag, bo, bp, bq, c4, br, bs, bt, bu, bv, ah, ai, aj, bw int32
	var c5, bx, by, bz, ak, al, bA, c6, c7, bB, bC, c8, c9, E, da, n int32
	var o, bD, db, bE, F, bF, dc, am, bG, dd, bH, bI, bJ, de, an, bK int32
	var df, bL, bM, dg, dh, di, dj, dk, ao, bN, bO, x, dl, dm, h, dn int32
	var y, bP, ap, bQ, G, bR, bS, bT, bU, aq, bV, bW, bX, do, bY, bZ int32
	var b0, b1, b2, ar, as, at, b3, dp, b4, b5, b6, au, av, b7, dq, dr int32
	var b8, b9, ds, dt, H, du, p, q, ca, dv, cb, I, cc, dw, aw, cd int32
	var dx, ce, cf, cg, dy, ax, ch, dz, ci, cj, dA, dB, dC, dD, dE, dF int32
	var ck, dG, J, r, K, dH, cl, L, ay, cm, dI, cn, co, cp, cq, z int32
	var dJ, dK, dL, cr, dM, s, N, dN, cs, O, az, ct, dO, cu, cv, cw int32
	var i, dP, t, P, dQ, cx, Q, aA, cy, dR, cz, cA, cB, dS, R, u int32
	var S, dT, cC, T, aB, cD, dU, cE, cF, cG, cH, A, dV, dW, dX, dY int32
	var dZ, aC, aD, cI, cJ, cK, d0, U, d1, cL, cM, d2, aE, d3, d4, d5 int32
	var d6, cN, cO, cP, d7, aF int64
	_, _, _ = da, du, d5
	cQ = m.G0
	d = cQ - 16
	m.G0 = d
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if cR != 1 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d6 = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = d6 + 256
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aI = 32 - cT
	aJ = int32(1) << (uint(aI) % 32)
	cU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cU != 0 {
		goto q
	}
	V = 0
r:
	if uint32(aH+cS) < uint32(int32(uint32(V*3)>>2)) {
		goto c
	}
	aK = 2
	if uint32(aH) < uint32(int32(uint32(V)>>(uint(aK)%32))) {
		goto s
	}
	aL = aJ
t:
	m.StepsLeft = b - 1
	cV = Fn7026(m, e, aL)
	a = m.M
	b = m.StepsLeft
	if cV != 2 {
		goto c
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aM
	cN = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cN + 256
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if W == aM {
		goto c
	}
	aN = 32 - base.I32_wrap_i64(cN)&255
	aO = int32(1) << (uint(aN) % 32)
	if 2 <= uint32(aN) {
		goto u
	}
	C = W
	aV = aO
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c0 & -2
	aW = aV - 1
	if aW != 0 {
		C = C + 4
		aV = aW
		goto v
	}
w:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aX == 0 {
		goto c
	}
	cO = *(*int64)(unsafe.Add(a, uint32(e)))
	aY = base.I32_wrap_i64(cO) & 255
	aZ = 32 - aY
	a0 = aZ
	k = aX
	a1 = aY
	a2 = int32(1) << (uint(aZ) % 32)
	l = 0
	cP = cO
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = 2
	X = k + l<<(uint(a3)%32)
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	a4 = 0
	if base.B2i32(uint32(a3) <= uint32(Y))&base.B2i32(Y&1 == a4) == a4 {
		goto y
	}
	Z = int32(uint32(Y) >> (uint(a1) % 32))
	a5 = k + Z<<2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6&1 != 0 {
		goto z
	}
	ac = Z
	ad = a5
	bc = a6
A:
	if ac == l {
		goto j
	}
	bd = 2
	be = k + a2<<(uint(bd)%32)
	bf = 3
	c = be + l<<(uint(bf)%32)
	f = be + ac<<(uint(bf)%32)
	if uint32(bd) <= uint32(bc) {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if ao == bN {
		goto C
	}
	bO = ao & -1048576
	x = *(*int32)(unsafe.Add(a, uint32(bO)))
	if x == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(x)+273)))
	if dl != 1 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(x)+156))
	if c == dm {
		goto D
	}
	h = x + 128
	dn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dn == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bP = -2
	ap = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bQ = ap * -480352335
	if uint32(bQ) <= 1 {
		goto E
	}
	G = bQ & bP
F:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bS = int32(uint32(G) >> (uint(bR) % 32))
	bT = bS << 2
	bU = y + bT
	aq = *(*int32)(unsafe.Add(a, uint32(bU)))
	if aq == 0 {
		goto a
	}
	bV = 32 - bR
	if y != 0 {
		goto G
	}
	bW = 0
H:
	bX = y + bW<<2
	if G == aq&-2 {
		goto I
	}
J:
	bY = -1
	bZ = int32(int64(bY<<(uint(bV)%32)) ^ int64(bY))
	b0 = bZ & (bS + 1)
	b1 = y + b0<<2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b2 == 0 {
		goto a
	}
	ar = 2
	as = b2
	at = b0
	b3 = b1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == as&-2 {
		goto L
	}
M:
	b4 = (ar + at) & bZ
	b5 = y + b4<<2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if b6 != 0 {
		ar = ar + 1
		as = b6
		at = b4
		b3 = b5
		goto K
	}
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	p = *(*int32)(unsafe.Add(a, uint32(bO)))
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	q = p + 128
	ca = d + 4
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if dv != 1 {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	I = *(*int32)(unsafe.Add(a, uint32(p)+256))
	cc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if cc != 0 {
		goto N
	}
O:
	cg = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if cg != 0 {
		goto P
	}
Q:
	dA = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if dA != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(dD) < uint32(dE) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, p, 20)
	a = m.M
	b = m.StepsLeft
d:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dF
	dG = m.G0
	J = dG - 16
	m.G0 = J
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ck
	if r != 0 {
		goto T
	}
U:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if cq == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(cq&-1048576)))
	if z == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = c
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if dJ != 1 {
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(z)+156))
	if c == dK {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1413(m, z+128, J+12)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = J + 16
j:
	dX = *(*int32)(unsafe.Add(a, uint32(X)))
	dY = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(X))) = dY
	*(*int32)(unsafe.Add(a, uint32(ad))) = dX | 1
	d7 = *(*int64)(unsafe.Add(a, uint32(e)))
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = dZ
	aD = l
	aF = d7
W:
	if aC == 0 {
		goto c
	}
	cI = base.I32_wrap_i64(aF) & 255
	cJ = 32 - cI
	cK = int32(1) << (uint(cJ) % 32)
	if uint32(aD) < uint32(cK) {
		a0 = cJ
		k = aC
		a1 = cI
		a2 = cK
		l = aD
		cP = aF
		goto x
	}
c:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if d0 != 1 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	cL = d1 << 2
	if 12 <= uint32(cL) {
		goto X
	}
	aE = 4
Y:
	d3 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if d3 == 0 {
		goto h
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if int32(uint32(aE)>>(uint(32-d4)%32)) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	d5 = Fn7026(m, U, aE)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = d + 16
	m.StepsLeft = b
	return
q:
	V = aJ
	goto r
s:
	aL = aK << (uint(aI) % 32)
	goto t
u:
	j = W
	aP = aO & -4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	B = -2
	*(*int32)(unsafe.Add(a, uint32(j))) = cW & B
	aQ = 4
	aR = j + aQ
	cX = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cX & B
	aS = j + 8
	cY = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cY & B
	aT = j + 12
	cZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cZ & B
	aU = aP - aQ
	if aU != 0 {
		j = j + 16
		aP = aU
		goto Z
	}
	goto w
y:
	aC = k
	aD = l + 1
	aF = cP
	goto W
z:
	a7 = -1
	aa = 1
	a8 = Z
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = 1
	ab = (aa + a8) & int32(int64(a7<<(uint(a0)%32))^int64(a7))
	ba = k + ab<<2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bb&a9 != 0 {
		aa = aa + a9
		a8 = ab
		goto aa
	}
	ac = ab
	ad = ba
	bc = bb
	goto A
i:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dL
	m.StepsLeft = b - 1
	Fn2523(m, c, f)
	a = m.M
	b = m.StepsLeft
	dM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cr
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dM
	if s != 0 {
		goto ab
	}
ac:
	i = d + 4
	m.StepsLeft = b - 1
	Fn2523(m, f, i)
	a = m.M
	b = m.StepsLeft
	dP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dP
	if t != 0 {
		goto ad
	}
ae:
	dS = m.G0
	R = dS - 16
	m.G0 = R
	u = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	if u != 0 {
		goto af
	}
ag:
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	if cH == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(cH&-1048576)))
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = i
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(A)+273)))
	if dV != 1 {
		goto f
	}
	dW = *(*int32)(unsafe.Add(a, uint32(A)+156))
	if i == dW {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1413(m, A+128, R+12)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = R + 16
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto i
B:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if ae == bg {
		goto ai
	}
	bh = ae & -1048576
	v = *(*int32)(unsafe.Add(a, uint32(bh)))
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+273)))
	if c1 != 1 {
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(v)+156))
	if c == c2 {
		goto aj
	}
	g = v + 128
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c3 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bi = -2
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bj = af * -480352335
	if uint32(bj) <= 1 {
		goto ak
	}
	D = bj & bi
al:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bl = int32(uint32(D) >> (uint(bk) % 32))
	bm = bl << 2
	bn = w + bm
	ag = *(*int32)(unsafe.Add(a, uint32(bn)))
	if ag == 0 {
		goto b
	}
	bo = 32 - bk
	if w != 0 {
		goto am
	}
	bp = 0
an:
	bq = w + bp<<2
	if D == ag&-2 {
		goto ao
	}
ap:
	br = -1
	bs = int32(int64(br<<(uint(bo)%32)) ^ int64(br))
	bt = bs & (bl + 1)
	bu = w + bt<<2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv == 0 {
		goto b
	}
	ah = 2
	ai = bv
	aj = bt
	bw = bu
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == ai&-2 {
		goto ar
	}
as:
	bx = (ah + aj) & bs
	by = w + bx<<2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if bz != 0 {
		ah = ah + 1
		ai = bz
		aj = bx
		bw = by
		goto aq
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
	n = *(*int32)(unsafe.Add(a, uint32(bh)))
	if n == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 4
	o = n + 128
	bD = d + 12
	db = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if db != 1 {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	F = *(*int32)(unsafe.Add(a, uint32(n)+256))
	bF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bF != 0 {
		goto at
	}
au:
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+84))
	if bJ != 0 {
		goto av
	}
aw:
	dg = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if dg != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if uint32(dj) < uint32(dk) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, n, 20)
	a = m.M
	b = m.StepsLeft
g:
	goto i
aj:
	*(*int32)(unsafe.Add(a, uint32(v)+156)) = 0
	goto b
ak:
	D = bi
	goto al
am:
	bp = int32(1) << (uint(bo) % 32)
	goto an
k:
	if uint32(ak) < 2 {
		goto b
	}
	if ak&1 != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
aA:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bB = 1
	bC = c7 - bB
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bC
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c9 != 0 {
		goto aB
	}
	E = 0
aC:
	if base.B2i32(uint32(E) < 5)|base.B2i32(uint32(int32(uint32(E)>>2)) < uint32(bC)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	da = Fn1135(m, g, int32(uint32(E)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
ao:
	c4 = *(*int32)(unsafe.Add(a, uint32(bm+bq)))
	if c4 == af {
		ak = ag
		al = bn
		goto k
	}
	goto ap
ar:
	c5 = *(*int32)(unsafe.Add(a, uint32(bq+aj<<2)))
	if c5 == af {
		ak = ai
		al = bw
		goto k
	}
	goto as
az:
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = bA
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c6 + bA
	goto aA
aB:
	E = bB << (uint(32-c8) % 32)
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	dc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	am = dc
	bG = bF << 2
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(bE-dd) <= 1048575 {
		goto g
	}
	bH = 4
	bI = bG - bH
	if bI != 0 {
		am = am + bH
		bG = bI
		goto aE
	}
	goto au
av:
	de = *(*int32)(unsafe.Add(a, uint32(F)+80))
	an = de
	bK = bJ << 2
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(bE-df) <= 1048575 {
		goto g
	}
	bL = 4
	bM = bK - bL
	if bM != 0 {
		an = an + bL
		bK = bM
		goto aF
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	dh = Fn1535(m, o, n+156)
	a = m.M
	b = m.StepsLeft
	if dh == 0 {
		goto aD
	}
	goto ay
D:
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = 0
	goto a
E:
	G = bP
	goto F
G:
	bW = int32(1) << (uint(bV) % 32)
	goto H
l:
	if uint32(au) < 2 {
		goto a
	}
	if au&1 != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
aH:
	dr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b8 = 1
	b9 = dr - b8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b9
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	dt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dt != 0 {
		goto aI
	}
	H = 0
aJ:
	if base.B2i32(uint32(H) < 5)|base.B2i32(uint32(int32(uint32(H)>>2)) < uint32(b9)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	du = Fn1135(m, h, int32(uint32(H)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
I:
	do = *(*int32)(unsafe.Add(a, uint32(bT+bX)))
	if do == ap {
		au = aq
		av = bU
		goto l
	}
	goto J
L:
	dp = *(*int32)(unsafe.Add(a, uint32(bX+at<<2)))
	if dp == ap {
		au = as
		av = b3
		goto l
	}
	goto M
aG:
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(av))) = b7
	dq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dq + b7
	goto aH
aI:
	H = b8 << (uint(32-ds) % 32)
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	dw = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aw = dw
	cd = cc << 2
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(cb-dx) <= 1048575 {
		goto d
	}
	ce = 4
	cf = cd - ce
	if cf != 0 {
		aw = aw + ce
		cd = cf
		goto aL
	}
	goto O
P:
	dy = *(*int32)(unsafe.Add(a, uint32(I)+80))
	ax = dy
	ch = cg << 2
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(cb-dz) <= 1048575 {
		goto d
	}
	ci = 4
	cj = ch - ci
	if cj != 0 {
		ax = ax + ci
		ch = cj
		goto aM
	}
	goto Q
R:
	m.StepsLeft = b - 1
	dB = Fn1535(m, q, p+156)
	a = m.M
	b = m.StepsLeft
	if dB == 0 {
		goto aK
	}
	goto S
T:
	K = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if K != 0 {
		goto aN
	}
aO:
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	if cp != 0 {
		goto aP
	}
aQ:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto U
aN:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	cl = int32(1) << (uint(32-dH) % 32)
	L = cl<<2 + K + 16
	ay = K
	cm = cl
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(dI) < 2 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(L-12)))
	if L == cn {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, cn)
	a = m.M
	b = m.StepsLeft
m:
	co = cm - 1
	if co != 0 {
		L = L + 32
		ay = ay + 4
		cm = co
		goto aR
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn1062(m, cp)
	a = m.M
	b = m.StepsLeft
	goto aQ
V:
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = 0
	goto e
ab:
	N = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if N != 0 {
		goto aS
	}
aT:
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	if cw != 0 {
		goto aU
	}
aV:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto ac
aS:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	cs = int32(1) << (uint(32-dN) % 32)
	O = cs<<2 + N + 16
	az = N
	ct = cs
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(dO) < 2 {
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, uint32(O-12)))
	if O == cu {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, cu)
	a = m.M
	b = m.StepsLeft
n:
	cv = ct - 1
	if cv != 0 {
		O = O + 32
		az = az + 4
		ct = cv
		goto aW
	}
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn1062(m, cw)
	a = m.M
	b = m.StepsLeft
	goto aV
ad:
	P = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if P != 0 {
		goto aX
	}
aY:
	cB = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	if cB != 0 {
		goto aZ
	}
a0:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto ae
aX:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	cx = int32(1) << (uint(32-dQ) % 32)
	Q = cx<<2 + P + 16
	aA = P
	cy = cx
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(dR) < 2 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Q-12)))
	if Q == cz {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, cz)
	a = m.M
	b = m.StepsLeft
o:
	cA = cy - 1
	if cA != 0 {
		Q = Q + 32
		aA = aA + 4
		cy = cA
		goto a1
	}
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn1062(m, cB)
	a = m.M
	b = m.StepsLeft
	goto a0
af:
	S = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if S != 0 {
		goto a2
	}
a3:
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	if cG != 0 {
		goto a4
	}
a5:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto ag
a2:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	cC = int32(1) << (uint(32-dT) % 32)
	T = cC<<2 + S + 16
	aB = S
	cD = cC
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(dU) < 2 {
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, uint32(T-12)))
	if T == cE {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, cE)
	a = m.M
	b = m.StepsLeft
p:
	cF = cD - 1
	if cF != 0 {
		T = T + 32
		aB = aB + 4
		cD = cF
		goto a6
	}
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn1062(m, cG)
	a = m.M
	b = m.StepsLeft
	goto a5
ah:
	*(*int32)(unsafe.Add(a, uint32(A)+156)) = 0
	goto f
X:
	cM = 1
	d2 = base.I32_div_u_s(cL|2, int32(3))
	aE = cM << (uint(0-base.I32_clz(d2-cM)) % 32)
	goto Y
}
func Fn7074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aZ, a0, i, d, c, e, a1, y, cv, a2, a3, z, A, B, a4, a5 int32
	var a6, C, a7, D, j, a8, E, cw, a9, ba, F, G, H, bb, bc, bd int32
	var I, be, J, k, bf, K, cx, bg, bh, L, N, O, bi, bj, bk, P int32
	var bl, Q, l, bm, R, cy, bn, bo, S, T, U, bp, bq, br, V, bs int32
	var W, n, bt, X, cz, bu, bv, Y, Z, aa, bw, bx, by, ab, bz, ac int32
	var o, bA, ad, cA, bB, bC, ae, af, ag, bD, bE, bF, ah, bG, ai, p int32
	var bH, aj, cB, bI, bJ, ak, al, am, bK, bL, bM, an, bN, ao, q, bO int32
	var ap, cC, bP, bQ, aq, ar, as, bR, bS, bT, at, bU, au, r, bV, av int32
	var cD, bW, bX, aw, ax, ay, bY, bZ, b0, az, b1, aA, s, b2, aB, cE int32
	var b3, b4, aC, aD, aE, b5, b6, b7, aF, b8, aG, t, b9, aH, cF, ca int32
	var cb, aI, aJ, aK, cc, cd, ce, aL, cf, aM, u, cg, aN, cG, ch, ci int32
	var aO, aP, aQ, cj, ck, cl, aR, cm, aS, v, cn, aT, cH, co, cp, cq int32
	var aU, aV, aW, cr, cs, ct, aX, cu, aY, f, cI, w, cJ, g, h, x int32
	aZ = 0
	if l2 != 0 {
		goto q
	}
	switch l1 - 2 {
	case 0:
		goto r
	case 1:
		x = aZ
		goto c
	default:
	}
	*(*int32)(unsafe.Add(b, _consts[13])) = 8596511
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a0 = 3
	m.StepsLeft = a
	return base.B2i32(l1 == a0) & base.B2i32(l2 == a0)
c:
	m.StepsLeft = a
	return x
a:
	if l3 != 0 {
		goto s
	}
t:
	if l4 == 0 {
		x = 1
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = h
	m.StepsLeft = a
	return 1
b:
	cI = m.G0
	w = cI - 16
	m.G0 = w
	*(*int32)(unsafe.Add(b, uint32(w)+4)) = 15
	*(*int32)(unsafe.Add(b, uint32(w))) = f
	m.StepsLeft = a - 1
	cJ = Fn10873(m, 8584077, w)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[13])) = cJ
	base.Wasm_trap_unreachable()
	for {
	}
r:
	i = *(*int32)(unsafe.Add(b, _consts[67]))
	if 14 < uint32(i) {
		f = i
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, _consts[68]))
	a1 = e + i*20
	y = *(*int32)(unsafe.Add(b, uint32(a1)+4))
	if y == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	cv = Fn1018(m, y)
	b = m.M
	a = m.StepsLeft
	a2 = y
	a3 = cv
v:
	if a3 == c {
		goto w
	}
x:
	j = *(*int32)(unsafe.Add(b, _consts[69]))
	if 14 < uint32(j) {
		f = j
		goto b
	}
	a8 = e + j*20
	E = *(*int32)(unsafe.Add(b, uint32(a8)+4))
	if E == 0 {
		goto y
	}
	m.StepsLeft = a - 1
	cw = Fn1018(m, E)
	b = m.M
	a = m.StepsLeft
	a9 = E
	ba = cw
z:
	if ba == c {
		goto A
	}
B:
	k = *(*int32)(unsafe.Add(b, _consts[70]))
	if 14 < uint32(k) {
		f = k
		goto b
	}
	bf = e + k*20
	K = *(*int32)(unsafe.Add(b, uint32(bf)+4))
	if K == 0 {
		goto C
	}
	m.StepsLeft = a - 1
	cx = Fn1018(m, K)
	b = m.M
	a = m.StepsLeft
	bg = K
	bh = cx
D:
	if bh == c {
		goto E
	}
F:
	l = *(*int32)(unsafe.Add(b, _consts[71]))
	if 14 < uint32(l) {
		f = l
		goto b
	}
	bm = e + l*20
	R = *(*int32)(unsafe.Add(b, uint32(bm)+4))
	if R == 0 {
		goto G
	}
	m.StepsLeft = a - 1
	cy = Fn1018(m, R)
	b = m.M
	a = m.StepsLeft
	bn = R
	bo = cy
H:
	if bo == c {
		goto I
	}
J:
	n = *(*int32)(unsafe.Add(b, _consts[72]))
	if 14 < uint32(n) {
		f = n
		goto b
	}
	bt = e + n*20
	X = *(*int32)(unsafe.Add(b, uint32(bt)+4))
	if X == 0 {
		goto K
	}
	m.StepsLeft = a - 1
	cz = Fn1018(m, X)
	b = m.M
	a = m.StepsLeft
	bu = X
	bv = cz
L:
	if bv == c {
		goto M
	}
N:
	o = *(*int32)(unsafe.Add(b, _consts[73]))
	if 14 < uint32(o) {
		f = o
		goto b
	}
	bA = e + o*20
	ad = *(*int32)(unsafe.Add(b, uint32(bA)+4))
	if ad == 0 {
		goto O
	}
	m.StepsLeft = a - 1
	cA = Fn1018(m, ad)
	b = m.M
	a = m.StepsLeft
	bB = ad
	bC = cA
P:
	if bC == c {
		goto Q
	}
R:
	p = *(*int32)(unsafe.Add(b, _consts[74]))
	if 14 < uint32(p) {
		f = p
		goto b
	}
	bH = e + p*20
	aj = *(*int32)(unsafe.Add(b, uint32(bH)+4))
	if aj == 0 {
		goto S
	}
	m.StepsLeft = a - 1
	cB = Fn1018(m, aj)
	b = m.M
	a = m.StepsLeft
	bI = aj
	bJ = cB
T:
	if bJ == c {
		goto U
	}
V:
	q = *(*int32)(unsafe.Add(b, _consts[75]))
	if 14 < uint32(q) {
		f = q
		goto b
	}
	bO = e + q*20
	ap = *(*int32)(unsafe.Add(b, uint32(bO)+4))
	if ap == 0 {
		goto W
	}
	m.StepsLeft = a - 1
	cC = Fn1018(m, ap)
	b = m.M
	a = m.StepsLeft
	bP = ap
	bQ = cC
X:
	if bQ == c {
		goto Y
	}
Z:
	r = *(*int32)(unsafe.Add(b, _consts[76]))
	if 14 < uint32(r) {
		f = r
		goto b
	}
	bV = e + r*20
	av = *(*int32)(unsafe.Add(b, uint32(bV)+4))
	if av == 0 {
		goto aa
	}
	m.StepsLeft = a - 1
	cD = Fn1018(m, av)
	b = m.M
	a = m.StepsLeft
	bW = av
	bX = cD
ab:
	if bX == c {
		goto ac
	}
ad:
	s = *(*int32)(unsafe.Add(b, _consts[77]))
	if 14 < uint32(s) {
		f = s
		goto b
	}
	b2 = e + s*20
	aB = *(*int32)(unsafe.Add(b, uint32(b2)+4))
	if aB == 0 {
		goto ae
	}
	m.StepsLeft = a - 1
	cE = Fn1018(m, aB)
	b = m.M
	a = m.StepsLeft
	b3 = aB
	b4 = cE
af:
	if b4 == c {
		goto ag
	}
ah:
	t = *(*int32)(unsafe.Add(b, _consts[78]))
	if 14 < uint32(t) {
		f = t
		goto b
	}
	b9 = e + t*20
	aH = *(*int32)(unsafe.Add(b, uint32(b9)+4))
	if aH == 0 {
		goto ai
	}
	m.StepsLeft = a - 1
	cF = Fn1018(m, aH)
	b = m.M
	a = m.StepsLeft
	ca = aH
	cb = cF
aj:
	if cb == c {
		goto ak
	}
al:
	u = *(*int32)(unsafe.Add(b, _consts[79]))
	if 14 < uint32(u) {
		f = u
		goto b
	}
	cg = e + u*20
	aN = *(*int32)(unsafe.Add(b, uint32(cg)+4))
	if aN == 0 {
		goto am
	}
	m.StepsLeft = a - 1
	cG = Fn1018(m, aN)
	b = m.M
	a = m.StepsLeft
	ch = aN
	ci = cG
an:
	if ci == c {
		goto ao
	}
ap:
	v = *(*int32)(unsafe.Add(b, _consts[80]))
	if 14 < uint32(v) {
		f = v
		goto b
	}
	cn = e + v*20
	aT = *(*int32)(unsafe.Add(b, uint32(cn)+4))
	if aT == 0 {
		goto aq
	}
	m.StepsLeft = a - 1
	cH = Fn1018(m, aT)
	b = m.M
	a = m.StepsLeft
	co = aT
	cp = cH
ar:
	cq = 0
	if cp != c {
		x = cq
		goto c
	}
	aU = 0
	if c == aU {
		aY = aU
		goto d
	}
	aV = d
	aW = co
	cr = c
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(aV))))
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(aW))))
	if cs == ct {
		goto at
	}
	aY = cs - ct
d:
	if aY == 0 {
		g = cn
		h = v
		goto a
	}
	x = cq
	goto c
u:
	a2 = 1
	a3 = aZ
	goto v
w:
	z = 0
	if c == z {
		D = z
		goto e
	}
	A = d
	B = a2
	a4 = c
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if a5 == a6 {
		goto av
	}
	D = a5 - a6
e:
	if D == 0 {
		g = a1
		h = i
		goto a
	}
	goto x
av:
	C = 1
	a7 = a4 - C
	if a7 != 0 {
		A = A + C
		B = B + C
		a4 = a7
		goto au
	}
	D = z
	goto e
y:
	a9 = 1
	ba = 0
	goto z
A:
	F = 0
	if c == F {
		J = F
		goto f
	}
	G = d
	H = a9
	bb = c
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if bc == bd {
		goto ax
	}
	J = bc - bd
f:
	if J == 0 {
		g = a8
		h = j
		goto a
	}
	goto B
ax:
	I = 1
	be = bb - I
	if be != 0 {
		G = G + I
		H = H + I
		bb = be
		goto aw
	}
	J = F
	goto f
C:
	bg = 1
	bh = 0
	goto D
E:
	L = 0
	if c == L {
		Q = L
		goto g
	}
	N = d
	O = bg
	bi = c
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bj == bk {
		goto az
	}
	Q = bj - bk
g:
	if Q == 0 {
		g = bf
		h = k
		goto a
	}
	goto F
az:
	P = 1
	bl = bi - P
	if bl != 0 {
		N = N + P
		O = O + P
		bi = bl
		goto ay
	}
	Q = L
	goto g
G:
	bn = 1
	bo = 0
	goto H
I:
	S = 0
	if c == S {
		W = S
		goto h
	}
	T = d
	U = bn
	bp = c
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	br = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if bq == br {
		goto aB
	}
	W = bq - br
h:
	if W == 0 {
		g = bm
		h = l
		goto a
	}
	goto J
aB:
	V = 1
	bs = bp - V
	if bs != 0 {
		T = T + V
		U = U + V
		bp = bs
		goto aA
	}
	W = S
	goto h
K:
	bu = 1
	bv = 0
	goto L
M:
	Y = 0
	if c == Y {
		ac = Y
		goto i
	}
	Z = d
	aa = bu
	bw = c
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	by = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if bx == by {
		goto aD
	}
	ac = bx - by
i:
	if ac == 0 {
		g = bt
		h = n
		goto a
	}
	goto N
aD:
	ab = 1
	bz = bw - ab
	if bz != 0 {
		Z = Z + ab
		aa = aa + ab
		bw = bz
		goto aC
	}
	ac = Y
	goto i
O:
	bB = 1
	bC = 0
	goto P
Q:
	ae = 0
	if c == ae {
		ai = ae
		goto j
	}
	af = d
	ag = bB
	bD = c
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if bE == bF {
		goto aF
	}
	ai = bE - bF
j:
	if ai == 0 {
		g = bA
		h = o
		goto a
	}
	goto R
aF:
	ah = 1
	bG = bD - ah
	if bG != 0 {
		af = af + ah
		ag = ag + ah
		bD = bG
		goto aE
	}
	ai = ae
	goto j
S:
	bI = 1
	bJ = 0
	goto T
U:
	ak = 0
	if c == ak {
		ao = ak
		goto k
	}
	al = d
	am = bI
	bK = c
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if bL == bM {
		goto aH
	}
	ao = bL - bM
k:
	if ao == 0 {
		g = bH
		h = p
		goto a
	}
	goto V
aH:
	an = 1
	bN = bK - an
	if bN != 0 {
		al = al + an
		am = am + an
		bK = bN
		goto aG
	}
	ao = ak
	goto k
W:
	bP = 1
	bQ = 0
	goto X
Y:
	aq = 0
	if c == aq {
		au = aq
		goto l
	}
	ar = d
	as = bP
	bR = c
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if bS == bT {
		goto aJ
	}
	au = bS - bT
l:
	if au == 0 {
		g = bO
		h = q
		goto a
	}
	goto Z
aJ:
	at = 1
	bU = bR - at
	if bU != 0 {
		ar = ar + at
		as = as + at
		bR = bU
		goto aI
	}
	au = aq
	goto l
aa:
	bW = 1
	bX = 0
	goto ab
ac:
	aw = 0
	if c == aw {
		aA = aw
		goto m
	}
	ax = d
	ay = bW
	bY = c
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	if bZ == b0 {
		goto aL
	}
	aA = bZ - b0
m:
	if aA == 0 {
		g = bV
		h = r
		goto a
	}
	goto ad
aL:
	az = 1
	b1 = bY - az
	if b1 != 0 {
		ax = ax + az
		ay = ay + az
		bY = b1
		goto aK
	}
	aA = aw
	goto m
ae:
	b3 = 1
	b4 = 0
	goto af
ag:
	aC = 0
	if c == aC {
		aG = aC
		goto n
	}
	aD = d
	aE = b3
	b5 = c
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if b6 == b7 {
		goto aN
	}
	aG = b6 - b7
n:
	if aG == 0 {
		g = b2
		h = s
		goto a
	}
	goto ah
aN:
	aF = 1
	b8 = b5 - aF
	if b8 != 0 {
		aD = aD + aF
		aE = aE + aF
		b5 = b8
		goto aM
	}
	aG = aC
	goto n
ai:
	ca = 1
	cb = 0
	goto aj
ak:
	aI = 0
	if c == aI {
		aM = aI
		goto o
	}
	aJ = d
	aK = ca
	cc = c
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if cd == ce {
		goto aP
	}
	aM = cd - ce
o:
	if aM == 0 {
		g = b9
		h = t
		goto a
	}
	goto al
aP:
	aL = 1
	cf = cc - aL
	if cf != 0 {
		aJ = aJ + aL
		aK = aK + aL
		cc = cf
		goto aO
	}
	aM = aI
	goto o
am:
	ch = 1
	ci = 0
	goto an
ao:
	aO = 0
	if c == aO {
		aS = aO
		goto p
	}
	aP = d
	aQ = ch
	cj = c
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	if ck == cl {
		goto aR
	}
	aS = ck - cl
p:
	if aS == 0 {
		g = cg
		h = u
		goto a
	}
	goto ap
aR:
	aR = 1
	cm = cj - aR
	if cm != 0 {
		aP = aP + aR
		aQ = aQ + aR
		cj = cm
		goto aQ
	}
	aS = aO
	goto p
aq:
	co = 1
	cp = 0
	goto ar
at:
	aX = 1
	cu = cr - aX
	if cu != 0 {
		aV = aV + aX
		aW = aW + aX
		cr = cu
		goto as
	}
	aY = aU
	goto d
s:
	*(*int32)(unsafe.Add(b, uint32(l3))) = g
	goto t
}
func Fn7097(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cI, b, aS, aT, o, cJ, h, d, aU, R, cK, aV, S, aW, cL, cM int32
	var e, cN, cO, aX, T, cP, cQ, cR, aY, cS, cT, U, cU, aZ, a0, a1 int32
	var a2, cV, cW, V, cX, a3, a4, a5, a6, cY, cZ, W, c0, a7, a8, a9 int32
	var X, c1, ba, bb, bc, bd, c2, c3, A, c4, be, bf, bg, c5, bh, bi int32
	var bj, bk, c6, c7, Y, c8, bl, bm, bn, B, c9, bo, bp, bq, da, br int32
	var bs, bt, bu, db, dc, u, dd, bv, bw, bx, de, by, bz, bA, df, bB int32
	var bC, bD, bE, dg, dh, f, C, di, dj, dk, dl, n, dm, dn, bF, bG int32
	var Z, aa, D, bH, bI, bJ, ab, bK, E, do, bL, dp, dq, dr, v, ds int32
	var dt, ac, p, du, i, bM, bN, ad, ae, bO, bP, af, ag, ah, ai, aj int32
	var F, bQ, bR, ak, al, bS, w, dv, bT, dw, dx, q, bU, bV, am, an int32
	var ao, ap, bW, aq, bX, x, dy, bY, dz, dA, ar, dB, as, dC, r, bZ int32
	var b0, at, au, av, aw, b1, ax, b2, y, dD, b3, dE, dF, dG, ay, dH int32
	var t, j, b4, b5, az, aA, b6, b7, aB, aC, aD, aE, aF, G, b8, b9 int32
	var aG, aH, ca, z, dI, cb, dJ, dK, aI, dL, s, cc, aJ, aK, H, cd int32
	var ce, cf, aL, cg, I, dM, ch, dN, dO, dP, ci, aM, cj, J, aN, aO int32
	var aP, k, l, ck, aQ, K, dQ, dR, dS, cl, dT, cm, L, cn, co, cp int32
	var cq, dU, cr, cs, ct, dV, cu, N, cv, cw, dW, cx, cy, dX, cz, dY int32
	var aR, cA, O, dZ, cB, cC, cD, cE, cF, g, cG, cH, d0, P, d1, d2 int32
	var Q, d3 int32
	cI = m.G0
	b = cI - 32
	m.G0 = b
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if aS != 0 {
		goto q
	}
r:
	m.G0 = b + 32
	m.StepsLeft = c
	return
s:
	d2 = m.G0
	Q = d2 - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(Q))) = O
	m.StepsLeft = c - 1
	d3 = Fn10873(m, 8584077, Q)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = d3
	base.Wasm_trap_unreachable()
	for {
	}
t:
	d0 = m.G0
	P = d0 - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(P))) = S
	m.StepsLeft = c - 1
	d1 = Fn10873(m, 8584077, P)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = d1
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	o = aT
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if cJ != 0 {
		goto i
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	d = b + 16
	aU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	cK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if uint32(aV) <= uint32(aU) {
		goto v
	}
	e = 0
w:
	if uint32(e) <= 999999 {
		goto x
	}
	if uint32(e) <= 99999999 {
		goto y
	}
	Y = base.I32_div_u_s(e, int32(100000000))
	if uint32(e) <= 999999999 {
		goto z
	}
	u = 1
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<(uint(u)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(dd)
	bv = e - Y*100000000
	bw = 1000000
	bx = base.I32_div_u_s(bv, bw)
	de = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<(uint(u)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(de)
	by = bv - bx*bw
	bz = 10000
	bA = base.I32_div_u_s(by, bz)
	df = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<(uint(u)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(df)
	bB = by - bA*bz
	bC = 65535
	bD = 100
	bE = base.I32_div_u_s(bB&bC, bD)
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<(uint(u)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(dg)
	dh = int32(*(*uint16)(unsafe.Add(a, uint32((bB-bE*bD)&bC<<(uint(u)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(dh)
	f = b + 26
a:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	di = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	dj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+148))
	n = b + 4
	m.StepsLeft = c - 1
	dm = Fn7340(m, di, C, dj, dl, n)
	a = m.M
	c = m.StepsLeft
	if dm == C {
		g = h
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(dn) < uint32(bF+2) {
		goto A
	}
	bL = bF
B:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dq = 10272
	*(*uint16)(unsafe.Add(a, uint32(bL+dp))) = uint16(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = dr + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if ac != 0 {
		goto C
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dx == v {
		goto D
	}
	bY = v
E:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dA = 63
	*(*uint8)(unsafe.Add(a, uint32(bY+dz))) = uint8(dA)
	ar = 1
j:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = dB + ar
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	dC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dC == as {
		goto F
	}
	b3 = as
G:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dF = 58
	*(*uint8)(unsafe.Add(a, uint32(b3+dE))) = uint8(dF)
	dG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = dG + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	dH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = f - (b + 16)
	if uint32(dH) < uint32(ay+t) {
		goto H
	}
	cb = ay
I:
	if t != 0 {
		goto J
	}
K:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aI = dK + t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	dL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(dL) < uint32(aI+2) {
		goto L
	}
	ch = aI
M:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dO = 41
	*(*uint16)(unsafe.Add(a, uint32(ch+dN))) = uint16(dO)
	dP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ci = dP + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ci
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aM != 1 {
		goto N
	}
	J = ci
O:
	m.StepsLeft = c - 1
	aN = Fn1061(m, J)
	a = m.M
	c = m.StepsLeft
	if aN == 0 {
		g = h
		goto b
	}
	if J != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	aO = aN
R:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if uint32(l) <= uint32(aP) {
		goto S
	}
	aR = l
	cA = k
	O = aP
T:
	if uint32(aR) <= uint32(O) {
		goto s
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(cA)+24))
	cB = dZ + O<<2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aO
	cD = 1
	if cC == 0 {
		g = cD
		goto b
	}
	cE = cC
	cF = cD
U:
	m.StepsLeft = c - 1
	Fn1062(m, cE)
	a = m.M
	c = m.StepsLeft
	g = cF
b:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cG != 1 {
		goto V
	}
W:
	if g != 0 {
		goto i
	}
X:
	goto r
i:
	cH = o + 28
	if cH != aT+aS*28 {
		o = cH
		goto u
	}
	goto X
v:
	S = aU - aV
	aW = *(*int32)(unsafe.Add(a, uint32(R)+100))
	if uint32(aW) <= uint32(S) {
		goto t
	}
	cL = *(*int32)(unsafe.Add(a, uint32(R)+96))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+S<<3)))
	e = cM
	goto w
x:
	if uint32(e) <= 9999 {
		goto Y
	}
	U = base.I32_div_u_s(e, int32(10000))
	if uint32(e) <= 99999 {
		goto Z
	}
	V = 1
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(U<<(uint(V)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cX)
	a3 = e - U*10000
	a4 = 65535
	a5 = 100
	a6 = base.I32_div_u_s(a3&a4, a5)
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<(uint(V)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cY)
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32((a3-a6*a5)&a4<<(uint(V)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cZ)
	f = b + 22
	goto a
Y:
	if uint32(e) <= 99 {
		goto aa
	}
	aX = e & 65535
	T = base.I32_div_u_s(aX, int32(100))
	if uint32(e) <= 999 {
		goto ab
	}
	aY = 1
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(aY)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cS)
	cT = int32(*(*uint16)(unsafe.Add(a, uint32((e-T*100)&65535<<(uint(aY)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cT)
	f = b + 20
	goto a
aa:
	if !(uint32(e) <= 9) {
		cO = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cO)
		f = b + 18
		goto a
	}
	cN = e | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cN)
	f = b + 17
	goto a
ab:
	cP = T | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cP)
	cQ = base.I32_rem_u_s(aX, int32(100))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(cQ<<1)+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(cR)
	f = b + 19
	goto a
Z:
	cU = U | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cU)
	aZ = base.I32_rem_u_s(e, int32(10000))
	a0 = 100
	a1 = base.I32_div_u_s(aZ, a0)
	a2 = 1
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<(uint(a2)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(cV)
	cW = int32(*(*uint16)(unsafe.Add(a, uint32((aZ-a1*a0)&65535<<(uint(a2)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(cW)
	f = b + 21
	goto a
y:
	W = base.I32_div_u_s(e, int32(1000000))
	if !(uint32(e) <= 9999999) {
		A = 1
		c4 = int32(*(*uint16)(unsafe.Add(a, uint32(W<<(uint(A)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(c4)
		be = e - W*1000000
		bf = 10000
		bg = base.I32_div_u_s(be, bf)
		c5 = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<(uint(A)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(c5)
		bh = be - bg*bf
		bi = 65535
		bj = 100
		bk = base.I32_div_u_s(bh&bi, bj)
		c6 = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<(uint(A)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(c6)
		c7 = int32(*(*uint16)(unsafe.Add(a, uint32((bh-bk*bj)&bi<<(uint(A)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(c7)
		f = b + 24
		goto a
	}
	c0 = W + 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c0)
	a7 = base.I32_rem_u_s(e, int32(1000000))
	a8 = 10000
	a9 = base.I32_div_u_s(a7, a8)
	X = 1
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<(uint(X)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(c1)
	ba = a7 - a9*a8
	bb = 65535
	bc = 100
	bd = base.I32_div_u_s(ba&bb, bc)
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<(uint(X)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(c2)
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32((ba-bd*bc)&bb<<(uint(X)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(c3)
	f = b + 23
	goto a
z:
	c8 = Y | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c8)
	bl = base.I32_rem_u_s(e, int32(100000000))
	bm = 1000000
	bn = base.I32_div_u_s(bl, bm)
	B = 1
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<(uint(B)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(c9)
	bo = bl - bn*bm
	bp = 10000
	bq = base.I32_div_u_s(bo, bp)
	da = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<(uint(B)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(da)
	br = bo - bq*bp
	bs = 65535
	bt = 100
	bu = base.I32_div_u_s(br&bs, bt)
	db = int32(*(*uint16)(unsafe.Add(a, uint32(bu<<(uint(B)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(db)
	dc = int32(*(*uint16)(unsafe.Add(a, uint32((br-bu*bt)&bs<<(uint(B)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+7)) = uint16(dc)
	f = b + 25
	goto a
A:
	bG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Z = bG + 2
	if base.B2i32(uint32(Z) < uint32(bG))|base.B2i32(1073741823 < uint32(Z)) != 0 {
		bJ = 0
		goto k
	}
	aa = 1
	D = aa << (uint(0-base.I32_clz(Z-aa)) % 32)
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if bH != aa {
		goto ac
	}
	m.StepsLeft = c - 1
	ab = Fn1061(m, D)
	a = m.M
	c = m.StepsLeft
	if ab == 0 {
		goto ad
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bK != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	E = 1
g:
	if E == 0 {
		g = h
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bL = do
	goto B
k:
	E = bJ
	goto g
ac:
	m.StepsLeft = c - 1
	bI = Fn1064(m, bH, D)
	a = m.M
	c = m.StepsLeft
	if bI != 0 {
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = D
		*(*int32)(unsafe.Add(a, uint32(n))) = bI
		bJ = 1
		goto k
	}
	E = 0
	goto g
ad:
	E = 0
	goto g
ae:
	base.MemoryCopy(m, ab, int32(1), bK)
	goto af
C:
	m.StepsLeft = c - 1
	p = Fn1018(m, ac)
	a = m.M
	c = m.StepsLeft
	du = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(du) < uint32(p+v) {
		goto ag
	}
	bT = v
ah:
	if p == 0 {
		ar = p
		goto j
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, dw+bT, ac, p)
	ar = p
	goto j
ag:
	i = b + 4
	bM = 1
	if p != bM {
		goto ai
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af == 1 {
		ak = bM
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ag == 0 {
		goto aj
	}
	if 1073741823 < uint32(ag) {
		goto ak
	}
	ah = 1
	ai = ag << (uint(ah) % 32)
	aj = af
	F = ai | base.B2i32(ai != ah<<(uint(0-base.I32_clz(ai-ah))%32))
m:
	m.StepsLeft = c - 1
	bQ = Fn1064(m, aj, F)
	a = m.M
	c = m.StepsLeft
	if bQ == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	bR = 1
am:
	w = bR
c:
	if w == 0 {
		g = h
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bT = dv
	goto ah
l:
	m.StepsLeft = c - 1
	al = Fn1061(m, ak)
	a = m.M
	c = m.StepsLeft
	if al == 0 {
		goto an
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bS != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	w = 1
	goto c
ai:
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ad = bN + p
	if base.B2i32(uint32(ad) < uint32(bN))|base.B2i32(1073741823 < uint32(ad)) != 0 {
		bR = 0
		goto am
	}
	ae = 1
	bO = ae << (uint(0-base.I32_clz(ad-ae)) % 32)
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if bP != ae {
		aj = bP
		F = bO
		goto m
	}
	ak = bO
	goto l
aj:
	aj = af
	F = 1
	goto m
ak:
	w = 0
	goto c
al:
	w = 0
	goto c
an:
	w = 0
	goto c
ao:
	base.MemoryCopy(m, al, int32(1), bS)
	goto ap
D:
	q = b + 4
	bU = 1
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if bV == 1 {
		goto aq
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if am == 0 {
		goto ar
	}
	if 1073741823 < uint32(am) {
		goto as
	}
	an = 1
	ao = am << (uint(an) % 32)
	ap = ao | base.B2i32(ao != an<<(uint(0-base.I32_clz(ao-an))%32))
at:
	m.StepsLeft = c - 1
	bW = Fn1064(m, bV, ap)
	a = m.M
	c = m.StepsLeft
	if bW == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	x = 1
d:
	if x == 0 {
		g = h
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bY = dy
	goto E
aq:
	m.StepsLeft = c - 1
	aq = Fn1061(m, bU)
	a = m.M
	c = m.StepsLeft
	if aq == 0 {
		goto av
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bX != 0 {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	x = 1
	goto d
ar:
	ap = 1
	goto at
as:
	x = 0
	goto d
au:
	x = 0
	goto d
av:
	x = 0
	goto d
aw:
	base.MemoryCopy(m, aq, int32(1), bX)
	goto ax
F:
	r = b + 4
	bZ = 1
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b0 == 1 {
		goto ay
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if at == 0 {
		goto az
	}
	if 1073741823 < uint32(at) {
		goto aA
	}
	au = 1
	av = at << (uint(au) % 32)
	aw = av | base.B2i32(av != au<<(uint(0-base.I32_clz(av-au))%32))
aB:
	m.StepsLeft = c - 1
	b1 = Fn1064(m, b0, aw)
	a = m.M
	c = m.StepsLeft
	if b1 == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	y = 1
e:
	if y == 0 {
		g = h
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b3 = dD
	goto G
ay:
	m.StepsLeft = c - 1
	ax = Fn1061(m, bZ)
	a = m.M
	c = m.StepsLeft
	if ax == 0 {
		goto aD
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if b2 != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	y = 1
	goto e
az:
	aw = 1
	goto aB
aA:
	y = 0
	goto e
aC:
	y = 0
	goto e
aD:
	y = 0
	goto e
aE:
	base.MemoryCopy(m, ax, int32(1), b2)
	goto aF
H:
	j = b + 4
	b4 = 1
	if t != b4 {
		goto aG
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if aB == 1 {
		aG = b4
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aC == 0 {
		goto aH
	}
	if 1073741823 < uint32(aC) {
		goto aI
	}
	aD = 1
	aE = aC << (uint(aD) % 32)
	aF = aB
	G = aE | base.B2i32(aE != aD<<(uint(0-base.I32_clz(aE-aD))%32))
o:
	m.StepsLeft = c - 1
	b8 = Fn1064(m, aF, G)
	a = m.M
	c = m.StepsLeft
	if b8 == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	b9 = 1
aK:
	z = b9
f:
	if z == 0 {
		g = h
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cb = dI
	goto I
n:
	m.StepsLeft = c - 1
	aH = Fn1061(m, aG)
	a = m.M
	c = m.StepsLeft
	if aH == 0 {
		goto aL
	}
	ca = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ca != 0 {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	z = 1
	goto f
aG:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = b5 + t
	if base.B2i32(uint32(az) < uint32(b5))|base.B2i32(1073741823 < uint32(az)) != 0 {
		b9 = 0
		goto aK
	}
	aA = 1
	b6 = aA << (uint(0-base.I32_clz(az-aA)) % 32)
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b7 != aA {
		aF = b7
		G = b6
		goto o
	}
	aG = b6
	goto n
aH:
	aF = aB
	G = 1
	goto o
aI:
	z = 0
	goto f
aJ:
	z = 0
	goto f
aL:
	z = 0
	goto f
aM:
	base.MemoryCopy(m, aH, int32(1), ca)
	goto aN
J:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, dJ+cb, b+16, t)
	goto K
L:
	s = b + 4
	cc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aJ = cc + 2
	if base.B2i32(uint32(aJ) < uint32(cc))|base.B2i32(1073741823 < uint32(aJ)) != 0 {
		cf = 0
		goto p
	}
	aK = 1
	H = aK << (uint(0-base.I32_clz(aJ-aK)) % 32)
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if cd != aK {
		goto aO
	}
	m.StepsLeft = c - 1
	aL = Fn1061(m, H)
	a = m.M
	c = m.StepsLeft
	if aL == 0 {
		goto aP
	}
	cg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cg != 0 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	I = 1
h:
	if I == 0 {
		g = h
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ch = dM
	goto M
p:
	I = cf
	goto h
aO:
	m.StepsLeft = c - 1
	ce = Fn1064(m, cd, H)
	a = m.M
	c = m.StepsLeft
	if ce != 0 {
		*(*int32)(unsafe.Add(a, uint32(s)+8)) = H
		*(*int32)(unsafe.Add(a, uint32(s))) = ce
		cf = 1
		goto p
	}
	I = 0
	goto h
aP:
	I = 0
	goto h
aQ:
	base.MemoryCopy(m, aL, int32(1), cg)
	goto aR
N:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	if aM != 0 {
		aO = aM
		goto R
	}
	J = cj
	goto O
P:
	base.MemoryCopy(m, aN, int32(1), J)
	goto Q
S:
	ck = k + 24
	aQ = aP + 1
	if uint32(l) < uint32(aQ) {
		goto aS
	}
	cr = 0
	cs = l - aQ
	ct = cr - cs<<2
	if ct < cr {
		goto aT
	}
	cx = l
aU:
	cy = cx - cs
aV:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = cy
	dX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = *(*int32)(unsafe.Add(a, uint32(cz)+28))
	aR = dY
	cA = cz
	O = dX
	goto T
aS:
	K = aQ - l
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if uint32(dQ-l) < uint32(K) {
		goto aW
	}
	cl = l
aX:
	dT = *(*int32)(unsafe.Add(a, uint32(k)+24))
	cm = 2
	L = dT + cl<<(uint(cm)%32)
	cn = L + K<<(uint(cm)%32)
	co = L + 4
	if uint32(co) < uint32(cn) {
		goto aY
	}
	cp = co
aZ:
	cq = (cp+(L^-1))&-4 + 4
	if cq != 0 {
		goto a0
	}
a1:
	dU = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cy = dU + K
	goto aV
aW:
	m.StepsLeft = c - 1
	dR = Fn7054(m, ck, K)
	a = m.M
	c = m.StepsLeft
	if dR != 0 {
		dS = *(*int32)(unsafe.Add(a, uint32(k)+28))
		cl = dS
		goto aX
	}
	cE = aO
	cF = 0
	goto U
aY:
	cp = cn
	goto aZ
a0:
	base.MemoryFill(m, L, int32(0), cq)
	goto a1
aT:
	dV = *(*int32)(unsafe.Add(a, uint32(ck)))
	cu = dV + l<<2
	N = cu + ct
a2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	if cv != 0 {
		goto a3
	}
a4:
	cw = N + 4
	if uint32(cw) < uint32(cu) {
		N = cw
		goto a2
	}
	dW = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cx = dW
	goto aU
a3:
	m.StepsLeft = c - 1
	Fn1062(m, cv)
	a = m.M
	c = m.StepsLeft
	goto a4
V:
	m.StepsLeft = c - 1
	Fn1062(m, cG)
	a = m.M
	c = m.StepsLeft
	goto W
}
func Fn7159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, h, k, i, l, c, N, O, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, q, r, s, n, aT, F, ad, aU, aV, aW int32
	var f, t, ae, aX, aY, aZ, af, a0, a1, a2, ag, a3, u, G, ah, a4 int32
	var H, a5, j, o, d, ai, aj, ak, al, p, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, a6, v, a7, w, x, y, z, A, az int32
	var a8, a9, ba, aA, bb, aB, aC, I, bc, g, aD, B, bd, aE, be, bf int32
	var bg, bh, bi, bj, aF, aG, bk, bl, C, aH, bm, bn, bo, aI, bp, D int32
	var aJ, aK, bq, aL, aM, br, bs, bt, aN, aO, J, bu, e, aP, bv, E int32
	var bw int32
	var aQ, K, bx, L, aR int64
	aS = m.G0
	h = aS - 32
	m.G0 = h
	k = 8400648
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if l == c {
		f = k
		goto b
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	O = c + 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	P = N & 255
	if 0 <= N {
		goto i
	}
	if l == O {
		f = k
		goto b
	}
	Q = P & 127
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	S = c + 2
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = S
	T = R & 255
	if 0 <= R {
		goto j
	}
	if l == S {
		f = k
		goto b
	}
	U = T<<7&16256 | Q
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	W = c + 3
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = W
	X = V & 255
	if 0 <= V {
		goto k
	}
	if l == W {
		f = k
		goto b
	}
	Y = X<<14&2080768 | U
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	aa = c + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aa
	ab = Z & 255
	if 0 <= Z {
		goto l
	}
	if l == aa {
		f = k
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c + 5
	if 15 < uint32(ac) {
		f = k
		goto b
	}
	n = ab<<21&266338304 | ac<<28 | Y
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if uint32(ad) <= uint32(n) {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+n<<2)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+15)))
	if aW == 3 {
		u = n
		G = ad
		ah = F
		goto o
	}
	f = 8507291
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if ae != 0 {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	af = aX + aY - aZ
q:
	m.StepsLeft = b - 1
	a0 = Fn7050(m, t, af, f)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(a2)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	u = a1
	G = a3
	ah = ag
o:
	if uint32(u) < uint32(G) {
		goto s
	}
	a6 = m.G0
	v = a6 - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	m.StepsLeft = b - 1
	a7 = Fn10873(m, 8584077, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = a7
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aP = 0
	bv = m.G0
	E = bv - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	m.StepsLeft = b - 1
	bw = Fn10873(m, 8584077, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = bw
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = h + 32
	m.StepsLeft = b
	return e
c:
	n = int32(int64(r<<(uint(q)%32)) | int64(s))
	goto m
i:
	q = 0
	r = P
	s = 0
	goto c
j:
	q = 7
	r = T
	s = Q
	goto c
k:
	q = 14
	r = X
	s = U
	goto c
l:
	q = 21
	r = ab
	s = Y
	goto c
n:
	f = 8517077
	goto b
p:
	af = ae
	goto q
r:
	e = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	if 10001 <= uint32(z) {
		goto u
	}
	if z != 0 {
		goto v
	}
w:
	aL = l0 + 16
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aM == br {
		goto x
	}
	aN = aM
y:
	aO = 1
	J = aN + aO
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	if J == 0 {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(bu+J<<3-8))) = base.I64_extend_i32_u(H)<<9 | 200
	e = aO
	goto a
d:
	z = int32(int64(y<<(uint(x)%32)) | int64(w))
	goto g
z:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619459
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	H = *(*int32)(unsafe.Add(a, uint32(a4+u<<2)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+15)))
	if a5 != 3 {
		goto z
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if o == d {
		goto A
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	aj = d + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aj
	ak = ai & 255
	al = 0
	if al <= ai {
		goto B
	}
	p = 0
	if aj == o {
		e = p
		goto a
	}
	am = ak & 127
	an = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	ao = d + 2
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ao
	ap = an & 255
	if 0 <= an {
		goto C
	}
	if o == ao {
		e = p
		goto a
	}
	aq = ap<<7&16256 | am
	ar = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	as = d + 3
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as
	at = ar & 255
	if 0 <= ar {
		goto D
	}
	if o == as {
		e = p
		goto a
	}
	au = at<<14&2080768 | aq
	av = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	aw = d + 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aw
	ax = av & 255
	if 0 <= av {
		goto E
	}
	if o == aw {
		e = p
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d + 5
	if 15 < uint32(ay) {
		e = p
		goto a
	}
	z = ax<<21&266338304 | ay<<28 | au
	goto g
A:
	e = 0
	goto a
B:
	w = al
	x = 0
	y = ak
	goto d
C:
	w = am
	x = 7
	y = ap
	goto d
D:
	w = aq
	x = 14
	y = at
	goto d
E:
	w = au
	x = 21
	y = ax
	goto d
u:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if az != 0 {
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	aA = a8 + a9 - ba
G:
	m.StepsLeft = b - 1
	bb = Fn7050(m, A, aA, 8433451)
	a = m.M
	b = m.StepsLeft
	e = bb
	goto a
F:
	aA = az
	goto G
v:
	aQ = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if uint32(int32(uint32(base.I32_wrap_i64(aQ))>>1)&255-119) < 2 {
		goto H
	}
	K = aQ
I:
	aB = 0
	aC = aB
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = K
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 510
	I = h + 24
	bc = m.G0
	g = bc - 32
	m.G0 = g
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if aD != 0 {
		goto K
	}
h:
	aJ = 0
	m.StepsLeft = b - 1
	Fn10874(m, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	K = 254
	goto I
L:
	if D == 0 {
		e = aB
		goto a
	}
	aK = aC + 1
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(aK) < uint32(bq) {
		aC = aK
		goto J
	}
	goto w
e:
	m.G0 = g + 32
	goto L
f:
	L = *(*int64)(unsafe.Add(a, uint32(I)))
	if L&510 == 256 {
		D = 1
		goto e
	}
	aR = *(*int64)(unsafe.Add(a, uint32(h)))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aH == 0 {
		goto M
	}
	aI = aH
N:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(g))) = aR
	m.StepsLeft = b - 1
	bp = Fn7388(m, C, bl, aI, g+8, g)
	a = m.M
	b = m.StepsLeft
	D = bp
	goto e
K:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	aE = bd + aD<<4
	be = *(*int32)(unsafe.Add(a, uint32(aE-8)))
	if B == be {
		goto O
	}
	if B == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bx = *(*int64)(unsafe.Add(a, uint32(bj+B<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(I))) = bx
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aF == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aF - 1
	goto f
P:
	if B != 0 {
		goto Q
	}
	aG = 8485692
R:
	m.StepsLeft = b - 1
	bk = Fn7124(m, l0, aG)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		goto f
	}
	D = 0
	goto e
O:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aE-4))))
	if bf != 1 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(I))) = 256
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bh+1) <= uint32(bg) {
		goto f
	}
	m.StepsLeft = b - 1
	bi = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if bi != 0 {
		goto f
	}
	D = 0
	goto e
Q:
	aG = 8484990
	goto R
M:
	bm = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	aI = bm + bn - bo
	goto N
x:
	m.StepsLeft = b - 1
	bs = Fn11044(m, aL, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		bt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		aN = bt
		goto y
	}
	e = 0
	goto a
}
func Fn7349(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, q, E, V, aZ, e, W, a0, a1, a2, X, a3, c, Y, a4, Z int32
	var aa, ab, ac, ad, ae, af, ag, a5, a6, a7, a8, F, a9, f, ah, ba int32
	var bb, bc, ai, bd, d, aj, be, ak, al, am, an, ao, ap, aq, ar, bf int32
	var r, k, bg, as, G, s, t, bh, bi, bj, at, bk, au, u, av, aw int32
	var ax, ay, bl, az, aA, bm, v, w, H, I, J, bn, aB, aC, aD, aE int32
	var x, y, g, i, K, aF, aG, aH, aI, aJ, bo, L, bp, j, l, N int32
	var O, aK, z, aL, bq, aM, br, n, o, aN, aO, aP, aQ, aR, bs, P int32
	var bt, p, aS, Q, bu, bv, aT, aU, R, bw, A, bx int32
	var aV, B, aW, S, aX, aY, C, D, T, U int64
	_ = a8
	h = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == h {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	a7 = 0
	a8 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(q-a6))), base.Ui32(int32(1))))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	if F == a7 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	f = F - a9
	ah = 1
	ba = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(ah)))
	if ba != ah {
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bb == 1 {
		goto n
	}
o:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ai != 0 {
		goto p
	}
q:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bd == 0 {
		r = f
		goto d
	}
	d = f + 16
	aj = h
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	switch be - 1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
e:
	ar = aj + 1
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ar) < uint32(bf) {
		d = d + 312
		aj = ar
		goto r
	}
	r = f
d:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	if bg == 1 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619528
	base.Wasm_trap_unreachable()
	for {
	}
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	if E == V {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	e = E - aZ
	W = 1
	a0 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(W)))
	if a0 != W {
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a1 == 1 {
		goto v
	}
w:
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != 0 {
		goto x
	}
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a3 == 0 {
		r = e
		goto d
	}
	c = e + 16
	Y = h
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	switch a4 - 1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
f:
	ag = Y + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(ag) < uint32(a5) {
		c = c + 312
		Y = ag
		goto z
	}
	r = e
	goto d
v:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(a2)
	m.StepsLeft = b - 1
	Fn3820(m, e)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto y
g:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto f
B:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ab != 4 {
		goto C
	}
D:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ac != c+60 {
		goto E
	}
F:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ad != c+40 {
		goto G
	}
H:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ae == 16 {
		goto f
	}
	af = ae
	goto g
A:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if Z != c+176 {
		goto I
	}
J:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aa != c+32 {
		af = aa
		goto g
	}
	goto f
I:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto J
C:
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto H
n:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(bc)
	m.StepsLeft = b - 1
	Fn3820(m, f)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	goto q
h:
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	goto e
t:
	am = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if am != 4 {
		goto K
	}
L:
	an = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if an != d+60 {
		goto M
	}
N:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ao != d+40 {
		goto O
	}
P:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ap == 16 {
		goto e
	}
	aq = ap
	goto h
s:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if ak != d+176 {
		goto Q
	}
R:
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if al != d+32 {
		aq = al
		goto h
	}
	goto e
Q:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto R
K:
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	goto P
S:
	bw = m.G0
	A = bw - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	m.StepsLeft = b - 1
	bx = Fn10873(m, 8584077, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = bx
	base.Wasm_trap_unreachable()
	for {
	}
u:
	as = l0 + 8
	G = *(*int32)(unsafe.Add(a, uint32(k)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(s) < uint32(G) {
		goto T
	}
	az = G
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = az
	aV = 4294967296
	aA = 1
	bm = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if bm != 0 {
		goto V
	}
	n = aA
	T = aV
W:
	o = 0
	aN = base.I32_wrap_i64(T)
	aO = n - 1
	aP = aN + aO
	aQ = base.B2i32(aO < o) ^ base.B2i32(aP < aN)
	if aQ != 0 {
		goto X
	}
	aR = aP
Y:
	bs = base.I32_div_s(aR, n)
	U = base.I64_extend_i32_s(bs) * base.I64_extend_i32_s(n)
	P = base.I32_wrap_i64(U)
	bt = base.B2i32(base.I32_wrap_i64(int64(uint64(U)>>32)) != P>>31)
	if base.I32_wrap_i64(int64(uint64(U)>>32)) != P>>31 {
		goto Z
	}
	p = P
aa:
	aS = base.B2i32(T&4294967296 == 0) | (bt | aQ)
	if uint32(n) <= 3 {
		goto ab
	}
	if aS&1 != 0 {
		R = o
		goto i
	}
	aU = p
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aU
	R = 1
i:
	m.StepsLeft = b
	return R
T:
	t = G - s
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(bh-s) < uint32(t) {
		goto ad
	}
	at = s
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = 2
	u = bk + at<<(uint(au)%32)
	av = u + t<<(uint(au)%32)
	aw = u + 4
	if uint32(aw) < uint32(av) {
		goto af
	}
	ax = aw
ag:
	ay = (ax+(u^-1))&-4 + 4
	if ay != 0 {
		goto ah
	}
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = bl + t
	goto U
ad:
	m.StepsLeft = b - 1
	bi = Fn11123(m, as, t, 4)
	a = m.M
	b = m.StepsLeft
	if bi != 0 {
		bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		at = bj
		goto ae
	}
	m.StepsLeft = b
	return 0
af:
	ax = av
	goto ag
ah:
	base.MemoryFill(m, u, int32(0), ay)
	goto ai
V:
	v = aA
	w = h
	H = h
	I = h
	B = aV
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	bn = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aW = *(*int64)(unsafe.Add(a, uint32(bn+H)))
	if uint64(aW&510) < 238 {
		goto ak
	}
	aB = base.I32_wrap_i64(int64(uint64(aW) >> 1))
al:
	aC = aB&255 - 111
	switch aC {
	case 0, 14, 16:
		x = 4
		goto j
	default:
	case 8:
		goto am
	case 9:
		g = J
		i = J
		goto a
	case 12:
		goto an
	case 13, 15:
		goto ao
	}
	x = 0
j:
	switch aC {
	case 0, 14, 16:
		goto ap
	default:
		N = 0
		O = v
	case 8:
		goto aq
	case 9:
		g = J
		i = x
		goto a
	case 12:
		goto ar
	case 13, 15:
		goto as
	}
k:
	z = O
	C = B
	D = base.I64_extend_i32_u(N)
l:
	if D&4294967296 == 0 {
		goto at
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aL) <= uint32(w) {
		goto S
	}
	bq = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*uint32)(unsafe.Add(a, uint32(bq+I))) = uint32(D)
	aM = w + 1
	br = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(aM) < uint32(br) {
		v = z
		w = aM
		H = H + 8
		I = I + 4
		B = C
		goto aj
	}
	n = z
	T = C
	goto W
au:
	aX = 0
	aK = i + j
	if base.B2i32(i < 0)^base.B2i32(aK < j) != 0 {
		z = l
		C = aX
		D = aX
		goto l
	}
	aY = 4294967296
	z = l
	C = base.I64_extend_i32_u(aK) | aY
	D = base.I64_extend_i32_u(j) | aY
	goto l
a:
	K = 0
	aF = base.I32_wrap_i64(B)
	aG = g - 1
	aH = aF + aG
	aI = base.B2i32(aG < K) ^ base.B2i32(aH < aF)
	if aI != 0 {
		goto av
	}
	aJ = aH
aw:
	bo = base.I32_div_s(aJ, g)
	S = base.I64_extend_i32_s(bo) * base.I64_extend_i32_u(g)
	L = base.I32_wrap_i64(S)
	bp = base.B2i32(base.I32_wrap_i64(int64(uint64(S)>>32)) != L>>31)
	if base.I32_wrap_i64(int64(uint64(S)>>32)) != L>>31 {
		goto ax
	}
	j = L
ay:
	if uint32(g) < uint32(v) {
		goto az
	}
	l = g
aA:
	if bp|aI != 0 {
		N = j
		O = l
		goto k
	}
	if B&4294967296 != 0 {
		goto au
	}
	N = j
	O = l
	goto k
an:
	aE = 16
	g = aE
	i = aE
	goto a
ao:
	x = 8
	goto j
am:
	aD = 2
	g = aD
	i = aD
	goto a
ak:
	aB = 111
	goto al
c:
	g = y
	i = x
	goto a
ar:
	y = 16
	goto c
as:
	y = 8
	goto c
ap:
	y = 4
	goto c
aq:
	y = 2
	goto c
av:
	aJ = K
	goto aw
ax:
	j = K
	goto ay
az:
	l = v
	goto aA
at:
	m.StepsLeft = b
	return 0
X:
	aR = o
	goto Y
Z:
	p = o
	goto aa
ab:
	Q = p + 3
	bu = base.I32_div_s(Q, int32(4))
	bv = base.B2i32(Q < p)
	if (bv|aS)&1 != 0 {
		R = o
		goto i
	}
	if Q < p {
		goto aB
	}
	aT = bu << 2
aC:
	aU = aT
	goto ac
aB:
	aT = 0
	goto aC
}
func Fn7456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bA, d, bB, ah, bC, aS, bD, aT, aU, aV, aW, bE, bF, bG, aX, bH int32
	var aY, aZ, a0, bI, bJ, f, i, ai, a1, bK, c, bL, e, bM, bN, bO int32
	var bP, bQ, t, u, bR, h, aj, g, bS, bT, bU, bV, E, a2, a3, v int32
	var W, bW, a4, bX, a5, bY, bZ, a6, b0, a7, ak, al, am, a8, a9, ba int32
	var bb, b1, an, b2, bc, b3, b4, bd, ao, ap, aq, be, bf, bg, bh, X int32
	var F, bi, j, Y, b5, w, k, Z, b6, ar, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, as, at, ch, G, ci, cj, bj, H, ck, x, l, aa int32
	var cl, au, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, av, aw, cw, I int32
	var cx, cy, bk, J, cz, y, n, ab, cA, ax, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, ay, az, cL, K, cM, cN, bl, L, cO, z, o, ac int32
	var cP, aA, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, aB, aC, c0, N int32
	var c1, c2, c3, A, p, ad, c4, aD, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, de, aE, aF, df, O, dg, dh, bm, di, aG, dj, bn, bo, bp, bq int32
	var dk, br, bs, bt, bu, P, Q, dl, B, q, ae, dm, aH, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, aI, aJ, dx, R, dy, dz, S, dA, C int32
	var r, af, dB, aK, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, aL, aM int32
	var dM, T, dN, dO, U, dP, D, s, ag, dQ, aN, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, aO, aP, d1, V, d2, d3, aQ, d4, d5, aR, bv int32
	var d6, d7, bw int32
	var d8, d9, bx, ea, eb, ec, ed, by, bz int64
	bA = m.G0
	d = bA - 32
	m.G0 = d
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	if (d8|34359738368)&-4294967296 != -489626271744 {
		goto v
	}
	d9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	if d9<<32 != -523986010112 {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bB
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	if bx&-4294967296 != -489626271744 {
		goto r
	}
	ah = base.I32_wrap_i64(bx)
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bC&16 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	aS = Fn5955(m, ah, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aS
	if aS != 0 {
		goto r
	}
	bv = 0
I:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d7
	bw = bv
J:
	m.G0 = d + 32
	m.StepsLeft = b
	return bw
r:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	f = *(*int32)(unsafe.Add(a, uint32(bJ+56)))
	i = f + 936
	ai = d + 12
	a1 = 0
	bK = m.G0
	c = bK - 48
	m.G0 = c
	bL = m.G0
	e = bL - 16
	m.G0 = e
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn5502(m, e+2, bM)
	a = m.M
	b = m.StepsLeft
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(f+944))))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(e+10))))
	ea = *(*int64)(unsafe.Add(a, uint32(i)))
	eb = *(*int64)(unsafe.Add(a, uint32(e)+2))
	if base.B2i32(base.I64_extend_i32_u(bN^bO)&65535|(ea^eb) == 0) == a1 {
		goto K
	}
L:
	m.G0 = e + 16
	m.StepsLeft = b - 1
	bR = Fn7458(m, i, l0)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		aR = a1
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(i)+52))
	aj = 0
	g = *(*int32)(unsafe.Add(a, uint32(ai)))
	if base.B2i32(h == aj)|base.B2i32(g == aj) == aj {
		goto M
	}
	if h|g == 0 {
		goto s
	}
t:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bi
	j = f + 988
	Y = c + 20
	b5 = m.G0
	w = b5 - 16
	m.G0 = w
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == bi {
		goto i
	}
	Z = k & -1048576
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if b6 != 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)+8))))
	if b7 == 0 {
		goto i
	}
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(b8)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto i
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	if b9 == 1 {
		goto N
	}
O:
	ce = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, ce, k, cg)
	a = m.M
	b = m.StepsLeft
i:
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as == 0 {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(as&-1048576)))
	if at == 0 {
		goto x
	}
	if k != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	m.StepsLeft = b - 1
	Fn1422(m, at, at+32, w+8, 28)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = w + 16
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bj
	H = f + 992
	ck = m.G0
	x = ck - 16
	m.G0 = x
	l = *(*int32)(unsafe.Add(a, uint32(H)))
	if l == bj {
		goto j
	}
	aa = l & -1048576
	cl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cl != 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	cm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)+8))))
	if cm == 0 {
		goto j
	}
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(cn)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto j
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	if co == 1 {
		goto R
	}
S:
	ct = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, ct, l, cv)
	a = m.M
	b = m.StepsLeft
j:
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(H))) = av
	if av == 0 {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av&-1048576)))
	if aw == 0 {
		goto y
	}
	if l != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = H
	m.StepsLeft = b - 1
	Fn1422(m, aw, aw+128, x+8, 20)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = x + 16
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bk
	J = f + 996
	cz = m.G0
	y = cz - 16
	m.G0 = y
	n = *(*int32)(unsafe.Add(a, uint32(J)))
	if n == bk {
		goto k
	}
	ab = n & -1048576
	cA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cA != 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	cB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)+8))))
	if cB == 0 {
		goto k
	}
	cC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(cC)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto k
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+16)))
	if cD == 1 {
		goto V
	}
W:
	cI = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, cI, n, cK)
	a = m.M
	b = m.StepsLeft
k:
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ay
	if ay == 0 {
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay&-1048576)))
	if az == 0 {
		goto z
	}
	if n != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = J
	m.StepsLeft = b - 1
	Fn1422(m, az, az+128, y+8, 20)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = y + 16
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bl
	L = i - -64
	cO = m.G0
	z = cO - 16
	m.G0 = z
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	if o == bl {
		goto l
	}
	ac = o & -1048576
	cP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cP != 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	cQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA)+8))))
	if cQ == 0 {
		goto l
	}
	cR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(cR)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto l
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+16)))
	if cS == 1 {
		goto Z
	}
aa:
	cX = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, cX, o, cZ)
	a = m.M
	b = m.StepsLeft
l:
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aB
	if aB == 0 {
		goto A
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB&-1048576)))
	if aC == 0 {
		goto A
	}
	if o != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = L
	m.StepsLeft = b - 1
	Fn1422(m, aC, aC+128, z+8, 20)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = z + 16
	c3 = m.G0
	A = c3 - 16
	m.G0 = A
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if p == 0 {
		goto m
	}
	ad = p & -1048576
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if c4 != 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)+8))))
	if c5 == 0 {
		goto m
	}
	c6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(c6)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto m
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	if c7 == 1 {
		goto ad
	}
ae:
	dc = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	de = *(*int32)(unsafe.Add(a, uint32(dd<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, dc, p, de)
	a = m.M
	b = m.StepsLeft
m:
	aE = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE == 0 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE&-1048576)))
	if aF == 0 {
		goto B
	}
	if p != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	m.StepsLeft = b - 1
	Fn1422(m, aF, aF+32, A+8, 28)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = A + 16
s:
	if uint32(l3) <= 2 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	by = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	di = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = di
	if by == 0 {
		goto aj
	}
	bz = by | -489626271744
ak:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bz
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG
	dj = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(dj)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	m.StepsLeft = b - 1
	bn = Fn6851(m, l0, 25524944, 8637760, c+20)
	a = m.M
	b = m.StepsLeft
	bo = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bn
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bp
	if bn != 0 {
		goto al
	}
	bt = bo
	bu = bp
am:
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	aQ = aG
C:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	aR = aQ
w:
	m.G0 = c + 48
	bv = aR
	goto I
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	bD = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bD)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = b - 1
	aT = Fn6851(m, l0, 25524944, 8637760, d+4)
	a = m.M
	b = m.StepsLeft
	aU = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aT
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aV
	if aT != 0 {
		goto an
	}
	aY = aV
	aZ = aU
	a0 = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY
	bw = a0
	goto J
H:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	goto r
ap:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8604163
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if 3 <= uint32(l3) {
		goto ap
	}
	aW = 3
	m.StepsLeft = b - 1
	bE = Fn7457(m, l0, d+28, l1, l2, base.I32_extend8_s(l3), int32(base.Ui32(int32(65538))>>(uint(l3<<(uint(aW)%32)&16777208)%32))&aW, 25524812)
	a = m.M
	b = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bE != 0 {
		goto aq
	}
	aX = 0
ar:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aY = bH
	aZ = bF
	a0 = aX
	goto ao
aq:
	aX = bG
	goto ar
K:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(bP)
	ec = *(*int64)(unsafe.Add(a, uint32(e)+2))
	*(*int64)(unsafe.Add(a, uint32(i))) = ec
	ed = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(i)+10)) = ed
	bQ = int32(*(*uint16)(unsafe.Add(a, _consts[82])))
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(bQ)
	t = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	u = e + 12
	m.StepsLeft = b - 1
	Fn2303(m, f+972, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	m.StepsLeft = b - 1
	Fn1585(m, f+976, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	m.StepsLeft = b - 1
	Fn2303(m, f+980, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	m.StepsLeft = b - 1
	Fn1585(m, f+984, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	m.StepsLeft = b - 1
	Fn2303(m, f+988, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	m.StepsLeft = b - 1
	Fn1585(m, f+992, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	m.StepsLeft = b - 1
	Fn1585(m, f+996, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	m.StepsLeft = b - 1
	Fn1585(m, i - -64, u)
	a = m.M
	b = m.StepsLeft
	goto L
as:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8604163
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if h == g {
		goto s
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bS != bT {
		goto t
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bU&8 != 0 {
		goto at
	}
au:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = 1024
	a3 = E & a2
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if W&a2 == 0 {
		goto av
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if W&64 != 0 {
		goto aw
	}
	an = b1
ax:
	if a3 != 0 {
		goto ay
	}
	if v == 0 {
		goto az
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E&64 != 0 {
		goto aA
	}
	bd = b4
aB:
	ao = bd
	ap = v - 1
	aq = an
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bg = base.B2i32(be == bf)
	if be != bf {
		X = bg
		goto u
	}
	bh = 1
	if ap != 0 {
		ao = ao + 2
		ap = ap - bh
		aq = aq + bh
		goto aC
	}
	X = bg
u:
	F = X
q:
	if F == 0 {
		goto t
	}
	goto s
at:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bV&8 != 0 {
		goto t
	}
	goto au
av:
	if a3 == 0 {
		goto aD
	}
	if v == 0 {
		goto aE
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E&64 != 0 {
		goto aF
	}
	a6 = bZ
aG:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if W&64 != 0 {
		goto aH
	}
	a7 = b0
aI:
	ak = a7
	al = v - 1
	am = a6
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	ba = base.B2i32(a8 == a9)
	if a8 != a9 {
		X = ba
		goto u
	}
	bb = 1
	if al != 0 {
		ak = ak + 2
		al = al - bb
		am = am + bb
		goto aJ
	}
	X = ba
	goto u
aD:
	bW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if W&64 != 0 {
		goto aK
	}
	a4 = bW
aL:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E&64 != 0 {
		goto aM
	}
	a5 = bX
aN:
	m.StepsLeft = b - 1
	bY = Fn1011(m, a4, a5, v<<1)
	a = m.M
	b = m.StepsLeft
	F = base.B2i32(bY == 0)
	goto q
aK:
	a4 = h + 8
	goto aL
aM:
	a5 = g + 8
	goto aN
aE:
	F = 1
	goto q
aF:
	a6 = g + 8
	goto aG
aH:
	a7 = h + 8
	goto aI
aw:
	an = h + 8
	goto ax
ay:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E&64 != 0 {
		goto aO
	}
	bc = b2
aP:
	m.StepsLeft = b - 1
	b3 = Fn1011(m, an, bc, v)
	a = m.M
	b = m.StepsLeft
	F = base.B2i32(b3 == 0)
	goto q
aO:
	bc = g + 8
	goto aP
az:
	F = 1
	goto q
aA:
	bd = g + 8
	goto aB
N:
	ca = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+68))
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc+172)))
	if cb != cd {
		goto i
	}
	goto O
x:
	if k == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if G == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(G)+273)))
	if ci != 1 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(G)+60))
	if j == cj {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn1413(m, G+32, w+12)
	a = m.M
	b = m.StepsLeft
	goto a
P:
	ch = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if ch != 0 {
		goto a
	}
	goto Q
aQ:
	*(*int32)(unsafe.Add(a, uint32(G)+60)) = 0
	goto a
R:
	cp = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+68))
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr+172)))
	if cq != cs {
		goto j
	}
	goto S
y:
	if l == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if I == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = H
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(I)+273)))
	if cx != 1 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(I)+156))
	if H == cy {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn1413(m, I+128, x+12)
	a = m.M
	b = m.StepsLeft
	goto b
T:
	cw = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if cw != 0 {
		goto b
	}
	goto U
aR:
	*(*int32)(unsafe.Add(a, uint32(I)+156)) = 0
	goto b
V:
	cE = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+68))
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG+172)))
	if cF != cH {
		goto k
	}
	goto W
z:
	if n == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if K == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = J
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(K)+273)))
	if cM != 1 {
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(K)+156))
	if J == cN {
		goto aS
	}
	m.StepsLeft = b - 1
	Fn1413(m, K+128, y+12)
	a = m.M
	b = m.StepsLeft
	goto c
X:
	cL = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if cL != 0 {
		goto c
	}
	goto Y
aS:
	*(*int32)(unsafe.Add(a, uint32(K)+156)) = 0
	goto c
Z:
	cT = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+68))
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV+172)))
	if cU != cW {
		goto l
	}
	goto aa
A:
	if o == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if N == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = L
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+273)))
	if c1 != 1 {
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(N)+156))
	if L == c2 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn1413(m, N+128, z+12)
	a = m.M
	b = m.StepsLeft
	goto d
ab:
	c0 = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if c0 != 0 {
		goto d
	}
	goto ac
aT:
	*(*int32)(unsafe.Add(a, uint32(N)+156)) = 0
	goto d
ad:
	c8 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+68))
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da+172)))
	if c9 != db {
		goto m
	}
	goto ae
B:
	if p == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if O == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(O)+273)))
	if dg != 1 {
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(O)+60))
	if j == dh {
		goto aU
	}
	m.StepsLeft = b - 1
	Fn1413(m, O+32, A+12)
	a = m.M
	b = m.StepsLeft
	goto e
af:
	df = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if df != 0 {
		goto e
	}
	goto ag
aU:
	*(*int32)(unsafe.Add(a, uint32(O)+60)) = 0
	goto e
ah:
	bm = *(*int32)(unsafe.Add(a, uint32(i+l3<<2)+56))
	if bm != 0 {
		aR = bm
		goto w
	}
	goto ai
aj:
	bz = -523986010112
	goto ak
aV:
	P = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	if P == 0 {
		aQ = aG
		goto C
	}
	switch l3 - 1 {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	Q = f + 992
	dl = m.G0
	B = dl - 16
	m.G0 = B
	q = *(*int32)(unsafe.Add(a, uint32(Q)))
	if q == 0 {
		goto n
	}
	ae = q & -1048576
	dm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if dm != 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	dn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)+8))))
	if dn == 0 {
		goto n
	}
	do = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(do)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto n
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+16)))
	if dp == 1 {
		goto aY
	}
aZ:
	du = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, du, q, dw)
	a = m.M
	b = m.StepsLeft
n:
	aI = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI
	if aI == 0 {
		goto D
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI&-1048576)))
	if aJ == 0 {
		goto D
	}
	if q != 0 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Q
	m.StepsLeft = b - 1
	Fn1422(m, aJ, aJ+128, B+8, 20)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = B + 16
E:
	aQ = P
	goto C
al:
	if 3 <= uint32(l3) {
		goto as
	}
	bq = 3
	m.StepsLeft = b - 1
	dk = Fn7457(m, l0, c+44, c+8, 8637704, base.I32_extend8_s(l3), int32(base.Ui32(int32(65538))>>(uint(l3<<(uint(bq)%32)&16777208)%32))&bq, 25524812)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if dk != 0 {
		goto aV
	}
	bt = br
	bu = bs
	goto am
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	U = i - -64
	dP = m.G0
	D = dP - 16
	m.G0 = D
	s = *(*int32)(unsafe.Add(a, uint32(U)))
	if s == 0 {
		goto o
	}
	ag = s & -1048576
	dQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dQ != 0 {
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	dR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)+8))))
	if dR == 0 {
		goto o
	}
	dS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(dS)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto o
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+16)))
	if dT == 1 {
		goto a2
	}
a3:
	dY = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, dY, s, d0)
	a = m.M
	b = m.StepsLeft
o:
	aO = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aO
	if aO == 0 {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO&-1048576)))
	if aP == 0 {
		goto F
	}
	if s != 0 {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = U
	m.StepsLeft = b - 1
	Fn1422(m, aP, aP+128, D+8, 20)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = D + 16
	goto E
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	S = f + 996
	dA = m.G0
	C = dA - 16
	m.G0 = C
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	if r == 0 {
		goto p
	}
	af = r & -1048576
	dB = *(*int32)(unsafe.Add(a, uint32(af)))
	if dB != 0 {
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, uint32(af)+32))
	dC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)+8))))
	if dC == 0 {
		goto p
	}
	dD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(dD)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto p
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+16)))
	if dE == 1 {
		goto a6
	}
a7:
	dJ = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK<<2)+uint32(_consts[14])))
	m.StepsLeft = b - 1
	Fn3508(m, dJ, r, dL)
	a = m.M
	b = m.StepsLeft
p:
	aL = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aL
	if aL == 0 {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL&-1048576)))
	if aM == 0 {
		goto G
	}
	if r != 0 {
		goto a8
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = S
	m.StepsLeft = b - 1
	Fn1422(m, aM, aM+128, C+8, 20)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = C + 16
	goto E
aY:
	dq = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+68))
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds+172)))
	if dr != dt {
		goto n
	}
	goto aZ
D:
	if q == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if R == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Q
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(R)+273)))
	if dy != 1 {
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(R)+156))
	if Q == dz {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn1413(m, R+128, B+12)
	a = m.M
	b = m.StepsLeft
	goto f
a0:
	dx = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if dx != 0 {
		goto f
	}
	goto a1
ba:
	*(*int32)(unsafe.Add(a, uint32(R)+156)) = 0
	goto f
a6:
	dF = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+68))
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH+172)))
	if dG != dI {
		goto p
	}
	goto a7
G:
	if r == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if T == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = S
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(T)+273)))
	if dN != 1 {
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(T)+156))
	if S == dO {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn1413(m, T+128, C+12)
	a = m.M
	b = m.StepsLeft
	goto h
a8:
	dM = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if dM != 0 {
		goto h
	}
	goto a9
bb:
	*(*int32)(unsafe.Add(a, uint32(T)+156)) = 0
	goto h
a2:
	dU = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+68))
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW+172)))
	if dV != dX {
		goto o
	}
	goto a3
F:
	if s == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if V == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = U
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+273)))
	if d2 != 1 {
		goto g
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(V)+156))
	if U == d3 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn1413(m, V+128, D+12)
	a = m.M
	b = m.StepsLeft
	goto g
a4:
	d1 = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if d1 != 0 {
		goto g
	}
	goto a5
bc:
	*(*int32)(unsafe.Add(a, uint32(V)+156)) = 0
	goto g
}
func Fn7468(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, N, g, O, P, Q, R, h, S, i, T, U, V, W, j int32
	var X, k, Y, Z, aa, ab, l, ac, n, ad, ae, af, ag, o, ah, p int32
	var ai, aj, ak, al, q, am, r, an, ao, ap, aq, s, ar, t, as, at int32
	var au, av, u, aw, v, ax, ay, az, aA, w, aB, x, aC, aD, aE, aF int32
	var y, aG, z, aH, aI, aJ, aK, d, aL, A, aM, aN, aO, e, aP, aQ int32
	var B, C, D, E, F, G, H, I, J, K, L int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = P, Q, U, V, Z, aa, ae, af, aj, ak, ao, ap, at, au, ay, az
	_, _, _, _, _, _ = aD, aE, aI, aJ, aN, aO
	c = l1 & -1048576
	B = *(*int64)(unsafe.Add(a, uint32(l1+32)))
	if B&-4294967296 == -523986010112 {
	} else {
		f = base.I32_wrap_i64(B)
		if f == 0 {
		} else {
			N = *(*int32)(unsafe.Add(a, uint32(c)))
			if N == 0 {
				g = *(*int32)(unsafe.Add(a, uint32(c)+32))
				O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if O == 5 {
					P = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g)+56)), base.Ui32(int32(972))))
				} else {
				}
				Q = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g)+48)), base.Ui32(int32(972))))
			} else {
			}
			m.StepsLeft = b - 1
			R = Fn2210(m, f)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1062(m, R)
			a = m.M
			b = m.StepsLeft
		}
	}
	C = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if C&-4294967296 == -523986010112 {
	} else {
		h = base.I32_wrap_i64(C)
		if h == 0 {
		} else {
			S = *(*int32)(unsafe.Add(a, uint32(c)))
			if S == 0 {
				i = *(*int32)(unsafe.Add(a, uint32(c)+32))
				T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if T == 5 {
					U = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i)+56)), base.Ui32(int32(972))))
				} else {
				}
				V = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(int32(972))))
			} else {
			}
			m.StepsLeft = b - 1
			W = Fn2210(m, h)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1062(m, W)
			a = m.M
			b = m.StepsLeft
		}
	}
	D = *(*int64)(unsafe.Add(a, uint32(l1+48)))
	if D&-4294967296 == -523986010112 {
	} else {
		j = base.I32_wrap_i64(D)
		if j == 0 {
		} else {
			X = *(*int32)(unsafe.Add(a, uint32(c)))
			if X == 0 {
				k = *(*int32)(unsafe.Add(a, uint32(c)+32))
				Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if Y == 5 {
					Z = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k)+56)), base.Ui32(int32(972))))
				} else {
				}
				aa = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k)+48)), base.Ui32(int32(972))))
			} else {
			}
			m.StepsLeft = b - 1
			ab = Fn2210(m, j)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1062(m, ab)
			a = m.M
			b = m.StepsLeft
		}
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1+56)))
	if E&-4294967296 == -523986010112 {
	} else {
		l = base.I32_wrap_i64(E)
		if l == 0 {
		} else {
			ac = *(*int32)(unsafe.Add(a, uint32(c)))
			if ac == 0 {
				n = *(*int32)(unsafe.Add(a, uint32(c)+32))
				ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if ad == 5 {
					ae = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n)+56)), base.Ui32(int32(972))))
				} else {
				}
				af = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n)+48)), base.Ui32(int32(972))))
			} else {
			}
			m.StepsLeft = b - 1
			ag = Fn2210(m, l)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1062(m, ag)
			a = m.M
			b = m.StepsLeft
		}
	}
	F = *(*int64)(unsafe.Add(a, uint32(l1 - -64)))
	if F&-4294967296 == -523986010112 {
	} else {
		o = base.I32_wrap_i64(F)
		if o == 0 {
		} else {
			ah = *(*int32)(unsafe.Add(a, uint32(c)))
			if ah == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(c)+32))
				ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if ai == 5 {
					aj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+56)), base.Ui32(int32(972))))
				} else {
				}
				ak = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+48)), base.Ui32(int32(972))))
			} else {
			}
			m.StepsLeft = b - 1
			al = Fn2210(m, o)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1062(m, al)
			a = m.M
			b = m.StepsLeft
		}
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1+72)))
	if G&-4294967296 == -523986010112 {
	} else {
		q = base.I32_wrap_i64(G)
		if q == 0 {
		} else {
			am = *(*int32)(unsafe.Add(a, uint32(c)))
			if am == 0 {
				r = *(*int32)(unsafe.Add(a, uint32(c)+32))
				an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if an == 5 {
					ao = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r)+56)), base.Ui32(int32(972))))
				} else {
				}
				ap = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r)+48)), base.Ui32(int32(972))))
			} else {
			}
			m.StepsLeft = b - 1
			aq = Fn2210(m, q)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1062(m, aq)
			a = m.M
			b = m.StepsLeft
		}
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1+80)))
	if H&-4294967296 == -523986010112 {
	} else {
		s = base.I32_wrap_i64(H)
		if s == 0 {
		} else {
			ar = *(*int32)(unsafe.Add(a, uint32(c)))
			if ar == 0 {
				t = *(*int32)(unsafe.Add(a, uint32(c)+32))
				as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if as == 5 {
					at = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(t)+56)), base.Ui32(int32(972))))
				} else {
				}
				au = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(t)+48)), base.Ui32(int32(972))))
			} else {
			}
			m.StepsLeft = b - 1
			av = Fn2210(m, s)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1062(m, av)
			a = m.M
			b = m.StepsLeft
		}
	}
	I = *(*int64)(unsafe.Add(a, uint32(l1+88)))
	if I&-4294967296 == -523986010112 {
	} else {
		u = base.I32_wrap_i64(I)
		if u == 0 {
		} else {
			aw = *(*int32)(unsafe.Add(a, uint32(c)))
			if aw == 0 {
				v = *(*int32)(unsafe.Add(a, uint32(c)+32))
				ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if ax == 5 {
					ay = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(v)+56)), base.Ui32(int32(972))))
				} else {
				}
				az = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(v)+48)), base.Ui32(int32(972))))
			} else {
			}
			m.StepsLeft = b - 1
			aA = Fn2210(m, u)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1062(m, aA)
			a = m.M
			b = m.StepsLeft
		}
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1+96)))
	if J&-4294967296 == -523986010112 {
	} else {
		w = base.I32_wrap_i64(J)
		if w == 0 {
		} else {
			aB = *(*int32)(unsafe.Add(a, uint32(c)))
			if aB == 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)+32))
				aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if aC == 5 {
					aD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(x)+56)), base.Ui32(int32(972))))
				} else {
				}
				aE = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(x)+48)), base.Ui32(int32(972))))
			} else {
			}
			m.StepsLeft = b - 1
			aF = Fn2210(m, w)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1062(m, aF)
			a = m.M
			b = m.StepsLeft
		}
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1+104)))
	if K&-4294967296 == -523986010112 {
	} else {
		y = base.I32_wrap_i64(K)
		if y == 0 {
		} else {
			aG = *(*int32)(unsafe.Add(a, uint32(c)))
			if aG == 0 {
				z = *(*int32)(unsafe.Add(a, uint32(c)+32))
				aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if aH == 5 {
					aI = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(z)+56)), base.Ui32(int32(972))))
				} else {
				}
				aJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(z)+48)), base.Ui32(int32(972))))
			} else {
			}
			m.StepsLeft = b - 1
			aK = Fn2210(m, y)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			Fn1062(m, aK)
			a = m.M
			b = m.StepsLeft
		}
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1+112)))
	if L&-4294967296 == -523986010112 {
	} else {
		d = base.I32_wrap_i64(L)
		if d == 0 {
		} else {
			aL = *(*int32)(unsafe.Add(a, uint32(c)))
			if aL == 0 {
				A = *(*int32)(unsafe.Add(a, uint32(c)+32))
				aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				if aM == 5 {
					aN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(A)+56)), base.Ui32(int32(24))))
				} else {
				}
				aO = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(A)+48)), base.Ui32(int32(24))))
			} else {
			}
			e = *(*int32)(unsafe.Add(a, uint32(d)))
			if e != 0 {
				aP = *(*int32)(unsafe.Add(a, uint32(e)))
				aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
				m.StepsLeft = b - 1
				m.T0[aQ].(func(*base.Module, int32))(m, e)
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
	m.StepsLeft = b
	return
}
func Fn7571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var S, b, T, y, U, V, r, s, z, t, W, i, d, X, u, A int32
	var Y, B, f, j, C, k, D, v, Z, E, F, g, aa, ab, G, l int32
	var n, ac, H, ad, ae, w, h, af, ag, I, ah, J, ai, aj, ak, al int32
	var K, am, an int32
	var x, ao, p, L, N, O, P, Q, ap int64
	var e, R, aq, ar, q, o float64
	S = m.G0
	b = S - 32
	m.G0 = b
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 52
	T = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	y = b + 8
	if x&-4294967296 == -498216206336 {
		goto h
	}
	p = x
i:
	L = p & -4294967296
	if L == -493921239040 {
		goto a
	}
	if L != -489626271744 {
		goto j
	}
	s = base.I32_wrap_i64(p)
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if z&16 == 0 {
		goto k
	}
	i = z
	d = s
l:
	if i&2048 != 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i&64 != 0 {
		goto n
	}
	u = X
o:
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&1024 != 0 {
		goto p
	}
	m.StepsLeft = c - 1
	ar = Fn1803(m, u, A)
	a = m.M
	c = m.StepsLeft
	q = ar
q:
	if base.F64_eq(q, q) != 0 {
		o = q
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 9221120237041090560
a:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ap
	K = 1
r:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	m.G0 = b + 32
	m.StepsLeft = c
	return K
b:
	K = 0
	goto r
h:
	m.StepsLeft = c - 1
	U = Fn6869(m, l0, 4, y)
	a = m.M
	c = m.StepsLeft
	if U == 0 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+8))
	p = ao
	goto i
s:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	goto b
j:
	if uint64(p) < 18446743536838639616 {
		goto a
	}
	m.StepsLeft = c - 1
	V = Fn1672(m, l0, y, b+16)
	a = m.M
	c = m.StepsLeft
	if V == 0 {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+16))
	N = base.I64_reinterpret_f64(e)
	O = N & 9223372036854775807
	P = 9218868437227405312
	r = 0
	if base.B2i32(N == int64(-9223372036854775807-1))|base.B2i32(O == P)|base.B2i32(uint64(P) < uint64(O))|base.B2i32(base.F64_ge(e, float64(-2.147483648e+09)) == r)|(base.B2i32(base.F64_le(e, float64(2.147483647e+09)) == r)|base.F64_ne(e, base.F64_trunc(e))) == r {
		goto t
	}
	if base.F64_ne(e, e) != 0 {
		goto u
	}
	R = e
v:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = R
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(e)) | -541165879296
	goto a
u:
	R = math.Float64frombits(uint64(0x7ff8000000000000))
	goto v
k:
	m.StepsLeft = c - 1
	t = Fn5955(m, s, l0)
	a = m.M
	c = m.StepsLeft
	if t == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	i = W
	d = t
	goto l
e:
	Q = base.I64_reinterpret_f64(o) & 9223372036854775807
	if base.B2i32(Q != 0)&base.B2i32(Q != 9218868437227405312) == 0 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&64 != 0 {
		goto x
	}
	f = Y
y:
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&1024 != 0 {
		goto z
	}
	G = f + j<<1
	if j == 0 {
		h = f
		goto c
	}
	l = f
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if uint32(n) <= 127 {
		goto B
	}
	if n == 160 {
		goto f
	}
	H = 6
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(H)%32)))+uint32(_consts[83]))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n&63|ad<<(uint(H)%32))+uint32(_consts[84]))))
	if ae != 1 {
		h = l
		goto c
	}
f:
	w = l + 2
	if uint32(w) < uint32(G) {
		l = w
		goto A
	}
	h = w
c:
	if G-h < 3 {
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if af != 48 {
		goto a
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	switch ag - 66 {
	case 0, 13, 22, 32, 45, 54:
		goto g
	default:
		goto a
	}
m:
	o = base.F64_convert_i32_u(int32(uint32(i) >> 16))
	goto e
n:
	u = d + 8
	goto o
p:
	m.StepsLeft = c - 1
	aq = Fn1801(m, u, A)
	a = m.M
	c = m.StepsLeft
	q = aq
	goto q
w:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = o
	goto a
x:
	f = d + 8
	goto y
g:
	if base.F64_lt(o, float64(9.007199254740992e+15)) != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	I = 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + I
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	m.StepsLeft = c - 1
	J = Fn5386(m, l0, b+I)
	a = m.M
	c = m.StepsLeft
	if J&1 != 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(J) | -493921239040
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	goto a
z:
	C = f + j
	if j == 0 {
		g = f
		goto d
	}
	k = f
	D = j
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if 0 <= v {
		goto E
	}
	if v != -96 {
		g = k
		goto d
	}
F:
	E = 1
	F = D - E
	if F != 0 {
		k = k + E
		D = F
		goto D
	}
	g = C
d:
	if C-g < 2 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aa != 48 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	switch ab - 66 {
	case 0, 13, 22, 32, 45, 54:
		goto g
	default:
		goto a
	}
E:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[85]))))
	if Z != 0 {
		goto F
	}
	g = k
	goto d
B:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[85]))))
	if ac != 0 {
		goto f
	}
	h = l
	goto c
C:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = o
	goto a
}
func Fn8260(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, f, b, aC, aD, bp, bq, br, bs, bt, ag, aE, aF, bu, ah, P int32
	var aG, bv, bw, bx, by, bz, bA, z, ai, Q, bB, aj, A, aH, aI, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, aJ, bP, bQ, l int32
	var n, r, B, C, D, E, ak, al, am, an, ao, ap, aq, F, aK, bR int32
	var R, aL, g, aM, bS, h, S, s, t, ar, bT, as, bU, G, bV, at int32
	var aN, bW, bX, bY, aO, aP, aQ, aR, au, aS, aT, bZ, b0, aU, aV, b1 int32
	var b2, b3, b4, b5, aW, b6, H, I, T, U, V, W, X, Y, b7, b8 int32
	var aX, av, e, aY, o, u, J, aw, Z, b9, K, aZ, ax, ca, p, L int32
	var a0, aa, a1, a2, v, ab, a3, a4, ay, w, a5, x, cb, az, ac, ad int32
	var a6, N, a7, a8, a9, ba, q, y, bb, cc, bc, bd, O, cd, ce, cf int32
	var cg, be, ae, aA, af, bf, bg, i, bh, ch, ci, bi int32
	var bj, bk, cj, bl, bm, bn, j, bo, k, ck, aB int64
	d = 0
	bj = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	aC = f + -56
	m.StepsLeft = c - 1
	Fn8313(m, aC, l1)
	a = m.M
	c = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aD == d {
		goto v
	}
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aD
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return
e:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bh
	goto b
x:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aV
	goto b
y:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aI
	goto b
z:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aG
	goto b
v:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bs = 116
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bs)
	bt = 21536
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bt)
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = ag + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aE) <= uint32(aF) {
		goto A
	}
B:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 796
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aE
	m.StepsLeft = c - 1
	Fn8314(m, f+-56, l1)
	a = m.M
	c = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aG != 0 {
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	by = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = z + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(Q) < uint32(ai) {
		l = z
		n = Q
		r = ai
		B = d
		C = d
		D = d
		E = d
		ak = d
		al = d
		am = d
		an = d
		ao = d
		ap = d
		aq = d
		F = 0
		goto l
	}
	if uint32(Q) <= uint32(z) {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bB+z))))
	switch aj - 43 {
	case 0:
		goto D
	case 1:
		goto m
	case 2:
		goto E
	default:
	}
	if aj == 90 {
		A = f + -56
		goto f
	}
	if aj != 122 {
		goto m
	}
	A = f + -55
f:
	aH = f + -56
	if A-aH == 4 {
		l = z
		n = Q
		r = ai
		B = d
		C = d
		D = d
		E = d
		ak = d
		al = d
		am = d
		an = d
		ao = d
		ap = d
		aq = d
		F = 0
		goto l
	}
	m.StepsLeft = c - 1
	Fn8315(m, aH, l1, 0)
	a = m.M
	c = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aI != 0 {
		goto y
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+29)))
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(bC)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(bD)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	l = aJ
	n = bP
	r = aJ + 1
	B = bK
	C = bL
	D = bM
	E = bN
	ak = bE
	al = bF
	am = bG
	an = bH
	ao = bI
	ap = bJ
	aq = bO
	F = bQ
l:
	if uint32(n) < uint32(r) {
		H = l
		I = n
		T = r
		U = B
		V = C
		W = D
		X = E
		Y = F
		goto h
	}
	if uint32(n) <= uint32(l) {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aK+l))))
	if bR != 91 {
		H = l
		I = n
		T = r
		U = B
		V = C
		W = D
		X = E
		Y = F
		goto h
	}
	R = l + 1
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if R != n {
		goto G
	}
H:
	g = f + -56
	aM = 0
	bS = m.G0
	h = bS - 16
	m.G0 = h
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = S + 1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(s) <= uint32(t) {
		goto I
	}
J:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(g))) = bk
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 3345779523584
i:
	m.G0 = h + 16
	aV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aV != 0 {
		goto x
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = aW
	I = b6
	T = aW + 1
	U = b5
	V = b4
	W = b3
	X = b2
	Y = b1
h:
	if uint32(I) < uint32(T) {
		aB = bj
		goto n
	}
	if uint32(I) <= uint32(H) {
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+H))))
	if b8 != 91 {
		aB = bj
		goto n
	}
	aX = f + -56
	av = 0
	j = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aY+1) <= uint32(e) {
		goto K
	}
	bo = j
L:
	i = 0
	k = bo
a:
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(aX))) = k
	bh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bh != 0 {
		goto w
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aB = ck
n:
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bw
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(l0))) = br
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+57)) = uint16(ch)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+59)) = uint8(ci)
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bi
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(bi)
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = aB
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = U
	goto b
A:
	if uint32(aF) <= uint32(ag) {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bu+ag))))
	if ah == 32 {
		P = aC
		goto j
	}
	if ah == 84 {
		P = f + -55
		goto j
	}
	if ah != 116 {
		P = f + -53
		goto j
	}
	P = f + -54
j:
	if P-(f+-56) != 3 {
		goto C
	}
	goto B
E:
	A = f + -53
	goto f
D:
	A = f + -54
	goto f
m:
	A = f + -52
	goto f
G:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(R+aK))))
	if aL == 61 {
		H = l
		I = n
		T = r
		U = B
		V = C
		W = D
		X = E
		Y = F
		goto h
	}
	if aL != 93 {
		R = R + 1
		goto F
	}
	goto H
g:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	as = S + 2
	if uint32(t) < uint32(as) {
		G = s
		goto o
	}
	if uint32(t) <= uint32(s) {
		goto g
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(s+ar))))
	if bU != 33 {
		G = s
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = as
	G = as
o:
	if uint32(t) < uint32(G+1) {
		goto p
	}
	if uint32(t) <= uint32(G) {
		goto g
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(G+ar))))
	switch bV - 43 {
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
	Fn8249(m, h, l1)
	a = m.M
	c = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aN != 0 {
		aU = aN
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = bW
	aQ = bX
	bl = 0
	aR = bY
O:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = au + 1
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aS) <= uint32(aT) {
		goto P
	}
Q:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(g))) = bm
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 3350074490880
	goto i
I:
	if uint32(t) <= uint32(S) {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ar+S))))
	if bT == 91 {
		goto M
	}
	goto J
r:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(g))) = bn
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aU
	goto i
p:
	m.StepsLeft = c - 1
	Fn8250(m, h, l1)
	a = m.M
	c = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aO != 0 {
		aU = aO
		goto r
	}
	cj = *(*int64)(unsafe.Add(a, uint32(h)))
	aP = aM
	aQ = aM
	bl = cj
	aR = 0
	goto O
N:
	at = h + 1
	goto q
R:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	goto i
P:
	if uint32(aT) <= uint32(au) {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+au))))
	if b0 == 93 {
		goto R
	}
	goto Q
c:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
K:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = aY
	J = av
	aw = av
	Z = av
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
	bo = base.I64_extend_i32_u(bg) | base.I64_extend_i32_u(bf)<<32
	goto L
s:
	goto U
k:
	if uint32(q+2) <= uint32(e) {
		u = y
		J = ae
		aw = aA
		Z = af
		goto S
	}
	bf = ae
	bg = af
	goto s
V:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
T:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(u+o))))
	if b9 != 91 {
		bf = J
		bg = Z
		goto s
	}
	if uint32(e) <= uint32(u) {
		goto W
	}
	K = u + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	aZ = 0
	ax = u + 2
	if uint32(e) < uint32(ax) {
		p = K
		L = aZ
		goto t
	}
	if uint32(e) <= uint32(K) {
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(K+o))))
	if ca != 33 {
		p = K
		L = aZ
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ax
	p = ax
	L = 1
t:
	a0 = 790
	aa = p + 1
	if uint32(e) < uint32(aa) {
		i = a0
		k = j
		goto a
	}
	if uint32(e) <= uint32(p) {
		goto c
	}
	a1 = p + o
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if base.B2i32(a2 != 95)&base.B2i32(25 < uint32((a2-97)&255)) != 0 {
		i = a0
		k = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
	if uint32(e) < uint32(p+2) {
		w = aa
		goto u
	}
	v = aa
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) <= uint32(v) {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(v+o))))
	a3 = 255
	a4 = 0
	if base.B2i32(base.B2i32(uint32((ab-97)&a3) < 26)|base.B2i32(uint32((ab-48)&a3) < 10)|base.B2i32(ab == 95) == a4)&base.B2i32(ab != 45) == a4 {
		goto Y
	}
	w = v
u:
	a5 = 794
	x = w + 1
	if uint32(e) < uint32(x) {
		i = a5
		k = j
		goto a
	}
	if uint32(e) <= uint32(w) {
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(w+o))))
	if cb != 61 {
		i = a5
		k = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	az = 791
	if uint32(e) <= uint32(x) {
		i = az
		k = j
		goto a
	}
	ac = w - p
	ad = x
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a6 = e - ad
	N = 0
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(N+(ad+o)))))
	a8 = 255
	if base.B2i32(10 <= uint32((a7-48)&a8))&base.B2i32(25 < uint32((a7&-33-65)&a8)) != 0 {
		goto ab
	}
	a9 = N + 1
	if a6 != a9 {
		N = a9
		goto aa
	}
	ba = a6
	q = e
ac:
	if ba == 0 {
		i = az
		k = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	y = q + 1
	if uint32(e) < uint32(y) {
		goto ad
	}
	if uint32(e) <= uint32(q) {
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(q+o))))
	if bb != 45 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	if uint32(y) < uint32(e) {
		ad = y
		goto Z
	}
	i = az
	k = j
	goto a
W:
	i = 792
	k = j
	goto a
Y:
	ay = v + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ay
	if uint32(v+2) <= uint32(e) {
		v = ay
		goto X
	}
	w = ay
	goto u
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	cc = base.B2i32(ac == -1)
	bc = e - p
	if base.B2i32(cc == 0)&base.B2i32(uint32(bc) < uint32(ac)) != 0 {
		goto V
	}
	if ac == -1 {
		goto ag
	}
	bd = ac
ah:
	if bd != 4 {
		goto d
	}
	if o != 0 {
		goto ai
	}
	O = 1
aj:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cd != 117 {
		goto d
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if ce != 45 {
		goto d
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if cf != 99 {
		goto d
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(O)+3)))
	if cg != 97 {
		goto d
	}
	if J == 0 {
		goto ak
	}
	be = 0
	if (L|aw)&1 == be {
		ae = J
		aA = be
		af = Z
		goto k
	}
al:
	i = 795
	k = j
	goto a
ab:
	ba = N
	q = ad + N
	goto ac
ad:
	i = 793
	k = j
	goto a
ae:
	if bb == 93 {
		goto af
	}
	i = 793
	k = j
	goto a
d:
	if L == 0 {
		ae = J
		aA = aw
		af = Z
		goto k
	}
	goto al
ag:
	bd = bc
	goto ah
ai:
	O = a1
	goto aj
ak:
	ae = q - x
	aA = L
	af = x
	goto k
}
func Fn8340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, O, b, P, h, Q, t, R, S, u, T, j, U, v, V, w int32
	var x, W, y, z, A, X, Y, Z, B, aa, l, C, ab, D, ac, E int32
	var f, i, d, F, g, G, ad, ae, H, n, o, p, I, af, ag, ah int32
	var ai, aj, ak, al, q, J, K, k, am, an int32
	var ao, ap, aq, L, N, ar, as, at, r int64
	var au, e, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI float64
	var aJ, aK, aL, aM, aN, aO float64
	s = 0
	O = m.G0
	b = O - 240
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(P-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 25536176
	ao = int64(*(*int8)(unsafe.Add(a, uint32(h+40))))
	au = *(*float64)(unsafe.Add(a, uint32(h+16)))
	ap = *(*int64)(unsafe.Add(a, uint32(h+24)))
	aq = *(*int64)(unsafe.Add(a, uint32(h+32)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 168 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*uint32)(unsafe.Add(a, uint32(b)+200)) = uint32(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Q
	*(*uint32)(unsafe.Add(a, uint32(b)+192)) = uint32(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_trunc_sat_f64_s(au)
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao&4294967295 | -541165879296
	t = b + 88
	base.MemoryFill(m, t, s, int32(80))
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if S != 0 {
		goto h
	}
	u = 8637704
i:
	m.StepsLeft = c - 1
	T = Fn7833(m, l0, u, t)
	a = m.M
	c = m.StepsLeft
	if T == 0 {
		k = s
		goto b
	}
	if l1 != 0 {
		goto j
	}
k:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(U) < 2 {
		l = j
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int64)(unsafe.Add(a, uint32(v)+8))
	N = L & -4294967296
	if N == -523986010112 {
		l = 0
		goto d
	}
	if N != -498216206336 {
		goto l
	}
	y = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	z = base.I32_wrap_i64(L)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	if z == 0 {
		J = y
		K = A
		goto e
	}
	m.StepsLeft = c - 1
	X = Fn8036(m, l0, b+40, b+84)
	a = m.M
	c = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	B = 0
	if X == B {
		k = B
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	l = aa
d:
	aF = *(*float64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_trunc_sat_f64_s(aF)
	aG = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_trunc_sat_f64_s(aG)
	aH = *(*float64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_trunc_sat_f64_s(aH)
	aI = *(*float64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_trunc_sat_f64_s(aI)
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+120))
	aK = *(*float64)(unsafe.Add(a, uint32(b)+128))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+136))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+144))
	aN = *(*float64)(unsafe.Add(a, uint32(b)+152))
	aO = *(*float64)(unsafe.Add(a, uint32(b)+160))
	m.StepsLeft = c - 1
	Fn7823(m, b - -64, aJ, aK, aL, aM, aN, aO)
	a = m.M
	c = m.StepsLeft
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	m.StepsLeft = c - 1
	ab = Fn8308(m, l0, b+184, b+32, l, b+16)
	a = m.M
	c = m.StepsLeft
	if ab == C {
		q = j
		goto f
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = D
	ac = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+232)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	E = b + 224
	m.StepsLeft = c - 1
	f = Fn6851(m, l0, 25542440, 8637760, E)
	a = m.M
	c = m.StepsLeft
	if f == D {
		q = j
		goto f
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*float64)(unsafe.Add(a, uint32(f+16))) = base.F64_convert_i64_s(ar)
	as = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	*(*int64)(unsafe.Add(a, uint32(f+24))) = as | -541165879296
	at = int64(*(*uint32)(unsafe.Add(a, uint32(b)+200)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at | -498216206336
	i = 2
	r = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(f+32))) = r
	if uint64(r) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)&-1048576)))
	if d == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if F != f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(i) < uint32(g) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+196))
	H = ae + g
	if uint32(H) < uint32(i) {
		goto c
	}
	n = 3
	o = H
n:
	if uint32(i) < uint32(g) {
		goto o
	}
	p = g
p:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = p
	if uint32(n) < uint32(o) {
		goto q
	}
	I = n
r:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = I - p
s:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(b)+208)))
	*(*int64)(unsafe.Add(a, uint32(f+40))) = base.I64_extend_i32_u(ak) | -539018395648
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(al-16))) = base.I64_extend_i32_u(f) | -498216206336
	q = 1
f:
	k = q
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+172))
	an = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	m.G0 = b + 240
	m.StepsLeft = c
	return k
h:
	u = R
	goto i
j:
	e = float64(0)
	av = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_sub(e, av)
	aw = *(*float64)(unsafe.Add(a, uint32(b)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+152)) = base.F64_sub(e, aw)
	ax = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_sub(e, ax)
	ay = *(*float64)(unsafe.Add(a, uint32(b)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+136)) = base.F64_sub(e, ay)
	az = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_sub(e, az)
	aA = *(*float64)(unsafe.Add(a, uint32(b)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+120)) = base.F64_sub(e, aA)
	aB = *(*float64)(unsafe.Add(a, uint32(b)+112))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_sub(e, aB)
	aC = *(*float64)(unsafe.Add(a, uint32(b)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = base.F64_sub(e, aC)
	aD = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_sub(e, aD)
	aE = *(*float64)(unsafe.Add(a, uint32(b)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = base.F64_sub(e, aE)
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	k = 0
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	m.StepsLeft = c - 1
	V = Fn6542(m, l0, v+8, b+224)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	if l1 != 0 {
		goto t
	}
	w = 8531878
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	if x != 0 {
		goto v
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = l0 + 12
	K = W
	goto e
t:
	w = 8430072
	goto u
v:
	m.StepsLeft = c - 1
	Fn1062(m, x)
	a = m.M
	c = m.StepsLeft
	goto w
x:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto s
c:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if af != 1 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if ag != 0 {
		goto a
	}
	if F != 0 {
		goto y
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = f
	ai = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(ai) < uint32(aj) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto a
m:
	G = 3
	if uint32(G) < uint32(g) {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+196))
	n = G
	o = ad + g
	goto n
o:
	p = i
	goto p
q:
	I = o
	goto r
y:
	m.StepsLeft = c - 1
	ah = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if ah == 0 {
		goto x
	}
	goto g
	goto g
}
func Fn8612(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, e, n, T, J, f, o, U, K, g, p, V, L, h, q int32
	var W, N, i, r, X, O, j, s, Y, P, k, t, Z, Q, l, u int32
	var aa, R, c, v, ab, S, d, w, ac, ad int32
	var x, y, z, A, B, C, D, E, F, G int64
	H = *(*int32)(unsafe.Add(a, _consts[86]))
	if H != 0 {
		goto l
	}
m:
	I = 0
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(I)
	e = *(*int32)(unsafe.Add(a, _consts[88]))
	if e == I {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if n != 0 {
		goto n
	}
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if T != 0 {
		goto p
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = -1
d:
	J = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = J
	f = *(*int32)(unsafe.Add(a, _consts[89]))
	if f == J {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if o != 0 {
		goto q
	}
r:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if U != 0 {
		goto s
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(f))) = y
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -1
e:
	K = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = K
	g = *(*int32)(unsafe.Add(a, _consts[90]))
	if g == K {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if p != 0 {
		goto t
	}
u:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if V != 0 {
		goto v
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(g))) = z
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = -1
f:
	L = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = L
	h = *(*int32)(unsafe.Add(a, _consts[91]))
	if h == L {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q != 0 {
		goto w
	}
x:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if W != 0 {
		goto y
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = -1
g:
	N = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = N
	i = *(*int32)(unsafe.Add(a, _consts[92]))
	if i == N {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if r != 0 {
		goto z
	}
A:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if X != 0 {
		goto B
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(i))) = B
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = -1
h:
	O = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = O
	j = *(*int32)(unsafe.Add(a, _consts[93]))
	if j == O {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if s != 0 {
		goto C
	}
D:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if Y != 0 {
		goto E
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(j))) = C
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = -1
i:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[93])) = P
	k = *(*int32)(unsafe.Add(a, _consts[94]))
	if k == P {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if t != 0 {
		goto F
	}
G:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if Z != 0 {
		goto H
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(k))) = D
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = -1
j:
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = Q
	l = *(*int32)(unsafe.Add(a, _consts[95]))
	if l == Q {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if u != 0 {
		goto I
	}
J:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if aa != 0 {
		goto K
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l))) = E
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = -1
k:
	R = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = R
	c = *(*int32)(unsafe.Add(a, _consts[96]))
	if c == R {
		goto a
	}
	if c == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if v != 0 {
		goto L
	}
M:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ab != 0 {
		goto N
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
b:
	S = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = S
	d = *(*int32)(unsafe.Add(a, _consts[97]))
	if d == S {
		goto a
	}
	if d == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if w != 0 {
		goto O
	}
P:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if ac != 0 {
		goto Q
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(d))) = G
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
c:
	*(*int32)(unsafe.Add(a, _consts[97])) = 0
a:
	ad = 0
	*(*uint8)(unsafe.Add(a, _consts[98])) = uint8(ad)
	m.StepsLeft = b
	return 1
l:
	m.StepsLeft = b - 1
	Fn8591(m, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[86])) = 0
	goto m
n:
	if n != 25542640 {
		goto R
	}
S:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto o
R:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto S
p:
	if e == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto d
q:
	if o != 25542640 {
		goto T
	}
U:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto r
T:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto U
s:
	if f == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto e
t:
	if p != 25542640 {
		goto V
	}
W:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	goto u
V:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto W
v:
	if g == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto f
w:
	if q != 25542640 {
		goto X
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	goto x
X:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto Y
y:
	if h == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto g
z:
	if r != 25542640 {
		goto Z
	}
aa:
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	goto A
Z:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto aa
B:
	if i == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto h
C:
	if s != 25542640 {
		goto ab
	}
ac:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	goto D
ab:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto ac
E:
	if j == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto i
F:
	if t != 25542640 {
		goto ad
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	goto G
ad:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto ae
H:
	if k == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto j
I:
	if u != 25542640 {
		goto af
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	goto J
af:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto ag
K:
	if l == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto k
L:
	if v != 25542640 {
		goto ah
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto M
ah:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto ai
N:
	if c == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
O:
	if w != 25542640 {
		goto aj
	}
ak:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto P
aj:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto ak
Q:
	if d == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn8702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aU, l, aV, aW, B, G, aX, aY, aa, aZ, a0, H, a1, C, x int32
	var z, ab, I, ac, J, ad, E, K, L, N, ae, af, a2, O, P, a3 int32
	var ag, d, ah, a4, n, ai, a5, a6, a7, a8, a9, ba, bb, aj, bc, g int32
	var bd, be, bf, o, ak, bg, bh, bi, bj, bk, bl, bm, al, bn, Q, e int32
	var bo, p, am, bp, bq, br, bs, bt, bu, bv, an, bw, h, bx, by, bz int32
	var q, ao, bA, bB, bC, bD, bE, bF, bG, ap, bH, R, aq, S, bI, ar int32
	var as, f, bJ, r, at, bK, bL, bM, bN, bO, bP, bQ, au, bR, i, bS int32
	var bT, bU, s, av, bV, bW, bX, bY, bZ, b0, b1, aw, b2, ax, T, ay int32
	var b3, F, b4, az, b5, aA, b6, b7, b8, y, aB, U, aC, aD, A, V int32
	var aE, W, b9, X, aF, w, aG, aH, k, ca, t, aI, cb, cc, cd, ce int32
	var cf, cg, ch, aJ, ci, aK, c, cj, u, aL, ck, cl, cm, cn, co, cp int32
	var cq, aM, cr, j, cs, v, aN, ct, cu, cv, cw, cx, cy, cz, aO, cA int32
	var Y, aP, aQ, Z, aR, cB, aS, cC, aT, cD, cE, cF, cG int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aW, a1, a6, a9, bc, be, bh, bk, bn, bq, bt, bw, by, bB, bE, bH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bL, bO, bR, bT, bW, bZ, b2, b5, cc, cf, ci, cl, co, cr, cu, cx
	_, _ = cA, cC
	D = 0
	aU = m.G0
	l = aU - 16
	m.G0 = l
	aV = 91
	*(*uint16)(unsafe.Add(a, uint32(l)+14)) = uint16(aV)
	m.StepsLeft = b - 1
	aW = Fn8749(m, l1, l+14, D, 1)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = B & -2
	if base.B2i32(G != B)|base.B2i32(B < 4) != 0 {
		C = D
		x = G
		goto C
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY != 0 {
		C = D
		x = G
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aa == 0 {
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aZ == 0 {
		goto E
	}
	C = D
	x = B
C:
	if C < x {
		goto H
	}
I:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ay == 0 {
		goto F
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if b3 <= 0 {
		goto F
	}
	F = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = 123
	*(*uint16)(unsafe.Add(a, uint32(l)+14)) = uint16(b4)
	az = 0
	m.StepsLeft = b - 1
	b5 = Fn8749(m, l1, l+14, az, 1)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b6 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if F < b6 {
		goto K
	}
	y = az
L:
	aB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(y)+4)))
	if U < 0 {
		goto M
	}
	aC = U >> 5
N:
	if 0 < aC {
		goto O
	}
P:
	cB = 125
	*(*uint16)(unsafe.Add(a, uint32(l)+14)) = uint16(cB)
	aS = 1
	m.StepsLeft = b - 1
	cC = Fn8749(m, l1, l+14, 0, aS)
	a = m.M
	b = m.StepsLeft
	aT = F + aS
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if aT < cE {
		F = aT
		goto J
	}
F:
	cF = 93
	*(*uint16)(unsafe.Add(a, uint32(l)+14)) = uint16(cF)
	m.StepsLeft = b - 1
	cG = Fn8749(m, l1, l+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = l + 16
	m.StepsLeft = b
	return cG
E:
	a0 = 94
	*(*uint16)(unsafe.Add(a, uint32(l)+14)) = uint16(a0)
	H = 1
	m.StepsLeft = b - 1
	a1 = Fn8749(m, l1, l+14, 0, H)
	a = m.M
	b = m.StepsLeft
	C = H
	x = B - H
	goto C
H:
	z = C
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = z << 2
	ac = ab + I
	J = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if uint32(J-55297) <= 1023 {
		goto R
	}
	e = *(*int32)(unsafe.Add(a, uint32(ac)))
	bo = m.G0
	p = bo - 16
	m.G0 = p
	if l2 != 0 {
		goto S
	}
	if e < 32 {
		goto b
	}
	if uint32(e) < 127 {
		goto c
	}
	if uint32(e) < 160 {
		goto b
	}
	if uint32(e) < 55296 {
		goto c
	}
	am = 65534
	if base.B2i32(e&am == am)|base.B2i32(uint32(e) < 57344)|base.B2i32(uint32(e-64976) < 32) != 0 {
		goto b
	}
	if uint32(e) < 1114112 {
		goto c
	}
b:
	m.StepsLeft = b - 1
	Fn8921(m, l1, e)
	a = m.M
	b = m.StepsLeft
T:
	m.G0 = p + 16
	h = J - 1
	if h != e {
		goto U
	}
V:
	T = z + 2
W:
	if T < x {
		z = T
		goto Q
	}
	goto I
D:
	if z < N {
		goto X
	}
Y:
	T = R
	goto W
Z:
	R = N
	goto D
R:
	ad = I + 8
	E = z
	K = ad
	L = ad + ab
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = E + 2
	if x <= N {
		goto Z
	}
	ae = 8
	af = E + 2
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a2 < 56320 {
		E = af
		K = K + ae
		L = L + ae
		goto aa
	}
	O = af
	P = K
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = a3 + P
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 57343 < d {
		R = O
		goto D
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	a4 = m.G0
	n = a4 - 16
	m.G0 = n
	if l2 != 0 {
		goto ac
	}
	if d < 32 {
		goto d
	}
	if uint32(d) < 127 {
		goto e
	}
	if uint32(d) < 160 {
		goto d
	}
	if uint32(d) < 55296 {
		goto e
	}
	ai = 65534
	if base.B2i32(d&ai == ai)|base.B2i32(uint32(d) < 57344)|base.B2i32(uint32(d-64976) < 32) != 0 {
		goto d
	}
	if uint32(d) < 1114112 {
		goto e
	}
d:
	m.StepsLeft = b - 1
	Fn8921(m, l1, d)
	a = m.M
	b = m.StepsLeft
ad:
	m.G0 = n + 16
	g = ah - 1
	if g != d {
		goto ae
	}
af:
	Q = O + 2
	if Q < x {
		O = Q
		P = P + 8
		goto ab
	}
	R = Q
	goto D
e:
	switch d - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto ag
	default:
	}
	if uint32(d) <= 255 {
		goto ah
	}
	if 27 < uint32(d-8206) {
		goto ai
	}
	if uint32(d-8208) < 24 {
		goto f
	}
aj:
	a8 = 92
	*(*uint16)(unsafe.Add(a, uint32(n)+10)) = uint16(a8)
	m.StepsLeft = b - 1
	a9 = Fn8749(m, l1, n+10, 0, 1)
	a = m.M
	b = m.StepsLeft
f:
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(d)
	aj = 1
ak:
	m.StepsLeft = b - 1
	bc = Fn8749(m, l1, n+12, 0, aj)
	a = m.M
	b = m.StepsLeft
	goto ad
ac:
	if uint32(d-127) < 4294967201 {
		goto d
	}
	goto e
al:
	ba = d&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(n)+14)) = uint16(ba)
	bb = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(bb)
	aj = 2
	goto ak
ag:
	a5 = 92
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(a5)
	m.StepsLeft = b - 1
	a6 = Fn8749(m, l1, n+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto f
ai:
	if 65535 < uint32(d) {
		goto al
	}
	goto f
ah:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[99]))))
	if a7&4 != 0 {
		goto aj
	}
	goto f
ae:
	if base.B2i32(d == ah-2)&base.B2i32(d != 56319) == 0 {
		goto am
	}
an:
	bf = m.G0
	o = bf - 16
	m.G0 = o
	if l2 != 0 {
		goto ao
	}
	if g < 32 {
		goto g
	}
	if uint32(g) < 127 {
		goto h
	}
	if uint32(g) < 160 {
		goto g
	}
	if uint32(g) < 55296 {
		goto h
	}
	ak = 65534
	if base.B2i32(g&ak == ak)|base.B2i32(uint32(g) < 57344)|base.B2i32(uint32(g-64976) < 32) != 0 {
		goto g
	}
	if uint32(g) < 1114112 {
		goto h
	}
g:
	m.StepsLeft = b - 1
	Fn8921(m, l1, g)
	a = m.M
	b = m.StepsLeft
ap:
	m.G0 = o + 16
	goto af
am:
	bd = 45
	*(*uint16)(unsafe.Add(a, uint32(l)+14)) = uint16(bd)
	m.StepsLeft = b - 1
	be = Fn8749(m, l1, l+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto an
h:
	switch g - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto aq
	default:
	}
	if uint32(g) <= 255 {
		goto ar
	}
	if 27 < uint32(g-8206) {
		goto as
	}
	if uint32(g-8208) < 24 {
		goto i
	}
at:
	bj = 92
	*(*uint16)(unsafe.Add(a, uint32(o)+10)) = uint16(bj)
	m.StepsLeft = b - 1
	bk = Fn8749(m, l1, o+10, 0, 1)
	a = m.M
	b = m.StepsLeft
i:
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(g)
	al = 1
au:
	m.StepsLeft = b - 1
	bn = Fn8749(m, l1, o+12, 0, al)
	a = m.M
	b = m.StepsLeft
	goto ap
ao:
	if uint32(g-127) < 4294967201 {
		goto g
	}
	goto h
av:
	bl = g&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(o)+14)) = uint16(bl)
	bm = int32(uint32(g)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(bm)
	al = 2
	goto au
aq:
	bg = 92
	*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(bg)
	m.StepsLeft = b - 1
	bh = Fn8749(m, l1, o+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto i
as:
	if 65535 < uint32(g) {
		goto av
	}
	goto i
ar:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[99]))))
	if bi&4 != 0 {
		goto at
	}
	goto i
c:
	switch e - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto aw
	default:
	}
	if uint32(e) <= 255 {
		goto ax
	}
	if 27 < uint32(e-8206) {
		goto ay
	}
	if uint32(e-8208) < 24 {
		goto j
	}
az:
	bs = 92
	*(*uint16)(unsafe.Add(a, uint32(p)+10)) = uint16(bs)
	m.StepsLeft = b - 1
	bt = Fn8749(m, l1, p+10, 0, 1)
	a = m.M
	b = m.StepsLeft
j:
	*(*uint16)(unsafe.Add(a, uint32(p)+12)) = uint16(e)
	an = 1
aA:
	m.StepsLeft = b - 1
	bw = Fn8749(m, l1, p+12, 0, an)
	a = m.M
	b = m.StepsLeft
	goto T
S:
	if uint32(e-127) < 4294967201 {
		goto b
	}
	goto c
aB:
	bu = e&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(p)+14)) = uint16(bu)
	bv = int32(uint32(e)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(p)+12)) = uint16(bv)
	an = 2
	goto aA
aw:
	bp = 92
	*(*uint16)(unsafe.Add(a, uint32(p)+8)) = uint16(bp)
	m.StepsLeft = b - 1
	bq = Fn8749(m, l1, p+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto j
ay:
	if 65535 < uint32(e) {
		goto aB
	}
	goto j
ax:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[99]))))
	if br&4 != 0 {
		goto az
	}
	goto j
U:
	if base.B2i32(e == J-2)&base.B2i32(e != 56319) == 0 {
		goto aC
	}
aD:
	bz = m.G0
	q = bz - 16
	m.G0 = q
	if l2 != 0 {
		goto aE
	}
	if h < 32 {
		goto k
	}
	if uint32(h) < 127 {
		goto l
	}
	if uint32(h) < 160 {
		goto k
	}
	if uint32(h) < 55296 {
		goto l
	}
	ao = 65534
	if base.B2i32(h&ao == ao)|base.B2i32(uint32(h) < 57344)|base.B2i32(uint32(h-64976) < 32) != 0 {
		goto k
	}
	if uint32(h) < 1114112 {
		goto l
	}
k:
	m.StepsLeft = b - 1
	Fn8921(m, l1, h)
	a = m.M
	b = m.StepsLeft
aF:
	m.G0 = q + 16
	goto V
aC:
	bx = 45
	*(*uint16)(unsafe.Add(a, uint32(l)+14)) = uint16(bx)
	m.StepsLeft = b - 1
	by = Fn8749(m, l1, l+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto aD
l:
	switch h - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto aG
	default:
	}
	if uint32(h) <= 255 {
		goto aH
	}
	if 27 < uint32(h-8206) {
		goto aI
	}
	if uint32(h-8208) < 24 {
		goto m
	}
aJ:
	bD = 92
	*(*uint16)(unsafe.Add(a, uint32(q)+10)) = uint16(bD)
	m.StepsLeft = b - 1
	bE = Fn8749(m, l1, q+10, 0, 1)
	a = m.M
	b = m.StepsLeft
m:
	*(*uint16)(unsafe.Add(a, uint32(q)+12)) = uint16(h)
	ap = 1
aK:
	m.StepsLeft = b - 1
	bH = Fn8749(m, l1, q+12, 0, ap)
	a = m.M
	b = m.StepsLeft
	goto aF
aE:
	if uint32(h-127) < 4294967201 {
		goto k
	}
	goto l
aL:
	bF = h&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(q)+14)) = uint16(bF)
	bG = int32(uint32(h)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(q)+12)) = uint16(bG)
	ap = 2
	goto aK
aG:
	bA = 92
	*(*uint16)(unsafe.Add(a, uint32(q)+8)) = uint16(bA)
	m.StepsLeft = b - 1
	bB = Fn8749(m, l1, q+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto m
aI:
	if 65535 < uint32(h) {
		goto aL
	}
	goto m
aH:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[99]))))
	if bC&4 != 0 {
		goto aJ
	}
	goto m
X:
	aq = z - 2
	S = I
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = bI + S
	as = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	f = *(*int32)(unsafe.Add(a, uint32(ar)))
	bJ = m.G0
	r = bJ - 16
	m.G0 = r
	if l2 != 0 {
		goto aN
	}
	if f < 32 {
		goto n
	}
	if uint32(f) < 127 {
		goto o
	}
	if uint32(f) < 160 {
		goto n
	}
	if uint32(f) < 55296 {
		goto o
	}
	at = 65534
	if base.B2i32(f&at == at)|base.B2i32(uint32(f) < 57344)|base.B2i32(uint32(f-64976) < 32) != 0 {
		goto n
	}
	if uint32(f) < 1114112 {
		goto o
	}
n:
	m.StepsLeft = b - 1
	Fn8921(m, l1, f)
	a = m.M
	b = m.StepsLeft
aO:
	m.G0 = r + 16
	i = as - 1
	if i != f {
		goto aP
	}
aQ:
	ax = aq + 2
	if ax < E {
		aq = ax
		S = S + 8
		goto aM
	}
	goto Y
o:
	switch f - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto aR
	default:
	}
	if uint32(f) <= 255 {
		goto aS
	}
	if 27 < uint32(f-8206) {
		goto aT
	}
	if uint32(f-8208) < 24 {
		goto p
	}
aU:
	bN = 92
	*(*uint16)(unsafe.Add(a, uint32(r)+10)) = uint16(bN)
	m.StepsLeft = b - 1
	bO = Fn8749(m, l1, r+10, 0, 1)
	a = m.M
	b = m.StepsLeft
p:
	*(*uint16)(unsafe.Add(a, uint32(r)+12)) = uint16(f)
	au = 1
aV:
	m.StepsLeft = b - 1
	bR = Fn8749(m, l1, r+12, 0, au)
	a = m.M
	b = m.StepsLeft
	goto aO
aN:
	if uint32(f-127) < 4294967201 {
		goto n
	}
	goto o
aW:
	bP = f&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(r)+14)) = uint16(bP)
	bQ = int32(uint32(f)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(r)+12)) = uint16(bQ)
	au = 2
	goto aV
aR:
	bK = 92
	*(*uint16)(unsafe.Add(a, uint32(r)+8)) = uint16(bK)
	m.StepsLeft = b - 1
	bL = Fn8749(m, l1, r+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto p
aT:
	if 65535 < uint32(f) {
		goto aW
	}
	goto p
aS:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[99]))))
	if bM&4 != 0 {
		goto aU
	}
	goto p
aP:
	if base.B2i32(f == as-2)&base.B2i32(f != 56319) == 0 {
		goto aX
	}
aY:
	bU = m.G0
	s = bU - 16
	m.G0 = s
	if l2 != 0 {
		goto aZ
	}
	if i < 32 {
		goto q
	}
	if uint32(i) < 127 {
		goto r
	}
	if uint32(i) < 160 {
		goto q
	}
	if uint32(i) < 55296 {
		goto r
	}
	av = 65534
	if base.B2i32(i&av == av)|base.B2i32(uint32(i) < 57344)|base.B2i32(uint32(i-64976) < 32) != 0 {
		goto q
	}
	if uint32(i) < 1114112 {
		goto r
	}
q:
	m.StepsLeft = b - 1
	Fn8921(m, l1, i)
	a = m.M
	b = m.StepsLeft
a0:
	m.G0 = s + 16
	goto aQ
aX:
	bS = 45
	*(*uint16)(unsafe.Add(a, uint32(l)+14)) = uint16(bS)
	m.StepsLeft = b - 1
	bT = Fn8749(m, l1, l+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto aY
r:
	switch i - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto a1
	default:
	}
	if uint32(i) <= 255 {
		goto a2
	}
	if 27 < uint32(i-8206) {
		goto a3
	}
	if uint32(i-8208) < 24 {
		goto s
	}
a4:
	bY = 92
	*(*uint16)(unsafe.Add(a, uint32(s)+10)) = uint16(bY)
	m.StepsLeft = b - 1
	bZ = Fn8749(m, l1, s+10, 0, 1)
	a = m.M
	b = m.StepsLeft
s:
	*(*uint16)(unsafe.Add(a, uint32(s)+12)) = uint16(i)
	aw = 1
a5:
	m.StepsLeft = b - 1
	b2 = Fn8749(m, l1, s+12, 0, aw)
	a = m.M
	b = m.StepsLeft
	goto a0
aZ:
	if uint32(i-127) < 4294967201 {
		goto q
	}
	goto r
a6:
	b0 = i&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(s)+14)) = uint16(b0)
	b1 = int32(uint32(i)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(s)+12)) = uint16(b1)
	aw = 2
	goto a5
a1:
	bV = 92
	*(*uint16)(unsafe.Add(a, uint32(s)+8)) = uint16(bV)
	m.StepsLeft = b - 1
	bW = Fn8749(m, l1, s+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto s
a3:
	if 65535 < uint32(i) {
		goto a6
	}
	goto s
a2:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[99]))))
	if bX&4 != 0 {
		goto a4
	}
	goto s
K:
	b7 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+F<<2)))
	y = b8
	goto L
M:
	aC = aB
	goto N
O:
	aD = aB
	A = 0
	V = U
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = base.I32_extend16_s(V)
	if aE < 0 {
		goto a8
	}
	W = aE >> 5
a9:
	if uint32(W) <= uint32(A) {
		c = 65535
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if V&2 != 0 {
		goto ba
	}
	X = b9
bb:
	aF = X + A<<1
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if w&63488 != 55296 {
		c = w
		goto a
	}
	if w&1024 == 0 {
		goto bc
	}
	if A == 0 {
		c = w
		goto a
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aF-2))))
	if aK&64512 == 55296 {
		goto bd
	}
	c = w
a:
	cj = m.G0
	u = cj - 16
	m.G0 = u
	if l2 != 0 {
		goto be
	}
	if c < 32 {
		goto t
	}
	if uint32(c) < 127 {
		goto u
	}
	if uint32(c) < 160 {
		goto t
	}
	if uint32(c) < 55296 {
		goto u
	}
	aL = 65534
	if base.B2i32(c&aL == aL)|base.B2i32(uint32(c) < 57344)|base.B2i32(uint32(c-64976) < 32) != 0 {
		goto t
	}
	if uint32(c) < 1114112 {
		goto u
	}
t:
	m.StepsLeft = b - 1
	Fn8921(m, l1, c)
	a = m.M
	b = m.StepsLeft
bf:
	m.G0 = u + 16
bg:
	Y = 1
G:
	aP = Y + A
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(y)+4)))
	if Z < 0 {
		goto bh
	}
	aR = Z >> 5
bi:
	if aP < aR {
		aD = aQ
		A = aP
		V = Z
		goto a7
	}
	goto P
bd:
	j = w + aK<<10 - 56613888
	cs = m.G0
	v = cs - 16
	m.G0 = v
	if l2 != 0 {
		goto bj
	}
	if j < 32 {
		goto v
	}
	if uint32(j) < 127 {
		goto w
	}
	if uint32(j) < 160 {
		goto v
	}
	if uint32(j) < 55296 {
		goto w
	}
	aN = 65534
	if base.B2i32(j&aN == aN)|base.B2i32(uint32(j) < 57344)|base.B2i32(uint32(j-64976) < 32) != 0 {
		goto v
	}
	if uint32(j) < 1114112 {
		goto w
	}
v:
	m.StepsLeft = b - 1
	Fn8921(m, l1, j)
	a = m.M
	b = m.StepsLeft
bk:
	m.G0 = v + 16
	if 65535 < uint32(j) {
		Y = 2
		goto G
	}
	goto bg
a8:
	W = aD
	goto a9
ba:
	X = y + 6
	goto bb
bc:
	aG = A + 1
	if W == aG {
		c = w
		goto a
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(X+aG<<1))))
	if aH&64512 != 56320 {
		c = w
		goto a
	}
	k = w<<10 + aH - 56613888
	ca = m.G0
	t = ca - 16
	m.G0 = t
	if l2 != 0 {
		goto bl
	}
	if k < 32 {
		goto x
	}
	if uint32(k) < 127 {
		goto y
	}
	if uint32(k) < 160 {
		goto x
	}
	if uint32(k) < 55296 {
		goto y
	}
	aI = 65534
	if base.B2i32(k&aI == aI)|base.B2i32(uint32(k) < 57344)|base.B2i32(uint32(k-64976) < 32) != 0 {
		goto x
	}
	if uint32(k) < 1114112 {
		goto y
	}
x:
	m.StepsLeft = b - 1
	Fn8921(m, l1, k)
	a = m.M
	b = m.StepsLeft
bm:
	m.G0 = t + 16
	Y = 2
	goto G
y:
	switch k - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto bn
	default:
	}
	if uint32(k) <= 255 {
		goto bo
	}
	if 27 < uint32(k-8206) {
		goto bp
	}
	if uint32(k-8208) < 24 {
		goto z
	}
bq:
	ce = 92
	*(*uint16)(unsafe.Add(a, uint32(t)+10)) = uint16(ce)
	m.StepsLeft = b - 1
	cf = Fn8749(m, l1, t+10, 0, 1)
	a = m.M
	b = m.StepsLeft
z:
	*(*uint16)(unsafe.Add(a, uint32(t)+12)) = uint16(k)
	aJ = 1
br:
	m.StepsLeft = b - 1
	ci = Fn8749(m, l1, t+12, 0, aJ)
	a = m.M
	b = m.StepsLeft
	goto bm
bl:
	if uint32(k-127) < 4294967201 {
		goto x
	}
	goto y
bs:
	cg = k&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(t)+14)) = uint16(cg)
	ch = int32(uint32(k)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(t)+12)) = uint16(ch)
	aJ = 2
	goto br
bn:
	cb = 92
	*(*uint16)(unsafe.Add(a, uint32(t)+8)) = uint16(cb)
	m.StepsLeft = b - 1
	cc = Fn8749(m, l1, t+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto z
bp:
	if 65535 < uint32(k) {
		goto bs
	}
	goto z
bo:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[99]))))
	if cd&4 != 0 {
		goto bq
	}
	goto z
u:
	switch c - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto bt
	default:
	}
	if uint32(c) <= 255 {
		goto bu
	}
	if 27 < uint32(c-8206) {
		goto bv
	}
	if uint32(c-8208) < 24 {
		goto A
	}
bw:
	cn = 92
	*(*uint16)(unsafe.Add(a, uint32(u)+10)) = uint16(cn)
	m.StepsLeft = b - 1
	co = Fn8749(m, l1, u+10, 0, 1)
	a = m.M
	b = m.StepsLeft
A:
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(c)
	aM = 1
bx:
	m.StepsLeft = b - 1
	cr = Fn8749(m, l1, u+12, 0, aM)
	a = m.M
	b = m.StepsLeft
	goto bf
be:
	if uint32(c-127) < 4294967201 {
		goto t
	}
	goto u
by:
	cp = c&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(u)+14)) = uint16(cp)
	cq = int32(uint32(c)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(cq)
	aM = 2
	goto bx
bt:
	ck = 92
	*(*uint16)(unsafe.Add(a, uint32(u)+8)) = uint16(ck)
	m.StepsLeft = b - 1
	cl = Fn8749(m, l1, u+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto A
bv:
	if 65535 < uint32(c) {
		goto by
	}
	goto A
bu:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))))
	if cm&4 != 0 {
		goto bw
	}
	goto A
w:
	switch j - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto bz
	default:
	}
	if uint32(j) <= 255 {
		goto bA
	}
	if 27 < uint32(j-8206) {
		goto bB
	}
	if uint32(j-8208) < 24 {
		goto B
	}
bC:
	cw = 92
	*(*uint16)(unsafe.Add(a, uint32(v)+10)) = uint16(cw)
	m.StepsLeft = b - 1
	cx = Fn8749(m, l1, v+10, 0, 1)
	a = m.M
	b = m.StepsLeft
B:
	*(*uint16)(unsafe.Add(a, uint32(v)+12)) = uint16(j)
	aO = 1
bD:
	m.StepsLeft = b - 1
	cA = Fn8749(m, l1, v+12, 0, aO)
	a = m.M
	b = m.StepsLeft
	goto bk
bj:
	if uint32(j-127) < 4294967201 {
		goto v
	}
	goto w
bE:
	cy = j&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(v)+14)) = uint16(cy)
	cz = int32(uint32(j)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(v)+12)) = uint16(cz)
	aO = 2
	goto bD
bz:
	ct = 92
	*(*uint16)(unsafe.Add(a, uint32(v)+8)) = uint16(ct)
	m.StepsLeft = b - 1
	cu = Fn8749(m, l1, v+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto B
bB:
	if 65535 < uint32(j) {
		goto bE
	}
	goto B
bA:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[99]))))
	if cv&4 != 0 {
		goto bC
	}
	goto B
bh:
	aR = aQ
	goto bi
}
func Fn8721(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aK, f, aL, T, U, e, aM, aN, aO, V, aP, d, aQ, aR, E int32
	var F, s, n, G, aS, aT, g, W, X, aU, aV, aW, t, Y, Z, aX int32
	var aa, aY, aZ, H, a0, a1, a2, a3, ab, a4, ac, a5, ad, ae, a6, I int32
	var c, af, a7, J, K, ag, ah, a8, ai, aj, a9, ak, L, N, ba, al int32
	var am, an, bb, h, o, bc, ao, O, ap, bd, k, u, i, aq, P, v int32
	var ar, w, x, be, as, at, bf, bg, bh, bi, au, bj, av, bk, aw, ax int32
	var bl, ay, az, bm, bn, aA, bo, Q, bp, y, aB, p, aC, aD, bq, l int32
	var z, j, aE, aF, A, br, aG, aH, bs, bt, bu, bv, aI, bw, bx, by int32
	var aJ, bz, R, bA, bB, q, B, C, D int32
	var S int64
	_, _, _, _ = aR, a6, bp, bA
	r = 0
	aK = m.G0
	f = aK - 32
	m.G0 = f
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r < aL {
		C = r
		D = f
		goto g
	}
	if 76 <= uint32(l0) {
		goto p
	}
	T = l0 << 2
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[100])))
	if U != 0 {
		C = U
		D = f
		goto g
	}
	m.StepsLeft = b - 1
	e = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto q
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = S
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(e))) = 25808064
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 52
	if 6 < uint32(l0-65) {
		goto r
	}
	m.StepsLeft = b - 1
	aN = Fn8722(m, l1)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aO {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 4833
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 4834
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 4835
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	V = f + 8
	aP = m.G0
	d = aP - 112
	m.G0 = d
	if uint32(l0-72) < 4294967289 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aQ {
		goto h
	}
	aR = base.B2i32(l0 == 71)
	if l0 == 71 {
		goto t
	}
	E = l0
u:
	if l0 == 71 {
		goto v
	}
	F = l0
w:
	if uint32(F) < uint32(E) {
		goto h
	}
	s = E
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(aN-252+s<<2)))
	if n == 0 {
		goto b
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = 0
	aS = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 25837860
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G < aT {
		goto i
	}
	m.StepsLeft = b - 1
	g = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	m.StepsLeft = b - 1
	aU = Fn8727(m, d+12, l1)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		goto k
	}
z:
	H = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if H != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 25837860
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if a2&4 == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ab = a3 - 4
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ad = a5 - 4
	if ad == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
b:
	if s != F {
		s = s + 1
		goto x
	}
h:
	m.G0 = d + 112
	ae = l0 - 65
	switch ae {
	case 0, 6:
		I = e
		goto C
	default:
	}
	m.StepsLeft = b - 1
	a6 = Fn8705(m, e)
	a = m.M
	b = m.StepsLeft
	I = 0
C:
	switch ae {
	case 0, 6:
		c = I
		goto l
	default:
		J = I
		K = e
	}
D:
	if J == 0 {
		q = K
		B = f
		goto j
	}
	ag = J
	ah = K
E:
	m.StepsLeft = b - 1
	a8 = Fn8674(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
	q = ah
	B = f
j:
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[100]))) = q
	C = q
	D = B
g:
	m.G0 = D + 32
	m.StepsLeft = b
	return C
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	C = r
	D = f
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	q = 0
	B = f
	goto j
F:
	ai = *(*int32)(unsafe.Add(a, uint32(af)+16))
	aj = 2
	a9 = base.I32_div_s(ai, aj)
	if ai < aj {
		goto m
	}
	ak = l0 * 12
	L = -1
	N = r
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(af)+8))
	al = ba + N<<3
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if am < an {
		goto H
	}
	p = L
I:
	aC = N + 1
	if aC != a9 {
		L = p
		N = aC
		goto G
	}
	if p < 0 {
		goto m
	}
	aD = 0
	bq = m.G0
	l = bq - 16
	m.G0 = l
	if aD < p {
		goto J
	}
	z = aD
K:
	if 1114111 <= z {
		goto L
	}
	j = z
M:
	aE = 1114111
	if uint32(z) < uint32(aE) {
		goto N
	}
	if j != aE {
		goto c
	}
	m.StepsLeft = b - 1
	bA = Fn8669(m, c, j)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = l + 16
m:
	m.StepsLeft = b - 1
	bB = Fn8705(m, c)
	a = m.M
	b = m.StepsLeft
	q = bB
	B = f
	goto j
l:
	m.StepsLeft = b - 1
	af = Fn8718(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a7 <= 0 {
		goto F
	}
	J = c
	K = 0
	goto D
r:
	c = e
	goto l
s:
	ag = e
	ah = 0
	goto E
t:
	E = 65
	goto u
v:
	F = 70
	goto w
y:
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 25857492
	W = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	m.StepsLeft = b - 1
	X = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = X
	if X != W {
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = 8
		*(*int32)(unsafe.Add(a, uint32(d)+108)) = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = g
	goto i
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+52))
	t = int32(*(*int16)(unsafe.Add(a, uint32(d)+40)))
	if t&2 != 0 {
		goto O
	}
	Y = aW
P:
	if t&17 != 0 {
		goto Q
	}
	Z = Y
R:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if t < 0 {
		goto S
	}
	aa = t >> 5
T:
	aY = *(*int32)(unsafe.Add(a, uint32(V)+12))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32, int32, int32))(m, aV, Z, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aZ = Fn8727(m, d+12, l1)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		goto k
	}
	goto z
O:
	Y = d + 42
	goto P
Q:
	Z = 0
	goto R
S:
	aa = aX
	goto T
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	m.StepsLeft = b - 1
	m.T0[a1].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	goto B
H:
	bb = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[101])))
	h = L
	o = am
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, ak+25838144, o, l0)
	a = m.M
	b = m.StepsLeft
	if bc != 0 {
		goto V
	}
	if h < 0 {
		y = h
		goto n
	}
	O = o - 1
	ap = 0
	bd = m.G0
	k = bd - 16
	m.G0 = k
	if ap < h {
		goto W
	}
	u = ap
X:
	if 1114111 <= u {
		goto Y
	}
	i = u
Z:
	aq = 0
	if aq < O {
		goto aa
	}
	P = aq
ab:
	if 1114111 <= P {
		goto ac
	}
	v = P
ad:
	if uint32(u) < uint32(v) {
		goto ae
	}
	if i != v {
		goto d
	}
	m.StepsLeft = b - 1
	bp = Fn8669(m, c, i)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = k + 16
	y = -1
n:
	aB = o + 1
	if an != aB {
		h = y
		o = aB
		goto U
	}
	p = y
	goto I
V:
	if h < 0 {
		goto af
	}
	ao = h
ag:
	y = ao
	goto n
af:
	ao = o
	goto ag
W:
	u = h
	goto X
Y:
	i = 1114111
	goto Z
aa:
	P = O
	goto ab
ac:
	v = 1114111
	goto ad
ae:
	ar = 1
	w = v + ar
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x&ar == 0 {
		goto e
	}
	if x != 1 {
		goto ah
	}
	at = -2
ai:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bf|bg != 0 {
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bh&1 != 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = bi + x<<2
	if i == at {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(au-4))) = i
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if O <= 1114110 {
		goto ak
	}
	m.StepsLeft = b - 1
	bn = Fn8667(m, c, av+1)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aA + 1
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(bo+aA<<2))) = 1114112
a:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if Q == 0 {
		goto d
	}
	if Q != 25542640 {
		goto al
	}
am:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	m.StepsLeft = b - 1
	Fn8668(m, c, k+4, 2)
	a = m.M
	b = m.StepsLeft
	goto d
ah:
	be = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, uint32(be+x<<2-8)))
	if i < as {
		goto e
	}
	at = as
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(au-8))) = w
	if w != 1114112 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bj - 1
	goto a
ak:
	m.StepsLeft = b - 1
	bk = Fn8667(m, c, av+2)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw + ax
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = 2
	*(*int32)(unsafe.Add(a, uint32(bl+aw<<(uint(ay)%32)))) = w
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az + ax
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(bm+az<<(uint(ay)%32)))) = 1114112
	goto a
al:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto am
J:
	z = p
	goto K
L:
	j = 1114111
	goto M
N:
	aF = 1114112
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A&1 == 0 {
		goto f
	}
	if A != 1 {
		goto an
	}
	aH = -2
ao:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bs|bt != 0 {
		goto f
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bu&1 != 0 {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = bv + A<<2
	if j == aH {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aI-4))) = j
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	by = Fn8667(m, c, bx+1)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aJ + 1
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(bz+aJ<<2))) = 1114112
o:
	R = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if R == 0 {
		goto c
	}
	if R != 25542640 {
		goto aq
	}
ar:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j
	m.StepsLeft = b - 1
	Fn8668(m, c, l+4, 2)
	a = m.M
	b = m.StepsLeft
	goto c
an:
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(br+A<<2-8)))
	if j < aG {
		goto f
	}
	aH = aG
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(aI-8))) = aF
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bw - 1
	goto o
aq:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto ar
}
func Fn8797(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, bn, er, es int32
	var bo, ap, bp, bq, aq, ar, br, et, bs, l, bt, bu, as, bv, bw, bx int32
	var eu, at, by, bz, ev, ew, bA, bB, ex, au, bC, ey, W, ez, av, aw int32
	var bD, bE, eA, c, t, ax, eB, bF, bG, n, f, ay, X, Y, Z, aa int32
	var az, bH, bI, bJ, bK, bL, eC, D, eD, eE, bM, eF, bN, ab, u, bO int32
	var bP, aA, v, d, aB, E, ac, w, ad, eG, aC, bQ, eH, bR, bS, eI int32
	var o, eJ, eK, bT, x, aD, eL, eM, eN, p, eO, bU, i, aE, aF, aG int32
	var aH, bV, eP, aI, aJ, bW, bX, eQ, bY, eR, aK, aL, bZ, b0, eS, b1 int32
	var eT, aM, aN, b2, b3, b4, eU, b5, aO, ae, F, G, H, I, J, b6 int32
	var K, aP, aQ, af, aR, aS, eV, eW, aT, aU, eX, eY, eZ, L, e0, b7 int32
	var b8, j, aV, aW, b9, ca, e1, e2, y, cb, aX, e3, cc, cd, q, g int32
	var aY, ag, ah, ai, aj, aZ, ce, cf, cg, ch, ci, e4, N, e5, e6, cj int32
	var e7, ck, ak, z, cl, cm, a0, A, e, a1, O, al, B, am, e8, a2 int32
	var cn, e9, co, cp, fa, r, fb, fc, cq, C, a3, fd, fe, ff, s, fg int32
	var cr, k, a4, a5, a6, a7, cs, fh, a8, a9, ct, cu, fi, cv, fj, ba int32
	var bb, cw, cx, fk, cy, fl, bc, bd, cz, cA, cB, fm, cC, be, an, P int32
	var Q, R, S, T, cD, U, bf, bg, ao, bh, bi, fn, fo, bj, bk, fp int32
	var fq, fr, V, fs, cE, cF, h, bl, bm int32
	cG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cG {
		goto e
	}
	switch l0 - 17 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bn <= 0 {
		goto t
	}
	bD = 0
u:
	if bD == 0 {
		goto e
	}
	bE = l0 - 12
	if 3 <= uint32(bE) {
		goto v
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bE<<2)+uint32(_consts[102])))
	c = *(*int32)(unsafe.Add(a, uint32(eA)))
	if c == 0 {
		goto w
	}
	t = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eB <= t {
		goto x
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = -1
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f = t
	ay = bG
	X = t
	Y = n
	Z = t
	aa = bG
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if az != 0 {
		goto z
	}
	bH = 0
A:
	if base.B2i32(65535 < f)|bH == 0 {
		goto B
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if az != 0 {
		goto C
	}
	bL = 2040
D:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(bK+int32(uint32(f)>>13)&524286+bL))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(bK+int32(uint32(f)>>8)&62+eC<<1))))
	if base.B2i32(aa != D)|base.B2i32(f-t < 512) == 0 {
		goto E
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	if eD == D {
		goto F
	}
	bN = int32(uint32(f)>>4) & 31
	ab = D
	u = 16
	bO = D
	bP = 32
G:
	aA = 1
	v = u - aA
	d = f
	aB = ay
	E = X
	ac = Y
	w = bN
	ad = Z
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ab) <= 32767 {
		goto I
	}
	aC = 1
	bQ = bF + ab&32767<<(uint(aA)%32) + w&2147483640<<(uint(aC)%32) + w>>3<<(uint(aC)%32)
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(bQ))))
	bR = w << (uint(aC) % 32) & 14
	bS = 2
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(bR+bQ+bS))))
	o = eH<<(uint(bR+bS)%32)&196608 | eI
J:
	if base.B2i32(o != aB)|base.B2i32(d-t < u) == 0 {
		goto K
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if eJ == o {
		goto L
	}
	x = o + d&v
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch ax {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
		p = -1
	}
f:
	if ad != 0 {
		goto P
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p == eO {
		goto Q
	}
	bU = p
R:
	i = p
	aE = bU
S:
	aF = 1
	aG = d + aF
	if aG&v == 0 {
		goto T
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch ax {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	default:
	}
	if i != -1 {
		j = d
		goto b
	}
	b5 = aG
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = b5 + 1
	if aO&v != 0 {
		b5 = aO
		goto X
	}
	F = aO
	G = o
	H = -1
	I = aE
	J = aF
g:
	b6 = w + 1
	if b6 < bP {
		d = F
		aB = G
		E = H
		ac = I
		w = b6
		ad = J
		goto H
	}
	K = F
	aP = G
	aQ = H
	af = I
	aR = J
	aS = bO
o:
	eV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if K < eV {
		f = K
		ay = aP
		X = aQ
		Y = af
		Z = aR
		aa = aS
		goto y
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = eW - 2
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch ax {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	default:
		L = -1
	}
h:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if L == e0 {
		goto ab
	}
	b7 = L
ac:
	if af == b7 {
		goto ad
	}
	b8 = K - 1
ae:
	j = b8
b:
	aW = j
af:
	if aW < 0 {
		goto e
	}
	b9 = 0
	ca = aW
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[e2].(func(*base.Module, int32, int32))(m, e1, b9)
	a = m.M
	b = m.StepsLeft
	y = ca + 1
	cb = 0
	if 1114111 < uint32(y) {
		h = -1
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e3 <= y {
		goto ah
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	cd = -1
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	g = y
	aY = cd
	ag = cb
	ah = q
	ai = cb
	aj = cd
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if aZ != 0 {
		goto aj
	}
	ce = 0
ak:
	if base.B2i32(65535 < g)|ce == 0 {
		goto al
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ != 0 {
		goto am
	}
	ci = 2040
an:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(ch+int32(uint32(g)>>13)&524286+ci))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(ch+int32(uint32(g)>>8)&62+e4<<1))))
	if base.B2i32(aj != N)|base.B2i32(g-y < 512) == 0 {
		goto ao
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	if e5 == N {
		goto ap
	}
	ck = int32(uint32(g)>>4) & 31
	ak = N
	z = 16
	cl = N
	cm = 32
aq:
	a0 = 1
	A = z - a0
	e = g
	a1 = aY
	O = ag
	al = ah
	B = ck
	am = ai
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ak) <= 32767 {
		goto as
	}
	a2 = 1
	cn = cc + ak&32767<<(uint(a0)%32) + B&2147483640<<(uint(a2)%32) + B>>3<<(uint(a2)%32)
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(cn))))
	co = B << (uint(a2) % 32) & 14
	cp = 2
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(co+cn+cp))))
	r = e9<<(uint(co+cp)%32)&196608 | fa
at:
	if base.B2i32(r != a1)|base.B2i32(e-y < z) == 0 {
		goto au
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if fb == r {
		goto av
	}
	C = r + e&A
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch aX {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	default:
		s = -1
	}
i:
	if am != 0 {
		goto az
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if s == fg {
		goto aA
	}
	cr = s
aB:
	k = s
	a4 = cr
aC:
	a5 = 1
	a6 = e + a5
	if a6&A == 0 {
		goto aD
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch aX {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	default:
	}
	if k != -1 {
		h = e
		goto a
	}
	cC = a6
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = cC + 1
	if be&A != 0 {
		cC = be
		goto aH
	}
	P = be
	Q = r
	R = -1
	S = a4
	T = a5
j:
	cD = B + 1
	if cD < cm {
		e = P
		a1 = Q
		O = R
		al = S
		B = cD
		am = T
		goto ar
	}
	U = P
	bf = Q
	bg = R
	ao = S
	bh = T
	bi = cl
p:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if U < fn {
		g = U
		aY = bf
		ag = bg
		ah = ao
		ai = bh
		aj = bi
		goto ai
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bj = fo - 2
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch aX {
	case 0:
		goto aI
	case 1:
		goto aJ
	case 2:
		goto aK
	default:
		V = -1
	}
k:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if V == fs {
		goto aL
	}
	cE = V
aM:
	if ao == cE {
		goto aN
	}
	cF = U - 1
aO:
	h = cF
a:
	bm = h
aP:
	if 0 <= bm {
		b9 = y
		ca = bm
		goto ag
	}
e:
	m.StepsLeft = b
	return
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	m.StepsLeft = b
	return
r:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[di].(func(*base.Module, int32, int32))(m, dh, 178)
	a = m.M
	b = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, uint32(l1)))
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[dk].(func(*base.Module, int32, int32))(m, dj, 180)
	a = m.M
	b = m.StepsLeft
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[dm].(func(*base.Module, int32, int32))(m, dl, 185)
	a = m.M
	b = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[do].(func(*base.Module, int32, int32))(m, dn, 186)
	a = m.M
	b = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[dq].(func(*base.Module, int32, int32))(m, dp, 8304)
	a = m.M
	b = m.StepsLeft
	dr = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[ds].(func(*base.Module, int32, int32))(m, dr, 8305)
	a = m.M
	b = m.StepsLeft
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	du = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[du].(func(*base.Module, int32, int32))(m, dt, 8308)
	a = m.M
	b = m.StepsLeft
	dv = *(*int32)(unsafe.Add(a, uint32(l1)))
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[dw].(func(*base.Module, int32, int32))(m, dv, 8319)
	a = m.M
	b = m.StepsLeft
	dx = *(*int32)(unsafe.Add(a, uint32(l1)))
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[dy].(func(*base.Module, int32, int32))(m, dx, 8320)
	a = m.M
	b = m.StepsLeft
	dz = *(*int32)(unsafe.Add(a, uint32(l1)))
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[dA].(func(*base.Module, int32, int32))(m, dz, 8335)
	a = m.M
	b = m.StepsLeft
	dB = *(*int32)(unsafe.Add(a, uint32(l1)))
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[dC].(func(*base.Module, int32, int32))(m, dB, 8706)
	a = m.M
	b = m.StepsLeft
	dD = *(*int32)(unsafe.Add(a, uint32(l1)))
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[dE].(func(*base.Module, int32, int32))(m, dD, 8707)
	a = m.M
	b = m.StepsLeft
	dF = *(*int32)(unsafe.Add(a, uint32(l1)))
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[dG].(func(*base.Module, int32, int32))(m, dF, 8711)
	a = m.M
	b = m.StepsLeft
	dH = *(*int32)(unsafe.Add(a, uint32(l1)))
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[dI].(func(*base.Module, int32, int32))(m, dH, 8712)
	a = m.M
	b = m.StepsLeft
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[dK].(func(*base.Module, int32, int32))(m, dJ, 8734)
	a = m.M
	b = m.StepsLeft
	dL = *(*int32)(unsafe.Add(a, uint32(l1)))
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[dM].(func(*base.Module, int32, int32))(m, dL, 8735)
	a = m.M
	b = m.StepsLeft
	dN = *(*int32)(unsafe.Add(a, uint32(l1)))
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[dO].(func(*base.Module, int32, int32))(m, dN, 120513)
	a = m.M
	b = m.StepsLeft
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[dQ].(func(*base.Module, int32, int32))(m, dP, 120514)
	a = m.M
	b = m.StepsLeft
	dR = *(*int32)(unsafe.Add(a, uint32(l1)))
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[dS].(func(*base.Module, int32, int32))(m, dR, 120539)
	a = m.M
	b = m.StepsLeft
	dT = *(*int32)(unsafe.Add(a, uint32(l1)))
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[dU].(func(*base.Module, int32, int32))(m, dT, 120540)
	a = m.M
	b = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(l1)))
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[dW].(func(*base.Module, int32, int32))(m, dV, 120571)
	a = m.M
	b = m.StepsLeft
	dX = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[dY].(func(*base.Module, int32, int32))(m, dX, 120572)
	a = m.M
	b = m.StepsLeft
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[d0].(func(*base.Module, int32, int32))(m, dZ, 120597)
	a = m.M
	b = m.StepsLeft
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[d2].(func(*base.Module, int32, int32))(m, d1, 120598)
	a = m.M
	b = m.StepsLeft
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[d4].(func(*base.Module, int32, int32))(m, d3, 120629)
	a = m.M
	b = m.StepsLeft
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[d6].(func(*base.Module, int32, int32))(m, d5, 120630)
	a = m.M
	b = m.StepsLeft
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[d8].(func(*base.Module, int32, int32))(m, d7, 120655)
	a = m.M
	b = m.StepsLeft
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ea = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[ea].(func(*base.Module, int32, int32))(m, d9, 120656)
	a = m.M
	b = m.StepsLeft
	eb = *(*int32)(unsafe.Add(a, uint32(l1)))
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[ec].(func(*base.Module, int32, int32))(m, eb, 120687)
	a = m.M
	b = m.StepsLeft
	ed = *(*int32)(unsafe.Add(a, uint32(l1)))
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[ee].(func(*base.Module, int32, int32))(m, ed, 120688)
	a = m.M
	b = m.StepsLeft
	ef = *(*int32)(unsafe.Add(a, uint32(l1)))
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[eg].(func(*base.Module, int32, int32))(m, ef, 120713)
	a = m.M
	b = m.StepsLeft
	eh = *(*int32)(unsafe.Add(a, uint32(l1)))
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[ei].(func(*base.Module, int32, int32))(m, eh, 120714)
	a = m.M
	b = m.StepsLeft
	ej = *(*int32)(unsafe.Add(a, uint32(l1)))
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[ek].(func(*base.Module, int32, int32))(m, ej, 120745)
	a = m.M
	b = m.StepsLeft
	el = *(*int32)(unsafe.Add(a, uint32(l1)))
	em = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[em].(func(*base.Module, int32, int32))(m, el, 120746)
	a = m.M
	b = m.StepsLeft
	en = *(*int32)(unsafe.Add(a, uint32(l1)))
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[eo].(func(*base.Module, int32, int32))(m, en, 120771)
	a = m.M
	b = m.StepsLeft
	ep = *(*int32)(unsafe.Add(a, uint32(l1)))
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[eq].(func(*base.Module, int32, int32))(m, ep, 120772)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
s:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[cI].(func(*base.Module, int32, int32))(m, cH, 1620)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[cK].(func(*base.Module, int32, int32))(m, cJ, 1622)
	a = m.M
	b = m.StepsLeft
	cL = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[cM].(func(*base.Module, int32, int32))(m, cL, 1624)
	a = m.M
	b = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[cO].(func(*base.Module, int32, int32))(m, cN, 1625)
	a = m.M
	b = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[cQ].(func(*base.Module, int32, int32))(m, cP, 1756)
	a = m.M
	b = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[cS].(func(*base.Module, int32, int32))(m, cR, 1757)
	a = m.M
	b = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[cU].(func(*base.Module, int32, int32))(m, cT, 1763)
	a = m.M
	b = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[cW].(func(*base.Module, int32, int32))(m, cV, 1764)
	a = m.M
	b = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[cY].(func(*base.Module, int32, int32))(m, cX, 1767)
	a = m.M
	b = m.StepsLeft
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[c0].(func(*base.Module, int32, int32))(m, cZ, 1769)
	a = m.M
	b = m.StepsLeft
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[c2].(func(*base.Module, int32, int32))(m, c1, 2250)
	a = m.M
	b = m.StepsLeft
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[c4].(func(*base.Module, int32, int32))(m, c3, 2252)
	a = m.M
	b = m.StepsLeft
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[c6].(func(*base.Module, int32, int32))(m, c5, 2253)
	a = m.M
	b = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[c8].(func(*base.Module, int32, int32))(m, c7, 2256)
	a = m.M
	b = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[da].(func(*base.Module, int32, int32))(m, c9, 2259)
	a = m.M
	b = m.StepsLeft
	db = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[dc].(func(*base.Module, int32, int32))(m, db, 2260)
	a = m.M
	b = m.StepsLeft
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	de = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[de].(func(*base.Module, int32, int32))(m, dd, 2291)
	a = m.M
	b = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	m.T0[dg].(func(*base.Module, int32, int32))(m, df, 2292)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
t:
	er = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if er == 0 {
		goto aQ
	}
	av = *(*int32)(unsafe.Add(a, _consts[104]))
	if av <= 0 {
		aw = bn
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = av
	aw = av
q:
	bD = base.B2i32(aw <= 0)
	goto u
aQ:
	es = 1
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(es)
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bo {
		goto aR
	}
	ap = 0
	m.StepsLeft = b - 1
	bp = Fn8614(m, ap, 8403854, 8407461, 4863, ap, l2)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[105])) = bp
	if ap < bq {
		W = bq
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	br = 8
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	if et != 0 {
		goto aS
	}
	bs = ar
aT:
	l = aq + bs&65535
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	if bt <= 11 {
		goto aU
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bv = bt << 2
	bw = as - bv
	if 16 <= bw {
		goto aV
	}
aW:
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	by = at - as
	if 16 <= by {
		goto aX
	}
aY:
	ew = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bA = ew - at
	if 16 <= bA {
		goto aZ
	}
a0:
	au = *(*int32)(unsafe.Add(a, uint32(l)+36))
	*(*int32)(unsafe.Add(a, _consts[106])) = 4864
	*(*int32)(unsafe.Add(a, _consts[107])) = int32(uint32(au) >> 24)
	bC = 255
	*(*int32)(unsafe.Add(a, _consts[108])) = int32(uint32(au)>>16) & bC
	*(*int32)(unsafe.Add(a, _consts[109])) = int32(uint32(au)>>8) & bC
	ey = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = ey
l:
	*(*int32)(unsafe.Add(a, _consts[104])) = W
	ez = *(*int32)(unsafe.Add(a, uint32(l2)))
	aw = ez
	goto q
aR:
	*(*int32)(unsafe.Add(a, _consts[105])) = 0
	W = bo
	goto l
aS:
	bs = ar<<(uint(br)%32) | int32(uint32(ar)>>(uint(br)%32))
	goto aT
aU:
	bu = 3
	*(*int32)(unsafe.Add(a, uint32(l2))) = bu
	W = bu
	goto l
aV:
	bx = -1
	m.StepsLeft = b - 1
	eu = Fn8561(m, bx, bx, bv+l, bw, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[110])) = eu
	goto aW
aX:
	bz = -1
	m.StepsLeft = b - 1
	ev = Fn8561(m, bz, bz, l+as, by, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[111])) = ev
	goto aY
aZ:
	bB = -1
	m.StepsLeft = b - 1
	ex = Fn8561(m, bB, bB, at+l, bA, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[112])) = ex
	goto a0
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return
m:
	aW = aV - 1
	goto af
x:
	j = 1114111
	goto b
z:
	bH = base.B2i32(4096 <= f)
	goto A
B:
	bI = 64
	if az != 0 {
		goto a1
	}
	bJ = 1024
a2:
	bN = f >> 6
	ab = 0
	u = bI
	bO = aa
	bP = bJ
	goto G
a1:
	bJ = bI
	goto a2
C:
	bL = 128
	goto D
E:
	K = f + 512
	aP = ay
	aQ = X
	af = Y
	aR = Z
	aS = aa
	goto o
F:
	if Z != 0 {
		goto a3
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bM = eE
a4:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	K = f&-512 + 512
	aP = eF
	aQ = bM
	af = n
	aR = 1
	aS = D
	goto o
a3:
	if n == Y {
		bM = X
		goto a4
	}
	aV = f
	goto m
I:
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(bF+ab<<(uint(aA)%32)+w<<1))))
	o = eG
	goto J
K:
	F = d + u
	G = aB
	H = E
	I = ac
	J = ad
	goto g
L:
	if ad != 0 {
		goto a5
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bT = eK
a6:
	F = (d + u) & (0 - u)
	G = o
	H = bT
	I = n
	J = 1
	goto g
a5:
	if n == ac {
		bT = E
		goto a6
	}
	aV = d
	goto m
O:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(x+aD))))
	p = eN
	goto f
N:
	eM = *(*int32)(unsafe.Add(a, uint32(aD+x<<2)))
	p = eM
	goto f
M:
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(aD+x<<1))))
	p = eL
	goto f
P:
	if E != p {
		aV = d
		goto m
	}
	i = E
	aE = ac
	goto S
Q:
	bU = n
	goto R
c:
	F = ae
	G = o
	H = i
	I = aE
	J = aF
	goto g
T:
	ae = aG
	goto c
W:
	b1 = x + aH
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+1)))
	if i != eT {
		j = d
		goto b
	}
	aM = d
	aN = b1 + 2
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = aM + 2
	if b2&v != 0 {
		goto a8
	}
	ae = b2
	goto c
V:
	bY = x<<2 + aH
	eR = *(*int32)(unsafe.Add(a, uint32(bY+4)))
	if eR != i {
		j = d
		goto b
	}
	aK = d
	aL = bY + 8
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = aK + 2
	if bZ&v != 0 {
		goto ba
	}
	ae = bZ
	goto c
U:
	bV = x<<1 + aH
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(bV+2))))
	if i != eP {
		j = d
		goto b
	}
	aI = d
	aJ = bV + 4
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = aI + 2
	if bW&v == 0 {
		ae = bW
		goto c
	}
	bX = aI + 1
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	if eQ == i {
		aI = bX
		aJ = aJ + 2
		goto bb
	}
	j = bX
	goto b
ba:
	b0 = aK + 1
	eS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if eS == i {
		aK = b0
		aL = aL + 4
		goto a9
	}
	j = b0
	goto b
a8:
	b3 = 1
	b4 = aM + b3
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if eU == i {
		aM = b4
		aN = aN + b3
		goto a7
	}
	j = b4
	goto b
aa:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aT+aU))))
	L = eZ
	goto h
Z:
	eY = *(*int32)(unsafe.Add(a, uint32(aU+aT<<2)))
	L = eY
	goto h
Y:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(aU+aT<<1))))
	L = eX
	goto h
ab:
	b7 = n
	goto ac
ad:
	b8 = 1114111
	goto ae
n:
	bm = bl - 1
	goto aP
ah:
	h = 1114111
	goto a
aj:
	ce = base.B2i32(4096 <= g)
	goto ak
al:
	cf = 64
	if aZ != 0 {
		goto bc
	}
	cg = 1024
bd:
	ck = g >> 6
	ak = 0
	z = cf
	cl = aj
	cm = cg
	goto aq
bc:
	cg = cf
	goto bd
am:
	ci = 128
	goto an
ao:
	U = g + 512
	bf = aY
	bg = ag
	ao = ah
	bh = ai
	bi = aj
	goto p
ap:
	if ai != 0 {
		goto be
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cj = e6
bf:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	U = g&-512 + 512
	bf = e7
	bg = cj
	ao = q
	bh = 1
	bi = N
	goto p
be:
	if q == ah {
		cj = ag
		goto bf
	}
	bl = g
	goto n
as:
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(cc+ak<<(uint(a0)%32)+B<<1))))
	r = e8
	goto at
au:
	P = e + z
	Q = a1
	R = O
	S = al
	T = am
	goto j
av:
	if am != 0 {
		goto bg
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cq = fc
bh:
	P = (e + z) & (0 - z)
	Q = r
	R = cq
	S = q
	T = 1
	goto j
bg:
	if q == al {
		cq = O
		goto bh
	}
	bl = e
	goto n
ay:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(C+a3))))
	s = ff
	goto i
ax:
	fe = *(*int32)(unsafe.Add(a, uint32(a3+C<<2)))
	s = fe
	goto i
aw:
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(a3+C<<1))))
	s = fd
	goto i
az:
	if O != s {
		bl = e
		goto n
	}
	k = O
	a4 = al
	goto aC
aA:
	cr = q
	goto aB
d:
	P = an
	Q = r
	R = k
	S = a4
	T = a5
	goto j
aD:
	an = a6
	goto d
aG:
	cy = C + a7
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+1)))
	if k != fl {
		h = e
		goto a
	}
	bc = e
	bd = cy + 2
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = bc + 2
	if cz&A != 0 {
		goto bj
	}
	an = cz
	goto d
aF:
	cv = C<<2 + a7
	fj = *(*int32)(unsafe.Add(a, uint32(cv+4)))
	if fj != k {
		h = e
		goto a
	}
	ba = e
	bb = cv + 8
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = ba + 2
	if cw&A != 0 {
		goto bl
	}
	an = cw
	goto d
aE:
	cs = C<<1 + a7
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(cs+2))))
	if k != fh {
		h = e
		goto a
	}
	a8 = e
	a9 = cs + 4
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = a8 + 2
	if ct&A == 0 {
		an = ct
		goto d
	}
	cu = a8 + 1
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if fi == k {
		a8 = cu
		a9 = a9 + 2
		goto bm
	}
	h = cu
	goto a
bl:
	cx = ba + 1
	fk = *(*int32)(unsafe.Add(a, uint32(bb)))
	if fk == k {
		ba = cx
		bb = bb + 4
		goto bk
	}
	h = cx
	goto a
bj:
	cA = 1
	cB = bc + cA
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if fm == k {
		bc = cB
		bd = bd + cA
		goto bi
	}
	h = cB
	goto a
aK:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bj+bk))))
	V = fr
	goto k
aJ:
	fq = *(*int32)(unsafe.Add(a, uint32(bk+bj<<2)))
	V = fq
	goto k
aI:
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(bk+bj<<1))))
	V = fp
	goto k
aL:
	cE = q
	goto aM
aN:
	cF = 1114111
	goto aO
}
func Fn9390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, i, f, x, l, y, aP, aQ, aR, n, z, o, A, aS, aT, aU int64
	var aV, B, C, aW, aX, p, D, aY, aZ, a0, q, E, r, F, a1, a2 int64
	var a3, a4, G, s, t, H int64
	var j, eu, u, ev, a5, ew, ex, ey, a6, a7, a8, a9, ez, I, eA, eB int32
	var J, eC, eD, ba, eE, K, h, eF, eG, bb, eH, bc, bd, be, bf, eI int32
	var bg, eJ, eK, L, eL, eM, eN, eO, eP, e, g, bh, bi, bj, bk, N int32
	var bl, bm, O, P, eQ, eR, eS, bn, eT, bo, eU, c, v, eV, bp, bq int32
	var br, Q, bs, bt, bu, bv, R, bw, bx, by, bz, S, bA, bB, bC, bD int32
	var T, bE, bF, bG, bH, U, bI, bJ, bK, bL, V, bM, bN, bO, bP, W int32
	var bQ, bR, bS, bT, X, bU, bV, bW, bX, Y, bY, bZ, b0, b1, Z, b2 int32
	var b3, b4, b5, aa, b6, b7, b8, b9, ab, ca, cb, cc, cd, ac, ce, cf int32
	var cg, ch, ad, ci, cj, ck, cl, ae, cm, cn, co, cp, af, cq, cr, cs int32
	var ct, ag, cu, cv, cw, cx, ah, cy, cz, cA, cB, ai, cC, cD, cE, cF int32
	var aj, cG, cH, cI, cJ, ak, cK, cL, cM, cN, al, cO, am, eW, cP, cQ int32
	var cR, an, cS, cT, cU, eX, eY, eZ, ao, ap, e0, cV, e1, cW, e2, d int32
	var w, e3, cX, cY, cZ, aq, c0, c1, c2, c3, ar, c4, c5, c6, c7, as int32
	var c8, c9, da, db, at, dc, dd, de, df, au, dg, dh, di, dj, av, dk int32
	var dl, dm, dn, aw, do, dp, dq, dr, ax, ds, dt, du, dv, ay, dw, dx int32
	var dy, dz, az, dA, dB, dC, dD, aA, dE, dF, dG, dH, aB, dI, dJ, dK int32
	var dL, aC, dM, dN, dO, dP, aD, dQ, dR, dS, dT, aE, dU, dV, dW, dX int32
	var aF, dY, dZ, d0, d1, aG, d2, d3, d4, d5, aH, d6, d7, d8, d9, aI int32
	var ea, eb, ec, ed, aJ, ee, ef, eg, eh, aK, ei, ej, ek, el, aL, em int32
	var aM, e4, en, eo, ep, aN, eq, er, es, e5, e6, e7, e8, aO, et, e9 int32
	var fa, fb int32
	k = 0
	j = 0
	eu = m.G0
	u = eu - 16
	m.G0 = u
	ev = *(*int32)(unsafe.Add(a, uint32(l3)))
	if j < ev {
		goto b
	}
	if base.B2i32(l1 != 23)&base.B2i32(l1 != 2) == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn8980(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = u + 16
	m.StepsLeft = b
	return
f:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a5&1 == 0 {
		goto g
	}
	I = a5
h:
	if I&2 == 0 {
		goto i
	}
	K = I
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = base.I64_extend_i32_s(h)
	if K&1 == 0 {
		goto k
	}
	bg = K
l:
	if bg&2 == 0 {
		goto m
	}
n:
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = eP
	f = i
	g = h
a:
	if 0 < l2 {
		goto o
	}
	C = f + base.I64_extend_i32_s(l2)
	if -235 < C {
		goto p
	}
	aW = 0 - C
	aX = base.I64_div_u_s(aW, int64(235))
	bl = base.I32_wrap_i64(aX) * -19
	bm = e + bl
	if base.B2i32(bl < 0) != base.B2i32(bm < e) {
		goto q
	}
	O = bm
	p = aX*235 - aW
r:
	D = base.I64_extend_i32_s(O)
	if base.B2i32(g < 6)|base.B2i32(5 < p) == 0 {
		goto s
	}
	q = p
t:
	if 0 <= q {
		P = O
		H = q
		goto d
	}
	E = q
	r = D - 1
	F = D*12 + 5
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = E + 13
	if 18446744073709551608 < uint64(E) {
		goto v
	}
	a2 = base.I64_rem_s(F, int64(19))
	a3 = 12
	if a2 < 0 {
		goto w
	}
	a4 = a3
x:
	G = a1 - base.I64_extend_i32_u(base.B2i32(a2 < a4))
	if G < 0 {
		E = G
		r = r - 1
		F = F - a3
		goto u
	}
	s = G
	t = r
c:
	P = base.I32_wrap_i64(t)
	H = s
d:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if eQ&8 != 0 {
		goto y
	}
z:
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(H)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if bn == 127 {
		goto A
	}
	ao = bn
B:
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	ap = ao + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(ap)
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	cV = e0 & -12
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(cV)
	if ap&255 == 127 {
		goto C
	}
	aO = ap
	et = cV
D:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(et)
	*(*uint8)(unsafe.Add(a, uint32(l0)+101)) = uint8(aO)
	e9 = aO + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(e9)
	fa = *(*int32)(unsafe.Add(a, uint32(l0)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+204))
	m.StepsLeft = b - 1
	m.T0[fb].(func(*base.Module, int32, int32, int32))(m, l0, 5, l3)
	a = m.M
	b = m.StepsLeft
	goto b
g:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+124))
	m.StepsLeft = b - 1
	m.T0[ex].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	ey = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ey {
		goto E
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a6&20 == 4 {
		goto F
	}
	a7 = -12
G:
	a8 = a7&a6 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(a8)
	a9 = 0
	ez = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a9 < ez {
		e = a9
		f = k
		g = j
		goto a
	}
	I = a8
	goto h
E:
	e = 0
	f = k
	g = j
	goto a
F:
	a7 = -10
	goto G
i:
	eA = *(*int32)(unsafe.Add(a, uint32(l0)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+128))
	m.StepsLeft = b - 1
	m.T0[eB].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	J = 0
	eC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if J < eC {
		e = J
		f = k
		g = j
		goto a
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	ba = eD | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ba)
	eE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < eE {
		e = J
		f = k
		g = j
		goto a
	}
	K = ba
	goto j
k:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+124))
	m.StepsLeft = b - 1
	m.T0[eG].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bb = 0
	eH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bb < eH {
		e = bb
		f = i
		g = h
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bc&20 == 4 {
		goto H
	}
	bd = -12
I:
	be = bd&bc | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(be)
	bf = 0
	eI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bf < eI {
		e = bf
		f = i
		g = h
		goto a
	}
	bg = be
	goto l
H:
	bd = -10
	goto I
m:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+128))
	m.StepsLeft = b - 1
	m.T0[eK].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	L = 0
	eL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if L < eL {
		e = L
		f = i
		g = h
		goto a
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	eN = eM | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(eN)
	eO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < eO {
		e = L
		f = i
		g = h
		goto a
	}
	goto n
o:
	x = f + base.I64_extend_i32_u(l2)
	if x < 235 {
		goto J
	}
	bh = base.I32_wrap_i64(x)
	bi = base.I32_div_u_s(bh, int32(235))
	bj = bi * 19
	bk = e + bj
	if base.B2i32(uint32(bj) < 0) != base.B2i32(bk < e) {
		goto K
	}
	N = bk
	l = base.I64_extend_i32_u(bh - bi*235)
L:
	y = base.I64_extend_i32_s(N)
	if base.B2i32(4 < g)|base.B2i32(l < 5) == 0 {
		goto M
	}
	n = l
N:
	if n < 13 {
		P = N
		H = n
		goto d
	}
	z = n
	o = y + 1
	A = y*12 + 29
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = z - 13
	if uint64(z) < 18 {
		goto P
	}
	aT = base.I64_rem_s(A, int64(19))
	aU = 12
	if aT < 0 {
		goto Q
	}
	aV = aU
R:
	B = aS + base.I64_extend_i32_u(base.B2i32(aT < aV))
	if 13 <= uint64(B) {
		z = B
		o = o + 1
		A = A + aU
		goto O
	}
	s = B
	t = o
	goto c
J:
	N = e
	l = x
	goto L
K:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
M:
	aP = 12
	aQ = base.I64_rem_s(y*aP+17, int64(19))
	if aQ < 0 {
		goto S
	}
	aR = aP
T:
	n = l + base.I64_extend_i32_u(base.B2i32(aQ < aR))
	goto N
S:
	aR = -7
	goto T
P:
	s = aS
	t = o
	goto c
Q:
	aV = -7
	goto R
p:
	O = e
	p = C
	goto r
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
s:
	aY = 12
	aZ = base.I64_rem_s(D*aY+17, int64(19))
	if aZ < 0 {
		goto U
	}
	a0 = aY
V:
	q = p - base.I64_extend_i32_u(base.B2i32(aZ < a0))
	goto t
U:
	a0 = -7
	goto V
v:
	s = a1
	t = r
	goto c
w:
	a4 = -7
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(l0)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+128))
	m.StepsLeft = b - 1
	m.T0[eS].(func(*base.Module, int32, int32))(m, l0, u+12)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	eT = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(eT)
	bo = 24
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	c = base.I32_extend8_s(eU)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	eV = base.B2i32(base.I32_extend8_s(v) <= c)
	bp = 127
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	br = base.I32_extend8_s(bq)
	if base.I32_extend8_s(v) <= c {
		goto X
	}
	Q = v
Y:
	bs = base.B2i32(c < br) & base.B2i32(br < base.I32_extend8_s(Q))
	if bs != 0 {
		goto Z
	}
	bt = 0 - (eV | base.B2i32(v == bp))
aa:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	bv = base.I32_extend8_s(bu)
	if bs != 0 {
		goto ab
	}
	R = Q
ac:
	bw = base.B2i32(c < bv) & base.B2i32(bv < base.I32_extend8_s(R))
	if bw != 0 {
		goto ad
	}
	bx = bt
ae:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	bz = base.I32_extend8_s(by)
	if bw != 0 {
		goto af
	}
	S = R
ag:
	bA = base.B2i32(c < bz) & base.B2i32(bz < base.I32_extend8_s(S))
	if bA != 0 {
		goto ah
	}
	bB = bx
ai:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	bD = base.I32_extend8_s(bC)
	if bA != 0 {
		goto aj
	}
	T = S
ak:
	bE = base.B2i32(c < bD) & base.B2i32(bD < base.I32_extend8_s(T))
	if bE != 0 {
		goto al
	}
	bF = bB
am:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	bH = base.I32_extend8_s(bG)
	if bE != 0 {
		goto an
	}
	U = T
ao:
	bI = base.B2i32(c < bH) & base.B2i32(bH < base.I32_extend8_s(U))
	if bI != 0 {
		goto ap
	}
	bJ = bF
aq:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	bL = base.I32_extend8_s(bK)
	if bI != 0 {
		goto ar
	}
	V = U
as:
	bM = base.B2i32(c < bL) & base.B2i32(bL < base.I32_extend8_s(V))
	if bM != 0 {
		goto at
	}
	bN = bJ
au:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	bP = base.I32_extend8_s(bO)
	if bM != 0 {
		goto av
	}
	W = V
aw:
	bQ = base.B2i32(c < bP) & base.B2i32(bP < base.I32_extend8_s(W))
	if bQ != 0 {
		goto ax
	}
	bR = bN
ay:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	bT = base.I32_extend8_s(bS)
	if bQ != 0 {
		goto az
	}
	X = W
aA:
	bU = base.B2i32(c < bT) & base.B2i32(bT < base.I32_extend8_s(X))
	if bU != 0 {
		goto aB
	}
	bV = bR
aC:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	bX = base.I32_extend8_s(bW)
	if bU != 0 {
		goto aD
	}
	Y = X
aE:
	bY = base.B2i32(c < bX) & base.B2i32(bX < base.I32_extend8_s(Y))
	if bY != 0 {
		goto aF
	}
	bZ = bV
aG:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	b1 = base.I32_extend8_s(b0)
	if bY != 0 {
		goto aH
	}
	Z = Y
aI:
	b2 = base.B2i32(c < b1) & base.B2i32(b1 < base.I32_extend8_s(Z))
	if b2 != 0 {
		goto aJ
	}
	b3 = bZ
aK:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	b5 = base.I32_extend8_s(b4)
	if b2 != 0 {
		goto aL
	}
	aa = Z
aM:
	b6 = base.B2i32(c < b5) & base.B2i32(b5 < base.I32_extend8_s(aa))
	if b6 != 0 {
		goto aN
	}
	b7 = b3
aO:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	b9 = base.I32_extend8_s(b8)
	if b6 != 0 {
		goto aP
	}
	ab = aa
aQ:
	ca = base.B2i32(c < b9) & base.B2i32(b9 < base.I32_extend8_s(ab))
	if ca != 0 {
		goto aR
	}
	cb = b7
aS:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	cd = base.I32_extend8_s(cc)
	if ca != 0 {
		goto aT
	}
	ac = ab
aU:
	ce = base.B2i32(c < cd) & base.B2i32(cd < base.I32_extend8_s(ac))
	if ce != 0 {
		goto aV
	}
	cf = cb
aW:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	ch = base.I32_extend8_s(cg)
	if ce != 0 {
		goto aX
	}
	ad = ac
aY:
	ci = base.B2i32(c < ch) & base.B2i32(ch < base.I32_extend8_s(ad))
	if ci != 0 {
		goto aZ
	}
	cj = cf
a0:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	cl = base.I32_extend8_s(ck)
	if ci != 0 {
		goto a1
	}
	ae = ad
a2:
	cm = base.B2i32(c < cl) & base.B2i32(cl < base.I32_extend8_s(ae))
	if cm != 0 {
		goto a3
	}
	cn = cj
a4:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	cp = base.I32_extend8_s(co)
	if cm != 0 {
		goto a5
	}
	af = ae
a6:
	cq = base.B2i32(c < cp) & base.B2i32(cp < base.I32_extend8_s(af))
	if cq != 0 {
		goto a7
	}
	cr = cn
a8:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	ct = base.I32_extend8_s(cs)
	if cq != 0 {
		goto a9
	}
	ag = af
ba:
	cu = base.B2i32(c < ct) & base.B2i32(ct < base.I32_extend8_s(ag))
	if cu != 0 {
		goto bb
	}
	cv = cr
bc:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	cx = base.I32_extend8_s(cw)
	if cu != 0 {
		goto bd
	}
	ah = ag
be:
	cy = base.B2i32(c < cx) & base.B2i32(cx < base.I32_extend8_s(ah))
	if cy != 0 {
		goto bf
	}
	cz = cv
bg:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	cB = base.I32_extend8_s(cA)
	if cy != 0 {
		goto bh
	}
	ai = ah
bi:
	cC = base.B2i32(c < cB) & base.B2i32(cB < base.I32_extend8_s(ai))
	if cC != 0 {
		goto bj
	}
	cD = cz
bk:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	cF = base.I32_extend8_s(cE)
	if cC != 0 {
		goto bl
	}
	aj = ai
bm:
	cG = base.B2i32(c < cF) & base.B2i32(cF < base.I32_extend8_s(aj))
	if cG != 0 {
		goto bn
	}
	cH = cD
bo:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	cJ = base.I32_extend8_s(cI)
	if cG != 0 {
		goto bp
	}
	ak = aj
bq:
	cK = base.B2i32(c < cJ) & base.B2i32(cJ < base.I32_extend8_s(ak))
	if cK != 0 {
		goto br
	}
	cL = cH
bs:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	cN = base.I32_extend8_s(cM)
	if cK != 0 {
		goto bt
	}
	al = ak
bu:
	cO = base.B2i32(c < cN) & base.B2i32(cN < base.I32_extend8_s(al))
	if cO != 0 {
		goto bv
	}
	am = cL
bw:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	cP = base.I32_extend8_s(eW)
	if cO != 0 {
		goto bx
	}
	cQ = al
by:
	if cP < base.I32_extend8_s(cQ) {
		goto bz
	}
	cR = am
bA:
	if c < cP {
		goto bB
	}
	an = am
bC:
	if 0 <= an {
		goto bD
	}
bE:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	eY = eX + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(eY)
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	ao = eZ
	goto B
X:
	Q = bp
	goto Y
Z:
	bt = 1
	goto aa
ab:
	R = bq
	goto ac
ad:
	bx = 2
	goto ae
af:
	S = bu
	goto ag
ah:
	bB = 3
	goto ai
aj:
	T = by
	goto ak
al:
	bF = 4
	goto am
an:
	U = bC
	goto ao
ap:
	bJ = 5
	goto aq
ar:
	V = bG
	goto as
at:
	bN = 6
	goto au
av:
	W = bK
	goto aw
ax:
	bR = 7
	goto ay
az:
	X = bO
	goto aA
aB:
	bV = 8
	goto aC
aD:
	Y = bS
	goto aE
aF:
	bZ = 9
	goto aG
aH:
	Z = bW
	goto aI
aJ:
	b3 = 10
	goto aK
aL:
	aa = b0
	goto aM
aN:
	b7 = 11
	goto aO
aP:
	ab = b4
	goto aQ
aR:
	cb = 12
	goto aS
aT:
	ac = b8
	goto aU
aV:
	cf = 13
	goto aW
aX:
	ad = cc
	goto aY
aZ:
	cj = 14
	goto a0
a1:
	ae = cg
	goto a2
a3:
	cn = 15
	goto a4
a5:
	af = ck
	goto a6
a7:
	cr = 16
	goto a8
a9:
	ag = co
	goto ba
bb:
	cv = 17
	goto bc
bd:
	ah = cs
	goto be
bf:
	cz = 18
	goto bg
bh:
	ai = cw
	goto bi
bj:
	cD = 19
	goto bk
bl:
	aj = cA
	goto bm
bn:
	cH = 20
	goto bo
bp:
	ak = cE
	goto bq
br:
	cL = 21
	goto bs
bt:
	al = cI
	goto bu
bv:
	am = 22
	goto bw
bx:
	cQ = cM
	goto by
bz:
	cR = 23
	goto bA
bB:
	an = cR
	goto bC
bD:
	cS = 1
	cT = c + cS
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(cT)
	*(*uint8)(unsafe.Add(a, uint32(an+(l0+100)))) = uint8(cT)
	cU = bo - cS
	if cU != 0 {
		bo = cU
		goto W
	}
	goto bE
C:
	e1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(e1)
	cW = 24
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	d = base.I32_extend8_s(e2)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	e3 = base.B2i32(base.I32_extend8_s(w) <= d)
	cX = 127
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	cZ = base.I32_extend8_s(cY)
	if base.I32_extend8_s(w) <= d {
		goto bG
	}
	aq = w
bH:
	c0 = base.B2i32(d < cZ) & base.B2i32(cZ < base.I32_extend8_s(aq))
	if c0 != 0 {
		goto bI
	}
	c1 = 0 - (e3 | base.B2i32(w == cX))
bJ:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	c3 = base.I32_extend8_s(c2)
	if c0 != 0 {
		goto bK
	}
	ar = aq
bL:
	c4 = base.B2i32(d < c3) & base.B2i32(c3 < base.I32_extend8_s(ar))
	if c4 != 0 {
		goto bM
	}
	c5 = c1
bN:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	c7 = base.I32_extend8_s(c6)
	if c4 != 0 {
		goto bO
	}
	as = ar
bP:
	c8 = base.B2i32(d < c7) & base.B2i32(c7 < base.I32_extend8_s(as))
	if c8 != 0 {
		goto bQ
	}
	c9 = c5
bR:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	db = base.I32_extend8_s(da)
	if c8 != 0 {
		goto bS
	}
	at = as
bT:
	dc = base.B2i32(d < db) & base.B2i32(db < base.I32_extend8_s(at))
	if dc != 0 {
		goto bU
	}
	dd = c9
bV:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	df = base.I32_extend8_s(de)
	if dc != 0 {
		goto bW
	}
	au = at
bX:
	dg = base.B2i32(d < df) & base.B2i32(df < base.I32_extend8_s(au))
	if dg != 0 {
		goto bY
	}
	dh = dd
bZ:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	dj = base.I32_extend8_s(di)
	if dg != 0 {
		goto b0
	}
	av = au
b1:
	dk = base.B2i32(d < dj) & base.B2i32(dj < base.I32_extend8_s(av))
	if dk != 0 {
		goto b2
	}
	dl = dh
b3:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	dn = base.I32_extend8_s(dm)
	if dk != 0 {
		goto b4
	}
	aw = av
b5:
	do = base.B2i32(d < dn) & base.B2i32(dn < base.I32_extend8_s(aw))
	if do != 0 {
		goto b6
	}
	dp = dl
b7:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	dr = base.I32_extend8_s(dq)
	if do != 0 {
		goto b8
	}
	ax = aw
b9:
	ds = base.B2i32(d < dr) & base.B2i32(dr < base.I32_extend8_s(ax))
	if ds != 0 {
		goto ca
	}
	dt = dp
cb:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	dv = base.I32_extend8_s(du)
	if ds != 0 {
		goto cc
	}
	ay = ax
cd:
	dw = base.B2i32(d < dv) & base.B2i32(dv < base.I32_extend8_s(ay))
	if dw != 0 {
		goto ce
	}
	dx = dt
cf:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	dz = base.I32_extend8_s(dy)
	if dw != 0 {
		goto cg
	}
	az = ay
ch:
	dA = base.B2i32(d < dz) & base.B2i32(dz < base.I32_extend8_s(az))
	if dA != 0 {
		goto ci
	}
	dB = dx
cj:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	dD = base.I32_extend8_s(dC)
	if dA != 0 {
		goto ck
	}
	aA = az
cl:
	dE = base.B2i32(d < dD) & base.B2i32(dD < base.I32_extend8_s(aA))
	if dE != 0 {
		goto cm
	}
	dF = dB
cn:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	dH = base.I32_extend8_s(dG)
	if dE != 0 {
		goto co
	}
	aB = aA
cp:
	dI = base.B2i32(d < dH) & base.B2i32(dH < base.I32_extend8_s(aB))
	if dI != 0 {
		goto cq
	}
	dJ = dF
cr:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	dL = base.I32_extend8_s(dK)
	if dI != 0 {
		goto cs
	}
	aC = aB
ct:
	dM = base.B2i32(d < dL) & base.B2i32(dL < base.I32_extend8_s(aC))
	if dM != 0 {
		goto cu
	}
	dN = dJ
cv:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	dP = base.I32_extend8_s(dO)
	if dM != 0 {
		goto cw
	}
	aD = aC
cx:
	dQ = base.B2i32(d < dP) & base.B2i32(dP < base.I32_extend8_s(aD))
	if dQ != 0 {
		goto cy
	}
	dR = dN
cz:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	dT = base.I32_extend8_s(dS)
	if dQ != 0 {
		goto cA
	}
	aE = aD
cB:
	dU = base.B2i32(d < dT) & base.B2i32(dT < base.I32_extend8_s(aE))
	if dU != 0 {
		goto cC
	}
	dV = dR
cD:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	dX = base.I32_extend8_s(dW)
	if dU != 0 {
		goto cE
	}
	aF = aE
cF:
	dY = base.B2i32(d < dX) & base.B2i32(dX < base.I32_extend8_s(aF))
	if dY != 0 {
		goto cG
	}
	dZ = dV
cH:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	d1 = base.I32_extend8_s(d0)
	if dY != 0 {
		goto cI
	}
	aG = aF
cJ:
	d2 = base.B2i32(d < d1) & base.B2i32(d1 < base.I32_extend8_s(aG))
	if d2 != 0 {
		goto cK
	}
	d3 = dZ
cL:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	d5 = base.I32_extend8_s(d4)
	if d2 != 0 {
		goto cM
	}
	aH = aG
cN:
	d6 = base.B2i32(d < d5) & base.B2i32(d5 < base.I32_extend8_s(aH))
	if d6 != 0 {
		goto cO
	}
	d7 = d3
cP:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	d9 = base.I32_extend8_s(d8)
	if d6 != 0 {
		goto cQ
	}
	aI = aH
cR:
	ea = base.B2i32(d < d9) & base.B2i32(d9 < base.I32_extend8_s(aI))
	if ea != 0 {
		goto cS
	}
	eb = d7
cT:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	ed = base.I32_extend8_s(ec)
	if ea != 0 {
		goto cU
	}
	aJ = aI
cV:
	ee = base.B2i32(d < ed) & base.B2i32(ed < base.I32_extend8_s(aJ))
	if ee != 0 {
		goto cW
	}
	ef = eb
cX:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	eh = base.I32_extend8_s(eg)
	if ee != 0 {
		goto cY
	}
	aK = aJ
cZ:
	ei = base.B2i32(d < eh) & base.B2i32(eh < base.I32_extend8_s(aK))
	if ei != 0 {
		goto c0
	}
	ej = ef
c1:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	el = base.I32_extend8_s(ek)
	if ei != 0 {
		goto c2
	}
	aL = aK
c3:
	em = base.B2i32(d < el) & base.B2i32(el < base.I32_extend8_s(aL))
	if em != 0 {
		goto c4
	}
	aM = ej
c5:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	en = base.I32_extend8_s(e4)
	if em != 0 {
		goto c6
	}
	eo = aL
c7:
	if en < base.I32_extend8_s(eo) {
		goto c8
	}
	ep = aM
c9:
	if d < en {
		goto da
	}
	aN = aM
db:
	if 0 <= aN {
		goto dc
	}
e:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	e6 = e5 + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(e6)
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	aO = e8
	et = e7 & -12
	goto D
bG:
	aq = cX
	goto bH
bI:
	c1 = 1
	goto bJ
bK:
	ar = cY
	goto bL
bM:
	c5 = 2
	goto bN
bO:
	as = c2
	goto bP
bQ:
	c9 = 3
	goto bR
bS:
	at = c6
	goto bT
bU:
	dd = 4
	goto bV
bW:
	au = da
	goto bX
bY:
	dh = 5
	goto bZ
b0:
	av = de
	goto b1
b2:
	dl = 6
	goto b3
b4:
	aw = di
	goto b5
b6:
	dp = 7
	goto b7
b8:
	ax = dm
	goto b9
ca:
	dt = 8
	goto cb
cc:
	ay = dq
	goto cd
ce:
	dx = 9
	goto cf
cg:
	az = du
	goto ch
ci:
	dB = 10
	goto cj
ck:
	aA = dy
	goto cl
cm:
	dF = 11
	goto cn
co:
	aB = dC
	goto cp
cq:
	dJ = 12
	goto cr
cs:
	aC = dG
	goto ct
cu:
	dN = 13
	goto cv
cw:
	aD = dK
	goto cx
cy:
	dR = 14
	goto cz
cA:
	aE = dO
	goto cB
cC:
	dV = 15
	goto cD
cE:
	aF = dS
	goto cF
cG:
	dZ = 16
	goto cH
cI:
	aG = dW
	goto cJ
cK:
	d3 = 17
	goto cL
cM:
	aH = d0
	goto cN
cO:
	d7 = 18
	goto cP
cQ:
	aI = d4
	goto cR
cS:
	eb = 19
	goto cT
cU:
	aJ = d8
	goto cV
cW:
	ef = 20
	goto cX
cY:
	aK = ec
	goto cZ
c0:
	ej = 21
	goto c1
c2:
	aL = eg
	goto c3
c4:
	aM = 22
	goto c5
c6:
	eo = ek
	goto c7
c8:
	ep = 23
	goto c9
da:
	aN = ep
	goto db
dc:
	eq = 1
	er = d + eq
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(er)
	*(*uint8)(unsafe.Add(a, uint32(aN+(l0+100)))) = uint8(er)
	es = cW - eq
	if es != 0 {
		cW = es
		goto bF
	}
	goto e
	goto e
}
func Fn9783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, d, g, N, p, q, O, P, Q, k, R, c, S, aP, h, l int32
	var r, s, T, U, aQ, n, V, aR, aS, W, X, o, aT, Y, aU, Z int32
	var aa, aV, aW, aX, aY, aZ, i, a0, t, u, ab, ac, a1, ad, v, a2 int32
	var ae, w, x, a3, y, a4, af, a5, a6, ag, a7, ah, a8, ai, z, aj int32
	var ak, a9, ba, bb, bc, al, bd, am, be, an, A, B, ao, ap, bf, aq int32
	var bg, ar, bh, as, bi, bj, bk, bl, at, bm, au, bn, av, bo, aw, e int32
	var C, ax, ay, D, az, aA, bp, E, aB, bq, F, aC, br, aD, bs, j int32
	var G, aE, H, aF, f, I, aG, aH, J, aI, aJ, bt, K, aK, bu, L int32
	var aL, bv, aM int32
	var aN, bw, bx int64
	_, _, _, _, _ = aU, aV, aX, aZ, a0
	aO = m.G0
	d = aO - 272
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 25879776
	m.StepsLeft = b - 1
	g = Fn9504(m, d+44, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = 25882852
	N = 12
	p = l2 + N
	q = g + N
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(O)
	P = 2
	if O != 0 {
		p = p + P
		q = q + P
		goto n
	}
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25543456
	k = 12
	m.StepsLeft = b - 1
	Fn8478(m, d+k, l1+1932)
	a = m.M
	b = m.StepsLeft
	R = l0 + 44
	c = d - -64
	S = d + 8
	aP = m.G0
	h = aP - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 25879776
	m.StepsLeft = b - 1
	l = Fn9504(m, h+k, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = 25882852
	r = g + k
	s = l + k
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(T)
	U = 2
	if T != 0 {
		r = r + U
		s = s + U
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25879776
	m.StepsLeft = b - 1
	aQ = Fn9504(m, c+4, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 25882852
	n = 12
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(h+12+n))))
	*(*uint16)(unsafe.Add(a, uint32(c+n+4))) = uint16(V)
	if V != 0 {
		n = n + 2
		goto p
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	switch aR {
	case 0:
		o = 8637602
		goto b
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	i = c + 4
	if R != i {
		goto t
	}
u:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a1 == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ad == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = v
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(a2)
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	w = c + 33
	if ae == w {
		goto v
	}
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	y = ae
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = a4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if a5&4 == af {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ag = a6 - 4
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ai = a8 - 4
	if ai == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
c:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+84)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+124)) = uint16(z)
	aj = base.I32_extend16_s(z)
	if z&2 != 0 {
		goto w
	}
	bw = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = bw
	if aj < 0 {
		goto x
	}
y:
	ba = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(ba)
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = 0
d:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if bb&4 == 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	al = bc - 4
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bd - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	an = be - 4
	if an == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
e:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c)+148)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+188)) = uint16(A)
	B = base.I32_extend16_s(A)
	if A&2 != 0 {
		goto z
	}
	bx = *(*int64)(unsafe.Add(a, uint32(c)+156))
	*(*int64)(unsafe.Add(a, uint32(l0)+196)) = bx
	if B < 0 {
		goto A
	}
B:
	bj = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(bj)
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25837860
a:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25837860
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if bk&4 == 0 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+96))
	at = bl - 4
	bm = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bm - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if au != 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+96))
	av = bn - 4
	if av == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
f:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if bo == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aw == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25879776
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if e != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25543456
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if bs != 2 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if j == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aE = 0
	if base.B2i32(G == aE)|base.B2i32(G == 25542640) == aE {
		goto E
	}
F:
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aF = 0
	if base.B2i32(H == aF)|base.B2i32(H == 25542640) == aF {
		goto G
	}
H:
	if j == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25879776
	f = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if f != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l3
	m.G0 = d + 272
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	aT = Fn1018(m, o)
	a = m.M
	b = m.StepsLeft
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 33
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(Y)
	m.StepsLeft = b - 1
	aU = Fn8440(m, c+24, o, aT, l5)
	a = m.M
	b = m.StepsLeft
	Z = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Z
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(aa)
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(aa)
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = aN
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = aN
	m.StepsLeft = b - 1
	aV = Fn9506(m, l)
	a = m.M
	b = m.StepsLeft
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2424)))
	if aW != 0 {
		goto K
	}
L:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2425)))
	if aY != 0 {
		goto M
	}
N:
	m.G0 = h + 32
	goto s
q:
	o = d + 27
	goto b
r:
	aS = *(*int32)(unsafe.Add(a, uint32(S)+28))
	W = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if W != 0 {
		goto O
	}
	X = 8637602
P:
	o = X
	goto b
O:
	X = W
	goto P
K:
	m.StepsLeft = b - 1
	aX = Fn8750(m, c+80, l1+516, 0)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	m.StepsLeft = b - 1
	aZ = Fn8750(m, c+144, l1+580, 0)
	a = m.M
	b = m.StepsLeft
	goto N
t:
	m.StepsLeft = b - 1
	a0 = Fn9504(m, R, i)
	a = m.M
	b = m.StepsLeft
	t = c + 16
	u = l0 + 56
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ab)
	ac = 2
	if ab != 0 {
		t = t + ac
		u = u + ac
		goto Q
	}
	goto u
v:
	x = l0 + 73
	if v == 0 {
		y = x
		goto i
	}
	base.MemoryCopy(m, x, w, v)
	y = x
	goto i
w:
	if l0 == c-40 {
		goto d
	}
	ak = aj >> 5 << 1
	if ak == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+126, c+86, ak)
	goto d
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = a9
	goto y
z:
	ao = c + 144
	if ao == l0+184 {
		goto k
	}
	ap = B >> 5 << 1
	if ap == 0 {
		goto k
	}
	base.MemoryCopy(m, l0+190, c+150, ap)
k:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 25837860
	if B&4 == 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+160))
	aq = bf - 4
	bg = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bg - 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if ar != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+160))
	as = bh - 4
	if as == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = bi
	goto B
C:
	C = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ax = 0
	if base.B2i32(C == ax)|base.B2i32(C == 25542640) == ax {
		goto R
	}
S:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 0 < ay {
		goto T
	}
U:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if br == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aD == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
l:
	if e != 25542640 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	goto D
R:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	D = 0
	az = ay
	aA = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(bp+D)))
	aB = 0
	if base.B2i32(E == aB)|base.B2i32(E == 25542640) == aB {
		goto Y
	}
	F = az
Z:
	aC = aA + 1
	if aC < F {
		D = D + 4
		az = F
		aA = aC
		goto X
	}
	goto U
Y:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = bq
	goto Z
V:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto W
E:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	I = *(*int32)(unsafe.Add(a, uint32(f)+52))
	aG = 0
	if base.B2i32(I == aG)|base.B2i32(I == 25542640) == aG {
		goto aa
	}
ab:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 0 < aH {
		goto ac
	}
ad:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bv == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aM == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
m:
	if f != 25542640 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	goto J
aa:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	J = 0
	aI = aH
	aJ = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(bt+J)))
	aK = 0
	if base.B2i32(K == aK)|base.B2i32(K == 25542640) == aK {
		goto ah
	}
	L = aI
ai:
	aL = aJ + 1
	if aL < L {
		J = J + 4
		aI = L
		aJ = aL
		goto ag
	}
	goto ad
ah:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = bu
	goto ai
ae:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto af
}
func Fn9831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, an, c, ao, ap, aq, f, ar, as, at, au, av, aw, E, F, j int32
	var p, G, ax, q, H, I, g, J, K, d, ay, az, aA, L, N, e int32
	var h, r, O, aB, aC, aD, P, s, Q, t, R, aE, u, aF, aG, S int32
	var v, T, aH, U, aI, aJ, i, V, w, W, aK, X, x, aL, aM, Y int32
	var y, Z, aN, aa, aO, aP, k, ab, aQ, ac, z, aR, aS, ad, A, ae int32
	var aT, af, aU, aV, l, ag, ah, aW, ai, B, aX, aY, aj, C, ak, aZ int32
	var al, a0, a1, n, D, a2, am int32
	_, _, _, _, _, _, _, _, _, _ = aD, aE, aI, aK, aO, aQ, aU, aW, a0, a2
	o = 0
	an = m.G0
	c = an - 16
	m.G0 = c
	if l2 == 1 {
		ao = *(*int32)(unsafe.Add(b, uint32(l0)))
		ap = *(*int32)(unsafe.Add(b, uint32(ao)+24))
		m.StepsLeft = a - 1
		aq = m.T0[ap].(func(*base.Module, int32) int32)(m, l0)
		b = m.M
		a = m.StepsLeft
		f = aq ^ 1
	} else {
		f = o
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l0)))
	as = *(*int32)(unsafe.Add(b, uint32(ar)+28))
	m.StepsLeft = a - 1
	at = m.T0[as].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	if at == 0 {
		j = o
		p = o
	} else {
		if l2 == 2 {
			j = 512
			p = 1
		} else {
			au = *(*int32)(unsafe.Add(b, uint32(l0)))
			av = *(*int32)(unsafe.Add(b, uint32(au)+32))
			m.StepsLeft = a - 1
			aw = m.T0[av].(func(*base.Module, int32) int32)(m, l0)
			b = m.M
			a = m.StepsLeft
			E = aw & (l3 | f)
			if E != 0 {
				F = 512
			} else {
				F = 0
			}
			j = F
			p = E
		}
	}
	G = 0
	ax = base.B2i32(l2 == 2)
	if p|base.B2i32(l1 == G) != 0 {
		q = G
	} else {
		q = l3 | ax | f
	}
	if l4 != 8 {
		H = l4
	} else {
		H = 0
	}
	if l1 != 0 {
		I = j | 256
	} else {
		I = j
	}
	g = H | I
	if l3 != 0 {
		if f != 0 {
			d = 25888166
		} else {
			if l2 == 2 {
				J = 25888172
			} else {
				J = 25888178
			}
			d = J
		}
	} else {
		if f != 0 {
			K = 25888142
		} else {
			K = 25888138
		}
		d = K
	}
	ay = *(*int32)(unsafe.Add(b, uint32(l0)))
	az = *(*int32)(unsafe.Add(b, uint32(ay)+12))
	m.StepsLeft = a - 1
	aA = m.T0[az].(func(*base.Module, int32, int32) int32)(m, l0, g)
	b = m.M
	a = m.StepsLeft
	L = int32(*(*uint16)(unsafe.Add(b, uint32(l7)+4)))
	if L&1 != 0 {
		N = 2
	} else {
		N = L & 30
	}
	*(*uint16)(unsafe.Add(b, uint32(l7)+4)) = uint16(N)
	e = aA + q
	if e <= 0 {
	} else {
		h = d + 2
		if q != 0 {
			r = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				O = r + 2
				aB = int32(*(*uint16)(unsafe.Add(b, uint32(r+d))))
				if aB != 0 {
					r = O
					continue
				}
				break
				break
			}
			if O != 4 {
				aC = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
				*(*uint16)(unsafe.Add(b, uint32(c)+12)) = uint16(aC)
				m.StepsLeft = a - 1
				aD = Fn8749(m, l7, c+12, 0, 1)
				b = m.M
				a = m.StepsLeft
				P = h
			} else {
				P = d
			}
			s = int32(*(*uint16)(unsafe.Add(b, uint32(P))))
			if s == 37 {
				Q = 8240
			} else {
				Q = s
			}
			if l5 != 0 {
				t = Q
			} else {
				t = s
			}
			if t&65535 == 164 {
				R = l6
			} else {
				R = 0
			}
			if R == 0 {
				*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(t)
				m.StepsLeft = a - 1
				aE = Fn8749(m, l7, c+14, 0, 1)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			if e == 1 {
			} else {
				u = 1
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					aF = *(*int32)(unsafe.Add(b, uint32(l0)))
					aG = *(*int32)(unsafe.Add(b, uint32(aF)+8))
					m.StepsLeft = a - 1
					S = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, u-1)
					b = m.M
					a = m.StepsLeft
					if S != 45 {
						i = S
					} else {
						v = 0
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							T = v + 2
							aH = int32(*(*uint16)(unsafe.Add(b, uint32(v+d))))
							if aH != 0 {
								v = T
								continue
							}
							break
							break
						}
						U = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
						if T == 4 {
							i = U
						} else {
							*(*uint16)(unsafe.Add(b, uint32(c)+12)) = uint16(U)
							m.StepsLeft = a - 1
							aI = Fn8749(m, l7, c+12, 0, 1)
							b = m.M
							a = m.StepsLeft
							aJ = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
							i = aJ
						}
					}
					if i&65535 == 37 {
						V = 8240
					} else {
						V = i
					}
					if l5 != 0 {
						w = V
					} else {
						w = i
					}
					if w&65535 == 164 {
						W = l6
					} else {
						W = 0
					}
					if W == 0 {
						*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(w)
						m.StepsLeft = a - 1
						aK = Fn8749(m, l7, c+14, 0, 1)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					X = u + 1
					if X != e {
						u = X
						continue
					}
					break
					break
				}
			}
		} else {
			if l5 == 0 {
				x = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					aL = *(*int32)(unsafe.Add(b, uint32(l0)))
					aM = *(*int32)(unsafe.Add(b, uint32(aL)+8))
					m.StepsLeft = a - 1
					Y = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, x)
					b = m.M
					a = m.StepsLeft
					if Y != 45 {
						k = Y
					} else {
						y = 0
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							Z = y + 2
							aN = int32(*(*uint16)(unsafe.Add(b, uint32(y+d))))
							if aN != 0 {
								y = Z
								continue
							}
							break
							break
						}
						aa = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
						if Z == 4 {
							k = aa
						} else {
							*(*uint16)(unsafe.Add(b, uint32(c)+12)) = uint16(aa)
							m.StepsLeft = a - 1
							aO = Fn8749(m, l7, c+12, 0, 1)
							b = m.M
							a = m.StepsLeft
							aP = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
							k = aP
						}
					}
					if k&65535 == 164 {
						ab = l6
					} else {
						ab = 0
					}
					if ab == 0 {
						*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(k)
						m.StepsLeft = a - 1
						aQ = Fn8749(m, l7, c+14, 0, 1)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					ac = x + 1
					if ac != e {
						x = ac
						continue
					}
					break
					break
				}
			} else {
				if l6 == 0 {
					z = 0
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						aR = *(*int32)(unsafe.Add(b, uint32(l0)))
						aS = *(*int32)(unsafe.Add(b, uint32(aR)+8))
						m.StepsLeft = a - 1
						ad = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, z)
						b = m.M
						a = m.StepsLeft
						if ad != 45 {
							l = ad
						} else {
							A = 0
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								ae = A + 2
								aT = int32(*(*uint16)(unsafe.Add(b, uint32(A+d))))
								if aT != 0 {
									A = ae
									continue
								}
								break
								break
							}
							af = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
							if ae == 4 {
								l = af
							} else {
								*(*uint16)(unsafe.Add(b, uint32(c)+12)) = uint16(af)
								m.StepsLeft = a - 1
								aU = Fn8749(m, l7, c+12, 0, 1)
								b = m.M
								a = m.StepsLeft
								aV = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
								l = aV
							}
						}
						if l&65535 == 37 {
							ag = 8240
						} else {
							ag = l
						}
						*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(ag)
						ah = 1
						m.StepsLeft = a - 1
						aW = Fn8749(m, l7, c+14, 0, ah)
						b = m.M
						a = m.StepsLeft
						ai = z + ah
						if ai != e {
							z = ai
							continue
						}
						break
						break
					}
				} else {
					B = 0
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						aX = *(*int32)(unsafe.Add(b, uint32(l0)))
						aY = *(*int32)(unsafe.Add(b, uint32(aX)+8))
						m.StepsLeft = a - 1
						aj = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, B)
						b = m.M
						a = m.StepsLeft
						if aj != 45 {
							n = aj
						} else {
							C = 0
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								ak = C + 2
								aZ = int32(*(*uint16)(unsafe.Add(b, uint32(C+d))))
								if aZ != 0 {
									C = ak
									continue
								}
								break
								break
							}
							al = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
							if ak == 4 {
								n = al
							} else {
								*(*uint16)(unsafe.Add(b, uint32(c)+12)) = uint16(al)
								m.StepsLeft = a - 1
								a0 = Fn8749(m, l7, c+12, 0, 1)
								b = m.M
								a = m.StepsLeft
								a1 = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
								n = a1
							}
						}
						if n&65535 == 37 {
							D = 8240
						} else {
							D = n
						}
						if D&65535 != 164 {
							*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(D)
							m.StepsLeft = a - 1
							a2 = Fn8749(m, l7, c+14, 0, 1)
							b = m.M
							a = m.StepsLeft
						} else {
						}
						am = B + 1
						if am != e {
							B = am
							continue
						}
						break
						break
					}
				}
			}
		}
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
}
func Fn9839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, aK, aL, aM, aN, i, aO, aP, v, o, N, aQ, w, O, aR, P int64
	var x, Q, aS, R, y, S, T, U, V, W, X, Y, z, Z, aa, ab int64
	var ac, ad, ae, h, p, af int64
	var aT, b, aU, aV, A, B, C, aW, ag, D, ah, ai, aj, aX, aY, aZ int32
	var a0, a1, a2, q, r, a3, a4, d, a5, a6, E, ak, al, am, a7, F int32
	var a8, an, a9, ba, ao, bb, G, bc, bd, be, bf, H, ap, s, e, I int32
	var j, J, aq, f, ar, as, at, au, av, aw, K, ax, t, u, ay, k int32
	var bg, az, L, aA, aB, aC, aD, aE, aF, g, bh, aG, aH, bi int32
	var l, aI, aJ float64
	_ = bh
	n = 0
	aT = m.G0
	b = aT + -64
	m.G0 = b
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aU == 9 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l2 + 12
	m.StepsLeft = c - 1
	B = Fn8574(m, A, l3)
	a = m.M
	c = m.StepsLeft
	C = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if C < aW {
		g = C
		goto b
	}
	switch aV {
	case 0:
		ag = 4
		D = B
		goto c
	case 1:
		goto i
	default:
		ai = 16
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ai
	g = C
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
	bh = base.B2i32(uint32(g) < 1000)
	if uint32(g) < 1000 {
		goto k
	}
	aG = 9
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG
	if uint32(g) < 1000 {
		goto m
	}
	aH = 65810
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aH
o:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bi
p:
	m.G0 = b - -64
	m.StepsLeft = c
	return
h:
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto p
q:
	aj = *(*int32)(unsafe.Add(a, uint32(B+ag)))
	if 2 <= aj {
		goto r
	}
	l = float64(0)
s:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch aY {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	q = 0
d:
	if base.F64_eq(l, float64(0)) != 0 {
		g = q
		goto b
	}
	if base.F64_gt(l, float64(0)) == 0 {
		goto v
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25882208
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(r)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(r)
	if base.F64_lt(l, math.Float64frombits(uint64(0x7ff0000000000000))) == r {
		goto w
	}
	m.StepsLeft = c - 1
	Fn9530(m, b, l)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9517(m, b)
	a = m.M
	c = m.StepsLeft
x:
	a4 = m.G0
	d = a4 - 80
	m.G0 = d
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if a5 != 0 {
		goto y
	}
z:
	m.G0 = d + 80
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = s + e
	j = I - 1
	if j < 0 {
		h = n
		k = ap
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if ap&1 != 0 {
		goto A
	}
	y = base.I64_extend_i32_u(j)
	if j != 0 {
		goto B
	}
	ac = n
	ad = y
C:
	ay = base.I32_wrap_i64(ad) - s
	if uint32(ay) <= 15 {
		goto D
	}
	ae = 0
E:
	h = ac*10 + ae
	k = 0
a:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bg&1 != 0 {
		goto F
	}
	p = h
G:
	if p == 5 {
		goto H
	}
	az = 5
I:
	L = 0
	if k&1 == L {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aA == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, aA)
	a = m.M
	c = m.StepsLeft
e:
	if L < base.I32_extend16_s(H) {
		goto J
	}
	aB = L - H
K:
	if p == 1 {
		goto L
	}
	aC = az
M:
	aD = aB
	aE = H
	af = p
	aF = aC
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(aD)
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(aE)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF
	goto o
c:
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(ah) <= 9 {
		goto q
	}
	ai = 3
	goto j
i:
	ag = 12
	D = B + 8
	goto c
r:
	aX = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[113])))
	l = base.F64_div(base.F64_convert_i32_u(aj), base.F64_convert_i32_s(aX))
	goto s
u:
	m.StepsLeft = c - 1
	a1 = Fn8574(m, A, l3)
	a = m.M
	c = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	q = a2
	goto d
t:
	m.StepsLeft = c - 1
	aZ = Fn8574(m, A, l3)
	a = m.M
	c = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	q = a0
	goto d
v:
	aD = q
	aE = D
	af = 65810
	aF = 9
	goto N
w:
	a3 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(a3)
	goto x
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aI = *(*float64)(unsafe.Add(a, uint32(b)+24))
	if base.F64_ne(aI, float64(0)) != 0 {
		goto O
	}
	an = 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = an
	a9 = 48
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = an
f:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if ba == 1 {
		goto P
	}
Q:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	bc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = c - 1
	Fn9531(m, b, d+32, bc, bd)
	a = m.M
	c = m.StepsLeft
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+57)) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf + a6
	goto z
O:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 18
	E = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = E
	aO = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aO
	aJ = base.F64_abs(aI)
	ak = 0
	al = d + 28
	am = d + 24
	m.StepsLeft = c - 1
	a7 = Fn10887(m, aJ, ak, ak, d+16, al, am)
	a = m.M
	c = m.StepsLeft
	if a7 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 18
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = E
	aP = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aP
	F = 0
	m.StepsLeft = c - 1
	Fn10875(m, aJ, F, F, d+8, al, am)
	a = m.M
	c = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*uint8)(unsafe.Add(a, uint32(E+a8))) = uint8(F)
	goto f
P:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ao != 25542640 {
		goto R
	}
S:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(bb)
	goto Q
R:
	m.StepsLeft = c - 1
	Fn1062(m, ao)
	a = m.M
	c = m.StepsLeft
	goto S
A:
	J = base.I32_wrap_i64(o)
	if j != 0 {
		goto T
	}
	Q = n
	aw = j
U:
	K = aw - s
	if base.B2i32(K < 0)|base.B2i32(e <= K) != 0 {
		goto V
	}
	aS = int64(*(*int8)(unsafe.Add(a, uint32(K+J))))
	R = aS
W:
	h = R + Q*10
	k = 1
	goto a
T:
	aq = I & -2
	f = e - 2
	N = n
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ar = f + 1
	if ar < 0 {
		w = 0
		goto g
	}
	if e <= ar {
		w = 0
		goto g
	}
	aQ = int64(*(*int8)(unsafe.Add(a, uint32(f+J+1))))
	w = aQ
g:
	O = 10
	as = 0
	if base.B2i32(f < as)|base.B2i32(e <= f) == as {
		goto Y
	}
	P = 0
Z:
	at = 2
	au = f - at
	x = P + (w+N*O)*O
	av = aq - at
	if av != 0 {
		aq = av
		f = au
		N = x
		goto X
	}
	if I&1 == 0 {
		h = x
		k = 1
		goto a
	}
	Q = x
	aw = au + s + 1
	goto U
Y:
	aR = int64(*(*int8)(unsafe.Add(a, uint32(f+J))))
	P = aR
	goto Z
V:
	R = 0
	goto W
B:
	S = 1
	T = y + S
	ax = 2
	t = e<<(uint(ax)%32) - 8
	u = e - ax
	U = 0
	V = y
	W = T & 4294967294
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(u+1) <= 15 {
		goto ab
	}
	X = 0
ac:
	if uint32(u) <= 15 {
		goto ad
	}
	Y = 0
ae:
	z = (U*10+X)*10 + Y
	Z = 2
	aa = V - Z
	ab = W - Z
	if base.B2i32(ab == 0) == 0 {
		t = t - 8
		u = u - 2
		U = z
		V = aa
		W = ab
		goto aa
	}
	if T&S == 0 {
		h = z
		k = 0
		goto a
	}
	ac = z
	ad = aa
	goto C
ab:
	X = int64(uint64(o)>>(uint(base.I64_extend_i32_u(t+4))%64)) & 15
	goto ac
ad:
	Y = int64(uint64(o)>>(uint(base.I64_extend_i32_u(t))%64)) & 15
	goto ae
D:
	ae = int64(uint64(o)>>(uint(base.I64_extend_i32_u(ay<<2))%64)) & 15
	goto E
F:
	p = 0 - h
	goto G
H:
	az = 7
	goto I
J:
	aB = 0
	goto K
L:
	aC = 6
	goto M
k:
	aG = 2
	goto l
m:
	aH = g&65535 | g<<16
	goto n
}
func Fn10311(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, d, D, e, E, f, F, g, G, h, H, i, I, j int32
	var J, k, K, l, L, n, N, o, O, p, P, q, Q, r, R, s int32
	var S, t, T, u, U, v, V, w, W, x, X, y, Y, z, Z, A int32
	*(*int32)(unsafe.Add(a, uint32(l0)+860)) = 25898160
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+900)))
	if B == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+892))
		if c == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, c)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+860)) = 25900184
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+872)))
	if C == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+864))
		if d == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, d)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+808)) = 25898160
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+848)))
	if D == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+840))
		if e == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+808)) = 25900184
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+820)))
	if E == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+812))
		if f == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, f)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = 25898160
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+796)))
	if F == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+788))
		if g == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, g)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = 25900184
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+768)))
	if G == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+760))
		if h == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, h)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+704)) = 25898160
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+744)))
	if H == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+736))
		if i == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, i)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+704)) = 25900184
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+716)))
	if I == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+708))
		if j == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, j)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+652)) = 25898160
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+692)))
	if J == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+684))
		if k == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, k)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+652)) = 25900184
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+664)))
	if K == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+656))
		if l == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, l)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = 25898160
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+640)))
	if L == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+632))
		if n == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, n)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = 25900184
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+612)))
	if N == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+604))
		if o == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, o)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+548)) = 25898160
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+588)))
	if O == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+580))
		if p == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, p)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+548)) = 25900184
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+560)))
	if P == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+552))
		if q == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, q)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+496)) = 25898160
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+536)))
	if Q == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+528))
		if r == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, r)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+496)) = 25900184
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+508)))
	if R == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+500))
		if s == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, s)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = 25898160
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+484)))
	if S == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+476))
		if t == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, t)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = 25900184
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+456)))
	if T == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+448))
		if u == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, u)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = 25898160
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+432)))
	if U == 0 {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(l0)+424))
		if v == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, v)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = 25900184
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+404)))
	if V == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(l0)+396))
		if w == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, w)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 25898160
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if W == 0 {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(l0)+372))
		if x == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, x)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 25900184
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+352)))
	if X == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+344))
		if y == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, y)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 25898160
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+328)))
	if Y == 0 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(l0)+320))
		if z == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, z)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 25900184
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+300)))
	if Z == 0 {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(l0)+292))
		if A == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, A)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn10626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aK, d, c, P, aL, Q, aM, R, S, aN, T, aO, U, V, aP int32
	var W, aQ, X, Y, Z, aR, aS, s, e, aT, j, aa, ab, ac, aU, t int32
	var k, ad, ae, u, af, ag, ah, l, n, aV, ai, aj, v, w, x, ak int32
	var y, al, aW, z, am, A, an, ao, g, aX, o, ap, aq, B, C, aY int32
	var ar, as, D, at, E, aZ, a0, au, a1, av, aw, f, a2, ax, p, ay int32
	var az, F, G, a3, aA, aB, H, aC, I, a4, a5, h, a6, aD, q, aE int32
	var aF, J, K, L, a7, aG, aH, aI, aJ, N, a8, i, r int32
	O = 0
	aK = m.G0
	d = aK - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	if l3 == O {
		goto l
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(S)
	m.StepsLeft = b - 1
	aN = Fn10632(m, l0, l1, c, d+12)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T <= S {
		goto m
	}
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aO)
	U = aN
	V = T
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = V + c
	r = U
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return r
e:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+616)))
	if Z&1 != 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+620))
	s = base.I32_extend16_s(Z)
	if s < 0 {
		goto p
	}
	e = s >> 5
q:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	if s&2 != 0 {
		goto r
	}
	j = aT
s:
	aa = 0
	if aa < e {
		goto t
	}
	ab = aa
u:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if ac&1 != 0 {
		goto v
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = base.I32_extend16_s(ac)
	if t < 0 {
		goto w
	}
	k = t >> 5
x:
	if c < k {
		goto y
	}
	ad = k
z:
	ae = 0
	if ae <= c {
		goto A
	}
	u = ae
B:
	af = k - u
	if e < af {
		goto C
	}
	ag = af
D:
	ah = 0
	if ah <= e {
		goto E
	}
	l = ah
F:
	if j != 0 {
		goto G
	}
	n = 0
H:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t&2 != 0 {
		goto I
	}
	ai = aV
J:
	aj = u<<1 + ai
	if j != 0 {
		goto K
	}
	v = 0
L:
	w = j + v<<1
	if aj != w {
		goto M
	}
	if n < 0 {
		goto N
	}
	z = n
O:
	if z == l {
		goto f
	}
	A = base.I32_extend8_s(int32(uint32(l-z)>>24) | 1)
g:
	an = A
P:
	if an != 0 {
		goto Q
	}
	au = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+620))
	av = int32(*(*int16)(unsafe.Add(a, uint32(l0)+616)))
	if av < au {
		goto R
	}
	aw = av >> 5
S:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aw + c
	r = au
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = Y + c
	r = X
	goto b
m:
	m.StepsLeft = b - 1
	aP = Fn10633(m, l0, l1, c, d+12)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W <= 0 {
		goto e
	}
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aQ)
	X = aP
	Y = W
	goto h
l:
	P = d + 12
	m.StepsLeft = b - 1
	aL = Fn10632(m, l0, l1, c, P)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < Q {
		U = aL
		V = Q
		goto n
	}
	m.StepsLeft = b - 1
	aM = Fn10633(m, l0, l1, c, P)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < R {
		X = aM
		Y = R
		goto h
	}
	goto e
i:
	r = 0
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i + c
	goto i
c:
	if h&1 != 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = base.I32_extend16_s(h)
	if aD < 0 {
		goto T
	}
	q = aD >> 5
U:
	if c < q {
		goto V
	}
	aE = q
W:
	aF = 0
	if aF <= c {
		goto X
	}
	J = aF
Y:
	K = q - J
	L = 2
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h&L != 0 {
		goto Z
	}
	aG = a7
aa:
	aH = J<<1 + aG
	if aH != 25906912 {
		goto ab
	}
	if 1 < K {
		i = L
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = c
	goto i
k:
	i = 3
	goto a
d:
	if f&1 != 0 {
		h = f
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = base.I32_extend16_s(f)
	if ax < 0 {
		goto ac
	}
	p = ax >> 5
ad:
	if c < p {
		goto ae
	}
	ay = p
af:
	az = 0
	if az <= c {
		goto ag
	}
	F = az
ah:
	G = p - F
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f&2 != 0 {
		goto ai
	}
	aA = a3
aj:
	aB = F<<1 + aA
	if aB != 25906904 {
		goto ak
	}
	if G <= 2 {
		h = f
		goto c
	}
	goto k
o:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	an = (aR ^ -1) & 1
	goto P
p:
	e = aS
	goto q
r:
	j = l0 + 618
	goto s
t:
	ab = e
	goto u
v:
	am = 255
al:
	A = base.I32_extend8_s(am)
	goto g
w:
	k = aU
	goto x
y:
	ad = c
	goto z
A:
	u = ad
	goto B
C:
	ag = e
	goto D
E:
	l = ag
	goto F
G:
	n = ab
	goto H
f:
	am = 0
	goto al
I:
	ai = l1 + 6
	goto J
K:
	v = e & (e >> 31)
	goto L
M:
	x = 0
	m.StepsLeft = b - 1
	ak = Fn8901(m, aj, l, w, n, 65536, x, x)
	a = m.M
	b = m.StepsLeft
	if ak == x {
		goto f
	}
	A = base.I32_extend8_s(int32(uint32(ak)>>24) | 1)
	goto g
N:
	y = 0
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = y + 2
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(y+(w+v<<1)))))
	if aW != 0 {
		y = al
		goto am
	}
	z = (al - 2) >> 1
	goto O
Q:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	g = base.I32_extend16_s(ao)
	if ao&1 != 0 {
		f = g
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g < 0 {
		goto an
	}
	o = g >> 5
ao:
	if c < o {
		goto ap
	}
	ap = o
aq:
	aq = 0
	if aq <= c {
		goto ar
	}
	B = aq
as:
	C = o - B
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g&2 != 0 {
		goto at
	}
	ar = aY
au:
	as = B<<1 + ar
	if as != 25906896 {
		goto av
	}
	if C <= 2 {
		f = g
		goto d
	}
	goto k
an:
	o = aX
	goto ao
ap:
	ap = c
	goto aq
ar:
	B = ap
	goto as
at:
	ar = l1 + 6
	goto au
av:
	D = 3
	if D <= C {
		goto aw
	}
	at = C
ax:
	E = 0
	m.StepsLeft = b - 1
	aZ = Fn8901(m, as, at, 25906896, 3, 65536, E, E)
	a = m.M
	b = m.StepsLeft
	if aZ == E {
		i = D
		goto a
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	f = a0
	goto d
aw:
	at = D
	goto ax
R:
	aw = a1
	goto S
ac:
	p = a2
	goto ad
ae:
	ay = c
	goto af
ag:
	F = ay
	goto ah
ai:
	aA = l1 + 6
	goto aj
ak:
	H = 3
	if H <= G {
		goto ay
	}
	aC = G
az:
	I = 0
	m.StepsLeft = b - 1
	a4 = Fn8901(m, aB, aC, 25906904, 3, 65536, I, I)
	a = m.M
	b = m.StepsLeft
	if a4 == I {
		i = H
		goto a
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	h = a5
	goto c
ay:
	aC = H
	goto az
T:
	q = a6
	goto U
V:
	aE = c
	goto W
X:
	J = aE
	goto Y
Z:
	aG = l1 + 6
	goto aa
ab:
	aI = 2
	if aI <= K {
		goto aA
	}
	aJ = K
aB:
	N = 0
	m.StepsLeft = b - 1
	a8 = Fn8901(m, aH, aJ, 25906912, 2, 65536, N, N)
	a = m.M
	b = m.StepsLeft
	if a8 == N {
		i = L
		goto a
	}
	goto j
aA:
	aJ = aI
	goto aB
}
func Fn10632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aG, c, G, aH, t, e, V, aI, H, u, W, X, I, Y, J int32
	var aJ, v, K, aK, Z, aa, w, aL, aM, r, d, aN, j, k, l, ab int32
	var aO, ac, ad, aP, ae, af, aQ, ag, ah, aR, ai, aj, L, aS, ak, al int32
	var f, n, aT, x, N, aU, am, an, ao, ap, aV, aq, aW, y, z, A int32
	var ar, aX, as, at, aY, au, av, aZ, aw, ax, g, o, a0, a1, a2, B int32
	var O, a3, a4, a5, ay, s, a6, C, p, az, P, a7, Q, D, R, aA int32
	var aB, S, aC, T, a8, E, U, a9, aD, aE, aF, ba, bb, F, h, i int32
	q = 0
	aG = m.G0
	c = aG - 32
	m.G0 = c
	G = 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l0)+684)))
	if t < q {
		goto i
	}
	e = t >> 5
j:
	if e <= 0 {
		goto f
	}
	if t&1 == 0 {
		goto k
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aM&1 == 0 {
		F = q
		goto d
	}
f:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	d = l2 + e
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+812))
	j = c + 28
	k = c + 24
	l = c + 20
	m.StepsLeft = b - 1
	ab = Fn10636(m, l0, l1, d, aN, r, j, k, l)
	a = m.M
	b = m.StepsLeft
	if r < ab {
		f = ab
		n = G
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	ac = 0
	m.StepsLeft = b - 1
	ad = Fn10636(m, l0, l1, d, aO, ac, j, k, l)
	a = m.M
	b = m.StepsLeft
	if ac < ad {
		al = ad
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	ae = 0
	m.StepsLeft = b - 1
	af = Fn10636(m, l0, l1, d, aP, ae, j, k, l)
	a = m.M
	b = m.StepsLeft
	if ae < af {
		f = af
		n = G
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+816))
	ag = 0
	m.StepsLeft = b - 1
	ah = Fn10636(m, l0, l1, d, aQ, ag, j, k, l)
	a = m.M
	b = m.StepsLeft
	if ag < ah {
		al = ah
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	ai = 0
	m.StepsLeft = b - 1
	aj = Fn10636(m, l0, l1, d, aR, ai, j, k, l)
	a = m.M
	b = m.StepsLeft
	if ai < aj {
		f = aj
		n = G
		goto b
	}
	L = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	m.StepsLeft = b - 1
	ak = Fn10636(m, l0, l1, d, aS, L, j, k, l)
	a = m.M
	b = m.StepsLeft
	if L < ak {
		f = ak
		n = -1
		goto b
	}
	h = L
	i = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	m.G0 = c + 32
	m.StepsLeft = b
	return i
d:
	h = 0
	i = F
	goto a
i:
	e = aH
	goto j
l:
	if J != K {
		h = 0
		i = q
		goto a
	}
	goto f
k:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if V&1 != 0 {
		F = q
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = base.I32_extend16_s(V)
	if H < 0 {
		goto m
	}
	u = H >> 5
n:
	if l2 < u {
		goto o
	}
	W = u
p:
	X = 0
	if X <= l2 {
		goto q
	}
	I = X
r:
	Y = u - I
	if e < Y {
		goto s
	}
	J = Y
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	if t&2 != 0 {
		goto u
	}
	v = aJ
v:
	if v != 0 {
		goto w
	}
	K = 0
x:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if H&2 != 0 {
		goto y
	}
	Z = aK
z:
	aa = I<<1 + Z
	if aa == v {
		goto l
	}
	w = 0
	m.StepsLeft = b - 1
	aL = Fn8901(m, aa, J, v, K, 65536, w, w)
	a = m.M
	b = m.StepsLeft
	if aL == w {
		goto f
	}
	h = w
	i = q
	goto a
m:
	u = aI
	goto n
o:
	W = l2
	goto p
q:
	I = W
	goto r
s:
	J = e
	goto t
u:
	v = l0 + 686
	goto v
w:
	K = e
	goto x
y:
	Z = l1 + 6
	goto z
b:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	if aT == 0 {
		B = f
		O = n
		goto h
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	N = 1
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+812))
	am = c + 16
	an = c + 12
	ao = c + 8
	m.StepsLeft = b - 1
	ap = Fn10636(m, l0, l1, d, aU, N, am, an, ao)
	a = m.M
	b = m.StepsLeft
	if x < ap {
		g = ap
		o = N
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	m.StepsLeft = b - 1
	aq = Fn10636(m, l0, l1, d, aV, 1, am, an, ao)
	a = m.M
	b = m.StepsLeft
	if 0 < aq {
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	y = c + 16
	z = c + 12
	A = c + 8
	m.StepsLeft = b - 1
	ar = Fn10636(m, l0, l1, d, aW, 1, y, z, A)
	a = m.M
	b = m.StepsLeft
	if 0 < ar {
		g = ar
		o = N
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+816))
	m.StepsLeft = b - 1
	as = Fn10636(m, l0, l1, d, aX, 1, y, z, A)
	a = m.M
	b = m.StepsLeft
	if 0 < as {
		g = as
		o = -1
		goto c
	}
	at = 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	m.StepsLeft = b - 1
	au = Fn10636(m, l0, l1, d, aY, at, y, z, A)
	a = m.M
	b = m.StepsLeft
	if 0 < au {
		g = au
		o = at
		goto c
	}
	av = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	m.StepsLeft = b - 1
	aw = Fn10636(m, l0, l1, d, aZ, av, y, z, A)
	a = m.M
	b = m.StepsLeft
	if aw <= 0 {
		goto B
	}
	ax = -1
C:
	g = aw
	o = ax
c:
	if g <= f {
		B = f
		O = n
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a2
	B = g
	O = o
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ay = 60
	s = O * (a3 + (a4+a5*ay)*ay) * 1000
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l0)+748)))
	if C < 0 {
		goto D
	}
	p = C >> 5
E:
	if p <= 0 {
		goto e
	}
	if C&1 == 0 {
		goto F
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bb&1 == 0 {
		F = s
		goto d
	}
e:
	h = B + e + p
	i = s
	goto a
g:
	f = al
	n = -1
	goto b
A:
	g = aq
	o = -1
	goto c
B:
	ax = av
	goto C
D:
	p = a6
	goto E
F:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if az&1 != 0 {
		F = s
		goto d
	}
	P = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = base.I32_extend16_s(az)
	if Q < P {
		goto G
	}
	D = Q >> 5
H:
	R = B + d
	if R < D {
		goto I
	}
	aA = D
J:
	aB = 0
	if aB <= R {
		goto K
	}
	S = aB
L:
	aC = D - S
	if p < aC {
		goto M
	}
	T = aC
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if C&2 != 0 {
		goto O
	}
	E = a8
P:
	if E != 0 {
		goto Q
	}
	U = 0
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Q&2 != 0 {
		goto S
	}
	aD = a9
T:
	aE = S<<1 + aD
	if E != aE {
		goto U
	}
	if T == U {
		goto e
	}
	h = P
	i = s
	goto a
G:
	D = a7
	goto H
I:
	aA = R
	goto J
K:
	S = aA
	goto L
M:
	T = p
	goto N
O:
	E = l0 + 750
	goto P
Q:
	U = p
	goto R
S:
	aD = l1 + 6
	goto T
U:
	aF = 0
	m.StepsLeft = b - 1
	ba = Fn8901(m, aE, T, E, U, 65536, aF, aF)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		h = P
		i = s
		goto a
	}
	goto e
	goto e
}
func Fn10845(m *base.Module, l0 float64) float64 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	i := m.M
	var aV, d, l, a, G, H, I, J, K, w, L, N, O, e, P, Q int32
	var R, S int32
	var x, T, U, V int64
	var y, W, n, z, p, X, f, Y, s, Z, aa, ab, ac, ad, ae, af float64
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av float64
	var aw, ax, ay, az, j, t, aA, aB, aC, q, aD, aE, aF, A, aG, u float64
	var B, C, aH, aI, aJ, aK, aL, aW, aM, aX, aY, b, c, aN, k, D float64
	var r, aO, g, E, o, aP, aQ, aR, aS, F, aT, aU, v float64
	aV = m.G0
	d = aV - 48
	m.G0 = d
	x = base.I64_reinterpret_f64(l0)
	l = base.I32_wrap_i64(int64(uint64(x) >> 32))
	a = l & 2147483647
	if uint32(a) <= 1072243195 {
		goto e
	}
	if 2146435072 <= uint32(a) {
		goto f
	}
	if uint32(a) <= 1074752122 {
		goto g
	}
	if uint32(a) <= 1075594811 {
		goto h
	}
	if 1094263290 < uint32(a) {
		goto i
	}
b:
	I = int32(uint32(a) >> 20)
	j = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	t = base.F64_add(l0, base.F64_mul(j, float64(-1.5707963267341256)))
	aA = base.F64_mul(j, float64(6.077100506506192e-11))
	aB = base.F64_sub(t, aA)
	if I-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aB))>>52))&2047 < 17 {
		u = aB
		B = t
		C = aA
		goto d
	}
	aC = base.F64_mul(j, float64(6.077100506303966e-11))
	q = base.F64_sub(t, aC)
	aD = base.F64_sub(base.F64_mul(j, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(t, q), aC))
	aE = base.F64_sub(q, aD)
	if I-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aE))>>52))&2047 < 50 {
		goto j
	}
	aF = base.F64_mul(j, float64(2.0222662487111665e-21))
	A = base.F64_sub(q, aF)
	aG = base.F64_sub(base.F64_mul(j, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(q, A), aF))
	u = base.F64_sub(A, aG)
	B = A
	C = aG
d:
	b = u
	e = base.I32_trunc_sat_f64_s(j)
	c = base.F64_sub(base.F64_sub(B, u), C)
a:
	P = 1
	Q = P - e<<(uint(P)%32)&2
	U = base.I64_reinterpret_f64(b)
	R = base.I32_wrap_i64(int64(uint64(U) >> 32))
	S = base.B2i32(uint32(R&2147483640) < 1072010280)
	if S == 0 {
		goto k
	}
	k = b
	D = c
l:
	r = base.F64_mul(k, k)
	aO = base.F64_mul(k, r)
	g = base.F64_mul(r, r)
	E = base.F64_add(base.F64_mul(aO, float64(0.3333333333333341)), base.F64_add(D, base.F64_mul(r, base.F64_add(D, base.F64_mul(aO, base.F64_add(base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(r, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605)))))))))
	o = base.F64_add(k, E)
	if S == 0 {
		goto m
	}
	if Q != 1 {
		goto n
	}
	aT = o
o:
	aU = aT
p:
	v = aU
c:
	m.G0 = d + 48
	m.StepsLeft = h
	return v
e:
	if base.B2i32(base.I32_trunc_sat_f64_s(l0) == 0)&base.B2i32(uint32(a) <= 1044381695) != 0 {
		v = l0
		goto c
	}
	y = float64(0)
	T = base.I64_reinterpret_f64(l0)
	G = base.I32_wrap_i64(int64(uint64(T) >> 32))
	H = base.B2i32(uint32(G&2147483640) < 1072010280)
	if H == 0 {
		goto q
	}
	n = l0
	z = y
r:
	p = base.F64_mul(n, n)
	X = base.F64_mul(n, p)
	f = base.F64_mul(p, p)
	Y = base.F64_add(base.F64_mul(X, float64(0.3333333333333341)), base.F64_add(z, base.F64_mul(p, base.F64_add(z, base.F64_mul(X, base.F64_add(base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(p, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605)))))))))
	s = base.F64_add(n, Y)
	if H == 0 {
		goto s
	}
	ab = s
t:
	v = ab
	goto c
q:
	if T < 0 {
		goto u
	}
	W = y
v:
	n = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), W))
	z = float64(0)
	goto r
u:
	W = base.F64_neg(y)
	goto v
s:
	Z = base.F64_convert_i32_s(int32(1))
	aa = base.F64_sub(n, base.F64_sub(base.F64_div(base.F64_mul(s, s), base.F64_add(s, Z)), Y))
	ab = base.F64_mul(base.F64_sub(Z, base.F64_add(aa, aa)), base.F64_convert_i32_s(1-int32(uint32(G)>>30)&2))
	goto t
f:
	v = base.F64_sub(l0, l0)
	goto c
i:
	J = 20
	K = int32(uint32(a)>>(uint(J)%32)) - 1046
	aH = base.F64_reinterpret_i64(x&4294967295 | base.I64_extend_i32_u(a-K<<(uint(J)%32))<<32)
	aI = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(aH))
	*(*float64)(unsafe.Add(i, uint32(d)+16)) = aI
	aJ = float64(1.6777216e+07)
	aK = base.F64_mul(base.F64_sub(aH, aI), aJ)
	aL = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(aK))
	*(*float64)(unsafe.Add(i, uint32(d)+24)) = aL
	*(*float64)(unsafe.Add(i, uint32(d)+32)) = base.F64_mul(base.F64_sub(aK, aL), aJ)
	w = d + 32
	L = 4
w:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	N = L - 1
	aW = *(*float64)(unsafe.Add(i, uint32(w)))
	if base.F64_eq(aW, float64(0)) != 0 {
		w = w - 8
		L = N
		goto w
	}
	m.StepsLeft = h - 1
	O = Fn10841(m, d+16, d, K, N)
	i = m.M
	h = m.StepsLeft
	aM = *(*float64)(unsafe.Add(i, uint32(d)))
	if x < 0 {
		goto x
	}
	aY = *(*float64)(unsafe.Add(i, uint32(d)+8))
	b = aM
	e = O
	c = aY
	goto a
g:
	if l&1048575 == 598523 {
		goto b
	}
	if uint32(a) <= 1073928572 {
		goto y
	}
	if 0 < l {
		goto z
	}
	al = base.F64_add(l0, float64(3.1415926534682512))
	am = float64(1.2154201013012384e-10)
	an = base.F64_add(al, am)
	b = an
	e = -2
	c = base.F64_add(base.F64_sub(al, an), am)
	goto a
y:
	if !(0 < l) {
		af = base.F64_add(l0, float64(1.5707963267341256))
		ag = float64(6.077100506506192e-11)
		ah = base.F64_add(af, ag)
		b = ah
		e = -1
		c = base.F64_add(base.F64_sub(af, ah), ag)
		goto a
	}
	ac = base.F64_add(l0, float64(-1.5707963267341256))
	ad = float64(-6.077100506506192e-11)
	ae = base.F64_add(ac, ad)
	b = ae
	e = 1
	c = base.F64_add(base.F64_sub(ac, ae), ad)
	goto a
z:
	ai = base.F64_add(l0, float64(-3.1415926534682512))
	aj = float64(-1.2154201013012384e-10)
	ak = base.F64_add(ai, aj)
	b = ak
	e = 2
	c = base.F64_add(base.F64_sub(ai, ak), aj)
	goto a
h:
	if uint32(a) <= 1075183036 {
		goto A
	}
	if a == 1075388923 {
		goto b
	}
	if 0 < l {
		goto B
	}
	ax = base.F64_add(l0, float64(6.2831853069365025))
	ay = float64(2.430840202602477e-10)
	az = base.F64_add(ax, ay)
	b = az
	e = -4
	c = base.F64_add(base.F64_sub(ax, az), ay)
	goto a
A:
	if a == 1074977148 {
		goto b
	}
	if !(0 < l) {
		ar = base.F64_add(l0, float64(4.712388980202377))
		as = float64(1.8231301519518578e-10)
		at = base.F64_add(ar, as)
		b = at
		e = -3
		c = base.F64_add(base.F64_sub(ar, at), as)
		goto a
	}
	ao = base.F64_add(l0, float64(-4.712388980202377))
	ap = float64(-1.8231301519518578e-10)
	aq = base.F64_add(ao, ap)
	b = aq
	e = 3
	c = base.F64_add(base.F64_sub(ao, aq), ap)
	goto a
B:
	au = base.F64_add(l0, float64(-6.2831853069365025))
	av = float64(-2.430840202602477e-10)
	aw = base.F64_add(au, av)
	b = aw
	e = 4
	c = base.F64_add(base.F64_sub(au, aw), av)
	goto a
j:
	u = aE
	B = q
	C = aD
	goto d
x:
	aX = *(*float64)(unsafe.Add(i, uint32(d)+8))
	b = base.F64_neg(aM)
	e = 0 - O
	c = base.F64_neg(aX)
	goto a
k:
	if U < 0 {
		goto C
	}
	aN = c
D:
	k = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(b)), base.F64_sub(float64(3.061616997868383e-17), aN))
	D = float64(0)
	goto l
C:
	aN = base.F64_neg(c)
	goto D
m:
	aP = base.F64_convert_i32_s(Q)
	aQ = base.F64_sub(k, base.F64_sub(base.F64_div(base.F64_mul(o, o), base.F64_add(o, aP)), E))
	aU = base.F64_mul(base.F64_sub(aP, base.F64_add(aQ, aQ)), base.F64_convert_i32_s(1-int32(uint32(R)>>30)&2))
	goto p
n:
	aR = base.F64_div(float64(-1), o)
	V = -4294967296
	aS = base.F64_reinterpret_i64(base.I64_reinterpret_f64(o) & V)
	F = base.F64_reinterpret_i64(base.I64_reinterpret_f64(aR) & V)
	aT = base.F64_add(base.F64_mul(aR, base.F64_add(base.F64_add(base.F64_mul(aS, F), float64(1)), base.F64_mul(base.F64_sub(E, base.F64_sub(aS, k)), F))), F)
	goto o
}
func Fn11111(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bL, d, aP, aQ, aR, n, o, p, N, bM, Z, bN, bO, au, av int32
	var bP, bQ, aS, O, bR, bS, aT, P, bT, v, E, aU, aV, aw, bU, bV int32
	var F, bW, bX, bY, aW, bZ, b0, b1, aX, Q, b2, w, G, aY, aZ, ax int32
	var b3, b4, H, b5, b6, b7, a0, b8, b9, ca, a1, R, cb, cc, a2, S int32
	var cd, j, ce, cf, cg, ch, ci, cj, T, a3, a4, x, y, z, ck, cl int32
	var g, cm, ay, cn, aa, co, az, cp, ab, cq, c, q, ac, a5, cr, ad int32
	var cs, ae, a6, ct, af, a7, cu, cv, aA, U, cw, cx, I, cy, cz, cA int32
	var cB, cC, cD, cE, A, a8, r, a9, ba, bb, aB, cF, s, bc, t, bd int32
	var be, bf, aC, cG, ag, ah, cH, cI, cJ, cK, ai, cL, cM, h, aj, cN int32
	var e, cO, cP, ak, cQ, i, cR, cS, bg, aD, bh, cT, aE, cU, cV, cW int32
	var cX, al, cY, bi, cZ, bj, aF, bk, bl, c0, c1, c2, c3, bm, bn, bo int32
	var c4, c5, am, aG, c6, an, bp, c7, ao, c8, c9, aH, V, da, db, J int32
	var dc, dd, de, df, dg, dh, di, aI, dj, dk, dl, dm, bq, dn, ap, br int32
	var do, aq, dp, dq, aJ, W, dr, ds, K, dt, du, dv, dw, dx, dy, dz int32
	var ar, bs, dA, as, bt, dB, dC, aK, X, dD, dE, L, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, aL, aM, aN, dQ, bu, dR, bv, dS, dT int32
	var bw, dU, dV, dW, dX, bx, k, f, dY, dZ, d0, d1, d2, by, bz, d3 int32
	var bA, bB, d4, at, d5, bC, d6, bD, d7, d8, aO, bE, bF, bG, d9, ea int32
	var eb, ec, ed, ee int32
	var Y, l, u, bH, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq int64
	var B, C, bI, er, bJ, bK int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bR, bT, bU, b2, b3, cb, cd, cw, cx, cy, cz, cA, cY, da, db, dc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = dd, de, dr, ds, dt, du, dv, dD, dE, dF, dG, dH, d5, ep
	D = 0
	Y = 0
	bL = m.G0
	d = bL - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = Y
	aP = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l0
	aQ = l0
	aR = aP
	n = D
	o = D
	p = D
	l = Y
	u = Y
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aR) <= uint32(aQ) {
		goto c
	}
	N = d + 48
	bM = m.G0
	Z = bM - 16
	m.G0 = Z
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	bO = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if uint32(bO) <= uint32(bN) {
		av = 0
		goto d
	}
	m.StepsLeft = b - 1
	au = Fn33(m, N, Z+8)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		av = au
		goto d
	}
	bH = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	ef = int64(uint64(bH) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(N)+8)) = uint32(ef)
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = base.I32_wrap_i64(bH) & 7
	av = au
d:
	m.G0 = Z + 16
	if av == 0 {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+56))
	switch bP - 1 {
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
	default:
	}
	j = d + 48
	ce = *(*int32)(unsafe.Add(a, uint32(j)+12))
	switch ce {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	case 5:
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = cj
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	a3 = T
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(a4) < uint32(a3) {
		goto u
	}
v:
	x = n
	y = o
	z = p
	B = l
	C = u
a:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aQ = cl
	aR = ck
	n = x
	o = y
	p = z
	l = B
	u = C
	goto h
w:
	g = d + 36
	cm = *(*int32)(unsafe.Add(a, uint32(d)+80))
	ay = d + 80
	cn = int32(*(*int8)(unsafe.Add(a, uint32(d)+91)))
	if cn < 0 {
		goto x
	}
	aa = ay
y:
	co = *(*int32)(unsafe.Add(a, uint32(d)+64))
	az = d - -64
	cp = int32(*(*int8)(unsafe.Add(a, uint32(d)+75)))
	if cp < 0 {
		goto z
	}
	ab = az
A:
	cq = m.G0
	c = cq - 112
	m.G0 = c
	q = base.I32_wrap_i64(u)
	if q != 0 {
		goto B
	}
C:
	a5 = 8393617
	m.StepsLeft = b - 1
	cr = Fn1018(m, a5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, g, a5, cr)
	a = m.M
	b = m.StepsLeft
D:
	m.G0 = c + 112
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bx
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	k = d + 24
	f = d + 12
	dY = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if bx <= dY {
		goto E
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(g)))
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn618(m, f, d0, d1)
	a = m.M
	b = m.StepsLeft
F:
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	by = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if by < 0 {
		goto G
	}
	bz = by
H:
	if bz != 0 {
		goto I
	}
J:
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if d7 < 0 {
		goto K
	}
L:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	bE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bE == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	bJ = base.I64_extend_i32_u(bE) | base.I64_extend_i32_u(aO)<<32
N:
	bK = bJ
O:
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if bG != 0 {
		goto P
	}
Q:
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if d9 < 0 {
		goto R
	}
S:
	eb = int32(*(*int8)(unsafe.Add(a, uint32(az)+11)))
	if eb < 0 {
		goto T
	}
U:
	ed = int32(*(*int8)(unsafe.Add(a, uint32(ay)+11)))
	if ed < 0 {
		goto V
	}
W:
	m.G0 = d + 96
	m.StepsLeft = b
	return bK
c:
	goto w
o:
	cc = m.G0
	a2 = 16
	S = cc - a2
	m.G0 = S
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 0
	m.StepsLeft = b - 1
	cd = Fn33(m, d+48, S+8)
	a = m.M
	b = m.StepsLeft
	eo = *(*int64)(unsafe.Add(a, uint32(S)+8))
	m.G0 = S + a2
	x = n
	y = o
	z = base.I32_wrap_i64(eo)
	B = l
	C = u
	goto a
n:
	ca = m.G0
	a1 = 16
	R = ca - a1
	m.G0 = R
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 0
	m.StepsLeft = b - 1
	cb = Fn33(m, d+48, R+8)
	a = m.M
	b = m.StepsLeft
	en = *(*int64)(unsafe.Add(a, uint32(R)+8))
	m.G0 = R + a1
	x = n
	y = base.I32_wrap_i64(en)
	z = p
	B = l
	C = u
	goto a
m:
	w = d + 36
	G = d + 48
	m.StepsLeft = b - 1
	el = Fn28(m, G)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	ax = base.I32_wrap_i64(el)
	if uint32(aY) < uint32(aZ+ax) {
		goto X
	}
	m.StepsLeft = b - 1
	Fn609(m, w, aZ, ax)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = b4 + ax
Y:
	H = d - -64
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(H)+11)))
	if b5 < 0 {
		goto Z
	}
aa:
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b7
	em = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(H))) = em
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+11)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(a0)
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(w)+11)))
	if b8 < 0 {
		goto ab
	}
ac:
	x = n
	y = o
	z = p
	B = l
	C = u
	goto a
l:
	b1 = m.G0
	aX = 16
	Q = b1 - aX
	m.G0 = Q
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 0
	m.StepsLeft = b - 1
	b2 = Fn33(m, d+48, Q+8)
	a = m.M
	b = m.StepsLeft
	ek = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	m.G0 = Q + aX
	x = base.I32_wrap_i64(ek)
	y = o
	z = p
	B = l
	C = u
	goto a
k:
	v = d + 36
	E = d + 48
	m.StepsLeft = b - 1
	ei = Fn28(m, E)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	aw = base.I32_wrap_i64(ei)
	if uint32(aU) < uint32(aV+aw) {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn609(m, v, aV, aw)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bV + aw
ae:
	F = d + 80
	bW = int32(*(*int8)(unsafe.Add(a, uint32(F)+11)))
	if bW < 0 {
		goto af
	}
ag:
	bY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bY
	ej = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(F))) = ej
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+11)) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aW)
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(v)+11)))
	if bZ < 0 {
		goto ah
	}
ai:
	x = n
	y = o
	z = p
	B = l
	C = u
	goto a
j:
	bS = m.G0
	aT = 16
	P = bS - aT
	m.G0 = P
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 0
	m.StepsLeft = b - 1
	bT = Fn33(m, d+48, P+8)
	a = m.M
	b = m.StepsLeft
	eh = *(*int64)(unsafe.Add(a, uint32(P)+8))
	m.G0 = P + aT
	x = n
	y = o
	z = p
	B = eh
	C = u
	goto a
i:
	bQ = m.G0
	aS = 16
	O = bQ - aS
	m.G0 = O
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 0
	m.StepsLeft = b - 1
	bR = Fn33(m, d+48, O+8)
	a = m.M
	b = m.StepsLeft
	eg = *(*int64)(unsafe.Add(a, uint32(O)+8))
	m.G0 = O + aS
	x = n
	y = o
	z = p
	B = l
	C = eg
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	m.StepsLeft = b - 1
	bU = Fn40(m, v, 8637602)
	a = m.M
	b = m.StepsLeft
	goto ae
af:
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	Fn1062(m, bX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = 0
	goto ag
ah:
	b0 = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn1062(m, b0)
	a = m.M
	b = m.StepsLeft
	goto ai
X:
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	m.StepsLeft = b - 1
	b3 = Fn40(m, w, 8637602)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn1062(m, b6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = 0
	goto aa
ab:
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn1062(m, b9)
	a = m.M
	b = m.StepsLeft
	goto ac
s:
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	T = ci + 4
	goto b
r:
	m.StepsLeft = b - 1
	eq = Fn28(m, j)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	T = ch + base.I32_wrap_i64(eq)
	goto b
q:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	T = cg + 8
	goto b
p:
	m.StepsLeft = b - 1
	ep = Fn28(m, j)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(j)))
	a3 = cf
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	goto v
x:
	aa = cm
	goto y
z:
	ab = co
	goto A
aj:
	if l == 0 {
		ad = D
		goto e
	}
	bI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))+16))
	if bI&-4294967296 != -498216206336 {
		ad = D
		goto e
	}
	ad = base.I32_wrap_i64(bI)
e:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ac + 12
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = cs
	if ad == 0 {
		goto ak
	}
	A = c + 88
	if aa != 0 {
		goto al
	}
	a8 = 8637602
am:
	if aa != 0 {
		goto an
	}
	r = 0
ao:
	if uint32(r) < 2147483639 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if ac != 0 {
		goto aj
	}
	goto C
f:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+100))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	goto D
ak:
	ae = c + 24
	a6 = 8637602
	m.StepsLeft = b - 1
	ct = Fn1018(m, a6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, ae, a6, ct)
	a = m.M
	b = m.StepsLeft
	af = c + 88
	a7 = 8513289
	m.StepsLeft = b - 1
	cu = Fn1018(m, a7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, af, a7, cu)
	a = m.M
	b = m.StepsLeft
	cv = m.G0
	aA = cv - 16
	m.G0 = aA
	m.StepsLeft = b - 1
	U = Fn40(m, g, 8573402)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cw = Fn612(m, U, 8505038)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cx = Fn612(m, U, 8582551)
	a = m.M
	b = m.StepsLeft
	I = aA + 4
	m.StepsLeft = b - 1
	Fn85(m, I, 8415160, ae, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, U, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cy = Fn610(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn85(m, I, 8455847, af, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, U, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cz = Fn610(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cA = Fn612(m, U, 8393935)
	a = m.M
	b = m.StepsLeft
	m.G0 = aA + 16
	cB = int32(*(*int8)(unsafe.Add(a, uint32(af)+11)))
	if cB < 0 {
		goto aq
	}
ar:
	cD = int32(*(*int8)(unsafe.Add(a, uint32(ae)+11)))
	if cD < 0 {
		goto as
	}
at:
	goto f
aq:
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	Fn1062(m, cC)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.StepsLeft = b - 1
	Fn1062(m, cE)
	a = m.M
	b = m.StepsLeft
	goto at
al:
	a8 = aa
	goto am
an:
	r = n
	goto ao
au:
	s = c + 76
	if ab != 0 {
		goto av
	}
	bc = 8637602
aw:
	if ab != 0 {
		goto ax
	}
	t = 0
ay:
	if uint32(t) < 2147483639 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	if uint32(r) <= 10 {
		goto aA
	}
	a9 = 2147483640
	ba = r & a9
	m.StepsLeft = b - 1
	bb = Fn909(m, ba+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ba - a9
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	aB = bb
aB:
	if r != 0 {
		goto aC
	}
aD:
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(aB+r))) = uint8(cF)
	goto au
aA:
	*(*uint8)(unsafe.Add(a, uint32(A)+11)) = uint8(r)
	aB = A
	goto aB
aC:
	base.MemoryCopy(m, aB, a8, r)
	goto aD
av:
	bc = ab
	goto aw
ax:
	t = o
	goto ay
aE:
	ag = c + 68
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	cI = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ai = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(ai)+792))
	*(*int32)(unsafe.Add(a, uint32(ai)+792)) = cL + 1
	*(*int32)(unsafe.Add(a, uint32(ah)+88)) = ai
	cM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(ah)+84)) = cM
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = 0
	cN = m.G0
	e = cN - 32
	m.G0 = e
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	cP = int32(*(*int8)(unsafe.Add(a, uint32(A)+11)))
	if cP < aj {
		goto aF
	}
	ak = A
aG:
	cQ = m.G0
	i = cQ - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = h + 24
	cR = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = i + 20
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = cR
	if ak != 0 {
		goto aH
	}
aI:
	aD = 1
	bh = 8637760
	m.StepsLeft = b - 1
	cT = Fn6769(m, h, aD, p, int32(uint32(l2)>>2)&256, bh, i+28, bh, aD, aD)
	a = m.M
	b = m.StepsLeft
	aE = cT
aJ:
	cU = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	m.G0 = i + 32
	if aE != 0 {
		goto aK
	}
	am = aj
aL:
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = am
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aG + 12
	c6 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c6
	if am == 0 {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(am) | -498216206336
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aI + 52
	dj = *(*int32)(unsafe.Add(a, uint32(aI)+52))
	*(*int32)(unsafe.Add(a, uint32(aI)+52)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(q)))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+88))
	dm = int32(*(*int8)(unsafe.Add(a, uint32(c)+99)))
	if dm < 0 {
		goto aN
	}
	bq = c + 88
aO:
	m.StepsLeft = b - 1
	dn = Fn5491(m, dk, c+108, bq, c+32)
	a = m.M
	b = m.StepsLeft
	if dn == 0 {
		goto aP
	}
	ar = c + 44
	bs = 8529690
	m.StepsLeft = b - 1
	dA = Fn1018(m, bs)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, ar, bs, dA)
	a = m.M
	b = m.StepsLeft
	as = c + 12
	bt = 8637602
	m.StepsLeft = b - 1
	dB = Fn1018(m, bt)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, as, bt, dB)
	a = m.M
	b = m.StepsLeft
	dC = m.G0
	aK = dC - 16
	m.G0 = aK
	m.StepsLeft = b - 1
	X = Fn40(m, g, 8573402)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dD = Fn612(m, X, 8500503)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dE = Fn612(m, X, 8582551)
	a = m.M
	b = m.StepsLeft
	L = aK + 4
	m.StepsLeft = b - 1
	Fn85(m, L, 8415160, ar, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, X, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dF = Fn610(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn85(m, L, 8455847, as, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, X, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dG = Fn610(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dH = Fn612(m, X, 8393935)
	a = m.M
	b = m.StepsLeft
	m.G0 = aK + 16
	dI = int32(*(*int8)(unsafe.Add(a, uint32(as)+11)))
	if dI < 0 {
		goto aQ
	}
aR:
	dK = int32(*(*int8)(unsafe.Add(a, uint32(ar)+11)))
	if dK < 0 {
		goto aS
	}
g:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
aT:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dP
	aL = *(*int32)(unsafe.Add(a, uint32(ag)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	aN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(aL)+88)) = aN
	if aN != 0 {
		goto aU
	}
	bu = 0
aV:
	*(*int32)(unsafe.Add(a, uint32(aL)+84)) = bu
	if aM != 0 {
		goto aW
	}
aX:
	bv = c + 76
	dS = int32(*(*int8)(unsafe.Add(a, uint32(bv)+11)))
	if dS < 0 {
		goto aY
	}
aZ:
	bw = c + 88
	dU = int32(*(*int8)(unsafe.Add(a, uint32(bw)+11)))
	if dU < 0 {
		goto a0
	}
a1:
	goto f
az:
	if uint32(t) <= 10 {
		goto a2
	}
	bd = 2147483640
	be = t & bd
	m.StepsLeft = b - 1
	bf = Fn909(m, be+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = be - bd
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	aC = bf
a3:
	if t != 0 {
		goto a4
	}
a5:
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(aC+t))) = uint8(cG)
	goto aE
a2:
	*(*uint8)(unsafe.Add(a, uint32(s)+11)) = uint8(t)
	aC = s
	goto a3
a4:
	base.MemoryCopy(m, aC, bc, t)
	goto a5
aF:
	ak = cO
	goto aG
aH:
	m.StepsLeft = b - 1
	cS = Fn1018(m, ak)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = b - 1
	bg = Fn6707(m, h, ak, cS, i+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bg
	if bg == 0 {
		aE = aj
		goto aJ
	}
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h + 12
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aE
	cW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(s)))
	al = int32(*(*int8)(unsafe.Add(a, uint32(s)+11)))
	cY = base.B2i32(al < 0)
	if al < 0 {
		goto a6
	}
	bi = s
a7:
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if al < 0 {
		goto a8
	}
	bj = al
a9:
	m.StepsLeft = b - 1
	aF = Fn1102(m, h, bi, bj)
	a = m.M
	b = m.StepsLeft
	bk = h + 24
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aF
	bl = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bl
	if aF != 0 {
		goto ba
	}
	bm = bl
	bn = bk
	bo = aj
bb:
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5
	am = bo
	goto aL
a6:
	bi = cX
	goto a7
a8:
	bj = cZ
	goto a9
ba:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(aF) | -489626271744
	m.StepsLeft = b - 1
	Fn1121(m, c0, 4, e)
	a = m.M
	b = m.StepsLeft
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bm = c3
	bn = c1
	bo = c2
	goto bb
aM:
	an = c + 24
	bp = 8637602
	m.StepsLeft = b - 1
	c7 = Fn1018(m, bp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, an, bp, c7)
	a = m.M
	b = m.StepsLeft
	ao = c + 44
	c8 = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn84(m, ao, c8)
	a = m.M
	b = m.StepsLeft
	c9 = m.G0
	aH = c9 - 16
	m.G0 = aH
	m.StepsLeft = b - 1
	V = Fn40(m, g, 8573402)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	da = Fn612(m, V, 8505038)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	db = Fn612(m, V, 8582551)
	a = m.M
	b = m.StepsLeft
	J = aH + 4
	m.StepsLeft = b - 1
	Fn85(m, J, 8415160, an, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, V, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dc = Fn610(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn85(m, J, 8455847, ao, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, V, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dd = Fn610(m, J)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	de = Fn612(m, V, 8393935)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + 16
	df = int32(*(*int8)(unsafe.Add(a, uint32(ao)+11)))
	if df < 0 {
		goto bc
	}
bd:
	dh = int32(*(*int8)(unsafe.Add(a, uint32(an)+11)))
	if dh < 0 {
		goto be
	}
bf:
	goto aT
bc:
	dg = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.StepsLeft = b - 1
	Fn1062(m, dg)
	a = m.M
	b = m.StepsLeft
	goto bd
be:
	di = *(*int32)(unsafe.Add(a, uint32(an)))
	m.StepsLeft = b - 1
	Fn1062(m, di)
	a = m.M
	b = m.StepsLeft
	goto bf
aN:
	bq = dl
	goto aO
aP:
	ap = c + 44
	br = 8637602
	m.StepsLeft = b - 1
	do = Fn1018(m, br)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, ap, br, do)
	a = m.M
	b = m.StepsLeft
	aq = c + 12
	dp = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn84(m, aq, dp)
	a = m.M
	b = m.StepsLeft
	dq = m.G0
	aJ = dq - 16
	m.G0 = aJ
	m.StepsLeft = b - 1
	W = Fn40(m, g, 8573402)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dr = Fn612(m, W, 8505038)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ds = Fn612(m, W, 8582551)
	a = m.M
	b = m.StepsLeft
	K = aJ + 4
	m.StepsLeft = b - 1
	Fn85(m, K, 8415160, ap, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, W, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dt = Fn610(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn85(m, K, 8455847, aq, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, W, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	du = Fn610(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dv = Fn612(m, W, 8393935)
	a = m.M
	b = m.StepsLeft
	m.G0 = aJ + 16
	dw = int32(*(*int8)(unsafe.Add(a, uint32(aq)+11)))
	if dw < 0 {
		goto bg
	}
bh:
	dy = int32(*(*int8)(unsafe.Add(a, uint32(ap)+11)))
	if dy < 0 {
		goto bi
	}
bj:
	goto g
bg:
	dx = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.StepsLeft = b - 1
	Fn1062(m, dx)
	a = m.M
	b = m.StepsLeft
	goto bh
bi:
	dz = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	Fn1062(m, dz)
	a = m.M
	b = m.StepsLeft
	goto bj
aQ:
	dJ = *(*int32)(unsafe.Add(a, uint32(as)))
	m.StepsLeft = b - 1
	Fn1062(m, dJ)
	a = m.M
	b = m.StepsLeft
	goto aR
aS:
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.StepsLeft = b - 1
	Fn1062(m, dL)
	a = m.M
	b = m.StepsLeft
	goto g
aU:
	dQ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	bu = dQ
	goto aV
aW:
	dR = *(*int32)(unsafe.Add(a, uint32(aM)+792))
	*(*int32)(unsafe.Add(a, uint32(aM)+792)) = dR - 1
	goto aX
aY:
	dT = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.StepsLeft = b - 1
	Fn1062(m, dT)
	a = m.M
	b = m.StepsLeft
	goto aZ
a0:
	dV = *(*int32)(unsafe.Add(a, uint32(bw)))
	m.StepsLeft = b - 1
	Fn1062(m, dV)
	a = m.M
	b = m.StepsLeft
	goto a1
E:
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dZ
	er = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = er
	goto F
G:
	bz = d2
	goto H
I:
	m.StepsLeft = b - 1
	Fn34(m, k, 1, 2)
	a = m.M
	b = m.StepsLeft
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bA = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if bA < 0 {
		goto bk
	}
	bB = bA
bl:
	m.StepsLeft = b - 1
	Fn35(m, k, base.I64_extend_i32_u(bB))
	a = m.M
	b = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(f)))
	at = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	d5 = base.B2i32(at < 0)
	if at < 0 {
		goto bm
	}
	bC = f
bn:
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if at < 0 {
		goto bo
	}
	bD = at
bp:
	m.StepsLeft = b - 1
	Fn46(m, k, bC, bD)
	a = m.M
	b = m.StepsLeft
	goto J
bk:
	bB = d3
	goto bl
bm:
	bC = d4
	goto bn
bo:
	bD = d6
	goto bp
K:
	d8 = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn1062(m, d8)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	if aO == 0 {
		bJ = 0
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	bK = 0
	goto O
P:
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto Q
R:
	ea = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn1062(m, ea)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	ec = *(*int32)(unsafe.Add(a, uint32(az)))
	m.StepsLeft = b - 1
	Fn1062(m, ec)
	a = m.M
	b = m.StepsLeft
	goto U
V:
	ee = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.StepsLeft = b - 1
	Fn1062(m, ee)
	a = m.M
	b = m.StepsLeft
	goto W
}
