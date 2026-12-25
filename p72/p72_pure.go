//go:build !arm64 && !amd64

package p72

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p71"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bI, d, am, Q, an, C, o, q, D, bJ, R, bK, E, ao, S int32
	var ap, T, aq, r, k, ar, as, at, au, av, aw, bL, s, bM, ax, ay int32
	var az, aA, bN, aB, bO, u, bP, aC, F, U, V, bQ, bR, bS, W, aD int32
	var aE, aF, bT, aG, v, w, bU, X, aH, aI, bV, aJ, aK, Y, aL, c int32
	var G, H, bW, I, f, bX, h, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bY, x, bZ, bl, J, Z int32
	var aa, b0, b1, b2, ab, bm, bn, b3, bo, ac, y, t, b4, bp, bq, br int32
	var bs, b5, bt, b6, z, b7, bu, K, ad, ae, b8, b9, ca, af, bv, bw int32
	var cb, bx, L, N, p, O, by, ag, bz, bA, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, i, g, j, ah, cq, A, cr, ai int32
	var bB, bC, cs, bD, ct, B, cu, bE, P, aj, ak, cv, cw, cx, al, bF int32
	var bG, cy, bH, l, n int32
	_, _, _, _, _, _ = bJ, bM, bU, bW, b4, cr
	e = 0
	bI = m.G0
	d = bI - 128
	m.G0 = d
	am = l2 & 1073741823
	if am == e {
		l = l1
		n = e
		goto b
	}
	if l2&1073676288 == 0 {
		goto j
	}
	if l2&65504 != 0 {
		goto k
	}
	bx = 16
	L = l2 & bx
	N = l2 & 15
	p = int32(uint32(am)>>(uint(bx)%32)) - 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(p) < uint32(O) {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ag = by + O
	if uint32(p) < uint32(ag) {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bA = bz + ag
	if uint32(bA) <= uint32(p) {
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn497(m, d+32, l0, p-ag, N+2, base.B2i32(L != 0), cg, bz)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+32))
	l = ci
	n = ch
b:
	m.StepsLeft = b - 1
	Fn494(m, l0, n)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 128
	m.StepsLeft = b
	return l
c:
	l = 1589
	n = 17
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(I))) = i
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = 6893422511684
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = 6816113100360
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = 137438955079
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = 6914897348164
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = 6841882902560
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 6902012446276
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 6889127544359
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 137438955081
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 6889127542801
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = g
	if j != 0 {
		goto c
	}
	ah = g<<2 + 8
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d+52+ah)))
	A = *(*int32)(unsafe.Add(a, uint32(C)))
	cr = base.B2i32(2 < uint32(A))
	if 2 < uint32(A) {
		goto p
	}
	ai = C
q:
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 2 < uint32(A) {
		goto r
	}
	bC = 2
s:
	if bB != bC {
		goto t
	}
	ct = m.G0
	B = ct - 16
	m.G0 = B
	cu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 2 < uint32(bE) {
		goto u
	}
	P = bE
v:
	if P == -1 {
		goto d
	}
	if P != 0 {
		goto w
	}
	aj = 0
x:
	if aj == -1 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn493(m, B+8, o, aj+1)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ak != -2147483647 {
		goto y
	}
	m.G0 = B + 16
	cw = *(*int32)(unsafe.Add(a, uint32(H)))
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	al = H
	bF = cw
	bG = cx
z:
	*(*int32)(unsafe.Add(a, uint32(bG+bF<<2))) = cq
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = cy + 1
	bH = ah + 4
	if bH != 76 {
		ah = bH
		goto o
	}
	goto c
m:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn496(m, d+24, l0, p-O, N+1, base.B2i32(L != 0), cn, by)
	a = m.M
	b = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	l = cp
	n = co
	goto b
l:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn497(m, d+16, l0, p, N+2, base.B2i32(L != 0), ck, O)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = cm
	n = cl
	goto b
A:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn193(m, S, cj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Q = l1 - 44032
	if 11172 <= uint32(Q) {
		goto B
	}
	ap = 60
	T = l0 + ap
	aq = 56
	r = l0 + aq
	k = l0 + 52
	ar = 65535
	as = Q & ar
	at = 28
	au = base.I32_rem_u_s(as, at)
	av = 588
	aw = base.I32_div_u_s(as, av)
	bL = base.I32_div_u_s((Q-aw*av)&ar, at)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bM = base.B2i32(2 < uint32(s))
	if 2 < uint32(s) {
		goto C
	}
	ax = ap
D:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+ax)))
	if 2 < uint32(s) {
		goto E
	}
	az = 2
F:
	if ay != az {
		goto G
	}
	bO = m.G0
	u = bO - 16
	m.G0 = u
	bP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 2 < uint32(aC) {
		goto H
	}
	F = aC
I:
	if F == -1 {
		goto e
	}
	if F != 0 {
		goto J
	}
	U = 0
K:
	if U == -1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn493(m, u+8, k, U+1)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if V != -2147483647 {
		goto L
	}
	m.G0 = u + 16
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	W = r
	aD = bR
	aE = bS
M:
	*(*int32)(unsafe.Add(a, uint32(aE+aD<<2))) = bL + 4449
	aF = 1
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bT + aF
	aG = aw | 4352
	if au == 0 {
		l = aG
		n = aF
		goto b
	}
	v = 2
	w = *(*int32)(unsafe.Add(a, uint32(T)))
	bU = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto N
	}
	X = T
O:
	aH = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(v) < uint32(w) {
		goto P
	}
	aI = 2
Q:
	if aH == aI {
		goto R
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(v) < uint32(w) {
		goto S
	}
	aJ = k
T:
	ab = X
	bm = aH
	bn = aJ
U:
	*(*int32)(unsafe.Add(a, uint32(bn+bm<<2))) = au + 4519
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3 + 1
	l = aG
	n = v
	goto b
R:
	bY = m.G0
	x = bY - 16
	m.G0 = x
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 2 < uint32(bl) {
		goto V
	}
	J = bl
W:
	if J == -1 {
		goto f
	}
	if J != 0 {
		goto X
	}
	Z = 0
Y:
	if Z == -1 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn493(m, x+8, k, Z+1)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aa != -2147483647 {
		goto Z
	}
	m.G0 = x + 16
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = r
	bm = b1
	bn = b2
	goto U
aa:
	if uint32(l2&63488^-1058816) < 4293855232 {
		goto ab
	}
	bk = an
ac:
	l = bk
	n = e
	goto b
g:
	H = l0 + 56
	bW = base.B2i32(2 < uint32(G))
	if 2 < uint32(G) {
		goto ad
	}
	I = C
ae:
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(c) <= uint32(f) {
		goto af
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 2 < uint32(G) {
		goto ag
	}
	h = o
ah:
	*(*int32)(unsafe.Add(a, uint32(h+f<<2))) = 1604
	aM = 1
	aN = f + aM
	if aN == c {
		i = c
		g = aM
		j = e
		goto a
	}
	aO = 2
	*(*int32)(unsafe.Add(a, uint32(h+aN<<(uint(aO)%32)))) = 1609
	aP = f + aO
	if c == aP {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(h+aP<<2))) = 32
	aQ = 3
	aR = f + aQ
	if aR == c {
		i = c
		g = aQ
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+aR<<2))) = 1575
	aS = 4
	aT = f + aS
	if aT == c {
		i = c
		g = aS
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+aT<<2))) = 1604
	aU = 5
	aV = f + aU
	if aV == c {
		i = c
		g = aU
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+aV<<2))) = 1604
	aW = 6
	aX = f + aW
	if aX == c {
		i = c
		g = aW
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+aX<<2))) = 1607
	aY = 7
	aZ = f + aY
	if aZ == c {
		i = c
		g = aY
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+aZ<<2))) = 32
	a0 = 8
	a1 = f + a0
	if a1 == c {
		i = c
		g = a0
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+a1<<2))) = 1593
	a2 = 9
	a3 = f + a2
	if a3 == c {
		i = c
		g = a2
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+a3<<2))) = 1604
	a4 = 10
	a5 = f + a4
	if a5 == c {
		i = c
		g = a4
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+a5<<2))) = 1610
	a6 = 11
	a7 = f + a6
	if a7 == c {
		i = c
		g = a6
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+a7<<2))) = 1607
	a8 = 12
	a9 = f + a8
	if a9 == c {
		i = c
		g = a8
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+a9<<2))) = 32
	ba = 13
	bb = f + ba
	if bb == c {
		i = c
		g = ba
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+bb<<2))) = 1608
	bc = 14
	bd = f + bc
	if bd == c {
		i = c
		g = bc
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+bd<<2))) = 1587
	be = 15
	bf = f + be
	if bf == c {
		i = c
		g = be
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+bf<<2))) = 1604
	bg = 16
	bh = f + bg
	if bh == c {
		i = c
		g = bg
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+bh<<2))) = 1605
	bi = 17
	bj = f + bi
	if bj == c {
		i = c
		g = bi
		j = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bj
	goto c
aj:
	aK = 2
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(Y) <= uint32(aK) {
		goto ak
	}
	aL = Y
al:
	c = aL
	G = Y
	goto g
B:
	an = l2 & 65535
	if an != 1 {
		goto aa
	}
	C = l0 + 60
	o = l0 + 52
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	D = 2
	bJ = base.B2i32(uint32(D) < uint32(q))
	if uint32(D) < uint32(q) {
		goto am
	}
	R = D
an:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if uint32(D) < uint32(q) {
		goto ao
	}
	E = q
ap:
	if 16 < uint32(R-E) {
		c = R
		G = q
		goto g
	}
	if 4294967278 < uint32(E) {
		goto h
	}
	ao = base.I32_clz(E + 16)
	if ao == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn11165(m, d+8, o, int32(base.Ui32(int32(-1))>>(uint(ao)%32))+1, 22689136)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S == -2147483647 {
		goto aj
	}
	if S != 0 {
		goto A
	}
h:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	R = q
	goto an
ao:
	E = bK
	goto ap
C:
	ax = aq
	goto D
E:
	az = s
	goto F
G:
	if 2 < uint32(s) {
		goto aq
	}
	aA = T
ar:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 2 < uint32(s) {
		goto as
	}
	aB = k
at:
	W = aA
	aD = ay
	aE = aB
	goto M
aq:
	aA = r
	goto ar
as:
	aB = bN
	goto at
au:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	Fn193(m, V, bQ)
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
H:
	F = bP
	goto I
J:
	U = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(F)) % 32))
	goto K
L:
	if V != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	X = r
	goto O
P:
	aI = w
	goto Q
S:
	aJ = bV
	goto T
ak:
	aL = aK
	goto al
ad:
	I = H
	goto ae
af:
	i = f
	g = e
	j = e
	goto a
ag:
	h = bX
	goto ah
ai:
	i = c
	g = 2
	j = e
	goto a
ab:
	bk = 65533
	goto ac
av:
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	Fn193(m, aa, b0)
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
V:
	J = bZ
	goto W
X:
	Z = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(J)) % 32))
	goto Y
Z:
	if aa != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bo = 56
	ac = l0 + bo
	y = l0 + 52
	t = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	b4 = base.B2i32(2 < uint32(t))
	if 2 < uint32(t) {
		goto aw
	}
	bp = 60
ax:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+bp)))
	if 2 < uint32(t) {
		goto ay
	}
	br = 2
az:
	if bq != br {
		goto aA
	}
	b6 = m.G0
	z = b6 - 16
	m.G0 = z
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 2 < uint32(bu) {
		goto aB
	}
	K = bu
aC:
	if K == -1 {
		goto i
	}
	if K != 0 {
		goto aD
	}
	ad = 0
aE:
	if ad == -1 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn493(m, z+8, y, ad+1)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if ae != -2147483647 {
		goto aF
	}
	m.G0 = z + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	af = ac
	bv = b9
	bw = ca
aG:
	*(*int32)(unsafe.Add(a, uint32(bw+bv<<2))) = int32(uint32(l2)>>15)&32767 | -16777216
	cb = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = cb + 1
	l = l2 & 32767
	n = e
	goto b
aw:
	bp = bo
	goto ax
ay:
	br = t
	goto az
aA:
	if 2 < uint32(t) {
		goto aH
	}
	bs = l0 + 60
aI:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 2 < uint32(t) {
		goto aJ
	}
	bt = y
aK:
	af = bs
	bv = bq
	bw = bt
	goto aG
aH:
	bs = ac
	goto aI
aJ:
	bt = b5
	goto aK
aL:
	b8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.StepsLeft = b - 1
	Fn193(m, ae, b8)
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
aB:
	K = b7
	goto aC
aD:
	ad = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(K)) % 32))
	goto aE
aF:
	if ae != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn496(m, d+40, l0, p-bA, N+1, base.B2i32(L != 0), cc, cd)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+40))
	l = cf
	n = ce
	goto b
p:
	ai = H
	goto q
r:
	bC = A
	goto s
t:
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 2 < uint32(A) {
		goto aM
	}
	bD = o
aN:
	al = ai
	bF = bB
	bG = bD
	goto z
aM:
	bD = cs
	goto aN
aO:
	cv = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	Fn193(m, ak, cv)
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
u:
	P = cu
	goto v
w:
	aj = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(P)) % 32))
	goto x
y:
	if ak != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var by, d, bz, ac, u, ad, ae, bA, bB, bC, bD, bE, l, af, bF, ag int32
	var bG, bH, bI, bJ, bK, bL, j, I, bM, ah, bN, ai, aj, bO, bP, ak int32
	var al, bQ, bR, p, k, bS, bT, bU, bV, bW, am, an, ao, B, ap, bX int32
	var b, bY, aq, C, bZ, ar, as, b0, b1, b2, at, b3, b4, b5, b6, b7 int32
	var b8, J, b9, ca, e, au, av, K, cb, aw, cc, ax, cd, ce, ay, az int32
	var cf, aA, aB, aC, aD, cg, aE, aF, aG, L, ch, aH, ci, aI, cj, ck int32
	var cl, cm, cn, co, cp, cq, v, aJ, aK, w, D, cr, N, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, f, aL, q, aM, cC, cD, aN, O, P int32
	var Q, aO, cE, cF, cG, cH, cI, x, aP, y, E, cJ, R, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, g, aQ, r, aR, cU, cV, aS, S, T int32
	var U, aT, cW, cX, cY, cZ, c0, c1, z, aU, A, F, c2, V, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, h, aV, s, aW, dd, de, aX, W int32
	var X, Y, aY, df, dg, dh, di, dj, dk, aZ, dl, dm, a0, n, dn, i int32
	var do, G, t, dp, dq, dr, a1, a2, ds, dt, du, a3, a4, a5, H, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, a6, dI, dJ int32
	var a7, a8, a9, ba, bb, o, dK, dL, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, dM, bl, dN, dO, dP, bm, bn, dQ, bo, dR, bp, bq, dS, dT, br int64
	var dU, bs, Z, dV, bt, aa, dW, bu, bv, bw, bx, ab, dX, dY, dZ, d0 int64
	var d1, d2, d3 int64
	by = m.G0
	d = by - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0 + 12
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bz
	ac = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(u) | -498216206336
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	bA = *(*int32)(unsafe.Add(a, uint32(ae)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bB == 25380976 {
		goto r
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if bC&48 != 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if bE != 25437567 {
		goto j
	}
	l = u
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if bF&48 != 0 {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if bG != 25437567 {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+672))
	bJ = *(*int32)(unsafe.Add(a, uint32(af)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bI == bK {
		goto v
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+9)))
	if bL != 0 {
		p = 0
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if j == 0 {
		p = j
		goto b
	}
	I = j & -1048576
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if bM != 0 {
		p = j
		goto b
	}
	ah = I - -64
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah+int32(uint32(j)>>6)&16380-256)))))
	ai = int32(uint32(j) >> 3)
	if int32(uint32(bN)>>(uint(ai)%32))&1 != 0 {
		p = j
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(I)+32))
	bO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)+8))))
	if bO != 0 {
		goto w
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if bP == 1 {
		p = j
		goto b
	}
	ak = 1
	al = ai&131071 + ak
	bQ = 0
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah+int32(uint32(al)>>3)&32764-256)))))
	if int32(uint32(bR)>>(uint(al)%32))&ak == bQ {
		p = j
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, j)
	a = m.M
	c = m.StepsLeft
	p = j
b:
	k = p
i:
	if k != 0 {
		goto x
	}
y:
	if k == 0 {
		goto z
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if bU != 25380976 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	am = k
	an = bW
	ao = bV
A:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = am
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	B = d + 44
	ap = 0
	bX = m.G0
	b = bX - 176
	m.G0 = b
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aq = b | 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aq
	*(*int32)(unsafe.Add(a, uint32(b))) = 25378140
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	C = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	if a8 == a7 {
		goto B
	}
	a9 = a8 | -498216206336
C:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(l3))))
	if ba == 0 {
		goto D
	}
	bb = ba | -498216206336
E:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	o = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25377980
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25380848
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 48 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 25376204
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	as = b + 164
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	m.StepsLeft = c - 1
	b2 = m.T0[b1].(func(*base.Module, int32, int32, int32, int32) int32)(m, ar, l0, as, b+168)
	a = m.M
	c = m.StepsLeft
	if b2 == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if at != 0 {
		goto F
	}
	J = 0
G:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -541165879296
	dK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dL
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	if bc == 0 {
		goto H
	}
	bd = bc | -498216206336
I:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	be = int64(*(*uint32)(unsafe.Add(a, uint32(b)+168)))
	if be == 0 {
		goto J
	}
	bf = be | -498216206336
K:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bf
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+40)))
	if bg == 0 {
		goto L
	}
	bh = bg | -498216206336
M:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(b)+36)))
	if bi == 0 {
		goto N
	}
	bj = bi | -498216206336
O:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	if J != 0 {
		goto P
	}
	bk = -532575944704
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bk
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	if l4 == 0 {
		goto R
	}
S:
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	bl = *(*int64)(unsafe.Add(a, uint32(e+16)))
	au = base.I32_wrap_i64(bl)
	if au&1 != 0 {
		goto T
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if aI != cl {
		goto a
	}
	dQ = int64(*(*uint32)(unsafe.Add(a, uint32(e+28))))
	if dQ<<32 != -523986010112 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if base.B2i32(bo&156 == 0) == 0 {
		goto U
	}
V:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+120))
	bq = bp & -4294967296
	if bq != -532575944704 {
		goto W
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cp != 0 {
		goto a
	}
X:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cq != 0 {
		goto a
	}
	dT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+132)))
	if dT<<32 != -532575944704 {
		goto a
	}
	if bq == -532575944704 {
		goto Y
	}
	br = 768
Z:
	*(*int64)(unsafe.Add(a, uint32(e+16))) = (bo<<16|bl)&4294967039 | br | -541165879296
	dU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dU
	v = 1
	aJ = b + 152
	aK = e + 24
	bs = *(*int64)(unsafe.Add(a, uint32(aK)))
	if uint64(bs) < 18446743571198377984 {
		goto f
	}
	w = base.I32_wrap_i64(bs)
	D = w & -1048576
	cr = *(*int32)(unsafe.Add(a, uint32(D)))
	if cr != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(D)+32))
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)+8))))
	if cs == 0 {
		goto f
	}
	ct = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(ct)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		goto f
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if cu == 1 {
		goto aa
	}
ab:
	cz = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA<<2)+uint32(_consts[0])))
	m.StepsLeft = c - 1
	Fn3508(m, cz, w, cB)
	a = m.M
	c = m.StepsLeft
f:
	Z = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = Z
	if uint64(Z) < 18446743571198377984 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Z)&-1048576)))
	if f == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if aL != e {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(v) < uint32(q) {
		goto ac
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aN = cD + q
	if uint32(aN) < uint32(v) {
		goto k
	}
	O = 2
	P = aN
ad:
	if uint32(v) < uint32(q) {
		goto ae
	}
	Q = q
af:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = Q
	if uint32(O) < uint32(P) {
		goto ag
	}
	aO = O
ah:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aO - Q
ai:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dV
	x = 4
	aP = e + 48
	bt = *(*int64)(unsafe.Add(a, uint32(aP)))
	if uint64(bt) < 18446743571198377984 {
		goto g
	}
	y = base.I32_wrap_i64(bt)
	E = y & -1048576
	cJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if cJ != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(E)+32))
	cK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)+8))))
	if cK == 0 {
		goto g
	}
	cL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(cL)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto g
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if cM == 1 {
		goto aj
	}
ak:
	cR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS<<2)+uint32(_consts[0])))
	m.StepsLeft = c - 1
	Fn3508(m, cR, y, cT)
	a = m.M
	c = m.StepsLeft
g:
	aa = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = aa
	if uint64(aa) < 18446743571198377984 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aa)&-1048576)))
	if g == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if aQ != e {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(x) < uint32(r) {
		goto al
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aS = cV + r
	if uint32(aS) < uint32(x) {
		goto l
	}
	S = 5
	T = aS
am:
	if uint32(x) < uint32(r) {
		goto an
	}
	U = r
ao:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = U
	if uint32(S) < uint32(T) {
		goto ap
	}
	aT = S
aq:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = aT - U
ar:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if c1&156 != 0 {
		goto as
	}
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(b)+64)))
	if bu == 0 {
		goto at
	}
	bv = bu | -498216206336
au:
	bw = bv
av:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	z = 5
	aU = e + 56
	bx = *(*int64)(unsafe.Add(a, uint32(aU)))
	if uint64(bx) < 18446743571198377984 {
		goto h
	}
	A = base.I32_wrap_i64(bx)
	F = A & -1048576
	c2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if c2 != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(F)+32))
	c3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	if c3 == 0 {
		goto h
	}
	c4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(A)>>6)&16380-192)))))
	if int32(uint32(c4)>>(uint(int32(uint32(A)>>3))%32))&1 != 0 {
		goto h
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if c5 == 1 {
		goto aw
	}
ax:
	da = *(*int32)(unsafe.Add(a, uint32(V)+4))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(db<<2)+uint32(_consts[0])))
	m.StepsLeft = c - 1
	Fn3508(m, da, A, dc)
	a = m.M
	c = m.StepsLeft
h:
	ab = *(*int64)(unsafe.Add(a, uint32(b+152)))
	*(*int64)(unsafe.Add(a, uint32(aU))) = ab
	if uint64(ab) < 18446743571198377984 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ab)&-1048576)))
	if h == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if aV != e {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(z) < uint32(s) {
		goto ay
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aX = de + s
	if uint32(aX) < uint32(z) {
		goto m
	}
	W = 6
	X = aX
az:
	if uint32(z) < uint32(s) {
		goto aA
	}
	Y = s
aB:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = Y
	if uint32(W) < uint32(X) {
		goto aC
	}
	aY = W
aD:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = aY - Y
aE:
	dk = *(*int32)(unsafe.Add(a, uint32(B)))
	aZ = dk + 16
	dX = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = dX&4294967291 | -541165879292
	H = 1
n:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dA
	m.G0 = b + 176
	a6 = H
aF:
	dI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	m.G0 = d + 48
	m.StepsLeft = c
	return a6
p:
	dG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	a6 = 0
	goto aF
j:
	dB = *(*int32)(unsafe.Add(a, uint32(l1)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8476936
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505203
	m.StepsLeft = c - 1
	Fn11038(m, l0, 3, d, 2)
	a = m.M
	c = m.StepsLeft
	goto p
r:
	am = u
	an = ad
	ao = ac
	goto A
t:
	k = l
	goto i
u:
	k = l
	goto i
v:
	k = l
	goto i
w:
	m.StepsLeft = c - 1
	Fn3537(m, j)
	a = m.M
	c = m.StepsLeft
	k = j
	goto i
x:
	if l != k {
		l = k
		goto s
	}
	goto y
z:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto p
B:
	a9 = -541165879296
	goto C
D:
	bb = -541165879295
	goto E
a:
	a0 = 48
	n = b + a0
	dn = m.G0
	i = dn - a0
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 0
	do = 45
	*(*uint8)(unsafe.Add(a, uint32(i)+40)) = uint8(do)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 0
	G = i + 32
	m.StepsLeft = c - 1
	t = Fn6851(m, l0, 25377664, 8637760, G)
	a = m.M
	c = m.StepsLeft
	if t != 0 {
		goto aG
	}
aH:
	m.G0 = i + 48
	a1 = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = t
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 152
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a2
	if t == 0 {
		goto aI
	}
	m.StepsLeft = c - 1
	ds = Fn1971(m, l0, B, b+160)
	a = m.M
	c = m.StepsLeft
	dt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	du = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a3 = du
	a4 = dt
	a5 = ds
aJ:
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3
	H = a5
	goto n
o:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	H = ap
	goto n
F:
	b3 = *(*int32)(unsafe.Add(a, uint32(at+56)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.StepsLeft = c - 1
	b7 = Fn6436(m, b6, l0, as)
	a = m.M
	c = m.StepsLeft
	if b7 == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	J = b8
	goto G
H:
	bd = -532575944704
	goto I
J:
	bf = -532575944704
	goto K
L:
	bh = -532575944704
	goto M
N:
	bj = -532575944704
	goto O
P:
	bk = base.I64_extend_i32_u(J) | -498216206336
	goto Q
R:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dM&4294967231 | -541165879232
	goto S
T:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	dO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if base.I32_wrap_i64(dN|dO) != 0 {
		goto a
	}
	dP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+132)))
	if dP<<32 != -532575944704 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K != 0 {
		goto aK
	}
aL:
	if au&2 != 0 {
		goto aM
	}
	ay = 40
aN:
	bn = *(*int64)(unsafe.Add(a, uint32(b+48+ay)))
	if bn&-4294967296 == -498216206336 {
		goto aO
	}
aP:
	m.StepsLeft = c - 1
	ci = Fn1970(m, l0, B, b+48)
	a = m.M
	c = m.StepsLeft
	H = ci
	goto n
aK:
	cb = *(*int32)(unsafe.Add(a, uint32(K)))
	aw = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cc != 25380976 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(K+40)))
	if bm&-4294967296 != -498216206336 {
		goto q
	}
	ax = base.I32_wrap_i64(bm)
	if ax == 0 {
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	if cd != 0 {
		goto a
	}
q:
	ce = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ce != av {
		goto a
	}
	goto aL
aM:
	ay = 32
	goto aN
aO:
	az = base.I32_wrap_i64(bn)
	cf = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(cf)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB == 25455664 {
		goto aQ
	}
	aG = aA
	L = aB
aR:
	if L != 25515568 {
		goto aS
	}
aT:
	ch = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = ch
aU:
	if aH != av {
		goto a
	}
	goto aP
aQ:
	aC = az
aV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	cg = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(cg)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF == 25455664 {
		aC = aD
		goto aV
	}
	aG = aE
	L = aF
	goto aR
aS:
	if L != 25515592 {
		aH = 0
		goto aU
	}
	goto aT
U:
	dR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+64)))
	if dR != 0 {
		goto a
	}
	goto V
W:
	cm = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+56)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if co != base.I32_wrap_i64(bp) {
		goto a
	}
	dS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+96)))
	if dS == 0 {
		goto X
	}
	goto a
Y:
	br = 256
	goto Z
aa:
	cv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+68))
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx+172)))
	if cw != cy {
		goto f
	}
	goto ab
aW:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto ai
k:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if cE != 1 {
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if cF != 0 {
		goto c
	}
	if aL != 0 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = e
	cH = *(*int32)(unsafe.Add(a, uint32(f)+172))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(cH) < uint32(cI) {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3388(m, f, 21)
	a = m.M
	c = m.StepsLeft
	goto c
ac:
	aM = 2
	if uint32(aM) < uint32(q) {
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+196))
	O = aM
	P = cC + q
	goto ad
ae:
	Q = v
	goto af
ag:
	aO = P
	goto ah
aX:
	m.StepsLeft = c - 1
	cG = Fn1126(m, f+160, f+188)
	a = m.M
	c = m.StepsLeft
	if cG == 0 {
		goto aW
	}
	goto aY
aj:
	cN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+68))
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+172)))
	if cO != cQ {
		goto g
	}
	goto ak
aZ:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto ar
l:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if cW != 1 {
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if cX != 0 {
		goto d
	}
	if aQ != 0 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = e
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+172))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(cZ) < uint32(c0) {
		goto d
	}
	m.StepsLeft = c - 1
	Fn3388(m, g, 21)
	a = m.M
	c = m.StepsLeft
	goto d
al:
	aR = 5
	if uint32(aR) < uint32(r) {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+196))
	S = aR
	T = cU + r
	goto am
an:
	U = x
	goto ao
ap:
	aT = T
	goto aq
a0:
	m.StepsLeft = c - 1
	cY = Fn1126(m, g+160, g+188)
	a = m.M
	c = m.StepsLeft
	if cY == 0 {
		goto aZ
	}
	goto a1
as:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	bw = dW
	goto av
at:
	bv = -532575944704
	goto au
aw:
	c6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+68))
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+172)))
	if c7 != c9 {
		goto h
	}
	goto ax
a2:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto aE
m:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if df != 1 {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if dg != 0 {
		goto e
	}
	if aV != 0 {
		goto a3
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = e
	di = *(*int32)(unsafe.Add(a, uint32(h)+172))
	dj = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(di) < uint32(dj) {
		goto e
	}
	m.StepsLeft = c - 1
	Fn3388(m, h, 21)
	a = m.M
	c = m.StepsLeft
	goto e
ay:
	aW = 6
	if uint32(aW) < uint32(s) {
		goto m
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)+196))
	W = aW
	X = dd + s
	goto az
aA:
	Y = z
	goto aB
aC:
	aY = X
	goto aD
a3:
	m.StepsLeft = c - 1
	dh = Fn1126(m, h+160, h+188)
	a = m.M
	c = m.StepsLeft
	if dh == 0 {
		goto a2
	}
	goto a4
aG:
	dp = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dY = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dZ
	dq = *(*int32)(unsafe.Add(a, uint32(n)+48))
	dr = *(*int32)(unsafe.Add(a, uint32(n)+56))
	d0 = *(*int64)(unsafe.Add(a, uint32(n)+72))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(n)+80))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = d1
	m.StepsLeft = c - 1
	Fn2035(m, t, dp, G, i+24, dq, dr, i+16, i+8)
	a = m.M
	c = m.StepsLeft
	d2 = int64(*(*uint32)(unsafe.Add(a, uint32(n)+24)))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = d2 | -541165879296
	m.StepsLeft = c - 1
	Fn1121(m, t, 9, G)
	a = m.M
	c = m.StepsLeft
	d3 = *(*int64)(unsafe.Add(a, uint32(n)+64))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = d3
	m.StepsLeft = c - 1
	Fn1121(m, t, 10, G)
	a = m.M
	c = m.StepsLeft
	goto aH
aI:
	a3 = a2
	a4 = a1
	a5 = 0
	goto aJ
}
func Fn1500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var Q uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b3, c, A, aB, b4, b5, b6, b7, b8, j, aC, b9, aD, ca, cb, cc int32
	var cd, ce, cf, e, R, cg, aE, ch, aF, aG, ci, cj, aH, aI, ck, cl int32
	var l, h, cm, cn, co, aJ, cp, cq, cr, cs, k, ct, S, cu, aK, T int32
	var aL, cv, aM, cw, aN, aO, cx, cy, cz, cA, n, d, B, o, i, aP int32
	var cB, cC, aQ, aR, cD, cE, aS, aT, cF, cG, cH, C, cI, aU, cJ, cK int32
	var aV, aW, cL, cM, aX, p, cN, q, cO, f, aY, aZ, cP, cQ, U, D int32
	var a0, cR, a1, a2, E, cS, a3, a4, a5, a6, V, W, X, Y, Z, cT int32
	var aa, F, cU, ab, ac, a7, cV, cW, r, cX, g, a8, a9, cY, cZ, ad int32
	var G, ba, c0, bb, bc, H, c1, bd, be, bf, bg, ae, af, ag, ah, ai int32
	var c2, aj, I, c3, ak, al, bh, s, J, c4, c5, bi, bj, bk, c6, bl int32
	var c7, c8, bm, c9, da, bn, db, dc, dd, de, am, df, dg, bo, dh, bp int32
	var di, bq, br, dj, dk, bs, dl, dm, bt, dn, do, dp, dq, an, dr, ds int32
	var bu, dt int32
	var w, du, u, K, L, N, x, bv, dv, bw, bx, ao, by, bz, dw, dx int64
	var bA, bB, ap, bC, bD, t, bE, dy, bF, bG, bH, dz, aq, bI, bJ, bK int64
	var bL, bM, bN, y, bO, bP, ar, bQ, bR, dA, dB, bS, bT, as, bU, bV int64
	var O, v, bW int64
	var at, bX, bY, bZ, dC, P, au, av, aw, b0, ax, b1, ay, b2, z, az float64
	var aA float64
	_, _, _, _, _, _ = cU, c3, df, dh, dr, dt
	b3 = m.G0
	c = b3 - 80
	m.G0 = c
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if w&-4294967296 != -498216206336 {
		u = w
		goto d
	}
	A = base.I32_wrap_i64(w)
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b5 == 25361976 {
		goto u
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	if b6&48 != 0 {
		u = w
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if b8 != 25437567 {
		u = w
		goto d
	}
	j = A
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	if b9&48 != 0 {
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if ca != 25437567 {
		goto x
	}
	cb = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+672))
	cd = *(*int32)(unsafe.Add(a, uint32(aC)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if cc == ce {
		goto y
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+9)))
	if cf != 0 {
		l = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if e == 0 {
		l = e
		goto b
	}
	R = e & -1048576
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if cg != 0 {
		l = e
		goto b
	}
	aE = R - -64
	ch = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE+int32(uint32(e)>>6)&16380-256)))))
	aF = int32(uint32(e) >> 3)
	if int32(uint32(ch)>>(uint(aF)%32))&1 != 0 {
		l = e
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(R)+32))
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)+8))))
	if ci != 0 {
		goto z
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if cj == 1 {
		l = e
		goto b
	}
	aH = 1
	aI = aF&131071 + aH
	ck = 0
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE+int32(uint32(aI)>>3)&32764-256)))))
	if int32(uint32(cl)>>(uint(aI)%32))&aH == ck {
		l = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
	l = e
b:
	h = l
c:
	if h != 0 {
		goto A
	}
B:
	if h == 0 {
		goto C
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if co == 25361976 {
		S = h
		goto m
	}
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = du
d:
	if 18446743528248705024 <= uint64(u) {
		goto D
	}
	aJ = 0
E:
	switch aJ {
	case 0, 2:
		k = 8463970
		goto a
	default:
	case 4:
		goto F
	case 6:
		goto G
	case 8:
		goto H
	case 10:
		goto I
	case 12:
		goto J
	case 13:
		goto K
	case 14:
		goto L
	case 15:
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
n:
	di = m.G1
	bq = 40
	*(*int32)(unsafe.Add(a, uint32(di+bq))) = bp
	br = 8530192
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj+bq)))
	m.StepsLeft = b - 1
	bs = Fn927(m, dk)
	a = m.M
	b = m.StepsLeft
	dl = *(*int32)(unsafe.Add(a, _consts[2]))
	if dl < 0 {
		goto N
	}
	m.StepsLeft = b - 1
	dm = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bt = dm
O:
	dn = *(*int32)(unsafe.Add(a, _consts[3]))
	do = *(*int32)(unsafe.Add(a, _consts[4]))
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if dp == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	dq = Fn1018(m, br)
	a = m.M
	b = m.StepsLeft
	an = 25925896
	m.StepsLeft = b - 1
	dr = Fn985(m, br, dq, 1, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, an)
	a = m.M
	b = m.StepsLeft
P:
	m.StepsLeft = b - 1
	ds = Fn1018(m, bs)
	a = m.M
	b = m.StepsLeft
	bu = 25925896
	m.StepsLeft = b - 1
	dt = Fn985(m, bs, ds, 1, bu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = do
	*(*int32)(unsafe.Add(a, _consts[3])) = dn
	if base.B2i32(bt == 0) == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bl = 8530256
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+40)))
	m.StepsLeft = b - 1
	bm = Fn927(m, c8)
	a = m.M
	b = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, _consts[2]))
	if c9 < 0 {
		goto S
	}
	m.StepsLeft = b - 1
	da = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bn = da
T:
	db = *(*int32)(unsafe.Add(a, _consts[3]))
	dc = *(*int32)(unsafe.Add(a, _consts[4]))
	dd = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if dd == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	de = Fn1018(m, bl)
	a = m.M
	b = m.StepsLeft
	am = 25925896
	m.StepsLeft = b - 1
	df = Fn985(m, bl, de, 1, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, am)
	a = m.M
	b = m.StepsLeft
U:
	m.StepsLeft = b - 1
	dg = Fn1018(m, bm)
	a = m.M
	b = m.StepsLeft
	bo = 25925896
	m.StepsLeft = b - 1
	dh = Fn985(m, bm, dg, 1, bo)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bo)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = dc
	*(*int32)(unsafe.Add(a, _consts[3])) = db
	if base.B2i32(bn == 0) == 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
X:
	c6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c6+40))) = a8
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj
	m.G0 = c + 80
	m.StepsLeft = b
	return bi
m:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0 + 12
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cu
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = S
	aK = 16
	at = *(*float64)(unsafe.Add(a, uint32(S+aK)))
	if l1 != 0 {
		goto Y
	}
	T = 8637704
Z:
	K = *(*int64)(unsafe.Add(a, uint32(T)))
	if uint64(K) <= 18446743536838639615 {
		goto aa
	}
	aL = 0
	m.StepsLeft = b - 1
	cv = Fn1672(m, l0, T, c+48)
	a = m.M
	b = m.StepsLeft
	if cv == aL {
		J = aL
		goto e
	}
ab:
	if uint32(l1) <= 1 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if uint64(L) <= 18446743536838639615 {
		goto ac
	}
	aM = 0
	m.StepsLeft = b - 1
	cw = Fn1672(m, l0, l2+24, c+40)
	a = m.M
	b = m.StepsLeft
	if cw == aM {
		J = aM
		goto e
	}
ad:
	if l1 == 2 {
		goto f
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	if uint64(N) <= 18446743536838639615 {
		goto ae
	}
	aN = 0
	aO = 32
	m.StepsLeft = b - 1
	cx = Fn1672(m, l0, l2+aO, c+aO)
	a = m.M
	b = m.StepsLeft
	if cx == aN {
		J = aN
		goto e
	}
f:
	if base.F64_ne(at, at) != 0 {
		goto af
	}
	x = base.I64_trunc_sat_f64_s(at)
	cy = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	n = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	d = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if d == 0 {
		goto ag
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
	o = *(*int32)(unsafe.Add(a, uint32(n)+788))
	if o == 0 {
		goto ah
	}
	aS = B + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if aT == 0 {
		goto ai
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	cH = Fn1015(m, cF, cG)
	a = m.M
	b = m.StepsLeft
	if cH != 0 {
		goto aj
	}
	aV = aS
ak:
	aW = aV - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
g:
	cL = *(*int32)(unsafe.Add(a, uint32(n)+788))
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = cM - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX == 0 {
		goto al
	}
am:
	p = cL
an:
	if p != 0 {
		goto ao
	}
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	aY = Fn1044(m, f)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto ap
	}
	aZ = f + 24
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if cP != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 658
	dx = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dx
	bA = 1000
	bB = base.I64_div_s(x, bA)
	ap = (x-bB*bA)>>63 + bB
	if ap < -8640000000000 {
		goto as
	}
	bC = ap
at:
	if 8640000000000 < ap {
		goto au
	}
	bD = bC
av:
	m.StepsLeft = b - 1
	cQ = Fn6465(m, aZ, f+112, bD, c+8)
	a = m.M
	b = m.StepsLeft
	U = 0
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = D & 128
	cR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a1 = D & 15
	if a1 == U {
		W = U
		X = U
		goto h
	}
	a2 = m.G1
	E = a2 + 52
	cS = *(*int32)(unsafe.Add(a, uint32(E)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cS != a3&1073741823 {
		ab = 63
		goto i
	}
	if D&3 != 1 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if a4 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a4 - 1
	ac = 0
aw:
	if ac != 0 {
		bp = ac
		goto n
	}
	a7 = cQ
ax:
	t = base.I64_extend_i32_s(a7) + x
	if uint32(l1) <= 1 {
		goto ay
	}
	if l1 != 2 {
		goto az
	}
	dz = base.I64_rem_s(t, int64(1000))
	aq = dz
aA:
	P = base.F64_convert_i32_s(base.I32_wrap_i64(aq) + base.I32_wrap_i64(aq>>63)&1000)
aB:
	bI = 86400000
	bJ = base.I64_div_s(t, bI)
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(P)&9223372036854775807) {
		z = math.Float64frombits(uint64(0x7ff8000000000000))
		goto j
	}
	au = *(*float64)(unsafe.Add(a, uint32(c)+48))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(au)&9223372036854775807) {
		z = math.Float64frombits(uint64(0x7ff8000000000000))
		goto j
	}
	av = *(*float64)(unsafe.Add(a, uint32(c)+40))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(av)&9223372036854775807) {
		z = math.Float64frombits(uint64(0x7ff8000000000000))
		goto j
	}
	aw = float64(0)
	if base.F64_eq(P, aw) != 0 {
		goto aC
	}
	b0 = base.F64_add(base.F64_trunc(P), aw)
aD:
	bK = 3600000
	bL = base.I64_div_s(t, bK)
	bM = 63
	bN = base.I64_rem_s((t-bL*bK)>>(uint(bM)%64)+bL, int64(24))
	ax = float64(0)
	if base.F64_eq(au, ax) != 0 {
		goto aE
	}
	b1 = base.F64_mul(base.F64_add(base.F64_trunc(au), ax), float64(60000))
aF:
	ay = float64(0)
	if base.F64_eq(av, ay) != 0 {
		goto aG
	}
	b2 = base.F64_mul(base.F64_add(base.F64_trunc(av), ay), float64(1000))
aH:
	z = base.F64_add(b0, base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64(bN>>(uint(bM)%64))&24+base.I32_wrap_i64(bN)), float64(3.6e+06)), b1), b2))
j:
	if uint64(base.I64_reinterpret_f64(z)&9223372036854775807) < 9218868437227405312 {
		goto aI
	}
	az = math.Float64frombits(uint64(0x7ff8000000000000))
aJ:
	if base.F64_lt(base.F64_abs(az), float64(8.6400000864e+15)) != 0 {
		goto aK
	}
	O = int64(-9223372036854775807 - 1)
aL:
	s = *(*int32)(unsafe.Add(a, uint32(c)+68))
	v = -523986010112
	*(*int64)(unsafe.Add(a, uint32(s+72))) = v
	*(*int64)(unsafe.Add(a, uint32(s - -64))) = v
	*(*int64)(unsafe.Add(a, uint32(s+56))) = v
	*(*int64)(unsafe.Add(a, uint32(s+48))) = v
	*(*int64)(unsafe.Add(a, uint32(s+40))) = v
	*(*int64)(unsafe.Add(a, uint32(s+32))) = v
	bW = O >> 63
	if 8640000000000000 < uint64(O^bW-bW) {
		goto aM
	}
	aA = base.F64_convert_i64_s(O)
aN:
	*(*float64)(unsafe.Add(a, uint32(s+16))) = aA
	*(*float64)(unsafe.Add(a, uint32(l2))) = aA
aO:
	J = 1
e:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bi = J
	bj = c4
	bk = c5
	goto p
r:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 60
	bi = 0
	bj = ct
	bk = l0 + 12
	goto p
u:
	S = A
	goto m
w:
	h = j
	goto c
x:
	h = j
	goto c
y:
	h = j
	goto c
z:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	h = e
	goto c
A:
	if j != h {
		j = h
		goto v
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto r
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8444929
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c+16, 2)
	a = m.M
	b = m.StepsLeft
	goto r
H:
	k = 8477382
	goto a
I:
	k = 8534366
	goto a
J:
	cp = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	k = cs
	goto a
K:
	k = 8411591
	goto a
M:
	k = 8479425
	goto a
L:
	k = 8493787
	goto a
F:
	k = 8480040
	goto a
G:
	k = 8529440
	goto a
D:
	aJ = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto E
Y:
	T = l2 + aK
	goto Z
aa:
	if uint64(K) < 18446743528248705024 {
		goto aP
	}
	bX = base.F64_convert_i32_s(base.I32_wrap_i64(K))
aQ:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bX
	goto ab
aP:
	bX = base.F64_reinterpret_i64(K)
	goto aQ
ac:
	if uint64(L) < 18446743528248705024 {
		goto aR
	}
	bY = base.F64_convert_i32_s(base.I32_wrap_i64(L))
aS:
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bY
	goto ad
aR:
	bY = base.F64_reinterpret_i64(L)
	goto aS
ae:
	if uint64(N) < 18446743528248705024 {
		goto aT
	}
	bZ = base.F64_convert_i32_s(base.I32_wrap_i64(N))
aU:
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = bZ
	goto f
aT:
	bZ = base.F64_reinterpret_i64(N)
	goto aU
af:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	goto aO
az:
	dC = *(*float64)(unsafe.Add(a, uint32(c)+32))
	P = dC
	goto aB
ap:
	cV = m.G1
	*(*int32)(unsafe.Add(a, uint32(cV+40))) = aY
	goto o
ag:
	p = 0
	goto an
ai:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8603486
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	i = Fn1061(m, 160)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 86400
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 3
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(i)+132)) = bv
	dv = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(i)+140)) = dv
	cB = int32(*(*uint16)(unsafe.Add(a, _consts[9])))
	*(*uint16)(unsafe.Add(a, uint32(i)+148)) = uint16(cB)
	*(*int64)(unsafe.Add(a, uint32(i)+152)) = bv
	m.StepsLeft = b - 1
	Fn6460(m, i)
	a = m.M
	b = m.StepsLeft
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = cC - aP
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ == 0 {
		goto aW
	}
aX:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+788))
	*(*int32)(unsafe.Add(a, uint32(n)+788)) = i
	if aR == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	cD = Fn6462(m, aR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cD)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(n)+788))
	if cE != 0 {
		goto g
	}
aY:
	m.StepsLeft = b - 1
	Fn6691(m, 8469150)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(n)+788)) = 0
	goto aY
aW:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto aX
aj:
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 3
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	*(*int32)(unsafe.Add(a, uint32(o)+128)) = d
	if C == 0 {
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(C)))
	aU = cI - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = aU
	if aU != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
s:
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cJ + 1
	m.StepsLeft = b - 1
	Fn6460(m, o)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = cK
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto am
ao:
	cN = m.G0
	q = cN - 32
	m.G0 = q
	bw = 1000
	bx = base.I64_div_s(x, bw)
	ao = (x-bx*bw)>>63 + bx
	if ao < -8640000000000 {
		goto aZ
	}
	by = ao
a0:
	if 8640000000000 < ao {
		goto a1
	}
	bz = by
a2:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 658
	dw = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dw
	m.StepsLeft = b - 1
	cO = Fn6465(m, p, p+88, bz, q+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + 32
	a7 = cO
	goto ax
aZ:
	by = -8639999913600
	goto a0
a1:
	bz = 8640000000000
	goto a2
aq:
	m.StepsLeft = b - 1
	Fn6461(m, aZ)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	bC = -8639999913600
	goto at
au:
	bD = 8640000000000
	goto av
i:
	ac = ab
	goto aw
h:
	Y = f + 4
a3:
	Q++
	if Q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	cT = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(Y))), base.Ui32(Z), base.Ui32(W)))
	if Z != cT {
		goto a3
	}
	aa = 0
	if base.B2i32(a1 == aa)|base.B2i32(a0 == aa) == aa {
		goto a4
	}
a5:
	F = 0
	if base.B2i32(cR == F)&base.B2i32(F <= Z) != 0 {
		ab = F
		goto i
	}
	cU = base.AtomicNotify(m, Y, int32(0), int32(1))
	ab = F
	goto i
q:
	if a0 != 0 {
		goto a6
	}
a7:
	a5 = a3 << 1 & (D << 29) >> 31 & 2147483647
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(a6))) = V
	if V == a2+124 {
		W = a5
		X = E
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(V-4))) = a6
	W = a5
	X = E
	goto h
a6:
	*(*int32)(unsafe.Add(a, uint32(E)+80)) = f + 16
	goto a7
a4:
	*(*int32)(unsafe.Add(a, uint32(X)+80)) = 0
	goto a5
ay:
	bE = 1000
	dy = base.I64_div_s(t, bE)
	bF = base.I64_rem_s(t, bE)
	bG = 63
	bH = base.I64_rem_s(dy+bF>>(uint(bG)%64), int64(60))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_s(base.I32_wrap_i64(bH>>(uint(bG)%64))&60 + base.I32_wrap_i64(bH))
	aq = bF
	goto aA
aC:
	b0 = aw
	goto aD
aE:
	b1 = ax
	goto aF
aG:
	b2 = ay
	goto aH
aI:
	az = base.F64_add(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64((t-bJ*bI)>>63+bJ)), float64(8.64e+07)), z)
	goto aJ
aK:
	y = base.I64_trunc_sat_f64_s(az)
	if p != 0 {
		goto a8
	}
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	a8 = Fn1044(m, g)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto X
	}
	a9 = g + 24
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if cY != 0 {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 657
	dB = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c))) = dB
	bS = 1000
	bT = base.I64_div_s(y, bS)
	as = (y-bT*bS)>>63 + bT
	if as < -8640000000000 {
		goto bb
	}
	bU = as
bc:
	if 8640000000000 < as {
		goto bd
	}
	bV = bU
be:
	m.StepsLeft = b - 1
	cZ = Fn6465(m, a9, g+72, bV, c)
	a = m.M
	b = m.StepsLeft
	ad = 0
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = G & 128
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bb = G & 15
	if bb == ad {
		af = ad
		ag = ad
		goto k
	}
	bc = m.G1
	H = bc + 52
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c1 != bd&1073741823 {
		ak = 63
		goto l
	}
	if G&3 != 1 {
		goto t
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if be == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = be - 1
	al = 0
bf:
	if al != 0 {
		bp = al
		goto n
	}
	bh = cZ
bg:
	O = y - base.I64_extend_i32_s(bh)
	goto aL
a8:
	cW = m.G0
	r = cW - 32
	m.G0 = r
	bO = 1000
	bP = base.I64_div_s(y, bO)
	ar = (y-bP*bO)>>63 + bP
	if ar < -8640000000000 {
		goto bh
	}
	bQ = ar
bi:
	if 8640000000000 < ar {
		goto bj
	}
	bR = bQ
bk:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 657
	dA = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dA
	m.StepsLeft = b - 1
	cX = Fn6465(m, p, p+48, bR, r+16)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + 32
	bh = cX
	goto bg
bh:
	bQ = -8639999913600
	goto bi
bj:
	bR = 8640000000000
	goto bk
a9:
	m.StepsLeft = b - 1
	Fn6461(m, a9)
	a = m.M
	b = m.StepsLeft
	goto ba
bb:
	bU = -8639999913600
	goto bc
bd:
	bV = 8640000000000
	goto be
l:
	al = ak
	goto bf
k:
	ah = g + 4
bl:
	Q++
	if Q&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	c2 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ah))), base.Ui32(ai), base.Ui32(af)))
	if ai != c2 {
		goto bl
	}
	aj = 0
	if base.B2i32(bb == aj)|base.B2i32(ba == aj) == aj {
		goto bm
	}
bn:
	I = 0
	if base.B2i32(c0 == I)&base.B2i32(I <= ai) != 0 {
		ak = I
		goto l
	}
	c3 = base.AtomicNotify(m, ah, int32(0), int32(1))
	ak = I
	goto l
t:
	if ba != 0 {
		goto bo
	}
bp:
	bf = bd << 1 & (G << 29) >> 31 & 2147483647
	bg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ae
	if ae == bc+124 {
		af = bf
		ag = H
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ae-4))) = bg
	af = bf
	ag = H
	goto k
bo:
	*(*int32)(unsafe.Add(a, uint32(H)+80)) = g + 16
	goto bp
bm:
	*(*int32)(unsafe.Add(a, uint32(ag)+80)) = 0
	goto bn
aM:
	aA = math.Float64frombits(uint64(0x7ff8000000000000))
	goto aN
S:
	bn = 0
	goto T
V:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto W
N:
	bt = 0
	goto O
Q:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto R
}
func Fn2356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var az, b, D, n, aA, o, aB, s, aC, aD, aE, E, t, F, G, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, H, I, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, J, K, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, L, N, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, O, P, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, Q, R, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, r, bR, q, u, d, bS, bT, bU, S, T, bV, bW, bX int32
	var bY, bZ, U, b0, b1, b2, v, e, b3, b4, b5, V, W, b6, b7, b8 int32
	var b9, ca, X, cb, cc, cd, w, f, ce, cf, cg, Y, Z, ch, ci, cj int32
	var ck, cl, aa, cm, cn, co, x, g, cp, cq, cr, ab, ac, cs, ct, cu int32
	var cv, cw, ad, cx, cy, cz, y, h, cA, cB, cC, ae, af, cD, cE, cF int32
	var cG, cH, ag, cI, cJ, cK, z, i, cL, cM, cN, ah, ai, cO, cP, cQ int32
	var cR, cS, aj, cT, cU, cV, A, j, cW, cX, cY, ak, al, cZ, c0, c1 int32
	var c2, c3, am, c4, c5, c6, B, k, c7, c8, c9, an, ao, da, db, dc int32
	var dd, de, ap, df, dg, dh, C, l, di, dj, dk, aq, ar, dl, dm, dn int32
	var do, dp, as, dq, dr, p, ds, dt int32
	var du, at, dv, au, dw, av, dx, aw, dy, ax, dz, ay, dA, dB, dC, dD int64
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aJ, aW, a9, bm, bz, bM, bZ, ca, cl, cw, cH, cS, c3, de, dp
	az = m.G0
	b = az - 80
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	n = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[10])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	o = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[11])))
	du = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	at = du | -485331304448
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	aB = *(*int32)(unsafe.Add(a, uint32(n)+2532))
	s = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 40 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	aE = 85
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358768
	E = 56
	t = l0 + E
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	F = b + 32
	G = b + 36
	m.StepsLeft = c - 1
	aF = Fn7000(m, l0, l1, F, b+E, G)
	a = m.M
	c = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	if aF != 0 {
		goto b
	}
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	p = 0
a:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt
	m.G0 = b + 80
	m.StepsLeft = c
	return p
d:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	dv = int64(*(*uint32)(unsafe.Add(a, uint32(o)+4)))
	au = dv | -485331304448
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	aO = *(*int32)(unsafe.Add(a, uint32(n)+2536))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 40 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	aR = 85
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	H = b + 32
	I = b + 36
	m.StepsLeft = c - 1
	aS = Fn7000(m, l0, l1, H, b+56, I)
	a = m.M
	c = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	if aS != 0 {
		goto e
	}
f:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	p = 0
	goto a
b:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aI == 0 {
		goto d
	}
	m.StepsLeft = c - 1
	aJ = Fn1070(m, G, l0, l1, F)
	a = m.M
	c = m.StepsLeft
	goto c
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	dw = int64(*(*uint32)(unsafe.Add(a, uint32(o)+8)))
	av = dw | -485331304448
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+2540))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 40 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	a4 = 85
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	J = b + 32
	K = b + 36
	m.StepsLeft = c - 1
	a5 = Fn7000(m, l0, l1, J, b+56, K)
	a = m.M
	c = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	if a5 != 0 {
		goto h
	}
i:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	p = 0
	goto a
e:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aV == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	aW = Fn1070(m, I, l0, l1, H)
	a = m.M
	c = m.StepsLeft
	goto f
j:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	dx = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	aw = dx | -485331304448
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	be = *(*int32)(unsafe.Add(a, uint32(n)+2544))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 40 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	bh = 85
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	L = b + 32
	N = b + 36
	m.StepsLeft = c - 1
	bi = Fn7000(m, l0, l1, L, b+56, N)
	a = m.M
	c = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	if bi != 0 {
		goto k
	}
l:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	p = 0
	goto a
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a8 == 0 {
		goto j
	}
	m.StepsLeft = c - 1
	a9 = Fn1070(m, K, l0, l1, J)
	a = m.M
	c = m.StepsLeft
	goto i
m:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	dy = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	ax = dy | -485331304448
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	br = *(*int32)(unsafe.Add(a, uint32(n)+2548))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 40 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	bu = 85
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt
	O = b + 32
	P = b + 36
	m.StepsLeft = c - 1
	bv = Fn7000(m, l0, l1, O, b+56, P)
	a = m.M
	c = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	if bv != 0 {
		goto n
	}
o:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	p = 0
	goto a
k:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bl == 0 {
		goto m
	}
	m.StepsLeft = c - 1
	bm = Fn1070(m, N, l0, l1, L)
	a = m.M
	c = m.StepsLeft
	goto l
p:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	dz = int64(*(*uint32)(unsafe.Add(a, uint32(o)+20)))
	ay = dz | -485331304448
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	bE = *(*int32)(unsafe.Add(a, uint32(n)+2552))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 40 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	bH = 85
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(bH)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bG
	Q = b + 32
	R = b + 36
	m.StepsLeft = c - 1
	bI = Fn7000(m, l0, l1, Q, b+56, R)
	a = m.M
	c = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	if bI != 0 {
		goto q
	}
r:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	p = 0
	goto a
n:
	by = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if by == 0 {
		goto p
	}
	m.StepsLeft = c - 1
	bz = Fn1070(m, P, l0, l1, O)
	a = m.M
	c = m.StepsLeft
	goto o
s:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	dA = int64(*(*uint32)(unsafe.Add(a, uint32(o)+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dA | -485331304448
	r = 0
	bR = *(*int32)(unsafe.Add(a, uint32(n)+2556))
	q = b + 16
	u = m.G0
	d = u + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bR
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 48
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = u + -56
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = -1
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dB = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = u + -40 | 4
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 0
	bU = 85
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = dB
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bT
	S = u + -48
	T = u + -44
	m.StepsLeft = c - 1
	bV = Fn7000(m, l0, l1, S, u+-24, T)
	a = m.M
	c = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	if bV != 0 {
		goto t
	}
u:
	U = 0
v:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	m.G0 = d - -64
	if U == 0 {
		p = r
		goto a
	}
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(o)+28)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dC | -485331304448
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+2560))
	v = m.G0
	e = v + -64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 48
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = v + -56
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = -1
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dD = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = v + -40 | 4
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = 0
	b5 = 85
	*(*uint16)(unsafe.Add(a, uint32(e)+40)) = uint16(b5)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = dD
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = b4
	V = v + -48
	W = v + -44
	m.StepsLeft = c - 1
	b6 = Fn7000(m, l0, l1, V, v+-24, W)
	a = m.M
	c = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	if b6 != 0 {
		goto w
	}
x:
	X = 0
y:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	m.G0 = e - -64
	if X == 0 {
		p = r
		goto a
	}
	dE = int64(*(*uint32)(unsafe.Add(a, uint32(o)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dE | -485331304448
	cd = *(*int32)(unsafe.Add(a, uint32(n)+2564))
	w = m.G0
	f = w + -64
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cd
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0 + 48
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = w + -56
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = -1
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dF = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = w + -40 | 4
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = 0
	cg = 85
	*(*uint16)(unsafe.Add(a, uint32(f)+40)) = uint16(cg)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = dF
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = cf
	Y = w + -48
	Z = w + -44
	m.StepsLeft = c - 1
	ch = Fn7000(m, l0, l1, Y, w+-24, Z)
	a = m.M
	c = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	if ch != 0 {
		goto z
	}
A:
	aa = 0
B:
	cm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	m.G0 = f - -64
	if aa == 0 {
		p = r
		goto a
	}
	dG = int64(*(*uint32)(unsafe.Add(a, uint32(o)+36)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dG | -485331304448
	co = *(*int32)(unsafe.Add(a, uint32(n)+2568))
	x = m.G0
	g = x + -64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = co
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l0 + 48
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = x + -56
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = -1
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dH = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = x + -40 | 4
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = 0
	cr = 85
	*(*uint16)(unsafe.Add(a, uint32(g)+40)) = uint16(cr)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = dH
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = cq
	ab = x + -48
	ac = x + -44
	m.StepsLeft = c - 1
	cs = Fn7000(m, l0, l1, ab, x+-24, ac)
	a = m.M
	c = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	if cs != 0 {
		goto C
	}
D:
	ad = 0
E:
	cx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	m.G0 = g - -64
	if ad == 0 {
		p = r
		goto a
	}
	dI = int64(*(*uint32)(unsafe.Add(a, uint32(o)+40)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dI | -485331304448
	cz = *(*int32)(unsafe.Add(a, uint32(n)+2572))
	y = m.G0
	h = y + -64
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cz
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l0 + 48
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = y + -56
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = -1
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dJ = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = y + -40 | 4
	*(*int64)(unsafe.Add(a, uint32(h)+44)) = 0
	cC = 85
	*(*uint16)(unsafe.Add(a, uint32(h)+40)) = uint16(cC)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = dJ
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = cB
	ae = y + -48
	af = y + -44
	m.StepsLeft = c - 1
	cD = Fn7000(m, l0, l1, ae, y+-24, af)
	a = m.M
	c = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	if cD != 0 {
		goto F
	}
G:
	ag = 0
H:
	cI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	m.G0 = h - -64
	if ag == 0 {
		p = r
		goto a
	}
	dK = int64(*(*uint32)(unsafe.Add(a, uint32(o)+44)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dK | -485331304448
	cK = *(*int32)(unsafe.Add(a, uint32(n)+2576))
	z = m.G0
	i = z + -64
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l0 + 48
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = z + -56
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = -1
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dL = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = z + -40 | 4
	*(*int64)(unsafe.Add(a, uint32(i)+44)) = 0
	cN = 85
	*(*uint16)(unsafe.Add(a, uint32(i)+40)) = uint16(cN)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = dL
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = cM
	ah = z + -48
	ai = z + -44
	m.StepsLeft = c - 1
	cO = Fn7000(m, l0, l1, ah, z+-24, ai)
	a = m.M
	c = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	if cO != 0 {
		goto I
	}
J:
	aj = 0
K:
	cT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	m.G0 = i - -64
	if aj == 0 {
		p = r
		goto a
	}
	dM = int64(*(*uint32)(unsafe.Add(a, uint32(o)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dM | -485331304448
	cV = *(*int32)(unsafe.Add(a, uint32(n)+2580))
	A = m.G0
	j = A + -64
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cV
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l0 + 48
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = A + -56
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = -1
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dN = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = A + -40 | 4
	*(*int64)(unsafe.Add(a, uint32(j)+44)) = 0
	cY = 85
	*(*uint16)(unsafe.Add(a, uint32(j)+40)) = uint16(cY)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = dN
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = cX
	ak = A + -48
	al = A + -44
	m.StepsLeft = c - 1
	cZ = Fn7000(m, l0, l1, ak, A+-24, al)
	a = m.M
	c = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	if cZ != 0 {
		goto L
	}
M:
	am = 0
N:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5
	m.G0 = j - -64
	if am == 0 {
		p = r
		goto a
	}
	dO = int64(*(*uint32)(unsafe.Add(a, uint32(o)+52)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dO | -485331304448
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+2584))
	B = m.G0
	k = B + -64
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c6
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l0 + 48
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = B + -56
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = -1
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dP = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = B + -40 | 4
	*(*int64)(unsafe.Add(a, uint32(k)+44)) = 0
	c9 = 85
	*(*uint16)(unsafe.Add(a, uint32(k)+40)) = uint16(c9)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = dP
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = c8
	an = B + -48
	ao = B + -44
	m.StepsLeft = c - 1
	da = Fn7000(m, l0, l1, an, B+-24, ao)
	a = m.M
	c = m.StepsLeft
	db = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	if da != 0 {
		goto O
	}
P:
	ap = 0
Q:
	df = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	m.G0 = k - -64
	if ap == 0 {
		p = r
		goto a
	}
	dQ = int64(*(*uint32)(unsafe.Add(a, uint32(o)+56)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dQ | -485331304448
	dh = *(*int32)(unsafe.Add(a, uint32(n)+2588))
	C = m.G0
	l = C + -64
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = dh
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l0 + 48
	di = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = C + -56
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = -1
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dR = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = C + -40 | 4
	*(*int64)(unsafe.Add(a, uint32(l)+44)) = 0
	dk = 85
	*(*uint16)(unsafe.Add(a, uint32(l)+40)) = uint16(dk)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = dR
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = dj
	aq = C + -48
	ar = C + -44
	m.StepsLeft = c - 1
	dl = Fn7000(m, l0, l1, aq, C+-24, ar)
	a = m.M
	c = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(l)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	if dl != 0 {
		goto R
	}
S:
	as = 0
T:
	dq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr
	m.G0 = l - -64
	p = as
	goto a
q:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bL == 0 {
		goto s
	}
	m.StepsLeft = c - 1
	bM = Fn1070(m, R, l0, l1, Q)
	a = m.M
	c = m.StepsLeft
	goto r
t:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bY == 0 {
		U = 1
		goto v
	}
	m.StepsLeft = c - 1
	bZ = Fn1070(m, T, l0, l1, S)
	a = m.M
	c = m.StepsLeft
	goto u
w:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if b9 == 0 {
		X = 1
		goto y
	}
	m.StepsLeft = c - 1
	ca = Fn1070(m, W, l0, l1, V)
	a = m.M
	c = m.StepsLeft
	goto x
z:
	ck = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ck == 0 {
		aa = 1
		goto B
	}
	m.StepsLeft = c - 1
	cl = Fn1070(m, Z, l0, l1, Y)
	a = m.M
	c = m.StepsLeft
	goto A
C:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if cv == 0 {
		ad = 1
		goto E
	}
	m.StepsLeft = c - 1
	cw = Fn1070(m, ac, l0, l1, ab)
	a = m.M
	c = m.StepsLeft
	goto D
F:
	cG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cG == 0 {
		ag = 1
		goto H
	}
	m.StepsLeft = c - 1
	cH = Fn1070(m, af, l0, l1, ae)
	a = m.M
	c = m.StepsLeft
	goto G
I:
	cR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if cR == 0 {
		aj = 1
		goto K
	}
	m.StepsLeft = c - 1
	cS = Fn1070(m, ai, l0, l1, ah)
	a = m.M
	c = m.StepsLeft
	goto J
L:
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if c2 == 0 {
		am = 1
		goto N
	}
	m.StepsLeft = c - 1
	c3 = Fn1070(m, al, l0, l1, ak)
	a = m.M
	c = m.StepsLeft
	goto M
O:
	dd = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if dd == 0 {
		ap = 1
		goto Q
	}
	m.StepsLeft = c - 1
	de = Fn1070(m, ao, l0, l1, an)
	a = m.M
	c = m.StepsLeft
	goto P
R:
	do = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if do == 0 {
		as = 1
		goto T
	}
	m.StepsLeft = c - 1
	dp = Fn1070(m, ar, l0, l1, aq)
	a = m.M
	c = m.StepsLeft
	goto S
}
func Fn2449(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bF, d, bG, c, g, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, H, aj int32
	var b6, e, f, j, b7, b8, n, R, b9, S, ca, T, ak, U, V, al int32
	var cb, am, an, ao, ap, aq, ar, as, q, r, at, cc, au, cd, av, ce int32
	var aw, cf, I, cg, ch, ci, cj, ax, ay, az, ck, cl, cm, aA, cn, aB int32
	var co, aC, cp, aD, cq, l, cr, cs, aE, aF, aG, aH, J, i, ct, C int32
	var cu, aI, cv, cw, aJ, cx, aK, cy, aL, z, cz, cA, cB, cC, cD, A int32
	var cE, cF, aM, cG, aN, cH, aO, cI, aP, aQ, cJ, W, X, cK, cL, cM int32
	var s, cN, cO, cP, cQ, aR, cR, cS, aS, aT, cT, aU, aV, cU, Y, Z int32
	var cV, cW, cX, w, cY, cZ, c0, c1, aW, D, aX, c2, aY, x, aZ, aa int32
	var a0, v, c3, c4, c5, a1, c6, K, a2, a3, a4, B, a5, o, c7, ab int32
	var a6, c8, c9, da, db, L, ac, dc, dd, de, a7, a8, N, df, dg, a9 int32
	var dh, ba, di, bb, dj, bc, h, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var O, bd, E, k, be, dJ, p, ad, dK, ae, dL, af, bf, ag, ah, bg int32
	var dM, bh, bi, bj, bk, bl, bm, bn, t, u, bo, dN, bp, dO, bq, dP int32
	var br, dQ, P, dR, dS, dT, dU, bs, bt, bu, dV, dW, dX, bv, dY, bw int32
	var dZ, bx, d0, F, d1, d2, by, d3, bz, d4, bA, d5, d6, d7, d8, bB int32
	var d9, ea, bC, Q, y, bD, ai, eb, ec int32
	var bE, G int64
	_, _ = cu, cz
	bF = m.G0
	d = bF - 160
	m.G0 = d
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bG != 0 {
		goto v
	}
	cT = *(*int32)(unsafe.Add(a, _consts[13]))
	if cT == 0 {
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, _consts[14]))
	Y = cU
x:
	if Y != 0 {
		Z = Y
		goto q
	}
	w = 0
y:
	m.StepsLeft = b - 1
	cY = Fn10578(m)
	a = m.M
	b = m.StepsLeft
	cZ = *(*int32)(unsafe.Add(a, uint32(w)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	m.StepsLeft = b - 1
	c1 = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, w, cY)
	a = m.M
	b = m.StepsLeft
	if c1 == 0 {
		goto z
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(w)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	m.StepsLeft = b - 1
	m.T0[da].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	db = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(db)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
g:
	m.G0 = d + 160
	m.StepsLeft = b
	return
v:
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_wrap_i64(int64(uint64(bE) >> 32))
	g = base.I32_wrap_i64(bE)
	if g != 7 {
		e = c
		f = g
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch bH - 67 {
	case 0:
		goto A
	default:
		e = c
		f = g
	case 2:
		goto B
	case 10:
		goto C
	case 13:
		goto D
	}
a:
	if e != 0 {
		goto E
	}
	cI = *(*int32)(unsafe.Add(a, _consts[13]))
	if cI == 0 {
		goto F
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[14]))
	W = cJ
G:
	if W != 0 {
		X = W
		goto r
	}
	s = 0
c:
	m.StepsLeft = b - 1
	cN = Fn10578(m)
	a = m.M
	b = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	m.StepsLeft = b - 1
	cQ = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, s, cN)
	a = m.M
	b = m.StepsLeft
	if cQ == 0 {
		goto H
	}
	cR = *(*int32)(unsafe.Add(a, uint32(s)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	m.StepsLeft = b - 1
	m.T0[cS].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	aS = 0
	aT = 4
I:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aS
	goto g
d:
	aj = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[12])))
	m.StepsLeft = b - 1
	b6 = Fn1018(m, aj)
	a = m.M
	b = m.StepsLeft
	e = aj
	f = b6
	goto a
D:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b0 != 83 {
		e = c
		f = g
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if b1 != 84 {
		e = c
		f = g
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if b2 != 56 {
		e = c
		f = g
		goto a
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if b3 != 80 {
		e = c
		f = g
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if b4 != 68 {
		e = c
		f = g
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if b5 != 84 {
		e = c
		f = g
		goto a
	}
	H = 3
	goto d
C:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bU != 83 {
		e = c
		f = g
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bV != 84 {
		e = c
		f = g
		goto a
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bW != 55 {
		e = c
		f = g
		goto a
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bX != 77 {
		e = c
		f = g
		goto a
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if bY != 68 {
		e = c
		f = g
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if bZ != 84 {
		e = c
		f = g
		goto a
	}
	H = 2
	goto d
B:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bO != 83 {
		e = c
		f = g
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bP != 84 {
		e = c
		f = g
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bQ != 53 {
		e = c
		f = g
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bR != 69 {
		e = c
		f = g
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if bS != 68 {
		e = c
		f = g
		goto a
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if bT != 84 {
		e = c
		f = g
		goto a
	}
	H = 1
	goto d
A:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bI != 83 {
		e = c
		f = g
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bJ != 84 {
		e = c
		f = g
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bK != 54 {
		e = c
		f = g
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bL != 67 {
		e = c
		f = g
		goto a
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if bM != 68 {
		e = c
		f = g
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if bN != 84 {
		e = c
		f = g
		goto a
	}
	H = 0
	goto d
E:
	j = d + 20
	b7 = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(b7)
	*(*int32)(unsafe.Add(a, uint32(j))) = 25837860
	if e != 0 {
		goto J
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 0
	m.StepsLeft = b - 1
	aD = Fn10583(m, j, d+96)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		A = aD
		goto s
	}
	cq = m.G0
	l = cq - 80
	m.G0 = l
	m.StepsLeft = b - 1
	cr = Fn10585(m, j, l+76, l+72, l+68, l - -64)
	a = m.M
	b = m.StepsLeft
	if cr == 0 {
		goto K
	}
	cs = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(cs)
	*(*int32)(unsafe.Add(a, uint32(l))) = 25837860
	aE = *(*int32)(unsafe.Add(a, uint32(l)+72))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+68))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+64))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+76))
	m.StepsLeft = b - 1
	J = Fn10586(m, aE, aF, aG, int32(uint32(aH)>>31), l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i = Fn1061(m, 136)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(J))) = 25837860
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if cv&4 == 0 {
		z = i
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(J)+16))
	aJ = cw - 4
	cx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = cx - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aK != 0 {
		z = i
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(J)+16))
	aL = cy - 4
	if aL == 25542640 {
		z = i
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
	z = i
e:
	m.G0 = l + 80
	if z != 0 {
		A = z
		goto s
	}
	m.StepsLeft = b - 1
	cz = Fn10578(m)
	a = m.M
	b = m.StepsLeft
	cA = 25957880
	cB = *(*int32)(unsafe.Add(a, _consts[15]))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+48))
	m.StepsLeft = b - 1
	cD = m.T0[cC].(func(*base.Module, int32) int32)(m, cA)
	a = m.M
	b = m.StepsLeft
	A = cD
s:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25837860
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cE&4 == 0 {
		s = A
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aM = cF - 4
	cG = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = cG - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		s = A
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aO = cH - 4
	if aO == 25542640 {
		s = A
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	s = A
	goto c
J:
	if f < 0 {
		goto N
	}
	n = f
O:
	R = 0
	m.StepsLeft = b - 1
	b9 = Fn8754(m, j, n, n, R, R, R)
	a = m.M
	b = m.StepsLeft
	S = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if b9 != 0 {
		goto P
	}
	if S&4 == 0 {
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aA = cm - 4
	cn = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = cn - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aC = co - 4
	if aC == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
i:
	cp = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cp)
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	goto h
N:
	m.StepsLeft = b - 1
	b8 = Fn1018(m, e)
	a = m.M
	b = m.StepsLeft
	n = b8
	goto O
P:
	if 0 < n {
		goto Q
	}
	az = S
R:
	ck = az&31 | n<<5
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(ck)
	goto h
S:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	cl = ay | 65504
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cl)
	goto h
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if S&2 != 0 {
		goto T
	}
	T = ca
U:
	ak = n & 7
	if ak == 0 {
		goto V
	}
	U = e
	V = T
	al = ak
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(cb)
	am = V + 2
	an = 1
	ao = U + an
	ap = al - an
	if ap != 0 {
		U = ao
		V = am
		al = ap
		goto W
	}
	aq = ao
	ar = am
	as = n & -8
X:
	if 8 <= uint32(n) {
		goto Y
	}
Z:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if 1023 < uint32(n) {
		goto S
	}
	az = ay
	goto R
T:
	T = d + 26
	goto U
V:
	aq = e
	ar = T
	as = n
	goto X
Y:
	q = aq
	r = ar
	at = as + 8
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(cc)
	au = 2
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	*(*uint16)(unsafe.Add(a, uint32(r+au))) = uint16(cd)
	av = 4
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(q+au))))
	*(*uint16)(unsafe.Add(a, uint32(r+av))) = uint16(ce)
	aw = 6
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	*(*uint16)(unsafe.Add(a, uint32(r+aw))) = uint16(cf)
	I = 8
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(q+av))))
	*(*uint16)(unsafe.Add(a, uint32(r+I))) = uint16(cg)
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	*(*uint16)(unsafe.Add(a, uint32(r+10))) = uint16(ch)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(q+aw))))
	*(*uint16)(unsafe.Add(a, uint32(r+12))) = uint16(ci)
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(q+7))))
	*(*uint16)(unsafe.Add(a, uint32(r+14))) = uint16(cj)
	ax = at - I
	if I < ax {
		q = q + I
		r = r + 16
		at = ax
		goto aa
	}
	goto Z
K:
	z = 0
	goto e
L:
	ct = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(ct)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(i))) = 25906288
	C = 0
	m.StepsLeft = b - 1
	cu = Fn8750(m, i+4, J, C)
	a = m.M
	b = m.StepsLeft
	G = 0
	*(*int64)(unsafe.Add(a, uint32(i)+88)) = G
	*(*uint8)(unsafe.Add(a, uint32(i)+70)) = uint8(C)
	*(*uint16)(unsafe.Add(a, uint32(i)+68)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(i))) = 25903012
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(i)+79)) = G
	*(*int64)(unsafe.Add(a, uint32(i)+120)) = G
	*(*uint8)(unsafe.Add(a, uint32(i)+116)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(i)+112)) = 3600000
	*(*int64)(unsafe.Add(a, uint32(i)+104)) = 4294967297
	*(*uint8)(unsafe.Add(a, uint32(i)+100)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(i)+128)) = G
	aI = 60
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = aH * ((aE*aI+aF)*aI + aG) * 1000
	goto M
r:
	cK = *(*int32)(unsafe.Add(a, uint32(X)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+48))
	m.StepsLeft = b - 1
	cM = m.T0[cL].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	b = m.StepsLeft
	s = cM
	goto c
F:
	*(*int32)(unsafe.Add(a, _consts[16])) = 1363
	*(*int32)(unsafe.Add(a, _consts[13])) = 1
	*(*int32)(unsafe.Add(a, _consts[17])) = 1364
	aP = *(*int32)(unsafe.Add(a, _consts[14]))
	if aP != 0 {
		X = aP
		goto r
	}
	m.StepsLeft = b - 1
	aQ = Fn10587(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = aQ
	W = aQ
	goto G
H:
	m.StepsLeft = b - 1
	aR = Fn909(m, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR))) = s
	aS = aR
	aT = 0
	goto I
j:
	*(*int32)(unsafe.Add(a, uint32(x))) = 25837860
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d)+100)))
	if df&4 == 0 {
		goto k
	}
	dg = *(*int32)(unsafe.Add(a, uint32(x)+16))
	a9 = dg - 4
	dh = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = dh - 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	if ba != 0 {
		goto k
	}
	di = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bb = di - 4
	if bb == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, bb)
	a = m.M
	b = m.StepsLeft
k:
	if N&1 != 0 {
		goto ab
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dj != 7 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bc != 0 {
		goto ac
	}
	h = 2
ad:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	switch dk - 67 {
	case 0:
		goto ae
	default:
	case 2:
		goto af
	case 10:
		goto ag
	case 13:
		goto ah
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	bC = 0
	Q = bC
	y = bC
l:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(Q)
	bD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aX != bD {
		goto ai
	}
aj:
	if y == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	if ai != 0 {
		goto ak
	}
al:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(L) < uint32(o) {
		goto am
	}
	a8 = o
an:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a8
ao:
	N = 0
	goto j
q:
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+48))
	m.StepsLeft = b - 1
	cX = m.T0[cW].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	b = m.StepsLeft
	w = cX
	goto y
w:
	*(*int32)(unsafe.Add(a, _consts[16])) = 1363
	*(*int32)(unsafe.Add(a, _consts[13])) = 1
	*(*int32)(unsafe.Add(a, _consts[17])) = 1364
	aU = *(*int32)(unsafe.Add(a, _consts[14]))
	if aU != 0 {
		Z = aU
		goto q
	}
	m.StepsLeft = b - 1
	aV = Fn10587(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = aV
	Y = aV
	goto x
z:
	aW = 4
	m.StepsLeft = b - 1
	D = Fn909(m, aW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D))) = w
	aX = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aX
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 137438953472
	c2 = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+100)) = uint16(c2)
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 25837860
	aY = 0
	m.StepsLeft = b - 1
	x = Fn8750(m, d+96, w+aW, aY)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(d)+100)))
	a0 = aa >> 5
	if aa < aY {
		goto ap
	}
	v = a0
aq:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(c3) < uint32(v) {
		goto ar
	}
	K = aa
	a2 = aZ
	a3 = a0
as:
	a4 = 0
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if B != 0 {
		goto at
	}
	a5 = v
au:
	if K&1|base.B2i32(v < a4)|a5 == 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	N = 5
	goto j
ap:
	v = aZ
	goto aq
ar:
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	c5 = Fn11068(m, d+20, v-c4, 64)
	a = m.M
	b = m.StepsLeft
	if c5 == 0 {
		N = 3
		goto j
	}
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(d)+100)))
	c6 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	K = a1
	a2 = c6
	a3 = a1 >> 5
	goto as
at:
	a5 = a4
	goto au
av:
	if K < 0 {
		goto ax
	}
	o = a3
ay:
	if base.B2i32(o <= 0)|base.B2i32(v < o) != 0 {
		goto t
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if K&2 != 0 {
		goto az
	}
	ab = c7
aA:
	if ab == B {
		goto t
	}
	a6 = o << 1
	if a6 == 0 {
		goto u
	}
	base.MemoryCopy(m, B, ab, a6)
u:
	if uint32(o) < uint32(v) {
		goto aB
	}
	if o == v {
		goto m
	}
	goto aw
t:
	if o < 0 {
		goto m
	}
	goto u
ax:
	o = a2
	goto ay
az:
	ab = x + 6
	goto aA
aB:
	c8 = 0
	*(*uint16)(unsafe.Add(a, uint32(B+o<<1))) = uint16(c8)
	goto m
am:
	ac = o - L
	dc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(dc-L) < uint32(ac) {
		goto aC
	}
	a7 = L
aD:
	a8 = a7 + ac
	goto an
aC:
	m.StepsLeft = b - 1
	dd = Fn11068(m, d+20, ac, 64)
	a = m.M
	b = m.StepsLeft
	if dd == 0 {
		goto ao
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a7 = de
	goto aD
ab:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	Q = N & 6
	y = D
	goto l
f:
	bd = 2
	E = *(*int32)(unsafe.Add(a, uint32(O<<(uint(bd)%32))+uint32(_consts[12])))
	k = d + 96
	m.StepsLeft = b - 1
	be = Fn1018(m, E)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(bd)
	*(*int32)(unsafe.Add(a, uint32(k))) = 25837860
	if E != 0 {
		goto aE
	}
n:
	m.StepsLeft = b - 1
	F = Fn10582(m, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = 25837860
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if d1&4 == 0 {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	by = d2 - 4
	d3 = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = d3 - 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	if bz != 0 {
		goto o
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bA = d4 - 4
	if bA == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, bA)
	a = m.M
	b = m.StepsLeft
o:
	m.StepsLeft = b - 1
	d5 = Fn10578(m)
	a = m.M
	b = m.StepsLeft
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	m.StepsLeft = b - 1
	d8 = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, F, d5)
	a = m.M
	b = m.StepsLeft
	if d8 == 0 {
		goto aF
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(F)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	m.StepsLeft = b - 1
	m.T0[ea].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	Q = 4
	y = D
	goto l
ah:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if dD != 83 {
		goto b
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if dE != 84 {
		goto b
	}
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if dF != 56 {
		goto b
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	if dG != 80 {
		goto b
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	if dH != 68 {
		goto b
	}
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(h)+12)))
	if dI != 84 {
		goto b
	}
	O = 3
	goto f
ag:
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if dx != 83 {
		goto b
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if dy != 84 {
		goto b
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if dz != 55 {
		goto b
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	if dA != 77 {
		goto b
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	if dB != 68 {
		goto b
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(h)+12)))
	if dC != 84 {
		goto b
	}
	O = 2
	goto f
af:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if dr != 83 {
		goto b
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if ds != 84 {
		goto b
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if dt != 53 {
		goto b
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	if du != 69 {
		goto b
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	if dv != 68 {
		goto b
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(h)+12)))
	if dw != 84 {
		goto b
	}
	O = 1
	goto f
ae:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if dl != 83 {
		goto b
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if dm != 84 {
		goto b
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if dn != 54 {
		goto b
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	if do != 67 {
		goto b
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	if dp != 68 {
		goto b
	}
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(h)+12)))
	if dq != 84 {
		goto b
	}
	O = 0
	goto f
ac:
	h = bc
	goto ad
aE:
	if be < 0 {
		goto aG
	}
	p = be
aH:
	ad = 0
	m.StepsLeft = b - 1
	dK = Fn8754(m, k, p, p, ad, ad, ad)
	a = m.M
	b = m.StepsLeft
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if dK != 0 {
		goto aI
	}
	if ae&4 == 0 {
		goto p
	}
	dX = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bv = dX - 4
	dY = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = dY - 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	if bw != 0 {
		goto p
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bx = dZ - 4
	if bx == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
p:
	d0 = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(d0)
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	goto n
aG:
	m.StepsLeft = b - 1
	dJ = Fn1018(m, E)
	a = m.M
	b = m.StepsLeft
	p = dJ
	goto aH
aI:
	if 0 < p {
		goto aJ
	}
	bu = ae
aK:
	dV = bu&31 | p<<5
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(dV)
	goto n
aL:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	dW = bt | 65504
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(dW)
	goto n
aJ:
	dL = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ae&2 != 0 {
		goto aM
	}
	af = dL
aN:
	bf = p & 7
	if bf == 0 {
		goto aO
	}
	ag = E
	ah = af
	bg = bf
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(dM)
	bh = ah + 2
	bi = 1
	bj = ag + bi
	bk = bg - bi
	if bk != 0 {
		ag = bj
		ah = bh
		bg = bk
		goto aP
	}
	bl = bj
	bm = bh
	bn = p & -8
aQ:
	if 8 <= uint32(p) {
		goto aR
	}
aS:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if 1023 < uint32(p) {
		goto aL
	}
	bu = bt
	goto aK
aM:
	af = d + 102
	goto aN
aO:
	bl = E
	bm = af
	bn = p
	goto aQ
aR:
	t = bl
	u = bm
	bo = bn + 8
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(dN)
	bp = 2
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	*(*uint16)(unsafe.Add(a, uint32(u+bp))) = uint16(dO)
	bq = 4
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(t+bp))))
	*(*uint16)(unsafe.Add(a, uint32(u+bq))) = uint16(dP)
	br = 6
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(t+3))))
	*(*uint16)(unsafe.Add(a, uint32(u+br))) = uint16(dQ)
	P = 8
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(t+bq))))
	*(*uint16)(unsafe.Add(a, uint32(u+P))) = uint16(dR)
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	*(*uint16)(unsafe.Add(a, uint32(u+10))) = uint16(dS)
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(t+br))))
	*(*uint16)(unsafe.Add(a, uint32(u+12))) = uint16(dT)
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	*(*uint16)(unsafe.Add(a, uint32(u+14))) = uint16(dU)
	bs = bo - P
	if P < bs {
		t = t + P
		u = u + 16
		bo = bs
		goto aT
	}
	goto aS
aF:
	m.StepsLeft = b - 1
	bB = Fn909(m, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bB))) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = bB
	Q = 0
	y = D
	goto l
ai:
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
	goto aj
ak:
	eb = *(*int32)(unsafe.Add(a, uint32(ai)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	m.StepsLeft = b - 1
	m.T0[ec].(func(*base.Module, int32))(m, ai)
	a = m.M
	b = m.StepsLeft
	goto al
}
func Fn2816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, c, t, P, b7, b8, C, al, Q, b9, ca, R, S, am, cb int32
	var u, cc, cd, f, g, an, ao, ap, aq, ce, cf, ar, as, cg, at, ch int32
	var au, D, T, av, aw, ax, ay, az, ci, aA, aB, U, cj, aC, aD, ck int32
	var E, aE, cl, aF, aG, aH, cm, cn, i, aI, aJ, aK, aL, aM, co, aN int32
	var cp, p, aO, aP, aQ, F, G, cq, cr, H, V, aR, aS, cs, ct, cu int32
	var W, cv, v, aT, aU, cw, cx, aV, aW, w, X, cy, aX, cz, cA, cB int32
	var cC, cD, j, cE, cF, cG, cH, aY, aZ, cI, a0, a1, cJ, cK, a2, h int32
	var cL, k, cM, cN, a3, Y, cO, l, a4, cP, cQ, cR, Z, a5, aa, ab int32
	var a6, cS, a7, x, a8, a9, cT, ba, bb, cU, bc, cV, cW, bd, cX, cY int32
	var be, cZ, c0, bf, c1, c2, q, bg, bh, bi, I, J, c3, c4, K, ac int32
	var bj, bk, c5, c6, c7, ad, c8, y, bl, bm, c9, da, bn, bo, z, ae int32
	var db, bp, dc, dd, de, df, dg, n, dh, r, bq, br, bs, L, N, di int32
	var dj, O, af, bt, bu, dk, dl, dm, ag, dn, A, bv, bw, do, dp, bx int32
	var by, B, ah, dq, bz, dr, ds, dt, du, dv, o, bA, dw, bB, dx, bC int32
	var dy, bD, dz, bE, dA, bF, dB, bG, bH, dC, bI, bJ, bK, dD, bL, dE int32
	var dF, bM, dG, dH, bN, dI, dJ, ai, dK, dL, dM, dN, bO, dO, bP, bQ int32
	var dP, bR, bS, dQ, bT, dR, dS, bU, bV, dT, bW, aj, bX, bY, bZ, b0 int32
	var dU, dV, dW, b1, s, ak, dX int32
	var dY, b2, b3, b4, b5, b6 int64
	e = l1
	d = m.G0
	c = d + -64
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(t)+100))
	if P == 0 {
		goto C
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(P)+104))
	*(*int32)(unsafe.Add(a, uint32(P)+104)) = b8 + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(C)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(t)+100))
	if Q == 0 {
		R = C
		S = al
		goto p
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)+104))
	ca = *(*int32)(unsafe.Add(a, uint32(Q)+108))
	if uint32(ca) <= uint32(b9) {
		am = C
		goto D
	}
	R = C
	S = al
p:
	if uint32(S) < uint32(c) {
		goto E
	}
	am = R
D:
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(am)+72)) = uint8(cb)
	s = 0
b:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+100))
	if ak != 0 {
		goto F
	}
G:
	m.G0 = c - -64
	m.StepsLeft = b
	return s
E:
	u = l0 + 628
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dY = *(*int64)(unsafe.Add(a, uint32(u+cc<<5)))
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+55)) = uint8(cd)
	*(*uint8)(unsafe.Add(a, uint32(c)+54)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	f = l0 + 624
	g = l0 + 936
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if an != 0 {
		goto I
	}
	aq = 0
	m.StepsLeft = b - 1
	ce = Fn3341(m, g, d+-17, aq)
	a = m.M
	b = m.StepsLeft
	if ce == aq {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ar = 1
	as = cf + ar
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = as
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	at = (cg - ar) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = at
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	au = ch
	D = as
	T = at
J:
	switch au&255 - 9 {
	case 0:
		goto K
	default:
	case 5:
		aj = D
		bX = T
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cF = *(*int32)(unsafe.Add(a, uint32(u+(cE<<5+32)&96)))
	m.StepsLeft = b - 1
	cG = Fn2812(m, l0, l2, 1, d+-10, d+-24, d+-16)
	a = m.M
	b = m.StepsLeft
	if cG == 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	switch cH {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if uint32(bD) <= 125 {
		goto O
	}
	bE = 8573029
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	m.StepsLeft = b - 1
	Fn2623(m, l0, cF, 258, c)
	a = m.M
	b = m.StepsLeft
	s = 0
	goto b
C:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	R = t
	S = b7
	goto p
Q:
	s = 31
	goto b
r:
	s = 0
	goto b
s:
	if b1&255 == 14 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn11116(m, l0, 195, 192, base.I32_wrap_i64(dY), 1028)
	a = m.M
	b = m.StepsLeft
	goto r
R:
	m.StepsLeft = b - 1
	dV = Fn3341(m, g, d+-8, 2)
	a = m.M
	b = m.StepsLeft
	if dV == 0 {
		goto r
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	b1 = dW
	goto s
a:
	s = 0
	goto b
S:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 277, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
I:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f+(ao+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ap)
	au = ap
	D = an
	T = ao
	goto J
T:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if dU != 9 {
		goto H
	}
	goto S
q:
	if aj == 0 {
		goto R
	}
	bY = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aj - bY
	bZ = (bX + bY) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bZ
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+bZ<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(b0)
	b1 = b0
	goto s
c:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bP != 0 {
		goto U
	}
	bS = d + -8
	m.StepsLeft = b - 1
	dQ = Fn3341(m, g, bS, 2)
	a = m.M
	b = m.StepsLeft
	if dQ == 0 {
		goto a
	}
	bT = bS
V:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if dR == 3 {
		goto T
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bU = 1
	bV = dS + bU
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bV
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bW = (dT - bU) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bW
	aj = bV
	bX = bW
	goto q
t:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b6 = *(*int64)(unsafe.Add(a, uint32(u+dN<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = b6
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b6
	bO = 0
	m.StepsLeft = b - 1
	dO = Fn2806(m, l0, j, e, d+-40, bO)
	a = m.M
	b = m.StepsLeft
	if dO == bO {
		goto a
	}
	goto c
u:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b5 = *(*int64)(unsafe.Add(a, uint32(u+dL<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = b5
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b5
	m.StepsLeft = b - 1
	dM = Fn2806(m, l0, n, e, d+-56, 0)
	a = m.M
	b = m.StepsLeft
	if dM != 0 {
		goto c
	}
	goto a
v:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b4 = *(*int64)(unsafe.Add(a, uint32(u+dA<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = b4
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b4
	bF = 0
	m.StepsLeft = b - 1
	dB = Fn2806(m, l0, o, e, d+-48, bF)
	a = m.M
	b = m.StepsLeft
	if dB == bF {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bG != 0 {
		goto W
	}
	bJ = d + -8
	bK = 0
	m.StepsLeft = b - 1
	dD = Fn3341(m, g, bJ, bK)
	a = m.M
	b = m.StepsLeft
	if dD == bK {
		goto w
	}
	bL = bJ
X:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if dE == 110 {
		goto w
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dF + bM
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dG - bM) & 3
w:
	if e == 1 {
		goto Y
	}
Z:
	ai = 0
	m.StepsLeft = b - 1
	dK = Fn2781(m, l0, ai, l2, 1, ai)
	a = m.M
	b = m.StepsLeft
	if dK == ai {
		goto a
	}
	goto c
aa:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(bC)+168))
	*(*int32)(unsafe.Add(a, uint32(bC)+168)) = dy + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	goto v
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(bB)+168))
	*(*int32)(unsafe.Add(a, uint32(bB)+168)) = dx + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	goto u
ac:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(bA)+168))
	*(*int32)(unsafe.Add(a, uint32(bA)+168)) = dw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	goto t
K:
	if D != 0 {
		goto ad
	}
	ay = d + -8
	az = 0
	m.StepsLeft = b - 1
	ci = Fn3341(m, g, ay, az)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ci == az {
		E = aA
		goto x
	}
	aB = ay
	U = aA
ae:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if cj == 9 {
		E = U
		goto x
	}
	aC = 1
	aD = U + aC
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aD
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ck - aC) & 3
	E = aD
x:
	if E != 0 {
		goto af
	}
	aH = 0
	m.StepsLeft = b - 1
	cm = Fn3341(m, g, d+-24, aH)
	a = m.M
	b = m.StepsLeft
	if cm == aH {
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	i = cn
ag:
	aI = 28
	aJ = 255
	if base.B2i32(uint32((i-aI)&aJ) < uint32(aI))|base.B2i32(uint32((i-73)&aJ) < 6) != 0 {
		goto d
	}
	aK = 255
	aL = i & aK
	if base.B2i32(aL == 17)|base.B2i32(uint32((i-56)&aK) < 16) != 0 {
		goto d
	}
	switch aL - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto d
	default:
	}
	if uint32((i-25)&255) < 3 {
		goto d
	}
	aM = i & 255
	if uint32(aM) <= 125 {
		goto ah
	}
	aN = 8573029
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aN
	m.StepsLeft = b - 1
	Fn11114(m, l0, 258, d+-32, 1)
	a = m.M
	b = m.StepsLeft
	s = 0
	goto b
ad:
	av = 1
	aw = D - av
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aw
	ax = (T + av) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ax
	aB = f + ax<<5
	U = aw
	goto ae
af:
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = E - aE
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aF = (cl + aE) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f+aF<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(aG)
	i = aG
	goto ag
d:
	cp = m.G0
	p = cp - 32
	m.G0 = p
	aO = l0 + 624
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aQ = aP << 5
	F = aO + aQ
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if uint32((G-17)&255) <= 1 {
		goto aj
	}
	m.StepsLeft = b - 1
	cx = Fn3364(m, G&255)
	a = m.M
	b = m.StepsLeft
	aV = G
	aW = aQ
	w = cx
ak:
	X = *(*int32)(unsafe.Add(a, uint32(l0+aW+628)))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+5)))
	if cz&1 == 0 {
		goto al
	}
am:
	if w == 536871040 {
		goto an
	}
	if w != 536870925 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 8432773
	m.StepsLeft = b - 1
	cB = Fn2688(m, l0, X, 171, p)
	a = m.M
	b = m.StepsLeft
	if cB == 0 {
		goto i
	}
	j = 536870925
j:
	m.G0 = p + 32
	if j == 536870925 {
		goto ac
	}
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = j
	goto t
ah:
	co = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[18])))
	aN = co
	goto ai
ao:
	m.StepsLeft = b - 1
	Fn10874(m, V, aS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if H&-268435456 == 268435456 {
		goto ap
	}
	W = H & -268238848
	if W != 537001984 {
		goto aq
	}
	v = 2
e:
	if v != cr-cq {
		goto ar
	}
	aT = G
as:
	aU = aP << 5
	cw = *(*int32)(unsafe.Add(a, uint32(aO+aU)+16))
	aV = aT
	aW = aU
	w = cw
	goto ak
ap:
	V = H & 268435455
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+276))
	if uint32(aS) <= uint32(V) {
		goto ao
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aR)+272))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+V<<2)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	v = cu
	goto e
at:
	v = 3
	goto e
aq:
	if W == 536936448 {
		v = 1
		goto e
	}
	if W != 536870912 {
		goto at
	}
	cv = *(*int32)(unsafe.Add(a, uint32(H&65535*12)+uint32(_consts[19])))
	v = cv
	goto e
ar:
	aT = 126
	goto as
i:
	j = 0
	goto j
an:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 8482065
	m.StepsLeft = b - 1
	cD = Fn2688(m, l0, X, 171, p+16)
	a = m.M
	b = m.StepsLeft
	if cD != 0 {
		j = 536871040
		goto j
	}
	goto i
y:
	m.StepsLeft = b - 1
	cC = Fn2679(m, l0, w, X, l2, aV&255)
	a = m.M
	b = m.StepsLeft
	if cC == 0 {
		goto i
	}
	j = w
	goto j
al:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+33)))
	if cA&64 == 0 {
		goto y
	}
	goto am
N:
	dh = m.G0
	r = dh - 32
	m.G0 = r
	bq = l0 + 624
	br = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bs = br << 5
	L = bq + bs
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32((N-17)&255) <= 1 {
		goto au
	}
	m.StepsLeft = b - 1
	dp = Fn3364(m, N&255)
	a = m.M
	b = m.StepsLeft
	bx = N
	by = bs
	B = dp
av:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+by+628)))
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+5)))
	if dr&1 == 0 {
		goto aw
	}
ax:
	if B == 536871040 {
		goto ay
	}
	if B != 536870925 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 8432773
	m.StepsLeft = b - 1
	dt = Fn2688(m, l0, ah, 171, r)
	a = m.M
	b = m.StepsLeft
	if dt == 0 {
		goto k
	}
	o = 536870925
l:
	m.G0 = r + 32
	if o == 536870925 {
		goto aa
	}
	if o == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = o
	goto v
M:
	c2 = m.G0
	q = c2 - 32
	m.G0 = q
	bg = l0 + 624
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bi = bh << 5
	I = bg + bi
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if uint32((J-17)&255) <= 1 {
		goto az
	}
	m.StepsLeft = b - 1
	da = Fn3364(m, J&255)
	a = m.M
	b = m.StepsLeft
	bn = J
	bo = bi
	z = da
aA:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+bo+628)))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(db)+8))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+5)))
	if dc&1 == 0 {
		goto aB
	}
aC:
	if z == 536871040 {
		goto aD
	}
	if z != 536870925 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 8432773
	m.StepsLeft = b - 1
	de = Fn2688(m, l0, ae, 171, q)
	a = m.M
	b = m.StepsLeft
	if de == 0 {
		goto m
	}
	n = 536870925
n:
	m.G0 = q + 32
	if n == 536870925 {
		goto ab
	}
	if n == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = n
	goto u
L:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aY != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	cJ = Fn3341(m, g, d+-17, 1)
	a = m.M
	b = m.StepsLeft
	if cJ == 0 {
		goto a
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	a2 = cK
aF:
	h = a2 & 255
	cL = m.G0
	k = cL - 32
	m.G0 = k
	switch h - 11 {
	case 0:
		goto aG
	default:
	case 2:
		goto aH
	}
	a3 = 28
	Y = 255
	if base.B2i32(uint32((h-a3)&Y) < uint32(a3))|base.B2i32(uint32((h-73)&Y) < 6)|(base.B2i32(h == 17)|base.B2i32(uint32((h-56)&Y) < 16)) != 0 {
		goto o
	}
	switch h - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto o
	default:
	}
	if uint32((h-25)&255) < 3 {
		goto o
	}
	m.StepsLeft = b - 1
	cO = Fn3366(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cO
	m.StepsLeft = b - 1
	Fn2644(m, l0, 258, k+16)
	a = m.M
	b = m.StepsLeft
	x = 0
f:
	m.G0 = k + 32
	if x == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if a8 != 0 {
		goto aI
	}
	bb = d + -8
	m.StepsLeft = b - 1
	cU = Fn3341(m, g, bb, 1)
	a = m.M
	b = m.StepsLeft
	if cU == 0 {
		goto a
	}
	bc = bb
aJ:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if cV != 110 {
		goto aK
	}
	if e == 1 {
		goto aL
	}
aM:
	bf = 0
	m.StepsLeft = b - 1
	c1 = Fn2781(m, l0, bf, l2, 1, bf)
	a = m.M
	b = m.StepsLeft
	if c1 != 0 {
		goto c
	}
	goto a
aE:
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aY - aZ
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	a0 = (cI + aZ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = a0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f+a0<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(a1)
	a2 = a1
	goto aF
aH:
	m.StepsLeft = b - 1
	cN = Fn2816(m, l0, e, l2)
	a = m.M
	b = m.StepsLeft
	x = cN
	goto f
aG:
	m.StepsLeft = b - 1
	cM = Fn2815(m, l0, e, l2)
	a = m.M
	b = m.StepsLeft
	x = cM
	goto f
o:
	m.StepsLeft = b - 1
	l = Fn2681(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		x = l
		goto f
	}
	if l == 536870925 {
		goto aN
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Z = cR << 5
	b2 = *(*int64)(unsafe.Add(a, uint32(l0+Z+628)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = l
	if l == 536870934 {
		goto aO
	}
aP:
	if l == 536871040 {
		goto aQ
	}
	a5 = 15
aR:
	aa = Z
	ab = a5
B:
	b3 = *(*int64)(unsafe.Add(a, uint32(l0+aa+628)))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = b3
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = b3
	a6 = 0
	m.StepsLeft = b - 1
	cS = Fn2806(m, l0, l, e, k+8, a6)
	a = m.M
	b = m.StepsLeft
	if cS != 0 {
		goto aS
	}
	a7 = a6
aT:
	x = a7
	goto f
aN:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(a4)+168))
	*(*int32)(unsafe.Add(a, uint32(a4)+168)) = cP + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aa = cQ << 5
	ab = 16
	goto B
aO:
	if base.I32_wrap_i64(int64(uint64(b2)>>32)) == base.I32_wrap_i64(b2)+5 {
		aa = Z
		ab = 19
		goto B
	}
	goto aP
aQ:
	a5 = 18
	goto aR
aS:
	a7 = ab
	goto aT
aI:
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = a8 - a9
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ba = (cT + a9) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ba
	bc = f + ba<<5
	goto aJ
aK:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cW + bd
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (cX - bd) & 3
	goto c
aL:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	be = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(be)+88)))
	c0 = cZ | 8
	*(*uint16)(unsafe.Add(a, uint32(be)+88)) = uint16(c0)
	goto aM
aU:
	m.StepsLeft = b - 1
	Fn10874(m, ac, bk)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
az:
	c3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	K = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if K&-268435456 == 268435456 {
		goto aV
	}
	ad = K & -268238848
	if ad != 537001984 {
		goto aW
	}
	y = 2
g:
	if y != c4-c3 {
		goto aX
	}
	bl = J
aY:
	bm = bh << 5
	c9 = *(*int32)(unsafe.Add(a, uint32(bg+bm)+16))
	bn = bl
	bo = bm
	z = c9
	goto aA
aV:
	ac = K & 268435455
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+276))
	if uint32(bk) <= uint32(ac) {
		goto aU
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bj)+272))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+ac<<2)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	y = c7
	goto g
aZ:
	y = 3
	goto g
aW:
	if ad == 536936448 {
		y = 1
		goto g
	}
	if ad != 536870912 {
		goto aZ
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(K&65535*12)+uint32(_consts[19])))
	y = c8
	goto g
aX:
	bl = 126
	goto aY
m:
	n = 0
	goto n
aD:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 8482065
	m.StepsLeft = b - 1
	dg = Fn2688(m, l0, ae, 171, q+16)
	a = m.M
	b = m.StepsLeft
	if dg != 0 {
		n = 536871040
		goto n
	}
	goto m
A:
	m.StepsLeft = b - 1
	df = Fn2679(m, l0, z, ae, l2, bn&255)
	a = m.M
	b = m.StepsLeft
	if df == 0 {
		goto m
	}
	n = z
	goto n
aB:
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(bp)+33)))
	if dd&64 == 0 {
		goto A
	}
	goto aC
a0:
	m.StepsLeft = b - 1
	Fn10874(m, af, bu)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	di = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(L)+8))
	O = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if O&-268435456 == 268435456 {
		goto a1
	}
	ag = O & -268238848
	if ag != 537001984 {
		goto a2
	}
	A = 2
h:
	if A != dj-di {
		goto a3
	}
	bv = N
a4:
	bw = br << 5
	do = *(*int32)(unsafe.Add(a, uint32(bq+bw)+16))
	bx = bv
	by = bw
	B = do
	goto av
a1:
	af = O & 268435455
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+276))
	if uint32(bu) <= uint32(af) {
		goto a0
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bt)+272))
	dl = *(*int32)(unsafe.Add(a, uint32(dk+af<<2)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	A = dm
	goto h
a5:
	A = 3
	goto h
a2:
	if ag == 536936448 {
		A = 1
		goto h
	}
	if ag != 536870912 {
		goto a5
	}
	dn = *(*int32)(unsafe.Add(a, uint32(O&65535*12)+uint32(_consts[19])))
	A = dn
	goto h
a3:
	bv = 126
	goto a4
k:
	o = 0
	goto l
ay:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 8482065
	m.StepsLeft = b - 1
	dv = Fn2688(m, l0, ah, 171, r+16)
	a = m.M
	b = m.StepsLeft
	if dv != 0 {
		o = 536871040
		goto l
	}
	goto k
z:
	m.StepsLeft = b - 1
	du = Fn2679(m, l0, B, ah, l2, bx&255)
	a = m.M
	b = m.StepsLeft
	if du == 0 {
		goto k
	}
	o = B
	goto l
aw:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bz)+33)))
	if ds&64 == 0 {
		goto z
	}
	goto ax
O:
	dz = *(*int32)(unsafe.Add(a, uint32(bD<<2)+uint32(_consts[18])))
	bE = dz
	goto P
W:
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bG - bH
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bI = (dC + bH) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bI
	bL = f + bI<<5
	goto X
Y:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(bN)+88)))
	dJ = dI | 8
	*(*uint16)(unsafe.Add(a, uint32(bN)+88)) = uint16(dJ)
	goto Z
U:
	bQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bP - bQ
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bR = (dP + bQ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bR
	bT = f + bR<<5
	goto V
F:
	dX = *(*int32)(unsafe.Add(a, uint32(ak)+104))
	*(*int32)(unsafe.Add(a, uint32(ak)+104)) = dX - 1
	goto G
}
func Fn2823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bW, d, v, X, bX, bY, D, aH, Y, bZ, b0, Z, aa, aI, b1, o int32
	var aJ, aK, b2, aL, aM, b3, b4, ab, aN, aO, E, ac, b5, aP, ad, b6 int32
	var aQ, ae, b7, aR, af, b8, aS, ag, b9, aT, ah, ca, aU, aV, aW, cb int32
	var aX, aY, aZ, cc, cd, a0, ce, t, p, ai, a1, aj, cf, cg, i, ch int32
	var ci, cj, a2, ck, cl, a3, cm, j, cn, co, a4, a5, cp, a6, cq, a7 int32
	var a8, ak, a9, cr, cs, ba, ct, cu, cv, cw, cx, bb, bc, cy, cz, cA int32
	var cB, bd, cC, be, bf, bg, u, F, bh, cD, k, cE, cF, cG, bi, cH int32
	var bj, cI, bk, cJ, cK, cL, cM, al, bl, w, bm, cN, cO, cP, cQ, bn int32
	var cR, bo, cS, bp, cT, cU, bq, br, bs, bt, cV, bu, l, cW, bv, am int32
	var cX, cY, G, an, bw, bx, cZ, c0, H, by, ao, ap, bz, c1, c2, c3 int32
	var bA, c4, aq, c5, c6, c7, c8, ar, n, bB, e, q, f, x, c9, y int32
	var da, z, db, I, dc, J, bC, K, as, bD, bE, L, at, dd, au, N int32
	var av, aw, bF, bG, r, s, g, A, de, B, df, C, dg, O, dh, P int32
	var bH, Q, ax, bI, bJ, R, ay, di, az, S, aA, aB, bK, dj, bL, T int32
	var dk, aC, h, bM, bN, dl, bO, bP, dm, bQ, dn, do, bR, dp, aD, dq int32
	var U, bS, aE, dr, ds, bT, dt, du, bU, dv, V, dw, W, dx, bV, c int32
	var aF, dy int32
	var aG, dz int64
	_, _ = dd, di
	bW = m.G0
	d = bW - 48
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if X == 0 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(X)+104))
	*(*int32)(unsafe.Add(a, uint32(X)+104)) = bY + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(D)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if Y == 0 {
		Z = aH
		aa = D
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)+104))
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)+108))
	if uint32(b0) <= uint32(bZ) {
		aI = D
		goto m
	}
	Z = aH
	aa = D
e:
	if uint32(Z) < uint32(d) {
		goto n
	}
	aI = aa
m:
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(aI)+72)) = uint8(b1)
	c = 0
a:
	aF = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if aF != 0 {
		goto o
	}
p:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
n:
	o = l0 + 936
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aJ != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	b3 = Fn3341(m, o, d+31, 1)
	a = m.M
	b = m.StepsLeft
	if b3 == 0 {
		goto r
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	ab = b4
s:
	aN = l0 + 628
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aG = *(*int64)(unsafe.Add(a, uint32(aN+aO<<5)))
	E = base.I32_wrap_i64(aG)
	switch ab&255 - 6 {
	case 0, 1:
		goto t
	default:
		bu = ab
	case 12:
		goto u
	case 39:
		goto v
	case 52:
		goto w
	case 93:
		goto x
	case 94:
		goto y
	case 99:
		goto z
	case 100:
		goto A
	case 101:
		goto B
	case 102:
		goto C
	}
D:
	m.StepsLeft = b - 1
	l = Fn2811(m, l0, l1, l2, bu&255, l3)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto E
	}
	c = 0
	goto a
l:
	bX = *(*int32)(unsafe.Add(a, uint32(v)+92))
	Z = bX
	aa = v
	goto e
q:
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aJ - aK
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aL = (b2 + aK) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aL<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(aM)
	ab = aM
	goto s
r:
	c = 0
	goto a
F:
	bV = 0
	m.StepsLeft = b - 1
	Fn11114(m, o, 134, bV, 1)
	a = m.M
	b = m.StepsLeft
	c = bV
	goto a
G:
	dw = m.G0
	W = dw - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(W))) = H
	m.StepsLeft = b - 1
	dx = Fn10873(m, 8584077, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = dx
	base.Wasm_trap_unreachable()
	for {
	}
H:
	c = 0
	goto a
I:
	m.StepsLeft = b - 1
	Fn2623(m, l0, ai, 165, 0)
	a = m.M
	b = m.StepsLeft
	c = t
	goto a
E:
	G = l0 + 624
	an = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bw = G + an<<5
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bx != 0 {
		goto J
	}
	aq = 0
	m.StepsLeft = b - 1
	c5 = Fn3341(m, o, d+32, aq)
	a = m.M
	b = m.StepsLeft
	if c5 == aq {
		c = aq
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	c7 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ar = c8
	n = c7
	bB = c6 + 1
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ar - 1) & 3
	e = l0 + 88
	q = *(*int32)(unsafe.Add(a, uint32(e)+532))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(q) < uint32(f) {
		goto L
	}
	m.StepsLeft = b - 1
	Fn10874(m, q, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	if cW&8 != 0 {
		goto N
	}
	am = 0
	m.StepsLeft = b - 1
	cX = Fn2823(m, l0, l1, l2, l3, am)
	a = m.M
	b = m.StepsLeft
	if cX == am {
		c = am
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cY)+156)) = E
	c = 34
	goto a
w:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	al = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	bl = al & 16384
	w = 0
	bm = al & 6
	if base.B2i32(al&2 == w)|base.B2i32(base.B2i32(bm == w)|base.B2i32(bl == w) == w) == w {
		goto O
	}
	br = bm
	bs = bl
P:
	if br != 0 {
		goto Q
	}
	bt = 0
R:
	if bt != 0 {
		goto M
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	bu = cV
	goto D
v:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cy != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	cA = Fn3341(m, o, d+32, 1)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		goto H
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cB + bd
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	be = (cC - bd) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = be
	bf = be
T:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+(bf<<5+32)&96+628)))
	u = 0
	m.StepsLeft = b - 1
	F = Fn2823(m, l0, l1, 1, u, u)
	a = m.M
	b = m.StepsLeft
	if F == u {
		c = u
		goto a
	}
	if uint32(F-15) <= 4 {
		goto U
	}
	if uint32(F-25) <= 1 {
		goto V
	}
	bj = 34
	if F != 27 {
		c = bj
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(bk)+33)))
	cK = cJ & 65023
	*(*uint16)(unsafe.Add(a, uint32(bk)+33)) = uint16(cK)
	c = bj
	goto a
u:
	if l4 != 0 {
		goto W
	}
	bc = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 320, bc, 1)
	a = m.M
	b = m.StepsLeft
	c = bc
	goto a
t:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aV != 0 {
		goto X
	}
	aZ = 0
	m.StepsLeft = b - 1
	cc = Fn3341(m, o, d+32, 1)
	a = m.M
	b = m.StepsLeft
	if cc == aZ {
		c = aZ
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	a0 = cd
Y:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dz = *(*int64)(unsafe.Add(a, uint32(aN+ce<<5)))
	t = 0
	m.StepsLeft = b - 1
	p = Fn2811(m, l0, l1, 1, a0, t)
	a = m.M
	b = m.StepsLeft
	if p == t {
		c = t
		goto a
	}
	ai = base.I32_wrap_i64(dz)
	if uint32(p-15) <= 4 {
		goto Z
	}
	if p == 27 {
		goto aa
	}
	if (p-21)&-7 == 0 {
		goto c
	}
	if p != 13 {
		goto I
	}
	a3 = 0
	cm = m.G0
	j = cm - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ai
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(a3)
	m.StepsLeft = b - 1
	cn = Fn2739(m, l0, j+4, 165, j+12)
	a = m.M
	b = m.StepsLeft
	co = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if 3 <= uint32(co) {
		goto ab
	}
	m.G0 = j + 16
	if cn == 0 {
		c = t
		goto a
	}
c:
	c = 1
	goto a
z:
	ah = 0
	m.StepsLeft = b - 1
	ca = Fn2823(m, l0, l1, 1, ah, ah)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		goto ac
	}
	aU = ah
ad:
	c = aU
	goto a
y:
	ag = 0
	m.StepsLeft = b - 1
	b9 = Fn2823(m, l0, l1, 1, ag, ag)
	a = m.M
	b = m.StepsLeft
	if b9 != 0 {
		goto ae
	}
	aT = ag
af:
	c = aT
	goto a
x:
	af = 0
	m.StepsLeft = b - 1
	b8 = Fn2823(m, l0, l1, 1, af, af)
	a = m.M
	b = m.StepsLeft
	if b8 != 0 {
		goto ag
	}
	aS = af
ah:
	c = aS
	goto a
C:
	ae = 0
	m.StepsLeft = b - 1
	b7 = Fn2823(m, l0, l1, 1, ae, ae)
	a = m.M
	b = m.StepsLeft
	if b7 != 0 {
		goto ai
	}
	aR = ae
aj:
	c = aR
	goto a
B:
	ad = 0
	m.StepsLeft = b - 1
	b6 = Fn2823(m, l0, l1, 1, ad, ad)
	a = m.M
	b = m.StepsLeft
	if b6 != 0 {
		goto ak
	}
	aQ = ad
al:
	c = aQ
	goto a
A:
	ac = 0
	m.StepsLeft = b - 1
	b5 = Fn2823(m, l0, l1, 1, ac, ac)
	a = m.M
	b = m.StepsLeft
	if b5 != 0 {
		goto am
	}
	aP = ac
an:
	c = aP
	goto a
am:
	aP = 34
	goto an
ak:
	aQ = 34
	goto al
ai:
	aR = 34
	goto aj
ag:
	aS = 34
	goto ah
ae:
	aT = 34
	goto af
ac:
	aU = 34
	goto ad
X:
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aV - aW
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aX = (cb + aW) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aX<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(aY)
	a0 = aY
	goto Y
Z:
	if p == 16 {
		goto ao
	}
	a1 = 0
ap:
	if p == 18 {
		goto aq
	}
	aj = a1
ar:
	if aj == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	cf = 0
	cg = m.G0
	i = cg - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ai
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(cf)
	m.StepsLeft = b - 1
	ch = Fn2739(m, l0, i+4, 171, i+12)
	a = m.M
	b = m.StepsLeft
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if 3 <= uint32(ci) {
		goto as
	}
	m.G0 = i + 16
	if ch != 0 {
		goto c
	}
	c = t
	goto a
ao:
	a1 = 8432773
	goto ap
aq:
	aj = 8482065
	goto ar
as:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+33)))
	cl = ck & 65023
	*(*uint16)(unsafe.Add(a, uint32(a2)+33)) = uint16(cl)
	c = 1
	goto a
ab:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
W:
	a4 = l0 + aO<<5
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+624)))
	if uint32((a5-17)&255) <= 1 {
		goto at
	}
	a6 = (a5 - 25) & 255
	if uint32(a6) <= 81 {
		goto au
	}
	a7 = 0
av:
	a8 = a7
aw:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+43)) = uint8(ak)
	*(*uint16)(unsafe.Add(a, uint32(d)+41)) = uint16(ak)
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(a9)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aG
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(ba)+160))
	cu = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cw
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aG
	m.StepsLeft = b - 1
	cx = Fn3150(m, cr, cs, a8, a9, ct, cv, d+16)
	a = m.M
	b = m.StepsLeft
	if cx != 0 {
		goto ax
	}
	bb = ak
ay:
	c = bb
	goto a
at:
	cp = *(*int32)(unsafe.Add(a, uint32(a4+624)+16))
	a8 = cp
	goto aw
au:
	cq = *(*int32)(unsafe.Add(a, uint32(a6<<2)+uint32(_consts[20])))
	a7 = cq
	goto av
ax:
	bb = 20
	goto ay
S:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bf = cz
	goto T
U:
	bh = 0
	cD = m.G0
	k = cD - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bg
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(bh)
	m.StepsLeft = b - 1
	cE = Fn2739(m, l0, k+4, 207, k+12)
	a = m.M
	b = m.StepsLeft
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if 3 <= uint32(cF) {
		goto az
	}
	m.G0 = k + 16
	if cE == 0 {
		c = u
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = cH | 4096
	c = 34
	goto a
az:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn2623(m, l0, bg, 228, 0)
	a = m.M
	b = m.StepsLeft
	c = u
	goto a
O:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	m.StepsLeft = b - 1
	cP = m.T0[cO].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+26)))
	if cQ != 0 {
		cR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		bo = *(*int32)(unsafe.Add(a, uint32(cR)+8))
		cS = *(*int32)(unsafe.Add(a, uint32(bo)+4))
		bp = 16384
		*(*int32)(unsafe.Add(a, uint32(bo)+4)) = cS | bp
		cT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		cU = *(*int32)(unsafe.Add(a, uint32(cT)+8))
		bq = *(*int32)(unsafe.Add(a, uint32(cU)+4))
		br = bq & 6
		bs = bq & bp
		goto P
	}
	bn = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 148, bn, 1)
	a = m.M
	b = m.StepsLeft
	c = bn
	goto a
Q:
	bt = bs
	goto R
N:
	bv = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 145, bv, 1)
	a = m.M
	b = m.StepsLeft
	c = bv
	goto a
f:
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(T)
	if uint32((T-8)&255) < 254 {
		goto aA
	}
	dk = m.G0
	aC = dk - 16
	m.G0 = aC
	h = o - 936
	bM = *(*int32)(unsafe.Add(a, uint32(h)+756))
	if bM != 0 {
		goto aB
	}
	bP = aC + 15
	m.StepsLeft = b - 1
	dm = Fn3341(m, o, bP, 0)
	a = m.M
	b = m.StepsLeft
	if dm == 0 {
		goto g
	}
	bQ = bP
aC:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if dn == T&255 {
		goto g
	}
	do = *(*int32)(unsafe.Add(a, uint32(h)+756))
	bR = 1
	*(*int32)(unsafe.Add(a, uint32(h)+756)) = do + bR
	dp = *(*int32)(unsafe.Add(a, uint32(h)+752))
	*(*int32)(unsafe.Add(a, uint32(h)+752)) = (dp - bR) & 3
g:
	m.G0 = aC + 16
	aD = 0
	dq = m.G0
	U = dq - 16
	m.G0 = U
	if uint32(l-15) <= 4 {
		goto aD
	}
	if l == 27 {
		goto aE
	}
	if (l-21)&-7 == 0 {
		goto b
	}
	if l != 13 {
		goto aF
	}
	bU = 0
	m.StepsLeft = b - 1
	dv = Fn2688(m, l0, E, 165, bU)
	a = m.M
	b = m.StepsLeft
	if dv == bU {
		V = aD
		goto d
	}
b:
	V = 1
d:
	m.G0 = U + 16
	c = V
	goto a
J:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	H = cZ - c0
	by = H + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(ao) <= uint32(by) {
		goto F
	}
	if uint32(ao) <= uint32(H) {
		goto G
	}
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c1 = *(*int32)(unsafe.Add(a, uint32(bz+H<<2)))
	if uint32(ap) < uint32(c1) {
		goto aG
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bz+by<<2)))
	if !(uint32(c2) <= uint32(ap)) {
		c3 = int32(*(*uint8)(unsafe.Add(a, uint32(G+(an+1)&3<<5))))
		T = c3
		goto f
	}
aG:
	bA = (an + 1) & 3
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(G+bA<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(c4)
	ar = bA
	n = ap
	bB = bx
	goto K
h:
	bG = G + ar<<5
	r = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	s = *(*int32)(unsafe.Add(a, uint32(e)+532))
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(s) < uint32(g) {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn10874(m, s, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	Fn10874(m, L, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.StepsLeft = b - 1
	Fn10874(m, I, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	Fn10874(m, z, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	m.StepsLeft = b - 1
	Fn10874(m, y, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(x+q<<2)))
	if uint32(c9) <= uint32(n) {
		goto aM
	}
	J = 0
aN:
	bC = f - 2
	if uint32(bC) <= uint32(J) {
		goto aO
	}
	K = J
	as = bC
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = 1
	bE = int32(uint32(as-K)>>(uint(bD)%32)) + K
	L = bE + bD
	if uint32(f) <= uint32(L) {
		goto aI
	}
	at = *(*int32)(unsafe.Add(a, uint32(x+L<<2)))
	dd = base.B2i32(uint32(n) < uint32(at))
	if uint32(n) < uint32(at) {
		goto aQ
	}
	au = as
aR:
	if uint32(n) < uint32(at) {
		goto aS
	}
	N = L
aT:
	if uint32(N) < uint32(au) {
		K = N
		as = au
		goto aP
	}
	av = N
aU:
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = av
	aw = av
i:
	bF = aw
	goto h
aM:
	y = q + 1
	if uint32(f) <= uint32(y) {
		goto aL
	}
	da = *(*int32)(unsafe.Add(a, uint32(x+y<<2)))
	if uint32(n) < uint32(da) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = y
	z = q + 2
	if uint32(f) <= uint32(z) {
		goto aK
	}
	db = *(*int32)(unsafe.Add(a, uint32(x+z<<2)))
	if uint32(n) < uint32(db) {
		aw = y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = z
	I = q + 3
	if uint32(f) <= uint32(I) {
		goto aJ
	}
	dc = *(*int32)(unsafe.Add(a, uint32(x+I<<2)))
	if uint32(n) < uint32(dc) {
		aw = z
		goto i
	}
	J = I
	goto aN
aV:
	bF = q
	goto h
aO:
	av = J
	goto aU
aQ:
	au = bE
	goto aR
aS:
	N = K
	goto aT
j:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if bK != bF {
		goto aW
	}
	bL = dj
aX:
	T = bL
	goto f
aY:
	m.StepsLeft = b - 1
	Fn10874(m, R, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	m.StepsLeft = b - 1
	Fn10874(m, O, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.StepsLeft = b - 1
	Fn10874(m, C, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.StepsLeft = b - 1
	Fn10874(m, B, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = *(*int32)(unsafe.Add(a, uint32(A+s<<2)))
	if uint32(de) <= uint32(r) {
		goto a2
	}
	P = 0
a3:
	bH = g - 2
	if uint32(bH) <= uint32(P) {
		goto a4
	}
	Q = P
	ax = bH
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 1
	bJ = int32(uint32(ax-Q)>>(uint(bI)%32)) + Q
	R = bJ + bI
	if uint32(g) <= uint32(R) {
		goto aY
	}
	ay = *(*int32)(unsafe.Add(a, uint32(A+R<<2)))
	di = base.B2i32(uint32(r) < uint32(ay))
	if uint32(r) < uint32(ay) {
		goto a6
	}
	az = ax
a7:
	if uint32(r) < uint32(ay) {
		goto a8
	}
	S = R
a9:
	if uint32(S) < uint32(az) {
		Q = S
		ax = az
		goto a5
	}
	aA = S
ba:
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = aA
	aB = aA
k:
	bK = aB
	goto j
a2:
	B = s + 1
	if uint32(g) <= uint32(B) {
		goto a1
	}
	df = *(*int32)(unsafe.Add(a, uint32(A+B<<2)))
	if uint32(r) < uint32(df) {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = B
	C = s + 2
	if uint32(g) <= uint32(C) {
		goto a0
	}
	dg = *(*int32)(unsafe.Add(a, uint32(A+C<<2)))
	if uint32(r) < uint32(dg) {
		aB = B
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = C
	O = s + 3
	if uint32(g) <= uint32(O) {
		goto aZ
	}
	dh = *(*int32)(unsafe.Add(a, uint32(A+O<<2)))
	if uint32(r) < uint32(dh) {
		aB = C
		goto k
	}
	P = O
	goto a3
bb:
	bK = s
	goto j
a4:
	aA = P
	goto ba
a6:
	az = bJ
	goto a7
a8:
	S = Q
	goto a9
aW:
	bL = 1
	goto aX
aA:
	c = l
	goto a
aB:
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(h)+756)) = bM - bN
	dl = *(*int32)(unsafe.Add(a, uint32(h)+752))
	bO = (dl + bN) & 3
	*(*int32)(unsafe.Add(a, uint32(h)+752)) = bO
	bQ = h + bO<<5 + 624
	goto aC
aF:
	m.StepsLeft = b - 1
	Fn2623(m, l0, E, 165, 0)
	a = m.M
	b = m.StepsLeft
	V = aD
	goto d
aD:
	if l == 16 {
		goto bc
	}
	bS = 0
bd:
	if l == 18 {
		goto be
	}
	aE = bS
bf:
	if aE == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aE
	m.StepsLeft = b - 1
	dr = Fn2688(m, l0, E, 171, U)
	a = m.M
	b = m.StepsLeft
	if dr != 0 {
		goto b
	}
	V = aD
	goto d
bc:
	bS = 8432773
	goto bd
be:
	aE = 8482065
	goto bf
aE:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(bT)+33)))
	du = dt & 65023
	*(*uint16)(unsafe.Add(a, uint32(bT)+33)) = uint16(du)
	goto b
o:
	dy = *(*int32)(unsafe.Add(a, uint32(aF)+104))
	*(*int32)(unsafe.Add(a, uint32(aF)+104)) = dy - 1
	goto p
}
func Fn2939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, c, v, W, cx, cy, G, av, X, cz, cA, Y, Z, aw, cB int32
	var w, cC, cD, g, h, ax, ay, az, aA, cE, cF, aB, aC, cG, aD, cH int32
	var aE, H, aa, aF, aG, aH, aI, aJ, cI, aK, aL, ab, cJ, aM, aN, cK int32
	var I, aO, cL, aP, aQ, aR, cM, cN, j, aS, aT, aU, aV, aW, cO, aX int32
	var cP, r, aY, aZ, a0, J, K, cQ, cR, L, ac, a1, a2, cS, cT, cU int32
	var ad, cV, x, a3, a4, cW, cX, a5, a6, y, ae, cY, a7, cZ, c0, c1 int32
	var c2, c3, k, c4, c5, c6, c7, a8, a9, c8, ba, bb, c9, da, bc, i int32
	var db, l, dc, dd, bd, af, de, n, be, df, dg, dh, ag, bf, ah, ai int32
	var bg, di, bh, z, bi, bj, dj, bk, bl, dk, bm, dl, dm, bn, dn, do int32
	var bo, dp, dq, bp, dr, ds, s, bq, br, bs, N, O, dt, du, P, aj int32
	var bt, bu, dv, dw, dx, ak, dy, A, bv, bw, dz, dA, bx, by, B, al int32
	var dB, bz, dC, dD, dE, dF, dG, o, dH, t, bA, bB, bC, Q, R, dI int32
	var dJ, S, am, bD, bE, dK, dL, dM, an, dN, C, bF, bG, dO, dP, bH int32
	var bI, D, ao, dQ, bJ, dR, dS, dT, dU, dV, p, bK, dW, bL, dX, bM int32
	var dY, bN, dZ, bO, d0, bP, d1, bQ, bR, d2, bS, bT, bU, d3, bV, d4 int32
	var d5, bW, d6, d7, bX, d8, d9, ap, ea, eb, ec, ed, bY, ee, bZ, b0 int32
	var ef, b1, b2, eg, b3, eh, ei, b4, b5, ej, b6, aq, b7, b8, b9, ca int32
	var ek, el, em, cb, cc, E, q, e, en, eo, cd, F, ce, ep, cf, eq int32
	var er, ar, cg, ch, ci, cj, ck, es, et, cl, cm, T, cn, co, cp, eu int32
	var ev, ew, as, cq, U, V, ex, ey, cr, ez, at, u, au, eA int32
	var eB, cs, ct, cu, cv, cw int64
	f = l1
	d = m.G0
	c = d + -64
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if W == 0 {
		goto E
	}
	cy = *(*int32)(unsafe.Add(a, uint32(W)+104))
	*(*int32)(unsafe.Add(a, uint32(W)+104)) = cy + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(G)+92))
	X = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if X == 0 {
		Y = G
		Z = av
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(X)+104))
	cA = *(*int32)(unsafe.Add(a, uint32(X)+108))
	if uint32(cA) <= uint32(cz) {
		aw = G
		goto F
	}
	Y = G
	Z = av
p:
	if uint32(Z) < uint32(c) {
		goto G
	}
	aw = Y
F:
	cB = 1
	*(*uint8)(unsafe.Add(a, uint32(aw)+72)) = uint8(cB)
	u = 0
b:
	au = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if au != 0 {
		goto H
	}
I:
	m.G0 = c - -64
	m.StepsLeft = b
	return u
G:
	w = l0 + 628
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eB = *(*int64)(unsafe.Add(a, uint32(w+cC<<5)))
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+55)) = uint8(cD)
	*(*uint8)(unsafe.Add(a, uint32(c)+54)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	g = l0 + 624
	h = l0 + 936
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ax != 0 {
		goto K
	}
	aA = 0
	m.StepsLeft = b - 1
	cE = Fn3359(m, h, d+-17, aA)
	a = m.M
	b = m.StepsLeft
	if cE == aA {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aB = 1
	aC = cF + aB
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aC
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aD = (cG - aB) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aD
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	aE = cH
	H = aC
	aa = aD
L:
	switch aE&255 - 9 {
	case 0:
		goto M
	default:
	case 5:
		aq = H
		b7 = aa
		goto q
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	c5 = *(*int32)(unsafe.Add(a, uint32(w+(c4<<5+32)&96)))
	m.StepsLeft = b - 1
	c6 = Fn2936(m, l0, l2, 1, d+-10, d+-24, d+-16)
	a = m.M
	b = m.StepsLeft
	if c6 == 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	switch c7 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if uint32(bN) <= 125 {
		goto Q
	}
	bO = 8573029
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	m.StepsLeft = b - 1
	Fn2623(m, l0, c5, 258, c)
	a = m.M
	b = m.StepsLeft
	u = 0
	goto b
E:
	cx = *(*int32)(unsafe.Add(a, uint32(v)+92))
	Y = v
	Z = cx
	goto p
S:
	u = 31
	goto b
r:
	u = 0
	goto b
s:
	if cb&255 == 14 {
		goto S
	}
	cc = base.I32_wrap_i64(eB)
	E = m.G0
	q = E + -64
	m.G0 = q
	m.StepsLeft = b - 1
	e = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	cd = e + 12
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	m.StepsLeft = b - 1
	F = Fn3273(m, l0+88, cc)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(ce) <= uint32(F) {
		goto U
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	cf = ep + F
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	er = *(*int32)(unsafe.Add(a, uint32(eq+F<<2)))
	ar = cc - er
	if F != 0 {
		goto V
	}
	cj = 1073741823
	if uint32(ar-cj) < 3221225472 {
		T = cj
		goto t
	}
	ck = 1073741823
	es = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	et = *(*int32)(unsafe.Add(a, uint32(es)+52))
	cl = et + ar
	if uint32(ck) <= uint32(cl) {
		goto W
	}
	cm = cl
X:
	T = cm
t:
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = T
	cn = E + -11
	co = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, cn, co, E+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = cf
	cp = E + -22
	m.StepsLeft = b - 1
	Fn2728(m, cp, co, E+-48)
	a = m.M
	b = m.StepsLeft
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	m.StepsLeft = b - 1
	ew = Fn1116(m, e, ev, eu, cf, T, 192, q)
	a = m.M
	b = m.StepsLeft
	if ew != 0 {
		goto Y
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cq != 0 {
		goto Z
	}
	at = as
aa:
	if at != cd {
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
u:
	m.G0 = q - -64
	goto r
ad:
	m.StepsLeft = b - 1
	el = Fn3359(m, h, d+-8, 2)
	a = m.M
	b = m.StepsLeft
	if el == 0 {
		goto r
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	cb = em
	goto s
a:
	u = 0
	goto b
ae:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 277, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
K:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g+(ay+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(az)
	aE = az
	H = ax
	aa = ay
	goto L
af:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if ek != 9 {
		goto J
	}
	goto ae
q:
	if aq == 0 {
		goto ad
	}
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aq - b8
	b9 = (b7 + b8) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(g+b9<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(ca)
	cb = ca
	goto s
c:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bZ != 0 {
		goto ag
	}
	b2 = d + -8
	m.StepsLeft = b - 1
	eg = Fn3359(m, h, b2, 2)
	a = m.M
	b = m.StepsLeft
	if eg == 0 {
		goto a
	}
	b3 = b2
ah:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if eh == 3 {
		goto af
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	b4 = 1
	b5 = ei + b4
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = b5
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b6 = (ej - b4) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = b6
	aq = b5
	b7 = b6
	goto q
v:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cw = *(*int64)(unsafe.Add(a, uint32(w+ed<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cw
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cw
	bY = 0
	m.StepsLeft = b - 1
	ee = Fn2867(m, l0, k, f, d+-40, bY)
	a = m.M
	b = m.StepsLeft
	if ee == bY {
		goto a
	}
	goto c
w:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cv = *(*int64)(unsafe.Add(a, uint32(w+eb<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cv
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cv
	m.StepsLeft = b - 1
	ec = Fn2867(m, l0, o, f, d+-56, 0)
	a = m.M
	b = m.StepsLeft
	if ec != 0 {
		goto c
	}
	goto a
x:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cu = *(*int64)(unsafe.Add(a, uint32(w+d0<<5)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cu
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cu
	bP = 0
	m.StepsLeft = b - 1
	d1 = Fn2867(m, l0, p, f, d+-48, bP)
	a = m.M
	b = m.StepsLeft
	if d1 == bP {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bQ != 0 {
		goto ai
	}
	bT = d + -8
	bU = 0
	m.StepsLeft = b - 1
	d3 = Fn3359(m, h, bT, bU)
	a = m.M
	b = m.StepsLeft
	if d3 == bU {
		goto y
	}
	bV = bT
aj:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if d4 == 110 {
		goto y
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = d5 + bW
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (d6 - bW) & 3
y:
	if f == 1 {
		goto ak
	}
al:
	ap = 0
	m.StepsLeft = b - 1
	ea = Fn2907(m, l0, ap, l2, 1, ap)
	a = m.M
	b = m.StepsLeft
	if ea == ap {
		goto a
	}
	goto c
am:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(bM)+168))
	*(*int32)(unsafe.Add(a, uint32(bM)+168)) = dY + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	goto x
an:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(bL)+168))
	*(*int32)(unsafe.Add(a, uint32(bL)+168)) = dX + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	goto w
ao:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(bK)+168))
	*(*int32)(unsafe.Add(a, uint32(bK)+168)) = dW + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	goto v
M:
	if H != 0 {
		goto ap
	}
	aI = d + -8
	aJ = 0
	m.StepsLeft = b - 1
	cI = Fn3359(m, h, aI, aJ)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cI == aJ {
		I = aK
		goto z
	}
	aL = aI
	ab = aK
aq:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if cJ == 9 {
		I = ab
		goto z
	}
	aM = 1
	aN = ab + aM
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aN
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (cK - aM) & 3
	I = aN
z:
	if I != 0 {
		goto ar
	}
	aR = 0
	m.StepsLeft = b - 1
	cM = Fn3359(m, h, d+-24, aR)
	a = m.M
	b = m.StepsLeft
	if cM == aR {
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	j = cN
as:
	aS = 28
	aT = 255
	if base.B2i32(uint32((j-aS)&aT) < uint32(aS))|base.B2i32(uint32((j-73)&aT) < 6) != 0 {
		goto d
	}
	aU = 255
	aV = j & aU
	if base.B2i32(aV == 17)|base.B2i32(uint32((j-56)&aU) < 16) != 0 {
		goto d
	}
	switch aV - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto d
	default:
	}
	if uint32((j-25)&255) < 3 {
		goto d
	}
	aW = j & 255
	if uint32(aW) <= 125 {
		goto at
	}
	aX = 8573029
au:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aX
	m.StepsLeft = b - 1
	Fn11114(m, l0, 258, d+-32, 1)
	a = m.M
	b = m.StepsLeft
	u = 0
	goto b
ap:
	aF = 1
	aG = H - aF
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aG
	aH = (aa + aF) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aH
	aL = g + aH<<5
	ab = aG
	goto aq
ar:
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = I - aO
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aP = (cL + aO) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g+aP<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(aQ)
	j = aQ
	goto as
d:
	cP = m.G0
	r = cP - 32
	m.G0 = r
	aY = l0 + 624
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	a0 = aZ << 5
	J = aY + a0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if uint32((K-17)&255) <= 1 {
		goto av
	}
	m.StepsLeft = b - 1
	cX = Fn3364(m, K&255)
	a = m.M
	b = m.StepsLeft
	a5 = K
	a6 = a0
	y = cX
aw:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+a6+628)))
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+5)))
	if cZ&1 == 0 {
		goto ax
	}
ay:
	if y == 536871040 {
		goto az
	}
	if y != 536870925 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 8432773
	m.StepsLeft = b - 1
	c1 = Fn2688(m, l0, ae, 171, r)
	a = m.M
	b = m.StepsLeft
	if c1 == 0 {
		goto i
	}
	k = 536870925
j:
	m.G0 = r + 32
	if k == 536870925 {
		goto ao
	}
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = k
	goto v
at:
	cO = *(*int32)(unsafe.Add(a, uint32(aW<<2)+uint32(_consts[18])))
	aX = cO
	goto au
aA:
	m.StepsLeft = b - 1
	Fn10874(m, ac, a2)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
av:
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(J)+8))
	L = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if L&-268435456 == 268435456 {
		goto aB
	}
	ad = L & -268238848
	if ad != 537001984 {
		goto aC
	}
	x = 2
e:
	if x != cR-cQ {
		goto aD
	}
	a3 = K
aE:
	a4 = aZ << 5
	cW = *(*int32)(unsafe.Add(a, uint32(aY+a4)+16))
	a5 = a3
	a6 = a4
	y = cW
	goto aw
aB:
	ac = L & 268435455
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+276))
	if uint32(a2) <= uint32(ac) {
		goto aA
	}
	cS = *(*int32)(unsafe.Add(a, uint32(a1)+272))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+ac<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	x = cU
	goto e
aF:
	x = 3
	goto e
aC:
	if ad == 536936448 {
		x = 1
		goto e
	}
	if ad != 536870912 {
		goto aF
	}
	cV = *(*int32)(unsafe.Add(a, uint32(L&65535*12)+uint32(_consts[19])))
	x = cV
	goto e
aD:
	a3 = 126
	goto aE
i:
	k = 0
	goto j
az:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 8482065
	m.StepsLeft = b - 1
	c3 = Fn2688(m, l0, ae, 171, r+16)
	a = m.M
	b = m.StepsLeft
	if c3 != 0 {
		k = 536871040
		goto j
	}
	goto i
A:
	m.StepsLeft = b - 1
	c2 = Fn2679(m, l0, y, ae, l2, a5&255)
	a = m.M
	b = m.StepsLeft
	if c2 == 0 {
		goto i
	}
	k = y
	goto j
ax:
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+33)))
	if c0&64 == 0 {
		goto A
	}
	goto ay
P:
	dH = m.G0
	t = dH - 32
	m.G0 = t
	bA = l0 + 624
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bC = bB << 5
	Q = bA + bC
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if uint32((R-17)&255) <= 1 {
		goto aG
	}
	m.StepsLeft = b - 1
	dP = Fn3364(m, R&255)
	a = m.M
	b = m.StepsLeft
	bH = R
	bI = bC
	D = dP
aH:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+bI+628)))
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+5)))
	if dR&1 == 0 {
		goto aI
	}
aJ:
	if D == 536871040 {
		goto aK
	}
	if D != 536870925 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 8432773
	m.StepsLeft = b - 1
	dT = Fn2688(m, l0, ao, 171, t)
	a = m.M
	b = m.StepsLeft
	if dT == 0 {
		goto k
	}
	p = 536870925
l:
	m.G0 = t + 32
	if p == 536870925 {
		goto am
	}
	if p == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = p
	goto x
O:
	ds = m.G0
	s = ds - 32
	m.G0 = s
	bq = l0 + 624
	br = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bs = br << 5
	N = bq + bs
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if uint32((O-17)&255) <= 1 {
		goto aL
	}
	m.StepsLeft = b - 1
	dA = Fn3364(m, O&255)
	a = m.M
	b = m.StepsLeft
	bx = O
	by = bs
	B = dA
aM:
	al = *(*int32)(unsafe.Add(a, uint32(l0+by+628)))
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+5)))
	if dC&1 == 0 {
		goto aN
	}
aO:
	if B == 536871040 {
		goto aP
	}
	if B != 536870925 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 8432773
	m.StepsLeft = b - 1
	dE = Fn2688(m, l0, al, 171, s)
	a = m.M
	b = m.StepsLeft
	if dE == 0 {
		goto m
	}
	o = 536870925
n:
	m.G0 = s + 32
	if o == 536870925 {
		goto an
	}
	if o == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = o
	goto w
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if a8 != 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	c9 = Fn3359(m, h, d+-17, 1)
	a = m.M
	b = m.StepsLeft
	if c9 == 0 {
		goto a
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	bc = da
aR:
	i = bc & 255
	db = m.G0
	l = db - 32
	m.G0 = l
	switch i - 11 {
	case 0:
		goto aS
	default:
	case 2:
		goto aT
	}
	bd = 28
	af = 255
	if base.B2i32(uint32((i-bd)&af) < uint32(bd))|base.B2i32(uint32((i-73)&af) < 6)|(base.B2i32(i == 17)|base.B2i32(uint32((i-56)&af) < 16)) != 0 {
		goto o
	}
	switch i - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto o
	default:
	}
	if uint32((i-25)&255) < 3 {
		goto o
	}
	m.StepsLeft = b - 1
	de = Fn3366(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = de
	m.StepsLeft = b - 1
	Fn2644(m, l0, 258, l+16)
	a = m.M
	b = m.StepsLeft
	z = 0
f:
	m.G0 = l + 32
	if z == 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bi != 0 {
		goto aU
	}
	bl = d + -8
	m.StepsLeft = b - 1
	dk = Fn3359(m, h, bl, 1)
	a = m.M
	b = m.StepsLeft
	if dk == 0 {
		goto a
	}
	bm = bl
aV:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if dl != 110 {
		goto aW
	}
	if f == 1 {
		goto aX
	}
aY:
	bp = 0
	m.StepsLeft = b - 1
	dr = Fn2907(m, l0, bp, l2, 1, bp)
	a = m.M
	b = m.StepsLeft
	if dr != 0 {
		goto c
	}
	goto a
aQ:
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = a8 - a9
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ba = (c8 + a9) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ba
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g+ba<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bb)
	bc = bb
	goto aR
aT:
	m.StepsLeft = b - 1
	dd = Fn2939(m, l0, f, l2)
	a = m.M
	b = m.StepsLeft
	z = dd
	goto f
aS:
	m.StepsLeft = b - 1
	dc = Fn2938(m, l0, f, l2)
	a = m.M
	b = m.StepsLeft
	z = dc
	goto f
o:
	m.StepsLeft = b - 1
	n = Fn2681(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		z = n
		goto f
	}
	if n == 536870925 {
		goto aZ
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ag = dh << 5
	cs = *(*int64)(unsafe.Add(a, uint32(l0+ag+628)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = n
	if n == 536870934 {
		goto a0
	}
a1:
	if n == 536871040 {
		goto a2
	}
	bf = 15
a3:
	ah = ag
	ai = bf
D:
	ct = *(*int64)(unsafe.Add(a, uint32(l0+ah+628)))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ct
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ct
	bg = 0
	m.StepsLeft = b - 1
	di = Fn2867(m, l0, n, f, l+8, bg)
	a = m.M
	b = m.StepsLeft
	if di != 0 {
		goto a4
	}
	bh = bg
a5:
	z = bh
	goto f
aZ:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	df = *(*int32)(unsafe.Add(a, uint32(be)+168))
	*(*int32)(unsafe.Add(a, uint32(be)+168)) = df + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ah = dg << 5
	ai = 16
	goto D
a0:
	if base.I32_wrap_i64(int64(uint64(cs)>>32)) == base.I32_wrap_i64(cs)+5 {
		ah = ag
		ai = 19
		goto D
	}
	goto a1
a2:
	bf = 18
	goto a3
a4:
	bh = ai
	goto a5
aU:
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bi - bj
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bk = (dj + bj) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bk
	bm = g + bk<<5
	goto aV
aW:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bn = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dm + bn
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dn - bn) & 3
	goto c
aX:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(do)+8))
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(bo)+88)))
	dq = dp | 8
	*(*uint16)(unsafe.Add(a, uint32(bo)+88)) = uint16(dq)
	goto aY
a6:
	m.StepsLeft = b - 1
	Fn10874(m, aj, bu)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	dt = *(*int32)(unsafe.Add(a, uint32(N)+4))
	du = *(*int32)(unsafe.Add(a, uint32(N)+8))
	P = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if P&-268435456 == 268435456 {
		goto a7
	}
	ak = P & -268238848
	if ak != 537001984 {
		goto a8
	}
	A = 2
g:
	if A != du-dt {
		goto a9
	}
	bv = O
ba:
	bw = br << 5
	dz = *(*int32)(unsafe.Add(a, uint32(bq+bw)+16))
	bx = bv
	by = bw
	B = dz
	goto aM
a7:
	aj = P & 268435455
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+276))
	if uint32(bu) <= uint32(aj) {
		goto a6
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bt)+272))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+aj<<2)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	A = dx
	goto g
bb:
	A = 3
	goto g
a8:
	if ak == 536936448 {
		A = 1
		goto g
	}
	if ak != 536870912 {
		goto bb
	}
	dy = *(*int32)(unsafe.Add(a, uint32(P&65535*12)+uint32(_consts[19])))
	A = dy
	goto g
a9:
	bv = 126
	goto ba
m:
	o = 0
	goto n
aP:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 8482065
	m.StepsLeft = b - 1
	dG = Fn2688(m, l0, al, 171, s+16)
	a = m.M
	b = m.StepsLeft
	if dG != 0 {
		o = 536871040
		goto n
	}
	goto m
C:
	m.StepsLeft = b - 1
	dF = Fn2679(m, l0, B, al, l2, bx&255)
	a = m.M
	b = m.StepsLeft
	if dF == 0 {
		goto m
	}
	o = B
	goto n
aN:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(bz)+33)))
	if dD&64 == 0 {
		goto C
	}
	goto aO
bc:
	m.StepsLeft = b - 1
	Fn10874(m, am, bE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	dI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	S = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if S&-268435456 == 268435456 {
		goto bd
	}
	an = S & -268238848
	if an != 537001984 {
		goto be
	}
	C = 2
h:
	if C != dJ-dI {
		goto bf
	}
	bF = R
bg:
	bG = bB << 5
	dO = *(*int32)(unsafe.Add(a, uint32(bA+bG)+16))
	bH = bF
	bI = bG
	D = dO
	goto aH
bd:
	am = S & 268435455
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+276))
	if uint32(bE) <= uint32(am) {
		goto bc
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bD)+272))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+am<<2)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	C = dM
	goto h
bh:
	C = 3
	goto h
be:
	if an == 536936448 {
		C = 1
		goto h
	}
	if an != 536870912 {
		goto bh
	}
	dN = *(*int32)(unsafe.Add(a, uint32(S&65535*12)+uint32(_consts[19])))
	C = dN
	goto h
bf:
	bF = 126
	goto bg
k:
	p = 0
	goto l
aK:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 8482065
	m.StepsLeft = b - 1
	dV = Fn2688(m, l0, ao, 171, t+16)
	a = m.M
	b = m.StepsLeft
	if dV != 0 {
		p = 536871040
		goto l
	}
	goto k
B:
	m.StepsLeft = b - 1
	dU = Fn2679(m, l0, D, ao, l2, bH&255)
	a = m.M
	b = m.StepsLeft
	if dU == 0 {
		goto k
	}
	p = D
	goto l
aI:
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(bJ)+33)))
	if dS&64 == 0 {
		goto B
	}
	goto aJ
Q:
	dZ = *(*int32)(unsafe.Add(a, uint32(bN<<2)+uint32(_consts[18])))
	bO = dZ
	goto R
ai:
	bR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bQ - bR
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bS = (d2 + bR) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bS
	bV = g + bS<<5
	goto aj
ak:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(bX)+88)))
	d9 = d8 | 8
	*(*uint16)(unsafe.Add(a, uint32(bX)+88)) = uint16(d9)
	goto al
ag:
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bZ - b0
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b1 = (ef + b0) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = b1
	b3 = g + b1<<5
	goto ah
U:
	m.StepsLeft = b - 1
	Fn10874(m, F, ce)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eo = 1
	*(*uint8)(unsafe.Add(a, uint32(en)+73)) = uint8(eo)
	goto u
V:
	cg = 1073741823
	ch = ar + 1
	if uint32(cg) <= uint32(ch) {
		goto bi
	}
	ci = ch
bj:
	T = ci
	goto t
bi:
	ci = cg
	goto bj
W:
	cm = ck
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2729(m, l0, e, 195)
	a = m.M
	b = m.StepsLeft
	goto u
Z:
	U = as
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	if V != 0 {
		goto bl
	}
bm:
	cr = U + 4
	if uint32(cr) < uint32(as+cq<<2) {
		U = cr
		goto bk
	}
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	at = ez
	goto aa
bl:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(V)+28)))
	if ex&1 != 0 {
		goto bn
	}
bo:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto bm
bn:
	ey = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	Fn1062(m, ey)
	a = m.M
	b = m.StepsLeft
	goto bo
ab:
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
	goto ac
H:
	eA = *(*int32)(unsafe.Add(a, uint32(au)+104))
	*(*int32)(unsafe.Add(a, uint32(au)+104)) = eA - 1
	goto I
}
func Fn2943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bW, d, v, X, bX, bY, D, aH, Y, bZ, b0, Z, aa, aI, b1, o int32
	var aJ, aK, b2, aL, aM, b3, b4, ab, aN, aO, E, ac, b5, aP, ad, b6 int32
	var aQ, ae, b7, aR, af, b8, aS, ag, b9, aT, ah, ca, aU, aV, aW, cb int32
	var aX, aY, aZ, cc, cd, a0, ce, t, p, ai, a1, aj, cf, cg, i, ch int32
	var ci, cj, a2, ck, cl, a3, cm, j, cn, co, a4, a5, cp, a6, cq, a7 int32
	var a8, ak, a9, cr, cs, ba, ct, cu, cv, cw, cx, bb, bc, cy, cz, cA int32
	var cB, bd, cC, be, bf, bg, u, F, bh, cD, k, cE, cF, cG, bi, cH int32
	var bj, cI, bk, cJ, cK, cL, cM, al, bl, w, bm, cN, cO, cP, cQ, bn int32
	var cR, bo, cS, bp, cT, cU, bq, br, bs, bt, cV, bu, l, cW, bv, am int32
	var cX, cY, G, an, bw, bx, cZ, c0, H, by, ao, ap, bz, c1, c2, c3 int32
	var bA, c4, aq, c5, c6, c7, c8, ar, n, bB, e, q, f, x, c9, y int32
	var da, z, db, I, dc, J, bC, K, as, bD, bE, L, at, dd, au, N int32
	var av, aw, bF, bG, r, s, g, A, de, B, df, C, dg, O, dh, P int32
	var bH, Q, ax, bI, bJ, R, ay, di, az, S, aA, aB, bK, dj, bL, T int32
	var dk, aC, h, bM, bN, dl, bO, bP, dm, bQ, dn, do, bR, dp, aD, dq int32
	var U, bS, aE, dr, ds, bT, dt, du, bU, dv, V, dw, W, dx, bV, c int32
	var aF, dy int32
	var aG, dz int64
	_, _ = dd, di
	bW = m.G0
	d = bW - 48
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if X == 0 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(X)+104))
	*(*int32)(unsafe.Add(a, uint32(X)+104)) = bY + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(D)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if Y == 0 {
		Z = aH
		aa = D
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)+104))
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)+108))
	if uint32(b0) <= uint32(bZ) {
		aI = D
		goto m
	}
	Z = aH
	aa = D
e:
	if uint32(Z) < uint32(d) {
		goto n
	}
	aI = aa
m:
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(aI)+72)) = uint8(b1)
	c = 0
a:
	aF = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if aF != 0 {
		goto o
	}
p:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
n:
	o = l0 + 936
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aJ != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	b3 = Fn3359(m, o, d+31, 1)
	a = m.M
	b = m.StepsLeft
	if b3 == 0 {
		goto r
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	ab = b4
s:
	aN = l0 + 628
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aG = *(*int64)(unsafe.Add(a, uint32(aN+aO<<5)))
	E = base.I32_wrap_i64(aG)
	switch ab&255 - 6 {
	case 0, 1:
		goto t
	default:
		bu = ab
	case 12:
		goto u
	case 39:
		goto v
	case 52:
		goto w
	case 93:
		goto x
	case 94:
		goto y
	case 99:
		goto z
	case 100:
		goto A
	case 101:
		goto B
	case 102:
		goto C
	}
D:
	m.StepsLeft = b - 1
	l = Fn2935(m, l0, l1, l2, bu&255, l3)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto E
	}
	c = 0
	goto a
l:
	bX = *(*int32)(unsafe.Add(a, uint32(v)+92))
	Z = bX
	aa = v
	goto e
q:
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aJ - aK
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aL = (b2 + aK) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aL<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(aM)
	ab = aM
	goto s
r:
	c = 0
	goto a
F:
	bV = 0
	m.StepsLeft = b - 1
	Fn11114(m, o, 134, bV, 1)
	a = m.M
	b = m.StepsLeft
	c = bV
	goto a
G:
	dw = m.G0
	W = dw - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(W))) = H
	m.StepsLeft = b - 1
	dx = Fn10873(m, 8584077, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = dx
	base.Wasm_trap_unreachable()
	for {
	}
H:
	c = 0
	goto a
I:
	m.StepsLeft = b - 1
	Fn2623(m, l0, ai, 165, 0)
	a = m.M
	b = m.StepsLeft
	c = t
	goto a
E:
	G = l0 + 624
	an = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bw = G + an<<5
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bx != 0 {
		goto J
	}
	aq = 0
	m.StepsLeft = b - 1
	c5 = Fn3359(m, o, d+32, aq)
	a = m.M
	b = m.StepsLeft
	if c5 == aq {
		c = aq
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	c7 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ar = c8
	n = c7
	bB = c6 + 1
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ar - 1) & 3
	e = l0 + 88
	q = *(*int32)(unsafe.Add(a, uint32(e)+532))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(q) < uint32(f) {
		goto L
	}
	m.StepsLeft = b - 1
	Fn10874(m, q, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	if cW&8 != 0 {
		goto N
	}
	am = 0
	m.StepsLeft = b - 1
	cX = Fn2943(m, l0, l1, l2, l3, am)
	a = m.M
	b = m.StepsLeft
	if cX == am {
		c = am
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cY)+156)) = E
	c = 34
	goto a
w:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	al = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	bl = al & 16384
	w = 0
	bm = al & 6
	if base.B2i32(al&2 == w)|base.B2i32(base.B2i32(bm == w)|base.B2i32(bl == w) == w) == w {
		goto O
	}
	br = bm
	bs = bl
P:
	if br != 0 {
		goto Q
	}
	bt = 0
R:
	if bt != 0 {
		goto M
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	bu = cV
	goto D
v:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cy != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	cA = Fn3359(m, o, d+32, 1)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		goto H
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cB + bd
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	be = (cC - bd) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = be
	bf = be
T:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+(bf<<5+32)&96+628)))
	u = 0
	m.StepsLeft = b - 1
	F = Fn2943(m, l0, l1, 1, u, u)
	a = m.M
	b = m.StepsLeft
	if F == u {
		c = u
		goto a
	}
	if uint32(F-15) <= 4 {
		goto U
	}
	if uint32(F-25) <= 1 {
		goto V
	}
	bj = 34
	if F != 27 {
		c = bj
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(bk)+33)))
	cK = cJ & 65023
	*(*uint16)(unsafe.Add(a, uint32(bk)+33)) = uint16(cK)
	c = bj
	goto a
u:
	if l4 != 0 {
		goto W
	}
	bc = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 320, bc, 1)
	a = m.M
	b = m.StepsLeft
	c = bc
	goto a
t:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aV != 0 {
		goto X
	}
	aZ = 0
	m.StepsLeft = b - 1
	cc = Fn3359(m, o, d+32, 1)
	a = m.M
	b = m.StepsLeft
	if cc == aZ {
		c = aZ
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	a0 = cd
Y:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dz = *(*int64)(unsafe.Add(a, uint32(aN+ce<<5)))
	t = 0
	m.StepsLeft = b - 1
	p = Fn2935(m, l0, l1, 1, a0, t)
	a = m.M
	b = m.StepsLeft
	if p == t {
		c = t
		goto a
	}
	ai = base.I32_wrap_i64(dz)
	if uint32(p-15) <= 4 {
		goto Z
	}
	if p == 27 {
		goto aa
	}
	if (p-21)&-7 == 0 {
		goto c
	}
	if p != 13 {
		goto I
	}
	a3 = 0
	cm = m.G0
	j = cm - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ai
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(a3)
	m.StepsLeft = b - 1
	cn = Fn2739(m, l0, j+4, 165, j+12)
	a = m.M
	b = m.StepsLeft
	co = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if 3 <= uint32(co) {
		goto ab
	}
	m.G0 = j + 16
	if cn == 0 {
		c = t
		goto a
	}
c:
	c = 1
	goto a
z:
	ah = 0
	m.StepsLeft = b - 1
	ca = Fn2943(m, l0, l1, 1, ah, ah)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		goto ac
	}
	aU = ah
ad:
	c = aU
	goto a
y:
	ag = 0
	m.StepsLeft = b - 1
	b9 = Fn2943(m, l0, l1, 1, ag, ag)
	a = m.M
	b = m.StepsLeft
	if b9 != 0 {
		goto ae
	}
	aT = ag
af:
	c = aT
	goto a
x:
	af = 0
	m.StepsLeft = b - 1
	b8 = Fn2943(m, l0, l1, 1, af, af)
	a = m.M
	b = m.StepsLeft
	if b8 != 0 {
		goto ag
	}
	aS = af
ah:
	c = aS
	goto a
C:
	ae = 0
	m.StepsLeft = b - 1
	b7 = Fn2943(m, l0, l1, 1, ae, ae)
	a = m.M
	b = m.StepsLeft
	if b7 != 0 {
		goto ai
	}
	aR = ae
aj:
	c = aR
	goto a
B:
	ad = 0
	m.StepsLeft = b - 1
	b6 = Fn2943(m, l0, l1, 1, ad, ad)
	a = m.M
	b = m.StepsLeft
	if b6 != 0 {
		goto ak
	}
	aQ = ad
al:
	c = aQ
	goto a
A:
	ac = 0
	m.StepsLeft = b - 1
	b5 = Fn2943(m, l0, l1, 1, ac, ac)
	a = m.M
	b = m.StepsLeft
	if b5 != 0 {
		goto am
	}
	aP = ac
an:
	c = aP
	goto a
am:
	aP = 34
	goto an
ak:
	aQ = 34
	goto al
ai:
	aR = 34
	goto aj
ag:
	aS = 34
	goto ah
ae:
	aT = 34
	goto af
ac:
	aU = 34
	goto ad
X:
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aV - aW
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aX = (cb + aW) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aX<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(aY)
	a0 = aY
	goto Y
Z:
	if p == 16 {
		goto ao
	}
	a1 = 0
ap:
	if p == 18 {
		goto aq
	}
	aj = a1
ar:
	if aj == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	cf = 0
	cg = m.G0
	i = cg - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ai
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(cf)
	m.StepsLeft = b - 1
	ch = Fn2739(m, l0, i+4, 171, i+12)
	a = m.M
	b = m.StepsLeft
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if 3 <= uint32(ci) {
		goto as
	}
	m.G0 = i + 16
	if ch != 0 {
		goto c
	}
	c = t
	goto a
ao:
	a1 = 8432773
	goto ap
aq:
	aj = 8482065
	goto ar
as:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+33)))
	cl = ck & 65023
	*(*uint16)(unsafe.Add(a, uint32(a2)+33)) = uint16(cl)
	c = 1
	goto a
ab:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
W:
	a4 = l0 + aO<<5
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+624)))
	if uint32((a5-17)&255) <= 1 {
		goto at
	}
	a6 = (a5 - 25) & 255
	if uint32(a6) <= 81 {
		goto au
	}
	a7 = 0
av:
	a8 = a7
aw:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+43)) = uint8(ak)
	*(*uint16)(unsafe.Add(a, uint32(d)+41)) = uint16(ak)
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(a9)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aG
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(ba)+160))
	cu = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cw
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aG
	m.StepsLeft = b - 1
	cx = Fn3150(m, cr, cs, a8, a9, ct, cv, d+16)
	a = m.M
	b = m.StepsLeft
	if cx != 0 {
		goto ax
	}
	bb = ak
ay:
	c = bb
	goto a
at:
	cp = *(*int32)(unsafe.Add(a, uint32(a4+624)+16))
	a8 = cp
	goto aw
au:
	cq = *(*int32)(unsafe.Add(a, uint32(a6<<2)+uint32(_consts[20])))
	a7 = cq
	goto av
ax:
	bb = 20
	goto ay
S:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bf = cz
	goto T
U:
	bh = 0
	cD = m.G0
	k = cD - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bg
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(bh)
	m.StepsLeft = b - 1
	cE = Fn2739(m, l0, k+4, 207, k+12)
	a = m.M
	b = m.StepsLeft
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if 3 <= uint32(cF) {
		goto az
	}
	m.G0 = k + 16
	if cE == 0 {
		c = u
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = cH | 4096
	c = 34
	goto a
az:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn2623(m, l0, bg, 228, 0)
	a = m.M
	b = m.StepsLeft
	c = u
	goto a
O:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	m.StepsLeft = b - 1
	cP = m.T0[cO].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+26)))
	if cQ != 0 {
		cR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		bo = *(*int32)(unsafe.Add(a, uint32(cR)+8))
		cS = *(*int32)(unsafe.Add(a, uint32(bo)+4))
		bp = 16384
		*(*int32)(unsafe.Add(a, uint32(bo)+4)) = cS | bp
		cT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		cU = *(*int32)(unsafe.Add(a, uint32(cT)+8))
		bq = *(*int32)(unsafe.Add(a, uint32(cU)+4))
		br = bq & 6
		bs = bq & bp
		goto P
	}
	bn = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 148, bn, 1)
	a = m.M
	b = m.StepsLeft
	c = bn
	goto a
Q:
	bt = bs
	goto R
N:
	bv = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 145, bv, 1)
	a = m.M
	b = m.StepsLeft
	c = bv
	goto a
f:
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(T)
	if uint32((T-8)&255) < 254 {
		goto aA
	}
	dk = m.G0
	aC = dk - 16
	m.G0 = aC
	h = o - 936
	bM = *(*int32)(unsafe.Add(a, uint32(h)+756))
	if bM != 0 {
		goto aB
	}
	bP = aC + 15
	m.StepsLeft = b - 1
	dm = Fn3359(m, o, bP, 0)
	a = m.M
	b = m.StepsLeft
	if dm == 0 {
		goto g
	}
	bQ = bP
aC:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if dn == T&255 {
		goto g
	}
	do = *(*int32)(unsafe.Add(a, uint32(h)+756))
	bR = 1
	*(*int32)(unsafe.Add(a, uint32(h)+756)) = do + bR
	dp = *(*int32)(unsafe.Add(a, uint32(h)+752))
	*(*int32)(unsafe.Add(a, uint32(h)+752)) = (dp - bR) & 3
g:
	m.G0 = aC + 16
	aD = 0
	dq = m.G0
	U = dq - 16
	m.G0 = U
	if uint32(l-15) <= 4 {
		goto aD
	}
	if l == 27 {
		goto aE
	}
	if (l-21)&-7 == 0 {
		goto b
	}
	if l != 13 {
		goto aF
	}
	bU = 0
	m.StepsLeft = b - 1
	dv = Fn2688(m, l0, E, 165, bU)
	a = m.M
	b = m.StepsLeft
	if dv == bU {
		V = aD
		goto d
	}
b:
	V = 1
d:
	m.G0 = U + 16
	c = V
	goto a
J:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	H = cZ - c0
	by = H + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(ao) <= uint32(by) {
		goto F
	}
	if uint32(ao) <= uint32(H) {
		goto G
	}
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c1 = *(*int32)(unsafe.Add(a, uint32(bz+H<<2)))
	if uint32(ap) < uint32(c1) {
		goto aG
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bz+by<<2)))
	if !(uint32(c2) <= uint32(ap)) {
		c3 = int32(*(*uint8)(unsafe.Add(a, uint32(G+(an+1)&3<<5))))
		T = c3
		goto f
	}
aG:
	bA = (an + 1) & 3
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(G+bA<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(c4)
	ar = bA
	n = ap
	bB = bx
	goto K
h:
	bG = G + ar<<5
	r = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	s = *(*int32)(unsafe.Add(a, uint32(e)+532))
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(s) < uint32(g) {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn10874(m, s, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	Fn10874(m, L, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.StepsLeft = b - 1
	Fn10874(m, I, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	Fn10874(m, z, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	m.StepsLeft = b - 1
	Fn10874(m, y, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(x+q<<2)))
	if uint32(c9) <= uint32(n) {
		goto aM
	}
	J = 0
aN:
	bC = f - 2
	if uint32(bC) <= uint32(J) {
		goto aO
	}
	K = J
	as = bC
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = 1
	bE = int32(uint32(as-K)>>(uint(bD)%32)) + K
	L = bE + bD
	if uint32(f) <= uint32(L) {
		goto aI
	}
	at = *(*int32)(unsafe.Add(a, uint32(x+L<<2)))
	dd = base.B2i32(uint32(n) < uint32(at))
	if uint32(n) < uint32(at) {
		goto aQ
	}
	au = as
aR:
	if uint32(n) < uint32(at) {
		goto aS
	}
	N = L
aT:
	if uint32(N) < uint32(au) {
		K = N
		as = au
		goto aP
	}
	av = N
aU:
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = av
	aw = av
i:
	bF = aw
	goto h
aM:
	y = q + 1
	if uint32(f) <= uint32(y) {
		goto aL
	}
	da = *(*int32)(unsafe.Add(a, uint32(x+y<<2)))
	if uint32(n) < uint32(da) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = y
	z = q + 2
	if uint32(f) <= uint32(z) {
		goto aK
	}
	db = *(*int32)(unsafe.Add(a, uint32(x+z<<2)))
	if uint32(n) < uint32(db) {
		aw = y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = z
	I = q + 3
	if uint32(f) <= uint32(I) {
		goto aJ
	}
	dc = *(*int32)(unsafe.Add(a, uint32(x+I<<2)))
	if uint32(n) < uint32(dc) {
		aw = z
		goto i
	}
	J = I
	goto aN
aV:
	bF = q
	goto h
aO:
	av = J
	goto aU
aQ:
	au = bE
	goto aR
aS:
	N = K
	goto aT
j:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if bK != bF {
		goto aW
	}
	bL = dj
aX:
	T = bL
	goto f
aY:
	m.StepsLeft = b - 1
	Fn10874(m, R, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	m.StepsLeft = b - 1
	Fn10874(m, O, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.StepsLeft = b - 1
	Fn10874(m, C, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.StepsLeft = b - 1
	Fn10874(m, B, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = *(*int32)(unsafe.Add(a, uint32(A+s<<2)))
	if uint32(de) <= uint32(r) {
		goto a2
	}
	P = 0
a3:
	bH = g - 2
	if uint32(bH) <= uint32(P) {
		goto a4
	}
	Q = P
	ax = bH
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 1
	bJ = int32(uint32(ax-Q)>>(uint(bI)%32)) + Q
	R = bJ + bI
	if uint32(g) <= uint32(R) {
		goto aY
	}
	ay = *(*int32)(unsafe.Add(a, uint32(A+R<<2)))
	di = base.B2i32(uint32(r) < uint32(ay))
	if uint32(r) < uint32(ay) {
		goto a6
	}
	az = ax
a7:
	if uint32(r) < uint32(ay) {
		goto a8
	}
	S = R
a9:
	if uint32(S) < uint32(az) {
		Q = S
		ax = az
		goto a5
	}
	aA = S
ba:
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = aA
	aB = aA
k:
	bK = aB
	goto j
a2:
	B = s + 1
	if uint32(g) <= uint32(B) {
		goto a1
	}
	df = *(*int32)(unsafe.Add(a, uint32(A+B<<2)))
	if uint32(r) < uint32(df) {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = B
	C = s + 2
	if uint32(g) <= uint32(C) {
		goto a0
	}
	dg = *(*int32)(unsafe.Add(a, uint32(A+C<<2)))
	if uint32(r) < uint32(dg) {
		aB = B
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = C
	O = s + 3
	if uint32(g) <= uint32(O) {
		goto aZ
	}
	dh = *(*int32)(unsafe.Add(a, uint32(A+O<<2)))
	if uint32(r) < uint32(dh) {
		aB = C
		goto k
	}
	P = O
	goto a3
bb:
	bK = s
	goto j
a4:
	aA = P
	goto ba
a6:
	az = bJ
	goto a7
a8:
	S = Q
	goto a9
aW:
	bL = 1
	goto aX
aA:
	c = l
	goto a
aB:
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(h)+756)) = bM - bN
	dl = *(*int32)(unsafe.Add(a, uint32(h)+752))
	bO = (dl + bN) & 3
	*(*int32)(unsafe.Add(a, uint32(h)+752)) = bO
	bQ = h + bO<<5 + 624
	goto aC
aF:
	m.StepsLeft = b - 1
	Fn2623(m, l0, E, 165, 0)
	a = m.M
	b = m.StepsLeft
	V = aD
	goto d
aD:
	if l == 16 {
		goto bc
	}
	bS = 0
bd:
	if l == 18 {
		goto be
	}
	aE = bS
bf:
	if aE == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aE
	m.StepsLeft = b - 1
	dr = Fn2688(m, l0, E, 171, U)
	a = m.M
	b = m.StepsLeft
	if dr != 0 {
		goto b
	}
	V = aD
	goto d
bc:
	bS = 8432773
	goto bd
be:
	aE = 8482065
	goto bf
aE:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(bT)+33)))
	du = dt & 65023
	*(*uint16)(unsafe.Add(a, uint32(bT)+33)) = uint16(du)
	goto b
o:
	dy = *(*int32)(unsafe.Add(a, uint32(aF)+104))
	*(*int32)(unsafe.Add(a, uint32(aF)+104)) = dy - 1
	goto p
}
func Fn3864(m *base.Module, l0 int32, l1 int32) int32 {
	var T uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b2, c, b3, aC, F, d, u, v, aD, g, b4, w, aE, aF, G, aG int32
	var U, V, aH, aI, aJ, aK, b5, aL, aM, aN, aO, W, X, Y, aP, b6 int32
	var aQ, aR, aS, aT, h, b7, b8, b9, ca, x, cb, y, H, aU, Z, aa int32
	var aV, aW, aX, aY, cc, aZ, a0, a1, a2, ab, ac, ad, a3, cd, a4, a5 int32
	var a6, a7, z, a8, a9, ce, cf, cg, i, ba, ch, bb, ci, cj, ck, cl int32
	var bc, ae, o, bd, cm, cn, co, cp, cq, cr, cs, I, ct, cu, af, be int32
	var cv, cw, cx, cy, A, ag, cz, bf, bg, bh, cA, f, cB, ah, ai, cC int32
	var bi, bj, bk, bl, bm, bn, j, cD, J, B, aj, cE, C, K, cF, L int32
	var cG, cH, p, cI, bo, cJ, cK, cL, bp, cM, bq, k, cN, cO, cP, br int32
	var ak, q, bs, cQ, cR, cS, cT, cU, cV, cW, N, cX, cY, al, bt, cZ int32
	var c0, c1, c2, D, am, c3, l, bu, n, O, c4, an, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, r, ao, df, P, e, bv, dg, dh, bw, bx int32
	var ap, by, di, bz, Q, aq, bA, ar, as, bB, bC, bD, at, bE, bF, au int32
	var bG, av, aw, ax, dj, bH, bI, ay, dk, bJ, bK, dl, bL, dm, bM, az int32
	var dn, do, dp, dq, bN, dr, ds, dt, bO, du, dv, bP, R, s, dw, E int32
	var dx, bQ, t, bR, dy, dz, bS, bT, dA, aA, bU, bV, dB, dC, S, dD int32
	var bW, bX, dE, aB, dF, dG, dH, dI, bY, dJ, bZ, b0 int32
	var b1, dK int64
	_, _, _, _, _ = cg, cx, cL, c1, dH
	b2 = m.G0
	c = b2 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if b3 == 1 {
		goto r
	}
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bn)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if j != 0 {
		goto s
	}
	J = 0
t:
	B = j + J<<2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	aj = B + J<<3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	if j == 0 {
		L = B
		goto j
	}
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1 < uint32(cE) {
		L = B
		goto j
	}
	C = J<<2 + j + 8
	K = j + 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aj) <= uint32(C) {
		goto v
	}
	cF = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(cF) < 2 {
		C = C + 8
		K = K + 4
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	L = C
j:
	cG = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(cG)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 32
	if aj != L {
		goto w
	}
x:
	E = c + 4
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(E)+20)))
	if dx != 1 {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dK = *(*int64)(unsafe.Add(a, uint32(bQ)+8))
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = dK + 256
	t = *(*int32)(unsafe.Add(a, uint32(E)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(t)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	bS = 32 - dz
	bT = int32(1) << (uint(bS) % 32)
	dA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if dA != 0 {
		goto y
	}
	aA = 0
z:
	if uint32(bR+dy) < uint32(int32(uint32(aA*3)>>2)) {
		goto d
	}
	bU = 2
	if uint32(bR) < uint32(int32(uint32(aA)>>(uint(bU)%32))) {
		goto A
	}
	bV = bT
B:
	m.StepsLeft = b - 1
	dB = Fn3862(m, t, bV)
	a = m.M
	b = m.StepsLeft
	if dB != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3866(m, t)
	a = m.M
	b = m.StepsLeft
d:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(E)+21)))
	if dC != 1 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(S)+20))
	bW = dD << 2
	if 12 <= uint32(bW) {
		goto C
	}
	aB = 4
D:
	dF = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if dF == 0 {
		goto e
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if int32(uint32(aB)>>(uint(32-dG)%32)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	dH = Fn3862(m, S, aB)
	a = m.M
	b = m.StepsLeft
e:
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bY = dI
E:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	bZ = 1
	b0 = dJ ^ bZ | base.B2i32(bY != 0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(b0)
	m.G0 = c + 32
	m.StepsLeft = b
	return (b0 ^ -1) & bZ
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if aC == 0 {
		goto F
	}
	d = F
	u = F
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = c + 4
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if b4 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+48))
	aE = -2
	aF = v * -480352335
	if uint32(aF) <= 1 {
		goto H
	}
	G = aF & aE
I:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	U = int32(uint32(G) >> (uint(aG) % 32))
	V = *(*int32)(unsafe.Add(a, uint32(w+U<<2)))
	if V == 0 {
		goto c
	}
	aH = 32 - aG
	if w != 0 {
		goto J
	}
	aI = 0
K:
	aJ = w + aI<<2
	if G == V&-2 {
		goto L
	}
M:
	aL = -1
	aM = int32(int64(aL<<(uint(aH)%32)) ^ int64(aL))
	aN = aM & (U + 1)
	aO = *(*int32)(unsafe.Add(a, uint32(w+aN<<2)))
	if aO == 0 {
		goto c
	}
	W = 2
	X = aO
	Y = aN
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == X&-2 {
		goto O
	}
P:
	aQ = (W + Y) & aM
	aR = *(*int32)(unsafe.Add(a, uint32(w+aQ<<2)))
	if aR != 0 {
		W = W + 1
		X = aR
		Y = aQ
		goto N
	}
c:
	h = 1
	b7 = 0
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if b8&h == b7 {
		f = h
		goto a
	}
	b9 = 0
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	x = ca & -8
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	cb = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if cb == b9 {
		f = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if x != 0 {
		goto Q
	}
	H = -2
R:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	Z = int32(uint32(H) >> (uint(aU) % 32))
	aa = *(*int32)(unsafe.Add(a, uint32(y+Z<<2)))
	if aa == 0 {
		f = h
		goto a
	}
	aV = 32 - aU
	if y != 0 {
		goto S
	}
	aW = 0
T:
	aX = y + aW<<2
	if H == aa&-2 {
		goto U
	}
V:
	aZ = -1
	a0 = int32(int64(aZ<<(uint(aV)%32)) ^ int64(aZ))
	a1 = a0 & (Z + 1)
	a2 = *(*int32)(unsafe.Add(a, uint32(y+a1<<2)))
	if a2 == 0 {
		f = h
		goto a
	}
	ab = 2
	ac = a2
	ad = a1
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == ac&-2 {
		goto X
	}
Y:
	a4 = (ab + ad) & a0
	a5 = *(*int32)(unsafe.Add(a, uint32(y+a4<<2)))
	if a5 != 0 {
		ab = ab + 1
		ac = a5
		ad = a4
		goto W
	}
	f = h
a:
	if f == 0 {
		goto Z
	}
	ah = u
aa:
	ai = d + 4
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ai != cC+bi<<2 {
		d = ai
		u = ah
		goto G
	}
	bj = ai
	bk = bi
	bl = ah
ab:
	bm = bk - (bj-bl)>>2
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bm
	bY = bm
	goto E
F:
	bj = F + aC<<2
	bk = 0
	bl = F
	goto ab
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ce = *(*int32)(unsafe.Add(a, uint32(a9)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	m.StepsLeft = b - 1
	cg = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, a9, z+4, 8500852)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ba != 0 {
		goto ac
	}
	bb = 0
ad:
	ci = 0
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if cj&1 != 0 {
		goto ae
	}
	ae = i
af:
	o = ae
ag:
	T++
	if T&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+4)))
	if cm&48 != 0 {
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if co != 25437567 {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o&-1048576)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+672))
	cr = *(*int32)(unsafe.Add(a, uint32(bd)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if cq == cs {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if I == 0 {
		A = i
		goto g
	}
	ct = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	if ct&1 != 0 {
		goto ah
	}
	af = I
ai:
	if af != 0 {
		o = af
		goto ag
	}
	A = i
g:
	if A != 0 {
		ag = A
		goto l
	}
	bf = 0
	bg = 1
aj:
	bh = base.B2i32(bb == ci) & bg
	cA = *(*int32)(unsafe.Add(a, uint32(z)))
	if cA == bf {
		f = bh
		goto a
	}
	m.StepsLeft = b - 1
	Fn3868(m, g+32, z, d, d)
	a = m.M
	b = m.StepsLeft
	f = bh
	goto a
H:
	G = aE
	goto I
J:
	aI = int32(1) << (uint(aH) % 32)
	goto K
m:
	if 1 < uint32(aS) {
		z = aT
		goto k
	}
	goto c
L:
	aK = aJ + U<<3
	b5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if b5 == v {
		aS = V
		aT = aK
		goto m
	}
	goto M
O:
	aP = aJ + Y<<3
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if b6 == v {
		aS = X
		aT = aP
		goto m
	}
	goto P
Q:
	H = x * -480352335
	goto R
S:
	aW = int32(1) << (uint(aV) % 32)
	goto T
n:
	if uint32(a6) < 2 {
		f = h
		goto a
	}
	z = a7
	goto k
U:
	aY = aX + Z<<3
	cc = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cc == x {
		a6 = aa
		a7 = aY
		goto n
	}
	goto V
X:
	a3 = aX + ad<<3
	cd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cd == x {
		a6 = ac
		a7 = a3
		goto n
	}
	goto Y
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(ba&-1048576)))
	bb = ch
	goto ad
l:
	cz = *(*int32)(unsafe.Add(a, uint32(ag&-1048576)))
	bf = ag
	bg = base.B2i32(cz == 0)
	goto aj
ae:
	ck = 0
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	bc = cl & -8
	if bc == ck {
		ag = i
		goto l
	}
	ae = bc
	goto af
ak:
	if o == ae {
		A = i
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(a8)))
	cv = *(*int32)(unsafe.Add(a, uint32(be)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	m.StepsLeft = b - 1
	cx = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, be, d, 8397213)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	A = cy
	goto g
f:
	goto ak
ah:
	cu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	af = cu & -8
	goto ai
Z:
	if d != u {
		goto al
	}
am:
	ah = u + 4
	goto aa
al:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(u))) = cB
	goto am
s:
	J = bn << (uint(32-cD) % 32)
	goto t
w:
	cH = m.G1
	p = L
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cI
	bo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	m.StepsLeft = b - 1
	cL = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, bo, p+4, 8500852)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bp != 0 {
		goto ao
	}
	bq = 1
ap:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	cN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if cN&1 != 0 {
		goto aq
	}
	ak = k
ar:
	q = ak
as:
	T++
	if T&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+4)))
	if cQ&48 != 0 {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if cS != 25437567 {
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(q&-1048576)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+672))
	cV = *(*int32)(unsafe.Add(a, uint32(bs)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	if cU == cW {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if N == 0 {
		D = k
		goto i
	}
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	if cX&1 != 0 {
		goto at
	}
	al = N
au:
	if al != 0 {
		q = al
		goto as
	}
	D = k
i:
	if D != 0 {
		am = D
		goto o
	}
	l = 0
	bu = 1
av:
	n = *(*int32)(unsafe.Add(a, uint32(p)))
	if l != n {
		goto aw
	}
ax:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	bM = 0
	if dm&base.B2i32(bq&bu == bM) == bM {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(dn)>>1)) <= uint32(az) {
		goto q
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if do == az {
		goto ay
	}
	bN = az
az:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(dr+bN<<2))) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = dt + 1
p:
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = dv + 4
	s = du + 8
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	if uint32(bP) <= uint32(s) {
		goto aB
	}
	dw = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(dw) < 2 {
		R = R + 4
		s = s + 8
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	if bP != s {
		p = s
		goto an
	}
	goto x
ao:
	cM = *(*int32)(unsafe.Add(a, uint32(bp&-1048576)))
	bq = base.B2i32(cM == 0)
	goto ap
o:
	c3 = *(*int32)(unsafe.Add(a, uint32(am&-1048576)))
	l = am
	bu = base.B2i32(c3 == 0)
	goto av
aq:
	cO = 0
	cP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	br = cP & -8
	if br == cO {
		am = k
		goto o
	}
	ak = br
	goto ar
aC:
	if q == ak {
		D = k
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	m.StepsLeft = b - 1
	c1 = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, bt, c, 8397213)
	a = m.M
	b = m.StepsLeft
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	D = c2
	goto i
h:
	goto aC
at:
	cY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	al = cY & -8
	goto au
aw:
	if n == 0 {
		r = l
		goto b
	}
	O = n & -1048576
	c4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if c4 != 0 {
		r = l
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(O)+32))
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)+8))))
	if c5 == 0 {
		r = l
		goto b
	}
	c6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(c6)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		r = l
		goto b
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if c7 == 1 {
		goto aD
	}
aE:
	db = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, db, n, dd)
	a = m.M
	b = m.StepsLeft
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	r = de
b:
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	ao = c + 4
	df = m.G0
	P = df - 16
	m.G0 = P
	e = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	b1 = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = b1
	bv = base.I32_wrap_i64(b1)
	dg = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	*(*int64)(unsafe.Add(a, uint32(bv))) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn2560(m, e, P+8)
	a = m.M
	b = m.StepsLeft
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	bx = 32 - bw
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	by = -2
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = di * -480352335
	if uint32(bz) <= 1 {
		goto aF
	}
	Q = bz & by
aG:
	aq = int32(uint32(Q) >> (uint(bw) % 32))
	bA = 2
	ar = ap + aq<<(uint(bA)%32)
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(as) < uint32(bA) {
		goto aH
	}
	bC = -1
	bD = aq
	at = 1
	bE = ar
	bF = as
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF | au
	bG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	av = (bD + at) & int32(int64(bC<<(uint(bx)%32))^int64(bC))
	aw = bG + av<<2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(au) < uint32(ax) {
		bD = av
		at = at + au
		bE = aw
		bF = ax
		goto aI
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	bH = aw
	bI = ax
	ay = bG + int32(1)<<(uint(32-dj)%32)<<2 + av<<3
aJ:
	if bI == 1 {
		goto aK
	}
	bK = Q
aL:
	*(*int32)(unsafe.Add(a, uint32(bH))) = bK
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(ay))) = dh
	dl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bL = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dl + bL
	*(*uint8)(unsafe.Add(a, uint32(ao)+20)) = uint8(bL)
	m.G0 = P + 16
	goto ax
aD:
	c8 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+68))
	da = *(*int32)(unsafe.Add(a, uint32(cH+172)))
	if c9 != da {
		r = l
		goto b
	}
	goto aE
aF:
	Q = by
	goto aG
aH:
	if ap != 0 {
		goto aM
	}
	bB = 0
aN:
	bH = ar
	bI = as
	ay = ap + bB<<2 + aq<<3
	goto aJ
aM:
	bB = int32(1) << (uint(bx) % 32)
	goto aN
aK:
	dk = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bJ = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dk - bJ
	bK = Q | bJ
	goto aL
q:
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bO
	goto p
ay:
	m.StepsLeft = b - 1
	dp = Fn2496(m, l0 - -64)
	a = m.M
	b = m.StepsLeft
	if dp == 0 {
		goto q
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bN = dq
	goto az
y:
	aA = bT
	goto z
A:
	bV = bU << (uint(bS) % 32)
	goto B
C:
	bX = 1
	dE = base.I32_div_u_s(bW|2, int32(3))
	aB = bX << (uint(0-base.I32_clz(dE-bX)) % 32)
	goto D
}
func Fn4480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cz, c, cA, cB, F, cC, ab, ac, ad, cD, cE, cF, cG, aV, cH, d int32
	var ae, cI, aW, e, cJ, cK, cL, af, cM, cN, cO, aX, aY, ag, aZ, cP int32
	var f, cQ, a0, cR, cS, a1, a2, a3, a4, a5, a6, ah, cT, cU, cV, cW int32
	var a7, x, a8, cX, cY, y, z, a9, ba, cZ, bb, N, bc, c0, ai, bd int32
	var c1, be, bf, bg, c2, aj, bh, c3, bi, bj, c4, c5, c6, c7, c8, ak int32
	var c9, da, bk, db, dc, O, i, dd, al, am, k, P, bl, q, A, de int32
	var bm, bn, df, bo, bp, dg, bq, br, Q, r, R, dh, di, B, bs, bt int32
	var bu, G, an, bv, bw, bx, by, bz, bA, dj, ao, bB, dk, dl, S, dm int32
	var bC, dn, bD, do, dp, dq, ap, dr, s, bE, ds, bF, aq, bG, dt, bH int32
	var ar, bI, T, h, H, g, bJ, C, bK, du, dv, bL, as, at, au, bM int32
	var dw, dx, dy, dz, dA, av, dB, U, dC, bN, bO, aw, bP, ax, bQ, bR int32
	var bS, ay, bT, bU, bV, bW, V, t, bX, l, bY, bZ, b0, b1, b2, b3 int32
	var az, W, aA, b4, j, b5, dD, b6, X, b7, dE, aB, b8, dF, b9, ca int32
	var cb, dG, aC, cc, dH, cd, ce, dI, dJ, dK, dL, dM, aD, cf, dN, aE int32
	var aF, cg, ch, aG, n, ci, cj, ck, aH, aI, cl, cm, aJ, o, cn, co int32
	var cp, dO, dP, dQ, dR, aK, dS, dT, cq, aL, cr, dU, p, dV, cs, ct int32
	var I, dW, aM, w, aN, dX, dY, cu, cv, dZ, d0, d1, d2, d3, d4, aO int32
	var d5, d6, Y, d7, d8, d9, ea, eb, aP, ec, cw, cx, ed, J, ee, D int32
	var K, Z, ef, aQ, eg, eh, ei, ej, ek, el, em, en, eo, ep, aR, eq int32
	var L, er, es, et, eu, ev, aa, ew int32
	var cy, ex, aS, ey, ez, eA, eB, eC, eD, eE, eF, eG, aT, u, v, E int64
	var aU int64
	_, _, _, _, _ = dk, dl, do, dp, dq
	cz = m.G0
	c = cz - 48
	m.G0 = c
	cA = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(cA) < uint32(cB) {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ev = m.G0
	aa = ev - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(aa))) = aP
	m.StepsLeft = b - 1
	ew = Fn10873(m, 8584077, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = ew
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616223
	base.Wasm_trap_unreachable()
	for {
	}
t:
	F = c + 32
	m.StepsLeft = b - 1
	Fn4698(m, F, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cy = Fn4943(m, l2, F, 0)
	a = m.M
	b = m.StepsLeft
	if cy&-4294967296 != -498216206336 {
		goto v
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	ab = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cC
	ac = base.I32_wrap_i64(cy)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	cD = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cD & -4
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 20
	if cG == 25511584 {
		goto w
	}
	aV = 0
x:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	cH = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	d = int32(uint32(cH) >> 7)
	ae = c + 12
	cI = m.G0
	aW = 32
	e = cI - aW
	m.G0 = e
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+56)))
	af = c + 40
	cM = *(*int32)(unsafe.Add(a, uint32(af)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+aW)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+40))
	aX = cO & 134217728
	if int32(uint32(aX)>>27) != 0 {
		goto y
	}
	aY = 1012
z:
	ag = cL + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aZ != 0 {
		ak = aZ
		goto l
	}
	cP = m.G0
	f = cP - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l1 + 12
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cQ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cR = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+56)))
	a1 = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = a1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f + 20
	if aX != 0 {
		goto A
	}
	a2 = 25454104
B:
	a3 = 4
	m.StepsLeft = b - 1
	a4 = Fn5881(m, l1, a2, a0, a1, a3, a3)
	a = m.M
	b = m.StepsLeft
	a5 = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a4
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a6
	if a4 == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	m.StepsLeft = b - 1
	ah = Fn1633(m, l1, 9, 1, f+16, 0)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto D
	}
E:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+796))
	if cU != 0 {
		goto F
	}
G:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = cW
	x = ah
	a8 = cV
H:
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7
	cX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY
	m.G0 = f + 32
	if x == 0 {
		Y = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = x
	y = *(*int32)(unsafe.Add(a, uint32(x&-1048576)))
	if y == 0 {
		ak = x
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ag
	z = y + 128
	a9 = 20
	ba = e + a9
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+273)))
	if cZ != 1 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	N = *(*int32)(unsafe.Add(a, uint32(y)+256))
	bc = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if bc != 0 {
		goto J
	}
K:
	bg = *(*int32)(unsafe.Add(a, uint32(N)+84))
	if bg != 0 {
		goto L
	}
M:
	c4 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if c4 != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if uint32(c7) < uint32(c8) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, y, a9)
	a = m.M
	b = m.StepsLeft
f:
	ak = x
l:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	da = *(*int32)(unsafe.Add(a, uint32(ak)))
	bk = 20
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e + bk
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l1 + bk
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = da
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c9
	db = *(*int32)(unsafe.Add(a, uint32(af)))
	dc = *(*int32)(unsafe.Add(a, uint32(db+16)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1
	O = 0
	m.StepsLeft = b - 1
	i = Fn1633(m, l1, 9, O, e+28, O)
	a = m.M
	b = m.StepsLeft
	if i == O {
		aK = O
		goto m
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	al = i & -1048576
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	k = int32(uint32(dc) >> 16)
	if uint32(k) < uint32(d) {
		goto P
	}
	P = k
Q:
	if uint32(P) <= 1 {
		goto R
	}
	bl = P
S:
	q = (bl<<3 + 23) & -8
	if base.B2i32(am == 0)|base.B2i32(1024 < uint32(q)) != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	de = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	bn = bm + q
	if uint32(de) < uint32(bn) {
		goto T
	}
	bq = bn
	br = bm
U:
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	h = br
V:
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	*(*int64)(unsafe.Add(a, uint32(i+24))) = base.I64_extend_i32_u(h)
	ex = int64(*(*uint32)(unsafe.Add(a, uint32(af))))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ex | -498216206336
	H = 3
	aS = *(*int64)(unsafe.Add(a, uint32(e+8)))
	*(*int64)(unsafe.Add(a, uint32(i+40))) = aS
	if uint64(aS) < 18446743571198377984 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aS)&-1048576)))
	if g == 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if bJ != i {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(H) < uint32(C) {
		goto W
	}
	dv = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bL = dv + C
	if uint32(bL) < uint32(H) {
		goto h
	}
	as = 4
	at = bL
X:
	if uint32(H) < uint32(C) {
		goto Y
	}
	au = C
Z:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = au
	if uint32(as) < uint32(at) {
		goto aa
	}
	bM = as
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = bM - au
ac:
	*(*int64)(unsafe.Add(a, uint32(i+16))) = base.I64_extend_i32_u(d<<5) | -541165879296
	av = d << 3
	dB = *(*int32)(unsafe.Add(a, uint32(ae)))
	U = dB + 24
	dC = *(*int32)(unsafe.Add(a, uint32(al)))
	if dC != 0 {
		goto ad
	}
	if d == 0 {
		goto n
	}
	W = h + 16
	aA = U
	b4 = av
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(W))) = aT
	if uint64(aT) < 18446743571198377984 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aT)&-1048576)))
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	b5 = e + 8
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if dD != 1 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+256))
	b7 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if b7 != 0 {
		goto af
	}
ag:
	cb = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if cb != 0 {
		goto ah
	}
ai:
	dI = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if dI != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(dL) < uint32(dM) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 19)
	a = m.M
	b = m.StepsLeft
b:
	aD = 8
	cf = b4 - aD
	if cf != 0 {
		W = W + aD
		aA = aA + aD
		b4 = cf
		goto ae
	}
o:
	dN = *(*int32)(unsafe.Add(a, uint32(al)))
	if dN == 0 {
		goto n
	}
al:
	if uint32(k) <= uint32(d) {
		goto d
	}
	aE = (k - d) & 7
	if aE != 0 {
		goto am
	}
	aG = d
an:
	if 4294967288 < uint32(d-k) {
		goto d
	}
	n = h + aG<<3
	ci = k - aG
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = -523986010112
	*(*int64)(unsafe.Add(a, uint32(n+72))) = u
	cj = n - -64
	*(*int64)(unsafe.Add(a, uint32(cj))) = u
	*(*int64)(unsafe.Add(a, uint32(n+56))) = u
	*(*int64)(unsafe.Add(a, uint32(n+48))) = u
	*(*int64)(unsafe.Add(a, uint32(n+40))) = u
	*(*int64)(unsafe.Add(a, uint32(n+32))) = u
	*(*int64)(unsafe.Add(a, uint32(n+24))) = u
	*(*int64)(unsafe.Add(a, uint32(n+16))) = u
	ck = ci - 8
	if ck != 0 {
		n = cj
		ci = ck
		goto ao
	}
d:
	dO = *(*int32)(unsafe.Add(a, uint32(ae)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	m.StepsLeft = b - 1
	Fn5253(m, dP&-4, dR, i, h)
	a = m.M
	b = m.StepsLeft
	aK = i
m:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+796))
	if dT != 0 {
		goto ap
	}
aq:
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6
	Y = aK
I:
	m.G0 = e + 32
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	if Y != 0 {
		goto ar
	}
as:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(et))) = eu
	m.G0 = c + 48
	m.StepsLeft = b
	return base.B2i32(Y != 0)
w:
	aV = ac
	goto x
y:
	aY = 1008
	goto z
A:
	a2 = 25454128
	goto B
C:
	a7 = a6
	x = 0
	a8 = a5
	goto H
D:
	*(*int64)(unsafe.Add(a, uint32(ah+24))) = 0
	goto E
F:
	m.StepsLeft = b - 1
	Fn5496(m, f+4)
	a = m.M
	b = m.StepsLeft
	goto G
at:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	c0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ai = c0
	bd = bc << 2
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(bb-c1) <= 1048575 {
		goto f
	}
	be = 4
	bf = bd - be
	if bf != 0 {
		ai = ai + be
		bd = bf
		goto au
	}
	goto K
L:
	c2 = *(*int32)(unsafe.Add(a, uint32(N)+80))
	aj = c2
	bh = bg << 2
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(bb-c3) <= 1048575 {
		goto f
	}
	bi = 4
	bj = bh - bi
	if bj != 0 {
		aj = aj + bi
		bh = bj
		goto av
	}
	goto M
N:
	m.StepsLeft = b - 1
	c5 = Fn1535(m, z, y+156)
	a = m.M
	b = m.StepsLeft
	if c5 == 0 {
		goto at
	}
	goto O
g:
	Q = 0
	r = dd + 996
	R = base.B2i32(am != Q)
	if 1044481 <= uint32(q) {
		goto aw
	}
	if uint32(q) <= 4080 {
		goto ax
	}
	B = (q + 4095) & 2093056
	bs = 28 - base.I32_clz(B-1)
	m.StepsLeft = b - 1
	bt = Fn3409(m, r, B, bs, 16, R)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		goto ay
	}
	G = bt
az:
	an = G & -1048576
	bv = int32(uint32(G)>>15) & 28
	bw = an | bv
	bx = 1
	by = 12
	bz = int32(uint32(G) >> (uint(by) % 32))
	bA = bx << (uint(bz) % 32)
	dj = *(*int32)(unsafe.Add(a, uint32(bw)+52))
	*(*int32)(unsafe.Add(a, uint32(bw)+52)) = int32(int64(bA) | int64(dj))
	ao = bz&255 + int32(uint32(B)>>(uint(by)%32)) - bx
	bB = int32(uint32(ao) >> 5)
	if uint32(ao) < 256 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn10874(m, bB, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	P = d
	goto Q
R:
	bl = 1
	goto S
T:
	m.StepsLeft = b - 1
	df = Fn3680(m, A)
	a = m.M
	b = m.StepsLeft
	if df != 99 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	bp = bo + q
	dg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(dg) < uint32(bp) {
		goto g
	}
	bq = bp
	br = bo
	goto U
i:
	if T != 0 {
		h = T
		goto V
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(i+24))) = 0
	aK = Q
	goto m
aw:
	m.StepsLeft = b - 1
	dh = Fn3407(m, r, q, R, 0)
	a = m.M
	b = m.StepsLeft
	T = dh
	goto i
ax:
	m.StepsLeft = b - 1
	di = Fn3408(m, r, q, R, 0)
	a = m.M
	b = m.StepsLeft
	T = di
	goto i
p:
	T = bI
	goto i
ay:
	m.StepsLeft = b - 1
	bu = Fn3410(m, r, B, bs, R)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		bI = Q
		goto p
	}
	G = bu
	goto az
j:
	bI = G
	goto p
aA:
	dk = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(an+bB<<2)+84)), base.Ui32(int32(1)<<(uint(ao)%32))))
	if am != Q {
		goto aB
	}
	bD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	do = 48
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bD)+48))))
	dq = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bD)+48)), base.Ui32(B)))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(ap)+136))
	if dr != 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	ds = *(*int32)(unsafe.Add(a, uint32(s)+60))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+68))
	if bF == -1 {
		goto aC
	}
	aq = bF
aD:
	if uint32(aq) <= uint32(bE) {
		goto aE
	}
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+72))))
	dt = *(*int32)(unsafe.Add(a, uint32(s)+84))
	bH = *(*int32)(unsafe.Add(a, uint32(s)+92))
	if bH == -1 {
		goto aF
	}
	ar = bH
aG:
	if uint32(bG) < uint32(ar) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3485(m, ap, s, 29, bG, ar)
	a = m.M
	b = m.StepsLeft
k:
	goto j
aB:
	dl = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(an+bv)+116)), base.Ui32(bA)))
	S = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[21])))
	bC = dm + B
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[21]))) = bC
	dn = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[22])))
	if uint32(bC) <= uint32(dn<<3) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3683(m, S+4992)
	a = m.M
	b = m.StepsLeft
	goto j
aC:
	aq = ds
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn3485(m, ap, s, 5, bE, aq)
	a = m.M
	b = m.StepsLeft
	goto j
aF:
	ar = dt
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto ac
h:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if dw != 1 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if dx != 0 {
		goto a
	}
	if bJ != 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = i
	dz = *(*int32)(unsafe.Add(a, uint32(g)+172))
	dA = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(dz) < uint32(dA) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto a
W:
	bK = 4
	if uint32(bK) < uint32(C) {
		goto h
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)+196))
	as = bK
	at = du + C
	goto X
Y:
	au = H
	goto Z
aa:
	bM = at
	goto ab
aI:
	m.StepsLeft = b - 1
	dy = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if dy == 0 {
		goto aH
	}
	goto aJ
n:
	if uint32(k) <= uint32(d) {
		goto d
	}
	aH = (k - d) & 7
	if aH != 0 {
		goto aK
	}
	aJ = d
aL:
	if 4294967288 < uint32(d-k) {
		goto d
	}
	o = h + aJ<<3
	cn = k - aJ
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = -523986010112
	*(*int64)(unsafe.Add(a, uint32(o+72))) = v
	co = o - -64
	*(*int64)(unsafe.Add(a, uint32(co))) = v
	*(*int64)(unsafe.Add(a, uint32(o+56))) = v
	*(*int64)(unsafe.Add(a, uint32(o+48))) = v
	*(*int64)(unsafe.Add(a, uint32(o+40))) = v
	*(*int64)(unsafe.Add(a, uint32(o+32))) = v
	*(*int64)(unsafe.Add(a, uint32(o+24))) = v
	*(*int64)(unsafe.Add(a, uint32(o+16))) = v
	cp = cn - 8
	if cp != 0 {
		o = co
		cn = cp
		goto aM
	}
	goto d
ad:
	if d == 0 {
		goto al
	}
	bN = 8
	bO = h + bN
	aw = av - bN
	bP = 56
	if aw&bP == bP {
		goto aN
	}
	ax = U
	bQ = 0 - (int32(uint32(aw)>>3)+1)&7
	bR = bO
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = 8
	ay = bR + bS
	ey = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = ey
	bT = ax + bS
	bU = bQ + 1
	if bU != 0 {
		ax = bT
		bQ = bU
		bR = ay
		goto aO
	}
	bV = bT
	bW = ay
aP:
	if uint32(aw) < 56 {
		goto o
	}
	V = 0
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = V + bW
	bX = 8
	l = bV + V
	ez = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(t+bX))) = ez
	bY = 16
	eA = *(*int64)(unsafe.Add(a, uint32(l+bX)))
	*(*int64)(unsafe.Add(a, uint32(t+bY))) = eA
	bZ = 24
	eB = *(*int64)(unsafe.Add(a, uint32(l+bY)))
	*(*int64)(unsafe.Add(a, uint32(t+bZ))) = eB
	b0 = 32
	eC = *(*int64)(unsafe.Add(a, uint32(l+bZ)))
	*(*int64)(unsafe.Add(a, uint32(t+b0))) = eC
	b1 = 40
	eD = *(*int64)(unsafe.Add(a, uint32(l+b0)))
	*(*int64)(unsafe.Add(a, uint32(t+b1))) = eD
	b2 = 48
	eE = *(*int64)(unsafe.Add(a, uint32(l+b1)))
	*(*int64)(unsafe.Add(a, uint32(t+b2))) = eE
	b3 = 56
	eF = *(*int64)(unsafe.Add(a, uint32(l+b2)))
	*(*int64)(unsafe.Add(a, uint32(t+b3))) = eF
	az = -64
	eG = *(*int64)(unsafe.Add(a, uint32(l+b3)))
	*(*int64)(unsafe.Add(a, uint32(t-az))) = eG
	if l-az != U+av {
		V = V - az
		goto aQ
	}
	goto o
aN:
	bV = U
	bW = bO
	goto aP
aR:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	dE = *(*int32)(unsafe.Add(a, uint32(X)+8))
	aB = dE
	b8 = b7 << 2
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(b6-dF) <= 1048575 {
		goto b
	}
	b9 = 4
	ca = b8 - b9
	if ca != 0 {
		aB = aB + b9
		b8 = ca
		goto aS
	}
	goto ag
ah:
	dG = *(*int32)(unsafe.Add(a, uint32(X)+80))
	aC = dG
	cc = cb << 2
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(b6-dH) <= 1048575 {
		goto b
	}
	cd = 4
	ce = cc - cd
	if ce != 0 {
		aC = aC + cd
		cc = ce
		goto aT
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	dJ = Fn1535(m, j, j+28)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		goto aR
	}
	goto ak
am:
	aF = d<<3 + h + 16
	cg = aE
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(aF))) = -523986010112
	ch = cg - 1
	if ch != 0 {
		aF = aF + 8
		cg = ch
		goto aU
	}
	aG = d + aE
	goto an
aK:
	aI = d<<3 + h + 16
	cl = aH
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(aI))) = -523986010112
	cm = cl - 1
	if cm != 0 {
		aI = aI + 8
		cl = cm
		goto aV
	}
	aJ = d + aH
	goto aL
ap:
	cq = 16
	aL = e + cq
	cr = 0
	dU = m.G0
	p = dU - cq
	m.G0 = p
	dV = *(*int32)(unsafe.Add(a, uint32(aL)))
	cs = *(*int32)(unsafe.Add(a, uint32(dV)+88))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+248))
	*(*int32)(unsafe.Add(a, uint32(cs)+248)) = cr
	if ct == cr {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(aL)))
	dW = *(*int32)(unsafe.Add(a, uint32(I)+1100))
	if 1 < dW {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(I)+160))
	*(*int32)(unsafe.Add(a, uint32(I)+160)) = aM + 1
	w = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(w)+84))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1304)))
	if dX != 0 {
		aO = aM
		goto r
	}
	dY = *(*int32)(unsafe.Add(a, uint32(w)+1100))
	if dY == 4 {
		aO = aM
		goto r
	}
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(aN)+1304)) = uint8(cu)
	cv = 12
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = w + cv
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ct
	dZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = p + 4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(w)+88))
	m.StepsLeft = b - 1
	Fn5501(m, d0, w, p+cv)
	a = m.M
	b = m.StepsLeft
	d1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(aN)+1304)) = uint8(d3)
	d4 = *(*int32)(unsafe.Add(a, uint32(I)+160))
	aO = d4 - cu
r:
	*(*int32)(unsafe.Add(a, uint32(I)+160)) = aO
q:
	m.G0 = p + 16
	goto aq
ar:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(Y) | -498216206336
	eb = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	aP = eb - 1
	ec = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	cw = *(*int32)(unsafe.Add(a, uint32(ec)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if uint32(cx) <= uint32(aP) {
		goto u
	}
	ed = *(*int32)(unsafe.Add(a, uint32(cw)))
	J = ed + aP<<3
	ee = m.G0
	D = ee - 16
	m.G0 = D
	E = *(*int64)(unsafe.Add(a, uint32(J)))
	if uint64(E) < 18446743571198377984 {
		goto e
	}
	K = base.I32_wrap_i64(E)
	Z = K & -1048576
	ef = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ef != 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	eg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)+8))))
	if eg == 0 {
		goto e
	}
	eh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z+int32(uint32(K)>>6)&16380-192)))))
	if int32(uint32(eh)>>(uint(int32(uint32(K)>>3))%32))&1 != 0 {
		goto e
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+16)))
	if ei == 1 {
		goto aW
	}
aX:
	en = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(K&-4096)+4)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo<<2)+uint32(_consts[0])))
	m.StepsLeft = b - 1
	Fn3508(m, en, K, ep)
	a = m.M
	b = m.StepsLeft
e:
	aU = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(J))) = aU
	if uint64(aU) < 18446743571198377984 {
		goto s
	}
	aR = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aU)&-1048576)))
	if aR == 0 {
		goto s
	}
	if 18446743571198377984 <= uint64(E) {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = J
	m.StepsLeft = b - 1
	Fn1422(m, aR, aR, D+8, 19)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = D + 16
	goto as
aW:
	ej = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+68))
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el+172)))
	if ek != em {
		goto e
	}
	goto aX
s:
	if uint64(E) < 18446743571198377984 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E)&-1048576)))
	if L == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = J
	er = int32(*(*uint8)(unsafe.Add(a, uint32(L)+273)))
	if er != 1 {
		goto c
	}
	es = *(*int32)(unsafe.Add(a, uint32(L)+28))
	if J == es {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn1413(m, L, D+12)
	a = m.M
	b = m.StepsLeft
	goto c
aY:
	eq = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E)&-1048576)))
	if eq != 0 {
		goto c
	}
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = 0
	goto c
}
func Fn4783(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bt, bu, bv, ad, ae, af, bw, F, o, G, ag, bx, p, by, bz, l int32
	var ah, ai, bA, bB, aj, bC, q, bD, ak, k, bE, bF, bG, bH, y, bI int32
	var al, bJ, H, r, i, am, an, bK, bL, bM, ao, bN, bO, bP, ap, bQ int32
	var bR, I, bS, bT, bU, aq, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, ar, v, b6, j, b7, z, b8, b9, as, at, au, A, av, J, aw int32
	var B, ca, ax, K, ay, L, cb, cc, cd, ce, az, aA, aB, s, C, aC int32
	var cf, cg, ch, aD, aE, aF, ci, N, cj, n, h, ck, cl, cm, cn, co int32
	var aG, aH, aI, cp, cq, cr, aJ, cs, ct, cu, aK, cv, cw, O, cx, cy int32
	var cz, aL, cA, cB, cC, cD, cE, cF, aM, cG, cH, t, e, aN, aO, cI int32
	var cJ, cK, aP, cL, cM, cN, aQ, cO, cP, P, cQ, cR, cS, aR, cT, aS int32
	var cU, f, aT, aU, cV, cW, cX, aV, cY, cZ, c0, aW, c1, c2, Q, D int32
	var R, g, aX, aY, c3, c4, c5, aZ, c6, c7, c8, a0, c9, da, S, db int32
	var dc, dd, a1, de, a2, df, dg, dh, a3, T, w, x, di, dj, U, dk int32
	var dl, dm, a4, dn, a5, do, dp, dq, a6, V, a7, a8, c, W, a9, dr int32
	var ds, dt, ba, du, dv, dw, bb, d, X, bc, dx, dy, dz, bd, dA, dB int32
	var dC, be, dD, dE, Y, dF, dG, dH, bf, dI, bg, dJ, dK, dL, bh, dM int32
	var dN, dO, bi, dP, dQ, dR, dS, dT, Z, dU, dV, dW, bj, dX, bk, dY int32
	var dZ, d0, bl, d1, d2, d3, bm, d4, d5, d6, d7, bn, bo, d8, u, d9 int32
	var bp int32
	var aa, ea, E, bq, br, eb, ab, ac, bs, ec int64
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if bt == 0 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ad = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad-4)))
	if uint32(ae) <= 1 {
		goto o
	}
	m.StepsLeft = b
	return 0
d:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bq = *(*int64)(unsafe.Add(a, uint32(bw)))
	br = -4294967296
	if base.B2i32(bq&br != -489626271744)|base.B2i32(E&br != -541165879296) != 0 {
		goto p
	}
	F = 3
	o = base.I32_wrap_i64(bq)
	G = base.I32_wrap_i64(E)
	ag = 0
	if base.B2i32(l1 != F)|base.B2i32(ag <= G) == ag {
		goto q
	}
	p = G
r:
	if p < 0 {
		k = F
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(by) <= uint32(p) {
		k = F
		goto e
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bz&16 != 0 {
		q = o
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(p) < uint32(ah) {
		goto s
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = bA
a:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bD&16 != 0 {
		goto t
	}
	ak = 2
u:
	k = ak
e:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+296))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG<<3)+uint32(_consts[23]))))
	if bH&16 != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	H = Fn4823(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	r = Fn4832(m, l0, H)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = i + 16
	an = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if an == bK {
		goto x
	}
	ao = an
y:
	bN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bO = 7
	*(*uint8)(unsafe.Add(a, uint32(ao+bN))) = uint8(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ap = bP + 1
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ap
	I = ap
z:
	bS = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if bS == I {
		goto A
	}
	aq = I
B:
	bV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+bV))) = uint8(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bX + 1
C:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = bZ + 1
	m.StepsLeft = b - 1
	Fn4706(m, i, r)
	a = m.M
	b = m.StepsLeft
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if b0 == 0 {
		goto D
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4-4)))
	ar = b5
E:
	if ar != 0 {
		goto F
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cH = Fn11179(m, cG, 64)
	a = m.M
	b = m.StepsLeft
	t = cH
G:
	if l1 == 3 {
		goto H
	}
	if k == 1 {
		w = r
		x = t
		goto g
	}
	if l1 != 1 {
		R = t
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = f + 16
	aU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aU == cV {
		goto I
	}
	aV = aU
J:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cZ = 37
	*(*uint8)(unsafe.Add(a, uint32(aV+cY))) = uint8(cZ)
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aW = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aW
	U = aW
K:
	dk = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if dk == U {
		goto L
	}
	a4 = U
M:
	dn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(a4+dn))) = uint8(a5)
	do = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = do + a5
N:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+68))
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = dq + a6
	m.StepsLeft = b - 1
	Fn4706(m, f, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, f, t)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = V + a6
	m.StepsLeft = b - 1
	Fn4706(m, f, V)
	a = m.M
	b = m.StepsLeft
	a7 = V
	a8 = t
O:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = c + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a9 == dr {
		goto P
	}
	ba = a9
Q:
	du = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dv = 42
	*(*uint8)(unsafe.Add(a, uint32(ba+du))) = uint8(dv)
	dw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bb = dw + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bb
	Z = bb
R:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dU == Z {
		goto S
	}
	bj = Z
T:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(bj+dX))) = uint8(bk)
	dY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dY + bk
U:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d0 + 1
	m.StepsLeft = b - 1
	Fn4706(m, c, a7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, c, a8)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bl == d1 {
		goto V
	}
	bm = bl
W:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(bm+d4))) = uint8(base.B2i32(k == 3))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d5 + 1
	u = 8430692
b:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d9)+308)) = u
	bp = 1
X:
	m.StepsLeft = b
	return bp
i:
	ea = *(*int64)(unsafe.Add(a, uint32(af)))
	E = ea
	goto d
Y:
	af = base.I32_wrap_i64(int64(uint64(aa) >> 32))
	goto i
o:
	if ae != 0 {
		af = ad
		goto i
	}
	E = -541165879296
	goto d
Z:
	if base.B2i32(aa&1 == 0) == 0 {
		goto Y
	}
	E = -541165879296
	goto d
n:
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	if aa&4294967294 == 0 {
		goto Z
	}
	m.StepsLeft = b
	return 0
p:
	bp = 0
	goto X
q:
	bx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = bx + G
	goto r
aa:
	bB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ai&64 != 0 {
		goto ab
	}
	aj = bB
ac:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1+aj))))
	if bC&64512 == 55296 {
		k = 2
		goto e
	}
	q = l
	goto a
s:
	if l1 != 1 {
		goto ad
	}
	if ah != p+1 {
		goto ae
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if ai&1040 == 16 {
		goto aa
	}
	q = l
	goto a
ad:
	q = l
	goto a
ae:
	q = l
	goto a
ab:
	aj = l + 8
	goto ac
t:
	ak = 1
	goto u
v:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+64))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = bI + al
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+72))
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = bJ + al
	goto w
af:
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+60)) = uint8(bQ)
	bR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	I = bR
	goto z
x:
	m.StepsLeft = b - 1
	bL = Fn11088(m, am, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		goto af
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ao = bM
	goto y
ag:
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+60)) = uint8(bY)
	goto C
A:
	m.StepsLeft = b - 1
	bT = Fn11088(m, am, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bT == 0 {
		goto ag
	}
	bU = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aq = bU
	goto B
D:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ar = b1
	goto E
F:
	v = 3
	b6 = m.G0
	j = b6 - 32
	m.G0 = j
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	as = *(*int32)(unsafe.Add(a, uint32(b9)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if at == v {
		goto ah
	}
	if as != 25455664 {
		goto j
	}
	au = z + 16
	A = 0
ai:
	ab = *(*int64)(unsafe.Add(a, uint32(au)+8))
	if ab&4294967294 == 0 {
		s = v
		C = A
		goto f
	}
	if A != 0 {
		goto aj
	}
	av = -3
ak:
	J = av + v
	aw = base.I32_wrap_i64(ab) >> 1
	if uint32(J) < uint32(aw) {
		L = J
		bs = ab
		goto k
	}
	az = J
	aA = aw
	aB = A
al:
	s = az - aA + 3
	C = aB
f:
	switch at - 1 {
	case 0:
		goto am
	default:
	case 2:
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8587116
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if ck == 0 {
		goto ap
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aG = co
aq:
	ec = *(*int64)(unsafe.Add(a, uint32(aG)))
	if ec&-4294967296 == -541165879296 {
		goto ar
	}
	m.StepsLeft = b - 1
	cF = Fn4795(m, h, n)
	a = m.M
	b = m.StepsLeft
	aM = cF
as:
	t = aM
	goto G
c:
	m.G0 = j + 32
	goto ao
k:
	if bs&4294967288 == 0 {
		goto at
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	ce = Fn4829(m, cd, H, L)
	a = m.M
	b = m.StepsLeft
	n = ce
	goto c
j:
	B = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ax = *(*int32)(unsafe.Add(a, uint32(ca)))
	if ax == B {
		s = v
		C = B
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(ax+24)))
	if ac&4294967294 == 0 {
		s = v
		C = B
		goto f
	}
	K = 0
	ay = base.I32_wrap_i64(ac) >> 1
	if uint32(ay) <= uint32(K) {
		az = K
		aA = ay
		aB = B
		goto al
	}
	L = K
	bs = ac
	goto k
ah:
	if as != 25455664 {
		goto j
	}
	eb = *(*int64)(unsafe.Add(a, uint32(z+24)))
	au = z + 16
	A = base.B2i32(eb&4294967294 != 0)
	goto ai
aj:
	av = -2
	goto ak
at:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cc = Fn4759(m, cb, H, L<<3+40)
	a = m.M
	b = m.StepsLeft
	n = cc
	goto c
an:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C != 0 {
		goto au
	}
	N = 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = N
	m.StepsLeft = b - 1
	cj = Fn4830(m, aE, s&255, aD-N, j+16)
	a = m.M
	b = m.StepsLeft
	n = cj
	goto c
am:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aC
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aC
	m.StepsLeft = b - 1
	ch = Fn4830(m, cg, s&255, cf, j+8)
	a = m.M
	b = m.StepsLeft
	n = ch
	goto c
au:
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aF
	m.StepsLeft = b - 1
	ci = Fn4830(m, aE, s&255, aD, j+12)
	a = m.M
	b = m.StepsLeft
	n = ci
	goto c
ap:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aG = cl
	goto aq
ar:
	aH = h + 16
	aI = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if aI == cp {
		goto av
	}
	aJ = aI
aw:
	cs = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ct = 11
	*(*uint8)(unsafe.Add(a, uint32(aJ+cs))) = uint8(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aK = cu + 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aK
	O = aK
ax:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if cx == O {
		goto ay
	}
	aL = O
az:
	cA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+cA))) = uint8(cB)
	cC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cC + 1
aA:
	cE = *(*int32)(unsafe.Add(a, uint32(h)+68))
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = cE + 1
	m.StepsLeft = b - 1
	Fn4706(m, h, n)
	a = m.M
	b = m.StepsLeft
	aM = n
	goto as
aB:
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(cv)
	cw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	O = cw
	goto ax
av:
	m.StepsLeft = b - 1
	cq = Fn1773(m, aH, 1)
	a = m.M
	b = m.StepsLeft
	if cq == 0 {
		goto aB
	}
	cr = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aJ = cr
	goto aw
aC:
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(cD)
	goto aA
ay:
	m.StepsLeft = b - 1
	cy = Fn1773(m, aH, 1)
	a = m.M
	b = m.StepsLeft
	if cy == 0 {
		goto aC
	}
	cz = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aL = cz
	goto az
l:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn11173(m, d8, bn, bo, base.B2i32(k == 3), 40)
	a = m.M
	b = m.StepsLeft
	u = 8430736
	goto b
aD:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn11173(m, d7, w, x, base.B2i32(k == 3), 39)
	a = m.M
	b = m.StepsLeft
	u = 8430717
	goto b
aE:
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(dS)
	dT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = dT
	goto R
aF:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = d + 16
	bc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bc == dx {
		goto aG
	}
	bd = bc
aH:
	dA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dB = 41
	*(*uint8)(unsafe.Add(a, uint32(bd+dA))) = uint8(dB)
	dC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	be = dC + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = be
	Y = be
aI:
	dF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dF == Y {
		goto aJ
	}
	bf = Y
aK:
	dI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(bf+dI))) = uint8(bg)
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dJ + bg
aL:
	dL = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = dL + 1
	m.StepsLeft = b - 1
	Fn4706(m, d, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, d, x)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bh == dM {
		goto aM
	}
	bi = bh
aN:
	dP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(bi+dP))) = uint8(base.B2i32(k == 3))
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dQ + 1
	u = 8430765
	goto b
aO:
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(di)
	dj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	U = dj
	goto K
g:
	switch l1 - 1 {
	case 0:
		a7 = w
		a8 = x
		goto O
	case 1:
		goto aD
	case 2:
		bn = w
		bo = x
		goto l
	default:
		goto aF
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aX = g + 16
	aY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aY == c3 {
		goto aP
	}
	aZ = aY
aQ:
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c7 = 36
	*(*uint8)(unsafe.Add(a, uint32(aZ+c6))) = uint8(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a0 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = a0
	S = a0
aR:
	db = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if db == S {
		goto aS
	}
	a1 = S
aT:
	de = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(a1+de))) = uint8(a2)
	df = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = df + a2
aU:
	dh = *(*int32)(unsafe.Add(a, uint32(g)+68))
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = dh + a3
	m.StepsLeft = b - 1
	Fn4706(m, g, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, g, R)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(g)+64))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = T + a3
	m.StepsLeft = b - 1
	Fn4706(m, g, T)
	a = m.M
	b = m.StepsLeft
	w = T
	x = R
	goto g
m:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = c2 + Q
	m.StepsLeft = b - 1
	Fn4706(m, e, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, e, r)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = D + Q
	m.StepsLeft = b - 1
	Fn4706(m, e, D)
	a = m.M
	b = m.StepsLeft
	if k == Q {
		bn = r
		bo = D
		goto l
	}
	R = D
	goto h
aV:
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(c1)
	goto m
H:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = e + 16
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aO == cI {
		goto aW
	}
	aP = aO
aX:
	cL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cM = 38
	*(*uint8)(unsafe.Add(a, uint32(aP+cL))) = uint8(cM)
	cN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aQ = cN + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aQ
	P = aQ
aY:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cQ == P {
		goto aZ
	}
	aR = P
a0:
	cT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(aR+cT))) = uint8(aS)
	cU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cU + aS
	goto m
a1:
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	P = cP
	goto aY
aW:
	m.StepsLeft = b - 1
	cJ = Fn11088(m, aN, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cJ == 0 {
		goto a1
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = cK
	goto aX
aZ:
	m.StepsLeft = b - 1
	cR = Fn11088(m, aN, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cR == 0 {
		goto aV
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aR = cS
	goto a0
I:
	m.StepsLeft = b - 1
	cW = Fn11088(m, aT, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cW == 0 {
		goto aO
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aV = cX
	goto J
a2:
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(c9)
	da = *(*int32)(unsafe.Add(a, uint32(g)+20))
	S = da
	goto aR
aP:
	m.StepsLeft = b - 1
	c4 = Fn1773(m, aX, 1)
	a = m.M
	b = m.StepsLeft
	if c4 == 0 {
		goto a2
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aZ = c5
	goto aQ
a3:
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(dg)
	goto aU
aS:
	m.StepsLeft = b - 1
	dc = Fn1773(m, aX, 1)
	a = m.M
	b = m.StepsLeft
	if dc == 0 {
		goto a3
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a1 = dd
	goto aT
a4:
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(dp)
	goto N
L:
	m.StepsLeft = b - 1
	dl = Fn11088(m, aT, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dl == 0 {
		goto a4
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a4 = dm
	goto M
P:
	m.StepsLeft = b - 1
	ds = Fn11088(m, W, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ds == 0 {
		goto aE
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ba = dt
	goto Q
a5:
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(dD)
	dE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Y = dE
	goto aI
aG:
	m.StepsLeft = b - 1
	dy = Fn11088(m, X, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dy == 0 {
		goto a5
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bd = dz
	goto aH
a6:
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(dK)
	goto aL
aJ:
	m.StepsLeft = b - 1
	dG = Fn11088(m, X, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dG == 0 {
		goto a6
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bf = dH
	goto aK
a7:
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(dR)
	u = 8430765
	goto b
aM:
	m.StepsLeft = b - 1
	dN = Fn11088(m, X, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dN == 0 {
		goto a7
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bi = dO
	goto aN
a8:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(dZ)
	goto U
S:
	m.StepsLeft = b - 1
	dV = Fn11088(m, W, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dV == 0 {
		goto a8
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bj = dW
	goto T
a9:
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(d6)
	u = 8430692
	goto b
V:
	m.StepsLeft = b - 1
	d2 = Fn11088(m, W, 1, 64)
	a = m.M
	b = m.StepsLeft
	if d2 == 0 {
		goto a9
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bm = d3
	goto W
}
func Fn4989(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bB, b, bC, aa, d, bD, bE, ab, bF, ac, e, bG, bH, ad, bI, ae int32
	var f, bJ, bK, af, bL, ag, g, bM, bN, ah, bO, ai, h, bP, bQ, aj int32
	var bR, ak, i, bS, bT, al, bU, am, j, bV, bW, an, bX, ao, k, bY int32
	var bZ, ap, b0, aq, l, b1, b2, ar, b3, as, n, b4, b5, at, b6, au int32
	var o, b7, b8, av, b9, aw, p, ca, cb, ax, cc, ay, q, cd, ce, az int32
	var cf, aA, r, cg, ch, aB, ci, aC, s, cj, ck, aD, cl, aE, t, cm int32
	var cn, aF, co, aG, u, cp, cq, aH, cr, aI, v, cs, ct, aJ, cu, aK int32
	var w, cv, cw, aL, cx, aM, x, cy, cz, aN, cA, aO, y, cB, cC, aP int32
	var cD, aQ, z, cE, cF, aR, cG, aS, A, cH, cI, aT, cJ, aU, B, cK int32
	var cL, aV, cM, aW, C, cN, cO, aX, cP, aY, D, cQ, cR, aZ, cS, a0 int32
	var E, cT, cU, a1, cV, a2, F, cW, cX, a3, cY, a4, G, cZ, c0, a5 int32
	var c1, a6, H, c2, c3, a7, c4, a8, I, c5, c6, a9, c7, ba, J, c8 int32
	var c9, bb, da, bc, K, db, dc, bd, dd, be, L, de, df, bf, dg, bg int32
	var N, dh, di, bh, dj, bi, O, dk, dl, bj, dm, bk, P, dn, do, bl int32
	var dp, bm, Q, dq, dr, bn, ds, bo, R, dt, du, bp, dv, bq, S, dw int32
	var dx, br, dy, bs, T, dz, dA, bt, dB, bu, U, dC, dD, bv, dE, bw int32
	var V, dF, dG, bx, dH, by, W, dI, dJ, X, bz, dK, Y, dL, dM, dN int32
	var bA, Z, dO, dP int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bC, bD, bG, bJ, bM, bP, bS, bV, bY, b1, b4, b7, ca, cd, cg, cj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cm, cp, cs, cv, cy, cB, cE, cH, cK, cN, cQ, cT, cW, cZ, c2, c5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c8, db, de, dh, dk, dn, dq, dt, dw, dz, dC, dF, dI, dL, dO, dP
	bB = m.G0
	b = bB - 720
	m.G0 = b
	m.StepsLeft = c - 1
	bC = Fn965(m, 0)
	a = m.M
	c = m.StepsLeft
	if l0 != 0 {
		aa = 25353324
	} else {
		aa = 25353332
	}
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.StepsLeft = c - 1
	bD = Fn985(m, 8637426, 101, 1, d)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = 8431986
	bE = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = bE
	ab = b + 704
	bF = m.G0
	ac = 16
	e = bF - ac
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	m.StepsLeft = c - 1
	bG = Fn1052(m, d, 8630870, ab)
	a = m.M
	c = m.StepsLeft
	m.G0 = e + ac
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = 8432142
	bH = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = bH
	ad = b + 688
	bI = m.G0
	ae = 16
	f = bI - ae
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ad
	m.StepsLeft = c - 1
	bJ = Fn1052(m, d, 8630870, ad)
	a = m.M
	c = m.StepsLeft
	m.G0 = f + ae
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 8456636
	bK = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = bK
	af = b + 672
	bL = m.G0
	ag = 16
	g = bL - ag
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = af
	m.StepsLeft = c - 1
	bM = Fn1052(m, d, 8630870, af)
	a = m.M
	c = m.StepsLeft
	m.G0 = g + ag
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 8509169
	bN = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = bN
	ah = b + 656
	bO = m.G0
	ai = 16
	h = bO - ai
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ah
	m.StepsLeft = c - 1
	bP = Fn1052(m, d, 8630870, ah)
	a = m.M
	c = m.StepsLeft
	m.G0 = h + ai
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = 8509105
	bQ = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = bQ
	aj = b + 640
	bR = m.G0
	ak = 16
	i = bR - ak
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aj
	m.StepsLeft = c - 1
	bS = Fn1052(m, d, 8630870, aj)
	a = m.M
	c = m.StepsLeft
	m.G0 = i + ak
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 8449554
	bT = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = bT
	al = b + 624
	bU = m.G0
	am = 16
	j = bU - am
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = al
	m.StepsLeft = c - 1
	bV = Fn1052(m, d, 8630870, al)
	a = m.M
	c = m.StepsLeft
	m.G0 = j + am
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 8477551
	bW = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = bW
	an = b + 608
	bX = m.G0
	ao = 16
	k = bX - ao
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = an
	m.StepsLeft = c - 1
	bY = Fn1052(m, d, 8630870, an)
	a = m.M
	c = m.StepsLeft
	m.G0 = k + ao
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = 8469468
	bZ = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = bZ
	ap = b + 592
	b0 = m.G0
	aq = 16
	l = b0 - aq
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ap
	m.StepsLeft = c - 1
	b1 = Fn1052(m, d, 8630870, ap)
	a = m.M
	c = m.StepsLeft
	m.G0 = l + aq
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 8517317
	b2 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = b2
	ar = b + 576
	b3 = m.G0
	as = 16
	n = b3 - as
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ar
	m.StepsLeft = c - 1
	b4 = Fn1052(m, d, 8630870, ar)
	a = m.M
	c = m.StepsLeft
	m.G0 = n + as
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 8521041
	b5 = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = b5
	at = b + 560
	b6 = m.G0
	au = 16
	o = b6 - au
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = at
	m.StepsLeft = c - 1
	b7 = Fn1052(m, d, 8630870, at)
	a = m.M
	c = m.StepsLeft
	m.G0 = o + au
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 8411476
	b8 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = b8
	av = b + 544
	b9 = m.G0
	aw = 16
	p = b9 - aw
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = av
	m.StepsLeft = c - 1
	ca = Fn1052(m, d, 8630870, av)
	a = m.M
	c = m.StepsLeft
	m.G0 = p + aw
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 8478504
	cb = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = cb
	ax = b + 528
	cc = m.G0
	ay = 16
	q = cc - ay
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ax
	m.StepsLeft = c - 1
	cd = Fn1052(m, d, 8630870, ax)
	a = m.M
	c = m.StepsLeft
	m.G0 = q + ay
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 8534713
	ce = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ce
	az = b + 512
	cf = m.G0
	aA = 16
	r = cf - aA
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = az
	m.StepsLeft = c - 1
	cg = Fn1052(m, d, 8630870, az)
	a = m.M
	c = m.StepsLeft
	m.G0 = r + aA
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 8537625
	ch = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ch
	aB = b + 496
	ci = m.G0
	aC = 16
	s = ci - aC
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aB
	m.StepsLeft = c - 1
	cj = Fn1052(m, d, 8630870, aB)
	a = m.M
	c = m.StepsLeft
	m.G0 = s + aC
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 8484423
	ck = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ck
	aD = b + 480
	cl = m.G0
	aE = 16
	t = cl - aE
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aD
	m.StepsLeft = c - 1
	cm = Fn1052(m, d, 8630870, aD)
	a = m.M
	c = m.StepsLeft
	m.G0 = t + aE
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 8533262
	cn = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cn
	aF = b + 464
	co = m.G0
	aG = 16
	u = co - aG
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aF
	m.StepsLeft = c - 1
	cp = Fn1052(m, d, 8630870, aF)
	a = m.M
	c = m.StepsLeft
	m.G0 = u + aG
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 8509762
	cq = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cq
	aH = b + 448
	cr = m.G0
	aI = 16
	v = cr - aI
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aH
	m.StepsLeft = c - 1
	cs = Fn1052(m, d, 8630870, aH)
	a = m.M
	c = m.StepsLeft
	m.G0 = v + aI
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 8432523
	ct = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = ct
	aJ = b + 432
	cu = m.G0
	aK = 16
	w = cu - aK
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aJ
	m.StepsLeft = c - 1
	cv = Fn1052(m, d, 8630870, aJ)
	a = m.M
	c = m.StepsLeft
	m.G0 = w + aK
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 8476941
	cw = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cw
	aL = b + 416
	cx = m.G0
	aM = 16
	x = cx - aM
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aL
	m.StepsLeft = c - 1
	cy = Fn1052(m, d, 8630870, aL)
	a = m.M
	c = m.StepsLeft
	m.G0 = x + aM
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 8431694
	cz = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cz
	aN = b + 400
	cA = m.G0
	aO = 16
	y = cA - aO
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aN
	m.StepsLeft = c - 1
	cB = Fn1052(m, d, 8630870, aN)
	a = m.M
	c = m.StepsLeft
	m.G0 = y + aO
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 8487603
	cC = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = cC
	aP = b + 384
	cD = m.G0
	aQ = 16
	z = cD - aQ
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aP
	m.StepsLeft = c - 1
	cE = Fn1052(m, d, 8630870, aP)
	a = m.M
	c = m.StepsLeft
	m.G0 = z + aQ
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 8447288
	cF = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = cF
	aR = b + 368
	cG = m.G0
	aS = 16
	A = cG - aS
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aR
	m.StepsLeft = c - 1
	cH = Fn1052(m, d, 8630870, aR)
	a = m.M
	c = m.StepsLeft
	m.G0 = A + aS
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 8432560
	cI = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cI
	aT = b + 352
	cJ = m.G0
	aU = 16
	B = cJ - aU
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aT
	m.StepsLeft = c - 1
	cK = Fn1052(m, d, 8630870, aT)
	a = m.M
	c = m.StepsLeft
	m.G0 = B + aU
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 8441499
	cL = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cL
	aV = b + 336
	cM = m.G0
	aW = 16
	C = cM - aW
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aV
	m.StepsLeft = c - 1
	cN = Fn1052(m, d, 8630870, aV)
	a = m.M
	c = m.StepsLeft
	m.G0 = C + aW
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 8489964
	cO = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cO
	aX = b + 320
	cP = m.G0
	aY = 16
	D = cP - aY
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aX
	m.StepsLeft = c - 1
	cQ = Fn1052(m, d, 8630870, aX)
	a = m.M
	c = m.StepsLeft
	m.G0 = D + aY
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 8448106
	cR = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cR
	aZ = b + 304
	cS = m.G0
	a0 = 16
	E = cS - a0
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aZ
	m.StepsLeft = c - 1
	cT = Fn1052(m, d, 8630870, aZ)
	a = m.M
	c = m.StepsLeft
	m.G0 = E + a0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 8436092
	cU = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cU
	a1 = b + 288
	cV = m.G0
	a2 = 16
	F = cV - a2
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a1
	m.StepsLeft = c - 1
	cW = Fn1052(m, d, 8630870, a1)
	a = m.M
	c = m.StepsLeft
	m.G0 = F + a2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 8430790
	cX = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cX
	a3 = b + 272
	cY = m.G0
	a4 = 16
	G = cY - a4
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = a3
	m.StepsLeft = c - 1
	cZ = Fn1052(m, d, 8630870, a3)
	a = m.M
	c = m.StepsLeft
	m.G0 = G + a4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 8495624
	c0 = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c0
	a5 = b + 256
	c1 = m.G0
	a6 = 16
	H = c1 - a6
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = a5
	m.StepsLeft = c - 1
	c2 = Fn1052(m, d, 8630870, a5)
	a = m.M
	c = m.StepsLeft
	m.G0 = H + a6
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 8477125
	c3 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c3
	a7 = b + 240
	c4 = m.G0
	a8 = 16
	I = c4 - a8
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a7
	m.StepsLeft = c - 1
	c5 = Fn1052(m, d, 8630870, a7)
	a = m.M
	c = m.StepsLeft
	m.G0 = I + a8
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 8510403
	c6 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c6
	a9 = b + 224
	c7 = m.G0
	ba = 16
	J = c7 - ba
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a9
	m.StepsLeft = c - 1
	c8 = Fn1052(m, d, 8630870, a9)
	a = m.M
	c = m.StepsLeft
	m.G0 = J + ba
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 8495062
	c9 = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c9
	bb = b + 208
	da = m.G0
	bc = 16
	K = da - bc
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bb
	m.StepsLeft = c - 1
	db = Fn1052(m, d, 8630870, bb)
	a = m.M
	c = m.StepsLeft
	m.G0 = K + bc
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 8453128
	dc = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dc
	bd = b + 192
	dd = m.G0
	be = 16
	L = dd - be
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bd
	m.StepsLeft = c - 1
	de = Fn1052(m, d, 8630870, bd)
	a = m.M
	c = m.StepsLeft
	m.G0 = L + be
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 8480118
	df = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = df
	bf = b + 176
	dg = m.G0
	bg = 16
	N = dg - bg
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bf
	m.StepsLeft = c - 1
	dh = Fn1052(m, d, 8630870, bf)
	a = m.M
	c = m.StepsLeft
	m.G0 = N + bg
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 8432518
	di = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = di
	bh = b + 160
	dj = m.G0
	bi = 16
	O = dj - bi
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bh
	m.StepsLeft = c - 1
	dk = Fn1052(m, d, 8630870, bh)
	a = m.M
	c = m.StepsLeft
	m.G0 = O + bi
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8460669
	dl = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dl
	bj = b + 144
	dm = m.G0
	bk = 16
	P = dm - bk
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bj
	m.StepsLeft = c - 1
	dn = Fn1052(m, d, 8630870, bj)
	a = m.M
	c = m.StepsLeft
	m.G0 = P + bk
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 8494843
	do = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = do
	bl = b + 128
	dp = m.G0
	bm = 16
	Q = dp - bm
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bl
	m.StepsLeft = c - 1
	dq = Fn1052(m, d, 8630870, bl)
	a = m.M
	c = m.StepsLeft
	m.G0 = Q + bm
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8431983
	dr = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dr
	bn = b + 112
	ds = m.G0
	bo = 16
	R = ds - bo
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bn
	m.StepsLeft = c - 1
	dt = Fn1052(m, d, 8630870, bn)
	a = m.M
	c = m.StepsLeft
	m.G0 = R + bo
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8432100
	du = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = du
	bp = b + 96
	dv = m.G0
	bq = 16
	S = dv - bq
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bp
	m.StepsLeft = c - 1
	dw = Fn1052(m, d, 8630870, bp)
	a = m.M
	c = m.StepsLeft
	m.G0 = S + bq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8466697
	dx = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dx
	br = b + 80
	dy = m.G0
	bs = 16
	T = dy - bs
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = br
	m.StepsLeft = c - 1
	dz = Fn1052(m, d, 8630870, br)
	a = m.M
	c = m.StepsLeft
	m.G0 = T + bs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8534383
	dA = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA
	bt = b - -64
	dB = m.G0
	bu = 16
	U = dB - bu
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bt
	m.StepsLeft = c - 1
	dC = Fn1052(m, d, 8630870, bt)
	a = m.M
	c = m.StepsLeft
	m.G0 = U + bu
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8535631
	dD = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dD
	bv = b + 48
	dE = m.G0
	bw = 16
	V = dE - bw
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bv
	m.StepsLeft = c - 1
	dF = Fn1052(m, d, 8630870, bv)
	a = m.M
	c = m.StepsLeft
	m.G0 = V + bw
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8453068
	dG = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dG
	bx = b + 32
	dH = m.G0
	by = 16
	W = dH - by
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bx
	m.StepsLeft = c - 1
	dI = Fn1052(m, d, 8630870, bx)
	a = m.M
	c = m.StepsLeft
	m.G0 = W + by
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8441818
	dJ = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dJ
	X = 16
	bz = b + X
	dK = m.G0
	Y = dK - X
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bz
	m.StepsLeft = c - 1
	dL = Fn1052(m, d, 8630870, bz)
	a = m.M
	c = m.StepsLeft
	m.G0 = Y + X
	*(*int32)(unsafe.Add(a, uint32(b))) = 8453075
	dM = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dM
	dN = m.G0
	bA = 16
	Z = dN - bA
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = b
	m.StepsLeft = c - 1
	dO = Fn1052(m, d, 8630870, b)
	a = m.M
	c = m.StepsLeft
	m.G0 = Z + bA
	m.StepsLeft = c - 1
	dP = Fn985(m, 8634608, 511, 1, d)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn929(m, l0)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5224(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, S, T, U, V, aA, d, aB, bG, aC, aD, y, aE, bH, aF, bI int32
	var z, W, o, u, bJ, h, bK, c, bL, aG, bM, X, aH, Y, bN, bO int32
	var bP, Z, bQ, bR, A, bS, bT, aI, bU, bV, bW, B, bX, aJ, aa, bY int32
	var bZ, ab, aK, ac, b0, b1, b2, ad, b3, b4, C, b5, b6, aL, b7, ae int32
	var b8, b9, ca, cb, cc, cd, af, ce, D, aM, aN, ag, ah, E, F, ai int32
	var cf, cg, ch, aO, ci, aP, aQ, aR, cj, ck, aS, aT, cl, aU, cm, cn int32
	var co, aV, aW, cp, cq, cr, cs, ct, cu, aj, cv, p, G, cw, aX, i int32
	var H, cx, aY, aZ, ak, cy, a0, a1, cz, a2, a3, al, cA, a4, a5, I int32
	var J, a6, cB, cC, cD, a7, cE, a8, cF, a9, cG, cH, cI, ba, cJ, cK int32
	var cL, j, am, cM, e, cN, bb, cO, an, bc, ao, cP, q, r, cQ, k int32
	var K, cR, bd, be, ap, cS, bf, bg, cT, bh, bi, aq, cU, bj, bk, ar int32
	var L, bl, as, bm, at, cV, s, cW, cX, au, bn, av, cY, l, N, cZ int32
	var bo, n, O, c0, bp, bq, aw, c1, br, bs, c2, bt, bu, ax, c3, bv int32
	var bw, v, bx, by, bz, bA, w, c4, c5, c6, c7, c8, c9, da, bB, bC int32
	var db, dc, dd, de, df, dg, g, dh, di, dj, dk, bD int32
	var dl, bE, t, bF, P, x, dm, Q, ay, az, dn int64
	var R float64
	f = 0
	S = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+296))
	T = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = l0
	U = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = l1
	V = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(V)+40)) = dl
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = aA
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aC = 8
	*(*int64)(unsafe.Add(a, uint32(S-aC))) = 4294967296
	aD = 12
	y = S - aD
	*(*int32)(unsafe.Add(a, uint32(y))) = bG + 48
	*(*int32)(unsafe.Add(a, uint32(aB))) = y
	aE = S - 16
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	bH = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(bH)+36)) = y
	aF = *(*int32)(unsafe.Add(a, uint32(d)+112))
	bI = *(*int32)(unsafe.Add(a, uint32(aF)+60))
	*(*int32)(unsafe.Add(a, uint32(aF)+60)) = aE
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = U + 24
	o = V + 40
	u = T + aC
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	h = bJ + 72
	bK = m.G0
	c = bK - 32
	m.G0 = c
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bL + aA
	aG = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	if bM == f {
		goto t
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aG)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	B = bW
g:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if bX&32 == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aJ&3 != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	if aa == 0 {
		goto e
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+68)))
	if bY != 1 {
		goto e
	}
	bZ = 2
	*(*uint8)(unsafe.Add(a, uint32(aa)+68)) = uint8(bZ)
e:
	ab = *(*int32)(unsafe.Add(a, uint32(z)+60))
	aK = ab & 3
	if 2 <= uint32(aK) {
		goto u
	}
	ad = ab & -4
	b3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	if b3&1 != 0 {
		goto v
	}
	C = ad
w:
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	if b5&1 != 0 {
		goto x
	}
	aL = C
y:
	b7 = *(*int32)(unsafe.Add(a, uint32(aL+32)))
	ae = b7
o:
	b8 = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b9+ca+33))))
	cc = *(*int32)(unsafe.Add(a, uint32(cb<<2)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	m.StepsLeft = b - 1
	Fn4321(m, d, l2, 8590533, c)
	a = m.M
	b = m.StepsLeft
	bE = *(*int64)(unsafe.Add(a, uint32(W)))
	if bE&-4294967296 == -498216206336 {
		goto z
	}
	m.StepsLeft = b - 1
	cd = Fn6873(m, d, W, -1, o)
	a = m.M
	b = m.StepsLeft
	af = cd
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 12
	ce = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ce
	if af == 0 {
		g = f
		goto b
	}
	D = c + 16
	m.StepsLeft = b - 1
	Fn4324(m, 8460291, d, z, l2, 4, W, o, u)
	a = m.M
	b = m.StepsLeft
	t = *(*int64)(unsafe.Add(a, uint32(o)))
	bF = t & -4294967296
	if bF == -541165879296 {
		goto B
	}
	if 18446743528248705023 < uint64(t) {
		goto h
	}
	R = base.F64_reinterpret_i64(t)
	aN = 0
	if base.B2i32(base.F64_ge(R, float64(-2.147483648e+09)) == aN)|base.B2i32(9218868437227405311 < uint64(t&9223372036854775807))|base.B2i32(base.F64_le(R, float64(2.147483647e+09)) == aN) != 0 {
		goto h
	}
	ag = base.I32_trunc_sat_f64_s(R)
	if ag < 0 {
		goto h
	}
	if base.F64_eq(R, base.F64_convert_i32_s(ag)) != 0 {
		F = ag
		goto p
	}
h:
	if bF != -489626271744 {
		goto a
	}
	ah = base.I32_wrap_i64(t)
	E = *(*int32)(unsafe.Add(a, uint32(ah)))
	if E&2048 == 0 {
		goto C
	}
	F = int32(uint32(E) >> 16)
p:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(ai)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aO = *(*int32)(unsafe.Add(a, uint32(ch)+20))
	if aO == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if ci == 0 {
		goto q
	}
	aP = 1
	aS = ai
	aT = F<<(uint(aP)%32) | aP
D:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + 48
	cl = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cl
	aU = c + 28
	cm = *(*int32)(unsafe.Add(a, uint32(aS)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aV = *(*int32)(unsafe.Add(a, uint32(co)+20))
	if aV != 0 {
		goto E
	}
F:
	m.StepsLeft = b - 1
	cp = Fn6978(m, d, D, u, aU, h)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	if cp != 0 {
		goto c
	}
	g = f
b:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	m.G0 = c + 32
	dj = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(dk)+60)) = bI
	az = -523986010112
	*(*int64)(unsafe.Add(a, uint32(V)+40)) = az
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = az
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = az
	if g != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = b
	return -506806140916
t:
	X = *(*int32)(unsafe.Add(a, uint32(z)+60))
	aH = X & 3
	if 2 <= uint32(aH) {
		goto H
	}
	Z = X & -4
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	if bQ&1 != 0 {
		goto I
	}
	A = Z
J:
	bS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if bS&1 != 0 {
		goto K
	}
	aI = A
L:
	bU = *(*int32)(unsafe.Add(a, uint32(aI+32)))
	B = bU
	goto g
M:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if aH == 3 {
		goto M
	}
	Y = X & -4
	bN = 0
	bO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	if bO&1 == bN {
		B = Y
		goto g
	}
	bP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	B = bP & -8
	goto g
I:
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	A = bR & -8
	goto J
K:
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	aI = bT & -8
	goto L
c:
	g = 1
	goto b
i:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bB = *(*int32)(unsafe.Add(a, uint32(da)+20))
	if bB != 0 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	db = Fn6978(m, d, D, u, j, h)
	a = m.M
	b = m.StepsLeft
	dc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	if db != 0 {
		goto c
	}
	g = f
	goto b
P:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if aK == 3 {
		goto P
	}
	ac = ab & -4
	b0 = 0
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)))))
	if b1&1 == b0 {
		ae = ac
		goto o
	}
	b2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)))))
	ae = b2 & -8
	goto o
v:
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	C = b4 & -8
	goto w
x:
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	aL = b6 & -8
	goto y
z:
	af = base.I32_wrap_i64(bE)
	goto A
a:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + 48
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cL
	j = c + 28
	P = *(*int64)(unsafe.Add(a, uint32(o)))
	x = P & -4294967296
	if x <= -489626271745 {
		goto Q
	}
	if x == -485331304448 {
		goto R
	}
	if x != -489626271744 {
		goto j
	}
	au = base.I32_wrap_i64(P)
	bn = *(*int32)(unsafe.Add(a, uint32(au)))
	if bn&8 == 0 {
		goto S
	}
	l = au
	N = bn
T:
	if N&512 == 0 {
		w = l
		goto f
	}
	if N&2048 != 0 {
		goto U
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if bo&64 != 0 {
		goto V
	}
	n = cZ
W:
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bo&1024 != 0 {
		goto X
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	bt = (c2 + 208) & 255
	if uint32(O) < 2 {
		v = bt
		goto k
	}
	bu = bt
	ax = n + 2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	bv = bu*10 + (c3+208)&255
	bw = ax + 2
	if uint32(bw) < uint32(n+O<<1) {
		bu = bv
		ax = bw
		goto Y
	}
	v = bv
k:
	if v < 0 {
		w = l
		goto f
	}
	bx = v
Z:
	by = 1
	w = bx<<(uint(by)%32) | by
f:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	goto i
C:
	if E&8 == 0 {
		goto aa
	}
	p = ah
	G = E
ab:
	if G&512 != 0 {
		goto ac
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(a9)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	ba = *(*int32)(unsafe.Add(a, uint32(cI)+20))
	if ba != 0 {
		goto ad
	}
ae:
	m.StepsLeft = b - 1
	cK = Fn7011(m, d, a9, p, h)
	a = m.M
	b = m.StepsLeft
	if cK != 0 {
		goto c
	}
	goto a
B:
	aM = base.I32_wrap_i64(t)
	if 0 <= aM {
		F = aM
		goto p
	}
	goto a
q:
	aQ = 1
	aR = F<<(uint(aQ)%32) | aQ
	m.StepsLeft = b - 1
	cj = Fn7011(m, d, ai, aR, h)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = ck
	aT = aR
	goto D
af:
	m.StepsLeft = b - 1
	cs = m.T0[aW].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, D, u, aU, h)
	a = m.M
	b = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	if cs != 0 {
		goto c
	}
	g = f
	goto b
E:
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if aW != 0 {
		goto af
	}
	goto F
aa:
	m.StepsLeft = b - 1
	aj = Fn6706(m, d, ah)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		g = f
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	p = aj
	G = cv
	goto ab
ac:
	if G&2048 != 0 {
		goto ag
	}
	cw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if aX&64 != 0 {
		goto ah
	}
	i = cw
ai:
	H = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aX&1024 != 0 {
		goto aj
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	a2 = (cz + 208) & 255
	if uint32(H) < 2 {
		I = a2
		goto l
	}
	a3 = a2
	al = i + 2
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	a4 = a3*10 + (cA+208)&255
	a5 = al + 2
	if uint32(a5) < uint32(i+H<<1) {
		a3 = a4
		al = a5
		goto ak
	}
	I = a4
l:
	J = I
al:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(a6)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	a7 = *(*int32)(unsafe.Add(a, uint32(cD)+20))
	if a7 == 0 {
		goto am
	}
	if J < 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if cE != 0 {
		goto a
	}
an:
	a8 = 1
	m.StepsLeft = b - 1
	cF = Fn7011(m, d, a6, J<<(uint(a8)%32)|a8, h)
	a = m.M
	b = m.StepsLeft
	if cF == 0 {
		goto a
	}
	goto c
ag:
	J = int32(uint32(G) >> 16)
	goto al
ah:
	i = p + 8
	goto ai
aj:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aY = (cx - 48) & 255
	if uint32(H) < 2 {
		I = aY
		goto l
	}
	aZ = aY
	ak = i + 1
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	a0 = aZ*10 + (cy-48)&255
	a1 = ak + 1
	if uint32(a1) < uint32(i+H) {
		aZ = a0
		ak = a1
		goto ao
	}
	I = a0
	goto l
am:
	if 0 <= J {
		goto an
	}
	goto a
ad:
	cJ = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if cJ != 0 {
		goto a
	}
	goto ae
m:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	g = f
	goto b
j:
	m.StepsLeft = b - 1
	c4 = Fn6727(m, d, o, j)
	a = m.M
	b = m.StepsLeft
	if c4 != 0 {
		goto i
	}
	goto m
R:
	w = base.I32_wrap_i64(P) | 4
	goto f
ap:
	bz = base.I32_wrap_i64(P)
	if bz < 0 {
		goto j
	}
	bA = 1
	w = bz<<(uint(bA)%32) | bA
	goto f
Q:
	if x == -541165879296 {
		goto ap
	}
	if x != -498216206336 {
		goto j
	}
	am = 0
	cM = m.G0
	e = cM - 16
	m.G0 = e
	dm = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(e))) = d + 52
	cN = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cN
	bb = e + 8
	m.StepsLeft = b - 1
	cO = Fn6869(m, d, 3, bb)
	a = m.M
	b = m.StepsLeft
	if cO == am {
		s = am
		goto d
	}
	Q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ay = Q & -4294967296
	if ay != -541165879296 {
		goto aq
	}
	bm = base.I32_wrap_i64(Q)
	if bm < 0 {
		goto r
	}
	at = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm<<(uint(at)%32) | at
	s = at
d:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	m.G0 = e + 16
	if s != 0 {
		goto i
	}
	goto m
r:
	m.StepsLeft = b - 1
	cV = Fn6727(m, d, bb, j)
	a = m.M
	b = m.StepsLeft
	s = cV
	goto d
ar:
	*(*int32)(unsafe.Add(a, uint32(j))) = base.I32_wrap_i64(Q) | 4
	s = 1
	goto d
aq:
	if ay == -485331304448 {
		goto ar
	}
	if ay != -489626271744 {
		goto r
	}
	an = base.I32_wrap_i64(Q)
	bc = *(*int32)(unsafe.Add(a, uint32(an)))
	if bc&8 == 0 {
		goto as
	}
	q = bc
	r = an
at:
	if q&512 == 0 {
		as = r
		goto s
	}
	if q&2048 != 0 {
		goto au
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if q&64 != 0 {
		goto av
	}
	k = cQ
aw:
	K = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if q&1024 != 0 {
		goto ax
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	bh = (cT + 208) & 255
	if uint32(K) < 2 {
		L = bh
		goto n
	}
	bi = bh
	aq = k + 2
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	bj = bi*10 + (cU+208)&255
	bk = aq + 2
	if uint32(bk) < uint32(k+K<<1) {
		bi = bj
		aq = bk
		goto ay
	}
	ar = bj
az:
	if ar < 0 {
		as = r
		goto s
	}
	L = ar
n:
	bl = 1
	as = L<<(uint(bl)%32) | bl
s:
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	s = 1
	goto d
as:
	m.StepsLeft = b - 1
	ao = Fn6706(m, d, an)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		s = am
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ao)))
	q = cP
	r = ao
	goto at
au:
	L = int32(uint32(q) >> 16)
	goto n
av:
	k = r + 8
	goto aw
ax:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bd = (cR - 48) & 255
	if uint32(K) < 2 {
		L = bd
		goto n
	}
	be = bd
	ap = k + 1
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bf = be*10 + (cS-48)&255
	bg = ap + 1
	if uint32(bg) < uint32(k+K) {
		be = bf
		ap = bg
		goto aA
	}
	ar = bf
	goto az
S:
	m.StepsLeft = b - 1
	av = Fn6706(m, d, au)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, uint32(av)))
	l = av
	N = cY
	goto T
U:
	bx = int32(uint32(N) >> 16)
	goto Z
V:
	n = l + 8
	goto W
X:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bp = (c0 - 48) & 255
	if uint32(O) < 2 {
		v = bp
		goto k
	}
	bq = bp
	aw = n + 1
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	br = bq*10 + (c1-48)&255
	bs = aw + 1
	if uint32(bs) < uint32(n+O) {
		bq = br
		aw = bs
		goto aB
	}
	v = br
	goto k
aC:
	m.StepsLeft = b - 1
	de = m.T0[bC].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, D, u, j, h)
	a = m.M
	b = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	if de == 0 {
		g = f
		goto b
	}
	goto c
N:
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if bC != 0 {
		goto aC
	}
	goto O
G:
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	dn = *(*int64)(unsafe.Add(a, uint32(bD)+72))
	*(*int64)(unsafe.Add(a, uint32(bD)+72)) = -523986010112
	m.StepsLeft = b
	return dn
}
func Fn5245(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var v, w, T, e, U, aT, V, W, n, X, aU, Y, aV, l, Z, aW int32
	var aX, b, aY, aa, aZ, x, ab, y, a0, a1, a2, z, a3, a4, o, a5 int32
	var a6, ac, a7, a8, a9, p, ad, ba, ae, A, bb, bc, bd, be, B, af int32
	var C, bf, bg, bh, D, bi, bj, q, bk, bl, ag, bm, r, bn, bo, ah int32
	var bp, ai, bq, aj, ak, br, bs, c, bt, bu, f, al, am, an, bv, ao int32
	var ap, bw, bx, E, aq, i, by, s, ar, F, bz, bA, G, bB, bC, bD int32
	var as, bE, bF, H, bG, bH, at, bI, bJ, bK, bL, bM, g, bN, bO, bP int32
	var bQ, bR, au, bS, bT, bU, bV, av, bW, t, aw, bX, bY, bZ, ax, b0 int32
	var b1, b2, ay, b3, b4, I, b5, b6, b7, az, b8, b9, ca, cb, cc, J int32
	var cd, aA, ce, cf, cg, aB, ch, ci, cj, aC, ck, cl, K, cm, cn, co int32
	var aD, cp, cq, cr, cs, L, ct, aE, aF, k, cu, N, cv, cw, cx, aG int32
	var cy, cz, cA, aH, aI, aJ, cB, cC, cD, cE, O, j, cF, u, aK, P int32
	var cG, cH, Q, cI, cJ, cK, aL, cL, cM, R, cN, cO, aM, cP, cQ, cR int32
	var cS, cT, h, cU, cV, cW, cX, aN int32
	var aO, aP, aQ, aR, aS, S, cY int64
	v = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = l0
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = T
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	V = 8
	*(*int64)(unsafe.Add(a, uint32(v-V))) = 4294967296
	W = 12
	n = v - W
	*(*int32)(unsafe.Add(a, uint32(n))) = aT + 48
	*(*int32)(unsafe.Add(a, uint32(U))) = n
	X = v - 16
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	aU = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(aU)+36)) = n
	Y = *(*int32)(unsafe.Add(a, uint32(e)+112))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+60))
	*(*int32)(unsafe.Add(a, uint32(Y)+60)) = X
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = w + V
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aX = m.G0
	b = aX - 352
	m.G0 = b
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aY + T
	aa = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	if aZ == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	p = a9
e:
	ad = l2 + 16
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ba&32 == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ae&3 != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	if A == 0 {
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(A)+68)))
	if bb != 1 {
		goto d
	}
	bc = 2
	*(*uint8)(unsafe.Add(a, uint32(A)+68)) = uint8(bc)
d:
	m.StepsLeft = d - 1
	Fn4321(m, e, l2, 8454535, 0)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn4323(m, e, l, l2)
	a = m.M
	d = m.StepsLeft
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bd&3 == 2 {
		goto f
	}
	be = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if be&1 != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)+60))
	af = B & 3
	if 2 <= uint32(af) {
		goto j
	}
	D = B & -4
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if bi&1 != 0 {
		goto k
	}
	q = D
l:
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if bk&1 != 0 {
		goto m
	}
	ag = q
n:
	bm = *(*int32)(unsafe.Add(a, uint32(ag+32)))
	r = bm
g:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e + 16
	bn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 336
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = r
	bo = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	ah = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if ah != 0 {
		goto o
	}
	ai = 0
p:
	bq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	ak = 16
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ak))))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+68))
	c = b + ak
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = c | 4
	bt = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(bt)
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25412100
	aO = 34359738368
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aO
	bu = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(bu)
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e + 68
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bs
	am = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	an = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = f
	bv = 19
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ai + bo
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b + 344
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = -64512
	ao = b + 256
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ao
	ap = br & 3
	*(*uint8)(unsafe.Add(a, uint32(b)+321)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(b)+323)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+322)) = uint8(base.B2i32(aj|ap == f))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+306)))
	if bw != al {
		k = f
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+312))
	aQ = *(*int64)(unsafe.Add(a, uint32(bx)))
	if aQ&-4294967296 != -498216206336 {
		k = f
		goto c
	}
	E = base.I32_wrap_i64(aQ)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+288))
	i = 0
	by = m.G0
	s = by - 16
	m.G0 = s
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(ar)))
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if bz != 25358736 {
		g = i
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = bA - 16
	bB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if bB != bC {
		g = i
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bD&128 != 0 {
		g = i
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(as)+968))
	if bE != 0 {
		g = i
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(as)+72))
	H = *(*int32)(unsafe.Add(a, uint32(bF+56)))
	bG = *(*int32)(unsafe.Add(a, uint32(H)+872))
	if ar == bG {
		goto q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if bH == 0 {
		g = i
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(H)+36))
	if at == 0 {
		g = i
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bI != at {
		g = i
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aq)+112))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[11])))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	m.StepsLeft = d - 1
	Fn6986(m, s+8, E, bL|4)
	a = m.M
	d = m.StepsLeft
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	g = base.B2i32(bM == 0)
a:
	m.G0 = s + 16
	if g == 0 {
		k = f
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+976))
	if bO != 0 {
		k = f
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+288))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+88))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+312))
	au = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(au)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if bQ != bU {
		k = f
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bV + av
	bW = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bW + av
	t = b + 32
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aw == bX {
		goto r
	}
	ax = aw
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+b0))) = uint8(b1)
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	I = ay
t:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b5 == I {
		goto u
	}
	az = I
v:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(az+b8))) = uint8(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ca + 1
w:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cc + 1
	J = 0
	m.StepsLeft = d - 1
	Fn4706(m, c, J)
	a = m.M
	d = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(au)))
	m.StepsLeft = d - 1
	Fn11169(m, c, J, cd, 4, J, 20)
	a = m.M
	d = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aA == ce {
		goto x
	}
	aB = aA
y:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ci = 98
	*(*uint8)(unsafe.Add(a, uint32(aB+ch))) = uint8(ci)
	cj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = cj + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aC
	K = aC
z:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cm == K {
		goto A
	}
	aD = K
B:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+cp))) = uint8(cq)
	cr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cr + 1
C:
	L = 1
	ct = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ct + L
	aE = 0
	m.StepsLeft = d - 1
	Fn4706(m, c, aE)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Fn11172(m, c, L, aE, 26)
	a = m.M
	d = m.StepsLeft
	aF = 1
	m.StepsLeft = d - 1
	Fn11172(m, c, aF, aF, 63)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = 8504543
	k = L
c:
	if k == 0 {
		goto D
	}
E:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+344))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+320)))
	aG = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+350)) = uint16(aG)
	m.StepsLeft = d - 1
	cy = Fn4344(m, e, b+16, cx, cw, bq, l2, 1, b+350)
	a = m.M
	d = m.StepsLeft
	if cy == aG {
		goto F
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	cA = cz + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(cA)
G:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25412100
	aH = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if ao != aH {
		goto H
	}
I:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an != aI {
		goto J
	}
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if am != aJ {
		goto L
	}
M:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(b)+336))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
f:
	aR = -515396075520
	aS = *(*int64)(unsafe.Add(a, uint32(Z)))
	if aS&-4294967296 != -498216206336 {
		S = aR
		goto h
	}
	O = base.I32_wrap_i64(aS)
	j = 0
	cF = m.G0
	u = cF - 16
	m.G0 = u
	aK = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(aK)))
	cG = *(*int32)(unsafe.Add(a, uint32(P)))
	if cG != 25358736 {
		h = j
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = cH - 16
	cI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if cI != cJ {
		h = j
		goto b
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cK&128 != 0 {
		h = j
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(aL)+968))
	if cL != 0 {
		h = j
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	R = *(*int32)(unsafe.Add(a, uint32(cM+56)))
	cN = *(*int32)(unsafe.Add(a, uint32(R)+872))
	if aK == cN {
		goto N
	}
	cO = *(*int32)(unsafe.Add(a, uint32(R)+32))
	if cO == 0 {
		h = j
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(R)+36))
	if aM == 0 {
		h = j
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if cP != aM {
		h = j
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+112))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[11])))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	m.StepsLeft = d - 1
	Fn6986(m, u+8, O, cS|4)
	a = m.M
	d = m.StepsLeft
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	h = base.B2i32(cT == 0)
b:
	m.G0 = u + 16
	if h == 0 {
		S = aR
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)+88))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+976))
	S = base.I64_extend_i32_u(base.B2i32(cV == 0)) | -515396075520
h:
	*(*int64)(unsafe.Add(a, uint32(aW+72))) = S
	m.G0 = b + 352
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(cX)+60)) = aV
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = -523986010112
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	cY = *(*int64)(unsafe.Add(a, uint32(aN)+72))
	*(*int64)(unsafe.Add(a, uint32(aN)+72)) = -523986010112
	m.StepsLeft = d
	return cY
i:
	x = *(*int32)(unsafe.Add(a, uint32(l)+60))
	ab = x & 3
	if 2 <= uint32(ab) {
		goto O
	}
	z = x & -4
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	if a3&1 != 0 {
		goto P
	}
	o = z
Q:
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	if a5&1 != 0 {
		goto R
	}
	ac = o
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(ac+32)))
	p = a7
	goto e
T:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if ab == 3 {
		goto T
	}
	y = x & -4
	a0 = 0
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if a1&1 == a0 {
		p = y
		goto e
	}
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	p = a2 & -8
	goto e
P:
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	o = a4 & -8
	goto Q
R:
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	ac = a6 & -8
	goto S
U:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if af == 3 {
		goto U
	}
	C = B & -4
	bf = 0
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	if bg&1 == bf {
		r = C
		goto g
	}
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)))))
	r = bh & -8
	goto g
k:
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	q = bj & -8
	goto l
m:
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	ag = bl & -8
	goto n
o:
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = bp + 33
	goto p
q:
	g = 1
	goto a
V:
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(b3)
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	I = b4
	goto t
r:
	m.StepsLeft = d - 1
	bY = Fn11088(m, t, 1, 64)
	a = m.M
	d = m.StepsLeft
	if bY == 0 {
		goto V
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = bZ
	goto s
W:
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cb)
	goto w
u:
	m.StepsLeft = d - 1
	b6 = Fn11088(m, t, 1, 64)
	a = m.M
	d = m.StepsLeft
	if b6 == 0 {
		goto W
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = b7
	goto v
X:
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ck)
	cl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = cl
	goto z
x:
	m.StepsLeft = d - 1
	cf = Fn11088(m, t, 1, 64)
	a = m.M
	d = m.StepsLeft
	if cf == 0 {
		goto X
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = cg
	goto y
Y:
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cs)
	goto C
A:
	m.StepsLeft = d - 1
	cn = Fn11088(m, t, 1, 64)
	a = m.M
	d = m.StepsLeft
	if cn == 0 {
		goto Y
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = co
	goto B
D:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cu + N
	cv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv + N
	m.StepsLeft = d - 1
	Fn11172(m, c, 0, N, 63)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 8514249
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8454535
	m.StepsLeft = d - 1
	Fn4977(m, 32, 8535008, b)
	a = m.M
	d = m.StepsLeft
	goto G
H:
	m.StepsLeft = d - 1
	Fn1062(m, aH)
	a = m.M
	d = m.StepsLeft
	goto I
J:
	m.StepsLeft = d - 1
	Fn1062(m, aI)
	a = m.M
	d = m.StepsLeft
	goto K
L:
	m.StepsLeft = d - 1
	Fn1062(m, aJ)
	a = m.M
	d = m.StepsLeft
	goto M
N:
	h = 1
	goto b
}
func Fn5887(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, a7, b, B, a8, a9, C, ar, as, at, au, av, D, E, aw, i int32
	var F, G, ax, ay, az, o, aA, aB, H, I, J, ba, bb, bc, bd, be int32
	var bf, aC, aD, aE, K, L, N, aF, aG, bg, O, j, P, aH, p, aI int32
	var aJ, Q, bh, R, S, bi, bj, bk, bl, bm, bn, bo, bp, bq, aK, br int32
	var d, T, bs, g, q, h, bt, bu, bv, bw, bx, by, bz, bA, bB, aL int32
	var bC, bD, aM, aN, aO, bE, bF, r, bG, U, bH, bI, V, aP, bJ, bK int32
	var bL, bM, W, X, aQ, e, Y, aR, aS, aT, s, aU, aV, Z, t, bN int32
	var aa, ab, bO, bP, bQ, bR, bS, bT, bU, bV, bW, k, aW, aX, aY, ac int32
	var ad, ae, aZ, a0, bX, af, l, ag, a1, u, a2, a3, ah, bY, ai, aj int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, a4, b8, f, ak, b9, al, am int32
	var n int32
	var a5, ca, cb, cc, an, ao, cd, ce, v, w, cf, x, a6, cg, ch, ci int64
	var ap, aq, cj, ck, y, z, cl int64
	_ = bG
	A = 0
	a7 = m.G0
	b = a7 - 16
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 1 {
		C = 32
		goto h
	}
	if uint32(B) < 2 {
		C = 0
		goto h
	}
	m.StepsLeft = c - 1
	a8 = Fn1423(m, B, b+8)
	a = m.M
	c = m.StepsLeft
	if a8 == 0 {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = base.I32_rotl(a9, int32(5))
h:
	ar = -2
	as = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = -1640531527
	E = 5
	aw = (as ^ base.I32_rotl((at^base.I32_rotl((au^base.I32_rotl((C^av)*D, E))*D, E))*D, E)) * -480352335
	if uint32(aw) <= 1 {
		goto o
	}
	i = aw & ar
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if F == 0 {
		al = A
		am = A
		goto g
	}
	G = l1 + 16
	a5 = *(*int64)(unsafe.Add(a, uint32(G)))
	ax = base.I32_wrap_i64(a5) & 255
	ay = int32(uint32(i) >> (uint(ax) % 32))
	az = 2
	o = F + ay<<(uint(az)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	aA = 32 - ax
	aB = o + int32(1)<<(uint(aA)%32)<<(uint(az)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if H == 0 {
		goto q
	}
	if H&-2 != i {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(aB)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if av != ba {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if au != bb {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if bc != bd {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if at != be {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if as != int32(uint32(bf)>>6)&31 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	x = cb
i:
	g = base.I32_wrap_i64(int64(uint64(x) >> 32))
	q = base.I32_wrap_i64(x)
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if h == 0 {
		goto d
	}
	if q == 0 {
		al = g
		am = A
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bt) < 2 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(bv)
	if bu == 0 {
		goto r
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	m.StepsLeft = c - 1
	bz = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, h, q, 8487296)
	a = m.M
	c = m.StepsLeft
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(bA)
	if bz != 0 {
		goto d
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bB&1 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
t:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aM = 1
	aN = bD - aM
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aN
	aO = 32
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bF != 0 {
		goto u
	}
	r = 0
v:
	if base.B2i32(uint32(r) < 5)|base.B2i32(uint32(int32(uint32(r)>>2)) < uint32(aN)) == 0 {
		goto w
	}
x:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 1 {
		V = aO
		goto j
	}
	if uint32(U) < 2 {
		V = 0
		goto j
	}
	m.StepsLeft = c - 1
	bH = Fn1423(m, U, b+8)
	a = m.M
	c = m.StepsLeft
	if bH == 0 {
		goto y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = base.I32_rotl(bI, int32(5))
j:
	aP = -2
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = -1640531527
	X = 5
	aQ = (bJ ^ base.I32_rotl((bK^base.I32_rotl((bL^base.I32_rotl((V^bM)*W, X))*W, X))*W, X)) * -480352335
	if uint32(aQ) <= 1 {
		goto z
	}
	e = aQ & aP
A:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if Y == 0 {
		goto B
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(G)))
	aR = base.I32_wrap_i64(a6) & 255
	aS = int32(uint32(e) >> (uint(aR) % 32))
	aT = 2
	s = Y + aS<<(uint(aT)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	aU = 32 - aR
	aV = s + int32(1)<<(uint(aU)%32)<<(uint(aT)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		goto C
	}
	if Z&-2 != e {
		goto k
	}
	t = 0
	bN = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = *(*int32)(unsafe.Add(a, uint32(aV)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bN != bO {
		k = t
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if bP != bQ {
		k = t
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if bR != bS {
		k = t
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bT != bU {
		k = t
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	k = base.B2i32(bV == int32(uint32(bW)>>6)&31)
e:
	if k == 0 {
		goto k
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ch
	n = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	m.G0 = b + 16
	m.StepsLeft = c
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	n = i
	goto f
n:
	br = m.G0
	d = br - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8524949
	T = d + 32
	m.StepsLeft = c - 1
	Fn3720(m, T, 8452071, d+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	bs = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = c - 1
	Fn973(m, bs, 8631474, d)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = T
	base.Wasm_trap_unreachable()
	for {
	}
o:
	i = ar
	goto p
q:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+8))
	x = ca
	goto i
a:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aC)
	aD = -1
	cc = *(*int64)(unsafe.Add(a, uint32(b)))
	aE = o
	K = H
	L = 1
	N = F
	aF = aC
	aG = ay
	an = a5
	ao = cc
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aF != 0 {
		O = b
		j = N
		v = an
		w = ao
		P = 1
		goto l
	}
	if K == 1 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = K | 1
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = b + 8
	j = bg
	v = ce
	w = ao
	P = 0
l:
	aH = (L + aG) & int32(int64(aD<<(uint(aA)%32))^int64(aD))
	p = j + aH<<2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	if j != 0 {
		goto F
	}
	aI = 0
G:
	aJ = p + aI<<2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if Q != 0 {
		goto H
	}
	aK = O
I:
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	cf = *(*int64)(unsafe.Add(a, uint32(aK)))
	x = cf
	goto i
E:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	O = b
	j = N
	v = an
	w = cd
	P = 1
	goto l
F:
	aI = int32(1) << (uint(32-base.I32_wrap_i64(v)&255) % 32)
	goto G
b:
	aE = p
	K = Q
	L = L + 1
	N = j
	aF = P
	aG = aH
	an = v
	ao = w
	goto D
H:
	if Q&-2 != i {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = *(*int32)(unsafe.Add(a, uint32(aJ)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	if bh != bi {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bj != bk {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if bl != bm {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if bn != bo {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if bp != int32(uint32(bq)>>6)&31 {
		goto b
	}
	aK = b + 8
	goto I
d:
	al = g
	am = q
	goto g
r:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(bw)
	goto d
s:
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bC + aL
	goto t
u:
	r = aM << (uint(aO-bE) % 32)
	goto v
w:
	m.StepsLeft = c - 1
	bG = Fn3768(m, G, int32(uint32(r)>>1))
	a = m.M
	c = m.StepsLeft
	goto x
y:
	b8 = m.G0
	f = b8 - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8524949
	ak = f + 32
	m.StepsLeft = c - 1
	Fn3720(m, ak, 8452071, f+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	b9 = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = c - 1
	Fn973(m, b9, 8631474, f)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = ak
	base.Wasm_trap_unreachable()
	for {
	}
z:
	e = aP
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	n = e
	goto f
C:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
	n = e
	goto f
k:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aW)
	aX = -1
	ci = *(*int64)(unsafe.Add(a, uint32(b)))
	aY = s
	ac = Z
	ad = 1
	ae = Y
	aZ = aW
	a0 = aS
	ap = a6
	aq = ci
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aZ != 0 {
		af = b
		l = ae
		y = ap
		z = aq
		ag = 1
		goto m
	}
	if ac == 1 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ac | 1
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	af = b + 8
	l = bX
	y = ck
	z = aq
	ag = 0
m:
	a1 = (ad + a0) & int32(int64(aX<<(uint(aU)%32))^int64(aX))
	u = l + a1<<2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	if l != 0 {
		goto L
	}
	a2 = 0
M:
	a3 = u + a2<<2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah != 0 {
		goto N
	}
	a4 = af
O:
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	cl = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cl
	n = e
	goto f
K:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	af = b
	l = ae
	y = ap
	z = cj
	ag = 1
	goto m
L:
	a2 = int32(1) << (uint(32-base.I32_wrap_i64(y)&255) % 32)
	goto M
c:
	aY = u
	ac = ah
	ad = ad + 1
	ae = l
	aZ = ag
	a0 = a1
	ap = y
	aq = z
	goto J
N:
	if ah&-2 != e {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l2)))
	ai = *(*int32)(unsafe.Add(a, uint32(a3)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bY != bZ {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if b0 != b1 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if b2 != b3 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if b4 != b5 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if b6 != int32(uint32(b7)>>6)&31 {
		goto c
	}
	a4 = b + 8
	goto O
}
func Fn6461(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, fE, d, fF, fG, Z, fH, u, aS, cp, fI, fJ, cq, fK, L, h int32
	var cr, cs, ct, cu, fL, cv, cw, fM, fN, fO, ae, fP, fQ, cx, fR, cy int32
	var fS, cz, aT, fT, fU, aU, fV, fW, cA, w, fX, fY, c, x, af, aV int32
	var cB, fZ, cC, f0, cD, cE, aa, N, f1, cF, i, aW, f2, f3, f4, cG int32
	var aX, cH, aY, cI, cJ, aZ, cK, y, O, ag, cL, cM, cN, a0, cO, cP int32
	var a1, ah, cQ, a2, ai, aj, a3, cR, cS, cT, cU, ab, f5, a4, cV, cW int32
	var cX, f6, a5, k, f7, cY, a6, cZ, a7, c0, c1, a8, c2, z, P, ak int32
	var c3, c4, c5, a9, c6, c7, ba, al, c8, bb, am, an, bc, c9, da, db int32
	var dc, f8, bd, f9, ga, gb, A, dd, be, bf, gc, gd, ge, bg, de, df int32
	var dg, gf, bh, gg, gh, gi, gj, bi, l, gk, dh, bj, di, bk, dj, dk int32
	var bl, dl, B, Q, ao, dm, dn, do, bm, dp, dq, bn, ap, dr, bo, aq int32
	var ar, bp, ds, dt, du, dv, bq, n, gl, dw, br, dx, bs, dy, dz, bt int32
	var dA, C, R, as, dB, dC, dD, bu, dE, dF, bv, at, dG, bw, au, av int32
	var bx, dH, dI, dJ, dK, D, dL, by, bz, gm, gn, gp, bA, dM, dN, dO int32
	var gq, bB, gr, gs, gt, gu, bC, o, gv, dP, bD, dQ, bE, dR, dS, bF int32
	var dT, E, S, aw, dU, dV, dW, bG, dX, dY, bH, ax, dZ, bI, ay, az int32
	var bJ, d0, d1, d2, d3, bK, p, gw, d4, bL, d5, bM, d6, d7, bN, d8 int32
	var F, T, aA, d9, ea, eb, bO, ec, ed, bP, aB, ee, bQ, aC, aD, bR int32
	var ef, eg, eh, ei, G, ej, bS, bT, gx, gy, gz, bU, ek, el, em, gA int32
	var bV, gB, gC, gD, gE, bW, q, gF, en, bX, eo, bY, ep, eq, bZ, er int32
	var H, U, aE, es, et, eu, b0, ev, ew, b1, aF, ex, b2, aG, aH, b3 int32
	var ey, ez, eA, eB, b4, r, gG, eC, b5, eD, b6, eE, eF, b7, eG, I int32
	var V, aI, eH, eI, eJ, b8, eK, eL, b9, aJ, eM, ca, aK, aL, cb, eN int32
	var eO, eP, eQ, eR, W, cc, v, aM, eS, aN, eT, aO, eU, gH, eV, gI int32
	var eW, gJ, gK, eX, gL, gM, eY, gN, cd, ce, eZ, gO, X, f, aP, e0 int32
	var gP, gQ, j, cf, gR, cg, gS, ch, e1, ci, cj, e2, gT, e3, e4, e5 int32
	var e6, e7, e8, e9, s, t, fa, gU, fb, gV, fc, gW, fd, gX, aQ, gY int32
	var gZ, g0, g1, fe, ff, fg, g2, g3, g4, fh, g5, fi, g6, fj, g7, g8 int32
	var g9, fk, ha, g, hb, hc, fl, fm, fn, fo, aR, e, hd, ac, he, fp int32
	var hf, hg, fq, hh, fr, hi, fs, Y, hj, hk, hl, hm, hn, J, ho, hp int32
	var hq, hr, hs, ck, ht, hu, hv, hw, hx, hy, hz, hA, ft, hB, fu, hC int32
	var fv, hD, hE, hF, cl, fw, hG, cm, hH, hI, fx int32
	var fy, hJ, cn, fz, hK, hL, hM, hN, hO, hP, hQ, hR, fA, fB, fC, hS int64
	var hT, hU, hV, hW, hX, hY, co, fD, hZ, h0, ad int64
	_, _, _, _, _, _, _, _, _ = fH, gb, gj, gu, gE, he, hj, hs, hG
	K = 0
	fE = m.G0
	d = fE - 112
	m.G0 = d
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	fG = m.G0
	Z = fG - 16
	m.G0 = Z
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 0
	fy = 1000000000
	m.StepsLeft = b - 1
	fH = Fn918(m, K, fy, Z+8)
	a = m.M
	b = m.StepsLeft
	hJ = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	cn = base.I64_div_u_s(hJ, fy)
	m.G0 = Z + 16
	if cn == -1 {
		w = K
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cn
	u = d + 8
	aS = d + 56
	fz = *(*int64)(unsafe.Add(a, uint32(u)))
	if 18310926899920143615 <= uint64(fz-67908586878892801) {
		goto N
	}
O:
	fJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(fJ+40))) = 61
	cq = 0
P:
	if cq == 0 {
		w = K
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if fK != 0 {
		goto Q
	}
	fD = cn
R:
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = fD
	ae = d + 8
	hZ = *(*int64)(unsafe.Add(a, uint32(d+104)))
	m.StepsLeft = b - 1
	fP = Fn934(m, hZ, ae)
	a = m.M
	b = m.StepsLeft
	if fP < 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+40)) = 25351654
	*(*int64)(unsafe.Add(a, uint32(ae)+32)) = 0
	cx = ae
T:
	if cx == 0 {
		w = K
		goto e
	}
	fR = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cy = 60
	fS = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cz = 3600
	aT = fR*cy + fS*cz
	fT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = fT*cy + fU*cz
	fV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fW = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if fV == fW {
		goto U
	}
	cA = aT - aU
	if aT < aU {
		goto V
	}
	w = cA - 86400
e:
	if fF == 2 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	m.StepsLeft = b - 1
	Fn6460(m, l0)
	a = m.M
	b = m.StepsLeft
	fY = m.G0
	c = fY - 8256
	m.G0 = c
	m.StepsLeft = b - 1
	x = Fn926(m, 8539875)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	af = Fn1018(m, x)
	a = m.M
	b = m.StepsLeft
	aV = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aV
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 137438953472
	if 2 <= uint32(af) {
		goto Y
	}
	if af == 0 {
		goto f
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	cD = f0
Z:
	if cD&255 != 47 {
		goto f
	}
	cE = x
	aa = af
aa:
	if 4096 <= uint32(aa) {
		goto f
	}
	if aa != 0 {
		goto ab
	}
ac:
	N = c + 4160
	f1 = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+N))) = uint8(f1)
	m.StepsLeft = b - 1
	cF = Fn1023(m, N, 25498946)
	a = m.M
	b = m.StepsLeft
	if cF != 0 {
		W = cF
		goto l
	}
	i = c - -64
	m.StepsLeft = b - 1
	aW = Fn922(m, N, i)
	a = m.M
	b = m.StepsLeft
	if 4094 < uint32(aW) {
		goto a
	}
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(i+aW))) = uint8(f2)
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if f3 == 47 {
		goto ad
	}
	ab = c + 4160
	m.StepsLeft = b - 1
	f5 = Fn1018(m, ab)
	a = m.M
	b = m.StepsLeft
	a4 = f5 + 1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = 0
	if a4 == cV {
		a5 = cV
		goto af
	}
	cW = a4 - 1
	cX = cW + ab
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if f6 != 47 {
		a4 = cW
		goto ae
	}
	a5 = cX
af:
	if a5 == 0 {
		goto ag
	}
	f8 = 0
	*(*uint8)(unsafe.Add(a, uint32(a5)+1)) = uint8(f8)
	bd = c + 4160
	m.StepsLeft = b - 1
	f9 = Fn1018(m, bd)
	a = m.M
	b = m.StepsLeft
	if 4095 < uint32(f9+aW) {
		goto a
	}
	m.StepsLeft = b - 1
	ga = Fn1018(m, bd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gb = Fn1016(m, ga+bd, c - -64)
	a = m.M
	b = m.StepsLeft
B:
	A = c + 4160
	m.StepsLeft = b - 1
	dd = Fn1023(m, A, 25498946)
	a = m.M
	b = m.StepsLeft
	if dd != 0 {
		W = dd
		goto l
	}
	be = c - -64
	m.StepsLeft = b - 1
	bf = Fn922(m, A, be)
	a = m.M
	b = m.StepsLeft
	if 4094 < uint32(bf) {
		goto a
	}
	gc = 0
	*(*uint8)(unsafe.Add(a, uint32(be+bf))) = uint8(gc)
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if gd != 47 {
		goto ah
	}
	bq = c + 4160
	n = c - -64
	if (n^bq)&3 != 0 {
		goto ai
	}
	if n&3 == 0 {
		C = n
		R = bq
		goto m
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = uint8(dw)
	if dw == 0 {
		goto b
	}
	br = n + 1
	if br&3 == 0 {
		goto aj
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = uint8(dx)
	if dx == 0 {
		goto b
	}
	bs = n + 2
	if bs&3 == 0 {
		goto ak
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = uint8(dy)
	if dy == 0 {
		goto b
	}
	dz = 3
	bt = n + dz
	if bt&dz == 0 {
		goto al
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = uint8(dA)
	if dA == 0 {
		goto b
	}
	C = n + 4
	R = c + 4164
m:
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	dB = -2139062144
	if (16843008-as|as)&dB != dB {
		bw = C
		au = as
		av = R
		goto C
	}
	dC = C
	dD = as
	bu = R
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dD
	dE = 4
	dF = bu + dE
	bv = dC + dE
	at = *(*int32)(unsafe.Add(a, uint32(bv)))
	dG = -2139062144
	if (16843008-at|at)&dG == dG {
		dC = bv
		dD = at
		bu = dF
		goto am
	}
	bw = bv
	au = at
	av = dF
C:
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(au)
	if au&255 == 0 {
		goto b
	}
	bx = bw + 1
	dH = av
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = 1
	dJ = dH + dI
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	*(*uint8)(unsafe.Add(a, uint32(dJ))) = uint8(dK)
	if dK != 0 {
		bx = bx + dI
		dH = dJ
		goto an
	}
b:
	D = c + 4160
	m.StepsLeft = b - 1
	dL = Fn1023(m, D, 25498946)
	a = m.M
	b = m.StepsLeft
	if dL != 0 {
		W = dL
		goto l
	}
	by = c - -64
	m.StepsLeft = b - 1
	bz = Fn922(m, D, by)
	a = m.M
	b = m.StepsLeft
	if 4094 < uint32(bz) {
		goto a
	}
	gm = 0
	*(*uint8)(unsafe.Add(a, uint32(by+bz))) = uint8(gm)
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if gn != 47 {
		goto ao
	}
	bK = c + 4160
	p = c - -64
	if (p^bK)&3 != 0 {
		goto ap
	}
	if p&3 == 0 {
		F = p
		T = bK
		goto n
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = uint8(d4)
	if d4 == 0 {
		goto c
	}
	bL = p + 1
	if bL&3 == 0 {
		goto aq
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = uint8(d5)
	if d5 == 0 {
		goto c
	}
	bM = p + 2
	if bM&3 == 0 {
		goto ar
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = uint8(d6)
	if d6 == 0 {
		goto c
	}
	d7 = 3
	bN = p + d7
	if bN&d7 == 0 {
		goto as
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = uint8(d8)
	if d8 == 0 {
		goto c
	}
	F = p + 4
	T = c + 4164
n:
	aA = *(*int32)(unsafe.Add(a, uint32(F)))
	d9 = -2139062144
	if (16843008-aA|aA)&d9 != d9 {
		bQ = F
		aC = aA
		aD = T
		goto D
	}
	ea = F
	eb = aA
	bO = T
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eb
	ec = 4
	ed = bO + ec
	bP = ea + ec
	aB = *(*int32)(unsafe.Add(a, uint32(bP)))
	ee = -2139062144
	if (16843008-aB|aB)&ee == ee {
		ea = bP
		eb = aB
		bO = ed
		goto at
	}
	bQ = bP
	aC = aB
	aD = ed
D:
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(aC)
	if aC&255 == 0 {
		goto c
	}
	bR = bQ + 1
	ef = aD
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = 1
	eh = ef + eg
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	*(*uint8)(unsafe.Add(a, uint32(eh))) = uint8(ei)
	if ei != 0 {
		bR = bR + eg
		ef = eh
		goto au
	}
c:
	G = c + 4160
	m.StepsLeft = b - 1
	ej = Fn1023(m, G, 25498946)
	a = m.M
	b = m.StepsLeft
	if ej != 0 {
		W = ej
		goto l
	}
	bS = c - -64
	m.StepsLeft = b - 1
	bT = Fn922(m, G, bS)
	a = m.M
	b = m.StepsLeft
	if 4094 < uint32(bT) {
		goto a
	}
	gx = 0
	*(*uint8)(unsafe.Add(a, uint32(bS+bT))) = uint8(gx)
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if gy != 47 {
		goto av
	}
	b4 = c + 4160
	r = c - -64
	if (r^b4)&3 != 0 {
		goto aw
	}
	if r&3 == 0 {
		I = r
		V = b4
		goto o
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = uint8(eC)
	if eC == 0 {
		goto d
	}
	b5 = r + 1
	if b5&3 == 0 {
		goto ax
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = uint8(eD)
	if eD == 0 {
		goto d
	}
	b6 = r + 2
	if b6&3 == 0 {
		goto ay
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = uint8(eE)
	if eE == 0 {
		goto d
	}
	eF = 3
	b7 = r + eF
	if b7&eF == 0 {
		goto az
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = uint8(eG)
	if eG == 0 {
		goto d
	}
	I = r + 4
	V = c + 4164
o:
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	eH = -2139062144
	if (16843008-aI|aI)&eH != eH {
		ca = I
		aK = aI
		aL = V
		goto E
	}
	eI = I
	eJ = aI
	b8 = V
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = eJ
	eK = 4
	eL = b8 + eK
	b9 = eI + eK
	aJ = *(*int32)(unsafe.Add(a, uint32(b9)))
	eM = -2139062144
	if (16843008-aJ|aJ)&eM == eM {
		eI = b9
		eJ = aJ
		b8 = eL
		goto aA
	}
	ca = b9
	aK = aJ
	aL = eL
E:
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(aK)
	if aK&255 == 0 {
		goto d
	}
	cb = ca + 1
	eN = aL
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = 1
	eP = eN + eO
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	*(*uint8)(unsafe.Add(a, uint32(eP))) = uint8(eQ)
	if eQ != 0 {
		cb = cb + eO
		eN = eP
		goto aB
	}
d:
	m.StepsLeft = b - 1
	eR = Fn1023(m, c+4160, 25498946)
	a = m.M
	b = m.StepsLeft
	if eR == 0 {
		goto a
	}
	W = eR
l:
	cc = W + 10
	m.StepsLeft = b - 1
	v = Fn1018(m, cc)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	eS = 255
	if base.B2i32(uint32((aM-48)&eS) < 10)|base.B2i32(uint32((aM&223-65)&eS) < 26) != 0 {
		goto F
	}
	switch aM - 43 {
	case 0, 2:
		goto F
	case 1:
		goto a
	default:
	}
	if aM != 95 {
		goto a
	}
F:
	if v != 1 {
		goto aC
	}
aD:
	gI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(gI) < uint32(eW+v) {
		goto aE
	}
	eX = eW
aF:
	if v != 0 {
		goto aG
	}
aH:
	gM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eY = gM + v
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eY
	cd = eY
aI:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cd != 0 {
		goto aJ
	}
	cl = ce
aK:
	if cl == aV {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
f:
	m.StepsLeft = b - 1
	fw = Fn10587(m)
	a = m.M
	b = m.StepsLeft
	if fw == 0 {
		goto v
	}
	hG = 25958160
	cm = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = fw
	if cm != 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, _consts[17])) = 1364
	*(*int32)(unsafe.Add(a, _consts[16])) = 1363
v:
	m.G0 = c + 8256
aN:
	m.G0 = d + 112
	m.StepsLeft = b
	return
N:
	cp = 0
	m.StepsLeft = b - 1
	Fn935(m, d+88, d+92, cp, d+96)
	a = m.M
	b = m.StepsLeft
	hK = int64(*(*int32)(unsafe.Add(a, uint32(aS)+36)))
	m.StepsLeft = b - 1
	fI = Fn934(m, fz+hK, aS)
	a = m.M
	b = m.StepsLeft
	if cp <= fI {
		cq = aS
		goto P
	}
	goto O
Q:
	hL = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(d)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = hQ
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	L = m.G0
	h = L + -64
	m.G0 = h
	m.StepsLeft = b - 1
	hR = Fn939(m, u)
	a = m.M
	b = m.StepsLeft
	cr = L + -16
	cs = L + -12
	ct = L + -52
	cu = L + -8
	m.StepsLeft = b - 1
	Fn935(m, cr, cs, ct, cu)
	a = m.M
	b = m.StepsLeft
	fL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+52))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+32))
	fM = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if cw != fM {
		goto aO
	}
	fA = 0
aP:
	if 0 <= cw {
		goto aQ
	}
	fB = 0
aR:
	fC = hR - (fB + base.I64_extend_i32_s(cv))
	m.StepsLeft = b - 1
	Fn935(m, cr, cs, ct, cu)
	a = m.M
	b = m.StepsLeft
	hS = int64(*(*int32)(unsafe.Add(a, uint32(h)+52)))
	m.StepsLeft = b - 1
	fN = Fn934(m, fC+hS, L+-48)
	a = m.M
	b = m.StepsLeft
	if 0 <= fN {
		goto aS
	}
	fO = m.G1
	*(*int32)(unsafe.Add(a, uint32(fO+40))) = 61
	co = -1
aT:
	m.G0 = h - -64
	if co == -1 {
		w = K
		goto e
	}
	fD = co
	goto R
aO:
	fA = base.I64_extend_i32_s(fL - cv)
	goto aP
aQ:
	fB = fA
	goto aR
aS:
	hT = *(*int64)(unsafe.Add(a, uint32(h)+56))
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(h)+48))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(u))) = hY
	co = fC
	goto aT
S:
	fQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(fQ+40))) = 61
	cx = 0
	goto T
U:
	w = aT - aU
	goto e
V:
	w = cA + 86400
	goto e
W:
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w == fX {
		goto aN
	}
	goto X
w:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if fx == aV {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, fx)
	a = m.M
	b = m.StepsLeft
	goto v
Y:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cB != 58 {
		cD = cB
		goto Z
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if fZ != 47 {
		goto f
	}
	cC = 1
	cE = x + cC
	aa = af - cC
	goto aa
ab:
	base.MemoryCopy(m, c+4160, cE, aa)
	goto ac
a:
	gN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cd = gN
	goto aI
ad:
	if (i^N)&3 != 0 {
		goto aU
	}
	if i&3 == 0 {
		y = i
		O = N
		goto p
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = uint8(cG)
	if cG == 0 {
		goto g
	}
	aX = i + 1
	if aX&3 == 0 {
		goto aV
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = uint8(cH)
	if cH == 0 {
		goto g
	}
	aY = i + 2
	if aY&3 == 0 {
		goto aW
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = uint8(cI)
	if cI == 0 {
		goto g
	}
	cJ = 3
	aZ = i + cJ
	if aZ&cJ == 0 {
		goto aX
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = uint8(cK)
	if cK == 0 {
		goto g
	}
	y = i + 4
	O = c + 4164
p:
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	cL = -2139062144
	if (16843008-ag|ag)&cL != cL {
		a2 = y
		ai = ag
		aj = O
		goto G
	}
	cM = y
	cN = ag
	a0 = O
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cN
	cO = 4
	cP = a0 + cO
	a1 = cM + cO
	ah = *(*int32)(unsafe.Add(a, uint32(a1)))
	cQ = -2139062144
	if (16843008-ah|ah)&cQ == cQ {
		cM = a1
		cN = ah
		a0 = cP
		goto aY
	}
	a2 = a1
	ai = ah
	aj = cP
G:
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ai)
	if ai&255 == 0 {
		goto g
	}
	a3 = a2 + 1
	cR = aj
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = 1
	cT = cR + cS
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(cU)
	if cU != 0 {
		a3 = a3 + cS
		cR = cT
		goto aZ
	}
g:
	goto B
aU:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	a2 = i
	ai = f4
	aj = N
	goto G
aV:
	y = aX
	O = c + 4161
	goto p
aW:
	y = aY
	O = c + 4162
	goto p
aX:
	y = aZ
	O = c + 4163
	goto p
ag:
	k = c - -64
	if (k^ab)&3 != 0 {
		goto a0
	}
	if k&3 == 0 {
		z = k
		P = ab
		goto q
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = uint8(cY)
	if cY == 0 {
		goto h
	}
	a6 = k + 1
	if a6&3 == 0 {
		goto a1
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = uint8(cZ)
	if cZ == 0 {
		goto h
	}
	a7 = k + 2
	if a7&3 == 0 {
		goto a2
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = uint8(c0)
	if c0 == 0 {
		goto h
	}
	c1 = 3
	a8 = k + c1
	if a8&c1 == 0 {
		goto a3
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = uint8(c2)
	if c2 == 0 {
		goto h
	}
	z = k + 4
	P = c + 4164
q:
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	c3 = -2139062144
	if (16843008-ak|ak)&c3 != c3 {
		bb = z
		am = ak
		an = P
		goto H
	}
	c4 = z
	c5 = ak
	a9 = P
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c5
	c6 = 4
	c7 = a9 + c6
	ba = c4 + c6
	al = *(*int32)(unsafe.Add(a, uint32(ba)))
	c8 = -2139062144
	if (16843008-al|al)&c8 == c8 {
		c4 = ba
		c5 = al
		a9 = c7
		goto a4
	}
	bb = ba
	am = al
	an = c7
H:
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(am)
	if am&255 == 0 {
		goto h
	}
	bc = bb + 1
	c9 = an
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = 1
	db = c9 + da
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(dc)
	if dc != 0 {
		bc = bc + da
		c9 = db
		goto a5
	}
h:
	goto B
a0:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bb = k
	am = f7
	an = ab
	goto H
a1:
	z = a6
	P = c + 4161
	goto q
a2:
	z = a7
	P = c + 4162
	goto q
a3:
	z = a8
	P = c + 4163
	goto q
ah:
	m.StepsLeft = b - 1
	ge = Fn1018(m, A)
	a = m.M
	b = m.StepsLeft
	bg = ge + 1
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = 0
	if bg == de {
		bh = de
		goto a7
	}
	df = bg - 1
	dg = df + A
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if gf != 47 {
		bg = df
		goto a6
	}
	bh = dg
a7:
	if bh != 0 {
		goto a8
	}
	bi = c + 4160
	l = c - -64
	if (l^bi)&3 != 0 {
		goto a9
	}
	if l&3 == 0 {
		B = l
		Q = bi
		goto r
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = uint8(dh)
	if dh == 0 {
		goto i
	}
	bj = l + 1
	if bj&3 == 0 {
		goto ba
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = uint8(di)
	if di == 0 {
		goto i
	}
	bk = l + 2
	if bk&3 == 0 {
		goto bb
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = uint8(dj)
	if dj == 0 {
		goto i
	}
	dk = 3
	bl = l + dk
	if bl&dk == 0 {
		goto bc
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = uint8(dl)
	if dl == 0 {
		goto i
	}
	B = l + 4
	Q = c + 4164
r:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	dm = -2139062144
	if (16843008-ao|ao)&dm != dm {
		bo = B
		aq = ao
		ar = Q
		goto I
	}
	dn = B
	do = ao
	bm = Q
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = do
	dp = 4
	dq = bm + dp
	bn = dn + dp
	ap = *(*int32)(unsafe.Add(a, uint32(bn)))
	dr = -2139062144
	if (16843008-ap|ap)&dr == dr {
		dn = bn
		do = ap
		bm = dq
		goto bd
	}
	bo = bn
	aq = ap
	ar = dq
I:
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(aq)
	if aq&255 == 0 {
		goto i
	}
	bp = bo + 1
	ds = ar
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = 1
	du = ds + dt
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(dv)
	if dv != 0 {
		bp = bp + dt
		ds = du
		goto be
	}
i:
	goto b
a8:
	gg = 0
	*(*uint8)(unsafe.Add(a, uint32(bh)+1)) = uint8(gg)
	m.StepsLeft = b - 1
	gh = Fn1018(m, A)
	a = m.M
	b = m.StepsLeft
	if 4095 < uint32(gh+bf) {
		goto a
	}
	m.StepsLeft = b - 1
	gi = Fn1018(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gj = Fn1016(m, gi+A, be)
	a = m.M
	b = m.StepsLeft
	goto b
a9:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bo = l
	aq = gk
	ar = bi
	goto I
ba:
	B = bj
	Q = c + 4161
	goto r
bb:
	B = bk
	Q = c + 4162
	goto r
bc:
	B = bl
	Q = c + 4163
	goto r
ai:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bw = n
	au = gl
	av = bq
	goto C
aj:
	C = br
	R = c + 4161
	goto m
ak:
	C = bs
	R = c + 4162
	goto m
al:
	C = bt
	R = c + 4163
	goto m
ao:
	m.StepsLeft = b - 1
	gp = Fn1018(m, D)
	a = m.M
	b = m.StepsLeft
	bA = gp + 1
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = 0
	if bA == dM {
		bB = dM
		goto bg
	}
	dN = bA - 1
	dO = dN + D
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if gq != 47 {
		bA = dN
		goto bf
	}
	bB = dO
bg:
	if bB != 0 {
		goto bh
	}
	bC = c + 4160
	o = c - -64
	if (o^bC)&3 != 0 {
		goto bi
	}
	if o&3 == 0 {
		E = o
		S = bC
		goto s
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = uint8(dP)
	if dP == 0 {
		goto j
	}
	bD = o + 1
	if bD&3 == 0 {
		goto bj
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = uint8(dQ)
	if dQ == 0 {
		goto j
	}
	bE = o + 2
	if bE&3 == 0 {
		goto bk
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = uint8(dR)
	if dR == 0 {
		goto j
	}
	dS = 3
	bF = o + dS
	if bF&dS == 0 {
		goto bl
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = uint8(dT)
	if dT == 0 {
		goto j
	}
	E = o + 4
	S = c + 4164
s:
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	dU = -2139062144
	if (16843008-aw|aw)&dU != dU {
		bI = E
		ay = aw
		az = S
		goto J
	}
	dV = E
	dW = aw
	bG = S
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dW
	dX = 4
	dY = bG + dX
	bH = dV + dX
	ax = *(*int32)(unsafe.Add(a, uint32(bH)))
	dZ = -2139062144
	if (16843008-ax|ax)&dZ == dZ {
		dV = bH
		dW = ax
		bG = dY
		goto bm
	}
	bI = bH
	ay = ax
	az = dY
J:
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(ay)
	if ay&255 == 0 {
		goto j
	}
	bJ = bI + 1
	d0 = az
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = 1
	d2 = d0 + d1
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	*(*uint8)(unsafe.Add(a, uint32(d2))) = uint8(d3)
	if d3 != 0 {
		bJ = bJ + d1
		d0 = d2
		goto bn
	}
j:
	goto c
bh:
	gr = 0
	*(*uint8)(unsafe.Add(a, uint32(bB)+1)) = uint8(gr)
	m.StepsLeft = b - 1
	gs = Fn1018(m, D)
	a = m.M
	b = m.StepsLeft
	if 4095 < uint32(gs+bz) {
		goto a
	}
	m.StepsLeft = b - 1
	gt = Fn1018(m, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gu = Fn1016(m, gt+D, by)
	a = m.M
	b = m.StepsLeft
	goto c
bi:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bI = o
	ay = gv
	az = bC
	goto J
bj:
	E = bD
	S = c + 4161
	goto s
bk:
	E = bE
	S = c + 4162
	goto s
bl:
	E = bF
	S = c + 4163
	goto s
ap:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bQ = p
	aC = gw
	aD = bK
	goto D
aq:
	F = bL
	T = c + 4161
	goto n
ar:
	F = bM
	T = c + 4162
	goto n
as:
	F = bN
	T = c + 4163
	goto n
av:
	m.StepsLeft = b - 1
	gz = Fn1018(m, G)
	a = m.M
	b = m.StepsLeft
	bU = gz + 1
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = 0
	if bU == ek {
		bV = ek
		goto bp
	}
	el = bU - 1
	em = el + G
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if gA != 47 {
		bU = el
		goto bo
	}
	bV = em
bp:
	if bV != 0 {
		goto bq
	}
	bW = c + 4160
	q = c - -64
	if (q^bW)&3 != 0 {
		goto br
	}
	if q&3 == 0 {
		H = q
		U = bW
		goto t
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = uint8(en)
	if en == 0 {
		goto k
	}
	bX = q + 1
	if bX&3 == 0 {
		goto bs
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = uint8(eo)
	if eo == 0 {
		goto k
	}
	bY = q + 2
	if bY&3 == 0 {
		goto bt
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = uint8(ep)
	if ep == 0 {
		goto k
	}
	eq = 3
	bZ = q + eq
	if bZ&eq == 0 {
		goto bu
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = uint8(er)
	if er == 0 {
		goto k
	}
	H = q + 4
	U = c + 4164
t:
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	es = -2139062144
	if (16843008-aE|aE)&es != es {
		b2 = H
		aG = aE
		aH = U
		goto K
	}
	et = H
	eu = aE
	b0 = U
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eu
	ev = 4
	ew = b0 + ev
	b1 = et + ev
	aF = *(*int32)(unsafe.Add(a, uint32(b1)))
	ex = -2139062144
	if (16843008-aF|aF)&ex == ex {
		et = b1
		eu = aF
		b0 = ew
		goto bv
	}
	b2 = b1
	aG = aF
	aH = ew
K:
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(aG)
	if aG&255 == 0 {
		goto k
	}
	b3 = b2 + 1
	ey = aH
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = 1
	eA = ey + ez
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(eB)
	if eB != 0 {
		b3 = b3 + ez
		ey = eA
		goto bw
	}
k:
	goto d
bq:
	gB = 0
	*(*uint8)(unsafe.Add(a, uint32(bV)+1)) = uint8(gB)
	m.StepsLeft = b - 1
	gC = Fn1018(m, G)
	a = m.M
	b = m.StepsLeft
	if 4095 < uint32(gC+bT) {
		goto a
	}
	m.StepsLeft = b - 1
	gD = Fn1018(m, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gE = Fn1016(m, gD+G, bS)
	a = m.M
	b = m.StepsLeft
	goto d
br:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	b2 = q
	aG = gF
	aH = bW
	goto K
bs:
	H = bX
	U = c + 4161
	goto t
bt:
	H = bY
	U = c + 4162
	goto t
bu:
	H = bZ
	U = c + 4163
	goto t
aw:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ca = r
	aK = gG
	aL = b4
	goto E
ax:
	I = b5
	V = c + 4161
	goto o
ay:
	I = b6
	V = c + 4162
	goto o
az:
	I = b7
	V = c + 4163
	goto o
aC:
	aN = 0
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = aN + W
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(eT+11))))
	eU = 255
	if base.B2i32(uint32((aO-48)&eU) < 10)|base.B2i32(uint32((aO&223-65)&eU) < 26) != 0 {
		goto x
	}
	switch aO - 43 {
	case 0, 2:
		goto x
	case 1, 3:
		goto a
	case 4:
		goto by
	default:
	}
	if aO != 95 {
		goto a
	}
x:
	eV = aN + 1
	if v-1 != eV {
		aN = eV
		goto bx
	}
	goto aD
by:
	if uint32(v) <= uint32(aN+2) {
		goto a
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(eT+12))))
	if gH == 47 {
		goto a
	}
	goto x
aE:
	m.StepsLeft = b - 1
	gJ = Fn11088(m, c+20, v, 64)
	a = m.M
	b = m.StepsLeft
	if gJ == 0 {
		goto w
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eX = gK
	goto aF
aG:
	gL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	base.MemoryCopy(m, gL+eX, cc, v)
	goto aH
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cd
	if ce != 0 {
		goto bz
	}
	eZ = 1
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eZ
	h0 = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c))) = h0
	gO = m.G0
	X = gO - 80
	m.G0 = X
	f = X + 12
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	gP = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(gP)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	if aP != 0 {
		goto bB
	}
y:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if g8&1 != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = 0
	m.StepsLeft = b - 1
	fk = Fn10583(m, f, X+76)
	a = m.M
	b = m.StepsLeft
	if fk != 0 {
		J = fk
		goto L
	}
	ha = m.G0
	g = ha - 80
	m.G0 = g
	m.StepsLeft = b - 1
	hb = Fn10585(m, f, g+76, g+72, g+68, g - -64)
	a = m.M
	b = m.StepsLeft
	if hb == 0 {
		goto bD
	}
	hc = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(hc)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	fl = *(*int32)(unsafe.Add(a, uint32(g)+72))
	fm = *(*int32)(unsafe.Add(a, uint32(g)+68))
	fn = *(*int32)(unsafe.Add(a, uint32(g)+64))
	fo = *(*int32)(unsafe.Add(a, uint32(g)+76))
	m.StepsLeft = b - 1
	aR = Fn10586(m, fl, fm, fn, int32(uint32(fo)>>31), g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn1061(m, 136)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(aR))) = 25837860
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if hf&4 == 0 {
		Y = e
		goto u
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	fq = hg - 4
	hh = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = hh - 1
	*(*int32)(unsafe.Add(a, uint32(fq))) = fr
	if fr != 0 {
		Y = e
		goto u
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	fs = hi - 4
	if fs == 25542640 {
		Y = e
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, fs)
	a = m.M
	b = m.StepsLeft
	Y = e
u:
	m.G0 = g + 80
	if Y != 0 {
		J = Y
		goto L
	}
	m.StepsLeft = b - 1
	hj = Fn10578(m)
	a = m.M
	b = m.StepsLeft
	hk = 25957880
	hl = *(*int32)(unsafe.Add(a, _consts[15]))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+48))
	m.StepsLeft = b - 1
	hn = m.T0[hm].(func(*base.Module, int32) int32)(m, hk)
	a = m.M
	b = m.StepsLeft
	J = hn
L:
	m.StepsLeft = b - 1
	ho = Fn10578(m)
	a = m.M
	b = m.StepsLeft
	hp = *(*int32)(unsafe.Add(a, uint32(J)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+12))
	m.StepsLeft = b - 1
	hr = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, J, ho)
	a = m.M
	b = m.StepsLeft
	if hr == 0 {
		goto bG
	}
	hw = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = uint16(hw)
	hx = *(*int32)(unsafe.Add(a, uint32(J)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	m.StepsLeft = b - 1
	m.T0[hy].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
M:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if hz&4 == 0 {
		goto z
	}
	hA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ft = hA - 4
	hB = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = hB - 1
	*(*int32)(unsafe.Add(a, uint32(ft))) = fu
	if fu != 0 {
		goto z
	}
	hC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fv = hC - 4
	if fv == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, fv)
	a = m.M
	b = m.StepsLeft
z:
	m.G0 = X + 80
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))))
	if hD != 0 {
		goto w
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))))
	if hE != 0 {
		goto w
	}
	hF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cl = hF
	goto aK
bz:
	eZ = ce
	goto bA
bB:
	if e0 < 0 {
		goto bH
	}
	j = e0
bI:
	cf = 0
	m.StepsLeft = b - 1
	gR = Fn8754(m, f, j, j, cf, cf, cf)
	a = m.M
	b = m.StepsLeft
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if gR != 0 {
		goto bJ
	}
	if cg&4 == 0 {
		goto A
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fh = g4 - 4
	g5 = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = g5 - 1
	*(*int32)(unsafe.Add(a, uint32(fh))) = fi
	if fi != 0 {
		goto A
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fj = g6 - 4
	if fj == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, fj)
	a = m.M
	b = m.StepsLeft
A:
	g7 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(g7)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto y
bH:
	m.StepsLeft = b - 1
	gQ = Fn1018(m, aP)
	a = m.M
	b = m.StepsLeft
	j = gQ
	goto bI
bJ:
	if 0 < j {
		goto bK
	}
	fg = cg
bL:
	g2 = fg&31 | j<<5
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(g2)
	goto y
bM:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	g3 = ff | 65504
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(g3)
	goto y
bK:
	gS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cg&2 != 0 {
		goto bN
	}
	ch = gS
bO:
	e1 = j & 7
	if e1 == 0 {
		goto bP
	}
	ci = aP
	cj = ch
	e2 = e1
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	*(*uint16)(unsafe.Add(a, uint32(cj))) = uint16(gT)
	e3 = cj + 2
	e4 = 1
	e5 = ci + e4
	e6 = e2 - e4
	if e6 != 0 {
		ci = e5
		cj = e3
		e2 = e6
		goto bQ
	}
	e7 = e5
	e8 = e3
	e9 = j & -8
bR:
	if 8 <= uint32(j) {
		goto bS
	}
bT:
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if 1023 < uint32(j) {
		goto bM
	}
	fg = ff
	goto bL
bN:
	ch = X + 18
	goto bO
bP:
	e7 = aP
	e8 = ch
	e9 = j
	goto bR
bS:
	s = e7
	t = e8
	fa = e9 + 8
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(gU)
	fb = 2
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	*(*uint16)(unsafe.Add(a, uint32(t+fb))) = uint16(gV)
	fc = 4
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(s+fb))))
	*(*uint16)(unsafe.Add(a, uint32(t+fc))) = uint16(gW)
	fd = 6
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(s+3))))
	*(*uint16)(unsafe.Add(a, uint32(t+fd))) = uint16(gX)
	aQ = 8
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(s+fc))))
	*(*uint16)(unsafe.Add(a, uint32(t+aQ))) = uint16(gY)
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(s+5))))
	*(*uint16)(unsafe.Add(a, uint32(t+10))) = uint16(gZ)
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(s+fd))))
	*(*uint16)(unsafe.Add(a, uint32(t+12))) = uint16(g0)
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(s+7))))
	*(*uint16)(unsafe.Add(a, uint32(t+14))) = uint16(g1)
	fe = fa - aQ
	if aQ < fe {
		s = s + aQ
		t = t + 16
		fa = fe
		goto bU
	}
	goto bT
bC:
	g9 = 512
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = uint16(g9)
	goto M
bD:
	Y = 0
	goto u
bE:
	hd = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(hd)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(e))) = 25906288
	ac = 0
	m.StepsLeft = b - 1
	he = Fn8750(m, e+4, aR, ac)
	a = m.M
	b = m.StepsLeft
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = ad
	*(*uint8)(unsafe.Add(a, uint32(e)+70)) = uint8(ac)
	*(*uint16)(unsafe.Add(a, uint32(e)+68)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25903012
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = ad
	*(*int64)(unsafe.Add(a, uint32(e)+79)) = ad
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = ad
	*(*uint8)(unsafe.Add(a, uint32(e)+116)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 3600000
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = 4294967297
	*(*uint8)(unsafe.Add(a, uint32(e)+100)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = ad
	fp = 60
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = fo * ((fl*fp+fm)*fp + fn) * 1000
	goto bF
bG:
	hs = 25958160
	ck = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = J
	if ck != 0 {
		goto bV
	}
bW:
	*(*int32)(unsafe.Add(a, _consts[17])) = 1364
	*(*int32)(unsafe.Add(a, _consts[16])) = 1363
	hv = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = uint16(hv)
	goto M
bV:
	ht = *(*int32)(unsafe.Add(a, uint32(ck)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+4))
	m.StepsLeft = b - 1
	m.T0[hu].(func(*base.Module, int32))(m, ck)
	a = m.M
	b = m.StepsLeft
	goto bW
aL:
	hH = *(*int32)(unsafe.Add(a, uint32(cm)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+4))
	m.StepsLeft = b - 1
	m.T0[hI].(func(*base.Module, int32))(m, cm)
	a = m.M
	b = m.StepsLeft
	goto aM
}
func Fn6469(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, bN, c, bO, bP, ap, aq, ar, O, as, r, at, bQ, bR, s, bS int32
	var P, au, bT, av, bU, aw, ax, p, bV, bW, ay, bX, bY, bZ, az, aA int32
	var aB, b0, i, b1, aC, e, b2, t, aD, l, b3, d, Q, b4, u, b5 int32
	var b6, aE, v, aF, B, b7, b8, j, b9, ca, R, cb, aG, aH, C, D int32
	var cc, cd, aI, ce, aJ, cf, aK, k, cg, ch, S, aL, E, ci, cj, ck int32
	var cl, cm, cn, co, T, aM, U, cp, cq, cr, w, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, aN, cE, cF, cG, cH, cI, aO, cJ, aP int32
	var cK, aQ, aR, aS, cL, cM, cN, cO, cP, aT, aU, cQ, x, V, aV, W int32
	var aW, aX, X, aY, f, g, aZ, a0, a1, Y, a2, a3, a4, a5, a6, a7 int32
	var Z, F, G, a8, aa, H, a9, ba, ab, ac, ad, cR, bb, y, bc, cS int32
	var cT, I, bd, n, be, ae, bf, h, cU, af, bg, cV, ag, cW, cX, bh int32
	var cY, bi, cZ, bj, bk, c0, o, bl, J, K, bm, ah, bn, bo, ai, c1 int32
	var bp, z, c2, aj, bq, L, br, bs, bt, ak, al, q, bu, c3, bv, bw int32
	var c4, N, c5, am, bx, by, c6, A, c7, bz, c8, c9, bA, bB, bC, da int32
	var db, bD, bE int32
	var dc, dd, de, bF, bG, an, bH, bI, bJ, bK, bL, df, dg, bM, dh int64
	_, _, _, _ = b5, ck, cn, cE
	ao = 0
	bN = m.G0
	c = bN - 144
	m.G0 = c
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(l0+148))))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(l3+8))))
	dc = *(*int64)(unsafe.Add(a, uint32(l0)+140))
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	if base.I64_extend_i32_u(bO^bP)&65535|(dc^dd) == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	if ap != 0 {
		goto v
	}
w:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = ar
	if aq == ar {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 3628
	de = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = de
	bF = 1000
	bG = base.I64_div_s(l2, bF)
	an = (l2-bG*bF)>>63 + bG
	if an < -8640000000000 {
		goto x
	}
	bH = an
y:
	if 8640000000000 < an {
		goto z
	}
	bI = bH
A:
	m.StepsLeft = b - 1
	O = Fn6465(m, l0, l0+8, bI, c+8)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto B
	}
	as = 152
C:
	r = l0 + as
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if at == 0 {
		goto D
	}
	N = at
E:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if c5 != 0 {
		goto F
	}
	A = ao
G:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(c7) < uint32(bz+A) {
		goto H
	}
	bA = bz
I:
	bB = 1
	bC = A << (uint(bB) % 32)
	if bC != 0 {
		goto J
	}
K:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = db + A
	bE = bB
L:
	m.G0 = c + 144
	m.StepsLeft = b
	return bE
v:
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	goto w
a:
	bE = 0
	goto L
M:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bD == 2 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
	goto a
x:
	bH = -8639999913600
	goto y
z:
	bI = 8640000000000
	goto A
B:
	as = 156
	goto C
D:
	*(*int64)(unsafe.Add(a, uint32(c)+33)) = 0
	bQ = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+41)) = uint16(bQ)
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(bR)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(s)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+3)))
	if bS != 0 {
		goto N
	}
	if s != 0 {
		goto O
	}
	ax = c + 32
P:
	p = ax
Q:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+7)))
	if bV != 0 {
		goto R
	}
	aA = p
S:
	aB = c + 30
	b0 = aA - aB
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(b0)
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 2
	m.StepsLeft = b - 1
	b1 = Fn6464(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25837860
	e = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = base.B2i32(O != i)
	m.StepsLeft = b - 1
	t = Fn8485(m, c+44, aB, i, i, i)
	a = m.M
	b = m.StepsLeft
	aD = 80
	l = c + aD
	b3 = m.G0
	d = b3 - aD
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = i
	Q = d + 8
	b4 = m.G0
	u = b4 - 16
	m.G0 = u
	if Q != 0 {
		goto T
	}
U:
	m.G0 = u + 16
	df = *(*int64)(unsafe.Add(a, uint32(d)+16))
	dg = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aE
	bM = 1000
	dh = base.I64_div_s(df, bM)
	m.StepsLeft = b - 1
	v = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if v == aE {
		goto V
	}
	if O != i {
		goto W
	}
	aF = 2
X:
	m.StepsLeft = b - 1
	B = Fn10661(m, v, t, d+76)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if 0 < b7 {
		goto m
	}
	b8 = m.G0
	j = b8 - 80
	m.G0 = j
	m.StepsLeft = b - 1
	b9 = Fn899(m, e, 25906504, 25891924, 0)
	a = m.M
	b = m.StepsLeft
	if b9 != 0 {
		goto Y
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = R
	cb = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(cb)
	aG = 25837860
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aG
	aH = 4
	m.StepsLeft = b - 1
	C = Fn8750(m, j+12, e+aH, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	D = Fn10816(m, C, j+76)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C))) = aG
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if cc&aH == R {
		k = D
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aI = cd - 4
	ce = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = ce - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		k = D
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aK = cf - 4
	if aK == 25542640 {
		k = D
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
	k = D
b:
	m.G0 = j + 80
	cg = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(cg)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25837860
	if k == 0 {
		goto c
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if ch == 0 {
		goto c
	}
	S = k + 2
	aL = i
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = aL + 1
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if ci != 0 {
		S = S + 2
		aL = E
		goto Z
	}
	if E == 0 {
		goto c
	}
	if E < 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	ck = Fn8749(m, d+8, k, 0, E)
	a = m.M
	b = m.StepsLeft
c:
	cl = *(*int32)(unsafe.Add(a, uint32(B)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+48))
	m.StepsLeft = b - 1
	cn = m.T0[cm].(func(*base.Module, int32, int32, int32, float64, int32) int32)(m, B, d+8, aF, base.F64_convert_i64_s(dg*bM+dh), l)
	a = m.M
	b = m.StepsLeft
	co = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if uint32(co) <= 31 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25837860
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if cH&4 == 0 {
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aO = cI - 4
	cJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cJ - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = cK - 4
	if aQ == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
g:
	cN = *(*int32)(unsafe.Add(a, uint32(B)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	m.StepsLeft = b - 1
	m.T0[cO].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if cP <= 0 {
		goto h
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if aT&1 != 0 {
		goto ad
	}
	aU = aT & 30
ae:
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(aU)
h:
	m.G0 = d + 80
	*(*int32)(unsafe.Add(a, uint32(t))) = 25543456
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if cQ != 2 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if x == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aV = 0
	if base.B2i32(V == aV)|base.B2i32(V == 25542640) == aV {
		goto af
	}
ag:
	W = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aW = 0
	if base.B2i32(W == aW)|base.B2i32(W == 25542640) == aW {
		goto ah
	}
ai:
	if x == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
i:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+88))
	X = int32(*(*int16)(unsafe.Add(a, uint32(c)+84)))
	aY = X >> 5
	if X < 0 {
		goto aj
	}
	f = aY
ak:
	if f != 0 {
		goto al
	}
	I = X
	bd = aX
	n = aC
	be = aY
am:
	ae = 0
	if n != 0 {
		goto an
	}
	bf = f
ao:
	if I&1|base.B2i32(f < ae)|bf == 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	ag = ae
n:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25837860
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if cW&4 == 0 {
		goto j
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bh = cX - 4
	cY = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = cY - 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	if bi != 0 {
		goto j
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bj = cZ - 4
	if bj == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
j:
	if ag == 0 {
		goto M
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bk == c0 {
		goto ar
	}
	aj = bk
as:
	bq = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint16)(unsafe.Add(a, uint32(L+aj<<1))) = uint16(bq)
	if L != 2 {
		goto at
	}
	br = 0
	bs = aj + 1
	if bs < br {
		q = br
		goto d
	}
	bt = bs
au:
	ak = bt << 1
	m.StepsLeft = b - 1
	al = Fn1061(m, ak)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto av
	}
	if ak != 0 {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	q = al
d:
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if bu != 0 {
		goto ay
	}
	bv = q
az:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bw != 2 {
		goto aA
	}
aB:
	if bv == 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(r)))
	N = c4
	goto E
N:
	P = c + 30
	if s != 0 {
		goto aC
	}
	au = 2
aD:
	bT = 45
	*(*uint8)(unsafe.Add(a, uint32(P+au))) = uint8(bT)
	if s != 0 {
		goto aE
	}
	av = 3
aF:
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+3))
	*(*int32)(unsafe.Add(a, uint32(av+P))) = bU
	if s != 0 {
		goto aG
	}
	aw = 7
aH:
	p = aw + P
	goto Q
aC:
	au = 3
	goto aD
aE:
	av = 4
	goto aF
aG:
	aw = 8
	goto aH
O:
	ax = c + 33
	goto P
R:
	bW = 45
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bW)
	ay = l3 + 7
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	*(*uint16)(unsafe.Add(a, uint32(p)+1)) = uint16(bX)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+2)))
	*(*uint8)(unsafe.Add(a, uint32(p)+3)) = uint8(bY)
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if bZ != 0 {
		goto aI
	}
	az = 3
aJ:
	aA = p + az
	goto S
aI:
	az = 4
	goto aJ
T:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	m.StepsLeft = b - 1
	b5 = Fn918(m, 0, 1000, u+8)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int64)(unsafe.Add(a, uint32(u)+8))
	bK = 1000000000
	bL = base.I64_div_u_s(bJ, bK)
	*(*int64)(unsafe.Add(a, uint32(Q))) = bL
	b6 = base.I32_div_u_s(base.I32_wrap_i64(bJ-bL*bK), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = base.I64_extend_i32_u(b6)
	goto U
m:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if aR&1 != 0 {
		goto aK
	}
	aS = aR & 30
aL:
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(aS)
	if v == 0 {
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(v)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	m.StepsLeft = b - 1
	m.T0[cM].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	goto h
V:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 7
	goto m
W:
	aF = 4
	goto X
Y:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+116))
	k = ca
	goto b
aa:
	cj = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(cj)
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	goto c
ab:
	T = 0
	m.StepsLeft = b - 1
	aM = Fn1061(m, 840)
	a = m.M
	b = m.StepsLeft
	if aM == T {
		w = T
		goto o
	}
	m.StepsLeft = b - 1
	U = Fn10609(m, aM, t, d+76)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if cp <= 0 {
		goto aM
	}
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	m.StepsLeft = b - 1
	m.T0[cr].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	w = T
o:
	if b2 == 0 {
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+36))
	m.StepsLeft = b - 1
	cu = m.T0[ct].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+32))
	m.StepsLeft = b - 1
	cx = m.T0[cw].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+52))
	m.StepsLeft = b - 1
	cA = m.T0[cz].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aN = cx + cA
aN:
	m.StepsLeft = b - 1
	cE = Fn10622(m, w, aN, 0, l, d+76)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	m.StepsLeft = b - 1
	m.T0[cG].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	goto ac
aM:
	w = U
	goto o
p:
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+32))
	m.StepsLeft = b - 1
	cD = m.T0[cC].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aN = cD
	goto aN
aK:
	aS = 2
	goto aL
ad:
	aU = 2
	goto ae
af:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	f = aX
	goto ak
al:
	g = c + 16
	aZ = 0
	a0 = 1
	if f != a0 {
		goto aO
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if Z == 2 {
		ac = a0
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if F == 0 {
		goto aP
	}
	if 536870911 < uint32(F) {
		goto aQ
	}
	G = 1
	a8 = F << 2
	aa = Z
	H = F<<(uint(G)%32) | base.B2i32(uint32(G) < uint32(G<<(uint(0-base.I32_clz(a8-G))%32)-a8))
r:
	a9 = 1
	m.StepsLeft = b - 1
	ba = Fn1064(m, aa, H<<(uint(a9)%32))
	a = m.M
	b = m.StepsLeft
	if ba == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	ab = a9
s:
	y = ab
e:
	if y == 0 {
		goto aS
	}
	bc = int32(*(*int16)(unsafe.Add(a, uint32(c)+84)))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+88))
	I = bc
	bd = cT
	n = cS
	be = bc >> 5
	goto am
q:
	m.StepsLeft = b - 1
	ad = Fn1061(m, ac<<1)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto aT
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bb = cR << 1
	if bb != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	y = 1
	goto e
aO:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = a1 + f
	if base.B2i32(uint32(Y) < uint32(a1))|base.B2i32(536870911 < uint32(Y)) != 0 {
		ab = aZ
		goto s
	}
	a2 = 0
	a3 = 1
	a4 = (a2 - base.I32_clz(Y<<(uint(a3)%32)-a3)) & 31
	if a4 == a2 {
		ab = aZ
		goto s
	}
	a5 = 1
	a6 = int32(uint32(a5<<(uint(a4)%32)) >> (uint(a5) % 32))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a7 != 2 {
		aa = a7
		H = a6
		goto r
	}
	ac = a6
	goto q
aP:
	aa = Z
	H = 1
	goto r
aQ:
	y = 0
	goto e
aR:
	y = 0
	goto e
aT:
	y = 0
	goto e
aU:
	base.MemoryCopy(m, ad, int32(2), bb)
	goto aV
aS:
	ag = 0
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	ag = 1
	goto n
an:
	bf = ae
	goto ao
ap:
	if I < 0 {
		goto aW
	}
	h = be
aX:
	if base.B2i32(h <= 0)|base.B2i32(f < h) != 0 {
		goto t
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if I&2 != 0 {
		goto aY
	}
	af = cU
aZ:
	if af == n {
		goto t
	}
	bg = h << 1
	if bg == 0 {
		goto u
	}
	base.MemoryCopy(m, n, af, bg)
u:
	if uint32(h) < uint32(f) {
		goto a0
	}
	if h == f {
		goto k
	}
	goto aq
t:
	if h < 0 {
		goto k
	}
	goto u
aW:
	h = bd
	goto aX
aY:
	af = c + 86
	goto aZ
a0:
	cV = 0
	*(*uint16)(unsafe.Add(a, uint32(n+h<<1))) = uint16(cV)
	goto k
ar:
	o = c + 16
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if bl == 2 {
		goto a1
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if J == 0 {
		goto a2
	}
	if 536870911 < uint32(J) {
		goto a3
	}
	K = 1
	bm = J << 2
	ah = J<<(uint(K)%32) | base.B2i32(uint32(K) < uint32(K<<(uint(0-base.I32_clz(bm-K))%32)-bm))
a4:
	bn = 1
	m.StepsLeft = b - 1
	bo = Fn1064(m, bl, ah<<(uint(bn)%32))
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	z = bn
f:
	if z == 0 {
		goto a6
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aj = c2
	goto as
a1:
	m.StepsLeft = b - 1
	ai = Fn1061(m, 2)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		goto a7
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bp = c1 << 1
	if bp != 0 {
		goto a8
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	z = 1
	goto f
a2:
	ah = 1
	goto a4
a3:
	z = 0
	goto f
a5:
	z = 0
	goto f
a7:
	z = 0
	goto f
a8:
	base.MemoryCopy(m, ai, int32(2), bp)
	goto a9
a6:
	q = 0
	goto d
at:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	if L == 0 {
		bt = bq
		goto au
	}
	q = L
	goto d
av:
	q = 0
	goto d
aw:
	base.MemoryCopy(m, al, int32(2), ak)
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1062(m, bu)
	a = m.M
	b = m.StepsLeft
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	bv = c3
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
	goto aB
F:
	am = N + 2
	bx = ao
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = bx + 1
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if c6 != 0 {
		am = am + 2
		bx = by
		goto ba
	}
	A = by
	goto G
H:
	m.StepsLeft = b - 1
	c8 = Fn11068(m, l1, A, 128)
	a = m.M
	b = m.StepsLeft
	if c8 == 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = c9
	goto I
J:
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, da+bA<<1, N, bC)
	goto K
}
func Fn6688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cr, c, cs, ct, aA, cu, aB, l, cv, aC, cw, cx, aD, aE, aF int32
	var aG, cy, cz, cA, aH, Z, aI, cB, aJ, aK, aL, aM, aN, t, cC, aO int32
	var cD, aP, cE, aQ, cF, cG, cH, cI, cJ, cK, cL, F, aa, d, aR, ab int32
	var r, s, aS, cM, aT, G, aU, cN, ac, aV, cO, aW, aX, aY, cP, ad int32
	var aZ, cQ, a0, a1, cR, cS, cT, cU, cV, cW, cX, a2, H, cY, a3, a4 int32
	var cZ, c0, a5, c1, a6, a7, a8, i, c2, c3, c4, c5, a9, ba, c6, bb int32
	var bc, ae, j, c7, c8, af, c9, da, db, bd, be, dc, ag, dd, de, df int32
	var bf, I, dg, bg, ah, bh, ai, bi, aj, bj, dh, bk, bl, bm, bn, g int32
	var di, n, dj, dk, dl, dm, dn, do, dp, bo, dq, dr, ds, dt, du, ak int32
	var dv, dw, dx, bp, bq, dy, br, bs, bt, bu, bv, bw, dz, bx, by, dA int32
	var bz, bA, dB, bB, bC, bD, bE, dC, bF, bG, bH, p, bI, dD, dE, dF int32
	var bJ, dG, bK, dH, al, bL, bM, dI, dJ, am, dK, bN, J, an, bO, dL int32
	var u, bP, dM, dN, dO, bQ, dP, e, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var bR, dY, bS, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, f int32
	var eb, ec, ao, ed, ee, v, ef, eg, eh, bT, w, ei, x, y, ej, K int32
	var bU, ek, z, el, L, em, en, N, ap, aq, ar, eo, ep, as, A, O int32
	var P, at, eq, er, es, Q, bV, R, bW, et, bX, bY, bZ, eu, ev, b0 int32
	var ew, ex, k, b1, ey, ez, eA, eB, eC, au, b2, eD, eE, eF, av, eG int32
	var eH, aw, b3, b4, eI, B, b5, eJ, b6, S, T, b7, eK, eL, b8, eM int32
	var eN, U, eO, eP, V, eQ, eR, b9, ca, eS, cb, cc, C, ax, cd, ce int32
	var cf, D, eT, eU, cg, W, ch, ci, eV, cj, ay, ck, cl, eW, cm, X int32
	var eX, eY, E, cn, eZ, Y, e0 int32
	var e1, co, cp, az, e2, o, q, cq, e3 int64
	_, _, _, _, _, _, _, _ = c2, c3, c4, dg, dq, dv, ex, eG
	h = 0
	cr = m.G0
	c = cr - 48
	m.G0 = c
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 1073741824 <= uint32(cs) {
		goto u
	}
	if l5 != 0 {
		goto v
	}
	aB = 1
w:
	if l4 != 0 {
		goto x
	}
	l = l5
y:
	if 65537 <= uint32(l) {
		goto z
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aD = 0
	m.StepsLeft = b - 1
	aE = Fn5881(m, l0, 25515544, cx, aD, 2, aD)
	a = m.M
	b = m.StepsLeft
	aF = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aE
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aG
	if aE != 0 {
		goto A
	}
	aH = aG
	Z = h
	aI = aF
B:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 12
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cB
	if Z == 0 {
		X = h
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aK = 0
	aL = l - base.B2i32(l != aK)
	if l4 != 0 {
		goto C
	}
	aM = aK
D:
	aN = (aJ + aL + aM) << 2
	t = aN + 40
	if uint32(t) < uint32(aN) {
		goto E
	}
	m.StepsLeft = b - 1
	aP = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto F
	}
	d = aP
G:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	if ab == aR {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(ab&-1048576)))
	if r == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d + 12
	s = r + 128
	aS = c + 32
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if cM != 1 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	G = *(*int32)(unsafe.Add(a, uint32(r)+256))
	aU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if aU != 0 {
		goto H
	}
I:
	aY = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if aY != 0 {
		goto J
	}
K:
	cR = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if cR != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if uint32(cU) < uint32(cV) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, r, 20)
	a = m.M
	b = m.StepsLeft
c:
	if l != 0 {
		goto N
	}
	a2 = h
O:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a2
	cY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*uint16)(unsafe.Add(a, uint32(d)+36)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l6
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cY
	if l3 != 0 {
		goto P
	}
	a3 = H
Q:
	if l4 != 0 {
		goto R
	}
	a4 = a3
S:
	*(*uint8)(unsafe.Add(a, uint32(d)+38)) = uint8(a4)
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(cZ+16))) = base.I64_extend_i32_u(d)
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = c0 & -1048576
	c1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if c1 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l4 != 0 {
		goto T
	}
	a7 = 0
U:
	a8 = (a6+aL+a7)<<2 + 40
	if a8 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(a5)+32))
	c2 = 48
	c3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	c4 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(a8)))
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(c5) < uint32(a9) {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ba)+968))
	if c6 != 0 {
		goto a
	}
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if bc == -1 {
		goto V
	}
	ae = bc
W:
	if uint32(bb) < uint32(ae) {
		goto a
	}
	j = ba + 832
	c7 = 5
	c8 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(c8+172)))
	c9 = *(*int32)(unsafe.Add(a, uint32(af)+112))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+968))
	if da != 0 {
		goto a
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	bd = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+2349)) = uint16(bd)
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2348)) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(j)+2351)) = uint8(bd)
	*(*int64)(unsafe.Add(a, uint32(j)+2340)) = base.I64_extend_i32_u(bb) | base.I64_extend_i32_u(ae)<<32
	if db == be {
		goto X
	}
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2316)) = uint8(ds)
	dt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if dt != 99 {
		goto a
	}
Y:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+3196)), uint32(c7))
	du = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(du)+68))
	dv = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ak)+1260)), base.Ui32(int32(2))))
	dw = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ak)+1276)), uint32(dw))
	m.StepsLeft = b - 1
	Fn7353(m, ak)
	a = m.M
	b = m.StepsLeft
a:
	if l != 0 {
		goto Z
	}
aa:
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[76])))
	dD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	if bI == dD {
		goto ab
	}
	bJ = bI
ac:
	dG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[78])))
	bK = dG + bJ<<3
	*(*int32)(unsafe.Add(a, uint32(bK))) = 669
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = c + 20
	dH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[76]))) = dH + 1
ad:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al != 0 {
		goto ae
	}
	if l4 != 0 {
		goto k
	}
af:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+38)))
	b9 = eM
ag:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ca
	eS = b9 | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+38)) = uint8(eS)
	cb = ca
ah:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cc == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(cc)+112))
	ax = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[76])))
	if ax == 0 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[78])))
	ce = ax << 3
	cf = ce
	D = cd
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = *(*int32)(unsafe.Add(a, uint32(D)))
	if eT != 669 {
		goto l
	}
	eU = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if eU != c+20 {
		goto l
	}
	cg = D + 8
	if uint32(cg) < uint32(cd+ce) {
		goto aj
	}
	ay = ax
ak:
	if ay == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[76]))) = ay - 1
h:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cb != 0 {
		goto am
	}
	cm = eW
an:
	X = cm
g:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eY
	E = X
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return E
al:
	cn = 0
	eZ = m.G0
	Y = eZ - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	m.StepsLeft = b - 1
	e0 = Fn10873(m, 8584077, Y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = e0
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if l0 == 0 {
		E = h
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ct + aA
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, 0, aA)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cu - 1
	E = h
	goto d
v:
	aB = l5
	goto w
x:
	l = aB
	goto y
z:
	if l0 == 0 {
		E = h
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cv + aC
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, 0, aC)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cw - 1
	E = h
	goto d
A:
	m.StepsLeft = b - 1
	cy = Fn1633(m, l0, 7, 1, c+40, 0)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aH = cA
	Z = cy
	aI = cz
	goto B
C:
	aM = aJ
	goto D
E:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cC + aO
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cD - aO
	X = h
	goto g
F:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aQ = 0
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF+172)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+112))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+968))
	if cI != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3511(m, cE+832)
	a = m.M
	b = m.StepsLeft
	switch aQ {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if aa == 0 {
		X = h
		goto g
	}
	d = aa
	goto G
m:
	goto ar
i:
	aa = 0
	goto m
j:
	if F != 0 {
		aa = F
		goto m
	}
	if l0 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto i
ao:
	m.StepsLeft = b - 1
	cL = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	F = cL
	goto j
aq:
	m.StepsLeft = b - 1
	cK = Fn1064(m, aQ, t)
	a = m.M
	b = m.StepsLeft
	F = cK
	goto j
ap:
	m.StepsLeft = b - 1
	cJ = Fn1063(m, t, 1)
	a = m.M
	b = m.StepsLeft
	F = cJ
	goto j
as:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cN = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ac = cN
	aV = aU << 2
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(aT-cO) <= 1048575 {
		goto c
	}
	aW = 4
	aX = aV - aW
	if aX != 0 {
		ac = ac + aW
		aV = aX
		goto at
	}
	goto I
J:
	cP = *(*int32)(unsafe.Add(a, uint32(G)+80))
	ad = cP
	aZ = aY << 2
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(aT-cQ) <= 1048575 {
		goto c
	}
	a0 = 4
	a1 = aZ - a0
	if a1 != 0 {
		ad = ad + a0
		aZ = a1
		goto au
	}
	goto K
L:
	m.StepsLeft = b - 1
	cS = Fn1535(m, s, r+156)
	a = m.M
	b = m.StepsLeft
	if cS == 0 {
		goto as
	}
	goto M
N:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	a2 = cX
	goto O
P:
	a3 = 16
	goto Q
R:
	a4 = 32
	goto S
T:
	a7 = a6
	goto U
V:
	ae = a9
	goto W
X:
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(dc)+68))
	if ag != af {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(af)+112))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+968))
	if de&-2 == 2 {
		goto n
	}
	df = *(*int32)(unsafe.Add(a, uint32(ag)+112))
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(df)+3668)) = uint8(bf)
	I = *(*int32)(unsafe.Add(a, uint32(ag)+112))
	dg = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(I)+4020)), base.Ui32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(I)+944))
	if bg == 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(I)+940))
	bh = bg << 2
	ai = bh - 4
	bi = 28
	if ai&bi != bi {
		goto av
	}
	bn = ah
aw:
	if uint32(ai) < 28 {
		goto o
	}
	g = bn
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(di)+2316)) = uint8(n)
	dj = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*uint8)(unsafe.Add(a, uint32(dj)+2316)) = uint8(n)
	dk = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*uint8)(unsafe.Add(a, uint32(dk)+2316)) = uint8(n)
	dl = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*uint8)(unsafe.Add(a, uint32(dl)+2316)) = uint8(n)
	dm = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*uint8)(unsafe.Add(a, uint32(dm)+2316)) = uint8(n)
	dn = *(*int32)(unsafe.Add(a, uint32(g+20)))
	*(*uint8)(unsafe.Add(a, uint32(dn)+2316)) = uint8(n)
	do = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*uint8)(unsafe.Add(a, uint32(do)+2316)) = uint8(n)
	dp = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*uint8)(unsafe.Add(a, uint32(dp)+2316)) = uint8(n)
	bo = g + 32
	if bo != ah+bh {
		g = bo
		goto ax
	}
o:
	dq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(I)+4020)), base.Ui32(int32(1))))
	dr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if dr == 99 {
		goto Y
	}
	goto a
n:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
av:
	aj = ah
	bj = 0 - (int32(uint32(ai)>>2)+1)&7
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aj)))
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(dh)+2316)) = uint8(bk)
	bl = aj + 4
	bm = bj + bk
	if bm != 0 {
		aj = bl
		bj = bm
		goto ay
	}
	bn = bl
	goto aw
Z:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(dx)))
	bq = bp * -480352335
	if l != 1 {
		goto az
	}
	bG = bq
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bG
	goto aa
az:
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(d)+36)))
	br = dy
	bs = bp
	bt = l - 1
	bu = bq
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+38)))
	if bv&1 != 0 {
		goto aC
	}
	bw = 24
aD:
	dz = *(*int32)(unsafe.Add(a, uint32(d+bw)))
	bx = 2
	by = dz << (uint(bx) % 32)
	dA = *(*int32)(unsafe.Add(a, uint32(bs)))
	bz = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(d+40+by+bv<<26>>31&by+br&65535<<(uint(bx)%32)))) = bA
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+36)))
	bB = 1
	bC = dB + bB
	*(*uint16)(unsafe.Add(a, uint32(d)+36)) = uint16(bC)
	bD = -1640531527
	bE = (bA*bD ^ base.I32_rotl(bu, int32(5))) * bD
	dC = *(*int32)(unsafe.Add(a, uint32(bz)))
	bF = bt - bB
	if bF != 0 {
		br = bC
		bs = dC
		bt = bF
		bu = bE
		goto aB
	}
	bG = bE
	goto aA
aC:
	bw = 20
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto ad
ab:
	m.StepsLeft = b - 1
	dE = Fn11146(m, p+5184, 8)
	a = m.M
	b = m.StepsLeft
	if dE == 0 {
		goto aE
	}
	dF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[76])))
	bJ = dF
	goto ac
k:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+38)))
	b9 = eR | 64
	goto ag
aF:
	eP = m.G0
	V = eP - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(V))) = T
	m.StepsLeft = b - 1
	eQ = Fn10873(m, 8584077, V)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = eQ
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	eN = m.G0
	U = eN - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(U))) = J
	m.StepsLeft = b - 1
	eO = Fn10873(m, 8584077, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = eO
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bL = 40
	bM = d + bL
	dI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI&-1048576)))
	am = 0
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e1 = *(*int64)(unsafe.Add(a, uint32(dK)+4048))
	bN = base.B2i32(dJ == am)
	J = am
	an = am
	co = e1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(bO) <= uint32(J) {
		goto aG
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(dL+an)))
	bP = u & 7
	if bP == 0 {
		v = u
		goto p
	}
	if u&1 != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dO
	bQ = 4
	if bP != bQ {
		goto aJ
	}
	cp = base.I64_extend_i32_u(u^bQ) | -485331304448
aK:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cp
	dP = m.G0
	e = dP - 16
	m.G0 = e
	az = *(*int64)(unsafe.Add(a, uint32(c+bL)))
	if az&-4294967296 == -498216206336 {
		goto aL
	}
	o = az
aM:
	q = o & -4294967296
	if q != -541165879296 {
		goto aN
	}
	m.StepsLeft = b - 1
	dU = Fn1778(m, l0, base.I32_wrap_i64(o), 0)
	a = m.M
	b = m.StepsLeft
	f = dU
b:
	m.G0 = e + 16
	if f == 0 {
		goto aO
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eb&16 != 0 {
		ao = f
		goto q
	}
	m.StepsLeft = b - 1
	ec = Fn5955(m, f, l0)
	a = m.M
	b = m.StepsLeft
	ao = ec
q:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	v = ao
p:
	if v == 0 {
		cb = 1
		goto ah
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cq = *(*int64)(unsafe.Add(a, uint32(ef)+4048))
	eg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(bM+eg<<2))) = v
	eh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eh + bT
	w = 0
	if (base.B2i32(cq != co)|bN)&bT == w {
		B = w
		goto e
	}
	ei = *(*int32)(unsafe.Add(a, uint32(v&-1048576)))
	if ei == 0 {
		goto aP
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ej = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[79])))
	if x == ej {
		B = w
		goto e
	}
	K = x & -4096
	bU = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if bU == 25952916 {
		goto aQ
	}
	b3 = bU
aR:
	b4 = b3 + int32(uint32(x)>>6)&60
	eI = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = int32(int64(eI) | int64(int32(1)<<(uint(int32(uint32(x)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[79]))) = x
	B = w
e:
	b5 = J + 1
	if al != b5 {
		bN = B
		J = b5
		an = an + 4
		co = cq
		goto aH
	}
	if l4 == 0 {
		goto af
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b6 = 0
	S = b6
	T = b6
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if uint32(b7) <= uint32(T) {
		goto aF
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(eK+S)))
	*(*int32)(unsafe.Add(a, uint32(S+(bM+eJ<<2)))) = eL
	b8 = T + 1
	if al != b8 {
		S = S + 4
		T = b8
		goto aS
	}
	goto k
aI:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	m.StepsLeft = b - 1
	dN = Fn1778(m, l0, int32(uint32(u)>>1), dM)
	a = m.M
	b = m.StepsLeft
	v = dN
	goto p
aJ:
	cp = -523986010112
	goto aK
aT:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[10])))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+1300))
	f = ea
	goto b
aU:
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d7
	f = 0
	goto b
aL:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dQ
	m.StepsLeft = b - 1
	dR = Fn6869(m, l0, 3, e+8)
	a = m.M
	b = m.StepsLeft
	if dR == 0 {
		goto aU
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	dT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dT
	o = e2
	goto aM
aV:
	if uint64(o) <= 18446743528248705023 {
		goto aW
	}
	if q <= -493921239041 {
		goto aX
	}
	if q != -493921239040 {
		goto aY
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(o)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dZ
	m.StepsLeft = b - 1
	d0 = Fn5390(m, l0, e+8, 10)
	a = m.M
	b = m.StepsLeft
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	f = d0
	goto b
aN:
	if q != -489626271744 {
		goto aV
	}
	f = base.I32_wrap_i64(o)
	goto b
aW:
	m.StepsLeft = b - 1
	dV = Fn1790(m, l0, base.F64_reinterpret_i64(o), 10)
	a = m.M
	b = m.StepsLeft
	f = dV
	goto b
r:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[10])))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+2112))
	f = d5
	goto b
aX:
	if q == -532575944704 {
		goto aT
	}
	if q != -515396075520 {
		goto r
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[10])))
	if base.I32_wrap_i64(o) != 0 {
		goto aZ
	}
	bR = 544
a0:
	dY = *(*int32)(unsafe.Add(a, uint32(dX+bR)))
	f = dY
	goto b
aZ:
	bR = 1876
	goto a0
aY:
	if q != -485331304448 {
		goto r
	}
	bS = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, bS)
	a = m.M
	b = m.StepsLeft
	f = bS
	goto b
aO:
	ao = 0
	goto q
aP:
	B = 1
	goto e
aQ:
	ek = *(*int32)(unsafe.Add(a, uint32(K&-1048576)+32))
	z = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[80])))
	if el == 0 {
		goto a1
	}
	L = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[81])))
	em = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if uint32(em) <= 71 {
		goto a2
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if N == 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aq = (0-ap)&7 + ap
	ar = aq + 72
	eo = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if base.B2i32(uint32(eo) < uint32(ar))|base.B2i32(uint32(ar) < uint32(ap)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ar
	if aq != 0 {
		A = aq
		goto a3
	}
s:
	m.StepsLeft = b - 1
	ep = Fn2611(m, L, 72)
	a = m.M
	b = m.StepsLeft
	as = ep
a4:
	if as == 0 {
		goto a5
	}
	A = as
a3:
	*(*int32)(unsafe.Add(a, uint32(A))) = K
	base.MemoryFill(m, A+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = A
	O = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[81])))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P != 0 {
		goto a6
	}
a7:
	er = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if er == 0 {
		goto f
	}
	es = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = es
t:
	bV = 0
	if Q != 0 {
		goto a8
	}
	bZ = bV
a9:
	eu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[82])))
	if uint32(bZ) < uint32(eu) {
		goto f
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[83]))))
	if ev == 0 {
		goto ba
	}
bb:
	k = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+144))
	ey = *(*int32)(unsafe.Add(a, uint32(b1)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+968))
	if ez == 3 {
		goto f
	}
	eA = *(*int32)(unsafe.Add(a, uint32(k)+204))
	if eA != 99 {
		goto f
	}
	eB = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k)+208)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(k)+20))
	au = eC - 1
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(b2) <= uint32(au) {
		goto bc
	}
	eD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(eD+au<<2)))
	*(*int32)(unsafe.Add(a, uint32(k)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(k))) = eE - -1048576
	eF = *(*int32)(unsafe.Add(a, uint32(b1)))
	av = *(*int32)(unsafe.Add(a, uint32(eF)+68))
	eG = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(av)+1260)), base.Ui32(int32(1))))
	eH = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(av)+1276)), uint32(eH))
	m.StepsLeft = b - 1
	Fn7353(m, av)
	a = m.M
	b = m.StepsLeft
f:
	aw = A
bd:
	if aw == 0 {
		B = w
		goto e
	}
	b3 = aw
	goto aR
a1:
	aw = 0
	goto bd
bc:
	m.StepsLeft = b - 1
	Fn10874(m, au, b2)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.StepsLeft = b - 1
	en = Fn2612(m, L, 72)
	a = m.M
	b = m.StepsLeft
	as = en
	goto a4
a6:
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if at != P {
		Q = at
		goto t
	}
	eq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if eq != P+16 {
		Q = at
		goto t
	}
	goto a7
a8:
	R = Q
	bW = bV
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bX = et + (bW - R) - 16
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	if bY != 0 {
		R = bY
		bW = bX
		goto be
	}
	bZ = bX
	goto a9
ba:
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[83]))) = uint8(b0)
	ew = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	ex = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ew)+2284)), base.Ui32(b0)))
	goto bb
l:
	ck = 8
	cl = cf - ck
	if cl != 0 {
		cf = cl
		D = D + ck
		goto ai
	}
	goto h
aj:
	W = cg
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = 8
	e3 = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W-ch))) = e3
	ci = W + ch
	eV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[78])))
	cj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[76])))
	if uint32(ci) < uint32(eV+cj<<3) {
		W = ci
		goto bf
	}
	ay = cj
	goto ak
am:
	cm = 0
	goto an
}
func Fn6857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var du, k, dv, dw, dx, dy, dz, J, bo, bp, dA, bq, dB, l, dC, c int32
	var dD, d, f, dE, br, dF, bs, dG, dH, dI, dJ, dK, dL, dM, C, dN int32
	var g, dO, dP, dQ, n, dR, bt, dS, aj, bu, bv, bw, dT, bx, K, ak int32
	var L, N, by, al, dU, dV, am, dW, bz, bA, bB, bC, bD, an, bE, ao int32
	var bF, bG, ap, bH, O, aq, ar, dX, dY, as, dZ, bI, bJ, at, bK, au int32
	var bL, r, s, d0, bM, D, E, z, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, av, aw, bN, ea, eb, ec, bO, ed, bP, ax, ay, bQ, ee, az, bR int32
	var P, F, bS, bT, bU, ef, eg, bV, bW, eh, aA, ei, ej, bX, ek, Q int32
	var bY, bZ, el, b0, b1, b2, em, en, eo, ep, eq, er, b3, es, et, eu int32
	var R, ev, h, ew, ex, ey, o, ez, b4, eA, aB, b5, b6, b7, eB, b8 int32
	var S, aC, T, U, b9, aD, eC, eD, aE, eE, ca, cb, cc, cd, ce, aF int32
	var cf, aG, cg, ch, aH, ci, V, aI, aJ, eF, eG, aK, eH, cj, ck, aL int32
	var cl, aM, cm, t, u, eI, cn, G, co, aN, eJ, aO, eK, aP, cp, eL int32
	var eM, W, aQ, eN, eO, cq, eP, eQ, eR, eS, A, eT, X, eU, i, eV int32
	var eW, eX, p, eY, cr, eZ, aR, cs, ct, cu, e0, cv, Y, aS, Z, aa int32
	var cw, aT, e1, e2, aU, e3, cx, cy, cz, cA, cB, aV, cC, aW, cD, cE int32
	var aX, cF, ab, aY, aZ, e4, e5, a0, e6, cG, cH, a1, cI, a2, cJ, v int32
	var w, e7, cK, H, cL, a3, e8, a4, e9, a5, cM, fa, fb, ac, fc, cN int32
	var cO, fd, fe, ff, cP, cQ, fg, fh, fi, fj, fk, fl, cR, fm, fn, fo int32
	var fp, B, fq, ad, fr, j, fs, ft, fu, q, fv, cS, fw, a6, cT, cU int32
	var cV, fx, cW, ae, a7, af, ag, cX, a8, fy, fz, a9, fA, cY, cZ, c0 int32
	var c1, c2, ba, c3, bb, c4, c5, bc, c6, ah, bd, be, fB, fC, bf, fD int32
	var c7, c8, bg, c9, bh, da, x, y, fE, db, I, dc, bi, fF, bj, fG int32
	var bk, dd, fH, fI, e, fJ, fK, fL, fM, bl, fN, fO, fP, de, bm, df int32
	var fQ, dg, ai, dh int32
	var fR, fS, fT, fU, fV, di, dj, dk, dl, dm, dn, fW, bn, fX, fY, fZ int64
	var f0, f1, do, dp, f2, f3, f4, f5, f6, dq, dr, f7, f8, f9, ga, gb int64
	var ds, dt, gc, gd int64
	du = m.G0
	k = du - 16
	m.G0 = k
	dv = *(*int32)(unsafe.Add(a, uint32(l2)))
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[10])))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+436))
	if dv == dy {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if bp&48 != 0 {
		goto v
	}
	dA = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if dA != 25500332 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = -523986010112
	bq = 52
	*(*int32)(unsafe.Add(a, uint32(k))) = l0 + bq
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = dB
	l = k + 8
	dC = m.G0
	c = dC - 48
	m.G0 = c
	dD = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(dD+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	f = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dE
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	dF = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	bs = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[10])))
	dG = *(*int32)(unsafe.Add(a, uint32(bs+bq)))
	if br != dG {
		goto g
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if dJ != 25511584 {
		goto g
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d+24)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+32)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+43)))
	if dM&4 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = c + 12
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	dN = m.G0
	g = dN - 16
	m.G0 = g
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	n = *(*int32)(unsafe.Add(a, uint32(dQ)+656))
	if n == C {
		D = C
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(n)+140))
	if dR == 0 {
		D = C
		goto h
	}
	bt = g + 8
	m.StepsLeft = b - 1
	dS = Fn1424(m, d, bt)
	a = m.M
	b = m.StepsLeft
	if dS == 0 {
		D = C
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+136))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(n)+128)))
	if aj != 0 {
		goto G
	}
	bv = 0
H:
	bw = -2
	dT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bx = dT * -1640531527
	if uint32(bx) <= 1 {
		goto I
	}
	K = bx & bw
J:
	ak = int32(uint32(K) >> (uint(bu) % 32))
	L = aj + bv<<2 + ak*24
	N = aj + ak<<2
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if by == 0 {
		r = N
		s = L
		goto b
	}
	if by&-2 != K {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if al == d {
		r = N
		s = L
		goto b
	}
	if al == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	dU = Fn1424(m, al, g)
	a = m.M
	b = m.StepsLeft
	if dU == 0 {
		goto i
	}
	fR = *(*int64)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	dV = Fn1423(m, d, bt)
	a = m.M
	b = m.StepsLeft
	if dV == 0 {
		goto K
	}
	fS = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if fR == fS {
		r = N
		s = L
		goto b
	}
i:
	am = *(*int32)(unsafe.Add(a, uint32(n)+136))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+128)))
	bz = 32 - dW
	if am != 0 {
		goto L
	}
	bA = 0
M:
	bB = 2
	bC = -1
	bD = int32(int64(bC<<(uint(bz)%32)) ^ int64(bC))
	an = bD & (ak + 1)
	bE = am + bA<<(uint(bB)%32) + an*24
	ao = am + an<<(uint(bB)%32)
	bF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bF == 0 {
		r = ao
		s = bE
		goto b
	}
	bG = an
	ap = ao
	bH = bF
	O = bE
	aq = 2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bH&-2 != K {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if ar == d {
		r = ap
		s = O
		goto b
	}
	if ar == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	dX = Fn1424(m, ar, g)
	a = m.M
	b = m.StepsLeft
	if dX == 0 {
		goto j
	}
	fT = *(*int64)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	dY = Fn1423(m, d, g+8)
	a = m.M
	b = m.StepsLeft
	if dY == 0 {
		goto O
	}
	fU = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if fT == fU {
		r = ap
		s = O
		goto b
	}
j:
	as = *(*int32)(unsafe.Add(a, uint32(n)+136))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+128)))
	if as != 0 {
		goto P
	}
	bI = 0
Q:
	bJ = 2
	at = (bG + aq) & bD
	bK = as + bI<<(uint(bJ)%32) + at*24
	au = as + at<<(uint(bJ)%32)
	bL = *(*int32)(unsafe.Add(a, uint32(au)))
	if bL != 0 {
		bG = at
		ap = au
		bH = bL
		O = bK
		aq = aq + 1
		goto N
	}
	r = au
	s = bK
b:
	d0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1 < uint32(d0) {
		goto R
	}
	bM = 0
S:
	D = bM
h:
	m.G0 = g + 16
	if D != 0 {
		goto T
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ec != 0 {
		goto w
	}
	bn = -506806140918
x:
	*(*int64)(unsafe.Add(a, uint32(l))) = bn
	b2 = 1
U:
	em = *(*int32)(unsafe.Add(a, uint32(c)+12))
	en = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(em))) = en
	e = b2
a:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fK
	m.G0 = c + 48
	if e != 0 {
		goto V
	}
W:
	fL = *(*int32)(unsafe.Add(a, uint32(k)))
	fM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fM
	dh = e
X:
	m.G0 = k + 16
	m.StepsLeft = b
	return dh
y:
	dh = 1
	goto X
F:
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(dz)
	goto y
v:
	bl = 0
	fN = *(*int32)(unsafe.Add(a, uint32(bo)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	if fO == 25511648 {
		ai = bl
		goto k
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if fP == 2 {
		ai = bl
		goto k
	}
	de = *(*int32)(unsafe.Add(a, uint32(l3)))
	if de&24 != 0 {
		ai = bl
		goto k
	}
	bm = int32(uint32(de) >> 8)
	df = int32(uint32(bp)>>6) & 31
	if uint32(bm) < uint32(df) {
		goto Y
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dg = fQ + (bm-df)<<3
Z:
	gd = *(*int64)(unsafe.Add(a, uint32(dg)))
	ai = base.B2i32(gd == -506806140928)
k:
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(ai)
	goto y
g:
	eo = *(*int32)(unsafe.Add(a, uint32(bs+436)))
	if br != eo {
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(d)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	if er != 25511584 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	fX = *(*int64)(unsafe.Add(a, uint32(b3+16)))
	if fX&7 == 1 {
		goto f
	}
	es = *(*int32)(unsafe.Add(a, uint32(b3+32)))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es)+42)))
	if et&2 != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 52
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eu
	R = 0
	ev = m.G0
	h = ev - 16
	m.G0 = h
	ew = *(*int32)(unsafe.Add(a, uint32(d)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	o = *(*int32)(unsafe.Add(a, uint32(ey)+656))
	if o == R {
		G = R
		goto l
	}
	ez = *(*int32)(unsafe.Add(a, uint32(o)+140))
	if ez == 0 {
		G = R
		goto l
	}
	b4 = h + 8
	m.StepsLeft = b - 1
	eA = Fn1424(m, d, b4)
	a = m.M
	b = m.StepsLeft
	if eA == 0 {
		G = R
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)+136))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+128)))
	if aB != 0 {
		goto aa
	}
	b6 = 0
ab:
	b7 = -2
	eB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b8 = eB * -1640531527
	if uint32(b8) <= 1 {
		goto ac
	}
	S = b8 & b7
ad:
	aC = int32(uint32(S) >> (uint(b5) % 32))
	T = aB + b6<<2 + aC*24
	U = aB + aC<<2
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if b9 == 0 {
		t = U
		u = T
		goto c
	}
	if b9&-2 != S {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	if aD == d {
		t = U
		u = T
		goto c
	}
	if aD == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	eC = Fn1424(m, aD, h)
	a = m.M
	b = m.StepsLeft
	if eC == 0 {
		goto m
	}
	fY = *(*int64)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	eD = Fn1423(m, d, b4)
	a = m.M
	b = m.StepsLeft
	if eD == 0 {
		goto ae
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if fY == fZ {
		t = U
		u = T
		goto c
	}
m:
	aE = *(*int32)(unsafe.Add(a, uint32(o)+136))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+128)))
	ca = 32 - eE
	if aE != 0 {
		goto af
	}
	cb = 0
ag:
	cc = 2
	cd = -1
	ce = int32(int64(cd<<(uint(ca)%32)) ^ int64(cd))
	aF = ce & (aC + 1)
	cf = aE + cb<<(uint(cc)%32) + aF*24
	aG = aE + aF<<(uint(cc)%32)
	cg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cg == 0 {
		t = aG
		u = cf
		goto c
	}
	ch = aF
	aH = aG
	ci = cg
	V = cf
	aI = 2
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ci&-2 != S {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if aJ == d {
		t = aH
		u = V
		goto c
	}
	if aJ == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	eF = Fn1424(m, aJ, h)
	a = m.M
	b = m.StepsLeft
	if eF == 0 {
		goto n
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	eG = Fn1423(m, d, h+8)
	a = m.M
	b = m.StepsLeft
	if eG == 0 {
		goto ai
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if f0 == f1 {
		t = aH
		u = V
		goto c
	}
n:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+136))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+128)))
	if aK != 0 {
		goto aj
	}
	cj = 0
ak:
	ck = 2
	aL = (ch + aI) & ce
	cl = aK + cj<<(uint(ck)%32) + aL*24
	aM = aK + aL<<(uint(ck)%32)
	cm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if cm != 0 {
		ch = aL
		aH = aM
		ci = cm
		V = cl
		aI = aI + 1
		goto ah
	}
	t = aM
	u = cl
c:
	eI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1 < uint32(eI) {
		goto al
	}
	cn = 0
am:
	G = cn
l:
	m.G0 = h + 16
	if G == 0 {
		goto an
	}
	co = 0
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	eJ = Fn5150(m, l0, aN, c+32)
	a = m.M
	b = m.StepsLeft
	if eJ == co {
		cp = co
		goto ao
	}
	aO = aN & -4
	switch aN & 3 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	}
	aP = aO + 48
z:
	do = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(aP))) = do
	dp = do
ar:
	*(*int64)(unsafe.Add(a, uint32(l))) = dp
	cp = 1
ao:
	eL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM
	e = cp
	goto a
w:
	bO = c + 20
	ed = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = ed + 16
	di = *(*int64)(unsafe.Add(a, uint32(bP)))
	if di&4294967264 == 0 {
		goto as
	}
	ax = bP
	ay = 16
	bQ = 0
	dj = di
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	az = ee + ay
	dk = *(*int64)(unsafe.Add(a, uint32(az)))
	if dk&-4294967296 != -506806140928 {
		Q = az
		goto o
	}
	bR = base.I32_wrap_i64(dk)
	if uint32(bR) < 15 {
		Q = az
		goto o
	}
	if dj&16 == 0 {
		goto au
	}
	P = bR - 14
	F = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bU = 48
	if bT&bU == bU {
		goto av
	}
	bV = 1023
	bW = int32(uint32(bT)>>11) & bV
	if bW != bV {
		aA = bW
		goto A
	}
	m.StepsLeft = b - 1
	eh = Fn1125(m, bS)
	a = m.M
	b = m.StepsLeft
	aA = eh
A:
	if uint32(aA) <= uint32(P) {
		goto aw
	}
	ei = *(*int32)(unsafe.Add(a, uint32(F)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	bX = int32(uint32(ej)>>6) & 31
	if uint32(P) < uint32(bX) {
		goto ax
	}
	ek = *(*int32)(unsafe.Add(a, uint32(F)+8))
	Q = ek + (P-bX)<<3
o:
	dl = *(*int64)(unsafe.Add(a, uint32(Q)))
	dm = dl & -4294967296
	bY = base.B2i32(dm == -506806140928)
	if bY&base.B2i32(base.I32_wrap_i64(dl) != 9) != 0 {
		goto ay
	}
	if dm != -506806140928 {
		goto az
	}
aA:
	b1 = bY
aB:
	if b1 != 0 {
		bn = -506806140918
		goto x
	}
	fW = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	bn = fW | -498216206336
	goto x
O:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bv = int32(1) << (uint(32-bu) % 32)
	goto H
I:
	K = bw
	goto J
L:
	bA = int32(1) << (uint(bz) % 32)
	goto M
P:
	bI = int32(1) << (uint(32-dZ) % 32)
	goto Q
R:
	bM = s + 8
	goto S
T:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	z = E & -4
	switch E & 3 {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	d7 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d8
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = E
	d9 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	av = c + 32
	aw = d9
B:
	m.StepsLeft = b - 1
	bN = Fn5256(m, l0, av, aw, c+44)
	a = m.M
	b = m.StepsLeft
	ea = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(ea))) = eb
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bN
	if bN != 0 {
		goto w
	}
	b2 = 0
	goto U
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+60))
	d5 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d4 & -4
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = E
	d6 = *(*int32)(unsafe.Add(a, uint32(z)+56))
	av = c + 32
	aw = int32(uint32(d6) >> 7)
	goto B
aC:
	d1 = *(*int32)(unsafe.Add(a, uint32(z)+44))
	fV = *(*int64)(unsafe.Add(a, uint32(d1-16)))
	*(*uint32)(unsafe.Add(a, uint32(c)+32)) = uint32(fV)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	d2 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = E
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	av = c + 32
	aw = d3
	goto B
as:
	b1 = 0
	goto aB
ay:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8617159
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8620856
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ef = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(ef-12)))
	aA = eg
	goto A
ax:
	Q = F + P<<3 + 16
	goto o
az:
	bZ = bQ + 1
	el = *(*int32)(unsafe.Add(a, uint32(bO)))
	b0 = el + 16
	dn = *(*int64)(unsafe.Add(a, uint32(b0)))
	if uint32(bZ) < uint32(int32(uint32(base.I32_wrap_i64(dn))>>5)) {
		ax = b0
		ay = ay + 8
		bQ = bZ
		dj = dn
		goto at
	}
	goto aA
f:
	W = 0
	aQ = c + 8
	m.StepsLeft = b - 1
	eN = Fn6502(m, l0, l1, aQ, l2, 1, l, c+12)
	a = m.M
	b = m.StepsLeft
	if eN == W {
		e = W
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch eO {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8585836
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	b6 = int32(1) << (uint(32-b5) % 32)
	goto ab
ac:
	S = b7
	goto ad
af:
	cb = int32(1) << (uint(ca) % 32)
	goto ag
aj:
	cj = int32(1) << (uint(32-eH) % 32)
	goto ak
al:
	cn = u + 8
	goto am
an:
	dp = -506806140919
	goto ar
aq:
	aP = aO - -64
	goto z
ap:
	eK = *(*int32)(unsafe.Add(a, uint32(aO)+44))
	aP = eK - 8
	goto z
aG:
	*(*int64)(unsafe.Add(a, uint32(l))) = -506806140919
	e = 1
	goto a
aF:
	ac = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fc
	cN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(cN) | -498216206336
	cO = c + 32
	fd = *(*int32)(unsafe.Add(a, uint32(cN)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	cP = *(*int32)(unsafe.Add(a, uint32(ff)+20))
	if cP != 0 {
		goto aH
	}
aI:
	m.StepsLeft = b - 1
	fg = Fn6978(m, l0, aQ, cO, l2, l)
	a = m.M
	b = m.StepsLeft
	fh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fi
	if fg != 0 {
		goto C
	}
	e = W
	goto a
aE:
	cq = 1
	eP = *(*int32)(unsafe.Add(a, uint32(l2)))
	eQ = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[10])))
	eS = *(*int32)(unsafe.Add(a, uint32(eR+436)))
	if eP != eS {
		e = cq
		goto a
	}
	f2 = int64(*(*uint32)(unsafe.Add(a, uint32(l)+4)))
	if f2<<32 != -523986010112 {
		e = cq
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -523986010112
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eT
	X = 0
	eU = m.G0
	i = eU - 16
	m.G0 = i
	eV = *(*int32)(unsafe.Add(a, uint32(A)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	p = *(*int32)(unsafe.Add(a, uint32(eX)+656))
	if p == X {
		H = X
		goto p
	}
	eY = *(*int32)(unsafe.Add(a, uint32(p)+140))
	if eY == 0 {
		H = X
		goto p
	}
	cr = i + 8
	m.StepsLeft = b - 1
	eZ = Fn1424(m, A, cr)
	a = m.M
	b = m.StepsLeft
	if eZ == 0 {
		H = X
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+136))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(p)+128)))
	if aR != 0 {
		goto aJ
	}
	ct = 0
aK:
	cu = -2
	e0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cv = e0 * -1640531527
	if uint32(cv) <= 1 {
		goto aL
	}
	Y = cv & cu
aM:
	aS = int32(uint32(Y) >> (uint(cs) % 32))
	Z = aR + ct<<2 + aS*24
	aa = aR + aS<<2
	cw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cw == 0 {
		v = aa
		w = Z
		goto d
	}
	if cw&-2 != Y {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aT == A {
		v = aa
		w = Z
		goto d
	}
	if aT == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	e1 = Fn1424(m, aT, i)
	a = m.M
	b = m.StepsLeft
	if e1 == 0 {
		goto q
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	e2 = Fn1423(m, A, cr)
	a = m.M
	b = m.StepsLeft
	if e2 == 0 {
		goto aN
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if f3 == f4 {
		v = aa
		w = Z
		goto d
	}
q:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+136))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+128)))
	cx = 32 - e3
	if aU != 0 {
		goto aO
	}
	cy = 0
aP:
	cz = 2
	cA = -1
	cB = int32(int64(cA<<(uint(cx)%32)) ^ int64(cA))
	aV = cB & (aS + 1)
	cC = aU + cy<<(uint(cz)%32) + aV*24
	aW = aU + aV<<(uint(cz)%32)
	cD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cD == 0 {
		v = aW
		w = cC
		goto d
	}
	cE = aV
	aX = aW
	cF = cD
	ab = cC
	aY = 2
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cF&-2 != Y {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aZ == A {
		v = aX
		w = ab
		goto d
	}
	if aZ == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	e4 = Fn1424(m, aZ, i)
	a = m.M
	b = m.StepsLeft
	if e4 == 0 {
		goto r
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	e5 = Fn1423(m, A, i+8)
	a = m.M
	b = m.StepsLeft
	if e5 == 0 {
		goto aR
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if f5 == f6 {
		v = aX
		w = ab
		goto d
	}
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+136))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+128)))
	if a0 != 0 {
		goto aS
	}
	cG = 0
aT:
	cH = 2
	a1 = (cE + aY) & cB
	cI = a0 + cG<<(uint(cH)%32) + a1*24
	a2 = a0 + a1<<(uint(cH)%32)
	cJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cJ != 0 {
		cE = a1
		aX = a2
		cF = cJ
		ab = cI
		aY = aY + 1
		goto aQ
	}
	v = a2
	w = cI
d:
	e7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1 < uint32(e7) {
		goto aU
	}
	cK = 0
aV:
	H = cK
p:
	m.G0 = i + 16
	if H == 0 {
		goto aW
	}
	cL = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	e8 = Fn5150(m, l0, a3, c+32)
	a = m.M
	b = m.StepsLeft
	if e8 == cL {
		cM = cL
		goto aX
	}
	a4 = a3 & -4
	switch a3 & 3 {
	case 0:
		goto aY
	case 1:
		goto aZ
	default:
	}
	a5 = a4 + 48
D:
	dq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(a5))) = dq
	dr = dq
a0:
	*(*int64)(unsafe.Add(a, uint32(l))) = dr
	cM = 1
aX:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fb
	e = cM
	goto a
aR:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	ct = int32(1) << (uint(32-cs) % 32)
	goto aK
aL:
	Y = cu
	goto aM
aO:
	cy = int32(1) << (uint(cx) % 32)
	goto aP
aS:
	cG = int32(1) << (uint(32-e6) % 32)
	goto aT
aU:
	cK = w + 8
	goto aV
aW:
	dr = -506806140919
	goto a0
aZ:
	a5 = a4 - -64
	goto D
aY:
	e9 = *(*int32)(unsafe.Add(a, uint32(a4)+44))
	a5 = e9 - 8
	goto D
C:
	cR = 1
	fm = *(*int32)(unsafe.Add(a, uint32(l2)))
	fn = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[10])))
	fp = *(*int32)(unsafe.Add(a, uint32(fo+436)))
	if fm != fp {
		e = cR
		goto a
	}
	f7 = int64(*(*uint32)(unsafe.Add(a, uint32(l)+4)))
	if f7<<32 != -523986010112 {
		e = cR
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -523986010112
	fq = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fq
	ad = 0
	fr = m.G0
	j = fr - 16
	m.G0 = j
	fs = *(*int32)(unsafe.Add(a, uint32(B)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	q = *(*int32)(unsafe.Add(a, uint32(fu)+656))
	if q == ad {
		I = ad
		goto s
	}
	fv = *(*int32)(unsafe.Add(a, uint32(q)+140))
	if fv == 0 {
		I = ad
		goto s
	}
	cS = j + 8
	m.StepsLeft = b - 1
	fw = Fn1424(m, B, cS)
	a = m.M
	b = m.StepsLeft
	if fw == 0 {
		I = ad
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+136))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+128)))
	if a6 != 0 {
		goto a1
	}
	cU = 0
a2:
	cV = -2
	fx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cW = fx * -1640531527
	if uint32(cW) <= 1 {
		goto a3
	}
	ae = cW & cV
a4:
	a7 = int32(uint32(ae) >> (uint(cT) % 32))
	af = a6 + cU<<2 + a7*24
	ag = a6 + a7<<2
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cX == 0 {
		x = ag
		y = af
		goto e
	}
	if cX&-2 != ae {
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a8 == B {
		x = ag
		y = af
		goto e
	}
	if a8 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	fy = Fn1424(m, a8, j)
	a = m.M
	b = m.StepsLeft
	if fy == 0 {
		goto t
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	fz = Fn1423(m, B, cS)
	a = m.M
	b = m.StepsLeft
	if fz == 0 {
		goto a5
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if f8 == f9 {
		x = ag
		y = af
		goto e
	}
t:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+136))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+128)))
	cY = 32 - fA
	if a9 != 0 {
		goto a6
	}
	cZ = 0
a7:
	c0 = 2
	c1 = -1
	c2 = int32(int64(c1<<(uint(cY)%32)) ^ int64(c1))
	ba = c2 & (a7 + 1)
	c3 = a9 + cZ<<(uint(c0)%32) + ba*24
	bb = a9 + ba<<(uint(c0)%32)
	c4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if c4 == 0 {
		x = bb
		y = c3
		goto e
	}
	c5 = ba
	bc = bb
	c6 = c4
	ah = c3
	bd = 2
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c6&-2 != ae {
		goto u
	}
	be = *(*int32)(unsafe.Add(a, uint32(ah)))
	if be == B {
		x = bc
		y = ah
		goto e
	}
	if be == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	fB = Fn1424(m, be, j)
	a = m.M
	b = m.StepsLeft
	if fB == 0 {
		goto u
	}
	ga = *(*int64)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	fC = Fn1423(m, B, j+8)
	a = m.M
	b = m.StepsLeft
	if fC == 0 {
		goto a9
	}
	gb = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if ga == gb {
		x = bc
		y = ah
		goto e
	}
u:
	bf = *(*int32)(unsafe.Add(a, uint32(q)+136))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+128)))
	if bf != 0 {
		goto ba
	}
	c7 = 0
bb:
	c8 = 2
	bg = (c5 + bd) & c2
	c9 = bf + c7<<(uint(c8)%32) + bg*24
	bh = bf + bg<<(uint(c8)%32)
	da = *(*int32)(unsafe.Add(a, uint32(bh)))
	if da != 0 {
		c5 = bg
		bc = bh
		c6 = da
		ah = c9
		bd = bd + 1
		goto a8
	}
	x = bh
	y = c9
e:
	fE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1 < uint32(fE) {
		goto bc
	}
	db = 0
bd:
	I = db
s:
	m.G0 = j + 16
	if I == 0 {
		goto be
	}
	dc = 0
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	fF = Fn5150(m, l0, bi, c+32)
	a = m.M
	b = m.StepsLeft
	if fF == dc {
		dd = dc
		goto bf
	}
	bj = bi & -4
	switch bi & 3 {
	case 0:
		goto bg
	case 1:
		goto bh
	default:
	}
	bk = bj + 48
E:
	ds = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(bk))) = ds
	dt = ds
bi:
	*(*int64)(unsafe.Add(a, uint32(l))) = dt
	dd = 1
bf:
	fH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fI
	e = dd
	goto a
bj:
	m.StepsLeft = b - 1
	fj = m.T0[cQ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aQ, cO, l2, l)
	a = m.M
	b = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fl
	if fj == 0 {
		e = W
		goto a
	}
	goto C
aH:
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	if cQ != 0 {
		goto bj
	}
	goto aI
a9:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	cU = int32(1) << (uint(32-cT) % 32)
	goto a2
a3:
	ae = cV
	goto a4
a6:
	cZ = int32(1) << (uint(cY) % 32)
	goto a7
ba:
	c7 = int32(1) << (uint(32-fD) % 32)
	goto bb
bc:
	db = y + 8
	goto bd
be:
	dt = -506806140919
	goto bi
bh:
	bk = bj - -64
	goto E
bg:
	fG = *(*int32)(unsafe.Add(a, uint32(bj)+44))
	bk = fG - 8
	goto E
V:
	gc = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(base.B2i32(gc == -506806140928))
	goto W
Y:
	dg = J + bm<<3 + 16
	goto Z
}
func Fn6867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bb, b, bc, t, bd, an, e, be, bf, l, R, u, v, bg, g, bh int32
	var bi, w, n, bj, bk, S, bl, bm, ao, bn, ap, x, T, bo, bp, aq int32
	var bq, br, y, bs, h, bt, bu, z, o, bv, bw, U, bx, by, ar, bz int32
	var as, A, V, bA, bB, at, bC, bD, bE, bF, bG, bH, B, W, bI, bJ int32
	var X, bK, Y, bL, au, bM, bN, bO, bP, bQ, Z, av, bR, bS, bT, bU int32
	var aw, bV, C, p, bW, bX, aa, bY, bZ, b0, b1, ab, b2, b3, ax, ay int32
	var b4, b5, b6, az, aA, aB, b7, b8, b9, ca, cb, aC, cc, cd, ce, cf int32
	var D, E, F, cg, i, ch, ci, G, q, cj, ck, ac, cl, cm, aD, cn int32
	var aE, H, ad, co, cp, aF, cq, cr, I, J, cs, j, ct, cu, K, r int32
	var cv, cw, ae, cx, cy, aG, cz, aH, L, af, cA, cB, aI, cC, cD, ag int32
	var N, O, cE, k, cF, cG, P, s, cH, cI, ah, cJ, cK, aJ, cL, aK int32
	var Q, ai, cM, cN, aL, cO, cP, aj, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, aM, c0, aN, aO, c1, ak, aP, c2, c3, c4, c5, d, c6, c7 int32
	var aQ, c8, c9, aR, da, aS, db, dc, aT, dd, aU, aV, aW, de, al, aX int64
	var aY, aZ, df, dg, dh, a0, di, dj, a1, dk, a2, dl, dm, a3, am, a4 int64
	var a5, a6, a7, a8, dn, do, a9, dp, dq, dr, ds int64
	var f, ba float64
	bb = m.G0
	b = bb - 96
	m.G0 = b
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 48
	t = b + 28
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	an = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[10])))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	l = *(*int32)(unsafe.Add(a, uint32(bf)))
	if l2 == 3 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(an)+1980))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if l == 25380952 {
		goto v
	}
	if l == 25377272 {
		goto w
	}
	if l != 25361976 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
	N = b + 32
	O = 0
	cE = m.G0
	k = cE - 16
	m.G0 = k
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(O)
	m.StepsLeft = c - 1
	cF = Fn6859(m, l0, e, D, k+12, k)
	a = m.M
	c = m.StepsLeft
	if cF == O {
		Q = O
		goto f
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if cG == 0 {
		goto x
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(k)))
	P = base.I32_wrap_i64(a8)
	s = *(*int32)(unsafe.Add(a, uint32(k)+12))
	switch base.I32_wrap_i64(int64(uint64(a8)>>32))&255 - 3 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	if P&24 != 0 {
		Q = O
		goto f
	}
	ah = int32(uint32(P) >> 8)
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	aJ = int32(uint32(cK)>>6) & 31
	if uint32(ah) < uint32(aJ) {
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aK = cL + (ah-aJ)<<3
B:
	do = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(N))) = do
m:
	Q = 1
f:
	m.G0 = k + 16
	if Q == 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if a9&-4294967296 != -498216206336 {
		goto a
	}
	ai = base.I32_wrap_i64(a9)
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aL = *(*int32)(unsafe.Add(a, uint32(cN)))
	if base.B2i32(aL != 25515568)&base.B2i32(aL != 25515592) != 0 {
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ai+16))))
	if cO&96 != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ai+24)))
	if cP != 741 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dp
	d = 1
b:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7
	m.G0 = b + 96
	m.StepsLeft = c
	return d
g:
	d = 0
	goto b
n:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
	if l2 != 3 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(cY)))
	m.StepsLeft = c - 1
	c0 = Fn1018(m, aM)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	m.StepsLeft = c - 1
	aN = Fn6707(m, l0, aM, c0, b+32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	if aN == 0 {
		goto D
	}
	aO = 8493787
E:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 52
	ds = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ds | -498216206336
	m.StepsLeft = c - 1
	ak = Fn6416(m, l0, 1, b+40, b+88)
	a = m.M
	c = m.StepsLeft
	if ak != 0 {
		goto F
	}
G:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3
D:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5
	goto g
u:
	R = *(*int32)(unsafe.Add(a, uint32(an)+1836))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	if l == 25380952 {
		goto H
	}
	if l != 25377512 {
		goto c
	}
	y = 0
	bs = m.G0
	h = bs - 16
	m.G0 = h
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(y)
	m.StepsLeft = c - 1
	bt = Fn6859(m, l0, e, R, h+12, h)
	a = m.M
	c = m.StepsLeft
	if bt == y {
		A = y
		goto h
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bu == 0 {
		goto I
	}
	aS = *(*int64)(unsafe.Add(a, uint32(h)))
	z = base.I32_wrap_i64(aS)
	o = *(*int32)(unsafe.Add(a, uint32(h)+12))
	switch base.I32_wrap_i64(int64(uint64(aS)>>32))&255 - 3 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	if z&24 != 0 {
		A = y
		goto h
	}
	U = int32(uint32(z) >> 8)
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ar = int32(uint32(by)>>6) & 31
	if uint32(U) < uint32(ar) {
		goto L
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	as = bz + (U-ar)<<3
M:
	dc = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dc
o:
	A = 1
h:
	m.G0 = h + 16
	if A == 0 {
		goto c
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	if aT&-4294967296 != -498216206336 {
		goto c
	}
	V = base.I32_wrap_i64(aT)
	bA = *(*int32)(unsafe.Add(a, uint32(V)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	at = *(*int32)(unsafe.Add(a, uint32(bB)))
	if base.B2i32(at != 25515568)&base.B2i32(at != 25515592) != 0 {
		goto c
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(V+16))))
	if bC&96 != 0 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(V+24)))
	if bD != 974 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[11])))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = bH
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if bI&16 == 0 {
		goto d
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if bJ&8 != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	bK = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if Y == 0 {
		Z = X
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if bL == 0 {
		Z = X
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if au == 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[10])))
	m.StepsLeft = c - 1
	bO = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, bN, bG|4, B)
	a = m.M
	c = m.StepsLeft
	if bO != 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(B)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	Z = bQ
p:
	av = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if av != 0 {
		B = av
		goto N
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[10])))
	dd = int64(*(*uint32)(unsafe.Add(a, uint32(bS)+1348)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dd | -489626271744
	d = 1
	goto b
q:
	aC = 1
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+4)))
	if dg<<32 != -498216206336 {
		d = aC
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[10])))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+1980))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ce
	m.StepsLeft = c - 1
	cf = Fn6868(m, l0, l1, t, l3)
	a = m.M
	c = m.StepsLeft
	if cf == 0 {
		goto g
	}
	dh = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+4)))
	if dh<<32 == -498216206336 {
		goto n
	}
	d = aC
	goto b
d:
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 52
	if aU == 0 {
		goto O
	}
	aV = aU | -498216206336
P:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aV
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aw = b + 80
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 52
	aW = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25362008
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bV
	p = b + 32
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(bW-16))) = de
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	al = *(*int64)(unsafe.Add(a, uint32(b+88)))
	*(*int64)(unsafe.Add(a, uint32(bX-8))) = al
	if al&-4294967296 != -498216206336 {
		goto i
	}
	aa = base.I32_wrap_i64(al)
	bY = *(*int32)(unsafe.Add(a, uint32(aa)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+6)))
	if b1&2 == 0 {
		goto i
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	if aX&-4294967296 != -498216206336 {
		goto e
	}
	ab = base.I32_wrap_i64(aX)
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ax = *(*int32)(unsafe.Add(a, uint32(b3)))
	if base.B2i32(ax != 25515568)&base.B2i32(ax != 25515592) != 0 {
		goto e
	}
	aY = *(*int64)(unsafe.Add(a, uint32(ab+16)))
	if aY&96 != 0 {
		goto e
	}
	ay = base.I32_wrap_i64(aY)
	if ay&128|base.B2i32(ay&7 == 6) != 0 {
		goto e
	}
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(ab+32))))
	if aZ == 0 {
		goto e
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(aZ))+8)))
	if b4&14 == 0 {
		goto i
	}
e:
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aa+56)))
	az = *(*int32)(unsafe.Add(a, uint32(b6)+840))
	if az != 0 {
		goto Q
	}
	aA = aa
R:
	*(*int64)(unsafe.Add(a, uint32(b5-8))) = base.I64_extend_i32_u(aA) | -498216206336
i:
	m.StepsLeft = c - 1
	aB = Fn5155(m, l0, p, 0, C)
	a = m.M
	c = m.StepsLeft
	if aB != 0 {
		goto S
	}
T:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	if aB == 0 {
		d = C
		goto b
	}
	goto q
c:
	m.StepsLeft = c - 1
	bT = Fn6868(m, l0, l1, t, l3)
	a = m.M
	c = m.StepsLeft
	if bT != 0 {
		goto q
	}
	goto g
H:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
	u = b + 32
	v = 0
	bg = m.G0
	g = bg - 16
	m.G0 = g
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(v)
	m.StepsLeft = c - 1
	bh = Fn6859(m, l0, e, R, g+12, g)
	a = m.M
	c = m.StepsLeft
	if bh == v {
		x = v
		goto j
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bi == 0 {
		goto U
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(g)))
	w = base.I32_wrap_i64(aQ)
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch base.I32_wrap_i64(int64(uint64(aQ)>>32))&255 - 3 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	if w&24 != 0 {
		x = v
		goto j
	}
	S = int32(uint32(w) >> 8)
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	ao = int32(uint32(bm)>>6) & 31
	if uint32(S) < uint32(ao) {
		goto X
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ap = bn + (S-ao)<<3
Y:
	c9 = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(u))) = c9
r:
	x = 1
j:
	m.G0 = g + 16
	if x == 0 {
		goto c
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if aR&-4294967296 != -498216206336 {
		goto c
	}
	T = base.I32_wrap_i64(aR)
	bo = *(*int32)(unsafe.Add(a, uint32(T)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	aq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if base.B2i32(aq != 25515568)&base.B2i32(aq != 25515592) != 0 {
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(T+16))))
	if bq&96 != 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(T+24)))
	if br != 1021 {
		goto c
	}
	da = int64(*(*uint32)(unsafe.Add(a, uint32(e+16))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = da | -489626271744
	d = 1
	goto b
U:
	*(*int64)(unsafe.Add(a, uint32(u))) = -523986010112
	goto r
W:
	m.StepsLeft = c - 1
	bk = Fn6155(m, n, w, u)
	a = m.M
	c = m.StepsLeft
	x = bk
	goto j
V:
	bj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c8 = *(*int64)(unsafe.Add(a, uint32(bj+w<<3)))
	*(*int64)(unsafe.Add(a, uint32(u))) = c8
	goto r
X:
	ap = n + S<<3 + 16
	goto Y
I:
	*(*int64)(unsafe.Add(a, uint32(l3))) = -523986010112
	goto o
K:
	m.StepsLeft = c - 1
	bw = Fn6155(m, o, z, l3)
	a = m.M
	c = m.StepsLeft
	A = bw
	goto h
J:
	bv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	db = *(*int64)(unsafe.Add(a, uint32(bv+z<<3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = db
	goto o
L:
	as = o + U<<3 + 16
	goto M
O:
	aV = -532575944704
	goto P
Q:
	aA = az
	goto R
S:
	b7 = *(*int32)(unsafe.Add(a, uint32(p)))
	df = *(*int64)(unsafe.Add(a, uint32(b7-16)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = df
	goto T
a:
	aj = 0
	m.StepsLeft = c - 1
	cQ = Fn6868(m, l0, l1, t, l3)
	a = m.M
	c = m.StepsLeft
	if cQ == aj {
		d = aj
		goto b
	}
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+4)))
	if dq<<32 != -498216206336 {
		goto Z
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[10])))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+1836))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cT
	m.StepsLeft = c - 1
	cU = Fn6868(m, l0, l1, t, l3)
	a = m.M
	c = m.StepsLeft
	if cU == 0 {
		d = aj
		goto b
	}
	dr = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+4)))
	if dr<<32 != -498216206336 {
		d = 1
		goto b
	}
	goto n
v:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
	E = b + 32
	F = 0
	cg = m.G0
	i = cg - 16
	m.G0 = i
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(F)
	m.StepsLeft = c - 1
	ch = Fn6859(m, l0, e, D, i+12, i)
	a = m.M
	c = m.StepsLeft
	if ch == F {
		H = F
		goto k
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ci == 0 {
		goto aa
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(i)))
	G = base.I32_wrap_i64(a0)
	q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	switch base.I32_wrap_i64(int64(uint64(a0)>>32))&255 - 3 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	if G&24 != 0 {
		H = F
		goto k
	}
	ac = int32(uint32(G) >> 8)
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	aD = int32(uint32(cm)>>6) & 31
	if uint32(ac) < uint32(aD) {
		goto ad
	}
	cn = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aE = cn + (ac-aD)<<3
ae:
	dj = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(E))) = dj
s:
	H = 1
k:
	m.G0 = i + 16
	if H == 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if a1&-4294967296 != -498216206336 {
		goto a
	}
	ad = base.I32_wrap_i64(a1)
	co = *(*int32)(unsafe.Add(a, uint32(ad)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aF = *(*int32)(unsafe.Add(a, uint32(cp)))
	if base.B2i32(aF != 25515568)&base.B2i32(aF != 25515592) != 0 {
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if cq&96 != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ad+24)))
	if cr != 1021 {
		goto a
	}
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(e+16))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dk | -489626271744
	d = 1
	goto b
aa:
	*(*int64)(unsafe.Add(a, uint32(E))) = -523986010112
	goto s
ac:
	m.StepsLeft = c - 1
	ck = Fn6155(m, q, G, E)
	a = m.M
	c = m.StepsLeft
	H = ck
	goto k
ab:
	cj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	di = *(*int64)(unsafe.Add(a, uint32(cj+G<<3)))
	*(*int64)(unsafe.Add(a, uint32(E))) = di
	goto s
ad:
	aE = q + ac<<3 + 16
	goto ae
w:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
	I = b + 32
	J = 0
	cs = m.G0
	j = cs - 16
	m.G0 = j
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(J)
	m.StepsLeft = c - 1
	ct = Fn6859(m, l0, e, D, j+12, j)
	a = m.M
	c = m.StepsLeft
	if ct == J {
		L = J
		goto l
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cu == 0 {
		goto af
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(j)))
	K = base.I32_wrap_i64(a2)
	r = *(*int32)(unsafe.Add(a, uint32(j)+12))
	switch base.I32_wrap_i64(int64(uint64(a2)>>32))&255 - 3 {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
	}
	if K&24 != 0 {
		L = J
		goto l
	}
	ae = int32(uint32(K) >> 8)
	cx = *(*int32)(unsafe.Add(a, uint32(r)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	aG = int32(uint32(cy)>>6) & 31
	if uint32(ae) < uint32(aG) {
		goto ai
	}
	cz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = cz + (ae-aG)<<3
aj:
	dm = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(I))) = dm
t:
	L = 1
l:
	m.G0 = j + 16
	if L == 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if a3&-4294967296 != -498216206336 {
		goto a
	}
	af = base.I32_wrap_i64(a3)
	cA = *(*int32)(unsafe.Add(a, uint32(af)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if base.B2i32(aI != 25515568)&base.B2i32(aI != 25515592) != 0 {
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(af+16))))
	if cC&96 != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(af+24)))
	if cD != 909 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if uint64(am) < 18446743528248705024 {
		goto ak
	}
	f = base.F64_convert_i32_s(base.I32_wrap_i64(am))
al:
	a4 = base.I64_reinterpret_f64(f)
	a5 = a4 & 9223372036854775807
	a6 = 9218868437227405312
	ag = 0
	if base.B2i32(a4 == int64(-9223372036854775807-1))|base.B2i32(a5 == a6)|base.B2i32(uint64(a6) < uint64(a5))|base.B2i32(base.F64_ge(f, float64(-2.147483648e+09)) == ag)|(base.B2i32(base.F64_le(f, float64(2.147483647e+09)) == ag)|base.F64_ne(f, base.F64_trunc(f))) == ag {
		goto am
	}
	if base.F64_ne(f, f) != 0 {
		goto an
	}
	ba = f
ao:
	a7 = base.I64_reinterpret_f64(ba)
ap:
	*(*int64)(unsafe.Add(a, uint32(l3))) = a7
	d = 1
	goto b
af:
	*(*int64)(unsafe.Add(a, uint32(I))) = -523986010112
	goto t
ah:
	m.StepsLeft = c - 1
	cw = Fn6155(m, r, K, I)
	a = m.M
	c = m.StepsLeft
	L = cw
	goto l
ag:
	cv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dl = *(*int64)(unsafe.Add(a, uint32(cv+K<<3)))
	*(*int64)(unsafe.Add(a, uint32(I))) = dl
	goto t
ai:
	aH = r + ae<<3 + 16
	goto aj
ak:
	f = base.F64_reinterpret_i64(am)
	goto al
am:
	a7 = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(f)) | -541165879296
	goto ap
an:
	ba = math.Float64frombits(uint64(0x7ff8000000000000))
	goto ao
x:
	*(*int64)(unsafe.Add(a, uint32(N))) = -523986010112
	goto m
z:
	m.StepsLeft = c - 1
	cI = Fn6155(m, s, P, N)
	a = m.M
	c = m.StepsLeft
	Q = cI
	goto f
y:
	cH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dn = *(*int64)(unsafe.Add(a, uint32(cH+P<<3)))
	*(*int64)(unsafe.Add(a, uint32(N))) = dn
	goto m
A:
	aK = s + ah<<3 + 16
	goto B
Z:
	d = 1
	goto b
C:
	aO = 8463970
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if l2 != 0 {
		goto aq
	}
	aP = 8507813
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	m.StepsLeft = c - 1
	Fn11038(m, l0, 16, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, ak)
	a = m.M
	c = m.StepsLeft
	goto G
aq:
	aP = aO
	goto ar
}
func Fn7211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ac, a3, b, k, u, a4, l, w, a5, ad, ae, E, a6, af, ag, a7 int32
	var ah, ai, F, a8, aj, ak, G, x, al, H, am, an, a9, I, ba, ao int32
	var ap, y, aq, bb, bc, bd, be, ar, as, bf, bg, bh, bi, bj, bk, bl int32
	var d, bm, e, bn, bo, bp, bq, br, bs, bt, bu, at, bv, au, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, f, n, o, av, bI, aw int32
	var J, K, h, ax, bJ, bK, ay, r, bL, bM, bN, bO, bP, bQ, az, s int32
	var bR, bS, bT, bU, bV, L, aA, bW, bX, N, O, P, bY, bZ, aB, aC int32
	var aD, z, Q, b0, b1, b2, aE, b3, b4, aF, aG, aH, b5, aI, i, R int32
	var b6, aJ, p, A, b7, aK, aL, S, b8, aM, aN, b9, aO, aP, T, ca int32
	var aQ, aR, v, aS, aT, U, cb, cc, B, aU, cd, aV, aW, V, W, ce int32
	var cf, cg, ch, ci, X, cj, ck, cl, cm, Y, aX, aY, cn, co, C, cp int32
	var cq, cr, cs, g, ct, cu, cv, cw, aZ int32
	var cx, cy, a0, Z, cz, j, q, cA, cB, t, D, aa, ab int64
	var a1, a2 float64
	ac = 0
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	m.StepsLeft = c - 1
	k = Fn6707(m, l0, 8434429, 7, b+80)
	a = m.M
	c = m.StepsLeft
	if k != 0 {
		goto s
	}
	aZ = ac
t:
	m.G0 = b + 96
	m.StepsLeft = c
	return aZ
s:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u&512 == 0 {
		H = k
		goto j
	}
	if u&2048 != 0 {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if u&64 != 0 {
		goto v
	}
	l = a4
w:
	w = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if u&1024 != 0 {
		goto x
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	ah = (a7 + 208) & 255
	if uint32(w) < 2 {
		x = ah
		goto g
	}
	ai = ah
	F = l + 2
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	aj = ai*10 + (a8+208)&255
	ak = F + 2
	if uint32(ak) < uint32(l+w<<1) {
		ai = aj
		F = ak
		goto y
	}
	G = aj
z:
	if G < 0 {
		H = k
		goto j
	}
	x = G
g:
	al = 1
	H = x<<(uint(al)%32) | al
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	am = 48
	an = l0 + am
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = -523986010112
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ao = b + am
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cx | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	ap = b + 88
	y = b + 56
	aq = b + 76
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ar = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if ar != 0 {
		goto A
	}
B:
	m.StepsLeft = c - 1
	bf = Fn6978(m, l0, l1, ap, aq, y)
	a = m.M
	c = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	if bf != 0 {
		goto k
	}
	g = 0
a:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	aZ = g
	goto t
u:
	x = int32(uint32(u) >> 16)
	goto g
v:
	l = k + 8
	goto w
x:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ad = (a5 - 48) & 255
	if uint32(w) < 2 {
		x = ad
		goto g
	}
	ae = ad
	E = l + 1
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	af = ae*10 + (a6-48)&255
	ag = E + 1
	if uint32(ag) < uint32(l+w) {
		ae = af
		E = ag
		goto C
	}
	G = af
	goto z
k:
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(b)+60)))
	if cy<<32 == -523986010112 {
		goto l
	}
	bl = m.G0
	d = bl - 32
	m.G0 = d
	a0 = *(*int64)(unsafe.Add(a, uint32(y)))
	if a0&-4294967296 == -489626271744 {
		goto D
	}
	bm = m.G0
	e = bm - 16
	m.G0 = e
	Z = *(*int64)(unsafe.Add(a, uint32(y)))
	if Z&-4294967296 == -498216206336 {
		goto E
	}
	j = Z
F:
	q = j & -4294967296
	if q != -541165879296 {
		goto G
	}
	m.StepsLeft = c - 1
	br = Fn1778(m, l0, base.I32_wrap_i64(j), 0)
	a = m.M
	c = m.StepsLeft
	f = br
b:
	m.G0 = e + 16
	n = f
H:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	o = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	av = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = av
	if n == 0 {
		goto I
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bI&16 != 0 {
		goto J
	}
	m.StepsLeft = c - 1
	J = Fn5955(m, n, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	if J != 0 {
		h = J
		ax = K
		goto m
	}
	N = 0
	O = o
	P = K
n:
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	bY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aB = N
	aC = bY
	aD = bZ
K:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	m.G0 = d + 32
	if aB != 0 {
		goto l
	}
	g = 0
	goto a
L:
	m.StepsLeft = c - 1
	bi = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, ap, aq, y)
	a = m.M
	c = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	if bi != 0 {
		goto k
	}
	g = 0
	goto a
A:
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if as != 0 {
		goto L
	}
	goto B
l:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(z)
	if l2 != 0 {
		goto M
	}
	Q = 8396328
N:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	m.StepsLeft = c - 1
	b1 = Fn7212(m, l0, l1, 8482900, Q, 8498906, b0, b+39, b+40)
	a = m.M
	c = m.StepsLeft
	if b1 == 0 {
		g = z
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	if b2 == 0 {
		goto O
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cA
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(aE)
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	m.StepsLeft = c - 1
	b4 = Fn7212(m, l0, l1, 8477625, Q, 8498893, b3, b+38, b+40)
	a = m.M
	c = m.StepsLeft
	if b4 == aE {
		g = z
		goto a
	}
	aF = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	if aG == aF {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 0
	if l2 != 0 {
		g = aF
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aI = 0
	m.StepsLeft = c - 1
	i = Fn6707(m, l0, 8528278, 6, b+80)
	a = m.M
	c = m.StepsLeft
	if i == aI {
		g = aI
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R&512 == 0 {
		U = i
		goto o
	}
	if R&2048 != 0 {
		goto R
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aJ&64 != 0 {
		goto S
	}
	p = b6
T:
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aJ&1024 != 0 {
		goto U
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	aO = (b9 + 208) & 255
	if uint32(A) < 2 {
		v = aO
		goto h
	}
	aP = aO
	T = p + 2
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	aQ = aP*10 + (ca+208)&255
	aR = T + 2
	if uint32(aR) < uint32(p+A<<1) {
		aP = aQ
		T = aR
		goto V
	}
	v = aQ
h:
	if v < 0 {
		U = i
		goto o
	}
	aS = v
W:
	aT = 1
	U = aS<<(uint(aT)%32) | aT
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -523986010112
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	B = 0
	aU = b + 88
	m.StepsLeft = c - 1
	cd = Fn1825(m, l0, l1, l1, b+32, aU)
	a = m.M
	c = m.StepsLeft
	if cd == B {
		C = B
		goto i
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	D = t & -4294967296
	if D != -541165879296 {
		goto X
	}
	aX = base.I32_wrap_i64(t)
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = base.B2i32(aX != aY)
	if aX == aY {
		goto c
	}
e:
	if aG == 0 {
		goto Y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+42)))
	if co != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 356, 0, 1)
	a = m.M
	c = m.StepsLeft
	C = B
i:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	g = C
	goto a
D:
	n = base.I32_wrap_i64(a0)
	goto H
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[10])))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+1300))
	f = bH
	goto b
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	f = 0
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bn
	m.StepsLeft = c - 1
	bo = Fn6869(m, l0, 3, e+8)
	a = m.M
	c = m.StepsLeft
	if bo == 0 {
		goto aa
	}
	cz = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	j = cz
	goto F
ab:
	if uint64(j) <= 18446743528248705023 {
		goto ac
	}
	if q <= -493921239041 {
		goto ad
	}
	if q != -493921239040 {
		goto ae
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(j)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bw
	m.StepsLeft = c - 1
	bx = Fn5390(m, l0, e+8, 10)
	a = m.M
	c = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	f = bx
	goto b
G:
	if q != -489626271744 {
		goto ab
	}
	f = base.I32_wrap_i64(j)
	goto b
ac:
	m.StepsLeft = c - 1
	bs = Fn1790(m, l0, base.F64_reinterpret_i64(j), 10)
	a = m.M
	c = m.StepsLeft
	f = bs
	goto b
p:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[10])))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+2112))
	f = bC
	goto b
ad:
	if q == -532575944704 {
		goto Z
	}
	if q != -515396075520 {
		goto p
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[10])))
	if base.I32_wrap_i64(j) != 0 {
		goto af
	}
	at = 544
ag:
	bv = *(*int32)(unsafe.Add(a, uint32(bu+at)))
	f = bv
	goto b
af:
	at = 1876
	goto ag
ae:
	if q != -485331304448 {
		goto p
	}
	au = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, au)
	a = m.M
	c = m.StepsLeft
	f = au
	goto b
I:
	aB = 0
	aC = o
	aD = av
	goto K
m:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bJ != 3 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if ay&64 != 0 {
		goto ah
	}
	r = bK
ai:
	if ay&1024 == 0 {
		goto aj
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if bO^13161|(bP^50) != 0 {
		goto f
	}
	L = 0
q:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(L)
	N = 1
	O = o
	P = ax
	goto n
J:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(o))) = d + 8
	aw = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aw
	h = n
	ax = aw
	goto m
d:
	aA = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 404, aA, 3)
	a = m.M
	c = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = aA
	O = bW
	P = bX
	goto n
ah:
	r = h + 8
	goto ai
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if az&64 != 0 {
		goto ak
	}
	s = bQ
al:
	if az&1024 == 0 {
		goto am
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	if bU^13929|(bV^52) != 0 {
		goto d
	}
an:
	L = 1
	goto q
aj:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if bL != 105 {
		goto f
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	if bM != 51 {
		goto f
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if bN != 50 {
		goto f
	}
	L = 0
	goto q
ak:
	s = h + 8
	goto al
am:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if bR != 105 {
		goto d
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	if bS != 54 {
		goto d
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if bT != 52 {
		goto d
	}
	goto an
M:
	Q = 8515813
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8482900
	m.StepsLeft = c - 1
	Fn11038(m, l0, 424, b+16, 3)
	a = m.M
	c = m.StepsLeft
	g = z
	goto a
P:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+25)) = aH
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(b5)
	cB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = cB
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = aH
	goto Q
R:
	aS = int32(uint32(R) >> 16)
	goto W
S:
	p = i + 8
	goto T
U:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aK = (b7 - 48) & 255
	if uint32(A) < 2 {
		v = aK
		goto h
	}
	aL = aK
	S = p + 1
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aM = aL*10 + (b8-48)&255
	aN = S + 1
	if uint32(aN) < uint32(p+A) {
		aL = aM
		S = aN
		goto ao
	}
	v = aM
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = 16
	C = 1
	goto i
X:
	if D == -523986010112 {
		goto c
	}
	if D == -515396075520 {
		goto ap
	}
	if t&-17179869184 == -532575944704 {
		goto aq
	}
	if uint64(t) <= 18446743528248705023 {
		goto ar
	}
	if D == -485331304448 {
		goto as
	}
	aa = *(*int64)(unsafe.Add(a, uint32(aU)))
	ab = aa & -4294967296
	if ab != -493921239040 {
		goto at
	}
au:
	cm = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aa))+4))
	Y = base.B2i32(cm != 0)
av:
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = Y
	if Y == 0 {
		goto c
	}
	goto e
ap:
	aV = base.I32_wrap_i64(t)
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = base.B2i32(aV != 0)
	if aV != 0 {
		goto e
	}
	goto c
aq:
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 0
	goto c
ar:
	a1 = base.F64_reinterpret_i64(t)
	a2 = float64(0)
	aW = base.F64_gt(a1, a2) | base.F64_lt(a1, a2)
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = aW
	if aW != 0 {
		goto e
	}
	goto c
as:
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 1
	goto e
aw:
	V = base.I32_wrap_i64(aa)
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if ce&48 != 0 {
		X = W
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if cg != 25437567 {
		X = W
		goto r
	}
	m.StepsLeft = c - 1
	ch = Fn5119(m, V)
	a = m.M
	c = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	X = ci
r:
	cj = *(*int32)(unsafe.Add(a, uint32(X)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+4)))
	Y = base.B2i32(cl&64 == 0)
	goto av
at:
	if ab == -489626271744 {
		goto au
	}
	if ab == -498216206336 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8396328
	m.StepsLeft = c - 1
	Fn11038(m, l0, 419, b, 1)
	a = m.M
	c = m.StepsLeft
	C = B
	goto i
}
func Fn8354(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, au, b, av, v, aw, F, T, U, V, ax, W, ay, X, az, Y int32
	var Z, aa, p, aA, aB, aC, aD, aE, aF, f, aG, ab, aH, aI, aJ, A int32
	var aK, ac, k, aL, aM, ad, q, aN, aO, aP, aQ, aR, aS, ae, l, aT int32
	var aU, aV, aW, aX, aY, aZ, G, H, w, a0, a1, a2, x, a3, i, a4 int32
	var a5, a6, a7, a8, B, a9, af, ag, ba, C, bb, bc, I, r, bd, g int32
	var be, bf, bg, bh, D, bi, ah, h, bj, bk, ai, s, bl, bm, bn, bo int32
	var bp, bq, aj, n, br, bs, bt, bu, bv, bw, bx, ak, by, al, j, bz int32
	var bA, bB, bC, bD, bE, bF, bG, J, t, bH, bI, o, am, bJ, y, bK int32
	var bL, bM, bN, bO, K, bP, bQ, d, E, bR, bS, bT, bU, an, z, bV int32
	var ao, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, L, N int32
	var O, P, Q, R, S, ap, b9, ca, cb, aq, ar, u, cc, cd int32
	var ce, cf, cg, as, at, ch int64
	var ci float64
	_ = bK
	e = 0
	au = m.G0
	b = au - 144
	m.G0 = b
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(av-8)))
	ce = int64(*(*int8)(unsafe.Add(a, uint32(v+40))))
	ci = *(*float64)(unsafe.Add(a, uint32(v+16)))
	cf = *(*int64)(unsafe.Add(a, uint32(v+24)))
	cg = *(*int64)(unsafe.Add(a, uint32(v+32)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 88 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = v
	*(*uint32)(unsafe.Add(a, uint32(b)+120)) = uint32(cg)
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(cf)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_trunc_sat_f64_s(ci)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ce&4294967295 | -541165879296
	F = 3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	T = 1
	U = 11
	V = 255
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ax == e {
		L = F
		N = U
		O = T
		P = V
		Q = e
		R = e
		S = e
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int64)(unsafe.Add(a, uint32(W)))
	at = as & -4294967296
	if at == -523986010112 {
		L = F
		N = U
		O = T
		P = V
		Q = e
		R = e
		S = 0
		goto g
	}
	if at != -498216206336 {
		goto p
	}
	Y = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	Z = base.I32_wrap_i64(as)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	if Z == 0 {
		aq = aa
		ar = Y
		goto m
	}
	p = b + 68
	m.StepsLeft = c - 1
	aA = Fn8052(m, l0, p, b+80)
	a = m.M
	c = m.StepsLeft
	if aA == 0 {
		goto q
	}
	aD = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+59)) = uint8(aD)
	m.StepsLeft = c - 1
	aE = Fn8053(m, l0, p, b+59)
	a = m.M
	c = m.StepsLeft
	if aE == 0 {
		goto h
	}
	aF = m.G0
	f = aF - 32
	m.G0 = f
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + 20
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[10])))
	m.StepsLeft = c - 1
	aJ = Fn8046(m, l0, p, aI+1380, f+28)
	a = m.M
	c = m.StepsLeft
	if aJ == ab {
		w = e
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if A != 0 {
		goto r
	}
s:
	w = 1
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	m.G0 = f + 32
	if w == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	a2 = Fn8050(m, l0, p, b+84)
	a = m.M
	c = m.StepsLeft
	if a2 == 0 {
		goto h
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	a3 = m.G0
	i = a3 - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l0 + 24
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[10])))
	a7 = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = c - 1
	a8 = Fn8046(m, l0, p, a6+a7, i+12)
	a = m.M
	c = m.StepsLeft
	if a8 == x {
		C = x
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if B == 0 {
		goto t
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if a9&16 == 0 {
		goto u
	}
	ag = B
v:
	m.StepsLeft = c - 1
	ba = Fn8047(m, l0, ag, 0, b+52)
	a = m.M
	c = m.StepsLeft
	C = ba
i:
	bb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	m.G0 = i + 16
	if C == 0 {
		goto j
	}
	I = b + 76
	r = 0
	bd = m.G0
	g = bd - 32
	m.G0 = g
	be = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g + 20
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[10])))
	m.StepsLeft = c - 1
	bh = Fn8046(m, l0, p, bg+1804, g+28)
	a = m.M
	c = m.StepsLeft
	if bh == r {
		t = r
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if D == 0 {
		goto k
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bi&16 == 0 {
		goto w
	}
	h = D
x:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch bj - 4 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	case 4:
		goto A
	}
a:
	m.StepsLeft = c - 1
	J = Fn5450(m, l0, h, 34)
	a = m.M
	c = m.StepsLeft
	if J == 0 {
		t = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(g))) = 8512009
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, g, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, J)
	a = m.M
	c = m.StepsLeft
	t = r
d:
	bH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	m.G0 = g + 32
	if t == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	am = 1
	bJ = m.G0
	y = bJ - 16
	m.G0 = y
	if o == 0 {
		K = am
		goto n
	}
	bK = 4
	bL = *(*int32)(unsafe.Add(a, _consts[87]))
	if bL <= o {
		goto B
	}
C:
	if 12 <= uint32(o) {
		goto D
	}
	bN = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bO
	m.StepsLeft = c - 1
	Fn1069(m, l0, 540, y)
	a = m.M
	c = m.StepsLeft
	K = 0
n:
	m.G0 = y + 16
	if K == 0 {
		goto j
	}
	if o != 6 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8422299
	*(*int32)(unsafe.Add(a, uint32(b))) = 8452592
	m.StepsLeft = c - 1
	Fn11038(m, l0, 723, b, 1)
	a = m.M
	c = m.StepsLeft
j:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	u = e
e:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	m.G0 = b + 144
	m.StepsLeft = c
	return u
m:
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	u = e
	goto e
h:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	u = e
	goto e
g:
	m.StepsLeft = c - 1
	ap = Fn8305(m, l0, b+104, P, R, Q, S, O, N, L)
	a = m.M
	c = m.StepsLeft
	if ap == 0 {
		u = e
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b9-16))) = base.I64_extend_i32_u(ap) | -489626271744
	u = 1
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	m.StepsLeft = c - 1
	ay = Fn6542(m, l0, W, b+40)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8493908
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+16, 2)
	a = m.M
	c = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if X != 0 {
		goto F
	}
G:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 60
	aq = az
	ar = l0 + 12
	goto m
F:
	m.StepsLeft = c - 1
	Fn1062(m, X)
	a = m.M
	c = m.StepsLeft
	goto G
q:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	u = e
	goto e
b:
	m.StepsLeft = c - 1
	H = Fn5450(m, l0, k, 34)
	a = m.M
	c = m.StepsLeft
	if H == 0 {
		w = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(f))) = 8423672
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, f, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, H)
	a = m.M
	c = m.StepsLeft
	w = e
	goto f
r:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aK&16 == 0 {
		goto H
	}
	k = A
I:
	aL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	switch aL - 4 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto b
	}
H:
	m.StepsLeft = c - 1
	ac = Fn5955(m, A, l0)
	a = m.M
	c = m.StepsLeft
	if ac == 0 {
		w = e
		goto f
	}
	k = ac
	goto I
l:
	*(*int32)(unsafe.Add(a, uint32(b+72))) = G
	goto s
K:
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if ae&64 != 0 {
		goto L
	}
	l = aS
M:
	if ae&1024 == 0 {
		goto N
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	if aY^1702258030|(aZ^114) != 0 {
		goto b
	}
	G = 1
	goto l
J:
	aM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if ad&64 != 0 {
		goto O
	}
	q = aM
P:
	if ad&1024 == 0 {
		goto Q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if aR != 1869903201 {
		goto b
	}
R:
	G = 0
	goto l
O:
	q = k + 8
	goto P
Q:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if aN != 97 {
		goto b
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	if aO != 117 {
		goto b
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if aP != 116 {
		goto b
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(q)+6)))
	if aQ == 111 {
		goto R
	}
	goto b
L:
	l = k + 8
	goto M
N:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aT != 110 {
		goto b
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if aU != 101 {
		goto b
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if aV != 118 {
		goto b
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if aW != 101 {
		goto b
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	if aX != 114 {
		goto b
	}
	G = 1
	goto l
E:
	d = b + 40
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	switch o - 1 {
	case 0, 1, 2, 3, 4, 5:
		goto S
	case 6:
		goto T
	case 7:
		goto o
	case 8:
		goto U
	case 9:
		goto V
	case 10:
		goto W
	default:
	}
	an = 255
	z = E & an
	if z == an {
		goto X
	}
	if z == 0 {
		goto o
	}
	ao = E & 255
	if uint32(ao) <= 3 {
		goto Y
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
	if uint32(ao) <= 6 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 11
	bY = *(*int32)(unsafe.Add(a, uint32((0-z)<<2)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bY
c:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L = b5
	N = b1
	O = b0
	P = b2
	Q = b6
	R = b7
	S = b8
	goto g
t:
	C = 1
	goto i
u:
	m.StepsLeft = c - 1
	af = Fn5955(m, B, l0)
	a = m.M
	c = m.StepsLeft
	if af == 0 {
		C = x
		goto i
	}
	ag = af
	goto v
k:
	t = 1
	goto d
w:
	m.StepsLeft = c - 1
	ah = Fn5955(m, D, l0)
	a = m.M
	c = m.StepsLeft
	if ah == 0 {
		t = r
		goto d
	}
	h = ah
	goto x
A:
	by = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if al&64 != 0 {
		goto aa
	}
	j = by
ab:
	if al&1024 == 0 {
		goto ac
	}
	ch = *(*int64)(unsafe.Add(a, uint32(j)))
	if ch != 7809632533412934243 {
		goto a
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(I))) = 2
	goto k
z:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if aj&64 != 0 {
		goto ae
	}
	n = bq
af:
	if aj&1024 == 0 {
		goto ag
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(n+4))))
	if bw^1702258030|(bx^114) != 0 {
		goto a
	}
ah:
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = ak
	t = ak
	goto d
y:
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if ai&64 != 0 {
		goto ai
	}
	s = bk
aj:
	if ai&1024 == 0 {
		goto ak
	}
	bp = *(*int32)(unsafe.Add(a, uint32(s)))
	if bp != 1869903201 {
		goto a
	}
al:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	goto k
ai:
	s = h + 8
	goto aj
ak:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if bl != 97 {
		goto a
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	if bm != 117 {
		goto a
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if bn != 116 {
		goto a
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	if bo == 111 {
		goto al
	}
	goto a
ae:
	n = h + 8
	goto af
ag:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if br != 110 {
		goto a
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if bs != 101 {
		goto a
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if bt != 118 {
		goto a
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if bu != 101 {
		goto a
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(n)+8)))
	if bv == 114 {
		goto ah
	}
	goto a
aa:
	j = h + 8
	goto ab
ac:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if bz != 99 {
		goto a
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if bA != 114 {
		goto a
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if bB != 105 {
		goto a
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if bC != 116 {
		goto a
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(j)+8)))
	if bD != 105 {
		goto a
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(j)+10)))
	if bE != 99 {
		goto a
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(j)+12)))
	if bF != 97 {
		goto a
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(j)+14)))
	if bG == 108 {
		goto ad
	}
	goto a
D:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bM = *(*int32)(unsafe.Add(a, _consts[91]))
	if o <= bM {
		K = am
		goto n
	}
	goto C
o:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967304
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bZ)
	goto c
S:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967307
	bU = 9
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bU)
	goto c
V:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967306
	bT = 6
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bT)
	goto c
U:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967305
	bS = 3
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bS)
	goto c
T:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967303
	bR = 254
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bR)
	goto c
X:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967307
	bV = 255
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bV)
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 9
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
	bW = *(*int32)(unsafe.Add(a, uint32((3-z)<<2)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bW
	goto c
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 10
	bX = *(*int32)(unsafe.Add(a, uint32((6-z)<<2)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bX
	goto c
}
func Fn8862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bL, d, bM, aD, bN, C, bO, bP, aE, aF, bQ, aG, f, bR, aH int32
	var S, c, bS, aI, aJ, aK, T, n, bT, aL, aM, aN, U, aO, aP, aQ int32
	var V, aR, W, aS, X, aT, aU, p, s, D, aV, aW, aX, Y, aY, aZ int32
	var Z, E, a0, aa, F, G, ab, a1, a2, a3, a4, bU, bV, bW, bX, H int32
	var a5, ac, I, bY, a6, a7, a8, e, J, bZ, a9, ba, bb, ad, ae, bc int32
	var K, af, bd, b0, be, h, ag, ah, bf, b1, t, bg, b2, bh, b3, y int32
	var L, b4, bi, bj, b5, b6, b7, i, ai, b8, bk, b9, ca, j, aj, cb int32
	var bl, ak, bm, cc, cd, u, ce, cf, cg, bn, ch, ci, al, cj, ck, cl int32
	var cm, v, bo, bp, am, bq, cn, co, g, w, br, an, cp, bs, cq, cr int32
	var cs, ct, ao, cu, q, x, bt, ap, bu, aq, N, cv, bv, ar, bw, cw int32
	var bx, cx, by, bz, cy, bA, k, as, cz, O, bB, at, bC, au, cA, bD int32
	var P, bE, cB, l, av, cC, Q, bF, aw, bG, ax, cD, bH, R, bI, cE int32
	var ay, o, bJ, cF, bK, cG, r int32
	var z, A, az, aA, aB, aC int64
	B = 0
	bL = m.G0
	d = bL - 208
	m.G0 = d
	base.MemoryFill(m, d+16, B, int32(100))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B < bM {
		r = B
		goto a
	}
	if l0 == 0 {
		goto A
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bQ != 0 {
		goto B
	}
	aG = 8409831
C:
	f = aG
h:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = f
	bR = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	aH = Fn8593(m, bR, d+124)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		ay = aH
		goto i
	}
	S = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(72)))
	m.StepsLeft = b - 1
	c = Fn1061(m, S)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto l
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	aI = 0
	if base.B2i32(bS&3 == aI)|base.B2i32(S == aI) != 0 {
		goto l
	}
	base.MemoryFill(m, c, int32(0), S)
l:
	if c == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aJ = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	if aJ <= 2 {
		goto E
	}
	m.StepsLeft = b - 1
	T = Fn1061(m, aJ+1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		n = T
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
j:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	r = 0
a:
	m.G0 = d + 208
	m.StepsLeft = b
	return r
A:
	aD = *(*int32)(unsafe.Add(a, _consts[93]))
	if aD == 0 {
		goto F
	}
	C = aD
G:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	switch bO {
	case 0:
		f = 8637602
		goto h
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = 0
	m.StepsLeft = b - 1
	bN = Fn8475(m, d+124)
	a = m.M
	b = m.StepsLeft
	C = bN
	goto G
I:
	bP = *(*int32)(unsafe.Add(a, uint32(C)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if aE != 0 {
		goto J
	}
	aF = 8637602
K:
	f = aF
	goto h
H:
	f = C + 19
	goto h
J:
	aF = aE
	goto K
B:
	aG = l0
	goto C
i:
	o = ay
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bJ != 0 {
		o = bJ
		goto L
	}
	cF = *(*int32)(unsafe.Add(a, uint32(o)+64))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = cF + 1
	bK = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if bK == 0 {
		r = o
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cG {
		r = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bK
	r = o
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	r = 0
	goto a
m:
	if (f^n)&3 != 0 {
		goto M
	}
	if f&3 == 0 {
		p = f
		s = n
		goto e
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aL)
	if aL == 0 {
		goto c
	}
	aM = 1
	aN = n + aM
	U = f + aM
	if U&3 == 0 {
		goto N
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(aO)
	if aO == 0 {
		goto c
	}
	aP = 2
	aQ = n + aP
	V = f + aP
	if V&3 == 0 {
		goto O
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(aR)
	if aR == 0 {
		goto c
	}
	W = 3
	aS = n + W
	X = f + W
	if X&W == 0 {
		goto P
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aT)
	if aT == 0 {
		goto c
	}
	aU = 4
	p = f + aU
	s = n + aU
e:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	aV = -2139062144
	if (16843008-D|D)&aV != aV {
		aa = p
		F = D
		G = s
		goto n
	}
	aW = p
	aX = D
	Y = s
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX
	aY = 4
	aZ = Y + aY
	Z = aW + aY
	E = *(*int32)(unsafe.Add(a, uint32(Z)))
	a0 = -2139062144
	if (16843008-E|E)&a0 == a0 {
		aW = Z
		aX = E
		Y = aZ
		goto Q
	}
	aa = Z
	F = E
	G = aZ
n:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(F)
	if F&255 == 0 {
		goto c
	}
	ab = aa + 1
	a1 = G
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 1
	a3 = a1 + a2
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(a4)
	if a4 != 0 {
		ab = ab + a2
		a1 = a3
		goto R
	}
c:
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bU {
		goto j
	}
	if l1 == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	bX = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	H = bX + 1
	if H == 0 {
		ac = 25542640
		goto o
	}
	m.StepsLeft = b - 1
	a5 = Fn1061(m, H)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		ac = a5
		goto o
	}
	I = 0
T:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	if I == 0 {
		goto U
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = A
	a7 = c + 20
	if 0 < a6 {
		ba = a6
		bb = a7
		goto V
	}
	a8 = I
	e = a7
	J = bY
W:
	if J != 0 {
		goto X
	}
Y:
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = a9
	ba = a9
	bb = e
V:
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	ak = ba
p:
	if ak == 7 {
		goto j
	}
	bm = -128
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bm
	*(*int32)(unsafe.Add(a, uint32(l2))) = bm
b:
	cx = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	by = Fn8593(m, cx, c)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		goto Z
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l != 0 {
		goto aa
	}
ab:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	bF = 0
	if base.B2i32(Q == 25542640)|base.B2i32(Q == bF)|base.B2i32(Q == c+60) == bF {
		goto ac
	}
ad:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = 0
	if base.B2i32(aw == bG)|base.B2i32(aw == 25542640) == bG {
		goto ae
	}
af:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ax != 0 {
		goto ag
	}
ah:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bH != 0 {
		goto ai
	}
aj:
	if c != 25542640 {
		goto ak
	}
al:
	ay = by
	goto i
E:
	aK = c + 60
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	n = aK
	goto m
M:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aa = f
	F = bT
	G = n
	goto n
N:
	p = U
	s = aN
	goto e
O:
	p = V
	s = aQ
	goto e
P:
	p = X
	s = aS
	goto e
am:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	if cc != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 8548656
	cm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	v = Fn8891(m, e, cm, d+200, d+204)
	a = m.M
	b = m.StepsLeft
	if v == -1 {
		goto b
	}
	bo = d + 12
	bp = 0
	if v&-268435456 == 1610612736 {
		goto ap
	}
	if 268435455 < uint32(v) {
		q = bp
		x = bp
		goto d
	}
	if v != 0 {
		goto aq
	}
	ao = 25856192
ar:
	cu = *(*int32)(unsafe.Add(a, uint32(ao)))
	q = ao + 4
	x = cu
d:
	if bo != 0 {
		goto as
	}
at:
	if q == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bt <= 0 {
		goto b
	}
	ap = q
	bu = bt + 2
	aq = d + 16
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if uint32(N) <= 127 {
		goto av
	}
aw:
	bv = 0
ax:
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bv)
	ar = 1
	bw = bu - ar
	if ar < bw {
		ap = ap + 2
		bu = bw
		aq = aq + ar
		goto au
	}
	m.StepsLeft = b - 1
	cw = Fn8862(m, d+16, l1, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cw
	goto b
ay:
	m.StepsLeft = b - 1
	ad = Fn8614(m, a8, 8445432, J, 4913, d+204, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	ae = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ae < bc {
		ak = bc
		goto p
	}
	if ad == 0 {
		h = ae
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if K == 0 {
		h = ae
		goto q
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	bd = 8
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if b0 != 0 {
		goto az
	}
	be = af
aA:
	h = K + be&65535
q:
	ag = d + 204
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25856322
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	if base.B2i32(ah&-268435456 == 536870912)|base.B2i32(ah&-536870912 == 1073741824) == 0 {
		goto r
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bf != 1 {
		goto s
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if b1 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 65536
f:
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+39)) = uint8(ca)
g:
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bl <= 0 {
		goto am
	}
	ak = bl
	goto p
S:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = z
	a8 = bW
	e = c + 20
	J = bV
	goto W
o:
	if H != 0 {
		goto aB
	}
aC:
	I = ac
	goto T
aB:
	base.MemoryCopy(m, ac, l1, H)
	goto aC
U:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto j
X:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bZ != 0 {
		goto ay
	}
	goto Y
az:
	be = af<<(uint(bd)%32) | int32(uint32(af)>>(uint(bd)%32))
	goto aA
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aj != 0 {
		goto aD
	}
aE:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if cb != 0 {
		goto aF
	}
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(j))) = aA
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = -1
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto g
s:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if uint32(t) <= 4 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if t+1 < bg {
		goto aG
	}
	bh = bf
aH:
	if 3 <= uint32(bh&255) {
		goto aI
	}
aJ:
	if t != 5 {
		goto aK
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+37)))
	if b6 != 0 {
		goto k
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+38)))
	if b7 == 0 {
		goto f
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ai != 0 {
		goto aL
	}
aM:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if b8 != 0 {
		goto aN
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(i))) = az
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = -1
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto g
aG:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bg << 2
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bh = b2
	goto aH
aI:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = int32(uint32(b3) >> 8)
	goto aJ
v:
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if b9 <= bk {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h + bk<<2
	goto f
aO:
	if 7 < uint32(t) {
		goto v
	}
	goto k
aK:
	y = *(*int32)(unsafe.Add(a, uint32(h)+24))
	L = 1
	b4 = y & L
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = int32(uint32(y) >> 16)
	bi = int32(uint32(y)>>2) & L
	*(*uint8)(unsafe.Add(a, uint32(e)+38)) = uint8(bi)
	bj = int32(uint32(y)>>(uint(L)%32)) & L
	*(*uint8)(unsafe.Add(a, uint32(e)+37)) = uint8(bj)
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b5 | y<<12&251658240
	if bj != 0 {
		goto aO
	}
	if bi&base.B2i32(uint32(t) < 8) != 0 {
		goto k
	}
	if uint32(t) < 7 {
		goto f
	}
	goto v
aL:
	if ai != 25542640 {
		goto aP
	}
aQ:
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	goto aM
aP:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto aQ
aN:
	if i == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto u
aD:
	if aj != 25542640 {
		goto aR
	}
aS:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	goto aE
aR:
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto aS
aF:
	if j == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto t
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bn
	goto b
aU:
	bx = 3
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bx
	*(*int32)(unsafe.Add(a, uint32(l2))) = bx
	goto b
an:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	u = Fn8862(m, 8479121, cd, l2)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ce {
		goto w
	}
	if u == 0 {
		goto x
	}
	cf = *(*int32)(unsafe.Add(a, uint32(u)+68))
	if cf != 0 {
		goto x
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(u)+57)))
	if cg != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	bn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bn {
		goto aT
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+32))
	al = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(al)+32))
	if ci != cj {
		goto aU
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = al + 4 + ck<<2
	cl = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cl
	goto ao
ap:
	am = v & 268435455
	bq = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if am < bq {
		goto aV
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = co + (am-bq)<<1
aW:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if w&64512 != 56320 {
		goto aX
	}
	if uint32(w) <= 57326 {
		goto aY
	}
	if uint32(w) <= 57342 {
		goto aZ
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	q = g + 6
	x = cr | cs<<16
	goto d
aV:
	cn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	g = cn + am<<1
	goto aW
aX:
	if w != 0 {
		goto a0
	}
	bs = g
a1:
	q = g
	x = (bs - g) >> 1
	goto d
a0:
	br = g
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = br + 2
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if cp != 0 {
		br = an
		goto a2
	}
	bs = an
	goto a1
aY:
	q = g + 2
	x = w & 1023
	goto d
aZ:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	q = g + 4
	x = cq | w<<16 + 537985024
	goto d
aq:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = ct + v<<2
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(bo))) = x
	goto at
av:
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>3)&8188)+uint32(_consts[95])))
	if int32(uint32(cv)>>(uint(N)%32))&1 != 0 {
		bv = N
		goto ax
	}
	goto aw
a3:
	ay = c
	goto i
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bz
	cy = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = c
	m.StepsLeft = b - 1
	Fn8594(m, d+204, cy, d+4, d, 3, d+8)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bA <= bz {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bA
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if k != 0 {
		goto a4
	}
a5:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = 0
	if base.B2i32(O == 25542640)|base.B2i32(O == bB)|base.B2i32(O == c+60) == bB {
		goto a6
	}
a7:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = 0
	if base.B2i32(at == bC)|base.B2i32(at == 25542640) == bC {
		goto a8
	}
a9:
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if au != 0 {
		goto ba
	}
bb:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bD != 0 {
		goto bc
	}
bd:
	if c != 25542640 {
		goto be
	}
bf:
	r = 0
	goto a
a4:
	as = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if as != 0 {
		goto bg
	}
bh:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if cz != 0 {
		goto bi
	}
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(k))) = aB
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = -1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto a5
bg:
	if as != 25542640 {
		goto bj
	}
bk:
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	goto bh
bj:
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
	goto bk
bi:
	if k == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto y
a6:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
	goto a9
ba:
	cA = *(*int32)(unsafe.Add(a, uint32(au)+64))
	*(*int32)(unsafe.Add(a, uint32(au)+64)) = cA - 1
	goto bb
bc:
	P = bD
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if bE != 0 {
		P = bE
		goto bl
	}
	cB = *(*int32)(unsafe.Add(a, uint32(P)+64))
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = cB - 1
	goto bd
be:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto bf
aa:
	av = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if av != 0 {
		goto bm
	}
bn:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if cC != 0 {
		goto bo
	}
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l))) = aC
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = -1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto ab
bm:
	if av != 25542640 {
		goto bp
	}
bq:
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	goto bn
bp:
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
	goto bq
bo:
	if l == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto z
ac:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	cD = *(*int32)(unsafe.Add(a, uint32(ax)+64))
	*(*int32)(unsafe.Add(a, uint32(ax)+64)) = cD - 1
	goto ah
ai:
	R = bH
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bI != 0 {
		R = bI
		goto br
	}
	cE = *(*int32)(unsafe.Add(a, uint32(R)+64))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = cE - 1
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto al
}
func Fn8918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	d := m.StepsLeft
	a := m.M
	var R, a3, A, g, at, S, c, k, q, G, au, a4, a5, av, aw, ax int32
	var a6, a7, a8, ay, T, j, az, U, aA, aB, a9, ba, bb, V, W, bc int32
	var bd, be, bf, s, t, aC, aD, l, aE, X, u, e, H, aF, h, bg int32
	var bh, aG, aH, bi, bj, bk, aI, Y, Z, aa, bl, ab, bm, bn, bo, aJ int32
	var ac, ad, ae, af, aK, I, J, aL, aM, ag, K, ah, L, b, n, i int32
	var bp, bq, aN, aO, br, bs, bt, aP, N, f, aQ, ai, bu, bv, aR, aS int32
	var bw, bx, by, aj, ak, bz, bA, bB, bC, o, r, aT, aU, v, w, x int32
	var O, B, al, P, bD, aV, am, an, ao, C, D, aW, aX, ap, E, aY int32
	var Q, bE, aZ, aq, ar, as, a0, y, z, F, bF, a1, bG, a2, p int32
	R = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if R < a3 {
		goto p
	}
	A = 0
	if base.B2i32(l0 == A)&base.B2i32(l1 != A)|(base.B2i32(l3 == A)&base.B2i32(l4 != A)|(base.B2i32(l1 < A)|base.B2i32(l4 < -1))) != 0 {
		p = 1
		goto a
	}
	if l0 != 0 {
		goto q
	}
	g = 0
r:
	if l4 == -1 {
		goto s
	}
	aD = base.I32_div_s(g-l0, int32(3))
	if l3 != 0 {
		goto t
	}
	l = 0
u:
	aE = (l - l3) >> 1
	if aD < aE {
		goto v
	}
	X = aE
w:
	if X < 3 {
		goto x
	}
	u = l3
	e = l0
	H = X
j:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aF = u + 2
	h = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if uint32(h) <= 127 {
		goto y
	}
	if uint32(h) <= 2047 {
		goto z
	}
	if uint32((h - -8192)&65535) <= 63487 {
		goto A
	}
	aI = H - 1
	if aI == 0 {
		I = u
		J = e
		goto B
	}
	if h&1024 != 0 {
		goto k
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if Y&64512 != 56320 {
		goto k
	}
	Z = 63
	aa = 128
	bl = Y&Z | aa
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(bl)
	ab = h<<10 + Y - 56613888
	bm = int32(uint32(ab)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bm)
	bn = int32(uint32(ab)>>6)&Z | aa
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bn)
	bo = int32(uint32(ab)>>12)&Z | aa
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bo)
	aJ = 4
	ad = e + aJ
	ae = aI
	af = u + aJ
C:
	aK = 1
	if aK < ae {
		u = af
		e = ad
		H = ae - aK
		goto j
	}
	I = af
	J = ad
B:
	aL = base.I32_div_s(g-J, int32(3))
	aM = (l - I) >> 1
	if aL < aM {
		goto D
	}
	ag = aM
E:
	if 3 <= ag {
		u = I
		e = J
		H = ag
		goto j
	}
	K = I
	ah = J
F:
	if uint32(K) < uint32(l) {
		goto G
	}
	aT = K
	aU = ah
H:
	v = aU
	w = aT
	x = R
d:
	if uint32(l) <= uint32(w) {
		y = v
		z = x
		goto b
	}
	O = w
	B = x
I:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	al = O + 2
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if uint32(P) <= 127 {
		am = B + 1
		goto g
	}
	if uint32(P) <= 2047 {
		am = B + 2
		goto g
	}
	if P&63488 != 55296 {
		am = B + 3
		goto g
	}
	if P&1024|base.B2i32(uint32(l) <= uint32(al)) != 0 {
		goto l
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if bD&64512 != 56320 {
		goto l
	}
	aV = 4
	an = B + aV
	ao = O + aV
J:
	if uint32(ao) < uint32(l) {
		O = ao
		B = an
		goto I
	}
	y = v
	z = an
b:
	F = y - l0 + z
	if l2 != 0 {
		goto K
	}
L:
	if F < 0 {
		goto M
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bF {
		goto N
	}
	if F < l1 {
		goto O
	}
	if l1 == F {
		goto P
	}
	a2 = 15
Q:
	p = a2
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = p
R:
	m.StepsLeft = d
	return
p:
	m.StepsLeft = d
	return
q:
	g = l0 + l1
	goto r
e:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aW == 0 {
		y = c
		z = D
		goto b
	}
	aX = aW
	ap = C
	E = D
S:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aY = ap + 2
	Q = aX & 65535
	if uint32(Q) <= 127 {
		aq = E + 1
		goto h
	}
	if uint32(Q) <= 2047 {
		aq = E + 2
		goto h
	}
	if Q&63488 != 55296 {
		aq = E + 3
		goto h
	}
	if Q&1024 != 0 {
		goto m
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	if bE&64512 != 56320 {
		goto m
	}
	aZ = 4
	ar = E + aZ
	as = ap + aZ
T:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if a0 != 0 {
		aX = a0
		ap = as
		E = ar
		goto S
	}
	y = c
	z = ar
	goto b
s:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if at == 0 {
		goto U
	}
	S = l3
	c = l0
	k = at
V:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	q = S + 2
	G = k & 65535
	if uint32(G) <= 127 {
		goto W
	}
	if uint32(G) <= 2047 {
		goto X
	}
	if uint32((k - -8192)&65535) <= 63487 {
		goto Y
	}
	if G&1024 != 0 {
		goto n
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if ay&64512 != 56320 {
		goto n
	}
	T = S + 4
	j = G<<10 + ay - 56613888
	if uint32(j-1114112) < 4293910528 {
		goto Z
	}
	if uint32(j) < 65536 {
		goto aa
	}
	az = 4
ab:
	U = az
ac:
	if g-c < U {
		C = T
		D = U
		goto e
	}
	if uint32(j) <= 65535 {
		goto ad
	}
	V = 63
	W = 128
	bc = j&V | W
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bc)
	bd = int32(uint32(j)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bd)
	be = int32(uint32(j)>>6)&V | W
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(be)
	bf = int32(uint32(j)>>12)&V | W
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bf)
	s = T
	t = c + 4
f:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aC != 0 {
		S = s
		c = t
		k = aC
		goto V
	}
	y = t
	z = 0
	goto b
U:
	y = l0
	z = R
	goto b
W:
	if !(uint32(g) <= uint32(c)) {
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(k)
		s = q
		t = c + 1
		goto f
	}
	C = q
	D = 1
	goto e
X:
	au = 2
	if g-c < au {
		C = q
		D = au
		goto e
	}
	a4 = k&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(a4)
	a5 = int32(uint32(k)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a5)
	s = q
	t = c + 2
	goto f
Y:
	av = 3
	if g-c < av {
		C = q
		D = av
		goto e
	}
	aw = 63
	ax = 128
	a6 = k&aw | ax
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(a6)
	a7 = int32(uint32(k)>>6)&aw | ax
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(a7)
	a8 = int32(uint32(k&61440)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a8)
	s = q
	t = c + 3
	goto f
n:
	p = 10
	goto a
Z:
	U = 0
	goto ac
aa:
	az = 3
	goto ab
ad:
	aA = 63
	aB = 128
	a9 = j&aA | aB
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(a9)
	ba = int32(uint32(j)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ba)
	bb = int32(uint32(j)>>6)&aA | aB
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bb)
	s = T
	t = c + 3
	goto f
t:
	l = l3 + l4<<1
	goto u
v:
	X = aD
	goto w
x:
	K = l3
	ah = l0
	goto F
i:
	ad = ac
	ae = H
	af = aF
	goto C
y:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(h)
	ac = e + 1
	goto i
z:
	bg = h&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bg)
	bh = int32(uint32(h)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bh)
	ac = e + 2
	goto i
A:
	aG = 63
	aH = 128
	bi = h&aG | aH
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bi)
	bj = int32(uint32(h)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bj)
	bk = int32(uint32(h)>>6)&aG | aH
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bk)
	ac = e + 3
	goto i
k:
	p = 10
	goto a
D:
	ag = aL
	goto E
G:
	L = K
	b = ah
ae:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	n = L + 2
	i = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if uint32(i) <= 127 {
		goto af
	}
	if uint32(i) <= 2047 {
		goto ag
	}
	if uint32((i - -8192)&65535) <= 63487 {
		goto ah
	}
	if i&1024|base.B2i32(uint32(l) <= uint32(n)) != 0 {
		goto o
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if aP&64512 != 56320 {
		goto o
	}
	N = L + 4
	f = i<<10 + aP - 56613888
	if uint32(f-1114112) < 4293910528 {
		goto ai
	}
	if uint32(f) < 65536 {
		goto aj
	}
	aQ = 4
ak:
	ai = aQ
al:
	if g-b < ai {
		goto am
	}
	if uint32(f) <= 2047 {
		goto an
	}
	if uint32(f) <= 65535 {
		goto ao
	}
	aj = 63
	ak = 128
	bz = f&aj | ak
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bz)
	bA = int32(uint32(f)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bA)
	bB = int32(uint32(f)>>6)&aj | ak
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bB)
	bC = int32(uint32(f)>>12)&aj | ak
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bC)
	o = N
	r = b + 4
c:
	if uint32(o) < uint32(l) {
		L = o
		b = r
		goto ae
	}
	aT = o
	aU = r
	goto H
af:
	if !(uint32(g) <= uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(i)
		o = n
		r = b + 1
		goto c
	}
	v = b
	w = n
	x = 1
	goto d
ag:
	if !(g-b < 2) {
		bp = i&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bp)
		bq = int32(uint32(i)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bq)
		o = n
		r = b + 2
		goto c
	}
	v = b
	w = n
	x = 2
	goto d
ah:
	if !(g-b < 3) {
		aN = 63
		aO = 128
		br = i&aN | aO
		*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(br)
		bs = int32(uint32(i)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bs)
		bt = int32(uint32(i)>>6)&aN | aO
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bt)
		o = n
		r = b + 3
		goto c
	}
	v = b
	w = n
	x = 3
	goto d
o:
	p = 10
	goto a
ai:
	ai = 0
	goto al
aj:
	aQ = 3
	goto ak
am:
	v = b
	w = N
	x = ai
	goto d
an:
	bu = f&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bu)
	bv = int32(uint32(f)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bv)
	o = N
	r = b + 2
	goto c
ao:
	aR = 63
	aS = 128
	bw = f&aR | aS
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bw)
	bx = int32(uint32(f)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bx)
	by = int32(uint32(f)>>6)&aR | aS
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(by)
	o = N
	r = b + 3
	goto c
g:
	an = am
	ao = al
	goto J
l:
	p = 10
	goto a
h:
	ar = aq
	as = aY
	goto T
m:
	p = 10
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	goto L
M:
	m.StepsLeft = d
	return
N:
	m.StepsLeft = d
	return
O:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+F))) = uint8(a1)
	bG = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bG == -124 {
		p = a1
		goto a
	}
	goto R
P:
	a2 = -124
	goto Q
}
func Fn9197(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, B, d, C, D, a4, j, E, e, F, G, a5, k, l, H, n int32
	var o, a6, I, a7, J, a8, K, a9, L, N, i, O, P, ba, bb, Q int32
	var bc, R, bd, S, p, be, bf, q, bg, bh, r, bi, bj, s, bk, bl int32
	var t, bm, bn, u, bo, bp, bq, br, T, bs, U, bt, V, bu, bv, W int32
	var bw, X, bx, Y, by, bz, Z, bA, aa, bB, ab, bC, bD, ac, bE, ad int32
	var bF, ae, bG, bH, af, bI, ag, bJ, ah, bK, bL, ai, bM, aj, bN, ak int32
	var bO, bP, al, bQ, am, bR, an, bS, bT, ao, bU, ap, bV, aq, bW, bX int32
	var ar, bY, as, bZ, at, b0, b1, au, b2, av, b3, aw, b4, b5, ax, b6 int32
	var ay, b7, az, b8, b9, aA, ca, aB, cb, aC, cc, cd, aD, ce, aE, cf int32
	var aF, cg, ch, aG, ci, aH, cj, aI, ck, cl, aJ, cm, aK, cn, aL, co int32
	var cp, aM, cq, aN, cr, aO, cs, ct, aP, cu, aQ, cv, aR, cw, cx, aS int32
	var cy, aT, cz, aU, cA, cB, aV, cC, aW, cD, aX, cE, f, v, aY, w int32
	var aZ, cF, g, x, a0, y, a1, cG, h, z, a2, A, a3 int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25867452
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if B == 0 {
		goto a
	}
	d = -1
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 12
	D = *(*int32)(unsafe.Add(a, uint32(B)))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	j = d*C + C
	E = d
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = E + 1
	if a4 <= e {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(D)))
	G = j + 12
	a5 = *(*int32)(unsafe.Add(a, uint32(F+j)))
	if a5 < 0 {
		j = G
		E = e
		goto B
	}
	k = *(*int32)(unsafe.Add(a, uint32(G+F-8)))
	if k == 0 {
		d = e
		goto c
	}
	l = k - 4
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H != 0 {
		goto D
	}
E:
	if l == 25542640 {
		d = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	d = e
	goto c
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if p != 0 {
		goto F
	}
G:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if q != 0 {
		goto H
	}
I:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if r != 0 {
		goto J
	}
K:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	if s != 0 {
		goto L
	}
M:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+1384))
	if t != 0 {
		goto N
	}
O:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+1388))
	if u != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+1312)) = 25837860
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1316)))
	if bq&4 == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	T = br - 4
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	U = bs - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	V = bt - 4
	if V == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+1248)) = 25837860
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1252)))
	if bu&4 == 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+1264))
	W = bv - 4
	bw = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bw - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+1264))
	Y = bx - 4
	if Y == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+1180)) = 25837860
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1184)))
	if by&4 == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+1196))
	Z = bz - 4
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bA - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+1196))
	ab = bB - 4
	if ab == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+1116)) = 25837860
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1120)))
	if bC&4 == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+1132))
	ac = bD - 4
	bE = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bE - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+1132))
	ae = bF - 4
	if ae == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+1048)) = 25837860
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1052)))
	if bG&4 == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	af = bH - 4
	bI = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bI - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if ag != 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	ah = bJ - 4
	if ah == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+984)) = 25837860
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+988)))
	if bK&4 == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	ai = bL - 4
	bM = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bM - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	ak = bN - 4
	if ak == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+916)) = 25837860
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+920)))
	if bO&4 == 0 {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	al = bP - 4
	bQ = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bQ - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	an = bR - 4
	if an == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+852)) = 25837860
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+856)))
	if bS&4 == 0 {
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+868))
	ao = bT - 4
	bU = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bU - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	if ap != 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+868))
	aq = bV - 4
	if aq == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+784)) = 25837860
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+788)))
	if bW&4 == 0 {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+800))
	ar = bX - 4
	bY = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bY - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+800))
	at = bZ - 4
	if at == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+720)) = 25837860
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+724)))
	if b0&4 == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	au = b1 - 4
	b2 = *(*int32)(unsafe.Add(a, uint32(au)))
	av = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	aw = b3 - 4
	if aw == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+652)) = 25837860
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+656)))
	if b4&4 == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	ax = b5 - 4
	b6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	az = b7 - 4
	if az == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+588)) = 25837860
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+592)))
	if b8&4 == 0 {
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	aA = b9 - 4
	ca = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = ca - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	aC = cb - 4
	if aC == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = 25837860
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+524)))
	if cc&4 == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	aD = cd - 4
	ce = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = ce - 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	if aE != 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	aF = cf - 4
	if aF == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+456)) = 25837860
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+460)))
	if cg&4 == 0 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	aG = ch - 4
	ci = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = ci - 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	if aH != 0 {
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	aI = cj - 4
	if aI == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 25837860
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+392)))
	if ck&4 == 0 {
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	aJ = cl - 4
	cm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = cm - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aK != 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	aL = cn - 4
	if aL == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = 25837860
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+328)))
	if co&4 == 0 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	aM = cp - 4
	cq = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = cq - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto s
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	aO = cr - 4
	if aO == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 25837860
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
	if cs&4 == 0 {
		goto t
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	aP = ct - 4
	cu = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cu - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ != 0 {
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	aR = cv - 4
	if aR == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 25837860
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	if cw&4 == 0 {
		goto u
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	aS = cx - 4
	cy = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cy - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT != 0 {
		goto u
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	aU = cz - 4
	if aU == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 25837860
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+132)))
	if cA&4 == 0 {
		goto v
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aV = cB - 4
	cC = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cC - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	if aW != 0 {
		goto v
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aX = cD - 4
	if aX == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 25543456
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if cE != 2 {
		goto w
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if f == 0 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aY = 0
	if base.B2i32(v == aY)|base.B2i32(v == 25542640) == aY {
		goto R
	}
S:
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aZ = 0
	if base.B2i32(w == aZ)|base.B2i32(w == 25542640) == aZ {
		goto T
	}
U:
	if f == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if cF != 2 {
		goto x
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if g == 0 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = 0
	if base.B2i32(x == a0)|base.B2i32(x == 25542640) == a0 {
		goto V
	}
W:
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a1 = 0
	if base.B2i32(y == a1)|base.B2i32(y == 25542640) == a1 {
		goto X
	}
Y:
	if g == 25542640 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cG != 2 {
		goto y
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a2 = 0
	if base.B2i32(z == a2)|base.B2i32(z == 25542640) == a2 {
		goto Z
	}
aa:
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a3 = 0
	if base.B2i32(A == a3)|base.B2i32(A == 25542640) == a3 {
		goto ab
	}
ac:
	if h == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
y:
	m.StepsLeft = b
	return l0
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25837860
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = P
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ba&4 == P {
		goto z
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q = bb - 4
	bc = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = bc - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	S = bd - 4
	if S == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
z:
	if c == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	goto ad
C:
	i = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if i == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O != 0 {
		goto ae
	}
af:
	if i == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	n = H << 6
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = n + k
	*(*int32)(unsafe.Add(a, uint32(o+-64))) = 25837860
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(o-60))))
	if a6&4 == 0 {
		goto A
	}
	I = o - 48
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	J = a7 - 4
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	K = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	L = a9 - 4
	if L == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
A:
	N = n + -64
	if N != 0 {
		n = N
		goto ag
	}
	goto E
ae:
	m.StepsLeft = b - 1
	Fn8591(m, O)
	a = m.M
	b = m.StepsLeft
	goto af
F:
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	m.StepsLeft = b - 1
	m.T0[bf].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	m.StepsLeft = b - 1
	m.T0[bh].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	m.StepsLeft = b - 1
	m.T0[bl].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	m.StepsLeft = b - 1
	m.T0[bn].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	m.StepsLeft = b - 1
	m.T0[bp].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto U
V:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto W
X:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto ac
}
func Fn9313(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bq, d, e, ab, br, r, ac, bs, z, A, bt, k, B, ad, C, ae int32
	var bu, bv, af, bw, s, ag, bx, D, E, by, l, F, ah, G, ai, bz int32
	var bA, aj, bB, t, ak, bC, H, I, bD, n, J, al, K, am, bE, g int32
	var h, an, L, ao, c, bF, ap, bG, aq, bH, ar, bI, as, bJ, at, bK int32
	var au, bL, av, bM, aw, bN, ax, bO, ay, bP, az, bQ, aA, bR, aB, bS int32
	var aC, bT, aD, bU, aE, bV, aF, bW, aG, bX, aH, bY, aI, bZ, aJ, b0 int32
	var aK, b1, aL, b2, aM, b3, aN, b4, aO, b5, aP, b6, aQ, b7, aR, b8 int32
	var aS, b9, aT, ca, aU, cb, aV, cc, aW, cd, aX, N, ce, o, O, aY int32
	var P, aZ, a0, cf, cg, p, Q, a1, R, a2, u, ch, ci, q, S, a3 int32
	var T, a4, cj, ck, cl, cm, cn, i, co, a5, a6, U, a7, a8, V, a9 int32
	var ba, W, bb, f, j, v, bc, bd, be, X, bf, bg, Y, w, bh, Z int32
	var x, y, aa, bi, bj, bk, bl, bm, bn, bo, bp int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca
	_, _, _ = cb, cc, cd
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1932)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(l0)+1928)) = 25543456
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+1864)) = uint16(d)
	e = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+1860)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+1800)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+1796)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+1736)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+1732)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+1672)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+1668)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+1608)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+1604)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+1544)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+1540)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+1480)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+1476)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+1416)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+1412)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+1352)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+1348)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+1288)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+1284)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+1224)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+1220)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+1160)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+1156)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+1096)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+1092)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+1032)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+1028)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+968)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+964)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+904)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+900)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+840)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+776)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+772)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+712)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+708)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+648)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+584)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+520)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+456)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+392)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+328)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+264)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+200)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+136)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+72)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25871480
	ab = l0 + 1928
	br = m.G0
	r = br - 32
	m.G0 = r
	ac = *(*int32)(unsafe.Add(a, _consts[93]))
	if ac == 0 {
		goto j
	}
	z = ac
k:
	if ab == z {
		goto l
	}
	A = l0 + 1932
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bt != 2 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	if k == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ad = 0
	if base.B2i32(B == ad)|base.B2i32(B == 25542640) == ad {
		goto m
	}
n:
	C = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ae = 0
	if base.B2i32(C == ae)|base.B2i32(C == 25542640) == ae {
		goto o
	}
p:
	if k == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
c:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bu)
	m.StepsLeft = b - 1
	Fn8478(m, A, z+4)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = r + 32
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1968)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(l0)+1964)) = 25543456
	af = l0 + 1964
	bw = m.G0
	s = bw - 32
	m.G0 = s
	ag = *(*int32)(unsafe.Add(a, _consts[93]))
	if ag == 0 {
		goto q
	}
	D = ag
r:
	if af == D {
		goto s
	}
	E = l0 + 1968
	by = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if by != 2 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(af)+28))
	if l == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ah = 0
	if base.B2i32(F == ah)|base.B2i32(F == 25542640) == ah {
		goto t
	}
u:
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ai = 0
	if base.B2i32(G == ai)|base.B2i32(G == 25542640) == ai {
		goto v
	}
w:
	if l == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
d:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bz)
	m.StepsLeft = b - 1
	Fn8478(m, E, D+4)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = s + 32
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2004)) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(l0)+2000)) = 25543456
	aj = l0 + 2000
	bB = m.G0
	t = bB - 32
	m.G0 = t
	ak = *(*int32)(unsafe.Add(a, _consts[93]))
	if ak == 0 {
		goto x
	}
	H = ak
y:
	if aj == H {
		goto z
	}
	I = l0 + 2004
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bD != 2 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	if n == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	al = 0
	if base.B2i32(J == al)|base.B2i32(J == 25542640) == al {
		goto A
	}
B:
	K = *(*int32)(unsafe.Add(a, uint32(n)+4))
	am = 0
	if base.B2i32(K == am)|base.B2i32(K == 25542640) == am {
		goto C
	}
D:
	if n == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
e:
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bE)
	m.StepsLeft = b - 1
	Fn8478(m, I, H+4)
	a = m.M
	b = m.StepsLeft
z:
	m.G0 = t + 32
	*(*int64)(unsafe.Add(a, uint32(l0)+2426)) = 0
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+2364)) = uint16(g)
	h = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+2360)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2300)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2296)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2236)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2232)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2172)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2168)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2108)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2104)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+2044)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2040)) = h
	an = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2036)) = an
	*(*uint8)(unsafe.Add(a, uint32(l0)+2434)) = uint8(an)
	if l0 != l1 {
		goto E
	}
F:
	m.StepsLeft = b
	return l0
j:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = 0
	m.StepsLeft = b - 1
	bs = Fn8475(m, r+28)
	a = m.M
	b = m.StepsLeft
	z = bs
	goto k
m:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = 0
	m.StepsLeft = b - 1
	bx = Fn8475(m, s+28)
	a = m.M
	b = m.StepsLeft
	D = bx
	goto r
t:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto u
v:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = 0
	m.StepsLeft = b - 1
	bC = Fn8475(m, t+28)
	a = m.M
	b = m.StepsLeft
	H = bC
	goto y
A:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	L = l0 + 1968
	ao = 4
	c = 1
	m.StepsLeft = b - 1
	bF = Fn8750(m, l0+ao, l1+ao, c)
	a = m.M
	b = m.StepsLeft
	ap = 68
	m.StepsLeft = b - 1
	bG = Fn8750(m, l0+ap, l1+ap, c)
	a = m.M
	b = m.StepsLeft
	aq = 132
	m.StepsLeft = b - 1
	bH = Fn8750(m, l0+aq, l1+aq, c)
	a = m.M
	b = m.StepsLeft
	ar = 196
	m.StepsLeft = b - 1
	bI = Fn8750(m, l0+ar, l1+ar, c)
	a = m.M
	b = m.StepsLeft
	as = 260
	m.StepsLeft = b - 1
	bJ = Fn8750(m, l0+as, l1+as, c)
	a = m.M
	b = m.StepsLeft
	at = 324
	m.StepsLeft = b - 1
	bK = Fn8750(m, l0+at, l1+at, c)
	a = m.M
	b = m.StepsLeft
	au = 388
	m.StepsLeft = b - 1
	bL = Fn8750(m, l0+au, l1+au, c)
	a = m.M
	b = m.StepsLeft
	av = 452
	m.StepsLeft = b - 1
	bM = Fn8750(m, l0+av, l1+av, c)
	a = m.M
	b = m.StepsLeft
	aw = 516
	m.StepsLeft = b - 1
	bN = Fn8750(m, l0+aw, l1+aw, c)
	a = m.M
	b = m.StepsLeft
	ax = 580
	m.StepsLeft = b - 1
	bO = Fn8750(m, l0+ax, l1+ax, c)
	a = m.M
	b = m.StepsLeft
	ay = 644
	m.StepsLeft = b - 1
	bP = Fn8750(m, l0+ay, l1+ay, c)
	a = m.M
	b = m.StepsLeft
	az = 708
	m.StepsLeft = b - 1
	bQ = Fn8750(m, l0+az, l1+az, c)
	a = m.M
	b = m.StepsLeft
	aA = 772
	m.StepsLeft = b - 1
	bR = Fn8750(m, l0+aA, l1+aA, c)
	a = m.M
	b = m.StepsLeft
	aB = 836
	m.StepsLeft = b - 1
	bS = Fn8750(m, l0+aB, l1+aB, c)
	a = m.M
	b = m.StepsLeft
	aC = 900
	m.StepsLeft = b - 1
	bT = Fn8750(m, l0+aC, l1+aC, c)
	a = m.M
	b = m.StepsLeft
	aD = 964
	m.StepsLeft = b - 1
	bU = Fn8750(m, l0+aD, l1+aD, c)
	a = m.M
	b = m.StepsLeft
	aE = 1028
	m.StepsLeft = b - 1
	bV = Fn8750(m, l0+aE, l1+aE, c)
	a = m.M
	b = m.StepsLeft
	aF = 1092
	m.StepsLeft = b - 1
	bW = Fn8750(m, l0+aF, l1+aF, c)
	a = m.M
	b = m.StepsLeft
	aG = 1156
	m.StepsLeft = b - 1
	bX = Fn8750(m, l0+aG, l1+aG, c)
	a = m.M
	b = m.StepsLeft
	aH = 1220
	m.StepsLeft = b - 1
	bY = Fn8750(m, l0+aH, l1+aH, c)
	a = m.M
	b = m.StepsLeft
	aI = 1284
	m.StepsLeft = b - 1
	bZ = Fn8750(m, l0+aI, l1+aI, c)
	a = m.M
	b = m.StepsLeft
	aJ = 1348
	m.StepsLeft = b - 1
	b0 = Fn8750(m, l0+aJ, l1+aJ, c)
	a = m.M
	b = m.StepsLeft
	aK = 1412
	m.StepsLeft = b - 1
	b1 = Fn8750(m, l0+aK, l1+aK, c)
	a = m.M
	b = m.StepsLeft
	aL = 1476
	m.StepsLeft = b - 1
	b2 = Fn8750(m, l0+aL, l1+aL, c)
	a = m.M
	b = m.StepsLeft
	aM = 1540
	m.StepsLeft = b - 1
	b3 = Fn8750(m, l0+aM, l1+aM, c)
	a = m.M
	b = m.StepsLeft
	aN = 1604
	m.StepsLeft = b - 1
	b4 = Fn8750(m, l0+aN, l1+aN, c)
	a = m.M
	b = m.StepsLeft
	aO = 1668
	m.StepsLeft = b - 1
	b5 = Fn8750(m, l0+aO, l1+aO, c)
	a = m.M
	b = m.StepsLeft
	aP = 1732
	m.StepsLeft = b - 1
	b6 = Fn8750(m, l0+aP, l1+aP, c)
	a = m.M
	b = m.StepsLeft
	aQ = 1796
	m.StepsLeft = b - 1
	b7 = Fn8750(m, l0+aQ, l1+aQ, c)
	a = m.M
	b = m.StepsLeft
	aR = 2040
	m.StepsLeft = b - 1
	b8 = Fn8750(m, l0+aR, l1+aR, c)
	a = m.M
	b = m.StepsLeft
	aS = 2232
	m.StepsLeft = b - 1
	b9 = Fn8750(m, l0+aS, l1+aS, c)
	a = m.M
	b = m.StepsLeft
	aT = 2104
	m.StepsLeft = b - 1
	ca = Fn8750(m, l0+aT, l1+aT, c)
	a = m.M
	b = m.StepsLeft
	aU = 2296
	m.StepsLeft = b - 1
	cb = Fn8750(m, l0+aU, l1+aU, c)
	a = m.M
	b = m.StepsLeft
	aV = 2168
	m.StepsLeft = b - 1
	cc = Fn8750(m, l0+aV, l1+aV, c)
	a = m.M
	b = m.StepsLeft
	aW = 2360
	m.StepsLeft = b - 1
	cd = Fn8750(m, l0+aW, l1+aW, c)
	a = m.M
	b = m.StepsLeft
	aX = 1932
	N = l0 + aX
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ce != 2 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+1956))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aY = 0
	if base.B2i32(O == aY)|base.B2i32(O == 25542640) == aY {
		goto G
	}
H:
	P = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aZ = 0
	if base.B2i32(P == aZ)|base.B2i32(P == 25542640) == aZ {
		goto I
	}
J:
	if o == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
f:
	a0 = l0 + 2004
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(cf)
	m.StepsLeft = b - 1
	Fn8478(m, N, l1+aX)
	a = m.M
	b = m.StepsLeft
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cg != 2 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+1992))
	if p == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a1 = 0
	if base.B2i32(Q == a1)|base.B2i32(Q == 25542640) == a1 {
		goto K
	}
L:
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a2 = 0
	if base.B2i32(R == a2)|base.B2i32(R == 25542640) == a2 {
		goto M
	}
N:
	if p == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
g:
	u = l0 + 2426
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ch)
	m.StepsLeft = b - 1
	Fn8478(m, L, l1+1968)
	a = m.M
	b = m.StepsLeft
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if ci != 2 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2028))
	if q == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a3 = 0
	if base.B2i32(S == a3)|base.B2i32(S == 25542640) == a3 {
		goto O
	}
P:
	T = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a4 = 0
	if base.B2i32(T == a4)|base.B2i32(T == 25542640) == a4 {
		goto Q
	}
R:
	if q == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
h:
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2004)) = uint8(cj)
	m.StepsLeft = b - 1
	Fn8478(m, a0, l1+2004)
	a = m.M
	b = m.StepsLeft
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2424)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2424)) = uint8(ck)
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2425)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2425)) = uint8(cl)
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+1924))
	*(*int32)(unsafe.Add(a, uint32(l0)+1924)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+2036))
	*(*int32)(unsafe.Add(a, uint32(l0)+2036)) = cn
	i = l1 + 2426
	if (i^u)&3 != 0 {
		goto S
	}
	if i&3 == 0 {
		f = i
		j = u
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(a5)
	if a5 == 0 {
		goto a
	}
	bm = 2427
	a6 = l0 + bm
	U = l1 + bm
	if U&3 == 0 {
		goto T
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(a7)
	if a7 == 0 {
		goto a
	}
	bn = 2428
	a8 = l0 + bn
	V = l1 + bn
	if V&3 == 0 {
		goto U
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(a9)
	if a9 == 0 {
		goto a
	}
	bo = 2429
	ba = l0 + bo
	W = l1 + bo
	if W&3 == 0 {
		goto V
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(bb)
	if bb == 0 {
		goto a
	}
	bp = 2430
	f = l1 + bp
	j = l0 + bp
b:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	bc = -2139062144
	if (16843008-v|v)&bc != bc {
		Z = f
		x = v
		y = j
		goto i
	}
	bd = f
	be = v
	X = j
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = be
	bf = 4
	bg = X + bf
	Y = bd + bf
	w = *(*int32)(unsafe.Add(a, uint32(Y)))
	bh = -2139062144
	if (16843008-w|w)&bh == bh {
		bd = Y
		be = w
		X = bg
		goto W
	}
	Z = Y
	x = w
	y = bg
i:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(x)
	if x&255 == 0 {
		goto a
	}
	aa = Z + 1
	bi = y
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = 1
	bk = bi + bj
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(bl)
	if bl != 0 {
		aa = aa + bj
		bi = bk
		goto X
	}
a:
	goto F
G:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	Z = i
	x = co
	y = u
	goto i
T:
	f = U
	j = a6
	goto b
U:
	f = V
	j = a8
	goto b
V:
	f = W
	j = ba
	goto b
}
func Fn9760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bT, c, aa, bU, ab, aG, aH, bV, bW, bX, aI, aJ, u, aK, ac, aL int32
	var bY, ad, bZ, ae, A, j, aM, b0, aN, aO, e, aP, af, aQ, B, ag int32
	var aR, ah, b1, b2, b3, ai, b4, C, D, aS, b5, E, aT, aU, aj, b6 int32
	var F, G, aV, H, aW, b7, aX, aY, aZ, a0, h, a1, b8, a2, a3, f int32
	var a4, a5, a6, I, ak, a7, al, b9, ca, cb, am, cc, J, K, a8, cd int32
	var L, a9, ba, an, ce, N, O, bb, P, bc, o, cf, cg, ch, bd, be int32
	var bf, i, bg, ci, bh, bi, cj, ck, cl, bj, v, bk, ao, bl, cm, ap int32
	var cn, aq, Q, k, bm, co, bn, bo, p, l, d, bp, bq, R, ar, br int32
	var as, cp, cq, cr, at, cs, S, T, bs, ct, U, bt, bu, au, cu, V int32
	var W, bv, X, bw, cv, bx, cw, by, bz, g, cx, av, w, cy, bA, x int32
	var bB, q, cz, cA, aw, cB, cC, cD, cE, bC, cF, bD, cG, r, cH, cI int32
	var bE, ax, cJ, Y, ay, cK, bF, cL, Z, n, cM, cN, az, cO, cP, cQ int32
	var cR, bG, cS, bH, cT, y, cU, aA, aB, aC, aD, cV, cW, bI, cX, aE int32
	var bJ, cY, bK, cZ, bL, c0, c1, bM, bN, bO, bP, s, c2, c3, bQ, c4 int32
	var bR, c5, bS, t, c6, z, c7, aF int32
	_, _, _, _, _ = b6, ce, cu, c6, c7
	bT = m.G0
	c = bT - 368
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ab != 0 {
		goto r
	}
	aG = l0 + 84
s:
	aH = aa + aG + l1
	if l2 == 0 {
		goto t
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bW == 39 {
		goto u
	}
	aF = 0
k:
	m.G0 = c + 368
	m.StepsLeft = b
	return aF
r:
	aG = bU
	goto s
e:
	m.StepsLeft = b - 1
	c7 = Fn8674(m, c+216)
	a = m.M
	b = m.StepsLeft
	aF = z
	goto k
a:
	bp = c - -64
	m.StepsLeft = b - 1
	Fn9757(m, bp, l3, 1, l, l4)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bq == 0 {
		goto v
	}
	as = bq
w:
	cp = *(*int32)(unsafe.Add(a, uint32(as)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	m.StepsLeft = b - 1
	cr = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, as, d)
	a = m.M
	b = m.StepsLeft
	bw = cr
x:
	if bw == 0 {
		goto y
	}
	cv = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if l2 == 1 {
		goto z
	}
	bx = 2360
A:
	cw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cw {
		goto B
	}
	by = bx
C:
	bz = 0
	m.StepsLeft = b - 1
	g = Fn8750(m, c, l3+by, bz)
	a = m.M
	b = m.StepsLeft
	cx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	av = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if av < bz {
		goto D
	}
	w = av >> 5
E:
	switch w {
	case 0:
		s = w
		goto l
	case 1:
		goto F
	default:
	}
	Z = 0
	n = w - Z
	cM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Z < cM {
		y = n
		goto g
	}
	if l1 != 0 {
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	az = cN - n
	if az < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = az
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = cO + n
	y = az
g:
	if n <= 0 {
		goto n
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cU {
		goto n
	}
	aA = 0
	aB = Z
	aC = y << 1
	aD = y
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cW != 0 {
		goto H
	}
	bI = l0 + 4
I:
	cX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if aE < 0 {
		goto J
	}
	bJ = aE >> 5
K:
	if uint32(aB) < uint32(bJ) {
		goto L
	}
	bL = 65535
M:
	*(*uint16)(unsafe.Add(a, uint32(bI+aC))) = uint16(bL)
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c1 != 0 {
		goto N
	}
	bM = l0 + 84
O:
	*(*uint8)(unsafe.Add(a, uint32(bM+aD))) = uint8(Z)
	bN = 2
	bO = 1
	bP = aB + bO
	if w != bP {
		aA = aA + bN
		aB = bP
		aC = aC + bN
		aD = aD + bO
		goto G
	}
n:
	s = n
l:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if c2&4 == 0 {
		t = s
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bQ = c3 - 4
	c4 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = c4 - 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	if bR != 0 {
		t = s
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bS = c5 - 4
	if bS == 25542640 {
		t = s
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
	t = s
f:
	m.StepsLeft = b - 1
	c6 = Fn8674(m, c - -64)
	a = m.M
	b = m.StepsLeft
	z = t
	goto e
P:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cl != 0 {
		goto Q
	}
	bj = aX
R:
	v = cj<<1 + bj
	bk = 1
	ao = l1 - bk
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(v+ao<<(uint(bk)%32)))))
	if base.B2i32(bl&64512 != 56320)|base.B2i32(l1 < 2) == 0 {
		goto S
	}
	aq = bl
	Q = ao
T:
	k = aq & 65535
	if aq&63488 != 55296 {
		p = k
		goto b
	}
	if k&1024 == 0 {
		goto U
	}
	if Q <= 0 {
		p = k
		goto b
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(v+Q<<1-2))))
	if bo&64512 != 55296 {
		p = k
		goto b
	}
	p = k + bo<<10 - 56613888
b:
	l = l2
	d = p
	goto a
V:
	o = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ch != 0 {
		goto W
	}
	bd = aI
X:
	be = cf<<1 + bd
	bf = be + l1<<1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if i&63488 != 55296 {
		l = o
		d = i
		goto a
	}
	if i&1024 == 0 {
		goto Y
	}
	if l1 <= 0 {
		l = o
		d = i
		goto a
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bf-2))))
	if bi&64512 != 55296 {
		l = o
		d = i
		goto a
	}
	l = o
	d = i + bi<<10 - 56613888
	goto a
u:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = l0 + 4
	if ab != 0 {
		goto Z
	}
	aY = aX
aa:
	aZ = aa<<1 + aY
	a0 = aZ + l1<<1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	if h&63488 != 55296 {
		f = h
		goto c
	}
	if h&1024 == 0 {
		goto ab
	}
	if l1 <= 0 {
		f = h
		goto c
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a0-2))))
	if a3&64512 != 55296 {
		f = h
		goto c
	}
	f = h + a3<<10 - 56613888
c:
	a4 = c + 216
	a5 = 0
	m.StepsLeft = b - 1
	Fn9757(m, a4, l3, a5, l2, l4)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if a6 == a5 {
		goto ac
	}
	al = a6
ad:
	b9 = *(*int32)(unsafe.Add(a, uint32(al)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	m.StepsLeft = b - 1
	cb = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, al, f)
	a = m.M
	b = m.StepsLeft
	bc = cb
ae:
	if bc != 0 {
		goto P
	}
	z = 0
	goto e
af:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = l0 + 4
	if ab != 0 {
		goto ag
	}
	aJ = aI
ah:
	u = aa<<1 + aJ
	aK = 1
	ac = l1 - aK
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(u+ac<<(uint(aK)%32)))))
	if base.B2i32(aL&64512 != 56320)|base.B2i32(l1 < 2) == 0 {
		goto ai
	}
	ae = aL
	A = ac
aj:
	j = ae & 65535
	if ae&63488 != 55296 {
		e = j
		goto d
	}
	if j&1024 == 0 {
		goto ak
	}
	if A <= 0 {
		e = j
		goto d
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(u+A<<1-2))))
	if aO&64512 != 55296 {
		e = j
		goto d
	}
	e = j + aO<<10 - 56613888
d:
	aP = c + 216
	af = 0
	m.StepsLeft = b - 1
	Fn9757(m, aP, l3, af, af, l4)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if aQ == af {
		goto al
	}
	ah = aQ
am:
	b1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	m.StepsLeft = b - 1
	b3 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, ah, e)
	a = m.M
	b = m.StepsLeft
	aW = b3
an:
	if aW != 0 {
		goto V
	}
	z = 0
	goto e
t:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aH-1))))
	if bV == 39 {
		goto af
	}
	aF = 0
	goto k
ag:
	aJ = bX
	goto ah
ai:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(u+l1<<1-4))))
	if bY&64512 == 55296 {
		goto ao
	}
	ad = ac
ap:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(u+ad<<1))))
	ae = bZ
	A = ad
	goto aj
ao:
	ad = l1 - 2
	goto ap
ak:
	aM = A + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if aM == b0 {
		e = j
		goto d
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(u+aM<<1))))
	if aN&64512 != 56320 {
		e = j
		goto d
	}
	e = j<<10 + aN - 56613888
	goto d
aq:
	if 1114111 < e {
		goto ar
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if e < b4 {
		H = 0
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = C - 1
	aS = 2
	if base.B2i32(C == aS)|base.B2i32(C < aS) != 0 {
		H = D
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ai+C<<2-8)))
	if b5 <= e {
		H = D
		goto h
	}
	E = int32(uint32(D) >> 1)
	aT = 0
	aU = D
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai+E<<2)))
	b6 = base.B2i32(e < aj)
	if e < aj {
		goto at
	}
	F = E
au:
	if e < aj {
		goto av
	}
	G = aU
aw:
	aV = int32(uint32(F+G) >> 1)
	if F != aV {
		E = aV
		aT = F
		aU = G
		goto as
	}
	H = G
h:
	aW = H & 1
	goto an
al:
	B = aP
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if ag == 0 {
		goto aq
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	if aR == 0 {
		B = ag + 4
		goto ax
	}
	ah = aR
	goto am
ar:
	z = 0
	goto e
at:
	F = aT
	goto au
av:
	G = E
	goto aw
Z:
	aY = b7
	goto aa
ab:
	a1 = l1 + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if a1 == b8 {
		f = h
		goto c
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+a1<<1))))
	if a2&64512 != 56320 {
		f = h
		goto c
	}
	f = h<<10 + a2 - 56613888
	goto c
ay:
	if 1114111 < f {
		goto az
	}
	am = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(am)))
	if f < cc {
		P = 0
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	K = J - 1
	a8 = 2
	if base.B2i32(J == a8)|base.B2i32(J < a8) != 0 {
		P = K
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(am+J<<2-8)))
	if cd <= f {
		P = K
		goto i
	}
	L = int32(uint32(K) >> 1)
	a9 = 0
	ba = K
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(am+L<<2)))
	ce = base.B2i32(f < an)
	if f < an {
		goto aB
	}
	N = L
aC:
	if f < an {
		goto aD
	}
	O = ba
aE:
	bb = int32(uint32(N+O) >> 1)
	if N != bb {
		L = bb
		a9 = N
		ba = O
		goto aA
	}
	P = O
i:
	bc = P & 1
	goto ae
ac:
	I = a4
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(I)+48))
	if ak == 0 {
		goto ay
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	if a7 == 0 {
		I = ak + 4
		goto aF
	}
	al = a7
	goto ad
az:
	z = 0
	goto e
aB:
	N = a9
	goto aC
aD:
	O = L
	goto aE
W:
	bd = cg
	goto X
Y:
	bg = l1 + 1
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if bg == ci {
		l = o
		d = i
		goto a
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(be+bg<<1))))
	if bh&64512 != 56320 {
		l = o
		d = i
		goto a
	}
	l = o
	d = i<<10 + bh - 56613888
	goto a
Q:
	bj = ck
	goto R
S:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(v+l1<<1-4))))
	if cm&64512 == 55296 {
		goto aG
	}
	ap = ao
aH:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(v+ap<<1))))
	aq = cn
	Q = ap
	goto T
aG:
	ap = l1 - 2
	goto aH
U:
	bm = Q + 1
	co = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if bm == co {
		p = k
		goto b
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(v+bm<<1))))
	if bn&64512 != 56320 {
		p = k
		goto b
	}
	p = k<<10 + bn - 56613888
	goto b
aI:
	if 1114111 < d {
		goto aJ
	}
	at = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(at)))
	if d < cs {
		X = 0
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = S - 1
	bs = 2
	if base.B2i32(S == bs)|base.B2i32(S < bs) != 0 {
		X = T
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, uint32(at+S<<2-8)))
	if ct <= d {
		X = T
		goto j
	}
	U = int32(uint32(T) >> 1)
	bt = 0
	bu = T
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(at+U<<2)))
	cu = base.B2i32(d < au)
	if d < au {
		goto aL
	}
	V = U
aM:
	if d < au {
		goto aN
	}
	W = bu
aO:
	bv = int32(uint32(V+W) >> 1)
	if V != bv {
		U = bv
		bt = V
		bu = W
		goto aK
	}
	X = W
j:
	bw = X & 1
	goto x
v:
	R = bp
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(R)+48))
	if ar == 0 {
		goto aI
	}
	br = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	if br == 0 {
		R = ar + 4
		goto aP
	}
	as = br
	goto w
aJ:
	t = 0
	goto f
aL:
	V = bt
	goto aM
aN:
	W = U
	goto aO
y:
	t = 0
	goto f
F:
	cy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if av&2 != 0 {
		goto aQ
	}
	bA = cy
aR:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	bB = 0
	if uint32(x) < 65536 {
		goto aS
	}
	q = 2
aT:
	cz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cz {
		goto o
	}
	if l1 != 0 {
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aw = cA - q
	if aw < 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aw
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = cB + q
	r = aw
q:
	cH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cH {
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bE != 0 {
		goto aU
	}
	ax = l0 + 84
aV:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bE != 0 {
		goto aW
	}
	Y = l0 + 4
aX:
	if uint32(x) <= 65535 {
		goto aY
	}
	ay = 1
	cK = int32(uint32(x)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(Y+r<<(uint(ay)%32)))) = uint16(cK)
	bF = r + ay
	cL = x&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(Y+bF<<(uint(ay)%32)))) = uint16(cL)
	*(*uint8)(unsafe.Add(a, uint32(ax+bF))) = uint8(bB)
aZ:
	*(*uint8)(unsafe.Add(a, uint32(ax+r))) = uint8(bB)
o:
	s = q
	goto l
z:
	bx = 2168
	goto A
B:
	by = 1860
	goto C
D:
	w = cx
	goto E
aQ:
	bA = g + 6
	goto aR
aS:
	q = 1
	goto aT
p:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if l1 != cC {
		goto a0
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cE != 0 {
		goto a1
	}
	bC = 40
a2:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bD = cF + l1
	if !(bC-bD < q) {
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1 + q
		r = bD
		goto q
	}
a0:
	m.StepsLeft = b - 1
	cG = Fn9499(m, l0, l1, q, l4)
	a = m.M
	b = m.StepsLeft
	r = cG
	goto q
a1:
	bC = cD
	goto a2
aU:
	ax = cI
	goto aV
aW:
	Y = cJ
	goto aX
aY:
	*(*uint16)(unsafe.Add(a, uint32(Y+r<<1))) = uint16(x)
	goto aZ
m:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if l1 != cP {
		goto a3
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cR != 0 {
		goto a4
	}
	bG = 40
a5:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bH = cS + l1
	if !(bG-bH < n) {
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1 + n
		y = bH
		goto g
	}
a3:
	m.StepsLeft = b - 1
	cT = Fn9499(m, l0, l1, n, l4)
	a = m.M
	b = m.StepsLeft
	y = cT
	goto g
a4:
	bG = cQ
	goto a5
H:
	bI = cV
	goto I
J:
	bJ = cX
	goto K
L:
	cY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aE&2 != 0 {
		goto a6
	}
	bK = cY
a7:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(bK+aA))))
	bL = cZ
	goto M
a6:
	bK = g + 6
	goto a7
N:
	bM = c0
	goto O
}
func Fn10225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var by, b, bz, d, W, bA, bB, X, Y, f, Z, aa, bC, bD, ab, A int32
	var ac, ad, ae, B, af, k, ag, ah, C, bE, ai, q, aj, ak, al, am int32
	var an, bF, g, bG, r, e, ao, D, s, bH, t, ap, aq, ar, as, n int32
	var bI, E, at, au, bJ, av, F, aw, G, H, bK, bL, ax, ay, az, I int32
	var u, bM, bN, h, i, bO, aA, bP, aB, J, K, bQ, aC, aD, bR, aE int32
	var v, aF, aG, L, N, aH, aI, aJ, aK, bS, bT, j, bU, O, bV, aL int32
	var aM, bW, aN, o, aO, aP, P, Q, aQ, aR, aS, aT, bX, bY, R, p int32
	var S, aU, aV, bZ, b0, aW, aX, aY, b1, aZ, a0, a1, T, a2, a3, a4 int32
	var a5, b2, b3, a6, b4, a7, a8, a9, w, x, b5, ba, bb, b6, bc, b7 int32
	var y, b8, b9, bd, ca, be, cb, bf, cc, bg, cd, bh, U, ce, cf, cg int32
	var bi, ch, bj, ci, bk, cj, ck, bl, cl, bm, cm, bn, cn, co, bo, cp int32
	var bp, cq, bq int32
	var V, br int64
	var bs, cr, cs, bt, bu, z, l, bv, bw, bx float64
	_, _, _, _, _, _ = bF, bM, bS, bX, b2, b5
	by = m.G0
	b = by - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 25808856
	bz = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+216)) = uint16(bz)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 25837860
	m.StepsLeft = c - 1
	d = Fn8750(m, b+212, l1, 0)
	a = m.M
	c = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if W != 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	X = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if X < 0 {
		goto j
	}
	Y = X >> 5
k:
	f = Y
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if Z != 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	ac = A >> 5
	if A < 0 {
		goto n
	}
	ad = ac
o:
	ae = ab
	B = A
	af = ac
	k = ad
p:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 25837860
	ag = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(ag)
	ah = 0
	C = l0 + 22
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if B&ag != 0 {
		goto q
	}
	ai = bE
r:
	if B < 0 {
		goto s
	}
	q = af
t:
	aj = q >> 31 & q
	ak = q - aj
	if f < ak {
		goto u
	}
	al = ak
v:
	am = 0
	if am <= f {
		goto w
	}
	an = am
x:
	m.StepsLeft = c - 1
	bF = Fn8759(m, b+148, ah, ah, ai, aj, an)
	a = m.M
	c = m.StepsLeft
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+216)))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	r = int32(*(*int16)(unsafe.Add(a, uint32(b)+152)))
	if r < 0 {
		goto y
	}
	e = r >> 5
z:
	if e == 0 {
		goto A
	}
	ao = 1
	D = g & ao
	if r&ao != 0 {
		goto B
	}
	if D != 0 {
		goto C
	}
	s = 0
	bH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g < s {
		goto D
	}
	t = g >> 5
E:
	ap = t & (t >> 31)
	aq = t - ap
	if e < aq {
		goto F
	}
	ar = aq
G:
	as = 0
	if as <= e {
		goto H
	}
	n = as
I:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if r&2 != 0 {
		goto J
	}
	E = bI
K:
	if E != 0 {
		goto L
	}
	if n != 0 {
		h = s
		i = g
		goto a
	}
c:
	az = 2147483647
	if e == az {
		goto M
	}
	u = 0
	m.StepsLeft = c - 1
	bM = Fn8759(m, d, u, e, u, u, u)
	a = m.M
	c = m.StepsLeft
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+216)))
	h = e
	i = bN
a:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = 0
	if base.B2i32(f == aB)|h == aB {
		goto N
	}
	V = *(*int64)(unsafe.Add(a, uint32(l0)))
	br = V + 6
	if uint64(br) <= 1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 25837860
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = J
	K = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(aC)
	aD = b + 84
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if K&aC != 0 {
		goto P
	}
	aE = bR
Q:
	if K < 0 {
		goto R
	}
	v = K >> 5
S:
	if f < v {
		goto T
	}
	aF = v
U:
	aG = 0
	if aG <= f {
		goto V
	}
	L = aG
W:
	N = k - f
	aH = v - L
	if N < aH {
		goto X
	}
	aI = aH
Y:
	aJ = 0
	if aJ <= N {
		goto Z
	}
	aK = aJ
aa:
	m.StepsLeft = c - 1
	bS = Fn8759(m, aD, J, J, aE, L, aK)
	a = m.M
	c = m.StepsLeft
	if V <= 0 {
		goto ab
	}
	bs = base.F64_convert_i64_u(V)
ac:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = c - 1
	cr = Fn10226(m, l0, d, bs, aD, b+276, bT, l5, l6, l4)
	a = m.M
	c = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if j == 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25837860
	O = int32(*(*int16)(unsafe.Add(a, uint32(b)+216)))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(aL)
	aM = 0
	bW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if O&aL != 0 {
		goto af
	}
	aN = bW
ag:
	if O < 0 {
		goto ah
	}
	o = O >> 5
ai:
	if j < o {
		goto aj
	}
	aO = o
ak:
	aP = 0
	if aP <= j {
		goto al
	}
	P = aP
am:
	Q = o - j
	aQ = o - P
	if Q < aQ {
		goto an
	}
	aR = aQ
ao:
	aS = 0
	if aS <= Q {
		goto ap
	}
	aT = aS
aq:
	m.StepsLeft = c - 1
	bX = Fn8759(m, b+20, aM, aM, aN, P, aT)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -4294967296
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if R < 0 {
		goto ar
	}
	p = R >> 5
as:
	S = p - k
	aU = b + 84
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+88)))
	if aV&1 != 0 {
		goto at
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aW = base.I32_extend16_s(aV)
	if aW < 0 {
		goto au
	}
	aX = aW >> 5
av:
	aY = aX
aw:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if R&2 != 0 {
		goto ax
	}
	aZ = b1
ay:
	if k < p {
		goto az
	}
	a0 = p
aA:
	a1 = 0
	if a1 <= k {
		goto aB
	}
	T = a1
aC:
	a2 = p - T
	if S < a2 {
		goto aD
	}
	a3 = a2
aE:
	a4 = 0
	if a4 <= S {
		goto aF
	}
	a5 = a4
aG:
	m.StepsLeft = c - 1
	b2 = Fn8759(m, aU, 0, aY, aZ, T, a5)
	a = m.M
	c = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = c - 1
	cs = Fn10226(m, l0, b+20, cr, aU, b+8, b3, l5, l6, l4)
	a = m.M
	c = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a6 == 0 {
		goto aH
	}
aI:
	if aA < 0 {
		goto aJ
	}
	a7 = aA >> 5
aK:
	a8 = base.I32_extend16_s(i)
	if a8 < 0 {
		goto aL
	}
	a9 = a8 >> 5
aM:
	w = a6 + (a7 - a9 + j)
	x = 0
	b5 = base.B2i32(x < w)
	if x < w {
		goto aN
	}
	ba = x
aO:
	if x < w {
		goto aP
	}
	bt = float64(0)
aQ:
	y = ba
	z = bt
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25837860
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if b8&4 == 0 {
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bd = b9 - 4
	ca = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = ca - 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	if be != 0 {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bf = cb - 4
	if bf == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, bf)
	a = m.M
	c = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = y
	if y != 0 {
		goto aR
	}
	l = z
	U = 0
h:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = c - 1
	Fn9332(m, l7)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l7)+24)) = 1
	if ce != 0 {
		goto aS
	}
	bv = base.F64_div(float64(1), l)
aT:
	if U != 0 {
		goto aU
	}
	bw = l
aV:
	if l3 != 0 {
		goto aW
	}
	bx = l
aX:
	*(*float64)(unsafe.Add(a, uint32(l7)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 25837860
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if cf&4 == 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bi = cg - 4
	ch = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = ch - 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	if bj != 0 {
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bk = ci - 4
	if bk == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, bk)
	a = m.M
	c = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 25837860
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if cj&4 == 0 {
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bl = ck - 4
	cl = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = cl - 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	if bm != 0 {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bn = cm - 4
	if bn == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, bn)
	a = m.M
	c = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+216)))
	if cn&4 == 0 {
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bo = co - 4
	cp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = cp - 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	if bp != 0 {
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bq = cq - 4
	if bq == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, bq)
	a = m.M
	c = m.StepsLeft
f:
	m.G0 = b + 288
	m.StepsLeft = c
	return 1
i:
	bA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	f = bA
	goto l
j:
	Y = bB
	goto k
m:
	aa = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ae = bC
	B = aa
	af = aa >> 5
	k = bD
	goto p
n:
	ad = ab
	goto o
q:
	ai = C
	goto r
s:
	q = ae
	goto t
u:
	al = f
	goto v
w:
	an = al
	goto x
y:
	e = bG
	goto z
A:
	h = 0
	i = g
	goto a
B:
	if D != 0 {
		goto c
	}
	h = 0
	i = g
	goto a
C:
	h = 0
	i = g
	goto a
D:
	t = bH
	goto E
F:
	ar = e
	goto G
H:
	n = ar
	goto I
J:
	E = b + 154
	goto K
L:
	at = 0
	if at < e {
		goto aY
	}
	au = at
aZ:
	if n != au {
		h = s
		i = g
		goto a
	}
	if n == 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if g&2 != 0 {
		goto a0
	}
	av = bJ
a1:
	F = ap<<1 + av
	aw = E + e>>31&e<<1
	if F == aw {
		goto c
	}
	G = F
	H = aw
a2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if bK != bL {
		h = s
		i = g
		goto a
	}
	ax = 2
	ay = G + ax
	if uint32(ay) < uint32(F+n<<1) {
		G = ay
		H = H + ax
		goto a2
	}
	goto c
aY:
	au = e
	goto aZ
a0:
	av = d + 6
	goto a1
M:
	if D != 0 {
		goto a3
	}
	I = g & 30
a4:
	*(*uint16)(unsafe.Add(a, uint32(b)+216)) = uint16(I)
	h = az
	i = I
	goto a
a3:
	I = 2
	goto a4
N:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = -1
	m.StepsLeft = c - 1
	Fn9332(m, l7)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l7)+24)) = 2
	goto b
O:
	if base.I32_wrap_i64(br) != 1 {
		*(*int32)(unsafe.Add(a, uint32(l2)+4)) = h
		m.StepsLeft = c - 1
		Fn9332(m, l7)
		a = m.M
		c = m.StepsLeft
		*(*int64)(unsafe.Add(a, uint32(l7)+8)) = 9221120237041090560
		*(*int32)(unsafe.Add(a, uint32(l7)+24)) = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = h
	m.StepsLeft = c - 1
	Fn9332(m, l7)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = 9218868437227405312
	*(*int32)(unsafe.Add(a, uint32(l7)+24)) = 1
	goto b
P:
	aE = C
	goto Q
R:
	v = bQ
	goto S
T:
	aF = f
	goto U
V:
	L = aF
	goto W
X:
	aI = N
	goto Y
Z:
	aK = aI
	goto aa
ab:
	bs = float64(0)
	goto ac
aR:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	l = z
	U = 1
	goto h
a5:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+284))
	bg = cc + f
	cd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cd < bg {
		goto a6
	}
a7:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bh
	l = float64(0)
	U = bh
	goto h
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if bU != 0 {
		goto a5
	}
	goto ae
af:
	aN = d + 6
	goto ag
ah:
	o = bV
	goto ai
aj:
	aO = j
	goto ak
al:
	P = aO
	goto am
an:
	aR = Q
	goto ao
ap:
	aT = aR
	goto aq
ar:
	p = bY
	goto as
at:
	bZ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(bZ)
	aY = 0
	goto aw
au:
	aX = b0
	goto av
ax:
	aZ = C
	goto ay
az:
	a0 = k
	goto aA
aB:
	T = a0
	goto aC
aD:
	a3 = S
	goto aE
aF:
	a5 = a3
	goto aG
a8:
	bb = 0
	bu = float64(0)
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bc = b6 + (j + f)
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bc <= b7 {
		y = bb
		z = bu
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bc
	y = bb
	z = bu
	goto g
aH:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if b4 != 0 {
		goto a8
	}
	goto aI
aJ:
	a7 = bP
	goto aK
aL:
	a9 = bO
	goto aM
aN:
	ba = w
	goto aO
aP:
	bt = cs
	goto aQ
a6:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bg
	goto a7
aS:
	bv = l
	goto aT
aU:
	bw = bv
	goto aV
aW:
	bx = bw
	goto aX
}
func Fn10470(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b2, k, c, l, aU, b3, b4, S, aV, T, b5, p, U, aW, V, aX int32
	var b6, b7, q, W, aY, X, aZ, b8, b9, Y, ca, cb, cc, a0, Z, cd int32
	var ce, cf, a1, H, I, aa, a2, a3, a4, r, J, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, i, ab, cs, ct, j, cu, cv, a5, cw int32
	var a6, cx, a7, ac, cy, cz, ad, cA, cB, ae, cC, cD, af, cE, cF, cG int32
	var a8, ag, cH, cI, cJ, a9, ba, bb, ah, cK, cL, e, cM, s, ai, bc int32
	var aj, bd, cN, t, ak, be, al, bf, cO, cP, bg, cQ, bh, cR, bi, cS int32
	var u, am, bj, an, bk, cT, cU, bl, cV, bm, cW, bn, bo, f, cX, cY int32
	var bp, cZ, K, bq, c0, ao, ap, c1, v, aq, br, ar, bs, c2, c3, c4 int32
	var bt, c5, L, bu, c6, as, at, c7, w, au, bv, av, bw, c8, c9, bx int32
	var da, N, by, db, aw, ax, dc, x, ay, bz, az, bA, dd, de, df, bB int32
	var dg, dh, di, y, aA, bC, aB, bD, dj, aC, dk, dl, z, d, n, bE int32
	var dm, dn, aD, bF, aE, do, A, aF, bG, aG, bH, dp, dq, B, aH, bI int32
	var aI, bJ, dr, ds, bK, dt, O, bL, du, aJ, aK, dv, C, aL, bM, aM int32
	var bN, dw, g, h, P, aN, bO, D, dx, bP, aO, aP, dy, bQ, dz, bR int32
	var dA, aQ, E, dB, bS, Q, dC, F, dD, bT, o, dE, bU, aR, aS, dF int32
	var bV, dG, dH, bW, bX, bY, bZ, aT, dI, dJ, b0, G int32
	var dK, b1, dL, R int64
	var dM float64
	_, _, _, _, _, _, _, _, _, _, _ = b3, b4, ci, cl, co, cr, cK, cL, dg, dm, dn
	b2 = m.G0
	k = b2 - 16
	m.G0 = k
	m.StepsLeft = b - 1
	c = Fn1061(m, 360)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
	} else {
		l = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(l)
		aU = 25543456
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = aU
		*(*int32)(unsafe.Add(a, uint32(c))) = 25872636
		m.StepsLeft = b - 1
		b3 = Fn8480(m, c+4, l, l)
		a = m.M
		b = m.StepsLeft
		*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(l)
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = aU
		m.StepsLeft = b - 1
		b4 = Fn8480(m, c+40, l, l)
		a = m.M
		b = m.StepsLeft
		if c != l0 {
			S = c + 44
			aV = 8
			T = c + aV
			b5 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
			if b5 != 2 {
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(c)+32))
				if p == 0 {
				} else {
					U = *(*int32)(unsafe.Add(a, uint32(p)+8))
					aW = 0
					if base.B2i32(U == aW)|base.B2i32(U == 25542640) == aW {
						m.StepsLeft = b - 1
						Fn1062(m, U)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					V = *(*int32)(unsafe.Add(a, uint32(p)+4))
					aX = 0
					if base.B2i32(V == aX)|base.B2i32(V == 25542640) == aX {
						m.StepsLeft = b - 1
						Fn1062(m, V)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					if p == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, p)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			b6 = 0
			*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(b6)
			m.StepsLeft = b - 1
			Fn8478(m, T, l0+aV)
			a = m.M
			b = m.StepsLeft
			b7 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
			if b7 != 2 {
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(c)+68))
				if q == 0 {
				} else {
					W = *(*int32)(unsafe.Add(a, uint32(q)+8))
					aY = 0
					if base.B2i32(W == aY)|base.B2i32(W == 25542640) == aY {
						m.StepsLeft = b - 1
						Fn1062(m, W)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					X = *(*int32)(unsafe.Add(a, uint32(q)+4))
					aZ = 0
					if base.B2i32(X == aZ)|base.B2i32(X == 25542640) == aZ {
						m.StepsLeft = b - 1
						Fn1062(m, X)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					if q == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, q)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			b8 = 0
			*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(b8)
			m.StepsLeft = b - 1
			Fn8478(m, S, l0+44)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int64)(unsafe.Add(a, uint32(c)+84)) = 1099511627776
		*(*int64)(unsafe.Add(a, uint32(c)+76)) = 0
		*(*int32)(unsafe.Add(a, uint32(c))) = 25868204
		b9 = base.B2i32(l0 == c)
		if b9 == 0 {
			Y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			if Y != 0 {
				ca = *(*int32)(unsafe.Add(a, uint32(Y)))
				cb = *(*int32)(unsafe.Add(a, uint32(ca)+12))
				m.StepsLeft = b - 1
				cc = m.T0[cb].(func(*base.Module, int32) int32)(m, Y)
				a = m.M
				b = m.StepsLeft
				a0 = cc
			} else {
				a0 = 0
			}
			*(*int32)(unsafe.Add(a, uint32(c)+76)) = a0
			Z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
			if Z != 0 {
				cd = *(*int32)(unsafe.Add(a, uint32(Z)))
				ce = *(*int32)(unsafe.Add(a, uint32(cd)+16))
				m.StepsLeft = b - 1
				cf = m.T0[ce].(func(*base.Module, int32) int32)(m, Z)
				a = m.M
				b = m.StepsLeft
				a1 = cf
			} else {
				a1 = 0
			}
			*(*int32)(unsafe.Add(a, uint32(c)+80)) = a1
			dK = *(*int64)(unsafe.Add(a, uint32(l0)+84))
			*(*int64)(unsafe.Add(a, uint32(c)+84)) = dK
		} else {
		}
		H = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(H)
		*(*int32)(unsafe.Add(a, uint32(c)+284)) = 25543456
		I = 2
		*(*uint16)(unsafe.Add(a, uint32(c)+224)) = uint16(I)
		aa = 25837860
		*(*int32)(unsafe.Add(a, uint32(c)+220)) = aa
		*(*uint16)(unsafe.Add(a, uint32(c)+160)) = uint16(I)
		*(*int32)(unsafe.Add(a, uint32(c)+156)) = aa
		*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(I)
		*(*int32)(unsafe.Add(a, uint32(c)+92)) = aa
		*(*int32)(unsafe.Add(a, uint32(c))) = 25903172
		a2 = 288
		a3 = c + a2
		a4 = l0 + a2
		m.StepsLeft = b - 1
		Fn8478(m, a3, a4)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+356)) = H
		b1 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+344)) = b1
		*(*int64)(unsafe.Add(a, uint32(c)+320)) = b1
		*(*int32)(unsafe.Add(a, uint32(k)+8)) = H
		r = 1
		J = k + 8
		cg = *(*int32)(unsafe.Add(a, uint32(c)))
		ch = *(*int32)(unsafe.Add(a, uint32(cg)+108))
		m.StepsLeft = b - 1
		ci = m.T0[ch].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, H, r, J)
		a = m.M
		b = m.StepsLeft
		cj = *(*int32)(unsafe.Add(a, uint32(c)))
		ck = *(*int32)(unsafe.Add(a, uint32(cj)+108))
		m.StepsLeft = b - 1
		cl = m.T0[ck].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, r, r, J)
		a = m.M
		b = m.StepsLeft
		cm = *(*int32)(unsafe.Add(a, uint32(c)))
		cn = *(*int32)(unsafe.Add(a, uint32(cm)+108))
		m.StepsLeft = b - 1
		co = m.T0[cn].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, I, r, J)
		a = m.M
		b = m.StepsLeft
		cp = *(*int32)(unsafe.Add(a, uint32(c)))
		cq = *(*int32)(unsafe.Add(a, uint32(cp)+108))
		m.StepsLeft = b - 1
		cr = m.T0[cq].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, 3, r, J)
		a = m.M
		b = m.StepsLeft
		if l0 == c {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)+348))
			if i == 0 {
			} else {
				ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
				if ab != 0 {
					cs = *(*int32)(unsafe.Add(a, uint32(ab)))
					ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
					m.StepsLeft = b - 1
					m.T0[ct].(func(*base.Module, int32))(m, ab)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				j = *(*int32)(unsafe.Add(a, uint32(i)+8))
				if j == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(j)+24)) = 25837860
					cu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
					if cu&4 == 0 {
					} else {
						cv = *(*int32)(unsafe.Add(a, uint32(j)+40))
						a5 = cv - 4
						cw = *(*int32)(unsafe.Add(a, uint32(a5)))
						a6 = cw - 1
						*(*int32)(unsafe.Add(a, uint32(a5))) = a6
						if a6 != 0 {
						} else {
							cx = *(*int32)(unsafe.Add(a, uint32(j)+40))
							a7 = cx - 4
							if a7 == 25542640 {
							} else {
								m.StepsLeft = b - 1
								Fn1062(m, a7)
								a = m.M
								b = m.StepsLeft
							}
						}
					}
					if j == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, j)
						a = m.M
						b = m.StepsLeft
					}
				}
				ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
				if ac != 0 {
					cy = *(*int32)(unsafe.Add(a, uint32(ac)))
					cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
					m.StepsLeft = b - 1
					m.T0[cz].(func(*base.Module, int32))(m, ac)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
				*(*int64)(unsafe.Add(a, uint32(i)+4)) = 0
				if i == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, i)
					a = m.M
					b = m.StepsLeft
				}
			}
			*(*int32)(unsafe.Add(a, uint32(c)+348)) = 0
			ad = *(*int32)(unsafe.Add(a, uint32(c)+76))
			if ad != 0 {
				cA = *(*int32)(unsafe.Add(a, uint32(ad)))
				cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
				m.StepsLeft = b - 1
				m.T0[cB].(func(*base.Module, int32))(m, ad)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			ae = *(*int32)(unsafe.Add(a, uint32(c)+80))
			if ae != 0 {
				cC = *(*int32)(unsafe.Add(a, uint32(ae)))
				cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
				m.StepsLeft = b - 1
				m.T0[cD].(func(*base.Module, int32))(m, ae)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			af = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			if af != 0 {
				cE = *(*int32)(unsafe.Add(a, uint32(af)))
				cF = *(*int32)(unsafe.Add(a, uint32(cE)+12))
				m.StepsLeft = b - 1
				cG = m.T0[cF].(func(*base.Module, int32) int32)(m, af)
				a = m.M
				b = m.StepsLeft
				a8 = cG
			} else {
				a8 = 0
			}
			*(*int32)(unsafe.Add(a, uint32(c)+76)) = a8
			ag = *(*int32)(unsafe.Add(a, uint32(l0)+80))
			if ag != 0 {
				cH = *(*int32)(unsafe.Add(a, uint32(ag)))
				cI = *(*int32)(unsafe.Add(a, uint32(cH)+16))
				m.StepsLeft = b - 1
				cJ = m.T0[cI].(func(*base.Module, int32) int32)(m, ag)
				a = m.M
				b = m.StepsLeft
				a9 = cJ
			} else {
				a9 = 0
			}
			ba = 220
			*(*int32)(unsafe.Add(a, uint32(c)+80)) = a9
			dL = *(*int64)(unsafe.Add(a, uint32(l0)+84))
			*(*int64)(unsafe.Add(a, uint32(c)+84)) = dL
			bb = 156
			ah = 0
			m.StepsLeft = b - 1
			cK = Fn8750(m, c+bb, l0+bb, ah)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b - 1
			cL = Fn8750(m, c+ba, l0+ba, ah)
			a = m.M
			b = m.StepsLeft
			e = *(*int32)(unsafe.Add(a, uint32(c)+320))
			if e == ah {
			} else {
				m.StepsLeft = b - 1
				Fn10398(m, e)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(e)+528)) = 25543456
				cM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+532)))
				if cM != 2 {
				} else {
					s = *(*int32)(unsafe.Add(a, uint32(e)+556))
					if s == 0 {
					} else {
						ai = *(*int32)(unsafe.Add(a, uint32(s)+8))
						bc = 0
						if base.B2i32(ai == bc)|base.B2i32(ai == 25542640) == bc {
							m.StepsLeft = b - 1
							Fn1062(m, ai)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						aj = *(*int32)(unsafe.Add(a, uint32(s)+4))
						bd = 0
						if base.B2i32(aj == bd)|base.B2i32(aj == 25542640) == bd {
							m.StepsLeft = b - 1
							Fn1062(m, aj)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						if s == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, s)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				*(*int32)(unsafe.Add(a, uint32(e)+492)) = 25543456
				cN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+496)))
				if cN != 2 {
				} else {
					t = *(*int32)(unsafe.Add(a, uint32(e)+520))
					if t == 0 {
					} else {
						ak = *(*int32)(unsafe.Add(a, uint32(t)+8))
						be = 0
						if base.B2i32(ak == be)|base.B2i32(ak == 25542640) == be {
							m.StepsLeft = b - 1
							Fn1062(m, ak)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						al = *(*int32)(unsafe.Add(a, uint32(t)+4))
						bf = 0
						if base.B2i32(al == bf)|base.B2i32(al == 25542640) == bf {
							m.StepsLeft = b - 1
							Fn1062(m, al)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						if t == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, t)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				*(*int32)(unsafe.Add(a, uint32(e)+352)) = 25837860
				cO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+356)))
				if cO&4 == 0 {
				} else {
					cP = *(*int32)(unsafe.Add(a, uint32(e)+368))
					bg = cP - 4
					cQ = *(*int32)(unsafe.Add(a, uint32(bg)))
					bh = cQ - 1
					*(*int32)(unsafe.Add(a, uint32(bg))) = bh
					if bh != 0 {
					} else {
						cR = *(*int32)(unsafe.Add(a, uint32(e)+368))
						bi = cR - 4
						if bi == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, bi)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				*(*int32)(unsafe.Add(a, uint32(e)+316)) = 25543456
				cS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+320)))
				if cS != 2 {
				} else {
					u = *(*int32)(unsafe.Add(a, uint32(e)+344))
					if u == 0 {
					} else {
						am = *(*int32)(unsafe.Add(a, uint32(u)+8))
						bj = 0
						if base.B2i32(am == bj)|base.B2i32(am == 25542640) == bj {
							m.StepsLeft = b - 1
							Fn1062(m, am)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						an = *(*int32)(unsafe.Add(a, uint32(u)+4))
						bk = 0
						if base.B2i32(an == bk)|base.B2i32(an == 25542640) == bk {
							m.StepsLeft = b - 1
							Fn1062(m, an)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						if u == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, u)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				*(*int32)(unsafe.Add(a, uint32(e)+164)) = 25837860
				cT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+168)))
				if cT&4 == 0 {
				} else {
					cU = *(*int32)(unsafe.Add(a, uint32(e)+180))
					bl = cU - 4
					cV = *(*int32)(unsafe.Add(a, uint32(bl)))
					bm = cV - 1
					*(*int32)(unsafe.Add(a, uint32(bl))) = bm
					if bm != 0 {
					} else {
						cW = *(*int32)(unsafe.Add(a, uint32(e)+180))
						bn = cW - 4
						if bn == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, bn)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				if e == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, e)
					a = m.M
					b = m.StepsLeft
				}
			}
			*(*int32)(unsafe.Add(a, uint32(c)+320)) = 0
			bo = *(*int32)(unsafe.Add(a, uint32(l0)+320))
			if bo != 0 {
				m.StepsLeft = b - 1
				f = Fn1061(m, 564)
				a = m.M
				b = m.StepsLeft
				if f != 0 {
					cX = 0
					*(*uint8)(unsafe.Add(a, uint32(f)+320)) = uint8(cX)
					*(*int32)(unsafe.Add(a, uint32(f)+316)) = 25543456
					cY = 2
					*(*uint16)(unsafe.Add(a, uint32(f)+168)) = uint16(cY)
					*(*int32)(unsafe.Add(a, uint32(f)+164)) = 25837860
					*(*int32)(unsafe.Add(a, uint32(f))) = 25901288
					bp = f + 316
					cZ = m.G0
					K = cZ - 32
					m.G0 = K
					bq = *(*int32)(unsafe.Add(a, _consts[93]))
					if bq == 0 {
						*(*int32)(unsafe.Add(a, uint32(K)+28)) = 0
						m.StepsLeft = b - 1
						c0 = Fn8475(m, K+28)
						a = m.M
						b = m.StepsLeft
						ao = c0
					} else {
						ao = bq
					}
					if bp == ao {
					} else {
						ap = f + 320
						c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
						if c1 != 2 {
						} else {
							v = *(*int32)(unsafe.Add(a, uint32(bp)+28))
							if v == 0 {
							} else {
								aq = *(*int32)(unsafe.Add(a, uint32(v)+8))
								br = 0
								if base.B2i32(aq == br)|base.B2i32(aq == 25542640) == br {
									m.StepsLeft = b - 1
									Fn1062(m, aq)
									a = m.M
									b = m.StepsLeft
								} else {
								}
								ar = *(*int32)(unsafe.Add(a, uint32(v)+4))
								bs = 0
								if base.B2i32(ar == bs)|base.B2i32(ar == 25542640) == bs {
									m.StepsLeft = b - 1
									Fn1062(m, ar)
									a = m.M
									b = m.StepsLeft
								} else {
								}
								if v == 25542640 {
								} else {
									m.StepsLeft = b - 1
									Fn1062(m, v)
									a = m.M
									b = m.StepsLeft
								}
							}
						}
						c2 = 0
						*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(c2)
						m.StepsLeft = b - 1
						Fn8478(m, ap, ao+4)
						a = m.M
						b = m.StepsLeft
					}
					m.G0 = K + 32
					c3 = 0
					*(*uint8)(unsafe.Add(a, uint32(f)+496)) = uint8(c3)
					*(*int32)(unsafe.Add(a, uint32(f)+492)) = 25543456
					c4 = 2
					*(*uint16)(unsafe.Add(a, uint32(f)+356)) = uint16(c4)
					*(*int32)(unsafe.Add(a, uint32(f)+352)) = 25837860
					bt = f + 492
					c5 = m.G0
					L = c5 - 32
					m.G0 = L
					bu = *(*int32)(unsafe.Add(a, _consts[93]))
					if bu == 0 {
						*(*int32)(unsafe.Add(a, uint32(L)+28)) = 0
						m.StepsLeft = b - 1
						c6 = Fn8475(m, L+28)
						a = m.M
						b = m.StepsLeft
						as = c6
					} else {
						as = bu
					}
					if bt == as {
					} else {
						at = f + 496
						c7 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
						if c7 != 2 {
						} else {
							w = *(*int32)(unsafe.Add(a, uint32(bt)+28))
							if w == 0 {
							} else {
								au = *(*int32)(unsafe.Add(a, uint32(w)+8))
								bv = 0
								if base.B2i32(au == bv)|base.B2i32(au == 25542640) == bv {
									m.StepsLeft = b - 1
									Fn1062(m, au)
									a = m.M
									b = m.StepsLeft
								} else {
								}
								av = *(*int32)(unsafe.Add(a, uint32(w)+4))
								bw = 0
								if base.B2i32(av == bw)|base.B2i32(av == 25542640) == bw {
									m.StepsLeft = b - 1
									Fn1062(m, av)
									a = m.M
									b = m.StepsLeft
								} else {
								}
								if w == 25542640 {
								} else {
									m.StepsLeft = b - 1
									Fn1062(m, w)
									a = m.M
									b = m.StepsLeft
								}
							}
						}
						c8 = 0
						*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(c8)
						m.StepsLeft = b - 1
						Fn8478(m, at, as+4)
						a = m.M
						b = m.StepsLeft
					}
					m.G0 = L + 32
					c9 = 0
					*(*uint8)(unsafe.Add(a, uint32(f)+532)) = uint8(c9)
					*(*int32)(unsafe.Add(a, uint32(f)+528)) = 25543456
					bx = f + 528
					da = m.G0
					N = da - 32
					m.G0 = N
					by = *(*int32)(unsafe.Add(a, _consts[93]))
					if by == 0 {
						*(*int32)(unsafe.Add(a, uint32(N)+28)) = 0
						m.StepsLeft = b - 1
						db = Fn8475(m, N+28)
						a = m.M
						b = m.StepsLeft
						aw = db
					} else {
						aw = by
					}
					if bx == aw {
					} else {
						ax = f + 532
						dc = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
						if dc != 2 {
						} else {
							x = *(*int32)(unsafe.Add(a, uint32(bx)+28))
							if x == 0 {
							} else {
								ay = *(*int32)(unsafe.Add(a, uint32(x)+8))
								bz = 0
								if base.B2i32(ay == bz)|base.B2i32(ay == 25542640) == bz {
									m.StepsLeft = b - 1
									Fn1062(m, ay)
									a = m.M
									b = m.StepsLeft
								} else {
								}
								az = *(*int32)(unsafe.Add(a, uint32(x)+4))
								bA = 0
								if base.B2i32(az == bA)|base.B2i32(az == 25542640) == bA {
									m.StepsLeft = b - 1
									Fn1062(m, az)
									a = m.M
									b = m.StepsLeft
								} else {
								}
								if x == 25542640 {
								} else {
									m.StepsLeft = b - 1
									Fn1062(m, x)
									a = m.M
									b = m.StepsLeft
								}
							}
						}
						dd = 0
						*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(dd)
						m.StepsLeft = b - 1
						Fn8478(m, ax, aw+4)
						a = m.M
						b = m.StepsLeft
					}
					m.G0 = N + 32
					m.StepsLeft = b - 1
					Fn10404(m, f, bo)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(c)+320)) = f
			} else {
			}
			dM = *(*float64)(unsafe.Add(a, uint32(l0)+328))
			*(*float64)(unsafe.Add(a, uint32(c)+328)) = dM
			de = *(*int32)(unsafe.Add(a, uint32(l0)+340))
			*(*int32)(unsafe.Add(a, uint32(c)+340)) = de
			df = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+352)))
			*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(df)
			bB = 92
			m.StepsLeft = b - 1
			dg = Fn8750(m, c+bB, l0+bB, 0)
			a = m.M
			b = m.StepsLeft
			dh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+336)))
			*(*uint16)(unsafe.Add(a, uint32(c)+336)) = uint16(dh)
			di = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
			if di != 2 {
			} else {
				y = *(*int32)(unsafe.Add(a, uint32(c)+312))
				if y == 0 {
				} else {
					aA = *(*int32)(unsafe.Add(a, uint32(y)+8))
					bC = 0
					if base.B2i32(aA == bC)|base.B2i32(aA == 25542640) == bC {
						m.StepsLeft = b - 1
						Fn1062(m, aA)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					aB = *(*int32)(unsafe.Add(a, uint32(y)+4))
					bD = 0
					if base.B2i32(aB == bD)|base.B2i32(aB == 25542640) == bD {
						m.StepsLeft = b - 1
						Fn1062(m, aB)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					if y == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, y)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			dj = 0
			*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(dj)
			m.StepsLeft = b - 1
			Fn8478(m, a3, a4)
			a = m.M
			b = m.StepsLeft
			aC = *(*int32)(unsafe.Add(a, uint32(c)+324))
			if aC != 0 {
				dk = *(*int32)(unsafe.Add(a, uint32(aC)))
				dl = *(*int32)(unsafe.Add(a, uint32(dk)+4))
				m.StepsLeft = b - 1
				m.T0[dl].(func(*base.Module, int32))(m, aC)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(c)+324)) = 0
			z = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			if z != 0 {
				m.StepsLeft = b - 1
				d = Fn1061(m, 840)
				a = m.M
				b = m.StepsLeft
				if d != 0 {
					n = 0
					*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(n)
					bE = 25543456
					*(*int32)(unsafe.Add(a, uint32(d)+4)) = bE
					*(*int32)(unsafe.Add(a, uint32(d))) = 25872636
					m.StepsLeft = b - 1
					dm = Fn8480(m, d+4, n, n)
					a = m.M
					b = m.StepsLeft
					*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(n)
					*(*int32)(unsafe.Add(a, uint32(d)+40)) = bE
					m.StepsLeft = b - 1
					dn = Fn8480(m, d+40, n, n)
					a = m.M
					b = m.StepsLeft
					if d != z {
						aD = d + 44
						bF = 8
						aE = d + bF
						do = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
						if do != 2 {
						} else {
							A = *(*int32)(unsafe.Add(a, uint32(d)+32))
							if A == 0 {
							} else {
								aF = *(*int32)(unsafe.Add(a, uint32(A)+8))
								bG = 0
								if base.B2i32(aF == bG)|base.B2i32(aF == 25542640) == bG {
									m.StepsLeft = b - 1
									Fn1062(m, aF)
									a = m.M
									b = m.StepsLeft
								} else {
								}
								aG = *(*int32)(unsafe.Add(a, uint32(A)+4))
								bH = 0
								if base.B2i32(aG == bH)|base.B2i32(aG == 25542640) == bH {
									m.StepsLeft = b - 1
									Fn1062(m, aG)
									a = m.M
									b = m.StepsLeft
								} else {
								}
								if A == 25542640 {
								} else {
									m.StepsLeft = b - 1
									Fn1062(m, A)
									a = m.M
									b = m.StepsLeft
								}
							}
						}
						dp = 0
						*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(dp)
						m.StepsLeft = b - 1
						Fn8478(m, aE, z+bF)
						a = m.M
						b = m.StepsLeft
						dq = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
						if dq != 2 {
						} else {
							B = *(*int32)(unsafe.Add(a, uint32(d)+68))
							if B == 0 {
							} else {
								aH = *(*int32)(unsafe.Add(a, uint32(B)+8))
								bI = 0
								if base.B2i32(aH == bI)|base.B2i32(aH == 25542640) == bI {
									m.StepsLeft = b - 1
									Fn1062(m, aH)
									a = m.M
									b = m.StepsLeft
								} else {
								}
								aI = *(*int32)(unsafe.Add(a, uint32(B)+4))
								bJ = 0
								if base.B2i32(aI == bJ)|base.B2i32(aI == 25542640) == bJ {
									m.StepsLeft = b - 1
									Fn1062(m, aI)
									a = m.M
									b = m.StepsLeft
								} else {
								}
								if B == 25542640 {
								} else {
									m.StepsLeft = b - 1
									Fn1062(m, B)
									a = m.M
									b = m.StepsLeft
								}
							}
						}
						dr = 0
						*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(dr)
						m.StepsLeft = b - 1
						Fn8478(m, aD, z+44)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					ds = 0
					*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(ds)
					*(*int32)(unsafe.Add(a, uint32(d)+76)) = 25543456
					*(*int32)(unsafe.Add(a, uint32(d))) = 25906540
					bK = d + 76
					dt = m.G0
					O = dt - 32
					m.G0 = O
					bL = *(*int32)(unsafe.Add(a, _consts[93]))
					if bL == 0 {
						*(*int32)(unsafe.Add(a, uint32(O)+28)) = 0
						m.StepsLeft = b - 1
						du = Fn8475(m, O+28)
						a = m.M
						b = m.StepsLeft
						aJ = du
					} else {
						aJ = bL
					}
					if bK == aJ {
					} else {
						aK = d + 80
						dv = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
						if dv != 2 {
						} else {
							C = *(*int32)(unsafe.Add(a, uint32(bK)+28))
							if C == 0 {
							} else {
								aL = *(*int32)(unsafe.Add(a, uint32(C)+8))
								bM = 0
								if base.B2i32(aL == bM)|base.B2i32(aL == 25542640) == bM {
									m.StepsLeft = b - 1
									Fn1062(m, aL)
									a = m.M
									b = m.StepsLeft
								} else {
								}
								aM = *(*int32)(unsafe.Add(a, uint32(C)+4))
								bN = 0
								if base.B2i32(aM == bN)|base.B2i32(aM == 25542640) == bN {
									m.StepsLeft = b - 1
									Fn1062(m, aM)
									a = m.M
									b = m.StepsLeft
								} else {
								}
								if C == 25542640 {
								} else {
									m.StepsLeft = b - 1
									Fn1062(m, C)
									a = m.M
									b = m.StepsLeft
								}
							}
						}
						dw = 0
						*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(dw)
						m.StepsLeft = b - 1
						Fn8478(m, aK, aJ+4)
						a = m.M
						b = m.StepsLeft
					}
					m.G0 = O + 32
					*(*int32)(unsafe.Add(a, uint32(d)+836)) = 0
					g = 2
					*(*uint16)(unsafe.Add(a, uint32(d)+748)) = uint16(g)
					h = 25837860
					*(*int32)(unsafe.Add(a, uint32(d)+744)) = h
					*(*uint16)(unsafe.Add(a, uint32(d)+684)) = uint16(g)
					*(*int32)(unsafe.Add(a, uint32(d)+680)) = h
					*(*uint16)(unsafe.Add(a, uint32(d)+616)) = uint16(g)
					*(*int32)(unsafe.Add(a, uint32(d)+612)) = h
					*(*uint16)(unsafe.Add(a, uint32(d)+512)) = uint16(g)
					*(*int32)(unsafe.Add(a, uint32(d)+508)) = h
					*(*uint16)(unsafe.Add(a, uint32(d)+448)) = uint16(g)
					*(*int32)(unsafe.Add(a, uint32(d)+444)) = h
					*(*uint16)(unsafe.Add(a, uint32(d)+384)) = uint16(g)
					*(*int32)(unsafe.Add(a, uint32(d)+380)) = h
					*(*uint16)(unsafe.Add(a, uint32(d)+320)) = uint16(g)
					*(*int32)(unsafe.Add(a, uint32(d)+316)) = h
					*(*uint16)(unsafe.Add(a, uint32(d)+256)) = uint16(g)
					*(*int32)(unsafe.Add(a, uint32(d)+252)) = h
					*(*uint16)(unsafe.Add(a, uint32(d)+192)) = uint16(g)
					*(*int32)(unsafe.Add(a, uint32(d)+188)) = h
					*(*uint16)(unsafe.Add(a, uint32(d)+128)) = uint16(g)
					*(*int32)(unsafe.Add(a, uint32(d)+124)) = h
					R = 0
					*(*int64)(unsafe.Add(a, uint32(d)+116)) = R
					*(*int64)(unsafe.Add(a, uint32(d)+824)) = R
					*(*int64)(unsafe.Add(a, uint32(d)+816)) = R
					*(*int64)(unsafe.Add(a, uint32(d)+808)) = R
					m.StepsLeft = b - 1
					Fn10615(m, d, z)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(c)+324)) = d
			} else {
			}
			P = *(*int32)(unsafe.Add(a, uint32(c)+344))
			if P != 0 {
				aN = 0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					bO = aN + P
					D = *(*int32)(unsafe.Add(a, uint32(bO)))
					if D != 0 {
						dx = *(*int32)(unsafe.Add(a, uint32(D)+8))
						bP = dx - 1
						*(*int32)(unsafe.Add(a, uint32(D)+8)) = bP
						if bP == 0 {
							aO = *(*int32)(unsafe.Add(a, uint32(D)+12))
							if aO != 0 {
								aP = aO
							} else {
								aP = D
							}
							dy = *(*int32)(unsafe.Add(a, uint32(aP)))
							if aO != 0 {
								bQ = 12
							} else {
								bQ = 4
							}
							dz = *(*int32)(unsafe.Add(a, uint32(dy+bQ)))
							m.StepsLeft = b - 1
							m.T0[dz].(func(*base.Module, int32))(m, aP)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						*(*int32)(unsafe.Add(a, uint32(bO))) = 0
					} else {
					}
					bR = aN + 4
					if bR != 152 {
						aN = bR
						continue
					}
					break
					break
				}
				if P != 25542640 {
					m.StepsLeft = b - 1
					Fn1062(m, P)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				*(*int32)(unsafe.Add(a, uint32(c)+344)) = 0
			} else {
			}
			dA = *(*int32)(unsafe.Add(a, uint32(l0)+344))
			if dA == 0 {
			} else {
				aQ = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(152)))
				m.StepsLeft = b - 1
				E = Fn1061(m, aQ)
				a = m.M
				b = m.StepsLeft
				if E == 0 {
				} else {
					dB = int32(*(*uint8)(unsafe.Add(a, uint32(E-4))))
					bS = 0
					if base.B2i32(dB&3 == bS)|base.B2i32(aQ == bS) != 0 {
					} else {
						base.MemoryFill(m, E, int32(0), aQ)
					}
				}
				if E == 0 {
					*(*int32)(unsafe.Add(a, uint32(c)+344)) = 0
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+344)) = E
					Q = 0
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						dC = *(*int32)(unsafe.Add(a, uint32(l0)+344))
						F = *(*int32)(unsafe.Add(a, uint32(dC+Q)))
						dD = *(*int32)(unsafe.Add(a, uint32(c)+344))
						bT = dD + Q
						o = *(*int32)(unsafe.Add(a, uint32(bT)))
						if F == o {
						} else {
							if o == 0 {
							} else {
								dE = *(*int32)(unsafe.Add(a, uint32(o)+8))
								bU = dE - 1
								*(*int32)(unsafe.Add(a, uint32(o)+8)) = bU
								if bU != 0 {
								} else {
									aR = *(*int32)(unsafe.Add(a, uint32(o)+12))
									if aR != 0 {
										aS = aR
									} else {
										aS = o
									}
									dF = *(*int32)(unsafe.Add(a, uint32(aS)))
									if aR != 0 {
										bV = 12
									} else {
										bV = 4
									}
									dG = *(*int32)(unsafe.Add(a, uint32(dF+bV)))
									m.StepsLeft = b - 1
									m.T0[dG].(func(*base.Module, int32))(m, aS)
									a = m.M
									b = m.StepsLeft
								}
							}
							*(*int32)(unsafe.Add(a, uint32(bT))) = F
							if F == 0 {
							} else {
								dH = *(*int32)(unsafe.Add(a, uint32(F)+8))
								*(*int32)(unsafe.Add(a, uint32(F)+8)) = dH + 1
							}
						}
						bW = Q + 4
						if bW != 152 {
							Q = bW
							continue
						}
						break
						break
					}
				}
			}
			bX = 0
			*(*int32)(unsafe.Add(a, uint32(k)+12)) = bX
			bY = *(*int32)(unsafe.Add(a, uint32(c)+80))
			if bY == bX {
			} else {
				bZ = 0
				m.StepsLeft = b - 1
				aT = Fn899(m, bY, 25896052, 25895488, bZ)
				a = m.M
				b = m.StepsLeft
				if aT == bZ {
				} else {
					dI = *(*int32)(unsafe.Add(a, uint32(aT)))
					dJ = *(*int32)(unsafe.Add(a, uint32(dI)+156))
					m.StepsLeft = b - 1
					b0 = m.T0[dJ].(func(*base.Module, int32) int32)(m, aT)
					a = m.M
					b = m.StepsLeft
					if b0 == 0 {
					} else {
						m.StepsLeft = b - 1
						G = Fn1061(m, 16)
						a = m.M
						b = m.StepsLeft
						if G != 0 {
							*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
							*(*int64)(unsafe.Add(a, uint32(G))) = 2
							m.StepsLeft = b - 1
							Fn9850(m, G, c+284, b0, k+12)
							a = m.M
							b = m.StepsLeft
						} else {
						}
						*(*int32)(unsafe.Add(a, uint32(c)+348)) = G
					}
				}
			}
		}
	}
	m.G0 = k + 16
	m.StepsLeft = b
	return c
}
func Fn10611(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cp, c, cq, cr, aG, cs, aH, ct, aI, cu, cv, aJ, g, ab, F, aK int32
	var d, cw, f, cx, aL, o, G, ac, j, aM, ad, H, aN, aO, aP, aQ int32
	var ae, cy, cz, cA, aR, aS, aT, af, aU, e, aV, aW, aX, aY, ag, aZ int32
	var a0, a1, a2, ah, a3, a4, a5, a6, a7, ai, p, a8, I, cB, cC, a9 int32
	var aj, ba, w, k, J, bb, cD, bc, bd, x, be, bf, bg, n, ak, al int32
	var am, K, bh, cE, bi, cF, cG, cH, L, bj, bk, bl, h, y, bm, cI int32
	var N, cJ, cK, bn, cL, cM, cN, i, an, O, z, cO, ao, bo, ap, bp int32
	var q, bq, br, bs, aq, bt, A, bu, P, bv, Q, cP, bw, B, bx, by int32
	var R, cQ, bz, S, bA, ar, bB, cR, bC, cS, bD, as, at, cT, bE, au int32
	var T, U, bF, bG, bH, C, av, bI, aw, bJ, r, D, s, l, V, cU int32
	var cV, ax, cW, bK, cX, bL, ay, cY, bM, cZ, bN, az, W, aA, X, bO int32
	var bP, aB, bQ, t, bR, c0, bS, bT, bU, bV, bW, bX, aC, c1, c2, bY int32
	var c3, bZ, c4, b0, c5, aD, u, c6, b1, b2, b3, c7, b4, b5, c8, c9 int32
	var b6, aE, Y, Z, b7, b8, aF, E, b9, da, ca, cb, cc, cd, ce, db int32
	var aa, v, dc, cf, cg, ch, dd, de, ci, df, cj, dg, ck, dh, cl, di int32
	var dj, cm, dk, cn, dl, co int32
	_, _, _, _ = cx, c7, c8, dd
	cp = m.G0
	c = cp - 160
	m.G0 = c
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cq&4 == 0 {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aG = cr - 4
	cs = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = cs - 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	if aH != 0 {
		goto g
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aI = ct - 4
	if aI == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
g:
	cu = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(cu)
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cv {
		goto d
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if aJ&1 != 0 {
		goto p
	}
	g = l0 + 6
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = base.I32_extend16_s(aJ)
	aK = F & 2
	if aK != 0 {
		goto A
	}
	d = ab
B:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F < 0 {
		goto C
	}
	f = F >> 5
D:
	cx = 25906946
	aL = 2
	if base.B2i32(d == 0)|base.B2i32(f < -1) != 0 {
		goto a
	}
	if f&aL < 0 {
		goto E
	}
	e = int32(*(*uint16)(unsafe.Add(a, _consts[96])))
	if base.B2i32(e&-2048 == 55296)|1 == 0 {
		goto F
	}
	x = 4
	if f < 0 {
		goto G
	}
	if f < aL {
		goto a
	}
	bk = f << 1
	if bk == 2 {
		goto a
	}
	bl = d + bk
	h = d
	y = d + x
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = h + 2
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if cI != e {
		goto h
	}
	N = 2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(h+N))))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(N)+uint32(_consts[96]))))
	if cJ != cK {
		goto h
	}
	bn = N + 2
	if x != bn {
		N = bn
		goto I
	}
	if base.B2i32(e&64512 != 56320)|base.B2i32(d == h) == 0 {
		goto J
	}
K:
	if y == bl {
		i = h
		goto b
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(y-2))))
	if cM&-1024 != 55296 {
		i = h
		goto b
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if cN&64512 != 56320 {
		i = h
		goto b
	}
h:
	if bm != bl-x+2 {
		h = bm
		y = y + 2
		goto H
	}
a:
	i = 0
b:
	O = i
q:
	if O == 0 {
		goto p
	}
	z = (O - d) >> 1
	if 0 <= z {
		goto L
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
d:
	m.G0 = c + 160
	m.StepsLeft = b
	return
L:
	cO = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(cO)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25837860
	ao = f >> 31 & f
	if F&16 == 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25837860
	bq = g + ao<<1
O:
	br = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(br)
	bs = 0
	bt = bs
	A = br
	bu = bq
	P = bs
P:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bu
	if A&1 == 0 {
		goto Q
	}
	ar = -1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25837860
	if A&4 == 0 {
		goto i
	}
	bB = P - 4
	cR = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = cR - 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	if bC != 0 {
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bD = cS - 4
	if bD == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
i:
	if ar < 0 {
		goto e
	}
	as = 1
	at = ar + as
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	au = base.I32_extend16_s(bE)
	if au < 0 {
		goto S
	}
	T = au >> 5
T:
	if at < T {
		goto U
	}
	U = T
V:
	if bE&17 == 0 {
		goto W
	}
X:
	bG = 0
	D = bG
	s = bG
	l = as
	V = g + U<<1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+38)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+42)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+100)))
	if cU&4 == 0 {
		goto r
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ax = cV - 4
	cW = *(*int32)(unsafe.Add(a, uint32(ax)))
	bK = cW - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bK
	if bK != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
r:
	*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(l)
	if l&2 == 0 {
		goto Y
	}
	bL = base.I32_extend16_s(l) >> 5 << 1
	if bL != 0 {
		goto Z
	}
aa:
	if l&4 == 0 {
		goto e
	}
	ay = s - 4
	cY = *(*int32)(unsafe.Add(a, uint32(ay)))
	bM = cY - 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bM
	if bM != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
e:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	az = base.I32_extend16_s(bN)
	if az < 0 {
		goto ab
	}
	W = az >> 5
ac:
	aA = W >> 31 & W
	X = z + 2
	if bN&17 == 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25837860
	bR = g + aA<<1
af:
	c0 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(c0)
	bS = 0
	bU = bR
	bV = bS
	bW = bS
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bV
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bU
	bX = 0
	m.StepsLeft = b - 1
	aC = Fn8750(m, l1, c+32, bX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25837860
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if c1&4 == bX {
		goto k
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bY = c2 - 4
	c3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = c3 - 1
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	if bZ != 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b0 = c4 - 4
	if b0 == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, b0)
	a = m.M
	b = m.StepsLeft
k:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(c)+100)))
	if aD < 0 {
		goto ah
	}
	u = aD >> 5
ai:
	if u != 0 {
		goto aj
	}
ak:
	b4 = 25906952
	b5 = 0
	m.StepsLeft = b - 1
	c8 = Fn8749(m, aC, b4, b5, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b4
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	aE = base.I32_extend16_s(b6)
	if aE < b5 {
		goto al
	}
	Y = aE >> 5
am:
	if X < Y {
		goto an
	}
	Z = Y
ao:
	if b6&17 == 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25837860
	b9 = g + Z<<1
ar:
	da = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(da)
	ca = 0
	cc = ca
	cd = b9
	ce = ca
as:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cc
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ce
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cd
	db = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(c)+36)))
	if aa < 0 {
		goto at
	}
	v = aa >> 5
au:
	if v != 0 {
		goto av
	}
	ci = aa
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25837860
	if ci&4 == 0 {
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cj = df - 4
	dg = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = dg - 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	if ck != 0 {
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cl = dh - 4
	if cl == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25837860
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c)+100)))
	if di&4 == 0 {
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+112))
	cm = dj - 4
	dk = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = dk - 1
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	if cn != 0 {
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+112))
	co = dl - 4
	if co == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, co)
	a = m.M
	b = m.StepsLeft
	goto d
A:
	d = g
	goto B
C:
	f = cw
	goto D
m:
	O = an
	goto q
E:
	o = int32(*(*uint16)(unsafe.Add(a, _consts[96])))
	if o == 0 {
		an = d
		goto m
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	ac = int32(*(*uint16)(unsafe.Add(a, _consts[97])))
	if ac|base.B2i32(o&63488 == 55296) == 0 {
		goto ax
	}
	if G&65535 == 0 {
		goto a
	}
	j = d
	aM = G
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = j + 2
	if aM&65535 != o {
		goto n
	}
	if ac != 0 {
		goto az
	}
	ae = ad
aA:
	if base.B2i32(o&64512 != 56320)|base.B2i32(d == j) == 0 {
		goto aB
	}
aC:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(ae-2))))
	if cz&64512 != 55296 {
		i = j
		goto b
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if cA&64512 != 56320 {
		i = j
		goto b
	}
n:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if aR != 0 {
		j = ad
		aM = aR
		goto ay
	}
	goto a
aD:
	aS = d
	aT = G
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT&65535 == 0 {
		goto a
	}
	af = aS + 2
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if aU != o {
		aS = af
		aT = aU
		goto aE
	}
	i = af
	goto b
ax:
	if G&65535 != o {
		goto aD
	}
	an = d
	goto m
az:
	H = 2
	aN = ac
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(j+H))))
	if aO == 0 {
		goto a
	}
	if aO != aN&65535 {
		goto n
	}
	aP = H + 2
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(H)+uint32(_consts[97]))))
	if aQ != 0 {
		H = aP
		aN = aQ
		goto aF
	}
	ae = j + aP
	goto aA
aB:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(j-2))))
	if cy&64512 == 55296 {
		goto n
	}
	goto aC
F:
	if f < 0 {
		goto aG
	}
	if f == 0 {
		goto a
	}
	J = d
	bb = f << 1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if e == cD {
		an = J
		goto m
	}
	bc = 2
	bd = bb - bc
	if bd != 0 {
		J = J + bc
		bb = bd
		goto aH
	}
	goto a
aG:
	if e&63488 != 55296 {
		goto aI
	}
	a0 = 0
	if d == a0 {
		k = a0
		goto c
	}
	a1 = 0
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if a2 == a1 {
		k = a1
		goto c
	}
	ah = d + 2
	if a2 == e {
		goto aJ
	}
	a5 = 0
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if a6 == a5 {
		k = a5
		goto c
	}
	a7 = a6
	ai = e & 56320
aK:
	p = d
	a8 = a7
	I = ah
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 != e {
		goto s
	}
	if ai == 55296 {
		goto aM
	}
	if ai != 56320 {
		k = I
		goto c
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if cB&64512 == 55296 {
		goto s
	}
	k = I
c:
	O = k
	goto q
f:
	k = w
	goto c
aI:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if aV == e {
		w = d
		goto f
	}
	aW = d
	aX = aV
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = 0
	if aX == aY {
		k = aY
		goto c
	}
	ag = aW + 2
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if aZ != e {
		aW = ag
		aX = aZ
		goto aN
	}
	w = ag
	goto f
aJ:
	a3 = 55296
	if e&56320 != a3 {
		w = d
		goto f
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if a4&64512 == 56320 {
		a7 = a4
		ai = a3
		goto aK
	}
	w = d
	goto f
aO:
	k = 0
	goto c
t:
	ba = 2
	if aj != 0 {
		p = p + ba
		a8 = aj
		I = I + ba
		goto aL
	}
	goto aO
aM:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(p+4))))
	if a9&64512 == 56320 {
		aj = a9
		goto t
	}
	w = p + 2
	goto f
s:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(p+4))))
	aj = cC
	goto t
G:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if be == 0 {
		goto a
	}
	bf = d + x
	bg = be
	n = d
	ak = d + 2
	al = bf
	am = bf - 2
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg&65535 != e {
		goto o
	}
	K = 2
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(n+K))))
	if bh == 0 {
		goto a
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(K)+uint32(_consts[96]))))
	if bh != cE {
		goto o
	}
	bi = K + 2
	if x != bi {
		K = bi
		goto aQ
	}
	if base.B2i32(d == n)|base.B2i32(e&64512 != 56320) == 0 {
		goto aR
	}
aS:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if cG&64512 != 55296 {
		i = n
		goto b
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if cH&64512 != 56320 {
		i = n
		goto b
	}
o:
	L = 2
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if bj != 0 {
		bg = bj
		n = n + L
		ak = ak + L
		al = al + L
		am = am + L
		goto aP
	}
	goto a
aR:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(n-2))))
	if cF&64512 == 55296 {
		goto o
	}
	goto aS
J:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(h-2))))
	if cL&64512 == 55296 {
		goto h
	}
	goto K
aT:
	if uint32(q) <= 1023 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	aq = 65512
aV:
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(aq)
	bt = q
	A = aq
	bu = ap
	P = ap
	goto P
u:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25837860
	ap = bo + ao<<1
	bp = f - ao
	if z < bp {
		goto aW
	}
	q = bp
aX:
	if 0 <= q {
		goto aT
	}
	bq = ap
	goto O
M:
	if aK != 0 {
		bo = g
		goto u
	}
	if ab != 0 {
		bo = ab
		goto u
	}
	goto N
aW:
	q = z
	goto aX
aU:
	aq = q<<5 | 8
	goto aV
Q:
	bv = 0
	if A&2 != 0 {
		goto aY
	}
	Q = P
aZ:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bw = base.I32_extend16_s(A)
	if bw < 0 {
		goto a0
	}
	B = bw >> 5
a1:
	if B <= 0 {
		S = bv
		goto v
	}
	bx = 1
	by = B >> 31 & B
	R = B << (uint(bx) % 32)
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(R+(by<<(uint(bx)%32)+Q-2)))))
	if cQ != 72 {
		goto a3
	}
	S = by<<1 + Q + R - 2
v:
	if S != 0 {
		goto a4
	}
	bA = -1
a5:
	ar = bA
	goto R
aY:
	Q = c + 38
	goto aZ
a0:
	B = cP
	goto a1
a3:
	bz = R - 2
	if bz != 0 {
		R = bz
		goto a2
	}
	S = bv
	goto v
a4:
	bA = (S - Q) >> 1
	goto a5
S:
	T = cT
	goto T
U:
	U = at
	goto V
w:
	C = bH + U<<1
	av = z - at
	bI = T - U
	if av < bI {
		goto a6
	}
	aw = bI
a7:
	bJ = 0
	if bJ <= av {
		goto a8
	}
	r = bJ
a9:
	if r < 0 {
		goto ba
	}
	if uint32(r) <= 1023 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+34)) = r
	D = aw
	s = C
	l = 65512
	V = C
	goto j
W:
	if au&2 != 0 {
		bH = g
		goto w
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bF != 0 {
		bH = bF
		goto w
	}
	goto X
a6:
	aw = av
	goto a7
a8:
	r = aw
	goto a9
ba:
	D = 0
	s = 0
	l = as
	V = C
	goto j
bb:
	D = r
	s = C
	l = r<<5 | 8
	V = C
	goto j
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = s
	if 0 <= base.I32_extend16_s(l) {
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+34))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = cX
	goto e
Z:
	base.MemoryCopy(m, c+102, c+32, bL)
	goto aa
ab:
	W = cZ
	goto ac
bc:
	if uint32(t) <= 1023 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	bT = 65512
be:
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(bT)
	bU = aB
	bV = t
	bW = aB
	goto ag
x:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25837860
	aB = bP + aA<<1
	bQ = W - aA
	if X < bQ {
		goto bf
	}
	t = bQ
bg:
	if 0 <= t {
		goto bc
	}
	bR = aB
	goto af
ad:
	if az&2 != 0 {
		bP = g
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bO != 0 {
		bP = bO
		goto x
	}
	goto ae
bf:
	t = X
	goto bg
bd:
	bT = t<<5 | 8
	goto be
ah:
	u = c5
	goto ai
aj:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aD&2 != 0 {
		goto bh
	}
	b1 = c6
bi:
	b2 = 0
	if b2 < u {
		goto bj
	}
	b3 = b2
bk:
	m.StepsLeft = b - 1
	c7 = Fn8749(m, aC, b1, u>>31&u, b3)
	a = m.M
	b = m.StepsLeft
	goto ak
bh:
	b1 = c + 102
	goto bi
bj:
	b3 = u
	goto bk
al:
	Y = c9
	goto am
an:
	Z = X
	goto ao
y:
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(cb)
	cc = E
	cd = aF
	ce = aF
	goto as
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	cb = 65512
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25837860
	aF = b8 + Z<<1
	E = Y - Z
	if E < 0 {
		b9 = aF
		goto ar
	}
	if 1023 < uint32(E) {
		goto bl
	}
	cb = E<<5 | 8
	goto y
ap:
	if aE&2 != 0 {
		goto bm
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b7 != 0 {
		b8 = b7
		goto z
	}
	goto aq
bm:
	b8 = g
	goto z
at:
	v = db
	goto au
av:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aa&2 != 0 {
		goto bn
	}
	cf = dc
bo:
	cg = 0
	if cg < v {
		goto bp
	}
	ch = cg
bq:
	m.StepsLeft = b - 1
	dd = Fn8749(m, aC, cf, v>>31&v, ch)
	a = m.M
	b = m.StepsLeft
	de = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
	ci = de
	goto aw
bn:
	cf = c + 38
	goto bo
bp:
	ch = v
	goto bq
}
func Fn10628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	X := m.StepsLeft
	a := m.M
	var R, bh, c, bi, h, bj, aj, C, bk, ak, aD, aE, bl, Y, aF, D int32
	var Z, al, aG, bm, aH, bn, aI, aJ, aK, am, aL, an, aM, bo, aa, S int32
	var ao, bp, ap, bq, aN, aO, aq, br, aP, E, F, aQ, q, ab, b, ac int32
	var i, bs, aR, aS, f, bt, w, bu, aT, e, ar, aU, r, as, at, aV int32
	var G, au, av, aW, ad, aw, ax, aX, aY, aZ, ay, ae, bv, a0, a1, j int32
	var d, k, l, o, n, T, az, s, a2, H, g, p, t, u, v, x int32
	var a3, y, z, A, B, a4, a5, I, J, K, L, a6, U, V, aA, a7 int32
	var a8, af, ag, a9, ah, N, O, P, Q, ba, aB, ai, bw, bb, aC, bx int32
	var bc, bd, be, bf, bg, by, W int32
	var bz int64
	_, _, _ = bv, bw, bx
	R = 0
	bh = m.G0
	c = bh - 32
	m.G0 = c
	if l2 != 0 {
		goto x
	}
y:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aj < 0 {
		goto z
	}
	C = aj >> 5
A:
	if C <= h {
		goto B
	}
	if uint32(C) <= uint32(h) {
		goto C
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj&2 != 0 {
		goto D
	}
	ak = bk
E:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(ak+h<<1))))
	if aD&65503 == 90 {
		goto F
	}
	switch aD - 43 {
	case 0:
		aE = 1
		goto l
	default:
	case 2:
		goto G
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	W = R
g:
	m.G0 = c + 32
	m.StepsLeft = X
	return W
x:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bi)
	goto y
z:
	C = bj
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	W = R
	goto g
l:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	bl = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bl
	bz = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(c))) = bz
	Y = h + 1
	if C <= Y {
		goto j
	}
	aF = 2
	D = R
	Z = h + aF
	al = h<<1 + ak + aF
H:
	X--
	if X < 0 {
		X = base.StepsOut(m, X)
	}
	if uint32(C) <= uint32(Z-1) {
		aI = 65535
		goto m
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if aG != 58 {
		aI = aG
		goto m
	}
	if D == 0 {
		goto I
	}
	aH = c + D<<2
	bn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bn != -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aa = D
n:
	if C <= Z {
		goto h
	}
	if aa < 3 {
		D = aa
		Z = Z + 1
		al = al + 2
		goto H
	}
h:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 24 <= ao {
		goto J
	}
	ap = ao * 3600000
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bq != 2 {
		E = S
		F = ap
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 59 < aN {
		E = S
		F = ap
		goto d
	}
	aO = S + 3
	aq = aN*60000 + ap
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if br != 2 {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 59 < aP {
		goto L
	}
	E = S + 6
	F = aP*1000 + aq
d:
	q = E + Y
	ab = F
M:
	if q-h <= 3 {
		goto N
	}
	bf = ab
	bg = q
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bg
	if l2 != 0 {
		goto P
	}
Q:
	W = bf * aE
	goto g
G:
	aE = -1
	goto l
D:
	ak = l0 + 6
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h + 1
	W = R
	goto g
j:
	aQ = -1
	if Y == aQ {
		q = aQ
		ab = R
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	W = 0
	goto g
m:
	aJ = D << 2
	aK = c + aJ
	am = *(*int32)(unsafe.Add(a, uint32(aK)))
	if am == -1 {
		goto h
	}
	aL = aI - 48
	if 10 <= uint32(aL&65535) {
		goto R
	}
	an = aL
S:
	if an < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = am + 1
	aM = c + 16 + aJ
	bo = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bo*10 + an
	aa = D + base.B2i32(0 < am)
	goto n
I:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm != 0 {
		aa = 0
		goto n
	}
	goto j
R:
	an = -1
	goto S
J:
	bp = base.I32_div_u_s(ao, int32(10))
	E = 1
	F = bp * 3600000
	goto d
K:
	E = aO
	F = aq
	goto d
L:
	E = aO
	F = aq
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25808856
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	b = 0
	ac = c + 16
	i = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	aS = base.I32_extend16_s(aR)
	if aS < b {
		goto T
	}
	f = aS >> 5
U:
	if base.B2i32(f <= i)|base.B2i32(uint32(f) <= uint32(i)) != 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aR&2 != 0 {
		goto V
	}
	w = bt
W:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(w+i<<1))))
	aT = bu - 48
	if 10 <= uint32(aT&65535) {
		goto X
	}
	e = aT
Y:
	if e < 0 {
		goto o
	}
	ar = i + 1
	if base.B2i32(f <= ar)|base.B2i32(uint32(f) <= uint32(ar)) != 0 {
		goto p
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(w+ar<<1))))
	if uint32((aU-58)&65535) < 65526 {
		goto p
	}
	r = aU - 48
	as = 2
	at = i + as
	if base.B2i32(f <= at)|base.B2i32(uint32(f) <= uint32(at)) != 0 {
		j = r
		d = as
		k = b
		l = b
		o = b
		n = b
		goto a
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(w+at<<1))))
	if uint32((aV-58)&65535) < 65526 {
		j = r
		d = as
		k = b
		l = b
		o = b
		n = b
		goto a
	}
	G = aV - 48
	au = 3
	av = i + au
	if base.B2i32(f <= av)|base.B2i32(uint32(f) <= uint32(av)) != 0 {
		j = r
		d = au
		k = G
		l = b
		o = b
		n = b
		goto a
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(w+av<<1))))
	if uint32((aW-58)&65535) < 65526 {
		j = r
		d = au
		k = G
		l = b
		o = b
		n = b
		goto a
	}
	ad = aW - 48
	aw = 4
	ax = i + aw
	if base.B2i32(f <= ax)|base.B2i32(uint32(f) <= uint32(ax)) != 0 {
		j = r
		d = aw
		k = G
		l = b
		o = b
		n = ad
		goto a
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(w+ax<<1))))
	if uint32((aX-58)&65535) < 65526 {
		j = r
		d = aw
		k = G
		l = b
		o = b
		n = ad
		goto a
	}
	aY = aX - 48
	aZ = 5
	ay = i + aZ
	if base.B2i32(f <= ay)|base.B2i32(uint32(f) <= uint32(ay)) != 0 {
		j = r
		d = aZ
		k = G
		l = aY
		o = b
		n = ad
		goto a
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(w+ay<<1))))
	bv = base.B2i32(uint32((ae-58)&65535) < 65526)
	if uint32((ae-58)&65535) < 65526 {
		goto Z
	}
	a0 = ae - 48
aa:
	if uint32((ae-58)&65535) < 65526 {
		goto ab
	}
	a1 = 6
ac:
	j = r
	d = a1
	k = G
	l = aY
	o = a0
	n = ad
a:
	T = 10
	az = n*T + l
	s = j*T + k
	a2 = l*T + o
	H = k*T + n
	g = e*T + j
	p = 0
	switch d - 1 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	case 5:
		goto ai
	default:
		t = p
		u = p
		v = p
	}
b:
	if base.B2i32(23 < t)|base.B2i32(59 < u)|base.B2i32(60 <= v) == 0 {
		goto aj
	}
	if uint32(d) < 2 {
		goto c
	}
	x = 0
	switch d - 2 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	case 5:
		goto ap
	default:
		y = x
		z = x
		A = x
	}
e:
	if base.B2i32(23 < y)|base.B2i32(59 < z)|base.B2i32(60 <= A) == 0 {
		goto aq
	}
	B = 0
	a4 = d - 2
	switch a4 {
	case 0:
		goto c
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	case 4:
		goto au
	case 5:
		goto av
	default:
		I = B
		J = B
		K = B
	}
i:
	if base.B2i32(base.B2i32(23 < I)|base.B2i32(59 < J) == 0)&base.B2i32(K < 60) != 0 {
		N = I
		O = J
		P = K
		Q = a4
		goto f
	}
	if uint32(d) < 4 {
		goto c
	}
	L = 0
	switch d - 4 {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	default:
		U = L
		V = L
	}
k:
	if base.B2i32(23 < U)|base.B2i32(59 < V) == 0 {
		goto aA
	}
	aA = 0
	a7 = d - 4
	switch a7 {
	case 0:
		goto c
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	default:
		af = aA
		ag = aA
	}
q:
	if base.B2i32(23 < af)|base.B2i32(59 < ag) == 0 {
		N = af
		O = ag
		P = L
		Q = a7
		goto f
	}
	if uint32(d) < 6 {
		goto c
	}
	a9 = 0
	switch d - 6 {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
		ah = a9
	}
r:
	if 23 < ah {
		goto c
	}
	N = ah
	O = a9
	P = L
	Q = d - 5
f:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = i + Q
	ba = 60
	aB = ((N*ba+O)*ba + P) * 1000
s:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bw = base.B2i32(q < ai)
	if q < ai {
		goto aG
	}
	bb = ab
aH:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bx = base.B2i32(aC == -1)
	if aC == -1 {
		goto aI
	}
	bc = ab
aJ:
	if q < ai {
		goto aK
	}
	bd = q
aL:
	if aC == -1 {
		goto aM
	}
	be = q
aN:
	bf = bc
	bg = be
	goto O
p:
	j = 0
	d = 1
	k = b
	l = b
	o = b
	n = b
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = i
	aB = 0
	goto s
T:
	f = bs
	goto U
V:
	w = l0 + 6
	goto W
X:
	e = -1
	goto Y
Z:
	a0 = 0
	goto aa
ab:
	a1 = 5
	goto ac
ai:
	t = g
	u = H
	v = a2
	goto b
ah:
	t = e
	u = s
	v = az
	goto b
ag:
	t = g
	u = H
	v = p
	goto b
af:
	t = e
	u = s
	v = p
	goto b
ae:
	t = g
	u = p
	v = p
	goto b
ad:
	t = e
	u = p
	v = p
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = i
	aB = 0
	goto s
aj:
	N = t
	O = u
	P = v
	Q = d
	goto f
t:
	y = a3
	z = x
	A = x
	goto e
ak:
	a3 = e
	goto t
al:
	a3 = g
	goto t
am:
	y = e
	z = s
	A = x
	goto e
an:
	y = g
	z = H
	A = x
	goto e
ao:
	y = e
	z = s
	A = az
	goto e
ap:
	y = g
	z = H
	A = a2
	goto e
aq:
	N = y
	O = z
	P = A
	Q = d - 1
	goto f
u:
	I = a5
	J = B
	K = B
	goto i
ar:
	a5 = e
	goto u
as:
	a5 = g
	goto u
at:
	I = e
	J = s
	K = B
	goto i
au:
	I = g
	J = H
	K = B
	goto i
av:
	I = e
	J = s
	K = az
	goto i
v:
	U = a6
	V = L
	goto k
aw:
	a6 = e
	goto v
ax:
	a6 = g
	goto v
ay:
	U = e
	V = s
	goto k
az:
	U = g
	V = H
	goto k
aA:
	N = U
	O = V
	P = L
	Q = d - 3
	goto f
w:
	af = a8
	ag = aA
	goto q
aB:
	a8 = e
	goto w
aC:
	a8 = g
	goto w
aD:
	af = e
	ag = s
	goto q
aE:
	ah = e
	goto r
aF:
	ah = g
	goto r
aG:
	bb = aB
	goto aH
aI:
	bc = bb
	goto aJ
aK:
	bd = ai
	goto aL
aM:
	be = bd
	goto aN
P:
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(by)
	goto Q
}
func Fn10802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b0, b, X, n, h, x, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, b1, an, y, d, r, b2, b3, t, b4, z int32
	var ao, b5, ap, A, B, aq, C, ar, as, D, u, E, F, at, au, G int32
	var av, aw, ax, ay, az, aA, b6, aB, aC, b7, aD, l, f, H, v, aE int32
	var o, s, I, aF, aG, aH, aI, J, K, aJ, aK, aL, aM, b8, L, aN int32
	var N, aO, i, aP, b9, aQ, aR, O, aS, aT, aU, aV, P, Q, aW, aX int32
	var aY, aZ, a0, a1, p, g, q, ca, a2, a3, a4, cb, a5, a6, R, cc int32
	var a7, a8, a9, S, ba, cd, ce, cf, bb, T, bc, cg, bd, ch, be, ci int32
	var bf, cj, bg, ck, bh, cl, bi, cm, bj, cn, bk, co, bl, cp, bm, cq int32
	var bn, cr, bo, cs, bp, ct, cu, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, cv, bG int32
	var j, bH, k, bI, cw, cx, bJ, bK, bL, bM int64
	var bN, bO, bP, U, bQ, cy, cz, w, bR, bS, cA, cB, cC, cD, bT, bU float64
	var bV, bW, V, bX, bY, W, bZ float64
	_, _ = cf, cv
	e = 0
	j = 0
	b0 = m.G0
	b = b0 - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = j
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j
	bH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = e
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if X <= e {
		goto e
	}
	n = b + 128
	h = b + 52
	bN = float64(1)
	x = e
	Y = e
	Z = e
	aa = e
	ab = e
	ac = e
	ad = e
	ae = e
	af = e
	ag = e
	ah = e
	ai = e
	aj = e
	ak = e
	al = e
	am = e
	bO = bN
	bP = bN
	U = float64(0)
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = 2
	y = *(*int32)(unsafe.Add(a, uint32(b1+x<<(uint(an)%32))))
	d = *(*int32)(unsafe.Add(a, uint32(y)+8))
	r = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b2 = *(*int32)(unsafe.Add(a, _consts[100]))
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	t = *(*int32)(unsafe.Add(a, uint32(b2+b3<<(uint(an)%32))))
	if t != 0 {
		goto g
	}
	z = 0
h:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ao == 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ap = ao
	A = b5
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	aq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aq != 0 {
		goto j
	}
	C = 8637602
k:
	if z == 0 {
		goto l
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ar == 0 {
		goto m
	}
	as = 1
	D = C + as
	u = t
	E = z - as
	F = ar
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	at = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if base.B2i32(E == at)|(base.B2i32(F != au)|base.B2i32(au == at)) != 0 {
		ax = u
		ay = F
		goto o
	}
	G = 1
	av = u + G
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aw != 0 {
		D = D + G
		u = av
		E = E - G
		F = aw
		goto n
	}
	ax = av
	ay = 0
o:
	az = ax
	aA = ay
p:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	aB = aA - b6
q:
	if aB != 0 {
		goto r
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < b7 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aD != 0 {
		goto s
	}
	l = 8637602
t:
	m.StepsLeft = c - 1
	f = Fn1018(m, l)
	a = m.M
	c = m.StepsLeft
	k = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = k
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = k
	H = 0
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	bI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	if f <= H {
		goto u
	}
	v = f - 1
	if v == 0 {
		goto v
	}
	aE = 0
	o = aE
	s = aE
	I = 1
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aF = s + l
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	switch aG - 42 {
	case 0, 5:
		goto x
	default:
		L = o
		aN = aG
	}
y:
	if aN&255 == 47 {
		goto z
	}
	N = I
A:
	aO = s + 1
	if aO != v {
		o = L
		s = aO
		I = N
		goto w
	}
	i = L
	aP = N
B:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l+v))))
	switch b9 - 42 {
	case 0, 5:
		goto C
	default:
	}
	if i < f {
		goto D
	}
	aQ = f
E:
	aR = 0
	if aR <= i {
		goto F
	}
	O = aR
G:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l + O
	aS = f - O
	if f < aS {
		goto H
	}
	aT = aS
I:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	a0 = b + 112
J:
	cx = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	m.StepsLeft = c - 1
	Fn10804(m, b+24, b+8, aP, l3)
	a = m.M
	c = m.StepsLeft
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if a1 != 0 {
		goto K
	}
	p = 8637602
L:
	m.StepsLeft = c - 1
	g = Fn1018(m, p)
	a = m.M
	c = m.StepsLeft
	if 0 < g {
		goto M
	}
N:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = bJ
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bJ
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(a3)
	a4 = 8637602
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a4
	m.StepsLeft = c - 1
	bQ = Fn10893(m, b+120, p, g, b+112)
	a = m.M
	c = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cb == g {
		w = bQ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	w = bQ
c:
	ce = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ce {
		goto a
	}
	if r == 30 {
		goto d
	}
	cf = base.B2i32(uint32(r+59) < 8)
	if uint32(r+59) < 8 {
		goto O
	}
	bR = float64(10)
P:
	if uint32(r+59) < 8 {
		goto Q
	}
	bb = -30
R:
	T = bb + r
	bc = T >> 31
	m.StepsLeft = c - 1
	bS = Fn1579(m, bR, base.F64_convert_i32_u(T^bc-bc))
	a = m.M
	c = m.StepsLeft
	if 0 <= T {
		goto S
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_mul(bS, cB)
d:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bd = cg * d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bd
	ch = *(*int32)(unsafe.Add(a, uint32(b)+56))
	be = ch * d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = be
	ci = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bf = ci * d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf
	cj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bg = cj * d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	ck = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bh = ck * d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	cl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bi = cl * d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	cm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bj = cm * d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	cn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bk = cn * d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	co = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bl = co * d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	cp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bm = cp * d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	cq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bn = cq * d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	cr = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bo = cr * d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	cs = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bp = cs * d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	cC = *(*float64)(unsafe.Add(a, uint32(b)+32))
	cD = *(*float64)(unsafe.Add(a, uint32(b)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bq = bp + Y
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = bq
	br = bo + Z
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = br
	bs = bn + aa
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bs
	bt = bm + ab
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bt
	bu = bl + ac
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bu
	bv = bk + ad
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bv
	bw = bj + ae
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bw
	bx = bi + af
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bx
	by = bh + ag
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = by
	bz = bg + ah
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bz
	bA = bf + ai
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bA
	bB = be + aj
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bB
	bC = bd + ak
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bC
	bD = d*cu + al
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bD
	bE = d*ct + am
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bE
	bF = d >> 31
	bT = base.F64_convert_i32_u(d ^ bF - bF)
	m.StepsLeft = c - 1
	bU = Fn1579(m, cD, bT)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	bV = Fn1579(m, cC, bT)
	a = m.M
	c = m.StepsLeft
	cv = base.B2i32(d < 0)
	if d < 0 {
		goto T
	}
	bW = bV
U:
	V = base.F64_mul(bO, bW)
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = V
	if d < 0 {
		goto V
	}
	bX = bU
W:
	bY = base.F64_mul(bP, bX)
	*(*float64)(unsafe.Add(a, uint32(l0))) = bY
	if base.F64_lt(w, U) != 0 {
		goto X
	}
	W = w
Y:
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = W
	bG = x + 1
	if bG != X {
		x = bG
		Y = bq
		Z = br
		aa = bs
		ab = bt
		ac = bu
		ad = bv
		ae = bw
		af = bx
		ag = by
		ah = bz
		ai = bA
		aj = bB
		ak = bC
		al = bD
		am = bE
		bO = V
		bP = bY
		U = W
		goto f
	}
	bZ = V
Z:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	if bM == 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_mul(bZ, base.F64_convert_i64_u(bM))
a:
	m.G0 = b + 160
	m.StepsLeft = c
	return
e:
	bZ = float64(1)
	goto Z
g:
	m.StepsLeft = c - 1
	b4 = Fn1018(m, t)
	a = m.M
	c = m.StepsLeft
	z = b4
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto a
j:
	C = aq
	goto k
l:
	aB = 0
	goto q
m:
	az = t
	aA = 0
	goto p
r:
	aC = ap - 1
	if aC != 0 {
		ap = aC
		A = A + 4
		goto i
	}
	goto b
s:
	l = aD
	goto t
v:
	i = 0
	aP = 1
	goto B
x:
	if o < f {
		goto aa
	}
	aH = f
ab:
	aI = 0
	if aI <= o {
		goto ac
	}
	J = aI
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l + J
	K = s - o
	aJ = f - J
	if K < aJ {
		goto ae
	}
	aK = aJ
af:
	aL = 0
	if aL <= K {
		goto ag
	}
	aM = aL
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	cw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cw
	m.StepsLeft = c - 1
	Fn10804(m, b+24, b+16, I, l3)
	a = m.M
	c = m.StepsLeft
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	L = s + 1
	aN = b8
	goto y
aa:
	aH = o
	goto ab
ac:
	J = aH
	goto ad
ae:
	aK = K
	goto af
ag:
	aM = aK
	goto ah
z:
	N = -1
	goto A
C:
	if i < f {
		goto ai
	}
	aU = f
aj:
	aV = 0
	if aV <= i {
		goto ak
	}
	P = aV
al:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l + P
	Q = v - i
	aW = f - P
	if Q < aW {
		goto am
	}
	aX = aW
an:
	aY = 0
	if aY <= Q {
		goto ao
	}
	aZ = aY
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aZ
	a0 = b + 120
	goto J
D:
	aQ = i
	goto E
F:
	O = aQ
	goto G
H:
	aT = f
	goto I
ai:
	aU = i
	goto aj
ak:
	P = aU
	goto al
am:
	aX = Q
	goto an
ao:
	aZ = aX
	goto ap
aq:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = bK
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bK
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(a5)
	a6 = 8637602
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a6
	if q < g {
		goto ar
	}
	R = g
as:
	m.StepsLeft = c - 1
	cy = Fn10893(m, b+120, p, R, b+112)
	a = m.M
	c = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R != cc {
		goto at
	}
au:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = bL
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bL
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(a7)
	a8 = 8637602
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a8
	a9 = q + 1
	if a9 < g {
		goto av
	}
	S = g
aw:
	ba = g - S
	m.StepsLeft = c - 1
	cz = Fn10893(m, b+120, p+S, ba, b+112)
	a = m.M
	c = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ba != cd {
		goto ax
	}
ay:
	w = base.F64_div(cy, cz)
	goto c
K:
	p = a1
	goto L
M:
	q = 0
az:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(q+p))))
	if ca == 47 {
		goto aq
	}
	a2 = q + 1
	if g != a2 {
		q = a2
		goto az
	}
	goto N
ar:
	R = q
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	goto au
av:
	S = a9
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	goto ay
O:
	bR = float64(1024)
	goto P
Q:
	bb = 60
	goto R
S:
	cA = *(*float64)(unsafe.Add(a, uint32(b)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_mul(bS, cA)
	goto d
T:
	bW = bU
	goto U
V:
	bX = bV
	goto W
X:
	W = U
	goto Y
}
func Fn10820(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ce, ev, g, cf, cg, ew, aL, E, ex, aM, ch, ci, cj, ck, cl, aN int32
	var aj, ak, ey, cm, ez, al, eA, i, aO, aP, cn, aQ, aR, am, co, aS int32
	var eB, eC, I, aT, eD, eE, cp, cq, cr, X, eF, d, cs, r, c, ct int32
	var eG, t, eH, aU, cu, cv, cw, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, an, ao, eU, eV, aV, eW, cx, cy, eX, aW, eY, cz, aX int32
	var cA, eZ, cB, ap, aY, cC, aZ, cD, e0, e1, cE, n, e2, cF, a0, aq int32
	var e3, cG, cH, cI, ar, as, at, e4, cJ, au, e5, cK, cL, cM, cN, a1 int32
	var e6, a2, cO, e7, av, cP, cQ, cR, z, e8, u, e9, a3, cS, cT, cU int32
	var fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, a4, fm, a5, J int32
	var cV, fn, fo, v, cW, cX, f, cY, fp, Y, fq, cZ, fr, aw, a6, c0 int32
	var a7, c1, fs, c2, ft, fu, fv, fw, fx, c3, fy, fz, fA, fB, fC, fD int32
	var fE, e, h, fF, ax, fG, fH, Z, fI, fJ, fK, fL, fM, fN, fO, fP int32
	var fQ, w, fR, K, o, fS, ay, fT, fU, aa, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, x, L, p, f4, az, f5, f6, ab, f7, f8, f9, ga, gb int32
	var gc, gd, ge, gf, y, k, l, gg, q, A, c4, a8, a9, gh, ac, gi int32
	var ba, bb, gj, c5, bc, c6, c7, gk, c8, bd, c9, da, gl, db, be, dc int32
	var aA, gm, bf, bg, gn, dd, bh, de, bi, gp, bj, bk, gq, df, bl, dg int32
	var dh, N, O, P, di, F, ad, bm, bn, gr, dj, bo, gs, dk, bp, dl int32
	var gt, bq, br, gu, dm, bs, dn, do, dp, dq, dr, ds, gv, gw, gx, gy int32
	var dt, bt, du, B, dv, bu, bv, gz, ae, gA, bw, bx, gB, dw, by, dx int32
	var dy, gC, dz, bz, dA, dB, gD, dC, bA, dD, aB, gE, bB, bC, gF, dE int32
	var bD, dF, bE, gG, bF, bG, gH, dG, bH, dH, dI, Q, R, S, dJ, G int32
	var af, bI, bJ, gI, dK, bK, gJ, dL, bL, dM, gK, bM, bN, gL, dN, bO int32
	var dO, dP, dQ, dR, dS, dT, gM, gN, gO, gP, dU, bP, dV, gQ, T, s int32
	var bQ, dW, gR, dX, gS, gT, gU, aC, gV, gW, gX, j, U, dY, aD, gY int32
	var dZ, bR, d0, aE, d1, d2, gZ, g0, g1, V, d3, aF, g2, d4, bS, d5 int32
	var aG, d6, d7, g3, g4, g5, g6, g7, bT, g8, d8, bU, g9, ha, C, hb int32
	var d9, hc, ea, eb, ec, W, ed, ee, ag, ef, ah, hd, aH, D, bV, bW int32
	var ai, eg, he, bX, eh, hf, hg, bY, bZ, ei, ej, hh, ek, aI, hi, hj int32
	var hk, hl, H int32
	var b0, aJ, b1, b2, aK, b3 float64
	var el, em, b4, en, b5, b6, eo, ep, b7, b8, hm, eq, er, b9, es, ca int64
	var cb, et, eu, cc, cd, hn int64
	_, _, _, _ = eP, eT, fh, fl
	ce = 0
	ev = m.G0
	g = ev - 320
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+304)) = ce
	cf = 1
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if cg&cf == ce {
		goto Y
	}
	aN = cf
Z:
	*(*int32)(unsafe.Add(a, uint32(g)+304)) = aN
	aj = aN
s:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = g + 32
	if base.B2i32(aj == -124)|base.B2i32(ak < aj) != 0 {
		H = ak
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, _consts[101]))
	if ey == 0 {
		goto aa
	}
	eD = *(*int32)(unsafe.Add(a, _consts[102]))
	if 0 < eD {
		H = ak
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, _consts[103]))
	cp = eE
ab:
	cq = g + 32
	m.StepsLeft = b - 1
	cr = Fn8593(m, cp, cq)
	a = m.M
	b = m.StepsLeft
	if cr != 0 {
		H = cr
		goto e
	}
	X = 0
	eF = m.G0
	d = eF - 224
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = X
	cs = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+160)) = uint16(cs)
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 25837860
	r = d + 220
	m.StepsLeft = b - 1
	c = Fn8848(m, X, X, 25910087, cs, r)
	a = m.M
	b = m.StepsLeft
	ct = 25910110
	eG = m.G0
	t = eG - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ct
	if r == X {
		goto f
	}
	eH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 0 < eH {
		goto f
	}
	if c == 0 {
		goto ac
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(aU&-268435456 != 536870912)&base.B2i32(aU&-536870912 != 1073741824) == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 17
f:
	m.G0 = t + 16
	m.StepsLeft = b - 1
	an = Fn10816(m, l0, r)
	a = m.M
	b = m.StepsLeft
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d)+160)))
	if an != 0 {
		goto ae
	}
af:
	if ao&4 == 0 {
		goto t
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aV = eV - 4
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	cx = eW - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cx
	if cx != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, aV)
	a = m.M
	b = m.StepsLeft
t:
	cy = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+160)) = uint16(cy)
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = 0
	aZ = cy
ag:
	cD = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if cD < e0 {
		V = cD
		goto m
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+164))
	cE = base.I32_extend16_s(aZ)
	if cE < 0 {
		goto ah
	}
	n = cE >> 5
ai:
	if 129 < n {
		goto aj
	}
	if n <= 0 {
		goto u
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aZ&2 != 0 {
		goto ak
	}
	cF = e2
al:
	a0 = n>>31&n<<1 + cF
	if n&1 != 0 {
		goto am
	}
	cH = a0
	cI = d + 16
an:
	if n == 1 {
		goto u
	}
	ar = cH
	as = cI
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if uint32(at) <= 127 {
		goto ap
	}
aq:
	cJ = 0
ar:
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(cJ)
	au = int32(*(*uint16)(unsafe.Add(a, uint32(ar+2))))
	if uint32(au) <= 127 {
		goto as
	}
at:
	cK = 0
au:
	cL = as + 1
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(cK)
	if n+d+15 != cL {
		ar = ar + 4
		as = as + 2
		goto ao
	}
	cM = 129
	if n == cM {
		a2 = cM
		goto v
	}
u:
	cN = 0
	if cN < n {
		goto av
	}
	a1 = cN
aw:
	e6 = 0
	*(*uint8)(unsafe.Add(a, uint32(a1+(d+16)))) = uint8(e6)
	a2 = a1
v:
	cO = d + 16
	e7 = 0
	*(*uint8)(unsafe.Add(a, uint32(a2+cO))) = uint8(e7)
	av = cO
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if cP != 47 {
		goto ay
	}
	g1 = 58
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(g1)
az:
	av = av + 1
	goto ax
Y:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = base.I32_extend16_s(cg)
	if aL < 0 {
		goto aA
	}
	E = aL >> 5
aB:
	if uint32(E-130) < 4294967167 {
		goto w
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aL&2 != 0 {
		goto aC
	}
	aM = ex
aD:
	ch = g + 32
	if aM == ch {
		goto w
	}
	ci = E << 1
	if ci == 0 {
		goto x
	}
	base.MemoryCopy(m, ch, aM, ci)
x:
	if uint32(E) <= 128 {
		goto aE
	}
	if E == 129 {
		goto aF
	}
	cl = 15
aG:
	aN = cl
	goto Z
w:
	cj = 0
	if E < cj {
		aj = cj
		goto s
	}
	goto x
aA:
	E = ew
	goto aB
aC:
	aM = l0 + 6
	goto aD
aE:
	ck = 0
	*(*uint16)(unsafe.Add(a, uint32(g+32+E<<1))) = uint16(ck)
	aj = ck
	goto s
aF:
	cl = -124
	goto aG
e:
	m.G0 = g + 320
	m.StepsLeft = b
	return H
aa:
	*(*int32)(unsafe.Add(a, _consts[16])) = 1363
	*(*int32)(unsafe.Add(a, _consts[101])) = 1
	*(*int32)(unsafe.Add(a, _consts[104])) = 6563
	cm = 0
	ez = 4
	al = g + 304
	eA = *(*int32)(unsafe.Add(a, uint32(al)))
	if eA <= cm {
		goto aH
	}
aI:
	I = 0
y:
	*(*int32)(unsafe.Add(a, _consts[103])) = I
	aT = *(*int32)(unsafe.Add(a, uint32(g)+304))
	if aT <= 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = aT
	*(*int32)(unsafe.Add(a, _consts[103])) = 0
	H = ak
	goto e
aH:
	m.StepsLeft = b - 1
	i = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4745
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 4744
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(ez)
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1056964608
	aO = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aO
	aP = aO * 12
	if aP == 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	aQ = Fn1061(m, aP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ == 0 {
		goto aM
	}
	aR = aQ
aN:
	am = aR
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(am))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(am+8))) = 0
	co = am + 12
	if uint32(co) < uint32(aP+aR) {
		am = co
		goto aO
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aS
	eB = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+49)) = uint8(eB)
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(aO), float32(0.5)))
	eC = *(*int32)(unsafe.Add(a, uint32(al)))
	if aS < eC {
		goto z
	}
	I = i
	goto y
aK:
	*(*int32)(unsafe.Add(a, uint32(al))) = 7
	I = 0
	goto y
z:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto aI
aM:
	*(*int32)(unsafe.Add(a, uint32(al))) = 7
	goto z
aL:
	cn = 25542640
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	aR = cn
	goto aN
aJ:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 4771
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 6564
	*(*int32)(unsafe.Add(a, _consts[102])) = aT
	cp = I
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	goto f
ad:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = t + 8
	m.StepsLeft = b - 1
	cw = Fn8891(m, cu+20, aU, t+4, cv)
	a = m.M
	b = m.StepsLeft
	if cw == -1 {
		goto aP
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	eS = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	eT = Fn8846(m, cu, cw, eQ, -1, eR, eS, 0, c, r)
	a = m.M
	b = m.StepsLeft
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(r))) = 2
	goto f
aP:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ct
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if eI == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	eJ = Fn8856(m, c, cv, t+12, r)
	a = m.M
	b = m.StepsLeft
	eK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 0 < eK {
		goto A
	}
	eL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	eO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	eP = Fn8846(m, eJ, eL, eM, -1, eN, eO, 0, c, r)
	a = m.M
	b = m.StepsLeft
	goto f
aQ:
	if ao&16 == 0 {
		goto aR
	}
	cC = ao
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	aZ = cC
	goto ag
ae:
	eU = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if eU <= 0 {
		goto aQ
	}
	goto af
aR:
	if ao&4 == 0 {
		goto B
	}
	eX = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aW = eX - 4
	eY = *(*int32)(unsafe.Add(a, uint32(aW)))
	cz = eY - 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cz
	if cz != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
B:
	aX = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = aX + 2
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(aX+an))))
	if eZ != 0 {
		aX = cA
		goto aT
	}
	cB = 1
	ap = (cA - 2) >> (uint(cB) % 32)
	if ap <= 1023 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = ap
	aY = 65512
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = an
	*(*uint16)(unsafe.Add(a, uint32(d)+160)) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = ap + cB
	cC = aY
	goto aS
aU:
	aY = ap<<5 | 8
	goto aV
m:
	if c == 0 {
		goto n
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d3 != 0 {
		goto aW
	}
aX:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d5 = 0
	if base.B2i32(bS == d5)|base.B2i32(bS == 25542640) == d5 {
		goto aY
	}
aZ:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d6 = 0
	if base.B2i32(aG == 25542640)|base.B2i32(aG == d6)|base.B2i32(aG == c+20) == d6 {
		goto a0
	}
a1:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = d7
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d7
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(g3 != 19700503) != 0 {
		goto n
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if g4 != 19641227 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
n:
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+220))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	if g6&4 == 0 {
		goto C
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bT = g7 - 4
	g8 = *(*int32)(unsafe.Add(a, uint32(bT)))
	d8 = g8 - 1
	*(*int32)(unsafe.Add(a, uint32(bT))) = d8
	if d8 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
C:
	if g5 <= 0 {
		goto a2
	}
	bU = 0
	if V == bU {
		C = bU
		goto D
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(V)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	m.StepsLeft = b - 1
	m.T0[ha].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	C = bU
D:
	m.G0 = d + 224
	if C == 0 {
		H = X
		goto e
	}
	hb = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	d9 = Fn8593(m, hb, cq)
	a = m.M
	b = m.StepsLeft
	if d9 != 0 {
		goto o
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ea = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ea < 0 {
		goto a3
	}
	eb = ea >> 5
a4:
	ec = 1
	W = eb + ec
	ed = W << (uint(ec) % 32)
	if ed == 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	ee = Fn1061(m, ed)
	a = m.M
	b = m.StepsLeft
	if ee == 0 {
		goto o
	}
	ag = ee
a6:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ag
	ef = g + 28
	ah = g + 304
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aH < 0 {
		goto a7
	}
	D = aH >> 5
a8:
	bV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 0 < bV {
		goto p
	}
	bW = 1
	if aH&bW|base.B2i32(W < 0) != 0 {
		aI = bW
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ef)))
	if ai != 0 {
		goto a9
	}
	eg = W
ba:
	if eg != 0 {
		aI = bW
		goto q
	}
	if base.B2i32(W < D)|base.B2i32(D <= 0) != 0 {
		bY = ai
		bZ = bV
		goto E
	}
	he = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aH&2 != 0 {
		goto bb
	}
	bX = he
bc:
	if bX == ai {
		bY = ai
		bZ = bV
		goto E
	}
	eh = D << 1
	if eh != 0 {
		goto bd
	}
be:
	hf = *(*int32)(unsafe.Add(a, uint32(ah)))
	hg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bY = hg
	bZ = hf
E:
	ei = 0
	if base.B2i32(D < ei)|base.B2i32(ei < bZ) != 0 {
		goto p
	}
	if uint32(D) < uint32(W) {
		goto bf
	}
	if W == D {
		goto bg
	}
	ek = 15
bh:
	aI = ek
q:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI
p:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	hi = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(g)+312)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+308)) = C
	m.StepsLeft = b - 1
	Fn8594(m, g+316, hi, g+16, g+12, 3, ah)
	a = m.M
	b = m.StepsLeft
	hj = *(*int32)(unsafe.Add(a, uint32(g)+304))
	if 0 < hj {
		goto o
	}
	H = C
	goto e
ah:
	n = e1
	goto ai
aj:
	a2 = n
	goto v
ak:
	cF = d + 162
	goto al
am:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	if uint32(aq) <= 127 {
		goto bi
	}
bj:
	cG = 0
bk:
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(cG)
	cH = a0 + 2
	cI = d + 16 | 1
	goto an
bi:
	e3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>3)&8188)+uint32(_consts[95])))
	if int32(uint32(e3)>>(uint(aq)%32))&1 != 0 {
		cG = aq
		goto bk
	}
	goto bj
ap:
	e4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>3)&8188)+uint32(_consts[95])))
	if int32(uint32(e4)>>(uint(at)%32))&1 != 0 {
		cJ = at
		goto ar
	}
	goto aq
as:
	e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>3)&8188)+uint32(_consts[95])))
	if int32(uint32(e5)>>(uint(au)%32))&1 != 0 {
		cK = au
		goto au
	}
	goto at
av:
	a1 = n
	goto aw
ay:
	if cP != 0 {
		goto az
	}
	cQ = 16
	cR = d + cQ
	z = d + 220
	e8 = m.G0
	u = e8 - cQ
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cR
	if z == 0 {
		goto g
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 < e9 {
		goto g
	}
	if c == 0 {
		goto bl
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(a3&-268435456 != 536870912)&base.B2i32(a3&-536870912 != 1073741824) == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 17
g:
	m.G0 = u + 16
	a4 = 0
	fm = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if a4 < fm {
		V = a4
		goto m
	}
	a5 = 0
	J = a4
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		goto bo
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	fo = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if fo-1 <= fn {
		j = a5
		U = J
		goto j
	}
	v = a5
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = 25910176
	cX = 25910128
	f = d + 220
	cY = 0
	fp = m.G0
	Y = fp - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cY
	if f == cY {
		e = v
		goto d
	}
	fq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < fq {
		e = v
		goto d
	}
	if c == 0 {
		goto bq
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if cZ == fr-1 {
		goto br
	}
	aw = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aw
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	c0 = int32(uint32(a6) >> 28)
	if 14 < uint32(c0) {
		e = v
		goto d
	}
	a7 = int32(1) << (uint(c0) % 32)
	if a7&16579 == 0 {
		goto bs
	}
	m.StepsLeft = b - 1
	fw = Fn8839(m, v, c, f)
	a = m.M
	b = m.StepsLeft
	e = fw
d:
	m.G0 = Y + 16
	h = 0
	fF = m.G0
	ax = fF - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = h
	if f == h {
		w = h
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < fG {
		w = h
		goto a
	}
	if e == 0 {
		goto bt
	}
	fH = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if fH <= h {
		goto bu
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+88))
	switch int32(uint32(Z) >> 28) {
	case 0, 6:
		goto bv
	case 1, 7, 14:
		goto bw
	case 2, 4, 5:
		goto bx
	case 3:
		goto by
	case 8, 9:
		goto bz
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	w = h
a:
	m.G0 = ax + 16
	if e == 0 {
		k = cW
		l = cX
		goto F
	}
	fR = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if fR != 3 {
		k = cW
		l = cX
		goto F
	}
	K = 1
	o = 0
	fS = m.G0
	ay = fS - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = o
	if f == o {
		x = o
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < fT {
		x = o
		goto b
	}
	if e == 0 {
		goto bA
	}
	fU = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if fU <= K {
		goto bB
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+88))
	switch int32(uint32(aa) >> 28) {
	case 0, 6:
		goto bC
	case 1, 7, 14:
		goto bD
	case 2, 4, 5:
		goto bE
	case 3:
		goto bF
	case 8, 9:
		goto bG
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	x = o
b:
	m.G0 = ay + 16
	L = 2
	p = 0
	f4 = m.G0
	az = f4 - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = p
	if f == p {
		y = p
		goto c
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < f5 {
		y = p
		goto c
	}
	if e == 0 {
		goto bH
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if f6 <= L {
		goto bI
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+88))
	switch int32(uint32(ab) >> 28) {
	case 0, 6:
		goto bJ
	case 1, 7, 14:
		goto bK
	case 2, 4, 5:
		goto bL
	case 3:
		goto bM
	case 8, 9:
		goto bN
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	y = p
c:
	m.G0 = az + 16
	k = y
	l = x
F:
	gg = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < gg {
		goto G
	}
	q = d + 220
	A = 0
	b0 = float64(0)
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if A < c4 {
		aJ = b0
		goto k
	}
	a8 = A
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = a8 + 2
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(l+a8))))
	if gh != 0 {
		a8 = a9
		goto bO
	}
	switch (a9-2)>>1 - 10 {
	case 0, 6:
		goto bP
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 3
	b1 = float64(0)
H:
	B = 0
	b2 = float64(0)
	dv = *(*int32)(unsafe.Add(a, uint32(q)))
	if B < dv {
		aK = b2
		goto l
	}
	bu = B
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = bu + 2
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(k+bu))))
	if gz != 0 {
		bu = bv
		goto bQ
	}
	switch (bv-2)>>1 - 10 {
	case 0, 6:
		goto bR
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 3
	b3 = float64(0)
I:
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < gQ {
		goto G
	}
	m.StepsLeft = b - 1
	T = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto bS
	}
	*(*float64)(unsafe.Add(a, uint32(T)+16)) = b3
	*(*float64)(unsafe.Add(a, uint32(T)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(T))) = w
	if J != 0 {
		aC = J
		goto J
	}
	m.StepsLeft = b - 1
	s = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto bT
	}
	bQ = 0
	dW = d + 220
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bQ
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 6565
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bQ
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = 25857440
	gR = *(*int32)(unsafe.Add(a, uint32(dW)))
	if gR <= bQ {
		goto bU
	}
K:
	gS = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if gS <= 0 {
		aC = s
		goto J
	}
	gT = *(*int32)(unsafe.Add(a, uint32(s)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	m.StepsLeft = b - 1
	m.T0[gU].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
bV:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	j = e
	U = 0
j:
	if j == 0 {
		goto r
	}
	dY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if dY != 0 {
		goto bW
	}
bX:
	bR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d0 = 0
	if base.B2i32(bR == d0)|base.B2i32(bR == 25542640) == d0 {
		goto bY
	}
bZ:
	aE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d1 = 0
	if base.B2i32(aE == 25542640)|base.B2i32(aE == d1)|base.B2i32(aE == j+20) == d1 {
		goto b0
	}
b1:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = d2
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d2
	gZ = *(*int32)(unsafe.Add(a, uint32(j)+96))
	if base.B2i32(j == 25542640)|base.B2i32(gZ != 19700503) != 0 {
		goto r
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(j)+100))
	if g0 != 19641227 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
r:
	V = U
	goto m
bl:
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	goto g
bm:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = u + 8
	m.StepsLeft = b - 1
	cU = Fn8891(m, cS+20, a3, u+4, cT)
	a = m.M
	b = m.StepsLeft
	if cU == -1 {
		goto b2
	}
	fi = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fk = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	fl = Fn8846(m, cS, cU, fi, -1, fj, fk, 0, c, z)
	a = m.M
	b = m.StepsLeft
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(z))) = 2
	goto g
b2:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cR
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if fa == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	fb = Fn8856(m, c, cT, u+12, z)
	a = m.M
	b = m.StepsLeft
	fc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 < fc {
		goto L
	}
	fd = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fg = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	fh = Fn8846(m, fb, fd, fe, -1, ff, fg, 0, c, z)
	a = m.M
	b = m.StepsLeft
	goto g
bo:
	cV = 0
	j = cV
	U = cV
	goto j
b3:
	j = e
	U = J
	goto j
bq:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	e = v
	goto d
br:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8
	e = v
	goto d
b4:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = 12
	m.StepsLeft = b - 1
	fy = Fn8892(m, fx+20, a6, aw, Y+c3)
	a = m.M
	b = m.StepsLeft
	fz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	fC = *(*int32)(unsafe.Add(a, uint32(c+c3)))
	fD = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	fE = Fn8846(m, fz, fy, fA, fB, fC, fD, 0, v, f)
	a = m.M
	b = m.StepsLeft
	e = fE
	goto d
bs:
	if a7&52 != 0 {
		goto b4
	}
	if a7&768 == 0 {
		e = v
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	fs = Fn8894(m, c1+20, a6, aw)
	a = m.M
	b = m.StepsLeft
	c2 = 0
	ft = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fu = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	fv = Fn8846(m, c1, fs, c2, aw, ft, fu, c2, v, f)
	a = m.M
	b = m.StepsLeft
	e = fv
	goto d
bt:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	w = h
	goto a
bu:
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	w = h
	goto a
bw:
	*(*int32)(unsafe.Add(a, uint32(f))) = 17
	w = h
	goto a
by:
	m.StepsLeft = b - 1
	fQ = Fn8843(m, e, Z, h, h, f)
	a = m.M
	b = m.StepsLeft
	w = fQ
	goto a
bz:
	fN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	fO = Fn8894(m, fN+20, Z, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fP = Fn8843(m, e, fO, h, h, f)
	a = m.M
	b = m.StepsLeft
	w = fP
	goto a
bx:
	fK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	fL = Fn8892(m, fK+20, Z, h, ax+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fM = Fn8843(m, e, fL, h, h, f)
	a = m.M
	b = m.StepsLeft
	w = fM
	goto a
bv:
	fI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	fJ = Fn8876(m, fI+20, Z, h)
	a = m.M
	b = m.StepsLeft
	w = fJ
	goto a
bA:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	x = o
	goto b
bB:
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	x = o
	goto b
bD:
	*(*int32)(unsafe.Add(a, uint32(f))) = 17
	x = o
	goto b
bF:
	m.StepsLeft = b - 1
	f3 = Fn8843(m, e, aa, K, o, f)
	a = m.M
	b = m.StepsLeft
	x = f3
	goto b
bG:
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	f1 = Fn8894(m, f0+20, aa, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f2 = Fn8843(m, e, f1, K, o, f)
	a = m.M
	b = m.StepsLeft
	x = f2
	goto b
bE:
	fX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	fY = Fn8892(m, fX+20, aa, K, ay+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fZ = Fn8843(m, e, fY, K, o, f)
	a = m.M
	b = m.StepsLeft
	x = fZ
	goto b
bC:
	fV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	fW = Fn8876(m, fV+20, aa, o)
	a = m.M
	b = m.StepsLeft
	x = fW
	goto b
bH:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	y = p
	goto c
bI:
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	y = p
	goto c
bK:
	*(*int32)(unsafe.Add(a, uint32(f))) = 17
	y = p
	goto c
bM:
	m.StepsLeft = b - 1
	gf = Fn8843(m, e, ab, L, p, f)
	a = m.M
	b = m.StepsLeft
	y = gf
	goto c
bN:
	gc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	gd = Fn8894(m, gc+20, ab, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ge = Fn8843(m, e, gd, L, p, f)
	a = m.M
	b = m.StepsLeft
	y = ge
	goto c
bL:
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	ga = Fn8892(m, f9+20, ab, L, az+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gb = Fn8843(m, e, ga, L, p, f)
	a = m.M
	b = m.StepsLeft
	y = gb
	goto c
bJ:
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	f8 = Fn8876(m, f7+20, ab, p)
	a = m.M
	b = m.StepsLeft
	y = f8
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = 0
	gW = *(*int32)(unsafe.Add(a, uint32(c)+104))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if gW < gX-1 {
		v = e
		goto bp
	}
	goto b3
M:
	*(*int32)(unsafe.Add(a, uint32(q))) = 3
	b1 = float64(0)
	goto H
k:
	b1 = aJ
	goto H
bP:
	ac = -1
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	ba = gi - 48
	if 10 <= uint32(ba&65535) {
		goto b5
	}
	bb = ba
b6:
	if bb < 0 {
		N = 0
		O = ac
		P = A
		goto h
	}
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	c5 = gj - 48
	if 10 <= uint32(c5&65535) {
		goto b7
	}
	bc = c5
b8:
	if bc < 0 {
		N = ba
		O = ac
		P = A
		goto h
	}
	c6 = 10
	c7 = bc + bb*c6
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	c8 = gk - 48
	if uint32(c6) <= uint32(c8&65535) {
		goto b9
	}
	bd = c8
ca:
	if bd < 0 {
		N = c7
		O = ac
		P = A
		goto h
	}
	c9 = 10
	da = bd + c7*c9
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	db = gl - 48
	if uint32(c9) <= uint32(db&65535) {
		goto cb
	}
	be = db
cc:
	if be < 0 {
		N = da
		O = ac
		P = A
		goto h
	}
	dc = 10
	aA = be + da*dc
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(l)+10)))
	bf = gm - 48
	if uint32(dc) <= uint32(bf&65535) {
		goto cd
	}
	bg = bf
ce:
	if bg < 0 {
		dg = 0
		goto N
	}
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(l)+12)))
	dd = gn - 48
	if 10 <= uint32(dd&65535) {
		goto cf
	}
	bh = dd
cg:
	if bh < 0 {
		dg = bf
		goto N
	}
	de = 10
	bi = bh + bg*de - 1
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	bj = gp - 48
	if uint32(de) <= uint32(bj&65535) {
		goto ch
	}
	bk = bj
ci:
	if bk < 0 {
		N = aA
		O = bi
		P = A
		goto h
	}
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(l)+18)))
	df = gq - 48
	if 10 <= uint32(df&65535) {
		goto cj
	}
	bl = df
ck:
	if bl < 0 {
		N = aA
		O = bi
		P = bj
		goto h
	}
	F = aA
	ad = c4
	bm = bi
	bn = bl + bk*10
O:
	if a9 != 34 {
		goto cl
	}
	if 0 < ad {
		aJ = b0
		goto k
	}
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(l)+22)))
	dj = gr - 48
	if 10 <= uint32(dj&65535) {
		goto cm
	}
	bo = dj
cn:
	if bo < 0 {
		goto M
	}
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(l)+24)))
	dk = gs - 48
	if 10 <= uint32(dk&65535) {
		goto co
	}
	bp = dk
cp:
	if bp < 0 {
		goto M
	}
	dl = 10
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(l)+28)))
	bq = gt - 48
	if uint32(dl) <= uint32(bq&65535) {
		goto cq
	}
	br = bq
cr:
	if br < 0 {
		dn = 0
		goto P
	}
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(l)+30)))
	dm = gu - 48
	if 10 <= uint32(dm&65535) {
		goto cs
	}
	bs = dm
ct:
	if bs < 0 {
		dn = bq
		goto P
	}
	dp = bs + br*10
	dq = ad
cu:
	dr = dq
	el = base.I64_extend_i32_u((bp + bo*dl) * 3600000)
	em = base.I64_extend_i32_u(dp * 60000)
cv:
	if 0 < dr {
		aJ = b0
		goto k
	}
	b4 = base.I64_extend_i32_u(F) - 1
	en = b4 * 365
	if F == 0 {
		goto cw
	}
	ds = base.I32_wrap_i64(b4)
	gv = base.I32_div_u_s(ds, int32(400))
	b5 = base.I64_extend_i32_u(gv) + (en + int64(uint64(b4)>>2)&1073741823) + 1721423
	gw = base.I32_div_u_s(ds, int32(100))
	b6 = base.I64_extend_i32_u(gw)
	if F&3 != 0 {
		b7 = b5
		b8 = b6
		bt = 0
		goto Q
	}
	gx = base.I32_rem_u_s(F, int32(100))
	if gx == 0 {
		eo = b5
		ep = b6
		goto R
	}
	b7 = b5
	b8 = b6
	bt = 12
Q:
	du = 1
	hm = int64(*(*int16)(unsafe.Add(a, uint32(bt<<(uint(du)%32)+bm<<(uint(du)%32))+uint32(_consts[106]))))
	aJ = base.F64_convert_i64_s(em + el + (hm+(base.I64_extend_i32_u(bn)+b7-b8))*86400000 - 210866630400000)
	goto k
h:
	di = 3
	*(*int32)(unsafe.Add(a, uint32(q))) = di
	F = N
	ad = di
	bm = O
	bn = P
	goto O
b5:
	bb = ac
	goto b6
b7:
	bc = -1
	goto b8
b9:
	bd = -1
	goto ca
cb:
	be = -1
	goto cc
N:
	dh = 3
	*(*int32)(unsafe.Add(a, uint32(q))) = dh
	F = aA
	ad = dh
	bm = dg - 1
	bn = A
	goto O
cd:
	bg = -1
	goto ce
cf:
	bh = -1
	goto cg
ch:
	bk = -1
	goto ci
cj:
	bl = -1
	goto ck
cl:
	dr = ad
	el = 0
	em = 0
	goto cv
cm:
	bo = -1
	goto cn
co:
	bp = -1
	goto cp
P:
	do = 3
	*(*int32)(unsafe.Add(a, uint32(q))) = do
	dp = dn
	dq = do
	goto cu
cq:
	br = -1
	goto cr
cs:
	bs = -1
	goto ct
R:
	gy = base.I32_rem_u_s(F, int32(400))
	if gy != 0 {
		goto cx
	}
	dt = 12
cy:
	b7 = eo
	b8 = ep
	bt = dt
	goto Q
cw:
	eo = en + 1721421
	ep = -1
	goto R
cx:
	dt = 0
	goto cy
S:
	*(*int32)(unsafe.Add(a, uint32(q))) = 3
	b3 = float64(0)
	goto I
l:
	b3 = aK
	goto I
bR:
	ae = -1
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	bw = gA - 48
	if 10 <= uint32(bw&65535) {
		goto cz
	}
	bx = bw
cA:
	if bx < 0 {
		Q = 0
		R = ae
		S = B
		goto i
	}
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	dw = gB - 48
	if 10 <= uint32(dw&65535) {
		goto cB
	}
	by = dw
cC:
	if by < 0 {
		Q = bw
		R = ae
		S = B
		goto i
	}
	dx = 10
	dy = by + bx*dx
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	dz = gC - 48
	if uint32(dx) <= uint32(dz&65535) {
		goto cD
	}
	bz = dz
cE:
	if bz < 0 {
		Q = dy
		R = ae
		S = B
		goto i
	}
	dA = 10
	dB = bz + dy*dA
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	dC = gD - 48
	if uint32(dA) <= uint32(dC&65535) {
		goto cF
	}
	bA = dC
cG:
	if bA < 0 {
		Q = dB
		R = ae
		S = B
		goto i
	}
	dD = 10
	aB = bA + dB*dD
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(k)+10)))
	bB = gE - 48
	if uint32(dD) <= uint32(bB&65535) {
		goto cH
	}
	bC = bB
cI:
	if bC < 0 {
		dH = 0
		goto T
	}
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(k)+12)))
	dE = gF - 48
	if 10 <= uint32(dE&65535) {
		goto cJ
	}
	bD = dE
cK:
	if bD < 0 {
		dH = bB
		goto T
	}
	dF = 10
	bE = bD + bC*dF - 1
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	bF = gG - 48
	if uint32(dF) <= uint32(bF&65535) {
		goto cL
	}
	bG = bF
cM:
	if bG < 0 {
		Q = aB
		R = bE
		S = B
		goto i
	}
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(k)+18)))
	dG = gH - 48
	if 10 <= uint32(dG&65535) {
		goto cN
	}
	bH = dG
cO:
	if bH < 0 {
		Q = aB
		R = bE
		S = bF
		goto i
	}
	G = aB
	af = dv
	bI = bE
	bJ = bH + bG*10
U:
	if bv != 34 {
		goto cP
	}
	if 0 < af {
		aK = b2
		goto l
	}
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(k)+22)))
	dK = gI - 48
	if 10 <= uint32(dK&65535) {
		goto cQ
	}
	bK = dK
cR:
	if bK < 0 {
		goto S
	}
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(k)+24)))
	dL = gJ - 48
	if 10 <= uint32(dL&65535) {
		goto cS
	}
	bL = dL
cT:
	if bL < 0 {
		goto S
	}
	dM = 10
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(k)+28)))
	bM = gK - 48
	if uint32(dM) <= uint32(bM&65535) {
		goto cU
	}
	bN = bM
cV:
	if bN < 0 {
		dO = 0
		goto V
	}
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(k)+30)))
	dN = gL - 48
	if 10 <= uint32(dN&65535) {
		goto cW
	}
	bO = dN
cX:
	if bO < 0 {
		dO = bM
		goto V
	}
	dQ = bO + bN*10
	dR = af
cY:
	dS = dR
	eq = base.I64_extend_i32_u((bL + bK*dM) * 3600000)
	er = base.I64_extend_i32_u(dQ * 60000)
cZ:
	if 0 < dS {
		aK = b2
		goto l
	}
	b9 = base.I64_extend_i32_u(G) - 1
	es = b9 * 365
	if G == 0 {
		goto c0
	}
	dT = base.I32_wrap_i64(b9)
	gM = base.I32_div_u_s(dT, int32(400))
	ca = base.I64_extend_i32_u(gM) + (es + int64(uint64(b9)>>2)&1073741823) + 1721423
	gN = base.I32_div_u_s(dT, int32(100))
	cb = base.I64_extend_i32_u(gN)
	if G&3 != 0 {
		cc = ca
		cd = cb
		bP = 0
		goto W
	}
	gO = base.I32_rem_u_s(G, int32(100))
	if gO == 0 {
		et = ca
		eu = cb
		goto X
	}
	cc = ca
	cd = cb
	bP = 12
W:
	dV = 1
	hn = int64(*(*int16)(unsafe.Add(a, uint32(bP<<(uint(dV)%32)+bI<<(uint(dV)%32))+uint32(_consts[106]))))
	aK = base.F64_convert_i64_s(er + eq + (hn+(base.I64_extend_i32_u(bJ)+cc-cd))*86400000 - 210866630400000)
	goto l
i:
	dJ = 3
	*(*int32)(unsafe.Add(a, uint32(q))) = dJ
	G = Q
	af = dJ
	bI = R
	bJ = S
	goto U
cz:
	bx = ae
	goto cA
cB:
	by = -1
	goto cC
cD:
	bz = -1
	goto cE
cF:
	bA = -1
	goto cG
T:
	dI = 3
	*(*int32)(unsafe.Add(a, uint32(q))) = dI
	G = aB
	af = dI
	bI = dH - 1
	bJ = B
	goto U
cH:
	bC = -1
	goto cI
cJ:
	bD = -1
	goto cK
cL:
	bG = -1
	goto cM
cN:
	bH = -1
	goto cO
cP:
	dS = af
	eq = 0
	er = 0
	goto cZ
cQ:
	bK = -1
	goto cR
cS:
	bL = -1
	goto cT
V:
	dP = 3
	*(*int32)(unsafe.Add(a, uint32(q))) = dP
	dQ = dO
	dR = dP
	goto cY
cU:
	bN = -1
	goto cV
cW:
	bO = -1
	goto cX
X:
	gP = base.I32_rem_u_s(G, int32(400))
	if gP != 0 {
		goto c1
	}
	dU = 12
c2:
	cc = et
	cd = eu
	bP = dU
	goto W
c0:
	et = es + 1721421
	eu = -1
	goto X
c1:
	dU = 0
	goto c2
bS:
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = 7
	j = e
	U = J
	goto j
bT:
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = 7
	goto bV
J:
	m.StepsLeft = b - 1
	Fn8933(m, aC, T, d+220)
	a = m.M
	b = m.StepsLeft
	gV = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if gV <= 0 {
		a5 = e
		J = aC
		goto bn
	}
	j = e
	U = aC
	goto j
bU:
	m.StepsLeft = b - 1
	dX = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dX
	if dX != 0 {
		*(*int32)(unsafe.Add(a, uint32(s)+8)) = 8
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = 7
	goto K
bW:
	aD = dY
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	*(*int32)(unsafe.Add(a, uint32(aD)+64)) = gY - 1
	dZ = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if dZ != 0 {
		aD = dZ
		goto c3
	}
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn1062(m, bR)
	a = m.M
	b = m.StepsLeft
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto b1
aW:
	aF = d3
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aF)+64))
	*(*int32)(unsafe.Add(a, uint32(aF)+64)) = g2 - 1
	d4 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if d4 != 0 {
		aF = d4
		goto c4
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	goto a1
a2:
	C = V
	goto D
o:
	hk = *(*int32)(unsafe.Add(a, uint32(C)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	m.StepsLeft = b - 1
	m.T0[hl].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	H = d9
	goto e
a3:
	eb = hc
	goto a4
a5:
	ag = 25542640
	goto a6
a7:
	D = hd
	goto a8
a9:
	eg = 0
	goto ba
bb:
	bX = l0 + 6
	goto bc
bd:
	base.MemoryCopy(m, ai, bX, eh)
	goto be
bf:
	ej = 0
	*(*uint16)(unsafe.Add(a, uint32(bY+D<<1))) = uint16(ej)
	hh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if hh == -124 {
		aI = ej
		goto q
	}
	goto p
bg:
	ek = -124
	goto bh
}
func Fn11138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, cQ, cR, W, X, Y, Z, aa, ab, ac, ad, ae, a0, cS, cT, cU float64
	var cV, e, a1, af, t, u, ag, a2, cW, cX, cY, a3, a4, a5, a6, ah int32
	var a7, cZ, c0, g, ai, aj, ak, G, al, a8, v, w, am, a9, c1, c2 int32
	var c3, ba, bb, bc, bd, an, x, j, k, y, be, c4, c5, ao, bf, bg int32
	var c6, bh, H, z, l, ap, bi, c7, c8, c9, bj, bk, bl, bm, aq, bn int32
	var da, db, bo, bp, bq, A, br, dc, dd, de, bs, n, bt, bu, df, c int32
	var I, ar, dg, bv, bw, bx, dh, di, by, as, o, bz, bA, dj, at, bB int32
	var bC, dk, au, av, bD, aw, ax, dl, dm, bE, dn, do, dp, J, h, bF int32
	var ay, bG, bH, bI, bJ, bK, bL, p, bM, bN, bO, bP, bQ, bR, dq, d int32
	var K, az, dr, bS, bT, bU, ds, dt, bV, aA, q, bW, bX, du, aB, bY int32
	var bZ, dv, aC, aD, b0, aE, aF, dw, dx, L, N, aG, b1, b2, dy, b3 int32
	var b4, B, b5, b6, C, dz, b7, O, aH, aI, aJ, b8, b9, ca, cb, aK int32
	var cc, cd, aL, ce, cf, aM, P, aN, dA, dB, r, dC, dD, aO, dE, dF int32
	var dG, aP, cg, ch, dH, ci, cj, f, ck, aQ, Q, cl, dI, cm, D, R int32
	var S, cn, aR, dJ, s, co, cp, aS, dK, cq, dL, aT, cr, dM, cs, aU int32
	var dN, ct, cu, cv, cw, aV, dO, cx, dP, cy, cz, cA, i, dQ, cB, dR int32
	var cC, dS, cD, cE, cF, cG, E, dT, dU, dV, cH, cI, cJ, cK, dW, dX int32
	var dY, cL, F, dZ, d0, d1, cM, cN, T, cO, d2, d3, d4, cP, d5, d6 int32
	var U int32
	var aW, aX, aY, aZ int64
	V = float64(0)
	cV = m.G0
	e = cV - 16
	m.G0 = e
	if 9 < uint32(l1-48) {
		g = l1
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(a1) < uint32(af) {
		goto G
	}
H:
	a7 = l0 - l5
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	c0 = cZ | 1
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(c0)
	J = -1
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if uint32(l3) < uint32(h) {
		goto I
	}
	a0 = V
J:
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = a0
	L = J
	N = 0
l:
	if L == -1 {
		cL = N
		goto m
	}
	aG = L
	b1 = 0
	b2 = N
K:
	if uint32(aG) <= 127 {
		goto L
	}
	b3 = l0 + 92
	b4 = 0
	B = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if uint32(b5) <= uint32(B) {
		goto M
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	C = b6 & 255
	if 0 <= b6 {
		goto N
	}
	b7 = C & 224
	if b7 == 192 {
		goto O
	}
	if C&240 == 224 {
		goto P
	}
	if C&248 != 240 {
		goto b
	}
	O = 3
	aH = 65536
	aI = b4
	aJ = 7
n:
	b8 = B + 1
	if b5-b8 < O {
		goto b
	}
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(b8))))
	if -65 < b9 {
		goto b
	}
	ca = C & aJ
	cb = ca << 6
	aK = cb | b9&63
	if b7 == 192 {
		goto Q
	}
	cc = int32(*(*int8)(unsafe.Add(a, uint32(B)+2)))
	if -65 < cc {
		goto b
	}
	cd = aK << 6
	aL = cd | cc&63
	if aI != 0 {
		goto R
	}
	ce = int32(*(*int8)(unsafe.Add(a, uint32(B)+3)))
	if -65 < ce {
		goto b
	}
	cf = aL << 6
	aM = aL
	P = cf | ce&63
	aN = cf
o:
	if base.B2i32(aM&32736 == 864)|base.B2i32(1114111 < uint32(aN)) != 0 {
		goto b
	}
	if uint32(aH) <= uint32(P) {
		goto S
	}
b:
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
f:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dB == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 65536 <= uint32(r) {
		goto T
	}
	if uint32(r) <= 127 {
		goto U
	}
	aO = 6
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(aO)%32)))+uint32(_consts[107]))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(r&63|dE<<(uint(aO)%32))+uint32(_consts[108]))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF*aO)+uint32(_consts[109]))))
	aP = int32(uint32(dG&2) >> 1)
p:
	if aP&1 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 225, 0, 1)
	a = m.M
	b = m.StepsLeft
a:
	cP = l0 - l5
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	d6 = d5 | 4
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(d6)
	U = 0
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return U
m:
	F = l0 - l6
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+764)))
	d0 = dZ | 2
	*(*uint8)(unsafe.Add(a, uint32(F)+764)) = uint8(d0)
	d1 = *(*int32)(unsafe.Add(a, uint32(F)+752))
	cM = 1
	cN = (d1 + cM) & 3
	*(*int32)(unsafe.Add(a, uint32(F)+752)) = cN
	cU = *(*float64)(unsafe.Add(a, uint32(e)+8))
	T = F + cN<<5
	cO = 19
	*(*uint8)(unsafe.Add(a, uint32(T)+624)) = uint8(cO)
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(cO)
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(T)+648)) = cL
	*(*float64)(unsafe.Add(a, uint32(T)+640)) = cU
	*(*int64)(unsafe.Add(a, uint32(T)+628)) = base.I64_extend_i32_u(l2) | base.I64_extend_i32_u(d2+(d4-d3))<<32
	U = cM
	goto h
q:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	cj = ch + dH + (l2 + ci ^ -1)
	if cj != 0 {
		goto V
	}
W:
	E = l0 - l6
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(E)+764)))
	dU = dT | 2
	*(*uint8)(unsafe.Add(a, uint32(E)+764)) = uint8(dU)
	dV = *(*int32)(unsafe.Add(a, uint32(E)+752))
	cH = 1
	cI = (dV + cH) & 3
	*(*int32)(unsafe.Add(a, uint32(E)+752)) = cI
	cJ = E + cI<<5
	cK = 21
	*(*uint8)(unsafe.Add(a, uint32(cJ)+624)) = uint8(cK)
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(cK)
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(cJ)+628)) = base.I64_extend_i32_u(l2) | base.I64_extend_i32_u(dW+(dX-dY))<<32
	U = cH
	goto h
j:
	ai = 0
	if g <= 100 {
		goto X
	}
	switch g - 101 {
	case 0:
		x = g
		j = ai
		goto e
	default:
	case 9:
		goto Y
	}
Z:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dp - 1
	J = g
	goto k
G:
	t = a1
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = u
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if uint32((ag-48)&255) <= 9 {
		goto ab
	}
	if ag != 95 {
		g = ag
		goto j
	}
	if uint32(af) <= uint32(u) {
		goto ac
	}
	a3 = t + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if uint32((a4-48)&255) < 10 {
		ah = a3
		goto r
	}
	if a4 != 95 {
		a5 = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = u
	m.StepsLeft = b - 1
	Fn11114(m, l0, 251, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
r:
	if uint32(ah) < uint32(af) {
		t = ah
		goto aa
	}
	goto H
ab:
	ah = u
	goto r
s:
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = a5 - a6
	m.StepsLeft = b - 1
	Fn11114(m, l0, 250, 0, a6)
	a = m.M
	b = m.StepsLeft
	goto a
ac:
	a2 = l0 - l5
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	cX = cW | 1
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(cX)
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	a5 = cY
	goto s
Y:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(dn) <= uint32(bE) {
		goto q
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	aG = do
	b1 = 1
	b2 = ai
	goto K
t:
	bu = e + 8
	df = m.G0
	c = df - 96
	m.G0 = c
	I = n - l3
	if l3 == n {
		goto u
	}
	ar = l3
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if dg != 95 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 137438953472
	bw = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bw
	bx = 0
	if 33 <= uint32(I) {
		goto af
	}
	by = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = by + I
	if uint32(l3) < uint32(n) {
		goto ah
	}
	bC = bx
ai:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aW
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = aW
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	m.StepsLeft = b - 1
	cQ = Fn10893(m, c+56, dk, bC, c+52)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(bu))) = cQ
	av = 1
aj:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bD == bw {
		ax = av
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
	ax = av
v:
	m.G0 = c + 96
	if ax != 0 {
		L = bs
		N = bt
		goto l
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dm = 1
	*(*uint8)(unsafe.Add(a, uint32(dl)+73)) = uint8(dm)
	goto a
d:
	br = l0 - l5
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	dd = dc | 1
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(dd)
	de = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bs = -1
	n = de
	bt = A
	goto t
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if x&-33 != 69 {
		bo = x
		bp = k
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(y) <= uint32(k) {
		goto ak
	}
	ao = k + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ao
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch bf - 43 {
	case 0, 2:
		goto al
	default:
		bh = bf
		H = ao
	}
am:
	if 9 < uint32((bh-48)&255) {
		goto an
	}
	if uint32(y) <= uint32(H) {
		A = j
		goto d
	}
	z = H
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = z + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if uint32((ap-48)&255) <= 9 {
		goto ap
	}
	if ap != 95 {
		bo = ap
		bp = l
		goto w
	}
	if uint32(y) <= uint32(l) {
		goto aq
	}
	bj = z + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bj
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if uint32((bk-48)&255) < 10 {
		aq = bj
		goto x
	}
	if bk != 95 {
		bl = l
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l
	m.StepsLeft = b - 1
	Fn11114(m, l0, 251, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
X:
	if g == -1 {
		J = g
		goto k
	}
	if g != 46 {
		goto ar
	}
	aj = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(G) <= uint32(ak) {
		A = aj
		goto d
	}
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = al
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if 9 < uint32((a8-48)&255) {
		x = a8
		j = aj
		goto e
	}
	if uint32(G) <= uint32(al) {
		A = aj
		goto d
	}
	v = al
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = v + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = w
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if uint32((am-48)&255) <= 9 {
		goto at
	}
	if am == 95 {
		goto au
	}
	x = am
	j = 1
	goto e
ar:
	if g == 69 {
		x = g
		j = ai
		goto e
	}
	goto Z
av:
	A = 1
	goto d
z:
	if uint32(an) < uint32(G) {
		v = an
		goto as
	}
	goto av
at:
	an = w
	goto z
A:
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bc - bd
	m.StepsLeft = b - 1
	Fn11114(m, l0, 250, 0, bd)
	a = m.M
	b = m.StepsLeft
	goto a
au:
	if uint32(G) <= uint32(w) {
		goto aw
	}
	ba = v + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ba
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if uint32((bb-48)&255) < 10 {
		an = ba
		goto z
	}
	if bb != 95 {
		bc = w
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = w
	m.StepsLeft = b - 1
	Fn11114(m, l0, 251, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
aw:
	a9 = l0 - l5
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	c2 = c1 | 1
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(c2)
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bc = c3
	goto A
i:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 245, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = H - 1
	goto i
w:
	bq = bp - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bq
	bs = bo
	n = bq
	bt = j
	goto t
ak:
	be = l0 - l5
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	c5 = c4 | 1
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(c5)
	goto i
ax:
	bn = l0 - l5
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	db = da | 1
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(db)
	goto i
al:
	if uint32(y) <= uint32(ao) {
		goto ax
	}
	bg = k + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bg
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	bh = c6
	H = bg
	goto am
ay:
	A = j
	goto d
x:
	if uint32(aq) < uint32(y) {
		z = aq
		goto ao
	}
	goto ay
ap:
	aq = l
	goto x
y:
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bl - bm
	m.StepsLeft = b - 1
	Fn11114(m, l0, 250, 0, bm)
	a = m.M
	b = m.StepsLeft
	goto a
aq:
	bi = l0 - l5
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	c8 = c7 | 1
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(c8)
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bl = c9
	goto y
az:
	m.StepsLeft = b - 1
	Fn10874(m, o, bA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aX
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aX
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aw
	m.StepsLeft = b - 1
	cR = Fn10893(m, c+8, l3, I, c+56)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(bu))) = cR
	ax = 1
	goto v
ae:
	bv = ar + 1
	if n != bv {
		ar = bv
		goto ad
	}
	goto u
af:
	m.StepsLeft = b - 1
	dh = Fn1773(m, c+8, I)
	a = m.M
	b = m.StepsLeft
	if dh != 0 {
		di = *(*int32)(unsafe.Add(a, uint32(c)+12))
		by = di
		goto ag
	}
	av = 0
	goto aj
ah:
	as = l3
	o = bx
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bz != 95 {
		goto aB
	}
	at = o
aC:
	bB = as + 1
	if bB != n {
		as = bB
		o = at
		goto aA
	}
	bC = at
	goto ai
aB:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bA) <= uint32(o) {
		goto az
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(dj+o))) = uint8(bz)
	at = o + 1
	goto aC
aD:
	bR = e + 8
	dq = m.G0
	d = dq - 96
	m.G0 = d
	K = h - l3
	if l3 == h {
		goto B
	}
	az = l3
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if dr != 95 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 137438953472
	bT = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bT
	bU = 0
	if 33 <= uint32(K) {
		goto aG
	}
	bV = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bV + K
	if uint32(l3) < uint32(h) {
		goto aI
	}
	bZ = bU
aJ:
	dv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aY
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aC
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = aY
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = aY
	*(*uint16)(unsafe.Add(a, uint32(d)+88)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aC
	m.StepsLeft = b - 1
	cS = Fn10893(m, d+56, dv, bZ, d+52)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(bR))) = cS
	aD = 1
aK:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b0 == bT {
		aF = aD
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, b0)
	a = m.M
	b = m.StepsLeft
	aF = aD
C:
	m.G0 = d + 96
	if aF != 0 {
		L = J
		N = 0
		goto l
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dx = 1
	*(*uint8)(unsafe.Add(a, uint32(dw)+73)) = uint8(dx)
	goto a
I:
	bF = (h - l3) & 3
	if bF == 0 {
		goto aL
	}
	ay = l3
	bG = bF
	W = V
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bH == 95 {
		goto aN
	}
	X = base.F64_add(base.F64_mul(W, float64(10)), base.F64_convert_i32_s(bH-48))
aO:
	bI = 1
	bJ = ay + bI
	bK = bG - bI
	if bK != 0 {
		ay = bJ
		bG = bK
		W = X
		goto aM
	}
	bL = bJ
	Y = X
aP:
	if uint32(l3-h) <= 4294967292 {
		goto aQ
	}
	ae = Y
aR:
	if base.F64_lt(ae, float64(9.007199254740992e+15)) == 0 {
		goto aD
	}
	a0 = ae
	goto J
aL:
	bL = l3
	Y = V
	goto aP
aN:
	X = W
	goto aO
aQ:
	p = bL
	Z = Y
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bM == 95 {
		goto aT
	}
	aa = base.F64_add(base.F64_mul(Z, float64(10)), base.F64_convert_i32_s(bM-48))
aU:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if bN == 95 {
		goto aV
	}
	ab = base.F64_add(base.F64_mul(aa, float64(10)), base.F64_convert_i32_s(bN-48))
aW:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if bO == 95 {
		goto aX
	}
	ac = base.F64_add(base.F64_mul(ab, float64(10)), base.F64_convert_i32_s(bO-48))
aY:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	if bP == 95 {
		goto aZ
	}
	ad = base.F64_add(base.F64_mul(ac, float64(10)), base.F64_convert_i32_s(bP-48))
a0:
	bQ = p + 4
	if bQ != h {
		p = bQ
		Z = ad
		goto aS
	}
	ae = ad
	goto aR
aT:
	aa = Z
	goto aU
aV:
	ab = aa
	goto aW
aX:
	ac = ab
	goto aY
aZ:
	ad = ac
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn10874(m, q, bX)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aZ
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aZ
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aE
	m.StepsLeft = b - 1
	cT = Fn10893(m, d+8, l3, K, d+56)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(bR))) = cT
	aF = 1
	goto C
aF:
	bS = az + 1
	if h != bS {
		az = bS
		goto aE
	}
	goto B
aG:
	m.StepsLeft = b - 1
	ds = Fn1773(m, d+8, K)
	a = m.M
	b = m.StepsLeft
	if ds != 0 {
		dt = *(*int32)(unsafe.Add(a, uint32(d)+12))
		bV = dt
		goto aH
	}
	aD = 0
	goto aK
aI:
	aA = l3
	q = bU
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bW != 95 {
		goto a3
	}
	aB = q
a4:
	bY = aA + 1
	if bY != h {
		aA = bY
		q = aB
		goto a2
	}
	bZ = aB
	goto aJ
a3:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bX) <= uint32(q) {
		goto a1
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(du+q))) = uint8(bW)
	aB = q + 1
	goto a4
g:
	if b1 == 0 {
		cL = b2
		goto m
	}
	goto q
L:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[110]))))
	if dy != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 225, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto f
N:
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(dz)
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	dA = O + 1
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(dA)
	goto f
O:
	O = 1
	aH = 128
	aI = b4
	aJ = 31
	goto n
P:
	O = 2
	aH = 2048
	aI = 1
	aJ = 15
	goto n
Q:
	aM = ca
	P = aK
	aN = cb
	goto o
R:
	aM = aK
	P = aL
	aN = cd
	goto o
T:
	m.StepsLeft = b - 1
	dC = Fn5146(m, r)
	a = m.M
	b = m.StepsLeft
	aP = dC
	goto p
U:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[110]))))
	aP = dD
	goto p
V:
	f = l0 + 8
	ck = cj
	aQ = ci + (l2 - ch)
	Q = cg
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if cl != 95 {
		goto a6
	}
	cE = Q
a7:
	cF = 1
	cG = ck - cF
	if cG != 0 {
		ck = cG
		aQ = aQ + cF
		Q = cE
		goto a5
	}
	goto W
a6:
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dI == Q {
		goto a8
	}
	cB = Q
a9:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cC = 1
	*(*uint16)(unsafe.Add(a, uint32(dR+cB<<(uint(cC)%32)))) = uint16(cl)
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cD = dS + cC
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cD
	cE = cD
	goto a7
a8:
	cm = 0
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if D == l0+24 {
		goto ba
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if R == 0 {
		goto bb
	}
	if 536870911 < uint32(R) {
		goto bc
	}
	S = 1
	cn = R << 2
	s = R<<(uint(S)%32) | base.B2i32(uint32(S) < uint32(S<<(uint(0-base.I32_clz(cn-S))%32)-cn))
D:
	if l0+24 == D {
		goto bd
	}
	cu = 1
	cv = s << (uint(cu) % 32)
	m.StepsLeft = b - 1
	cw = Fn1064(m, D, cv)
	a = m.M
	b = m.StepsLeft
	if cw != 0 {
		cz = cw
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if aV&1 == 0 {
		goto be
	}
	cx = aV & -2
	dP = *(*int32)(unsafe.Add(a, uint32(cx)+112))
	m.StepsLeft = b - 1
	cy = Fn5610(m, dP, 2, cv, D, cx)
	a = m.M
	b = m.StepsLeft
	if cy != 0 {
		cz = cy
		goto E
	}
	i = 0
c:
	if i == 0 {
		U = cm
		goto h
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cB = dQ
	goto a9
bc:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if aR&1 != 0 {
		goto bf
	}
	dJ = 1
	*(*uint8)(unsafe.Add(a, uint32(aR)+74)) = uint8(dJ)
	i = 0
	goto c
ba:
	s = 64
	goto D
bb:
	s = 1
	goto D
bf:
	m.StepsLeft = b - 1
	Fn6732(m, aR&-2)
	a = m.M
	b = m.StepsLeft
	i = 0
	goto c
F:
	i = cA
	goto c
bd:
	co = s << 1
	m.StepsLeft = b - 1
	cp = Fn1061(m, co)
	a = m.M
	b = m.StepsLeft
	if cp == 0 {
		goto bg
	}
	cs = D
	aU = cp
bh:
	dN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ct = dN << 1
	if ct != 0 {
		goto bi
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aU
	i = 1
	goto c
bg:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if aS&1 == 0 {
		goto bk
	}
	cq = aS & -2
	dL = *(*int32)(unsafe.Add(a, uint32(cq)+112))
	aT = 0
	m.StepsLeft = b - 1
	cr = Fn5610(m, dL, aT, co, aT, cq)
	a = m.M
	b = m.StepsLeft
	if cr == aT {
		cA = cm
		goto F
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cs = dM
	aU = cr
	goto bh
bk:
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(aS)+73)) = uint8(dK)
	i = 0
	goto c
bi:
	base.MemoryCopy(m, aU, cs, ct)
	goto bj
E:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cz
	cA = cu
	goto F
be:
	dO = 1
	*(*uint8)(unsafe.Add(a, uint32(aV)+73)) = uint8(dO)
	i = 0
	goto c
}
