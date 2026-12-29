//go:build !arm64 && !amd64

package p88

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p87"
	"sync/atomic"
	"unsafe"
)

func Fn395(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, aP, c, s, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, k, p, aQ, t, aR, q, U, u, V, v, W int32
	var n, b, w, aS, x, X, e, aT, g, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aU, f, h, i, y int32
	var aV, l, aW, aG, aH, aI, aJ, aX, aK, aY, o, aZ, aL, r, z, A int32
	var a0, a1, a2, B, aM, aN, a3, aO int32
	_, _, _ = aQ, aS, aW
	j = 0
	aP = m.G0
	c = aP - 96
	m.G0 = c
	s = l0 + 8
	C = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = 2
	aQ = base.B2i32(uint32(p) < uint32(k))
	if uint32(p) < uint32(k) {
		goto e
	}
	t = p
f:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(k) {
		goto g
	}
	q = k
h:
	if uint32(t-q) <= 16 {
		goto i
	}
	n = k
	b = t
j:
	w = l0 + 4
	aS = base.B2i32(2 < uint32(n))
	if 2 < uint32(n) {
		goto k
	}
	x = s
l:
	if 2 < uint32(n) {
		goto m
	}
	X = 8
n:
	e = *(*int32)(unsafe.Add(a, uint32(l0+X)))
	if uint32(b) <= uint32(e) {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 < uint32(n) {
		goto p
	}
	g = l0
q:
	*(*int32)(unsafe.Add(a, uint32(g+e<<2))) = T
	Y = 1
	Z = e + Y
	if Z == b {
		f = Y
		h = b
		i = j
		goto a
	}
	aa = 2
	*(*int32)(unsafe.Add(a, uint32(g+Z<<(uint(aa)%32)))) = S
	ab = e + aa
	if b == ab {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g+ab<<2))) = R
	ac = 3
	ad = e + ac
	if ad == b {
		f = ac
		h = b
		i = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+ad<<2))) = Q
	ae = 4
	af = e + ae
	if af == b {
		f = ae
		h = b
		i = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+af<<2))) = P
	ag = 5
	ah = e + ag
	if ah == b {
		f = ag
		h = b
		i = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+ah<<2))) = O
	ai = 6
	aj = e + ai
	if aj == b {
		f = ai
		h = b
		i = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+aj<<2))) = N
	ak = 7
	al = e + ak
	if al == b {
		f = ak
		h = b
		i = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+al<<2))) = L
	am = 8
	an = e + am
	if an == b {
		f = am
		h = b
		i = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+an<<2))) = K
	ao = 9
	ap = e + ao
	if ap == b {
		f = ao
		h = b
		i = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+ap<<2))) = J
	aq = 10
	ar = e + aq
	if ar == b {
		f = aq
		h = b
		i = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+ar<<2))) = I
	as = 11
	at = e + as
	if at == b {
		f = as
		h = b
		i = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+at<<2))) = H
	au = 12
	av = e + au
	if av == b {
		f = au
		h = b
		i = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+av<<2))) = G
	aw = 13
	ax = e + aw
	if ax == b {
		f = aw
		h = b
		i = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+ax<<2))) = F
	ay = 14
	az = e + ay
	if az == b {
		f = ay
		h = b
		i = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+az<<2))) = E
	aA = 15
	aB = e + aA
	if aB == b {
		f = aA
		h = b
		i = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+aB<<2))) = D
	aC = 16
	aD = e + aC
	if aD == b {
		f = aC
		h = b
		i = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+aD<<2))) = C
	aE = 17
	aF = e + aE
	if aF == b {
		f = aE
		h = b
		i = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
b:
	m.G0 = c + 96
	m.StepsLeft = d
	return
a:
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	if i != 0 {
		goto b
	}
	y = f<<2 + 8
s:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+20+y)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aW = base.B2i32(2 < uint32(l))
	if 2 < uint32(l) {
		goto t
	}
	aG = 8
u:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+aG)))
	if 2 < uint32(l) {
		goto v
	}
	aI = 2
w:
	if aH != aI {
		goto x
	}
	aY = m.G0
	o = aY - 16
	m.G0 = o
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 < uint32(aL) {
		goto y
	}
	r = aL
z:
	if r == -1 {
		goto c
	}
	if r != 0 {
		goto A
	}
	z = 0
B:
	if z == -1 {
		goto c
	}
	m.StepsLeft = d - 1
	Fn394(m, o+8, l0, z+1)
	a = m.M
	d = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if A != -2147483647 {
		goto C
	}
	m.G0 = o + 16
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = w
	aM = a1
	aN = a2
D:
	*(*int32)(unsafe.Add(a, uint32(aN+aM<<2))) = aV
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = a3 + 1
	aO = y + 4
	if aO != 76 {
		y = aO
		goto s
	}
	goto b
E:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = d - 1
	Fn193(m, u, aU)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = k
	goto f
g:
	q = aR
	goto h
i:
	if 4294967278 < uint32(q) {
		goto d
	}
	U = base.I32_clz(q + 16)
	if U == 0 {
		goto d
	}
	m.StepsLeft = d - 1
	Fn11165(m, c+8, l0, int32(base.Ui32(int32(-1))>>(uint(U)%32))+1, 22688760)
	a = m.M
	d = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == -2147483647 {
		goto F
	}
	if u != 0 {
		goto E
	}
d:
	m.StepsLeft = d - 1
	Fn197(m, 25335952, 35, 25336016)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	V = 2
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(v) <= uint32(V) {
		goto G
	}
	W = v
H:
	n = v
	b = W
	goto j
G:
	W = V
	goto H
k:
	x = w
	goto l
m:
	X = 4
	goto n
o:
	f = 0
	h = e
	i = j
	goto a
p:
	g = aT
	goto q
r:
	f = 2
	h = b
	i = j
	goto a
t:
	aG = 4
	goto u
v:
	aI = l
	goto w
x:
	if 2 < uint32(l) {
		goto I
	}
	aJ = s
J:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 < uint32(l) {
		goto K
	}
	aK = l0
L:
	B = aJ
	aM = aH
	aN = aK
	goto D
I:
	aJ = w
	goto J
K:
	aK = aX
	goto L
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = d - 1
	Fn193(m, A, a0)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = d - 1
	Fn306(m)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	r = aZ
	goto z
A:
	z = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(r)) % 32))
	goto B
C:
	if A != 0 {
		goto M
	}
	m.StepsLeft = d - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, g, am, G, an, ao, ap, H, aq, I, e, J, p, n, f, ar int32
	var as, at, au, K, av, L, c, t, N, aw, ax, ay, az, O, aA, A int32
	var j, aB, aC, aD, aE, P, Q, aF, aG, aH, z, R, aI, aJ, aK, aL int32
	var S, T, U, aM, aN, aO, V, W, aP, X, u, Y, B, Z, aQ, s int32
	var q, o, aR, aS, aT, aU, aa, aV, ab, d, v, C, aW, aX, aY, aZ int32
	var ac, a0, D, w, ad, a1, a2, a3, a4, a5, E, a6, a7, ae, a8, a9 int32
	var ba, bb, af, bc, bd, be, bf, bg, ag, bh, bi, bj, bk, bl, bm, bn int32
	var ah, bo, bp, bq, br, ai, h, i, k, bs, x, l, r, bt, bu, bv int32
	var bw, aj, bx, ak, y, F, by, bz, bA, bB, bC, bD int32
	_, _, _ = am, bb, br
	al = m.G0
	g = al - 16
	m.G0 = g
	m.StepsLeft = b - 1
	am = Fn805(m, g, l3+28)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	an = 25946928
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = an
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	if ao != -1 {
		goto o
	}
p:
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	H = ap - 1
	aq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32((aq-I)>>2) <= uint32(H) {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(I+H<<2)))
	if e == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn806(m, g)
	a = m.M
	b = m.StepsLeft
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = J
	if l6 == l7 {
		l = l1
		r = l2
		goto c
	}
	p = l1
	n = l2
	f = l6
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+12))
	as = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ar != as {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+36))
	m.StepsLeft = b - 1
	K = m.T0[au].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	av = base.B2i32(K == -1)
	if K == -1 {
		goto t
	}
	L = p
u:
	c = L
	t = av
f:
	if n == 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aw != ax {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+36))
	m.StepsLeft = b - 1
	O = m.T0[az].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	aA = base.B2i32(O == -1)
	if O == -1 {
		goto x
	}
	A = n
y:
	if t == aA {
		x = A
		goto b
	}
	j = A
g:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+36))
	m.StepsLeft = b - 1
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, e, aB, 0)
	a = m.M
	b = m.StepsLeft
	if aE == 37 {
		goto z
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if V < 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(W+V<<2))))
	if aP&1 == 0 {
		goto h
	}
	X = f
	u = f + 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l7 == u {
		goto B
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if Y < 0 {
		goto C
	}
	B = 1
	Z = X + B
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(W+Y<<2))))
	if aQ&B != 0 {
		X = Z
		u = u + B
		goto A
	}
	s = Z
i:
	q = c
	o = j
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto E
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aR != aS {
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+36))
	m.StepsLeft = b - 1
	aa = m.T0[aU].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	aV = base.B2i32(aa == -1)
	if aa == -1 {
		goto G
	}
	ab = q
H:
	d = ab
	v = aV
j:
	if o == 0 {
		goto I
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aW != aX {
		goto J
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+36))
	m.StepsLeft = b - 1
	ac = m.T0[aZ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	a0 = base.B2i32(ac == -1)
	if ac == -1 {
		goto K
	}
	D = o
L:
	if v == a0 {
		h = d
		i = D
		k = s
		goto a
	}
	w = D
k:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ad == a1 {
		goto M
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	E = a5
N:
	if base.I32_extend8_s(E) < 0 {
		h = d
		i = w
		k = s
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+E&255<<2))))
	if a7&1 == 0 {
		h = d
		i = w
		k = s
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ae == a8 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae + 1
P:
	q = d
	o = w
	goto D
o:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946928, g+8, 186)
	a = m.M
	b = m.StepsLeft
	goto p
c:
	if l == 0 {
		goto Q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bt != bu {
		goto R
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+36))
	m.StepsLeft = b - 1
	aj = m.T0[bw].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	bx = base.B2i32(aj == -1)
	if aj == -1 {
		goto S
	}
	ak = l
T:
	y = bx
	F = ak
l:
	if r == 0 {
		goto U
	}
	by = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if by != bz {
		goto V
	}
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+36))
	m.StepsLeft = b - 1
	bC = m.T0[bB].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	if y^base.B2i32(bC == -1) != 0 {
		goto d
	}
m:
	bD = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bD | 2
d:
	m.G0 = g + 16
	m.StepsLeft = b
	return F
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	l = c
	r = x
	goto c
e:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	l = h
	r = i
	goto c
r:
	c = 0
	t = 1
	goto f
s:
	c = p
	t = 0
	goto f
t:
	L = 0
	goto u
v:
	N = 0
	if t != 0 {
		x = N
		goto b
	}
	j = N
	goto g
w:
	if t != 0 {
		j = n
		goto g
	}
	x = n
	goto b
x:
	A = 0
	goto y
a:
	if k == l7 {
		l = h
		r = i
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bs == 0 {
		p = h
		n = i
		f = k
		goto q
	}
	goto W
z:
	P = f + 1
	if P == l7 {
		x = j
		goto b
	}
	Q = 0
	aF = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+36))
	m.StepsLeft = b - 1
	z = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, e, aF, Q)
	a = m.M
	b = m.StepsLeft
	if z == 69 {
		goto n
	}
	if z&255 == 48 {
		goto n
	}
	S = Q
	T = z
	U = 1
X:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+36))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, c, j, l3, l4, l5, T, S)
	a = m.M
	b = m.StepsLeft
	h = aO
	i = j
	k = f + U + 1
	goto a
n:
	R = f + 2
	if R == l7 {
		x = j
		goto b
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+36))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, e, aI, 0)
	a = m.M
	b = m.StepsLeft
	S = z
	T = aL
	U = 2
	goto X
h:
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if af == bc {
		goto Y
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ag = bg
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	m.StepsLeft = b - 1
	bj = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, e, base.I32_extend8_s(ag))
	a = m.M
	b = m.StepsLeft
	bk = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	m.StepsLeft = b - 1
	bn = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, e, bk)
	a = m.M
	b = m.StepsLeft
	if bj == bn {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	h = c
	i = j
	k = f
	goto a
B:
	s = l7
	goto i
C:
	s = u
	goto i
E:
	d = 0
	v = 1
	goto j
F:
	d = q
	v = 0
	goto j
G:
	ab = 0
	goto H
I:
	C = 0
	if v == C {
		w = C
		goto k
	}
	h = d
	i = C
	k = s
	goto a
J:
	if v != 0 {
		w = o
		goto k
	}
	h = d
	i = o
	k = s
	goto a
K:
	D = 0
	goto L
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+36))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	E = a4
	goto N
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+40))
	m.StepsLeft = b - 1
	bb = m.T0[ba].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	goto P
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+36))
	m.StepsLeft = b - 1
	bf = m.T0[be].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ag = bf
	goto Z
aa:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ah != bo {
		ai = 1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah + ai
		h = c
		i = j
		k = f + ai
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+40))
	m.StepsLeft = b - 1
	br = m.T0[bq].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	h = c
	i = j
	k = f + 1
	goto a
Q:
	y = 1
	F = J
	goto l
R:
	y = 0
	F = l
	goto l
S:
	ak = 0
	goto T
U:
	if y != 0 {
		goto m
	}
	goto d
V:
	if y == 0 {
		goto m
	}
	goto d
	goto d
}
func Fn1064(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cC, cD, cE, cF, cG, aw, cH, cI, cJ, s, i, y, z, A, cK, j int32
	var S, ax, O, cL, g, a4, ap, t, e, cM, B, ay, cN, cO, T, a5 int32
	var a6, a7, a8, a9, az, U, C, V, ba, bb, bc, bd, n, be, bf, cP int32
	var cQ, cR, cS, aA, aB, c, k, W, cT, cU, cV, bg, cW, bh, bi, cX int32
	var cY, aq, X, D, aC, cZ, c0, Y, bj, bk, bl, bm, bn, aD, Z, E int32
	var aa, bo, bp, o, bq, br, c1, c2, c3, c4, aE, aF, v, aG, bs, bt int32
	var bu, c5, aH, bv, bw, P, aI, bx, by, bz, c6, F, aJ, c7, bA, bB int32
	var bC, ar, c8, c9, bD, bE, bF, bG, da, db, ab, as, bH, bI, aK, dc int32
	var bJ, bK, dd, bL, bM, bN, at, ac, ad, G, aL, de, df, ae, bO, bP int32
	var bQ, bR, bS, H, af, aM, ag, bT, bU, p, bV, bW, dg, dh, di, dj int32
	var aN, aO, bX, bY, dk, aP, Q, bZ, dl, h, b0, au, u, f, dm, I int32
	var aQ, dn, do, ah, b1, b2, b3, b4, b5, aR, ai, J, aj, b6, b7, b8 int32
	var b9, q, ca, cb, dp, dq, dr, ds, aS, aT, d, l, ak, dt, du, dv int32
	var cc, dw, cd, ce, dx, dy, av, al, K, aU, dz, dA, am, cf, cg, ch int32
	var ci, cj, aV, an, L, ao, ck, cl, r, cm, cn, dB, dC, dD, dE, aW int32
	var aX, w, aY, co, cp, cq, dF, aZ, cr, cs, R, a0, ct, cu, cv, dG int32
	var N, a1, dH, cw, cx, cy, x, dI, dJ, a2, cz, cA, cB, a3 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cN, cQ, cU, cX, cZ, c2, de, dh, dn, dq, du, dx, dz, dC
	if l0 == 0 {
		goto v
	}
	if 4294967232 <= uint32(l1) {
		goto w
	}
	cE = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if cE&2 == 0 {
		goto i
	}
	cF = 0
	cG = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(int32(1))))
	if cG == cF {
		goto i
	}
	aw = 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, _consts[3]))
	if cH == 0 {
		goto y
	}
z:
	if aw&63 == 0 {
		goto A
	}
B:
	aw = aw + 1
	goto x
v:
	m.StepsLeft = b - 1
	cC = Fn1061(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return cC
w:
	cD = m.G1
	*(*int32)(unsafe.Add(a, uint32(cD+40))) = 48
	m.StepsLeft = b
	return 0
i:
	s = l0 - 8
	if uint32(l1) < 11 {
		goto C
	}
	i = (l1 + 19) & -16
D:
	y = l0 - 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = z & -8
	if z&3 == 0 {
		goto E
	}
	j = A + s
	if uint32(i) <= uint32(A) {
		goto F
	}
	ar = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[4]))
	if c8 == j {
		goto G
	}
	da = *(*int32)(unsafe.Add(a, _consts[5]))
	if da == j {
		goto H
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if at&2 != 0 {
		x = ar
		goto d
	}
	ac = at&-8 + A
	if uint32(ac) < uint32(i) {
		x = ar
		goto d
	}
	ad = ac - i
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(at) <= 255 {
		goto I
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if G != j {
		goto J
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bP != 0 {
		goto K
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bQ == 0 {
		goto L
	}
	bR = bQ
	bS = j + 16
M:
	af = bR
	ag = bS
	H = af
	aM = ag
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if bT != 0 {
		af = bT
		ag = H + 20
		H = af
		aM = ag
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if bU != 0 {
		af = bU
		ag = H + 16
		H = af
		aM = ag
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	p = H
q:
	if ae == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bW = bV << 2
	dg = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[6])))
	if dg == j {
		goto N
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if j == dj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = p
P:
	if p == 0 {
		goto h
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ae
	aN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aN != 0 {
		goto R
	}
S:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aO == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = p
h:
	if uint32(ad) <= 15 {
		goto T
	}
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = i | z&aP | 2
	Q = i + s
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ad | 3
	bZ = s + ac
	dl = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = dl | aP
	h = Q + ad
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if b0&aP != 0 {
		d = Q
		l = ad
		goto b
	}
	if b0&2 == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	u = au + ad
	f = Q - au
	dm = *(*int32)(unsafe.Add(a, _consts[5]))
	if f != dm {
		goto U
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b9 = 3
	if b8&b9 != b9 {
		d = f
		l = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b8 & -2
	*(*int32)(unsafe.Add(a, _consts[7])) = u
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u | 1
a:
	x = s
d:
	dI = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if dI&2 != 0 {
		goto V
	}
W:
	if x != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	a2 = Fn1061(m, l1)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		goto Y
	}
	cz = *(*int32)(unsafe.Add(a, uint32(y)))
	if cz&3 != 0 {
		goto Z
	}
	cA = -8
aa:
	cB = cA + cz&-8
	if uint32(cB) < uint32(l1) {
		goto ab
	}
	a3 = l1
ac:
	if a3 != 0 {
		goto ad
	}
ae:
	m.StepsLeft = b - 1
	Fn1062(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return a2
y:
	cI = 0
	cJ = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(int32(1))))
	if cJ == cI {
		goto i
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn912(m)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	i = 16
	goto D
E:
	if uint32(i) < 256 {
		x = 0
		goto d
	}
	if uint32(i) < uint32(A) {
		goto af
	}
ag:
	x = 0
	goto d
af:
	cK = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(A-i) <= uint32(cK<<1) {
		x = s
		goto d
	}
	goto ag
F:
	S = A - i
	if uint32(S) < 16 {
		goto a
	}
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = i | z&ax | 2
	O = i + s
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = S | 3
	cL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cL | ax
	g = O + S
	a4 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if a4&ax != 0 {
		c = O
		k = S
		goto c
	}
	if a4&2 == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	t = ap + S
	e = O - ap
	cM = *(*int32)(unsafe.Add(a, _consts[5]))
	if e != cM {
		goto ah
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bd = 3
	if bc&bd != bd {
		c = e
		k = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bc & -2
	*(*int32)(unsafe.Add(a, _consts[7])) = t
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t | 1
e:
	goto a
k:
	goto e
c:
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if W&2 == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W & -2
	*(*int32)(unsafe.Add(a, uint32(c+k))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k | 1
	v = k
aj:
	if uint32(v) <= 255 {
		goto ak
	}
	if uint32(v) <= 16777215 {
		goto al
	}
	P = 31
am:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aI = P << 2
	bx = *(*int32)(unsafe.Add(a, _consts[9]))
	by = int32(1) << (uint(P) % 32)
	if bx&by == 0 {
		goto an
	}
	if P != 31 {
		goto ao
	}
	bz = 0
ap:
	c6 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[6])))
	F = c6
	aJ = v << (uint(bz) % 32)
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if c7&-8 == v {
		goto ar
	}
	bA = F + int32(uint32(aJ)>>29)&4
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if bB != 0 {
		F = bB
		aJ = aJ << 1
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bA+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto e
l:
	if T == 0 {
		c = e
		k = t
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bf = be << 2
	cP = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[6])))
	if cP == e {
		goto as
	}
	cS = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if e == cS {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = n
au:
	if n == 0 {
		c = e
		k = t
		goto c
	}
av:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = T
	aA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aA != 0 {
		goto aw
	}
ax:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aB == 0 {
		c = e
		k = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = n
	c = e
	k = t
	goto c
ay:
	n = 0
	goto l
az:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = B
	c = e
	k = t
	goto c
ah:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(ap) <= 255 {
		goto aA
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if e != B {
		goto aB
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a6 != 0 {
		goto aC
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a7 == 0 {
		goto ay
	}
	a8 = a7
	a9 = e + 16
aD:
	U = a9
	V = a8
	az = U
	C = V
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ba != 0 {
		U = C + 20
		V = ba
		az = U
		C = V
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bb != 0 {
		U = C + 16
		V = bb
		az = U
		C = V
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	n = C
	goto l
aA:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B != ay {
		goto az
	}
	cN = 25952400
	cO = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = cO & base.I32_rotl(int32(-2), int32(uint32(ap)>>3))
	c = e
	k = t
	goto c
aB:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = a5
	n = B
	goto l
aC:
	a8 = a6
	a9 = e + 20
	goto aD
as:
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[6]))) = n
	if n != 0 {
		goto av
	}
	cQ = 25952404
	cR = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = cR & base.I32_rotl(int32(-2), be)
	c = e
	k = t
	goto c
at:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = n
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = n
	goto ax
f:
	*(*int32)(unsafe.Add(a, uint32(c+X))) = X
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X | 1
	if c != bi {
		v = X
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = X
	goto e
m:
	if Y == 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)+28))
	br = bq << 2
	c1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[6])))
	if c1 == g {
		goto aE
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if g == c4 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = o
aG:
	if o == 0 {
		goto f
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = Y
	aE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aE != 0 {
		goto aI
	}
aJ:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aF == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+24)) = o
	goto f
aK:
	o = 0
	goto m
ai:
	cT = *(*int32)(unsafe.Add(a, _consts[4]))
	if cT == g {
		goto aL
	}
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	if bi == g {
		goto aM
	}
	X = W&-8 + k
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(W) <= 255 {
		goto aN
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if D != g {
		goto aO
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bk != 0 {
		goto aP
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bl == 0 {
		goto aK
	}
	bm = bl
	bn = g + 16
aQ:
	Z = bn
	aa = bm
	aD = Z
	E = aa
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if bo != 0 {
		Z = E + 20
		aa = bo
		aD = Z
		E = aa
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if bp != 0 {
		Z = E + 16
		aa = bp
		aD = Z
		E = aa
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	o = E
	goto m
aL:
	*(*int32)(unsafe.Add(a, _consts[4])) = c
	cU = 25952412
	cV = *(*int32)(unsafe.Add(a, _consts[11]))
	bg = cV + k
	*(*int32)(unsafe.Add(a, _consts[11])) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bg | 1
	cW = *(*int32)(unsafe.Add(a, _consts[5]))
	if c != cW {
		goto k
	}
	bh = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = bh
	*(*int32)(unsafe.Add(a, _consts[5])) = bh
	goto e
aM:
	*(*int32)(unsafe.Add(a, _consts[5])) = c
	cX = 25952408
	cY = *(*int32)(unsafe.Add(a, _consts[7]))
	aq = cY + k
	*(*int32)(unsafe.Add(a, _consts[7])) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq | 1
	*(*int32)(unsafe.Add(a, uint32(c+aq))) = aq
	goto e
aN:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aC != D {
		*(*int32)(unsafe.Add(a, uint32(D)+8)) = aC
		*(*int32)(unsafe.Add(a, uint32(aC)+12)) = D
		goto f
	}
	cZ = 25952400
	c0 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = c0 & base.I32_rotl(int32(-2), int32(uint32(W)>>3))
	goto f
aO:
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bj
	o = D
	goto m
aP:
	bm = bk
	bn = g + 20
	goto aQ
aE:
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[6]))) = o
	if o != 0 {
		goto aH
	}
	c2 = 25952404
	c3 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = c3 & base.I32_rotl(int32(-2), bq)
	goto f
aF:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = o
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = o
	goto aJ
ak:
	aG = v & 248
	bs = aG + 25952440
	bt = *(*int32)(unsafe.Add(a, _consts[10]))
	bu = int32(1) << (uint(int32(uint32(v)>>3)) % 32)
	if bt&bu == 0 {
		goto aR
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[12])))
	aH = c5
aS:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[12]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	goto e
aR:
	*(*int32)(unsafe.Add(a, _consts[10])) = int32(int64(bu) | int64(bt))
	aH = bs
	goto aS
al:
	bv = base.I32_clz(int32(uint32(v) >> 8))
	bw = 1
	P = int32(uint32(v)>>(uint(38-bv)%32))&bw | bv<<(uint(bw)%32) ^ 62
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, _consts[9])) = int32(int64(bx) | int64(by))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aI + 25952704
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto e
ao:
	bz = 25 - int32(uint32(P)>>1)
	goto ap
ar:
	bC = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bC
	goto k
G:
	c9 = *(*int32)(unsafe.Add(a, _consts[11]))
	bD = c9 + A
	if uint32(bD) <= uint32(i) {
		x = ar
		goto d
	}
	bE = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = i | z&bE | 2
	bF = i + s
	*(*int32)(unsafe.Add(a, _consts[4])) = bF
	bG = bD - i
	*(*int32)(unsafe.Add(a, _consts[11])) = bG
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bG | bE
	goto a
H:
	db = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = db + A
	if uint32(ab) < uint32(i) {
		x = ar
		goto d
	}
	as = ab - i
	if 16 <= uint32(as) {
		goto aT
	}
	bJ = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z&bJ | ab | 2
	bK = ab + s
	dd = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = dd | bJ
	bL = 0
	bM = bL
	bN = bL
aU:
	*(*int32)(unsafe.Add(a, _consts[5])) = bN
	*(*int32)(unsafe.Add(a, _consts[7])) = bM
	goto a
aT:
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = i | z&bH | 2
	bI = i + s
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = as | bH
	aK = ab + s
	*(*int32)(unsafe.Add(a, uint32(aK))) = as
	dc = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = dc & -2
	bM = as
	bN = bI
	goto aU
I:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aL != G {
		*(*int32)(unsafe.Add(a, uint32(G)+8)) = aL
		*(*int32)(unsafe.Add(a, uint32(aL)+12)) = G
		goto h
	}
	de = 25952400
	df = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = df & base.I32_rotl(int32(-2), int32(uint32(at)>>3))
	goto h
J:
	bO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bO
	p = G
	goto q
L:
	p = 0
	goto q
K:
	bR = bP
	bS = j + 20
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[6]))) = p
	if p != 0 {
		goto Q
	}
	dh = 25952404
	di = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = di & base.I32_rotl(int32(-2), bV)
	goto h
O:
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = p
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = p
	goto S
T:
	bX = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z&bX | ac | 2
	bY = s + ac
	dk = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = dk | bX
	goto a
j:
	goto a
b:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ak&2 == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ak & -2
	*(*int32)(unsafe.Add(a, uint32(d+l))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l | 1
	w = l
aW:
	if uint32(w) <= 255 {
		goto aX
	}
	if uint32(w) <= 16777215 {
		goto aY
	}
	R = 31
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = R
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	a0 = R << 2
	ct = *(*int32)(unsafe.Add(a, _consts[9]))
	cu = int32(1) << (uint(R) % 32)
	if ct&cu == 0 {
		goto a0
	}
	if R != 31 {
		goto a1
	}
	cv = 0
a2:
	dG = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[6])))
	N = dG
	a1 = w << (uint(cv) % 32)
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if dH&-8 == w {
		goto a4
	}
	cw = N + int32(uint32(a1)>>29)&4
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	if cx != 0 {
		N = cx
		a1 = a1 << 1
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cw+16))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	goto a
n:
	if ah == 0 {
		d = f
		l = u
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cb = ca << 2
	dp = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[6])))
	if dp == f {
		goto a5
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if f == ds {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = q
a7:
	if q == 0 {
		d = f
		l = u
		goto b
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = ah
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aS != 0 {
		goto a9
	}
ba:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aT == 0 {
		d = f
		l = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = q
	d = f
	l = u
	goto b
bb:
	q = 0
	goto n
bc:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = I
	d = f
	l = u
	goto b
U:
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(au) <= 255 {
		goto bd
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if f != I {
		goto be
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if b2 != 0 {
		goto bf
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if b3 == 0 {
		goto bb
	}
	b4 = b3
	b5 = f + 16
bg:
	ai = b5
	aj = b4
	aR = ai
	J = aj
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if b6 != 0 {
		ai = J + 20
		aj = b6
		aR = ai
		J = aj
		goto t
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if b7 != 0 {
		ai = J + 16
		aj = b7
		aR = ai
		J = aj
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	q = J
	goto n
bd:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if I != aQ {
		goto bc
	}
	dn = 25952400
	do = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = do & base.I32_rotl(int32(-2), int32(uint32(au)>>3))
	d = f
	l = u
	goto b
be:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b1
	q = I
	goto n
bf:
	b4 = b2
	b5 = f + 20
	goto bg
a5:
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[6]))) = q
	if q != 0 {
		goto a8
	}
	dq = 25952404
	dr = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = dr & base.I32_rotl(int32(-2), ca)
	d = f
	l = u
	goto b
a6:
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = q
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = q
	goto ba
g:
	*(*int32)(unsafe.Add(a, uint32(d+al))) = al
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = al | 1
	if d != ce {
		w = al
		goto aW
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = al
	goto a
o:
	if am == 0 {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cn = cm << 2
	dB = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[6])))
	if dB == h {
		goto bh
	}
	dE = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if h == dE {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = r
bj:
	if r == 0 {
		goto g
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = am
	aW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aW != 0 {
		goto bl
	}
bm:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aX == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+24)) = r
	goto g
bn:
	r = 0
	goto o
aV:
	dt = *(*int32)(unsafe.Add(a, _consts[4]))
	if dt == h {
		goto bo
	}
	ce = *(*int32)(unsafe.Add(a, _consts[5]))
	if ce == h {
		goto bp
	}
	al = ak&-8 + l
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(ak) <= 255 {
		goto bq
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if K != h {
		goto br
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cg != 0 {
		goto bs
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ch == 0 {
		goto bn
	}
	ci = ch
	cj = h + 16
bt:
	an = cj
	ao = ci
	aV = an
	L = ao
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if ck != 0 {
		an = L + 20
		ao = ck
		aV = an
		L = ao
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if cl != 0 {
		an = L + 16
		ao = cl
		aV = an
		L = ao
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	r = L
	goto o
bo:
	*(*int32)(unsafe.Add(a, _consts[4])) = d
	du = 25952412
	dv = *(*int32)(unsafe.Add(a, _consts[11]))
	cc = dv + l
	*(*int32)(unsafe.Add(a, _consts[11])) = cc
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cc | 1
	dw = *(*int32)(unsafe.Add(a, _consts[5]))
	if d != dw {
		goto j
	}
	cd = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = cd
	*(*int32)(unsafe.Add(a, _consts[5])) = cd
	goto a
bp:
	*(*int32)(unsafe.Add(a, _consts[5])) = d
	dx = 25952408
	dy = *(*int32)(unsafe.Add(a, _consts[7]))
	av = dy + l
	*(*int32)(unsafe.Add(a, _consts[7])) = av
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = av | 1
	*(*int32)(unsafe.Add(a, uint32(d+av))) = av
	goto a
bq:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aU != K {
		*(*int32)(unsafe.Add(a, uint32(K)+8)) = aU
		*(*int32)(unsafe.Add(a, uint32(aU)+12)) = K
		goto g
	}
	dz = 25952400
	dA = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, _consts[10])) = dA & base.I32_rotl(int32(-2), int32(uint32(ak)>>3))
	goto g
br:
	cf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cf
	r = K
	goto o
bs:
	ci = cg
	cj = h + 20
	goto bt
bh:
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[6]))) = r
	if r != 0 {
		goto bk
	}
	dC = 25952404
	dD = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = dD & base.I32_rotl(int32(-2), cm)
	goto g
bi:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = r
	goto bj
bl:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+24)) = r
	goto bm
aX:
	aY = w & 248
	co = aY + 25952440
	cp = *(*int32)(unsafe.Add(a, _consts[10]))
	cq = int32(1) << (uint(int32(uint32(w)>>3)) % 32)
	if cp&cq == 0 {
		goto bu
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[12])))
	aZ = dF
bv:
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[12]))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ
	goto a
bu:
	*(*int32)(unsafe.Add(a, _consts[10])) = int32(int64(cq) | int64(cp))
	aZ = co
	goto bv
aY:
	cr = base.I32_clz(int32(uint32(w) >> 8))
	cs = 1
	R = int32(uint32(w)>>(uint(38-cr)%32))&cs | cr<<(uint(cs)%32) ^ 62
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[6]))) = d
	*(*int32)(unsafe.Add(a, _consts[9])) = int32(int64(ct) | int64(cu))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a0 + 25952704
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	goto a
a1:
	cv = 25 - int32(uint32(R)>>1)
	goto a2
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cy
	goto j
V:
	dJ = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, _consts[3])), uint32(dJ))
	goto W
X:
	m.StepsLeft = b
	return x + 8
Y:
	m.StepsLeft = b
	return 0
Z:
	cA = -4
	goto aa
ab:
	a3 = cB
	goto ac
ad:
	base.MemoryCopy(m, a2, l0, a3)
	goto ae
}
func Fn1647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dQ, f, dR, aQ, dS, aR, aS, n, o, dT, dU, dV, aT, dW, dX, g int32
	var aU, dY, dZ, d0, d1, d2, ag, aV, d3, d4, d5, ah, d6, d7, d, aW int32
	var d8, h, J, ai, aX, K, x, aY, aZ, aj, ak, a0, a1, a2, a3, al int32
	var am, a4, a5, L, d9, a6, ea, eb, a7, a8, e, a9, ec, ba, an, bb int32
	var ed, bc, bd, ee, ef, ao, eg, eh, y, ei, be, ap, z, bf, p, bg int32
	var bh, bi, aq, bj, bk, bl, ej, ek, bm, bn, ar, bo, bp, bq, br, bs int32
	var el, bt, N, q, bu, bv, em, as, at, O, bw, bx, en, eo, by, bz int32
	var bA, bB, bC, au, ep, A, B, eq, av, bD, bE, bF, P, bG, Q, bH int32
	var i, r, er, es, et, eu, ev, aw, bI, ew, ax, bJ, ay, bK, az, ex int32
	var ey, bL, bM, bN, bO, ez, eA, eB, bP, eC, eD, bQ, aA, R, s, eE int32
	var bR, bS, eF, bT, bU, eG, bV, bW, bX, aB, S, T, bY, eH, eI, eJ int32
	var eK, eL, bZ, eM, b0, aC, b1, eN, b2, b3, eO, eP, aD, eQ, eR, C int32
	var eS, b4, aE, D, b5, t, b6, b7, b8, aF, b9, ca, cb, eT, eU, cc int32
	var cd, aG, ce, cf, cg, ch, ci, eV, cj, U, u, ck, cl, eW, aH, aI int32
	var V, cm, cn, eX, eY, co, cp, cq, cr, cs, aJ, eZ, E, aK, ct, cu int32
	var e0, e1, cv, cw, e2, e3, cx, e4, aL, F, G, W, e5, aM, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, fe, ff, j, X, fg, aN, fh, fi, fj, fk int32
	var fl, fm, fn, fo, fp, fq, v, cy, cz int32
	var aO, fr, fs, ft, c, cA, cB, cC, cD, Y, cE, cF, cG, cH, cI, cJ int64
	var k, Z, cK, aa, cL, cM, cN, cO, ab, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, w, H, c7, c8, c9 int64
	var da, db, I, dc, dd, de, df, dg, dh, di, ac, dj, dk, dl, dm, dn int64
	var do, l, ad, dp, ae, dq, dr, ds, dt, af, du, dv, dw, dx, dy, dz int64
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	var fu, aP int64
	_, _, _ = dX, d6, ev
	dQ = m.G0
	f = dQ - 16
	m.G0 = f
	dR = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if dR != 0 {
		goto c
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aO
	if aO&-8589934592 != -498216206336 {
		goto c
	}
	aQ = base.I32_wrap_i64(aO) & -1048576
	dS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if dS == 0 {
		goto c
	}
	aR = l0 + 88
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == 0 {
		goto y
	}
	d = aS
z:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aW == d8 {
		goto A
	}
	a6 = aW
B:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	ft = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(ea+a6<<3))) = ft
	eb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eb + a7
	a8 = a7
C:
	if a8 != 0 {
		goto c
	}
D:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	cz = 0
E:
	m.G0 = f + 16
	m.StepsLeft = b
	return cz
c:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0
	c = *(*int64)(unsafe.Add(a, uint32(l2)))
	e = f + 8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ec = *(*int32)(unsafe.Add(a, uint32(a9+24)))
	if ec != 0 {
		goto F
	}
	bP = 31
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	eD = *(*int32)(unsafe.Add(a, uint32(e)))
	bQ = *(*int32)(unsafe.Add(a, uint32(eD&-1048576)))
	aA = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(int32(2)), float64(2.6666666666666665)))
	R = (aA<<4 + bP) & -8
	if base.B2i32(bQ == 0)|base.B2i32(1024 < uint32(R)) != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	eE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	bS = bR + R
	if uint32(eE) < uint32(bS) {
		goto G
	}
	bV = bR
	bW = bS
H:
	*(*int32)(unsafe.Add(a, uint32(s))) = bW
	aB = bV
I:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	H = *(*int64)(unsafe.Add(a, uint32(S)+288))
	c7 = 26
	c8 = *(*int64)(unsafe.Add(a, uint32(S)+280))
	c9 = 23
	da = c8<<(uint(c9)%64) ^ c8
	db = 17
	I = int64(uint64(H)>>(uint(c7)%64)) ^ int64(uint64(da)>>(uint(db)%64)) ^ H ^ da
	*(*int64)(unsafe.Add(a, uint32(S)+280)) = I
	dc = H ^ H<<(uint(c9)%64)
	dd = int64(uint64(dc)>>(uint(db)%64)) ^ int64(uint64(I)>>(uint(c7)%64)) ^ dc ^ I
	*(*int64)(unsafe.Add(a, uint32(S)+288)) = dd
	T = aB + aA<<4
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = I + dd
	*(*int64)(unsafe.Add(a, uint32(T))) = I + H
	bY = T + 16
	base.MemoryFill(m, bY, int32(0), int32(8))
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(eH+16))) = base.I64_extend_i32_u(bY)
	eI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(eI+24))) = base.I64_extend_i32_u(aB)
	eJ = *(*int32)(unsafe.Add(a, uint32(e)))
	de = -541165879296
	*(*int64)(unsafe.Add(a, uint32(eJ+40))) = base.I64_extend_i32_u(aA) | de
	eK = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(eK+56))) = base.I64_extend_i32_u(bP) | de
	eL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(eL+80))) = base.I64_extend_i32_u(T)
	bZ = 1
J:
	if bZ == 0 {
		goto m
	}
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	b0 = *(*int32)(unsafe.Add(a, uint32(eM+80)))
	df = *(*int64)(unsafe.Add(a, uint32(b0)))
	dg = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	aC = 0
	dh = int64(uint64(c+498216206336) >> 32)
	if uint64(dh) <= 3 {
		goto K
	}
	cg = -1640531527
	E = (base.I32_wrap_i64(int64(uint64(c)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(c)*cg, int32(5))) * cg
d:
	aK = E * -1640531527
n:
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = ct + 32
	dM = *(*int64)(unsafe.Add(a, uint32(cu)))
	dN = 1
	dO = 4294967295
	dP = -541165879296
	*(*int64)(unsafe.Add(a, uint32(cu))) = (dM+dN)&dO | dP
	e0 = *(*int32)(unsafe.Add(a, uint32(ct+24)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e)))
	cv = e1 + 48
	fu = *(*int64)(unsafe.Add(a, uint32(cv)))
	*(*int64)(unsafe.Add(a, uint32(cv))) = (fu+dN)&dO | dP
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	e2 = *(*int32)(unsafe.Add(a, uint32(cw+16)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cw+56)))
	cx = e2 + int32(uint32(aK)>>(uint(e3)%32))<<2
	e4 = *(*int32)(unsafe.Add(a, uint32(cx)))
	aL = e0 + base.I32_wrap_i64(dM)<<4
	*(*int32)(unsafe.Add(a, uint32(cx))) = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = e4
	*(*int64)(unsafe.Add(a, uint32(aL))) = c
L:
	v = 1
b:
	cy = v
M:
	cz = cy
	goto E
y:
	m.StepsLeft = b - 1
	n = Fn1061(m, 48)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(n))) = n + 16
	*(*int64)(unsafe.Add(a, uint32(aR))) = base.I64_extend_i32_u(n)
	o = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25375608
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if dT != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	dU = Fn11090(m, o+244, f+8, 25375608)
	a = m.M
	b = m.StepsLeft
	if dU != 1 {
		goto e
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+272)))
	if dV == 0 {
		goto N
	}
O:
	g = *(*int32)(unsafe.Add(a, uint32(o)+256))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+144))
	dY = *(*int32)(unsafe.Add(a, uint32(aU)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+968))
	if dZ == 3 {
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+204))
	if d0 != 99 {
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ag = d2 - 1
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(aV) <= uint32(ag) {
		goto P
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+ag<<2)))
	*(*int32)(unsafe.Add(a, uint32(g)+204)) = 18
	*(*int32)(unsafe.Add(a, uint32(g))) = d4 - -1048576
	d5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	ah = *(*int32)(unsafe.Add(a, uint32(d5)+68))
	d6 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ah)+1260)), base.Ui32(int32(1))))
	d7 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ah)+1276)), uint32(d7))
	m.StepsLeft = b - 1
	Fn7353(m, ah)
	a = m.M
	b = m.StepsLeft
e:
	d = n
	goto z
N:
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+272)) = uint8(aT)
	dW = *(*int32)(unsafe.Add(a, uint32(o)+252))
	dX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(dW)+2284)), base.Ui32(aT)))
	goto O
P:
	m.StepsLeft = b - 1
	Fn10874(m, ag, aV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == d+16 {
		K = 8
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if J == 0 {
		K = 1
		goto o
	}
	if 134217727 < uint32(J) {
		L = 0
		goto i
	}
	ai = 1
	aX = J << 4
	K = J<<(uint(ai)%32) | base.B2i32(7 < uint32(ai<<(uint(0-base.I32_clz(aX-ai))%32)-aX))
o:
	m.StepsLeft = b - 1
	x = Fn1061(m, K<<3)
	a = m.M
	b = m.StepsLeft
	if d+16 == h {
		goto Q
	}
	a2 = 0
	if x == a2 {
		L = a2
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a3 != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	L = 1
i:
	if L == 0 {
		goto T
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = d9
	goto B
Q:
	aY = 0
	if x == aY {
		L = aY
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aZ == 0 {
		goto p
	}
	aj = x
	ak = h
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = fr
	a0 = 8
	a1 = ak + a0
	if uint32(a1) < uint32(h+aZ<<3) {
		aj = aj + a0
		ak = a1
		goto U
	}
	goto p
R:
	al = h
	am = x
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(am))) = fs
	a4 = 8
	a5 = al + a4
	if uint32(a5) < uint32(h+a3<<3) {
		al = a5
		am = am + a4
		goto V
	}
	goto S
T:
	a8 = 0
	goto C
a:
	*(*int64)(unsafe.Add(a, uint32(Q))) = c
	goto L
j:
	X = j & -1048576
	fg = *(*int32)(unsafe.Add(a, uint32(X)))
	if fg != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(X)+32))
	fh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)+8))))
	if fh == 0 {
		goto a
	}
	fi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(fi)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto a
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+16)))
	if fj == 1 {
		goto W
	}
q:
	fo = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, fo, j, fq)
	a = m.M
	b = m.StepsLeft
	goto a
r:
	if uint64(aP) < 18446743571198377984 {
		goto a
	}
	j = base.I32_wrap_i64(aP)
	goto j
m:
	F = 0
	if uint64(c) < 18446743571198377984 {
		v = F
		goto b
	}
	G = base.I32_wrap_i64(c)
	W = G & -1048576
	e5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if e5 != 0 {
		v = F
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(W)+32))
	e6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)+8))))
	if e6 == 0 {
		v = F
		goto b
	}
	e7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W+int32(uint32(G)>>6)&16380-192)))))
	if int32(uint32(e7)>>(uint(int32(uint32(G)>>3))%32))&1 != 0 {
		v = F
		goto b
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+16)))
	if e8 == 1 {
		goto X
	}
Y:
	fd = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(G&-4096)+4)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, fd, G, ff)
	a = m.M
	b = m.StepsLeft
	cy = 0
	goto M
F:
	ba = *(*int32)(unsafe.Add(a, uint32(a9+80)))
	cA = *(*int64)(unsafe.Add(a, uint32(ba)))
	cB = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	an = 0
	cC = int64(uint64(c+498216206336) >> 32)
	if uint64(cC) <= 3 {
		goto Z
	}
	bq = -1640531527
	A = (base.I32_wrap_i64(int64(uint64(c)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(c)*bq, int32(5))) * bq
f:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	eq = *(*int32)(unsafe.Add(a, uint32(B+16)))
	av = A * -1640531527
	bD = *(*int32)(unsafe.Add(a, uint32(B+56)))
	bE = *(*int32)(unsafe.Add(a, uint32(eq+int32(uint32(av)>>(uint(bD)%32))<<2)))
	if bE != 0 {
		goto aa
	}
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(B+32)))
	ez = *(*int32)(unsafe.Add(a, uint32(B+40)))
	if bO != ez {
		aK = av
		goto n
	}
	eA = *(*int32)(unsafe.Add(a, uint32(B+48)))
	m.StepsLeft = b - 1
	eB = Fn1922(m, e, l1, bD-base.F64_ge(base.F64_convert_i32_u(eA), base.F64_mul(base.F64_convert_i32_u(bO), float64(0.75))))
	a = m.M
	b = m.StepsLeft
	if eB != 0 {
		aK = av
		goto n
	}
	goto m
k:
	ep = *(*int32)(unsafe.Add(a, uint32(y)))
	A = (int32(uint32(ep)>>3)&1 ^ base.I32_rotl(au, int32(5))) * -1640531527
	goto f
s:
	if uint32(p) <= uint32(q) {
		au = N
		goto k
	}
	bu = 1
	bv = q + bu
	if q&bu != 0 {
		goto ac
	}
	as = q
	at = N
ad:
	if bv == p {
		au = at
		goto k
	}
	O = as + z
	bw = at
	bx = as - p
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	by = 5
	bz = -1640531527
	bA = (en ^ base.I32_rotl((eo^base.I32_rotl(bw, by))*bz, by)) * bz
	bB = 2
	bC = bx + bB
	if bC != 0 {
		O = O + bB
		bw = bA
		bx = bC
		goto ae
	}
	au = bA
	goto k
t:
	N = bt
	q = (p-1)&-4 + 4
	goto s
u:
	el = *(*int32)(unsafe.Add(a, uint32(br+z)))
	bt = (el ^ base.I32_rotl(bs, int32(5))) * -1640531527
	goto t
af:
	if bi&bh == 0 {
		bt = ar
		goto t
	}
	br = bo
	bs = ar
	goto u
Z:
	switch base.I32_wrap_i64(cC) - 1 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
	}
	cD = cB ^ 7237128888997146477
	Y = 13
	cE = cD + (cA ^ 8317987319222330741)
	cF = base.I64_rotl(cD, Y) ^ cE
	cG = c & 4294967295
	cH = cG ^ cB ^ 8387220255154660723
	cI = cH + (cA ^ 7816392313619706465)
	cJ = cF + cI
	k = 32
	Z = 16
	cK = cI ^ base.I64_rotl(cH, Z)
	aa = 21
	cL = cK + base.I64_rotl(cE, k)
	cM = base.I64_rotl(cK, aa) ^ cL
	cN = base.I64_rotl(cJ, k) ^ 255 + cM
	cO = cN ^ base.I64_rotl(cM, Z)
	ab = 17
	cP = cJ ^ base.I64_rotl(cF, ab)
	cQ = cP + (cL ^ cG)
	cR = cO + base.I64_rotl(cQ, k)
	cS = base.I64_rotl(cO, aa) ^ cR
	cT = base.I64_rotl(cP, Y) ^ cQ
	cU = cN + cT
	cV = cS + base.I64_rotl(cU, k)
	cW = cU ^ base.I64_rotl(cT, ab)
	cX = cW + cR
	cY = base.I64_rotl(cW, Y) ^ cX
	cZ = cV + cY
	c0 = cZ ^ base.I64_rotl(cY, ab)
	c1 = base.I64_rotl(cS, Z) ^ cV
	c2 = c1 + base.I64_rotl(cX, k)
	c3 = base.I64_rotl(c0, Y) ^ (c0 + c2)
	c4 = base.I64_rotl(c1, aa) ^ c2
	c5 = c4 + base.I64_rotl(cZ, k)
	c6 = c5 + c3
	A = base.I32_wrap_i64(base.I64_rotl(c3, ab) ^ int64(uint64(c6)>>(uint(k)%64)) ^ base.I64_rotl(base.I64_rotl(c4, Z)^c5, aa) ^ c6)
	goto f
ag:
	ao = base.I32_wrap_i64(c)
	eg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	if eg&1 != 0 {
		goto aj
	}
	y = ao
ak:
	ei = *(*int32)(unsafe.Add(a, uint32(y)+8))
	be = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(be) < 3 {
		goto al
	}
	ap = ei
am:
	if ap != 0 {
		goto an
	}
	z = 4
ao:
	bf = 0
	p = be << 2
	if p == bf {
		N = an
		q = bf
		goto s
	}
	bg = int32(uint32(p-1) >> 2)
	if bg == 0 {
		goto ap
	}
	bh = 1
	bi = bg + bh
	aq = 0
	bj = an
	bk = bi & 2147483646
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = aq + z
	ej = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	ek = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = 5
	bn = -1640531527
	ar = (ej ^ base.I32_rotl((ek^base.I32_rotl(bj, bm))*bn, bm)) * bn
	bo = aq + 8
	bp = bk - 2
	if bp != 0 {
		aq = bo
		bj = ar
		bk = bp
		goto aq
	}
	goto af
ai:
	ef = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(c))+8))
	A = ef
	goto f
ah:
	bb = base.I32_wrap_i64(c)
	ed = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = 192
	if ed&bc == bc {
		goto ar
	}
	bd = 20
as:
	ee = *(*int32)(unsafe.Add(a, uint32(bb+bd)))
	A = ee
	goto f
ar:
	bd = 28
	goto as
aj:
	eh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	y = eh & -8
	goto ak
al:
	ap = y + 8
	goto am
an:
	z = ap
	goto ao
ap:
	br = 0
	bs = an
	goto u
ac:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(q+z))))
	as = bv
	at = (em ^ base.I32_rotl(N, int32(5))) * -1640531527
	goto ad
aa:
	if 18446743528248705024 <= uint64(c) {
		goto at
	}
	bF = 0
au:
	P = base.I32_wrap_i64(c)
	bG = P + 8
	Q = bE
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int64)(unsafe.Add(a, uint32(Q)))
	if c == w {
		goto aw
	}
	if 18446743528248705024 <= uint64(w) {
		goto ax
	}
	bH = 0
ay:
	if base.B2i32(bH != bF)|base.B2i32(w&-4294967296 != -493921239040) != 0 {
		goto g
	}
	i = base.I32_wrap_i64(w)
	if i == P {
		j = i
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	er = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if r != er {
		goto g
	}
	es = *(*int32)(unsafe.Add(a, uint32(P)))
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	if (es^et)&8 != 0 {
		goto g
	}
	if r == 0 {
		j = i
		goto j
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ev = base.B2i32(uint32(r) < 3)
	if uint32(r) < 3 {
		goto az
	}
	aw = eu
aA:
	if aw != 0 {
		goto aB
	}
	bI = 4
aC:
	ew = *(*int32)(unsafe.Add(a, uint32(bG)))
	if uint32(r) < 3 {
		goto aD
	}
	ax = ew
aE:
	if ax != 0 {
		goto aF
	}
	bJ = 4
aG:
	ay = bI
	bK = r
	az = bJ
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ay)))
	ey = *(*int32)(unsafe.Add(a, uint32(az)))
	if ex != ey {
		goto g
	}
	bL = 4
	bM = bK - 1
	if bM != 0 {
		ay = ay + bL
		bK = bM
		az = az + bL
		goto aH
	}
	aP = w
	goto r
at:
	bF = base.I32_wrap_i64(int64(uint64(c)>>32)) & 15
	goto au
aw:
	aP = c
	goto r
g:
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if bN != 0 {
		Q = bN
		goto av
	}
	goto ab
ax:
	bH = base.I32_wrap_i64(int64(uint64(w)>>32)) & 15
	goto ay
az:
	aw = i + 8
	goto aA
aB:
	bI = aw
	goto aC
aD:
	ax = bG
	goto aE
aF:
	bJ = ax
	goto aG
h:
	m.StepsLeft = b - 1
	bX = Fn3406(m, eC+996, R, base.B2i32(bQ != 0))
	a = m.M
	b = m.StepsLeft
	if bX != 0 {
		aB = bX
		goto I
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	bZ = 0
	goto J
G:
	m.StepsLeft = b - 1
	eF = Fn3680(m, s)
	a = m.M
	b = m.StepsLeft
	if eF != 99 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	bU = bT + R
	eG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(eG) < uint32(bU) {
		goto h
	}
	bV = bT
	bW = bU
	goto H
l:
	eZ = *(*int32)(unsafe.Add(a, uint32(C)))
	E = (int32(uint32(eZ)>>3)&1 ^ base.I32_rotl(aJ, int32(5))) * -1640531527
	goto d
v:
	if uint32(t) <= uint32(u) {
		aJ = U
		goto l
	}
	ck = 1
	cl = u + ck
	if u&ck != 0 {
		goto aI
	}
	aH = u
	aI = U
aJ:
	if cl == t {
		aJ = aI
		goto l
	}
	V = aH + D
	cm = aI
	cn = aH - t
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(V+1))))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	co = 5
	cp = -1640531527
	cq = (eX ^ base.I32_rotl((eY^base.I32_rotl(cm, co))*cp, co)) * cp
	cr = 2
	cs = cn + cr
	if cs != 0 {
		V = V + cr
		cm = cq
		cn = cs
		goto aK
	}
	aJ = cq
	goto l
w:
	U = cj
	u = (t-1)&-4 + 4
	goto v
x:
	eV = *(*int32)(unsafe.Add(a, uint32(ch+D)))
	cj = (eV ^ base.I32_rotl(ci, int32(5))) * -1640531527
	goto w
aL:
	if b8&b7 == 0 {
		cj = aG
		goto w
	}
	ch = ce
	ci = aG
	goto x
K:
	switch base.I32_wrap_i64(dh) - 1 {
	case 0:
		goto aM
	case 1:
		goto aN
	case 2:
		goto aO
	default:
	}
	di = dg ^ 7237128888997146477
	ac = 13
	dj = di + (df ^ 8317987319222330741)
	dk = base.I64_rotl(di, ac) ^ dj
	dl = c & 4294967295
	dm = dl ^ dg ^ 8387220255154660723
	dn = dm + (df ^ 7816392313619706465)
	do = dk + dn
	l = 32
	ad = 16
	dp = dn ^ base.I64_rotl(dm, ad)
	ae = 21
	dq = dp + base.I64_rotl(dj, l)
	dr = base.I64_rotl(dp, ae) ^ dq
	ds = base.I64_rotl(do, l) ^ 255 + dr
	dt = ds ^ base.I64_rotl(dr, ad)
	af = 17
	du = do ^ base.I64_rotl(dk, af)
	dv = du + (dq ^ dl)
	dw = dt + base.I64_rotl(dv, l)
	dx = base.I64_rotl(dt, ae) ^ dw
	dy = base.I64_rotl(du, ac) ^ dv
	dz = ds + dy
	dA = dx + base.I64_rotl(dz, l)
	dB = dz ^ base.I64_rotl(dy, af)
	dC = dB + dw
	dD = base.I64_rotl(dB, ac) ^ dC
	dE = dA + dD
	dF = dE ^ base.I64_rotl(dD, af)
	dG = base.I64_rotl(dx, ad) ^ dA
	dH = dG + base.I64_rotl(dC, l)
	dI = base.I64_rotl(dF, ac) ^ (dF + dH)
	dJ = base.I64_rotl(dG, ae) ^ dH
	dK = dJ + base.I64_rotl(dE, l)
	dL = dK + dI
	E = base.I32_wrap_i64(base.I64_rotl(dI, af) ^ int64(uint64(dL)>>(uint(l)%64)) ^ base.I64_rotl(base.I64_rotl(dJ, ad)^dK, ae) ^ dL)
	goto d
aM:
	aD = base.I32_wrap_i64(c)
	eQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)))))
	if eQ&1 != 0 {
		goto aP
	}
	C = aD
aQ:
	eS = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if uint32(b4) < 3 {
		goto aR
	}
	aE = eS
aS:
	if aE != 0 {
		goto aT
	}
	D = 4
aU:
	b5 = 0
	t = b4 << 2
	if t == b5 {
		U = aC
		u = b5
		goto v
	}
	b6 = int32(uint32(t-1) >> 2)
	if b6 == 0 {
		goto aV
	}
	b7 = 1
	b8 = b6 + b7
	aF = 0
	b9 = aC
	ca = b8 & 2147483646
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = aF + D
	eT = *(*int32)(unsafe.Add(a, uint32(cb+4)))
	eU = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = 5
	cd = -1640531527
	aG = (eT ^ base.I32_rotl((eU^base.I32_rotl(b9, cc))*cd, cc)) * cd
	ce = aF + 8
	cf = ca - 2
	if cf != 0 {
		aF = ce
		b9 = aG
		ca = cf
		goto aW
	}
	goto aL
aO:
	eP = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(c))+8))
	E = eP
	goto d
aN:
	b1 = base.I32_wrap_i64(c)
	eN = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = 192
	if eN&b2 == b2 {
		goto aX
	}
	b3 = 20
aY:
	eO = *(*int32)(unsafe.Add(a, uint32(b1+b3)))
	E = eO
	goto d
aX:
	b3 = 28
	goto aY
aP:
	eR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)))))
	C = eR & -8
	goto aQ
aR:
	aE = C + 8
	goto aS
aT:
	D = aE
	goto aU
aV:
	ch = 0
	ci = aC
	goto x
aI:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(u+D))))
	aH = cl
	aI = (eW ^ base.I32_rotl(U, int32(5))) * -1640531527
	goto aJ
X:
	e9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+68))
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb+172)))
	if fa != fc {
		v = F
		goto b
	}
	goto Y
W:
	fk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+68))
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm+172)))
	if fl != fn {
		goto a
	}
	goto q
	goto q
}
func Fn1923(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b4, q, O, b5, B, r, v, f, b6, b7, b8, b9, au, av, ca, aw int32
	var ax, P, j, cb, cc, Q, cd, ce, cf, ay, az, cg, R, ch, ci, cj int32
	var aA, C, ck, aB, S, aC, T, aD, U, aE, cl, aF, aG, aH, aI, g int32
	var cm, k, cn, co, cp, cq, cr, cs, ct, aJ, cu, cv, cw, cx, cy, V int32
	var cz, cA, D, cB, aK, aL, cC, cD, cE, cF, cG, cH, W, E, l, cI int32
	var cJ, cK, cL, aM, aN, cM, aO, aP, X, n, aQ, aR, c, h, aS, d int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, F, Y, a3, a4, a5, a6 int32
	var a7, a8, w, e, a9, ba, bb, bc, Z, bd, aa, be, ab, bf, bg, bh int32
	var ac, bi, bj, bk, ad, bl, ae, af, bm, cN, bn, G, cO, ag, ah, bo int32
	var x, bp, cP, cQ, i, cR, y, bq, ai, br, H, bs, bt, bu, bv, aj int32
	var bw, bx, by, cS, bz, bA, bB, bC, bD, ak, al, am, bE, cT, bF, bG int32
	var bH, an, ao, bI, cU, cV, bJ, bK, cW, cX, I, cY, s, t, bL, cZ int32
	var bM, J, bN, c0, ap, bO, c1, bP, bQ, bR, c2, aq, bS, c3, bT, bU int32
	var c4, c5, c6, c7, c8, c9, da, db, K, o, ar, L, bV, as, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, bW, at, bX, z, dm, dn, u, bY int32
	var A, do, dp, bZ, dq, dr, ds, b0, dt, du, dv, dw, dx, dy, dz, dA int32
	var b1, b2, b3, dB, dC, dD, dE, dF, N int32
	var p, dG int64
	_, _, _, _, _, _, _, _, _, _, _, _ = b6, b7, b8, ck, cu, cz, cI, cJ, cK, cY, dE, dF
	b4 = m.G0
	q = b4 - 16
	m.G0 = q
	O = 2
	if 1073741824 < uint32(l1) {
		N = O
		goto d
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 268435455 < uint32(l1) {
		N = O
		goto d
	}
	r = l1 << 4
	m.StepsLeft = b - 1
	v = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v != 0 {
		goto r
	}
	D = 0
	cB = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cB+172)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	cC = *(*int32)(unsafe.Add(a, uint32(aL)+68))
	if aK != cC {
		W = D
		goto g
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aK)+112))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+968))
	if cE != 0 {
		W = D
		goto g
	}
	m.StepsLeft = b - 1
	Fn3511(m, aL+832)
	a = m.M
	b = m.StepsLeft
	switch D {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = q + 16
	m.StepsLeft = b
	return N
c:
	if l1 == 0 {
		goto k
	}
	aQ = l1 & 7
	aR = n + l1<<2
	if uint32(l1) < 8 {
		goto v
	}
	c = aR
	h = n
	aS = l1 & 2147483640
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(h+4))) = d
	aT = 20
	*(*int32)(unsafe.Add(a, uint32(c+aT))) = d
	aU = 12
	*(*int64)(unsafe.Add(a, uint32(c+aU))) = p
	aV = 8
	*(*int32)(unsafe.Add(a, uint32(h+aV))) = d
	aW = 32
	*(*int32)(unsafe.Add(a, uint32(c+aW))) = d
	aX = 24
	*(*int64)(unsafe.Add(a, uint32(c+aX))) = p
	*(*int32)(unsafe.Add(a, uint32(h+aU))) = d
	*(*int32)(unsafe.Add(a, uint32(c+44))) = d
	*(*int64)(unsafe.Add(a, uint32(c+36))) = p
	*(*int32)(unsafe.Add(a, uint32(h+16))) = d
	*(*int32)(unsafe.Add(a, uint32(c+56))) = d
	*(*int64)(unsafe.Add(a, uint32(c+48))) = p
	*(*int32)(unsafe.Add(a, uint32(h+aT))) = d
	*(*int32)(unsafe.Add(a, uint32(c+68))) = d
	*(*int64)(unsafe.Add(a, uint32(c+60))) = p
	*(*int32)(unsafe.Add(a, uint32(h+aX))) = d
	*(*int32)(unsafe.Add(a, uint32(c+80))) = d
	*(*int64)(unsafe.Add(a, uint32(c+72))) = p
	*(*int32)(unsafe.Add(a, uint32(h+28))) = d
	*(*int32)(unsafe.Add(a, uint32(c+92))) = d
	*(*int64)(unsafe.Add(a, uint32(c+84))) = p
	aY = h + aW
	aZ = c + 96
	a0 = aS - aV
	if a0 != 0 {
		c = aZ
		h = aY
		aS = a0
		goto w
	}
	if aQ == 0 {
		goto k
	}
	a1 = aZ
	a2 = aY
x:
	F = a1
	Y = a2
	a3 = aQ
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(F))) = 0
	a5 = a3 - 1
	if a5 != 0 {
		F = F + 12
		Y = Y + 4
		a3 = a5
		goto y
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	if uint32(l1) < 2 {
		goto z
	}
	a6 = base.I32_clz(l1 - 1)
A:
	dG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(a6) | dG&-256 + 256
	if B != 0 {
		goto B
	}
C:
	N = 1
	goto d
r:
	b6 = 48
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	b8 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f)+48)), base.Ui32(r)))
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	au = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if uint32(b9) < uint32(au) {
		n = v
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	ca = *(*int32)(unsafe.Add(a, uint32(av)+968))
	if ca != 0 {
		n = v
		goto c
	}
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if ax == -1 {
		goto D
	}
	P = ax
E:
	if uint32(aw) < uint32(P) {
		n = v
		goto c
	}
	j = av + 832
	cb = 5
	cc = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cc+172)))
	cd = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+968))
	if ce != 0 {
		goto h
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	ay = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+2349)) = uint16(ay)
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2348)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(j)+2351)) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(j)+2340)) = base.I64_extend_i32_u(aw) | base.I64_extend_i32_u(P)<<32
	if cf == az {
		goto F
	}
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2316)) = uint8(cw)
	cx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if cx != 99 {
		goto h
	}
G:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+3196)), uint32(cb))
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(cy)+68))
	cz = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(V)+1260)), base.Ui32(int32(2))))
	cA = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(V)+1276)), uint32(cA))
	m.StepsLeft = b - 1
	Fn7353(m, V)
	a = m.M
	b = m.StepsLeft
h:
	n = v
	goto c
D:
	P = au
	goto E
F:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	R = *(*int32)(unsafe.Add(a, uint32(cg)+68))
	if R != Q {
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+968))
	if ci&-2 == 2 {
		goto l
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)+112))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(cj)+3668)) = uint8(aA)
	C = *(*int32)(unsafe.Add(a, uint32(R)+112))
	ck = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(C)+4020)), base.Ui32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(C)+944))
	if aB == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(C)+940))
	aC = aB << 2
	T = aC - 4
	aD = 28
	if T&aD != aD {
		goto H
	}
	aI = S
I:
	if uint32(T) < 28 {
		goto m
	}
	g = aI
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(cm)+2316)) = uint8(k)
	cn = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*uint8)(unsafe.Add(a, uint32(cn)+2316)) = uint8(k)
	co = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*uint8)(unsafe.Add(a, uint32(co)+2316)) = uint8(k)
	cp = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*uint8)(unsafe.Add(a, uint32(cp)+2316)) = uint8(k)
	cq = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*uint8)(unsafe.Add(a, uint32(cq)+2316)) = uint8(k)
	cr = *(*int32)(unsafe.Add(a, uint32(g+20)))
	*(*uint8)(unsafe.Add(a, uint32(cr)+2316)) = uint8(k)
	cs = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*uint8)(unsafe.Add(a, uint32(cs)+2316)) = uint8(k)
	ct = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*uint8)(unsafe.Add(a, uint32(ct)+2316)) = uint8(k)
	aJ = g + 32
	if aJ != S+aC {
		g = aJ
		goto J
	}
m:
	cu = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(C)+4020)), base.Ui32(int32(1))))
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if cv == 99 {
		goto G
	}
	goto h
l:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
H:
	U = S
	aE = 0 - (int32(uint32(T)>>2)+1)&7
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(U)))
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(cl)+2316)) = uint8(aF)
	aG = U + 4
	aH = aE + aF
	if aH != 0 {
		U = aG
		aE = aH
		goto K
	}
	aI = aG
	goto I
i:
	if E == 0 {
		N = O
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	cI = 48
	cJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	cK = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l)+48)), base.Ui32(r)))
	cL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if uint32(cL) < uint32(aM) {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	cM = *(*int32)(unsafe.Add(a, uint32(aN)+968))
	if cM != 0 {
		goto j
	}
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if aP == -1 {
		goto L
	}
	X = aP
M:
	if uint32(aO) < uint32(X) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3485(m, aN+832, l, 5, aO, X)
	a = m.M
	b = m.StepsLeft
j:
	n = E
	goto c
g:
	E = W
	goto i
s:
	m.StepsLeft = b - 1
	cH = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	W = cH
	goto g
u:
	m.StepsLeft = b - 1
	cG = Fn1064(m, D, r)
	a = m.M
	b = m.StepsLeft
	E = cG
	goto i
t:
	m.StepsLeft = b - 1
	cF = Fn1063(m, r, 1)
	a = m.M
	b = m.StepsLeft
	E = cF
	goto i
L:
	X = aM
	goto M
v:
	a1 = aR
	a2 = n
	goto x
z:
	a6 = 32
	goto A
B:
	a7 = 32 - b5
	a8 = int32(1) << (uint(a7) % 32)
	w = B
	e = B + a8<<2
	a9 = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(ba) < 2 {
		goto n
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bc = 32 - bb
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = ba & -2
	aa = int32(uint32(bd) >> (uint(bb) % 32))
	be = 2
	ab = Z + aa<<(uint(be)%32)
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(bf) < uint32(be) {
		goto O
	}
	bh = -1
	ac = 1
	bi = ab
	bj = aa
	bk = bf
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk | ad
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = (ac + bj) & int32(int64(bh<<(uint(bc)%32))^int64(bh))
	af = bl + ae<<2
	bm = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(ad) < uint32(bm) {
		ac = ac + ad
		bi = af
		bj = ae
		bk = bm
		goto P
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bn = af
	G = bl + int32(1)<<(uint(32-cN)%32)<<2 + ae*12
Q:
	*(*int32)(unsafe.Add(a, uint32(bn))) = bd
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	*(*int32)(unsafe.Add(a, uint32(G))) = cO
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	ah = G + 4
	if ag != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
o:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(da) < 2 {
		goto n
	}
	db = m.G0
	K = db - 16
	m.G0 = K
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o == 0 {
		goto b
	}
	ar = e + 4
	L = o & -1048576
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if bV == 0 {
		goto S
	}
	z = bV
T:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ar
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if dm != 1 {
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(z)+156))
	if ar == dn {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1413(m, z+128, K+12)
	a = m.M
	b = m.StepsLeft
b:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	switch u & 7 {
	case 0, 4:
		goto V
	default:
	}
e:
	m.G0 = K + 16
n:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	b1 = a9 + 1
	if b1 != a8 {
		w = w + 4
		e = e + 12
		a9 = b1
		goto N
	}
	b2 = int32(16) << (uint(a7) % 32)
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB+160)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+16))
	if dD == 5 {
		goto W
	}
X:
	dF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b3)+48)), base.Ui32(b2)))
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto C
O:
	if Z != 0 {
		goto Y
	}
	bg = 0
Z:
	bn = ab
	G = Z + bg<<2 + aa*12
	goto Q
Y:
	bg = int32(1) << (uint(bc) % 32)
	goto Z
R:
	bo = ag & -1048576
	x = *(*int32)(unsafe.Add(a, uint32(bo)))
	if x == 0 {
		goto a
	}
	bp = e + 4
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bp
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(x)+273)))
	if cP != 1 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+156))
	if bp == cQ {
		goto aa
	}
	i = x + 128
	cR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cR == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bq = -2
	ai = *(*int32)(unsafe.Add(a, uint32(q+8)))
	br = ai * -480352335
	if uint32(br) <= 1 {
		goto ab
	}
	H = br & bq
ac:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bt = int32(uint32(H) >> (uint(bs) % 32))
	bu = bt << 2
	bv = y + bu
	aj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if aj == 0 {
		goto a
	}
	bw = 32 - bs
	if y != 0 {
		goto ad
	}
	bx = 0
ae:
	by = y + bx<<2
	if H == aj&-2 {
		goto af
	}
ag:
	bz = -1
	bA = int32(int64(bz<<(uint(bw)%32)) ^ int64(bz))
	bB = bA & (bt + 1)
	bC = y + bB<<2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bD == 0 {
		goto a
	}
	ak = 2
	al = bD
	am = bB
	bE = bC
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == al&-2 {
		goto ai
	}
aj:
	bF = (ak + am) & bA
	bG = y + bF<<2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH != 0 {
		ak = ak + 1
		al = bH
		am = bF
		bE = bG
		goto ah
	}
a:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag
	s = *(*int32)(unsafe.Add(a, uint32(bo)))
	if s == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ah
	t = s + 128
	bL = q + 12
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+273)))
	if cZ != 1 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	J = *(*int32)(unsafe.Add(a, uint32(s)+256))
	bN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bN != 0 {
		goto ak
	}
al:
	bR = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if bR != 0 {
		goto am
	}
an:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if c4 != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if uint32(c7) < uint32(c8) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, s, 20)
	a = m.M
	b = m.StepsLeft
f:
	goto o
aa:
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = 0
	goto a
ab:
	H = bq
	goto ac
ad:
	bx = int32(1) << (uint(bw) % 32)
	goto ae
p:
	if uint32(an) < 2 {
		goto a
	}
	if an&1 != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
ar:
	cV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bJ = 1
	bK = cV - bJ
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bK
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cX != 0 {
		goto as
	}
	I = 0
at:
	if base.B2i32(uint32(I) < 5)|base.B2i32(uint32(int32(uint32(I)>>2)) < uint32(bK)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cY = Fn1135(m, i, int32(uint32(I)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
af:
	cS = *(*int32)(unsafe.Add(a, uint32(bu+by)))
	if cS == ai {
		an = aj
		ao = bv
		goto p
	}
	goto ag
ai:
	cT = *(*int32)(unsafe.Add(a, uint32(by+am<<2)))
	if cT == ai {
		an = al
		ao = bE
		goto p
	}
	goto aj
aq:
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bI
	cU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cU + bI
	goto ar
as:
	I = bJ << (uint(32-cW) % 32)
	goto at
au:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	c0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ap = c0
	bO = bN << 2
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(bM-c1) <= 1048575 {
		goto f
	}
	bP = 4
	bQ = bO - bP
	if bQ != 0 {
		ap = ap + bP
		bO = bQ
		goto av
	}
	goto al
am:
	c2 = *(*int32)(unsafe.Add(a, uint32(J)+80))
	aq = c2
	bS = bR << 2
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(bM-c3) <= 1048575 {
		goto f
	}
	bT = 4
	bU = bS - bT
	if bU != 0 {
		aq = aq + bT
		bS = bU
		goto aw
	}
	goto an
ao:
	m.StepsLeft = b - 1
	c5 = Fn1535(m, t, s+156)
	a = m.M
	b = m.StepsLeft
	if c5 == 0 {
		goto au
	}
	goto ap
S:
	as = *(*int32)(unsafe.Add(a, uint32(L)+32))
	dc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)+8))))
	if dc == 0 {
		goto b
	}
	dd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(dd)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		at = o
		goto q
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	if de == 1 {
		goto ax
	}
ay:
	dj = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, dj, o, dl)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bW == 0 {
		goto b
	}
	at = bW
q:
	bX = *(*int32)(unsafe.Add(a, uint32(at&-1048576)))
	if bX == 0 {
		goto b
	}
	z = bX
	goto T
ax:
	df = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+68))
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh+172)))
	if dg != di {
		at = o
		goto q
	}
	goto ay
U:
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = 0
	goto b
V:
	bY = u & -8
	A = u & -1048576
	do = *(*int32)(unsafe.Add(a, uint32(A)))
	if do == 0 {
		goto az
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bY-8)))
	bZ = dp & -4
aA:
	dq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	dr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dq)+8))))
	if dr == 0 {
		goto e
	}
	ds = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(u)>>6)&16380-192)))))
	if int32(uint32(ds)>>(uint(int32(uint32(u)>>3))%32))&1 != 0 {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+16)))
	if dt == 1 {
		goto aB
	}
aC:
	dy = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, dy, bY, dA)
	a = m.M
	b = m.StepsLeft
	goto e
az:
	bZ = A + 32
	goto aA
aB:
	du = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+68))
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw+172)))
	if dv != dx {
		goto e
	}
	goto aC
W:
	dE = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b3)+56)), base.Ui32(b2)))
	goto X
}
func Fn1955(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bu, c, am, l, an, ao, F, bv, bw, ap, bx, u, by, aq, bz, ar int32
	var bA, as, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, at, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var au, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, av, cf, n, aw int32
	var cg, ch, ci, cj, ck, cl, k, G, cm, ax, cn, ay, H, co, cp, az int32
	var aA, cq, cr, aB, cs, aC, aD, ct, cu, aE, cv, v, cw, cx, cy, I int32
	var J, K, aF, cz, D, cA, cB, cC, cD, cE, d, cF, cG, w, x, e int32
	var aG, o, aH, cH, cI, aI, L, N, O, aJ, cJ, cK, cL, cM, cN, y int32
	var f, aK, p, aL, cO, cP, aM, P, Q, R, aN, cQ, cR, cS, cT, cU int32
	var z, g, aO, q, aP, cV, cW, aQ, S, T, U, aR, cX, cY, cZ, c0 int32
	var c1, A, h, aS, r, aT, c2, c3, aU, V, W, X, aV, c4, c5, c6 int32
	var c7, c8, B, i, aW, s, aX, c9, da, aY, Y, Z, aa, aZ, db, dc int32
	var dd, de, df, C, j, a0, t, a1, dg, dh, a2, ab, ac, ad, a3, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, E int32
	var a4, dr, ae, af, ds, dt, a5, a6, a7, a8, a9, ba, bb, du, dv, bc int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, ag, bm, bn, ah, ai, bo, bp int64
	var aj, bq, br, ak, bs, bt, al int64
	bu = m.G0
	c = bu - 80
	m.G0 = c
	am = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	l = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	F = *(*int32)(unsafe.Add(a, uint32(ao)))
	if F != 25380976 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bv != bw {
		goto j
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l+40)))
	if a4&-4294967296 != -498216206336 {
		goto t
	}
	ap = base.I32_wrap_i64(a4)
	if ap == 0 {
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	if bx != 0 {
		goto j
	}
t:
	u = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	by = *(*int32)(unsafe.Add(a, uint32(u)+548))
	if by != 0 {
		goto w
	}
	af = 0
	ar = u
x:
	bA = *(*int32)(unsafe.Add(a, uint32(ar)+64))
	if bA != 0 {
		goto y
	}
	bT = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bT)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = af
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	du = *(*int64)(unsafe.Add(a, uint32(bV)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = du
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	dv = int64(*(*uint32)(unsafe.Add(a, uint32(bW))))
	bc = -498216206336
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dv | bc
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(bX))))
	if bd == 0 {
		goto z
	}
	be = bd | bc
A:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = be
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(bY))))
	if bf == 0 {
		goto B
	}
	bg = bf | -498216206336
C:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bg
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(bZ))))
	if bh == 0 {
		goto D
	}
	bi = bh | -498216206336
E:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bi
F:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+1384))
	b1 = *(*int32)(unsafe.Add(a, _consts[15]))
	if b1 == 0 {
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[16]))
	if b2 == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[17]))
	if b3 == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, _consts[18]))
	if au == 0 {
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[19]))
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4)))))
	if b5 < 5 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn2034(m, 25926304, au, 5, 8544548, 0)
	a = m.M
	b = m.StepsLeft
h:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1292)) = uint8(b6)
	m.StepsLeft = b - 1
	b7 = Fn6744(m, b0, c+8)
	a = m.M
	b = m.StepsLeft
	E = b7
k:
	m.G0 = c + 80
	m.StepsLeft = b
	return E
j:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if cc&48 != 0 {
		I = l
		J = F
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if ce != 25437567 {
		I = l
		J = F
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if cf&48 != 0 {
		v = l
		goto l
	}
	n = l
	aw = av
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if ch != 25437567 {
		v = n
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n&-1048576)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+672))
	ck = *(*int32)(unsafe.Add(a, uint32(aw)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if cj == cl {
		v = n
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if k == 0 {
		goto a
	}
	G = k & -1048576
	cm = *(*int32)(unsafe.Add(a, uint32(G)))
	if cm != 0 {
		goto a
	}
	ax = G - -64
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax+int32(uint32(k)>>6)&16380-256)))))
	ay = int32(uint32(k) >> 3)
	if int32(uint32(cn)>>(uint(ay)%32))&1 != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+32))
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+8))))
	if co != 0 {
		goto H
	}
	cs = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if cs == 1 {
		goto a
	}
	aC = 1
	aD = ay&131071 + aC
	ct = 0
	cu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax+int32(uint32(aD)>>3)&32764-256)))))
	if int32(uint32(cu)>>(uint(aD)%32))&aC == ct {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, k)
	a = m.M
	b = m.StepsLeft
a:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	if cv&48 == 0 {
		n = k
		aw = aE
		goto G
	}
	v = k
l:
	cw = *(*int32)(unsafe.Add(a, uint32(v)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	I = v
	J = cy
u:
	K = 0
	if J != 25380976 {
		D = K
		goto m
	}
	bj = *(*int64)(unsafe.Add(a, uint32(I+40)))
	if bj&-4294967296 != -498216206336 {
		D = K
		goto m
	}
	aF = base.I32_wrap_i64(bj)
	if aF == 0 {
		D = K
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	D = cz
m:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0 + 12
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	m.StepsLeft = b - 1
	cD = Fn6436(m, cC, l0, c+76)
	a = m.M
	b = m.StepsLeft
	if cD != 0 {
		goto I
	}
J:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG
	E = 0
	goto k
w:
	dr = *(*int64)(unsafe.Add(a, uint32(u)+3984))
	ae = dr + 1
	*(*int64)(unsafe.Add(a, uint32(u)+3984)) = ae
	aq = *(*int32)(unsafe.Add(a, uint32(u)+560))
	if aq != 0 {
		goto K
	}
L:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	af = ae
	ar = bz
	goto x
K:
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int32, int64))(m, 1, 8535553, ae)
	a = m.M
	b = m.StepsLeft
	goto L
y:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bC = *(*int32)(unsafe.Add(a, uint32(as)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+24))
	m.StepsLeft = b - 1
	bE = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, as, bB+72)
	a = m.M
	b = m.StepsLeft
	bF = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bF)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = af
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ds = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ds
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	dt = int64(*(*uint32)(unsafe.Add(a, uint32(bI))))
	a5 = -498216206336
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dt | a5
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(bJ))))
	if a6 == 0 {
		goto M
	}
	a7 = a6 | a5
N:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a7
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(bK))))
	if a8 == 0 {
		goto O
	}
	a9 = a8 | -498216206336
P:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a9
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(bL))))
	if ba == 0 {
		goto Q
	}
	bb = ba | -498216206336
R:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bb
	if bE == 0 {
		goto F
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+1384))
	bN = *(*int32)(unsafe.Add(a, _consts[15]))
	if bN == 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, _consts[16]))
	if bO == 0 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, _consts[17]))
	if bP == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, _consts[18]))
	if at == 0 {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[19]))
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bQ)))))
	if bR < 5 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn2034(m, 25926304, at, 5, 8544571, 0)
	a = m.M
	b = m.StepsLeft
i:
	m.StepsLeft = b - 1
	bS = Fn6744(m, bM+32, c+8)
	a = m.M
	b = m.StepsLeft
	E = bS
	goto k
M:
	a7 = -532575944704
	goto N
O:
	a9 = -532575944704
	goto P
Q:
	bb = -532575944704
	goto R
z:
	be = -532575944704
	goto A
B:
	bg = -532575944704
	goto C
D:
	bi = -532575944704
	goto E
H:
	cp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	az = 7
	aA = k & az
	if aA == az {
		goto S
	}
	aB = aA
T:
	m.StepsLeft = b - 1
	Fn3508(m, cp, k&-8, aB)
	a = m.M
	b = m.StepsLeft
	goto a
S:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq<<2)+uint32(_consts[13])))
	aB = cr
	goto T
U:
	bk = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	if bk == 0 {
		goto V
	}
	bl = bk | -498216206336
W:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bl
	w = 0
	x = c + 8
	ag = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(d+16))) = ag
	if uint64(ag) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ag)&-1048576)))
	if e == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aG != d {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(w) < uint32(o) {
		goto X
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aI = cI + o
	if uint32(aI) < uint32(w) {
		goto n
	}
	L = 1
	N = aI
Y:
	if uint32(w) < uint32(o) {
		goto Z
	}
	O = o
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = O
	if uint32(L) < uint32(N) {
		goto ab
	}
	aJ = L
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = aJ - O
ad:
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(ca))))
	if bm == 0 {
		goto ae
	}
	bn = bm | -498216206336
af:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bn
	y = 5
	ah = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(d+56))) = ah
	if uint64(ah) < 18446743571198377984 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ah)&-1048576)))
	if f == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if aK != d {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(y) < uint32(p) {
		goto ag
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aM = cP + p
	if uint32(aM) < uint32(y) {
		goto o
	}
	P = 6
	Q = aM
ah:
	if uint32(y) < uint32(p) {
		goto ai
	}
	R = p
aj:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = R
	if uint32(P) < uint32(Q) {
		goto ak
	}
	aN = P
al:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aN - R
am:
	z = 4
	ai = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(d+48))) = ai
	if uint64(ai) < 18446743571198377984 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ai)&-1048576)))
	if g == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if aO != d {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(z) < uint32(q) {
		goto an
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aQ = cW + q
	if uint32(aQ) < uint32(z) {
		goto p
	}
	S = 5
	T = aQ
ao:
	if uint32(z) < uint32(q) {
		goto ap
	}
	U = q
aq:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = U
	if uint32(S) < uint32(T) {
		goto ar
	}
	aR = S
as:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = aR - U
at:
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(b9))))
	if bo == 0 {
		goto au
	}
	bp = bo | -498216206336
av:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bp
	A = 1
	aj = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(d+24))) = aj
	if uint64(aj) < 18446743571198377984 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aj)&-1048576)))
	if h == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if aS != d {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(A) < uint32(r) {
		goto aw
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aU = c3 + r
	if uint32(aU) < uint32(A) {
		goto q
	}
	V = 2
	W = aU
ax:
	if uint32(A) < uint32(r) {
		goto ay
	}
	X = r
az:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = X
	if uint32(V) < uint32(W) {
		goto aA
	}
	aV = V
aB:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = aV - X
aC:
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(b8))))
	if bq == 0 {
		goto aD
	}
	br = bq | -498216206336
aE:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = br
	B = 2
	ak = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(d+32))) = ak
	if uint64(ak) < 18446743571198377984 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ak)&-1048576)))
	if i == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if aW != d {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(B) < uint32(s) {
		goto aF
	}
	da = *(*int32)(unsafe.Add(a, uint32(i)+196))
	aY = da + s
	if uint32(aY) < uint32(B) {
		goto r
	}
	Y = 3
	Z = aY
aG:
	if uint32(B) < uint32(s) {
		goto aH
	}
	aa = s
aI:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = aa
	if uint32(Y) < uint32(Z) {
		goto aJ
	}
	aZ = Y
aK:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = aZ - aa
aL:
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(c)+76)))
	if bs == 0 {
		goto aM
	}
	bt = bs | -498216206336
aN:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bt
	C = 3
	al = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(d+40))) = al
	if uint64(al) < 18446743571198377984 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(al)&-1048576)))
	if j == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+188))
	if a0 != d {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(C) < uint32(t) {
		goto aO
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j)+196))
	a2 = dh + t
	if uint32(a2) < uint32(C) {
		goto s
	}
	ab = 4
	ac = a2
aP:
	if uint32(C) < uint32(t) {
		goto aQ
	}
	ad = t
aR:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = ad
	if uint32(ab) < uint32(ac) {
		goto aS
	}
	a3 = ab
aT:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = a3 - ad
aU:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+68))
	do = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	m.StepsLeft = b - 1
	dq = Fn2036(m, l0, dp, d)
	a = m.M
	b = m.StepsLeft
	E = dq
	goto k
I:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	cE = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(cE)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	d = Fn6851(m, l0, 25377688, 8637760, c+8)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto U
	}
	goto J
V:
	bl = -532575944704
	goto W
aV:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto ad
n:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if cJ != 1 {
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if cK != 0 {
		goto b
	}
	if aG != 0 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = d
	cM = *(*int32)(unsafe.Add(a, uint32(e)+172))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(cM) < uint32(cN) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto b
X:
	aH = 1
	if uint32(aH) < uint32(o) {
		goto n
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)+196))
	L = aH
	N = cH + o
	goto Y
Z:
	O = w
	goto aa
ab:
	aJ = N
	goto ac
aW:
	m.StepsLeft = b - 1
	cL = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if cL == 0 {
		goto aV
	}
	goto aX
ae:
	bn = -532575944704
	goto af
aY:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto am
o:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if cQ != 1 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if cR != 0 {
		goto c
	}
	if aK != 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = d
	cT = *(*int32)(unsafe.Add(a, uint32(f)+172))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(cT) < uint32(cU) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto c
ag:
	aL = 6
	if uint32(aL) < uint32(p) {
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)+196))
	P = aL
	Q = cO + p
	goto ah
ai:
	R = y
	goto aj
ak:
	aN = Q
	goto al
aZ:
	m.StepsLeft = b - 1
	cS = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if cS == 0 {
		goto aY
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto at
p:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if cX != 1 {
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if cY != 0 {
		goto d
	}
	if aO != 0 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = d
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+172))
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(c0) < uint32(c1) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto d
an:
	aP = 5
	if uint32(aP) < uint32(q) {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g)+196))
	S = aP
	T = cV + q
	goto ao
ap:
	U = z
	goto aq
ar:
	aR = T
	goto as
a2:
	m.StepsLeft = b - 1
	cZ = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if cZ == 0 {
		goto a1
	}
	goto a3
au:
	bp = -532575944704
	goto av
a4:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto aC
q:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if c4 != 1 {
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if c5 != 0 {
		goto e
	}
	if aS != 0 {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = d
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+172))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(c7) < uint32(c8) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto e
aw:
	aT = 2
	if uint32(aT) < uint32(r) {
		goto q
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	V = aT
	W = c2 + r
	goto ax
ay:
	X = A
	goto az
aA:
	aV = W
	goto aB
a5:
	m.StepsLeft = b - 1
	c6 = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if c6 == 0 {
		goto a4
	}
	goto a6
aD:
	br = -532575944704
	goto aE
a7:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto aL
r:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if db != 1 {
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if dc != 0 {
		goto f
	}
	if aW != 0 {
		goto a8
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = d
	de = *(*int32)(unsafe.Add(a, uint32(i)+172))
	df = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(de) < uint32(df) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto f
aF:
	aX = 3
	if uint32(aX) < uint32(s) {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+196))
	Y = aX
	Z = c9 + s
	goto aG
aH:
	aa = B
	goto aI
aJ:
	aZ = Z
	goto aK
a8:
	m.StepsLeft = b - 1
	dd = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if dd == 0 {
		goto a7
	}
	goto a9
aM:
	bt = -532575944704
	goto aN
ba:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto aU
s:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if di != 1 {
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if dj != 0 {
		goto g
	}
	if a0 != 0 {
		goto bb
	}
v:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = d
	dl = *(*int32)(unsafe.Add(a, uint32(j)+172))
	dm = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(dl) < uint32(dm) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
	goto g
aO:
	a1 = 4
	if uint32(a1) < uint32(t) {
		goto s
	}
	dg = *(*int32)(unsafe.Add(a, uint32(j)+196))
	ab = a1
	ac = dg + t
	goto aP
aQ:
	ad = C
	goto aR
aS:
	a3 = ac
	goto aT
bb:
	m.StepsLeft = b - 1
	dk = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if dk == 0 {
		goto ba
	}
	goto v
	goto v
}
func Fn2005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, c, g, aI, aJ, aK, ac, aL, aM, aN, r, aO, aP, aQ, aR, aS int32
	var y, aT, aU, aV, aW, aX, aY, ad, s, J, aZ, a0, K, a1, L, a2 int32
	var ae, a3, a4, a5, a6, a7, N, af, ag, a8, a9, ba, bb, bc, z, A int32
	var bd, h, be, bf, B, t, bg, bh, O, bi, bj, ah, bk, ai, C, P int32
	var bl, bm, aj, bn, bo, bp, ak, al, bq, br, d, bs, bt, bu, bv, bw int32
	var bx, by, bz, am, bA, an, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, e, o, ao, bN, u, Q, D, ap, R, aq, ar, bO, as, at int32
	var au, bP, p, f, av, bQ, aw, ax, bR, j, E, ay, bS, bT, S, bU int32
	var T, bV, bW, U, F, v, bX, az, aA, bY, k, G, aB, bZ, b0, V int32
	var b1, W, b2, b3, X, H, q, b4, b5, Y, b6, b7, b8 int32
	var I, Z, aC, b9, ca, aD, aa, cb, i, l, aE, w, aF int64
	var cc, n, aG, x, ab float64
	_, _, _ = aM, aP, b6
	aH = m.G0
	c = aH - 48
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	if g != 0 {
		goto p
	}
q:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Z = I & -4294967296
	if Z != -498216206336 {
		goto r
	}
	y = base.I32_wrap_i64(I)
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV != 25380952 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[20])))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	ad = aY | 4
	s = y
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if aZ&16 == 0 {
		goto d
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if a0&8 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	a1 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if L == 0 {
		N = K
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if a2 == 0 {
		N = K
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if ae == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[21])))
	m.StepsLeft = b - 1
	a5 = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, a4, ad, s)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	N = a7
h:
	af = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if af != 0 {
		s = af
		goto s
	}
t:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[21])))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+1836))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	z = c + 24
	A = 0
	bd = m.G0
	h = bd - 16
	m.G0 = h
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(A)
	m.StepsLeft = b - 1
	be = Fn6859(m, l0, y, bc, h+12, h)
	a = m.M
	b = m.StepsLeft
	if be == A {
		C = A
		goto f
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bf == 0 {
		goto u
	}
	aC = *(*int64)(unsafe.Add(a, uint32(h)))
	B = base.I32_wrap_i64(aC)
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	switch base.I32_wrap_i64(int64(uint64(aC)>>32))&255 - 3 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	if B&24 != 0 {
		C = A
		goto f
	}
	O = int32(uint32(B) >> 8)
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ah = int32(uint32(bj)>>6) & 31
	if uint32(O) < uint32(ah) {
		goto x
	}
	bk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ai = bk + (O-ah)<<3
y:
	ca = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(z))) = ca
i:
	C = 1
f:
	m.G0 = h + 16
	if C == 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if aD&-4294967296 != -498216206336 {
		goto a
	}
	P = base.I32_wrap_i64(aD)
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	aj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if base.B2i32(aj != 25515568)&base.B2i32(aj != 25515592) != 0 {
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if bn&96 != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(P+24)))
	if bo != 1021 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y+16)))
	o = bp
j:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	ao = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + ao
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + ao
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bN
	u = 0
	if o == u {
		q = u
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if l1 != 0 {
		goto z
	}
	D = 8637704
A:
	aE = *(*int64)(unsafe.Add(a, uint32(D)))
	if aE&-4294967296 == -541165879296 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	R = c + 40
	w = *(*int64)(unsafe.Add(a, uint32(D)))
	aF = w & -4294967296
	if aF == -541165879296 {
		goto C
	}
	if uint64(w) < 18446743528248705024 {
		goto D
	}
	if aF != -489626271744 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w))))
	if aq&2048 == 0 {
		goto k
	}
	x = base.F64_convert_i32_u(int32(uint32(aq) >> 16))
e:
	*(*float64)(unsafe.Add(a, uint32(R))) = x
	as = 1
E:
	if as == 0 {
		q = u
		goto c
	}
	ab = *(*float64)(unsafe.Add(a, uint32(c)+40))
	at = 0
	if base.B2i32(base.F64_ge(ab, float64(0)) == at)|base.B2i32(base.F64_lt(ab, base.F64_convert_i32_u(Q)) == at) != 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bP = *(*int32)(unsafe.Add(a, uint32(au)+4))
	p = base.I32_trunc_sat_f64_u(ab)
	f = au
	av = bP
F:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bQ&16 != 0 {
		j = f
		E = p
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if uint32(p) < uint32(ax) {
		j = aw
		E = p
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = bR
	E = p - ax
m:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if ay&16 == 0 {
		goto G
	}
	S = ay
H:
	bU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if S&64 != 0 {
		goto I
	}
	T = bU
J:
	if S&1024 == 0 {
		goto K
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(T+E))))
	U = bW
L:
	F = U & 65535
	if U&64512 != 55296 {
		H = F
		goto g
	}
	v = p + 1
	if v == av {
		H = F
		goto g
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bX&16 != 0 {
		k = f
		G = v
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if uint32(v) < uint32(aA) {
		goto M
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = bY
	G = v - aA
n:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if aB&16 == 0 {
		goto N
	}
	V = aB
O:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if V&64 != 0 {
		goto P
	}
	W = b1
Q:
	if V&1024 == 0 {
		goto R
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(W+G))))
	X = b3
S:
	if X&64512 != 56320 {
		H = F
		goto g
	}
	H = X&65535 + F<<10 - 56613888
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(H) | -541165879296
T:
	q = 1
c:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	Y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if Y != 0 {
		goto U
	}
V:
	m.G0 = c + 48
	m.StepsLeft = b
	return q
p:
	aI = 8506935
	aJ = 8430680
	aK = c + 36
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aL) <= uint32(ac) {
		goto W
	}
X:
	aM = 4
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+4))))
	r = aN + ac*40
	aO = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r))), uint32(aI))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+4)), uint32(aJ))
	aP = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+8)), uint32(aK))
	aQ = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+32)), uint32(aQ))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+24)), uint32(aO))
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	aS = aR + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(aS))
	goto q
W:
	m.StepsLeft = b - 1
	Fn5250(m, g)
	a = m.M
	b = m.StepsLeft
	goto X
a:
	br = m.G0
	d = br - 16
	m.G0 = d
	aa = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	if aa&-4294967296 == -498216206336 {
		goto Y
	}
	i = aa
Z:
	l = i & -4294967296
	if l != -541165879296 {
		goto aa
	}
	m.StepsLeft = b - 1
	bw = Fn1778(m, l0, base.I32_wrap_i64(i), 0)
	a = m.M
	b = m.StepsLeft
	e = bw
b:
	m.G0 = d + 16
	o = e
	goto j
ab:
	if I&-17179869184 != -532575944704 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8430680
	*(*int32)(unsafe.Add(a, uint32(c))) = 8494651
	if Z == -532575944704 {
		goto ac
	}
	ak = 8529440
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 1)
	a = m.M
	b = m.StepsLeft
	al = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + al
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + al
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bq
	q = 0
	goto c
r:
	if Z != -489626271744 {
		goto ab
	}
	o = base.I32_wrap_i64(I)
	goto j
ae:
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ag)
	m.StepsLeft = b - 1
	a8 = Fn6859(m, l0, s, ad, c+40, c+24)
	a = m.M
	b = m.StepsLeft
	if a8 == ag {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if a9 != 0 {
		goto a
	}
	goto t
d:
	goto ae
u:
	*(*int64)(unsafe.Add(a, uint32(z))) = -523986010112
	goto i
w:
	m.StepsLeft = b - 1
	bh = Fn6155(m, t, B, z)
	a = m.M
	b = m.StepsLeft
	C = bh
	goto f
v:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b9 = *(*int64)(unsafe.Add(a, uint32(bg+B<<3)))
	*(*int64)(unsafe.Add(a, uint32(z))) = b9
	goto i
x:
	ai = t + O<<3 + 16
	goto y
ac:
	ak = 8480040
	goto ad
af:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[21])))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+1300))
	e = bM
	goto b
ag:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	e = 0
	goto b
Y:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bs
	m.StepsLeft = b - 1
	bt = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		goto ag
	}
	cb = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	i = cb
	goto Z
ah:
	if uint64(i) <= 18446743528248705023 {
		goto ai
	}
	if l <= -493921239041 {
		goto aj
	}
	if l != -493921239040 {
		goto ak
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(i)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bB
	m.StepsLeft = b - 1
	bC = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	e = bC
	goto b
aa:
	if l != -489626271744 {
		goto ah
	}
	e = base.I32_wrap_i64(i)
	goto b
ai:
	m.StepsLeft = b - 1
	bx = Fn1790(m, l0, base.F64_reinterpret_i64(i), 10)
	a = m.M
	b = m.StepsLeft
	e = bx
	goto b
o:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[21])))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+2112))
	e = bH
	goto b
aj:
	if l == -532575944704 {
		goto af
	}
	if l != -515396075520 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[21])))
	if base.I32_wrap_i64(i) != 0 {
		goto al
	}
	am = 544
am:
	bA = *(*int32)(unsafe.Add(a, uint32(bz+am)))
	e = bA
	goto b
al:
	am = 1876
	goto am
ak:
	if l != -485331304448 {
		goto o
	}
	an = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, an)
	a = m.M
	b = m.StepsLeft
	e = an
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto T
z:
	D = l2 + 16
	goto A
B:
	ap = base.I32_wrap_i64(aE)
	if uint32(ap) < uint32(Q) {
		p = ap
		f = o
		av = Q
		goto F
	}
	goto l
C:
	x = base.F64_convert_i32_s(base.I32_wrap_i64(w))
	goto e
D:
	n = base.F64_reinterpret_i64(w)
an:
	if base.F64_eq(n, float64(0)) != 0 {
		x = float64(0)
		goto e
	}
	if base.F64_eq(n, n) != 0 {
		goto ao
	}
	aG = float64(0)
ap:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(n)&9223372036854775807) {
		x = aG
		goto e
	}
	x = base.F64_add(base.F64_trunc(n), float64(0))
	goto e
k:
	ar = 0
	m.StepsLeft = b - 1
	bO = Fn1672(m, l0, D, R)
	a = m.M
	b = m.StepsLeft
	if bO == ar {
		as = ar
		goto E
	}
	cc = *(*float64)(unsafe.Add(a, uint32(R)))
	n = cc
	goto an
ao:
	aG = n
	goto ap
G:
	m.StepsLeft = b - 1
	bS = Fn5955(m, j, l0)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		q = u
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	S = bT
	goto H
I:
	T = j + 8
	goto J
K:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(T+E<<1))))
	U = bV
	goto L
M:
	k = az
	G = v
	goto n
N:
	m.StepsLeft = b - 1
	bZ = Fn5955(m, k, l0)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		q = u
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	V = b0
	goto O
P:
	W = k + 8
	goto Q
R:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(W+G<<1))))
	X = b2
	goto S
U:
	b6 = 8
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)+8))))
	b8 = b7 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Y)+8)), uint32(b8))
	goto V
}
func Fn2103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, V, b, k, l, W, X, r, s, h, Y, t, u, n, Z, d int32
	var v, i, e, aa, ab, ac, w, ad, x, y, z, A, ae, B, af, ag int32
	var ah, o, C, D, E, ai, aj, ak, al, F, p, am, an, ao, f, G int32
	var H, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var I, J, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, K, L, aT, aU, aV, aW, aX, aY, aZ, a0, a1, j, a2, a3, a4 int32
	var a5, N, O, P, Q, a6, a7, a8, a9, q int32
	var R, ba, S, bb, T, bc, U, bd int64
	_, _, _ = at, aI, aX
	g = 0
	V = m.G0
	b = V - 144
	m.G0 = b
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if R&-4294967296 != -498216206336 {
		goto d
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+84)) = uint32(R)
	l = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	r = 56
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 25380696
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	h = l0 + r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	m.StepsLeft = c - 1
	Y = Fn1967(m, l0, b+84, b - -64, s)
	a = m.M
	c = m.StepsLeft
	if Y != 0 {
		goto e
	}
	Q = g
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	q = Q
c:
	m.G0 = b + 144
	m.StepsLeft = c
	return q
d:
	m.StepsLeft = c - 1
	k = Fn6416(m, l0, 1, l2+8, 25355324)
	a = m.M
	c = m.StepsLeft
	if k == 0 {
		q = g
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	m.StepsLeft = c - 1
	Fn11038(m, l0, 14, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, k)
	a = m.M
	c = m.StepsLeft
	q = g
	goto c
e:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	u = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	n = b + 104
	Z = m.G0
	d = Z - 16
	m.G0 = d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if v == u {
		goto g
	}
	i = v
h:
	switch i - 2 {
	case 0:
		e = t
		goto a
	default:
	case 3:
		goto i
	case 7:
		goto j
	case 11:
		goto k
	case 15:
		goto l
	case 19:
		goto m
	case 23:
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	if o != 0 {
		goto p
	}
	N = E
	O = g
	P = l
q:
	*(*int32)(unsafe.Add(a, uint32(P))) = N
	Q = O
	goto f
a:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+56)))
	w = *(*int32)(unsafe.Add(a, uint32(ac+e<<2)+876))
	if w != 0 {
		goto r
	}
	m.StepsLeft = c - 1
	x = Fn5434(m, l0, i)
	a = m.M
	c = m.StepsLeft
	y = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	if x == 0 {
		goto s
	}
	A = d + 12
t:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	B = 0
	m.StepsLeft = c - 1
	af = Fn1633(m, l0, i, base.B2i32(ae != B), A, B)
	a = m.M
	c = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = af
	C = ah
	D = ag
u:
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	m.G0 = d + 16
	goto o
i:
	e = 1
	goto a
n:
	e = 6
	goto a
m:
	e = 5
	goto a
l:
	e = 4
	goto a
k:
	e = 3
	goto a
j:
	e = 2
	goto a
g:
	i = 2
	goto h
s:
	o = 0
	C = z
	D = y
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 20
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	A = d + 12
	goto t
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 24
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(b)+64)))
	S = ba | -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[21])))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+1468))
	F = 48
	p = l0 + F
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = -1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = n | 4
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = 0
	ao = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	f = b + F
	G = b + 96
	H = b + 100
	m.StepsLeft = c - 1
	ap = Fn7000(m, l0, f, G, b+120, H)
	a = m.M
	c = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if ap != 0 {
		goto v
	}
w:
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	j = 0
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = a4
	O = j
	P = a5
	goto q
x:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(b)+68)))
	T = bb | -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[21])))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+1568))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = -1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 104 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = 0
	aD = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	I = b + 96
	J = b + 100
	m.StepsLeft = c - 1
	aE = Fn7000(m, l0, f, I, b+120, J)
	a = m.M
	c = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aE != 0 {
		goto y
	}
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	j = 0
	goto b
v:
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as == 0 {
		goto x
	}
	m.StepsLeft = c - 1
	at = Fn1070(m, H, l0, f, G)
	a = m.M
	c = m.StepsLeft
	goto w
A:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(b)+72)))
	U = bc | -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[21])))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+1548))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = -1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 104 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = 0
	aS = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aR
	K = b + 96
	L = b + 100
	m.StepsLeft = c - 1
	aT = Fn7000(m, l0, f, K, b+120, L)
	a = m.M
	c = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	if aT != 0 {
		goto B
	}
C:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	j = 0
	goto b
y:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH == 0 {
		goto A
	}
	m.StepsLeft = c - 1
	aI = Fn1070(m, J, l0, f, I)
	a = m.M
	c = m.StepsLeft
	goto z
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bd | -498216206336
	j = 1
	goto b
B:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aW == 0 {
		goto D
	}
	m.StepsLeft = c - 1
	aX = Fn1070(m, L, l0, f, K)
	a = m.M
	c = m.StepsLeft
	goto C
}
func Fn2367(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aV, f, aW, g, n, o, aX, aY, l, R, S, T, p, z, U int32
	var V, W, X, Y, Z, aZ, A, aa, a0, a1, u, a2, ab, a3, ac, a4 int32
	var a5, a6, B, a7, h, ad, a8, ae, C, af, a9, ag, D, ah, k, ai int32
	var aj, c, e, ak, i, al, am, an, ao, ap, aq, ar, as, at, v, E int32
	var au, av, aw, ba, ax, ay, q, j, az, aA, aB, aC, F, aD, G, aE int32
	var H, aF, aG, aH, I, aI, aJ, aK, J, aL, K, L, aM, bb, aN, N int32
	var bc, r, w, bd, O, be, bf, bg, bh, bi, bj, bk, bl, bm, s, x int32
	var bn, P, bo, bp, bq, br, bs, bt, bu, bv, bw, aO, bx, aP, Q, by int32
	var t int32
	var aQ, d, aR, bz, bA, aS, bB, aT, aU int64
	_, _, _, _, _ = a0, a1, a4, a5, a6
	y = 2
	if 1073741824 < uint32(l1) {
		t = y
		goto b
	}
	aQ = base.I64_extend_i32_u(l1) * 20
	if base.I32_wrap_i64(int64(uint64(aQ)>>32)) != 0 {
		t = y
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aW + 996
	n = base.I32_wrap_i64(aQ)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if 1044481 <= uint32(n) {
		goto i
	}
	if uint32(n) <= 4080 {
		goto j
	}
	l = (n + 4095) & 2093056
	R = 28 - base.I32_clz(l-1)
	m.StepsLeft = b - 1
	S = Fn3409(m, g, l, R, 16, o)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto k
	}
	p = S
l:
	z = p & -1048576
	U = int32(uint32(p)>>15) & 28
	V = z | U
	W = 1
	X = 12
	Y = int32(uint32(p) >> (uint(X) % 32))
	Z = W << (uint(Y) % 32)
	aZ = *(*int32)(unsafe.Add(a, uint32(V)+52))
	*(*int32)(unsafe.Add(a, uint32(V)+52)) = int32(int64(Z) | int64(aZ))
	A = Y&255 + int32(uint32(l)>>(uint(X)%32)) - W
	aa = int32(uint32(A) >> 5)
	if uint32(A) < 256 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn10874(m, aa, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return t
d:
	if k == 0 {
		t = y
		goto b
	}
	if l1 == 0 {
		goto g
	}
	ai = l1 & 7
	aj = k + l1<<2
	if uint32(l1) < 8 {
		goto n
	}
	c = aj
	e = k
	ak = l1 & 2147483640
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(e+4))) = i
	al = 24
	*(*int64)(unsafe.Add(a, uint32(c+al))) = d
	am = 16
	*(*int64)(unsafe.Add(a, uint32(c+am))) = d
	an = 8
	*(*int32)(unsafe.Add(a, uint32(e+an))) = i
	*(*int64)(unsafe.Add(a, uint32(c+40))) = d
	ao = 32
	*(*int64)(unsafe.Add(a, uint32(c+ao))) = d
	*(*int32)(unsafe.Add(a, uint32(e+12))) = i
	*(*int64)(unsafe.Add(a, uint32(c+56))) = d
	*(*int64)(unsafe.Add(a, uint32(c+48))) = d
	*(*int32)(unsafe.Add(a, uint32(e+am))) = i
	*(*int64)(unsafe.Add(a, uint32(c+72))) = d
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = d
	*(*int32)(unsafe.Add(a, uint32(e+20))) = i
	*(*int64)(unsafe.Add(a, uint32(c+88))) = d
	*(*int64)(unsafe.Add(a, uint32(c+80))) = d
	*(*int32)(unsafe.Add(a, uint32(e+al))) = i
	*(*int64)(unsafe.Add(a, uint32(c+104))) = d
	*(*int64)(unsafe.Add(a, uint32(c+96))) = d
	*(*int32)(unsafe.Add(a, uint32(e+28))) = i
	*(*int64)(unsafe.Add(a, uint32(c+120))) = d
	*(*int64)(unsafe.Add(a, uint32(c+112))) = d
	ap = e + ao
	aq = c + 128
	ar = ak - an
	if ar != 0 {
		c = aq
		e = ap
		ak = ar
		goto o
	}
	if ai == 0 {
		goto g
	}
	as = aq
	at = ap
p:
	v = as
	E = at
	au = ai
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(v))) = aR
	av = au - 1
	if av != 0 {
		v = v + 16
		E = E + 4
		au = av
		goto q
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	if uint32(l1) < 2 {
		goto r
	}
	aw = base.I32_clz(l1 - 1)
s:
	bz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(aw) | bz&-256 + 256
	if f == 0 {
		goto t
	}
	ba = m.G1
	ax = ba + 172
	ay = int32(1) << (uint(32-aV) % 32)
	q = f
	j = f + ay<<2
	az = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aA) < 2 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aC = 32 - aB
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = aA & -2
	G = int32(uint32(aD) >> (uint(aB) % 32))
	aE = 2
	H = F + G<<(uint(aE)%32)
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(aF) < uint32(aE) {
		goto v
	}
	aH = -1
	I = 1
	aI = H
	aJ = G
	aK = aF
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK | J
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = (I + aJ) & int32(int64(aH<<(uint(aC)%32))^int64(aH))
	L = aL + K<<2
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(J) < uint32(aM) {
		I = I + J
		aI = L
		aJ = K
		aK = aM
		goto w
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aN = L
	N = aL + int32(1)<<(uint(32-bb)%32)<<2 + K<<4
x:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aD
	bA = *(*int64)(unsafe.Add(a, uint32(j)))
	aS = -523986010112
	*(*int64)(unsafe.Add(a, uint32(j))) = aS
	*(*int64)(unsafe.Add(a, uint32(N))) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = bB
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(bc) < 2 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if uint64(aT) < 18446743571198377984 {
		goto c
	}
	r = base.I32_wrap_i64(aT)
	w = r & -1048576
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if bd != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)+32))
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+8))))
	if be == 0 {
		goto c
	}
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(bf)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if bg == 1 {
		goto y
	}
z:
	bk = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, bk, r, bm)
	a = m.M
	b = m.StepsLeft
c:
	aU = *(*int64)(unsafe.Add(a, uint32(j)))
	if uint64(aU) < 18446743571198377984 {
		goto a
	}
	s = base.I32_wrap_i64(aU)
	x = s & -1048576
	bn = *(*int32)(unsafe.Add(a, uint32(x)))
	if bn != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+32))
	bo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+8))))
	if bo == 0 {
		goto a
	}
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(bp)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if bq == 1 {
		goto A
	}
B:
	bu = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, bu, s, bw)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	aO = az + 1
	if aO != ay {
		q = q + 4
		j = j + 16
		az = aO
		goto u
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = bx + 996
	if f&1048575 == 0 {
		goto C
	}
	Q = 1
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f&-1048576|int32(uint32(f)>>17)&4)+192))))
	if int32(uint32(by)>>(uint(int32(uint32(f)>>14))%32))&Q != 0 {
		t = Q
		goto b
	}
	m.StepsLeft = b - 1
	Fn3417(m, aP, f)
	a = m.M
	b = m.StepsLeft
	t = Q
	goto b
i:
	m.StepsLeft = b - 1
	aX = Fn3407(m, g, n, o, 0)
	a = m.M
	b = m.StepsLeft
	k = aX
	goto d
j:
	m.StepsLeft = b - 1
	aY = Fn3408(m, g, n, o, 0)
	a = m.M
	b = m.StepsLeft
	k = aY
	goto d
h:
	k = ah
	goto d
k:
	m.StepsLeft = b - 1
	T = Fn3410(m, g, l, R, o)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		ah = 0
		goto h
	}
	p = T
	goto l
e:
	ah = p
	goto h
m:
	a0 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(z+aa<<2)+84)), base.Ui32(int32(1)<<(uint(A)%32))))
	if o != 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a4 = 48
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)+48))))
	a6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ac)+48)), base.Ui32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+136))
	if a7 != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+60))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if ae == -1 {
		goto E
	}
	C = ae
F:
	if uint32(C) <= uint32(ad) {
		goto G
	}
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+72))))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+84))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if ag == -1 {
		goto H
	}
	D = ag
I:
	if uint32(af) < uint32(D) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3485(m, B, h, 29, af, D)
	a = m.M
	b = m.StepsLeft
f:
	goto e
D:
	a1 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(z+U)+116)), base.Ui32(Z)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22])))
	ab = a2 + l
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22]))) = ab
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23])))
	if uint32(ab) <= uint32(a3<<3) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3683(m, u+4992)
	a = m.M
	b = m.StepsLeft
	goto e
E:
	C = a8
	goto F
G:
	m.StepsLeft = b - 1
	Fn3485(m, B, h, 5, ad, C)
	a = m.M
	b = m.StepsLeft
	goto e
H:
	D = a9
	goto I
n:
	as = aj
	at = k
	goto p
r:
	aw = 32
	goto s
t:
	m.StepsLeft = b
	return 1
v:
	if F != 0 {
		goto J
	}
	aG = 0
K:
	aN = H
	N = F + aG<<2 + G<<4
	goto x
J:
	aG = int32(1) << (uint(aC) % 32)
	goto K
y:
	bh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+68))
	bj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bi != bj {
		goto c
	}
	goto z
A:
	br = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+68))
	bt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bs != bt {
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn3416(m, aP, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
}
func Fn2521(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var du, c, dv, aZ, f, a0, dw, dx, a1, a2, dy, V, a3, a4, dz, a5 int32
	var W, a6, a7, n, a8, dA, H, a9, ba, dB, bb, dC, bc, dD, bd, I int32
	var be, dE, bf, bg, bh, bi, bj, bk, o, bl, u, bm, bn, X, Y, bo int32
	var Z, bp, bq, br, aa, bs, bt, ab, bu, bv, ac, ad, bw, ae, bx, d int32
	var e, af, by, bz, v, dF, dG, g, dH, w, bA, ag, bB, J, bC, bD int32
	var bE, bF, ah, bG, bH, bI, dI, bJ, bK, bL, bM, bN, ai, aj, ak, bO int32
	var dJ, bP, bQ, bR, al, am, bS, dK, dL, bT, bU, dM, dN, K, dO, p int32
	var q, bV, dP, bW, L, bX, dQ, an, bY, dR, bZ, b0, b1, dS, ao, b2 int32
	var dT, b3, b4, dU, dV, dW, dX, dY, ap, b5, b6, x, dZ, d0, h, d1 int32
	var y, b7, aq, b8, N, b9, ca, cb, cc, ar, cd, ce, cf, d2, cg, ch int32
	var ci, cj, ck, as, at, au, cl, d3, cm, cn, co, av, aw, cp, d4, d5 int32
	var cq, cr, d6, d7, O, d8, r, s, cs, d9, ct, P, cu, ea, ax, cv int32
	var eb, cw, cx, cy, ec, ay, cz, ed, cA, cB, ee, ef, eg, eh, ei, cC int32
	var z, ej, ek, i, el, A, cD, az, cE, Q, cF, cG, cH, cI, aA, cJ int32
	var cK, cL, em, cM, cN, cO, cP, cQ, aB, aC, aD, cR, en, cS, cT, cU int32
	var aE, aF, cV, eo, ep, cW, cX, eq, er, R, es, et, k, aG, cY, B int32
	var eu, ev, aH, aI, ew, ex, aJ, C, ey, ez, t, eA, l, aK, cZ, D int32
	var eB, eC, aL, aM, eD, eE, aN, E, eF, eG, c0, F, eH, eI, j, eJ int32
	var G, c1, aO, c2, S, c3, c4, c5, c6, aP, c7, c8, c9, eK, da, db int32
	var dc, dd, de, aQ, aR, aS, df, eL, dg, dh, di, aT, aU, dj, eM, eN int32
	var dk, dl, eO, eP, T, eQ, eR, eS, eT, aV, aW, dm, dn, do, eU, U int32
	var eV, dp, dq, eW, aX, eX, eY, eZ int32
	var e0, dr, ds, dt, e1, aY int64
	_, _, _, _, _ = dO, d8, es, eQ, eZ
	du = m.G0
	c = du - 16
	m.G0 = c
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if dv != 1 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e0 = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = e0 + 256
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	a1 = 32 - dx
	a2 = int32(1) << (uint(a1) % 32)
	dy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if dy != 0 {
		goto r
	}
	V = 0
s:
	if uint32(a0+dw) < uint32(int32(uint32(V*3)>>2)) {
		goto d
	}
	a3 = 2
	if uint32(a0) < uint32(int32(uint32(V)>>(uint(a3)%32))) {
		goto t
	}
	a4 = a2
u:
	m.StepsLeft = b - 1
	dz = Fn2522(m, f, a4)
	a = m.M
	b = m.StepsLeft
	if dz != 2 {
		goto d
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a5
	dr = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dr + 256
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if W == a5 {
		goto d
	}
	a6 = 32 - base.I32_wrap_i64(dr)&255
	a7 = int32(1) << (uint(a6) % 32)
	if 2 <= uint32(a6) {
		goto v
	}
	I = W
	be = a7
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = dE & -2
	bf = be - 1
	if bf != 0 {
		I = I + 4
		be = bf
		goto w
	}
x:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bg == 0 {
		goto d
	}
	ds = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bh = base.I32_wrap_i64(ds) & 255
	bi = 32 - bh
	bj = bi
	bk = bh
	o = bg
	bl = int32(1) << (uint(bi) % 32)
	u = 0
	dt = ds
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = 2
	bn = u << (uint(bm) % 32)
	X = o + bn
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	bo = 0
	if base.B2i32(uint32(bm) <= uint32(Y))&base.B2i32(Y&1 == bo) == bo {
		goto z
	}
	Z = int32(uint32(Y) >> (uint(bk) % 32))
	bp = o + Z<<2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bq&1 != 0 {
		goto A
	}
	ac = Z
	ad = bp
	bw = bq
B:
	if ac == u {
		goto a
	}
	ae = 2
	bx = o + bl<<(uint(ae)%32)
	d = bx + bn
	e = bx + ac<<(uint(ae)%32)
	if uint32(ae) <= uint32(bw) {
		goto C
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if ap == b5 {
		goto D
	}
	b6 = ap & -1048576
	x = *(*int32)(unsafe.Add(a, uint32(b6)))
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+273)))
	if dZ != 1 {
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(x)+156))
	if d == d0 {
		goto E
	}
	h = x + 128
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if d1 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b7 = -2
	aq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b8 = aq * -480352335
	if uint32(b8) <= 1 {
		goto F
	}
	N = b8 & b7
G:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ca = int32(uint32(N) >> (uint(b9) % 32))
	cb = ca << 2
	cc = y + cb
	ar = *(*int32)(unsafe.Add(a, uint32(cc)))
	if ar == 0 {
		goto b
	}
	cd = 32 - b9
	if y != 0 {
		goto H
	}
	ce = 0
I:
	cf = y + ce<<2
	if N == ar&-2 {
		goto J
	}
K:
	cg = -1
	ch = int32(int64(cg<<(uint(cd)%32)) ^ int64(cg))
	ci = ch & (ca + 1)
	cj = y + ci<<2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ck == 0 {
		goto b
	}
	as = 2
	at = ck
	au = ci
	cl = cj
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == at&-2 {
		goto M
	}
N:
	cm = (as + au) & ch
	cn = y + cm<<2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if co != 0 {
		as = as + 1
		at = co
		au = cm
		cl = cn
		goto L
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	r = *(*int32)(unsafe.Add(a, uint32(b6)))
	if r == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	s = r + 128
	cs = c + 12
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if d9 != 1 {
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	P = *(*int32)(unsafe.Add(a, uint32(r)+256))
	cu = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if cu != 0 {
		goto O
	}
P:
	cy = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if cy != 0 {
		goto Q
	}
R:
	ee = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if ee != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if uint32(eh) < uint32(ei) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, r, 20)
	a = m.M
	b = m.StepsLeft
e:
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if cC == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(cC&-1048576)))
	if z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if ej != 1 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(z)+156))
	if d == ek {
		goto U
	}
	i = z + 128
	el = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if el == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cD = -2
	az = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cE = az * -480352335
	if uint32(cE) <= 1 {
		goto V
	}
	Q = cE & cD
W:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	cG = int32(uint32(Q) >> (uint(cF) % 32))
	cH = cG << 2
	cI = A + cH
	aA = *(*int32)(unsafe.Add(a, uint32(cI)))
	if aA == 0 {
		goto a
	}
	cJ = 32 - cF
	if A != 0 {
		goto X
	}
	cK = 0
Y:
	cL = A + cK<<2
	if Q == aA&-2 {
		goto Z
	}
aa:
	cM = -1
	cN = int32(int64(cM<<(uint(cJ)%32)) ^ int64(cM))
	cO = cN & (cG + 1)
	cP = A + cO<<2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cQ == 0 {
		goto a
	}
	aB = 2
	aC = cQ
	aD = cO
	cR = cP
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == aC&-2 {
		goto ac
	}
ad:
	cS = (aB + aD) & cN
	cT = A + cS<<2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cU != 0 {
		aB = aB + 1
		aC = cU
		aD = cS
		cR = cT
		goto ab
	}
a:
	eR = *(*int32)(unsafe.Add(a, uint32(X)))
	eS = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(X))) = eS
	*(*int32)(unsafe.Add(a, uint32(ad))) = eR | 1
	e1 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aV = eT
	aW = u
	aY = e1
ae:
	if aV == 0 {
		goto d
	}
	dm = base.I32_wrap_i64(aY) & 255
	dn = 32 - dm
	do = int32(1) << (uint(dn) % 32)
	if uint32(aW) < uint32(do) {
		bj = dn
		bk = dm
		o = aV
		bl = do
		u = aW
		dt = aY
		goto y
	}
d:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if eU != 1 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(U)+20))
	dp = eV << 2
	if 12 <= uint32(dp) {
		goto af
	}
	aX = 4
ag:
	eX = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if eX == 0 {
		goto j
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if int32(uint32(aX)>>(uint(32-eY)%32)) != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	eZ = Fn2522(m, U, aX)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = c + 16
	m.StepsLeft = b
	return
r:
	V = a2
	goto s
t:
	a4 = a3 << (uint(a1) % 32)
	goto u
v:
	n = W
	a8 = a7 & -4
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(n)))
	H = -2
	*(*int32)(unsafe.Add(a, uint32(n))) = dA & H
	a9 = 4
	ba = n + a9
	dB = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = dB & H
	bb = n + 8
	dC = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = dC & H
	bc = n + 12
	dD = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = dD & H
	bd = a8 - a9
	if bd != 0 {
		n = n + 16
		a8 = bd
		goto ah
	}
	goto x
z:
	aV = o
	aW = u + 1
	aY = dt
	goto ae
A:
	br = -1
	aa = 1
	bs = Z
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = 1
	ab = (aa + bs) & int32(int64(br<<(uint(bj)%32))^int64(br))
	bu = o + ab<<2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv&bt != 0 {
		aa = aa + bt
		bs = ab
		goto ai
	}
	ac = ab
	ad = bu
	bw = bv
	goto B
k:
	et = m.G0
	k = et - 16
	m.G0 = k
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	if aG != 0 {
		goto aj
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aJ = ex
ak:
	if aJ == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(aJ&-1048576)))
	if C == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(C)+273)))
	if ey != 1 {
		goto f
	}
	ez = *(*int32)(unsafe.Add(a, uint32(C)+156))
	if d == ez {
		goto al
	}
	m.StepsLeft = b - 1
	Fn1413(m, C+128, k+12)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = k + 16
	t = c + 8
	eA = m.G0
	l = eA - 16
	m.G0 = l
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	if aK != 0 {
		goto am
	}
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	aN = eE
an:
	if aN == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(aN&-1048576)))
	if E == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(E)+273)))
	if eF != 1 {
		goto g
	}
	eG = *(*int32)(unsafe.Add(a, uint32(E)+156))
	if e == eG {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn1413(m, E+128, l+12)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = l + 16
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c0 == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c0&-1048576)))
	if F == 0 {
		goto a
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(F)+273)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	if eH != 1 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(F)+156))
	if t == eI {
		goto ap
	}
	j = F + 128
	eJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if eJ == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c1 = -2
	aO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c2 = aO * -480352335
	if uint32(c2) <= 1 {
		goto aq
	}
	S = c2 & c1
ar:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	c4 = int32(uint32(S) >> (uint(c3) % 32))
	c5 = c4 << 2
	c6 = G + c5
	aP = *(*int32)(unsafe.Add(a, uint32(c6)))
	if aP == 0 {
		goto h
	}
	c7 = 32 - c3
	if G != 0 {
		goto as
	}
	c8 = 0
at:
	c9 = G + c8<<2
	if S == aP&-2 {
		goto au
	}
av:
	da = -1
	db = int32(int64(da<<(uint(c7)%32)) ^ int64(da))
	dc = db & (c4 + 1)
	dd = G + dc<<2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	if de == 0 {
		goto h
	}
	aQ = 2
	aR = de
	aS = dc
	df = dd
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == aR&-2 {
		goto ax
	}
ay:
	dg = (aQ + aS) & db
	dh = G + dg<<2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	if di != 0 {
		aQ = aQ + 1
		aR = di
		aS = dg
		df = dh
		goto aw
	}
h:
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto e
az:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto k
C:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	by = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if af == by {
		goto az
	}
	bz = af & -1048576
	v = *(*int32)(unsafe.Add(a, uint32(bz)))
	if v == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(v)+273)))
	if dF != 1 {
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(v)+156))
	if d == dG {
		goto aA
	}
	g = v + 128
	dH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dH == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bA = -2
	ag = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bB = ag * -480352335
	if uint32(bB) <= 1 {
		goto aB
	}
	J = bB & bA
aC:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bD = int32(uint32(J) >> (uint(bC) % 32))
	bE = bD << 2
	bF = w + bE
	ah = *(*int32)(unsafe.Add(a, uint32(bF)))
	if ah == 0 {
		goto c
	}
	bG = 32 - bC
	if w != 0 {
		goto aD
	}
	bH = 0
aE:
	bI = w + bH<<2
	if J == ah&-2 {
		goto aF
	}
aG:
	bJ = -1
	bK = int32(int64(bJ<<(uint(bG)%32)) ^ int64(bJ))
	bL = bK & (bD + 1)
	bM = w + bL<<2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bN == 0 {
		goto c
	}
	ai = 2
	aj = bN
	ak = bL
	bO = bM
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == aj&-2 {
		goto aI
	}
aJ:
	bP = (ai + ak) & bK
	bQ = w + bP<<2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR != 0 {
		ai = ai + 1
		aj = bR
		ak = bP
		bO = bQ
		goto aH
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	p = *(*int32)(unsafe.Add(a, uint32(bz)))
	if p == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 8
	q = p + 128
	bV = c + 12
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if dP != 1 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	L = *(*int32)(unsafe.Add(a, uint32(p)+256))
	bX = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bX != 0 {
		goto aK
	}
aL:
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if b1 != 0 {
		goto aM
	}
aN:
	dU = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if dU != 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 0
	dW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(dX) < uint32(dY) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, p, 20)
	a = m.M
	b = m.StepsLeft
i:
	goto k
aA:
	*(*int32)(unsafe.Add(a, uint32(v)+156)) = 0
	goto c
aB:
	J = bA
	goto aC
aD:
	bH = int32(1) << (uint(bG) % 32)
	goto aE
n:
	if uint32(al) < 2 {
		goto c
	}
	if al&1 != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
aR:
	dL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bT = 1
	bU = dL - bT
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bU
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	dN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dN != 0 {
		goto aS
	}
	K = 0
aT:
	if base.B2i32(uint32(K) < 5)|base.B2i32(uint32(int32(uint32(K)>>2)) < uint32(bU)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	dO = Fn1135(m, g, int32(uint32(K)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
aF:
	dI = *(*int32)(unsafe.Add(a, uint32(bE+bI)))
	if dI == ag {
		al = ah
		am = bF
		goto n
	}
	goto aG
aI:
	dJ = *(*int32)(unsafe.Add(a, uint32(bI+ak<<2)))
	if dJ == ag {
		al = aj
		am = bO
		goto n
	}
	goto aJ
aQ:
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = bS
	dK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dK + bS
	goto aR
aS:
	K = bT << (uint(32-dM) % 32)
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
	dQ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	an = dQ
	bY = bX << 2
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(bW-dR) <= 1048575 {
		goto i
	}
	bZ = 4
	b0 = bY - bZ
	if b0 != 0 {
		an = an + bZ
		bY = b0
		goto aV
	}
	goto aL
aM:
	dS = *(*int32)(unsafe.Add(a, uint32(L)+80))
	ao = dS
	b2 = b1 << 2
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(bW-dT) <= 1048575 {
		goto i
	}
	b3 = 4
	b4 = b2 - b3
	if b4 != 0 {
		ao = ao + b3
		b2 = b4
		goto aW
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	dV = Fn1535(m, q, p+156)
	a = m.M
	b = m.StepsLeft
	if dV == 0 {
		goto aU
	}
	goto aP
E:
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = 0
	goto b
F:
	N = b7
	goto G
H:
	ce = int32(1) << (uint(cd) % 32)
	goto I
o:
	if uint32(av) < 2 {
		goto b
	}
	if av&1 != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
aY:
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cq = 1
	cr = d5 - cq
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cr
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	d7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if d7 != 0 {
		goto aZ
	}
	O = 0
a0:
	if base.B2i32(uint32(O) < 5)|base.B2i32(uint32(int32(uint32(O)>>2)) < uint32(cr)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d8 = Fn1135(m, h, int32(uint32(O)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
J:
	d2 = *(*int32)(unsafe.Add(a, uint32(cb+cf)))
	if d2 == aq {
		av = ar
		aw = cc
		goto o
	}
	goto K
M:
	d3 = *(*int32)(unsafe.Add(a, uint32(cf+au<<2)))
	if d3 == aq {
		av = at
		aw = cl
		goto o
	}
	goto N
aX:
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cp
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d4 + cp
	goto aY
aZ:
	O = cq << (uint(32-d6) % 32)
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ea = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ax = ea
	cv = cu << 2
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(ct-eb) <= 1048575 {
		goto e
	}
	cw = 4
	cx = cv - cw
	if cx != 0 {
		ax = ax + cw
		cv = cx
		goto a2
	}
	goto P
Q:
	ec = *(*int32)(unsafe.Add(a, uint32(P)+80))
	ay = ec
	cz = cy << 2
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(ct-ed) <= 1048575 {
		goto e
	}
	cA = 4
	cB = cz - cA
	if cB != 0 {
		ay = ay + cA
		cz = cB
		goto a3
	}
	goto R
S:
	m.StepsLeft = b - 1
	ef = Fn1535(m, s, r+156)
	a = m.M
	b = m.StepsLeft
	if ef == 0 {
		goto a1
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = 0
	goto a
V:
	Q = cD
	goto W
X:
	cK = int32(1) << (uint(cJ) % 32)
	goto Y
p:
	if uint32(aE) < 2 {
		goto a
	}
	if aE&1 != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
a5:
	ep = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cW = 1
	cX = ep - cW
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cX
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	er = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if er != 0 {
		goto a6
	}
	R = 0
a7:
	if base.B2i32(uint32(R) < 5)|base.B2i32(uint32(int32(uint32(R)>>2)) < uint32(cX)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	es = Fn1135(m, i, int32(uint32(R)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
Z:
	em = *(*int32)(unsafe.Add(a, uint32(cH+cL)))
	if em == az {
		aE = aA
		aF = cI
		goto p
	}
	goto aa
ac:
	en = *(*int32)(unsafe.Add(a, uint32(cL+aD<<2)))
	if en == az {
		aE = aC
		aF = cR
		goto p
	}
	goto ad
a4:
	cV = 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV
	eo = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = eo + cV
	goto a5
a6:
	R = cW << (uint(32-eq) % 32)
	goto a7
aj:
	cY = aG & -1048576
	B = *(*int32)(unsafe.Add(a, uint32(cY)))
	if B == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(B)+273)))
	if eu != 1 {
		goto l
	}
	ev = *(*int32)(unsafe.Add(a, uint32(B)+156))
	if e == ev {
		goto a8
	}
	m.StepsLeft = b - 1
	Fn1413(m, B+128, k+4)
	a = m.M
	b = m.StepsLeft
l:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	aI = *(*int32)(unsafe.Add(a, uint32(cY)))
	if aI == 0 {
		aJ = aH
		goto ak
	}
	if aH != 0 {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	m.StepsLeft = b - 1
	Fn1422(m, aI, aI+128, k+8, 20)
	a = m.M
	b = m.StepsLeft
	goto f
a8:
	*(*int32)(unsafe.Add(a, uint32(B)+156)) = 0
	goto l
a9:
	ew = *(*int32)(unsafe.Add(a, uint32(aH&-1048576)))
	if ew != 0 {
		goto f
	}
	goto ba
al:
	*(*int32)(unsafe.Add(a, uint32(C)+156)) = 0
	goto f
am:
	cZ = aK & -1048576
	D = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if D == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(D)+273)))
	if eB != 1 {
		goto m
	}
	eC = *(*int32)(unsafe.Add(a, uint32(D)+156))
	if t == eC {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn1413(m, D+128, l+4)
	a = m.M
	b = m.StepsLeft
m:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	aM = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if aM == 0 {
		aN = aL
		goto an
	}
	if aL != 0 {
		goto bc
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e
	m.StepsLeft = b - 1
	Fn1422(m, aM, aM+128, l+8, 20)
	a = m.M
	b = m.StepsLeft
	goto g
bb:
	*(*int32)(unsafe.Add(a, uint32(D)+156)) = 0
	goto m
bc:
	eD = *(*int32)(unsafe.Add(a, uint32(aL&-1048576)))
	if eD != 0 {
		goto g
	}
	goto bd
ao:
	*(*int32)(unsafe.Add(a, uint32(E)+156)) = 0
	goto g
ap:
	*(*int32)(unsafe.Add(a, uint32(F)+156)) = 0
	goto a
aq:
	S = c1
	goto ar
as:
	c8 = int32(1) << (uint(c7) % 32)
	goto at
q:
	if uint32(aT) < 2 {
		goto h
	}
	if aT&1 != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
bf:
	eN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dk = 1
	dl = eN - dk
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dl
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	eP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eP != 0 {
		goto bg
	}
	T = 0
bh:
	if base.B2i32(uint32(T) < 5)|base.B2i32(uint32(int32(uint32(T)>>2)) < uint32(dl)) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	eQ = Fn1135(m, j, int32(uint32(T)>>1))
	a = m.M
	b = m.StepsLeft
	goto h
au:
	eK = *(*int32)(unsafe.Add(a, uint32(c5+c9)))
	if eK == aO {
		aT = aP
		aU = c6
		goto q
	}
	goto av
ax:
	eL = *(*int32)(unsafe.Add(a, uint32(c9+aS<<2)))
	if eL == aO {
		aT = aR
		aU = df
		goto q
	}
	goto ay
be:
	dj = 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dj
	eM = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = eM + dj
	goto bf
bg:
	T = dk << (uint(32-eO) % 32)
	goto bh
af:
	dq = 1
	eW = base.I32_div_u_s(dp|2, int32(3))
	aX = dq << (uint(0-base.I32_clz(eW-dq)) % 32)
	goto ag
}
func Fn2656(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, c, C, D, E, h, i, aq, ar, j, q, F, G, as, at, au int32
	var r, av, g, H, I, aw, J, K, ax, L, N, O, f, s, t, ay int32
	var az, aA, aB, P, k, aC, aD, Q, u, R, S, aE, T, U, V, aF int32
	var W, aG, aH, X, aI, aJ, v, aK, Y, Z, aL, aa, ab, aM, aN, ac int32
	var aO, aP, ad, w, aQ, aR, ae, aS, aT, af, ag, aU, ah, aV, aW, ai int32
	var aX, aY, aj, aZ, a0, ak, a1, a2, e, al, l, a3, a4, n, x, y int32
	var z, a5, a6, A, a7, a8, d, a9, am, ba, bb, o, bc, bd, be, p int32
	var bf, an, B int32
	var ao, bg int64
	ap = m.G0
	c = ap - 32
	m.G0 = c
	C = l0 + 624
	D = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	E = D << 5
	h = C + E
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((i-17)&255) <= 1 {
		goto h
	}
	J = 255
	K = (i&J - 25) & J
	if uint32(K) <= 81 {
		goto i
	}
	L = 0
j:
	N = i
	O = E
	f = L
k:
	s = 0
	t = l0 + 628
	ay = *(*int32)(unsafe.Add(a, uint32(t+O)))
	m.StepsLeft = b - 1
	az = Fn2679(m, l0, f, ay, l1, N&255)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(az == s)|base.B2i32(f == s) != 0 {
		B = s
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ao = *(*int64)(unsafe.Add(a, uint32(t+aA<<5)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if P != 0 {
		goto l
	}
m:
	u = l0 + 948
	R = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if R != 0 {
		goto n
	}
	U = c + 12
	V = 0
	m.StepsLeft = b - 1
	aF = Fn3324(m, u, U, V)
	a = m.M
	b = m.StepsLeft
	if aF == V {
		goto e
	}
	W = U
o:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aG == 5 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aH + X
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aI - X) & 3
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aJ)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v + 16
	aK = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
	Y = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if Y != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aM = Fn3324(m, u, c+31, 1)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto q
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	ac = aN
r:
	if ac&255 == 29 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = a0 + ak
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (a1 - ak) & 3
	m.StepsLeft = b - 1
	a2 = Fn2680(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	e = a2
a:
	al = 0
	if e == al {
		o = al
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if uint32(a3) <= 27 {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+4))
	y = (0-x)&7 + x
	z = y + 28
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(uint32(a5) < uint32(z))|base.B2i32(uint32(z) < uint32(x)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	if y != 0 {
		d = y
		goto g
	}
f:
	m.StepsLeft = b - 1
	a6 = Fn2611(m, l, 28)
	a = m.M
	b = m.StepsLeft
	A = a6
u:
	if A != 0 {
		d = A
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(a7)+73)) = uint8(a8)
	o = 0
c:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	B = o
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return B
v:
	an = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, base.I32_wrap_i64(ao), 215, an)
	a = m.M
	b = m.StepsLeft
	B = an
	goto d
w:
	be = m.G0
	p = be - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	m.StepsLeft = b - 1
	bf = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = bf
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if j&-268435456 == 268435456 {
		goto x
	}
	r = j & -268238848
	if r != 537001984 {
		goto y
	}
	g = 2
b:
	if g != ar-aq {
		goto z
	}
	H = i
A:
	I = D << 5
	aw = *(*int32)(unsafe.Add(a, uint32(C+I)+16))
	N = H
	O = I
	f = aw
	goto k
x:
	q = j & 268435455
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F)+276))
	if uint32(G) <= uint32(q) {
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(F)+272))
	at = *(*int32)(unsafe.Add(a, uint32(as+q<<2)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	g = au
	goto b
B:
	g = 3
	goto b
y:
	if r == 536936448 {
		g = 1
		goto b
	}
	if r != 536870912 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(j&65535*12)+uint32(_consts[24])))
	g = av
	goto b
z:
	H = 126
	goto A
i:
	ax = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[25])))
	L = ax
	goto j
l:
	k = P
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aC == 0 {
		goto D
	}
E:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Q != 0 {
		k = Q
		goto C
	}
	goto m
D:
	aD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aD == f {
		goto v
	}
	goto E
n:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = R - S
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	T = (aE + S) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = T
	W = l0 + T<<5 + 624
	goto o
p:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Y - Z
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aa = (aL + Z) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aa<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(ab)
	ac = ab
	goto r
q:
	o = 0
	goto c
s:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aO != 0 {
		goto F
	}
	w = 0
	m.StepsLeft = b - 1
	aQ = Fn3324(m, u, c+30, w)
	a = m.M
	b = m.StepsLeft
	if aQ == w {
		e = w
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aR + ae
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aS - ae) & 3
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	af = aT
G:
	if af&255 == 101 {
		goto H
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+5)))
	if aV&1 == 0 {
		goto I
	}
J:
	ai = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 240, ai, 1)
	a = m.M
	b = m.StepsLeft
	e = ai
	goto a
F:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(aP+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(ad)
	af = ad
	goto G
H:
	ag = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 239, ag, 1)
	a = m.M
	b = m.StepsLeft
	e = ag
	goto a
K:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aY = *(*int32)(unsafe.Add(a, uint32(t+aX<<5)))
	aj = 0
	m.StepsLeft = b - 1
	aZ = Fn2660(m, l0, aY, l1, aj, aj)
	a = m.M
	b = m.StepsLeft
	e = aZ
	goto a
I:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+33)))
	if aW&64 == 0 {
		goto K
	}
	goto J
g:
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	a9 = 1026
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = am
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bb = ba & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bb)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = ao&4294967295 | bg<<32
	o = d
	goto c
t:
	m.StepsLeft = b - 1
	a4 = Fn2612(m, l, 28)
	a = m.M
	b = m.StepsLeft
	A = a4
	goto u
}
func Fn2822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, d, aF, G, aG, g, H, I, J, l, n, aH, aI, o, u, K int32
	var L, aJ, aK, aL, v, aM, h, N, O, aN, aO, P, Q, i, w, aP int32
	var R, aQ, aR, aS, aT, aU, e, S, aV, aW, aX, x, T, y, p, q int32
	var U, V, aY, W, X, aZ, Y, a0, a1, a2, a3, a4, Z, a5, aa, ab int32
	var z, j, a6, A, ac, ad, ae, a7, af, ag, a8, ah, r, a9, ai, ba int32
	var aj, ak, bb, s, bc, f, bd, be, B, al, C, am, an, ao, ap, D int32
	var aq, ar, bf, as, t, bg, bh, at, bi, bj, au, av, bk, bl, aw, bm int32
	var ax, bn, E, bo, ay, az, aA, bp, k, aB, bq, aC, c int32
	var aD, F int64
	aE = m.G0
	d = aE - 48
	m.G0 = d
	if base.B2i32(uint32((l2-56)&255) < 16)|base.B2i32(uint32(l2-73) < 6)|base.B2i32(l2 == 17) == 0 {
		goto k
	}
	aG = m.G0
	g = aG - 32
	m.G0 = g
	H = l0 + 624
	I = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	J = I << 5
	l = H + J
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((n-17)&255) <= 1 {
		goto l
	}
	m.StepsLeft = b - 1
	aO = Fn3364(m, n&255)
	a = m.M
	b = m.StepsLeft
	P = n
	Q = J
	i = aO
m:
	w = *(*int32)(unsafe.Add(a, uint32(l0+Q+628)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	if aQ&1 == 0 {
		goto n
	}
o:
	if i == 536871040 {
		goto p
	}
	if i != 536870925 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 8432773
	m.StepsLeft = b - 1
	aS = Fn2688(m, l0, w, 171, g)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		goto d
	}
	e = 536870925
e:
	m.G0 = g + 32
	if e == 0 {
		goto q
	}
	if e == 536870925 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	x = aX << 5
	aD = *(*int64)(unsafe.Add(a, uint32(l0+x+628)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = e
	if e == 536870934 {
		goto s
	}
t:
	if e == 536871040 {
		goto u
	}
	T = 15
v:
	y = x
	p = T
i:
	q = l0 + 936
	F = *(*int64)(unsafe.Add(a, uint32(l0+y+628)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if U != 0 {
		goto w
	}
	X = d + 47
	m.StepsLeft = b - 1
	aZ = Fn3341(m, q, X, 1)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		goto f
	}
	Y = X
x:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if a0 == 110 {
		goto y
	}
	C = base.I32_wrap_i64(F)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	an = 1
	ao = am + an
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ap - an) & 3
	D = 0
	if base.B2i32(l3 == D)|base.B2i32(l5 == D) == D {
		goto z
	}
	if l5 == 0 {
		goto g
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	switch bk - 1094 {
	case 0:
		goto j
	case 1:
		goto g
	default:
	}
A:
	ax = 0
	m.StepsLeft = b - 1
	bn = Fn2780(m, l0, ax, l4, 1, ax)
	a = m.M
	b = m.StepsLeft
	E = bn
B:
	if E == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = E
	k = p
b:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = F
	aB = 0
	m.StepsLeft = b - 1
	bq = Fn2806(m, l0, e, l1, d+8, aB)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		goto D
	}
	aC = aB
E:
	c = aC
a:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
k:
	if uint32(l2) <= 125 {
		goto F
	}
	G = 8573029
G:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	m.StepsLeft = b - 1
	Fn11114(m, l0, 258, d+16, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[26])))
	G = aF
	goto G
H:
	m.StepsLeft = b - 1
	Fn10874(m, u, L)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if o&-268435456 == 268435456 {
		goto I
	}
	v = o & -268238848
	if v != 537001984 {
		goto J
	}
	h = 2
c:
	if h != aI-aH {
		goto K
	}
	N = n
L:
	O = I << 5
	aN = *(*int32)(unsafe.Add(a, uint32(H+O)+16))
	P = N
	Q = O
	i = aN
	goto m
I:
	u = o & 268435455
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+276))
	if uint32(L) <= uint32(u) {
		goto H
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+272))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+u<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	h = aL
	goto c
M:
	h = 3
	goto c
J:
	if v == 536936448 {
		h = 1
		goto c
	}
	if v != 536870912 {
		goto M
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o&65535*12)+uint32(_consts[24])))
	h = aM
	goto c
K:
	N = 126
	goto L
d:
	e = 0
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8482065
	m.StepsLeft = b - 1
	aU = Fn2688(m, l0, w, 171, g+16)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		e = 536871040
		goto e
	}
	goto d
h:
	m.StepsLeft = b - 1
	aT = Fn2679(m, l0, i, w, l4, P&255)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto d
	}
	e = i
	goto e
n:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(R)+33)))
	if aR&64 == 0 {
		goto h
	}
	goto o
q:
	c = e
	goto a
r:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(S)+168))
	*(*int32)(unsafe.Add(a, uint32(S)+168)) = aV + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	y = aW << 5
	p = 16
	goto i
s:
	if base.I32_wrap_i64(int64(uint64(aD)>>32)) == base.I32_wrap_i64(aD)+5 {
		y = x
		p = 19
		goto i
	}
	goto t
u:
	T = 18
	goto v
f:
	c = 0
	goto a
w:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = U - V
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	W = (aY + V) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = W
	Y = l0 + W<<5 + 624
	goto x
N:
	bp = 1095
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(bp)
	k = A
	goto b
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if a1 != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	a3 = Fn3341(m, q, d+47, 1)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = a4 + Z
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aa = (a5 - Z) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aa
	ab = aa
P:
	z = *(*int32)(unsafe.Add(a, uint32(l0+(ab<<5+32)&96+628)))
	j = 0
	m.StepsLeft = b - 1
	a6 = Fn2781(m, l0, base.B2i32(l5 != j), l4, 1, j)
	a = m.M
	b = m.StepsLeft
	if a6 == j {
		c = j
		goto a
	}
	A = 33
	ac = 0
	if base.B2i32(l3 == ac)|base.B2i32(l5 == ac) != 0 {
		k = A
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ad != 0 {
		goto Q
	}
	ag = d + 47
	m.StepsLeft = b - 1
	a8 = Fn3341(m, q, ag, 1)
	a = m.M
	b = m.StepsLeft
	if a8 == 0 {
		c = j
		goto a
	}
	ah = ag
R:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if base.B2i32(r == 65)|base.B2i32(r == 94) == 0 {
		goto S
	}
T:
	if r != 94 {
		goto U
	}
	if 4 <= uint32(l1) {
		goto V
	}
	bb = 1093
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(bb)
	s = 0
	bc = m.G0
	f = bc - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(s)
	m.StepsLeft = b - 1
	bd = Fn2739(m, l0, f+4, 235, f+12)
	a = m.M
	b = m.StepsLeft
	be = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if 3 <= uint32(be) {
		goto W
	}
	m.G0 = f + 16
	if bd == 0 {
		c = s
		goto a
	}
	B = 0
	m.StepsLeft = b - 1
	al = Fn2780(m, l0, B, l4, 1, B)
	a = m.M
	b = m.StepsLeft
	if al == B {
		c = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = al
	k = A
	goto b
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ab = a2
	goto P
Q:
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ad - ae
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	af = (a7 + ae) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = af
	ah = l0 + af<<5 + 624
	goto R
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = a9 + ai
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ba - ai) & 3
	goto T
U:
	if r != 65 {
		goto N
	}
	aj = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, z, 233, aj)
	a = m.M
	b = m.StepsLeft
	c = aj
	goto a
V:
	ak = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, z, 234, ak)
	a = m.M
	b = m.StepsLeft
	c = ak
	goto a
W:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l1 == 5 {
		goto X
	}
	az = 6
	if l1&az != az {
		k = p
		goto b
	}
	aA = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, C, 153, aA)
	a = m.M
	b = m.StepsLeft
	c = aA
	goto a
Y:
	bo = 1095
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(bo)
	goto g
j:
	aw = 0
	m.StepsLeft = b - 1
	bm = Fn2781(m, l0, aw, l4, 1, aw)
	a = m.M
	b = m.StepsLeft
	E = bm
	goto B
Z:
	bl = 1094
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(bl)
	goto j
z:
	if ao != 0 {
		goto aa
	}
	ar = d + 47
	m.StepsLeft = b - 1
	bf = Fn3341(m, q, ar, 1)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		goto f
	}
	as = ar
ab:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bg = base.B2i32(t == 65)
	if bg|base.B2i32(t == 94) == 0 {
		goto ac
	}
ad:
	if t == 65 {
		goto Z
	}
	if t != 94 {
		goto Y
	}
	bj = 1093
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(bj)
	au = 6
	if l1&au != au {
		goto A
	}
	av = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, C, 332, av)
	a = m.M
	b = m.StepsLeft
	c = av
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = am
	aq = ap & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aq
	as = l0 + aq<<5 + 624
	goto ab
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bh + at
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bi - at) & 3
	goto ad
C:
	c = 0
	goto a
X:
	ay = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, C, 152, ay)
	a = m.M
	b = m.StepsLeft
	c = ay
	goto a
D:
	aC = k
	goto E
}
func Fn2845(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, c, C, D, E, h, i, aq, ar, j, q, F, G, as, at, au int32
	var r, av, g, H, I, aw, J, K, ax, L, N, O, f, s, t, ay int32
	var az, aA, aB, P, k, aC, aD, Q, u, R, S, aE, T, U, V, aF int32
	var W, aG, aH, X, aI, aJ, v, aK, Y, Z, aL, aa, ab, aM, aN, ac int32
	var aO, aP, ad, w, aQ, aR, ae, aS, aT, af, ag, aU, ah, aV, aW, ai int32
	var aX, aY, aj, aZ, a0, ak, a1, a2, e, al, l, a3, a4, n, x, y int32
	var z, a5, a6, A, a7, a8, d, a9, am, ba, bb, o, bc, bd, be, p int32
	var bf, an, B int32
	var ao, bg int64
	ap = m.G0
	c = ap - 32
	m.G0 = c
	C = l0 + 624
	D = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	E = D << 5
	h = C + E
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((i-17)&255) <= 1 {
		goto h
	}
	J = 255
	K = (i&J - 25) & J
	if uint32(K) <= 81 {
		goto i
	}
	L = 0
j:
	N = i
	O = E
	f = L
k:
	s = 0
	t = l0 + 628
	ay = *(*int32)(unsafe.Add(a, uint32(t+O)))
	m.StepsLeft = b - 1
	az = Fn2679(m, l0, f, ay, l1, N&255)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(az == s)|base.B2i32(f == s) != 0 {
		B = s
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ao = *(*int64)(unsafe.Add(a, uint32(t+aA<<5)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if P != 0 {
		goto l
	}
m:
	u = l0 + 948
	R = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if R != 0 {
		goto n
	}
	U = c + 12
	V = 0
	m.StepsLeft = b - 1
	aF = Fn3351(m, u, U, V)
	a = m.M
	b = m.StepsLeft
	if aF == V {
		goto e
	}
	W = U
o:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aG == 5 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aH + X
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aI - X) & 3
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aJ)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v + 16
	aK = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
	Y = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if Y != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aM = Fn3351(m, u, c+31, 1)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto q
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	ac = aN
r:
	if ac&255 == 29 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = a0 + ak
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (a1 - ak) & 3
	m.StepsLeft = b - 1
	a2 = Fn2866(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	e = a2
a:
	al = 0
	if e == al {
		o = al
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if uint32(a3) <= 27 {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+4))
	y = (0-x)&7 + x
	z = y + 28
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(uint32(a5) < uint32(z))|base.B2i32(uint32(z) < uint32(x)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	if y != 0 {
		d = y
		goto g
	}
f:
	m.StepsLeft = b - 1
	a6 = Fn2611(m, l, 28)
	a = m.M
	b = m.StepsLeft
	A = a6
u:
	if A != 0 {
		d = A
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(a7)+73)) = uint8(a8)
	o = 0
c:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	B = o
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return B
v:
	an = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, base.I32_wrap_i64(ao), 215, an)
	a = m.M
	b = m.StepsLeft
	B = an
	goto d
w:
	be = m.G0
	p = be - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	m.StepsLeft = b - 1
	bf = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = bf
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if j&-268435456 == 268435456 {
		goto x
	}
	r = j & -268238848
	if r != 537001984 {
		goto y
	}
	g = 2
b:
	if g != ar-aq {
		goto z
	}
	H = i
A:
	I = D << 5
	aw = *(*int32)(unsafe.Add(a, uint32(C+I)+16))
	N = H
	O = I
	f = aw
	goto k
x:
	q = j & 268435455
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F)+276))
	if uint32(G) <= uint32(q) {
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(F)+272))
	at = *(*int32)(unsafe.Add(a, uint32(as+q<<2)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	g = au
	goto b
B:
	g = 3
	goto b
y:
	if r == 536936448 {
		g = 1
		goto b
	}
	if r != 536870912 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(j&65535*12)+uint32(_consts[24])))
	g = av
	goto b
z:
	H = 126
	goto A
i:
	ax = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[25])))
	L = ax
	goto j
l:
	k = P
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aC == 0 {
		goto D
	}
E:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Q != 0 {
		k = Q
		goto C
	}
	goto m
D:
	aD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aD == f {
		goto v
	}
	goto E
n:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = R - S
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	T = (aE + S) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = T
	W = l0 + T<<5 + 624
	goto o
p:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Y - Z
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aa = (aL + Z) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aa<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(ab)
	ac = ab
	goto r
q:
	o = 0
	goto c
s:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aO != 0 {
		goto F
	}
	w = 0
	m.StepsLeft = b - 1
	aQ = Fn3351(m, u, c+30, w)
	a = m.M
	b = m.StepsLeft
	if aQ == w {
		e = w
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aR + ae
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aS - ae) & 3
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	af = aT
G:
	if af&255 == 101 {
		goto H
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+5)))
	if aV&1 == 0 {
		goto I
	}
J:
	ai = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 240, ai, 1)
	a = m.M
	b = m.StepsLeft
	e = ai
	goto a
F:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(aP+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(ad)
	af = ad
	goto G
H:
	ag = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 239, ag, 1)
	a = m.M
	b = m.StepsLeft
	e = ag
	goto a
K:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aY = *(*int32)(unsafe.Add(a, uint32(t+aX<<5)))
	aj = 0
	m.StepsLeft = b - 1
	aZ = Fn2848(m, l0, aY, l1, aj, aj)
	a = m.M
	b = m.StepsLeft
	e = aZ
	goto a
I:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+33)))
	if aW&64 == 0 {
		goto K
	}
	goto J
g:
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	a9 = 1026
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = am
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bb = ba & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bb)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = ao&4294967295 | bg<<32
	o = d
	goto c
t:
	m.StepsLeft = b - 1
	a4 = Fn2612(m, l, 28)
	a = m.M
	b = m.StepsLeft
	A = a4
	goto u
}
func Fn2848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aw, c, ax, v, ay, w, x, K, L, N, y, O, P, Q, az int32
	var R, S, z, aA, aB, h, T, U, aC, V, W, A, aD, aE, k, X int32
	var aF, f, Y, Z, aa, l, n, aG, aH, o, B, ab, ac, aI, aJ, aK int32
	var C, aL, i, ad, ae, aM, aN, af, ag, j, D, aO, ah, aP, aQ, aR int32
	var aS, aT, g, aU, ai, aV, aj, ak, aW, p, E, q, al, aX, am, aY int32
	var an, ao, ap, aZ, a0, a1, aq, r, ar, a2, s, a3, a4, t, a5, a6 int32
	var u, F, G, H, a7, a8, I, a9, ba, d, bb, as, at, bc, bd, au int32
	var be, e int32
	var av, bf int64
	J = 0
	aw = m.G0
	c = aw - 32
	m.G0 = c
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if v != 0 {
		goto m
	}
n:
	y = 1
f:
	O = l0 + 948
	P = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if P != 0 {
		goto o
	}
	z = 0
	m.StepsLeft = b - 1
	aA = Fn3351(m, O, c+31, z)
	a = m.M
	b = m.StepsLeft
	if aA == z {
		e = z
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	h = aB
p:
	if h&255 != 101 {
		k = h
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if T != 0 {
		goto q
	}
	A = 0
	m.StepsLeft = b - 1
	aD = Fn3351(m, O, c+31, A)
	a = m.M
	b = m.StepsLeft
	if aD == A {
		e = A
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	k = aE
g:
	if uint32((k-56)&255) < 16 {
		goto h
	}
	X = k & 255
	if uint32(X-73) < 6 {
		goto h
	}
	if X != 17 {
		goto r
	}
h:
	aF = m.G0
	f = aF - 32
	m.G0 = f
	Y = l0 + 624
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aa = Z << 5
	l = Y + aa
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((n-17)&255) <= 1 {
		goto s
	}
	m.StepsLeft = b - 1
	aN = Fn3364(m, n&255)
	a = m.M
	b = m.StepsLeft
	af = n
	ag = aa
	j = aN
t:
	D = *(*int32)(unsafe.Add(a, uint32(l0+ag+628)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+5)))
	if aP&1 == 0 {
		goto u
	}
v:
	if j == 536871040 {
		goto w
	}
	if j != 536870925 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 8432773
	m.StepsLeft = b - 1
	aR = Fn2688(m, l0, D, 171, f)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		goto c
	}
	g = 536870925
d:
	m.G0 = f + 32
	if g != 0 {
		goto x
	}
	e = 0
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
m:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if ay != 0 {
		y = J
		goto f
	}
	w = v
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if x != 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if N != 0 {
		w = N
		goto y
	}
	goto n
z:
	if int32(1)<<(uint(x)%32)&234 != 0 {
		goto A
	}
	K = 0
B:
	if K != 0 {
		y = J
		goto f
	}
	L = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 241, L, 1)
	a = m.M
	b = m.StepsLeft
	e = L
	goto a
A:
	K = base.B2i32(uint32(x) <= 7)
	goto B
o:
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = P - Q
	az = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	R = (az + Q) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+R<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(S)
	h = S
	goto p
q:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = T - U
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	V = (aC + U) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0+V<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(W)
	k = W
	goto g
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if aZ != 0 {
		r = 10
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if a1&2 != 0 {
		goto D
	}
	aq = 10
E:
	r = aq
j:
	ar = l0 + 628
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	av = *(*int64)(unsafe.Add(a, uint32(ar+a2<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = av
	s = 0
	m.StepsLeft = b - 1
	a3 = Fn2867(m, l0, p, r, c+8, s)
	a = m.M
	b = m.StepsLeft
	if a3 == s {
		e = s
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bf = *(*int64)(unsafe.Add(a, uint32(ar+a4<<5)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if uint32(a5) <= 27 {
		goto F
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(u)+4))
	G = (0-F)&7 + F
	H = G + 28
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if base.B2i32(uint32(a7) < uint32(H))|base.B2i32(uint32(H) < uint32(F)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = H
	if G != 0 {
		d = G
		goto l
	}
k:
	m.StepsLeft = b - 1
	a8 = Fn2611(m, t, 28)
	a = m.M
	b = m.StepsLeft
	I = a8
G:
	if I != 0 {
		d = I
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(a9)+73)) = uint8(ba)
	e = s
	goto a
x:
	if g != 536870925 {
		p = g
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(ak)+168))
	*(*int32)(unsafe.Add(a, uint32(ak)+168)) = aW + 1
	p = 536870925
	goto e
r:
	if l3 != 0 {
		goto H
	}
	aj = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 300, aj, 1)
	a = m.M
	b = m.StepsLeft
	e = aj
	goto a
I:
	m.StepsLeft = b - 1
	Fn10874(m, B, ac)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if o&-268435456 == 268435456 {
		goto J
	}
	C = o & -268238848
	if C != 537001984 {
		goto K
	}
	i = 2
b:
	if i != aH-aG {
		goto L
	}
	ad = n
M:
	ae = Z << 5
	aM = *(*int32)(unsafe.Add(a, uint32(Y+ae)+16))
	af = ad
	ag = ae
	j = aM
	goto t
J:
	B = o & 268435455
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+276))
	if uint32(ac) <= uint32(B) {
		goto I
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ab)+272))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+B<<2)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	i = aK
	goto b
N:
	i = 3
	goto b
K:
	if C == 536936448 {
		i = 1
		goto b
	}
	if C != 536870912 {
		goto N
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o&65535*12)+uint32(_consts[24])))
	i = aL
	goto b
L:
	ad = 126
	goto M
c:
	g = 0
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8482065
	m.StepsLeft = b - 1
	aT = Fn2688(m, l0, D, 171, f+16)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		g = 536871040
		goto d
	}
	goto c
i:
	m.StepsLeft = b - 1
	aS = Fn2679(m, l0, j, D, l2, af&255)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		goto c
	}
	g = j
	goto d
u:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+33)))
	if aQ&64 == 0 {
		goto i
	}
	goto v
H:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aU + ai
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aV - ai) & 3
	p = 536870991
	goto e
C:
	q = 12
	al = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(al)+33)))
	if int32(uint32(aX&64)>>6) != 0 {
		goto O
	}
	am = 13
P:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(al)+5)))
	if aY&1 != 0 {
		goto Q
	}
	an = am
R:
	if h&255 == 101 {
		goto S
	}
	ao = an
T:
	if l4 != 0 {
		goto U
	}
	ap = ao
V:
	r = ap
	goto j
O:
	am = q
	goto P
Q:
	an = q
	goto R
S:
	ao = q
	goto T
U:
	ap = q
	goto V
D:
	aq = 11
	goto E
l:
	bb = 1047
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bb)
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(as)
	at = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = at
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bf
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bd = bc & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bd)
	au = base.B2i32(h&255 == 101)
	m.StepsLeft = b - 1
	be = Fn2868(m, l0, d, l1, at, au, p, as, au, l4, base.B2i32(r == 13))
	a = m.M
	b = m.StepsLeft
	e = be
	goto a
F:
	m.StepsLeft = b - 1
	a6 = Fn2612(m, t, 28)
	a = m.M
	b = m.StepsLeft
	I = a6
	goto G
}
func Fn2902(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aw, d, h, v, ax, ay, o, Q, w, az, aA, x, y, R, aB int32
	var z, S, aC, aD, aE, aF, aG, i, p, aH, A, aI, B, C, T, D int32
	var U, E, q, r, g, s, aJ, aK, V, W, aL, aM, X, Y, aN, Z int32
	var aO, F, aP, aQ, aR, aa, ab, G, ac, ad, aS, aT, ae, aU, aV, aW int32
	var af, aX, ag, ah, aY, j, k, H, aZ, a0, a1, I, J, l, ai, a2 int32
	var e, a3, a4, K, L, aj, ak, n, al, a5, t, am, N, an, ao, a6 int32
	var a7, a8, O, ap, a9, ba, aq, ar, as, at, au, f, c, P, bb int32
	var av int64
	u = 0
	aw = m.G0
	d = aw - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if v == u {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)+104))
	*(*int32)(unsafe.Add(a, uint32(v)+104)) = ay + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(o)+92))
	w = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if w == 0 {
		x = o
		y = Q
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)+104))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+108))
	if uint32(aA) <= uint32(az) {
		R = o
		goto k
	}
	x = o
	y = Q
e:
	if uint32(y) < uint32(d) {
		goto l
	}
	R = x
k:
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+72)) = uint8(aB)
	c = 0
a:
	P = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if P != 0 {
		goto m
	}
n:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if S != 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	aD = aC & 231
	*(*uint8)(unsafe.Add(a, uint32(l0)+764)) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if aE != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	if aG&4 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+1036))
	if uint32(p) <= uint32(i) {
		goto b
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if aH != 35 {
		goto b
	}
	A = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = A
	if uint32(A) < uint32(p) {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = i
b:
	U = 0
	E = l0 + 936
	q = U
	r = base.B2i32(S == U)
	g = u
	s = u
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aK != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	aL = Fn3359(m, E, d+13, 1)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto r
	}
	F = 0
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	if aP&1 == F {
		c = F
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	aR = aQ | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(aR)
	c = F
	goto a
j:
	ax = *(*int32)(unsafe.Add(a, uint32(h)+92))
	x = h
	y = ax
	goto e
s:
	B = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = B
	if uint32(p) <= uint32(B) {
		goto b
	}
	C = B
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	switch T - 10 {
	case 0, 3:
		goto b
	case 1, 2:
		goto u
	default:
	}
	if uint32(T-8232) < 2 {
		goto b
	}
u:
	D = C + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = D
	if uint32(D) < uint32(p) {
		C = D
		goto t
	}
	goto b
o:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if aI == 33 {
		goto s
	}
	goto p
f:
	ac = aa & 255
	if base.B2i32(ac == 0)|base.B2i32(ac == 14) != 0 {
		goto v
	}
	if g != 0 {
		goto w
	}
	j = s
x:
	m.StepsLeft = b - 1
	k = Fn2903(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto y
	}
	I = 1
	if q&I != 0 {
		K = I
		L = g
		goto g
	}
	if g != 0 {
		goto z
	}
	K = 0
	L = base.B2i32(k == 4)
g:
	aj = 0
	if (r^-1|base.B2i32(k != 3))&1 != 0 {
		f = aj
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	if ak == 0 {
		f = aj
		goto c
	}
	n = 1
	if ak != 536871402 {
		f = n
		goto c
	}
	av = *(*int64)(unsafe.Add(a, uint32(l0)+924))
	al = base.I32_wrap_i64(av)
	if al+12 != base.I32_wrap_i64(int64(uint64(av)>>32)) {
		f = n
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	am = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if am&4 == 0 {
		goto h
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(t)+88)))
	if am&4194304|N&24 == 0 {
		goto h
	}
	if N&8 != 0 {
		goto A
	}
	an = 8408434
B:
	if N&16 != 0 {
		goto C
	}
	ao = an
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	m.StepsLeft = b - 1
	Fn2623(m, l0, al, 287, d)
	a = m.M
	b = m.StepsLeft
i:
	c = 0
	goto a
q:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0+624+(V+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(W)
	aa = W
	ab = V
	G = 0
	goto f
r:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	X = 1
	Y = aM + X
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Y
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Z = (aN - X) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = Z
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	aa = aO
	ab = Z
	G = base.B2i32(Y == 0)
	goto f
c:
	q = K
	r = f
	g = L
	s = j
	goto d
h:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+33)))
	a7 = a6 | 128
	*(*uint16)(unsafe.Add(a, uint32(t)+33)) = uint16(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ap&256 != 0 {
		f = n
		goto c
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(O)+33)))
	if a9&64 != 0 {
		f = n
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	aq = 3
	ar = int32(uint32(ba)>>(uint(aq)%32)) & aq
	if ar != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ap | 256
	f = n
	goto c
v:
	ad = 1
	if G == 0 {
		c = ad
		goto a
	}
	m.StepsLeft = b - 1
	aS = Fn3359(m, E, d+14, 1)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aT + ae
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aU - ae) & 3
	c = ad
	goto a
w:
	if G != 0 {
		goto F
	}
	ah = ab
G:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+628+(ah<<5+32)&96)))
	j = aY
	goto x
F:
	m.StepsLeft = b - 1
	aV = Fn3359(m, E, d+15, 1)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aW + af
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ag = (aX - af) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ag
	ah = ag
	goto G
y:
	H = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	if aZ&1 == H {
		c = H
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	a1 = a0 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(a1)
	c = H
	goto a
z:
	J = 1
	l = 0
	switch k - 10 {
	case 0, 2:
		q = l
		r = l
		g = J
		s = j
		goto d
	default:
	}
	if uint32(k-5) < 4 {
		q = l
		r = l
		g = J
		s = j
		goto d
	}
	ai = 0
	a2 = m.G0
	e = a2 - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ai)
	m.StepsLeft = b - 1
	a3 = Fn2743(m, l0, e+4, 285, e+12)
	a = m.M
	b = m.StepsLeft
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if 3 <= uint32(a4) {
		goto H
	}
	m.G0 = e + 16
	if a3 == 0 {
		c = l
		goto a
	}
	K = I
	L = J
	goto g
H:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
A:
	an = 8421925
	goto B
C:
	ao = 8493252
	goto D
E:
	switch ar - 2 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	as = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 208, as, 1)
	a = m.M
	b = m.StepsLeft
	c = as
	goto a
J:
	au = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 210, au, 1)
	a = m.M
	b = m.StepsLeft
	c = au
	goto a
I:
	at = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 209, at, 1)
	a = m.M
	b = m.StepsLeft
	c = at
	goto a
m:
	bb = *(*int32)(unsafe.Add(a, uint32(P)+104))
	*(*int32)(unsafe.Add(a, uint32(P)+104)) = bb - 1
	goto n
}
func Fn2942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, d, aF, G, aG, g, H, I, J, l, n, aH, aI, o, u, K int32
	var L, aJ, aK, aL, v, aM, h, N, O, aN, aO, P, Q, i, w, aP int32
	var R, aQ, aR, aS, aT, aU, e, S, aV, aW, aX, x, T, y, p, q int32
	var U, V, aY, W, X, aZ, Y, a0, a1, a2, a3, a4, Z, a5, aa, ab int32
	var z, j, a6, A, ac, ad, ae, a7, af, ag, a8, ah, r, a9, ai, ba int32
	var aj, ak, bb, s, bc, f, bd, be, B, al, C, am, an, ao, ap, D int32
	var aq, ar, bf, as, t, bg, bh, at, bi, bj, au, av, bk, bl, aw, bm int32
	var ax, bn, E, bo, ay, az, aA, bp, k, aB, bq, aC, c int32
	var aD, F int64
	aE = m.G0
	d = aE - 48
	m.G0 = d
	if base.B2i32(uint32((l2-56)&255) < 16)|base.B2i32(uint32(l2-73) < 6)|base.B2i32(l2 == 17) == 0 {
		goto k
	}
	aG = m.G0
	g = aG - 32
	m.G0 = g
	H = l0 + 624
	I = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	J = I << 5
	l = H + J
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((n-17)&255) <= 1 {
		goto l
	}
	m.StepsLeft = b - 1
	aO = Fn3364(m, n&255)
	a = m.M
	b = m.StepsLeft
	P = n
	Q = J
	i = aO
m:
	w = *(*int32)(unsafe.Add(a, uint32(l0+Q+628)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	if aQ&1 == 0 {
		goto n
	}
o:
	if i == 536871040 {
		goto p
	}
	if i != 536870925 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 8432773
	m.StepsLeft = b - 1
	aS = Fn2688(m, l0, w, 171, g)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		goto d
	}
	e = 536870925
e:
	m.G0 = g + 32
	if e == 0 {
		goto q
	}
	if e == 536870925 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	x = aX << 5
	aD = *(*int64)(unsafe.Add(a, uint32(l0+x+628)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = e
	if e == 536870934 {
		goto s
	}
t:
	if e == 536871040 {
		goto u
	}
	T = 15
v:
	y = x
	p = T
i:
	q = l0 + 936
	F = *(*int64)(unsafe.Add(a, uint32(l0+y+628)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if U != 0 {
		goto w
	}
	X = d + 47
	m.StepsLeft = b - 1
	aZ = Fn3359(m, q, X, 1)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		goto f
	}
	Y = X
x:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if a0 == 110 {
		goto y
	}
	C = base.I32_wrap_i64(F)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	an = 1
	ao = am + an
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ap - an) & 3
	D = 0
	if base.B2i32(l3 == D)|base.B2i32(l5 == D) == D {
		goto z
	}
	if l5 == 0 {
		goto g
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	switch bk - 1094 {
	case 0:
		goto j
	case 1:
		goto g
	default:
	}
A:
	ax = 0
	m.StepsLeft = b - 1
	bn = Fn2906(m, l0, ax, l4, 1, ax)
	a = m.M
	b = m.StepsLeft
	E = bn
B:
	if E == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = E
	k = p
b:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = F
	aB = 0
	m.StepsLeft = b - 1
	bq = Fn2867(m, l0, e, l1, d+8, aB)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		goto D
	}
	aC = aB
E:
	c = aC
a:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
k:
	if uint32(l2) <= 125 {
		goto F
	}
	G = 8573029
G:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	m.StepsLeft = b - 1
	Fn11114(m, l0, 258, d+16, 1)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[26])))
	G = aF
	goto G
H:
	m.StepsLeft = b - 1
	Fn10874(m, u, L)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if o&-268435456 == 268435456 {
		goto I
	}
	v = o & -268238848
	if v != 537001984 {
		goto J
	}
	h = 2
c:
	if h != aI-aH {
		goto K
	}
	N = n
L:
	O = I << 5
	aN = *(*int32)(unsafe.Add(a, uint32(H+O)+16))
	P = N
	Q = O
	i = aN
	goto m
I:
	u = o & 268435455
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+276))
	if uint32(L) <= uint32(u) {
		goto H
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+272))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+u<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	h = aL
	goto c
M:
	h = 3
	goto c
J:
	if v == 536936448 {
		h = 1
		goto c
	}
	if v != 536870912 {
		goto M
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o&65535*12)+uint32(_consts[24])))
	h = aM
	goto c
K:
	N = 126
	goto L
d:
	e = 0
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8482065
	m.StepsLeft = b - 1
	aU = Fn2688(m, l0, w, 171, g+16)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		e = 536871040
		goto e
	}
	goto d
h:
	m.StepsLeft = b - 1
	aT = Fn2679(m, l0, i, w, l4, P&255)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto d
	}
	e = i
	goto e
n:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(R)+33)))
	if aR&64 == 0 {
		goto h
	}
	goto o
q:
	c = e
	goto a
r:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(S)+168))
	*(*int32)(unsafe.Add(a, uint32(S)+168)) = aV + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	y = aW << 5
	p = 16
	goto i
s:
	if base.I32_wrap_i64(int64(uint64(aD)>>32)) == base.I32_wrap_i64(aD)+5 {
		y = x
		p = 19
		goto i
	}
	goto t
u:
	T = 18
	goto v
f:
	c = 0
	goto a
w:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = U - V
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	W = (aY + V) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = W
	Y = l0 + W<<5 + 624
	goto x
N:
	bp = 1095
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(bp)
	k = A
	goto b
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if a1 != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	a3 = Fn3359(m, q, d+47, 1)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = a4 + Z
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aa = (a5 - Z) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aa
	ab = aa
P:
	z = *(*int32)(unsafe.Add(a, uint32(l0+(ab<<5+32)&96+628)))
	j = 0
	m.StepsLeft = b - 1
	a6 = Fn2907(m, l0, base.B2i32(l5 != j), l4, 1, j)
	a = m.M
	b = m.StepsLeft
	if a6 == j {
		c = j
		goto a
	}
	A = 33
	ac = 0
	if base.B2i32(l3 == ac)|base.B2i32(l5 == ac) != 0 {
		k = A
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ad != 0 {
		goto Q
	}
	ag = d + 47
	m.StepsLeft = b - 1
	a8 = Fn3359(m, q, ag, 1)
	a = m.M
	b = m.StepsLeft
	if a8 == 0 {
		c = j
		goto a
	}
	ah = ag
R:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if base.B2i32(r == 65)|base.B2i32(r == 94) == 0 {
		goto S
	}
T:
	if r != 94 {
		goto U
	}
	if 4 <= uint32(l1) {
		goto V
	}
	bb = 1093
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(bb)
	s = 0
	bc = m.G0
	f = bc - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(s)
	m.StepsLeft = b - 1
	bd = Fn2739(m, l0, f+4, 235, f+12)
	a = m.M
	b = m.StepsLeft
	be = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if 3 <= uint32(be) {
		goto W
	}
	m.G0 = f + 16
	if bd == 0 {
		c = s
		goto a
	}
	B = 0
	m.StepsLeft = b - 1
	al = Fn2906(m, l0, B, l4, 1, B)
	a = m.M
	b = m.StepsLeft
	if al == B {
		c = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = al
	k = A
	goto b
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ab = a2
	goto P
Q:
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ad - ae
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	af = (a7 + ae) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = af
	ah = l0 + af<<5 + 624
	goto R
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = a9 + ai
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ba - ai) & 3
	goto T
U:
	if r != 65 {
		goto N
	}
	aj = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, z, 233, aj)
	a = m.M
	b = m.StepsLeft
	c = aj
	goto a
V:
	ak = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, z, 234, ak)
	a = m.M
	b = m.StepsLeft
	c = ak
	goto a
W:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l1 == 5 {
		goto X
	}
	az = 6
	if l1&az != az {
		k = p
		goto b
	}
	aA = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, C, 153, aA)
	a = m.M
	b = m.StepsLeft
	c = aA
	goto a
Y:
	bo = 1095
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(bo)
	goto g
j:
	aw = 0
	m.StepsLeft = b - 1
	bm = Fn2907(m, l0, aw, l4, 1, aw)
	a = m.M
	b = m.StepsLeft
	E = bm
	goto B
Z:
	bl = 1094
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(bl)
	goto j
z:
	if ao != 0 {
		goto aa
	}
	ar = d + 47
	m.StepsLeft = b - 1
	bf = Fn3359(m, q, ar, 1)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		goto f
	}
	as = ar
ab:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bg = base.B2i32(t == 65)
	if bg|base.B2i32(t == 94) == 0 {
		goto ac
	}
ad:
	if t == 65 {
		goto Z
	}
	if t != 94 {
		goto Y
	}
	bj = 1093
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(bj)
	au = 6
	if l1&au != au {
		goto A
	}
	av = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, C, 332, av)
	a = m.M
	b = m.StepsLeft
	c = av
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = am
	aq = ap & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aq
	as = l0 + aq<<5 + 624
	goto ab
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bh + at
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bi - at) & 3
	goto ad
C:
	c = 0
	goto a
X:
	ay = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, C, 152, ay)
	a = m.M
	b = m.StepsLeft
	c = ay
	goto a
D:
	aC = k
	goto E
}
func Fn3011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, B, bG, b, f, ay, az, aA, h, aB, i, aC, C, aD, D, aE int32
	var aF, E, bH, bI, aG, F, G, aH, H, aI, aJ, aK, bJ, g, I, J int32
	var K, L, aL, aM, N, bK, aN, aO, O, j, aP, bL, aQ, aR, k, P int32
	var bM, Q, R, S, aS, bN, aT, l, n, o, T, bO, aU, U, V, aV int32
	var aW, bP, aX, bQ, aY, bR, p, aZ, bS, bT, bU, bV, bW, a0, W, bX int32
	var bY, bZ, a1, a2, b0, X, q, b1, b2, Y, b3, Z, b4, r, b5, a3 int32
	var aa, a4, a5, b6, a6, b7, b8, ab, b9, ca, cb, a7, ac, cc, d, cd int32
	var ad, ae, ce, cf, a8, a9, ba, cg, bb, ch, bc, af, ag, bd, ah, be int32
	var bf, ci, bg, bh, cj, bi, s, bj, bk, bl, bm, t, ai, bn, aj, ak int32
	var bo, bp, al, bq, br, bs, am, bt, an, ao, ap, ck, bu, bv, aq, bw int32
	var cl, bx, by, cm, cn, co, bz, cp, cq, cr, cs, ct, cu, cv, u, cw int32
	var bA, cx, v, cy, cz, w, bB, cA, cB, cC, cD, cE, bC, ar, cF, cG int32
	var cH, bD, bE, cI, as, x, cJ, cK, at, cL, au, av int32
	var bF, cM, cN, cO, aw, ax, cP, cQ, y, z, cR, A, cS int64
	e = l1
	B = 0
	bG = m.G0
	b = bG - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+392)))
	if ay != 0 {
		goto p
	}
	aO = f + 8
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if O != 0 {
		goto q
	}
r:
	k = aO + O<<4
	P = 0
s:
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(P)
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(bM)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if P != 0 {
		aU = k
		U = Q
		goto g
	}
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	if l2&-268435456 == 268435456 {
		goto t
	}
	ab = a3
u:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if ab == b9 {
		goto v
	}
	a7 = ab
w:
	ac = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = ac
	if ac == 0 {
		goto x
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	*(*int32)(unsafe.Add(a, uint32(cc+ac<<2-4))) = l2
	d = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	if ay == 0 {
		goto y
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+392)))
	if cr == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	cs = Fn3013(m, d, b+12, b+40, b+32)
	a = m.M
	c = m.StepsLeft
	if cs != 0 {
		goto b
	}
i:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(ct)+73)) = uint8(cu)
z:
	av = 0
j:
	m.G0 = b + 48
	m.StepsLeft = c
	return av
a:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l2&-268435456 == 268435456 {
		goto A
	}
B:
	if U != 0 {
		goto C
	}
	aY = aU
D:
	bR = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aZ = p + 5
	if aZ < 0 {
		goto E
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(bU-p) <= 4 {
		goto F
	}
	a0 = aZ
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a0
	W = e << 3
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[27]))))
	if bX&1 != 0 {
		goto H
	}
I:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a1 = bZ + p
	*(*int32)(unsafe.Add(a, uint32(a1)+1)) = bR
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(e)
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(W)+uint32(_consts[28]))))
	if 0 <= a2 {
		q = a2
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b0+p)+1)))
	if 3 <= uint32(e-131) {
		goto J
	}
	q = X + 3
c:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(W)+uint32(_consts[29]))))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	Y = b1 + (b2 - q)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = Y
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(b3) < uint32(Y) {
		goto K
	}
L:
	Z = 1
k:
	av = Z
	goto j
d:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if n == T {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(bO) < 2 {
		goto h
	}
	aU = 0
	U = o
	goto g
e:
	R = base.I32_wrap_i64(int64(uint64(A) >> 32))
	S = base.I32_wrap_i64(A)
	if S == 0 {
		goto M
	}
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1 < uint32(bN) {
		goto N
	}
	aT = 0
O:
	l = R
	n = S
	o = aT
	goto d
p:
	az = -2
	aA = l2 * -1640531527
	if uint32(aA) <= 1 {
		goto P
	}
	h = aA & az
Q:
	aB = 0
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if i == aB {
		l = B
		n = B
		o = aB
		goto d
	}
	bF = *(*int64)(unsafe.Add(a, uint32(f)))
	aC = base.I32_wrap_i64(bF) & 255
	C = int32(uint32(h) >> (uint(aC) % 32))
	aD = 2
	D = i + C<<(uint(aD)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	aE = 32 - aC
	aF = i + int32(1)<<(uint(aE)%32)<<(uint(aD)%32) + C<<4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		goto R
	}
	if E&-2 != h {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if l2 != bH {
		goto l
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	A = cN
	goto e
P:
	h = az
	goto Q
R:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+40))
	A = cM
	goto e
l:
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bI)
	aG = -1
	cO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	F = i
	G = E
	aH = C
	H = 1
	aI = D
	aJ = B
	aw = bF
	ax = cO
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aK = b + 32
	if aJ != 0 {
		g = F
		I = aK
		y = aw
		z = ax
		J = 1
		goto m
	}
	if G == 1 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = G | 1
	cQ = *(*int64)(unsafe.Add(a, uint32(f)))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = bJ
	I = b + 40
	y = cQ
	z = ax
	J = 0
m:
	K = (aH + H) & int32(int64(aG<<(uint(aE)%32))^int64(aG))
	L = g + K<<2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	if g != 0 {
		goto U
	}
	aL = 0
V:
	aM = g + aL<<2 + K<<4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		goto W
	}
	aN = I
X:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	cR = *(*int64)(unsafe.Add(a, uint32(aN)))
	A = cR
	goto e
T:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	g = F
	I = aK
	y = aw
	z = cP
	J = 1
	goto m
U:
	aL = int32(1) << (uint(32-base.I32_wrap_i64(y)&255) % 32)
	goto V
n:
	F = g
	G = N
	aH = K
	H = H + 1
	aI = L
	aJ = J
	aw = y
	ax = z
	goto S
W:
	if N&-2 != h {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if l2 != bK {
		goto n
	}
	aN = b + 40
	goto X
q:
	j = aO
	aP = O << 4
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if bL == l2 {
		k = j
		P = 1
		goto s
	}
	aQ = 16
	aR = aP - aQ
	if aR != 0 {
		j = j + aQ
		aP = aR
		goto Y
	}
	goto r
M:
	aS = 0
	l = R
	n = aS
	o = aS
	goto d
N:
	aT = S
	goto O
Z:
	b4 = m.G0
	r = b4 - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	m.StepsLeft = c - 1
	b5 = Fn10873(m, 8584077, r)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = b5
	base.Wasm_trap_unreachable()
	for {
	}
A:
	V = l2 & 268435455
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+276))
	if uint32(aW) <= uint32(V) {
		goto Z
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aV)+272))
	aX = *(*int32)(unsafe.Add(a, uint32(bP+V<<2)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = bQ | 4
	goto B
C:
	aY = U
	goto D
E:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(bS)+74)) = uint8(bT)
	Z = 0
	goto k
F:
	m.StepsLeft = c - 1
	bV = Fn2959(m, l0+12, 5)
	a = m.M
	c = m.StepsLeft
	if bV != 0 {
		bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		a0 = bW + 5
		goto G
	}
	Z = 0
	goto k
H:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = bY + 1
	goto I
J:
	if e == 227 {
		q = X
		goto c
	}
	q = X + 2
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = Y
	goto L
b:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bB = w + 5
	if bB < 0 {
		goto aa
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(cC-w) <= 4 {
		goto ab
	}
	bC = bB
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bC
	ar = e << 3
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[27]))))
	if cF&1 != 0 {
		goto ad
	}
ae:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bD = cH + w
	*(*int32)(unsafe.Add(a, uint32(bD)+1)) = cz
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(e)
	bE = int32(*(*int8)(unsafe.Add(a, uint32(ar)+uint32(_consts[28]))))
	if 0 <= bE {
		x = bE
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(cI+w)+1)))
	if 3 <= uint32(e-131) {
		goto af
	}
	x = as + 3
f:
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(ar)+uint32(_consts[29]))))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	at = cJ + (cK - x)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = at
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(cL) < uint32(at) {
		goto ag
	}
ah:
	au = 1
o:
	av = au
	goto j
x:
	bA = 0
	cx = m.G0
	v = cx - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	m.StepsLeft = c - 1
	cy = Fn10873(m, 8584077, v)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = cy
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	cv = m.G0
	u = cv - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(u))) = aa
	m.StepsLeft = c - 1
	cw = Fn10873(m, 8584077, u)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = cw
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aa = l2 & 268435455
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+276))
	if uint32(a5) <= uint32(aa) {
		goto ai
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(a4)+272))
	a6 = *(*int32)(unsafe.Add(a, uint32(b6+aa<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = b7 | 6
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	ab = b8
	goto u
v:
	m.StepsLeft = c - 1
	ca = Fn1084(m, l0+312, 1)
	a = m.M
	c = m.StepsLeft
	if ca == 0 {
		goto z
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	a7 = cb
	goto w
y:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+392)))
	if cd != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ae = d + 392
	if ad == ae {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = l2
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = cS
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cq + 1
	goto b
aj:
	m.StepsLeft = c - 1
	ce = Fn2773(m, d)
	a = m.M
	c = m.StepsLeft
	if ce == 0 {
		goto i
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cf == 0 {
		goto a
	}
	a8 = b + 40
	a9 = 32
	ba = 0
	cg = *(*int32)(unsafe.Add(a, uint32(a8)))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	af = a9 - bc
	ag = int32(1) << (uint(af) % 32)
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bd != 0 {
		goto ak
	}
	ah = ba
al:
	if uint32(int32(uint32(ah*3)>>2)) <= uint32(bb+ch) {
		goto am
	}
	bi = bc
	s = bd
	bj = af
	bk = ag
an:
	bl = -2
	bm = cg * -1640531527
	if uint32(bm) <= 1 {
		goto ao
	}
	t = bm & bl
ap:
	ai = int32(uint32(t) >> (uint(bi) % 32))
	bn = 2
	aj = s + ai<<(uint(bn)%32)
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(ak) < uint32(bn) {
		goto aq
	}
	bp = -1
	al = 1
	bq = ai
	br = aj
	bs = ak
ar:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	am = 1
	*(*int32)(unsafe.Add(a, uint32(br))) = bs | am
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = (al + bq) & int32(int64(bp<<(uint(bj)%32))^int64(bp))
	ao = bt + an<<2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(am) < uint32(ap) {
		al = al + am
		bq = an
		br = ao
		bs = ap
		goto ar
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bu = ao
	bv = ap
	aq = bt + int32(1)<<(uint(32-ck)%32)<<2 + an<<4
as:
	bw = 1
	if bv == bw {
		goto at
	}
	by = t
au:
	*(*int32)(unsafe.Add(a, uint32(bu))) = by
	cm = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(b+a9)))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = co + 1
	bz = bw
av:
	if bz != 0 {
		goto b
	}
	goto i
ak:
	ah = ag
	goto al
am:
	be = 2
	if uint32(bb) < uint32(int32(uint32(ah)>>(uint(be)%32))) {
		goto aw
	}
	bf = ag
ax:
	m.StepsLeft = c - 1
	ci = Fn2954(m, d, bf)
	a = m.M
	c = m.StepsLeft
	if ci == 2 {
		bz = ba
		goto av
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bh = 32 - bg
	cj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = bg
	s = cj
	bj = bh
	bk = int32(1) << (uint(bh) % 32)
	goto an
aw:
	bf = be << (uint(af) % 32)
	goto ax
ao:
	t = bl
	goto ap
aq:
	if s != 0 {
		goto ay
	}
	bo = 0
az:
	bu = aj
	bv = ak
	aq = s + bo<<2 + ai<<4
	goto as
ay:
	bo = bk
	goto az
at:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cl - bx
	by = t | bx
	goto au
aa:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cB = 1
	*(*uint8)(unsafe.Add(a, uint32(cA)+74)) = uint8(cB)
	au = 0
	goto o
ab:
	m.StepsLeft = c - 1
	cD = Fn2959(m, l0+12, 5)
	a = m.M
	c = m.StepsLeft
	if cD != 0 {
		cE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bC = cE + 5
		goto ac
	}
	au = 0
	goto o
ad:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = cG + 1
	goto ae
af:
	if e == 227 {
		x = as
		goto f
	}
	x = as + 2
	goto f
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = at
	goto ah
}
func Fn3023(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bm, c, aj, J, j, bn, k, l, bo, ak, bp, K, f, al, i, L int32
	var g, q, n, bq, br, r, am, an, w, ao, N, O, ap, aq, ar, as int32
	var bs, at, au, av, aw, P, Q, R, ax, bt, ay, az, aA, x, aB, bu int32
	var aC, aD, aE, aF, aG, S, aH, bv, aI, bw, aJ, bx, by, bz, T, aK int32
	var bA, bB, bC, aL, bD, bE, bF, U, bG, bH, bI, bJ, bK, aM, V, y int32
	var aN, z, s, aO, bL, bM, bN, A, aP, aQ, W, bO, X, aR, t, aS int32
	var bP, bQ, bR, B, aT, bS, bT, bU, o, bV, bW, bX, aU, bY, d, aV int32
	var bZ, b0, Y, C, aW, b1, aX, D, Z, aY, b2, aZ, b3, b4, a0, b5 int32
	var a1, b6, b7, aa, b8, b9, a2, ca, cb, a3, cc, cd, ce, ab, a4, cf int32
	var cg, ch, a5, ci, cj, ck, ac, cl, cm, cn, co, cp, cq, cr, a6, a7 int32
	var ad, E, a8, F, u, a9, cs, ct, cu, G, ba, bb, ae, cv, af, bc int32
	var v, bd, cw, cx, cy, H, be, cz, cA, cB, p, cC, cD, h, cE, ag int32
	var cF, cG, bf, cH, bg, bh, I, cI, cJ, bi, cK, ah, bj, cL, cM, cN int32
	var cO, cP, bk, cQ, cR, cS, ai, cT, bl, e int32
	var cU, cV, cW, cX, cY int64
	bm = m.G0
	c = bm - 48
	m.G0 = c
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aj != 0 {
		goto t
	}
u:
	e = 1
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
v:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
t:
	J = l0 + 12
	j = aj
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if bn == 1030 {
		ak = j
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	l = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if bo != 1030 {
		goto y
	}
	if k == 0 {
		ak = l
		goto l
	}
	K = l
	f = k
	al = 0
z:
	i = *(*int32)(unsafe.Add(a, uint32(K)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	g = c + 32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	n = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+392)))
	if bq != 0 {
		goto A
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if aA == 0 {
		goto c
	}
	x = n + 8
	aB = aA << 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if bu == i {
		aG = x
		S = L
		goto m
	}
	aC = 16
	aD = aB - aC
	if aD != 0 {
		x = x + aC
		aB = aD
		goto B
	}
c:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(q)+24)))
	aJ = 0
	if base.B2i32(bw == aJ)|base.B2i32(i == 536871015) == aJ {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
n:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if by != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn3088(m, c+24, q, l0, i)
	a = m.M
	b = m.StepsLeft
E:
	m.StepsLeft = b - 1
	bz = Fn3142(m, c+4)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		goto a
	}
	if al != 0 {
		goto F
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	bI = Fn2985(m, l0, bH)
	a = m.M
	b = m.StepsLeft
	if bI == 0 {
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if bJ == 0 {
		goto h
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+432)))
	if bK&1 != 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = V - aM
	if base.B2i32(0 < aM) == base.B2i32(y < V) {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
H:
	goto u
f:
	bl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bl != 0 {
		j = bl
		goto x
	}
	goto H
y:
	co = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	cp = Fn2985(m, l0, co)
	a = m.M
	b = m.StepsLeft
	if cp == 0 {
		goto I
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if cq == 0 {
		goto i
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+432)))
	if cr&1 != 0 {
		goto i
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = ad - a7
	if base.B2i32(a6 < a7) == base.B2i32(E < ad) {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if bp == 1057 {
		goto f
	}
	K = ak
	f = 0
	al = 1
	goto z
m:
	aH = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+9)) = uint16(aH)
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(aH)
	if S != 0 {
		goto K
	}
	aI = aG
L:
	cU = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = cU
	goto n
o:
	if uint32(aE) < 2 {
		goto c
	}
	aG = 0
	S = aF
	goto m
A:
	br = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if br == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)+8))
	am = -2
	an = i * -1640531527
	if uint32(an) <= 1 {
		goto M
	}
	w = an & am
N:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	N = int32(uint32(w) >> (uint(ao) % 32))
	O = *(*int32)(unsafe.Add(a, uint32(r+N<<2)))
	if O == 0 {
		goto c
	}
	ap = 32 - ao
	if r != 0 {
		goto O
	}
	aq = 0
P:
	ar = r + aq<<2
	if w == O&-2 {
		goto Q
	}
R:
	at = -1
	au = int32(int64(at<<(uint(ap)%32)) ^ int64(at))
	av = au & (N + 1)
	aw = *(*int32)(unsafe.Add(a, uint32(r+av<<2)))
	if aw == 0 {
		goto c
	}
	P = 2
	Q = av
	R = aw
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == R&-2 {
		goto T
	}
U:
	ay = (P + Q) & au
	az = *(*int32)(unsafe.Add(a, uint32(r+ay<<2)))
	if az != 0 {
		P = P + 1
		Q = ay
		R = az
		goto S
	}
	goto c
M:
	w = am
	goto N
O:
	aq = int32(1) << (uint(ap) % 32)
	goto P
Q:
	as = ar + N<<4
	bs = *(*int32)(unsafe.Add(a, uint32(as)))
	if i == bs {
		aE = O
		aF = as
		goto o
	}
	goto R
T:
	ax = ar + Q<<4
	bt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if i == bt {
		aE = R
		aF = ax
		goto o
	}
	goto U
K:
	aI = S
	goto L
C:
	bx = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bx
	cV = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = cV
	goto n
D:
	cW = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cW
	goto E
a:
	e = 0
	goto b
p:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(cm)+74)) = uint8(cn)
	goto a
g:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch b9 - 1059 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
q:
	m.StepsLeft = b - 1
	ce = Fn3143(m, c+4)
	a = m.M
	b = m.StepsLeft
	if ce == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a4 = ab + 1
	if a4 < 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ab == cf {
		goto X
	}
	a5 = a4
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a5
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cj = 226
	*(*uint8)(unsafe.Add(a, uint32(ci+ab))) = uint8(cj)
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ac = ck - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ac
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ac) <= uint32(cl) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ac
	goto f
F:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aK = T + 1
	if aK < 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if T == bA {
		goto Z
	}
	aL = aK
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aL
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(bD+T))) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	U = bF + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = U
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(U) <= uint32(bG) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = U
	goto g
Z:
	m.StepsLeft = b - 1
	bB = Fn11124(m, J, 1, 128)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aL = bC + 1
	goto aa
h:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bX&2 != 0 {
		goto ab
	}
	aa = 0
	m.StepsLeft = b - 1
	b8 = Fn3021(m, l0, f, aa, aa)
	a = m.M
	b = m.StepsLeft
	if b8 == aa {
		goto a
	}
	goto g
d:
	if o == 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = bW
	cX = *(*int64)(unsafe.Add(a, uint32(l0)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+292)) = cX
	goto h
r:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(bT)+74)) = uint8(bU)
	o = 0
	goto d
ac:
	m.StepsLeft = b - 1
	Fn10874(m, t, B)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	Fn10874(m, s, A)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aN = l0 + 92
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = V
	if 16 <= y {
		goto ae
	}
	aR = y
af:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aS = t + 1
	if aS < 0 {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if t == bP {
		goto ag
	}
	B = aS
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = B
	if uint32(B) <= uint32(t) {
		goto ac
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if aT == 0 {
		goto ai
	}
	bS = aR&15 | 96
	*(*uint8)(unsafe.Add(a, uint32(aT+t))) = uint8(bS)
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = -1
	o = 1
	goto d
ae:
	z = y
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aO = s + 1
	if aO < 0 {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if s == bL {
		goto ak
	}
	A = aO
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = A
	if uint32(A) <= uint32(s) {
		goto ad
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if aP == 0 {
		goto am
	}
	aQ = 127
	if uint32(aQ) <= uint32(z) {
		goto an
	}
	W = z
ao:
	bO = W | 128
	*(*uint8)(unsafe.Add(a, uint32(aP+s))) = uint8(bO)
	X = z - W
	if 15 < X {
		z = X
		goto aj
	}
	aR = X
	goto af
ak:
	m.StepsLeft = b - 1
	bM = Fn3002(m, aN, 1)
	a = m.M
	b = m.StepsLeft
	if bM != 0 {
		bN = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		A = bN + 1
		goto al
	}
	o = 0
	goto d
am:
	o = 0
	goto d
an:
	W = aQ
	goto ao
ag:
	m.StepsLeft = b - 1
	bQ = Fn3002(m, aN, 1)
	a = m.M
	b = m.StepsLeft
	if bQ != 0 {
		bR = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		B = bR + 1
		goto ah
	}
	o = 0
	goto d
ai:
	o = 0
	goto d
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(K)+16))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if bY == 1047 {
		goto ap
	}
	m.StepsLeft = b - 1
	b7 = Fn3026(m, l0, f, 1, aU)
	a = m.M
	b = m.StepsLeft
	if b7 != 0 {
		goto g
	}
	goto a
ap:
	d = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+68)))
	if aV&2048 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aU
	bZ = aV | 2048
	*(*uint16)(unsafe.Add(a, uint32(d)+68)) = uint16(bZ)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+89)))
	if b0&1 == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+64))
	C = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(C)+68))
	if uint32(Y) < uint32(aW) {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn10874(m, Y, aW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a1 = 0
	m.StepsLeft = b - 1
	b6 = Fn3021(m, l0, f, a1, a1)
	a = m.M
	b = m.StepsLeft
	if b6 != 0 {
		goto g
	}
	goto a
ar:
	m.StepsLeft = b - 1
	Fn10874(m, Z, aY)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+64))
	aX = b1 + Y*20
	D = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if D != 0 {
		goto as
	}
at:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+68)))
	*(*uint16)(unsafe.Add(a, uint32(aX)+16)) = uint16(b5)
	goto j
as:
	if D&-268435456 == 268435456 {
		goto au
	}
	a0 = D
av:
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = a0
	goto at
au:
	Z = D & 268435455
	aY = *(*int32)(unsafe.Add(a, uint32(C)+276))
	if uint32(aY) <= uint32(Z) {
		goto ar
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+272))
	aZ = *(*int32)(unsafe.Add(a, uint32(b2+Z<<2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = b3 | 6
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	a0 = b4
	goto av
W:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+44)))
	if cc == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	cd = Fn3382(m, a3+32, 1)
	a = m.M
	b = m.StepsLeft
	if cd == 0 {
		goto a
	}
	goto q
V:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+44)))
	if ca == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	cb = Fn3382(m, a2+32, 0)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		goto q
	}
	goto a
X:
	m.StepsLeft = b - 1
	cg = Fn11124(m, J, 1, 128)
	a = m.M
	b = m.StepsLeft
	if cg == 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a5 = ch + 1
	goto Y
I:
	e = 0
	goto b
i:
	h = 0
	m.StepsLeft = b - 1
	cE = Fn3021(m, l0, k, h, h)
	a = m.M
	b = m.StepsLeft
	if cE == h {
		e = h
		goto b
	}
	ag = 0
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	if cF != 1 {
		I = ag
		goto k
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if cG != 1028 {
		I = ag
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if cH != 1030 {
		I = ag
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	if uint32(bg-536870917) < 3 {
		goto aw
	}
	bh = 0
ax:
	I = bh
k:
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if cI == 1023 {
		goto ay
	}
	bi = 0
	m.StepsLeft = b - 1
	cK = Fn3045(m, l0, l, bi)
	a = m.M
	b = m.StepsLeft
	if cK == bi {
		e = h
		goto b
	}
az:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bj = ah + 1
	if bj < 0 {
		goto aA
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ah == cN {
		goto aB
	}
	bk = bj
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bk
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cR = 226
	*(*uint8)(unsafe.Add(a, uint32(cQ+ah))) = uint8(cR)
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ai = cS - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ai
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ai) <= uint32(cT) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ai
	goto f
e:
	if p == 0 {
		e = a6
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = cD
	cY = *(*int64)(unsafe.Add(a, uint32(l0)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+292)) = cY
	goto i
s:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cB = 1
	*(*uint8)(unsafe.Add(a, uint32(cA)+74)) = uint8(cB)
	p = 0
	goto e
aD:
	m.StepsLeft = b - 1
	Fn10874(m, v, H)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	Fn10874(m, u, G)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a8 = l0 + 92
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = ad
	if 16 <= E {
		goto aF
	}
	bc = E
aG:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bd = v + 1
	if bd < 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if v == cw {
		goto aH
	}
	H = bd
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = H
	if uint32(H) <= uint32(v) {
		goto aD
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if be == 0 {
		goto aJ
	}
	cz = bc&15 | 96
	*(*uint8)(unsafe.Add(a, uint32(be+v))) = uint8(cz)
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = -1
	p = 1
	goto e
aF:
	F = E
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	a9 = u + 1
	if a9 < 0 {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if u == cs {
		goto aL
	}
	G = a9
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = G
	if uint32(G) <= uint32(u) {
		goto aE
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ba == 0 {
		goto aN
	}
	bb = 127
	if uint32(bb) <= uint32(F) {
		goto aO
	}
	ae = F
aP:
	cv = ae | 128
	*(*uint8)(unsafe.Add(a, uint32(ba+u))) = uint8(cv)
	af = F - ae
	if 15 < af {
		F = af
		goto aK
	}
	bc = af
	goto aG
aL:
	m.StepsLeft = b - 1
	ct = Fn3002(m, a8, 1)
	a = m.M
	b = m.StepsLeft
	if ct != 0 {
		cu = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		G = cu + 1
		goto aM
	}
	p = 0
	goto e
aN:
	p = 0
	goto e
aO:
	ae = bb
	goto aP
aH:
	m.StepsLeft = b - 1
	cx = Fn3002(m, a8, 1)
	a = m.M
	b = m.StepsLeft
	if cx != 0 {
		cy = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		H = cy + 1
		goto aI
	}
	p = 0
	goto e
aJ:
	p = 0
	goto e
aw:
	bh = bg - 536870916
	goto ax
ay:
	m.StepsLeft = b - 1
	cJ = Fn3044(m, l0, l, 0, I)
	a = m.M
	b = m.StepsLeft
	if cJ != 0 {
		goto az
	}
	e = h
	goto b
aA:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cM = 1
	*(*uint8)(unsafe.Add(a, uint32(cL)+74)) = uint8(cM)
	e = h
	goto b
aB:
	m.StepsLeft = b - 1
	cO = Fn11124(m, J, 1, 128)
	a = m.M
	b = m.StepsLeft
	if cO == 0 {
		e = h
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bk = cP + 1
	goto aC
}
func Fn3192(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, bl, b, e, f, am, an, ao, h, ap, i, aq, y, ar, z, as int32
	var at, A, bm, bn, au, B, C, av, D, aw, ax, ay, bo, g, E, F int32
	var G, H, az, aA, I, bp, aB, aC, J, j, aD, bq, aE, aF, k, K int32
	var br, L, N, O, aG, bs, aH, l, n, o, P, bt, aI, Q, R, aJ int32
	var aK, bu, aL, bv, aM, bw, bx, p, by, aN, S, aO, aP, bz, aQ, bA int32
	var bB, T, bC, bD, bE, aR, U, bF, d, bG, V, W, bH, bI, aS, aT int32
	var bJ, aU, bK, aV, X, Y, aW, Z, aX, aY, bL, aZ, a0, bM, a1, q int32
	var a2, a3, a4, a5, r, aa, a6, ab, ac, a7, a8, ad, a9, ba, bb, ae int32
	var bc, af, ag, ah, bN, bd, be, ai, bf, bO, bg, bh, bP, bQ, bR, bi int32
	var bS, bT, bU, bV, bW, bX, bY, s, bZ, bj, b0, t, b1, b2, aj int32
	var bk, b3, b4, b5, ak, al, b6, b7, u, v, b8, w, b9 int64
	x = 0
	bl = m.G0
	b = bl - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+372))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+392)))
	if am != 0 {
		goto l
	}
	aC = f + 8
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J != 0 {
		goto m
	}
n:
	k = aC + J<<4
	K = 0
o:
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(K)
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	if K != 0 {
		aI = k
		Q = L
		goto e
	}
f:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	if l1&-268435456 == 268435456 {
		goto p
	}
	T = aN
q:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+324))
	if T == bC {
		goto r
	}
	aR = T
s:
	U = aR + 1
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = U
	if U == 0 {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+316))
	*(*int32)(unsafe.Add(a, uint32(bF+U<<2-4))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(e)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	if am == 0 {
		goto u
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+392)))
	if bU == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	bV = Fn3013(m, d, b+16, b+40, b+4)
	a = m.M
	c = m.StepsLeft
	if bV != 0 {
		goto b
	}
g:
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(bW)+73)) = uint8(bX)
v:
	aj = 0
h:
	m.G0 = b + 48
	m.StepsLeft = c
	return aj
a:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if l1&-268435456 == 268435456 {
		goto w
	}
x:
	if Q != 0 {
		goto y
	}
	aM = aI
z:
	bw = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bw
	aj = 1
	goto h
c:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if n == P {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(bt) < 2 {
		goto f
	}
	aI = 0
	Q = o
	goto e
d:
	N = base.I32_wrap_i64(int64(uint64(w) >> 32))
	O = base.I32_wrap_i64(w)
	if O == 0 {
		goto A
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1 < uint32(bs) {
		goto B
	}
	aH = 0
C:
	l = N
	n = O
	o = aH
	goto c
l:
	an = -2
	ao = l1 * -1640531527
	if uint32(ao) <= 1 {
		goto D
	}
	h = ao & an
E:
	ap = 0
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if i == ap {
		l = x
		n = x
		o = ap
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(f)))
	aq = base.I32_wrap_i64(bk) & 255
	y = int32(uint32(h) >> (uint(aq) % 32))
	ar = 2
	z = i + y<<(uint(ar)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	as = 32 - aq
	at = i + int32(1)<<(uint(as)%32)<<(uint(ar)%32) + y<<4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto F
	}
	if A&-2 != h {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(at)))
	if l1 != bm {
		goto i
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	w = b4
	goto d
D:
	h = an
	goto E
F:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	w = b3
	goto d
i:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(bn)
	au = -1
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	B = i
	C = A
	av = y
	D = 1
	aw = z
	ax = x
	ak = bk
	al = b5
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ay = b + 40
	if ax != 0 {
		g = B
		E = ay
		u = ak
		v = al
		F = 1
		goto j
	}
	if C == 1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = C | 1
	b7 = *(*int64)(unsafe.Add(a, uint32(f)))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = bo
	E = b + 8
	u = b7
	v = al
	F = 0
j:
	G = (av + D) & int32(int64(au<<(uint(as)%32))^int64(au))
	H = g + G<<2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	if g != 0 {
		goto I
	}
	az = 0
J:
	aA = g + az<<2 + G<<4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		goto K
	}
	aB = E
L:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	b8 = *(*int64)(unsafe.Add(a, uint32(aB)))
	w = b8
	goto d
H:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	g = B
	E = ay
	u = ak
	v = b6
	F = 1
	goto j
I:
	az = int32(1) << (uint(32-base.I32_wrap_i64(u)&255) % 32)
	goto J
k:
	B = g
	C = I
	av = G
	D = D + 1
	aw = H
	ax = F
	ak = u
	al = v
	goto G
K:
	if I&-2 != h {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if l1 != bp {
		goto k
	}
	aB = b + 8
	goto L
m:
	j = aC
	aD = J << 4
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if bq == l1 {
		k = j
		K = 1
		goto o
	}
	aE = 16
	aF = aD - aE
	if aF != 0 {
		j = j + aE
		aD = aF
		goto M
	}
	goto n
A:
	aG = 0
	l = N
	n = aG
	o = aG
	goto c
B:
	aH = O
	goto C
N:
	bx = m.G0
	p = bx - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	m.StepsLeft = c - 1
	by = Fn10873(m, 8584077, p)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = by
	base.Wasm_trap_unreachable()
	for {
	}
w:
	R = l1 & 268435455
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+400))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+276))
	if uint32(aK) <= uint32(R) {
		goto N
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aJ)+272))
	aL = *(*int32)(unsafe.Add(a, uint32(bu+R<<2)))
	bv = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bv | 4
	goto x
y:
	aM = Q
	goto z
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b2
	aj = 1
	goto h
t:
	bj = 0
	b0 = m.G0
	t = b0 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	m.StepsLeft = c - 1
	b1 = Fn10873(m, 8584077, t)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = b1
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bY = m.G0
	s = bY - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	m.StepsLeft = c - 1
	bZ = Fn10873(m, 8584077, s)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = bZ
	base.Wasm_trap_unreachable()
	for {
	}
p:
	S = l1 & 268435455
	aO = *(*int32)(unsafe.Add(a, uint32(e)+308))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+276))
	if uint32(aP) <= uint32(S) {
		goto O
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aO)+272))
	aQ = *(*int32)(unsafe.Add(a, uint32(bz+S<<2)))
	bA = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bA | 6
	bB = *(*int32)(unsafe.Add(a, uint32(e)+320))
	T = bB
	goto q
r:
	m.StepsLeft = c - 1
	bD = Fn1084(m, e+312, 1)
	a = m.M
	c = m.StepsLeft
	if bD == 0 {
		goto v
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+320))
	aR = bE
	goto s
u:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+392)))
	if bG != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	W = d + 392
	if V == W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = l1
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = b9
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bT + 1
	goto b
P:
	m.StepsLeft = c - 1
	bH = Fn2773(m, d)
	a = m.M
	c = m.StepsLeft
	if bH == 0 {
		goto g
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bI == 0 {
		goto a
	}
	aS = b + 40
	aT = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	X = 32 - aV
	Y = int32(1) << (uint(X) % 32)
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aW != 0 {
		goto Q
	}
	Z = aT
R:
	if uint32(int32(uint32(Z*3)>>2)) <= uint32(aU+bK) {
		goto S
	}
	a1 = aV
	q = aW
	a2 = X
	a3 = Y
T:
	a4 = -2
	a5 = bJ * -1640531527
	if uint32(a5) <= 1 {
		goto U
	}
	r = a5 & a4
V:
	aa = int32(uint32(r) >> (uint(a1) % 32))
	a6 = 2
	ab = q + aa<<(uint(a6)%32)
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(ac) < uint32(a6) {
		goto W
	}
	a8 = -1
	ad = 1
	a9 = aa
	ba = ab
	bb = ac
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb | ae
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = (ad + a9) & int32(int64(a8<<(uint(a2)%32))^int64(a8))
	ag = bc + af<<2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(ae) < uint32(ah) {
		ad = ad + ae
		a9 = af
		ba = ag
		bb = ah
		goto X
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bd = ag
	be = ah
	ai = bc + int32(1)<<(uint(32-bN)%32)<<2 + af<<4
Y:
	bf = 1
	if be == bf {
		goto Z
	}
	bh = r
aa:
	*(*int32)(unsafe.Add(a, uint32(bd))) = bh
	bP = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bR + 1
	bi = bf
ab:
	if bi != 0 {
		goto b
	}
	goto g
Q:
	Z = Y
	goto R
S:
	aX = 2
	if uint32(aU) < uint32(int32(uint32(Z)>>(uint(aX)%32))) {
		goto ac
	}
	aY = Y
ad:
	m.StepsLeft = c - 1
	bL = Fn2954(m, d, aY)
	a = m.M
	c = m.StepsLeft
	if bL == 2 {
		bi = aT
		goto ab
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	a0 = 32 - aZ
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = aZ
	q = bM
	a2 = a0
	a3 = int32(1) << (uint(a0) % 32)
	goto T
ac:
	aY = aX << (uint(X) % 32)
	goto ad
U:
	r = a4
	goto V
W:
	if q != 0 {
		goto ae
	}
	a7 = 0
af:
	bd = ab
	be = ac
	ai = q + a7<<2 + aa<<4
	goto Y
ae:
	a7 = a3
	goto af
Z:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bO - bg
	bh = r | bg
	goto aa
}
func Fn3223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bf, c, e, bg, bh, am, z, an, bi, bj, f, j, r, bk, ao int32
	var bl, s, bm, bn, bo, ap, bp, aq, t, ar, as, at, au, bq, A, br int32
	var bs, B, C, D, av, bt, bu, E, bv, bw, bx, g, by, k, aw, ax int32
	var d, l, ay, az, F, aA, G, aB, aC, H, bz, bA, aD, I, J, K int32
	var aE, aF, aG, bB, h, L, N, O, P, aH, aI, Q, bC, aJ, u, R int32
	var S, aK, bD, p, T, q, bE, bF, bG, aL, aM, U, V, aN, W, aO int32
	var aP, aQ, aR, aS, X, aT, Y, aU, Z, aa, aV, bH, bI, bJ, aW, aX int32
	var bK, bL, aY, aZ, ab, a0, a1, bM, a2, a3, ac, ad, a4, ae, a5, a6 int32
	var a7, a8, a9, af, ba, ag, bb, ah, ai, bc, bN, i, n, o, bO, bd int32
	var bP, aj int32
	var be, bQ, bR, bS, ak, al, bT, bU, v, w, bV, x int64
	y = 0
	bf = m.G0
	c = bf - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if bg == y {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if D&-268435456 != 268435456 {
		g = D
		goto b
	}
	av = D & 268435455
	bt = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if uint32(bt) <= uint32(av) {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+144))
	E = *(*int32)(unsafe.Add(a, uint32(bu+av<<2)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if bv&1 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	bx = Fn3175(m, l2, l1, E)
	a = m.M
	b = m.StepsLeft
	g = bx
b:
	if g == 0 {
		goto g
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if by != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return aj
g:
	aj = 0
	goto c
d:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if bE == 0 {
		goto q
	}
	if d == 0 {
		goto e
	}
	if p == 0 {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	if bI == 1 {
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	aY = 32 - bL
	aZ = int32(1) << (uint(aY) % 32)
	if T != 0 {
		goto t
	}
	ab = 0
u:
	if uint32(aX+bK) < uint32(int32(uint32(ab*3)>>2)) {
		i = p
		n = q
		o = d
		goto a
	}
	a0 = 2
	if uint32(aX) < uint32(int32(uint32(ab)>>(uint(a0)%32))) {
		goto v
	}
	a1 = aZ
w:
	m.StepsLeft = b - 1
	bM = Fn2608(m, k, a1)
	a = m.M
	b = m.StepsLeft
	if bM == 2 {
		goto e
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	a3 = 32 - a2
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = int32(uint32(d) >> (uint(a2) % 32))
	a4 = 2
	ae = ac + ad<<(uint(a4)%32)
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(a5) < uint32(a4) {
		goto x
	}
	a7 = -1
	a8 = ad
	a9 = a5
	af = 1
	ba = ae
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 | ag
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ah = (a8 + af) & int32(int64(a7<<(uint(a3)%32))^int64(a7))
	ai = bb + ah<<2
	bc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(ag) < uint32(bc) {
		a8 = ah
		a9 = bc
		af = af + ag
		ba = ai
		goto y
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	i = bb + int32(1)<<(uint(32-bN)%32)<<2 + ah<<3
	n = ai
	o = d
a:
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bO + bd
	aj = bd
	goto c
f:
	R = base.I32_wrap_i64(int64(uint64(x) >> 32))
	S = base.I32_wrap_i64(x)
	if S == 0 {
		p = S
		T = u
		q = R
		goto d
	}
	aK = 1
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(aK) < uint32(bD) {
		aj = aK
		goto c
	}
	p = S
	T = u
	q = R
	goto d
n:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am&64 != 0 {
		goto z
	}
	z = bh
A:
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if am&1024 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	bj = Fn3179(m, l2, l1, z, an)
	a = m.M
	b = m.StepsLeft
	f = bj
C:
	if f != 0 {
		goto D
	}
E:
	B = 0
h:
	C = B
i:
	g = C
	goto b
z:
	z = e + 8
	goto A
F:
	m.StepsLeft = b - 1
	Fn10874(m, j, A)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	bi = Fn3173(m, l2, l1, z, an)
	a = m.M
	b = m.StepsLeft
	f = bi
	goto C
D:
	if f&-268435456 != 268435456 {
		B = f
		goto h
	}
	j = f & 268435455
	r = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if uint32(j) < uint32(r) {
		goto G
	}
	s = j - r + 1
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(bm-r) < uint32(s) {
		goto H
	}
	ap = r
I:
	bp = *(*int32)(unsafe.Add(a, uint32(l3)))
	aq = 2
	t = bp + ap<<(uint(aq)%32)
	ar = t + s<<(uint(aq)%32)
	as = t + 4
	if uint32(as) < uint32(ar) {
		goto J
	}
	at = as
K:
	au = (at+(t^-1))&-4 + 4
	if au != 0 {
		goto L
	}
M:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	A = bq + s
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = A
	if uint32(A) <= uint32(j) {
		goto F
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(br+j<<2))) = e
	C = f
	goto i
G:
	bk = *(*int32)(unsafe.Add(a, uint32(l3)))
	ao = bk + j<<2
	bl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bl != 0 {
		B = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = e
	C = f
	goto i
N:
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(bs)
	goto E
H:
	m.StepsLeft = b - 1
	bn = Fn1587(m, l3, s)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		goto N
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ap = bo
	goto I
J:
	at = ar
	goto K
L:
	base.MemoryFill(m, t, int32(0), au)
	goto M
o:
	m.StepsLeft = b - 1
	bw = Fn3174(m, l2, l1, E)
	a = m.M
	b = m.StepsLeft
	g = bw
	goto b
p:
	k = l0 + 16
	aw = -2
	ax = g * -1640531527
	if uint32(ax) <= 1 {
		goto O
	}
	d = ax & aw
P:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == 0 {
		goto Q
	}
	be = *(*int64)(unsafe.Add(a, uint32(k)))
	az = base.I32_wrap_i64(be) & 255
	F = int32(uint32(d) >> (uint(az) % 32))
	aA = 2
	G = l + F<<(uint(aA)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	aB = 32 - az
	aC = l + int32(1)<<(uint(aB)%32)<<(uint(aA)%32) + F<<3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aC
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		goto R
	}
	if H&-2 != d {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if g != bz {
		goto j
	}
	bR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	u = l
	x = bR
	goto f
O:
	d = aw
	goto P
Q:
	ay = 0
	p = ay
	T = ay
	q = y
	goto d
R:
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	u = l
	x = bQ
	goto f
j:
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bA)
	aD = -1
	bS = *(*int64)(unsafe.Add(a, uint32(c)))
	I = 1
	J = H
	K = l
	aE = F
	aF = G
	aG = y
	ak = be
	al = bS
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG != 0 {
		h = K
		L = c
		v = ak
		w = al
		N = 1
		goto k
	}
	if J == 1 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = J | 1
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = bB
	L = c + 8
	v = bU
	w = al
	N = 0
k:
	O = (I + aE) & int32(int64(aD<<(uint(aB)%32))^int64(aD))
	P = h + O<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	if h != 0 {
		goto U
	}
	aH = 0
V:
	aI = h + aH<<2 + O<<3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aI
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		goto W
	}
	aJ = L
X:
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	bV = *(*int64)(unsafe.Add(a, uint32(aJ)))
	u = h
	x = bV
	goto f
T:
	bT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	h = K
	L = c
	v = ak
	w = bT
	N = 1
	goto k
U:
	aH = int32(1) << (uint(32-base.I32_wrap_i64(v)&255) % 32)
	goto V
l:
	I = I + 1
	J = Q
	K = h
	aE = O
	aF = P
	aG = N
	ak = v
	al = w
	goto S
W:
	if Q&-2 != d {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if g != bC {
		goto l
	}
	aJ = c + 8
	goto X
e:
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(bP)
	goto g
r:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	m.StepsLeft = b - 1
	bG = Fn2608(m, k, int32(1)<<(uint(32-bF)%32))
	a = m.M
	b = m.StepsLeft
	if bG == 2 {
		goto e
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	aM = 32 - aL
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	V = int32(uint32(d) >> (uint(aL) % 32))
	aN = 2
	W = U + V<<(uint(aN)%32)
	aO = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(aO) < uint32(aN) {
		goto Y
	}
	aQ = -1
	aR = V
	aS = aO
	X = 1
	aT = W
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS | Y
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = (aR + X) & int32(int64(aQ<<(uint(aM)%32))^int64(aQ))
	aa = aU + Z<<2
	aV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(Y) < uint32(aV) {
		aR = Z
		aS = aV
		X = X + Y
		aT = aa
		goto Z
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	i = aU + int32(1)<<(uint(32-bH)%32)<<2 + Z<<3
	n = aa
	o = d
	goto a
Y:
	if U != 0 {
		goto aa
	}
	aP = 0
ab:
	i = U + aP<<2 + V<<3
	n = W
	o = d
	goto a
aa:
	aP = int32(1) << (uint(aM) % 32)
	goto ab
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bJ - aW
	i = p
	n = q
	o = d | aW
	goto a
t:
	ab = aZ
	goto u
v:
	a1 = a0 << (uint(aY) % 32)
	goto w
x:
	if ac != 0 {
		goto ac
	}
	a6 = 0
ad:
	i = ac + a6<<2 + ad<<3
	n = ae
	o = d
	goto a
ac:
	a6 = int32(1) << (uint(a3) % 32)
	goto ad
}
func Fn3457(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cm, c, cn, aL, h, aM, co, cp, aN, aO, cq, O, aP, aQ, cr, aR int32
	var P, aS, aT, i, aU, cs, A, aV, aW, ct, aX, cu, aY, cv, aZ, B int32
	var a0, cw, a1, a2, cx, a3, a4, a5, a6, a7, j, a8, k, a9, Q, R int32
	var ba, S, bb, bc, bd, T, be, bf, U, bg, bh, V, W, bi, bj, bk int32
	var bl, d, e, cy, l, bm, s, cz, cA, X, bn, Y, Z, cB, n, t int32
	var cC, cD, aa, ab, cE, o, u, cF, cG, ac, ad, v, C, bo, ae, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, bp, f, cQ, cR, cS, w, bq, af int32
	var br, D, bs, bt, bu, bv, ag, bw, bx, by, cT, bz, bA, bB, bC, bD int32
	var ah, ai, aj, bE, cU, bF, bG, bH, ak, al, bI, cV, cW, bJ, bK, cX int32
	var cY, E, cZ, c0, p, bL, x, c1, c2, am, bM, an, ao, y, F, bN int32
	var ap, c3, c4, c5, c6, c7, c8, c9, da, db, bO, g, dc, dd, de, z int32
	var bP, aq, bQ, G, bR, bS, bT, bU, ar, bV, bW, bX, df, bY, bZ, b0 int32
	var b1, b2, as, at, au, b3, dg, b4, b5, b6, av, aw, b7, dh, di, b8 int32
	var b9, dj, dk, H, dl, dm, dn, do, ax, ay, ca, cb, cc, dp, I, dq int32
	var cd, ce, dr, az, ds, dt, du int32
	var dv, cf, cg, ch, J, q, aA, aB, dw, aC, aD, aE, dx, K, aF, aG int64
	var aH, dy, L, ci, cj, N, r, aI, aJ, dz, ck, cl, dA, aK int64
	_, _, _ = cZ, dl, du
	cm = m.G0
	c = cm - 32
	m.G0 = c
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if cn != 1 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dv = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = dv + 256
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+24))
	co = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	aN = 32 - cp
	aO = int32(1) << (uint(aN) % 32)
	cq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cq != 0 {
		goto m
	}
	O = 0
n:
	if uint32(aM+co) < uint32(int32(uint32(O*3)>>2)) {
		goto b
	}
	aP = 2
	if uint32(aM) < uint32(int32(uint32(O)>>(uint(aP)%32))) {
		goto o
	}
	aQ = aO
p:
	m.StepsLeft = b - 1
	cr = Fn3458(m, h, aQ, 0)
	a = m.M
	b = m.StepsLeft
	if cr != 2 {
		goto b
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aR
	cf = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cf + 256
	P = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if P == aR {
		goto b
	}
	aS = 32 - base.I32_wrap_i64(cf)&255
	aT = int32(1) << (uint(aS) % 32)
	if 2 <= uint32(aS) {
		goto q
	}
	B = P
	a0 = aT
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = cw & -2
	a1 = a0 - 1
	if a1 != 0 {
		B = B + 4
		a0 = a1
		goto r
	}
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a2 == 0 {
		goto b
	}
	cx = m.G1
	a3 = cx + 172
	cg = *(*int64)(unsafe.Add(a, uint32(h)+8))
	a4 = base.I32_wrap_i64(cg) & 255
	a5 = 32 - a4
	a6 = a5
	a7 = a4
	j = a2
	a8 = int32(1) << (uint(a5) % 32)
	k = 0
	ch = cg
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = 2
	Q = j + k<<(uint(a9)%32)
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	ba = 0
	if base.B2i32(uint32(a9) <= uint32(R))&base.B2i32(R&1 == ba) == ba {
		goto u
	}
	S = int32(uint32(R) >> (uint(a7) % 32))
	bb = j + S<<2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc&1 != 0 {
		goto v
	}
	V = S
	W = bb
	bi = bc
w:
	if V == k {
		goto a
	}
	bj = 2
	bk = j + a8<<(uint(bj)%32)
	bl = 24
	d = bk + k*bl
	e = bk + V*bl
	if uint32(bj) <= uint32(bi) {
		goto x
	}
	c0 = m.G0
	p = c0 - 16
	m.G0 = p
	N = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = -523986010112
	if 18446743571198377984 <= uint64(N) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = N
i:
	bM = 9
	r = base.I64_extend_i32_u(e + bM)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = r
	aI = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aJ = base.I64_extend_i32_u(d + bM)
	if aI != aJ {
		goto z
	}
A:
	m.G0 = p + 16
	ck = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(ck) < 18446743571198377984 {
		goto a
	}
	y = base.I32_wrap_i64(ck)
	F = y & -1048576
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if bN == 0 {
		goto B
	}
	g = bN
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if dc != 1 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if d == dd {
		goto D
	}
	de = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if de == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bP = -2
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	bQ = aq * -480352335
	if uint32(bQ) <= 1 {
		goto E
	}
	G = bQ & bP
F:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bS = int32(uint32(G) >> (uint(bR) % 32))
	bT = bS << 2
	bU = z + bT
	ar = *(*int32)(unsafe.Add(a, uint32(bU)))
	if ar == 0 {
		goto a
	}
	bV = 32 - bR
	if z != 0 {
		goto G
	}
	bW = 0
H:
	bX = z + bW<<2
	if G == ar&-2 {
		goto I
	}
J:
	bY = -1
	bZ = int32(int64(bY<<(uint(bV)%32)) ^ int64(bY))
	b0 = bZ & (bS + 1)
	b1 = z + b0<<2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b2 == 0 {
		goto a
	}
	as = 2
	at = b2
	au = b0
	b3 = b1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == at&-2 {
		goto L
	}
M:
	b4 = (as + au) & bZ
	b5 = z + b4<<2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if b6 != 0 {
		as = as + 1
		at = b6
		au = b4
		b3 = b5
		goto K
	}
a:
	dm = *(*int32)(unsafe.Add(a, uint32(Q)))
	dn = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = dn
	*(*int32)(unsafe.Add(a, uint32(W))) = dm | 1
	dA = *(*int64)(unsafe.Add(a, uint32(h)+8))
	do = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ax = do
	ay = k
	aK = dA
N:
	if ax == 0 {
		goto b
	}
	ca = base.I32_wrap_i64(aK) & 255
	cb = 32 - ca
	cc = int32(1) << (uint(cb) % 32)
	if uint32(ay) < uint32(cc) {
		a6 = cb
		a7 = ca
		j = ax
		a8 = cc
		k = ay
		ch = aK
		goto t
	}
b:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if dp != 1 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(I)+20))
	cd = dq << 2
	if 12 <= uint32(cd) {
		goto O
	}
	az = 4
P:
	ds = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if ds == 0 {
		goto f
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if int32(uint32(az)>>(uint(32-dt)%32)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	du = Fn3458(m, I, az, 0)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = c + 32
	m.StepsLeft = b
	return
m:
	O = aO
	goto n
o:
	aQ = aP << (uint(aN) % 32)
	goto p
q:
	i = P
	aU = aT & -4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	A = -2
	*(*int32)(unsafe.Add(a, uint32(i))) = cs & A
	aV = 4
	aW = i + aV
	ct = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = ct & A
	aX = i + 8
	cu = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cu & A
	aY = i + 12
	cv = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cv & A
	aZ = aU - aV
	if aZ != 0 {
		i = i + 16
		aU = aZ
		goto Q
	}
	goto s
u:
	ax = j
	ay = k + 1
	aK = ch
	goto N
v:
	bd = -1
	T = 1
	be = S
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = 1
	U = (T + be) & int32(int64(bd<<(uint(a6)%32))^int64(bd))
	bg = j + U<<2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh&bf != 0 {
		T = T + bf
		be = U
		goto R
	}
	V = U
	W = bg
	bi = bh
	goto w
x:
	cy = m.G0
	l = cy - 16
	m.G0 = l
	J = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = -523986010112
	if 18446743571198377984 <= uint64(J) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = J
j:
	bn = 9
	q = base.I64_extend_i32_u(c + bn)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	aA = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aB = base.I64_extend_i32_u(d + bn)
	if aA != aB {
		goto T
	}
U:
	m.G0 = l + 16
	cB = m.G0
	n = cB - 16
	m.G0 = n
	aC = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = -523986010112
	if uint64(aC) < 18446743571198377984 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aC)&-1048576)))
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+273)))
	if cC != 1 {
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if e == cD {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1413(m, t, n+12)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(n))) = aC
	m.StepsLeft = b - 1
	Fn1436(m, d, n)
	a = m.M
	b = m.StepsLeft
	aD = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aE = base.I64_extend_i32_u(e + 9)
	if aD != aE {
		goto W
	}
X:
	m.G0 = n + 16
	cE = m.G0
	o = cE - 16
	m.G0 = o
	aF = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = -523986010112
	if uint64(aF) < 18446743571198377984 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aF)&-1048576)))
	if u == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(u)+273)))
	if cF != 1 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if c == cG {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1413(m, u, o+12)
	a = m.M
	b = m.StepsLeft
e:
	*(*int64)(unsafe.Add(a, uint32(o))) = aF
	m.StepsLeft = b - 1
	Fn1436(m, e, o)
	a = m.M
	b = m.StepsLeft
	aG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aH = base.I64_extend_i32_u(c + 9)
	if aG != aH {
		goto Z
	}
aa:
	m.G0 = o + 16
	ci = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(ci) < 18446743571198377984 {
		goto a
	}
	v = base.I32_wrap_i64(ci)
	C = v & -1048576
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if bo == 0 {
		goto ab
	}
	f = bo
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if cQ != 1 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if c == cR {
		goto ad
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cS == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bq = -2
	af = *(*int32)(unsafe.Add(a, uint32(c+28)))
	br = af * -480352335
	if uint32(br) <= 1 {
		goto ae
	}
	D = br & bq
af:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bt = int32(uint32(D) >> (uint(bs) % 32))
	bu = bt << 2
	bv = w + bu
	ag = *(*int32)(unsafe.Add(a, uint32(bv)))
	if ag == 0 {
		goto c
	}
	bw = 32 - bs
	if w != 0 {
		goto ag
	}
	bx = 0
ah:
	by = w + bx<<2
	if D == ag&-2 {
		goto ai
	}
aj:
	bz = -1
	bA = int32(int64(bz<<(uint(bw)%32)) ^ int64(bz))
	bB = bA & (bt + 1)
	bC = w + bB<<2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bD == 0 {
		goto c
	}
	ah = 2
	ai = bD
	aj = bB
	bE = bC
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == ai&-2 {
		goto al
	}
am:
	bF = (ah + aj) & bA
	bG = w + bF<<2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH != 0 {
		ah = ah + 1
		ai = bH
		aj = bF
		bE = bG
		goto ak
	}
c:
	goto a
S:
	bm = base.I32_wrap_i64(J) & -1048576
	s = *(*int32)(unsafe.Add(a, uint32(bm)))
	if s == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(s)+273)))
	if cz != 1 {
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if d == cA {
		goto an
	}
	m.StepsLeft = b - 1
	Fn1413(m, s, l+8)
	a = m.M
	b = m.StepsLeft
g:
	*(*int64)(unsafe.Add(a, uint32(c))) = J
	X = *(*int32)(unsafe.Add(a, uint32(bm)))
	if X == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	m.StepsLeft = b - 1
	Fn1422(m, X, X, l+12, 19)
	a = m.M
	b = m.StepsLeft
	goto j
an:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = 0
	goto g
T:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aA
	dw = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dw
	Y = base.I32_wrap_i64(aA)
	if Y&1 == 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(Y&-2)+8)) = q
ap:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Z&1 == 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(Z&-2))) = q
ar:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aB
	goto U
ao:
	m.StepsLeft = b - 1
	Fn3449(m, Y, q)
	a = m.M
	b = m.StepsLeft
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3448(m, Z, q)
	a = m.M
	b = m.StepsLeft
	goto ar
V:
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = 0
	goto d
W:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aD
	dx = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dx
	K = base.I64_extend_i32_u(d + 9)
	aa = base.I32_wrap_i64(aD)
	if aa&1 == 0 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(aa&-2)+8)) = K
at:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ab&1 == 0 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(ab&-2))) = K
av:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aE
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aE
	goto X
as:
	m.StepsLeft = b - 1
	Fn3449(m, aa, K)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	m.StepsLeft = b - 1
	Fn3448(m, ab, K)
	a = m.M
	b = m.StepsLeft
	goto av
Y:
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = 0
	goto e
Z:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aG
	dy = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dy
	L = base.I64_extend_i32_u(e + 9)
	ac = base.I32_wrap_i64(aG)
	if ac&1 == 0 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(ac&-2)+8)) = L
ax:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ad&1 == 0 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(ad&-2))) = L
az:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aH
	goto aa
aw:
	m.StepsLeft = b - 1
	Fn3449(m, ac, L)
	a = m.M
	b = m.StepsLeft
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn3448(m, ad, L)
	a = m.M
	b = m.StepsLeft
	goto az
ab:
	ae = *(*int32)(unsafe.Add(a, uint32(C)+32))
	cH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+8))))
	if cH == 0 {
		goto a
	}
	cI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(cI)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto a
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if cJ == 1 {
		goto aA
	}
aB:
	cN = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, cN, v, cP)
	a = m.M
	b = m.StepsLeft
	cj = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(cj) < 18446743571198377984 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cj)&-1048576)))
	if bp == 0 {
		goto a
	}
	f = bp
	goto ac
aA:
	cK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+68))
	cM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cL != cM {
		goto a
	}
	goto aB
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	goto a
ae:
	D = bq
	goto af
ag:
	bx = int32(1) << (uint(bw) % 32)
	goto ah
k:
	if uint32(ak) < 2 {
		goto c
	}
	if ak&1 != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
aD:
	cW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bJ = 1
	bK = cW - bJ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bK
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cY != 0 {
		goto aE
	}
	E = 0
aF:
	if base.B2i32(uint32(E) < 5)|base.B2i32(uint32(int32(uint32(E)>>2)) < uint32(bK)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	cZ = Fn1135(m, f, int32(uint32(E)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
ai:
	cT = *(*int32)(unsafe.Add(a, uint32(bu+by)))
	if cT == af {
		ak = ag
		al = bv
		goto k
	}
	goto aj
al:
	cU = *(*int32)(unsafe.Add(a, uint32(by+aj<<2)))
	if cU == af {
		ak = ai
		al = bE
		goto k
	}
	goto am
aC:
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = bI
	cV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cV + bI
	goto aD
aE:
	E = bJ << (uint(32-cX) % 32)
	goto aF
y:
	bL = base.I32_wrap_i64(N) & -1048576
	x = *(*int32)(unsafe.Add(a, uint32(bL)))
	if x == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+273)))
	if c1 != 1 {
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if d == c2 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn1413(m, x, p+8)
	a = m.M
	b = m.StepsLeft
h:
	*(*int64)(unsafe.Add(a, uint32(e))) = N
	am = *(*int32)(unsafe.Add(a, uint32(bL)))
	if am == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e
	m.StepsLeft = b - 1
	Fn1422(m, am, am, p+12, 19)
	a = m.M
	b = m.StepsLeft
	goto i
aG:
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = 0
	goto h
z:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aI
	dz = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dz
	an = base.I32_wrap_i64(aI)
	if an&1 == 0 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(an&-2)+8)) = r
aI:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ao&1 == 0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(ao&-2))) = r
aK:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aJ
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aJ
	goto A
aH:
	m.StepsLeft = b - 1
	Fn3449(m, an, r)
	a = m.M
	b = m.StepsLeft
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3448(m, ao, r)
	a = m.M
	b = m.StepsLeft
	goto aK
B:
	ap = *(*int32)(unsafe.Add(a, uint32(F)+32))
	c3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)+8))))
	if c3 == 0 {
		goto a
	}
	c4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(c4)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto a
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	if c5 == 1 {
		goto aL
	}
aM:
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	db = *(*int32)(unsafe.Add(a, uint32(da<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, c9, y, db)
	a = m.M
	b = m.StepsLeft
	cl = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(cl) < 18446743571198377984 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cl)&-1048576)))
	if bO == 0 {
		goto a
	}
	g = bO
	goto C
aL:
	c6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+68))
	c8 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if c7 != c8 {
		goto a
	}
	goto aM
D:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	goto a
E:
	G = bP
	goto F
G:
	bW = int32(1) << (uint(bV) % 32)
	goto H
l:
	if uint32(av) < 2 {
		goto a
	}
	if av&1 != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
aO:
	di = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b8 = 1
	b9 = di - b8
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b9
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	dk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dk != 0 {
		goto aP
	}
	H = 0
aQ:
	if base.B2i32(uint32(H) < 5)|base.B2i32(uint32(int32(uint32(H)>>2)) < uint32(b9)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dl = Fn1135(m, g, int32(uint32(H)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
I:
	df = *(*int32)(unsafe.Add(a, uint32(bT+bX)))
	if df == aq {
		av = ar
		aw = bU
		goto l
	}
	goto J
L:
	dg = *(*int32)(unsafe.Add(a, uint32(bX+au<<2)))
	if dg == aq {
		av = at
		aw = b3
		goto l
	}
	goto M
aN:
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = b7
	dh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dh + b7
	goto aO
aP:
	H = b8 << (uint(32-dj) % 32)
	goto aQ
O:
	ce = 1
	dr = base.I32_div_u_s(cd|2, int32(3))
	az = ce << (uint(0-base.I32_clz(dr-ce)) % 32)
	goto P
}
func Fn3862(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, c, x, aV, o, T, p, g, aW, aX, aY, aZ, U, V, a0, W int32
	var X, y, h, a1, a2, z, a3, a4, a5, Y, Z, a6, A, a7, a8, a9 int32
	var aa, r, ba, ab, B, ac, C, ad, D, ae, bb, af, ag, ah, ai, d int32
	var bc, i, bd, be, bf, bg, bh, bi, bj, aj, bk, bl, bm, bn, bo, E int32
	var bp, bq, ak, al, am, an, ao, e, f, ap, j, F, aq, ar, as, at int32
	var au, av, aw, ax, G, H, ay, az, aA, aB, q, br, aC, s, aD, aE int32
	var I, aF, J, aG, K, aH, aI, aJ, aK, aL, L, aM, N, aN, O, P int32
	var aO, bs, aP, Q, t, bt, aQ, bu, bv, bw, aR, l, u, bx, R, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, n, v, bI, S, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, aS, bW, bX, w int32
	var aT, k, bY int64
	_, _, _, _, _, _, _ = aW, aX, aY, ba, bk, bp, bX
	aU = m.G0
	c = aU - 16
	m.G0 = c
	x = 2
	if 1073741824 < uint32(l1) {
		w = x
		goto d
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = base.I64_extend_i32_u(l1) * 12
	if base.I32_wrap_i64(int64(uint64(aT)>>32)) != 0 {
		w = x
		goto d
	}
	T = base.I32_wrap_i64(aT)
	m.StepsLeft = b - 1
	p = Fn1061(m, T)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		w = x
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = 48
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	aY = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g)+48)), base.Ui32(T)))
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	U = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(aZ) < uint32(U) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	a0 = *(*int32)(unsafe.Add(a, uint32(V)+968))
	if a0 != 0 {
		goto b
	}
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	X = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if X == -1 {
		goto i
	}
	y = X
j:
	if uint32(W) < uint32(y) {
		goto b
	}
	h = V + 832
	a1 = 5
	a2 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(a2+172)))
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+112))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+968))
	if a4 != 0 {
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+2349)) = uint16(Y)
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2348)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(h)+2351)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(h)+2340)) = base.I64_extend_i32_u(W) | base.I64_extend_i32_u(y)<<32
	if a5 == Z {
		goto k
	}
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2316)) = uint8(bm)
	bn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if bn != 99 {
		goto b
	}
l:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+3196)), uint32(a1))
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(bo)+68))
	bp = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(E)+1260)), base.Ui32(int32(2))))
	bq = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(E)+1276)), uint32(bq))
	m.StepsLeft = b - 1
	Fn7353(m, E)
	a = m.M
	b = m.StepsLeft
b:
	ak = 32 - aV
	al = int32(1) << (uint(ak) % 32)
	if o != 0 {
		goto m
	}
	am = 0
n:
	if l1 == 0 {
		goto e
	}
	an = l1 & 7
	ao = p + l1<<2
	if uint32(l1) < 8 {
		goto o
	}
	e = ao
	f = p
	ap = l1 & 2147483640
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(f+4))) = j
	F = 8
	*(*int64)(unsafe.Add(a, uint32(e+F))) = k
	*(*int32)(unsafe.Add(a, uint32(f+F))) = j
	aq = 16
	*(*int64)(unsafe.Add(a, uint32(e+aq))) = k
	*(*int32)(unsafe.Add(a, uint32(f+12))) = j
	ar = 24
	*(*int64)(unsafe.Add(a, uint32(e+ar))) = k
	*(*int32)(unsafe.Add(a, uint32(f+aq))) = j
	as = 32
	*(*int64)(unsafe.Add(a, uint32(e+as))) = k
	*(*int32)(unsafe.Add(a, uint32(f+20))) = j
	*(*int64)(unsafe.Add(a, uint32(e+40))) = k
	*(*int32)(unsafe.Add(a, uint32(f+ar))) = j
	*(*int64)(unsafe.Add(a, uint32(e+48))) = k
	*(*int32)(unsafe.Add(a, uint32(f+28))) = j
	*(*int64)(unsafe.Add(a, uint32(e+56))) = k
	at = f + as
	au = e - -64
	av = ap - F
	if av != 0 {
		e = au
		f = at
		ap = av
		goto p
	}
	if an == 0 {
		goto e
	}
	aw = au
	ax = at
q:
	G = aw
	H = ax
	ay = an
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
	az = ay - 1
	if az != 0 {
		G = G + 8
		H = H + 4
		ay = az
		goto r
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	if uint32(l1) < 2 {
		goto s
	}
	aA = base.I32_clz(l1 - 1)
t:
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(aA) | bY&-256 + 256
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o + am<<2
	if o != 0 {
		goto u
	}
v:
	w = 1
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return w
i:
	y = U
	goto j
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(a6)+68))
	if A != z {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+968))
	if a8&-2 == 2 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+112))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(a9)+3668)) = uint8(aa)
	r = *(*int32)(unsafe.Add(a, uint32(A)+112))
	ba = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(r)+4020)), base.Ui32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+944))
	if ab == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)+940))
	ac = ab << 2
	C = ac - 4
	ad = 28
	if C&ad != ad {
		goto w
	}
	ai = B
x:
	if uint32(C) < 28 {
		goto g
	}
	d = ai
y:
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
	aj = d + 32
	if aj != B+ac {
		d = aj
		goto y
	}
g:
	bk = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r)+4020)), base.Ui32(int32(1))))
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if bl == 99 {
		goto l
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
w:
	D = B
	ae = 0 - (int32(uint32(C)>>2)+1)&7
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(bb)+2316)) = uint8(af)
	ag = D + 4
	ah = ae + af
	if ah != 0 {
		D = ag
		ae = ah
		goto z
	}
	ai = ag
	goto x
m:
	am = al
	goto n
o:
	aw = ao
	ax = p
	goto q
s:
	aA = 32
	goto t
u:
	aB = al
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = c + 8
	br = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(aC) < 2 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	aE = 32 - aD
	I = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aF = aC & -2
	J = int32(uint32(aF) >> (uint(aD) % 32))
	aG = 2
	K = I + J<<(uint(aG)%32)
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(aH) < uint32(aG) {
		goto B
	}
	aJ = -1
	aK = J
	aL = K
	L = 1
	aM = aH
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM | N
	aN = *(*int32)(unsafe.Add(a, uint32(s)+16))
	O = (aK + L) & int32(int64(aJ<<(uint(aE)%32))^int64(aJ))
	P = aN + O<<2
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(N) < uint32(aO) {
		aK = O
		aL = P
		L = L + N
		aM = aO
		goto C
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	aP = P
	Q = aN + int32(1)<<(uint(32-bs)%32)<<2 + O<<3
D:
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aF
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if uint32(bw) < 2 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	l = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if l == 0 {
		goto c
	}
	u = l & -1048576
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if bx != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+32))
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)+8))))
	if by == 0 {
		goto c
	}
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(bz)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto c
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if bA == 1 {
		goto E
	}
F:
	bF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, bF, l, bH)
	a = m.M
	b = m.StepsLeft
c:
	n = *(*int32)(unsafe.Add(a, uint32(aR)))
	if n == 0 {
		goto a
	}
	v = n & -1048576
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if bI != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)+8))))
	if bJ == 0 {
		goto a
	}
	bK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(bK)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if bL == 1 {
		goto G
	}
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, bQ, n, bS)
	a = m.M
	b = m.StepsLeft
a:
	bT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bU + 8
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bV + 4
	aS = aB - 1
	if aS != 0 {
		aB = aS
		goto A
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	bX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bW)+48)), base.Ui32(int32(12)<<(uint(ak)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto v
B:
	if I != 0 {
		goto H
	}
	aI = 0
I:
	aP = K
	Q = I + aI<<2 + J<<3
	goto D
H:
	aI = int32(1) << (uint(aE) % 32)
	goto I
E:
	bB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+68))
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD+172)))
	if bC != bE {
		goto c
	}
	goto F
G:
	bM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+68))
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO+172)))
	if bN != bP {
		goto a
	}
	goto h
	goto h
}
func Fn3971(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, e, j, c, R, S, T, U, V, p, W, X, Y, Z int32
	var q, aa, r, ab, s, t, u, ac, v, ad, ae, f, af, ag, ah, w int32
	var ai, aj, ak, al, x, am, y, an, z, A, B, k, l, g, ao, ap int32
	var aq, ar, as, at, C, au, D, av, E, F, G, aw, ax, ay, az, H int32
	var aA, I, aB, J, K, h, aC, aD, aE, aF, L, aG, aH, aI, aJ, N int32
	var aK, O, aL, P, Q, aM, i, aN int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto h
	}
i:
	Q = 0
	aM = m.G0
	i = aM - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	m.StepsLeft = b - 1
	aN = Fn10873(m, 8584077, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = aN
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(R) <= uint32(j) {
		goto j
	}
	if o == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(ap) < uint32(j) {
		goto k
	}
	if c != 4 {
		goto l
	}
m:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = az
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H != 4 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = aA << 2
	if I != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 4 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l
	K = 4
	if c == K {
		goto q
	}
	h = c
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aC == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aF) <= uint32(aE) {
		goto b
	}
	if c != 4 {
		goto s
	}
t:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aJ
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N != 4 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	O = aK << 2
	if O != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 4 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
b:
	m.StepsLeft = b
	return
a:
	goto i
j:
	if o == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(j) <= uint32(T) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e != 4 {
		goto x
	}
y:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	X = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = Z
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q != 4 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	r = aa << 2
	if r != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 4 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = V
	t = 4
	if e == t {
		goto C
	}
	u = e
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = u
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ac == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(af) <= uint32(ae) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 4 {
		goto E
	}
F:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = al
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x != 4 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = am << 2
	if y != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 4 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ah
	A = 4
	if f == A {
		goto J
	}
	B = f
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	m.StepsLeft = b
	return
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 4
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	goto e
A:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	base.MemoryCopy(m, int32(4), ab, r)
	goto B
C:
	u = t
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto f
H:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, int32(4), an, y)
	goto I
J:
	B = A
	goto K
k:
	if c != 4 {
		goto L
	}
M:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = at
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C != 4 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	au = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	D = au << 2
	if D != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 4 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l
	F = 4
	if c == F {
		goto Q
	}
	G = c
R:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = G
	m.StepsLeft = b
	return
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	goto g
O:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	base.MemoryCopy(m, int32(4), av, D)
	goto P
Q:
	G = F
	goto R
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto c
o:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, int32(4), aB, I)
	goto p
q:
	h = K
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 4
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	goto d
v:
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	base.MemoryCopy(m, int32(4), aL, O)
	goto w
}
func Fn4257(m *base.Module, l0 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var i, h, j, k, ab, aj, n, ak, al, am, ac, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, d, e, f, ax, ay int32
	var az, aA, aB, aC, b, c, aD, aE, aF, ad, ae, af, ag, aG, aH, aI int32
	var ah, aJ, ai, l int32
	i = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	switch h - 33 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 7, 8, 12, 14, 58, 60, 90, 91, 92:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	case 11:
		goto p
	case 13:
		goto q
	case 25:
		goto r
	case 26:
		goto s
	case 27:
		goto t
	case 28:
		goto u
	case 29:
		goto v
	case 30:
		goto w
	case 31:
		goto x
	case 59:
		goto y
	case 61:
		goto z
	case 63:
		goto A
	case 93:
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b = aB
	c = aC
a:
	if b < c {
		goto C
	}
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
	l = h
c:
	m.G0 = i
	m.StepsLeft = g
	return l
d:
	m.G0 = i
	m.StepsLeft = g
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai - 1
	goto d
g:
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aJ)
	ai = ah
	goto f
e:
	m.G0 = i
	m.StepsLeft = g
	return 8
b:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+d))))
	if f != ay {
		b = d
		c = e
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if az != 0 {
		goto d
	}
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 30
	ah = d
	goto g
B:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aa <= Z {
		b = Z
		c = aa
		goto a
	}
	d = Z
	e = aa
	f = 126
	goto b
A:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Y <= X {
		b = X
		c = Y
		goto a
	}
	d = X
	e = Y
	f = 96
	goto b
z:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if W <= V {
		b = V
		c = W
		goto a
	}
	d = V
	e = W
	f = 94
	goto b
x:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if U <= T {
		b = T
		c = U
		goto a
	}
	d = T
	e = U
	f = 64
	goto b
w:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if S <= R {
		b = R
		c = S
		goto a
	}
	d = R
	e = S
	f = 63
	goto b
v:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Q <= P {
		b = P
		c = Q
		goto a
	}
	d = P
	e = Q
	f = 62
	goto b
u:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if O <= N {
		b = N
		c = O
		goto a
	}
	d = N
	e = O
	f = 61
	goto b
t:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if L <= K {
		b = K
		c = L
		goto a
	}
	d = K
	e = L
	f = 60
	goto b
s:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if J <= I {
		b = I
		c = J
		goto a
	}
	d = I
	e = J
	f = 59
	goto b
r:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if H <= G {
		b = G
		c = H
		goto a
	}
	d = G
	e = H
	f = 58
	goto b
q:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if F <= E {
		b = E
		c = F
		goto a
	}
	d = E
	e = F
	f = 46
	goto b
p:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if D <= C {
		b = C
		c = D
		goto a
	}
	d = C
	e = D
	f = 44
	goto b
o:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if B <= A {
		b = A
		c = B
		goto a
	}
	d = A
	e = B
	f = 43
	goto b
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if z <= y {
		b = y
		c = z
		goto a
	}
	d = y
	e = z
	f = 42
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if x <= w {
		b = w
		c = x
		goto a
	}
	d = w
	e = x
	f = 37
	goto b
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if v <= u {
		b = u
		c = v
		goto a
	}
	d = u
	e = v
	f = 36
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if t <= s {
		b = s
		c = t
		goto a
	}
	d = s
	e = t
	f = 35
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r <= q {
		b = q
		c = r
		goto a
	}
	d = q
	e = r
	f = 33
	goto b
l:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p <= o {
		b = o
		c = p
		goto a
	}
	d = o
	e = p
	f = 38
	goto b
m:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if as != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 31
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aw
	ai = av
	goto f
y:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j < k {
		goto D
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ap != 0 {
		goto d
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	ah = j
	goto g
E:
	m.StepsLeft = g - 1
	ar = Fn4231(m, l0, 0)
	a = m.M
	g = m.StepsLeft
	m.G0 = i
	m.StepsLeft = g
	return ar
D:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ab+j))))
	if aj != 98 {
		goto E
	}
	n = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	if !(n < k) {
		ao = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ao)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k + 1
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(i) < uint32(ak)) {
		an = int32(*(*uint8)(unsafe.Add(a, uint32(n+ab))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = an
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j + 2
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if al != 0 {
		l = 8
		goto c
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(ac)
	goto e
C:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(i) < uint32(aD)) {
		aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+b))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aH
		l = h
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if aE != 0 {
		l = h
		goto c
	}
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(ad)
	ae = -1
	if 65535 < uint32(h) {
		goto F
	}
	af = ae
G:
	if h == 2097152 {
		goto H
	}
	ag = af
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + ag
	l = h
	goto c
F:
	af = -2
	goto G
H:
	ag = ae
	goto I
}
func Fn4303(m *base.Module, l0 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var i, h, j, k, ab, aj, n, ak, al, am, ac, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, d, e, f, ax, ay int32
	var az, aA, aB, aC, b, c, aD, aE, aF, ad, ae, af, ag, aG, aH, aI int32
	var ah, aJ, ai, l int32
	i = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	switch h - 33 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 7, 8, 12, 14, 58, 60, 90, 91, 92:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	case 11:
		goto p
	case 13:
		goto q
	case 25:
		goto r
	case 26:
		goto s
	case 27:
		goto t
	case 28:
		goto u
	case 29:
		goto v
	case 30:
		goto w
	case 31:
		goto x
	case 59:
		goto y
	case 61:
		goto z
	case 63:
		goto A
	case 93:
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b = aB
	c = aC
a:
	if b < c {
		goto C
	}
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
	l = h
c:
	m.G0 = i
	m.StepsLeft = g
	return l
d:
	m.G0 = i
	m.StepsLeft = g
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai - 1
	goto d
g:
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aJ)
	ai = ah
	goto f
e:
	m.G0 = i
	m.StepsLeft = g
	return 8
b:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+d))))
	if f != ay {
		b = d
		c = e
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if az != 0 {
		goto d
	}
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 30
	ah = d
	goto g
B:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aa <= Z {
		b = Z
		c = aa
		goto a
	}
	d = Z
	e = aa
	f = 126
	goto b
A:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Y <= X {
		b = X
		c = Y
		goto a
	}
	d = X
	e = Y
	f = 96
	goto b
z:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if W <= V {
		b = V
		c = W
		goto a
	}
	d = V
	e = W
	f = 94
	goto b
x:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if U <= T {
		b = T
		c = U
		goto a
	}
	d = T
	e = U
	f = 64
	goto b
w:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if S <= R {
		b = R
		c = S
		goto a
	}
	d = R
	e = S
	f = 63
	goto b
v:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Q <= P {
		b = P
		c = Q
		goto a
	}
	d = P
	e = Q
	f = 62
	goto b
u:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if O <= N {
		b = N
		c = O
		goto a
	}
	d = N
	e = O
	f = 61
	goto b
t:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if L <= K {
		b = K
		c = L
		goto a
	}
	d = K
	e = L
	f = 60
	goto b
s:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if J <= I {
		b = I
		c = J
		goto a
	}
	d = I
	e = J
	f = 59
	goto b
r:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if H <= G {
		b = G
		c = H
		goto a
	}
	d = G
	e = H
	f = 58
	goto b
q:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if F <= E {
		b = E
		c = F
		goto a
	}
	d = E
	e = F
	f = 46
	goto b
p:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if D <= C {
		b = C
		c = D
		goto a
	}
	d = C
	e = D
	f = 44
	goto b
o:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if B <= A {
		b = A
		c = B
		goto a
	}
	d = A
	e = B
	f = 43
	goto b
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if z <= y {
		b = y
		c = z
		goto a
	}
	d = y
	e = z
	f = 42
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if x <= w {
		b = w
		c = x
		goto a
	}
	d = w
	e = x
	f = 37
	goto b
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if v <= u {
		b = u
		c = v
		goto a
	}
	d = u
	e = v
	f = 36
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if t <= s {
		b = s
		c = t
		goto a
	}
	d = s
	e = t
	f = 35
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r <= q {
		b = q
		c = r
		goto a
	}
	d = q
	e = r
	f = 33
	goto b
l:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p <= o {
		b = o
		c = p
		goto a
	}
	d = o
	e = p
	f = 38
	goto b
m:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if as != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 31
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aw
	ai = av
	goto f
y:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j < k {
		goto D
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ap != 0 {
		goto d
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	ah = j
	goto g
E:
	m.StepsLeft = g - 1
	ar = Fn4283(m, l0, 0)
	a = m.M
	g = m.StepsLeft
	m.G0 = i
	m.StepsLeft = g
	return ar
D:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ab+j))))
	if aj != 98 {
		goto E
	}
	n = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	if !(n < k) {
		ao = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ao)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k + 1
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(i) < uint32(ak)) {
		an = int32(*(*uint8)(unsafe.Add(a, uint32(n+ab))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = an
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j + 2
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if al != 0 {
		l = 8
		goto c
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(ac)
	goto e
C:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(i) < uint32(aD)) {
		aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+b))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aH
		l = h
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if aE != 0 {
		l = h
		goto c
	}
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(ad)
	ae = -1
	if 65535 < uint32(h) {
		goto F
	}
	af = ae
G:
	if h == 2097152 {
		goto H
	}
	ag = af
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + ag
	l = h
	goto c
F:
	af = -2
	goto G
H:
	ag = ae
	goto I
}
func Fn4949(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, J, k, K, e, L, N, O, i, P, Q, R, l, n, S int32
	var T, U, o, V, W, p, X, q, r, s, Y, j, Z, aa, ab, t int32
	var f, g, ac, u, ad, h, v, ae, af, w, ag, x, ah, ai int32
	var y, z, aj, A, B, ak, C, D, al, E, F, am, an, G, ao, ap int64
	var H, aq, ar, I, as int64
	c = m.G0
	b = c + -64
	m.G0 = b
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if J&64 != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		if k&2 != 0 {
			e = l2 + 16
		} else {
			K = int32(*(*uint16)(unsafe.Add(a, uint32(k&-4+18))))
			e = l2 + K<<3 + 24
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		y = *(*int64)(unsafe.Add(a, uint32(e)))
		if 18446743571198377984 <= uint64(y) {
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8443497
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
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
			} else {
				z = *(*int64)(unsafe.Add(a, uint32(b)+24))
				aj = *(*int64)(unsafe.Add(a, uint32(b)+48))
				if z == aj {
				} else {
					*(*int64)(unsafe.Add(a, uint32(e))) = z
				}
			}
			O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			i = O + 1
		} else {
			i = 1
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
		A = *(*int64)(unsafe.Add(a, uint32(e)+8))
		if 18446743571198377984 <= uint64(A) {
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8443497
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
			P = 1
			*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(P)
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
			m.StepsLeft = d - 1
			Fn3522(m, c+-40, c+-16, c+-52)
			a = m.M
			d = m.StepsLeft
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
			if Q == 0 {
			} else {
				B = *(*int64)(unsafe.Add(a, uint32(b)+24))
				ak = *(*int64)(unsafe.Add(a, uint32(b)+48))
				if B == ak {
				} else {
					*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
				}
			}
			R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			l = R
		} else {
			l = i
		}
		n = l + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
		C = *(*int64)(unsafe.Add(a, uint32(e)+16))
		if 18446743571198377984 <= uint64(C) {
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8443497
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
			S = 1
			*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(S)
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
			m.StepsLeft = d - 1
			Fn3522(m, c+-40, c+-16, c+-52)
			a = m.M
			d = m.StepsLeft
			T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
			if T == 0 {
			} else {
				D = *(*int64)(unsafe.Add(a, uint32(b)+24))
				al = *(*int64)(unsafe.Add(a, uint32(b)+48))
				if D == al {
				} else {
					*(*int64)(unsafe.Add(a, uint32(e)+16)) = D
				}
			}
			U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			o = U
		} else {
			o = n
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o + 1
		E = *(*int64)(unsafe.Add(a, uint32(e)+24))
		if uint64(E) < 18446743571198377984 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8443497
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
			V = 1
			*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(V)
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
			m.StepsLeft = d - 1
			Fn3522(m, c+-40, c+-16, c+-52)
			a = m.M
			d = m.StepsLeft
			W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
			if W == 0 {
			} else {
				F = *(*int64)(unsafe.Add(a, uint32(b)+24))
				am = *(*int64)(unsafe.Add(a, uint32(b)+48))
				if F == am {
				} else {
					*(*int64)(unsafe.Add(a, uint32(e)+24)) = F
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	} else {
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if p&2 != 0 {
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		q = int32(uint32(X) >> 7)
		r = p & -4
		s = 16
		Y = *(*int32)(unsafe.Add(a, uint32(r+s)))
		j = int32(uint32(Y) >> (uint(s) % 32))
		Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		switch Z {
		case 0, 7:
			aa = *(*int32)(unsafe.Add(a, uint32(r+32)))
			ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+42)))
			if ab&17472 != 0 {
				t = 0
			} else {
				t = j
			}
			f = t
		default:
			f = 0
		}
		if uint32(j) < uint32(q) {
			g = q
		} else {
			g = j
		}
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8402738
		an = *(*int64)(unsafe.Add(a, uint32(l2)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
		ac = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ac)
		u = l2 + 16
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
		m.StepsLeft = d - 1
		Fn3522(m, c+-40, c+-16, c+-52)
		a = m.M
		d = m.StepsLeft
		ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
		if ad == 0 {
		} else {
			G = *(*int64)(unsafe.Add(a, uint32(b)+24))
			ao = *(*int64)(unsafe.Add(a, uint32(b)+48))
			if G == ao {
			} else {
				*(*int64)(unsafe.Add(a, uint32(u))) = G
			}
		}
		if uint32(f) < uint32(g) {
			h = f<<3 + l2 + 24
			v = g - f
			for {
				d--
				if d < 0 {
					d = base.StepsOut(m, d)
				}
				*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
				*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8403320
				ap = *(*int64)(unsafe.Add(a, uint32(h)))
				*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
				ae = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ae)
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
				m.StepsLeft = d - 1
				Fn3522(m, c+-40, c+-16, c+-52)
				a = m.M
				d = m.StepsLeft
				af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
				if af == 0 {
				} else {
					H = *(*int64)(unsafe.Add(a, uint32(b)+24))
					aq = *(*int64)(unsafe.Add(a, uint32(b)+48))
					if H == aq {
					} else {
						*(*int64)(unsafe.Add(a, uint32(h))) = H
					}
				}
				w = v - 1
				if w != 0 {
					h = h + 8
					v = w
					continue
				}
				break
				break
			}
		} else {
		}
		ag = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		if ag&3 != 1 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8424589
			x = u + g<<3
			ar = *(*int64)(unsafe.Add(a, uint32(x+8)))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
			ah = 1
			*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ah)
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
			m.StepsLeft = d - 1
			Fn3522(m, c+-40, c+-16, c+-52)
			a = m.M
			d = m.StepsLeft
			ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
			if ai == 0 {
			} else {
				I = *(*int64)(unsafe.Add(a, uint32(b)+24))
				as = *(*int64)(unsafe.Add(a, uint32(b)+48))
				if I == as {
				} else {
					*(*int64)(unsafe.Add(a, uint32(x+8))) = I
				}
			}
		}
	}
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn5101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aP, b, j, aQ, aR, T, U, aS, aT, w, x, aU, aV, y, aW, aX int32
	var z, A, e, V, f, d, W, aY, k, X, B, Y, Z, C, aa, ab int32
	var D, g, E, aZ, a0, F, l, ac, a1, n, ad, o, ae, p, G, af int32
	var a2, a3, H, a4, a5, ag, ah, ai, aj, I, ak, al, a6, a7, q, r int32
	var a8, a9, ba, bb, am, bc, J, an, ao, ap, h, bd, be, K, bf, bg int32
	var bh, bi, L, bj, bk, aq, ar, bl, bm, bn, as, at, au, bo, bp, bq int32
	var s, br, bs, av, bt, bu, N, aw, bv, ax, bw, ay, bx, O, i, by int32
	var bz, bA, P, bB, bC, bD, bE, Q, bF, bG, az, aA, bH, bI, bJ, aB int32
	var aC, aD, bK, bL, bM, bN, bO, bP, bQ, aE, aF, aG, t, bR, bS, bT int32
	var bU, aH, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, aI, b3, R, aJ, aK, aL, b4, u, b5, v int64
	var b6, b7, b8, S, aM, aN, aO, b9 int64
	aP = m.G0
	b = aP - 192
	m.G0 = b
	j = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = *(*int32)(unsafe.Add(a, uint32(aR+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 180
	if T == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	bX = *(*int64)(unsafe.Add(a, uint32(aS+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+176)) = uint32(bX)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b + 180
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 152
	w = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aT
	x = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[21])))
	y = b + 160
	m.StepsLeft = c - 1
	aW = Fn5083(m, l1, b+188, aV+44, y)
	a = m.M
	c = m.StepsLeft
	if aW == x {
		t = x
		goto c
	}
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+164)))
	if bY<<32 == -523986010112 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	N = Fn1191(m, l1, bt, bu, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	if N != 0 {
		goto l
	}
	aE = x
	aF = aw
	aG = j
m:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	t = aE
c:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	aH = t
n:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	m.G0 = b + 192
	m.StepsLeft = c
	return aH
o:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
j:
	U = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 469, U, 1)
	a = m.M
	c = m.StepsLeft
	aH = U
	goto n
k:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 52
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1 | 1
	A = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 500001 <= uint32(e) {
		goto q
	}
	f = e + 2
	if 7 <= uint32(e) {
		goto r
	}
	ag = A
	ah = z
s:
	ai = 3
	aj = ag + ah<<(uint(ai)%32)
	I = aj
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(I))) = -523986010112
	ak = I + 8
	if uint32(ak) < uint32(aj+f<<(uint(ai)%32)) {
		I = ak
		goto t
	}
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6 + f
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7 + 16
	if e != 0 {
		goto u
	}
v:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	J = 16
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+176)))
	aI = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b2 | aI
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bc
	an = b + 24
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	ap = 8
	h = b + 32
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	b3 = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(bd-J))) = b3
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int64)(unsafe.Add(a, uint32(ao-ap)))
	*(*int64)(unsafe.Add(a, uint32(be-ap))) = R
	if R&-4294967296 != aI {
		goto d
	}
	K = base.I32_wrap_i64(R)
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+6)))
	if bi&2 == 0 {
		goto d
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(an)))
	if aJ&-4294967296 != -498216206336 {
		goto a
	}
	L = base.I32_wrap_i64(aJ)
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	aq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if base.B2i32(aq != 25515568)&base.B2i32(aq != 25515592) != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(L+16)))
	if aK&96 != 0 {
		goto a
	}
	ar = base.I32_wrap_i64(aK)
	if ar&128|base.B2i32(ar&7 == 6) != 0 {
		goto a
	}
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(L+32))))
	if aL == 0 {
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(aL))+8)))
	if bl&14 == 0 {
		goto d
	}
a:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	bn = *(*int32)(unsafe.Add(a, uint32(K+56)))
	as = *(*int32)(unsafe.Add(a, uint32(bn)+840))
	if as != 0 {
		goto w
	}
	at = K
x:
	*(*int64)(unsafe.Add(a, uint32(bm-8))) = base.I64_extend_i32_u(at) | -498216206336
d:
	m.StepsLeft = c - 1
	au = Fn5155(m, l1, h, 0, 0)
	a = m.M
	c = m.StepsLeft
	if au != 0 {
		goto y
	}
z:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	s = au
f:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8637672
	br = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == av {
		t = s
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, av)
	a = m.M
	c = m.StepsLeft
	t = s
	goto c
q:
	V = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 118, V, 1)
	a = m.M
	c = m.StepsLeft
	s = V
	goto f
r:
	d = b - -64
	W = d + 24
	if f == 1 {
		goto A
	}
B:
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = 1
	if f == X {
		goto C
	}
	C = f + k
	if base.B2i32(uint32(C) < uint32(f))|base.B2i32(134217727 < uint32(C)) != 0 {
		D = 0
		goto g
	}
	aa = 1
	ab = 3
	D = int32(uint32(aa<<(uint(0-base.I32_clz(C<<(uint(ab)%32)-aa))%32)) >> (uint(ab) % 32))
g:
	g = D
h:
	if g == 0 {
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a0 != W {
		goto E
	}
	F = g
F:
	m.StepsLeft = c - 1
	l = Fn163(m, d, F)
	a = m.M
	c = m.StepsLeft
	if l != 0 {
		goto G
	}
H:
	H = base.B2i32(l != 0)
i:
	if H == 0 {
		goto I
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ag = a5
	ah = a4
	goto s
E:
	m.StepsLeft = c - 1
	o = Fn163(m, d, g)
	a = m.M
	c = m.StepsLeft
	if o != 0 {
		goto J
	}
K:
	H = base.B2i32(o != 0)
	goto i
A:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aY == W {
		F = 16
		goto F
	}
	goto B
C:
	if k == 0 {
		D = X
		goto g
	}
	if 134217727 < uint32(k) {
		g = 0
		goto h
	}
	B = 1
	Y = k << (uint(B) % 32)
	Z = Y << 3
	g = base.B2i32(7 < uint32(B<<(uint(0-base.I32_clz(Z-B))%32)-Z)) | Y
	goto h
D:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E&1 != 0 {
		goto L
	}
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+74)) = uint8(aZ)
M:
	H = 0
	goto i
L:
	m.StepsLeft = c - 1
	Fn6732(m, E&-2)
	a = m.M
	c = m.StepsLeft
	goto M
G:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = 0
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ad = n + ac
	if !(uint32(ad) < uint32(ac+a1<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
		goto H
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(n+l))) = bZ
	n = n + 8
	goto N
J:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = 0
	G = ae
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = p + ae
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(af) < uint32(G+a2<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, G)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
		goto K
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(p+o))) = b0
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = p + 8
	G = a3
	goto O
I:
	s = 0
	goto f
u:
	q = al
	r = 0
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(a8) <= uint32(r) {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if uint32(a9) <= uint32(r) {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(l3)))
	b1 = *(*int64)(unsafe.Add(a, uint32(bb+q)))
	*(*int64)(unsafe.Add(a, uint32(ba+q))) = b1
	am = r + 1
	if e != am {
		q = q + 8
		r = am
		goto P
	}
	goto v
w:
	at = as
	goto x
y:
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	b4 = *(*int64)(unsafe.Add(a, uint32(bo-16)))
	*(*int64)(unsafe.Add(a, uint32(ao-J))) = b4
	goto z
l:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 52
	u = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25358608
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 80
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+176)))
	v = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5 | v
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	ay = 8
	b6 = *(*int64)(unsafe.Add(a, uint32(bw-ay)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(N) | v
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	O = 16
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bx
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+188)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7 | v
	i = b + 32
	by = *(*int32)(unsafe.Add(a, uint32(l3)))
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	b8 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(bz-O))) = b8
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int64)(unsafe.Add(a, uint32(b+24)))
	*(*int64)(unsafe.Add(a, uint32(bA-ay))) = S
	if S&-4294967296 != v {
		goto e
	}
	P = base.I32_wrap_i64(S)
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+6)))
	if bE&2 == 0 {
		goto e
	}
	aM = *(*int64)(unsafe.Add(a, uint32(y)))
	if aM&-4294967296 != -498216206336 {
		goto b
	}
	Q = base.I32_wrap_i64(aM)
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	az = *(*int32)(unsafe.Add(a, uint32(bG)))
	if base.B2i32(az != 25515568)&base.B2i32(az != 25515592) != 0 {
		goto b
	}
	aN = *(*int64)(unsafe.Add(a, uint32(Q+16)))
	if aN&96 != 0 {
		goto b
	}
	aA = base.I32_wrap_i64(aN)
	if aA&128|base.B2i32(aA&7 == 6) != 0 {
		goto b
	}
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(Q+32))))
	if aO == 0 {
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(aO))+8)))
	if bH&14 == 0 {
		goto e
	}
b:
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	bJ = *(*int32)(unsafe.Add(a, uint32(P+56)))
	aB = *(*int32)(unsafe.Add(a, uint32(bJ)+840))
	if aB != 0 {
		goto Q
	}
	aC = P
R:
	*(*int64)(unsafe.Add(a, uint32(bI-8))) = base.I64_extend_i32_u(aC) | -498216206336
e:
	m.StepsLeft = c - 1
	aD = Fn5155(m, l1, i, 0, ax)
	a = m.M
	c = m.StepsLeft
	if aD != 0 {
		goto S
	}
T:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = aD
	aF = bP
	aG = bQ
	goto m
Q:
	aC = aB
	goto R
S:
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	b9 = *(*int64)(unsafe.Add(a, uint32(bK-16)))
	*(*int64)(unsafe.Add(a, uint32(by-O))) = b9
	goto T
}
func Fn5181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ai, b, aj, ak, al, am, o, an, ao, p, ap, q, y, z, aq, A int32
	var ar, B, as, at, au, C, D, av, E, aw, F, ax, ay, az, G, H int32
	var aA, I, aB, J, aC, aD, aE, K, L, aF, N, aG, O, aH, aI, aJ int32
	var P, Q, aK, R, aL, S, aM, aN, aO, T, g, U, aP, i, aQ, f int32
	var aR, aS, j, h, aT, aU, r, aV, aW, V, aX, W, k, aY, aZ, a0 int32
	var a1, a2, a3, a4, l, X, Y, Z, aa, a5, a6, ab, a7, a8, a9, ac int32
	var ad, ba, bb, ae, bc, bd, be, bf, s, t, u, bg, bh, d int32
	var e, v, bi, af, ag, w, ah, bj, bk, bl, n, x int64
	ai = m.G0
	b = ai - 48
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l1)))
	v = e & -4294967296
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[21])))
	am = *(*int32)(unsafe.Add(a, uint32(al)+1004))
	if aj != am {
		goto e
	}
	if v != -498216206336 {
		goto j
	}
	o = base.I32_wrap_i64(e)
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	p = *(*int32)(unsafe.Add(a, uint32(ao)))
	if p == 25358736 {
		goto k
	}
	if base.B2i32(p != 25454128)&base.B2i32(p != 25454104) != 0 {
		n = e
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(o+16)))
	if base.I32_wrap_i64(ag)&1 != 0 {
		n = e
		goto b
	}
	w = int64(uint64(ag)>>5)&134217727 | -541165879296
f:
	*(*int64)(unsafe.Add(a, uint32(l3))) = w
	d = 1
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return d
l:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 52
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	if x&-4294967296 == -498216206336 {
		goto m
	}
	if x&-17179869184 == -532575944704 {
		goto n
	}
	m.StepsLeft = c - 1
	a4 = Fn6871(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	l = a4
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	X = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	if l == 0 {
		goto p
	}
	Z = b + 24
	aa = b + 12
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a6
	ab = b + 44
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	if ac == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if ad == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	ba = m.T0[ad].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aa, Z, ab, l3)
	a = m.M
	c = m.StepsLeft
	ae = ba
q:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = ae
	t = bf
	u = be
h:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	d = s
	goto a
e:
	if base.B2i32(v == -498216206336)|base.B2i32(e&-17179869184 == -532575944704) != 0 {
		n = e
		goto b
	}
	if 18446743528248705024 <= uint64(e) {
		goto r
	}
	y = 0
s:
	switch y - 1 {
	case 0, 2, 4, 6, 8:
		goto t
	default:
	case 3, 5, 9, 10, 11:
		goto l
	case 7:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aq = *(*int32)(unsafe.Add(a, uint32(z)+72))
	A = *(*int32)(unsafe.Add(a, uint32(aq+56)))
	ar = *(*int32)(unsafe.Add(a, uint32(A)+72))
	if ar != 0 {
		goto y
	}
	B = z + 72
	m.StepsLeft = c - 1
	as = Fn6632(m, l0, B, 9, 1)
	a = m.M
	c = m.StepsLeft
	if as == 0 {
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	au = *(*int32)(unsafe.Add(a, uint32(at+56)))
	C = au
A:
	g = C + 76
c:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if U != 0 {
		goto B
	}
	d = 0
	goto a
j:
	if v != -489626271744 {
		goto e
	}
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e))+4)))
	w = bi | -541165879296
	goto f
k:
	ap = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = *(*int32)(unsafe.Add(a, uint32(ap-4)))
	if q < 0 {
		goto C
	}
	af = base.I64_extend_i32_u(q) | -541165879296
D:
	w = af
	goto f
C:
	af = base.I64_reinterpret_f64(base.F64_convert_i32_u(q))
	goto D
B:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = 0
	aQ = m.G0
	f = aQ - 16
	m.G0 = f
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(i)
	m.StepsLeft = c - 1
	aR = Fn6859(m, l0, U, aP, f+12, f)
	a = m.M
	c = m.StepsLeft
	if aR == i {
		k = i
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aS == 0 {
		goto E
	}
	ah = *(*int64)(unsafe.Add(a, uint32(f)))
	j = base.I32_wrap_i64(ah)
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch base.I32_wrap_i64(int64(uint64(ah)>>32))&255 - 3 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	if j&24 != 0 {
		k = i
		goto d
	}
	r = int32(uint32(j) >> 8)
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	V = int32(uint32(aW)>>6) & 31
	if uint32(r) < uint32(V) {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	W = aX + (r-V)<<3
I:
	bk = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bk
i:
	k = 1
d:
	m.G0 = f + 16
	if k != 0 {
		goto J
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	n = bl
	goto b
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aK = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	R = *(*int32)(unsafe.Add(a, uint32(aK+56)))
	aL = *(*int32)(unsafe.Add(a, uint32(R)+320))
	if aL != 0 {
		goto K
	}
	S = Q + 72
	m.StepsLeft = c - 1
	aM = Fn6632(m, l0, S, 40, 1)
	a = m.M
	c = m.StepsLeft
	if aM == 0 {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+56)))
	T = aO
M:
	g = T + 324
	goto c
x:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aF = *(*int32)(unsafe.Add(a, uint32(L)+72))
	N = *(*int32)(unsafe.Add(a, uint32(aF+56)))
	aG = *(*int32)(unsafe.Add(a, uint32(N)+368))
	if aG != 0 {
		goto N
	}
	O = L + 72
	m.StepsLeft = c - 1
	aH = Fn6632(m, l0, O, 46, 1)
	a = m.M
	c = m.StepsLeft
	if aH == 0 {
		goto O
	}
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+56)))
	P = aJ
P:
	g = P + 372
	goto c
w:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aA = *(*int32)(unsafe.Add(a, uint32(H)+72))
	I = *(*int32)(unsafe.Add(a, uint32(aA+56)))
	aB = *(*int32)(unsafe.Add(a, uint32(I)+80))
	if aB != 0 {
		goto Q
	}
	J = H + 72
	m.StepsLeft = c - 1
	aC = Fn6632(m, l0, J, 10, 1)
	a = m.M
	c = m.StepsLeft
	if aC == 0 {
		goto R
	}
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+56)))
	K = aE
S:
	g = K + 84
	goto c
u:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	av = *(*int32)(unsafe.Add(a, uint32(D)+72))
	E = *(*int32)(unsafe.Add(a, uint32(av+56)))
	aw = *(*int32)(unsafe.Add(a, uint32(E)+40))
	if aw != 0 {
		goto T
	}
	F = D + 72
	m.StepsLeft = c - 1
	ax = Fn6632(m, l0, F, 5, 1)
	a = m.M
	c = m.StepsLeft
	if ax == 0 {
		goto U
	}
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+56)))
	G = az
V:
	g = G + 44
	goto c
r:
	y = base.I32_wrap_i64(int64(uint64(e)>>32)) & 15
	goto s
y:
	C = A
	goto A
z:
	d = 0
	goto a
T:
	G = E
	goto V
U:
	d = 0
	goto a
Q:
	K = I
	goto S
R:
	d = 0
	goto a
N:
	P = N
	goto P
O:
	d = 0
	goto a
K:
	T = R
	goto M
L:
	d = 0
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(l3))) = -523986010112
	goto i
G:
	m.StepsLeft = c - 1
	aU = Fn6155(m, h, j, l3)
	a = m.M
	c = m.StepsLeft
	k = aU
	goto d
F:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bj = *(*int64)(unsafe.Add(a, uint32(aT+j<<3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bj
	goto i
H:
	W = h + r<<3 + 16
	goto I
J:
	d = 1
	goto a
m:
	l = base.I32_wrap_i64(x)
	goto o
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 48
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a0
	m.StepsLeft = c - 1
	Fn6735(m, l0, l1, 1, b+44)
	a = m.M
	c = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	s = 0
	t = a3
	u = l0 + 12
	goto h
p:
	s = 0
	t = Y
	u = X
	goto h
g:
	m.StepsLeft = c - 1
	bb = Fn6978(m, l0, aa, Z, ab, l3)
	a = m.M
	c = m.StepsLeft
	ae = bb
	goto q
}
func Fn5548(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aN, b, U, aO, aP, V, g, y, W, X, Y, l, Z, aa, z int32
	var ab, aQ, aR, aS, ac, ad, A, B, C, ae, af, aT, D, h, E, ag int32
	var n, ah, ai, F, aj, aU, aV, ak, e, o, f, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, al, a5, a6, am, an, a7, ao, p, a8, a9, q, ap int32
	var ba, bb, aq, d, ar, as, at, r, au, av, G, aw, bc, bd, ax, ay int32
	var az, H, I, J, aA, aB, be, K, i, L, aC, s, aD, aE, N, aF int32
	var bf, bg, aG, O, P, j int32
	var aH, bh, aI, bi, bj, Q, R, bk, bl, t, u, aJ, bm, v, aK, bn int64
	var aL, bo, bp, S, T, bq, br, w, x, aM, bs int64
	_ = a8
	k = 0
	aN = m.G0
	b = aN - 16
	m.G0 = b
	U = -2
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	V = (aO ^ base.I32_rotl(aP*-1640531527, int32(5))) * -480352335
	if uint32(V) <= 1 {
		goto k
	}
	g = V & U
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if y == 0 {
		O = k
		P = k
		goto c
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	W = base.I32_wrap_i64(aH) & 255
	X = int32(uint32(g) >> (uint(W) % 32))
	Y = 2
	l = y + X<<(uint(Y)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	Z = 32 - W
	aa = l + int32(1)<<(uint(Z)%32)<<(uint(Y)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z == 0 {
		goto m
	}
	if z&-2 != g {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	if aQ != base.I32_wrap_i64(aI) {
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+28)))
	if aR != base.I32_wrap_i64(int64(uint64(aI)>>32))&255 {
		goto d
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+8))
	v = bi
h:
	e = base.I32_wrap_i64(int64(uint64(v) >> 32))
	o = base.I32_wrap_i64(v)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if f == 0 {
		goto a
	}
	if o == 0 {
		O = e
		P = k
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aW) < 2 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aY)
	if aX == 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+36))
	m.StepsLeft = c - 1
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, f, o, 8487296)
	a = m.M
	c = m.StepsLeft
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(a3)
	if a2 != 0 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a4&1 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	am = 1
	an = a6 - am
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = an
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if ao != 0 {
		goto q
	}
	p = 0
r:
	if base.B2i32(uint32(p) < 5)|base.B2i32(uint32(int32(uint32(p)>>2)) < uint32(an)) == 0 {
		goto s
	}
	q = ao
t:
	ap = -2
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = (ba ^ base.I32_rotl(bb*-1640531527, int32(5))) * -480352335
	if uint32(aq) <= 1 {
		goto u
	}
	d = aq & ap
v:
	if q == 0 {
		goto w
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	ar = base.I32_wrap_i64(aK) & 255
	as = int32(uint32(d) >> (uint(ar) % 32))
	at = 2
	r = q + as<<(uint(at)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	au = 32 - ar
	av = r + int32(1)<<(uint(au)%32)<<(uint(at)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G == 0 {
		goto x
	}
	if G&-2 != d {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	bc = *(*int32)(unsafe.Add(a, uint32(aw)))
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	if bc != base.I32_wrap_i64(aL) {
		goto e
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+28)))
	if bd != base.I32_wrap_i64(int64(uint64(aL)>>32))&255 {
		goto e
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	j = d
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	m.G0 = b + 16
	m.StepsLeft = c
	return
k:
	g = U
	goto l
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	j = g
	goto b
m:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	v = bh
	goto h
d:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aS)
	ac = -1
	bj = *(*int64)(unsafe.Add(a, uint32(b)))
	ad = l
	A = y
	B = z
	C = 1
	ae = X
	af = k
	Q = aH
	R = bj
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if af != 0 {
		D = b
		h = A
		t = Q
		u = R
		E = 1
		goto i
	}
	if B == 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = B | 1
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	D = b + 8
	h = aT
	t = bl
	u = R
	E = 0
i:
	ag = (C + ae) & int32(int64(ac<<(uint(Z)%32))^int64(ac))
	n = h + ag<<2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if h != 0 {
		goto A
	}
	ah = 0
B:
	ai = n + ah<<2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if F != 0 {
		goto C
	}
	ak = D
D:
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	bm = *(*int64)(unsafe.Add(a, uint32(ak)))
	v = bm
	goto h
z:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	D = b
	h = A
	t = Q
	u = bk
	E = 1
	goto i
A:
	ah = int32(1) << (uint(32-base.I32_wrap_i64(t)&255) % 32)
	goto B
f:
	ad = n
	A = h
	B = F
	C = C + 1
	ae = ag
	af = E
	Q = t
	R = u
	goto y
C:
	if F&-2 != g {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	if aU != base.I32_wrap_i64(aJ) {
		goto f
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+28)))
	if aV != base.I32_wrap_i64(int64(uint64(aJ)>>32))&255 {
		goto f
	}
	ak = b + 8
	goto D
a:
	O = e
	P = o
	goto c
n:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aZ)
	goto a
o:
	al = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = a5 + al
	goto p
q:
	p = am << (uint(32-a7) % 32)
	goto r
s:
	m.StepsLeft = c - 1
	a8 = Fn2285(m, l1+16, int32(uint32(p)>>1), 0)
	a = m.M
	c = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = a9
	goto t
u:
	d = ap
	goto v
w:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	j = d
	goto b
x:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	j = d
	goto b
e:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ax)
	ay = -1
	bp = *(*int64)(unsafe.Add(a, uint32(b)))
	az = r
	H = q
	I = G
	J = 1
	aA = as
	aB = ax
	S = aK
	T = bp
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aB != 0 {
		K = b
		i = H
		w = S
		x = T
		L = 1
		goto j
	}
	if I == 1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = I | 1
	br = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	K = b + 8
	i = be
	w = br
	x = T
	L = 0
j:
	aC = (J + aA) & int32(int64(ay<<(uint(au)%32))^int64(ay))
	s = i + aC<<2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if i != 0 {
		goto G
	}
	aD = 0
H:
	aE = s + aD<<2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N != 0 {
		goto I
	}
	aG = K
J:
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	bs = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	j = d
	goto b
F:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	K = b
	i = H
	w = S
	x = bq
	L = 1
	goto j
G:
	aD = int32(1) << (uint(32-base.I32_wrap_i64(w)&255) % 32)
	goto H
g:
	az = s
	H = i
	I = N
	J = J + 1
	aA = aC
	aB = L
	S = w
	T = x
	goto E
I:
	if N&-2 != d {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	bf = *(*int32)(unsafe.Add(a, uint32(aF)))
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	if bf != base.I32_wrap_i64(aM) {
		goto g
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+28)))
	if bg != base.I32_wrap_i64(int64(uint64(aM)>>32))&255 {
		goto g
	}
	aG = b + 8
	goto J
}
func Fn5597(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var du, c, dv, aZ, f, a0, dw, dx, a1, a2, dy, V, a3, a4, dz, a5 int32
	var W, a6, a7, n, a8, dA, H, a9, ba, dB, bb, dC, bc, dD, bd, I int32
	var be, dE, bf, bg, bh, bi, bj, bk, o, bl, u, bm, bn, X, Y, bo int32
	var Z, bp, bq, br, aa, bs, bt, ab, bu, bv, ac, ad, bw, ae, bx, d int32
	var e, af, by, bz, v, dF, dG, g, dH, w, bA, ag, bB, J, bC, bD int32
	var bE, bF, ah, bG, bH, bI, dI, bJ, bK, bL, bM, bN, ai, aj, ak, bO int32
	var dJ, bP, bQ, bR, al, am, bS, dK, dL, bT, bU, dM, dN, K, dO, p int32
	var q, bV, dP, bW, L, bX, dQ, an, bY, dR, bZ, b0, b1, dS, ao, b2 int32
	var dT, b3, b4, dU, dV, dW, dX, dY, ap, b5, b6, x, dZ, d0, h, d1 int32
	var y, b7, aq, b8, N, b9, ca, cb, cc, ar, cd, ce, cf, d2, cg, ch int32
	var ci, cj, ck, as, at, au, cl, d3, cm, cn, co, av, aw, cp, d4, d5 int32
	var cq, cr, d6, d7, O, d8, r, s, cs, d9, ct, P, cu, ea, ax, cv int32
	var eb, cw, cx, cy, ec, ay, cz, ed, cA, cB, ee, ef, eg, eh, ei, cC int32
	var z, ej, ek, i, el, A, cD, az, cE, Q, cF, cG, cH, cI, aA, cJ int32
	var cK, cL, em, cM, cN, cO, cP, cQ, aB, aC, aD, cR, en, cS, cT, cU int32
	var aE, aF, cV, eo, ep, cW, cX, eq, er, R, es, et, k, aG, cY, B int32
	var eu, ev, aH, aI, ew, ex, aJ, C, ey, ez, t, eA, l, aK, cZ, D int32
	var eB, eC, aL, aM, eD, eE, aN, E, eF, eG, c0, F, eH, eI, j, eJ int32
	var G, c1, aO, c2, S, c3, c4, c5, c6, aP, c7, c8, c9, eK, da, db int32
	var dc, dd, de, aQ, aR, aS, df, eL, dg, dh, di, aT, aU, dj, eM, eN int32
	var dk, dl, eO, eP, T, eQ, eR, eS, eT, aV, aW, dm, dn, do, eU, U int32
	var eV, dp, dq, eW, aX, eX, eY, eZ int32
	var e0, dr, ds, dt, e1, aY int64
	_, _, _, _, _ = dO, d8, es, eQ, eZ
	du = m.G0
	c = du - 16
	m.G0 = c
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if dv != 1 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e0 = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = e0 + 256
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	a1 = 32 - dx
	a2 = int32(1) << (uint(a1) % 32)
	dy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if dy != 0 {
		goto r
	}
	V = 0
s:
	if uint32(a0+dw) < uint32(int32(uint32(V*3)>>2)) {
		goto d
	}
	a3 = 2
	if uint32(a0) < uint32(int32(uint32(V)>>(uint(a3)%32))) {
		goto t
	}
	a4 = a2
u:
	m.StepsLeft = b - 1
	dz = Fn1728(m, f, a4, 0)
	a = m.M
	b = m.StepsLeft
	if dz != 2 {
		goto d
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a5
	dr = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dr + 256
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if W == a5 {
		goto d
	}
	a6 = 32 - base.I32_wrap_i64(dr)&255
	a7 = int32(1) << (uint(a6) % 32)
	if 2 <= uint32(a6) {
		goto v
	}
	I = W
	be = a7
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = dE & -2
	bf = be - 1
	if bf != 0 {
		I = I + 4
		be = bf
		goto w
	}
x:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bg == 0 {
		goto d
	}
	ds = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bh = base.I32_wrap_i64(ds) & 255
	bi = 32 - bh
	bj = bi
	bk = bh
	o = bg
	bl = int32(1) << (uint(bi) % 32)
	u = 0
	dt = ds
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = 2
	bn = u << (uint(bm) % 32)
	X = o + bn
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	bo = 0
	if base.B2i32(uint32(bm) <= uint32(Y))&base.B2i32(Y&1 == bo) == bo {
		goto z
	}
	Z = int32(uint32(Y) >> (uint(bk) % 32))
	bp = o + Z<<2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bq&1 != 0 {
		goto A
	}
	ac = Z
	ad = bp
	bw = bq
B:
	if ac == u {
		goto a
	}
	ae = 2
	bx = o + bl<<(uint(ae)%32)
	d = bx + bn
	e = bx + ac<<(uint(ae)%32)
	if uint32(ae) <= uint32(bw) {
		goto C
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if ap == b5 {
		goto D
	}
	b6 = ap & -1048576
	x = *(*int32)(unsafe.Add(a, uint32(b6)))
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+273)))
	if dZ != 1 {
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(x)+156))
	if d == d0 {
		goto E
	}
	h = x + 128
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if d1 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b7 = -2
	aq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b8 = aq * -480352335
	if uint32(b8) <= 1 {
		goto F
	}
	N = b8 & b7
G:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ca = int32(uint32(N) >> (uint(b9) % 32))
	cb = ca << 2
	cc = y + cb
	ar = *(*int32)(unsafe.Add(a, uint32(cc)))
	if ar == 0 {
		goto b
	}
	cd = 32 - b9
	if y != 0 {
		goto H
	}
	ce = 0
I:
	cf = y + ce<<2
	if N == ar&-2 {
		goto J
	}
K:
	cg = -1
	ch = int32(int64(cg<<(uint(cd)%32)) ^ int64(cg))
	ci = ch & (ca + 1)
	cj = y + ci<<2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ck == 0 {
		goto b
	}
	as = 2
	at = ck
	au = ci
	cl = cj
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == at&-2 {
		goto M
	}
N:
	cm = (as + au) & ch
	cn = y + cm<<2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if co != 0 {
		as = as + 1
		at = co
		au = cm
		cl = cn
		goto L
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	r = *(*int32)(unsafe.Add(a, uint32(b6)))
	if r == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	s = r + 128
	cs = c + 12
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if d9 != 1 {
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	P = *(*int32)(unsafe.Add(a, uint32(r)+256))
	cu = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if cu != 0 {
		goto O
	}
P:
	cy = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if cy != 0 {
		goto Q
	}
R:
	ee = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if ee != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if uint32(eh) < uint32(ei) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, r, 20)
	a = m.M
	b = m.StepsLeft
e:
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if cC == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(cC&-1048576)))
	if z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if ej != 1 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(z)+156))
	if d == ek {
		goto U
	}
	i = z + 128
	el = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if el == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cD = -2
	az = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cE = az * -480352335
	if uint32(cE) <= 1 {
		goto V
	}
	Q = cE & cD
W:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	cG = int32(uint32(Q) >> (uint(cF) % 32))
	cH = cG << 2
	cI = A + cH
	aA = *(*int32)(unsafe.Add(a, uint32(cI)))
	if aA == 0 {
		goto a
	}
	cJ = 32 - cF
	if A != 0 {
		goto X
	}
	cK = 0
Y:
	cL = A + cK<<2
	if Q == aA&-2 {
		goto Z
	}
aa:
	cM = -1
	cN = int32(int64(cM<<(uint(cJ)%32)) ^ int64(cM))
	cO = cN & (cG + 1)
	cP = A + cO<<2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cQ == 0 {
		goto a
	}
	aB = 2
	aC = cQ
	aD = cO
	cR = cP
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == aC&-2 {
		goto ac
	}
ad:
	cS = (aB + aD) & cN
	cT = A + cS<<2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cU != 0 {
		aB = aB + 1
		aC = cU
		aD = cS
		cR = cT
		goto ab
	}
a:
	eR = *(*int32)(unsafe.Add(a, uint32(X)))
	eS = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(X))) = eS
	*(*int32)(unsafe.Add(a, uint32(ad))) = eR | 1
	e1 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aV = eT
	aW = u
	aY = e1
ae:
	if aV == 0 {
		goto d
	}
	dm = base.I32_wrap_i64(aY) & 255
	dn = 32 - dm
	do = int32(1) << (uint(dn) % 32)
	if uint32(aW) < uint32(do) {
		bj = dn
		bk = dm
		o = aV
		bl = do
		u = aW
		dt = aY
		goto y
	}
d:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if eU != 1 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(U)+20))
	dp = eV << 2
	if 12 <= uint32(dp) {
		goto af
	}
	aX = 4
ag:
	eX = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if eX == 0 {
		goto j
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if int32(uint32(aX)>>(uint(32-eY)%32)) != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	eZ = Fn1728(m, U, aX, 0)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = c + 16
	m.StepsLeft = b
	return
r:
	V = a2
	goto s
t:
	a4 = a3 << (uint(a1) % 32)
	goto u
v:
	n = W
	a8 = a7 & -4
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(n)))
	H = -2
	*(*int32)(unsafe.Add(a, uint32(n))) = dA & H
	a9 = 4
	ba = n + a9
	dB = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = dB & H
	bb = n + 8
	dC = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = dC & H
	bc = n + 12
	dD = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = dD & H
	bd = a8 - a9
	if bd != 0 {
		n = n + 16
		a8 = bd
		goto ah
	}
	goto x
z:
	aV = o
	aW = u + 1
	aY = dt
	goto ae
A:
	br = -1
	aa = 1
	bs = Z
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = 1
	ab = (aa + bs) & int32(int64(br<<(uint(bj)%32))^int64(br))
	bu = o + ab<<2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv&bt != 0 {
		aa = aa + bt
		bs = ab
		goto ai
	}
	ac = ab
	ad = bu
	bw = bv
	goto B
k:
	et = m.G0
	k = et - 16
	m.G0 = k
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	if aG != 0 {
		goto aj
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aJ = ex
ak:
	if aJ == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(aJ&-1048576)))
	if C == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(C)+273)))
	if ey != 1 {
		goto f
	}
	ez = *(*int32)(unsafe.Add(a, uint32(C)+156))
	if d == ez {
		goto al
	}
	m.StepsLeft = b - 1
	Fn1413(m, C+128, k+12)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = k + 16
	t = c + 8
	eA = m.G0
	l = eA - 16
	m.G0 = l
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	if aK != 0 {
		goto am
	}
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	aN = eE
an:
	if aN == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(aN&-1048576)))
	if E == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(E)+273)))
	if eF != 1 {
		goto g
	}
	eG = *(*int32)(unsafe.Add(a, uint32(E)+156))
	if e == eG {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn1413(m, E+128, l+12)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = l + 16
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c0 == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c0&-1048576)))
	if F == 0 {
		goto a
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(F)+273)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	if eH != 1 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(F)+156))
	if t == eI {
		goto ap
	}
	j = F + 128
	eJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if eJ == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c1 = -2
	aO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c2 = aO * -480352335
	if uint32(c2) <= 1 {
		goto aq
	}
	S = c2 & c1
ar:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	c4 = int32(uint32(S) >> (uint(c3) % 32))
	c5 = c4 << 2
	c6 = G + c5
	aP = *(*int32)(unsafe.Add(a, uint32(c6)))
	if aP == 0 {
		goto h
	}
	c7 = 32 - c3
	if G != 0 {
		goto as
	}
	c8 = 0
at:
	c9 = G + c8<<2
	if S == aP&-2 {
		goto au
	}
av:
	da = -1
	db = int32(int64(da<<(uint(c7)%32)) ^ int64(da))
	dc = db & (c4 + 1)
	dd = G + dc<<2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	if de == 0 {
		goto h
	}
	aQ = 2
	aR = de
	aS = dc
	df = dd
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == aR&-2 {
		goto ax
	}
ay:
	dg = (aQ + aS) & db
	dh = G + dg<<2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	if di != 0 {
		aQ = aQ + 1
		aR = di
		aS = dg
		df = dh
		goto aw
	}
h:
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto e
az:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto k
C:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	by = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if af == by {
		goto az
	}
	bz = af & -1048576
	v = *(*int32)(unsafe.Add(a, uint32(bz)))
	if v == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(v)+273)))
	if dF != 1 {
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(v)+156))
	if d == dG {
		goto aA
	}
	g = v + 128
	dH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dH == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bA = -2
	ag = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bB = ag * -480352335
	if uint32(bB) <= 1 {
		goto aB
	}
	J = bB & bA
aC:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bD = int32(uint32(J) >> (uint(bC) % 32))
	bE = bD << 2
	bF = w + bE
	ah = *(*int32)(unsafe.Add(a, uint32(bF)))
	if ah == 0 {
		goto c
	}
	bG = 32 - bC
	if w != 0 {
		goto aD
	}
	bH = 0
aE:
	bI = w + bH<<2
	if J == ah&-2 {
		goto aF
	}
aG:
	bJ = -1
	bK = int32(int64(bJ<<(uint(bG)%32)) ^ int64(bJ))
	bL = bK & (bD + 1)
	bM = w + bL<<2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bN == 0 {
		goto c
	}
	ai = 2
	aj = bN
	ak = bL
	bO = bM
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == aj&-2 {
		goto aI
	}
aJ:
	bP = (ai + ak) & bK
	bQ = w + bP<<2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR != 0 {
		ai = ai + 1
		aj = bR
		ak = bP
		bO = bQ
		goto aH
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	p = *(*int32)(unsafe.Add(a, uint32(bz)))
	if p == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 8
	q = p + 128
	bV = c + 12
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if dP != 1 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	L = *(*int32)(unsafe.Add(a, uint32(p)+256))
	bX = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bX != 0 {
		goto aK
	}
aL:
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if b1 != 0 {
		goto aM
	}
aN:
	dU = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if dU != 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 0
	dW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(dX) < uint32(dY) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, p, 20)
	a = m.M
	b = m.StepsLeft
i:
	goto k
aA:
	*(*int32)(unsafe.Add(a, uint32(v)+156)) = 0
	goto c
aB:
	J = bA
	goto aC
aD:
	bH = int32(1) << (uint(bG) % 32)
	goto aE
n:
	if uint32(al) < 2 {
		goto c
	}
	if al&1 != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
aR:
	dL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bT = 1
	bU = dL - bT
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bU
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	dN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dN != 0 {
		goto aS
	}
	K = 0
aT:
	if base.B2i32(uint32(K) < 5)|base.B2i32(uint32(int32(uint32(K)>>2)) < uint32(bU)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	dO = Fn1135(m, g, int32(uint32(K)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
aF:
	dI = *(*int32)(unsafe.Add(a, uint32(bE+bI)))
	if dI == ag {
		al = ah
		am = bF
		goto n
	}
	goto aG
aI:
	dJ = *(*int32)(unsafe.Add(a, uint32(bI+ak<<2)))
	if dJ == ag {
		al = aj
		am = bO
		goto n
	}
	goto aJ
aQ:
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = bS
	dK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dK + bS
	goto aR
aS:
	K = bT << (uint(32-dM) % 32)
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
	dQ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	an = dQ
	bY = bX << 2
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(bW-dR) <= 1048575 {
		goto i
	}
	bZ = 4
	b0 = bY - bZ
	if b0 != 0 {
		an = an + bZ
		bY = b0
		goto aV
	}
	goto aL
aM:
	dS = *(*int32)(unsafe.Add(a, uint32(L)+80))
	ao = dS
	b2 = b1 << 2
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(bW-dT) <= 1048575 {
		goto i
	}
	b3 = 4
	b4 = b2 - b3
	if b4 != 0 {
		ao = ao + b3
		b2 = b4
		goto aW
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	dV = Fn1535(m, q, p+156)
	a = m.M
	b = m.StepsLeft
	if dV == 0 {
		goto aU
	}
	goto aP
E:
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = 0
	goto b
F:
	N = b7
	goto G
H:
	ce = int32(1) << (uint(cd) % 32)
	goto I
o:
	if uint32(av) < 2 {
		goto b
	}
	if av&1 != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
aY:
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cq = 1
	cr = d5 - cq
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cr
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	d7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if d7 != 0 {
		goto aZ
	}
	O = 0
a0:
	if base.B2i32(uint32(O) < 5)|base.B2i32(uint32(int32(uint32(O)>>2)) < uint32(cr)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d8 = Fn1135(m, h, int32(uint32(O)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
J:
	d2 = *(*int32)(unsafe.Add(a, uint32(cb+cf)))
	if d2 == aq {
		av = ar
		aw = cc
		goto o
	}
	goto K
M:
	d3 = *(*int32)(unsafe.Add(a, uint32(cf+au<<2)))
	if d3 == aq {
		av = at
		aw = cl
		goto o
	}
	goto N
aX:
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cp
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d4 + cp
	goto aY
aZ:
	O = cq << (uint(32-d6) % 32)
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ea = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ax = ea
	cv = cu << 2
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(ct-eb) <= 1048575 {
		goto e
	}
	cw = 4
	cx = cv - cw
	if cx != 0 {
		ax = ax + cw
		cv = cx
		goto a2
	}
	goto P
Q:
	ec = *(*int32)(unsafe.Add(a, uint32(P)+80))
	ay = ec
	cz = cy << 2
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(ct-ed) <= 1048575 {
		goto e
	}
	cA = 4
	cB = cz - cA
	if cB != 0 {
		ay = ay + cA
		cz = cB
		goto a3
	}
	goto R
S:
	m.StepsLeft = b - 1
	ef = Fn1535(m, s, r+156)
	a = m.M
	b = m.StepsLeft
	if ef == 0 {
		goto a1
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = 0
	goto a
V:
	Q = cD
	goto W
X:
	cK = int32(1) << (uint(cJ) % 32)
	goto Y
p:
	if uint32(aE) < 2 {
		goto a
	}
	if aE&1 != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
a5:
	ep = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cW = 1
	cX = ep - cW
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cX
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	er = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if er != 0 {
		goto a6
	}
	R = 0
a7:
	if base.B2i32(uint32(R) < 5)|base.B2i32(uint32(int32(uint32(R)>>2)) < uint32(cX)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	es = Fn1135(m, i, int32(uint32(R)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
Z:
	em = *(*int32)(unsafe.Add(a, uint32(cH+cL)))
	if em == az {
		aE = aA
		aF = cI
		goto p
	}
	goto aa
ac:
	en = *(*int32)(unsafe.Add(a, uint32(cL+aD<<2)))
	if en == az {
		aE = aC
		aF = cR
		goto p
	}
	goto ad
a4:
	cV = 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV
	eo = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = eo + cV
	goto a5
a6:
	R = cW << (uint(32-eq) % 32)
	goto a7
aj:
	cY = aG & -1048576
	B = *(*int32)(unsafe.Add(a, uint32(cY)))
	if B == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(B)+273)))
	if eu != 1 {
		goto l
	}
	ev = *(*int32)(unsafe.Add(a, uint32(B)+156))
	if e == ev {
		goto a8
	}
	m.StepsLeft = b - 1
	Fn1413(m, B+128, k+4)
	a = m.M
	b = m.StepsLeft
l:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	aI = *(*int32)(unsafe.Add(a, uint32(cY)))
	if aI == 0 {
		aJ = aH
		goto ak
	}
	if aH != 0 {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	m.StepsLeft = b - 1
	Fn1422(m, aI, aI+128, k+8, 20)
	a = m.M
	b = m.StepsLeft
	goto f
a8:
	*(*int32)(unsafe.Add(a, uint32(B)+156)) = 0
	goto l
a9:
	ew = *(*int32)(unsafe.Add(a, uint32(aH&-1048576)))
	if ew != 0 {
		goto f
	}
	goto ba
al:
	*(*int32)(unsafe.Add(a, uint32(C)+156)) = 0
	goto f
am:
	cZ = aK & -1048576
	D = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if D == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(D)+273)))
	if eB != 1 {
		goto m
	}
	eC = *(*int32)(unsafe.Add(a, uint32(D)+156))
	if t == eC {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn1413(m, D+128, l+4)
	a = m.M
	b = m.StepsLeft
m:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	aM = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if aM == 0 {
		aN = aL
		goto an
	}
	if aL != 0 {
		goto bc
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e
	m.StepsLeft = b - 1
	Fn1422(m, aM, aM+128, l+8, 20)
	a = m.M
	b = m.StepsLeft
	goto g
bb:
	*(*int32)(unsafe.Add(a, uint32(D)+156)) = 0
	goto m
bc:
	eD = *(*int32)(unsafe.Add(a, uint32(aL&-1048576)))
	if eD != 0 {
		goto g
	}
	goto bd
ao:
	*(*int32)(unsafe.Add(a, uint32(E)+156)) = 0
	goto g
ap:
	*(*int32)(unsafe.Add(a, uint32(F)+156)) = 0
	goto a
aq:
	S = c1
	goto ar
as:
	c8 = int32(1) << (uint(c7) % 32)
	goto at
q:
	if uint32(aT) < 2 {
		goto h
	}
	if aT&1 != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
bf:
	eN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dk = 1
	dl = eN - dk
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dl
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	eP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eP != 0 {
		goto bg
	}
	T = 0
bh:
	if base.B2i32(uint32(T) < 5)|base.B2i32(uint32(int32(uint32(T)>>2)) < uint32(dl)) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	eQ = Fn1135(m, j, int32(uint32(T)>>1))
	a = m.M
	b = m.StepsLeft
	goto h
au:
	eK = *(*int32)(unsafe.Add(a, uint32(c5+c9)))
	if eK == aO {
		aT = aP
		aU = c6
		goto q
	}
	goto av
ax:
	eL = *(*int32)(unsafe.Add(a, uint32(c9+aS<<2)))
	if eL == aO {
		aT = aR
		aU = df
		goto q
	}
	goto ay
be:
	dj = 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dj
	eM = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = eM + dj
	goto bf
bg:
	T = dk << (uint(32-eO) % 32)
	goto bh
af:
	dq = 1
	eW = base.I32_div_u_s(dp|2, int32(3))
	aX = dq << (uint(0-base.I32_clz(eW-dq)) % 32)
	goto ag
}
func Fn5636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var at, b, au, k, I, av, aw, ax, ay, g, B, az, aA, aB, h, J int32
	var aC, K, aD, aE, aF, aG, aH, aI, d, C, aJ, L, aK, N, O, aL int32
	var aM, P, Q, aN, aO, n, i, aP, aQ, aR, aS, r, aT, aU, R, aV int32
	var aW, aX, aY, j, S, aZ, T, a0, a1, a2, a3, a4, a5, e, D, a6 int32
	var U, a7, V, W, a8, a9, X, Y, ba, bb, o, f, bc, bd, be, bf int32
	var t, bg, Z, bh, aa, p, s, ab, ac, v, bi, ad, ae, af, ag, bj int32
	var w, E, F, ah, x, ai, bk, aj, q, l, bl, bm, bn, bo, ak, y int32
	var bp, bq, al, z, br, bs, am, bt, bu, bv, an, ao, bw, bx, G, by int32
	var bz int32
	var u, ap, aq, ar, H, as, bA, A int64
	at = m.G0
	b = at - 80
	m.G0 = b
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	k = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if u&-4294967296 != -498216206336 {
		goto p
	}
	B = base.I32_wrap_i64(u)
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB != 25488168 {
		goto q
	}
	r = B
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 24
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	if r == R {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == 25488168 {
		goto s
	}
	j = r
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if aZ&48 != 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if a0 != 25437567 {
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+672))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a2 == a4 {
		goto w
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+9)))
	if a5 != 0 {
		o = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if e == 0 {
		o = e
		goto b
	}
	D = e & -1048576
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a6 != 0 {
		o = e
		goto b
	}
	U = D - -64
	a7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(e)>>6)&16380-256)))))
	V = int32(uint32(e) >> 3)
	if int32(uint32(a7)>>(uint(V)%32))&1 != 0 {
		o = e
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(D)+32))
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)+8))))
	if a8 != 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if a9 == 1 {
		o = e
		goto b
	}
	X = 1
	Y = V&131071 + X
	ba = 0
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(Y)>>3)&32764-256)))))
	if int32(uint32(bb)>>(uint(Y)%32))&X == ba {
		o = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	o = e
b:
	f = o
e:
	if f != 0 {
		goto y
	}
z:
	if f == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if be == 25488168 {
		t = f
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
h:
	by = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	m.G0 = b + 80
	m.StepsLeft = c
	return G
p:
	if 18446743528248705024 <= uint64(u) {
		goto A
	}
	I = 0
B:
	switch I {
	case 0, 2:
		g = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	m.StepsLeft = c - 1
	Fn11038(m, l0, 55, b+16, 1)
	a = m.M
	c = m.StepsLeft
	G = 0
	goto h
E:
	g = 8477382
	goto a
F:
	g = 8534366
	goto a
G:
	av = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	g = ay
	goto a
H:
	g = 8411591
	goto a
J:
	g = 8479425
	goto a
I:
	g = 8493787
	goto a
C:
	g = 8480040
	goto a
D:
	g = 8529440
	goto a
A:
	I = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto B
k:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	G = ao
	goto h
f:
	*(*int64)(unsafe.Add(a, uint32(l2))) = A
	ao = 1
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	A = -532575944704
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 56
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bh = *(*int32)(unsafe.Add(a, uint32(Z)+340))
	aa = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if aa == 0 {
		goto K
	}
	p = 0
	s = t
	ab = aa
	ac = Z
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ap = *(*int64)(unsafe.Add(a, uint32(s+72)))
	if ap&-4294967296 != -523986010112 {
		goto M
	}
	v = 0
N:
	if v != 25928760 {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ae == 0 {
		q = p
		l = s
		goto c
	}
	af = s + 16
	ag = *(*int32)(unsafe.Add(a, uint32(ac)+568))
	if ag == 0 {
		w = af
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ae)+296))
	if bj == ag {
		q = p
		l = s
		goto c
	}
	w = af
m:
	aq = *(*int64)(unsafe.Add(a, uint32(w)+48))
	E = base.I32_wrap_i64(aq)
	if aq&-4294967296 == -498216206336 {
		goto P
	}
	F = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	ar = *(*int64)(unsafe.Add(a, uint32(w)+40))
	if base.I32_wrap_i64(ar) != 0 {
		goto R
	}
	ah = p
S:
	if ar&-4294967296 == -532575944704 {
		goto T
	}
	x = ah
U:
	if F != 0 {
		goto V
	}
	q = x
	l = 0
c:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b + 44
	if l == 0 {
		an = ak
		goto l
	}
	H = -532575944704
	as = *(*int64)(unsafe.Add(a, uint32(l+56)))
	if as&-4294967296 != H {
		goto W
	}
	y = 0
X:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	if q&base.B2i32(y == 0) != 0 {
		goto Y
	}
	z = y
Z:
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if z == 0 {
		A = H
		goto f
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if br&8 != 0 {
		goto aa
	}
n:
	am = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	m.StepsLeft = c - 1
	bv = Fn6433(m, bu, l0, b+28)
	a = m.M
	c = m.StepsLeft
	if bv == am {
		ao = am
		goto k
	}
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	A = bA | -489626271744
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8428180
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8598540
	*(*int32)(unsafe.Add(a, uint32(b))) = 8511202
	m.StepsLeft = c - 1
	Fn11038(m, l0, 3, b, 1)
	a = m.M
	c = m.StepsLeft
	G = 0
	goto h
q:
	h = B
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if aC&48 != 0 {
		goto ac
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aD != 25437567 {
		goto ad
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+672))
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aF == aH {
		goto ae
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if aI != 0 {
		n = 0
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if d == 0 {
		n = d
		goto d
	}
	C = d & -1048576
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aJ != 0 {
		n = d
		goto d
	}
	L = C - -64
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L+int32(uint32(d)>>6)&16380-256)))))
	N = int32(uint32(d) >> 3)
	if int32(uint32(aK)>>(uint(N)%32))&1 != 0 {
		n = d
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(C)+32))
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+8))))
	if aL != 0 {
		goto af
	}
	aM = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if aM == 1 {
		n = d
		goto d
	}
	P = 1
	Q = N&131071 + P
	aN = 0
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L+int32(uint32(Q)>>3)&32764-256)))))
	if int32(uint32(aO)>>(uint(Q)%32))&P == aN {
		n = d
		goto d
	}
	m.StepsLeft = c - 1
	Fn3593(m, d)
	a = m.M
	c = m.StepsLeft
	n = d
d:
	i = n
g:
	if i != 0 {
		goto ag
	}
ah:
	if i == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR != 25488168 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = aS
	goto r
ac:
	i = h
	goto g
ad:
	i = h
	goto g
ae:
	i = h
	goto g
af:
	m.StepsLeft = c - 1
	Fn3537(m, d)
	a = m.M
	c = m.StepsLeft
	i = d
	goto g
ag:
	if h != i {
		h = i
		goto ab
	}
	goto ah
i:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	an = bf
	goto l
s:
	t = r
	goto j
u:
	f = j
	goto e
v:
	f = j
	goto e
w:
	f = j
	goto e
x:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	f = e
	goto e
y:
	if j != f {
		j = f
		goto t
	}
	goto z
K:
	q = 0
	l = t
	goto c
M:
	v = base.I32_wrap_i64(ap) & -2
	goto N
O:
	if v == 25928768 {
		q = p
		l = s
		goto c
	}
	m.StepsLeft = c - 1
	bi = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, aU, v)
	a = m.M
	c = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bi != 0 {
		q = p
		l = ad
		goto c
	}
	w = ad + 16
	goto m
P:
	F = E
	goto Q
R:
	ah = 1
	goto S
T:
	x = p
	goto U
V:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bk = *(*int32)(unsafe.Add(a, uint32(ai)+340))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if aj == 0 {
		q = x
		l = E
		goto c
	}
	p = x
	s = E
	ab = aj
	ac = ai
	goto L
W:
	y = base.I32_wrap_i64(as)
	goto X
Y:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[21])))
	al = *(*int32)(unsafe.Add(a, uint32(bq)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	z = al
	goto Z
aa:
	m.StepsLeft = c - 1
	Fn3402(m, l0, z)
	a = m.M
	c = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bs == 0 {
		A = H
		goto f
	}
	goto n
	goto n
}
func Fn5771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ah, b, ai, aj, i, q, D, r, ak, f, g, al, e, j, am, E int32
	var F, s, an, G, H, ao, I, J, t, ap, K, L, u, k, N, O int32
	var P, aq, h, ar, Q, d, v, w, R, S, x, T, U, l, V, n int32
	var W, X, Y, Z, as, y, aa, at, au, av, aw, ab, ac, ax, ay, az int32
	var z, A, aA, o, aB, aC, B, aD, aE, aF, aG int32
	var aH, aI, p, C, aJ, aK, ad, ae, af, ag int64
	ah = m.G0
	b = ah - 80
	m.G0 = b
	if 2 < uint32(l1) {
		goto j
	}
a:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8622528
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aH = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+36)))
	if aH<<32 != -541165879296 {
		goto k
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+76)) = uint32(aI)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + 12
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	i = b - -64
	p = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	C = p & -4294967296
	if C != -541165879296 {
		goto l
	}
	O = base.I32_wrap_i64(p)
	if O < 0 {
		goto e
	}
	P = 1
	h = O<<(uint(P)%32) | P
b:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 16 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	d = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if d&9 != 0 {
		goto n
	}
	w = Q
o:
	if d&18 != 0 {
		goto p
	}
	x = w
q:
	if d&36 != 0 {
		goto r
	}
	l = x
s:
	if d&256 == 0 {
		n = l
		goto f
	}
	if uint32(l1) <= 4 {
		goto a
	}
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+52)))
	if aJ<<32 != -532575944704 {
		n = l
		goto f
	}
	V = l | 64
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(V)
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
	n = V
f:
	if d&512 == 0 {
		goto g
	}
	if l1 == 3 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	ae = ad & -4294967296
	if ae == -523986010112 {
		goto t
	}
	if ae != -498216206336 {
		Y = n
		goto u
	}
	W = base.I32_wrap_i64(ad)
v:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	X = n | 128
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(X)
	Y = X
u:
	if uint32(l1) <= 4 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	ag = af & -4294967296
	if ag == -523986010112 {
		goto w
	}
	if ag != -498216206336 {
		goto g
	}
	Z = base.I32_wrap_i64(af)
x:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	as = Y | 256
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(as)
g:
	y = b + 76
	aa = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ab = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if ab != 0 {
		goto y
	}
z:
	m.StepsLeft = c - 1
	ax = Fn7000(m, l0, y, i, aa, b+12)
	a = m.M
	c = m.StepsLeft
	if ax != 0 {
		goto h
	}
	o = 0
c:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	B = o
i:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	m.G0 = b + 80
	m.StepsLeft = c
	return B
A:
	h = base.I32_wrap_i64(p) | 4
	goto b
e:
	m.StepsLeft = c - 1
	aq = Fn6727(m, l0, l2+24, i)
	a = m.M
	c = m.StepsLeft
	if aq != 0 {
		goto m
	}
	B = 0
	goto i
l:
	if C == -485331304448 {
		goto A
	}
	if C != -489626271744 {
		goto e
	}
	q = base.I32_wrap_i64(p)
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if D&8 == 0 {
		goto B
	}
	f = q
	g = D
C:
	if g&512 == 0 {
		h = f
		goto b
	}
	if g&2048 != 0 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g&64 != 0 {
		goto E
	}
	e = al
F:
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g&1024 != 0 {
		goto G
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	I = (ao + 208) & 255
	if uint32(j) < 2 {
		k = I
		goto d
	}
	J = I
	t = e + 2
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	K = J*10 + (ap+208)&255
	L = t + 2
	if uint32(L) < uint32(e+j<<1) {
		J = K
		t = L
		goto H
	}
	u = K
I:
	if u < 0 {
		h = f
		goto b
	}
	k = u
d:
	N = 1
	h = k<<(uint(N)%32) | N
	goto b
B:
	m.StepsLeft = c - 1
	r = Fn6706(m, l0, q)
	a = m.M
	c = m.StepsLeft
	if r != 0 {
		ak = *(*int32)(unsafe.Add(a, uint32(r)))
		f = r
		g = ak
		goto C
	}
	B = 0
	goto i
D:
	k = int32(uint32(g) >> 16)
	goto d
E:
	e = f + 8
	goto F
G:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	E = (am - 48) & 255
	if uint32(j) < 2 {
		k = E
		goto d
	}
	F = E
	s = e + 1
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	G = F*10 + (an-48)&255
	H = s + 1
	if uint32(H) < uint32(e+j) {
		F = G
		s = H
		goto J
	}
	u = G
	goto I
n:
	if d&1 != 0 {
		goto K
	}
	v = 4
L:
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(v)
	w = v
	goto o
K:
	v = 12
	goto L
p:
	if d&2 != 0 {
		goto M
	}
	R = 1
N:
	S = w | R
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(S)
	x = S
	goto q
M:
	R = 3
	goto N
r:
	if d&4 != 0 {
		goto O
	}
	T = 16
P:
	U = x | T
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(U)
	l = U
	goto s
O:
	T = 48
	goto P
t:
	W = 0
	goto v
w:
	Z = 0
	goto x
h:
	if uint32(l1) <= 5 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.B2i32(az == z)|base.B2i32(A == z) == z {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(A == 0)) | -515396075520
R:
	o = 1
	goto c
S:
	m.StepsLeft = c - 1
	ay = m.T0[ac].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, y, i, aa, b+12)
	a = m.M
	c = m.StepsLeft
	if ay != 0 {
		goto h
	}
	o = 0
	goto c
y:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if ac != 0 {
		goto S
	}
	goto z
Q:
	if A != 645 {
		m.StepsLeft = c - 1
		aA = Fn1070(m, b+12, l0, y, i)
		a = m.M
		c = m.StepsLeft
		o = aA
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075520
	goto R
}
func Fn6203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var K, bG, b, bH, bI, bJ, f, ae, h, bK, bL, af, bM, bN, bO, bP int32
	var l, ag, bQ, bR, ah, bS, bT, bU, bV, bW, bX, bY, bZ, b0, r, ai int32
	var aj, ak, L, b1, al, b2, o, b3, am, an, A, b4, b5, N, O, P int32
	var ao, s, Q, ap, aq, ar, as, R, at, p, au, B, t, C, b6, D int32
	var av, S, aw, ax, E, d, b7, b8, c, b9, ca, ay, T, cb, cc, cd int32
	var az, ce, cf, U, cg, aA, aB, aC, aD, ch, ci, V, cj, aE, aF, aG int32
	var aH, ck, cl, W, cm, aI, aJ, aK, X, cn, aL, aM, aN, aO, co, cp int32
	var F, cq, aP, aQ, aR, cr, aS, aT, aU, aV, cs, ct, Y, cu, aW, aX int32
	var aY, G, cv, aZ, a0, a1, cw, a2, a3, a4, a5, cx, cy, u, cz, a6 int32
	var a7, a8, cA, a9, ba, bb, cB, bc, bd, be, bf, cC, cD, i, bg, cE int32
	var cF, cG, cH, bh, bi, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, H int32
	var Z, cS, v, w, aa, bj, bk, bl, bm, ab, bn, I, cT, cU, cV, ac int32
	var g, bo, q, cW, cX, bp, cY, cZ, c0, c1, n, bq, c2, c3, br, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, x, bs, bt, bu, ad, dd, bv, de int32
	var bw, df, dg, dh, bx, by, di, dj, dk, dl, y, dm, dn, bz int32
	var bA, bB, k, J, bC, do, j, z, bD, bE, bF int64
	var dp float64
	K = 0
	bG = m.G0
	b = bG - 80
	m.G0 = b
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+4)))
	if bJ&16 == K {
		t = K
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if ae != 0 {
		o = ae
		goto d
	}
	h = 0
	bK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK-16))))
	if bL&8 != 0 {
		l = h
		goto b
	}
	bA = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if bA&-4294967296 == -515396075520 {
		l = h
		goto b
	}
	af = base.I32_wrap_i64(bA)
	if af == 0 {
		l = h
		goto b
	}
	bB = *(*int64)(unsafe.Add(a, uint32(af+40)))
	if base.B2i32(bB&8 == 0) == 0 {
		goto p
	}
	if bB&16 == 0 {
		l = h
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if bM != 0 {
		l = h
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if bN != 0 {
		l = h
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if bO != 0 {
		l = 1
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	l = base.B2i32(bP != 0)
b:
	ag = l
q:
	if ag != 0 {
		o = h
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ-16))))
	if bR&8 == 0 {
		o = h
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bS = *(*int32)(unsafe.Add(a, uint32(ah)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if bU != 25489056 {
		o = h
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if bV == 0 {
		o = h
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bW)+8))))
	bY = *(*int32)(unsafe.Add(a, uint32(f+32)))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	r = *(*int32)(unsafe.Add(a, uint32(b0)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto r
	}
	ai = 25494368
	if uint32(r) < uint32(ai) {
		goto s
	}
	aj = ai
t:
	if uint32(r) < 25494080 {
		goto u
	}
	ak = aj
v:
	L = base.I32_div_s(r-ak, int32(24))
	if base.B2i32(14 < uint32(L))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(L)%32))&1 == 0) != 0 {
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[30])))
	al = b1
x:
	b2 = base.I32_div_u_s(bX-bY, al)
	o = b2
d:
	if base.B2i32(uint32(o-l4) < uint32(l3))|base.B2i32(uint32(o) < uint32(l4)) != 0 {
		t = K
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	am = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am-12)))
	if uint32(l3) < uint32(an) {
		goto y
	}
	A = an
z:
	if A == 0 {
		goto A
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+40)))
	N = 0
	O = am
	P = b5 + l4<<1
B:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	k = *(*int64)(unsafe.Add(a, uint32(O)))
	J = k & -4294967296
	if 18446743536838639616 <= uint64(k) {
		goto C
	}
	if J == -541165879296 {
		goto D
	}
	ao = 0
	if 18446743528248705023 < uint64(k) {
		p = ao
		goto e
	}
	s = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	if base.B2i32(uint32(s) < 1023)|base.B2i32(1090 < uint32(s)) != 0 {
		p = ao
		goto e
	}
	Q = (s - 1023) & 65535
	ap = 52
	if 1076 <= uint32(s) {
		goto E
	}
	bC = int64(uint64(k) >> (uint(base.I64_extend_i32_u(ap-Q)) % 64))
F:
	aq = base.I32_wrap_i64(bC)
	ar = 1
	as = ar << (uint(Q) % 32)
	if uint32(s) < 1039 {
		goto G
	}
	R = aq
H:
	if k < 0 {
		goto I
	}
	at = R
J:
	p = at
e:
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(p)
	au = N + 1
	if A != au {
		N = au
		O = O + 8
		P = P + 2
		goto B
	}
	B = A
k:
	if l3 == B {
		bz = 1
		goto K
	}
	t = B
j:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	C = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b6
	if uint32(l3) <= uint32(t) {
		goto L
	}
	D = b + 16
	av = 1
	S = l0 + 48
	aw = b + 52
	ax = b + 32
	E = t << (uint(av) % 32)
	d = t
M:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	do = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = do | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b8
	if 0 <= d {
		goto N
	}
	c = b + 70
	if uint32(d) <= 999999 {
		goto O
	}
	if uint32(d) <= 99999999 {
		goto P
	}
	Y = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto Q
	}
	u = 1
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<(uint(u)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cz)
	a6 = d - Y*100000000
	a7 = 1000000
	a8 = base.I32_div_u_s(a6, a7)
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<(uint(u)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cA)
	a9 = a6 - a8*a7
	ba = 10000
	bb = base.I32_div_u_s(a9, ba)
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<(uint(u)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cB)
	bc = a9 - bb*ba
	bd = 65535
	be = 100
	bf = base.I32_div_u_s(bc&bd, be)
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<(uint(u)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cC)
	cD = int32(*(*uint16)(unsafe.Add(a, uint32((bc-bf*be)&bd<<(uint(u)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cD)
	i = b + 80
a:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	m.StepsLeft = e - 1
	bg = Fn6707(m, l0, c, i-c, b+56)
	a = m.M
	e = m.StepsLeft
	if bg == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
S:
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	bh = *(*int32)(unsafe.Add(a, uint32(cH)+20))
	if bh != 0 {
		goto T
	}
U:
	m.StepsLeft = e - 1
	cI = Fn6978(m, l0, l2, ax, aw, D)
	a = m.M
	e = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	if cI != 0 {
		goto l
	}
	y = 0
g:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	bz = y
K:
	m.G0 = b + 80
	m.StepsLeft = e
	return bz
p:
	ag = 1
	goto q
w:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
r:
	al = 1
	goto x
s:
	aj = 25494080
	goto t
u:
	ak = 25493792
	goto v
y:
	A = l3
	goto z
A:
	B = 0
	goto k
C:
	if base.B2i32(J == -532575944704)|base.B2i32(J == -523986010112) != 0 {
		p = 0
		goto e
	}
	if J != -515396075520 {
		B = N
		goto k
	}
	p = base.B2i32(base.I32_wrap_i64(k) != 0)
	goto e
D:
	p = base.I32_wrap_i64(k)
	goto e
E:
	bC = k << (uint(base.I64_extend_i32_u(Q-ap)) % 64)
	goto F
G:
	R = int32(int64(aq&(as-ar)) + int64(as))
	goto H
I:
	at = 0 - R
	goto J
L:
	y = 1
	goto g
m:
	y = 0
	goto g
R:
	di = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	goto m
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E + 1
	goto S
O:
	if uint32(d) <= 9999 {
		goto V
	}
	U = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto W
	}
	V = 1
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(U<<(uint(V)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cj)
	aE = d - U*10000
	aF = 65535
	aG = 100
	aH = base.I32_div_u_s(aE&aF, aG)
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<(uint(V)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(ck)
	cl = int32(*(*uint16)(unsafe.Add(a, uint32((aE-aH*aG)&aF<<(uint(V)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cl)
	i = b + 76
	goto a
V:
	if uint32(d) <= 99 {
		goto X
	}
	ay = d & 65535
	T = base.I32_div_u_s(ay, int32(100))
	if uint32(d) <= 999 {
		goto Y
	}
	az = 1
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(az)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ce)
	cf = int32(*(*uint16)(unsafe.Add(a, uint32((d-T*100)&65535<<(uint(az)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cf)
	i = b + 74
	goto a
X:
	if !(uint32(d) <= 9) {
		ca = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ca)
		i = b + 72
		goto a
	}
	b9 = d | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b9)
	i = b + 71
	goto a
Y:
	cb = T | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cb)
	cc = base.I32_rem_u_s(ay, int32(100))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(cc<<1)+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cd)
	i = b + 73
	goto a
W:
	cg = U | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cg)
	aA = base.I32_rem_u_s(d, int32(10000))
	aB = 100
	aC = base.I32_div_u_s(aA, aB)
	aD = 1
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<(uint(aD)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(ch)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32((aA-aC*aB)&65535<<(uint(aD)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(ci)
	i = b + 75
	goto a
P:
	W = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		F = 1
		cq = int32(*(*uint16)(unsafe.Add(a, uint32(W<<(uint(F)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cq)
		aP = d - W*1000000
		aQ = 10000
		aR = base.I32_div_u_s(aP, aQ)
		cr = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<(uint(F)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cr)
		aS = aP - aR*aQ
		aT = 65535
		aU = 100
		aV = base.I32_div_u_s(aS&aT, aU)
		cs = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<(uint(F)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cs)
		ct = int32(*(*uint16)(unsafe.Add(a, uint32((aS-aV*aU)&aT<<(uint(F)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(ct)
		i = b + 78
		goto a
	}
	cm = W + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cm)
	aI = base.I32_rem_u_s(d, int32(1000000))
	aJ = 10000
	aK = base.I32_div_u_s(aI, aJ)
	X = 1
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<(uint(X)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cn)
	aL = aI - aK*aJ
	aM = 65535
	aN = 100
	aO = base.I32_div_u_s(aL&aM, aN)
	co = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<(uint(X)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(co)
	cp = int32(*(*uint16)(unsafe.Add(a, uint32((aL-aO*aN)&aM<<(uint(X)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cp)
	i = b + 77
	goto a
Q:
	cu = Y | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cu)
	aW = base.I32_rem_u_s(d, int32(100000000))
	aX = 1000000
	aY = base.I32_div_u_s(aW, aX)
	G = 1
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<(uint(G)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cv)
	aZ = aW - aY*aX
	a0 = 10000
	a1 = base.I32_div_u_s(aZ, a0)
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<(uint(G)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cw)
	a2 = aZ - a1*a0
	a3 = 65535
	a4 = 100
	a5 = base.I32_div_u_s(a2&a3, a4)
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<(uint(G)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cx)
	cy = int32(*(*uint16)(unsafe.Add(a, uint32((a2-a5*a4)&a3<<(uint(G)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(cy)
	i = b + 79
	goto a
l:
	H = b + 24
	Z = 0
	cS = m.G0
	v = cS - 16
	m.G0 = v
	j = *(*int64)(unsafe.Add(a, uint32(D)))
	z = j & -4294967296
	if 18446743536838639616 <= uint64(j) {
		goto Z
	}
	if z == -541165879296 {
		goto aa
	}
	if 18446743528248705023 < uint64(j) {
		I = Z
		goto h
	}
	w = base.I32_wrap_i64(int64(uint64(j)>>52)) & 2047
	if base.B2i32(uint32(w) < 1023)|base.B2i32(1090 < uint32(w)) != 0 {
		I = Z
		goto h
	}
	aa = (w - 1023) & 65535
	bj = 52
	if 1076 <= uint32(w) {
		goto ab
	}
	bD = int64(uint64(j) >> (uint(base.I64_extend_i32_u(bj-aa)) % 64))
ac:
	bk = base.I32_wrap_i64(bD)
	bl = 1
	bm = bl << (uint(aa) % 32)
	if uint32(w) < 1039 {
		goto ad
	}
	ab = bk
ae:
	if j < 0 {
		goto af
	}
	bn = ab
ag:
	I = bn
h:
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(I)
i:
	ac = 1
n:
	m.G0 = v + 16
	if ac == 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if bo != 0 {
		goto ah
	}
	q = 0
	cW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW-16))))
	if cX&8 != 0 {
		n = q
		goto c
	}
	bE = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if bE&-4294967296 == -515396075520 {
		n = q
		goto c
	}
	bp = base.I32_wrap_i64(bE)
	if bp == 0 {
		n = q
		goto c
	}
	bF = *(*int64)(unsafe.Add(a, uint32(bp+40)))
	if base.B2i32(bF&8 == 0) == 0 {
		goto ai
	}
	if bF&16 == 0 {
		n = q
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if cY != 0 {
		n = q
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if cZ != 0 {
		n = q
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if c0 != 0 {
		n = 1
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	n = base.B2i32(c1 != 0)
c:
	bq = n
aj:
	if bq != 0 {
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2-16))))
	if c3&8 == 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(g+16)))
	c4 = *(*int32)(unsafe.Add(a, uint32(br)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if c6 != 25489056 {
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if c7 == 0 {
		goto f
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(br+16)))
	c9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c8)+8))))
	da = *(*int32)(unsafe.Add(a, uint32(g+32)))
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	x = *(*int32)(unsafe.Add(a, uint32(dc)))
	if base.B2i32(uint32(x) < 25493792)|base.B2i32(25494656 <= uint32(x)) != 0 {
		goto ak
	}
	bs = 25494368
	if uint32(x) < uint32(bs) {
		goto al
	}
	bt = bs
am:
	if uint32(x) < 25494080 {
		goto an
	}
	bu = bt
ao:
	ad = base.I32_div_s(x-bu, int32(24))
	if base.B2i32(14 < uint32(ad))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ad)%32))&1 == 0) != 0 {
		goto ap
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[30])))
	bv = dd
aq:
	de = base.I32_div_u_s(c9-da, bv)
	bw = de
ar:
	if uint32(bw) <= uint32(l4+d) {
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	dg = *(*int32)(unsafe.Add(a, uint32(df+40)))
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	*(*uint16)(unsafe.Add(a, uint32(dg+l4<<(uint(av)%32)+E))) = uint16(dh)
f:
	bx = 1
	by = d + bx
	if l3 != by {
		E = E + 2
		d = by
		goto M
	}
	y = bx
	goto g
as:
	m.StepsLeft = e - 1
	cN = m.T0[bi].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, ax, aw, D)
	a = m.M
	e = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	if cN != 0 {
		goto l
	}
	y = 0
	goto g
T:
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if bi != 0 {
		goto as
	}
	goto U
at:
	if z == -489626271744 {
		goto au
	}
	m.StepsLeft = e - 1
	cU = Fn1672(m, l0, D, v+8)
	a = m.M
	e = m.StepsLeft
	if cU != 0 {
		goto o
	}
	ac = 0
	goto n
Z:
	if base.B2i32(z == -532575944704)|base.B2i32(z == -523986010112) != 0 {
		I = Z
		goto h
	}
	if z != -515396075520 {
		goto at
	}
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(base.B2i32(base.I32_wrap_i64(j) != 0))
	goto i
aa:
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(j)
	goto i
ab:
	bD = j << (uint(base.I64_extend_i32_u(aa-bj)) % 64)
	goto ac
ad:
	ab = int32(int64(bk&(bm-bl)) + int64(bm))
	goto ae
af:
	bn = 0 - ab
	goto ag
o:
	dp = *(*float64)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = e - 1
	cV = Fn5865(m, dp)
	a = m.M
	e = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(cV)
	goto i
au:
	m.StepsLeft = e - 1
	cT = Fn1806(m, l0, base.I32_wrap_i64(j), v+8)
	a = m.M
	e = m.StepsLeft
	if cT != 0 {
		goto o
	}
	ac = 0
	goto n
ah:
	bw = bo
	goto ar
ai:
	bq = 1
	goto aj
ap:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bv = 1
	goto aq
al:
	bt = 25494080
	goto am
an:
	bu = 25493792
	goto ao
}
func Fn6205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var K, bG, b, bH, bI, bJ, f, ae, h, bK, bL, af, bM, bN, bO, bP int32
	var l, ag, bQ, bR, ah, bS, bT, bU, bV, bW, bX, bY, bZ, b0, r, ai int32
	var aj, ak, L, b1, al, b2, o, b3, am, an, A, b4, b5, N, O, P int32
	var ao, s, Q, ap, aq, ar, as, R, at, p, au, B, t, C, b6, D int32
	var av, S, aw, ax, E, d, b7, b8, c, b9, ca, ay, T, cb, cc, cd int32
	var az, ce, cf, U, cg, aA, aB, aC, aD, ch, ci, V, cj, aE, aF, aG int32
	var aH, ck, cl, W, cm, aI, aJ, aK, X, cn, aL, aM, aN, aO, co, cp int32
	var F, cq, aP, aQ, aR, cr, aS, aT, aU, aV, cs, ct, Y, cu, aW, aX int32
	var aY, G, cv, aZ, a0, a1, cw, a2, a3, a4, a5, cx, cy, u, cz, a6 int32
	var a7, a8, cA, a9, ba, bb, cB, bc, bd, be, bf, cC, cD, i, bg, cE int32
	var cF, cG, cH, bh, bi, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, H int32
	var Z, cS, v, w, aa, bj, bk, bl, bm, ab, bn, I, cT, cU, cV, ac int32
	var g, bo, q, cW, cX, bp, cY, cZ, c0, c1, n, bq, c2, c3, br, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, x, bs, bt, bu, ad, dd, bv, de int32
	var bw, df, dg, dh, bx, by, di, dj, dk, dl, y, dm, dn, bz int32
	var bA, bB, k, J, bC, do, j, z, bD, bE, bF int64
	var dp float64
	K = 0
	bG = m.G0
	b = bG - 80
	m.G0 = b
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+4)))
	if bJ&16 == K {
		t = K
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if ae != 0 {
		o = ae
		goto d
	}
	h = 0
	bK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK-16))))
	if bL&8 != 0 {
		l = h
		goto b
	}
	bA = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if bA&-4294967296 == -515396075520 {
		l = h
		goto b
	}
	af = base.I32_wrap_i64(bA)
	if af == 0 {
		l = h
		goto b
	}
	bB = *(*int64)(unsafe.Add(a, uint32(af+40)))
	if base.B2i32(bB&8 == 0) == 0 {
		goto p
	}
	if bB&16 == 0 {
		l = h
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if bM != 0 {
		l = h
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if bN != 0 {
		l = h
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if bO != 0 {
		l = 1
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	l = base.B2i32(bP != 0)
b:
	ag = l
q:
	if ag != 0 {
		o = h
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ-16))))
	if bR&8 == 0 {
		o = h
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bS = *(*int32)(unsafe.Add(a, uint32(ah)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if bU != 25489056 {
		o = h
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if bV == 0 {
		o = h
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bW)+8))))
	bY = *(*int32)(unsafe.Add(a, uint32(f+32)))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	r = *(*int32)(unsafe.Add(a, uint32(b0)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto r
	}
	ai = 25494368
	if uint32(r) < uint32(ai) {
		goto s
	}
	aj = ai
t:
	if uint32(r) < 25494080 {
		goto u
	}
	ak = aj
v:
	L = base.I32_div_s(r-ak, int32(24))
	if base.B2i32(14 < uint32(L))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(L)%32))&1 == 0) != 0 {
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[30])))
	al = b1
x:
	b2 = base.I32_div_u_s(bX-bY, al)
	o = b2
d:
	if base.B2i32(uint32(o-l4) < uint32(l3))|base.B2i32(uint32(o) < uint32(l4)) != 0 {
		t = K
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	am = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am-12)))
	if uint32(l3) < uint32(an) {
		goto y
	}
	A = an
z:
	if A == 0 {
		goto A
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+40)))
	N = 0
	O = am
	P = b5 + l4<<1
B:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	k = *(*int64)(unsafe.Add(a, uint32(O)))
	J = k & -4294967296
	if 18446743536838639616 <= uint64(k) {
		goto C
	}
	if J == -541165879296 {
		goto D
	}
	ao = 0
	if 18446743528248705023 < uint64(k) {
		p = ao
		goto e
	}
	s = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	if base.B2i32(uint32(s) < 1023)|base.B2i32(1090 < uint32(s)) != 0 {
		p = ao
		goto e
	}
	Q = (s - 1023) & 65535
	ap = 52
	if 1076 <= uint32(s) {
		goto E
	}
	bC = int64(uint64(k) >> (uint(base.I64_extend_i32_u(ap-Q)) % 64))
F:
	aq = base.I32_wrap_i64(bC)
	ar = 1
	as = ar << (uint(Q) % 32)
	if uint32(s) < 1039 {
		goto G
	}
	R = aq
H:
	if k < 0 {
		goto I
	}
	at = R
J:
	p = at
e:
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(p)
	au = N + 1
	if A != au {
		N = au
		O = O + 8
		P = P + 2
		goto B
	}
	B = A
k:
	if l3 == B {
		bz = 1
		goto K
	}
	t = B
j:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	C = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b6
	if uint32(l3) <= uint32(t) {
		goto L
	}
	D = b + 16
	av = 1
	S = l0 + 48
	aw = b + 52
	ax = b + 32
	E = t << (uint(av) % 32)
	d = t
M:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	do = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = do | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b8
	if 0 <= d {
		goto N
	}
	c = b + 70
	if uint32(d) <= 999999 {
		goto O
	}
	if uint32(d) <= 99999999 {
		goto P
	}
	Y = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto Q
	}
	u = 1
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<(uint(u)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cz)
	a6 = d - Y*100000000
	a7 = 1000000
	a8 = base.I32_div_u_s(a6, a7)
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<(uint(u)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cA)
	a9 = a6 - a8*a7
	ba = 10000
	bb = base.I32_div_u_s(a9, ba)
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<(uint(u)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cB)
	bc = a9 - bb*ba
	bd = 65535
	be = 100
	bf = base.I32_div_u_s(bc&bd, be)
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<(uint(u)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cC)
	cD = int32(*(*uint16)(unsafe.Add(a, uint32((bc-bf*be)&bd<<(uint(u)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cD)
	i = b + 80
a:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	m.StepsLeft = e - 1
	bg = Fn6707(m, l0, c, i-c, b+56)
	a = m.M
	e = m.StepsLeft
	if bg == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
S:
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	bh = *(*int32)(unsafe.Add(a, uint32(cH)+20))
	if bh != 0 {
		goto T
	}
U:
	m.StepsLeft = e - 1
	cI = Fn6978(m, l0, l2, ax, aw, D)
	a = m.M
	e = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	if cI != 0 {
		goto l
	}
	y = 0
g:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	bz = y
K:
	m.G0 = b + 80
	m.StepsLeft = e
	return bz
p:
	ag = 1
	goto q
w:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
r:
	al = 1
	goto x
s:
	aj = 25494080
	goto t
u:
	ak = 25493792
	goto v
y:
	A = l3
	goto z
A:
	B = 0
	goto k
C:
	if base.B2i32(J == -532575944704)|base.B2i32(J == -523986010112) != 0 {
		p = 0
		goto e
	}
	if J != -515396075520 {
		B = N
		goto k
	}
	p = base.B2i32(base.I32_wrap_i64(k) != 0)
	goto e
D:
	p = base.I32_wrap_i64(k)
	goto e
E:
	bC = k << (uint(base.I64_extend_i32_u(Q-ap)) % 64)
	goto F
G:
	R = int32(int64(aq&(as-ar)) + int64(as))
	goto H
I:
	at = 0 - R
	goto J
L:
	y = 1
	goto g
m:
	y = 0
	goto g
R:
	di = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	goto m
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E + 1
	goto S
O:
	if uint32(d) <= 9999 {
		goto V
	}
	U = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto W
	}
	V = 1
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(U<<(uint(V)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cj)
	aE = d - U*10000
	aF = 65535
	aG = 100
	aH = base.I32_div_u_s(aE&aF, aG)
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<(uint(V)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(ck)
	cl = int32(*(*uint16)(unsafe.Add(a, uint32((aE-aH*aG)&aF<<(uint(V)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cl)
	i = b + 76
	goto a
V:
	if uint32(d) <= 99 {
		goto X
	}
	ay = d & 65535
	T = base.I32_div_u_s(ay, int32(100))
	if uint32(d) <= 999 {
		goto Y
	}
	az = 1
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(az)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ce)
	cf = int32(*(*uint16)(unsafe.Add(a, uint32((d-T*100)&65535<<(uint(az)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cf)
	i = b + 74
	goto a
X:
	if !(uint32(d) <= 9) {
		ca = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ca)
		i = b + 72
		goto a
	}
	b9 = d | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b9)
	i = b + 71
	goto a
Y:
	cb = T | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cb)
	cc = base.I32_rem_u_s(ay, int32(100))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(cc<<1)+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cd)
	i = b + 73
	goto a
W:
	cg = U | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cg)
	aA = base.I32_rem_u_s(d, int32(10000))
	aB = 100
	aC = base.I32_div_u_s(aA, aB)
	aD = 1
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<(uint(aD)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(ch)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32((aA-aC*aB)&65535<<(uint(aD)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(ci)
	i = b + 75
	goto a
P:
	W = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		F = 1
		cq = int32(*(*uint16)(unsafe.Add(a, uint32(W<<(uint(F)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cq)
		aP = d - W*1000000
		aQ = 10000
		aR = base.I32_div_u_s(aP, aQ)
		cr = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<(uint(F)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cr)
		aS = aP - aR*aQ
		aT = 65535
		aU = 100
		aV = base.I32_div_u_s(aS&aT, aU)
		cs = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<(uint(F)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cs)
		ct = int32(*(*uint16)(unsafe.Add(a, uint32((aS-aV*aU)&aT<<(uint(F)%32))+uint32(_consts[31]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(ct)
		i = b + 78
		goto a
	}
	cm = W + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cm)
	aI = base.I32_rem_u_s(d, int32(1000000))
	aJ = 10000
	aK = base.I32_div_u_s(aI, aJ)
	X = 1
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<(uint(X)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cn)
	aL = aI - aK*aJ
	aM = 65535
	aN = 100
	aO = base.I32_div_u_s(aL&aM, aN)
	co = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<(uint(X)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(co)
	cp = int32(*(*uint16)(unsafe.Add(a, uint32((aL-aO*aN)&aM<<(uint(X)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cp)
	i = b + 77
	goto a
Q:
	cu = Y | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cu)
	aW = base.I32_rem_u_s(d, int32(100000000))
	aX = 1000000
	aY = base.I32_div_u_s(aW, aX)
	G = 1
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<(uint(G)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cv)
	aZ = aW - aY*aX
	a0 = 10000
	a1 = base.I32_div_u_s(aZ, a0)
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<(uint(G)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cw)
	a2 = aZ - a1*a0
	a3 = 65535
	a4 = 100
	a5 = base.I32_div_u_s(a2&a3, a4)
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<(uint(G)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cx)
	cy = int32(*(*uint16)(unsafe.Add(a, uint32((a2-a5*a4)&a3<<(uint(G)%32))+uint32(_consts[31]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(cy)
	i = b + 79
	goto a
l:
	H = b + 24
	Z = 0
	cS = m.G0
	v = cS - 16
	m.G0 = v
	j = *(*int64)(unsafe.Add(a, uint32(D)))
	z = j & -4294967296
	if 18446743536838639616 <= uint64(j) {
		goto Z
	}
	if z == -541165879296 {
		goto aa
	}
	if 18446743528248705023 < uint64(j) {
		I = Z
		goto h
	}
	w = base.I32_wrap_i64(int64(uint64(j)>>52)) & 2047
	if base.B2i32(uint32(w) < 1023)|base.B2i32(1090 < uint32(w)) != 0 {
		I = Z
		goto h
	}
	aa = (w - 1023) & 65535
	bj = 52
	if 1076 <= uint32(w) {
		goto ab
	}
	bD = int64(uint64(j) >> (uint(base.I64_extend_i32_u(bj-aa)) % 64))
ac:
	bk = base.I32_wrap_i64(bD)
	bl = 1
	bm = bl << (uint(aa) % 32)
	if uint32(w) < 1039 {
		goto ad
	}
	ab = bk
ae:
	if j < 0 {
		goto af
	}
	bn = ab
ag:
	I = bn
h:
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(I)
i:
	ac = 1
n:
	m.G0 = v + 16
	if ac == 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if bo != 0 {
		goto ah
	}
	q = 0
	cW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW-16))))
	if cX&8 != 0 {
		n = q
		goto c
	}
	bE = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if bE&-4294967296 == -515396075520 {
		n = q
		goto c
	}
	bp = base.I32_wrap_i64(bE)
	if bp == 0 {
		n = q
		goto c
	}
	bF = *(*int64)(unsafe.Add(a, uint32(bp+40)))
	if base.B2i32(bF&8 == 0) == 0 {
		goto ai
	}
	if bF&16 == 0 {
		n = q
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if cY != 0 {
		n = q
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if cZ != 0 {
		n = q
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if c0 != 0 {
		n = 1
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	n = base.B2i32(c1 != 0)
c:
	bq = n
aj:
	if bq != 0 {
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2-16))))
	if c3&8 == 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(g+16)))
	c4 = *(*int32)(unsafe.Add(a, uint32(br)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if c6 != 25489056 {
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if c7 == 0 {
		goto f
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(br+16)))
	c9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c8)+8))))
	da = *(*int32)(unsafe.Add(a, uint32(g+32)))
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	x = *(*int32)(unsafe.Add(a, uint32(dc)))
	if base.B2i32(uint32(x) < 25493792)|base.B2i32(25494656 <= uint32(x)) != 0 {
		goto ak
	}
	bs = 25494368
	if uint32(x) < uint32(bs) {
		goto al
	}
	bt = bs
am:
	if uint32(x) < 25494080 {
		goto an
	}
	bu = bt
ao:
	ad = base.I32_div_s(x-bu, int32(24))
	if base.B2i32(14 < uint32(ad))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ad)%32))&1 == 0) != 0 {
		goto ap
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[30])))
	bv = dd
aq:
	de = base.I32_div_u_s(c9-da, bv)
	bw = de
ar:
	if uint32(bw) <= uint32(l4+d) {
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	dg = *(*int32)(unsafe.Add(a, uint32(df+40)))
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	*(*uint16)(unsafe.Add(a, uint32(dg+l4<<(uint(av)%32)+E))) = uint16(dh)
f:
	bx = 1
	by = d + bx
	if l3 != by {
		E = E + 2
		d = by
		goto M
	}
	y = bx
	goto g
as:
	m.StepsLeft = e - 1
	cN = m.T0[bi].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, ax, aw, D)
	a = m.M
	e = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	if cN != 0 {
		goto l
	}
	y = 0
	goto g
T:
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if bi != 0 {
		goto as
	}
	goto U
at:
	if z == -489626271744 {
		goto au
	}
	m.StepsLeft = e - 1
	cU = Fn1672(m, l0, D, v+8)
	a = m.M
	e = m.StepsLeft
	if cU != 0 {
		goto o
	}
	ac = 0
	goto n
Z:
	if base.B2i32(z == -532575944704)|base.B2i32(z == -523986010112) != 0 {
		I = Z
		goto h
	}
	if z != -515396075520 {
		goto at
	}
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(base.B2i32(base.I32_wrap_i64(j) != 0))
	goto i
aa:
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(j)
	goto i
ab:
	bD = j << (uint(base.I64_extend_i32_u(aa-bj)) % 64)
	goto ac
ad:
	ab = int32(int64(bk&(bm-bl)) + int64(bm))
	goto ae
af:
	bn = 0 - ab
	goto ag
o:
	dp = *(*float64)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = e - 1
	cV = Fn5866(m, dp)
	a = m.M
	e = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(cV)
	goto i
au:
	m.StepsLeft = e - 1
	cT = Fn1806(m, l0, base.I32_wrap_i64(j), v+8)
	a = m.M
	e = m.StepsLeft
	if cT != 0 {
		goto o
	}
	ac = 0
	goto n
ah:
	bw = bo
	goto ar
ai:
	bq = 1
	goto aj
ap:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bv = 1
	goto aq
al:
	bt = 25494080
	goto am
an:
	bu = 25493792
	goto ao
}
func Fn6323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	b := m.StepsLeft
	a := m.M
	var n, t, I, J, K, L, N, O, P, Q, h int64
	var v float64
	var o, i, p, R, S, T, w, U, V, W, X, c, Y, d, Z, aa int32
	var ab, ac, ad, aV, aW, ae, j, aX, aY, af, aZ, a0, a1, a2, e, ag int32
	var a3, a4, ah, a5, a6, a7, a8, a9, ba, bb, bc, bd, q, ai, aj, ak int32
	var x, be, al, bf, am, an, y, z, ao, ap, aq, ar, A, B, as, at int32
	var au, av, aw, k, bg, bh, ax, bi, bj, bk, bl, f, ay, bm, bn, az int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, r, aA, aB, aC, C, bx, aD int32
	var by, aE, bz, D, E, aF, aG, aH, aI, aJ, l, bA, bB, aK, bC, bD int32
	var bE, bF, g, aL, bG, bH, aM, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var s, aN, aO, aP, F, bR, aQ, bS, aR, G, aS, aT, u, bT, aU, H int32
	n = -1
	if 18446743536838639615 < uint64(l3) {
		h = n
		goto e
	}
	if uint64(l3) < 18446743528248705024 {
		goto i
	}
	v = base.F64_convert_i32_s(base.I32_wrap_i64(l3))
j:
	t = base.I64_reinterpret_f64(v)
	o = base.I32_wrap_i64(int64(uint64(t)>>48)) & 32768
	i = base.I32_wrap_i64(int64(uint64(t) >> 32))
	p = i & 2147483647
	if 2146435072 <= uint32(p) {
		goto k
	}
	if 1089470464 <= uint32(p) {
		goto l
	}
	S = base.I32_wrap_i64(t)
	if 1058013184 <= uint32(p) {
		goto m
	}
	if uint32(p) < 1046478848 {
		c = o
		goto f
	}
	w = i&1048575 | 1048576
	U = int32(uint32(p) >> 20)
	V = 1018 - U
	W = int32(uint32(w) >> (uint(1019-U) % 32))
	X = -1
	c = int32(uint32(w)>>(uint(V)%32))&(W|base.B2i32(w&int32(int64(X<<(uint(V)%32))^int64(X))|S != 0))&1 + (W | o)
f:
	Y = c << 16 & -2147483648
	d = c & 32767
	if d != 0 {
		goto n
	}
	ad = Y
o:
	if base.F64_ne(v, base.F64_reinterpret_i64(base.I64_extend_i32_u(ad)<<32)) != 0 {
		h = n
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV-16))))
	if aW&8 != 0 {
		goto p
	}
	if d == 0 {
		goto q
	}
	if uint32(l2) <= uint32(l1) {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aJ != 0 {
		goto r
	}
	l = 0
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA-16))))
	if bB&8 != 0 {
		g = l
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if N&-4294967296 == -515396075520 {
		g = l
		goto b
	}
	aK = base.I32_wrap_i64(N)
	if aK == 0 {
		g = l
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(aK+40)))
	if base.B2i32(O&8 == 0) == 0 {
		goto s
	}
	if O&16 == 0 {
		g = l
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bC != 0 {
		g = l
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bD != 0 {
		g = l
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if bE != 0 {
		g = 1
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	g = base.B2i32(bF != 0)
b:
	aL = g
t:
	if aL != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG-16))))
	if bH&8 == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bI = *(*int32)(unsafe.Add(a, uint32(aM)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bK != 25489056 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bL == 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aM+16)))
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bM)+8))))
	bO = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	s = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if base.B2i32(uint32(s) < 25493792)|base.B2i32(25494656 <= uint32(s)) != 0 {
		goto u
	}
	aN = 25494368
	if uint32(s) < uint32(aN) {
		goto v
	}
	aO = aN
w:
	if uint32(s) < 25494080 {
		goto x
	}
	aP = aO
y:
	F = base.I32_div_s(s-aP, int32(24))
	if base.B2i32(14 < uint32(F))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(F)%32))&1 == 0) != 0 {
		goto z
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[30])))
	aQ = bR
A:
	bS = base.I32_div_u_s(bN-bO, aQ)
	aR = bS
B:
	if uint32(aR) < uint32(l2) {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if P&-4294967296 != -523986010112 {
		goto C
	}
	G = 0
D:
	aS = 1
	aT = G + l1<<(uint(aS)%32)
	u = aT
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if bT == c&65535 {
		H = u
		goto F
	}
	aU = u + 2
	if uint32(aU) < uint32(aT+(l2-l1)<<(uint(aS)%32)) {
		u = aU
		goto E
	}
	H = 0
F:
	if H != 0 {
		goto G
	}
	Q = -1
H:
	h = Q
e:
	m.StepsLeft = b
	return h
a:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8593623
	base.Wasm_trap_unreachable()
	for {
	}
i:
	v = base.F64_reinterpret_i64(l3)
	goto j
k:
	if t&4503599627370495 == 0 {
		goto I
	}
	R = int32(uint32(i)>>10)&511 | 512
J:
	c = o | R | 31744
	goto f
I:
	R = 0
	goto J
l:
	c = o | 31744
	goto f
m:
	T = int32(uint32(i) >> 10)
	c = (T|base.B2i32(i&511|S != 0))&int32(uint32(i)>>9)&1 + (T&2097151 - 1032192 | o)
	goto f
n:
	Z = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(d)))%32)) | int64(Y))
	if 1023 < uint32(d) {
		goto K
	}
	aa = base.I32_clz(d) - 21
	ab = d << (uint(aa) % 32)
	ac = Z - aa<<20
L:
	ad = ac + ab<<10
	goto o
K:
	ab = d
	ac = Z
	goto L
p:
	if uint32(l2) <= uint32(l1) {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ae != 0 {
		goto M
	}
	j = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX-16))))
	if aY&8 != 0 {
		e = j
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if I&-4294967296 == -515396075520 {
		e = j
		goto c
	}
	af = base.I32_wrap_i64(I)
	if af == 0 {
		e = j
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(af+40)))
	if base.B2i32(J&8 == 0) == 0 {
		goto N
	}
	if J&16 == 0 {
		e = j
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aZ != 0 {
		e = j
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if a0 != 0 {
		e = j
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if a1 != 0 {
		e = 1
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	e = base.B2i32(a2 != 0)
c:
	ag = e
O:
	if ag != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3-16))))
	if a4&8 == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 != 25489056 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if a8 == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9)+8))))
	bb = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	q = *(*int32)(unsafe.Add(a, uint32(bd)))
	if base.B2i32(uint32(q) < 25493792)|base.B2i32(25494656 <= uint32(q)) != 0 {
		goto P
	}
	ai = 25494368
	if uint32(q) < uint32(ai) {
		goto Q
	}
	aj = ai
R:
	if uint32(q) < 25494080 {
		goto S
	}
	ak = aj
T:
	x = base.I32_div_s(q-ak, int32(24))
	if base.B2i32(14 < uint32(x))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(x)%32))&1 == 0) != 0 {
		goto U
	}
	be = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[30])))
	al = be
V:
	bf = base.I32_div_u_s(ba-bb, al)
	am = bf
W:
	if uint32(am) < uint32(l2) {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if d != 0 {
		goto X
	}
	A = an + l1<<1
	B = l1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	at = as & 32767
	if base.B2i32(at == 0)|base.B2i32(c&65535 == as)&base.B2i32(uint32(at) < 31745) != 0 {
		av = B
		goto h
	}
	au = B + 1
	if l2 != au {
		A = A + 2
		B = au
		goto Y
	}
	h = n
	goto e
M:
	am = ae
	goto W
N:
	ag = 1
	goto O
U:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
P:
	al = 1
	goto V
Q:
	aj = 25494080
	goto R
S:
	ak = 25493792
	goto T
h:
	m.StepsLeft = b
	return base.I64_extend_i32_u(av)
X:
	y = an + l1<<1
	z = l1
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	ap = ao & 32767
	aq = 0
	if base.B2i32(base.B2i32(ap == aq)|base.B2i32(c&65535 != ao) == aq)&base.B2i32(uint32(ap) < 31745) != 0 {
		av = z
		goto h
	}
	ar = z + 1
	if l2 != ar {
		y = y + 2
		z = ar
		goto Z
	}
	h = n
	goto e
q:
	if uint32(l2) <= uint32(l1) {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aw != 0 {
		goto aa
	}
	k = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg-16))))
	if bh&8 != 0 {
		f = k
		goto d
	}
	K = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if K&-4294967296 == -515396075520 {
		f = k
		goto d
	}
	ax = base.I32_wrap_i64(K)
	if ax == 0 {
		f = k
		goto d
	}
	L = *(*int64)(unsafe.Add(a, uint32(ax+40)))
	if base.B2i32(L&8 == 0) == 0 {
		goto ab
	}
	if L&16 == 0 {
		f = k
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bi != 0 {
		f = k
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bj != 0 {
		f = k
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if bk != 0 {
		f = 1
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	f = base.B2i32(bl != 0)
d:
	ay = f
ac:
	if ay != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm-16))))
	if bn&8 == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bo = *(*int32)(unsafe.Add(a, uint32(az)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bq != 25489056 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if br == 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(az+16)))
	bt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bs)+8))))
	bu = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	r = *(*int32)(unsafe.Add(a, uint32(bw)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto ad
	}
	aA = 25494368
	if uint32(r) < uint32(aA) {
		goto ae
	}
	aB = aA
af:
	if uint32(r) < 25494080 {
		goto ag
	}
	aC = aB
ah:
	C = base.I32_div_s(r-aC, int32(24))
	if base.B2i32(14 < uint32(C))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(C)%32))&1 == 0) != 0 {
		goto ai
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[30])))
	aD = bx
aj:
	by = base.I32_div_u_s(bt-bu, aD)
	aE = by
ak:
	if uint32(aE) < uint32(l2) {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	D = bz + l1<<1
	E = l1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	aG = aF & 32767
	aH = 0
	if base.B2i32(aG == aH)|base.B2i32(c&65535 == aF)&base.B2i32(uint32(aG) < 31745) == aH {
		goto am
	}
	m.StepsLeft = b
	return base.I64_extend_i32_u(E)
aa:
	aE = aw
	goto ak
ab:
	ay = 1
	goto ac
ai:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aD = 1
	goto aj
ae:
	aB = 25494080
	goto af
ag:
	aC = 25493792
	goto ah
am:
	aI = E + 1
	if l2 != aI {
		D = D + 2
		E = aI
		goto al
	}
	h = n
	goto e
r:
	aR = aJ
	goto B
s:
	aL = 1
	goto t
z:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aQ = 1
	goto A
v:
	aO = 25494080
	goto w
x:
	aP = 25493792
	goto y
C:
	G = base.I32_wrap_i64(P)
	goto D
G:
	Q = base.I64_extend_i32_s((H - G) >> 1)
	goto H
}
func Fn6392(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var J, K, L, r, x, s, t, N, O, P, Q, f, j, h, n, R int32
	var y, S, T, b, e, d, U, V, g, o, p, W, k, u, X, q int32
	var Y, Z, aa, i, v, l, ab, ac, A, B, C, w, D, E, F, G int32
	var ad, ae, z, af, ag, ah, ai, aj, ak, al, am, an, H, I int32
	switch l1 - l0 {
	case 0, 1:
		goto a
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	default:
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(l) <= uint32(v) {
		goto l
	}
	if uint32(i) < uint32(v) {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	if uint32(l) <= uint32(i) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(i)
b:
	ab = l0 + 3
	if ab == l1 {
		goto a
	}
	A = l0 + 2
	C = 0
	D = ab
	F = 0
	ac = A
	B = C
	w = D
	E = F
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if uint32(ad) <= uint32(G) {
		al = E
		goto g
	}
	ae = ad
	z = B
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = l0 + z
	*(*uint8)(unsafe.Add(a, uint32(af+3))) = uint8(ae)
	if z == -2 {
		aj = l0
		goto p
	}
	ag = 1
	ah = z - ag
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(af+ag))))
	if uint32(G) < uint32(ai) {
		ae = ai
		z = ah
		goto o
	}
	aj = l0 + ah + 3
p:
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(G)
	ak = E + 1
	if ak != 8 {
		al = ak
		goto g
	}
	m.StepsLeft = c
	return base.B2i32(w+1 == l1)
e:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	m.StepsLeft = c
	return 1
a:
	m.StepsLeft = c
	return 1
k:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(d) <= uint32(e) {
		goto q
	}
	if uint32(b) < uint32(e) {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	if uint32(d) <= uint32(b) {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(b)
	U = e
	V = b
t:
	g = d
	o = U
	p = V
c:
	W = l1 - 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if uint32(g&255) <= uint32(k) {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(k)
	if uint32(p&255) <= uint32(k) {
		u = g
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(k)
	if uint32(o&255) <= uint32(k) {
		u = g
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	u = g
f:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if uint32(u&255) <= uint32(X) {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(u)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if uint32(Y) <= uint32(q) {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(q)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if uint32(Z) <= uint32(q) {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(q)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(aa) <= uint32(q) {
		goto a
	}
	H = q
	I = aa
	goto e
j:
	Q = l1 - 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(h) <= uint32(j) {
		goto v
	}
	if uint32(f) < uint32(j) {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	if uint32(h) <= uint32(f) {
		goto x
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(f)
y:
	n = h
d:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if uint32(n&255) <= uint32(R) {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(n)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if uint32(S) <= uint32(y) {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(y)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(T) <= uint32(y) {
		goto a
	}
	H = y
	I = T
	goto e
i:
	r = l1 - 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(t) <= uint32(s) {
		goto z
	}
	if uint32(x) < uint32(s) {
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32(t) <= uint32(P) {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(t)
	m.StepsLeft = c
	return 1
h:
	J = l1 - 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(L) <= uint32(K) {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(L)
	m.StepsLeft = c
	return 1
z:
	if uint32(s) <= uint32(x) {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(s)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(O) <= uint32(N) {
		goto a
	}
	H = N
	I = O
	goto e
A:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(t)
	m.StepsLeft = c
	return 1
v:
	if uint32(j) <= uint32(f) {
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(f)
	if uint32(h) <= uint32(f) {
		n = j
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	n = j
	goto d
B:
	n = f
	goto d
w:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	goto y
x:
	n = f
	goto d
q:
	if uint32(e) <= uint32(b) {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(b)
	if uint32(d) <= uint32(b) {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b)
	g = e
	o = b
	p = d
	goto c
C:
	g = b
	o = d
	p = e
	goto c
D:
	g = e
	o = d
	p = b
	goto c
r:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b)
	U = b
	V = e
	goto t
s:
	g = b
	o = e
	p = d
	goto c
u:
	u = k
	goto f
l:
	if uint32(v) <= uint32(i) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(i)
	if uint32(l) <= uint32(i) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	goto b
m:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	goto b
g:
	am = 1
	an = w + am
	if an != l1 {
		A = w
		C = B + am
		D = an
		F = al
		ac = A
		B = C
		w = D
		E = F
		goto n
	}
	goto a
	goto a
}
func Fn6437(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, g, au, x, F, f, av, o, p, aw, y, q, G, r, ax int32
	var s, z, ay, t, Q, H, R, S, az, aA, T, aB, aC, U, aD, aE int32
	var V, W, aF, aG, X, j, Y, aH, aI, Z, aa, aJ, I, ab, ac, aK int32
	var aL, A, aM, ad, ae, aN, J, aO, aP, aQ, aR, h, e, af, aS, ag int32
	var aT, ah, ai, aj, aU, aV, ak, aW, al, aX, am, an, ao, aY, ap, aZ int32
	var a0, a1, K, i, d, a2, a3, L, aq, N, a4, a5, a6, a7, a8, k int32
	var a9, ar, u, B, ba, l, v, bb, O, C, bc, n, w, bd, P, D int32
	var be, as, bf, at, bg int64
	_ = aQ
	E = m.G0
	c = E + -64
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if g != 0 {
		goto k
	}
	x = 0
l:
	F = g + x<<2
	f = F + x*56
	if g == 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1 < uint32(av) {
		y = g
		q = F
		goto e
	}
	o = g + 4
	p = x<<2 + g + 56
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(p) {
		y = o
		q = p
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(aw) < 2 {
		o = o + 4
		p = p + 56
		goto n
	}
	y = o
	q = p
e:
	if q == f {
		goto f
	}
	G = y
	r = q
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if ax == 0 {
		goto p
	}
	if r == f {
		goto f
	}
	t = E + -32
	Q = G
	H = r
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(H)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)+8))))
	aA = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if az|aA == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	T = Fn3750(m, E+-52, l0+16, R)
	a = m.M
	b = m.StepsLeft
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if aB == 0 {
		goto r
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aD != aE {
		goto s
	}
	V = U
t:
	if V&255 == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if W != aF {
		h = W
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(t)+20)))
	if aG != 1 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+16))
	be = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = be + 256
	j = *(*int32)(unsafe.Add(a, uint32(t)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	Z = 32 - aI
	aa = int32(1) << (uint(Z) % 32)
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aJ != 0 {
		goto u
	}
	I = 0
v:
	if uint32(Y+aH) < uint32(int32(uint32(I*3)>>2)) {
		goto g
	}
	ab = 2
	if uint32(Y) < uint32(int32(uint32(I)>>(uint(ab)%32))) {
		goto w
	}
	ac = aa
x:
	m.StepsLeft = b - 1
	aK = Fn1130(m, j, ac, 0)
	a = m.M
	b = m.StepsLeft
	if aK != 2 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1131(m, j)
	a = m.M
	b = m.StepsLeft
g:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+21)))
	if aL != 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ad = aM << 2
	if 12 <= uint32(ad) {
		goto y
	}
	J = 4
z:
	aO = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if aO == 0 {
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if int32(uint32(J)>>(uint(32-aP)%32)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aQ = Fn1130(m, A, J, 0)
	a = m.M
	b = m.StepsLeft
c:
	l = H + 56
	v = Q + 4
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(l) {
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bb) < 2 {
		l = l + 56
		v = v + 4
		goto A
	}
B:
	if l == f {
		P = v
		D = l
		goto j
	}
	O = v
	C = l
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if bc != 0 {
		P = O
		D = C
		goto j
	}
	n = C + 56
	w = O + 4
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(n) {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bd) < 2 {
		n = n + 56
		w = w + 4
		goto D
	}
E:
	if n != f {
		O = w
		C = n
		goto C
	}
	P = w
	D = n
j:
	if D != f {
		Q = P
		H = D
		goto q
	}
f:
	m.G0 = c - -64
	m.StepsLeft = b
	return
k:
	x = int32(1) << (uint(32-au) % 32)
	goto l
m:
	y = 0
	q = F
	goto e
p:
	s = r + 56
	z = G + 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(s) {
		goto G
	}
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(ay) < 2 {
		s = s + 56
		z = z + 4
		goto F
	}
G:
	if s != f {
		G = z
		r = s
		goto o
	}
	goto f
H:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8597675
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
K:
	goto J
i:
	e = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch l2 {
	case 0:
		goto a
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	default:
		goto H
	}
s:
	if U&255 == 0 {
		goto K
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	h = aR
	goto i
r:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	V = aC
	goto t
u:
	I = aa
	goto v
w:
	ac = ab << (uint(Z) % 32)
	goto x
y:
	ae = 1
	aN = base.I32_div_u_s(ad|2, int32(3))
	J = ae << (uint(0-base.I32_clz(aN-ae)) % 32)
	goto z
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+40))
	u = k + 8
	B = a9 + 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if uint32(ar) <= uint32(u) {
		goto P
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(ba) < 2 {
		u = u + 8
		B = B + 4
		goto O
	}
P:
	if u != ar {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1128(m, T)
	a = m.M
	b = m.StepsLeft
	goto h
a:
	K = 0
	i = m.G0
	d = i + -64
	m.G0 = d
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if a2 == K {
		goto Q
	}
	L = K
	aq = K
R:
	N = e + 16
	as = *(*int64)(unsafe.Add(a, uint32(N)))
	if uint64(as) < 18446743571198377984 {
		goto d
	}
	m.StepsLeft = b - 1
	a4 = Fn3523(m, l1, e, base.I32_wrap_i64(as))
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 8424426
	bf = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bf
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i + -17
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i + -8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i + -4
	m.StepsLeft = b - 1
	Fn3522(m, i+-40, i+-16, i+-52)
	a = m.M
	b = m.StepsLeft
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if a6 == 0 {
		goto d
	}
	at = *(*int64)(unsafe.Add(a, uint32(d)+24))
	bg = *(*int64)(unsafe.Add(a, uint32(d)+48))
	if at == bg {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(N))) = at
d:
	if L != 0 {
		goto S
	}
T:
	m.G0 = d - -64
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if a7 == 0 {
		goto I
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	k = a8
	goto b
N:
	ap = e & -1048576
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aZ != 0 {
		goto a
	}
	a0 = 0
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(a1)>>(uint(int32(uint32(e)>>3))%32))&1 == a0 {
		k = h
		goto b
	}
	goto a
M:
	ak = e & -1048576
	aW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aW != 0 {
		k = h
		goto b
	}
	al = ak - -64
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(e)>>6)&16380-256)))))
	am = int32(uint32(e) >> 3)
	if int32(uint32(aX)>>(uint(am)%32))&1 != 0 {
		k = h
		goto b
	}
	an = 1
	ao = am&131071 + an
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(ao)>>3)&32764-256)))))
	if int32(uint32(aY)>>(uint(ao)%32))&an != 0 {
		goto a
	}
	k = h
	goto b
L:
	af = e & -1048576
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	if aS != 0 {
		goto a
	}
	ag = af - -64
	aT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag+int32(uint32(e)>>6)&16380-256)))))
	ah = int32(uint32(e) >> 3)
	if int32(uint32(aT)>>(uint(ah)%32))&1 != 0 {
		goto a
	}
	ai = 1
	aj = ah&131071 + ai
	aU = 0
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag+int32(uint32(aj)>>3)&32764-256)))))
	if int32(uint32(aV)>>(uint(aj)%32))&ai == aU {
		goto a
	}
	k = h
	goto b
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	L = l1
	aq = a3
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(L)+104)) = aq
	goto T
}
func Fn6528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var T, b, j, f, U, o, p, q, V, W, X, Y, r, s, Z, e int32
	var t, u, v, w, g, aa, c, ab, x, ac, k, h, ad, y, z, ae int32
	var l, af, ag, ah, ai, aj, A, ak, al, am, an, B, C, D, i, ao int32
	var ap, aq, ar, E, as, at, au, av, aw, ax, ay, F, G, H, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, I, aI, aJ, aK, aL, J, K, L, aM int32
	var aN, N, O, P, n, aO, aP int32
	var Q, R, S, aQ int64
	_ = aD
	T = m.G0
	b = T - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	j = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	R = -506806140923
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(base.B2i32(Q == R))
	f = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = b + 48
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	p = b + 56
	if Q != R {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j+l1<<3)))
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q == V {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	m.StepsLeft = d - 1
	W = Fn6852(m, l0, b+96, 14, p)
	a = m.M
	d = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	r = 0
	if W == r {
		n = r
		goto c
	}
b:
	if l1 == 0 {
		goto d
	}
	m.StepsLeft = d - 1
	v = Fn6531(m, l0, b+60, 1, 2, p)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	if v == 0 {
		goto e
	}
	g = 0
	aa = m.G0
	c = aa - 80
	m.G0 = c
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = c + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x | 4
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = -523986010112
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = g
	k = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ab
	h = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ac
	m.StepsLeft = d - 1
	ad = Fn6585(m, x, j, g)
	a = m.M
	d = m.StepsLeft
	if ad != 0 {
		goto f
	}
	i = g
g:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	m.G0 = c + 80
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	if i == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	S = base.I64_extend_i32_u(i) | -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[21])))
	av = *(*int32)(unsafe.Add(a, uint32(au)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = -1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 88 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	ay = 119
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	F = b + 44
	G = b + 80
	H = b + 84
	m.StepsLeft = d - 1
	az = Fn7000(m, l0, F, G, b+104, H)
	a = m.M
	d = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if az != 0 {
		goto i
	}
j:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	I = 0
k:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = I
	K = aL
	L = aK
l:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	aM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = aN
	O = J
	P = aM
m:
	*(*int32)(unsafe.Add(a, uint32(P))) = N
	n = O
c:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	m.G0 = b + 128
	m.StepsLeft = d
	return n
d:
	s = 0
	Z = m.G0
	e = Z - 144
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1
	t = e + 96
	m.StepsLeft = d - 1
	Fn1068(m, t, e+32)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	u = e + 48
	m.StepsLeft = d - 1
	Fn1068(m, u, e+16)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(e))) = 8456067
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	m.StepsLeft = d - 1
	Fn1069(m, l0, 2, e)
	a = m.M
	d = m.StepsLeft
	m.G0 = e + 144
	n = s
	goto c
e:
	N = w
	O = 0
	P = f
	goto m
f:
	m.StepsLeft = d - 1
	y = Fn1190(m, l0)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	if y == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	l = c + 16
	m.StepsLeft = d - 1
	af = Fn6586(m, c+40, l, c+7)
	a = m.M
	d = m.StepsLeft
	if af == 0 {
		goto a
	}
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if ag == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	A = aj
q:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	an = *(*int32)(unsafe.Add(a, uint32(c)+32))
	B = A
	C = am
	D = an
r:
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	i = B
	goto g
n:
	B = 0
	C = k
	D = z
	goto r
a:
	A = 0
	goto q
p:
	m.StepsLeft = d - 1
	ah = Fn1173(m, l0, c+36, l)
	a = m.M
	d = m.StepsLeft
	if ah == 0 {
		goto a
	}
	m.StepsLeft = d - 1
	ai = Fn6586(m, c+40, l, c+7)
	a = m.M
	d = m.StepsLeft
	if ai != 0 {
		goto o
	}
	goto a
h:
	J = 0
	K = E
	L = f
	goto l
s:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+44)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aQ | -498216206336
	I = 1
	goto k
i:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aC == 0 {
		goto s
	}
	m.StepsLeft = d - 1
	aD = Fn1070(m, H, l0, F, G)
	a = m.M
	d = m.StepsLeft
	goto j
}
func Fn6585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var ah, b, c, y, z, ai, aj, e, A, ak, B, l, al, C, am, an int32
	var n, ao, ap, D, aq, ar, as, at, E, au, F, G, f, H, I, J int32
	var av, aw, ax, ay, az, K, j, aA, aB, aC, L, N, aD, aE, O, o int32
	var P, aF, p, aG, Q, aH, aI, aJ, R, aK, q, r, aL, aM, h, i int32
	var S, aN, aO, s, aP, aQ, aR, aS, t, aT, aU, T, U, aV, aW, aX int32
	var V, W, X, aY, aZ, a0, a1, Y, a2, a3, a4, Z, a5, a6, a7, u int32
	var a8, a9, g, ba, bb, bc, bd, k, be, bf int32
	var v, aa, ab, ac, w, bg, x, ad, ae, af, bh, ag, bi int64
	ah = m.G0
	b = ah - 144
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	aa = v & -4294967296
	if aa == -498216206336 {
		goto j
	}
	if v&-17179869184 == -532575944704 {
		goto k
	}
	m.StepsLeft = d - 1
	aj = Fn6871(m, c, l1)
	a = m.M
	d = m.StepsLeft
	e = aj
l:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	A = c + 12
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(B)))
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if al != 25358736 {
		f = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)+4))
	am = *(*int32)(unsafe.Add(a, uint32(C)+968))
	if am != 0 {
		f = e
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(C)+72))
	n = *(*int32)(unsafe.Add(a, uint32(an+56)))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+872))
	if B != ao {
		goto n
	}
	F = e
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F
	k = G
d:
	be = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	m.G0 = b + 144
	m.StepsLeft = d
	return k
j:
	e = base.I32_wrap_i64(v)
	goto l
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8428180
	if aa == -532575944704 {
		goto p
	}
	y = 8529440
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	z = 16
	m.StepsLeft = d - 1
	Fn11038(m, c, z, b+z, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c + 12
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	k = 0
	goto d
p:
	y = 8480040
	goto q
m:
	k = 0
	goto d
a:
	H = b + 92
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -523986010112
	I = 52
	J = c + I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	av = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c + 48
	aw = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[20])))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	az = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b + I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay | 4
	K = b + 60
	j = b + 72
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	L = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if L != 0 {
		goto r
	}
s:
	m.StepsLeft = d - 1
	aD = Fn6978(m, c, H, l1, K, j)
	a = m.M
	d = m.StepsLeft
	if aD != 0 {
		goto h
	}
	g = 0
b:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	k = g
	goto d
n:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if ap == 0 {
		f = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if D == 0 {
		f = e
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aq != D {
		f = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+112))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[20])))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	m.StepsLeft = d - 1
	Fn6986(m, b+96, e, at|4)
	a = m.M
	d = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(b)+92))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	if au != 0 {
		f = E
		goto a
	}
	F = E
	goto o
h:
	O = 1
	ab = *(*int64)(unsafe.Add(a, uint32(b)+72))
	ac = ab & -4294967296
	if base.B2i32(l2 == O)&base.B2i32(ac == -523986010112) != 0 {
		g = O
		goto b
	}
	if ac != -498216206336 {
		goto e
	}
	o = base.I32_wrap_i64(ab)
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	p = *(*int32)(unsafe.Add(a, uint32(aF)))
	if base.B2i32(p == 25515568)|base.B2i32(p == 25515592) != 0 {
		goto f
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if aG&48 == 0 {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if R == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if aK != 0 {
		goto f
	}
e:
	q = 0
	m.StepsLeft = d - 1
	r = Fn6416(m, c, 1, l1, 25355324)
	a = m.M
	d = m.StepsLeft
	if r == q {
		g = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	m.StepsLeft = d - 1
	Fn11038(m, c, 70, b, 3)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn1062(m, r)
	a = m.M
	d = m.StepsLeft
	g = q
	goto b
u:
	m.StepsLeft = d - 1
	aE = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, H, l1, K, j)
	a = m.M
	d = m.StepsLeft
	if aE != 0 {
		goto h
	}
	g = 0
	goto b
r:
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if N != 0 {
		goto u
	}
	goto s
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	w = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	aL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b + 116
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25362008
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c + 56
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	i = b + 96
	S = b + 40
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	bg = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(aN-16))) = bg
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aO-8))) = x
	if x&-4294967296 != -498216206336 {
		goto g
	}
	s = base.I32_wrap_i64(x)
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+6)))
	if aS&2 == 0 {
		goto g
	}
	ad = *(*int64)(unsafe.Add(a, uint32(j)))
	if ad&-4294967296 != -498216206336 {
		goto c
	}
	t = base.I32_wrap_i64(ad)
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	T = *(*int32)(unsafe.Add(a, uint32(aU)))
	if base.B2i32(T != 25515568)&base.B2i32(T != 25515592) != 0 {
		goto c
	}
	ae = *(*int64)(unsafe.Add(a, uint32(t+16)))
	if ae&96 != 0 {
		goto c
	}
	U = base.I32_wrap_i64(ae)
	if U&128|base.B2i32(U&7 == 6) != 0 {
		goto c
	}
	af = int64(*(*uint32)(unsafe.Add(a, uint32(t+32))))
	if af == 0 {
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(af))+8)))
	if aV&14 == 0 {
		goto g
	}
c:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = *(*int32)(unsafe.Add(a, uint32(s+56)))
	V = *(*int32)(unsafe.Add(a, uint32(aX)+840))
	if V != 0 {
		goto v
	}
	W = s
w:
	*(*int64)(unsafe.Add(a, uint32(aW-8))) = base.I64_extend_i32_u(W) | -498216206336
g:
	m.StepsLeft = d - 1
	X = Fn5155(m, c, i, 0, h)
	a = m.M
	d = m.StepsLeft
	if X != 0 {
		goto x
	}
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	if X == 0 {
		u = h
		goto i
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if ag&-4294967296 != -498216206336 {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	*(*uint32)(unsafe.Add(a, uint32(b)+104)) = uint32(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	Y = b + 104
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[21])))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+1244))
	m.StepsLeft = d - 1
	Z = Fn2284(m, c, Y, Y, a4, S)
	a = m.M
	d = m.StepsLeft
	if Z != 0 {
		goto A
	}
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	u = Z
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	g = u
	goto b
t:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+132))
	m.StepsLeft = d - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, Q, o)
	a = m.M
	d = m.StepsLeft
	if aJ == 0 {
		goto e
	}
	goto f
v:
	W = V
	goto w
x:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	bh = *(*int64)(unsafe.Add(a, uint32(aY-16)))
	*(*int64)(unsafe.Add(a, uint32(S))) = bh
	goto y
z:
	m.StepsLeft = d - 1
	Fn11038(m, c, 72, 0, 1)
	a = m.M
	d = m.StepsLeft
	u = h
	goto i
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a5
	bi = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bi
	goto B
}
func Fn7286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bf, b, av, bg, bh, bi, E, F, bj, aw, G, s, bk, q, bl, bm int32
	var bn, bo, bp, bq, br, H, bs, t, bt, g, bu, u, bv, ax, ay, az int32
	var bw, bx, by, I, bz, bA, bB, bC, bD, aA, v, aB, J, bE, bF, bG int32
	var bH, K, L, w, aC, aD, l, aE, aF, aG, bI, N, aH, bJ, bK, aI int32
	var bL, aJ, bM, O, bN, bO, P, Q, bP, h, bQ, bR, n, bS, R, aK int32
	var bT, S, bU, T, aL, bV, U, aM, aN, bW, bX, V, bY, bZ, b0, b1 int32
	var b2, d, W, X, b3, aO, aP, b4, b5, aQ, b6, b7, b8, b9, ca, cb int32
	var cc, x, cd, ce, cf, Y, cg, ch, Z, aa, ci, i, cj, ck, o, cl int32
	var ab, aR, cm, ac, cn, ad, aS, co, ae, aT, aU, cp, cq, af, cr, cs int32
	var ct, cu, cv, e, ag, ah, cw, aV, aW, cx, cy, aX, cz, cA, cB, cC int32
	var cD, cE, cF, y, cG, cH, ai, cI, aY, aZ, a0, a1, r, cJ, cK, cL int32
	var aj, ak, cM, j, cN, cO, p, cP, al, a2, cQ, am, cR, an, a3, cS int32
	var ao, a4, a5, cT, cU, ap, cV, cW, cX, cY, cZ, f, aq, ar, c0, a6 int32
	var a7, c1, c2, a8, c3, c4, c5, c6, c7, c8, c9, z, da, db, A, dc int32
	var dd, de, df, k, dg, dh, a9, di, dj, ba, dk, dl, bb, bc, bd, be int32
	var B, dm, as, dn, do, C, dp, at, dq, dr, ds, dt, D, du, au, dv int64
	var dw int64
	bf = m.G0
	b = bf - 240
	m.G0 = b
	av = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bg = *(*int32)(unsafe.Add(a, uint32(av)+88))
	if bg == 0 {
		E = 8581897
		goto h
	}
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if bh != 1 {
		E = 8449195
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(av)+304))
	if bi != 0 {
		goto n
	}
	E = 8510501
h:
	F = 0
	bj = m.G0
	aw = 16
	G = bj - aw
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = F
	m.StepsLeft = c - 1
	Fn6549(m, l0, E, 1, F)
	a = m.M
	c = m.StepsLeft
	m.G0 = G + aw
	be = F
o:
	m.G0 = b + 240
	m.StepsLeft = c
	return be
n:
	s = 0
	bk = m.G0
	q = bk - 16
	m.G0 = q
	bl = *(*int32)(unsafe.Add(a, _consts[33]))
	if bl == s {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, _consts[34]))
	if bm == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, _consts[35]))
	if bn == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, _consts[36]))
	if bo == 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, _consts[37]))
	bq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bp)))))
	if bq < 3 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if br == 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = s
	m.StepsLeft = c - 1
	H = Fn5133(m, 8526821, s)
	a = m.M
	c = m.StepsLeft
	if H == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	bs = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = c - 1
	Fn2034(m, 25936656, bs, 3, 8452465, q)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, H)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = q + 16
	t = 0
	bt = m.G0
	g = bt - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = t
	bu = 45
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(bu)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	m.StepsLeft = c - 1
	u = Fn6851(m, l0, 25380976, 8637760, g+16)
	a = m.M
	c = m.StepsLeft
	if u == t {
		goto p
	}
	ax = u + 16
	*(*int64)(unsafe.Add(a, uint32(ax))) = -541165879296
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if ay&512 != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0 + 12
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = by
	J = ax
s:
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(t|bE) | -541165879288
	bF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = bG
	L = bF
	w = bH
i:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	m.G0 = g + 32
	aC = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = w
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 212
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aD
	if w != 0 {
		goto t
	}
	bb = s
	bc = aD
	bd = aC
u:
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc
	be = bb
	goto o
p:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	K = bv
	L = l0 + 12
	w = t
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u
	I = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bz
	m.StepsLeft = c - 1
	bA = Fn1962(m, l0, g+24)
	a = m.M
	c = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	aA = 0
	if bA != 0 {
		goto v
	}
	v = aA
w:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aB
	if v == 0 {
		K = aB
		L = I
		w = aA
		goto i
	}
	J = v + 16
	goto s
q:
	if ay&1024 == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(az)+832)))
	if bw&1 != 0 {
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(az)+961)))
	if bx != 0 {
		goto c
	}
	goto r
v:
	v = bB
	goto w
t:
	l = b + 220
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 25362108
	aE = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aE
	aF = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aF
	aG = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aG
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aH = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8637788
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(N)
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+340))
	aI = *(*int32)(unsafe.Add(a, uint32(bK)))
	if aI == N {
		goto x
	}
	aJ = 25355324
	m.StepsLeft = c - 1
	bM = m.T0[aI].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 1, aJ, 3, b+164, aJ, b - -64, 25355312, b+47)
	a = m.M
	c = m.StepsLeft
	if bM == 0 {
		goto y
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	if cf != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8495033
	Y = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 121, b, 1)
	a = m.M
	c = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if cg < 2 {
		k = Y
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l0 + 52
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 224
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ch
	Z = b + 232
	aa = 0
	ci = m.G0
	i = ci - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l0 + 12
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cj
	m.StepsLeft = c - 1
	ck = Fn6741(m, l0, Z)
	a = m.M
	c = m.StepsLeft
	if ck == aa {
		af = aa
		goto k
	}
	o = l0 + 1128
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if o == cl {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cm
	ac = l0 + 1104
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ac == cn {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	co = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if o == co {
		goto D
	}
E:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = aU
	cp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if cp == aU {
		af = 1
		goto k
	}
	m.StepsLeft = c - 1
	cq = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	af = cq
k:
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	m.G0 = i + 16
	if af == 0 {
		goto F
	}
	cv = m.G0
	e = cv - 96
	m.G0 = e
	ag = 1
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int64)(unsafe.Add(a, uint32(ah+16)))
	if base.I32_wrap_i64(C)&ag != 0 {
		y = ag
		goto d
	}
	if base.B2i32(C&8 == 0) == 0 {
		goto G
	}
	aV = 32
	dp = *(*int64)(unsafe.Add(a, uint32(ah+aV)))
	aW = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = dp
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cx
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aW
	at = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 24
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + 60
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = at
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = l0 + 56
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = e + 88
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cy
	dq = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = dq
	m.StepsLeft = c - 1
	cz = Fn5157(m, l0, e+aV, 8637704, e+40, e+16, aX)
	a = m.M
	c = m.StepsLeft
	cA = *(*int32)(unsafe.Add(a, uint32(e)+60))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	y = cz
d:
	m.G0 = e + 96
	cG = *(*int32)(unsafe.Add(a, uint32(b)+224))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH
	if y == 0 {
		k = Y
		goto a
	}
	dr = int64(*(*uint32)(unsafe.Add(a, uint32(b)+220)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dr | -498216206336
	k = 1
a:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8637672
	dg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aH != a9 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 25362068
	di = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	ba = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aF != ba {
		goto J
	}
K:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+212))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bb = k
	bc = dl
	bd = dk
	goto u
j:
	ai = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cI
	if l1 != 0 {
		goto L
	}
	aY = 8637704
M:
	ds = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ds
	aZ = 24
	a0 = b + aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	if uint32(l1) <= 1 {
		goto N
	}
	a1 = l2 + aZ
O:
	dt = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dt
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	r = 0
	m.StepsLeft = c - 1
	cJ = Fn7287(m, l0, b+32, b+16, l, r, 8637760)
	a = m.M
	c = m.StepsLeft
	if cJ == r {
		goto P
	}
Q:
	dw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+220)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dw | -498216206336
	A = 1
e:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(b)+24))
	df = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	k = A
	goto a
x:
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(bL)
	goto j
y:
	O = 0
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if bN < 2 {
		k = O
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l0 + 52
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 224
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bO
	P = b + 232
	Q = 0
	bP = m.G0
	h = bP - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0 + 12
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bQ
	m.StepsLeft = c - 1
	bR = Fn6741(m, l0, P)
	a = m.M
	c = m.StepsLeft
	if bR == Q {
		V = Q
		goto l
	}
	n = l0 + 1128
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if n == bS {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bT
	S = l0 + 1104
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if S == bU {
		goto T
	}
U:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if n == bV {
		goto V
	}
W:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = aN
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if bW == aN {
		V = 1
		goto l
	}
	m.StepsLeft = c - 1
	bX = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	V = bX
l:
	bY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	m.G0 = h + 16
	if V == 0 {
		goto X
	}
	b2 = m.G0
	d = b2 - 96
	m.G0 = d
	W = 1
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int64)(unsafe.Add(a, uint32(X+16)))
	if base.I32_wrap_i64(B)&W != 0 {
		x = W
		goto f
	}
	if base.B2i32(B&8 == 0) == 0 {
		goto Y
	}
	aO = 32
	dm = *(*int64)(unsafe.Add(a, uint32(X+aO)))
	aP = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dm
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP
	as = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 24
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 60
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = as
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l0 + 56
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d + 88
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = b5
	dn = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = dn
	m.StepsLeft = c - 1
	b6 = Fn5157(m, l0, d+aO, 8637704, d+40, d+16, aQ)
	a = m.M
	c = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	x = b6
f:
	m.G0 = d + 96
	cd = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	if x == 0 {
		k = O
		goto a
	}
	do = int64(*(*uint32)(unsafe.Add(a, uint32(b)+220)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = do | -498216206336
	k = 1
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = R + 3816
	aK = *(*int32)(unsafe.Add(a, uint32(R)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aK
	*(*int32)(unsafe.Add(a, uint32(aK))) = n
	*(*int32)(unsafe.Add(a, uint32(R)+3820)) = n
	goto S
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = T + 3936
	aL = *(*int32)(unsafe.Add(a, uint32(T)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aL
	*(*int32)(unsafe.Add(a, uint32(aL))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+3940)) = S
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = U + 3816
	aM = *(*int32)(unsafe.Add(a, uint32(U)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aM
	*(*int32)(unsafe.Add(a, uint32(aM))) = n
	*(*int32)(unsafe.Add(a, uint32(U)+3820)) = n
	goto W
X:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	k = O
	goto a
Y:
	if B&16 != 0 {
		x = W
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(X+16))) = B&4294967278 | -541165879280
	m.StepsLeft = c - 1
	b3 = Fn1950(m, l0, l, P, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	x = b3
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ab + 3816
	aR = *(*int32)(unsafe.Add(a, uint32(ab)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aR
	*(*int32)(unsafe.Add(a, uint32(aR))) = o
	*(*int32)(unsafe.Add(a, uint32(ab)+3820)) = o
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ad + 3936
	aS = *(*int32)(unsafe.Add(a, uint32(ad)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aS
	*(*int32)(unsafe.Add(a, uint32(aS))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+3940)) = ac
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ae + 3816
	aT = *(*int32)(unsafe.Add(a, uint32(ae)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aT
	*(*int32)(unsafe.Add(a, uint32(aT))) = o
	*(*int32)(unsafe.Add(a, uint32(ae)+3820)) = o
	goto E
F:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+224))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	k = Y
	goto a
G:
	if C&16 != 0 {
		y = ag
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(ah+16))) = C&4294967278 | -541165879280
	m.StepsLeft = c - 1
	cw = Fn1950(m, l0, l, Z, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	y = cw
	goto d
L:
	aY = l2 + 16
	goto M
N:
	a1 = 8637704
	goto O
P:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if cK < 2 {
		A = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = -523986010112
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 224
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cL
	aj = b + 232
	ak = 0
	cM = m.G0
	j = cM - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l0 + 12
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cN
	m.StepsLeft = c - 1
	cO = Fn6741(m, l0, aj)
	a = m.M
	c = m.StepsLeft
	if cO == ak {
		ap = ak
		goto m
	}
	p = l0 + 1128
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if p == cP {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cQ
	am = l0 + 1104
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if am == cR {
		goto ab
	}
ac:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if p == cS {
		goto ad
	}
ae:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = a5
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if cT == a5 {
		ap = 1
		goto m
	}
	m.StepsLeft = c - 1
	cU = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	ap = cU
m:
	cV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	m.G0 = j + 16
	if ap == 0 {
		goto af
	}
	cZ = m.G0
	f = cZ - 96
	m.G0 = f
	aq = 1
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int64)(unsafe.Add(a, uint32(ar+16)))
	if base.I32_wrap_i64(D)&aq != 0 {
		z = aq
		goto g
	}
	if base.B2i32(D&8 == 0) == 0 {
		goto ag
	}
	a6 = 32
	du = *(*int64)(unsafe.Add(a, uint32(ar+a6)))
	a7 = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a7
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = du
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = c1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a7
	au = -523986010112
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f + 24
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f + 60
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = au
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = l0 + 56
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = f + 88
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = c2
	dv = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = dv
	m.StepsLeft = c - 1
	c3 = Fn5157(m, l0, f+a6, 8637704, f+40, f+16, a8)
	a = m.M
	c = m.StepsLeft
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	z = c3
g:
	m.G0 = f + 96
	da = *(*int32)(unsafe.Add(a, uint32(b)+224))
	db = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	if z == 0 {
		A = r
		goto e
	}
	goto Q
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = al + 3816
	a2 = *(*int32)(unsafe.Add(a, uint32(al)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = a2
	*(*int32)(unsafe.Add(a, uint32(a2))) = p
	*(*int32)(unsafe.Add(a, uint32(al)+3820)) = p
	goto aa
ab:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	an = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = an + 3936
	a3 = *(*int32)(unsafe.Add(a, uint32(an)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = a3
	*(*int32)(unsafe.Add(a, uint32(a3))) = am
	*(*int32)(unsafe.Add(a, uint32(an)+3940)) = am
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ao + 3816
	a4 = *(*int32)(unsafe.Add(a, uint32(ao)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = a4
	*(*int32)(unsafe.Add(a, uint32(a4))) = p
	*(*int32)(unsafe.Add(a, uint32(ao)+3820)) = p
	goto ae
af:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+224))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY
	A = r
	goto e
ag:
	if D&16 != 0 {
		z = aq
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(ar+16))) = D&4294967278 | -541165879280
	m.StepsLeft = c - 1
	c0 = Fn1950(m, l0, l, aj, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	z = c0
	goto g
H:
	m.StepsLeft = c - 1
	Fn1062(m, a9)
	a = m.M
	c = m.StepsLeft
	goto I
J:
	m.StepsLeft = c - 1
	Fn1062(m, ba)
	a = m.M
	c = m.StepsLeft
	goto K
}
func Fn7339(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, T, U, g, V, W, aO, w, aP, aQ, aR, G, H, X, Y int32
	var Z, I, aa, aS, ab, ac, ad, J, aT, aU, aV, ae, af, ag, ah, K int32
	var L, aW, aX, aY, N, aZ, a0, x, ai, aj, a1, y, a2, O, a3, P int32
	var ak, al, h, a4, d, z, a5, l, am, an, n, A, a6, o, ao, ap int32
	var aq, p, B, a7, q, ar, as, r, C, a8, s, at, au, av, t, D int32
	var a9, u, aw, ax, ay, v, E, ba, Q, az, bb, f, aA, aB, bc, aC int32
	var bd, aD, aE, aF, be, i, R, aG, j, aH, F, bf, S, aI, aJ, c int32
	var bg, aK, bh, aL, bi, aM, aN int64
	_, _, _, _, _, _, _ = a5, a6, a7, a8, a9, ba, bf
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k == e {
		O = e
		goto d
	}
	T = k & 3
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 4 <= uint32(k) {
		goto f
	}
	X = e
	Y = e
g:
	Z = T
	I = U + Y<<2
	aa = X
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	ab = 1
	ac = aS&ab + aa
	ad = Z - ab
	if ad != 0 {
		Z = ad
		I = I + 4
		aa = ac
		goto h
	}
	J = ac
i:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if uint32(J) <= uint32(aT) {
		af = k
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.StepsLeft = b - 1
	aV = Fn11123(m, l0+180, J-aU, 16)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ae != 0 {
		af = ae
		goto e
	}
	O = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = 0
	if l1 == 2 {
		goto j
	}
	h = e
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(a4)+24)))
	aK = bg * 36
	if base.B2i32(int64(uint64(aK)>>32) == 0) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = h
	d = 0
	z = h + base.I32_wrap_i64(aK)
	a5 = base.B2i32(uint32(z) < uint32(h))
	if uint32(z) < uint32(h) {
		c = d
		goto a
	}
	if uint32(z) < uint32(h) {
		goto l
	}
	l = z
m:
	if 2147483472 < uint32(l) {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = l
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	aL = bh * 20
	if base.I32_wrap_i64(int64(uint64(aL)>>32)) != 0 {
		c = d
		goto a
	}
	am = l & 3
	if am != 0 {
		goto n
	}
	an = 0
o:
	n = l + an
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = n
	A = n + base.I32_wrap_i64(aL)
	a6 = base.B2i32(uint32(A) < uint32(n))
	if uint32(A) < uint32(n) {
		c = d
		goto a
	}
	if uint32(A) < uint32(n) {
		goto p
	}
	o = A
q:
	if 2147483472 < uint32(o) {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = o
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if 1073741823 < uint32(ao) {
		c = d
		goto a
	}
	ap = o & 3
	if ap != 0 {
		goto r
	}
	aq = 0
s:
	p = o + aq
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = p
	B = p + ao<<2
	a7 = base.B2i32(uint32(B) < uint32(p))
	if uint32(B) < uint32(p) {
		c = d
		goto a
	}
	if uint32(B) < uint32(p) {
		goto t
	}
	q = B
u:
	if 2147483472 < uint32(q) {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = q
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+68)))
	aM = bi * 20
	if base.I32_wrap_i64(int64(uint64(aM)>>32)) != 0 {
		c = d
		goto a
	}
	ar = q & 3
	if ar != 0 {
		goto v
	}
	as = 0
w:
	r = q + as
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = r
	C = r + base.I32_wrap_i64(aM)
	a8 = base.B2i32(uint32(C) < uint32(r))
	if uint32(C) < uint32(r) {
		c = d
		goto a
	}
	if uint32(C) < uint32(r) {
		goto x
	}
	s = C
y:
	if 2147483472 < uint32(s) {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = s
	at = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 268435455 < uint32(at) {
		c = d
		goto a
	}
	au = s & 7
	if au != 0 {
		goto z
	}
	av = 0
A:
	t = s + av
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = t
	D = t + at<<4
	a9 = base.B2i32(uint32(D) < uint32(t))
	if uint32(D) < uint32(t) {
		c = d
		goto a
	}
	if uint32(D) < uint32(t) {
		goto B
	}
	u = D
C:
	if 2147483472 < uint32(u) {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = u
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if 1073741823 < uint32(aw) {
		c = d
		goto a
	}
	ax = u & 3
	if ax != 0 {
		goto D
	}
	ay = 0
E:
	v = u + ay
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = v
	E = v + aw<<2
	ba = base.B2i32(uint32(E) < uint32(v))
	if uint32(E) < uint32(v) {
		goto b
	}
	if uint32(E) < uint32(v) {
		goto F
	}
	Q = E
G:
	if 2147483472 < uint32(Q) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = Q
	az = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if az == 0 {
		goto H
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	f = bb
	aA = az * 72
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if aB != 1 {
		goto J
	}
K:
	aI = 72
	aJ = aA - aI
	if aJ != 0 {
		f = f + aI
		aA = aJ
		goto I
	}
	c = 1
a:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
f:
	g = U
	V = e
	W = e
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	w = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g+11))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g+15))))
	G = aO&w + V + aP&w + aQ&w + aR&w
	H = W + 4
	if k&-4 != H {
		g = g + 16
		V = G
		W = H
		goto L
	}
	if T == 0 {
		J = G
		goto i
	}
	X = G
	Y = H
	goto g
e:
	ag = 0
	ah = af
	K = ag
	L = ag
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+K)+3)))
	if aX&1 != 0 {
		goto N
	}
	x = ah
O:
	ai = L + 1
	if uint32(ai) < uint32(x) {
		ah = x
		K = K + 4
		L = ai
		goto M
	}
	O = x
	goto d
P:
	aj = 0
	a1 = m.G0
	y = a1 - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	m.StepsLeft = b - 1
	a2 = Fn10873(m, 8584077, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = a2
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	goto P
N:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	N = aY + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = N
	if N == 0 {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	*(*int32)(unsafe.Add(a, uint32(aZ+N<<2-4))) = L
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = a0
	goto O
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = O - a3
	if 1073741823 < uint32(P) {
		goto b
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = ak
	if 536870868 < uint32(P) {
		c = ak
		goto a
	}
	al = P << 2
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = al
	h = al
	goto k
l:
	l = 0
	goto m
n:
	an = 4 - am
	goto o
p:
	o = 0
	goto q
r:
	aq = 4 - ap
	goto s
t:
	q = 0
	goto u
v:
	as = 4 - ar
	goto w
x:
	s = 0
	goto y
z:
	av = 8 - au
	goto A
B:
	u = 0
	goto C
D:
	ay = 4 - ax
	goto E
F:
	Q = 0
	goto G
H:
	m.StepsLeft = b
	return 1
J:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f+60))))
	if bc == 1 {
		goto R
	}
S:
	aD = 0
	aN = *(*int64)(unsafe.Add(a, uint32(f+48)))
	if 238 <= uint64(aN&510) {
		goto T
	}
	aE = aD
U:
	aF = aE & 255
	if 16 < uint32(aF) {
		i = aD
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(aF<<2)+uint32(_consts[38])))
	i = be
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	aG = i - 1
	j = R + (i-R&aG)&aG
	if uint32(j) < uint32(R) {
		goto b
	}
	aH = 0
	F = j + i
	bf = base.B2i32(uint32(F) < uint32(j))
	if uint32(F) < uint32(j) {
		c = aH
		goto a
	}
	if uint32(F) < uint32(j) {
		goto V
	}
	S = F
W:
	if 2147483472 < uint32(S) {
		c = aH
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = S
	*(*int32)(unsafe.Add(a, uint32(f+56))) = j
	goto K
R:
	aC = 4
	if aB == 0 {
		i = aC
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f+61))))
	if bd != 0 {
		i = aC
		goto c
	}
	goto S
T:
	aE = base.I32_wrap_i64(int64(uint64(aN)>>1)) - 111
	goto U
V:
	S = 0
	goto W
}
func Fn7399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, k, d, l, p, e, Z, aa, ab, q, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, t, u, v, ap, n, r, f, aq, ar int32
	var as, at, s, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var w, x, y, o, aH, aI, aJ, z, aK, bs, bt, bu, aL, bv, aM, R int32
	var aN, A, aO, bw, bx, by, aP, bz, aQ, aR, B, aS, bA, bB, bC, aT int32
	var bD, aU, bE, S, aV, C, T, aW, bF, aX, bG, aY, g, bH, h, aZ int32
	var D, bI, a0, bJ, bK, bL, bM, bN, bO, a1, a2, bP, bQ, E, a3, bR int32
	var bS, bT, a4, bU, F, a5, bV, i, a6, G, bW, a7, bX, bY, bZ, b0 int32
	var b1, b2, a8, a9, b3, b4, H, ba, b5, b6, b7, bb, b8, I, bc, b9 int32
	var j, bd, J, ca, be, cb, cc, cd, ce, cf, cg, bf, bg, ch, ci, K int32
	var bh, cj, ck, cl, bi, cm, L, bj, c, cn, N, co, cp, O, cq int32
	var bk, bl, bm, bn, P, bo, Q, U, cr, V, bp, cs, W, bq, ct, X int64
	var br int64
	Y = 0
	k = m.G0
	d = k + -64
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if p == e {
		c = Y
		goto a
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	aa = e + 1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aa
	ab = Z & 255
	if 0 <= Z {
		goto n
	}
	q = 0
	if aa == p {
		c = q
		goto a
	}
	ac = ab & 127
	ad = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	ae = e + 2
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ae
	af = ad & 255
	if 0 <= ad {
		goto o
	}
	if p == ae {
		c = q
		goto a
	}
	ag = af<<7&16256 | ac
	ah = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	ai = e + 3
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ai
	aj = ah & 255
	if 0 <= ah {
		goto p
	}
	if p == ai {
		c = q
		goto a
	}
	ak = aj<<14&2080768 | ag
	al = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	am = e + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = am
	an = al & 255
	if 0 <= al {
		goto q
	}
	if p == am {
		c = q
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e + 5
	if 15 < uint32(ao) {
		c = q
		goto a
	}
	ap = an<<21&266338304 | ao<<28 | ak
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ap
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if r == f {
		goto s
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	ar = f + 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ar
	as = aq & 255
	at = 0
	if at <= aq {
		goto t
	}
	s = 0
	if ar == r {
		c = s
		goto a
	}
	au = as & 127
	av = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	aw = f + 2
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aw
	ax = av & 255
	if 0 <= av {
		goto u
	}
	if r == aw {
		c = s
		goto a
	}
	ay = ax<<7&16256 | au
	az = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	aA = f + 3
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aA
	aB = az & 255
	if 0 <= az {
		goto v
	}
	if r == aA {
		c = s
		goto a
	}
	aC = aB<<14&2080768 | ay
	aD = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	aE = f + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aE
	aF = aD & 255
	if 0 <= aD {
		goto w
	}
	if r == aE {
		c = s
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f + 5
	if 15 < uint32(aG) {
		c = s
		goto a
	}
	o = aF<<21&266338304 | aG<<28 | aC
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	if l1 != 0 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(R)+52))
	if base.B2i32(uint32(aM) < uint32(aN))&base.B2i32(uint32(o) < uint32(aN)) == 0 {
		goto z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(R)+48))
	aR = 112
	bk = *(*int64)(unsafe.Add(a, uint32(aQ+o*aR)+40))
	bl = *(*int64)(unsafe.Add(a, uint32(aQ+aM*aR)+40))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aS == 0 {
		goto A
	}
	aT = aS
B:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bl
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = bk
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bk
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bl
	m.StepsLeft = b - 1
	bD = Fn7388(m, B, R, aT, k+-24, k+-32)
	a = m.M
	b = m.StepsLeft
	if bD != 0 {
		goto C
	}
	c = 0
a:
	m.G0 = d - -64
	m.StepsLeft = b
	return c
D:
	cp = m.G0
	O = cp - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(O))) = T
	m.StepsLeft = b - 1
	cq = Fn10873(m, 8584077, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = cq
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cn = m.G0
	N = cn - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(N))) = S
	m.StepsLeft = b - 1
	co = Fn10873(m, 8584077, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = co
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ap = int32(int64(u<<(uint(t)%32)) | int64(v))
	goto r
n:
	t = 0
	u = ab
	v = Y
	goto b
o:
	t = 7
	u = af
	v = ac
	goto b
p:
	t = 14
	u = aj
	v = ag
	goto b
q:
	t = 21
	u = an
	v = ak
	goto b
s:
	c = 0
	goto a
c:
	o = int32(int64(x<<(uint(w)%32)) | int64(y))
	goto x
t:
	w = 0
	x = as
	y = at
	goto c
u:
	w = 7
	x = ax
	y = au
	goto c
v:
	w = 14
	x = aB
	y = ay
	goto c
w:
	w = 21
	x = aF
	y = aC
	goto c
j:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 510
	bo = 254
	if bG == 1 {
		goto F
	}
	Q = bo
G:
	if P != 252 {
		goto H
	}
	U = Q
I:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = U
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = U
	aY = 0
	g = k + -8
	bH = m.G0
	h = bH - 32
	m.G0 = h
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if aZ != 0 {
		goto J
	}
k:
	a5 = 0
	m.StepsLeft = b - 1
	Fn10874(m, a5, a5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(aV)+52))
	if uint32(C) <= uint32(S) {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(C) <= uint32(T) {
		goto D
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+48))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aW+S*112))))
	if bF == 1 {
		goto K
	}
	bn = 254
L:
	P = bn
	aX = aW + T*112
	goto j
M:
	aU = *(*int32)(unsafe.Add(a, uint32(aH)+64))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aU+aJ*48))))
	if bE == 1 {
		goto N
	}
	bm = 254
O:
	P = bm
	aX = aU + o*48
	goto j
y:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+68))
	if uint32(o) < uint32(aI) {
		goto P
	}
Q:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aK != 0 {
		goto R
	}
	bs = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	aL = bs + bt - bu
S:
	m.StepsLeft = b - 1
	bv = Fn7050(m, z, aL, 8396536)
	a = m.M
	b = m.StepsLeft
	c = bv
	goto a
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(aJ) < uint32(aI) {
		goto M
	}
	goto Q
R:
	aL = aK
	goto S
z:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aO != 0 {
		goto T
	}
	bw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	aP = bw + bx - by
U:
	m.StepsLeft = b - 1
	bz = Fn7050(m, A, aP, 8396589)
	a = m.M
	b = m.StepsLeft
	c = bz
	goto a
T:
	aP = aO
	goto U
A:
	bA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = bA + bB - bC
	goto B
N:
	bm = 252
	goto O
K:
	bn = 252
	goto L
F:
	Q = 252
	goto G
H:
	U = bo
	goto I
V:
	if F == 0 {
		c = aY
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 510
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Q
	bV = m.G0
	i = bV - 32
	m.G0 = i
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if a6 != 0 {
		goto W
	}
l:
	bc = 0
	m.StepsLeft = b - 1
	Fn10874(m, bc, bc)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 32
	goto V
e:
	V = *(*int64)(unsafe.Add(a, uint32(g)))
	if V&510 == 256 {
		F = 1
		goto d
	}
	bp = *(*int64)(unsafe.Add(a, uint32(k+-40)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if a3 == 0 {
		goto X
	}
	a4 = a3
Y:
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bp
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = V
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(h))) = bp
	m.StepsLeft = b - 1
	bU = Fn7388(m, E, bQ, a4, h+8, h)
	a = m.M
	b = m.StepsLeft
	F = bU
	goto d
J:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	a0 = bI + aZ<<4
	bJ = *(*int32)(unsafe.Add(a, uint32(a0-8)))
	if D == bJ {
		goto Z
	}
	if D == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cr = *(*int64)(unsafe.Add(a, uint32(bO+D<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cr
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if a1 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a1 - 1
	goto e
aa:
	if D != 0 {
		goto ab
	}
	a2 = 8485692
ac:
	m.StepsLeft = b - 1
	bP = Fn7124(m, l0, a2)
	a = m.M
	b = m.StepsLeft
	if bP != 0 {
		goto e
	}
	F = 0
	goto d
Z:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(a0-4))))
	if bK != 1 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 256
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bM+1) <= uint32(bL) {
		goto e
	}
	m.StepsLeft = b - 1
	bN = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		goto e
	}
	F = 0
	goto d
ab:
	a2 = 8484990
	goto ac
X:
	bR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(E)))
	a4 = bR + bS - bT
	goto Y
ad:
	if I == 0 {
		c = aY
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 510
	b9 = m.G0
	j = b9 - 32
	m.G0 = j
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if bd != 0 {
		goto ae
	}
m:
	bj = 0
	m.StepsLeft = b - 1
	Fn10874(m, bj, bj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = i + 32
	goto ad
g:
	W = *(*int64)(unsafe.Add(a, uint32(g)))
	if W&510 == 256 {
		I = 1
		goto f
	}
	bq = *(*int64)(unsafe.Add(a, uint32(k+-48)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if ba == 0 {
		goto af
	}
	bb = ba
ag:
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bq
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(i))) = bq
	m.StepsLeft = b - 1
	b8 = Fn7388(m, H, b4, bb, i+8, i)
	a = m.M
	b = m.StepsLeft
	I = b8
	goto f
W:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	a7 = bW + a6<<4
	bX = *(*int32)(unsafe.Add(a, uint32(a7-8)))
	if G == bX {
		goto ah
	}
	if G == 0 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cs = *(*int64)(unsafe.Add(a, uint32(b2+G<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cs
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if a8 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a8 - 1
	goto g
ai:
	if G != 0 {
		goto aj
	}
	a9 = 8485692
ak:
	m.StepsLeft = b - 1
	b3 = Fn7124(m, l0, a9)
	a = m.M
	b = m.StepsLeft
	if b3 != 0 {
		goto g
	}
	I = 0
	goto f
ah:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(a7-4))))
	if bY != 1 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 256
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(b0+1) <= uint32(bZ) {
		goto g
	}
	m.StepsLeft = b - 1
	b1 = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if b1 != 0 {
		goto g
	}
	I = 0
	goto f
aj:
	a9 = 8484990
	goto ak
af:
	b5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	bb = b5 + b6 - b7
	goto ag
al:
	c = L
	goto a
h:
	m.G0 = j + 32
	goto al
i:
	X = *(*int64)(unsafe.Add(a, uint32(g)))
	if X&510 == 256 {
		L = 1
		goto h
	}
	br = *(*int64)(unsafe.Add(a, uint32(k+-56)))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if bh == 0 {
		goto am
	}
	bi = bh
an:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = br
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(j))) = br
	m.StepsLeft = b - 1
	cm = Fn7388(m, K, ci, bi, j+8, j)
	a = m.M
	b = m.StepsLeft
	L = cm
	goto h
ae:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	be = ca + bd<<4
	cb = *(*int32)(unsafe.Add(a, uint32(be-8)))
	if J == cb {
		goto ao
	}
	if J == 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ct = *(*int64)(unsafe.Add(a, uint32(cg+J<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ct
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bf == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bf - 1
	goto i
ap:
	if J != 0 {
		goto aq
	}
	bg = 8485692
ar:
	m.StepsLeft = b - 1
	ch = Fn7124(m, l0, bg)
	a = m.M
	b = m.StepsLeft
	if ch != 0 {
		goto i
	}
	L = 0
	goto h
ao:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(be-4))))
	if cc != 1 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 256
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ce+1) <= uint32(cd) {
		goto i
	}
	m.StepsLeft = b - 1
	cf = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if cf != 0 {
		goto i
	}
	L = 0
	goto h
aq:
	bg = 8484990
	goto ar
am:
	cj = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(K)))
	bi = cj + ck - cl
	goto an
}
func Fn7809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ct, c, k, cu, d, au, V, r, G, av, W, X, cv, aw, ax, ay int32
	var az, aA, cw, cx, s, aB, aC, aD, cy, cz, aE, Y, cA, aF, t, cB int32
	var e, aG, Z, u, H, aH, aa, ab, cC, aI, aJ, aK, aL, aM, cD, cE int32
	var v, aN, aO, aP, cF, cG, aQ, ac, cH, aR, w, aS, cI, f, aT, ad int32
	var x, I, aU, ae, af, cJ, aV, aW, aX, aY, aZ, cK, cL, y, a0, a1 int32
	var a2, cM, cN, a3, ag, cO, a4, z, a5, ah, cP, cQ, cR, l, a6, i int32
	var a7, J, a8, K, L, cS, n, a9, ai, cT, N, aj, ba, bb, bc, cU int32
	var cV, bd, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, be, g, c6, c7 int32
	var bf, O, bg, c8, c9, da, bh, bi, db, bj, dc, bk, dd, ak, de, bl int32
	var bm, df, p, j, bn, dg, dh, di, bo, bp, dj, bq, dk, br, dl, al int32
	var dm, bs, dn, do, dp, dq, bt, bu, bv, am, A, B, C, D, an, bw int32
	var ao, ap, dr, E, ds, q, dt, du, bx, by, bz, dv, bA, bB, bC, bD int32
	var dw, bE, bF, aq, dx, bG, bH, bI, bJ, bK, ar, dy, bL, dz, bM, bN int32
	var dA, P, dB, bO, as, dC, bP, dD, dE, Q, dF, bQ, dG, dH, F, dI int32
	var bR, dJ, dK, R, S, bS, dL, bT, bU, dM, bV, h int32
	var dN, dO, bW, bX, bY, dP, dQ, bZ, b0, b1, b2, dR, dS, dT, dU, dV int64
	var dW, dX, b3, b4, b5, dY, dZ, b6, b7, b8, b9, d0, d1, d2, d3, d4 int64
	var ca, cb, cc, d5, d6, cd, ce, cf, cg, d7, d8, d9, T, ea, ch, ci int64
	var cj, eb, ck, cl, cm, ec, ed, ee, cn, co, at, cp, ef, U, cq, cr int64
	var eg, cs, eh int64
	var o float64
	ct = m.G0
	c = ct - 80
	m.G0 = c
	k = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if k == 0 {
		goto y
	}
	dU = *(*int64)(unsafe.Add(a, uint32(l3)))
	dV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dU|dV == 0 {
		goto z
	}
	if 15 < uint32(k) {
		goto r
	}
	aS = int32(1) << (uint(k) % 32)
	if aS&24444 == 0 {
		goto A
	}
	a5 = 2
	ah = *(*int32)(unsafe.Add(a, uint32(k<<(uint(a5)%32))+uint32(_consts[39])))
	cP = *(*int32)(unsafe.Add(a, uint32(ah<<(uint(a5)%32))+uint32(_consts[40])))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[41]))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[42]))))
	m.StepsLeft = b - 1
	l = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return h
b:
	R = 1
	S = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uint32(S+271820) < 547580 {
		h = R
		goto a
	}
	if S < 0 {
		goto C
	}
	if S != 275760 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if bT == 9 {
		goto D
	}
	bU = base.B2i32(bT < 10)
E:
	if bU != 0 {
		h = R
		goto a
	}
d:
	bV = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 753, bV, 1)
	a = m.M
	b = m.StepsLeft
	h = bV
	goto a
y:
	cu = m.G0
	d = cu - 32
	m.G0 = d
	dN = int64(*(*int32)(unsafe.Add(a, uint32(l2)+4)))
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bW = dN + dO - 1
	bX = 12
	bY = base.I64_div_s(bW, bX)
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	dQ = int64(*(*int32)(unsafe.Add(a, uint32(l2))))
	bZ = bW - bY*bX
	b0 = bZ >> 63
	b1 = bY + (dP + dQ) + b0
	if 4294967296 <= uint64(b1+2147483648) {
		goto F
	}
	V = base.I32_wrap_i64(bZ) + base.I32_wrap_i64(b0)&12 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	r = base.I32_wrap_i64(b1)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	if l4 == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	cw = Fn7814(m, l0, d+4)
	a = m.M
	b = m.StepsLeft
	if cw == 0 {
		goto H
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cx
	b2 = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b2
	s = base.I32_wrap_i64(b2)
I:
	if uint32(s+271820) < 547580 {
		goto e
	}
	if s < 0 {
		goto J
	}
	if s != 275760 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aC == 9 {
		goto K
	}
	aD = base.B2i32(aC < 10)
L:
	if aD != 0 {
		goto e
	}
f:
	aF = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 753, aF)
	a = m.M
	b = m.StepsLeft
	t = aF
g:
	m.G0 = d + 32
	if t != 0 {
		goto b
	}
	h = 0
	goto a
F:
	au = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 753, au)
	a = m.M
	b = m.StepsLeft
	t = au
	goto g
e:
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aE
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = b - 1
	Y = Fn7813(m, l0, d+16, dR+dS*7, d+4)
	a = m.M
	b = m.StepsLeft
	if Y == aE {
		t = Y
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = cA
	dT = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(l5))) = dT
	t = Y
	goto g
K:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if 14 <= cz {
		goto f
	}
	goto e
H:
	t = 0
	goto g
G:
	av = 1
	if V <= av {
		goto M
	}
	W = V
N:
	if 12 <= W {
		goto O
	}
	X = W
P:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	cv = base.I32_rem_s(r, int32(100))
	if cv != 0 {
		goto Q
	}
	aw = 15
R:
	if aw&r != 0 {
		goto S
	}
	ax = 25534637
T:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+X))))
	if G < ay {
		goto U
	}
	az = ay
V:
	if G <= 0 {
		goto W
	}
	aA = az
X:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aA
	s = r
	goto I
M:
	W = av
	goto N
O:
	X = 12
	goto P
Q:
	aw = 3
	goto R
S:
	ax = 25534624
	goto T
U:
	az = G
	goto V
W:
	aA = 1
	goto X
Y:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cy <= 18 {
		goto f
	}
	goto e
J:
	if s != -271821 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aB == 4 {
		goto Y
	}
	aD = base.B2i32(3 < aB)
	goto L
z:
	cB = m.G0
	e = cB - 32
	m.G0 = e
	dW = int64(*(*int32)(unsafe.Add(a, uint32(l2)+4)))
	dX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b3 = dW + dX - 1
	b4 = 12
	b5 = base.I64_div_s(b3, b4)
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	dZ = int64(*(*int32)(unsafe.Add(a, uint32(l2))))
	b6 = b3 - b5*b4
	b7 = b6 >> 63
	b8 = b5 + (dY + dZ) + b7
	if 4294967296 <= uint64(b8+2147483648) {
		goto Z
	}
	Z = base.I32_wrap_i64(b6) + base.I32_wrap_i64(b7)&12 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Z
	u = base.I32_wrap_i64(b8)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	if l4 == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	cD = Fn7814(m, l0, e+4)
	a = m.M
	b = m.StepsLeft
	if cD == 0 {
		goto ab
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cE
	b9 = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b9
	v = base.I32_wrap_i64(b9)
ac:
	if uint32(v+271820) < 547580 {
		goto h
	}
	if v < 0 {
		goto ad
	}
	if v != 275760 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aO == 9 {
		goto ae
	}
	aP = base.B2i32(aO < 10)
af:
	if aP != 0 {
		goto h
	}
i:
	aR = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 753, aR)
	a = m.M
	b = m.StepsLeft
	w = aR
j:
	m.G0 = e + 32
	if w != 0 {
		goto b
	}
	h = 0
	goto a
Z:
	aG = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 753, aG)
	a = m.M
	b = m.StepsLeft
	w = aG
	goto j
h:
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aQ
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	m.StepsLeft = b - 1
	ac = Fn7813(m, l0, e+16, d0+d1*7, e+4)
	a = m.M
	b = m.StepsLeft
	if ac == aQ {
		w = ac
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = cH
	d2 = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(l5))) = d2
	w = ac
	goto j
ae:
	cG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if 14 <= cG {
		goto i
	}
	goto h
ab:
	w = 0
	goto j
aa:
	aH = 1
	if Z <= aH {
		goto ag
	}
	aa = Z
ah:
	if 12 <= aa {
		goto ai
	}
	ab = aa
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	cC = base.I32_rem_s(u, int32(100))
	if cC != 0 {
		goto ak
	}
	aI = 15
al:
	if aI&u != 0 {
		goto am
	}
	aJ = 25534637
an:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+ab))))
	if H < aK {
		goto ao
	}
	aL = aK
ap:
	if H <= 0 {
		goto aq
	}
	aM = aL
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aM
	v = u
	goto ac
ag:
	aa = aH
	goto ah
ai:
	ab = 12
	goto aj
ak:
	aI = 3
	goto al
am:
	aJ = 25534624
	goto an
ao:
	aL = H
	goto ap
aq:
	aM = 1
	goto ar
as:
	cF = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cF <= 18 {
		goto i
	}
	goto h
ad:
	if v != -271821 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aN == 4 {
		goto as
	}
	aP = base.B2i32(3 < aN)
	goto af
k:
	if i != 0 {
		goto at
	}
	if F != 0 {
		goto b
	}
	h = 0
	goto a
l:
	dF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bQ = 1
	dG = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dF))), base.Ui32(bQ)))
	if dG == bQ {
		goto au
	}
av:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	F = Q
	goto k
q:
	dC = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bP = 1
	dD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dC))), base.Ui32(bP)))
	if dD == bP {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	Q = as
	goto l
c:
	bO = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 753, bO, 1)
	a = m.M
	b = m.StepsLeft
	as = bO
	goto q
m:
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	ee = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	ao = c + 48
	cn = ed + ee*7
	ap = c + 24
	dr = m.G0
	E = dr - 16
	m.G0 = E
	ds = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	q = *(*int32)(unsafe.Add(a, uint32(ao)))
	dt = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	du = base.I32_rem_s(q, int32(100))
	if du != 0 {
		goto ay
	}
	bx = 15
az:
	if bx&q != 0 {
		goto aA
	}
	by = 25534708
aB:
	bz = 4
	dv = *(*int32)(unsafe.Add(a, uint32(dt<<2+by-bz)))
	bA = q - 1601
	bB = 400
	bC = base.I32_div_s(bA, bB)
	bD = q - 1901
	dw = base.I32_div_s(bD, int32(-100))
	bE = q - 1969
	bF = base.I32_div_s(bE, bz)
	aq = 31
	dx = base.I32_rem_s(bD, int32(100))
	co = base.I64_extend_i32_s(ds + (q*365 + dv + bC + dw + bF) + (bA-bC*bB)>>(uint(aq)%32) + int32(uint32(dx)>>(uint(aq)%32)) + (bE-bF<<2)>>(uint(aq)%32) - 719051)
	at = co + cn
	cp = 0
	m.StepsLeft = b - 1
	Fn580(m, E, at, at>>63, 86400000, cp)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(cn < cp)^base.B2i32(at < co) != 0 {
		goto s
	}
	ef = *(*int64)(unsafe.Add(a, uint32(E)+8))
	U = *(*int64)(unsafe.Add(a, uint32(E)))
	if ef != U>>63 {
		goto s
	}
	cq = 1000
	cr = base.I64_div_s(U, cq)
	if uint64(cr+(U-cr*cq)>>63+8640000086400) < 17280000172800 {
		goto aC
	}
s:
	bG = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 753, bG)
	a = m.M
	b = m.StepsLeft
	P = bG
aD:
	m.G0 = E + 16
	if P == 0 {
		as = P
		goto q
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = dB
	eh = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l5))) = eh
	as = P
	goto q
aE:
	if 14 <= uint32(an) {
		goto c
	}
	goto m
r:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if aS&41090 == 0 {
		goto r
	}
	cI = m.G0
	f = cI - 32
	m.G0 = f
	d3 = int64(*(*int32)(unsafe.Add(a, uint32(l2)+4)))
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ca = d3 + d4 - 1
	cb = 12
	cc = base.I64_div_s(ca, cb)
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	d6 = int64(*(*int32)(unsafe.Add(a, uint32(l2))))
	cd = ca - cc*cb
	ce = cd >> 63
	cf = cc + (d5 + d6) + ce
	if 4294967296 <= uint64(cf+2147483648) {
		goto aF
	}
	ad = base.I32_wrap_i64(cd) + base.I32_wrap_i64(ce)&12 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ad
	x = base.I32_wrap_i64(cf)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	if l4 == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	cK = Fn7814(m, l0, f+4)
	a = m.M
	b = m.StepsLeft
	if cK == 0 {
		goto aH
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cL
	cg = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cg
	y = base.I32_wrap_i64(cg)
aI:
	if uint32(y+271820) < 547580 {
		goto n
	}
	if y < 0 {
		goto aJ
	}
	if y != 275760 {
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if a1 == 9 {
		goto aK
	}
	a2 = base.B2i32(a1 < 10)
aL:
	if a2 != 0 {
		goto n
	}
o:
	a4 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 753, a4)
	a = m.M
	b = m.StepsLeft
	z = a4
p:
	m.G0 = f + 32
	if z != 0 {
		goto b
	}
	h = 0
	goto a
aF:
	aT = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 753, aT)
	a = m.M
	b = m.StepsLeft
	z = aT
	goto p
n:
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a3
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 0
	m.StepsLeft = b - 1
	ag = Fn7813(m, l0, f+16, d7+d8*7, f+4)
	a = m.M
	b = m.StepsLeft
	if ag == a3 {
		z = ag
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = cO
	d9 = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(l5))) = d9
	z = ag
	goto p
aK:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if 14 <= cN {
		goto o
	}
	goto n
aH:
	z = 0
	goto p
aG:
	aU = 1
	if ad <= aU {
		goto aM
	}
	ae = ad
aN:
	if 12 <= ae {
		goto aO
	}
	af = ae
aP:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	cJ = base.I32_rem_s(x, int32(100))
	if cJ != 0 {
		goto aQ
	}
	aV = 15
aR:
	if aV&x != 0 {
		goto aS
	}
	aW = 25534637
aT:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+af))))
	if I < aX {
		goto aU
	}
	aY = aX
aV:
	if I <= 0 {
		goto aW
	}
	aZ = aY
aX:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aZ
	y = x
	goto aI
aM:
	ae = aU
	goto aN
aO:
	af = 12
	goto aP
aQ:
	aV = 3
	goto aR
aS:
	aW = 25534624
	goto aT
aU:
	aY = I
	goto aV
aW:
	aZ = 1
	goto aX
aY:
	cM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if cM <= 18 {
		goto o
	}
	goto n
aJ:
	if y != -271821 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if a0 == 4 {
		goto aY
	}
	a2 = base.B2i32(3 < a0)
	goto aL
aZ:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	a8 = J >> 31
	if 300001 <= uint32(J^a8-a8) {
		goto a0
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b - 1
	Fn362(m, c+48, J, c3, c4, i)
	a = m.M
	b = m.StepsLeft
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if c5 == 0 {
		goto a1
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if g == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	if int32(1)<<(uint(k)%32)&32488 != 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	df = Fn11149(m, g, 24)
	a = m.M
	b = m.StepsLeft
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	j = c + 48
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 53
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 54
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 4
	m.StepsLeft = b - 1
	Fn363(m, g, j)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+1)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+2)))
	di = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+8)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bp != dj {
		goto t
	}
	bq = 9
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bo+bq))))
	br = int32(1) << (uint(bp) % 32)
	if br&63669 != 0 {
		al = bq
		goto u
	}
	if br&1610 != 0 {
		goto a4
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if dk != dl {
		goto t
	}
	al = 13
u:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(g+al))))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dm
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = df
	if 3 < uint32(di) {
		goto a5
	}
	bs = 0
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = (dh-48)&255 + bs + (dg-48)&255*10
	m.StepsLeft = b - 1
	dn = Fn7811(m, l0, k, i, j, l3, l4, c+36)
	a = m.M
	b = m.StepsLeft
	if dn == 0 {
		Q = p
		goto l
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bt = dp
	bu = do
	bv = dq
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bv
	am = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = am
	ec = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ec
	m.StepsLeft = b - 1
	A = Fn7812(m, l0, k, i, c+16, bt, bu, l4)
	a = m.M
	b = m.StepsLeft
	if A == am {
		Q = am
		goto l
	}
	m.StepsLeft = b - 1
	B = Fn366(m, A)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = C
	if B != 0 {
		goto a8
	}
a9:
	if uint32(C+271820) < 547580 {
		goto m
	}
	if C < 0 {
		goto ba
	}
	if C != 275760 {
		goto c
	}
	if D == 9 {
		goto aE
	}
	bw = base.B2i32(uint32(D) < 10)
bb:
	if bw != 0 {
		goto m
	}
	goto c
bc:
	a7 = 4
	m.StepsLeft = b - 1
	Fn193(m, a7, a7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cP
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a6
	*(*uint8)(unsafe.Add(a, uint32(l)+9)) = uint8(cR)
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(cQ)
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
	m.StepsLeft = b - 1
	i = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if i == a6 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	goto aZ
a0:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = T
	K = 0
	L = c + 48
	o = base.F64_convert_i32_s(J)
	cS = m.G0
	n = cS - 16
	m.G0 = n
	if base.B2i32(base.F64_ge(o, float64(-2.147483648e+09)) == K)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(o)&9223372036854775807))|(base.B2i32(base.F64_le(o, float64(2.147483647e+09)) == K)|base.F64_ne(o, base.F64_trunc(o))) == K {
		goto bd
	}
	cX = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if cX&1 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	cY = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if cY == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, _consts[43])) = 6
	*(*int64)(unsafe.Add(a, _consts[44])) = 94489280506
	cZ = 101
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(cZ)
	*(*int32)(unsafe.Add(a, _consts[46])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[47])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[48])) = 9
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
v:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L
	m.StepsLeft = b - 1
	Fn10886(m, o, n+4)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c0+c1))) = uint8(c2)
be:
	m.G0 = n + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = 8464644
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, c, 1)
	a = m.M
	b = m.StepsLeft
	F = K
	goto k
bd:
	a9 = c + 79
	ai = base.I32_trunc_sat_f64_s(o)
	if 0 <= ai {
		goto bf
	}
	cT = 45
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cT)
	N = 0 - ai
	aj = c + 49
bg:
	ba = a9 - aj
	if ba <= 9 {
		goto bh
	}
bi:
	m.StepsLeft = b - 1
	cV = Fn622(m, aj, N)
	a = m.M
	b = m.StepsLeft
	bd = cV
bj:
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(cW)
	goto be
bf:
	N = ai
	aj = L
	goto bg
bh:
	bb = 1
	bc = int32(uint32((32-base.I32_clz(N|bb))*1233) >> 12)
	cU = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[50])))
	if ba < bc-base.B2i32(uint32(N) < uint32(cU))+bb {
		bd = a9
		goto bj
	}
	goto bi
a1:
	be = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, be, 1)
	a = m.M
	b = m.StepsLeft
	F = be
	goto k
a2:
	F = 0
	goto k
a3:
	m.StepsLeft = b - 1
	c6 = Fn11149(m, g, 24)
	a = m.M
	b = m.StepsLeft
	c7 = m.G0
	bf = 16
	O = c7 - bf
	m.G0 = O
	bg = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+8)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bg+9))))
	m.StepsLeft = b - 1
	Fn347(m, O+3, c8, c9, g)
	a = m.M
	b = m.StepsLeft
	da = int32(*(*uint8)(unsafe.Add(a, uint32(O)+15)))
	m.G0 = O + bf
	bh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+8)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bi != db {
		goto w
	}
	bj = 9
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bh+bj))))
	bk = int32(1) << (uint(bi) % 32)
	if bk&63669 != 0 {
		ak = bj
		goto x
	}
	if bk&1610 != 0 {
		goto bk
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if dc != dd {
		goto w
	}
	ak = 13
x:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(g+ak))))
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ch = ea + base.I64_extend_i32_u(da) - 1
	bl = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[51])))
	ci = base.I64_extend_i32_u(bl)
	cj = base.I64_div_s(ch, ci)
	eb = *(*int64)(unsafe.Add(a, uint32(l3)))
	ck = ch - ci*cj
	cl = ck >> 63
	cm = cj + (eb + base.I64_extend_i32_s(c6)) + cl
	if uint64(cm+2147483648) <= 4294967295 {
		goto bl
	}
	bm = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 753, bm, 1)
	a = m.M
	b = m.StepsLeft
	Q = bm
	goto l
w:
	m.StepsLeft = b - 1
	Fn197(m, 21525133, 75, 21525204)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	ak = 13
	goto x
bl:
	bt = base.I32_wrap_i64(ck) + base.I32_wrap_i64(cl)&bl + 1
	bu = de
	bv = base.I32_wrap_i64(cm)
	goto a7
t:
	m.StepsLeft = b - 1
	Fn197(m, 21525133, 75, 21525204)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	al = 13
	goto u
a5:
	bs = 13
	goto a6
a8:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto a9
bm:
	if uint32(an) <= 18 {
		goto c
	}
	goto m
ba:
	if C != -271821 {
		goto c
	}
	if D == 4 {
		goto bm
	}
	bw = base.B2i32(3 < uint32(D))
	goto bb
ay:
	bx = 3
	goto az
aA:
	by = 25534656
	goto aB
aC:
	eg = base.I64_div_u_s(U+46387767571200000, int64(86400000))
	bH = 3
	bI = base.I32_wrap_i64(eg)<<2 | bH
	bJ = 146097
	bK = base.I32_div_u_s(bI, bJ)
	cs = base.I64_extend_i32_u(bI-bK*bJ|bH) * 2939745
	ar = base.I32_wrap_i64(cs)
	dy = base.B2i32(3598247879 < uint32(ar))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bK*100 + base.I32_wrap_i64(int64(uint64(cs)>>32)) + dy - 1468000
	bL = 1
	dz = base.I32_div_u_s(ar, int32(11758980))
	bM = dz*2141 + 132377
	if 3598247879 < uint32(ar) {
		goto bn
	}
	bN = bL
bo:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = int32(uint32(bM)>>16) + bN
	dA = base.I32_div_u_s(bM&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = dA + 1
	P = bL
	goto aD
bn:
	bN = -11
	goto bo
aw:
	dE = *(*int32)(unsafe.Add(a, uint32(A)+16))
	m.StepsLeft = b - 1
	Fn349(m, dE)
	a = m.M
	b = m.StepsLeft
	goto ax
au:
	dH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	Fn349(m, dH)
	a = m.M
	b = m.StepsLeft
	goto av
at:
	dI = *(*int32)(unsafe.Add(a, uint32(i)))
	bR = 1
	dJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dI))), base.Ui32(bR)))
	if dJ == bR {
		goto bp
	}
bq:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto b
	}
	h = 0
	goto a
bp:
	dK = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn349(m, dK)
	a = m.M
	b = m.StepsLeft
	goto bq
D:
	dM = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if dM < 14 {
		h = R
		goto a
	}
	goto d
C:
	if S != -271821 {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if bS != 4 {
		goto br
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if dL <= 18 {
		goto d
	}
	h = R
	goto a
br:
	bU = base.B2i32(3 < bS)
	goto E
}
func Fn8030(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.StepsLeft
	b := m.M
	var a9, gy, f, gz, cz, ba, gA, gB, cA, bb, gC, gD, c, gE, aG, H int32
	var X, gF, gG, cB, cC, aH, cD, bc, cE, cF, bd, be, cG, aI, I, gH int32
	var gI, cH, cI, cJ, bf, cK, cL, cM, cN, cO, cP, cQ, bg, aJ, cR, cS int32
	var cT, cU, Y, cV, cW, bh, cX, cY, bi, cZ, bj, gJ int32
	var J, j, Z, q, aK, c0, c1, c2, c3, r, aL, c4, c5, c6, aa, bk int64
	var c7, c8, c9, da, k, aM, aN, db, dc, dd, de, df, dg, dh, di, s int64
	var aO, dj, dk, dl, ab, bl, dm, dn, do, dp, l, aP, aQ, dq, dr, ds int64
	var dt, ac, bm, ad, du, dv, dw, dx, gK, gL, dy, n, ae, dz, dA, dB int64
	var u, bn, dC, K, dD, bo, aR, dE, L, dF, dG, dH, dI, dJ, dK, bp int64
	var af, dL, dM, bq, br, dN, ag, bs, dO, dP, bt, dQ, bu, ah, g, dR int64
	var aS, N, dS, d, dT, dU, dV, dW, dX, aT, bv, ai, dY, dZ, bw, bx int64
	var d0, aj, by, d1, d2, bz, d3, d4, d5, d6, d7, d8, bA, d9, ea, eb int64
	var ec, bB, ak, ed, ee, bC, bD, ef, al, bE, eg, eh, bF, ei, bG, O int64
	var gM, aU, bH, ej, bI, ek, am, el, bJ, bK, em, P, en, eo, ep, eq int64
	var er, bL, an, es, et, bM, eu, ev, ao, bN, ew, ex, ey, bO, aV, ez int64
	var eA, v, Q, eB, ap, bP, eC, eD, aq, eE, eF, eG, aW, eH, eI, eJ int64
	var eK, w, x, y, z, eL, eM, eN, eO, h, bQ, bR, eP, eQ, eR, aX int64
	var bS, eS, aY, bT, bU, bV, eT, eU, gN, gO, eV, o, ar, eW, eX, eY int64
	var A, bW, eZ, R, e0, bX, aZ, e1, S, e2, e3, e4, e5, e6, e7, bY int64
	var as, e8, e9, bZ, b0, fa, at, b1, fb, fc, b2, fd, b3, au, i, fe int64
	var a0, T, ff, e, fg, fh, fi, fj, fk, a1, b4, av, fl, fm, b5, b6 int64
	var fn, aw, b7, fo, fp, b8, fq, fr, fs, ft, fu, fv, b9, fw, fx, fy int64
	var fz, ca, ax, fA, fB, cb, cc, fC, ay, cd, fD, fE, ce, fF, cf, U int64
	var gP, a2, cg, fG, ch, fH, az, fI, ci, cj, fJ, V, fK, fL, fM, fN int64
	var fO, ck, aA, fP, fQ, cl, fR, fS, aB, cm, fT, fU, fV, cn, a3, fW int64
	var fX, B, W, fY, aC, co, fZ, f0, aD, f1, f2, f3, a4, f4, f5, f6 int64
	var f7, C, D, E, F, gQ, gR, gS, cp, f8, f9, cq, cr, aE, ga, cs int64
	var a5, gT, gU, gb, ct, gc, G, gd, cu, ge, cv, gV, t, a6, gf, gg int64
	var gh, aF, cw, gi, gj, gk, gl, p, a7, a8, gm, gn, gp, gW int64
	var gq, gr, gs, gt, gu, gv, cx, gw, gx, cy float64
	_, _, _, _, _ = gz, gB, gE, gF, gH
	a9 = 0
	gy = m.G0
	f = gy - 16
	m.G0 = f
	J = *(*int64)(unsafe.Add(b, uint32(l0)))
	j = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	if J|j == 0 {
		cy = float64(0)
		goto e
	}
	if j != -1 {
		goto p
	}
	if uint64(J) < 18437736874454810625 {
		goto c
	}
q:
	Z = *(*int64)(unsafe.Add(b, uint32(l1)))
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if q != -1 {
		goto r
	}
	if uint64(Z) < 18437736874454810625 {
		goto c
	}
s:
	aK = 0
	gz = base.B2i32(j < aK)
	if j < aK {
		goto t
	}
	c0 = J
u:
	*(*int64)(unsafe.Add(b, uint32(f))) = c0
	c1 = 0
	if J != c1 {
		goto v
	}
	c2 = c1
w:
	if j < aK {
		goto x
	}
	c3 = j
y:
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = c3
	cz = base.I32_wrap_i64(int64(uint64(j) >> 63))
	r = *(*int64)(unsafe.Add(b, uint32(f)))
	aL = *(*int64)(unsafe.Add(b, uint32(f)+8))
	if aL == 0 {
		goto z
	}
	aa = base.I64_clz(aL)
	ba = base.I32_wrap_i64(aa) ^ 63
	if aa != 63 {
		goto A
	}
	bk = 0
B:
	c7 = aa ^ 127
	if 53 <= uint32(ba) {
		goto C
	}
	k = bk | int64(uint64(r)>>(uint(base.I64_extend_i32_u(ba))%64))
	aM = c7
	aN = r << (uint(aa+4294967286) % 64)
f:
	if k&2048 == 0 {
		goto D
	}
	gA = base.B2i32(k&4096|aN != 0)
	if k&4096|aN != 0 {
		goto E
	}
	db = k
F:
	dc = db
	dd = aM + base.I64_extend_i32_u(base.B2i32(18446744073709549567 < uint64(k))&gA)
G:
	if cz != 0 {
		goto H
	}
	de = 0
I:
	gs = base.F64_reinterpret_i64(dd<<52 | de | int64(uint64(dc)>>12) + 4607182418800017408)
J:
	df = 0
	if Z != df {
		goto K
	}
	dg = df
L:
	gB = base.B2i32(q < 0)
	if q < 0 {
		goto M
	}
	dh = q
N:
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = dh
	if q < 0 {
		goto O
	}
	di = Z
P:
	*(*int64)(unsafe.Add(b, uint32(f))) = di
	cA = base.I32_wrap_i64(int64(uint64(q) >> 63))
	s = *(*int64)(unsafe.Add(b, uint32(f)))
	aO = *(*int64)(unsafe.Add(b, uint32(f)+8))
	if aO == 0 {
		goto Q
	}
	ab = base.I64_clz(aO)
	bb = base.I32_wrap_i64(ab) ^ 63
	if ab != 63 {
		goto R
	}
	bl = 0
S:
	dm = ab ^ 127
	if 53 <= uint32(bb) {
		goto T
	}
	l = bl | int64(uint64(s)>>(uint(base.I64_extend_i32_u(bb))%64))
	aP = dm
	aQ = s << (uint(ab+4294967286) % 64)
g:
	if l&2048 == 0 {
		goto U
	}
	gC = base.B2i32(l&4096|aQ != 0)
	if l&4096|aQ != 0 {
		goto V
	}
	dq = l
W:
	dr = dq
	ds = aP + base.I64_extend_i32_u(base.B2i32(18446744073709549567 < uint64(l))&gC)
X:
	if cA != 0 {
		goto Y
	}
	dt = 0
Z:
	gv = base.F64_reinterpret_i64(ds<<52 | dt | int64(uint64(dr)>>12) + 4607182418800017408)
aa:
	cy = base.F64_div(gs, gv)
e:
	m.G0 = f + 16
	m.StepsLeft = a
	return cy
c:
	ac = 0
	gD = m.G0
	c = gD - 96
	m.G0 = c
	bm = *(*int64)(unsafe.Add(b, uint32(l0)))
	ad = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	gE = base.B2i32(ad < ac)
	if ad < ac {
		goto ab
	}
	du = bm
ac:
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = du
	dv = 0
	if bm != dv {
		goto ad
	}
	dw = dv
ae:
	if ad < ac {
		goto af
	}
	dx = ad
ag:
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = dx
	gK = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+56)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(c)+48)) = gL
	aG = c - -64
	H = c + 16
	X = c + 48
	dy = 0
	n = *(*int64)(unsafe.Add(b, uint32(X)+8))
	if n == dy {
		goto ah
	}
	bG = *(*int64)(unsafe.Add(b, uint32(H)))
	O = base.I64_clz(n)
	gG = base.B2i32(O == 0)
	if gG == 0 {
		goto ai
	}
	aU = n
aj:
	bH = *(*int64)(unsafe.Add(b, uint32(H)+8))
	ej = int64(uint64(bH) >> 1)
	if uint64(ej) < uint64(aU) {
		goto ak
	}
	bO = -1
al:
	aV = 0
	if O == 0 {
		goto am
	}
	ez = int64(uint64(bO) >> (uint(64-O) % 64))
an:
	eA = ez<<1 | int64(uint64(bO<<(uint(O)%64))>>63)
	v = eA - base.I64_extend_i32_u(base.B2i32(eA != 0))
	Q = *(*int64)(unsafe.Add(b, uint32(X)))
	eB = v * Q
	ap = bG - eB
	bP = 4294967295
	eC = v & bP
	eD = Q & bP
	aq = 32
	eE = int64(uint64(v) >> (uint(aq) % 64))
	eF = int64(uint64(eC*eD)>>(uint(aq)%64)) + eD*eE
	eG = int64(uint64(Q) >> (uint(aq) % 64))
	aW = bH - base.I64_extend_i32_u(base.B2i32(uint64(bG) < uint64(eB))) - (int64(uint64(eF)>>(uint(aq)%64)) + (eE*eG + v*n) + int64(uint64(eC*eG+eF&bP)>>(uint(aq)%64)))
	if n != aW {
		goto ao
	}
	if uint64(Q) <= uint64(ap) {
		goto h
	}
	w = n
	x = ap
	y = v
	z = aV
a:
	*(*int64)(unsafe.Add(b, uint32(aG)+24)) = w
	*(*int64)(unsafe.Add(b, uint32(aG)+16)) = x
	*(*int64)(unsafe.Add(b, uint32(aG)+8)) = z
	*(*int64)(unsafe.Add(b, uint32(aG))) = y
	eL = *(*int64)(unsafe.Add(b, uint32(c)+80))
	eM = *(*int64)(unsafe.Add(b, uint32(c)+88))
	cB = base.B2i32(eL|eM == 0)
	if cB == 0 {
		goto ap
	}
	cZ = c - -64
	t = *(*int64)(unsafe.Add(b, uint32(cZ)))
	a6 = *(*int64)(unsafe.Add(b, uint32(cZ)+8))
	if a6 == 0 {
		goto aq
	}
	aF = base.I64_clz(a6)
	bj = base.I32_wrap_i64(aF) ^ 63
	if aF != 63 {
		goto ar
	}
	cw = 0
as:
	gi = aF ^ 127
	if 53 <= uint32(bj) {
		goto at
	}
	p = cw | int64(uint64(t)>>(uint(base.I64_extend_i32_u(bj))%64))
	a7 = gi
	a8 = t << (uint(aF+4294967286) % 64)
i:
	if p&2048 == 0 {
		goto au
	}
	gJ = base.B2i32(p&4096|a8 != 0)
	if p&4096|a8 != 0 {
		goto av
	}
	gm = p
aw:
	gn = gm
	gp = a7 + base.I64_extend_i32_u(base.B2i32(18446744073709549567 < uint64(p))&gJ)
ax:
	cx = base.F64_reinterpret_i64(gp<<52 | 0 | int64(uint64(gn)>>12) + 4607182418800017408)
ay:
	gW = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	if gW < 0 {
		goto az
	}
	gw = cx
aA:
	gx = gw
aB:
	m.G0 = c + 96
	cy = gx
	goto e
p:
	if 9007199254740991 < uint64(J) {
		goto c
	}
	if j == 0 {
		goto q
	}
	goto c
r:
	if base.B2i32(q != 0)|base.B2i32(9007199254740992 <= uint64(Z)) != 0 {
		goto c
	}
	goto s
t:
	c0 = aK - J
	goto u
v:
	c2 = -1
	goto w
x:
	c3 = c2 - j
	goto y
z:
	if 9007199254740993 <= uint64(r) {
		goto aC
	}
	gq = base.F64_convert_i64_u(r)
	if cz != 0 {
		goto aD
	}
	gr = gq
aE:
	gs = gr
	goto J
aC:
	c4 = base.I64_clz(r)
	c5 = c4 ^ 63
	c6 = -1
	k = r << (uint(64-c5) % 64)
	aM = c5
	aN = r & (c6<<(uint(10-c4)%64) ^ c6)
	goto f
aD:
	gr = base.F64_neg(gq)
	goto aE
A:
	bk = aL << (uint(base.I64_extend_i32_u(64-ba)) % 64)
	goto B
C:
	c8 = -1
	c9 = aL & (c8<<(uint(10-aa)%64) ^ c8)
	if c9 == 0 {
		goto aF
	}
	da = c9
aG:
	k = bk
	aM = c7
	aN = da
	goto f
aF:
	da = r
	goto aG
D:
	dc = k
	dd = aM
	goto G
E:
	db = k + 2048
	goto F
H:
	de = int64(-9223372036854775807 - 1)
	goto I
K:
	dg = -1
	goto L
M:
	dh = dg - q
	goto N
O:
	di = 0 - Z
	goto P
Q:
	if 9007199254740993 <= uint64(s) {
		goto aH
	}
	gt = base.F64_convert_i64_u(s)
	if cA != 0 {
		goto aI
	}
	gu = gt
aJ:
	gv = gu
	goto aa
aH:
	dj = base.I64_clz(s)
	dk = dj ^ 63
	dl = -1
	l = s << (uint(64-dk) % 64)
	aP = dk
	aQ = s & (dl<<(uint(10-dj)%64) ^ dl)
	goto g
aI:
	gu = base.F64_neg(gt)
	goto aJ
R:
	bl = aO << (uint(base.I64_extend_i32_u(64-bb)) % 64)
	goto S
T:
	dn = -1
	do = aO & (dn<<(uint(10-ab)%64) ^ dn)
	if do == 0 {
		goto aK
	}
	dp = do
aL:
	l = bl
	aP = dm
	aQ = dp
	goto g
aK:
	dp = s
	goto aL
U:
	dr = l
	ds = aP
	goto X
V:
	dq = l + 2048
	goto W
Y:
	dt = int64(-9223372036854775807 - 1)
	goto Z
ab:
	du = ac - bm
	goto ac
ad:
	dw = -1
	goto ae
af:
	dx = dw - ad
	goto ag
j:
	eK = 0
	w = eK
	x = eI
	y = eJ
	z = eK
	goto a
ah:
	ae = *(*int64)(unsafe.Add(b, uint32(H)+8))
	if ae == 0 {
		goto aM
	}
	u = *(*int64)(unsafe.Add(b, uint32(X)))
	if uint64(ae) < uint64(u) {
		goto aN
	}
	if u == 0 {
		goto aO
	}
	ah = 0
	g = base.I64_clz(u)
	dR = ah - g
	gF = base.B2i32(g == ah)
	if g == ah {
		goto aP
	}
	aS = int64(uint64(ae) >> (uint(dR) % 64))
aQ:
	N = u << (uint(g) % 64)
	dS = 32
	d = int64(uint64(N) >> (uint(dS) % 64))
	dT = base.I64_div_u_s(aS, d)
	dU = ae << (uint(g) % 64)
	dV = 4294967295
	dW = dU & dV
	dX = int64(uint64(dU) >> (uint(dS) % 64))
	aT = N & dV
	bv = aS - dT*d
	ai = dT
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(ai) <= 4294967295)&base.B2i32(uint64(ai*aT) <= uint64(bv<<32|dX)) == 0 {
		goto aS
	}
	bw = ai
aT:
	bx = aS<<32 | dX - bw*N
	d0 = base.I64_div_u_s(bx, d)
	aj = d0
	by = bx - d0*d
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(aj) <= 4294967295)&base.B2i32(uint64(aj*aT) <= uint64(by<<32|dW)) == 0 {
		goto aV
	}
	bz = aj
aW:
	d3 = 32
	d4 = bz + bw<<(uint(d3)%64)
	d5 = int64(uint64(bx<<(uint(d3)%64)|dW-bz*N) >> (uint(g) % 64))
	if uint64(u) <= uint64(d5) {
		goto aX
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(H)))
	if g == ah {
		goto aY
	}
	d8 = int64(uint64(d7) >> (uint(dR) % 64))
aZ:
	bA = d5<<(uint(g)%64) | d8
	d9 = base.I64_div_u_s(bA, d)
	ea = d7 << (uint(g) % 64)
	eb = ea & 4294967295
	ec = int64(uint64(ea) >> 32)
	bB = bA - d9*d
	ak = d9
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(ak) <= 4294967295)&base.B2i32(uint64(ak*aT) <= uint64(bB<<32|ec)) == 0 {
		goto a1
	}
	bC = ak
a2:
	bD = bA<<32 | ec - bC*N
	ef = base.I64_div_u_s(bD, d)
	al = ef
	bE = bD - ef*d
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(al) <= 4294967295)&base.B2i32(uint64(al*aT) <= uint64(bE<<32|eb)) == 0 {
		goto a4
	}
	bF = al
a5:
	ei = 32
	w = 0
	x = int64(uint64(bD<<(uint(ei)%64)|eb-bF*N) >> (uint(g) % 64))
	y = bF + bC<<(uint(ei)%64)
	z = d4
	goto a
aM:
	dz = *(*int64)(unsafe.Add(b, uint32(H)))
	dA = *(*int64)(unsafe.Add(b, uint32(X)))
	dB = base.I64_div_u_s(dz, dA)
	eI = dz - dB*dA
	eJ = dB
	goto j
aN:
	bn = 0
	dC = *(*int64)(unsafe.Add(b, uint32(H)))
	K = base.I64_clz(u)
	if K == bn {
		goto a6
	}
	dD = int64(uint64(dC) >> (uint(bn-K) % 64))
a7:
	bo = dD | ae<<(uint(K)%64)
	aR = u << (uint(K) % 64)
	dE = 32
	L = int64(uint64(aR) >> (uint(dE) % 64))
	dF = base.I64_div_u_s(bo, L)
	dG = dC << (uint(K) % 64)
	dH = 4294967295
	dI = dG & dH
	dJ = int64(uint64(dG) >> (uint(dE) % 64))
	dK = aR & dH
	bp = bo - dF*L
	af = dF
a8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(af) <= 4294967295)&base.B2i32(uint64(af*dK) <= uint64(bp<<32|dJ)) == 0 {
		goto a9
	}
	bq = af
ba:
	br = bo<<32 | dJ - bq*aR
	dN = base.I64_div_u_s(br, L)
	ag = dN
	bs = br - dN*L
bb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(ag) <= 4294967295)&base.B2i32(uint64(ag*dK) <= uint64(bs<<32|dI)) == 0 {
		goto bc
	}
	bt = ag
bd:
	dQ = 32
	eI = int64(uint64(br<<(uint(dQ)%64)|dI-bt*aR) >> (uint(K) % 64))
	eJ = bt + bq<<(uint(dQ)%64)
	goto j
a6:
	dD = bn
	goto a7
a9:
	dL = af - 1
	dM = bp + L
	if uint64(dM) < 4294967296 {
		bp = dM
		af = dL
		goto a8
	}
	bq = dL
	goto ba
bc:
	dO = ag - 1
	dP = bs + L
	if uint64(dP) < 4294967296 {
		ag = dO
		bs = dP
		goto bb
	}
	bt = dO
	goto bd
aO:
	bu = -1
	w = dy
	x = bu
	y = bu
	z = bu
	goto a
aP:
	aS = ah
	goto aQ
aS:
	dY = ai - 1
	dZ = bv + d
	if uint64(dZ) < 4294967296 {
		bv = dZ
		ai = dY
		goto aR
	}
	bw = dY
	goto aT
aV:
	d1 = aj - 1
	d2 = d + by
	if uint64(d2) < 4294967296 {
		aj = d1
		by = d2
		goto aU
	}
	bz = d1
	goto aW
aX:
	d6 = -1
	w = 0
	x = d6
	y = d6
	z = d4
	goto a
aY:
	d8 = 0
	goto aZ
a1:
	ed = ak - 1
	ee = bB + d
	if uint64(ee) < 4294967296 {
		bB = ee
		ak = ed
		goto a0
	}
	bC = ed
	goto a2
a4:
	eg = al - 1
	eh = d + bE
	if uint64(eh) < 4294967296 {
		al = eg
		bE = eh
		goto a3
	}
	bF = eg
	goto a5
ai:
	gM = *(*int64)(unsafe.Add(b, uint32(X)))
	aU = n<<(uint(O)%64) | int64(uint64(int64(uint64(gM)>>1))>>(uint(O^-1)%64))
	goto aj
ak:
	bI = 0
	ek = bH<<63 | int64(uint64(bG)>>1)
	am = base.I64_clz(aU)
	if am == bI {
		goto be
	}
	el = int64(uint64(ek) >> (uint(bI-am) % 64))
bf:
	bJ = el | ej<<(uint(am)%64)
	bK = aU << (uint(am) % 64)
	em = 32
	P = int64(uint64(bK) >> (uint(em) % 64))
	en = base.I64_div_u_s(bJ, P)
	eo = ek << (uint(am) % 64)
	ep = 4294967295
	eq = int64(uint64(eo) >> (uint(em) % 64))
	er = bK & ep
	bL = bJ - en*P
	an = en
bg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(an) <= 4294967295)&base.B2i32(uint64(an*er) <= uint64(bL<<32|eq)) == 0 {
		goto bh
	}
	bM = an
bi:
	eu = bJ<<32 | eq - bM*bK
	ev = base.I64_div_u_s(eu, P)
	ao = ev
	bN = eu - ev*P
bj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(ao) <= 4294967295)&base.B2i32(uint64(ao*er) <= uint64(bN<<32|eo&ep)) == 0 {
		goto bk
	}
	ey = ao
bl:
	bO = ey + bM<<32
	goto al
be:
	el = bI
	goto bf
bh:
	es = an - 1
	et = bL + P
	if uint64(et) < 4294967296 {
		bL = et
		an = es
		goto bg
	}
	bM = es
	goto bi
bk:
	ew = ao - 1
	ex = bN + P
	if uint64(ex) < 4294967296 {
		ao = ew
		bN = ex
		goto bj
	}
	ey = ew
	goto bl
am:
	ez = aV
	goto an
h:
	if uint64(ap) < uint64(Q) {
		goto bm
	}
	eH = 0
bn:
	w = eH - n + aW
	x = ap - Q
	y = v + 1
	z = aV
	goto a
ao:
	if uint64(n) <= uint64(aW) {
		goto h
	}
	w = aW
	x = ap
	y = v
	z = aV
	goto a
bm:
	eH = -1
	goto bn
ap:
	cC = c + 80
	eN = *(*int64)(unsafe.Add(b, uint32(c)+72))
	eO = *(*int64)(unsafe.Add(b, uint32(c)+64))
	aH = -124
	h = 4294967356
	bQ = ac
	bR = -60
bo:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eP = h - 4294967228
	if 68 <= eP {
		goto bp
	}
	if h == 4294967232 {
		goto bq
	}
	eR = eN<<(uint(bR)%64) | int64(uint64(eO)>>(uint(h-4294967232)%64))
br:
	cD = base.B2i32(67 < eP)
	aX = bQ << 4
	bS = aX | eR&15
	if h == 4294967232 {
		bc = cD
		aY = bS
		bT = aX
		goto k
	}
	eS = 4
	if uint64(aX) < 9007199254740992 {
		aH = aH + 4
		h = h - eS
		bQ = bS
		bR = bR + eS
		goto bo
	}
	bc = cD
	aY = bS
	bT = aX
k:
	cE = base.I32_wrap_i64(int64(uint64(bT) >> 53))
	if cB == 0 {
		goto bs
	}
	bf = cE
	cK = a9
	cq = aY
bt:
	cL = 0
	cM = cL - (aH + cK)
	if bf == cL {
		Y = cM
		G = cq
		goto d
	}
	cN = cM
	cO = bf
	cP = a9
	cr = cq
bu:
	cQ = base.I32_clz(cO)
	bg = 32 - cQ
	aJ = cN + bg
	aE = int64(uint64(cr) >> (uint(base.I64_extend_i32_u(bg)) % 64))
	cR = -1
	cS = base.I32_wrap_i64(cr) & int32(int64(cR<<(uint(bg)%32))^int64(cR))
	cT = cQ ^ 31
	if int32(uint32(cS)>>(uint(cT)%32)) == 0 {
		Y = aJ
		G = aE
		goto d
	}
	if bc != 0 {
		goto bv
	}
	ga = 0
	if h == 4294967232 {
		cs = ga
		a5 = 1
		goto l
	}
	cs = ga
	a5 = int64(1) << (uint(h-4294967232) % 64)
l:
	cU = -1
	if base.I32_wrap_i64(aE)&1|cS&int32(int64(cU<<(uint(cT)%32))^int64(cU)) == 0 {
		goto bw
	}
bx:
	ct = aE + 1
	if uint64(aE) <= 9007199254740990 {
		goto by
	}
	Y = aJ + 1
	G = int64(uint64(ct) >> 1)
d:
	gd = base.I64_clz(G)
	cV = base.I32_wrap_i64(gd)
	if 9007199254740992 <= uint64(G) {
		goto bz
	}
	cW = cV
	bh = Y
	cu = G
	ge = gd
bA:
	if ge == 11 {
		bi = bh
		cv = cu
		goto m
	}
	cX = cW - 11
	bi = bh - cX
	cv = cu << (uint(base.I64_extend_i32_u(cX)) % 64)
m:
	gV = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	gx = base.F64_reinterpret_i64(gV&int64(-9223372036854775807-1) | (cv&4503599627370495 | base.I64_extend_i32_u(bi+1075)<<52))
	goto aB
bp:
	eR = int64(uint64(eN) >> (uint(h-4294967296) % 64))
	goto br
bq:
	eQ = bQ << 4
	bc = 0
	aY = eQ | eO&15
	bT = eQ
	goto k
bz:
	cY = 11 - cV
	bi = cY + Y
	cv = int64(uint64(G) >> (uint(base.I64_extend_i32_u(cY)) % 64))
	goto m
bs:
	cF = c + 32
	bd = 0 - aH
	be = cE
	cG = a9
	bU = aY
	bV = eL
	eT = eM
bB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if be != 0 {
		goto bC
	}
	eU = 4
	*(*int64)(unsafe.Add(b, uint32(c)+48)) = bV << (uint(eU) % 64)
	*(*int64)(unsafe.Add(b, uint32(c)+56)) = eT<<(uint(eU)%64) | int64(uint64(bV)>>60)
	gN = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(c))) = gO
	aI = c + 16
	I = c + 48
	eV = 0
	o = *(*int64)(unsafe.Add(b, uint32(c)+8))
	if o == eV {
		goto bD
	}
	cf = *(*int64)(unsafe.Add(b, uint32(I)))
	U = base.I64_clz(o)
	gI = base.B2i32(U == 0)
	if gI == 0 {
		goto bE
	}
	a2 = o
bF:
	cg = *(*int64)(unsafe.Add(b, uint32(I)+8))
	fG = int64(uint64(cg) >> 1)
	if uint64(fG) < uint64(a2) {
		goto bG
	}
	cn = -1
bH:
	a3 = 0
	if U == 0 {
		goto bI
	}
	fW = int64(uint64(cn) >> (uint(64-U) % 64))
bJ:
	fX = fW<<1 | int64(uint64(cn<<(uint(U)%64))>>63)
	B = fX - base.I64_extend_i32_u(base.B2i32(fX != 0))
	W = *(*int64)(unsafe.Add(b, uint32(c)))
	fY = B * W
	aC = cf - fY
	co = 4294967295
	fZ = B & co
	f0 = W & co
	aD = 32
	f1 = int64(uint64(B) >> (uint(aD) % 64))
	f2 = int64(uint64(fZ*f0)>>(uint(aD)%64)) + f0*f1
	f3 = int64(uint64(W) >> (uint(aD) % 64))
	a4 = cg - base.I64_extend_i32_u(base.B2i32(uint64(cf) < uint64(fY))) - (int64(uint64(f2)>>(uint(aD)%64)) + (f1*f3 + B*o) + int64(uint64(fZ*f3+f2&co)>>(uint(aD)%64)))
	if o != a4 {
		goto bK
	}
	if uint64(W) <= uint64(aC) {
		goto n
	}
	C = o
	D = aC
	E = B
	F = a3
b:
	*(*int64)(unsafe.Add(b, uint32(aI)+24)) = C
	*(*int64)(unsafe.Add(b, uint32(aI)+16)) = D
	*(*int64)(unsafe.Add(b, uint32(aI)+8)) = F
	*(*int64)(unsafe.Add(b, uint32(aI))) = E
	gQ = *(*int64)(unsafe.Add(b, uint32(cF)+8))
	*(*int64)(unsafe.Add(b, uint32(cC)+8)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(cF)))
	*(*int64)(unsafe.Add(b, uint32(cC))) = gR
	cH = 4
	cI = cG + cH
	gS = *(*int64)(unsafe.Add(b, uint32(c)+16))
	cp = gS + bU<<4
	cJ = base.I32_wrap_i64(int64(uint64(cp) >> 53))
	f8 = *(*int64)(unsafe.Add(b, uint32(c)+80))
	f9 = *(*int64)(unsafe.Add(b, uint32(c)+88))
	if f8|f9 != 0 {
		bd = bd - cH
		be = cJ
		cG = cI
		bU = cp
		bV = f8
		eT = f9
		goto bB
	}
	bf = cJ
	cK = cI
	cq = cp
	goto bt
bC:
	cN = bd
	cO = be
	cP = 1
	cr = bU
	goto bu
o:
	f7 = 0
	C = f7
	D = f5
	E = f6
	F = f7
	goto b
bD:
	ar = *(*int64)(unsafe.Add(b, uint32(I)+8))
	if ar == 0 {
		goto bL
	}
	A = *(*int64)(unsafe.Add(b, uint32(c)))
	if uint64(ar) < uint64(A) {
		goto bM
	}
	if A == 0 {
		goto bN
	}
	au = 0
	i = base.I64_clz(A)
	fe = au - i
	gH = base.B2i32(i == au)
	if i == au {
		goto bO
	}
	a0 = int64(uint64(ar) >> (uint(fe) % 64))
bP:
	T = A << (uint(i) % 64)
	ff = 32
	e = int64(uint64(T) >> (uint(ff) % 64))
	fg = base.I64_div_u_s(a0, e)
	fh = ar << (uint(i) % 64)
	fi = 4294967295
	fj = fh & fi
	fk = int64(uint64(fh) >> (uint(ff) % 64))
	a1 = T & fi
	b4 = a0 - fg*e
	av = fg
bQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(av) <= 4294967295)&base.B2i32(uint64(av*a1) <= uint64(b4<<32|fk)) == 0 {
		goto bR
	}
	b5 = av
bS:
	b6 = a0<<32 | fk - b5*T
	fn = base.I64_div_u_s(b6, e)
	aw = fn
	b7 = b6 - fn*e
bT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(aw) <= 4294967295)&base.B2i32(uint64(aw*a1) <= uint64(b7<<32|fj)) == 0 {
		goto bU
	}
	b8 = aw
bV:
	fq = 32
	fr = b8 + b5<<(uint(fq)%64)
	fs = int64(uint64(b6<<(uint(fq)%64)|fj-b8*T) >> (uint(i) % 64))
	if uint64(A) <= uint64(fs) {
		goto bW
	}
	fu = *(*int64)(unsafe.Add(b, uint32(I)))
	if i == au {
		goto bX
	}
	fv = int64(uint64(fu) >> (uint(fe) % 64))
bY:
	b9 = fs<<(uint(i)%64) | fv
	fw = base.I64_div_u_s(b9, e)
	fx = fu << (uint(i) % 64)
	fy = fx & 4294967295
	fz = int64(uint64(fx) >> 32)
	ca = b9 - fw*e
	ax = fw
bZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(ax) <= 4294967295)&base.B2i32(uint64(ax*a1) <= uint64(ca<<32|fz)) == 0 {
		goto b0
	}
	cb = ax
b1:
	cc = b9<<32 | fz - cb*T
	fC = base.I64_div_u_s(cc, e)
	ay = fC
	cd = cc - fC*e
b2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(ay) <= 4294967295)&base.B2i32(uint64(ay*a1) <= uint64(cd<<32|fy)) == 0 {
		goto b3
	}
	ce = ay
b4:
	fF = 32
	C = 0
	D = int64(uint64(cc<<(uint(fF)%64)|fy-ce*T) >> (uint(i) % 64))
	E = ce + cb<<(uint(fF)%64)
	F = fr
	goto b
bL:
	eW = *(*int64)(unsafe.Add(b, uint32(I)))
	eX = *(*int64)(unsafe.Add(b, uint32(c)))
	eY = base.I64_div_u_s(eW, eX)
	f5 = eW - eY*eX
	f6 = eY
	goto o
bM:
	bW = 0
	eZ = *(*int64)(unsafe.Add(b, uint32(I)))
	R = base.I64_clz(A)
	if R == bW {
		goto b5
	}
	e0 = int64(uint64(eZ) >> (uint(bW-R) % 64))
b6:
	bX = e0 | ar<<(uint(R)%64)
	aZ = A << (uint(R) % 64)
	e1 = 32
	S = int64(uint64(aZ) >> (uint(e1) % 64))
	e2 = base.I64_div_u_s(bX, S)
	e3 = eZ << (uint(R) % 64)
	e4 = 4294967295
	e5 = e3 & e4
	e6 = int64(uint64(e3) >> (uint(e1) % 64))
	e7 = aZ & e4
	bY = bX - e2*S
	as = e2
b7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(as) <= 4294967295)&base.B2i32(uint64(as*e7) <= uint64(bY<<32|e6)) == 0 {
		goto b8
	}
	bZ = as
b9:
	b0 = bX<<32 | e6 - bZ*aZ
	fa = base.I64_div_u_s(b0, S)
	at = fa
	b1 = b0 - fa*S
ca:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(at) <= 4294967295)&base.B2i32(uint64(at*e7) <= uint64(b1<<32|e5)) == 0 {
		goto cb
	}
	b2 = at
cc:
	fd = 32
	f5 = int64(uint64(b0<<(uint(fd)%64)|e5-b2*aZ) >> (uint(R) % 64))
	f6 = b2 + bZ<<(uint(fd)%64)
	goto o
b5:
	e0 = bW
	goto b6
b8:
	e8 = as - 1
	e9 = bY + S
	if uint64(e9) < 4294967296 {
		bY = e9
		as = e8
		goto b7
	}
	bZ = e8
	goto b9
cb:
	fb = at - 1
	fc = b1 + S
	if uint64(fc) < 4294967296 {
		at = fb
		b1 = fc
		goto ca
	}
	b2 = fb
	goto cc
bN:
	b3 = -1
	C = eV
	D = b3
	E = b3
	F = b3
	goto b
bO:
	a0 = au
	goto bP
bR:
	fl = av - 1
	fm = b4 + e
	if uint64(fm) < 4294967296 {
		b4 = fm
		av = fl
		goto bQ
	}
	b5 = fl
	goto bS
bU:
	fo = aw - 1
	fp = e + b7
	if uint64(fp) < 4294967296 {
		aw = fo
		b7 = fp
		goto bT
	}
	b8 = fo
	goto bV
bW:
	ft = -1
	C = 0
	D = ft
	E = ft
	F = fr
	goto b
bX:
	fv = 0
	goto bY
b0:
	fA = ax - 1
	fB = ca + e
	if uint64(fB) < 4294967296 {
		ca = fB
		ax = fA
		goto bZ
	}
	cb = fA
	goto b1
b3:
	fD = ay - 1
	fE = e + cd
	if uint64(fE) < 4294967296 {
		ay = fD
		cd = fE
		goto b2
	}
	ce = fD
	goto b4
bE:
	gP = *(*int64)(unsafe.Add(b, uint32(c)))
	a2 = o<<(uint(U)%64) | int64(uint64(int64(uint64(gP)>>1))>>(uint(U^-1)%64))
	goto bF
bG:
	ch = 0
	fH = cg<<63 | int64(uint64(cf)>>1)
	az = base.I64_clz(a2)
	if az == ch {
		goto cd
	}
	fI = int64(uint64(fH) >> (uint(ch-az) % 64))
ce:
	ci = fI | fG<<(uint(az)%64)
	cj = a2 << (uint(az) % 64)
	fJ = 32
	V = int64(uint64(cj) >> (uint(fJ) % 64))
	fK = base.I64_div_u_s(ci, V)
	fL = fH << (uint(az) % 64)
	fM = 4294967295
	fN = int64(uint64(fL) >> (uint(fJ) % 64))
	fO = cj & fM
	ck = ci - fK*V
	aA = fK
cf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(aA) <= 4294967295)&base.B2i32(uint64(aA*fO) <= uint64(ck<<32|fN)) == 0 {
		goto cg
	}
	cl = aA
ch:
	fR = ci<<32 | fN - cl*cj
	fS = base.I64_div_u_s(fR, V)
	aB = fS
	cm = fR - fS*V
ci:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(aB) <= 4294967295)&base.B2i32(uint64(aB*fO) <= uint64(cm<<32|fL&fM)) == 0 {
		goto cj
	}
	fV = aB
ck:
	cn = fV + cl<<32
	goto bH
cd:
	fI = ch
	goto ce
cg:
	fP = aA - 1
	fQ = ck + V
	if uint64(fQ) < 4294967296 {
		ck = fQ
		aA = fP
		goto cf
	}
	cl = fP
	goto ch
cj:
	fT = aB - 1
	fU = cm + V
	if uint64(fU) < 4294967296 {
		aB = fT
		cm = fU
		goto ci
	}
	fV = fT
	goto ck
bI:
	fW = a3
	goto bJ
n:
	if uint64(aC) < uint64(W) {
		goto cl
	}
	f4 = 0
cm:
	C = f4 - o + a4
	D = aC - W
	E = B + 1
	F = a3
	goto b
bK:
	if uint64(o) <= uint64(a4) {
		goto n
	}
	C = a4
	D = aC
	E = B
	F = a3
	goto b
cl:
	f4 = -1
	goto cm
bv:
	cs = int64(1) << (uint(h&4294967292) % 64)
	a5 = 0
	goto l
bw:
	gT = *(*int64)(unsafe.Add(b, uint32(c)+64))
	gU = *(*int64)(unsafe.Add(b, uint32(c)+72))
	gb = 0
	if cP|base.B2i32(gT&(a5-1)|gU&(cs-base.I64_extend_i32_u(base.B2i32(a5 == gb))) != gb) == 0 {
		Y = aJ
		G = aE
		goto d
	}
	goto bx
by:
	gc = base.I64_clz(ct)
	cW = base.I32_wrap_i64(gc)
	bh = aJ
	cu = ct
	ge = gc
	goto bA
aq:
	if !(9007199254740993 <= uint64(t)) {
		cx = base.F64_convert_i64_u(t)
		goto ay
	}
	gf = base.I64_clz(t)
	gg = gf ^ 63
	gh = -1
	p = t << (uint(64-gg) % 64)
	a7 = gg
	a8 = t & (gh<<(uint(10-gf)%64) ^ gh)
	goto i
ar:
	cw = a6 << (uint(base.I64_extend_i32_u(64-bj)) % 64)
	goto as
at:
	gj = -1
	gk = a6 & (gj<<(uint(10-aF)%64) ^ gj)
	if gk == 0 {
		goto cn
	}
	gl = gk
co:
	p = cw
	a7 = gi
	a8 = gl
	goto i
cn:
	gl = t
	goto co
au:
	gn = p
	gp = a7
	goto ax
av:
	gm = p + 2048
	goto aw
az:
	gw = base.F64_neg(cx)
	goto aA
}
func Fn8471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var y, aN, z, Z, aO, aP, aa, aQ, aR, aS, aT, A, ab, ac, aU, aV int32
	var p, B, f, ad, j, e, ae, q, aW, C, D, E, F, k, af, ag int32
	var G, H, I, l, J, K, aX, aY, ah, g, c, aZ, ai, aj, ak, L int32
	var al, a0, am, N, O, an, a1, ao, a2, a3, ap, aq, h, r, P, Q int32
	var ar, a4, as, a5, a6, at, au, R, s, a7, av, aw, S, ax, ay, az int32
	var n, T, aA, d, t, aB, aC, aD, U, V, aE, a8, a9, ba, aF, aG int32
	var i, W, u, X, Y, aH, bb, aI, bc, bd, aJ, aK, o, v, w, aL int32
	var x, aM int32
	y = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y < aN {
		x = y
		goto b
	}
	z = l0 + 18
	Z = int32(*(*int8)(unsafe.Add(a, uint32(l0)+18)))
	if 0 < Z {
		goto j
	}
	A = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(Z == A)|base.B2i32(ab <= A) == A {
		goto k
	}
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aV)
	p = ab
l:
	if 0 < p {
		goto m
	}
n:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f <= B {
		goto d
	}
	ad = 1
	j = B + ad
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = B << (uint(ad) % 32)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(e+ae))))
	if uint32(q) <= 4095 {
		goto o
	}
	g = j
	c = q
p:
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aZ)
	if uint32(c) <= 28671 {
		goto q
	}
	am = int32(uint32(c) >> 6)
	N = am & 63
	if uint32(N) < 61 {
		h = g
		r = N
		goto e
	}
	O = e + g<<1
	if N == 61 {
		goto r
	}
	ao = 2
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(O+ao))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	ap = g + ao
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap
	aq = 32767
	h = ap
	r = a2&aq | (am<<30&1073741824 | a3&aq<<15)
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	P = c & 63
	if uint32(P) < 61 {
		R = h
		s = P
		goto f
	}
	Q = e + h<<1
	if P == 61 {
		goto s
	}
	as = 2
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(Q+as))))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	at = h + as
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	au = 32767
	R = at
	s = a5&au | (c<<30&1073741824 | a6&au<<15)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if a7 != 0 {
		S = R
		ax = r
		ay = s
		goto g
	}
a:
	m.StepsLeft = b
	return 1
d:
	aM = 0
	*(*uint16)(unsafe.Add(a, uint32(z)+8)) = uint16(aM)
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	m.StepsLeft = b
	return aM
b:
	m.StepsLeft = b
	return x
j:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aO + aP
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aQ != 0 {
		goto t
	}
u:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aS + aa
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = aT
	goto l
t:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aR + aa
	goto u
k:
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(ac)
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aU + ac
	goto a
m:
	if p == 1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p - 1
	goto a
o:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aW)
	C = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	if f <= j {
		I = j
		l = C
		J = q
		K = y
		goto h
	}
	D = j
	E = C
	F = ae + e + 2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	af = base.B2i32(4095 < uint32(k))
	if 4095 < uint32(k) {
		I = D
		l = E
		J = k
		K = af
		goto h
	}
	ag = 1
	G = D + ag
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	H = E + k + ag
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H
	if G != f {
		D = G
		E = H
		F = F + 2
		goto v
	}
	I = f
	l = H
	J = k
	K = af
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	if l1 == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aX + l
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aY + l
	if K == 0 {
		goto d
	}
	ah = I + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	g = ah
	c = J
	goto p
g:
	if f <= S {
		goto a
	}
	az = 1
	n = S
	T = ax
	aA = ay
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(e+n<<1))))
	if uint32(d) < 4096 {
		x = az
		goto b
	}
	t = n + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	if uint32(d) <= 28671 {
		goto x
	}
	aD = int32(uint32(d) >> 6)
	U = aD & 63
	if uint32(U) < 61 {
		i = t
		W = U
		goto i
	}
	V = e + t<<1
	if U == 61 {
		goto y
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(V+2))))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	aF = n + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aF
	aG = 32767
	i = aF
	W = a9&aG | (aD<<30&1073741824 | ba&aG<<15)
i:
	u = W + T
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	X = d & 63
	if uint32(X) < 61 {
		goto z
	}
	Y = e + i<<1
	if X == 61 {
		goto A
	}
	aI = 2
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(Y+aI))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	aJ = i + aI
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	aK = 32767
	o = aJ
	v = bc&aK | (d<<30&1073741824 | bd&aK<<15)
	w = u
c:
	aL = v + aA
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aL
	if o < f {
		n = o
		T = w
		aA = aL
		goto w
	}
	x = az
	goto b
B:
	av = L * al
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = av
	aw = L * ai
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw
	S = g
	ax = aw
	ay = av
	goto g
q:
	ai = int32(uint32(c) >> 12)
	aj = 1
	ak = c & 511
	L = ak + aj
	al = int32(uint32(c)>>9) & 7
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if a0 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ai
	if ak == 0 {
		x = aj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L
	goto a
r:
	an = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	h = an
	r = a1 & 32767
	goto e
s:
	ar = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	R = ar
	s = a4 & 32767
	goto f
x:
	aB = d&511 + 1
	aC = aB*int32(uint32(d)>>12) + T
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC
	o = t
	v = int32(uint32(d)>>9) & 7 * aB
	w = aC
	goto c
y:
	aE = n + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aE
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	i = aE
	W = a8 & 32767
	goto i
z:
	o = i
	v = X
	w = u
	goto c
A:
	aH = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aH
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	o = aH
	v = bb & 32767
	w = u
	goto c
}
func Fn8554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, W, u, X, Y, Z, g, h, v, f, e, c, aa, ab, w, ac int32
	var ad, i, n, ae, o, x, d, af, y, ag, ah, ai, j, p, aj, q int32
	var z, A, B, C, D, r, l, E, F, G, H, I, J, K, L, N int32
	var ak, O, al, am, s, P, Q, R, S, T, an, U, ao, ap, k, V int32
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	if uint32(l0) <= 55295 {
		goto i
	}
	if uint32(l0) <= 65535 {
		goto j
	}
	if 1114111 < uint32(l0) {
		g = 3596
		goto b
	}
	if 919551 < uint32(l0) {
		g = 13540
		goto b
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[52]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+Y<<1)+uint32(_consts[53]))))
	g = l0&31 + Z<<2
b:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[53]))))
	if h&8 == 0 {
		goto k
	}
	v = int32(uint32(h)>>3) & 8190
	f = v + 25593970
	e = int32(*(*uint16)(unsafe.Add(a, uint32(v)+uint32(_consts[54]))))
	if e&16384 != 0 {
		goto l
	}
	if e&128 == 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e&127)+uint32(_consts[55]))))
	D = 2
	if e&256 != 0 {
		goto m
	}
	r = f + C<<1
n:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	E = int32(uint32(l) >> 8)
	if l5 != 0 {
		goto o
	}
	F = int32(uint32(l) >> 12)
p:
	G = F & 15
	if G == 0 {
		goto a
	}
	H = 15
	if l5 != 0 {
		goto q
	}
	I = E & H
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = r + l&H<<1 + int32(uint32(l)>>3)&30 + I<<1 + 2
	m.StepsLeft = b
	return G
f:
	m.StepsLeft = b
	return 0
c:
	if l0 == k {
		goto s
	}
	V = t
t:
	m.StepsLeft = b
	return V ^ k
i:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[53]))))
	g = l0&31 + W<<2
	goto b
j:
	if uint32(l0) < 56320 {
		goto u
	}
	u = 0
v:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+u)+uint32(_consts[53]))))
	g = l0&31 + X<<2
	goto b
u:
	u = 640
	goto v
k:
	if h&3 != 1 {
		k = l0
		goto c
	}
	k = l0 + base.I32_extend16_s(h)>>7
	goto c
a:
	J = 3
	K = 0
	if base.B2i32(e&16 == K)|base.B2i32(h&J != 1) == K {
		goto w
	}
	if e&8 != 0 {
		goto x
	}
	Q = 1
y:
	if Q == 0 {
		R = J
		goto g
	}
	if e&4 != 0 {
		R = 2
		goto g
	}
	m.StepsLeft = b
	return l0 ^ -1
l:
	if base.B2i32(l0 != 105)|base.B2i32(l4 != 2) == 0 {
		goto z
	}
	if base.B2i32(l0 != 775)|base.B2i32(l4 != 3) != 0 {
		goto h
	}
	if l1 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, -1)
	a = m.M
	b = m.StepsLeft
	if c < 0 {
		goto a
	}
	if 55296 <= uint32(c) {
		goto A
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[53]))))
	i = c&31 + ad<<2
d:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[53]))))
	if n&8 != 0 {
		goto B
	}
	o = n & 96
C:
	if o == 32 {
		goto f
	}
	if o != 96 {
		goto a
	}
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 0
	m.StepsLeft = b - 1
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, x)
	a = m.M
	b = m.StepsLeft
	if d < x {
		goto h
	}
	if uint32(d) <= 55295 {
		goto E
	}
	if uint32(d) <= 65535 {
		goto F
	}
	if 1114111 < uint32(d) {
		j = 3596
		goto e
	}
	if 919551 < uint32(d) {
		j = 13540
		goto e
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[52]))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+ah<<1)+uint32(_consts[53]))))
	j = d&31 + ai<<2
e:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[53]))))
	if p&8 == 0 {
		goto G
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>3)&8190)+uint32(_consts[54]))))
	q = int32(uint32(aj)>>7) & 96
H:
	if q == 96 {
		goto D
	}
	if q == 32 {
		goto f
	}
h:
	if l0 != 1415 {
		goto a
	}
	if l5 != 0 {
		goto I
	}
	z = 25625158
J:
	if l5 != 0 {
		goto K
	}
	A = 25625170
L:
	if l4 == 6 {
		goto M
	}
	B = A
N:
	*(*int32)(unsafe.Add(a, uint32(l3))) = B
	m.StepsLeft = b
	return 2
z:
	m.StepsLeft = b
	return 304
A:
	if 65536 <= uint32(c) {
		goto O
	}
	if uint32(c) < 56320 {
		goto P
	}
	w = 0
Q:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+w)+uint32(_consts[53]))))
	i = c&31 + ac<<2
	goto d
O:
	if 1114111 < uint32(c) {
		i = 3596
		goto d
	}
	if 919551 < uint32(c) {
		i = 13540
		goto d
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[52]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+aa<<1)+uint32(_consts[53]))))
	i = c&31 + ab<<2
	goto d
P:
	w = 640
	goto Q
B:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>3)&8190)+uint32(_consts[54]))))
	o = int32(uint32(ae)>>7) & 96
	goto C
E:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[53]))))
	j = d&31 + af<<2
	goto e
F:
	if uint32(d) < 56320 {
		goto R
	}
	y = 0
S:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+y)+uint32(_consts[53]))))
	j = d&31 + ag<<2
	goto e
R:
	y = 640
	goto S
G:
	q = p & 96
	goto H
I:
	z = 25625152
	goto J
K:
	A = 25625164
	goto L
M:
	B = z
	goto N
m:
	r = f + C<<(uint(D)%32) + D
	goto n
o:
	F = E
	goto p
q:
	I = 0
	goto r
w:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[55]))))
	N = 0
	if e&256 == N {
		goto T
	}
	O = f + L<<2
	al = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(O)+2)))
	s = al<<16 | am
U:
	if e&1024 != 0 {
		goto V
	}
	P = s
W:
	m.StepsLeft = b
	return l0 + P
T:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(f+L<<1))))
	s = ak
	goto U
V:
	P = N - s
	goto W
g:
	S = -1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(S<<(uint(R)%32))^int64(S))&e)+uint32(_consts[55]))))
	if e&256 == 0 {
		goto X
	}
	U = f + T<<2
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(U)+2)))
	k = ao<<16 | ap
	goto c
x:
	Q = l5
	goto y
X:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(f+T<<1))))
	k = an
	goto c
s:
	V = -1
	goto t
}
func Fn8684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, U, u, E, V, F, aP, aQ, aR, G, aS, v, w, W, aT, X int32
	var Y, x, H, aU, y, z, Z, A, aa, ab, ac, aV, aW, aX, ad, ae int32
	var aY, aZ, af, g, I, a0, c, d, ag, a1, ah, ai, aj, ak, l, J int32
	var a2, al, a3, am, a4, an, ao, h, n, ap, o, K, B, a5, a6, a7 int32
	var L, p, aq, a8, ar, a9, as, at, au, q, N, O, P, Q, av, ba int32
	var bb, bc, R, r, aw, bd, ax, be, ay, S, az, aA, aB, i, e, s int32
	var aC, aD, aE, C, j, aF, aG, bf, t, aH, k, bg, bh, aI, bi, bj int32
	var bk, aJ, aK, D, bl, bm, bn, bo, bp, bq, T, aL, br, bs, bt, bu int32
	var aM, aN, aO int32
	_, _ = aU, a2
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l3 == f {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ac == 0 {
		k = f
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aV == 0 {
		k = f
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+36))
	m.StepsLeft = b - 1
	ad = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aY = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aY <= 0 {
		goto l
	}
	af = ae
	g = 0
	I = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	c = *(*int32)(unsafe.Add(a, uint32(a0+I<<2)))
	d = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(d) < 32 {
		j = g
		goto a
	}
	ag = base.B2i32(l3 <= f)
	if ag == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = d >> 5
	if d < 0 {
		goto o
	}
	aj = ai
p:
	ak = ai
	l = ah
	J = aj - 1
q:
	a2 = base.B2i32(d < 0)
	if d < 0 {
		goto r
	}
	al = ak
s:
	if uint32(J) < uint32(al) {
		goto t
	}
	an = 65535
u:
	ao = an & 65535
	if base.B2i32(ag == 0)&base.B2i32(uint32(ad) < uint32(ao)) != 0 {
		t = g
		goto d
	}
	if ao != ad {
		j = g
		goto a
	}
	if d < 0 {
		goto v
	}
	h = d >> 5
w:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n < l3 {
		goto x
	}
	au = n - l3
	if au < h {
		goto y
	}
	q = h
z:
	if q < 2 {
		i = d
		e = q
		s = l
		goto c
	}
	N = 1
	O = h<<(uint(N)%32) - 4
	P = n - N
	Q = h - 2
	av = q - N
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+36))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, l1, P)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if r < 0 {
		goto B
	}
	aw = r >> 5
C:
	if uint32(Q) < uint32(aw) {
		goto D
	}
	ay = 65535
E:
	if bc != ay&65535 {
		aA = r
		aB = R
		goto f
	}
	S = 1
	az = av - S
	if az != 0 {
		O = O - 2
		P = P - S
		Q = Q - S
		av = az
		goto A
	}
	i = r
	e = q
	s = R
c:
	if l4 == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f < l3 {
		goto F
	}
	aD = aC - l3
G:
	if e != aD {
		goto g
	}
	m.StepsLeft = b
	return 1
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if U == 0 {
		goto H
	}
	F = U
I:
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	m.StepsLeft = b - 1
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, F, 65535)
	a = m.M
	b = m.StepsLeft
	aa = aR
J:
	if aa == 0 {
		goto K
	}
	if l4 != 0 {
		goto L
	}
	ab = 2
M:
	m.StepsLeft = b
	return ab
N:
	G = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 65535 < aS {
		A = 0
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = v - 1
	W = 2
	if base.B2i32(v == W)|base.B2i32(v < W) != 0 {
		A = w
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(G+v<<2-8)))
	if aT < 65536 {
		A = w
		goto e
	}
	X = 0
	Y = w
	x = int32(uint32(w) >> 1)
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G+x<<2)))
	aU = base.B2i32(65535 < H)
	if 65535 < H {
		goto P
	}
	y = x
Q:
	if 65535 < H {
		goto R
	}
	z = Y
S:
	Z = int32(uint32(y+z) >> 1)
	if y != Z {
		X = y
		Y = z
		x = Z
		goto O
	}
	A = z
e:
	aa = A & 1
	goto J
H:
	u = l0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(u)+48))
	if E == 0 {
		goto N
	}
	V = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if V == 0 {
		u = E + 4
		goto T
	}
	F = V
	goto I
P:
	y = X
	goto Q
R:
	z = x
	goto S
K:
	m.StepsLeft = b
	return 0
L:
	ab = 1
	goto M
U:
	if f < l3 {
		goto V
	}
	aO = 0 - t
W:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aH + aO
	m.StepsLeft = b
	return 2
b:
	if l3 <= k {
		D = k
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+40))
	m.StepsLeft = b - 1
	aI = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, l1, k)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	m.StepsLeft = b - 1
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, l0, aI)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bk == 0 {
		D = aJ
		goto h
	}
	if uint32(aI) < 65536 {
		goto X
	}
	aK = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ + aK
	m.StepsLeft = b
	return 2
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = aZ
	goto b
Z:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t != 0 {
		goto U
	}
	k = aH
	goto b
d:
	goto Z
a:
	aF = I + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bf = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aF < bf {
		af = aG
		g = j
		I = aF
		goto m
	}
	t = j
	goto d
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = d >> 5
	l = a1
	J = 0
	goto q
o:
	aj = ah
	goto p
r:
	al = l
	goto s
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d&2 != 0 {
		goto aa
	}
	am = a3
ab:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1+am))))
	an = a4
	goto u
aa:
	am = c + 6
	goto ab
v:
	h = l
	goto w
f:
	i = aA
	e = 0
	s = aB
	goto c
x:
	ap = l3 - n
	if ap < h {
		goto ac
	}
	o = h
ad:
	if o < 2 {
		i = d
		e = o
		s = l
		goto c
	}
	K = 2
	B = 1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+36))
	m.StepsLeft = b - 1
	a7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, l1, B+n)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if p < 0 {
		goto af
	}
	aq = p >> 5
ag:
	if uint32(B) < uint32(aq) {
		goto ah
	}
	as = 65535
ai:
	if a7 != as&65535 {
		aA = p
		aB = L
		goto f
	}
	at = B + 1
	if at != o {
		K = K + 2
		B = at
		goto ae
	}
	i = p
	e = o
	s = L
	goto c
ac:
	o = ap
	goto ad
af:
	aq = L
	goto ag
ah:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p&2 != 0 {
		goto aj
	}
	ar = a8
ak:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(ar+K))))
	as = a9
	goto ai
aj:
	ar = c + 6
	goto ak
y:
	q = au
	goto z
B:
	aw = R
	goto C
D:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r&2 != 0 {
		goto al
	}
	ax = bd
am:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(ax+O))))
	ay = be
	goto E
al:
	ax = c + 6
	goto am
g:
	if i < 0 {
		goto an
	}
	aE = i >> 5
ao:
	if e != aE {
		j = g
		goto a
	}
	if g < e {
		goto ap
	}
	C = g
aq:
	if l3 <= f {
		goto ar
	}
	if e < g {
		t = C
		goto d
	}
	j = C
	goto a
F:
	aD = l3 - aC
	goto G
an:
	aE = s
	goto ao
ap:
	C = e
	goto aq
ar:
	j = C
	goto a
h:
	if D <= l3 {
		aM = D
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+40))
	m.StepsLeft = b - 1
	bn = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, l1, D)
	a = m.M
	b = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+28))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, l0, bn)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bq == 0 {
		aM = T
		goto i
	}
	aL = T - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL
	if T <= 0 {
		aN = 2
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+40))
	m.StepsLeft = b - 1
	bt = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, l1, aL)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bu - base.B2i32(65535 < uint32(bt))
	m.StepsLeft = b
	return 2
X:
	aK = 1
	goto Y
j:
	m.StepsLeft = b
	return aN
i:
	aN = base.B2i32(l3 == aM) & base.B2i32(l4 != 0)
	goto j
V:
	aO = t
	goto W
}
func Fn8719(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, ev, f, ew, H, ex, g, ey, ez, cL, eA, eB, e, eC, aC, eD int32
	var eE, cM, cN, cO, eF, eG, eH, cP, eI, cQ, bk, I, cR, eJ, eK, bl int32
	var cS, eL, eM, bm, cT, eN, eO, bn, J, cU, eP, eQ, bo, cV, eR, eS int32
	var bp, cW, eT, eU, cX, eV, eW, aD, c, K, x, aE, eX, eY, bq, br int32
	var eZ, e0, e1, aF, cY, cZ, t, k, bs, aG, aH, aI, aJ, bt, c0, c1 int32
	var c2, c3, c4, e2, Z, e3, c5, bu, e4, c6, aK, L, c7, c8, bv, N int32
	var h, bw, aa, aL, O, aM, e5, bx, c9, e6, da, db, e7, D, e8, dc int32
	var by, P, bz, e9, fa, fb, y, fc, aN, o, aO, bA, bB, bC, dd, fd int32
	var bD, bE, de, df, fe, dg, ff, bF, bG, dh, di, fg, dj, fh, bH, bI int32
	var dk, dl, dm, fi, dn, bJ, aP, ab, ac, ad, ae, af, do, ag, bK, bL int32
	var aQ, bM, bN, fj, fk, bO, bP, fl, fm, fn, ah, fo, dp, dq, u, bQ int32
	var aR, dr, ds, dt, fp, fq, d, Q, z, du, aS, fr, fs, bR, bS, ft int32
	var fu, fv, aT, dv, dw, v, l, bT, aU, aV, aW, aX, bU, dx, dy, dz int32
	var dA, dB, fw, ai, fx, dC, bV, fy, dD, aY, R, dE, dF, bW, S, i int32
	var bX, aj, aZ, T, a0, fz, bY, dG, fA, dH, dI, fB, E, fC, dJ, bZ int32
	var U, b0, fD, fE, fF, A, fG, a1, p, a2, b1, b2, b3, dK, fH, b4 int32
	var b5, dL, dM, fI, dN, fJ, b6, b7, dO, dP, fK, dQ, fL, b8, b9, dR int32
	var dS, dT, fM, dU, ca, a3, ak, al, am, an, ao, dV, ap, cb, cc, a4 int32
	var cd, ce, fN, fO, cf, cg, fP, fQ, fR, aq, fS, dW, dX, q, ch, a5 int32
	var fT, fU, dY, fV, ci, F, fW, B, dZ, a6, fX, fY, cj, ck, fZ, f0 int32
	var f1, a7, d0, d1, w, n, cl, a8, a9, ba, bb, cm, d2, d3, d4, d5 int32
	var d6, f2, ar, f3, d7, cn, f4, d8, bc, V, d9, ea, co, W, j, cp int32
	var as, bd, X, be, f5, cq, eb, f6, ec, ed, f7, G, f8, ee, cr, Y int32
	var cs, f9, ga, gb, C, gc, bf, r, bg, ct, cu, cv, ef, gd, cw, cx int32
	var eg, eh, ge, ei, gf, cy, cz, ej, ek, gg, el, gh, cA, cB, em, en int32
	var eo, gi, ep, cC, bh, at, au, av, aw, ax, eq, ay, cD, cE, bi, cF int32
	var cG, gj, gk, cH, cI, gl, gm, gn, az, gp, er, es, s, cJ, aA, gq int32
	var gr, gs, gt, et, gu, eu, gv, gw, gx, cK int32
	var bj int64
	_, _ = fU, fW
	aB = 0
	ev = m.G0
	f = ev - 32
	m.G0 = f
	ew = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aB < ew {
		cK = aB
		goto y
	}
	if 20 <= uint32(l0) {
		goto R
	}
	H = l0 * 12
	ex = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[56])))
	if ex == 0 {
		goto S
	}
	eu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[57])))
	if eu <= 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eu
z:
	gx = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[58])))
	cK = gx
y:
	m.G0 = f + 32
	m.StepsLeft = b
	return cK
R:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	cK = aB
	goto y
f:
	gw = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[57]))) = gw
	goto z
T:
	m.StepsLeft = b - 1
	gv = Fn8699(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[59])) = 4832
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[58]))) = gv
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[56]))) = 1
	if l0 == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	g = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto V
	}
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bj
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(ey)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(g))) = 25808064
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bj
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bj
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 52
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bj
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 4833
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 4834
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 4835
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	switch l0 - 1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
		et = 5
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 11, 12, 13:
		goto ab
	case 14:
		goto ac
	case 15:
		goto ad
	case 16, 18:
		goto ae
	case 17:
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(l1))) = et
e:
	m.StepsLeft = b - 1
	gu = Fn8674(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, gu)
	a = m.M
	b = m.StepsLeft
	goto f
U:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	goto f
V:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto f
a:
	gs = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gs {
		goto e
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if gt&1 == 0 {
		goto T
	}
	et = 7
	goto ag
af:
	dY = f + 8
	fV = m.G0
	ci = fV - 16
	m.G0 = ci
	F = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = 25653684
	B = ci + 12
	dZ = 0
	if 1114111 < uint32(F) {
		s = -1
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	fX = *(*int32)(unsafe.Add(a, _consts[61]))
	if fX <= F {
		goto ai
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[62]))
	d1 = -1
	w = *(*int32)(unsafe.Add(a, _consts[63]))
	n = F
	cl = d1
	a8 = dZ
	a9 = w
	ba = dZ
	bb = d1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if cm != 0 {
		goto ak
	}
	d2 = 0
al:
	if base.B2i32(65535 < n)|d2 == 0 {
		goto am
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[62]))
	if cm != 0 {
		goto an
	}
	d6 = 2040
ao:
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(d5+int32(uint32(n)>>13)&524286+d6))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d5+int32(uint32(n)>>8)&62+f2<<1))))
	if base.B2i32(bb != ar)|base.B2i32(n-F < 512) == 0 {
		goto ap
	}
	f3 = int32(*(*uint16)(unsafe.Add(a, _consts[65])))
	if f3 == ar {
		goto aq
	}
	d8 = int32(uint32(n)>>4) & 31
	bc = ar
	V = 16
	d9 = ar
	ea = 32
ar:
	co = 1
	W = V - co
	j = n
	cp = cl
	as = a8
	bd = a9
	X = d8
	be = ba
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bc) <= 32767 {
		goto at
	}
	cq = 1
	eb = d0 + bc&32767<<(uint(co)%32) + X&2147483640<<(uint(cq)%32) + X>>3<<(uint(cq)%32)
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(eb))))
	ec = X << (uint(cq) % 32) & 14
	ed = 2
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(ec+eb+ed))))
	G = f6<<(uint(ec+ed)%32)&196608 | f7
au:
	if base.B2i32(G != cp)|base.B2i32(j-F < V) == 0 {
		goto av
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[66]))
	if f8 == G {
		goto aw
	}
	Y = G + j&W
	cs = *(*int32)(unsafe.Add(a, _consts[67]))
	switch a6 {
	case 0:
		goto ax
	case 1:
		goto ay
	case 2:
		goto az
	default:
		C = -1
	}
j:
	if be != 0 {
		goto aA
	}
	gc = *(*int32)(unsafe.Add(a, _consts[63]))
	if C == gc {
		goto aB
	}
	bf = C
aC:
	if B == 0 {
		r = C
		bg = bf
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	r = C
	bg = bf
A:
	ct = 1
	cu = j + ct
	if cu&W == 0 {
		goto aD
	}
	cv = *(*int32)(unsafe.Add(a, _consts[67]))
	switch a6 {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	default:
	}
	if r != -1 {
		s = j
		goto b
	}
	ep = cu
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = ep + 1
	if cC&W != 0 {
		ep = cC
		goto aH
	}
	at = cC
	au = G
	av = -1
	aw = bg
	ax = ct
k:
	eq = X + 1
	if eq < ea {
		j = at
		cp = au
		as = av
		bd = aw
		X = eq
		be = ax
		goto as
	}
	ay = at
	cD = au
	cE = av
	bi = aw
	cF = ax
	cG = d9
B:
	gj = *(*int32)(unsafe.Add(a, _consts[61]))
	if ay < gj {
		n = ay
		cl = cD
		a8 = cE
		a9 = bi
		ba = cF
		bb = cG
		goto aj
	}
	gk = *(*int32)(unsafe.Add(a, _consts[68]))
	cH = gk - 2
	cI = *(*int32)(unsafe.Add(a, _consts[67]))
	switch a6 {
	case 0:
		goto aI
	case 1:
		goto aJ
	case 2:
		goto aK
	default:
		az = -1
	}
l:
	gp = *(*int32)(unsafe.Add(a, _consts[63]))
	if az == gp {
		goto aL
	}
	er = az
aM:
	if bi == er {
		goto aN
	}
	es = ay - 1
aO:
	s = es
b:
	aA = s
C:
	if 0 <= aA {
		goto aP
	}
D:
	m.G0 = ci + 16
	goto a
ae:
	m.StepsLeft = b - 1
	Fn8797(m, l0, f+8, l1)
	a = m.M
	b = m.StepsLeft
	goto a
ad:
	m.StepsLeft = b - 1
	fT = Fn8669(m, g, 12286)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fU = Fn8669(m, fT, 12288)
	a = m.M
	b = m.StepsLeft
	goto a
ac:
	m.StepsLeft = b - 1
	cX = Fn8722(m, l1)
	a = m.M
	b = m.StepsLeft
	eV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eV {
		goto e
	}
	eW = m.G0
	aD = eW - 16
	m.G0 = aD
	c = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	K = 0
	x = aD + 12
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eX <= K {
		goto aQ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	cZ = -1
	t = *(*int32)(unsafe.Add(a, uint32(c)+36))
	k = K
	bs = cZ
	aG = K
	aH = t
	aI = K
	aJ = cZ
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if bt != 0 {
		goto aS
	}
	c0 = 0
aT:
	if base.B2i32(65535 < k)|c0 == 0 {
		goto aU
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt != 0 {
		goto aV
	}
	c4 = 2040
aW:
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(c3+int32(uint32(k)>>13)&524286+c4))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c3+int32(uint32(k)>>8)&62+e2<<1))))
	if base.B2i32(aJ != Z)|base.B2i32(k-K < 512) == 0 {
		goto aX
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	if e3 == Z {
		goto aY
	}
	c6 = int32(uint32(k)>>4) & 31
	aK = Z
	L = 16
	c7 = Z
	c8 = 32
aZ:
	bv = 1
	N = L - bv
	h = k
	bw = bs
	aa = aG
	aL = aH
	O = c6
	aM = aI
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aK) <= 32767 {
		goto a1
	}
	bx = 1
	c9 = cY + aK&32767<<(uint(bv)%32) + O&2147483640<<(uint(bx)%32) + O>>3<<(uint(bx)%32)
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	da = O << (uint(bx) % 32) & 14
	db = 2
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(da+c9+db))))
	D = e6<<(uint(da+db)%32)&196608 | e7
a2:
	if base.B2i32(D != bw)|base.B2i32(h-K < L) == 0 {
		goto a3
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if e8 == D {
		goto a4
	}
	P = D + h&N
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch aE {
	case 0:
		goto a5
	case 1:
		goto a6
	case 2:
		goto a7
	default:
		y = -1
	}
m:
	if aM != 0 {
		goto a8
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if y == fc {
		goto a9
	}
	aN = y
ba:
	if x == 0 {
		o = y
		aO = aN
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	o = y
	aO = aN
E:
	bA = 1
	bB = h + bA
	if bB&N == 0 {
		goto bb
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch aE {
	case 0:
		goto bc
	case 1:
		goto bd
	case 2:
		goto be
	default:
	}
	if o != -1 {
		u = h
		goto d
	}
	dn = bB
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = dn + 1
	if bJ&N != 0 {
		dn = bJ
		goto bf
	}
	ab = bJ
	ac = D
	ad = -1
	ae = aO
	af = bA
n:
	do = O + 1
	if do < c8 {
		h = ab
		bw = ac
		aa = ad
		aL = ae
		O = do
		aM = af
		goto a0
	}
	ag = ab
	bK = ac
	bL = ad
	aQ = ae
	bM = af
	bN = c7
F:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ag < fj {
		k = ag
		bs = bK
		aG = bL
		aH = aQ
		aI = bM
		aJ = bN
		goto aR
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bO = fk - 2
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch aE {
	case 0:
		goto bg
	case 1:
		goto bh
	case 2:
		goto bi
	default:
		ah = -1
	}
o:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ah == fo {
		goto bj
	}
	dp = ah
bk:
	if aQ == dp {
		goto bl
	}
	dq = ag - 1
bm:
	u = dq
d:
	aR = u
G:
	if 0 <= aR {
		goto bn
	}
bo:
	m.G0 = aD + 16
	goto a
ab:
	m.StepsLeft = b - 1
	Fn8797(m, l0, f+8, l1)
	a = m.M
	b = m.StepsLeft
	goto a
Z:
	e = f + 8
	eC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eC {
		goto H
	}
	m.StepsLeft = b - 1
	Fn8924(m, 25808980, 4837, e)
	a = m.M
	b = m.StepsLeft
	aC = -160
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)))
	eE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[69])))
	cM = 2097151
	cN = eE & cM
	cO = 1
	eF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	m.T0[eF].(func(*base.Module, int32, int32, int32))(m, eD, cN, cN+cO)
	a = m.M
	b = m.StepsLeft
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	eH = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[70])))
	cP = eH & cM
	eI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	m.T0[eI].(func(*base.Module, int32, int32, int32))(m, eG, cP, cP+cO)
	a = m.M
	b = m.StepsLeft
	cQ = aC + 8
	if cQ != 0 {
		aC = cQ
		goto bp
	}
	bk = 0
	I = -684
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[71]))))
	if cR != bk&255 {
		goto br
	}
	bl = bk
bs:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[72]))))
	if cS != bl&255 {
		goto bt
	}
	bm = bl
bu:
	cT = I + 2
	if cT != 0 {
		bk = bm
		I = cT
		goto bq
	}
	if bm&255 != 0 {
		goto bv
	}
bw:
	bn = 0
	J = -1032
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[73]))))
	if cU != bn&255 {
		goto by
	}
	bo = bn
bz:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[74]))))
	if cV != bo&255 {
		goto bA
	}
	bp = bo
bB:
	cW = J + 2
	if cW != 0 {
		bn = bp
		J = cW
		goto bx
	}
	if bp&255 == 0 {
		goto H
	}
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	eU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	m.T0[eU].(func(*base.Module, int32, int32))(m, eT, 69320)
	a = m.M
	b = m.StepsLeft
H:
	goto a
Y:
	eB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eB {
		goto e
	}
	m.StepsLeft = b - 1
	Fn8924(m, 25591992, 4836, f+8)
	a = m.M
	b = m.StepsLeft
	goto a
aa:
	cL = f + 8
	m.StepsLeft = b - 1
	Fn8560(m, cL, l1)
	a = m.M
	b = m.StepsLeft
	eA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eA {
		goto e
	}
	m.StepsLeft = b - 1
	Fn8924(m, 25625232, 4773, cL)
	a = m.M
	b = m.StepsLeft
	goto a
X:
	ez = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ez {
		goto e
	}
	m.StepsLeft = b - 1
	Fn8924(m, 25625232, 4773, f+8)
	a = m.M
	b = m.StepsLeft
	goto a
W:
	m.StepsLeft = b - 1
	Fn8560(m, f+8, l1)
	a = m.M
	b = m.StepsLeft
	goto a
br:
	eJ = *(*int32)(unsafe.Add(a, uint32(e)))
	eK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	m.T0[eK].(func(*base.Module, int32, int32))(m, eJ, I+2252)
	a = m.M
	b = m.StepsLeft
	bl = cR
	goto bs
bt:
	eL = *(*int32)(unsafe.Add(a, uint32(e)))
	eM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	m.T0[eM].(func(*base.Module, int32, int32))(m, eL, I+2253)
	a = m.M
	b = m.StepsLeft
	bm = cS
	goto bu
bv:
	eN = *(*int32)(unsafe.Add(a, uint32(e)))
	eO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	m.T0[eO].(func(*base.Module, int32, int32))(m, eN, 2252)
	a = m.M
	b = m.StepsLeft
	goto bw
by:
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	m.T0[eQ].(func(*base.Module, int32, int32))(m, eP, J+69320)
	a = m.M
	b = m.StepsLeft
	bo = cU
	goto bz
bA:
	eR = *(*int32)(unsafe.Add(a, uint32(e)))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	m.T0[eS].(func(*base.Module, int32, int32))(m, eR, J+69321)
	a = m.M
	b = m.StepsLeft
	bp = cV
	goto bB
p:
	aR = bQ - 1
	goto G
aQ:
	if x == 0 {
		u = 1114111
		goto d
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bq = eY - 2
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch aE {
	case 0:
		goto bC
	case 1:
		goto bD
	case 2:
		goto bE
	default:
		aF = -1
	}
q:
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	aR = 1114111
	goto G
bE:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(br+bq))))
	aF = e1
	goto q
bD:
	e0 = *(*int32)(unsafe.Add(a, uint32(br+bq<<2)))
	aF = e0
	goto q
bC:
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(br+bq<<1))))
	aF = eZ
	goto q
aS:
	c0 = base.B2i32(4096 <= k)
	goto aT
aU:
	c1 = 64
	if bt != 0 {
		goto bF
	}
	c2 = 1024
bG:
	c6 = k >> 6
	aK = 0
	L = c1
	c7 = aJ
	c8 = c2
	goto aZ
bF:
	c2 = c1
	goto bG
aV:
	c4 = 128
	goto aW
aX:
	ag = k + 512
	bK = bs
	bL = aG
	aQ = aH
	bM = aI
	bN = aJ
	goto F
aY:
	if aI != 0 {
		goto bH
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if x == 0 {
		bu = c5
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	bu = c5
I:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ag = k&-512 + 512
	bK = e4
	bL = bu
	aQ = t
	bM = 1
	bN = Z
	goto F
bH:
	if t == aH {
		bu = aG
		goto I
	}
	bQ = k
	goto p
a1:
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(cY+aK<<(uint(bv)%32)+O<<1))))
	D = e5
	goto a2
a3:
	ab = h + L
	ac = bw
	ad = aa
	ae = aL
	af = aM
	goto n
a4:
	if aM != 0 {
		goto bI
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if x == 0 {
		by = dc
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	by = dc
J:
	ab = (h + L) & (0 - L)
	ac = D
	ad = by
	ae = t
	af = 1
	goto n
bI:
	if t == aL {
		by = aa
		goto J
	}
	bQ = h
	goto p
a7:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(P+bz))))
	y = fb
	goto m
a6:
	fa = *(*int32)(unsafe.Add(a, uint32(bz+P<<2)))
	y = fa
	goto m
a5:
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(bz+P<<1))))
	y = e9
	goto m
a8:
	if aa != y {
		bQ = h
		goto p
	}
	o = aa
	aO = aL
	goto E
a9:
	aN = t
	goto ba
g:
	ab = aP
	ac = D
	ad = o
	ae = aO
	af = bA
	goto n
bb:
	aP = bB
	goto g
be:
	dj = P + bC
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+1)))
	if o != fh {
		u = h
		goto d
	}
	bH = h
	bI = dj + 2
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = bH + 2
	if dk&N != 0 {
		goto bK
	}
	aP = dk
	goto g
bd:
	dg = P<<2 + bC
	ff = *(*int32)(unsafe.Add(a, uint32(dg+4)))
	if ff != o {
		u = h
		goto d
	}
	bF = h
	bG = dg + 8
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = bF + 2
	if dh&N != 0 {
		goto bM
	}
	aP = dh
	goto g
bc:
	dd = P<<1 + bC
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(dd+2))))
	if o != fd {
		u = h
		goto d
	}
	bD = h
	bE = dd + 4
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = bD + 2
	if de&N == 0 {
		aP = de
		goto g
	}
	df = bD + 1
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	if fe == o {
		bD = df
		bE = bE + 2
		goto bN
	}
	u = df
	goto d
bM:
	di = bF + 1
	fg = *(*int32)(unsafe.Add(a, uint32(bG)))
	if fg == o {
		bF = di
		bG = bG + 4
		goto bL
	}
	u = di
	goto d
bK:
	dl = 1
	dm = bH + dl
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if fi == o {
		bH = dm
		bI = bI + dl
		goto bJ
	}
	u = dm
	goto d
bi:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(bO+bP))))
	ah = fn
	goto o
bh:
	fm = *(*int32)(unsafe.Add(a, uint32(bP+bO<<2)))
	ah = fm
	goto o
bg:
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(bP+bO<<1))))
	ah = fl
	goto o
bj:
	dp = t
	goto bk
bl:
	dq = 1114111
	goto bm
bn:
	dr = f + 8
	ds = aR
	dt = aB
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = *(*int32)(unsafe.Add(a, uint32(dr)))
	fq = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	m.StepsLeft = b - 1
	m.T0[fq].(func(*base.Module, int32, int32))(m, fp, dt)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	Q = ds + 1
	z = aD + 12
	du = 0
	if 1114111 < uint32(Q) {
		q = -1
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if fr <= Q {
		goto bP
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	dw = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)+36))
	l = Q
	bT = dw
	aU = du
	aV = v
	aW = du
	aX = dw
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	if bU != 0 {
		goto bR
	}
	dx = 0
bS:
	if base.B2i32(65535 < l)|dx == 0 {
		goto bT
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if bU != 0 {
		goto bU
	}
	dB = 2040
bV:
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(dA+int32(uint32(l)>>13)&524286+dB))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(dA+int32(uint32(l)>>8)&62+fw<<1))))
	if base.B2i32(aX != ai)|base.B2i32(l-Q < 512) == 0 {
		goto bW
	}
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+30)))
	if fx == ai {
		goto bX
	}
	dD = int32(uint32(l)>>4) & 31
	aY = ai
	R = 16
	dE = ai
	dF = 32
bY:
	bW = 1
	S = R - bW
	i = l
	bX = bT
	aj = aU
	aZ = aV
	T = dD
	a0 = aW
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aY) <= 32767 {
		goto b0
	}
	bY = 1
	dG = dv + aY&32767<<(uint(bW)%32) + T&2147483640<<(uint(bY)%32) + T>>3<<(uint(bY)%32)
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(dG))))
	dH = T << (uint(bY) % 32) & 14
	dI = 2
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(dH+dG+dI))))
	E = fA<<(uint(dH+dI)%32)&196608 | fB
b1:
	if base.B2i32(E != bX)|base.B2i32(i-Q < R) == 0 {
		goto b2
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if fC == E {
		goto b3
	}
	U = E + i&S
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch aS {
	case 0:
		goto b4
	case 1:
		goto b5
	case 2:
		goto b6
	default:
		A = -1
	}
r:
	if a0 != 0 {
		goto b7
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if A == fG {
		goto b8
	}
	a1 = A
b9:
	if z == 0 {
		p = A
		a2 = a1
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	p = A
	a2 = a1
K:
	b1 = 1
	b2 = i + b1
	if b2&S == 0 {
		goto ca
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch aS {
	case 0:
		goto cb
	case 1:
		goto cc
	case 2:
		goto cd
	default:
	}
	if p != -1 {
		q = i
		goto c
	}
	dU = b2
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = dU + 1
	if ca&S != 0 {
		dU = ca
		goto ce
	}
	ak = ca
	al = E
	am = -1
	an = a2
	ao = b1
s:
	dV = T + 1
	if dV < dF {
		i = ak
		bX = al
		aj = am
		aZ = an
		T = dV
		a0 = ao
		goto bZ
	}
	ap = ak
	cb = al
	cc = am
	a4 = an
	cd = ao
	ce = dE
L:
	fN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ap < fN {
		l = ap
		bT = cb
		aU = cc
		aV = a4
		aW = cd
		aX = ce
		goto bQ
	}
	fO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cf = fO - 2
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch aS {
	case 0:
		goto cf
	case 1:
		goto cg
	case 2:
		goto ch
	default:
		aq = -1
	}
t:
	fS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aq == fS {
		goto ci
	}
	dW = aq
cj:
	if a4 == dW {
		goto ck
	}
	dX = ap - 1
cl:
	q = dX
c:
	a5 = q
M:
	if 0 <= a5 {
		ds = a5
		dt = Q
		goto bO
	}
	goto bo
u:
	a5 = ch - 1
	goto M
bP:
	if z == 0 {
		q = 1114111
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bR = fs - 2
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch aS {
	case 0:
		goto cm
	case 1:
		goto cn
	case 2:
		goto co
	default:
		aT = -1
	}
v:
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	a5 = 1114111
	goto M
co:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(bS+bR))))
	aT = fv
	goto v
cn:
	fu = *(*int32)(unsafe.Add(a, uint32(bS+bR<<2)))
	aT = fu
	goto v
cm:
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(bS+bR<<1))))
	aT = ft
	goto v
bR:
	dx = base.B2i32(4096 <= l)
	goto bS
bT:
	dy = 64
	if bU != 0 {
		goto cp
	}
	dz = 1024
cq:
	dD = l >> 6
	aY = 0
	R = dy
	dE = aX
	dF = dz
	goto bY
cp:
	dz = dy
	goto cq
bU:
	dB = 128
	goto bV
bW:
	ap = l + 512
	cb = bT
	cc = aU
	a4 = aV
	cd = aW
	ce = aX
	goto L
bX:
	if aW != 0 {
		goto cr
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if z == 0 {
		bV = dC
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	bV = dC
N:
	fy = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ap = l&-512 + 512
	cb = fy
	cc = bV
	a4 = v
	cd = 1
	ce = ai
	goto L
cr:
	if v == aV {
		bV = aU
		goto N
	}
	ch = l
	goto u
b0:
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(dv+aY<<(uint(bW)%32)+T<<1))))
	E = fz
	goto b1
b2:
	ak = i + R
	al = bX
	am = aj
	an = aZ
	ao = a0
	goto s
b3:
	if a0 != 0 {
		goto cs
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if z == 0 {
		bZ = dJ
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	bZ = dJ
O:
	ak = (i + R) & (0 - R)
	al = E
	am = bZ
	an = v
	ao = 1
	goto s
cs:
	if v == aZ {
		bZ = aj
		goto O
	}
	ch = i
	goto u
b6:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(U+b0))))
	A = fF
	goto r
b5:
	fE = *(*int32)(unsafe.Add(a, uint32(b0+U<<2)))
	A = fE
	goto r
b4:
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(b0+U<<1))))
	A = fD
	goto r
b7:
	if aj != A {
		ch = i
		goto u
	}
	p = aj
	a2 = aZ
	goto K
b8:
	a1 = v
	goto b9
h:
	ak = a3
	al = E
	am = p
	an = a2
	ao = b1
	goto s
ca:
	a3 = b2
	goto h
cd:
	dQ = U + b3
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+1)))
	if p != fL {
		q = i
		goto c
	}
	b8 = i
	b9 = dQ + 2
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = b8 + 2
	if dR&S != 0 {
		goto cu
	}
	a3 = dR
	goto h
cc:
	dN = U<<2 + b3
	fJ = *(*int32)(unsafe.Add(a, uint32(dN+4)))
	if fJ != p {
		q = i
		goto c
	}
	b6 = i
	b7 = dN + 8
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = b6 + 2
	if dO&S != 0 {
		goto cw
	}
	a3 = dO
	goto h
cb:
	dK = U<<1 + b3
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(dK+2))))
	if p != fH {
		q = i
		goto c
	}
	b4 = i
	b5 = dK + 4
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = b4 + 2
	if dL&S == 0 {
		a3 = dL
		goto h
	}
	dM = b4 + 1
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	if fI == p {
		b4 = dM
		b5 = b5 + 2
		goto cx
	}
	q = dM
	goto c
cw:
	dP = b6 + 1
	fK = *(*int32)(unsafe.Add(a, uint32(b7)))
	if fK == p {
		b6 = dP
		b7 = b7 + 4
		goto cv
	}
	q = dP
	goto c
cu:
	dS = 1
	dT = b8 + dS
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if fM == p {
		b8 = dT
		b9 = b9 + dS
		goto ct
	}
	q = dT
	goto c
ch:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(cf+cg))))
	aq = fR
	goto t
cg:
	fQ = *(*int32)(unsafe.Add(a, uint32(cg+cf<<2)))
	aq = fQ
	goto t
cf:
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(cg+cf<<1))))
	aq = fP
	goto t
ci:
	dW = v
	goto cj
ck:
	dX = 1114111
	goto cl
w:
	aA = cJ - 1
	goto C
ai:
	if B == 0 {
		s = 1114111
		goto b
	}
	fY = *(*int32)(unsafe.Add(a, _consts[68]))
	cj = fY - 2
	ck = *(*int32)(unsafe.Add(a, _consts[67]))
	switch a6 {
	case 0:
		goto cy
	case 1:
		goto cz
	case 2:
		goto cA
	default:
		a7 = -1
	}
x:
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	aA = 1114111
	goto C
cA:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(ck+cj))))
	a7 = f1
	goto x
cz:
	f0 = *(*int32)(unsafe.Add(a, uint32(ck+cj<<2)))
	a7 = f0
	goto x
cy:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(ck+cj<<1))))
	a7 = fZ
	goto x
ak:
	d2 = base.B2i32(4096 <= n)
	goto al
am:
	d3 = 64
	if cm != 0 {
		goto cB
	}
	d4 = 1024
cC:
	d8 = n >> 6
	bc = 0
	V = d3
	d9 = bb
	ea = d4
	goto ar
cB:
	d4 = d3
	goto cC
an:
	d6 = 128
	goto ao
ap:
	ay = n + 512
	cD = cl
	cE = a8
	bi = a9
	cF = ba
	cG = bb
	goto B
aq:
	if ba != 0 {
		goto cD
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[63]))
	if B == 0 {
		cn = d7
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = w
	cn = d7
P:
	f4 = *(*int32)(unsafe.Add(a, _consts[66]))
	ay = n&-512 + 512
	cD = f4
	cE = cn
	bi = w
	cF = 1
	cG = ar
	goto B
cD:
	if w == a9 {
		cn = a8
		goto P
	}
	cJ = n
	goto w
at:
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(d0+bc<<(uint(co)%32)+X<<1))))
	G = f5
	goto au
av:
	at = j + V
	au = cp
	av = as
	aw = bd
	ax = be
	goto k
aw:
	if be != 0 {
		goto cE
	}
	ee = *(*int32)(unsafe.Add(a, _consts[63]))
	if B == 0 {
		cr = ee
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = w
	cr = ee
Q:
	at = (j + V) & (0 - V)
	au = G
	av = cr
	aw = w
	ax = 1
	goto k
cE:
	if w == bd {
		cr = as
		goto Q
	}
	cJ = j
	goto w
az:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(Y+cs))))
	C = gb
	goto j
ay:
	ga = *(*int32)(unsafe.Add(a, uint32(cs+Y<<2)))
	C = ga
	goto j
ax:
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(cs+Y<<1))))
	C = f9
	goto j
aA:
	if as != C {
		cJ = j
		goto w
	}
	r = as
	bg = bd
	goto A
aB:
	bf = w
	goto aC
i:
	at = bh
	au = G
	av = r
	aw = bg
	ax = ct
	goto k
aD:
	bh = cu
	goto i
aG:
	el = Y + cv
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(el)+1)))
	if r != gh {
		s = j
		goto b
	}
	cA = j
	cB = el + 2
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = cA + 2
	if em&W != 0 {
		goto cG
	}
	bh = em
	goto i
aF:
	ei = Y<<2 + cv
	gf = *(*int32)(unsafe.Add(a, uint32(ei+4)))
	if gf != r {
		s = j
		goto b
	}
	cy = j
	cz = ei + 8
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = cy + 2
	if ej&W != 0 {
		goto cI
	}
	bh = ej
	goto i
aE:
	ef = Y<<1 + cv
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(ef+2))))
	if r != gd {
		s = j
		goto b
	}
	cw = j
	cx = ef + 4
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = cw + 2
	if eg&W == 0 {
		bh = eg
		goto i
	}
	eh = cw + 1
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(cx))))
	if ge == r {
		cw = eh
		cx = cx + 2
		goto cJ
	}
	s = eh
	goto b
cI:
	ek = cy + 1
	gg = *(*int32)(unsafe.Add(a, uint32(cz)))
	if gg == r {
		cy = ek
		cz = cz + 4
		goto cH
	}
	s = ek
	goto b
cG:
	en = 1
	eo = cA + en
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if gi == r {
		cA = eo
		cB = cB + en
		goto cF
	}
	s = eo
	goto b
aK:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(cH+cI))))
	az = gn
	goto l
aJ:
	gm = *(*int32)(unsafe.Add(a, uint32(cI+cH<<2)))
	az = gm
	goto l
aI:
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(cI+cH<<1))))
	az = gl
	goto l
aL:
	er = w
	goto aM
aN:
	es = 1114111
	goto aO
aP:
	gq = *(*int32)(unsafe.Add(a, uint32(dY)))
	gr = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	m.StepsLeft = b - 1
	m.T0[gr].(func(*base.Module, int32, int32))(m, gq, F<<4)
	a = m.M
	b = m.StepsLeft
	if uint32(aA) < 69631 {
		F = aA + 1
		goto ah
	}
	goto D
	goto D
}
func Fn8792(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var dh, d, o, di, bt, f, dj, dk, bu, bv, dl, bw, ah, bx, dm, by int32
	var ai, L, dn, bz, aj, ak, bA, al, do, g, z, dp, bB, bC, dq, dr int32
	var ds, dt, bD, du, bE, dv, bF, dw, dx, am, bG, N, an, ao, dy, h int32
	var dz, dA, bH, bI, bJ, bK, bL, ap, dB, dC, A, dD, dE, b, dF, aq int32
	var bM, dG, dH, bN, dI, dJ, dK, dL, ar, bO, bP, dM, dN, O, as, r int32
	var bQ, B, p, bR, P, dO, at, au, av, aw, C, bS, bT, ax, ay, az int32
	var D, aA, aB, dP, dQ, bU, s, i, dR, bV, bW, bX, aC, bY, dS, bZ int32
	var aD, aE, b0, dT, b1, dU, dV, b2, b3, t, Q, aF, aG, b4, dW, b5 int32
	var dX, dY, b6, b7, aH, R, dZ, b8, b9, aI, ca, cb, cc, E, aJ, cd int32
	var j, S, ce, cf, cg, aK, aL, ch, d0, d1, d2, ci, cj, u, aM, T int32
	var aN, aO, ck, d3, cl, d4, d5, cm, cn, F, U, V, co, W, cp, aP int32
	var d6, d7, d8, d9, ea, c, eb, aQ, ec, aR, cq, ed, ee, cr, ef, eg int32
	var eh, ei, aS, cs, ct, ej, ek, X, aT, v, cu, G, q, cv, Y, el int32
	var aU, aV, aW, aX, H, cw, cx, aY, aZ, a0, I, a1, a2, em, en, cy int32
	var w, k, eo, cz, cA, cB, a3, cC, ep, cD, a4, a5, cE, eq, cF, er int32
	var es, cG, cH, x, Z, a6, a7, cI, et, cJ, eu, ev, cK, cL, a8, aa int32
	var ew, cM, cN, a9, cO, cP, cQ, J, ba, cR, l, ab, cS, cT, cU, bb int32
	var bc, cV, ex, ey, ez, cW, cX, y, bd, ac, be, bf, cY, eA, cZ, eB int32
	var eC, c0, c1, K, ad, ae, c2, af, c3, bg, eD, bh, bi, bj, bk, eE int32
	var c4, eF, eG, c5, c6, eH, bl, c7, bm, eI, n, ag, eJ, bn, c8, eK int32
	var c9, eL, eM, eN, eO, da, eP, db, eQ, dc, eR, eS, eT, eU, dd, eV int32
	var de, eW, df, eX, bo int32
	var bp, dg, bq, br, bs int64
	_ = ea
	dh = m.G0
	d = dh - 688
	m.G0 = d
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if base.B2i32(uint32(o) < 32)|o&17 != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bt = base.I32_extend16_s(o)
	if bt < 0 {
		goto I
	}
	f = bt >> 5
J:
	if o&8 != 0 {
		goto K
	}
	if o&4 == 0 {
		goto L
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(dj-4)))
	*(*int32)(unsafe.Add(a, uint32(d)+684)) = 0
	if dk != 1 {
		goto m
	}
M:
	if 59 <= f {
		goto n
	}
	bu = 0
N:
	bv = l0 + 6
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bw = o & 2
	if bw != 0 {
		goto O
	}
	ah = dl
P:
	if f <= 0 {
		goto o
	}
	bx = f << 1
	if bx == 0 {
		goto o
	}
	base.MemoryCopy(m, d+48, ah, bx)
o:
	if bu == 0 {
		goto Q
	}
	ai = 29
	L = 0
	m.StepsLeft = e - 1
	dn = Fn8754(m, l0, ai, ai, L, L, L)
	a = m.M
	e = m.StepsLeft
	if dn == L {
		goto a
	}
	bz = bv
	aj = ai
R:
	ak = 0
	bA = d + 48
	al = d + 684
	do = m.G0
	g = do - 32
	m.G0 = g
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bp
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bp
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	m.StepsLeft = e - 1
	z = Fn8898(m, l1, ak, bz, aj, bA, g+4, f, ak, al)
	a = m.M
	e = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, uint32(al)))
	if ak < dp {
		goto p
	}
	if z <= aj {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = 15
p:
	m.G0 = g + 32
	bB = *(*int32)(unsafe.Add(a, uint32(d)+684))
	if bB <= 0 {
		goto S
	}
	if bB == 15 {
		bi = z
		bj = d + 48
		goto q
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ds&4 == 0 {
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bD = dt - 4
	du = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = du - 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	if bE != 0 {
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bF = dv - 4
	if bF == 25542640 {
		goto f
	}
	m.StepsLeft = e - 1
	Fn1062(m, bF)
	a = m.M
	e = m.StepsLeft
f:
	dw = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(dw)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
a:
	m.G0 = d + 688
	m.StepsLeft = e
	return
I:
	f = di
	goto J
g:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+460))
	if base.B2i32(bo == am)|base.B2i32(bo == 25542640) != 0 {
		goto a
	}
	m.StepsLeft = e - 1
	Fn1062(m, bo)
	a = m.M
	e = m.StepsLeft
	goto a
r:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if eT&4 == 0 {
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dd = eU - 4
	eV = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = eV - 1
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	if de != 0 {
		goto h
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	df = eW - 4
	if df == 25542640 {
		goto h
	}
	m.StepsLeft = e - 1
	Fn1062(m, df)
	a = m.M
	e = m.StepsLeft
h:
	eX = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(eX)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto g
s:
	eS = *(*int32)(unsafe.Add(a, uint32(d)+684))
	if eS <= 0 {
		goto g
	}
	goto r
q:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(d)+460)) = bk
	m.StepsLeft = e - 1
	eE = Fn8754(m, l0, bi, bi, bk, d+460, 1)
	a = m.M
	e = m.StepsLeft
	if eE == bk {
		goto a
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+684)) = c4
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	c5 = eG & 2
	if c5 != 0 {
		goto T
	}
	c6 = eF
U:
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c5 != 0 {
		goto V
	}
	bl = eH
W:
	c7 = 0
	bm = d + 684
	eI = m.G0
	n = eI - 32
	m.G0 = n
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bs
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bs
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = f
	m.StepsLeft = e - 1
	ag = Fn8898(m, l1, c4, c6, bl, bj, n+4, f, c7, bm)
	a = m.M
	e = m.StepsLeft
	eJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if c7 < eJ {
		goto t
	}
	if ag <= bl {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = 15
t:
	m.G0 = n + 32
	bn = *(*int32)(unsafe.Add(a, uint32(d)+460))
	c8 = 0
	if base.B2i32(bn == c8)|base.B2i32(bn == 25542640) == c8 {
		goto X
	}
Y:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+684))
	if eK <= 0 {
		goto Z
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if eN&4 == 0 {
		goto i
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	da = eO - 4
	eP = *(*int32)(unsafe.Add(a, uint32(da)))
	db = eP - 1
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	if db != 0 {
		goto i
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dc = eQ - 4
	if dc == 25542640 {
		goto i
	}
	m.StepsLeft = e - 1
	Fn1062(m, dc)
	a = m.M
	e = m.StepsLeft
i:
	eR = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(eR)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto a
n:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(d)+468)) = dg
	*(*int32)(unsafe.Add(a, uint32(d)+464)) = 100
	am = d + 484
	*(*int32)(unsafe.Add(a, uint32(d)+460)) = am
	*(*int64)(unsafe.Add(a, uint32(d)+476)) = dg
	bG = 200
	if o&2 != 0 {
		goto aa
	}
	N = dx
ab:
	an = d + 460
	ao = d + 684
	dy = m.G0
	h = dy - 32
	m.G0 = h
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bq
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bq
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = f
	m.StepsLeft = e - 1
	dz = Fn8898(m, l1, 16384, d+48, bG, N, h+4, f, an, ao)
	a = m.M
	e = m.StepsLeft
	dA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 0 < dA {
		goto j
	}
	if dz <= bG {
		goto ac
	}
	bI = 15
ad:
	*(*int32)(unsafe.Add(a, uint32(ao))) = bI
j:
	m.G0 = h + 32
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+684))
	if bJ <= 0 {
		goto ae
	}
	if bJ != 15 {
		goto r
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+472))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+460))
	if base.B2i32(bh == am)|base.B2i32(bh == 25542640) == 0 {
		goto af
	}
ag:
	bi = f + eD
	bj = N
	goto q
m:
	if 28 < f {
		goto n
	}
	bu = 1
	goto N
K:
	*(*int32)(unsafe.Add(a, uint32(d)+684)) = 0
	goto m
L:
	*(*int32)(unsafe.Add(a, uint32(d)+684)) = 0
	goto M
O:
	ah = bv
	goto P
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bw != 0 {
		goto ah
	}
	by = dm
ai:
	bz = ah
	aj = by
	goto R
ah:
	by = 29
	goto ai
S:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if !(z <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
		dr = bC | 65504
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(dr)
		goto a
	}
	dq = bC&31 | z<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(dq)
	goto a
aa:
	N = l0 + 6
	goto ab
ac:
	if an == 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if bH <= 0 {
		goto j
	}
	bI = bH
	goto ad
ae:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+472))
	if 0 < bK {
		goto aj
	}
ak:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(d)+26)) = br
	dC = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(dC)
	A = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	dD = *(*int32)(unsafe.Add(a, uint32(d)+468))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dD
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	dE = *(*int32)(unsafe.Add(a, uint32(d)+460))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dE
	*(*int64)(unsafe.Add(a, uint32(d)+34)) = br
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = br
	b = d + 8
	dF = *(*int32)(unsafe.Add(a, uint32(d+684)))
	if A < dF {
		W = A
		goto c
	}
	aq = d + 26
	bM = int32(*(*int8)(unsafe.Add(a, uint32(b)+18)))
	if 0 < bM {
		goto al
	}
	ar = 0
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.B2i32(bM == ar)|base.B2i32(bO <= ar) == ar {
		goto am
	}
	dN = 1
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(dN)
	O = bO
an:
	if 0 < O {
		goto ao
	}
ap:
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r <= as {
		goto u
	}
	bQ = 1
	B = as + bQ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	bR = as << (uint(bQ) % 32)
	P = int32(*(*uint16)(unsafe.Add(a, uint32(p+bR))))
	if uint32(P) <= 4095 {
		goto aq
	}
	s = B
	i = P
ar:
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(dR)
	if uint32(i) <= 28671 {
		goto as
	}
	bZ = int32(uint32(i) >> 6)
	aD = bZ & 63
	if uint32(aD) < 61 {
		t = s
		Q = aD
		goto v
	}
	aE = p + s<<1
	if aD == 61 {
		goto at
	}
	b1 = 2
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(aE+b1))))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	b2 = s + b1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b2
	b3 = 32767
	t = b2
	Q = dU&b3 | (bZ<<30&1073741824 | dV&b3<<15)
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	aF = i & 63
	if uint32(aF) < 61 {
		aH = t
		R = aF
		goto w
	}
	aG = p + t<<1
	if aF == 61 {
		goto au
	}
	b5 = 2
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(aG+b5))))
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	b6 = t + b5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	b7 = 32767
	aH = b6
	R = dX&b7 | (i<<30&1073741824 | dY&b7<<15)
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if dZ != 0 {
		aI = aH
		ca = Q
		cb = R
		goto x
	}
d:
	aP = 1
y:
	if aP == 0 {
		goto s
	}
av:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = e - 1
	ea = Fn8759(m, l0, d6, d7, d+48, d8, d9)
	a = m.M
	e = m.StepsLeft
	c = d + 8
	eb = int32(*(*int8)(unsafe.Add(a, uint32(d)+24)))
	aQ = 0
	ec = *(*int32)(unsafe.Add(a, uint32(d+684)))
	if aQ < ec {
		af = aQ
		goto e
	}
	aR = d + 26
	cq = int32(*(*int8)(unsafe.Add(a, uint32(c)+18)))
	if 0 < cq {
		goto aw
	}
	aS = 0
	cs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(cq == aS)|base.B2i32(cs <= aS) == aS {
		goto ax
	}
	ek = 1
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(ek)
	X = cs
ay:
	if 0 < X {
		goto az
	}
aA:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v <= aT {
		goto z
	}
	cu = 1
	G = aT + cu
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	cv = aT << (uint(cu) % 32)
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(q+cv))))
	if uint32(Y) <= 4095 {
		goto aB
	}
	w = G
	k = Y
aC:
	eo = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(eo)
	if uint32(k) <= 28671 {
		goto aD
	}
	cD = int32(uint32(k) >> 6)
	a4 = cD & 63
	if uint32(a4) < 61 {
		x = w
		Z = a4
		goto A
	}
	a5 = q + w<<1
	if a4 == 61 {
		goto aE
	}
	cF = 2
	er = int32(*(*uint16)(unsafe.Add(a, uint32(a5+cF))))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	cG = w + cF
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cG
	cH = 32767
	x = cG
	Z = er&cH | (cD<<30&1073741824 | es&cH<<15)
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z
	a6 = k & 63
	if uint32(a6) < 61 {
		a8 = x
		aa = a6
		goto B
	}
	a7 = q + x<<1
	if a6 == 61 {
		goto aF
	}
	cJ = 2
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(a7+cJ))))
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	cK = x + cJ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cK
	cL = 32767
	a8 = cK
	aa = eu&cL | (k<<30&1073741824 | ev&cL<<15)
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aa
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if ew != 0 {
		a9 = a8
		cO = Z
		cP = aa
		goto C
	}
b:
	bg = 1
D:
	if bg != 0 {
		goto av
	}
	goto s
aj:
	bL = bK + f
	ap = 0
	m.StepsLeft = e - 1
	dB = Fn8754(m, l0, bL, bL, 1, ap, ap)
	a = m.M
	e = m.StepsLeft
	if dB == ap {
		goto g
	}
	goto ak
u:
	cp = 0
	*(*uint16)(unsafe.Add(a, uint32(aq)+8)) = uint16(cp)
	*(*int64)(unsafe.Add(a, uint32(aq))) = 0
	aP = cp
	goto y
c:
	aP = W
	goto y
al:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dG + dH
	bN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if dI != 0 {
		goto aG
	}
aH:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dK + bN
	dL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = dL
	goto an
aG:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dJ + bN
	goto aH
am:
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bP)
	dM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dM + bP
	goto d
ao:
	if O == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O - 1
	goto d
aq:
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(dO)
	at = P + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	if r <= B {
		az = B
		D = at
		aA = P
		aB = A
		goto E
	}
	au = B
	av = at
	aw = bR + p + 2
aI:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	bS = base.B2i32(4095 < uint32(C))
	if 4095 < uint32(C) {
		az = au
		D = av
		aA = C
		aB = bS
		goto E
	}
	bT = 1
	ax = au + bT
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ay = av + C + bT
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	if ax != r {
		au = ax
		av = ay
		aw = aw + 2
		goto aI
	}
	az = r
	D = ay
	aA = C
	aB = bS
E:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	dP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dP + D
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dQ + D
	if aB == 0 {
		goto u
	}
	bU = az + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	s = bU
	i = aA
	goto ar
x:
	if r <= aI {
		goto d
	}
	cc = 1
	E = aI
	aJ = ca
	cd = cb
aJ:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(p+E<<1))))
	if uint32(j) < 4096 {
		W = cc
		goto c
	}
	S = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if uint32(j) <= 28671 {
		goto aK
	}
	cg = int32(uint32(j) >> 6)
	aK = cg & 63
	if uint32(aK) < 61 {
		u = S
		aM = aK
		goto F
	}
	aL = p + S<<1
	if aK == 61 {
		goto aL
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(aL+2))))
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	ci = E + 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ci
	cj = 32767
	u = ci
	aM = d1&cj | (cg<<30&1073741824 | d2&cj<<15)
F:
	T = aM + aJ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	aN = j & 63
	if uint32(aN) < 61 {
		goto aM
	}
	aO = p + u<<1
	if aN == 61 {
		goto aN
	}
	cl = 2
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(aO+cl))))
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	cm = u + cl
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	cn = 32767
	F = cm
	U = d4&cn | (j<<30&1073741824 | d5&cn<<15)
	V = T
k:
	co = U + cd
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = co
	if F < r {
		E = F
		aJ = V
		cd = co
		goto aJ
	}
	W = cc
	goto c
aO:
	b8 = aC * bY
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b8
	b9 = aC * bV
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b9
	aI = s
	ca = b9
	cb = b8
	goto x
as:
	bV = int32(uint32(i) >> 12)
	bW = 1
	bX = i & 511
	aC = bX + bW
	bY = int32(uint32(i)>>9) & 7
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if dS != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bV
	if bX == 0 {
		W = bW
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC
	goto d
at:
	b0 = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b0
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	t = b0
	Q = dT & 32767
	goto v
au:
	b4 = t + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	aH = b4
	R = dW & 32767
	goto w
aK:
	ce = j&511 + 1
	cf = ce*int32(uint32(j)>>12) + aJ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cf
	F = S
	U = int32(uint32(j)>>9) & 7 * ce
	V = cf
	goto k
aL:
	ch = E + 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	u = ch
	aM = d0 & 32767
	goto F
aM:
	F = u
	U = aN
	V = T
	goto k
aN:
	ck = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ck
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	F = ck
	U = d3 & 32767
	V = T
	goto k
z:
	c3 = 0
	*(*uint16)(unsafe.Add(a, uint32(aR)+8)) = uint16(c3)
	*(*int64)(unsafe.Add(a, uint32(aR))) = 0
	bg = c3
	goto D
e:
	bg = af
	goto D
aw:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ed + ee
	cr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if ef != 0 {
		goto aP
	}
aQ:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eh + cr
	ei = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = ei
	goto ay
aP:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eg + cr
	goto aQ
ax:
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ct)
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ej + ct
	goto b
az:
	if X == 1 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X - 1
	goto b
aB:
	el = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(el)
	aU = Y + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aU
	if v <= G {
		a0 = G
		I = aU
		a1 = Y
		a2 = aQ
		goto G
	}
	aV = G
	aW = aU
	aX = cv + q + 2
aR:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	cw = base.B2i32(4095 < uint32(H))
	if 4095 < uint32(H) {
		a0 = aV
		I = aW
		a1 = H
		a2 = cw
		goto G
	}
	cx = 1
	aY = aV + cx
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aY
	aZ = aW + H + cx
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aZ
	if aY != v {
		aV = aY
		aW = aZ
		aX = aX + 2
		goto aR
	}
	a0 = v
	I = aZ
	a1 = H
	a2 = cw
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	if eb == 0 {
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = em + I
	en = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = en + I
	if a2 == 0 {
		goto z
	}
	cy = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cy
	w = cy
	k = a1
	goto aC
C:
	if v <= a9 {
		goto b
	}
	cQ = 1
	J = a9
	ba = cO
	cR = cP
aS:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(q+J<<1))))
	if uint32(l) < 4096 {
		af = cQ
		goto e
	}
	ab = J + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	if uint32(l) <= 28671 {
		goto aT
	}
	cU = int32(uint32(l) >> 6)
	bb = cU & 63
	if uint32(bb) < 61 {
		y = ab
		bd = bb
		goto H
	}
	bc = q + ab<<1
	if bb == 61 {
		goto aU
	}
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(bc+2))))
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	cW = J + 3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cW
	cX = 32767
	y = cW
	bd = ey&cX | (cU<<30&1073741824 | ez&cX<<15)
H:
	ac = bd + ba
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac
	be = l & 63
	if uint32(be) < 61 {
		goto aV
	}
	bf = q + y<<1
	if be == 61 {
		goto aW
	}
	cZ = 2
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(bf+cZ))))
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	c0 = y + cZ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c0
	c1 = 32767
	K = c0
	ad = eB&c1 | (l<<30&1073741824 | eC&c1<<15)
	ae = ac
l:
	c2 = ad + cR
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c2
	if K < v {
		J = K
		ba = ae
		cR = c2
		goto aS
	}
	af = cQ
	goto e
aX:
	cM = a3 * cC
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cM
	cN = a3 * cz
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cN
	a9 = w
	cO = cN
	cP = cM
	goto C
aD:
	cz = int32(uint32(k) >> 12)
	cA = 1
	cB = k & 511
	a3 = cB + cA
	cC = int32(uint32(k)>>9) & 7
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if ep != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cC
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cz
	if cB == 0 {
		af = cA
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a3
	goto b
aE:
	cE = w + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cE
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	x = cE
	Z = eq & 32767
	goto A
aF:
	cI = x + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cI
	et = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	a8 = cI
	aa = et & 32767
	goto B
aT:
	cS = l&511 + 1
	cT = cS*int32(uint32(l)>>12) + ba
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cT
	K = ab
	ad = int32(uint32(l)>>9) & 7 * cS
	ae = cT
	goto l
aU:
	cV = J + 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cV
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	y = cV
	bd = ex & 32767
	goto H
aV:
	K = y
	ad = be
	ae = ac
	goto l
aW:
	cY = y + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cY
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	K = cY
	ad = eA & 32767
	ae = ac
	goto l
af:
	m.StepsLeft = e - 1
	Fn1062(m, bh)
	a = m.M
	e = m.StepsLeft
	goto ag
T:
	c6 = l0 + 6
	goto U
V:
	bl = 29
	goto W
X:
	m.StepsLeft = e - 1
	Fn1062(m, bn)
	a = m.M
	e = m.StepsLeft
	goto Y
Z:
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if !(ag <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
		eM = c9 | 65504
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(eM)
		goto a
	}
	eL = c9&31 | ag<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(eL)
	goto a
}
func Fn8945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, aI, c, aJ, aK, A, l, aL, u, ab, aM, B, C, aN, n, D int32
	var ac, E, ad, aO, aP, aQ, aR, aS, aT, ae, af, F, aU, aV, i, ag int32
	var ah, ai, G, aj, ak, v, aW, g, h, aX, w, al, aY, H, I, aZ int32
	var o, J, am, K, an, a0, a1, a2, a3, d, ao, ap, aq, a4, a5, a6 int32
	var a7, a8, a9, L, ar, x, as, j, ba, e, bb, bc, at, au, N, bd int32
	var be, bf, bg, bh, y, bi, av, bj, aw, O, bk, ax, bl, bm, bn, bo int32
	var bp, bq, br, bs, p, P, ay, Q, az, bt, q, R, aA, S, aB, bu int32
	var r, T, aC, U, aD, bv, s, V, aE, W, aF, f, bw, t, X, aG int32
	var Y, aH, Z, bx, k, by, bz, z int32
	var bA, bB int64
	aa = 0
	aI = m.G0
	c = aI - 288
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aa < aJ {
		z = aa
		goto c
	}
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 25543456
	A = l0 + 12
	l = c + 252
	aL = m.G0
	u = aL - 32
	m.G0 = u
	ab = *(*int32)(unsafe.Add(a, _consts[75]))
	if ab == 0 {
		goto p
	}
	B = ab
q:
	if l == B {
		goto r
	}
	C = c + 256
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aN != 2 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if n == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = 0
	if base.B2i32(D == ac)|base.B2i32(D == 25542640) == ac {
		goto s
	}
t:
	E = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ad = 0
	if base.B2i32(E == ad)|base.B2i32(E == 25542640) == ad {
		goto u
	}
v:
	if n == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
d:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aO)
	m.StepsLeft = b - 1
	Fn8478(m, C, B+4)
	a = m.M
	b = m.StepsLeft
r:
	m.G0 = u + 32
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if aP != 0 {
		goto w
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	switch aS {
	case 0:
		F = 8637602
		goto e
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 288
	m.StepsLeft = b
	return z
p:
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = 0
	m.StepsLeft = b - 1
	aM = Fn8475(m, u+28)
	a = m.M
	b = m.StepsLeft
	B = aM
	goto q
s:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto v
a:
	*(*int32)(unsafe.Add(a, uint32(l))) = 25543456
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	if bw != 2 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if t == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aG = 0
	if base.B2i32(X == aG)|base.B2i32(X == 25542640) == aG {
		goto z
	}
A:
	Y = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aH = 0
	if base.B2i32(Y == aH)|base.B2i32(Y == 25542640) == aH {
		goto B
	}
C:
	if t == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
f:
	Z = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Z < bx {
		z = Z
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(k))) = 25857544
	z = k
	goto c
n:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah <= ag {
		goto E
	}
	ai = ag
F:
	if ai == 0 {
		goto G
	}
	aj = 0
	m.StepsLeft = b - 1
	ak = Fn899(m, i, 25838104, 25838028, aj)
	a = m.M
	b = m.StepsLeft
	if ak == aj {
		f = i
		goto a
	}
	v = 0
	m.StepsLeft = b - 1
	aW = Fn8485(m, c+216, 8637602, v, v, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn9063(m, ak, aW)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+184)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 25543456
	h = c + 180
	aX = m.G0
	w = aX - 32
	m.G0 = w
	al = *(*int32)(unsafe.Add(a, _consts[75]))
	if al == 0 {
		goto H
	}
	H = al
I:
	if h == H {
		goto J
	}
	I = c + 184
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aZ != 2 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if o == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = 0
	if base.B2i32(J == am)|base.B2i32(J == 25542640) == am {
		goto K
	}
L:
	K = *(*int32)(unsafe.Add(a, uint32(o)+4))
	an = 0
	if base.B2i32(K == an)|base.B2i32(K == 25542640) == an {
		goto M
	}
N:
	if o == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
g:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(a0)
	m.StepsLeft = b - 1
	Fn8478(m, I, H+4)
	a = m.M
	b = m.StepsLeft
J:
	m.G0 = w + 32
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	m.StepsLeft = b - 1
	m.T0[a2].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a3 = Fn8946(m, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9074(m, a3, g, h, l2)
	a = m.M
	b = m.StepsLeft
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ap <= ao {
		goto O
	}
	aq = ao
P:
	if aq == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	a4 = Fn899(m, d, 25862400, 25838028, -2)
	a = m.M
	b = m.StepsLeft
	if a4 != 0 {
		goto R
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	m.StepsLeft = b - 1
	a9 = m.T0[a8].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8949(m, d, A, a9, l2)
	a = m.M
	b = m.StepsLeft
	L = c + 16
	ar = 0
	x = 157
	base.MemoryFill(m, L, ar, x)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	as = 25857811
	j = c + 12
	ba = m.G0
	e = ba - 48
	m.G0 = e
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	switch bb {
	case 0:
		N = 8637602
		goto h
	case 1:
		goto S
	case 2:
		goto T
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	aQ = Fn8946(m, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aR = Fn9074(m, aQ, A, l, l2)
	a = m.M
	b = m.StepsLeft
	i = aR
	goto n
e:
	m.StepsLeft = b - 1
	aU = Fn8947(m, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aV = Fn8948(m, aU, A, l2)
	a = m.M
	b = m.StepsLeft
	i = aV
	goto n
x:
	F = l0 + 31
	goto e
y:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ae = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if ae != 0 {
		goto U
	}
	af = 8637602
V:
	F = af
	goto e
U:
	af = ae
	goto V
E:
	ai = i
	goto F
G:
	G = 0
	if G < ah {
		f = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	f = G
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = 0
	m.StepsLeft = b - 1
	aY = Fn8475(m, w+28)
	a = m.M
	b = m.StepsLeft
	H = aY
	goto I
K:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto N
i:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25543456
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+184)))
	if bu != 2 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if r == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aC = 0
	if base.B2i32(T == aC)|base.B2i32(T == 25542640) == aC {
		goto W
	}
X:
	U = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aD = 0
	if base.B2i32(U == aD)|base.B2i32(U == 25542640) == aD {
		goto Y
	}
Z:
	if r == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25543456
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bv != 2 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if s == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aE = 0
	if base.B2i32(V == aE)|base.B2i32(V == 25542640) == aE {
		goto aa
	}
ab:
	W = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aF = 0
	if base.B2i32(W == aF)|base.B2i32(W == 25542640) == aF {
		goto ac
	}
ad:
	if s == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
k:
	f = 0
	goto a
O:
	aq = d
	goto P
Q:
	if 0 < ap {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto i
R:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	m.StepsLeft = b - 1
	m.T0[a6].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	goto i
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < bk {
		goto l
	}
	bB = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if bB != 13845283292017513 {
		goto l
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d)+141)))
	if ax&120 != 16 {
		goto af
	}
ag:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+143)))
	if bo == 4 {
		goto l
	}
	bp = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+143)) = uint8(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	br = bq & 253
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(br)
l:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25543456
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+184)))
	if bs != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if p == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ay = 0
	if base.B2i32(P == ay)|base.B2i32(P == 25542640) == ay {
		goto ah
	}
ai:
	Q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	az = 0
	if base.B2i32(Q == az)|base.B2i32(Q == 25542640) == az {
		goto aj
	}
ak:
	if p == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25543456
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bt != 2 {
		f = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if q == 0 {
		f = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aA = 0
	if base.B2i32(R == aA)|base.B2i32(R == 25542640) == aA {
		goto al
	}
am:
	S = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aB = 0
	if base.B2i32(S == aB)|base.B2i32(S == 25542640) == aB {
		goto an
	}
ao:
	if q == 25542640 {
		f = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	f = d
	goto a
h:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < bd {
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if be != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
b:
	m.G0 = e + 48
	goto ae
S:
	N = g + 19
	goto h
T:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+28))
	at = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if at != 0 {
		goto aq
	}
	au = 8637602
ar:
	N = au
	goto h
aq:
	au = at
	goto ar
ap:
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25543348
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = as
	m.StepsLeft = b - 1
	bg = Fn1018(m, as)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bg
	bA = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bA
	m.StepsLeft = b - 1
	Fn8629(m, N, e+8, e+16, j)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < bh {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if bi != 0 {
		O = 15
		goto o
	}
	if y < 0 {
		goto b
	}
	if y < x {
		goto as
	}
	if y == x {
		goto at
	}
	aw = 15
au:
	O = aw
o:
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	goto b
as:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(y+L))) = uint8(av)
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if bj == -124 {
		O = av
		goto o
	}
	goto b
at:
	aw = -124
	goto au
af:
	bl = ax&65415 | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+141)) = uint16(bl)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	bn = bm & 253
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(bn)
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto am
an:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto ao
W:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto ad
z:
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	if f != 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	z = Z
	goto c
av:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	m.StepsLeft = b - 1
	m.T0[bz].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	goto aw
}
func Fn9007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bU, j, bV, g, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, i, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, S, ci, cj, ck, cl int32
	var cm, e, cn, co, k, cp, n, cq, cr, cs, b, T, ct, U, cu, cv int32
	var cw, V, W, X, cx, Y, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, Z, aa, cK, ab, cL, d, o, cM, ac, ad, ae, p, af, ag int32
	var ah, ai, q, aj, ak, al, am, r, an, ao, ap, aq, s, ar, as, at int32
	var au, t, av, aw, ax, ay, u, az, aA, aB, aC, v, aD, aE, aF, aG int32
	var w, aH, aI, aJ, aK, x, aL, aM, aN, aO, y, aP, aQ, aR, aS, z int32
	var aT, aU, aV, aW, A, aX, aY, aZ, a0, B, a1, a2, a3, a4, C, a5 int32
	var a6, a7, a8, D, a9, ba, bb, bc, E, bd, be, bf, bg, F, bh, bi int32
	var bj, bk, G, bl, bm, bn, bo, H, bp, bq, br, bs, I, bt, bu, bv int32
	var bw, J, bx, by, bz, bA, K, bB, L, cN, bC, bD, bE, N, bF, bG int32
	var bH, cO, cP, cQ, O, cR, cS, cT, cU, cV, cW, cX, bI, bJ, bK, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, bL, bM, c6, P, h, c7, c8, c9, bN int32
	var da, db, dc, bO, bP, bQ, dd, bR, de, df, dg, dh, di, dj, Q, dk int32
	var f, dl, dm, l, bS, bT, R, dn, do int32
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bU <= 0 {
		goto f
	}
	bS = 0
g:
	m.StepsLeft = c
	return bS
d:
	dn = *(*int32)(unsafe.Add(a, uint32(R)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	m.StepsLeft = c - 1
	m.T0[do].(func(*base.Module, int32))(m, R)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return bT
f:
	if 24 <= uint32(l1) {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch l1 - 5 {
	case 0:
		goto i
	case 1:
		goto j
	case 2, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16:
		goto k
	default:
	case 18:
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(j)+80))
	m.StepsLeft = c - 1
	e = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+64))
	m.StepsLeft = c - 1
	k = m.T0[co].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	cp = m.G0
	n = cp - 16
	m.G0 = n
	cq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cq {
		goto m
	}
	if 24 <= uint32(l1) {
		goto n
	}
	if e == k {
		l = e
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	m.StepsLeft = c - 1
	b = m.T0[cs].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto o
	}
	T = base.B2i32(k <= e)
	ct = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ct {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if U&1 == 0 {
		goto p
	}
	Y = U
q:
	if Y&2 != 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+128))
	m.StepsLeft = c - 1
	m.T0[cz].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	cA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cA {
		goto b
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	cC = cB | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(cC)
b:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	cE = cD | 16
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(b)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+148))
	m.StepsLeft = c - 1
	m.T0[cG].(func(*base.Module, int32, int32, int32, int32))(m, b, l1, T, l2)
	a = m.M
	c = m.StepsLeft
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if cH&8 != 0 {
		goto r
	}
s:
	Z = b + l1<<2
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = e
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if aa == 127 {
		goto t
	}
	O = aa
u:
	cR = O + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(cR)
	*(*uint8)(unsafe.Add(a, uint32(l1+b)+100)) = uint8(O)
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	cT = cS & 244
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(cT)
	cU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cU {
		f = e
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+124))
	m.StepsLeft = c - 1
	m.T0[cW].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cX {
		f = e
		goto a
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if bI&20 == 4 {
		goto v
	}
	bJ = -12
w:
	bK = bJ & bI
	cY = bK | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(cY)
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cZ {
		f = e
		goto a
	}
	if bK&2 == 0 {
		goto x
	}
y:
	bL = 4
	bM = Z + bL
	if T|base.B2i32(l1 == bL) == 0 {
		goto z
	}
A:
	if k <= e {
		goto B
	}
	P = 1
C:
	h = e
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+28))
	m.StepsLeft = c - 1
	m.T0[c8].(func(*base.Module, int32, int32, int32, int32))(m, b, l1, P, l2)
	a = m.M
	c = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < c9 {
		f = h
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if bN&1 == 0 {
		goto E
	}
	bR = bN
F:
	if bR&2 == 0 {
		goto G
	}
e:
	Q = h + P
	dk = *(*int32)(unsafe.Add(a, uint32(bM)))
	if Q != dk {
		f = h
		goto a
	}
	if Q != k {
		h = Q
		goto D
	}
	f = k
a:
	dl = *(*int32)(unsafe.Add(a, uint32(b)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	m.StepsLeft = c - 1
	m.T0[dm].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	l = f
c:
	m.G0 = n + 16
	bS = l
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = c
	return 0
l:
	cg = *(*int32)(unsafe.Add(a, uint32(j)+112))
	m.StepsLeft = c - 1
	ch = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	c = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ch != 0 {
		goto H
	}
	ck = *(*int32)(unsafe.Add(a, uint32(S)+80))
	m.StepsLeft = c - 1
	cl = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, l0, 23)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return cl
k:
	ce = *(*int32)(unsafe.Add(a, uint32(j)+64))
	m.StepsLeft = c - 1
	cf = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return cf
j:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = c - 1
	i = m.T0[b5].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	if i == 0 {
		goto I
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+140)))
	b7 = b6 | 16
	*(*uint8)(unsafe.Add(a, uint32(i)+140)) = uint8(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+148))
	m.StepsLeft = c - 1
	m.T0[b9].(func(*base.Module, int32, int32, int32, int32))(m, i, 6, 0, l2)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	ca = Fn8968(m, i, 19, l2)
	a = m.M
	c = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+168))
	m.StepsLeft = c - 1
	cd = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, l0, ca, l2)
	a = m.M
	c = m.StepsLeft
	bT = cd
	R = i
	goto d
i:
	bV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = c - 1
	g = m.T0[bV].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	if g != 0 {
		bW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+140)))
		bX = bW | 16
		*(*uint8)(unsafe.Add(a, uint32(g)+140)) = uint8(bX)
		bY = *(*int32)(unsafe.Add(a, uint32(g)))
		bZ = *(*int32)(unsafe.Add(a, uint32(bY)+148))
		m.StepsLeft = c - 1
		m.T0[bZ].(func(*base.Module, int32, int32, int32, int32))(m, g, 5, 0, l2)
		a = m.M
		c = m.StepsLeft
		m.StepsLeft = c - 1
		b0 = Fn8968(m, g, 19, l2)
		a = m.M
		c = m.StepsLeft
		m.StepsLeft = c - 1
		b1 = Fn8968(m, g, 2, l2)
		a = m.M
		c = m.StepsLeft
		b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
		b3 = *(*int32)(unsafe.Add(a, uint32(b2)+164))
		m.StepsLeft = c - 1
		b4 = m.T0[b3].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b0, b1, l2)
		a = m.M
		c = m.StepsLeft
		bT = b4
		R = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = c
	return 0
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = c
	return 0
H:
	ci = *(*int32)(unsafe.Add(a, uint32(S)+64))
	m.StepsLeft = c - 1
	cj = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, l0, 23)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c
	return cj
m:
	l = 0
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	l = 0
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	l = e
	goto c
p:
	cu = *(*int32)(unsafe.Add(a, uint32(b)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+124))
	m.StepsLeft = c - 1
	m.T0[cv].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cw {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if V&20 == 4 {
		goto J
	}
	W = -12
K:
	X = W&V | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(X)
	cx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cx {
		goto b
	}
	Y = X
	goto q
J:
	W = -10
	goto K
r:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+128))
	m.StepsLeft = c - 1
	m.T0[cJ].(func(*base.Module, int32, int32))(m, b, n+12)
	a = m.M
	c = m.StepsLeft
	goto s
t:
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(cK)
	ab = 24
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	d = base.I32_extend8_s(cL)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	cM = base.B2i32(base.I32_extend8_s(o) <= d)
	ac = 127
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+101)))
	ae = base.I32_extend8_s(ad)
	if base.I32_extend8_s(o) <= d {
		goto M
	}
	p = o
N:
	af = base.B2i32(d < ae) & base.B2i32(ae < base.I32_extend8_s(p))
	if af != 0 {
		goto O
	}
	ag = 0 - (cM | base.B2i32(o == ac))
P:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+102)))
	ai = base.I32_extend8_s(ah)
	if af != 0 {
		goto Q
	}
	q = p
R:
	aj = base.B2i32(d < ai) & base.B2i32(ai < base.I32_extend8_s(q))
	if aj != 0 {
		goto S
	}
	ak = ag
T:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+103)))
	am = base.I32_extend8_s(al)
	if aj != 0 {
		goto U
	}
	r = q
V:
	an = base.B2i32(d < am) & base.B2i32(am < base.I32_extend8_s(r))
	if an != 0 {
		goto W
	}
	ao = ak
X:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	aq = base.I32_extend8_s(ap)
	if an != 0 {
		goto Y
	}
	s = r
Z:
	ar = base.B2i32(d < aq) & base.B2i32(aq < base.I32_extend8_s(s))
	if ar != 0 {
		goto aa
	}
	as = ao
ab:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	au = base.I32_extend8_s(at)
	if ar != 0 {
		goto ac
	}
	t = s
ad:
	av = base.B2i32(d < au) & base.B2i32(au < base.I32_extend8_s(t))
	if av != 0 {
		goto ae
	}
	aw = as
af:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+106)))
	ay = base.I32_extend8_s(ax)
	if av != 0 {
		goto ag
	}
	u = t
ah:
	az = base.B2i32(d < ay) & base.B2i32(ay < base.I32_extend8_s(u))
	if az != 0 {
		goto ai
	}
	aA = aw
aj:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	aC = base.I32_extend8_s(aB)
	if az != 0 {
		goto ak
	}
	v = u
al:
	aD = base.B2i32(d < aC) & base.B2i32(aC < base.I32_extend8_s(v))
	if aD != 0 {
		goto am
	}
	aE = aA
an:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	aG = base.I32_extend8_s(aF)
	if aD != 0 {
		goto ao
	}
	w = v
ap:
	aH = base.B2i32(d < aG) & base.B2i32(aG < base.I32_extend8_s(w))
	if aH != 0 {
		goto aq
	}
	aI = aE
ar:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+109)))
	aK = base.I32_extend8_s(aJ)
	if aH != 0 {
		goto as
	}
	x = w
at:
	aL = base.B2i32(d < aK) & base.B2i32(aK < base.I32_extend8_s(x))
	if aL != 0 {
		goto au
	}
	aM = aI
av:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+110)))
	aO = base.I32_extend8_s(aN)
	if aL != 0 {
		goto aw
	}
	y = x
ax:
	aP = base.B2i32(d < aO) & base.B2i32(aO < base.I32_extend8_s(y))
	if aP != 0 {
		goto ay
	}
	aQ = aM
az:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+111)))
	aS = base.I32_extend8_s(aR)
	if aP != 0 {
		goto aA
	}
	z = y
aB:
	aT = base.B2i32(d < aS) & base.B2i32(aS < base.I32_extend8_s(z))
	if aT != 0 {
		goto aC
	}
	aU = aQ
aD:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	aW = base.I32_extend8_s(aV)
	if aT != 0 {
		goto aE
	}
	A = z
aF:
	aX = base.B2i32(d < aW) & base.B2i32(aW < base.I32_extend8_s(A))
	if aX != 0 {
		goto aG
	}
	aY = aU
aH:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	a0 = base.I32_extend8_s(aZ)
	if aX != 0 {
		goto aI
	}
	B = A
aJ:
	a1 = base.B2i32(d < a0) & base.B2i32(a0 < base.I32_extend8_s(B))
	if a1 != 0 {
		goto aK
	}
	a2 = aY
aL:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	a4 = base.I32_extend8_s(a3)
	if a1 != 0 {
		goto aM
	}
	C = B
aN:
	a5 = base.B2i32(d < a4) & base.B2i32(a4 < base.I32_extend8_s(C))
	if a5 != 0 {
		goto aO
	}
	a6 = a2
aP:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	a8 = base.I32_extend8_s(a7)
	if a5 != 0 {
		goto aQ
	}
	D = C
aR:
	a9 = base.B2i32(d < a8) & base.B2i32(a8 < base.I32_extend8_s(D))
	if a9 != 0 {
		goto aS
	}
	ba = a6
aT:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	bc = base.I32_extend8_s(bb)
	if a9 != 0 {
		goto aU
	}
	E = D
aV:
	bd = base.B2i32(d < bc) & base.B2i32(bc < base.I32_extend8_s(E))
	if bd != 0 {
		goto aW
	}
	be = ba
aX:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+117)))
	bg = base.I32_extend8_s(bf)
	if bd != 0 {
		goto aY
	}
	F = E
aZ:
	bh = base.B2i32(d < bg) & base.B2i32(bg < base.I32_extend8_s(F))
	if bh != 0 {
		goto a0
	}
	bi = be
a1:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+118)))
	bk = base.I32_extend8_s(bj)
	if bh != 0 {
		goto a2
	}
	G = F
a3:
	bl = base.B2i32(d < bk) & base.B2i32(bk < base.I32_extend8_s(G))
	if bl != 0 {
		goto a4
	}
	bm = bi
a5:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+119)))
	bo = base.I32_extend8_s(bn)
	if bl != 0 {
		goto a6
	}
	H = G
a7:
	bp = base.B2i32(d < bo) & base.B2i32(bo < base.I32_extend8_s(H))
	if bp != 0 {
		goto a8
	}
	bq = bm
a9:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	bs = base.I32_extend8_s(br)
	if bp != 0 {
		goto ba
	}
	I = H
bb:
	bt = base.B2i32(d < bs) & base.B2i32(bs < base.I32_extend8_s(I))
	if bt != 0 {
		goto bc
	}
	bu = bq
bd:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	bw = base.I32_extend8_s(bv)
	if bt != 0 {
		goto be
	}
	J = I
bf:
	bx = base.B2i32(d < bw) & base.B2i32(bw < base.I32_extend8_s(J))
	if bx != 0 {
		goto bg
	}
	by = bu
bh:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+122)))
	bA = base.I32_extend8_s(bz)
	if bx != 0 {
		goto bi
	}
	K = J
bj:
	bB = base.B2i32(d < bA) & base.B2i32(bA < base.I32_extend8_s(K))
	if bB != 0 {
		goto bk
	}
	L = by
bl:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+123)))
	bC = base.I32_extend8_s(cN)
	if bB != 0 {
		goto bm
	}
	bD = K
bn:
	if bC < base.I32_extend8_s(bD) {
		goto bo
	}
	bE = L
bp:
	if d < bC {
		goto bq
	}
	N = L
br:
	if 0 <= N {
		goto bs
	}
bt:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	cP = cO + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(cP)
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	O = cQ
	goto u
M:
	p = ac
	goto N
O:
	ag = 1
	goto P
Q:
	q = ad
	goto R
S:
	ak = 2
	goto T
U:
	r = ah
	goto V
W:
	ao = 3
	goto X
Y:
	s = al
	goto Z
aa:
	as = 4
	goto ab
ac:
	t = ap
	goto ad
ae:
	aw = 5
	goto af
ag:
	u = at
	goto ah
ai:
	aA = 6
	goto aj
ak:
	v = ax
	goto al
am:
	aE = 7
	goto an
ao:
	w = aB
	goto ap
aq:
	aI = 8
	goto ar
as:
	x = aF
	goto at
au:
	aM = 9
	goto av
aw:
	y = aJ
	goto ax
ay:
	aQ = 10
	goto az
aA:
	z = aN
	goto aB
aC:
	aU = 11
	goto aD
aE:
	A = aR
	goto aF
aG:
	aY = 12
	goto aH
aI:
	B = aV
	goto aJ
aK:
	a2 = 13
	goto aL
aM:
	C = aZ
	goto aN
aO:
	a6 = 14
	goto aP
aQ:
	D = a3
	goto aR
aS:
	ba = 15
	goto aT
aU:
	E = a7
	goto aV
aW:
	be = 16
	goto aX
aY:
	F = bb
	goto aZ
a0:
	bi = 17
	goto a1
a2:
	G = bf
	goto a3
a4:
	bm = 18
	goto a5
a6:
	H = bj
	goto a7
a8:
	bq = 19
	goto a9
ba:
	I = bn
	goto bb
bc:
	bu = 20
	goto bd
be:
	J = br
	goto bf
bg:
	by = 21
	goto bh
bi:
	K = bv
	goto bj
bk:
	L = 22
	goto bl
bm:
	bD = bz
	goto bn
bo:
	bE = 23
	goto bp
bq:
	N = bE
	goto br
bs:
	bF = 1
	bG = d + bF
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(N+(b+100)))) = uint8(bG)
	bH = ab - bF
	if bH != 0 {
		ab = bH
		goto L
	}
	goto bt
v:
	bJ = -10
	goto w
x:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+128))
	m.StepsLeft = c - 1
	m.T0[c1].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < c2 {
		f = e
		goto a
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	c4 = c3 | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(c4)
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < c5 {
		f = e
		goto a
	}
	goto y
z:
	c6 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if c6 != e {
		f = e
		goto a
	}
	goto A
B:
	P = -1
	goto C
E:
	da = *(*int32)(unsafe.Add(a, uint32(b)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+124))
	m.StepsLeft = c - 1
	m.T0[db].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	dc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dc {
		f = h
		goto a
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if bO&20 == 4 {
		goto bu
	}
	bP = -12
bv:
	bQ = bP&bO | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(bQ)
	dd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dd {
		f = h
		goto a
	}
	bR = bQ
	goto F
bu:
	bP = -10
	goto bv
G:
	de = *(*int32)(unsafe.Add(a, uint32(b)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+128))
	m.StepsLeft = c - 1
	m.T0[df].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	c = m.StepsLeft
	dg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dg {
		f = h
		goto a
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	di = dh | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(di)
	dj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dj {
		f = h
		goto a
	}
	goto e
	goto e
}
func Fn9291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aP, c, aQ, h, t, ab, L, B, ac, C, ad, D, ae, E, e int32
	var af, ag, ah, ai, aj, j, ak, d, al, N, F, u, am, an, v, w int32
	var k, ao, ap, aq, ar, as, at, au, O, aR, av, aw, ax, P, Q, ay int32
	var az, aA, aB, x, G, f, aC, R, H, I, aD, aE, J, S, K, o int32
	var p, T, q, U, V, W, aS, aF, aG, l, n, r, aH, aI, X, aT int32
	var aJ, aK, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, g, Y, aL, aM, aN, y, z, ba, aO, A, s, bb, Z, aa int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	i = 0
	aP = m.G0
	c = aP - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = i
	aQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if i < aQ {
		aa = i
		goto f
	}
	m.StepsLeft = b - 1
	h = Fn1061(m, 140)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 25870780
	*(*int32)(unsafe.Add(a, uint32(h))) = 25870744
	t = h + 72
	ab = 0
	base.MemoryFill(m, t, ab, int32(65))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if L == ab {
		Z = i
		goto g
	}
	B = 8
	ac = 120
	C = h + ac
	ad = 104
	D = h + ad
	ae = 88
	E = h + ae
	e = h + B
	af = 4
	ag = L + af
	ah = c + ac
	ai = c + ad
	aj = c + ae
	j = c + B
	ak = c + 72
	d = c + af
	al = i
	N = i
	F = 2147483647
	u = i
	am = -1
	an = i
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 51 < N {
		s = u
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	w = al
	k = N
	ao = an
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ag+k<<2)))
	if aq != 0 {
		aB = aq
		goto h
	}
r:
	ar = k + 1
	if ar == 52 {
		s = u
		goto b
	}
	as = k << 2
	at = L + B + as
	au = 51
	O = at
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(O)))
	if aR == 0 {
		goto t
	}
	if w != 0 {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(as+ag)))
	if ax != 0 {
		x = ax
		G = k
		goto d
	}
v:
	if k == 51 {
		goto i
	}
	P = ar
	Q = at
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ay == 0 {
		goto x
	}
	x = ay
	G = P
d:
	f = *(*int32)(unsafe.Add(a, uint32(x)+68))
	bc = *(*int64)(unsafe.Add(a, uint32(f)+60))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(f)+52))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(f)+44))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(f)+36))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(e))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(f)+68))
	*(*int64)(unsafe.Add(a, uint32(t))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(f)+76))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(f)+92))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(f)+84))
	*(*int64)(unsafe.Add(a, uint32(E))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(f)+100))
	*(*int64)(unsafe.Add(a, uint32(D))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(f)+108))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(f)+116))
	*(*int64)(unsafe.Add(a, uint32(C))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(f)+124))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = br
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+132)))
	*(*uint8)(unsafe.Add(a, uint32(h)+136)) = uint8(aC)
	R = x
	H = G
	I = aC
y:
	bs = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(j))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = bz
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25870780
	*(*int32)(unsafe.Add(a, uint32(c))) = 25870744
	bA = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = bH
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(I)
	if v == 0 {
		goto j
	}
	bI = *(*int64)(unsafe.Add(a, uint32(c)+72))
	bJ = *(*int64)(unsafe.Add(a, uint32(v)+72))
	aD = 80
	bK = *(*int64)(unsafe.Add(a, uint32(c+aD)))
	bL = *(*int64)(unsafe.Add(a, uint32(v+aD)))
	if bI^bJ|(bK^bL) != 0 {
		goto j
	}
	bM = *(*int64)(unsafe.Add(a, uint32(c)+88))
	bN = *(*int64)(unsafe.Add(a, uint32(v)+88))
	aE = 96
	bO = *(*int64)(unsafe.Add(a, uint32(c+aE)))
	bP = *(*int64)(unsafe.Add(a, uint32(v+aE)))
	if bM^bN|(bO^bP) == 0 {
		goto k
	}
j:
	J = 0
	S = J
	K = j
	o = J
	p = J
	T = l1 + B
	q = J
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(1) << (uint(S) % 32)
	if U&l2 != 0 {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if aS == 0 {
		l = o
		n = p
		r = q
		goto c
	}
B:
	l = o + 65536
	n = p
	r = int32(int64(U) | int64(q))
c:
	aH = 4
	aI = S + 1
	if aI != 16 {
		S = aI
		K = K + aH
		o = l
		p = n
		T = T + aH
		q = r
		goto z
	}
	if l < F {
		goto C
	}
	if base.B2i32(l != F)|base.B2i32(n <= am) != 0 {
		goto k
	}
	X = F
D:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aJ = c + 140
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+116)))
	if aU != 0 {
		g = aK
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+117)))
	if aV != 0 {
		g = 1
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+118)))
	if aW != 0 {
		g = 2
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+119)))
	if aX != 0 {
		g = 3
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+120)))
	if aY != 0 {
		g = 4
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+121)))
	if aZ != 0 {
		g = 5
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+122)))
	if a0 != 0 {
		g = 6
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+123)))
	if a1 != 0 {
		g = 7
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+124)))
	if a2 != 0 {
		g = 8
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+125)))
	if a3 != 0 {
		g = 9
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+126)))
	if a4 != 0 {
		g = 10
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+127)))
	if a5 != 0 {
		g = 11
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if a6 != 0 {
		g = 12
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+129)))
	if a7 != 0 {
		g = 13
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+130)))
	if a8 != 0 {
		g = 14
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+131)))
	if a9 == 0 {
		goto E
	}
	g = 15
a:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c+104+g))))
	if uint32(Y-65) < 26 {
		aL = -65
		goto l
	}
	if uint32(Y-97) <= 25 {
		aL = -71
		goto l
	}
	A = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = n
	if X != 0 {
		al = R
		N = H
		F = X
		u = A
		am = n
		an = I
		goto o
	}
	s = A
b:
	if s == 0 {
		goto F
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bb
	Z = s
g:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	aa = Z
f:
	m.G0 = c + 144
	m.StepsLeft = b
	return aa
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	aa = i
	goto f
G:
	s = u
	goto b
h:
	x = aB
	G = k
	goto d
q:
	ap = *(*int32)(unsafe.Add(a, uint32(w)+140))
	if ap == 0 {
		goto r
	}
	aB = ap
	goto h
t:
	av = au - 1
	if av != k {
		au = av
		O = O + 4
		goto s
	}
	s = u
	goto b
u:
	aw = *(*int32)(unsafe.Add(a, uint32(w)+140))
	if aw == 0 {
		goto v
	}
	x = aw
	G = k
	goto d
i:
	aA = 0
	base.MemoryFill(m, e, aA, int32(128))
	R = aA
	H = 52
	I = ao
	goto y
x:
	az = P + 1
	if az != 52 {
		P = az
		Q = Q + 4
		goto w
	}
	goto i
k:
	if H < 52 {
		w = R
		k = H
		ao = I
		goto p
	}
	goto G
H:
	aF = V - W
	aG = aF >> 31
	l = o + (aF ^ aG - aG)
	n = p
	r = q
	goto c
A:
	V = *(*int32)(unsafe.Add(a, uint32(T)))
	W = *(*int32)(unsafe.Add(a, uint32(K)))
	if V == W {
		l = o
		n = p
		r = q
		goto c
	}
	if V == 0 {
		goto B
	}
	if W != 0 {
		goto H
	}
	l = o + 4096
	n = int32(int64(p) | int64(U))
	r = q
	goto c
C:
	X = l
	goto D
E:
	A = 0
	goto e
l:
	aM = 2
	aN = *(*int32)(unsafe.Add(a, uint32(aT+aL<<(uint(aM)%32)+Y&65535<<(uint(aM)%32)+4)))
	if aN != 0 {
		goto I
	}
J:
	A = 0
	goto e
I:
	bQ = *(*int64)(unsafe.Add(a, uint32(d)+68))
	y = aN
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+68))
	bR = *(*int64)(unsafe.Add(a, uint32(z)+68))
	bS = *(*int64)(unsafe.Add(a, uint32(z+76)))
	bT = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if bR^bQ|(bS^bT) != 0 {
		goto m
	}
	bU = *(*int64)(unsafe.Add(a, uint32(z)+84))
	bV = *(*int64)(unsafe.Add(a, uint32(d)+84))
	bW = *(*int64)(unsafe.Add(a, uint32(z+92)))
	bX = *(*int64)(unsafe.Add(a, uint32(c+96)))
	if bU^bV|(bW^bX) != 0 {
		goto m
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(y)+136)))
	if ba != 0 {
		goto L
	}
M:
	A = y + 72
	goto e
m:
	aO = *(*int32)(unsafe.Add(a, uint32(y)+140))
	if aO != 0 {
		y = aO
		goto K
	}
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = z
	goto M
F:
	Z = 0
	goto g
}
func Fn9610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, w, x, y, l, z, A, n, o, B, C, D, c, p, q, E int32
	var F, G, r, H, I, J, s, K, e, L, t, N, O, d, u, f int32
	var P, Q, R, S, T, U, V, W, X, g, h, Y, Z, aa, ab, ac int32
	var ad, ae, i, af, v, ag, ah, ai, aj, ak, al, j, am, an, ao int32
	_, _, _, _, _, _ = L, R, X, aa, af, al
	k = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if y != l3 {
		goto c
	}
	l = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	m.StepsLeft = b - 1
	n = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	o = l1 + l
	if o != l2 {
		c = o
		p = n
		q = l
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+68))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l0, n, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return D
a:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, l3)
	a = m.M
	b = m.StepsLeft
	r = l2 - 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, l0, r, l3)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == J {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)+28))
	m.StepsLeft = b - 1
	i = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l2, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	af = Fn9611(m, l0, c, l2, l3, i)
	a = m.M
	b = m.StepsLeft
	v = i - 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if i <= ai {
		j = v
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+60))
	m.StepsLeft = b - 1
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, l0, v)
	a = m.M
	b = m.StepsLeft
	j = 0
b:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+72))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, q, p, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ao
c:
	c = l1
	p = k
	q = k
	goto a
d:
	K = *(*int32)(unsafe.Add(a, uint32(s)+24))
	m.StepsLeft = b - 1
	e = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, r, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	L = Fn9610(m, l0, c, l2, e)
	a = m.M
	b = m.StepsLeft
	t = e - l3
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+52))
	m.StepsLeft = b - 1
	d = m.T0[O].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if d < t {
		goto e
	}
	h = t
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+64))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, h)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	j = ad + h - 1
	goto b
e:
	u = 0
	f = e
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+64))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, f+(u-d), d)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+48))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+60))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, l0, U+(d-1))
	a = m.M
	b = m.StepsLeft
	g = f - d
	if d < u-l3+g {
		f = g
		goto g
	}
	h = g - l3
	goto f
}
func Fn9611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aj, c, ak, al, am, l, n, o, p, D, E, q, an, ao, h int32
	var ap, aq, ar, as, F, r, at, au, av, G, e, f, i, s, H, j int32
	var d, t, u, I, J, aw, ax, ay, az, aA, g, aB, aC, aD, K, L int32
	var N, O, P, Q, v, k, w, aE, aF, aG, aH, R, S, T, aI, aJ int32
	var aK, aL, aM, aN, U, V, x, y, z, W, X, Y, aO, aP, aQ, aR int32
	var Z, aS, aT, aU, aa, aV, aW, aX, aY, aZ, ab, ac, ad, ae, A, B int32
	var af, a0, a1, a2, a3, a4, a5, a6, a7, ag, ah, ai int32
	_, _, _ = aI, aU, a3
	C = 0
	aj = m.G0
	c = aj - 160
	m.G0 = c
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+44))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if am < l4 {
		l = l1
		n = l4
		o = c - -64
		p = c + 128
		D = C
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			E = 2
			q = base.I32_div_s(n, E)
			an = *(*int32)(unsafe.Add(a, uint32(l0)))
			ao = *(*int32)(unsafe.Add(a, uint32(an)+32))
			m.StepsLeft = b - 1
			h = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l, l3, q)
			a = m.M
			b = m.StepsLeft
			ap = *(*int32)(unsafe.Add(a, uint32(l0)))
			aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
			m.StepsLeft = b - 1
			ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, l3)
			a = m.M
			b = m.StepsLeft
			*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(ar)
			m.StepsLeft = b - 1
			as = Fn9611(m, l0, l, h, l3, q)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(o))) = as
			F = D + 1
			r = n - q
			at = *(*int32)(unsafe.Add(a, uint32(l0)))
			au = *(*int32)(unsafe.Add(a, uint32(at)+44))
			m.StepsLeft = b - 1
			av = m.T0[au].(func(*base.Module, int32) int32)(m, l0)
			a = m.M
			b = m.StepsLeft
			if av < r {
				l = h
				n = r
				o = o + 4
				p = p + E
				D = F
				continue
			}
			break
			break
		}
		G = h
		e = r
		f = F
	} else {
		G = l1
		e = l4
		f = C
	}
	i = 1
	s = l3 + i
	H = e - i
	if H <= i {
		j = i
	} else {
		j = H
	}
	d = G
	t = c + 28
	u = c + 32
	I = j
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		*(*int32)(unsafe.Add(a, uint32(u))) = d
		J = 1
		aw = *(*int32)(unsafe.Add(a, uint32(l0)))
		ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
		m.StepsLeft = b - 1
		ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, l3)
		a = m.M
		b = m.StepsLeft
		az = *(*int32)(unsafe.Add(a, uint32(l0)))
		aA = *(*int32)(unsafe.Add(a, uint32(az)+36))
		m.StepsLeft = b - 1
		g = m.T0[aA].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d+J, l3, ay)
		a = m.M
		b = m.StepsLeft
		if g-J == d {
			aB = *(*int32)(unsafe.Add(a, uint32(l0)))
			aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
			m.StepsLeft = b - 1
			aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, d)
			a = m.M
			b = m.StepsLeft
			K = base.B2i32(aD == s)
		} else {
			K = 0
		}
		*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(K)
		L = 1
		N = I - L
		if N != 0 {
			d = g
			t = t + L
			u = u + 4
			I = N
			continue
		}
		break
		break
	}
	O = j << 2
	P = c + 32
	*(*int32)(unsafe.Add(a, uint32(O+P))) = g
	Q = O - 4
	v = j + 1
	k = Q + P
	w = c + Q
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		aE = int32(*(*uint8)(unsafe.Add(a, uint32(v+c+26))))
		if aE == 0 {
			aF = *(*int32)(unsafe.Add(a, uint32(k)))
			aG = *(*int32)(unsafe.Add(a, uint32(k+4)))
			m.StepsLeft = b - 1
			aH = Fn9610(m, l0, aF, aG, s)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(w))) = aH
		} else {
		}
		R = 4
		S = 1
		T = v - S
		if S < T {
			v = T
			k = k - R
			w = w - R
			continue
		}
		break
		break
	}
	m.StepsLeft = b - 1
	aI = Fn9610(m, l0, g, l2, s)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, l3)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+60))
	m.StepsLeft = b - 1
	U = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, l0, aL)
	a = m.M
	b = m.StepsLeft
	if 2 <= e {
		V = e<<2 - 8
		x = e - 1
		y = V + c
		z = V + (c + 32)
		W = U
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			X = *(*int32)(unsafe.Add(a, uint32(z)))
			Y = int32(*(*int8)(unsafe.Add(a, uint32(x+c+27))))
			if Y != 0 {
				aO = *(*int32)(unsafe.Add(a, uint32(l0)))
				aP = *(*int32)(unsafe.Add(a, uint32(aO)+20))
				m.StepsLeft = b - 1
				aQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, l0, X)
				a = m.M
				b = m.StepsLeft
				Z = aQ
			} else {
				aR = *(*int32)(unsafe.Add(a, uint32(y)))
				Z = W - aR
			}
			aS = *(*int32)(unsafe.Add(a, uint32(l0)))
			aT = *(*int32)(unsafe.Add(a, uint32(aS)+68))
			m.StepsLeft = b - 1
			aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, l0, Z, Y)
			a = m.M
			b = m.StepsLeft
			aa = 4
			aV = *(*int32)(unsafe.Add(a, uint32(l0)))
			aW = *(*int32)(unsafe.Add(a, uint32(aV)+16))
			m.StepsLeft = b - 1
			aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, l0, X, l3)
			a = m.M
			b = m.StepsLeft
			aY = *(*int32)(unsafe.Add(a, uint32(l0)))
			aZ = *(*int32)(unsafe.Add(a, uint32(aY)+60))
			m.StepsLeft = b - 1
			ab = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, l0, aX)
			a = m.M
			b = m.StepsLeft
			ac = x - 1
			if 0 < ac {
				x = ac
				y = y - aa
				z = z - aa
				W = ab
				continue
			}
			break
			break
		}
		ad = ab
	} else {
		ad = U
	}
	if 0 < f {
		ae = 1
		A = f<<2 + c + 60
		B = f<<(uint(ae)%32) + c + 126
		af = f + ae
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			a0 = *(*int32)(unsafe.Add(a, uint32(A)))
			a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
			a2 = *(*int32)(unsafe.Add(a, uint32(a1)+76))
			m.StepsLeft = b - 1
			a3 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, l0, a0)
			a = m.M
			b = m.StepsLeft
			a4 = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
			a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
			a6 = *(*int32)(unsafe.Add(a, uint32(a5)+60))
			m.StepsLeft = b - 1
			a7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, l0, a4)
			a = m.M
			b = m.StepsLeft
			ag = 1
			ah = af - ag
			if uint32(ag) < uint32(ah) {
				A = A - 4
				B = B - 2
				af = ah
				continue
			}
			break
			break
		}
		ai = a7
	} else {
		ai = ad
	}
	m.G0 = c + 160
	m.StepsLeft = b
	return ai
}
func Fn10066(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, ar, h, P, as, at, y, Q, z, au, r, A, R, B, S, av int32
	var aw, s, C, T, D, U, ax, V, ay, t, E, W, F, X, az, Y int32
	var Z, aA, u, G, aa, H, ab, aB, aC, aD, aE, aF, aG, aH, ac, ad int32
	var aI, aJ, aK, aL, ae, af, b, ag, aM, g, aN, ah, ai, aj, aO, ak int32
	var aP, w, al, aQ, I, J, aR, v, K, am, L, an, aS, i, e, f int32
	var j, c, o, p, aT, ao, aU, k, l, x, aV, aW, aX, aY, N, aZ int32
	var a0, ap, aq int32
	var q, O, a1 int64
	_, _, _, _ = as, at, aM, aY
	n = 0
	ar = m.G0
	h = ar - 32
	m.G0 = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(n)
	P = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	m.StepsLeft = d - 1
	as = Fn8480(m, l0+4, n, n)
	a = m.M
	d = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = P
	m.StepsLeft = d - 1
	at = Fn8480(m, l0+40, n, n)
	a = m.M
	d = m.StepsLeft
	if l0 != l1 {
		y = l0 + 44
		Q = 8
		z = l0 + Q
		au = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
		if au != 2 {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
			if r == 0 {
			} else {
				A = *(*int32)(unsafe.Add(a, uint32(r)+8))
				R = 0
				if base.B2i32(A == R)|base.B2i32(A == 25542640) == R {
					m.StepsLeft = d - 1
					Fn1062(m, A)
					a = m.M
					d = m.StepsLeft
				} else {
				}
				B = *(*int32)(unsafe.Add(a, uint32(r)+4))
				S = 0
				if base.B2i32(B == S)|base.B2i32(B == 25542640) == S {
					m.StepsLeft = d - 1
					Fn1062(m, B)
					a = m.M
					d = m.StepsLeft
				} else {
				}
				if r == 25542640 {
				} else {
					m.StepsLeft = d - 1
					Fn1062(m, r)
					a = m.M
					d = m.StepsLeft
				}
			}
		}
		av = 0
		*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(av)
		m.StepsLeft = d - 1
		Fn8478(m, z, l1+Q)
		a = m.M
		d = m.StepsLeft
		aw = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
		if aw != 2 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
			if s == 0 {
			} else {
				C = *(*int32)(unsafe.Add(a, uint32(s)+8))
				T = 0
				if base.B2i32(C == T)|base.B2i32(C == 25542640) == T {
					m.StepsLeft = d - 1
					Fn1062(m, C)
					a = m.M
					d = m.StepsLeft
				} else {
				}
				D = *(*int32)(unsafe.Add(a, uint32(s)+4))
				U = 0
				if base.B2i32(D == U)|base.B2i32(D == 25542640) == U {
					m.StepsLeft = d - 1
					Fn1062(m, D)
					a = m.M
					d = m.StepsLeft
				} else {
				}
				if s == 25542640 {
				} else {
					m.StepsLeft = d - 1
					Fn1062(m, s)
					a = m.M
					d = m.StepsLeft
				}
			}
		}
		ax = 0
		*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ax)
		m.StepsLeft = d - 1
		Fn8478(m, y, l1+44)
		a = m.M
		d = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25895540
	if l1 != l0 {
		if l0 != l1 {
			V = 8
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
			if ay != 2 {
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
				if t == 0 {
				} else {
					E = *(*int32)(unsafe.Add(a, uint32(t)+8))
					W = 0
					if base.B2i32(E == W)|base.B2i32(E == 25542640) == W {
						m.StepsLeft = d - 1
						Fn1062(m, E)
						a = m.M
						d = m.StepsLeft
					} else {
					}
					F = *(*int32)(unsafe.Add(a, uint32(t)+4))
					X = 0
					if base.B2i32(F == X)|base.B2i32(F == 25542640) == X {
						m.StepsLeft = d - 1
						Fn1062(m, F)
						a = m.M
						d = m.StepsLeft
					} else {
					}
					if t == 25542640 {
					} else {
						m.StepsLeft = d - 1
						Fn1062(m, t)
						a = m.M
						d = m.StepsLeft
					}
				}
			}
			az = 0
			*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(az)
			m.StepsLeft = d - 1
			Fn8478(m, l0+V, l1+V)
			a = m.M
			d = m.StepsLeft
			Y = 44
			Z = l0 + Y
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
			if aA != 2 {
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(l0)+68))
				if u == 0 {
				} else {
					G = *(*int32)(unsafe.Add(a, uint32(u)+8))
					aa = 0
					if base.B2i32(G == aa)|base.B2i32(G == 25542640) == aa {
						m.StepsLeft = d - 1
						Fn1062(m, G)
						a = m.M
						d = m.StepsLeft
					} else {
					}
					H = *(*int32)(unsafe.Add(a, uint32(u)+4))
					ab = 0
					if base.B2i32(H == ab)|base.B2i32(H == 25542640) == ab {
						m.StepsLeft = d - 1
						Fn1062(m, H)
						a = m.M
						d = m.StepsLeft
					} else {
					}
					if u == 25542640 {
					} else {
						m.StepsLeft = d - 1
						Fn1062(m, u)
						a = m.M
						d = m.StepsLeft
					}
				}
			}
			aB = 0
			*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aB)
			m.StepsLeft = d - 1
			Fn8478(m, Z, l1+Y)
			a = m.M
			d = m.StepsLeft
		} else {
		}
		aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
		*(*uint8)(unsafe.Add(a, uint32(l0)+76)) = uint8(aC)
		aD = *(*int32)(unsafe.Add(a, uint32(l1)+80))
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aD
		aE = *(*int32)(unsafe.Add(a, uint32(l1)+84))
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aE
		aF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aF
		aG = *(*int32)(unsafe.Add(a, uint32(l1)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aG
		aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+96)))
		*(*uint8)(unsafe.Add(a, uint32(l0)+96)) = uint8(aH)
		ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+98)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+98)) = uint16(ac)
		if ac == 0 {
		} else {
			ad = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+100)))
			*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(ad)
			if ad == 0 {
			} else {
				aI = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+102)))
				*(*uint16)(unsafe.Add(a, uint32(l0)+102)) = uint16(aI)
			}
		}
		aJ = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+104)) = uint16(aJ)
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+97)))
		*(*uint8)(unsafe.Add(a, uint32(l0)+97)) = uint8(aK)
		aL = *(*int32)(unsafe.Add(a, uint32(l1)+108))
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aL
	} else {
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25895188
	af = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if af == ae {
	} else {
		m.StepsLeft = d - 1
		b = Fn1061(m, 4144)
		a = m.M
		d = m.StepsLeft
		if b == 0 {
			*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
		} else {
			ag = 8
			m.StepsLeft = d - 1
			aM = Fn9703(m, b+ag, af+ag)
			a = m.M
			d = m.StepsLeft
			g = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+860)) = uint8(g)
			*(*int32)(unsafe.Add(a, uint32(b)+840)) = -2
			aN = 65533
			*(*uint16)(unsafe.Add(a, uint32(b)+828)) = uint16(aN)
			*(*int32)(unsafe.Add(a, uint32(b)+824)) = 4
			*(*int32)(unsafe.Add(a, uint32(b)+816)) = g
			*(*int32)(unsafe.Add(a, uint32(b)+792)) = g
			ah = 17
			*(*uint8)(unsafe.Add(a, uint32(b)+790)) = uint8(ah)
			*(*uint16)(unsafe.Add(a, uint32(b)+788)) = uint16(g)
			*(*int32)(unsafe.Add(a, uint32(b)+784)) = g
			ai = 25879776
			*(*int32)(unsafe.Add(a, uint32(b)+780)) = ai
			*(*uint8)(unsafe.Add(a, uint32(b)+778)) = uint8(ah)
			*(*uint16)(unsafe.Add(a, uint32(b)+776)) = uint16(g)
			*(*int32)(unsafe.Add(a, uint32(b)+772)) = g
			*(*int32)(unsafe.Add(a, uint32(b)+768)) = ai
			q = 0
			*(*int64)(unsafe.Add(a, uint32(b)+760)) = q
			aj = 2
			*(*int32)(unsafe.Add(a, uint32(b)+756)) = aj
			*(*int32)(unsafe.Add(a, uint32(b)+744)) = g
			*(*int32)(unsafe.Add(a, uint32(b)+928)) = g
			*(*int64)(unsafe.Add(a, uint32(b)+920)) = q
			*(*uint16)(unsafe.Add(a, uint32(b)+916)) = uint16(g)
			*(*int64)(unsafe.Add(a, uint32(b)+908)) = q
			*(*int32)(unsafe.Add(a, uint32(b)+884)) = aj
			*(*uint8)(unsafe.Add(a, uint32(b)+880)) = uint8(g)
			*(*int64)(unsafe.Add(a, uint32(b)+872)) = 38654705671
			*(*int64)(unsafe.Add(a, uint32(b)+864)) = q
			aO = 65535
			*(*uint16)(unsafe.Add(a, uint32(b)+852)) = uint16(aO)
			*(*uint16)(unsafe.Add(a, uint32(b)+904)) = uint16(g)
			*(*int64)(unsafe.Add(a, uint32(b)+896)) = q
			*(*int64)(unsafe.Add(a, uint32(b)+888)) = q
			*(*int32)(unsafe.Add(a, uint32(b)+932)) = 3
			*(*int32)(unsafe.Add(a, uint32(b)+936)) = 25543456
			*(*uint8)(unsafe.Add(a, uint32(b)+940)) = uint8(g)
			ak = b + 936
			aP = m.G0
			w = aP - 32
			m.G0 = w
			al = *(*int32)(unsafe.Add(a, _consts[75]))
			if al == 0 {
				*(*int32)(unsafe.Add(a, uint32(w)+28)) = 0
				m.StepsLeft = d - 1
				aQ = Fn8475(m, w+28)
				a = m.M
				d = m.StepsLeft
				I = aQ
			} else {
				I = al
			}
			if ak == I {
			} else {
				J = b + 940
				aR = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
				if aR != 2 {
				} else {
					v = *(*int32)(unsafe.Add(a, uint32(ak)+28))
					if v == 0 {
					} else {
						K = *(*int32)(unsafe.Add(a, uint32(v)+8))
						am = 0
						if base.B2i32(K == am)|base.B2i32(K == 25542640) == am {
							m.StepsLeft = d - 1
							Fn1062(m, K)
							a = m.M
							d = m.StepsLeft
						} else {
						}
						L = *(*int32)(unsafe.Add(a, uint32(v)+4))
						an = 0
						if base.B2i32(L == an)|base.B2i32(L == 25542640) == an {
							m.StepsLeft = d - 1
							Fn1062(m, L)
							a = m.M
							d = m.StepsLeft
						} else {
						}
						if v == 25542640 {
						} else {
							m.StepsLeft = d - 1
							Fn1062(m, v)
							a = m.M
							d = m.StepsLeft
						}
					}
				}
				aS = 0
				*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aS)
				m.StepsLeft = d - 1
				Fn8478(m, J, I+4)
				a = m.M
				d = m.StepsLeft
			}
			m.G0 = w + 32
			O = 0
			*(*int64)(unsafe.Add(a, uint32(b)+992)) = O
			*(*int64)(unsafe.Add(a, uint32(b)+984)) = O
			*(*int64)(unsafe.Add(a, uint32(b)+976)) = O
			i = 1
			*(*uint8)(unsafe.Add(a, uint32(b)+1266)) = uint8(i)
			e = 2
			*(*uint16)(unsafe.Add(a, uint32(b)+1204)) = uint16(e)
			f = 25837860
			*(*int32)(unsafe.Add(a, uint32(b)+1200)) = f
			*(*uint16)(unsafe.Add(a, uint32(b)+1140)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(b)+1136)) = f
			*(*uint16)(unsafe.Add(a, uint32(b)+1076)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(b)+1072)) = f
			*(*uint16)(unsafe.Add(a, uint32(b)+1012)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(b)+1008)) = f
			j = 25886168
			*(*int32)(unsafe.Add(a, uint32(b)+1004)) = j
			c = b + 1268
			*(*uint8)(unsafe.Add(a, uint32(c)+2116)) = uint8(i)
			*(*uint8)(unsafe.Add(a, uint32(c)+2114)) = uint8(i)
			*(*uint16)(unsafe.Add(a, uint32(c)+2052)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+2048)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+1988)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+1984)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+1924)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+1920)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+1860)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+1856)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+1852)) = j
			*(*uint8)(unsafe.Add(a, uint32(c)+1850)) = uint8(i)
			*(*uint16)(unsafe.Add(a, uint32(c)+1788)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+1784)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+1724)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+1720)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+1660)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+1656)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+1596)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+1592)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+1588)) = j
			*(*uint8)(unsafe.Add(a, uint32(c)+1586)) = uint8(i)
			*(*uint16)(unsafe.Add(a, uint32(c)+1524)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+1520)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+1460)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+1456)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+1396)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+1392)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+1332)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+1328)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+1324)) = j
			*(*uint8)(unsafe.Add(a, uint32(c)+1322)) = uint8(i)
			*(*uint16)(unsafe.Add(a, uint32(c)+1260)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+1256)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+1196)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+1192)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+1132)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+1128)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+1068)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+1064)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+1060)) = j
			*(*uint8)(unsafe.Add(a, uint32(c)+1058)) = uint8(i)
			*(*uint16)(unsafe.Add(a, uint32(c)+996)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+992)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+932)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+928)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+868)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+864)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+804)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+800)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+796)) = j
			*(*uint8)(unsafe.Add(a, uint32(c)+794)) = uint8(i)
			*(*uint16)(unsafe.Add(a, uint32(c)+732)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+728)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+668)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+664)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+604)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+600)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+540)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+536)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+532)) = j
			*(*uint8)(unsafe.Add(a, uint32(c)+530)) = uint8(i)
			*(*uint16)(unsafe.Add(a, uint32(c)+468)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+464)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+404)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+400)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+340)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+336)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+276)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+272)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+268)) = j
			*(*uint8)(unsafe.Add(a, uint32(c)+266)) = uint8(i)
			*(*uint16)(unsafe.Add(a, uint32(c)+204)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+200)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+136)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
			*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
			*(*int32)(unsafe.Add(a, uint32(c))) = 25886224
			o = 1
			*(*uint8)(unsafe.Add(a, uint32(b)+3400)) = uint8(o)
			*(*uint8)(unsafe.Add(a, uint32(b)+3392)) = uint8(o)
			p = 0
			*(*int32)(unsafe.Add(a, uint32(b)+3388)) = p
			aT = 17
			*(*uint8)(unsafe.Add(a, uint32(b)+3414)) = uint8(aT)
			*(*uint16)(unsafe.Add(a, uint32(b)+3412)) = uint16(p)
			*(*int32)(unsafe.Add(a, uint32(b)+3408)) = p
			*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 377962889304
			*(*int32)(unsafe.Add(a, uint32(b)+3404)) = 25882852
			*(*int32)(unsafe.Add(a, uint32(h)+28)) = 5789784
			ao = h + 28
			*(*int32)(unsafe.Add(a, uint32(h)+20)) = ao
			m.StepsLeft = d - 1
			aU = Fn1018(m, ao)
			a = m.M
			d = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(h)+24)) = aU
			a1 = *(*int64)(unsafe.Add(a, uint32(h)+20))
			*(*int64)(unsafe.Add(a, uint32(h)+8)) = a1
			m.StepsLeft = d - 1
			Fn9512(m, b+3404, h+8)
			a = m.M
			d = m.StepsLeft
			*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = uint8(o)
			k = 2
			*(*uint16)(unsafe.Add(a, uint32(b)+4044)) = uint16(k)
			l = 25837860
			*(*int32)(unsafe.Add(a, uint32(b)+4040)) = l
			*(*uint16)(unsafe.Add(a, uint32(b)+3980)) = uint16(k)
			*(*int32)(unsafe.Add(a, uint32(b)+3976)) = l
			*(*uint16)(unsafe.Add(a, uint32(b)+3916)) = uint16(k)
			*(*int32)(unsafe.Add(a, uint32(b)+3912)) = l
			*(*uint16)(unsafe.Add(a, uint32(b)+3852)) = uint16(k)
			*(*int32)(unsafe.Add(a, uint32(b)+3848)) = l
			*(*uint8)(unsafe.Add(a, uint32(b)+3832)) = uint8(o)
			*(*uint16)(unsafe.Add(a, uint32(b)+3768)) = uint16(k)
			*(*int32)(unsafe.Add(a, uint32(b)+3764)) = l
			*(*uint8)(unsafe.Add(a, uint32(b)+3756)) = uint8(o)
			*(*uint16)(unsafe.Add(a, uint32(b)+3696)) = uint16(k)
			*(*int32)(unsafe.Add(a, uint32(b)+3692)) = l
			*(*uint16)(unsafe.Add(a, uint32(b)+3632)) = uint16(k)
			*(*int32)(unsafe.Add(a, uint32(b)+3628)) = l
			*(*uint16)(unsafe.Add(a, uint32(b)+3568)) = uint16(k)
			*(*int32)(unsafe.Add(a, uint32(b)+3564)) = l
			*(*uint16)(unsafe.Add(a, uint32(b)+3504)) = uint16(k)
			*(*int32)(unsafe.Add(a, uint32(b)+3500)) = l
			*(*uint8)(unsafe.Add(a, uint32(b)+3428)) = uint8(o)
			*(*int32)(unsafe.Add(a, uint32(b)+3424)) = p
			m.StepsLeft = d - 1
			Fn9834(m, b+3392)
			a = m.M
			d = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(l0)+112)) = b
			*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = uint8(p)
			*(*int32)(unsafe.Add(a, uint32(h)+20)) = p
			m.StepsLeft = d - 1
			x = Fn1061(m, 2436)
			a = m.M
			d = m.StepsLeft
			if x != 0 {
				aV = *(*int32)(unsafe.Add(a, uint32(l1)))
				aW = *(*int32)(unsafe.Add(a, uint32(aV)+156))
				m.StepsLeft = d - 1
				aX = m.T0[aW].(func(*base.Module, int32) int32)(m, l1)
				a = m.M
				d = m.StepsLeft
				m.StepsLeft = d - 1
				aY = Fn9313(m, x, aX)
				a = m.M
				d = m.StepsLeft
			} else {
			}
			N = *(*int32)(unsafe.Add(a, uint32(b)+744))
			if N != 0 {
				aZ = *(*int32)(unsafe.Add(a, uint32(N)))
				a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
				m.StepsLeft = d - 1
				m.T0[a0].(func(*base.Module, int32))(m, N)
				a = m.M
				d = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(b)+744)) = x
			if x == 0 {
				ap = *(*int32)(unsafe.Add(a, uint32(l0)+112))
				if ap == 0 {
				} else {
					m.StepsLeft = d - 1
					aq = Fn10058(m, ap)
					a = m.M
					d = m.StepsLeft
					if aq == 25542640 {
					} else {
						m.StepsLeft = d - 1
						Fn1062(m, aq)
						a = m.M
						d = m.StepsLeft
					}
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
			} else {
				m.StepsLeft = d - 1
				Fn10059(m, l0, h+20)
				a = m.M
				d = m.StepsLeft
			}
		}
	}
	m.G0 = h + 32
	m.StepsLeft = d
	return l0
}
func Fn10317(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, aM, aN, n, aO, o, aP, p, aQ, aR, q, aS, r, aT, s, aU int32
	var aV, t, aW, u, aX, v, c, e, f, w, g, h, aY, x, aZ, y int32
	var a0, z, a1, A, B, C, D, E, F, G, H, a2, a3, I, a4, J int32
	var a5, K, a6, a7, L, a8, N, a9, O, ba, bb, P, bc, Q, bd, R int32
	var d, i, j, S, k, l, be, T, bf, U, bg, V, bh, W, X, Y int32
	var Z, aa, ab, ac, ad, bi, bj, ae, bk, af, bl, ag, bm, bn, ah, bo int32
	var ai, bp, aj, bq, br, ak, bs, al, bt, am, bu, bv, an, bw, ao, bx int32
	var ap, by, bz, aq, bA, ar, bB, as, bC, bD, at, bE, au, bF, av, bG int32
	var bH, aw, bI, ax, bJ, ay, bK, bL, az, bM, aA, bN, aB, bO, bP, aC int32
	var bQ, aD, bR, aE, bS, bT, aF, bU, aG, bV, aH, bW, bX, aI, bY, aJ int32
	var bZ, aK int32
	_ = aL
	m.StepsLeft = b - 1
	Fn10309(m, l0+3028)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10311(m, l0+2112)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aL = Fn10310(m, l0+1272)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+1208)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 25900464
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1212)))
	if aM&4 == 0 {
	} else {
		aN = *(*int32)(unsafe.Add(a, uint32(l0)+1224))
		n = aN - 4
		aO = *(*int32)(unsafe.Add(a, uint32(n)))
		o = aO - 1
		*(*int32)(unsafe.Add(a, uint32(n))) = o
		if o != 0 {
		} else {
			aP = *(*int32)(unsafe.Add(a, uint32(l0)+1224))
			p = aP - 4
			if p == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, p)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1144)) = 25837860
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1148)))
	if aQ&4 == 0 {
	} else {
		aR = *(*int32)(unsafe.Add(a, uint32(l0)+1160))
		q = aR - 4
		aS = *(*int32)(unsafe.Add(a, uint32(q)))
		r = aS - 1
		*(*int32)(unsafe.Add(a, uint32(q))) = r
		if r != 0 {
		} else {
			aT = *(*int32)(unsafe.Add(a, uint32(l0)+1160))
			s = aT - 4
			if s == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, s)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1076)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+1072)) = 25898948
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1080)))
	if aU&4 == 0 {
	} else {
		aV = *(*int32)(unsafe.Add(a, uint32(l0)+1092))
		t = aV - 4
		aW = *(*int32)(unsafe.Add(a, uint32(t)))
		u = aW - 1
		*(*int32)(unsafe.Add(a, uint32(t))) = u
		if u != 0 {
		} else {
			aX = *(*int32)(unsafe.Add(a, uint32(l0)+1092))
			v = aX - 4
			if v == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, v)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	c = l0 + 900
	*(*int32)(unsafe.Add(a, uint32(c))) = 25900324
	e = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if e == 0 {
	} else {
		f = e - 4
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if w != 0 {
			g = w << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				h = g + e
				*(*int32)(unsafe.Add(a, uint32(h+-64))) = 25837860
				aY = int32(*(*uint8)(unsafe.Add(a, uint32(h-60))))
				if aY&4 == 0 {
				} else {
					x = h - 48
					aZ = *(*int32)(unsafe.Add(a, uint32(x)))
					y = aZ - 4
					a0 = *(*int32)(unsafe.Add(a, uint32(y)))
					z = a0 - 1
					*(*int32)(unsafe.Add(a, uint32(y))) = z
					if z != 0 {
					} else {
						a1 = *(*int32)(unsafe.Add(a, uint32(x)))
						A = a1 - 4
						if A == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, A)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				B = g + -64
				if B != 0 {
					g = B
					continue
				}
				break
				break
			}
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
	C = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if C == 0 {
	} else {
		m.StepsLeft = b - 1
		D = Fn8674(m, C)
		a = m.M
		b = m.StepsLeft
		if D == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, D)
			a = m.M
			b = m.StepsLeft
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if E == 0 {
	} else {
		m.StepsLeft = b - 1
		F = Fn8674(m, E)
		a = m.M
		b = m.StepsLeft
		if F == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, F)
			a = m.M
			b = m.StepsLeft
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if G == 0 {
	} else {
		m.StepsLeft = b - 1
		H = Fn8674(m, G)
		a = m.M
		b = m.StepsLeft
		if H == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, H)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 25837860
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if a2&4 == 0 {
	} else {
		a3 = *(*int32)(unsafe.Add(a, uint32(c)+92))
		I = a3 - 4
		a4 = *(*int32)(unsafe.Add(a, uint32(I)))
		J = a4 - 1
		*(*int32)(unsafe.Add(a, uint32(I))) = J
		if J != 0 {
		} else {
			a5 = *(*int32)(unsafe.Add(a, uint32(c)+92))
			K = a5 - 4
			if K == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, K)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if a6&4 == 0 {
	} else {
		a7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
		L = a7 - 4
		a8 = *(*int32)(unsafe.Add(a, uint32(L)))
		N = a8 - 1
		*(*int32)(unsafe.Add(a, uint32(L))) = N
		if N != 0 {
		} else {
			a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
			O = a9 - 4
			if O == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, O)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = 25837860
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+840)))
	if ba&4 == 0 {
	} else {
		bb = *(*int32)(unsafe.Add(a, uint32(l0)+852))
		P = bb - 4
		bc = *(*int32)(unsafe.Add(a, uint32(P)))
		Q = bc - 1
		*(*int32)(unsafe.Add(a, uint32(P))) = Q
		if Q != 0 {
		} else {
			bd = *(*int32)(unsafe.Add(a, uint32(l0)+852))
			R = bd - 4
			if R == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, R)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	d = l0 + 660
	*(*int32)(unsafe.Add(a, uint32(d))) = 25900324
	i = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if i == 0 {
	} else {
		j = i - 4
		S = *(*int32)(unsafe.Add(a, uint32(j)))
		if S != 0 {
			k = S << 6
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				l = k + i
				*(*int32)(unsafe.Add(a, uint32(l+-64))) = 25837860
				be = int32(*(*uint8)(unsafe.Add(a, uint32(l-60))))
				if be&4 == 0 {
				} else {
					T = l - 48
					bf = *(*int32)(unsafe.Add(a, uint32(T)))
					U = bf - 4
					bg = *(*int32)(unsafe.Add(a, uint32(U)))
					V = bg - 1
					*(*int32)(unsafe.Add(a, uint32(U))) = V
					if V != 0 {
					} else {
						bh = *(*int32)(unsafe.Add(a, uint32(T)))
						W = bh - 4
						if W == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, W)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				X = k + -64
				if X != 0 {
					k = X
					continue
				}
				break
				break
			}
		} else {
		}
		if j == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, j)
			a = m.M
			b = m.StepsLeft
		}
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+164))
	if Y == 0 {
	} else {
		m.StepsLeft = b - 1
		Z = Fn8674(m, Y)
		a = m.M
		b = m.StepsLeft
		if Z == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, Z)
			a = m.M
			b = m.StepsLeft
		}
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if aa == 0 {
	} else {
		m.StepsLeft = b - 1
		ab = Fn8674(m, aa)
		a = m.M
		b = m.StepsLeft
		if ab == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, ab)
			a = m.M
			b = m.StepsLeft
		}
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if ac == 0 {
	} else {
		m.StepsLeft = b - 1
		ad = Fn8674(m, ac)
		a = m.M
		b = m.StepsLeft
		if ad == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, ad)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 25837860
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if bi&4 == 0 {
	} else {
		bj = *(*int32)(unsafe.Add(a, uint32(d)+92))
		ae = bj - 4
		bk = *(*int32)(unsafe.Add(a, uint32(ae)))
		af = bk - 1
		*(*int32)(unsafe.Add(a, uint32(ae))) = af
		if af != 0 {
		} else {
			bl = *(*int32)(unsafe.Add(a, uint32(d)+92))
			ag = bl - 4
			if ag == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ag)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25837860
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bm&4 == 0 {
	} else {
		bn = *(*int32)(unsafe.Add(a, uint32(d)+28))
		ah = bn - 4
		bo = *(*int32)(unsafe.Add(a, uint32(ah)))
		ai = bo - 1
		*(*int32)(unsafe.Add(a, uint32(ah))) = ai
		if ai != 0 {
		} else {
			bp = *(*int32)(unsafe.Add(a, uint32(d)+28))
			aj = bp - 4
			if aj == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aj)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+588)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = 25898948
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+592)))
	if bq&4 == 0 {
	} else {
		br = *(*int32)(unsafe.Add(a, uint32(l0)+604))
		ak = br - 4
		bs = *(*int32)(unsafe.Add(a, uint32(ak)))
		al = bs - 1
		*(*int32)(unsafe.Add(a, uint32(ak))) = al
		if al != 0 {
		} else {
			bt = *(*int32)(unsafe.Add(a, uint32(l0)+604))
			am = bt - 4
			if am == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, am)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+512)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+508)) = 25898948
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+516)))
	if bu&4 == 0 {
	} else {
		bv = *(*int32)(unsafe.Add(a, uint32(l0)+528))
		an = bv - 4
		bw = *(*int32)(unsafe.Add(a, uint32(an)))
		ao = bw - 1
		*(*int32)(unsafe.Add(a, uint32(an))) = ao
		if ao != 0 {
		} else {
			bx = *(*int32)(unsafe.Add(a, uint32(l0)+528))
			ap = bx - 4
			if ap == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ap)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+440)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = 25898948
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+444)))
	if by&4 == 0 {
	} else {
		bz = *(*int32)(unsafe.Add(a, uint32(l0)+456))
		aq = bz - 4
		bA = *(*int32)(unsafe.Add(a, uint32(aq)))
		ar = bA - 1
		*(*int32)(unsafe.Add(a, uint32(aq))) = ar
		if ar != 0 {
		} else {
			bB = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			as = bB - 4
			if as == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, as)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 25898948
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+372)))
	if bC&4 == 0 {
	} else {
		bD = *(*int32)(unsafe.Add(a, uint32(l0)+384))
		at = bD - 4
		bE = *(*int32)(unsafe.Add(a, uint32(at)))
		au = bE - 1
		*(*int32)(unsafe.Add(a, uint32(at))) = au
		if au != 0 {
		} else {
			bF = *(*int32)(unsafe.Add(a, uint32(l0)+384))
			av = bF - 4
			if av == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, av)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = 25898948
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+300)))
	if bG&4 == 0 {
	} else {
		bH = *(*int32)(unsafe.Add(a, uint32(l0)+312))
		aw = bH - 4
		bI = *(*int32)(unsafe.Add(a, uint32(aw)))
		ax = bI - 1
		*(*int32)(unsafe.Add(a, uint32(aw))) = ax
		if ax != 0 {
		} else {
			bJ = *(*int32)(unsafe.Add(a, uint32(l0)+312))
			ay = bJ - 4
			if ay == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, ay)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 25898948
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+228)))
	if bK&4 == 0 {
	} else {
		bL = *(*int32)(unsafe.Add(a, uint32(l0)+240))
		az = bL - 4
		bM = *(*int32)(unsafe.Add(a, uint32(az)))
		aA = bM - 1
		*(*int32)(unsafe.Add(a, uint32(az))) = aA
		if aA != 0 {
		} else {
			bN = *(*int32)(unsafe.Add(a, uint32(l0)+240))
			aB = bN - 4
			if aB == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aB)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 25898948
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if bO&4 == 0 {
	} else {
		bP = *(*int32)(unsafe.Add(a, uint32(l0)+164))
		aC = bP - 4
		bQ = *(*int32)(unsafe.Add(a, uint32(aC)))
		aD = bQ - 1
		*(*int32)(unsafe.Add(a, uint32(aC))) = aD
		if aD != 0 {
		} else {
			bR = *(*int32)(unsafe.Add(a, uint32(l0)+164))
			aE = bR - 4
			if aE == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aE)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 25898948
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if bS&4 == 0 {
	} else {
		bT = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		aF = bT - 4
		bU = *(*int32)(unsafe.Add(a, uint32(aF)))
		aG = bU - 1
		*(*int32)(unsafe.Add(a, uint32(aF))) = aG
		if aG != 0 {
		} else {
			bV = *(*int32)(unsafe.Add(a, uint32(l0)+92))
			aH = bV - 4
			if aH == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aH)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25898948
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bW&4 == 0 {
	} else {
		bX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		aI = bX - 4
		bY = *(*int32)(unsafe.Add(a, uint32(aI)))
		aJ = bY - 1
		*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
		if aJ != 0 {
		} else {
			bZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			aK = bZ - 4
			if aK == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, aK)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn10564(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, L, b, N, c, w, x, O, y, z, A, B, P, n, Q, R int32
	var C, S, q, h, T, D, r, U, V, W, j, X, Y, Z, E, aa int32
	var s, e, ab, F, o, ac, ad, ae, G, af, t, f, ag, H, p, ah int32
	var ai, aj, I, ak, i, al, am, an, ao, J, ap, u, d, aq, K, k int32
	var ar, as, at, au, av, g, aw, ax, ay, az, aA, l int32
	v = 0
	L = m.G0
	b = L + -64
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if c < v {
		goto s
	}
	w = c >> 5
t:
	switch w - 1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	default:
	}
a:
	l = -1
f:
	return l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25905956
	return 4
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25905932
	return 1
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25905920
	return 6
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25905926
	if h == 2 {
		l = 7
		goto f
	}
	goto a
y:
	if c&1 != 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c&2 != 0 {
		goto z
	}
	g = av
A:
	if g == 25905976 {
		goto p
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if aw != 111 {
		goto c
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if ax != 116 {
		goto c
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if ay != 104 {
		goto c
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if az != 101 {
		goto c
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if aA == 114 {
		goto p
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 25905976
	goto a
x:
	if c&1 != 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c&2 != 0 {
		goto B
	}
	i = ak
C:
	if i == 25905956 {
		goto m
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if al != 109 {
		goto h
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if am != 97 {
		goto h
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if an != 110 {
		goto h
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if ao == 121 {
		goto m
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 25905956
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if J&1 != 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = base.I32_extend16_s(J)
	if u < 0 {
		goto D
	}
	d = u >> 5
E:
	if d <= 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u&2 != 0 {
		goto F
	}
	K = aq
G:
	k = d>>31&d<<1 + K
	if k == 25905966 {
		goto b
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if ar != 122 {
		goto i
	}
	if uint32(d) < 2 {
		goto b
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	if as != 101 {
		goto i
	}
	if d == 2 {
		goto b
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if at != 114 {
		goto i
	}
	if uint32(d) < 4 {
		goto b
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if au == 111 {
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25905966
	goto a
w:
	if c&1 != 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c&2 != 0 {
		goto H
	}
	j = W
I:
	if j == 25905932 {
		goto n
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if X != 111 {
		goto j
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if Y != 110 {
		goto j
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if Z == 101 {
		goto n
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 25905932
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if E&1 != 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = base.I32_extend16_s(E)
	if s < 0 {
		goto J
	}
	e = s >> 5
K:
	if e <= 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s&2 != 0 {
		goto L
	}
	F = ab
M:
	o = e>>31&e<<1 + F
	if o == 25905940 {
		goto d
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if ac != 116 {
		goto k
	}
	if uint32(e) < 2 {
		goto d
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if ad != 119 {
		goto k
	}
	if e == 2 {
		goto d
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if ae == 111 {
		goto d
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25905940
N:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if G&1 != 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = base.I32_extend16_s(G)
	if t < 0 {
		goto O
	}
	f = t >> 5
P:
	if f <= 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t&2 != 0 {
		goto Q
	}
	H = ag
R:
	p = f>>31&f<<1 + H
	if p == 25905948 {
		goto e
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if ah != 102 {
		goto l
	}
	if uint32(f) < 2 {
		goto e
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	if ai != 101 {
		goto l
	}
	if f == 2 {
		goto e
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if aj == 119 {
		goto e
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25905948
	goto a
v:
	if c&1 != 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c&2 != 0 {
		goto S
	}
	n = P
T:
	if n == 25905920 {
		goto o
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if Q != 61 {
		goto q
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if R == 48 {
		goto o
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25905920
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if C&1 != 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = base.I32_extend16_s(C)
	if q < 0 {
		goto U
	}
	h = q >> 5
V:
	if h <= 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q&2 != 0 {
		goto W
	}
	D = T
X:
	r = h>>31&h<<1 + D
	if r == 25905926 {
		goto g
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if U != 61 {
		goto r
	}
	if uint32(h) < 2 {
		goto g
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	if V == 49 {
		goto g
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25905926
	goto a
u:
	x = 6
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c&2 != 0 {
		goto Y
	}
	y = O
Z:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if z == 49 {
		goto aa
	}
	A = -1
ab:
	if z == 48 {
		goto ac
	}
	B = A
ad:
	return B
s:
	w = N
	goto t
Y:
	y = l0 + x
	goto Z
aa:
	A = 7
	goto ab
ac:
	B = x
	goto ad
S:
	n = l0 + 6
	goto T
U:
	h = S
	goto V
W:
	D = l0 + 6
	goto X
H:
	j = l0 + 6
	goto I
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25905940
	if e == 3 {
		l = 2
		goto f
	}
	goto N
J:
	e = aa
	goto K
L:
	F = l0 + 6
	goto M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25905948
	I = 3
	if f != I {
		goto a
	}
	l = I
	goto f
O:
	f = af
	goto P
Q:
	H = l0 + 6
	goto R
B:
	i = l0 + 6
	goto C
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25905966
	if d != 4 {
		goto a
	}
	l = v
	goto f
D:
	d = ap
	goto E
F:
	K = l0 + 6
	goto G
p:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25905976
	return 5
z:
	g = l0 + 6
	goto A
}
