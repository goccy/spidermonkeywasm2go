//go:build !arm64 && !amd64

package p50

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p49"
	"sync/atomic"
	"unsafe"
)

func Fn418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var am, bs, i, l, an, ao, ap, aq, ar, n, as, at, q, r, c, bt int32
	var au, h, d, C, av, bu, aw, D, E, F, ax, ay, az, aA, aB, G int32
	var H, aC, aD, aE, aF, e, s, aG, I, aH, o, J, t, bv, bw, aI int32
	var aJ, bx, aK, by, aL, K, L, u, N, aM, aN, bz, aO, bA, j, aP int32
	var aQ, aR, O, aS, aT, v, aU, P, Q, aV, p, R, w, bB, S, T int32
	var f, g, x, aW, k, aX, aY, aZ, bC, U, a0, V, W, a1, y, X int32
	var Y, Z, a2, a3, a4, aa, ab, bD, a5, ac, z, a6, ad, a7, a8, a9 int32
	var ba, bb, bc, bd, be, ae, af, bE, bf, bg, ag, ah, A, ai, aj, bh int32
	var bi, ak, bj, bk, bl, B, al, bm, bn int32
	var bo, bp, bq, br int64
	_ = bt
	am = 0
	bs = m.G0
	i = bs - 336
	m.G0 = i
	bo = 4611686018427387904
	bp = base.I64_extend_i32_u(l1)
	bq = base.I64_div_u_s(bo, bp)
	if 4097 <= uint32(l1) {
		goto j
	}
	ap = 64
	aq = l1 - int32(uint32(l1)>>1)
	if uint32(ap) <= uint32(aq) {
		goto k
	}
	ar = aq
l:
	n = ar
m:
	br = base.I64_extend_i32_u(base.B2i32(bq*bp != bo)) + bq
	as = l0 - 4
	at = l0 + 8
	q = 1
	r = am
	c = am
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = base.B2i32(uint32(c) < uint32(l1))
	if uint32(c) < uint32(l1) {
		goto o
	}
	P = 1
	Q = 0
p:
	if uint32(r) < 2 {
		bk = q
		bl = r
		goto c
	}
	aV = c << 2
	p = q
	R = r
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = R - 1
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(w+(i+270)))))
	if uint32(bB) < uint32(Q) {
		bk = p
		bl = R
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(i+4+w<<2)))
	T = 1
	f = int32(uint32(S) >> (uint(T) % 32))
	g = int32(uint32(p) >> (uint(T) % 32))
	x = f + g
	aW = 0
	if base.B2i32(uint32(x) <= uint32(l3))&base.B2i32((S|p)&T == aW) == aW {
		goto r
	}
	ak = x << 1
s:
	bj = 1
	if uint32(bj) < uint32(w) {
		p = ak
		R = w
		goto q
	}
	B = bj
	al = ak
t:
	*(*uint8)(unsafe.Add(b, uint32(i+270+B))) = uint8(Q)
	*(*int32)(unsafe.Add(b, uint32(i+4+B<<2))) = al
	if uint32(c) < uint32(l1) {
		goto u
	}
	if al&1 == 0 {
		goto v
	}
w:
	m.G0 = i + 336
	m.StepsLeft = a
	return
j:
	l = 1
	an = base.I32_clz(l1|l) ^ 31
	ao = int32(uint32(an)>>(uint(l)%32)) + an&l
	n = int32(uint32(int32(int64(l<<(uint(ao)%32))+int64(int32(uint32(l1)>>(uint(ao)%32))))) >> (uint(l) % 32))
	goto m
k:
	ar = ap
	goto l
o:
	au = c << 2
	h = l0 + au
	d = l1 - c
	if uint32(d) < uint32(n) {
		goto d
	}
	if uint32(d) < 2 {
		goto x
	}
	C = *(*int32)(unsafe.Add(b, uint32(h)+4))
	av = 24
	bu = *(*int32)(unsafe.Add(b, uint32(h)))
	aw = base.B2i32(uint32(int32(uint32(C)>>(uint(av)%32))) < uint32(int32(uint32(bu)>>(uint(av)%32))))
	if aw == 0 {
		goto y
	}
	if d == 2 {
		goto z
	}
	aB = 2
	G = aB
	H = at + c<<(uint(aB)%32)
	aC = C
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = 24
	aE = *(*int32)(unsafe.Add(b, uint32(H)))
	if uint32(int32(uint32(aC)>>(uint(aD)%32))) <= uint32(int32(uint32(aE)>>(uint(aD)%32))) {
		e = G
		goto e
	}
	aF = G + 1
	if d != aF {
		G = aF
		H = H + 4
		aC = aE
		goto A
	}
B:
	e = d
e:
	if uint32(e) < uint32(n) {
		goto d
	}
	if aw == 0 {
		j = e
		goto a
	}
	s = int32(uint32(e) >> 1)
	if s == 0 {
		j = e
		goto a
	}
	aG = e << 2
	I = h + aG
	aH = 0
	if s == 1 {
		L = e
		u = aH
		N = I
		goto f
	}
	o = h
	J = aH
	t = as + (aG + au)
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = *(*int32)(unsafe.Add(b, uint32(t)))
	bw = *(*int32)(unsafe.Add(b, uint32(o)))
	*(*int32)(unsafe.Add(b, uint32(t))) = bw
	*(*int32)(unsafe.Add(b, uint32(o))) = bv
	aI = 2
	aJ = I + (J^1073741822)<<(uint(aI)%32)
	bx = *(*int32)(unsafe.Add(b, uint32(aJ)))
	aK = o + 4
	by = *(*int32)(unsafe.Add(b, uint32(aK)))
	*(*int32)(unsafe.Add(b, uint32(aJ))) = by
	*(*int32)(unsafe.Add(b, uint32(aK))) = bx
	aL = 8
	K = J + aI
	if s&2147483646 != K {
		o = o + aL
		J = K
		t = t - aL
		goto C
	}
	if s&1 == 0 {
		j = e
		goto a
	}
	L = e
	u = K
	N = I
f:
	aM = 2
	aN = h + u<<(uint(aM)%32)
	bz = *(*int32)(unsafe.Add(b, uint32(aN)))
	aO = N + (u^-1)<<(uint(aM)%32)
	bA = *(*int32)(unsafe.Add(b, uint32(aO)))
	*(*int32)(unsafe.Add(b, uint32(aN))) = bA
	*(*int32)(unsafe.Add(b, uint32(aO))) = bz
	j = L
a:
	aP = 1
	v = j<<(uint(aP)%32) | aP
g:
	aU = 1
	P = v
	Q = base.I32_wrap_i64(base.I64_clz(br*base.I64_extend_i32_u(c<<1+int32(uint32(v)>>(uint(aU)%32))) ^ (base.I64_extend_i32_u(c-int32(uint32(q)>>(uint(aU)%32)))+base.I64_extend_i32_u(c))*br))
	goto p
d:
	if uint32(d) < uint32(n) {
		goto D
	}
	aQ = n
E:
	if l4 == 0 {
		v = aQ << 1
		goto g
	}
	aR = 32
	if uint32(aR) <= uint32(d) {
		goto F
	}
	O = d
G:
	aS = 0
	m.StepsLeft = a - 1
	Fn437(m, h, O, l2, l3, aS, aS)
	b = m.M
	a = m.StepsLeft
	aT = 1
	v = O<<(uint(aT)%32) | aT
	goto g
x:
	j = d
	goto a
z:
	L = 2
	u = 0
	N = h + 8
	goto f
y:
	D = 2
	if d == D {
		j = D
		goto a
	}
	E = D
	F = at + c<<2
	ax = C
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = 24
	az = *(*int32)(unsafe.Add(b, uint32(F)))
	if uint32(int32(uint32(az)>>(uint(ay)%32))) < uint32(int32(uint32(ax)>>(uint(ay)%32))) {
		e = E
		goto e
	}
	aA = E + 1
	if d != aA {
		E = aA
		F = F + 4
		ax = az
		goto H
	}
	goto B
D:
	aQ = d
	goto E
F:
	O = aR
	goto G
c:
	B = bl
	al = bk
	goto t
h:
	if p&1 == 0 {
		goto I
	}
J:
	aZ = 0
	if base.B2i32(g == aZ)|base.B2i32(f == aZ) != 0 {
		goto b
	}
	bC = base.B2i32(uint32(g) < uint32(f))
	if uint32(g) < uint32(f) {
		goto K
	}
	U = f
L:
	if uint32(l3) < uint32(U) {
		goto b
	}
	a0 = 2
	V = k + f<<(uint(a0)%32)
	W = U << (uint(a0) % 32)
	if W != 0 {
		goto M
	}
N:
	y = l2 + W
	if bC == 0 {
		goto O
	}
	ad = as + aV
	a7 = y
	a8 = V
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = 4
	ba = a8 - a9
	bb = *(*int32)(unsafe.Add(b, uint32(ba)))
	bc = a7 - a9
	bd = *(*int32)(unsafe.Add(b, uint32(bc)))
	be = 24
	ae = int32(uint32(bd) >> (uint(be) % 32))
	af = int32(uint32(bb) >> (uint(be) % 32))
	bE = base.B2i32(uint32(ae) < uint32(af))
	if uint32(ae) < uint32(af) {
		goto Q
	}
	bf = bd
R:
	*(*int32)(unsafe.Add(b, uint32(ad))) = bf
	bg = 2
	ag = bc + bE<<(uint(bg)%32)
	ah = ba + base.B2i32(uint32(af) <= uint32(ae))<<(uint(bg)%32)
	if ah == k {
		goto S
	}
	if l2 != ag {
		ad = ad - 4
		a7 = ag
		a8 = ah
		goto P
	}
S:
	A = l2
	ai = ag
	aj = ah
i:
	bh = ai - A
	if bh == 0 {
		goto b
	}
	base.MemoryCopy(m, aj, A, bh)
b:
	bi = 1
	ak = x<<(uint(bi)%32) | bi
	goto s
T:
	aX = 1
	m.StepsLeft = a - 1
	Fn437(m, k, f, l2, l3, base.I32_clz(f|aX)<<(uint(aX)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto h
r:
	k = l0 + (c-x)<<2
	if S&1 == 0 {
		goto T
	}
	goto h
I:
	aY = 1
	m.StepsLeft = a - 1
	Fn437(m, k+f<<2, g, l2, l3, base.I32_clz(g|aY)<<(uint(aY)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto J
K:
	U = g
	goto L
M:
	if uint32(g) < uint32(f) {
		goto U
	}
	a1 = k
V:
	base.MemoryCopy(m, l2, a1, W)
	goto N
U:
	a1 = V
	goto V
O:
	X = l2
	Y = V
	Z = k
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(Y)))
	a3 = *(*int32)(unsafe.Add(b, uint32(X)))
	a4 = 24
	aa = int32(uint32(a2) >> (uint(a4) % 32))
	ab = int32(uint32(a3) >> (uint(a4) % 32))
	bD = base.B2i32(uint32(aa) < uint32(ab))
	if uint32(aa) < uint32(ab) {
		goto X
	}
	a5 = a3
Y:
	*(*int32)(unsafe.Add(b, uint32(Z))) = a5
	ac = Z + 4
	z = X + base.B2i32(uint32(ab) <= uint32(aa))<<2
	if z == y {
		A = z
		ai = y
		aj = ac
		goto i
	}
	a6 = Y + bD<<2
	if a6 != l0+aV {
		X = z
		Y = a6
		Z = ac
		goto W
	}
	A = z
	ai = y
	aj = ac
	goto i
X:
	a5 = a2
	goto Y
Q:
	bf = bb
	goto R
u:
	bm = 1
	q = P
	r = B + bm
	c = int32(uint32(P)>>(uint(bm)%32)) + c
	goto n
v:
	bn = 1
	m.StepsLeft = a - 1
	Fn437(m, l0, l1, l2, l3, base.I32_clz(l1|bn)<<(uint(bn)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto w
}
func Fn423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn428(m, i, S, l2, l3, aU, aU)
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
	Fn428(m, k, f, l2, l3, base.I32_clz(f|aZ)<<(uint(aZ)%32)^62, 0)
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
	Fn428(m, k+f<<3, g, l2, l3, base.I32_clz(g|a0)<<(uint(a0)%32)^62, 0)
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
	Fn428(m, l0, l1, l2, l3, base.I32_clz(l1|bj)<<(uint(bj)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto w
}
func Fn424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn425(m, i, S, l2, l3, aU, aU)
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
	Fn425(m, k, f, l2, l3, base.I32_clz(f|aZ)<<(uint(aZ)%32)^62, 0)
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
	Fn425(m, k+f<<3, g, l2, l3, base.I32_clz(g|a0)<<(uint(a0)%32)^62, 0)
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
	Fn425(m, l0, l1, l2, l3, base.I32_clz(l1|bj)<<(uint(bj)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto w
}
func Fn425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn425(m, d+E, aU, l2, l3, aH, A+8)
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
	Fn424(m, d, c, l2, l3, 1)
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
func Fn428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn428(m, d+E, aU, l2, l3, aH, A+8)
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
	Fn423(m, d, c, l2, l3, 1)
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
func Fn429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn434(m, i, S, l2, l3, aU, aU)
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
	Fn434(m, k, f, l2, l3, base.I32_clz(f|aZ)<<(uint(aZ)%32)^62, 0)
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
	Fn434(m, k+f<<3, g, l2, l3, base.I32_clz(g|a0)<<(uint(a0)%32)^62, 0)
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
	Fn434(m, l0, l1, l2, l3, base.I32_clz(l1|bj)<<(uint(bj)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto w
}
func Fn430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn433(m, i, S, l2, l3, aU, aU)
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
	Fn433(m, k, f, l2, l3, base.I32_clz(f|aZ)<<(uint(aZ)%32)^62, 0)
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
	Fn433(m, k+f<<3, g, l2, l3, base.I32_clz(g|a0)<<(uint(a0)%32)^62, 0)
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
	Fn433(m, l0, l1, l2, l3, base.I32_clz(l1|bj)<<(uint(bj)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto w
}
func Fn431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn432(m, i, S, l2, l3, aU, aU)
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
	Fn432(m, k, f, l2, l3, base.I32_clz(f|aZ)<<(uint(aZ)%32)^62, 0)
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
	Fn432(m, k+f<<3, g, l2, l3, base.I32_clz(g|a0)<<(uint(a0)%32)^62, 0)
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
	Fn432(m, l0, l1, l2, l3, base.I32_clz(l1|bj)<<(uint(bj)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto w
}
func Fn432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn432(m, d+E, aU, l2, l3, aH, A+8)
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
	Fn431(m, d, c, l2, l3, 1)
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
func Fn433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn433(m, d+E, aU, l2, l3, aH, A+8)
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
	Fn430(m, d, c, l2, l3, 1)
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
func Fn434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn434(m, d+E, aU, l2, l3, aH, A+8)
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
	Fn429(m, d, c, l2, l3, 1)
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
func Fn435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn436(m, i, S, l2, l3, aU, aU)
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
	Fn436(m, k, f, l2, l3, base.I32_clz(f|aZ)<<(uint(aZ)%32)^62, 0)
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
	Fn436(m, k+f<<3, g, l2, l3, base.I32_clz(g|a0)<<(uint(a0)%32)^62, 0)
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
	Fn436(m, l0, l1, l2, l3, base.I32_clz(l1|bj)<<(uint(bj)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto w
}
func Fn436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn436(m, d+E, aU, l2, l3, aH, A+8)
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
	Fn435(m, d, c, l2, l3, 1)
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
func Fn437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eq, ad, ae, d, c, af, aw, ag, x, y, H, ax, ay, er, es, et int32
	var az, aA, aB, eu, aC, bO, ev, bP, bQ, ew, bR, bS, bT, ex, aD, bU int32
	var ey, bV, bW, ez, bX, bY, bZ, u, aE, b0, b1, eA, aF, ah, ai, aG int32
	var I, aH, b2, b3, b4, j, z, J, aI, aJ, eB, b5, b6, aK, eC, b7 int32
	var b8, aL, eD, b9, ca, aM, aN, eE, cb, cc, aO, aj, aP, aQ, cd, ce int32
	var aR, cf, aS, aT, aU, eF, cg, ch, aV, aW, ci, g, cj, ck, eG, K int32
	var aX, cl, cm, A, L, aY, eH, cn, aZ, eI, eJ, eK, co, a0, cp, cq int32
	var a1, a2, cr, eL, cs, ct, a3, ak, al, a4, a5, N, cu, cv, cw, k int32
	var B, O, a6, a7, eM, cx, cy, a8, eN, cz, cA, a9, eO, cB, cC, ba int32
	var bb, eP, cD, cE, bc, am, bd, be, cF, cG, bf, cH, bg, bh, bi, eQ int32
	var cI, cJ, bj, bk, cK, h, eR, cL, an, P, cM, bl, cN, bm, C, Q int32
	var eS, cO, bn, eT, eU, eV, cP, bo, cQ, cR, bp, bq, cS, eW, cT, cU int32
	var br, eX, e, eY, l, cV, eZ, cW, ao, cX, e0, v, D, cY, cZ, e1 int32
	var e2, c0, e3, e4, e5, c1, e6, e7, i, f, n, e8, c2, e9, fa, c3 int32
	var c4, fb, c5, bs, R, bt, bu, fc, c6, c7, S, o, fd, c8, c9, bv int32
	var T, da, U, p, fe, db, dc, dd, V, de, df, W, E, ff, dg, dh int32
	var di, dj, ap, q, fg, dk, dl, fh, dm, bw, X, bx, by, fi, dn, do int32
	var Y, r, fj, dp, dq, bz, Z, dr, aa, s, fk, ds, dt, du, ab, dv int32
	var dw, ac, F, fl, dx, dy, dz, dA, dB, t, bA, bB, dC, dD, bC, dE int32
	var dF, dG, aq, dH, dI, dJ, dK, dL, dM, dN, G, dO, bD, bE, dP, dQ int32
	var bF, dR, dS, dT, ar, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bG, bH int32
	var bI, bJ, bK, bL, d3, d4, d5, bM, bN, fm, d6, d7, d8, d9, as, at int32
	var fn, ea, eb, ec, ed, ee, ef, w, au, eg, eh, ei, av, fo, ej, fp int32
	var ek, el, em int32
	var en, eo, ep, fq int64
	_, _, _, _, _, _, _, _, _ = fc, fd, fe, ff, fi, fj, fk, fl, fn
	eq = m.G0
	ad = eq - 16
	m.G0 = ad
	if uint32(l1) < 33 {
		goto h
	}
	ae = l2 - 4
	d = l0
	c = l1
	af = l4
	aw = l5
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 0 {
		goto i
	}
	ag = int32(uint32(c) >> 3)
	x = d + ag*28
	y = d + ag<<4
	if 64 <= uint32(c) {
		goto j
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = 24
	bU = int32(uint32(ex) >> (uint(aD) % 32))
	ey = *(*int32)(unsafe.Add(a, uint32(y)))
	bV = int32(uint32(ey) >> (uint(aD) % 32))
	bW = base.B2i32(uint32(bU) < uint32(bV))
	ez = *(*int32)(unsafe.Add(a, uint32(x)))
	bX = int32(uint32(ez) >> (uint(aD) % 32))
	if bW^base.B2i32(uint32(bV) < uint32(bX)) != 0 {
		goto k
	}
	bY = y
l:
	if bW^base.B2i32(uint32(bU) < uint32(bX)) != 0 {
		goto m
	}
	bZ = bY
n:
	u = bZ
o:
	aE = af - 1
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = b0
	b1 = int32(uint32(u-d) >> 2)
	if aw != 0 {
		goto p
	}
q:
	if uint32(l3) < uint32(c) {
		goto c
	}
	aF = c << 2
	ah = l2 + aF
	ai = d
	aG = ah
	I = b1
	aH = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = I - 3
	if uint32(b2) <= uint32(I) {
		goto s
	}
	b3 = 0
t:
	b4 = d + b3<<2
	if uint32(ai) < uint32(b4) {
		goto u
	}
	aj = ai
	aP = aG
	aQ = aH
v:
	cd = d + I<<2
	if uint32(aj) < uint32(cd) {
		goto w
	}
	aW = aj
	ci = aP
	g = aQ
x:
	if c != I {
		goto y
	}
	K = g << 2
	if K != 0 {
		goto z
	}
A:
	aX = c - g
	if c == g {
		goto d
	}
	cl = aX & 3
	cm = 0
	if uint32(g-c) <= 4294967292 {
		goto B
	}
	cp = cm
C:
	cq = cp << 2
	a1 = ae + (aF - cq)
	a2 = d + cq + K
	cr = cl
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = eL
	cs = 4
	ct = cr - 1
	if ct != 0 {
		a1 = a1 - cs
		a2 = a2 + cs
		cr = ct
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
	Fn437(m, d+K, aX, l2, l3, aE, ad+12)
	a = m.M
	b = m.StepsLeft
	if 33 <= uint32(g) {
		c = g
		af = aE
		goto b
	}
	i = g
	f = d
f:
	if uint32(i) < 2 {
		goto a
	}
	n = int32(uint32(i) >> 1)
	if uint32(i) <= 15 {
		goto F
	}
	dz = 2
	dA = l2 + i<<(uint(dz)%32)
	m.StepsLeft = b - 1
	Fn439(m, f, l2, dA)
	a = m.M
	b = m.StepsLeft
	dB = n << (uint(dz) % 32)
	m.StepsLeft = b - 1
	Fn439(m, f+dB, l2+dB, dA+32)
	a = m.M
	b = m.StepsLeft
	t = 8
g:
	if uint32(t) < uint32(n) {
		goto G
	}
H:
	dN = n << 2
	G = l2 + dN
	dO = i - n
	if uint32(t) < uint32(dO) {
		goto I
	}
J:
	d0 = 4
	d1 = i<<2 - d0
	d2 = n
	bG = l2
	bH = G - d0
	bI = l2 + d1
	bJ = d1 + f
	bK = G
	bL = f
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bG)))
	d5 = 24
	bM = int32(uint32(d3) >> (uint(d5) % 32))
	bN = int32(uint32(d4) >> (uint(d5) % 32))
	fm = base.B2i32(uint32(bM) < uint32(bN))
	if uint32(bM) < uint32(bN) {
		goto L
	}
	d6 = d4
M:
	*(*int32)(unsafe.Add(a, uint32(bL))) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bI)))
	d9 = 24
	as = int32(uint32(d8) >> (uint(d9) % 32))
	at = int32(uint32(d7) >> (uint(d9) % 32))
	fn = base.B2i32(uint32(as) < uint32(at))
	if uint32(as) < uint32(at) {
		goto N
	}
	ea = d8
O:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ea
	if uint32(as) < uint32(at) {
		goto P
	}
	eb = 0
Q:
	ec = bH + eb
	if uint32(at) <= uint32(as) {
		goto R
	}
	ed = 0
S:
	ee = bI + ed
	ef = 2
	w = bG + base.B2i32(uint32(bN) <= uint32(bM))<<(uint(ef)%32)
	au = bK + fm<<(uint(ef)%32)
	eg = 4
	eh = bL + eg
	ei = d2 - 1
	if ei != 0 {
		d2 = ei
		bG = w
		bH = ec
		bI = ee
		bJ = bJ - eg
		bK = au
		bL = eh
		goto K
	}
	av = ec + 4
	if i&1 != 0 {
		goto T
	}
	el = au
	em = w
U:
	if base.B2i32(em == av)&base.B2i32(el == ee+4) != 0 {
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
	m.G0 = ad + 16
	m.StepsLeft = b
	return
h:
	i = l1
	f = l0
	goto f
c:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	eY = m.G0
	l = eY - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 25338864
	cV = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(cV)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 25335920
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	eZ = m.G0
	cW = 16
	ao = eZ - cW
	m.G0 = ao
	cX = l + 20
	fq = *(*int64)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = cX
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = fq
	e0 = m.G0
	v = e0 - cW
	m.G0 = v
	D = ao + 4
	cY = *(*int32)(unsafe.Add(a, uint32(D)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if cZ&cV != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = D
	e5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+8)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+9)))
	m.StepsLeft = b - 1
	Fn535(m, v, 25335264, e5, e6, e7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	br = 25335936
	eX = m.G0
	e = eX - 32
	m.G0 = e
	if uint32(h) <= uint32(c) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	eo = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | eo
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | eo
	m.StepsLeft = b - 1
	Fn197(m, 8389200, e+16, br)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn418(m, d, c, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	if 8 <= uint32(ag) {
		goto Y
	}
	az = d
	aA = y
	aB = x
Z:
	eu = *(*int32)(unsafe.Add(a, uint32(az)))
	aC = 24
	bO = int32(uint32(eu) >> (uint(aC) % 32))
	ev = *(*int32)(unsafe.Add(a, uint32(aA)))
	bP = int32(uint32(ev) >> (uint(aC) % 32))
	bQ = base.B2i32(uint32(bO) < uint32(bP))
	ew = *(*int32)(unsafe.Add(a, uint32(aB)))
	bR = int32(uint32(ew) >> (uint(aC) % 32))
	if bQ^base.B2i32(uint32(bP) < uint32(bR)) != 0 {
		goto aa
	}
	bS = aA
ab:
	if bQ^base.B2i32(uint32(bO) < uint32(bR)) != 0 {
		goto ac
	}
	bT = bS
ad:
	u = bT
	goto o
Y:
	H = int32(uint32(ag) >> 3)
	ax = H << 4
	ay = H * 28
	m.StepsLeft = b - 1
	er = Fn438(m, d, d+ax, d+ay, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	es = Fn438(m, y, y+ax, y+ay, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	et = Fn438(m, x, x+ax, x+ay, H)
	a = m.M
	b = m.StepsLeft
	az = er
	aA = es
	aB = et
	goto Z
aa:
	bS = aB
	goto ab
ac:
	bT = az
	goto ad
k:
	bY = x
	goto l
m:
	bZ = d
	goto n
e:
	if uint32(l3) < uint32(c) {
		goto c
	}
	a3 = c << 2
	ak = l2 + a3
	al = d
	a4 = ak
	a5 = 0
	N = b1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = N - 3
	if uint32(cu) <= uint32(N) {
		goto af
	}
	cv = 0
ag:
	cw = d + cv<<2
	if uint32(al) < uint32(cw) {
		goto ah
	}
	am = al
	bd = a4
	be = a5
ai:
	cF = d + N<<2
	if uint32(am) < uint32(cF) {
		goto aj
	}
	bk = am
	cK = bd
	h = be
ak:
	if c != N {
		goto al
	}
	an = h << 2
	if an != 0 {
		goto am
	}
an:
	if c == h {
		goto a
	}
	P = c - h
	cM = P & 3
	bl = d + an
	cN = 0
	if uint32(h-c) <= 4294967292 {
		goto ao
	}
	cQ = cN
ap:
	cR = cQ << 2
	bp = ae - cR + a3
	bq = d + cR + an
	cS = cM
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = eW
	cT = 4
	cU = cS - 1
	if cU != 0 {
		bp = bp - cT
		bq = bq + cT
		cS = cU
		goto aq
	}
ar:
	if uint32(h) <= uint32(c) {
		goto as
	}
	goto W
p:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+3)))
	if uint32(int32(uint32(b0)>>24)) <= uint32(eA) {
		goto e
	}
	goto q
s:
	b3 = b2
	goto t
u:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	z = ai
	J = aG
	aI = aH
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	eB = base.B2i32(uint32(int32(uint32(aJ)>>24)) < uint32(j))
	if uint32(int32(uint32(aJ)>>24)) < uint32(j) {
		goto au
	}
	b5 = J - 4
av:
	*(*int32)(unsafe.Add(a, uint32(aI<<2+b5))) = aJ
	b6 = aI + eB
	aK = *(*int32)(unsafe.Add(a, uint32(z+4)))
	eC = base.B2i32(uint32(int32(uint32(aK)>>24)) < uint32(j))
	if uint32(int32(uint32(aK)>>24)) < uint32(j) {
		goto aw
	}
	b7 = J - 8
ax:
	*(*int32)(unsafe.Add(a, uint32(b6<<2+b7))) = aK
	b8 = b6 + eC
	aL = *(*int32)(unsafe.Add(a, uint32(z+8)))
	eD = base.B2i32(uint32(int32(uint32(aL)>>24)) < uint32(j))
	if uint32(int32(uint32(aL)>>24)) < uint32(j) {
		goto ay
	}
	b9 = J - 12
az:
	*(*int32)(unsafe.Add(a, uint32(b8<<2+b9))) = aL
	ca = b8 + eD
	aM = J - 16
	aN = *(*int32)(unsafe.Add(a, uint32(z+12)))
	eE = base.B2i32(uint32(int32(uint32(aN)>>24)) < uint32(j))
	if uint32(int32(uint32(aN)>>24)) < uint32(j) {
		goto aA
	}
	cb = aM
aB:
	*(*int32)(unsafe.Add(a, uint32(ca<<2+cb))) = aN
	cc = ca + eE
	aO = z + 16
	if uint32(aO) < uint32(b4) {
		z = aO
		J = aM
		aI = cc
		goto at
	}
	aj = aO
	aP = aM
	aQ = cc
	goto v
au:
	b5 = l2
	goto av
aw:
	b7 = l2
	goto ax
ay:
	b9 = l2
	goto az
aA:
	cb = l2
	goto aB
w:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	aR = aj
	cf = aP
	aS = aQ
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = cf - 4
	aU = *(*int32)(unsafe.Add(a, uint32(aR)))
	eF = base.B2i32(uint32(int32(uint32(aU)>>24)) < uint32(ce))
	if uint32(int32(uint32(aU)>>24)) < uint32(ce) {
		goto aD
	}
	cg = aT
aE:
	*(*int32)(unsafe.Add(a, uint32(aS<<2+cg))) = aU
	ch = aS + eF
	aV = aR + 4
	if uint32(aV) < uint32(cd) {
		aR = aV
		cf = aT
		aS = ch
		goto aC
	}
	aW = aV
	ci = aT
	g = ch
	goto x
aD:
	cg = l2
	goto aE
y:
	cj = 4
	ck = ci - cj
	eG = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(ck+g<<2))) = eG
	ai = aW + cj
	aG = ck
	I = c
	aH = g
	goto r
z:
	base.MemoryCopy(m, d, l2, K)
	goto A
B:
	A = d + K
	L = cm
	aY = ae + aF
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(A))) = eH
	cn = 4
	aZ = 2
	eI = *(*int32)(unsafe.Add(a, uint32(ah+(L^1073741822)<<(uint(aZ)%32))))
	*(*int32)(unsafe.Add(a, uint32(A+cn))) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(ah+(L^1073741821)<<(uint(aZ)%32))))
	*(*int32)(unsafe.Add(a, uint32(A+8))) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(ah+(L^1073741820)<<(uint(aZ)%32))))
	*(*int32)(unsafe.Add(a, uint32(A+12))) = eK
	co = 16
	a0 = L + cn
	if aX&-4 != a0 {
		A = A + co
		L = a0
		aY = aY - co
		goto aF
	}
	if cl == 0 {
		goto d
	}
	cp = a0
	goto C
af:
	cv = cu
	goto ag
ah:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	B = al
	O = a4
	a6 = a5
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	eM = base.B2i32(uint32(int32(uint32(a7)>>24)) <= uint32(k))
	if uint32(int32(uint32(a7)>>24)) <= uint32(k) {
		goto aH
	}
	cx = O - 4
aI:
	*(*int32)(unsafe.Add(a, uint32(a6<<2+cx))) = a7
	cy = a6 + eM
	a8 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	eN = base.B2i32(uint32(int32(uint32(a8)>>24)) <= uint32(k))
	if uint32(int32(uint32(a8)>>24)) <= uint32(k) {
		goto aJ
	}
	cz = O - 8
aK:
	*(*int32)(unsafe.Add(a, uint32(cy<<2+cz))) = a8
	cA = cy + eN
	a9 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	eO = base.B2i32(uint32(int32(uint32(a9)>>24)) <= uint32(k))
	if uint32(int32(uint32(a9)>>24)) <= uint32(k) {
		goto aL
	}
	cB = O - 12
aM:
	*(*int32)(unsafe.Add(a, uint32(cA<<2+cB))) = a9
	cC = cA + eO
	ba = O - 16
	bb = *(*int32)(unsafe.Add(a, uint32(B+12)))
	eP = base.B2i32(uint32(int32(uint32(bb)>>24)) <= uint32(k))
	if uint32(int32(uint32(bb)>>24)) <= uint32(k) {
		goto aN
	}
	cD = ba
aO:
	*(*int32)(unsafe.Add(a, uint32(cC<<2+cD))) = bb
	cE = cC + eP
	bc = B + 16
	if uint32(bc) < uint32(cw) {
		B = bc
		O = ba
		a6 = cE
		goto aG
	}
	am = bc
	bd = ba
	be = cE
	goto ai
aH:
	cx = l2
	goto aI
aJ:
	cz = l2
	goto aK
aL:
	cB = l2
	goto aM
aN:
	cD = l2
	goto aO
aj:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	bf = am
	cH = bd
	bg = be
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = cH - 4
	bi = *(*int32)(unsafe.Add(a, uint32(bf)))
	eQ = base.B2i32(uint32(int32(uint32(bi)>>24)) <= uint32(cG))
	if uint32(int32(uint32(bi)>>24)) <= uint32(cG) {
		goto aQ
	}
	cI = bh
aR:
	*(*int32)(unsafe.Add(a, uint32(bg<<2+cI))) = bi
	cJ = bg + eQ
	bj = bf + 4
	if uint32(bj) < uint32(cF) {
		bf = bj
		cH = bh
		bg = cJ
		goto aP
	}
	bk = bj
	cK = bh
	h = cJ
	goto ak
aQ:
	cI = l2
	goto aR
al:
	eR = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(l2+h<<2))) = eR
	cL = 4
	al = bk + cL
	a4 = cK - cL
	a5 = h + 1
	N = c
	goto ae
am:
	base.MemoryCopy(m, d, l2, an)
	goto an
ao:
	bm = ae + a3
	C = bl
	Q = cN
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(C))) = eS
	cO = 4
	bn = 2
	eT = *(*int32)(unsafe.Add(a, uint32(ak+(Q^1073741822)<<(uint(bn)%32))))
	*(*int32)(unsafe.Add(a, uint32(C+cO))) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(ak+(Q^1073741821)<<(uint(bn)%32))))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(ak+(Q^1073741820)<<(uint(bn)%32))))
	*(*int32)(unsafe.Add(a, uint32(C+12))) = eV
	cP = 16
	bo = Q + cO
	if P&-4 != bo {
		bm = bm - cP
		C = C + cP
		Q = bo
		goto aS
	}
	if cM == 0 {
		goto ar
	}
	cQ = bo
	goto ap
as:
	if uint32(P) < 33 {
		i = P
		f = bl
		goto f
	}
	d = bl
	c = P
	af = aE
	aw = 0
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ep = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | ep
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | ep
	m.StepsLeft = b - 1
	Fn197(m, 8389257, e+16, br)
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
	en = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | en
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | en
	m.StepsLeft = b - 1
	Fn197(m, 8389105, e+16, br)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	e1 = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = int32(uint32(cZ) >> 1)
	*(*int32)(unsafe.Add(a, uint32(v))) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+8)))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+9)))
	m.StepsLeft = b - 1
	Fn535(m, v, 25335236, e2, e3, e4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if uint32(i) <= 7 {
		goto aU
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c3 = 24
	c4 = int32(uint32(fa) >> (uint(c3) % 32))
	fb = *(*int32)(unsafe.Add(a, uint32(f)))
	c5 = int32(uint32(fb) >> (uint(c3) % 32))
	bs = f + base.B2i32(uint32(c5) <= uint32(c4))<<2
	R = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	fc = base.B2i32(uint32(bt) < uint32(bu))
	if uint32(bt) < uint32(bu) {
		goto aV
	}
	c6 = 12
aW:
	c7 = f + c6
	S = *(*int32)(unsafe.Add(a, uint32(c7)))
	o = 24
	fd = base.B2i32(uint32(int32(uint32(S)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))))
	if uint32(int32(uint32(S)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))) {
		goto aX
	}
	c8 = S
aY:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = c8
	if uint32(bt) < uint32(bu) {
		goto aZ
	}
	c9 = 8
a0:
	bv = f + c9
	T = *(*int32)(unsafe.Add(a, uint32(bv)))
	da = f + base.B2i32(uint32(c4) < uint32(c5))<<2
	U = *(*int32)(unsafe.Add(a, uint32(da)))
	p = 24
	fe = base.B2i32(uint32(int32(uint32(T)>>(uint(p)%32))) < uint32(int32(uint32(U)>>(uint(p)%32))))
	if uint32(int32(uint32(T)>>(uint(p)%32))) < uint32(int32(uint32(U)>>(uint(p)%32))) {
		goto a1
	}
	db = U
a2:
	*(*int32)(unsafe.Add(a, uint32(l2))) = db
	if uint32(int32(uint32(S)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))) {
		goto a3
	}
	dc = bs
a4:
	if uint32(int32(uint32(T)>>(uint(p)%32))) < uint32(int32(uint32(U)>>(uint(p)%32))) {
		goto a5
	}
	dd = dc
a6:
	V = *(*int32)(unsafe.Add(a, uint32(dd)))
	if uint32(int32(uint32(T)>>(uint(p)%32))) < uint32(int32(uint32(U)>>(uint(p)%32))) {
		goto a7
	}
	de = bv
a8:
	if uint32(int32(uint32(S)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))) {
		goto a9
	}
	df = de
ba:
	W = *(*int32)(unsafe.Add(a, uint32(df)))
	E = 24
	ff = base.B2i32(uint32(int32(uint32(W)>>(uint(E)%32))) < uint32(int32(uint32(V)>>(uint(E)%32))))
	if uint32(int32(uint32(W)>>(uint(E)%32))) < uint32(int32(uint32(V)>>(uint(E)%32))) {
		goto bb
	}
	dg = W
bc:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = dg
	if uint32(int32(uint32(W)>>(uint(E)%32))) < uint32(int32(uint32(V)>>(uint(E)%32))) {
		goto bd
	}
	dh = V
be:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dh
	di = 2
	dj = n << (uint(di) % 32)
	ap = l2 + dj
	q = dj + f
	fg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dk = 24
	dl = int32(uint32(fg) >> (uint(dk) % 32))
	fh = *(*int32)(unsafe.Add(a, uint32(q)))
	dm = int32(uint32(fh) >> (uint(dk) % 32))
	bw = q + base.B2i32(uint32(dm) <= uint32(dl))<<(uint(di)%32)
	X = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+15)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(q)+11)))
	fi = base.B2i32(uint32(bx) < uint32(by))
	if uint32(bx) < uint32(by) {
		goto bf
	}
	dn = 12
bg:
	do = q + dn
	Y = *(*int32)(unsafe.Add(a, uint32(do)))
	r = 24
	fj = base.B2i32(uint32(int32(uint32(Y)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))))
	if uint32(int32(uint32(Y)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))) {
		goto bh
	}
	dp = Y
bi:
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = dp
	if uint32(bx) < uint32(by) {
		goto bj
	}
	dq = 8
bk:
	bz = q + dq
	Z = *(*int32)(unsafe.Add(a, uint32(bz)))
	dr = q + base.B2i32(uint32(dl) < uint32(dm))<<2
	aa = *(*int32)(unsafe.Add(a, uint32(dr)))
	s = 24
	fk = base.B2i32(uint32(int32(uint32(Z)>>(uint(s)%32))) < uint32(int32(uint32(aa)>>(uint(s)%32))))
	if uint32(int32(uint32(Z)>>(uint(s)%32))) < uint32(int32(uint32(aa)>>(uint(s)%32))) {
		goto bl
	}
	ds = aa
bm:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ds
	if uint32(int32(uint32(Z)>>(uint(s)%32))) < uint32(int32(uint32(aa)>>(uint(s)%32))) {
		goto bn
	}
	dt = bz
bo:
	if uint32(int32(uint32(Y)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))) {
		goto bp
	}
	du = dt
bq:
	ab = *(*int32)(unsafe.Add(a, uint32(du)))
	if uint32(int32(uint32(Y)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))) {
		goto br
	}
	dv = bw
bs:
	if uint32(int32(uint32(Z)>>(uint(s)%32))) < uint32(int32(uint32(aa)>>(uint(s)%32))) {
		goto bt
	}
	dw = dv
bu:
	ac = *(*int32)(unsafe.Add(a, uint32(dw)))
	F = 24
	fl = base.B2i32(uint32(int32(uint32(ab)>>(uint(F)%32))) < uint32(int32(uint32(ac)>>(uint(F)%32))))
	if uint32(int32(uint32(ab)>>(uint(F)%32))) < uint32(int32(uint32(ac)>>(uint(F)%32))) {
		goto bv
	}
	dx = ac
bw:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = dx
	if uint32(int32(uint32(ab)>>(uint(F)%32))) < uint32(int32(uint32(ac)>>(uint(F)%32))) {
		goto bx
	}
	dy = ab
by:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = dy
	t = 4
	goto g
aU:
	e8 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = e8
	c2 = n << 2
	e9 = *(*int32)(unsafe.Add(a, uint32(c2+f)))
	*(*int32)(unsafe.Add(a, uint32(l2+c2))) = e9
	t = 1
	goto g
aV:
	c6 = 8
	goto aW
aX:
	c8 = R
	goto aY
aZ:
	c9 = 12
	goto a0
a1:
	db = T
	goto a2
a3:
	dc = bv
	goto a4
a5:
	dd = da
	goto a6
a7:
	de = bs
	goto a8
a9:
	df = c7
	goto ba
bb:
	dg = V
	goto bc
bd:
	dh = W
	goto be
bf:
	dn = 8
	goto bg
bh:
	dp = X
	goto bi
bj:
	dq = 12
	goto bk
bl:
	ds = Z
	goto bm
bn:
	dt = bw
	goto bo
bp:
	du = do
	goto bq
br:
	dv = bz
	goto bs
bt:
	dw = dr
	goto bu
bv:
	dx = ab
	goto bw
bx:
	dy = ac
	goto by
G:
	bA = t << 2
	bB = t
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = bB << 2
	dD = l2 + dC
	bC = *(*int32)(unsafe.Add(a, uint32(dC+f)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bC
	dE = 24
	dF = int32(uint32(bC) >> (uint(dE) % 32))
	dG = *(*int32)(unsafe.Add(a, uint32(dD-4)))
	if uint32(dF) < uint32(int32(uint32(dG)>>(uint(dE)%32))) {
		goto bA
	}
bB:
	dM = bB + 1
	if dM != n {
		bA = bA + 4
		bB = dM
		goto bz
	}
	goto H
bA:
	aq = bA
	dH = dG
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = l2 + aq
	*(*int32)(unsafe.Add(a, uint32(dI))) = dH
	if aq == 4 {
		dL = l2
		goto bD
	}
	dJ = aq - 4
	dK = *(*int32)(unsafe.Add(a, uint32(dI-8)))
	if uint32(dF) < uint32(int32(uint32(dK)>>24)) {
		aq = dJ
		dH = dK
		goto bC
	}
	dL = l2 + dJ
bD:
	*(*int32)(unsafe.Add(a, uint32(dL))) = bC
	goto bB
I:
	bD = t << 2
	bE = t
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = bE << 2
	dQ = G + dP
	bF = *(*int32)(unsafe.Add(a, uint32(dP+(dN+f))))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bF
	dR = 24
	dS = int32(uint32(bF) >> (uint(dR) % 32))
	dT = *(*int32)(unsafe.Add(a, uint32(dQ-4)))
	if uint32(dS) < uint32(int32(uint32(dT)>>(uint(dR)%32))) {
		goto bF
	}
bG:
	dZ = bE + 1
	if dZ != dO {
		bD = bD + 4
		bE = dZ
		goto bE
	}
	goto J
bF:
	ar = bD
	dU = dT
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = ar + G
	*(*int32)(unsafe.Add(a, uint32(dV))) = dU
	if ar == 4 {
		dY = G
		goto bI
	}
	dW = ar - 4
	dX = *(*int32)(unsafe.Add(a, uint32(dV-8)))
	if uint32(dS) < uint32(int32(uint32(dX)>>24)) {
		ar = dW
		dU = dX
		goto bH
	}
	dY = dW + G
bI:
	*(*int32)(unsafe.Add(a, uint32(dY))) = bF
	goto bG
L:
	d6 = d3
	goto M
N:
	ea = d7
	goto O
P:
	eb = -4
	goto Q
R:
	ed = -4
	goto S
T:
	fo = base.B2i32(uint32(w) < uint32(av))
	if uint32(w) < uint32(av) {
		goto bJ
	}
	ej = au
bK:
	fp = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = fp
	ek = 2
	el = au + base.B2i32(uint32(av) <= uint32(w))<<(uint(ek)%32)
	em = w + fo<<(uint(ek)%32)
	goto U
bJ:
	ej = w
	goto bK
}
func Fn446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var am, bs, i, l, an, ao, ap, aq, ar, n, as, at, q, r, c, bt int32
	var au, h, d, C, av, bu, aw, D, E, F, ax, ay, az, aA, aB, G int32
	var H, aC, aD, aE, aF, e, s, aG, I, aH, o, J, t, bv, bw, aI int32
	var aJ, bx, aK, by, aL, K, L, u, N, aM, aN, bz, aO, bA, j, aP int32
	var aQ, aR, O, aS, aT, v, aU, P, Q, aV, p, R, w, bB, S, T int32
	var f, g, x, aW, k, aX, aY, aZ, bC, U, a0, V, W, a1, y, X int32
	var Y, Z, a2, a3, a4, aa, ab, bD, a5, ac, z, a6, ad, a7, a8, a9 int32
	var ba, bb, bc, bd, be, ae, af, bE, bf, bg, ag, ah, A, ai, aj, bh int32
	var bi, ak, bj, bk, bl, B, al, bm, bn int32
	var bo, bp, bq, br int64
	_ = bt
	am = 0
	bs = m.G0
	i = bs - 336
	m.G0 = i
	bo = 4611686018427387904
	bp = base.I64_extend_i32_u(l1)
	bq = base.I64_div_u_s(bo, bp)
	if 4097 <= uint32(l1) {
		goto j
	}
	ap = 64
	aq = l1 - int32(uint32(l1)>>1)
	if uint32(ap) <= uint32(aq) {
		goto k
	}
	ar = aq
l:
	n = ar
m:
	br = base.I64_extend_i32_u(base.B2i32(bq*bp != bo)) + bq
	as = l0 - 4
	at = l0 + 8
	q = 1
	r = am
	c = am
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = base.B2i32(uint32(c) < uint32(l1))
	if uint32(c) < uint32(l1) {
		goto o
	}
	P = 1
	Q = 0
p:
	if uint32(r) < 2 {
		bk = q
		bl = r
		goto c
	}
	aV = c << 2
	p = q
	R = r
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = R - 1
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(w+(i+270)))))
	if uint32(bB) < uint32(Q) {
		bk = p
		bl = R
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(i+4+w<<2)))
	T = 1
	f = int32(uint32(S) >> (uint(T) % 32))
	g = int32(uint32(p) >> (uint(T) % 32))
	x = f + g
	aW = 0
	if base.B2i32(uint32(x) <= uint32(l3))&base.B2i32((S|p)&T == aW) == aW {
		goto r
	}
	ak = x << 1
s:
	bj = 1
	if uint32(bj) < uint32(w) {
		p = ak
		R = w
		goto q
	}
	B = bj
	al = ak
t:
	*(*uint8)(unsafe.Add(b, uint32(i+270+B))) = uint8(Q)
	*(*int32)(unsafe.Add(b, uint32(i+4+B<<2))) = al
	if uint32(c) < uint32(l1) {
		goto u
	}
	if al&1 == 0 {
		goto v
	}
w:
	m.G0 = i + 336
	m.StepsLeft = a
	return
j:
	l = 1
	an = base.I32_clz(l1|l) ^ 31
	ao = int32(uint32(an)>>(uint(l)%32)) + an&l
	n = int32(uint32(int32(int64(l<<(uint(ao)%32))+int64(int32(uint32(l1)>>(uint(ao)%32))))) >> (uint(l) % 32))
	goto m
k:
	ar = ap
	goto l
o:
	au = c << 2
	h = l0 + au
	d = l1 - c
	if uint32(d) < uint32(n) {
		goto d
	}
	if uint32(d) < 2 {
		goto x
	}
	C = *(*int32)(unsafe.Add(b, uint32(h)+4))
	av = 24
	bu = *(*int32)(unsafe.Add(b, uint32(h)))
	aw = base.B2i32(uint32(int32(uint32(C)>>(uint(av)%32))) < uint32(int32(uint32(bu)>>(uint(av)%32))))
	if aw == 0 {
		goto y
	}
	if d == 2 {
		goto z
	}
	aB = 2
	G = aB
	H = at + c<<(uint(aB)%32)
	aC = C
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = 24
	aE = *(*int32)(unsafe.Add(b, uint32(H)))
	if uint32(int32(uint32(aC)>>(uint(aD)%32))) <= uint32(int32(uint32(aE)>>(uint(aD)%32))) {
		e = G
		goto e
	}
	aF = G + 1
	if d != aF {
		G = aF
		H = H + 4
		aC = aE
		goto A
	}
B:
	e = d
e:
	if uint32(e) < uint32(n) {
		goto d
	}
	if aw == 0 {
		j = e
		goto a
	}
	s = int32(uint32(e) >> 1)
	if s == 0 {
		j = e
		goto a
	}
	aG = e << 2
	I = h + aG
	aH = 0
	if s == 1 {
		L = e
		u = aH
		N = I
		goto f
	}
	o = h
	J = aH
	t = as + (aG + au)
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = *(*int32)(unsafe.Add(b, uint32(t)))
	bw = *(*int32)(unsafe.Add(b, uint32(o)))
	*(*int32)(unsafe.Add(b, uint32(t))) = bw
	*(*int32)(unsafe.Add(b, uint32(o))) = bv
	aI = 2
	aJ = I + (J^1073741822)<<(uint(aI)%32)
	bx = *(*int32)(unsafe.Add(b, uint32(aJ)))
	aK = o + 4
	by = *(*int32)(unsafe.Add(b, uint32(aK)))
	*(*int32)(unsafe.Add(b, uint32(aJ))) = by
	*(*int32)(unsafe.Add(b, uint32(aK))) = bx
	aL = 8
	K = J + aI
	if s&2147483646 != K {
		o = o + aL
		J = K
		t = t - aL
		goto C
	}
	if s&1 == 0 {
		j = e
		goto a
	}
	L = e
	u = K
	N = I
f:
	aM = 2
	aN = h + u<<(uint(aM)%32)
	bz = *(*int32)(unsafe.Add(b, uint32(aN)))
	aO = N + (u^-1)<<(uint(aM)%32)
	bA = *(*int32)(unsafe.Add(b, uint32(aO)))
	*(*int32)(unsafe.Add(b, uint32(aN))) = bA
	*(*int32)(unsafe.Add(b, uint32(aO))) = bz
	j = L
a:
	aP = 1
	v = j<<(uint(aP)%32) | aP
g:
	aU = 1
	P = v
	Q = base.I32_wrap_i64(base.I64_clz(br*base.I64_extend_i32_u(c<<1+int32(uint32(v)>>(uint(aU)%32))) ^ (base.I64_extend_i32_u(c-int32(uint32(q)>>(uint(aU)%32)))+base.I64_extend_i32_u(c))*br))
	goto p
d:
	if uint32(d) < uint32(n) {
		goto D
	}
	aQ = n
E:
	if l4 == 0 {
		v = aQ << 1
		goto g
	}
	aR = 32
	if uint32(aR) <= uint32(d) {
		goto F
	}
	O = d
G:
	aS = 0
	m.StepsLeft = a - 1
	Fn447(m, h, O, l2, l3, aS, aS)
	b = m.M
	a = m.StepsLeft
	aT = 1
	v = O<<(uint(aT)%32) | aT
	goto g
x:
	j = d
	goto a
z:
	L = 2
	u = 0
	N = h + 8
	goto f
y:
	D = 2
	if d == D {
		j = D
		goto a
	}
	E = D
	F = at + c<<2
	ax = C
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = 24
	az = *(*int32)(unsafe.Add(b, uint32(F)))
	if uint32(int32(uint32(az)>>(uint(ay)%32))) < uint32(int32(uint32(ax)>>(uint(ay)%32))) {
		e = E
		goto e
	}
	aA = E + 1
	if d != aA {
		E = aA
		F = F + 4
		ax = az
		goto H
	}
	goto B
D:
	aQ = d
	goto E
F:
	O = aR
	goto G
c:
	B = bl
	al = bk
	goto t
h:
	if p&1 == 0 {
		goto I
	}
J:
	aZ = 0
	if base.B2i32(g == aZ)|base.B2i32(f == aZ) != 0 {
		goto b
	}
	bC = base.B2i32(uint32(g) < uint32(f))
	if uint32(g) < uint32(f) {
		goto K
	}
	U = f
L:
	if uint32(l3) < uint32(U) {
		goto b
	}
	a0 = 2
	V = k + f<<(uint(a0)%32)
	W = U << (uint(a0) % 32)
	if W != 0 {
		goto M
	}
N:
	y = l2 + W
	if bC == 0 {
		goto O
	}
	ad = as + aV
	a7 = y
	a8 = V
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = 4
	ba = a8 - a9
	bb = *(*int32)(unsafe.Add(b, uint32(ba)))
	bc = a7 - a9
	bd = *(*int32)(unsafe.Add(b, uint32(bc)))
	be = 24
	ae = int32(uint32(bd) >> (uint(be) % 32))
	af = int32(uint32(bb) >> (uint(be) % 32))
	bE = base.B2i32(uint32(ae) < uint32(af))
	if uint32(ae) < uint32(af) {
		goto Q
	}
	bf = bd
R:
	*(*int32)(unsafe.Add(b, uint32(ad))) = bf
	bg = 2
	ag = bc + bE<<(uint(bg)%32)
	ah = ba + base.B2i32(uint32(af) <= uint32(ae))<<(uint(bg)%32)
	if ah == k {
		goto S
	}
	if l2 != ag {
		ad = ad - 4
		a7 = ag
		a8 = ah
		goto P
	}
S:
	A = l2
	ai = ag
	aj = ah
i:
	bh = ai - A
	if bh == 0 {
		goto b
	}
	base.MemoryCopy(m, aj, A, bh)
b:
	bi = 1
	ak = x<<(uint(bi)%32) | bi
	goto s
T:
	aX = 1
	m.StepsLeft = a - 1
	Fn447(m, k, f, l2, l3, base.I32_clz(f|aX)<<(uint(aX)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto h
r:
	k = l0 + (c-x)<<2
	if S&1 == 0 {
		goto T
	}
	goto h
I:
	aY = 1
	m.StepsLeft = a - 1
	Fn447(m, k+f<<2, g, l2, l3, base.I32_clz(g|aY)<<(uint(aY)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto J
K:
	U = g
	goto L
M:
	if uint32(g) < uint32(f) {
		goto U
	}
	a1 = k
V:
	base.MemoryCopy(m, l2, a1, W)
	goto N
U:
	a1 = V
	goto V
O:
	X = l2
	Y = V
	Z = k
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(Y)))
	a3 = *(*int32)(unsafe.Add(b, uint32(X)))
	a4 = 24
	aa = int32(uint32(a2) >> (uint(a4) % 32))
	ab = int32(uint32(a3) >> (uint(a4) % 32))
	bD = base.B2i32(uint32(aa) < uint32(ab))
	if uint32(aa) < uint32(ab) {
		goto X
	}
	a5 = a3
Y:
	*(*int32)(unsafe.Add(b, uint32(Z))) = a5
	ac = Z + 4
	z = X + base.B2i32(uint32(ab) <= uint32(aa))<<2
	if z == y {
		A = z
		ai = y
		aj = ac
		goto i
	}
	a6 = Y + bD<<2
	if a6 != l0+aV {
		X = z
		Y = a6
		Z = ac
		goto W
	}
	A = z
	ai = y
	aj = ac
	goto i
X:
	a5 = a2
	goto Y
Q:
	bf = bb
	goto R
u:
	bm = 1
	q = P
	r = B + bm
	c = int32(uint32(P)>>(uint(bm)%32)) + c
	goto n
v:
	bn = 1
	m.StepsLeft = a - 1
	Fn447(m, l0, l1, l2, l3, base.I32_clz(l1|bn)<<(uint(bn)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto w
}
func Fn447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eq, ad, ae, d, c, af, aw, ag, x, y, H, ax, ay, er, es, et int32
	var az, aA, aB, eu, aC, bO, ev, bP, bQ, ew, bR, bS, bT, ex, aD, bU int32
	var ey, bV, bW, ez, bX, bY, bZ, u, aE, b0, b1, eA, aF, ah, ai, aG int32
	var I, aH, b2, b3, b4, j, z, J, aI, aJ, eB, b5, b6, aK, eC, b7 int32
	var b8, aL, eD, b9, ca, aM, aN, eE, cb, cc, aO, aj, aP, aQ, cd, ce int32
	var aR, cf, aS, aT, aU, eF, cg, ch, aV, aW, ci, g, cj, ck, eG, K int32
	var aX, cl, cm, A, L, aY, eH, cn, aZ, eI, eJ, eK, co, a0, cp, cq int32
	var a1, a2, cr, eL, cs, ct, a3, ak, al, a4, a5, N, cu, cv, cw, k int32
	var B, O, a6, a7, eM, cx, cy, a8, eN, cz, cA, a9, eO, cB, cC, ba int32
	var bb, eP, cD, cE, bc, am, bd, be, cF, cG, bf, cH, bg, bh, bi, eQ int32
	var cI, cJ, bj, bk, cK, h, eR, cL, an, P, cM, bl, cN, bm, C, Q int32
	var eS, cO, bn, eT, eU, eV, cP, bo, cQ, cR, bp, bq, cS, eW, cT, cU int32
	var br, eX, e, eY, l, cV, eZ, cW, ao, cX, e0, v, D, cY, cZ, e1 int32
	var e2, c0, e3, e4, e5, c1, e6, e7, i, f, n, e8, c2, e9, fa, c3 int32
	var c4, fb, c5, bs, R, bt, bu, fc, c6, c7, S, o, fd, c8, c9, bv int32
	var T, da, U, p, fe, db, dc, dd, V, de, df, W, E, ff, dg, dh int32
	var di, dj, ap, q, fg, dk, dl, fh, dm, bw, X, bx, by, fi, dn, do int32
	var Y, r, fj, dp, dq, bz, Z, dr, aa, s, fk, ds, dt, du, ab, dv int32
	var dw, ac, F, fl, dx, dy, dz, dA, dB, t, bA, bB, dC, dD, bC, dE int32
	var dF, dG, aq, dH, dI, dJ, dK, dL, dM, dN, G, dO, bD, bE, dP, dQ int32
	var bF, dR, dS, dT, ar, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bG, bH int32
	var bI, bJ, bK, bL, d3, d4, d5, bM, bN, fm, d6, d7, d8, d9, as, at int32
	var fn, ea, eb, ec, ed, ee, ef, w, au, eg, eh, ei, av, fo, ej, fp int32
	var ek, el, em int32
	var en, eo, ep, fq int64
	_, _, _, _, _, _, _, _, _ = fc, fd, fe, ff, fi, fj, fk, fl, fn
	eq = m.G0
	ad = eq - 16
	m.G0 = ad
	if uint32(l1) < 33 {
		goto h
	}
	ae = l2 - 4
	d = l0
	c = l1
	af = l4
	aw = l5
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 0 {
		goto i
	}
	ag = int32(uint32(c) >> 3)
	x = d + ag*28
	y = d + ag<<4
	if 64 <= uint32(c) {
		goto j
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = 24
	bU = int32(uint32(ex) >> (uint(aD) % 32))
	ey = *(*int32)(unsafe.Add(a, uint32(y)))
	bV = int32(uint32(ey) >> (uint(aD) % 32))
	bW = base.B2i32(uint32(bU) < uint32(bV))
	ez = *(*int32)(unsafe.Add(a, uint32(x)))
	bX = int32(uint32(ez) >> (uint(aD) % 32))
	if bW^base.B2i32(uint32(bV) < uint32(bX)) != 0 {
		goto k
	}
	bY = y
l:
	if bW^base.B2i32(uint32(bU) < uint32(bX)) != 0 {
		goto m
	}
	bZ = bY
n:
	u = bZ
o:
	aE = af - 1
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = b0
	b1 = int32(uint32(u-d) >> 2)
	if aw != 0 {
		goto p
	}
q:
	if uint32(l3) < uint32(c) {
		goto c
	}
	aF = c << 2
	ah = l2 + aF
	ai = d
	aG = ah
	I = b1
	aH = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = I - 3
	if uint32(b2) <= uint32(I) {
		goto s
	}
	b3 = 0
t:
	b4 = d + b3<<2
	if uint32(ai) < uint32(b4) {
		goto u
	}
	aj = ai
	aP = aG
	aQ = aH
v:
	cd = d + I<<2
	if uint32(aj) < uint32(cd) {
		goto w
	}
	aW = aj
	ci = aP
	g = aQ
x:
	if c != I {
		goto y
	}
	K = g << 2
	if K != 0 {
		goto z
	}
A:
	aX = c - g
	if c == g {
		goto d
	}
	cl = aX & 3
	cm = 0
	if uint32(g-c) <= 4294967292 {
		goto B
	}
	cp = cm
C:
	cq = cp << 2
	a1 = ae + (aF - cq)
	a2 = d + cq + K
	cr = cl
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = eL
	cs = 4
	ct = cr - 1
	if ct != 0 {
		a1 = a1 - cs
		a2 = a2 + cs
		cr = ct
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
	Fn447(m, d+K, aX, l2, l3, aE, ad+12)
	a = m.M
	b = m.StepsLeft
	if 33 <= uint32(g) {
		c = g
		af = aE
		goto b
	}
	i = g
	f = d
f:
	if uint32(i) < 2 {
		goto a
	}
	n = int32(uint32(i) >> 1)
	if uint32(i) <= 15 {
		goto F
	}
	dz = 2
	dA = l2 + i<<(uint(dz)%32)
	m.StepsLeft = b - 1
	Fn439(m, f, l2, dA)
	a = m.M
	b = m.StepsLeft
	dB = n << (uint(dz) % 32)
	m.StepsLeft = b - 1
	Fn439(m, f+dB, l2+dB, dA+32)
	a = m.M
	b = m.StepsLeft
	t = 8
g:
	if uint32(t) < uint32(n) {
		goto G
	}
H:
	dN = n << 2
	G = l2 + dN
	dO = i - n
	if uint32(t) < uint32(dO) {
		goto I
	}
J:
	d0 = 4
	d1 = i<<2 - d0
	d2 = n
	bG = l2
	bH = G - d0
	bI = l2 + d1
	bJ = d1 + f
	bK = G
	bL = f
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bG)))
	d5 = 24
	bM = int32(uint32(d3) >> (uint(d5) % 32))
	bN = int32(uint32(d4) >> (uint(d5) % 32))
	fm = base.B2i32(uint32(bM) < uint32(bN))
	if uint32(bM) < uint32(bN) {
		goto L
	}
	d6 = d4
M:
	*(*int32)(unsafe.Add(a, uint32(bL))) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bI)))
	d9 = 24
	as = int32(uint32(d8) >> (uint(d9) % 32))
	at = int32(uint32(d7) >> (uint(d9) % 32))
	fn = base.B2i32(uint32(as) < uint32(at))
	if uint32(as) < uint32(at) {
		goto N
	}
	ea = d8
O:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ea
	if uint32(as) < uint32(at) {
		goto P
	}
	eb = 0
Q:
	ec = bH + eb
	if uint32(at) <= uint32(as) {
		goto R
	}
	ed = 0
S:
	ee = bI + ed
	ef = 2
	w = bG + base.B2i32(uint32(bN) <= uint32(bM))<<(uint(ef)%32)
	au = bK + fm<<(uint(ef)%32)
	eg = 4
	eh = bL + eg
	ei = d2 - 1
	if ei != 0 {
		d2 = ei
		bG = w
		bH = ec
		bI = ee
		bJ = bJ - eg
		bK = au
		bL = eh
		goto K
	}
	av = ec + 4
	if i&1 != 0 {
		goto T
	}
	el = au
	em = w
U:
	if base.B2i32(em == av)&base.B2i32(el == ee+4) != 0 {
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
	m.G0 = ad + 16
	m.StepsLeft = b
	return
h:
	i = l1
	f = l0
	goto f
c:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	eY = m.G0
	l = eY - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 25338864
	cV = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(cV)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 25335920
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	eZ = m.G0
	cW = 16
	ao = eZ - cW
	m.G0 = ao
	cX = l + 20
	fq = *(*int64)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = cX
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = fq
	e0 = m.G0
	v = e0 - cW
	m.G0 = v
	D = ao + 4
	cY = *(*int32)(unsafe.Add(a, uint32(D)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if cZ&cV != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = D
	e5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+8)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+9)))
	m.StepsLeft = b - 1
	Fn535(m, v, 25335264, e5, e6, e7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	br = 25335936
	eX = m.G0
	e = eX - 32
	m.G0 = e
	if uint32(h) <= uint32(c) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	eo = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | eo
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | eo
	m.StepsLeft = b - 1
	Fn197(m, 8389200, e+16, br)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn446(m, d, c, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	if 8 <= uint32(ag) {
		goto Y
	}
	az = d
	aA = y
	aB = x
Z:
	eu = *(*int32)(unsafe.Add(a, uint32(az)))
	aC = 24
	bO = int32(uint32(eu) >> (uint(aC) % 32))
	ev = *(*int32)(unsafe.Add(a, uint32(aA)))
	bP = int32(uint32(ev) >> (uint(aC) % 32))
	bQ = base.B2i32(uint32(bO) < uint32(bP))
	ew = *(*int32)(unsafe.Add(a, uint32(aB)))
	bR = int32(uint32(ew) >> (uint(aC) % 32))
	if bQ^base.B2i32(uint32(bP) < uint32(bR)) != 0 {
		goto aa
	}
	bS = aA
ab:
	if bQ^base.B2i32(uint32(bO) < uint32(bR)) != 0 {
		goto ac
	}
	bT = bS
ad:
	u = bT
	goto o
Y:
	H = int32(uint32(ag) >> 3)
	ax = H << 4
	ay = H * 28
	m.StepsLeft = b - 1
	er = Fn438(m, d, d+ax, d+ay, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	es = Fn438(m, y, y+ax, y+ay, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	et = Fn438(m, x, x+ax, x+ay, H)
	a = m.M
	b = m.StepsLeft
	az = er
	aA = es
	aB = et
	goto Z
aa:
	bS = aB
	goto ab
ac:
	bT = az
	goto ad
k:
	bY = x
	goto l
m:
	bZ = d
	goto n
e:
	if uint32(l3) < uint32(c) {
		goto c
	}
	a3 = c << 2
	ak = l2 + a3
	al = d
	a4 = ak
	a5 = 0
	N = b1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = N - 3
	if uint32(cu) <= uint32(N) {
		goto af
	}
	cv = 0
ag:
	cw = d + cv<<2
	if uint32(al) < uint32(cw) {
		goto ah
	}
	am = al
	bd = a4
	be = a5
ai:
	cF = d + N<<2
	if uint32(am) < uint32(cF) {
		goto aj
	}
	bk = am
	cK = bd
	h = be
ak:
	if c != N {
		goto al
	}
	an = h << 2
	if an != 0 {
		goto am
	}
an:
	if c == h {
		goto a
	}
	P = c - h
	cM = P & 3
	bl = d + an
	cN = 0
	if uint32(h-c) <= 4294967292 {
		goto ao
	}
	cQ = cN
ap:
	cR = cQ << 2
	bp = ae - cR + a3
	bq = d + cR + an
	cS = cM
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = eW
	cT = 4
	cU = cS - 1
	if cU != 0 {
		bp = bp - cT
		bq = bq + cT
		cS = cU
		goto aq
	}
ar:
	if uint32(h) <= uint32(c) {
		goto as
	}
	goto W
p:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+3)))
	if uint32(int32(uint32(b0)>>24)) <= uint32(eA) {
		goto e
	}
	goto q
s:
	b3 = b2
	goto t
u:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	z = ai
	J = aG
	aI = aH
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	eB = base.B2i32(uint32(int32(uint32(aJ)>>24)) < uint32(j))
	if uint32(int32(uint32(aJ)>>24)) < uint32(j) {
		goto au
	}
	b5 = J - 4
av:
	*(*int32)(unsafe.Add(a, uint32(aI<<2+b5))) = aJ
	b6 = aI + eB
	aK = *(*int32)(unsafe.Add(a, uint32(z+4)))
	eC = base.B2i32(uint32(int32(uint32(aK)>>24)) < uint32(j))
	if uint32(int32(uint32(aK)>>24)) < uint32(j) {
		goto aw
	}
	b7 = J - 8
ax:
	*(*int32)(unsafe.Add(a, uint32(b6<<2+b7))) = aK
	b8 = b6 + eC
	aL = *(*int32)(unsafe.Add(a, uint32(z+8)))
	eD = base.B2i32(uint32(int32(uint32(aL)>>24)) < uint32(j))
	if uint32(int32(uint32(aL)>>24)) < uint32(j) {
		goto ay
	}
	b9 = J - 12
az:
	*(*int32)(unsafe.Add(a, uint32(b8<<2+b9))) = aL
	ca = b8 + eD
	aM = J - 16
	aN = *(*int32)(unsafe.Add(a, uint32(z+12)))
	eE = base.B2i32(uint32(int32(uint32(aN)>>24)) < uint32(j))
	if uint32(int32(uint32(aN)>>24)) < uint32(j) {
		goto aA
	}
	cb = aM
aB:
	*(*int32)(unsafe.Add(a, uint32(ca<<2+cb))) = aN
	cc = ca + eE
	aO = z + 16
	if uint32(aO) < uint32(b4) {
		z = aO
		J = aM
		aI = cc
		goto at
	}
	aj = aO
	aP = aM
	aQ = cc
	goto v
au:
	b5 = l2
	goto av
aw:
	b7 = l2
	goto ax
ay:
	b9 = l2
	goto az
aA:
	cb = l2
	goto aB
w:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	aR = aj
	cf = aP
	aS = aQ
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = cf - 4
	aU = *(*int32)(unsafe.Add(a, uint32(aR)))
	eF = base.B2i32(uint32(int32(uint32(aU)>>24)) < uint32(ce))
	if uint32(int32(uint32(aU)>>24)) < uint32(ce) {
		goto aD
	}
	cg = aT
aE:
	*(*int32)(unsafe.Add(a, uint32(aS<<2+cg))) = aU
	ch = aS + eF
	aV = aR + 4
	if uint32(aV) < uint32(cd) {
		aR = aV
		cf = aT
		aS = ch
		goto aC
	}
	aW = aV
	ci = aT
	g = ch
	goto x
aD:
	cg = l2
	goto aE
y:
	cj = 4
	ck = ci - cj
	eG = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(ck+g<<2))) = eG
	ai = aW + cj
	aG = ck
	I = c
	aH = g
	goto r
z:
	base.MemoryCopy(m, d, l2, K)
	goto A
B:
	A = d + K
	L = cm
	aY = ae + aF
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(A))) = eH
	cn = 4
	aZ = 2
	eI = *(*int32)(unsafe.Add(a, uint32(ah+(L^1073741822)<<(uint(aZ)%32))))
	*(*int32)(unsafe.Add(a, uint32(A+cn))) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(ah+(L^1073741821)<<(uint(aZ)%32))))
	*(*int32)(unsafe.Add(a, uint32(A+8))) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(ah+(L^1073741820)<<(uint(aZ)%32))))
	*(*int32)(unsafe.Add(a, uint32(A+12))) = eK
	co = 16
	a0 = L + cn
	if aX&-4 != a0 {
		A = A + co
		L = a0
		aY = aY - co
		goto aF
	}
	if cl == 0 {
		goto d
	}
	cp = a0
	goto C
af:
	cv = cu
	goto ag
ah:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	B = al
	O = a4
	a6 = a5
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	eM = base.B2i32(uint32(int32(uint32(a7)>>24)) <= uint32(k))
	if uint32(int32(uint32(a7)>>24)) <= uint32(k) {
		goto aH
	}
	cx = O - 4
aI:
	*(*int32)(unsafe.Add(a, uint32(a6<<2+cx))) = a7
	cy = a6 + eM
	a8 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	eN = base.B2i32(uint32(int32(uint32(a8)>>24)) <= uint32(k))
	if uint32(int32(uint32(a8)>>24)) <= uint32(k) {
		goto aJ
	}
	cz = O - 8
aK:
	*(*int32)(unsafe.Add(a, uint32(cy<<2+cz))) = a8
	cA = cy + eN
	a9 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	eO = base.B2i32(uint32(int32(uint32(a9)>>24)) <= uint32(k))
	if uint32(int32(uint32(a9)>>24)) <= uint32(k) {
		goto aL
	}
	cB = O - 12
aM:
	*(*int32)(unsafe.Add(a, uint32(cA<<2+cB))) = a9
	cC = cA + eO
	ba = O - 16
	bb = *(*int32)(unsafe.Add(a, uint32(B+12)))
	eP = base.B2i32(uint32(int32(uint32(bb)>>24)) <= uint32(k))
	if uint32(int32(uint32(bb)>>24)) <= uint32(k) {
		goto aN
	}
	cD = ba
aO:
	*(*int32)(unsafe.Add(a, uint32(cC<<2+cD))) = bb
	cE = cC + eP
	bc = B + 16
	if uint32(bc) < uint32(cw) {
		B = bc
		O = ba
		a6 = cE
		goto aG
	}
	am = bc
	bd = ba
	be = cE
	goto ai
aH:
	cx = l2
	goto aI
aJ:
	cz = l2
	goto aK
aL:
	cB = l2
	goto aM
aN:
	cD = l2
	goto aO
aj:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	bf = am
	cH = bd
	bg = be
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = cH - 4
	bi = *(*int32)(unsafe.Add(a, uint32(bf)))
	eQ = base.B2i32(uint32(int32(uint32(bi)>>24)) <= uint32(cG))
	if uint32(int32(uint32(bi)>>24)) <= uint32(cG) {
		goto aQ
	}
	cI = bh
aR:
	*(*int32)(unsafe.Add(a, uint32(bg<<2+cI))) = bi
	cJ = bg + eQ
	bj = bf + 4
	if uint32(bj) < uint32(cF) {
		bf = bj
		cH = bh
		bg = cJ
		goto aP
	}
	bk = bj
	cK = bh
	h = cJ
	goto ak
aQ:
	cI = l2
	goto aR
al:
	eR = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(l2+h<<2))) = eR
	cL = 4
	al = bk + cL
	a4 = cK - cL
	a5 = h + 1
	N = c
	goto ae
am:
	base.MemoryCopy(m, d, l2, an)
	goto an
ao:
	bm = ae + a3
	C = bl
	Q = cN
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(C))) = eS
	cO = 4
	bn = 2
	eT = *(*int32)(unsafe.Add(a, uint32(ak+(Q^1073741822)<<(uint(bn)%32))))
	*(*int32)(unsafe.Add(a, uint32(C+cO))) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(ak+(Q^1073741821)<<(uint(bn)%32))))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(ak+(Q^1073741820)<<(uint(bn)%32))))
	*(*int32)(unsafe.Add(a, uint32(C+12))) = eV
	cP = 16
	bo = Q + cO
	if P&-4 != bo {
		bm = bm - cP
		C = C + cP
		Q = bo
		goto aS
	}
	if cM == 0 {
		goto ar
	}
	cQ = bo
	goto ap
as:
	if uint32(P) < 33 {
		i = P
		f = bl
		goto f
	}
	d = bl
	c = P
	af = aE
	aw = 0
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ep = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | ep
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | ep
	m.StepsLeft = b - 1
	Fn197(m, 8389257, e+16, br)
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
	en = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | en
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | en
	m.StepsLeft = b - 1
	Fn197(m, 8389105, e+16, br)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	e1 = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = int32(uint32(cZ) >> 1)
	*(*int32)(unsafe.Add(a, uint32(v))) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+8)))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+9)))
	m.StepsLeft = b - 1
	Fn535(m, v, 25335236, e2, e3, e4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if uint32(i) <= 7 {
		goto aU
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c3 = 24
	c4 = int32(uint32(fa) >> (uint(c3) % 32))
	fb = *(*int32)(unsafe.Add(a, uint32(f)))
	c5 = int32(uint32(fb) >> (uint(c3) % 32))
	bs = f + base.B2i32(uint32(c5) <= uint32(c4))<<2
	R = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	fc = base.B2i32(uint32(bt) < uint32(bu))
	if uint32(bt) < uint32(bu) {
		goto aV
	}
	c6 = 12
aW:
	c7 = f + c6
	S = *(*int32)(unsafe.Add(a, uint32(c7)))
	o = 24
	fd = base.B2i32(uint32(int32(uint32(S)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))))
	if uint32(int32(uint32(S)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))) {
		goto aX
	}
	c8 = S
aY:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = c8
	if uint32(bt) < uint32(bu) {
		goto aZ
	}
	c9 = 8
a0:
	bv = f + c9
	T = *(*int32)(unsafe.Add(a, uint32(bv)))
	da = f + base.B2i32(uint32(c4) < uint32(c5))<<2
	U = *(*int32)(unsafe.Add(a, uint32(da)))
	p = 24
	fe = base.B2i32(uint32(int32(uint32(T)>>(uint(p)%32))) < uint32(int32(uint32(U)>>(uint(p)%32))))
	if uint32(int32(uint32(T)>>(uint(p)%32))) < uint32(int32(uint32(U)>>(uint(p)%32))) {
		goto a1
	}
	db = U
a2:
	*(*int32)(unsafe.Add(a, uint32(l2))) = db
	if uint32(int32(uint32(S)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))) {
		goto a3
	}
	dc = bs
a4:
	if uint32(int32(uint32(T)>>(uint(p)%32))) < uint32(int32(uint32(U)>>(uint(p)%32))) {
		goto a5
	}
	dd = dc
a6:
	V = *(*int32)(unsafe.Add(a, uint32(dd)))
	if uint32(int32(uint32(T)>>(uint(p)%32))) < uint32(int32(uint32(U)>>(uint(p)%32))) {
		goto a7
	}
	de = bv
a8:
	if uint32(int32(uint32(S)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))) {
		goto a9
	}
	df = de
ba:
	W = *(*int32)(unsafe.Add(a, uint32(df)))
	E = 24
	ff = base.B2i32(uint32(int32(uint32(W)>>(uint(E)%32))) < uint32(int32(uint32(V)>>(uint(E)%32))))
	if uint32(int32(uint32(W)>>(uint(E)%32))) < uint32(int32(uint32(V)>>(uint(E)%32))) {
		goto bb
	}
	dg = W
bc:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = dg
	if uint32(int32(uint32(W)>>(uint(E)%32))) < uint32(int32(uint32(V)>>(uint(E)%32))) {
		goto bd
	}
	dh = V
be:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dh
	di = 2
	dj = n << (uint(di) % 32)
	ap = l2 + dj
	q = dj + f
	fg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dk = 24
	dl = int32(uint32(fg) >> (uint(dk) % 32))
	fh = *(*int32)(unsafe.Add(a, uint32(q)))
	dm = int32(uint32(fh) >> (uint(dk) % 32))
	bw = q + base.B2i32(uint32(dm) <= uint32(dl))<<(uint(di)%32)
	X = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+15)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(q)+11)))
	fi = base.B2i32(uint32(bx) < uint32(by))
	if uint32(bx) < uint32(by) {
		goto bf
	}
	dn = 12
bg:
	do = q + dn
	Y = *(*int32)(unsafe.Add(a, uint32(do)))
	r = 24
	fj = base.B2i32(uint32(int32(uint32(Y)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))))
	if uint32(int32(uint32(Y)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))) {
		goto bh
	}
	dp = Y
bi:
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = dp
	if uint32(bx) < uint32(by) {
		goto bj
	}
	dq = 8
bk:
	bz = q + dq
	Z = *(*int32)(unsafe.Add(a, uint32(bz)))
	dr = q + base.B2i32(uint32(dl) < uint32(dm))<<2
	aa = *(*int32)(unsafe.Add(a, uint32(dr)))
	s = 24
	fk = base.B2i32(uint32(int32(uint32(Z)>>(uint(s)%32))) < uint32(int32(uint32(aa)>>(uint(s)%32))))
	if uint32(int32(uint32(Z)>>(uint(s)%32))) < uint32(int32(uint32(aa)>>(uint(s)%32))) {
		goto bl
	}
	ds = aa
bm:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ds
	if uint32(int32(uint32(Z)>>(uint(s)%32))) < uint32(int32(uint32(aa)>>(uint(s)%32))) {
		goto bn
	}
	dt = bz
bo:
	if uint32(int32(uint32(Y)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))) {
		goto bp
	}
	du = dt
bq:
	ab = *(*int32)(unsafe.Add(a, uint32(du)))
	if uint32(int32(uint32(Y)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))) {
		goto br
	}
	dv = bw
bs:
	if uint32(int32(uint32(Z)>>(uint(s)%32))) < uint32(int32(uint32(aa)>>(uint(s)%32))) {
		goto bt
	}
	dw = dv
bu:
	ac = *(*int32)(unsafe.Add(a, uint32(dw)))
	F = 24
	fl = base.B2i32(uint32(int32(uint32(ab)>>(uint(F)%32))) < uint32(int32(uint32(ac)>>(uint(F)%32))))
	if uint32(int32(uint32(ab)>>(uint(F)%32))) < uint32(int32(uint32(ac)>>(uint(F)%32))) {
		goto bv
	}
	dx = ac
bw:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = dx
	if uint32(int32(uint32(ab)>>(uint(F)%32))) < uint32(int32(uint32(ac)>>(uint(F)%32))) {
		goto bx
	}
	dy = ab
by:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = dy
	t = 4
	goto g
aU:
	e8 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = e8
	c2 = n << 2
	e9 = *(*int32)(unsafe.Add(a, uint32(c2+f)))
	*(*int32)(unsafe.Add(a, uint32(l2+c2))) = e9
	t = 1
	goto g
aV:
	c6 = 8
	goto aW
aX:
	c8 = R
	goto aY
aZ:
	c9 = 12
	goto a0
a1:
	db = T
	goto a2
a3:
	dc = bv
	goto a4
a5:
	dd = da
	goto a6
a7:
	de = bs
	goto a8
a9:
	df = c7
	goto ba
bb:
	dg = V
	goto bc
bd:
	dh = W
	goto be
bf:
	dn = 8
	goto bg
bh:
	dp = X
	goto bi
bj:
	dq = 12
	goto bk
bl:
	ds = Z
	goto bm
bn:
	dt = bw
	goto bo
bp:
	du = do
	goto bq
br:
	dv = bz
	goto bs
bt:
	dw = dr
	goto bu
bv:
	dx = ab
	goto bw
bx:
	dy = ac
	goto by
G:
	bA = t << 2
	bB = t
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = bB << 2
	dD = l2 + dC
	bC = *(*int32)(unsafe.Add(a, uint32(dC+f)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bC
	dE = 24
	dF = int32(uint32(bC) >> (uint(dE) % 32))
	dG = *(*int32)(unsafe.Add(a, uint32(dD-4)))
	if uint32(dF) < uint32(int32(uint32(dG)>>(uint(dE)%32))) {
		goto bA
	}
bB:
	dM = bB + 1
	if dM != n {
		bA = bA + 4
		bB = dM
		goto bz
	}
	goto H
bA:
	aq = bA
	dH = dG
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = l2 + aq
	*(*int32)(unsafe.Add(a, uint32(dI))) = dH
	if aq == 4 {
		dL = l2
		goto bD
	}
	dJ = aq - 4
	dK = *(*int32)(unsafe.Add(a, uint32(dI-8)))
	if uint32(dF) < uint32(int32(uint32(dK)>>24)) {
		aq = dJ
		dH = dK
		goto bC
	}
	dL = l2 + dJ
bD:
	*(*int32)(unsafe.Add(a, uint32(dL))) = bC
	goto bB
I:
	bD = t << 2
	bE = t
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = bE << 2
	dQ = G + dP
	bF = *(*int32)(unsafe.Add(a, uint32(dP+(dN+f))))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bF
	dR = 24
	dS = int32(uint32(bF) >> (uint(dR) % 32))
	dT = *(*int32)(unsafe.Add(a, uint32(dQ-4)))
	if uint32(dS) < uint32(int32(uint32(dT)>>(uint(dR)%32))) {
		goto bF
	}
bG:
	dZ = bE + 1
	if dZ != dO {
		bD = bD + 4
		bE = dZ
		goto bE
	}
	goto J
bF:
	ar = bD
	dU = dT
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = ar + G
	*(*int32)(unsafe.Add(a, uint32(dV))) = dU
	if ar == 4 {
		dY = G
		goto bI
	}
	dW = ar - 4
	dX = *(*int32)(unsafe.Add(a, uint32(dV-8)))
	if uint32(dS) < uint32(int32(uint32(dX)>>24)) {
		ar = dW
		dU = dX
		goto bH
	}
	dY = dW + G
bI:
	*(*int32)(unsafe.Add(a, uint32(dY))) = bF
	goto bG
L:
	d6 = d3
	goto M
N:
	ea = d7
	goto O
P:
	eb = -4
	goto Q
R:
	ed = -4
	goto S
T:
	fo = base.B2i32(uint32(w) < uint32(av))
	if uint32(w) < uint32(av) {
		goto bJ
	}
	ej = au
bK:
	fp = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = fp
	ek = 2
	el = au + base.B2i32(uint32(av) <= uint32(w))<<(uint(ek)%32)
	em = w + fo<<(uint(ek)%32)
	goto U
bJ:
	ej = w
	goto bK
}
func Fn448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var am, bs, i, l, an, ao, ap, aq, ar, n, as, at, q, r, c, bt int32
	var au, h, d, C, av, bu, aw, D, E, F, ax, ay, az, aA, aB, G int32
	var H, aC, aD, aE, aF, e, s, aG, I, aH, o, J, t, bv, bw, aI int32
	var aJ, bx, aK, by, aL, K, L, u, N, aM, aN, bz, aO, bA, j, aP int32
	var aQ, aR, O, aS, aT, v, aU, P, Q, aV, p, R, w, bB, S, T int32
	var f, g, x, aW, k, aX, aY, aZ, bC, U, a0, V, W, a1, y, X int32
	var Y, Z, a2, a3, a4, aa, ab, bD, a5, ac, z, a6, ad, a7, a8, a9 int32
	var ba, bb, bc, bd, be, ae, af, bE, bf, bg, ag, ah, A, ai, aj, bh int32
	var bi, ak, bj, bk, bl, B, al, bm, bn int32
	var bo, bp, bq, br int64
	_ = bt
	am = 0
	bs = m.G0
	i = bs - 336
	m.G0 = i
	bo = 4611686018427387904
	bp = base.I64_extend_i32_u(l1)
	bq = base.I64_div_u_s(bo, bp)
	if 4097 <= uint32(l1) {
		goto j
	}
	ap = 64
	aq = l1 - int32(uint32(l1)>>1)
	if uint32(ap) <= uint32(aq) {
		goto k
	}
	ar = aq
l:
	n = ar
m:
	br = base.I64_extend_i32_u(base.B2i32(bq*bp != bo)) + bq
	as = l0 - 4
	at = l0 + 8
	q = 1
	r = am
	c = am
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = base.B2i32(uint32(c) < uint32(l1))
	if uint32(c) < uint32(l1) {
		goto o
	}
	P = 1
	Q = 0
p:
	if uint32(r) < 2 {
		bk = q
		bl = r
		goto c
	}
	aV = c << 2
	p = q
	R = r
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = R - 1
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(w+(i+270)))))
	if uint32(bB) < uint32(Q) {
		bk = p
		bl = R
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(i+4+w<<2)))
	T = 1
	f = int32(uint32(S) >> (uint(T) % 32))
	g = int32(uint32(p) >> (uint(T) % 32))
	x = f + g
	aW = 0
	if base.B2i32(uint32(x) <= uint32(l3))&base.B2i32((S|p)&T == aW) == aW {
		goto r
	}
	ak = x << 1
s:
	bj = 1
	if uint32(bj) < uint32(w) {
		p = ak
		R = w
		goto q
	}
	B = bj
	al = ak
t:
	*(*uint8)(unsafe.Add(b, uint32(i+270+B))) = uint8(Q)
	*(*int32)(unsafe.Add(b, uint32(i+4+B<<2))) = al
	if uint32(c) < uint32(l1) {
		goto u
	}
	if al&1 == 0 {
		goto v
	}
w:
	m.G0 = i + 336
	m.StepsLeft = a
	return
j:
	l = 1
	an = base.I32_clz(l1|l) ^ 31
	ao = int32(uint32(an)>>(uint(l)%32)) + an&l
	n = int32(uint32(int32(int64(l<<(uint(ao)%32))+int64(int32(uint32(l1)>>(uint(ao)%32))))) >> (uint(l) % 32))
	goto m
k:
	ar = ap
	goto l
o:
	au = c << 2
	h = l0 + au
	d = l1 - c
	if uint32(d) < uint32(n) {
		goto d
	}
	if uint32(d) < 2 {
		goto x
	}
	C = *(*int32)(unsafe.Add(b, uint32(h)+4))
	av = 24
	bu = *(*int32)(unsafe.Add(b, uint32(h)))
	aw = base.B2i32(uint32(int32(uint32(C)>>(uint(av)%32))) < uint32(int32(uint32(bu)>>(uint(av)%32))))
	if aw == 0 {
		goto y
	}
	if d == 2 {
		goto z
	}
	aB = 2
	G = aB
	H = at + c<<(uint(aB)%32)
	aC = C
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = 24
	aE = *(*int32)(unsafe.Add(b, uint32(H)))
	if uint32(int32(uint32(aC)>>(uint(aD)%32))) <= uint32(int32(uint32(aE)>>(uint(aD)%32))) {
		e = G
		goto e
	}
	aF = G + 1
	if d != aF {
		G = aF
		H = H + 4
		aC = aE
		goto A
	}
B:
	e = d
e:
	if uint32(e) < uint32(n) {
		goto d
	}
	if aw == 0 {
		j = e
		goto a
	}
	s = int32(uint32(e) >> 1)
	if s == 0 {
		j = e
		goto a
	}
	aG = e << 2
	I = h + aG
	aH = 0
	if s == 1 {
		L = e
		u = aH
		N = I
		goto f
	}
	o = h
	J = aH
	t = as + (aG + au)
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = *(*int32)(unsafe.Add(b, uint32(t)))
	bw = *(*int32)(unsafe.Add(b, uint32(o)))
	*(*int32)(unsafe.Add(b, uint32(t))) = bw
	*(*int32)(unsafe.Add(b, uint32(o))) = bv
	aI = 2
	aJ = I + (J^1073741822)<<(uint(aI)%32)
	bx = *(*int32)(unsafe.Add(b, uint32(aJ)))
	aK = o + 4
	by = *(*int32)(unsafe.Add(b, uint32(aK)))
	*(*int32)(unsafe.Add(b, uint32(aJ))) = by
	*(*int32)(unsafe.Add(b, uint32(aK))) = bx
	aL = 8
	K = J + aI
	if s&2147483646 != K {
		o = o + aL
		J = K
		t = t - aL
		goto C
	}
	if s&1 == 0 {
		j = e
		goto a
	}
	L = e
	u = K
	N = I
f:
	aM = 2
	aN = h + u<<(uint(aM)%32)
	bz = *(*int32)(unsafe.Add(b, uint32(aN)))
	aO = N + (u^-1)<<(uint(aM)%32)
	bA = *(*int32)(unsafe.Add(b, uint32(aO)))
	*(*int32)(unsafe.Add(b, uint32(aN))) = bA
	*(*int32)(unsafe.Add(b, uint32(aO))) = bz
	j = L
a:
	aP = 1
	v = j<<(uint(aP)%32) | aP
g:
	aU = 1
	P = v
	Q = base.I32_wrap_i64(base.I64_clz(br*base.I64_extend_i32_u(c<<1+int32(uint32(v)>>(uint(aU)%32))) ^ (base.I64_extend_i32_u(c-int32(uint32(q)>>(uint(aU)%32)))+base.I64_extend_i32_u(c))*br))
	goto p
d:
	if uint32(d) < uint32(n) {
		goto D
	}
	aQ = n
E:
	if l4 == 0 {
		v = aQ << 1
		goto g
	}
	aR = 32
	if uint32(aR) <= uint32(d) {
		goto F
	}
	O = d
G:
	aS = 0
	m.StepsLeft = a - 1
	Fn462(m, h, O, l2, l3, aS, aS)
	b = m.M
	a = m.StepsLeft
	aT = 1
	v = O<<(uint(aT)%32) | aT
	goto g
x:
	j = d
	goto a
z:
	L = 2
	u = 0
	N = h + 8
	goto f
y:
	D = 2
	if d == D {
		j = D
		goto a
	}
	E = D
	F = at + c<<2
	ax = C
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = 24
	az = *(*int32)(unsafe.Add(b, uint32(F)))
	if uint32(int32(uint32(az)>>(uint(ay)%32))) < uint32(int32(uint32(ax)>>(uint(ay)%32))) {
		e = E
		goto e
	}
	aA = E + 1
	if d != aA {
		E = aA
		F = F + 4
		ax = az
		goto H
	}
	goto B
D:
	aQ = d
	goto E
F:
	O = aR
	goto G
c:
	B = bl
	al = bk
	goto t
h:
	if p&1 == 0 {
		goto I
	}
J:
	aZ = 0
	if base.B2i32(g == aZ)|base.B2i32(f == aZ) != 0 {
		goto b
	}
	bC = base.B2i32(uint32(g) < uint32(f))
	if uint32(g) < uint32(f) {
		goto K
	}
	U = f
L:
	if uint32(l3) < uint32(U) {
		goto b
	}
	a0 = 2
	V = k + f<<(uint(a0)%32)
	W = U << (uint(a0) % 32)
	if W != 0 {
		goto M
	}
N:
	y = l2 + W
	if bC == 0 {
		goto O
	}
	ad = as + aV
	a7 = y
	a8 = V
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = 4
	ba = a8 - a9
	bb = *(*int32)(unsafe.Add(b, uint32(ba)))
	bc = a7 - a9
	bd = *(*int32)(unsafe.Add(b, uint32(bc)))
	be = 24
	ae = int32(uint32(bd) >> (uint(be) % 32))
	af = int32(uint32(bb) >> (uint(be) % 32))
	bE = base.B2i32(uint32(ae) < uint32(af))
	if uint32(ae) < uint32(af) {
		goto Q
	}
	bf = bd
R:
	*(*int32)(unsafe.Add(b, uint32(ad))) = bf
	bg = 2
	ag = bc + bE<<(uint(bg)%32)
	ah = ba + base.B2i32(uint32(af) <= uint32(ae))<<(uint(bg)%32)
	if ah == k {
		goto S
	}
	if l2 != ag {
		ad = ad - 4
		a7 = ag
		a8 = ah
		goto P
	}
S:
	A = l2
	ai = ag
	aj = ah
i:
	bh = ai - A
	if bh == 0 {
		goto b
	}
	base.MemoryCopy(m, aj, A, bh)
b:
	bi = 1
	ak = x<<(uint(bi)%32) | bi
	goto s
T:
	aX = 1
	m.StepsLeft = a - 1
	Fn462(m, k, f, l2, l3, base.I32_clz(f|aX)<<(uint(aX)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto h
r:
	k = l0 + (c-x)<<2
	if S&1 == 0 {
		goto T
	}
	goto h
I:
	aY = 1
	m.StepsLeft = a - 1
	Fn462(m, k+f<<2, g, l2, l3, base.I32_clz(g|aY)<<(uint(aY)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto J
K:
	U = g
	goto L
M:
	if uint32(g) < uint32(f) {
		goto U
	}
	a1 = k
V:
	base.MemoryCopy(m, l2, a1, W)
	goto N
U:
	a1 = V
	goto V
O:
	X = l2
	Y = V
	Z = k
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(Y)))
	a3 = *(*int32)(unsafe.Add(b, uint32(X)))
	a4 = 24
	aa = int32(uint32(a2) >> (uint(a4) % 32))
	ab = int32(uint32(a3) >> (uint(a4) % 32))
	bD = base.B2i32(uint32(aa) < uint32(ab))
	if uint32(aa) < uint32(ab) {
		goto X
	}
	a5 = a3
Y:
	*(*int32)(unsafe.Add(b, uint32(Z))) = a5
	ac = Z + 4
	z = X + base.B2i32(uint32(ab) <= uint32(aa))<<2
	if z == y {
		A = z
		ai = y
		aj = ac
		goto i
	}
	a6 = Y + bD<<2
	if a6 != l0+aV {
		X = z
		Y = a6
		Z = ac
		goto W
	}
	A = z
	ai = y
	aj = ac
	goto i
X:
	a5 = a2
	goto Y
Q:
	bf = bb
	goto R
u:
	bm = 1
	q = P
	r = B + bm
	c = int32(uint32(P)>>(uint(bm)%32)) + c
	goto n
v:
	bn = 1
	m.StepsLeft = a - 1
	Fn462(m, l0, l1, l2, l3, base.I32_clz(l1|bn)<<(uint(bn)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto w
}
func Fn462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eq, ad, ae, d, c, af, aw, ag, x, y, H, ax, ay, er, es, et int32
	var az, aA, aB, eu, aC, bO, ev, bP, bQ, ew, bR, bS, bT, ex, aD, bU int32
	var ey, bV, bW, ez, bX, bY, bZ, u, aE, b0, b1, eA, aF, ah, ai, aG int32
	var I, aH, b2, b3, b4, j, z, J, aI, aJ, eB, b5, b6, aK, eC, b7 int32
	var b8, aL, eD, b9, ca, aM, aN, eE, cb, cc, aO, aj, aP, aQ, cd, ce int32
	var aR, cf, aS, aT, aU, eF, cg, ch, aV, aW, ci, g, cj, ck, eG, K int32
	var aX, cl, cm, A, L, aY, eH, cn, aZ, eI, eJ, eK, co, a0, cp, cq int32
	var a1, a2, cr, eL, cs, ct, a3, ak, al, a4, a5, N, cu, cv, cw, k int32
	var B, O, a6, a7, eM, cx, cy, a8, eN, cz, cA, a9, eO, cB, cC, ba int32
	var bb, eP, cD, cE, bc, am, bd, be, cF, cG, bf, cH, bg, bh, bi, eQ int32
	var cI, cJ, bj, bk, cK, h, eR, cL, an, P, cM, bl, cN, bm, C, Q int32
	var eS, cO, bn, eT, eU, eV, cP, bo, cQ, cR, bp, bq, cS, eW, cT, cU int32
	var br, eX, e, eY, l, cV, eZ, cW, ao, cX, e0, v, D, cY, cZ, e1 int32
	var e2, c0, e3, e4, e5, c1, e6, e7, i, f, n, e8, c2, e9, fa, c3 int32
	var c4, fb, c5, bs, R, bt, bu, fc, c6, c7, S, o, fd, c8, c9, bv int32
	var T, da, U, p, fe, db, dc, dd, V, de, df, W, E, ff, dg, dh int32
	var di, dj, ap, q, fg, dk, dl, fh, dm, bw, X, bx, by, fi, dn, do int32
	var Y, r, fj, dp, dq, bz, Z, dr, aa, s, fk, ds, dt, du, ab, dv int32
	var dw, ac, F, fl, dx, dy, dz, dA, dB, t, bA, bB, dC, dD, bC, dE int32
	var dF, dG, aq, dH, dI, dJ, dK, dL, dM, dN, G, dO, bD, bE, dP, dQ int32
	var bF, dR, dS, dT, ar, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bG, bH int32
	var bI, bJ, bK, bL, d3, d4, d5, bM, bN, fm, d6, d7, d8, d9, as, at int32
	var fn, ea, eb, ec, ed, ee, ef, w, au, eg, eh, ei, av, fo, ej, fp int32
	var ek, el, em int32
	var en, eo, ep, fq int64
	_, _, _, _, _, _, _, _, _ = fc, fd, fe, ff, fi, fj, fk, fl, fn
	eq = m.G0
	ad = eq - 16
	m.G0 = ad
	if uint32(l1) < 33 {
		goto h
	}
	ae = l2 - 4
	d = l0
	c = l1
	af = l4
	aw = l5
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 0 {
		goto i
	}
	ag = int32(uint32(c) >> 3)
	x = d + ag*28
	y = d + ag<<4
	if 64 <= uint32(c) {
		goto j
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = 24
	bU = int32(uint32(ex) >> (uint(aD) % 32))
	ey = *(*int32)(unsafe.Add(a, uint32(y)))
	bV = int32(uint32(ey) >> (uint(aD) % 32))
	bW = base.B2i32(uint32(bU) < uint32(bV))
	ez = *(*int32)(unsafe.Add(a, uint32(x)))
	bX = int32(uint32(ez) >> (uint(aD) % 32))
	if bW^base.B2i32(uint32(bV) < uint32(bX)) != 0 {
		goto k
	}
	bY = y
l:
	if bW^base.B2i32(uint32(bU) < uint32(bX)) != 0 {
		goto m
	}
	bZ = bY
n:
	u = bZ
o:
	aE = af - 1
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = b0
	b1 = int32(uint32(u-d) >> 2)
	if aw != 0 {
		goto p
	}
q:
	if uint32(l3) < uint32(c) {
		goto c
	}
	aF = c << 2
	ah = l2 + aF
	ai = d
	aG = ah
	I = b1
	aH = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = I - 3
	if uint32(b2) <= uint32(I) {
		goto s
	}
	b3 = 0
t:
	b4 = d + b3<<2
	if uint32(ai) < uint32(b4) {
		goto u
	}
	aj = ai
	aP = aG
	aQ = aH
v:
	cd = d + I<<2
	if uint32(aj) < uint32(cd) {
		goto w
	}
	aW = aj
	ci = aP
	g = aQ
x:
	if c != I {
		goto y
	}
	K = g << 2
	if K != 0 {
		goto z
	}
A:
	aX = c - g
	if c == g {
		goto d
	}
	cl = aX & 3
	cm = 0
	if uint32(g-c) <= 4294967292 {
		goto B
	}
	cp = cm
C:
	cq = cp << 2
	a1 = ae + (aF - cq)
	a2 = d + cq + K
	cr = cl
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = eL
	cs = 4
	ct = cr - 1
	if ct != 0 {
		a1 = a1 - cs
		a2 = a2 + cs
		cr = ct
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
	Fn462(m, d+K, aX, l2, l3, aE, ad+12)
	a = m.M
	b = m.StepsLeft
	if 33 <= uint32(g) {
		c = g
		af = aE
		goto b
	}
	i = g
	f = d
f:
	if uint32(i) < 2 {
		goto a
	}
	n = int32(uint32(i) >> 1)
	if uint32(i) <= 15 {
		goto F
	}
	dz = 2
	dA = l2 + i<<(uint(dz)%32)
	m.StepsLeft = b - 1
	Fn439(m, f, l2, dA)
	a = m.M
	b = m.StepsLeft
	dB = n << (uint(dz) % 32)
	m.StepsLeft = b - 1
	Fn439(m, f+dB, l2+dB, dA+32)
	a = m.M
	b = m.StepsLeft
	t = 8
g:
	if uint32(t) < uint32(n) {
		goto G
	}
H:
	dN = n << 2
	G = l2 + dN
	dO = i - n
	if uint32(t) < uint32(dO) {
		goto I
	}
J:
	d0 = 4
	d1 = i<<2 - d0
	d2 = n
	bG = l2
	bH = G - d0
	bI = l2 + d1
	bJ = d1 + f
	bK = G
	bL = f
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bG)))
	d5 = 24
	bM = int32(uint32(d3) >> (uint(d5) % 32))
	bN = int32(uint32(d4) >> (uint(d5) % 32))
	fm = base.B2i32(uint32(bM) < uint32(bN))
	if uint32(bM) < uint32(bN) {
		goto L
	}
	d6 = d4
M:
	*(*int32)(unsafe.Add(a, uint32(bL))) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bI)))
	d9 = 24
	as = int32(uint32(d8) >> (uint(d9) % 32))
	at = int32(uint32(d7) >> (uint(d9) % 32))
	fn = base.B2i32(uint32(as) < uint32(at))
	if uint32(as) < uint32(at) {
		goto N
	}
	ea = d8
O:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ea
	if uint32(as) < uint32(at) {
		goto P
	}
	eb = 0
Q:
	ec = bH + eb
	if uint32(at) <= uint32(as) {
		goto R
	}
	ed = 0
S:
	ee = bI + ed
	ef = 2
	w = bG + base.B2i32(uint32(bN) <= uint32(bM))<<(uint(ef)%32)
	au = bK + fm<<(uint(ef)%32)
	eg = 4
	eh = bL + eg
	ei = d2 - 1
	if ei != 0 {
		d2 = ei
		bG = w
		bH = ec
		bI = ee
		bJ = bJ - eg
		bK = au
		bL = eh
		goto K
	}
	av = ec + 4
	if i&1 != 0 {
		goto T
	}
	el = au
	em = w
U:
	if base.B2i32(em == av)&base.B2i32(el == ee+4) != 0 {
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
	m.G0 = ad + 16
	m.StepsLeft = b
	return
h:
	i = l1
	f = l0
	goto f
c:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	eY = m.G0
	l = eY - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 25338864
	cV = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(cV)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 25335920
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	eZ = m.G0
	cW = 16
	ao = eZ - cW
	m.G0 = ao
	cX = l + 20
	fq = *(*int64)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = cX
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = fq
	e0 = m.G0
	v = e0 - cW
	m.G0 = v
	D = ao + 4
	cY = *(*int32)(unsafe.Add(a, uint32(D)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if cZ&cV != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = D
	e5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+8)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+9)))
	m.StepsLeft = b - 1
	Fn535(m, v, 25335264, e5, e6, e7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	br = 25335936
	eX = m.G0
	e = eX - 32
	m.G0 = e
	if uint32(h) <= uint32(c) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	eo = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | eo
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | eo
	m.StepsLeft = b - 1
	Fn197(m, 8389200, e+16, br)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn448(m, d, c, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	if 8 <= uint32(ag) {
		goto Y
	}
	az = d
	aA = y
	aB = x
Z:
	eu = *(*int32)(unsafe.Add(a, uint32(az)))
	aC = 24
	bO = int32(uint32(eu) >> (uint(aC) % 32))
	ev = *(*int32)(unsafe.Add(a, uint32(aA)))
	bP = int32(uint32(ev) >> (uint(aC) % 32))
	bQ = base.B2i32(uint32(bO) < uint32(bP))
	ew = *(*int32)(unsafe.Add(a, uint32(aB)))
	bR = int32(uint32(ew) >> (uint(aC) % 32))
	if bQ^base.B2i32(uint32(bP) < uint32(bR)) != 0 {
		goto aa
	}
	bS = aA
ab:
	if bQ^base.B2i32(uint32(bO) < uint32(bR)) != 0 {
		goto ac
	}
	bT = bS
ad:
	u = bT
	goto o
Y:
	H = int32(uint32(ag) >> 3)
	ax = H << 4
	ay = H * 28
	m.StepsLeft = b - 1
	er = Fn438(m, d, d+ax, d+ay, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	es = Fn438(m, y, y+ax, y+ay, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	et = Fn438(m, x, x+ax, x+ay, H)
	a = m.M
	b = m.StepsLeft
	az = er
	aA = es
	aB = et
	goto Z
aa:
	bS = aB
	goto ab
ac:
	bT = az
	goto ad
k:
	bY = x
	goto l
m:
	bZ = d
	goto n
e:
	if uint32(l3) < uint32(c) {
		goto c
	}
	a3 = c << 2
	ak = l2 + a3
	al = d
	a4 = ak
	a5 = 0
	N = b1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = N - 3
	if uint32(cu) <= uint32(N) {
		goto af
	}
	cv = 0
ag:
	cw = d + cv<<2
	if uint32(al) < uint32(cw) {
		goto ah
	}
	am = al
	bd = a4
	be = a5
ai:
	cF = d + N<<2
	if uint32(am) < uint32(cF) {
		goto aj
	}
	bk = am
	cK = bd
	h = be
ak:
	if c != N {
		goto al
	}
	an = h << 2
	if an != 0 {
		goto am
	}
an:
	if c == h {
		goto a
	}
	P = c - h
	cM = P & 3
	bl = d + an
	cN = 0
	if uint32(h-c) <= 4294967292 {
		goto ao
	}
	cQ = cN
ap:
	cR = cQ << 2
	bp = ae - cR + a3
	bq = d + cR + an
	cS = cM
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = eW
	cT = 4
	cU = cS - 1
	if cU != 0 {
		bp = bp - cT
		bq = bq + cT
		cS = cU
		goto aq
	}
ar:
	if uint32(h) <= uint32(c) {
		goto as
	}
	goto W
p:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+3)))
	if uint32(int32(uint32(b0)>>24)) <= uint32(eA) {
		goto e
	}
	goto q
s:
	b3 = b2
	goto t
u:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	z = ai
	J = aG
	aI = aH
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	eB = base.B2i32(uint32(int32(uint32(aJ)>>24)) < uint32(j))
	if uint32(int32(uint32(aJ)>>24)) < uint32(j) {
		goto au
	}
	b5 = J - 4
av:
	*(*int32)(unsafe.Add(a, uint32(aI<<2+b5))) = aJ
	b6 = aI + eB
	aK = *(*int32)(unsafe.Add(a, uint32(z+4)))
	eC = base.B2i32(uint32(int32(uint32(aK)>>24)) < uint32(j))
	if uint32(int32(uint32(aK)>>24)) < uint32(j) {
		goto aw
	}
	b7 = J - 8
ax:
	*(*int32)(unsafe.Add(a, uint32(b6<<2+b7))) = aK
	b8 = b6 + eC
	aL = *(*int32)(unsafe.Add(a, uint32(z+8)))
	eD = base.B2i32(uint32(int32(uint32(aL)>>24)) < uint32(j))
	if uint32(int32(uint32(aL)>>24)) < uint32(j) {
		goto ay
	}
	b9 = J - 12
az:
	*(*int32)(unsafe.Add(a, uint32(b8<<2+b9))) = aL
	ca = b8 + eD
	aM = J - 16
	aN = *(*int32)(unsafe.Add(a, uint32(z+12)))
	eE = base.B2i32(uint32(int32(uint32(aN)>>24)) < uint32(j))
	if uint32(int32(uint32(aN)>>24)) < uint32(j) {
		goto aA
	}
	cb = aM
aB:
	*(*int32)(unsafe.Add(a, uint32(ca<<2+cb))) = aN
	cc = ca + eE
	aO = z + 16
	if uint32(aO) < uint32(b4) {
		z = aO
		J = aM
		aI = cc
		goto at
	}
	aj = aO
	aP = aM
	aQ = cc
	goto v
au:
	b5 = l2
	goto av
aw:
	b7 = l2
	goto ax
ay:
	b9 = l2
	goto az
aA:
	cb = l2
	goto aB
w:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	aR = aj
	cf = aP
	aS = aQ
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = cf - 4
	aU = *(*int32)(unsafe.Add(a, uint32(aR)))
	eF = base.B2i32(uint32(int32(uint32(aU)>>24)) < uint32(ce))
	if uint32(int32(uint32(aU)>>24)) < uint32(ce) {
		goto aD
	}
	cg = aT
aE:
	*(*int32)(unsafe.Add(a, uint32(aS<<2+cg))) = aU
	ch = aS + eF
	aV = aR + 4
	if uint32(aV) < uint32(cd) {
		aR = aV
		cf = aT
		aS = ch
		goto aC
	}
	aW = aV
	ci = aT
	g = ch
	goto x
aD:
	cg = l2
	goto aE
y:
	cj = 4
	ck = ci - cj
	eG = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(ck+g<<2))) = eG
	ai = aW + cj
	aG = ck
	I = c
	aH = g
	goto r
z:
	base.MemoryCopy(m, d, l2, K)
	goto A
B:
	A = d + K
	L = cm
	aY = ae + aF
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(A))) = eH
	cn = 4
	aZ = 2
	eI = *(*int32)(unsafe.Add(a, uint32(ah+(L^1073741822)<<(uint(aZ)%32))))
	*(*int32)(unsafe.Add(a, uint32(A+cn))) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(ah+(L^1073741821)<<(uint(aZ)%32))))
	*(*int32)(unsafe.Add(a, uint32(A+8))) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(ah+(L^1073741820)<<(uint(aZ)%32))))
	*(*int32)(unsafe.Add(a, uint32(A+12))) = eK
	co = 16
	a0 = L + cn
	if aX&-4 != a0 {
		A = A + co
		L = a0
		aY = aY - co
		goto aF
	}
	if cl == 0 {
		goto d
	}
	cp = a0
	goto C
af:
	cv = cu
	goto ag
ah:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	B = al
	O = a4
	a6 = a5
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	eM = base.B2i32(uint32(int32(uint32(a7)>>24)) <= uint32(k))
	if uint32(int32(uint32(a7)>>24)) <= uint32(k) {
		goto aH
	}
	cx = O - 4
aI:
	*(*int32)(unsafe.Add(a, uint32(a6<<2+cx))) = a7
	cy = a6 + eM
	a8 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	eN = base.B2i32(uint32(int32(uint32(a8)>>24)) <= uint32(k))
	if uint32(int32(uint32(a8)>>24)) <= uint32(k) {
		goto aJ
	}
	cz = O - 8
aK:
	*(*int32)(unsafe.Add(a, uint32(cy<<2+cz))) = a8
	cA = cy + eN
	a9 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	eO = base.B2i32(uint32(int32(uint32(a9)>>24)) <= uint32(k))
	if uint32(int32(uint32(a9)>>24)) <= uint32(k) {
		goto aL
	}
	cB = O - 12
aM:
	*(*int32)(unsafe.Add(a, uint32(cA<<2+cB))) = a9
	cC = cA + eO
	ba = O - 16
	bb = *(*int32)(unsafe.Add(a, uint32(B+12)))
	eP = base.B2i32(uint32(int32(uint32(bb)>>24)) <= uint32(k))
	if uint32(int32(uint32(bb)>>24)) <= uint32(k) {
		goto aN
	}
	cD = ba
aO:
	*(*int32)(unsafe.Add(a, uint32(cC<<2+cD))) = bb
	cE = cC + eP
	bc = B + 16
	if uint32(bc) < uint32(cw) {
		B = bc
		O = ba
		a6 = cE
		goto aG
	}
	am = bc
	bd = ba
	be = cE
	goto ai
aH:
	cx = l2
	goto aI
aJ:
	cz = l2
	goto aK
aL:
	cB = l2
	goto aM
aN:
	cD = l2
	goto aO
aj:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	bf = am
	cH = bd
	bg = be
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = cH - 4
	bi = *(*int32)(unsafe.Add(a, uint32(bf)))
	eQ = base.B2i32(uint32(int32(uint32(bi)>>24)) <= uint32(cG))
	if uint32(int32(uint32(bi)>>24)) <= uint32(cG) {
		goto aQ
	}
	cI = bh
aR:
	*(*int32)(unsafe.Add(a, uint32(bg<<2+cI))) = bi
	cJ = bg + eQ
	bj = bf + 4
	if uint32(bj) < uint32(cF) {
		bf = bj
		cH = bh
		bg = cJ
		goto aP
	}
	bk = bj
	cK = bh
	h = cJ
	goto ak
aQ:
	cI = l2
	goto aR
al:
	eR = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(l2+h<<2))) = eR
	cL = 4
	al = bk + cL
	a4 = cK - cL
	a5 = h + 1
	N = c
	goto ae
am:
	base.MemoryCopy(m, d, l2, an)
	goto an
ao:
	bm = ae + a3
	C = bl
	Q = cN
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(C))) = eS
	cO = 4
	bn = 2
	eT = *(*int32)(unsafe.Add(a, uint32(ak+(Q^1073741822)<<(uint(bn)%32))))
	*(*int32)(unsafe.Add(a, uint32(C+cO))) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(ak+(Q^1073741821)<<(uint(bn)%32))))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(ak+(Q^1073741820)<<(uint(bn)%32))))
	*(*int32)(unsafe.Add(a, uint32(C+12))) = eV
	cP = 16
	bo = Q + cO
	if P&-4 != bo {
		bm = bm - cP
		C = C + cP
		Q = bo
		goto aS
	}
	if cM == 0 {
		goto ar
	}
	cQ = bo
	goto ap
as:
	if uint32(P) < 33 {
		i = P
		f = bl
		goto f
	}
	d = bl
	c = P
	af = aE
	aw = 0
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ep = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | ep
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | ep
	m.StepsLeft = b - 1
	Fn197(m, 8389257, e+16, br)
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
	en = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | en
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | en
	m.StepsLeft = b - 1
	Fn197(m, 8389105, e+16, br)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	e1 = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = int32(uint32(cZ) >> 1)
	*(*int32)(unsafe.Add(a, uint32(v))) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+8)))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+9)))
	m.StepsLeft = b - 1
	Fn535(m, v, 25335236, e2, e3, e4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if uint32(i) <= 7 {
		goto aU
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c3 = 24
	c4 = int32(uint32(fa) >> (uint(c3) % 32))
	fb = *(*int32)(unsafe.Add(a, uint32(f)))
	c5 = int32(uint32(fb) >> (uint(c3) % 32))
	bs = f + base.B2i32(uint32(c5) <= uint32(c4))<<2
	R = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	fc = base.B2i32(uint32(bt) < uint32(bu))
	if uint32(bt) < uint32(bu) {
		goto aV
	}
	c6 = 12
aW:
	c7 = f + c6
	S = *(*int32)(unsafe.Add(a, uint32(c7)))
	o = 24
	fd = base.B2i32(uint32(int32(uint32(S)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))))
	if uint32(int32(uint32(S)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))) {
		goto aX
	}
	c8 = S
aY:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = c8
	if uint32(bt) < uint32(bu) {
		goto aZ
	}
	c9 = 8
a0:
	bv = f + c9
	T = *(*int32)(unsafe.Add(a, uint32(bv)))
	da = f + base.B2i32(uint32(c4) < uint32(c5))<<2
	U = *(*int32)(unsafe.Add(a, uint32(da)))
	p = 24
	fe = base.B2i32(uint32(int32(uint32(T)>>(uint(p)%32))) < uint32(int32(uint32(U)>>(uint(p)%32))))
	if uint32(int32(uint32(T)>>(uint(p)%32))) < uint32(int32(uint32(U)>>(uint(p)%32))) {
		goto a1
	}
	db = U
a2:
	*(*int32)(unsafe.Add(a, uint32(l2))) = db
	if uint32(int32(uint32(S)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))) {
		goto a3
	}
	dc = bs
a4:
	if uint32(int32(uint32(T)>>(uint(p)%32))) < uint32(int32(uint32(U)>>(uint(p)%32))) {
		goto a5
	}
	dd = dc
a6:
	V = *(*int32)(unsafe.Add(a, uint32(dd)))
	if uint32(int32(uint32(T)>>(uint(p)%32))) < uint32(int32(uint32(U)>>(uint(p)%32))) {
		goto a7
	}
	de = bv
a8:
	if uint32(int32(uint32(S)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))) {
		goto a9
	}
	df = de
ba:
	W = *(*int32)(unsafe.Add(a, uint32(df)))
	E = 24
	ff = base.B2i32(uint32(int32(uint32(W)>>(uint(E)%32))) < uint32(int32(uint32(V)>>(uint(E)%32))))
	if uint32(int32(uint32(W)>>(uint(E)%32))) < uint32(int32(uint32(V)>>(uint(E)%32))) {
		goto bb
	}
	dg = W
bc:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = dg
	if uint32(int32(uint32(W)>>(uint(E)%32))) < uint32(int32(uint32(V)>>(uint(E)%32))) {
		goto bd
	}
	dh = V
be:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dh
	di = 2
	dj = n << (uint(di) % 32)
	ap = l2 + dj
	q = dj + f
	fg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dk = 24
	dl = int32(uint32(fg) >> (uint(dk) % 32))
	fh = *(*int32)(unsafe.Add(a, uint32(q)))
	dm = int32(uint32(fh) >> (uint(dk) % 32))
	bw = q + base.B2i32(uint32(dm) <= uint32(dl))<<(uint(di)%32)
	X = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+15)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(q)+11)))
	fi = base.B2i32(uint32(bx) < uint32(by))
	if uint32(bx) < uint32(by) {
		goto bf
	}
	dn = 12
bg:
	do = q + dn
	Y = *(*int32)(unsafe.Add(a, uint32(do)))
	r = 24
	fj = base.B2i32(uint32(int32(uint32(Y)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))))
	if uint32(int32(uint32(Y)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))) {
		goto bh
	}
	dp = Y
bi:
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = dp
	if uint32(bx) < uint32(by) {
		goto bj
	}
	dq = 8
bk:
	bz = q + dq
	Z = *(*int32)(unsafe.Add(a, uint32(bz)))
	dr = q + base.B2i32(uint32(dl) < uint32(dm))<<2
	aa = *(*int32)(unsafe.Add(a, uint32(dr)))
	s = 24
	fk = base.B2i32(uint32(int32(uint32(Z)>>(uint(s)%32))) < uint32(int32(uint32(aa)>>(uint(s)%32))))
	if uint32(int32(uint32(Z)>>(uint(s)%32))) < uint32(int32(uint32(aa)>>(uint(s)%32))) {
		goto bl
	}
	ds = aa
bm:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ds
	if uint32(int32(uint32(Z)>>(uint(s)%32))) < uint32(int32(uint32(aa)>>(uint(s)%32))) {
		goto bn
	}
	dt = bz
bo:
	if uint32(int32(uint32(Y)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))) {
		goto bp
	}
	du = dt
bq:
	ab = *(*int32)(unsafe.Add(a, uint32(du)))
	if uint32(int32(uint32(Y)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))) {
		goto br
	}
	dv = bw
bs:
	if uint32(int32(uint32(Z)>>(uint(s)%32))) < uint32(int32(uint32(aa)>>(uint(s)%32))) {
		goto bt
	}
	dw = dv
bu:
	ac = *(*int32)(unsafe.Add(a, uint32(dw)))
	F = 24
	fl = base.B2i32(uint32(int32(uint32(ab)>>(uint(F)%32))) < uint32(int32(uint32(ac)>>(uint(F)%32))))
	if uint32(int32(uint32(ab)>>(uint(F)%32))) < uint32(int32(uint32(ac)>>(uint(F)%32))) {
		goto bv
	}
	dx = ac
bw:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = dx
	if uint32(int32(uint32(ab)>>(uint(F)%32))) < uint32(int32(uint32(ac)>>(uint(F)%32))) {
		goto bx
	}
	dy = ab
by:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = dy
	t = 4
	goto g
aU:
	e8 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = e8
	c2 = n << 2
	e9 = *(*int32)(unsafe.Add(a, uint32(c2+f)))
	*(*int32)(unsafe.Add(a, uint32(l2+c2))) = e9
	t = 1
	goto g
aV:
	c6 = 8
	goto aW
aX:
	c8 = R
	goto aY
aZ:
	c9 = 12
	goto a0
a1:
	db = T
	goto a2
a3:
	dc = bv
	goto a4
a5:
	dd = da
	goto a6
a7:
	de = bs
	goto a8
a9:
	df = c7
	goto ba
bb:
	dg = V
	goto bc
bd:
	dh = W
	goto be
bf:
	dn = 8
	goto bg
bh:
	dp = X
	goto bi
bj:
	dq = 12
	goto bk
bl:
	ds = Z
	goto bm
bn:
	dt = bw
	goto bo
bp:
	du = do
	goto bq
br:
	dv = bz
	goto bs
bt:
	dw = dr
	goto bu
bv:
	dx = ab
	goto bw
bx:
	dy = ac
	goto by
G:
	bA = t << 2
	bB = t
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = bB << 2
	dD = l2 + dC
	bC = *(*int32)(unsafe.Add(a, uint32(dC+f)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bC
	dE = 24
	dF = int32(uint32(bC) >> (uint(dE) % 32))
	dG = *(*int32)(unsafe.Add(a, uint32(dD-4)))
	if uint32(dF) < uint32(int32(uint32(dG)>>(uint(dE)%32))) {
		goto bA
	}
bB:
	dM = bB + 1
	if dM != n {
		bA = bA + 4
		bB = dM
		goto bz
	}
	goto H
bA:
	aq = bA
	dH = dG
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = l2 + aq
	*(*int32)(unsafe.Add(a, uint32(dI))) = dH
	if aq == 4 {
		dL = l2
		goto bD
	}
	dJ = aq - 4
	dK = *(*int32)(unsafe.Add(a, uint32(dI-8)))
	if uint32(dF) < uint32(int32(uint32(dK)>>24)) {
		aq = dJ
		dH = dK
		goto bC
	}
	dL = l2 + dJ
bD:
	*(*int32)(unsafe.Add(a, uint32(dL))) = bC
	goto bB
I:
	bD = t << 2
	bE = t
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = bE << 2
	dQ = G + dP
	bF = *(*int32)(unsafe.Add(a, uint32(dP+(dN+f))))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bF
	dR = 24
	dS = int32(uint32(bF) >> (uint(dR) % 32))
	dT = *(*int32)(unsafe.Add(a, uint32(dQ-4)))
	if uint32(dS) < uint32(int32(uint32(dT)>>(uint(dR)%32))) {
		goto bF
	}
bG:
	dZ = bE + 1
	if dZ != dO {
		bD = bD + 4
		bE = dZ
		goto bE
	}
	goto J
bF:
	ar = bD
	dU = dT
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = ar + G
	*(*int32)(unsafe.Add(a, uint32(dV))) = dU
	if ar == 4 {
		dY = G
		goto bI
	}
	dW = ar - 4
	dX = *(*int32)(unsafe.Add(a, uint32(dV-8)))
	if uint32(dS) < uint32(int32(uint32(dX)>>24)) {
		ar = dW
		dU = dX
		goto bH
	}
	dY = dW + G
bI:
	*(*int32)(unsafe.Add(a, uint32(dY))) = bF
	goto bG
L:
	d6 = d3
	goto M
N:
	ea = d7
	goto O
P:
	eb = -4
	goto Q
R:
	ed = -4
	goto S
T:
	fo = base.B2i32(uint32(w) < uint32(av))
	if uint32(w) < uint32(av) {
		goto bJ
	}
	ej = au
bK:
	fp = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = fp
	ek = 2
	el = au + base.B2i32(uint32(av) <= uint32(w))<<(uint(ek)%32)
	em = w + fo<<(uint(ek)%32)
	goto U
bJ:
	ej = w
	goto bK
}
func Fn498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var am, bs, i, l, an, ao, ap, aq, ar, n, as, at, q, r, c, bt int32
	var au, h, d, C, av, bu, aw, D, E, F, ax, ay, az, aA, aB, G int32
	var H, aC, aD, aE, aF, e, s, aG, I, aH, o, J, t, bv, bw, aI int32
	var aJ, bx, aK, by, aL, K, L, u, N, aM, aN, bz, aO, bA, j, aP int32
	var aQ, aR, O, aS, aT, v, aU, P, Q, aV, p, R, w, bB, S, T int32
	var f, g, x, aW, k, aX, aY, aZ, bC, U, a0, V, W, a1, y, X int32
	var Y, Z, a2, a3, a4, aa, ab, bD, a5, ac, z, a6, ad, a7, a8, a9 int32
	var ba, bb, bc, bd, be, ae, af, bE, bf, bg, ag, ah, A, ai, aj, bh int32
	var bi, ak, bj, bk, bl, B, al, bm, bn int32
	var bo, bp, bq, br int64
	_ = bt
	am = 0
	bs = m.G0
	i = bs - 336
	m.G0 = i
	bo = 4611686018427387904
	bp = base.I64_extend_i32_u(l1)
	bq = base.I64_div_u_s(bo, bp)
	if 4097 <= uint32(l1) {
		goto j
	}
	ap = 64
	aq = l1 - int32(uint32(l1)>>1)
	if uint32(ap) <= uint32(aq) {
		goto k
	}
	ar = aq
l:
	n = ar
m:
	br = base.I64_extend_i32_u(base.B2i32(bq*bp != bo)) + bq
	as = l0 - 4
	at = l0 + 8
	q = 1
	r = am
	c = am
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = base.B2i32(uint32(c) < uint32(l1))
	if uint32(c) < uint32(l1) {
		goto o
	}
	P = 1
	Q = 0
p:
	if uint32(r) < 2 {
		bk = q
		bl = r
		goto c
	}
	aV = c << 2
	p = q
	R = r
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = R - 1
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(w+(i+270)))))
	if uint32(bB) < uint32(Q) {
		bk = p
		bl = R
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(i+4+w<<2)))
	T = 1
	f = int32(uint32(S) >> (uint(T) % 32))
	g = int32(uint32(p) >> (uint(T) % 32))
	x = f + g
	aW = 0
	if base.B2i32(uint32(x) <= uint32(l3))&base.B2i32((S|p)&T == aW) == aW {
		goto r
	}
	ak = x << 1
s:
	bj = 1
	if uint32(bj) < uint32(w) {
		p = ak
		R = w
		goto q
	}
	B = bj
	al = ak
t:
	*(*uint8)(unsafe.Add(b, uint32(i+270+B))) = uint8(Q)
	*(*int32)(unsafe.Add(b, uint32(i+4+B<<2))) = al
	if uint32(c) < uint32(l1) {
		goto u
	}
	if al&1 == 0 {
		goto v
	}
w:
	m.G0 = i + 336
	m.StepsLeft = a
	return
j:
	l = 1
	an = base.I32_clz(l1|l) ^ 31
	ao = int32(uint32(an)>>(uint(l)%32)) + an&l
	n = int32(uint32(int32(int64(l<<(uint(ao)%32))+int64(int32(uint32(l1)>>(uint(ao)%32))))) >> (uint(l) % 32))
	goto m
k:
	ar = ap
	goto l
o:
	au = c << 2
	h = l0 + au
	d = l1 - c
	if uint32(d) < uint32(n) {
		goto d
	}
	if uint32(d) < 2 {
		goto x
	}
	C = *(*int32)(unsafe.Add(b, uint32(h)+4))
	av = 24
	bu = *(*int32)(unsafe.Add(b, uint32(h)))
	aw = base.B2i32(uint32(int32(uint32(C)>>(uint(av)%32))) < uint32(int32(uint32(bu)>>(uint(av)%32))))
	if aw == 0 {
		goto y
	}
	if d == 2 {
		goto z
	}
	aB = 2
	G = aB
	H = at + c<<(uint(aB)%32)
	aC = C
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = 24
	aE = *(*int32)(unsafe.Add(b, uint32(H)))
	if uint32(int32(uint32(aC)>>(uint(aD)%32))) <= uint32(int32(uint32(aE)>>(uint(aD)%32))) {
		e = G
		goto e
	}
	aF = G + 1
	if d != aF {
		G = aF
		H = H + 4
		aC = aE
		goto A
	}
B:
	e = d
e:
	if uint32(e) < uint32(n) {
		goto d
	}
	if aw == 0 {
		j = e
		goto a
	}
	s = int32(uint32(e) >> 1)
	if s == 0 {
		j = e
		goto a
	}
	aG = e << 2
	I = h + aG
	aH = 0
	if s == 1 {
		L = e
		u = aH
		N = I
		goto f
	}
	o = h
	J = aH
	t = as + (aG + au)
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = *(*int32)(unsafe.Add(b, uint32(t)))
	bw = *(*int32)(unsafe.Add(b, uint32(o)))
	*(*int32)(unsafe.Add(b, uint32(t))) = bw
	*(*int32)(unsafe.Add(b, uint32(o))) = bv
	aI = 2
	aJ = I + (J^1073741822)<<(uint(aI)%32)
	bx = *(*int32)(unsafe.Add(b, uint32(aJ)))
	aK = o + 4
	by = *(*int32)(unsafe.Add(b, uint32(aK)))
	*(*int32)(unsafe.Add(b, uint32(aJ))) = by
	*(*int32)(unsafe.Add(b, uint32(aK))) = bx
	aL = 8
	K = J + aI
	if s&2147483646 != K {
		o = o + aL
		J = K
		t = t - aL
		goto C
	}
	if s&1 == 0 {
		j = e
		goto a
	}
	L = e
	u = K
	N = I
f:
	aM = 2
	aN = h + u<<(uint(aM)%32)
	bz = *(*int32)(unsafe.Add(b, uint32(aN)))
	aO = N + (u^-1)<<(uint(aM)%32)
	bA = *(*int32)(unsafe.Add(b, uint32(aO)))
	*(*int32)(unsafe.Add(b, uint32(aN))) = bA
	*(*int32)(unsafe.Add(b, uint32(aO))) = bz
	j = L
a:
	aP = 1
	v = j<<(uint(aP)%32) | aP
g:
	aU = 1
	P = v
	Q = base.I32_wrap_i64(base.I64_clz(br*base.I64_extend_i32_u(c<<1+int32(uint32(v)>>(uint(aU)%32))) ^ (base.I64_extend_i32_u(c-int32(uint32(q)>>(uint(aU)%32)))+base.I64_extend_i32_u(c))*br))
	goto p
d:
	if uint32(d) < uint32(n) {
		goto D
	}
	aQ = n
E:
	if l4 == 0 {
		v = aQ << 1
		goto g
	}
	aR = 32
	if uint32(aR) <= uint32(d) {
		goto F
	}
	O = d
G:
	aS = 0
	m.StepsLeft = a - 1
	Fn499(m, h, O, l2, l3, aS, aS)
	b = m.M
	a = m.StepsLeft
	aT = 1
	v = O<<(uint(aT)%32) | aT
	goto g
x:
	j = d
	goto a
z:
	L = 2
	u = 0
	N = h + 8
	goto f
y:
	D = 2
	if d == D {
		j = D
		goto a
	}
	E = D
	F = at + c<<2
	ax = C
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = 24
	az = *(*int32)(unsafe.Add(b, uint32(F)))
	if uint32(int32(uint32(az)>>(uint(ay)%32))) < uint32(int32(uint32(ax)>>(uint(ay)%32))) {
		e = E
		goto e
	}
	aA = E + 1
	if d != aA {
		E = aA
		F = F + 4
		ax = az
		goto H
	}
	goto B
D:
	aQ = d
	goto E
F:
	O = aR
	goto G
c:
	B = bl
	al = bk
	goto t
h:
	if p&1 == 0 {
		goto I
	}
J:
	aZ = 0
	if base.B2i32(g == aZ)|base.B2i32(f == aZ) != 0 {
		goto b
	}
	bC = base.B2i32(uint32(g) < uint32(f))
	if uint32(g) < uint32(f) {
		goto K
	}
	U = f
L:
	if uint32(l3) < uint32(U) {
		goto b
	}
	a0 = 2
	V = k + f<<(uint(a0)%32)
	W = U << (uint(a0) % 32)
	if W != 0 {
		goto M
	}
N:
	y = l2 + W
	if bC == 0 {
		goto O
	}
	ad = as + aV
	a7 = y
	a8 = V
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = 4
	ba = a8 - a9
	bb = *(*int32)(unsafe.Add(b, uint32(ba)))
	bc = a7 - a9
	bd = *(*int32)(unsafe.Add(b, uint32(bc)))
	be = 24
	ae = int32(uint32(bd) >> (uint(be) % 32))
	af = int32(uint32(bb) >> (uint(be) % 32))
	bE = base.B2i32(uint32(ae) < uint32(af))
	if uint32(ae) < uint32(af) {
		goto Q
	}
	bf = bd
R:
	*(*int32)(unsafe.Add(b, uint32(ad))) = bf
	bg = 2
	ag = bc + bE<<(uint(bg)%32)
	ah = ba + base.B2i32(uint32(af) <= uint32(ae))<<(uint(bg)%32)
	if ah == k {
		goto S
	}
	if l2 != ag {
		ad = ad - 4
		a7 = ag
		a8 = ah
		goto P
	}
S:
	A = l2
	ai = ag
	aj = ah
i:
	bh = ai - A
	if bh == 0 {
		goto b
	}
	base.MemoryCopy(m, aj, A, bh)
b:
	bi = 1
	ak = x<<(uint(bi)%32) | bi
	goto s
T:
	aX = 1
	m.StepsLeft = a - 1
	Fn499(m, k, f, l2, l3, base.I32_clz(f|aX)<<(uint(aX)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto h
r:
	k = l0 + (c-x)<<2
	if S&1 == 0 {
		goto T
	}
	goto h
I:
	aY = 1
	m.StepsLeft = a - 1
	Fn499(m, k+f<<2, g, l2, l3, base.I32_clz(g|aY)<<(uint(aY)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto J
K:
	U = g
	goto L
M:
	if uint32(g) < uint32(f) {
		goto U
	}
	a1 = k
V:
	base.MemoryCopy(m, l2, a1, W)
	goto N
U:
	a1 = V
	goto V
O:
	X = l2
	Y = V
	Z = k
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(Y)))
	a3 = *(*int32)(unsafe.Add(b, uint32(X)))
	a4 = 24
	aa = int32(uint32(a2) >> (uint(a4) % 32))
	ab = int32(uint32(a3) >> (uint(a4) % 32))
	bD = base.B2i32(uint32(aa) < uint32(ab))
	if uint32(aa) < uint32(ab) {
		goto X
	}
	a5 = a3
Y:
	*(*int32)(unsafe.Add(b, uint32(Z))) = a5
	ac = Z + 4
	z = X + base.B2i32(uint32(ab) <= uint32(aa))<<2
	if z == y {
		A = z
		ai = y
		aj = ac
		goto i
	}
	a6 = Y + bD<<2
	if a6 != l0+aV {
		X = z
		Y = a6
		Z = ac
		goto W
	}
	A = z
	ai = y
	aj = ac
	goto i
X:
	a5 = a2
	goto Y
Q:
	bf = bb
	goto R
u:
	bm = 1
	q = P
	r = B + bm
	c = int32(uint32(P)>>(uint(bm)%32)) + c
	goto n
v:
	bn = 1
	m.StepsLeft = a - 1
	Fn499(m, l0, l1, l2, l3, base.I32_clz(l1|bn)<<(uint(bn)%32)^62, 0)
	b = m.M
	a = m.StepsLeft
	goto w
}
func Fn499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eq, ad, ae, d, c, af, aw, ag, x, y, H, ax, ay, er, es, et int32
	var az, aA, aB, eu, aC, bO, ev, bP, bQ, ew, bR, bS, bT, ex, aD, bU int32
	var ey, bV, bW, ez, bX, bY, bZ, u, aE, b0, b1, eA, aF, ah, ai, aG int32
	var I, aH, b2, b3, b4, j, z, J, aI, aJ, eB, b5, b6, aK, eC, b7 int32
	var b8, aL, eD, b9, ca, aM, aN, eE, cb, cc, aO, aj, aP, aQ, cd, ce int32
	var aR, cf, aS, aT, aU, eF, cg, ch, aV, aW, ci, g, cj, ck, eG, K int32
	var aX, cl, cm, A, L, aY, eH, cn, aZ, eI, eJ, eK, co, a0, cp, cq int32
	var a1, a2, cr, eL, cs, ct, a3, ak, al, a4, a5, N, cu, cv, cw, k int32
	var B, O, a6, a7, eM, cx, cy, a8, eN, cz, cA, a9, eO, cB, cC, ba int32
	var bb, eP, cD, cE, bc, am, bd, be, cF, cG, bf, cH, bg, bh, bi, eQ int32
	var cI, cJ, bj, bk, cK, h, eR, cL, an, P, cM, bl, cN, bm, C, Q int32
	var eS, cO, bn, eT, eU, eV, cP, bo, cQ, cR, bp, bq, cS, eW, cT, cU int32
	var br, eX, e, eY, l, cV, eZ, cW, ao, cX, e0, v, D, cY, cZ, e1 int32
	var e2, c0, e3, e4, e5, c1, e6, e7, i, f, n, e8, c2, e9, fa, c3 int32
	var c4, fb, c5, bs, R, bt, bu, fc, c6, c7, S, o, fd, c8, c9, bv int32
	var T, da, U, p, fe, db, dc, dd, V, de, df, W, E, ff, dg, dh int32
	var di, dj, ap, q, fg, dk, dl, fh, dm, bw, X, bx, by, fi, dn, do int32
	var Y, r, fj, dp, dq, bz, Z, dr, aa, s, fk, ds, dt, du, ab, dv int32
	var dw, ac, F, fl, dx, dy, dz, dA, dB, t, bA, bB, dC, dD, bC, dE int32
	var dF, dG, aq, dH, dI, dJ, dK, dL, dM, dN, G, dO, bD, bE, dP, dQ int32
	var bF, dR, dS, dT, ar, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bG, bH int32
	var bI, bJ, bK, bL, d3, d4, d5, bM, bN, fm, d6, d7, d8, d9, as, at int32
	var fn, ea, eb, ec, ed, ee, ef, w, au, eg, eh, ei, av, fo, ej, fp int32
	var ek, el, em int32
	var en, eo, ep, fq int64
	_, _, _, _, _, _, _, _, _ = fc, fd, fe, ff, fi, fj, fk, fl, fn
	eq = m.G0
	ad = eq - 16
	m.G0 = ad
	if uint32(l1) < 33 {
		goto h
	}
	ae = l2 - 4
	d = l0
	c = l1
	af = l4
	aw = l5
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 0 {
		goto i
	}
	ag = int32(uint32(c) >> 3)
	x = d + ag*28
	y = d + ag<<4
	if 64 <= uint32(c) {
		goto j
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = 24
	bU = int32(uint32(ex) >> (uint(aD) % 32))
	ey = *(*int32)(unsafe.Add(a, uint32(y)))
	bV = int32(uint32(ey) >> (uint(aD) % 32))
	bW = base.B2i32(uint32(bU) < uint32(bV))
	ez = *(*int32)(unsafe.Add(a, uint32(x)))
	bX = int32(uint32(ez) >> (uint(aD) % 32))
	if bW^base.B2i32(uint32(bV) < uint32(bX)) != 0 {
		goto k
	}
	bY = y
l:
	if bW^base.B2i32(uint32(bU) < uint32(bX)) != 0 {
		goto m
	}
	bZ = bY
n:
	u = bZ
o:
	aE = af - 1
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = b0
	b1 = int32(uint32(u-d) >> 2)
	if aw != 0 {
		goto p
	}
q:
	if uint32(l3) < uint32(c) {
		goto c
	}
	aF = c << 2
	ah = l2 + aF
	ai = d
	aG = ah
	I = b1
	aH = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = I - 3
	if uint32(b2) <= uint32(I) {
		goto s
	}
	b3 = 0
t:
	b4 = d + b3<<2
	if uint32(ai) < uint32(b4) {
		goto u
	}
	aj = ai
	aP = aG
	aQ = aH
v:
	cd = d + I<<2
	if uint32(aj) < uint32(cd) {
		goto w
	}
	aW = aj
	ci = aP
	g = aQ
x:
	if c != I {
		goto y
	}
	K = g << 2
	if K != 0 {
		goto z
	}
A:
	aX = c - g
	if c == g {
		goto d
	}
	cl = aX & 3
	cm = 0
	if uint32(g-c) <= 4294967292 {
		goto B
	}
	cp = cm
C:
	cq = cp << 2
	a1 = ae + (aF - cq)
	a2 = d + cq + K
	cr = cl
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = eL
	cs = 4
	ct = cr - 1
	if ct != 0 {
		a1 = a1 - cs
		a2 = a2 + cs
		cr = ct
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
	Fn499(m, d+K, aX, l2, l3, aE, ad+12)
	a = m.M
	b = m.StepsLeft
	if 33 <= uint32(g) {
		c = g
		af = aE
		goto b
	}
	i = g
	f = d
f:
	if uint32(i) < 2 {
		goto a
	}
	n = int32(uint32(i) >> 1)
	if uint32(i) <= 15 {
		goto F
	}
	dz = 2
	dA = l2 + i<<(uint(dz)%32)
	m.StepsLeft = b - 1
	Fn439(m, f, l2, dA)
	a = m.M
	b = m.StepsLeft
	dB = n << (uint(dz) % 32)
	m.StepsLeft = b - 1
	Fn439(m, f+dB, l2+dB, dA+32)
	a = m.M
	b = m.StepsLeft
	t = 8
g:
	if uint32(t) < uint32(n) {
		goto G
	}
H:
	dN = n << 2
	G = l2 + dN
	dO = i - n
	if uint32(t) < uint32(dO) {
		goto I
	}
J:
	d0 = 4
	d1 = i<<2 - d0
	d2 = n
	bG = l2
	bH = G - d0
	bI = l2 + d1
	bJ = d1 + f
	bK = G
	bL = f
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bG)))
	d5 = 24
	bM = int32(uint32(d3) >> (uint(d5) % 32))
	bN = int32(uint32(d4) >> (uint(d5) % 32))
	fm = base.B2i32(uint32(bM) < uint32(bN))
	if uint32(bM) < uint32(bN) {
		goto L
	}
	d6 = d4
M:
	*(*int32)(unsafe.Add(a, uint32(bL))) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bI)))
	d9 = 24
	as = int32(uint32(d8) >> (uint(d9) % 32))
	at = int32(uint32(d7) >> (uint(d9) % 32))
	fn = base.B2i32(uint32(as) < uint32(at))
	if uint32(as) < uint32(at) {
		goto N
	}
	ea = d8
O:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ea
	if uint32(as) < uint32(at) {
		goto P
	}
	eb = 0
Q:
	ec = bH + eb
	if uint32(at) <= uint32(as) {
		goto R
	}
	ed = 0
S:
	ee = bI + ed
	ef = 2
	w = bG + base.B2i32(uint32(bN) <= uint32(bM))<<(uint(ef)%32)
	au = bK + fm<<(uint(ef)%32)
	eg = 4
	eh = bL + eg
	ei = d2 - 1
	if ei != 0 {
		d2 = ei
		bG = w
		bH = ec
		bI = ee
		bJ = bJ - eg
		bK = au
		bL = eh
		goto K
	}
	av = ec + 4
	if i&1 != 0 {
		goto T
	}
	el = au
	em = w
U:
	if base.B2i32(em == av)&base.B2i32(el == ee+4) != 0 {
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
	m.G0 = ad + 16
	m.StepsLeft = b
	return
h:
	i = l1
	f = l0
	goto f
c:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	eY = m.G0
	l = eY - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 25338864
	cV = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(cV)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 25335920
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	eZ = m.G0
	cW = 16
	ao = eZ - cW
	m.G0 = ao
	cX = l + 20
	fq = *(*int64)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = cX
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = fq
	e0 = m.G0
	v = e0 - cW
	m.G0 = v
	D = ao + 4
	cY = *(*int32)(unsafe.Add(a, uint32(D)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if cZ&cV != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = D
	e5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+8)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+9)))
	m.StepsLeft = b - 1
	Fn535(m, v, 25335264, e5, e6, e7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	br = 25335936
	eX = m.G0
	e = eX - 32
	m.G0 = e
	if uint32(h) <= uint32(c) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	eo = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | eo
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | eo
	m.StepsLeft = b - 1
	Fn197(m, 8389200, e+16, br)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn498(m, d, c, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	if 8 <= uint32(ag) {
		goto Y
	}
	az = d
	aA = y
	aB = x
Z:
	eu = *(*int32)(unsafe.Add(a, uint32(az)))
	aC = 24
	bO = int32(uint32(eu) >> (uint(aC) % 32))
	ev = *(*int32)(unsafe.Add(a, uint32(aA)))
	bP = int32(uint32(ev) >> (uint(aC) % 32))
	bQ = base.B2i32(uint32(bO) < uint32(bP))
	ew = *(*int32)(unsafe.Add(a, uint32(aB)))
	bR = int32(uint32(ew) >> (uint(aC) % 32))
	if bQ^base.B2i32(uint32(bP) < uint32(bR)) != 0 {
		goto aa
	}
	bS = aA
ab:
	if bQ^base.B2i32(uint32(bO) < uint32(bR)) != 0 {
		goto ac
	}
	bT = bS
ad:
	u = bT
	goto o
Y:
	H = int32(uint32(ag) >> 3)
	ax = H << 4
	ay = H * 28
	m.StepsLeft = b - 1
	er = Fn438(m, d, d+ax, d+ay, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	es = Fn438(m, y, y+ax, y+ay, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	et = Fn438(m, x, x+ax, x+ay, H)
	a = m.M
	b = m.StepsLeft
	az = er
	aA = es
	aB = et
	goto Z
aa:
	bS = aB
	goto ab
ac:
	bT = az
	goto ad
k:
	bY = x
	goto l
m:
	bZ = d
	goto n
e:
	if uint32(l3) < uint32(c) {
		goto c
	}
	a3 = c << 2
	ak = l2 + a3
	al = d
	a4 = ak
	a5 = 0
	N = b1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = N - 3
	if uint32(cu) <= uint32(N) {
		goto af
	}
	cv = 0
ag:
	cw = d + cv<<2
	if uint32(al) < uint32(cw) {
		goto ah
	}
	am = al
	bd = a4
	be = a5
ai:
	cF = d + N<<2
	if uint32(am) < uint32(cF) {
		goto aj
	}
	bk = am
	cK = bd
	h = be
ak:
	if c != N {
		goto al
	}
	an = h << 2
	if an != 0 {
		goto am
	}
an:
	if c == h {
		goto a
	}
	P = c - h
	cM = P & 3
	bl = d + an
	cN = 0
	if uint32(h-c) <= 4294967292 {
		goto ao
	}
	cQ = cN
ap:
	cR = cQ << 2
	bp = ae - cR + a3
	bq = d + cR + an
	cS = cM
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = eW
	cT = 4
	cU = cS - 1
	if cU != 0 {
		bp = bp - cT
		bq = bq + cT
		cS = cU
		goto aq
	}
ar:
	if uint32(h) <= uint32(c) {
		goto as
	}
	goto W
p:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+3)))
	if uint32(int32(uint32(b0)>>24)) <= uint32(eA) {
		goto e
	}
	goto q
s:
	b3 = b2
	goto t
u:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	z = ai
	J = aG
	aI = aH
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	eB = base.B2i32(uint32(int32(uint32(aJ)>>24)) < uint32(j))
	if uint32(int32(uint32(aJ)>>24)) < uint32(j) {
		goto au
	}
	b5 = J - 4
av:
	*(*int32)(unsafe.Add(a, uint32(aI<<2+b5))) = aJ
	b6 = aI + eB
	aK = *(*int32)(unsafe.Add(a, uint32(z+4)))
	eC = base.B2i32(uint32(int32(uint32(aK)>>24)) < uint32(j))
	if uint32(int32(uint32(aK)>>24)) < uint32(j) {
		goto aw
	}
	b7 = J - 8
ax:
	*(*int32)(unsafe.Add(a, uint32(b6<<2+b7))) = aK
	b8 = b6 + eC
	aL = *(*int32)(unsafe.Add(a, uint32(z+8)))
	eD = base.B2i32(uint32(int32(uint32(aL)>>24)) < uint32(j))
	if uint32(int32(uint32(aL)>>24)) < uint32(j) {
		goto ay
	}
	b9 = J - 12
az:
	*(*int32)(unsafe.Add(a, uint32(b8<<2+b9))) = aL
	ca = b8 + eD
	aM = J - 16
	aN = *(*int32)(unsafe.Add(a, uint32(z+12)))
	eE = base.B2i32(uint32(int32(uint32(aN)>>24)) < uint32(j))
	if uint32(int32(uint32(aN)>>24)) < uint32(j) {
		goto aA
	}
	cb = aM
aB:
	*(*int32)(unsafe.Add(a, uint32(ca<<2+cb))) = aN
	cc = ca + eE
	aO = z + 16
	if uint32(aO) < uint32(b4) {
		z = aO
		J = aM
		aI = cc
		goto at
	}
	aj = aO
	aP = aM
	aQ = cc
	goto v
au:
	b5 = l2
	goto av
aw:
	b7 = l2
	goto ax
ay:
	b9 = l2
	goto az
aA:
	cb = l2
	goto aB
w:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	aR = aj
	cf = aP
	aS = aQ
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = cf - 4
	aU = *(*int32)(unsafe.Add(a, uint32(aR)))
	eF = base.B2i32(uint32(int32(uint32(aU)>>24)) < uint32(ce))
	if uint32(int32(uint32(aU)>>24)) < uint32(ce) {
		goto aD
	}
	cg = aT
aE:
	*(*int32)(unsafe.Add(a, uint32(aS<<2+cg))) = aU
	ch = aS + eF
	aV = aR + 4
	if uint32(aV) < uint32(cd) {
		aR = aV
		cf = aT
		aS = ch
		goto aC
	}
	aW = aV
	ci = aT
	g = ch
	goto x
aD:
	cg = l2
	goto aE
y:
	cj = 4
	ck = ci - cj
	eG = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(ck+g<<2))) = eG
	ai = aW + cj
	aG = ck
	I = c
	aH = g
	goto r
z:
	base.MemoryCopy(m, d, l2, K)
	goto A
B:
	A = d + K
	L = cm
	aY = ae + aF
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(A))) = eH
	cn = 4
	aZ = 2
	eI = *(*int32)(unsafe.Add(a, uint32(ah+(L^1073741822)<<(uint(aZ)%32))))
	*(*int32)(unsafe.Add(a, uint32(A+cn))) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(ah+(L^1073741821)<<(uint(aZ)%32))))
	*(*int32)(unsafe.Add(a, uint32(A+8))) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(ah+(L^1073741820)<<(uint(aZ)%32))))
	*(*int32)(unsafe.Add(a, uint32(A+12))) = eK
	co = 16
	a0 = L + cn
	if aX&-4 != a0 {
		A = A + co
		L = a0
		aY = aY - co
		goto aF
	}
	if cl == 0 {
		goto d
	}
	cp = a0
	goto C
af:
	cv = cu
	goto ag
ah:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	B = al
	O = a4
	a6 = a5
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	eM = base.B2i32(uint32(int32(uint32(a7)>>24)) <= uint32(k))
	if uint32(int32(uint32(a7)>>24)) <= uint32(k) {
		goto aH
	}
	cx = O - 4
aI:
	*(*int32)(unsafe.Add(a, uint32(a6<<2+cx))) = a7
	cy = a6 + eM
	a8 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	eN = base.B2i32(uint32(int32(uint32(a8)>>24)) <= uint32(k))
	if uint32(int32(uint32(a8)>>24)) <= uint32(k) {
		goto aJ
	}
	cz = O - 8
aK:
	*(*int32)(unsafe.Add(a, uint32(cy<<2+cz))) = a8
	cA = cy + eN
	a9 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	eO = base.B2i32(uint32(int32(uint32(a9)>>24)) <= uint32(k))
	if uint32(int32(uint32(a9)>>24)) <= uint32(k) {
		goto aL
	}
	cB = O - 12
aM:
	*(*int32)(unsafe.Add(a, uint32(cA<<2+cB))) = a9
	cC = cA + eO
	ba = O - 16
	bb = *(*int32)(unsafe.Add(a, uint32(B+12)))
	eP = base.B2i32(uint32(int32(uint32(bb)>>24)) <= uint32(k))
	if uint32(int32(uint32(bb)>>24)) <= uint32(k) {
		goto aN
	}
	cD = ba
aO:
	*(*int32)(unsafe.Add(a, uint32(cC<<2+cD))) = bb
	cE = cC + eP
	bc = B + 16
	if uint32(bc) < uint32(cw) {
		B = bc
		O = ba
		a6 = cE
		goto aG
	}
	am = bc
	bd = ba
	be = cE
	goto ai
aH:
	cx = l2
	goto aI
aJ:
	cz = l2
	goto aK
aL:
	cB = l2
	goto aM
aN:
	cD = l2
	goto aO
aj:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	bf = am
	cH = bd
	bg = be
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = cH - 4
	bi = *(*int32)(unsafe.Add(a, uint32(bf)))
	eQ = base.B2i32(uint32(int32(uint32(bi)>>24)) <= uint32(cG))
	if uint32(int32(uint32(bi)>>24)) <= uint32(cG) {
		goto aQ
	}
	cI = bh
aR:
	*(*int32)(unsafe.Add(a, uint32(bg<<2+cI))) = bi
	cJ = bg + eQ
	bj = bf + 4
	if uint32(bj) < uint32(cF) {
		bf = bj
		cH = bh
		bg = cJ
		goto aP
	}
	bk = bj
	cK = bh
	h = cJ
	goto ak
aQ:
	cI = l2
	goto aR
al:
	eR = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(l2+h<<2))) = eR
	cL = 4
	al = bk + cL
	a4 = cK - cL
	a5 = h + 1
	N = c
	goto ae
am:
	base.MemoryCopy(m, d, l2, an)
	goto an
ao:
	bm = ae + a3
	C = bl
	Q = cN
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(C))) = eS
	cO = 4
	bn = 2
	eT = *(*int32)(unsafe.Add(a, uint32(ak+(Q^1073741822)<<(uint(bn)%32))))
	*(*int32)(unsafe.Add(a, uint32(C+cO))) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(ak+(Q^1073741821)<<(uint(bn)%32))))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(ak+(Q^1073741820)<<(uint(bn)%32))))
	*(*int32)(unsafe.Add(a, uint32(C+12))) = eV
	cP = 16
	bo = Q + cO
	if P&-4 != bo {
		bm = bm - cP
		C = C + cP
		Q = bo
		goto aS
	}
	if cM == 0 {
		goto ar
	}
	cQ = bo
	goto ap
as:
	if uint32(P) < 33 {
		i = P
		f = bl
		goto f
	}
	d = bl
	c = P
	af = aE
	aw = 0
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ep = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | ep
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | ep
	m.StepsLeft = b - 1
	Fn197(m, 8389257, e+16, br)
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
	en = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | en
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | en
	m.StepsLeft = b - 1
	Fn197(m, 8389105, e+16, br)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	e1 = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = int32(uint32(cZ) >> 1)
	*(*int32)(unsafe.Add(a, uint32(v))) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+8)))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+9)))
	m.StepsLeft = b - 1
	Fn535(m, v, 25335236, e2, e3, e4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if uint32(i) <= 7 {
		goto aU
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c3 = 24
	c4 = int32(uint32(fa) >> (uint(c3) % 32))
	fb = *(*int32)(unsafe.Add(a, uint32(f)))
	c5 = int32(uint32(fb) >> (uint(c3) % 32))
	bs = f + base.B2i32(uint32(c5) <= uint32(c4))<<2
	R = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	fc = base.B2i32(uint32(bt) < uint32(bu))
	if uint32(bt) < uint32(bu) {
		goto aV
	}
	c6 = 12
aW:
	c7 = f + c6
	S = *(*int32)(unsafe.Add(a, uint32(c7)))
	o = 24
	fd = base.B2i32(uint32(int32(uint32(S)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))))
	if uint32(int32(uint32(S)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))) {
		goto aX
	}
	c8 = S
aY:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = c8
	if uint32(bt) < uint32(bu) {
		goto aZ
	}
	c9 = 8
a0:
	bv = f + c9
	T = *(*int32)(unsafe.Add(a, uint32(bv)))
	da = f + base.B2i32(uint32(c4) < uint32(c5))<<2
	U = *(*int32)(unsafe.Add(a, uint32(da)))
	p = 24
	fe = base.B2i32(uint32(int32(uint32(T)>>(uint(p)%32))) < uint32(int32(uint32(U)>>(uint(p)%32))))
	if uint32(int32(uint32(T)>>(uint(p)%32))) < uint32(int32(uint32(U)>>(uint(p)%32))) {
		goto a1
	}
	db = U
a2:
	*(*int32)(unsafe.Add(a, uint32(l2))) = db
	if uint32(int32(uint32(S)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))) {
		goto a3
	}
	dc = bs
a4:
	if uint32(int32(uint32(T)>>(uint(p)%32))) < uint32(int32(uint32(U)>>(uint(p)%32))) {
		goto a5
	}
	dd = dc
a6:
	V = *(*int32)(unsafe.Add(a, uint32(dd)))
	if uint32(int32(uint32(T)>>(uint(p)%32))) < uint32(int32(uint32(U)>>(uint(p)%32))) {
		goto a7
	}
	de = bv
a8:
	if uint32(int32(uint32(S)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))) {
		goto a9
	}
	df = de
ba:
	W = *(*int32)(unsafe.Add(a, uint32(df)))
	E = 24
	ff = base.B2i32(uint32(int32(uint32(W)>>(uint(E)%32))) < uint32(int32(uint32(V)>>(uint(E)%32))))
	if uint32(int32(uint32(W)>>(uint(E)%32))) < uint32(int32(uint32(V)>>(uint(E)%32))) {
		goto bb
	}
	dg = W
bc:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = dg
	if uint32(int32(uint32(W)>>(uint(E)%32))) < uint32(int32(uint32(V)>>(uint(E)%32))) {
		goto bd
	}
	dh = V
be:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dh
	di = 2
	dj = n << (uint(di) % 32)
	ap = l2 + dj
	q = dj + f
	fg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dk = 24
	dl = int32(uint32(fg) >> (uint(dk) % 32))
	fh = *(*int32)(unsafe.Add(a, uint32(q)))
	dm = int32(uint32(fh) >> (uint(dk) % 32))
	bw = q + base.B2i32(uint32(dm) <= uint32(dl))<<(uint(di)%32)
	X = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+15)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(q)+11)))
	fi = base.B2i32(uint32(bx) < uint32(by))
	if uint32(bx) < uint32(by) {
		goto bf
	}
	dn = 12
bg:
	do = q + dn
	Y = *(*int32)(unsafe.Add(a, uint32(do)))
	r = 24
	fj = base.B2i32(uint32(int32(uint32(Y)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))))
	if uint32(int32(uint32(Y)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))) {
		goto bh
	}
	dp = Y
bi:
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = dp
	if uint32(bx) < uint32(by) {
		goto bj
	}
	dq = 8
bk:
	bz = q + dq
	Z = *(*int32)(unsafe.Add(a, uint32(bz)))
	dr = q + base.B2i32(uint32(dl) < uint32(dm))<<2
	aa = *(*int32)(unsafe.Add(a, uint32(dr)))
	s = 24
	fk = base.B2i32(uint32(int32(uint32(Z)>>(uint(s)%32))) < uint32(int32(uint32(aa)>>(uint(s)%32))))
	if uint32(int32(uint32(Z)>>(uint(s)%32))) < uint32(int32(uint32(aa)>>(uint(s)%32))) {
		goto bl
	}
	ds = aa
bm:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ds
	if uint32(int32(uint32(Z)>>(uint(s)%32))) < uint32(int32(uint32(aa)>>(uint(s)%32))) {
		goto bn
	}
	dt = bz
bo:
	if uint32(int32(uint32(Y)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))) {
		goto bp
	}
	du = dt
bq:
	ab = *(*int32)(unsafe.Add(a, uint32(du)))
	if uint32(int32(uint32(Y)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))) {
		goto br
	}
	dv = bw
bs:
	if uint32(int32(uint32(Z)>>(uint(s)%32))) < uint32(int32(uint32(aa)>>(uint(s)%32))) {
		goto bt
	}
	dw = dv
bu:
	ac = *(*int32)(unsafe.Add(a, uint32(dw)))
	F = 24
	fl = base.B2i32(uint32(int32(uint32(ab)>>(uint(F)%32))) < uint32(int32(uint32(ac)>>(uint(F)%32))))
	if uint32(int32(uint32(ab)>>(uint(F)%32))) < uint32(int32(uint32(ac)>>(uint(F)%32))) {
		goto bv
	}
	dx = ac
bw:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = dx
	if uint32(int32(uint32(ab)>>(uint(F)%32))) < uint32(int32(uint32(ac)>>(uint(F)%32))) {
		goto bx
	}
	dy = ab
by:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = dy
	t = 4
	goto g
aU:
	e8 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = e8
	c2 = n << 2
	e9 = *(*int32)(unsafe.Add(a, uint32(c2+f)))
	*(*int32)(unsafe.Add(a, uint32(l2+c2))) = e9
	t = 1
	goto g
aV:
	c6 = 8
	goto aW
aX:
	c8 = R
	goto aY
aZ:
	c9 = 12
	goto a0
a1:
	db = T
	goto a2
a3:
	dc = bv
	goto a4
a5:
	dd = da
	goto a6
a7:
	de = bs
	goto a8
a9:
	df = c7
	goto ba
bb:
	dg = V
	goto bc
bd:
	dh = W
	goto be
bf:
	dn = 8
	goto bg
bh:
	dp = X
	goto bi
bj:
	dq = 12
	goto bk
bl:
	ds = Z
	goto bm
bn:
	dt = bw
	goto bo
bp:
	du = do
	goto bq
br:
	dv = bz
	goto bs
bt:
	dw = dr
	goto bu
bv:
	dx = ab
	goto bw
bx:
	dy = ac
	goto by
G:
	bA = t << 2
	bB = t
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = bB << 2
	dD = l2 + dC
	bC = *(*int32)(unsafe.Add(a, uint32(dC+f)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bC
	dE = 24
	dF = int32(uint32(bC) >> (uint(dE) % 32))
	dG = *(*int32)(unsafe.Add(a, uint32(dD-4)))
	if uint32(dF) < uint32(int32(uint32(dG)>>(uint(dE)%32))) {
		goto bA
	}
bB:
	dM = bB + 1
	if dM != n {
		bA = bA + 4
		bB = dM
		goto bz
	}
	goto H
bA:
	aq = bA
	dH = dG
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = l2 + aq
	*(*int32)(unsafe.Add(a, uint32(dI))) = dH
	if aq == 4 {
		dL = l2
		goto bD
	}
	dJ = aq - 4
	dK = *(*int32)(unsafe.Add(a, uint32(dI-8)))
	if uint32(dF) < uint32(int32(uint32(dK)>>24)) {
		aq = dJ
		dH = dK
		goto bC
	}
	dL = l2 + dJ
bD:
	*(*int32)(unsafe.Add(a, uint32(dL))) = bC
	goto bB
I:
	bD = t << 2
	bE = t
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = bE << 2
	dQ = G + dP
	bF = *(*int32)(unsafe.Add(a, uint32(dP+(dN+f))))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bF
	dR = 24
	dS = int32(uint32(bF) >> (uint(dR) % 32))
	dT = *(*int32)(unsafe.Add(a, uint32(dQ-4)))
	if uint32(dS) < uint32(int32(uint32(dT)>>(uint(dR)%32))) {
		goto bF
	}
bG:
	dZ = bE + 1
	if dZ != dO {
		bD = bD + 4
		bE = dZ
		goto bE
	}
	goto J
bF:
	ar = bD
	dU = dT
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = ar + G
	*(*int32)(unsafe.Add(a, uint32(dV))) = dU
	if ar == 4 {
		dY = G
		goto bI
	}
	dW = ar - 4
	dX = *(*int32)(unsafe.Add(a, uint32(dV-8)))
	if uint32(dS) < uint32(int32(uint32(dX)>>24)) {
		ar = dW
		dU = dX
		goto bH
	}
	dY = dW + G
bI:
	*(*int32)(unsafe.Add(a, uint32(dY))) = bF
	goto bG
L:
	d6 = d3
	goto M
N:
	ea = d7
	goto O
P:
	eb = -4
	goto Q
R:
	ed = -4
	goto S
T:
	fo = base.B2i32(uint32(w) < uint32(av))
	if uint32(w) < uint32(av) {
		goto bJ
	}
	ej = au
bK:
	fp = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = fp
	ek = 2
	el = au + base.B2i32(uint32(av) <= uint32(w))<<(uint(ek)%32)
	em = w + fo<<(uint(ek)%32)
	goto U
bJ:
	ej = w
	goto bK
}
func Fn1830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fd, c, r, fe, ff, fg, cj, fh, fi, fj, P, fk, fl, fm, fn, fo int32
	var aU, ck, fp, fq, ac, aV, fr, cl, aW, aX, aY, fs, ft, fu, aZ, a0 int32
	var fv, cm, fw, fx, fy, fz, fA, ad, fB, cn, co, cp, fC, cq, a1, cr int32
	var cs, fD, fE, fF, a2, ae, ct, cu, fG, cv, cw, cx, cy, a3, cz, fH int32
	var cA, a4, fI, fJ, fK, fL, cB, cC, Q, a5, fM, h, cD, a6, fN, f int32
	var cE, fO, a7, cF, fP, fQ, cG, fR, fS, fT, fU, cH, cI, fV, a8, a9 int32
	var fW, e, fX, fY, u, fZ, f0, f1, f2, f3, f4, cJ, f5, f6, f7, f8 int32
	var cK, cL, cM, f9, cN, ga, gb, gc, gd, ge, ba, gf, gg, gh, gi, gj int32
	var C, gk, gl, gm, gn, gp, R, gq, gr, cO, cP, gs, S, cQ, T, gt int32
	var j, U, gu, cR, bb, af, cS, gv, cT, gw, bc, gx, V, cU, cV, bd int32
	var cW, gy, gz, cX, gA, gB, gC, gD, s, gE, cY, be, cZ, gF, c0, gG int32
	var c1, bf, c2, gH, gI, c3, c4, gJ, ag, bg, c5, gK, bh, gL, g, bi int32
	var gM, gN, bj, gO, gP, c6, gQ, gR, c7, c8, gS, gT, ah, gU, ai, gV int32
	var gW, gX, gY, bk, gZ, g0, k, g1, g2, bl, c9, g3, o, g4, da, db int32
	var W, g5, bm, v, bn, g6, g7, dc, dd, g8, g9, ha, hb, hc, hd, bo int32
	var he, hf, hg, de, df, hh, bp, dg, hi, X, aj, hj, bq, hk, hl, hm int32
	var hn, ho, hp, hq, hr, hs, dh, ht, di, dj, dk, ak, al, dl, dm, br int32
	var bs, hu, dn, bt, am, i, hv, w, bu, do, bv, D, dp, hw, hx, dq int32
	var bw, bx, by, dr, hy, hz, hA, hB, hC, ds, t, hD, hE, hF, x, dt int32
	var hG, hH, hI, du, hJ, dv, hK, d, bz, hL, Y, hM, hN, an, dw, hO int32
	var ao, dx, bA, dy, dz, bB, dA, dB, bC, E, bD, hP, hQ, bE, ap, dC int32
	var hR, aq, dD, ar, dE, as, bF, dF, hS, hT, bG, dG, hU, hV, bH, at int32
	var dH, bI, bJ, hW, hX, bK, hY, dI, dJ, hZ, dK, h0, bL, bM, dL, dM int32
	var F, bN, h1, h2, bO, au, dN, h3, av, dO, aw, dP, ax, bP, dQ, h4 int32
	var h5, bQ, h6, dR, h7, h8, dS, h9, p, ia, ib, dT, n, dU, dV, ic int32
	var id, ie, ig, dW, ih, ii, ij, ik, il, im, in, io, dX, ip, iq, ay int32
	var ir, is, y, it, dY, iu, G, az, aA, iv, iw, ix, dZ, iy, d0, d1 int32
	var bR, d2, iz, d3, d4, d5, bS, Z, iA, d6, d7, iB, d8, iC, iD, d9 int32
	var bT, iE, bU, bV, ea, iF, eb, ec, ed, iG, bW, bX, H, ee, ef, iH int32
	var aB, eg, bY, eh, ei, bZ, ej, ek, b0, I, b1, iI, iJ, b2, aC, el int32
	var iK, aD, em, aE, en, aF, b3, eo, iL, iM, b4, iN, iO, iP, J, aG int32
	var iQ, ep, eq, iR, er, q, z, A, b5, iS, iT, iU, es, et, iV, eu int32
	var iW, b6, b7, ev, ew, K, b8, iX, iY, b9, aH, ex, iZ, aI, ey, aJ int32
	var ez, aK, ca, eA, i0, i1, cb, i2, eB, i3, i4, eC, B, aL, cc, i5 int32
	var i6, aM, aN, eD, i7, i8, i9, L, eE, eF, eG, eH, aO, aP, eI, eJ int32
	var eK, ja, aQ, cd, jb, eL, l, eM, aa, ce, eN, eO, ab, eP, jc, jd int32
	var eQ, aR, eR, eS, je, eT, cf, eU, eV, N, jf, jg, jh, ji, jj, jk int32
	var eW, jl, O, jm, jn, cg, jo, jp, jq, jr, aS, js, eX, jt, aT, ju int32
	var ch, eY, eZ, e0, e1, e2, e3, jv, e4, e5, jw, jx, e6, jy, jz, ci int64
	var e7, e8, jA, jB, jC, e9, fa, jD, jE, fb, jF, jG, jH, fc, jI, jJ int64
	var jK int64
	_, _, _ = fi, fl, jo
	fd = m.G0
	c = fd - 192
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	if r != 0 {
		goto U
	}
V:
	if l1 != 0 {
		goto W
	}
	aU = 8637704
X:
	ch = *(*int64)(unsafe.Add(a, uint32(aU)))
	eY = ch & -4294967296
	if eY == -498216206336 {
		goto Y
	}
	if ch&-17179869184 == -532575944704 {
		goto Z
	}
	m.StepsLeft = b - 1
	fq = Fn6871(m, l0, aU)
	a = m.M
	b = m.StepsLeft
	ac = fq
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ac
	aV = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aV
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cl = c + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fr
	aW = 0
	if ac == aW {
		O = aW
		goto d
	}
	aX = c + 28
	aY = *(*int32)(unsafe.Add(a, uint32(ac)))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+4)))
	if fs&16 == 0 {
		goto c
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+8)))
	if ft&4 != 0 {
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(fu)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if a0 != 0 {
		goto ab
	}
	if aZ == 25380952 {
		goto c
	}
	ad = c + 20
u:
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 88 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = l0 | 1
	cn = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cn
	co = 56
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l0 + co
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fB
	cp = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cp
	eZ = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = eZ
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fC
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cp
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eZ
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + co
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c + 72
	cq = *(*int32)(unsafe.Add(a, uint32(aX)))
	a1 = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	cs = 3
	if cr&cs != cs {
		goto b
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+4)))
	if fD&16 == 0 {
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(fE-12)))
	if fF != 0 {
		goto b
	}
	a2 = cr & -4
	e0 = *(*int64)(unsafe.Add(a, uint32(a2+16)))
	ae = base.I32_wrap_i64(e0)
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+38)))
	if ct&3 != 1 {
		goto b
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+36)))
	if cu == 0 {
		Q = a2
		goto v
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	cv = fG << 2
	cw = 40
	if e0&-4294967296 == -523986010112 {
		goto ac
	}
	cx = ae + cw
ad:
	cy = a1
	a3 = cv + cx + ct<<26>>31&cv
	cz = cu << 2
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(fH)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(cA)))
	fI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4 != fI {
		goto b
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+4)))
	if fJ&16 == 0 {
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(fK-12)))
	if fL != 0 {
		goto b
	}
	cB = 4
	cC = cz - cB
	if cC != 0 {
		cy = a4
		a3 = a3 + cB
		cz = cC
		goto ae
	}
	Q = a2
v:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 44
	if Q == 0 {
		goto w
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(Q+16)))
	a5 = base.I32_wrap_i64(e1)
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+38)))
	if fM&80 == 0 {
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	cD = 40
	if e1&-4294967296 == -523986010112 {
		goto af
	}
	a6 = a5 + cD
ag:
	fN = m.G0
	f = fN - 32
	m.G0 = f
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fO = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	a7 = *(*int32)(unsafe.Add(a, uint32(fO+56)))
	cF = *(*int32)(unsafe.Add(a, uint32(a7)+872))
	if cF != 0 {
		goto ah
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a7)+32))
	if fQ != 0 {
		goto ai
	}
	cG = cE + 72
	m.StepsLeft = b - 1
	fR = Fn6632(m, l0, cG, 4, 1)
	a = m.M
	b = m.StepsLeft
	if fR == 0 {
		goto aj
	}
	fT = *(*int32)(unsafe.Add(a, uint32(cG)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT+56)))
	cH = fU
ak:
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = cI
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l0 + 12
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 20
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = fV
	a8 = 0
	if cI == a8 {
		R = a8
		goto l
	}
	a9 = 0
	fW = m.G0
	e = fW - 48
	m.G0 = e
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fY = *(*int32)(unsafe.Add(a, uint32(f+28)))
	m.StepsLeft = b - 1
	u = Fn5881(m, l0, 25358736, fX, fY, a9, 512)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fZ
	if u == a9 {
		C = a9
		goto m
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if f0&15 != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l0 + 48
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[0])))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+1004))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = f4
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e + 36
	cJ = 44
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l0 + cJ
	f5 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e + 24
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f7 & 15
	f8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f8
	cK = 0
	cL = e + 32
	cM = 20
	m.StepsLeft = b - 1
	f9 = Fn5466(m, l0, cL, e+cM, e+cJ, cM, e+16)
	a = m.M
	b = m.StepsLeft
	if f9 != 0 {
		goto am
	}
	ba = cK
an:
	gf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	gg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(e)+36))
	gi = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gi
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ba
	if ba == 0 {
		C = cK
		goto m
	}
	m.StepsLeft = b - 1
	Fn5903(m, l0, e+12)
	a = m.M
	b = m.StepsLeft
	gj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = gj
m:
	gk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gl
	m.G0 = e + 48
	if C == 0 {
		R = a8
		goto l
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	gp = *(*int32)(unsafe.Add(a, uint32(gn+56)))
	*(*int32)(unsafe.Add(a, uint32(gp)+872)) = C
	R = C
l:
	gq = *(*int32)(unsafe.Add(a, uint32(f)+20))
	gr = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gr
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = R
	cO = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cP
	if R != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	t = 0
e:
	m.G0 = f + 32
	if t != 0 {
		goto ao
	}
ap:
	hD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hE
	N = base.B2i32(t != 0)
g:
	jf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	jg = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(jh))) = ji
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 8637672
	jj = *(*int32)(unsafe.Add(a, uint32(c)+92))
	jk = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jk
	eW = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if eW == cn {
		O = N
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, eW)
	a = m.M
	b = m.StepsLeft
	O = N
d:
	jm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jn
	cg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cg != 0 {
		goto aq
	}
ar:
	m.G0 = c + 192
	m.StepsLeft = b
	return O
U:
	fe = 8429958
	ff = 8430843
	fg = c + 32
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	fh = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(fh) <= uint32(cj) {
		goto as
	}
at:
	fi = 4
	fj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+4))))
	P = fj + cj*40
	fk = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P))), uint32(fe))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P)+4)), uint32(ff))
	fl = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P)+8)), uint32(fg))
	fm = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P)+32)), uint32(fm))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P)+24)), uint32(fk))
	fn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+8))))
	fo = fn + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+8)), uint32(fo))
	goto V
as:
	m.StepsLeft = b - 1
	Fn5250(m, r)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	eX = 0
	jt = m.G0
	aT = jt - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = eX
	*(*int32)(unsafe.Add(a, uint32(aT))) = eX
	m.StepsLeft = b - 1
	ju = Fn10873(m, 8584077, aT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = ju
	base.Wasm_trap_unreachable()
	for {
	}
av:
	jr = m.G0
	aS = jr - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(aS))) = Z
	m.StepsLeft = b - 1
	js = Fn10873(m, 8584077, aS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = js
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aU = l2 + 16
	goto X
Y:
	ac = base.I32_wrap_i64(ch)
	goto aa
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8428180
	if eY == -532575944704 {
		goto ax
	}
	ck = 8529440
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fp
	O = 0
	goto d
ax:
	ck = 8480040
	goto ay
c:
	m.StepsLeft = b - 1
	jl = Fn1832(m, l0, aX, 8, l2)
	a = m.M
	b = m.StepsLeft
	O = jl
	goto d
az:
	m.StepsLeft = b - 1
	fw = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, l0, aX)
	a = m.M
	b = m.StepsLeft
	if fw == 0 {
		O = aW
		goto d
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(fy)+8)))
	if fz&4 != 0 {
		goto c
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aV)))
	ad = fA
	goto u
ab:
	if aZ == 25380952 {
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if fv != 0 {
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if cm != 0 {
		goto az
	}
	ad = cl
	goto u
b:
	Q = 0
	goto v
ac:
	cx = cw
	goto ad
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	hF = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(hF)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	hG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	if dt == hG {
		goto aA
	}
	du = dt
aB:
	hJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	dv = hJ + du<<3
	*(*int32)(unsafe.Add(a, uint32(dv))) = 669
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = c + 44
	hK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2]))) = hK + 1
aC:
	d = c + 104
	bz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hL = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(hL-12)))
	if Y == 0 {
		bH = bz
		at = Y
		goto y
	}
	hM = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if uint32(Y) <= uint32(hM) {
		bH = bz
		at = Y
		goto y
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+112))
	an = Y - hN
	dw = c + 128
	if an == 1 {
		goto aD
	}
aE:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dx = 1
	if an == dx {
		goto aF
	}
	bB = an + ao
	if base.B2i32(uint32(bB) < uint32(an))|base.B2i32(134217727 < uint32(bB)) != 0 {
		bC = 0
		goto z
	}
	dA = 1
	dB = 3
	bC = int32(uint32(dA<<(uint(0-base.I32_clz(bB<<(uint(dB)%32)-dA))%32)) >> (uint(dB) % 32))
z:
	E = bC
A:
	if E == 0 {
		goto aG
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if hQ != dw {
		goto aH
	}
	bE = E
aI:
	m.StepsLeft = b - 1
	ap = Fn163(m, d, bE)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		goto aJ
	}
aK:
	bG = base.B2i32(ap != 0)
B:
	if bG == 0 {
		goto aL
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hU = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	hV = *(*int32)(unsafe.Add(a, uint32(hU-12)))
	bH = dG
	at = hV
y:
	if at != 0 {
		goto aM
	}
	p = bH
aN:
	ia = *(*int32)(unsafe.Add(a, uint32(p)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	dT = *(*int32)(unsafe.Add(a, uint32(ib)))
	if base.B2i32(uint32(dT) < 25493792)|base.B2i32(25494656 <= uint32(dT)) != 0 {
		goto C
	}
	n = c + 36
	dU = *(*int32)(unsafe.Add(a, uint32(p+24)))
	if dU != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	id = Fn5319(m, p)
	a = m.M
	b = m.StepsLeft
	if id != 0 {
		goto aP
	}
	ie = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ie-16))))
	if ig&8 == 0 {
		goto n
	}
	dW = *(*int32)(unsafe.Add(a, uint32(p+16)))
	ih = *(*int32)(unsafe.Add(a, uint32(dW)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	if ij != 25489056 {
		goto n
	}
	ik = *(*int32)(unsafe.Add(a, uint32(p+48)))
	if ik == 0 {
		goto n
	}
	il = *(*int32)(unsafe.Add(a, uint32(dW+16)))
	im = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(il)+8))))
	in = *(*int32)(unsafe.Add(a, uint32(p+32)))
	m.StepsLeft = b - 1
	io = Fn5317(m, p)
	a = m.M
	b = m.StepsLeft
	dX = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+5)) = uint16(dX)
	ip = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(ip)
	*(*uint8)(unsafe.Add(a, uint32(n)+7)) = uint8(dX)
	iq = base.I32_div_u_s(im-in, io)
	*(*int32)(unsafe.Add(a, uint32(n))) = iq
o:
	ay = 0
	ir = *(*int32)(unsafe.Add(a, uint32(c)+36))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if is != 0 {
		goto aQ
	}
	y = ay
aR:
	if 268435454 <= uint32(y) {
		goto aS
	}
	G = c + 88
	az = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if uint32(az) < uint32(y) {
		goto aT
	}
	d3 = y
aU:
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = d3
	d4 = 1
aV:
	if d4 == 0 {
		l = ay
		goto a
	}
	if y == 0 {
		goto C
	}
	d5 = 0
	bS = d5
	Z = d5
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	m.StepsLeft = b - 1
	d6 = Fn1778(m, l0, Z, iA)
	a = m.M
	b = m.StepsLeft
	if d6 == 0 {
		l = ay
		goto a
	}
	fa = base.I64_extend_i32_u(d6) | -489626271744
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fa
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if uint32(d7) <= uint32(Z) {
		goto av
	}
	iB = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(iB+bS))) = fa
	d8 = Z + 1
	if y != d8 {
		bS = bS + 8
		Z = d8
		goto aW
	}
C:
	iC = *(*int32)(unsafe.Add(a, uint32(c)+120))
	iD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d9 = *(*int32)(unsafe.Add(a, uint32(iD)))
	bT = *(*int32)(unsafe.Add(a, uint32(d9)+16))
	if bT != 0 {
		goto aX
	}
	H = 0
aY:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if uint32(iC) < uint32(H+ee) {
		goto aZ
	}
	J = ee
	aG = d9
a0:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if iQ&16 == 0 {
		goto a1
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eq = ep & 15
	if eq == 0 {
		L = J
		goto p
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	er = 48
	q = iR
	z = eq
	A = J
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = z - 1
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if iS&8 != 0 {
		goto a2
	}
	iU = *(*int32)(unsafe.Add(a, uint32(q+b5<<2)+44))
	es = iU
a3:
	if es&2 == 0 {
		B = A
		goto D
	}
	et = *(*int32)(unsafe.Add(a, uint32(q+z<<2)))
	if et&7 == 4 {
		B = A
		goto D
	}
	fb = base.I64_extend_i32_u(et) | -489626271744
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fb
	iV = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if iV == A {
		goto a4
	}
	eB = A
	fc = fb
a5:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(i3+eB<<3))) = fc
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	eC = i4 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = eC
	B = eC
D:
	if base.B2i32(ep&er != er) == 0 {
		goto a6
	}
	if 1 < uint32(z) {
		z = b5
		A = B
		goto q
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if i8&16 == 0 {
		L = B
		goto p
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(q)+36))
	q = i9
	z = 8
	A = B
	goto q
af:
	a6 = cD
	goto ag
a7:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if h == 0 {
		S = 17
		goto E
	}
	if 14 < uint32(h) {
		S = 5
		goto E
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[5]))))
	S = gs
E:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l0
	cQ = S & 255
	T = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1311)))
	if gt != 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	gL = Fn3396(m, l0, cQ)
	a = m.M
	b = m.StepsLeft
	g = gL
r:
	bi = 0
	if g == bi {
		k = bi
		goto F
	}
	e2 = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = e2
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = e2
	gM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	gN = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(gM))
	bj = S & 255
	if base.B2i32(28 <= uint32(bj))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(bj)%32))&1 == gN) != 0 {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g + 32
	*(*int32)(unsafe.Add(a, uint32(g+28))) = h
	gO = *(*int32)(unsafe.Add(a, uint32(bj<<2)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(g+24))) = gO
	if h < 0 {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 25516624
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gQ = *(*int32)(unsafe.Add(a, uint32(c6)+796))
	if gQ != 0 {
		goto bb
	}
bc:
	gR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(gR-8)))
	if uint32(c7) < uint32(h) {
		goto bd
	}
be:
	k = g
F:
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+796))
	if g2 != 0 {
		goto bf
	}
bg:
	he = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(he))) = hf
	if k == 0 {
		goto bh
	}
	hg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	de = hg - 16
	df = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if uint32(h) < uint32(df) {
		goto bi
	}
	di = de
bj:
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = h
	if h == 0 {
		t = k
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dk = 0
	if h != 1 {
		goto bk
	}
	bs = dk
bl:
	jx = int64(*(*uint32)(unsafe.Add(a, uint32(a6+bs<<2))))
	*(*int64)(unsafe.Add(a, uint32(dj+bs<<3))) = jx&4294967294 | -489626271744
bm:
	hu = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if hu != 0 {
		t = k
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bt = dn
	am = 0
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(bt)))
	if uint64(e6) < 18446743571198377984 {
		goto G
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e6)&-1048576)))
	if i == 0 {
		goto G
	}
	hv = *(*int32)(unsafe.Add(a, uint32(dn-16)))
	w = int32(uint32(hv)>>21) + am
	bu = h - am
	do = *(*int32)(unsafe.Add(a, uint32(i)+188))
	bv = k | 1
	if do != bv {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(w) < uint32(D) {
		goto bo
	}
	hx = *(*int32)(unsafe.Add(a, uint32(i)+196))
	dq = hx + D
	if uint32(dq) < uint32(w) {
		goto s
	}
	bw = w + bu
	bx = dq
bp:
	if uint32(w) < uint32(D) {
		goto bq
	}
	by = D
br:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = by
	if uint32(bw) < uint32(bx) {
		goto bs
	}
	dr = bw
bt:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = dr - by
bu:
	t = k
	goto e
ah:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cF
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0 + 20
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fP
	goto x
ai:
	cH = a7
	goto ak
aj:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l0 + 12
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 20
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = fS
	R = 0
	goto l
al:
	C = u
	goto m
am:
	cN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(cN)))
	gb = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	gd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	ge = Fn5880(m, l0, ga, int32(uint32(gb)>>6)&31, cL, gc, gd, 0)
	a = m.M
	b = m.StepsLeft
	ba = ge
	goto an
a8:
	j = T + 1400
	U = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gu = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(U)))
	bb = cR + 8
	af = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[7]))))
	cS = bb + af
	if uint32(cS) <= uint32(gu) {
		goto bv
	}
	bc = 0
	gx = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	cU = Fn3680(m, V)
	a = m.M
	b = m.StepsLeft
	if cU == 99 {
		goto bw
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if gA != 0 {
		goto h
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, gB+832, cU)
	a = m.M
	b = m.StepsLeft
	gC = *(*int32)(unsafe.Add(a, _consts[8]))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gx+gC))))
	if gD != 1 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	be = cY + 8
	cZ = be + af
	if uint32(cZ) <= uint32(gE) {
		goto bx
	}
	m.StepsLeft = b - 1
	gG = Fn3680(m, s)
	a = m.M
	b = m.StepsLeft
	if gG != 99 {
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(s)))
	bf = c1 + 8
	c2 = af + bf
	gH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(gH) < uint32(c2) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c2
	*(*int32)(unsafe.Add(a, uint32(c1))) = bc | j
	gI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c3 = gI + 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c3
	if c3 != 200 {
		ag = bf
		goto i
	}
	c4 = bf
by:
	bg = s
	c5 = c4
bz:
	gK = *(*int32)(unsafe.Add(a, uint32(bg)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = gK
	*(*int32)(unsafe.Add(a, uint32(bg)+156)) = j
	bh = c5
H:
	g = bh
	goto r
bv:
	*(*int32)(unsafe.Add(a, uint32(U))) = cS
	*(*int32)(unsafe.Add(a, uint32(cR))) = j
	gv = *(*int32)(unsafe.Add(a, uint32(T)+1416))
	cT = gv + 1
	*(*int32)(unsafe.Add(a, uint32(T)+1416)) = cT
	if cT != 200 {
		g = bb
		goto r
	}
	gw = *(*int32)(unsafe.Add(a, uint32(U)+156))
	*(*int32)(unsafe.Add(a, uint32(T)+1408)) = gw
	*(*int32)(unsafe.Add(a, uint32(U)+156)) = j
	g = bb
	goto r
i:
	bh = ag
	goto H
bw:
	cV = *(*int32)(unsafe.Add(a, uint32(V)))
	bd = cV + 8
	cW = bd + af
	gy = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if uint32(gy) < uint32(cW) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cW
	*(*int32)(unsafe.Add(a, uint32(cV))) = bc | j
	gz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cX = gz + 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cX
	if cX != 200 {
		ag = bd
		goto i
	}
	bg = V
	c5 = bd
	goto bz
bA:
	bh = 0
	goto H
h:
	m.StepsLeft = b - 1
	gJ = Fn3396(m, l0, S&255)
	a = m.M
	b = m.StepsLeft
	ag = gJ
	goto i
bx:
	*(*int32)(unsafe.Add(a, uint32(s))) = cZ
	*(*int32)(unsafe.Add(a, uint32(cY))) = bc | j
	gF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c0 = gF + 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c0
	if c0 == 200 {
		c4 = be
		goto by
	}
	ag = be
	goto i
a9:
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn6676(m, gP+24248, l0)
	a = m.M
	b = m.StepsLeft
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(c6)+248)) = g
	goto bc
bd:
	if c7 != 0 {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+9)))
	if gS&64 == 0 {
		goto j
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c8)))
	ah = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	ai = *(*int32)(unsafe.Add(a, uint32(gU+56)))
	gV = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if gV != g {
		goto bB
	}
	bk = ah + 1140
I:
	gZ = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if gZ != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn6407(m, l0, g)
	a = m.M
	b = m.StepsLeft
j:
	m.StepsLeft = b - 1
	g0 = Fn6989(m, g, l0, h)
	a = m.M
	b = m.StepsLeft
	if g0 == 0 {
		k = bi
		goto F
	}
	goto be
bC:
	bk = ah + 1148
	goto I
bB:
	gW = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	if gW != 0 {
		goto bD
	}
bE:
	gY = *(*int32)(unsafe.Add(a, uint32(ai)+84))
	if g != gY {
		goto j
	}
	bk = ah + 1156
	goto I
bD:
	gX = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	if g == gX {
		goto bC
	}
	goto bE
bf:
	bl = f + 20
	c9 = 0
	g3 = m.G0
	o = g3 - 16
	m.G0 = o
	g4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	da = *(*int32)(unsafe.Add(a, uint32(g4)+88))
	db = *(*int32)(unsafe.Add(a, uint32(da)+248))
	*(*int32)(unsafe.Add(a, uint32(da)+248)) = c9
	if db == c9 {
		goto J
	}
	W = *(*int32)(unsafe.Add(a, uint32(bl)))
	g5 = *(*int32)(unsafe.Add(a, uint32(W)+1100))
	if 1 < g5 {
		goto J
	}
	bm = *(*int32)(unsafe.Add(a, uint32(W)+160))
	*(*int32)(unsafe.Add(a, uint32(W)+160)) = bm + 1
	v = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(v)+84))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+1304)))
	if g6 != 0 {
		bo = bm
		goto K
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(v)+1100))
	if g7 == 4 {
		bo = bm
		goto K
	}
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(bn)+1304)) = uint8(dc)
	dd = 12
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v + dd
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = db
	g8 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o + 4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(v)+88))
	m.StepsLeft = b - 1
	Fn5501(m, g9, v, o+dd)
	a = m.M
	b = m.StepsLeft
	ha = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hb
	hc = 0
	*(*uint8)(unsafe.Add(a, uint32(bn)+1304)) = uint8(hc)
	hd = *(*int32)(unsafe.Add(a, uint32(W)+160))
	bo = hd - dc
K:
	*(*int32)(unsafe.Add(a, uint32(W)+160)) = bo
J:
	m.G0 = o + 16
	goto bg
bh:
	t = 0
	goto e
bi:
	hh = m.G1
	bp = h << 3
	dg = df - h
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e3 = *(*int64)(unsafe.Add(a, uint32(hi+bp)))
	if uint64(e3) < 18446743571198377984 {
		goto f
	}
	X = base.I32_wrap_i64(e3)
	aj = X & -1048576
	hj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if hj != 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	hk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bq)+8))))
	if hk == 0 {
		goto f
	}
	hl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj+int32(uint32(X)>>6)&16380-192)))))
	if int32(uint32(hl)>>(uint(int32(uint32(X)>>3))%32))&1 != 0 {
		goto f
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+16)))
	if hm == 1 {
		goto bG
	}
bH:
	hq = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(X&-4096)+4)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, hq, X, hs)
	a = m.M
	b = m.StepsLeft
f:
	dh = dg - 1
	if dh != 0 {
		bp = bp + 8
		dg = dh
		goto bF
	}
	ht = *(*int32)(unsafe.Add(a, uint32(k)+12))
	di = ht - 16
	goto bj
bG:
	hn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+68))
	hp = *(*int32)(unsafe.Add(a, uint32(hh+172)))
	if ho != hp {
		goto f
	}
	goto bH
bk:
	ak = a6
	al = dj
	dl = dk
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = int64(*(*uint32)(unsafe.Add(a, uint32(ak))))
	e4 = 4294967294
	e5 = -489626271744
	*(*int64)(unsafe.Add(a, uint32(al))) = jv&e4 | e5
	dm = 8
	jw = int64(*(*uint32)(unsafe.Add(a, uint32(ak+4))))
	*(*int64)(unsafe.Add(a, uint32(al+dm))) = jw&e4 | e5
	br = dl + 2
	if h&-2 != br {
		ak = ak + dm
		al = al + 16
		dl = br
		goto bI
	}
	if h&1 == 0 {
		goto bm
	}
	bs = br
	goto bl
bJ:
	t = k
	goto e
G:
	ds = am + 1
	if h != ds {
		bt = bt + 8
		am = ds
		goto bn
	}
	goto bJ
s:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if hy != 1 {
		goto t
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bv&-1048576)))
	if hz != 0 {
		goto t
	}
	if do != 0 {
		goto bK
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = bu
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = bv
	hB = *(*int32)(unsafe.Add(a, uint32(i)+172))
	hC = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(hB) < uint32(hC) {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
t:
	goto bu
bo:
	dp = w + bu
	if uint32(dp) < uint32(D) {
		goto s
	}
	hw = *(*int32)(unsafe.Add(a, uint32(i)+196))
	bw = dp
	bx = hw + D
	goto bp
bq:
	by = w
	goto br
bs:
	dr = bx
	goto bt
bM:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	m.StepsLeft = b - 1
	hA = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if hA == 0 {
		goto bM
	}
	goto bL
ao:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(t) | -498216206336
	goto ap
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	goto aC
aA:
	m.StepsLeft = b - 1
	hH = Fn11146(m, x+5184, 8)
	a = m.M
	b = m.StepsLeft
	if hH == 0 {
		goto bN
	}
	hI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	du = hI
	goto aB
a:
	eM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if eM == 0 {
		N = l
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(eM)+112))
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2])))
	if ce == 0 {
		N = l
		goto g
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	eO = ce << 3
	ab = eN
	eP = eO
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if jc != 669 {
		goto L
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if jd != c+44 {
		goto L
	}
	eQ = ab + 8
	if uint32(eQ) < uint32(eN+eO) {
		goto bP
	}
	cf = ce
bQ:
	if cf == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2]))) = cf - 1
	N = l
	goto g
aH:
	m.StepsLeft = b - 1
	ar = Fn163(m, d, E)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		goto bR
	}
bS:
	bG = base.B2i32(ar != 0)
	goto B
aD:
	hO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if hO == dw {
		bE = 16
		goto aI
	}
	goto aE
aF:
	if ao == 0 {
		bC = dx
		goto z
	}
	if 134217727 < uint32(ao) {
		E = 0
		goto A
	}
	bA = 1
	dy = ao << (uint(bA) % 32)
	dz = dy << 3
	E = base.B2i32(7 < uint32(bA<<(uint(0-base.I32_clz(dz-bA))%32)-dz)) | dy
	goto A
aG:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD&1 != 0 {
		goto bT
	}
	hP = 1
	*(*uint8)(unsafe.Add(a, uint32(bD)+74)) = uint8(hP)
bU:
	bG = 0
	goto B
bT:
	m.StepsLeft = b - 1
	Fn6732(m, bD&-2)
	a = m.M
	b = m.StepsLeft
	goto bU
aJ:
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = 0
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = aq + dC
	if !(uint32(dD) < uint32(dC+hR<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = bE
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = ap
		goto aK
	}
	jy = *(*int64)(unsafe.Add(a, uint32(dD)))
	*(*int64)(unsafe.Add(a, uint32(aq+ap))) = jy
	aq = aq + 8
	goto bV
bR:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = 0
	bF = dE
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = as + dE
	hS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(dF) < uint32(bF+hS<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, bF)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = ar
		goto bS
	}
	jz = *(*int64)(unsafe.Add(a, uint32(dF)))
	*(*int64)(unsafe.Add(a, uint32(as+ar))) = jz
	hT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = as + 8
	bF = hT
	goto bW
aL:
	l = 0
	goto a
aM:
	dH = 0
	bI = dH
	bJ = dH
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+12))
	ci = *(*int64)(unsafe.Add(a, uint32(hX+bJ)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ci
	e7 = ci & -4294967296
	if base.B2i32(base.I32_wrap_i64(ci) != 1)&base.B2i32(e7 == -506806140928) != 0 {
		goto aw
	}
	if e7 != -506806140928 {
		goto bY
	}
bZ:
	dS = bI + 1
	if at != dS {
		bI = dS
		bJ = bJ + 8
		goto bX
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = h9
	goto aN
bY:
	bK = 0
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	m.StepsLeft = b - 1
	dI = Fn1778(m, l0, bI, hY)
	a = m.M
	b = m.StepsLeft
	if dI == bK {
		l = bK
		goto a
	}
	e8 = base.I64_extend_i32_u(dI) | -489626271744
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e8
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if dJ == hZ {
		goto b0
	}
	dR = dJ
	e9 = e8
b1:
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(h7+dR<<3))) = e9
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = h8 + 1
	goto bZ
b0:
	dK = c + 128
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h0 == dK {
		bO = 16
		goto b2
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bL == 0 {
		goto b3
	}
	if 134217727 < uint32(bL) {
		F = 0
		goto M
	}
	bM = 1
	dL = bL << (uint(bM) % 32)
	dM = dL << 3
	F = base.B2i32(7 < uint32(bM<<(uint(0-base.I32_clz(dM-bM))%32)-dM)) | dL
M:
	if F == 0 {
		goto b4
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h2 != dK {
		goto b5
	}
	bO = F
b2:
	m.StepsLeft = b - 1
	au = Fn163(m, d, bO)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		goto b6
	}
b7:
	bQ = base.B2i32(au != 0)
N:
	if bQ == 0 {
		l = bK
		goto a
	}
	jC = *(*int64)(unsafe.Add(a, uint32(c)+64))
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	dR = h6
	e9 = jC
	goto b1
b5:
	m.StepsLeft = b - 1
	aw = Fn163(m, d, F)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto b8
	}
b9:
	bQ = base.B2i32(aw != 0)
	goto N
b3:
	F = 1
	goto M
b4:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if bN&1 != 0 {
		goto ca
	}
	h1 = 1
	*(*uint8)(unsafe.Add(a, uint32(bN)+74)) = uint8(h1)
cb:
	bQ = 0
	goto N
ca:
	m.StepsLeft = b - 1
	Fn6732(m, bN&-2)
	a = m.M
	b = m.StepsLeft
	goto cb
b6:
	dN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = 0
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = av + dN
	if !(uint32(dO) < uint32(dN+h3<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = bO
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
		goto b7
	}
	jA = *(*int64)(unsafe.Add(a, uint32(dO)))
	*(*int64)(unsafe.Add(a, uint32(av+au))) = jA
	av = av + 8
	goto cc
b8:
	dP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = 0
	bP = dP
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = ax + dP
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(dQ) < uint32(bP+h4<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, bP)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aw
		goto b9
	}
	jB = *(*int64)(unsafe.Add(a, uint32(dQ)))
	*(*int64)(unsafe.Add(a, uint32(ax+aw))) = jB
	h5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = ax + 8
	bP = h5
	goto cd
aO:
	dV = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+5)) = uint16(dV)
	ic = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(ic)
	*(*int32)(unsafe.Add(a, uint32(n))) = dU
	*(*uint8)(unsafe.Add(a, uint32(n)+7)) = uint8(dV)
	goto o
aP:
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto o
n:
	*(*int64)(unsafe.Add(a, uint32(n))) = 4294967296
	goto o
aQ:
	y = ir
	goto aR
aS:
	it = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	dY = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = it + dY
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, 0, dY)
	a = m.M
	b = m.StepsLeft
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = iu - 1
	l = ay
	goto a
aT:
	aA = y - az
	iv = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if uint32(iv-az) < uint32(aA) {
		goto ce
	}
	dZ = az
cf:
	iy = *(*int32)(unsafe.Add(a, uint32(G)+20))
	d0 = 3
	d1 = iy + dZ<<(uint(d0)%32)
	bR = d1
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(bR))) = -523986010112
	d2 = bR + 8
	if uint32(d2) < uint32(d1+aA<<(uint(d0)%32)) {
		bR = d2
		goto cg
	}
	iz = *(*int32)(unsafe.Add(a, uint32(G)+24))
	d3 = iz + aA
	goto aU
ce:
	m.StepsLeft = b - 1
	iw = Fn162(m, c+104, aA)
	a = m.M
	b = m.StepsLeft
	if iw != 0 {
		ix = *(*int32)(unsafe.Add(a, uint32(G)+24))
		dZ = ix
		goto cf
	}
	d4 = 0
	goto aV
aX:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if iE&16 == 0 {
		goto ch
	}
	bU = 0
	bV = bT
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bV)+40))
	if ea != 0 {
		goto cj
	}
	eb = 8
	ec = bU + eb
	ed = *(*int32)(unsafe.Add(a, uint32(bV)+36))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if iG&16 != 0 {
		bU = ec
		bV = ed
		goto ci
	}
	bW = ec
	bX = eb
O:
	H = bW + bX
	goto aY
ch:
	bW = 0
	bX = 8
	goto O
cj:
	iF = *(*int32)(unsafe.Add(a, uint32(ea)+28))
	bW = bU
	bX = iF
	goto O
aZ:
	ef = c + 128
	if H == 1 {
		goto ck
	}
cl:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eg = 1
	if H == eg {
		goto cm
	}
	bZ = H + aB
	if base.B2i32(uint32(bZ) < uint32(H))|base.B2i32(134217727 < uint32(bZ)) != 0 {
		b0 = 0
		goto P
	}
	ej = 1
	ek = 3
	b0 = int32(uint32(ej<<(uint(0-base.I32_clz(bZ<<(uint(ek)%32)-ej))%32)) >> (uint(ek) % 32))
P:
	I = b0
Q:
	if I == 0 {
		goto cn
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if iJ != ef {
		goto co
	}
	b2 = I
cp:
	m.StepsLeft = b - 1
	aC = Fn163(m, d, b2)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto cq
	}
cr:
	b4 = base.B2i32(aC != 0)
R:
	if b4 == 0 {
		goto cs
	}
	iN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = *(*int32)(unsafe.Add(a, uint32(c)+112))
	J = iP
	aG = iO
	goto a0
co:
	m.StepsLeft = b - 1
	aE = Fn163(m, d, I)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto ct
	}
cu:
	b4 = base.B2i32(aE != 0)
	goto R
ck:
	iH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if iH == ef {
		b2 = 16
		goto cp
	}
	goto cl
cm:
	if aB == 0 {
		b0 = eg
		goto P
	}
	if 134217727 < uint32(aB) {
		I = 0
		goto Q
	}
	bY = 1
	eh = aB << (uint(bY) % 32)
	ei = eh << 3
	I = base.B2i32(7 < uint32(bY<<(uint(0-base.I32_clz(ei-bY))%32)-ei)) | eh
	goto Q
cn:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b1&1 != 0 {
		goto cv
	}
	iI = 1
	*(*uint8)(unsafe.Add(a, uint32(b1)+74)) = uint8(iI)
cw:
	b4 = 0
	goto R
cv:
	m.StepsLeft = b - 1
	Fn6732(m, b1&-2)
	a = m.M
	b = m.StepsLeft
	goto cw
cq:
	el = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = 0
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = aD + el
	if !(uint32(em) < uint32(el+iK<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = b2
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aC
		goto cr
	}
	jD = *(*int64)(unsafe.Add(a, uint32(em)))
	*(*int64)(unsafe.Add(a, uint32(aD+aC))) = jD
	aD = aD + 8
	goto cx
ct:
	en = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = 0
	b3 = en
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = aF + en
	iL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(eo) < uint32(b3+iL<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, b3)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aE
		goto cu
	}
	jE = *(*int64)(unsafe.Add(a, uint32(eo)))
	*(*int64)(unsafe.Add(a, uint32(aF+aE))) = jE
	iM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = aF + 8
	b3 = iM
	goto cy
cs:
	l = 0
	goto a
k:
	cd = 0
	jb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = b - 1
	eL = Fn1191(m, l0, aQ, jb, cd)
	a = m.M
	b = m.StepsLeft
	if eL == cd {
		l = cd
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(eL) | -498216206336
	l = 1
	goto a
a1:
	aQ = J
	goto k
p:
	if J == L {
		aQ = L
		goto k
	}
	eE = 3
	eF = J << (uint(eE) % 32)
	eG = L<<(uint(eE)%32) - 8
	if eG <= eF {
		aQ = L
		goto k
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aO = eG + eH
	aP = eF + eH
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jI = *(*int64)(unsafe.Add(a, uint32(aP)))
	jJ = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = jJ
	*(*int64)(unsafe.Add(a, uint32(aO))) = jI
	eI = 8
	eJ = aP + eI
	eK = aO - eI
	if uint32(eJ) < uint32(eK) {
		aO = eK
		aP = eJ
		goto cz
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aQ = ja
	goto k
a2:
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(q+b5<<1)+36)))
	es = iT
	goto a3
a4:
	eu = c + 128
	iW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if iW == eu {
		b9 = 16
		goto cA
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b6 == 0 {
		goto cB
	}
	if 134217727 < uint32(b6) {
		K = 0
		goto S
	}
	b7 = 1
	ev = b6 << (uint(b7) % 32)
	ew = ev << 3
	K = base.B2i32(7 < uint32(b7<<(uint(0-base.I32_clz(ew-b7))%32)-ew)) | ev
S:
	if K == 0 {
		goto cC
	}
	iY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if iY != eu {
		goto cD
	}
	b9 = K
cA:
	m.StepsLeft = b - 1
	aH = Fn163(m, d, b9)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		goto cE
	}
cF:
	cb = base.B2i32(aH != 0)
T:
	if cb == 0 {
		goto cG
	}
	jH = *(*int64)(unsafe.Add(a, uint32(c)+64))
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	eB = i2
	fc = jH
	goto a5
cD:
	m.StepsLeft = b - 1
	aJ = Fn163(m, d, K)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto cH
	}
cI:
	cb = base.B2i32(aJ != 0)
	goto T
cB:
	K = 1
	goto S
cC:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b8&1 != 0 {
		goto cJ
	}
	iX = 1
	*(*uint8)(unsafe.Add(a, uint32(b8)+74)) = uint8(iX)
cK:
	cb = 0
	goto T
cJ:
	m.StepsLeft = b - 1
	Fn6732(m, b8&-2)
	a = m.M
	b = m.StepsLeft
	goto cK
cE:
	ex = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = 0
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = aI + ex
	if !(uint32(ey) < uint32(ex+iZ<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = b9
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aH
		goto cF
	}
	jF = *(*int64)(unsafe.Add(a, uint32(ey)))
	*(*int64)(unsafe.Add(a, uint32(aI+aH))) = jF
	aI = aI + 8
	goto cL
cH:
	ez = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = 0
	ca = ez
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = aK + ez
	i0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(eA) < uint32(ca+i0<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, ca)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ
		goto cI
	}
	jG = *(*int64)(unsafe.Add(a, uint32(eA)))
	*(*int64)(unsafe.Add(a, uint32(aK+aJ))) = jG
	i1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = aK + 8
	ca = i1
	goto cM
cG:
	l = 0
	goto a
a6:
	aL = q
	cc = z
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cc) <= 1 {
		goto cO
	}
	aM = aL
	aN = cc - 1
cP:
	eD = 2
	i7 = *(*int32)(unsafe.Add(a, uint32(aN<<(uint(eD)%32)+aM)))
	if i7 == eD {
		aL = aM
		cc = aN
		goto cN
	}
	q = aM
	z = aN
	A = B
	goto q
cO:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if i5&16 == 0 {
		L = B
		goto p
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aL)+36))
	aM = i6
	aN = 8
	goto cP
cQ:
	N = l
	goto g
L:
	eU = 8
	eV = eP - eU
	if eV != 0 {
		ab = ab + eU
		eP = eV
		goto bO
	}
	goto cQ
bP:
	aR = eQ
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = 8
	jK = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(aR-eR))) = jK
	eS = aR + eR
	je = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	eT = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2])))
	if uint32(eS) < uint32(je+eT<<3) {
		aR = eS
		goto cR
	}
	cf = eT
	goto bQ
aq:
	jo = 8
	jp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cg)+8))))
	jq = jp - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cg)+8)), uint32(jq))
	goto ar
}
func Fn2501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var eL uint32
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, eM, b, eN, eO, E, bM, eP, am, eQ, bN, eR, eS, eT, eU, bO int32
	var bP, eV, p, eW, eX, eY, eZ, e0, e1, e2, e3, q, bQ, e4, bR, e5 int32
	var e6, bS, e7, e8, bT, e9, an, fa, fb, d, ao, F, g, fc, fd, fe int32
	var ff, bU, bV, fg, bW, bX, ap, aq, bY, W, ar, bZ, b0, x, as, b1 int32
	var r, b2, b3, j, fh, fi, fj, fk, b4, b5, fl, b6, b7, at, fm, X int32
	var b8, s, y, fn, b9, fo, ca, au, fp, cb, fq, fr, fs, cc, G, cd int32
	var Y, ce, av, cf, aw, cg, ch, ax, ft, fu, fv, ci, ay, az, cj, aA int32
	var ck, cl, cm, fw, z, aB, aC, aD, aE, cn, co, aF, fx, fy, cp, fz int32
	var k, aG, fA, aH, fB, cq, fC, fD, fE, fF, cr, cs, fG, t, fH, fI int32
	var fJ, fK, fL, Z, fM, fN, fO, l, ct, fP, fQ, fR, fS, fT, fU, fV int32
	var aI, aa, fW, fX, aJ, H, cu, fY, fZ, f0, cv, f1, cw, f2, f3, f4 int32
	var f5, u, cx, f6, cy, f7, f8, cz, f9, ga, cA, gb, aK, gc, gd, e int32
	var aL, I, h, ge, gf, gg, gh, cB, cC, gi, cD, cE, aM, aN, cF, ab int32
	var aO, cG, cH, A, aP, cI, v, cJ, cK, n, gj, gk, gl, gm, cL, cM int32
	var gn, cN, cO, aQ, gp, ac, cP, w, B, gq, cQ, gr, cR, aR, gs, cS int32
	var gt, gu, gv, cT, J, cU, ad, cV, aS, cW, aT, cX, cY, aU, gw, gx int32
	var gy, cZ, aV, aW, c0, aX, c1, c2, c3, gz, C, aY, aZ, a0, a1, c4 int32
	var c5, a2, gA, gB, c6, gC, o, a3, gD, c7, a4, c8, K, gE, c9, da int32
	var gF, a5, db, dc, dd, gG, de, df, a6, a7, dg, a8, dh, di, dj, a9 int32
	var dk, dl, dm, ba, dn, bb, bc, do, gH, dp, dq, dr, ae, ds, gI, dt int32
	var du, bd, be, dv, bf, dw, dx, dy, bg, dz, dA, dB, bh, dC, bi, bj int32
	var dD, gJ, L, N, gK, bk, gL, bl, gM, dE, dF, dG, gN, gO, gP, dH int32
	var dI, gQ, dJ, bm, dK, O, gR, dL, dM, gS, bn, dN, dO, dP, gT, dQ int32
	var dR, bo, bp, dS, bq, dT, dU, dV, br, dW, dX, dY, bs, dZ, bt, bu int32
	var d0, gU, d1, d2, d3, af, d4, gV, d5, d6, bv, bw, d7, bx, d8, d9 int32
	var ea, by, eb, ec, ed, bz, ee, bA, bB, ef, gW, P, Q, gX, bC, gY int32
	var bD, gZ, eg, eh, ei, g0, g1, g2, ej, ek, g3, i, R, g4, el, g5 int32
	var em, en, eo, D, ep, g6, g7, bE, g8, g9, ha, hb, bF, hc, hd, eq int32
	var er, he, hf, hg, es, et, eu, hh, hi, hj, hk, hl, hm, hn, ho, hp int32
	var ev, hq, hr, hs, ht, hu, hv, ew, hw, hx int32
	var ex, ey, hy, hz, ag, hA, hB, hC, bG, bH, hD, hE, ah, S, hF, ez int64
	var hG, hH, ai, hI, hJ, hK, bI, bJ, hL, hM, aj, T, hN, hO, U, ak int64
	var eA, eB, hP, V, al, eC, eD, hQ, bK, eE, eF, eG, eH, hR, bL, eI int64
	var eJ, eK, hS int64
	_, _, _, _, _, _, _, _, _, _, _, _ = fc, fd, fe, fh, fi, fj, ge, gf, gg, gj, gk, gl
	f = 0
	eM = m.G0
	b = eM - 144
	m.G0 = b
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ex = *(*int64)(unsafe.Add(a, uint32(eN+96)))
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 60
	E = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eO
	if ex&-4294967296 != -523986010112 {
		goto I
	}
	bM = f
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if eP == 0 {
		goto K
	}
	aH = l0 + 672
	m.StepsLeft = c - 1
	Fn2462(m, b+72, aH, l2)
	a = m.M
	c = m.StepsLeft
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ez = *(*int64)(unsafe.Add(a, uint32(fB)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ez
	cq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cq != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cr = 40
	hG = *(*int64)(unsafe.Add(a, uint32(fF+cr)))
	*(*uint32)(unsafe.Add(a, uint32(b)+136)) = uint32(hG)
	cs = b + 128
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fG
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + cr
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cs
	m.StepsLeft = c - 1
	t = Fn2605(m, l1, b+136, l2, b+48)
	a = m.M
	c = m.StepsLeft
	fH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fK
	if t == 0 {
		i = f
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	hH = *(*int64)(unsafe.Add(a, uint32(fL)+4048))
	if hH != ez {
		goto N
	}
O:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	fM = *(*int32)(unsafe.Add(a, uint32(Z)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+4)))
	if fN&48 != 0 {
		goto l
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+696)))
	if fO != 0 {
		goto l
	}
	l = Z
P:
	eL++
	if eL&8191 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+4)))
	if fP&48 != 0 {
		goto Q
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	if fR != 25437567 {
		goto R
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+672))
	fU = *(*int32)(unsafe.Add(a, uint32(ct)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	if fT == fV {
		goto S
	}
	aI = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if aa == aI {
		H = aI
		goto j
	}
	fW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	if fW&1 != 0 {
		goto T
	}
	aJ = aa
U:
	if aJ != 0 {
		l = aJ
		goto P
	}
	H = aI
j:
	if H == Z {
		goto V
	}
W:
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+696)) = uint8(cv)
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	*(*uint8)(unsafe.Add(a, uint32(f1)+2320)) = uint8(cv)
l:
	cw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cw != 0 {
		goto X
	}
Y:
	f3 = *(*int32)(unsafe.Add(a, uint32(t&-1048576)))
	if f3 == 0 {
		goto m
	}
Z:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+698)))
	if f4 == 0 {
		goto aa
	}
ab:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+699)))
	if gb != 1 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	if uint32(int32(uint32(gc)>>1)) <= uint32(aK) {
		goto t
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+748))
	if gd == aK {
		goto ac
	}
	cS = aK
ad:
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+740))
	gu = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(gt+cS<<2))) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	*(*int32)(unsafe.Add(a, uint32(l0)+744)) = gv + 1
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(J) < 2 {
		goto d
	}
	cU = l0 + 704
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	if ad == 0 {
		goto ae
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+712))
	cV = base.I32_wrap_i64(ai) & 255
	aS = int32(uint32(J) >> (uint(cV) % 32))
	cW = 2
	aT = ad + aS<<(uint(cW)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	cX = 32 - cV
	cY = ad + int32(1)<<(uint(cX)%32)<<(uint(cW)%32) + aS<<3
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cY
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU == 0 {
		goto af
	}
	if aU&-2 != J {
		goto u
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cY)))
	gx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gw != gx {
		goto u
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	U = hJ
	ak = ai
v:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	c7 = base.I32_wrap_i64(U)
	if c7 != 0 {
		goto ag
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(dr) <= 1 {
		goto d
	}
	ae = dr
	eA = ak
ah:
	ds = 1
	m.StepsLeft = c - 1
	gI = Fn2497(m, cU, ds<<(uint(32-base.I32_wrap_i64(eA)&255)%32), ds)
	a = m.M
	c = m.StepsLeft
	if gI == 2 {
		goto d
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+712)))
	du = 32 - dt
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	be = int32(uint32(ae) >> (uint(dt) % 32))
	dv = 2
	bf = bd + be<<(uint(dv)%32)
	dw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if uint32(dw) < uint32(dv) {
		goto ai
	}
	dy = -1
	bg = 1
	dz = dw
	dA = bf
	dB = be
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(dA))) = dz | bh
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	bi = (bg + dB) & int32(int64(dy<<(uint(du)%32))^int64(dy))
	bj = dC + bi<<2
	dD = *(*int32)(unsafe.Add(a, uint32(bj)))
	if uint32(bh) < uint32(dD) {
		bg = bg + bh
		dz = dD
		dA = bj
		dB = bi
		goto aj
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+712)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dC + int32(1)<<(uint(32-gJ)%32)<<2 + bi<<3
	L = bj
	N = ae
k:
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	gK = *(*int32)(unsafe.Add(a, uint32(l2)))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(bk))) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = gL + 1
	bl = bk
w:
	gM = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	i = gM
a:
	if i == 0 {
		goto ak
	}
	hQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+68)))
	bK = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hQ | bK
	R = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	g4 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	eE = base.I64_extend_i32_u(i) | bK
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 40
	el = b + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	eF = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 128
	if eF == 0 {
		goto al
	}
	eG = eF | bK
am:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el
	g5 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 92
	eH = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l1 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eE
	em = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(em)
	en = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g5
	eo = b + 48
	D = b + 72
	ep = 16
	g6 = *(*int32)(unsafe.Add(a, uint32(D)))
	hR = *(*int64)(unsafe.Add(a, uint32(eo)))
	*(*int64)(unsafe.Add(a, uint32(g6-ep))) = hR
	g7 = *(*int32)(unsafe.Add(a, uint32(D)))
	bL = *(*int64)(unsafe.Add(a, uint32(b+136)))
	*(*int64)(unsafe.Add(a, uint32(g7-8))) = bL
	if bL&-4294967296 != -498216206336 {
		goto n
	}
	bE = base.I32_wrap_i64(bL)
	g8 = *(*int32)(unsafe.Add(a, uint32(bE)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+6)))
	if hb&2 == 0 {
		goto n
	}
	eI = *(*int64)(unsafe.Add(a, uint32(eo)))
	if eI&-4294967296 != -498216206336 {
		goto e
	}
	bF = base.I32_wrap_i64(eI)
	hc = *(*int32)(unsafe.Add(a, uint32(bF)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	eq = *(*int32)(unsafe.Add(a, uint32(hd)))
	if base.B2i32(eq != 25515568)&base.B2i32(eq != 25515592) != 0 {
		goto e
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(bF+16)))
	if eJ&96 != 0 {
		goto e
	}
	er = base.I32_wrap_i64(eJ)
	if er&128|base.B2i32(er&7 == 6) != 0 {
		goto e
	}
	eK = int64(*(*uint32)(unsafe.Add(a, uint32(bF+32))))
	if eK == 0 {
		goto e
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(eK))+8)))
	if he&14 == 0 {
		goto n
	}
e:
	hf = *(*int32)(unsafe.Add(a, uint32(D)))
	hg = *(*int32)(unsafe.Add(a, uint32(bE+56)))
	es = *(*int32)(unsafe.Add(a, uint32(hg)+840))
	if es != 0 {
		goto an
	}
	et = bE
ao:
	*(*int64)(unsafe.Add(a, uint32(hf-8))) = base.I64_extend_i32_u(et) | -498216206336
n:
	m.StepsLeft = c - 1
	eu = Fn5155(m, l1, D, 0, em)
	a = m.M
	c = m.StepsLeft
	if eu != 0 {
		goto ap
	}
aq:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(b)+128))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hl
	if eu == 0 {
		goto ar
	}
	ev = en
as:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(hs))) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hv
	ew = ev
at:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hx
	m.G0 = b + 144
	m.StepsLeft = c
	return ew
I:
	bM = base.I32_wrap_i64(ex)
	goto J
f:
	m.StepsLeft = c - 1
	Fn6684(m, l1)
	a = m.M
	c = m.StepsLeft
	eD = *(*int64)(unsafe.Add(a, uint32(p+16)))
	if eD&-4294967296 == -523986010112 {
		i = f
		goto a
	}
	eg = 0
	eh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	ei = *(*int32)(unsafe.Add(a, uint32(eh&-1048576)+32))
	g0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ei)+8))))
	if base.B2i32(base.I32_wrap_i64(eD) == eg)|base.B2i32(g0 == eg) != 0 {
		goto o
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(eh)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	ej = *(*int32)(unsafe.Add(a, uint32(g2)+8))
	if ej == 0 {
		goto o
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+36))
	if ek == 0 {
		goto o
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	m.StepsLeft = c - 1
	m.T0[ek].(func(*base.Module, int32, int32))(m, g3, p)
	a = m.M
	c = m.StepsLeft
o:
	*(*int64)(unsafe.Add(a, uint32(p+16))) = -523986010112
	i = f
	goto a
p:
	gZ = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	i = gZ
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	gX = *(*int32)(unsafe.Add(a, uint32(l2)))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(bC))) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = gY + 1
	bD = bC
	goto p
x:
	d4 = 1
	m.StepsLeft = c - 1
	gV = Fn2503(m, cd, d4<<(uint(32-base.I32_wrap_i64(eC)&255)%32), d4)
	a = m.M
	c = m.StepsLeft
	if gV == 2 {
		goto f
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+360)))
	d6 = 32 - d5
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	bw = int32(uint32(af) >> (uint(d5) % 32))
	d7 = 2
	bx = bv + bw<<(uint(d7)%32)
	d8 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(d8) < uint32(d7) {
		goto au
	}
	ea = -1
	by = 1
	eb = d8
	ec = bx
	ed = bw
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bz = 1
	*(*int32)(unsafe.Add(a, uint32(ec))) = eb | bz
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	bA = (by + ed) & int32(int64(ea<<(uint(d6)%32))^int64(ea))
	bB = ee + bA<<2
	ef = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uint32(bz) < uint32(ef) {
		by = by + bz
		eb = ef
		ec = bB
		ed = bA
		goto av
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+360)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ee + int32(1)<<(uint(32-gW)%32)<<2 + bA<<3
	P = bB
	Q = af
	goto g
q:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	dJ = base.I32_wrap_i64(V)
	if dJ != 0 {
		goto aw
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(d3) <= 1 {
		goto f
	}
	af = d3
	eC = al
	goto x
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	hP = *(*int64)(unsafe.Add(a, uint32(l0)+360))
	af = G
	eC = hP
	goto x
K:
	am = l0 + 320
	m.StepsLeft = c - 1
	Fn2462(m, b+72, am, l2)
	a = m.M
	c = m.StepsLeft
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ey = *(*int64)(unsafe.Add(a, uint32(eQ)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ey
	bN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bN != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bO = 40
	hy = *(*int64)(unsafe.Add(a, uint32(eU+bO)))
	*(*uint32)(unsafe.Add(a, uint32(b)+136)) = uint32(hy)
	bP = b + 128
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eV
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + bO
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bP
	m.StepsLeft = c - 1
	p = Fn2605(m, l1, b+136, l2, b+48)
	a = m.M
	c = m.StepsLeft
	eW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(eY))) = eZ
	if p == 0 {
		i = f
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	hz = *(*int64)(unsafe.Add(a, uint32(e0)+4048))
	if hz != ey {
		goto aA
	}
aB:
	e1 = *(*int32)(unsafe.Add(a, uint32(p&-1048576)))
	if e1 == 0 {
		goto r
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+346)))
	if e2 == 0 {
		goto aC
	}
aD:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+347)))
	if e9 != 1 {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if uint32(int32(uint32(fa)>>1)) <= uint32(an) {
		goto y
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if fb == an {
		goto aE
	}
	cb = an
aF:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	fr = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(fq+cb<<2))) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = fs + 1
r:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(G) < 2 {
		goto f
	}
	cd = l0 + 352
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if Y == 0 {
		goto ax
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+360))
	ce = base.I32_wrap_i64(ag) & 255
	av = int32(uint32(G) >> (uint(ce) % 32))
	cf = 2
	aw = Y + av<<(uint(cf)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aw
	cg = 32 - ce
	ch = Y + int32(1)<<(uint(cg)%32)<<(uint(cf)%32) + av<<3
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ch
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		goto aG
	}
	if ax&-2 != G {
		goto z
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ch)))
	fu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ft != fu {
		goto z
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+128))
	V = hB
	al = ag
	goto q
ay:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1 < uint32(eS) {
		bD = bN
		goto p
	}
	goto az
aA:
	m.StepsLeft = c - 1
	Fn2462(m, b+72, am, l2)
	a = m.M
	c = m.StepsLeft
	goto aB
aH:
	fz = m.G0
	k = fz - 1056
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 8446657
	aG = k + 32
	m.StepsLeft = c - 1
	Fn3720(m, aG, 8452071, k+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	fA = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = c - 1
	Fn973(m, fA, 8631474, k)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = aG
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	q = *(*int32)(unsafe.Add(a, uint32(e3)))
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11])))
	e4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12])))
	if bQ == e4 {
		goto aI
	}
	bS = bQ
aJ:
	e7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(e7+bS<<2))) = am
	e8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11])))
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11]))) = e8 + bT
	*(*uint8)(unsafe.Add(a, uint32(l0)+346)) = uint8(bT)
	goto aD
aI:
	bR = 3
	m.StepsLeft = c - 1
	e5 = Fn11080(m, q+6840, 1, 4, 2, bR, bR, 268435455)
	a = m.M
	c = m.StepsLeft
	if e5 == 0 {
		goto aH
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11])))
	bS = e6
	goto aJ
y:
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+347)) = uint8(cc)
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = cc
	goto r
aE:
	d = l0 + 384
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ao == 4 {
		goto aK
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W != 0 {
		goto aL
	}
	x = 1
aM:
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b1 = x << 2
	m.StepsLeft = c - 1
	r = Fn1064(m, ao, b1)
	a = m.M
	c = m.StepsLeft
	b2 = base.B2i32(uint32(x) <= uint32(as))
	b3 = 0
	if b2|base.B2i32(r == b3) == b3 {
		goto aN
	}
	if r != 0 {
		s = r
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = c - 1
	X = Fn3834(m, fm, 2, b1, ao)
	a = m.M
	c = m.StepsLeft
	b8 = 0
	if b2|base.B2i32(X == b8) == b8 {
		goto aO
	}
	if X != 0 {
		s = X
		goto b
	}
A:
	au = 0
B:
	if au == 0 {
		goto y
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	cb = fp
	goto aF
h:
	fn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b9 = fn << 2
	if b9 != 0 {
		goto aP
	}
aQ:
	ca = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	au = ca
	goto B
b:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	au = 1
	goto B
aK:
	m.StepsLeft = c - 1
	F = Fn1061(m, 4)
	a = m.M
	c = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if F != 0 {
		goto aR
	}
	aq = 0
	m.StepsLeft = c - 1
	bY = Fn3834(m, g, aq, 4, aq)
	a = m.M
	c = m.StepsLeft
	if bY == aq {
		goto A
	}
	m.StepsLeft = c - 1
	Fn1132(m, d, 4)
	a = m.M
	c = m.StepsLeft
	y = bY
	goto h
aR:
	fc = 48
	fd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	fe = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g)+48)), base.Ui32(int32(4))))
	ff = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(ff) < uint32(bU) {
		y = F
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	fg = *(*int32)(unsafe.Add(a, uint32(bV)+968))
	if fg != 0 {
		y = F
		goto h
	}
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if bX == -1 {
		goto aS
	}
	ap = bX
aT:
	if uint32(bW) < uint32(ap) {
		y = F
		goto h
	}
	m.StepsLeft = c - 1
	Fn3485(m, bV+832, g, 5, bW, ap)
	a = m.M
	c = m.StepsLeft
	y = F
	goto h
aS:
	ap = bU
	goto aT
aL:
	if 268435455 < uint32(W) {
		goto A
	}
	ar = 1
	bZ = 3
	b0 = W << (uint(bZ) % 32)
	x = W<<(uint(ar)%32) | base.B2i32(uint32(bZ) < uint32(ar<<(uint(0-base.I32_clz(b0-ar))%32)-b0))
	goto aM
aN:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	fh = 48
	fi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	fj = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j)+48)), base.Ui32((x-as)<<2)))
	fk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if uint32(fk) < uint32(b4) {
		s = r
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	fl = *(*int32)(unsafe.Add(a, uint32(b5)+968))
	if fl != 0 {
		s = r
		goto b
	}
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if b7 == -1 {
		goto aU
	}
	at = b7
aV:
	if uint32(b6) < uint32(at) {
		s = r
		goto b
	}
	m.StepsLeft = c - 1
	Fn3485(m, b5+832, j, 5, b6, at)
	a = m.M
	c = m.StepsLeft
	s = r
	goto b
aU:
	at = b4
	goto aV
aO:
	m.StepsLeft = c - 1
	Fn1132(m, d, (x-as)<<2)
	a = m.M
	c = m.StepsLeft
	s = X
	goto b
aP:
	fo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, y, fo, b9)
	goto aQ
aG:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	V = hA
	al = ag
	goto q
z:
	fv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(fv)
	ci = -1
	hC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	ay = Y
	az = 1
	cj = av
	aA = ax
	ck = aw
	cl = f
	bG = hC
	bH = ag
aW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cm = b + 40
	if cl != 0 {
		z = ay
		aB = cm
		ah = bG
		S = bH
		aC = 1
		goto C
	}
	if aA == 1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = aA | 1
	hE = *(*int64)(unsafe.Add(a, uint32(l0)+360))
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	z = fw
	aB = b + 128
	ah = bG
	S = hE
	aC = 0
C:
	aD = (az + cj) & int32(int64(ci<<(uint(cg)%32))^int64(ci))
	aE = z + aD<<2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	if z != 0 {
		goto aY
	}
	cn = 0
aZ:
	co = z + cn<<2 + aD<<3
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = co
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF != 0 {
		goto a0
	}
	cp = aB
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	hF = *(*int64)(unsafe.Add(a, uint32(cp)))
	V = hF
	al = S
	goto q
aX:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+128))
	z = ay
	aB = cm
	ah = hD
	S = bH
	aC = 1
	goto C
aY:
	cn = int32(1) << (uint(32-base.I32_wrap_i64(S)&255) % 32)
	goto aZ
D:
	ay = z
	az = az + 1
	cj = aD
	aA = aF
	ck = aE
	cl = aC
	bG = ah
	bH = S
	goto aW
a0:
	if aF&-2 != G {
		goto D
	}
	fx = *(*int32)(unsafe.Add(a, uint32(co)))
	fy = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fx != fy {
		goto D
	}
	cp = b + 128
	goto a1
d:
	m.StepsLeft = c - 1
	Fn6684(m, l1)
	a = m.M
	c = m.StepsLeft
	eB = *(*int64)(unsafe.Add(a, uint32(t+16)))
	if eB&-4294967296 == -523986010112 {
		i = f
		goto a
	}
	dE = 0
	dF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	dG = *(*int32)(unsafe.Add(a, uint32(dF&-1048576)+32))
	gN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dG)+8))))
	if base.B2i32(base.I32_wrap_i64(eB) == dE)|base.B2i32(gN == dE) != 0 {
		goto s
	}
	gO = *(*int32)(unsafe.Add(a, uint32(dF)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	dH = *(*int32)(unsafe.Add(a, uint32(gP)+8))
	if dH == 0 {
		goto s
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+36))
	if dI == 0 {
		goto s
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	m.StepsLeft = c - 1
	m.T0[dI].(func(*base.Module, int32, int32))(m, gQ, t)
	a = m.M
	c = m.StepsLeft
s:
	*(*int64)(unsafe.Add(a, uint32(t+16))) = -523986010112
	i = f
	goto a
L:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1 < uint32(fD) {
		bl = cq
		goto w
	}
	goto M
N:
	m.StepsLeft = c - 1
	Fn2462(m, b+72, aH, l2)
	a = m.M
	c = m.StepsLeft
	goto O
Q:
	H = l
	goto j
R:
	H = l
	goto j
S:
	H = l
	goto j
T:
	fX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	aJ = fX & -8
	goto U
V:
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(cu)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+148))
	m.StepsLeft = c - 1
	f0 = m.T0[fZ].(func(*base.Module, int32) int32)(m, cu)
	a = m.M
	c = m.StepsLeft
	if f0 == 0 {
		goto l
	}
	goto W
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	hO = *(*int64)(unsafe.Add(a, uint32(l0)+712))
	ae = J
	eA = hO
	goto ah
a2:
	gC = m.G0
	o = gC - 1056
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 8446657
	a3 = o + 32
	m.StepsLeft = c - 1
	Fn3720(m, a3, 8452071, o+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	gD = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = c - 1
	Fn973(m, gD, 8631474, o)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = a3
	base.Wasm_trap_unreachable()
	for {
	}
X:
	f2 = *(*int32)(unsafe.Add(a, uint32(cw&-1048576)))
	if f2 != 0 {
		goto Z
	}
	goto Y
aa:
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	u = *(*int32)(unsafe.Add(a, uint32(f5)))
	cx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
	f6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	if cx == f6 {
		goto a3
	}
	cz = cx
a4:
	f9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(f9+cz<<2))) = aH
	ga = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
	cA = 1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11]))) = ga + cA
	*(*uint8)(unsafe.Add(a, uint32(l0)+698)) = uint8(cA)
	goto ab
a3:
	cy = 3
	m.StepsLeft = c - 1
	f7 = Fn11080(m, u+6840, 1, 4, 2, cy, cy, 268435455)
	a = m.M
	c = m.StepsLeft
	if f7 == 0 {
		goto a2
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
	cz = f8
	goto a4
t:
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+699)) = uint8(cT)
	*(*int32)(unsafe.Add(a, uint32(l0)+744)) = cT
	goto m
ac:
	e = l0 + 736
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aL == 4 {
		goto a5
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ab != 0 {
		goto a6
	}
	A = 1
a7:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cI = A << 2
	m.StepsLeft = c - 1
	v = Fn1064(m, aL, cI)
	a = m.M
	c = m.StepsLeft
	cJ = base.B2i32(uint32(A) <= uint32(aP))
	cK = 0
	if cJ|base.B2i32(v == cK) == cK {
		goto a8
	}
	if v != 0 {
		w = v
		goto c
	}
	gp = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = c - 1
	ac = Fn3834(m, gp, 2, cI, aL)
	a = m.M
	c = m.StepsLeft
	cP = 0
	if cJ|base.B2i32(ac == cP) == cP {
		goto a9
	}
	if ac != 0 {
		w = ac
		goto c
	}
E:
	aR = 0
F:
	if aR == 0 {
		goto t
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	cS = gs
	goto ad
i:
	gq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cQ = gq << 2
	if cQ != 0 {
		goto ba
	}
bb:
	cR = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cR
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	aR = cR
	goto F
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	aR = 1
	goto F
a5:
	m.StepsLeft = c - 1
	I = Fn1061(m, 4)
	a = m.M
	c = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if I != 0 {
		goto bc
	}
	aN = 0
	m.StepsLeft = c - 1
	cF = Fn3834(m, h, aN, 4, aN)
	a = m.M
	c = m.StepsLeft
	if cF == aN {
		goto E
	}
	m.StepsLeft = c - 1
	Fn1132(m, e, 4)
	a = m.M
	c = m.StepsLeft
	B = cF
	goto i
bc:
	ge = 48
	gf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	gg = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h)+48)), base.Ui32(int32(4))))
	gh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if uint32(gh) < uint32(cB) {
		B = I
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	gi = *(*int32)(unsafe.Add(a, uint32(cC)+968))
	if gi != 0 {
		B = I
		goto i
	}
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if cE == -1 {
		goto bd
	}
	aM = cE
be:
	if uint32(cD) < uint32(aM) {
		B = I
		goto i
	}
	m.StepsLeft = c - 1
	Fn3485(m, cC+832, h, 5, cD, aM)
	a = m.M
	c = m.StepsLeft
	B = I
	goto i
bd:
	aM = cB
	goto be
a6:
	if 268435455 < uint32(ab) {
		goto E
	}
	aO = 1
	cG = 3
	cH = ab << (uint(cG) % 32)
	A = ab<<(uint(aO)%32) | base.B2i32(uint32(cG) < uint32(aO<<(uint(0-base.I32_clz(cH-aO))%32)-cH))
	goto a7
a8:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	gj = 48
	gk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	gl = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(n)+48)), base.Ui32((A-aP)<<2)))
	gm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	cL = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if uint32(gm) < uint32(cL) {
		w = v
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	gn = *(*int32)(unsafe.Add(a, uint32(cM)+968))
	if gn != 0 {
		w = v
		goto c
	}
	cN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	cO = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if cO == -1 {
		goto bf
	}
	aQ = cO
bg:
	if uint32(cN) < uint32(aQ) {
		w = v
		goto c
	}
	m.StepsLeft = c - 1
	Fn3485(m, cM+832, n, 5, cN, aQ)
	a = m.M
	c = m.StepsLeft
	w = v
	goto c
bf:
	aQ = cL
	goto bg
a9:
	m.StepsLeft = c - 1
	Fn1132(m, e, (A-aP)<<2)
	a = m.M
	c = m.StepsLeft
	w = ac
	goto c
ba:
	gr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	base.MemoryCopy(m, B, gr, cQ)
	goto bb
af:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	U = hI
	ak = ai
	goto v
u:
	gy = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(gy)
	cZ = -1
	hK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aV = ad
	aW = 1
	c0 = aS
	aX = aU
	c1 = aT
	c2 = f
	bI = hK
	bJ = ai
bh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c3 = b + 40
	if c2 != 0 {
		C = aV
		aY = c3
		aj = bI
		T = bJ
		aZ = 1
		goto G
	}
	if aX == 1 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = aX | 1
	hM = *(*int64)(unsafe.Add(a, uint32(l0)+712))
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	C = gz
	aY = b + 128
	aj = bI
	T = hM
	aZ = 0
G:
	a0 = (aW + c0) & int32(int64(cZ<<(uint(cX)%32))^int64(cZ))
	a1 = C + a0<<2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a1
	if C != 0 {
		goto bj
	}
	c4 = 0
bk:
	c5 = C + c4<<2 + a0<<3
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 != 0 {
		goto bl
	}
	c6 = aY
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	hN = *(*int64)(unsafe.Add(a, uint32(c6)))
	U = hN
	ak = T
	goto v
bi:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	C = aV
	aY = c3
	aj = hL
	T = bJ
	aZ = 1
	goto G
bj:
	c4 = int32(1) << (uint(32-base.I32_wrap_i64(T)&255) % 32)
	goto bk
H:
	aV = C
	aW = aW + 1
	c0 = a0
	aX = a2
	c1 = a1
	c2 = aZ
	bI = aj
	bJ = T
	goto bh
bl:
	if a2&-2 != J {
		goto H
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c5)))
	gB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gA != gB {
		goto H
	}
	c6 = b + 128
	goto bm
ag:
	a4 = base.I32_wrap_i64(int64(uint64(U) >> 32))
	c8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 2 <= uint32(c8) {
		bl = c7
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(K) <= 1 {
		goto d
	}
	if c8 == 1 {
		goto bn
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	a5 = 32 - base.I32_wrap_i64(ak)&255
	if uint32(da+gF) < uint32(int32(uint32(int32(3)<<(uint(a5)%32))>>2)) {
		L = a4
		N = K
		goto k
	}
	db = 2
	dc = int32(1) << (uint(a5) % 32)
	if uint32(da) < uint32(int32(uint32(dc)>>(uint(db)%32))) {
		goto bo
	}
	dd = dc
bp:
	m.StepsLeft = c - 1
	gG = Fn2497(m, cU, dd, 1)
	a = m.M
	c = m.StepsLeft
	if gG == 2 {
		goto d
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+712)))
	df = 32 - de
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	a7 = int32(uint32(K) >> (uint(de) % 32))
	dg = 2
	a8 = a6 + a7<<(uint(dg)%32)
	dh = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(dh) < uint32(dg) {
		goto bq
	}
	dj = -1
	a9 = 1
	dk = dh
	dl = a8
	dm = a7
br:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(dl))) = dk | ba
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	bb = (a9 + dm) & int32(int64(dj<<(uint(df)%32))^int64(dj))
	bc = dn + bb<<2
	do = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(ba) < uint32(do) {
		a9 = a9 + ba
		dk = do
		dl = bc
		dm = bb
		goto br
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+712)))
	dp = bc
	dq = dn + int32(1)<<(uint(32-gH)%32)<<2 + bb<<3
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dq
	L = dp
	N = K
	goto k
bn:
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	c9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+728)) = gE - c9
	L = a4
	N = K | c9
	goto k
bo:
	dd = db << (uint(a5) % 32)
	goto bp
bq:
	if a6 != 0 {
		goto bt
	}
	di = 0
bu:
	dp = a8
	dq = a6 + di<<2 + a7<<3
	goto bs
bt:
	di = int32(1) << (uint(df) % 32)
	goto bu
ai:
	if bd != 0 {
		goto bv
	}
	dx = 0
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd + dx<<2 + be<<3
	L = bf
	N = ae
	goto k
bv:
	dx = int32(1) << (uint(du) % 32)
	goto bw
aw:
	bm = base.I32_wrap_i64(int64(uint64(V) >> 32))
	dK = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 2 <= uint32(dK) {
		bD = dJ
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(O) <= 1 {
		goto f
	}
	if dK == 1 {
		goto bx
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	bn = 32 - base.I32_wrap_i64(al)&255
	if uint32(dM+gS) < uint32(int32(uint32(int32(3)<<(uint(bn)%32))>>2)) {
		P = bm
		Q = O
		goto g
	}
	dN = 2
	dO = int32(1) << (uint(bn) % 32)
	if uint32(dM) < uint32(int32(uint32(dO)>>(uint(dN)%32))) {
		goto by
	}
	dP = dO
bz:
	m.StepsLeft = c - 1
	gT = Fn2503(m, cd, dP, 1)
	a = m.M
	c = m.StepsLeft
	if gT == 2 {
		goto f
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+360)))
	dR = 32 - dQ
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	bp = int32(uint32(O) >> (uint(dQ) % 32))
	dS = 2
	bq = bo + bp<<(uint(dS)%32)
	dT = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(dT) < uint32(dS) {
		goto bA
	}
	dV = -1
	br = 1
	dW = dT
	dX = bq
	dY = bp
bB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(dX))) = dW | bs
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	bt = (br + dY) & int32(int64(dV<<(uint(dR)%32))^int64(dV))
	bu = dZ + bt<<2
	d0 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if uint32(bs) < uint32(d0) {
		br = br + bs
		dW = d0
		dX = bu
		dY = bt
		goto bB
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+360)))
	d1 = bu
	d2 = dZ + int32(1)<<(uint(32-gU)%32)<<2 + bt<<3
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d2
	P = d1
	Q = O
	goto g
bx:
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	dL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = gR - dL
	P = bm
	Q = O | dL
	goto g
by:
	dP = dN << (uint(bn) % 32)
	goto bz
bA:
	if bo != 0 {
		goto bD
	}
	dU = 0
bE:
	d1 = bq
	d2 = bo + dU<<2 + bp<<3
	goto bC
bD:
	dU = int32(1) << (uint(dR) % 32)
	goto bE
au:
	if bv != 0 {
		goto bF
	}
	d9 = 0
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv + d9<<2 + bw<<3
	P = bx
	Q = af
	goto g
bF:
	d9 = int32(1) << (uint(d6) % 32)
	goto bG
ak:
	ew = 0
	goto at
al:
	eG = -532575944704
	goto am
an:
	et = es
	goto ao
ap:
	hh = *(*int32)(unsafe.Add(a, uint32(D)))
	hS = *(*int64)(unsafe.Add(a, uint32(hh-16)))
	*(*int64)(unsafe.Add(a, uint32(b+ep))) = hS
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -523986010112
	hm = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hm
	m.StepsLeft = c - 1
	hn = Fn2500(m, l0, l1, b+80)
	a = m.M
	c = m.StepsLeft
	ho = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hp
	ev = hn
	goto as
}
func Fn3554(m *base.Module, l0 int32, l1 int32) int32 {
	var ar uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, f0, e, d, bf, bg, f1, as, bh, at, bi, f2, r, bj, f3, au int32
	var bk, f4, f5, av, bl, bm, bn, Q, aw, bo, f6, bp, bq, f7, f8, R int32
	var S, f9, br, ga, gb, gc, bs, bt, bu, bv, ax, T, bw, bx, gd, ay int32
	var by, bz, ge, gf, gg, gh, gi, U, gj, bA, gk, gl, gm, bB, bC, gn int32
	var l, bD, az, bE, gp, gq, V, aA, gr, gs, gt, gu, gv, gw, gx, gy int32
	var bF, s, gz, aB, gA, gB, gC, gD, bG, gE, gF, gG, t, gH, gI, W int32
	var gJ, gK, gL, gM, gN, gO, gP, gQ, aC, bH, bI, bJ, aD, bK, bL, bM int32
	var A, gR, gS, gT, bN, gU, gV, gW, bO, bP, bQ, gX, X, Y, bR, bS int32
	var bT, bU, bV, bW, bX, aE, B, g, aF, Z, aG, aa, aH, ab, C, bY int32
	var aI, aJ, aK, ac, gY, bZ, b0, gZ, g0, g1, g2, g3, ad, g4, b1, g5 int32
	var g6, D, c, b2, g7, b3, b4, g8, g9, ha, b5, b6, E, b7, b8, hb int32
	var b9, ca, hc, hd, cb, he, hf, cc, cd, ce, cf, hg, hh, cg, ch, ci int32
	var hi, cj, hj, hk, hl, ae, hm, hn, ho, hp, ck, aL, n, cl, cm, hq int32
	var cn, hr, co, cp, af, ag, cq, cr, hs, aM, ht, cs, ct, hu, aN, hv int32
	var hw, hx, ah, hy, hz, hA, j, aO, hB, hC, hD, cu, hE, cv, cw, cx int32
	var cy, hF, hG, cz, cA, cB, hH, cC, hI, hJ, w, cD, hK, hL, cE, cF int32
	var cG, cH, hM, hN, cI, cJ, cK, hO, cL, hP, hQ, aP, cM, hR, hS, cN int32
	var hT, cO, hU, x, cP, hV, hW, cQ, cR, cS, cT, hX, hY, cU, cV, cW int32
	var hZ, cX, h0, h1, aQ, cY, h2, h3, cZ, h4, c0, h5, h6, c1, c2, c3 int32
	var c4, h7, h8, c5, c6, c7, h9, c8, ia, c9, ib, ic, da, db, dc, dd int32
	var id, ie, de, df, dg, ig, dh, ih, ii, aR, di, ij, ik, dj, il, dk int32
	var im, in, dl, dm, dn, do, io, ip, iq, ir, F, dp, dq, dr, ds, is int32
	var it, dt, du, dv, iu, dw, iv, iw, dx, dy, ix, G, iy, dz, dA, dB int32
	var dC, iz, iA, dD, dE, dF, iB, dG, iC, dH, dI, dJ, iD, dK, iE, iF int32
	var iG, H, dL, dM, dN, dO, iH, iI, dP, dQ, dR, iJ, dS, iK, iL, dT int32
	var dU, iM, I, iN, dV, dW, dX, dY, iO, iP, dZ, d0, d1, iQ, d2, iR int32
	var d3, d4, iS, iT, d5, d6, J, d7, d8, iU, d9, ea, iV, iW, eb, ec int32
	var iX, aS, iY, iZ, i0, ai, i1, i2, i3, i4, ed, ee, ef, eg, i5, i6 int32
	var eh, ei, ej, i7, ek, i8, i9, ja, jb, el, em, en, eo, jc, jd, ep int32
	var eq, er, je, es, jf, jg, et, aT, o, eu, ev, jh, ew, ji, ex, ey int32
	var aj, ak, ez, eA, jj, jk, p, eB, eC, eD, eE, jl, jm, eF, eG, eH int32
	var jn, eI, jo, jp, K, eJ, eK, eL, eM, jq, jr, eN, eO, eP, js, eQ int32
	var jt, ju, eR, eS, jv, L, jw, eT, eU, eV, eW, jx, jy, eX, eY, eZ int32
	var jz, e0, jA, jB, aU, e1, e2, jC, jD, jE, jF, jG, jH, e3, aV, q int32
	var e4, e5, jI, e6, jJ, e7, e8, al, am, e9, fa, jK, aW, an, fb, fc int32
	var N, aX, fd, fe, ff, jL, aY, jM, aZ, fg, jN, fh, jO, jP, jQ, h int32
	var O, a0, fi, jR, ao, fj, fk, jS, u, fl, jT, y, jU, jV, fm, jW int32
	var jX, fn, fo, jY, jZ, j0, a1, j1, fp, fq, fr, j2, j3, fs, ft, j4 int32
	var j5, j6, a2, fu, fv, k, j7, v, fw, j8, z, j9, ka, fx, kb, kc int32
	var fy, fz, kd, ke, kf, a3, kg, fA, fB, fC, kh, ki, fD, fE, kj, kk int32
	var kl, fF, fG, km, kn, a4, ko, kp, kq, fH, fI, fJ, kr, ks, a5, kt int32
	var ku, kv, kw, kx, ap, ky, kz, kA, a6, a7, a8, a9, ba, aq, fK, fL int32
	var P, bb, fM, fN, fO, kB, bc, kC, bd, fP, kD, fQ, kE, kF, f int32
	var kG, fR, fS, fT, fU, kH, kI, kJ, kK, kL, fV, fW, fX, fY, kM, kN int64
	var kO, kP, be, fZ, kQ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gv, gy, gL, gO, gT, gW, ha, hd, hh, hj, hv, hG, hI, hN, hP, hY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h0, h8, ia, ie, ih, ip, iq, it, iv, iA, iC, iE, iF, iI, iK, iP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iR, iT, iW, iY, i6, i8, jd, jf, jm, jo, jr, jt, jy, jA, jM, jZ
	_, _, _, _, _, _, _, _ = j0, j3, j5, ke, kf, ki, kk, kC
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
	kG = *(*int64)(unsafe.Add(a, uint32(l1)))
	fR = kG - 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = fR
	if 0 < fR {
		goto x
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if gd&1 != 0 {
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
	ge = 0
	gf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bz)))))
	if gf == ge {
		goto y
	}
	gg = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(gg)
y:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if gh != 0 {
		f = ay
		goto c
	}
	if by == 0 {
		goto T
	}
U:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 1000
x:
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bB = 1
	bC = gm - bB
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bC
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, uint32(gn+bC<<2)))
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
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	eB = int32(uint32(p) >> 3)
	eC = int32(1) << (uint(eB) % 32)
	eD = p&-1048576 | 64
	eE = eD + int32(uint32(p)>>6)&16380 - 256
	jl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eE)))))
	if eC&jl != 0 {
		goto f
	}
	if jk == 2 {
		goto aa
	}
	eF = 1
	eG = eB&131071 + eF
	eH = eD + int32(uint32(eG)>>3)&32764 - 256
	jn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eH)))))
	eI = eF << (uint(eG) % 32)
	if jn&eI != 0 {
		goto f
	}
	jo = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eH))), base.Ui32(eI)))
ab:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	eJ = int32(uint32(K) >> 3)
	eK = int32(1) << (uint(eJ) % 32)
	eL = K&-1048576 | 64
	eM = eL + int32(uint32(K)>>6)&16380 - 256
	jq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eM)))))
	if eK&jq != 0 {
		goto o
	}
	if jp == 2 {
		goto ac
	}
	eN = 1
	eO = eJ&131071 + eN
	eP = eL + int32(uint32(eO)>>3)&32764 - 256
	js = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eP)))))
	eQ = eN << (uint(eO) % 32)
	if js&eQ != 0 {
		goto o
	}
	jt = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eP))), base.Ui32(eQ)))
ad:
	ju = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(ju)+72))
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
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if jv&16 == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if L == 0 {
		goto f
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	eT = int32(uint32(L) >> 3)
	eU = int32(1) << (uint(eT) % 32)
	eV = L&-1048576 | 64
	eW = eV + int32(uint32(L)>>6)&16380 - 256
	jx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eW)))))
	if eU&jx != 0 {
		goto f
	}
	if jw == 2 {
		goto ag
	}
	eX = 1
	eY = eT&131071 + eX
	eZ = eV + int32(uint32(eY)>>3)&32764 - 256
	jz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eZ)))))
	e0 = eX << (uint(eY) % 32)
	if jz&e0 != 0 {
		goto f
	}
	jA = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eZ))), base.Ui32(e0)))
ah:
	m.StepsLeft = b - 1
	Fn3549(m, l0, L)
	a = m.M
	b = m.StepsLeft
f:
	jB = *(*int32)(unsafe.Add(a, uint32(p)))
	aU = *(*int32)(unsafe.Add(a, uint32(jB)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if e1 == 0 {
		goto p
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+36))
	if e2 == 0 {
		goto p
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if jC != 0 {
		goto ai
	}
	jD = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+36))
	m.StepsLeft = b - 1
	m.T0[jF].(func(*base.Module, int32, int32))(m, l0, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
p:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+6)))
	if jG&4 != 0 {
		goto aj
	}
	jH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(e3+6) <= uint32(jH) {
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
	jI = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	e6 = Fn1064(m, jI, q<<2)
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
	jO = m.G1
	*(*int32)(unsafe.Add(a, uint32(jO+40))) = fc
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
	gX = *(*int32)(unsafe.Add(a, uint32(bQ-12)))
	X = gX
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
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bo = 48
	if aw&bo == bo {
		goto au
	}
	bp = 1023
	bq = int32(uint32(aw)>>11) & bp
	if bq != bp {
		T = bq
		goto C
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f8+5))))
	S = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if S == 0 {
		ax = R
		goto D
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	br = f9&15 - 1
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ga&8 != 0 {
		goto av
	}
	gc = *(*int32)(unsafe.Add(a, uint32(S+br<<2)+44))
	bs = gc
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
	bw = T - int32(uint32(aw)>>6)&31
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
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(S+br<<1)+36)))
	bs = gb
	goto aw
ax:
	bv = bu
	goto ay
az:
	bx = bw
	goto aA
T:
	gi = m.G0
	U = gi - 16
	m.G0 = U
	gj = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	bA = Fn918(m, gj, 1, U+8)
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
	kH = fS - fU*fT
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(kH)
aG:
	m.G0 = U + 16
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if gl != 0 {
		goto ar
	}
	kI = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	kJ = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	kK = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(kI) <= uint64(kJ+kK*1000000000) {
		f = ay
		goto c
	}
	goto U
aF:
	gk = m.G1
	*(*int32)(unsafe.Add(a, uint32(gk+40))) = bA
	goto aG
Y:
	t = l & -8
	if t == 0 {
		W = i
		goto E
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gH != 0 {
		W = i
		goto E
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = gI
	W = l0
E:
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+12))
	m.StepsLeft = b - 1
	gL = m.T0[gK].(func(*base.Module, int32, int32, int32) int32)(m, l0, t+8, 8471142)
	a = m.M
	b = m.StepsLeft
	gM = *(*int32)(unsafe.Add(a, uint32(l0)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+12))
	m.StepsLeft = b - 1
	gO = m.T0[gN].(func(*base.Module, int32, int32, int32) int32)(m, l0, t+12, 8429445)
	a = m.M
	b = m.StepsLeft
	gP = *(*int32)(unsafe.Add(a, uint32(l0)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+48))
	m.StepsLeft = b - 1
	m.T0[gQ].(func(*base.Module, int32, int32, int32, int32))(m, e, l0, t+48, 8536707)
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
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(s)+29)))
	if gA&aB != 0 {
		f = aB
		goto c
	}
	gB = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if gB != 0 {
		goto h
	}
	gC = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if gC == 0 {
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
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gp != 0 {
		V = az
		goto G
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bD)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = gq
	V = l0
G:
	aA = *(*int32)(unsafe.Add(a, uint32(bE)))
	gr = *(*int32)(unsafe.Add(a, uint32(bD)+32))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(gr)+16)))
	if gs != 1 {
		goto aO
	}
	if aA == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	gw = *(*int32)(unsafe.Add(a, uint32(l0)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+24))
	m.StepsLeft = b - 1
	gy = m.T0[gx].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, 8470205)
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
	gt = *(*int32)(unsafe.Add(a, uint32(l0)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+28))
	m.StepsLeft = b - 1
	gv = m.T0[gu].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, 8479317)
	a = m.M
	b = m.StepsLeft
	goto H
aP:
	gD = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = gD
	bG = 1
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+29)))
	if gE&bG == 0 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	f = bG
	goto c
aM:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gz == 0 {
		goto aP
	}
	goto aN
aQ:
	gF = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if gF != 0 {
		goto h
	}
	gG = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if gG != 0 {
		goto h
	}
	goto aR
aH:
	bJ = bI
	goto aI
aL:
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	gU = *(*int32)(unsafe.Add(a, uint32(l0)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+8))
	m.StepsLeft = b - 1
	gW = m.T0[gV].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, 8508424)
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
	gR = *(*int32)(unsafe.Add(a, uint32(l0)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+16))
	m.StepsLeft = b - 1
	gT = m.T0[gS].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, 8409743)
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
	kE = m.G1
	*(*int32)(unsafe.Add(a, uint32(kE+40))) = fL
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
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	kx = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ap = 2
	*(*int32)(unsafe.Add(a, uint32(kw+kx<<(uint(ap)%32)))) = ac<<(uint(ap)%32) | aJ
	ky = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(ky+kz<<(uint(ap)%32))+4)) = aa
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = kA + ap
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
	kL = *(*int64)(unsafe.Add(a, uint32(l1)))
	fV = kL - 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = fV
	if 0 < fV {
		goto K
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if gY&1 != 0 {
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
	gZ = 0
	g0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b0)))))
	if g0 == gZ {
		goto L
	}
	g1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(g1)
L:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if g2 != 0 {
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
	hD = *(*int32)(unsafe.Add(a, uint32(c-8)))
	cu = hD & 3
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
	g3 = m.G0
	ad = g3 - 16
	m.G0 = ad
	g4 = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	b1 = Fn918(m, g4, 1, ad+8)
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
	kM = fW - fY*fX
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(kM)
bg:
	m.G0 = ad + 16
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if g6 != 0 {
		goto aU
	}
	kN = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	kO = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	kP = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(kN) <= uint64(kO+kP*1000000000) {
		goto s
	}
	goto aY
bf:
	g5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g5+40))) = b1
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
	he = *(*int32)(unsafe.Add(a, uint32(cb)))
	if he != 0 {
		goto b
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	cc = int32(uint32(c) >> 3)
	cd = int32(1) << (uint(cc) % 32)
	ce = cb - -64
	cf = ce + int32(uint32(c)>>6)&16380 - 256
	hg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cf)))))
	if cd&hg != 0 {
		goto b
	}
	if hf == 2 {
		goto bl
	}
	cg = 1
	ch = cc&131071 + cg
	ci = ce + int32(uint32(ch)>>3)&32764 - 256
	hi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ci)))))
	cj = cg << (uint(ch) % 32)
	if hi&cj != 0 {
		goto b
	}
	hj = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ci))), base.Ui32(cj)))
bm:
	if Z == D {
		goto J
	}
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ae = 2
	*(*int32)(unsafe.Add(a, uint32(hk+hl<<(uint(ae)%32)))) = D<<(uint(ae)%32) | aJ
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(hm+hn<<(uint(ae)%32))+4)) = aa
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ho + ae
	goto J
bi:
	aM = c & -1048576
	ht = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ht != 0 {
		goto b
	}
	cs = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	ct = aM + int32(uint32(c)>>6)&16380 - 192
	hu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ct)))))
	if cs&hu != 0 {
		goto b
	}
	aN = 0
	hv = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ct))), base.Ui32(cs)))
	if c == aN {
		ah = aN
		goto M
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if hw != 0 {
		ah = aN
		goto M
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hx
	ah = l0
M:
	hy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 3 <= uint32(hy) {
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
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(ck+2) <= uint32(hp) {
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
	hq = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	cn = Fn1064(m, hq, n<<2)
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
	g7 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if g7 != 0 {
		goto b
	}
	b3 = int32(1) << (uint(int32(uint32(c)>>3)) % 32)
	b4 = b2 + int32(uint32(c)>>6)&16380 - 192
	g8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4)))))
	if b3&g8 != 0 {
		goto b
	}
	g9 = 0
	ha = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(b4))), base.Ui32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b5&16 == g9 {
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
	hb = *(*int32)(unsafe.Add(a, uint32(b8)))
	if hb != 0 {
		goto b
	}
	b9 = int32(1) << (uint(int32(uint32(E)>>3)) % 32)
	ca = b8 + int32(uint32(E)>>6)&16380 - 192
	hc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ca)))))
	if b9&hc != 0 {
		goto b
	}
	hd = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ca))), base.Ui32(b9)))
	if b7&32 != 0 {
		b6 = E
		goto bv
	}
	goto b
bl:
	hh = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cf))), base.Ui32(cd)))
	goto bm
bp:
	af = cl
	ag = cm
	goto t
bq:
	hr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = hr
	ag = cm
	goto t
br:
	cp = co
	goto bs
bt:
	hs = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryFill(m, hs+cq<<2, int32(159), cr)
	goto bu
bn:
	hz = *(*int32)(unsafe.Add(a, uint32(l0)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+48))
	m.StepsLeft = b - 1
	m.T0[hA].(func(*base.Module, int32, int32, int32, int32))(m, e, l0, c+8, 8538090)
	a = m.M
	b = m.StepsLeft
	goto bo
a:
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	et = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(et+2) <= uint32(jg) {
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
	jh = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	ew = Fn1064(m, jh, o<<2)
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
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	el = int32(uint32(c) >> 3)
	em = int32(1) << (uint(el) % 32)
	en = j - -64
	eo = en + int32(uint32(c)>>6)&16380 - 256
	jc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eo)))))
	if em&jc != 0 {
		goto a
	}
	if jb == 2 {
		goto bC
	}
	ep = 1
	eq = el&131071 + ep
	er = en + int32(uint32(eq)>>3)&32764 - 256
	je = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(er)))))
	es = ep << (uint(eq) % 32)
	if je&es != 0 {
		goto a
	}
	jf = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(er))), base.Ui32(es)))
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
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	ed = int32(uint32(c) >> 3)
	ee = int32(1) << (uint(ed) % 32)
	ef = j - -64
	eg = ef + int32(uint32(c)>>6)&16380 - 256
	i5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eg)))))
	if ee&i5 != 0 {
		goto a
	}
	if i4 == 2 {
		goto bD
	}
	eh = 1
	ei = ed&131071 + eh
	ej = ef + int32(uint32(ei)>>3)&32764 - 256
	i7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ej)))))
	ek = eh << (uint(ei) % 32)
	if i7&ek != 0 {
		goto a
	}
	i8 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ej))), base.Ui32(ek)))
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
	iX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ec)))))
	if eb&iX != 0 {
		goto a
	}
	aS = 0
	iY = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ec))), base.Ui32(eb)))
	if c == aS {
		ai = aS
		goto N
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if iZ != 0 {
		ai = aS
		goto N
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i0
	ai = l0
N:
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 3 <= uint32(i1) {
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
	iS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d4)))))
	if d3&iS != 0 {
		goto a
	}
	iT = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(d4))), base.Ui32(d3)))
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
	in = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	dl = int32(uint32(c) >> 3)
	dm = int32(1) << (uint(dl) % 32)
	dn = j - -64
	do = dn + int32(uint32(c)>>6)&16380 - 256
	io = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(do)))))
	if dm&io != 0 {
		goto a
	}
	if in == 2 {
		goto bK
	}
	dH = 1
	dI = dl&131071 + dH
	dJ = dn + int32(uint32(dI)>>3)&32764 - 256
	iD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dJ)))))
	dK = dH << (uint(dI) % 32)
	if iD&dK != 0 {
		goto a
	}
	iE = 0
	iF = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dJ))), base.Ui32(dK)))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	dL = int32(uint32(H) >> 3)
	dM = int32(1) << (uint(dL) % 32)
	dN = H&-1048576 | 64
	dO = dN + int32(uint32(H)>>6)&16380 - 256
	iH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dO)))))
	if dM&iH != 0 {
		goto v
	}
	if iG == 2 {
		goto bL
	}
	dP = 1
	dQ = dL&131071 + dP
	dR = dN + int32(uint32(dQ)>>3)&32764 - 256
	iJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dR)))))
	dS = dP << (uint(dQ) % 32)
	if iJ&dS != 0 {
		goto v
	}
	iK = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dR))), base.Ui32(dS)))
bM:
	iL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(iL)+72))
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
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if iM&16 == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if I == 0 {
		goto j
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	dV = int32(uint32(I) >> 3)
	dW = int32(1) << (uint(dV) % 32)
	dX = I&-1048576 | 64
	dY = dX + int32(uint32(I)>>6)&16380 - 256
	iO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dY)))))
	if dW&iO != 0 {
		goto j
	}
	if iN == 2 {
		goto bP
	}
	dZ = 1
	d0 = dV&131071 + dZ
	d1 = dX + int32(uint32(d0)>>3)&32764 - 256
	iQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d1)))))
	d2 = dZ << (uint(d0) % 32)
	if iQ&d2 != 0 {
		goto j
	}
	iR = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(d1))), base.Ui32(d2)))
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
	ib = *(*int32)(unsafe.Add(a, uint32(c9)))
	if ib != 0 {
		goto k
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	da = int32(uint32(c) >> 3)
	db = int32(1) << (uint(da) % 32)
	dc = c9 - -64
	dd = dc + int32(uint32(c)>>6)&16380 - 256
	id = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dd)))))
	if db&id != 0 {
		goto k
	}
	if ic == 2 {
		goto bR
	}
	de = 1
	df = da&131071 + de
	dg = dc + int32(uint32(df)>>3)&32764 - 256
	ig = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dg)))))
	dh = de << (uint(df) % 32)
	if ig&dh != 0 {
		goto k
	}
	ih = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dg))), base.Ui32(dh)))
bS:
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(ii) < uint32(aR+1) {
		goto bT
	}
	dj = aR
bU:
	il = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dk = 1
	*(*int32)(unsafe.Add(a, uint32(il+dj<<2))) = c | dk
	im = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = im + dk
bV:
	goto a
bb:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	c1 = int32(uint32(c) >> 3)
	c2 = int32(1) << (uint(c1) % 32)
	c3 = j - -64
	c4 = c3 + int32(uint32(c)>>6)&16380 - 256
	h7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c4)))))
	if c2&h7 != 0 {
		goto a
	}
	if h6 == 2 {
		goto bW
	}
	c5 = 1
	c6 = c1&131071 + c5
	c7 = c3 + int32(uint32(c6)>>3)&32764 - 256
	h9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c7)))))
	c8 = c5 << (uint(c6) % 32)
	if h9&c8 != 0 {
		goto a
	}
	ia = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(c7))), base.Ui32(c8)))
	m.StepsLeft = b - 1
	Fn3541(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
a8:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	cv = int32(uint32(c) >> 3)
	cw = int32(1) << (uint(cv) % 32)
	cx = j - -64
	cy = cx + int32(uint32(c)>>6)&16380 - 256
	hF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cy)))))
	if cw&hF != 0 {
		goto a
	}
	if hE == 2 {
		goto bX
	}
	cz = 1
	cA = cv&131071 + cz
	cB = cx + int32(uint32(cA)>>3)&32764 - 256
	hH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cB)))))
	cC = cz << (uint(cA) % 32)
	if hH&cC != 0 {
		goto a
	}
	hI = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cB))), base.Ui32(cC)))
bY:
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if w != 0 {
		goto bZ
	}
b0:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(x) < 2 {
		goto a
	}
	cP = x & -1048576
	hV = *(*int32)(unsafe.Add(a, uint32(cP)))
	if hV != 0 {
		goto l
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	cQ = int32(uint32(x) >> 3)
	cR = int32(1) << (uint(cQ) % 32)
	cS = cP - -64
	cT = cS + int32(uint32(x)>>6)&16380 - 256
	hX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cT)))))
	if cR&hX != 0 {
		goto l
	}
	if hW == 2 {
		goto b1
	}
	cU = 1
	cV = cQ&131071 + cU
	cW = cS + int32(uint32(cV)>>3)&32764 - 256
	hZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cW)))))
	cX = cU << (uint(cV) % 32)
	if hZ&cX != 0 {
		goto l
	}
	h0 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cW))), base.Ui32(cX)))
b2:
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(h1) < uint32(aQ+1) {
		goto b3
	}
	cZ = aQ
b4:
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c0 = 1
	*(*int32)(unsafe.Add(a, uint32(h4+cZ<<2))) = x | c0
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h5 + c0
b5:
	goto a
a0:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB<<2)+uint32(_consts[9])))
	cu = hC
	goto a1
bX:
	hG = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cy))), base.Ui32(cw)))
	goto bY
bZ:
	cD = w & -1048576
	hK = *(*int32)(unsafe.Add(a, uint32(cD)))
	if hK != 0 {
		goto m
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	cE = int32(uint32(w) >> 3)
	cF = int32(1) << (uint(cE) % 32)
	cG = cD - -64
	cH = cG + int32(uint32(w)>>6)&16380 - 256
	hM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cH)))))
	if cF&hM != 0 {
		goto m
	}
	if hL == 2 {
		goto b6
	}
	cI = 1
	cJ = cE&131071 + cI
	cK = cG + int32(uint32(cJ)>>3)&32764 - 256
	hO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK)))))
	cL = cI << (uint(cJ) % 32)
	if hO&cL != 0 {
		goto m
	}
	hP = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cK))), base.Ui32(cL)))
b7:
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(hQ) < uint32(aP+1) {
		goto b8
	}
	cN = aP
b9:
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cO = 1
	*(*int32)(unsafe.Add(a, uint32(hT+cN<<2))) = w | cO
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = hU + cO
ca:
	goto b0
m:
	goto ca
b6:
	hN = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cH))), base.Ui32(cF)))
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
	hR = Fn3528(m, l0+36, int32(1)<<(uint(cM-base.I32_clz(aP))%32))
	a = m.M
	b = m.StepsLeft
	if hR == cM {
		goto cb
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cN = hS
	goto b9
l:
	goto b5
b1:
	hY = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cT))), base.Ui32(cR)))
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
	h2 = Fn3528(m, l0+36, int32(1)<<(uint(cY-base.I32_clz(aQ))%32))
	a = m.M
	b = m.StepsLeft
	if h2 == cY {
		goto cc
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cZ = h3
	goto b4
bW:
	h8 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(c4))), base.Ui32(c2)))
	m.StepsLeft = b - 1
	Fn3541(m, l0, c)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	goto bV
bR:
	ie = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dd))), base.Ui32(db)))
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
	ij = Fn3528(m, l0+36, int32(1)<<(uint(di-base.I32_clz(aR))%32))
	a = m.M
	b = m.StepsLeft
	if ij == di {
		goto cd
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	dj = ik
	goto bU
bK:
	ip = 0
	iq = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(do))), base.Ui32(dm)))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	dp = int32(uint32(F) >> 3)
	dq = int32(1) << (uint(dp) % 32)
	dr = F&-1048576 | 64
	ds = dr + int32(uint32(F)>>6)&16380 - 256
	is = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ds)))))
	if dq&is != 0 {
		goto w
	}
	if ir == 2 {
		goto ce
	}
	dt = 1
	du = dp&131071 + dt
	dv = dr + int32(uint32(du)>>3)&32764 - 256
	iu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dv)))))
	dw = dt << (uint(du) % 32)
	if iu&dw != 0 {
		goto w
	}
	iv = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dv))), base.Ui32(dw)))
cf:
	iw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(iw)+72))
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
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ix&16 == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G == 0 {
		goto n
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	dz = int32(uint32(G) >> 3)
	dA = int32(1) << (uint(dz) % 32)
	dB = G&-1048576 | 64
	dC = dB + int32(uint32(G)>>6)&16380 - 256
	iz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dC)))))
	if dA&iz != 0 {
		goto n
	}
	if iy == 2 {
		goto ci
	}
	dD = 1
	dE = dz&131071 + dD
	dF = dB + int32(uint32(dE)>>3)&32764 - 256
	iB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dF)))))
	dG = dD << (uint(dE) % 32)
	if iB&dG != 0 {
		goto n
	}
	iC = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dF))), base.Ui32(dG)))
cj:
	m.StepsLeft = b - 1
	Fn3549(m, l0, G)
	a = m.M
	b = m.StepsLeft
n:
	goto a
ce:
	it = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ds))), base.Ui32(dq)))
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn3538(m, l0, dx)
	a = m.M
	b = m.StepsLeft
	goto ch
ci:
	iA = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dC))), base.Ui32(dA)))
	goto cj
bL:
	iI = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dO))), base.Ui32(dM)))
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn3538(m, l0, dT)
	a = m.M
	b = m.StepsLeft
	goto bO
bP:
	iP = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dY))), base.Ui32(dW)))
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
	iU = *(*int32)(unsafe.Add(a, uint32(d8)))
	if iU != 0 {
		goto a
	}
	d9 = int32(1) << (uint(int32(uint32(J)>>3)) % 32)
	ea = d8 + int32(uint32(J)>>6)&16380 - 192
	iV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ea)))))
	if d9&iV != 0 {
		goto a
	}
	iW = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ea))), base.Ui32(d9)))
	if d7&32 != 0 {
		d6 = J
		goto ck
	}
	goto a
bH:
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+48))
	m.StepsLeft = b - 1
	m.T0[i3].(func(*base.Module, int32, int32, int32, int32))(m, e, l0, c+8, 8538090)
	a = m.M
	b = m.StepsLeft
	goto bI
bD:
	i6 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eg))), base.Ui32(ee)))
	goto bE
cl:
	ja = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ja
	m.StepsLeft = b - 1
	Fn5552(m, c, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	goto a
bF:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if i9 == 0 {
		goto cl
	}
	goto bG
bC:
	jd = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eo))), base.Ui32(em)))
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
	ji = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = ji
	ak = ev
	goto u
by:
	ey = ex
	goto bz
bA:
	jj = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryFill(m, jj+ez<<2, int32(159), eA)
	goto bB
aa:
	jm = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eE))), base.Ui32(eC)))
	goto ab
ac:
	jr = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eM))), base.Ui32(eK)))
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3538(m, l0, eR)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	jy = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(eW))), base.Ui32(eU)))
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
	jQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = jQ - 16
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
	kQ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if kQ != 1 {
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
	j7 = m.G0
	v = j7 - 16
	m.G0 = v
	if k&1048575 == 0 {
		goto cq
	}
	a3 = k & -1048576
	kg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a3|int32(uint32(k)>>17)&4)+192))))
	fA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a3)+152))))
	if int32(uint32(kg)>>(uint(int32(uint32(k)>>14))%32))&1 != 0 {
		goto cr
	}
	if fA != 0 {
		goto d
	}
	fD = int32(1) << (uint(int32(uint32(k)>>12)) % 32)
	fE = a3 + int32(uint32(k)>>15)&28
	kj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fE)+20))))
	if fD&kj != 0 {
		goto d
	}
	kk = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fE+20))), base.Ui32(fD)))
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
	km = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a4 = 2
	*(*int32)(unsafe.Add(a, uint32(km+kn<<(uint(a4)%32)))) = 1
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(ko+kp<<(uint(a4)%32))+4)) = g
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = kq + a4
P:
	fH = g + 16
	fI = 2
	fJ = 0
	if uint32(ao) <= uint32(fj) {
		goto ct
	}
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a5 = 2
	*(*int32)(unsafe.Add(a, uint32(kr+ks<<(uint(a5)%32)))) = 3
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(kt+ku<<(uint(a5)%32))+4)) = g
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = kv + a5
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
	jJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = jJ
	am = e5
	goto q
am:
	e8 = e7
	goto an
ao:
	jK = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryFill(m, jK+e9<<2, int32(159), fa)
	goto ap
cu:
	f = aV
	goto c
cv:
	jP = m.G1
	*(*int32)(unsafe.Add(a, uint32(jP+40))) = fh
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
	jM = base.B2i32(aW == 2)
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
	jL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aY = jL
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
	jN = 1
	*(*uint8)(unsafe.Add(a, uint32(an)+3460)) = uint8(jN)
	goto cB
cE:
	fg = -5
	goto cF
cm:
	jR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ao = jR
	goto cn
co:
	jS = m.G0
	u = jS - 16
	m.G0 = u
	if h&1048575 == 0 {
		goto cG
	}
	a1 = h & -1048576
	j1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1|int32(uint32(h)>>17)&4)+192))))
	fp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)+152))))
	if int32(uint32(j1)>>(uint(int32(uint32(h)>>14))%32))&1 != 0 {
		goto cH
	}
	if fp != 0 {
		goto e
	}
	fs = int32(1) << (uint(int32(uint32(h)>>12)) % 32)
	ft = a1 + int32(uint32(h)>>15)&28
	j4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ft)+20))))
	if fs&j4 != 0 {
		goto e
	}
	j5 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ft+20))), base.Ui32(fs)))
e:
	m.G0 = u + 16
	goto cp
cI:
	j6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j6+40))) = fm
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
	jT = *(*int32)(unsafe.Add(a, uint32(fk+996)+8))
	m.StepsLeft = b - 1
	y = Fn3405(m, jT+6328, h, u+8)
	a = m.M
	b = m.StepsLeft
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	if jU != 0 {
		goto cJ
	}
cK:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(y)+21)))
	if jW != 0 {
		goto e
	}
	jX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y&-1048576)+152))))
	if jX != 0 {
		goto Q
	}
	fn = int32(1) << (uint(int32(uint32(y)>>4)) % 32)
	fo = y&-16384 | int32(uint32(y)>>7)&124
	jY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fo)))))
	if fn&jY != 0 {
		goto Q
	}
	jZ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fo))), base.Ui32(fn)))
Q:
	j0 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(y)+16)), base.Ui32(int32(0)), base.Ui32(int32(1))))
	goto e
cJ:
	jV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	fm = Fn1046(m, jV)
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
	j2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fr)))))
	if fq&j2 != 0 {
		goto e
	}
	j3 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fr))), base.Ui32(fq)))
	goto e
cL:
	kl = m.G1
	*(*int32)(unsafe.Add(a, uint32(kl+40))) = fx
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
	j8 = *(*int32)(unsafe.Add(a, uint32(fk+996)+8))
	m.StepsLeft = b - 1
	z = Fn3405(m, j8+6328, k, v+8)
	a = m.M
	b = m.StepsLeft
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+12)))
	if j9 != 0 {
		goto cM
	}
cN:
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(z)+21)))
	if kb != 0 {
		goto d
	}
	kc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z&-1048576)+152))))
	if kc != 0 {
		goto R
	}
	fy = int32(1) << (uint(int32(uint32(z)>>4)) % 32)
	fz = z&-16384 | int32(uint32(z)>>7)&124
	kd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fz)))))
	if fy&kd != 0 {
		goto R
	}
	ke = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fz))), base.Ui32(fy)))
R:
	kf = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(z)+16)), base.Ui32(int32(0)), base.Ui32(int32(1))))
	goto d
cM:
	ka = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = b - 1
	fx = Fn1046(m, ka)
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
	kh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fC)))))
	if fB&kh != 0 {
		goto d
	}
	ki = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(fC))), base.Ui32(fB)))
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
	kF = m.G1
	*(*int32)(unsafe.Add(a, uint32(kF+40))) = fQ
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
	kC = base.B2i32(ba == 2)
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
	kB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bc = kB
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
	kD = 1
	*(*uint8)(unsafe.Add(a, uint32(aq)+3460)) = uint8(kD)
	goto cV
cY:
	fP = -5
	goto cZ
}
func Fn4038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eT, c, eU, bD, bE, ay, eV, eW, eX, eY, bF, bG, eZ, e0, bH, aa int32
	var ab, bI, bJ, e1, e2, e3, bK, e4, e5, bL, bM, e6, bN, az, aA, aB int32
	var bO, bP, bQ, e7, e8, e9, fa, fb, fc, fd, fe, bR, aC, bS, ff, bT int32
	var ac, bU, aD, fg, fh, fi, aE, fj, fk, bV, aF, fl, bW, ad, bX, bY int32
	var fm, aG, aH, aI, fn, fo, bZ, fp, fq, fr, fs, ft, fu, b0, b1, fv int32
	var fw, b2, aJ, b3, fx, fy, b4, ae, fz, fA, fB, G, fC, fD, fE, b5 int32
	var fF, fG, b6, b7, fH, b8, b9, fI, fJ, y, ca, cb, i, fK, d, cc int32
	var af, cd, fL, ce, aK, fM, cf, fN, fO, cg, ch, fP, fQ, j, H, ci int32
	var fR, fS, cj, v, ck, ag, fT, fU, ah, aL, aM, aN, fV, fW, aO, w int32
	var fX, aP, aQ, fY, cl, fZ, f0, f1, f2, f, cm, I, ai, cn, f3, co int32
	var aR, J, cp, k, aS, K, L, N, g, O, q, aT, cq, cr, cs, z int32
	var aU, aV, ct, aW, f4, cu, cv, cw, aX, cx, cy, A, f5, cz, cA, cB int32
	var f6, cC, cD, f7, cE, cF, f8, cG, cH, cI, f9, cJ, cK, aY, aZ, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, P, cT, cU, cV, cW, a0, cX, cY, cZ int32
	var aj, ak, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, al, am, db int32
	var dc, dd, de, a1, df, a2, dg, dh, ga, an, di, Q, a3, a4, dj, dk int32
	var dl, gb, dm, dn, do, dp, a5, o, R, dq, gc, gd, ge, gf, gg, dr int32
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, a6, gr, gs, gt, a7, B, ds int32
	var x, a8, S, a9, ba, dt, du, dv, bb, bc, bd, be, dw, dx, dy, dz int32
	var T, p, dA, C, D, dB, dC, dD, bf, dE, dF, dG, dH, gu, gv, gw int32
	var gx, gy, gz, ao, gA, gB, gC, gD, gE, gF, gG, dI, gH, gI, gJ, gK int32
	var gL, ap, gM, gN, aq, bg, bh, bi, gO, gP, bj, e, gQ, bk, bl, gR int32
	var dJ, gS, dK, dL, dM, bm, ar, gT, dN, bn, bo, dO, gU, dP, dQ, bp int32
	var bq, dR, gV, gW, br, as, gX, dS, bs, dT, gY, dU, dV, bt, bu, dW int32
	var gZ, g0, bv, dX, dY, g1, dZ, d0, d1, g2, d2, d3, d4, d5, g3, g4 int32
	var g5, g6, g7, g8, g9, ha, hb, d6, bw, d7, d8, d9, U, hc, hd, V int32
	var he, ea, hf, hg, eb, at, au, ec, ed, hh, hi, ee, hj, hk, ef, l int32
	var E, r, eg, F, bx, eh, ei, n, ej, ek, s, hl, el, em, hm, en int32
	var eo, ep, hn, eq, er, es, ho, by, et, eu, W, ev, ew, hp, ex, ey int32
	var av, ez, hq, eA, eB, hr, hs, eC, h, eD, t, eE, bz, eF, aw, eG int32
	var eH, eI, X, Y, Z, eJ, eK, eL, bA, eM, ht, bB, hu, eN, hv, hw int32
	var hx, hy, eO, ax int32
	var eP, bC, eQ, hz, hA, hB, hC, hD, eR, hE, hF, hG, hH, hI, hJ, eS int64
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, u int64
	_, _ = eX, eY
	eT = m.G0
	c = eT - 112
	m.G0 = c
	eU = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if eU == 1 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	bF = Fn3991(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	switch bF {
	case 0:
		ax = bF
		goto d
	default:
	case 2:
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eZ = *(*int32)(unsafe.Add(a, uint32(bG)))
	e0 = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	bH = 12
	aa = eZ + e0*bH
	ab = *(*int32)(unsafe.Add(a, uint32(aa-8)))
	bI = *(*int32)(unsafe.Add(a, uint32(aa-bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if e1 == 1 {
		goto G
	}
	switch ab {
	case 0:
		goto H
	case 1:
		bL = ab
		goto o
	default:
	}
b:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	m.StepsLeft = b - 1
	eV = Fn3887(m, ay, 8628560, 13)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eW = Fn3887(m, eV, 8519376, 8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eX = Fn3887(m, eW, 8629114, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4071(m, bE, l0)
	a = m.M
	b = m.StepsLeft
	if l2 != 0 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn3986(m, ay)
	a = m.M
	b = m.StepsLeft
	goto E
I:
	m.StepsLeft = b - 1
	eY = Fn3887(m, ay, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4072(m, bE, l2)
	a = m.M
	b = m.StepsLeft
	goto J
d:
	m.G0 = c + 112
	m.StepsLeft = b
	return ax
F:
	ax = 1
	goto d
p:
	eO = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+33)) = uint8(eO)
	ax = eO
	goto d
q:
	if 65535 <= uint32(bM+32767) {
		goto p
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if e6 != 1 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if bN <= 0 {
		goto r
	}
	az = l2 + 44
	aA = 0
	aB = 1
	bO = bN
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = 1
	bQ = 0
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if base.B2i32(aB&bP == bQ)|base.B2i32(e7 != bP) == bQ {
		goto L
	}
	bR = aB
	aC = bO
M:
	bS = aA + 1
	if bS < aC {
		az = az + 12
		aA = bS
		aB = bR
		bO = aC
		goto K
	}
r:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if ff != 1 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aD = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if fg == 1 {
		goto N
	}
O:
	if aD <= 0 {
		goto e
	}
	aE = aD
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	bV = aE - 1
	aF = fk + bV*12
	fl = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if fl != 0 {
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if ad <= 0 {
		goto j
	}
	bX = 1
	bY = *(*int32)(unsafe.Add(a, uint32(aF)))
	fm = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	aG = ad + bX
	aH = fm + ad<<(uint(bX)%32) - 2
	aI = l2 + 32 + (ad+bY)*12
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if aG+bY-2 < fn {
		goto R
	}
S:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if fp&1 != 0 {
		goto T
	}
	if uint32(bZ) < 256 {
		goto k
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ac)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+188))
	m.StepsLeft = b - 1
	m.T0[fu].(func(*base.Module, int32, int32))(m, ac, bT)
	a = m.M
	b = m.StepsLeft
e:
	fv = *(*int32)(unsafe.Add(a, uint32(l2)))
	fw = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	b2 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = fv + fw - b2
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if aJ != b2 {
		goto f
	}
	b3 = 1
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if fx&b3 == 0 {
		y = b3
		goto c
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ae = *(*int32)(unsafe.Add(a, uint32(b4)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if fz == 1 {
		goto U
	}
V:
	G = 3
	fC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if fC != 0 {
		y = G
		goto c
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	fF = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if b5 < fF {
		goto W
	}
X:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(fE))))
	m.StepsLeft = b - 1
	b8 = Fn4015(m, l0, l1, fH, c)
	a = m.M
	b = m.StepsLeft
	if b8 <= 0 {
		goto Y
	}
	if b8 != 1 {
		y = G
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b6&1&base.B2i32(256 <= uint32(b9)) != 0 {
		goto Z
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b7)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+68))
	m.StepsLeft = b - 1
	m.T0[fJ].(func(*base.Module, int32, int32, int32))(m, b7, b9, fy)
	a = m.M
	b = m.StepsLeft
	y = G
c:
	ca = 0
	cb = 1
	m.StepsLeft = b - 1
	Fn4032(m, l0, l1, y, cb, l2, ca, c+100)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	af = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if cd == cb {
		goto aa
	}
	ch = ca
ab:
	fP = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if fP == 0 {
		goto f
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(af)+8))
	H = *(*int32)(unsafe.Add(a, uint32(af)))
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fR = base.B2i32(ci <= H)
	if fR == 0 {
		goto ac
	}
ad:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+100))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	ck = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ck == 0 {
		goto ae
	}
	f = ck
af:
	cm = fK & 1
	I = ch + H + fQ
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ai < 2 {
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	co = f3
	aR = cn + 8
	J = 1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = *(*int64)(unsafe.Add(a, uint32(aR)))
	if uint32(co+1) < uint32(base.I32_wrap_i64(eP)) {
		goto ah
	}
	if J == ai {
		goto l
	}
	k = J
	aS = J
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = *(*int64)(unsafe.Add(a, uint32(K+aS<<3)))
	L = base.I32_wrap_i64(int64(uint64(bC) >> 32))
	N = base.I32_wrap_i64(bC)
	g = k
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = g << 3
	q = g
	aT = K - 8 + O
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = 0
	if q <= cq {
		z = cq
		goto al
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(aT)))
	if uint32(L+1) < uint32(base.I32_wrap_i64(eQ)) {
		goto am
	}
	cr = 1
	cs = q - cr
	if uint32(N) <= uint32(base.I32_wrap_i64(int64(uint64(eQ)>>32))+cr) {
		q = cs
		aT = aT - 8
		goto ak
	}
	z = cs + 1
al:
	if g == z {
		goto an
	}
	cK = z << 3
	aY = K + cK
	aZ = z + 1
	if g == aZ {
		goto ao
	}
	cP = *(*int32)(unsafe.Add(a, uint32(O+K-4)))
	if uint32(L) < uint32(cP) {
		goto ap
	}
	cQ = L
aq:
	cR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(N) < uint32(cR) {
		goto ar
	}
	cS = cR
as:
	if k <= g {
		goto g
	}
	P = k - g
	if g <= z {
		goto at
	}
	c7 = 0
	if g+1 != k {
		goto au
	}
	df = c7
av:
	a2 = 3
	dg = df << (uint(a2) % 32)
	dh = *(*int32)(unsafe.Add(a, uint32(f)))
	hJ = *(*int64)(unsafe.Add(a, uint32(dh+g<<(uint(a2)%32)+dg)))
	*(*int64)(unsafe.Add(a, uint32(dg+(dh+aZ<<(uint(a2)%32))))) = hJ
g:
	ga = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(ga+cK))) = base.I64_extend_i32_u(cS) | base.I64_extend_i32_u(cQ)<<32
	an = k - g + z + 1
s:
	di = aS + 1
	if di < ai {
		k = an
		aS = di
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an
l:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cm == 0 {
		goto aw
	}
	a3 = Q
	a4 = Q<<3 | 4
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 <= 0 {
		a5 = Q >> 31 & Q
		goto ay
	}
	dj = a3 - 1
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	dl = a4 - 8
	gb = *(*int32)(unsafe.Add(a, uint32(dk+a4-12)))
	if 255 < uint32(gb) {
		a3 = dj
		a4 = dl
		goto ax
	}
	dm = dl + dk
	dn = 255
	do = *(*int32)(unsafe.Add(a, uint32(dm)))
	if uint32(dn) <= uint32(do) {
		goto az
	}
	dp = do
aA:
	*(*int32)(unsafe.Add(a, uint32(dm))) = dp
	a5 = dj + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a5
	o = a5
aB:
	if cm != 0 {
		goto aC
	}
	R = 65535
aD:
	dq = cd | base.B2i32(cj < I)
	switch o {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
t:
	m.StepsLeft = b - 1
	gp = Fn4078(m, j, v)
	a = m.M
	b = m.StepsLeft
	if gp == 0 {
		goto m
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if gq == 0 {
		goto u
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if a6 == 83 {
		goto m
	}
	if a6 == 115 {
		goto aG
	}
aH:
	gs = *(*int32)(unsafe.Add(a, uint32(d)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+176))
	m.StepsLeft = b - 1
	m.T0[gt].(func(*base.Module, int32, int32, int32))(m, d, base.I32_extend8_s(a6), i)
	a = m.M
	b = m.StepsLeft
a:
	if I <= cj {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = I
f:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if hb&1 != 0 {
		goto aI
	}
	d6 = 1
aJ:
	bw = 0
	d7 = 1
	d8 = base.B2i32(aJ == d7)
	d9 = c + 100
	m.StepsLeft = b - 1
	Fn4032(m, l0, l1, d6, bw, l2, d8, d9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4032(m, l0, l1, 4, bw, l2, d8, d9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bw
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(hc)
	hd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hd
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hK
	V = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = V
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = hR
	he = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = he
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l2
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	hf = *(*int32)(unsafe.Add(a, uint32(ea)))
	hg = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	eb = 12
	at = hf + hg*eb
	au = *(*int32)(unsafe.Add(a, uint32(at-8)))
	ec = *(*int32)(unsafe.Add(a, uint32(at-eb)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if ed == d7 {
		goto aK
	}
	switch au {
	case 0:
		goto aL
	case 1:
		ef = au
		goto v
	default:
		goto b
	}
G:
	switch ab {
	case 0:
		goto aM
	case 1:
		bK = ab
	default:
		goto b
	}
aN:
	bM = bJ - (bK + bI)
	goto q
aM:
	e2 = *(*int32)(unsafe.Add(a, uint32(aa-4)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	bK = e3
	goto aN
o:
	bM = bJ + bI + bL
	goto q
H:
	e4 = *(*int32)(unsafe.Add(a, uint32(aa-4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	bL = e5
	goto o
L:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+20))
	m.StepsLeft = b - 1
	fa = Fn3887(m, e9, 8628440, 24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fb = Fn658(m, fa, aA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fc = Fn3887(m, fb, 8485326, 33)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, fc)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	fe = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	bR = fe
	aC = fd
	goto M
N:
	fh = *(*int32)(unsafe.Add(a, uint32(bU)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh+aD*12-8)))
	if 2 <= uint32(fi) {
		goto b
	}
	goto O
j:
	if 1 < aE {
		aE = bV
		goto P
	}
	goto e
k:
	b0 = 1
	b1 = aG - b0
	if uint32(b0) < uint32(b1) {
		aG = b1
		aH = aH - 2
		aI = aI - 12
		goto Q
	}
	goto j
R:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if fo != 0 {
		goto k
	}
	goto S
T:
	m.StepsLeft = b - 1
	fq = Fn4015(m, l0, l1, bZ, c)
	a = m.M
	b = m.StepsLeft
	if fq != 0 {
		goto k
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ac)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+188))
	m.StepsLeft = b - 1
	m.T0[fs].(func(*base.Module, int32, int32))(m, ac, bT)
	a = m.M
	b = m.StepsLeft
	goto e
aO:
	*(*int64)(unsafe.Add(a, uint32(c))) = -2
	g5 = *(*int32)(unsafe.Add(a, uint32(d)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	m.StepsLeft = b - 1
	m.T0[g6].(func(*base.Module, int32, int32, int32, int32))(m, d, D, C, c)
	a = m.M
	b = m.StepsLeft
	g7 = *(*int32)(unsafe.Add(a, uint32(d)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+80))
	m.StepsLeft = b - 1
	m.T0[g8].(func(*base.Module, int32, int32, int32, int32))(m, d, x&65535, B, i)
	a = m.M
	b = m.StepsLeft
	g9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+28))
	m.StepsLeft = b - 1
	m.T0[ha].(func(*base.Module, int32, int32))(m, d, c)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = o << 1
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	gM = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	if uint32(gM) <= 11 {
		goto aP
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aq == 0 {
		goto w
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bh = (0-bg)&7 + bg
	bi = bh + 12
	gO = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if base.B2i32(uint32(gO) < uint32(bi))|base.B2i32(uint32(bi) < uint32(bg)) != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bi
	if bh != 0 {
		e = bh
		goto aQ
	}
w:
	m.StepsLeft = b - 1
	gP = Fn2611(m, ap, 12)
	a = m.M
	b = m.StepsLeft
	bj = gP
aR:
	if bj == 0 {
		goto aS
	}
	e = bj
aQ:
	gQ = *(*int32)(unsafe.Add(a, uint32(c+104)))
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl < bk {
		goto aT
	}
	dJ = 0
aU:
	*(*int32)(unsafe.Add(a, uint32(e))) = dJ
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	dK = 0
	dL = base.B2i32(gS&1 == dK)
	if dK < o {
		goto aV
	}
	dY = dL
aW:
	g1 = *(*int32)(unsafe.Add(a, uint32(e)))
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d0 = dZ - 1
	d1 = 2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1+d0<<(uint(d1)%32))))
	*(*int64)(unsafe.Add(a, uint32(c))) = -2
	if uint32(R) < uint32(g2) {
		goto aX
	}
	d2 = d0
aY:
	d3 = dY & 1
	if d3 != 0 {
		goto aZ
	}
	d4 = i
a0:
	if d3 != 0 {
		goto a1
	}
	d5 = c
a2:
	m.StepsLeft = b - 1
	Fn4033(m, d, e, 0, d2, 0, R, c, d4, d5)
	a = m.M
	b = m.StepsLeft
	g3 = *(*int32)(unsafe.Add(a, uint32(d)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+28))
	m.StepsLeft = b - 1
	m.T0[g4].(func(*base.Module, int32, int32))(m, d, c)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	if o < 17 {
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if gH&1 != 0 {
		goto a3
	}
	gK = *(*int32)(unsafe.Add(a, uint32(dI)+92))
	m.StepsLeft = b - 1
	gL = m.T0[gK].(func(*base.Module, int32, int32, int32) int32)(m, d, f, i)
	a = m.M
	b = m.StepsLeft
	if gL != 0 {
		goto a
	}
	goto h
a4:
	if base.B2i32(uint32(T-9) < 4294967290)|base.B2i32(4 < uint32(base.I32_popcnt(p))) != 0 {
		goto n
	}
	C = R & (p ^ -1)
	D = C & x
	dB = base.B2i32(D == x) & base.B2i32(uint32(D) <= uint32(B))
	if p != 0 {
		goto a5
	}
	dG = dB
a6:
	if T != dG {
		goto n
	}
	dH = 0
	gu = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if gu == 1 {
		goto a7
	}
a8:
	if ci <= H {
		ao = dH
		goto x
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ds)))
	if gy&C != C {
		ao = dH
		goto x
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	ao = base.B2i32(gz&C == D)
x:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if gA&1 == 0 {
		goto a9
	}
	if ao == 0 {
		goto aO
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+80))
	m.StepsLeft = b - 1
	m.T0[gG].(func(*base.Module, int32, int32, int32, int32))(m, d, x&65535, B, i)
	a = m.M
	b = m.StepsLeft
	goto a
u:
	m.StepsLeft = b - 1
	Fn624(m, 8518415, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613722
	base.Wasm_trap_unreachable()
	for {
	}
U:
	fA = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(ae+fA*12-8)))
	if 2 <= uint32(fB) {
		goto b
	}
	goto V
W:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l2+44+b5*12))))
	if fG != 0 {
		y = G
		goto c
	}
	goto X
Y:
	if b6&1 != 0 {
		y = G
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8598120
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	fL = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	ce = 12
	aK = af + fL*ce
	fM = *(*int32)(unsafe.Add(a, uint32(aK-ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(aK-8)))
	switch cf {
	case 0:
		goto ba
	case 1:
		cg = cf
	default:
		goto b
	}
bb:
	ch = 0 - (fM + cg)
	goto ab
ba:
	fN = *(*int32)(unsafe.Add(a, uint32(aK-4)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+8))
	cg = fO
	goto bb
ac:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l2+44+H*12))))
	if fS != 0 {
		goto f
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 2
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	fT = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	if uint32(fT) <= 11 {
		goto bc
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah == 0 {
		goto y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aM = (0-aL)&7 + aL
	aN = aM + 12
	fV = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if base.B2i32(uint32(fV) < uint32(aN))|base.B2i32(uint32(aN) < uint32(aL)) != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aN
	if aM != 0 {
		w = aM
		goto bd
	}
y:
	m.StepsLeft = b - 1
	fW = Fn2611(m, ag, 12)
	a = m.M
	b = m.StepsLeft
	aO = fW
be:
	if aO == 0 {
		goto bf
	}
	w = aO
bd:
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(c+108)))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ < aP {
		goto bg
	}
	cl = 0
bh:
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if fZ == 0 {
		goto u
	}
	f0 = int32(*(*int8)(unsafe.Add(a, uint32(j)+8)))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4079(m, f0, w, 0, f1)
	a = m.M
	b = m.StepsLeft
	f2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = f2
	goto af
bf:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	m.StepsLeft = b - 1
	fU = Fn2612(m, ag, 12)
	a = m.M
	b = m.StepsLeft
	aO = fU
	goto be
bg:
	m.StepsLeft = b - 1
	fY = Fn4037(m, fX, aP)
	a = m.M
	b = m.StepsLeft
	cl = fY
	goto bh
ah:
	cp = J + 1
	if ai != cp {
		co = base.I32_wrap_i64(int64(uint64(eP) >> 32))
		aR = aR + 8
		J = cp
		goto ag
	}
	goto l
am:
	g = q - 1
	goto aj
an:
	if g < k {
		goto bi
	}
	cJ = K
bj:
	*(*int64)(unsafe.Add(a, uint32(cJ+g<<3))) = bC
	an = k + 1
	goto s
bi:
	aU = k - g
	aV = aU & 3
	if aV != 0 {
		goto bk
	}
	aX = aU
bl:
	if uint32(g-k) <= 4294967292 {
		goto bm
	}
bn:
	f9 = *(*int32)(unsafe.Add(a, uint32(f)))
	cJ = f9
	goto bj
bk:
	ct = aV
	aW = k << 3
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(f)))
	cu = f4 + aW
	cv = 8
	hz = *(*int64)(unsafe.Add(a, uint32(cu-cv)))
	*(*int64)(unsafe.Add(a, uint32(cu))) = hz
	cw = ct - 1
	if cw != 0 {
		ct = cw
		aW = aW - cv
		goto bo
	}
	aX = aU - aV
	goto bl
bm:
	cx = 3
	cy = aX + 4
	A = aX<<(uint(cx)%32) + g<<(uint(cx)%32) - 32
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	cz = f5 + A
	cA = 32
	cB = 24
	hA = *(*int64)(unsafe.Add(a, uint32(cz+cB)))
	*(*int64)(unsafe.Add(a, uint32(cz+cA))) = hA
	f6 = *(*int32)(unsafe.Add(a, uint32(f)))
	cC = f6 + A
	cD = 16
	hB = *(*int64)(unsafe.Add(a, uint32(cC+cD)))
	*(*int64)(unsafe.Add(a, uint32(cC+cB))) = hB
	f7 = *(*int32)(unsafe.Add(a, uint32(f)))
	cE = f7 + A
	cF = 8
	hC = *(*int64)(unsafe.Add(a, uint32(cE+cF)))
	*(*int64)(unsafe.Add(a, uint32(cE+cD))) = hC
	f8 = *(*int32)(unsafe.Add(a, uint32(f)))
	cG = f8 + A
	hD = *(*int64)(unsafe.Add(a, uint32(cG)))
	*(*int64)(unsafe.Add(a, uint32(cG+cF))) = hD
	cH = 4
	cI = cy - cH
	if cH < cI {
		cy = cI
		A = A - cA
		goto bp
	}
	goto bn
ao:
	eR = *(*int64)(unsafe.Add(a, uint32(aY)))
	cL = base.I32_wrap_i64(int64(uint64(eR) >> 32))
	if uint32(cL) < uint32(L) {
		goto bq
	}
	cM = cL
br:
	cN = base.I32_wrap_i64(eR)
	if uint32(N) < uint32(cN) {
		goto bs
	}
	cO = cN
bt:
	*(*int64)(unsafe.Add(a, uint32(aY))) = base.I64_extend_i32_u(cM)<<32 | base.I64_extend_i32_u(cO)
	an = k
	goto s
bq:
	cM = L
	goto br
bs:
	cO = N
	goto bt
ap:
	cQ = cP
	goto aq
ar:
	cS = N
	goto as
at:
	if P&1 != 0 {
		goto bu
	}
	a0 = P
bv:
	if k == g+1 {
		goto g
	}
	cX = a0 << 3
	cY = 0
	if cY < q {
		goto bw
	}
	cZ = cY
bx:
	aj = cX + cZ<<3
	ak = cX + O - 8
	c0 = a0 + 2
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	hF = *(*int64)(unsafe.Add(a, uint32(ak+c1)))
	*(*int64)(unsafe.Add(a, uint32(c1+aj))) = hF
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	c3 = 8
	hG = *(*int64)(unsafe.Add(a, uint32(ak+c2-c3)))
	*(*int64)(unsafe.Add(a, uint32(c2+aj-c3))) = hG
	c4 = 16
	c5 = 2
	c6 = c0 - c5
	if c5 < c6 {
		aj = aj - c4
		ak = ak - c4
		c0 = c6
		goto by
	}
	goto g
bu:
	cT = P - 1
	cU = 3
	cV = cT << (uint(cU) % 32)
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	hE = *(*int64)(unsafe.Add(a, uint32(cW+O+cV)))
	*(*int64)(unsafe.Add(a, uint32(cV+(cW+aZ<<(uint(cU)%32))))) = hE
	a0 = cT
	goto bv
bw:
	cZ = q
	goto bx
au:
	c8 = 0
	if c8 < q {
		goto bz
	}
	c9 = c8
bA:
	da = c7
	al = c9<<3 + 16
	am = O
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	dc = 8
	hH = *(*int64)(unsafe.Add(a, uint32(db+am)))
	*(*int64)(unsafe.Add(a, uint32(db+al-dc))) = hH
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	hI = *(*int64)(unsafe.Add(a, uint32(dd+am+dc)))
	*(*int64)(unsafe.Add(a, uint32(dd+al))) = hI
	de = 16
	a1 = da + 2
	if P&-2 != a1 {
		da = a1
		al = al + de
		am = am + de
		goto bB
	}
	if P&1 == 0 {
		goto g
	}
	df = a1
	goto av
bz:
	c9 = q
	goto bA
aw:
	o = Q
	goto aB
az:
	dp = dn
	goto aA
aC:
	R = 255
	goto aD
aF:
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	gh = *(*int32)(unsafe.Add(a, uint32(dr)))
	if gh != 0 {
		goto t
	}
	gi = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	if uint32(gi) < uint32(R) {
		goto t
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if gj&1 != 0 {
		goto bC
	}
	if dq == 0 {
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(d)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+172))
	m.StepsLeft = b - 1
	m.T0[gn].(func(*base.Module, int32, int32, int32))(m, d, I, i)
	a = m.M
	b = m.StepsLeft
	goto a
aE:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if gc&1 == 0 {
		goto bD
	}
bE:
	if dq == 0 {
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+172))
	m.StepsLeft = b - 1
	m.T0[gg].(func(*base.Module, int32, int32, int32))(m, d, I, i)
	a = m.M
	b = m.StepsLeft
	goto a
bD:
	gd = *(*int32)(unsafe.Add(a, uint32(d)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+188))
	m.StepsLeft = b - 1
	m.T0[ge].(func(*base.Module, int32, int32))(m, d, i)
	a = m.M
	b = m.StepsLeft
	goto bE
bC:
	gk = *(*int32)(unsafe.Add(a, uint32(d)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+188))
	m.StepsLeft = b - 1
	m.T0[gl].(func(*base.Module, int32, int32))(m, d, i)
	a = m.M
	b = m.StepsLeft
	goto a
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(a7+o<<3-4)))
	if 65535 < uint32(B) {
		goto n
	}
	if o <= 0 {
		goto h
	}
	ds = l2 + 36 + H*12
	x = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = 0
	S = a8
	a9 = a8
	ba = a8
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = *(*int64)(unsafe.Add(a, uint32(a7+ba<<3)))
	dt = base.I32_wrap_i64(eS)
	du = base.I32_wrap_i64(int64(uint64(eS) >> 32))
	if uint32(du) < uint32(dt) {
		T = S
		p = a9
		goto z
	}
	dv = 8
	if S <= dv {
		goto bG
	}
	bb = S
bH:
	bc = S
	bd = dt
	be = a9
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bc == bb {
		goto bJ
	}
	dw = 1
	dx = bc + dw
	dy = bd ^ x | be
	dz = bd + dw
	if uint32(dz) <= uint32(du) {
		bc = dx
		bd = dz
		be = dy
		goto bI
	}
	T = dx
	p = dy
z:
	dA = ba + 1
	if o != dA {
		S = T
		a9 = p
		ba = dA
		goto bF
	}
	goto a4
aG:
	gr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if gr != 1 {
		goto m
	}
	goto aH
bG:
	bb = dv
	goto bH
bJ:
	T = bb + 1
	p = be
	goto z
a5:
	dC = 0
	dD = dB
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = (dC - p) & p
	dE = bf | D
	dF = dD + base.B2i32(uint32(x) <= uint32(dE))&base.B2i32(uint32(dE) <= uint32(B))
	if bf != p {
		dC = bf
		dD = dF
		goto bK
	}
	dG = dF
	goto a6
a7:
	gv = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+20))
	m.StepsLeft = b - 1
	gx = Fn3887(m, gw, 8434879, 19)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, gx)
	a = m.M
	b = m.StepsLeft
	goto a8
a9:
	if ao == 0 {
		goto bL
	}
bM:
	gD = *(*int32)(unsafe.Add(a, uint32(d)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+84))
	m.StepsLeft = b - 1
	m.T0[gE].(func(*base.Module, int32, int32, int32, int32))(m, d, x&65535, B, i)
	a = m.M
	b = m.StepsLeft
	goto a
bL:
	gB = *(*int32)(unsafe.Add(a, uint32(d)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	m.StepsLeft = b - 1
	m.T0[gC].(func(*base.Module, int32, int32, int32, int32))(m, d, D, C, i)
	a = m.M
	b = m.StepsLeft
	goto bM
a3:
	gI = *(*int32)(unsafe.Add(a, uint32(dI)+88))
	m.StepsLeft = b - 1
	gJ = m.T0[gI].(func(*base.Module, int32, int32, int32) int32)(m, d, f, i)
	a = m.M
	b = m.StepsLeft
	if gJ == 0 {
		goto h
	}
	goto a
aS:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	m.StepsLeft = b - 1
	gN = Fn2612(m, ap, 12)
	a = m.M
	b = m.StepsLeft
	bj = gN
	goto aR
aT:
	m.StepsLeft = b - 1
	gR = Fn3989(m, gQ, bk)
	a = m.M
	b = m.StepsLeft
	dJ = gR
	goto aU
aV:
	dM = o
	bm = 4
	ar = dL
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = *(*int32)(unsafe.Add(a, uint32(f)))
	dN = gT + bm
	bn = *(*int32)(unsafe.Add(a, uint32(dN-4)))
	if bn == 0 {
		goto bO
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bo < dO {
		goto bP
	}
	dP = 1
	dQ = dO<<(uint(dP)%32) | dP
	m.StepsLeft = b - 1
	bp = Fn11164(m, v, dQ, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < bq {
		goto bQ
	}
	br = bq
bR:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dQ
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = br + 1
	*(*int32)(unsafe.Add(a, uint32(bp+br<<2))) = bn
	as = ar
A:
	gX = *(*int32)(unsafe.Add(a, uint32(dN)))
	dS = gX + 1
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bs < dT {
		goto bS
	}
	dU = 1
	dV = dT<<(uint(dU)%32) | dU
	m.StepsLeft = b - 1
	bt = Fn11164(m, v, dV, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < bu {
		goto bT
	}
	bv = bu
bU:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bv + 1
	*(*int32)(unsafe.Add(a, uint32(bt+bv<<2))) = dS
bV:
	dX = dM - 1
	if dX != 0 {
		dM = dX
		bm = bm + 8
		ar = as
		goto bN
	}
	dY = as
	goto aW
bO:
	as = ar ^ 1
	goto A
bP:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bo + 1
	gU = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(gU+bo<<2))) = bn
	as = ar
	goto A
bQ:
	dR = bq << 2
	if dR != 0 {
		goto bW
	}
bX:
	gW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	br = gW
	goto bR
bW:
	gV = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, bp, gV, dR)
	goto bX
bS:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bs + 1
	gY = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(gY+bs<<2))) = dS
	goto bV
bT:
	dW = bu << 2
	if dW != 0 {
		goto bY
	}
bZ:
	g0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bv = g0
	goto bU
bY:
	gZ = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, bt, gZ, dW)
	goto bZ
aX:
	d2 = dZ - d1
	goto aY
aZ:
	d4 = c
	goto a0
a1:
	d5 = i
	goto a2
aI:
	m.StepsLeft = b - 1
	Fn4032(m, l0, l1, 2, 0, l2, base.B2i32(aJ == 1), c+100)
	a = m.M
	b = m.StepsLeft
	d6 = 3
	goto aJ
B:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	r = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(l < E)|base.B2i32(r <= l) == E {
		goto b0
	}
	if r <= 0 {
		X = E
		Y = U
		Z = V
		goto i
	}
	eC = r & 7
	if uint32(r) < 8 {
		eF = E
		goto C
	}
	h = c
	eD = E
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(h+44))) = uint16(t)
	u = 0
	*(*int64)(unsafe.Add(a, uint32(h+36))) = u
	*(*int64)(unsafe.Add(a, uint32(h+48))) = u
	*(*uint16)(unsafe.Add(a, uint32(h+56))) = uint16(t)
	*(*int64)(unsafe.Add(a, uint32(h+60))) = u
	*(*uint16)(unsafe.Add(a, uint32(h+68))) = uint16(t)
	*(*int64)(unsafe.Add(a, uint32(h+72))) = u
	*(*uint16)(unsafe.Add(a, uint32(h+80))) = uint16(t)
	*(*int64)(unsafe.Add(a, uint32(h+84))) = u
	*(*uint16)(unsafe.Add(a, uint32(h+92))) = uint16(t)
	eE = h + 96
	*(*int64)(unsafe.Add(a, uint32(eE))) = u
	*(*uint16)(unsafe.Add(a, uint32(h+104))) = uint16(t)
	*(*int64)(unsafe.Add(a, uint32(h+108))) = u
	*(*uint16)(unsafe.Add(a, uint32(h+116))) = uint16(t)
	*(*uint16)(unsafe.Add(a, uint32(h+128))) = uint16(t)
	*(*int64)(unsafe.Add(a, uint32(h+120))) = u
	bz = eD + 8
	if r&2147483640 != bz {
		h = eE
		eD = bz
		goto b1
	}
	if eC != 0 {
		eF = bz
		goto C
	}
	X = 0
	Y = U
	Z = V
i:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X
	eJ = Z - l
	eK = 0
	if eK < eJ {
		goto b2
	}
	eL = eK
b3:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eL
	bA = l + Y
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	eM = bA >> 31
	if 32767 <= uint32(bA^eM-eM) {
		goto p
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ht + bB
	hu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hu&-4 | ed<<(uint(bB)%32)
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	hv = *(*int32)(unsafe.Add(a, uint32(eN)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+12))
	m.StepsLeft = b - 1
	hx = m.T0[hw].(func(*base.Module, int32, int32, int32) int32)(m, eN, l1, c)
	a = m.M
	b = m.StepsLeft
	hy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = hy - bB
	ax = hx
	goto d
aK:
	switch au {
	case 0:
		goto b4
	case 1:
		ee = au
	default:
		goto b
	}
b5:
	l = 0 - (ee + ec)
	goto B
b4:
	hh = *(*int32)(unsafe.Add(a, uint32(at-4)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	ee = hi
	goto b5
v:
	l = ef + ec
	goto B
aL:
	hj = *(*int32)(unsafe.Add(a, uint32(at-4)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+8))
	ef = hk
	goto v
b0:
	eg = 1
	F = r - l
	if F <= eg {
		goto b6
	}
	bx = F
b7:
	eh = bx & 3
	ei = 0
	if 4 <= F {
		goto b8
	}
	et = ei
b9:
	eu = 12
	W = et*eu + c + 36
	ev = eh
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = W + l*eu
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(ew)+8)))
	*(*uint16)(unsafe.Add(a, uint32(W)+8)) = uint16(hp)
	hW = *(*int64)(unsafe.Add(a, uint32(ew)))
	*(*int64)(unsafe.Add(a, uint32(W))) = hW
	ex = ev - 1
	if ex != 0 {
		W = W + 12
		ev = ex
		goto ca
	}
cb:
	if r <= F {
		X = F
		Y = U
		Z = V
		goto i
	}
	ey = 12
	av = r*ey - l*ey + c + 36
	ez = F
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = 0
	*(*uint16)(unsafe.Add(a, uint32(av)+8)) = uint16(hq)
	*(*int64)(unsafe.Add(a, uint32(av))) = 0
	eA = ez + 1
	eB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if eA < eB {
		av = av + 12
		ez = eA
		goto cc
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hs = *(*int32)(unsafe.Add(a, uint32(c)))
	X = eB - l
	Y = hs
	Z = hr
	goto i
b6:
	bx = eg
	goto b7
b8:
	n = c
	ej = ei
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = 44
	s = n + l*12
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(s+ek))))
	*(*uint16)(unsafe.Add(a, uint32(n+ek))) = uint16(hl)
	el = 36
	hS = *(*int64)(unsafe.Add(a, uint32(s+el)))
	*(*int64)(unsafe.Add(a, uint32(n+el))) = hS
	em = 56
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(s+em))))
	*(*uint16)(unsafe.Add(a, uint32(n+em))) = uint16(hm)
	en = 48
	eo = n + en
	hT = *(*int64)(unsafe.Add(a, uint32(s+en)))
	*(*int64)(unsafe.Add(a, uint32(eo))) = hT
	ep = 68
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(s+ep))))
	*(*uint16)(unsafe.Add(a, uint32(n+ep))) = uint16(hn)
	eq = 60
	hU = *(*int64)(unsafe.Add(a, uint32(s+eq)))
	*(*int64)(unsafe.Add(a, uint32(n+eq))) = hU
	er = 72
	hV = *(*int64)(unsafe.Add(a, uint32(s+er)))
	*(*int64)(unsafe.Add(a, uint32(n+er))) = hV
	es = 80
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(s+es))))
	*(*uint16)(unsafe.Add(a, uint32(n+es))) = uint16(ho)
	by = ej + 4
	if bx&2147483644 != by {
		n = eo
		ej = by
		goto cd
	}
	if eh == 0 {
		goto cb
	}
	et = by
	goto b9
C:
	aw = eF*12 + c + 36
	eG = eC
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = 0
	*(*uint16)(unsafe.Add(a, uint32(aw)+8)) = uint16(eH)
	*(*int64)(unsafe.Add(a, uint32(aw))) = 0
	eI = eG - 1
	if eI != 0 {
		aw = aw + 12
		eG = eI
		goto ce
	}
	X = eH
	Y = U
	Z = V
	goto i
b2:
	eL = eJ
	goto b3
}
func Fn5303(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, dR, c, f, h, dS, dT, dU, dV, dW, bI, dX, av, dY, bJ, dZ int32
	var d0, H, d1, d2, d3, d4, d5, d6, d7, aw, d8, d9, bK, e, ax, aa int32
	var ay, ea, t, eb, I, ec, bL, ed, ee, ef, bM, eg, bN, eh, bO, ei int32
	var ej, ek, ab, el, em, bP, en, eo, bQ, ep, eq, er, bR, es, bS, et int32
	var ac, eu, ev, az, bT, ew, p, ex, bU, bV, J, ey, aA, z, aB, ez int32
	var eA, bW, bX, eB, eC, eD, eE, eF, eG, aC, bY, bZ, eH, b0, ad, eI int32
	var b1, aD, b2, aE, b3, b4, aF, eJ, b5, b6, b7, b8, j, eK, u, eL int32
	var eM, eN, eO, eP, eQ, eR, b9, eS, aG, eT, ca, eU, eV, eW, eX, ae int32
	var eY, aH, eZ, cb, e0, e1, e2, cc, af, e3, cd, aI, ce, aJ, cf, aK int32
	var cg, e4, ch, ci, cj, ck, k, e5, v, e6, e7, e8, e9, fa, fb, fc int32
	var cl, fd, fe, ff, fg, aL, fh, fi, aM, cm, cn, C, fj, co, aN, aO int32
	var ag, fk, D, aP, fl, ah, K, cp, aQ, fm, fn, cq, L, ai, cr, fo int32
	var cs, fp, fq, fr, aR, fs, ft, aS, ct, cu, fu, cv, fv, N, fw, fx int32
	var fy, fz, fA, fB, fC, aT, fD, cw, cx, fE, O, fF, fG, fH, fI, fJ int32
	var fK, fL, aU, fM, fN, fO, fP, cy, cz, fQ, aV, fR, cA, cB, fS, P int32
	var fT, fU, fV, fW, fX, fY, fZ, aW, f0, f1, cC, Q, aX, i, cD, aY int32
	var aZ, a0, R, g, cE, E, cF, f2, f3, cG, a1, a2, a3, cH, f4, f5 int32
	var f6, f7, f8, cI, f9, q, ga, gb, gc, gd, cJ, cK, ge, cL, cM, a4 int32
	var r, gf, gg, a5, gh, gi, gj, cN, cO, gk, a6, gl, gm, gn, cP, aj int32
	var gp, cQ, a7, cR, a8, cS, a9, cT, gq, cU, cV, cW, cX, l, gr, w int32
	var gs, gt, gu, gv, gw, gx, gy, cY, gz, gA, gB, gC, gD, ba, gE, gF int32
	var gG, gH, bb, cZ, gI, s, gJ, c0, c1, S, gK, bc, A, bd, gL, gM int32
	var c2, c3, gN, gO, gP, gQ, gR, gS, be, c4, c5, gT, c6, ak, gU, c7 int32
	var bf, c8, bg, c9, da, bh, gV, db, dc, dd, de, n, gW, x, gX, gY int32
	var gZ, g0, g1, g2, g3, df, g4, bi, g5, dg, g6, g7, g8, al, g9, bj int32
	var ha, dh, hb, hc, hd, di, am, he, dj, bk, dk, bl, dl, dm, bm, hf int32
	var dn, do, dp, dq, o, hg, y, hh, hi, hj, hk, hl, hm, hn, dr, ho int32
	var hp, hq, hr, bn, hs, ht, bo, ds, dt, F, hu, du, bp, bq, an, hv int32
	var G, br, hw, ao, T, dv, bs, hx, hy, dw, U, ap, dx, hz, dy, hA int32
	var hB, hC, bt, hD, hE, bu, dz, dA, hF, dB, hG, V, hH, hI, hJ, hK int32
	var hL, hM, hN, bv, hO, dC, hP, W, hQ, hR, hS, hT, hU, hV, hW, bw int32
	var hX, hY, hZ, h0, dD, dE, dF, dG, h1, X, h2, h3, h4, h5, h6, h7 int32
	var h8, bx, h9, dH, ia, Y, ib, ic, id, ie, ig, ih, ii, by, ij, Z int32
	var d, B, bz, bA, bB, dI, bC, dJ, aq, ik, il, im, dK, ar, in, io int64
	var dL, ip, dM, iq, ir, is, it, iu, iv, iw, ix, iy, iz, bD, bE, bF int64
	var dN, bG, dO, as, iA, iB, iC, dP, at, iD, iE, dQ, iF, bH, iG, iH int64
	var iI, iJ, iK, iL, iM, iN, iO, iP int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eg, es, eI, eS, eV, eW, e3, fd, fh, ga, gb, gc, gp, gz, gE, gU
	_, _, _, _, _, _, _, _, _, _, _ = g4, g7, g8, he, ho, hs, ip, iq, iu, iF, iK
	au = 0
	dR = m.G0
	c = dR - 464
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	h = f & 255
	B = base.I64_extend_i32_u(int32(base.Ui32(int32(2147483647)) >> (uint(h) % 32)))
	if uint64(d) <= uint64(B) {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8614736
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = c + 464
	m.StepsLeft = b
	return Z
m:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = au
	goto l
I:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607926
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8619288
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = int32(1) << (uint(h) % 32)
	dH = c + 240
	ia = m.G0
	Y = ia - 16
	m.G0 = Y
	ib = *(*int32)(unsafe.Add(a, _consts[16]))
	if ib == 0 {
		goto b
	}
	ic = *(*int32)(unsafe.Add(a, _consts[17]))
	if ic == 0 {
		goto b
	}
	id = *(*int32)(unsafe.Add(a, _consts[18]))
	if id == 0 {
		goto b
	}
	ie = *(*int32)(unsafe.Add(a, _consts[19]))
	if ie == 0 {
		goto b
	}
	ig = *(*int32)(unsafe.Add(a, _consts[20]))
	ih = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ig)))))
	if ih < 3 {
		goto b
	}
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if ii == 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = dH
	m.StepsLeft = b - 1
	by = Fn5133(m, 8530370, dH)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = by
	ij = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn2034(m, 25936656, ij, 3, 8452465, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, by)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = Y + 16
	goto m
M:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8590102
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613530
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8607926
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = int32(1) << (uint(h) % 32)
	dG = c + 96
	h1 = m.G0
	X = h1 - 16
	m.G0 = X
	h2 = *(*int32)(unsafe.Add(a, _consts[16]))
	if h2 == 0 {
		goto c
	}
	h3 = *(*int32)(unsafe.Add(a, _consts[17]))
	if h3 == 0 {
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, _consts[18]))
	if h4 == 0 {
		goto c
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[19]))
	if h5 == 0 {
		goto c
	}
	h6 = *(*int32)(unsafe.Add(a, _consts[20]))
	h7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h6)))))
	if h7 < 3 {
		goto c
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if h8 == 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = dG
	m.StepsLeft = b - 1
	bx = Fn5133(m, 8530370, dG)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bx
	h9 = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn2034(m, 25936656, h9, 3, 8452465, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = X + 16
	goto m
R:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8590102
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613530
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8588313
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1037)))
	if dS == 0 {
		goto T
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if dT == 1 {
		goto U
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if cy == 0 {
		goto V
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+401)) = cz
	fQ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+400)) = uint8(fQ)
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = cz
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = f
	if 31 <= uint32(h) {
		goto N
	}
	if uint64(bE) < uint64(B) {
		goto W
	}
	bF = B
X:
	dN = base.I64_extend_i32_u(int32(base.Ui32(int32(1073741824)) >> (uint(h) % 32)))
	if uint64(dN) < uint64(d) {
		goto Y
	}
	bG = dN
Z:
	if uint64(bF) < uint64(bG) {
		goto aa
	}
	dO = bG
ab:
	as = dO
ac:
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = as
	if uint64(as) < uint64(d) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = f
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = aV
	*(*uint8)(unsafe.Add(a, uint32(c)+360)) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = d
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = d
	iA = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = iC
	m.StepsLeft = b - 1
	cA = Fn5302(m, fR, f, c+280, c+264, c+384, c+360)
	a = m.M
	b = m.StepsLeft
	if cA == aV {
		goto ad
	}
	Q = cA
ae:
	aX = int32(1) << (uint(h) % 32)
	dQ = d * base.I64_extend_i32_u(aX)
	if base.I32_wrap_i64(int64(uint64(dQ)>>32)) != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+412)) = l0
	m.StepsLeft = b - 1
	i = Fn11186(m, l0, 8637760, 8, 4, 25454032)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto af
	}
	aZ = i + 40
	*(*int64)(unsafe.Add(a, uint32(aZ))) = -541165879296
	a0 = base.I32_wrap_i64(dQ)
	*(*int64)(unsafe.Add(a, uint32(i+24))) = base.I64_extend_i32_u(a0)
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = -532575944704
	R = 2
	bH = *(*int64)(unsafe.Add(a, uint32(c+416)))
	*(*int64)(unsafe.Add(a, uint32(i+32))) = bH
	if uint64(bH) < 18446743571198377984 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bH)&-1048576)))
	if g == 0 {
		goto j
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if cE != i {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(R) < uint32(E) {
		goto ag
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(g)+196))
	cG = f3 + E
	if uint32(cG) < uint32(R) {
		goto o
	}
	a1 = 3
	a2 = cG
ah:
	if uint32(R) < uint32(E) {
		goto ai
	}
	a3 = E
aj:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = a3
	if uint32(a1) < uint32(a2) {
		goto ak
	}
	cH = a1
al:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = cH - a3
am:
	*(*int64)(unsafe.Add(a, uint32(i+16))) = base.I64_extend_i32_u(Q + 56)
	iG = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = iG&4294967288 | -541165879292
	if a0 == 0 {
		goto a
	}
	cI = i & -1048576
	f9 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if f9 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(cI)+32))
	ga = 48
	gb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+48))))
	gc = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(q)+48)), base.Ui32(a0)))
	gd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+48))))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+60))
	if uint32(gd) < uint32(cJ) {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(q)))
	ge = *(*int32)(unsafe.Add(a, uint32(cK)+968))
	if ge != 0 {
		goto a
	}
	cL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+48))))
	cM = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if cM == -1 {
		goto an
	}
	a4 = cM
ao:
	if uint32(cL) < uint32(a4) {
		goto a
	}
	r = cK + 832
	gf = 5
	gg = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(gg+172)))
	gh = *(*int32)(unsafe.Add(a, uint32(a5)+112))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+968))
	if gi != 0 {
		goto a
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	cN = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+2349)) = uint16(cN)
	cO = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+2348)) = uint8(cO)
	*(*uint8)(unsafe.Add(a, uint32(r)+2351)) = uint8(cN)
	*(*int64)(unsafe.Add(a, uint32(r)+2340)) = base.I64_extend_i32_u(cL) | base.I64_extend_i32_u(a4)<<32
	if gj == cO {
		goto ap
	}
	gB = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+2316)) = uint8(gB)
	gC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+3196))))
	if gC != 99 {
		goto a
	}
aq:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+3196)), uint32(gf))
	gD = *(*int32)(unsafe.Add(a, uint32(r)))
	ba = *(*int32)(unsafe.Add(a, uint32(gD)+68))
	gE = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ba)+1260)), base.Ui32(int32(2))))
	gF = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ba)+1276)), uint32(gF))
	m.StepsLeft = b - 1
	Fn7353(m, ba)
	a = m.M
	b = m.StepsLeft
a:
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+796))
	if gH != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = i
	c4 = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 300
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = c5
	if i != 0 {
		goto at
	}
	dD = c5
	dE = c4
	dF = 0
au:
	*(*int32)(unsafe.Add(a, uint32(dE))) = dD
	Z = dF
	goto l
U:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+42)))
	if dV == 0 {
		goto av
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if dW == 0 {
		goto aw
	}
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+401)) = bI
	dX = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+400)) = uint8(dX)
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = bI
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = f
	if 31 <= uint32(h) {
		goto S
	}
	if uint64(bA) < uint64(B) {
		goto ax
	}
	bB = B
ay:
	dI = base.I64_extend_i32_u(int32(base.Ui32(int32(1073741824)) >> (uint(h) % 32)))
	if uint64(dI) < uint64(d) {
		goto az
	}
	bC = dI
aA:
	if uint64(bB) < uint64(bC) {
		goto aB
	}
	dJ = bC
aC:
	aq = dJ
aD:
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = aq
	if uint64(aq) < uint64(d) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = f
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = av
	*(*uint8)(unsafe.Add(a, uint32(c)+360)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = d
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = d
	ik = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = il
	im = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = im
	m.StepsLeft = b - 1
	bJ = Fn5908(m, dY, f, c+128, c+112, c+384, c+360)
	a = m.M
	b = m.StepsLeft
	if bJ == av {
		goto aE
	}
	e = bJ
aF:
	ax = int32(1) << (uint(h) % 32)
	dL = d * base.I64_extend_i32_u(ax)
	if base.I32_wrap_i64(int64(uint64(dL)>>32)) != 0 {
		goto P
	}
	aa = base.I32_wrap_i64(dL)
	ay = 0
	ea = m.G0
	t = ea - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = ay
	eb = 45
	*(*uint8)(unsafe.Add(a, uint32(t)+20)) = uint8(eb)
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	m.StepsLeft = b - 1
	I = Fn6851(m, l0, 25489032, 8637760, t+12)
	a = m.M
	b = m.StepsLeft
	if I == ay {
		goto aG
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dM = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[21])))
	if dM == -1 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[21]))) = dM + 1
	ei = *(*int32)(unsafe.Add(a, uint32(I)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei&-1048576)+32))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ek == 1 {
		goto aI
	}
	bP = aa + 24
aJ:
	m.StepsLeft = b - 1
	en = Fn3832(m, ej, e, bP)
	a = m.M
	b = m.StepsLeft
	if en != 0 {
		goto aK
	}
	eo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+4))))
	if eo != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8609588
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 356, 0, 1)
	a = m.M
	b = m.StepsLeft
	Z = au
	goto l
aw:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = bz
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = bz
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = bz
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = f
	aq = B
	goto aD
ax:
	bB = bA
	goto ay
az:
	bC = d
	goto aA
aB:
	dJ = bB
	goto aC
aE:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+400)))
	if dZ == 0 {
		goto aM
	}
	dK = aq
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int64(uint64(dK) >> 1)
	if uint64(ar) <= uint64(d) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = ar
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ar
	in = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = in
	io = *(*int64)(unsafe.Add(a, uint32(c)+320))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = io
	m.StepsLeft = b - 1
	bK = Fn5908(m, d9, f, c+80, c - -64, c+384, c+360)
	a = m.M
	b = m.StepsLeft
	if bK == 0 {
		dK = ar
		goto aN
	}
	e = bK
	goto aF
aM:
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(1) << (uint(h) % 32)
	d0 = m.G0
	H = d0 - 16
	m.G0 = H
	d1 = *(*int32)(unsafe.Add(a, _consts[16]))
	if d1 == 0 {
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[17]))
	if d2 == 0 {
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[18]))
	if d3 == 0 {
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[19]))
	if d4 == 0 {
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[20]))
	d6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d5)))))
	if d6 < 3 {
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if d7 == 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = c
	m.StepsLeft = b - 1
	aw = Fn5133(m, 8530370, c)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aw
	d8 = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn2034(m, 25936656, d8, 3, 8452465, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = H + 16
	goto m
aO:
	bY = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = ac
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 300
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = bZ
	if ac == 0 {
		goto aP
	}
	ir = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, _consts[22]))))
	if 1610612737 <= uint64(ir) {
		goto aQ
	}
	is = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, _consts[22]))))
	if uint64(is) < 536870913 {
		goto p
	}
	eV = 0
	it = int64(*(*uint32)(unsafe.Add(a, uint32(e)+88)))
	eW = 25954192
	iu = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, _consts[23])), base.Ui64(it)))
	iv = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, _consts[23]))))
	if uint64(iv) < 536870913 {
		goto t
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ae = eX + 832
	eY = *(*int32)(unsafe.Add(a, uint32(ae)))
	aH = *(*int32)(unsafe.Add(a, uint32(eY)+68))
	eZ = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eZ+172)))
	if aH != cb {
		goto n
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(cb)+112))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+968))
	if e1&-2 == 2 {
		goto n
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(e2)+3668)) = uint8(cc)
	af = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	e3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(af)+4020)), base.Ui32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(af)+944))
	if cd == 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(af)+940))
	ce = cd << 2
	aJ = ce - 4
	cf = 28
	if aJ&cf != cf {
		goto aR
	}
	ck = aI
aS:
	if uint32(aJ) < 28 {
		goto u
	}
	k = ck
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(k)))
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(e5)+2316)) = uint8(v)
	e6 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*uint8)(unsafe.Add(a, uint32(e6)+2316)) = uint8(v)
	e7 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*uint8)(unsafe.Add(a, uint32(e7)+2316)) = uint8(v)
	e8 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*uint8)(unsafe.Add(a, uint32(e8)+2316)) = uint8(v)
	e9 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*uint8)(unsafe.Add(a, uint32(e9)+2316)) = uint8(v)
	fa = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*uint8)(unsafe.Add(a, uint32(fa)+2316)) = uint8(v)
	fb = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*uint8)(unsafe.Add(a, uint32(fb)+2316)) = uint8(v)
	fc = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*uint8)(unsafe.Add(a, uint32(fc)+2316)) = uint8(v)
	cl = k + 32
	if cl != aI+ce {
		k = cl
		goto aT
	}
u:
	fd = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(af)+4020)), base.Ui32(int32(1))))
	fe = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+3196))))
	if fe != 99 {
		goto n
	}
	ff = 23
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ae)+3196)), uint32(ff))
	fg = *(*int32)(unsafe.Add(a, uint32(ae)))
	aL = *(*int32)(unsafe.Add(a, uint32(fg)+68))
	fh = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aL)+1260)), base.Ui32(int32(2))))
	fi = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aL)+1276)), uint32(fi))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	cm = aM + 24168
	m.StepsLeft = b - 1
	cn = Fn1044(m, cm)
	a = m.M
	b = m.StepsLeft
	if cn == 0 {
		goto aU
	}
	fp = m.G1
	*(*int32)(unsafe.Add(a, uint32(fp+40))) = cn
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8612353
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+796))
	if ev != 0 {
		goto aV
	}
aW:
	m.G0 = t + 32
	goto aO
aG:
	ec = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+4))))
	if ec != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8609588
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ac = ay
	goto q
aY:
	eh = m.G1
	*(*int32)(unsafe.Add(a, uint32(eh+40))) = bN
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	bL = 1
	ed = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e)+4)), base.Ui32(bL)))
	if ed == bL {
		goto aZ
	}
a0:
	goto v
aZ:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ee != 1 {
		m.StepsLeft = b - 1
		Fn1210(m, e+12)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
		goto a0
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+88))
	bM = *(*int32)(unsafe.Add(a, _consts[24]))
	eg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	m.StepsLeft = b - 1
	bN = Fn932(m, e+24)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn1210(m, e+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e-bM+96)
	a = m.M
	b = m.StepsLeft
	ip = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[22])), base.Ui64(base.I64_extend_i32_u(bM+ef))))
	goto v
aI:
	ab = *(*int32)(unsafe.Add(a, _consts[24]))
	el = base.I32_rem_u_s(aa, ab)
	em = base.I32_rem_u_s(ab-el, ab)
	bP = ab + aa + em
	goto aJ
aK:
	*(*int64)(unsafe.Add(a, uint32(I+24))) = base.I64_extend_i32_u(aa)
	*(*int64)(unsafe.Add(a, uint32(I+16))) = base.I64_extend_i32_u(e)
	ac = I
	goto q
w:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = 0
	goto q
a1:
	et = m.G1
	*(*int32)(unsafe.Add(a, uint32(et+40))) = bS
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	bQ = 1
	ep = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e)+4)), base.Ui32(bQ)))
	if ep == bQ {
		goto a2
	}
a3:
	goto w
a2:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if eq != 1 {
		m.StepsLeft = b - 1
		Fn1210(m, e+12)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
		goto a3
	}
	er = *(*int32)(unsafe.Add(a, uint32(e)+88))
	bR = *(*int32)(unsafe.Add(a, _consts[24]))
	es = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	m.StepsLeft = b - 1
	bS = Fn932(m, e+24)
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn1210(m, e+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e-bR+96)
	a = m.M
	b = m.StepsLeft
	iq = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[22])), base.Ui64(base.I64_extend_i32_u(bR+er))))
	goto w
aV:
	az = t + 28
	bT = 0
	ew = m.G0
	p = ew - 16
	m.G0 = p
	ex = *(*int32)(unsafe.Add(a, uint32(az)))
	bU = *(*int32)(unsafe.Add(a, uint32(ex)+88))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+248))
	*(*int32)(unsafe.Add(a, uint32(bU)+248)) = bT
	if bV == bT {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(az)))
	ey = *(*int32)(unsafe.Add(a, uint32(J)+1100))
	if 1 < ey {
		goto x
	}
	aA = *(*int32)(unsafe.Add(a, uint32(J)+160))
	*(*int32)(unsafe.Add(a, uint32(J)+160)) = aA + 1
	z = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(z)+84))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1304)))
	if ez != 0 {
		aC = aA
		goto y
	}
	eA = *(*int32)(unsafe.Add(a, uint32(z)+1100))
	if eA == 4 {
		aC = aA
		goto y
	}
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(aB)+1304)) = uint8(bW)
	bX = 12
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z + bX
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bV
	eB = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p + 4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(z)+88))
	m.StepsLeft = b - 1
	Fn5501(m, eC, z, p+bX)
	a = m.M
	b = m.StepsLeft
	eD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	eF = 0
	*(*uint8)(unsafe.Add(a, uint32(aB)+1304)) = uint8(eF)
	eG = *(*int32)(unsafe.Add(a, uint32(J)+160))
	aC = eG - bW
y:
	*(*int32)(unsafe.Add(a, uint32(J)+160)) = aC
x:
	m.G0 = p + 16
	goto aW
aP:
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	Z = au
	goto l
t:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+400)))
	if fr != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	cw = 16
	cx = c + cw
	fE = m.G0
	O = fE - cw
	m.G0 = O
	fF = *(*int32)(unsafe.Add(a, _consts[16]))
	if fF == 0 {
		goto e
	}
	fG = *(*int32)(unsafe.Add(a, _consts[17]))
	if fG == 0 {
		goto e
	}
	fH = *(*int32)(unsafe.Add(a, _consts[18]))
	if fH == 0 {
		goto e
	}
	fI = *(*int32)(unsafe.Add(a, _consts[19]))
	if fI == 0 {
		goto e
	}
	fJ = *(*int32)(unsafe.Add(a, _consts[20]))
	fK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fJ)))))
	if fK < 3 {
		goto e
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if fL == 3 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cx
	m.StepsLeft = b - 1
	aU = Fn5133(m, 8531516, cx)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aU
	fM = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn2034(m, 25936656, fM, 3, 8452465, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = O + 16
a5:
	fN = *(*int32)(unsafe.Add(a, uint32(c)+308))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+300))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fP
	Z = fN
	goto l
p:
	iw = 0
	atomic.StoreUint64((*uint64)(unsafe.Add(a, _consts[23])), uint64(iw))
	goto t
aQ:
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(eH)+3668)) = uint8(b0)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eI = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ad)+4020)), base.Ui32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)+944))
	if b1 == 0 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ad)+940))
	b2 = b1 << 2
	aE = b2 - 4
	b3 = 28
	if aE&b3 != b3 {
		goto a6
	}
	b8 = aD
a7:
	if uint32(aE) < 28 {
		goto z
	}
	j = b8
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = *(*int32)(unsafe.Add(a, uint32(j)))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(eK)+2316)) = uint8(u)
	eL = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*uint8)(unsafe.Add(a, uint32(eL)+2316)) = uint8(u)
	eM = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*uint8)(unsafe.Add(a, uint32(eM)+2316)) = uint8(u)
	eN = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*uint8)(unsafe.Add(a, uint32(eN)+2316)) = uint8(u)
	eO = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*uint8)(unsafe.Add(a, uint32(eO)+2316)) = uint8(u)
	eP = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*uint8)(unsafe.Add(a, uint32(eP)+2316)) = uint8(u)
	eQ = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*uint8)(unsafe.Add(a, uint32(eQ)+2316)) = uint8(u)
	eR = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*uint8)(unsafe.Add(a, uint32(eR)+2316)) = uint8(u)
	b9 = j + 32
	if b9 != aD+b2 {
		j = b9
		goto a8
	}
z:
	eS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ad)+4020)), base.Ui32(int32(1))))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eT = *(*int32)(unsafe.Add(a, uint32(aG)+4092))
	if eT == 0 {
		goto a9
	}
ba:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = ca
	eU = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+448)) = uint8(eU)
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = ca
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = 9223372036854775807
	m.StepsLeft = b - 1
	Fn3488(m, aG+832, 1, c+416, 23)
	a = m.M
	b = m.StepsLeft
	goto p
a6:
	b4 = 0 - (int32(uint32(aE)>>2)+1)&7
	aF = aD
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(eJ)+2316)) = uint8(b5)
	b6 = aF + 4
	b7 = b4 + b5
	if b7 != 0 {
		b4 = b7
		aF = b6
		goto bb
	}
	b8 = b6
	goto a7
a9:
	*(*int64)(unsafe.Add(a, uint32(aG)+4076)) = 4294967296
	goto ba
n:
	goto p
aR:
	aK = aI
	cg = 0 - (int32(uint32(aJ)>>2)+1)&7
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(e4)+2316)) = uint8(ch)
	ci = aK + 4
	cj = cg + ch
	if cj != 0 {
		aK = ci
		cg = cj
		goto bc
	}
	ck = ci
	goto aS
bd:
	fq = m.G1
	*(*int32)(unsafe.Add(a, uint32(fq+40))) = cs
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	C = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[25])))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[26]))))
	if C != 0 {
		goto be
	}
	co = 0
bf:
	aN = co << 2
	aO = C + aN
	ag = aO + aN
	if C == 0 {
		goto bg
	}
	fk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1 < uint32(fk) {
		ah = C
		K = aO
		goto r
	}
	D = C + 4
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = D + aN
	if uint32(ag) <= uint32(aP) {
		ah = D
		K = aP
		goto r
	}
	fl = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(fl) < 2 {
		D = D + 4
		goto bh
	}
	ah = D
	K = aP
r:
	if K != ag {
		goto bi
	}
bj:
	m.StepsLeft = b - 1
	cs = Fn1046(m, cm)
	a = m.M
	b = m.StepsLeft
	if cs != 0 {
		goto bd
	}
	goto n
be:
	co = int32(1) << (uint(32-fj) % 32)
	goto bf
bg:
	ah = 0
	K = aO
	goto r
bi:
	cp = ah
	aQ = K
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	fn = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fm)+28)), uint32(fn))
	cq = 4
	L = aQ + cq
	ai = cp + cq
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ag) <= uint32(L) {
		goto bm
	}
	cr = 4
	fo = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(fo) < 2 {
		L = L + cr
		ai = ai + cr
		goto bl
	}
bm:
	if L != ag {
		cp = ai
		aQ = L
		goto bk
	}
	goto bj
a4:
	ix = *(*int64)(unsafe.Add(a, uint32(c)+384))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+308))
	fs = *(*int32)(unsafe.Add(a, uint32(aR)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	aS = *(*int32)(unsafe.Add(a, uint32(ft)))
	if base.B2i32(aS == 25454080)|base.B2i32(aS == 25454032)|base.B2i32(aS == 25454056) != 0 {
		goto bn
	}
	ct = 56
bo:
	cu = 16
	fu = *(*int32)(unsafe.Add(a, uint32(aR+cu)))
	iz = *(*int64)(unsafe.Add(a, uint32(ct+fu)))
	*(*int64)(unsafe.Add(a, uint32(c+56))) = iz
	*(*int32)(unsafe.Add(a, uint32(c+48))) = ax
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ix
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	cv = c + 32
	fv = m.G0
	N = fv - cu
	m.G0 = N
	fw = *(*int32)(unsafe.Add(a, _consts[16]))
	if fw == 0 {
		goto f
	}
	fx = *(*int32)(unsafe.Add(a, _consts[17]))
	if fx == 0 {
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, _consts[18]))
	if fy == 0 {
		goto f
	}
	fz = *(*int32)(unsafe.Add(a, _consts[19]))
	if fz == 0 {
		goto f
	}
	fA = *(*int32)(unsafe.Add(a, _consts[20]))
	fB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fA)))))
	if fB < 3 {
		goto f
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if fC == 3 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cv
	m.StepsLeft = b - 1
	aT = Fn5133(m, 8447735, cv)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aT
	fD = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn2034(m, 25936656, fD, 3, 8452465, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = N + 16
	goto a5
bn:
	iy = *(*int64)(unsafe.Add(a, uint32(aR+40)))
	if iy&7 != 4 {
		goto O
	}
	ct = -48
	goto bo
V:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = bD
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = bD
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = f
	as = B
	goto ac
W:
	bF = bE
	goto X
Y:
	bG = d
	goto Z
aa:
	dO = bF
	goto ab
ad:
	if cy == 0 {
		goto bp
	}
	dP = as
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int64(uint64(dP) >> 1)
	if uint64(at) <= uint64(d) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = at
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = at
	iD = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(c)+320))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = iE
	m.StepsLeft = b - 1
	cC = Fn5302(m, f1, f, c+224, c+208, c+384, c+360)
	a = m.M
	b = m.StepsLeft
	if cC == 0 {
		dP = at
		goto bq
	}
	Q = cC
	goto ae
bp:
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = int32(1) << (uint(h) % 32)
	cB = c + 144
	fS = m.G0
	P = fS - 16
	m.G0 = P
	fT = *(*int32)(unsafe.Add(a, _consts[16]))
	if fT == 0 {
		goto g
	}
	fU = *(*int32)(unsafe.Add(a, _consts[17]))
	if fU == 0 {
		goto g
	}
	fV = *(*int32)(unsafe.Add(a, _consts[18]))
	if fV == 0 {
		goto g
	}
	fW = *(*int32)(unsafe.Add(a, _consts[19]))
	if fW == 0 {
		goto g
	}
	fX = *(*int32)(unsafe.Add(a, _consts[20]))
	fY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fX)))))
	if fY < 3 {
		goto g
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if fZ == 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cB
	m.StepsLeft = b - 1
	aW = Fn5133(m, 8530370, cB)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aW
	f0 = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn2034(m, 25936656, f0, 3, 8452465, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = P + 16
	goto m
af:
	cD = *(*int32)(unsafe.Add(a, uint32(Q)+48))
	aY = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(aY^-1) < uint32(cD) {
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, Q-aY+56)
	a = m.M
	b = m.StepsLeft
	iF = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[22])), base.Ui64(base.I64_extend_i32_u(aY+cD))))
	goto a
br:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto am
o:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if f4 != 1 {
		goto j
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if f5 != 0 {
		goto j
	}
	if cE != 0 {
		goto bs
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = i
	f7 = *(*int32)(unsafe.Add(a, uint32(g)+172))
	f8 = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(f7) < uint32(f8) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto j
ag:
	cF = 3
	if uint32(cF) < uint32(E) {
		goto o
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+196))
	a1 = cF
	a2 = f2 + E
	goto ah
ai:
	a3 = R
	goto aj
ak:
	cH = a2
	goto al
bs:
	m.StepsLeft = b - 1
	f6 = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if f6 == 0 {
		goto br
	}
	goto bt
an:
	a4 = cJ
	goto ao
ap:
	gk = *(*int32)(unsafe.Add(a, uint32(r)))
	a6 = *(*int32)(unsafe.Add(a, uint32(gk)+68))
	if a6 != a5 {
		goto A
	}
	gl = *(*int32)(unsafe.Add(a, uint32(a5)+112))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+968))
	if gm&-2 == 2 {
		goto A
	}
	gn = *(*int32)(unsafe.Add(a, uint32(a6)+112))
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(gn)+3668)) = uint8(cP)
	aj = *(*int32)(unsafe.Add(a, uint32(a6)+112))
	gp = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aj)+4020)), base.Ui32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)+944))
	if cQ == 0 {
		goto B
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)+940))
	cR = cQ << 2
	a8 = cR - 4
	cS = 28
	if a8&cS != cS {
		goto bu
	}
	cX = a7
bv:
	if uint32(a8) < 28 {
		goto B
	}
	l = cX
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l)))
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(gr)+2316)) = uint8(w)
	gs = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*uint8)(unsafe.Add(a, uint32(gs)+2316)) = uint8(w)
	gt = *(*int32)(unsafe.Add(a, uint32(l+8)))
	*(*uint8)(unsafe.Add(a, uint32(gt)+2316)) = uint8(w)
	gu = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*uint8)(unsafe.Add(a, uint32(gu)+2316)) = uint8(w)
	gv = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*uint8)(unsafe.Add(a, uint32(gv)+2316)) = uint8(w)
	gw = *(*int32)(unsafe.Add(a, uint32(l+20)))
	*(*uint8)(unsafe.Add(a, uint32(gw)+2316)) = uint8(w)
	gx = *(*int32)(unsafe.Add(a, uint32(l+24)))
	*(*uint8)(unsafe.Add(a, uint32(gx)+2316)) = uint8(w)
	gy = *(*int32)(unsafe.Add(a, uint32(l+28)))
	*(*uint8)(unsafe.Add(a, uint32(gy)+2316)) = uint8(w)
	cY = l + 32
	if cY != a7+cR {
		l = cY
		goto bw
	}
B:
	gz = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aj)+4020)), base.Ui32(int32(1))))
	gA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+3196))))
	if gA == 99 {
		goto aq
	}
	goto a
A:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	a9 = a7
	cT = 0 - (int32(uint32(a8)>>2)+1)&7
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = *(*int32)(unsafe.Add(a, uint32(a9)))
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(gq)+2316)) = uint8(cU)
	cV = a9 + 4
	cW = cT + cU
	if cW != 0 {
		a9 = cV
		cT = cW
		goto bx
	}
	cX = cV
	goto bv
ar:
	bb = c + 412
	cZ = 0
	gI = m.G0
	s = gI - 16
	m.G0 = s
	gJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	c0 = *(*int32)(unsafe.Add(a, uint32(gJ)+88))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+248))
	*(*int32)(unsafe.Add(a, uint32(c0)+248)) = cZ
	if c1 == cZ {
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(bb)))
	gK = *(*int32)(unsafe.Add(a, uint32(S)+1100))
	if 1 < gK {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(S)+160))
	*(*int32)(unsafe.Add(a, uint32(S)+160)) = bc + 1
	A = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(A)+84))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+1304)))
	if gL != 0 {
		be = bc
		goto D
	}
	gM = *(*int32)(unsafe.Add(a, uint32(A)+1100))
	if gM == 4 {
		be = bc
		goto D
	}
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(bd)+1304)) = uint8(c2)
	c3 = 12
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A + c3
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c1
	gN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = s + 4
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(A)+88))
	m.StepsLeft = b - 1
	Fn5501(m, gO, A, s+c3)
	a = m.M
	b = m.StepsLeft
	gP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gQ
	gR = 0
	*(*uint8)(unsafe.Add(a, uint32(bd)+1304)) = uint8(gR)
	gS = *(*int32)(unsafe.Add(a, uint32(S)+160))
	be = gS - c2
D:
	*(*int32)(unsafe.Add(a, uint32(S)+160)) = be
C:
	m.G0 = s + 16
	goto as
at:
	iH = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, _consts[22]))))
	if 1610612737 <= uint64(iH) {
		goto by
	}
	iI = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, _consts[22]))))
	if uint64(iI) < 536870913 {
		goto k
	}
	g7 = 0
	iJ = int64(*(*uint32)(unsafe.Add(a, uint32(Q)+48)))
	g8 = 25954192
	iK = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, _consts[23])), base.Ui64(iJ)))
	iL = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, _consts[23]))))
	if uint64(iL) < 536870913 {
		goto E
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	g9 = *(*int32)(unsafe.Add(a, uint32(al)+832))
	bj = *(*int32)(unsafe.Add(a, uint32(g9)+68))
	ha = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(ha+172)))
	if bj != dh {
		goto k
	}
	hb = *(*int32)(unsafe.Add(a, uint32(dh)+112))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+968))
	if hc&-2 == 2 {
		goto k
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bj)+112))
	di = 1
	*(*uint8)(unsafe.Add(a, uint32(hd)+3668)) = uint8(di)
	am = *(*int32)(unsafe.Add(a, uint32(bj)+112))
	he = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(am)+4020)), base.Ui32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(am)+944))
	if dj == 0 {
		goto F
	}
	bk = *(*int32)(unsafe.Add(a, uint32(am)+940))
	dk = dj << 2
	bl = dk - 4
	dl = 28
	if bl&dl != dl {
		goto bz
	}
	dq = bk
bA:
	if uint32(bl) < 28 {
		goto F
	}
	o = dq
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = *(*int32)(unsafe.Add(a, uint32(o)))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(hg)+2316)) = uint8(y)
	hh = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*uint8)(unsafe.Add(a, uint32(hh)+2316)) = uint8(y)
	hi = *(*int32)(unsafe.Add(a, uint32(o+8)))
	*(*uint8)(unsafe.Add(a, uint32(hi)+2316)) = uint8(y)
	hj = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*uint8)(unsafe.Add(a, uint32(hj)+2316)) = uint8(y)
	hk = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*uint8)(unsafe.Add(a, uint32(hk)+2316)) = uint8(y)
	hl = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*uint8)(unsafe.Add(a, uint32(hl)+2316)) = uint8(y)
	hm = *(*int32)(unsafe.Add(a, uint32(o+24)))
	*(*uint8)(unsafe.Add(a, uint32(hm)+2316)) = uint8(y)
	hn = *(*int32)(unsafe.Add(a, uint32(o+28)))
	*(*uint8)(unsafe.Add(a, uint32(hn)+2316)) = uint8(y)
	dr = o + 32
	if dr != bk+dk {
		o = dr
		goto bB
	}
F:
	ho = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(am)+4020)), base.Ui32(int32(1))))
	hp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)+4028))))
	if hp != 99 {
		goto k
	}
	hq = 23
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(al)+4028)), uint32(hq))
	hr = *(*int32)(unsafe.Add(a, uint32(al)+832))
	bn = *(*int32)(unsafe.Add(a, uint32(hr)+68))
	hs = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bn)+1260)), base.Ui32(int32(2))))
	ht = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bn)+1276)), uint32(ht))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+112))
	ds = bo + 24168
	m.StepsLeft = b - 1
	dt = Fn1044(m, ds)
	a = m.M
	b = m.StepsLeft
	if dt == 0 {
		goto bC
	}
	hA = m.G1
	*(*int32)(unsafe.Add(a, uint32(hA+40))) = dt
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
E:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+400)))
	if hC != 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = d
	dC = c + 160
	hP = m.G0
	W = hP - 16
	m.G0 = W
	hQ = *(*int32)(unsafe.Add(a, _consts[16]))
	if hQ == 0 {
		goto h
	}
	hR = *(*int32)(unsafe.Add(a, _consts[17]))
	if hR == 0 {
		goto h
	}
	hS = *(*int32)(unsafe.Add(a, _consts[18]))
	if hS == 0 {
		goto h
	}
	hT = *(*int32)(unsafe.Add(a, _consts[19]))
	if hT == 0 {
		goto h
	}
	hU = *(*int32)(unsafe.Add(a, _consts[20]))
	hV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hU)))))
	if hV < 3 {
		goto h
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if hW == 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = dC
	m.StepsLeft = b - 1
	bw = Fn5133(m, 8531516, dC)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bw
	hX = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn2034(m, 25936656, hX, 3, 8452465, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = W + 16
bE:
	hY = *(*int32)(unsafe.Add(a, uint32(c)+300))
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+304))
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+308))
	dD = hZ
	dE = hY
	dF = h0
	goto au
k:
	iM = 0
	atomic.StoreUint64((*uint64)(unsafe.Add(a, _consts[23])), uint64(iM))
	goto E
by:
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c6 = 1
	*(*uint8)(unsafe.Add(a, uint32(gT)+3668)) = uint8(c6)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gU = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ak)+4020)), base.Ui32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)+944))
	if c7 == 0 {
		goto G
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ak)+940))
	c8 = c7 << 2
	bg = c8 - 4
	c9 = 28
	if bg&c9 != c9 {
		goto bF
	}
	de = bf
bG:
	if uint32(bg) < 28 {
		goto G
	}
	n = de
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = *(*int32)(unsafe.Add(a, uint32(n)))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(gW)+2316)) = uint8(x)
	gX = *(*int32)(unsafe.Add(a, uint32(n+4)))
	*(*uint8)(unsafe.Add(a, uint32(gX)+2316)) = uint8(x)
	gY = *(*int32)(unsafe.Add(a, uint32(n+8)))
	*(*uint8)(unsafe.Add(a, uint32(gY)+2316)) = uint8(x)
	gZ = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*uint8)(unsafe.Add(a, uint32(gZ)+2316)) = uint8(x)
	g0 = *(*int32)(unsafe.Add(a, uint32(n+16)))
	*(*uint8)(unsafe.Add(a, uint32(g0)+2316)) = uint8(x)
	g1 = *(*int32)(unsafe.Add(a, uint32(n+20)))
	*(*uint8)(unsafe.Add(a, uint32(g1)+2316)) = uint8(x)
	g2 = *(*int32)(unsafe.Add(a, uint32(n+24)))
	*(*uint8)(unsafe.Add(a, uint32(g2)+2316)) = uint8(x)
	g3 = *(*int32)(unsafe.Add(a, uint32(n+28)))
	*(*uint8)(unsafe.Add(a, uint32(g3)+2316)) = uint8(x)
	df = n + 32
	if df != bf+c8 {
		n = df
		goto bH
	}
G:
	g4 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ak)+4020)), base.Ui32(int32(1))))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	g5 = *(*int32)(unsafe.Add(a, uint32(bi)+4092))
	if g5 == 0 {
		goto bI
	}
bJ:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = dg
	g6 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+448)) = uint8(g6)
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = dg
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = 9223372036854775807
	m.StepsLeft = b - 1
	Fn3488(m, bi+832, 1, c+416, 23)
	a = m.M
	b = m.StepsLeft
	goto k
bF:
	da = 0 - (int32(uint32(bg)>>2)+1)&7
	bh = bf
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bh)))
	db = 1
	*(*uint8)(unsafe.Add(a, uint32(gV)+2316)) = uint8(db)
	dc = bh + 4
	dd = da + db
	if dd != 0 {
		da = dd
		bh = dc
		goto bK
	}
	de = dc
	goto bG
bI:
	*(*int64)(unsafe.Add(a, uint32(bi)+4076)) = 4294967296
	goto bJ
bz:
	dm = 0 - (int32(uint32(bl)>>2)+1)&7
	bm = bk
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bm)))
	dn = 1
	*(*uint8)(unsafe.Add(a, uint32(hf)+2316)) = uint8(dn)
	do = bm + 4
	dp = dm + dn
	if dp != 0 {
		dm = dp
		bm = do
		goto bL
	}
	dq = do
	goto bA
bM:
	hB = m.G1
	*(*int32)(unsafe.Add(a, uint32(hB+40))) = dy
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	F = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[25])))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[26]))))
	if F != 0 {
		goto bN
	}
	du = 0
bO:
	bp = du << 2
	bq = F + bp
	an = bq + bp
	if F == 0 {
		goto bP
	}
	hv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1 < uint32(hv) {
		ao = F
		T = bq
		goto s
	}
	G = F + 4
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = G + bp
	if uint32(an) <= uint32(br) {
		ao = G
		T = br
		goto s
	}
	hw = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(hw) < 2 {
		G = G + 4
		goto bQ
	}
	ao = G
	T = br
s:
	if T != an {
		goto bR
	}
bS:
	m.StepsLeft = b - 1
	dy = Fn1046(m, ds)
	a = m.M
	b = m.StepsLeft
	if dy != 0 {
		goto bM
	}
	goto k
bN:
	du = int32(1) << (uint(32-hu) % 32)
	goto bO
bP:
	ao = 0
	T = bq
	goto s
bR:
	dv = ao
	bs = T
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bs)))
	hy = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(hx)+28)), uint32(hy))
	dw = 4
	U = bs + dw
	ap = dv + dw
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(an) <= uint32(U) {
		goto bV
	}
	dx = 4
	hz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(hz) < 2 {
		U = U + dx
		ap = ap + dx
		goto bU
	}
bV:
	if U != an {
		dv = ap
		bs = U
		goto bT
	}
	goto bS
bD:
	iN = *(*int64)(unsafe.Add(a, uint32(c)+384))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+308))
	hD = *(*int32)(unsafe.Add(a, uint32(bt)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	bu = *(*int32)(unsafe.Add(a, uint32(hE)))
	if base.B2i32(bu == 25454080)|base.B2i32(bu == 25454032)|base.B2i32(bu == 25454056) != 0 {
		goto bW
	}
	dz = 56
bX:
	dA = 16
	hF = *(*int32)(unsafe.Add(a, uint32(bt+dA)))
	iP = *(*int64)(unsafe.Add(a, uint32(dz+hF)))
	*(*int64)(unsafe.Add(a, uint32(c+200))) = iP
	*(*int32)(unsafe.Add(a, uint32(c+192))) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = iN
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = d
	dB = c + 176
	hG = m.G0
	V = hG - dA
	m.G0 = V
	hH = *(*int32)(unsafe.Add(a, _consts[16]))
	if hH == 0 {
		goto i
	}
	hI = *(*int32)(unsafe.Add(a, _consts[17]))
	if hI == 0 {
		goto i
	}
	hJ = *(*int32)(unsafe.Add(a, _consts[18]))
	if hJ == 0 {
		goto i
	}
	hK = *(*int32)(unsafe.Add(a, _consts[19]))
	if hK == 0 {
		goto i
	}
	hL = *(*int32)(unsafe.Add(a, _consts[20]))
	hM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hL)))))
	if hM < 3 {
		goto i
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if hN == 3 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = dB
	m.StepsLeft = b - 1
	bv = Fn5133(m, 8447735, dB)
	a = m.M
	b = m.StepsLeft
	if bv == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bv
	hO = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn2034(m, 25936656, hO, 3, 8452465, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = V + 16
	goto bE
bW:
	iO = *(*int64)(unsafe.Add(a, uint32(bt+40)))
	if iO&7 != 4 {
		goto I
	}
	dz = -48
	goto bX
}
func Fn5459(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var n, o, p, J, K, b, q, L, N, r, s, O, f, t, u, d int32
	var v, w, e, g, x, y, h, z, A, B, i, C, j, k, l, P int32
	var D, E, F, G, Q, H, I, R, S int32
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	o = 32 - n
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = b & 7
	if q != 0 {
		if q == 4 {
			L = *(*int32)(unsafe.Add(a, uint32(b^4)+8))
			f = L
		} else {
			f = b * -1640531527
		}
	} else {
		N = *(*int32)(unsafe.Add(a, uint32(b)))
		r = 192
		if N&r == r {
			s = 28
		} else {
			s = 20
		}
		O = *(*int32)(unsafe.Add(a, uint32(b+s)))
		f = O
	}
	t = 5
	u = (J ^ base.I32_rotl((K^base.I32_rotl(f, t))*-1640531527, t)) * -480352335
	if uint32(u) <= 1 {
		d = -2
	} else {
		d = u & -2
	}
	v = int32(uint32(d) >> (uint(n) % 32))
	w = 2
	e = p + v<<(uint(w)%32)
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(g) < uint32(w) {
		if p != 0 {
			x = int32(1) << (uint(o) % 32)
		} else {
			x = 0
		}
		E = e
		F = g
		G = e + x<<2
	} else {
		y = -1
		h = 1
		z = e
		A = v
		B = g
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			i = 1
			*(*int32)(unsafe.Add(a, uint32(z))) = B | i
			C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			j = (h + A) & int32(int64(y<<(uint(o)%32))^int64(y))
			k = C + j<<2
			l = *(*int32)(unsafe.Add(a, uint32(k)))
			if uint32(i) < uint32(l) {
				h = h + i
				z = k
				A = j
				B = l
				continue
			}
			break
			break
		}
		P = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		D = 2
		E = k
		F = l
		G = C + int32(1)<<(uint(32-P)%32)<<(uint(D)%32) + j<<(uint(D)%32)
	}
	if F == 1 {
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		H = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Q - H
		I = d | H
	} else {
		I = d
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = I
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(G))) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S + 1
	m.StepsLeft = c
	return
}
func Fn10227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var mG, c, y, mH, dj, dk, bk, mI, d, dl, fM, fN, fO, fP, bS, fQ int32
	var bT, fR, aJ, aK, bl, fS, dm, mJ, fT, bm, mK, bn, dn, mL, mM, mN int32
	var bU, mO, fU, do, bV, fV, fW, bW, mP, fX, fY, fZ, f0, f1, bo, dp int32
	var f2, dq, f3, aL, bX, bY, bZ, b0, mQ, aM, aN, aO, f4, mR, f5, G int32
	var s, f6, f7, f8, aP, mS, dr, mT, ds, f9, dt, f, ga, H, W, aQ int32
	var b1, du, X, gb, dv, b2, gc, gd, ge, gf, gg, dw, mU, mV, mW, gh int32
	var gi, gj, dx, gk, dy, gl, mX, bp, l, gm, gn, gp, gq, dz, gr, gs int32
	var gt, gu, dA, gv, gw, gx, gy, gz, dB, aR, gA, b3, mY, mZ, gB, dC int32
	var gC, bq, Y, b4, gD, m0, gE, gF, Z, dD, gG, b5, gH, gI, aA, dE int32
	var dF, dG, b6, gJ, m1, gK, m2, m3, m4, b7, gL, gM, gN, gO, gP, aa int32
	var m5, m6, gQ, m7, dH, gR, gS, I, dI, dJ, m8, b8, m9, na, gT, b9 int32
	var nb, nc, nd, z, aS, aT, gU, ne, nf, gV, gW, aU, ng, dK, nh, dL int32
	var gX, dM, g, gY, J, ab, aV, ca, dN, ac, gZ, dO, cb, g0, g1, g2 int32
	var g3, g4, dP, ni, nj, nk, g5, g6, g7, dQ, g8, dR, g9, nl, br, n int32
	var ha, hb, hc, hd, dS, he, hf, hg, hh, dT, hi, hj, hk, hl, hm, dU int32
	var aW, hn, cc, nm, nn, ho, dV, hp, bs, ad, cd, hq, no, hr, hs, ae int32
	var dW, ht, ce, hu, hv, aB, dX, dY, dZ, cf, hw, np, hx, nq, nr, ns int32
	var cg, hy, hz, hA, hB, hC, af, nt, nu, hD, nv, d0, hE, hF, K, d1 int32
	var d2, nw, ch, nx, ny, hG, ci, nz, nA, nB, A, aX, aY, hH, bt, bu int32
	var nC, hI, hJ, nD, hK, hL, hM, nE, nF, nG, cj, nH, hN, d3, ck, hO int32
	var hP, cl, nI, hQ, hR, hS, hT, hU, bv, d4, hV, d5, hW, aZ, L, a0 int32
	var bw, cm, nJ, d6, nK, hX, nL, hY, d7, nM, hZ, nN, bx, by, h0, bz int32
	var nO, h1, nP, h2, nQ, h3, aC, B, ag, nR, h4, h5, bA, nS, nT, nU int32
	var nV, h6, nW, h7, nX, h8, nY, nZ, h9, n0, ia, n1, ib, cn, n2, ic int32
	var bB, t, co, n3, n4, e, cp, N, n5, a1, cq, d8, ah, id, d9, cr int32
	var ie, ig, ih, ii, ea, n6, n7, n8, ij, ik, il, eb, im, ec, in, n9 int32
	var cs, o, io, ip, iq, ir, ed, is, it, iu, iv, ee, iw, ix, iy, iz int32
	var iA, ef, a2, iB, ct, oa, ob, iC, eg, iD, bC, ai, cu, iE, oc, iF int32
	var iG, aj, eh, iH, cv, iI, iJ, aD, ei, ej, ek, cw, iK, od, iL, oe int32
	var of, og, cx, iM, iN, iO, iP, iQ, ak, oh, oi, iR, oj, el, iS, iT int32
	var O, em, en, ok, cy, ol, om, iU, cz, on, oo, op, C, bD, a3, iV int32
	var cA, iW, iX, bE, iY, iZ, i0, eo, ep, i1, cB, j, i2, i3, i4, P int32
	var oq, a4, cC, eq, al, i5, er, cD, i6, i7, i8, i9, es, or, os, ot int32
	var ja, jb, jc, et, jd, eu, je, ou, cE, p, jf, jg, jh, ji, ev, jj int32
	var jk, jl, jm, ew, jn, jo, jp, jq, jr, ex, a5, js, cF, ov, ow, jt int32
	var ey, ju, bF, am, cG, jv, ox, jw, jx, an, ez, jy, cH, jz, jA, aE int32
	var eA, eB, eC, cI, jB, oy, jC, oz, oA, oB, cJ, jD, jE, jF, jG, jH int32
	var ao, oC, oD, jI, oE, eD, jJ, jK, Q, eE, eF, oF, cK, oG, oH, jL int32
	var cL, oI, oJ, oK, D, bG, a6, jM, jN, oL, jO, jP, cM, bH, a7, jQ int32
	var jR, oM, oN, oO, oP, jS, jT, k, oQ, jU, jV, eG, jW, eH, jX, bI int32
	var cN, jY, oR, eI, aF, jZ, j0, a8, oS, eJ, oT, eK, oU, cO, j1, j2 int32
	var eL, h, j3, eM, j4, j5, j6, R, ap, a9, cP, eN, aq, j7, eO, cQ int32
	var j8, j9, ka, kb, kc, eP, oV, oW, oX, kd, ke, kf, eQ, kg, eR, kh int32
	var oY, bJ, q, ki, kj, kk, kl, eS, km, kn, ko, kp, eT, kq, kr, ks int32
	var kt, ku, eU, ba, kv, cR, oZ, o0, kw, eV, kx, bK, ar, cS, ky, o1 int32
	var kz, kA, as, eW, kB, cT, kC, kD, aG, eX, eY, eZ, cU, kE, o2, kF int32
	var o3, o4, o5, cV, kG, kH, kI, kJ, kK, at, o6, o7, kL, o8, e0, kM int32
	var kN, S, e1, e2, o9, cW, pa, pb, kO, cX, pc, pd, pe, E, bb, bc int32
	var kP, pf, kQ, kR, e3, kS, e4, kT, bL, kU, pg, e5, aH, kV, kW, bd int32
	var ph, e6, pi, e7, pj, cY, kX, kY, e8, i, kZ, e9, k0, k1, k2, T int32
	var au, be, cZ, fa, av, k3, fb, c0, k4, k5, k6, k7, k8, fc, pk, pl int32
	var pm, k9, la, lb, fd, lc, fe, ld, pn, bM, r, le, lf, lg, lh, ff int32
	var li, lj, lk, ll, fg, lm, ln, lo, lp, lq, fh, bf, lr, c1, po, pp int32
	var ls, fi, lt, bN, aw, c2, lu, pq, lv, lw, ax, fj, lx, c3, ly, lz int32
	var aI, fk, fl, fm, c4, lA, pr, lB, ps, pt, pu, c5, lC, lD, lE, lF int32
	var lG, ay, pv, pw, lH, px, fn, lI, lJ, U, fo, fp, py, c6, pz, pA int32
	var lK, c7, pB, pC, pD, F, bg, bh, lL, pE, lM, fq, lN, pF, lO, lP int32
	var lQ, lR, lS, pG, lT, fr, c8, lU, lV, c9, lW, lX, fs, bO, lY, pH int32
	var lZ, l5, l6, l7, l8, u, ft, bi, l9, fu, pI, V, pJ, bP, da, fv int32
	var ma, mb, fw, db, fx, mc, dc, pK, fy, pL, md, fz, me, dd, fA, mf int32
	var pM, pN, mg, mh, mi, mj, fB, mk, ml, bj, de, bQ, pO, az, pP, mm int32
	var df, mn, mo, fC, dg, fD, mp, dh, pQ, fE, pR, mq, fF, mr, di, fG int32
	var ms, pS, pT, mt, mu, mv, mw, fH, mx, my, mz, pU, fI, pV, mA, v int32
	var w, pW, pX, fJ, pY, mB, pZ, fK, p0, mC, bR, p1, p2, mD, p3, mE int32
	var p4, mF, x int32
	var fL int64
	_, _, _, _, _, _ = nE, nT, n5, oq, oU, pj
	mG = m.G0
	c = mG - 256
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if y != 0 {
		goto ba
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	oM = *(*int32)(unsafe.Add(a, uint32(jR)))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+100))
	m.StepsLeft = b - 1
	oO = m.T0[oN].(func(*base.Module, int32) int32)(m, jR)
	a = m.M
	b = m.StepsLeft
	oP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	jS = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if jS < 0 {
		goto bb
	}
	jT = jS >> 5
bc:
	*(*int32)(unsafe.Add(a, uint32(l4))) = jT
	k = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if oO == 0 {
		goto bd
	}
	if l3 < 0 {
		goto be
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kR = k >> 5
	if k < 0 {
		goto bf
	}
	e3 = kR
bg:
	if l3 < e3 {
		goto bh
	}
	kS = e3
bi:
	e4 = kQ
	kT = kR
	bL = kS
bj:
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if kU&1 != 0 {
		goto z
	}
	pg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e5 = base.I32_extend16_s(kU)
	if e5 < 0 {
		goto bk
	}
	aH = e5 >> 5
bl:
	if aH < 0 {
		goto z
	}
	kV = aH >> 31 & aH
	kW = aH - kV
	if uint32(aH) < uint32(kW) {
		goto bm
	}
	bd = kW
bn:
	if base.B2i32(bd == 0)|k&1 != 0 {
		goto z
	}
	ph = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if e5&2 != 0 {
		goto bo
	}
	e6 = ph
bp:
	if e6 == 0 {
		goto z
	}
	pi = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k&2 != 0 {
		goto bq
	}
	e7 = pi
br:
	pj = base.B2i32(k < 0)
	if k < 0 {
		goto bs
	}
	cY = k >> 5
bt:
	if bL < cY {
		goto bu
	}
	kX = cY
bv:
	kY = 0
	if kY <= bL {
		goto bw
	}
	e8 = kY
bx:
	i = e7 + e8<<1
	if k < 0 {
		goto by
	}
	kZ = kT
bz:
	e9 = kZ - bL
	k0 = cY - e8
	if e9 < k0 {
		goto bA
	}
	k1 = k0
bB:
	k2 = 0
	if k2 <= e9 {
		goto bC
	}
	T = k2
bD:
	au = e6 + kV<<1
	if base.B2i32(au == 0)|base.B2i32(bd < -1) != 0 {
		bg = i
		goto u
	}
	if base.B2i32(i == 0)|base.B2i32(T < -1) != 0 {
		goto a
	}
	if T&bd < 0 {
		goto bE
	}
	if bd < 0 {
		goto bF
	}
	bM = bd
bG:
	if bM == 0 {
		bg = i
		goto u
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if base.B2i32(r&-2048 == 55296)|base.B2i32(bM != 1) == 0 {
		goto bH
	}
	ax = bM << 1
	if T < 0 {
		goto bI
	}
	if T < bM {
		goto a
	}
	lI = T << 1
	if lI == ax-2 {
		goto a
	}
	lJ = i + lI
	U = i
	fo = i + ax
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = U + 2
	py = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if py != r {
		goto S
	}
	if ax != 2 {
		goto bK
	}
	c7 = fp
bL:
	if base.B2i32(r&64512 != 56320)|base.B2i32(i == U) == 0 {
		goto bM
	}
bN:
	if c7 == lJ {
		F = U
		goto i
	}
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(c7-2))))
	if pC&-1024 != 55296 {
		F = U
		goto i
	}
	pD = int32(*(*uint16)(unsafe.Add(a, uint32(c7))))
	if pD&64512 != 56320 {
		F = U
		goto i
	}
S:
	if fp != lJ-ax+2 {
		U = fp
		fo = fo + 2
		goto bJ
	}
a:
	F = 0
i:
	bh = F
J:
	if bh == 0 {
		goto z
	}
	lL = (bh - e7) >> 1
	if 0 <= lL {
		x = lL
		goto g
	}
z:
	m.StepsLeft = b - 1
	pE = Fn10228(m, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	x = pE
g:
	m.G0 = c + 256
	m.StepsLeft = b
	return x
an:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25872580
	m.StepsLeft = b - 1
	Fn9332(m, c+160)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = 25837860
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	if p1&4 == 0 {
		x = bR
		goto g
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	mD = p2 - 4
	p3 = *(*int32)(unsafe.Add(a, uint32(mD)))
	mE = p3 - 1
	*(*int32)(unsafe.Add(a, uint32(mD))) = mE
	if mE != 0 {
		x = bR
		goto g
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	mF = p4 - 4
	if mF == 25542640 {
		x = bR
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, mF)
	a = m.M
	b = m.StepsLeft
	x = bR
	goto g
ao:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	bR = -1
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = lQ
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = lS
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = lR
	pG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	lT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	fr = base.I32_extend16_s(lT)
	if fr < 0 {
		goto bO
	}
	c8 = fr >> 5
bP:
	if cM < c8 {
		goto bQ
	}
	lU = c8
bR:
	lV = 0
	if lV <= cM {
		goto bS
	}
	c9 = lV
bT:
	if lT&17 == 0 {
		goto bU
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	lY = l0 + c9<<1 + 22
bW:
	pH = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(pH)
	lZ = 0
	l6 = lZ
	l7 = lY
	l8 = lZ
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l7
	u = 1
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(c)+84)))
	bi = base.I32_extend16_s(ft)
	if ft&u != 0 {
		goto bY
	}
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if fu&1 != 0 {
		v = fu
		w = u
		goto h
	}
	pI = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bi < 0 {
		goto bZ
	}
	V = bi >> 5
b0:
	pJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bP = base.I32_extend16_s(fu)
	if bP < 0 {
		goto b1
	}
	da = bP >> 5
b2:
	fv = cn - V
	if fv < da {
		goto b3
	}
	ma = da
b4:
	mb = 0
	if mb <= fv {
		goto b5
	}
	fw = mb
b6:
	db = da - fw
	if V < db {
		goto b7
	}
	fx = db
b8:
	mc = 0
	if mc <= V {
		goto b9
	}
	dc = mc
ca:
	pK = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if bi&2 != 0 {
		goto cb
	}
	fy = pK
cc:
	if fy == 0 {
		goto cd
	}
	if dc <= 0 {
		fB = db
		goto aq
	}
	pL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bP&2 != 0 {
		goto ce
	}
	md = pL
cf:
	fz = fw<<1 + md
	me = fy + V>>31&V<<1
	if fz == me {
		fB = fz
		goto aq
	}
	dd = fz
	fA = me
	mf = fx + 1
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(dd))))
	pN = int32(*(*uint16)(unsafe.Add(a, uint32(fA))))
	if pM != pN {
		v = dd
		w = u
		goto h
	}
	mg = 2
	mh = dd + mg
	mi = 1
	mj = mf - mi
	if mi < mj {
		dd = mh
		fA = fA + mg
		mf = mj
		goto cg
	}
	fB = mh
aq:
	mk = 0
	if mk < V {
		goto ch
	}
	ml = mk
ci:
	if dc != ml {
		v = fB
		w = u
		goto h
	}
	bj = bP
ar:
	de = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	bQ = base.I32_extend16_s(de)
	if de&1 != 0 {
		goto cj
	}
	if bj&1 != 0 {
		v = de
		w = u
		goto h
	}
	pO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bQ < 0 {
		goto ck
	}
	az = bQ >> 5
cl:
	pP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	mm = base.I32_extend16_s(bj)
	if mm < 0 {
		goto cm
	}
	df = mm >> 5
cn:
	if bH < df {
		goto co
	}
	mn = df
cp:
	mo = 0
	if mo <= bH {
		goto cq
	}
	fC = mo
cr:
	dg = df - fC
	if az < dg {
		goto cs
	}
	fD = dg
ct:
	mp = 0
	if mp <= az {
		goto cu
	}
	dh = mp
cv:
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bQ&2 != 0 {
		goto cw
	}
	fE = pQ
cx:
	if fE == 0 {
		goto cy
	}
	if dh <= 0 {
		fH = dg
		goto as
	}
	pR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bj&2 != 0 {
		goto cz
	}
	mq = pR
cA:
	fF = fC<<1 + mq
	mr = fE + az>>31&az<<1
	if fF == mr {
		fH = fF
		goto as
	}
	di = fF
	fG = mr
	ms = fD + 1
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pS = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	pT = int32(*(*uint16)(unsafe.Add(a, uint32(fG))))
	if pS != pT {
		v = di
		w = u
		goto h
	}
	mt = 2
	mu = di + mt
	mv = 1
	mw = ms - mv
	if mv < mw {
		di = mu
		fG = fG + mt
		ms = mw
		goto cB
	}
	fH = mu
as:
	mx = 0
	if mx < az {
		goto cC
	}
	my = mx
cD:
	if dh != my {
		v = fH
		w = u
		goto h
	}
at:
	mz = 0
	pU = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bi < mz {
		goto cE
	}
	fI = bi >> 5
cF:
	pV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bQ < 0 {
		goto cG
	}
	mA = bQ >> 5
cH:
	*(*int32)(unsafe.Add(a, uint32(l4))) = fI + (bH - cn) + mA
	v = cn - fI
	w = mz
h:
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if pW&4 == 0 {
		goto au
	}
	pX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fJ = pX - 4
	pY = *(*int32)(unsafe.Add(a, uint32(fJ)))
	mB = pY - 1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = mB
	if mB != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn1062(m, fJ)
	a = m.M
	b = m.StepsLeft
au:
	if bi&4 == 0 {
		goto av
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	fK = pZ - 4
	p0 = *(*int32)(unsafe.Add(a, uint32(fK)))
	mC = p0 - 1
	*(*int32)(unsafe.Add(a, uint32(fK))) = mC
	if mC != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn1062(m, fK)
	a = m.M
	b = m.StepsLeft
av:
	if w == 0 {
		bR = v
		goto an
	}
	goto ao
aw:
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(lP)
	lQ = a7
	lR = fq
	lS = fq
	goto ap
cI:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = a7
	lP = 65512
	goto aw
ax:
	pF = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(pF)
	lO = 0
	lQ = lO
	lR = lN
	lS = lO
	goto ap
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25837860
	fq = lM + co<<1
	if a7 < 0 {
		lN = fq
		goto ax
	}
	if 1023 < uint32(a7) {
		goto cI
	}
	lP = a7<<5 | 8
	goto aw
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25872580
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 2
	fL = 0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = fL
	mH = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+192)) = uint16(mH)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = fL
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = fL
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = dj
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = dj
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25872676
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = l3
	dk = c + 160
	bk = c + 144
	mI = m.G0
	d = mI - 272
	m.G0 = d
	dl = *(*int32)(unsafe.Add(a, uint32(y)+192))
	if dl == dj {
		goto cJ
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	fN = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+212)) = uint16(fN)
	fO = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = fO
	*(*uint16)(unsafe.Add(a, uint32(d)+148)) = uint16(fN)
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = fO
	if dl <= 0 {
		goto az
	}
	fP = 0
	if fP < fM {
		goto cK
	}
	bS = fP
cL:
	fQ = l1 + 6
	bT = y + 126
	fR = d + 86
	aJ = 2
	aK = -1
	bl = 0
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = bl + 1
	dm = *(*int32)(unsafe.Add(a, uint32(y)+188))
	mJ = *(*int32)(unsafe.Add(a, uint32(dm+bl<<4)))
	if mJ != 11 {
		goto cN
	}
	fT = bl + 2
	bm = dm + fS<<4
	mK = *(*int32)(unsafe.Add(a, uint32(bm)))
	if mK != 0 {
		goto cO
	}
	bn = bl + 3
	dn = dm + fT<<4
	mL = *(*int32)(unsafe.Add(a, uint32(dn)))
	if mL != 1 {
		aC = aJ
		B = aK
		ag = bn
		goto v
	}
	mM = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	mN = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+8)))
	bU = mM + mN
	mO = *(*int32)(unsafe.Add(a, uint32(y)+128))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(y)+124)))
	do = base.I32_extend16_s(fU)
	if do < 0 {
		goto cP
	}
	bV = do >> 5
cQ:
	if bU < bV {
		goto cR
	}
	fV = bV
cS:
	fW = 0
	if fW <= bU {
		goto cT
	}
	bW = fW
cU:
	if fU&17 == 0 {
		goto cV
	}
cW:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 25837860
	fY = 1
	fZ = 0
	bX = bT + bW<<(uint(fY)%32)
	bY = fY
	bZ = fZ
	b0 = fZ
T:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = b0
	*(*uint16)(unsafe.Add(a, uint32(d)+84)) = uint16(bY)
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bZ
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bX
	mQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aM < 0 {
		goto cX
	}
	aN = aM >> 5
cY:
	if bS < aN {
		goto cZ
	}
	aO = aN
c0:
	f4 = aN - aO
	mR = *(*int32)(unsafe.Add(a, uint32(d)+88))
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	G = base.I32_extend16_s(f5)
	if G < 0 {
		goto c1
	}
	s = G >> 5
c2:
	f6 = f5 & 1
	if l0 != 0 {
		goto c3
	}
	if f6|base.B2i32(s < 0) != 0 {
		bx = G
		goto A
	}
	gV = s >> 31 & s
	gW = s - gV
	if uint32(s) < uint32(gW) {
		goto c4
	}
	aU = gW
c5:
	if base.B2i32(aU == 0)|aM&1 != 0 {
		bx = G
		goto A
	}
	ng = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if G&2 != 0 {
		goto c6
	}
	dK = ng
c7:
	if dK == 0 {
		bx = G
		goto A
	}
	nh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aM&2 != 0 {
		goto c8
	}
	dL = nh
c9:
	gX = 0
	if gX < aO {
		goto da
	}
	dM = gX
db:
	g = dL + dM<<1
	gY = 0
	if gY <= f4 {
		goto dc
	}
	J = gY
dd:
	ab = dK + gV<<1
	if base.B2i32(ab == 0)|base.B2i32(aU < -1) != 0 {
		aX = g
		goto w
	}
	if base.B2i32(g == 0)|base.B2i32(J < -1) != 0 {
		goto b
	}
	if J&aU < 0 {
		goto de
	}
	if aU < 0 {
		goto df
	}
	br = aU
dg:
	if br == 0 {
		aX = g
		goto w
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if base.B2i32(n&-2048 == 55296)|base.B2i32(br != 1) == 0 {
		goto dh
	}
	ae = br << 1
	if J < 0 {
		goto di
	}
	if J < br {
		goto b
	}
	hE = J << 1
	if hE == ae-2 {
		goto b
	}
	hF = g + hE
	K = g
	d1 = g + ae
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = K + 2
	nw = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if nw != n {
		goto U
	}
	if ae != 2 {
		goto dk
	}
	ci = d2
dl:
	if base.B2i32(n&64512 != 56320)|base.B2i32(g == K) == 0 {
		goto dm
	}
dn:
	if ci == hF {
		A = K
		goto j
	}
	nA = int32(*(*uint16)(unsafe.Add(a, uint32(ci-2))))
	if nA&-1024 != 55296 {
		A = K
		goto j
	}
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	if nB&64512 != 56320 {
		A = K
		goto j
	}
U:
	if d2 != hF-ae+2 {
		K = d2
		d1 = d1 + 2
		goto dj
	}
b:
	A = 0
j:
	aY = A
K:
	if aY != 0 {
		goto do
	}
	hH = -1
dp:
	bt = G
	bu = hH
aA:
	if base.B2i32(bu < 0)|base.B2i32(bu < aK) != 0 {
		bx = bt
		goto A
	}
	nC = *(*int32)(unsafe.Add(a, uint32(d)+88))
	hI = base.I32_extend16_s(bt)
	if hI < 0 {
		goto dq
	}
	hJ = hI >> 5
dr:
	nD = *(*int32)(unsafe.Add(a, uint32(d)+152))
	hK = int32(*(*int16)(unsafe.Add(a, uint32(d)+148)))
	if hK < 0 {
		goto ds
	}
	hL = hK >> 5
dt:
	if hJ <= hL {
		bx = bt
		goto A
	}
	hM = 0
	m.StepsLeft = b - 1
	nE = Fn8750(m, d+144, d+80, hM)
	a = m.M
	b = m.StepsLeft
	nF = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	nG = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+8)))
	cj = nF + nG
	nH = *(*int32)(unsafe.Add(a, uint32(y)+128))
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(y)+124)))
	d3 = base.I32_extend16_s(hN)
	if d3 < hM {
		goto du
	}
	ck = d3 >> 5
dv:
	if cj < ck {
		goto dw
	}
	hO = ck
dx:
	hP = 0
	if hP <= cj {
		goto dy
	}
	cl = hP
dz:
	if hN&17 == 0 {
		goto dA
	}
dB:
	hR = 1
	hS = 0
	L = hR
	a0 = hS
	bw = hS
	cm = bT + cl<<(uint(hR)%32)
V:
	*(*int32)(unsafe.Add(a, uint32(d)+26)) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+30)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cm
	if aJ&4 == 0 {
		goto aB
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(d)+224))
	d6 = nJ - 4
	nK = *(*int32)(unsafe.Add(a, uint32(d6)))
	hX = nK - 1
	*(*int32)(unsafe.Add(a, uint32(d6))) = hX
	if hX != 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn1062(m, d6)
	a = m.M
	b = m.StepsLeft
aB:
	*(*uint16)(unsafe.Add(a, uint32(d)+212)) = uint16(L)
	if L&2 == 0 {
		goto dC
	}
	hY = base.I32_extend16_s(L) >> 5 << 1
	if hY != 0 {
		goto dD
	}
dE:
	if L&4 == 0 {
		goto L
	}
	d7 = a0 - 4
	nM = *(*int32)(unsafe.Add(a, uint32(d7)))
	hZ = nM - 1
	*(*int32)(unsafe.Add(a, uint32(d7))) = hZ
	if hZ != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, d7)
	a = m.M
	b = m.StepsLeft
L:
	nN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	by = L
	h0 = nN
	bz = bu
dF:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 25837860
	if h0&4 == 0 {
		aC = by
		B = bz
		ag = bn
		goto v
	}
	nO = *(*int32)(unsafe.Add(a, uint32(d)+96))
	h1 = nO - 4
	nP = *(*int32)(unsafe.Add(a, uint32(h1)))
	h2 = nP - 1
	*(*int32)(unsafe.Add(a, uint32(h1))) = h2
	if h2 != 0 {
		aC = by
		B = bz
		ag = bn
		goto v
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(d)+96))
	h3 = nQ - 4
	if h3 == 25542640 {
		aC = by
		B = bz
		ag = bn
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, h3)
	a = m.M
	b = m.StepsLeft
	aC = by
	B = bz
	ag = bn
v:
	if ag < dl {
		aJ = aC
		aK = B
		bl = ag
		goto cM
	}
	if B < 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = B
	nR = *(*int32)(unsafe.Add(a, uint32(d)+152))
	h4 = int32(*(*int16)(unsafe.Add(a, uint32(d)+148)))
	if h4 < 0 {
		goto dG
	}
	h5 = h4 >> 5
dH:
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = h5 + B
	m.StepsLeft = b - 1
	Fn9332(m, dk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dk)+24)) = 3
	m.StepsLeft = b - 1
	bA = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto dI
	}
dJ:
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = bA
dK:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 25837860
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+148)))
	if nU&4 == 0 {
		goto W
	}
	nV = *(*int32)(unsafe.Add(a, uint32(d)+160))
	h6 = nV - 4
	nW = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = nW - 1
	*(*int32)(unsafe.Add(a, uint32(h6))) = h7
	if h7 != 0 {
		goto W
	}
	nX = *(*int32)(unsafe.Add(a, uint32(d)+160))
	h8 = nX - 4
	if h8 == 25542640 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, h8)
	a = m.M
	b = m.StepsLeft
W:
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = 25837860
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+212)))
	if nY&4 == 0 {
		goto M
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(d)+224))
	h9 = nZ - 4
	n0 = *(*int32)(unsafe.Add(a, uint32(h9)))
	ia = n0 - 1
	*(*int32)(unsafe.Add(a, uint32(h9))) = ia
	if ia != 0 {
		goto M
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(d)+224))
	ib = n1 - 4
	if ib == 25542640 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, ib)
	a = m.M
	b = m.StepsLeft
M:
	m.G0 = d + 272
	cn = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if cn < 0 {
		goto ao
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	bB = base.I32_extend16_s(ic)
	if bB < 0 {
		goto dL
	}
	t = bB >> 5
dM:
	co = t >> 31 & t
	if ic&1 != 0 {
		goto dN
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bB&2 != 0 {
		goto dO
	}
	e = n4
dP:
	cp = t - co
	if cp < t {
		goto dQ
	}
	N = t
dR:
	n5 = 25896698
	if base.B2i32(e == 0)|base.B2i32(N < -1) != 0 {
		goto c
	}
	if N&-1 < 0 {
		goto dS
	}
	ec = 0
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = ec + 2
	n9 = int32(*(*uint16)(unsafe.Add(a, uint32(ec)+uint32(_consts[27]))))
	if n9 != 0 {
		ec = in
		goto dT
	}
	cs = (in - 2) >> 1
	if cs == 0 {
		bD = e
		goto B
	}
	o = int32(*(*uint16)(unsafe.Add(a, _consts[27])))
	if base.B2i32(o&-2048 == 55296)|base.B2i32(cs != 1) == 0 {
		goto dU
	}
	aj = cs << 1
	if N < 0 {
		goto dV
	}
	if N < cs {
		goto c
	}
	iS = N << 1
	if iS == aj-2 {
		goto c
	}
	iT = e + iS
	O = e
	em = e + aj
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = O + 2
	ok = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if ok != o {
		goto X
	}
	if aj != 2 {
		goto dX
	}
	cz = en
dY:
	if base.B2i32(o&64512 != 56320)|base.B2i32(e == O) == 0 {
		goto dZ
	}
d0:
	if cz == iT {
		C = O
		goto k
	}
	oo = int32(*(*uint16)(unsafe.Add(a, uint32(cz-2))))
	if oo&-1024 != 55296 {
		C = O
		goto k
	}
	op = int32(*(*uint16)(unsafe.Add(a, uint32(cz))))
	if op&64512 != 56320 {
		C = O
		goto k
	}
X:
	if en != iT-aj+2 {
		O = en
		em = em + 2
		goto dW
	}
c:
	C = 0
k:
	a3 = C
N:
	if a3 != 0 {
		goto d1
	}
	eo = -1
	ep = co
	i1 = 1
	cB = t
d2:
	j = e + ep<<1
	i2 = t - ep
	if cB < i2 {
		goto d3
	}
	i3 = i2
d4:
	i4 = 0
	if i4 <= cB {
		goto d5
	}
	P = i4
d6:
	oq = 25896704
	if base.B2i32(j == 0)|base.B2i32(P < -1) != 0 {
		goto d
	}
	if P&-1 < 0 {
		goto d7
	}
	eu = 0
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = eu + 2
	ou = int32(*(*uint16)(unsafe.Add(a, uint32(eu)+uint32(_consts[28]))))
	if ou != 0 {
		eu = je
		goto d8
	}
	cE = (je - 2) >> 1
	if cE == 0 {
		bG = j
		goto C
	}
	p = int32(*(*uint16)(unsafe.Add(a, _consts[28])))
	if base.B2i32(p&-2048 == 55296)|base.B2i32(cE != 1) == 0 {
		goto d9
	}
	an = cE << 1
	if P < 0 {
		goto ea
	}
	if P < cE {
		goto d
	}
	jJ = P << 1
	if jJ == an-2 {
		goto d
	}
	jK = j + jJ
	Q = j
	eE = j + an
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = Q + 2
	oF = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if oF != p {
		goto Y
	}
	if an != 2 {
		goto ec
	}
	cL = eF
ed:
	if base.B2i32(p&64512 != 56320)|base.B2i32(j == Q) == 0 {
		goto ee
	}
ef:
	if cL == jK {
		D = Q
		goto l
	}
	oJ = int32(*(*uint16)(unsafe.Add(a, uint32(cL-2))))
	if oJ&-1024 != 55296 {
		D = Q
		goto l
	}
	oK = int32(*(*uint16)(unsafe.Add(a, uint32(cL))))
	if oK&64512 != 56320 {
		D = Q
		goto l
	}
Y:
	if eF != jK-an+2 {
		Q = eF
		eE = eE + 2
		goto eb
	}
d:
	D = 0
l:
	a6 = D
O:
	jM = 1
	if a6 != 0 {
		goto eg
	}
	jN = jM
eh:
	oL = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if eo < cp {
		goto ei
	}
	jO = cp
ej:
	if i1 != 0 {
		goto ek
	}
	jP = jO
el:
	cM = jN
	bH = oL
	a7 = jP
em:
	if bB&17 == 0 {
		goto en
	}
eo:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25837860
	lN = l0 + co<<1 + 22
	goto ax
cJ:
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = -1
	goto M
az:
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = -1
	goto dK
cK:
	bS = fM
	goto cL
cN:
	aC = aJ
	B = aK
	ag = fS
	goto v
cO:
	aC = aJ
	B = aK
	ag = fT
	goto v
cP:
	bV = mO
	goto cQ
cR:
	fV = bU
	goto cS
cT:
	bW = fV
	goto cU
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 25837860
	f1 = 1
	bo = f0 + bW<<(uint(f1)%32)
	dp = mP - bU
	f2 = bV - bW
	if dp < f2 {
		goto ep
	}
	dq = f2
eq:
	f3 = 0
	if f3 <= dp {
		goto er
	}
	aL = f3
es:
	if aL < 0 {
		goto et
	}
	if uint32(aL) <= 1023 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aL
	bX = bo
	bY = 65512
	bZ = dq
	b0 = bo
	goto T
cV:
	mP = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	if do&2 != 0 {
		f0 = bT
		goto aC
	}
	fX = *(*int32)(unsafe.Add(a, uint32(y)+136))
	if fX != 0 {
		f0 = fX
		goto aC
	}
	goto cW
ep:
	dq = dp
	goto eq
er:
	aL = dq
	goto es
et:
	bX = bo
	bY = f1
	bZ = 0
	b0 = 0
	goto T
eu:
	bX = bo
	bY = aL<<5 | 8
	bZ = aL
	b0 = bo
	goto T
cX:
	aN = mQ
	goto cY
cZ:
	aO = bS
	goto c0
c1:
	s = mR
	goto c2
A:
	by = aJ
	h0 = bx
	bz = aK
	goto dF
c3:
	if f6|base.B2i32(s < 0) != 0 {
		goto P
	}
	f7 = s >> 31 & s
	f8 = s - f7
	if uint32(s) < uint32(f8) {
		goto ev
	}
	aP = f8
ew:
	if base.B2i32(aP == 0)|aM&1 != 0 {
		goto P
	}
	mS = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if G&2 != 0 {
		goto ex
	}
	dr = mS
ey:
	if dr == 0 {
		goto P
	}
	mT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aM&2 != 0 {
		goto ez
	}
	ds = mT
eA:
	f9 = 0
	if f9 < aO {
		goto eB
	}
	dt = f9
eC:
	f = ds + dt<<1
	ga = 0
	if ga <= f4 {
		goto eD
	}
	H = ga
eE:
	W = dr + f7<<1
	if base.B2i32(W == 0)|base.B2i32(aP < -1) != 0 {
		aS = f
		goto x
	}
	if base.B2i32(f == 0)|base.B2i32(H < -1) != 0 {
		goto e
	}
	if H&aP < 0 {
		goto eF
	}
	if aP < 0 {
		goto eG
	}
	bp = aP
eH:
	if bp == 0 {
		aS = f
		goto x
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if base.B2i32(l&-2048 == 55296)|base.B2i32(bp != 1) == 0 {
		goto eI
	}
	Z = bp << 1
	if H < 0 {
		goto eJ
	}
	if H < bp {
		goto e
	}
	gR = H << 1
	if gR == Z-2 {
		goto e
	}
	gS = f + gR
	I = f
	dI = f + Z
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = I + 2
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if m8 != l {
		goto Z
	}
	if Z != 2 {
		goto eL
	}
	b9 = dJ
eM:
	if base.B2i32(l&64512 != 56320)|base.B2i32(f == I) == 0 {
		goto eN
	}
eO:
	if b9 == gS {
		z = I
		goto m
	}
	nc = int32(*(*uint16)(unsafe.Add(a, uint32(b9-2))))
	if nc&-1024 != 55296 {
		z = I
		goto m
	}
	nd = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	if nd&64512 != 56320 {
		z = I
		goto m
	}
Z:
	if dJ != gS-Z+2 {
		I = dJ
		dI = dI + 2
		goto eK
	}
e:
	z = 0
m:
	aT = z
Q:
	if aT == 0 {
		goto P
	}
	gU = (aT - ds) >> 1
	if 0 <= gU {
		bt = G
		bu = gU
		goto aA
	}
P:
	m.StepsLeft = b - 1
	ne = Fn10228(m, l1, d+80, bS, d+20)
	a = m.M
	b = m.StepsLeft
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	bt = nf
	bu = ne
	goto aA
ev:
	aP = s
	goto ew
ex:
	dr = fR
	goto ey
ez:
	ds = fQ
	goto eA
eB:
	dt = aO
	goto eC
eD:
	H = aN - dt
	goto eE
x:
	aT = aS
	goto Q
eF:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if aQ == 0 {
		aS = f
		goto x
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(W)+2)))
	if du|base.B2i32(aQ&63488 == 55296) == 0 {
		goto eP
	}
	if b1&65535 == 0 {
		goto e
	}
	X = f
	gb = b1
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = X + 2
	if gb&65535 != aQ {
		goto aa
	}
	if du != 0 {
		goto eR
	}
	dw = dv
eS:
	if base.B2i32(aQ&64512 != 56320)|base.B2i32(f == X) == 0 {
		goto eT
	}
eU:
	mV = int32(*(*uint16)(unsafe.Add(a, uint32(dw-2))))
	if mV&64512 != 55296 {
		z = X
		goto m
	}
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(dw))))
	if mW&64512 != 56320 {
		z = X
		goto m
	}
aa:
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(dv))))
	if gh != 0 {
		X = dv
		gb = gh
		goto eQ
	}
	goto e
eV:
	gi = f
	gj = b1
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gj&65535 == 0 {
		goto e
	}
	dx = gi + 2
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(dx))))
	if gk != aQ {
		gi = dx
		gj = gk
		goto eW
	}
	z = dx
	goto m
eP:
	if b1&65535 != aQ {
		goto eV
	}
	aS = f
	goto x
eR:
	b2 = 2
	gc = du
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(X+b2))))
	if gd == 0 {
		goto e
	}
	if gd != gc&65535 {
		goto aa
	}
	ge = 2
	gf = b2 + ge
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(W+b2+ge))))
	if gg != 0 {
		b2 = gf
		gc = gg
		goto eX
	}
	dw = X + gf
	goto eS
eT:
	mU = int32(*(*uint16)(unsafe.Add(a, uint32(X-2))))
	if mU&64512 == 55296 {
		goto aa
	}
	goto eU
eG:
	dy = 0
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = dy + 2
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(W+dy))))
	if mX != 0 {
		dy = gl
		goto eY
	}
	bp = (gl - 2) >> 1
	goto eH
eI:
	if H < 0 {
		goto eZ
	}
	if H == 0 {
		goto e
	}
	b4 = f
	gD = H << 1
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m0 = int32(*(*uint16)(unsafe.Add(a, uint32(b4))))
	if l == m0 {
		aS = b4
		goto x
	}
	gE = 2
	gF = gD - gE
	if gF != 0 {
		b4 = b4 + gE
		gD = gF
		goto e0
	}
	goto e
eZ:
	if l&63488 != 55296 {
		goto e1
	}
	gs = 0
	if f == gs {
		Y = gs
		goto o
	}
	gt = 0
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if gu == gt {
		Y = gt
		goto o
	}
	dA = f + 2
	if gu == l {
		goto e2
	}
	gx = 0
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(dA))))
	if gy == gx {
		Y = gx
		goto o
	}
	gz = gy
	dB = l & 56320
e3:
	aR = f
	gA = gz
	b3 = dA
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gA != l {
		goto aD
	}
	if dB == 55296 {
		goto e5
	}
	if dB != 56320 {
		Y = b3
		goto o
	}
	mY = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if mY&64512 == 55296 {
		goto aD
	}
	Y = b3
o:
	aT = Y
	goto Q
D:
	Y = bq
	goto o
e1:
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if gm == l {
		bq = f
		goto D
	}
	gn = f
	gp = gm
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = 0
	if gp == gq {
		Y = gq
		goto o
	}
	dz = gn + 2
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(dz))))
	if gr != l {
		gn = dz
		gp = gr
		goto e6
	}
	bq = dz
	goto D
e2:
	gv = 55296
	if l&56320 != gv {
		bq = f
		goto D
	}
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(dA))))
	if gw&64512 == 56320 {
		gz = gw
		dB = gv
		goto e3
	}
	bq = f
	goto D
e7:
	Y = 0
	goto o
aE:
	gC = 2
	if dC != 0 {
		aR = aR + gC
		gA = dC
		b3 = b3 + gC
		goto e4
	}
	goto e7
e5:
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(aR+4))))
	if gB&64512 == 56320 {
		dC = gB
		goto aE
	}
	bq = aR + 2
	goto D
aD:
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(aR+4))))
	dC = mZ
	goto aE
eJ:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if dD == 0 {
		goto e
	}
	gG = 2
	b5 = f + gG
	if Z != gG {
		goto e8
	}
	if dD == l {
		goto e9
	}
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	if gM != 0 {
		gO = gM
		goto aF
	}
	goto e
e8:
	gH = f + Z
	gI = dD
	aA = f
	dE = b5
	dF = gH
	dG = gH - 2
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gI&65535 != l {
		goto ab
	}
	b6 = 2
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(aA+b6))))
	if gJ == 0 {
		goto e
	}
	m1 = int32(*(*uint16)(unsafe.Add(a, uint32(W+b6))))
	if gJ != m1 {
		goto ab
	}
	gK = b6 + 2
	if Z != gK {
		b6 = gK
		goto fb
	}
	if base.B2i32(f == aA)|base.B2i32(l&64512 != 56320) == 0 {
		goto fc
	}
fd:
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(dG))))
	if m3&64512 != 55296 {
		z = aA
		goto m
	}
	m4 = int32(*(*uint16)(unsafe.Add(a, uint32(dF))))
	if m4&64512 != 56320 {
		z = aA
		goto m
	}
ab:
	b7 = 2
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(dE))))
	if gL != 0 {
		gI = gL
		aA = aA + b7
		dE = dE + b7
		dF = dF + b7
		dG = dG + b7
		goto fa
	}
	goto e
fc:
	m2 = int32(*(*uint16)(unsafe.Add(a, uint32(aA-2))))
	if m2&64512 == 55296 {
		goto ab
	}
	goto fd
aF:
	gP = gO
	aa = b5
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gP&65535 != l {
		goto aG
	}
	if base.B2i32(l&64512 != 56320) == 0 {
		goto ff
	}
fg:
	m6 = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if m6&64512 != 55296 {
		goto fh
	}
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(aa+2))))
	if gQ&64512 == 56320 {
		dH = gQ
		goto aH
	}
	aT = aa
	goto Q
fi:
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	if gN&64512 != 56320 {
		z = f
		goto m
	}
	gO = gN
	goto aF
e9:
	if l&64512 == 55296 {
		goto fi
	}
	aS = f
	goto x
aH:
	if dH&65535 != 0 {
		gP = dH
		aa = aa + 2
		goto fe
	}
	goto e
aG:
	m7 = int32(*(*uint16)(unsafe.Add(a, uint32(aa+2))))
	dH = m7
	goto aH
ff:
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(aa-2))))
	if m5&64512 == 55296 {
		goto aG
	}
	goto fg
fh:
	aT = aa
	goto Q
eL:
	b8 = 2
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(I+b8))))
	na = int32(*(*uint16)(unsafe.Add(a, uint32(W+b8))))
	if m9 != na {
		goto Z
	}
	gT = b8 + 2
	if Z != gT {
		b8 = gT
		goto fj
	}
	b9 = dI
	goto eM
eN:
	nb = int32(*(*uint16)(unsafe.Add(a, uint32(I-2))))
	if nb&64512 == 55296 {
		goto Z
	}
	goto eO
c4:
	aU = s
	goto c5
c6:
	dK = fR
	goto c7
c8:
	dL = fQ
	goto c9
da:
	dM = aO
	goto db
dc:
	J = aN - dM
	goto dd
w:
	aY = aX
	goto K
de:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if aV == 0 {
		aX = g
		goto w
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+2)))
	if dN|base.B2i32(aV&63488 == 55296) == 0 {
		goto fk
	}
	if ca&65535 == 0 {
		goto b
	}
	ac = g
	gZ = ca
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = ac + 2
	if gZ&65535 != aV {
		goto ac
	}
	if dN != 0 {
		goto fm
	}
	dP = dO
fn:
	if base.B2i32(aV&64512 != 56320)|base.B2i32(g == ac) == 0 {
		goto fo
	}
fp:
	nj = int32(*(*uint16)(unsafe.Add(a, uint32(dP-2))))
	if nj&64512 != 55296 {
		A = ac
		goto j
	}
	nk = int32(*(*uint16)(unsafe.Add(a, uint32(dP))))
	if nk&64512 != 56320 {
		A = ac
		goto j
	}
ac:
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(dO))))
	if g5 != 0 {
		ac = dO
		gZ = g5
		goto fl
	}
	goto b
fq:
	g6 = g
	g7 = ca
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g7&65535 == 0 {
		goto b
	}
	dQ = g6 + 2
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(dQ))))
	if g8 != aV {
		g6 = dQ
		g7 = g8
		goto fr
	}
	A = dQ
	goto j
fk:
	if ca&65535 != aV {
		goto fq
	}
	aX = g
	goto w
fm:
	cb = 2
	g0 = dN
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(ac+cb))))
	if g1 == 0 {
		goto b
	}
	if g1 != g0&65535 {
		goto ac
	}
	g2 = 2
	g3 = cb + g2
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(ab+cb+g2))))
	if g4 != 0 {
		cb = g3
		g0 = g4
		goto fs
	}
	dP = ac + g3
	goto fn
fo:
	ni = int32(*(*uint16)(unsafe.Add(a, uint32(ac-2))))
	if ni&64512 == 55296 {
		goto ac
	}
	goto fp
df:
	dR = 0
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = dR + 2
	nl = int32(*(*uint16)(unsafe.Add(a, uint32(ab+dR))))
	if nl != 0 {
		dR = g9
		goto ft
	}
	br = (g9 - 2) >> 1
	goto dg
dh:
	if J < 0 {
		goto fu
	}
	if J == 0 {
		goto b
	}
	cd = g
	hq = J << 1
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	no = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	if n == no {
		aX = cd
		goto w
	}
	hr = 2
	hs = hq - hr
	if hs != 0 {
		cd = cd + hr
		hq = hs
		goto fv
	}
	goto b
fu:
	if n&63488 != 55296 {
		goto fw
	}
	hf = 0
	if g == hf {
		ad = hf
		goto p
	}
	hg = 0
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if hh == hg {
		ad = hg
		goto p
	}
	dT = g + 2
	if hh == n {
		goto fx
	}
	hk = 0
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	if hl == hk {
		ad = hk
		goto p
	}
	hm = hl
	dU = n & 56320
fy:
	aW = g
	hn = hm
	cc = dT
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hn != n {
		goto aI
	}
	if dU == 55296 {
		goto fA
	}
	if dU != 56320 {
		ad = cc
		goto p
	}
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if nm&64512 == 55296 {
		goto aI
	}
	ad = cc
p:
	aY = ad
	goto K
E:
	ad = bs
	goto p
fw:
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if ha == n {
		bs = g
		goto E
	}
	hb = g
	hc = ha
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = 0
	if hc == hd {
		ad = hd
		goto p
	}
	dS = hb + 2
	he = int32(*(*uint16)(unsafe.Add(a, uint32(dS))))
	if he != n {
		hb = dS
		hc = he
		goto fB
	}
	bs = dS
	goto E
fx:
	hi = 55296
	if n&56320 != hi {
		bs = g
		goto E
	}
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	if hj&64512 == 56320 {
		hm = hj
		dU = hi
		goto fy
	}
	bs = g
	goto E
fC:
	ad = 0
	goto p
aJ:
	hp = 2
	if dV != 0 {
		aW = aW + hp
		hn = dV
		cc = cc + hp
		goto fz
	}
	goto fC
fA:
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(aW+4))))
	if ho&64512 == 56320 {
		dV = ho
		goto aJ
	}
	bs = aW + 2
	goto E
aI:
	nn = int32(*(*uint16)(unsafe.Add(a, uint32(aW+4))))
	dV = nn
	goto aJ
di:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if dW == 0 {
		goto b
	}
	ht = 2
	ce = g + ht
	if ae != ht {
		goto fD
	}
	if dW == n {
		goto fE
	}
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	if hz != 0 {
		hB = hz
		goto aK
	}
	goto b
fD:
	hu = g + ae
	hv = dW
	aB = g
	dX = ce
	dY = hu
	dZ = hu - 2
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hv&65535 != n {
		goto ad
	}
	cf = 2
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(aB+cf))))
	if hw == 0 {
		goto b
	}
	np = int32(*(*uint16)(unsafe.Add(a, uint32(ab+cf))))
	if hw != np {
		goto ad
	}
	hx = cf + 2
	if ae != hx {
		cf = hx
		goto fG
	}
	if base.B2i32(g == aB)|base.B2i32(n&64512 != 56320) == 0 {
		goto fH
	}
fI:
	nr = int32(*(*uint16)(unsafe.Add(a, uint32(dZ))))
	if nr&64512 != 55296 {
		A = aB
		goto j
	}
	ns = int32(*(*uint16)(unsafe.Add(a, uint32(dY))))
	if ns&64512 != 56320 {
		A = aB
		goto j
	}
ad:
	cg = 2
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(dX))))
	if hy != 0 {
		hv = hy
		aB = aB + cg
		dX = dX + cg
		dY = dY + cg
		dZ = dZ + cg
		goto fF
	}
	goto b
fH:
	nq = int32(*(*uint16)(unsafe.Add(a, uint32(aB-2))))
	if nq&64512 == 55296 {
		goto ad
	}
	goto fI
aK:
	hC = hB
	af = ce
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hC&65535 != n {
		goto aL
	}
	if base.B2i32(n&64512 != 56320) == 0 {
		goto fK
	}
fL:
	nu = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if nu&64512 != 55296 {
		goto fM
	}
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(af+2))))
	if hD&64512 == 56320 {
		d0 = hD
		goto aM
	}
	aY = af
	goto K
fN:
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	if hA&64512 != 56320 {
		A = g
		goto j
	}
	hB = hA
	goto aK
fE:
	if n&64512 == 55296 {
		goto fN
	}
	aX = g
	goto w
aM:
	if d0&65535 != 0 {
		hC = d0
		af = af + 2
		goto fJ
	}
	goto b
aL:
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(af+2))))
	d0 = nv
	goto aM
fK:
	nt = int32(*(*uint16)(unsafe.Add(a, uint32(af-2))))
	if nt&64512 == 55296 {
		goto aL
	}
	goto fL
fM:
	aY = af
	goto K
dk:
	ch = 2
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nx = int32(*(*uint16)(unsafe.Add(a, uint32(K+ch))))
	ny = int32(*(*uint16)(unsafe.Add(a, uint32(ab+ch))))
	if nx != ny {
		goto U
	}
	hG = ch + 2
	if ae != hG {
		ch = hG
		goto fO
	}
	ci = d1
	goto dl
dm:
	nz = int32(*(*uint16)(unsafe.Add(a, uint32(K-2))))
	if nz&64512 == 55296 {
		goto U
	}
	goto dn
do:
	hH = (aY - dL) >> 1
	goto dp
dq:
	hJ = nC
	goto dr
ds:
	hL = nD
	goto dt
du:
	ck = nH
	goto dv
dw:
	hO = cj
	goto dx
dy:
	cl = hO
	goto dz
aN:
	hU = 1
	bv = hT + cl<<(uint(hU)%32)
	d4 = nI - cj
	hV = ck - cl
	if d4 < hV {
		goto fP
	}
	d5 = hV
fQ:
	hW = 0
	if hW <= d4 {
		goto fR
	}
	aZ = hW
fS:
	if aZ < 0 {
		goto fT
	}
	if uint32(aZ) <= 1023 {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(d)+22)) = aZ
	L = 65512
	a0 = bv
	bw = d5
	cm = bv
	goto V
dA:
	nI = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	if d3&2 != 0 {
		hT = bT
		goto aN
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(y)+136))
	if hQ != 0 {
		hT = hQ
		goto aN
	}
	goto dB
fP:
	d5 = d4
	goto fQ
fR:
	aZ = d5
	goto fS
fT:
	L = hU
	a0 = 0
	bw = 0
	cm = bv
	goto V
fU:
	L = aZ<<5 | 8
	a0 = bv
	bw = aZ
	cm = bv
	goto V
dC:
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = a0
	if 0 <= base.I32_extend16_s(L) {
		goto L
	}
	nL = *(*int32)(unsafe.Add(a, uint32(d)+22))
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = nL
	goto L
dD:
	base.MemoryCopy(m, d+214, d+20, hY)
	goto dE
dG:
	h5 = nR
	goto dH
dI:
	nS = 2
	*(*uint16)(unsafe.Add(a, uint32(bA)+4)) = uint16(nS)
	*(*int32)(unsafe.Add(a, uint32(bA))) = 25837860
	m.StepsLeft = b - 1
	nT = Fn8750(m, bA, d+208, 0)
	a = m.M
	b = m.StepsLeft
	goto dJ
dL:
	t = n2
	goto dM
dN:
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	cM = 1
	bH = n3
	a7 = 0
	goto em
dO:
	e = l0 + 22
	goto dP
dQ:
	N = cp
	goto dR
B:
	a3 = bD
	goto N
dS:
	a1 = int32(*(*uint16)(unsafe.Add(a, _consts[27])))
	if a1 == 0 {
		bD = e
		goto B
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	d8 = int32(*(*uint16)(unsafe.Add(a, _consts[29])))
	if d8|base.B2i32(a1&63488 == 55296) == 0 {
		goto fV
	}
	if cq&65535 == 0 {
		goto c
	}
	ah = e
	id = cq
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = ah + 2
	if id&65535 != a1 {
		goto ae
	}
	if d8 != 0 {
		goto fX
	}
	ea = d9
fY:
	if base.B2i32(a1&64512 != 56320)|base.B2i32(e == ah) == 0 {
		goto fZ
	}
f0:
	n7 = int32(*(*uint16)(unsafe.Add(a, uint32(ea-2))))
	if n7&64512 != 55296 {
		C = ah
		goto k
	}
	n8 = int32(*(*uint16)(unsafe.Add(a, uint32(ea))))
	if n8&64512 != 56320 {
		C = ah
		goto k
	}
ae:
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(d9))))
	if ij != 0 {
		ah = d9
		id = ij
		goto fW
	}
	goto c
f1:
	ik = e
	il = cq
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if il&65535 == 0 {
		goto c
	}
	eb = ik + 2
	im = int32(*(*uint16)(unsafe.Add(a, uint32(eb))))
	if im != a1 {
		ik = eb
		il = im
		goto f2
	}
	C = eb
	goto k
fV:
	if cq&65535 != a1 {
		goto f1
	}
	bD = e
	goto B
fX:
	cr = 2
	ie = d8
f3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(ah+cr))))
	if ig == 0 {
		goto c
	}
	if ig != ie&65535 {
		goto ae
	}
	ih = cr + 2
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(cr)+uint32(_consts[29]))))
	if ii != 0 {
		cr = ih
		ie = ii
		goto f3
	}
	ea = ah + ih
	goto fY
fZ:
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(ah-2))))
	if n6&64512 == 55296 {
		goto ae
	}
	goto f0
dU:
	if N < 0 {
		goto f4
	}
	if N == 0 {
		goto c
	}
	cu = e
	iE = N << 1
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	if o == oc {
		bD = cu
		goto B
	}
	iF = 2
	iG = iE - iF
	if iG != 0 {
		cu = cu + iF
		iE = iG
		goto f5
	}
	goto c
f4:
	if o&63488 != 55296 {
		goto f6
	}
	it = 0
	if e == it {
		ai = it
		goto q
	}
	iu = 0
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if iv == iu {
		ai = iu
		goto q
	}
	ee = e + 2
	if iv == o {
		goto f7
	}
	iy = 0
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(ee))))
	if iz == iy {
		ai = iy
		goto q
	}
	iA = iz
	ef = o & 56320
f8:
	a2 = e
	iB = iA
	ct = ee
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iB != o {
		goto aO
	}
	if ef == 55296 {
		goto ga
	}
	if ef != 56320 {
		ai = ct
		goto q
	}
	oa = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	if oa&64512 == 55296 {
		goto aO
	}
	ai = ct
q:
	a3 = ai
	goto N
F:
	ai = bC
	goto q
f6:
	io = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if io == o {
		bC = e
		goto F
	}
	ip = e
	iq = io
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = 0
	if iq == ir {
		ai = ir
		goto q
	}
	ed = ip + 2
	is = int32(*(*uint16)(unsafe.Add(a, uint32(ed))))
	if is != o {
		ip = ed
		iq = is
		goto gb
	}
	bC = ed
	goto F
f7:
	iw = 55296
	if o&56320 != iw {
		bC = e
		goto F
	}
	ix = int32(*(*uint16)(unsafe.Add(a, uint32(ee))))
	if ix&64512 == 56320 {
		iA = ix
		ef = iw
		goto f8
	}
	bC = e
	goto F
gc:
	ai = 0
	goto q
aP:
	iD = 2
	if eg != 0 {
		a2 = a2 + iD
		iB = eg
		ct = ct + iD
		goto f9
	}
	goto gc
ga:
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(a2+4))))
	if iC&64512 == 56320 {
		eg = iC
		goto aP
	}
	bC = a2 + 2
	goto F
aO:
	ob = int32(*(*uint16)(unsafe.Add(a, uint32(a2+4))))
	eg = ob
	goto aP
dV:
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if eh == 0 {
		goto c
	}
	iH = 2
	cv = e + iH
	if aj != iH {
		goto gd
	}
	if eh == o {
		goto ge
	}
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(cv))))
	if iN != 0 {
		iP = iN
		goto aQ
	}
	goto c
gd:
	iI = e + aj
	iJ = eh
	aD = e
	ei = cv
	ej = iI
	ek = iI - 2
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iJ&65535 != o {
		goto af
	}
	cw = 2
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(aD+cw))))
	if iK == 0 {
		goto c
	}
	od = int32(*(*uint16)(unsafe.Add(a, uint32(cw)+uint32(_consts[27]))))
	if iK != od {
		goto af
	}
	iL = cw + 2
	if aj != iL {
		cw = iL
		goto gg
	}
	if base.B2i32(e == aD)|base.B2i32(o&64512 != 56320) == 0 {
		goto gh
	}
gi:
	of = int32(*(*uint16)(unsafe.Add(a, uint32(ek))))
	if of&64512 != 55296 {
		C = aD
		goto k
	}
	og = int32(*(*uint16)(unsafe.Add(a, uint32(ej))))
	if og&64512 != 56320 {
		C = aD
		goto k
	}
af:
	cx = 2
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(ei))))
	if iM != 0 {
		iJ = iM
		aD = aD + cx
		ei = ei + cx
		ej = ej + cx
		ek = ek + cx
		goto gf
	}
	goto c
gh:
	oe = int32(*(*uint16)(unsafe.Add(a, uint32(aD-2))))
	if oe&64512 == 55296 {
		goto af
	}
	goto gi
aQ:
	iQ = iP
	ak = cv
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iQ&65535 != o {
		goto aR
	}
	if base.B2i32(o&64512 != 56320) == 0 {
		goto gk
	}
gl:
	oi = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if oi&64512 != 55296 {
		goto gm
	}
	iR = int32(*(*uint16)(unsafe.Add(a, uint32(ak+2))))
	if iR&64512 == 56320 {
		el = iR
		goto aS
	}
	a3 = ak
	goto N
gn:
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(cv))))
	if iO&64512 != 56320 {
		C = e
		goto k
	}
	iP = iO
	goto aQ
ge:
	if o&64512 == 55296 {
		goto gn
	}
	bD = e
	goto B
aS:
	if el&65535 != 0 {
		iQ = el
		ak = ak + 2
		goto gj
	}
	goto c
aR:
	oj = int32(*(*uint16)(unsafe.Add(a, uint32(ak+2))))
	el = oj
	goto aS
gk:
	oh = int32(*(*uint16)(unsafe.Add(a, uint32(ak-2))))
	if oh&64512 == 55296 {
		goto aR
	}
	goto gl
gm:
	a3 = ak
	goto N
dX:
	cy = 2
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ol = int32(*(*uint16)(unsafe.Add(a, uint32(O+cy))))
	om = int32(*(*uint16)(unsafe.Add(a, uint32(cy)+uint32(_consts[27]))))
	if ol != om {
		goto X
	}
	iU = cy + 2
	if aj != iU {
		cy = iU
		goto gp
	}
	cz = em
	goto dY
dZ:
	on = int32(*(*uint16)(unsafe.Add(a, uint32(O-2))))
	if on&64512 == 55296 {
		goto X
	}
	goto d0
d1:
	iV = a3 - e
	cA = iV >> 1
	if cA < t {
		goto gq
	}
	iW = t
gr:
	iX = 0
	if iX <= cA {
		goto gs
	}
	bE = iX
gt:
	if bE < t {
		goto gu
	}
	iY = t
gv:
	iZ = 0
	if iZ <= bE {
		goto gw
	}
	i0 = iZ
gx:
	eo = cA
	ep = i0
	i1 = int32(uint32(iV) >> 31)
	cB = t - bE
	goto d2
gq:
	iW = cA
	goto gr
gs:
	bE = iW
	goto gt
gu:
	iY = bE
	goto gv
gw:
	i0 = iY
	goto gx
d3:
	i3 = cB
	goto d4
d5:
	P = i3
	goto d6
C:
	a6 = bG
	goto O
d7:
	a4 = int32(*(*uint16)(unsafe.Add(a, _consts[28])))
	if a4 == 0 {
		bG = j
		goto C
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	eq = int32(*(*uint16)(unsafe.Add(a, _consts[30])))
	if eq|base.B2i32(a4&63488 == 55296) == 0 {
		goto gy
	}
	if cC&65535 == 0 {
		goto d
	}
	al = j
	i5 = cC
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = al + 2
	if i5&65535 != a4 {
		goto ag
	}
	if eq != 0 {
		goto gA
	}
	es = er
gB:
	if base.B2i32(a4&64512 != 56320)|base.B2i32(j == al) == 0 {
		goto gC
	}
gD:
	os = int32(*(*uint16)(unsafe.Add(a, uint32(es-2))))
	if os&64512 != 55296 {
		D = al
		goto l
	}
	ot = int32(*(*uint16)(unsafe.Add(a, uint32(es))))
	if ot&64512 != 56320 {
		D = al
		goto l
	}
ag:
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(er))))
	if ja != 0 {
		al = er
		i5 = ja
		goto gz
	}
	goto d
gE:
	jb = j
	jc = cC
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jc&65535 == 0 {
		goto d
	}
	et = jb + 2
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(et))))
	if jd != a4 {
		jb = et
		jc = jd
		goto gF
	}
	D = et
	goto l
gy:
	if cC&65535 != a4 {
		goto gE
	}
	bG = j
	goto C
gA:
	cD = 2
	i6 = eq
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(al+cD))))
	if i7 == 0 {
		goto d
	}
	if i7 != i6&65535 {
		goto ag
	}
	i8 = cD + 2
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(cD)+uint32(_consts[30]))))
	if i9 != 0 {
		cD = i8
		i6 = i9
		goto gG
	}
	es = al + i8
	goto gB
gC:
	or = int32(*(*uint16)(unsafe.Add(a, uint32(al-2))))
	if or&64512 == 55296 {
		goto ag
	}
	goto gD
d9:
	if P < 0 {
		goto gH
	}
	if P == 0 {
		goto d
	}
	cG = j
	jv = P << 1
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ox = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	if p == ox {
		bG = cG
		goto C
	}
	jw = 2
	jx = jv - jw
	if jx != 0 {
		cG = cG + jw
		jv = jx
		goto gI
	}
	goto d
gH:
	if p&63488 != 55296 {
		goto gJ
	}
	jk = 0
	if j == jk {
		am = jk
		goto r
	}
	jl = 0
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if jm == jl {
		am = jl
		goto r
	}
	ew = j + 2
	if jm == p {
		goto gK
	}
	jp = 0
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(ew))))
	if jq == jp {
		am = jp
		goto r
	}
	jr = jq
	ex = p & 56320
gL:
	a5 = j
	js = jr
	cF = ew
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if js != p {
		goto aT
	}
	if ex == 55296 {
		goto gN
	}
	if ex != 56320 {
		am = cF
		goto r
	}
	ov = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	if ov&64512 == 55296 {
		goto aT
	}
	am = cF
r:
	a6 = am
	goto O
G:
	am = bF
	goto r
gJ:
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if jf == p {
		bF = j
		goto G
	}
	jg = j
	jh = jf
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = 0
	if jh == ji {
		am = ji
		goto r
	}
	ev = jg + 2
	jj = int32(*(*uint16)(unsafe.Add(a, uint32(ev))))
	if jj != p {
		jg = ev
		jh = jj
		goto gO
	}
	bF = ev
	goto G
gK:
	jn = 55296
	if p&56320 != jn {
		bF = j
		goto G
	}
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(ew))))
	if jo&64512 == 56320 {
		jr = jo
		ex = jn
		goto gL
	}
	bF = j
	goto G
gP:
	am = 0
	goto r
aU:
	ju = 2
	if ey != 0 {
		a5 = a5 + ju
		js = ey
		cF = cF + ju
		goto gM
	}
	goto gP
gN:
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(a5+4))))
	if jt&64512 == 56320 {
		ey = jt
		goto aU
	}
	bF = a5 + 2
	goto G
aT:
	ow = int32(*(*uint16)(unsafe.Add(a, uint32(a5+4))))
	ey = ow
	goto aU
ea:
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if ez == 0 {
		goto d
	}
	jy = 2
	cH = j + jy
	if an != jy {
		goto gQ
	}
	if ez == p {
		goto gR
	}
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(cH))))
	if jE != 0 {
		jG = jE
		goto aV
	}
	goto d
gQ:
	jz = j + an
	jA = ez
	aE = j
	eA = cH
	eB = jz
	eC = jz - 2
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jA&65535 != p {
		goto ah
	}
	cI = 2
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(aE+cI))))
	if jB == 0 {
		goto d
	}
	oy = int32(*(*uint16)(unsafe.Add(a, uint32(cI)+uint32(_consts[28]))))
	if jB != oy {
		goto ah
	}
	jC = cI + 2
	if an != jC {
		cI = jC
		goto gT
	}
	if base.B2i32(j == aE)|base.B2i32(p&64512 != 56320) == 0 {
		goto gU
	}
gV:
	oA = int32(*(*uint16)(unsafe.Add(a, uint32(eC))))
	if oA&64512 != 55296 {
		D = aE
		goto l
	}
	oB = int32(*(*uint16)(unsafe.Add(a, uint32(eB))))
	if oB&64512 != 56320 {
		D = aE
		goto l
	}
ah:
	cJ = 2
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(eA))))
	if jD != 0 {
		jA = jD
		aE = aE + cJ
		eA = eA + cJ
		eB = eB + cJ
		eC = eC + cJ
		goto gS
	}
	goto d
gU:
	oz = int32(*(*uint16)(unsafe.Add(a, uint32(aE-2))))
	if oz&64512 == 55296 {
		goto ah
	}
	goto gV
aV:
	jH = jG
	ao = cH
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jH&65535 != p {
		goto aW
	}
	if base.B2i32(p&64512 != 56320) == 0 {
		goto gX
	}
gY:
	oD = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if oD&64512 != 55296 {
		goto gZ
	}
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(ao+2))))
	if jI&64512 == 56320 {
		eD = jI
		goto aX
	}
	a6 = ao
	goto O
g0:
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(cH))))
	if jF&64512 != 56320 {
		D = j
		goto l
	}
	jG = jF
	goto aV
gR:
	if p&64512 == 55296 {
		goto g0
	}
	bG = j
	goto C
aX:
	if eD&65535 != 0 {
		jH = eD
		ao = ao + 2
		goto gW
	}
	goto d
aW:
	oE = int32(*(*uint16)(unsafe.Add(a, uint32(ao+2))))
	eD = oE
	goto aX
gX:
	oC = int32(*(*uint16)(unsafe.Add(a, uint32(ao-2))))
	if oC&64512 == 55296 {
		goto aW
	}
	goto gY
gZ:
	a6 = ao
	goto O
ec:
	cK = 2
g1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oG = int32(*(*uint16)(unsafe.Add(a, uint32(Q+cK))))
	oH = int32(*(*uint16)(unsafe.Add(a, uint32(cK)+uint32(_consts[28]))))
	if oG != oH {
		goto Y
	}
	jL = cK + 2
	if an != jL {
		cK = jL
		goto g1
	}
	cL = eE
	goto ed
ee:
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(Q-2))))
	if oI&64512 == 55296 {
		goto Y
	}
	goto ef
eg:
	jN = (a6-e)>>(uint(jM)%32) + 2
	goto eh
ei:
	jO = eo
	goto ej
ek:
	jP = 0
	goto el
en:
	if bB&2 != 0 {
		goto g2
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if jQ != 0 {
		lM = jQ
		goto ay
	}
	goto eo
g2:
	lM = l0 + 22
	goto ay
bb:
	jT = oP
	goto bc
bd:
	if l3 < 0 {
		goto g3
	}
	jU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jV = k >> 5
	if k < 0 {
		goto g4
	}
	eG = jV
g5:
	if l3 < eG {
		goto g6
	}
	jW = eG
g7:
	eH = jU
	jX = jV
	bI = jW
g8:
	cN = -1
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if jY&1 != 0 {
		x = cN
		goto g
	}
	oR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eI = base.I32_extend16_s(jY)
	if eI < 0 {
		goto g9
	}
	aF = eI >> 5
ha:
	if aF < 0 {
		x = cN
		goto g
	}
	jZ = aF >> 31 & aF
	j0 = aF - jZ
	if uint32(aF) < uint32(j0) {
		goto hb
	}
	a8 = j0
hc:
	if base.B2i32(a8 == 0)|k&1 != 0 {
		x = cN
		goto g
	}
	oS = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if eI&2 != 0 {
		goto hd
	}
	eJ = oS
he:
	if eJ == 0 {
		x = cN
		goto g
	}
	oT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k&2 != 0 {
		goto hf
	}
	eK = oT
hg:
	oU = base.B2i32(k < 0)
	if k < 0 {
		goto hh
	}
	cO = k >> 5
hi:
	if bI < cO {
		goto hj
	}
	j1 = cO
hk:
	j2 = 0
	if j2 <= bI {
		goto hl
	}
	eL = j2
hm:
	h = eK + eL<<1
	if k < 0 {
		goto hn
	}
	j3 = jX
ho:
	eM = j3 - bI
	j4 = cO - eL
	if eM < j4 {
		goto hp
	}
	j5 = j4
hq:
	j6 = 0
	if j6 <= eM {
		goto hr
	}
	R = j6
hs:
	ap = eJ + jZ<<1
	if base.B2i32(ap == 0)|base.B2i32(a8 < -1) != 0 {
		bb = h
		goto y
	}
	if base.B2i32(h == 0)|base.B2i32(R < -1) != 0 {
		goto f
	}
	if R&a8 < 0 {
		goto ht
	}
	if a8 < 0 {
		goto hu
	}
	bJ = a8
hv:
	if bJ == 0 {
		bb = h
		goto y
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if base.B2i32(q&-2048 == 55296)|base.B2i32(bJ != 1) == 0 {
		goto hw
	}
	as = bJ << 1
	if R < 0 {
		goto hx
	}
	if R < bJ {
		goto f
	}
	kM = R << 1
	if kM == as-2 {
		goto f
	}
	kN = h + kM
	S = h
	e1 = h + as
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = S + 2
	o9 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if o9 != q {
		goto ai
	}
	if as != 2 {
		goto hz
	}
	cX = e2
hA:
	if base.B2i32(q&64512 != 56320)|base.B2i32(h == S) == 0 {
		goto hB
	}
hC:
	if cX == kN {
		E = S
		goto n
	}
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(cX-2))))
	if pd&-1024 != 55296 {
		E = S
		goto n
	}
	pe = int32(*(*uint16)(unsafe.Add(a, uint32(cX))))
	if pe&64512 != 56320 {
		E = S
		goto n
	}
ai:
	if e2 != kN-as+2 {
		S = e2
		e1 = e1 + 2
		goto hy
	}
f:
	E = 0
n:
	bc = E
R:
	if bc != 0 {
		goto hD
	}
	kP = -1
hE:
	x = kP
	goto g
g3:
	oQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eH = oQ
	jX = k >> 5
	bI = 0
	goto g8
g4:
	eG = jU
	goto g5
g6:
	jW = l3
	goto g7
g9:
	aF = oR
	goto ha
hb:
	a8 = aF
	goto hc
hd:
	eJ = l2 + 6
	goto he
hf:
	eK = l1 + 6
	goto hg
hh:
	cO = eH
	goto hi
hj:
	j1 = bI
	goto hk
hl:
	eL = j1
	goto hm
hn:
	j3 = eH
	goto ho
hp:
	j5 = eM
	goto hq
hr:
	R = j5
	goto hs
y:
	bc = bb
	goto R
ht:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if a9 == 0 {
		bb = h
		goto y
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+2)))
	if eN|base.B2i32(a9&63488 == 55296) == 0 {
		goto hF
	}
	if cP&65535 == 0 {
		goto f
	}
	aq = h
	j7 = cP
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = aq + 2
	if j7&65535 != a9 {
		goto aj
	}
	if eN != 0 {
		goto hH
	}
	eP = eO
hI:
	if base.B2i32(a9&64512 != 56320)|base.B2i32(h == aq) == 0 {
		goto hJ
	}
hK:
	oW = int32(*(*uint16)(unsafe.Add(a, uint32(eP-2))))
	if oW&64512 != 55296 {
		E = aq
		goto n
	}
	oX = int32(*(*uint16)(unsafe.Add(a, uint32(eP))))
	if oX&64512 != 56320 {
		E = aq
		goto n
	}
aj:
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(eO))))
	if kd != 0 {
		aq = eO
		j7 = kd
		goto hG
	}
	goto f
hL:
	ke = h
	kf = cP
hM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kf&65535 == 0 {
		goto f
	}
	eQ = ke + 2
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(eQ))))
	if kg != a9 {
		ke = eQ
		kf = kg
		goto hM
	}
	E = eQ
	goto n
hF:
	if cP&65535 != a9 {
		goto hL
	}
	bb = h
	goto y
hH:
	cQ = 2
	j8 = eN
hN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(aq+cQ))))
	if j9 == 0 {
		goto f
	}
	if j9 != j8&65535 {
		goto aj
	}
	ka = 2
	kb = cQ + ka
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(ap+cQ+ka))))
	if kc != 0 {
		cQ = kb
		j8 = kc
		goto hN
	}
	eP = aq + kb
	goto hI
hJ:
	oV = int32(*(*uint16)(unsafe.Add(a, uint32(aq-2))))
	if oV&64512 == 55296 {
		goto aj
	}
	goto hK
hu:
	eR = 0
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kh = eR + 2
	oY = int32(*(*uint16)(unsafe.Add(a, uint32(ap+eR))))
	if oY != 0 {
		eR = kh
		goto hO
	}
	bJ = (kh - 2) >> 1
	goto hv
hw:
	if R < 0 {
		goto hP
	}
	if R == 0 {
		goto f
	}
	cS = h
	ky = R << 1
hQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o1 = int32(*(*uint16)(unsafe.Add(a, uint32(cS))))
	if q == o1 {
		bb = cS
		goto y
	}
	kz = 2
	kA = ky - kz
	if kA != 0 {
		cS = cS + kz
		ky = kA
		goto hQ
	}
	goto f
hP:
	if q&63488 != 55296 {
		goto hR
	}
	kn = 0
	if h == kn {
		ar = kn
		goto s
	}
	ko = 0
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if kp == ko {
		ar = ko
		goto s
	}
	eT = h + 2
	if kp == q {
		goto hS
	}
	ks = 0
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(eT))))
	if kt == ks {
		ar = ks
		goto s
	}
	ku = kt
	eU = q & 56320
hT:
	ba = h
	kv = ku
	cR = eT
hU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kv != q {
		goto aY
	}
	if eU == 55296 {
		goto hV
	}
	if eU != 56320 {
		ar = cR
		goto s
	}
	oZ = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if oZ&64512 == 55296 {
		goto aY
	}
	ar = cR
s:
	bc = ar
	goto R
H:
	ar = bK
	goto s
hR:
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if ki == q {
		bK = h
		goto H
	}
	kj = h
	kk = ki
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kl = 0
	if kk == kl {
		ar = kl
		goto s
	}
	eS = kj + 2
	km = int32(*(*uint16)(unsafe.Add(a, uint32(eS))))
	if km != q {
		kj = eS
		kk = km
		goto hW
	}
	bK = eS
	goto H
hS:
	kq = 55296
	if q&56320 != kq {
		bK = h
		goto H
	}
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(eT))))
	if kr&64512 == 56320 {
		ku = kr
		eU = kq
		goto hT
	}
	bK = h
	goto H
hX:
	ar = 0
	goto s
aZ:
	kx = 2
	if eV != 0 {
		ba = ba + kx
		kv = eV
		cR = cR + kx
		goto hU
	}
	goto hX
hV:
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(ba+4))))
	if kw&64512 == 56320 {
		eV = kw
		goto aZ
	}
	bK = ba + 2
	goto H
aY:
	o0 = int32(*(*uint16)(unsafe.Add(a, uint32(ba+4))))
	eV = o0
	goto aZ
hx:
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if eW == 0 {
		goto f
	}
	kB = 2
	cT = h + kB
	if as != kB {
		goto hY
	}
	if eW == q {
		goto hZ
	}
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(cT))))
	if kH != 0 {
		kJ = kH
		goto a0
	}
	goto f
hY:
	kC = h + as
	kD = eW
	aG = h
	eX = cT
	eY = kC
	eZ = kC - 2
h0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kD&65535 != q {
		goto ak
	}
	cU = 2
h1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(aG+cU))))
	if kE == 0 {
		goto f
	}
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+cU))))
	if kE != o2 {
		goto ak
	}
	kF = cU + 2
	if as != kF {
		cU = kF
		goto h1
	}
	if base.B2i32(h == aG)|base.B2i32(q&64512 != 56320) == 0 {
		goto h2
	}
h3:
	o4 = int32(*(*uint16)(unsafe.Add(a, uint32(eZ))))
	if o4&64512 != 55296 {
		E = aG
		goto n
	}
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(eY))))
	if o5&64512 != 56320 {
		E = aG
		goto n
	}
ak:
	cV = 2
	kG = int32(*(*uint16)(unsafe.Add(a, uint32(eX))))
	if kG != 0 {
		kD = kG
		aG = aG + cV
		eX = eX + cV
		eY = eY + cV
		eZ = eZ + cV
		goto h0
	}
	goto f
h2:
	o3 = int32(*(*uint16)(unsafe.Add(a, uint32(aG-2))))
	if o3&64512 == 55296 {
		goto ak
	}
	goto h3
a0:
	kK = kJ
	at = cT
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kK&65535 != q {
		goto a1
	}
	if base.B2i32(q&64512 != 56320) == 0 {
		goto h5
	}
h6:
	o7 = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if o7&64512 != 55296 {
		goto h7
	}
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(at+2))))
	if kL&64512 == 56320 {
		e0 = kL
		goto a2
	}
	bc = at
	goto R
h8:
	kI = int32(*(*uint16)(unsafe.Add(a, uint32(cT))))
	if kI&64512 != 56320 {
		E = h
		goto n
	}
	kJ = kI
	goto a0
hZ:
	if q&64512 == 55296 {
		goto h8
	}
	bb = h
	goto y
a2:
	if e0&65535 != 0 {
		kK = e0
		at = at + 2
		goto h4
	}
	goto f
a1:
	o8 = int32(*(*uint16)(unsafe.Add(a, uint32(at+2))))
	e0 = o8
	goto a2
h5:
	o6 = int32(*(*uint16)(unsafe.Add(a, uint32(at-2))))
	if o6&64512 == 55296 {
		goto a1
	}
	goto h6
h7:
	bc = at
	goto R
hz:
	cW = 2
h9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pa = int32(*(*uint16)(unsafe.Add(a, uint32(S+cW))))
	pb = int32(*(*uint16)(unsafe.Add(a, uint32(ap+cW))))
	if pa != pb {
		goto ai
	}
	kO = cW + 2
	if as != kO {
		cW = kO
		goto h9
	}
	cX = e1
	goto hA
hB:
	pc = int32(*(*uint16)(unsafe.Add(a, uint32(S-2))))
	if pc&64512 == 55296 {
		goto ai
	}
	goto hC
hD:
	kP = (bc - eK) >> 1
	goto hE
be:
	pf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e4 = pf
	kT = k >> 5
	bL = 0
	goto bj
bf:
	e3 = kQ
	goto bg
bh:
	kS = l3
	goto bi
bk:
	aH = pg
	goto bl
bm:
	bd = aH
	goto bn
bo:
	e6 = l2 + 6
	goto bp
bq:
	e7 = l1 + 6
	goto br
bs:
	cY = e4
	goto bt
bu:
	kX = bL
	goto bv
bw:
	e8 = kX
	goto bx
by:
	kZ = e4
	goto bz
bA:
	k1 = e9
	goto bB
bC:
	T = k1
	goto bD
u:
	bh = bg
	goto J
bE:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if be == 0 {
		bg = i
		goto u
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(au)+2)))
	if fa|base.B2i32(be&63488 == 55296) == 0 {
		goto ia
	}
	if cZ&65535 == 0 {
		goto a
	}
	av = i
	k3 = cZ
ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = av + 2
	if k3&65535 != be {
		goto al
	}
	if fa != 0 {
		goto ic
	}
	fc = fb
id:
	if base.B2i32(be&64512 != 56320)|base.B2i32(i == av) == 0 {
		goto ie
	}
ig:
	pl = int32(*(*uint16)(unsafe.Add(a, uint32(fc-2))))
	if pl&64512 != 55296 {
		F = av
		goto i
	}
	pm = int32(*(*uint16)(unsafe.Add(a, uint32(fc))))
	if pm&64512 != 56320 {
		F = av
		goto i
	}
al:
	k9 = int32(*(*uint16)(unsafe.Add(a, uint32(fb))))
	if k9 != 0 {
		av = fb
		k3 = k9
		goto ib
	}
	goto a
ih:
	la = i
	lb = cZ
ii:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lb&65535 == 0 {
		goto a
	}
	fd = la + 2
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(fd))))
	if lc != be {
		la = fd
		lb = lc
		goto ii
	}
	F = fd
	goto i
ia:
	if cZ&65535 != be {
		goto ih
	}
	bg = i
	goto u
ic:
	c0 = 2
	k4 = fa
ij:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(av+c0))))
	if k5 == 0 {
		goto a
	}
	if k5 != k4&65535 {
		goto al
	}
	k6 = 2
	k7 = c0 + k6
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(au+c0+k6))))
	if k8 != 0 {
		c0 = k7
		k4 = k8
		goto ij
	}
	fc = av + k7
	goto id
ie:
	pk = int32(*(*uint16)(unsafe.Add(a, uint32(av-2))))
	if pk&64512 == 55296 {
		goto al
	}
	goto ig
bF:
	fe = 0
ik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = fe + 2
	pn = int32(*(*uint16)(unsafe.Add(a, uint32(au+fe))))
	if pn != 0 {
		fe = ld
		goto ik
	}
	bM = (ld - 2) >> 1
	goto bG
bH:
	if T < 0 {
		goto il
	}
	if T == 0 {
		goto a
	}
	c2 = i
	lu = T << 1
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pq = int32(*(*uint16)(unsafe.Add(a, uint32(c2))))
	if r == pq {
		bg = c2
		goto u
	}
	lv = 2
	lw = lu - lv
	if lw != 0 {
		c2 = c2 + lv
		lu = lw
		goto im
	}
	goto a
il:
	if r&63488 != 55296 {
		goto in
	}
	lj = 0
	if i == lj {
		aw = lj
		goto t
	}
	lk = 0
	ll = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if ll == lk {
		aw = lk
		goto t
	}
	fg = i + 2
	if ll == r {
		goto io
	}
	lo = 0
	lp = int32(*(*uint16)(unsafe.Add(a, uint32(fg))))
	if lp == lo {
		aw = lo
		goto t
	}
	lq = lp
	fh = r & 56320
ip:
	bf = i
	lr = lq
	c1 = fg
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lr != r {
		goto a3
	}
	if fh == 55296 {
		goto ir
	}
	if fh != 56320 {
		aw = c1
		goto t
	}
	po = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if po&64512 == 55296 {
		goto a3
	}
	aw = c1
t:
	bh = aw
	goto J
I:
	aw = bN
	goto t
in:
	le = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if le == r {
		bN = i
		goto I
	}
	lf = i
	lg = le
is:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lh = 0
	if lg == lh {
		aw = lh
		goto t
	}
	ff = lf + 2
	li = int32(*(*uint16)(unsafe.Add(a, uint32(ff))))
	if li != r {
		lf = ff
		lg = li
		goto is
	}
	bN = ff
	goto I
io:
	lm = 55296
	if r&56320 != lm {
		bN = i
		goto I
	}
	ln = int32(*(*uint16)(unsafe.Add(a, uint32(fg))))
	if ln&64512 == 56320 {
		lq = ln
		fh = lm
		goto ip
	}
	bN = i
	goto I
it:
	aw = 0
	goto t
a4:
	lt = 2
	if fi != 0 {
		bf = bf + lt
		lr = fi
		c1 = c1 + lt
		goto iq
	}
	goto it
ir:
	ls = int32(*(*uint16)(unsafe.Add(a, uint32(bf+4))))
	if ls&64512 == 56320 {
		fi = ls
		goto a4
	}
	bN = bf + 2
	goto I
a3:
	pp = int32(*(*uint16)(unsafe.Add(a, uint32(bf+4))))
	fi = pp
	goto a4
bI:
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if fj == 0 {
		goto a
	}
	lx = 2
	c3 = i + lx
	if ax != lx {
		goto iu
	}
	if fj == r {
		goto iv
	}
	lD = int32(*(*uint16)(unsafe.Add(a, uint32(c3))))
	if lD != 0 {
		lF = lD
		goto a5
	}
	goto a
iu:
	ly = i + ax
	lz = fj
	aI = i
	fk = c3
	fl = ly
	fm = ly - 2
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lz&65535 != r {
		goto am
	}
	c4 = 2
ix:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lA = int32(*(*uint16)(unsafe.Add(a, uint32(aI+c4))))
	if lA == 0 {
		goto a
	}
	pr = int32(*(*uint16)(unsafe.Add(a, uint32(au+c4))))
	if lA != pr {
		goto am
	}
	lB = c4 + 2
	if ax != lB {
		c4 = lB
		goto ix
	}
	if base.B2i32(i == aI)|base.B2i32(r&64512 != 56320) == 0 {
		goto iy
	}
iz:
	pt = int32(*(*uint16)(unsafe.Add(a, uint32(fm))))
	if pt&64512 != 55296 {
		F = aI
		goto i
	}
	pu = int32(*(*uint16)(unsafe.Add(a, uint32(fl))))
	if pu&64512 != 56320 {
		F = aI
		goto i
	}
am:
	c5 = 2
	lC = int32(*(*uint16)(unsafe.Add(a, uint32(fk))))
	if lC != 0 {
		lz = lC
		aI = aI + c5
		fk = fk + c5
		fl = fl + c5
		fm = fm + c5
		goto iw
	}
	goto a
iy:
	ps = int32(*(*uint16)(unsafe.Add(a, uint32(aI-2))))
	if ps&64512 == 55296 {
		goto am
	}
	goto iz
a5:
	lG = lF
	ay = c3
iA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lG&65535 != r {
		goto a6
	}
	if base.B2i32(r&64512 != 56320) == 0 {
		goto iB
	}
iC:
	pw = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if pw&64512 != 55296 {
		goto iD
	}
	lH = int32(*(*uint16)(unsafe.Add(a, uint32(ay+2))))
	if lH&64512 == 56320 {
		fn = lH
		goto a7
	}
	bh = ay
	goto J
iE:
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(c3))))
	if lE&64512 != 56320 {
		F = i
		goto i
	}
	lF = lE
	goto a5
iv:
	if r&64512 == 55296 {
		goto iE
	}
	bg = i
	goto u
a7:
	if fn&65535 != 0 {
		lG = fn
		ay = ay + 2
		goto iA
	}
	goto a
a6:
	px = int32(*(*uint16)(unsafe.Add(a, uint32(ay+2))))
	fn = px
	goto a7
iB:
	pv = int32(*(*uint16)(unsafe.Add(a, uint32(ay-2))))
	if pv&64512 == 55296 {
		goto a6
	}
	goto iC
iD:
	bh = ay
	goto J
bK:
	c6 = 2
iF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pz = int32(*(*uint16)(unsafe.Add(a, uint32(U+c6))))
	pA = int32(*(*uint16)(unsafe.Add(a, uint32(au+c6))))
	if pz != pA {
		goto S
	}
	lK = c6 + 2
	if ax != lK {
		c6 = lK
		goto iF
	}
	c7 = fo
	goto bL
bM:
	pB = int32(*(*uint16)(unsafe.Add(a, uint32(U-2))))
	if pB&64512 == 55296 {
		goto S
	}
	goto bN
bO:
	c8 = pG
	goto bP
bQ:
	lU = cM
	goto bR
bS:
	c9 = lU
	goto bT
a8:
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(l5)
	l6 = bO
	l7 = fs
	l8 = fs
	goto bX
iG:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bO
	l5 = 65512
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	fs = lX + c9<<1
	bO = c8 - c9
	if bO < 0 {
		lY = fs
		goto bW
	}
	if 1023 < uint32(bO) {
		goto iG
	}
	l5 = bO<<5 | 8
	goto a8
bU:
	if fr&2 != 0 {
		goto iH
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if lW != 0 {
		lX = lW
		goto a9
	}
	goto bV
iH:
	lX = l0 + 22
	goto a9
bY:
	l9 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if l9&1 != 0 {
		bj = l9
		goto ar
	}
	v = ft
	w = u
	goto h
bZ:
	V = pI
	goto b0
b1:
	da = pJ
	goto b2
b3:
	ma = fv
	goto b4
b5:
	fw = ma
	goto b6
b7:
	fx = V
	goto b8
b9:
	dc = fx
	goto ca
cb:
	fy = c + 86
	goto cc
cd:
	if dc == 0 {
		bj = bP
		goto ar
	}
	v = db
	w = u
	goto h
ce:
	md = l1 + 6
	goto cf
ch:
	ml = V
	goto ci
cj:
	if bj&1 != 0 {
		goto at
	}
	v = de
	w = u
	goto h
ck:
	az = pO
	goto cl
cm:
	df = pP
	goto cn
co:
	mn = bH
	goto cp
cq:
	fC = mn
	goto cr
cs:
	fD = az
	goto ct
cu:
	dh = fD
	goto cv
cw:
	fE = c + 22
	goto cx
cy:
	if dh == 0 {
		goto at
	}
	v = dg
	w = u
	goto h
cz:
	mq = l1 + 6
	goto cA
cC:
	my = az
	goto cD
cE:
	fI = pU
	goto cF
cG:
	mA = pV
	goto cH
}
