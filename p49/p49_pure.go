//go:build !arm64 && !amd64

package p49

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p48"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn141(m *base.Module) {
	var a, b, c, d int32
	_, _ = c, d
	a = 0
	b = 25945264
	c = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(m.M, _consts[0])), base.Ui32(int32(1))))
	d = base.AtomicNotify(m, a, b, int32(2147483647))
	return
}
func Fn450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aq, bo, h, l, ar, as, at, au, av, n, aw, q, r, c, bp, o int32
	var i, d, D, ax, bq, ay, E, F, G, az, aA, aB, aC, H, I, aD int32
	var aE, aF, aG, e, s, aH, J, aI, K, L, N, aJ, aK, O, aL, aM int32
	var aN, P, Q, t, R, aO, aP, aQ, j, aR, aS, aT, S, aU, aV, u int32
	var aW, T, U, aX, p, V, v, br, W, X, f, g, w, aY, k, aZ int32
	var a0, a1, bs, Y, a2, Z, aa, a3, x, y, z, ab, bt, a4, ac, bu int32
	var ad, bv, a5, ae, A, a6, af, a7, a8, a9, ag, ah, bw, ba, ai, bx int32
	var aj, by, bb, bc, ak, al, B, am, an, bd, be, ao, bf, bg, bh, C int32
	var ap, bi, bj int32
	var bk, bl, bm, bn, bz, bA, bB, bC, bD, bE, bF, bG int64
	_ = bp
	aq = 0
	bo = m.G0
	h = bo - 336
	m.G0 = h
	bk = 4611686018427387904
	bl = base.I64_extend_i32_u(l1)
	bm = base.I64_div_u_s(bk, bl)
	if 4097 <= uint32(l1) {
		goto j
	}
	at = 64
	au = l1 - int32(uint32(l1)>>1)
	if uint32(at) <= uint32(au) {
		goto k
	}
	av = au
l:
	n = av
m:
	bn = bm + base.I64_extend_i32_u(base.B2i32(bm*bl != bk))
	aw = l0 + 16
	q = 1
	r = aq
	c = aq
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = base.B2i32(uint32(c) < uint32(l1))
	if uint32(c) < uint32(l1) {
		goto o
	}
	T = 1
	U = 0
p:
	if uint32(r) < 2 {
		bg = q
		bh = r
		goto c
	}
	aX = c << 3
	p = q
	V = r
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = V - 1
	br = int32(*(*uint8)(unsafe.Add(b, uint32(v+(h+270)))))
	if uint32(br) < uint32(U) {
		bg = p
		bh = V
		goto c
	}
	W = *(*int32)(unsafe.Add(b, uint32(h+4+v<<2)))
	X = 1
	f = int32(uint32(W) >> (uint(X) % 32))
	g = int32(uint32(p) >> (uint(X) % 32))
	w = f + g
	aY = 0
	if base.B2i32(uint32(w) <= uint32(l3))&base.B2i32((p|W)&X == aY) == aY {
		goto r
	}
	ao = w << 1
s:
	bf = 1
	if uint32(bf) < uint32(v) {
		p = ao
		V = v
		goto q
	}
	C = bf
	ap = ao
t:
	*(*uint8)(unsafe.Add(b, uint32(h+270+C))) = uint8(U)
	*(*int32)(unsafe.Add(b, uint32(h+4+C<<2))) = ap
	if uint32(c) < uint32(l1) {
		goto u
	}
	if ap&1 == 0 {
		goto v
	}
w:
	m.G0 = h + 336
	m.StepsLeft = a
	return
j:
	l = 1
	ar = base.I32_clz(l1|l) ^ 31
	as = int32(uint32(ar)>>(uint(l)%32)) + ar&l
	n = int32(uint32(int32(int64(l<<(uint(as)%32))+int64(int32(uint32(l1)>>(uint(as)%32))))) >> (uint(l) % 32))
	goto m
k:
	av = at
	goto l
o:
	o = c << 3
	i = l0 + o
	d = l1 - c
	if uint32(d) < uint32(n) {
		goto d
	}
	if uint32(d) < 2 {
		goto x
	}
	D = *(*int32)(unsafe.Add(b, uint32(i)+8))
	ax = 24
	bq = *(*int32)(unsafe.Add(b, uint32(i)))
	ay = base.B2i32(uint32(int32(uint32(D)>>(uint(ax)%32))) < uint32(int32(uint32(bq)>>(uint(ax)%32))))
	if ay == 0 {
		goto y
	}
	if d == 2 {
		goto z
	}
	H = 2
	I = o + aw
	aD = D
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = 24
	aF = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(int32(uint32(aD)>>(uint(aE)%32))) <= uint32(int32(uint32(aF)>>(uint(aE)%32))) {
		e = H
		goto e
	}
	aG = H + 1
	if d != aG {
		H = aG
		I = I + 8
		aD = aF
		goto A
	}
B:
	e = d
e:
	if uint32(e) < uint32(n) {
		goto d
	}
	if ay == 0 {
		j = e
		goto a
	}
	s = int32(uint32(e) >> 1)
	if s == 0 {
		j = e
		goto a
	}
	aH = e << 3
	J = i + aH
	aI = 0
	if s == 1 {
		Q = e
		t = aI
		R = J
		goto f
	}
	K = aI
	L = l0
	N = l0 + aH
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = 8
	aK = o + N - aJ
	bz = *(*int64)(unsafe.Add(b, uint32(aK)))
	O = L + o
	bA = *(*int64)(unsafe.Add(b, uint32(O)))
	*(*int64)(unsafe.Add(b, uint32(aK))) = bA
	*(*int64)(unsafe.Add(b, uint32(O))) = bz
	aL = O + aJ
	bB = *(*int64)(unsafe.Add(b, uint32(aL)))
	aM = J + (K^536870910)<<3
	bC = *(*int64)(unsafe.Add(b, uint32(aM)))
	*(*int64)(unsafe.Add(b, uint32(aL))) = bC
	*(*int64)(unsafe.Add(b, uint32(aM))) = bB
	aN = 16
	P = K + 2
	if s&2147483646 != P {
		K = P
		L = L + aN
		N = N - aN
		goto C
	}
	if s&1 == 0 {
		j = e
		goto a
	}
	Q = e
	t = P
	R = J
f:
	aO = 3
	aP = i + t<<(uint(aO)%32)
	bD = *(*int64)(unsafe.Add(b, uint32(aP)))
	aQ = R + (t^-1)<<(uint(aO)%32)
	bE = *(*int64)(unsafe.Add(b, uint32(aQ)))
	*(*int64)(unsafe.Add(b, uint32(aP))) = bE
	*(*int64)(unsafe.Add(b, uint32(aQ))) = bD
	j = Q
a:
	aR = 1
	u = j<<(uint(aR)%32) | aR
g:
	aW = 1
	T = u
	U = base.I32_wrap_i64(base.I64_clz(bn*base.I64_extend_i32_u(c<<1+int32(uint32(u)>>(uint(aW)%32))) ^ (base.I64_extend_i32_u(c-int32(uint32(q)>>(uint(aW)%32)))+base.I64_extend_i32_u(c))*bn))
	goto p
d:
	if uint32(d) < uint32(n) {
		goto D
	}
	aS = n
E:
	if l4 == 0 {
		u = aS << 1
		goto g
	}
	aT = 32
	if uint32(aT) <= uint32(d) {
		goto F
	}
	S = d
G:
	aU = 0
	m.StepsLeft = a - 1
	Fn453(m, i, S, l2, l3, aU, aU)
	b = m.M
	a = m.StepsLeft
	aV = 1
	u = S<<(uint(aV)%32) | aV
	goto g
x:
	j = d
	goto a
z:
	Q = 2
	t = 0
	R = i + 16
	goto f
y:
	E = 2
	if d == E {
		j = E
		goto a
	}
	F = E
	G = o + aw
	az = D
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = 24
	aB = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(int32(uint32(aB)>>(uint(aA)%32))) < uint32(int32(uint32(az)>>(uint(aA)%32))) {
		e = F
		goto e
	}
	aC = F + 1
	if d != aC {
		F = aC
		G = G + 8
		az = aB
		goto H
	}
	goto B
D:
	aS = d
	goto E
F:
	S = aT
	goto G
c:
	C = bh
	ap = bg
	goto t
h:
	if p&1 == 0 {
		goto I
	}
J:
	a1 = 0
	if base.B2i32(g == a1)|base.B2i32(f == a1) != 0 {
		goto b
	}
	bs = base.B2i32(uint32(g) < uint32(f))
	if uint32(g) < uint32(f) {
		goto K
	}
	Y = f
L:
	if uint32(l3) < uint32(Y) {
		goto b
	}
	a2 = 3
	Z = k + f<<(uint(a2)%32)
	aa = Y << (uint(a2) % 32)
	if aa != 0 {
		goto M
	}
N:
	x = l2 + aa
	if bs == 0 {
		goto O
	}
	af = l0 - 8 + aX
	a7 = x
	a8 = Z
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = 8
	ag = a8 - a9
	ah = a7 - a9
	bw = *(*int32)(unsafe.Add(b, uint32(ah)))
	ba = 24
	ai = int32(uint32(bw) >> (uint(ba) % 32))
	bx = *(*int32)(unsafe.Add(b, uint32(ag)))
	aj = int32(uint32(bx) >> (uint(ba) % 32))
	by = base.B2i32(uint32(ai) < uint32(aj))
	if uint32(ai) < uint32(aj) {
		goto Q
	}
	bb = ah
R:
	bG = *(*int64)(unsafe.Add(b, uint32(bb)))
	*(*int64)(unsafe.Add(b, uint32(af))) = bG
	bc = 3
	ak = ah + by<<(uint(bc)%32)
	al = ag + base.B2i32(uint32(aj) <= uint32(ai))<<(uint(bc)%32)
	if al == k {
		goto S
	}
	if l2 != ak {
		af = af - 8
		a7 = ak
		a8 = al
		goto P
	}
S:
	B = l2
	am = ak
	an = al
i:
	bd = am - B
	if bd == 0 {
		goto b
	}
	base.MemoryCopy(m, an, B, bd)
b:
	be = 1
	ao = w<<(uint(be)%32) | be
	goto s
T:
	aZ = 1
	m.StepsLeft = a - 1
	Fn453(m, k, f, l2, l3, base.I32_clz(f|aZ)<<(uint(aZ)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto h
r:
	k = l0 + (c-w)<<3
	if W&1 == 0 {
		goto T
	}
	goto h
I:
	a0 = 1
	m.StepsLeft = a - 1
	Fn453(m, k+f<<3, g, l2, l3, base.I32_clz(g|a0)<<(uint(a0)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto J
K:
	Y = g
	goto L
M:
	if uint32(g) < uint32(f) {
		goto U
	}
	a3 = k
V:
	base.MemoryCopy(m, l2, a3, aa)
	goto N
U:
	a3 = Z
	goto V
O:
	y = l2
	z = Z
	ab = k
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = *(*int32)(unsafe.Add(b, uint32(z)))
	a4 = 24
	ac = int32(uint32(bt) >> (uint(a4) % 32))
	bu = *(*int32)(unsafe.Add(b, uint32(y)))
	ad = int32(uint32(bu) >> (uint(a4) % 32))
	bv = base.B2i32(uint32(ac) < uint32(ad))
	if uint32(ac) < uint32(ad) {
		goto X
	}
	a5 = y
Y:
	bF = *(*int64)(unsafe.Add(b, uint32(a5)))
	*(*int64)(unsafe.Add(b, uint32(ab))) = bF
	ae = ab + 8
	A = y + base.B2i32(uint32(ad) <= uint32(ac))<<3
	if A == x {
		B = A
		am = x
		an = ae
		goto i
	}
	a6 = z + bv<<3
	if a6 != l0+aX {
		y = A
		z = a6
		ab = ae
		goto W
	}
	B = A
	am = x
	an = ae
	goto i
X:
	a5 = z
	goto Y
Q:
	bb = ag
	goto R
u:
	bi = 1
	q = T
	r = C + bi
	c = int32(uint32(T)>>(uint(bi)%32)) + c
	goto n
v:
	bj = 1
	m.StepsLeft = a - 1
	Fn453(m, l0, l1, l2, l3, base.I32_clz(l1|bj)<<(uint(bj)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto w
}
func Fn451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aq, bo, h, l, ar, as, at, au, av, n, aw, q, r, c, bp, o int32
	var i, d, D, ax, bq, ay, E, F, G, az, aA, aB, aC, H, I, aD int32
	var aE, aF, aG, e, s, aH, J, aI, K, L, N, aJ, aK, O, aL, aM int32
	var aN, P, Q, t, R, aO, aP, aQ, j, aR, aS, aT, S, aU, aV, u int32
	var aW, T, U, aX, p, V, v, br, W, X, f, g, w, aY, k, aZ int32
	var a0, a1, bs, Y, a2, Z, aa, a3, x, y, z, ab, bt, a4, ac, bu int32
	var ad, bv, a5, ae, A, a6, af, a7, a8, a9, ag, ah, bw, ba, ai, bx int32
	var aj, by, bb, bc, ak, al, B, am, an, bd, be, ao, bf, bg, bh, C int32
	var ap, bi, bj int32
	var bk, bl, bm, bn, bz, bA, bB, bC, bD, bE, bF, bG int64
	_ = bp
	aq = 0
	bo = m.G0
	h = bo - 336
	m.G0 = h
	bk = 4611686018427387904
	bl = base.I64_extend_i32_u(l1)
	bm = base.I64_div_u_s(bk, bl)
	if 4097 <= uint32(l1) {
		goto j
	}
	at = 64
	au = l1 - int32(uint32(l1)>>1)
	if uint32(at) <= uint32(au) {
		goto k
	}
	av = au
l:
	n = av
m:
	bn = bm + base.I64_extend_i32_u(base.B2i32(bm*bl != bk))
	aw = l0 + 16
	q = 1
	r = aq
	c = aq
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = base.B2i32(uint32(c) < uint32(l1))
	if uint32(c) < uint32(l1) {
		goto o
	}
	T = 1
	U = 0
p:
	if uint32(r) < 2 {
		bg = q
		bh = r
		goto c
	}
	aX = c << 3
	p = q
	V = r
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = V - 1
	br = int32(*(*uint8)(unsafe.Add(b, uint32(v+(h+270)))))
	if uint32(br) < uint32(U) {
		bg = p
		bh = V
		goto c
	}
	W = *(*int32)(unsafe.Add(b, uint32(h+4+v<<2)))
	X = 1
	f = int32(uint32(W) >> (uint(X) % 32))
	g = int32(uint32(p) >> (uint(X) % 32))
	w = f + g
	aY = 0
	if base.B2i32(uint32(w) <= uint32(l3))&base.B2i32((p|W)&X == aY) == aY {
		goto r
	}
	ao = w << 1
s:
	bf = 1
	if uint32(bf) < uint32(v) {
		p = ao
		V = v
		goto q
	}
	C = bf
	ap = ao
t:
	*(*uint8)(unsafe.Add(b, uint32(h+270+C))) = uint8(U)
	*(*int32)(unsafe.Add(b, uint32(h+4+C<<2))) = ap
	if uint32(c) < uint32(l1) {
		goto u
	}
	if ap&1 == 0 {
		goto v
	}
w:
	m.G0 = h + 336
	m.StepsLeft = a
	return
j:
	l = 1
	ar = base.I32_clz(l1|l) ^ 31
	as = int32(uint32(ar)>>(uint(l)%32)) + ar&l
	n = int32(uint32(int32(int64(l<<(uint(as)%32))+int64(int32(uint32(l1)>>(uint(as)%32))))) >> (uint(l) % 32))
	goto m
k:
	av = at
	goto l
o:
	o = c << 3
	i = l0 + o
	d = l1 - c
	if uint32(d) < uint32(n) {
		goto d
	}
	if uint32(d) < 2 {
		goto x
	}
	D = *(*int32)(unsafe.Add(b, uint32(i)+8))
	ax = 24
	bq = *(*int32)(unsafe.Add(b, uint32(i)))
	ay = base.B2i32(uint32(int32(uint32(D)>>(uint(ax)%32))) < uint32(int32(uint32(bq)>>(uint(ax)%32))))
	if ay == 0 {
		goto y
	}
	if d == 2 {
		goto z
	}
	H = 2
	I = o + aw
	aD = D
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = 24
	aF = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(int32(uint32(aD)>>(uint(aE)%32))) <= uint32(int32(uint32(aF)>>(uint(aE)%32))) {
		e = H
		goto e
	}
	aG = H + 1
	if d != aG {
		H = aG
		I = I + 8
		aD = aF
		goto A
	}
B:
	e = d
e:
	if uint32(e) < uint32(n) {
		goto d
	}
	if ay == 0 {
		j = e
		goto a
	}
	s = int32(uint32(e) >> 1)
	if s == 0 {
		j = e
		goto a
	}
	aH = e << 3
	J = i + aH
	aI = 0
	if s == 1 {
		Q = e
		t = aI
		R = J
		goto f
	}
	K = aI
	L = l0
	N = l0 + aH
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = 8
	aK = o + N - aJ
	bz = *(*int64)(unsafe.Add(b, uint32(aK)))
	O = L + o
	bA = *(*int64)(unsafe.Add(b, uint32(O)))
	*(*int64)(unsafe.Add(b, uint32(aK))) = bA
	*(*int64)(unsafe.Add(b, uint32(O))) = bz
	aL = O + aJ
	bB = *(*int64)(unsafe.Add(b, uint32(aL)))
	aM = J + (K^536870910)<<3
	bC = *(*int64)(unsafe.Add(b, uint32(aM)))
	*(*int64)(unsafe.Add(b, uint32(aL))) = bC
	*(*int64)(unsafe.Add(b, uint32(aM))) = bB
	aN = 16
	P = K + 2
	if s&2147483646 != P {
		K = P
		L = L + aN
		N = N - aN
		goto C
	}
	if s&1 == 0 {
		j = e
		goto a
	}
	Q = e
	t = P
	R = J
f:
	aO = 3
	aP = i + t<<(uint(aO)%32)
	bD = *(*int64)(unsafe.Add(b, uint32(aP)))
	aQ = R + (t^-1)<<(uint(aO)%32)
	bE = *(*int64)(unsafe.Add(b, uint32(aQ)))
	*(*int64)(unsafe.Add(b, uint32(aP))) = bE
	*(*int64)(unsafe.Add(b, uint32(aQ))) = bD
	j = Q
a:
	aR = 1
	u = j<<(uint(aR)%32) | aR
g:
	aW = 1
	T = u
	U = base.I32_wrap_i64(base.I64_clz(bn*base.I64_extend_i32_u(c<<1+int32(uint32(u)>>(uint(aW)%32))) ^ (base.I64_extend_i32_u(c-int32(uint32(q)>>(uint(aW)%32)))+base.I64_extend_i32_u(c))*bn))
	goto p
d:
	if uint32(d) < uint32(n) {
		goto D
	}
	aS = n
E:
	if l4 == 0 {
		u = aS << 1
		goto g
	}
	aT = 32
	if uint32(aT) <= uint32(d) {
		goto F
	}
	S = d
G:
	aU = 0
	m.StepsLeft = a - 1
	Fn452(m, i, S, l2, l3, aU, aU)
	b = m.M
	a = m.StepsLeft
	aV = 1
	u = S<<(uint(aV)%32) | aV
	goto g
x:
	j = d
	goto a
z:
	Q = 2
	t = 0
	R = i + 16
	goto f
y:
	E = 2
	if d == E {
		j = E
		goto a
	}
	F = E
	G = o + aw
	az = D
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = 24
	aB = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(int32(uint32(aB)>>(uint(aA)%32))) < uint32(int32(uint32(az)>>(uint(aA)%32))) {
		e = F
		goto e
	}
	aC = F + 1
	if d != aC {
		F = aC
		G = G + 8
		az = aB
		goto H
	}
	goto B
D:
	aS = d
	goto E
F:
	S = aT
	goto G
c:
	C = bh
	ap = bg
	goto t
h:
	if p&1 == 0 {
		goto I
	}
J:
	a1 = 0
	if base.B2i32(g == a1)|base.B2i32(f == a1) != 0 {
		goto b
	}
	bs = base.B2i32(uint32(g) < uint32(f))
	if uint32(g) < uint32(f) {
		goto K
	}
	Y = f
L:
	if uint32(l3) < uint32(Y) {
		goto b
	}
	a2 = 3
	Z = k + f<<(uint(a2)%32)
	aa = Y << (uint(a2) % 32)
	if aa != 0 {
		goto M
	}
N:
	x = l2 + aa
	if bs == 0 {
		goto O
	}
	af = l0 - 8 + aX
	a7 = x
	a8 = Z
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = 8
	ag = a8 - a9
	ah = a7 - a9
	bw = *(*int32)(unsafe.Add(b, uint32(ah)))
	ba = 24
	ai = int32(uint32(bw) >> (uint(ba) % 32))
	bx = *(*int32)(unsafe.Add(b, uint32(ag)))
	aj = int32(uint32(bx) >> (uint(ba) % 32))
	by = base.B2i32(uint32(ai) < uint32(aj))
	if uint32(ai) < uint32(aj) {
		goto Q
	}
	bb = ah
R:
	bG = *(*int64)(unsafe.Add(b, uint32(bb)))
	*(*int64)(unsafe.Add(b, uint32(af))) = bG
	bc = 3
	ak = ah + by<<(uint(bc)%32)
	al = ag + base.B2i32(uint32(aj) <= uint32(ai))<<(uint(bc)%32)
	if al == k {
		goto S
	}
	if l2 != ak {
		af = af - 8
		a7 = ak
		a8 = al
		goto P
	}
S:
	B = l2
	am = ak
	an = al
i:
	bd = am - B
	if bd == 0 {
		goto b
	}
	base.MemoryCopy(m, an, B, bd)
b:
	be = 1
	ao = w<<(uint(be)%32) | be
	goto s
T:
	aZ = 1
	m.StepsLeft = a - 1
	Fn452(m, k, f, l2, l3, base.I32_clz(f|aZ)<<(uint(aZ)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto h
r:
	k = l0 + (c-w)<<3
	if W&1 == 0 {
		goto T
	}
	goto h
I:
	a0 = 1
	m.StepsLeft = a - 1
	Fn452(m, k+f<<3, g, l2, l3, base.I32_clz(g|a0)<<(uint(a0)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto J
K:
	Y = g
	goto L
M:
	if uint32(g) < uint32(f) {
		goto U
	}
	a3 = k
V:
	base.MemoryCopy(m, l2, a3, aa)
	goto N
U:
	a3 = Z
	goto V
O:
	y = l2
	z = Z
	ab = k
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = *(*int32)(unsafe.Add(b, uint32(z)))
	a4 = 24
	ac = int32(uint32(bt) >> (uint(a4) % 32))
	bu = *(*int32)(unsafe.Add(b, uint32(y)))
	ad = int32(uint32(bu) >> (uint(a4) % 32))
	bv = base.B2i32(uint32(ac) < uint32(ad))
	if uint32(ac) < uint32(ad) {
		goto X
	}
	a5 = y
Y:
	bF = *(*int64)(unsafe.Add(b, uint32(a5)))
	*(*int64)(unsafe.Add(b, uint32(ab))) = bF
	ae = ab + 8
	A = y + base.B2i32(uint32(ad) <= uint32(ac))<<3
	if A == x {
		B = A
		am = x
		an = ae
		goto i
	}
	a6 = z + bv<<3
	if a6 != l0+aX {
		y = A
		z = a6
		ab = ae
		goto W
	}
	B = A
	am = x
	an = ae
	goto i
X:
	a5 = z
	goto Y
Q:
	bb = ag
	goto R
u:
	bi = 1
	q = T
	r = C + bi
	c = int32(uint32(T)>>(uint(bi)%32)) + c
	goto n
v:
	bj = 1
	m.StepsLeft = a - 1
	Fn452(m, l0, l1, l2, l3, base.I32_clz(l1|bj)<<(uint(bj)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto w
}
func Fn452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eb, A, L, d, c, N, az, O, v, w, B, aA, aB, ec, ed, ee int32
	var aC, aD, aE, ef, aF, bL, eg, bM, bN, eh, bO, bP, bQ, ei, aG, bR int32
	var ej, bS, bT, ek, bU, bV, bW, l, aH, el, bX, bY, em, aI, P, Q int32
	var aJ, C, aK, bZ, b0, b1, n, i, D, aL, b2, en, b3, b4, b5, eo int32
	var b6, b7, b8, ep, b9, ca, aM, cb, eq, cc, cd, aN, R, aO, aP, ce int32
	var cf, S, cg, aQ, aR, ch, er, ci, cj, aS, aT, ck, g, cl, cm, E int32
	var aU, cn, co, x, F, aV, aW, cp, aX, cq, cr, aY, aZ, cs, ct, cu int32
	var a0, T, U, a1, G, a2, cv, cw, cx, o, j, H, a3, cy, es, cz int32
	var cA, cB, et, cC, cD, cE, eu, cF, cG, a4, cH, ev, cI, cJ, a5, V int32
	var a6, a7, cK, cL, W, cM, a8, a9, cN, ew, cO, cP, ba, bb, cQ, h int32
	var cR, X, I, cS, bc, cT, bd, y, J, be, cU, bf, cV, cW, bg, bh int32
	var cX, cY, cZ, bi, ex, e, ey, p, c0, ez, c1, Y, c2, eA, t, z int32
	var c3, c4, eB, eC, c5, eD, eE, eF, c6, eG, eH, f, k, q, c7, bj int32
	var bk, eI, c8, Z, eJ, c9, da, eK, db, bl, aa, ab, eL, dc, ac, dd int32
	var bm, ad, ae, eM, de, df, af, dg, ag, bn, bo, eN, dh, di, dj, ah int32
	var r, bp, bq, eO, dk, ai, eP, dl, dm, eQ, dn, br, aj, ak, eR, do int32
	var dp, bs, al, dq, am, an, eS, ao, dr, ap, bt, bu, eT, ds, dt, du int32
	var dv, dw, dx, s, bv, bw, dy, dz, dA, eU, aq, bx, dB, dC, eV, dD int32
	var dE, dF, K, dG, by, bz, bA, bB, dH, dI, dJ, eW, bC, bD, bE, dK int32
	var dL, eX, dM, dN, dO, dP, dQ, dR, ar, as, at, au, bF, bG, eY, dS int32
	var bH, eZ, bI, e0, dT, e1, dU, av, e2, aw, e3, dV, dW, dX, dY, dZ int32
	var d0, u, ax, d1, d2, d3, ay, e4, d4, d5, d6, d7 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	var fl, fm, fn, fo, fp, fq, d8, d9, ea, fr, fs, ft, fu, fv, fw, fx int64
	var fy, fz, fA, fB, bJ, fC, bK, fD, fE, fF, fG int64
	_, _, _, _, _, _, _, _, _ = eI, eL, eM, eN, eO, eR, eS, eT, e3
	eb = m.G0
	A = eb - 16
	m.G0 = A
	if uint32(l1) < 33 {
		goto h
	}
	L = l2 - 8
	d = l0
	c = l1
	N = l4
	az = l5
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto i
	}
	O = int32(uint32(c) >> 3)
	v = d + O*56
	w = d + O<<5
	if 64 <= uint32(c) {
		goto j
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = 24
	bR = int32(uint32(ei) >> (uint(aG) % 32))
	ej = *(*int32)(unsafe.Add(a, uint32(w)))
	bS = int32(uint32(ej) >> (uint(aG) % 32))
	bT = base.B2i32(uint32(bR) < uint32(bS))
	ek = *(*int32)(unsafe.Add(a, uint32(v)))
	bU = int32(uint32(ek) >> (uint(aG) % 32))
	if bT^base.B2i32(uint32(bS) < uint32(bU)) != 0 {
		goto k
	}
	bV = w
l:
	if bT^base.B2i32(uint32(bR) < uint32(bU)) != 0 {
		goto m
	}
	bW = bV
n:
	l = bW
o:
	aH = N - 1
	el = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = el
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bX
	bY = int32(uint32(l-d) >> 3)
	if az != 0 {
		goto p
	}
q:
	if uint32(l3) < uint32(c) {
		goto c
	}
	aI = c << 3
	P = l2 + aI
	Q = d
	aJ = P
	C = bY
	aK = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = C - 3
	if uint32(bZ) <= uint32(C) {
		goto s
	}
	b0 = 0
t:
	b1 = d + b0<<3
	if uint32(Q) < uint32(b1) {
		goto u
	}
	R = Q
	aO = aJ
	aP = aK
v:
	ce = d + C<<3
	if uint32(R) < uint32(ce) {
		goto w
	}
	aT = R
	ck = aO
	g = aP
x:
	if c != C {
		goto y
	}
	E = g << 3
	if E != 0 {
		goto z
	}
A:
	aU = c - g
	if c == g {
		goto d
	}
	cn = aU & 3
	co = 0
	if uint32(g-c) <= 4294967292 {
		goto B
	}
	cq = co
C:
	cr = cq << 3
	aY = L + (aI - cr)
	aZ = d + cr + E
	cs = cn
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = ff
	ct = 8
	cu = cs - 1
	if cu != 0 {
		aY = aY - ct
		aZ = aZ + ct
		cs = cu
		goto D
	}
d:
	if g == 0 {
		goto e
	}
	if uint32(c) < uint32(g) {
		goto E
	}
	m.StepsLeft = b - 1
	Fn452(m, d+E, aU, l2, l3, aH, A+8)
	a = m.M
	b = m.StepsLeft
	if 33 <= uint32(g) {
		c = g
		N = aH
		goto b
	}
	f = d
	k = g
f:
	if uint32(k) < 2 {
		goto a
	}
	q = int32(uint32(k) >> 1)
	if uint32(k) <= 15 {
		goto F
	}
	dv = 3
	dw = l2 + k<<(uint(dv)%32)
	m.StepsLeft = b - 1
	Fn427(m, f, l2, dw)
	a = m.M
	b = m.StepsLeft
	dx = q << (uint(dv) % 32)
	m.StepsLeft = b - 1
	Fn427(m, f+dx, l2+dx, dw - -64)
	a = m.M
	b = m.StepsLeft
	s = 8
g:
	if uint32(s) < uint32(q) {
		goto G
	}
H:
	dF = q << 3
	K = l2 + dF
	dG = k - q
	if uint32(s) < uint32(dG) {
		goto I
	}
J:
	dP = 8
	dQ = k<<3 - dP
	dR = q
	ar = l2
	as = K
	at = K - dP
	au = l2 + dQ
	bF = f
	bG = dQ + f
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = *(*int32)(unsafe.Add(a, uint32(as)))
	dS = 24
	bH = int32(uint32(eY) >> (uint(dS) % 32))
	eZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	bI = int32(uint32(eZ) >> (uint(dS) % 32))
	e0 = base.B2i32(uint32(bH) < uint32(bI))
	if uint32(bH) < uint32(bI) {
		goto L
	}
	dT = ar
M:
	fE = *(*int64)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(bF))) = fE
	e1 = *(*int32)(unsafe.Add(a, uint32(au)))
	dU = 24
	av = int32(uint32(e1) >> (uint(dU) % 32))
	e2 = *(*int32)(unsafe.Add(a, uint32(at)))
	aw = int32(uint32(e2) >> (uint(dU) % 32))
	e3 = base.B2i32(uint32(av) < uint32(aw))
	if uint32(av) < uint32(aw) {
		goto N
	}
	dV = au
O:
	fF = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(bG))) = fF
	if uint32(av) < uint32(aw) {
		goto P
	}
	dW = 0
Q:
	dX = at + dW
	if uint32(aw) <= uint32(av) {
		goto R
	}
	dY = 0
S:
	dZ = au + dY
	d0 = 3
	u = ar + base.B2i32(uint32(bI) <= uint32(bH))<<(uint(d0)%32)
	ax = as + e0<<(uint(d0)%32)
	d1 = 8
	d2 = bF + d1
	d3 = dR - 1
	if d3 != 0 {
		dR = d3
		ar = u
		as = ax
		at = dX
		au = dZ
		bF = d2
		bG = bG - d1
		goto K
	}
	ay = dX + 8
	if k&1 != 0 {
		goto T
	}
	d6 = ax
	d7 = u
U:
	if base.B2i32(d7 == ay)&base.B2i32(d6 == dZ+8) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn197(m, 21521804, 153, 21521880)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = A + 16
	m.StepsLeft = b
	return
h:
	f = l0
	k = l1
	goto f
c:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ey = m.G0
	p = ey - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 25338864
	c0 = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(c0)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 25335920
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	ez = m.G0
	c1 = 16
	Y = ez - c1
	m.G0 = Y
	c2 = p + 20
	fr = *(*int64)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = c2
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = fr
	eA = m.G0
	t = eA - c1
	m.G0 = t
	z = Y + 4
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if c4&c0 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = z
	eF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+8)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+9)))
	m.StepsLeft = b - 1
	Fn535(m, t, 25335264, eF, eG, eH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bi = 25335936
	ex = m.G0
	e = ex - 32
	m.G0 = e
	if uint32(h) <= uint32(c) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	d9 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | d9
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | d9
	m.StepsLeft = b - 1
	Fn197(m, 8389200, e+16, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn451(m, d, c, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	if 8 <= uint32(O) {
		goto Y
	}
	aC = d
	aD = w
	aE = v
Z:
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	aF = 24
	bL = int32(uint32(ef) >> (uint(aF) % 32))
	eg = *(*int32)(unsafe.Add(a, uint32(aD)))
	bM = int32(uint32(eg) >> (uint(aF) % 32))
	bN = base.B2i32(uint32(bL) < uint32(bM))
	eh = *(*int32)(unsafe.Add(a, uint32(aE)))
	bO = int32(uint32(eh) >> (uint(aF) % 32))
	if bN^base.B2i32(uint32(bM) < uint32(bO)) != 0 {
		goto aa
	}
	bP = aD
ab:
	if bN^base.B2i32(uint32(bL) < uint32(bO)) != 0 {
		goto ac
	}
	bQ = bP
ad:
	l = bQ
	goto o
Y:
	B = int32(uint32(O) >> 3)
	aA = B << 5
	aB = B * 56
	m.StepsLeft = b - 1
	ec = Fn426(m, d, d+aA, d+aB, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ed = Fn426(m, w, w+aA, w+aB, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ee = Fn426(m, v, v+aA, v+aB, B)
	a = m.M
	b = m.StepsLeft
	aC = ec
	aD = ed
	aE = ee
	goto Z
aa:
	bP = aE
	goto ab
ac:
	bQ = aC
	goto ad
k:
	bV = v
	goto l
m:
	bW = d
	goto n
e:
	if uint32(l3) < uint32(c) {
		goto c
	}
	a0 = c << 3
	T = l2 + a0
	U = d
	a1 = T
	G = bY
	a2 = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = G - 3
	if uint32(cv) <= uint32(G) {
		goto af
	}
	cw = 0
ag:
	cx = d + cw<<3
	if uint32(U) < uint32(cx) {
		goto ah
	}
	V = U
	a6 = a1
	a7 = a2
ai:
	cK = d + G<<3
	if uint32(V) < uint32(cK) {
		goto aj
	}
	bb = V
	cQ = a6
	h = a7
ak:
	if c != G {
		goto al
	}
	X = h << 3
	if X != 0 {
		goto am
	}
an:
	if c == h {
		goto a
	}
	I = c - h
	cS = I & 3
	bc = d + X
	cT = 0
	if uint32(h-c) <= 4294967292 {
		goto ao
	}
	cV = cT
ap:
	cW = cV << 3
	bg = L - cW + a0
	bh = d + cW + X
	cX = cS
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = fq
	cY = 8
	cZ = cX - 1
	if cZ != 0 {
		bg = bg - cY
		bh = bh + cY
		cX = cZ
		goto aq
	}
ar:
	if uint32(h) <= uint32(c) {
		goto as
	}
	goto W
p:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(az)+3)))
	if uint32(int32(uint32(bX)>>24)) <= uint32(em) {
		goto e
	}
	goto q
s:
	b0 = bZ
	goto t
u:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	i = Q
	D = aJ
	aL = aK
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	en = base.B2i32(uint32(b2) < uint32(n))
	if uint32(b2) < uint32(n) {
		goto au
	}
	b3 = D - 8
av:
	e5 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(aL<<3+b3))) = e5
	b4 = aL + en
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(i+11))))
	eo = base.B2i32(uint32(b5) < uint32(n))
	if uint32(b5) < uint32(n) {
		goto aw
	}
	b6 = D - 16
ax:
	e6 = *(*int64)(unsafe.Add(a, uint32(i+8)))
	*(*int64)(unsafe.Add(a, uint32(b4<<3+b6))) = e6
	b7 = b4 + eo
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+19))))
	ep = base.B2i32(uint32(b8) < uint32(n))
	if uint32(b8) < uint32(n) {
		goto ay
	}
	b9 = D - 24
az:
	e7 = *(*int64)(unsafe.Add(a, uint32(i+16)))
	*(*int64)(unsafe.Add(a, uint32(b7<<3+b9))) = e7
	ca = b7 + ep
	aM = D - 32
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(i+27))))
	eq = base.B2i32(uint32(cb) < uint32(n))
	if uint32(cb) < uint32(n) {
		goto aA
	}
	cc = aM
aB:
	e8 = *(*int64)(unsafe.Add(a, uint32(i+24)))
	*(*int64)(unsafe.Add(a, uint32(ca<<3+cc))) = e8
	cd = ca + eq
	aN = i + 32
	if uint32(aN) < uint32(b1) {
		i = aN
		D = aM
		aL = cd
		goto at
	}
	R = aN
	aO = aM
	aP = cd
	goto v
au:
	b3 = l2
	goto av
aw:
	b6 = l2
	goto ax
ay:
	b9 = l2
	goto az
aA:
	cc = l2
	goto aB
w:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	S = R
	cg = aO
	aQ = aP
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = cg - 8
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(S)+3)))
	er = base.B2i32(uint32(ch) < uint32(cf))
	if uint32(ch) < uint32(cf) {
		goto aD
	}
	ci = aR
aE:
	e9 = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(aQ<<3+ci))) = e9
	cj = aQ + er
	aS = S + 8
	if uint32(aS) < uint32(ce) {
		S = aS
		cg = aR
		aQ = cj
		goto aC
	}
	aT = aS
	ck = aR
	g = cj
	goto x
aD:
	ci = l2
	goto aE
y:
	cl = 8
	cm = ck - cl
	fa = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(cm+g<<3))) = fa
	Q = aT + cl
	aJ = cm
	C = c
	aK = g
	goto r
z:
	base.MemoryCopy(m, d, l2, E)
	goto A
B:
	x = d + E
	F = co
	aV = L + aI
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(x))) = fb
	aW = 3
	fc = *(*int64)(unsafe.Add(a, uint32(P+(F^536870910)<<(uint(aW)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+8))) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(P+(F^536870909)<<(uint(aW)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+16))) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(P+(F^536870908)<<(uint(aW)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+24))) = fe
	cp = 32
	aX = F + 4
	if aU&-4 != aX {
		x = x + cp
		F = aX
		aV = aV - cp
		goto aF
	}
	if cn == 0 {
		goto d
	}
	cq = aX
	goto C
af:
	cw = cv
	goto ag
ah:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	j = U
	H = a1
	a3 = a2
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	es = base.B2i32(uint32(cy) <= uint32(o))
	if uint32(cy) <= uint32(o) {
		goto aH
	}
	cz = H - 8
aI:
	fg = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(a3<<3+cz))) = fg
	cA = es + a3
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j+11))))
	et = base.B2i32(uint32(cB) <= uint32(o))
	if uint32(cB) <= uint32(o) {
		goto aJ
	}
	cC = H - 16
aK:
	fh = *(*int64)(unsafe.Add(a, uint32(j+8)))
	*(*int64)(unsafe.Add(a, uint32(cA<<3+cC))) = fh
	cD = cA + et
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(j+19))))
	eu = base.B2i32(uint32(cE) <= uint32(o))
	if uint32(cE) <= uint32(o) {
		goto aL
	}
	cF = H - 24
aM:
	fi = *(*int64)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(cD<<3+cF))) = fi
	cG = cD + eu
	a4 = H - 32
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(j+27))))
	ev = base.B2i32(uint32(cH) <= uint32(o))
	if uint32(cH) <= uint32(o) {
		goto aN
	}
	cI = a4
aO:
	fj = *(*int64)(unsafe.Add(a, uint32(j+24)))
	*(*int64)(unsafe.Add(a, uint32(cG<<3+cI))) = fj
	cJ = cG + ev
	a5 = j + 32
	if uint32(a5) < uint32(cx) {
		j = a5
		H = a4
		a3 = cJ
		goto aG
	}
	V = a5
	a6 = a4
	a7 = cJ
	goto ai
aH:
	cz = l2
	goto aI
aJ:
	cC = l2
	goto aK
aL:
	cF = l2
	goto aM
aN:
	cI = l2
	goto aO
aj:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	W = V
	cM = a6
	a8 = a7
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = cM - 8
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(W)+3)))
	ew = base.B2i32(uint32(cN) <= uint32(cL))
	if uint32(cN) <= uint32(cL) {
		goto aQ
	}
	cO = a9
aR:
	fk = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(a8<<3+cO))) = fk
	cP = ew + a8
	ba = W + 8
	if uint32(ba) < uint32(cK) {
		W = ba
		cM = a9
		a8 = cP
		goto aP
	}
	bb = ba
	cQ = a9
	h = cP
	goto ak
aQ:
	cO = l2
	goto aR
al:
	fl = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(l2+h<<3))) = fl
	cR = 8
	U = bb + cR
	a1 = cQ - cR
	G = c
	a2 = h + 1
	goto ae
am:
	base.MemoryCopy(m, d, l2, X)
	goto an
ao:
	bd = a0 + L
	y = bc
	J = cT
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(y))) = fm
	be = 3
	fn = *(*int64)(unsafe.Add(a, uint32(T+(J^536870910)<<(uint(be)%32))))
	*(*int64)(unsafe.Add(a, uint32(y+8))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(T+(J^536870909)<<(uint(be)%32))))
	*(*int64)(unsafe.Add(a, uint32(y+16))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(T+(J^536870908)<<(uint(be)%32))))
	*(*int64)(unsafe.Add(a, uint32(y+24))) = fp
	cU = 32
	bf = J + 4
	if I&-4 != bf {
		bd = bd - cU
		y = y + cU
		J = bf
		goto aS
	}
	if cS == 0 {
		goto ar
	}
	cV = bf
	goto ap
as:
	if uint32(I) < 33 {
		f = bc
		k = I
		goto f
	}
	d = bc
	c = I
	N = aH
	az = 0
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ea = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | ea
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | ea
	m.StepsLeft = b - 1
	Fn197(m, 8389257, e+16, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if base.B2i32(uint32(h) <= uint32(c))|base.B2i32(uint32(c) < uint32(c)) != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	d8 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | d8
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | d8
	m.StepsLeft = b - 1
	Fn197(m, 8389105, e+16, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	eB = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = int32(uint32(c4) >> 1)
	*(*int32)(unsafe.Add(a, uint32(t))) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+8)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+9)))
	m.StepsLeft = b - 1
	Fn535(m, t, 25335236, eC, eD, eE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if uint32(k) <= 7 {
		goto aU
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	eI = base.B2i32(uint32(bj) < uint32(bk))
	if uint32(bj) < uint32(bk) {
		goto aV
	}
	c8 = 16
aW:
	Z = f + c8
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = 24
	da = int32(uint32(eJ) >> (uint(c9) % 32))
	eK = *(*int32)(unsafe.Add(a, uint32(f)))
	db = int32(uint32(eK) >> (uint(c9) % 32))
	bl = f + base.B2i32(uint32(da) < uint32(db))<<3
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+3)))
	eL = base.B2i32(uint32(aa) < uint32(ab))
	if uint32(aa) < uint32(ab) {
		goto aX
	}
	dc = bl
aY:
	fu = *(*int64)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fu
	ac = f + base.B2i32(uint32(db) <= uint32(da))<<3
	if uint32(bj) < uint32(bk) {
		goto aZ
	}
	dd = 24
a0:
	bm = f + dd
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+3)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	eM = base.B2i32(uint32(ad) < uint32(ae))
	if uint32(ad) < uint32(ae) {
		goto a1
	}
	de = bm
a2:
	fv = *(*int64)(unsafe.Add(a, uint32(de)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = fv
	if uint32(aa) < uint32(ab) {
		goto a3
	}
	df = Z
a4:
	if uint32(ad) < uint32(ae) {
		goto a5
	}
	af = df
a6:
	if uint32(ad) < uint32(ae) {
		goto a7
	}
	dg = ac
a8:
	if uint32(aa) < uint32(ab) {
		goto a9
	}
	ag = dg
ba:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+3)))
	eN = base.B2i32(uint32(bn) < uint32(bo))
	if uint32(bn) < uint32(bo) {
		goto bb
	}
	dh = ag
bc:
	fw = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fw
	if uint32(bn) < uint32(bo) {
		goto bd
	}
	di = af
be:
	fx = *(*int64)(unsafe.Add(a, uint32(di)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = fx
	dj = q << 3
	ah = l2 + dj
	r = dj + f
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+27)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+19)))
	eO = base.B2i32(uint32(bp) < uint32(bq))
	if uint32(bp) < uint32(bq) {
		goto bf
	}
	dk = 16
bg:
	ai = r + dk
	eP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dl = 24
	dm = int32(uint32(eP) >> (uint(dl) % 32))
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	dn = int32(uint32(eQ) >> (uint(dl) % 32))
	br = r + base.B2i32(uint32(dm) < uint32(dn))<<3
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+3)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(br)+3)))
	eR = base.B2i32(uint32(aj) < uint32(ak))
	if uint32(aj) < uint32(ak) {
		goto bh
	}
	do = br
bi:
	fy = *(*int64)(unsafe.Add(a, uint32(do)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = fy
	if uint32(bp) < uint32(bq) {
		goto bj
	}
	dp = 24
bk:
	bs = r + dp
	al = r + base.B2i32(uint32(dn) <= uint32(dm))<<3
	if uint32(aj) < uint32(ak) {
		goto bl
	}
	dq = ai
bm:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+3)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(al)+3)))
	eS = base.B2i32(uint32(am) < uint32(an))
	if uint32(am) < uint32(an) {
		goto bn
	}
	ao = dq
bo:
	if uint32(am) < uint32(an) {
		goto bp
	}
	dr = al
bq:
	if uint32(aj) < uint32(ak) {
		goto br
	}
	ap = dr
bs:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+3)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+3)))
	eT = base.B2i32(uint32(bt) < uint32(bu))
	if uint32(bt) < uint32(bu) {
		goto bt
	}
	ds = ap
bu:
	fz = *(*int64)(unsafe.Add(a, uint32(ds)))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = fz
	if uint32(bt) < uint32(bu) {
		goto bv
	}
	dt = ao
bw:
	fA = *(*int64)(unsafe.Add(a, uint32(dt)))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = fA
	if uint32(am) < uint32(an) {
		goto bx
	}
	du = bs
by:
	fB = *(*int64)(unsafe.Add(a, uint32(du)))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = fB
	s = 4
	goto g
aU:
	fs = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fs
	c7 = q << 3
	ft = *(*int64)(unsafe.Add(a, uint32(c7+f)))
	*(*int64)(unsafe.Add(a, uint32(l2+c7))) = ft
	s = 1
	goto g
aV:
	c8 = 24
	goto aW
aX:
	dc = Z
	goto aY
aZ:
	dd = 16
	goto a0
a1:
	de = ac
	goto a2
a3:
	df = ac
	goto a4
a5:
	af = bm
	goto a6
a7:
	dg = Z
	goto a8
a9:
	ag = bl
	goto ba
bb:
	dh = af
	goto bc
bd:
	di = ag
	goto be
bf:
	dk = 24
	goto bg
bh:
	do = ai
	goto bi
bj:
	dp = 16
	goto bk
bl:
	dq = al
	goto bm
bn:
	ao = bs
	goto bo
bp:
	dr = ai
	goto bq
br:
	ap = br
	goto bs
bt:
	ds = ao
	goto bu
bv:
	dt = ap
	goto bw
bx:
	du = al
	goto by
G:
	bv = s << 3
	bw = s
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = bw << 3
	dz = l2 + dy
	bJ = *(*int64)(unsafe.Add(a, uint32(dy+f)))
	*(*int64)(unsafe.Add(a, uint32(dz))) = bJ
	dA = int32(uint32(base.I32_wrap_i64(bJ)) >> 24)
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(dz-5))))
	if uint32(dA) < uint32(eU) {
		goto bA
	}
bB:
	dE = bw + 1
	if dE != q {
		bv = bv + 8
		bw = dE
		goto bz
	}
	goto H
bA:
	aq = bv
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = l2 + aq
	dB = 8
	fC = *(*int64)(unsafe.Add(a, uint32(bx-dB)))
	*(*int64)(unsafe.Add(a, uint32(bx))) = fC
	if aq == dB {
		dD = l2
		goto bD
	}
	dC = aq - 8
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bx-13))))
	if uint32(dA) < uint32(eV) {
		aq = dC
		goto bC
	}
	dD = l2 + dC
bD:
	*(*int64)(unsafe.Add(a, uint32(dD))) = bJ
	goto bB
I:
	by = s << 3
	bz = s
	bA = K
	bB = 8
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = bz << 3
	dI = K + dH
	bK = *(*int64)(unsafe.Add(a, uint32(dH+(dF+f))))
	*(*int64)(unsafe.Add(a, uint32(dI))) = bK
	dJ = int32(uint32(base.I32_wrap_i64(bK)) >> 24)
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(dI-5))))
	if uint32(dJ) < uint32(eW) {
		goto bF
	}
bG:
	dN = 8
	dO = bz + 1
	if dO != dG {
		bz = dO
		bA = bA + dN
		bB = bB - dN
		goto bE
	}
	goto J
bF:
	bC = bA
	bD = bB
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = bC + by
	fD = *(*int64)(unsafe.Add(a, uint32(bE-8)))
	*(*int64)(unsafe.Add(a, uint32(bE))) = fD
	if bD == by {
		dM = K
		goto bI
	}
	dK = 8
	dL = bC - dK
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bE-13))))
	if uint32(dJ) < uint32(eX) {
		bC = dL
		bD = bD + dK
		goto bH
	}
	dM = dL + by
bI:
	*(*int64)(unsafe.Add(a, uint32(dM))) = bK
	goto bG
L:
	dT = as
	goto M
N:
	dV = at
	goto O
P:
	dW = -8
	goto Q
R:
	dY = -8
	goto S
T:
	e4 = base.B2i32(uint32(u) < uint32(ay))
	if uint32(u) < uint32(ay) {
		goto bJ
	}
	d4 = ax
bK:
	fG = *(*int64)(unsafe.Add(a, uint32(d4)))
	*(*int64)(unsafe.Add(a, uint32(d2))) = fG
	d5 = 3
	d6 = ax + base.B2i32(uint32(ay) <= uint32(u))<<(uint(d5)%32)
	d7 = u + e4<<(uint(d5)%32)
	goto U
bJ:
	d4 = u
	goto bK
}
func Fn453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eb, A, L, d, c, N, az, O, v, w, B, aA, aB, ec, ed, ee int32
	var aC, aD, aE, ef, aF, bL, eg, bM, bN, eh, bO, bP, bQ, ei, aG, bR int32
	var ej, bS, bT, ek, bU, bV, bW, l, aH, el, bX, bY, em, aI, P, Q int32
	var aJ, C, aK, bZ, b0, b1, n, i, D, aL, b2, en, b3, b4, b5, eo int32
	var b6, b7, b8, ep, b9, ca, aM, cb, eq, cc, cd, aN, R, aO, aP, ce int32
	var cf, S, cg, aQ, aR, ch, er, ci, cj, aS, aT, ck, g, cl, cm, E int32
	var aU, cn, co, x, F, aV, aW, cp, aX, cq, cr, aY, aZ, cs, ct, cu int32
	var a0, T, U, a1, G, a2, cv, cw, cx, o, j, H, a3, cy, es, cz int32
	var cA, cB, et, cC, cD, cE, eu, cF, cG, a4, cH, ev, cI, cJ, a5, V int32
	var a6, a7, cK, cL, W, cM, a8, a9, cN, ew, cO, cP, ba, bb, cQ, h int32
	var cR, X, I, cS, bc, cT, bd, y, J, be, cU, bf, cV, cW, bg, bh int32
	var cX, cY, cZ, bi, ex, e, ey, p, c0, ez, c1, Y, c2, eA, t, z int32
	var c3, c4, eB, eC, c5, eD, eE, eF, c6, eG, eH, f, k, q, c7, bj int32
	var bk, eI, c8, Z, eJ, c9, da, eK, db, bl, aa, ab, eL, dc, ac, dd int32
	var bm, ad, ae, eM, de, df, af, dg, ag, bn, bo, eN, dh, di, dj, ah int32
	var r, bp, bq, eO, dk, ai, eP, dl, dm, eQ, dn, br, aj, ak, eR, do int32
	var dp, bs, al, dq, am, an, eS, ao, dr, ap, bt, bu, eT, ds, dt, du int32
	var dv, dw, dx, s, bv, bw, dy, dz, dA, eU, aq, bx, dB, dC, eV, dD int32
	var dE, dF, K, dG, by, bz, bA, bB, dH, dI, dJ, eW, bC, bD, bE, dK int32
	var dL, eX, dM, dN, dO, dP, dQ, dR, ar, as, at, au, bF, bG, eY, dS int32
	var bH, eZ, bI, e0, dT, e1, dU, av, e2, aw, e3, dV, dW, dX, dY, dZ int32
	var d0, u, ax, d1, d2, d3, ay, e4, d4, d5, d6, d7 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	var fl, fm, fn, fo, fp, fq, d8, d9, ea, fr, fs, ft, fu, fv, fw, fx int64
	var fy, fz, fA, fB, bJ, fC, bK, fD, fE, fF, fG int64
	_, _, _, _, _, _, _, _, _ = eI, eL, eM, eN, eO, eR, eS, eT, e3
	eb = m.G0
	A = eb - 16
	m.G0 = A
	if uint32(l1) < 33 {
		goto h
	}
	L = l2 - 8
	d = l0
	c = l1
	N = l4
	az = l5
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto i
	}
	O = int32(uint32(c) >> 3)
	v = d + O*56
	w = d + O<<5
	if 64 <= uint32(c) {
		goto j
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = 24
	bR = int32(uint32(ei) >> (uint(aG) % 32))
	ej = *(*int32)(unsafe.Add(a, uint32(w)))
	bS = int32(uint32(ej) >> (uint(aG) % 32))
	bT = base.B2i32(uint32(bR) < uint32(bS))
	ek = *(*int32)(unsafe.Add(a, uint32(v)))
	bU = int32(uint32(ek) >> (uint(aG) % 32))
	if bT^base.B2i32(uint32(bS) < uint32(bU)) != 0 {
		goto k
	}
	bV = w
l:
	if bT^base.B2i32(uint32(bR) < uint32(bU)) != 0 {
		goto m
	}
	bW = bV
n:
	l = bW
o:
	aH = N - 1
	el = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = el
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bX
	bY = int32(uint32(l-d) >> 3)
	if az != 0 {
		goto p
	}
q:
	if uint32(l3) < uint32(c) {
		goto c
	}
	aI = c << 3
	P = l2 + aI
	Q = d
	aJ = P
	C = bY
	aK = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = C - 3
	if uint32(bZ) <= uint32(C) {
		goto s
	}
	b0 = 0
t:
	b1 = d + b0<<3
	if uint32(Q) < uint32(b1) {
		goto u
	}
	R = Q
	aO = aJ
	aP = aK
v:
	ce = d + C<<3
	if uint32(R) < uint32(ce) {
		goto w
	}
	aT = R
	ck = aO
	g = aP
x:
	if c != C {
		goto y
	}
	E = g << 3
	if E != 0 {
		goto z
	}
A:
	aU = c - g
	if c == g {
		goto d
	}
	cn = aU & 3
	co = 0
	if uint32(g-c) <= 4294967292 {
		goto B
	}
	cq = co
C:
	cr = cq << 3
	aY = L + (aI - cr)
	aZ = d + cr + E
	cs = cn
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = ff
	ct = 8
	cu = cs - 1
	if cu != 0 {
		aY = aY - ct
		aZ = aZ + ct
		cs = cu
		goto D
	}
d:
	if g == 0 {
		goto e
	}
	if uint32(c) < uint32(g) {
		goto E
	}
	m.StepsLeft = b - 1
	Fn453(m, d+E, aU, l2, l3, aH, A+8)
	a = m.M
	b = m.StepsLeft
	if 33 <= uint32(g) {
		c = g
		N = aH
		goto b
	}
	f = d
	k = g
f:
	if uint32(k) < 2 {
		goto a
	}
	q = int32(uint32(k) >> 1)
	if uint32(k) <= 15 {
		goto F
	}
	dv = 3
	dw = l2 + k<<(uint(dv)%32)
	m.StepsLeft = b - 1
	Fn427(m, f, l2, dw)
	a = m.M
	b = m.StepsLeft
	dx = q << (uint(dv) % 32)
	m.StepsLeft = b - 1
	Fn427(m, f+dx, l2+dx, dw - -64)
	a = m.M
	b = m.StepsLeft
	s = 8
g:
	if uint32(s) < uint32(q) {
		goto G
	}
H:
	dF = q << 3
	K = l2 + dF
	dG = k - q
	if uint32(s) < uint32(dG) {
		goto I
	}
J:
	dP = 8
	dQ = k<<3 - dP
	dR = q
	ar = l2
	as = K
	at = K - dP
	au = l2 + dQ
	bF = f
	bG = dQ + f
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = *(*int32)(unsafe.Add(a, uint32(as)))
	dS = 24
	bH = int32(uint32(eY) >> (uint(dS) % 32))
	eZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	bI = int32(uint32(eZ) >> (uint(dS) % 32))
	e0 = base.B2i32(uint32(bH) < uint32(bI))
	if uint32(bH) < uint32(bI) {
		goto L
	}
	dT = ar
M:
	fE = *(*int64)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(bF))) = fE
	e1 = *(*int32)(unsafe.Add(a, uint32(au)))
	dU = 24
	av = int32(uint32(e1) >> (uint(dU) % 32))
	e2 = *(*int32)(unsafe.Add(a, uint32(at)))
	aw = int32(uint32(e2) >> (uint(dU) % 32))
	e3 = base.B2i32(uint32(av) < uint32(aw))
	if uint32(av) < uint32(aw) {
		goto N
	}
	dV = au
O:
	fF = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(bG))) = fF
	if uint32(av) < uint32(aw) {
		goto P
	}
	dW = 0
Q:
	dX = at + dW
	if uint32(aw) <= uint32(av) {
		goto R
	}
	dY = 0
S:
	dZ = au + dY
	d0 = 3
	u = ar + base.B2i32(uint32(bI) <= uint32(bH))<<(uint(d0)%32)
	ax = as + e0<<(uint(d0)%32)
	d1 = 8
	d2 = bF + d1
	d3 = dR - 1
	if d3 != 0 {
		dR = d3
		ar = u
		as = ax
		at = dX
		au = dZ
		bF = d2
		bG = bG - d1
		goto K
	}
	ay = dX + 8
	if k&1 != 0 {
		goto T
	}
	d6 = ax
	d7 = u
U:
	if base.B2i32(d7 == ay)&base.B2i32(d6 == dZ+8) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn197(m, 21521804, 153, 21521880)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = A + 16
	m.StepsLeft = b
	return
h:
	f = l0
	k = l1
	goto f
c:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ey = m.G0
	p = ey - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 25338864
	c0 = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(c0)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 25335920
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	ez = m.G0
	c1 = 16
	Y = ez - c1
	m.G0 = Y
	c2 = p + 20
	fr = *(*int64)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = c2
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = fr
	eA = m.G0
	t = eA - c1
	m.G0 = t
	z = Y + 4
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if c4&c0 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = z
	eF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+8)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+9)))
	m.StepsLeft = b - 1
	Fn535(m, t, 25335264, eF, eG, eH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bi = 25335936
	ex = m.G0
	e = ex - 32
	m.G0 = e
	if uint32(h) <= uint32(c) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	d9 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | d9
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | d9
	m.StepsLeft = b - 1
	Fn197(m, 8389200, e+16, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn450(m, d, c, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	if 8 <= uint32(O) {
		goto Y
	}
	aC = d
	aD = w
	aE = v
Z:
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	aF = 24
	bL = int32(uint32(ef) >> (uint(aF) % 32))
	eg = *(*int32)(unsafe.Add(a, uint32(aD)))
	bM = int32(uint32(eg) >> (uint(aF) % 32))
	bN = base.B2i32(uint32(bL) < uint32(bM))
	eh = *(*int32)(unsafe.Add(a, uint32(aE)))
	bO = int32(uint32(eh) >> (uint(aF) % 32))
	if bN^base.B2i32(uint32(bM) < uint32(bO)) != 0 {
		goto aa
	}
	bP = aD
ab:
	if bN^base.B2i32(uint32(bL) < uint32(bO)) != 0 {
		goto ac
	}
	bQ = bP
ad:
	l = bQ
	goto o
Y:
	B = int32(uint32(O) >> 3)
	aA = B << 5
	aB = B * 56
	m.StepsLeft = b - 1
	ec = Fn426(m, d, d+aA, d+aB, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ed = Fn426(m, w, w+aA, w+aB, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ee = Fn426(m, v, v+aA, v+aB, B)
	a = m.M
	b = m.StepsLeft
	aC = ec
	aD = ed
	aE = ee
	goto Z
aa:
	bP = aE
	goto ab
ac:
	bQ = aC
	goto ad
k:
	bV = v
	goto l
m:
	bW = d
	goto n
e:
	if uint32(l3) < uint32(c) {
		goto c
	}
	a0 = c << 3
	T = l2 + a0
	U = d
	a1 = T
	G = bY
	a2 = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = G - 3
	if uint32(cv) <= uint32(G) {
		goto af
	}
	cw = 0
ag:
	cx = d + cw<<3
	if uint32(U) < uint32(cx) {
		goto ah
	}
	V = U
	a6 = a1
	a7 = a2
ai:
	cK = d + G<<3
	if uint32(V) < uint32(cK) {
		goto aj
	}
	bb = V
	cQ = a6
	h = a7
ak:
	if c != G {
		goto al
	}
	X = h << 3
	if X != 0 {
		goto am
	}
an:
	if c == h {
		goto a
	}
	I = c - h
	cS = I & 3
	bc = d + X
	cT = 0
	if uint32(h-c) <= 4294967292 {
		goto ao
	}
	cV = cT
ap:
	cW = cV << 3
	bg = L - cW + a0
	bh = d + cW + X
	cX = cS
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = fq
	cY = 8
	cZ = cX - 1
	if cZ != 0 {
		bg = bg - cY
		bh = bh + cY
		cX = cZ
		goto aq
	}
ar:
	if uint32(h) <= uint32(c) {
		goto as
	}
	goto W
p:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(az)+3)))
	if uint32(int32(uint32(bX)>>24)) <= uint32(em) {
		goto e
	}
	goto q
s:
	b0 = bZ
	goto t
u:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	i = Q
	D = aJ
	aL = aK
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	en = base.B2i32(uint32(b2) < uint32(n))
	if uint32(b2) < uint32(n) {
		goto au
	}
	b3 = D - 8
av:
	e5 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(aL<<3+b3))) = e5
	b4 = aL + en
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(i+11))))
	eo = base.B2i32(uint32(b5) < uint32(n))
	if uint32(b5) < uint32(n) {
		goto aw
	}
	b6 = D - 16
ax:
	e6 = *(*int64)(unsafe.Add(a, uint32(i+8)))
	*(*int64)(unsafe.Add(a, uint32(b4<<3+b6))) = e6
	b7 = b4 + eo
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+19))))
	ep = base.B2i32(uint32(b8) < uint32(n))
	if uint32(b8) < uint32(n) {
		goto ay
	}
	b9 = D - 24
az:
	e7 = *(*int64)(unsafe.Add(a, uint32(i+16)))
	*(*int64)(unsafe.Add(a, uint32(b7<<3+b9))) = e7
	ca = b7 + ep
	aM = D - 32
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(i+27))))
	eq = base.B2i32(uint32(cb) < uint32(n))
	if uint32(cb) < uint32(n) {
		goto aA
	}
	cc = aM
aB:
	e8 = *(*int64)(unsafe.Add(a, uint32(i+24)))
	*(*int64)(unsafe.Add(a, uint32(ca<<3+cc))) = e8
	cd = ca + eq
	aN = i + 32
	if uint32(aN) < uint32(b1) {
		i = aN
		D = aM
		aL = cd
		goto at
	}
	R = aN
	aO = aM
	aP = cd
	goto v
au:
	b3 = l2
	goto av
aw:
	b6 = l2
	goto ax
ay:
	b9 = l2
	goto az
aA:
	cc = l2
	goto aB
w:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	S = R
	cg = aO
	aQ = aP
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = cg - 8
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(S)+3)))
	er = base.B2i32(uint32(ch) < uint32(cf))
	if uint32(ch) < uint32(cf) {
		goto aD
	}
	ci = aR
aE:
	e9 = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(aQ<<3+ci))) = e9
	cj = aQ + er
	aS = S + 8
	if uint32(aS) < uint32(ce) {
		S = aS
		cg = aR
		aQ = cj
		goto aC
	}
	aT = aS
	ck = aR
	g = cj
	goto x
aD:
	ci = l2
	goto aE
y:
	cl = 8
	cm = ck - cl
	fa = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(cm+g<<3))) = fa
	Q = aT + cl
	aJ = cm
	C = c
	aK = g
	goto r
z:
	base.MemoryCopy(m, d, l2, E)
	goto A
B:
	x = d + E
	F = co
	aV = L + aI
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(x))) = fb
	aW = 3
	fc = *(*int64)(unsafe.Add(a, uint32(P+(F^536870910)<<(uint(aW)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+8))) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(P+(F^536870909)<<(uint(aW)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+16))) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(P+(F^536870908)<<(uint(aW)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+24))) = fe
	cp = 32
	aX = F + 4
	if aU&-4 != aX {
		x = x + cp
		F = aX
		aV = aV - cp
		goto aF
	}
	if cn == 0 {
		goto d
	}
	cq = aX
	goto C
af:
	cw = cv
	goto ag
ah:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	j = U
	H = a1
	a3 = a2
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	es = base.B2i32(uint32(cy) <= uint32(o))
	if uint32(cy) <= uint32(o) {
		goto aH
	}
	cz = H - 8
aI:
	fg = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(a3<<3+cz))) = fg
	cA = es + a3
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j+11))))
	et = base.B2i32(uint32(cB) <= uint32(o))
	if uint32(cB) <= uint32(o) {
		goto aJ
	}
	cC = H - 16
aK:
	fh = *(*int64)(unsafe.Add(a, uint32(j+8)))
	*(*int64)(unsafe.Add(a, uint32(cA<<3+cC))) = fh
	cD = cA + et
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(j+19))))
	eu = base.B2i32(uint32(cE) <= uint32(o))
	if uint32(cE) <= uint32(o) {
		goto aL
	}
	cF = H - 24
aM:
	fi = *(*int64)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(cD<<3+cF))) = fi
	cG = cD + eu
	a4 = H - 32
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(j+27))))
	ev = base.B2i32(uint32(cH) <= uint32(o))
	if uint32(cH) <= uint32(o) {
		goto aN
	}
	cI = a4
aO:
	fj = *(*int64)(unsafe.Add(a, uint32(j+24)))
	*(*int64)(unsafe.Add(a, uint32(cG<<3+cI))) = fj
	cJ = cG + ev
	a5 = j + 32
	if uint32(a5) < uint32(cx) {
		j = a5
		H = a4
		a3 = cJ
		goto aG
	}
	V = a5
	a6 = a4
	a7 = cJ
	goto ai
aH:
	cz = l2
	goto aI
aJ:
	cC = l2
	goto aK
aL:
	cF = l2
	goto aM
aN:
	cI = l2
	goto aO
aj:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	W = V
	cM = a6
	a8 = a7
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = cM - 8
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(W)+3)))
	ew = base.B2i32(uint32(cN) <= uint32(cL))
	if uint32(cN) <= uint32(cL) {
		goto aQ
	}
	cO = a9
aR:
	fk = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(a8<<3+cO))) = fk
	cP = ew + a8
	ba = W + 8
	if uint32(ba) < uint32(cK) {
		W = ba
		cM = a9
		a8 = cP
		goto aP
	}
	bb = ba
	cQ = a9
	h = cP
	goto ak
aQ:
	cO = l2
	goto aR
al:
	fl = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(l2+h<<3))) = fl
	cR = 8
	U = bb + cR
	a1 = cQ - cR
	G = c
	a2 = h + 1
	goto ae
am:
	base.MemoryCopy(m, d, l2, X)
	goto an
ao:
	bd = a0 + L
	y = bc
	J = cT
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(y))) = fm
	be = 3
	fn = *(*int64)(unsafe.Add(a, uint32(T+(J^536870910)<<(uint(be)%32))))
	*(*int64)(unsafe.Add(a, uint32(y+8))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(T+(J^536870909)<<(uint(be)%32))))
	*(*int64)(unsafe.Add(a, uint32(y+16))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(T+(J^536870908)<<(uint(be)%32))))
	*(*int64)(unsafe.Add(a, uint32(y+24))) = fp
	cU = 32
	bf = J + 4
	if I&-4 != bf {
		bd = bd - cU
		y = y + cU
		J = bf
		goto aS
	}
	if cS == 0 {
		goto ar
	}
	cV = bf
	goto ap
as:
	if uint32(I) < 33 {
		f = bc
		k = I
		goto f
	}
	d = bc
	c = I
	N = aH
	az = 0
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ea = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | ea
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | ea
	m.StepsLeft = b - 1
	Fn197(m, 8389257, e+16, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if base.B2i32(uint32(h) <= uint32(c))|base.B2i32(uint32(c) < uint32(c)) != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	d8 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | d8
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | d8
	m.StepsLeft = b - 1
	Fn197(m, 8389105, e+16, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	eB = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = int32(uint32(c4) >> 1)
	*(*int32)(unsafe.Add(a, uint32(t))) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+8)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+9)))
	m.StepsLeft = b - 1
	Fn535(m, t, 25335236, eC, eD, eE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if uint32(k) <= 7 {
		goto aU
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	eI = base.B2i32(uint32(bj) < uint32(bk))
	if uint32(bj) < uint32(bk) {
		goto aV
	}
	c8 = 16
aW:
	Z = f + c8
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = 24
	da = int32(uint32(eJ) >> (uint(c9) % 32))
	eK = *(*int32)(unsafe.Add(a, uint32(f)))
	db = int32(uint32(eK) >> (uint(c9) % 32))
	bl = f + base.B2i32(uint32(da) < uint32(db))<<3
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+3)))
	eL = base.B2i32(uint32(aa) < uint32(ab))
	if uint32(aa) < uint32(ab) {
		goto aX
	}
	dc = bl
aY:
	fu = *(*int64)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fu
	ac = f + base.B2i32(uint32(db) <= uint32(da))<<3
	if uint32(bj) < uint32(bk) {
		goto aZ
	}
	dd = 24
a0:
	bm = f + dd
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+3)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	eM = base.B2i32(uint32(ad) < uint32(ae))
	if uint32(ad) < uint32(ae) {
		goto a1
	}
	de = bm
a2:
	fv = *(*int64)(unsafe.Add(a, uint32(de)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = fv
	if uint32(aa) < uint32(ab) {
		goto a3
	}
	df = Z
a4:
	if uint32(ad) < uint32(ae) {
		goto a5
	}
	af = df
a6:
	if uint32(ad) < uint32(ae) {
		goto a7
	}
	dg = ac
a8:
	if uint32(aa) < uint32(ab) {
		goto a9
	}
	ag = dg
ba:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+3)))
	eN = base.B2i32(uint32(bn) < uint32(bo))
	if uint32(bn) < uint32(bo) {
		goto bb
	}
	dh = ag
bc:
	fw = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fw
	if uint32(bn) < uint32(bo) {
		goto bd
	}
	di = af
be:
	fx = *(*int64)(unsafe.Add(a, uint32(di)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = fx
	dj = q << 3
	ah = l2 + dj
	r = dj + f
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+27)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+19)))
	eO = base.B2i32(uint32(bp) < uint32(bq))
	if uint32(bp) < uint32(bq) {
		goto bf
	}
	dk = 16
bg:
	ai = r + dk
	eP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dl = 24
	dm = int32(uint32(eP) >> (uint(dl) % 32))
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	dn = int32(uint32(eQ) >> (uint(dl) % 32))
	br = r + base.B2i32(uint32(dm) < uint32(dn))<<3
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+3)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(br)+3)))
	eR = base.B2i32(uint32(aj) < uint32(ak))
	if uint32(aj) < uint32(ak) {
		goto bh
	}
	do = br
bi:
	fy = *(*int64)(unsafe.Add(a, uint32(do)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = fy
	if uint32(bp) < uint32(bq) {
		goto bj
	}
	dp = 24
bk:
	bs = r + dp
	al = r + base.B2i32(uint32(dn) <= uint32(dm))<<3
	if uint32(aj) < uint32(ak) {
		goto bl
	}
	dq = ai
bm:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+3)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(al)+3)))
	eS = base.B2i32(uint32(am) < uint32(an))
	if uint32(am) < uint32(an) {
		goto bn
	}
	ao = dq
bo:
	if uint32(am) < uint32(an) {
		goto bp
	}
	dr = al
bq:
	if uint32(aj) < uint32(ak) {
		goto br
	}
	ap = dr
bs:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+3)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+3)))
	eT = base.B2i32(uint32(bt) < uint32(bu))
	if uint32(bt) < uint32(bu) {
		goto bt
	}
	ds = ap
bu:
	fz = *(*int64)(unsafe.Add(a, uint32(ds)))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = fz
	if uint32(bt) < uint32(bu) {
		goto bv
	}
	dt = ao
bw:
	fA = *(*int64)(unsafe.Add(a, uint32(dt)))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = fA
	if uint32(am) < uint32(an) {
		goto bx
	}
	du = bs
by:
	fB = *(*int64)(unsafe.Add(a, uint32(du)))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = fB
	s = 4
	goto g
aU:
	fs = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fs
	c7 = q << 3
	ft = *(*int64)(unsafe.Add(a, uint32(c7+f)))
	*(*int64)(unsafe.Add(a, uint32(l2+c7))) = ft
	s = 1
	goto g
aV:
	c8 = 24
	goto aW
aX:
	dc = Z
	goto aY
aZ:
	dd = 16
	goto a0
a1:
	de = ac
	goto a2
a3:
	df = ac
	goto a4
a5:
	af = bm
	goto a6
a7:
	dg = Z
	goto a8
a9:
	ag = bl
	goto ba
bb:
	dh = af
	goto bc
bd:
	di = ag
	goto be
bf:
	dk = 24
	goto bg
bh:
	do = ai
	goto bi
bj:
	dp = 16
	goto bk
bl:
	dq = al
	goto bm
bn:
	ao = bs
	goto bo
bp:
	dr = ai
	goto bq
br:
	ap = br
	goto bs
bt:
	ds = ao
	goto bu
bv:
	dt = ap
	goto bw
bx:
	du = al
	goto by
G:
	bv = s << 3
	bw = s
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = bw << 3
	dz = l2 + dy
	bJ = *(*int64)(unsafe.Add(a, uint32(dy+f)))
	*(*int64)(unsafe.Add(a, uint32(dz))) = bJ
	dA = int32(uint32(base.I32_wrap_i64(bJ)) >> 24)
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(dz-5))))
	if uint32(dA) < uint32(eU) {
		goto bA
	}
bB:
	dE = bw + 1
	if dE != q {
		bv = bv + 8
		bw = dE
		goto bz
	}
	goto H
bA:
	aq = bv
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = l2 + aq
	dB = 8
	fC = *(*int64)(unsafe.Add(a, uint32(bx-dB)))
	*(*int64)(unsafe.Add(a, uint32(bx))) = fC
	if aq == dB {
		dD = l2
		goto bD
	}
	dC = aq - 8
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bx-13))))
	if uint32(dA) < uint32(eV) {
		aq = dC
		goto bC
	}
	dD = l2 + dC
bD:
	*(*int64)(unsafe.Add(a, uint32(dD))) = bJ
	goto bB
I:
	by = s << 3
	bz = s
	bA = K
	bB = 8
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = bz << 3
	dI = K + dH
	bK = *(*int64)(unsafe.Add(a, uint32(dH+(dF+f))))
	*(*int64)(unsafe.Add(a, uint32(dI))) = bK
	dJ = int32(uint32(base.I32_wrap_i64(bK)) >> 24)
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(dI-5))))
	if uint32(dJ) < uint32(eW) {
		goto bF
	}
bG:
	dN = 8
	dO = bz + 1
	if dO != dG {
		bz = dO
		bA = bA + dN
		bB = bB - dN
		goto bE
	}
	goto J
bF:
	bC = bA
	bD = bB
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = bC + by
	fD = *(*int64)(unsafe.Add(a, uint32(bE-8)))
	*(*int64)(unsafe.Add(a, uint32(bE))) = fD
	if bD == by {
		dM = K
		goto bI
	}
	dK = 8
	dL = bC - dK
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bE-13))))
	if uint32(dJ) < uint32(eX) {
		bC = dL
		bD = bD + dK
		goto bH
	}
	dM = dL + by
bI:
	*(*int64)(unsafe.Add(a, uint32(dM))) = bK
	goto bG
L:
	dT = as
	goto M
N:
	dV = at
	goto O
P:
	dW = -8
	goto Q
R:
	dY = -8
	goto S
T:
	e4 = base.B2i32(uint32(u) < uint32(ay))
	if uint32(u) < uint32(ay) {
		goto bJ
	}
	d4 = ax
bK:
	fG = *(*int64)(unsafe.Add(a, uint32(d4)))
	*(*int64)(unsafe.Add(a, uint32(d2))) = fG
	d5 = 3
	d6 = ax + base.B2i32(uint32(ay) <= uint32(u))<<(uint(d5)%32)
	d7 = u + e4<<(uint(d5)%32)
	goto U
bJ:
	d4 = u
	goto bK
}
func Fn454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aq, bo, h, l, ar, as, at, au, av, n, aw, q, r, c, bp, o int32
	var i, d, D, ax, bq, ay, E, F, G, az, aA, aB, aC, H, I, aD int32
	var aE, aF, aG, e, s, aH, J, aI, K, L, N, aJ, aK, O, aL, aM int32
	var aN, P, Q, t, R, aO, aP, aQ, j, aR, aS, aT, S, aU, aV, u int32
	var aW, T, U, aX, p, V, v, br, W, X, f, g, w, aY, k, aZ int32
	var a0, a1, bs, Y, a2, Z, aa, a3, x, y, z, ab, bt, a4, ac, bu int32
	var ad, bv, a5, ae, A, a6, af, a7, a8, a9, ag, ah, bw, ba, ai, bx int32
	var aj, by, bb, bc, ak, al, B, am, an, bd, be, ao, bf, bg, bh, C int32
	var ap, bi, bj int32
	var bk, bl, bm, bn, bz, bA, bB, bC, bD, bE, bF, bG int64
	_ = bp
	aq = 0
	bo = m.G0
	h = bo - 336
	m.G0 = h
	bk = 4611686018427387904
	bl = base.I64_extend_i32_u(l1)
	bm = base.I64_div_u_s(bk, bl)
	if 4097 <= uint32(l1) {
		goto j
	}
	at = 64
	au = l1 - int32(uint32(l1)>>1)
	if uint32(at) <= uint32(au) {
		goto k
	}
	av = au
l:
	n = av
m:
	bn = bm + base.I64_extend_i32_u(base.B2i32(bm*bl != bk))
	aw = l0 + 16
	q = 1
	r = aq
	c = aq
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = base.B2i32(uint32(c) < uint32(l1))
	if uint32(c) < uint32(l1) {
		goto o
	}
	T = 1
	U = 0
p:
	if uint32(r) < 2 {
		bg = q
		bh = r
		goto c
	}
	aX = c << 3
	p = q
	V = r
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = V - 1
	br = int32(*(*uint8)(unsafe.Add(b, uint32(v+(h+270)))))
	if uint32(br) < uint32(U) {
		bg = p
		bh = V
		goto c
	}
	W = *(*int32)(unsafe.Add(b, uint32(h+4+v<<2)))
	X = 1
	f = int32(uint32(W) >> (uint(X) % 32))
	g = int32(uint32(p) >> (uint(X) % 32))
	w = f + g
	aY = 0
	if base.B2i32(uint32(w) <= uint32(l3))&base.B2i32((p|W)&X == aY) == aY {
		goto r
	}
	ao = w << 1
s:
	bf = 1
	if uint32(bf) < uint32(v) {
		p = ao
		V = v
		goto q
	}
	C = bf
	ap = ao
t:
	*(*uint8)(unsafe.Add(b, uint32(h+270+C))) = uint8(U)
	*(*int32)(unsafe.Add(b, uint32(h+4+C<<2))) = ap
	if uint32(c) < uint32(l1) {
		goto u
	}
	if ap&1 == 0 {
		goto v
	}
w:
	m.G0 = h + 336
	m.StepsLeft = a
	return
j:
	l = 1
	ar = base.I32_clz(l1|l) ^ 31
	as = int32(uint32(ar)>>(uint(l)%32)) + ar&l
	n = int32(uint32(int32(int64(l<<(uint(as)%32))+int64(int32(uint32(l1)>>(uint(as)%32))))) >> (uint(l) % 32))
	goto m
k:
	av = at
	goto l
o:
	o = c << 3
	i = l0 + o
	d = l1 - c
	if uint32(d) < uint32(n) {
		goto d
	}
	if uint32(d) < 2 {
		goto x
	}
	D = *(*int32)(unsafe.Add(b, uint32(i)+8))
	ax = 24
	bq = *(*int32)(unsafe.Add(b, uint32(i)))
	ay = base.B2i32(uint32(int32(uint32(D)>>(uint(ax)%32))) < uint32(int32(uint32(bq)>>(uint(ax)%32))))
	if ay == 0 {
		goto y
	}
	if d == 2 {
		goto z
	}
	H = 2
	I = o + aw
	aD = D
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = 24
	aF = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(int32(uint32(aD)>>(uint(aE)%32))) <= uint32(int32(uint32(aF)>>(uint(aE)%32))) {
		e = H
		goto e
	}
	aG = H + 1
	if d != aG {
		H = aG
		I = I + 8
		aD = aF
		goto A
	}
B:
	e = d
e:
	if uint32(e) < uint32(n) {
		goto d
	}
	if ay == 0 {
		j = e
		goto a
	}
	s = int32(uint32(e) >> 1)
	if s == 0 {
		j = e
		goto a
	}
	aH = e << 3
	J = i + aH
	aI = 0
	if s == 1 {
		Q = e
		t = aI
		R = J
		goto f
	}
	K = aI
	L = l0
	N = l0 + aH
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = 8
	aK = o + N - aJ
	bz = *(*int64)(unsafe.Add(b, uint32(aK)))
	O = L + o
	bA = *(*int64)(unsafe.Add(b, uint32(O)))
	*(*int64)(unsafe.Add(b, uint32(aK))) = bA
	*(*int64)(unsafe.Add(b, uint32(O))) = bz
	aL = O + aJ
	bB = *(*int64)(unsafe.Add(b, uint32(aL)))
	aM = J + (K^536870910)<<3
	bC = *(*int64)(unsafe.Add(b, uint32(aM)))
	*(*int64)(unsafe.Add(b, uint32(aL))) = bC
	*(*int64)(unsafe.Add(b, uint32(aM))) = bB
	aN = 16
	P = K + 2
	if s&2147483646 != P {
		K = P
		L = L + aN
		N = N - aN
		goto C
	}
	if s&1 == 0 {
		j = e
		goto a
	}
	Q = e
	t = P
	R = J
f:
	aO = 3
	aP = i + t<<(uint(aO)%32)
	bD = *(*int64)(unsafe.Add(b, uint32(aP)))
	aQ = R + (t^-1)<<(uint(aO)%32)
	bE = *(*int64)(unsafe.Add(b, uint32(aQ)))
	*(*int64)(unsafe.Add(b, uint32(aP))) = bE
	*(*int64)(unsafe.Add(b, uint32(aQ))) = bD
	j = Q
a:
	aR = 1
	u = j<<(uint(aR)%32) | aR
g:
	aW = 1
	T = u
	U = base.I32_wrap_i64(base.I64_clz(bn*base.I64_extend_i32_u(c<<1+int32(uint32(u)>>(uint(aW)%32))) ^ (base.I64_extend_i32_u(c-int32(uint32(q)>>(uint(aW)%32)))+base.I64_extend_i32_u(c))*bn))
	goto p
d:
	if uint32(d) < uint32(n) {
		goto D
	}
	aS = n
E:
	if l4 == 0 {
		u = aS << 1
		goto g
	}
	aT = 32
	if uint32(aT) <= uint32(d) {
		goto F
	}
	S = d
G:
	aU = 0
	m.StepsLeft = a - 1
	Fn459(m, i, S, l2, l3, aU, aU)
	b = m.M
	a = m.StepsLeft
	aV = 1
	u = S<<(uint(aV)%32) | aV
	goto g
x:
	j = d
	goto a
z:
	Q = 2
	t = 0
	R = i + 16
	goto f
y:
	E = 2
	if d == E {
		j = E
		goto a
	}
	F = E
	G = o + aw
	az = D
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = 24
	aB = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(int32(uint32(aB)>>(uint(aA)%32))) < uint32(int32(uint32(az)>>(uint(aA)%32))) {
		e = F
		goto e
	}
	aC = F + 1
	if d != aC {
		F = aC
		G = G + 8
		az = aB
		goto H
	}
	goto B
D:
	aS = d
	goto E
F:
	S = aT
	goto G
c:
	C = bh
	ap = bg
	goto t
h:
	if p&1 == 0 {
		goto I
	}
J:
	a1 = 0
	if base.B2i32(g == a1)|base.B2i32(f == a1) != 0 {
		goto b
	}
	bs = base.B2i32(uint32(g) < uint32(f))
	if uint32(g) < uint32(f) {
		goto K
	}
	Y = f
L:
	if uint32(l3) < uint32(Y) {
		goto b
	}
	a2 = 3
	Z = k + f<<(uint(a2)%32)
	aa = Y << (uint(a2) % 32)
	if aa != 0 {
		goto M
	}
N:
	x = l2 + aa
	if bs == 0 {
		goto O
	}
	af = l0 - 8 + aX
	a7 = x
	a8 = Z
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = 8
	ag = a8 - a9
	ah = a7 - a9
	bw = *(*int32)(unsafe.Add(b, uint32(ah)))
	ba = 24
	ai = int32(uint32(bw) >> (uint(ba) % 32))
	bx = *(*int32)(unsafe.Add(b, uint32(ag)))
	aj = int32(uint32(bx) >> (uint(ba) % 32))
	by = base.B2i32(uint32(ai) < uint32(aj))
	if uint32(ai) < uint32(aj) {
		goto Q
	}
	bb = ah
R:
	bG = *(*int64)(unsafe.Add(b, uint32(bb)))
	*(*int64)(unsafe.Add(b, uint32(af))) = bG
	bc = 3
	ak = ah + by<<(uint(bc)%32)
	al = ag + base.B2i32(uint32(aj) <= uint32(ai))<<(uint(bc)%32)
	if al == k {
		goto S
	}
	if l2 != ak {
		af = af - 8
		a7 = ak
		a8 = al
		goto P
	}
S:
	B = l2
	am = ak
	an = al
i:
	bd = am - B
	if bd == 0 {
		goto b
	}
	base.MemoryCopy(m, an, B, bd)
b:
	be = 1
	ao = w<<(uint(be)%32) | be
	goto s
T:
	aZ = 1
	m.StepsLeft = a - 1
	Fn459(m, k, f, l2, l3, base.I32_clz(f|aZ)<<(uint(aZ)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto h
r:
	k = l0 + (c-w)<<3
	if W&1 == 0 {
		goto T
	}
	goto h
I:
	a0 = 1
	m.StepsLeft = a - 1
	Fn459(m, k+f<<3, g, l2, l3, base.I32_clz(g|a0)<<(uint(a0)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto J
K:
	Y = g
	goto L
M:
	if uint32(g) < uint32(f) {
		goto U
	}
	a3 = k
V:
	base.MemoryCopy(m, l2, a3, aa)
	goto N
U:
	a3 = Z
	goto V
O:
	y = l2
	z = Z
	ab = k
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = *(*int32)(unsafe.Add(b, uint32(z)))
	a4 = 24
	ac = int32(uint32(bt) >> (uint(a4) % 32))
	bu = *(*int32)(unsafe.Add(b, uint32(y)))
	ad = int32(uint32(bu) >> (uint(a4) % 32))
	bv = base.B2i32(uint32(ac) < uint32(ad))
	if uint32(ac) < uint32(ad) {
		goto X
	}
	a5 = y
Y:
	bF = *(*int64)(unsafe.Add(b, uint32(a5)))
	*(*int64)(unsafe.Add(b, uint32(ab))) = bF
	ae = ab + 8
	A = y + base.B2i32(uint32(ad) <= uint32(ac))<<3
	if A == x {
		B = A
		am = x
		an = ae
		goto i
	}
	a6 = z + bv<<3
	if a6 != l0+aX {
		y = A
		z = a6
		ab = ae
		goto W
	}
	B = A
	am = x
	an = ae
	goto i
X:
	a5 = z
	goto Y
Q:
	bb = ag
	goto R
u:
	bi = 1
	q = T
	r = C + bi
	c = int32(uint32(T)>>(uint(bi)%32)) + c
	goto n
v:
	bj = 1
	m.StepsLeft = a - 1
	Fn459(m, l0, l1, l2, l3, base.I32_clz(l1|bj)<<(uint(bj)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto w
}
func Fn455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aq, bo, h, l, ar, as, at, au, av, n, aw, q, r, c, bp, o int32
	var i, d, D, ax, bq, ay, E, F, G, az, aA, aB, aC, H, I, aD int32
	var aE, aF, aG, e, s, aH, J, aI, K, L, N, aJ, aK, O, aL, aM int32
	var aN, P, Q, t, R, aO, aP, aQ, j, aR, aS, aT, S, aU, aV, u int32
	var aW, T, U, aX, p, V, v, br, W, X, f, g, w, aY, k, aZ int32
	var a0, a1, bs, Y, a2, Z, aa, a3, x, y, z, ab, bt, a4, ac, bu int32
	var ad, bv, a5, ae, A, a6, af, a7, a8, a9, ag, ah, bw, ba, ai, bx int32
	var aj, by, bb, bc, ak, al, B, am, an, bd, be, ao, bf, bg, bh, C int32
	var ap, bi, bj int32
	var bk, bl, bm, bn, bz, bA, bB, bC, bD, bE, bF, bG int64
	_ = bp
	aq = 0
	bo = m.G0
	h = bo - 336
	m.G0 = h
	bk = 4611686018427387904
	bl = base.I64_extend_i32_u(l1)
	bm = base.I64_div_u_s(bk, bl)
	if 4097 <= uint32(l1) {
		goto j
	}
	at = 64
	au = l1 - int32(uint32(l1)>>1)
	if uint32(at) <= uint32(au) {
		goto k
	}
	av = au
l:
	n = av
m:
	bn = bm + base.I64_extend_i32_u(base.B2i32(bm*bl != bk))
	aw = l0 + 16
	q = 1
	r = aq
	c = aq
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = base.B2i32(uint32(c) < uint32(l1))
	if uint32(c) < uint32(l1) {
		goto o
	}
	T = 1
	U = 0
p:
	if uint32(r) < 2 {
		bg = q
		bh = r
		goto c
	}
	aX = c << 3
	p = q
	V = r
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = V - 1
	br = int32(*(*uint8)(unsafe.Add(b, uint32(v+(h+270)))))
	if uint32(br) < uint32(U) {
		bg = p
		bh = V
		goto c
	}
	W = *(*int32)(unsafe.Add(b, uint32(h+4+v<<2)))
	X = 1
	f = int32(uint32(W) >> (uint(X) % 32))
	g = int32(uint32(p) >> (uint(X) % 32))
	w = f + g
	aY = 0
	if base.B2i32(uint32(w) <= uint32(l3))&base.B2i32((p|W)&X == aY) == aY {
		goto r
	}
	ao = w << 1
s:
	bf = 1
	if uint32(bf) < uint32(v) {
		p = ao
		V = v
		goto q
	}
	C = bf
	ap = ao
t:
	*(*uint8)(unsafe.Add(b, uint32(h+270+C))) = uint8(U)
	*(*int32)(unsafe.Add(b, uint32(h+4+C<<2))) = ap
	if uint32(c) < uint32(l1) {
		goto u
	}
	if ap&1 == 0 {
		goto v
	}
w:
	m.G0 = h + 336
	m.StepsLeft = a
	return
j:
	l = 1
	ar = base.I32_clz(l1|l) ^ 31
	as = int32(uint32(ar)>>(uint(l)%32)) + ar&l
	n = int32(uint32(int32(int64(l<<(uint(as)%32))+int64(int32(uint32(l1)>>(uint(as)%32))))) >> (uint(l) % 32))
	goto m
k:
	av = at
	goto l
o:
	o = c << 3
	i = l0 + o
	d = l1 - c
	if uint32(d) < uint32(n) {
		goto d
	}
	if uint32(d) < 2 {
		goto x
	}
	D = *(*int32)(unsafe.Add(b, uint32(i)+8))
	ax = 24
	bq = *(*int32)(unsafe.Add(b, uint32(i)))
	ay = base.B2i32(uint32(int32(uint32(D)>>(uint(ax)%32))) < uint32(int32(uint32(bq)>>(uint(ax)%32))))
	if ay == 0 {
		goto y
	}
	if d == 2 {
		goto z
	}
	H = 2
	I = o + aw
	aD = D
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = 24
	aF = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(int32(uint32(aD)>>(uint(aE)%32))) <= uint32(int32(uint32(aF)>>(uint(aE)%32))) {
		e = H
		goto e
	}
	aG = H + 1
	if d != aG {
		H = aG
		I = I + 8
		aD = aF
		goto A
	}
B:
	e = d
e:
	if uint32(e) < uint32(n) {
		goto d
	}
	if ay == 0 {
		j = e
		goto a
	}
	s = int32(uint32(e) >> 1)
	if s == 0 {
		j = e
		goto a
	}
	aH = e << 3
	J = i + aH
	aI = 0
	if s == 1 {
		Q = e
		t = aI
		R = J
		goto f
	}
	K = aI
	L = l0
	N = l0 + aH
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = 8
	aK = o + N - aJ
	bz = *(*int64)(unsafe.Add(b, uint32(aK)))
	O = L + o
	bA = *(*int64)(unsafe.Add(b, uint32(O)))
	*(*int64)(unsafe.Add(b, uint32(aK))) = bA
	*(*int64)(unsafe.Add(b, uint32(O))) = bz
	aL = O + aJ
	bB = *(*int64)(unsafe.Add(b, uint32(aL)))
	aM = J + (K^536870910)<<3
	bC = *(*int64)(unsafe.Add(b, uint32(aM)))
	*(*int64)(unsafe.Add(b, uint32(aL))) = bC
	*(*int64)(unsafe.Add(b, uint32(aM))) = bB
	aN = 16
	P = K + 2
	if s&2147483646 != P {
		K = P
		L = L + aN
		N = N - aN
		goto C
	}
	if s&1 == 0 {
		j = e
		goto a
	}
	Q = e
	t = P
	R = J
f:
	aO = 3
	aP = i + t<<(uint(aO)%32)
	bD = *(*int64)(unsafe.Add(b, uint32(aP)))
	aQ = R + (t^-1)<<(uint(aO)%32)
	bE = *(*int64)(unsafe.Add(b, uint32(aQ)))
	*(*int64)(unsafe.Add(b, uint32(aP))) = bE
	*(*int64)(unsafe.Add(b, uint32(aQ))) = bD
	j = Q
a:
	aR = 1
	u = j<<(uint(aR)%32) | aR
g:
	aW = 1
	T = u
	U = base.I32_wrap_i64(base.I64_clz(bn*base.I64_extend_i32_u(c<<1+int32(uint32(u)>>(uint(aW)%32))) ^ (base.I64_extend_i32_u(c-int32(uint32(q)>>(uint(aW)%32)))+base.I64_extend_i32_u(c))*bn))
	goto p
d:
	if uint32(d) < uint32(n) {
		goto D
	}
	aS = n
E:
	if l4 == 0 {
		u = aS << 1
		goto g
	}
	aT = 32
	if uint32(aT) <= uint32(d) {
		goto F
	}
	S = d
G:
	aU = 0
	m.StepsLeft = a - 1
	Fn458(m, i, S, l2, l3, aU, aU)
	b = m.M
	a = m.StepsLeft
	aV = 1
	u = S<<(uint(aV)%32) | aV
	goto g
x:
	j = d
	goto a
z:
	Q = 2
	t = 0
	R = i + 16
	goto f
y:
	E = 2
	if d == E {
		j = E
		goto a
	}
	F = E
	G = o + aw
	az = D
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = 24
	aB = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(int32(uint32(aB)>>(uint(aA)%32))) < uint32(int32(uint32(az)>>(uint(aA)%32))) {
		e = F
		goto e
	}
	aC = F + 1
	if d != aC {
		F = aC
		G = G + 8
		az = aB
		goto H
	}
	goto B
D:
	aS = d
	goto E
F:
	S = aT
	goto G
c:
	C = bh
	ap = bg
	goto t
h:
	if p&1 == 0 {
		goto I
	}
J:
	a1 = 0
	if base.B2i32(g == a1)|base.B2i32(f == a1) != 0 {
		goto b
	}
	bs = base.B2i32(uint32(g) < uint32(f))
	if uint32(g) < uint32(f) {
		goto K
	}
	Y = f
L:
	if uint32(l3) < uint32(Y) {
		goto b
	}
	a2 = 3
	Z = k + f<<(uint(a2)%32)
	aa = Y << (uint(a2) % 32)
	if aa != 0 {
		goto M
	}
N:
	x = l2 + aa
	if bs == 0 {
		goto O
	}
	af = l0 - 8 + aX
	a7 = x
	a8 = Z
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = 8
	ag = a8 - a9
	ah = a7 - a9
	bw = *(*int32)(unsafe.Add(b, uint32(ah)))
	ba = 24
	ai = int32(uint32(bw) >> (uint(ba) % 32))
	bx = *(*int32)(unsafe.Add(b, uint32(ag)))
	aj = int32(uint32(bx) >> (uint(ba) % 32))
	by = base.B2i32(uint32(ai) < uint32(aj))
	if uint32(ai) < uint32(aj) {
		goto Q
	}
	bb = ah
R:
	bG = *(*int64)(unsafe.Add(b, uint32(bb)))
	*(*int64)(unsafe.Add(b, uint32(af))) = bG
	bc = 3
	ak = ah + by<<(uint(bc)%32)
	al = ag + base.B2i32(uint32(aj) <= uint32(ai))<<(uint(bc)%32)
	if al == k {
		goto S
	}
	if l2 != ak {
		af = af - 8
		a7 = ak
		a8 = al
		goto P
	}
S:
	B = l2
	am = ak
	an = al
i:
	bd = am - B
	if bd == 0 {
		goto b
	}
	base.MemoryCopy(m, an, B, bd)
b:
	be = 1
	ao = w<<(uint(be)%32) | be
	goto s
T:
	aZ = 1
	m.StepsLeft = a - 1
	Fn458(m, k, f, l2, l3, base.I32_clz(f|aZ)<<(uint(aZ)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto h
r:
	k = l0 + (c-w)<<3
	if W&1 == 0 {
		goto T
	}
	goto h
I:
	a0 = 1
	m.StepsLeft = a - 1
	Fn458(m, k+f<<3, g, l2, l3, base.I32_clz(g|a0)<<(uint(a0)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto J
K:
	Y = g
	goto L
M:
	if uint32(g) < uint32(f) {
		goto U
	}
	a3 = k
V:
	base.MemoryCopy(m, l2, a3, aa)
	goto N
U:
	a3 = Z
	goto V
O:
	y = l2
	z = Z
	ab = k
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = *(*int32)(unsafe.Add(b, uint32(z)))
	a4 = 24
	ac = int32(uint32(bt) >> (uint(a4) % 32))
	bu = *(*int32)(unsafe.Add(b, uint32(y)))
	ad = int32(uint32(bu) >> (uint(a4) % 32))
	bv = base.B2i32(uint32(ac) < uint32(ad))
	if uint32(ac) < uint32(ad) {
		goto X
	}
	a5 = y
Y:
	bF = *(*int64)(unsafe.Add(b, uint32(a5)))
	*(*int64)(unsafe.Add(b, uint32(ab))) = bF
	ae = ab + 8
	A = y + base.B2i32(uint32(ad) <= uint32(ac))<<3
	if A == x {
		B = A
		am = x
		an = ae
		goto i
	}
	a6 = z + bv<<3
	if a6 != l0+aX {
		y = A
		z = a6
		ab = ae
		goto W
	}
	B = A
	am = x
	an = ae
	goto i
X:
	a5 = z
	goto Y
Q:
	bb = ag
	goto R
u:
	bi = 1
	q = T
	r = C + bi
	c = int32(uint32(T)>>(uint(bi)%32)) + c
	goto n
v:
	bj = 1
	m.StepsLeft = a - 1
	Fn458(m, l0, l1, l2, l3, base.I32_clz(l1|bj)<<(uint(bj)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto w
}
func Fn456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aq, bo, h, l, ar, as, at, au, av, n, aw, q, r, c, bp, o int32
	var i, d, D, ax, bq, ay, E, F, G, az, aA, aB, aC, H, I, aD int32
	var aE, aF, aG, e, s, aH, J, aI, K, L, N, aJ, aK, O, aL, aM int32
	var aN, P, Q, t, R, aO, aP, aQ, j, aR, aS, aT, S, aU, aV, u int32
	var aW, T, U, aX, p, V, v, br, W, X, f, g, w, aY, k, aZ int32
	var a0, a1, bs, Y, a2, Z, aa, a3, x, y, z, ab, bt, a4, ac, bu int32
	var ad, bv, a5, ae, A, a6, af, a7, a8, a9, ag, ah, bw, ba, ai, bx int32
	var aj, by, bb, bc, ak, al, B, am, an, bd, be, ao, bf, bg, bh, C int32
	var ap, bi, bj int32
	var bk, bl, bm, bn, bz, bA, bB, bC, bD, bE, bF, bG int64
	_ = bp
	aq = 0
	bo = m.G0
	h = bo - 336
	m.G0 = h
	bk = 4611686018427387904
	bl = base.I64_extend_i32_u(l1)
	bm = base.I64_div_u_s(bk, bl)
	if 4097 <= uint32(l1) {
		goto j
	}
	at = 64
	au = l1 - int32(uint32(l1)>>1)
	if uint32(at) <= uint32(au) {
		goto k
	}
	av = au
l:
	n = av
m:
	bn = bm + base.I64_extend_i32_u(base.B2i32(bm*bl != bk))
	aw = l0 + 16
	q = 1
	r = aq
	c = aq
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = base.B2i32(uint32(c) < uint32(l1))
	if uint32(c) < uint32(l1) {
		goto o
	}
	T = 1
	U = 0
p:
	if uint32(r) < 2 {
		bg = q
		bh = r
		goto c
	}
	aX = c << 3
	p = q
	V = r
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = V - 1
	br = int32(*(*uint8)(unsafe.Add(b, uint32(v+(h+270)))))
	if uint32(br) < uint32(U) {
		bg = p
		bh = V
		goto c
	}
	W = *(*int32)(unsafe.Add(b, uint32(h+4+v<<2)))
	X = 1
	f = int32(uint32(W) >> (uint(X) % 32))
	g = int32(uint32(p) >> (uint(X) % 32))
	w = f + g
	aY = 0
	if base.B2i32(uint32(w) <= uint32(l3))&base.B2i32((p|W)&X == aY) == aY {
		goto r
	}
	ao = w << 1
s:
	bf = 1
	if uint32(bf) < uint32(v) {
		p = ao
		V = v
		goto q
	}
	C = bf
	ap = ao
t:
	*(*uint8)(unsafe.Add(b, uint32(h+270+C))) = uint8(U)
	*(*int32)(unsafe.Add(b, uint32(h+4+C<<2))) = ap
	if uint32(c) < uint32(l1) {
		goto u
	}
	if ap&1 == 0 {
		goto v
	}
w:
	m.G0 = h + 336
	m.StepsLeft = a
	return
j:
	l = 1
	ar = base.I32_clz(l1|l) ^ 31
	as = int32(uint32(ar)>>(uint(l)%32)) + ar&l
	n = int32(uint32(int32(int64(l<<(uint(as)%32))+int64(int32(uint32(l1)>>(uint(as)%32))))) >> (uint(l) % 32))
	goto m
k:
	av = at
	goto l
o:
	o = c << 3
	i = l0 + o
	d = l1 - c
	if uint32(d) < uint32(n) {
		goto d
	}
	if uint32(d) < 2 {
		goto x
	}
	D = *(*int32)(unsafe.Add(b, uint32(i)+8))
	ax = 24
	bq = *(*int32)(unsafe.Add(b, uint32(i)))
	ay = base.B2i32(uint32(int32(uint32(D)>>(uint(ax)%32))) < uint32(int32(uint32(bq)>>(uint(ax)%32))))
	if ay == 0 {
		goto y
	}
	if d == 2 {
		goto z
	}
	H = 2
	I = o + aw
	aD = D
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = 24
	aF = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(int32(uint32(aD)>>(uint(aE)%32))) <= uint32(int32(uint32(aF)>>(uint(aE)%32))) {
		e = H
		goto e
	}
	aG = H + 1
	if d != aG {
		H = aG
		I = I + 8
		aD = aF
		goto A
	}
B:
	e = d
e:
	if uint32(e) < uint32(n) {
		goto d
	}
	if ay == 0 {
		j = e
		goto a
	}
	s = int32(uint32(e) >> 1)
	if s == 0 {
		j = e
		goto a
	}
	aH = e << 3
	J = i + aH
	aI = 0
	if s == 1 {
		Q = e
		t = aI
		R = J
		goto f
	}
	K = aI
	L = l0
	N = l0 + aH
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = 8
	aK = o + N - aJ
	bz = *(*int64)(unsafe.Add(b, uint32(aK)))
	O = L + o
	bA = *(*int64)(unsafe.Add(b, uint32(O)))
	*(*int64)(unsafe.Add(b, uint32(aK))) = bA
	*(*int64)(unsafe.Add(b, uint32(O))) = bz
	aL = O + aJ
	bB = *(*int64)(unsafe.Add(b, uint32(aL)))
	aM = J + (K^536870910)<<3
	bC = *(*int64)(unsafe.Add(b, uint32(aM)))
	*(*int64)(unsafe.Add(b, uint32(aL))) = bC
	*(*int64)(unsafe.Add(b, uint32(aM))) = bB
	aN = 16
	P = K + 2
	if s&2147483646 != P {
		K = P
		L = L + aN
		N = N - aN
		goto C
	}
	if s&1 == 0 {
		j = e
		goto a
	}
	Q = e
	t = P
	R = J
f:
	aO = 3
	aP = i + t<<(uint(aO)%32)
	bD = *(*int64)(unsafe.Add(b, uint32(aP)))
	aQ = R + (t^-1)<<(uint(aO)%32)
	bE = *(*int64)(unsafe.Add(b, uint32(aQ)))
	*(*int64)(unsafe.Add(b, uint32(aP))) = bE
	*(*int64)(unsafe.Add(b, uint32(aQ))) = bD
	j = Q
a:
	aR = 1
	u = j<<(uint(aR)%32) | aR
g:
	aW = 1
	T = u
	U = base.I32_wrap_i64(base.I64_clz(bn*base.I64_extend_i32_u(c<<1+int32(uint32(u)>>(uint(aW)%32))) ^ (base.I64_extend_i32_u(c-int32(uint32(q)>>(uint(aW)%32)))+base.I64_extend_i32_u(c))*bn))
	goto p
d:
	if uint32(d) < uint32(n) {
		goto D
	}
	aS = n
E:
	if l4 == 0 {
		u = aS << 1
		goto g
	}
	aT = 32
	if uint32(aT) <= uint32(d) {
		goto F
	}
	S = d
G:
	aU = 0
	m.StepsLeft = a - 1
	Fn457(m, i, S, l2, l3, aU, aU)
	b = m.M
	a = m.StepsLeft
	aV = 1
	u = S<<(uint(aV)%32) | aV
	goto g
x:
	j = d
	goto a
z:
	Q = 2
	t = 0
	R = i + 16
	goto f
y:
	E = 2
	if d == E {
		j = E
		goto a
	}
	F = E
	G = o + aw
	az = D
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = 24
	aB = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(int32(uint32(aB)>>(uint(aA)%32))) < uint32(int32(uint32(az)>>(uint(aA)%32))) {
		e = F
		goto e
	}
	aC = F + 1
	if d != aC {
		F = aC
		G = G + 8
		az = aB
		goto H
	}
	goto B
D:
	aS = d
	goto E
F:
	S = aT
	goto G
c:
	C = bh
	ap = bg
	goto t
h:
	if p&1 == 0 {
		goto I
	}
J:
	a1 = 0
	if base.B2i32(g == a1)|base.B2i32(f == a1) != 0 {
		goto b
	}
	bs = base.B2i32(uint32(g) < uint32(f))
	if uint32(g) < uint32(f) {
		goto K
	}
	Y = f
L:
	if uint32(l3) < uint32(Y) {
		goto b
	}
	a2 = 3
	Z = k + f<<(uint(a2)%32)
	aa = Y << (uint(a2) % 32)
	if aa != 0 {
		goto M
	}
N:
	x = l2 + aa
	if bs == 0 {
		goto O
	}
	af = l0 - 8 + aX
	a7 = x
	a8 = Z
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = 8
	ag = a8 - a9
	ah = a7 - a9
	bw = *(*int32)(unsafe.Add(b, uint32(ah)))
	ba = 24
	ai = int32(uint32(bw) >> (uint(ba) % 32))
	bx = *(*int32)(unsafe.Add(b, uint32(ag)))
	aj = int32(uint32(bx) >> (uint(ba) % 32))
	by = base.B2i32(uint32(ai) < uint32(aj))
	if uint32(ai) < uint32(aj) {
		goto Q
	}
	bb = ah
R:
	bG = *(*int64)(unsafe.Add(b, uint32(bb)))
	*(*int64)(unsafe.Add(b, uint32(af))) = bG
	bc = 3
	ak = ah + by<<(uint(bc)%32)
	al = ag + base.B2i32(uint32(aj) <= uint32(ai))<<(uint(bc)%32)
	if al == k {
		goto S
	}
	if l2 != ak {
		af = af - 8
		a7 = ak
		a8 = al
		goto P
	}
S:
	B = l2
	am = ak
	an = al
i:
	bd = am - B
	if bd == 0 {
		goto b
	}
	base.MemoryCopy(m, an, B, bd)
b:
	be = 1
	ao = w<<(uint(be)%32) | be
	goto s
T:
	aZ = 1
	m.StepsLeft = a - 1
	Fn457(m, k, f, l2, l3, base.I32_clz(f|aZ)<<(uint(aZ)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto h
r:
	k = l0 + (c-w)<<3
	if W&1 == 0 {
		goto T
	}
	goto h
I:
	a0 = 1
	m.StepsLeft = a - 1
	Fn457(m, k+f<<3, g, l2, l3, base.I32_clz(g|a0)<<(uint(a0)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto J
K:
	Y = g
	goto L
M:
	if uint32(g) < uint32(f) {
		goto U
	}
	a3 = k
V:
	base.MemoryCopy(m, l2, a3, aa)
	goto N
U:
	a3 = Z
	goto V
O:
	y = l2
	z = Z
	ab = k
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = *(*int32)(unsafe.Add(b, uint32(z)))
	a4 = 24
	ac = int32(uint32(bt) >> (uint(a4) % 32))
	bu = *(*int32)(unsafe.Add(b, uint32(y)))
	ad = int32(uint32(bu) >> (uint(a4) % 32))
	bv = base.B2i32(uint32(ac) < uint32(ad))
	if uint32(ac) < uint32(ad) {
		goto X
	}
	a5 = y
Y:
	bF = *(*int64)(unsafe.Add(b, uint32(a5)))
	*(*int64)(unsafe.Add(b, uint32(ab))) = bF
	ae = ab + 8
	A = y + base.B2i32(uint32(ad) <= uint32(ac))<<3
	if A == x {
		B = A
		am = x
		an = ae
		goto i
	}
	a6 = z + bv<<3
	if a6 != l0+aX {
		y = A
		z = a6
		ab = ae
		goto W
	}
	B = A
	am = x
	an = ae
	goto i
X:
	a5 = z
	goto Y
Q:
	bb = ag
	goto R
u:
	bi = 1
	q = T
	r = C + bi
	c = int32(uint32(T)>>(uint(bi)%32)) + c
	goto n
v:
	bj = 1
	m.StepsLeft = a - 1
	Fn457(m, l0, l1, l2, l3, base.I32_clz(l1|bj)<<(uint(bj)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto w
}
func Fn457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eb, A, L, d, c, N, az, O, v, w, B, aA, aB, ec, ed, ee int32
	var aC, aD, aE, ef, aF, bL, eg, bM, bN, eh, bO, bP, bQ, ei, aG, bR int32
	var ej, bS, bT, ek, bU, bV, bW, l, aH, el, bX, bY, em, aI, P, Q int32
	var aJ, C, aK, bZ, b0, b1, n, i, D, aL, b2, en, b3, b4, b5, eo int32
	var b6, b7, b8, ep, b9, ca, aM, cb, eq, cc, cd, aN, R, aO, aP, ce int32
	var cf, S, cg, aQ, aR, ch, er, ci, cj, aS, aT, ck, g, cl, cm, E int32
	var aU, cn, co, x, F, aV, aW, cp, aX, cq, cr, aY, aZ, cs, ct, cu int32
	var a0, T, U, a1, G, a2, cv, cw, cx, o, j, H, a3, cy, es, cz int32
	var cA, cB, et, cC, cD, cE, eu, cF, cG, a4, cH, ev, cI, cJ, a5, V int32
	var a6, a7, cK, cL, W, cM, a8, a9, cN, ew, cO, cP, ba, bb, cQ, h int32
	var cR, X, I, cS, bc, cT, bd, y, J, be, cU, bf, cV, cW, bg, bh int32
	var cX, cY, cZ, bi, ex, e, ey, p, c0, ez, c1, Y, c2, eA, t, z int32
	var c3, c4, eB, eC, c5, eD, eE, eF, c6, eG, eH, f, k, q, c7, bj int32
	var bk, eI, c8, Z, eJ, c9, da, eK, db, bl, aa, ab, eL, dc, ac, dd int32
	var bm, ad, ae, eM, de, df, af, dg, ag, bn, bo, eN, dh, di, dj, ah int32
	var r, bp, bq, eO, dk, ai, eP, dl, dm, eQ, dn, br, aj, ak, eR, do int32
	var dp, bs, al, dq, am, an, eS, ao, dr, ap, bt, bu, eT, ds, dt, du int32
	var dv, dw, dx, s, bv, bw, dy, dz, dA, eU, aq, bx, dB, dC, eV, dD int32
	var dE, dF, K, dG, by, bz, bA, bB, dH, dI, dJ, eW, bC, bD, bE, dK int32
	var dL, eX, dM, dN, dO, dP, dQ, dR, ar, as, at, au, bF, bG, eY, dS int32
	var bH, eZ, bI, e0, dT, e1, dU, av, e2, aw, e3, dV, dW, dX, dY, dZ int32
	var d0, u, ax, d1, d2, d3, ay, e4, d4, d5, d6, d7 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	var fl, fm, fn, fo, fp, fq, d8, d9, ea, fr, fs, ft, fu, fv, fw, fx int64
	var fy, fz, fA, fB, bJ, fC, bK, fD, fE, fF, fG int64
	_, _, _, _, _, _, _, _, _ = eI, eL, eM, eN, eO, eR, eS, eT, e3
	eb = m.G0
	A = eb - 16
	m.G0 = A
	if uint32(l1) < 33 {
		goto h
	}
	L = l2 - 8
	d = l0
	c = l1
	N = l4
	az = l5
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto i
	}
	O = int32(uint32(c) >> 3)
	v = d + O*56
	w = d + O<<5
	if 64 <= uint32(c) {
		goto j
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = 24
	bR = int32(uint32(ei) >> (uint(aG) % 32))
	ej = *(*int32)(unsafe.Add(a, uint32(w)))
	bS = int32(uint32(ej) >> (uint(aG) % 32))
	bT = base.B2i32(uint32(bR) < uint32(bS))
	ek = *(*int32)(unsafe.Add(a, uint32(v)))
	bU = int32(uint32(ek) >> (uint(aG) % 32))
	if bT^base.B2i32(uint32(bS) < uint32(bU)) != 0 {
		goto k
	}
	bV = w
l:
	if bT^base.B2i32(uint32(bR) < uint32(bU)) != 0 {
		goto m
	}
	bW = bV
n:
	l = bW
o:
	aH = N - 1
	el = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = el
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bX
	bY = int32(uint32(l-d) >> 3)
	if az != 0 {
		goto p
	}
q:
	if uint32(l3) < uint32(c) {
		goto c
	}
	aI = c << 3
	P = l2 + aI
	Q = d
	aJ = P
	C = bY
	aK = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = C - 3
	if uint32(bZ) <= uint32(C) {
		goto s
	}
	b0 = 0
t:
	b1 = d + b0<<3
	if uint32(Q) < uint32(b1) {
		goto u
	}
	R = Q
	aO = aJ
	aP = aK
v:
	ce = d + C<<3
	if uint32(R) < uint32(ce) {
		goto w
	}
	aT = R
	ck = aO
	g = aP
x:
	if c != C {
		goto y
	}
	E = g << 3
	if E != 0 {
		goto z
	}
A:
	aU = c - g
	if c == g {
		goto d
	}
	cn = aU & 3
	co = 0
	if uint32(g-c) <= 4294967292 {
		goto B
	}
	cq = co
C:
	cr = cq << 3
	aY = L + (aI - cr)
	aZ = d + cr + E
	cs = cn
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = ff
	ct = 8
	cu = cs - 1
	if cu != 0 {
		aY = aY - ct
		aZ = aZ + ct
		cs = cu
		goto D
	}
d:
	if g == 0 {
		goto e
	}
	if uint32(c) < uint32(g) {
		goto E
	}
	m.StepsLeft = b - 1
	Fn457(m, d+E, aU, l2, l3, aH, A+8)
	a = m.M
	b = m.StepsLeft
	if 33 <= uint32(g) {
		c = g
		N = aH
		goto b
	}
	f = d
	k = g
f:
	if uint32(k) < 2 {
		goto a
	}
	q = int32(uint32(k) >> 1)
	if uint32(k) <= 15 {
		goto F
	}
	dv = 3
	dw = l2 + k<<(uint(dv)%32)
	m.StepsLeft = b - 1
	Fn427(m, f, l2, dw)
	a = m.M
	b = m.StepsLeft
	dx = q << (uint(dv) % 32)
	m.StepsLeft = b - 1
	Fn427(m, f+dx, l2+dx, dw - -64)
	a = m.M
	b = m.StepsLeft
	s = 8
g:
	if uint32(s) < uint32(q) {
		goto G
	}
H:
	dF = q << 3
	K = l2 + dF
	dG = k - q
	if uint32(s) < uint32(dG) {
		goto I
	}
J:
	dP = 8
	dQ = k<<3 - dP
	dR = q
	ar = l2
	as = K
	at = K - dP
	au = l2 + dQ
	bF = f
	bG = dQ + f
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = *(*int32)(unsafe.Add(a, uint32(as)))
	dS = 24
	bH = int32(uint32(eY) >> (uint(dS) % 32))
	eZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	bI = int32(uint32(eZ) >> (uint(dS) % 32))
	e0 = base.B2i32(uint32(bH) < uint32(bI))
	if uint32(bH) < uint32(bI) {
		goto L
	}
	dT = ar
M:
	fE = *(*int64)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(bF))) = fE
	e1 = *(*int32)(unsafe.Add(a, uint32(au)))
	dU = 24
	av = int32(uint32(e1) >> (uint(dU) % 32))
	e2 = *(*int32)(unsafe.Add(a, uint32(at)))
	aw = int32(uint32(e2) >> (uint(dU) % 32))
	e3 = base.B2i32(uint32(av) < uint32(aw))
	if uint32(av) < uint32(aw) {
		goto N
	}
	dV = au
O:
	fF = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(bG))) = fF
	if uint32(av) < uint32(aw) {
		goto P
	}
	dW = 0
Q:
	dX = at + dW
	if uint32(aw) <= uint32(av) {
		goto R
	}
	dY = 0
S:
	dZ = au + dY
	d0 = 3
	u = ar + base.B2i32(uint32(bI) <= uint32(bH))<<(uint(d0)%32)
	ax = as + e0<<(uint(d0)%32)
	d1 = 8
	d2 = bF + d1
	d3 = dR - 1
	if d3 != 0 {
		dR = d3
		ar = u
		as = ax
		at = dX
		au = dZ
		bF = d2
		bG = bG - d1
		goto K
	}
	ay = dX + 8
	if k&1 != 0 {
		goto T
	}
	d6 = ax
	d7 = u
U:
	if base.B2i32(d7 == ay)&base.B2i32(d6 == dZ+8) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn197(m, 21521804, 153, 21521880)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = A + 16
	m.StepsLeft = b
	return
h:
	f = l0
	k = l1
	goto f
c:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ey = m.G0
	p = ey - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 25338864
	c0 = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(c0)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 25335920
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	ez = m.G0
	c1 = 16
	Y = ez - c1
	m.G0 = Y
	c2 = p + 20
	fr = *(*int64)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = c2
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = fr
	eA = m.G0
	t = eA - c1
	m.G0 = t
	z = Y + 4
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if c4&c0 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = z
	eF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+8)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+9)))
	m.StepsLeft = b - 1
	Fn535(m, t, 25335264, eF, eG, eH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bi = 25335936
	ex = m.G0
	e = ex - 32
	m.G0 = e
	if uint32(h) <= uint32(c) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	d9 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | d9
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | d9
	m.StepsLeft = b - 1
	Fn197(m, 8389200, e+16, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn456(m, d, c, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	if 8 <= uint32(O) {
		goto Y
	}
	aC = d
	aD = w
	aE = v
Z:
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	aF = 24
	bL = int32(uint32(ef) >> (uint(aF) % 32))
	eg = *(*int32)(unsafe.Add(a, uint32(aD)))
	bM = int32(uint32(eg) >> (uint(aF) % 32))
	bN = base.B2i32(uint32(bL) < uint32(bM))
	eh = *(*int32)(unsafe.Add(a, uint32(aE)))
	bO = int32(uint32(eh) >> (uint(aF) % 32))
	if bN^base.B2i32(uint32(bM) < uint32(bO)) != 0 {
		goto aa
	}
	bP = aD
ab:
	if bN^base.B2i32(uint32(bL) < uint32(bO)) != 0 {
		goto ac
	}
	bQ = bP
ad:
	l = bQ
	goto o
Y:
	B = int32(uint32(O) >> 3)
	aA = B << 5
	aB = B * 56
	m.StepsLeft = b - 1
	ec = Fn426(m, d, d+aA, d+aB, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ed = Fn426(m, w, w+aA, w+aB, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ee = Fn426(m, v, v+aA, v+aB, B)
	a = m.M
	b = m.StepsLeft
	aC = ec
	aD = ed
	aE = ee
	goto Z
aa:
	bP = aE
	goto ab
ac:
	bQ = aC
	goto ad
k:
	bV = v
	goto l
m:
	bW = d
	goto n
e:
	if uint32(l3) < uint32(c) {
		goto c
	}
	a0 = c << 3
	T = l2 + a0
	U = d
	a1 = T
	G = bY
	a2 = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = G - 3
	if uint32(cv) <= uint32(G) {
		goto af
	}
	cw = 0
ag:
	cx = d + cw<<3
	if uint32(U) < uint32(cx) {
		goto ah
	}
	V = U
	a6 = a1
	a7 = a2
ai:
	cK = d + G<<3
	if uint32(V) < uint32(cK) {
		goto aj
	}
	bb = V
	cQ = a6
	h = a7
ak:
	if c != G {
		goto al
	}
	X = h << 3
	if X != 0 {
		goto am
	}
an:
	if c == h {
		goto a
	}
	I = c - h
	cS = I & 3
	bc = d + X
	cT = 0
	if uint32(h-c) <= 4294967292 {
		goto ao
	}
	cV = cT
ap:
	cW = cV << 3
	bg = L - cW + a0
	bh = d + cW + X
	cX = cS
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = fq
	cY = 8
	cZ = cX - 1
	if cZ != 0 {
		bg = bg - cY
		bh = bh + cY
		cX = cZ
		goto aq
	}
ar:
	if uint32(h) <= uint32(c) {
		goto as
	}
	goto W
p:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(az)+3)))
	if uint32(int32(uint32(bX)>>24)) <= uint32(em) {
		goto e
	}
	goto q
s:
	b0 = bZ
	goto t
u:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	i = Q
	D = aJ
	aL = aK
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	en = base.B2i32(uint32(b2) < uint32(n))
	if uint32(b2) < uint32(n) {
		goto au
	}
	b3 = D - 8
av:
	e5 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(aL<<3+b3))) = e5
	b4 = aL + en
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(i+11))))
	eo = base.B2i32(uint32(b5) < uint32(n))
	if uint32(b5) < uint32(n) {
		goto aw
	}
	b6 = D - 16
ax:
	e6 = *(*int64)(unsafe.Add(a, uint32(i+8)))
	*(*int64)(unsafe.Add(a, uint32(b4<<3+b6))) = e6
	b7 = b4 + eo
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+19))))
	ep = base.B2i32(uint32(b8) < uint32(n))
	if uint32(b8) < uint32(n) {
		goto ay
	}
	b9 = D - 24
az:
	e7 = *(*int64)(unsafe.Add(a, uint32(i+16)))
	*(*int64)(unsafe.Add(a, uint32(b7<<3+b9))) = e7
	ca = b7 + ep
	aM = D - 32
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(i+27))))
	eq = base.B2i32(uint32(cb) < uint32(n))
	if uint32(cb) < uint32(n) {
		goto aA
	}
	cc = aM
aB:
	e8 = *(*int64)(unsafe.Add(a, uint32(i+24)))
	*(*int64)(unsafe.Add(a, uint32(ca<<3+cc))) = e8
	cd = ca + eq
	aN = i + 32
	if uint32(aN) < uint32(b1) {
		i = aN
		D = aM
		aL = cd
		goto at
	}
	R = aN
	aO = aM
	aP = cd
	goto v
au:
	b3 = l2
	goto av
aw:
	b6 = l2
	goto ax
ay:
	b9 = l2
	goto az
aA:
	cc = l2
	goto aB
w:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	S = R
	cg = aO
	aQ = aP
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = cg - 8
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(S)+3)))
	er = base.B2i32(uint32(ch) < uint32(cf))
	if uint32(ch) < uint32(cf) {
		goto aD
	}
	ci = aR
aE:
	e9 = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(aQ<<3+ci))) = e9
	cj = aQ + er
	aS = S + 8
	if uint32(aS) < uint32(ce) {
		S = aS
		cg = aR
		aQ = cj
		goto aC
	}
	aT = aS
	ck = aR
	g = cj
	goto x
aD:
	ci = l2
	goto aE
y:
	cl = 8
	cm = ck - cl
	fa = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(cm+g<<3))) = fa
	Q = aT + cl
	aJ = cm
	C = c
	aK = g
	goto r
z:
	base.MemoryCopy(m, d, l2, E)
	goto A
B:
	x = d + E
	F = co
	aV = L + aI
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(x))) = fb
	aW = 3
	fc = *(*int64)(unsafe.Add(a, uint32(P+(F^536870910)<<(uint(aW)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+8))) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(P+(F^536870909)<<(uint(aW)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+16))) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(P+(F^536870908)<<(uint(aW)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+24))) = fe
	cp = 32
	aX = F + 4
	if aU&-4 != aX {
		x = x + cp
		F = aX
		aV = aV - cp
		goto aF
	}
	if cn == 0 {
		goto d
	}
	cq = aX
	goto C
af:
	cw = cv
	goto ag
ah:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	j = U
	H = a1
	a3 = a2
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	es = base.B2i32(uint32(cy) <= uint32(o))
	if uint32(cy) <= uint32(o) {
		goto aH
	}
	cz = H - 8
aI:
	fg = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(a3<<3+cz))) = fg
	cA = es + a3
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j+11))))
	et = base.B2i32(uint32(cB) <= uint32(o))
	if uint32(cB) <= uint32(o) {
		goto aJ
	}
	cC = H - 16
aK:
	fh = *(*int64)(unsafe.Add(a, uint32(j+8)))
	*(*int64)(unsafe.Add(a, uint32(cA<<3+cC))) = fh
	cD = cA + et
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(j+19))))
	eu = base.B2i32(uint32(cE) <= uint32(o))
	if uint32(cE) <= uint32(o) {
		goto aL
	}
	cF = H - 24
aM:
	fi = *(*int64)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(cD<<3+cF))) = fi
	cG = cD + eu
	a4 = H - 32
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(j+27))))
	ev = base.B2i32(uint32(cH) <= uint32(o))
	if uint32(cH) <= uint32(o) {
		goto aN
	}
	cI = a4
aO:
	fj = *(*int64)(unsafe.Add(a, uint32(j+24)))
	*(*int64)(unsafe.Add(a, uint32(cG<<3+cI))) = fj
	cJ = cG + ev
	a5 = j + 32
	if uint32(a5) < uint32(cx) {
		j = a5
		H = a4
		a3 = cJ
		goto aG
	}
	V = a5
	a6 = a4
	a7 = cJ
	goto ai
aH:
	cz = l2
	goto aI
aJ:
	cC = l2
	goto aK
aL:
	cF = l2
	goto aM
aN:
	cI = l2
	goto aO
aj:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	W = V
	cM = a6
	a8 = a7
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = cM - 8
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(W)+3)))
	ew = base.B2i32(uint32(cN) <= uint32(cL))
	if uint32(cN) <= uint32(cL) {
		goto aQ
	}
	cO = a9
aR:
	fk = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(a8<<3+cO))) = fk
	cP = ew + a8
	ba = W + 8
	if uint32(ba) < uint32(cK) {
		W = ba
		cM = a9
		a8 = cP
		goto aP
	}
	bb = ba
	cQ = a9
	h = cP
	goto ak
aQ:
	cO = l2
	goto aR
al:
	fl = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(l2+h<<3))) = fl
	cR = 8
	U = bb + cR
	a1 = cQ - cR
	G = c
	a2 = h + 1
	goto ae
am:
	base.MemoryCopy(m, d, l2, X)
	goto an
ao:
	bd = a0 + L
	y = bc
	J = cT
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(y))) = fm
	be = 3
	fn = *(*int64)(unsafe.Add(a, uint32(T+(J^536870910)<<(uint(be)%32))))
	*(*int64)(unsafe.Add(a, uint32(y+8))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(T+(J^536870909)<<(uint(be)%32))))
	*(*int64)(unsafe.Add(a, uint32(y+16))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(T+(J^536870908)<<(uint(be)%32))))
	*(*int64)(unsafe.Add(a, uint32(y+24))) = fp
	cU = 32
	bf = J + 4
	if I&-4 != bf {
		bd = bd - cU
		y = y + cU
		J = bf
		goto aS
	}
	if cS == 0 {
		goto ar
	}
	cV = bf
	goto ap
as:
	if uint32(I) < 33 {
		f = bc
		k = I
		goto f
	}
	d = bc
	c = I
	N = aH
	az = 0
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ea = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | ea
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | ea
	m.StepsLeft = b - 1
	Fn197(m, 8389257, e+16, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if base.B2i32(uint32(h) <= uint32(c))|base.B2i32(uint32(c) < uint32(c)) != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	d8 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | d8
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | d8
	m.StepsLeft = b - 1
	Fn197(m, 8389105, e+16, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	eB = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = int32(uint32(c4) >> 1)
	*(*int32)(unsafe.Add(a, uint32(t))) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+8)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+9)))
	m.StepsLeft = b - 1
	Fn535(m, t, 25335236, eC, eD, eE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if uint32(k) <= 7 {
		goto aU
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	eI = base.B2i32(uint32(bj) < uint32(bk))
	if uint32(bj) < uint32(bk) {
		goto aV
	}
	c8 = 16
aW:
	Z = f + c8
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = 24
	da = int32(uint32(eJ) >> (uint(c9) % 32))
	eK = *(*int32)(unsafe.Add(a, uint32(f)))
	db = int32(uint32(eK) >> (uint(c9) % 32))
	bl = f + base.B2i32(uint32(da) < uint32(db))<<3
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+3)))
	eL = base.B2i32(uint32(aa) < uint32(ab))
	if uint32(aa) < uint32(ab) {
		goto aX
	}
	dc = bl
aY:
	fu = *(*int64)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fu
	ac = f + base.B2i32(uint32(db) <= uint32(da))<<3
	if uint32(bj) < uint32(bk) {
		goto aZ
	}
	dd = 24
a0:
	bm = f + dd
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+3)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	eM = base.B2i32(uint32(ad) < uint32(ae))
	if uint32(ad) < uint32(ae) {
		goto a1
	}
	de = bm
a2:
	fv = *(*int64)(unsafe.Add(a, uint32(de)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = fv
	if uint32(aa) < uint32(ab) {
		goto a3
	}
	df = Z
a4:
	if uint32(ad) < uint32(ae) {
		goto a5
	}
	af = df
a6:
	if uint32(ad) < uint32(ae) {
		goto a7
	}
	dg = ac
a8:
	if uint32(aa) < uint32(ab) {
		goto a9
	}
	ag = dg
ba:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+3)))
	eN = base.B2i32(uint32(bn) < uint32(bo))
	if uint32(bn) < uint32(bo) {
		goto bb
	}
	dh = ag
bc:
	fw = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fw
	if uint32(bn) < uint32(bo) {
		goto bd
	}
	di = af
be:
	fx = *(*int64)(unsafe.Add(a, uint32(di)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = fx
	dj = q << 3
	ah = l2 + dj
	r = dj + f
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+27)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+19)))
	eO = base.B2i32(uint32(bp) < uint32(bq))
	if uint32(bp) < uint32(bq) {
		goto bf
	}
	dk = 16
bg:
	ai = r + dk
	eP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dl = 24
	dm = int32(uint32(eP) >> (uint(dl) % 32))
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	dn = int32(uint32(eQ) >> (uint(dl) % 32))
	br = r + base.B2i32(uint32(dm) < uint32(dn))<<3
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+3)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(br)+3)))
	eR = base.B2i32(uint32(aj) < uint32(ak))
	if uint32(aj) < uint32(ak) {
		goto bh
	}
	do = br
bi:
	fy = *(*int64)(unsafe.Add(a, uint32(do)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = fy
	if uint32(bp) < uint32(bq) {
		goto bj
	}
	dp = 24
bk:
	bs = r + dp
	al = r + base.B2i32(uint32(dn) <= uint32(dm))<<3
	if uint32(aj) < uint32(ak) {
		goto bl
	}
	dq = ai
bm:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+3)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(al)+3)))
	eS = base.B2i32(uint32(am) < uint32(an))
	if uint32(am) < uint32(an) {
		goto bn
	}
	ao = dq
bo:
	if uint32(am) < uint32(an) {
		goto bp
	}
	dr = al
bq:
	if uint32(aj) < uint32(ak) {
		goto br
	}
	ap = dr
bs:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+3)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+3)))
	eT = base.B2i32(uint32(bt) < uint32(bu))
	if uint32(bt) < uint32(bu) {
		goto bt
	}
	ds = ap
bu:
	fz = *(*int64)(unsafe.Add(a, uint32(ds)))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = fz
	if uint32(bt) < uint32(bu) {
		goto bv
	}
	dt = ao
bw:
	fA = *(*int64)(unsafe.Add(a, uint32(dt)))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = fA
	if uint32(am) < uint32(an) {
		goto bx
	}
	du = bs
by:
	fB = *(*int64)(unsafe.Add(a, uint32(du)))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = fB
	s = 4
	goto g
aU:
	fs = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fs
	c7 = q << 3
	ft = *(*int64)(unsafe.Add(a, uint32(c7+f)))
	*(*int64)(unsafe.Add(a, uint32(l2+c7))) = ft
	s = 1
	goto g
aV:
	c8 = 24
	goto aW
aX:
	dc = Z
	goto aY
aZ:
	dd = 16
	goto a0
a1:
	de = ac
	goto a2
a3:
	df = ac
	goto a4
a5:
	af = bm
	goto a6
a7:
	dg = Z
	goto a8
a9:
	ag = bl
	goto ba
bb:
	dh = af
	goto bc
bd:
	di = ag
	goto be
bf:
	dk = 24
	goto bg
bh:
	do = ai
	goto bi
bj:
	dp = 16
	goto bk
bl:
	dq = al
	goto bm
bn:
	ao = bs
	goto bo
bp:
	dr = ai
	goto bq
br:
	ap = br
	goto bs
bt:
	ds = ao
	goto bu
bv:
	dt = ap
	goto bw
bx:
	du = al
	goto by
G:
	bv = s << 3
	bw = s
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = bw << 3
	dz = l2 + dy
	bJ = *(*int64)(unsafe.Add(a, uint32(dy+f)))
	*(*int64)(unsafe.Add(a, uint32(dz))) = bJ
	dA = int32(uint32(base.I32_wrap_i64(bJ)) >> 24)
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(dz-5))))
	if uint32(dA) < uint32(eU) {
		goto bA
	}
bB:
	dE = bw + 1
	if dE != q {
		bv = bv + 8
		bw = dE
		goto bz
	}
	goto H
bA:
	aq = bv
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = l2 + aq
	dB = 8
	fC = *(*int64)(unsafe.Add(a, uint32(bx-dB)))
	*(*int64)(unsafe.Add(a, uint32(bx))) = fC
	if aq == dB {
		dD = l2
		goto bD
	}
	dC = aq - 8
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bx-13))))
	if uint32(dA) < uint32(eV) {
		aq = dC
		goto bC
	}
	dD = l2 + dC
bD:
	*(*int64)(unsafe.Add(a, uint32(dD))) = bJ
	goto bB
I:
	by = s << 3
	bz = s
	bA = K
	bB = 8
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = bz << 3
	dI = K + dH
	bK = *(*int64)(unsafe.Add(a, uint32(dH+(dF+f))))
	*(*int64)(unsafe.Add(a, uint32(dI))) = bK
	dJ = int32(uint32(base.I32_wrap_i64(bK)) >> 24)
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(dI-5))))
	if uint32(dJ) < uint32(eW) {
		goto bF
	}
bG:
	dN = 8
	dO = bz + 1
	if dO != dG {
		bz = dO
		bA = bA + dN
		bB = bB - dN
		goto bE
	}
	goto J
bF:
	bC = bA
	bD = bB
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = bC + by
	fD = *(*int64)(unsafe.Add(a, uint32(bE-8)))
	*(*int64)(unsafe.Add(a, uint32(bE))) = fD
	if bD == by {
		dM = K
		goto bI
	}
	dK = 8
	dL = bC - dK
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bE-13))))
	if uint32(dJ) < uint32(eX) {
		bC = dL
		bD = bD + dK
		goto bH
	}
	dM = dL + by
bI:
	*(*int64)(unsafe.Add(a, uint32(dM))) = bK
	goto bG
L:
	dT = as
	goto M
N:
	dV = at
	goto O
P:
	dW = -8
	goto Q
R:
	dY = -8
	goto S
T:
	e4 = base.B2i32(uint32(u) < uint32(ay))
	if uint32(u) < uint32(ay) {
		goto bJ
	}
	d4 = ax
bK:
	fG = *(*int64)(unsafe.Add(a, uint32(d4)))
	*(*int64)(unsafe.Add(a, uint32(d2))) = fG
	d5 = 3
	d6 = ax + base.B2i32(uint32(ay) <= uint32(u))<<(uint(d5)%32)
	d7 = u + e4<<(uint(d5)%32)
	goto U
bJ:
	d4 = u
	goto bK
}
func Fn458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eb, A, L, d, c, N, az, O, v, w, B, aA, aB, ec, ed, ee int32
	var aC, aD, aE, ef, aF, bL, eg, bM, bN, eh, bO, bP, bQ, ei, aG, bR int32
	var ej, bS, bT, ek, bU, bV, bW, l, aH, el, bX, bY, em, aI, P, Q int32
	var aJ, C, aK, bZ, b0, b1, n, i, D, aL, b2, en, b3, b4, b5, eo int32
	var b6, b7, b8, ep, b9, ca, aM, cb, eq, cc, cd, aN, R, aO, aP, ce int32
	var cf, S, cg, aQ, aR, ch, er, ci, cj, aS, aT, ck, g, cl, cm, E int32
	var aU, cn, co, x, F, aV, aW, cp, aX, cq, cr, aY, aZ, cs, ct, cu int32
	var a0, T, U, a1, G, a2, cv, cw, cx, o, j, H, a3, cy, es, cz int32
	var cA, cB, et, cC, cD, cE, eu, cF, cG, a4, cH, ev, cI, cJ, a5, V int32
	var a6, a7, cK, cL, W, cM, a8, a9, cN, ew, cO, cP, ba, bb, cQ, h int32
	var cR, X, I, cS, bc, cT, bd, y, J, be, cU, bf, cV, cW, bg, bh int32
	var cX, cY, cZ, bi, ex, e, ey, p, c0, ez, c1, Y, c2, eA, t, z int32
	var c3, c4, eB, eC, c5, eD, eE, eF, c6, eG, eH, f, k, q, c7, bj int32
	var bk, eI, c8, Z, eJ, c9, da, eK, db, bl, aa, ab, eL, dc, ac, dd int32
	var bm, ad, ae, eM, de, df, af, dg, ag, bn, bo, eN, dh, di, dj, ah int32
	var r, bp, bq, eO, dk, ai, eP, dl, dm, eQ, dn, br, aj, ak, eR, do int32
	var dp, bs, al, dq, am, an, eS, ao, dr, ap, bt, bu, eT, ds, dt, du int32
	var dv, dw, dx, s, bv, bw, dy, dz, dA, eU, aq, bx, dB, dC, eV, dD int32
	var dE, dF, K, dG, by, bz, bA, bB, dH, dI, dJ, eW, bC, bD, bE, dK int32
	var dL, eX, dM, dN, dO, dP, dQ, dR, ar, as, at, au, bF, bG, eY, dS int32
	var bH, eZ, bI, e0, dT, e1, dU, av, e2, aw, e3, dV, dW, dX, dY, dZ int32
	var d0, u, ax, d1, d2, d3, ay, e4, d4, d5, d6, d7 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	var fl, fm, fn, fo, fp, fq, d8, d9, ea, fr, fs, ft, fu, fv, fw, fx int64
	var fy, fz, fA, fB, bJ, fC, bK, fD, fE, fF, fG int64
	_, _, _, _, _, _, _, _, _ = eI, eL, eM, eN, eO, eR, eS, eT, e3
	eb = m.G0
	A = eb - 16
	m.G0 = A
	if uint32(l1) < 33 {
		goto h
	}
	L = l2 - 8
	d = l0
	c = l1
	N = l4
	az = l5
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto i
	}
	O = int32(uint32(c) >> 3)
	v = d + O*56
	w = d + O<<5
	if 64 <= uint32(c) {
		goto j
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = 24
	bR = int32(uint32(ei) >> (uint(aG) % 32))
	ej = *(*int32)(unsafe.Add(a, uint32(w)))
	bS = int32(uint32(ej) >> (uint(aG) % 32))
	bT = base.B2i32(uint32(bR) < uint32(bS))
	ek = *(*int32)(unsafe.Add(a, uint32(v)))
	bU = int32(uint32(ek) >> (uint(aG) % 32))
	if bT^base.B2i32(uint32(bS) < uint32(bU)) != 0 {
		goto k
	}
	bV = w
l:
	if bT^base.B2i32(uint32(bR) < uint32(bU)) != 0 {
		goto m
	}
	bW = bV
n:
	l = bW
o:
	aH = N - 1
	el = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = el
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bX
	bY = int32(uint32(l-d) >> 3)
	if az != 0 {
		goto p
	}
q:
	if uint32(l3) < uint32(c) {
		goto c
	}
	aI = c << 3
	P = l2 + aI
	Q = d
	aJ = P
	C = bY
	aK = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = C - 3
	if uint32(bZ) <= uint32(C) {
		goto s
	}
	b0 = 0
t:
	b1 = d + b0<<3
	if uint32(Q) < uint32(b1) {
		goto u
	}
	R = Q
	aO = aJ
	aP = aK
v:
	ce = d + C<<3
	if uint32(R) < uint32(ce) {
		goto w
	}
	aT = R
	ck = aO
	g = aP
x:
	if c != C {
		goto y
	}
	E = g << 3
	if E != 0 {
		goto z
	}
A:
	aU = c - g
	if c == g {
		goto d
	}
	cn = aU & 3
	co = 0
	if uint32(g-c) <= 4294967292 {
		goto B
	}
	cq = co
C:
	cr = cq << 3
	aY = L + (aI - cr)
	aZ = d + cr + E
	cs = cn
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = ff
	ct = 8
	cu = cs - 1
	if cu != 0 {
		aY = aY - ct
		aZ = aZ + ct
		cs = cu
		goto D
	}
d:
	if g == 0 {
		goto e
	}
	if uint32(c) < uint32(g) {
		goto E
	}
	m.StepsLeft = b - 1
	Fn458(m, d+E, aU, l2, l3, aH, A+8)
	a = m.M
	b = m.StepsLeft
	if 33 <= uint32(g) {
		c = g
		N = aH
		goto b
	}
	f = d
	k = g
f:
	if uint32(k) < 2 {
		goto a
	}
	q = int32(uint32(k) >> 1)
	if uint32(k) <= 15 {
		goto F
	}
	dv = 3
	dw = l2 + k<<(uint(dv)%32)
	m.StepsLeft = b - 1
	Fn427(m, f, l2, dw)
	a = m.M
	b = m.StepsLeft
	dx = q << (uint(dv) % 32)
	m.StepsLeft = b - 1
	Fn427(m, f+dx, l2+dx, dw - -64)
	a = m.M
	b = m.StepsLeft
	s = 8
g:
	if uint32(s) < uint32(q) {
		goto G
	}
H:
	dF = q << 3
	K = l2 + dF
	dG = k - q
	if uint32(s) < uint32(dG) {
		goto I
	}
J:
	dP = 8
	dQ = k<<3 - dP
	dR = q
	ar = l2
	as = K
	at = K - dP
	au = l2 + dQ
	bF = f
	bG = dQ + f
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = *(*int32)(unsafe.Add(a, uint32(as)))
	dS = 24
	bH = int32(uint32(eY) >> (uint(dS) % 32))
	eZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	bI = int32(uint32(eZ) >> (uint(dS) % 32))
	e0 = base.B2i32(uint32(bH) < uint32(bI))
	if uint32(bH) < uint32(bI) {
		goto L
	}
	dT = ar
M:
	fE = *(*int64)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(bF))) = fE
	e1 = *(*int32)(unsafe.Add(a, uint32(au)))
	dU = 24
	av = int32(uint32(e1) >> (uint(dU) % 32))
	e2 = *(*int32)(unsafe.Add(a, uint32(at)))
	aw = int32(uint32(e2) >> (uint(dU) % 32))
	e3 = base.B2i32(uint32(av) < uint32(aw))
	if uint32(av) < uint32(aw) {
		goto N
	}
	dV = au
O:
	fF = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(bG))) = fF
	if uint32(av) < uint32(aw) {
		goto P
	}
	dW = 0
Q:
	dX = at + dW
	if uint32(aw) <= uint32(av) {
		goto R
	}
	dY = 0
S:
	dZ = au + dY
	d0 = 3
	u = ar + base.B2i32(uint32(bI) <= uint32(bH))<<(uint(d0)%32)
	ax = as + e0<<(uint(d0)%32)
	d1 = 8
	d2 = bF + d1
	d3 = dR - 1
	if d3 != 0 {
		dR = d3
		ar = u
		as = ax
		at = dX
		au = dZ
		bF = d2
		bG = bG - d1
		goto K
	}
	ay = dX + 8
	if k&1 != 0 {
		goto T
	}
	d6 = ax
	d7 = u
U:
	if base.B2i32(d7 == ay)&base.B2i32(d6 == dZ+8) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn197(m, 21521804, 153, 21521880)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = A + 16
	m.StepsLeft = b
	return
h:
	f = l0
	k = l1
	goto f
c:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ey = m.G0
	p = ey - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 25338864
	c0 = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(c0)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 25335920
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	ez = m.G0
	c1 = 16
	Y = ez - c1
	m.G0 = Y
	c2 = p + 20
	fr = *(*int64)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = c2
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = fr
	eA = m.G0
	t = eA - c1
	m.G0 = t
	z = Y + 4
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if c4&c0 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = z
	eF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+8)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+9)))
	m.StepsLeft = b - 1
	Fn535(m, t, 25335264, eF, eG, eH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bi = 25335936
	ex = m.G0
	e = ex - 32
	m.G0 = e
	if uint32(h) <= uint32(c) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	d9 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | d9
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | d9
	m.StepsLeft = b - 1
	Fn197(m, 8389200, e+16, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn455(m, d, c, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	if 8 <= uint32(O) {
		goto Y
	}
	aC = d
	aD = w
	aE = v
Z:
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	aF = 24
	bL = int32(uint32(ef) >> (uint(aF) % 32))
	eg = *(*int32)(unsafe.Add(a, uint32(aD)))
	bM = int32(uint32(eg) >> (uint(aF) % 32))
	bN = base.B2i32(uint32(bL) < uint32(bM))
	eh = *(*int32)(unsafe.Add(a, uint32(aE)))
	bO = int32(uint32(eh) >> (uint(aF) % 32))
	if bN^base.B2i32(uint32(bM) < uint32(bO)) != 0 {
		goto aa
	}
	bP = aD
ab:
	if bN^base.B2i32(uint32(bL) < uint32(bO)) != 0 {
		goto ac
	}
	bQ = bP
ad:
	l = bQ
	goto o
Y:
	B = int32(uint32(O) >> 3)
	aA = B << 5
	aB = B * 56
	m.StepsLeft = b - 1
	ec = Fn426(m, d, d+aA, d+aB, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ed = Fn426(m, w, w+aA, w+aB, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ee = Fn426(m, v, v+aA, v+aB, B)
	a = m.M
	b = m.StepsLeft
	aC = ec
	aD = ed
	aE = ee
	goto Z
aa:
	bP = aE
	goto ab
ac:
	bQ = aC
	goto ad
k:
	bV = v
	goto l
m:
	bW = d
	goto n
e:
	if uint32(l3) < uint32(c) {
		goto c
	}
	a0 = c << 3
	T = l2 + a0
	U = d
	a1 = T
	G = bY
	a2 = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = G - 3
	if uint32(cv) <= uint32(G) {
		goto af
	}
	cw = 0
ag:
	cx = d + cw<<3
	if uint32(U) < uint32(cx) {
		goto ah
	}
	V = U
	a6 = a1
	a7 = a2
ai:
	cK = d + G<<3
	if uint32(V) < uint32(cK) {
		goto aj
	}
	bb = V
	cQ = a6
	h = a7
ak:
	if c != G {
		goto al
	}
	X = h << 3
	if X != 0 {
		goto am
	}
an:
	if c == h {
		goto a
	}
	I = c - h
	cS = I & 3
	bc = d + X
	cT = 0
	if uint32(h-c) <= 4294967292 {
		goto ao
	}
	cV = cT
ap:
	cW = cV << 3
	bg = L - cW + a0
	bh = d + cW + X
	cX = cS
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = fq
	cY = 8
	cZ = cX - 1
	if cZ != 0 {
		bg = bg - cY
		bh = bh + cY
		cX = cZ
		goto aq
	}
ar:
	if uint32(h) <= uint32(c) {
		goto as
	}
	goto W
p:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(az)+3)))
	if uint32(int32(uint32(bX)>>24)) <= uint32(em) {
		goto e
	}
	goto q
s:
	b0 = bZ
	goto t
u:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	i = Q
	D = aJ
	aL = aK
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	en = base.B2i32(uint32(b2) < uint32(n))
	if uint32(b2) < uint32(n) {
		goto au
	}
	b3 = D - 8
av:
	e5 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(aL<<3+b3))) = e5
	b4 = aL + en
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(i+11))))
	eo = base.B2i32(uint32(b5) < uint32(n))
	if uint32(b5) < uint32(n) {
		goto aw
	}
	b6 = D - 16
ax:
	e6 = *(*int64)(unsafe.Add(a, uint32(i+8)))
	*(*int64)(unsafe.Add(a, uint32(b4<<3+b6))) = e6
	b7 = b4 + eo
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+19))))
	ep = base.B2i32(uint32(b8) < uint32(n))
	if uint32(b8) < uint32(n) {
		goto ay
	}
	b9 = D - 24
az:
	e7 = *(*int64)(unsafe.Add(a, uint32(i+16)))
	*(*int64)(unsafe.Add(a, uint32(b7<<3+b9))) = e7
	ca = b7 + ep
	aM = D - 32
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(i+27))))
	eq = base.B2i32(uint32(cb) < uint32(n))
	if uint32(cb) < uint32(n) {
		goto aA
	}
	cc = aM
aB:
	e8 = *(*int64)(unsafe.Add(a, uint32(i+24)))
	*(*int64)(unsafe.Add(a, uint32(ca<<3+cc))) = e8
	cd = ca + eq
	aN = i + 32
	if uint32(aN) < uint32(b1) {
		i = aN
		D = aM
		aL = cd
		goto at
	}
	R = aN
	aO = aM
	aP = cd
	goto v
au:
	b3 = l2
	goto av
aw:
	b6 = l2
	goto ax
ay:
	b9 = l2
	goto az
aA:
	cc = l2
	goto aB
w:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	S = R
	cg = aO
	aQ = aP
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = cg - 8
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(S)+3)))
	er = base.B2i32(uint32(ch) < uint32(cf))
	if uint32(ch) < uint32(cf) {
		goto aD
	}
	ci = aR
aE:
	e9 = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(aQ<<3+ci))) = e9
	cj = aQ + er
	aS = S + 8
	if uint32(aS) < uint32(ce) {
		S = aS
		cg = aR
		aQ = cj
		goto aC
	}
	aT = aS
	ck = aR
	g = cj
	goto x
aD:
	ci = l2
	goto aE
y:
	cl = 8
	cm = ck - cl
	fa = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(cm+g<<3))) = fa
	Q = aT + cl
	aJ = cm
	C = c
	aK = g
	goto r
z:
	base.MemoryCopy(m, d, l2, E)
	goto A
B:
	x = d + E
	F = co
	aV = L + aI
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(x))) = fb
	aW = 3
	fc = *(*int64)(unsafe.Add(a, uint32(P+(F^536870910)<<(uint(aW)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+8))) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(P+(F^536870909)<<(uint(aW)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+16))) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(P+(F^536870908)<<(uint(aW)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+24))) = fe
	cp = 32
	aX = F + 4
	if aU&-4 != aX {
		x = x + cp
		F = aX
		aV = aV - cp
		goto aF
	}
	if cn == 0 {
		goto d
	}
	cq = aX
	goto C
af:
	cw = cv
	goto ag
ah:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	j = U
	H = a1
	a3 = a2
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	es = base.B2i32(uint32(cy) <= uint32(o))
	if uint32(cy) <= uint32(o) {
		goto aH
	}
	cz = H - 8
aI:
	fg = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(a3<<3+cz))) = fg
	cA = es + a3
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j+11))))
	et = base.B2i32(uint32(cB) <= uint32(o))
	if uint32(cB) <= uint32(o) {
		goto aJ
	}
	cC = H - 16
aK:
	fh = *(*int64)(unsafe.Add(a, uint32(j+8)))
	*(*int64)(unsafe.Add(a, uint32(cA<<3+cC))) = fh
	cD = cA + et
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(j+19))))
	eu = base.B2i32(uint32(cE) <= uint32(o))
	if uint32(cE) <= uint32(o) {
		goto aL
	}
	cF = H - 24
aM:
	fi = *(*int64)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(cD<<3+cF))) = fi
	cG = cD + eu
	a4 = H - 32
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(j+27))))
	ev = base.B2i32(uint32(cH) <= uint32(o))
	if uint32(cH) <= uint32(o) {
		goto aN
	}
	cI = a4
aO:
	fj = *(*int64)(unsafe.Add(a, uint32(j+24)))
	*(*int64)(unsafe.Add(a, uint32(cG<<3+cI))) = fj
	cJ = cG + ev
	a5 = j + 32
	if uint32(a5) < uint32(cx) {
		j = a5
		H = a4
		a3 = cJ
		goto aG
	}
	V = a5
	a6 = a4
	a7 = cJ
	goto ai
aH:
	cz = l2
	goto aI
aJ:
	cC = l2
	goto aK
aL:
	cF = l2
	goto aM
aN:
	cI = l2
	goto aO
aj:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	W = V
	cM = a6
	a8 = a7
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = cM - 8
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(W)+3)))
	ew = base.B2i32(uint32(cN) <= uint32(cL))
	if uint32(cN) <= uint32(cL) {
		goto aQ
	}
	cO = a9
aR:
	fk = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(a8<<3+cO))) = fk
	cP = ew + a8
	ba = W + 8
	if uint32(ba) < uint32(cK) {
		W = ba
		cM = a9
		a8 = cP
		goto aP
	}
	bb = ba
	cQ = a9
	h = cP
	goto ak
aQ:
	cO = l2
	goto aR
al:
	fl = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(l2+h<<3))) = fl
	cR = 8
	U = bb + cR
	a1 = cQ - cR
	G = c
	a2 = h + 1
	goto ae
am:
	base.MemoryCopy(m, d, l2, X)
	goto an
ao:
	bd = a0 + L
	y = bc
	J = cT
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(y))) = fm
	be = 3
	fn = *(*int64)(unsafe.Add(a, uint32(T+(J^536870910)<<(uint(be)%32))))
	*(*int64)(unsafe.Add(a, uint32(y+8))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(T+(J^536870909)<<(uint(be)%32))))
	*(*int64)(unsafe.Add(a, uint32(y+16))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(T+(J^536870908)<<(uint(be)%32))))
	*(*int64)(unsafe.Add(a, uint32(y+24))) = fp
	cU = 32
	bf = J + 4
	if I&-4 != bf {
		bd = bd - cU
		y = y + cU
		J = bf
		goto aS
	}
	if cS == 0 {
		goto ar
	}
	cV = bf
	goto ap
as:
	if uint32(I) < 33 {
		f = bc
		k = I
		goto f
	}
	d = bc
	c = I
	N = aH
	az = 0
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ea = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | ea
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | ea
	m.StepsLeft = b - 1
	Fn197(m, 8389257, e+16, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if base.B2i32(uint32(h) <= uint32(c))|base.B2i32(uint32(c) < uint32(c)) != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	d8 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | d8
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | d8
	m.StepsLeft = b - 1
	Fn197(m, 8389105, e+16, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	eB = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = int32(uint32(c4) >> 1)
	*(*int32)(unsafe.Add(a, uint32(t))) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+8)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+9)))
	m.StepsLeft = b - 1
	Fn535(m, t, 25335236, eC, eD, eE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if uint32(k) <= 7 {
		goto aU
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	eI = base.B2i32(uint32(bj) < uint32(bk))
	if uint32(bj) < uint32(bk) {
		goto aV
	}
	c8 = 16
aW:
	Z = f + c8
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = 24
	da = int32(uint32(eJ) >> (uint(c9) % 32))
	eK = *(*int32)(unsafe.Add(a, uint32(f)))
	db = int32(uint32(eK) >> (uint(c9) % 32))
	bl = f + base.B2i32(uint32(da) < uint32(db))<<3
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+3)))
	eL = base.B2i32(uint32(aa) < uint32(ab))
	if uint32(aa) < uint32(ab) {
		goto aX
	}
	dc = bl
aY:
	fu = *(*int64)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fu
	ac = f + base.B2i32(uint32(db) <= uint32(da))<<3
	if uint32(bj) < uint32(bk) {
		goto aZ
	}
	dd = 24
a0:
	bm = f + dd
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+3)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	eM = base.B2i32(uint32(ad) < uint32(ae))
	if uint32(ad) < uint32(ae) {
		goto a1
	}
	de = bm
a2:
	fv = *(*int64)(unsafe.Add(a, uint32(de)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = fv
	if uint32(aa) < uint32(ab) {
		goto a3
	}
	df = Z
a4:
	if uint32(ad) < uint32(ae) {
		goto a5
	}
	af = df
a6:
	if uint32(ad) < uint32(ae) {
		goto a7
	}
	dg = ac
a8:
	if uint32(aa) < uint32(ab) {
		goto a9
	}
	ag = dg
ba:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+3)))
	eN = base.B2i32(uint32(bn) < uint32(bo))
	if uint32(bn) < uint32(bo) {
		goto bb
	}
	dh = ag
bc:
	fw = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fw
	if uint32(bn) < uint32(bo) {
		goto bd
	}
	di = af
be:
	fx = *(*int64)(unsafe.Add(a, uint32(di)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = fx
	dj = q << 3
	ah = l2 + dj
	r = dj + f
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+27)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+19)))
	eO = base.B2i32(uint32(bp) < uint32(bq))
	if uint32(bp) < uint32(bq) {
		goto bf
	}
	dk = 16
bg:
	ai = r + dk
	eP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dl = 24
	dm = int32(uint32(eP) >> (uint(dl) % 32))
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	dn = int32(uint32(eQ) >> (uint(dl) % 32))
	br = r + base.B2i32(uint32(dm) < uint32(dn))<<3
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+3)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(br)+3)))
	eR = base.B2i32(uint32(aj) < uint32(ak))
	if uint32(aj) < uint32(ak) {
		goto bh
	}
	do = br
bi:
	fy = *(*int64)(unsafe.Add(a, uint32(do)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = fy
	if uint32(bp) < uint32(bq) {
		goto bj
	}
	dp = 24
bk:
	bs = r + dp
	al = r + base.B2i32(uint32(dn) <= uint32(dm))<<3
	if uint32(aj) < uint32(ak) {
		goto bl
	}
	dq = ai
bm:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+3)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(al)+3)))
	eS = base.B2i32(uint32(am) < uint32(an))
	if uint32(am) < uint32(an) {
		goto bn
	}
	ao = dq
bo:
	if uint32(am) < uint32(an) {
		goto bp
	}
	dr = al
bq:
	if uint32(aj) < uint32(ak) {
		goto br
	}
	ap = dr
bs:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+3)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+3)))
	eT = base.B2i32(uint32(bt) < uint32(bu))
	if uint32(bt) < uint32(bu) {
		goto bt
	}
	ds = ap
bu:
	fz = *(*int64)(unsafe.Add(a, uint32(ds)))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = fz
	if uint32(bt) < uint32(bu) {
		goto bv
	}
	dt = ao
bw:
	fA = *(*int64)(unsafe.Add(a, uint32(dt)))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = fA
	if uint32(am) < uint32(an) {
		goto bx
	}
	du = bs
by:
	fB = *(*int64)(unsafe.Add(a, uint32(du)))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = fB
	s = 4
	goto g
aU:
	fs = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fs
	c7 = q << 3
	ft = *(*int64)(unsafe.Add(a, uint32(c7+f)))
	*(*int64)(unsafe.Add(a, uint32(l2+c7))) = ft
	s = 1
	goto g
aV:
	c8 = 24
	goto aW
aX:
	dc = Z
	goto aY
aZ:
	dd = 16
	goto a0
a1:
	de = ac
	goto a2
a3:
	df = ac
	goto a4
a5:
	af = bm
	goto a6
a7:
	dg = Z
	goto a8
a9:
	ag = bl
	goto ba
bb:
	dh = af
	goto bc
bd:
	di = ag
	goto be
bf:
	dk = 24
	goto bg
bh:
	do = ai
	goto bi
bj:
	dp = 16
	goto bk
bl:
	dq = al
	goto bm
bn:
	ao = bs
	goto bo
bp:
	dr = ai
	goto bq
br:
	ap = br
	goto bs
bt:
	ds = ao
	goto bu
bv:
	dt = ap
	goto bw
bx:
	du = al
	goto by
G:
	bv = s << 3
	bw = s
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = bw << 3
	dz = l2 + dy
	bJ = *(*int64)(unsafe.Add(a, uint32(dy+f)))
	*(*int64)(unsafe.Add(a, uint32(dz))) = bJ
	dA = int32(uint32(base.I32_wrap_i64(bJ)) >> 24)
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(dz-5))))
	if uint32(dA) < uint32(eU) {
		goto bA
	}
bB:
	dE = bw + 1
	if dE != q {
		bv = bv + 8
		bw = dE
		goto bz
	}
	goto H
bA:
	aq = bv
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = l2 + aq
	dB = 8
	fC = *(*int64)(unsafe.Add(a, uint32(bx-dB)))
	*(*int64)(unsafe.Add(a, uint32(bx))) = fC
	if aq == dB {
		dD = l2
		goto bD
	}
	dC = aq - 8
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bx-13))))
	if uint32(dA) < uint32(eV) {
		aq = dC
		goto bC
	}
	dD = l2 + dC
bD:
	*(*int64)(unsafe.Add(a, uint32(dD))) = bJ
	goto bB
I:
	by = s << 3
	bz = s
	bA = K
	bB = 8
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = bz << 3
	dI = K + dH
	bK = *(*int64)(unsafe.Add(a, uint32(dH+(dF+f))))
	*(*int64)(unsafe.Add(a, uint32(dI))) = bK
	dJ = int32(uint32(base.I32_wrap_i64(bK)) >> 24)
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(dI-5))))
	if uint32(dJ) < uint32(eW) {
		goto bF
	}
bG:
	dN = 8
	dO = bz + 1
	if dO != dG {
		bz = dO
		bA = bA + dN
		bB = bB - dN
		goto bE
	}
	goto J
bF:
	bC = bA
	bD = bB
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = bC + by
	fD = *(*int64)(unsafe.Add(a, uint32(bE-8)))
	*(*int64)(unsafe.Add(a, uint32(bE))) = fD
	if bD == by {
		dM = K
		goto bI
	}
	dK = 8
	dL = bC - dK
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bE-13))))
	if uint32(dJ) < uint32(eX) {
		bC = dL
		bD = bD + dK
		goto bH
	}
	dM = dL + by
bI:
	*(*int64)(unsafe.Add(a, uint32(dM))) = bK
	goto bG
L:
	dT = as
	goto M
N:
	dV = at
	goto O
P:
	dW = -8
	goto Q
R:
	dY = -8
	goto S
T:
	e4 = base.B2i32(uint32(u) < uint32(ay))
	if uint32(u) < uint32(ay) {
		goto bJ
	}
	d4 = ax
bK:
	fG = *(*int64)(unsafe.Add(a, uint32(d4)))
	*(*int64)(unsafe.Add(a, uint32(d2))) = fG
	d5 = 3
	d6 = ax + base.B2i32(uint32(ay) <= uint32(u))<<(uint(d5)%32)
	d7 = u + e4<<(uint(d5)%32)
	goto U
bJ:
	d4 = u
	goto bK
}
func Fn459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eb, A, L, d, c, N, az, O, v, w, B, aA, aB, ec, ed, ee int32
	var aC, aD, aE, ef, aF, bL, eg, bM, bN, eh, bO, bP, bQ, ei, aG, bR int32
	var ej, bS, bT, ek, bU, bV, bW, l, aH, el, bX, bY, em, aI, P, Q int32
	var aJ, C, aK, bZ, b0, b1, n, i, D, aL, b2, en, b3, b4, b5, eo int32
	var b6, b7, b8, ep, b9, ca, aM, cb, eq, cc, cd, aN, R, aO, aP, ce int32
	var cf, S, cg, aQ, aR, ch, er, ci, cj, aS, aT, ck, g, cl, cm, E int32
	var aU, cn, co, x, F, aV, aW, cp, aX, cq, cr, aY, aZ, cs, ct, cu int32
	var a0, T, U, a1, G, a2, cv, cw, cx, o, j, H, a3, cy, es, cz int32
	var cA, cB, et, cC, cD, cE, eu, cF, cG, a4, cH, ev, cI, cJ, a5, V int32
	var a6, a7, cK, cL, W, cM, a8, a9, cN, ew, cO, cP, ba, bb, cQ, h int32
	var cR, X, I, cS, bc, cT, bd, y, J, be, cU, bf, cV, cW, bg, bh int32
	var cX, cY, cZ, bi, ex, e, ey, p, c0, ez, c1, Y, c2, eA, t, z int32
	var c3, c4, eB, eC, c5, eD, eE, eF, c6, eG, eH, f, k, q, c7, bj int32
	var bk, eI, c8, Z, eJ, c9, da, eK, db, bl, aa, ab, eL, dc, ac, dd int32
	var bm, ad, ae, eM, de, df, af, dg, ag, bn, bo, eN, dh, di, dj, ah int32
	var r, bp, bq, eO, dk, ai, eP, dl, dm, eQ, dn, br, aj, ak, eR, do int32
	var dp, bs, al, dq, am, an, eS, ao, dr, ap, bt, bu, eT, ds, dt, du int32
	var dv, dw, dx, s, bv, bw, dy, dz, dA, eU, aq, bx, dB, dC, eV, dD int32
	var dE, dF, K, dG, by, bz, bA, bB, dH, dI, dJ, eW, bC, bD, bE, dK int32
	var dL, eX, dM, dN, dO, dP, dQ, dR, ar, as, at, au, bF, bG, eY, dS int32
	var bH, eZ, bI, e0, dT, e1, dU, av, e2, aw, e3, dV, dW, dX, dY, dZ int32
	var d0, u, ax, d1, d2, d3, ay, e4, d4, d5, d6, d7 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	var fl, fm, fn, fo, fp, fq, d8, d9, ea, fr, fs, ft, fu, fv, fw, fx int64
	var fy, fz, fA, fB, bJ, fC, bK, fD, fE, fF, fG int64
	_, _, _, _, _, _, _, _, _ = eI, eL, eM, eN, eO, eR, eS, eT, e3
	eb = m.G0
	A = eb - 16
	m.G0 = A
	if uint32(l1) < 33 {
		goto h
	}
	L = l2 - 8
	d = l0
	c = l1
	N = l4
	az = l5
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto i
	}
	O = int32(uint32(c) >> 3)
	v = d + O*56
	w = d + O<<5
	if 64 <= uint32(c) {
		goto j
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = 24
	bR = int32(uint32(ei) >> (uint(aG) % 32))
	ej = *(*int32)(unsafe.Add(a, uint32(w)))
	bS = int32(uint32(ej) >> (uint(aG) % 32))
	bT = base.B2i32(uint32(bR) < uint32(bS))
	ek = *(*int32)(unsafe.Add(a, uint32(v)))
	bU = int32(uint32(ek) >> (uint(aG) % 32))
	if bT^base.B2i32(uint32(bS) < uint32(bU)) != 0 {
		goto k
	}
	bV = w
l:
	if bT^base.B2i32(uint32(bR) < uint32(bU)) != 0 {
		goto m
	}
	bW = bV
n:
	l = bW
o:
	aH = N - 1
	el = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = el
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bX
	bY = int32(uint32(l-d) >> 3)
	if az != 0 {
		goto p
	}
q:
	if uint32(l3) < uint32(c) {
		goto c
	}
	aI = c << 3
	P = l2 + aI
	Q = d
	aJ = P
	C = bY
	aK = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = C - 3
	if uint32(bZ) <= uint32(C) {
		goto s
	}
	b0 = 0
t:
	b1 = d + b0<<3
	if uint32(Q) < uint32(b1) {
		goto u
	}
	R = Q
	aO = aJ
	aP = aK
v:
	ce = d + C<<3
	if uint32(R) < uint32(ce) {
		goto w
	}
	aT = R
	ck = aO
	g = aP
x:
	if c != C {
		goto y
	}
	E = g << 3
	if E != 0 {
		goto z
	}
A:
	aU = c - g
	if c == g {
		goto d
	}
	cn = aU & 3
	co = 0
	if uint32(g-c) <= 4294967292 {
		goto B
	}
	cq = co
C:
	cr = cq << 3
	aY = L + (aI - cr)
	aZ = d + cr + E
	cs = cn
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = ff
	ct = 8
	cu = cs - 1
	if cu != 0 {
		aY = aY - ct
		aZ = aZ + ct
		cs = cu
		goto D
	}
d:
	if g == 0 {
		goto e
	}
	if uint32(c) < uint32(g) {
		goto E
	}
	m.StepsLeft = b - 1
	Fn459(m, d+E, aU, l2, l3, aH, A+8)
	a = m.M
	b = m.StepsLeft
	if 33 <= uint32(g) {
		c = g
		N = aH
		goto b
	}
	f = d
	k = g
f:
	if uint32(k) < 2 {
		goto a
	}
	q = int32(uint32(k) >> 1)
	if uint32(k) <= 15 {
		goto F
	}
	dv = 3
	dw = l2 + k<<(uint(dv)%32)
	m.StepsLeft = b - 1
	Fn427(m, f, l2, dw)
	a = m.M
	b = m.StepsLeft
	dx = q << (uint(dv) % 32)
	m.StepsLeft = b - 1
	Fn427(m, f+dx, l2+dx, dw - -64)
	a = m.M
	b = m.StepsLeft
	s = 8
g:
	if uint32(s) < uint32(q) {
		goto G
	}
H:
	dF = q << 3
	K = l2 + dF
	dG = k - q
	if uint32(s) < uint32(dG) {
		goto I
	}
J:
	dP = 8
	dQ = k<<3 - dP
	dR = q
	ar = l2
	as = K
	at = K - dP
	au = l2 + dQ
	bF = f
	bG = dQ + f
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = *(*int32)(unsafe.Add(a, uint32(as)))
	dS = 24
	bH = int32(uint32(eY) >> (uint(dS) % 32))
	eZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	bI = int32(uint32(eZ) >> (uint(dS) % 32))
	e0 = base.B2i32(uint32(bH) < uint32(bI))
	if uint32(bH) < uint32(bI) {
		goto L
	}
	dT = ar
M:
	fE = *(*int64)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(bF))) = fE
	e1 = *(*int32)(unsafe.Add(a, uint32(au)))
	dU = 24
	av = int32(uint32(e1) >> (uint(dU) % 32))
	e2 = *(*int32)(unsafe.Add(a, uint32(at)))
	aw = int32(uint32(e2) >> (uint(dU) % 32))
	e3 = base.B2i32(uint32(av) < uint32(aw))
	if uint32(av) < uint32(aw) {
		goto N
	}
	dV = au
O:
	fF = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(bG))) = fF
	if uint32(av) < uint32(aw) {
		goto P
	}
	dW = 0
Q:
	dX = at + dW
	if uint32(aw) <= uint32(av) {
		goto R
	}
	dY = 0
S:
	dZ = au + dY
	d0 = 3
	u = ar + base.B2i32(uint32(bI) <= uint32(bH))<<(uint(d0)%32)
	ax = as + e0<<(uint(d0)%32)
	d1 = 8
	d2 = bF + d1
	d3 = dR - 1
	if d3 != 0 {
		dR = d3
		ar = u
		as = ax
		at = dX
		au = dZ
		bF = d2
		bG = bG - d1
		goto K
	}
	ay = dX + 8
	if k&1 != 0 {
		goto T
	}
	d6 = ax
	d7 = u
U:
	if base.B2i32(d7 == ay)&base.B2i32(d6 == dZ+8) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn197(m, 21521804, 153, 21521880)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = A + 16
	m.StepsLeft = b
	return
h:
	f = l0
	k = l1
	goto f
c:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ey = m.G0
	p = ey - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 25338864
	c0 = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(c0)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 25335920
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	ez = m.G0
	c1 = 16
	Y = ez - c1
	m.G0 = Y
	c2 = p + 20
	fr = *(*int64)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = c2
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = fr
	eA = m.G0
	t = eA - c1
	m.G0 = t
	z = Y + 4
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if c4&c0 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = z
	eF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+8)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+9)))
	m.StepsLeft = b - 1
	Fn535(m, t, 25335264, eF, eG, eH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bi = 25335936
	ex = m.G0
	e = ex - 32
	m.G0 = e
	if uint32(h) <= uint32(c) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	d9 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | d9
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | d9
	m.StepsLeft = b - 1
	Fn197(m, 8389200, e+16, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn454(m, d, c, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	if 8 <= uint32(O) {
		goto Y
	}
	aC = d
	aD = w
	aE = v
Z:
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	aF = 24
	bL = int32(uint32(ef) >> (uint(aF) % 32))
	eg = *(*int32)(unsafe.Add(a, uint32(aD)))
	bM = int32(uint32(eg) >> (uint(aF) % 32))
	bN = base.B2i32(uint32(bL) < uint32(bM))
	eh = *(*int32)(unsafe.Add(a, uint32(aE)))
	bO = int32(uint32(eh) >> (uint(aF) % 32))
	if bN^base.B2i32(uint32(bM) < uint32(bO)) != 0 {
		goto aa
	}
	bP = aD
ab:
	if bN^base.B2i32(uint32(bL) < uint32(bO)) != 0 {
		goto ac
	}
	bQ = bP
ad:
	l = bQ
	goto o
Y:
	B = int32(uint32(O) >> 3)
	aA = B << 5
	aB = B * 56
	m.StepsLeft = b - 1
	ec = Fn426(m, d, d+aA, d+aB, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ed = Fn426(m, w, w+aA, w+aB, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ee = Fn426(m, v, v+aA, v+aB, B)
	a = m.M
	b = m.StepsLeft
	aC = ec
	aD = ed
	aE = ee
	goto Z
aa:
	bP = aE
	goto ab
ac:
	bQ = aC
	goto ad
k:
	bV = v
	goto l
m:
	bW = d
	goto n
e:
	if uint32(l3) < uint32(c) {
		goto c
	}
	a0 = c << 3
	T = l2 + a0
	U = d
	a1 = T
	G = bY
	a2 = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = G - 3
	if uint32(cv) <= uint32(G) {
		goto af
	}
	cw = 0
ag:
	cx = d + cw<<3
	if uint32(U) < uint32(cx) {
		goto ah
	}
	V = U
	a6 = a1
	a7 = a2
ai:
	cK = d + G<<3
	if uint32(V) < uint32(cK) {
		goto aj
	}
	bb = V
	cQ = a6
	h = a7
ak:
	if c != G {
		goto al
	}
	X = h << 3
	if X != 0 {
		goto am
	}
an:
	if c == h {
		goto a
	}
	I = c - h
	cS = I & 3
	bc = d + X
	cT = 0
	if uint32(h-c) <= 4294967292 {
		goto ao
	}
	cV = cT
ap:
	cW = cV << 3
	bg = L - cW + a0
	bh = d + cW + X
	cX = cS
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = fq
	cY = 8
	cZ = cX - 1
	if cZ != 0 {
		bg = bg - cY
		bh = bh + cY
		cX = cZ
		goto aq
	}
ar:
	if uint32(h) <= uint32(c) {
		goto as
	}
	goto W
p:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(az)+3)))
	if uint32(int32(uint32(bX)>>24)) <= uint32(em) {
		goto e
	}
	goto q
s:
	b0 = bZ
	goto t
u:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	i = Q
	D = aJ
	aL = aK
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	en = base.B2i32(uint32(b2) < uint32(n))
	if uint32(b2) < uint32(n) {
		goto au
	}
	b3 = D - 8
av:
	e5 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(aL<<3+b3))) = e5
	b4 = aL + en
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(i+11))))
	eo = base.B2i32(uint32(b5) < uint32(n))
	if uint32(b5) < uint32(n) {
		goto aw
	}
	b6 = D - 16
ax:
	e6 = *(*int64)(unsafe.Add(a, uint32(i+8)))
	*(*int64)(unsafe.Add(a, uint32(b4<<3+b6))) = e6
	b7 = b4 + eo
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+19))))
	ep = base.B2i32(uint32(b8) < uint32(n))
	if uint32(b8) < uint32(n) {
		goto ay
	}
	b9 = D - 24
az:
	e7 = *(*int64)(unsafe.Add(a, uint32(i+16)))
	*(*int64)(unsafe.Add(a, uint32(b7<<3+b9))) = e7
	ca = b7 + ep
	aM = D - 32
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(i+27))))
	eq = base.B2i32(uint32(cb) < uint32(n))
	if uint32(cb) < uint32(n) {
		goto aA
	}
	cc = aM
aB:
	e8 = *(*int64)(unsafe.Add(a, uint32(i+24)))
	*(*int64)(unsafe.Add(a, uint32(ca<<3+cc))) = e8
	cd = ca + eq
	aN = i + 32
	if uint32(aN) < uint32(b1) {
		i = aN
		D = aM
		aL = cd
		goto at
	}
	R = aN
	aO = aM
	aP = cd
	goto v
au:
	b3 = l2
	goto av
aw:
	b6 = l2
	goto ax
ay:
	b9 = l2
	goto az
aA:
	cc = l2
	goto aB
w:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	S = R
	cg = aO
	aQ = aP
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = cg - 8
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(S)+3)))
	er = base.B2i32(uint32(ch) < uint32(cf))
	if uint32(ch) < uint32(cf) {
		goto aD
	}
	ci = aR
aE:
	e9 = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(aQ<<3+ci))) = e9
	cj = aQ + er
	aS = S + 8
	if uint32(aS) < uint32(ce) {
		S = aS
		cg = aR
		aQ = cj
		goto aC
	}
	aT = aS
	ck = aR
	g = cj
	goto x
aD:
	ci = l2
	goto aE
y:
	cl = 8
	cm = ck - cl
	fa = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(cm+g<<3))) = fa
	Q = aT + cl
	aJ = cm
	C = c
	aK = g
	goto r
z:
	base.MemoryCopy(m, d, l2, E)
	goto A
B:
	x = d + E
	F = co
	aV = L + aI
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(x))) = fb
	aW = 3
	fc = *(*int64)(unsafe.Add(a, uint32(P+(F^536870910)<<(uint(aW)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+8))) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(P+(F^536870909)<<(uint(aW)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+16))) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(P+(F^536870908)<<(uint(aW)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+24))) = fe
	cp = 32
	aX = F + 4
	if aU&-4 != aX {
		x = x + cp
		F = aX
		aV = aV - cp
		goto aF
	}
	if cn == 0 {
		goto d
	}
	cq = aX
	goto C
af:
	cw = cv
	goto ag
ah:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	j = U
	H = a1
	a3 = a2
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	es = base.B2i32(uint32(cy) <= uint32(o))
	if uint32(cy) <= uint32(o) {
		goto aH
	}
	cz = H - 8
aI:
	fg = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(a3<<3+cz))) = fg
	cA = es + a3
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j+11))))
	et = base.B2i32(uint32(cB) <= uint32(o))
	if uint32(cB) <= uint32(o) {
		goto aJ
	}
	cC = H - 16
aK:
	fh = *(*int64)(unsafe.Add(a, uint32(j+8)))
	*(*int64)(unsafe.Add(a, uint32(cA<<3+cC))) = fh
	cD = cA + et
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(j+19))))
	eu = base.B2i32(uint32(cE) <= uint32(o))
	if uint32(cE) <= uint32(o) {
		goto aL
	}
	cF = H - 24
aM:
	fi = *(*int64)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(cD<<3+cF))) = fi
	cG = cD + eu
	a4 = H - 32
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(j+27))))
	ev = base.B2i32(uint32(cH) <= uint32(o))
	if uint32(cH) <= uint32(o) {
		goto aN
	}
	cI = a4
aO:
	fj = *(*int64)(unsafe.Add(a, uint32(j+24)))
	*(*int64)(unsafe.Add(a, uint32(cG<<3+cI))) = fj
	cJ = cG + ev
	a5 = j + 32
	if uint32(a5) < uint32(cx) {
		j = a5
		H = a4
		a3 = cJ
		goto aG
	}
	V = a5
	a6 = a4
	a7 = cJ
	goto ai
aH:
	cz = l2
	goto aI
aJ:
	cC = l2
	goto aK
aL:
	cF = l2
	goto aM
aN:
	cI = l2
	goto aO
aj:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	W = V
	cM = a6
	a8 = a7
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = cM - 8
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(W)+3)))
	ew = base.B2i32(uint32(cN) <= uint32(cL))
	if uint32(cN) <= uint32(cL) {
		goto aQ
	}
	cO = a9
aR:
	fk = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(a8<<3+cO))) = fk
	cP = ew + a8
	ba = W + 8
	if uint32(ba) < uint32(cK) {
		W = ba
		cM = a9
		a8 = cP
		goto aP
	}
	bb = ba
	cQ = a9
	h = cP
	goto ak
aQ:
	cO = l2
	goto aR
al:
	fl = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(l2+h<<3))) = fl
	cR = 8
	U = bb + cR
	a1 = cQ - cR
	G = c
	a2 = h + 1
	goto ae
am:
	base.MemoryCopy(m, d, l2, X)
	goto an
ao:
	bd = a0 + L
	y = bc
	J = cT
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(y))) = fm
	be = 3
	fn = *(*int64)(unsafe.Add(a, uint32(T+(J^536870910)<<(uint(be)%32))))
	*(*int64)(unsafe.Add(a, uint32(y+8))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(T+(J^536870909)<<(uint(be)%32))))
	*(*int64)(unsafe.Add(a, uint32(y+16))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(T+(J^536870908)<<(uint(be)%32))))
	*(*int64)(unsafe.Add(a, uint32(y+24))) = fp
	cU = 32
	bf = J + 4
	if I&-4 != bf {
		bd = bd - cU
		y = y + cU
		J = bf
		goto aS
	}
	if cS == 0 {
		goto ar
	}
	cV = bf
	goto ap
as:
	if uint32(I) < 33 {
		f = bc
		k = I
		goto f
	}
	d = bc
	c = I
	N = aH
	az = 0
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ea = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | ea
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | ea
	m.StepsLeft = b - 1
	Fn197(m, 8389257, e+16, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if base.B2i32(uint32(h) <= uint32(c))|base.B2i32(uint32(c) < uint32(c)) != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	d8 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | d8
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | d8
	m.StepsLeft = b - 1
	Fn197(m, 8389105, e+16, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	eB = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = int32(uint32(c4) >> 1)
	*(*int32)(unsafe.Add(a, uint32(t))) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+8)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+9)))
	m.StepsLeft = b - 1
	Fn535(m, t, 25335236, eC, eD, eE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if uint32(k) <= 7 {
		goto aU
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	eI = base.B2i32(uint32(bj) < uint32(bk))
	if uint32(bj) < uint32(bk) {
		goto aV
	}
	c8 = 16
aW:
	Z = f + c8
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = 24
	da = int32(uint32(eJ) >> (uint(c9) % 32))
	eK = *(*int32)(unsafe.Add(a, uint32(f)))
	db = int32(uint32(eK) >> (uint(c9) % 32))
	bl = f + base.B2i32(uint32(da) < uint32(db))<<3
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+3)))
	eL = base.B2i32(uint32(aa) < uint32(ab))
	if uint32(aa) < uint32(ab) {
		goto aX
	}
	dc = bl
aY:
	fu = *(*int64)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fu
	ac = f + base.B2i32(uint32(db) <= uint32(da))<<3
	if uint32(bj) < uint32(bk) {
		goto aZ
	}
	dd = 24
a0:
	bm = f + dd
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+3)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	eM = base.B2i32(uint32(ad) < uint32(ae))
	if uint32(ad) < uint32(ae) {
		goto a1
	}
	de = bm
a2:
	fv = *(*int64)(unsafe.Add(a, uint32(de)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = fv
	if uint32(aa) < uint32(ab) {
		goto a3
	}
	df = Z
a4:
	if uint32(ad) < uint32(ae) {
		goto a5
	}
	af = df
a6:
	if uint32(ad) < uint32(ae) {
		goto a7
	}
	dg = ac
a8:
	if uint32(aa) < uint32(ab) {
		goto a9
	}
	ag = dg
ba:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+3)))
	eN = base.B2i32(uint32(bn) < uint32(bo))
	if uint32(bn) < uint32(bo) {
		goto bb
	}
	dh = ag
bc:
	fw = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fw
	if uint32(bn) < uint32(bo) {
		goto bd
	}
	di = af
be:
	fx = *(*int64)(unsafe.Add(a, uint32(di)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = fx
	dj = q << 3
	ah = l2 + dj
	r = dj + f
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+27)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+19)))
	eO = base.B2i32(uint32(bp) < uint32(bq))
	if uint32(bp) < uint32(bq) {
		goto bf
	}
	dk = 16
bg:
	ai = r + dk
	eP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dl = 24
	dm = int32(uint32(eP) >> (uint(dl) % 32))
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	dn = int32(uint32(eQ) >> (uint(dl) % 32))
	br = r + base.B2i32(uint32(dm) < uint32(dn))<<3
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+3)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(br)+3)))
	eR = base.B2i32(uint32(aj) < uint32(ak))
	if uint32(aj) < uint32(ak) {
		goto bh
	}
	do = br
bi:
	fy = *(*int64)(unsafe.Add(a, uint32(do)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = fy
	if uint32(bp) < uint32(bq) {
		goto bj
	}
	dp = 24
bk:
	bs = r + dp
	al = r + base.B2i32(uint32(dn) <= uint32(dm))<<3
	if uint32(aj) < uint32(ak) {
		goto bl
	}
	dq = ai
bm:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+3)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(al)+3)))
	eS = base.B2i32(uint32(am) < uint32(an))
	if uint32(am) < uint32(an) {
		goto bn
	}
	ao = dq
bo:
	if uint32(am) < uint32(an) {
		goto bp
	}
	dr = al
bq:
	if uint32(aj) < uint32(ak) {
		goto br
	}
	ap = dr
bs:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+3)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+3)))
	eT = base.B2i32(uint32(bt) < uint32(bu))
	if uint32(bt) < uint32(bu) {
		goto bt
	}
	ds = ap
bu:
	fz = *(*int64)(unsafe.Add(a, uint32(ds)))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = fz
	if uint32(bt) < uint32(bu) {
		goto bv
	}
	dt = ao
bw:
	fA = *(*int64)(unsafe.Add(a, uint32(dt)))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = fA
	if uint32(am) < uint32(an) {
		goto bx
	}
	du = bs
by:
	fB = *(*int64)(unsafe.Add(a, uint32(du)))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = fB
	s = 4
	goto g
aU:
	fs = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fs
	c7 = q << 3
	ft = *(*int64)(unsafe.Add(a, uint32(c7+f)))
	*(*int64)(unsafe.Add(a, uint32(l2+c7))) = ft
	s = 1
	goto g
aV:
	c8 = 24
	goto aW
aX:
	dc = Z
	goto aY
aZ:
	dd = 16
	goto a0
a1:
	de = ac
	goto a2
a3:
	df = ac
	goto a4
a5:
	af = bm
	goto a6
a7:
	dg = Z
	goto a8
a9:
	ag = bl
	goto ba
bb:
	dh = af
	goto bc
bd:
	di = ag
	goto be
bf:
	dk = 24
	goto bg
bh:
	do = ai
	goto bi
bj:
	dp = 16
	goto bk
bl:
	dq = al
	goto bm
bn:
	ao = bs
	goto bo
bp:
	dr = ai
	goto bq
br:
	ap = br
	goto bs
bt:
	ds = ao
	goto bu
bv:
	dt = ap
	goto bw
bx:
	du = al
	goto by
G:
	bv = s << 3
	bw = s
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = bw << 3
	dz = l2 + dy
	bJ = *(*int64)(unsafe.Add(a, uint32(dy+f)))
	*(*int64)(unsafe.Add(a, uint32(dz))) = bJ
	dA = int32(uint32(base.I32_wrap_i64(bJ)) >> 24)
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(dz-5))))
	if uint32(dA) < uint32(eU) {
		goto bA
	}
bB:
	dE = bw + 1
	if dE != q {
		bv = bv + 8
		bw = dE
		goto bz
	}
	goto H
bA:
	aq = bv
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = l2 + aq
	dB = 8
	fC = *(*int64)(unsafe.Add(a, uint32(bx-dB)))
	*(*int64)(unsafe.Add(a, uint32(bx))) = fC
	if aq == dB {
		dD = l2
		goto bD
	}
	dC = aq - 8
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bx-13))))
	if uint32(dA) < uint32(eV) {
		aq = dC
		goto bC
	}
	dD = l2 + dC
bD:
	*(*int64)(unsafe.Add(a, uint32(dD))) = bJ
	goto bB
I:
	by = s << 3
	bz = s
	bA = K
	bB = 8
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = bz << 3
	dI = K + dH
	bK = *(*int64)(unsafe.Add(a, uint32(dH+(dF+f))))
	*(*int64)(unsafe.Add(a, uint32(dI))) = bK
	dJ = int32(uint32(base.I32_wrap_i64(bK)) >> 24)
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(dI-5))))
	if uint32(dJ) < uint32(eW) {
		goto bF
	}
bG:
	dN = 8
	dO = bz + 1
	if dO != dG {
		bz = dO
		bA = bA + dN
		bB = bB - dN
		goto bE
	}
	goto J
bF:
	bC = bA
	bD = bB
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = bC + by
	fD = *(*int64)(unsafe.Add(a, uint32(bE-8)))
	*(*int64)(unsafe.Add(a, uint32(bE))) = fD
	if bD == by {
		dM = K
		goto bI
	}
	dK = 8
	dL = bC - dK
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bE-13))))
	if uint32(dJ) < uint32(eX) {
		bC = dL
		bD = bD + dK
		goto bH
	}
	dM = dL + by
bI:
	*(*int64)(unsafe.Add(a, uint32(dM))) = bK
	goto bG
L:
	dT = as
	goto M
N:
	dV = at
	goto O
P:
	dW = -8
	goto Q
R:
	dY = -8
	goto S
T:
	e4 = base.B2i32(uint32(u) < uint32(ay))
	if uint32(u) < uint32(ay) {
		goto bJ
	}
	d4 = ax
bK:
	fG = *(*int64)(unsafe.Add(a, uint32(d4)))
	*(*int64)(unsafe.Add(a, uint32(d2))) = fG
	d5 = 3
	d6 = ax + base.B2i32(uint32(ay) <= uint32(u))<<(uint(d5)%32)
	d7 = u + e4<<(uint(d5)%32)
	goto U
bJ:
	d4 = u
	goto bK
}
func Fn460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aq, bo, h, l, ar, as, at, au, av, n, aw, q, r, c, bp, o int32
	var i, d, D, ax, bq, ay, E, F, G, az, aA, aB, aC, H, I, aD int32
	var aE, aF, aG, e, s, aH, J, aI, K, L, N, aJ, aK, O, aL, aM int32
	var aN, P, Q, t, R, aO, aP, aQ, j, aR, aS, aT, S, aU, aV, u int32
	var aW, T, U, aX, p, V, v, br, W, X, f, g, w, aY, k, aZ int32
	var a0, a1, bs, Y, a2, Z, aa, a3, x, y, z, ab, bt, a4, ac, bu int32
	var ad, bv, a5, ae, A, a6, af, a7, a8, a9, ag, ah, bw, ba, ai, bx int32
	var aj, by, bb, bc, ak, al, B, am, an, bd, be, ao, bf, bg, bh, C int32
	var ap, bi, bj int32
	var bk, bl, bm, bn, bz, bA, bB, bC, bD, bE, bF, bG int64
	_ = bp
	aq = 0
	bo = m.G0
	h = bo - 336
	m.G0 = h
	bk = 4611686018427387904
	bl = base.I64_extend_i32_u(l1)
	bm = base.I64_div_u_s(bk, bl)
	if 4097 <= uint32(l1) {
		goto j
	}
	at = 64
	au = l1 - int32(uint32(l1)>>1)
	if uint32(at) <= uint32(au) {
		goto k
	}
	av = au
l:
	n = av
m:
	bn = bm + base.I64_extend_i32_u(base.B2i32(bm*bl != bk))
	aw = l0 + 16
	q = 1
	r = aq
	c = aq
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = base.B2i32(uint32(c) < uint32(l1))
	if uint32(c) < uint32(l1) {
		goto o
	}
	T = 1
	U = 0
p:
	if uint32(r) < 2 {
		bg = q
		bh = r
		goto c
	}
	aX = c << 3
	p = q
	V = r
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = V - 1
	br = int32(*(*uint8)(unsafe.Add(b, uint32(v+(h+270)))))
	if uint32(br) < uint32(U) {
		bg = p
		bh = V
		goto c
	}
	W = *(*int32)(unsafe.Add(b, uint32(h+4+v<<2)))
	X = 1
	f = int32(uint32(W) >> (uint(X) % 32))
	g = int32(uint32(p) >> (uint(X) % 32))
	w = f + g
	aY = 0
	if base.B2i32(uint32(w) <= uint32(l3))&base.B2i32((p|W)&X == aY) == aY {
		goto r
	}
	ao = w << 1
s:
	bf = 1
	if uint32(bf) < uint32(v) {
		p = ao
		V = v
		goto q
	}
	C = bf
	ap = ao
t:
	*(*uint8)(unsafe.Add(b, uint32(h+270+C))) = uint8(U)
	*(*int32)(unsafe.Add(b, uint32(h+4+C<<2))) = ap
	if uint32(c) < uint32(l1) {
		goto u
	}
	if ap&1 == 0 {
		goto v
	}
w:
	m.G0 = h + 336
	m.StepsLeft = a
	return
j:
	l = 1
	ar = base.I32_clz(l1|l) ^ 31
	as = int32(uint32(ar)>>(uint(l)%32)) + ar&l
	n = int32(uint32(int32(int64(l<<(uint(as)%32))+int64(int32(uint32(l1)>>(uint(as)%32))))) >> (uint(l) % 32))
	goto m
k:
	av = at
	goto l
o:
	o = c << 3
	i = l0 + o
	d = l1 - c
	if uint32(d) < uint32(n) {
		goto d
	}
	if uint32(d) < 2 {
		goto x
	}
	D = *(*int32)(unsafe.Add(b, uint32(i)+8))
	ax = 24
	bq = *(*int32)(unsafe.Add(b, uint32(i)))
	ay = base.B2i32(uint32(int32(uint32(D)>>(uint(ax)%32))) < uint32(int32(uint32(bq)>>(uint(ax)%32))))
	if ay == 0 {
		goto y
	}
	if d == 2 {
		goto z
	}
	H = 2
	I = o + aw
	aD = D
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = 24
	aF = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(int32(uint32(aD)>>(uint(aE)%32))) <= uint32(int32(uint32(aF)>>(uint(aE)%32))) {
		e = H
		goto e
	}
	aG = H + 1
	if d != aG {
		H = aG
		I = I + 8
		aD = aF
		goto A
	}
B:
	e = d
e:
	if uint32(e) < uint32(n) {
		goto d
	}
	if ay == 0 {
		j = e
		goto a
	}
	s = int32(uint32(e) >> 1)
	if s == 0 {
		j = e
		goto a
	}
	aH = e << 3
	J = i + aH
	aI = 0
	if s == 1 {
		Q = e
		t = aI
		R = J
		goto f
	}
	K = aI
	L = l0
	N = l0 + aH
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = 8
	aK = o + N - aJ
	bz = *(*int64)(unsafe.Add(b, uint32(aK)))
	O = L + o
	bA = *(*int64)(unsafe.Add(b, uint32(O)))
	*(*int64)(unsafe.Add(b, uint32(aK))) = bA
	*(*int64)(unsafe.Add(b, uint32(O))) = bz
	aL = O + aJ
	bB = *(*int64)(unsafe.Add(b, uint32(aL)))
	aM = J + (K^536870910)<<3
	bC = *(*int64)(unsafe.Add(b, uint32(aM)))
	*(*int64)(unsafe.Add(b, uint32(aL))) = bC
	*(*int64)(unsafe.Add(b, uint32(aM))) = bB
	aN = 16
	P = K + 2
	if s&2147483646 != P {
		K = P
		L = L + aN
		N = N - aN
		goto C
	}
	if s&1 == 0 {
		j = e
		goto a
	}
	Q = e
	t = P
	R = J
f:
	aO = 3
	aP = i + t<<(uint(aO)%32)
	bD = *(*int64)(unsafe.Add(b, uint32(aP)))
	aQ = R + (t^-1)<<(uint(aO)%32)
	bE = *(*int64)(unsafe.Add(b, uint32(aQ)))
	*(*int64)(unsafe.Add(b, uint32(aP))) = bE
	*(*int64)(unsafe.Add(b, uint32(aQ))) = bD
	j = Q
a:
	aR = 1
	u = j<<(uint(aR)%32) | aR
g:
	aW = 1
	T = u
	U = base.I32_wrap_i64(base.I64_clz(bn*base.I64_extend_i32_u(c<<1+int32(uint32(u)>>(uint(aW)%32))) ^ (base.I64_extend_i32_u(c-int32(uint32(q)>>(uint(aW)%32)))+base.I64_extend_i32_u(c))*bn))
	goto p
d:
	if uint32(d) < uint32(n) {
		goto D
	}
	aS = n
E:
	if l4 == 0 {
		u = aS << 1
		goto g
	}
	aT = 32
	if uint32(aT) <= uint32(d) {
		goto F
	}
	S = d
G:
	aU = 0
	m.StepsLeft = a - 1
	Fn461(m, i, S, l2, l3, aU, aU)
	b = m.M
	a = m.StepsLeft
	aV = 1
	u = S<<(uint(aV)%32) | aV
	goto g
x:
	j = d
	goto a
z:
	Q = 2
	t = 0
	R = i + 16
	goto f
y:
	E = 2
	if d == E {
		j = E
		goto a
	}
	F = E
	G = o + aw
	az = D
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = 24
	aB = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(int32(uint32(aB)>>(uint(aA)%32))) < uint32(int32(uint32(az)>>(uint(aA)%32))) {
		e = F
		goto e
	}
	aC = F + 1
	if d != aC {
		F = aC
		G = G + 8
		az = aB
		goto H
	}
	goto B
D:
	aS = d
	goto E
F:
	S = aT
	goto G
c:
	C = bh
	ap = bg
	goto t
h:
	if p&1 == 0 {
		goto I
	}
J:
	a1 = 0
	if base.B2i32(g == a1)|base.B2i32(f == a1) != 0 {
		goto b
	}
	bs = base.B2i32(uint32(g) < uint32(f))
	if uint32(g) < uint32(f) {
		goto K
	}
	Y = f
L:
	if uint32(l3) < uint32(Y) {
		goto b
	}
	a2 = 3
	Z = k + f<<(uint(a2)%32)
	aa = Y << (uint(a2) % 32)
	if aa != 0 {
		goto M
	}
N:
	x = l2 + aa
	if bs == 0 {
		goto O
	}
	af = l0 - 8 + aX
	a7 = x
	a8 = Z
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = 8
	ag = a8 - a9
	ah = a7 - a9
	bw = *(*int32)(unsafe.Add(b, uint32(ah)))
	ba = 24
	ai = int32(uint32(bw) >> (uint(ba) % 32))
	bx = *(*int32)(unsafe.Add(b, uint32(ag)))
	aj = int32(uint32(bx) >> (uint(ba) % 32))
	by = base.B2i32(uint32(ai) < uint32(aj))
	if uint32(ai) < uint32(aj) {
		goto Q
	}
	bb = ah
R:
	bG = *(*int64)(unsafe.Add(b, uint32(bb)))
	*(*int64)(unsafe.Add(b, uint32(af))) = bG
	bc = 3
	ak = ah + by<<(uint(bc)%32)
	al = ag + base.B2i32(uint32(aj) <= uint32(ai))<<(uint(bc)%32)
	if al == k {
		goto S
	}
	if l2 != ak {
		af = af - 8
		a7 = ak
		a8 = al
		goto P
	}
S:
	B = l2
	am = ak
	an = al
i:
	bd = am - B
	if bd == 0 {
		goto b
	}
	base.MemoryCopy(m, an, B, bd)
b:
	be = 1
	ao = w<<(uint(be)%32) | be
	goto s
T:
	aZ = 1
	m.StepsLeft = a - 1
	Fn461(m, k, f, l2, l3, base.I32_clz(f|aZ)<<(uint(aZ)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto h
r:
	k = l0 + (c-w)<<3
	if W&1 == 0 {
		goto T
	}
	goto h
I:
	a0 = 1
	m.StepsLeft = a - 1
	Fn461(m, k+f<<3, g, l2, l3, base.I32_clz(g|a0)<<(uint(a0)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto J
K:
	Y = g
	goto L
M:
	if uint32(g) < uint32(f) {
		goto U
	}
	a3 = k
V:
	base.MemoryCopy(m, l2, a3, aa)
	goto N
U:
	a3 = Z
	goto V
O:
	y = l2
	z = Z
	ab = k
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = *(*int32)(unsafe.Add(b, uint32(z)))
	a4 = 24
	ac = int32(uint32(bt) >> (uint(a4) % 32))
	bu = *(*int32)(unsafe.Add(b, uint32(y)))
	ad = int32(uint32(bu) >> (uint(a4) % 32))
	bv = base.B2i32(uint32(ac) < uint32(ad))
	if uint32(ac) < uint32(ad) {
		goto X
	}
	a5 = y
Y:
	bF = *(*int64)(unsafe.Add(b, uint32(a5)))
	*(*int64)(unsafe.Add(b, uint32(ab))) = bF
	ae = ab + 8
	A = y + base.B2i32(uint32(ad) <= uint32(ac))<<3
	if A == x {
		B = A
		am = x
		an = ae
		goto i
	}
	a6 = z + bv<<3
	if a6 != l0+aX {
		y = A
		z = a6
		ab = ae
		goto W
	}
	B = A
	am = x
	an = ae
	goto i
X:
	a5 = z
	goto Y
Q:
	bb = ag
	goto R
u:
	bi = 1
	q = T
	r = C + bi
	c = int32(uint32(T)>>(uint(bi)%32)) + c
	goto n
v:
	bj = 1
	m.StepsLeft = a - 1
	Fn461(m, l0, l1, l2, l3, base.I32_clz(l1|bj)<<(uint(bj)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto w
}
func Fn461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eb, A, L, d, c, N, az, O, v, w, B, aA, aB, ec, ed, ee int32
	var aC, aD, aE, ef, aF, bL, eg, bM, bN, eh, bO, bP, bQ, ei, aG, bR int32
	var ej, bS, bT, ek, bU, bV, bW, l, aH, el, bX, bY, em, aI, P, Q int32
	var aJ, C, aK, bZ, b0, b1, n, i, D, aL, b2, en, b3, b4, b5, eo int32
	var b6, b7, b8, ep, b9, ca, aM, cb, eq, cc, cd, aN, R, aO, aP, ce int32
	var cf, S, cg, aQ, aR, ch, er, ci, cj, aS, aT, ck, g, cl, cm, E int32
	var aU, cn, co, x, F, aV, aW, cp, aX, cq, cr, aY, aZ, cs, ct, cu int32
	var a0, T, U, a1, G, a2, cv, cw, cx, o, j, H, a3, cy, es, cz int32
	var cA, cB, et, cC, cD, cE, eu, cF, cG, a4, cH, ev, cI, cJ, a5, V int32
	var a6, a7, cK, cL, W, cM, a8, a9, cN, ew, cO, cP, ba, bb, cQ, h int32
	var cR, X, I, cS, bc, cT, bd, y, J, be, cU, bf, cV, cW, bg, bh int32
	var cX, cY, cZ, bi, ex, e, ey, p, c0, ez, c1, Y, c2, eA, t, z int32
	var c3, c4, eB, eC, c5, eD, eE, eF, c6, eG, eH, f, k, q, c7, bj int32
	var bk, eI, c8, Z, eJ, c9, da, eK, db, bl, aa, ab, eL, dc, ac, dd int32
	var bm, ad, ae, eM, de, df, af, dg, ag, bn, bo, eN, dh, di, dj, ah int32
	var r, bp, bq, eO, dk, ai, eP, dl, dm, eQ, dn, br, aj, ak, eR, do int32
	var dp, bs, al, dq, am, an, eS, ao, dr, ap, bt, bu, eT, ds, dt, du int32
	var dv, dw, dx, s, bv, bw, dy, dz, dA, eU, aq, bx, dB, dC, eV, dD int32
	var dE, dF, K, dG, by, bz, bA, bB, dH, dI, dJ, eW, bC, bD, bE, dK int32
	var dL, eX, dM, dN, dO, dP, dQ, dR, ar, as, at, au, bF, bG, eY, dS int32
	var bH, eZ, bI, e0, dT, e1, dU, av, e2, aw, e3, dV, dW, dX, dY, dZ int32
	var d0, u, ax, d1, d2, d3, ay, e4, d4, d5, d6, d7 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	var fl, fm, fn, fo, fp, fq, d8, d9, ea, fr, fs, ft, fu, fv, fw, fx int64
	var fy, fz, fA, fB, bJ, fC, bK, fD, fE, fF, fG int64
	_, _, _, _, _, _, _, _, _ = eI, eL, eM, eN, eO, eR, eS, eT, e3
	eb = m.G0
	A = eb - 16
	m.G0 = A
	if uint32(l1) < 33 {
		goto h
	}
	L = l2 - 8
	d = l0
	c = l1
	N = l4
	az = l5
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto i
	}
	O = int32(uint32(c) >> 3)
	v = d + O*56
	w = d + O<<5
	if 64 <= uint32(c) {
		goto j
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = 24
	bR = int32(uint32(ei) >> (uint(aG) % 32))
	ej = *(*int32)(unsafe.Add(a, uint32(w)))
	bS = int32(uint32(ej) >> (uint(aG) % 32))
	bT = base.B2i32(uint32(bR) < uint32(bS))
	ek = *(*int32)(unsafe.Add(a, uint32(v)))
	bU = int32(uint32(ek) >> (uint(aG) % 32))
	if bT^base.B2i32(uint32(bS) < uint32(bU)) != 0 {
		goto k
	}
	bV = w
l:
	if bT^base.B2i32(uint32(bR) < uint32(bU)) != 0 {
		goto m
	}
	bW = bV
n:
	l = bW
o:
	aH = N - 1
	el = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = el
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bX
	bY = int32(uint32(l-d) >> 3)
	if az != 0 {
		goto p
	}
q:
	if uint32(l3) < uint32(c) {
		goto c
	}
	aI = c << 3
	P = l2 + aI
	Q = d
	aJ = P
	C = bY
	aK = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = C - 3
	if uint32(bZ) <= uint32(C) {
		goto s
	}
	b0 = 0
t:
	b1 = d + b0<<3
	if uint32(Q) < uint32(b1) {
		goto u
	}
	R = Q
	aO = aJ
	aP = aK
v:
	ce = d + C<<3
	if uint32(R) < uint32(ce) {
		goto w
	}
	aT = R
	ck = aO
	g = aP
x:
	if c != C {
		goto y
	}
	E = g << 3
	if E != 0 {
		goto z
	}
A:
	aU = c - g
	if c == g {
		goto d
	}
	cn = aU & 3
	co = 0
	if uint32(g-c) <= 4294967292 {
		goto B
	}
	cq = co
C:
	cr = cq << 3
	aY = L + (aI - cr)
	aZ = d + cr + E
	cs = cn
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = ff
	ct = 8
	cu = cs - 1
	if cu != 0 {
		aY = aY - ct
		aZ = aZ + ct
		cs = cu
		goto D
	}
d:
	if g == 0 {
		goto e
	}
	if uint32(c) < uint32(g) {
		goto E
	}
	m.StepsLeft = b - 1
	Fn461(m, d+E, aU, l2, l3, aH, A+8)
	a = m.M
	b = m.StepsLeft
	if 33 <= uint32(g) {
		c = g
		N = aH
		goto b
	}
	f = d
	k = g
f:
	if uint32(k) < 2 {
		goto a
	}
	q = int32(uint32(k) >> 1)
	if uint32(k) <= 15 {
		goto F
	}
	dv = 3
	dw = l2 + k<<(uint(dv)%32)
	m.StepsLeft = b - 1
	Fn427(m, f, l2, dw)
	a = m.M
	b = m.StepsLeft
	dx = q << (uint(dv) % 32)
	m.StepsLeft = b - 1
	Fn427(m, f+dx, l2+dx, dw - -64)
	a = m.M
	b = m.StepsLeft
	s = 8
g:
	if uint32(s) < uint32(q) {
		goto G
	}
H:
	dF = q << 3
	K = l2 + dF
	dG = k - q
	if uint32(s) < uint32(dG) {
		goto I
	}
J:
	dP = 8
	dQ = k<<3 - dP
	dR = q
	ar = l2
	as = K
	at = K - dP
	au = l2 + dQ
	bF = f
	bG = dQ + f
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = *(*int32)(unsafe.Add(a, uint32(as)))
	dS = 24
	bH = int32(uint32(eY) >> (uint(dS) % 32))
	eZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	bI = int32(uint32(eZ) >> (uint(dS) % 32))
	e0 = base.B2i32(uint32(bH) < uint32(bI))
	if uint32(bH) < uint32(bI) {
		goto L
	}
	dT = ar
M:
	fE = *(*int64)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(bF))) = fE
	e1 = *(*int32)(unsafe.Add(a, uint32(au)))
	dU = 24
	av = int32(uint32(e1) >> (uint(dU) % 32))
	e2 = *(*int32)(unsafe.Add(a, uint32(at)))
	aw = int32(uint32(e2) >> (uint(dU) % 32))
	e3 = base.B2i32(uint32(av) < uint32(aw))
	if uint32(av) < uint32(aw) {
		goto N
	}
	dV = au
O:
	fF = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(bG))) = fF
	if uint32(av) < uint32(aw) {
		goto P
	}
	dW = 0
Q:
	dX = at + dW
	if uint32(aw) <= uint32(av) {
		goto R
	}
	dY = 0
S:
	dZ = au + dY
	d0 = 3
	u = ar + base.B2i32(uint32(bI) <= uint32(bH))<<(uint(d0)%32)
	ax = as + e0<<(uint(d0)%32)
	d1 = 8
	d2 = bF + d1
	d3 = dR - 1
	if d3 != 0 {
		dR = d3
		ar = u
		as = ax
		at = dX
		au = dZ
		bF = d2
		bG = bG - d1
		goto K
	}
	ay = dX + 8
	if k&1 != 0 {
		goto T
	}
	d6 = ax
	d7 = u
U:
	if base.B2i32(d7 == ay)&base.B2i32(d6 == dZ+8) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn197(m, 21521804, 153, 21521880)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = A + 16
	m.StepsLeft = b
	return
h:
	f = l0
	k = l1
	goto f
c:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ey = m.G0
	p = ey - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 25338864
	c0 = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(c0)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 25335920
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	ez = m.G0
	c1 = 16
	Y = ez - c1
	m.G0 = Y
	c2 = p + 20
	fr = *(*int64)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = c2
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = fr
	eA = m.G0
	t = eA - c1
	m.G0 = t
	z = Y + 4
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if c4&c0 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = z
	eF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+8)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+9)))
	m.StepsLeft = b - 1
	Fn535(m, t, 25335264, eF, eG, eH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bi = 25335936
	ex = m.G0
	e = ex - 32
	m.G0 = e
	if uint32(h) <= uint32(c) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	d9 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | d9
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | d9
	m.StepsLeft = b - 1
	Fn197(m, 8389200, e+16, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn460(m, d, c, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	if 8 <= uint32(O) {
		goto Y
	}
	aC = d
	aD = w
	aE = v
Z:
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	aF = 24
	bL = int32(uint32(ef) >> (uint(aF) % 32))
	eg = *(*int32)(unsafe.Add(a, uint32(aD)))
	bM = int32(uint32(eg) >> (uint(aF) % 32))
	bN = base.B2i32(uint32(bL) < uint32(bM))
	eh = *(*int32)(unsafe.Add(a, uint32(aE)))
	bO = int32(uint32(eh) >> (uint(aF) % 32))
	if bN^base.B2i32(uint32(bM) < uint32(bO)) != 0 {
		goto aa
	}
	bP = aD
ab:
	if bN^base.B2i32(uint32(bL) < uint32(bO)) != 0 {
		goto ac
	}
	bQ = bP
ad:
	l = bQ
	goto o
Y:
	B = int32(uint32(O) >> 3)
	aA = B << 5
	aB = B * 56
	m.StepsLeft = b - 1
	ec = Fn426(m, d, d+aA, d+aB, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ed = Fn426(m, w, w+aA, w+aB, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ee = Fn426(m, v, v+aA, v+aB, B)
	a = m.M
	b = m.StepsLeft
	aC = ec
	aD = ed
	aE = ee
	goto Z
aa:
	bP = aE
	goto ab
ac:
	bQ = aC
	goto ad
k:
	bV = v
	goto l
m:
	bW = d
	goto n
e:
	if uint32(l3) < uint32(c) {
		goto c
	}
	a0 = c << 3
	T = l2 + a0
	U = d
	a1 = T
	G = bY
	a2 = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = G - 3
	if uint32(cv) <= uint32(G) {
		goto af
	}
	cw = 0
ag:
	cx = d + cw<<3
	if uint32(U) < uint32(cx) {
		goto ah
	}
	V = U
	a6 = a1
	a7 = a2
ai:
	cK = d + G<<3
	if uint32(V) < uint32(cK) {
		goto aj
	}
	bb = V
	cQ = a6
	h = a7
ak:
	if c != G {
		goto al
	}
	X = h << 3
	if X != 0 {
		goto am
	}
an:
	if c == h {
		goto a
	}
	I = c - h
	cS = I & 3
	bc = d + X
	cT = 0
	if uint32(h-c) <= 4294967292 {
		goto ao
	}
	cV = cT
ap:
	cW = cV << 3
	bg = L - cW + a0
	bh = d + cW + X
	cX = cS
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = fq
	cY = 8
	cZ = cX - 1
	if cZ != 0 {
		bg = bg - cY
		bh = bh + cY
		cX = cZ
		goto aq
	}
ar:
	if uint32(h) <= uint32(c) {
		goto as
	}
	goto W
p:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(az)+3)))
	if uint32(int32(uint32(bX)>>24)) <= uint32(em) {
		goto e
	}
	goto q
s:
	b0 = bZ
	goto t
u:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	i = Q
	D = aJ
	aL = aK
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	en = base.B2i32(uint32(b2) < uint32(n))
	if uint32(b2) < uint32(n) {
		goto au
	}
	b3 = D - 8
av:
	e5 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(aL<<3+b3))) = e5
	b4 = aL + en
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(i+11))))
	eo = base.B2i32(uint32(b5) < uint32(n))
	if uint32(b5) < uint32(n) {
		goto aw
	}
	b6 = D - 16
ax:
	e6 = *(*int64)(unsafe.Add(a, uint32(i+8)))
	*(*int64)(unsafe.Add(a, uint32(b4<<3+b6))) = e6
	b7 = b4 + eo
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+19))))
	ep = base.B2i32(uint32(b8) < uint32(n))
	if uint32(b8) < uint32(n) {
		goto ay
	}
	b9 = D - 24
az:
	e7 = *(*int64)(unsafe.Add(a, uint32(i+16)))
	*(*int64)(unsafe.Add(a, uint32(b7<<3+b9))) = e7
	ca = b7 + ep
	aM = D - 32
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(i+27))))
	eq = base.B2i32(uint32(cb) < uint32(n))
	if uint32(cb) < uint32(n) {
		goto aA
	}
	cc = aM
aB:
	e8 = *(*int64)(unsafe.Add(a, uint32(i+24)))
	*(*int64)(unsafe.Add(a, uint32(ca<<3+cc))) = e8
	cd = ca + eq
	aN = i + 32
	if uint32(aN) < uint32(b1) {
		i = aN
		D = aM
		aL = cd
		goto at
	}
	R = aN
	aO = aM
	aP = cd
	goto v
au:
	b3 = l2
	goto av
aw:
	b6 = l2
	goto ax
ay:
	b9 = l2
	goto az
aA:
	cc = l2
	goto aB
w:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	S = R
	cg = aO
	aQ = aP
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = cg - 8
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(S)+3)))
	er = base.B2i32(uint32(ch) < uint32(cf))
	if uint32(ch) < uint32(cf) {
		goto aD
	}
	ci = aR
aE:
	e9 = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(aQ<<3+ci))) = e9
	cj = aQ + er
	aS = S + 8
	if uint32(aS) < uint32(ce) {
		S = aS
		cg = aR
		aQ = cj
		goto aC
	}
	aT = aS
	ck = aR
	g = cj
	goto x
aD:
	ci = l2
	goto aE
y:
	cl = 8
	cm = ck - cl
	fa = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(cm+g<<3))) = fa
	Q = aT + cl
	aJ = cm
	C = c
	aK = g
	goto r
z:
	base.MemoryCopy(m, d, l2, E)
	goto A
B:
	x = d + E
	F = co
	aV = L + aI
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(x))) = fb
	aW = 3
	fc = *(*int64)(unsafe.Add(a, uint32(P+(F^536870910)<<(uint(aW)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+8))) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(P+(F^536870909)<<(uint(aW)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+16))) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(P+(F^536870908)<<(uint(aW)%32))))
	*(*int64)(unsafe.Add(a, uint32(x+24))) = fe
	cp = 32
	aX = F + 4
	if aU&-4 != aX {
		x = x + cp
		F = aX
		aV = aV - cp
		goto aF
	}
	if cn == 0 {
		goto d
	}
	cq = aX
	goto C
af:
	cw = cv
	goto ag
ah:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	j = U
	H = a1
	a3 = a2
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	es = base.B2i32(uint32(cy) <= uint32(o))
	if uint32(cy) <= uint32(o) {
		goto aH
	}
	cz = H - 8
aI:
	fg = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(a3<<3+cz))) = fg
	cA = es + a3
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j+11))))
	et = base.B2i32(uint32(cB) <= uint32(o))
	if uint32(cB) <= uint32(o) {
		goto aJ
	}
	cC = H - 16
aK:
	fh = *(*int64)(unsafe.Add(a, uint32(j+8)))
	*(*int64)(unsafe.Add(a, uint32(cA<<3+cC))) = fh
	cD = cA + et
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(j+19))))
	eu = base.B2i32(uint32(cE) <= uint32(o))
	if uint32(cE) <= uint32(o) {
		goto aL
	}
	cF = H - 24
aM:
	fi = *(*int64)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(cD<<3+cF))) = fi
	cG = cD + eu
	a4 = H - 32
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(j+27))))
	ev = base.B2i32(uint32(cH) <= uint32(o))
	if uint32(cH) <= uint32(o) {
		goto aN
	}
	cI = a4
aO:
	fj = *(*int64)(unsafe.Add(a, uint32(j+24)))
	*(*int64)(unsafe.Add(a, uint32(cG<<3+cI))) = fj
	cJ = cG + ev
	a5 = j + 32
	if uint32(a5) < uint32(cx) {
		j = a5
		H = a4
		a3 = cJ
		goto aG
	}
	V = a5
	a6 = a4
	a7 = cJ
	goto ai
aH:
	cz = l2
	goto aI
aJ:
	cC = l2
	goto aK
aL:
	cF = l2
	goto aM
aN:
	cI = l2
	goto aO
aj:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	W = V
	cM = a6
	a8 = a7
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = cM - 8
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(W)+3)))
	ew = base.B2i32(uint32(cN) <= uint32(cL))
	if uint32(cN) <= uint32(cL) {
		goto aQ
	}
	cO = a9
aR:
	fk = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(a8<<3+cO))) = fk
	cP = ew + a8
	ba = W + 8
	if uint32(ba) < uint32(cK) {
		W = ba
		cM = a9
		a8 = cP
		goto aP
	}
	bb = ba
	cQ = a9
	h = cP
	goto ak
aQ:
	cO = l2
	goto aR
al:
	fl = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(l2+h<<3))) = fl
	cR = 8
	U = bb + cR
	a1 = cQ - cR
	G = c
	a2 = h + 1
	goto ae
am:
	base.MemoryCopy(m, d, l2, X)
	goto an
ao:
	bd = a0 + L
	y = bc
	J = cT
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(y))) = fm
	be = 3
	fn = *(*int64)(unsafe.Add(a, uint32(T+(J^536870910)<<(uint(be)%32))))
	*(*int64)(unsafe.Add(a, uint32(y+8))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(T+(J^536870909)<<(uint(be)%32))))
	*(*int64)(unsafe.Add(a, uint32(y+16))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(T+(J^536870908)<<(uint(be)%32))))
	*(*int64)(unsafe.Add(a, uint32(y+24))) = fp
	cU = 32
	bf = J + 4
	if I&-4 != bf {
		bd = bd - cU
		y = y + cU
		J = bf
		goto aS
	}
	if cS == 0 {
		goto ar
	}
	cV = bf
	goto ap
as:
	if uint32(I) < 33 {
		f = bc
		k = I
		goto f
	}
	d = bc
	c = I
	N = aH
	az = 0
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ea = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | ea
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | ea
	m.StepsLeft = b - 1
	Fn197(m, 8389257, e+16, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if base.B2i32(uint32(h) <= uint32(c))|base.B2i32(uint32(c) < uint32(c)) != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	d8 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | d8
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | d8
	m.StepsLeft = b - 1
	Fn197(m, 8389105, e+16, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	eB = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = int32(uint32(c4) >> 1)
	*(*int32)(unsafe.Add(a, uint32(t))) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+8)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+9)))
	m.StepsLeft = b - 1
	Fn535(m, t, 25335236, eC, eD, eE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if uint32(k) <= 7 {
		goto aU
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	eI = base.B2i32(uint32(bj) < uint32(bk))
	if uint32(bj) < uint32(bk) {
		goto aV
	}
	c8 = 16
aW:
	Z = f + c8
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = 24
	da = int32(uint32(eJ) >> (uint(c9) % 32))
	eK = *(*int32)(unsafe.Add(a, uint32(f)))
	db = int32(uint32(eK) >> (uint(c9) % 32))
	bl = f + base.B2i32(uint32(da) < uint32(db))<<3
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+3)))
	eL = base.B2i32(uint32(aa) < uint32(ab))
	if uint32(aa) < uint32(ab) {
		goto aX
	}
	dc = bl
aY:
	fu = *(*int64)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fu
	ac = f + base.B2i32(uint32(db) <= uint32(da))<<3
	if uint32(bj) < uint32(bk) {
		goto aZ
	}
	dd = 24
a0:
	bm = f + dd
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+3)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	eM = base.B2i32(uint32(ad) < uint32(ae))
	if uint32(ad) < uint32(ae) {
		goto a1
	}
	de = bm
a2:
	fv = *(*int64)(unsafe.Add(a, uint32(de)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = fv
	if uint32(aa) < uint32(ab) {
		goto a3
	}
	df = Z
a4:
	if uint32(ad) < uint32(ae) {
		goto a5
	}
	af = df
a6:
	if uint32(ad) < uint32(ae) {
		goto a7
	}
	dg = ac
a8:
	if uint32(aa) < uint32(ab) {
		goto a9
	}
	ag = dg
ba:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+3)))
	eN = base.B2i32(uint32(bn) < uint32(bo))
	if uint32(bn) < uint32(bo) {
		goto bb
	}
	dh = ag
bc:
	fw = *(*int64)(unsafe.Add(a, uint32(dh)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fw
	if uint32(bn) < uint32(bo) {
		goto bd
	}
	di = af
be:
	fx = *(*int64)(unsafe.Add(a, uint32(di)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = fx
	dj = q << 3
	ah = l2 + dj
	r = dj + f
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+27)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+19)))
	eO = base.B2i32(uint32(bp) < uint32(bq))
	if uint32(bp) < uint32(bq) {
		goto bf
	}
	dk = 16
bg:
	ai = r + dk
	eP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dl = 24
	dm = int32(uint32(eP) >> (uint(dl) % 32))
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	dn = int32(uint32(eQ) >> (uint(dl) % 32))
	br = r + base.B2i32(uint32(dm) < uint32(dn))<<3
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+3)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(br)+3)))
	eR = base.B2i32(uint32(aj) < uint32(ak))
	if uint32(aj) < uint32(ak) {
		goto bh
	}
	do = br
bi:
	fy = *(*int64)(unsafe.Add(a, uint32(do)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = fy
	if uint32(bp) < uint32(bq) {
		goto bj
	}
	dp = 24
bk:
	bs = r + dp
	al = r + base.B2i32(uint32(dn) <= uint32(dm))<<3
	if uint32(aj) < uint32(ak) {
		goto bl
	}
	dq = ai
bm:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+3)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(al)+3)))
	eS = base.B2i32(uint32(am) < uint32(an))
	if uint32(am) < uint32(an) {
		goto bn
	}
	ao = dq
bo:
	if uint32(am) < uint32(an) {
		goto bp
	}
	dr = al
bq:
	if uint32(aj) < uint32(ak) {
		goto br
	}
	ap = dr
bs:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+3)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+3)))
	eT = base.B2i32(uint32(bt) < uint32(bu))
	if uint32(bt) < uint32(bu) {
		goto bt
	}
	ds = ap
bu:
	fz = *(*int64)(unsafe.Add(a, uint32(ds)))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = fz
	if uint32(bt) < uint32(bu) {
		goto bv
	}
	dt = ao
bw:
	fA = *(*int64)(unsafe.Add(a, uint32(dt)))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = fA
	if uint32(am) < uint32(an) {
		goto bx
	}
	du = bs
by:
	fB = *(*int64)(unsafe.Add(a, uint32(du)))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = fB
	s = 4
	goto g
aU:
	fs = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fs
	c7 = q << 3
	ft = *(*int64)(unsafe.Add(a, uint32(c7+f)))
	*(*int64)(unsafe.Add(a, uint32(l2+c7))) = ft
	s = 1
	goto g
aV:
	c8 = 24
	goto aW
aX:
	dc = Z
	goto aY
aZ:
	dd = 16
	goto a0
a1:
	de = ac
	goto a2
a3:
	df = ac
	goto a4
a5:
	af = bm
	goto a6
a7:
	dg = Z
	goto a8
a9:
	ag = bl
	goto ba
bb:
	dh = af
	goto bc
bd:
	di = ag
	goto be
bf:
	dk = 24
	goto bg
bh:
	do = ai
	goto bi
bj:
	dp = 16
	goto bk
bl:
	dq = al
	goto bm
bn:
	ao = bs
	goto bo
bp:
	dr = ai
	goto bq
br:
	ap = br
	goto bs
bt:
	ds = ao
	goto bu
bv:
	dt = ap
	goto bw
bx:
	du = al
	goto by
G:
	bv = s << 3
	bw = s
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = bw << 3
	dz = l2 + dy
	bJ = *(*int64)(unsafe.Add(a, uint32(dy+f)))
	*(*int64)(unsafe.Add(a, uint32(dz))) = bJ
	dA = int32(uint32(base.I32_wrap_i64(bJ)) >> 24)
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(dz-5))))
	if uint32(dA) < uint32(eU) {
		goto bA
	}
bB:
	dE = bw + 1
	if dE != q {
		bv = bv + 8
		bw = dE
		goto bz
	}
	goto H
bA:
	aq = bv
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = l2 + aq
	dB = 8
	fC = *(*int64)(unsafe.Add(a, uint32(bx-dB)))
	*(*int64)(unsafe.Add(a, uint32(bx))) = fC
	if aq == dB {
		dD = l2
		goto bD
	}
	dC = aq - 8
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bx-13))))
	if uint32(dA) < uint32(eV) {
		aq = dC
		goto bC
	}
	dD = l2 + dC
bD:
	*(*int64)(unsafe.Add(a, uint32(dD))) = bJ
	goto bB
I:
	by = s << 3
	bz = s
	bA = K
	bB = 8
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = bz << 3
	dI = K + dH
	bK = *(*int64)(unsafe.Add(a, uint32(dH+(dF+f))))
	*(*int64)(unsafe.Add(a, uint32(dI))) = bK
	dJ = int32(uint32(base.I32_wrap_i64(bK)) >> 24)
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(dI-5))))
	if uint32(dJ) < uint32(eW) {
		goto bF
	}
bG:
	dN = 8
	dO = bz + 1
	if dO != dG {
		bz = dO
		bA = bA + dN
		bB = bB - dN
		goto bE
	}
	goto J
bF:
	bC = bA
	bD = bB
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = bC + by
	fD = *(*int64)(unsafe.Add(a, uint32(bE-8)))
	*(*int64)(unsafe.Add(a, uint32(bE))) = fD
	if bD == by {
		dM = K
		goto bI
	}
	dK = 8
	dL = bC - dK
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bE-13))))
	if uint32(dJ) < uint32(eX) {
		bC = dL
		bD = bD + dK
		goto bH
	}
	dM = dL + by
bI:
	*(*int64)(unsafe.Add(a, uint32(dM))) = bK
	goto bG
L:
	dT = as
	goto M
N:
	dV = at
	goto O
P:
	dW = -8
	goto Q
R:
	dY = -8
	goto S
T:
	e4 = base.B2i32(uint32(u) < uint32(ay))
	if uint32(u) < uint32(ay) {
		goto bJ
	}
	d4 = ax
bK:
	fG = *(*int64)(unsafe.Add(a, uint32(d4)))
	*(*int64)(unsafe.Add(a, uint32(d2))) = fG
	d5 = 3
	d6 = ax + base.B2i32(uint32(ay) <= uint32(u))<<(uint(d5)%32)
	d7 = u + e4<<(uint(d5)%32)
	goto U
bJ:
	d4 = u
	goto bK
}
func Fn1417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bj, hK, c, c3, c4, c5, o, c6, c7, c8, c9, hL, da, hM, hN, hO int32
	var db, hP, dc, hQ, dd, bk, hR, hS, hT, hU, hV, hW, hX, aH, bl, aa int32
	var bm, de, s, df, hY, dg, bn, hZ, h0, h1, h2, h3, h4, h5, aI, bo int32
	var ab, bp, dh, di, dj, h6, dk, bq, h7, h8, h9, ia, ib, ic, id, aJ int32
	var br, ar, bs, dl, as, dm, ie, ig, ih, ii, j, ij, dn, ik, il, im int32
	var do, in, io, ip, iq, bt, dp, H, dq, aK, ir, is, dr, ds, dt, du int32
	var dv, it, iu, iv, dw, iw, ix, iy, iz, iA, dx, dy, iB, aL, iC, x int32
	var bu, dz, dA, iD, t, dB, I, J, dC, dD, dE, iE, iF, dF, bv, iG int32
	var iH, iI, dG, dH, dI, dJ, iJ, dK, iK, iL, iM, aM, iN, iO, iP, dL int32
	var dM, f, dN, g, dO, iQ, iR, iS, bw, dP, dQ, iT, iU, iV, iW, iX int32
	var iY, dR, iZ, i0, y, dS, i1, i2, i3, i4, i5, bx, dT, i6, i7, i8 int32
	var by, i9, ja, aN, h, dU, aO, jb, jc, dV, bz, dW, dX, dY, jd, je int32
	var jf, jg, jh, ji, dZ, jj, jk, z, d0, jl, jm, jn, jo, jp, bA, d1 int32
	var jq, jr, js, bB, jt, ju, jv, bC, jw, A, jx, jy, jz, jA, d2, d3 int32
	var jB, d4, d5, bD, B, jC, jD, bE, jE, jF, jG, d6, d7, jH, bF, jI int32
	var jJ, jK, d8, aP, jL, d9, bG, ea, bH, eb, bI, ec, jM, ed, ee, ef int32
	var eg, u, jN, K, jO, jP, jQ, jR, jS, jT, jU, eh, jV, jW, jX, jY int32
	var jZ, bJ, j0, j1, ei, i, ej, at, j2, j3, ek, bK, el, bL, em, en int32
	var j4, j5, j6, j7, j8, j9, eo, ka, kb, C, ep, kc, kd, ke, kf, kg int32
	var bM, eq, kh, ki, kj, bN, kk, kl, aQ, au, er, av, aR, km, bO, kn int32
	var ko, kp, kq, kr, ks, kt, ku, kv, kw, k, es, ac, et, kx, ky, eu int32
	var bP, bQ, bR, ev, kz, kA, kB, kC, kD, aS, kE, kF, kG, kH, ew, ex int32
	var ey, kI, kJ, ez, bS, eA, ad, kK, aT, bT, eB, kL, ae, L, aU, eC int32
	var bU, kM, kN, kO, kP, kQ, kR, kS, kT, kU, eD, bV, eE, aw, kV, kW int32
	var eF, kX, bW, eG, bX, eH, kY, aV, kZ, eI, l, af, eJ, bY, ag, eK int32
	var k0, k1, eL, bZ, b0, b1, eM, k2, k3, k4, k5, k6, k7, ah, ai, k8 int32
	var D, k9, la, lb, lc, eN, eO, ld, eP, eQ, b2, E, le, lf, b3, lg int32
	var lh, li, eR, eS, lj, b4, lk, ll, lm, eT, aW, ln, eU, b5, eV, b6 int32
	var eW, b7, eX, lo, eY, eZ, e0, e1, v, lp, N, lq, lr, ls, lt, lu int32
	var lv, lw, e2, lx, ly, lz, lA, lB, b8, lC, lD, e3, ax, aj, lE, lF int32
	var F, lG, lH, lI, lJ, e4, e5, lK, e6, e7, b9, G, lL, lM, ca, lN int32
	var lO, lP, e8, e9, lQ, cb, lR, lS, lT, fa, aX, lU, fb, cc, fc, cd int32
	var fd, ce, fe, lV, ff, fg, fh, fi, w, lW, O, lX, lY, lZ, l3, l4 int32
	var l5, l6, fj, l7, l8, l9, ma, mb, cf, mc, md, ak, fk, n, cg, me int32
	var mf, e, fl, mg, d, fm, ay, fn, mh, fo, fp, aY, fq, fr, fs, ft int32
	var fu, fv, p, ch, fw, fx, fy, aZ, fz, fA, q, fB, fC, az, fD, fE int32
	var mi, mj, mk, fF, ml, mm, mn, mo, fG, ci, mp, aA, fH, fI, a0, fJ int32
	var a1, cj, fK, fL, ck, mq, fM, fN, fO, fP, a2, cl, cm, mr, fQ, fR int32
	var fS, fT, aB, cn, ms, mt, mu, mv, fU, co, fV, cp, fW, fX, cq, cr int32
	var fY, fZ, a3, mw, f0, f1, f2, f3, r, f4, f5, aC, f6, f7, mx, my int32
	var mz, f8, mA, mB, mC, mD, f9, cs, mE, aD, ga, gb, a4, gc, a5, ct int32
	var gd, ge, cu, mF, gf, gg, gh, gi, a6, cv, cw, mG, gj, gk, gl, gm int32
	var aE, cx, mH, mI, cy, a7, a8, gn, mJ, aF, cz, gp, mK, mL, gq, gr int32
	var gs, gt, gu, a9, gv, gw, gx, cA, gy, gz, gA, cB, gB, cC, cD, gC int32
	var mM, gD, mN, mO, gE, gF, gG, mP, mQ, gH, gI, mR, cE, gJ, gK, mS int32
	var gL, gM, gN, gO, gP, ba, gQ, gR, gS, cF, gT, gU, gV, cG, gW, cH int32
	var cI, gX, mT, gY, W, al, am, mU, cJ, an, ao, gZ, mV, g0, bb, g1 int32
	var mW, cK, g2, mX, g3, g4, g5, mY, cL, g6, mZ, g7, g8, m0, m1, m2 int32
	var m3, m4, g9, m5, X, m6, P, cM, m7, m8, Q, cN, m9, na, nb, R int32
	var cO, nc, nd, S, cP, ne, nf, T, cQ, ng, cR, nh, ni, nj, nk, ha int32
	var hb, hc, nl, nm, hd, he, Y, hf, bc, bd, nn, hg, cS, cT, hh, no int32
	var np, hi, nq, nr, hj, ap, cU, hk, U, hl, ns, be, cV, hm, nt, aq int32
	var V, bf, hn, cW, nu, nv, nw, nx, ny, nz, nA, nB, nC, ho, cX, hp int32
	var aG, nD, nE, hq, nF, bg, hr, nG, hs, ht, nH, nI, nJ, nK, nL, Z int32
	var cY, nM, nN, nO, nP, hu, hv, hw, hx, hy, hz int32
	var nQ, hA, hB, hC, hD, hE, hF, cZ, c0, c1, nR, nS, hG, nT, hH, nU int64
	var nV, nW, nX, c2, nY, bh, hI, nZ, hJ, n0, n1, n2, bi, n3 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ie, i0, i9, jk, jt, jx, jy, jz, jL, jV, j0, kb, kk, k9, la, lb
	_, _, _, _, _, _, _, _, _, _, _, _ = ln, lx, lC, lG, lH, lI, lU, l7, mc, np, nK, nL
	bj = 0
	hK = m.G0
	c = hK - 128
	m.G0 = c
	nQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nQ != -506806140923 {
		goto ar
	}
	c3 = l2 + 16
	if l1 != 0 {
		goto as
	}
	c4 = 8637704
at:
	m.StepsLeft = b - 1
	c5 = Fn5153(m, l0, c4, 1)
	a = m.M
	b = m.StepsLeft
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c7 = c + 60
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c6
	if c5 != 0 {
		goto au
	}
	hu = c6
	hv = c
	hw = bj
	hx = o
av:
	*(*int32)(unsafe.Add(a, uint32(hx))) = hu
	hy = hv
	hz = hw
aw:
	m.G0 = hy + 128
	m.StepsLeft = b
	return hz
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8395782
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, c, 1)
	a = m.M
	b = m.StepsLeft
	hy = c
	hz = bj
	goto aw
as:
	c4 = c3
	goto at
au:
	c8 = c + 48
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(c3+l1<<3)))
	hL = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c7
	da = c + 56
	if c9 != hL {
		goto ax
	}
ay:
	db = 0
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	dc = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if dc == db {
		goto az
	}
	aa = dc
aA:
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(aa))) = hP
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aa + 16
	bm = aa
aB:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bm
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25361576
	s = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = de
	if bm == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	df = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if df != 0 {
		ab = df
		goto I
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dg = 0
	bn = 32
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ+172)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+112))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+968))
	if h2 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3511(m, hY+832)
	a = m.M
	b = m.StepsLeft
	switch dg {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
t:
	nM = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	nN = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(Z)+60))
	nP = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	hu = nP
	hv = Z
	hw = cY
	hx = nO
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c9
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = c8
	m.StepsLeft = b - 1
	hM = Fn6852(m, l0, c+120, 80, da)
	a = m.M
	b = m.StepsLeft
	hN = *(*int32)(unsafe.Add(a, uint32(c)+112))
	hO = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hO
	if hM == 0 {
		Z = c
		cY = bj
		goto t
	}
	goto ay
az:
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dd = 0
	bk = 20
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR+172)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+112))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+968))
	if hU != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3511(m, hQ+832)
	a = m.M
	b = m.StepsLeft
	switch dd {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	if bl == 0 {
		bm = db
		goto aB
	}
	aa = bl
	goto aA
J:
	goto aJ
u:
	bl = 0
	goto J
v:
	if aH != 0 {
		bl = aH
		goto J
	}
	if l0 == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto u
aG:
	m.StepsLeft = b - 1
	hX = Fn1061(m, bk)
	a = m.M
	b = m.StepsLeft
	aH = hX
	goto v
aI:
	m.StepsLeft = b - 1
	hW = Fn1064(m, dd, bk)
	a = m.M
	b = m.StepsLeft
	aH = hW
	goto v
aH:
	m.StepsLeft = b - 1
	hV = Fn1063(m, bk, 1)
	a = m.M
	b = m.StepsLeft
	aH = hV
	goto v
K:
	*(*int32)(unsafe.Add(a, uint32(ap)+32)) = 25361576
	*(*int32)(unsafe.Add(a, uint32(hj))) = hk
	U = *(*int32)(unsafe.Add(a, uint32(ap)+44))
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+44)) = hl
	if U == hl {
		Z = ap
		cY = cU
		goto t
	}
	ns = m.G0
	be = ns - 16
	m.G0 = be
	cV = *(*int32)(unsafe.Add(a, uint32(U)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if hm != 0 {
		goto aK
	}
	bg = cV
aL:
	hr = 0
	if base.B2i32(bg == hr)|base.B2i32(bg == U+16) == hr {
		goto aM
	}
aN:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	m.G0 = be + 16
	Z = ap
	cY = cU
	goto t
aC:
	hj = s
	ap = c
	cU = 0
	hk = de
	goto K
L:
	dh = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bp
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25361596
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dh
	if bp == 0 {
		goto aO
	}
	di = 0
	m.StepsLeft = b - 1
	dj = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if dj == di {
		goto aP
	}
	ar = dj
aQ:
	*(*int64)(unsafe.Add(a, uint32(ar)+4)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(ar))) = ar + 12
	bs = ar
aR:
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 25361804
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = dl
	as = 0
	if bs != 0 {
		goto aS
	}
	ez = s
	bS = as
	eA = dl
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 25361804
	*(*int32)(unsafe.Add(a, uint32(ez))) = eA
	ad = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	if ad != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = o
	eG = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = eG
	bX = 0
	if bS == bX {
		ha = eG
		hb = bX
		hc = o
		goto aW
	}
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = eH
	kY = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(kY)
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 0
	m.StepsLeft = b - 1
	aV = Fn6851(m, l0, 25361904, da, c+112)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aV
	kZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = kZ
	if aV == eH {
		cR = bX
		goto M
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(aV+16))) = base.I64_extend_i32_u(eI) | -498216206336
	l = *(*int32)(unsafe.Add(a, uint32(eI&-1048576)))
	if l != 0 {
		goto aX
	}
aY:
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ai = ah & -1048576
	k8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if k8 != 0 {
		goto aZ
	}
	D = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	k9 = 48
	la = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+48))))
	lb = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(D)+48)), base.Ui32(int32(20))))
	lc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+48))))
	eN = *(*int32)(unsafe.Add(a, uint32(D)+60))
	if uint32(lc) < uint32(eN) {
		goto a0
	}
	eO = *(*int32)(unsafe.Add(a, uint32(D)))
	ld = *(*int32)(unsafe.Add(a, uint32(eO)+968))
	if ld != 0 {
		goto a1
	}
	eP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+48))))
	eQ = *(*int32)(unsafe.Add(a, uint32(D)+68))
	if eQ == -1 {
		goto a2
	}
	b2 = eQ
a3:
	if uint32(eP) < uint32(b2) {
		goto a4
	}
	E = eO + 832
	le = 5
	lf = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(lf+172)))
	lg = *(*int32)(unsafe.Add(a, uint32(b3)+112))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+968))
	if lh != 0 {
		goto w
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	eR = 0
	*(*uint16)(unsafe.Add(a, uint32(E)+2349)) = uint16(eR)
	eS = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+2348)) = uint8(eS)
	*(*uint8)(unsafe.Add(a, uint32(E)+2351)) = uint8(eR)
	*(*int64)(unsafe.Add(a, uint32(E)+2340)) = base.I64_extend_i32_u(eP) | base.I64_extend_i32_u(b2)<<32
	if li == eS {
		goto a5
	}
	lz = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+2316)) = uint8(lz)
	lA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+3196))))
	if lA != 99 {
		goto w
	}
a6:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(E)+3196)), uint32(le))
	lB = *(*int32)(unsafe.Add(a, uint32(E)))
	b8 = *(*int32)(unsafe.Add(a, uint32(lB)+68))
	lC = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(b8)+1260)), base.Ui32(int32(2))))
	lD = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b8)+1276)), uint32(lD))
	m.StepsLeft = b - 1
	Fn7353(m, b8)
	a = m.M
	b = m.StepsLeft
w:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ax = e3
	aj = e3 & -1048576
p:
	*(*int64)(unsafe.Add(a, uint32(ah+32))) = base.I64_extend_i32_u(k7)
	lE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	lF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if lF != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	lG = 48
	lH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)+48))))
	lI = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(F)+48)), base.Ui32(int32(32))))
	lJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)+48))))
	e4 = *(*int32)(unsafe.Add(a, uint32(F)+60))
	if uint32(lJ) < uint32(e4) {
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(F)))
	lK = *(*int32)(unsafe.Add(a, uint32(e5)+968))
	if lK != 0 {
		goto b
	}
	e6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)+48))))
	e7 = *(*int32)(unsafe.Add(a, uint32(F)+68))
	if e7 == -1 {
		goto a7
	}
	b9 = e7
a8:
	if uint32(e6) < uint32(b9) {
		goto b
	}
	G = e5 + 832
	lL = 5
	lM = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(lM+172)))
	lN = *(*int32)(unsafe.Add(a, uint32(ca)+112))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+968))
	if lO != 0 {
		goto b
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	e8 = 0
	*(*uint16)(unsafe.Add(a, uint32(G)+2349)) = uint16(e8)
	e9 = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+2348)) = uint8(e9)
	*(*uint8)(unsafe.Add(a, uint32(G)+2351)) = uint8(e8)
	*(*int64)(unsafe.Add(a, uint32(G)+2340)) = base.I64_extend_i32_u(e6) | base.I64_extend_i32_u(b9)<<32
	if lP == e9 {
		goto a9
	}
	l9 = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+2316)) = uint8(l9)
	ma = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+3196))))
	if ma != 99 {
		goto b
	}
ba:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(G)+3196)), uint32(lL))
	mb = *(*int32)(unsafe.Add(a, uint32(G)))
	cf = *(*int32)(unsafe.Add(a, uint32(mb)+68))
	mc = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cf)+1260)), base.Ui32(int32(2))))
	md = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cf)+1276)), uint32(md))
	m.StepsLeft = b - 1
	Fn7353(m, cf)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(ax+24))) = base.I64_extend_i32_u(lE)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	fk = *(*int32)(unsafe.Add(a, uint32(ak)+2304))
	if fk == 0 {
		goto bb
	}
	e = fk
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = c + 108
	fl = 0
	mg = m.G0
	d = mg - 32
	m.G0 = d
	fm = c + 112
	ay = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(ay)))
	if fn != 0 {
		goto bd
	}
	fs = e + 16
	ft = -2
	fu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if fu == 0 {
		aF = ft
		cz = fs
		goto N
	}
	fv = fu
	p = ft
	ch = fs
be:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	fx = int32(uint32(p) >> (uint(fw) % 32))
	fy = 2
	aZ = fv + fx<<(uint(fy)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	fz = aZ + int32(1)<<(uint(32-fw)%32)<<(uint(fy)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if fA == 0 {
		goto bf
	}
	if fA&-2 != p {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if q != fB {
		goto bg
	}
bh:
	nW = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bi = nW
O:
	a7 = base.I32_wrap_i64(int64(uint64(bi) >> 32))
	a8 = base.I32_wrap_i64(bi)
	if a8 != 0 {
		goto bi
	}
bj:
	if uint32(p) <= 1 {
		goto bk
	}
	if a8 != 0 {
		goto bl
	}
	aF = p
	cz = ch
N:
	gp = 1
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	m.StepsLeft = b - 1
	mL = Fn3454(m, e, gp<<(uint(32-mK)%32), gp)
	a = m.M
	b = m.StepsLeft
	if mL == 2 {
		goto bm
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	gr = 32 - gq
	gs = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gt = int32(uint32(aF) >> (uint(gq) % 32))
	gu = 2
	a9 = gs + gt<<(uint(gu)%32)
	gv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if uint32(gv) < uint32(gu) {
		goto bn
	}
	gx = -1
	cA = 1
	gy = gt
	gz = a9
	gA = gv
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = 1
	*(*int32)(unsafe.Add(a, uint32(gz))) = gA | cB
	gB = *(*int32)(unsafe.Add(a, uint32(cz)))
	cC = int32(int64(gx<<(uint(gr)%32))^int64(gx)) & (cA + gy)
	cD = gB + cC<<2
	gC = *(*int32)(unsafe.Add(a, uint32(cD)))
	if uint32(cB) < uint32(gC) {
		cA = cA + cB
		gy = cC
		gz = cD
		gA = gC
		goto bo
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	gD = 2
	W = gB + int32(1)<<(uint(32-mM)%32)<<(uint(gD)%32) + cC<<(uint(gD)%32)
	al = cD
	am = aF
k:
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	mU = *(*int32)(unsafe.Add(a, uint32(fm)))
	cJ = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cJ
	if cJ == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(cJ&-1048576)))
	if an == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = W
	ao = an + 128
	gZ = d + 24
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(an)+273)))
	if mV != 1 {
		goto e
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	bb = *(*int32)(unsafe.Add(a, uint32(an)+256))
	g1 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if g1 != 0 {
		goto bp
	}
bq:
	g5 = *(*int32)(unsafe.Add(a, uint32(bb)+84))
	if g5 != 0 {
		goto br
	}
bs:
	m0 = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	if m0 != 0 {
		goto bt
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(ao)+28)) = 0
	m2 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(ao)+28)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	m4 = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	if uint32(m3) < uint32(m4) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, an, 20)
	a = m.M
	b = m.StepsLeft
e:
	g9 = 1
	m5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = m5 + g9
	X = g9
f:
	m.G0 = d + 32
	if X == 0 {
		goto P
	}
	na = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(na+56))) = -515396075519
	n3 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+108)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = n3 | -498216206336
	cR = 1
M:
	nh = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ni = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(nh))) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(c)+72))
	nk = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ha = nk
	hb = cR
	hc = nj
aW:
	*(*int32)(unsafe.Add(a, uint32(hc))) = ha
	nl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hd = nl
	he = nm
	Y = c
	hf = hb
bv:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 25361596
	*(*int32)(unsafe.Add(a, uint32(hd))) = he
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = 0
	if bc != 0 {
		goto bw
	}
bx:
	nq = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	nr = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	hj = nq
	ap = Y
	cU = hf
	hk = nr
	goto K
I:
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 27
	*(*int32)(unsafe.Add(a, uint32(ab))) = l0 | 1
	bp = ab
	goto L
by:
	if bo != 0 {
		ab = bo
		goto I
	}
	bp = 0
	goto L
Q:
	goto by
s:
	bo = 0
	goto Q
x:
	if aI != 0 {
		bo = aI
		goto Q
	}
	if l0 == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto s
aD:
	m.StepsLeft = b - 1
	h5 = Fn1061(m, bn)
	a = m.M
	b = m.StepsLeft
	aI = h5
	goto x
aF:
	m.StepsLeft = b - 1
	h4 = Fn1064(m, dg, bn)
	a = m.M
	b = m.StepsLeft
	aI = h4
	goto x
aE:
	m.StepsLeft = b - 1
	h3 = Fn1063(m, bn, 1)
	a = m.M
	b = m.StepsLeft
	aI = h3
	goto x
aO:
	hd = s
	he = dh
	Y = c
	hf = 0
	goto bv
aP:
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dk = 0
	bq = 16
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7+172)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+112))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+968))
	if ia != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn3511(m, h6+832)
	a = m.M
	b = m.StepsLeft
	switch dk {
	case 0:
		goto bz
	case 1:
		goto bA
	case 2:
		goto bB
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	if br == 0 {
		bs = di
		goto aR
	}
	ar = br
	goto aQ
R:
	goto bC
y:
	br = 0
	goto R
z:
	if aJ != 0 {
		br = aJ
		goto R
	}
	if l0 == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto y
bz:
	m.StepsLeft = b - 1
	id = Fn1061(m, bq)
	a = m.M
	b = m.StepsLeft
	aJ = id
	goto z
bB:
	m.StepsLeft = b - 1
	ic = Fn1064(m, dk, bq)
	a = m.M
	b = m.StepsLeft
	aJ = ic
	goto z
bA:
	m.StepsLeft = b - 1
	ib = Fn1063(m, bq, 1)
	a = m.M
	b = m.StepsLeft
	aJ = ib
	goto z
P:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	cR = 0
	goto M
bD:
	*(*int32)(unsafe.Add(a, uint32(ak)+2304)) = 0
	goto P
bE:
	nf = m.G0
	T = nf - 1056
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 8579281
	cQ = T + 32
	m.StepsLeft = b - 1
	Fn3720(m, cQ, 8452071, T+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(T))) = cQ
	ng = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, ng, 8631474, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = cQ
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	nd = m.G0
	S = nd - 1056
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 8579281
	cP = S + 32
	m.StepsLeft = b - 1
	Fn3720(m, cP, 8452071, S+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(S))) = cP
	ne = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, ne, 8631474, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = cP
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	nb = m.G0
	R = nb - 1056
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 8579281
	cO = R + 32
	m.StepsLeft = b - 1
	Fn3720(m, cO, 8452071, R+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(R))) = cO
	nc = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, nc, 8631474, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = cO
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	dm = 0
	ie = 8637760
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[3])))
	ii = m.G0
	j = ii - 32
	m.G0 = j
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j + 12
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = dm
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ij
	dn = *(*int32)(unsafe.Add(a, _consts[4]))
	if dn == dm {
		goto bH
	}
	io = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ip = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	iq = Fn5881(m, l0, 25515592, io, dn, ip, 0)
	a = m.M
	b = m.StepsLeft
	bt = iq
bI:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bt
	if bt != 0 {
		goto S
	}
	aK = 0
T:
	ir = *(*int32)(unsafe.Add(a, uint32(j)+12))
	is = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(ir))) = is
	m.G0 = j + 32
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aK
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ds = c + 100
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = dr
	if aK != 0 {
		goto bJ
	}
	ew = as
	ex = dr
	ey = o
bK:
	*(*int32)(unsafe.Add(a, uint32(ey))) = ex
	kI = *(*int32)(unsafe.Add(a, uint32(c)+120))
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	ez = kJ
	bS = ew
	eA = kI
	goto aT
S:
	dp = 0
	m.StepsLeft = b - 1
	H = Fn3237(m, l0, 1, 1, j+20)
	a = m.M
	b = m.StepsLeft
	if H == dp {
		aK = dp
		goto T
	}
	hA = base.I64_extend_i32_u(int32(8))
	*(*int64)(unsafe.Add(a, uint32(H+16))) = hA | -541165879296
	if base.B2i32(hA&96 == 0) == 0 {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(668))
	m.StepsLeft = b - 1
	Fn1206(m, H, 1, j+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(H+32))) = 0
bM:
	dq = *(*int32)(unsafe.Add(a, uint32(ih+448)))
	if dq != 0 {
		goto bN
	}
bO:
	aK = H
	goto T
bH:
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	im = *(*int32)(unsafe.Add(a, uint32(il+56)))
	do = *(*int32)(unsafe.Add(a, uint32(im+908)))
	if do == 0 {
		m.StepsLeft = b - 1
		in = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		bt = in
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = do
	goto S
bL:
	hB = 0
	*(*int64)(unsafe.Add(a, uint32(H+32))) = hB
	hC = int64(*(*uint32)(unsafe.Add(a, _consts[4])))
	if hC == hB {
		goto bP
	}
	hD = hC | -498216206336
bQ:
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = hD
	m.StepsLeft = b - 1
	Fn1206(m, H, 1, j+24)
	a = m.M
	b = m.StepsLeft
	goto bM
bP:
	hD = -532575944704
	goto bQ
bN:
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(dq) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, H, 3, j+24)
	a = m.M
	b = m.StepsLeft
	goto bO
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = o
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = dt
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ds
	du = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	dv = c + 96
	it = *(*int32)(unsafe.Add(a, uint32(du)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+12))
	m.StepsLeft = b - 1
	iv = m.T0[iu].(func(*base.Module, int32, int32, int32) int32)(m, du, l0, dv)
	a = m.M
	b = m.StepsLeft
	if iv == dt {
		aS = as
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if dw != 0 {
		goto bR
	}
bS:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dx
	dy = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(dy)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	iB = 25359592
	aL = c + 72
	iC = m.G0
	x = iC - 16
	m.G0 = x
	bu = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if dz == dy {
		goto bT
	}
	t = dz
bU:
	switch t {
	case 0, 9, 10, 11:
		goto bV
	case 1:
		goto bW
	case 2, 3, 4:
		I = 0
		J = t
		goto a
	case 5, 6, 7:
		goto bX
	default:
	case 13, 14, 15:
		goto bY
	case 17, 18, 19:
		goto bZ
	case 21, 22, 23:
		goto b0
	case 25, 26, 27:
		dB = t
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
r:
	kE = *(*int32)(unsafe.Add(a, uint32(c)+88))
	kF = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ew = aS
	ex = kG
	ey = kH
	goto bK
bR:
	iw = *(*int32)(unsafe.Add(a, uint32(dw+56)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	m.StepsLeft = b - 1
	iA = Fn6436(m, iz, l0, dv)
	a = m.M
	b = m.StepsLeft
	if iA == 0 {
		aS = as
		goto r
	}
	goto bS
b1:
	if f == 0 {
		aS = as
		goto r
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(f+16))) = base.I64_extend_i32_u(dN) | -498216206336
	g = *(*int32)(unsafe.Add(a, uint32(dN&-1048576)))
	if g == 0 {
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if dO != f {
		goto b2
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(g)+192))
	switch iQ {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
	}
b2:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if iT != 1 {
		goto c
	}
	iU = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if iU != 0 {
		goto c
	}
	if dO != 0 {
		goto b5
	}
b6:
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = f
	iW = *(*int32)(unsafe.Add(a, uint32(g)+172))
	iX = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(iW) < uint32(iX) {
		goto c
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+272)))
	if iY == 0 {
		goto b7
	}
b8:
	y = *(*int32)(unsafe.Add(a, uint32(g)+256))
	dS = *(*int32)(unsafe.Add(a, uint32(y)+144))
	i1 = *(*int32)(unsafe.Add(a, uint32(dS)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+968))
	if i2 == 3 {
		goto c
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(y)+204))
	if i3 != 99 {
		goto c
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y)+208)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bx = i5 - 1
	dT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if uint32(dT) <= uint32(bx) {
		goto b9
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6+bx<<2)))
	*(*int32)(unsafe.Add(a, uint32(y)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(y))) = i7 - -1048576
	i8 = *(*int32)(unsafe.Add(a, uint32(dS)))
	by = *(*int32)(unsafe.Add(a, uint32(i8)+68))
	i9 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(by)+1260)), base.Ui32(int32(1))))
	ja = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(by)+1276)), uint32(ja))
	m.StepsLeft = b - 1
	Fn7353(m, by)
	a = m.M
	b = m.StepsLeft
c:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if aN != 0 {
		goto ca
	}
	hE = -532575944704
cb:
	*(*int64)(unsafe.Add(a, uint32(f+24))) = hE
	if aN == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(aN&-1048576)))
	if h == 0 {
		goto g
	}
	dU = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if dU != f {
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if 2 <= uint32(aO) {
		goto cc
	}
	jc = *(*int32)(unsafe.Add(a, uint32(h)+196))
	dV = jc + aO
	if dV == 0 {
		goto A
	}
	bz = dV
cd:
	dW = base.B2i32(aO != 0)
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = dW
	dX = 2
	if uint32(bz) <= uint32(dX) {
		goto ce
	}
	dY = bz
cf:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = dY - dW
g:
	jv = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	bC = f & -1048576
	jw = *(*int32)(unsafe.Add(a, uint32(bC)))
	if jw != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(bC)+32))
	jx = 48
	jy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+48))))
	jz = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(A)+48)), base.Ui32(int32(16))))
	jA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+48))))
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+60))
	if uint32(jA) < uint32(d2) {
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	jB = *(*int32)(unsafe.Add(a, uint32(d3)+968))
	if jB != 0 {
		goto d
	}
	d4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+48))))
	d5 = *(*int32)(unsafe.Add(a, uint32(A)+68))
	if d5 == -1 {
		goto cg
	}
	bD = d5
ch:
	if uint32(d4) < uint32(bD) {
		goto d
	}
	B = d3 + 832
	jC = 5
	jD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(jD+172)))
	jE = *(*int32)(unsafe.Add(a, uint32(bE)+112))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+968))
	if jF != 0 {
		goto d
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	d6 = 0
	*(*uint16)(unsafe.Add(a, uint32(B)+2349)) = uint16(d6)
	d7 = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+2348)) = uint8(d7)
	*(*uint8)(unsafe.Add(a, uint32(B)+2351)) = uint8(d6)
	*(*int64)(unsafe.Add(a, uint32(B)+2340)) = base.I64_extend_i32_u(d4) | base.I64_extend_i32_u(bD)<<32
	if jG == d7 {
		goto ci
	}
	jX = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+2316)) = uint8(jX)
	jY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+3196))))
	if jY != 99 {
		goto d
	}
cj:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+3196)), uint32(jC))
	jZ = *(*int32)(unsafe.Add(a, uint32(B)))
	bJ = *(*int32)(unsafe.Add(a, uint32(jZ)+68))
	j0 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bJ)+1260)), base.Ui32(int32(2))))
	j1 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bJ)+1276)), uint32(j1))
	m.StepsLeft = b - 1
	Fn7353(m, bJ)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(f+40))) = -515396075520
	*(*int64)(unsafe.Add(a, uint32(f+32))) = base.I64_extend_i32_u(jv)
	ei = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(f+48))) = base.I64_extend_i32_u(ei) | -498216206336
	i = *(*int32)(unsafe.Add(a, uint32(ei&-1048576)))
	if i == 0 {
		goto l
	}
	ej = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if ej != f {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if 5 <= uint32(at) {
		goto ck
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(i)+196))
	ek = j3 + at
	if uint32(ek) < 4 {
		goto B
	}
	bK = ek
cl:
	el = 4
	if uint32(el) <= uint32(at) {
		goto cm
	}
	bL = at
cn:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = bL
	em = 5
	if uint32(bK) <= uint32(em) {
		goto co
	}
	en = bK
cp:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = en - bL
l:
	*(*int64)(unsafe.Add(a, uint32(f+56))) = -515396075520
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_u(f) | -498216206336
	au = 4
	er = aQ + 48
	hF = *(*int64)(unsafe.Add(a, uint32(er)))
	if uint64(hF) < 18446743571198377984 {
		goto m
	}
	av = base.I32_wrap_i64(hF)
	aR = av & -1048576
	km = *(*int32)(unsafe.Add(a, uint32(aR)))
	if km != 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aR)+32))
	kn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bO)+8))))
	if kn == 0 {
		goto m
	}
	ko = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR+int32(uint32(av)>>6)&16380-192)))))
	if int32(uint32(ko)>>(uint(int32(uint32(av)>>3))%32))&1 != 0 {
		goto m
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+16)))
	if kp == 1 {
		goto cq
	}
cr:
	ku = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(av&-4096)+4)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, ku, av, kw)
	a = m.M
	b = m.StepsLeft
m:
	cZ = *(*int64)(unsafe.Add(a, uint32(c+72)))
	*(*int64)(unsafe.Add(a, uint32(er))) = cZ
	if uint64(cZ) < 18446743571198377984 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cZ)&-1048576)))
	if k == 0 {
		goto h
	}
	es = *(*int32)(unsafe.Add(a, uint32(k)+188))
	if es != aQ {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if uint32(au) < uint32(ac) {
		goto cs
	}
	ky = *(*int32)(unsafe.Add(a, uint32(k)+196))
	eu = ky + ac
	if uint32(eu) < uint32(au) {
		goto C
	}
	bP = 5
	bQ = eu
ct:
	if uint32(au) < uint32(ac) {
		goto cu
	}
	bR = ac
cv:
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = bR
	if uint32(bP) < uint32(bQ) {
		goto cw
	}
	ev = bP
cx:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = ev - bR
cy:
	aS = f
	goto r
a:
	dC = 0
	dD = *(*int32)(unsafe.Add(a, _consts[7]))
	if dD == dC {
		bv = dC
		goto V
	}
	dE = 0
	iE = *(*int32)(unsafe.Add(a, uint32(dD)+24))
	if iE == dE {
		bv = dE
		goto V
	}
	iF = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if iF&128 != 0 {
		goto cz
	}
	dF = 1
cA:
	bv = dF
V:
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	iH = *(*int32)(unsafe.Add(a, _consts[4]))
	iI = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.StepsLeft = b - 1
	dG = Fn5881(m, l0, iB, iG, iH, I, iI)
	a = m.M
	b = m.StepsLeft
	dH = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = dG
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x + 4
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = dI
	if dG != 0 {
		goto cB
	}
	dL = dI
	dM = dH
	f = dx
cC:
	*(*int32)(unsafe.Add(a, uint32(dM))) = dL
	m.G0 = x + 16
	goto b1
bX:
	I = 2
	J = t
	goto a
U:
	I = 16
	J = dB
	goto a
bT:
	dA = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if 16 < uint32(dA) {
		dB = 25
		goto U
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+uint32(_consts[10]))))
	t = iD
	goto bU
b0:
	I = 12
	J = t
	goto a
bZ:
	I = 8
	J = t
	goto a
bW:
	I = 7
	J = t
	goto a
bY:
	I = 6
	J = t
	goto a
bV:
	I = 4
	J = t
	goto a
cz:
	dF = 2
	goto cA
cB:
	dJ = 1
	iJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if iJ != 0 {
		aM = dJ
		goto D
	}
	dK = *(*int32)(unsafe.Add(a, _consts[7]))
	if dK == 0 {
		goto W
	}
	iK = *(*int32)(unsafe.Add(a, uint32(dK)+24))
	if iK == 0 {
		goto W
	}
	iL = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if iL&16 == 0 {
		aM = dJ
		goto D
	}
W:
	if bu == 0 {
		goto cD
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	aM = iM & 1
D:
	m.StepsLeft = b - 1
	iN = Fn1633(m, l0, (J+bv)&255, aM, x+12, bu)
	a = m.M
	b = m.StepsLeft
	iO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dL = iP
	dM = iO
	f = iN
	goto cC
cD:
	aM = 0
	goto D
X:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 0
	dP = 1
	if uint32(bw) <= uint32(dP) {
		goto cE
	}
	dQ = bw
cF:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = dQ
	goto c
b3:
	iS = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bw = iS
	goto X
b4:
	iR = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bw = iR + 1
	goto X
cE:
	dQ = dP
	goto cF
b5:
	m.StepsLeft = b - 1
	iV = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if iV == 0 {
		goto bG
	}
	goto b6
b7:
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+272)) = uint8(dR)
	iZ = *(*int32)(unsafe.Add(a, uint32(g)+252))
	i0 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(iZ)+2284)), base.Ui32(dR)))
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn10874(m, bx, dT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	hE = base.I64_extend_i32_u(aN) | -498216206336
	goto cb
A:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if jd != 1 {
		goto g
	}
	je = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if je != 0 {
		goto g
	}
	if dU != 0 {
		goto cG
	}
cH:
	*(*int64)(unsafe.Add(a, uint32(h)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = f
	jg = *(*int32)(unsafe.Add(a, uint32(h)+172))
	jh = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(jg) < uint32(jh) {
		goto g
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(h)+272)))
	if ji == 0 {
		goto cI
	}
cJ:
	z = *(*int32)(unsafe.Add(a, uint32(h)+256))
	d0 = *(*int32)(unsafe.Add(a, uint32(z)+144))
	jl = *(*int32)(unsafe.Add(a, uint32(d0)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+968))
	if jm == 3 {
		goto Y
	}
	jn = *(*int32)(unsafe.Add(a, uint32(z)+204))
	if jn != 99 {
		goto Y
	}
	jo = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z)+208)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bA = jp - 1
	d1 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if uint32(d1) <= uint32(bA) {
		goto cK
	}
	jq = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(jq+bA<<2)))
	*(*int32)(unsafe.Add(a, uint32(z)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(z))) = jr - -1048576
	js = *(*int32)(unsafe.Add(a, uint32(d0)))
	bB = *(*int32)(unsafe.Add(a, uint32(js)+68))
	jt = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bB)+1260)), base.Ui32(int32(1))))
	ju = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bB)+1276)), uint32(ju))
	m.StepsLeft = b - 1
	Fn7353(m, bB)
	a = m.M
	b = m.StepsLeft
Y:
	goto g
cc:
	if aO != 2 {
		goto A
	}
	jb = *(*int32)(unsafe.Add(a, uint32(h)+196))
	bz = jb + 2
	goto cd
ce:
	dY = dX
	goto cf
cG:
	m.StepsLeft = b - 1
	jf = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if jf == 0 {
		goto bF
	}
	goto cH
cI:
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+272)) = uint8(dZ)
	jj = *(*int32)(unsafe.Add(a, uint32(h)+252))
	jk = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(jj)+2284)), base.Ui32(dZ)))
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn10874(m, bA, d1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	bD = d2
	goto ch
ci:
	jH = *(*int32)(unsafe.Add(a, uint32(B)))
	bF = *(*int32)(unsafe.Add(a, uint32(jH)+68))
	if bF != bE {
		goto Z
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bE)+112))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+968))
	if jJ&-2 == 2 {
		goto Z
	}
	jK = *(*int32)(unsafe.Add(a, uint32(bF)+112))
	d8 = 1
	*(*uint8)(unsafe.Add(a, uint32(jK)+3668)) = uint8(d8)
	aP = *(*int32)(unsafe.Add(a, uint32(bF)+112))
	jL = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aP)+4020)), base.Ui32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aP)+944))
	if d9 == 0 {
		goto aa
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aP)+940))
	ea = d9 << 2
	bH = ea - 4
	eb = 28
	if bH&eb != eb {
		goto cL
	}
	eg = bG
cM:
	if uint32(bH) < 28 {
		goto aa
	}
	u = eg
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jN = *(*int32)(unsafe.Add(a, uint32(u)))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(jN)+2316)) = uint8(K)
	jO = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*uint8)(unsafe.Add(a, uint32(jO)+2316)) = uint8(K)
	jP = *(*int32)(unsafe.Add(a, uint32(u+8)))
	*(*uint8)(unsafe.Add(a, uint32(jP)+2316)) = uint8(K)
	jQ = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*uint8)(unsafe.Add(a, uint32(jQ)+2316)) = uint8(K)
	jR = *(*int32)(unsafe.Add(a, uint32(u+16)))
	*(*uint8)(unsafe.Add(a, uint32(jR)+2316)) = uint8(K)
	jS = *(*int32)(unsafe.Add(a, uint32(u+20)))
	*(*uint8)(unsafe.Add(a, uint32(jS)+2316)) = uint8(K)
	jT = *(*int32)(unsafe.Add(a, uint32(u+24)))
	*(*uint8)(unsafe.Add(a, uint32(jT)+2316)) = uint8(K)
	jU = *(*int32)(unsafe.Add(a, uint32(u+28)))
	*(*uint8)(unsafe.Add(a, uint32(jU)+2316)) = uint8(K)
	eh = u + 32
	if eh != bG+ea {
		u = eh
		goto cN
	}
aa:
	jV = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aP)+4020)), base.Ui32(int32(1))))
	jW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+3196))))
	if jW == 99 {
		goto cj
	}
	goto d
Z:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	bI = bG
	ec = 0 - (int32(uint32(bH)>>2)+1)&7
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jM = *(*int32)(unsafe.Add(a, uint32(bI)))
	ed = 1
	*(*uint8)(unsafe.Add(a, uint32(jM)+2316)) = uint8(ed)
	ee = bI + 4
	ef = ec + ed
	if ef != 0 {
		bI = ee
		ec = ef
		goto cO
	}
	eg = ee
	goto cM
B:
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if j4 != 1 {
		goto l
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if j5 != 0 {
		goto l
	}
	if ej != 0 {
		goto cP
	}
cQ:
	*(*int64)(unsafe.Add(a, uint32(i)+192)) = 4294967300
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = f
	j7 = *(*int32)(unsafe.Add(a, uint32(i)+172))
	j8 = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(j7) < uint32(j8) {
		goto l
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+272)))
	if j9 == 0 {
		goto cR
	}
cS:
	C = *(*int32)(unsafe.Add(a, uint32(i)+256))
	ep = *(*int32)(unsafe.Add(a, uint32(C)+144))
	kc = *(*int32)(unsafe.Add(a, uint32(ep)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+968))
	if kd == 3 {
		goto ab
	}
	ke = *(*int32)(unsafe.Add(a, uint32(C)+204))
	if ke != 99 {
		goto ab
	}
	kf = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C)+208)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(C)+20))
	bM = kg - 1
	eq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if uint32(eq) <= uint32(bM) {
		goto cT
	}
	kh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ki = *(*int32)(unsafe.Add(a, uint32(kh+bM<<2)))
	*(*int32)(unsafe.Add(a, uint32(C)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(C))) = ki - -1048576
	kj = *(*int32)(unsafe.Add(a, uint32(ep)))
	bN = *(*int32)(unsafe.Add(a, uint32(kj)+68))
	kk = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bN)+1260)), base.Ui32(int32(1))))
	kl = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bN)+1276)), uint32(kl))
	m.StepsLeft = b - 1
	Fn7353(m, bN)
	a = m.M
	b = m.StepsLeft
ab:
	goto l
ck:
	if at != 5 {
		goto B
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(i)+196))
	bK = j2 + 5
	goto cl
cm:
	bL = el
	goto cn
co:
	en = em
	goto cp
cP:
	m.StepsLeft = b - 1
	j6 = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if j6 == 0 {
		goto bE
	}
	goto cQ
cR:
	eo = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+272)) = uint8(eo)
	ka = *(*int32)(unsafe.Add(a, uint32(i)+252))
	kb = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ka)+2284)), base.Ui32(eo)))
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn10874(m, bM, eq)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	kq = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+68))
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks+172)))
	if kr != kt {
		goto m
	}
	goto cr
cU:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto cy
C:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if kz != 1 {
		goto h
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aQ&-1048576)))
	if kA != 0 {
		goto h
	}
	if es != 0 {
		goto cV
	}
cW:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = au
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = aQ
	kC = *(*int32)(unsafe.Add(a, uint32(k)+172))
	kD = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(kC) < uint32(kD) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 21)
	a = m.M
	b = m.StepsLeft
	goto h
cs:
	et = 5
	if uint32(et) < uint32(ac) {
		goto C
	}
	kx = *(*int32)(unsafe.Add(a, uint32(k)+196))
	bP = et
	bQ = kx + ac
	goto ct
cu:
	bR = au
	goto cv
cw:
	ev = bQ
	goto cx
cV:
	m.StepsLeft = b - 1
	kB = Fn1126(m, k+160, k+188)
	a = m.M
	b = m.StepsLeft
	if kB == 0 {
		goto cU
	}
	goto cW
aU:
	kK = m.G0
	aT = kK - 16
	m.G0 = aT
	bT = *(*int32)(unsafe.Add(a, uint32(ad)))
	eB = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if eB != 0 {
		goto cX
	}
	bW = bT
cY:
	if ad+12 != bW {
		goto cZ
	}
c0:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	m.G0 = aT + 16
	goto aV
cX:
	kL = m.G1
	ae = bT
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(ae)))
	if L == 0 {
		goto i
	}
	aU = L & -1048576
	eC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eC == 0 {
		goto c2
	}
	aw = eC
c3:
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = ae
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+273)))
	if kV != 1 {
		goto i
	}
	kW = *(*int32)(unsafe.Add(a, uint32(aw)+156))
	if kW == ae {
		goto c4
	}
	m.StepsLeft = b - 1
	Fn1413(m, aw+128, aT+12)
	a = m.M
	b = m.StepsLeft
i:
	eF = ae + 4
	if uint32(eF) < uint32(bT+eB<<2) {
		ae = eF
		goto c1
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ad)))
	bW = kX
	goto cY
c2:
	bU = *(*int32)(unsafe.Add(a, uint32(aU)+32))
	kM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bU)+8))))
	if kM == 0 {
		goto i
	}
	kN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU+int32(uint32(L)>>6)&16380-192)))))
	if int32(uint32(kN)>>(uint(int32(uint32(L)>>3))%32))&1 != 0 {
		bV = L
		goto ac
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+16)))
	if kO == 1 {
		goto c5
	}
c6:
	kS = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(L&-4096)+4)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, kS, L, kU)
	a = m.M
	b = m.StepsLeft
	eD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if eD == 0 {
		goto i
	}
	bV = eD
ac:
	eE = *(*int32)(unsafe.Add(a, uint32(bV&-1048576)))
	if eE == 0 {
		goto i
	}
	aw = eE
	goto c3
c5:
	kP = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+68))
	kR = *(*int32)(unsafe.Add(a, uint32(kL+172)))
	if kQ != kR {
		bV = L
		goto ac
	}
	goto c6
c4:
	*(*int32)(unsafe.Add(a, uint32(aw)+156)) = 0
	goto i
cZ:
	m.StepsLeft = b - 1
	Fn1062(m, bW)
	a = m.M
	b = m.StepsLeft
	goto c0
aX:
	af = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(l)+188))
	bY = aV | af
	if eJ != bY {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if uint32(af) < uint32(ag) {
		goto c7
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(l)+196))
	eL = k1 + ag
	if uint32(eL) < uint32(af) {
		goto E
	}
	bZ = 1
	b0 = eL
c8:
	if uint32(af) < uint32(ag) {
		goto c9
	}
	b1 = ag
da:
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = b1
	if uint32(bZ) < uint32(b0) {
		goto db
	}
	eM = bZ
dc:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = eM - b1
dd:
	goto aY
E:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if k2 != 1 {
		goto F
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(bY&-1048576)))
	if k3 != 0 {
		goto F
	}
	if eJ != 0 {
		goto de
	}
df:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = bY
	k5 = *(*int32)(unsafe.Add(a, uint32(l)+172))
	k6 = *(*int32)(unsafe.Add(a, uint32(l)+184))
	if uint32(k5) < uint32(k6) {
		goto F
	}
	m.StepsLeft = b - 1
	Fn3388(m, l, 21)
	a = m.M
	b = m.StepsLeft
F:
	goto dd
c7:
	eK = 1
	if uint32(eK) < uint32(ag) {
		goto E
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(l)+196))
	bZ = eK
	b0 = k0 + ag
	goto c8
c9:
	b1 = af
	goto da
db:
	eM = b0
	goto dc
dg:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
de:
	m.StepsLeft = b - 1
	k4 = Fn1126(m, l+160, l+188)
	a = m.M
	b = m.StepsLeft
	if k4 == 0 {
		goto dg
	}
	goto df
aZ:
	ax = ah
	aj = ai
	goto p
a0:
	ax = ah
	aj = ai
	goto p
a1:
	ax = ah
	aj = ai
	goto p
a2:
	b2 = eN
	goto a3
a4:
	ax = ah
	aj = ai
	goto p
a5:
	lj = *(*int32)(unsafe.Add(a, uint32(E)))
	b4 = *(*int32)(unsafe.Add(a, uint32(lj)+68))
	if b4 != b3 {
		goto ad
	}
	lk = *(*int32)(unsafe.Add(a, uint32(b3)+112))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+968))
	if ll&-2 == 2 {
		goto ad
	}
	lm = *(*int32)(unsafe.Add(a, uint32(b4)+112))
	eT = 1
	*(*uint8)(unsafe.Add(a, uint32(lm)+3668)) = uint8(eT)
	aW = *(*int32)(unsafe.Add(a, uint32(b4)+112))
	ln = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aW)+4020)), base.Ui32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(aW)+944))
	if eU == 0 {
		goto ae
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aW)+940))
	eV = eU << 2
	b6 = eV - 4
	eW = 28
	if b6&eW != eW {
		goto dh
	}
	e1 = b5
di:
	if uint32(b6) < 28 {
		goto ae
	}
	v = e1
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lp = *(*int32)(unsafe.Add(a, uint32(v)))
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(lp)+2316)) = uint8(N)
	lq = *(*int32)(unsafe.Add(a, uint32(v+4)))
	*(*uint8)(unsafe.Add(a, uint32(lq)+2316)) = uint8(N)
	lr = *(*int32)(unsafe.Add(a, uint32(v+8)))
	*(*uint8)(unsafe.Add(a, uint32(lr)+2316)) = uint8(N)
	ls = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*uint8)(unsafe.Add(a, uint32(ls)+2316)) = uint8(N)
	lt = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*uint8)(unsafe.Add(a, uint32(lt)+2316)) = uint8(N)
	lu = *(*int32)(unsafe.Add(a, uint32(v+20)))
	*(*uint8)(unsafe.Add(a, uint32(lu)+2316)) = uint8(N)
	lv = *(*int32)(unsafe.Add(a, uint32(v+24)))
	*(*uint8)(unsafe.Add(a, uint32(lv)+2316)) = uint8(N)
	lw = *(*int32)(unsafe.Add(a, uint32(v+28)))
	*(*uint8)(unsafe.Add(a, uint32(lw)+2316)) = uint8(N)
	e2 = v + 32
	if e2 != b5+eV {
		v = e2
		goto dj
	}
ae:
	lx = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aW)+4020)), base.Ui32(int32(1))))
	ly = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+3196))))
	if ly == 99 {
		goto a6
	}
	goto w
ad:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	b7 = b5
	eX = 0 - (int32(uint32(b6)>>2)+1)&7
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lo = *(*int32)(unsafe.Add(a, uint32(b7)))
	eY = 1
	*(*uint8)(unsafe.Add(a, uint32(lo)+2316)) = uint8(eY)
	eZ = b7 + 4
	e0 = eX + eY
	if e0 != 0 {
		b7 = eZ
		eX = e0
		goto dk
	}
	e1 = eZ
	goto di
a7:
	b9 = e4
	goto a8
a9:
	lQ = *(*int32)(unsafe.Add(a, uint32(G)))
	cb = *(*int32)(unsafe.Add(a, uint32(lQ)+68))
	if cb != ca {
		goto af
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ca)+112))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+968))
	if lS&-2 == 2 {
		goto af
	}
	lT = *(*int32)(unsafe.Add(a, uint32(cb)+112))
	fa = 1
	*(*uint8)(unsafe.Add(a, uint32(lT)+3668)) = uint8(fa)
	aX = *(*int32)(unsafe.Add(a, uint32(cb)+112))
	lU = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aX)+4020)), base.Ui32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(aX)+944))
	if fb == 0 {
		goto ag
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aX)+940))
	fc = fb << 2
	cd = fc - 4
	fd = 28
	if cd&fd != fd {
		goto dl
	}
	fi = cc
dm:
	if uint32(cd) < 28 {
		goto ag
	}
	w = fi
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lW = *(*int32)(unsafe.Add(a, uint32(w)))
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(lW)+2316)) = uint8(O)
	lX = *(*int32)(unsafe.Add(a, uint32(w+4)))
	*(*uint8)(unsafe.Add(a, uint32(lX)+2316)) = uint8(O)
	lY = *(*int32)(unsafe.Add(a, uint32(w+8)))
	*(*uint8)(unsafe.Add(a, uint32(lY)+2316)) = uint8(O)
	lZ = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*uint8)(unsafe.Add(a, uint32(lZ)+2316)) = uint8(O)
	l3 = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+2316)) = uint8(O)
	l4 = *(*int32)(unsafe.Add(a, uint32(w+20)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+2316)) = uint8(O)
	l5 = *(*int32)(unsafe.Add(a, uint32(w+24)))
	*(*uint8)(unsafe.Add(a, uint32(l5)+2316)) = uint8(O)
	l6 = *(*int32)(unsafe.Add(a, uint32(w+28)))
	*(*uint8)(unsafe.Add(a, uint32(l6)+2316)) = uint8(O)
	fj = w + 32
	if fj != cc+fc {
		w = fj
		goto dn
	}
ag:
	l7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aX)+4020)), base.Ui32(int32(1))))
	l8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+3196))))
	if l8 == 99 {
		goto ba
	}
	goto b
af:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	ce = cc
	fe = 0 - (int32(uint32(cd)>>2)+1)&7
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lV = *(*int32)(unsafe.Add(a, uint32(ce)))
	ff = 1
	*(*uint8)(unsafe.Add(a, uint32(lV)+2316)) = uint8(ff)
	fg = ce + 4
	fh = fe + ff
	if fh != 0 {
		ce = fg
		fe = fh
		goto do
	}
	fi = fg
	goto dm
bb:
	m.StepsLeft = b - 1
	n = Fn1061(m, 96)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto bD
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = cg
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(n)+80)) = c0
	c1 = 27
	*(*int64)(unsafe.Add(a, uint32(n)+72)) = c1
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = ak
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = cg
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = c0
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = c1
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = cg
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = c0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+2304)) = n
	me = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	mf = *(*int32)(unsafe.Add(a, uint32(me)+2304))
	e = mf
	goto bc
dp:
	m8 = m.G0
	Q = m8 - 1056
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 8524949
	cN = Q + 32
	m.StepsLeft = b - 1
	Fn3720(m, cN, 8452071, Q+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(Q))) = cN
	m9 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, m9, 8631474, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = cN
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	m6 = m.G0
	P = m6 - 1056
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 8524949
	cM = P + 32
	m.StepsLeft = b - 1
	Fn3720(m, cM, 8452071, P+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(P))) = cM
	m7 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn973(m, m7, 8631474, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = cM
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	mN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if mN == 1 {
		goto dr
	}
	gF = 0
	gG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	mP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	gH = 32 - mQ
	gI = int32(1) << (uint(gH) % 32)
	mR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if mR != 0 {
		goto ds
	}
	cE = gF
dt:
	if uint32(gG+mP) < uint32(int32(uint32(cE*3)>>2)) {
		W = a8
		al = a7
		am = p
		goto k
	}
	gJ = 2
	if uint32(gG) < uint32(int32(uint32(cE)>>(uint(gJ)%32))) {
		goto du
	}
	gK = gI
dv:
	m.StepsLeft = b - 1
	mS = Fn3454(m, e, gK, 1)
	a = m.M
	b = m.StepsLeft
	if mS == 2 {
		X = gF
		goto f
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	gM = 32 - gL
	gN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gO = int32(uint32(p) >> (uint(gL) % 32))
	gP = 2
	ba = gN + gO<<(uint(gP)%32)
	gQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(gQ) < uint32(gP) {
		goto dw
	}
	gS = -1
	cF = 1
	gT = gO
	gU = ba
	gV = gQ
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = 1
	*(*int32)(unsafe.Add(a, uint32(gU))) = gV | cG
	gW = *(*int32)(unsafe.Add(a, uint32(ch)))
	cH = int32(int64(gS<<(uint(gM)%32))^int64(gS)) & (cF + gT)
	cI = gW + cH<<2
	gX = *(*int32)(unsafe.Add(a, uint32(cI)))
	if uint32(cG) < uint32(gX) {
		cF = cF + cG
		gT = cH
		gU = cI
		gV = gX
		goto dx
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	gY = 2
	W = gW + int32(1)<<(uint(32-mT)%32)<<(uint(gY)%32) + cH<<(uint(gY)%32)
	al = cI
	am = p
	goto k
bd:
	m.StepsLeft = b - 1
	mh = Fn1423(m, fn, d+24)
	a = m.M
	b = m.StepsLeft
	if mh == 0 {
		X = fl
		goto f
	}
	fo = -2
	nR = *(*int64)(unsafe.Add(a, uint32(d)+24))
	fp = base.I32_wrap_i64(nR) * -1640531527
	if uint32(fp) <= 1 {
		goto dy
	}
	aY = fp & fo
dz:
	fq = e + 16
	fr = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if fr != 0 {
		fv = fr
		p = aY
		ch = fq
		goto be
	}
	if aY != 0 {
		aF = aY
		cz = fq
		goto N
	}
	X = 0
	goto f
dy:
	aY = fo
	goto dz
bf:
	nS = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bi = nS
	goto O
q:
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	mv = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(mv)
	fU = -1
	nX = *(*int64)(unsafe.Add(a, uint32(d)))
	co = aZ
	fV = fx
	cp = 1
	fW = fl
	c2 = nX
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fW != 0 {
		cq = d
		bh = c2
		cr = 1
		goto ah
	}
	fX = *(*int32)(unsafe.Add(a, uint32(co)))
	if fX == 1 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fX | 1
	cq = d + 8
	bh = c2
	cr = 0
ah:
	fY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fZ = (fV + cp) & int32(int64(fU<<(uint(32-mu)%32))^int64(fU))
	a3 = fY + fZ<<2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a3
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if fY != 0 {
		goto dC
	}
	f0 = 0
dD:
	f1 = a3 + f0<<2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if f2 == 0 {
		cy = cq
		goto G
	}
	if f2&-2 != p {
		goto H
	}
	f3 = d + 8
	r = *(*int32)(unsafe.Add(a, uint32(f1)))
	f4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if r == f4 {
		cy = f3
		goto G
	}
	f5 = 0
	if base.B2i32(r == f5)|base.B2i32(f4 == f5) != 0 {
		goto H
	}
	aC = 0
	f6 = r & -1048576
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	if f7 == aC {
		goto dE
	}
	mz = *(*int32)(unsafe.Add(a, uint32(r-8)))
	f8 = mz & 3
dF:
	if f8 != 0 {
		goto ai
	}
	mA = *(*int32)(unsafe.Add(a, uint32(r)))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(mA)+4)))
	if mB&16 == 0 {
		goto ai
	}
	mC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hI = *(*int64)(unsafe.Add(a, uint32(mC-8)))
	if 1 < uint64(hI) {
		hJ = hI
		goto aj
	}
	cx = 0
ak:
	if cx == 0 {
		goto H
	}
	n0 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	mH = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.StepsLeft = b - 1
	mI = Fn1423(m, mH, d+24)
	a = m.M
	b = m.StepsLeft
	if mI == 0 {
		goto dp
	}
	n1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if n0 == n1 {
		cy = f3
		goto G
	}
H:
	co = a3
	fV = fZ
	cp = cp + 1
	fW = cr
	c2 = bh
	goto dA
bg:
	fC = 0
	if base.B2i32(q == fC)|base.B2i32(fB == fC) != 0 {
		goto q
	}
	az = 0
	fD = q & -1048576
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	if fE == az {
		goto dG
	}
	mk = *(*int32)(unsafe.Add(a, uint32(q-8)))
	fF = mk & 3
dH:
	if fF != 0 {
		goto al
	}
	ml = *(*int32)(unsafe.Add(a, uint32(q)))
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(ml)+4)))
	if mm&16 == 0 {
		goto al
	}
	mn = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hG = *(*int64)(unsafe.Add(a, uint32(mn-8)))
	if 1 < uint64(hG) {
		hH = hG
		goto am
	}
	cn = 0
an:
	if cn == 0 {
		goto q
	}
	nU = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ms = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.StepsLeft = b - 1
	mt = Fn1423(m, ms, d+24)
	a = m.M
	b = m.StepsLeft
	if mt == 0 {
		goto dq
	}
	nV = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if nU != nV {
		goto q
	}
	goto bh
n:
	cn = aB
	goto an
am:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = hH
	aB = 1
	goto n
al:
	if fE != 0 {
		goto dI
	}
	fG = fD + 32
dJ:
	ci = *(*int32)(unsafe.Add(a, uint32(fG)))
	mp = *(*int32)(unsafe.Add(a, uint32(ci)+1724))
	if mp == 0 {
		goto dK
	}
	aA = *(*int32)(unsafe.Add(a, uint32(ci)+1720))
	fH = -2
	fI = q * -480352335
	if uint32(fI) <= 1 {
		goto dL
	}
	a0 = fI & fH
dM:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+1712)))
	a1 = int32(uint32(a0) >> (uint(fJ) % 32))
	cj = *(*int32)(unsafe.Add(a, uint32(aA+a1<<2)))
	if cj == 0 {
		aB = az
		goto n
	}
	fK = 32 - fJ
	if aA != 0 {
		goto dN
	}
	fL = 0
dO:
	ck = aA + fL<<2
	if a0 == cj&-2 {
		goto dP
	}
dQ:
	fM = -1
	fN = int32(int64(fM<<(uint(fK)%32)) ^ int64(fM))
	fO = fN & (a1 + 1)
	fP = *(*int32)(unsafe.Add(a, uint32(aA+fO<<2)))
	if fP == 0 {
		aB = az
		goto n
	}
	a2 = fO
	cl = fP
	cm = 2
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a0 == cl&-2 {
		goto dS
	}
dT:
	fQ = (a2 + cm) & fN
	fR = *(*int32)(unsafe.Add(a, uint32(aA+fQ<<2)))
	if fR != 0 {
		a2 = fQ
		cl = fR
		cm = cm + 1
		goto dR
	}
	aB = az
	goto n
dG:
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi<<2)+uint32(_consts[11])))
	fF = mj
	goto dH
dI:
	mo = *(*int32)(unsafe.Add(a, uint32(q-8)))
	fG = mo & -4
	goto dJ
dK:
	cn = 0
	goto an
dL:
	a0 = fH
	goto dM
dN:
	fL = int32(1) << (uint(fK) % 32)
	goto dO
ao:
	if uint32(fT) < 2 {
		aB = az
		goto n
	}
	nT = *(*int64)(unsafe.Add(a, uint32(ck+fS<<4)+8))
	hH = nT
	goto am
dP:
	mq = *(*int32)(unsafe.Add(a, uint32(ck+a1<<4)))
	if mq == q {
		fS = a1
		fT = cj
		goto ao
	}
	goto dQ
dS:
	mr = *(*int32)(unsafe.Add(a, uint32(ck+a2<<4)))
	if mr == q {
		fS = a2
		fT = cl
		goto ao
	}
	goto dT
dU:
	*(*int64)(unsafe.Add(a, uint32(d))) = bh
	n2 = *(*int64)(unsafe.Add(a, uint32(cy)))
	bi = n2
	goto O
dB:
	nY = *(*int64)(unsafe.Add(a, uint32(d)+8))
	cq = d
	bh = nY
	cr = 1
	goto ah
dC:
	f0 = int32(1) << (uint(32-mw) % 32)
	goto dD
G:
	goto dU
o:
	cx = aE
	goto ak
aj:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = hJ
	aE = 1
	goto o
ai:
	if f7 != 0 {
		goto dV
	}
	f9 = f6 + 32
dW:
	cs = *(*int32)(unsafe.Add(a, uint32(f9)))
	mE = *(*int32)(unsafe.Add(a, uint32(cs)+1724))
	if mE == 0 {
		goto dX
	}
	aD = *(*int32)(unsafe.Add(a, uint32(cs)+1720))
	ga = -2
	gb = r * -480352335
	if uint32(gb) <= 1 {
		goto dY
	}
	a4 = gb & ga
dZ:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+1712)))
	a5 = int32(uint32(a4) >> (uint(gc) % 32))
	ct = *(*int32)(unsafe.Add(a, uint32(aD+a5<<2)))
	if ct == 0 {
		aE = aC
		goto o
	}
	gd = 32 - gc
	if aD != 0 {
		goto d0
	}
	ge = 0
d1:
	cu = aD + ge<<2
	if a4 == ct&-2 {
		goto d2
	}
d3:
	gf = -1
	gg = int32(int64(gf<<(uint(gd)%32)) ^ int64(gf))
	gh = gg & (a5 + 1)
	gi = *(*int32)(unsafe.Add(a, uint32(aD+gh<<2)))
	if gi == 0 {
		aE = aC
		goto o
	}
	a6 = gh
	cv = gi
	cw = 2
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 == cv&-2 {
		goto d5
	}
d6:
	gj = (a6 + cw) & gg
	gk = *(*int32)(unsafe.Add(a, uint32(aD+gj<<2)))
	if gk != 0 {
		a6 = gj
		cv = gk
		cw = cw + 1
		goto d4
	}
	aE = aC
	goto o
dE:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	my = *(*int32)(unsafe.Add(a, uint32(mx<<2)+uint32(_consts[11])))
	f8 = my
	goto dF
dV:
	mD = *(*int32)(unsafe.Add(a, uint32(r-8)))
	f9 = mD & -4
	goto dW
dX:
	cx = 0
	goto ak
dY:
	a4 = ga
	goto dZ
d0:
	ge = int32(1) << (uint(gd) % 32)
	goto d1
ap:
	if uint32(gm) < 2 {
		aE = aC
		goto o
	}
	nZ = *(*int64)(unsafe.Add(a, uint32(cu+gl<<4)+8))
	hJ = nZ
	goto aj
d2:
	mF = *(*int32)(unsafe.Add(a, uint32(cu+a5<<4)))
	if mF == r {
		gl = a5
		gm = ct
		goto ap
	}
	goto d3
d5:
	mG = *(*int32)(unsafe.Add(a, uint32(cu+a6<<4)))
	if mG == r {
		gl = a6
		gm = cv
		goto ap
	}
	goto d6
bi:
	gn = 1
	mJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if uint32(gn) < uint32(mJ) {
		X = gn
		goto f
	}
	goto bj
bk:
	X = 0
	goto f
bm:
	X = 0
	goto f
bn:
	if gs != 0 {
		goto d7
	}
	gw = 0
d8:
	W = a9 + gw<<2
	al = a9
	am = aF
	goto k
d7:
	gw = int32(1) << (uint(gr) % 32)
	goto d8
dr:
	mO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	gE = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = mO - gE
	W = a8
	al = a7
	am = p | gE
	goto k
ds:
	cE = gI
	goto dt
du:
	gK = gJ << (uint(gH) % 32)
	goto dv
dw:
	if gN != 0 {
		goto d9
	}
	gR = 0
ea:
	W = ba + gR<<2
	al = ba
	am = p
	goto k
d9:
	gR = int32(1) << (uint(gM) % 32)
	goto ea
eb:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	mW = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	cK = mW
	g2 = g1 << 2
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mX = *(*int32)(unsafe.Add(a, uint32(cK)))
	if uint32(g0-mX) <= 1048575 {
		goto e
	}
	g3 = 4
	g4 = g2 - g3
	if g4 != 0 {
		cK = cK + g3
		g2 = g4
		goto ec
	}
	goto bq
br:
	mY = *(*int32)(unsafe.Add(a, uint32(bb)+80))
	cL = mY
	g6 = g5 << 2
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if uint32(g0-mZ) <= 1048575 {
		goto e
	}
	g7 = 4
	g8 = g6 - g7
	if g8 != 0 {
		cL = cL + g7
		g6 = g8
		goto ed
	}
	goto bs
bt:
	m.StepsLeft = b - 1
	m1 = Fn1535(m, ao, an+156)
	a = m.M
	b = m.StepsLeft
	if m1 == 0 {
		goto eb
	}
	goto bu
bw:
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	if bd != 0 {
		goto ee
	}
ef:
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	goto bx
ee:
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+8)))
	hg = int32(1) << (uint(32-nn) % 32)
	cS = bd
	cT = bd + hg<<2
	hh = hg
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	no = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 2 <= uint32(no) {
		goto eh
	}
ei:
	hi = hh - 1
	if hi != 0 {
		cS = cS + 4
		cT = cT + 32
		hh = hi
		goto eg
	}
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
	goto ef
eh:
	m.StepsLeft = b - 1
	np = Fn1414(m, cT)
	a = m.M
	b = m.StepsLeft
	goto ei
aK:
	nt = m.G1
	aq = cV
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(aq)))
	if V == 0 {
		goto j
	}
	bf = V & -1048576
	hn = *(*int32)(unsafe.Add(a, uint32(bf)))
	if hn == 0 {
		goto ek
	}
	aG = hn
el:
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = aq
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+273)))
	if nD != 1 {
		goto j
	}
	nE = *(*int32)(unsafe.Add(a, uint32(aG)+156))
	if nE == aq {
		goto em
	}
	m.StepsLeft = b - 1
	Fn1413(m, aG+128, be+12)
	a = m.M
	b = m.StepsLeft
j:
	hq = aq + 4
	if uint32(hq) < uint32(cV+hm<<2) {
		aq = hq
		goto ej
	}
	nF = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bg = nF
	goto aL
ek:
	cW = *(*int32)(unsafe.Add(a, uint32(bf)+32))
	nu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cW)+8))))
	if nu == 0 {
		goto j
	}
	nv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf+int32(uint32(V)>>6)&16380-192)))))
	if int32(uint32(nv)>>(uint(int32(uint32(V)>>3))%32))&1 != 0 {
		cX = V
		goto aq
	}
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+16)))
	if nw == 1 {
		goto en
	}
eo:
	nA = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(V&-4096)+4)))
	nC = *(*int32)(unsafe.Add(a, uint32(nB<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, nA, V, nC)
	a = m.M
	b = m.StepsLeft
	ho = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ho == 0 {
		goto j
	}
	cX = ho
aq:
	hp = *(*int32)(unsafe.Add(a, uint32(cX&-1048576)))
	if hp == 0 {
		goto j
	}
	aG = hp
	goto el
en:
	nx = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+68))
	nz = *(*int32)(unsafe.Add(a, uint32(nt+172)))
	if ny != nz {
		cX = V
		goto aq
	}
	goto eo
em:
	*(*int32)(unsafe.Add(a, uint32(aG)+156)) = 0
	goto j
aM:
	nG = *(*int32)(unsafe.Add(a, uint32(U)+12))
	hs = nG << 2
	ht = *(*int32)(unsafe.Add(a, uint32(U)))
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH+160)))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+16))
	if nJ == 5 {
		goto ep
	}
eq:
	nL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ht)+48)), base.Ui32(hs)))
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
	goto aN
ep:
	nK = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ht)+56)), base.Ui32(hs)))
	goto eq
}
func Fn1572(m *base.Module, l0 float64, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var bj, ex, h, bk, n, bl, aq, bm, g, Q, ey, c, bn, bo, bp, x int32
	var s, k, y, bq, ar, br, bs, R, as, S, bt, ez, eA, T, at, bu int32
	var eB, e, au, bv, z, av, bw, U, V, bx, by, bz, aw, ax, bA, bB int32
	var bC, bD, d, bE, bF, W, X, bG, bH, Y, bI, bJ, bK, bL, bM, bN int32
	var A, B, ay, eC, bO, bP, bQ, bR, eD, az, Z, aA, bS, aa, C, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, aB, b1, aC, b2, b3, b4, b5, b6, ab int32
	var b7, b8, eE, aD, b9, ca, cb, cc, cd, D, t, E, ce, cf, cg, u int32
	var ch, ci, cj, eF, aE, eG, eH, eI, aF, ck, cl, cm, cn, aG, co, cp int32
	var eJ, cq, cr, cs, aH, ct, cu, cv, cw, eK, aI, cx, aJ, eL, aK, aL int32
	var cy, ac, eM, cz, ad, ae, cA, cB, cC, aM, aN, cD, l, cE, cF, cG int32
	var cH, F, cI, cJ, aO, cK, f, i, cL, cM, cN, cO, G, eN, af, ag int32
	var ah, cP, eO, cQ, eP, cR, ai, aj, aP, ak, cS, cT, cU, aQ, p, cV int32
	var al, aR, cW, am, cX, cY, cZ, c0, aS, c1, c2, c3, c4, c5, aT, v int32
	var c6, c7, c8, c9, w, aU, da, db, aV, dc, dd, de, j int32
	var q int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du float64
	var dv, dw, dx, dy, dz, dA, dB, dC, r, an, dD, aW, dE, H, dF, aX float64
	var dG, aY, dH, dI, aZ, a0, a1, dJ, dK, dL, dM, dN, dO, eQ, dP, dQ float64
	var dR, dS, dT, eR, eS, eT, eU, a2, dU, eV, eW, a3, a4, a5, dV, dW float64
	var dX, eX, dY, dZ, eY, a6, a7, d0, eZ, I, d1, d2, J, d3, d4, K float64
	var d5, a8, d6, d7, L, o, d8, d9, e0, e1, e2, e3, a9, ea, e4, e5 float64
	var ba, eb, ec, N, ao, bb, ed, ee, O, bc, ef, bd, eg, eh, ei, e6 float64
	var e7, e8, e9, fa, fb, fc, fd, be, ej, ek, fe, ff, el, bf, em, fg float64
	var en, bg, eo, fh, fi, fj, fk, ep, P, eq, fl, bh, er, fm, fn, fo float64
	var fp, bi, es, et, fq, eu, ap, ev, ew, fr, fs float64
	bj = 0
	ex = m.G0
	h = ex - 48
	m.G0 = h
	q = base.I64_reinterpret_f64(l0)
	bk = base.I32_wrap_i64(int64(uint64(q) >> 32))
	n = bk & 2147483647
	if uint32(n) <= 1074752122 {
		goto t
	}
	if uint32(n) <= 1075594811 {
		goto u
	}
	if 1094263290 < uint32(n) {
		goto v
	}
g:
	r = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	an = base.F64_add(l0, base.F64_mul(r, float64(-1.5707963267341256)))
	dD = base.F64_mul(r, float64(6.077100506506192e-11))
	aW = base.F64_sub(an, dD)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aW
	bl = int32(uint32(n) >> 20)
	if bl-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aW))>>52))&2047 < 17 {
		aZ = aW
		a0 = an
		a1 = dD
		goto i
	}
	dE = base.F64_mul(r, float64(6.077100506303966e-11))
	H = base.F64_sub(an, dE)
	dF = base.F64_sub(base.F64_mul(r, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(an, H), dE))
	aX = base.F64_sub(H, dF)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aX
	if bl-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aX))>>52))&2047 < 50 {
		goto w
	}
	dG = base.F64_mul(r, float64(2.0222662487111665e-21))
	aY = base.F64_sub(H, dG)
	dH = base.F64_sub(base.F64_mul(r, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(H, aY), dG))
	dI = base.F64_sub(aY, dH)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dI
	aZ = dI
	a0 = aY
	a1 = dH
i:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(a0, aZ), a1)
	j = base.I32_trunc_sat_f64_s(r)
a:
	m.G0 = h + 48
	m.StepsLeft = b
	return j
v:
	if 2146435072 <= uint32(n) {
		goto x
	}
	dK = base.F64_reinterpret_i64(q&4503599627370495 | 4710765210229538816)
	dL = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dK))
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = dL
	dM = float64(1.6777216e+07)
	dN = base.F64_mul(base.F64_sub(dK, dL), dM)
	dO = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dN))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dO
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_mul(base.F64_sub(dN, dO), dM)
	aq = h + 32
	bm = 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = bm - 1
	eQ = *(*float64)(unsafe.Add(a, uint32(aq)))
	if base.F64_eq(eQ, float64(0)) != 0 {
		aq = aq - 8
		bm = g
		goto y
	}
	Q = h + 16
	ey = m.G0
	c = ey - 560
	m.G0 = c
	bn = int32(uint32(n)>>20) - 1046
	bo = base.I32_div_s(bn-3, int32(24))
	bp = 0
	if bp < bo {
		goto z
	}
	x = bp
A:
	s = x*-24 + bn
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	y = g - 1
	bq = k + y
	if bq < 0 {
		goto j
	}
	ar = x - y
	if bq != 0 {
		goto B
	}
	at = ar
	bu = bj
C:
	if at < 0 {
		goto D
	}
	eB = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[13])))
	dR = base.F64_convert_i32_s(eB)
E:
	*(*float64)(unsafe.Add(a, uint32(c+320+bu<<3))) = dR
j:
	e = s - 24
	au = 0
	if au < k {
		goto F
	}
	bv = au
G:
	z = au
	av = g<<3 + c + 304
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g <= 0 {
		goto I
	}
	bw = 0
	dS = float64(0)
	if y != 0 {
		goto J
	}
	dU = dS
	ax = bw
K:
	bA = 3
	eV = *(*float64)(unsafe.Add(a, uint32(Q+ax<<(uint(bA)%32))))
	eW = *(*float64)(unsafe.Add(a, uint32(c+320+(z+y-ax)<<(uint(bA)%32))))
	a3 = base.F64_add(base.F64_mul(eV, eW), dU)
k:
	*(*float64)(unsafe.Add(a, uint32(c+z<<3))) = a3
	if z != bv {
		z = z + 1
		av = av + 8
		goto H
	}
	bB = 48 - s
	bC = c + 476
	bD = 2
	d = k
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = d << 3
	a4 = *(*float64)(unsafe.Add(a, uint32(c+bE)))
	if d <= 0 {
		I = a4
		goto l
	}
	bF = 0
	if d == 1 {
		goto M
	}
	a5 = a4
	W = bE + (c - 16)
	X = c + 480
	bG = bF
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = float64(5.960464477539063e-08)
	dW = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a5, dV)))
	dX = float64(-1.6777216e+07)
	*(*int32)(unsafe.Add(a, uint32(X))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dW, dX), a5))
	bH = 8
	eX = *(*float64)(unsafe.Add(a, uint32(W+bH)))
	dY = base.F64_add(eX, dW)
	dZ = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(dY, dV)))
	*(*int32)(unsafe.Add(a, uint32(X+4))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dZ, dX), dY))
	eY = *(*float64)(unsafe.Add(a, uint32(W)))
	a6 = base.F64_add(eY, dZ)
	Y = bG + 2
	if d&2147483646 != Y {
		a5 = a6
		W = W - 16
		X = X + bH
		bG = Y
		goto N
	}
	if d&1 == 0 {
		I = a6
		goto l
	}
	a7 = a6
	bI = Y
	bJ = d - Y
O:
	d0 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a7, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(a, uint32(c+480+bI<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d0, float64(-1.6777216e+07)), a7))
	eZ = *(*float64)(unsafe.Add(a, uint32(c+bJ<<3-8)))
	I = base.F64_add(eZ, d0)
l:
	if 1024 <= e {
		goto P
	}
	if -1023 < e {
		J = I
		A = e
		goto b
	}
	d2 = base.F64_mul(I, float64(2.004168360008973e-292))
	if 4294965304 < uint32(e) {
		goto Q
	}
	bM = -2960
	if uint32(e) <= uint32(bM) {
		goto R
	}
	bN = e
S:
	J = base.F64_mul(d2, float64(2.004168360008973e-292))
	A = bN + 1938
b:
	d3 = base.F64_mul(J, base.F64_reinterpret_i64(base.I64_extend_i32_u(A+1023)<<52))
	d4 = base.F64_add(base.F64_mul(base.F64_floor(base.F64_mul(d3, float64(0.125))), float64(-8)), d3)
	B = base.I32_trunc_sat_f64_s(d4)
	K = base.F64_sub(d4, base.F64_convert_i32_s(B))
	ay = 0
	eC = base.B2i32(e <= ay)
	if eC == ay {
		goto T
	}
	if e != 0 {
		goto U
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d<<2+c+476)))
	az = B
	Z = eD >> 23
V:
	if Z <= 0 {
		o = K
		t = Z
		E = az
		goto c
	}
	aA = Z
	bS = az
W:
	if d <= 0 {
		ab = 1
		goto h
	}
	aa = 0
	if d != 1 {
		goto X
	}
	b2 = aa
	b3 = aa
Y:
	b4 = c + 480 + b2<<2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b3 != 0 {
		goto Z
	}
	if b5 == 0 {
		ab = 1
		goto h
	}
	b6 = 16777216
aa:
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - b5
	ab = 0
h:
	if e <= ay {
		goto m
	}
	switch s - 25 {
	case 0:
		b7 = 8388607
		goto n
	case 1:
		goto ab
	default:
	}
m:
	aD = bS + 1
	if aA != 2 {
		o = K
		t = aA
		E = aD
		goto c
	}
	d5 = base.F64_sub(float64(1), K)
	b9 = 2
	if ab != 0 {
		o = d5
		t = b9
		E = aD
		goto c
	}
	a8 = float64(1)
	if 1024 <= e {
		goto ac
	}
	if -1023 < e {
		L = a8
		D = e
		goto d
	}
	d7 = base.F64_mul(a8, float64(2.004168360008973e-292))
	if 4294965304 < uint32(e) {
		goto ad
	}
	cc = -2960
	if uint32(e) <= uint32(cc) {
		goto ae
	}
	cd = e
af:
	L = base.F64_mul(d7, float64(2.004168360008973e-292))
	D = cd + 1938
d:
	o = base.F64_sub(d5, base.F64_mul(L, base.F64_reinterpret_i64(base.I64_extend_i32_u(D+1023)<<52)))
	t = b9
	E = aD
c:
	if base.F64_eq(o, float64(0)) != 0 {
		goto ag
	}
	l = 24 - s
	if 1024 <= l {
		goto ah
	}
	if -1023 < l {
		N = o
		F = l
		goto e
	}
	ec = base.F64_mul(o, float64(2.004168360008973e-292))
	if 4294965304 < uint32(l) {
		goto ai
	}
	cG = -2960
	if uint32(l) <= uint32(cG) {
		goto aj
	}
	cH = l
ak:
	N = base.F64_mul(ec, float64(2.004168360008973e-292))
	F = cH + 1938
e:
	ao = base.F64_mul(N, base.F64_reinterpret_i64(base.I64_extend_i32_u(F+1023)<<52))
	if base.F64_ge(ao, float64(1.6777216e+07)) != 0 {
		goto al
	}
	cJ = base.I32_trunc_sat_f64_s(ao)
	aO = d
	cK = e
am:
	*(*int32)(unsafe.Add(a, uint32(c+480+aO<<2))) = cJ
	f = aO
	i = cK
an:
	if 0 <= f {
		goto ao
	}
ap:
	if f < 0 {
		goto aq
	}
	cZ = 3
	if f&cZ == cZ {
		goto ar
	}
	c0 = 3
	em = float64(0)
	aS = c + 160 + f<<(uint(c0)%32)
	c1 = f
	c2 = (f + 1) & c0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = 1
	c4 = c1 - c3
	fg = *(*float64)(unsafe.Add(a, uint32(aS)))
	en = base.F64_add(em, fg)
	c5 = c2 - c3
	if c5 != 0 {
		em = en
		aS = aS - 8
		c1 = c4
		c2 = c5
		goto as
	}
	bg = en
	aT = c4
at:
	if uint32(f) < 3 {
		P = bg
		goto o
	}
	eo = bg
	v = aT<<3 + c + 136
	c6 = aT + 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = *(*float64)(unsafe.Add(a, uint32(v+24)))
	fi = *(*float64)(unsafe.Add(a, uint32(v+16)))
	fj = *(*float64)(unsafe.Add(a, uint32(v+8)))
	fk = *(*float64)(unsafe.Add(a, uint32(v)))
	ep = base.F64_add(base.F64_add(base.F64_add(base.F64_add(eo, fh), fi), fj), fk)
	c7 = c6 - 4
	if c7 != 0 {
		eo = ep
		v = v - 32
		c6 = c7
		goto au
	}
	P = ep
o:
	if t != 0 {
		goto av
	}
	eq = P
aw:
	*(*float64)(unsafe.Add(a, uint32(h))) = eq
	fl = *(*float64)(unsafe.Add(a, uint32(c)+160))
	bh = base.F64_sub(fl, P)
	if f <= 0 {
		ap = bh
		goto p
	}
	c8 = 3
	c9 = f & c8
	if uint32(c8) <= uint32(f-1) {
		goto ax
	}
	es = bh
	db = 1
ay:
	et = es
	aV = c + 160 + db<<3
	dc = c9
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*float64)(unsafe.Add(a, uint32(aV)))
	eu = base.F64_add(et, fq)
	dd = dc - 1
	if dd != 0 {
		et = eu
		aV = aV + 8
		dc = dd
		goto az
	}
	ap = eu
p:
	if t != 0 {
		goto aA
	}
	ev = ap
aB:
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = ev
	m.G0 = c + 560
	de = E & 7
	ew = *(*float64)(unsafe.Add(a, uint32(h)))
	if q < 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = ew
	fs = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = fs
	j = de
	goto a
t:
	if bk&1048575 == 598523 {
		goto g
	}
	if uint32(n) <= 1073928572 {
		goto aD
	}
	if 0 <= q {
		goto aE
	}
	do = base.F64_add(l0, float64(3.1415926534682512))
	dp = float64(1.2154201013012384e-10)
	dq = base.F64_add(do, dp)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dq
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(do, dq), dp)
	j = -2
	goto a
aD:
	if !(0 <= q) {
		di = base.F64_add(l0, float64(1.5707963267341256))
		dj = float64(6.077100506506192e-11)
		dk = base.F64_add(di, dj)
		*(*float64)(unsafe.Add(a, uint32(l1))) = dk
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(di, dk), dj)
		j = -1
		goto a
	}
	df = base.F64_add(l0, float64(-1.5707963267341256))
	dg = float64(-6.077100506506192e-11)
	dh = base.F64_add(df, dg)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dh
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(df, dh), dg)
	j = 1
	goto a
aE:
	dl = base.F64_add(l0, float64(-3.1415926534682512))
	dm = float64(-1.2154201013012384e-10)
	dn = base.F64_add(dl, dm)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dn
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dl, dn), dm)
	j = 2
	goto a
u:
	if uint32(n) <= 1075183036 {
		goto aF
	}
	if n == 1075388923 {
		goto g
	}
	if 0 <= q {
		goto aG
	}
	dA = base.F64_add(l0, float64(6.2831853069365025))
	dB = float64(2.430840202602477e-10)
	dC = base.F64_add(dA, dB)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dC
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dA, dC), dB)
	j = -4
	goto a
aF:
	if n == 1074977148 {
		goto g
	}
	if !(0 <= q) {
		du = base.F64_add(l0, float64(4.712388980202377))
		dv = float64(1.8231301519518578e-10)
		dw = base.F64_add(du, dv)
		*(*float64)(unsafe.Add(a, uint32(l1))) = dw
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(du, dw), dv)
		j = -3
		goto a
	}
	dr = base.F64_add(l0, float64(-4.712388980202377))
	ds = float64(-1.8231301519518578e-10)
	dt = base.F64_add(dr, ds)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dt
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dr, dt), ds)
	j = 3
	goto a
aG:
	dx = base.F64_add(l0, float64(-6.2831853069365025))
	dy = float64(-2.430840202602477e-10)
	dz = base.F64_add(dx, dy)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dz
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dx, dz), dy)
	j = 4
	goto a
w:
	aZ = aX
	a0 = H
	a1 = dF
	goto i
x:
	dJ = base.F64_sub(l0, l0)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dJ
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = dJ
	j = 0
	goto a
z:
	x = bo
	goto A
B:
	br = g + k
	bs = 2
	R = c + 320
	as = bj
	S = x<<(uint(bs)%32) - g<<(uint(bs)%32) + 25362200
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = ar + as
	if 0 <= bt {
		goto aI
	}
	dP = float64(0)
aJ:
	*(*float64)(unsafe.Add(a, uint32(R))) = dP
	if -1 <= bt {
		goto aK
	}
	dQ = float64(0)
aL:
	*(*float64)(unsafe.Add(a, uint32(R+8))) = dQ
	T = as + 2
	if br&-2 != T {
		R = R + 16
		as = T
		S = S + 8
		goto aH
	}
	if br&1 == 0 {
		goto j
	}
	at = ar + T
	bu = T
	goto C
aI:
	ez = *(*int32)(unsafe.Add(a, uint32(S-4)))
	dP = base.F64_convert_i32_s(ez)
	goto aJ
aK:
	eA = *(*int32)(unsafe.Add(a, uint32(S)))
	dQ = base.F64_convert_i32_s(eA)
	goto aL
D:
	dR = float64(0)
	goto E
F:
	bv = k
	goto G
I:
	a3 = float64(0)
	goto k
J:
	dT = dS
	U = av
	V = Q
	bx = bw
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 8
	eR = *(*float64)(unsafe.Add(a, uint32(V+by)))
	eS = *(*float64)(unsafe.Add(a, uint32(U)))
	eT = *(*float64)(unsafe.Add(a, uint32(V)))
	eU = *(*float64)(unsafe.Add(a, uint32(U+by)))
	a2 = base.F64_add(base.F64_mul(eR, eS), base.F64_add(base.F64_mul(eT, eU), dT))
	bz = 16
	aw = bx + 2
	if g&2147483646 != aw {
		dT = a2
		U = U - bz
		V = V + bz
		bx = aw
		goto aM
	}
	if g&1 == 0 {
		a3 = a2
		goto k
	}
	dU = a2
	ax = aw
	goto K
M:
	a7 = a4
	bI = bF
	bJ = d
	goto O
P:
	d1 = base.F64_mul(I, float64(8.98846567431158e+307))
	if uint32(e) < 2047 {
		goto aN
	}
	bK = 3069
	if uint32(bK) <= uint32(e) {
		goto aO
	}
	bL = e
aP:
	J = base.F64_mul(d1, float64(8.98846567431158e+307))
	A = bL - 2046
	goto b
aN:
	J = d1
	A = e - 1023
	goto b
aO:
	bL = bK
	goto aP
Q:
	J = d2
	A = e + 969
	goto b
R:
	bN = bM
	goto S
U:
	if base.F64_ge(K, float64(0.5)) != 0 {
		aA = 2
		bS = B
		goto W
	}
	o = K
	t = 0
	E = B
	goto c
T:
	bO = d<<2 + c + 476
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = bP >> (uint(bB) % 32)
	bR = bP - bQ<<(uint(bB)%32)
	*(*int32)(unsafe.Add(a, uint32(bO))) = bR
	az = bQ + B
	Z = bR >> (uint(47-s) % 32)
	goto V
X:
	C = c + 480
	bT = aa
	bU = aa
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if bU != 0 {
		goto aR
	}
	if bV == 0 {
		goto aS
	}
	bW = 16777216
aT:
	*(*int32)(unsafe.Add(a, uint32(C))) = bW - bV
	bX = 0
aU:
	bY = C + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bX != 0 {
		goto aV
	}
	b0 = 16777215
aW:
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - bZ
	aB = 1
	b1 = 0
aX:
	aC = bT + 2
	if d&2147483646 != aC {
		C = C + 8
		bT = aC
		bU = aB
		goto aQ
	}
	if d&1 == 0 {
		ab = b1
		goto h
	}
	b2 = aC
	b3 = aB
	goto Y
aS:
	bX = 1
	goto aU
aR:
	bW = 16777215
	goto aT
aY:
	aB = 0
	b1 = 1
	goto aX
aV:
	if bZ == 0 {
		goto aY
	}
	b0 = 16777216
	goto aW
Z:
	b6 = 16777215
	goto aa
n:
	b8 = d<<2 + c + 476
	eE = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = eE & b7
	goto m
ab:
	b7 = 4194303
	goto n
ac:
	d6 = base.F64_mul(a8, float64(8.98846567431158e+307))
	if uint32(e) < 2047 {
		goto aZ
	}
	ca = 3069
	if uint32(ca) <= uint32(e) {
		goto a0
	}
	cb = e
a1:
	L = base.F64_mul(d6, float64(8.98846567431158e+307))
	D = cb - 2046
	goto d
aZ:
	L = d6
	D = e - 1023
	goto d
a0:
	cb = ca
	goto a1
ad:
	L = d7
	D = e + 969
	goto d
ae:
	cd = cc
	goto af
ag:
	if d <= k {
		goto q
	}
	ce = d - k
	cf = ce & 3
	cg = 0
	if uint32(k-d) <= 4294967292 {
		goto a2
	}
	cm = cg
	cn = d
a3:
	aG = bC + cn<<2
	co = cm
	cp = cf
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	cq = eJ | co
	cr = cp - 1
	if cr != 0 {
		aG = aG - 4
		co = cq
		cp = cr
		goto a4
	}
	cs = cq
a5:
	if cs == 0 {
		goto q
	}
	aH = d<<2 + c + 476
	ct = d
	cu = e
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = ct - 1
	cw = cu - 24
	eK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if eK == 0 {
		aH = aH - 4
		ct = cv
		cu = cw
		goto a6
	}
	f = cv
	i = cw
	goto an
q:
	aI = bC + k<<(uint(bD)%32)
	cx = d
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = cx + 1
	eL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if eL == 0 {
		aI = aI - 4
		cx = aJ
		goto a7
	}
	aK = d
	aL = c + 312 + (d+g)<<3
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = aK + g
	ac = aK + 1
	eM = *(*int32)(unsafe.Add(a, uint32(x<<(uint(bD)%32)+25362192+ac<<2)))
	*(*float64)(unsafe.Add(a, uint32(c+320+cy<<3))) = base.F64_convert_i32_s(eM)
	if g <= 0 {
		goto a9
	}
	cz = 0
	d8 = float64(0)
	if y != 0 {
		goto ba
	}
	ea = d8
	aN = cz
bb:
	cD = 3
	e4 = *(*float64)(unsafe.Add(a, uint32(Q+aN<<(uint(cD)%32))))
	e5 = *(*float64)(unsafe.Add(a, uint32(c+320+(cy-aN)<<(uint(cD)%32))))
	ba = base.F64_add(base.F64_mul(e4, e5), ea)
r:
	*(*float64)(unsafe.Add(a, uint32(c+ac<<3))) = ba
	if ac < aJ {
		aK = ac
		aL = aL + 8
		goto a8
	}
	d = aJ
	goto L
a2:
	u = c + 464 + d<<2
	ch = cg
	ci = d
	cj = ce & -4
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = 4
	eG = *(*int32)(unsafe.Add(a, uint32(u+aE)))
	eH = *(*int32)(unsafe.Add(a, uint32(u+8)))
	eI = *(*int32)(unsafe.Add(a, uint32(u+12)))
	aF = eF | (eG | (eH | (eI | ch)))
	ck = ci - aE
	cl = cj - aE
	if cl != 0 {
		u = u - 16
		ch = aF
		ci = ck
		cj = cl
		goto bc
	}
	if cf == 0 {
		cs = aF
		goto a5
	}
	cm = aF
	cn = ck
	goto a3
a9:
	ba = float64(0)
	goto r
ba:
	d9 = d8
	ad = aL
	ae = Q
	cA = cz
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = 8
	e0 = *(*float64)(unsafe.Add(a, uint32(ae+cB)))
	e1 = *(*float64)(unsafe.Add(a, uint32(ad)))
	e2 = *(*float64)(unsafe.Add(a, uint32(ae)))
	e3 = *(*float64)(unsafe.Add(a, uint32(ad+cB)))
	a9 = base.F64_add(base.F64_mul(e0, e1), base.F64_add(base.F64_mul(e2, e3), d9))
	cC = 16
	aM = cA + 2
	if g&2147483646 != aM {
		d9 = a9
		ad = ad - cC
		ae = ae + cC
		cA = aM
		goto bd
	}
	if g&1 == 0 {
		ba = a9
		goto r
	}
	ea = a9
	aN = aM
	goto bb
ah:
	eb = base.F64_mul(o, float64(8.98846567431158e+307))
	if uint32(l) < 2047 {
		goto be
	}
	cE = 3069
	if uint32(cE) <= uint32(l) {
		goto bf
	}
	cF = l
bg:
	N = base.F64_mul(eb, float64(8.98846567431158e+307))
	F = cF - 2046
	goto e
be:
	N = eb
	F = l - 1023
	goto e
bf:
	cF = cE
	goto bg
ai:
	N = ec
	F = l + 969
	goto e
aj:
	cH = cG
	goto ak
al:
	cI = base.I32_trunc_sat_f64_s(base.F64_mul(ao, float64(5.960464477539063e-08)))
	*(*int32)(unsafe.Add(a, uint32(c+480+d<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i32_s(cI), float64(-1.6777216e+07)), ao))
	cJ = cI
	aO = d + 1
	cK = s
	goto am
ao:
	bb = float64(1)
	if 1024 <= i {
		goto bh
	}
	if -1023 < i {
		O = bb
		G = i
		goto f
	}
	ee = base.F64_mul(bb, float64(2.004168360008973e-292))
	if 4294965304 < uint32(i) {
		goto bi
	}
	cN = -2960
	if uint32(i) <= uint32(cN) {
		goto bj
	}
	cO = i
bk:
	O = base.F64_mul(ee, float64(2.004168360008973e-292))
	G = cO + 1938
f:
	bc = base.F64_mul(O, base.F64_reinterpret_i64(base.I64_extend_i32_u(G+1023)<<52))
	if f&1 != 0 {
		goto bl
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c+480+f<<2)))
	*(*float64)(unsafe.Add(a, uint32(c+f<<3))) = base.F64_mul(bc, base.F64_convert_i32_s(eN))
	ef = base.F64_mul(bc, float64(5.960464477539063e-08))
	af = f - 1
bm:
	if f != 0 {
		goto bn
	}
bo:
	ai = f
	aj = c + f<<3
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = f - ai
	if k < aP {
		goto bq
	}
	ak = aP
br:
	if ak < 0 {
		goto bs
	}
	cS = ak + 1
	cT = 3
	cU = cS & cT
	if uint32(ak) < uint32(cT) {
		goto bt
	}
	aQ = 0
	ei = float64(0)
	p = aQ
	cV = aQ
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	al = p + aj
	e7 = *(*float64)(unsafe.Add(a, uint32(al+24)))
	e8 = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	e9 = *(*float64)(unsafe.Add(a, uint32(al+16)))
	fa = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	fb = *(*float64)(unsafe.Add(a, uint32(al+8)))
	fc = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[17])))
	fd = *(*float64)(unsafe.Add(a, uint32(al)))
	be = base.F64_add(base.F64_mul(e6, e7), base.F64_add(base.F64_mul(e8, e9), base.F64_add(base.F64_mul(fa, fb), base.F64_add(base.F64_mul(fc, fd), ei))))
	aR = cV - 4
	if aQ-cS&-4 != aR {
		ei = be
		p = p + 32
		cV = aR
		goto bu
	}
	if cU == 0 {
		bf = be
		goto s
	}
	ej = be
	cW = 0 - aR
bv:
	ek = ej
	am = cW << 3
	cX = cU
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[17])))
	ff = *(*float64)(unsafe.Add(a, uint32(am+aj)))
	el = base.F64_add(base.F64_mul(fe, ff), ek)
	cY = cX - 1
	if cY != 0 {
		ek = el
		am = am + 8
		cX = cY
		goto bw
	}
	bf = el
s:
	*(*float64)(unsafe.Add(a, uint32(c+160+aP<<3))) = bf
	if 0 < ai {
		ai = ai - 1
		aj = aj - 8
		goto bp
	}
	goto ap
bh:
	ed = base.F64_mul(bb, float64(8.98846567431158e+307))
	if uint32(i) < 2047 {
		goto bx
	}
	cL = 3069
	if uint32(cL) <= uint32(i) {
		goto by
	}
	cM = i
bz:
	O = base.F64_mul(ed, float64(8.98846567431158e+307))
	G = cM - 2046
	goto f
bx:
	O = ed
	G = i - 1023
	goto f
by:
	cM = cL
	goto bz
bi:
	O = ee
	G = i + 969
	goto f
bj:
	cO = cN
	goto bk
bl:
	ef = bc
	af = f
	goto bm
bn:
	bd = ef
	ag = af<<2 + c + 476
	ah = af<<3 + c - 8
	cP = af + 1
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = float64(5.960464477539063e-08)
	eh = base.F64_mul(bd, eg)
	eO = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_mul(eh, base.F64_convert_i32_s(eO))
	cQ = 8
	eP = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	*(*float64)(unsafe.Add(a, uint32(ah+cQ))) = base.F64_mul(bd, base.F64_convert_i32_s(eP))
	cR = cP - 2
	if cR != 0 {
		bd = base.F64_mul(eh, eg)
		ag = ag - cQ
		ah = ah - 16
		cP = cR
		goto bA
	}
	goto bo
bq:
	ak = k
	goto br
bs:
	bf = float64(0)
	goto s
bt:
	ej = float64(0)
	cW = 0
	goto bv
aq:
	P = float64(0)
	goto o
ar:
	bg = float64(0)
	aT = f
	goto at
av:
	eq = base.F64_neg(P)
	goto aw
ax:
	er = bh
	w = c + 192
	aU = 0
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*float64)(unsafe.Add(a, uint32(w-24)))
	fn = *(*float64)(unsafe.Add(a, uint32(w-16)))
	fo = *(*float64)(unsafe.Add(a, uint32(w-8)))
	fp = *(*float64)(unsafe.Add(a, uint32(w)))
	bi = base.F64_add(base.F64_add(base.F64_add(base.F64_add(er, fm), fn), fo), fp)
	da = aU + 4
	if f&2147483644 != da {
		er = bi
		w = w + 32
		aU = da
		goto bB
	}
	if c9 == 0 {
		ap = bi
		goto p
	}
	es = bi
	db = aU + 5
	goto ay
aA:
	ev = base.F64_neg(ap)
	goto aB
aC:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(ew)
	fr = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(fr)
	j = 0 - de
	goto a
}
func Fn2188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bN, r, h, s, I, aw, ax, J, n, aX, K, bO, L, bP, ay, bQ int32
	var bR, az, bS, bT, aY, bU, bV, aZ, aA, a0, N, t, O, a1, P, Q int32
	var bW, bX, a2, a3, a4, f, R, aB, c, aC, aD, aE, a5, aF, S, i int32
	var T, U, a6, j, bY, bZ, b0, b1, b2, b3, b4, b5, a7, aG, a8, a9 int32
	var V, W, ba, X, bb, Y, Z, b6, b7, bc, bd, aa, be, u, v, b8 int32
	var b9, ca, d, aH, aI, ab, ac, o, bf, ad, cb, ae, cc, aJ, cd, ce int32
	var aK, cf, cg, bg, ch, ci, w, bh, aL, bi, bj, af, ag, bk, ah, bl int32
	var ai, aj, cj, ck, bm, bn, x, y, cl, cm, aM, cn, aN, bo, bp, bq int32
	var z, aO, br, A, p, aP, k, e, g, ak, bs, bt, bu, co, bv, bw int32
	var l, B, aQ, aR, al, q, bx, am, cp, an, cq, aS, cr, cs, aT, ct int32
	var cu, by, cv, cw, bz, ao, bA, ap, aq, bB, ar, bC, as, at, cx, cy int32
	var bD, bE, C, D, E, cz, cA, cB, cC, aU, aV, bF, bG, aW, au, av int32
	var bH, cD, bI, bJ, F, G, H, cE, cF, bK, cG int32
	var bL, cH, cI, cJ, bM, cK, cL, cM, cN, cO, cP int64
	bN = m.G0
	r = bN - 16
	m.G0 = r
	switch l2 {
	case 0, 1:
		goto a
	case 2:
		goto o
	default:
	}
	if l2 <= 0 {
		goto p
	}
	z = int32(uint32(l2) >> 1)
	aO = l2 - z
	br = z * 9
	A = l0 + br
	if l2 <= l4 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn2188(m, l0, A, z, l3, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2188(m, A, l1, aO, l3, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2219(m, l0, A, l1, z, aO, l3, l4)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = r + 16
	m.StepsLeft = b
	return
b:
	if G == s+I {
		goto a
	}
	if h+ax != H {
		goto r
	}
j:
	bK = l0 + 1
	cO = *(*int64)(unsafe.Add(a, uint32(bK)))
	cP = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(bK))) = cP
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cG)
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(h))) = cO
	goto a
c:
	G = F + s + n
	H = F + h + n
	goto b
s:
	F = 3
	goto c
o:
	h = l1 - 8
	s = l0 + 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aw = l1 - 9
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if uint32(I) < uint32(ax) {
		goto t
	}
	J = ax
u:
	if uint32(J) < 4 {
		goto v
	}
	n = 0
	aX = J
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = n + h
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = n + s
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bO != bP {
		F = 0
		goto c
	}
	ay = 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(K+ay))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(L+ay))))
	if bQ != bR {
		F = ay
		goto c
	}
	az = 2
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(K+az))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(L+az))))
	if bS != bT {
		F = az
		goto c
	}
	aY = 3
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(K+aY))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(L+aY))))
	if bU != bV {
		goto s
	}
	aZ = 4
	aA = n + aZ
	a0 = aX - aZ
	if 3 < uint32(a0) {
		n = aA
		aX = a0
		goto w
	}
	N = aA + s
	t = aA + h
x:
	O = J + h
	if t == O {
		G = N
		H = O
		goto b
	}
	a1 = O - t
	P = t
	Q = N
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bW != bX {
		goto z
	}
	a2 = 1
	a3 = P + a2
	if a3 != O {
		P = a3
		Q = Q + a2
		goto y
	}
	G = N + a1
	H = t + a1
	goto b
t:
	J = I
	goto u
v:
	N = s
	t = h
	goto x
z:
	G = Q
	H = P
	goto b
p:
	if l0 == l1 {
		goto a
	}
	a4 = l0 + 9
	if a4 == l1 {
		goto a
	}
	f = r + 8
	aB = a4
	aC = l0
	aE = 0
	R = aB
	c = aC
	aD = aE
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = c + 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	S = c + 10
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if uint32(aF) < uint32(i) {
		goto B
	}
	T = i
C:
	if 4 <= uint32(T) {
		goto D
	}
	V = a5
	W = S
	ba = S
E:
	X = S + T
	if X == W {
		u = V
		v = X
		goto f
	}
	bb = X - ba
	Y = V
	Z = W
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if b6 != b7 {
		goto G
	}
	bc = 1
	bd = Z + bc
	if bd != X {
		Y = Y + bc
		Z = bd
		goto F
	}
	u = V + bb
	v = W + bb
f:
	if u == a5+aF {
		goto k
	}
	if S+i != v {
		goto H
	}
I:
	bL = *(*int64)(unsafe.Add(a, uint32(c)+10))
	*(*int64)(unsafe.Add(a, uint32(f))) = bL
	cH = *(*int64)(unsafe.Add(a, uint32(c)+1))
	*(*int64)(unsafe.Add(a, uint32(R)+1)) = cH
	*(*uint8)(unsafe.Add(a, uint32(r)+7)) = uint8(i)
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(ca)
	if l0 == c {
		goto J
	}
	d = c
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = d - 8
	aI = d - 9
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if uint32(ab) < uint32(i) {
		goto L
	}
	ac = i
M:
	if 4 <= uint32(ac) {
		goto N
	}
	af = aH
	ag = f
	bk = f
O:
	ah = f + ac
	if ah == ag {
		x = af
		y = ah
		goto g
	}
	bl = ah - bk
	ai = af
	aj = ag
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cj != ck {
		goto Q
	}
	bm = 1
	bn = aj + bm
	if bn != ah {
		ai = ai + bm
		aj = bn
		goto P
	}
	x = af + bl
	y = ag + bl
g:
	if x == aH+ab {
		aM = d
		goto l
	}
	if y != f+i {
		goto R
	}
S:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ab)
	cI = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(d)+1)) = cI
	if aI != l0 {
		d = aI
		goto K
	}
	aM = l0
l:
	cJ = *(*int64)(unsafe.Add(a, uint32(f)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(r)+7)))
	aN = aM
	bo = cn
	bM = cJ
T:
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(bo)
	*(*int64)(unsafe.Add(a, uint32(aN)+1)) = bM
k:
	bp = 9
	bq = R + bp
	if l1 != bq {
		aB = bq
		aC = R
		aE = aD + bp
		R = aB
		c = aC
		aD = aE
		goto A
	}
	goto a
B:
	T = aF
	goto C
d:
	be = l0 + aa + U
	u = be + 1
	v = be + 10
	goto f
D:
	U = aD
	a6 = T
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = l0 + U
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(j+10))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if bY != bZ {
		goto V
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(j+11))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if b0 != b1 {
		goto W
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(j+12))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	if b2 != b3 {
		goto X
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(j+13))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	if b4 != b5 {
		goto Y
	}
	a7 = 4
	aG = U + a7
	a8 = a6 - a7
	if 3 < uint32(a8) {
		U = aG
		a6 = a8
		goto U
	}
	a9 = l0 + aG
	V = a9 + 1
	W = a9 + 10
	ba = aG + (l0 + 10)
	goto E
V:
	aa = 0
	goto d
W:
	aa = 1
	goto d
X:
	aa = 2
	goto d
Y:
	aa = 3
	goto d
G:
	u = Y
	v = Z
	goto f
H:
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if b9 <= b8 {
		goto k
	}
	goto I
J:
	aN = l0
	bo = i
	bM = bL
	goto T
L:
	ac = ab
	goto M
N:
	o = 0
	bf = ac
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = o + f
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ae = o + d - 8
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cb != cc {
		w = 0
		goto h
	}
	aJ = 1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ad+aJ))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aJ))))
	if cd != ce {
		w = aJ
		goto h
	}
	aK = 2
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ad+aK))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aK))))
	if cf != cg {
		w = aK
		goto h
	}
	bg = 3
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ad+bg))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ae+bg))))
	if ch == ci {
		goto aa
	}
	w = 3
h:
	x = w + d + o - 8
	y = f + w + o
	goto g
ab:
	bj = aL + f
	af = aL + d - 8
	ag = bj
	bk = bj
	goto O
aa:
	bh = 4
	aL = o + bh
	bi = bf - bh
	if 3 < uint32(bi) {
		o = aL
		bf = bi
		goto Z
	}
	goto ab
Q:
	x = ai
	y = aj
	goto g
R:
	cl = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	cm = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if cm <= cl {
		aM = d
		goto l
	}
	goto S
m:
	if aW == aP {
		goto a
	}
	au = bG
	av = aW
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = 1
	cN = *(*int64)(unsafe.Add(a, uint32(av+bH)))
	*(*int64)(unsafe.Add(a, uint32(au+bH))) = cN
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(cD)
	bI = 9
	bJ = av + bI
	if bJ != aP {
		au = au + bI
		av = bJ
		goto ac
	}
	goto a
q:
	m.StepsLeft = b - 1
	Fn2218(m, l0, A, z, l3)
	a = m.M
	b = m.StepsLeft
	p = l3 + br
	m.StepsLeft = b - 1
	Fn2218(m, A, l1, aO, p)
	a = m.M
	b = m.StepsLeft
	aP = l3 + l2*9
	if l2 == 1 {
		goto ad
	}
	k = l0
	e = l3
	g = p
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == aP {
		goto af
	}
	bw = 1
	l = g + bw
	B = e + bw
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(aQ) < uint32(aR) {
		goto ag
	}
	al = aR
ah:
	if uint32(al) < 4 {
		goto ai
	}
	q = 0
	bx = al
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = q + l
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	an = B + q
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cp != cq {
		C = 0
		goto e
	}
	aS = 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(am+aS))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(an+aS))))
	if cr != cs {
		C = aS
		goto e
	}
	aT = 2
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(am+aT))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(an+aT))))
	if ct != cu {
		C = aT
		goto e
	}
	by = 3
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(am+by))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(an+by))))
	if cv != cw {
		goto ak
	}
	bz = 4
	ao = q + bz
	bA = bx - bz
	if 3 < uint32(bA) {
		q = ao
		bx = bA
		goto aj
	}
	ap = B + ao
	aq = ao + l
	bB = g + ao + 1
al:
	ar = al + l
	if ar == aq {
		D = ap
		E = ar
		goto i
	}
	bC = ar - bB
	as = ap
	at = aq
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cx != cy {
		goto an
	}
	bD = 1
	bE = at + bD
	if bE != ar {
		as = as + bD
		at = bE
		goto am
	}
	D = ap + bC
	E = aq + bC
i:
	if D == B+aQ {
		goto n
	}
	if l+aR != E {
		goto ao
	}
ap:
	cL = *(*int64)(unsafe.Add(a, uint32(g+1)))
	*(*int64)(unsafe.Add(a, uint32(k)+1)) = cL
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(cB)
	aU = e
	aV = g + 9
aq:
	bF = k + 9
	if p != aU {
		k = bF
		e = aU
		g = aV
		goto ae
	}
	bG = bF
	aW = aV
	goto m
ad:
	bG = l0
	aW = p
	goto m
af:
	if p == e {
		goto a
	}
	ak = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = k + ak
	bt = 1
	bu = ak + e
	cK = *(*int64)(unsafe.Add(a, uint32(bu+bt)))
	*(*int64)(unsafe.Add(a, uint32(bs+bt))) = cK
	co = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(co)
	bv = ak + 9
	if e+bv != p {
		ak = bv
		goto ar
	}
	goto a
e:
	D = B + C + q
	E = C + l + q
	goto i
ak:
	C = 3
	goto e
ag:
	al = aQ
	goto ah
ai:
	ap = B
	aq = l
	bB = l
	goto al
an:
	D = as
	E = at
	goto i
n:
	cM = *(*int64)(unsafe.Add(a, uint32(e+1)))
	*(*int64)(unsafe.Add(a, uint32(k)+1)) = cM
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(cC)
	aU = e + 9
	aV = g
	goto aq
ao:
	cz = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	cA = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if cA <= cz {
		goto n
	}
	goto ap
r:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	cF = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if cF <= cE {
		goto a
	}
	goto j
	goto j
}
func Fn2218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, s, ax, ay, az, K, k, aU, L, bL, N, bM, aA, bN, bO, aB int32
	var bP, bQ, aV, bR, bS, aW, aC, aX, O, t, P, aY, Q, R, bT, bU int32
	var aZ, a0, bV, bW, a1, aD, aE, l, c, n, aF, aG, a2, S, e, aH int32
	var T, o, a3, U, bX, V, bY, aI, bZ, b0, a4, b1, b2, a5, b3, b4 int32
	var a6, aJ, a7, a8, W, X, a9, Y, ba, Z, aa, b5, b6, bb, bc, u int32
	var v, w, b7, b8, f, aK, aL, ab, aM, ac, bd, p, ad, b9, ae, ca int32
	var be, cb, cc, bf, cd, ce, cf, cg, x, bg, af, bh, ag, ah, bi, ai int32
	var bj, aj, ak, ch, ci, bk, bl, y, z, cj, ck, A, cl, cm, cn, B int32
	var bm, co, cp, al, bn, q, bo, g, d, h, am, aN, cq, bp, bq, br int32
	var cr, bs, bt, j, C, aO, aP, an, r, bu, ao, cs, ap, ct, aQ, cu int32
	var cv, aR, cw, cx, bv, cy, cz, bw, aq, bx, ar, as, by, at, bz, au int32
	var av, cA, cB, bA, bB, D, E, F, cC, cD, cE, cF, cG, cH, aS, G int32
	var bC, aw, aT, cI, bD, bE, bF, cJ, bG, H, I, J, cK, cL, bH, cM int32
	var cN, bI, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, bJ, c0, c1, bK, c2, c3 int64
	switch l2 {
	case 0:
		goto a
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	if 8 < l2 {
		goto q
	}
	if l0 == l1 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+1)) = 0
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(bV)
	cQ = *(*int64)(unsafe.Add(a, uint32(l0)+1))
	*(*int64)(unsafe.Add(a, uint32(l3)+1)) = cQ
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(bW)
	a1 = l0 + 9
	if a1 == l1 {
		goto a
	}
	aD = l3 + 1
	aE = l0 + 10
	l = l0
	c = l3
	n = a1
	aF = 0
	aG = -10 - l0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = c + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = l + 10
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(S) < uint32(aH) {
		goto s
	}
	T = aH
t:
	if 4 <= uint32(T) {
		goto u
	}
	W = a2
	X = e
	a9 = e
v:
	Y = e + T
	if Y == X {
		v = W
		w = Y
		goto f
	}
	ba = Y - a9
	Z = W
	aa = X
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if b5 != b6 {
		goto x
	}
	bb = 1
	bc = aa + bb
	if bc != Y {
		Z = Z + bb
		aa = bc
		goto w
	}
	v = W + ba
	w = X + ba
f:
	if v == a2+S {
		goto k
	}
	if e+aH != w {
		goto y
	}
z:
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(S)
	cR = *(*int64)(unsafe.Add(a, uint32(c)+1))
	*(*int64)(unsafe.Add(a, uint32(c)+10)) = cR
	if l3 == c {
		A = l3
		goto g
	}
	f = c
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = f - 8
	aL = f - 9
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(ab) < uint32(aM) {
		goto B
	}
	ac = aM
C:
	if 4 <= uint32(ac) {
		goto D
	}
	ag = aK
	ah = e
	bi = e
E:
	ai = ac + e
	if ai == ah {
		y = ag
		z = ai
		goto h
	}
	bj = ai - bi
	aj = ag
	ak = ah
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ch != ci {
		goto G
	}
	bk = 1
	bl = ak + bk
	if bl != ai {
		aj = aj + bk
		ak = bl
		goto F
	}
	y = ag + bj
	z = ah + bj
h:
	if y == aK+ab {
		A = f
		goto g
	}
	if e+aM != z {
		goto H
	}
I:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ab)
	cS = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(f)+1)) = cS
	if aL != l3 {
		f = aL
		goto A
	}
	A = l3
g:
	cT = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(A)+1)) = cT
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cl)
J:
	B = 9
	bm = n + B
	if bm != l1 {
		l = l + B
		c = c + B
		n = bm
		aF = aF + B
		aG = aG - B
		goto r
	}
a:
	m.StepsLeft = b
	return
b:
	if J == s+ax {
		goto l
	}
	if i+az != I {
		goto K
	}
m:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+1)) = bJ
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(bH)
	c0 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l3)+1)) = c0
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*int64)(unsafe.Add(a, uint32(l3)+10)) = bJ
	*(*uint8)(unsafe.Add(a, uint32(l3)+9)) = uint8(bH)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(cM)
	c1 = *(*int64)(unsafe.Add(a, uint32(l0+1)))
	*(*int64)(unsafe.Add(a, uint32(l3)+10)) = c1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(l3)+9)) = uint8(cN)
	m.StepsLeft = b
	return
c:
	I = H + i + k
	J = H + s + k
	goto b
L:
	H = 3
	goto c
q:
	al = int32(uint32(l2) >> 1)
	bn = al * 9
	q = l0 + bn
	m.StepsLeft = b - 1
	Fn2188(m, l0, q, al, l3, al)
	a = m.M
	b = m.StepsLeft
	bo = l2 - al
	m.StepsLeft = b - 1
	Fn2188(m, q, l1, bo, l3+bn, bo)
	a = m.M
	b = m.StepsLeft
	g = l0
	d = l3
	h = q
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l1 == h {
		goto N
	}
	bt = 1
	j = h + bt
	C = g + bt
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(aO) < uint32(aP) {
		goto O
	}
	an = aP
P:
	if uint32(an) < 4 {
		goto Q
	}
	r = 0
	bu = an
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = r + j
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ap = C + r
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cs != ct {
		D = 0
		goto d
	}
	aQ = 1
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ao+aQ))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ap+aQ))))
	if cu != cv {
		D = aQ
		goto d
	}
	aR = 2
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ao+aR))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ap+aR))))
	if cw != cx {
		D = aR
		goto d
	}
	bv = 3
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ao+bv))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ap+bv))))
	if cy != cz {
		goto S
	}
	bw = 4
	aq = r + bw
	bx = bu - bw
	if 3 < uint32(bx) {
		r = aq
		bu = bx
		goto R
	}
	ar = C + aq
	as = aq + j
	by = aq + h + 1
T:
	at = an + j
	if at == as {
		E = ar
		F = at
		goto i
	}
	bz = at - by
	au = ar
	av = as
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if cA != cB {
		goto V
	}
	bA = 1
	bB = av + bA
	if bB != at {
		au = au + bA
		av = bB
		goto U
	}
	E = ar + bz
	F = as + bz
i:
	if E == C+aO {
		goto n
	}
	if j+aP != F {
		goto W
	}
X:
	*(*int64)(unsafe.Add(a, uint32(d)+1)) = 0
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cE)
	cX = *(*int64)(unsafe.Add(a, uint32(h+1)))
	*(*int64)(unsafe.Add(a, uint32(d)+1)) = cX
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cF)
	aS = g
	G = h + 9
Y:
	bC = d + 9
	if aS != q {
		g = aS
		d = bC
		h = G
		goto M
	}
	if l1 == G {
		goto a
	}
	aw = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = aw + bC
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cI)
	bD = 1
	bE = aT + bD
	*(*int64)(unsafe.Add(a, uint32(bE))) = 0
	bF = aw + G
	cZ = *(*int64)(unsafe.Add(a, uint32(bF+bD)))
	*(*int64)(unsafe.Add(a, uint32(bE))) = cZ
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cJ)
	bG = aw + 9
	if G+bG != l1 {
		aw = bG
		goto Z
	}
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(l3)+1)) = 0
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(co)
	cV = *(*int64)(unsafe.Add(a, uint32(l0)+1))
	*(*int64)(unsafe.Add(a, uint32(l3)+1)) = cV
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(cp)
	goto a
p:
	i = l1 - 8
	s = l0 + 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ay = l1 - 9
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if uint32(ax) < uint32(az) {
		goto aa
	}
	K = az
ab:
	if uint32(K) < 4 {
		goto ac
	}
	k = 0
	aU = K
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = k + i
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = k + s
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bL != bM {
		H = 0
		goto c
	}
	aA = 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(L+aA))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(N+aA))))
	if bN != bO {
		H = aA
		goto c
	}
	aB = 2
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(L+aB))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(N+aB))))
	if bP != bQ {
		H = aB
		goto c
	}
	aV = 3
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(L+aV))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(N+aV))))
	if bR != bS {
		goto L
	}
	aW = 4
	aC = k + aW
	aX = aU - aW
	if 3 < uint32(aX) {
		k = aC
		aU = aX
		goto ad
	}
	O = aC + s
	t = aC + i
ae:
	P = K + i
	if t == P {
		I = P
		J = O
		goto b
	}
	aY = P - t
	Q = t
	R = O
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bT != bU {
		goto ag
	}
	aZ = 1
	a0 = Q + aZ
	if a0 != P {
		Q = a0
		R = R + aZ
		goto af
	}
	I = t + aY
	J = O + aY
	goto b
aa:
	K = ax
	goto ab
ac:
	O = s
	t = i
	goto ae
ag:
	I = Q
	J = R
	goto b
s:
	T = S
	goto t
e:
	v = u + aD + o
	w = u + aE + o
	goto f
u:
	o = aF
	a3 = T
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = o + aE
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	V = o + aD
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bX != bY {
		goto ai
	}
	aI = 1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(U+aI))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(V+aI))))
	if bZ != b0 {
		u = aI
		goto e
	}
	a4 = 2
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(U+a4))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(V+a4))))
	if b1 != b2 {
		goto aj
	}
	a5 = 3
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(U+a5))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(V+a5))))
	if b3 != b4 {
		goto ak
	}
	a6 = 4
	aJ = o + a6
	a7 = a3 - a6
	if 3 < uint32(a7) {
		o = aJ
		a3 = a7
		goto ah
	}
	a8 = aJ + aE
	W = aJ + aD
	X = a8
	a9 = a8
	goto v
ai:
	u = 0
	goto e
aj:
	u = 2
	goto e
ak:
	u = 3
	goto e
x:
	v = Z
	w = aa
	goto f
k:
	*(*int64)(unsafe.Add(a, uint32(c)+10)) = 0
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(cm)
	cU = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+10)) = cU
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(cn)
	goto J
y:
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if b8 <= b7 {
		goto k
	}
	goto z
B:
	ac = ab
	goto C
D:
	bd = ac
	p = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = l + p
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+10))))
	ae = p + f - 8
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if b9 != ca {
		x = 0
		goto j
	}
	be = 1
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ad+11))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ae+be))))
	if cb != cc {
		x = be
		goto j
	}
	bf = 2
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ad+12))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ae+bf))))
	if cd != ce {
		x = bf
		goto j
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ad+13))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ae+3))))
	if cf == cg {
		goto am
	}
	x = 3
j:
	y = x + f + p - 8
	z = l + x + p + 10
	goto h
an:
	ag = af + f - 8
	ah = l + af + 10
	bi = af + (0 - aG)
	goto E
am:
	bg = 4
	af = p + bg
	bh = bd - bg
	if 3 < uint32(bh) {
		bd = bh
		p = af
		goto al
	}
	goto an
G:
	y = aj
	z = ak
	goto h
H:
	cj = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	ck = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if ck <= cj {
		A = f
		goto g
	}
	goto I
N:
	if g == q {
		goto a
	}
	am = 0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = am + d
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(cq)
	bp = 1
	bq = aN + bp
	*(*int64)(unsafe.Add(a, uint32(bq))) = 0
	br = g + am
	cW = *(*int64)(unsafe.Add(a, uint32(br+bp)))
	*(*int64)(unsafe.Add(a, uint32(bq))) = cW
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(cr)
	bs = am + 9
	if g+bs != q {
		am = bs
		goto ao
	}
	goto a
d:
	E = C + D + r
	F = D + j + r
	goto i
S:
	D = 3
	goto d
O:
	an = aO
	goto P
Q:
	ar = C
	as = j
	by = j
	goto T
V:
	E = au
	F = av
	goto i
n:
	*(*int64)(unsafe.Add(a, uint32(d)+1)) = 0
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cG)
	cY = *(*int64)(unsafe.Add(a, uint32(g+1)))
	*(*int64)(unsafe.Add(a, uint32(d)+1)) = cY
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cH)
	aS = g + 9
	G = h
	goto Y
W:
	cC = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	cD = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if cD <= cC {
		goto n
	}
	goto X
l:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+1)) = bK
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(bI)
	c2 = *(*int64)(unsafe.Add(a, uint32(l0+1)))
	*(*int64)(unsafe.Add(a, uint32(l3)+1)) = c2
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*int64)(unsafe.Add(a, uint32(l3)+10)) = bK
	*(*uint8)(unsafe.Add(a, uint32(l3)+9)) = uint8(bI)
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(cO)
	c3 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l3)+10)) = c3
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(l3)+9)) = uint8(cP)
	m.StepsLeft = b
	return
K:
	cK = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	cL = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	if cL <= cK {
		goto l
	}
	goto m
	goto m
}
func Fn2683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var en, c, bR, eo, ep, eq, bS, er, es, et, bT, eu, ev, ew, ex, bU int32
	var bV, bW, bX, bY, bZ, o, b0, V, aU, b1, b2, ey, b3, W, ez, eA int32
	var eB, eC, b4, u, X, eD, b5, eE, eF, b6, b7, b8, b9, ca, cb, C int32
	var i, aV, Y, cc, v, aW, Z, cd, ce, cf, aa, cg, ab, aX, aY, ch int32
	var ac, ad, j, ci, cj, ae, aZ, af, ag, eG, ck, cl, cm, cn, a0, co int32
	var a1, cp, eH, g, eI, cq, eJ, eK, eL, eM, K, a2, ah, cr, w, a3 int32
	var ai, cs, ct, cu, aj, cv, ak, a4, a5, cw, al, am, cx, cy, eN, eO int32
	var f, an, eP, p, eQ, cz, eR, eS, cA, eT, cB, eU, cC, eV, cD, eW int32
	var cE, cF, a6, eX, eY, cG, eZ, cH, cI, cJ, cK, cL, ao, e0, cM, e1 int32
	var e2, cN, e3, cO, e4, e5, D, e6, a7, cP, a8, e7, cQ, a9, ap, e8 int32
	var e9, ba, cR, bb, fa, cS, bc, fb, fc, fd, fe, cT, ff, fg, bd, fh int32
	var fi, fj, fk, fl, L, aq, ar, cU, x, be, as, cV, cW, cX, at, cY int32
	var au, bf, bg, cZ, av, aw, fm, c0, c1, c2, c3, c4, c5, c6, fn, fo int32
	var fp, c7, c8, fq, c9, fr, fs, ft, bh, bi, da, db, k, fu, fv, bj int32
	var fw, bk, fx, fy, fz, fA, fB, E, fC, fD, fE, fF, fG, dc, N, q int32
	var dd, fH, fI, fJ, de, fK, fL, df, bl, y, fM, bm, dg, bn, ax, fN int32
	var O, P, fO, ay, Q, dh, R, bo, fP, bp, bq, fQ, di, az, S, fR int32
	var br, fS, h, fT, dj, e, fU, r, fV, dk, fW, fX, dl, fY, dm, fZ int32
	var dn, f0, do, f1, dp, dq, bs, f2, f3, dr, f4, ds, dt, du, dv, dw int32
	var aA, f5, dx, f6, f7, dy, f8, dz, f9, ga, F, gb, bt, dA, bu, gc int32
	var dB, bv, aB, gd, ge, bw, dC, bx, gf, dD, by, gg, l, d, G, H int32
	var gh, gi, gj, gk, dE, bz, gl, gm, gn, gp, bA, gq, gr, bB, gs, dF int32
	var dG, gt, bC, gu, gv, bD, gw, dH, dI, aC, I, gx, gy, aD, bE, gz int32
	var gA, gB, gC, gD, gE, gF, dJ, gG, dK, dL, dM, dN, gH, gI, dO, gJ int32
	var dP, gK, gL, dQ, dR, gM, gN, gO, gP, gQ, gR, gS, dS, bF, gT, dT int32
	var gU, dU, s, gV, T, gW, dV, gX, gY, gZ, g0, aE, g1, g2, dW, g3 int32
	var g4, g5, dX, g6, g7, aF, g8, dY, dZ, g9, ha, d0, hb, z, d1, d2 int32
	var aG, hc, hd, he, d3, aH, hf, hg, hh, hi, d4, aI, hj, hk, hl, d5 int32
	var aJ, hm, hn, ho, hp, hq, hr, d6, aK, hs, ht, hu, d7, aL, hv, hw int32
	var hx, hy, hz, hA, hB, bG, bH, d8, d9, n, hC, hD, bI, hE, bJ, hF int32
	var hG, hH, hI, hJ, J, hK, hL, hM, hN, hO, ea, U, t, eb, hP, hQ int32
	var hR, ec, hS, hT, hU, hV, hW, hX, hY, hZ, ed, h0, ee, h1, aM, aN int32
	var ef, eg, A, bK, eh, ei, ej, aO, aP, ek, aQ, bL, bM, el, aR, aS int32
	var bN, h2, h3, aT, h4, B int32
	var bO, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik int64
	var il, em, bP, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy int64
	var iz, iA, iB, iC, bQ, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN int64
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3 int64
	var i4, i5, i6, i7, i8 int64
	en = m.G0
	c = en - 512
	m.G0 = c
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bR)+96))))
	if eo != 0 {
		goto E
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	er = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = er | 1024
	es = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if es == 1 {
		goto F
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l0)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	m.StepsLeft = b - 1
	ew = m.T0[ev].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+20)))
	switch l6 {
	case 0:
		goto G
	default:
	case 2:
		o = 545
		goto c
	case 3, 4, 5:
		goto H
	case 6, 7:
		goto I
	case 8:
		goto J
	case 9:
		goto K
	}
	bX = 32
	if l8 != 0 {
		goto L
	}
	bY = 288
M:
	if l7 != 0 {
		goto N
	}
	bZ = bY
O:
	o = bZ
c:
	if ex&1 == 0 {
		u = o
		goto e
	}
	b0 = o & 551
	V = b0 | 16
	if l5 == 0 {
		u = V
		goto e
	}
	if l5&-268435456 == 268435456 {
		goto P
	}
	if base.B2i32(l5&-268238848 != 536870912)|base.B2i32(6 < uint32(l5&65535-91)) != 0 {
		u = V
		goto e
	}
Q:
	u = b0 | 24
e:
	X = 0
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(b5)+33)))
	b6 = base.B2i32(eE&256|eF&64 != X)
	*(*uint8)(unsafe.Add(a, uint32(c)+165)) = uint8(b6)
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = bO
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = bO
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bO
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+768))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+772))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cb
	C = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C
	i = l0 + 624
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Y = i + aV<<5
	h5 = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(Y)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = h8
	cc = c - -64
	if C == X {
		goto m
	}
	if C != 1 {
		goto R
	}
	aY = X
S:
	ch = 5
	ac = cc + aY<<(uint(ch)%32)
	ad = i + (aY+aV+1)&3<<(uint(ch)%32)
	ii = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = il
m:
	j = l0 + 16
	ci = l0 + 948
	cj = 24
	ae = c + cj
	aZ = l0 + 972
	af = c + 360
	ag = c + 192
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(eG)+68))
	cl = l0 + 764
	cm = l0 + 768
	cn = l0 + 760
	a0 = l0 + 756
	co = l0 + 752
	a1 = b6
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = a1 & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+166)) = uint8(cp)
	*(*uint8)(unsafe.Add(a, uint32(c)+334)) = uint8(cp)
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if (l7|l8^1)&eH != 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if g == 0 {
		goto j
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(eI)+68))
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	em = *(*int64)(unsafe.Add(a, uint32(eJ)+32))
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(c)+300)) = bP
	*(*int64)(unsafe.Add(a, uint32(c)+268)) = bP
	*(*int64)(unsafe.Add(a, uint32(c)+236)) = bP
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = eK
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	*(*uint8)(unsafe.Add(a, uint32(c)+172)) = uint8(eL)
	eM = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = eM
	im = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = im
	K = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = K
	a2 = *(*int32)(unsafe.Add(a, uint32(co)))
	ah = i + a2<<5
	in = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(ag))) = in
	io = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(ah)+24))
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = iq
	if K == 0 {
		goto n
	}
	cr = 0
	if K != 1 {
		goto U
	}
	a5 = cr
V:
	cw = 5
	al = c + 232 + a5<<(uint(cw)%32)
	am = i + (a5+a2+1)&3<<(uint(cw)%32)
	iz = *(*int64)(unsafe.Add(a, uint32(am)+24))
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(am)+16))
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(al))) = iC
n:
	cx = 936
	cy = g + cx
	m.StepsLeft = b - 1
	eN = Fn11140(m, cy, c+168, l0+cj, 848, cx)
	a = m.M
	b = m.StepsLeft
	if eN == 0 {
		goto a
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+334)))
	m.StepsLeft = b - 1
	f = Fn2631(m, l0, l1, l5, u, l2, eO, l7, l8)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	eP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = eP&-513 | eQ&512
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	if cz&7 == 1 {
		goto W
	}
	cE = l6 & 254
	if cE == 6 {
		goto X
	}
	cG = cz
Y:
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+33)))
	cH = 2
	cI = cG & 6
	if cI == 4 {
		goto Z
	}
	cJ = 0
aa:
	if cI == 2 {
		goto ab
	}
	cK = cJ
ac:
	cL = eZ&-4 | cK
	ao = cL | 1
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(ao)
	if l6 == 7 {
		goto ad
	}
	e2 = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(e2)
	if cE != 4 {
		goto ae
	}
	cN = ao & 65527
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(cN)
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e3 | 1048576
	if l6 != 5 {
		D = cN
		goto f
	}
	cO = ao & 65523
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(cO)
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+88)))
	e5 = e4 & 65407
	*(*uint16)(unsafe.Add(a, uint32(f)+88)) = uint16(e5)
	D = cO
f:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+33)))
	if e6&16 != 0 {
		goto af
	}
	a7 = 0
	cP = *(*int32)(unsafe.Add(a, uint32(an+16)))
	if cP == a7 {
		a9 = a7
		goto o
	}
	a8 = cP
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+8))))
	if e7 == 4 {
		goto ah
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if cQ != 0 {
		a8 = cQ
		goto ag
	}
	a9 = a7
o:
	ap = a9 | D&-17
ai:
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(ap)
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+33)))
	if e8&32 != 0 {
		goto aj
	}
	ba = 0
	cR = *(*int32)(unsafe.Add(a, uint32(an+16)))
	if cR == ba {
		bc = ba
		goto p
	}
	bb = cR
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bb+8))))
	if fa == 14 {
		goto al
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if cS != 0 {
		bb = cS
		goto ak
	}
	bc = ba
p:
	fb = bc | ap&65503
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(fb)
am:
	fc = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	fd = Fn2734(m, g, 1, fc, f, l3, l4, l6, c+165)
	a = m.M
	b = m.StepsLeft
	if fd == 0 {
		goto an
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+752)))
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+468)) = bQ
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = bQ
	*(*int64)(unsafe.Add(a, uint32(c)+404)) = bQ
	fh = *(*int32)(unsafe.Add(a, uint32(g)+1040))
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = fh
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(g+764))))
	*(*uint8)(unsafe.Add(a, uint32(c)+340)) = uint8(fi)
	fj = *(*int32)(unsafe.Add(a, uint32(g+760)))
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(g+768)))
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(g+772)))
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = fl
	L = *(*int32)(unsafe.Add(a, uint32(g+756)))
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = L
	aq = cy - 312
	ar = aq + bd<<5
	iD = *(*int64)(unsafe.Add(a, uint32(ar)+24))
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(ar)+16))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(af))) = iG
	if L == 0 {
		goto q
	}
	cU = 0
	if L != 1 {
		goto ao
	}
	bg = cU
ap:
	cZ = 5
	av = c + 400 + bg<<(uint(cZ)%32)
	aw = aq + (bg+bd+1)&3<<(uint(cZ)%32)
	iP = *(*int64)(unsafe.Add(a, uint32(aw)+24))
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(aw)+16))
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(av))) = iS
q:
	m.StepsLeft = b - 1
	fm = Fn11140(m, ci, c+336, g+24, 860, 948)
	a = m.M
	b = m.StepsLeft
	if fm == 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+776))
	if c0 == 0 {
		goto r
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+776)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = c0
	if c2 == c1 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, c2)
	a = m.M
	b = m.StepsLeft
r:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+780))
	if c3 == 0 {
		goto s
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+780)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	*(*int32)(unsafe.Add(a, uint32(l0)+780)) = c3
	if c5 == c4 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, c5)
	a = m.M
	b = m.StepsLeft
s:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+960))
	if aZ != c6 {
		goto aq
	}
ar:
	fn = *(*int32)(unsafe.Add(a, uint32(g)+944))
	*(*int32)(unsafe.Add(a, uint32(l0)+956)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(g)+952))
	*(*int32)(unsafe.Add(a, uint32(l0)+964)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(g)+956))
	*(*int32)(unsafe.Add(a, uint32(l0)+968)) = fp
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+948))
	c8 = g + 960
	if c7 == c8 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+960)) = c7
	*(*int32)(unsafe.Add(a, uint32(g)+948)) = c8
	*(*int64)(unsafe.Add(a, uint32(g)+952)) = 137438953472
t:
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ft = *(*int32)(unsafe.Add(a, uint32(l0+632+fs<<5)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ft
	if l9 != 0 {
		goto at
	}
au:
	B = l1
d:
	m.G0 = c + 512
	m.StepsLeft = b
	return B
E:
	ep = 1
	*(*uint8)(unsafe.Add(a, uint32(bR)+76)) = uint8(ep)
	B = 0
	goto d
F:
	m.StepsLeft = b - 1
	et = Fn2651(m, l0, l1, l9)
	a = m.M
	b = m.StepsLeft
	if et != 0 {
		goto av
	}
	bT = 0
aw:
	B = bT
	goto d
av:
	bT = l1
	goto aw
K:
	o = 37
	goto c
J:
	o = 36
	goto c
I:
	o = 291
	goto c
H:
	o = 34
	goto c
G:
	bU = 544
	if l8 != 0 {
		goto ax
	}
	bV = 800
ay:
	if l7 != 0 {
		goto az
	}
	bW = bV
aA:
	o = bW
	goto c
ax:
	bV = bU
	goto ay
az:
	bW = bU
	goto aA
L:
	bY = bX
	goto M
N:
	bZ = bX
	goto O
aB:
	h3 = m.G0
	aT = h3 - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	m.StepsLeft = b - 1
	h4 = Fn10873(m, 8584077, aT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = h4
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aU = l5 & 268435455
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+276))
	if uint32(b2) <= uint32(aU) {
		goto aB
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b1)+272))
	b3 = 2
	W = *(*int32)(unsafe.Add(a, uint32(ey+aU<<(uint(b3)%32))))
	ez = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if uint32(ez) < uint32(b3) {
		u = V
		goto e
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if eA&1 == 0 {
		goto aC
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(W)+12)))
	b4 = eC
aD:
	if b4 == 36 {
		goto Q
	}
	u = V
	goto e
aC:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(W)+12)))
	b4 = eB
	goto aD
R:
	v = c + 96
	aW = X
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = v - 32
	cd = aW + aV
	ce = 3
	cf = 5
	aa = i + (cd+1)&ce<<(uint(cf)%32)
	h9 = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = ic
	cg = 2
	ab = i + (cd+cg)&ce<<(uint(cf)%32)
	id = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(v))) = id
	ie = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(ab)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ih
	aX = aW + cg
	if C&-2 != aX {
		v = v - -64
		aW = aX
		goto aE
	}
	if C&1 == 0 {
		goto m
	}
	aY = aX
	goto S
a:
	ed = 0
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	if h0&4 != 0 {
		B = ed
		goto d
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c)+165)))
	if a1 == ee {
		B = ed
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(b8)
	*(*int32)(unsafe.Add(a, uint32(l0)+1052)) = b7
	*(*int32)(unsafe.Add(a, uint32(l0+772))) = cb
	*(*int32)(unsafe.Add(a, uint32(cm))) = ca
	*(*int32)(unsafe.Add(a, uint32(cn))) = b9
	*(*int32)(unsafe.Add(a, uint32(a0))) = C
	h1 = *(*int32)(unsafe.Add(a, uint32(co)))
	aM = i + h1<<5
	iT = *(*int64)(unsafe.Add(a, uint32(ae)+24))
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = iW
	aN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if aN == 0 {
		goto u
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eg = 0
	if aN != 1 {
		goto aF
	}
	bM = eg
aG:
	el = 5
	aR = i + (bM+ef+1)&3<<(uint(el)%32)
	aS = cc + bM<<(uint(el)%32)
	i5 = *(*int64)(unsafe.Add(a, uint32(aS)+24))
	*(*int64)(unsafe.Add(a, uint32(aR)+24)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	*(*int64)(unsafe.Add(a, uint32(aR)+16)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(aR))) = i8
u:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(bN)+100))
	if h2 != 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(bN)+68)) = ck
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	a1 = ee
	goto T
aJ:
	hX = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = 1
	*(*uint8)(unsafe.Add(a, uint32(hY)+73)) = uint8(hZ)
	goto a
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+334)))
	dj = fT & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+335)) = uint8(dj)
	m.StepsLeft = b - 1
	e = Fn2631(m, l0, l1, l5, u, l2, dj, l7, l8)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = fU&-513 | fV&512
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(e)+68)))
	if dk&7 == 1 {
		goto aK
	}
	dp = l6 & 254
	if dp == 6 {
		goto aL
	}
	dr = dk
aM:
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+33)))
	ds = 2
	dt = dr & 6
	if dt == 4 {
		goto aN
	}
	du = 0
aO:
	if dt == 2 {
		goto aP
	}
	dv = du
aQ:
	dw = f4&-4 | dv
	aA = dw | 1
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(aA)
	if l6 == 7 {
		goto aR
	}
	f7 = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(f7)
	if dp != 4 {
		goto aS
	}
	dy = aA & 65527
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(dy)
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f8 | 1048576
	if l6 != 5 {
		F = dy
		goto g
	}
	dz = aA & 65523
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(dz)
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	ga = f9 & 65407
	*(*uint16)(unsafe.Add(a, uint32(e)+88)) = uint16(ga)
	F = dz
g:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(r)+33)))
	if gb&16 != 0 {
		goto aT
	}
	bt = 0
	dA = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if dA == bt {
		bv = bt
		goto v
	}
	bu = dA
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(bu+8))))
	if gc == 4 {
		goto aV
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if dB != 0 {
		bu = dB
		goto aU
	}
	bv = bt
v:
	aB = bv | F&-17
aW:
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(aB)
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+33)))
	if gd&32 != 0 {
		goto aX
	}
	bw = 0
	dC = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if dC == bw {
		by = bw
		goto w
	}
	bx = dC
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(bx+8))))
	if gf == 14 {
		goto aZ
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if dD != 0 {
		bx = dD
		goto aY
	}
	by = bw
w:
	gg = by | aB&65503
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(gg)
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = l1
	l = 0
	d = c + 336
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	gh = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gh
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = l
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(l)
	gi = *(*int32)(unsafe.Add(a, uint32(G)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(G)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = gk
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = c + 165
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = c + 468
	dE = *(*int32)(unsafe.Add(a, uint32(H)+440))
	*(*int32)(unsafe.Add(a, uint32(H)+440)) = dE + 1
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = l
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = dE
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+4)))
	if gl&4 != 0 {
		goto a1
	}
a2:
	aC = m.G0
	I = aC + -64
	m.G0 = I
	gx = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if gx == -1 {
		goto a3
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(aD)))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if gz&4 != 0 {
		goto a4
	}
a5:
	gU = *(*int32)(unsafe.Add(a, uint32(d)+108))
	m.StepsLeft = b - 1
	dU = Fn3154(m, gU+280, bE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = dU
	s = base.B2i32(dU != 0)
b:
	m.G0 = I - -64
	if s == 0 {
		z = l
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 0
	m.StepsLeft = b - 1
	gV = Fn2716(m, l0, l3, l4, c+508, l6, c+168)
	a = m.M
	b = m.StepsLeft
	if gV == 0 {
		z = l
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(T)+164)))
	if gW != 1 {
		aE = T
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+4)))
	if gX&4 == 0 {
		aE = T
		goto k
	}
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(dV)+68)))
	if gY&7 != 1 {
		aE = T
		goto k
	}
	gZ = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+164)) = uint8(gZ)
	g0 = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = g0
k:
	g1 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+64))
	dW = *(*int32)(unsafe.Add(a, uint32(h)+124))
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if dW == g3 {
		goto a6
	}
	dX = dW
a7:
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+120))
	*(*int32)(unsafe.Add(a, uint32(g6+dX<<2))) = g2
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+124))
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = g7 + 1
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(j)))
	dY = *(*int32)(unsafe.Add(a, uint32(g8)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if dZ&4096 != 0 {
		goto a8
	}
	d0 = dZ
a9:
	if d0&2048 == 0 {
		z = l1
		goto h
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = hb | 2048
	z = l1
h:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+456))
	if c+468 != d1 {
		goto ba
	}
bb:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if d2 != 0 {
		goto bc
	}
bd:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if d3 != 0 {
		goto be
	}
bf:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+428)))
	if hi != 0 {
		goto bg
	}
bh:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	if hr != 0 {
		goto bi
	}
bj:
	hA = *(*int32)(unsafe.Add(a, uint32(d)))
	hB = *(*int32)(unsafe.Add(a, uint32(c)+340))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hB
	if z == 0 {
		goto a
	}
	if l9 == 0 {
		B = z
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	d8 = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	if d8 == 0 {
		goto bk
	}
	t = d8
bl:
	eb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if eb == hP {
		goto bm
	}
	ec = eb
bn:
	hS = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(hS+ec<<2))) = e
	hT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = hT + 1
	B = z
	goto d
U:
	w = c + 264
	a3 = cr
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = w - 32
	cs = a3 + a2
	ct = 3
	cu = 5
	aj = i + (cs+1)&ct<<(uint(cu)%32)
	ir = *(*int64)(unsafe.Add(a, uint32(aj)+24))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = is
	it = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = iu
	cv = 2
	ak = i + (cs+cv)&ct<<(uint(cu)%32)
	iv = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(w))) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(ak)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = iy
	a4 = a3 + cv
	if K&-2 != a4 {
		w = w - -64
		a3 = a4
		goto bo
	}
	if K&1 == 0 {
		goto n
	}
	a5 = a4
	goto V
W:
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(f)+33)))
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(p)+33)))
	cA = eR&-2 | eS&1
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(cA)
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(p)+33)))
	cB = cA&-3 | eT&2
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(cB)
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(p)+33)))
	cC = cB&-5 | eU&4
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(cC)
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(p)+33)))
	cD = cC&-9 | eV&8
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(cD)
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(p)+32)))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(eW)
	D = cD
	goto f
X:
	cF = an + 16
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	if eX != 14 {
		cF = a6 + 4
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = f
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	cG = eY
	goto Y
Z:
	cJ = cH
	goto aa
ab:
	cK = cH
	goto ac
ad:
	e0 = 3
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(e0)
	cM = cL | 5
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(cM)
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e1 | 524288
	D = cM
	goto f
ae:
	D = ao
	goto f
af:
	ap = D | 16
	goto ai
ah:
	a9 = 16
	goto o
aj:
	e9 = ap | 32
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(e9)
	goto am
al:
	bc = 32
	goto p
bq:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(g)+932)) = df
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(bl)+32)) = em
	y = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+8)))
	if y != 0 {
		goto br
	}
	bm = df
bs:
	dg = bm << 2
	bn = y + dg
	ax = bn + bm*84
	if y == 0 {
		goto bt
	}
	fN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1 < uint32(fN) {
		ay = y
		Q = bn
		goto l
	}
	O = y + dg + 84
	P = y + 4
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ax) <= uint32(O) {
		ay = P
		Q = O
		goto l
	}
	fO = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(fO) < 2 {
		O = O + 84
		P = P + 4
		goto bu
	}
	ay = P
	Q = O
l:
	if Q != ax {
		goto bv
	}
bw:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(br)+100))
	if fS != 0 {
		goto bx
	}
by:
	*(*int32)(unsafe.Add(a, uint32(br)+68)) = cq
	goto j
an:
	fe = *(*int32)(unsafe.Add(a, uint32(g)+932))
	if fe != 1 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ff = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cT)+96))))
	if ff == 0 {
		goto bq
	}
	fg = 1
	*(*uint8)(unsafe.Add(a, uint32(cT)+76)) = uint8(fg)
	goto a
ao:
	x = c + 432
	be = cU
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = x - 32
	cV = be + bd
	cW = 3
	cX = 5
	at = aq + (cV+1)&cW<<(uint(cX)%32)
	iH = *(*int64)(unsafe.Add(a, uint32(at)+24))
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(at)+16))
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(as))) = iK
	cY = 2
	au = aq + (cV+cY)&cW<<(uint(cX)%32)
	iL = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(x))) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(au)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = iO
	bf = be + cY
	if L&-2 != bf {
		x = x - -64
		be = bf
		goto bz
	}
	if L&1 == 0 {
		goto q
	}
	bg = bf
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1062(m, c6)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+960)) = aZ
	fq = *(*int32)(unsafe.Add(a, uint32(g)+952))
	c9 = fq << 1
	if c9 == 0 {
		goto t
	}
	fr = *(*int32)(unsafe.Add(a, uint32(g)+948))
	base.MemoryCopy(m, aZ, fr, c9)
	goto t
at:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	da = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if da == 0 {
		goto bA
	}
	q = da
bB:
	dd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dd == fH {
		goto bC
	}
	de = dd
bD:
	fK = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(fK+de<<2))) = f
	fL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = fL + 1
	goto au
bA:
	db = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	k = db + 560
	fu = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if bj == 0 {
		goto bE
	}
	fG = *(*int32)(unsafe.Add(a, uint32(k)+140))
	dc = *(*int32)(unsafe.Add(a, uint32(fG+bj<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(k)+144)) = bj - 1
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = 0
	N = dc
x:
	*(*int32)(unsafe.Add(a, uint32(bi)+20)) = N
	if N == 0 {
		goto a
	}
	q = N
	goto bB
bE:
	fw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bk = fw + 1
	fx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(fx) < uint32(bk) {
		goto bF
	}
bG:
	fz = *(*int32)(unsafe.Add(a, uint32(k)+148))
	if uint32(fz) < uint32(bk) {
		goto bH
	}
bI:
	m.StepsLeft = b - 1
	E = Fn1061(m, 108)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		*(*int64)(unsafe.Add(a, uint32(E)+4)) = 103079215104
		*(*int32)(unsafe.Add(a, uint32(E))) = E + 12
		fC = *(*int32)(unsafe.Add(a, uint32(k)))
		fD = *(*int32)(unsafe.Add(a, uint32(k)+4))
		*(*int32)(unsafe.Add(a, uint32(fC+fD<<2))) = E
		fE = *(*int32)(unsafe.Add(a, uint32(k)+4))
		*(*int32)(unsafe.Add(a, uint32(k)+4)) = fE + 1
		N = E
		goto x
	}
y:
	fF = 1
	*(*uint8)(unsafe.Add(a, uint32(fv)+73)) = uint8(fF)
	N = 0
	goto x
bF:
	m.StepsLeft = b - 1
	fy = Fn2953(m, k, 1)
	a = m.M
	b = m.StepsLeft
	if fy == 0 {
		goto y
	}
	goto bG
bH:
	fA = *(*int32)(unsafe.Add(a, uint32(k)+144))
	m.StepsLeft = b - 1
	fB = Fn2953(m, db+700, bk-fA)
	a = m.M
	b = m.StepsLeft
	if fB == 0 {
		goto y
	}
	goto bI
bC:
	m.StepsLeft = b - 1
	fI = Fn11123(m, q, 1, 32)
	a = m.M
	b = m.StepsLeft
	if fI == 0 {
		goto aJ
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	de = fJ
	goto bD
br:
	bm = int32(1) << (uint(32-fM) % 32)
	goto bs
bt:
	ay = 0
	Q = bn
	goto l
bv:
	dh = ay
	R = Q
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bo == 0 {
		goto z
	}
	fP = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bp = bo - 1
	bq = fP + bo<<3 - 4
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(fQ) < uint32(base.I32_wrap_i64(int64(uint64(em)>>32))) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bp
	di = bp - 1
	if di != -1 {
		bp = di
		bq = bq - 8
		goto bK
	}
z:
	az = dh + 4
	S = R + 84
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ax) <= uint32(S) {
		goto bM
	}
	fR = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(fR) < 2 {
		az = az + 4
		S = S + 84
		goto bL
	}
bM:
	if S != ax {
		dh = az
		R = S
		goto bJ
	}
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(br)+100)) = cq
	goto by
aK:
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(e)+33)))
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(r)+33)))
	dl = fW&-2 | fX&1
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(dl)
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(r)+33)))
	dm = dl&-3 | fY&2
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(dm)
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(r)+33)))
	dn = dm&-5 | fZ&4
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(dn)
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+33)))
	do = dn&-9 | f0&8
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(do)
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(f1)
	F = do
	goto g
aL:
	dq = h + 16
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(dq)))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+8)))
	if f2 != 14 {
		dq = bs + 4
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = e
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+68)))
	dr = f3
	goto aM
aN:
	du = ds
	goto aO
aP:
	dv = ds
	goto aQ
aR:
	f5 = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(f5)
	dx = dw | 5
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(dx)
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f6 | 524288
	F = dx
	goto g
aS:
	F = aA
	goto g
aT:
	aB = F | 16
	goto aW
aV:
	bv = 16
	goto v
aX:
	ge = aB | 32
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(ge)
	goto a0
aZ:
	by = 32
	goto w
bO:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(bz)+68)))
	if gm&6656 != 512 {
		goto A
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bz)+60))
	if gn == 0 {
		goto A
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if gp != 0 {
		goto bP
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bA + 20
	gq = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = gq
	*(*int32)(unsafe.Add(a, uint32(bA)+20)) = c + 360
	gr = *(*int32)(unsafe.Add(a, uint32(G)+80))
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(G)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = gs
	dF = *(*int32)(unsafe.Add(a, uint32(H)+444))
	dG = 1
	*(*int32)(unsafe.Add(a, uint32(H)+444)) = dF + dG
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(dG)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dF
A:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if gt != 0 {
		goto bO
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bC + 20
	gu = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = gu
	*(*int32)(unsafe.Add(a, uint32(bC)+20)) = c + 396
	gv = *(*int32)(unsafe.Add(a, uint32(G)+80))
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(G)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = gw
	dH = *(*int32)(unsafe.Add(a, uint32(H)+444))
	dI = 1
	*(*int32)(unsafe.Add(a, uint32(H)+444)) = dH + dI
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(dI)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = dH
	goto a2
i:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	gy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(I))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, gy, 133, I)
	a = m.M
	b = m.StepsLeft
	s = 0
	goto b
a4:
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+68)))
	if gA&6656 != 512 {
		goto B
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aD)+60))
	if gB == 0 {
		goto B
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if gC == 0 {
		goto i
	}
	gD = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if gD == -1 {
		goto bQ
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	dJ = Fn2640(m, gF, bE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dJ
	if dJ == 0 {
		goto bR
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if gG == 0 {
		goto i
	}
	dK = 0
	dL = aC + -28
	dM = c + 360
	dN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(dN)+60))
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(dN)+68)))
	if gI&6144 != 0 {
		goto bS
	}
	dO = gH
bT:
	m.StepsLeft = b - 1
	Fn2725(m, dL, dM, dO)
	a = m.M
	b = m.StepsLeft
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if gJ == 0 {
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(dP)+60))
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(dP)+68)))
	if gL&6144 != 0 {
		goto bU
	}
	dQ = gK
bV:
	dR = 0
	m.StepsLeft = b - 1
	gM = Fn2726(m, dM, d, dL, dQ, 5, -1, dR)
	a = m.M
	b = m.StepsLeft
	if gM == dR {
		s = dK
		goto b
	}
B:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if gN == 0 {
		goto i
	}
	gO = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if gO == -1 {
		goto bW
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+68))
	gR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	m.StepsLeft = b - 1
	dS = Fn2640(m, gQ, gS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = dS
	bF = 0
	if dS == bF {
		s = bF
		goto b
	}
	gT = *(*int32)(unsafe.Add(a, uint32(d)+100))
	m.StepsLeft = b - 1
	dT = Fn3154(m, gT+280, bE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = dT
	if dT == 0 {
		s = bF
		goto b
	}
	goto a5
bQ:
	gE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, gE, 133, aC+-48)
	a = m.M
	b = m.StepsLeft
	s = 0
	goto b
bR:
	s = 0
	goto b
bS:
	dO = dK
	goto bT
bU:
	dQ = 0
	goto bV
bW:
	gP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, gP, 133, aC+-32)
	a = m.M
	b = m.StepsLeft
	s = 0
	goto b
a6:
	m.StepsLeft = b - 1
	g4 = Fn11120(m, h+116, 8)
	a = m.M
	b = m.StepsLeft
	if g4 == 0 {
		z = l
		goto h
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+124))
	dX = g5
	goto a7
a8:
	g9 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = g9 | 4096
	ha = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	d0 = ha
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn1062(m, d1)
	a = m.M
	b = m.StepsLeft
	goto bb
bc:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+444))
	hc = *(*int32)(unsafe.Add(a, uint32(aG)+420))
	hd = *(*int32)(unsafe.Add(a, uint32(aG)+424))
	*(*int32)(unsafe.Add(a, uint32(hc+hd<<2))) = d2
	he = *(*int32)(unsafe.Add(a, uint32(aG)+424))
	*(*int32)(unsafe.Add(a, uint32(aG)+424)) = he + 1
	goto bd
be:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+436))
	hf = *(*int32)(unsafe.Add(a, uint32(aH)+420))
	hg = *(*int32)(unsafe.Add(a, uint32(aH)+424))
	*(*int32)(unsafe.Add(a, uint32(hf+hg<<2))) = d3
	hh = *(*int32)(unsafe.Add(a, uint32(aH)+424))
	*(*int32)(unsafe.Add(a, uint32(aH)+424)) = hh + 1
	goto bf
bg:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if d4 != 0 {
		goto bX
	}
bY:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+408))
	if d5 != 0 {
		goto bZ
	}
b0:
	hp = *(*int32)(unsafe.Add(a, uint32(c)+396))
	hq = *(*int32)(unsafe.Add(a, uint32(c)+400))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hq
	goto bh
bX:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+412))
	hj = *(*int32)(unsafe.Add(a, uint32(aI)+700))
	hk = *(*int32)(unsafe.Add(a, uint32(aI)+704))
	*(*int32)(unsafe.Add(a, uint32(hj+hk<<2))) = d4
	hl = *(*int32)(unsafe.Add(a, uint32(aI)+704))
	*(*int32)(unsafe.Add(a, uint32(aI)+704)) = hl + 1
	goto bY
bZ:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+404))
	hm = *(*int32)(unsafe.Add(a, uint32(aJ)+140))
	hn = *(*int32)(unsafe.Add(a, uint32(aJ)+144))
	*(*int32)(unsafe.Add(a, uint32(hm+hn<<2))) = d5
	ho = *(*int32)(unsafe.Add(a, uint32(aJ)+144))
	*(*int32)(unsafe.Add(a, uint32(aJ)+144)) = ho + 1
	goto b0
bi:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if d6 != 0 {
		goto b1
	}
b2:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if d7 != 0 {
		goto b3
	}
b4:
	hy = *(*int32)(unsafe.Add(a, uint32(c)+360))
	hz = *(*int32)(unsafe.Add(a, uint32(c)+364))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hz
	goto bj
b1:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+376))
	hs = *(*int32)(unsafe.Add(a, uint32(aK)+700))
	ht = *(*int32)(unsafe.Add(a, uint32(aK)+704))
	*(*int32)(unsafe.Add(a, uint32(hs+ht<<2))) = d6
	hu = *(*int32)(unsafe.Add(a, uint32(aK)+704))
	*(*int32)(unsafe.Add(a, uint32(aK)+704)) = hu + 1
	goto b2
b3:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+368))
	hv = *(*int32)(unsafe.Add(a, uint32(aL)+140))
	hw = *(*int32)(unsafe.Add(a, uint32(aL)+144))
	*(*int32)(unsafe.Add(a, uint32(hv+hw<<2))) = d7
	hx = *(*int32)(unsafe.Add(a, uint32(aL)+144))
	*(*int32)(unsafe.Add(a, uint32(aL)+144)) = hx + 1
	goto b4
bk:
	d9 = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	n = d9 + 560
	hC = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	bI = *(*int32)(unsafe.Add(a, uint32(n)+144))
	if bI == 0 {
		goto b5
	}
	hO = *(*int32)(unsafe.Add(a, uint32(n)+140))
	ea = *(*int32)(unsafe.Add(a, uint32(hO+bI<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = bI - 1
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = 0
	U = ea
C:
	*(*int32)(unsafe.Add(a, uint32(bH)+20)) = U
	if U == 0 {
		goto a
	}
	t = U
	goto bl
b5:
	hE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bJ = hE + 1
	hF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(hF) < uint32(bJ) {
		goto b6
	}
b7:
	hH = *(*int32)(unsafe.Add(a, uint32(n)+148))
	if uint32(hH) < uint32(bJ) {
		goto b8
	}
b9:
	m.StepsLeft = b - 1
	J = Fn1061(m, 108)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		*(*int64)(unsafe.Add(a, uint32(J)+4)) = 103079215104
		*(*int32)(unsafe.Add(a, uint32(J))) = J + 12
		hK = *(*int32)(unsafe.Add(a, uint32(n)))
		hL = *(*int32)(unsafe.Add(a, uint32(n)+4))
		*(*int32)(unsafe.Add(a, uint32(hK+hL<<2))) = J
		hM = *(*int32)(unsafe.Add(a, uint32(n)+4))
		*(*int32)(unsafe.Add(a, uint32(n)+4)) = hM + 1
		U = J
		goto C
	}
D:
	hN = 1
	*(*uint8)(unsafe.Add(a, uint32(hD)+73)) = uint8(hN)
	U = 0
	goto C
b6:
	m.StepsLeft = b - 1
	hG = Fn2953(m, n, 1)
	a = m.M
	b = m.StepsLeft
	if hG == 0 {
		goto D
	}
	goto b7
b8:
	hI = *(*int32)(unsafe.Add(a, uint32(n)+144))
	m.StepsLeft = b - 1
	hJ = Fn2953(m, d9+700, bJ-hI)
	a = m.M
	b = m.StepsLeft
	if hJ == 0 {
		goto D
	}
	goto b9
ca:
	hU = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = 1
	*(*uint8)(unsafe.Add(a, uint32(hV)+73)) = uint8(hW)
	goto a
bm:
	m.StepsLeft = b - 1
	hQ = Fn11123(m, t, 1, 32)
	a = m.M
	b = m.StepsLeft
	if hQ == 0 {
		goto ca
	}
	hR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ec = hR
	goto bn
aF:
	A = c + 96
	bK = eg
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = bK + ef
	ei = 3
	ej = 5
	aO = i + (eh+1)&ei<<(uint(ej)%32)
	aP = A - 32
	iX = *(*int64)(unsafe.Add(a, uint32(aP)+24))
	*(*int64)(unsafe.Add(a, uint32(aO)+24)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(aO))) = i0
	ek = 2
	aQ = i + (eh+ek)&ei<<(uint(ej)%32)
	i1 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(aQ)+16)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(aQ)+24)) = i4
	bL = bK + ek
	if aN&-2 != bL {
		A = A - -64
		bK = bL
		goto cb
	}
	if aN&1 == 0 {
		goto u
	}
	bM = bL
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(bN)+100)) = ck
	goto aI
}
func Fn2868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eo, c, bR, ep, eq, er, bS, es, et, eu, bT, ev, ew, ex, ey, bU int32
	var bV, bW, bX, bY, bZ, o, b0, V, aU, b1, b2, ez, b3, W, eA, eB int32
	var eC, eD, b4, u, X, eE, b5, eF, eG, b6, b7, b8, b9, ca, cb, C int32
	var i, aV, Y, cc, v, aW, Z, cd, ce, cf, aa, cg, ab, aX, aY, ch int32
	var ac, ad, j, ci, cj, ae, aZ, af, ag, eH, ck, cl, cm, cn, a0, co int32
	var a1, cp, eI, g, eJ, cq, eK, eL, eM, eN, K, a2, ah, cr, w, a3 int32
	var ai, cs, ct, cu, aj, cv, ak, a4, a5, cw, al, am, cx, cy, eO, eP int32
	var f, an, eQ, p, eR, cz, eS, eT, cA, eU, cB, eV, cC, eW, cD, eX int32
	var cE, cF, a6, eY, eZ, cG, e0, cH, cI, cJ, cK, cL, ao, e1, cM, e2 int32
	var e3, cN, e4, cO, e5, e6, D, e7, a7, cP, a8, e8, cQ, a9, ap, e9 int32
	var fa, ba, cR, bb, fb, cS, bc, fc, fd, fe, ff, cT, fg, fh, bd, fi int32
	var fj, fk, fl, fm, L, aq, ar, cU, x, be, as, cV, cW, cX, at, cY int32
	var au, bf, bg, cZ, av, aw, fn, c0, c1, c2, c3, c4, c5, c6, fo, fp int32
	var fq, c7, c8, fr, c9, fs, ft, fu, bh, bi, da, db, k, fv, fw, bj int32
	var fx, bk, fy, fz, fA, fB, fC, E, fD, fE, fF, fG, fH, dc, N, q int32
	var dd, fI, fJ, fK, de, fL, fM, df, bl, y, fN, bm, dg, bn, ax, fO int32
	var O, P, fP, ay, Q, dh, R, bo, fQ, bp, bq, fR, di, az, S, fS int32
	var br, fT, h, fU, dj, e, fV, r, fW, dk, fX, fY, dl, fZ, dm, f0 int32
	var dn, f1, do, f2, dp, dq, bs, f3, f4, dr, f5, ds, dt, du, dv, dw int32
	var aA, f6, dx, f7, f8, dy, f9, dz, ga, gb, F, gc, bt, dA, bu, gd int32
	var dB, bv, aB, ge, gf, bw, dC, bx, gg, dD, by, gh, l, d, G, H int32
	var gi, gj, gk, gl, dE, bz, gm, gn, gp, gq, bA, gr, gs, bB, gt, dF int32
	var dG, gu, bC, gv, gw, bD, gx, dH, dI, aC, I, gy, gz, aD, bE, gA int32
	var gB, gC, gD, gE, gF, gG, dJ, gH, dK, dL, dM, dN, gI, gJ, dO, gK int32
	var dP, gL, gM, dQ, dR, gN, gO, gP, gQ, gR, gS, gT, dS, bF, gU, dT int32
	var gV, dU, s, dV, gW, T, gX, dW, gY, gZ, g0, g1, aE, g2, g3, dX int32
	var g4, g5, g6, dY, g7, g8, aF, g9, dZ, d0, ha, hb, d1, hc, z, d2 int32
	var d3, aG, hd, he, hf, d4, aH, hg, hh, hi, hj, d5, aI, hk, hl, hm int32
	var d6, aJ, hn, ho, hp, hq, hr, hs, d7, aK, ht, hu, hv, d8, aL, hw int32
	var hx, hy, hz, hA, hB, hC, bG, bH, d9, ea, n, hD, hE, bI, hF, bJ int32
	var hG, hH, hI, hJ, hK, J, hL, hM, hN, hO, hP, eb, U, t, ec, hQ int32
	var hR, hS, ed, hT, hU, hV, hW, hX, hY, hZ, h0, ee, h1, ef, h2, aM int32
	var aN, eg, eh, A, bK, ei, ej, ek, aO, aP, el, aQ, bL, bM, em, aR int32
	var aS, bN, h3, h4, aT, h5, B int32
	var bO, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il int64
	var im, en, bP, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz int64
	var iA, iB, iC, iD, bQ, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO int64
	var iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4 int64
	var i5, i6, i7, i8, i9 int64
	eo = m.G0
	c = eo - 512
	m.G0 = c
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ep = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bR)+96))))
	if ep != 0 {
		goto E
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(er)+8))
	es = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = es | 1024
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if et == 1 {
		goto F
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	m.StepsLeft = b - 1
	ex = m.T0[ew].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+20)))
	switch l6 {
	case 0:
		goto G
	default:
	case 2:
		o = 545
		goto c
	case 3, 4, 5:
		goto H
	case 6, 7:
		goto I
	case 8:
		goto J
	case 9:
		goto K
	}
	bX = 32
	if l8 != 0 {
		goto L
	}
	bY = 288
M:
	if l7 != 0 {
		goto N
	}
	bZ = bY
O:
	o = bZ
c:
	if ey&1 == 0 {
		u = o
		goto e
	}
	b0 = o & 551
	V = b0 | 16
	if l5 == 0 {
		u = V
		goto e
	}
	if l5&-268435456 == 268435456 {
		goto P
	}
	if base.B2i32(l5&-268238848 != 536870912)|base.B2i32(6 < uint32(l5&65535-91)) != 0 {
		u = V
		goto e
	}
Q:
	u = b0 | 24
e:
	X = 0
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(b5)+33)))
	b6 = base.B2i32(eF&256|eG&64 != X)
	*(*uint8)(unsafe.Add(a, uint32(c)+165)) = uint8(b6)
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = bO
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = bO
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bO
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+768))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+772))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cb
	C = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C
	i = l0 + 624
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Y = i + aV<<5
	h6 = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(Y)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = h9
	cc = c - -64
	if C == X {
		goto m
	}
	if C != 1 {
		goto R
	}
	aY = X
S:
	ch = 5
	ac = cc + aY<<(uint(ch)%32)
	ad = i + (aY+aV+1)&3<<(uint(ch)%32)
	ij = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = il
	im = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = im
m:
	j = l0 + 16
	ci = l0 + 948
	cj = 24
	ae = c + cj
	aZ = l0 + 972
	af = c + 360
	ag = c + 192
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(eH)+68))
	cl = l0 + 764
	cm = l0 + 768
	cn = l0 + 760
	a0 = l0 + 756
	co = l0 + 752
	a1 = b6
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = a1 & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+166)) = uint8(cp)
	*(*uint8)(unsafe.Add(a, uint32(c)+334)) = uint8(cp)
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if (l7|l8^1)&eI != 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if g == 0 {
		goto j
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(eJ)+68))
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	en = *(*int64)(unsafe.Add(a, uint32(eK)+32))
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(c)+300)) = bP
	*(*int64)(unsafe.Add(a, uint32(c)+268)) = bP
	*(*int64)(unsafe.Add(a, uint32(c)+236)) = bP
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = eL
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	*(*uint8)(unsafe.Add(a, uint32(c)+172)) = uint8(eM)
	eN = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = eN
	in = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = in
	K = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = K
	a2 = *(*int32)(unsafe.Add(a, uint32(co)))
	ah = i + a2<<5
	io = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(ag))) = io
	ip = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(ah)+24))
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = ir
	if K == 0 {
		goto n
	}
	cr = 0
	if K != 1 {
		goto U
	}
	a5 = cr
V:
	cw = 5
	al = c + 232 + a5<<(uint(cw)%32)
	am = i + (a5+a2+1)&3<<(uint(cw)%32)
	iA = *(*int64)(unsafe.Add(a, uint32(am)+24))
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(am)+16))
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(al))) = iD
n:
	cx = 936
	cy = g + cx
	m.StepsLeft = b - 1
	eO = Fn11140(m, cy, c+168, l0+cj, 848, cx)
	a = m.M
	b = m.StepsLeft
	if eO == 0 {
		goto a
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+334)))
	m.StepsLeft = b - 1
	f = Fn2631(m, l0, l1, l5, u, l2, eP, l7, l8)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = eQ&-513 | eR&512
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	if cz&7 == 1 {
		goto W
	}
	cE = l6 & 254
	if cE == 6 {
		goto X
	}
	cG = cz
Y:
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+33)))
	cH = 2
	cI = cG & 6
	if cI == 4 {
		goto Z
	}
	cJ = 0
aa:
	if cI == 2 {
		goto ab
	}
	cK = cJ
ac:
	cL = e0&-4 | cK
	ao = cL | 1
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(ao)
	if l6 == 7 {
		goto ad
	}
	e3 = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(e3)
	if cE != 4 {
		goto ae
	}
	cN = ao & 65527
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(cN)
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e4 | 1048576
	if l6 != 5 {
		D = cN
		goto f
	}
	cO = ao & 65523
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(cO)
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+88)))
	e6 = e5 & 65407
	*(*uint16)(unsafe.Add(a, uint32(f)+88)) = uint16(e6)
	D = cO
f:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+33)))
	if e7&16 != 0 {
		goto af
	}
	a7 = 0
	cP = *(*int32)(unsafe.Add(a, uint32(an+16)))
	if cP == a7 {
		a9 = a7
		goto o
	}
	a8 = cP
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+8))))
	if e8 == 4 {
		goto ah
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if cQ != 0 {
		a8 = cQ
		goto ag
	}
	a9 = a7
o:
	ap = a9 | D&-17
ai:
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(ap)
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+33)))
	if e9&32 != 0 {
		goto aj
	}
	ba = 0
	cR = *(*int32)(unsafe.Add(a, uint32(an+16)))
	if cR == ba {
		bc = ba
		goto p
	}
	bb = cR
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(bb+8))))
	if fb == 14 {
		goto al
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if cS != 0 {
		bb = cS
		goto ak
	}
	bc = ba
p:
	fc = bc | ap&65503
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(fc)
am:
	fd = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	fe = Fn2888(m, g, 1, fd, f, l3, l4, l6, c+165)
	a = m.M
	b = m.StepsLeft
	if fe == 0 {
		goto an
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+752)))
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+468)) = bQ
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = bQ
	*(*int64)(unsafe.Add(a, uint32(c)+404)) = bQ
	fi = *(*int32)(unsafe.Add(a, uint32(g)+1040))
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = fi
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(g+764))))
	*(*uint8)(unsafe.Add(a, uint32(c)+340)) = uint8(fj)
	fk = *(*int32)(unsafe.Add(a, uint32(g+760)))
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(g+768)))
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(g+772)))
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = fm
	L = *(*int32)(unsafe.Add(a, uint32(g+756)))
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = L
	aq = cy - 312
	ar = aq + bd<<5
	iE = *(*int64)(unsafe.Add(a, uint32(ar)+24))
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(ar)+16))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(af))) = iH
	if L == 0 {
		goto q
	}
	cU = 0
	if L != 1 {
		goto ao
	}
	bg = cU
ap:
	cZ = 5
	av = c + 400 + bg<<(uint(cZ)%32)
	aw = aq + (bg+bd+1)&3<<(uint(cZ)%32)
	iQ = *(*int64)(unsafe.Add(a, uint32(aw)+24))
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(aw)+16))
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(av))) = iT
q:
	m.StepsLeft = b - 1
	fn = Fn11140(m, ci, c+336, g+24, 860, 948)
	a = m.M
	b = m.StepsLeft
	if fn == 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+776))
	if c0 == 0 {
		goto r
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+776)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = c0
	if c2 == c1 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, c2)
	a = m.M
	b = m.StepsLeft
r:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+780))
	if c3 == 0 {
		goto s
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+780)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	*(*int32)(unsafe.Add(a, uint32(l0)+780)) = c3
	if c5 == c4 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, c5)
	a = m.M
	b = m.StepsLeft
s:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+960))
	if aZ != c6 {
		goto aq
	}
ar:
	fo = *(*int32)(unsafe.Add(a, uint32(g)+944))
	*(*int32)(unsafe.Add(a, uint32(l0)+956)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(g)+952))
	*(*int32)(unsafe.Add(a, uint32(l0)+964)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(g)+956))
	*(*int32)(unsafe.Add(a, uint32(l0)+968)) = fq
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+948))
	c8 = g + 960
	if c7 == c8 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+960)) = c7
	*(*int32)(unsafe.Add(a, uint32(g)+948)) = c8
	*(*int64)(unsafe.Add(a, uint32(g)+952)) = 137438953472
t:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fu = *(*int32)(unsafe.Add(a, uint32(l0+632+ft<<5)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fu
	if l9 != 0 {
		goto at
	}
au:
	B = l1
d:
	m.G0 = c + 512
	m.StepsLeft = b
	return B
E:
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(bR)+76)) = uint8(eq)
	B = 0
	goto d
F:
	m.StepsLeft = b - 1
	eu = Fn2840(m, l0, l1, l9)
	a = m.M
	b = m.StepsLeft
	if eu != 0 {
		goto av
	}
	bT = 0
aw:
	B = bT
	goto d
av:
	bT = l1
	goto aw
K:
	o = 37
	goto c
J:
	o = 36
	goto c
I:
	o = 291
	goto c
H:
	o = 34
	goto c
G:
	bU = 544
	if l8 != 0 {
		goto ax
	}
	bV = 800
ay:
	if l7 != 0 {
		goto az
	}
	bW = bV
aA:
	o = bW
	goto c
ax:
	bV = bU
	goto ay
az:
	bW = bU
	goto aA
L:
	bY = bX
	goto M
N:
	bZ = bX
	goto O
aB:
	h4 = m.G0
	aT = h4 - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	m.StepsLeft = b - 1
	h5 = Fn10873(m, 8584077, aT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = h5
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aU = l5 & 268435455
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+276))
	if uint32(b2) <= uint32(aU) {
		goto aB
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b1)+272))
	b3 = 2
	W = *(*int32)(unsafe.Add(a, uint32(ez+aU<<(uint(b3)%32))))
	eA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if uint32(eA) < uint32(b3) {
		u = V
		goto e
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if eB&1 == 0 {
		goto aC
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(W)+12)))
	b4 = eD
aD:
	if b4 == 36 {
		goto Q
	}
	u = V
	goto e
aC:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(W)+12)))
	b4 = eC
	goto aD
R:
	v = c + 96
	aW = X
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = v - 32
	cd = aW + aV
	ce = 3
	cf = 5
	aa = i + (cd+1)&ce<<(uint(cf)%32)
	ia = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = id
	cg = 2
	ab = i + (cd+cg)&ce<<(uint(cf)%32)
	ie = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(v))) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(ab)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ii
	aX = aW + cg
	if C&-2 != aX {
		v = v - -64
		aW = aX
		goto aE
	}
	if C&1 == 0 {
		goto m
	}
	aY = aX
	goto S
a:
	ee = 0
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	if h1&4 != 0 {
		B = ee
		goto d
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c)+165)))
	if a1 == ef {
		B = ee
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(b8)
	*(*int32)(unsafe.Add(a, uint32(l0)+1052)) = b7
	*(*int32)(unsafe.Add(a, uint32(l0+772))) = cb
	*(*int32)(unsafe.Add(a, uint32(cm))) = ca
	*(*int32)(unsafe.Add(a, uint32(cn))) = b9
	*(*int32)(unsafe.Add(a, uint32(a0))) = C
	h2 = *(*int32)(unsafe.Add(a, uint32(co)))
	aM = i + h2<<5
	iU = *(*int64)(unsafe.Add(a, uint32(ae)+24))
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = iX
	aN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if aN == 0 {
		goto u
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eh = 0
	if aN != 1 {
		goto aF
	}
	bM = eh
aG:
	em = 5
	aR = i + (bM+eg+1)&3<<(uint(em)%32)
	aS = cc + bM<<(uint(em)%32)
	i6 = *(*int64)(unsafe.Add(a, uint32(aS)+24))
	*(*int64)(unsafe.Add(a, uint32(aR)+24)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	*(*int64)(unsafe.Add(a, uint32(aR)+16)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(aR))) = i9
u:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(bN)+100))
	if h3 != 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(bN)+68)) = ck
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	a1 = ef
	goto T
aJ:
	hY = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = 1
	*(*uint8)(unsafe.Add(a, uint32(hZ)+73)) = uint8(h0)
	goto a
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+334)))
	dj = fU & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+335)) = uint8(dj)
	m.StepsLeft = b - 1
	e = Fn2631(m, l0, l1, l5, u, l2, dj, l7, l8)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = fV&-513 | fW&512
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(e)+68)))
	if dk&7 == 1 {
		goto aK
	}
	dp = l6 & 254
	if dp == 6 {
		goto aL
	}
	dr = dk
aM:
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+33)))
	ds = 2
	dt = dr & 6
	if dt == 4 {
		goto aN
	}
	du = 0
aO:
	if dt == 2 {
		goto aP
	}
	dv = du
aQ:
	dw = f5&-4 | dv
	aA = dw | 1
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(aA)
	if l6 == 7 {
		goto aR
	}
	f8 = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(f8)
	if dp != 4 {
		goto aS
	}
	dy = aA & 65527
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(dy)
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f9 | 1048576
	if l6 != 5 {
		F = dy
		goto g
	}
	dz = aA & 65523
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(dz)
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(e)+88)))
	gb = ga & 65407
	*(*uint16)(unsafe.Add(a, uint32(e)+88)) = uint16(gb)
	F = dz
g:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(r)+33)))
	if gc&16 != 0 {
		goto aT
	}
	bt = 0
	dA = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if dA == bt {
		bv = bt
		goto v
	}
	bu = dA
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(bu+8))))
	if gd == 4 {
		goto aV
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if dB != 0 {
		bu = dB
		goto aU
	}
	bv = bt
v:
	aB = bv | F&-17
aW:
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(aB)
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(r)+33)))
	if ge&32 != 0 {
		goto aX
	}
	bw = 0
	dC = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if dC == bw {
		by = bw
		goto w
	}
	bx = dC
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(bx+8))))
	if gg == 14 {
		goto aZ
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if dD != 0 {
		bx = dD
		goto aY
	}
	by = bw
w:
	gh = by | aB&65503
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(gh)
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = l1
	l = 0
	d = c + 336
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	gi = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gi
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = l
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(l)
	gj = *(*int32)(unsafe.Add(a, uint32(G)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(G)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = gl
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = c + 165
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = c + 468
	dE = *(*int32)(unsafe.Add(a, uint32(H)+440))
	*(*int32)(unsafe.Add(a, uint32(H)+440)) = dE + 1
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = l
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = dE
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+4)))
	if gm&4 != 0 {
		goto a1
	}
a2:
	aC = m.G0
	I = aC + -64
	m.G0 = I
	gy = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if gy == -1 {
		goto a3
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(aD)))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if gA&4 != 0 {
		goto a4
	}
a5:
	gV = *(*int32)(unsafe.Add(a, uint32(d)+108))
	m.StepsLeft = b - 1
	dU = Fn3154(m, gV+280, bE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = dU
	s = base.B2i32(dU != 0)
b:
	m.G0 = I - -64
	if s == 0 {
		z = l
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 0
	dV = 0
	m.StepsLeft = b - 1
	gW = Fn2882(m, l0, l3, l4, c+508, l6, c+168, dV)
	a = m.M
	b = m.StepsLeft
	if gW == dV {
		z = l
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(T)+164)))
	if gX != 1 {
		aE = T
		goto k
	}
	dW = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+4)))
	if gY&4 == 0 {
		aE = T
		goto k
	}
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(dW)+68)))
	if gZ&7 != 1 {
		aE = T
		goto k
	}
	g0 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+164)) = uint8(g0)
	g1 = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = g1
k:
	g2 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+64))
	dX = *(*int32)(unsafe.Add(a, uint32(h)+124))
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if dX == g4 {
		goto a6
	}
	dY = dX
a7:
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+120))
	*(*int32)(unsafe.Add(a, uint32(g7+dY<<2))) = g3
	g8 = *(*int32)(unsafe.Add(a, uint32(h)+124))
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = g8 + 1
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(j)))
	dZ = *(*int32)(unsafe.Add(a, uint32(g9)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	if d0&4096 != 0 {
		goto a8
	}
	d1 = d0
a9:
	if d1&2048 == 0 {
		z = l1
		goto h
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = hc | 2048
	z = l1
h:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+456))
	if c+468 != d2 {
		goto ba
	}
bb:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if d3 != 0 {
		goto bc
	}
bd:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if d4 != 0 {
		goto be
	}
bf:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+428)))
	if hj != 0 {
		goto bg
	}
bh:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+392)))
	if hs != 0 {
		goto bi
	}
bj:
	hB = *(*int32)(unsafe.Add(a, uint32(d)))
	hC = *(*int32)(unsafe.Add(a, uint32(c)+340))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hC
	if z == 0 {
		goto a
	}
	if l9 == 0 {
		B = z
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	if d9 == 0 {
		goto bk
	}
	t = d9
bl:
	ec = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ec == hQ {
		goto bm
	}
	ed = ec
bn:
	hT = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(hT+ed<<2))) = e
	hU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = hU + 1
	B = z
	goto d
U:
	w = c + 264
	a3 = cr
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = w - 32
	cs = a3 + a2
	ct = 3
	cu = 5
	aj = i + (cs+1)&ct<<(uint(cu)%32)
	is = *(*int64)(unsafe.Add(a, uint32(aj)+24))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = is
	it = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = iv
	cv = 2
	ak = i + (cs+cv)&ct<<(uint(cu)%32)
	iw = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(w))) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(ak)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = iz
	a4 = a3 + cv
	if K&-2 != a4 {
		w = w - -64
		a3 = a4
		goto bo
	}
	if K&1 == 0 {
		goto n
	}
	a5 = a4
	goto V
W:
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(f)+33)))
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(p)+33)))
	cA = eS&-2 | eT&1
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(cA)
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(p)+33)))
	cB = cA&-3 | eU&2
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(cB)
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(p)+33)))
	cC = cB&-5 | eV&4
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(cC)
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(p)+33)))
	cD = cC&-9 | eW&8
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(cD)
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+32)))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(eX)
	D = cD
	goto f
X:
	cF = an + 16
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	if eY != 14 {
		cF = a6 + 4
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = f
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+68)))
	cG = eZ
	goto Y
Z:
	cJ = cH
	goto aa
ab:
	cK = cH
	goto ac
ad:
	e1 = 3
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(e1)
	cM = cL | 5
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(cM)
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e2 | 524288
	D = cM
	goto f
ae:
	D = ao
	goto f
af:
	ap = D | 16
	goto ai
ah:
	a9 = 16
	goto o
aj:
	fa = ap | 32
	*(*uint16)(unsafe.Add(a, uint32(f)+33)) = uint16(fa)
	goto am
al:
	bc = 32
	goto p
bq:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(g)+932)) = df
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(bl)+32)) = en
	y = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+8)))
	if y != 0 {
		goto br
	}
	bm = df
bs:
	dg = bm << 2
	bn = y + dg
	ax = bn + bm*84
	if y == 0 {
		goto bt
	}
	fO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1 < uint32(fO) {
		ay = y
		Q = bn
		goto l
	}
	O = y + dg + 84
	P = y + 4
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ax) <= uint32(O) {
		ay = P
		Q = O
		goto l
	}
	fP = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(fP) < 2 {
		O = O + 84
		P = P + 4
		goto bu
	}
	ay = P
	Q = O
l:
	if Q != ax {
		goto bv
	}
bw:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(br)+100))
	if fT != 0 {
		goto bx
	}
by:
	*(*int32)(unsafe.Add(a, uint32(br)+68)) = cq
	goto j
an:
	ff = *(*int32)(unsafe.Add(a, uint32(g)+932))
	if ff != 1 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cT)+96))))
	if fg == 0 {
		goto bq
	}
	fh = 1
	*(*uint8)(unsafe.Add(a, uint32(cT)+76)) = uint8(fh)
	goto a
ao:
	x = c + 432
	be = cU
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = x - 32
	cV = be + bd
	cW = 3
	cX = 5
	at = aq + (cV+1)&cW<<(uint(cX)%32)
	iI = *(*int64)(unsafe.Add(a, uint32(at)+24))
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(at)+16))
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(as))) = iL
	cY = 2
	au = aq + (cV+cY)&cW<<(uint(cX)%32)
	iM = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(x))) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(au)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = iP
	bf = be + cY
	if L&-2 != bf {
		x = x - -64
		be = bf
		goto bz
	}
	if L&1 == 0 {
		goto q
	}
	bg = bf
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1062(m, c6)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+960)) = aZ
	fr = *(*int32)(unsafe.Add(a, uint32(g)+952))
	c9 = fr << 1
	if c9 == 0 {
		goto t
	}
	fs = *(*int32)(unsafe.Add(a, uint32(g)+948))
	base.MemoryCopy(m, aZ, fs, c9)
	goto t
at:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	da = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if da == 0 {
		goto bA
	}
	q = da
bB:
	dd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dd == fI {
		goto bC
	}
	de = dd
bD:
	fL = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(fL+de<<2))) = f
	fM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = fM + 1
	goto au
bA:
	db = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	k = db + 560
	fv = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if bj == 0 {
		goto bE
	}
	fH = *(*int32)(unsafe.Add(a, uint32(k)+140))
	dc = *(*int32)(unsafe.Add(a, uint32(fH+bj<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(k)+144)) = bj - 1
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = 0
	N = dc
x:
	*(*int32)(unsafe.Add(a, uint32(bi)+20)) = N
	if N == 0 {
		goto a
	}
	q = N
	goto bB
bE:
	fx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bk = fx + 1
	fy = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(fy) < uint32(bk) {
		goto bF
	}
bG:
	fA = *(*int32)(unsafe.Add(a, uint32(k)+148))
	if uint32(fA) < uint32(bk) {
		goto bH
	}
bI:
	m.StepsLeft = b - 1
	E = Fn1061(m, 108)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		*(*int64)(unsafe.Add(a, uint32(E)+4)) = 103079215104
		*(*int32)(unsafe.Add(a, uint32(E))) = E + 12
		fD = *(*int32)(unsafe.Add(a, uint32(k)))
		fE = *(*int32)(unsafe.Add(a, uint32(k)+4))
		*(*int32)(unsafe.Add(a, uint32(fD+fE<<2))) = E
		fF = *(*int32)(unsafe.Add(a, uint32(k)+4))
		*(*int32)(unsafe.Add(a, uint32(k)+4)) = fF + 1
		N = E
		goto x
	}
y:
	fG = 1
	*(*uint8)(unsafe.Add(a, uint32(fw)+73)) = uint8(fG)
	N = 0
	goto x
bF:
	m.StepsLeft = b - 1
	fz = Fn2953(m, k, 1)
	a = m.M
	b = m.StepsLeft
	if fz == 0 {
		goto y
	}
	goto bG
bH:
	fB = *(*int32)(unsafe.Add(a, uint32(k)+144))
	m.StepsLeft = b - 1
	fC = Fn2953(m, db+700, bk-fB)
	a = m.M
	b = m.StepsLeft
	if fC == 0 {
		goto y
	}
	goto bI
bC:
	m.StepsLeft = b - 1
	fJ = Fn11123(m, q, 1, 32)
	a = m.M
	b = m.StepsLeft
	if fJ == 0 {
		goto aJ
	}
	fK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	de = fK
	goto bD
br:
	bm = int32(1) << (uint(32-fN) % 32)
	goto bs
bt:
	ay = 0
	Q = bn
	goto l
bv:
	dh = ay
	R = Q
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bo == 0 {
		goto z
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bp = bo - 1
	bq = fQ + bo<<3 - 4
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(fR) < uint32(base.I32_wrap_i64(int64(uint64(en)>>32))) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bp
	di = bp - 1
	if di != -1 {
		bp = di
		bq = bq - 8
		goto bK
	}
z:
	az = dh + 4
	S = R + 84
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ax) <= uint32(S) {
		goto bM
	}
	fS = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(fS) < 2 {
		az = az + 4
		S = S + 84
		goto bL
	}
bM:
	if S != ax {
		dh = az
		R = S
		goto bJ
	}
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(br)+100)) = cq
	goto by
aK:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+33)))
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(r)+33)))
	dl = fX&-2 | fY&1
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(dl)
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(r)+33)))
	dm = dl&-3 | fZ&2
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(dm)
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+33)))
	dn = dm&-5 | f0&4
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(dn)
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+33)))
	do = dn&-9 | f1&8
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(do)
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(f2)
	F = do
	goto g
aL:
	dq = h + 16
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(dq)))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+8)))
	if f3 != 14 {
		dq = bs + 4
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = e
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+68)))
	dr = f4
	goto aM
aN:
	du = ds
	goto aO
aP:
	dv = ds
	goto aQ
aR:
	f6 = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(f6)
	dx = dw | 5
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(dx)
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f7 | 524288
	F = dx
	goto g
aS:
	F = aA
	goto g
aT:
	aB = F | 16
	goto aW
aV:
	bv = 16
	goto v
aX:
	gf = aB | 32
	*(*uint16)(unsafe.Add(a, uint32(e)+33)) = uint16(gf)
	goto a0
aZ:
	by = 32
	goto w
bO:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(bz)+68)))
	if gn&6656 != 512 {
		goto A
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bz)+60))
	if gp == 0 {
		goto A
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if gq != 0 {
		goto bP
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bA + 20
	gr = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = gr
	*(*int32)(unsafe.Add(a, uint32(bA)+20)) = c + 360
	gs = *(*int32)(unsafe.Add(a, uint32(G)+80))
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(G)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = gt
	dF = *(*int32)(unsafe.Add(a, uint32(H)+444))
	dG = 1
	*(*int32)(unsafe.Add(a, uint32(H)+444)) = dF + dG
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(dG)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dF
A:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if gu != 0 {
		goto bO
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bC + 20
	gv = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = gv
	*(*int32)(unsafe.Add(a, uint32(bC)+20)) = c + 396
	gw = *(*int32)(unsafe.Add(a, uint32(G)+80))
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(G)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = gx
	dH = *(*int32)(unsafe.Add(a, uint32(H)+444))
	dI = 1
	*(*int32)(unsafe.Add(a, uint32(H)+444)) = dH + dI
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(dI)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = dH
	goto a2
i:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	gz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(I))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, gz, 133, I)
	a = m.M
	b = m.StepsLeft
	s = 0
	goto b
a4:
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+68)))
	if gB&6656 != 512 {
		goto B
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aD)+60))
	if gC == 0 {
		goto B
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if gD == 0 {
		goto i
	}
	gE = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if gE == -1 {
		goto bQ
	}
	gG = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	dJ = Fn2640(m, gG, bE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dJ
	if dJ == 0 {
		goto bR
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if gH == 0 {
		goto i
	}
	dK = 0
	dL = aC + -28
	dM = c + 360
	dN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(dN)+60))
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(dN)+68)))
	if gJ&6144 != 0 {
		goto bS
	}
	dO = gI
bT:
	m.StepsLeft = b - 1
	Fn2725(m, dL, dM, dO)
	a = m.M
	b = m.StepsLeft
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if gK == 0 {
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(dP)+60))
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(dP)+68)))
	if gM&6144 != 0 {
		goto bU
	}
	dQ = gL
bV:
	dR = 0
	m.StepsLeft = b - 1
	gN = Fn2726(m, dM, d, dL, dQ, 5, -1, dR)
	a = m.M
	b = m.StepsLeft
	if gN == dR {
		s = dK
		goto b
	}
B:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if gO == 0 {
		goto i
	}
	gP = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if gP == -1 {
		goto bW
	}
	gR = *(*int32)(unsafe.Add(a, uint32(d)+68))
	gS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	m.StepsLeft = b - 1
	dS = Fn2640(m, gR, gT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = dS
	bF = 0
	if dS == bF {
		s = bF
		goto b
	}
	gU = *(*int32)(unsafe.Add(a, uint32(d)+100))
	m.StepsLeft = b - 1
	dT = Fn3154(m, gU+280, bE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = dT
	if dT == 0 {
		s = bF
		goto b
	}
	goto a5
bQ:
	gF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, gF, 133, aC+-48)
	a = m.M
	b = m.StepsLeft
	s = 0
	goto b
bR:
	s = 0
	goto b
bS:
	dO = dK
	goto bT
bU:
	dQ = 0
	goto bV
bW:
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, gQ, 133, aC+-32)
	a = m.M
	b = m.StepsLeft
	s = 0
	goto b
a6:
	m.StepsLeft = b - 1
	g5 = Fn11120(m, h+116, 8)
	a = m.M
	b = m.StepsLeft
	if g5 == 0 {
		z = l
		goto h
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+124))
	dY = g6
	goto a7
a8:
	ha = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = ha | 4096
	hb = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	d1 = hb
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn1062(m, d2)
	a = m.M
	b = m.StepsLeft
	goto bb
bc:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+444))
	hd = *(*int32)(unsafe.Add(a, uint32(aG)+420))
	he = *(*int32)(unsafe.Add(a, uint32(aG)+424))
	*(*int32)(unsafe.Add(a, uint32(hd+he<<2))) = d3
	hf = *(*int32)(unsafe.Add(a, uint32(aG)+424))
	*(*int32)(unsafe.Add(a, uint32(aG)+424)) = hf + 1
	goto bd
be:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+436))
	hg = *(*int32)(unsafe.Add(a, uint32(aH)+420))
	hh = *(*int32)(unsafe.Add(a, uint32(aH)+424))
	*(*int32)(unsafe.Add(a, uint32(hg+hh<<2))) = d4
	hi = *(*int32)(unsafe.Add(a, uint32(aH)+424))
	*(*int32)(unsafe.Add(a, uint32(aH)+424)) = hi + 1
	goto bf
bg:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if d5 != 0 {
		goto bX
	}
bY:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+408))
	if d6 != 0 {
		goto bZ
	}
b0:
	hq = *(*int32)(unsafe.Add(a, uint32(c)+396))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+400))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hr
	goto bh
bX:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+412))
	hk = *(*int32)(unsafe.Add(a, uint32(aI)+700))
	hl = *(*int32)(unsafe.Add(a, uint32(aI)+704))
	*(*int32)(unsafe.Add(a, uint32(hk+hl<<2))) = d5
	hm = *(*int32)(unsafe.Add(a, uint32(aI)+704))
	*(*int32)(unsafe.Add(a, uint32(aI)+704)) = hm + 1
	goto bY
bZ:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+404))
	hn = *(*int32)(unsafe.Add(a, uint32(aJ)+140))
	ho = *(*int32)(unsafe.Add(a, uint32(aJ)+144))
	*(*int32)(unsafe.Add(a, uint32(hn+ho<<2))) = d6
	hp = *(*int32)(unsafe.Add(a, uint32(aJ)+144))
	*(*int32)(unsafe.Add(a, uint32(aJ)+144)) = hp + 1
	goto b0
bi:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if d7 != 0 {
		goto b1
	}
b2:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if d8 != 0 {
		goto b3
	}
b4:
	hz = *(*int32)(unsafe.Add(a, uint32(c)+360))
	hA = *(*int32)(unsafe.Add(a, uint32(c)+364))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hA
	goto bj
b1:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+376))
	ht = *(*int32)(unsafe.Add(a, uint32(aK)+700))
	hu = *(*int32)(unsafe.Add(a, uint32(aK)+704))
	*(*int32)(unsafe.Add(a, uint32(ht+hu<<2))) = d7
	hv = *(*int32)(unsafe.Add(a, uint32(aK)+704))
	*(*int32)(unsafe.Add(a, uint32(aK)+704)) = hv + 1
	goto b2
b3:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+368))
	hw = *(*int32)(unsafe.Add(a, uint32(aL)+140))
	hx = *(*int32)(unsafe.Add(a, uint32(aL)+144))
	*(*int32)(unsafe.Add(a, uint32(hw+hx<<2))) = d8
	hy = *(*int32)(unsafe.Add(a, uint32(aL)+144))
	*(*int32)(unsafe.Add(a, uint32(aL)+144)) = hy + 1
	goto b4
bk:
	ea = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	n = ea + 560
	hD = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	bI = *(*int32)(unsafe.Add(a, uint32(n)+144))
	if bI == 0 {
		goto b5
	}
	hP = *(*int32)(unsafe.Add(a, uint32(n)+140))
	eb = *(*int32)(unsafe.Add(a, uint32(hP+bI<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = bI - 1
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = 0
	U = eb
C:
	*(*int32)(unsafe.Add(a, uint32(bH)+20)) = U
	if U == 0 {
		goto a
	}
	t = U
	goto bl
b5:
	hF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bJ = hF + 1
	hG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(hG) < uint32(bJ) {
		goto b6
	}
b7:
	hI = *(*int32)(unsafe.Add(a, uint32(n)+148))
	if uint32(hI) < uint32(bJ) {
		goto b8
	}
b9:
	m.StepsLeft = b - 1
	J = Fn1061(m, 108)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		*(*int64)(unsafe.Add(a, uint32(J)+4)) = 103079215104
		*(*int32)(unsafe.Add(a, uint32(J))) = J + 12
		hL = *(*int32)(unsafe.Add(a, uint32(n)))
		hM = *(*int32)(unsafe.Add(a, uint32(n)+4))
		*(*int32)(unsafe.Add(a, uint32(hL+hM<<2))) = J
		hN = *(*int32)(unsafe.Add(a, uint32(n)+4))
		*(*int32)(unsafe.Add(a, uint32(n)+4)) = hN + 1
		U = J
		goto C
	}
D:
	hO = 1
	*(*uint8)(unsafe.Add(a, uint32(hE)+73)) = uint8(hO)
	U = 0
	goto C
b6:
	m.StepsLeft = b - 1
	hH = Fn2953(m, n, 1)
	a = m.M
	b = m.StepsLeft
	if hH == 0 {
		goto D
	}
	goto b7
b8:
	hJ = *(*int32)(unsafe.Add(a, uint32(n)+144))
	m.StepsLeft = b - 1
	hK = Fn2953(m, ea+700, bJ-hJ)
	a = m.M
	b = m.StepsLeft
	if hK == 0 {
		goto D
	}
	goto b9
ca:
	hV = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = 1
	*(*uint8)(unsafe.Add(a, uint32(hW)+73)) = uint8(hX)
	goto a
bm:
	m.StepsLeft = b - 1
	hR = Fn11123(m, t, 1, 32)
	a = m.M
	b = m.StepsLeft
	if hR == 0 {
		goto ca
	}
	hS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ed = hS
	goto bn
aF:
	A = c + 96
	bK = eh
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = bK + eg
	ej = 3
	ek = 5
	aO = i + (ei+1)&ej<<(uint(ek)%32)
	aP = A - 32
	iY = *(*int64)(unsafe.Add(a, uint32(aP)+24))
	*(*int64)(unsafe.Add(a, uint32(aO)+24)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(aO))) = i1
	el = 2
	aQ = i + (ei+el)&ej<<(uint(ek)%32)
	i2 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(aQ)+16)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(aQ)+24)) = i5
	bL = bK + el
	if aN&-2 != bL {
		A = A - -64
		bK = bL
		goto cb
	}
	if aN&1 == 0 {
		goto u
	}
	bM = bL
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(bN)+100)) = ck
	goto aI
}
func Fn3564(m *base.Module, l0 int32, l1 int32) int32 {
	var ar uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, f0, e, d, bf, bg, f1, as, bh, at, bi, f2, r, bj, f3, au int32
	var bk, f4, f5, av, bl, bm, bn, aw, Q, bo, f6, bp, bq, f7, f8, R int32
	var S, br, f9, ga, gb, bs, bt, bu, bv, ax, T, bw, bx, gc, ay, by int32
	var bz, gd, ge, gf, gg, gh, U, gi, bA, gj, gk, gl, bB, bC, gm, l int32
	var bD, az, bE, gn, gp, V, aA, gq, gr, gs, gt, gu, gv, gw, gx, bF int32
	var s, gy, aB, gz, gA, gB, gC, bG, gD, gE, gF, t, gG, gH, W, gI int32
	var gJ, gK, gL, gM, gN, gO, gP, aC, bH, bI, bJ, aD, bK, bL, bM, A int32
	var gQ, gR, gS, bN, gT, gU, gV, bO, bP, bQ, gW, X, Y, bR, bS, bT int32
	var bU, bV, bW, bX, aE, B, g, aF, Z, aG, aa, aH, ab, C, bY, aI int32
	var aJ, aK, ac, gX, bZ, b0, gY, gZ, g0, g1, g2, ad, g3, b1, g4, g5 int32
	var D, c, b2, g6, b3, b4, g7, g8, g9, b5, b6, E, b7, b8, ha, b9 int32
	var ca, hb, hc, cb, hd, he, cc, cd, ce, cf, hf, hg, cg, ch, ci, hh int32
	var cj, hi, hj, hk, ae, hl, hm, hn, ho, ck, aL, n, cl, cm, hp, cn int32
	var hq, co, cp, af, ag, cq, cr, hr, aM, hs, cs, ct, ht, aN, hu, hv int32
	var hw, ah, hx, hy, hz, j, aO, hA, hB, hC, cu, hD, cv, cw, cx, cy int32
	var hE, hF, cz, cA, cB, hG, cC, hH, hI, w, cD, hJ, hK, cE, cF, cG int32
	var cH, hL, hM, cI, cJ, cK, hN, cL, hO, hP, aP, cM, hQ, hR, cN, hS int32
	var cO, hT, x, cP, hU, hV, cQ, cR, cS, cT, hW, hX, cU, cV, cW, hY int32
	var cX, hZ, h0, aQ, cY, h1, h2, cZ, h3, c0, h4, h5, c1, c2, c3, c4 int32
	var h6, h7, c5, c6, c7, h8, c8, h9, c9, ia, ib, da, db, dc, dd, ic int32
	var id, de, df, dg, ie, dh, ig, ih, aR, di, ii, ij, dj, ik, dk, il int32
	var im, dl, dm, dn, do, in, io, ip, iq, F, dp, dq, dr, ds, ir, is int32
	var dt, du, dv, it, dw, iu, iv, dx, dy, iw, G, ix, dz, dA, dB, dC int32
	var iy, iz, dD, dE, dF, iA, dG, iB, dH, dI, dJ, iC, dK, iD, iE, iF int32
	var H, dL, dM, dN, dO, iG, iH, dP, dQ, dR, iI, dS, iJ, iK, dT, dU int32
	var iL, I, iM, dV, dW, dX, dY, iN, iO, dZ, d0, d1, iP, d2, iQ, d3 int32
	var d4, iR, iS, d5, d6, J, d7, d8, iT, d9, ea, iU, iV, eb, ec, iW int32
	var aS, iX, iY, iZ, ai, i0, i1, i2, i3, ed, ee, ef, eg, i4, i5, eh int32
	var ei, ej, i6, ek, i7, i8, i9, ja, el, em, en, eo, jb, jc, ep, eq int32
	var er, jd, es, je, jf, et, aT, o, eu, ev, jg, ew, jh, ex, ey, aj int32
	var ak, ez, eA, ji, jj, p, eB, eC, eD, eE, jk, jl, eF, eG, eH, jm int32
	var eI, jn, jo, K, eJ, eK, eL, eM, jp, jq, eN, eO, eP, jr, eQ, js int32
	var jt, eR, eS, ju, L, jv, eT, eU, eV, eW, jw, jx, eX, eY, eZ, jy int32
	var e0, jz, jA, aU, e1, e2, jB, jC, jD, jE, jF, jG, e3, aV, q, e4 int32
	var e5, jH, e6, jI, e7, e8, al, am, e9, fa, jJ, aW, an, fb, fc, N int32
	var aX, fd, fe, ff, jK, aY, jL, aZ, fg, jM, fh, jN, jO, jP, h, O int32
	var a0, fi, jQ, ao, fj, fk, jR, u, fl, jS, y, jT, jU, fm, jV, jW int32
	var fn, fo, jX, jY, jZ, a1, j0, fp, fq, fr, j1, j2, fs, ft, j3, j4 int32
	var j5, a2, fu, fv, k, j6, v, fw, j7, z, j8, j9, fx, ka, kb, fy int32
	var fz, kc, kd, ke, a3, kf, fA, fB, fC, kg, kh, fD, fE, ki, kj, kk int32
	var fF, fG, kl, km, a4, kn, ko, kp, fH, fI, fJ, kq, kr, a5, ks, kt int32
	var ku, kv, kw, ap, kx, ky, kz, a6, a7, a8, a9, ba, aq, fK, fL, P int32
	var bb, fM, fN, fO, kA, bc, kB, bd, fP, kC, fQ, kD, kE, f int32
	var kF, fR, fS, fT, fU, kG, kH, kI, kJ, kK, fV, fW, fX, fY, kL, kM int64
	var kN, kO, be, fZ, kP int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gu, gx, gK, gN, gS, gV, g9, hc, hg, hi, hu, hF, hH, hM, hO, hX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hZ, h7, h9, id, ig, io, ip, is, iu, iz, iB, iD, iE, iH, iJ, iO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iQ, iS, iV, iX, i5, i7, jc, je, jl, jn, jq, js, jx, jz, jL, jY
	_, _, _, _, _, _, _, _ = jZ, j2, j4, kd, ke, kh, kj, kB
	i = 0
	f0 = m.G0
	e = f0 - 16
	m.G0 = e
	d = l0 + 36
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(bf+bg<<2-4))))
	if f1&7 == i {
		goto S
	}
	kF = *(*int64)(unsafe.Add(a, uint32(l1)))
	fR = kF - 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = fR
	if 0 < fR {
		goto x
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if gc&1 != 0 {
		goto x
	}
	ay = 0
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if by == 1 {
		f = ay
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bz == 0 {
		goto y
	}
	gd = 0
	ge = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bz)))))
	if ge == gd {
		goto y
	}
	gf = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(gf)
y:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if gg != 0 {
		f = ay
		goto c
	}
	if by == 0 {
		goto T
	}
U:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 1000
x:
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bB = 1
	bC = gl - bB
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bC
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, uint32(gm+bC<<2)))
	switch l&7 - bB {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8594971
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
z:
	B = bR
	aF = bS
	aG = bT
	aH = bU
	C = bV
	aI = bW
	aK = bX
	aE = B
	g = aF
	Z = aG
	aa = aH
	ab = C
	bY = aI
	aJ = aK
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == 0 {
		goto Z
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	eB = int32(uint32(p) >> 3)
	eC = int32(1) << (uint(eB) % 32)
	eD = p&-1048576 | 64
	eE = eD + int32(uint32(p)>>6)&16380 - 256
	jk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eE)))))
	if eC&jk != 0 {
		goto f
	}
	if jj == 2 {
		goto aa
	}
	eF = 1
	eG = eB&131071 + eF
	eH = eD + int32(uint32(eG)>>3)&32764 - 256
	jm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eH)))))
	eI = eF << (uint(eG) % 32)
	if jm&eI != 0 {
		goto f
	}
	jn = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eH))), base.Ui32(eI)))
ab:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	eJ = int32(uint32(K) >> 3)
	eK = int32(1) << (uint(eJ) % 32)
	eL = K&-1048576 | 64
	eM = eL + int32(uint32(K)>>6)&16380 - 256
	jp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eM)))))
	if eK&jp != 0 {
		goto o
	}
	if jo == 2 {
		goto ac
	}
	eN = 1
	eO = eJ&131071 + eN
	eP = eL + int32(uint32(eO)>>3)&32764 - 256
	jr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eP)))))
	eQ = eN << (uint(eO) % 32)
	if jr&eQ != 0 {
		goto o
	}
	js = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eP))), base.Ui32(eQ)))
ad:
	jt = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if eR != 0 {
		goto ae
	}
af:
	eS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(eS) < 2 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3538(m, l0, eS)
	a = m.M
	b = m.StepsLeft
o:
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if ju&16 == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if L == 0 {
		goto f
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	eT = int32(uint32(L) >> 3)
	eU = int32(1) << (uint(eT) % 32)
	eV = L&-1048576 | 64
	eW = eV + int32(uint32(L)>>6)&16380 - 256
	jw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eW)))))
	if eU&jw != 0 {
		goto f
	}
	if jv == 2 {
		goto ag
	}
	eX = 1
	eY = eT&131071 + eX
	eZ = eV + int32(uint32(eY)>>3)&32764 - 256
	jy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eZ)))))
	e0 = eX << (uint(eY) % 32)
	if jy&e0 != 0 {
		goto f
	}
	jz = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eZ))), base.Ui32(e0)))
ah:
	m.StepsLeft = b - 1
	Fn3549(m, l0, L)
	a = m.M
	b = m.StepsLeft
f:
	jA = *(*int32)(unsafe.Add(a, uint32(p)))
	aU = *(*int32)(unsafe.Add(a, uint32(jA)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if e1 == 0 {
		goto p
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+36))
	if e2 == 0 {
		goto p
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if jB != 0 {
		goto ai
	}
	jC = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+36))
	m.StepsLeft = b - 1
	m.T0[jE].(func(*base.Module, int32, int32))(m, l0, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
p:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+6)))
	if jF&4 != 0 {
		goto aj
	}
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(e3+6) <= uint32(jG) {
		goto B
	}
	aV = 1
	q = aV << (uint(0-base.I32_clz(e3+5)) % 32)
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q == e4 {
		al = q
		am = aV
		goto q
	}
	e5 = 0
	if 1073741823 < uint32(q) {
		goto ak
	}
	jH = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	e6 = Fn1064(m, jH, q<<2)
	a = m.M
	b = m.StepsLeft
	if e6 == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(q) < uint32(e7) {
		goto am
	}
	e8 = q
an:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e8
	al = q
	am = 1
q:
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fa = al - e9
	if fa != 0 {
		goto ao
	}
ap:
	if am != 0 {
		goto B
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fb = an + 5352
	m.StepsLeft = b - 1
	fc = Fn1044(m, fb)
	a = m.M
	b = m.StepsLeft
	if fc == 0 {
		goto aq
	}
	jN = m.G1
	*(*int32)(unsafe.Add(a, uint32(jN+40))) = fc
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bR = 1
	bS = l & -8
	bT = i
	bU = i
	bV = i
	bW = i
	bX = i
	goto z
i:
	bR = 0
	bS = i
	bT = X
	bU = r
	bV = int32(uint32(bi) >> (uint(as) % 32))
	bW = Y
	bX = bj
	goto z
as:
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(bQ-12)))
	X = gW
	Y = bQ
	goto i
S:
	as = 2
	bh = bg - as
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bh
	at = bf + bh<<(uint(as)%32)
	bi = *(*int32)(unsafe.Add(a, uint32(at)))
	f2 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	r = f2 & -8
	bj = bi & 3
	switch bj - 1 {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
	default:
		X = i
		Y = at
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bo = 48
	if Q&bo == bo {
		goto au
	}
	bp = 1023
	bq = int32(uint32(Q)>>11) & bp
	if bq != bp {
		T = bq
		goto C
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f8+5))))
	S = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if S == 0 {
		ax = R
		goto D
	}
	br = Q&15 - 1
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if f9&8 != 0 {
		goto av
	}
	gb = *(*int32)(unsafe.Add(a, uint32(S+br<<2)+44))
	bs = gb
aw:
	bt = int32(uint32(bs) >> 8)
	if bt == 16777215 {
		ax = R
		goto D
	}
	bu = bt + 1
	if uint32(R) < uint32(bu) {
		goto ax
	}
	bv = R
ay:
	ax = bv
D:
	T = ax
C:
	bw = T - int32(uint32(Q)>>6)&31
	if uint32(bw) <= uint32(T) {
		goto az
	}
	bx = 0
aA:
	X = bx
	Y = bn
	goto i
at:
	f3 = *(*int32)(unsafe.Add(a, uint32(r)))
	au = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	bk = 48
	if au&bk == bk {
		goto aB
	}
	av = int32(uint32(au)>>11) & 1023
aC:
	bl = int32(uint32(au)>>6) & 31
	if uint32(av) < uint32(bl) {
		goto aD
	}
	bm = bl
aE:
	X = bm
	Y = r + 16
	goto i
aB:
	f4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4-12)))
	av = f5
	goto aC
aD:
	bm = av
	goto aE
au:
	f6 = *(*int32)(unsafe.Add(a, uint32(bn-12)))
	T = f6
	goto C
av:
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(S+br<<1)+36)))
	bs = ga
	goto aw
ax:
	bv = bu
	goto ay
az:
	bx = bw
	goto aA
T:
	gh = m.G0
	U = gh - 16
	m.G0 = U
	gi = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	bA = Fn918(m, gi, 1, U+8)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	fS = *(*int64)(unsafe.Add(a, uint32(U)+8))
	fT = 1000000000
	fU = base.I64_div_u_s(fS, fT)
	*(*int64)(unsafe.Add(a, uint32(e))) = fU
	kG = fS - fU*fT
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(kG)
aG:
	m.G0 = U + 16
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if gk != 0 {
		goto ar
	}
	kH = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	kI = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	kJ = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(kH) <= uint64(kI+kJ*1000000000) {
		f = ay
		goto c
	}
	goto U
aF:
	gj = m.G1
	*(*int32)(unsafe.Add(a, uint32(gj+40))) = bA
	goto aG
Y:
	t = l & -8
	if t == 0 {
		W = i
		goto E
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gG != 0 {
		W = i
		goto E
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = gH
	W = l0
E:
	gI = *(*int32)(unsafe.Add(a, uint32(l0)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	m.StepsLeft = b - 1
	gK = m.T0[gJ].(func(*base.Module, int32, int32, int32) int32)(m, l0, t+8, 8471142)
	a = m.M
	b = m.StepsLeft
	gL = *(*int32)(unsafe.Add(a, uint32(l0)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+12))
	m.StepsLeft = b - 1
	gN = m.T0[gM].(func(*base.Module, int32, int32, int32) int32)(m, l0, t+12, 8429445)
	a = m.M
	b = m.StepsLeft
	gO = *(*int32)(unsafe.Add(a, uint32(l0)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+48))
	m.StepsLeft = b - 1
	m.T0[gP].(func(*base.Module, int32, int32, int32, int32))(m, e, l0, t+48, 8536707)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aC == 0 {
		goto F
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bH == 0 {
		goto F
	}
	bI = aC + 8
	if bI != 0 {
		goto aH
	}
	bJ = 4
aI:
	aD = bJ
	bK = bH
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3526(m, l0, aD)
	a = m.M
	b = m.StepsLeft
	bL = bK - 1
	if bL != 0 {
		aD = aD + 4
		bK = bL
		goto aJ
	}
F:
	bM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	A = bM & -4
	switch bM&3 - 1 {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto g
	default:
	}
	m.StepsLeft = b - 1
	Fn4975(m, A, l0)
	a = m.M
	b = m.StepsLeft
g:
	bP = 1
	if W == 0 {
		f = bP
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(W)+104)) = 0
	f = bP
	goto c
X:
	s = l & -8
	if s != 0 {
		goto aM
	}
aN:
	aB = 1
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(s)+29)))
	if gz&aB != 0 {
		f = aB
		goto c
	}
	gA = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if gA != 0 {
		goto h
	}
	gB = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if gB == 0 {
		f = aB
		goto c
	}
	goto h
W:
	bD = l & -1048576
	az = 0
	bE = l & -8
	if bE == az {
		V = az
		goto G
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gn != 0 {
		V = az
		goto G
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bD)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = gp
	V = l0
G:
	aA = *(*int32)(unsafe.Add(a, uint32(bE)))
	gq = *(*int32)(unsafe.Add(a, uint32(bD)+32))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+16)))
	if gr != 1 {
		goto aO
	}
	if aA == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	gv = *(*int32)(unsafe.Add(a, uint32(l0)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+24))
	m.StepsLeft = b - 1
	gx = m.T0[gw].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, 8470205)
	a = m.M
	b = m.StepsLeft
H:
	bF = 1
	if V == 0 {
		f = bF
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(V)+104)) = 0
	f = bF
	goto c
aO:
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	gs = *(*int32)(unsafe.Add(a, uint32(l0)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+28))
	m.StepsLeft = b - 1
	gu = m.T0[gt].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, 8479317)
	a = m.M
	b = m.StepsLeft
	goto H
aP:
	gC = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = gC
	bG = 1
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(s)+29)))
	if gD&bG == 0 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	f = bG
	goto c
aM:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gy == 0 {
		goto aP
	}
	goto aN
aQ:
	gE = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if gE != 0 {
		goto h
	}
	gF = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if gF != 0 {
		goto h
	}
	goto aR
aH:
	bJ = bI
	goto aI
aL:
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	gT = *(*int32)(unsafe.Add(a, uint32(l0)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+8))
	m.StepsLeft = b - 1
	gV = m.T0[gU].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, 8508424)
	a = m.M
	b = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if bO == A {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bO | 2
	goto g
aK:
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+16))
	m.StepsLeft = b - 1
	gS = m.T0[gR].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, 8409743)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if bN == A {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bN | 1
	goto g
aS:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fK = aq + 5352
	m.StepsLeft = b - 1
	fL = Fn1044(m, fK)
	a = m.M
	b = m.StepsLeft
	if fL == 0 {
		goto aT
	}
	kD = m.G1
	*(*int32)(unsafe.Add(a, uint32(kD+40))) = fL
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
I:
	goto aS
J:
	B = 1
	aF = c
	C = D
	aE = B
	g = aF
	ab = C
	goto A
r:
	B = 0
	aG = a6
	aH = g
	C = a7
	aI = a8
	aK = a9
	aE = B
	Z = aG
	aa = aH
	ab = C
	bY = aI
	aJ = aK
	goto A
aU:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
s:
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ap = 2
	*(*int32)(unsafe.Add(a, uint32(kv+kw<<(uint(ap)%32)))) = ac<<(uint(ap)%32) | aJ
	kx = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ky = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(kx+ky<<(uint(ap)%32))+4)) = aa
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = kz + ap
	f = 0
	goto c
Z:
	if uint32(Z) <= uint32(ab) {
		goto aV
	}
	ac = ab
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kK = *(*int64)(unsafe.Add(a, uint32(l1)))
	fV = kK - 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = fV
	if 0 < fV {
		goto K
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if gX&1 != 0 {
		goto K
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if bZ == 1 {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b0 == 0 {
		goto L
	}
	gY = 0
	gZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b0)))))
	if gZ == gY {
		goto L
	}
	g0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(g0)
L:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if g1 != 0 {
		goto s
	}
	if bZ == 0 {
		goto aX
	}
aY:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 1000
K:
	D = ac + 1
	be = *(*int64)(unsafe.Add(a, uint32(bY+ac<<3)))
	if uint64(be) < 18446743571198377984 {
		goto b
	}
	c = base.I32_wrap_i64(be)
	fZ = int64(uint64(be+498216206336) >> 32)
	if uint64(fZ) <= 3 {
		goto aZ
	}
	j = c & -1048576
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if aO == 0 {
		goto a0
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c-8)))
	cu = hC & 3
a1:
	switch cu {
	case 0:
		goto a2
	case 1:
		goto a3
	case 2:
		goto a4
	case 3:
		goto a5
	case 4:
		goto a6
	case 5:
		goto a7
	default:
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
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8611737
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	f = 1
	goto c
be:
	f = 1
	goto c
aX:
	g2 = m.G0
	ad = g2 - 16
	m.G0 = ad
	g3 = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	b1 = Fn918(m, g3, 1, ad+8)
	a = m.M
	b = m.StepsLeft
	if b1 != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	fW = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	fX = 1000000000
	fY = base.I64_div_u_s(fW, fX)
	*(*int64)(unsafe.Add(a, uint32(e))) = fY
	kL = fW - fY*fX
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(kL)
bg:
	m.G0 = ad + 16
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if g5 != 0 {
		goto aU
	}
	kM = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	kN = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	kO = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(kM) <= uint64(kN+kO*1000000000) {
		goto s
	}
	goto aY
bf:
	g4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g4+40))) = b1
	goto bg
b:
	if Z != D {
		ac = D
		goto aW
	}
	goto be
bh:
	m.StepsLeft = b - 1
	Fn3545(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto b
aZ:
	switch base.I32_wrap_i64(fZ) - 1 {
	case 0:
		goto bi
	case 1:
		goto bj
	case 2:
		goto bk
	default:
	}
	cb = c & -1048576
	hd = *(*int32)(unsafe.Add(a, uint32(cb)))
	if hd != 0 {
		goto b
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	cc = int32(uint32(c) >> 3)
	cd = int32(1) << (uint(cc) % 32)
	ce = cb - -64
	cf = ce + int32(uint32(c)>>6)&16380 - 256
	hf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cf)))))
	if cd&hf != 0 {
		goto b
	}
	if he == 2 {
		goto bl
	}
	cg = 1
	ch = cc&131071 + cg
	ci = ce + int32(uint32(ch)>>3)&32764 - 256
	hh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ci)))))
	cj = cg << (uint(ch) % 32)
	if hh&cj != 0 {
		goto b
	}
	hi = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ci))), base.Ui32(cj)))
bm:
	if Z == D {
		goto J
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ae = 2
	*(*int32)(unsafe.Add(a, uint32(hj+hk<<(uint(ae)%32)))) = D<<(uint(ae)%32) | aJ
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(hl+hm<<(uint(ae)%32))+4)) = aa
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = hn + ae
	goto J
bi:
	aM = c & -1048576
	hs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if hs != 0 {
		goto b
	}
	cs = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	ct = aM + int32(uint32(c)>>6)&16380 - 192
	ht = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ct)))))
	if cs&ht != 0 {
		goto b
	}
	aN = 0
	hu = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ct))), base.Ui32(cs)))
	if c == aN {
		ah = aN
		goto M
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if hv != 0 {
		ah = aN
		goto M
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hw
	ah = l0
M:
	hx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 3 <= uint32(hx) {
		goto bn
	}
bo:
	if ah == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+104)) = 0
	goto b
bk:
	m.StepsLeft = b - 1
	Fn3546(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(ck+2) <= uint32(ho) {
		goto b
	}
	aL = 1
	n = aL << (uint(0-base.I32_clz(ck+aL)) % 32)
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n == cl {
		af = n
		ag = aL
		goto t
	}
	cm = 0
	if 1073741823 < uint32(n) {
		goto bp
	}
	hp = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	cn = Fn1064(m, hp, n<<2)
	a = m.M
	b = m.StepsLeft
	if cn == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	co = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(n) < uint32(co) {
		goto br
	}
	cp = n
bs:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cp
	af = n
	ag = 1
t:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cr = af - cq
	if cr != 0 {
		goto bt
	}
bu:
	if ag != 0 {
		goto b
	}
	goto I
bj:
	b2 = c & -1048576
	g6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if g6 != 0 {
		goto b
	}
	b3 = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	b4 = b2 + int32(uint32(c)>>6)&16380 - 192
	g7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4)))))
	if b3&g7 != 0 {
		goto b
	}
	g8 = 0
	g9 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(b4))), base.Ui32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b5&16 == g8 {
		goto bh
	}
	if b5&32 == 0 {
		goto b
	}
	b6 = c
bv:
	ar++
	if ar&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if b7&16 == 0 {
		goto b
	}
	b8 = E & -1048576
	ha = *(*int32)(unsafe.Add(a, uint32(b8)))
	if ha != 0 {
		goto b
	}
	b9 = int32(1) << (uint(int32(uint32(E)>>3)) % 32)
	ca = b8 + int32(uint32(E)>>6)&16380 - 192
	hb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ca)))))
	if b9&hb != 0 {
		goto b
	}
	hc = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ca))), base.Ui32(b9)))
	if b7&32 != 0 {
		b6 = E
		goto bv
	}
	goto b
bl:
	hg = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cf))), base.Ui32(cd)))
	goto bm
bp:
	af = cl
	ag = cm
	goto t
bq:
	hq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = hq
	ag = cm
	goto t
br:
	cp = co
	goto bs
bt:
	hr = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryFill(m, hr+cq<<2, int32(159), cr)
	goto bu
bn:
	hy = *(*int32)(unsafe.Add(a, uint32(l0)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+48))
	m.StepsLeft = b - 1
	m.T0[hz].(func(*base.Module, int32, int32, int32, int32))(m, e, l0, c+8, 8538090)
	a = m.M
	b = m.StepsLeft
	goto bo
a:
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	et = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(et+2) <= uint32(jf) {
		goto b
	}
	aT = 1
	o = aT << (uint(0-base.I32_clz(et+aT)) % 32)
	eu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o == eu {
		aj = o
		ak = aT
		goto u
	}
	ev = 0
	if 1073741823 < uint32(o) {
		goto bw
	}
	jg = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	ew = Fn1064(m, jg, o<<2)
	a = m.M
	b = m.StepsLeft
	if ew == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(o) < uint32(ex) {
		goto by
	}
	ey = o
bz:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ey
	aj = o
	ak = 1
u:
	ez = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eA = aj - ez
	if eA != 0 {
		goto bA
	}
bB:
	if ak == 0 {
		goto I
	}
	goto b
a9:
	m.StepsLeft = b - 1
	Fn11148(m, l0, c, 3)
	a = m.M
	b = m.StepsLeft
	goto a
bd:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	el = int32(uint32(c) >> 3)
	em = int32(1) << (uint(el) % 32)
	en = j - -64
	eo = en + int32(uint32(c)>>6)&16380 - 256
	jb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eo)))))
	if em&jb != 0 {
		goto a
	}
	if ja == 2 {
		goto bC
	}
	ep = 1
	eq = el&131071 + ep
	er = en + int32(uint32(eq)>>3)&32764 - 256
	jd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(er)))))
	es = ep << (uint(eq) % 32)
	if jd&es != 0 {
		goto a
	}
	je = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(er))), base.Ui32(es)))
	m.StepsLeft = b - 1
	Fn3549(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
a5:
	m.StepsLeft = b - 1
	Fn3547(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
bc:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	ed = int32(uint32(c) >> 3)
	ee = int32(1) << (uint(ed) % 32)
	ef = j - -64
	eg = ef + int32(uint32(c)>>6)&16380 - 256
	i4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eg)))))
	if ee&i4 != 0 {
		goto a
	}
	if i3 == 2 {
		goto bD
	}
	eh = 1
	ei = ed&131071 + eh
	ej = ef + int32(uint32(ei)>>3)&32764 - 256
	i6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ej)))))
	ek = eh << (uint(ei) % 32)
	if i6&ek != 0 {
		goto a
	}
	i7 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ej))), base.Ui32(ek)))
bE:
	if c != 0 {
		goto bF
	}
bG:
	m.StepsLeft = b - 1
	Fn5552(m, c, l0)
	a = m.M
	b = m.StepsLeft
	goto a
a3:
	if aO != 0 {
		goto a
	}
	eb = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	ec = j + int32(uint32(c)>>6)&16380 - 192
	iW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ec)))))
	if eb&iW != 0 {
		goto a
	}
	aS = 0
	iX = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ec))), base.Ui32(eb)))
	if c == aS {
		ai = aS
		goto N
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if iY != 0 {
		ai = aS
		goto N
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = iZ
	ai = l0
N:
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 3 <= uint32(i0) {
		goto bH
	}
bI:
	if ai == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+104)) = 0
	goto a
a6:
	m.StepsLeft = b - 1
	Fn3546(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
a4:
	if aO != 0 {
		goto a
	}
	d3 = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	d4 = j + int32(uint32(c)>>6)&16380 - 192
	iR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d4)))))
	if d3&iR != 0 {
		goto a
	}
	iS = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(d4))), base.Ui32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d5&16 != 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	Fn3545(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
a7:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	dl = int32(uint32(c) >> 3)
	dm = int32(1) << (uint(dl) % 32)
	dn = j - -64
	do = dn + int32(uint32(c)>>6)&16380 - 256
	in = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(do)))))
	if dm&in != 0 {
		goto a
	}
	if im == 2 {
		goto bK
	}
	dH = 1
	dI = dl&131071 + dH
	dJ = dn + int32(uint32(dI)>>3)&32764 - 256
	iC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dJ)))))
	dK = dH << (uint(dI) % 32)
	if iC&dK != 0 {
		goto a
	}
	iD = 0
	iE = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dJ))), base.Ui32(dK)))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	dL = int32(uint32(H) >> 3)
	dM = int32(1) << (uint(dL) % 32)
	dN = H&-1048576 | 64
	dO = dN + int32(uint32(H)>>6)&16380 - 256
	iG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dO)))))
	if dM&iG != 0 {
		goto v
	}
	if iF == 2 {
		goto bL
	}
	dP = 1
	dQ = dL&131071 + dP
	dR = dN + int32(uint32(dQ)>>3)&32764 - 256
	iI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dR)))))
	dS = dP << (uint(dQ) % 32)
	if iI&dS != 0 {
		goto v
	}
	iJ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dR))), base.Ui32(dS)))
bM:
	iK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if dT != 0 {
		goto bN
	}
bO:
	dU = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(dU) < 2 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3538(m, l0, dU)
	a = m.M
	b = m.StepsLeft
v:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if iL&16 == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if I == 0 {
		goto j
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	dV = int32(uint32(I) >> 3)
	dW = int32(1) << (uint(dV) % 32)
	dX = I&-1048576 | 64
	dY = dX + int32(uint32(I)>>6)&16380 - 256
	iN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dY)))))
	if dW&iN != 0 {
		goto j
	}
	if iM == 2 {
		goto bP
	}
	dZ = 1
	d0 = dV&131071 + dZ
	d1 = dX + int32(uint32(d0)>>3)&32764 - 256
	iP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d1)))))
	d2 = dZ << (uint(d0) % 32)
	if iP&d2 != 0 {
		goto j
	}
	iQ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(d1))), base.Ui32(d2)))
bQ:
	m.StepsLeft = b - 1
	Fn3549(m, l0, I)
	a = m.M
	b = m.StepsLeft
j:
	goto a
ba:
	m.StepsLeft = b - 1
	Fn11148(m, l0, c, 4)
	a = m.M
	b = m.StepsLeft
	goto a
a2:
	c9 = c & -1048576
	ia = *(*int32)(unsafe.Add(a, uint32(c9)))
	if ia != 0 {
		goto k
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	da = int32(uint32(c) >> 3)
	db = int32(1) << (uint(da) % 32)
	dc = c9 - -64
	dd = dc + int32(uint32(c)>>6)&16380 - 256
	ic = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dd)))))
	if db&ic != 0 {
		goto k
	}
	if ib == 2 {
		goto bR
	}
	de = 1
	df = da&131071 + de
	dg = dc + int32(uint32(df)>>3)&32764 - 256
	ie = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dg)))))
	dh = de << (uint(df) % 32)
	if ie&dh != 0 {
		goto k
	}
	ig = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dg))), base.Ui32(dh)))
bS:
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(ih) < uint32(aR+1) {
		goto bT
	}
	dj = aR
bU:
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dk = 1
	*(*int32)(unsafe.Add(a, uint32(ik+dj<<2))) = c | dk
	il = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = il + dk
bV:
	goto a
bb:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	c1 = int32(uint32(c) >> 3)
	c2 = int32(1) << (uint(c1) % 32)
	c3 = j - -64
	c4 = c3 + int32(uint32(c)>>6)&16380 - 256
	h6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c4)))))
	if c2&h6 != 0 {
		goto a
	}
	if h5 == 2 {
		goto bW
	}
	c5 = 1
	c6 = c1&131071 + c5
	c7 = c3 + int32(uint32(c6)>>3)&32764 - 256
	h8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c7)))))
	c8 = c5 << (uint(c6) % 32)
	if h8&c8 != 0 {
		goto a
	}
	h9 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(c7))), base.Ui32(c8)))
	m.StepsLeft = b - 1
	Fn3541(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
a8:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	cv = int32(uint32(c) >> 3)
	cw = int32(1) << (uint(cv) % 32)
	cx = j - -64
	cy = cx + int32(uint32(c)>>6)&16380 - 256
	hE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cy)))))
	if cw&hE != 0 {
		goto a
	}
	if hD == 2 {
		goto bX
	}
	cz = 1
	cA = cv&131071 + cz
	cB = cx + int32(uint32(cA)>>3)&32764 - 256
	hG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cB)))))
	cC = cz << (uint(cA) % 32)
	if hG&cC != 0 {
		goto a
	}
	hH = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cB))), base.Ui32(cC)))
bY:
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if w != 0 {
		goto bZ
	}
b0:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(x) < 2 {
		goto a
	}
	cP = x & -1048576
	hU = *(*int32)(unsafe.Add(a, uint32(cP)))
	if hU != 0 {
		goto l
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	cQ = int32(uint32(x) >> 3)
	cR = int32(1) << (uint(cQ) % 32)
	cS = cP - -64
	cT = cS + int32(uint32(x)>>6)&16380 - 256
	hW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cT)))))
	if cR&hW != 0 {
		goto l
	}
	if hV == 2 {
		goto b1
	}
	cU = 1
	cV = cQ&131071 + cU
	cW = cS + int32(uint32(cV)>>3)&32764 - 256
	hY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cW)))))
	cX = cU << (uint(cV) % 32)
	if hY&cX != 0 {
		goto l
	}
	hZ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cW))), base.Ui32(cX)))
b2:
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(h0) < uint32(aQ+1) {
		goto b3
	}
	cZ = aQ
b4:
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c0 = 1
	*(*int32)(unsafe.Add(a, uint32(h3+cZ<<2))) = x | c0
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h4 + c0
b5:
	goto a
a0:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA<<2)+uint32(_consts[6])))
	cu = hB
	goto a1
bX:
	hF = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cy))), base.Ui32(cw)))
	goto bY
bZ:
	cD = w & -1048576
	hJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if hJ != 0 {
		goto m
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	cE = int32(uint32(w) >> 3)
	cF = int32(1) << (uint(cE) % 32)
	cG = cD - -64
	cH = cG + int32(uint32(w)>>6)&16380 - 256
	hL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cH)))))
	if cF&hL != 0 {
		goto m
	}
	if hK == 2 {
		goto b6
	}
	cI = 1
	cJ = cE&131071 + cI
	cK = cG + int32(uint32(cJ)>>3)&32764 - 256
	hN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK)))))
	cL = cI << (uint(cJ) % 32)
	if hN&cL != 0 {
		goto m
	}
	hO = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cK))), base.Ui32(cL)))
b7:
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(hP) < uint32(aP+1) {
		goto b8
	}
	cN = aP
b9:
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cO = 1
	*(*int32)(unsafe.Add(a, uint32(hS+cN<<2))) = w | cO
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = hT + cO
ca:
	goto b0
m:
	goto ca
b6:
	hM = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cH))), base.Ui32(cF)))
	goto b7
cb:
	m.StepsLeft = b - 1
	Fn3529(m, l0, w)
	a = m.M
	b = m.StepsLeft
	goto m
b8:
	cM = 0
	m.StepsLeft = b - 1
	hQ = Fn3528(m, l0+36, int32(1)<<(uint(cM-base.I32_clz(aP))%32))
	a = m.M
	b = m.StepsLeft
	if hQ == cM {
		goto cb
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cN = hR
	goto b9
l:
	goto b5
b1:
	hX = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cT))), base.Ui32(cR)))
	goto b2
cc:
	m.StepsLeft = b - 1
	Fn3529(m, l0, x)
	a = m.M
	b = m.StepsLeft
	goto l
b3:
	cY = 0
	m.StepsLeft = b - 1
	h1 = Fn3528(m, l0+36, int32(1)<<(uint(cY-base.I32_clz(aQ))%32))
	a = m.M
	b = m.StepsLeft
	if h1 == cY {
		goto cc
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cZ = h2
	goto b4
bW:
	h7 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(c4))), base.Ui32(c2)))
	m.StepsLeft = b - 1
	Fn3541(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	goto bV
bR:
	id = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dd))), base.Ui32(db)))
	goto bS
cd:
	m.StepsLeft = b - 1
	Fn3529(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto k
bT:
	di = 0
	m.StepsLeft = b - 1
	ii = Fn3528(m, l0+36, int32(1)<<(uint(di-base.I32_clz(aR))%32))
	a = m.M
	b = m.StepsLeft
	if ii == di {
		goto cd
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	dj = ij
	goto bU
bK:
	io = 0
	ip = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(do))), base.Ui32(dm)))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	dp = int32(uint32(F) >> 3)
	dq = int32(1) << (uint(dp) % 32)
	dr = F&-1048576 | 64
	ds = dr + int32(uint32(F)>>6)&16380 - 256
	ir = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ds)))))
	if dq&ir != 0 {
		goto w
	}
	if iq == 2 {
		goto ce
	}
	dt = 1
	du = dp&131071 + dt
	dv = dr + int32(uint32(du)>>3)&32764 - 256
	it = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dv)))))
	dw = dt << (uint(du) % 32)
	if it&dw != 0 {
		goto w
	}
	iu = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dv))), base.Ui32(dw)))
cf:
	iv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if dx != 0 {
		goto cg
	}
ch:
	dy = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(dy) < 2 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3538(m, l0, dy)
	a = m.M
	b = m.StepsLeft
w:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if iw&16 == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G == 0 {
		goto n
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	dz = int32(uint32(G) >> 3)
	dA = int32(1) << (uint(dz) % 32)
	dB = G&-1048576 | 64
	dC = dB + int32(uint32(G)>>6)&16380 - 256
	iy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dC)))))
	if dA&iy != 0 {
		goto n
	}
	if ix == 2 {
		goto ci
	}
	dD = 1
	dE = dz&131071 + dD
	dF = dB + int32(uint32(dE)>>3)&32764 - 256
	iA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dF)))))
	dG = dD << (uint(dE) % 32)
	if iA&dG != 0 {
		goto n
	}
	iB = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dF))), base.Ui32(dG)))
cj:
	m.StepsLeft = b - 1
	Fn3549(m, l0, G)
	a = m.M
	b = m.StepsLeft
n:
	goto a
ce:
	is = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ds))), base.Ui32(dq)))
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn3538(m, l0, dx)
	a = m.M
	b = m.StepsLeft
	goto ch
ci:
	iz = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dC))), base.Ui32(dA)))
	goto cj
bL:
	iH = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dO))), base.Ui32(dM)))
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn3538(m, l0, dT)
	a = m.M
	b = m.StepsLeft
	goto bO
bP:
	iO = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dY))), base.Ui32(dW)))
	goto bQ
bJ:
	if d5&32 == 0 {
		goto a
	}
	d6 = c
ck:
	ar++
	if ar&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if d7&16 == 0 {
		goto a
	}
	d8 = J & -1048576
	iT = *(*int32)(unsafe.Add(a, uint32(d8)))
	if iT != 0 {
		goto a
	}
	d9 = int32(1) << (uint(int32(uint32(J)>>3)) % 32)
	ea = d8 + int32(uint32(J)>>6)&16380 - 192
	iU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ea)))))
	if d9&iU != 0 {
		goto a
	}
	iV = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ea))), base.Ui32(d9)))
	if d7&32 != 0 {
		d6 = J
		goto ck
	}
	goto a
bH:
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+48))
	m.StepsLeft = b - 1
	m.T0[i2].(func(*base.Module, int32, int32, int32, int32))(m, e, l0, c+8, 8538090)
	a = m.M
	b = m.StepsLeft
	goto bI
bD:
	i5 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eg))), base.Ui32(ee)))
	goto bE
cl:
	i9 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i9
	m.StepsLeft = b - 1
	Fn5552(m, c, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	goto a
bF:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if i8 == 0 {
		goto cl
	}
	goto bG
bC:
	jc = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eo))), base.Ui32(em)))
	m.StepsLeft = b - 1
	Fn3549(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
bw:
	aj = eu
	ak = ev
	goto u
bx:
	jh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = jh
	ak = ev
	goto u
by:
	ey = ex
	goto bz
bA:
	ji = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryFill(m, ji+ez<<2, int32(159), eA)
	goto bB
aa:
	jl = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eE))), base.Ui32(eC)))
	goto ab
ac:
	jq = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eM))), base.Ui32(eK)))
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3538(m, l0, eR)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	jx = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eW))), base.Ui32(eU)))
	goto ah
ai:
	m.StepsLeft = b - 1
	m.T0[e2].(func(*base.Module, int32, int32))(m, l0, g)
	a = m.M
	b = m.StepsLeft
	goto p
aj:
	f = 1
	goto c
B:
	jP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = jP - 16
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fi = 48
	if a0&fi == fi {
		goto cm
	}
	ao = int32(uint32(a0)>>11) & 1023
cn:
	fj = int32(uint32(a0)>>6) & 31
	fk = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+32))
	kP = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if kP != 1 {
		goto co
	}
cp:
	a2 = O - 16
	fu = base.B2i32(O == 25516576)
	if fu|base.B2i32(O == 25516600) != 0 {
		goto O
	}
	fv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if fv&1 != 0 {
		goto O
	}
	k = a2 - int32(uint32(fv)>>18)&16376
	j6 = m.G0
	v = j6 - 16
	m.G0 = v
	if k&1048575 == 0 {
		goto cq
	}
	a3 = k & -1048576
	kf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a3|int32(uint32(k)>>17)&4)+192))))
	fA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a3)+152))))
	if int32(uint32(kf)>>(uint(int32(uint32(k)>>14))%32))&1 != 0 {
		goto cr
	}
	if fA != 0 {
		goto d
	}
	fD = int32(1) << (uint(int32(uint32(k)>>12)) % 32)
	fE = a3 + int32(uint32(k)>>15)&28
	ki = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fE)+20))))
	if fD&ki != 0 {
		goto d
	}
	kj = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fE+20))), base.Ui32(fD)))
d:
	m.G0 = v + 16
O:
	if fu|base.B2i32(O == 25516600) != 0 {
		goto P
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	fG = 0
	if ao == fG {
		goto cs
	}
	if fF == 0 {
		goto P
	}
	kl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	km = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a4 = 2
	*(*int32)(unsafe.Add(a, uint32(kl+km<<(uint(a4)%32)))) = 1
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(kn+ko<<(uint(a4)%32))+4)) = g
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = kp + a4
P:
	fH = g + 16
	fI = 2
	fJ = 0
	if uint32(ao) <= uint32(fj) {
		goto ct
	}
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a5 = 2
	*(*int32)(unsafe.Add(a, uint32(kq+kr<<(uint(a5)%32)))) = 3
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(ks+kt<<(uint(a5)%32))+4)) = g
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ku + a5
	a6 = fj
	a7 = fJ
	a8 = fH
	a9 = fI
	goto r
ak:
	al = e4
	am = e5
	goto q
al:
	jI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = jI
	am = e5
	goto q
am:
	e8 = e7
	goto an
ao:
	jJ = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryFill(m, jJ+e9<<2, int32(159), fa)
	goto ap
cu:
	f = aV
	goto c
cv:
	jO = m.G1
	*(*int32)(unsafe.Add(a, uint32(jO+40))) = fh
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	N = g & -4096
	aX = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if aX&2 == 0 {
		goto cw
	}
	aY = aX
cx:
	jL = base.B2i32(aW == 2)
	if aW == 2 {
		goto cy
	}
	aZ = 8
cz:
	if aY&aZ == 0 {
		goto cA
	}
cB:
	m.StepsLeft = b - 1
	fh = Fn1046(m, fb)
	a = m.M
	b = m.StepsLeft
	if fh != 0 {
		goto cv
	}
	goto cu
cw:
	fd = *(*int32)(unsafe.Add(a, uint32(an)+3456))
	fe = aX | 2
	if fd != 0 {
		goto cC
	}
	ff = fe
cD:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ff
	*(*int32)(unsafe.Add(a, uint32(an)+3456)) = N
	jK = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aY = jK
	goto cx
cC:
	ff = int32(uint32(fd)>>8)&16777200 | fe&15
	goto cD
cy:
	aZ = 4
	goto cz
cA:
	if aW == 2 {
		goto cE
	}
	fg = -9
cF:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aY&fg | aZ
	jM = 1
	*(*uint8)(unsafe.Add(a, uint32(an)+3460)) = uint8(jM)
	goto cB
cE:
	fg = -5
	goto cF
cm:
	jQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ao = jQ
	goto cn
co:
	jR = m.G0
	u = jR - 16
	m.G0 = u
	if h&1048575 == 0 {
		goto cG
	}
	a1 = h & -1048576
	j0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1|int32(uint32(h)>>17)&4)+192))))
	fp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)+152))))
	if int32(uint32(j0)>>(uint(int32(uint32(h)>>14))%32))&1 != 0 {
		goto cH
	}
	if fp != 0 {
		goto e
	}
	fs = int32(1) << (uint(int32(uint32(h)>>12)) % 32)
	ft = a1 + int32(uint32(h)>>15)&28
	j3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ft)+20))))
	if fs&j3 != 0 {
		goto e
	}
	j4 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ft+20))), base.Ui32(fs)))
e:
	m.G0 = u + 16
	goto cp
cI:
	j5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j5+40))) = fm
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	fl = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(fl)
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(fl)
	jS = *(*int32)(unsafe.Add(a, uint32(fk+996)+8))
	m.StepsLeft = b - 1
	y = Fn3405(m, jS+6328, h, u+8)
	a = m.M
	b = m.StepsLeft
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	if jT != 0 {
		goto cJ
	}
cK:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+21)))
	if jV != 0 {
		goto e
	}
	jW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y&-1048576)+152))))
	if jW != 0 {
		goto Q
	}
	fn = int32(1) << (uint(int32(uint32(y)>>4)) % 32)
	fo = y&-16384 | int32(uint32(y)>>7)&124
	jX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fo)))))
	if fn&jX != 0 {
		goto Q
	}
	jY = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fo))), base.Ui32(fn)))
Q:
	jZ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(y)+16)), base.Ui32(int32(0)), base.Ui32(int32(1))))
	goto e
cJ:
	jU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	fm = Fn1046(m, jU)
	a = m.M
	b = m.StepsLeft
	if fm != 0 {
		goto cI
	}
	goto cK
cH:
	if fp != 0 {
		goto e
	}
	fq = int32(1) << (uint(int32(uint32(h)>>4)) % 32)
	fr = h&-16384 | int32(uint32(h)>>7)&124
	j1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fr)))))
	if fq&j1 != 0 {
		goto e
	}
	j2 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fr))), base.Ui32(fq)))
	goto e
cL:
	kk = m.G1
	*(*int32)(unsafe.Add(a, uint32(kk+40))) = fx
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	fw = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(fw)
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(fw)
	j7 = *(*int32)(unsafe.Add(a, uint32(fk+996)+8))
	m.StepsLeft = b - 1
	z = Fn3405(m, j7+6328, k, v+8)
	a = m.M
	b = m.StepsLeft
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+12)))
	if j8 != 0 {
		goto cM
	}
cN:
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(z)+21)))
	if ka != 0 {
		goto d
	}
	kb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z&-1048576)+152))))
	if kb != 0 {
		goto R
	}
	fy = int32(1) << (uint(int32(uint32(z)>>4)) % 32)
	fz = z&-16384 | int32(uint32(z)>>7)&124
	kc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fz)))))
	if fy&kc != 0 {
		goto R
	}
	kd = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fz))), base.Ui32(fy)))
R:
	ke = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(z)+16)), base.Ui32(int32(0)), base.Ui32(int32(1))))
	goto d
cM:
	j9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = b - 1
	fx = Fn1046(m, j9)
	a = m.M
	b = m.StepsLeft
	if fx != 0 {
		goto cL
	}
	goto cN
cr:
	if fA != 0 {
		goto d
	}
	fB = int32(1) << (uint(int32(uint32(k)>>4)) % 32)
	fC = k&-16384 | int32(uint32(k)>>7)&124
	kg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fC)))))
	if fB&kg != 0 {
		goto d
	}
	kh = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fC))), base.Ui32(fB)))
	goto d
cs:
	a6 = fF
	a7 = fG
	a8 = O
	a9 = 1
	goto r
ct:
	a6 = ao
	a7 = fJ
	a8 = fH
	a9 = fI
	goto r
cO:
	f = 1
	goto c
cP:
	kE = m.G1
	*(*int32)(unsafe.Add(a, uint32(kE+40))) = fQ
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	P = aa & -4096
	bb = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if bb&2 == 0 {
		goto cQ
	}
	bc = bb
cR:
	kB = base.B2i32(ba == 2)
	if ba == 2 {
		goto cS
	}
	bd = 8
cT:
	if bc&bd == 0 {
		goto cU
	}
cV:
	m.StepsLeft = b - 1
	fQ = Fn1046(m, fK)
	a = m.M
	b = m.StepsLeft
	if fQ != 0 {
		goto cP
	}
	goto cO
cQ:
	fM = *(*int32)(unsafe.Add(a, uint32(aq)+3456))
	fN = bb | 2
	if fM != 0 {
		goto cW
	}
	fO = fN
cX:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = fO
	*(*int32)(unsafe.Add(a, uint32(aq)+3456)) = P
	kA = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bc = kA
	goto cR
cW:
	fO = int32(uint32(fM)>>8)&16777200 | fN&15
	goto cX
cS:
	bd = 4
	goto cT
cU:
	if ba == 2 {
		goto cY
	}
	fP = -9
cZ:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bc&fP | bd
	kC = 1
	*(*uint8)(unsafe.Add(a, uint32(aq)+3460)) = uint8(kC)
	goto cV
cY:
	fP = -5
	goto cZ
}
func Fn5217(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, A, ag, e, ah, cw, ai, aj, p, ak, cx, al, cy, n, am, cz int32
	var cA, d, cB, an, cC, B, ao, C, cD, cE, cF, D, cG, cH, q, cI int32
	var cJ, ap, cK, cL, cM, r, aq, cN, ar, E, cO, cP, cQ, cR, F, as int32
	var G, cS, cT, cU, H, cV, cW, s, cX, cY, at, cZ, t, c0, c1, au int32
	var c2, av, c3, aw, ax, c4, c5, b, c6, c7, k, c8, ay, az, c9, aA int32
	var aB, da, aC, i, db, dc, aD, dd, de, I, aE, df, dg, dh, aF, di int32
	var dj, dk, aG, dl, dm, J, dn, do, dp, aH, dq, dr, ds, dt, du, aI int32
	var dv, dw, dx, aJ, dy, dz, dA, aK, aL, dB, dC, dD, aM, dE, dF, dG int32
	var aN, dH, dI, K, dJ, dK, dL, aO, dM, aP, dN, dO, aQ, dP, aR, dQ int32
	var dR, aS, dS, dT, L, aT, dU, dV, dW, aU, dX, dY, dZ, aV, d0, d1 int32
	var N, d2, d3, d4, aW, d5, d6, d7, d8, d9, aX, ea, eb, ec, aY, ed int32
	var ee, ef, aZ, a0, eg, eh, ei, a1, ej, ek, el, a2, em, en, O, eo int32
	var ep, eq, a3, er, a4, es, et, a5, eu, a6, ev, ew, a7, ex, u, a8 int32
	var ey, ez, eA, a9, eB, eC, eD, ba, eE, eF, P, eG, eH, eI, bb, eJ int32
	var eK, eL, eM, eN, bc, eO, eP, eQ, bd, eR, eS, eT, be, eU, eV, Q int32
	var eW, eX, eY, bf, eZ, bg, e0, e1, bh, e2, bi, e3, e4, bj, e5, v int32
	var bk, e6, e7, e8, bl, e9, fa, fb, bm, fc, fd, R, fe, ff, fg, bn int32
	var fh, fi, fj, fk, fl, bo, fm, fn, fo, bp, fp, fq, fr, bq, fs, ft int32
	var S, fu, fv, fw, br, fx, bs, fy, fz, bt, fA, bu, fB, fC, bv, fD int32
	var bw, bx, fE, fF, fG, by, fH, bz, fI, bA, fJ, fK, T, fL, fM, fN int32
	var bB, fO, fP, fQ, fR, U, fS, bC, bD, fT, fU, bE, fV, w, bF, fW int32
	var fX, fY, bG, fZ, f0, f1, bH, f2, f3, V, f4, f5, f6, bI, f7, f8 int32
	var f9, ga, gb, bJ, gc, gd, ge, bK, gf, gg, gh, bL, gi, gj, W, gk int32
	var gl, gm, bM, gn, bN, gp, gq, bO, gr, bP, gs, X, gt, gu, gv, Y int32
	var bQ, gw, gx, gy, bR, gz, gA, gB, bS, gC, gD, Z, gE, gF, gG, bT int32
	var gH, gI, gJ, gK, gL, bU, gM, gN, gO, bV, gP, gQ, gR, bW, bX, gS int32
	var gT, bY, gU, x, bZ, gV, gW, gX, b0, gY, gZ, g0, b1, g1, g2, aa int32
	var g3, g4, g5, b2, g6, g7, g8, g9, ha, b3, hb, hc, hd, b4, he, hf int32
	var hg, b5, hh, hi, ab, hj, hk, hl, b6, hm, b7, hn, ho, b8, hp, b9 int32
	var h, hq, hr, hs, ht, hu, hv, ca, cb, cc, hw, hx, hy, hz, cd, hA int32
	var hB, o, ac, hC, hD, hE, ce, hF, l, cf, hG, hH, hI, hJ, hK, hL int32
	var f, ad, hM, cg, hN, ch, ae, hO, hP, ci, cj, hQ, hR, ck, hS, cl int32
	var cm, hT, hU, cn, hV, y, hW, af, hX, hY, hZ, j, h0, h1, co int32
	var cp, cq, cr, h2, h3, h4, h5, h6, h7, h8, h9, g, cs, ct, ia int64
	var cu, cv float64
	z = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = l0
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = ag
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ai = 8
	*(*int64)(unsafe.Add(a, uint32(z-ai))) = 4294967296
	aj = 12
	p = z - aj
	*(*int32)(unsafe.Add(a, uint32(p))) = cw + 48
	*(*int32)(unsafe.Add(a, uint32(ah))) = p
	ak = z - 16
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	cx = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(cx)+36)) = p
	al = *(*int32)(unsafe.Add(a, uint32(e)+112))
	cy = *(*int32)(unsafe.Add(a, uint32(al)+60))
	*(*int32)(unsafe.Add(a, uint32(al)+60)) = ak
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	am = A + ai
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	cA = m.G0
	d = cA - 352
	m.G0 = d
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cB + ag
	an = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(an)+92))
	if cC == 0 {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(an)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	r = cM
e:
	aq = l2 + 16
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if cN&32 == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ar&3 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	if E == 0 {
		goto d
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(E)+68)))
	if cO != 1 {
		goto d
	}
	cP = 2
	*(*uint8)(unsafe.Add(a, uint32(E)+68)) = uint8(cP)
d:
	m.StepsLeft = c - 1
	Fn4321(m, e, l2, 8479131, 0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4323(m, e, n, l2)
	a = m.M
	c = m.StepsLeft
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if cQ&3 == 2 {
		goto g
	}
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if cR&1 != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)+60))
	as = F & 3
	if 2 <= uint32(as) {
		goto l
	}
	H = F & -4
	cV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	if cV&1 != 0 {
		goto m
	}
	s = H
n:
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	if cX&1 != 0 {
		goto o
	}
	at = s
p:
	cZ = *(*int32)(unsafe.Add(a, uint32(at+32)))
	t = cZ
h:
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = e + 16
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d + 336
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = c0
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = t
	c1 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	au = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if au != 0 {
		goto q
	}
	av = 0
r:
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	ax = 16
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ax))))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	b = d + ax
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = b | 4
	c6 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(c6)
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25412100
	cp = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = cp
	c7 = 32
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(c7)
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = k
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = cq
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(c8)
	*(*int64)(unsafe.Add(a, uint32(d)+248)) = cp
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e + 68
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c5
	ay = d + 44
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ay
	az = d + 112
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = k
	c9 = 22
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(c9)
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = av + c1
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = d + 344
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+292)) = cq
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = -64512
	aA = d + 256
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = aA
	aB = c4 & 3
	*(*uint8)(unsafe.Add(a, uint32(d)+321)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(d)+323)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(d)+322)) = uint8(base.B2i32(aB|aw == k))
	da = *(*int32)(unsafe.Add(a, uint32(b)+312))
	cr = *(*int64)(unsafe.Add(a, uint32(da)))
	if 18446743528248705024 <= uint64(cr) {
		goto s
	}
	aC = k
t:
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(aC)
	i = 1
	db = *(*int32)(unsafe.Add(a, uint32(b)+312))
	h2 = int64(*(*uint32)(unsafe.Add(a, uint32(db)+4)))
	if h2<<32 == -515396075520 {
		goto u
	}
	aR = 0
v:
	if aR != 0 {
		h = i
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	h3 = int64(*(*uint32)(unsafe.Add(a, uint32(dQ)+4)))
	if h3<<32 == -541165879296 {
		goto w
	}
	a6 = 0
x:
	if a6 != 0 {
		h = i
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+312))
	h4 = *(*int64)(unsafe.Add(a, uint32(ev)))
	if uint64(h4) <= 18446743536838639615 {
		goto y
	}
	bi = 0
z:
	if bi != 0 {
		h = i
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	h5 = int64(*(*uint32)(unsafe.Add(a, uint32(e3)+4)))
	if h5<<32 == -489626271744 {
		goto A
	}
	bu = 0
B:
	if bu != 0 {
		h = i
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+312))
	h6 = *(*int64)(unsafe.Add(a, uint32(fB)))
	if h6&-17179869184 == -532575944704 {
		goto C
	}
	bD = 0
D:
	if bD != 0 {
		h = i
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+312))
	h7 = int64(*(*uint32)(unsafe.Add(a, uint32(fT)+4)))
	if h7<<32 == -498216206336 {
		goto E
	}
	bP = 0
F:
	if bP != 0 {
		h = i
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+312))
	h8 = int64(*(*uint32)(unsafe.Add(a, uint32(gs)+4)))
	if h8<<32 == -485331304448 {
		goto G
	}
	bX = 0
H:
	if bX != 0 {
		h = i
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b)+312))
	h9 = int64(*(*uint32)(unsafe.Add(a, uint32(gS)+4)))
	if h9<<32 == -493921239040 {
		goto I
	}
	b9 = 0
J:
	if b9 != 0 {
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8531279
	h = 0
a:
	if h == 0 {
		goto i
	}
	hq = *(*int32)(unsafe.Add(a, uint32(d)+344))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+320)))
	hs = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+350)) = uint16(hs)
	m.StepsLeft = c - 1
	ht = Fn4344(m, e, b, hr, hq, c3, l2, 1, d+350)
	a = m.M
	c = m.StepsLeft
	if ht != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8479131
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535008, d)
	a = m.M
	c = m.StepsLeft
K:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25412100
	ca = *(*int32)(unsafe.Add(a, uint32(d)+244))
	if aA != ca {
		goto L
	}
M:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if az != cb {
		goto N
	}
O:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ay != cc {
		goto P
	}
Q:
	hw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	hx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(d)+336))
	hz = *(*int32)(unsafe.Add(a, uint32(d)+340))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hz
g:
	g = *(*int64)(unsafe.Add(a, uint32(am)))
	cs = g & -4294967296
	if cs != -541165879296 {
		goto R
	}
	j = base.B2i32(base.I32_wrap_i64(g) != 0)
b:
	*(*int64)(unsafe.Add(a, uint32(cz+72))) = base.I64_extend_i32_u(j) | -515396075520
	m.G0 = d + 352
	h0 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(h1)+60)) = cy
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = -523986010112
	co = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ia = *(*int64)(unsafe.Add(a, uint32(co)+72))
	*(*int64)(unsafe.Add(a, uint32(co)+72)) = -523986010112
	m.StepsLeft = c
	return ia
k:
	B = *(*int32)(unsafe.Add(a, uint32(n)+60))
	ao = B & 3
	if 2 <= uint32(ao) {
		goto S
	}
	D = B & -4
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if cG&1 != 0 {
		goto T
	}
	q = D
U:
	cI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if cI&1 != 0 {
		goto V
	}
	ap = q
W:
	cK = *(*int32)(unsafe.Add(a, uint32(ap+32)))
	r = cK
	goto e
X:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
S:
	if ao == 3 {
		goto X
	}
	C = B & -4
	cD = 0
	cE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	if cE&1 == cD {
		r = C
		goto e
	}
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	r = cF & -8
	goto e
T:
	cH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	q = cH & -8
	goto U
V:
	cJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	ap = cJ & -8
	goto W
Y:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if as == 3 {
		goto Y
	}
	G = F & -4
	cS = 0
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	if cT&1 == cS {
		t = G
		goto h
	}
	cU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	t = cU & -8
	goto h
m:
	cW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	s = cW & -8
	goto n
o:
	cY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)))))
	at = cY & -8
	goto p
q:
	c2 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	av = c2 + 33
	goto r
s:
	aC = base.I32_wrap_i64(int64(uint64(cr)>>32)) & 15
	goto t
u:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dc + aD
	dd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd + aD
	de = 8
	I = d + 32
	aE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	df = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aE == df {
		goto Z
	}
	aF = aE
aa:
	di = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dj = 19
	*(*uint8)(unsafe.Add(a, uint32(aF+di))) = uint8(dj)
	dk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aG = dk + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aG
	J = aG
ab:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dn == J {
		goto ac
	}
	aH = J
ad:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dr = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+dq))) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ds + 1
ae:
	du = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = du + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aI == dv {
		goto af
	}
	aJ = aI
ag:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(aJ+dy))) = uint8(de)
	dz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dz + 1
ah:
	aK = d + 32
	aL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aL == dB {
		goto ai
	}
	aM = aL
aj:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dF = 140
	*(*uint8)(unsafe.Add(a, uint32(aM+dE))) = uint8(dF)
	dG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aN = dG + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	K = aN
ak:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dJ == K {
		goto al
	}
	aO = K
am:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(aO+dM))) = uint8(aP)
	dN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dN + aP
an:
	aQ = 1
	dP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dP + aQ
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8479138
	aR = aQ
	goto v
ao:
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dl)
	dm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = dm
	goto ab
Z:
	m.StepsLeft = c - 1
	dg = Fn1773(m, I, 1)
	a = m.M
	c = m.StepsLeft
	if dg == 0 {
		goto ao
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aF = dh
	goto aa
ap:
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dt)
	goto ae
ac:
	m.StepsLeft = c - 1
	do = Fn1773(m, I, 1)
	a = m.M
	c = m.StepsLeft
	if do == 0 {
		goto ap
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aH = dp
	goto ad
aq:
	dA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dA)
	goto ah
af:
	m.StepsLeft = c - 1
	dw = Fn1773(m, I, 1)
	a = m.M
	c = m.StepsLeft
	if dw == 0 {
		goto aq
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aJ = dx
	goto ag
ar:
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dH)
	dI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = dI
	goto ak
ai:
	m.StepsLeft = c - 1
	dC = Fn11088(m, aK, 1, 64)
	a = m.M
	c = m.StepsLeft
	if dC == 0 {
		goto ar
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aM = dD
	goto aj
as:
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(dO)
	goto an
al:
	m.StepsLeft = c - 1
	dK = Fn11088(m, aK, 1, 64)
	a = m.M
	c = m.StepsLeft
	if dK == 0 {
		goto as
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aO = dL
	goto am
w:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dR + aS
	dS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dS + aS
	dT = 2
	L = d + 32
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aT == dU {
		goto at
	}
	aU = aT
au:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dY = 19
	*(*uint8)(unsafe.Add(a, uint32(aU+dX))) = uint8(dY)
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aV = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	N = aV
av:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d2 == N {
		goto aw
	}
	aW = N
ax:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aW+d5))) = uint8(d6)
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d7 + 1
ay:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d9 + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aX == ea {
		goto az
	}
	aY = aX
aA:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(aY+ed))) = uint8(dT)
	ee = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ee + 1
aB:
	aZ = d + 32
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a0 == eg {
		goto aC
	}
	a1 = a0
aD:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ek = 131
	*(*uint8)(unsafe.Add(a, uint32(a1+ej))) = uint8(ek)
	el = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a2 = el + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2
	O = a2
aE:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eo == O {
		goto aF
	}
	a3 = O
aG:
	er = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(a3+er))) = uint8(a4)
	es = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = es + a4
aH:
	a5 = 1
	eu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eu + a5
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8577707
	a6 = a5
	goto x
aI:
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(d0)
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	N = d1
	goto av
at:
	m.StepsLeft = c - 1
	dV = Fn1773(m, L, 1)
	a = m.M
	c = m.StepsLeft
	if dV == 0 {
		goto aI
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = dW
	goto au
aJ:
	d8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(d8)
	goto ay
aw:
	m.StepsLeft = c - 1
	d3 = Fn1773(m, L, 1)
	a = m.M
	c = m.StepsLeft
	if d3 == 0 {
		goto aJ
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = d4
	goto ax
aK:
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ef)
	goto aB
az:
	m.StepsLeft = c - 1
	eb = Fn1773(m, L, 1)
	a = m.M
	c = m.StepsLeft
	if eb == 0 {
		goto aK
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aY = ec
	goto aA
aL:
	em = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(em)
	en = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = en
	goto aE
aC:
	m.StepsLeft = c - 1
	eh = Fn11088(m, aZ, 1, 64)
	a = m.M
	c = m.StepsLeft
	if eh == 0 {
		goto aL
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a1 = ei
	goto aD
aM:
	et = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(et)
	goto aH
aF:
	m.StepsLeft = c - 1
	ep = Fn11088(m, aZ, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ep == 0 {
		goto aM
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a3 = eq
	goto aG
y:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ew + a7
	ex = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ex + a7
	u = d + 32
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a8 == ey {
		goto aN
	}
	a9 = a8
aO:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eC = 10
	*(*uint8)(unsafe.Add(a, uint32(a9+eB))) = uint8(eC)
	eD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = eD + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba
	P = ba
aP:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eG == P {
		goto aQ
	}
	bb = P
aR:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eK = 0
	*(*uint8)(unsafe.Add(a, uint32(bb+eJ))) = uint8(eK)
	eL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eL + 1
aS:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eN + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bc == eO {
		goto aT
	}
	bd = bc
aU:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eS = 132
	*(*uint8)(unsafe.Add(a, uint32(bd+eR))) = uint8(eS)
	eT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = eT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
	Q = be
aV:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eW == Q {
		goto aW
	}
	bf = Q
aX:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(bf+eZ))) = uint8(bg)
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e0 + bg
aY:
	bh = 1
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e2 + bh
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8464128
	bi = bh
	goto z
aZ:
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(eE)
	eF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = eF
	goto aP
aN:
	m.StepsLeft = c - 1
	ez = Fn11088(m, u, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ez == 0 {
		goto aZ
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a9 = eA
	goto aO
a0:
	eM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(eM)
	goto aS
aQ:
	m.StepsLeft = c - 1
	eH = Fn11088(m, u, 1, 64)
	a = m.M
	c = m.StepsLeft
	if eH == 0 {
		goto a0
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = eI
	goto aR
a1:
	eU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(eU)
	eV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = eV
	goto aV
aT:
	m.StepsLeft = c - 1
	eP = Fn11088(m, u, 1, 64)
	a = m.M
	c = m.StepsLeft
	if eP == 0 {
		goto a1
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bd = eQ
	goto aU
a2:
	e1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(e1)
	goto aY
aW:
	m.StepsLeft = c - 1
	eX = Fn11088(m, u, 1, 64)
	a = m.M
	c = m.StepsLeft
	if eX == 0 {
		goto a2
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bf = eY
	goto aX
A:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e4 + bj
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e5 + bj
	v = d + 32
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bk == e6 {
		goto a3
	}
	bl = bk
a4:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fa = 7
	*(*uint8)(unsafe.Add(a, uint32(bl+e9))) = uint8(fa)
	fb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bm = fb + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bm
	R = bm
a5:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fe == R {
		goto a6
	}
	bn = R
a7:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fi = 0
	*(*uint8)(unsafe.Add(a, uint32(bn+fh))) = uint8(fi)
	fj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fj + 1
a8:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fl + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bo == fm {
		goto a9
	}
	bp = bo
ba:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fq = 133
	*(*uint8)(unsafe.Add(a, uint32(bp+fp))) = uint8(fq)
	fr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bq = fr + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bq
	S = bq
bb:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fu == S {
		goto bc
	}
	br = S
bd:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(br+fx))) = uint8(bs)
	fy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fy + bs
be:
	bt = 1
	fA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fA + bt
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8494588
	bu = bt
	goto B
bf:
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(fc)
	fd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = fd
	goto a5
a3:
	m.StepsLeft = c - 1
	e7 = Fn11088(m, v, 1, 64)
	a = m.M
	c = m.StepsLeft
	if e7 == 0 {
		goto bf
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bl = e8
	goto a4
bg:
	fk = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(fk)
	goto a8
a6:
	m.StepsLeft = c - 1
	ff = Fn11088(m, v, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ff == 0 {
		goto bg
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bn = fg
	goto a7
bh:
	fs = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(fs)
	ft = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = ft
	goto bb
a9:
	m.StepsLeft = c - 1
	fn = Fn11088(m, v, 1, 64)
	a = m.M
	c = m.StepsLeft
	if fn == 0 {
		goto bh
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bp = fo
	goto ba
bi:
	fz = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(fz)
	goto be
bc:
	m.StepsLeft = c - 1
	fv = Fn11088(m, v, 1, 64)
	a = m.M
	c = m.StepsLeft
	if fv == 0 {
		goto bi
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	br = fw
	goto bd
C:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fC + bv
	fD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fD + bv
	bw = d + 32
	bx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bx == fE {
		goto bj
	}
	by = bx
bk:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(by+fH))) = uint8(bz)
	fI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bA = fI + bz
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bA
	T = bA
bl:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fL == T {
		goto bm
	}
	bB = T
bn:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fP = 0
	*(*uint8)(unsafe.Add(a, uint32(bB+fO))) = uint8(fP)
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fQ + 1
bo:
	U = 1
	fS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fS + U
	bC = 0
	m.StepsLeft = c - 1
	Fn4706(m, b, bC)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn11172(m, b, bC, U, 63)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8529594
	bD = U
	goto D
bp:
	fJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(fJ)
	fK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = fK
	goto bl
bj:
	m.StepsLeft = c - 1
	fF = Fn11088(m, bw, 1, 64)
	a = m.M
	c = m.StepsLeft
	if fF == 0 {
		goto bp
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	by = fG
	goto bk
bq:
	fR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(fR)
	goto bo
bm:
	m.StepsLeft = c - 1
	fM = Fn11088(m, bw, 1, 64)
	a = m.M
	c = m.StepsLeft
	if fM == 0 {
		goto bq
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bB = fN
	goto bn
E:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bE = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fU + bE
	fV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fV + bE
	w = d + 32
	bF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bF == fW {
		goto br
	}
	bG = bF
bs:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f0 = 0
	*(*uint8)(unsafe.Add(a, uint32(bG+fZ))) = uint8(f0)
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bH = f1 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH
	V = bH
bt:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f4 == V {
		goto bu
	}
	bI = V
bv:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f8 = 0
	*(*uint8)(unsafe.Add(a, uint32(bI+f7))) = uint8(f8)
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f9 + 1
bw:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gb + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bJ == gc {
		goto bx
	}
	bK = bJ
by:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gg = 134
	*(*uint8)(unsafe.Add(a, uint32(bK+gf))) = uint8(gg)
	gh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bL = gh + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bL
	W = bL
bz:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gk == W {
		goto bA
	}
	bM = W
bB:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(bM+gn))) = uint8(bN)
	gp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gp + bN
bC:
	bO = 1
	gr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gr + bO
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8429808
	bP = bO
	goto F
bD:
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(f2)
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = f3
	goto bt
br:
	m.StepsLeft = c - 1
	fX = Fn11088(m, w, 1, 64)
	a = m.M
	c = m.StepsLeft
	if fX == 0 {
		goto bD
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bG = fY
	goto bs
bE:
	ga = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ga)
	goto bw
bu:
	m.StepsLeft = c - 1
	f5 = Fn11088(m, w, 1, 64)
	a = m.M
	c = m.StepsLeft
	if f5 == 0 {
		goto bE
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bI = f6
	goto bv
bF:
	gi = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(gi)
	gj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = gj
	goto bz
bx:
	m.StepsLeft = c - 1
	gd = Fn11088(m, w, 1, 64)
	a = m.M
	c = m.StepsLeft
	if gd == 0 {
		goto bF
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bK = ge
	goto by
bG:
	gq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(gq)
	goto bC
bA:
	m.StepsLeft = c - 1
	gl = Fn11088(m, w, 1, 64)
	a = m.M
	c = m.StepsLeft
	if gl == 0 {
		goto bG
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bM = gm
	goto bB
G:
	X = 1
	gt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gt + X
	gu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gu + X
	gv = 15
	Y = d + 32
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bQ == gw {
		goto bH
	}
	bR = bQ
bI:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gA = 19
	*(*uint8)(unsafe.Add(a, uint32(bR+gz))) = uint8(gA)
	gB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bS = gB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS
	Z = bS
bJ:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gE == Z {
		goto bK
	}
	bT = Z
bL:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gI = 0
	*(*uint8)(unsafe.Add(a, uint32(bT+gH))) = uint8(gI)
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gJ + 1
bM:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gL + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bU == gM {
		goto bN
	}
	bV = bU
bO:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(bV+gP))) = uint8(gv)
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gQ + 1
bP:
	bW = 1
	m.StepsLeft = c - 1
	Fn11172(m, b, bW, bW, 63)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8479599
	bX = X
	goto H
bQ:
	gC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(gC)
	gD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = gD
	goto bJ
bH:
	m.StepsLeft = c - 1
	gx = Fn1773(m, Y, 1)
	a = m.M
	c = m.StepsLeft
	if gx == 0 {
		goto bQ
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bR = gy
	goto bI
bR:
	gK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(gK)
	goto bM
bK:
	m.StepsLeft = c - 1
	gF = Fn1773(m, Y, 1)
	a = m.M
	c = m.StepsLeft
	if gF == 0 {
		goto bR
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bT = gG
	goto bL
bS:
	gR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(gR)
	goto bP
bN:
	m.StepsLeft = c - 1
	gN = Fn1773(m, Y, 1)
	a = m.M
	c = m.StepsLeft
	if gN == 0 {
		goto bS
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bV = gO
	goto bO
I:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bY = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gT + bY
	gU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gU + bY
	x = d + 32
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bZ == gV {
		goto bT
	}
	b0 = bZ
bU:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gZ = 9
	*(*uint8)(unsafe.Add(a, uint32(b0+gY))) = uint8(gZ)
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b1 = g0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b1
	aa = b1
bV:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g3 == aa {
		goto bW
	}
	b2 = aa
bX:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b2+g6))) = uint8(g7)
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g8 + 1
bY:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ha + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if b3 == hb {
		goto bZ
	}
	b4 = b3
b0:
	he = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hf = 135
	*(*uint8)(unsafe.Add(a, uint32(b4+he))) = uint8(hf)
	hg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b5 = hg + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b5
	ab = b5
b1:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hj == ab {
		goto b2
	}
	b6 = ab
b3:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(b6+hm))) = uint8(b7)
	hn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hn + b7
b4:
	b8 = 1
	hp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hp + b8
	m.StepsLeft = c - 1
	Fn4706(m, b, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8414921
	b9 = b8
	goto J
b5:
	g1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(g1)
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = g2
	goto bV
bT:
	m.StepsLeft = c - 1
	gW = Fn11088(m, x, 1, 64)
	a = m.M
	c = m.StepsLeft
	if gW == 0 {
		goto b5
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b0 = gX
	goto bU
b6:
	g9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(g9)
	goto bY
bW:
	m.StepsLeft = c - 1
	g4 = Fn11088(m, x, 1, 64)
	a = m.M
	c = m.StepsLeft
	if g4 == 0 {
		goto b6
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b2 = g5
	goto bX
b7:
	hh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(hh)
	hi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = hi
	goto b1
bZ:
	m.StepsLeft = c - 1
	hc = Fn11088(m, x, 1, 64)
	a = m.M
	c = m.StepsLeft
	if hc == 0 {
		goto b7
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b4 = hd
	goto b0
b8:
	ho = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ho)
	goto b4
b2:
	m.StepsLeft = c - 1
	hk = Fn11088(m, x, 1, 64)
	a = m.M
	c = m.StepsLeft
	if hk == 0 {
		goto b8
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b6 = hl
	goto b3
i:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	hv = hu + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(hv)
	goto K
L:
	m.StepsLeft = c - 1
	Fn1062(m, ca)
	a = m.M
	c = m.StepsLeft
	goto M
N:
	m.StepsLeft = c - 1
	Fn1062(m, cb)
	a = m.M
	c = m.StepsLeft
	goto O
P:
	m.StepsLeft = c - 1
	Fn1062(m, cc)
	a = m.M
	c = m.StepsLeft
	goto Q
b9:
	if g&-17179869184 == -532575944704 {
		goto ca
	}
	if uint64(g) <= 18446743528248705023 {
		goto cb
	}
	ct = int64(uint64(g+498216206336) >> 32)
	if uint64(ct) <= 3 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if cs != -515396075520 {
		goto b9
	}
	j = base.B2i32(base.I32_wrap_i64(g) != 0)
	goto b
ca:
	j = 0
	goto b
cb:
	cu = base.F64_reinterpret_i64(g)
	cv = float64(0)
	j = base.F64_gt(cu, cv) | base.F64_lt(cu, cv)
	goto b
cd:
	o = base.I32_wrap_i64(g)
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if hC&48 != 0 {
		af = ac
		goto j
	}
	hD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	if hE != 25437567 {
		af = ac
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(o)))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+4)))
	if hF&48 != 0 {
		y = o
		goto f
	}
	l = o
	cf = ce
ce:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	if hH != 25437567 {
		y = l
		goto f
	}
	hI = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+672))
	hK = *(*int32)(unsafe.Add(a, uint32(cf)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	if hJ == hL {
		y = l
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if f == 0 {
		goto c
	}
	ad = f & -1048576
	hM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if hM != 0 {
		goto c
	}
	cg = ad - -64
	hN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cg+int32(uint32(f)>>6)&16380-256)))))
	ch = int32(uint32(f) >> 3)
	if int32(uint32(hN)>>(uint(ch)%32))&1 != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	hO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+8))))
	if hO != 0 {
		goto cf
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if hS == 1 {
		goto c
	}
	cl = 1
	cm = ch&131071 + cl
	hT = 0
	hU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cg+int32(uint32(cm)>>3)&32764-256)))))
	if int32(uint32(hU)>>(uint(cm)%32))&cl == hT {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3593(m, f)
	a = m.M
	c = m.StepsLeft
c:
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+4)))
	if hV&48 == 0 {
		l = f
		cf = cn
		goto ce
	}
	y = f
f:
	hW = *(*int32)(unsafe.Add(a, uint32(y)))
	af = hW
j:
	hX = *(*int32)(unsafe.Add(a, uint32(af)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(hY)+4)))
	j = base.B2i32(hZ&64 == 0)
	goto b
cc:
	cd = 1
	switch base.I32_wrap_i64(ct) - cd {
	case 0:
	case 1:
		goto cg
	case 2:
		j = cd
		goto b
	default:
		goto cd
	}
	hB = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g))+4))
	j = base.B2i32(hB != 0)
	goto b
cg:
	hA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g))+4))
	j = base.B2i32(hA != 0)
	goto b
cf:
	hP = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ci = 7
	cj = f & ci
	if cj == ci {
		goto ch
	}
	ck = cj
ci:
	m.StepsLeft = c - 1
	Fn3508(m, hP, f&-8, ck)
	a = m.M
	c = m.StepsLeft
	goto c
ch:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ<<2)+uint32(_consts[6])))
	ck = hR
	goto ci
}
func Fn5279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aZ, fT, c, fU, cJ, fV, aK, cK, cL, cM, cN, cO, cP, fW, Q, fX int32
	var cQ, fY, cR, s, ag, aL, aM, fZ, cS, e, a0, av, i, cT, ah, cU int32
	var f0, f1, cV, a1, a2, a3, cW, f2, f3, f4, f5, f6, f7, f8, a4, cX int32
	var f9, B, ga, cY, cZ, aw, gb, a5, V, a6, gc, gd, c0, c1, ge, gf int32
	var gg, gh, gi, gj, a7, aN, c2, gk, gl, c3, c4, c5, gm, c6, gn, gp int32
	var gq, c7, a8, ax, j, c8, ai, c9, gr, gs, da, a9, ba, bb, db, gt int32
	var gu, gv, gw, gx, dc, gy, C, gz, gA, gB, gC, dd, de, gD, df, dg int32
	var bc, D, gE, gF, bd, gG, gH, gI, dh, di, gJ, be, gK, gL, gM, dj int32
	var aO, gN, dk, bf, dl, bg, dm, bh, dn, gO, do, dp, dq, dr, u, gP int32
	var R, gQ, gR, gS, gT, gU, gV, gW, ds, gX, gY, gZ, g0, g1, bi, g2 int32
	var g3, dt, g4, du, dv, aP, g5, g6, g7, g8, aQ, g9, ha, hb, bj, dw int32
	var hc, E, hd, dx, dy, ay, he, bk, W, bl, hf, hg, dz, dA, hh, hi int32
	var hj, hk, hl, hm, bm, aj, dB, hn, ho, bn, g, bo, dC, ak, dD, hp int32
	var dE, hq, al, d, bp, az, k, dF, am, dG, hr, hs, dH, bq, br, bs int32
	var dI, ht, hu, hv, hw, hx, hy, hz, bt, dJ, hA, F, hB, dK, dL, aA int32
	var hC, bu, X, bv, hD, hE, dM, dN, hF, hG, hH, hI, hJ, hK, bw, aR int32
	var dO, hL, hM, dP, dQ, dR, hN, dS, hO, hP, hQ, bx, aB, l, dT, an int32
	var dU, hR, hS, dV, by, bz, bA, dW, hT, hU, hV, hW, hX, dX, hY, G int32
	var hZ, h0, h1, h2, dY, dZ, h3, d0, d1, bB, H, h4, h5, bC, h6, h7 int32
	var h8, d2, d3, h9, bD, ia, ib, ic, d4, aS, id, d5, bE, d6, bF, d7 int32
	var bG, d8, ie, d9, ea, eb, ec, v, ig, S, ih, ii, ij, ik, il, im int32
	var in, ed, io, ip, iq, ir, is, bH, it, iu, w, bI, aC, n, ee, ao int32
	var ef, iv, iw, eg, bJ, bK, bL, eh, ix, iy, iz, iA, iB, iC, iD, bM int32
	var ei, iE, I, iF, ej, ek, aD, iG, bN, Y, bO, iH, iI, el, em, iJ int32
	var iK, iL, iM, iN, iO, bP, iP, iQ, en, eo, iR, iS, iT, iU, iV, iW int32
	var iX, iY, ep, aT, bQ, eq, er, iZ, es, i0, i1, i2, Z, bR, et, aE int32
	var o, eu, ap, ev, i3, i4, ew, bS, bT, bU, ex, i5, i6, i7, i8, i9 int32
	var ja, ey, jb, J, jc, jd, je, jf, ez, eA, jg, eB, eC, bV, K, jh int32
	var ji, bW, jj, jk, jl, eD, eE, jm, bX, jn, jo, jp, eF, aU, jq, eG int32
	var bY, eH, bZ, eI, b0, eJ, jr, eK, eL, eM, eN, x, js, T, jt, ju int32
	var jv, jw, jx, jy, jz, eO, jA, jB, jC, jD, jE, b1, jF, jG, eP, jH int32
	var b2, jI, jJ, aV, eQ, jK, jL, jM, jN, aW, jO, jP, jQ, b3, eR, jR int32
	var L, jS, eS, eT, aF, jT, b4, aa, b5, jU, jV, eU, eV, jW, jX, jY int32
	var jZ, j0, j1, b6, eW, eX, j2, j3, j4, j5, j6, eY, aX, eZ, aq, t int32
	var f, e0, b7, aG, p, e1, ar, e2, j7, j8, e3, b8, b9, ca, e4, j9 int32
	var ka, kb, kc, kd, e5, ke, N, kf, kg, kh, ki, e6, e7, kj, e8, e9 int32
	var cb, O, kk, kl, cc, km, kn, ko, fa, fb, kp, cd, kq, kr, ks, fc int32
	var aY, kt, fd, ce, fe, cf, ff, cg, fg, ku, fh, fi, fj, fk, y, kv int32
	var U, kw, kx, ky, kz, kA, kB, kC, fl, kD, kE, kF, kG, kH, ch, kI int32
	var kJ, ci, cj, aH, q, fm, as, fn, kK, kL, fo, ck, cl, cm, fp, kM int32
	var kN, kO, kP, kQ, fq, cn, at, kR, fr, co, cp, cq, fs, kS, cr, ft int32
	var fu, fv, fw, fx, fy, z, A, fz, kT, fA, kU, fB, kV, fC, kW, fD int32
	var kX, fE, kY, fF, kZ, fG, k0, cs, fH, ab, k1, k2, ct, fI, k3, P int32
	var k4, fJ, fK, aI, k5, cu, ac, cv, k6, k7, fL, fM, k8, k9, la, lb int32
	var lc, ld, cw, aJ, h int32
	var ad, cx, le, r, au, cy, fN, fO, fP, cz, lf, fQ, cA, lg, cB, lh int64
	var li, cC, lj, fR, cD, lk, cE, ll, cF, lm, ln, cG, lo, cH, lp, cI int64
	var lq int64
	var lr, ae, fS, af float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gq, gz, gA, gB, gN, gX, g2, hQ, hZ, h0, h1, id, io, it, i2, jc
	_, _, _, _, _, _, _, _, _, _, _ = jd, je, jq, jA, jF, kf, kg, kh, kt, kD, kI
	aZ = 0
	fT = m.G0
	c = fT - 32
	m.G0 = c
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	cx = ad & -4294967296
	if cx == -523986010112 {
		goto ah
	}
	if ad&-2147483648 == -541165879296 {
		r = ad & 2147483647
		goto q
	}
	if cx == -541165879296 {
		af = base.F64_convert_i32_s(base.I32_wrap_i64(ad))
		goto p
	}
	if uint64(ad) < 18446743528248705024 {
		goto ai
	}
	if cx != -489626271744 {
		goto F
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ad))))
	if cJ&2048 == 0 {
		goto F
	}
	af = base.F64_convert_i32_u(int32(uint32(cJ) >> 16))
p:
	if base.F64_lt(af, float64(0))|base.F64_ge(af, float64(9.007199254740992e+15)) == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	b = m.StepsLeft
ak:
	h = 0
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
al:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604311
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int64)(unsafe.Add(a, uint32(aK+40)))
	if base.B2i32(au&8 == 0) == 0 {
		goto am
	}
	if base.B2i32(au&128 == 0) == 0 {
		goto an
	}
	if base.B2i32(au&64 == 0) == 0 {
		goto ao
	}
	cy = au & 7
	if cy == 4 {
		goto ap
	}
	if 2147483648 <= uint64(r) {
		goto aq
	}
	cP = 0
	fN = au & 16
	if base.B2i32(l3 == cP)|base.B2i32(fN == 0) == cP {
		goto ar
	}
	bn = aK + 16
	g = base.I32_wrap_i64(r)
	if uint64(r) < 97 {
		goto G
	}
	bo = base.I32_wrap_i64(au) & 7
	switch bo - 1 {
	case 0, 6:
		goto as
	default:
	}
G:
	aV = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if uint32(aV) < uint32(g) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	if 97 <= uint64(r) {
		goto au
	}
	aX = 0
	if r == 0 {
		goto av
	}
	if uint64(r) < 17 {
		goto aw
	}
	if uint64(r) < 33 {
		goto ax
	}
	if uint64(r) < 65 {
		goto ay
	}
	eZ = 24
az:
	aq = eZ
	t = aX
l:
	m.StepsLeft = b - 1
	f = Fn11186(m, l0, 8637760, aq, 4, 25454032)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto aA
	}
	ci = 0
	if t == ci {
		ab = ci
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	ab = ci
m:
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+796))
	if k2 == 0 {
		aJ = ab
		goto r
	}
	ct = c + 24
	fI = 0
	k3 = m.G0
	P = k3 - 16
	m.G0 = P
	k4 = *(*int32)(unsafe.Add(a, uint32(ct)))
	fJ = *(*int32)(unsafe.Add(a, uint32(k4)+88))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+248))
	*(*int32)(unsafe.Add(a, uint32(fJ)+248)) = fI
	if fK == fI {
		goto H
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ct)))
	k5 = *(*int32)(unsafe.Add(a, uint32(aI)+1100))
	if 1 < k5 {
		goto H
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aI)+160))
	*(*int32)(unsafe.Add(a, uint32(aI)+160)) = cu + 1
	ac = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+1304)))
	if k6 != 0 {
		cw = cu
		goto I
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(ac)+1100))
	if k7 == 4 {
		cw = cu
		goto I
	}
	fL = 1
	*(*uint8)(unsafe.Add(a, uint32(cv)+1304)) = uint8(fL)
	fM = 12
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ac + fM
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = fK
	k8 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = P + 4
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	m.StepsLeft = b - 1
	Fn5501(m, k9, ac, P+fM)
	a = m.M
	b = m.StepsLeft
	la = *(*int32)(unsafe.Add(a, uint32(P)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(la))) = lb
	lc = 0
	*(*uint8)(unsafe.Add(a, uint32(cv)+1304)) = uint8(lc)
	ld = *(*int32)(unsafe.Add(a, uint32(aI)+160))
	cw = ld - fL
I:
	*(*int32)(unsafe.Add(a, uint32(aI)+160)) = cw
H:
	m.G0 = P + 16
	aJ = ab
r:
	if aJ == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn5281(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	h = aJ
	goto a
ah:
	fU = *(*int32)(unsafe.Add(a, uint32(l1)))
	le = int64(*(*uint32)(unsafe.Add(a, uint32(fU+24))))
	r = le
	goto q
aj:
	r = base.I64_trunc_sat_f64_u(af)
	goto q
ai:
	ae = base.F64_reinterpret_i64(ad)
aC:
	if base.F64_eq(ae, float64(0)) != 0 {
		af = float64(0)
		goto p
	}
	if base.F64_eq(ae, ae) != 0 {
		goto aD
	}
	fS = float64(0)
aE:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(ae)&9223372036854775807) {
		af = fS
		goto p
	}
	af = base.F64_add(base.F64_trunc(ae), float64(0))
	goto p
F:
	m.StepsLeft = b - 1
	fV = Fn1672(m, l0, l2, c+8)
	a = m.M
	b = m.StepsLeft
	if fV == 0 {
		goto ak
	}
	lr = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ae = lr
	goto aC
aD:
	fS = ae
	goto aE
am:
	cK = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 602, cK, 1)
	a = m.M
	b = m.StepsLeft
	h = cK
	goto a
an:
	cL = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 603, cL, 1)
	a = m.M
	b = m.StepsLeft
	h = cL
	goto a
ao:
	cM = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 604, cM, 1)
	a = m.M
	b = m.StepsLeft
	h = cM
	goto a
ap:
	cN = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 417, cN, 1)
	a = m.M
	b = m.StepsLeft
	h = cN
	goto a
aq:
	cO = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, cO, 1)
	a = m.M
	b = m.StepsLeft
	h = cO
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 12
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fW
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
	Q = base.I32_wrap_i64(r)
	fX = *(*int32)(unsafe.Add(a, uint32(aK+48)))
	if uint32(fX) < uint32(Q) {
		goto aF
	}
	fY = m.G0
	cR = 16
	s = fY - cR
	m.G0 = s
	ag = c + cR
	aL = *(*int32)(unsafe.Add(a, uint32(ag)))
	fO = *(*int64)(unsafe.Add(a, uint32(aL+48)))
	aM = base.I32_wrap_i64(fO)
	if uint32(aM) < 89 {
		goto aG
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aL+40)))
	switch fZ&7 - 1 {
	case 0, 6:
		goto aH
	default:
	}
aG:
	li = *(*int64)(unsafe.Add(a, uint32(aL+24)))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l0
	m.StepsLeft = b - 1
	Fn5299(m, s+8, l0, Q, aM, 8637760)
	a = m.M
	b = m.StepsLeft
	du = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if du == 0 {
		goto aI
	}
	dv = base.I32_wrap_i64(li)
	if uint32(Q) < uint32(dv) {
		goto aJ
	}
	aP = dv
aK:
	if aP == 0 {
		aQ = du
		goto J
	}
	if aP != 0 {
		goto aL
	}
aM:
	g8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aQ = g8
J:
	g9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+88))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+796))
	if hb != 0 {
		goto aN
	}
aO:
	if aQ == 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn5281(m, l0, ag)
	a = m.M
	b = m.StepsLeft
	aj = aQ
n:
	m.G0 = s + 16
	dB = aj
aQ:
	hn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hn))) = ho
	h = dB
	goto a
aF:
	cQ = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 625, cQ, 1)
	a = m.M
	b = m.StepsLeft
	dB = cQ
	goto aQ
aH:
	cS = *(*int32)(unsafe.Add(a, uint32(aL+24)))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l0
	m.StepsLeft = b - 1
	e = Fn11186(m, l0, 8637760, 12, 5, 25454056)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto aR
	}
aS:
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+796))
	if f8 != 0 {
		goto aT
	}
aU:
	if e == 0 {
		goto aV
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ag)))
	c2 = aN + 40
	fQ = *(*int64)(unsafe.Add(a, uint32(c2)))
	cA = fQ & 7
	if cA == 6 {
		goto aW
	}
	c3 = aZ
	c4 = aZ
aX:
	*(*int64)(unsafe.Add(a, uint32(c2))) = fQ&4294967288 | -541165879294
	c5 = aN + 16
	lg = int64(*(*uint32)(unsafe.Add(a, uint32(c5))))
	*(*int64)(unsafe.Add(a, uint32(c5))) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(ag)))
	c6 = gm & -1048576
	gn = *(*int32)(unsafe.Add(a, uint32(c6)))
	if gn == 0 {
		goto aY
	}
aZ:
	m.StepsLeft = b - 1
	Fn5281(m, l0, ag)
	a = m.M
	b = m.StepsLeft
	c7 = e + 48
	*(*int64)(unsafe.Add(a, uint32(c7))) = fO & 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = base.I64_extend_i32_u(Q)
	a8 = e + 40
	*(*int64)(unsafe.Add(a, uint32(a8))) = -541165879280
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = -532575944704
	ax = 2
	cB = *(*int64)(unsafe.Add(a, uint32(s+8)))
	*(*int64)(unsafe.Add(a, uint32(e+32))) = cB
	if uint64(cB) < 18446743571198377984 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cB)&-1048576)))
	if j == 0 {
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+188))
	if c8 != e {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(ax) < uint32(ai) {
		goto a0
	}
	gs = *(*int32)(unsafe.Add(a, uint32(j)+196))
	da = gs + ai
	if uint32(da) < uint32(ax) {
		goto s
	}
	a9 = 3
	ba = da
a1:
	if uint32(ax) < uint32(ai) {
		goto a2
	}
	bb = ai
a3:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = bb
	if uint32(a9) < uint32(ba) {
		goto a4
	}
	db = a9
a5:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = db - bb
a6:
	*(*int64)(unsafe.Add(a, uint32(e+16))) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(a8))) = cA | lh&4294967288 | -541165879296
	if cA == 6 {
		goto a7
	}
a8:
	dc = e & -1048576
	gy = *(*int32)(unsafe.Add(a, uint32(dc)))
	if gy != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(dc)+32))
	gz = 48
	gA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+48))))
	gB = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(C)+48)), base.Ui32(aM)))
	gC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+48))))
	dd = *(*int32)(unsafe.Add(a, uint32(C)+60))
	if uint32(gC) < uint32(dd) {
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(C)))
	gD = *(*int32)(unsafe.Add(a, uint32(de)+968))
	if gD != 0 {
		goto b
	}
	df = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+48))))
	dg = *(*int32)(unsafe.Add(a, uint32(C)+68))
	if dg == -1 {
		goto a9
	}
	bc = dg
ba:
	if uint32(df) < uint32(bc) {
		goto b
	}
	D = de + 832
	gE = 5
	gF = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(gF+172)))
	gG = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+968))
	if gH != 0 {
		goto b
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	dh = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+2349)) = uint16(dh)
	di = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+2348)) = uint8(di)
	*(*uint8)(unsafe.Add(a, uint32(D)+2351)) = uint8(dh)
	*(*int64)(unsafe.Add(a, uint32(D)+2340)) = base.I64_extend_i32_u(df) | base.I64_extend_i32_u(bc)<<32
	if gI == di {
		goto bb
	}
	gZ = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+2316)) = uint8(gZ)
	g0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+3196))))
	if g0 != 99 {
		goto b
	}
bc:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(D)+3196)), uint32(gE))
	g1 = *(*int32)(unsafe.Add(a, uint32(D)))
	bi = *(*int32)(unsafe.Add(a, uint32(g1)+68))
	g2 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bi)+1260)), base.Ui32(int32(2))))
	g3 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bi)+1276)), uint32(g3))
	m.StepsLeft = b - 1
	Fn7353(m, bi)
	a = m.M
	b = m.StepsLeft
b:
	if uint32(cS) <= uint32(Q) {
		aj = e
		goto n
	}
	dt = cS - Q
	if dt == 0 {
		aj = e
		goto n
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	base.MemoryFill(m, g4+Q, int32(0), dt)
	aj = e
	goto n
aR:
	fP = 0
	*(*int64)(unsafe.Add(a, uint32(e+48))) = fP
	*(*int64)(unsafe.Add(a, uint32(e+24))) = fP
	a0 = e + 40
	*(*int64)(unsafe.Add(a, uint32(a0))) = -541165879280
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = -532575944704
	av = 2
	cz = *(*int64)(unsafe.Add(a, uint32(s+8)))
	*(*int64)(unsafe.Add(a, uint32(e+32))) = cz
	if uint64(cz) < 18446743571198377984 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cz)&-1048576)))
	if i == 0 {
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if cT != e {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(av) < uint32(ah) {
		goto bd
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(i)+196))
	cV = f1 + ah
	if uint32(cV) < uint32(av) {
		goto t
	}
	a1 = 3
	a2 = cV
be:
	if uint32(av) < uint32(ah) {
		goto bf
	}
	a3 = ah
bg:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = a3
	if uint32(a1) < uint32(a2) {
		goto bh
	}
	cW = a1
bi:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = cW - a3
bj:
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	lf = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(a0))) = lf&4294967288 | -541165879294
	goto aS
bk:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto bj
t:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if f2 != 1 {
		goto e
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if f3 != 0 {
		goto e
	}
	if cT != 0 {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = av
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = e
	f5 = *(*int32)(unsafe.Add(a, uint32(i)+172))
	f6 = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(f5) < uint32(f6) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto e
bd:
	cU = 3
	if uint32(cU) < uint32(ah) {
		goto t
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(i)+196))
	a1 = cU
	a2 = f0 + ah
	goto be
bf:
	a3 = av
	goto bg
bh:
	cW = a2
	goto bi
bl:
	m.StepsLeft = b - 1
	f4 = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if f4 == 0 {
		goto bk
	}
	goto bm
aT:
	a4 = s + 4
	cX = 0
	f9 = m.G0
	B = f9 - 16
	m.G0 = B
	ga = *(*int32)(unsafe.Add(a, uint32(a4)))
	cY = *(*int32)(unsafe.Add(a, uint32(ga)+88))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+248))
	*(*int32)(unsafe.Add(a, uint32(cY)+248)) = cX
	if cZ == cX {
		goto K
	}
	aw = *(*int32)(unsafe.Add(a, uint32(a4)))
	gb = *(*int32)(unsafe.Add(a, uint32(aw)+1100))
	if 1 < gb {
		goto K
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aw)+160))
	*(*int32)(unsafe.Add(a, uint32(aw)+160)) = a5 + 1
	V = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(V)+84))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+1304)))
	if gc != 0 {
		a7 = a5
		goto L
	}
	gd = *(*int32)(unsafe.Add(a, uint32(V)+1100))
	if gd == 4 {
		a7 = a5
		goto L
	}
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(a6)+1304)) = uint8(c0)
	c1 = 12
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = V + c1
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cZ
	ge = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = B + 4
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(V)+88))
	m.StepsLeft = b - 1
	Fn5501(m, gf, V, B+c1)
	a = m.M
	b = m.StepsLeft
	gg = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gh
	gi = 0
	*(*uint8)(unsafe.Add(a, uint32(a6)+1304)) = uint8(gi)
	gj = *(*int32)(unsafe.Add(a, uint32(aw)+160))
	a7 = gj - c0
L:
	*(*int32)(unsafe.Add(a, uint32(aw)+160)) = a7
K:
	m.G0 = B + 16
	goto aU
aV:
	aj = 0
	goto n
aW:
	gk = *(*int32)(unsafe.Add(a, uint32(aN+52)))
	gl = *(*int32)(unsafe.Add(a, uint32(aN+48)))
	c3 = gl
	c4 = gk
	goto aX
aY:
	gp = *(*int32)(unsafe.Add(a, uint32(c6)+32))
	gq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(gp)+48)), base.Ui32(aM)))
	goto aZ
bn:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto a6
s:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if gt != 1 {
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if gu != 0 {
		goto d
	}
	if c8 != 0 {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = ax
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = e
	gw = *(*int32)(unsafe.Add(a, uint32(j)+172))
	gx = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(gw) < uint32(gx) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
	goto d
a0:
	c9 = 3
	if uint32(c9) < uint32(ai) {
		goto s
	}
	gr = *(*int32)(unsafe.Add(a, uint32(j)+196))
	a9 = c9
	ba = gr + ai
	goto a1
a2:
	bb = ax
	goto a3
a4:
	db = ba
	goto a5
bo:
	m.StepsLeft = b - 1
	gv = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if gv == 0 {
		goto bn
	}
	goto bp
a7:
	*(*int32)(unsafe.Add(a, uint32(e+52))) = c4
	*(*int32)(unsafe.Add(a, uint32(c7))) = c3
	goto a8
a9:
	bc = dd
	goto ba
bb:
	gJ = *(*int32)(unsafe.Add(a, uint32(D)))
	be = *(*int32)(unsafe.Add(a, uint32(gJ)+68))
	if be != bd {
		goto M
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+968))
	if gL&-2 == 2 {
		goto M
	}
	gM = *(*int32)(unsafe.Add(a, uint32(be)+112))
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(gM)+3668)) = uint8(dj)
	aO = *(*int32)(unsafe.Add(a, uint32(be)+112))
	gN = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aO)+4020)), base.Ui32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(aO)+944))
	if dk == 0 {
		goto N
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aO)+940))
	dl = dk << 2
	bg = dl - 4
	dm = 28
	if bg&dm != dm {
		goto bq
	}
	dr = bf
br:
	if uint32(bg) < 28 {
		goto N
	}
	u = dr
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = *(*int32)(unsafe.Add(a, uint32(u)))
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(gP)+2316)) = uint8(R)
	gQ = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*uint8)(unsafe.Add(a, uint32(gQ)+2316)) = uint8(R)
	gR = *(*int32)(unsafe.Add(a, uint32(u+8)))
	*(*uint8)(unsafe.Add(a, uint32(gR)+2316)) = uint8(R)
	gS = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*uint8)(unsafe.Add(a, uint32(gS)+2316)) = uint8(R)
	gT = *(*int32)(unsafe.Add(a, uint32(u+16)))
	*(*uint8)(unsafe.Add(a, uint32(gT)+2316)) = uint8(R)
	gU = *(*int32)(unsafe.Add(a, uint32(u+20)))
	*(*uint8)(unsafe.Add(a, uint32(gU)+2316)) = uint8(R)
	gV = *(*int32)(unsafe.Add(a, uint32(u+24)))
	*(*uint8)(unsafe.Add(a, uint32(gV)+2316)) = uint8(R)
	gW = *(*int32)(unsafe.Add(a, uint32(u+28)))
	*(*uint8)(unsafe.Add(a, uint32(gW)+2316)) = uint8(R)
	ds = u + 32
	if ds != bf+dl {
		u = ds
		goto bs
	}
N:
	gX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aO)+4020)), base.Ui32(int32(1))))
	gY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+3196))))
	if gY == 99 {
		goto bc
	}
	goto b
M:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	bh = bf
	dn = 0 - (int32(uint32(bg)>>2)+1)&7
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bh)))
	do = 1
	*(*uint8)(unsafe.Add(a, uint32(gO)+2316)) = uint8(do)
	dp = bh + 4
	dq = dn + do
	if dq != 0 {
		bh = dp
		dn = dq
		goto bt
	}
	dr = dp
	goto br
aI:
	aQ = 0
	goto J
aJ:
	aP = Q
	goto aK
aL:
	g5 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+16)))
	base.MemoryCopy(m, g5, g7, aP)
	goto aM
aN:
	bj = s + 4
	dw = 0
	hc = m.G0
	E = hc - 16
	m.G0 = E
	hd = *(*int32)(unsafe.Add(a, uint32(bj)))
	dx = *(*int32)(unsafe.Add(a, uint32(hd)+88))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+248))
	*(*int32)(unsafe.Add(a, uint32(dx)+248)) = dw
	if dy == dw {
		goto O
	}
	ay = *(*int32)(unsafe.Add(a, uint32(bj)))
	he = *(*int32)(unsafe.Add(a, uint32(ay)+1100))
	if 1 < he {
		goto O
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ay)+160))
	*(*int32)(unsafe.Add(a, uint32(ay)+160)) = bk + 1
	W = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(W)+84))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+1304)))
	if hf != 0 {
		bm = bk
		goto P
	}
	hg = *(*int32)(unsafe.Add(a, uint32(W)+1100))
	if hg == 4 {
		bm = bk
		goto P
	}
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(bl)+1304)) = uint8(dz)
	dA = 12
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = W + dA
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = dy
	hh = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = E + 4
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(W)+88))
	m.StepsLeft = b - 1
	Fn5501(m, hi, W, E+dA)
	a = m.M
	b = m.StepsLeft
	hj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hk
	hl = 0
	*(*uint8)(unsafe.Add(a, uint32(bl)+1304)) = uint8(hl)
	hm = *(*int32)(unsafe.Add(a, uint32(ay)+160))
	bm = hm - dz
P:
	*(*int32)(unsafe.Add(a, uint32(ay)+160)) = bm
O:
	m.G0 = E + 16
	goto aO
aP:
	aj = 0
	goto n
as:
	if fN == 0 {
		goto bu
	}
	dC = 32
bv:
	ak = *(*int32)(unsafe.Add(a, uint32(bn+dC)))
	if ak == g {
		goto bw
	}
	if cy != 1 {
		goto G
	}
	switch bo - 1 {
	case 0, 6:
		goto bx
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604311
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	dC = 8
	goto bv
bw:
	switch bo - 1 {
	case 0, 6:
		al = g
		goto by
	default:
	}
	if cy != 5 {
		goto al
	}
	dD = *(*int32)(unsafe.Add(a, _consts[20]))
	hp = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	dE = dD + hp - 1
	hq = base.I32_rem_u_s(dE, dD)
	al = dE - hq
by:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	m.StepsLeft = b - 1
	d = Fn11186(m, l0, 8637760, 8, 4, 25454032)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto bz
	}
bA:
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+796))
	if hz != 0 {
		goto bB
	}
bC:
	if d == 0 {
		goto bD
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	dO = aR + 40
	fR = *(*int64)(unsafe.Add(a, uint32(dO)))
	cD = fR & 7
	if cD == 6 {
		goto bE
	}
	dP = 0
	dQ = aZ
bF:
	*(*int64)(unsafe.Add(a, uint32(dO))) = fR&4294967288 | -541165879294
	dR = aR + 16
	lk = int64(*(*uint32)(unsafe.Add(a, uint32(dR))))
	*(*int64)(unsafe.Add(a, uint32(dR))) = 0
	if al == 0 {
		goto Q
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l1)))
	dS = hN & -1048576
	hO = *(*int32)(unsafe.Add(a, uint32(dS)))
	if hO != 0 {
		goto Q
	}
	hP = *(*int32)(unsafe.Add(a, uint32(dS)+32))
	hQ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(hP)+48)), base.Ui32(al)))
Q:
	m.StepsLeft = b - 1
	Fn5281(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bx = d + 40
	*(*int64)(unsafe.Add(a, uint32(bx))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(al)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -532575944704
	aB = 2
	cE = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(d+32))) = cE
	if uint64(cE) < 18446743571198377984 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cE)&-1048576)))
	if l == 0 {
		goto f
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l)+188))
	if dT != d {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if uint32(aB) < uint32(an) {
		goto bG
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l)+196))
	dV = hS + an
	if uint32(dV) < uint32(aB) {
		goto u
	}
	by = 3
	bz = dV
bH:
	if uint32(aB) < uint32(an) {
		goto bI
	}
	bA = an
bJ:
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = bA
	if uint32(by) < uint32(bz) {
		goto bK
	}
	dW = by
bL:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = dW - bA
bM:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(bx))) = cD | ll&4294967288 | -541165879296
	if cD == 6 {
		goto bN
	}
bO:
	if al == 0 {
		h = d
		goto a
	}
	dX = d & -1048576
	hY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if hY != 0 {
		h = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(dX)+32))
	hZ = 48
	h0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+48))))
	h1 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(G)+48)), base.Ui32(al)))
	h2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+48))))
	dY = *(*int32)(unsafe.Add(a, uint32(G)+60))
	if uint32(h2) < uint32(dY) {
		h = d
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(G)))
	h3 = *(*int32)(unsafe.Add(a, uint32(dZ)+968))
	if h3 != 0 {
		h = d
		goto a
	}
	d0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+48))))
	d1 = *(*int32)(unsafe.Add(a, uint32(G)+68))
	if d1 == -1 {
		goto bP
	}
	bB = d1
bQ:
	if uint32(d0) < uint32(bB) {
		h = d
		goto a
	}
	H = dZ + 832
	h4 = 5
	h5 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(h5+172)))
	h6 = *(*int32)(unsafe.Add(a, uint32(bC)+112))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+968))
	if h7 != 0 {
		goto v
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	d2 = 0
	*(*uint16)(unsafe.Add(a, uint32(H)+2349)) = uint16(d2)
	d3 = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+2348)) = uint8(d3)
	*(*uint8)(unsafe.Add(a, uint32(H)+2351)) = uint8(d2)
	*(*int64)(unsafe.Add(a, uint32(H)+2340)) = base.I64_extend_i32_u(d0) | base.I64_extend_i32_u(bB)<<32
	if h8 == d3 {
		goto bR
	}
	iq = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+2316)) = uint8(iq)
	ir = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+3196))))
	if ir != 99 {
		goto v
	}
bS:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(H)+3196)), uint32(h4))
	is = *(*int32)(unsafe.Add(a, uint32(H)))
	bH = *(*int32)(unsafe.Add(a, uint32(is)+68))
	it = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bH)+1260)), base.Ui32(int32(2))))
	iu = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bH)+1276)), uint32(iu))
	m.StepsLeft = b - 1
	Fn7353(m, bH)
	a = m.M
	b = m.StepsLeft
v:
	h = d
	goto a
bz:
	bp = d + 40
	*(*int64)(unsafe.Add(a, uint32(bp))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(d+24))) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -532575944704
	az = 2
	cC = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(d+32))) = cC
	if uint64(cC) < 18446743571198377984 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cC)&-1048576)))
	if k == 0 {
		goto g
	}
	dF = *(*int32)(unsafe.Add(a, uint32(k)+188))
	if dF != d {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if uint32(az) < uint32(am) {
		goto bT
	}
	hs = *(*int32)(unsafe.Add(a, uint32(k)+196))
	dH = hs + am
	if uint32(dH) < uint32(az) {
		goto w
	}
	bq = 3
	br = dH
bU:
	if uint32(az) < uint32(am) {
		goto bV
	}
	bs = am
bW:
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = bs
	if uint32(bq) < uint32(br) {
		goto bX
	}
	dI = bq
bY:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = dI - bs
bZ:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	lj = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(bp))) = lj&4294967288 | -541165879294
	goto bA
b0:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto bZ
w:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if ht != 1 {
		goto g
	}
	hu = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if hu != 0 {
		goto g
	}
	if dF != 0 {
		goto b1
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = az
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = d
	hw = *(*int32)(unsafe.Add(a, uint32(k)+172))
	hx = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(hw) < uint32(hx) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 21)
	a = m.M
	b = m.StepsLeft
	goto g
bT:
	dG = 3
	if uint32(dG) < uint32(am) {
		goto w
	}
	hr = *(*int32)(unsafe.Add(a, uint32(k)+196))
	bq = dG
	br = hr + am
	goto bU
bV:
	bs = az
	goto bW
bX:
	dI = br
	goto bY
b1:
	m.StepsLeft = b - 1
	hv = Fn1126(m, k+160, k+188)
	a = m.M
	b = m.StepsLeft
	if hv == 0 {
		goto b0
	}
	goto b2
bB:
	bt = c + 24
	dJ = 0
	hA = m.G0
	F = hA - 16
	m.G0 = F
	hB = *(*int32)(unsafe.Add(a, uint32(bt)))
	dK = *(*int32)(unsafe.Add(a, uint32(hB)+88))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+248))
	*(*int32)(unsafe.Add(a, uint32(dK)+248)) = dJ
	if dL == dJ {
		goto R
	}
	aA = *(*int32)(unsafe.Add(a, uint32(bt)))
	hC = *(*int32)(unsafe.Add(a, uint32(aA)+1100))
	if 1 < hC {
		goto R
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aA)+160))
	*(*int32)(unsafe.Add(a, uint32(aA)+160)) = bu + 1
	X = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(X)+84))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+1304)))
	if hD != 0 {
		bw = bu
		goto S
	}
	hE = *(*int32)(unsafe.Add(a, uint32(X)+1100))
	if hE == 4 {
		bw = bu
		goto S
	}
	dM = 1
	*(*uint8)(unsafe.Add(a, uint32(bv)+1304)) = uint8(dM)
	dN = 12
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = X + dN
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = dL
	hF = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = F + 4
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(X)+88))
	m.StepsLeft = b - 1
	Fn5501(m, hG, X, F+dN)
	a = m.M
	b = m.StepsLeft
	hH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hI
	hJ = 0
	*(*uint8)(unsafe.Add(a, uint32(bv)+1304)) = uint8(hJ)
	hK = *(*int32)(unsafe.Add(a, uint32(aA)+160))
	bw = hK - dM
S:
	*(*int32)(unsafe.Add(a, uint32(aA)+160)) = bw
R:
	m.G0 = F + 16
	goto bC
bD:
	h = 0
	goto a
bE:
	hL = *(*int32)(unsafe.Add(a, uint32(aR+52)))
	hM = *(*int32)(unsafe.Add(a, uint32(aR+48)))
	dP = hM
	dQ = hL
	goto bF
b3:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto bM
u:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if hT != 1 {
		goto f
	}
	hU = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if hU != 0 {
		goto f
	}
	if dT != 0 {
		goto b4
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = aB
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = d
	hW = *(*int32)(unsafe.Add(a, uint32(l)+172))
	hX = *(*int32)(unsafe.Add(a, uint32(l)+184))
	if uint32(hW) < uint32(hX) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, l, 21)
	a = m.M
	b = m.StepsLeft
	goto f
bG:
	dU = 3
	if uint32(dU) < uint32(an) {
		goto u
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l)+196))
	by = dU
	bz = hR + an
	goto bH
bI:
	bA = aB
	goto bJ
bK:
	dW = bz
	goto bL
b4:
	m.StepsLeft = b - 1
	hV = Fn1126(m, l+160, l+188)
	a = m.M
	b = m.StepsLeft
	if hV == 0 {
		goto b3
	}
	goto b5
bN:
	*(*int32)(unsafe.Add(a, uint32(d+52))) = dQ
	*(*int32)(unsafe.Add(a, uint32(d+48))) = dP
	goto bO
bP:
	bB = dY
	goto bQ
bR:
	h9 = *(*int32)(unsafe.Add(a, uint32(H)))
	bD = *(*int32)(unsafe.Add(a, uint32(h9)+68))
	if bD != bC {
		goto T
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bC)+112))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+968))
	if ib&-2 == 2 {
		goto T
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bD)+112))
	d4 = 1
	*(*uint8)(unsafe.Add(a, uint32(ic)+3668)) = uint8(d4)
	aS = *(*int32)(unsafe.Add(a, uint32(bD)+112))
	id = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aS)+4020)), base.Ui32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aS)+944))
	if d5 == 0 {
		goto U
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aS)+940))
	d6 = d5 << 2
	bF = d6 - 4
	d7 = 28
	if bF&d7 != d7 {
		goto b6
	}
	ec = bE
b7:
	if uint32(bF) < 28 {
		goto U
	}
	v = ec
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = *(*int32)(unsafe.Add(a, uint32(v)))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(ig)+2316)) = uint8(S)
	ih = *(*int32)(unsafe.Add(a, uint32(v+4)))
	*(*uint8)(unsafe.Add(a, uint32(ih)+2316)) = uint8(S)
	ii = *(*int32)(unsafe.Add(a, uint32(v+8)))
	*(*uint8)(unsafe.Add(a, uint32(ii)+2316)) = uint8(S)
	ij = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*uint8)(unsafe.Add(a, uint32(ij)+2316)) = uint8(S)
	ik = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*uint8)(unsafe.Add(a, uint32(ik)+2316)) = uint8(S)
	il = *(*int32)(unsafe.Add(a, uint32(v+20)))
	*(*uint8)(unsafe.Add(a, uint32(il)+2316)) = uint8(S)
	im = *(*int32)(unsafe.Add(a, uint32(v+24)))
	*(*uint8)(unsafe.Add(a, uint32(im)+2316)) = uint8(S)
	in = *(*int32)(unsafe.Add(a, uint32(v+28)))
	*(*uint8)(unsafe.Add(a, uint32(in)+2316)) = uint8(S)
	ed = v + 32
	if ed != bE+d6 {
		v = ed
		goto b8
	}
U:
	io = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aS)+4020)), base.Ui32(int32(1))))
	ip = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+3196))))
	if ip == 99 {
		goto bS
	}
	goto v
T:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	bG = bE
	d8 = 0 - (int32(uint32(bF)>>2)+1)&7
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bG)))
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(ie)+2316)) = uint8(d9)
	ea = bG + 4
	eb = d8 + d9
	if eb != 0 {
		bG = ea
		d8 = eb
		goto b9
	}
	ec = ea
	goto b7
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	m.StepsLeft = b - 1
	w = Fn11186(m, l0, 8637760, 8, 4, 25454032)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto ca
	}
cb:
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+796))
	if iD != 0 {
		goto cc
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 12
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = iP
	if w == 0 {
		goto ce
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	en = *(*int32)(unsafe.Add(a, uint32(iQ+16)))
	m.StepsLeft = b - 1
	eo = Fn1064(m, en, g)
	a = m.M
	b = m.StepsLeft
	if eo != 0 {
		bQ = eo
		goto V
	}
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS+172)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+112))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+968))
	if iV != 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	Fn3511(m, iR+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto cg
	case 1:
		goto ch
	case 2:
		goto ci
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	bI = w + 40
	*(*int64)(unsafe.Add(a, uint32(bI))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(w+24))) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -532575944704
	aC = 2
	cF = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(w+32))) = cF
	if uint64(cF) < 18446743571198377984 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cF)&-1048576)))
	if n == 0 {
		goto h
	}
	ee = *(*int32)(unsafe.Add(a, uint32(n)+188))
	if ee != w {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)+192))
	if uint32(aC) < uint32(ao) {
		goto cj
	}
	iw = *(*int32)(unsafe.Add(a, uint32(n)+196))
	eg = iw + ao
	if uint32(eg) < uint32(aC) {
		goto x
	}
	bJ = 3
	bK = eg
ck:
	if uint32(aC) < uint32(ao) {
		goto cl
	}
	bL = ao
cm:
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = bL
	if uint32(bJ) < uint32(bK) {
		goto cn
	}
	eh = bJ
co:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = eh - bL
cp:
	*(*int64)(unsafe.Add(a, uint32(w+16))) = 0
	lm = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(bI))) = lm&4294967288 | -541165879294
	goto cb
cq:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto cp
x:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if ix != 1 {
		goto h
	}
	iy = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if iy != 0 {
		goto h
	}
	if ee != 0 {
		goto cr
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = aC
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = w
	iA = *(*int32)(unsafe.Add(a, uint32(n)+172))
	iB = *(*int32)(unsafe.Add(a, uint32(n)+184))
	if uint32(iA) < uint32(iB) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3388(m, n, 21)
	a = m.M
	b = m.StepsLeft
	goto h
cj:
	ef = 3
	if uint32(ef) < uint32(ao) {
		goto x
	}
	iv = *(*int32)(unsafe.Add(a, uint32(n)+196))
	bJ = ef
	bK = iv + ao
	goto ck
cl:
	bL = aC
	goto cm
cn:
	eh = bK
	goto co
cr:
	m.StepsLeft = b - 1
	iz = Fn1126(m, n+160, n+188)
	a = m.M
	b = m.StepsLeft
	if iz == 0 {
		goto cq
	}
	goto cs
cc:
	bM = c + 24
	ei = 0
	iE = m.G0
	I = iE - 16
	m.G0 = I
	iF = *(*int32)(unsafe.Add(a, uint32(bM)))
	ej = *(*int32)(unsafe.Add(a, uint32(iF)+88))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+248))
	*(*int32)(unsafe.Add(a, uint32(ej)+248)) = ei
	if ek == ei {
		goto W
	}
	aD = *(*int32)(unsafe.Add(a, uint32(bM)))
	iG = *(*int32)(unsafe.Add(a, uint32(aD)+1100))
	if 1 < iG {
		goto W
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aD)+160))
	*(*int32)(unsafe.Add(a, uint32(aD)+160)) = bN + 1
	Y = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+1304)))
	if iH != 0 {
		bP = bN
		goto X
	}
	iI = *(*int32)(unsafe.Add(a, uint32(Y)+1100))
	if iI == 4 {
		bP = bN
		goto X
	}
	el = 1
	*(*uint8)(unsafe.Add(a, uint32(bO)+1304)) = uint8(el)
	em = 12
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = Y + em
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ek
	iJ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = I + 4
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	m.StepsLeft = b - 1
	Fn5501(m, iK, Y, I+em)
	a = m.M
	b = m.StepsLeft
	iL = *(*int32)(unsafe.Add(a, uint32(I)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iM
	iN = 0
	*(*uint8)(unsafe.Add(a, uint32(bO)+1304)) = uint8(iN)
	iO = *(*int32)(unsafe.Add(a, uint32(aD)+160))
	bP = iO - el
X:
	*(*int32)(unsafe.Add(a, uint32(aD)+160)) = bP
W:
	m.G0 = I + 16
	goto cd
y:
	jI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jJ
	h = b2
	goto a
ce:
	b2 = 0
	goto y
V:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(eq+16))) = 0
	er = eq + 40
	ln = *(*int64)(unsafe.Add(a, uint32(er)))
	*(*int64)(unsafe.Add(a, uint32(er))) = ln&4294967288 | -541165879294
	if ak == 0 {
		goto Y
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	es = iZ & -1048576
	i0 = *(*int32)(unsafe.Add(a, uint32(es)))
	if i0 != 0 {
		goto Y
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(es)+32))
	i2 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i1)+48)), base.Ui32(ak)))
Y:
	m.StepsLeft = b - 1
	Fn5281(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bR = Z + 40
	*(*int64)(unsafe.Add(a, uint32(bR))) = -541165879296
	et = 24
	*(*int64)(unsafe.Add(a, uint32(Z+et))) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -532575944704
	aE = 2
	cG = *(*int64)(unsafe.Add(a, uint32(c+et)))
	*(*int64)(unsafe.Add(a, uint32(Z+32))) = cG
	if uint64(cG) < 18446743571198377984 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cG)&-1048576)))
	if o == 0 {
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(o)+188))
	if eu != Z {
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)+192))
	if uint32(aE) < uint32(ap) {
		goto ct
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(o)+196))
	ew = i4 + ap
	if uint32(ew) < uint32(aE) {
		goto z
	}
	bS = 3
	bT = ew
cu:
	if uint32(aE) < uint32(ap) {
		goto cv
	}
	bU = ap
cw:
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = bU
	if uint32(bS) < uint32(bT) {
		goto cx
	}
	ex = bS
cy:
	*(*int32)(unsafe.Add(a, uint32(o)+196)) = ex - bU
cz:
	*(*int64)(unsafe.Add(a, uint32(Z+16))) = base.I64_extend_i32_u(bQ)
	lo = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(bR))) = lo&4294967288 | -541165879295
	ja = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ey = ja & -1048576
	jb = *(*int32)(unsafe.Add(a, uint32(ey)))
	if jb != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(ey)+32))
	jc = 48
	jd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+48))))
	je = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(J)+48)), base.Ui32(g)))
	jf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+48))))
	ez = *(*int32)(unsafe.Add(a, uint32(J)+60))
	if uint32(jf) < uint32(ez) {
		goto c
	}
	eA = *(*int32)(unsafe.Add(a, uint32(J)))
	jg = *(*int32)(unsafe.Add(a, uint32(eA)+968))
	if jg != 0 {
		goto c
	}
	eB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+48))))
	eC = *(*int32)(unsafe.Add(a, uint32(J)+68))
	if eC == -1 {
		goto cA
	}
	bV = eC
cB:
	if uint32(eB) < uint32(bV) {
		goto c
	}
	K = eA + 832
	jh = 5
	ji = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ji+172)))
	jj = *(*int32)(unsafe.Add(a, uint32(bW)+112))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+968))
	if jk != 0 {
		goto c
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	eD = 0
	*(*uint16)(unsafe.Add(a, uint32(K)+2349)) = uint16(eD)
	eE = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+2348)) = uint8(eE)
	*(*uint8)(unsafe.Add(a, uint32(K)+2351)) = uint8(eD)
	*(*int64)(unsafe.Add(a, uint32(K)+2340)) = base.I64_extend_i32_u(eB) | base.I64_extend_i32_u(bV)<<32
	if jl == eE {
		goto cC
	}
	jC = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+2316)) = uint8(jC)
	jD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+3196))))
	if jD != 99 {
		goto c
	}
cD:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K)+3196)), uint32(jh))
	jE = *(*int32)(unsafe.Add(a, uint32(K)))
	b1 = *(*int32)(unsafe.Add(a, uint32(jE)+68))
	jF = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(b1)+1260)), base.Ui32(int32(2))))
	jG = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b1)+1276)), uint32(jG))
	m.StepsLeft = b - 1
	Fn7353(m, b1)
	a = m.M
	b = m.StepsLeft
c:
	if uint32(g) <= uint32(ak) {
		goto Z
	}
	eP = g - ak
	if eP == 0 {
		goto Z
	}
	base.MemoryFill(m, bQ+ak, int32(0), eP)
Z:
	jH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b2 = jH
	goto y
A:
	if aT != 0 {
		bQ = aT
		goto V
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	b2 = 0
	goto y
cf:
	ep = 0
cE:
	aT = ep
	goto A
cg:
	m.StepsLeft = b - 1
	iY = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	ep = iY
	goto cE
ci:
	m.StepsLeft = b - 1
	iX = Fn1064(m, en, g)
	a = m.M
	b = m.StepsLeft
	aT = iX
	goto A
ch:
	m.StepsLeft = b - 1
	iW = Fn1063(m, g, 1)
	a = m.M
	b = m.StepsLeft
	aT = iW
	goto A
cF:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto cz
z:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if i5 != 1 {
		goto i
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(Z&-1048576)))
	if i6 != 0 {
		goto i
	}
	if eu != 0 {
		goto cG
	}
cH:
	*(*int32)(unsafe.Add(a, uint32(o)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = aE
	*(*int32)(unsafe.Add(a, uint32(o)+188)) = Z
	i8 = *(*int32)(unsafe.Add(a, uint32(o)+172))
	i9 = *(*int32)(unsafe.Add(a, uint32(o)+184))
	if uint32(i8) < uint32(i9) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, o, 21)
	a = m.M
	b = m.StepsLeft
	goto i
ct:
	ev = 3
	if uint32(ev) < uint32(ap) {
		goto z
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(o)+196))
	bS = ev
	bT = i3 + ap
	goto cu
cv:
	bU = aE
	goto cw
cx:
	ex = bT
	goto cy
cG:
	m.StepsLeft = b - 1
	i7 = Fn1126(m, o+160, o+188)
	a = m.M
	b = m.StepsLeft
	if i7 == 0 {
		goto cF
	}
	goto cH
cA:
	bV = ez
	goto cB
cC:
	jm = *(*int32)(unsafe.Add(a, uint32(K)))
	bX = *(*int32)(unsafe.Add(a, uint32(jm)+68))
	if bX != bW {
		goto aa
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bW)+112))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+968))
	if jo&-2 == 2 {
		goto aa
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	eF = 1
	*(*uint8)(unsafe.Add(a, uint32(jp)+3668)) = uint8(eF)
	aU = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	jq = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aU)+4020)), base.Ui32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(aU)+944))
	if eG == 0 {
		goto ab
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aU)+940))
	eH = eG << 2
	bZ = eH - 4
	eI = 28
	if bZ&eI != eI {
		goto cI
	}
	eN = bY
cJ:
	if uint32(bZ) < 28 {
		goto ab
	}
	x = eN
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	js = *(*int32)(unsafe.Add(a, uint32(x)))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(js)+2316)) = uint8(T)
	jt = *(*int32)(unsafe.Add(a, uint32(x+4)))
	*(*uint8)(unsafe.Add(a, uint32(jt)+2316)) = uint8(T)
	ju = *(*int32)(unsafe.Add(a, uint32(x+8)))
	*(*uint8)(unsafe.Add(a, uint32(ju)+2316)) = uint8(T)
	jv = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*uint8)(unsafe.Add(a, uint32(jv)+2316)) = uint8(T)
	jw = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*uint8)(unsafe.Add(a, uint32(jw)+2316)) = uint8(T)
	jx = *(*int32)(unsafe.Add(a, uint32(x+20)))
	*(*uint8)(unsafe.Add(a, uint32(jx)+2316)) = uint8(T)
	jy = *(*int32)(unsafe.Add(a, uint32(x+24)))
	*(*uint8)(unsafe.Add(a, uint32(jy)+2316)) = uint8(T)
	jz = *(*int32)(unsafe.Add(a, uint32(x+28)))
	*(*uint8)(unsafe.Add(a, uint32(jz)+2316)) = uint8(T)
	eO = x + 32
	if eO != bY+eH {
		x = eO
		goto cK
	}
ab:
	jA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aU)+4020)), base.Ui32(int32(1))))
	jB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+3196))))
	if jB == 99 {
		goto cD
	}
	goto c
aa:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	b0 = bY
	eJ = 0 - (int32(uint32(bZ)>>2)+1)&7
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b0)))
	eK = 1
	*(*uint8)(unsafe.Add(a, uint32(jr)+2316)) = uint8(eK)
	eL = b0 + 4
	eM = eJ + eK
	if eM != 0 {
		b0 = eL
		eJ = eM
		goto cL
	}
	eN = eL
	goto cJ
at:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	m.StepsLeft = b - 1
	Fn5282(m, c+8, l0, g, 8637760)
	a = m.M
	b = m.StepsLeft
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eQ == 0 {
		goto cM
	}
	if aV == 0 {
		aW = eQ
		goto ac
	}
	if aV != 0 {
		goto cN
	}
cO:
	jN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = jN
ac:
	jO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+88))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+796))
	if jQ == 0 {
		aJ = aW
		goto r
	}
	b3 = c + 24
	eR = 0
	jR = m.G0
	L = jR - 16
	m.G0 = L
	jS = *(*int32)(unsafe.Add(a, uint32(b3)))
	eS = *(*int32)(unsafe.Add(a, uint32(jS)+88))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+248))
	*(*int32)(unsafe.Add(a, uint32(eS)+248)) = eR
	if eT == eR {
		goto ad
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b3)))
	jT = *(*int32)(unsafe.Add(a, uint32(aF)+1100))
	if 1 < jT {
		goto ad
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aF)+160))
	*(*int32)(unsafe.Add(a, uint32(aF)+160)) = b4 + 1
	aa = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+1304)))
	if jU != 0 {
		b6 = b4
		goto ae
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aa)+1100))
	if jV == 4 {
		b6 = b4
		goto ae
	}
	eU = 1
	*(*uint8)(unsafe.Add(a, uint32(b5)+1304)) = uint8(eU)
	eV = 12
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aa + eV
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = eT
	jW = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = L + 4
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	m.StepsLeft = b - 1
	Fn5501(m, jX, aa, L+eV)
	a = m.M
	b = m.StepsLeft
	jY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(jY))) = jZ
	j0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b5)+1304)) = uint8(j0)
	j1 = *(*int32)(unsafe.Add(a, uint32(aF)+160))
	b6 = j1 - eU
ae:
	*(*int32)(unsafe.Add(a, uint32(aF)+160)) = b6
ad:
	m.G0 = L + 16
	aJ = aW
	goto r
cM:
	aW = 0
	goto ac
cN:
	jK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jL = *(*int32)(unsafe.Add(a, uint32(l1)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL+16)))
	base.MemoryCopy(m, jK, jM, aV)
	goto cO
au:
	eW = 8
	m.StepsLeft = b - 1
	eX = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	if eX != 0 {
		aq = eW
		t = eX
		goto l
	}
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2+172)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+112))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+968))
	if j5 == 0 {
		goto cP
	}
cQ:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = 0
	goto m
cP:
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3511(m, j6+832)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eY = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	if eY != 0 {
		aq = eW
		t = eY
		goto l
	}
	goto cQ
av:
	aq = 8
	t = aX
	goto l
aw:
	aq = 12
	t = aX
	goto l
ax:
	aq = 16
	t = aX
	goto l
ay:
	eZ = 20
	goto az
o:
	kR = *(*int32)(unsafe.Add(a, uint32(l1)))
	fr = *(*int32)(unsafe.Add(a, uint32(kR+16)))
	co = g & 7
	if co != 0 {
		goto cR
	}
	fw = at
	fx = fr
	fy = g
cS:
	if uint32(g-1) < 7 {
		ab = f
		goto m
	}
	z = fw
	A = fx
	fz = fy
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(kT)
	fA = 1
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(A+fA))))
	*(*uint8)(unsafe.Add(a, uint32(z+fA))) = uint8(kU)
	fB = 2
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(A+fB))))
	*(*uint8)(unsafe.Add(a, uint32(z+fB))) = uint8(kV)
	fC = 3
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(A+fC))))
	*(*uint8)(unsafe.Add(a, uint32(z+fC))) = uint8(kW)
	fD = 4
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(A+fD))))
	*(*uint8)(unsafe.Add(a, uint32(z+fD))) = uint8(kX)
	fE = 5
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(A+fE))))
	*(*uint8)(unsafe.Add(a, uint32(z+fE))) = uint8(kY)
	fF = 6
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(A+fF))))
	*(*uint8)(unsafe.Add(a, uint32(z+fF))) = uint8(kZ)
	fG = 7
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(A+fG))))
	*(*uint8)(unsafe.Add(a, uint32(z+fG))) = uint8(k0)
	cs = 8
	fH = fz - cs
	if fH != 0 {
		z = z + cs
		A = A + cs
		fz = fH
		goto cT
	}
	ab = f
	goto m
B:
	if r == 0 {
		ab = f
		goto m
	}
	at = cn
	goto o
cU:
	cj = f + 40
	*(*int64)(unsafe.Add(a, uint32(cj))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(f+24))) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -532575944704
	aH = 2
	cI = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(f+32))) = cI
	if uint64(cI) < 18446743571198377984 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cI)&-1048576)))
	if q == 0 {
		goto j
	}
	fm = *(*int32)(unsafe.Add(a, uint32(q)+188))
	if fm != f {
		goto C
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)+192))
	if uint32(aH) < uint32(as) {
		goto cV
	}
	kL = *(*int32)(unsafe.Add(a, uint32(q)+196))
	fo = kL + as
	if uint32(fo) < uint32(aH) {
		goto C
	}
	ck = 3
	cl = fo
cW:
	if uint32(aH) < uint32(as) {
		goto cX
	}
	cm = as
cY:
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = cm
	if uint32(ck) < uint32(cl) {
		goto cZ
	}
	fp = ck
c0:
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = fp - cm
c1:
	fq = f + 48
	*(*int64)(unsafe.Add(a, uint32(e0))) = base.I64_extend_i32_u(fq)
	lq = *(*int64)(unsafe.Add(a, uint32(cj)))
	*(*int64)(unsafe.Add(a, uint32(cj))) = lq&4294967288 | -541165879296
	cn = fq
	goto B
aA:
	e0 = f + 16
	if t == 0 {
		goto cU
	}
	b7 = f + 40
	*(*int64)(unsafe.Add(a, uint32(b7))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(f+24))) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -532575944704
	aG = 2
	cH = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(f+32))) = cH
	if uint64(cH) < 18446743571198377984 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cH)&-1048576)))
	if p == 0 {
		goto k
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(p)+188))
	if e1 != f {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+192))
	if uint32(aG) < uint32(ar) {
		goto c2
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(p)+196))
	e3 = j8 + ar
	if uint32(e3) < uint32(aG) {
		goto D
	}
	b8 = 3
	b9 = e3
c3:
	if uint32(aG) < uint32(ar) {
		goto c4
	}
	ca = ar
c5:
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = ca
	if uint32(b8) < uint32(b9) {
		goto c6
	}
	e4 = b8
c7:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = e4 - ca
c8:
	*(*int64)(unsafe.Add(a, uint32(e0))) = base.I64_extend_i32_u(t)
	lp = *(*int64)(unsafe.Add(a, uint32(b7)))
	*(*int64)(unsafe.Add(a, uint32(b7))) = lp&4294967288 | -541165879295
	if r == 0 {
		cn = t
		goto B
	}
	e5 = f & -1048576
	ke = *(*int32)(unsafe.Add(a, uint32(e5)))
	if ke != 0 {
		cn = t
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(e5)+32))
	kf = 48
	kg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)+48))))
	kh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(N)+48)), base.Ui32(g)))
	ki = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)+48))))
	e6 = *(*int32)(unsafe.Add(a, uint32(N)+60))
	if uint32(ki) < uint32(e6) {
		at = t
		goto o
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(N)))
	kj = *(*int32)(unsafe.Add(a, uint32(e7)+968))
	if kj != 0 {
		at = t
		goto o
	}
	e8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)+48))))
	e9 = *(*int32)(unsafe.Add(a, uint32(N)+68))
	if e9 == -1 {
		goto c9
	}
	cb = e9
da:
	if uint32(e8) < uint32(cb) {
		at = t
		goto o
	}
	O = e7 + 832
	kk = 5
	kl = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(kl+172)))
	km = *(*int32)(unsafe.Add(a, uint32(cc)+112))
	kn = *(*int32)(unsafe.Add(a, uint32(km)+968))
	if kn != 0 {
		goto E
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	fa = 0
	*(*uint16)(unsafe.Add(a, uint32(O)+2349)) = uint16(fa)
	fb = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+2348)) = uint8(fb)
	*(*uint8)(unsafe.Add(a, uint32(O)+2351)) = uint8(fa)
	*(*int64)(unsafe.Add(a, uint32(O)+2340)) = base.I64_extend_i32_u(e8) | base.I64_extend_i32_u(cb)<<32
	if ko == fb {
		goto db
	}
	kF = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+2316)) = uint8(kF)
	kG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+3196))))
	if kG != 99 {
		goto E
	}
dc:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(O)+3196)), uint32(kk))
	kH = *(*int32)(unsafe.Add(a, uint32(O)))
	ch = *(*int32)(unsafe.Add(a, uint32(kH)+68))
	kI = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ch)+1260)), base.Ui32(int32(2))))
	kJ = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ch)+1276)), uint32(kJ))
	m.StepsLeft = b - 1
	Fn7353(m, ch)
	a = m.M
	b = m.StepsLeft
E:
	at = t
	goto o
dd:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto c8
D:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if j9 != 1 {
		goto k
	}
	ka = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if ka != 0 {
		goto k
	}
	if e1 != 0 {
		goto de
	}
df:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = aG
	*(*int32)(unsafe.Add(a, uint32(p)+188)) = f
	kc = *(*int32)(unsafe.Add(a, uint32(p)+172))
	kd = *(*int32)(unsafe.Add(a, uint32(p)+184))
	if uint32(kc) < uint32(kd) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3388(m, p, 21)
	a = m.M
	b = m.StepsLeft
	goto k
c2:
	e2 = 3
	if uint32(e2) < uint32(ar) {
		goto D
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(p)+196))
	b8 = e2
	b9 = j7 + ar
	goto c3
c4:
	ca = aG
	goto c5
c6:
	e4 = b9
	goto c7
de:
	m.StepsLeft = b - 1
	kb = Fn1126(m, p+160, p+188)
	a = m.M
	b = m.StepsLeft
	if kb == 0 {
		goto dd
	}
	goto df
c9:
	cb = e6
	goto da
db:
	kp = *(*int32)(unsafe.Add(a, uint32(O)))
	cd = *(*int32)(unsafe.Add(a, uint32(kp)+68))
	if cd != cc {
		goto af
	}
	kq = *(*int32)(unsafe.Add(a, uint32(cc)+112))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+968))
	if kr&-2 == 2 {
		goto af
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	fc = 1
	*(*uint8)(unsafe.Add(a, uint32(ks)+3668)) = uint8(fc)
	aY = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	kt = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aY)+4020)), base.Ui32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(aY)+944))
	if fd == 0 {
		goto ag
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aY)+940))
	fe = fd << 2
	cf = fe - 4
	ff = 28
	if cf&ff != ff {
		goto dg
	}
	fk = ce
dh:
	if uint32(cf) < 28 {
		goto ag
	}
	y = fk
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kv = *(*int32)(unsafe.Add(a, uint32(y)))
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(kv)+2316)) = uint8(U)
	kw = *(*int32)(unsafe.Add(a, uint32(y+4)))
	*(*uint8)(unsafe.Add(a, uint32(kw)+2316)) = uint8(U)
	kx = *(*int32)(unsafe.Add(a, uint32(y+8)))
	*(*uint8)(unsafe.Add(a, uint32(kx)+2316)) = uint8(U)
	ky = *(*int32)(unsafe.Add(a, uint32(y+12)))
	*(*uint8)(unsafe.Add(a, uint32(ky)+2316)) = uint8(U)
	kz = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*uint8)(unsafe.Add(a, uint32(kz)+2316)) = uint8(U)
	kA = *(*int32)(unsafe.Add(a, uint32(y+20)))
	*(*uint8)(unsafe.Add(a, uint32(kA)+2316)) = uint8(U)
	kB = *(*int32)(unsafe.Add(a, uint32(y+24)))
	*(*uint8)(unsafe.Add(a, uint32(kB)+2316)) = uint8(U)
	kC = *(*int32)(unsafe.Add(a, uint32(y+28)))
	*(*uint8)(unsafe.Add(a, uint32(kC)+2316)) = uint8(U)
	fl = y + 32
	if fl != ce+fe {
		y = fl
		goto di
	}
ag:
	kD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aY)+4020)), base.Ui32(int32(1))))
	kE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+3196))))
	if kE == 99 {
		goto dc
	}
	goto E
af:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	cg = ce
	fg = 0 - (int32(uint32(cf)>>2)+1)&7
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cg)))
	fh = 1
	*(*uint8)(unsafe.Add(a, uint32(ku)+2316)) = uint8(fh)
	fi = cg + 4
	fj = fg + fh
	if fj != 0 {
		cg = fi
		fg = fj
		goto dj
	}
	fk = fi
	goto dh
dk:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto c1
C:
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if kM != 1 {
		goto j
	}
	kN = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if kN != 0 {
		goto j
	}
	if fm != 0 {
		goto dl
	}
dm:
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = aH
	*(*int32)(unsafe.Add(a, uint32(q)+188)) = f
	kP = *(*int32)(unsafe.Add(a, uint32(q)+172))
	kQ = *(*int32)(unsafe.Add(a, uint32(q)+184))
	if uint32(kP) < uint32(kQ) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3388(m, q, 21)
	a = m.M
	b = m.StepsLeft
	goto j
cV:
	fn = 3
	if uint32(fn) < uint32(as) {
		goto C
	}
	kK = *(*int32)(unsafe.Add(a, uint32(q)+196))
	ck = fn
	cl = kK + as
	goto cW
cX:
	cm = aH
	goto cY
cZ:
	fp = cl
	goto c0
dl:
	m.StepsLeft = b - 1
	kO = Fn1126(m, q+160, q+188)
	a = m.M
	b = m.StepsLeft
	if kO == 0 {
		goto dk
	}
	goto dm
cR:
	cp = at
	cq = fr
	fs = co
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(kS)
	cr = 1
	ft = cp + cr
	fu = cq + cr
	fv = fs - cr
	if fv != 0 {
		cp = ft
		cq = fu
		fs = fv
		goto dn
	}
	fw = ft
	fx = fu
	fy = g - co
	goto cS
aB:
	h = 0
	goto a
}
func Fn7820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aw, bf, b, Q, R, S, q, bg, k, T, ax, ay, e, az, f, v int32
	var U, bh, w, l, h, bi, bj, bk, bl, bm, bn, bo, bp, bq, aA, aB int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, i, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, aC, bK, aD, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, n, V, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, x int32
	var W, X, aE, Y, b7, A, Z, b8, o, y, b9, ca, cb, aF, cc, aG int32
	var aH, aI, cd, ce, aJ, aK, aL, aM, aN, aO, aa, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, z, ab, cw, cx int32
	var cy, p, t, g, E, cz, cA, ac, cB, B, cC, aP, C, ad, F, aQ int32
	var aR, cD, cE, G, aS, aT, cF, cG, cH, cI, cJ, cK, cL, aU, ae, af int32
	var D, H, I, J, K, L, aV, ag, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var aW, cU, cV, cW, cX, cY, ah, cZ, c0, c1, aX, c2, aY, aZ, c3, c4 int32
	var c5, c6, ai, a0, c7, a1, N, c8, c9, j, da, db int32
	var O, r, dc, d, P, aj, dd, s, u, de, ak, df, al, a2, dg int64
	var a3, dh, am, a4, di, an, a5, dj, ao, a6, a7, dk, ap, a8, a9, dl float64
	var aq, ba, dm, ar, bb, dn, as, bc, do, at, bd, dp, au, be, dq, av float64
	aw = 0
	bf = m.G0
	b = bf - 288
	m.G0 = b
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(Q == aw)|base.B2i32(l3&8192 == aw) != 0 {
		R = l3
		goto i
	}
	if uint32(Q-5) < 11 {
		goto l
	}
	switch Q - 1 {
	case 0, 2:
		goto l
	case 1, 3:
		R = l3
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
i:
	O = -1
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = O
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l6))) = r
	*(*int64)(unsafe.Add(a, uint32(l6)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(l6)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(l6)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(l6)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(l6)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(l6)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(l6)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(l6)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(l6)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(l6)+88)) = r
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l6)+104)) = S
	*(*int64)(unsafe.Add(a, uint32(l6)+96)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = R
	q = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = -523986010112
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 240
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bg
	k = b + 248
	T = b + 232
	ax = b + 256
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(T))) = ax
	ay = 1
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	if e&ay == S {
		goto t
	}
u:
	v = b + 280
	U = b + 268
	bh = *(*int32)(unsafe.Add(a, uint32(b)+236))
	w = bh
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch w {
	case 0:
		goto v
	case 1:
		l = 488
		h = 8536996
		goto d
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		goto C
	case 9:
		goto D
	case 10:
		goto E
	case 11:
		goto F
	case 12:
		goto G
	case 13:
		goto H
	default:
	case 32:
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8600907
	base.Wasm_trap_unreachable()
	for {
	}
l:
	R = l3 | 6
	goto i
t:
	if e&2 != 0 {
		f = ay
		goto a
	}
	if e&4 != 0 {
		f = 2
		goto a
	}
	if e&8 != 0 {
		goto J
	}
	if e&16 != 0 {
		goto K
	}
	if e&32 != 0 {
		goto L
	}
	if e&64 != 0 {
		goto M
	}
	if e&128 != 0 {
		goto N
	}
	if e&256 != 0 {
		goto O
	}
	if e&512 != 0 {
		goto P
	}
	if e&1024 != 0 {
		goto Q
	}
	if e&2048 != 0 {
		goto R
	}
	if e&4096 != 0 {
		goto S
	}
	if e&8192 != 0 {
		goto T
	}
	if e&16384 != 0 {
		goto U
	}
	if e&32768 != 0 {
		goto V
	}
	if e&65536 != 0 {
		goto W
	}
	if e&131072 != 0 {
		goto X
	}
	if e&262144 != 0 {
		goto Y
	}
	if e&524288 != 0 {
		goto Z
	}
	if e&1048576 != 0 {
		goto aa
	}
	if e&2097152 != 0 {
		goto ab
	}
	if e&4194304 != 0 {
		goto ac
	}
	if e&8388608 != 0 {
		goto ad
	}
	if e&16777216 != 0 {
		goto ae
	}
	if e&33554432 != 0 {
		goto af
	}
	if e&67108864 != 0 {
		goto ag
	}
	if e&134217728 != 0 {
		goto ah
	}
	if e&268435456 != 0 {
		goto ai
	}
	if e&536870912 != 0 {
		goto aj
	}
	if e&1073741824 != 0 {
		goto ak
	}
	if e != 0 {
		goto al
	}
	az = 32
am:
	f = az
a:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = f
	goto u
J:
	f = 3
	goto a
K:
	f = 4
	goto a
L:
	f = 5
	goto a
M:
	f = 6
	goto a
N:
	f = 7
	goto a
O:
	f = 8
	goto a
P:
	f = 9
	goto a
Q:
	f = 10
	goto a
R:
	f = 11
	goto a
S:
	f = 12
	goto a
T:
	f = 13
	goto a
U:
	f = 14
	goto a
V:
	f = 15
	goto a
W:
	f = 16
	goto a
X:
	f = 17
	goto a
Y:
	f = 18
	goto a
Z:
	f = 19
	goto a
aa:
	f = 20
	goto a
ab:
	f = 21
	goto a
ac:
	f = 22
	goto a
ad:
	f = 23
	goto a
ae:
	f = 24
	goto a
af:
	f = 25
	goto a
ag:
	f = 26
	goto a
ah:
	f = 27
	goto a
ai:
	f = 28
	goto a
aj:
	f = 29
	goto a
ak:
	f = 30
	goto a
al:
	az = 31
	goto am
b:
	da = *(*int32)(unsafe.Add(a, uint32(b)+240))
	db = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	m.G0 = b + 288
	m.StepsLeft = c
	return j
an:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	j = 0
	goto b
h:
	goto an
c:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	ai = w
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ai == 31 {
		goto ap
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a1 = 1
	N = ai + a1
	if int32(uint32(c7)>>(uint(N)%32))&a1 == 0 {
		ai = N
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = N
	w = N
	goto m
n:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	*(*int32)(unsafe.Add(a, uint32(l6)+32)) = aZ
	c5 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = c5 | 256
	goto c
I:
	aX = 1
	if l5 == 0 {
		j = aX
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if c2 != 0 {
		j = aX
		goto b
	}
	aY = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 729, aY, 1)
	a = m.M
	c = m.StepsLeft
	j = aY
	goto b
d:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[3])))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+l)))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = q
	dc = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 272
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dc | -498216206336
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 260
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l2)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	aA = *(*int32)(unsafe.Add(a, uint32(bq)+20))
	if aA != 0 {
		goto aq
	}
ar:
	m.StepsLeft = c - 1
	br = Fn6978(m, l0, l2, v, U, k)
	a = m.M
	c = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(b)+272))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	if br != 0 {
		goto o
	}
e:
	j = 0
	goto b
G:
	l = 1800
	h = 8509552
	goto d
E:
	l = 1380
	h = 8423672
	goto d
D:
	l = 1224
	h = 8522538
	goto d
y:
	l = 1100
	h = 8522480
	goto d
z:
	l = 1112
	h = 8522593
	goto d
F:
	l = 1616
	h = 8522771
	goto d
A:
	l = 1160
	h = 8502130
	goto d
x:
	l = 788
	h = 8452592
	goto d
v:
	l = 284
	h = 8399302
	goto d
C:
	l = 1192
	h = 8519562
	goto d
B:
	l = 1188
	h = 8488334
	goto d
H:
	l = 2080
	h = 8464644
	goto d
w:
	l = 492
	h = 8464920
	goto d
o:
	d = *(*int64)(unsafe.Add(a, uint32(b)+248))
	P = d & -4294967296
	if P != -523986010112 {
		goto as
	}
	if l5 != 0 {
		goto c
	}
	ah = int32(1) << (uint(w) % 32)
	if ah&l4 != 0 {
		goto at
	}
	if ah&2680 == 0 {
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = int32(int64(cZ) | int64(ah))
	goto c
au:
	m.StepsLeft = c - 1
	bw = m.T0[aB].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, v, U, k)
	a = m.M
	c = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(b)+260))
	by = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(b)+272))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	if bw == 0 {
		goto e
	}
	goto o
aq:
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if aB != 0 {
		goto au
	}
	goto ar
av:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	goto e
as:
	switch w - 1 {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	case 5:
		goto aB
	case 6:
		goto aC
	case 7:
		goto aD
	case 8:
		goto aE
	case 9:
		goto aF
	case 10:
		goto aG
	case 11:
		goto aH
	case 12:
		goto aI
	default:
	}
	if uint64(d) <= 18446743536838639615 {
		goto aJ
	}
	m.StepsLeft = c - 1
	cf = Fn1672(m, l0, k, b+272)
	a = m.M
	c = m.StepsLeft
	if cf == 0 {
		goto e
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+272))
	ap = dk
aK:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(ap)&9223372036854775807) {
		goto aL
	}
	a8 = base.F64_trunc(ap)
	if base.F64_le(a8, float64(0)) != 0 {
		goto aM
	}
	*(*float64)(unsafe.Add(a, uint32(l6)+40)) = a8
	cg = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = cg | 1
	goto c
aH:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 276
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 25536236
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cT
	m.StepsLeft = c - 1
	cU = Fn8288(m, l0, k, b+284)
	a = m.M
	c = m.StepsLeft
	if cU == aW {
		goto av
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(l6)+104)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = cW | 4096
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 25536236
	cX = *(*int32)(unsafe.Add(a, uint32(b)+276))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	ct = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b + 272
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ct
	if P == -498216206336 {
		goto aN
	}
	al = d
aO:
	if al&-4294967296 == -489626271744 {
		goto aP
	}
	cv = m.G0
	z = cv - 16
	m.G0 = z
	m.StepsLeft = c - 1
	ab = Fn6416(m, l0, 0, v, 25355324)
	a = m.M
	c = m.StepsLeft
	if ab != 0 {
		goto aQ
	}
aR:
	m.G0 = z + 16
aS:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+272))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	j = 0
	goto b
aE:
	if uint64(d) <= 18446743536838639615 {
		goto aT
	}
	m.StepsLeft = c - 1
	cr = Fn1672(m, l0, k, b+272)
	a = m.M
	c = m.StepsLeft
	if cr == 0 {
		goto e
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+272))
	av = dq
aU:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(av)&9223372036854775807) {
		goto aV
	}
	*(*float64)(unsafe.Add(a, uint32(l6)+88)) = base.F64_add(base.F64_trunc(av), float64(0))
	cs = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = cs | 512
	goto c
az:
	if uint64(d) <= 18446743536838639615 {
		goto aW
	}
	m.StepsLeft = c - 1
	cp = Fn1672(m, l0, k, b+272)
	a = m.M
	c = m.StepsLeft
	if cp == 0 {
		goto e
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+272))
	au = dp
aX:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(au)&9223372036854775807) {
		goto aY
	}
	*(*float64)(unsafe.Add(a, uint32(l6)+80)) = base.F64_add(base.F64_trunc(au), float64(0))
	cq = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = cq | 16
	goto c
aA:
	if uint64(d) <= 18446743536838639615 {
		goto aZ
	}
	m.StepsLeft = c - 1
	cn = Fn1672(m, l0, k, b+272)
	a = m.M
	c = m.StepsLeft
	if cn == 0 {
		goto e
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+272))
	at = do
a0:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(at)&9223372036854775807) {
		goto a1
	}
	*(*float64)(unsafe.Add(a, uint32(l6)+72)) = base.F64_add(base.F64_trunc(at), float64(0))
	co = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = co | 32
	goto c
aG:
	if uint64(d) <= 18446743536838639615 {
		goto a2
	}
	m.StepsLeft = c - 1
	cl = Fn1672(m, l0, k, b+272)
	a = m.M
	c = m.StepsLeft
	if cl == 0 {
		goto e
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+272))
	as = dn
a3:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(as)&9223372036854775807) {
		goto a4
	}
	*(*float64)(unsafe.Add(a, uint32(l6)+64)) = base.F64_add(base.F64_trunc(as), float64(0))
	cm = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = cm | 2048
	goto c
aB:
	if uint64(d) <= 18446743536838639615 {
		goto a5
	}
	m.StepsLeft = c - 1
	cj = Fn1672(m, l0, k, b+272)
	a = m.M
	c = m.StepsLeft
	if cj == 0 {
		goto e
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+272))
	ar = dm
a6:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(ar)&9223372036854775807) {
		goto a7
	}
	*(*float64)(unsafe.Add(a, uint32(l6)+56)) = base.F64_add(base.F64_trunc(ar), float64(0))
	ck = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = ck | 64
	goto c
ay:
	if uint64(d) <= 18446743536838639615 {
		goto a8
	}
	m.StepsLeft = c - 1
	ch = Fn1672(m, l0, k, b+272)
	a = m.M
	c = m.StepsLeft
	if ch == 0 {
		goto e
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+272))
	aq = dl
a9:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(aq)&9223372036854775807) {
		goto ba
	}
	*(*float64)(unsafe.Add(a, uint32(l6)+48)) = base.F64_add(base.F64_trunc(aq), float64(0))
	ci = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = ci | 8
	goto c
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b + 272
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b4
	if P == -498216206336 {
		goto bb
	}
	ak = d
bc:
	if ak&-4294967296 != -489626271744 {
		goto bd
	}
	X = base.I32_wrap_i64(ak)
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if aE&16 == 0 {
		goto be
	}
	A = X
	Z = aE
bf:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if Z&64 != 0 {
		goto bg
	}
	o = b8
bh:
	y = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if Z&1024 != 0 {
		goto bi
	}
	if uint32(y<<1-10) < 4294967292 {
		goto f
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if cd != 77 {
		goto f
	}
	if y == 4 {
		goto bj
	}
bk:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if 9 < uint32((aJ-48)&65535) {
		goto f
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if 9 < uint32((aK-48)&65535) {
		goto f
	}
	aL = base.B2i32(y == 4)
	aM = 15
	aN = aJ&aM*10 + aK&aM
	if aL|aN == 0 {
		goto f
	}
	aZ = aN<<1 | aL
	goto n
aC:
	if uint64(d) <= 18446743536838639615 {
		goto bl
	}
	m.StepsLeft = c - 1
	b2 = Fn1672(m, l0, k, b+272)
	a = m.M
	c = m.StepsLeft
	if b2 == 0 {
		goto e
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+272))
	ao = dj
bm:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(ao)&9223372036854775807) {
		goto bn
	}
	a6 = base.F64_trunc(ao)
	if base.F64_le(a6, float64(0)) != 0 {
		goto bo
	}
	*(*float64)(unsafe.Add(a, uint32(l6)+24)) = a6
	b3 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = b3 | 128
	goto c
aI:
	if uint64(d) <= 18446743536838639615 {
		goto bp
	}
	m.StepsLeft = c - 1
	b0 = Fn1672(m, l0, k, b+272)
	a = m.M
	c = m.StepsLeft
	if b0 == 0 {
		goto e
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+272))
	an = di
bq:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(an)&9223372036854775807) {
		goto br
	}
	*(*float64)(unsafe.Add(a, uint32(l6)+16)) = base.F64_add(base.F64_trunc(an), float64(0))
	b1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = b1 | 8192
	goto c
ax:
	if uint64(d) <= 18446743536838639615 {
		goto bs
	}
	m.StepsLeft = c - 1
	bY = Fn1672(m, l0, k, b+272)
	a = m.M
	c = m.StepsLeft
	if bY == 0 {
		goto e
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+272))
	am = dh
bt:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(am)&9223372036854775807) {
		goto bu
	}
	*(*float64)(unsafe.Add(a, uint32(l6)+8)) = base.F64_add(base.F64_trunc(am), float64(0))
	bZ = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bZ | 4
	goto c
aw:
	if P == -489626271744 {
		goto bv
	}
	bB = m.G0
	i = bB - 16
	m.G0 = i
	aj = *(*int64)(unsafe.Add(a, uint32(k)))
	if aj&-4294967296 == -498216206336 {
		goto bw
	}
	s = aj
bx:
	u = s & -4294967296
	if u != -541165879296 {
		goto by
	}
	m.StepsLeft = c - 1
	bG = Fn1778(m, l0, base.I32_wrap_i64(s), 0)
	a = m.M
	c = m.StepsLeft
	n = bG
g:
	m.G0 = i + 16
	V = n
bz:
	if V == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = V
	bX = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bX | 2
	goto c
bv:
	V = base.I32_wrap_i64(d)
	goto bz
bA:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[3])))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+1300))
	n = bW
	goto g
bB:
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	n = 0
	goto g
bw:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(i))) = l0 + 52
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bC
	m.StepsLeft = c - 1
	bD = Fn6869(m, l0, 3, i+8)
	a = m.M
	c = m.StepsLeft
	if bD == 0 {
		goto bB
	}
	dd = *(*int64)(unsafe.Add(a, uint32(i)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	s = dd
	goto bx
bC:
	if uint64(s) <= 18446743528248705023 {
		goto bD
	}
	if u <= -493921239041 {
		goto bE
	}
	if u != -493921239040 {
		goto bF
	}
	*(*uint32)(unsafe.Add(a, uint32(i)+8)) = uint32(s)
	*(*int32)(unsafe.Add(a, uint32(i))) = l0 + 32
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bL
	m.StepsLeft = c - 1
	bM = Fn5390(m, l0, i+8, 10)
	a = m.M
	c = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	n = bM
	goto g
by:
	if u != -489626271744 {
		goto bC
	}
	n = base.I32_wrap_i64(s)
	goto g
bD:
	m.StepsLeft = c - 1
	bH = Fn1790(m, l0, base.F64_reinterpret_i64(s), 10)
	a = m.M
	c = m.StepsLeft
	n = bH
	goto g
p:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[3])))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+2112))
	n = bR
	goto g
bE:
	if u == -532575944704 {
		goto bA
	}
	if u != -515396075520 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[3])))
	if base.I32_wrap_i64(s) != 0 {
		goto bG
	}
	aC = 544
bH:
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+aC)))
	n = bK
	goto g
bG:
	aC = 1876
	goto bH
bF:
	if u != -485331304448 {
		goto p
	}
	aD = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, aD)
	a = m.M
	c = m.StepsLeft
	n = aD
	goto g
bs:
	if uint64(d) < 18446743528248705024 {
		goto bI
	}
	a3 = base.F64_convert_i32_s(base.I32_wrap_i64(d))
bJ:
	am = a3
	goto bt
bI:
	a3 = base.F64_reinterpret_i64(d)
	goto bJ
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+16, 1)
	a = m.M
	c = m.StepsLeft
	j = 0
	goto b
bp:
	if uint64(d) < 18446743528248705024 {
		goto bK
	}
	a4 = base.F64_convert_i32_s(base.I32_wrap_i64(d))
bL:
	an = a4
	goto bq
bK:
	a4 = base.F64_reinterpret_i64(d)
	goto bL
br:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+32, 1)
	a = m.M
	c = m.StepsLeft
	j = 0
	goto b
bl:
	if uint64(d) < 18446743528248705024 {
		goto bM
	}
	a5 = base.F64_convert_i32_s(base.I32_wrap_i64(d))
bN:
	ao = a5
	goto bm
bM:
	a5 = base.F64_reinterpret_i64(d)
	goto bN
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+48, 1)
	a = m.M
	c = m.StepsLeft
	j = 0
	goto b
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	m.StepsLeft = c - 1
	Fn11038(m, l0, 724, b - -64, 1)
	a = m.M
	c = m.StepsLeft
	j = 0
	goto b
bb:
	m.StepsLeft = c - 1
	b5 = Fn6869(m, l0, 3, v)
	a = m.M
	c = m.StepsLeft
	if b5 == 0 {
		goto h
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+280))
	ak = de
	goto bc
bd:
	b6 = m.G0
	x = b6 - 16
	m.G0 = x
	m.StepsLeft = c - 1
	W = Fn6416(m, l0, 0, v, 25355324)
	a = m.M
	c = m.StepsLeft
	if W != 0 {
		goto bO
	}
bP:
	m.G0 = x + 16
	goto h
bO:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(x))) = W
	m.StepsLeft = c - 1
	Fn1071(m, l0, 53, x)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
	goto bP
be:
	m.StepsLeft = c - 1
	Y = Fn5955(m, X, l0)
	a = m.M
	c = m.StepsLeft
	if Y == 0 {
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	A = Y
	Z = b7
	goto bf
bg:
	o = A + 8
	goto bh
f:
	aO = 0
	m.StepsLeft = c - 1
	aa = Fn5450(m, l0, A, aO)
	a = m.M
	c = m.StepsLeft
	if aa == aO {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	m.StepsLeft = c - 1
	Fn11038(m, l0, 747, b+80, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, aa)
	a = m.M
	c = m.StepsLeft
	goto h
bi:
	if uint32(y-5) < 4294967294 {
		goto f
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if b9 != 77 {
		goto f
	}
	if y == 4 {
		goto bQ
	}
bR:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	aF = cb - 48
	if 9 < uint32(aF&255) {
		goto f
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	aG = cc - 48
	if 9 < uint32(aG&255) {
		goto f
	}
	aH = base.B2i32(y == 4)
	aI = aG + aF*10
	if aH|aI&255 == 0 {
		goto f
	}
	aZ = (aI<<1 | aH) & 255
	goto n
bQ:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	if ca != 76 {
		goto f
	}
	goto bR
bj:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	if ce != 76 {
		goto f
	}
	goto bk
aJ:
	if uint64(d) < 18446743528248705024 {
		goto bS
	}
	a7 = base.F64_convert_i32_s(base.I32_wrap_i64(d))
bT:
	ap = a7
	goto aK
bS:
	a7 = base.F64_reinterpret_i64(d)
	goto bT
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+96, 1)
	a = m.M
	c = m.StepsLeft
	j = 0
	goto b
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	m.StepsLeft = c - 1
	Fn11038(m, l0, 724, b+112, 1)
	a = m.M
	c = m.StepsLeft
	j = 0
	goto b
a8:
	if uint64(d) < 18446743528248705024 {
		goto bU
	}
	a9 = base.F64_convert_i32_s(base.I32_wrap_i64(d))
bV:
	aq = a9
	goto a9
bU:
	a9 = base.F64_reinterpret_i64(d)
	goto bV
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+128, 1)
	a = m.M
	c = m.StepsLeft
	j = 0
	goto b
a5:
	if uint64(d) < 18446743528248705024 {
		goto bW
	}
	ba = base.F64_convert_i32_s(base.I32_wrap_i64(d))
bX:
	ar = ba
	goto a6
bW:
	ba = base.F64_reinterpret_i64(d)
	goto bX
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+144, 1)
	a = m.M
	c = m.StepsLeft
	j = 0
	goto b
a2:
	if uint64(d) < 18446743528248705024 {
		goto bY
	}
	bb = base.F64_convert_i32_s(base.I32_wrap_i64(d))
bZ:
	as = bb
	goto a3
bY:
	bb = base.F64_reinterpret_i64(d)
	goto bZ
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+160, 1)
	a = m.M
	c = m.StepsLeft
	j = 0
	goto b
aZ:
	if uint64(d) < 18446743528248705024 {
		goto b0
	}
	bc = base.F64_convert_i32_s(base.I32_wrap_i64(d))
b1:
	at = bc
	goto a0
b0:
	bc = base.F64_reinterpret_i64(d)
	goto b1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+176, 1)
	a = m.M
	c = m.StepsLeft
	j = 0
	goto b
aW:
	if uint64(d) < 18446743528248705024 {
		goto b2
	}
	bd = base.F64_convert_i32_s(base.I32_wrap_i64(d))
b3:
	au = bd
	goto aX
b2:
	bd = base.F64_reinterpret_i64(d)
	goto b3
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = h
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+192, 1)
	a = m.M
	c = m.StepsLeft
	j = 0
	goto b
aT:
	if uint64(d) < 18446743528248705024 {
		goto b4
	}
	be = base.F64_convert_i32_s(base.I32_wrap_i64(d))
b5:
	av = be
	goto aU
b4:
	be = base.F64_reinterpret_i64(d)
	goto b5
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+208, 1)
	a = m.M
	c = m.StepsLeft
	j = 0
	goto b
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l0 + 24
	*(*uint32)(unsafe.Add(a, uint32(b)+268)) = uint32(al)
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 260
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cy
	p = 0
	t = m.G0
	g = t + -64
	m.G0 = g
	E = *(*int32)(unsafe.Add(a, uint32(U)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cz&16 != 0 {
		goto b6
	}
	m.StepsLeft = c - 1
	ac = Fn5955(m, E, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ac
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t + -52
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cB
	if ac != 0 {
		B = ac
		goto q
	}
	ag = 0
r:
	cM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	m.G0 = g - -64
	cO = *(*int32)(unsafe.Add(a, uint32(b)+260))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	if ag == 0 {
		goto e
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l6)+96)) = dg
	cS = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = cS | 1024
	goto c
aN:
	m.StepsLeft = c - 1
	cu = Fn6869(m, l0, 3, v)
	a = m.M
	c = m.StepsLeft
	if cu == 0 {
		goto aS
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+280))
	al = df
	goto aO
aQ:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(z))) = ab
	m.StepsLeft = c - 1
	Fn1071(m, l0, 53, z)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, ab)
	a = m.M
	c = m.StepsLeft
	goto aR
q:
	cC = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if aP&64 != 0 {
		goto b7
	}
	C = cC
b8:
	ad = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a2 = base.I64_extend_i32_u(ad)
	if aP&1024 != 0 {
		goto b9
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = G
	if C != 0 {
		goto ca
	}
	aS = 2
cb:
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(aS)<<32 | a2
	if ad == 0 {
		aU = G
		goto s
	}
	m.StepsLeft = c - 1
	Fn8265(m, t+-28, t+-40)
	a = m.M
	c = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if aT != 0 {
		ae = aT
		af = G
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if cF != cG {
		D = 783
		H = 0
		I = G
		J = p
		K = p
		L = p
		goto k
	}
cc:
	cH = *(*int32)(unsafe.Add(a, uint32(g)+52))
	cI = *(*int32)(unsafe.Add(a, uint32(g)+48))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cL = *(*int32)(unsafe.Add(a, uint32(g)+36))
	D = 0
	H = cI
	I = cH
	J = cJ
	K = cK
	L = cL
k:
	if D != 0 {
		goto cd
	}
	aV = 60
	*(*int64)(unsafe.Add(a, uint32(b+224))) = base.I64_extend_i32_s(L) * (base.I64_extend_i32_s(I) + base.I64_extend_i32_s((K*aV+J)*aV+H)*1000000000)
	ag = 1
	goto r
b6:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0 + 24
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t + -52
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cA
	B = E
	goto q
b7:
	C = B + 8
	goto b8
j:
	D = ae
	H = 0
	I = af
	J = p
	K = p
	L = p
	goto k
s:
	ae = 806
	af = aU
	goto j
b9:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = F
	if C != 0 {
		goto ce
	}
	aQ = 1
cf:
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(aQ)<<32 | a2
	if ad == 0 {
		aU = F
		goto s
	}
	m.StepsLeft = c - 1
	Fn8264(m, t+-28, t+-40)
	a = m.M
	c = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if aR != 0 {
		ae = aR
		af = F
		goto j
	}
	cD = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if cD == cE {
		goto cc
	}
	D = 783
	H = 0
	I = F
	J = p
	K = p
	L = p
	goto k
ce:
	aQ = C
	goto cf
ca:
	aS = C
	goto cb
cd:
	*(*int32)(unsafe.Add(a, uint32(g))) = 8423668
	m.StepsLeft = c - 1
	Fn11038(m, l0, D, g, 1)
	a = m.M
	c = m.StepsLeft
	ag = 0
	goto r
at:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	m.StepsLeft = c - 1
	Fn11038(m, l0, 727, b, 1)
	a = m.M
	c = m.StepsLeft
	j = 0
	goto b
ap:
	a0 = 32
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a0
	w = a0
	goto m
}
func Fn10542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var by, gk, q, gl, gm, cP, cQ, aU, cR, o, aV, bz, cS, cT, gn, gp int32
	var cU, i, cV, cW, cX, cY, cZ, bA, gq, bB, gr, gs, f, e, l, B int32
	var Z, aW, c, aa, g, aX, k, n, r, t, u, v, w, x, ab, aD int32
	var bC, C, bD, c0, gt, c1, c2, gu, bE, aY, c3, c4, bF, c5, c6, gv int32
	var aE, gw, bG, bH, gx, aZ, c7, c8, bI, c9, bJ, da, db, bK, bL, dc int32
	var gy, a0, bM, gz, dd, de, bN, df, bO, gA, gB, dg, dh, di, j, gC int32
	var dj, D, a1, R, dk, a2, gD, gE, gF, dl, bP, dm, gG, gH, dn, do int32
	var dp, gI, gJ, ac, bQ, dq, bR, gK, dr, ds, gL, dt, du, gM, dv, a3 int32
	var dw, dx, bS, bT, dy, dz, dA, dB, gN, gO, gP, gQ, aF, ad, dC, gR int32
	var dD, bU, dE, bV, aG, gS, dF, S, dG, dH, ae, gT, bW, gU, bX, aH int32
	var dI, dJ, bY, d, bZ, dK, dL, dM, y, E, af, a4, b0, F, dN, b1 int32
	var a5, dO, dP, dQ, dR, dS, b2, gV, gW, gX, dT, dU, dV, b3, dW, b4 int32
	var dX, gY, aI, h, dY, dZ, d0, d1, b5, d2, d3, d4, d5, b6, d6, d7 int32
	var d8, d9, ea, b7, ag, eb, a6, gZ, g0, ec, b8, ed, aJ, G, a7, ee int32
	var g1, ef, eg, H, b9, eh, a8, ei, ej, T, ca, cb, cc, a9, ek, g2 int32
	var el, g3, g4, g5, ba, em, en, eo, ep, eq, I, g6, g7, er, g8, cd int32
	var es, et, z, ce, cf, g9, bb, ha, hb, eu, bc, hc, hd, he, s, ah int32
	var ai, ev, cg, ew, aK, ex, U, bd, ey, ez, be, eA, eB, eC, eD, eE int32
	var aL, ch, eF, ci, eG, aj, bf, bg, bh, bi, hf, hg, eH, hh, bj, p int32
	var bk, cj, eI, hi, ck, bl, hj, eJ, hk, hl, eK, hm, hn, ak, eL, ho int32
	var hp, eM, hq, hr, eN, hs, ht, eO, hu, hv, eP, hw, hx, hy, hz, eQ int32
	var cl, eR, hA, hB, eS, hC, aM, al, eT, hD, V, eU, eV, eW, eX, aN int32
	var hE, cm, hF, aO, eY, bm, cn, hG, eZ, e0, e1, co, e2, cp, hH, hI int32
	var e3, e4, e5, hJ, e6, hK, e7, hL, e8, cq, W, e9, fa, hM, cr, fb int32
	var am, fc, fd, cs, fe, hN, ff, fg, hO, ct, cu, hP, fh, bn, bo, fi int32
	var fj, hQ, cv, A, cw, hR, hS, hT, bp, fk, fl, bq, hU, cx, fm, fn int32
	var fo, hV, aP, cy, br, cz, hW, cA, J, fp, hX, aQ, fq, fr, cB, fs int32
	var cC, ft, fu, cD, cE, fv, hY, bs, fw, cF, cG, cH, fx, hZ, h0, fy int32
	var fz, fA, cI, cJ, cK, K, fB, bt, h1, h2, aR, h3, h4, h5, cL, an int32
	var h6, fC, h7, fD, h8, fE, h9, ia, fF, ib, fG, ic, fH, id, ie, fI int32
	var ig, fJ, ih, fK, X, ao, ap, L, aq, ar, as, Y, at, au, av, aw int32
	var ax, ay, az, aA, aB, ii, fL, fM, ij, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, ik, N, O, cM int32
	var bu, f6, cN, bv, f7, il, f8, im, f9, in, ga, io, gb, gc, gd, ge int32
	var aS, aT, gf int32
	var gg, cO, aC int64
	var gh, P, ip, bw, Q, bx, gi, gj float64
	_, _, _, _, _, _, _ = gv, gN, hh, hA, hC, hX, h4
	by = 0
	gk = m.G0
	q = gk - 256
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(l3))) = by
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	if gl != 0 {
		goto P
	}
	cP = 1
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if uint32(cQ) <= uint32(cP) {
		goto Q
	}
	aU = cQ
R:
	gg = base.I64_extend_i32_u(aU) * 96
	if base.I32_wrap_i64(int64(uint64(gg)>>32)) != 0 {
		goto S
	}
	cR = base.I32_wrap_i64(gg) | 8
T:
	m.StepsLeft = b - 1
	o = Fn1061(m, cR)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		bA = by
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aU
	aV = o + 8
	bz = 96
	cS = aU * bz
	cT = cS - bz
	gn = base.I32_div_u_s(cT, bz)
	if gn&1 == 0 {
		goto U
	}
	cU = aV
V:
	if uint32(cT) < 96 {
		bA = aV
		goto x
	}
	i = cU
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = 25872580
	*(*int32)(unsafe.Add(a, uint32(i))) = cV
	cW = 25837860
	*(*int32)(unsafe.Add(a, uint32(i+28))) = cW
	cX = 2
	*(*int32)(unsafe.Add(a, uint32(i+24))) = cX
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(i+8))) = aC
	cY = 1
	*(*uint16)(unsafe.Add(a, uint32(i+32))) = uint16(cY)
	*(*int64)(unsafe.Add(a, uint32(i+16))) = aC
	*(*int32)(unsafe.Add(a, uint32(i+124))) = cW
	*(*int32)(unsafe.Add(a, uint32(i+96))) = cV
	*(*int64)(unsafe.Add(a, uint32(i+40))) = aC
	*(*int32)(unsafe.Add(a, uint32(i+120))) = cX
	*(*int64)(unsafe.Add(a, uint32(i+104))) = aC
	*(*uint16)(unsafe.Add(a, uint32(i+128))) = uint16(cY)
	*(*int64)(unsafe.Add(a, uint32(i+112))) = aC
	*(*int64)(unsafe.Add(a, uint32(i+136))) = aC
	cZ = i + 192
	if cZ != cS+aV {
		i = cZ
		goto W
	}
	bA = aV
x:
	gq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(bB)+8)))
	gs = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	*(*int64)(unsafe.Add(a, uint32(q)+216)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(q)+212)) = 25808856
	f = l0
	e = l1
	l = l2
	B = l3
	Z = gs + gr
	aW = 0
	c = q
	aa = gq
	g = bA
	aX = bB
	k = l0 + 112
	n = l1 + 6
	r = l0 + 126
	t = q + 224
	u = q + 208
	v = q + 90
	w = q + 26
	x = q + 154
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = aW + 1
	aD = aX + ab<<4
	bC = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	C = bC - Z
	bD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if Z == bC {
		goto o
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if c0&1 != 0 {
		goto Y
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+124)))
	if c1&1 != 0 {
		goto j
	}
	c2 = 0
	gu = *(*int32)(unsafe.Add(a, uint32(f)+128))
	bE = base.I32_extend16_s(c1)
	if bE < c2 {
		goto Z
	}
	aY = bE >> 5
aa:
	if Z < aY {
		goto ab
	}
	c3 = aY
ac:
	c4 = 0
	if c4 <= Z {
		goto ad
	}
	bF = c4
ae:
	c5 = aY - bF
	if C < c5 {
		goto af
	}
	c6 = c5
ag:
	gv = base.B2i32(C < 0)
	if C < 0 {
		goto ah
	}
	aE = c6
ai:
	gw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bG = base.I32_extend16_s(c0)
	if bG&2 != 0 {
		goto aj
	}
	bH = gw
ak:
	if bH == 0 {
		goto al
	}
	gx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bG < 0 {
		goto am
	}
	aZ = bG >> 5
an:
	if aa < aZ {
		goto ao
	}
	c7 = aZ
ap:
	c8 = 0
	if c8 <= aa {
		goto aq
	}
	bI = c8
ar:
	c9 = bI << 1
	bJ = bH + c9
	da = aZ - bI
	if C < da {
		goto as
	}
	db = da
at:
	if C < 0 {
		goto au
	}
	bK = db
av:
	if bK < 0 {
		goto aw
	}
	a0 = bK
ax:
	if aE < a0 {
		goto ay
	}
	bM = a0
az:
	if bM <= 0 {
		goto y
	}
	gz = *(*int32)(unsafe.Add(a, uint32(f)+136))
	if bE&2 != 0 {
		goto aA
	}
	dd = gz
aB:
	de = bF<<1 + dd
	if de == bJ {
		goto y
	}
	bN = de
	df = bM + 1
	bO = bJ
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(bO))))
	if gA != gB {
		goto j
	}
	dg = 2
	dh = 1
	di = df - dh
	if dh < di {
		bN = bN + dg
		df = di
		bO = bO + dg
		goto aC
	}
y:
	if a0 != aE {
		goto j
	}
o:
	j = C + aa
	if bD == 1 {
		goto aD
	}
	if bD&-2 == 2 {
		goto aE
	}
	gC = int32(*(*int16)(unsafe.Add(a, uint32(aD)+10)))
	dj = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if ab < dj {
		goto aF
	}
	D = ab
aG:
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(aX+aW<<4+42))))
	R = g + a1*96
	dk = *(*int32)(unsafe.Add(a, uint32(f)+244))
	if dk == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	a2 = Fn8593(m, dk, ab)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	gD = Fn899(m, a2, 25872728, 25904896, 0)
	a = m.M
	b = m.StepsLeft
	if gD != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = j
	gE = *(*int32)(unsafe.Add(a, uint32(a2)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+28))
	m.StepsLeft = b - 1
	m.T0[gF].(func(*base.Module, int32, int32, int32, int32))(m, a2, e, R, c+212)
	a = m.M
	b = m.StepsLeft
	dl = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if dl != j {
		X = f
		ao = e
		ap = l
		L = B
		aq = 0
		ar = c
		as = dl
		Y = D
		at = g
		au = k
		av = n
		aw = r
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	cM = c
	bu = g
aH:
	f6 = *(*int32)(unsafe.Add(a, uint32(bu-4)))
	if f6 != 0 {
		goto aI
	}
z:
	gd = bu - 8
	ge = 0
	if gd == 25542640 {
		aS = cM
		aT = ge
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, gd)
	a = m.M
	b = m.StepsLeft
	aS = cM
	aT = ge
m:
	m.G0 = aS + 256
	m.StepsLeft = b
	return aT
P:
	gm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = gm
	aS = q
	aT = by
	goto m
Q:
	aU = cP
	goto R
S:
	cR = -1
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25872580
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 2
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cO
	gp = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+40)) = uint16(gp)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cO
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = cO
	cU = o + 104
	goto V
d:
	if O != 0 {
		cM = N
		bu = O
		goto aH
	}
	aS = N
	aT = 0
	goto m
aJ:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aa
	N = c
	O = g
	goto d
j:
	goto aJ
Y:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	if gt&1 != 0 {
		goto o
	}
	goto j
Z:
	aY = gu
	goto aa
ab:
	c3 = Z
	goto ac
ad:
	bF = c3
	goto ae
af:
	c6 = C
	goto ag
ah:
	aE = c2
	goto ai
aj:
	bH = n
	goto ak
al:
	if aE != 0 {
		goto j
	}
	goto o
am:
	aZ = gx
	goto an
ao:
	c7 = aa
	goto ap
aq:
	bI = c7
	goto ar
as:
	db = C
	goto at
au:
	bK = 0
	goto av
aw:
	bL = 0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = bL + 2
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(bL+(bJ+c9)))))
	if gy != 0 {
		bL = dc
		goto aK
	}
	a0 = (dc - 2) >> 1
	goto ax
ay:
	bM = aE
	goto az
aA:
	dd = r
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j
	aS = c
	aT = g
	goto m
A:
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(fS)+8)))
	f = fN
	e = fO
	l = fP
	B = fQ
	Z = fU + ik
	aW = fV
	c = fR
	aa = fT
	g = fW
	aX = fX
	k = fY
	n = fZ
	r = f0
	t = f1
	u = f2
	v = f3
	w = f4
	x = f5
	goto X
aE:
	fN = f
	fO = e
	fP = l
	fQ = B
	fR = c
	fS = aD
	fT = j
	fU = bC
	fV = ab
	fW = g
	fX = aX
	fY = k
	fZ = n
	f0 = r
	f1 = t
	f2 = u
	f3 = v
	f4 = w
	f5 = x
	goto A
aF:
	D = dj
	goto aG
g:
	if aq != 0 {
		goto B
	}
	ii = *(*int32)(unsafe.Add(a, uint32(L)))
	if a1 < ii {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a1 + 1
B:
	fL = *(*int32)(unsafe.Add(a, uint32(X)+188))
	fM = fL + Y<<4
	ij = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	fN = X
	fO = ao
	fP = ap
	fQ = L
	fR = ar
	fS = fM
	fT = as
	fU = ij
	fV = Y
	fW = at
	fX = fL
	fY = au
	fZ = av
	f0 = aw
	f1 = ax
	f2 = ay
	f3 = az
	f4 = aA
	f5 = aB
	goto A
p:
	if uint32(bD-5) < 2 {
		goto aL
	}
	bP = 0
aM:
	if bP != 0 {
		goto aN
	}
aO:
	gH = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+152)) = uint16(gH)
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 25837860
	dn = *(*int32)(unsafe.Add(a, uint32(f)+188))
	do = D << 4
	dp = dn + do
	gI = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(dp)+8)))
	ac = gI + gJ
	bQ = do + 24
	dq = dn
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = bQ + dq
	gK = *(*int32)(unsafe.Add(a, uint32(bR-8)))
	dr = bR - 4
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	if ac != ds {
		goto aQ
	}
aR:
	if gK&-5 != 1 {
		goto aS
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+152)))
	if 32 <= uint32(aF) {
		goto aT
	}
	ev = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cg = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if cg < 0 {
		goto aU
	}
	ew = cg >> 5
aV:
	aK = cg
	ex = ev
	U = ew
aW:
	if U < 0 {
		goto h
	}
	if aK < 0 {
		goto aX
	}
	bd = aK >> 5
aY:
	if j < bd {
		goto aZ
	}
	ey = bd
a0:
	ez = 0
	if ez <= j {
		goto a1
	}
	be = ez
a2:
	if aK&17 == 0 {
		goto a3
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 25837860
	eB = 1
	eC = 0
	bf = eC
	bg = eC
	bh = n + be<<(uint(eB)%32)
	bi = eB
q:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bg
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bh
	hf = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(hf)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25837860
	hg = 123
	*(*uint16)(unsafe.Add(a, uint32(c)+224)) = uint16(hg)
	eH = 0
	m.StepsLeft = b - 1
	hh = Fn8749(m, c+20, c+224, eH, 1)
	a = m.M
	b = m.StepsLeft
	bj = a1
	p = u
	bk = eH
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = 10
	eI = base.I32_div_u_s(bj, cj)
	hi = bj - eI*cj | 48
	*(*uint16)(unsafe.Add(a, uint32(p+16))) = uint16(hi)
	ck = p + 2
	bl = bk + 1
	if uint32(bj) < uint32(cj) {
		goto a6
	}
	if uint32(bk) < 15 {
		bj = eI
		p = ck
		bk = bl
		goto a5
	}
a6:
	if uint32(bk) <= 14 {
		goto a7
	}
a8:
	eJ = p + 16
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(eJ))))
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(eJ))) = uint16(hl)
	*(*uint16)(unsafe.Add(a, uint32(c)+224)) = uint16(hk)
	if uint32(bl) < 4 {
		goto c
	}
	eK = p + 14
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(eK))))
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+226)))
	*(*uint16)(unsafe.Add(a, uint32(eK))) = uint16(hn)
	*(*uint16)(unsafe.Add(a, uint32(c)+226)) = uint16(hm)
	ak = int32(uint32(bl) >> 1)
	if ak == 2 {
		goto c
	}
	eL = p + 12
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(eL))))
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	*(*uint16)(unsafe.Add(a, uint32(eL))) = uint16(hp)
	*(*uint16)(unsafe.Add(a, uint32(c)+228)) = uint16(ho)
	if ak == 3 {
		goto c
	}
	eM = p + 10
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(eM))))
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(c)+230)))
	*(*uint16)(unsafe.Add(a, uint32(eM))) = uint16(hr)
	*(*uint16)(unsafe.Add(a, uint32(c)+230)) = uint16(hq)
	if ak == 4 {
		goto c
	}
	eN = p + 8
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(eN))))
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(c)+232)))
	*(*uint16)(unsafe.Add(a, uint32(eN))) = uint16(ht)
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(hs)
	if ak == 5 {
		goto c
	}
	gf = 6
	eO = p + gf
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(eO))))
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+234)))
	*(*uint16)(unsafe.Add(a, uint32(eO))) = uint16(hv)
	*(*uint16)(unsafe.Add(a, uint32(c)+234)) = uint16(hu)
	if ak == gf {
		goto c
	}
	eP = p + 4
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(eP))))
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+236)))
	*(*uint16)(unsafe.Add(a, uint32(eP))) = uint16(hx)
	*(*uint16)(unsafe.Add(a, uint32(c)+236)) = uint16(hw)
	if ak == 7 {
		goto c
	}
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(ck))))
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+238)))
	*(*uint16)(unsafe.Add(a, uint32(ck))) = uint16(hz)
	*(*uint16)(unsafe.Add(a, uint32(c)+238)) = uint16(hy)
c:
	eQ = c + 20
	cl = c + 224
	eR = 0
	m.StepsLeft = b - 1
	hA = Fn8749(m, eQ, cl, eR, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cl
	hB = 125
	*(*uint16)(unsafe.Add(a, uint32(c)+224)) = uint16(hB)
	eS = 1
	m.StepsLeft = b - 1
	hC = Fn8749(m, eQ, cl, eR, eS)
	a = m.M
	b = m.StepsLeft
	aM = int32(*(*int16)(unsafe.Add(a, uint32(c)+88)))
	al = int32(*(*int16)(unsafe.Add(a, uint32(c)+24)))
	if al&eS != 0 {
		goto a9
	}
	if aM&1 != 0 {
		goto k
	}
	hD = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if aM < 0 {
		goto ba
	}
	V = aM >> 5
bb:
	eU = V & (V >> 31)
	eV = V - eU
	if V < eV {
		goto bc
	}
	eW = eV
bd:
	eX = 0
	if eX <= V {
		goto be
	}
	aN = eX
bf:
	hE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if al&2 != 0 {
		goto bg
	}
	cm = hE
bh:
	if cm == 0 {
		goto bi
	}
	hF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if al < 0 {
		goto bj
	}
	aO = al >> 5
bk:
	eY = 0
	if eY < aO {
		goto bl
	}
	bm = eY
bm:
	if aN < bm {
		goto bn
	}
	cn = bm
bo:
	if cn <= 0 {
		goto C
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aM&2 != 0 {
		goto bp
	}
	eZ = hG
bq:
	e0 = eU<<1 + eZ
	e1 = cm + aO>>31&aO<<1
	if e0 == e1 {
		goto C
	}
	co = e0
	e2 = cn + 1
	cp = e1
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(co))))
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	if hH != hI {
		goto k
	}
	e3 = 2
	e4 = 1
	e5 = e2 - e4
	if e4 < e5 {
		co = co + e3
		e2 = e5
		cp = cp + e3
		goto br
	}
C:
	if aN != bm {
		goto k
	}
bs:
	cL = al
	an = 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25837860
	if cL&4 == 0 {
		goto r
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fC = h6 - 4
	h7 = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = h7 - 1
	*(*int32)(unsafe.Add(a, uint32(fC))) = fD
	if fD != 0 {
		goto r
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fE = h8 - 4
	if fE == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, fE)
	a = m.M
	b = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 25837860
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if h9&4 == 0 {
		goto s
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c)+100))
	fF = ia - 4
	ib = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = ib - 1
	*(*int32)(unsafe.Add(a, uint32(fF))) = fG
	if fG != 0 {
		goto s
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c)+100))
	fH = ic - 4
	if fH == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, fH)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 25837860
	id = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if id&4 == 0 {
		X = f
		ao = e
		ap = l
		L = B
		aq = an
		ar = c
		as = U
		Y = D
		at = g
		au = k
		av = n
		aw = r
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		goto g
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c)+164))
	fI = ie - 4
	ig = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = ig - 1
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
	if fJ != 0 {
		X = f
		ao = e
		ap = l
		L = B
		aq = an
		ar = c
		as = U
		Y = D
		at = g
		au = k
		av = n
		aw = r
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		goto g
	}
	ih = *(*int32)(unsafe.Add(a, uint32(c)+164))
	fK = ih - 4
	if fK == 25542640 {
		X = f
		ao = e
		ap = l
		L = B
		aq = an
		ar = c
		as = U
		Y = D
		at = g
		au = k
		av = n
		aw = r
		ax = t
		ay = u
		az = v
		aA = w
		aB = x
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, fK)
	a = m.M
	b = m.StepsLeft
	X = f
	ao = e
	ap = l
	L = B
	aq = an
	ar = c
	as = U
	Y = D
	at = g
	au = k
	av = n
	aw = r
	ax = t
	ay = u
	az = v
	aA = w
	aB = x
	goto g
k:
	m.StepsLeft = b - 1
	Fn9332(m, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = 3
	m.StepsLeft = b - 1
	aR = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto bt
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aR
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	cL = h5
	an = 0
	goto D
E:
	if bP != 2 {
		N = c
		O = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = j
	cq = c + 212
	W = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	gh = math.Float64frombits(uint64(0x7ff8000000000000))
	e9 = aW + 3
	fa = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if e9 < fa {
		goto bv
	}
	gi = gh
bw:
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = W
	gj = gi
bx:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if j == h1 {
		goto by
	}
	m.StepsLeft = b - 1
	Fn9332(m, R)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(R)+8)) = gj
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = 1
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+216))
	X = f
	ao = e
	ap = l
	L = B
	aq = 0
	ar = c
	as = h2
	Y = D
	at = g
	au = k
	av = n
	aw = r
	ax = t
	ay = u
	az = v
	aA = w
	aB = x
	goto g
aL:
	bP = gC
	goto aM
aN:
	dm = *(*int32)(unsafe.Add(a, uint32(f)+244))
	if dm == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	gG = Fn8593(m, dm, ab)
	a = m.M
	b = m.StepsLeft
	if gG == 0 {
		goto E
	}
	goto aO
aQ:
	gL = *(*int32)(unsafe.Add(a, uint32(f)+136))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(f)+124)))
	if dt&2 != 0 {
		goto bz
	}
	du = gL
bA:
	gM = *(*int32)(unsafe.Add(a, uint32(f)+128))
	dv = base.I32_extend16_s(dt)
	if dv < 0 {
		goto bB
	}
	a3 = dv >> 5
bC:
	if ac < a3 {
		goto bD
	}
	dw = a3
bE:
	dx = 0
	if dx <= ac {
		goto bF
	}
	bS = dx
bG:
	bT = ds - ac
	dy = a3 - bS
	if bT < dy {
		goto bH
	}
	dz = dy
bI:
	dA = 0
	if dA <= bT {
		goto bJ
	}
	dB = dA
bK:
	m.StepsLeft = b - 1
	gN = Fn8749(m, c+148, du, bS, dB)
	a = m.M
	b = m.StepsLeft
	goto aR
bz:
	du = r
	goto bA
bB:
	a3 = gM
	goto bC
bD:
	dw = ac
	goto bE
bF:
	bS = dw
	goto bG
bH:
	dz = bT
	goto bI
bJ:
	dB = dz
	goto bK
aS:
	gO = *(*int32)(unsafe.Add(a, uint32(dr)))
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(bR))))
	gQ = *(*int32)(unsafe.Add(a, uint32(f)+188))
	ac = gO + gP
	bQ = bQ + 16
	dq = gQ
	goto aP
h:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 25837860
	if aF&4 == 0 {
		N = c
		O = g
		goto d
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+164))
	e6 = hJ - 4
	hK = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = hK - 1
	*(*int32)(unsafe.Add(a, uint32(e6))) = e7
	if e7 != 0 {
		N = c
		O = g
		goto d
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c)+164))
	e8 = hL - 4
	if e8 == 25542640 {
		N = c
		O = g
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, e8)
	a = m.M
	b = m.StepsLeft
	N = c
	O = g
	goto d
aT:
	ad = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	dC = ad >> 5
	if j < 0 {
		goto bL
	}
	dD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ad < 0 {
		goto bM
	}
	bU = dC
bN:
	if j < bU {
		goto bO
	}
	dE = bU
bP:
	bV = dD
	aG = dE
bQ:
	if aF&1 != 0 {
		goto h
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)+156))
	dF = base.I32_extend16_s(aF)
	if dF < 0 {
		goto bR
	}
	S = dF >> 5
bS:
	if S < 0 {
		goto h
	}
	dG = S >> 31 & S
	dH = S - dG
	if uint32(S) < uint32(dH) {
		goto bT
	}
	ae = dH
bU:
	if base.B2i32(ae == 0)|ad&1 != 0 {
		goto h
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if aF&2 != 0 {
		goto bV
	}
	bW = gT
bW:
	if bW == 0 {
		goto h
	}
	gU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ad&2 != 0 {
		goto bX
	}
	bX = gU
bY:
	if ad < 0 {
		goto bZ
	}
	aH = dC
b0:
	if aG < aH {
		goto b1
	}
	dI = aH
b2:
	dJ = 0
	if dJ <= aG {
		goto b3
	}
	bY = dJ
b4:
	d = bX + bY<<1
	bZ = aH - aG
	dK = aH - bY
	if bZ < dK {
		goto b5
	}
	dL = dK
b6:
	dM = 0
	if dM <= bZ {
		goto b7
	}
	y = dM
b8:
	E = bW + dG<<1
	if base.B2i32(E == 0)|base.B2i32(ae < -1) != 0 {
		ah = d
		goto i
	}
	if base.B2i32(d == 0)|base.B2i32(y < -1) != 0 {
		goto a
	}
	if y&ae < 0 {
		goto b9
	}
	if ae < 0 {
		goto ca
	}
	aI = ae
cb:
	if aI == 0 {
		ah = d
		goto i
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if base.B2i32(h&-2048 == 55296)|base.B2i32(aI != 1) == 0 {
		goto cc
	}
	H = aI << 1
	if y < 0 {
		goto cd
	}
	if y < aI {
		goto a
	}
	es = y << 1
	if es == H-2 {
		goto a
	}
	et = d + es
	z = d
	ce = d + H
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = z + 2
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if g9 != h {
		goto t
	}
	if H != 2 {
		goto cf
	}
	bc = cf
cg:
	if base.B2i32(h&64512 != 56320)|base.B2i32(d == z) == 0 {
		goto ch
	}
ci:
	if bc == et {
		s = z
		goto b
	}
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(bc-2))))
	if hd&-1024 != 55296 {
		s = z
		goto b
	}
	he = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	if he&64512 != 56320 {
		s = z
		goto b
	}
t:
	if cf != et-H+2 {
		z = cf
		ce = ce + 2
		goto ce
	}
a:
	s = 0
b:
	ai = s
n:
	if ai == 0 {
		goto h
	}
	aK = ad
	ex = bV
	U = (ai - bX) >> 1
	goto aW
bL:
	gR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bV = gR
	aG = 0
	goto bQ
bM:
	bU = dD
	goto bN
bO:
	dE = j
	goto bP
bR:
	S = gS
	goto bS
bT:
	ae = S
	goto bU
bV:
	bW = x
	goto bW
bX:
	bX = n
	goto bY
bZ:
	aH = bV
	goto b0
b1:
	dI = aG
	goto b2
b3:
	bY = dI
	goto b4
b5:
	dL = bZ
	goto b6
b7:
	y = dL
	goto b8
i:
	ai = ah
	goto n
b9:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if af == 0 {
		ah = d
		goto i
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(E)+2)))
	if b0|base.B2i32(af&63488 == 55296) == 0 {
		goto cj
	}
	if a4&65535 == 0 {
		goto a
	}
	F = d
	dN = a4
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = F + 2
	if dN&65535 != af {
		goto u
	}
	if b0 != 0 {
		goto cl
	}
	b2 = b1
cm:
	if base.B2i32(af&64512 != 56320)|base.B2i32(d == F) == 0 {
		goto cn
	}
co:
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(b2-2))))
	if gW&64512 != 55296 {
		s = F
		goto b
	}
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(b2))))
	if gX&64512 != 56320 {
		s = F
		goto b
	}
u:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(b1))))
	if dT != 0 {
		F = b1
		dN = dT
		goto ck
	}
	goto a
cp:
	dU = d
	dV = a4
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dV&65535 == 0 {
		goto a
	}
	b3 = dU + 2
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(b3))))
	if dW != af {
		dU = b3
		dV = dW
		goto cq
	}
	s = b3
	goto b
cj:
	if a4&65535 != af {
		goto cp
	}
	ah = d
	goto i
cl:
	a5 = 2
	dO = b0
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(F+a5))))
	if dP == 0 {
		goto a
	}
	if dP != dO&65535 {
		goto u
	}
	dQ = 2
	dR = a5 + dQ
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(E+a5+dQ))))
	if dS != 0 {
		a5 = dR
		dO = dS
		goto cr
	}
	b2 = F + dR
	goto cm
cn:
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(F-2))))
	if gV&64512 == 55296 {
		goto u
	}
	goto co
ca:
	b4 = 0
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = b4 + 2
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(E+b4))))
	if gY != 0 {
		b4 = dX
		goto cs
	}
	aI = (dX - 2) >> 1
	goto cb
cc:
	if y < 0 {
		goto ct
	}
	if y == 0 {
		goto a
	}
	a7 = d
	ee = y << 1
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if h == g1 {
		ah = a7
		goto i
	}
	ef = 2
	eg = ee - ef
	if eg != 0 {
		a7 = a7 + ef
		ee = eg
		goto cu
	}
	goto a
ct:
	if h&63488 != 55296 {
		goto cv
	}
	d3 = 0
	if d == d3 {
		G = d3
		goto e
	}
	d4 = 0
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if d5 == d4 {
		G = d4
		goto e
	}
	b6 = d + 2
	if d5 == h {
		goto cw
	}
	d8 = 0
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	if d9 == d8 {
		G = d8
		goto e
	}
	ea = d9
	b7 = h & 56320
cx:
	ag = d
	eb = ea
	a6 = b6
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eb != h {
		goto F
	}
	if b7 == 55296 {
		goto cz
	}
	if b7 != 56320 {
		G = a6
		goto e
	}
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if gZ&64512 == 55296 {
		goto F
	}
	G = a6
e:
	ai = G
	goto n
l:
	G = aJ
	goto e
cv:
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if dY == h {
		aJ = d
		goto l
	}
	dZ = d
	d0 = dY
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = 0
	if d0 == d1 {
		G = d1
		goto e
	}
	b5 = dZ + 2
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	if d2 != h {
		dZ = b5
		d0 = d2
		goto cA
	}
	aJ = b5
	goto l
cw:
	d6 = 55296
	if h&56320 != d6 {
		aJ = d
		goto l
	}
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	if d7&64512 == 56320 {
		ea = d7
		b7 = d6
		goto cx
	}
	aJ = d
	goto l
cB:
	G = 0
	goto e
G:
	ed = 2
	if b8 != 0 {
		ag = ag + ed
		eb = b8
		a6 = a6 + ed
		goto cy
	}
	goto cB
cz:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(ag+4))))
	if ec&64512 == 56320 {
		b8 = ec
		goto G
	}
	aJ = ag + 2
	goto l
F:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(ag+4))))
	b8 = g0
	goto G
cd:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if b9 == 0 {
		goto a
	}
	eh = 2
	a8 = d + eh
	if H != eh {
		goto cC
	}
	if b9 == h {
		goto cD
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if en != 0 {
		ep = en
		goto H
	}
	goto a
cC:
	ei = d + H
	ej = b9
	T = d
	ca = a8
	cb = ei
	cc = ei - 2
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ej&65535 != h {
		goto v
	}
	a9 = 2
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(T+a9))))
	if ek == 0 {
		goto a
	}
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(E+a9))))
	if ek != g2 {
		goto v
	}
	el = a9 + 2
	if H != el {
		a9 = el
		goto cF
	}
	if base.B2i32(d == T)|base.B2i32(h&64512 != 56320) == 0 {
		goto cG
	}
cH:
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	if g4&64512 != 55296 {
		s = T
		goto b
	}
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	if g5&64512 != 56320 {
		s = T
		goto b
	}
v:
	ba = 2
	em = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	if em != 0 {
		ej = em
		T = T + ba
		ca = ca + ba
		cb = cb + ba
		cc = cc + ba
		goto cE
	}
	goto a
cG:
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(T-2))))
	if g3&64512 == 55296 {
		goto v
	}
	goto cH
H:
	eq = ep
	I = a8
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eq&65535 != h {
		goto I
	}
	if base.B2i32(h&64512 != 56320) == 0 {
		goto cJ
	}
cK:
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if g7&64512 != 55296 {
		goto cL
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(I+2))))
	if er&64512 == 56320 {
		cd = er
		goto J
	}
	ai = I
	goto n
cM:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if eo&64512 != 56320 {
		s = d
		goto b
	}
	ep = eo
	goto H
cD:
	if h&64512 == 55296 {
		goto cM
	}
	ah = d
	goto i
J:
	if cd&65535 != 0 {
		eq = cd
		I = I + 2
		goto cI
	}
	goto a
I:
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(I+2))))
	cd = g8
	goto J
cJ:
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(I-2))))
	if g6&64512 == 55296 {
		goto I
	}
	goto cK
cL:
	ai = I
	goto n
cf:
	bb = 2
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(z+bb))))
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(E+bb))))
	if ha != hb {
		goto t
	}
	eu = bb + 2
	if H != eu {
		bb = eu
		goto cN
	}
	bc = ce
	goto cg
ch:
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(z-2))))
	if hc&64512 == 55296 {
		goto t
	}
	goto ci
aU:
	ew = ev
	goto aV
aX:
	bd = ex
	goto aY
aZ:
	ey = j
	goto a0
a1:
	be = ey
	goto a2
K:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 25837860
	eE = 1
	aL = eD + be<<(uint(eE)%32)
	ch = U - j
	eF = bd - be
	if ch < eF {
		goto cO
	}
	ci = eF
cP:
	eG = 0
	if eG <= ch {
		goto cQ
	}
	aj = eG
cR:
	if aj < 0 {
		goto cS
	}
	if uint32(aj) <= 1023 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aj
	bf = ci
	bg = aL
	bh = aL
	bi = 65512
	goto q
a3:
	if aK&2 != 0 {
		eD = n
		goto K
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if eA != 0 {
		eD = eA
		goto K
	}
	goto a4
cO:
	ci = ch
	goto cP
cQ:
	aj = ci
	goto cR
cS:
	bf = 0
	bg = 0
	bh = aL
	bi = eE
	goto q
cT:
	bf = aj
	bg = aL
	bh = aL
	bi = aj<<5 | 8
	goto q
a7:
	hj = 0
	*(*uint16)(unsafe.Add(a, uint32(p+18))) = uint16(hj)
	if bl == 1 {
		goto c
	}
	goto a8
a9:
	eT = 1
	if aM&eT != 0 {
		cL = al
		an = eT
		goto D
	}
	goto k
ba:
	V = hD
	goto bb
bc:
	eW = V
	goto bd
be:
	aN = eW
	goto bf
bg:
	cm = w
	goto bh
bi:
	if aN != 0 {
		goto k
	}
	goto bs
bj:
	aO = hF
	goto bk
bl:
	bm = aO
	goto bm
bn:
	cn = aN
	goto bo
bp:
	eZ = v
	goto bq
cU:
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = bt
	gj = bx
	goto bx
bv:
	hM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	fb = base.I32_extend16_s(cr)
	if fb < 0 {
		goto cV
	}
	am = fb >> 5
cW:
	if W < am {
		goto cX
	}
	fc = am
cY:
	fd = 0
	if fd <= W {
		goto cZ
	}
	cs = fd
c0:
	fe = am - cs
	hN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cr&2 != 0 {
		goto c1
	}
	ff = hN
c2:
	fg = cs<<1 + ff
	hO = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(k)+12)))
	if ct&2 != 0 {
		goto c3
	}
	cu = hO
c4:
	hP = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fh = base.I32_extend16_s(ct)
	if fh < 0 {
		goto c5
	}
	bn = fh >> 5
c6:
	bo = *(*int32)(unsafe.Add(a, uint32(k)+76))
	fi = 1
	fj = cr & fi
	hQ = *(*int32)(unsafe.Add(a, uint32(k)+88))
	cv = e9
	A = W
	P = gh
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = bo + cv<<4
	hR = *(*int32)(unsafe.Add(a, uint32(cw)))
	switch hR - 6 {
	case 0:
		bt = A
		bx = P
		goto L
	default:
		bw = float64(-1.23456789e+08)
	case 6:
		goto c8
	case 7:
		goto c9
	}
M:
	bp = cv + 2
	fk = bo + bp<<4
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	if bp < fl {
		goto da
	}
	bq = bp
db:
	hU = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	cx = bp
	fm = 0
	fn = hU
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = cx << 4
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(fo+bo)+8)))
	aP = fn + hV
	cy = cx
	br = bo + 20 + fo
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = cy + 1
	if bq == cz {
		goto de
	}
	hW = *(*int32)(unsafe.Add(a, uint32(br-4)))
	if hW != 2 {
		cy = cz
		br = br + 16
		goto dd
	}
de:
	cA = *(*int32)(unsafe.Add(a, uint32(br)))
	J = cA - aP
	if aP == cA {
		goto N
	}
	if ct&fi != 0 {
		cI = fj
		goto O
	}
	if fj != 0 {
		K = A
		Q = P
		goto f
	}
	if J < fe {
		goto df
	}
	fp = fe
dg:
	hX = base.B2i32(J < 0)
	if J < 0 {
		goto dh
	}
	aQ = fp
di:
	if cu == 0 {
		goto dj
	}
	if aP < bn {
		goto dk
	}
	fq = bn
dl:
	fr = 0
	if fr <= aP {
		goto dm
	}
	cB = fr
dn:
	fs = cB << 1
	cC = cu + fs
	ft = bn - cB
	if J < ft {
		goto do
	}
	fu = ft
dp:
	if J < 0 {
		goto dq
	}
	cD = fu
dr:
	if cD < 0 {
		goto ds
	}
	bs = cD
dt:
	fw = base.B2i32(bs == aQ)
	if aQ < bs {
		goto du
	}
	cF = bs
dv:
	if base.B2i32(cC == fg)|base.B2i32(cF <= 0) != 0 {
		cI = fw
		goto O
	}
	cG = fg
	cH = cC
	fx = cF + 1
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(cH))))
	if hZ != h0 {
		K = A
		Q = P
		goto f
	}
	fy = 2
	fz = 1
	fA = fx - fz
	if fz < fA {
		cG = cG + fy
		cH = cH + fy
		fx = fA
		goto dw
	}
	cI = fw
O:
	if cI == 0 {
		K = A
		Q = P
		goto f
	}
N:
	cJ = J + fm
	if cz != bq {
		cx = cy + 1
		fm = cJ
		fn = cA
		goto dc
	}
	if cJ < 0 {
		K = A
		Q = P
		goto f
	}
	cK = W + cJ
	if cK <= A {
		K = A
		Q = P
		goto f
	}
	if cK != am {
		K = cK
		Q = bw
		goto f
	}
	bt = am
	bx = bw
L:
	if bt != W {
		goto cU
	}
	gi = bx
	goto bw
cV:
	am = hM
	goto cW
cX:
	fc = W
	goto cY
cZ:
	cs = fc
	goto c0
c1:
	ff = e + 6
	goto c2
c3:
	cu = k + 14
	goto c4
c5:
	bn = hP
	goto c6
c9:
	hT = int32(*(*int16)(unsafe.Add(a, uint32(cw)+10)))
	ip = *(*float64)(unsafe.Add(a, uint32(hQ+hT<<3)))
	bw = ip
	goto M
c8:
	hS = int32(*(*int16)(unsafe.Add(a, uint32(cw)+10)))
	bw = base.F64_convert_i32_s(hS)
	goto M
da:
	bq = fl
	goto db
f:
	fB = bq + 1
	if fB < fa {
		cv = fB
		A = K
		P = Q
		goto c7
	}
	bt = K
	bx = Q
	goto L
df:
	fp = J
	goto dg
dh:
	aQ = 0
	goto di
dj:
	if aQ == 0 {
		goto N
	}
	K = A
	Q = P
	goto f
dk:
	fq = aP
	goto dl
dm:
	cB = fq
	goto dn
do:
	fu = J
	goto dp
dq:
	cD = 0
	goto dr
ds:
	cE = 0
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = cE + 2
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(cE+(cC+fs)))))
	if hY != 0 {
		cE = fv
		goto dx
	}
	bs = (fv - 2) >> 1
	goto dt
du:
	cF = aQ
	goto dv
by:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	N = c
	O = g
	goto d
bt:
	h3 = 2
	*(*uint16)(unsafe.Add(a, uint32(aR)+4)) = uint16(h3)
	*(*int32)(unsafe.Add(a, uint32(aR))) = 25837860
	m.StepsLeft = b - 1
	h4 = Fn8750(m, aR, c+84, 0)
	a = m.M
	b = m.StepsLeft
	goto bu
aI:
	cN = f6 * 96
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = cN + bu
	f7 = bv - 96
	*(*int32)(unsafe.Add(a, uint32(f7))) = 25872580
	m.StepsLeft = b - 1
	Fn9332(m, f7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bv-68))) = 25837860
	il = int32(*(*uint8)(unsafe.Add(a, uint32(bv+-64))))
	if il&4 == 0 {
		goto w
	}
	f8 = bv - 52
	im = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = im - 4
	in = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = in - 1
	*(*int32)(unsafe.Add(a, uint32(f9))) = ga
	if ga != 0 {
		goto w
	}
	io = *(*int32)(unsafe.Add(a, uint32(f8)))
	gb = io - 4
	if gb == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, gb)
	a = m.M
	b = m.StepsLeft
w:
	gc = cN - 96
	if gc != 0 {
		cN = gc
		goto dy
	}
	goto z
	goto z
}
