//go:build !arm64 && !amd64

package p82

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p81"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a7, b, o, B, a8, a9, ba, bb, S, f, bc, T, U, V, W, bd int32
	var C, be, X, d, D, bf, Y, Z, aa, ab, bg, g, ac, bh, ad, E int32
	var ae, bi, p, u, af, ag, bj, bk, ah, bl, bm, bn, ai, bo, bp, aj int32
	var ak, al, bq, h, am, br, an, F, ao, bs, q, v, ap, aq, bt, bu int32
	var ar, bv, bw, bx, as, by, bz, i, bA, bB, G, z, bC, at, Q, bD int32
	var au, bE, H, av, aw, ax, bF, j, ay, bG, az, I, aA, bH, r, w int32
	var aB, aC, bI, bJ, aD, bK, bL, bM, aE, bN, bO, bP, J, bQ, aF, e int32
	var K, bR, aG, k, bS, bT, L, A, bU, aH, R, bV, aI, bW, N, aJ int32
	var aK, bX, l, aL, bY, aM, O, aN, bZ, s, x, aO, aP, b0, b1, aQ int32
	var b2, b3, b4, aR, b5, b6, aS, aT, b7, n, aU, b8, aV, P, aW, b9 int32
	var t, y, aX, aY, ca, cb, aZ, cc, cd, ce, a0, cf, cg int32
	var a1, ch, a2, a3, ci, a4, cj, a5, ck, a6, cl int64
	_ = bc
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	if 257 <= uint32(l1) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	V = 0
	W = 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if uint32(l2) <= uint32(l1) {
		goto n
	}
	Z = 20
	a1 = 163208757248
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(b+Z) | a1
	aa = 12
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(b+aa) | a1
	ab = 4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(b+ab) | 154618822656
	bg = m.G0
	g = bg - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 8388845
	ac = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + aa
	bh = m.G0
	ad = 16
	E = bh - ad
	m.G0 = E
	ae = g + Z
	ch = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ae
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = ch
	bi = m.G0
	p = bi - ad
	m.G0 = p
	u = E + ab
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ag&ac != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	bn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+9)))
	m.StepsLeft = c - 1
	Fn535(m, p, 25335264, bn, bo, bp)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	bc = base.B2i32(uint32(f) < uint32(l1))
	if uint32(f) < uint32(l1) {
		goto p
	}
	T = 0
q:
	if uint32(f) < uint32(l1) {
		goto r
	}
	U = 1
s:
	V = T
	W = U
	goto m
t:
	f = o + 1
	goto a
l:
	o = 253
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = o + l0
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(B+3))))
	if a8 <= -65 {
		goto v
	}
	f = o + 3
	goto a
w:
	f = 0
	goto a
x:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(B+1))))
	if -65 < ba {
		goto t
	}
	bb = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if -65 < bb {
		f = o
		goto a
	}
	S = o - 4
	if S != -3 {
		o = S
		goto u
	}
	goto w
v:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(B+2))))
	if a9 <= -65 {
		goto x
	}
	f = o + 2
	goto a
p:
	T = 5
	goto q
r:
	U = 21519928
	goto s
d:
	aS = 20
	a6 = 163208757248
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(b+aS) | a6
	aT = 12
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(b+aT) | a6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(b+8) | 154618822656
	b7 = m.G0
	n = b7 - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 8388892
	aU = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + aT
	b8 = m.G0
	aV = 16
	P = b8 - aV
	m.G0 = P
	aW = n + aS
	cl = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aW
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = cl
	b9 = m.G0
	t = b9 - aV
	m.G0 = t
	y = P + 4
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if aY&aU != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = y
	ce = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+8)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+9)))
	m.StepsLeft = c - 1
	Fn535(m, t, 25335264, ce, cf, cg)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = c - 1
	Fn303(m, l0, l1, e, k, l4)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = c - 1
	Fn301(m, 21519933, 43, l4)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if base.B2i32(l3 == 0)|base.B2i32(uint32(l1) <= uint32(l3)) != 0 {
		goto d
	}
	bP = int32(*(*int8)(unsafe.Add(a, uint32(l3+l0))))
	if -65 < bP {
		goto d
	}
	J = l3
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(J+l0))))
	if -65 < bQ {
		e = J
		goto A
	}
	aF = J - 1
	if aF != 0 {
		J = aF
		goto z
	}
	e = 0
A:
	K = l3
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bR = int32(*(*int8)(unsafe.Add(a, uint32(K+l0))))
	if -65 < bR {
		k = K
		goto C
	}
	aG = K + 1
	if l1 != aG {
		K = aG
		goto B
	}
	k = l1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if uint32(k) < uint32(e) {
		goto b
	}
	if e == 0 {
		goto i
	}
	if uint32(l1) <= uint32(e) {
		goto D
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(e+l0))))
	if bS < -64 {
		goto b
	}
i:
	if uint32(l1) <= uint32(k) {
		goto E
	}
	bT = int32(*(*int8)(unsafe.Add(a, uint32(k+l0))))
	if bT <= -65 {
		goto b
	}
F:
	if e == k {
		goto g
	}
	L = e + l0
	A = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if 0 <= A {
		goto G
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	aH = bU & 63
	R = A & 31
	if uint32(A) <= 4294967263 {
		N = aH | R<<6
		goto e
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	aI = bV&63 | aH<<6
	if uint32(A) < 4294967280 {
		N = aI | R<<12
		goto e
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	N = R<<18&1835008 | (bW&63 | aI<<6)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	aJ = 20
	a5 = 163208757248
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(b+aJ) | a5
	aK = 12
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(b+aK) | a5
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(b+28) | 219043332096
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(b+36) | 223338299392
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(b+8) | 154618822656
	bX = m.G0
	l = bX - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 8389018
	aL = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + aK
	bY = m.G0
	aM = 16
	O = bY - aM
	m.G0 = O
	aN = l + aJ
	ck = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aN
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = ck
	bZ = m.G0
	s = bZ - aM
	m.G0 = s
	x = O + 4
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if aP&aL != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = x
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+9)))
	m.StepsLeft = c - 1
	Fn535(m, s, 25335264, b4, b5, b6)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if uint32(i) < uint32(d) {
		goto c
	}
	if d == 0 {
		goto k
	}
	if uint32(l1) <= uint32(d) {
		goto I
	}
	bA = int32(*(*int8)(unsafe.Add(a, uint32(d+l0))))
	if bA < -64 {
		goto c
	}
k:
	if uint32(l1) <= uint32(i) {
		goto J
	}
	bB = int32(*(*int8)(unsafe.Add(a, uint32(i+l0))))
	if bB <= -65 {
		goto c
	}
K:
	if d == i {
		goto g
	}
	G = d + l0
	z = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if 0 <= z {
		goto L
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	at = bC & 63
	Q = z & 31
	if uint32(z) <= 4294967263 {
		H = at | Q<<6
		goto f
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	au = bD&63 | at<<6
	if uint32(z) < 4294967280 {
		H = au | Q<<12
		goto f
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	H = Q<<18&1835008 | (bE&63 | au<<6)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	av = 20
	a4 = 163208757248
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(b+av) | a4
	aw = 12
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(b+aw) | a4
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(b+28) | 219043332096
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(b+36) | 223338299392
	ax = 4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(b+ax) | 154618822656
	bF = m.G0
	j = bF - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 8388937
	ay = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + aw
	bG = m.G0
	az = 16
	I = bG - az
	m.G0 = I
	aA = j + av
	cj = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aA
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = cj
	bH = m.G0
	r = bH - az
	m.G0 = r
	w = I + ax
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if aC&ay != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = w
	bM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+8)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+9)))
	m.StepsLeft = c - 1
	Fn535(m, r, 25335264, bM, bN, bO)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aj = 20
	a2 = 163208757248
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(b+aj) | a2
	ak = 12
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(b+ak) | a2
	a3 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(b+8) | a3
	al = 4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(b+al) | a3
	bq = m.G0
	h = bq - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 8388803
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + ak
	br = m.G0
	an = 16
	F = br - an
	m.G0 = F
	ao = h + aj
	ci = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ao
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = ci
	bs = m.G0
	q = bs - an
	m.G0 = q
	v = F + al
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aq&am != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = v
	bx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	as = *(*int32)(unsafe.Add(a, uint32(v)+8))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(as)+8)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(as)+9)))
	m.StepsLeft = c - 1
	Fn535(m, q, 25335264, bx, by, bz)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if uint32(l1) < uint32(l3) {
		goto d
	}
	if uint32(l3) < uint32(l2) {
		goto N
	}
	if base.B2i32(l2 == 0)|base.B2i32(uint32(l1) <= uint32(l2)) != 0 {
		goto h
	}
	bd = int32(*(*int8)(unsafe.Add(a, uint32(l2+l0))))
	if -65 < bd {
		goto h
	}
	C = l2
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(C+l0))))
	if -65 < be {
		d = C
		goto Q
	}
	X = C - 1
	if X != 0 {
		C = X
		goto P
	}
	d = 0
Q:
	D = l2
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bf = int32(*(*int8)(unsafe.Add(a, uint32(D+l0))))
	if -65 < bf {
		i = D
		goto j
	}
	Y = D + 1
	if l1 != Y {
		D = Y
		goto R
	}
	i = l1
	goto j
o:
	bj = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = int32(uint32(ag) >> 1)
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+9)))
	m.StepsLeft = c - 1
	Fn535(m, p, 25335236, bk, bl, bm)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bt = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = int32(uint32(aq) >> 1)
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+9)))
	m.StepsLeft = c - 1
	Fn535(m, q, 25335236, bu, bv, bw)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = c - 1
	Fn303(m, l0, l1, d, i, l4)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if d == l1 {
		goto k
	}
	goto c
J:
	if l1 != i {
		goto c
	}
	goto K
L:
	H = z & 255
	goto f
M:
	bI = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = int32(uint32(aC) >> 1)
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+9)))
	m.StepsLeft = c - 1
	Fn535(m, r, 25335236, bJ, bK, bL)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if e == l1 {
		goto i
	}
	goto b
E:
	if l1 != k {
		goto b
	}
	goto F
G:
	N = A & 255
	goto e
H:
	b0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = int32(uint32(aP) >> 1)
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+8)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+9)))
	m.StepsLeft = c - 1
	Fn535(m, s, 25335236, b1, b2, b3)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ca = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = int32(uint32(aY) >> 1)
	*(*int32)(unsafe.Add(a, uint32(t))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+9)))
	m.StepsLeft = c - 1
	Fn535(m, t, 25335236, cb, cc, cd)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dR, e, dS, f, d, p, c, ag, bj, bk, bl, bm, bn, bo, bp, dT int32
	var J, aR, g, s, K, ah, ai, bq, aS, t, br, bs, bt, bu, bv, bw int32
	var bx, aj, by, ak, dU, dV, bz, bA, bB, bC, dW, L, aT, h, u, N int32
	var al, am, bD, aU, v, bE, bF, bG, bH, bI, bJ, bK, an, bL, ao, dX int32
	var dY, bM, bN, bO, bP, bQ, O, dZ, bR, bS, bT, d0, P, aV, i, w int32
	var Q, ap, aq, bU, aW, x, bV, bW, bX, bY, bZ, b0, b1, ar, b2, as int32
	var d1, d2, b3, b4, b5, b6, b7, b8, b9, R, d3, ca, cb, cc, d4, S int32
	var aX, j, y, T, at, au, cd, aY, z, ce, cf, cg, ch, ci, cj, ck int32
	var av, cl, aw, d5, d6, aZ, cm, cn, co, cp, d7, cq, d8, d9, ea, a0 int32
	var cr, A, eb, cs, ct, cu, cv, ec, cw, ed, U, a1, k, B, V, ax int32
	var ay, cx, a2, C, cy, cz, cA, cB, cC, cD, cE, az, cF, aA, ee, ef int32
	var cG, cH, cI, cJ, aB, aC, W, eg, cK, cL, D, X, cM, cN, a3, cO int32
	var eh, cP, cQ, ei, cR, cS, aD, ej, ek, l, q, el, em, en, eo, Y int32
	var ep, cT, eq, cU, cV, Z, cW, cX, aa, er, cY, a4, cZ, c0, c1, c2 int32
	var es, c3, a5, c4, c5, a6, et, eu, c6, r, c7, ev, aE, c8, ab, ew int32
	var a7, c9, da, ex, db, ey, ac, a8, n, E, ad, aF, aG, dc, a9, F int32
	var dd, de, df, dg, dh, di, dj, aH, dk, aI, ez, eA, ba, dl, dm, bb int32
	var dn, eB, do, dp, aJ, eC, dq, eD, dr, ds, bc, dt, eE, aK, eF, eG int32
	var bd, du, dv, G, eH, dw, dx, dy, dz, eI, dA, eJ, ae, be, o, H int32
	var af, aL, aM, dB, bf, I, dC, dD, dE, dF, dG, dH, dI, aN, dJ, aO int32
	var eK, eL, bg, dK, dL, dM, dN, eM, dO, eN, aP, eO, aQ, eP, dP, bh int32
	var bi, dQ, eQ int32
	_, _, _, _, _, _, _, _ = dS, dZ, d3, eb, ew, eC, eH, eO
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	dS = base.B2i32(10 < uint32(e))
	if 10 < uint32(e) {
		goto V
	}
	f = e
W:
	d = l0 + 120
	p = l0 + 196
	c = l0 + 116
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bj = l2 & 1073741823
	if 2 <= uint32(bj) {
		goto X
	}
	if 10 < uint32(e) {
		goto Y
	}
	bn = 10
Z:
	if bn != f {
		goto aa
	}
	dT = m.G0
	J = dT - 16
	m.G0 = J
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 10 < uint32(g) {
		goto ab
	}
	s = g
ac:
	if s == -1 {
		goto E
	}
	if s != 0 {
		goto ad
	}
	K = 0
ae:
	if K == -1 {
		goto E
	}
	ah = K + 1
	if uint32(ah) < uint32(s) {
		goto af
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = 10
	if uint32(g) <= uint32(bq) {
		goto ag
	}
	aS = g
ah:
	if 10 <= uint32(K) {
		goto ai
	}
	if 11 <= uint32(g) {
		goto aj
	}
p:
	m.G0 = J + 16
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = dU
	bA = d
	bB = dV
ak:
	bC = bB + bz<<3
	*(*int32)(unsafe.Add(a, uint32(bC))) = l1
	aB = bC
	aC = l2
	W = bA
q:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aC
	eg = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = eg + 1
al:
	m.StepsLeft = b
	return f + 1
V:
	f = dR
	goto W
am:
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	eO = base.B2i32(10 < uint32(aP))
	if 10 < uint32(aP) {
		goto an
	}
	aQ = aP
ao:
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 10 < uint32(aP) {
		goto ap
	}
	dP = c
aq:
	bh = aQ + 1
	bi = aQ<<3 + dP - 4
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aQ) <= uint32(bh-2) {
		goto as
	}
	dQ = bh - 1
	eQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if eQ&1073741312 == 55296 {
		bh = dQ
		bi = bi - 8
		goto ar
	}
	m.StepsLeft = b
	return dQ
at:
	cK = 16
	cL = l2 & 15
	D = int32(uint32(bj)>>(uint(cK)%32)) - 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(X) <= uint32(D) {
		goto au
	}
	dp = 2
	aJ = cL + dp
	eC = base.B2i32(uint32(X) < uint32(aJ+D))
	if uint32(X) < uint32(aJ+D) {
		goto av
	}
	dq = aJ << 1
aw:
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(X) < uint32(aJ+D) {
		goto ax
	}
	dr = eD + D<<1
ay:
	ds = dq
	bc = dr
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	eE = *(*int32)(unsafe.Add(a, uint32(dt)+16))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	eF = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(eF+int32(uint32(aK)>>5)&2046))))
	bd = *(*int32)(unsafe.Add(a, uint32(eE+(aK&63+eG)<<2)))
	if bd&1073741312 == 55296 {
		goto aA
	}
	du = 0
aB:
	if uint32(aK^-1058816) < 4293855232 {
		goto aC
	}
	dv = aK
aD:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	eH = base.B2i32(10 < uint32(G))
	if 10 < uint32(G) {
		goto aE
	}
	dw = 196
aF:
	dx = *(*int32)(unsafe.Add(a, uint32(l0+dw)))
	if 10 < uint32(G) {
		goto aG
	}
	dy = 10
aH:
	if dx != dy {
		goto aI
	}
	eJ = m.G0
	ae = eJ - 16
	m.G0 = ae
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 10 < uint32(o) {
		goto aJ
	}
	H = o
aK:
	if H == -1 {
		goto F
	}
	if H != 0 {
		goto aL
	}
	af = 0
aM:
	if af == -1 {
		goto F
	}
	aL = af + 1
	if uint32(aL) < uint32(H) {
		goto aN
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	dB = 10
	if uint32(o) <= uint32(dB) {
		goto aO
	}
	bf = o
aP:
	if 10 <= uint32(af) {
		goto aQ
	}
	if 11 <= uint32(o) {
		goto aR
	}
r:
	m.G0 = ae + 16
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = d
	dK = eK
	dL = eL
aS:
	dM = 2
	dN = dL + dK<<3
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(dN))) = du | dv
	eM = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = eM + 1
	dO = ds - dM
	if dO != 0 {
		ds = dO
		bc = bc + dM
		goto az
	}
G:
	if l2&cK == 0 {
		goto am
	}
	goto al
aT:
	if l2&65504 == 0 {
		goto at
	}
	b7 = 32767
	b8 = int32(uint32(l2) >> 15)
	b9 = b8 & b7
	R = 10
	d3 = base.B2i32(uint32(R) < uint32(e))
	if uint32(R) < uint32(e) {
		goto aU
	}
	ca = R
aV:
	if ca != f {
		goto aW
	}
	d4 = m.G0
	S = d4 - 16
	m.G0 = S
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 10 < uint32(j) {
		goto aX
	}
	y = j
aY:
	if y == -1 {
		goto H
	}
	if y != 0 {
		goto aZ
	}
	T = 0
a0:
	if T == -1 {
		goto H
	}
	at = T + 1
	if uint32(at) < uint32(y) {
		goto a1
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	cd = 10
	if uint32(j) <= uint32(cd) {
		goto a2
	}
	aY = j
a3:
	if 10 <= uint32(T) {
		goto a4
	}
	if 11 <= uint32(j) {
		goto a5
	}
s:
	m.G0 = S + 16
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = d
	cm = d5
	cn = d6
a6:
	co = cn<<3 + cm
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(co))) = l2 & b7
	d7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d7 + 1
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	d8 = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(d9+int32(uint32(b9)>>5)&1022))))
	a0 = *(*int32)(unsafe.Add(a, uint32(d8+(ea+b8&63)<<2)))
	if a0&1073741312 == 55296 {
		goto a7
	}
	cr = cp
a8:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	eb = base.B2i32(10 < uint32(A))
	if 10 < uint32(A) {
		goto a9
	}
	cs = 196
ba:
	ct = *(*int32)(unsafe.Add(a, uint32(l0+cs)))
	if 10 < uint32(A) {
		goto bb
	}
	cu = 10
bc:
	if ct != cu {
		goto bd
	}
	ed = m.G0
	U = ed - 16
	m.G0 = U
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 10 < uint32(k) {
		goto be
	}
	B = k
bf:
	if B == -1 {
		goto I
	}
	if B != 0 {
		goto bg
	}
	V = 0
bh:
	if V == -1 {
		goto I
	}
	ax = V + 1
	if uint32(ax) < uint32(B) {
		goto bi
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	cx = 10
	if uint32(k) <= uint32(cx) {
		goto bj
	}
	a2 = k
bk:
	if 10 <= uint32(V) {
		goto bl
	}
	if 11 <= uint32(k) {
		goto bm
	}
t:
	m.G0 = U + 16
	ee = *(*int32)(unsafe.Add(a, uint32(d)))
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	cG = ee
	cH = d
	cI = ef
bn:
	cJ = cI + cG<<3
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cr | b9
	aB = cJ
	aC = a0
	W = cH
	goto q
bo:
	if uint32(l2&63488^-1058816) < 4293855232 {
		goto bp
	}
	bQ = l2 & 65535
bq:
	O = 10
	dZ = base.B2i32(uint32(O) < uint32(e))
	if uint32(O) < uint32(e) {
		goto br
	}
	bR = O
bs:
	if bR != f {
		goto bt
	}
	d0 = m.G0
	P = d0 - 16
	m.G0 = P
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 10 < uint32(i) {
		goto bu
	}
	w = i
bv:
	if w == -1 {
		goto J
	}
	if w != 0 {
		goto bw
	}
	Q = 0
bx:
	if Q == -1 {
		goto J
	}
	ap = Q + 1
	if uint32(ap) < uint32(w) {
		goto by
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	bU = 10
	if uint32(i) <= uint32(bU) {
		goto bz
	}
	aW = i
bA:
	if 10 <= uint32(Q) {
		goto bB
	}
	if 11 <= uint32(i) {
		goto bC
	}
u:
	m.G0 = P + 16
	d1 = *(*int32)(unsafe.Add(a, uint32(d)))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	b3 = d1
	b4 = d
	b5 = d2
bD:
	b6 = b5 + b3<<3
	*(*int32)(unsafe.Add(a, uint32(b6))) = bQ
	aB = b6
	aC = 0
	W = b4
	goto q
K:
	bP = bO + bM<<3
	*(*int32)(unsafe.Add(a, uint32(bP))) = l1
	aB = bP
	aC = l2
	W = bN
	goto q
bE:
	dW = m.G0
	L = dW - 16
	m.G0 = L
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 10 < uint32(h) {
		goto bF
	}
	u = h
bG:
	if u == -1 {
		goto L
	}
	if u != 0 {
		goto bH
	}
	N = 0
bI:
	if N == -1 {
		goto L
	}
	al = N + 1
	if uint32(al) < uint32(u) {
		goto bJ
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	bD = 10
	if uint32(h) <= uint32(bD) {
		goto bK
	}
	aU = h
bL:
	if 10 <= uint32(N) {
		goto bM
	}
	if 11 <= uint32(h) {
		goto bN
	}
v:
	m.G0 = L + 16
	dX = *(*int32)(unsafe.Add(a, uint32(d)))
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = dX
	bN = d
	bO = dY
	goto K
X:
	if l2&1073676288 != 0 {
		goto aT
	}
	if l2&65280 != 55296 {
		goto bo
	}
	if 10 < uint32(e) {
		goto bO
	}
	bk = 10
bP:
	if f == bk {
		goto bE
	}
	if 10 < uint32(e) {
		goto bQ
	}
	bl = p
bR:
	if 10 < uint32(e) {
		goto bS
	}
	bm = c
bT:
	bM = f
	bN = bl
	bO = bm
	goto K
bO:
	bk = e
	goto bP
bQ:
	bl = d
	goto bR
bS:
	bm = ag
	goto bT
Y:
	bn = e
	goto Z
aa:
	if 10 < uint32(e) {
		goto bU
	}
	bo = p
bV:
	if 10 < uint32(e) {
		goto bW
	}
	bp = c
bX:
	bz = f
	bA = bo
	bB = bp
	goto ak
bU:
	bo = d
	goto bV
bW:
	bp = ag
	goto bX
b:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	goto p
M:
	by = g << 3
	if by == 0 {
		ak = aj
		goto b
	}
	base.MemoryCopy(m, aj, c, by)
	ak = aj
	goto b
aj:
	bw = aR << 3
	if bw != 0 {
		goto bY
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aR
	bx = aS << 3
	if base.B2i32(536870911 < uint32(g))|base.B2i32(2147483645 <= uint32(bx)) == 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, J+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	s = aR
	goto ac
ad:
	K = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(s)) % 32))
	goto ae
ag:
	aS = bq
	goto ah
ai:
	if g == ah {
		goto p
	}
	if 536870910 < uint32(K) {
		goto w
	}
	t = ah << 3
	if 2147483644 < uint32(t) {
		goto w
	}
	if uint32(g) < 11 {
		goto b1
	}
	if 536870911 < uint32(g) {
		goto w
	}
	if uint32(aS<<3) < 2147483645 {
		goto b2
	}
w:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn193(m, 4, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	m.StepsLeft = b - 1
	bv = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if bv != 0 {
		aj = bv
		goto M
	}
	goto c
b2:
	if t == 0 {
		goto b4
	}
	m.StepsLeft = b - 1
	bu = Fn1064(m, ai, t)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		goto c
	}
	ak = bu
	goto b
b1:
	if t == 0 {
		goto b3
	}
	m.StepsLeft = b - 1
	br = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		goto c
	}
	aj = br
	goto M
b4:
	bs = 0
	m.StepsLeft = b - 1
	bt = Fn10868(m, 4, bs)
	a = m.M
	b = m.StepsLeft
	if bt == bs {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	ak = bt
	goto b
bY:
	base.MemoryCopy(m, c, ai, bw)
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	goto v
N:
	bL = h << 3
	if bL == 0 {
		ao = an
		goto d
	}
	base.MemoryCopy(m, an, c, bL)
	ao = an
	goto d
bN:
	bJ = aT << 3
	if bJ != 0 {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aT
	bK = aU << 3
	if base.B2i32(536870911 < uint32(h))|base.B2i32(2147483645 <= uint32(bK)) == 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, L+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	u = aT
	goto bG
bH:
	N = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(u)) % 32))
	goto bI
bK:
	aU = bD
	goto bL
bM:
	if h == al {
		goto v
	}
	if 536870910 < uint32(N) {
		goto x
	}
	v = al << 3
	if 2147483644 < uint32(v) {
		goto x
	}
	if uint32(h) < 11 {
		goto b8
	}
	if 536870911 < uint32(h) {
		goto x
	}
	if uint32(aU<<3) < 2147483645 {
		goto b9
	}
x:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn193(m, 4, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	m.StepsLeft = b - 1
	bI = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if bI != 0 {
		an = bI
		goto N
	}
	goto e
b9:
	if v == 0 {
		goto cb
	}
	m.StepsLeft = b - 1
	bH = Fn1064(m, am, v)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		goto e
	}
	ao = bH
	goto d
b8:
	if v == 0 {
		goto ca
	}
	m.StepsLeft = b - 1
	bE = Fn1061(m, v)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto e
	}
	an = bE
	goto N
cb:
	bF = 0
	m.StepsLeft = b - 1
	bG = Fn10868(m, 4, bF)
	a = m.M
	b = m.StepsLeft
	if bG == bF {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	ao = bG
	goto d
b5:
	base.MemoryCopy(m, c, am, bJ)
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	goto v
bp:
	bQ = 65533
	goto bq
br:
	bR = e
	goto bs
bt:
	if uint32(O) < uint32(e) {
		goto cc
	}
	bS = p
cd:
	if uint32(O) < uint32(e) {
		goto ce
	}
	bT = c
cf:
	b3 = f
	b4 = bS
	b5 = bT
	goto bD
cc:
	bS = d
	goto cd
ce:
	bT = ag
	goto cf
f:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	goto u
O:
	b2 = i << 3
	if b2 == 0 {
		as = ar
		goto f
	}
	base.MemoryCopy(m, ar, c, b2)
	as = ar
	goto f
bC:
	b0 = aV << 3
	if b0 != 0 {
		goto cg
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aV
	b1 = aW << 3
	if base.B2i32(536870911 < uint32(i))|base.B2i32(2147483645 <= uint32(b1)) == 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, P+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
by:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	w = aV
	goto bv
bw:
	Q = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(w)) % 32))
	goto bx
bz:
	aW = bU
	goto bA
bB:
	if i == ap {
		goto u
	}
	if 536870910 < uint32(Q) {
		goto y
	}
	x = ap << 3
	if 2147483644 < uint32(x) {
		goto y
	}
	if uint32(i) < 11 {
		goto cj
	}
	if 536870911 < uint32(i) {
		goto y
	}
	if uint32(aW<<3) < 2147483645 {
		goto ck
	}
y:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b - 1
	Fn193(m, 4, x)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	m.StepsLeft = b - 1
	bZ = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if bZ != 0 {
		ar = bZ
		goto O
	}
	goto g
ck:
	if x == 0 {
		goto cm
	}
	m.StepsLeft = b - 1
	bY = Fn1064(m, aq, x)
	a = m.M
	b = m.StepsLeft
	if bY == 0 {
		goto g
	}
	as = bY
	goto f
cj:
	if x == 0 {
		goto cl
	}
	m.StepsLeft = b - 1
	bV = Fn1061(m, x)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		goto g
	}
	ar = bV
	goto O
cm:
	bW = 0
	m.StepsLeft = b - 1
	bX = Fn10868(m, 4, bW)
	a = m.M
	b = m.StepsLeft
	if bX == bW {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	as = bX
	goto f
cg:
	base.MemoryCopy(m, c, aq, b0)
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	goto u
aU:
	ca = e
	goto aV
aW:
	if uint32(R) < uint32(e) {
		goto cn
	}
	cb = p
co:
	if uint32(R) < uint32(e) {
		goto cp
	}
	cc = c
cq:
	aZ = cb
	cm = cc
	cn = f
	goto a6
cn:
	cb = d
	goto co
cp:
	cc = ag
	goto cq
h:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	goto s
P:
	cl = j << 3
	if cl == 0 {
		aw = av
		goto h
	}
	base.MemoryCopy(m, av, c, cl)
	aw = av
	goto h
a5:
	cj = aX << 3
	if cj != 0 {
		goto cr
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aX
	ck = aY << 3
	if base.B2i32(536870911 < uint32(j))|base.B2i32(2147483645 <= uint32(ck)) == 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, S+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	y = aX
	goto aY
aZ:
	T = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(y)) % 32))
	goto a0
a2:
	aY = cd
	goto a3
a4:
	if j == at {
		goto s
	}
	if 536870910 < uint32(T) {
		goto z
	}
	z = at << 3
	if 2147483644 < uint32(z) {
		goto z
	}
	if uint32(j) < 11 {
		goto cu
	}
	if 536870911 < uint32(j) {
		goto z
	}
	if uint32(aY<<3) < 2147483645 {
		goto cv
	}
z:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	Fn193(m, 4, z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	m.StepsLeft = b - 1
	ci = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if ci != 0 {
		av = ci
		goto P
	}
	goto i
cv:
	if z == 0 {
		goto cx
	}
	m.StepsLeft = b - 1
	ch = Fn1064(m, au, z)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		goto i
	}
	aw = ch
	goto h
cu:
	if z == 0 {
		goto cw
	}
	m.StepsLeft = b - 1
	ce = Fn1061(m, z)
	a = m.M
	b = m.StepsLeft
	if ce == 0 {
		goto i
	}
	av = ce
	goto P
cx:
	cf = 0
	m.StepsLeft = b - 1
	cg = Fn10868(m, 4, cf)
	a = m.M
	b = m.StepsLeft
	if cg == cf {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
	aw = cg
	goto h
cr:
	base.MemoryCopy(m, c, au, cj)
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
	goto s
a7:
	cr = a0 << 24
	goto a8
a9:
	cs = 120
	goto ba
bb:
	cu = A
	goto bc
bd:
	if 10 < uint32(A) {
		goto cy
	}
	cv = p
cz:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 10 < uint32(A) {
		goto cA
	}
	cw = c
cB:
	cG = ct
	cH = cv
	cI = cw
	goto bn
cy:
	cv = d
	goto cz
cA:
	cw = ec
	goto cB
j:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	goto t
Q:
	cF = k << 3
	if cF == 0 {
		aA = az
		goto j
	}
	base.MemoryCopy(m, az, c, cF)
	aA = az
	goto j
bm:
	cD = a1 << 3
	if cD != 0 {
		goto cC
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a1
	cE = a2 << 3
	if base.B2i32(536870911 < uint32(k))|base.B2i32(2147483645 <= uint32(cE)) == 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, U+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
be:
	B = a1
	goto bf
bg:
	V = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(B)) % 32))
	goto bh
bj:
	a2 = cx
	goto bk
bl:
	if k == ax {
		goto t
	}
	if 536870910 < uint32(V) {
		goto A
	}
	C = ax << 3
	if 2147483644 < uint32(C) {
		goto A
	}
	if uint32(k) < 11 {
		goto cF
	}
	if 536870911 < uint32(k) {
		goto A
	}
	if uint32(a2<<3) < 2147483645 {
		goto cG
	}
A:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn193(m, 4, C)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	m.StepsLeft = b - 1
	cC = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if cC != 0 {
		az = cC
		goto Q
	}
	goto k
cG:
	if C == 0 {
		goto cI
	}
	m.StepsLeft = b - 1
	cB = Fn1064(m, ay, C)
	a = m.M
	b = m.StepsLeft
	if cB == 0 {
		goto k
	}
	aA = cB
	goto j
cF:
	if C == 0 {
		goto cH
	}
	m.StepsLeft = b - 1
	cy = Fn1061(m, C)
	a = m.M
	b = m.StepsLeft
	if cy == 0 {
		goto k
	}
	az = cy
	goto Q
cI:
	cz = 0
	m.StepsLeft = b - 1
	cA = Fn10868(m, 4, cz)
	a = m.M
	b = m.StepsLeft
	if cA == cz {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	aA = cA
	goto j
cC:
	base.MemoryCopy(m, c, ay, cD)
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	goto t
au:
	cM = 3
	cN = cL + 1
	a3 = D - X
	cO = a3 + cN
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cP = base.B2i32(uint32(cO) < uint32(a3)) | base.B2i32(uint32(eh) < uint32(cO))
	if cP != 0 {
		goto cJ
	}
	cQ = cN * cM
cK:
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cP != 0 {
		goto cL
	}
	cR = ei + a3*3
cM:
	cS = cQ
	aD = cR
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aD+2))))
	l = ej | ek<<16
	if l == 1114112 {
		goto G
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(l) <= 65535 {
		goto cO
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ep = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if uint32(l) < uint32(cT) {
		goto cP
	}
	r = Y - 2
a:
	if uint32(r) < uint32(Y) {
		goto cQ
	}
	c7 = q
cR:
	ev = *(*int32)(unsafe.Add(a, uint32(c7)))
	aE = ev
cS:
	if aE&1073741312 == 55296 {
		goto cT
	}
	c8 = 0
cU:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	ew = base.B2i32(10 < uint32(ab))
	if 10 < uint32(ab) {
		goto cV
	}
	a7 = p
cW:
	c9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 10 < uint32(ab) {
		goto cX
	}
	da = 10
cY:
	if c9 != da {
		goto cZ
	}
	ey = m.G0
	ac = ey - 16
	m.G0 = ac
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 10 < uint32(n) {
		goto c0
	}
	E = n
c1:
	if E == -1 {
		goto R
	}
	if E != 0 {
		goto c2
	}
	ad = 0
c3:
	if ad == -1 {
		goto R
	}
	aF = ad + 1
	if uint32(aF) < uint32(E) {
		goto c4
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	dc = 10
	if uint32(n) <= uint32(dc) {
		goto c5
	}
	a9 = n
c6:
	if 10 <= uint32(ad) {
		goto c7
	}
	if 11 <= uint32(n) {
		goto c8
	}
B:
	m.G0 = ac + 16
	ez = *(*int32)(unsafe.Add(a, uint32(d)))
	eA = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = d
	dl = ez
	dm = eA
c9:
	bb = 3
	dn = dm + dl<<(uint(bb)%32)
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(dn))) = c8 | l
	eB = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = eB + 1
	do = cS - bb
	if do != 0 {
		cS = do
		aD = aD + bb
		goto cN
	}
	goto G
cJ:
	cQ = cM
	goto cK
cL:
	cR = 8388800
	goto cM
cO:
	el = *(*int32)(unsafe.Add(a, uint32(q)+16))
	em = *(*int32)(unsafe.Add(a, uint32(q)+4))
	en = int32(*(*uint16)(unsafe.Add(a, uint32(em+int32(uint32(l)>>5)&524286))))
	eo = *(*int32)(unsafe.Add(a, uint32(el+(en+l&63)<<2)))
	aE = eo
	goto cS
S:
	r = c6 + l&15
	goto a
da:
	m.StepsLeft = b - 1
	Fn301(m, 25124456, 93, 25124552)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(q)+44)))
	if eq != 0 {
		goto db
	}
	cU = 1020
dc:
	cV = cU + int32(uint32(l)>>14)
	Z = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(Z) <= uint32(cV) {
		r = Y - 1
		goto a
	}
	cW = 1
	cX = Y - cW
	aa = *(*int32)(unsafe.Add(a, uint32(q)+4))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(aa+cV<<(uint(cW)%32)))))
	cY = er + int32(uint32(l)>>9)&31
	if uint32(Z) <= uint32(cY) {
		r = cX
		goto a
	}
	a4 = int32(uint32(l) >> 4)
	cZ = a4 & 31
	c0 = int32(*(*int16)(unsafe.Add(a, uint32(aa+cY<<1))))
	c1 = c0 & 65535
	if 0 <= c0 {
		goto dd
	}
	c3 = Y - 1
	a5 = c1&32767 + (a4&24 | int32(uint32(cZ)>>3))
	if uint32(Z) <= uint32(a5) {
		r = c3
		goto a
	}
	c4 = a4 & 7
	c5 = c4 + a5 + 1
	if uint32(Z) <= uint32(c5) {
		r = c3
		goto a
	}
	a6 = 1
	et = int32(*(*uint16)(unsafe.Add(a, uint32(aa+c5<<(uint(a6)%32)))))
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(aa+a5<<(uint(a6)%32)))))
	c6 = et | eu<<(uint(c4<<(uint(a6)%32)+2)%32)&196608
	goto S
db:
	if uint32(cT) < 4097 {
		goto da
	}
	cU = 64
	goto dc
dd:
	c2 = c1 + cZ
	if uint32(Z) <= uint32(c2) {
		r = cX
		goto a
	}
	es = int32(*(*uint16)(unsafe.Add(a, uint32(aa+c2<<1))))
	c6 = es
	goto S
cQ:
	c7 = ep + r<<2
	goto cR
cT:
	c8 = aE << 24
	goto cU
cV:
	a7 = d
	goto cW
cX:
	da = ab
	goto cY
cZ:
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	if 10 < uint32(ab) {
		goto de
	}
	db = c
df:
	ba = a7
	dl = c9
	dm = db
	goto c9
de:
	db = ex
	goto df
l:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	goto B
T:
	dk = n << 3
	if dk == 0 {
		aI = aH
		goto l
	}
	base.MemoryCopy(m, aH, c, dk)
	aI = aH
	goto l
c8:
	di = a8 << 3
	if di != 0 {
		goto dg
	}
dh:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a8
	dj = a9 << 3
	if base.B2i32(536870911 < uint32(n))|base.B2i32(2147483645 <= uint32(dj)) == 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, ac+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	E = a8
	goto c1
c2:
	ad = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(E)) % 32))
	goto c3
c5:
	a9 = dc
	goto c6
c7:
	if n == aF {
		goto B
	}
	if 536870910 < uint32(ad) {
		goto C
	}
	F = aF << 3
	if 2147483644 < uint32(F) {
		goto C
	}
	if uint32(n) < 11 {
		goto dj
	}
	if 536870911 < uint32(n) {
		goto C
	}
	if uint32(a9<<3) < 2147483645 {
		goto dk
	}
C:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b - 1
	Fn193(m, 4, F)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	m.StepsLeft = b - 1
	dh = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if dh != 0 {
		aH = dh
		goto T
	}
	goto m
dk:
	if F == 0 {
		goto dm
	}
	m.StepsLeft = b - 1
	dg = Fn1064(m, aG, F)
	a = m.M
	b = m.StepsLeft
	if dg == 0 {
		goto m
	}
	aI = dg
	goto l
dj:
	if F == 0 {
		goto dl
	}
	m.StepsLeft = b - 1
	dd = Fn1061(m, F)
	a = m.M
	b = m.StepsLeft
	if dd == 0 {
		goto m
	}
	aH = dd
	goto T
dm:
	de = 0
	m.StepsLeft = b - 1
	df = Fn10868(m, 4, de)
	a = m.M
	b = m.StepsLeft
	if df == de {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	aI = df
	goto l
dg:
	base.MemoryCopy(m, c, aG, di)
	goto dh
di:
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	goto B
av:
	dq = dp
	goto aw
ax:
	dr = 21663888
	goto ay
aA:
	du = bd << 24
	goto aB
aC:
	dv = 65533
	goto aD
aE:
	dw = 120
	goto aF
aG:
	dy = G
	goto aH
aI:
	if 10 < uint32(G) {
		goto dn
	}
	dz = p
do:
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 10 < uint32(G) {
		goto dp
	}
	dA = c
dq:
	bg = dz
	dK = dx
	dL = dA
	goto aS
dn:
	dz = d
	goto do
dp:
	dA = eI
	goto dq
n:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	goto r
U:
	dJ = o << 3
	if dJ == 0 {
		aO = aN
		goto n
	}
	base.MemoryCopy(m, aN, c, dJ)
	aO = aN
	goto n
aR:
	dH = be << 3
	if dH != 0 {
		goto dr
	}
ds:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = be
	dI = bf << 3
	if base.B2i32(536870911 < uint32(o))|base.B2i32(2147483645 <= uint32(dI)) == 0 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, ae+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	H = be
	goto aK
aL:
	af = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(H)) % 32))
	goto aM
aO:
	bf = dB
	goto aP
aQ:
	if o == aL {
		goto r
	}
	if 536870910 < uint32(af) {
		goto D
	}
	I = aL << 3
	if 2147483644 < uint32(I) {
		goto D
	}
	if uint32(o) < 11 {
		goto du
	}
	if 536870911 < uint32(o) {
		goto D
	}
	if uint32(bf<<3) < 2147483645 {
		goto dv
	}
D:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	Fn193(m, 4, I)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	m.StepsLeft = b - 1
	dG = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if dG != 0 {
		aN = dG
		goto U
	}
	goto o
dv:
	if I == 0 {
		goto dx
	}
	m.StepsLeft = b - 1
	dF = Fn1064(m, aM, I)
	a = m.M
	b = m.StepsLeft
	if dF == 0 {
		goto o
	}
	aO = dF
	goto n
du:
	if I == 0 {
		goto dw
	}
	m.StepsLeft = b - 1
	dC = Fn1061(m, I)
	a = m.M
	b = m.StepsLeft
	if dC == 0 {
		goto o
	}
	aN = dC
	goto U
dx:
	dD = 0
	m.StepsLeft = b - 1
	dE = Fn10868(m, 4, dD)
	a = m.M
	b = m.StepsLeft
	if dE == dD {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	aO = dE
	goto n
dr:
	base.MemoryCopy(m, c, aM, dH)
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	goto r
an:
	aQ = eN
	goto ao
ap:
	dP = eP
	goto aq
as:
	m.StepsLeft = b
	return 0
}
func Fn1007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, dV, l, R, dW, dX, bo, bp, bq, S, dY, dZ, T, br, n, U int32
	var V, bs, bt, o, W, X, d0, d1, bu, bv, bw, Y, d2, d3, Z, bx int32
	var p, aa, ab, by, bz, q, h, bA, ac, d4, d5, bB, bC, bD, ad, d6 int32
	var d7, ae, bE, r, af, ag, bF, bG, E, ah, d8, d9, bH, bI, bJ, ai int32
	var ea, eb, aj, bK, s, ak, al, bL, bM, am, bN, ec, bO, ed, an, bP int32
	var bQ, ao, ee, ef, eg, ap, bR, bS, eh, aq, ar, as, bT, bU, at, ei int32
	var ej, bV, bW, bX, au, ek, el, av, bY, t, aw, ax, bZ, b0, b1, ay int32
	var az, aA, aB, em, en, b2, b3, b4, aC, eo, ep, aD, b5, u, aE, aF int32
	var b6, b7, F, aG, eq, c, i, b8, b9, ca, cb, cc, aH, er, es, cd int32
	var ce, cf, aI, et, eu, aJ, cg, v, aK, aL, ch, ci, G, cj, ck, H int32
	var ev, cl, aM, ew, ex, cm, cn, co, aN, ey, ez, aO, cp, w, aP, aQ int32
	var cq, cr, I, cs, ct, cu, aR, eA, eB, cv, cw, cx, aS, eC, eD, aT int32
	var cy, x, aU, aV, cz, cA, J, aW, K, eE, cB, cC, aX, eF, eG, cD int32
	var cE, cF, aY, eH, eI, aZ, cG, y, a0, a1, cH, cI, z, cJ, d, e int32
	var eJ, a2, eK, eL, cK, cL, cM, a3, eM, eN, a4, cN, A, a5, a6, cO int32
	var cP, cQ, eO, eP, cR, B, eQ, eR, eS int32
	var a7, cS, eT, a8, cT, cU, cV, cW, eU, a9, cX, cY, cZ, c0, eV, ba int64
	var c1, c2, c3, c4, eW, bb, c5, c6, c7, L, eX, bc, c8, eY, bd, c9 int64
	var eZ, be, da, db, dc, bf, dd, de, df, e0, bg, dg, dh, di, C, dj int64
	var dk, dl, e1, bh, dm, dn, do, N, dp, dq, dr, ds, e2, bi, dt, du int64
	var dv, O, dw, e3, bj, dx, dy, dz, dA, P, bk, dB, dC, dD, e4, bl int64
	var dE, dF, dG, j, dH, dI, dJ, dK, dL, D, dM, dN, dO, bm, dP, e5 int64
	var f, dQ, e6, bn, dR, dS, dT, k, e7, dU, g int64
	Q = 0
	a7 = 0
	dV = m.G0
	l = dV - 16
	m.G0 = l
	if base.B2i32(l1 == 1)|base.B2i32(36 < uint32(l1)) == Q {
		goto d
	}
	eq = m.G1
	*(*int32)(unsafe.Add(a, uint32(eq+40))) = 28
	g = 0
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return g
c:
	e7 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if 0 <= e7 {
		goto t
	}
u:
	if uint64(k) < uint64(l3) {
		goto f
	}
	if base.I32_wrap_i64(l3)&1|B == 0 {
		goto v
	}
	if uint64(k) <= uint64(l3) {
		goto f
	}
	eS = m.G1
	*(*int32)(unsafe.Add(a, uint32(eS+40))) = 68
	g = l3
	goto b
a:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[0]))))
	if uint32(d) <= uint32(eJ) {
		B = h
		k = f
		goto c
	}
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if a2 != eK {
		goto x
	}
	cK = 0
	dQ = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	e6 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bn = e6 + base.I64_extend_i32_s(cL-cM)
	if base.B2i32(base.B2i32(dQ == 0) == cK)&base.B2i32(dQ <= bn) == cK {
		goto y
	}
	a4 = cL
	cN = cM
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = a4
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = bn + base.I64_extend_i32_s(cN-a4)
	cP = -1
A:
	cQ = cP
B:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[0]))))
	if uint32(eO) < uint32(d) {
		goto w
	}
	eP = m.G1
	*(*int32)(unsafe.Add(a, uint32(eP+40))) = 68
	if l3&1 == 0 {
		goto C
	}
	cR = 0
D:
	B = cR
	k = l3
	goto c
e:
	if c&(c-1) != 0 {
		goto E
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[0]))))
	if uint32(c) <= uint32(b9) {
		d = c
		e = i
		f = a7
		goto a
	}
	ca = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(c*23)>>5)&7)+uint32(_consts[1]))))
	cb = b9
	cc = Q
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	er = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aH != er {
		goto G
	}
	cd = 0
	dl = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	e1 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bh = e1 + base.I64_extend_i32_s(ce-cf)
	if base.B2i32(base.B2i32(dl == 0) == cd)&base.B2i32(dl <= bh) == cd {
		goto H
	}
	aJ = ce
	cg = cf
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = bh + base.I64_extend_i32_s(cg-aJ)
	ci = -1
J:
	G = ci
K:
	cj = cc << (uint(ca) % 32)
	ck = int32(int64(cb) | int64(cj))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[0]))))
	ev = base.B2i32(uint32(c) <= uint32(H))
	if base.B2i32(ev == 0)&base.B2i32(uint32(cj) < 134217728) != 0 {
		cb = H
		cc = ck
		goto F
	}
	N = base.I64_extend_i32_u(ck)
	if uint32(c) <= uint32(H) {
		d = c
		e = G
		f = N
		goto a
	}
	dp = base.I64_extend_i32_u(ca)
	dq = int64(base.Ui64(int64(-1)) >> (uint(dp) % 64))
	if uint64(dq) < uint64(N) {
		d = c
		e = G
		f = N
		goto a
	}
	cl = H
	dr = N
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aM != ew {
		goto M
	}
	cm = 0
	ds = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	e2 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bi = e2 + base.I64_extend_i32_s(cn-co)
	if base.B2i32(base.B2i32(ds == 0) == cm)&base.B2i32(ds <= bi) == cm {
		goto N
	}
	aO = cn
	cp = co
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aO
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = bi + base.I64_extend_i32_s(cp-aO)
	cr = -1
P:
	I = cr
Q:
	O = dr<<(uint(dp)%64) | base.I64_extend_i32_u(cl)&255
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[0]))))
	if uint32(c) <= uint32(cs) {
		d = c
		e = I
		f = O
		goto a
	}
	if uint64(O) <= uint64(dq) {
		cl = cs
		dr = O
		goto L
	}
	d = c
	e = I
	f = O
	goto a
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if R != dW {
		goto R
	}
	bo = 0
	cS = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	eT = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a8 = eT + base.I64_extend_i32_s(bp-bq)
	if base.B2i32(base.B2i32(cS == 0) == bo)&base.B2i32(cS <= a8) == bo {
		goto S
	}
	T = bp
	br = bq
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = T
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = a8 + base.I64_extend_i32_s(br-T)
	bt = -1
U:
	o = bt
V:
	if uint32(o-9) < 5 {
		goto d
	}
	switch o - 32 {
	case 0:
		goto d
	default:
		q = o
		h = Q
	case 11, 13:
		goto W
	}
g:
	bA = 0
	if base.B2i32(l1 != bA)&base.B2i32(l1 != 16)|base.B2i32(q != 48) == bA {
		goto X
	}
	if l1 != 0 {
		goto Y
	}
	ao = 10
Z:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[0]))))
	if uint32(ee) < uint32(ao) {
		aq = ao
		ar = q
		goto h
	}
	c8 = 0
	eY = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if c8 <= eY {
		goto aa
	}
ab:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bd
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(eg - ap)
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(bR-ap) <= bd) != 0 {
		goto ac
	}
	bS = ap + base.I32_wrap_i64(bd)
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bS
	eh = m.G1
	*(*int32)(unsafe.Add(a, uint32(eh+40))) = 28
	g = c8
	goto b
W:
	if o == 45 {
		goto ae
	}
	W = 0
af:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if X != d0 {
		goto ag
	}
	bu = 0
	cW = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	eU = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a9 = eU + base.I64_extend_i32_s(bv-bw)
	if base.B2i32(base.B2i32(cW == 0) == bu)&base.B2i32(cW <= a9) == bu {
		goto ah
	}
	Z = bv
	bx = bw
ai:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = a9 + base.I64_extend_i32_s(bx-Z)
	bz = -1
aj:
	q = bz
	h = W
	goto g
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R + 1
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	o = dX
	goto V
ak:
	cT = a8 + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cU = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if cU == 0 {
		V = U
		goto i
	}
	cV = cU - cT
	if base.I64_extend_i32_s(U-n) <= cV {
		V = U
		goto i
	}
	V = n + base.I32_wrap_i64(cV)
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = V
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = cT + base.I64_extend_i32_s(bs-n)
	if uint32(n) <= uint32(bs) {
		goto al
	}
am:
	bt = S
	goto U
S:
	m.StepsLeft = b - 1
	S = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= S {
		goto ak
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = dY
	br = dZ
	goto T
al:
	*(*uint8)(unsafe.Add(a, uint32(n-1))) = uint8(S)
	goto am
ae:
	W = -1
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X + 1
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	q = d1
	h = W
	goto g
an:
	cX = a9 + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cY = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if cY == 0 {
		ab = aa
		goto j
	}
	cZ = cY - cX
	if base.I64_extend_i32_s(aa-p) <= cZ {
		ab = aa
		goto j
	}
	ab = p + base.I32_wrap_i64(cZ)
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ab
	by = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = cX + base.I64_extend_i32_s(by-p)
	if uint32(p) <= uint32(by) {
		goto ao
	}
ap:
	bz = Y
	goto aj
ah:
	m.StepsLeft = b - 1
	Y = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= Y {
		goto an
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Z = d2
	bx = d3
	goto ai
ao:
	*(*uint8)(unsafe.Add(a, uint32(p-1))) = uint8(Y)
	goto ap
h:
	if aq != 10 {
		c = aq
		i = ar
		goto e
	}
	as = ar - 48
	if uint32(as) <= 9 {
		goto aq
	}
	aA = as
	bf = a7
ar:
	if 9 < uint32(aA) {
		B = h
		k = bf
		goto c
	}
	dd = bf * 10
	de = base.I64_extend_i32_u(aA)
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	em = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aB != em {
		goto at
	}
	b2 = 0
	df = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	e0 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bg = e0 + base.I64_extend_i32_s(b3-b4)
	if base.B2i32(base.B2i32(df == 0) == b2)&base.B2i32(df <= bg) == b2 {
		goto au
	}
	aD = b3
	b5 = b4
av:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aD
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = bg + base.I64_extend_i32_s(b5-aD)
	b7 = -1
aw:
	F = b7
ax:
	aG = F - 48
	C = dd + de
	if base.B2i32(uint32(aG) <= 9)&base.B2i32(uint64(C) < 1844674407370955162) == 0 {
		goto ay
	}
	dj = C * 10
	dk = base.I64_extend_i32_u(aG)
	if uint64(dj) <= uint64(dk^-1) {
		dd = dj
		de = dk
		goto as
	}
	d = 10
	e = F
	f = C
	goto a
X:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ac != d4 {
		goto az
	}
	bB = 0
	c0 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	eV = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ba = eV + base.I64_extend_i32_s(bC-bD)
	if base.B2i32(base.B2i32(c0 == 0) == bB)&base.B2i32(c0 <= ba) == bB {
		goto aA
	}
	ae = bC
	bE = bD
aB:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = ba + base.I64_extend_i32_s(bE-ae)
	bG = -1
aC:
	E = bG
aD:
	if E&-33 == 88 {
		goto aE
	}
	if l1 != 0 {
		aq = l1
		ar = E
		goto h
	}
	c = 8
	i = E
	goto e
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac + 1
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	E = d5
	goto aD
aF:
	c1 = ba + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c2 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if c2 == 0 {
		ag = af
		goto k
	}
	c3 = c2 - c1
	if base.I64_extend_i32_s(af-r) <= c3 {
		ag = af
		goto k
	}
	ag = r + base.I32_wrap_i64(c3)
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ag
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = c1 + base.I64_extend_i32_s(bF-r)
	if uint32(r) <= uint32(bF) {
		goto aG
	}
aH:
	bG = ad
	goto aC
aA:
	m.StepsLeft = b - 1
	ad = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= ad {
		goto aF
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ae = d6
	bE = d7
	goto aB
aG:
	*(*uint8)(unsafe.Add(a, uint32(r-1))) = uint8(ad)
	goto aH
aE:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ah != d8 {
		goto aI
	}
	bH = 0
	c4 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	eW = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bb = eW + base.I64_extend_i32_s(bI-bJ)
	if base.B2i32(base.B2i32(c4 == 0) == bH)&base.B2i32(c4 <= bb) == bH {
		goto aJ
	}
	aj = bI
	bK = bJ
aK:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = bb + base.I64_extend_i32_s(bK-aj)
	bM = -1
aL:
	am = bM
aM:
	bN = 16
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[0]))))
	if uint32(ec) < uint32(bN) {
		c = bN
		i = am
		goto e
	}
	L = 0
	eX = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if L <= eX {
		goto aN
	}
	if l2 != 0 {
		g = L
		goto b
	}
aO:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = bc
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(ed - an)
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(bP-an) <= bc) != 0 {
		goto aP
	}
	bQ = an + base.I32_wrap_i64(bc)
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bQ
	g = L
	goto b
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah + 1
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	am = d9
	goto aM
aR:
	c5 = bb + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c6 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if c6 == 0 {
		al = ak
		goto l
	}
	c7 = c6 - c5
	if base.I64_extend_i32_s(ak-s) <= c7 {
		al = ak
		goto l
	}
	al = s + base.I32_wrap_i64(c7)
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = al
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = c5 + base.I64_extend_i32_s(bL-s)
	if uint32(s) <= uint32(bL) {
		goto aS
	}
aT:
	bM = ai
	goto aL
aJ:
	m.StepsLeft = b - 1
	ai = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= ai {
		goto aR
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aj = ea
	bK = eb
	goto aK
aS:
	*(*uint8)(unsafe.Add(a, uint32(s-1))) = uint8(ai)
	goto aT
aN:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bO - 1
	if l2 == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bO - 2
	g = L
	goto b
aP:
	bQ = bP
	goto aQ
Y:
	ao = l1
	goto Z
aa:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ef - 1
	goto ab
ac:
	bS = bR
	goto ad
aq:
	bT = as
	bU = 0
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if at != ei {
		goto aV
	}
	bV = 0
	c9 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	eZ = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	be = eZ + base.I64_extend_i32_s(bW-bX)
	if base.B2i32(base.B2i32(c9 == 0) == bV)&base.B2i32(c9 <= be) == bV {
		goto aW
	}
	av = bW
	bY = bX
aX:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = av
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = be + base.I64_extend_i32_s(bY-av)
	b0 = -1
aY:
	b1 = b0
aZ:
	ay = bU*10 + bT
	az = b1 - 48
	if base.B2i32(uint32(ay) < 429496729)&base.B2i32(uint32(az) <= 9) != 0 {
		bT = az
		bU = ay
		goto aU
	}
	aA = az
	bf = base.I64_extend_i32_u(ay)
	goto ar
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at + 1
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	b1 = ej
	goto aZ
a0:
	da = be + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	db = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if db == 0 {
		ax = aw
		goto m
	}
	dc = db - da
	if base.I64_extend_i32_s(aw-t) <= dc {
		ax = aw
		goto m
	}
	ax = t + base.I32_wrap_i64(dc)
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ax
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = da + base.I64_extend_i32_s(bZ-t)
	if uint32(t) <= uint32(bZ) {
		goto a1
	}
a2:
	b0 = au
	goto aY
aW:
	m.StepsLeft = b - 1
	au = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= au {
		goto a0
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	el = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	av = ek
	bY = el
	goto aX
a1:
	*(*uint8)(unsafe.Add(a, uint32(t-1))) = uint8(au)
	goto a2
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aB + 1
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	F = en
	goto ax
a3:
	dg = bg + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dh = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if dh == 0 {
		aF = aE
		goto n
	}
	di = dh - dg
	if base.I64_extend_i32_s(aE-u) <= di {
		aF = aE
		goto n
	}
	aF = u + base.I32_wrap_i64(di)
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aF
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = dg + base.I64_extend_i32_s(b6-u)
	if uint32(u) <= uint32(b6) {
		goto a4
	}
a5:
	b7 = aC
	goto aw
au:
	m.StepsLeft = b - 1
	aC = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= aC {
		goto a3
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aD = eo
	b5 = ep
	goto av
a4:
	*(*uint8)(unsafe.Add(a, uint32(u-1))) = uint8(aC)
	goto a5
ay:
	if 9 < uint32(aG) {
		B = h
		k = C
		goto c
	}
	d = 10
	e = F
	f = C
	goto a
a6:
	ct = 0
	cu = b8
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aR != eA {
		goto a8
	}
	cv = 0
	dw = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	e3 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bj = e3 + base.I64_extend_i32_s(cw-cx)
	if base.B2i32(base.B2i32(dw == 0) == cv)&base.B2i32(dw <= bj) == cv {
		goto a9
	}
	aT = cw
	cy = cx
ba:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aT
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = bj + base.I64_extend_i32_s(cy-aT)
	cA = -1
bb:
	J = cA
bc:
	aW = cu + c*ct
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[0]))))
	eE = base.B2i32(uint32(c) <= uint32(K))
	if base.B2i32(eE == 0)&base.B2i32(uint32(aW) < 119304647) != 0 {
		ct = aW
		cu = K
		goto a7
	}
	dA = base.I64_extend_i32_u(aW)
	if uint32(c) <= uint32(K) {
		d = c
		e = J
		f = dA
		goto a
	}
	P = base.I64_extend_i32_u(c)
	cB = J
	cC = K
	bk = dA
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = bk * P
	dC = base.I64_extend_i32_u(cC) & 255
	if uint64(dC^-1) < uint64(dB) {
		d = c
		e = cB
		f = bk
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aX != eF {
		goto be
	}
	cD = 0
	dD = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	e4 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bl = e4 + base.I64_extend_i32_s(cE-cF)
	if base.B2i32(base.B2i32(dD == 0) == cD)&base.B2i32(dD <= bl) == cD {
		goto bf
	}
	aZ = cE
	cG = cF
bg:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = bl + base.I64_extend_i32_s(cG-aZ)
	cI = -1
bh:
	z = cI
bi:
	j = dB + dC
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[0]))))
	if uint32(c) <= uint32(cJ) {
		d = c
		e = z
		f = j
		goto a
	}
	dH = 0
	dI = 4294967295
	dJ = j & dI
	dK = P & dI
	dL = dJ * dK
	D = 32
	dM = int64(uint64(j) >> (uint(D) % 64))
	dN = dK * dM
	dO = int64(uint64(P) >> (uint(D) % 64))
	bm = dN + dJ*dO
	dP = dL + bm<<(uint(D)%64)
	*(*int64)(unsafe.Add(a, uint32(l))) = dP
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(dP) < uint64(dL))) + (dM*dO + (base.I64_extend_i32_u(base.B2i32(uint64(bm) < uint64(dN)))<<(uint(D)%64) | int64(uint64(bm)>>(uint(D)%64)))) + (P*dH + dH*j)
	e5 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if e5 == 0 {
		cB = z
		cC = cJ
		bk = j
		goto bd
	}
	d = c
	e = z
	f = j
	goto a
E:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[0]))))
	if uint32(b8) < uint32(c) {
		goto a6
	}
	d = c
	e = i
	f = a7
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aH + 1
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	G = es
	goto K
bj:
	dm = bh + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dn = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if dn == 0 {
		aL = aK
		goto o
	}
	do = dn - dm
	if base.I64_extend_i32_s(aK-v) <= do {
		aL = aK
		goto o
	}
	aL = v + base.I32_wrap_i64(do)
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aL
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = dm + base.I64_extend_i32_s(ch-v)
	if uint32(v) <= uint32(ch) {
		goto bk
	}
bl:
	ci = aI
	goto J
H:
	m.StepsLeft = b - 1
	aI = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= aI {
		goto bj
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aJ = et
	cg = eu
	goto I
bk:
	*(*uint8)(unsafe.Add(a, uint32(v-1))) = uint8(aI)
	goto bl
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aM + 1
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	I = ex
	goto Q
bm:
	dt = bi + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	du = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if du == 0 {
		aQ = aP
		goto p
	}
	dv = du - dt
	if base.I64_extend_i32_s(aP-w) <= dv {
		aQ = aP
		goto p
	}
	aQ = w + base.I32_wrap_i64(dv)
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aQ
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = dt + base.I64_extend_i32_s(cq-w)
	if uint32(w) <= uint32(cq) {
		goto bn
	}
bo:
	cr = aN
	goto P
N:
	m.StepsLeft = b - 1
	aN = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= aN {
		goto bm
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aO = ey
	cp = ez
	goto O
bn:
	*(*uint8)(unsafe.Add(a, uint32(w-1))) = uint8(aN)
	goto bo
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aR + 1
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	J = eB
	goto bc
bp:
	dx = bj + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dy = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if dy == 0 {
		aV = aU
		goto q
	}
	dz = dy - dx
	if base.I64_extend_i32_s(aU-x) <= dz {
		aV = aU
		goto q
	}
	aV = x + base.I32_wrap_i64(dz)
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aV
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = dx + base.I64_extend_i32_s(cz-x)
	if uint32(x) <= uint32(cz) {
		goto bq
	}
br:
	cA = aS
	goto bb
a9:
	m.StepsLeft = b - 1
	aS = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= aS {
		goto bp
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aT = eC
	cy = eD
	goto ba
bq:
	*(*uint8)(unsafe.Add(a, uint32(x-1))) = uint8(aS)
	goto br
be:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX + 1
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	z = eG
	goto bi
bs:
	dE = bl + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dF = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if dF == 0 {
		a1 = a0
		goto r
	}
	dG = dF - dE
	if base.I64_extend_i32_s(a0-y) <= dG {
		a1 = a0
		goto r
	}
	a1 = y + base.I32_wrap_i64(dG)
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = a1
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = dE + base.I64_extend_i32_s(cH-y)
	if uint32(y) <= uint32(cH) {
		goto bt
	}
bu:
	cI = aY
	goto bh
bf:
	m.StepsLeft = b - 1
	aY = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= aY {
		goto bs
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aZ = eH
	cG = eI
	goto bg
bt:
	*(*uint8)(unsafe.Add(a, uint32(y-1))) = uint8(aY)
	goto bu
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a2 + 1
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	cQ = eL
	goto B
bv:
	dR = bn + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dS = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if dS == 0 {
		a6 = a5
		goto s
	}
	dT = dS - dR
	if base.I64_extend_i32_s(a5-A) <= dT {
		a6 = a5
		goto s
	}
	a6 = A + base.I32_wrap_i64(dT)
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = a6
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = dR + base.I64_extend_i32_s(cO-A)
	if uint32(A) <= uint32(cO) {
		goto bw
	}
bx:
	cP = a3
	goto A
y:
	m.StepsLeft = b - 1
	a3 = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= a3 {
		goto bv
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a4 = eM
	cN = eN
	goto z
bw:
	*(*uint8)(unsafe.Add(a, uint32(A-1))) = uint8(a3)
	goto bx
C:
	cR = h
	goto D
t:
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eQ - 1
	goto u
f:
	dU = base.I64_extend_i32_s(B)
	g = k ^ dU - dU
	goto b
v:
	eR = m.G1
	*(*int32)(unsafe.Add(a, uint32(eR+40))) = 68
	g = l3 - 1
	goto b
}
func Fn1429(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bN, b, bO, o, aq, ar, as, at, h, au, av, aw, bP, w, x, J int32
	var K, i, j, ax, bQ, ay, y, az, bR, L, aA, bS, aB, aC, aD, bT int32
	var N, aE, bU, aF, aG, bV, bW, bX, bY, bZ, aH, b0, O, P, aI, z int32
	var k, l, aJ, Q, b1, b2, b3, b4, b5, b6, b7, b8, b9, aK, R, aL int32
	var p, ca, cb, d, cc, q, aM, S, aN, A, aO, aP, aQ, aR, T, aS int32
	var aT, aU, cd, aV, aW, aX, aY, aZ, U, V, W, a0, ce, a1, a2, a3 int32
	var X, Y, a4, cf, cg, a5, a6, ch, ci, B, cj, e, C, a7, Z, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, a8, aa, a9, r, ct, ba, cu, f int32
	var cv, s, bb, ab, bc, D, bd, be, bf, bg, ac, bh, bi, bj, cw, bk int32
	var bl, bm, bn, bo, ad, ae, af, bp, cx, bq, br, bs, ag, ah, bt, cy int32
	var cz, bu, bv, cA, cB, E, cC, bw, ai, t, F, cD, aj, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, u, G, cN, ak, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, al, v, cY, cZ, am, c0, c1, c2, c3, an, c4, c5 int32
	var bx, by, c6, c7, c8, bz, bA, bB, c9, da, db, bC, bD, dc, dd, bE int32
	var bF, bG, de, df, dg, dh, bH, di, H, dj int32
	var bI, bJ, I, n, dk, g, ao, dl, dm, ap, bK, bL, bM, dn int64
	_, _ = cj, cC
	bN = m.G0
	b = bN - 112
	m.G0 = b
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	o = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bO
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ar != 0 {
		goto m
	}
	bI = *(*int64)(unsafe.Add(a, uint32(aq+16)))
	if bI&-4294967296 != -523986010112 {
		goto n
	}
	as = 0
o:
	at = as
p:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(at) | -498216206336
	h = *(*int32)(unsafe.Add(a, uint32(aq+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	bJ = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 40
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(o))) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	au = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if av == 0 {
		goto q
	}
	aw = b + 48
	bP = m.G1
	w = bP + 172
	x = av
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(J+x<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	if K == 0 {
		O = x
		P = J
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(K&-1048576)))
	if i == 0 {
		O = x
		P = J
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 4
	j = i + 128
	ax = b + 56
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if bQ != 1 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+256))
	az = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if az != 0 {
		goto s
	}
t:
	aD = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if aD != 0 {
		goto u
	}
v:
	bV = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if bV != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(bY) < uint32(bZ) {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3388(m, i, 20)
	a = m.M
	c = m.StepsLeft
f:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aH == 0 {
		goto y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	O = aH
	P = b0
h:
	aI = O - 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aI
	z = P + aI<<2
	k = *(*int32)(unsafe.Add(a, uint32(z)))
	if k == 0 {
		goto a
	}
	l = k & -1048576
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aJ == 0 {
		goto z
	}
	p = aJ
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if ca != 1 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)+156))
	if z == cb {
		goto B
	}
	d = p + 128
	cc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cc == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = -2
	S = *(*int32)(unsafe.Add(a, uint32(b+56)))
	aN = S * -480352335
	if uint32(aN) <= 1 {
		goto C
	}
	A = aN & aM
D:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aP = int32(uint32(A) >> (uint(aO) % 32))
	aQ = aP << 2
	aR = q + aQ
	T = *(*int32)(unsafe.Add(a, uint32(aR)))
	if T == 0 {
		goto a
	}
	aS = 32 - aO
	if q != 0 {
		goto E
	}
	aT = 0
F:
	aU = q + aT<<2
	if A == T&-2 {
		goto G
	}
H:
	aV = -1
	aW = int32(int64(aV<<(uint(aS)%32)) ^ int64(aV))
	aX = aW & (aP + 1)
	aY = q + aX<<2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ == 0 {
		goto a
	}
	U = 2
	V = aZ
	W = aX
	a0 = aY
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if A == V&-2 {
		goto J
	}
K:
	a1 = (U + W) & aW
	a2 = q + a1<<2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 != 0 {
		U = U + 1
		V = a3
		W = a1
		a0 = a2
		goto I
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == 0 {
		goto b
	}
	C = e & -1048576
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a7 == 0 {
		goto L
	}
	r = a7
M:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	ba = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	if ct != 1 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(r)+156))
	if ba == cu {
		goto N
	}
	f = r + 128
	cv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cv == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bb = -2
	ab = *(*int32)(unsafe.Add(a, uint32(b+56)))
	bc = ab * -480352335
	if uint32(bc) <= 1 {
		goto O
	}
	D = bc & bb
P:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	be = int32(uint32(D) >> (uint(bd) % 32))
	bf = be << 2
	bg = s + bf
	ac = *(*int32)(unsafe.Add(a, uint32(bg)))
	if ac == 0 {
		goto b
	}
	bh = 32 - bd
	if s != 0 {
		goto Q
	}
	bi = 0
R:
	bj = s + bi<<2
	if D == ac&-2 {
		goto S
	}
T:
	bk = -1
	bl = int32(int64(bk<<(uint(bh)%32)) ^ int64(bk))
	bm = bl & (be + 1)
	bn = s + bm<<2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo == 0 {
		goto b
	}
	ad = 2
	ae = bo
	af = bm
	bp = bn
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if D == ae&-2 {
		goto V
	}
W:
	bq = (ad + af) & bl
	br = s + bq<<2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs != 0 {
		ad = ad + 1
		ae = bs
		af = bq
		bp = br
		goto U
	}
b:
	bw = e + 32
	I = *(*int64)(unsafe.Add(a, uint32(bw)))
	if base.B2i32(I&-4294967296 == -523986010112)|base.B2i32(I&4294967295 == 0) == 0 {
		goto X
	}
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bC != 0 {
		x = bC
		goto r
	}
	bD = 1
Z:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bE = bD
	bF = dc
	bG = dd
aa:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	de = *(*int32)(unsafe.Add(a, uint32(b)+24))
	df = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	dg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	m.G0 = b + 112
	m.StepsLeft = c
	return bE
m:
	at = ar
	goto p
n:
	as = base.I32_wrap_i64(bI)
	goto o
y:
	bH = 0
	di = m.G0
	H = di - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	m.StepsLeft = c - 1
	dj = Fn10873(m, 8584077, H)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = dj
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bE = 1
	bF = o
	bG = au
	goto aa
ab:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bR = *(*int32)(unsafe.Add(a, uint32(y)+8))
	L = bR
	aA = az << 2
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(ay-bS) <= 1048575 {
		goto f
	}
	aB = 4
	aC = aA - aB
	if aC != 0 {
		L = L + aB
		aA = aC
		goto ac
	}
	goto t
u:
	bT = *(*int32)(unsafe.Add(a, uint32(y)+80))
	N = bT
	aE = aD << 2
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(ay-bU) <= 1048575 {
		goto f
	}
	aF = 4
	aG = aE - aF
	if aG != 0 {
		N = N + aF
		aE = aG
		goto ad
	}
	goto v
w:
	m.StepsLeft = c - 1
	bW = Fn1535(m, j, i+156)
	a = m.M
	c = m.StepsLeft
	if bW == 0 {
		goto ab
	}
	goto x
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+32))
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+8))))
	if b1 == 0 {
		goto a
	}
	b2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(b2)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		R = l
		goto i
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if b3 == 1 {
		goto ae
	}
af:
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, b7, k, b9)
	a = m.M
	c = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if aK == 0 {
		goto a
	}
	R = aK & -1048576
i:
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	if aL == 0 {
		goto a
	}
	p = aL
	goto A
ae:
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+68))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if b5 != b6 {
		R = l
		goto i
	}
	goto af
B:
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = 0
	goto a
C:
	A = aM
	goto D
E:
	aT = int32(1) << (uint(aS) % 32)
	goto F
j:
	if uint32(X) < 2 {
		goto a
	}
	if X&1 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
ah:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = 1
	a6 = cg - a5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a6
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ci != 0 {
		goto ai
	}
	B = 0
aj:
	if base.B2i32(uint32(B) < 5)|base.B2i32(uint32(int32(uint32(B)>>2)) < uint32(a6)) != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	cj = Fn1135(m, d, int32(uint32(B)>>1))
	a = m.M
	c = m.StepsLeft
	goto a
G:
	cd = *(*int32)(unsafe.Add(a, uint32(aQ+aU)))
	if cd == S {
		X = T
		Y = aR
		goto j
	}
	goto H
J:
	ce = *(*int32)(unsafe.Add(a, uint32(aU+W<<2)))
	if ce == S {
		X = V
		Y = a0
		goto j
	}
	goto K
ag:
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4
	cf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cf + a4
	goto ah
ai:
	B = a5 << (uint(32-ch) % 32)
	goto aj
L:
	Z = *(*int32)(unsafe.Add(a, uint32(C)+32))
	ck = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)+8))))
	if ck == 0 {
		goto b
	}
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(cl)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		aa = e
		goto k
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	if cm == 1 {
		goto ak
	}
al:
	cq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, cq, e, cs)
	a = m.M
	c = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a8 == 0 {
		goto b
	}
	aa = a8
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(aa&-1048576)))
	if a9 == 0 {
		goto b
	}
	r = a9
	goto M
ak:
	cn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+68))
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if co != cp {
		aa = e
		goto k
	}
	goto al
N:
	*(*int32)(unsafe.Add(a, uint32(r)+156)) = 0
	goto b
O:
	D = bb
	goto P
Q:
	bi = int32(1) << (uint(bh) % 32)
	goto R
l:
	if uint32(ag) < 2 {
		goto b
	}
	if ag&1 != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
an:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bu = 1
	bv = cz - bu
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bv
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cB != 0 {
		goto ao
	}
	E = 0
ap:
	if base.B2i32(uint32(E) < 5)|base.B2i32(uint32(int32(uint32(E)>>2)) < uint32(bv)) != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	cC = Fn1135(m, f, int32(uint32(E)>>1))
	a = m.M
	c = m.StepsLeft
	goto b
S:
	cw = *(*int32)(unsafe.Add(a, uint32(bf+bj)))
	if cw == ab {
		ag = ac
		ah = bg
		goto l
	}
	goto T
V:
	cx = *(*int32)(unsafe.Add(a, uint32(bj+af<<2)))
	if cx == ab {
		ag = ae
		ah = bp
		goto l
	}
	goto W
am:
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bt
	cy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cy + bt
	goto an
ao:
	E = bu << (uint(32-cA) % 32)
	goto ap
X:
	ai = e + 40
	n = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	if uint64(I) < 18446743571198377984 {
		g = n
		goto c
	}
	t = base.I32_wrap_i64(I)
	F = t & -1048576
	cD = *(*int32)(unsafe.Add(a, uint32(F)))
	if cD != 0 {
		g = n
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(F)+32))
	cE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)+8))))
	if cE == 0 {
		g = n
		goto c
	}
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(t)>>6)&16380-192)))))
	if int32(uint32(cF)>>(uint(int32(uint32(t)>>3))%32))&1 != 0 {
		g = n
		goto c
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	if cG == 1 {
		goto aq
	}
ar:
	cK = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(t&-4096)+4)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, cK, t, cM)
	a = m.M
	c = m.StepsLeft
	dk = *(*int64)(unsafe.Add(a, uint32(ai)))
	g = dk
c:
	*(*int64)(unsafe.Add(a, uint32(bw))) = -523986010112
	if uint64(g) < 18446743571198377984 {
		goto d
	}
	u = base.I32_wrap_i64(g)
	G = u & -1048576
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	if cN != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(G)+32))
	cO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)+8))))
	if cO == 0 {
		goto d
	}
	cP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(u)>>6)&16380-192)))))
	if int32(uint32(cP)>>(uint(int32(uint32(u)>>3))%32))&1 != 0 {
		goto d
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	if cQ == 1 {
		goto as
	}
at:
	cU = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, cU, u, cW)
	a = m.M
	c = m.StepsLeft
d:
	ao = -523986010112
	*(*int64)(unsafe.Add(a, uint32(ai))) = ao
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 76
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 56
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 104
	dl = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cX
	v = b + 56
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	dm = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(cY-16))) = dm
	cZ = *(*int32)(unsafe.Add(a, uint32(v)))
	ap = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(cZ-8))) = ap
	if ap&-4294967296 != -498216206336 {
		goto g
	}
	am = base.I32_wrap_i64(ap)
	c0 = *(*int32)(unsafe.Add(a, uint32(am)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+6)))
	if c3&2 == 0 {
		goto g
	}
	bK = *(*int64)(unsafe.Add(a, uint32(aw)))
	if bK&-4294967296 != -498216206336 {
		goto e
	}
	an = base.I32_wrap_i64(bK)
	c4 = *(*int32)(unsafe.Add(a, uint32(an)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bx = *(*int32)(unsafe.Add(a, uint32(c5)))
	if base.B2i32(bx != 25515568)&base.B2i32(bx != 25515592) != 0 {
		goto e
	}
	bL = *(*int64)(unsafe.Add(a, uint32(an+16)))
	if bL&96 != 0 {
		goto e
	}
	by = base.I32_wrap_i64(bL)
	if by&128|base.B2i32(by&7 == 6) != 0 {
		goto e
	}
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(an+32))))
	if bM == 0 {
		goto e
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(bM))+8)))
	if c6&14 == 0 {
		goto g
	}
e:
	c7 = *(*int32)(unsafe.Add(a, uint32(v)))
	c8 = *(*int32)(unsafe.Add(a, uint32(am+56)))
	bz = *(*int32)(unsafe.Add(a, uint32(c8)+840))
	if bz != 0 {
		goto au
	}
	bA = am
av:
	*(*int64)(unsafe.Add(a, uint32(c7-8))) = base.I64_extend_i32_u(bA) | -498216206336
g:
	m.StepsLeft = c - 1
	bB = Fn5155(m, l0, v, 0, al)
	a = m.M
	c = m.StepsLeft
	if bB != 0 {
		goto aw
	}
ax:
	da = *(*int32)(unsafe.Add(a, uint32(b)+76))
	db = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	if bB == 0 {
		bD = al
		goto Z
	}
	goto Y
aq:
	cH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+68))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if cI != cJ {
		g = n
		goto c
	}
	goto ar
as:
	cR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+68))
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	if cS != cT {
		goto d
	}
	goto at
au:
	bA = bz
	goto av
aw:
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	dn = *(*int64)(unsafe.Add(a, uint32(c9-16)))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = dn
	goto ax
}
func Fn1958(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, aS, aT, bX, bY, G, bZ, b0, X, b1, b2, k, Y, b3, Z int32
	var aU, aa, b4, ab, aV, s, aW, t, H, b5, ac, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, d, aX, l, aY, cg, ch, aZ, ad, ae, af, a0 int32
	var ci, cj, ck, cl, cm, I, u, a1, v, J, cn, ag, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, e, a2, n, a3, cy, cz, a4, ah, ai, aj int32
	var a5, cA, cB, cC, cD, cE, w, x, a6, y, K, cF, ak, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, f, a7, o, a8, cQ, cR, a9, al, am int32
	var an, ba, cS, cT, cU, cV, cW, L, z, bb, A, N, cX, ao, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, g, bc, p, bd, c8, c9, be, ap int32
	var aq, ar, bf, da, db, dc, dd, de, df, dg, bg, dh, di, dj, as, dk int32
	var at, bh, au, dl, av, bi, bj, bk, bl, bm, dm, B, bn, dn, do, bo int32
	var dp, dq, aw, bp, bq, ax, dr, ds, dt, O, du, dv, dw, br, ay, dx int32
	var bs, dy, dz, dA, az, dB, aA, bt, aB, dC, aC, bu, P, C, Q, bv int32
	var D, R, dD, aD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, h, bw int32
	var q, bx, dO, dP, by, aE, aF, aG, bz, dQ, dR, dS, dT, dU, S, dV int32
	var T, dW, bA, dX, E, bB, F, U, dY, aH, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, i, bC, r, bD, d9, ea, bE, aI, aJ, aK, bF, eb int32
	var ec, ed, ee, ef, eg, eh, ei, ej int32
	var bG, ek, bH, aL, bI, aM, bJ, aN, bK, aO, bL, bM, bN, aP, bO, bP int64
	var bQ, el, bR, em, en, bS, bT, V, bU, bV, W, bW, aQ int64
	var aR float64
	_ = dr
	j = m.G0
	c = j + -64
	m.G0 = c
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if aS&512 == 0 {
		goto m
	}
	if aS&1024 == 0 {
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+832)))
	if bX&1 != 0 {
		goto w
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+961)))
	if bY != 1 {
		goto m
	}
w:
	G = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int64)(unsafe.Add(a, uint32(b0+40)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + -44
	if bG&-4294967296 == -498216206336 {
		goto D
	}
	X = 0
E:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	if X == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(G))) = j + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + -44
	if bg != 0 {
		goto G
	}
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bk == bj {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + -32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j + -56
	bl = bk + 664
	bm = j + -24
	dm = m.G0
	B = dm - 16
	m.G0 = B
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bn != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8617304
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8617304
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = c - -64
	m.StepsLeft = b
	return
D:
	X = base.I32_wrap_i64(bG)
	goto E
x:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ej
	goto m
F:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0 + 52
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ek = *(*int64)(unsafe.Add(a, uint32(b2+40)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ek
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j + -16
	m.StepsLeft = b - 1
	k = Fn1962(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	if k == 0 {
		goto K
	}
	s = 1
	aW = k + 24
	bH = *(*int64)(unsafe.Add(a, uint32(aW)))
	if uint64(bH) < 18446743571198377984 {
		goto g
	}
	t = base.I32_wrap_i64(bH)
	H = t & -1048576
	b5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if b5 != 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(H)+32))
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)+8))))
	if b6 == 0 {
		goto g
	}
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H+int32(uint32(t)>>6)&16380-192)))))
	if int32(uint32(b7)>>(uint(int32(uint32(t)>>3))%32))&1 != 0 {
		goto g
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	if b8 == 1 {
		goto L
	}
M:
	cd = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(t&-4096)+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, cd, t, cf)
	a = m.M
	b = m.StepsLeft
g:
	aL = *(*int64)(unsafe.Add(a, uint32(k+16)))
	*(*int64)(unsafe.Add(a, uint32(aW))) = aL
	if uint64(aL) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aL)&-1048576)))
	if d == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if aX != k {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(s) < uint32(l) {
		goto N
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)+196))
	aZ = ch + l
	if uint32(aZ) < uint32(s) {
		goto n
	}
	ad = 2
	ae = aZ
O:
	if uint32(s) < uint32(l) {
		goto P
	}
	af = l
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = af
	if uint32(ad) < uint32(ae) {
		goto R
	}
	a0 = ad
S:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = a0 - af
T:
	I = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -532575944704
	u = 0
	a1 = I + 16
	bI = *(*int64)(unsafe.Add(a, uint32(a1)))
	if uint64(bI) < 18446743571198377984 {
		goto h
	}
	v = base.I32_wrap_i64(bI)
	J = v & -1048576
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	if cn != 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(J)+32))
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)+8))))
	if co == 0 {
		goto h
	}
	cp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(cp)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto h
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	if cq == 1 {
		goto U
	}
V:
	cv = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, cv, v, cx)
	a = m.M
	b = m.StepsLeft
h:
	aM = *(*int64)(unsafe.Add(a, uint32(j+-32)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = aM
	if uint64(aM) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aM)&-1048576)))
	if e == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if a2 != I {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(u) < uint32(n) {
		goto W
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+196))
	a4 = cz + n
	if uint32(a4) < uint32(u) {
		goto o
	}
	ah = 1
	ai = a4
X:
	if uint32(u) < uint32(n) {
		goto Y
	}
	aj = n
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = aj
	if uint32(ah) < uint32(ai) {
		goto aa
	}
	a5 = ah
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = a5 - aj
ac:
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x = 3
	a6 = w + 40
	bJ = *(*int64)(unsafe.Add(a, uint32(a6)))
	if uint64(bJ) < 18446743571198377984 {
		goto i
	}
	y = base.I32_wrap_i64(bJ)
	K = y & -1048576
	cF = *(*int32)(unsafe.Add(a, uint32(K)))
	if cF != 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(K)+32))
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)+8))))
	if cG == 0 {
		goto i
	}
	cH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(cH)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto i
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	if cI == 1 {
		goto ad
	}
ae:
	cN = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, cN, y, cP)
	a = m.M
	b = m.StepsLeft
i:
	aN = *(*int64)(unsafe.Add(a, uint32(w+32)))
	*(*int64)(unsafe.Add(a, uint32(a6))) = aN
	if uint64(aN) < 18446743571198377984 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aN)&-1048576)))
	if f == 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if a7 != w {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(x) < uint32(o) {
		goto af
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)+196))
	a9 = cR + o
	if uint32(a9) < uint32(x) {
		goto p
	}
	al = 4
	am = a9
ag:
	if uint32(x) < uint32(o) {
		goto ah
	}
	an = o
ai:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = an
	if uint32(al) < uint32(am) {
		goto aj
	}
	ba = al
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = ba - an
al:
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	z = 4
	bb = L + 48
	bK = *(*int64)(unsafe.Add(a, uint32(bb)))
	if uint64(bK) < 18446743571198377984 {
		goto j
	}
	A = base.I32_wrap_i64(bK)
	N = A & -1048576
	cX = *(*int32)(unsafe.Add(a, uint32(N)))
	if cX != 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(N)+32))
	cY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)+8))))
	if cY == 0 {
		goto j
	}
	cZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N+int32(uint32(A)>>6)&16380-192)))))
	if int32(uint32(cZ)>>(uint(int32(uint32(A)>>3))%32))&1 != 0 {
		goto j
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+16)))
	if c0 == 1 {
		goto am
	}
an:
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, c5, A, c7)
	a = m.M
	b = m.StepsLeft
j:
	aO = *(*int64)(unsafe.Add(a, uint32(j+-8)))
	*(*int64)(unsafe.Add(a, uint32(bb))) = aO
	if uint64(aO) < 18446743571198377984 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aO)&-1048576)))
	if g == 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if bc != L {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(z) < uint32(p) {
		goto ao
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+196))
	be = c9 + p
	if uint32(be) < uint32(z) {
		goto q
	}
	ap = 5
	aq = be
ap:
	if uint32(z) < uint32(p) {
		goto aq
	}
	ar = p
ar:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = ar
	if uint32(ap) < uint32(aq) {
		goto as
	}
	bf = ap
at:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = bf - ar
y:
	df = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	goto x
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	Y = l0 + 1104
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if Y == b3 {
		goto au
	}
av:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aa = l0 + 1128
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aa == b4 {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto y
au:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = Z + 3936
	aU = *(*int32)(unsafe.Add(a, uint32(Z)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aU
	*(*int32)(unsafe.Add(a, uint32(aU))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+3940)) = Y
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ab + 3816
	aV = *(*int32)(unsafe.Add(a, uint32(ab)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aV
	*(*int32)(unsafe.Add(a, uint32(aV))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+3820)) = aa
	goto ax
L:
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+68))
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb+172)))
	if ca != cc {
		goto g
	}
	goto M
ay:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto T
n:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if ci != 1 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if cj != 0 {
		goto a
	}
	if aX != 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = k
	cl = *(*int32)(unsafe.Add(a, uint32(d)+172))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(cl) < uint32(cm) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto a
N:
	aY = 2
	if uint32(aY) < uint32(l) {
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ad = aY
	ae = cg + l
	goto O
P:
	af = s
	goto Q
R:
	a0 = ae
	goto S
az:
	m.StepsLeft = b - 1
	ck = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if ck == 0 {
		goto ay
	}
	goto aA
U:
	cr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+68))
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct+172)))
	if cs != cu {
		goto h
	}
	goto V
aB:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto ac
o:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if cA != 1 {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(I&-1048576)))
	if cB != 0 {
		goto b
	}
	if a2 != 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = I
	cD = *(*int32)(unsafe.Add(a, uint32(e)+172))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(cD) < uint32(cE) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto b
W:
	a3 = 1
	if uint32(a3) < uint32(n) {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ah = a3
	ai = cy + n
	goto X
Y:
	aj = u
	goto Z
aa:
	a5 = ai
	goto ab
aC:
	m.StepsLeft = b - 1
	cC = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if cC == 0 {
		goto aB
	}
	goto aD
ad:
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+68))
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL+172)))
	if cK != cM {
		goto i
	}
	goto ae
aE:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto al
p:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if cS != 1 {
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if cT != 0 {
		goto c
	}
	if a7 != 0 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = w
	cV = *(*int32)(unsafe.Add(a, uint32(f)+172))
	cW = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(cV) < uint32(cW) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto c
af:
	a8 = 4
	if uint32(a8) < uint32(o) {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+196))
	al = a8
	am = cQ + o
	goto ag
ah:
	an = x
	goto ai
aj:
	ba = am
	goto ak
aF:
	m.StepsLeft = b - 1
	cU = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if cU == 0 {
		goto aE
	}
	goto aG
am:
	c1 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+68))
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+172)))
	if c2 != c4 {
		goto j
	}
	goto an
aH:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto y
q:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if da != 1 {
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(L&-1048576)))
	if db != 0 {
		goto d
	}
	if bc != 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = L
	dd = *(*int32)(unsafe.Add(a, uint32(g)+172))
	de = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(dd) < uint32(de) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto d
ao:
	bd = 5
	if uint32(bd) < uint32(p) {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+196))
	ap = bd
	aq = c8 + p
	goto ap
aq:
	ar = z
	goto ar
as:
	bf = aq
	goto at
aI:
	m.StepsLeft = b - 1
	dc = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if dc == 0 {
		goto aH
	}
	goto aJ
r:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eg))) = eh
	goto x
z:
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	if bL == 0 {
		goto aK
	}
	bM = bL | -498216206336
aL:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bM
	C = 1
	Q = j + -16
	bv = P + 24
	bN = *(*int64)(unsafe.Add(a, uint32(bv)))
	if uint64(bN) < 18446743571198377984 {
		goto k
	}
	D = base.I32_wrap_i64(bN)
	R = D & -1048576
	dD = *(*int32)(unsafe.Add(a, uint32(R)))
	if dD != 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(R)+32))
	dE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)+8))))
	if dE == 0 {
		goto k
	}
	dF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R+int32(uint32(D)>>6)&16380-192)))))
	if int32(uint32(dF)>>(uint(int32(uint32(D)>>3))%32))&1 != 0 {
		goto k
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	if dG == 1 {
		goto aM
	}
aN:
	dL = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(D&-4096)+4)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, dL, D, dN)
	a = m.M
	b = m.StepsLeft
k:
	aP = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(bv))) = aP
	if uint64(aP) < 18446743571198377984 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aP)&-1048576)))
	if h == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if bw != P {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(C) < uint32(q) {
		goto aO
	}
	dP = *(*int32)(unsafe.Add(a, uint32(h)+196))
	by = dP + q
	if uint32(by) < uint32(C) {
		goto s
	}
	aE = 2
	aF = by
aP:
	if uint32(C) < uint32(q) {
		goto aQ
	}
	aG = q
aR:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = aG
	if uint32(aE) < uint32(aF) {
		goto aS
	}
	bz = aE
aT:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = bz - aG
aU:
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dV = m.G0
	T = dV - 16
	m.G0 = T
	dW = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	bA = Fn918(m, dW, 1, T+8)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 0
	bO = *(*int64)(unsafe.Add(a, uint32(T)+8))
	bP = 1000000000
	bQ = base.I64_div_u_s(bO, bP)
	*(*int64)(unsafe.Add(a, uint32(Q))) = bQ
	el = bO - bQ*bP
	*(*uint32)(unsafe.Add(a, uint32(Q)+8)) = uint32(el)
aW:
	m.G0 = T + 16
	bR = 9223372036854775807
	em = int64(*(*int32)(unsafe.Add(a, uint32(c)+56)))
	en = *(*int64)(unsafe.Add(a, uint32(c)+48))
	bS = em + en*1000000000
	bT = *(*int64)(unsafe.Add(a, _consts[6]))
	V = bS - bT
	if uint64(bR) <= uint64(V) {
		goto aX
	}
	bU = V
aY:
	if 0 < V {
		goto aZ
	}
	bV = V
a0:
	if uint64(bT) < uint64(bS) {
		goto a1
	}
	W = bV
a2:
	if W == 9223372036854775807 {
		aR = math.Float64frombits(uint64(0x7ff0000000000000))
		goto A
	}
	if W == int64(-9223372036854775807-1) {
		aR = math.Float64frombits(uint64(0xfff0000000000000))
		goto A
	}
	aR = base.F64_mul(base.F64_div(base.F64_convert_i64_s(W), float64(1e+09)), float64(1000))
A:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aR
	E = 3
	bB = S + 40
	bW = *(*int64)(unsafe.Add(a, uint32(bB)))
	if uint64(bW) < 18446743571198377984 {
		goto l
	}
	F = base.I32_wrap_i64(bW)
	U = F & -1048576
	dY = *(*int32)(unsafe.Add(a, uint32(U)))
	if dY != 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(U)+32))
	dZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)+8))))
	if dZ == 0 {
		goto l
	}
	d0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(F)>>6)&16380-192)))))
	if int32(uint32(d0)>>(uint(int32(uint32(F)>>3))%32))&1 != 0 {
		goto l
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+16)))
	if d1 == 1 {
		goto a3
	}
a4:
	d6 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(F&-4096)+4)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, d6, F, d8)
	a = m.M
	b = m.StepsLeft
l:
	aQ = *(*int64)(unsafe.Add(a, uint32(j+-16)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = aQ
	if uint64(aQ) < 18446743571198377984 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aQ)&-1048576)))
	if i == 0 {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if bC != S {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(E) < uint32(r) {
		goto a5
	}
	ea = *(*int32)(unsafe.Add(a, uint32(i)+196))
	bE = ea + r
	if uint32(bE) < uint32(E) {
		goto t
	}
	aI = 4
	aJ = bE
a6:
	if uint32(E) < uint32(r) {
		goto a7
	}
	aK = r
a8:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = aK
	if uint32(aI) < uint32(aJ) {
		goto a9
	}
	bF = aI
ba:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = bF - aK
bb:
	goto r
G:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	m.StepsLeft = b - 1
	dj = Fn6436(m, di, l0, j+-48)
	a = m.M
	b = m.StepsLeft
	if dj != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	as = l0 + 1104
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if as == dk {
		goto bc
	}
bd:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	au = l0 + 1128
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if au == dl {
		goto be
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto r
bc:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = at + 3936
	bh = *(*int32)(unsafe.Add(a, uint32(at)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bh
	*(*int32)(unsafe.Add(a, uint32(bh))) = as
	*(*int32)(unsafe.Add(a, uint32(at)+3940)) = as
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = av + 3816
	bi = *(*int32)(unsafe.Add(a, uint32(av)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bi
	*(*int32)(unsafe.Add(a, uint32(bi))) = au
	*(*int32)(unsafe.Add(a, uint32(av)+3820)) = au
	goto bf
bg:
	if O != 0 {
		goto bh
	}
bi:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dw
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if uint32(br) < 2 {
		goto u
	}
	if br != 2 {
		goto J
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ay == 0 {
		goto u
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bs = 1
	dy = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ay)+4)), base.Ui32(bs)))
	if dy != bs {
		goto u
	}
	dz = *(*int32)(unsafe.Add(a, uint32(dx)+112))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+348))
	m.StepsLeft = b - 1
	m.T0[dA].(func(*base.Module, int32))(m, ay)
	a = m.M
	b = m.StepsLeft
u:
	if O != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	az = l0 + 1104
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if az == dB {
		goto bj
	}
bk:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aB = l0 + 1128
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aB == dC {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto r
I:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+72)))
	if dn != 0 {
		goto v
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 1 < do {
		goto v
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if bo == 0 {
		goto v
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bo+56)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	if dq != 0 {
		goto bn
	}
v:
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	O = 1
B:
	m.G0 = B + 16
	goto bg
bn:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aw
	if aw != 0 {
		goto bo
	}
bp:
	m.StepsLeft = b - 1
	bq = Fn5648(m, bl, l0, bm, j+-16, 8637760)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ax == 0 {
		O = bq
		goto B
	}
	dr = 8
	ds = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)+8))))
	dt = ds - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ax)+8)), uint32(dt))
	O = bq
	goto B
bo:
	bp = 0
	m.StepsLeft = b - 1
	Fn1154(m, aw, 8485822, bp, B+12, 13, bp)
	a = m.M
	b = m.StepsLeft
	goto bp
bh:
	du = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = du
	goto bi
bj:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aA + 3936
	bt = *(*int32)(unsafe.Add(a, uint32(aA)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bt
	*(*int32)(unsafe.Add(a, uint32(bt))) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+3940)) = az
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aC + 3816
	bu = *(*int32)(unsafe.Add(a, uint32(aC)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bu
	*(*int32)(unsafe.Add(a, uint32(bu))) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+3820)) = aB
	goto bm
aK:
	bM = -532575944704
	goto aL
aM:
	dH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+68))
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+172)))
	if dI != dK {
		goto k
	}
	goto aN
bq:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto aU
s:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if dQ != 1 {
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(P&-1048576)))
	if dR != 0 {
		goto e
	}
	if bw != 0 {
		goto br
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = P
	dT = *(*int32)(unsafe.Add(a, uint32(h)+172))
	dU = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(dT) < uint32(dU) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto e
aO:
	bx = 2
	if uint32(bx) < uint32(q) {
		goto s
	}
	dO = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aE = bx
	aF = dO + q
	goto aP
aQ:
	aG = C
	goto aR
aS:
	bz = aF
	goto aT
br:
	m.StepsLeft = b - 1
	dS = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if dS == 0 {
		goto bq
	}
	goto bs
aV:
	dX = m.G1
	*(*int32)(unsafe.Add(a, uint32(dX+40))) = bA
	goto aW
aX:
	bU = bR
	goto aY
aZ:
	bV = int64(-9223372036854775807 - 1)
	goto a0
a1:
	W = bU
	goto a2
a3:
	d2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+68))
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4+172)))
	if d3 != d5 {
		goto l
	}
	goto a4
bt:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto bb
t:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if eb != 1 {
		goto f
	}
	ec = *(*int32)(unsafe.Add(a, uint32(S&-1048576)))
	if ec != 0 {
		goto f
	}
	if bC != 0 {
		goto bu
	}
C:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = S
	ee = *(*int32)(unsafe.Add(a, uint32(i)+172))
	ef = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(ee) < uint32(ef) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto f
a5:
	bD = 4
	if uint32(bD) < uint32(r) {
		goto t
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+196))
	aI = bD
	aJ = d9 + r
	goto a6
a7:
	aK = E
	goto a8
a9:
	bF = aJ
	goto ba
bu:
	m.StepsLeft = b - 1
	ed = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if ed == 0 {
		goto bt
	}
	goto C
	goto C
}
func Fn2156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, k, ba, bb, bc, aq, bd, be, bf, v, bg, bh, bi, bj, bk int32
	var F, bl, bm, bn, bo, bp, bq, ar, w, U, br, bs, V, bt, W, bu int32
	var as, bv, bw, bx, by, bz, X, at, au, bA, bB, bC, bD, bE, G, H int32
	var bF, l, bG, bH, I, x, bI, bJ, Y, bK, bL, av, bM, aw, J, Z int32
	var bN, bO, ax, bP, bQ, bR, ay, bS, bT, d, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, az, b2, aA, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, g, K, h, cf, L, N, cg, ch, ci, cj, ck, cl, e, cm, cn int32
	var co, cp, cq, cr, cs, ct, aB, cu, aC, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, i, s, aD, cH, cI, cJ, cK, cL, O, aE, P int32
	var cM, y, aF, aG, aa, aH, aI, cN, cO, z, A, aJ, ab, cP, aK, aL int32
	var cQ, Q, j, aM, cR, aN, ac, R, aO, aP, t, aQ, cS, aR, cT, cU int32
	var aS, ad, ae, af, aT, aU, aV, aW, cV, ag, aX, aY, cW, ah, ai, aj int32
	var aZ, a0, a1, a2, B, S, C, cX, cY, D, cZ, c0, ak, c1, c2, c3 int32
	var T, al, a3, c4, c5, a4, am, c6, n, p, a5, c7, an, ao, c8, o int64
	var q, E, ap int64
	var c9, r, a6, u, a7, a8, a9 float64
	_, _, _ = be, bh, c1
	f = m.G0
	c = f + -64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k
	if k != 0 {
		goto t
	}
u:
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	al = T & -4294967296
	if al != -498216206336 {
		goto v
	}
	F = base.I32_wrap_i64(T)
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if bn != 25380952 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[7])))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+32))
	ar = bq | 4
	w = F
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if br&16 == 0 {
		goto d
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if bs&8 != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	bt = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if W == 0 {
		X = V
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if bu == 0 {
		X = V
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if as == 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[8])))
	m.StepsLeft = b - 1
	bx = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, bw, ar, w)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	X = bz
l:
	at = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if at != 0 {
		w = at
		goto w
	}
x:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[8])))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+1836))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	G = f + -24
	H = 0
	bF = m.G0
	l = bF - 16
	m.G0 = l
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(H)
	m.StepsLeft = b - 1
	bG = Fn6859(m, l0, F, bE, l+12, l)
	a = m.M
	b = m.StepsLeft
	if bG == H {
		J = H
		goto h
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bH == 0 {
		goto y
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l)))
	I = base.I32_wrap_i64(a3)
	x = *(*int32)(unsafe.Add(a, uint32(l)+12))
	switch base.I32_wrap_i64(int64(uint64(a3)>>32))&255 - 3 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	if I&24 != 0 {
		J = H
		goto h
	}
	Y = int32(uint32(I) >> 8)
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	av = int32(uint32(bL)>>6) & 31
	if uint32(Y) < uint32(av) {
		goto B
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aw = bM + (Y-av)<<3
C:
	c5 = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(G))) = c5
m:
	J = 1
h:
	m.G0 = l + 16
	if J == 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if a4&-4294967296 != -498216206336 {
		goto a
	}
	Z = base.I32_wrap_i64(a4)
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ax = *(*int32)(unsafe.Add(a, uint32(bO)))
	if base.B2i32(ax != 25515568)&base.B2i32(ax != 25515592) != 0 {
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if bP&96 != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	if bQ != 1021 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F+16)))
	K = bR
n:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = K
	h = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + -24
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cf
	L = 0
	if K == L {
		D = L
		goto e
	}
	if l1 != 0 {
		goto D
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[8])))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+2112))
	O = ck
	aE = f + -24
E:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(h))) = f + -36
	if O != 0 {
		P = O
		goto o
	}
	C = 0
f:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY
	D = C
e:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c0
	ak = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ak != 0 {
		goto F
	}
G:
	m.G0 = c - -64
	m.StepsLeft = b
	return D
t:
	ba = 8506935
	bb = 8488522
	bc = f + -12
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(bd) <= uint32(aq) {
		goto H
	}
I:
	be = 4
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+4))))
	v = bf + aq*40
	bg = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(ba))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v)+4)), uint32(bb))
	bh = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v)+8)), uint32(bc))
	bi = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v)+32)), uint32(bi))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v)+24)), uint32(bg))
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	bk = bj + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+8)), uint32(bk))
	goto u
H:
	m.StepsLeft = b - 1
	Fn5250(m, k)
	a = m.M
	b = m.StepsLeft
	goto I
a:
	bT = m.G0
	d = bT - 16
	m.G0 = d
	am = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	if am&-4294967296 == -498216206336 {
		goto J
	}
	n = am
K:
	p = n & -4294967296
	if p != -541165879296 {
		goto L
	}
	m.StepsLeft = b - 1
	bY = Fn1778(m, l0, base.I32_wrap_i64(n), 0)
	a = m.M
	b = m.StepsLeft
	g = bY
b:
	m.G0 = d + 16
	K = g
	goto n
M:
	if T&-17179869184 != -532575944704 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8488522
	*(*int32)(unsafe.Add(a, uint32(c))) = 8494651
	if al == -532575944704 {
		goto N
	}
	ay = 8529440
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ay
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + -24
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bS
	D = 0
	goto e
v:
	if al != -489626271744 {
		goto M
	}
	K = base.I32_wrap_i64(T)
	goto n
P:
	au = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(au)
	m.StepsLeft = b - 1
	bA = Fn6859(m, l0, w, ar, f+-36, f+-24)
	a = m.M
	b = m.StepsLeft
	if bA == au {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if bB != 0 {
		goto a
	}
	goto x
d:
	goto P
y:
	*(*int64)(unsafe.Add(a, uint32(G))) = -523986010112
	goto m
A:
	m.StepsLeft = b - 1
	bJ = Fn6155(m, x, I, G)
	a = m.M
	b = m.StepsLeft
	J = bJ
	goto h
z:
	bI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c4 = *(*int64)(unsafe.Add(a, uint32(bI+I<<3)))
	*(*int64)(unsafe.Add(a, uint32(G))) = c4
	goto m
B:
	aw = x + Y<<3 + 16
	goto C
N:
	ay = 8480040
	goto O
Q:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[8])))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+1300))
	g = ce
	goto b
R:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	g = 0
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bU
	m.StepsLeft = b - 1
	bV = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		goto R
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	n = c6
	goto K
S:
	if uint64(n) <= 18446743528248705023 {
		goto T
	}
	if p <= -493921239041 {
		goto U
	}
	if p != -493921239040 {
		goto V
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(n)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b3
	m.StepsLeft = b - 1
	b4 = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	g = b4
	goto b
L:
	if p != -489626271744 {
		goto S
	}
	g = base.I32_wrap_i64(n)
	goto b
T:
	m.StepsLeft = b - 1
	bZ = Fn1790(m, l0, base.F64_reinterpret_i64(n), 10)
	a = m.M
	b = m.StepsLeft
	g = bZ
	goto b
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[8])))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+2112))
	g = b9
	goto b
U:
	if p == -532575944704 {
		goto Q
	}
	if p != -515396075520 {
		goto p
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[8])))
	if base.I32_wrap_i64(n) != 0 {
		goto W
	}
	az = 544
X:
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+az)))
	g = b2
	goto b
W:
	az = 1876
	goto X
V:
	if p != -485331304448 {
		goto p
	}
	aA = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, aA)
	a = m.M
	b = m.StepsLeft
	g = aA
	goto b
o:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	y = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if uint32(l1) < 2 {
		z = y
		A = P
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	ap = E & -4294967296
	if ap == -523986010112 {
		z = y
		A = P
		goto i
	}
	if ap == -541165879296 {
		goto Y
	}
	if uint64(E) < 18446743528248705024 {
		goto Z
	}
	if ap != -489626271744 {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(E))))
	if aI&2048 == 0 {
		goto q
	}
	u = base.F64_convert_i32_u(int32(uint32(aI) >> 16))
j:
	a7 = base.F64_convert_i32_u(y)
	if base.F64_gt(u, a7) != 0 {
		goto aa
	}
	a8 = u
ab:
	if base.F64_lt(u, float64(0)) != 0 {
		goto ac
	}
	a9 = a8
ad:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = base.I32_trunc_sat_f64_u(a9)
	A = cO
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(z) < uint32(aJ) {
		goto ae
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cP&16 == 0 {
		goto af
	}
	Q = ab
	j = A
ag:
	aM = z - aJ
	cR = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aN&64 != 0 {
		goto ah
	}
	ac = cR
ai:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	aO = 1024
	aP = R & aO
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aN&aO != 0 {
		goto aj
	}
	cV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if R&64 != 0 {
		goto ak
	}
	ag = cV
al:
	aX = 1
	aY = ac + aM<<(uint(aX)%32)
	if aP == 0 {
		goto am
	}
	if t == 0 {
		B = aX
		goto g
	}
	ah = ag
	ai = aY
	aj = t - 1
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	a1 = base.B2i32(aZ == a0)
	if aZ != a0 {
		B = a1
		goto g
	}
	a2 = 1
	if aj != 0 {
		ah = ah + a2
		ai = ai + 2
		aj = aj - a2
		goto an
	}
	B = a1
g:
	S = B
k:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(S) | -515396075520
ao:
	C = 1
	goto f
r:
	if an&-4294967296 == -489626271744 {
		goto ap
	}
	cl = m.G0
	e = cl - 16
	m.G0 = e
	ao = *(*int64)(unsafe.Add(a, uint32(N)))
	if ao&-4294967296 == -498216206336 {
		goto aq
	}
	o = ao
ar:
	q = o & -4294967296
	if q != -541165879296 {
		goto as
	}
	m.StepsLeft = b - 1
	cq = Fn1778(m, l0, base.I32_wrap_i64(o), 0)
	a = m.M
	b = m.StepsLeft
	i = cq
c:
	m.G0 = e + 16
	s = i
at:
	if s == 0 {
		goto au
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cI&16 != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	cK = Fn5955(m, s, l0)
	a = m.M
	b = m.StepsLeft
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = cK
	aE = cL
	goto E
aw:
	c7 = *(*int64)(unsafe.Add(a, uint32(N)))
	an = c7
	goto r
D:
	N = l2 + 16
	a5 = *(*int64)(unsafe.Add(a, uint32(N)))
	if a5&-4294967296 != -498216206336 {
		an = a5
		goto r
	}
	m.StepsLeft = b - 1
	cg = Fn2282(m, l0, N, f+-36)
	a = m.M
	b = m.StepsLeft
	if cg == 0 {
		D = L
		goto e
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if ch != 1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8475314
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8407693
	m.StepsLeft = b - 1
	Fn11038(m, l0, 77, f+-48, 1)
	a = m.M
	b = m.StepsLeft
	D = L
	goto e
ap:
	s = base.I32_wrap_i64(an)
	goto at
ax:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[8])))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+1300))
	i = cG
	goto c
ay:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	i = 0
	goto c
aq:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cm
	m.StepsLeft = b - 1
	cn = Fn6869(m, l0, 3, e+8)
	a = m.M
	b = m.StepsLeft
	if cn == 0 {
		goto ay
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	o = c8
	goto ar
az:
	if uint64(o) <= 18446743528248705023 {
		goto aA
	}
	if q <= -493921239041 {
		goto aB
	}
	if q != -493921239040 {
		goto aC
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(o)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cv
	m.StepsLeft = b - 1
	cw = Fn5390(m, l0, e+8, 10)
	a = m.M
	b = m.StepsLeft
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	i = cw
	goto c
as:
	if q != -489626271744 {
		goto az
	}
	i = base.I32_wrap_i64(o)
	goto c
aA:
	m.StepsLeft = b - 1
	cr = Fn1790(m, l0, base.F64_reinterpret_i64(o), 10)
	a = m.M
	b = m.StepsLeft
	i = cr
	goto c
s:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[8])))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+2112))
	i = cB
	goto c
aB:
	if q == -532575944704 {
		goto ax
	}
	if q != -515396075520 {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[8])))
	if base.I32_wrap_i64(o) != 0 {
		goto aD
	}
	aB = 544
aE:
	cu = *(*int32)(unsafe.Add(a, uint32(ct+aB)))
	i = cu
	goto c
aD:
	aB = 1876
	goto aE
aC:
	if q != -485331304448 {
		goto s
	}
	aC = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, aC)
	a = m.M
	b = m.StepsLeft
	i = aC
	goto c
au:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aD
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f + -36
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cH
	C = aD
	goto f
av:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	cJ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f + -36
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cJ
	P = s
	goto o
aF:
	C = 0
	goto f
Y:
	aF = base.I32_wrap_i64(E)
	aG = 0
	if aG < aF {
		goto aG
	}
	aa = aG
aH:
	if uint32(y) < uint32(aa) {
		goto aI
	}
	aH = aa
aJ:
	z = aH
	A = P
	goto i
aG:
	aa = aF
	goto aH
aI:
	aH = y
	goto aJ
Z:
	r = base.F64_reinterpret_i64(E)
aK:
	if base.F64_eq(r, float64(0)) != 0 {
		u = float64(0)
		goto j
	}
	if base.F64_eq(r, r) != 0 {
		goto aL
	}
	a6 = float64(0)
aM:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(r)&9223372036854775807) {
		u = a6
		goto j
	}
	u = base.F64_add(base.F64_trunc(r), float64(0))
	goto j
q:
	m.StepsLeft = b - 1
	cN = Fn1672(m, l0, l2+24, f+-8)
	a = m.M
	b = m.StepsLeft
	if cN == 0 {
		goto aF
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	r = c9
	goto aK
aL:
	a6 = r
	goto aM
aa:
	a8 = a7
	goto ab
ac:
	a9 = float64(0)
	goto ad
ae:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075520
	goto ao
af:
	aK = 0
	m.StepsLeft = b - 1
	aL = Fn5955(m, ab, l0)
	a = m.M
	b = m.StepsLeft
	if aL == aK {
		C = aK
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = aL
	j = cQ
	goto ag
ah:
	ac = Q + 8
	goto ai
aj:
	aQ = aM + ac
	if aP != 0 {
		goto aN
	}
	if t == 0 {
		goto aO
	}
	cU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if R&64 != 0 {
		goto aP
	}
	aS = cU
aQ:
	ad = aQ
	ae = aS
	af = t - 1
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aV = base.B2i32(aT == aU)
	if aT != aU {
		B = aV
		goto g
	}
	aW = 1
	if af != 0 {
		ad = ad + aW
		ae = ae + 2
		af = af - aW
		goto aR
	}
	B = aV
	goto g
aN:
	cS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if R&64 != 0 {
		goto aS
	}
	aR = cS
aT:
	m.StepsLeft = b - 1
	cT = Fn1011(m, aQ, aR, t)
	a = m.M
	b = m.StepsLeft
	S = base.B2i32(cT == 0)
	goto k
aS:
	aR = j + 8
	goto aT
aO:
	S = 1
	goto k
aP:
	aS = j + 8
	goto aQ
ak:
	ag = j + 8
	goto al
am:
	m.StepsLeft = b - 1
	cW = Fn1011(m, aY, ag, t<<1)
	a = m.M
	b = m.StepsLeft
	S = base.B2i32(cW == 0)
	goto k
F:
	c1 = 8
	c2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)+8))))
	c3 = c2 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ak)+8)), uint32(c3))
	goto G
}
func Fn2439(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cK, c, cL, H, a5, Y, e, f, Z, cM, a6, s, a7, a8, a9, aa int32
	var cN, ba, bb, bc, I, ab, ac, ad, bd, be, bf, ae, bg, af, bh, bi int32
	var ag, ah, bj, bk, ai, bl, aj, bm, t, u, bn, cO, cP, bo, cQ, cR int32
	var cS, cT, ak, cU, bp, v, bq, br, bs, al, cV, bt, bu, bv, J, am int32
	var an, ao, bw, bx, by, ap, bz, aq, bA, bB, ar, as, bC, bD, at, bE int32
	var au, bF, w, x, bG, cW, av, cX, bH, aw, bI, cY, cZ, c0, c1, c2 int32
	var K, c3, c4, c5, bJ, c6, ax, h, ay, c7, bK, bL, bM, bN, bO, bP int32
	var i, c8, L, y, az, c9, z, A, da, aA, N, db, bQ, dc, d, aB int32
	var k, B, dd, aC, aD, bR, de, df, bS, dg, dh, di, dj, dk, bT, dl int32
	var C, O, dm, aE, dn, do, dp, dq, dr, ds, dt, du, dv, g, bU, aF int32
	var bV, bW, bX, aG, dw, bY, bZ, b0, P, aH, b1, aI, aJ, b2, b3, aK int32
	var b4, b5, b6, aL, b7, aM, aN, aO, dx, b8, b9, aP, dy, ca, cb, dz int32
	var dA, cc, cd, Q, R, S, dB, aQ, dC, dD, dE, dF, dG, ce, aR, cf int32
	var cg, aS, aT, ch, ci, cj, T, aU, ck, aV, dH, dI, aW, cl, dJ, aX int32
	var aY, cm, cn, co, dK, j, dL, cp, dM, cq, U, dN, cr, dO, dP, cs int32
	var l, n, o, ct, p, D, dQ, E, dR, cu, q, cv, dS, dT, cw, cx int32
	var dU, aZ, cy, cz, dV, dW, V, dX, cA, cB, dY, a0, dZ, d0, d1, d2 int32
	var cC, d3, cD, cE int32
	var F, d4, d5, a1, G, d6, d7, a2, cF, W, d8, d9, r, cG, a3, cH int64
	var X, cI, ea, eb, a4, cJ, ec, ed, ee int64
	_, _ = c4, d1
	cK = m.G0
	c = cK - 48
	m.G0 = c
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if cL == 1 {
		goto n
	}
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bP)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if i != 0 {
		goto o
	}
	L = 0
p:
	y = i + L<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	az = y + L<<4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = az
	if i == 0 {
		goto q
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1 < uint32(c9) {
		aA = i
		N = y
		goto k
	}
	z = i + 4
	A = L<<2 + i + 16
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(az) <= uint32(A) {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(da) < 2 {
		z = z + 4
		A = A + 16
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	aA = z
	N = A
k:
	db = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(db)
	bQ = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bQ
	if N != az {
		goto t
	}
u:
	E = c + 16
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(E)+20)))
	if dR != 1 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ee = *(*int64)(unsafe.Add(a, uint32(cu)+8))
	*(*int64)(unsafe.Add(a, uint32(cu)+8)) = ee + 256
	q = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(q)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	cw = 32 - dT
	cx = int32(1) << (uint(cw) % 32)
	dU = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if dU != 0 {
		goto v
	}
	aZ = 0
w:
	if uint32(cv+dS) < uint32(int32(uint32(aZ*3)>>2)) {
		goto f
	}
	cy = 2
	if uint32(cv) < uint32(int32(uint32(aZ)>>(uint(cy)%32))) {
		goto x
	}
	cz = cx
y:
	m.StepsLeft = b - 1
	dV = Fn2367(m, q, cz)
	a = m.M
	b = m.StepsLeft
	if dV != 2 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2442(m, q)
	a = m.M
	b = m.StepsLeft
f:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(E)+21)))
	if dW != 1 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(V)+20))
	cA = dX << 2
	if 12 <= uint32(cA) {
		goto z
	}
	a0 = 4
A:
	dZ = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if dZ == 0 {
		goto g
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if int32(uint32(a0)>>(uint(32-d0)%32)) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	d1 = Fn2367(m, V, a0)
	a = m.M
	b = m.StepsLeft
g:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	cC = d2
B:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	cD = 1
	cE = d3 ^ cD | base.B2i32(cC != 0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(cE)
	m.G0 = c + 48
	m.StepsLeft = b
	return (cE ^ -1) & cD
n:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if a5 == 0 {
		goto C
	}
	Y = l0 + 32
	e = H
	f = H
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = c + 40
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cM == 0 {
		goto E
	}
	F = *(*int64)(unsafe.Add(a, uint32(e)))
	a6 = base.I32_wrap_i64(F)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	a8 = 32 - a7
	if s != 0 {
		goto F
	}
	a9 = 0
G:
	aa = s + a9<<2
	if F&-4294967296 == -485331304448 {
		goto H
	}
	ba = -1640531527
	bb = (base.I32_wrap_i64(int64(uint64(F)>>32)) ^ base.I32_rotl(a6*ba, int32(5))) * ba
I:
	bc = bb * -1640531527
	if uint32(bc) <= 1 {
		goto J
	}
	I = bc & -2
K:
	ab = int32(uint32(I) >> (uint(a7) % 32))
	ac = aa + ab<<4
	ad = s + ab<<2
	bd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bd == 0 {
		t = ac
		u = ad
		goto d
	}
	if I == bd&-2 {
		goto L
	}
M:
	be = -1
	bf = int32(int64(be<<(uint(a8)%32)) ^ int64(be))
	ae = bf & (ab + 1)
	bg = aa + ae<<4
	af = s + ae<<2
	bh = *(*int32)(unsafe.Add(a, uint32(af)))
	if bh == 0 {
		t = bg
		u = af
		goto d
	}
	bi = ae
	ag = 2
	ah = bg
	bj = bh
	bk = af
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == bj&-2 {
		goto O
	}
P:
	ai = (bi + ag) & bf
	bl = aa + ai<<4
	aj = s + ai<<2
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bm != 0 {
		bi = ai
		ag = ag + 1
		ah = bl
		bj = bm
		bk = aj
		goto N
	}
	t = bl
	u = aj
d:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(Z))) = t
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bn != 0 {
		goto R
	}
S:
	a1 = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(a1) < 18446743571198377984 {
		h = f
		goto a
	}
	bo = base.I32_wrap_i64(a1)
	cQ = 0
	cR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bo)))))
	if cR&1 == cQ {
		h = f
		goto a
	}
	cS = 0
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bo)))))
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(cT&-8) | a1&-4294967296
	ak = c + 16
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cU == cS {
		goto T
	}
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	bp = base.I32_wrap_i64(G)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	br = 32 - bq
	if v != 0 {
		goto U
	}
	bs = 0
V:
	al = v + bs<<2
	if G&-4294967296 == -485331304448 {
		goto W
	}
	bt = -1640531527
	bu = (base.I32_wrap_i64(int64(uint64(G)>>32)) ^ base.I32_rotl(bp*bt, int32(5))) * bt
X:
	bv = bu * -1640531527
	if uint32(bv) <= 1 {
		goto Y
	}
	J = bv & -2
Z:
	am = int32(uint32(J) >> (uint(bq) % 32))
	an = al + am<<4
	ao = v + am<<2
	bw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bw == 0 {
		w = an
		x = ao
		goto e
	}
	if J == bw&-2 {
		goto aa
	}
ab:
	bx = -1
	by = int32(int64(bx<<(uint(br)%32)) ^ int64(bx))
	ap = by & (am + 1)
	bz = al + ap<<4
	aq = v + ap<<2
	bA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bA == 0 {
		w = bz
		x = aq
		goto e
	}
	bB = ap
	ar = 2
	as = bz
	bC = bA
	bD = aq
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == bC&-2 {
		goto ad
	}
ae:
	at = (bB + ar) & by
	bE = al + at<<4
	au = v + at<<2
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	if bF != 0 {
		bB = at
		ar = ar + 1
		as = bE
		bC = bF
		bD = au
		goto ac
	}
	w = bE
	x = au
e:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(ak))) = w
af:
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a2
	bG = base.I32_wrap_i64(a2)
	if bG == 0 {
		h = f
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>32)))))
	if uint32(cW) < 2 {
		h = f
		goto a
	}
	av = bG
ag:
	cF = *(*int64)(unsafe.Add(a, uint32(av)+8))
	if 18446743571198377984 <= uint64(cF) {
		goto ah
	}
	bH = 0
ai:
	W = *(*int64)(unsafe.Add(a, uint32(e)))
	aw = base.I32_wrap_i64(W)
	bI = aw & -1048576
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+8)))
	if cY != 4 {
		goto aj
	}
	if 18446743571198377984 <= uint64(W) {
		goto ak
	}
al:
	d8 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d8
	m.StepsLeft = b - 1
	Fn2366(m, Y, c+16)
	a = m.M
	b = m.StepsLeft
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c2 != 0 {
		goto am
	}
	K = 0
an:
	if uint32(K) < 5 {
		h = f
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(K)>>2)) < uint32(c3) {
		h = f
		goto a
	}
	m.StepsLeft = b - 1
	c4 = Fn2367(m, Y, int32(uint32(K)>>1))
	a = m.M
	b = m.StepsLeft
	h = f
a:
	ay = e + 8
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ay != c7+bK<<3 {
		e = ay
		f = h
		goto D
	}
	bL = ay
	bM = h
	bN = bK
ao:
	bO = bN - (bL-bM)>>3
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = bO
	cC = bO
	goto B
C:
	bL = H + a5<<3
	bM = H
	bN = 0
	goto ao
E:
	*(*int64)(unsafe.Add(a, uint32(Z))) = 0
	goto Q
F:
	a9 = int32(1) << (uint(a8) % 32)
	goto G
H:
	cN = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	bb = cN
	goto I
J:
	I = -2
	goto K
L:
	d4 = *(*int64)(unsafe.Add(a, uint32(ac)))
	if d4 == F {
		t = ac
		u = ad
		goto d
	}
	goto M
O:
	d5 = *(*int64)(unsafe.Add(a, uint32(ah)))
	if d5 == F {
		t = ah
		u = bk
		goto d
	}
	goto P
R:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1 < uint32(cP) {
		av = bn
		goto ag
	}
	goto S
T:
	*(*int64)(unsafe.Add(a, uint32(ak))) = 0
	goto af
U:
	bs = int32(1) << (uint(br) % 32)
	goto V
W:
	cV = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	bu = cV
	goto X
Y:
	J = -2
	goto Z
aa:
	d6 = *(*int64)(unsafe.Add(a, uint32(an)))
	if d6 == G {
		w = an
		x = ao
		goto e
	}
	goto ab
ad:
	d7 = *(*int64)(unsafe.Add(a, uint32(as)))
	if d7 == G {
		w = as
		x = bD
		goto e
	}
	goto ae
ah:
	cX = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cF)&-1048576)))
	bH = base.B2i32(cX != 0)
	goto ai
h:
	if ax|bH != 1 {
		h = f
		goto a
	}
	if e != f {
		goto ap
	}
aq:
	h = f + 8
	goto a
aj:
	if uint64(W) < 18446743571198377984 {
		ax = 0
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ax = base.B2i32(cZ != 0)
	goto h
ar:
	c5 = 0
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw)))))
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(bJ&-8) | W&-4294967296
	c6 = *(*int32)(unsafe.Add(a, uint32(bJ&-1048576)))
	m.StepsLeft = b - 1
	Fn2437(m, Y, av, e, e)
	a = m.M
	b = m.StepsLeft
	ax = base.B2i32(c6 != c5)
	goto h
ak:
	c0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw)))))
	if c0&1 != 0 {
		goto ar
	}
	goto al
am:
	K = int32(1) << (uint(32-c1) % 32)
	goto an
ap:
	d9 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f))) = d9
	goto aq
o:
	L = bP << (uint(32-c8) % 32)
	goto p
q:
	aA = 0
	N = y
	goto k
t:
	dc = m.G1
	d = l0 - -64
	aB = aA
	k = N
	B = bQ
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	cG = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if 18446743571198377984 <= uint64(cG) {
		goto at
	}
	aC = 0
au:
	aD = base.I32_wrap_i64(r)
	bR = aD & -1048576
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+8)))
	if de != 4 {
		goto av
	}
	if 18446743571198377984 <= uint64(r) {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	Fn2366(m, B, c+16)
	a = m.M
	b = m.StepsLeft
	dh = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(dh)
	di = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = di
	n = dj
	o = B
b:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = n + 16
	D = l + 4
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ct) <= uint32(p) {
		goto az
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(dQ) < 2 {
		p = p + 16
		D = D + 4
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	if p != ct {
		aB = D
		k = p
		B = o
		goto as
	}
	goto u
at:
	dd = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cG)&-1048576)))
	aC = base.B2i32(dd != 0)
	goto au
l:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if dB != 1 {
		l = Q
		n = R
		o = S
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(dC)>>1)) <= uint32(aQ) {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if dD == aQ {
		goto aA
	}
	cr = aQ
aB:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(dO+cr<<3))) = cJ
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = dP + 1
	l = Q
	n = R
	o = S
	goto b
av:
	if 18446743571198377984 <= uint64(r) {
		goto aC
	}
	bS = 0
aD:
	if bS|aC == 1 {
		Q = aB
		R = k
		S = B
		cJ = r
		goto l
	}
	l = aB
	n = k
	o = B
	goto b
aC:
	df = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = base.B2i32(df != 0)
	goto aD
aE:
	dk = 0
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)))))
	a3 = base.I64_extend_i32_u(bT&-8) | r&-4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a3
	dl = *(*int32)(unsafe.Add(a, uint32(bT&-1048576)))
	cH = *(*int64)(unsafe.Add(a, uint32(k)))
	if uint64(cH) < 18446743571198377984 {
		goto c
	}
	C = base.I32_wrap_i64(cH)
	O = C & -1048576
	dm = *(*int32)(unsafe.Add(a, uint32(O)))
	if dm != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(O)+32))
	dn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE)+8))))
	if dn == 0 {
		goto c
	}
	do = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O+int32(uint32(C)>>6)&16380-192)))))
	if int32(uint32(do)>>(uint(int32(uint32(C)>>3))%32))&1 != 0 {
		goto c
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	if dp == 1 {
		goto aF
	}
aG:
	dt = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(C&-4096)+4)))
	dv = *(*int32)(unsafe.Add(a, uint32(du<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, dt, C, dv)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(k))) = a3
	X = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	g = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bU = c + 8
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = -523986010112
	*(*int64)(unsafe.Add(a, uint32(aF))) = cI
	ea = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = cI
	eb = *(*int64)(unsafe.Add(a, uint32(bU)))
	m.StepsLeft = b - 1
	Fn2366(m, g, c)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int64)(unsafe.Add(a, uint32(bU)))
	bV = base.I32_wrap_i64(a4)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	bX = 32 - bW
	aG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if a4&-4294967296 == -485331304448 {
		goto aH
	}
	bY = -1640531527
	bZ = (base.I32_wrap_i64(int64(uint64(a4)>>32)) ^ base.I32_rotl(bV*bY, int32(5))) * bY
aI:
	b0 = bZ * -1640531527
	if uint32(b0) <= 1 {
		goto aJ
	}
	P = b0 & -2
aK:
	aH = int32(uint32(P) >> (uint(bW) % 32))
	b1 = 2
	aI = aG + aH<<(uint(b1)%32)
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(aJ) < uint32(b1) {
		goto aL
	}
	b3 = -1
	aK = 1
	b4 = aJ
	b5 = aI
	b6 = aH
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(b5))) = b4 | aL
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aM = (aK + b6) & int32(int64(b3<<(uint(bX)%32))^int64(b3))
	aN = b7 + aM<<2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(aL) < uint32(aO) {
		aK = aK + aL
		b4 = aO
		b5 = aN
		b6 = aM
		goto aM
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	b8 = aO
	b9 = aN
	aP = b7 + int32(1)<<(uint(32-dx)%32)<<2 + aM<<4
aN:
	if b8 == 1 {
		goto aO
	}
	cb = P
aP:
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = ea
	*(*int64)(unsafe.Add(a, uint32(aP))) = eb
	dz = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = dz + 1
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(dA)
	cc = base.I32_wrap_i64(int64(uint64(X) >> 32))
	cd = base.I32_wrap_i64(X)
	if aC|base.B2i32(dl != dk) == 0 {
		l = cc
		n = cd
		o = g
		goto b
	}
	Q = cc
	R = cd
	S = g
	cJ = a3
	goto l
aw:
	dg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)))))
	if dg&1 != 0 {
		goto aE
	}
	goto ax
aF:
	dq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+68))
	ds = *(*int32)(unsafe.Add(a, uint32(dc+172)))
	if dr != ds {
		goto c
	}
	goto aG
aH:
	dw = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	bZ = dw
	goto aI
aJ:
	P = -2
	goto aK
aL:
	if aG != 0 {
		goto aQ
	}
	b2 = 0
aR:
	b8 = aJ
	b9 = aI
	aP = aG + b2<<2 + aH<<4
	goto aN
aQ:
	b2 = int32(1) << (uint(bX) % 32)
	goto aR
aO:
	dy = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ca = 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = dy - ca
	cb = P | ca
	goto aP
m:
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = cs
	l = Q
	n = R
	o = S
	goto b
aA:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dE == 8 {
		goto aS
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T != 0 {
		goto aT
	}
	aV = 1
aU:
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	m.StepsLeft = b - 1
	aW = Fn3406(m, dH+996, aV<<3, dI)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		goto aV
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dJ == 0 {
		goto aW
	}
	aX = aW
	aY = cl
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(aX))) = ed
	cm = 8
	cn = aY + cm
	co = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(cn) < uint32(co+dK<<3) {
		aX = aX + cm
		aY = cn
		goto aX
	}
	j = co
aY:
	if j == 0 {
		goto i
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	cp = dL + 996
	if j&1048575 == 0 {
		goto aZ
	}
	dM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j&-1048576|int32(uint32(j)>>17)&4)+192))))
	if int32(uint32(dM)>>(uint(int32(uint32(j)>>14))%32))&1 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3417(m, cp, j)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aW
	cq = 1
a0:
	U = cq
j:
	if U == 0 {
		goto m
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	cr = dN
	goto aB
aS:
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ce = 0
	m.StepsLeft = b - 1
	aR = Fn3408(m, dF+996, 8, dG, ce)
	a = m.M
	b = m.StepsLeft
	if aR == ce {
		cq = 0
		goto a0
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cf != 0 {
		goto a1
	}
a2:
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cj
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	U = cj
	goto j
a1:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = aR
	aT = cg
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = ec
	ch = 8
	ci = aT + ch
	if uint32(ci) < uint32(cg+cf<<3) {
		aS = aS + ch
		aT = ci
		goto a3
	}
	goto a2
aT:
	if !(134217727 < uint32(T)) {
		aU = 1
		ck = T << 4
		aV = T<<(uint(aU)%32) | base.B2i32(7 < uint32(aU<<(uint(0-base.I32_clz(ck-aU))%32)-ck))
		goto aU
	}
	U = 0
	goto j
aV:
	U = 0
	goto j
aW:
	j = cl
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn3416(m, cp, j)
	a = m.M
	b = m.StepsLeft
	goto i
v:
	aZ = cx
	goto w
x:
	cz = cy << (uint(cw) % 32)
	goto y
z:
	cB = 1
	dY = base.I32_div_u_s(cA|2, int32(3))
	a0 = cB << (uint(0-base.I32_clz(dY-cB)) % 32)
	goto A
}
func Fn3242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a4, b, e, aa, u, ab, ac, F, v, a5, ad, ae, w, af, a6, i int32
	var ag, G, x, a7, ah, ai, aj, a8, a9, y, j, l, ak, al, am, an int32
	var ba, H, bb, I, z, A, ao, bc, bd, J, K, ap, aq, ar, as, n int32
	var o, be, at, bf, bg, L, N, au, av, aw, ax, p, q, bh, ay, bi int32
	var bj, az, r, aA, bk, bl, aB, bm, aC, aD, aE, B, O, P, Q, bn int32
	var bo, bp, R, bq, aF, aG, br, d, aH, bs, aI, bt, bu, bv, g, aJ int32
	var bw, bx, S, by, bz, bA, bB, bC, bD, bE, bF, s, bG, bH, bI, aK int32
	var bJ, bK, bL, T, bM, bN, bO, bP, aL, aM, aN, U, aO, C, V, D int32
	var bQ, bR, bS, W, bT, bU, bV, bW, bX, aP, bY, bZ, b0, aQ, b1, b2 int32
	var b3, b4, aR, b5, b6, aS, b7, b8, aT, b9, ca, aU, E, cb, cc, h int32
	var cd, ce, aV, aW, aX, cf, k, cg, f, aY, aZ, X, a0, Y, ch, a1 int32
	var ci, Z, cj, ck int32
	var t, a2, a3 int64
	_ = ck
	a4 = m.G0
	b = a4 - 192
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(e) < uint32(aa) {
		goto o
	}
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25396552
	cd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	aV = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aV != 0 {
		goto p
	}
q:
	aW = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if aW != 0 {
		goto r
	}
s:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aX != 0 {
		goto t
	}
u:
	k = b + 80
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+84)))
	if cg != 1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if f == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3108(m, f+560)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn3108(m, f+280)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn3109(m, f)
	a = m.M
	c = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(f)+140))
	if aY != f+152 {
		goto v
	}
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aZ != f+12 {
		goto x
	}
y:
	m.StepsLeft = c - 1
	Fn1062(m, f)
	a = m.M
	c = m.StepsLeft
f:
	X = *(*int32)(unsafe.Add(a, uint32(k)+60))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+64))
	if a0 != 0 {
		goto z
	}
	Z = X
A:
	if Z != 52 {
		goto B
	}
C:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+56)))
	if cj != 0 {
		goto D
	}
E:
	m.G0 = b + 192
	m.StepsLeft = c
	return h
d:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bg != 0 {
		goto e
	}
	L = y - j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	if L == 1 {
		goto F
	}
	N = L << 2
	au = 1
	av = 0
	if N == av {
		p = av
		goto g
	}
	a3 = base.I64_extend_i32_u(N) * base.I64_extend_i32_u(au)
	aw = base.I32_wrap_i64(a3)
	if uint32(N|au) < 65536 {
		p = aw
		goto g
	}
	if base.I32_wrap_i64(int64(uint64(a3)>>32)) != 0 {
		goto G
	}
	ax = aw
H:
	p = ax
g:
	m.StepsLeft = c - 1
	q = Fn1061(m, p)
	a = m.M
	c = m.StepsLeft
	if q == 0 {
		goto h
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(q-4))))
	ay = 0
	if base.B2i32(bh&3 == ay)|base.B2i32(p == ay) != 0 {
		goto h
	}
	base.MemoryFill(m, q, int32(0), p)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	if q != 0 {
		goto e
	}
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+153)) = uint8(bi)
	h = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
o:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ac = ab + e*20
	F = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(u) < uint32(F) {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	a5 = base.B2i32(v == -1)
	ad = u - F
	if base.B2i32(a5 == 0)&base.B2i32(uint32(ad) < uint32(v)) != 0 {
		goto j
	}
	if v == -1 {
		goto I
	}
	ae = v
J:
	if ae == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if w != 0 {
		goto K
	}
	af = 4
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	i = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if uint32(i) < uint32(aa) {
		goto M
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	y = a9
N:
	j = a6 & 268435455
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = 52
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l1 + 184
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak + 7456
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 80
	al = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if al != 0 {
		goto O
	}
P:
	H = 1
k:
	bb = *(*int32)(unsafe.Add(a, uint32(l1+H<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bb
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25396552
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = t
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	z = b + 44
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(z))) = I
	A = b + 56
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(A))) = ao
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	bd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bd != 0 {
		goto d
	}
	J = i - e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	if J == 1 {
		goto Q
	}
	K = J << 2
	ap = 1
	aq = 0
	if K == aq {
		n = aq
		goto l
	}
	a2 = base.I64_extend_i32_u(K) * base.I64_extend_i32_u(ap)
	ar = base.I32_wrap_i64(a2)
	if uint32(K|ap) < 65536 {
		n = ar
		goto l
	}
	if base.I32_wrap_i64(int64(uint64(a2)>>32)) != 0 {
		goto R
	}
	as = ar
S:
	n = as
l:
	m.StepsLeft = c - 1
	o = Fn1061(m, n)
	a = m.M
	c = m.StepsLeft
	if o == 0 {
		goto m
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o-4))))
	at = 0
	if base.B2i32(be&3 == at)|base.B2i32(n == at) != 0 {
		goto m
	}
	base.MemoryFill(m, o, int32(0), n)
m:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	if o != 0 {
		goto d
	}
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+153)) = uint8(bf)
	h = 0
	goto a
I:
	ae = ad
	goto J
K:
	af = w + F<<2
	goto L
M:
	ag = ab + i*20
	G = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(u) < uint32(G) {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	a7 = base.B2i32(x == -1)
	ah = u - G
	if base.B2i32(a7 == 0)&base.B2i32(uint32(ah) < uint32(x)) != 0 {
		goto i
	}
	if x == -1 {
		goto T
	}
	ai = x
U:
	if ai == 0 {
		goto b
	}
	if w != 0 {
		goto V
	}
	aj = 4
W:
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	y = a8 & 268435455
	goto N
T:
	ai = ah
	goto U
V:
	aj = w + G<<2
	goto W
O:
	am = 2
	an = *(*int32)(unsafe.Add(a, uint32(ak)+568))
	if an == 0 {
		H = am
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(al)+296))
	if ba != an {
		H = am
		goto k
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto d
R:
	as = -1
	goto S
e:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = c - 1
	az = Fn5689(m, l1, bj+72)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	r = 0
	if az == r {
		h = r
		goto a
	}
	aA = b + 48
	bk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bl == 1 {
		goto X
	}
	aB = bk
Y:
	bm = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bm
	aC = e + 1
	if uint32(aC) < uint32(i) {
		goto Z
	}
aa:
	if uint32(y) <= uint32(j) {
		goto n
	}
	aN = 20
	U = l1 + 8
	aO = b + 60
	C = 0
	V = j * aN
	D = j
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(bQ) <= uint32(D) {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	W = bS + V
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(W+17))))
	if bT&1 != 0 {
		goto ac
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+56)))
	aQ = b0 + 832
ad:
	b1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(U))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bR
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(b2) <= uint32(D) {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+j<<2+C)))
	m.StepsLeft = c - 1
	aR = Fn3232(m, W, l1, l2, b+aN, b4)
	a = m.M
	c = m.StepsLeft
	if aR != 0 {
		goto ae
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	h = r
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto e
G:
	ax = -1
	goto H
X:
	aB = aA
	goto Y
Z:
	aD = 36
	aE = 20
	B = aC
	O = e*aE + aE
	P = e*aD + aD
	Q = 4
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(bn) <= uint32(B) {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if uint32(bo) <= uint32(B) {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	R = bp + O
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aF = bq + P
	aG = 0
	br = m.G0
	d = br - 32
	m.G0 = d
	aH = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aG
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bs
	aI = d + 28
	m.StepsLeft = c - 1
	bt = Fn6770(m, l1, int32(uint32(aH&32768)>>15), int32(uint32(aH&16384)>>14), aI)
	a = m.M
	c = m.StepsLeft
	if bt != 0 {
		goto ag
	}
	T = aG
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	m.G0 = d + 32
	if T == 0 {
		h = r
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bP == 1 {
		goto ai
	}
	aL = bO + Q
aj:
	*(*int32)(unsafe.Add(a, uint32(aL))) = T
	aM = B + 1
	if i != aM {
		B = aM
		O = O + 20
		P = P + 36
		Q = Q + 4
		goto af
	}
	goto aa
ak:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8618512
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bv
	g = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if g != 0 {
		goto al
	}
am:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+32)))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(R)+16)))
	aK = 1
	m.StepsLeft = c - 1
	bJ = Fn6769(m, l1, 0, bH, bI, 8637760, d+16, aI, int32(uint32(bu)>>3)&aK, aK)
	a = m.M
	c = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	T = bJ
	goto ah
al:
	if g&-268435456 == 268435456 {
		goto an
	}
	S = g & -268238848
	if S != 537001984 {
		goto ao
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[9])))
	s = bD + g&65535<<2
c:
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bG
	goto am
an:
	aJ = g & 268435455
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(bw) <= uint32(aJ) {
		goto ak
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = bx + aJ<<2
	goto c
ap:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[9])))
	s = bF + g&255<<2 + 17408
	goto c
ao:
	if S == 536936448 {
		bA = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[9])))
		s = bB + g&255<<2 + 16384
		goto c
	}
	if S != 536870912 {
		goto ap
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[8])))
	s = bz + g&65535<<2
	goto c
ai:
	aL = aA
	goto aj
n:
	aU = b + 36
	E = e + 1
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(E) < uint32(i) {
		goto ar
	}
	m.StepsLeft = c - 1
	cc = Fn6913(m, l1, l2, l0, aU, e)
	a = m.M
	c = m.StepsLeft
	h = base.B2i32(cc != 0)
	goto a
ac:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bX == 1 {
		goto as
	}
	aP = bU + (bV-bW)<<2
at:
	aQ = aP
	goto ad
as:
	aP = aO
	goto at
ae:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b6 == 1 {
		goto au
	}
	aS = b5 + C
av:
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	aT = D + 1
	if y == aT {
		goto n
	}
	C = C + 4
	V = V + 20
	D = aT
	goto ab
au:
	aS = aO
	goto av
ar:
	m.StepsLeft = c - 1
	cb = Fn6913(m, l1, l2, l0, aU, E)
	a = m.M
	c = m.StepsLeft
	if cb != 0 {
		E = E + 1
		goto aq
	}
	h = r
	goto a
p:
	m.StepsLeft = c - 1
	Fn1062(m, aV)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	goto q
r:
	m.StepsLeft = c - 1
	Fn1062(m, aW)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	goto s
t:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+188))
	m.StepsLeft = c - 1
	Fn3111(m, b+80, aX, cf)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	goto u
v:
	m.StepsLeft = c - 1
	Fn1062(m, aY)
	a = m.M
	c = m.StepsLeft
	goto w
x:
	m.StepsLeft = c - 1
	Fn1062(m, aZ)
	a = m.M
	c = m.StepsLeft
	goto y
z:
	Y = X
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	ch = Fn3110(m, Y)
	a = m.M
	c = m.StepsLeft
	a1 = 52
	if uint32(ch+a1) < uint32(X+a0*52) {
		Y = Y + a1
		goto aw
	}
	ci = *(*int32)(unsafe.Add(a, uint32(k)+60))
	Z = ci
	goto A
B:
	m.StepsLeft = c - 1
	Fn1062(m, Z)
	a = m.M
	c = m.StepsLeft
	goto C
D:
	m.StepsLeft = c - 1
	ck = Fn3110(m, b+84)
	a = m.M
	c = m.StepsLeft
	goto E
}
func Fn3402(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var av, bm, b, n, bn, aw, bo, bp, bq, br, bs, ax, bt, ay, az, aA int32
	var bu, bv, aB, bw, aC, aD, A, B, bx, d, by, aE, C, aF, aG, aH int32
	var D, bz, bA, aI, bB, bC, aJ, bD, bE, bF, bG, aK, E, bH, bI, bJ int32
	var aL, bK, aM, aN, bL, F, aO, o, aP, k, h, p, G, q, aQ, H int32
	var aR, I, aS, aT, J, bM, bN, aU, aV, K, L, N, aW, aX, aY, bO int32
	var i, O, P, Q, R, aZ, a0, S, bP, a1, T, U, bQ, bR, V, W int32
	var X, e, bS, a2, bT, Y, a3, r, a4, l, Z, s, a5, aa, a6, ab int32
	var a7, a8, ac, bU, a9, ba, bb, ad, ae, af, bc, bd, be, bV, j, ag int32
	var ah, ai, aj, bf, bg, ak, bW, bh, bX, f, al, bY, am, an, bZ, b0 int32
	var ao, ap, aq, g, b1, bi, b2, t, bj, b3 int32
	var bk, b4, b5, b6, ar, as, b7, b8, u, v, b9, w, bl, ca, cb, cc int64
	var at, au, cd, ce, x, y, cf, z int64
	_ = bH
	av = 0
	bm = m.G0
	b = bm - 32
	m.G0 = b
	if l1 == av {
		goto a
	}
	n = l1 & -1048576
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if bn != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+32))
	bo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw)+8))))
	if bo != 0 {
		goto r
	}
	ax = n - -64
	bt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax+int32(uint32(l1)>>6)&16380-256)))))
	ay = int32(uint32(l1) >> 3)
	if int32(uint32(bt)>>(uint(ay)%32))&1 != 0 {
		goto a
	}
	az = 1
	aA = ay&131071 + az
	bu = 0
	bv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax+int32(uint32(aA)>>3)&32764-256)))))
	if int32(uint32(bv)>>(uint(aA)%32))&az == bu {
		goto a
	}
	aB = 7
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-4096)+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(bw<<2)+uint32(_consts[3])))
	if uint32(aB) <= uint32(aC) {
		goto s
	}
	aD = aC
t:
	A = aD | l1
	B = 0
	bx = m.G0
	d = bx - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(B)
	by = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(by+172)))
	if aE != 0 {
		goto u
	}
	aH = B
v:
	D = A & -1048576
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if bz == 0 {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(A&-8-8)))
	aI = bA & -4
x:
	bB = *(*int32)(unsafe.Add(a, uint32(aI)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if bC != 1 {
		goto y
	}
	aK = aH
z:
	if aK == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if E == 0 {
		goto g
	}
	bH = 8
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	bJ = bI - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(E)+8)), uint32(bJ))
g:
	m.G0 = d + 16
a:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if bK&128 != 0 {
		goto b
	}
	aM = -2
	aN = int32(uint32(l1) >> 3)
	bL = *(*int32)(unsafe.Add(a, uint32(l1&-4096)+16))
	F = aN&511 + bL<<5
	aO = 1
	o = int32(uint32(F+aO) >> 15)
	aP = o * -1640531527
	if uint32(aP) <= uint32(aO) {
		goto A
	}
	k = aP & aM
B:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	p = h + 1864
	G = 0
	q = *(*int32)(unsafe.Add(a, uint32(h)+1872))
	if q == G {
		V = G
		W = G
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(p)))
	aQ = base.I32_wrap_i64(bk) & 255
	H = int32(uint32(k) >> (uint(aQ) % 32))
	aR = 2
	I = q + H<<(uint(aR)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	aS = 32 - aQ
	aT = q + int32(1)<<(uint(aS)%32)<<(uint(aR)%32) + H<<3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 0 {
		goto C
	}
	if J&-2 != k {
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if bM != o {
		goto h
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	w = b5
i:
	T = base.I32_wrap_i64(int64(uint64(w) >> 32))
	U = base.I32_wrap_i64(w)
	if U == 0 {
		goto D
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(bQ) < 2 {
		V = U
		W = T
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Y = bR
j:
	if Y != 0 {
		goto E
	}
	bX = m.G0
	f = bX - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8514157
	al = f + 32
	m.StepsLeft = c - 1
	Fn3720(m, al, 8452071, f+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	bY = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = c - 1
	Fn973(m, bY, 8631474, f)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = al
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(l1)>>6)&16380-192)))))
	if int32(uint32(bp)>>(uint(int32(uint32(l1)>>3))%32))&1 != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-4096)+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(br<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, bq, l1, bs)
	a = m.M
	c = m.StepsLeft
	goto a
s:
	aD = aB
	goto t
u:
	C = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	if C != 0 {
		goto F
	}
G:
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aG)
	aH = aG
	goto v
F:
	aF = 0
	m.StepsLeft = c - 1
	Fn1154(m, C, 8495374, aF, d+8, 31, aF)
	a = m.M
	c = m.StepsLeft
	goto G
H:
	aL = 0
	m.StepsLeft = c - 1
	Fn10874(m, aL, aL)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aI = D + 32
	goto x
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aJ)+3444))
	if bD == 0 {
		goto H
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aJ)+3440))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.StepsLeft = c - 1
	Fn3524(m, bF, A)
	a = m.M
	c = m.StepsLeft
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	aK = bG
	goto z
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
A:
	k = aM
	goto B
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	X = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = c - 1
	e = Fn1061(m, X)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto k
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
	a2 = 0
	if base.B2i32(bS&3 == a2)|base.B2i32(X == a2) != 0 {
		goto k
	}
	base.MemoryFill(m, e, int32(0), X)
k:
	if e != 0 {
		goto I
	}
J:
	Y = 0
	goto j
C:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	w = b4
	goto i
h:
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bN)
	aU = -1
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aV = H
	K = q
	L = 1
	N = J
	aW = I
	aX = av
	ar = bk
	as = b6
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aY = b + 8
	if aX != 0 {
		i = K
		O = aY
		u = ar
		v = as
		P = 1
		goto l
	}
	if N == 1 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = N | 1
	b8 = *(*int64)(unsafe.Add(a, uint32(h)+1864))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+1872))
	i = bO
	O = b + 16
	u = b8
	v = as
	P = 0
l:
	Q = (aV + L) & int32(int64(aU<<(uint(aS)%32))^int64(aU))
	R = i + Q<<2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	if i != 0 {
		goto M
	}
	aZ = 0
N:
	a0 = i + aZ<<2 + Q<<3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != 0 {
		goto O
	}
	a1 = O
P:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	b9 = *(*int64)(unsafe.Add(a, uint32(a1)))
	w = b9
	goto i
L:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	i = K
	O = aY
	u = ar
	v = b7
	P = 1
	goto l
M:
	aZ = int32(1) << (uint(32-base.I32_wrap_i64(u)&255) % 32)
	goto N
m:
	aV = Q
	K = i
	L = L + 1
	N = S
	aW = R
	aX = P
	ar = u
	as = v
	goto K
O:
	if S&-2 != k {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if bP != o {
		goto m
	}
	a1 = b + 16
	goto P
D:
	V = 0
	W = T
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	m.StepsLeft = c - 1
	bT = Fn2607(m, p, b+16, b+8, b+28)
	a = m.M
	c = m.StepsLeft
	if bT == 0 {
		m.StepsLeft = c - 1
		Fn1062(m, e)
		a = m.M
		c = m.StepsLeft
		goto J
	}
	base.MemoryFill(m, e, int32(0), int32(4096))
	Y = e
	goto j
d:
	if t == 0 {
		goto b
	}
	bj = t + int32(uint32(F)>>5)&1023<<2
	b3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = int32(int64(b3) | int64(int32(1)<<(uint(aN)%32)))
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	aq = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = c - 1
	g = Fn1061(m, aq)
	a = m.M
	c = m.StepsLeft
	if g == 0 {
		goto n
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(g-4))))
	bi = 0
	if base.B2i32(b1&3 == bi)|base.B2i32(aq == bi) != 0 {
		goto n
	}
	base.MemoryFill(m, g, int32(0), aq)
n:
	if g != 0 {
		goto Q
	}
R:
	t = 0
	goto d
f:
	am = base.I32_wrap_i64(int64(uint64(z) >> 32))
	an = base.I32_wrap_i64(z)
	if an == 0 {
		goto S
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(bZ) < 2 {
		ao = an
		ap = am
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	t = b0
	goto d
E:
	a3 = -2
	r = int32(uint32(F) >> 15)
	a4 = r * -1640531527
	if uint32(a4) <= 1 {
		goto T
	}
	l = a4 & a3
U:
	Z = 0
	s = *(*int32)(unsafe.Add(a, uint32(h)+1872))
	if s == Z {
		ao = Z
		ap = Z
		goto e
	}
	bl = *(*int64)(unsafe.Add(a, uint32(p)))
	a5 = base.I32_wrap_i64(bl) & 255
	aa = int32(uint32(l) >> (uint(a5) % 32))
	a6 = 2
	ab = s + aa<<(uint(a6)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	a7 = 32 - a5
	a8 = s + int32(1)<<(uint(a7)%32)<<(uint(a6)%32) + aa<<3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == 0 {
		goto V
	}
	if ac&-2 != l {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if bU != r {
		goto o
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	z = cb
	goto f
T:
	l = a3
	goto U
V:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+16))
	z = ca
	goto f
o:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(a9)
	ba = -1
	cc = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bb = aa
	ad = s
	ae = 1
	af = ac
	bc = ab
	bd = a9
	at = bl
	au = cc
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	be = b + 8
	if bd != 0 {
		j = ad
		ag = be
		x = at
		y = au
		ah = 1
		goto p
	}
	if af == 1 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = af | 1
	ce = *(*int64)(unsafe.Add(a, uint32(h)+1864))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+1872))
	j = bV
	ag = b + 16
	x = ce
	y = au
	ah = 0
p:
	ai = (bb + ae) & int32(int64(ba<<(uint(a7)%32))^int64(ba))
	aj = j + ai<<2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	if j != 0 {
		goto Y
	}
	bf = 0
Z:
	bg = j + bf<<2 + ai<<3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bg
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak != 0 {
		goto aa
	}
	bh = ag
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	cf = *(*int64)(unsafe.Add(a, uint32(bh)))
	z = cf
	goto f
X:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	j = ad
	ag = be
	x = at
	y = cd
	ah = 1
	goto p
Y:
	bf = int32(1) << (uint(32-base.I32_wrap_i64(x)&255) % 32)
	goto Z
q:
	bb = ai
	ad = j
	ae = ae + 1
	af = ak
	bc = aj
	bd = ah
	at = x
	au = y
	goto W
aa:
	if ak&-2 != l {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bW != r {
		goto q
	}
	bh = b + 16
	goto ab
S:
	ao = 0
	ap = am
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	m.StepsLeft = c - 1
	b2 = Fn2607(m, p, b+16, b+8, b+28)
	a = m.M
	c = m.StepsLeft
	if b2 == 0 {
		m.StepsLeft = c - 1
		Fn1062(m, g)
		a = m.M
		c = m.StepsLeft
		goto R
	}
	base.MemoryFill(m, g, int32(0), int32(4096))
	t = g
	goto d
}
func Fn3429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, N, ao, O, P, d, f, i, ap, Q, R, o, S, p, T, U int32
	var q, r, aq, ar, s, t, as, V, u, W, X, v, at, au, av, w int32
	var aw, ax, e, j, ay, Y, Z, x, aa, y, ab, ac, z, A, az, aA int32
	var B, C, aB, ad, D, ae, af, E, aC, aD, aE, F, aF, aG, c, ag int32
	var ah, aH, ai, G, H, I, k, l, g, aj, aI, J, K, L, aJ, ak int32
	var aK, al, am, an, aL, n, aM int32
	if uint32(l1) < 32 {
		goto j
	}
	aL = m.G0
	n = aL - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = int32(uint32(l1) >> 5)
	m.StepsLeft = b - 1
	aM = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = aM
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = l0 + 184
	if l4 != 0 {
		goto k
	}
	N = 76
l:
	ao = *(*int32)(unsafe.Add(a, uint32(h+N)))
	O = -1
	P = ao & (O << (uint(l1) % 32))
	if P != 0 {
		goto m
	}
	d = O
n:
	if uint32(d) <= uint32(l2) {
		goto o
	}
p:
	m.StepsLeft = b
	return base.B2i32(uint32(d) <= uint32(l2))
k:
	N = 72
	goto l
m:
	d = base.I32_ctz(P)
	goto n
o:
	f = *(*int32)(unsafe.Add(a, uint32(h+d<<2)))
	if l4 != 0 {
		goto q
	}
	if f != 0 {
		goto r
	}
	e = 0
s:
	if uint32(d) < 18 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn10874(m, -1, 18)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ag = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ag == 0 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	ai = -2
	G = aH & ai
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(H&ai)+16)) = H&1 | c
v:
	I = 0
	k = c + 200
	l = l6
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if g != 0 {
		goto x
	}
y:
	al = 4
	am = I + 1
	if am != 17 {
		I = am
		k = k + al
		l = l + al
		goto w
	}
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = an
	goto p
q:
	if uint32(d) < 18 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn10874(m, -1, 18)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = f
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if X == 0 {
		goto A
	}
	v = l0 + 260
	at = *(*int32)(unsafe.Add(a, uint32(X)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at&-2)+157)))
	if au != 0 {
		w = v
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = av | u
	goto b
e:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	V = s
	u = t
	W = as & (t ^ -1)
	goto c
z:
	i = h + d<<2
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if ap == f {
		goto B
	}
C:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	S = -2
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(o&S)+12)) = p | o&T
	*(*int32)(unsafe.Add(a, uint32(p&S)+16)) = o | p&T
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U == 0 {
		goto D
	}
	q = int32(1) << (uint(d) % 32)
	r = l0 + 256
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(U)+157)))
	if aq == 0 {
		s = r
		t = q
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	V = r
	u = q
	W = int32(int64(ar) | int64(q))
	goto c
B:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if Q&1 != 0 {
		goto E
	}
	R = Q & -2
F:
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	goto C
E:
	R = 0
	goto F
D:
	s = l0 + 256
	t = int32(1) << (uint(d) % 32)
	goto e
d:
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aw & (u ^ -1)
	goto b
A:
	w = l0 + 260
	goto d
r:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e = ax & -2
	goto s
f:
	if l3 == 0 {
		c = e
		goto a
	}
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+157)) = uint8(aG)
	c = e
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if af == 0 {
		goto G
	}
	E = l0 + 260
	aC = *(*int32)(unsafe.Add(a, uint32(af)+16))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC&-2)+157)))
	if aD != 0 {
		F = E
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aE | D
	goto f
i:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	ad = B
	D = C
	ae = aB & (C ^ -1)
	goto g
t:
	j = h + d<<2
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if ay == e {
		goto H
	}
I:
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = -2
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(x&aa)+12)) = y | x&ab
	*(*int32)(unsafe.Add(a, uint32(y&aa)+16)) = x | y&ab
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if ac == 0 {
		goto J
	}
	z = int32(1) << (uint(d) % 32)
	A = l0 + 256
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+157)))
	if az == 0 {
		B = A
		C = z
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	ad = A
	D = z
	ae = int32(int64(aA) | int64(z))
	goto g
H:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Y&1 != 0 {
		goto K
	}
	Z = Y & -2
L:
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	goto I
K:
	Z = 0
	goto L
J:
	B = l0 + 256
	C = int32(1) << (uint(d) % 32)
	goto i
h:
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aF & (D ^ -1)
	goto f
G:
	F = l0 + 260
	goto h
u:
	ah = c | 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	goto v
x:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if aj == 0 {
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	J = -2
	K = aI & J
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	ak = aJ & J
	*(*int32)(unsafe.Add(a, uint32(ak))) = L
	*(*int32)(unsafe.Add(a, uint32(L&J)+4)) = L&1 | ak
N:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l6)+68))
	*(*int32)(unsafe.Add(a, uint32(l6)+68)) = int32(int64(aK) | int64(int32(1)<<(uint(I)%32)))
	goto y
M:
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	goto N
}
func Fn3754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var en, aD, c, aE, eo, ep, bM, eq, er, es, bN, l, et, eu, A, ev int32
	var bO, ew, bP, bQ, bR, ex, bS, bT, bU, bV, bW, ey, ez, eA, eB, eC int32
	var B, bX, eD, eE, bY, eF, C, bZ, eG, b0, eH, b1, b2, eI, D, eJ int32
	var aF, eK, eL, t, eM, j, b3, eN, eO, eP, eQ, eR, b4, E, eS, aG int32
	var eT, Y, eU, eV, b5, b6, eW, eX, eY, aH, eZ, e0, b7, e1, e2, e3 int32
	var b8, n, e4, e5, F, e6, b9, e7, ca, cb, cc, e8, cd, ce, cf, cg int32
	var ch, e9, fa, fb, fc, fd, G, ci, fe, ff, cj, fg, H, ck, fh, cl int32
	var fi, cm, cn, fj, I, fk, aI, fl, fm, u, fn, k, co, fo, fp, fq int32
	var fr, fs, cp, J, ft, aJ, fu, Z, fv, fw, cq, fx, fy, d, o, fz int32
	var cr, cs, fA, fB, aK, p, fC, ct, cu, K, fD, fE, cv, aL, cw, aM int32
	var fF, fG, v, aa, cx, fH, aN, L, aO, fI, fJ, cy, aP, fK, fL, aQ int32
	var aR, ab, fM, fN, aS, cz, fO, ac, aT, cA, aU, cB, fP, fQ, N, aV int32
	var fR, fS, cC, aW, fT, fU, cD, fV, fW, fX, fY, fZ, e, f0, f1, f2 int32
	var f3, f4, f5, cE, aX, f6, f7, aY, f8, cF, f9, ga, cG, gb, cH, gc int32
	var cI, gd, ge, f, gf, gg, gh, gi, gj, gk, ad, cJ, gl, q, gm, cK int32
	var cL, O, gn, gp, cM, aZ, cN, a0, gq, gr, w, ae, cO, gs, a1, P int32
	var a2, gt, gu, cP, a3, gv, gw, a4, a5, af, cQ, gx, gy, a6, cR, gz int32
	var ag, a7, cS, a8, cT, gA, gB, Q, a9, gC, gD, cU, ba, gE, gF, cV int32
	var gG, gH, gI, gJ, cW, cX, cY, cZ, c0, gK, gL, gM, c1, gN, gO, g int32
	var gP, gQ, gR, gS, gT, gU, r, c2, gV, s, gW, c3, c4, R, gX, gY int32
	var c5, bb, c6, bc, gZ, g0, x, ah, c7, g1, bd, S, be, g2, g3, c8 int32
	var bf, g4, g5, bg, bh, ai, c9, g6, g7, bi, da, g8, aj, bj, db, bk int32
	var dc, g9, ha, T, bl, hb, hc, dd, bm, hd, he, de, hf, hg, hh, hi int32
	var df, dg, dh, di, hj, ak, dj, hk, hl, dk, y, hm, U, hn, dl, ho int32
	var dm, dn, do, hp, dp, dq, dr, ds, dt, bn, du, hq, hr, hs, h, dv int32
	var bo, bp, ht, bq, hu, dw, hv, hw, hx, hy, hz, V, hA, br, hB, al int32
	var hC, hD, hE, dx, dy, dz, dA, dB, hF, hG, am, z, hH, W, hI, dC int32
	var hJ, dD, dE, dF, hK, dG, dH, dI, dJ, hL, dK, hM, hN, hO, i, dL int32
	var bs, bt, hP, bu, hQ, dM, hR, hS, hT, hU, hV, X, hW, bv, hX, an int32
	var hY, hZ, h0, dN, dO, dP, dQ, h1, ao, h2 int32
	var h3, h4, dR, bw, ap, h5, bx, dS, aq, dT, dU, by, h6, h7, h8, h9 int64
	var ia, ib, bz, dV, ar, ic, id, dW, bA, as, ie, bB, dX, at, dY, dZ int64
	var bC, ig, ih, ii, ij, ik, il, bD, d0, au, im, in, io, ip, iq, ir int64
	var is, it, d1, bE, av, iu, bF, d2, aw, d3, d4, bG, iv, iw, d5, ix int64
	var d6, iy, iz, d7, ax, d8, d9, ea, iA, iB, iC, iD, bH, eb, ay, iE int64
	var iF, ec, bI, az, iG, bJ, ed, aA, ee, ef, bK, iH, iI, eg, iJ, eh int64
	var iK, iL, ei, aB, ej, ek, el, iM, iN, iO, iP, bL, em, aC int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ev, eN, eR, eW, eX, eY, e6, fo, fs, fC, fL, fU, fV, fW, fX, f5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gk, gm, gw, gF, gG, gH, gI, gU, gW, g5, he, hf, hg, hh, hn, hu
	_, _, _, _, _, _ = hv, hz, hI, hQ, hR, hV
	en = m.G0
	aD = en - 16
	m.G0 = aD
	c = l0 + 144
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if aE == 0 {
		goto e
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo+aE-1))))
	if ep != 0 {
		goto e
	}
	bM = aE
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	er = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	bN = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(es+bM-bN))))
	*(*uint8)(unsafe.Add(a, uint32(eq+er))) = uint8(l)
	et = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = et + bN
	eu = m.G0
	A = eu - 16
	m.G0 = A
	m.StepsLeft = b - 1
	ev = Fn914(m, 25349928, A)
	a = m.M
	b = m.StepsLeft
	if uint32(l) < 127 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn10874(m, l, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eC = m.G0
	B = eC - 16
	m.G0 = B
	switch int32(-36) {
	case 0:
		goto R
	case 1:
		t = 128
		goto f
	default:
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bX != 0 {
		goto S
	}
	bY = 127
T:
	eF = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	C = eF
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(C) {
		goto V
	}
	bZ = C << 4
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[12]))))
	if eG == bY {
		t = C
		goto f
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[13]))))
	if b0 != 127 {
		C = b0
		goto U
	}
	m.StepsLeft = b - 1
	eH = Fn3719(m, 30)
	a = m.M
	b = m.StepsLeft
	b1 = 66
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if b2 == 0 {
		aF = b1
		goto u
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(eI+b2-1))))
	if base.B2i32(D == 0)|base.B2i32(D == 127) != 0 {
		aF = b1
		goto u
	}
	if 127 <= uint32(D) {
		goto W
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[14]))))
	aF = eJ
u:
	m.StepsLeft = b - 1
	eK = Fn3719(m, aF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(B))) = eH
	m.StepsLeft = b - 1
	eL = Fn10873(m, 8451942, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = eL
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	eA = 128
	*(*uint8)(unsafe.Add(a, uint32(ey+ez))) = uint8(eA)
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = eB + 1
	goto e
Y:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if bW != 0 {
		bM = bW
		goto P
	}
	goto X
Z:
	bV = 0
	m.StepsLeft = b - 1
	Fn10874(m, bV, bV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bU = 0
	m.StepsLeft = b - 1
	Fn10874(m, bU, bU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	h3 = int64(*(*int32)(unsafe.Add(a, uint32(A)+8)))
	h4 = *(*int64)(unsafe.Add(a, uint32(A)))
	dR = h3 + h4*1000000000
	bO = c - -64 + l<<3
	bw = *(*int64)(unsafe.Add(a, uint32(bO)))
	if uint64(dR) < uint64(bw) {
		goto ab
	}
	ap = dR
ac:
	if l != 0 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = ap
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bQ == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = bQ - 1
	h5 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bx = h5
ae:
	dS = 9223372036854775807
	aq = ap - bx
	if uint64(dS) <= uint64(aq) {
		goto af
	}
	dT = aq
ag:
	if 0 < aq {
		goto ah
	}
	dU = aq
ai:
	if uint64(bx) < uint64(ap) {
		goto aj
	}
	by = dU
ak:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bR != 0 {
		goto al
	}
am:
	*(*int64)(unsafe.Add(a, uint32(bO))) = 0
	bT = c + l<<3
	h7 = *(*int64)(unsafe.Add(a, uint32(bT)+1104))
	*(*int64)(unsafe.Add(a, uint32(bT)+1104)) = h7 + by
	m.G0 = A + 16
	goto Y
ab:
	ew = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(ew)
	ap = bw
	goto ac
ad:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bP == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = bP - 1
	bx = bw
	goto ae
af:
	dT = dS
	goto ag
ah:
	dU = int64(-9223372036854775807 - 1)
	goto ai
aj:
	by = dT
	goto ak
al:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bS = ex + bR*2176 + l<<3 - 2072
	h6 = *(*int64)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(bS))) = h6 + by
	goto am
an:
	eM = m.G0
	j = eM - 16
	m.G0 = j
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if b3 == 0 {
		goto ao
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP+b3-1))))
	m.StepsLeft = b - 1
	eR = Fn914(m, 25349928, j)
	a = m.M
	b = m.StepsLeft
	ia = int64(*(*int32)(unsafe.Add(a, uint32(j)+8)))
	ib = *(*int64)(unsafe.Add(a, uint32(j)))
	bz = ia + ib*1000000000
	b4 = 127
	E = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if eQ == b4 {
		goto ap
	}
	if E == 0 {
		b5 = b4
		goto v
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(eS+E-1))))
	if 127 <= uint32(aG) {
		b5 = aG
		goto v
	}
	dV = *(*int64)(unsafe.Add(a, uint32(c - -64 + aG<<3)))
	if uint64(dV) <= uint64(bz) {
		goto aq
	}
	eT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(eT)
	Y = E
	ar = dV
g:
	eU = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(eU+Y))) = uint8(t)
	eV = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = eV + 1
	if 127 <= uint32(t) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(c+t<<3)+64)) = ar
	m.G0 = j + 16
	b6 = 1
	eW = 3188
	eX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(b6)))
	eY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l0)+3188)), base.Ui32(b6)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if aH == 0 {
		goto h
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+aH-1))))
	if e0 != 0 {
		goto h
	}
	b7 = aH
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	b8 = 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e3+b7-b8))))
	*(*uint8)(unsafe.Add(a, uint32(e1+e2))) = uint8(n)
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = e4 + b8
	e5 = m.G0
	F = e5 - 16
	m.G0 = F
	m.StepsLeft = b - 1
	e6 = Fn914(m, 25349928, F)
	a = m.M
	b = m.StepsLeft
	if uint32(n) < 127 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn10874(m, n, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn10874(m, C, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = B + 16
	goto an
R:
	t = 127
	goto f
S:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD+bX-1))))
	bY = eE
	goto T
W:
	m.StepsLeft = b - 1
	Fn10874(m, D, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = b - 1
	Fn10874(m, t, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn10874(m, b5, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	eN = Fn914(m, 25349928, j)
	a = m.M
	b = m.StepsLeft
	h8 = int64(*(*int32)(unsafe.Add(a, uint32(j)+8)))
	h9 = *(*int64)(unsafe.Add(a, uint32(j)))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	Y = eO
	ar = h8 + h9*1000000000
	goto g
ap:
	Y = E
	ar = bz
	goto g
aq:
	Y = E
	ar = bz
	goto g
h:
	fd = m.G0
	G = fd - 16
	m.G0 = G
	switch int32(-41) {
	case 0:
		goto au
	case 1:
		u = 128
		goto i
	default:
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ci != 0 {
		goto av
	}
	cj = 127
aw:
	fg = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	H = fg
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(H) {
		goto ay
	}
	ck = H << 4
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[12]))))
	if fh == cj {
		u = H
		goto i
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[13]))))
	if cl != 127 {
		H = cl
		goto ax
	}
	m.StepsLeft = b - 1
	fi = Fn3719(m, 25)
	a = m.M
	b = m.StepsLeft
	cm = 66
	cn = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cn == 0 {
		aI = cm
		goto w
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(fj+cn-1))))
	if base.B2i32(I == 0)|base.B2i32(I == 127) != 0 {
		aI = cm
		goto w
	}
	if 127 <= uint32(I) {
		goto az
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(I<<4)+uint32(_consts[14]))))
	aI = fk
w:
	m.StepsLeft = b - 1
	fl = Fn3719(m, aI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = fl
	*(*int32)(unsafe.Add(a, uint32(G))) = fi
	m.StepsLeft = b - 1
	fm = Fn10873(m, 8451942, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = fm
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	fb = 128
	*(*uint8)(unsafe.Add(a, uint32(e9+fa))) = uint8(fb)
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = fc + 1
	goto h
aB:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if ch != 0 {
		b7 = ch
		goto as
	}
	goto aA
aC:
	cg = 0
	m.StepsLeft = b - 1
	Fn10874(m, cg, cg)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	cf = 0
	m.StepsLeft = b - 1
	Fn10874(m, cf, cf)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	ic = int64(*(*int32)(unsafe.Add(a, uint32(F)+8)))
	id = *(*int64)(unsafe.Add(a, uint32(F)))
	dW = ic + id*1000000000
	b9 = c - -64 + n<<3
	bA = *(*int64)(unsafe.Add(a, uint32(b9)))
	if uint64(dW) < uint64(bA) {
		goto aE
	}
	as = dW
aF:
	if n != 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = as
	cb = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cb == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = cb - 1
	ie = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bB = ie
aH:
	dX = 9223372036854775807
	at = as - bB
	if uint64(dX) <= uint64(at) {
		goto aI
	}
	dY = at
aJ:
	if 0 < at {
		goto aK
	}
	dZ = at
aL:
	if uint64(bB) < uint64(as) {
		goto aM
	}
	bC = dZ
aN:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cc != 0 {
		goto aO
	}
aP:
	*(*int64)(unsafe.Add(a, uint32(b9))) = 0
	ce = c + n<<3
	ih = *(*int64)(unsafe.Add(a, uint32(ce)+1104))
	*(*int64)(unsafe.Add(a, uint32(ce)+1104)) = ih + bC
	m.G0 = F + 16
	goto aB
aE:
	e7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(e7)
	as = bA
	goto aF
aG:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ca == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = ca - 1
	bB = bA
	goto aH
aI:
	dY = dX
	goto aJ
aK:
	dZ = int64(-9223372036854775807 - 1)
	goto aL
aM:
	bC = dY
	goto aN
aO:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cd = e8 + cc*2176 + n<<3 - 2072
	ig = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(cd))) = ig + bC
	goto aP
aQ:
	fn = m.G0
	k = fn - 16
	m.G0 = k
	co = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if co == 0 {
		goto aR
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(fq+co-1))))
	m.StepsLeft = b - 1
	fs = Fn914(m, 25349928, k)
	a = m.M
	b = m.StepsLeft
	ik = int64(*(*int32)(unsafe.Add(a, uint32(k)+8)))
	il = *(*int64)(unsafe.Add(a, uint32(k)))
	bD = ik + il*1000000000
	cp = 127
	J = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if fr == cp {
		goto aS
	}
	if J == 0 {
		cq = cp
		goto x
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ft+J-1))))
	if 127 <= uint32(aJ) {
		cq = aJ
		goto x
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(c - -64 + aJ<<3)))
	if uint64(d0) <= uint64(bD) {
		goto aT
	}
	fu = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(fu)
	Z = J
	au = d0
j:
	fv = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(fv+Z))) = uint8(u)
	fw = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = fw + 1
	if 127 <= uint32(u) {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(c+u<<3)+64)) = au
	m.G0 = k + 16
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if fx != 0 {
		goto aV
	}
aW:
	dQ = 0
	h1 = m.G0
	ao = h1 - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = dQ
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ
	m.StepsLeft = b - 1
	h2 = Fn10873(m, 8584077, ao)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = h2
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.StepsLeft = b - 1
	Fn10874(m, H, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = G + 16
	goto aQ
au:
	u = 127
	goto i
av:
	fe = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe+ci-1))))
	cj = ff
	goto aw
az:
	m.StepsLeft = b - 1
	Fn10874(m, I, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	Fn10874(m, u, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn10874(m, cq, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	m.StepsLeft = b - 1
	fo = Fn914(m, 25349928, k)
	a = m.M
	b = m.StepsLeft
	ii = int64(*(*int32)(unsafe.Add(a, uint32(k)+8)))
	ij = *(*int64)(unsafe.Add(a, uint32(k)))
	fp = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	Z = fp
	au = ii + ij*1000000000
	goto j
aS:
	Z = J
	au = bD
	goto j
aT:
	Z = J
	au = bD
	goto j
a:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	d = *(*int32)(unsafe.Add(a, uint32(fy)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if o == 1 {
		goto y
	}
	fz = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(fz)
	cr = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if cr|cs == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cr
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cs
	im = *(*int64)(unsafe.Add(a, uint32(d)+36))
	in = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = in
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = im
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	fB = fA ^ 1
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(fB)
y:
	aK = aD + 12
	*(*int32)(unsafe.Add(a, uint32(aK))) = l0
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	fC = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(p)+4020)), base.Ui32(int32(1))))
	ct = *(*int32)(unsafe.Add(a, uint32(p)+944))
	cu = ct << 2
	K = *(*int32)(unsafe.Add(a, uint32(p)+940))
	if ct == 0 {
		v = K
		goto z
	}
	fD = *(*int32)(unsafe.Add(a, uint32(K)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	if fE != 0 {
		v = K
		goto z
	}
	cv = K
	aL = cu - 4
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == 0 {
		goto k
	}
	cw = 4
	aM = cv + cw
	fF = *(*int32)(unsafe.Add(a, uint32(aM)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	if fG == 0 {
		cv = aM
		aL = aL - cw
		goto aX
	}
	v = aM
z:
	aa = K + cu
	if v == aa {
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(v)))
	fH = *(*int32)(unsafe.Add(a, uint32(cx)+1756))
	if fH == 0 {
		goto aY
	}
	cy = v
	aP = cx
aZ:
	fK = *(*int32)(unsafe.Add(a, uint32(aP)+1752))
	fL = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(p)+4020)), base.Ui32(int32(1))))
	aQ = cy
	aR = aP
	ab = fK
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ab)))
	fN = 0
	*(*uint8)(unsafe.Add(a, uint32(fM)+85)) = uint8(fN)
	aS = ab + 4
	cz = *(*int32)(unsafe.Add(a, uint32(aR)+1752))
	if uint32(cz) <= uint32(aS) {
		goto a0
	}
a1:
	ac = aQ + 4
	aT = aQ + 8
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == aa {
		goto l
	}
	cA = 4
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	cB = ac + cA
	fP = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if fP == 0 {
		ac = cB
		aT = aT + cA
		goto a2
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aU)+1756))
	if fQ != 0 {
		goto a3
	}
	N = aT
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == aa {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(N)))
	fR = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if fR != 0 {
		goto a5
	}
a6:
	N = N + 4
	goto a4
b:
	goto aW
a7:
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if fY == 0 {
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	e = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+84)) = uint8(f0)
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if 5 <= uint32(f1) {
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	f3 = *(*int32)(unsafe.Add(a, uint32(e)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+52))
	m.StepsLeft = b - 1
	f5 = m.T0[f4].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f2
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(cE)
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(aX)
	*(*uint16)(unsafe.Add(a, uint32(e)+25)) = uint16(cE)
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25400748
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if f6 == aX {
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	aY = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+28)))
	if 5 <= uint32(f8) {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	if cF != 0 {
		goto a8
	}
	cI = aY
a9:
	m.StepsLeft = b - 1
	Fn3710(m, l0, cI, 2)
	a = m.M
	b = m.StepsLeft
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if gd == 0 {
		goto b
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	f = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+84)) = uint8(gf)
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if 5 <= uint32(gg) {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(f)+32))
	gi = *(*int32)(unsafe.Add(a, uint32(f)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+52))
	m.StepsLeft = b - 1
	gk = m.T0[gj].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gh
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(ad)
	cJ = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+25)) = uint16(cJ)
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25400680
	gl = *(*int32)(unsafe.Add(a, uint32(aK)))
	q = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(q)+4020)), base.Ui32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(q)+944))
	cL = cK << 2
	O = *(*int32)(unsafe.Add(a, uint32(q)+940))
	if cK == ad {
		w = O
		goto B
	}
	gn = *(*int32)(unsafe.Add(a, uint32(O)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+12))
	if gp != 0 {
		w = O
		goto B
	}
	cM = O
	aZ = cL - 4
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ == 0 {
		goto m
	}
	cN = 4
	a0 = cM + cN
	gq = *(*int32)(unsafe.Add(a, uint32(a0)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+12))
	if gr == 0 {
		cM = a0
		aZ = aZ - cN
		goto ba
	}
	w = a0
B:
	ae = O + cL
	if w == ae {
		goto m
	}
	cO = *(*int32)(unsafe.Add(a, uint32(w)))
	gs = *(*int32)(unsafe.Add(a, uint32(cO)+1756))
	if gs == 0 {
		goto bb
	}
	cP = w
	a3 = cO
bc:
	gv = *(*int32)(unsafe.Add(a, uint32(a3)+1752))
	gw = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(q)+4020)), base.Ui32(int32(1))))
	a4 = cP
	a5 = a3
	af = gv
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(af)))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+85)))
	if gx == 1 {
		goto bd
	}
be:
	a6 = af + 4
	cR = *(*int32)(unsafe.Add(a, uint32(a5)+1752))
	if uint32(cR) <= uint32(a6) {
		goto bf
	}
bg:
	ag = a4 + 4
	a7 = a4 + 8
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == ae {
		goto n
	}
	cS = 4
	a8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	cT = ag + cS
	gA = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if gA == 0 {
		ag = cT
		a7 = a7 + cS
		goto bh
	}
	gB = *(*int32)(unsafe.Add(a, uint32(a8)+1756))
	if gB != 0 {
		goto bi
	}
	Q = a7
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == ae {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	gC = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if gC != 0 {
		goto bk
	}
bl:
	Q = Q + 4
	goto bj
l:
	cD = 1
	fV = 4020
	fW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+4020)), base.Ui32(cD)))
	fX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p)+4020)), base.Ui32(cD)))
	goto a7
k:
	fU = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(p)+4020)), base.Ui32(int32(1))))
	goto l
aY:
	aN = v
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = aN + 4
	if L == aa {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	fI = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if fI == 0 {
		aN = L
		goto D
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aO)+1756))
	if fJ == 0 {
		aN = L
		goto D
	}
	cy = L
	aP = aO
	goto aZ
a0:
	fO = *(*int32)(unsafe.Add(a, uint32(aR)+1756))
	if uint32(aS) < uint32(cz+fO<<2) {
		ab = aS
		goto A
	}
	goto a1
E:
	fT = *(*int32)(unsafe.Add(a, uint32(aW)+1752))
	aQ = cC
	aR = aW
	ab = fT
	goto A
a3:
	cC = cB - 4
	aW = aU
	goto E
a5:
	fS = *(*int32)(unsafe.Add(a, uint32(aV)+1756))
	if fS != 0 {
		cC = N
		aW = aV
		goto E
	}
	goto a6
c:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if dj != 0 {
		goto bm
	}
	dk = 127
bn:
	y = dk & 255
	hm = m.G0
	U = hm - 16
	m.G0 = U
	m.StepsLeft = b - 1
	hn = Fn914(m, 25349928, U)
	a = m.M
	b = m.StepsLeft
	if uint32(y) < 127 {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn10874(m, y, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	if cG == 0 {
		goto b
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	g = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+84)) = uint8(gP)
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if 5 <= uint32(gQ) {
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(g)+32))
	gS = *(*int32)(unsafe.Add(a, uint32(g)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+52))
	m.StepsLeft = b - 1
	gU = m.T0[gT].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = gR
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(r)
	c2 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+25)) = uint16(c2)
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25400680
	gV = *(*int32)(unsafe.Add(a, uint32(aK)))
	s = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(s)+4020)), base.Ui32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+944))
	c4 = c3 << 2
	R = *(*int32)(unsafe.Add(a, uint32(s)+940))
	if c3 == r {
		x = R
		goto F
	}
	gX = *(*int32)(unsafe.Add(a, uint32(R)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+12))
	if gY != 0 {
		x = R
		goto F
	}
	c5 = R
	bb = c4 - 4
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bb == 0 {
		goto o
	}
	c6 = 4
	bc = c5 + c6
	gZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+12))
	if g0 == 0 {
		c5 = bc
		bb = bb - c6
		goto bq
	}
	x = bc
F:
	ah = R + c4
	if x == ah {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	g1 = *(*int32)(unsafe.Add(a, uint32(c7)+1756))
	if g1 == 0 {
		goto br
	}
	c8 = x
	bf = c7
bs:
	g4 = *(*int32)(unsafe.Add(a, uint32(bf)+1752))
	g5 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(s)+4020)), base.Ui32(int32(1))))
	bg = c8
	bh = bf
	ai = g4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+85)))
	if g6 == 1 {
		goto bt
	}
bu:
	bi = ai + 4
	da = *(*int32)(unsafe.Add(a, uint32(bh)+1752))
	if uint32(da) <= uint32(bi) {
		goto bv
	}
bw:
	aj = bg + 4
	bj = bg + 8
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == ah {
		goto p
	}
	db = 4
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	dc = aj + db
	g9 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if g9 == 0 {
		aj = dc
		bj = bj + db
		goto bx
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bk)+1756))
	if ha != 0 {
		goto by
	}
	T = bj
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == ah {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(T)))
	hb = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if hb != 0 {
		goto bA
	}
bB:
	T = T + 4
	goto bz
a8:
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	m.StepsLeft = b - 1
	ga = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, aY, l2, f9)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if ga == 0 {
		goto bp
	}
	if cG == 0 {
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	cH = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+28)))
	if 5 <= uint32(gc) {
		goto a
	}
	cI = cH
	goto a9
bC:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if gJ == o {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(o)
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if cX|cY != 0 {
		goto bD
	}
	if o != 2 {
		goto q
	}
	cZ = 0
	if cW&1 == cZ {
		goto q
	}
	c0 = cZ
bE:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cX
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cY
	io = *(*int64)(unsafe.Add(a, uint32(d)+36))
	ip = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = ip
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = io
	gK = c0 & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(gK)
q:
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if gL == 0 {
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	c1 = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+28)))
	if 5 <= uint32(gN) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3710(m, l0, c1, 3)
	a = m.M
	b = m.StepsLeft
	ak = 1
	goto c
n:
	cV = 1
	gG = 4020
	gH = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(q)+4020)), base.Ui32(cV)))
	gI = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(q)+4020)), base.Ui32(cV)))
	goto bC
m:
	gF = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(q)+4020)), base.Ui32(int32(1))))
	goto n
bb:
	a1 = w
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = a1 + 4
	if P == ae {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(P)))
	gt = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if gt == 0 {
		a1 = P
		goto H
	}
	gu = *(*int32)(unsafe.Add(a, uint32(a2)+1756))
	if gu == 0 {
		a1 = P
		goto H
	}
	cP = P
	a3 = a2
	goto bc
bd:
	gy = 1
	*(*uint8)(unsafe.Add(a, uint32(cQ)+86)) = uint8(gy)
	goto be
bf:
	gz = *(*int32)(unsafe.Add(a, uint32(a5)+1756))
	if uint32(a6) < uint32(cR+gz<<2) {
		af = a6
		goto C
	}
	goto bg
I:
	gE = *(*int32)(unsafe.Add(a, uint32(ba)+1752))
	a4 = cU
	a5 = ba
	af = gE
	goto C
bi:
	cU = cT - 4
	ba = a8
	goto I
bk:
	gD = *(*int32)(unsafe.Add(a, uint32(a9)+1756))
	if gD != 0 {
		cU = Q
		ba = a9
		goto I
	}
	goto bl
bD:
	c0 = cW ^ 1
	goto bE
bF:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if hi == o {
		ak = r
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(o)
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	dg = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if dg|dh != 0 {
		goto bG
	}
	if base.B2i32(df&1 == 0)|base.B2i32(o != 2) != 0 {
		ak = r
		goto c
	}
	di = r
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = dg
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dh
	iq = *(*int64)(unsafe.Add(a, uint32(d)+36))
	ir = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = ir
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = iq
	hj = di & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(hj)
	ak = 0
	goto c
p:
	de = 1
	hf = 4020
	hg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s)+4020)), base.Ui32(de)))
	hh = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s)+4020)), base.Ui32(de)))
	goto bF
o:
	he = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(s)+4020)), base.Ui32(int32(1))))
	goto p
br:
	bd = x
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = bd + 4
	if S == ah {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(S)))
	g2 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if g2 == 0 {
		bd = S
		goto J
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(be)+1756))
	if g3 == 0 {
		bd = S
		goto J
	}
	c8 = S
	bf = be
	goto bs
bt:
	g7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c9)+86)) = uint8(g7)
	goto bu
bv:
	g8 = *(*int32)(unsafe.Add(a, uint32(bh)+1756))
	if uint32(bi) < uint32(da+g8<<2) {
		ai = bi
		goto G
	}
	goto bw
K:
	hd = *(*int32)(unsafe.Add(a, uint32(bm)+1752))
	bg = dd
	bh = bm
	ai = hd
	goto G
by:
	dd = dc - 4
	bm = bk
	goto K
bA:
	hc = *(*int32)(unsafe.Add(a, uint32(bl)+1756))
	if hc != 0 {
		dd = T
		bm = bl
		goto K
	}
	goto bB
bG:
	di = df ^ 1
	goto bH
bm:
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(hk+dj-1))))
	dk = hl
	goto bn
bI:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if dt == 0 {
		goto bJ
	}
	dB = dt
bK:
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF+dB-1))))
	am = hG
r:
	z = am & 255
	hH = m.G0
	W = hH - 16
	m.G0 = W
	m.StepsLeft = b - 1
	hI = Fn914(m, 25349928, W)
	a = m.M
	b = m.StepsLeft
	if uint32(z) < 127 {
		goto bL
	}
	m.StepsLeft = b - 1
	Fn10874(m, z, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	ds = 0
	m.StepsLeft = b - 1
	Fn10874(m, ds, ds)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	dr = 0
	m.StepsLeft = b - 1
	Fn10874(m, dr, dr)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	is = int64(*(*int32)(unsafe.Add(a, uint32(U)+8)))
	it = *(*int64)(unsafe.Add(a, uint32(U)))
	d1 = is + it*1000000000
	dl = c - -64 + y<<3
	bE = *(*int64)(unsafe.Add(a, uint32(dl)))
	if uint64(d1) < uint64(bE) {
		goto bO
	}
	av = d1
bP:
	if y != 0 {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = av
	dn = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dn == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = dn - 1
	iu = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bF = iu
bR:
	d2 = 9223372036854775807
	aw = av - bF
	if uint64(d2) <= uint64(aw) {
		goto bS
	}
	d3 = aw
bT:
	if 0 < aw {
		goto bU
	}
	d4 = aw
bV:
	if uint64(bF) < uint64(av) {
		goto bW
	}
	bG = d4
bX:
	do = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if do != 0 {
		goto bY
	}
bZ:
	*(*int64)(unsafe.Add(a, uint32(dl))) = 0
	dq = c + y<<3
	iw = *(*int64)(unsafe.Add(a, uint32(dq)+1104))
	*(*int64)(unsafe.Add(a, uint32(dq)+1104)) = iw + bG
	m.G0 = U + 16
	goto bI
bO:
	ho = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(ho)
	av = bE
	goto bP
bQ:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dm == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = dm - 1
	bF = bE
	goto bR
bS:
	d3 = d2
	goto bT
bU:
	d4 = int64(-9223372036854775807 - 1)
	goto bV
bW:
	bG = d3
	goto bX
bY:
	hp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dp = hp + do*2176 + y<<3 - 2072
	iv = *(*int64)(unsafe.Add(a, uint32(dp)))
	*(*int64)(unsafe.Add(a, uint32(dp))) = iv + bG
	goto bZ
bJ:
	bn = 127
	du = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	if du == 0 {
		am = bn
		goto r
	}
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq+du-1))))
	if hr != 128 {
		am = bn
		goto r
	}
	hs = m.G0
	h = hs - 16
	m.G0 = h
	dv = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if dv != 0 {
		goto b0
	}
	dy = 0
	m.StepsLeft = b - 1
	Fn10874(m, dy, dy)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if dA == 0 {
		am = bn
		goto r
	}
	dB = dA
	goto bK
L:
	m.StepsLeft = b - 1
	Fn10874(m, dz, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	bo = dv - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = bo
	if bo == 0 {
		goto M
	}
	bp = bo
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ht+bp-1))))
	if uint32((bq-127)&255) < 2 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = bp - 1
	if bq != 0 {
		goto b3
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	hu = Fn914(m, 25349928, h)
	a = m.M
	b = m.StepsLeft
	ix = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	d6 = 9223372036854775807
	iy = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	iz = *(*int64)(unsafe.Add(a, uint32(h)))
	d7 = iy + iz*1000000000
	ax = d7 - d5
	if uint64(d6) <= uint64(ax) {
		goto b4
	}
	d8 = ax
b5:
	if 0 < ax {
		goto b6
	}
	d9 = ax
b7:
	if uint64(d5) < uint64(d7) {
		goto b8
	}
	ea = d9
b9:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = ix + ea
	dw = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dw == 0 {
		goto ca
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hx+dw-1))))
	m.StepsLeft = b - 1
	hz = Fn914(m, 25349928, h)
	a = m.M
	b = m.StepsLeft
	iC = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	iD = *(*int64)(unsafe.Add(a, uint32(h)))
	bH = iC + iD*1000000000
	V = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if hy == 127 {
		goto cb
	}
	if V == 0 {
		goto cc
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(hA+V-1))))
	if 127 <= uint32(br) {
		dz = br
		goto L
	}
	eb = *(*int64)(unsafe.Add(a, uint32(c - -64 + br<<3)))
	if uint64(eb) <= uint64(bH) {
		goto cd
	}
	hB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(hB)
	al = V
	ay = eb
s:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	hD = 0
	*(*uint8)(unsafe.Add(a, uint32(hC+al))) = uint8(hD)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ay
	hE = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = hE + 1
ce:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if dx != 0 {
		bp = dx
		goto b2
	}
M:
	m.G0 = h + 16
	goto b1
b3:
	m.StepsLeft = b - 1
	Fn3730(m, c, bq)
	a = m.M
	b = m.StepsLeft
	goto ce
b4:
	d8 = d6
	goto b5
b6:
	d9 = int64(-9223372036854775807 - 1)
	goto b7
b8:
	ea = d8
	goto b9
ca:
	m.StepsLeft = b - 1
	hv = Fn914(m, 25349928, h)
	a = m.M
	b = m.StepsLeft
	iA = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	iB = *(*int64)(unsafe.Add(a, uint32(h)))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	al = hw
	ay = iA + iB*1000000000
	goto s
cb:
	al = V
	ay = bH
	goto s
cc:
	dz = 127
	goto L
cd:
	al = V
	ay = bH
	goto s
cf:
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if hL != 0 {
		goto d
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	if dK == 0 {
		goto d
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(hM+dK-1))))
	if hN != 128 {
		goto d
	}
	hO = m.G0
	i = hO - 16
	m.G0 = i
	dL = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if dL != 0 {
		goto cg
	}
	dO = 0
	m.StepsLeft = b - 1
	Fn10874(m, dO, dO)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	dJ = 0
	m.StepsLeft = b - 1
	Fn10874(m, dJ, dJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	dI = 0
	m.StepsLeft = b - 1
	Fn10874(m, dI, dI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	iE = int64(*(*int32)(unsafe.Add(a, uint32(W)+8)))
	iF = *(*int64)(unsafe.Add(a, uint32(W)))
	ec = iE + iF*1000000000
	dC = c - -64 + z<<3
	bI = *(*int64)(unsafe.Add(a, uint32(dC)))
	if uint64(ec) < uint64(bI) {
		goto cj
	}
	az = ec
ck:
	if z != 0 {
		goto cl
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = az
	dE = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dE == 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = dE - 1
	iG = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bJ = iG
cm:
	ed = 9223372036854775807
	aA = az - bJ
	if uint64(ed) <= uint64(aA) {
		goto cn
	}
	ee = aA
co:
	if 0 < aA {
		goto cp
	}
	ef = aA
cq:
	if uint64(bJ) < uint64(az) {
		goto cr
	}
	bK = ef
cs:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if dF != 0 {
		goto ct
	}
cu:
	*(*int64)(unsafe.Add(a, uint32(dC))) = 0
	dH = c + z<<3
	iI = *(*int64)(unsafe.Add(a, uint32(dH)+1104))
	*(*int64)(unsafe.Add(a, uint32(dH)+1104)) = iI + bK
	m.G0 = W + 16
	goto cf
cj:
	hJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(hJ)
	az = bI
	goto ck
cl:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dD == 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = dD - 1
	bJ = bI
	goto cm
cn:
	ee = ed
	goto co
cp:
	ef = int64(-9223372036854775807 - 1)
	goto cq
cr:
	bK = ee
	goto cs
ct:
	hK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dG = hK + dF*2176 + z<<3 - 2072
	iH = *(*int64)(unsafe.Add(a, uint32(dG)))
	*(*int64)(unsafe.Add(a, uint32(dG))) = iH + bK
	goto cu
d:
	m.G0 = aD + 16
	m.StepsLeft = b
	return ak
N:
	m.StepsLeft = b - 1
	Fn10874(m, dP, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	bs = dL - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = bs
	if bs == 0 {
		goto O
	}
	bt = bs
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(hP+bt-1))))
	if uint32((bu-127)&255) < 2 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = bt - 1
	if bu != 0 {
		goto cw
	}
	eg = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	hQ = Fn914(m, 25349928, i)
	a = m.M
	b = m.StepsLeft
	iJ = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	eh = 9223372036854775807
	iK = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	iL = *(*int64)(unsafe.Add(a, uint32(i)))
	ei = iK + iL*1000000000
	aB = ei - eg
	if uint64(eh) <= uint64(aB) {
		goto cx
	}
	ej = aB
cy:
	if 0 < aB {
		goto cz
	}
	ek = aB
cA:
	if uint64(eg) < uint64(ei) {
		goto cB
	}
	el = ek
cC:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = iJ + el
	dM = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dM == 0 {
		goto cD
	}
	hT = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(hT+dM-1))))
	m.StepsLeft = b - 1
	hV = Fn914(m, 25349928, i)
	a = m.M
	b = m.StepsLeft
	iO = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	iP = *(*int64)(unsafe.Add(a, uint32(i)))
	bL = iO + iP*1000000000
	X = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if hU == 127 {
		goto cE
	}
	if X == 0 {
		goto cF
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(hW+X-1))))
	if 127 <= uint32(bv) {
		dP = bv
		goto N
	}
	em = *(*int64)(unsafe.Add(a, uint32(c - -64 + bv<<3)))
	if uint64(em) <= uint64(bL) {
		goto cG
	}
	hX = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(hX)
	an = X
	aC = em
t:
	hY = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	hZ = 0
	*(*uint8)(unsafe.Add(a, uint32(hY+an))) = uint8(hZ)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aC
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = h0 + 1
cH:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if dN != 0 {
		bt = dN
		goto cv
	}
O:
	m.G0 = i + 16
	goto d
cw:
	m.StepsLeft = b - 1
	Fn3730(m, c, bu)
	a = m.M
	b = m.StepsLeft
	goto cH
cx:
	ej = eh
	goto cy
cz:
	ek = int64(-9223372036854775807 - 1)
	goto cA
cB:
	el = ej
	goto cC
cD:
	m.StepsLeft = b - 1
	hR = Fn914(m, 25349928, i)
	a = m.M
	b = m.StepsLeft
	iM = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	iN = *(*int64)(unsafe.Add(a, uint32(i)))
	hS = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	an = hS
	aC = iM + iN*1000000000
	goto t
cE:
	an = X
	aC = bL
	goto t
cF:
	dP = 127
	goto N
cG:
	an = X
	aC = bL
	goto t
}
func Fn3757(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, al, d, am, an, ao, J, c, K, v, L, ap, aq, N, O, P int32
	var k, Q, e, ar, w, C, x, as, l, n, at, y, o, R, au, z int32
	var p, j, D, av, aw, ax, E, ay, az, aA, aB, aC, f, q, aD, aE int32
	var S, aF, aG, aH, T, aI, aJ, aK, aL, aM, aN, aO, g, r, aP, aQ int32
	var U, aR, aS, aT, V, aU, aV, aW, aX, aY, aZ, a0, a1, W, h, s int32
	var a2, a3, X, a4, a5, a6, Y, a7, a8, a9, ba, bb, bc, bd, i, t int32
	var be, bf, Z, bg, bh, bi, aa, bj, bk, bl, bm, bn, bo, bp, bq, ab int32
	var A, B, u, br, bs, ac, ad, bt, F, bu, bv, bw, ae, af, bx, by int32
	var ag, ah, ai, bz, G, bA, bB, bC, H, bD, bE int32
	var aj, bF, ak int64
	_, _, _ = bw, by, bC
	I = 0
	al = m.G0
	d = al - 32
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(I)
	am = 259
	*(*uint16)(unsafe.Add(a, uint32(d)+29)) = uint16(am)
	an = 4
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25400140
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ao
	J = *(*int32)(unsafe.Add(a, uint32(l0)+3552))
	if J == I {
		goto h
	}
	c = J
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3839(m, c+1768, d+4)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(c)+1752))
	v = K
	L = K
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+1756))
	if uint32(v) < uint32(L+ap<<2) {
		goto l
	}
m:
	k = d + 4
	Q = 0
	e = *(*int32)(unsafe.Add(a, uint32(c)+1912))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1904)))
	if e != 0 {
		goto n
	}
	w = Q
o:
	C = e + w<<2
	x = C + w<<3
	if e == 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(as) {
		y = e
		o = C
		goto f
	}
	l = w<<2 + e + 8
	n = e + 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) <= uint32(l) {
		y = n
		o = l
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(at) < 2 {
		l = l + 8
		n = n + 4
		goto q
	}
	y = n
	o = l
f:
	R = c + 1896
	if o == x {
		goto b
	}
	au = m.G1
	z = au + 172
	p = y
	j = o
	D = Q
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(aw)
	if av == 0 {
		goto s
	}
	E = j + 4
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+28))
	m.StepsLeft = b - 1
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, k, E, 8479182)
	a = m.M
	b = m.StepsLeft
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(aB)
	if aA != 0 {
		A = D
		goto i
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aC&1 != 0 {
		goto t
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	if h == W {
		goto c
	}
	s = h & -1048576
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a2 == 0 {
		goto u
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h-8)))
	X = a3 & -4
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(X)))
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4)+8))))
	if a5 == 0 {
		goto c
	}
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(a6)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)+32))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if a7 == 1 {
		goto w
	}
x:
	bb = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, bb, h, bd)
	a = m.M
	b = m.StepsLeft
c:
	i = *(*int32)(unsafe.Add(a, uint32(j)))
	if i == 0 {
		goto a
	}
	t = i & -1048576
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if be == 0 {
		goto y
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i-8)))
	Z = bf & -4
z:
	bg = *(*int32)(unsafe.Add(a, uint32(Z)))
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg)+8))))
	if bh == 0 {
		goto a
	}
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(bi)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)+32))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if bj == 1 {
		goto A
	}
B:
	bn = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, bn, i, bp)
	a = m.M
	b = m.StepsLeft
a:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+1916))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(c)+1916)) = bq - ab
	A = ab
i:
	B = p + 4
	u = j + 8
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) <= uint32(u) {
		goto D
	}
	br = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(br) < 2 {
		B = B + 4
		u = u + 8
		goto C
	}
D:
	if u != x {
		p = B
		j = u
		D = A
		goto r
	}
	if A == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+1916))
	ac = bs << 2
	if 12 <= uint32(ac) {
		goto E
	}
	F = 4
F:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+1912))
	if bu == 0 {
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1904)))
	if int32(uint32(F)>>(uint(32-bv)%32)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bw = Fn3840(m, R, F, 0)
	a = m.M
	b = m.StepsLeft
b:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+1916))
	if ae == 0 {
		goto G
	}
	ah = ae << 2
	if 12 <= uint32(ah) {
		goto H
	}
	G = 4
I:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+1912))
	if bA == 0 {
		goto g
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1904)))
	if int32(uint32(G)>>(uint(32-bB)%32)) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	bC = Fn3840(m, R, G, 0)
	a = m.M
	b = m.StepsLeft
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if H == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)+196))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if bD == bE {
		c = H
		goto j
	}
h:
	m.G0 = d + 32
	m.StepsLeft = b
	return
l:
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	N = 4
	m.StepsLeft = b - 1
	Fn6441(m, aq+16, d+N)
	a = m.M
	b = m.StepsLeft
	O = v + N
	P = *(*int32)(unsafe.Add(a, uint32(c)+1752))
	if uint32(P) <= uint32(O) {
		v = O
		L = P
		goto k
	}
	goto m
n:
	w = int32(1) << (uint(32-ar) % 32)
	goto o
p:
	y = 0
	o = C
	goto f
s:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(ax)
	A = D
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	f = *(*int32)(unsafe.Add(a, uint32(E)))
	if f == 0 {
		goto d
	}
	q = f & -1048576
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if aD == 0 {
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f-8)))
	S = aE & -4
K:
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF)+8))))
	if aG == 0 {
		goto d
	}
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(aH)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)+32))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	if aI == 1 {
		goto L
	}
M:
	aM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aM, f, aO)
	a = m.M
	b = m.StepsLeft
d:
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	if g == 0 {
		goto e
	}
	r = g & -1048576
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if aP == 0 {
		goto N
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g-8)))
	U = aQ & -4
O:
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)+8))))
	if aS == 0 {
		goto e
	}
	aT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(aT)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+32))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if aU == 1 {
		goto P
	}
Q:
	aY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, aY, g, a0)
	a = m.M
	b = m.StepsLeft
e:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+1920))
	*(*int32)(unsafe.Add(a, uint32(c)+1920)) = a1 + 1
	goto a
J:
	S = q + 32
	goto K
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+68))
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if aK != aL {
		goto d
	}
	goto M
N:
	U = r + 32
	goto O
P:
	aV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+68))
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if aW != aX {
		goto e
	}
	goto Q
u:
	X = s + 32
	goto v
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+68))
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if a9 != ba {
		goto c
	}
	goto x
y:
	Z = t + 32
	goto z
A:
	bk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+68))
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if bl != bm {
		goto a
	}
	goto B
E:
	ad = 1
	bt = base.I32_div_u_s(ac|2, int32(3))
	F = ad << (uint(0-base.I32_clz(bt-ad)) % 32)
	goto F
G:
	aj = *(*int64)(unsafe.Add(a, uint32(c)+1904))
	af = *(*int32)(unsafe.Add(a, uint32(c)+1912))
	if af != 0 {
		goto R
	}
	ak = aj
S:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1920)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+1912)) = ag
	*(*int64)(unsafe.Add(a, uint32(c)+1904)) = ak&-256 + 286
	goto g
R:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+1896))
	by = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bx)+48)), base.Ui32(int32(12)<<(uint(32-base.I32_wrap_i64(aj)&255)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	bF = *(*int64)(unsafe.Add(a, uint32(c)+1904))
	ak = bF
	goto S
H:
	ai = 1
	bz = base.I32_div_u_s(ah|2, int32(3))
	G = ai << (uint(0-base.I32_clz(bz-ai)) % 32)
	goto I
}
func Fn3849(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, cl, c, J, K, cm, aI, cn, co, L, aJ, d, N, aK, O, aL int32
	var P, aM, aN, aO, aP, e, Q, aQ, o, aR, aS, cp, cq, cr, aT, cs int32
	var ct, cu, cv, aU, R, cw, p, aV, aW, w, aX, x, S, aY, aZ, T int32
	var cx, a0, a1, a2, a3, y, U, V, cy, a4, a5, a6, a7, q, W, cz int32
	var cA, h, X, cB, cC, cD, a8, Y, a9, Z, ba, bb, aa, ab, ac, ad int32
	var ae, cE, bc, bd, be, bf, bg, f, bh, af, bi, r, bj, bk, cF, cG int32
	var cH, bl, cI, cJ, cK, cL, bm, ag, cM, s, bn, bo, z, bp, A, ah int32
	var bq, br, ai, cN, bs, bt, bu, bv, B, aj, ak, cO, bw, bx, by, bz int32
	var t, al, cP, cQ, i, am, cR, C, D, E, bA, cS, bB, cT, cU, bC int32
	var bD, an, ao, bE, ap, bF, bG, bH, bI, aq, bJ, bK, ar, bL, as, at int32
	var bM, cV, cW, cX, bN, bO, bP, cY, cZ, bQ, bR, c0, au, bS, bT, c1 int32
	var bU, bV, av, aw, bW, ax, bX, bY, bZ, b0, ay, b1, b2, az, b3, aA int32
	var aB, b4, c2, j, l, n, c3, g, b5, c4, b6, F, b7, c5, aC, b8 int32
	var c6, b9, ca, cb, c7, aD, cc, c8, cd, ce, c9, da, db, dc, dd, cf int32
	var de, k int32
	var cg, df, aE, u, ch, dg, ci, dh, di, dj, dk, aF, dl, G, aG, v int64
	var cj, dm, ck, dn, do, dp, H, aH int64
	I = 0
	cl = m.G0
	c = cl - 32
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int64)(unsafe.Add(a, uint32(J)))
	K = base.I32_wrap_i64(cg)
	if cg&-4294967296 == -485331304448 {
		goto w
	}
	aI = 0
	if K == aI {
		L = aI
		goto j
	}
	m.StepsLeft = b - 1
	cn = Fn1423(m, K, c+24)
	a = m.M
	b = m.StepsLeft
	if cn == 0 {
		k = I
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = co
j:
	aJ = L * -1640531527
	if uint32(aJ) <= 1 {
		goto x
	}
	d = aJ & -2
y:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N != 0 {
		goto z
	}
	if d != 0 {
		goto k
	}
	k = I
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return k
b:
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int64)(unsafe.Add(a, uint32(c3)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aH
	if uint64(aH) < 18446743571198377984 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aH)&-1048576)))
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	b5 = c + 24
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if c4 != 1 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	F = *(*int32)(unsafe.Add(a, uint32(g)+256))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if b7 != 0 {
		goto A
	}
B:
	cb = *(*int32)(unsafe.Add(a, uint32(F)+84))
	if cb != 0 {
		goto C
	}
D:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if c9 != 0 {
		goto E
	}
l:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(dc) < uint32(dd) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 19)
	a = m.M
	b = m.StepsLeft
c:
	cf = 1
	de = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = de + cf
	k = cf
	goto a
F:
	cW = *(*int32)(unsafe.Add(a, uint32(D)))
	if cW == 1 {
		goto G
	}
	bO = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bQ = 32 - cZ
	bR = int32(1) << (uint(bQ) % 32)
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c0 != 0 {
		goto H
	}
	au = bO
I:
	if uint32(bP+cY) < uint32(int32(uint32(au*3)>>2)) {
		j = E
		l = D
		n = d
		goto b
	}
	bS = 2
	if uint32(bP) < uint32(int32(uint32(au)>>(uint(bS)%32))) {
		goto J
	}
	bT = bR
K:
	m.StepsLeft = b - 1
	c1 = Fn3850(m, l0, bT, 1)
	a = m.M
	b = m.StepsLeft
	if c1 == 2 {
		k = bO
		goto a
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bV = 32 - bU
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = int32(uint32(d) >> (uint(bU) % 32))
	bW = 2
	ax = av + aw<<(uint(bW)%32)
	bX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(bX) < uint32(bW) {
		goto L
	}
	bZ = -1
	b0 = aw
	ay = 1
	b1 = bX
	b2 = ax
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 | az
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = (b0 + ay) & int32(int64(bZ<<(uint(bV)%32))^int64(bZ))
	aB = b3 + aA<<2
	b4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(az) < uint32(b4) {
		b0 = aA
		ay = ay + az
		b1 = b4
		b2 = aB
		goto M
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	j = b3 + int32(1)<<(uint(32-c2)%32)<<2 + aA<<3
	l = aB
	n = d
	goto b
k:
	bB = 1
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	m.StepsLeft = b - 1
	cU = Fn3850(m, l0, bB<<(uint(32-cT)%32), bB)
	a = m.M
	b = m.StepsLeft
	if cU == 2 {
		goto N
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bD = 32 - bC
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = int32(uint32(d) >> (uint(bC) % 32))
	bE = 2
	ap = an + ao<<(uint(bE)%32)
	bF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(bF) < uint32(bE) {
		goto O
	}
	bH = -1
	bI = ao
	aq = 1
	bJ = bF
	bK = ap
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ | ar
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = (bI + aq) & int32(int64(bH<<(uint(bD)%32))^int64(bH))
	at = bL + as<<2
	bM = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(ar) < uint32(bM) {
		bI = as
		aq = aq + ar
		bJ = bM
		bK = at
		goto P
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	j = bL + int32(1)<<(uint(32-cV)%32)<<2 + as<<3
	l = at
	n = d
	goto b
i:
	D = base.I32_wrap_i64(int64(uint64(H) >> 32))
	E = base.I32_wrap_i64(H)
	if E != 0 {
		goto Q
	}
R:
	if d == 0 {
		goto S
	}
	if E != 0 {
		goto F
	}
	goto k
w:
	cm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = cm
	goto j
x:
	d = -2
	goto y
d:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cD)
	a8 = -1
	dk = *(*int64)(unsafe.Add(a, uint32(c)))
	Y = 1
	a9 = O
	Z = P
	ba = I
	aF = dk
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ba != 0 {
		aa = c
		G = aF
		ab = 1
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bb == 1 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb | 1
	aa = c + 8
	G = aF
	ab = 0
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = (Y + a9) & int32(int64(a8<<(uint(32-cC)%32))^int64(a8))
	ae = ac + ad<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ac != 0 {
		goto V
	}
	bc = 0
W:
	bd = ac + bc<<2 + ad<<3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if be == 0 {
		C = aa
		goto h
	}
	if be&-2 != d {
		goto e
	}
	aG = *(*int64)(unsafe.Add(a, uint32(bd)))
	if 18446743528248705024 <= uint64(aG) {
		goto X
	}
	bf = 0
Y:
	v = *(*int64)(unsafe.Add(a, uint32(J)))
	if 18446743528248705024 <= uint64(v) {
		goto Z
	}
	bg = 0
aa:
	if bf != bg {
		goto e
	}
	f = base.I32_wrap_i64(aG)
	if v&-4294967296 == -485331304448 {
		goto ab
	}
	bh = c + 8
	af = base.I32_wrap_i64(v)
	if f == af {
		C = bh
		goto h
	}
	bi = 0
	if base.B2i32(f == bi)|base.B2i32(af == bi) != 0 {
		goto e
	}
	r = 0
	bj = f & -1048576
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk == r {
		goto ac
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f-8)))
	bl = cH & 3
ad:
	if bl != 0 {
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+4)))
	if cJ&16 == 0 {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(cK-8)))
	if 1 < uint64(cj) {
		ck = cj
		goto o
	}
	al = 0
p:
	if al == 0 {
		goto e
	}
	dn = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	cP = Fn1423(m, af, c+24)
	a = m.M
	b = m.StepsLeft
	if cP == 0 {
		goto ae
	}
	do = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if dn == do {
		C = bh
		goto h
	}
e:
	Y = Y + 1
	a9 = ad
	Z = ae
	ba = ab
	aF = G
	goto T
af:
	cA = m.G0
	h = cA - 1056
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8524949
	X = h + 32
	m.StepsLeft = b - 1
	Fn3720(m, X, 8452071, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	cB = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn973(m, cB, 8631474, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = X
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	O = int32(uint32(d) >> (uint(aK) % 32))
	aL = 2
	P = N + O<<(uint(aL)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	aM = N + int32(1)<<(uint(32-aK)%32)<<(uint(aL)%32) + O<<3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	if aN == 0 {
		goto ag
	}
	if aN&-2 != d {
		goto d
	}
	aE = *(*int64)(unsafe.Add(a, uint32(aM)))
	if 18446743528248705024 <= uint64(aE) {
		goto ah
	}
	aO = 0
ai:
	u = *(*int64)(unsafe.Add(a, uint32(J)))
	if 18446743528248705024 <= uint64(u) {
		goto aj
	}
	aP = 0
ak:
	if aO != aP {
		goto d
	}
	e = base.I32_wrap_i64(aE)
	if u&-4294967296 == -485331304448 {
		goto al
	}
	Q = base.I32_wrap_i64(u)
	if e == Q {
		goto q
	}
	aQ = 0
	if base.B2i32(e == aQ)|base.B2i32(Q == aQ) != 0 {
		goto d
	}
	o = 0
	aR = e & -1048576
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == o {
		goto am
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e-8)))
	aT = cr & 3
an:
	if aT != 0 {
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+4)))
	if ct&16 == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ch = *(*int64)(unsafe.Add(a, uint32(cu-8)))
	if 1 < uint64(ch) {
		ci = ch
		goto s
	}
	W = 0
t:
	if W == 0 {
		goto d
	}
	dh = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	cz = Fn1423(m, Q, c+24)
	a = m.M
	b = m.StepsLeft
	if cz == 0 {
		goto af
	}
	di = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if dh != di {
		goto d
	}
q:
	dj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	H = dj
	goto i
ag:
	df = *(*int64)(unsafe.Add(a, uint32(c)+8))
	H = df
	goto i
ah:
	aO = base.I32_wrap_i64(int64(uint64(aE)>>32)) & 15
	goto ai
aj:
	aP = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto ak
al:
	if e == base.I32_wrap_i64(u) {
		goto q
	}
	goto d
f:
	W = q
	goto t
s:
	*(*int64)(unsafe.Add(a, uint32(c+16))) = ci
	q = 1
	goto f
r:
	if aS != 0 {
		goto ao
	}
	aU = aR + 32
ap:
	R = *(*int32)(unsafe.Add(a, uint32(aU)))
	cw = *(*int32)(unsafe.Add(a, uint32(R)+1724))
	if cw == 0 {
		goto aq
	}
	p = *(*int32)(unsafe.Add(a, uint32(R)+1720))
	aV = -2
	aW = e * -480352335
	if uint32(aW) <= 1 {
		goto ar
	}
	w = aW & aV
as:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1712)))
	x = int32(uint32(w) >> (uint(aX) % 32))
	S = *(*int32)(unsafe.Add(a, uint32(p+x<<2)))
	if S == 0 {
		q = o
		goto f
	}
	aY = 32 - aX
	if p != 0 {
		goto at
	}
	aZ = 0
au:
	T = p + aZ<<2
	if w == S&-2 {
		goto av
	}
aw:
	a0 = -1
	a1 = int32(int64(a0<<(uint(aY)%32)) ^ int64(a0))
	a2 = a1 & (x + 1)
	a3 = *(*int32)(unsafe.Add(a, uint32(p+a2<<2)))
	if a3 == 0 {
		q = o
		goto f
	}
	y = a2
	U = a3
	V = 2
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == U&-2 {
		goto ay
	}
az:
	a4 = (y + V) & a1
	a5 = *(*int32)(unsafe.Add(a, uint32(p+a4<<2)))
	if a5 != 0 {
		y = a4
		U = a5
		V = V + 1
		goto ax
	}
	q = o
	goto f
am:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp<<2)+uint32(_consts[18])))
	aT = cq
	goto an
ao:
	cv = *(*int32)(unsafe.Add(a, uint32(e-8)))
	aU = cv & -4
	goto ap
aq:
	W = 0
	goto t
ar:
	w = aV
	goto as
at:
	aZ = int32(1) << (uint(aY) % 32)
	goto au
u:
	if uint32(a7) < 2 {
		q = o
		goto f
	}
	dg = *(*int64)(unsafe.Add(a, uint32(T+a6<<4)+8))
	ci = dg
	goto s
av:
	cx = *(*int32)(unsafe.Add(a, uint32(T+x<<4)))
	if cx == e {
		a6 = x
		a7 = S
		goto u
	}
	goto aw
ay:
	cy = *(*int32)(unsafe.Add(a, uint32(T+y<<4)))
	if cy == e {
		a6 = y
		a7 = U
		goto u
	}
	goto az
h:
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	dp = *(*int64)(unsafe.Add(a, uint32(C)))
	H = dp
	goto i
ae:
	cQ = m.G0
	i = cQ - 1056
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 8524949
	am = i + 32
	m.StepsLeft = b - 1
	Fn3720(m, am, 8452071, i+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	cR = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn973(m, cR, 8631474, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = am
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dl = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aa = c
	G = dl
	ab = 1
	goto m
V:
	bc = int32(1) << (uint(32-cE) % 32)
	goto W
X:
	bf = base.I32_wrap_i64(int64(uint64(aG)>>32)) & 15
	goto Y
Z:
	bg = base.I32_wrap_i64(int64(uint64(v)>>32)) & 15
	goto aa
ab:
	if f != base.I32_wrap_i64(v) {
		goto e
	}
	C = c + 8
	goto h
g:
	al = t
	goto p
o:
	*(*int64)(unsafe.Add(a, uint32(c+16))) = ck
	t = 1
	goto g
n:
	if bk != 0 {
		goto aA
	}
	bm = bj + 32
aB:
	ag = *(*int32)(unsafe.Add(a, uint32(bm)))
	cM = *(*int32)(unsafe.Add(a, uint32(ag)+1724))
	if cM == 0 {
		goto aC
	}
	s = *(*int32)(unsafe.Add(a, uint32(ag)+1720))
	bn = -2
	bo = f * -480352335
	if uint32(bo) <= 1 {
		goto aD
	}
	z = bo & bn
aE:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1712)))
	A = int32(uint32(z) >> (uint(bp) % 32))
	ah = *(*int32)(unsafe.Add(a, uint32(s+A<<2)))
	if ah == 0 {
		t = r
		goto g
	}
	bq = 32 - bp
	if s != 0 {
		goto aF
	}
	br = 0
aG:
	ai = s + br<<2
	if z == ah&-2 {
		goto aH
	}
aI:
	bs = -1
	bt = int32(int64(bs<<(uint(bq)%32)) ^ int64(bs))
	bu = bt & (A + 1)
	bv = *(*int32)(unsafe.Add(a, uint32(s+bu<<2)))
	if bv == 0 {
		t = r
		goto g
	}
	B = bu
	aj = bv
	ak = 2
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == aj&-2 {
		goto aK
	}
aL:
	bw = (B + ak) & bt
	bx = *(*int32)(unsafe.Add(a, uint32(s+bw<<2)))
	if bx != 0 {
		B = bw
		aj = bx
		ak = ak + 1
		goto aJ
	}
	t = r
	goto g
ac:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF<<2)+uint32(_consts[18])))
	bl = cG
	goto ad
aA:
	cL = *(*int32)(unsafe.Add(a, uint32(f-8)))
	bm = cL & -4
	goto aB
aC:
	al = 0
	goto p
aD:
	z = bn
	goto aE
aF:
	br = int32(1) << (uint(bq) % 32)
	goto aG
v:
	if uint32(bz) < 2 {
		t = r
		goto g
	}
	dm = *(*int64)(unsafe.Add(a, uint32(ai+by<<4)+8))
	ck = dm
	goto o
aH:
	cN = *(*int32)(unsafe.Add(a, uint32(ai+A<<4)))
	if cN == f {
		by = A
		bz = ah
		goto v
	}
	goto aI
aK:
	cO = *(*int32)(unsafe.Add(a, uint32(ai+B<<4)))
	if cO == f {
		by = B
		bz = aj
		goto v
	}
	goto aL
Q:
	bA = 1
	cS = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(bA) < uint32(cS) {
		k = bA
		goto a
	}
	goto R
S:
	k = 0
	goto a
N:
	k = 0
	goto a
O:
	if an != 0 {
		goto aM
	}
	bG = 0
aN:
	j = an + bG<<2 + ao<<3
	l = ap
	n = d
	goto b
aM:
	bG = int32(1) << (uint(bD) % 32)
	goto aN
G:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cX - bN
	j = E
	l = D
	n = d | bN
	goto b
H:
	au = bR
	goto I
J:
	bT = bS << (uint(bQ) % 32)
	goto K
L:
	if av != 0 {
		goto aO
	}
	bY = 0
aP:
	j = av + bY<<2 + aw<<3
	l = ax
	n = d
	goto b
aO:
	bY = int32(1) << (uint(bV) % 32)
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	c5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aC = c5
	b8 = b7 << 2
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(b6-c6) <= 1048575 {
		goto c
	}
	b9 = 4
	ca = b8 - b9
	if ca != 0 {
		aC = aC + b9
		b8 = ca
		goto aR
	}
	goto B
C:
	c7 = *(*int32)(unsafe.Add(a, uint32(F)+80))
	aD = c7
	cc = cb << 2
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(b6-c8) <= 1048575 {
		goto c
	}
	cd = 4
	ce = cc - cd
	if ce != 0 {
		aD = aD + cd
		cc = ce
		goto aS
	}
	goto D
E:
	m.StepsLeft = b - 1
	da = Fn1535(m, g, g+28)
	a = m.M
	b = m.StepsLeft
	if da == 0 {
		goto aQ
	}
	goto l
	goto l
}
func Fn4254(m *base.Module, l0 int32, l1 int32) int32 {
	aa := m.StepsLeft
	a := m.M
	var aJ, cP, e, cQ, cR, cS, D, E, f, aK, cT, aL, am, cU, aM, an int32
	var aN, ab, ao, ap, aO, aP, aq, aQ, cV, cW, aR, aS, aT, aU, aV, cX int32
	var aW, F, O, ar, aX, as, aY, aZ, a0, at, a1, au, a2, av, a3, a4 int32
	var a5, a6, a7, cY, ac, a8, ad, cZ, c0, c1, ae, c2, c3, a9, c4, ba int32
	var G, af, c5, c6, c7, bb, bc, bd, be, bf, c8, c9, bg, P, H, c int32
	var g, ag, Q, R, s, aw, bh, bi, bj, da, bk, bl, bm, bn, bo, bp int32
	var bq, db, br, h, i, t, ax, bs, bt, dc, bu, bv, bw, dd, bx, ay int32
	var by, bz, bA, j, u, k, az, bB, bC, de, bD, bE, bF, df, bG, aA int32
	var bH, bI, bJ, v, w, S, aB, bK, bL, dg, dh, di, bM, bN, bO, bP int32
	var T, ah, bQ, bR, bS, I, dj, dk, bT, bU, bV, bW, dl, bX, bY, ai int32
	var l, dm, dn, do, dp, x, J, bZ, dq, aC, dr, ds, dt, b0, du, dv int32
	var U, K, d, n, aj, V, W, y, aD, b1, b2, b3, dw, b4, b5, b6 int32
	var b7, b8, b9, ca, dx, cb, o, p, z, aE, cc, cd, dy, ce, cf, cg int32
	var dz, ch, aF, ci, cj, ck, q, A, r, aG, cl, cm, dA, cn, co, cp int32
	var dB, cq, aH, cr, cs, ct, B, C, X, aI, cu, cv, dC, dD, dE, cw int32
	var cx, cy, cz, Y, ak, cA, cB, cC, L, dF, dG, cD, cE, cF, cG, dH int32
	var cH, cI, al, cJ, dI, dJ, N, Z, dK, dL, dM, cK, dN, cL, cM, cN int32
	var cO, dO, dP, dQ, b int32
	aJ = 0
	cP = m.G0
	e = cP - 16
	m.G0 = e
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if cQ != 123 {
		goto q
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if cR&144 == 0 {
		goto u
	}
v:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	E = D - 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if D < f {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	am = f + 1
x:
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(cU)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = am
	aM = am
	an = 2097152
y:
	aO = an - 48
	aP = aM
	aq = an
z:
	aQ = aO | 32
	if uint32(aQ-55) < 4294967290 {
		G = f
		af = aq
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aR = aQ - 39
	aS = aP
	aT = aq
	aU = cW
	aV = cV
A:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	aW = aR
	F = aS
	O = aT
	ar = cX
	aX = aJ
B:
	aa--
	if aa < 0 {
		aa = base.StepsOut(m, aa)
	}
	as = aX<<4 + aW
	if 1114111 < uint32(as) {
		G = f
		af = O
		goto d
	}
	if f <= F {
		goto C
	}
	if uint32(e) < uint32(aU) {
		goto D
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(F+aV))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aY
	aZ = F + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aZ
	a0 = aZ
	at = aY
	a1 = ar
E:
	au = at - 48
	if 10 <= uint32(au) {
		goto F
	}
	av = au
G:
	if 0 <= av {
		aW = av
		F = a0
		O = at
		ar = a1
		aX = as
		goto B
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if a8 != 125 {
		G = ac
		af = a8
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ad < ac {
		goto H
	}
	c4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(c4)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ac + ba
	b = ba
a:
	m.G0 = e + 16
	m.StepsLeft = aa
	return b
q:
	P = m.G0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = c + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aw = s - 48
	if 10 <= uint32(aw) {
		goto I
	}
	bi = aw
J:
	if H < c {
		goto K
	}
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(db)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	br = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = br
	h = g
	i = br
	t = ag
e:
	ax = i - 48
	if 10 <= uint32(ax) {
		goto L
	}
	bt = ax
M:
	if c <= h {
		goto N
	}
	if uint32(R) <= uint32(P) {
		goto O
	}
	if t&1 != 0 {
		goto P
	}
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dd)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	bx = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bx
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(ay)
	by = -1
	if 65535 < uint32(i) {
		goto Q
	}
	bz = by
R:
	if i == 2097152 {
		goto S
	}
	bA = bz
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bA + h
	j = c
	u = ay
	k = bx
f:
	az = k - 48
	if 10 <= uint32(az) {
		goto U
	}
	bC = az
V:
	if c <= j {
		goto W
	}
	if uint32(R) <= uint32(P) {
		goto X
	}
	if u&1 != 0 {
		goto Y
	}
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(df)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	bG = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bG
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aA)
	bH = -1
	if 65535 < uint32(k) {
		goto Z
	}
	bI = bH
aa:
	if k == 2097152 {
		goto ab
	}
	bJ = bI
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bJ + j
	v = c
	w = bG
	S = aA
g:
	aB = w - 48
	if 10 <= uint32(aB) {
		goto ad
	}
	bL = aB
ae:
	if c <= v {
		goto af
	}
	if uint32(R) <= uint32(P) {
		goto ag
	}
	if S&1 != 0 {
		goto h
	}
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(di)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bM)
	bN = -1
	if 65535 < uint32(w) {
		goto ah
	}
	bO = bN
ai:
	if w == 2097152 {
		goto aj
	}
	bP = bO
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bP + v
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bL + (bC+(bt+bi<<4)<<4)<<4
	bY = 1
al:
	ai = bY
i:
	if ai == 0 {
		b = aJ
		goto a
	}
	l = 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if dm&144 == 0 {
		goto am
	}
an:
	do = *(*int32)(unsafe.Add(a, uint32(l1)))
	if do&-1024 != 55296 {
		b = l
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if dp != 92 {
		b = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if J <= x {
		N = J
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+x))))
	if dq != 117 {
		N = J
		goto j
	}
	aC = x + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aC
	if aC < J {
		goto ao
	}
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dv)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = J + 1
k:
	U = m.G0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = d + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aD = y - 48
	if 10 <= uint32(aD) {
		goto ap
	}
	b2 = aD
aq:
	if K < d {
		goto ar
	}
	dx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dx)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	cb = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cb
	o = n
	p = cb
	z = aj
l:
	aE = p - 48
	if 10 <= uint32(aE) {
		goto as
	}
	cd = aE
at:
	if d <= o {
		goto au
	}
	if uint32(W) <= uint32(U) {
		goto av
	}
	if z&1 != 0 {
		goto aw
	}
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dz)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	ch = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ch
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aF)
	ci = -1
	if 65535 < uint32(p) {
		goto ax
	}
	cj = ci
ay:
	if p == 2097152 {
		goto az
	}
	ck = cj
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ck + o
	q = d
	A = aF
	r = ch
m:
	aG = r - 48
	if 10 <= uint32(aG) {
		goto aB
	}
	cm = aG
aC:
	if d <= q {
		goto aD
	}
	if uint32(W) <= uint32(U) {
		goto aE
	}
	if A&1 != 0 {
		goto aF
	}
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dB)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	cq = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cq
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aH)
	cr = -1
	if 65535 < uint32(r) {
		goto aG
	}
	cs = cr
aH:
	if r == 2097152 {
		goto aI
	}
	ct = cs
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ct + q
	B = d
	C = cq
	X = aH
n:
	aI = C - 48
	if 10 <= uint32(aI) {
		goto aK
	}
	cv = aI
aL:
	if d <= B {
		goto aM
	}
	if uint32(W) <= uint32(U) {
		goto aN
	}
	if X&1 != 0 {
		goto o
	}
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dE)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	cw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cw
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cw)
	cx = -1
	if 65535 < uint32(C) {
		goto aO
	}
	cy = cx
aP:
	if C == 2097152 {
		goto aQ
	}
	cz = cy
aR:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cz + B
o:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = cv + (cm+(cd+b2<<4)<<4)<<4
	cI = 1
aS:
	al = cI
p:
	if al == 0 {
		goto s
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cJ&-1024 != 56320 {
		goto s
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cJ + dI<<10&67107840 - 56613888
	b = l
	goto a
u:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if cS&1 == 0 {
		goto q
	}
	goto v
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = E
	c5 = base.B2i32(E < G)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(c5)
	if E < G {
		goto aT
	}
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = G + 1
	b = bg
	goto a
aU:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aN+D))))
	ao = D + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ab
	ap = ab - 48
	if uint32(ap) < 10 {
		aR = ap
		aS = ao
		aT = ab
		aU = aK
		aV = aN
		goto A
	}
	aO = ap
	aP = ao
	aq = ab
	goto z
w:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aK) <= uint32(e) {
		goto aU
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if cT != 0 {
		aM = D
		an = 123
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aL
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aL)
	am = f
	goto x
t:
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(cY)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	goto r
aV:
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a3
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(a3)
	a4 = -1
	if 65535 < uint32(O) {
		goto aW
	}
	a5 = a4
aX:
	if O == 2097152 {
		goto aY
	}
	a6 = a5
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a6 + F
	a7 = f
	goto t
C:
	a7 = f + 1
	goto t
D:
	if ar&1 == 0 {
		goto aV
	}
	a0 = F
	at = O
	a1 = 1
	goto E
F:
	a2 = au | 32
	if 5 < uint32(a2-49) {
		goto r
	}
	av = a2 - 39
	goto G
aW:
	a5 = -2
	goto aX
aY:
	a6 = a4
	goto aZ
H:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(e) < uint32(cZ)) {
		c2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2+ad))))
		a9 = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ad + a9
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c3
		b = a9
		goto a
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if c0 == 0 {
		c1 = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(c1)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ac
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		ae = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
		*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(ae)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad - ae
		b = ae
		goto a
	}
	b = 1
	goto a
aT:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(e) < uint32(c6)) {
		c8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8+E))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = D
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c9
		b = 0
		goto a
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if c7 != 0 {
		goto a0
	}
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bc
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bc)
	bd = -1
	if 65535 < uint32(af) {
		goto a1
	}
	be = bd
a2:
	if af == 2097152 {
		goto a3
	}
	bf = be
a4:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bf + E
	b = bb
	goto a
a0:
	b = 0
	goto a
a1:
	be = -2
	goto a2
a3:
	bf = bd
	goto a4
b:
	bQ = -1
	if 65535 < uint32(s) {
		goto a5
	}
	bR = bQ
a6:
	if s == 2097152 {
		goto a7
	}
	bS = bR
a8:
	I = bS + H
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = I
	dj = base.B2i32(I < c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dj)
	if I < c {
		goto a9
	}
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	ai = bX
	goto i
I:
	bh = aw | 32
	if 6 <= uint32(bh-49) {
		T = s
		ah = ag
		goto b
	}
	bi = bh - 39
	goto J
K:
	if !(uint32(P) < uint32(R)) {
		bp = int32(*(*uint8)(unsafe.Add(a, uint32(H+Q))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bp
		bq = H + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bq
		h = bq
		i = bp
		t = ag
		goto e
	}
	bj = 1
	if ag&bj != 0 {
		h = H
		i = s
		t = bj
		goto e
	}
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(da)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	bk = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bk
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bl
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bl)
	bm = -1
	if 65535 < uint32(s) {
		goto ba
	}
	bn = bm
bb:
	if s == 2097152 {
		goto bc
	}
	bo = bn
bd:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bo + H
	h = c
	i = bk
	t = 1
	goto e
ba:
	bn = -2
	goto bb
bc:
	bo = bm
	goto bd
L:
	bs = ax | 32
	if !(5 < uint32(bs-49)) {
		bt = bs - 39
		goto M
	}
	T = i
	ah = t
	goto b
N:
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	bu = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bu
	j = g
	u = t
	k = bu
	goto f
O:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(h+Q))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bv
	bw = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bw
	j = bw
	u = t
	k = bv
	goto f
P:
	j = h
	u = 1
	k = i
	goto f
Q:
	bz = -2
	goto R
S:
	bA = by
	goto T
U:
	bB = az | 32
	if !(5 < uint32(bB-49)) {
		bC = bB - 39
		goto V
	}
	T = k
	ah = u
	goto b
W:
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(de)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	bD = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bD
	v = g
	w = bD
	S = u
	goto g
X:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(j+Q))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bE
	bF = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bF
	v = bF
	w = bE
	S = u
	goto g
Y:
	v = j
	w = k
	S = 1
	goto g
Z:
	bI = -2
	goto aa
ab:
	bJ = bH
	goto ac
ad:
	bK = aB | 32
	if !(5 < uint32(bK-49)) {
		bL = bK - 39
		goto ae
	}
	T = w
	ah = S
	goto b
af:
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	goto h
ag:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(v+Q))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dh
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = v + 1
	goto h
ah:
	bO = -2
	goto ai
aj:
	bP = bN
	goto ak
a5:
	bR = -2
	goto a6
a7:
	bS = bQ
	goto a8
a9:
	if !(uint32(P) < uint32(R)) {
		dl = int32(*(*uint8)(unsafe.Add(a, uint32(I+Q))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dl
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = I + 1
		ai = 0
		goto i
	}
	if ah&1 != 0 {
		bY = 0
		goto al
	}
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dk)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bT
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bT)
	bU = -1
	if 65535 < uint32(T) {
		goto be
	}
	bV = bU
bf:
	if T == 2097152 {
		goto bg
	}
	bW = bV
bh:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bW + I
	ai = 0
	goto i
be:
	bV = -2
	goto bf
bg:
	bW = bU
	goto bh
am:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if dn&1 == 0 {
		b = l
		goto a
	}
	goto an
j:
	Z = x - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = Z
	dK = base.B2i32(Z < N)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dK)
	if Z < N {
		goto bi
	}
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dQ)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = N + 1
	b = l
	goto a
ao:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(e) < uint32(dr)) {
		du = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+aC))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = du
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x + 2
		goto k
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ds != 0 {
		goto k
	}
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dt)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b0
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(b0)
	goto k
s:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	N = dJ
	goto j
c:
	cA = -1
	if 65535 < uint32(y) {
		goto bj
	}
	cB = cA
bk:
	if y == 2097152 {
		goto bl
	}
	cC = cB
bm:
	L = cC + K
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = L
	dF = base.B2i32(L < d)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dF)
	if L < d {
		goto bn
	}
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	al = cH
	goto p
ap:
	b1 = aD | 32
	if 6 <= uint32(b1-49) {
		Y = y
		ak = aj
		goto c
	}
	b2 = b1 - 39
	goto aq
ar:
	if !(uint32(U) < uint32(W)) {
		b9 = int32(*(*uint8)(unsafe.Add(a, uint32(K+V))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b9
		ca = K + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ca
		o = ca
		p = b9
		z = aj
		goto l
	}
	b3 = 1
	if aj&b3 != 0 {
		o = K
		p = y
		z = b3
		goto l
	}
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dw)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	b4 = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b4
	b5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b5
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(b5)
	b6 = -1
	if 65535 < uint32(y) {
		goto bo
	}
	b7 = b6
bp:
	if y == 2097152 {
		goto bq
	}
	b8 = b7
br:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b8 + K
	o = d
	p = b4
	z = 1
	goto l
bo:
	b7 = -2
	goto bp
bq:
	b8 = b6
	goto br
as:
	cc = aE | 32
	if !(5 < uint32(cc-49)) {
		cd = cc - 39
		goto at
	}
	Y = p
	ak = z
	goto c
au:
	dy = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dy)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	ce = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ce
	q = n
	A = z
	r = ce
	goto m
av:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(o+V))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cf
	cg = o + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cg
	q = cg
	A = z
	r = cf
	goto m
aw:
	q = o
	A = 1
	r = p
	goto m
ax:
	cj = -2
	goto ay
az:
	ck = ci
	goto aA
aB:
	cl = aG | 32
	if !(5 < uint32(cl-49)) {
		cm = cl - 39
		goto aC
	}
	Y = r
	ak = A
	goto c
aD:
	dA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dA)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	cn = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cn
	B = n
	C = cn
	X = A
	goto n
aE:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(q+V))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = co
	cp = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cp
	B = cp
	C = co
	X = A
	goto n
aF:
	B = q
	C = r
	X = 1
	goto n
aG:
	cs = -2
	goto aH
aI:
	ct = cr
	goto aJ
aK:
	cu = aI | 32
	if !(5 < uint32(cu-49)) {
		cv = cu - 39
		goto aL
	}
	Y = C
	ak = X
	goto c
aM:
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dC)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	goto o
aN:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(B+V))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dD
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = B + 1
	goto o
aO:
	cy = -2
	goto aP
aQ:
	cz = cx
	goto aR
bj:
	cB = -2
	goto bk
bl:
	cC = cA
	goto bm
bn:
	if !(uint32(U) < uint32(W)) {
		dH = int32(*(*uint8)(unsafe.Add(a, uint32(L+V))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dH
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = L + 1
		al = 0
		goto p
	}
	if ak&1 != 0 {
		cI = 0
		goto aS
	}
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dG)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	cD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cD
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cD)
	cE = -1
	if 65535 < uint32(Y) {
		goto bs
	}
	cF = cE
bt:
	if Y == 2097152 {
		goto bu
	}
	cG = cF
bv:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cG + L
	al = 0
	goto p
bs:
	cF = -2
	goto bt
bu:
	cG = cE
	goto bv
bi:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(e) < uint32(dL)) {
		dO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO+Z))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dP
		b = l
		goto a
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if dM != 0 {
		b = l
		goto a
	}
	cK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cK
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cK)
	dN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dN)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = N
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	cM = -1
	if 65535 < uint32(cL) {
		goto bw
	}
	cN = cM
bx:
	if cL == 2097152 {
		goto by
	}
	cO = cN
bz:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cO + Z
	b = l
	goto a
bw:
	cN = -2
	goto bx
by:
	cO = cM
	goto bz
}
func Fn4374(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var ap, e, s, aq, ar, as, f, L, at, l, au, N, F, av, n, aw int64
	var ax, ay, az, aA, aB, O, t, aC, aD, P, Q, aE, u, R, aF, aG int64
	var S, aH, T, v, d, aI, G, o, aJ, c, aK, aL, aM, aN, aO, H int64
	var U, w, aP, aQ, V, W, aR, x, X, aS, aT, Y, aU, aV, aW, aX int64
	var aY, aZ, Z, a0, a1, a2, a3, aa, y, a4, a5, ab, ac, a6, z, ad int64
	var a7, a8, ae, a9, af, p, bC, I, ag, ba, ah, bb, A, bc, ai, aj int64
	var bd, q, be, bf, bg, bh, bi, ak, B, bj, bk, al, bl, bm, C, am int64
	var bn, bo, bp, an, J, bq, br, g, r, bs, D, ao, bt, bu, E, bv int64
	var bw, bx, K, by, bz, bA, bB, h, i, j, k int64
	var bD, bE int32
	_ = bD
	ap = 0
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if e == ap {
		goto d
	}
	af = *(*int64)(unsafe.Add(b, uint32(l1)))
	p = base.I64_clz(e)
	bE = base.B2i32(p == 0)
	if bE == 0 {
		goto e
	}
	I = e
f:
	ag = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	ba = int64(uint64(ag) >> 1)
	if uint64(ba) < uint64(I) {
		goto g
	}
	an = -1
h:
	J = 0
	if p == 0 {
		goto i
	}
	bq = int64(uint64(an) >> (uint(64-p) % 64))
j:
	br = bq<<1 | int64(uint64(an<<(uint(p)%64))>>63)
	g = br - base.I64_extend_i32_u(base.B2i32(br != 0))
	r = *(*int64)(unsafe.Add(b, uint32(l2)))
	bs = g * r
	D = af - bs
	ao = 4294967295
	bt = g & ao
	bu = r & ao
	E = 32
	bv = int64(uint64(g) >> (uint(E) % 64))
	bw = int64(uint64(bt*bu)>>(uint(E)%64)) + bu*bv
	bx = int64(uint64(r) >> (uint(E) % 64))
	K = ag - base.I64_extend_i32_u(base.B2i32(uint64(af) < uint64(bs))) - (int64(uint64(bw)>>(uint(E)%64)) + (bv*bx + g*e) + int64(uint64(bt*bx+bw&ao)>>(uint(E)%64)))
	if e != K {
		goto k
	}
	if uint64(r) <= uint64(D) {
		goto b
	}
	h = e
	i = D
	j = g
	k = J
a:
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = h
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = i
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(l0))) = j
	m.StepsLeft = a
	return
c:
	bB = 0
	h = bB
	i = bz
	j = bA
	k = bB
	goto a
d:
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if s == 0 {
		goto l
	}
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	if uint64(s) < uint64(f) {
		goto m
	}
	if f == 0 {
		goto n
	}
	v = 0
	d = base.I64_clz(f)
	aI = v - d
	bD = base.B2i32(d == v)
	if d == v {
		goto o
	}
	G = int64(uint64(s) >> (uint(aI) % 64))
p:
	o = f << (uint(d) % 64)
	aJ = 32
	c = int64(uint64(o) >> (uint(aJ) % 64))
	aK = base.I64_div_u_s(G, c)
	aL = s << (uint(d) % 64)
	aM = 4294967295
	aN = aL & aM
	aO = int64(uint64(aL) >> (uint(aJ) % 64))
	H = o & aM
	U = G - aK*c
	w = aK
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(w) <= 4294967295)&base.B2i32(uint64(w*H) <= uint64(U<<32|aO)) == 0 {
		goto r
	}
	V = w
s:
	W = G<<32 | aO - V*o
	aR = base.I64_div_u_s(W, c)
	x = aR
	X = W - aR*c
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(x) <= 4294967295)&base.B2i32(uint64(x*H) <= uint64(X<<32|aN)) == 0 {
		goto u
	}
	Y = x
v:
	aU = 32
	aV = Y + V<<(uint(aU)%64)
	aW = int64(uint64(W<<(uint(aU)%64)|aN-Y*o) >> (uint(d) % 64))
	if uint64(f) <= uint64(aW) {
		goto w
	}
	aY = *(*int64)(unsafe.Add(b, uint32(l1)))
	if d == v {
		goto x
	}
	aZ = int64(uint64(aY) >> (uint(aI) % 64))
y:
	Z = aW<<(uint(d)%64) | aZ
	a0 = base.I64_div_u_s(Z, c)
	a1 = aY << (uint(d) % 64)
	a2 = a1 & 4294967295
	a3 = int64(uint64(a1) >> 32)
	aa = Z - a0*c
	y = a0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(y) <= 4294967295)&base.B2i32(uint64(y*H) <= uint64(aa<<32|a3)) == 0 {
		goto A
	}
	ab = y
B:
	ac = Z<<32 | a3 - ab*o
	a6 = base.I64_div_u_s(ac, c)
	z = a6
	ad = ac - a6*c
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(z) <= 4294967295)&base.B2i32(uint64(z*H) <= uint64(ad<<32|a2)) == 0 {
		goto D
	}
	ae = z
E:
	a9 = 32
	h = 0
	i = int64(uint64(ac<<(uint(a9)%64)|a2-ae*o) >> (uint(d) % 64))
	j = ae + ab<<(uint(a9)%64)
	k = aV
	goto a
l:
	aq = *(*int64)(unsafe.Add(b, uint32(l1)))
	ar = *(*int64)(unsafe.Add(b, uint32(l2)))
	as = base.I64_div_u_s(aq, ar)
	bz = aq - as*ar
	bA = as
	goto c
m:
	L = 0
	at = *(*int64)(unsafe.Add(b, uint32(l1)))
	l = base.I64_clz(f)
	if l == L {
		goto F
	}
	au = int64(uint64(at) >> (uint(L-l) % 64))
G:
	N = au | s<<(uint(l)%64)
	F = f << (uint(l) % 64)
	av = 32
	n = int64(uint64(F) >> (uint(av) % 64))
	aw = base.I64_div_u_s(N, n)
	ax = at << (uint(l) % 64)
	ay = 4294967295
	az = ax & ay
	aA = int64(uint64(ax) >> (uint(av) % 64))
	aB = F & ay
	O = N - aw*n
	t = aw
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(t) <= 4294967295)&base.B2i32(uint64(t*aB) <= uint64(O<<32|aA)) == 0 {
		goto I
	}
	P = t
J:
	Q = N<<32 | aA - P*F
	aE = base.I64_div_u_s(Q, n)
	u = aE
	R = Q - aE*n
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(u) <= 4294967295)&base.B2i32(uint64(u*aB) <= uint64(R<<32|az)) == 0 {
		goto L
	}
	S = u
M:
	aH = 32
	bz = int64(uint64(Q<<(uint(aH)%64)|az-S*F) >> (uint(l) % 64))
	bA = S + P<<(uint(aH)%64)
	goto c
F:
	au = L
	goto G
I:
	aC = t - 1
	aD = O + n
	if uint64(aD) < 4294967296 {
		O = aD
		t = aC
		goto H
	}
	P = aC
	goto J
L:
	aF = u - 1
	aG = R + n
	if uint64(aG) < 4294967296 {
		u = aF
		R = aG
		goto K
	}
	S = aF
	goto M
n:
	T = -1
	h = ap
	i = T
	j = T
	k = T
	goto a
o:
	G = v
	goto p
r:
	aP = w - 1
	aQ = U + c
	if uint64(aQ) < 4294967296 {
		U = aQ
		w = aP
		goto q
	}
	V = aP
	goto s
u:
	aS = x - 1
	aT = c + X
	if uint64(aT) < 4294967296 {
		x = aS
		X = aT
		goto t
	}
	Y = aS
	goto v
w:
	aX = -1
	h = 0
	i = aX
	j = aX
	k = aV
	goto a
x:
	aZ = 0
	goto y
A:
	a4 = y - 1
	a5 = aa + c
	if uint64(a5) < 4294967296 {
		aa = a5
		y = a4
		goto z
	}
	ab = a4
	goto B
D:
	a7 = z - 1
	a8 = c + ad
	if uint64(a8) < 4294967296 {
		z = a7
		ad = a8
		goto C
	}
	ae = a7
	goto E
e:
	bC = *(*int64)(unsafe.Add(b, uint32(l2)))
	I = e<<(uint(p)%64) | int64(uint64(int64(uint64(bC)>>1))>>(uint(p^-1)%64))
	goto f
g:
	ah = 0
	bb = ag<<63 | int64(uint64(af)>>1)
	A = base.I64_clz(I)
	if A == ah {
		goto N
	}
	bc = int64(uint64(bb) >> (uint(ah-A) % 64))
O:
	ai = bc | ba<<(uint(A)%64)
	aj = I << (uint(A) % 64)
	bd = 32
	q = int64(uint64(aj) >> (uint(bd) % 64))
	be = base.I64_div_u_s(ai, q)
	bf = bb << (uint(A) % 64)
	bg = 4294967295
	bh = int64(uint64(bf) >> (uint(bd) % 64))
	bi = aj & bg
	ak = ai - be*q
	B = be
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(B) <= 4294967295)&base.B2i32(uint64(B*bi) <= uint64(ak<<32|bh)) == 0 {
		goto Q
	}
	al = B
R:
	bl = ai<<32 | bh - al*aj
	bm = base.I64_div_u_s(bl, q)
	C = bm
	am = bl - bm*q
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(C) <= 4294967295)&base.B2i32(uint64(C*bi) <= uint64(am<<32|bf&bg)) == 0 {
		goto T
	}
	bp = C
U:
	an = bp + al<<32
	goto h
N:
	bc = ah
	goto O
Q:
	bj = B - 1
	bk = ak + q
	if uint64(bk) < 4294967296 {
		ak = bk
		B = bj
		goto P
	}
	al = bj
	goto R
T:
	bn = C - 1
	bo = am + q
	if uint64(bo) < 4294967296 {
		C = bn
		am = bo
		goto S
	}
	bp = bn
	goto U
i:
	bq = J
	goto j
b:
	if uint64(D) < uint64(r) {
		goto V
	}
	by = 0
W:
	h = by - e + K
	i = D - r
	j = g + 1
	k = J
	goto a
k:
	if uint64(e) <= uint64(K) {
		goto b
	}
	h = K
	i = D
	j = g
	k = J
	goto a
V:
	by = -1
	goto W
}
func Fn4445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var he, ac, hf, hg, hh, hi, aG, cf, hj, hk, aH, cg, hl, ch, do, aI int32
	var dp, dq, bf, dr, Q, ds, bg, dt, aJ, hm, hn, du, dv, dw, ad, dx int32
	var dy, bh, dz, aK, dA, D, dB, dC, aL, dD, dE, ci, aM, dF, dG, dH int32
	var dI, dJ, cj, aN, dK, dL, dM, dN, aO, ck, dO, dP, cl, dQ, aP, dR int32
	var dS, ae, cm, cn, bi, af, ho, dT, co, G, dU, ag, ah, bj, cp, bk int32
	var ai, hp, dV, cq, H, dW, cr, bl, aj, hq, dX, cs, I, dY, dZ, ct int32
	var d0, aQ, d1, d2, bm, d3, R, d4, cu, d5, aR, d6, d7, bn, d8, S int32
	var d9, aS, cv, ea, eb, cw, ec, aT, ed, ee, ak, cx, ef, bo, bp, aU int32
	var cy, eg, eh, cz, ei, aV, ej, ek, al, cA, el, bq, em, en, hr, hs int32
	var aW, cB, ht, hu, cC, hv, eo, ep, hw, aX, hx, am, aY, br, hy, cD int32
	var hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, cE, hJ, aZ, hK, hL, hM int32
	var bs, hN int32
	var bt, cF, bu, cG, eq, cH, cI, cJ, bv, cK, er, es, et, eu, cL, ev int64
	var ew, a0, cM, cN, bw, cO, ex, cP, bx, cQ, ey, ez, an, cR int64
	var a, hO, hP, by, bz, hQ, hR, hS, hT, T, hU, hV, hW, hX, hY, bA float64
	var hZ, h0, eA, bB, g, eB, eC, eD, ao, cS, ap, bC, bD, bE, eE, s float64
	var eF, eG, eH, h1, h2, h3, h4, h5, h6, h7, eI, cT, eJ, eK, h8, aq float64
	var eL, eM, a1, cU, eN, eO, bF, h9, eP, J, eQ, eR, ia, ib, t, eS float64
	var r, eT, ic, eU, eV, p, cV, bG, eW, eX, ar, eY, u, eZ, q, e0 float64
	var e1, as, e2, e3, a2, e4, cW, e5, e6, bH, e7, K, v, cX, w, e8 float64
	var e9, id, ie, fa, fb, fc, a3, ig, fd, bI, fe, ff, at, cY, cZ, fg float64
	var fh, fi, c0, c1, au, fj, fk, bJ, ih, fl, bK, av, c2, c3, fm, fn float64
	var fo, fp, c4, c5, aw, fq, fr, bL, c6, ii, fs, ft, bM, fu, bN, U float64
	var fv, fw, fx, fy, a4, a5, fz, bO, V, fA, fB, fC, x, fD, fE, ij float64
	var ik, il, fF, fG, fH, bP, bQ, fI, j, c7, fJ, L, fK, fL, fM, ax float64
	var fN, fO, c8, fP, fQ, fR, fS, E, c9, da, fT, fU, im, in, db, a6 float64
	var a7, N, io, ip, fV, ay, fW, dc, k, fX, fY, iq, ir, is, fZ, f0 float64
	var f1, bR, bS, f2, l, dd, f3, O, f4, f5, f6, az, f7, f8, de, f9 float64
	var ga, gb, gc, F, n, gd, ge, it, iu, iv, gf, gg, gh, bT, bU, gi float64
	var o, df, gj, P, gk, gl, gm, aA, gn, gp, dg, gq, gr, gs, gt, y float64
	var iw, bV, gu, gv, ix, gw, bW, h, gx, gy, gz, aB, dh, aC, bX, bY float64
	var bZ, gA, z, gB, a8, iy, gC, b0, i, gD, gE, gF, aD, di, aE, b1 float64
	var b2, b3, gG, A, a9, f, dj, iz, gH, gI, b4, gJ, b5, W, gK, gL float64
	var gM, gN, ba, bb, gO, b6, X, gP, gQ, gR, B, iA, dk, gS, iB, gT float64
	var gU, iC, b7, gV, gW, gX, gY, b8, dl, gZ, e, dm, iD, g0, g1, b9 float64
	var g2, ca, Y, g3, g4, g5, g6, bc, bd, g7, cb, Z, g8, g9, ha, C float64
	var hb, hc, cc, aF, aa, hd, be, iE, cd, ce, iF, iG, iH, iI, ab, d float64
	var dn float64
	_, _, _, _, _ = hm, hn, ho, hp, hq
	he = m.G0
	ac = he - 16
	m.G0 = ac
	hf = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	hg = *(*int32)(unsafe.Add(b, uint32(l2)+72))
	if uint32(hf) < uint32(hg) {
		goto ad
	}
	*(*int32)(unsafe.Add(b, _consts[2])) = 8616593
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	hM = m.G0
	bs = hM - 16
	m.G0 = bs
	*(*int32)(unsafe.Add(b, uint32(bs)+4)) = ep
	*(*int32)(unsafe.Add(b, uint32(bs))) = cC
	m.StepsLeft = c - 1
	hN = Fn10873(m, 8584077, bs)
	b = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[2])) = hN
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(b, _consts[2])) = 8616914
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = c - 1
	Fn4698(m, ac, l2)
	b = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	bt = Fn4943(m, l2, ac, 0)
	b = m.M
	c = m.StepsLeft
	if 18446743536838639616 <= uint64(bt) {
		goto af
	}
	if uint64(bt) < 18446743528248705024 {
		goto ag
	}
	a = base.F64_convert_i32_s(base.I32_wrap_i64(bt))
ah:
	hh = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	switch hh - 1 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	case 4:
		goto am
	case 5:
		goto an
	case 6:
		goto ao
	case 7:
		goto ap
	case 8:
		goto aq
	case 9:
		goto ar
	case 10:
		goto as
	case 11:
		goto at
	case 12:
		goto au
	case 13:
		goto av
	case 14:
		goto aw
	case 15:
		goto ax
	case 16:
		goto ay
	case 17:
		goto az
	case 18:
		goto aA
	case 19:
		goto aB
	case 20, 22, 23, 24:
		goto aC
	case 21:
		goto aD
	default:
	}
	hs = m.G0
	aW = hs - 16
	m.G0 = aW
	cB = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(a))>>32)) & 2147483647
	if uint32(cB) <= 1072243195 {
		goto aE
	}
	if 2146435072 <= uint32(cB) {
		goto aF
	}
	m.StepsLeft = c - 1
	ht = Fn1572(m, a, aW)
	b = m.M
	c = m.StepsLeft
	cd = *(*float64)(unsafe.Add(b, uint32(aW)+8))
	ce = *(*float64)(unsafe.Add(b, uint32(aW)))
	switch ht&3 - 1 {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	default:
	}
	m.StepsLeft = c - 1
	iF = Fn1573(m, ce, cd, 1)
	b = m.M
	c = m.StepsLeft
	ab = iF
l:
	m.G0 = aW + 16
	d = ab
a:
	if base.F64_eq(d, d) != 0 {
		dn = d
		goto E
	}
aJ:
	dn = math.Float64frombits(uint64(0x7ff8000000000000))
E:
	*(*float64)(unsafe.Add(b, uint32(ac))) = dn
	hu = *(*int32)(unsafe.Add(b, uint32(l2)+52))
	cC = hu - 1
	hv = *(*int32)(unsafe.Add(b, uint32(l2)+88))
	eo = *(*int32)(unsafe.Add(b, uint32(hv)))
	ep = *(*int32)(unsafe.Add(b, uint32(eo)+4))
	if uint32(ep) <= uint32(cC) {
		goto ae
	}
	hw = *(*int32)(unsafe.Add(b, uint32(eo)))
	aX = hw + cC<<3
	hx = m.G0
	am = hx - 16
	m.G0 = am
	an = *(*int64)(unsafe.Add(b, uint32(aX)))
	if uint64(an) < 18446743571198377984 {
		goto o
	}
	aY = base.I32_wrap_i64(an)
	br = aY & -1048576
	hy = *(*int32)(unsafe.Add(b, uint32(br)))
	if hy != 0 {
		goto o
	}
	cD = *(*int32)(unsafe.Add(b, uint32(br)+32))
	hz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, uint32(cD)+8))))
	if hz == 0 {
		goto o
	}
	hA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(b, uint32(br+int32(uint32(aY)>>6)&16380-192)))))
	if int32(uint32(hA)>>(uint(int32(uint32(aY)>>3))%32))&1 != 0 {
		goto o
	}
	hB = int32(*(*uint8)(unsafe.Add(b, uint32(cD)+16)))
	if hB == 1 {
		goto aK
	}
aL:
	hG = *(*int32)(unsafe.Add(b, uint32(cD)+4))
	hH = int32(*(*uint8)(unsafe.Add(b, uint32(aY&-4096)+4)))
	hI = *(*int32)(unsafe.Add(b, uint32(hH<<2)+uint32(_consts[3])))
	m.StepsLeft = c - 1
	Fn3508(m, hG, aY, hI)
	b = m.M
	c = m.StepsLeft
o:
	cR = *(*int64)(unsafe.Add(b, uint32(ac)))
	*(*int64)(unsafe.Add(b, uint32(aX))) = cR
	if uint64(cR) < 18446743571198377984 {
		goto F
	}
	cE = *(*int32)(unsafe.Add(b, uint32(base.I32_wrap_i64(cR)&-1048576)))
	if cE == 0 {
		goto F
	}
	if 18446743571198377984 <= uint64(an) {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(b, uint32(am)+8)) = aX
	m.StepsLeft = c - 1
	Fn1422(m, cE, cE, am+8, 19)
	b = m.M
	c = m.StepsLeft
m:
	m.G0 = am + 16
	m.G0 = ac + 16
	m.StepsLeft = c
	return 1
ag:
	a = base.F64_reinterpret_i64(bt)
	goto ah
aC:
	*(*int32)(unsafe.Add(b, _consts[2])) = 8611137
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	ez = base.I64_reinterpret_f64(a)
	el = base.I32_wrap_i64(int64(uint64(ez) >> 32))
	bq = el & 2147483647
	if 2146435072 <= uint32(bq) {
		goto aO
	}
	if uint32(bq) <= 1048575 {
		goto aP
	}
	em = bq
	en = 715094163
aQ:
	hr = base.I32_div_u_s(em, int32(3))
	cc = base.F64_reinterpret_i64(base.I64_extend_i32_u(hr+en|el&-2147483648) << 32)
	aF = base.F64_mul(base.F64_mul(cc, cc), base.F64_div(cc, a))
	aa = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(aF, base.F64_mul(aF, aF)), base.F64_add(base.F64_mul(aF, float64(0.14599619288661245)), float64(-0.758397934778766))), base.F64_add(base.F64_mul(aF, base.F64_add(base.F64_mul(aF, float64(1.6214297201053545)), float64(-1.8849797954337717))), float64(1.87595182427177))), cc))&-1073741824 + 2147483648)
	hd = base.F64_div(a, base.F64_mul(aa, aa))
	be = base.F64_add(base.F64_mul(base.F64_div(base.F64_sub(hd, aa), base.F64_add(base.F64_add(aa, aa), hd)), aa), aa)
G:
	if base.F64_eq(be, be) != 0 {
		d = be
		goto a
	}
	goto aJ
aB:
	cP = base.I64_reinterpret_f64(a)
	bp = base.I32_wrap_i64(int64(uint64(cP)>>32)) & 2147483647
	if 1072693249 <= uint32(bp|base.B2i32(base.I32_wrap_i64(cP) != 0)) {
		goto aR
	}
	if bp == 1072693248 {
		goto aS
	}
	if base.B2i32(uint32(bp) < 1043333120)&base.F64_gt(base.F64_add(a, float64(1e+300)), float64(0)) != 0 {
		d = a
		goto a
	}
	b8 = base.F64_abs(a)
	dl = base.F64_add(b8, b8)
	gZ = base.F64_sub(float64(1), b8)
	if uint32(bp) <= 1071644671 {
		goto aT
	}
	e = base.F64_div(dl, gZ)
aU:
	dm = float64(0)
	bx = base.I64_reinterpret_f64(e)
	aU = base.I32_wrap_i64(int64(uint64(bx) >> 32))
	if aU <= 1071284857 {
		goto aV
	}
	if uint64(bx) < 9218868437227405312 {
		goto aW
	}
	C = base.F64_add(e, e)
b:
	hb = base.F64_mul(C, float64(0.5))
	if cP < 0 {
		goto aX
	}
	hc = hb
aY:
	d = hc
	goto a
aA:
	ef = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(a)) >> 32))
	bo = ef & 2147483647
	if 2146435072 <= uint32(bo) {
		goto aZ
	}
	if base.B2i32(uint32(bo) < 1043333120)&base.F64_gt(base.F64_add(a, float64(1e+300)), float64(1)) != 0 {
		goto a0
	}
	if 1102053377 <= uint32(bo) {
		goto a1
	}
	if 1073741825 <= uint32(bo) {
		goto a2
	}
	gT = base.F64_mul(a, a)
	gU = float64(1)
	m.StepsLeft = c - 1
	iC = Fn10843(m, base.F64_add(base.F64_abs(a), base.F64_div(gT, base.F64_add(base.F64_sqrt(base.F64_add(gT, gU)), gU))))
	b = m.M
	c = m.StepsLeft
	b7 = iC
H:
	if 0 < ef {
		goto a3
	}
	gV = base.F64_neg(b7)
a4:
	gW = gV
a5:
	gX = gW
a6:
	d = gX
	goto a
az:
	a0 = base.I64_reinterpret_f64(a)
	dZ = base.I32_wrap_i64(int64(uint64(a0) >> 32))
	if dZ <= 1072693247 {
		goto a7
	}
	if 4733283208366391296 <= uint64(a0) {
		goto a8
	}
	if base.I32_wrap_i64(a0)|(dZ-1072693248) == 0 {
		goto a9
	}
	if 4611686022722355200 <= uint64(a0) {
		goto ba
	}
	a9 = base.F64_add(a, float64(-1))
	f = base.F64_add(a9, base.F64_sqrt(base.F64_add(base.F64_add(a9, a9), base.F64_mul(a9, a9))))
	dj = float64(0)
	bw = base.I64_reinterpret_f64(f)
	aS = base.I32_wrap_i64(int64(uint64(bw) >> 32))
	if aS <= 1071284857 {
		goto bb
	}
	if uint64(bw) < 9218868437227405312 {
		goto bc
	}
	B = base.F64_add(f, f)
c:
	d = B
	goto a
ay:
	cL = base.I64_reinterpret_f64(a)
	bj = base.I32_wrap_i64(int64(uint64(cL)>>32)) & 2147483647
	if 2146435072 <= uint32(bj) {
		goto bd
	}
	if uint32(bj) <= 1077280767 {
		goto be
	}
	iw = *(*float64)(unsafe.Add(b, _consts[19]))
	bV = base.F64_sub(float64(1), iw)
I:
	if cL < 0 {
		goto bf
	}
	gu = bV
bg:
	d = gu
	goto a
ax:
	ah = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(a))>>32)) & 2147483647
	if 2146435072 <= uint32(ah) {
		goto bh
	}
	a7 = base.F64_copysign(float64(0.5), a)
	if uint32(ah) <= 1077280767 {
		goto bi
	}
	if uint32(ah) <= 1082535489 {
		goto bj
	}
	if uint32(ah) <= 1082536910 {
		goto bk
	}
	fV = base.F64_mul(a, float64(1e+307))
bl:
	ay = fV
p:
	d = ay
	goto a
aw:
	ag = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(a))>>32)) & 2147483647
	if 2146435072 <= uint32(ag) {
		goto bm
	}
	if uint32(ag) <= 1071001154 {
		goto bn
	}
	if uint32(ag) <= 1077280767 {
		goto bo
	}
	if uint32(ag) <= 1082535489 {
		goto bp
	}
	if 1082536910 < uint32(ag) {
		db = math.Float64frombits(uint64(0x7ff0000000000000))
		goto J
	}
	m.StepsLeft = c - 1
	in = Fn10832(m, base.F64_add(base.F64_abs(a), float64(-1246.9717778273416)))
	b = m.M
	c = m.StepsLeft
	et = base.I64_reinterpret_f64(in)
	db = base.F64_mul(base.F64_reinterpret_i64(et&4503599627370495|9214364837600034816), base.F64_reinterpret_i64(et&-4503599627370496+3490289711212134400))
J:
	a6 = db
r:
	d = a6
	goto a
av:
	es = base.I64_reinterpret_f64(a)
	cn = base.I32_wrap_i64(int64(uint64(es) >> 32))
	bi = cn & -2147483648
	af = cn & 2147483647
	if 1078159482 <= uint32(af) {
		goto bq
	}
	if 1071001155 <= uint32(af) {
		goto br
	}
	if 1016070143 < uint32(af) {
		goto bs
	}
	il = *(*float64)(unsafe.Add(b, _consts[20]))
	fF = base.F64_add(a, il)
	E = base.F64_sub(a, base.F64_sub(fF, fF))
h:
	d = E
	goto a
au:
	c6 = float64(0)
	bv = base.I64_reinterpret_f64(a)
	aO = base.I32_wrap_i64(int64(uint64(bv) >> 32))
	if aO <= 1071284857 {
		goto bt
	}
	if uint64(bv) < 9218868437227405312 {
		goto bu
	}
	x = base.F64_add(a, a)
d:
	d = x
	goto a
at:
	cJ = base.I64_reinterpret_f64(a)
	dJ = base.I32_wrap_i64(cJ)
	cj = base.I32_wrap_i64(int64(uint64(cJ) >> 32))
	if cj <= 1048575 {
		goto bv
	}
	bK = a
	aN = cj
	dK = 0
bw:
	if 2146435072 <= aN {
		goto bx
	}
	if dJ == 0 {
		goto by
	}
bz:
	dL = aN & 1048575
	dM = dL + 614244
	av = base.F64_add(base.F64_reinterpret_i64(base.I64_reinterpret_f64(bK)&4294967295|base.I64_extend_i32_u(dM&1048576|dL^1072693248)<<32), float64(-1))
	c2 = base.F64_mul(av, base.F64_mul(av, float64(0.5)))
	c3 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(av, c2)) & -4294967296)
	fm = float64(1.4426950407214463)
	fn = base.F64_mul(c3, fm)
	dN = 20
	fo = base.F64_convert_i32_s(aN>>(uint(dN)%32) + dK + int32(uint32(dM)>>(uint(dN)%32)) - 1023)
	fp = base.F64_add(fn, fo)
	c4 = base.F64_div(av, base.F64_add(av, float64(2)))
	c5 = base.F64_mul(c4, c4)
	aw = base.F64_mul(c5, c5)
	fq = base.F64_add(base.F64_sub(base.F64_sub(av, c3), c2), base.F64_mul(c4, base.F64_add(c2, base.F64_add(base.F64_mul(aw, base.F64_add(base.F64_mul(aw, base.F64_add(base.F64_mul(aw, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(c5, base.F64_add(base.F64_mul(aw, base.F64_add(base.F64_mul(aw, base.F64_add(base.F64_mul(aw, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))))
	fr = base.F64_add(fp, base.F64_add(base.F64_add(fn, base.F64_sub(fo, fp)), base.F64_add(base.F64_mul(fq, fm), base.F64_mul(base.F64_add(fq, c3), float64(1.6751713164886512e-10)))))
bA:
	bL = fr
u:
	d = bL
	goto a
as:
	cI = base.I64_reinterpret_f64(a)
	dE = base.I32_wrap_i64(cI)
	ci = base.I32_wrap_i64(int64(uint64(cI) >> 32))
	if ci <= 1048575 {
		goto bB
	}
	bI = a
	aM = ci
	dF = 0
bC:
	if 2146435072 <= aM {
		goto bD
	}
	if dE == 0 {
		goto bE
	}
bF:
	dG = 20
	dH = aM & 1048575
	dI = dH + 614244
	fe = base.F64_convert_i32_s(aM>>(uint(dG)%32) + dF + int32(uint32(dI)>>(uint(dG)%32)) - 1023)
	ff = base.F64_mul(fe, float64(0.30102999566361177))
	at = base.F64_add(base.F64_reinterpret_i64(base.I64_reinterpret_f64(bI)&4294967295|base.I64_extend_i32_u(dI&1048576|dH^1072693248)<<32), float64(-1))
	cY = base.F64_mul(at, base.F64_mul(at, float64(0.5)))
	cZ = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(at, cY)) & -4294967296)
	fg = float64(0.4342944818781689)
	fh = base.F64_mul(cZ, fg)
	fi = base.F64_add(ff, fh)
	c0 = base.F64_div(at, base.F64_add(at, float64(2)))
	c1 = base.F64_mul(c0, c0)
	au = base.F64_mul(c1, c1)
	fj = base.F64_add(base.F64_sub(base.F64_sub(at, cZ), cY), base.F64_mul(c0, base.F64_add(cY, base.F64_add(base.F64_mul(au, base.F64_add(base.F64_mul(au, base.F64_add(base.F64_mul(au, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(c1, base.F64_add(base.F64_mul(au, base.F64_add(base.F64_mul(au, base.F64_add(base.F64_mul(au, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))))
	fk = base.F64_add(fi, base.F64_add(base.F64_add(fh, base.F64_sub(ff, fi)), base.F64_add(base.F64_mul(fj, fg), base.F64_add(base.F64_mul(fe, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(fj, cZ), float64(2.5082946711645275e-11))))))
bG:
	bJ = fk
v:
	d = bJ
	goto a
ar:
	cH = base.I64_reinterpret_f64(a)
	dA = base.I32_wrap_i64(int64(uint64(cH) >> 32))
	D = dA & 2147483647
	if 1141899264 <= uint32(D) {
		goto bH
	}
	if uint32(D) <= 1071382527 {
		goto bI
	}
	K = base.F64_abs(a)
	if uint32(D) <= 1072889855 {
		goto bJ
	}
	if uint32(D) <= 1073971199 {
		goto bK
	}
	v = base.F64_div(float64(-1), K)
	aL = 3
s:
	cX = base.F64_mul(v, v)
	w = base.F64_mul(cX, cX)
	e8 = base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	e9 = base.F64_mul(cX, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(D) <= 1071382527 {
		goto bL
	}
	dD = aL << 3
	id = *(*float64)(unsafe.Add(b, uint32(dD)+uint32(_consts[21])))
	ie = *(*float64)(unsafe.Add(b, uint32(dD)+uint32(_consts[22])))
	fa = base.F64_sub(id, base.F64_sub(base.F64_sub(base.F64_mul(v, base.F64_add(e8, e9)), ie), v))
	if cH < 0 {
		goto bM
	}
	fb = fa
bN:
	fc = fb
bO:
	a3 = fc
t:
	d = a3
	goto a
aq:
	eq = base.I64_reinterpret_f64(a)
	dz = base.I32_wrap_i64(int64(uint64(eq) >> 32))
	aK = dz & 2147483647
	if 1072693248 <= uint32(aK) {
		goto bP
	}
	if uint32(aK) <= 1071644671 {
		goto bQ
	}
	eZ = float64(1)
	q = base.F64_mul(base.F64_sub(eZ, base.F64_abs(a)), float64(0.5))
	e0 = base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), eZ)
	e1 = base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666)))
	as = base.F64_sqrt(q)
	if 1072640819 <= uint32(aK) {
		goto bR
	}
	e3 = float64(0.7853981633974483)
	a2 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(as) & -4294967296)
	e4 = base.F64_div(base.F64_sub(q, base.F64_mul(a2, a2)), base.F64_add(as, a2))
	cW = base.F64_add(base.F64_add(base.F64_sub(e3, base.F64_add(a2, a2)), base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_add(e4, e4)), base.F64_mul(base.F64_add(as, as), base.F64_div(e1, e0)))), e3)
bS:
	if 0 < dz {
		goto bT
	}
	e5 = base.F64_neg(cW)
bU:
	e6 = e5
bV:
	bH = e6
w:
	d = bH
	goto a
ap:
	cG = base.I64_reinterpret_f64(a)
	dy = base.I32_wrap_i64(int64(uint64(cG) >> 32))
	bh = dy & 2147483647
	if 1072693248 <= uint32(bh) {
		goto bW
	}
	if uint32(bh) <= 1071644671 {
		goto bX
	}
	if cG < 0 {
		goto bY
	}
	eV = float64(1)
	p = base.F64_mul(base.F64_sub(eV, a), float64(0.5))
	cV = base.F64_sqrt(p)
	bG = base.F64_reinterpret_i64(base.I64_reinterpret_f64(cV) & -4294967296)
	eW = base.F64_add(base.F64_add(base.F64_div(base.F64_sub(p, base.F64_mul(bG, bG)), base.F64_add(cV, bG)), base.F64_mul(cV, base.F64_div(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), eV)))), bG)
	eX = base.F64_add(eW, eW)
bZ:
	ar = eX
q:
	d = ar
	goto a
ao:
	eF = float64(0)
	bu = base.I64_reinterpret_f64(a)
	bg = base.I32_wrap_i64(int64(uint64(bu) >> 63))
	dt = base.I32_wrap_i64(int64(uint64(bu) >> 32))
	aJ = dt & 2147483647
	if 1082535490 <= uint32(aJ) {
		goto b0
	}
	if uint32(aJ) < 1071001155 {
		goto b1
	}
	if 1072734897 < uint32(aJ) {
		goto K
	}
	if base.F64_eq(a, float64(1)) != 0 {
		eP = float64(2.718281828459045)
		goto b2
	}
	du = bg << 3
	h5 = *(*float64)(unsafe.Add(b, uint32(du)+uint32(_consts[23])))
	h6 = *(*float64)(unsafe.Add(b, uint32(du)+uint32(_consts[24])))
	dw = base.B2i32(bg == 0) - bg
	cT = h5
	eJ = h6
b3:
	eK = base.F64_sub(a, eJ)
	aq = base.F64_sub(eK, cT)
	ad = dw
	eL = cT
	eM = eK
b4:
	a1 = base.F64_mul(aq, aq)
	cU = base.F64_sub(aq, base.F64_mul(a1, base.F64_add(base.F64_mul(a1, base.F64_add(base.F64_mul(a1, base.F64_add(base.F64_mul(a1, base.F64_add(base.F64_mul(a1, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	eN = base.F64_mul(aq, cU)
	if ad == 0 {
		goto b5
	}
	if -1022 < ad {
		goto b6
	}
	dx = 2121269248
b7:
	eO = base.F64_reinterpret_i64(base.I64_extend_i32_u(ad<<20+dx) << 32)
	bF = base.F64_add(base.F64_sub(eM, base.F64_sub(eL, base.F64_div(eN, base.F64_sub(float64(2), cU)))), float64(1))
	if -1021 <= ad {
		goto b8
	}
	h9 = *(*float64)(unsafe.Add(b, _consts[25]))
	eP = base.F64_mul(base.F64_mul(bF, eO), h9)
b2:
	J = eP
k:
	d = J
	goto a
an:
	cF = base.I64_reinterpret_f64(a)
	ch = base.I32_wrap_i64(int64(uint64(cF) >> 32))
	if ch <= 1048575 {
		goto b9
	}
	bB = a
	do = 0
	aI = ch
ca:
	if 2146435072 <= aI {
		goto cb
	}
	dp = 20
	dq = 1048575
	bf = aI & dq
	dr = bf + 614244
	Q = aI>>(uint(dp)%32) + do + int32(uint32(dr)>>(uint(dp)%32)) - 1023
	g = base.F64_add(base.F64_reinterpret_i64(base.I64_reinterpret_f64(bB)&4294967295|base.I64_extend_i32_u(dr&1048576|bf^1072693248)<<32), float64(-1))
	ds = 2
	if uint32((aI+ds)&dq) <= uint32(ds) {
		goto cc
	}
	ao = base.F64_div(g, base.F64_add(g, float64(2)))
	cS = base.F64_mul(ao, ao)
	ap = base.F64_mul(cS, cS)
	bC = base.F64_add(base.F64_mul(ap, base.F64_add(base.F64_mul(ap, base.F64_add(base.F64_mul(ap, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(cS, base.F64_add(base.F64_mul(ap, base.F64_add(base.F64_mul(ap, base.F64_add(base.F64_mul(ap, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735))))
	bD = base.F64_convert_i32_s(Q)
	if 0 < bf-398458|(440401-bf) {
		goto cd
	}
	if Q == 0 {
		goto ce
	}
	eE = base.F64_sub(base.F64_mul(bD, float64(0.6931471803691238)), base.F64_sub(base.F64_add(base.F64_mul(ao, base.F64_sub(g, bC)), base.F64_mul(bD, float64(-1.9082149292705877e-10))), g))
cf:
	s = eE
e:
	d = s
	goto a
am:
	m.StepsLeft = c - 1
	hZ = Fn10845(m, a)
	b = m.M
	c = m.StepsLeft
	d = hZ
	goto a
al:
	hk = m.G0
	aH = hk - 16
	m.G0 = aH
	cg = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(a))>>32)) & 2147483647
	if uint32(cg) <= 1072243195 {
		goto cg
	}
	if 2146435072 <= uint32(cg) {
		goto ch
	}
	m.StepsLeft = c - 1
	hl = Fn1572(m, a, aH)
	b = m.M
	c = m.StepsLeft
	hW = *(*float64)(unsafe.Add(b, uint32(aH)))
	hX = *(*float64)(unsafe.Add(b, uint32(aH)+8))
	m.StepsLeft = c - 1
	hY = Fn1582(m, hW, hX, hl&1)
	b = m.M
	c = m.StepsLeft
	bA = hY
x:
	m.G0 = aH + 16
	d = bA
	goto a
ak:
	m.StepsLeft = c - 1
	hU = Fn10840(m, a)
	b = m.M
	c = m.StepsLeft
	d = hU
	goto a
aj:
	hi = m.G0
	aG = hi - 16
	m.G0 = aG
	cf = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(a))>>32)) & 2147483647
	if uint32(cf) <= 1072243195 {
		goto ci
	}
	if 2146435072 <= uint32(cf) {
		T = base.F64_sub(a, a)
		goto n
	}
	m.StepsLeft = c - 1
	hj = Fn1572(m, a, aG)
	b = m.M
	c = m.StepsLeft
	by = *(*float64)(unsafe.Add(b, uint32(aG)+8))
	bz = *(*float64)(unsafe.Add(b, uint32(aG)))
	switch hj&3 - 1 {
	case 0:
		goto cj
	case 1:
		goto ck
	case 2:
		goto cl
	default:
	}
	m.StepsLeft = c - 1
	hQ = Fn1571(m, bz, by)
	b = m.M
	c = m.StepsLeft
	T = hQ
n:
	m.G0 = aG + 16
	d = T
	goto a
ai:
	m.StepsLeft = c - 1
	hO = Fn10844(m, a)
	b = m.M
	c = m.StepsLeft
	d = hO
	goto a
ci:
	if uint32(cf) < 1044816030 {
		T = float64(1)
		goto n
	}
	m.StepsLeft = c - 1
	hP = Fn1571(m, a, float64(0))
	b = m.M
	c = m.StepsLeft
	T = hP
	goto n
cl:
	m.StepsLeft = c - 1
	hT = Fn1573(m, bz, by, 1)
	b = m.M
	c = m.StepsLeft
	T = hT
	goto n
ck:
	m.StepsLeft = c - 1
	hS = Fn1571(m, bz, by)
	b = m.M
	c = m.StepsLeft
	T = base.F64_neg(hS)
	goto n
cj:
	m.StepsLeft = c - 1
	hR = Fn1573(m, bz, by, 1)
	b = m.M
	c = m.StepsLeft
	T = base.F64_neg(hR)
	goto n
cg:
	if uint32(cg) < 1044381696 {
		bA = a
		goto x
	}
	m.StepsLeft = c - 1
	hV = Fn1582(m, a, float64(0), 0)
	b = m.M
	c = m.StepsLeft
	bA = hV
	goto x
ch:
	bA = base.F64_sub(a, a)
	goto x
b9:
	if base.I32_wrap_i64(cF)|ch&2147483647 == 0 {
		goto cm
	}
	if cF < 0 {
		goto cn
	}
	eA = base.F64_mul(a, float64(1.8014398509481984e+16))
	bB = eA
	do = -54
	aI = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(eA)) >> 32))
	goto ca
cm:
	h0 = *(*float64)(unsafe.Add(b, _consts[26]))
	s = base.F64_div(float64(-1.8014398509481984e+16), h0)
	goto e
cn:
	s = base.F64_div(base.F64_sub(a, a), float64(0))
	goto e
cb:
	s = base.F64_add(bB, bB)
	goto e
cc:
	if base.F64_eq(g, float64(0)) != 0 {
		goto co
	}
	eC = base.F64_mul(base.F64_mul(g, g), base.F64_add(base.F64_mul(g, float64(-0.3333333333333333)), float64(0.5)))
	if Q == 0 {
		goto cp
	}
	eD = base.F64_convert_i32_s(Q)
	s = base.F64_sub(base.F64_mul(eD, float64(0.6931471803691238)), base.F64_sub(base.F64_add(eC, base.F64_mul(eD, float64(-1.9082149292705877e-10))), g))
	goto e
co:
	if Q == 0 {
		eE = float64(0)
		goto cf
	}
	eB = base.F64_convert_i32_s(Q)
	s = base.F64_add(base.F64_mul(eB, float64(0.6931471803691238)), base.F64_mul(eB, float64(1.9082149292705877e-10)))
	goto e
cp:
	s = base.F64_sub(g, eC)
	goto e
cd:
	bE = base.F64_mul(g, base.F64_mul(g, float64(0.5)))
	if Q != 0 {
		s = base.F64_sub(base.F64_mul(bD, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(bE, base.F64_add(base.F64_mul(bD, float64(1.9082149292705877e-10)), base.F64_mul(ao, base.F64_add(bE, bC)))), g))
		goto e
	}
	s = base.F64_add(g, base.F64_sub(base.F64_mul(ao, base.F64_add(bE, bC)), bE))
	goto e
ce:
	s = base.F64_sub(g, base.F64_mul(ao, base.F64_sub(g, bC)))
	goto e
cq:
	J = base.F64_add(a, float64(1))
	goto k
b1:
	if uint32(aJ) <= 1043333119 {
		goto cr
	}
cs:
	aq = a
	ad = 0
	eL = eF
	eM = eF
	goto b4
K:
	h7 = *(*float64)(unsafe.Add(b, uint32(bg<<3)+uint32(_consts[27])))
	dv = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), h7))
	eI = base.F64_convert_i32_s(dv)
	dw = dv
	cT = base.F64_mul(eI, float64(1.9082149292705877e-10))
	eJ = base.F64_mul(eI, float64(0.6931471803691238))
	goto b3
b0:
	if 2146435072 <= uint32(aJ) {
		goto ct
	}
	if base.F64_gt(a, float64(709.782712893384)) != 0 {
		goto cu
	}
	if base.F64_lt(a, float64(-745.1332191019411)) == 0 {
		goto K
	}
	hn = 25936968
	h3 = *(*float64)(unsafe.Add(b, _consts[25]))
	h4 = *(*float64)(unsafe.Add(b, _consts[25]))
	J = base.F64_mul(h3, h4)
	goto k
ct:
	if 0 <= bu {
		goto cv
	}
	eG = float64(0)
cw:
	if base.I32_wrap_i64(bu)|dt&1048575 != 0 {
		goto cx
	}
	eH = eG
cy:
	J = eH
	goto k
cv:
	eG = a
	goto cw
cx:
	eH = base.F64_add(a, a)
	goto cy
cu:
	hm = 25936960
	h1 = *(*float64)(unsafe.Add(b, _consts[28]))
	h2 = *(*float64)(unsafe.Add(b, _consts[28]))
	J = base.F64_mul(h1, h2)
	goto k
cr:
	h8 = *(*float64)(unsafe.Add(b, _consts[28]))
	if base.F64_gt(base.F64_add(a, h8), float64(1)) != 0 {
		goto cq
	}
	goto cs
b5:
	J = base.F64_add(base.F64_sub(aq, base.F64_div(eN, base.F64_add(cU, float64(-2)))), float64(1))
	goto k
b6:
	dx = 1072693248
	goto b7
b8:
	if ad != 1024 {
		J = base.F64_mul(bF, eO)
		goto k
	}
	J = base.F64_mul(base.F64_add(bF, bF), float64(8.98846567431158e+307))
	goto k
bW:
	if base.I32_wrap_i64(cG)|(bh-1072693248) != 0 {
		eR = base.F64_sub(a, a)
		ar = base.F64_div(eR, eR)
		goto q
	}
	if 0 < dy {
		eX = float64(0)
		goto bZ
	}
	eQ = *(*float64)(unsafe.Add(b, _consts[29]))
	ar = base.F64_add(base.F64_add(eQ, eQ), float64(3.141592653589793))
	goto q
bX:
	if !(uint32(bh) <= 1012924416) {
		ib = *(*float64)(unsafe.Add(b, _consts[29]))
		t = base.F64_mul(a, a)
		ar = base.F64_add(base.F64_sub(base.F64_sub(ib, base.F64_mul(a, base.F64_div(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), a), float64(1.5707963267948966))
		goto q
	}
	ia = *(*float64)(unsafe.Add(b, _consts[29]))
	ar = base.F64_add(ia, float64(1.5707963267948966))
	goto q
bY:
	eS = float64(1)
	r = base.F64_mul(base.F64_add(a, eS), float64(0.5))
	eT = base.F64_sqrt(r)
	ic = *(*float64)(unsafe.Add(b, _consts[29]))
	eU = base.F64_add(eT, base.F64_sub(base.F64_mul(eT, base.F64_div(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), eS))), ic))
	ar = base.F64_sub(float64(3.141592653589793), base.F64_add(eU, eU))
	goto q
bP:
	if base.I32_wrap_i64(eq)|(aK-1072693248) != 0 {
		eY = base.F64_sub(a, a)
		bH = base.F64_div(eY, eY)
		goto w
	}
	bH = base.F64_add(base.F64_mul(a, float64(1.5707963267948966)), base.F64_mul(a, float64(6.123233995736766e-17)))
	goto w
bQ:
	if base.B2i32(uint32(aK) < 1045430272)&base.F64_gt(base.F64_add(a, float64(1e+300)), float64(1)) != 0 {
		e6 = a
		goto bV
	}
	u = base.F64_mul(a, a)
	bH = base.F64_add(a, base.F64_mul(a, base.F64_div(base.F64_mul(u, base.F64_add(base.F64_mul(u, base.F64_add(base.F64_mul(u, base.F64_add(base.F64_mul(u, base.F64_add(base.F64_mul(u, base.F64_add(base.F64_mul(u, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(u, base.F64_add(base.F64_mul(u, base.F64_add(base.F64_mul(u, base.F64_add(base.F64_mul(u, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))))
	goto w
bR:
	e2 = base.F64_add(as, base.F64_mul(as, base.F64_div(e1, e0)))
	cW = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(e2, e2), float64(-6.123233995736766e-17)))
	goto bS
bT:
	e5 = cW
	goto bU
bH:
	dB = 0
	dC = 2146435072
	if (base.B2i32(base.I32_wrap_i64(cH) == dB)|base.B2i32(D != dC))&base.B2i32(uint32(D) <= uint32(dC)) == dB {
		goto cz
	}
	e7 = *(*float64)(unsafe.Add(b, _consts[30]))
	if 0 < dA {
		goto cA
	}
	a3 = base.F64_sub(float64(-1.5707963267948966), e7)
	goto t
cz:
	a3 = base.F64_add(a, a)
	goto t
cA:
	a3 = base.F64_add(e7, float64(1.5707963267948966))
	goto t
bI:
	if base.B2i32(base.F64_gt(base.F64_add(a, float64(1e+300)), float64(1)) == 0)|base.B2i32(1044381696 <= uint32(D)) != 0 {
		v = a
		aL = -1
		goto s
	}
	fc = a
	goto bO
bJ:
	if !(uint32(D) <= 1072037887) {
		v = base.F64_div(base.F64_add(K, float64(-1)), base.F64_add(K, float64(1)))
		aL = 1
		goto s
	}
	v = base.F64_div(base.F64_add(base.F64_add(K, K), float64(-1)), base.F64_add(K, float64(2)))
	aL = 0
	goto s
bK:
	v = base.F64_div(base.F64_add(K, float64(-1.5)), base.F64_add(base.F64_mul(K, float64(1.5)), float64(1)))
	aL = 2
	goto s
bL:
	a3 = base.F64_sub(v, base.F64_mul(v, base.F64_add(e8, e9)))
	goto t
bM:
	fb = base.F64_neg(fa)
	goto bN
bB:
	if ci&2147483647|dE == 0 {
		goto cB
	}
	if cI < 0 {
		goto cC
	}
	fd = base.F64_mul(a, float64(1.8014398509481984e+16))
	bI = fd
	aM = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(fd)) >> 32))
	dF = -54
	goto bC
cB:
	ig = *(*float64)(unsafe.Add(b, _consts[31]))
	bJ = base.F64_div(float64(-1.8014398509481984e+16), ig)
	goto v
cC:
	bJ = base.F64_div(base.F64_sub(a, a), float64(0))
	goto v
bD:
	bJ = base.F64_add(bI, bI)
	goto v
bE:
	if aM == 1072693248 {
		fk = float64(0)
		goto bG
	}
	goto bF
bv:
	if cj&2147483647|dJ == 0 {
		goto cD
	}
	if cJ < 0 {
		goto cE
	}
	fl = base.F64_mul(a, float64(1.8014398509481984e+16))
	bK = fl
	aN = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(fl)) >> 32))
	dK = -54
	goto bw
cD:
	ih = *(*float64)(unsafe.Add(b, _consts[32]))
	bL = base.F64_div(float64(-1.8014398509481984e+16), ih)
	goto u
cE:
	bL = base.F64_div(base.F64_sub(a, a), float64(0))
	goto u
bx:
	bL = base.F64_add(bK, bK)
	goto u
by:
	if aN == 1072693248 {
		fr = float64(0)
		goto bA
	}
	goto bz
L:
	x = fC
	goto d
M:
	bO = base.F64_div(a4, base.F64_add(a4, float64(2)))
	V = base.F64_mul(bO, bO)
	fA = base.F64_mul(V, base.F64_add(base.F64_mul(V, base.F64_add(base.F64_mul(V, base.F64_add(base.F64_mul(V, base.F64_add(base.F64_mul(V, base.F64_add(base.F64_mul(V, base.F64_add(base.F64_mul(V, float64(0.14798198605116586)), float64(0.15313837699209373))), float64(0.1818357216161805))), float64(0.22222198432149784))), float64(0.2857142874366239))), float64(0.3999999999940942))), float64(0.6666666666666735)))
	if cm == 0 {
		goto cF
	}
	fB = base.F64_convert_i32_s(cm)
	fC = base.F64_sub(base.F64_mul(fB, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(a5, base.F64_add(base.F64_add(fz, base.F64_mul(fB, float64(1.9082149292705877e-10))), base.F64_mul(bO, base.F64_add(a5, fA)))), a4))
	goto L
N:
	aP = dQ & 1048575
	if uint32(aP) <= 434333 {
		goto cG
	}
	dR = int32(uint32(1048576-aP) >> 2)
	dS = aP | 1071644672
	ae = cl - 1022
cH:
	U = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(dS)<<32|er&4294967295), float64(-1))
	fv = base.F64_mul(U, base.F64_mul(U, float64(0.5)))
	if dR != 0 {
		a4 = U
		cm = ae
		a5 = fv
		fz = bN
		goto M
	}
	if base.F64_eq(U, float64(0)) != 0 {
		goto cI
	}
	fx = base.F64_mul(fv, base.F64_add(base.F64_mul(U, float64(-0.6666666666666666)), float64(1)))
	if ae == 0 {
		goto cJ
	}
	fy = base.F64_convert_i32_s(ae)
	x = base.F64_sub(base.F64_mul(fy, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(fx, base.F64_add(bN, base.F64_mul(fy, float64(1.9082149292705877e-10)))), U))
	goto d
cK:
	cl = int32(uint32(aO) >> 20)
	dQ = aO
	bN = c6
	er = bv
	goto N
O:
	ft = float64(1)
	bM = base.F64_add(a, ft)
	cK = base.I64_reinterpret_f64(bM)
	dP = base.I32_wrap_i64(cK >> 52)
	if 1023 < dP {
		goto cL
	}
	fu = base.F64_sub(a, base.F64_add(bM, float64(-1)))
cM:
	cl = dP
	dQ = base.I32_wrap_i64(int64(uint64(cK) >> 32))
	bN = base.F64_div(fu, bM)
	er = cK
	goto N
bu:
	if 4845873199050653695 < uint64(bv) {
		goto cK
	}
	goto O
cN:
	if 3218259651 < uint32(aO-1) {
		goto O
	}
	a4 = a
	cm = 0
	a5 = base.F64_mul(a, base.F64_mul(a, float64(0.5)))
	fz = c6
	goto M
bt:
	ck = aO & 2147483647
	if 1072693248 <= uint32(ck) {
		goto cO
	}
	if 1042284543 < uint32(ck) {
		goto cN
	}
	dO = 0
	if base.B2i32(base.F64_gt(base.F64_add(a, float64(1.8014398509481984e+16)), float64(0)) == dO)|base.B2i32(1016070144 <= uint32(ck)) == dO {
		goto cP
	}
	x = base.F64_add(a, base.F64_mul(base.F64_mul(a, a), float64(-0.5)))
	goto d
cO:
	if base.F64_eq(a, float64(-1)) == 0 {
		fs = base.F64_sub(a, a)
		x = base.F64_div(fs, fs)
		goto d
	}
	ii = *(*float64)(unsafe.Add(b, _consts[33]))
	x = base.F64_div(float64(-1.8014398509481984e+16), ii)
	goto d
cP:
	x = a
	goto d
cL:
	fu = base.F64_add(base.F64_sub(a, bM), ft)
	goto cM
cG:
	dR = aP
	dS = aP | 1072693248
	ae = cl - 1023
	goto cH
cI:
	if ae == 0 {
		fC = c6
		goto L
	}
	fw = base.F64_convert_i32_s(ae)
	x = base.F64_add(base.F64_mul(fw, float64(0.6931471803691238)), base.F64_add(bN, base.F64_mul(fw, float64(1.9082149292705877e-10))))
	goto d
cJ:
	x = base.F64_sub(U, fx)
	goto d
cF:
	x = base.F64_sub(a4, base.F64_sub(a5, base.F64_mul(bO, base.F64_add(a5, fA))))
	goto d
P:
	E = fS
	goto h
Q:
	fJ = base.F64_mul(j, float64(0.5))
	L = base.F64_mul(j, fJ)
	fK = base.F64_add(base.F64_mul(L, base.F64_add(base.F64_mul(L, base.F64_add(base.F64_mul(L, base.F64_add(base.F64_mul(L, base.F64_add(base.F64_mul(L, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	fL = base.F64_sub(float64(3), base.F64_mul(fJ, fK))
	fM = base.F64_mul(L, base.F64_div(base.F64_sub(fK, fL), base.F64_sub(float64(6), base.F64_mul(j, fL))))
	if G == 0 {
		goto cQ
	}
	ax = base.F64_sub(base.F64_sub(base.F64_mul(j, base.F64_sub(fM, c7)), c7), L)
	switch G + 1 {
	case 0:
		goto cR
	default:
	case 2:
		goto cS
	}
	dU = G << 20
	fO = base.F64_reinterpret_i64(base.I64_extend_i32_u(dU+1072693248) << 32)
	if uint32(G-57) <= 4294967237 {
		goto cT
	}
	if uint32(G) <= 19 {
		goto cU
	}
	fQ = base.F64_add(ax, base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-dU)<<32))
	fR = float64(1)
cV:
	fS = base.F64_mul(base.F64_add(base.F64_sub(j, fQ), fR), fO)
	goto P
y:
	fI = base.F64_sub(bQ, bP)
	j = fI
	c7 = base.F64_sub(base.F64_sub(bQ, fI), bP)
	G = co
	goto Q
z:
	if bi != 0 {
		goto cW
	}
	fG = float64(0.5)
cX:
	dT = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), fG))
	fH = base.F64_convert_i32_s(dT)
	bP = base.F64_mul(fH, float64(1.9082149292705877e-10))
	co = dT
	bQ = base.F64_add(a, base.F64_mul(fH, float64(-0.6931471803691238)))
	goto y
bq:
	if uint32(af) < 1082535490 {
		goto cY
	}
	if 2146435072 <= uint32(af) {
		goto cZ
	}
	if base.F64_gt(a, float64(709.782712893384)) != 0 {
		ho = 25936976
		ij = *(*float64)(unsafe.Add(b, _consts[20]))
		ik = *(*float64)(unsafe.Add(b, _consts[20]))
		E = base.F64_mul(ij, ik)
		goto h
	}
cY:
	if base.F64_lt(base.F64_add(a, float64(1e-300)), float64(0)) == 0 {
		goto z
	}
	if bi != 0 {
		fS = float64(-1)
		goto P
	}
	goto z
cZ:
	if bi != 0 {
		goto c0
	}
	fD = a
c1:
	if base.I32_wrap_i64(es)|cn&1048575 != 0 {
		goto c2
	}
	fE = fD
c3:
	E = fE
	goto h
c0:
	fD = float64(-1)
	goto c1
c2:
	fE = base.F64_add(a, a)
	goto c3
br:
	if 1072734897 < uint32(af) {
		goto z
	}
	if bi != 0 {
		bP = float64(-1.9082149292705877e-10)
		co = -1
		bQ = base.F64_add(a, float64(0.6931471803691238))
		goto y
	}
	bP = float64(1.9082149292705877e-10)
	co = 1
	bQ = base.F64_add(a, float64(-0.6931471803691238))
	goto y
bs:
	j = a
	c7 = float64(0)
	G = 0
	goto Q
cW:
	fG = float64(-0.5)
	goto cX
cQ:
	E = base.F64_sub(j, base.F64_sub(base.F64_mul(j, fM), L))
	goto h
cS:
	if base.F64_lt(j, float64(-0.25)) != 0 {
		goto c4
	}
	fN = base.F64_sub(j, ax)
	E = base.F64_add(base.F64_add(fN, fN), float64(1))
	goto h
cR:
	E = base.F64_add(base.F64_mul(base.F64_sub(j, ax), float64(0.5)), float64(-0.5))
	goto h
c4:
	E = base.F64_mul(base.F64_sub(ax, base.F64_add(j, float64(0.5))), float64(-2))
	goto h
cT:
	c8 = base.F64_add(base.F64_sub(j, ax), float64(1))
	if G == 1024 {
		goto c5
	}
	fP = base.F64_mul(c8, fO)
c6:
	E = base.F64_add(fP, float64(-1))
	goto h
c5:
	fP = base.F64_mul(base.F64_add(c8, c8), float64(8.98846567431158e+307))
	goto c6
cU:
	fQ = ax
	fR = base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-int32(base.Ui32(int32(2097152))>>(uint(G)%32))) << 32)
	goto cV
bm:
	a6 = base.F64_mul(a, a)
	goto r
bn:
	m.StepsLeft = c - 1
	c9 = Fn10842(m, base.F64_abs(a))
	b = m.M
	c = m.StepsLeft
	da = base.F64_add(c9, float64(1))
	if uint32(ag) < 1015021568 {
		db = da
		goto J
	}
	a6 = base.F64_add(base.F64_div(base.F64_mul(c9, c9), base.F64_add(da, da)), float64(1))
	goto r
bo:
	m.StepsLeft = c - 1
	fT = Fn10832(m, base.F64_abs(a))
	b = m.M
	c = m.StepsLeft
	fU = float64(0.5)
	a6 = base.F64_add(base.F64_mul(fT, fU), base.F64_div(fU, fT))
	goto r
bp:
	m.StepsLeft = c - 1
	im = Fn10832(m, base.F64_abs(a))
	b = m.M
	c = m.StepsLeft
	a6 = base.F64_mul(im, float64(0.5))
	goto r
bh:
	ay = base.F64_add(a, a)
	goto p
bi:
	if base.B2i32(uint32(ah) < 1043333120)&base.F64_gt(base.F64_add(a, float64(1e+307)), float64(1)) != 0 {
		fV = a
		goto bl
	}
	m.StepsLeft = c - 1
	N = Fn10842(m, base.F64_abs(a))
	b = m.M
	c = m.StepsLeft
	if !(uint32(ah) <= 1072693247) {
		ay = base.F64_mul(a7, base.F64_add(N, base.F64_div(N, base.F64_add(N, float64(1)))))
		goto p
	}
	ay = base.F64_mul(a7, base.F64_sub(base.F64_add(N, N), base.F64_div(base.F64_mul(N, N), base.F64_add(N, float64(1)))))
	goto p
bj:
	m.StepsLeft = c - 1
	io = Fn10832(m, base.F64_abs(a))
	b = m.M
	c = m.StepsLeft
	ay = base.F64_mul(a7, io)
	goto p
bk:
	m.StepsLeft = c - 1
	ip = Fn10832(m, base.F64_add(base.F64_abs(a), float64(-1246.9717778273416)))
	b = m.M
	c = m.StepsLeft
	eu = base.I64_reinterpret_f64(ip)
	ay = base.F64_mul(base.F64_add(a7, a7), base.F64_mul(base.F64_reinterpret_i64(eu&4503599627370495|9214364837600034816), base.F64_reinterpret_i64(eu&-4503599627370496+3490289711212134400)))
	goto p
bd:
	fW = base.F64_div(float64(1), a)
	if !(0 <= cL) {
		d = base.F64_add(fW, float64(-1))
		goto a
	}
	d = base.F64_add(fW, float64(1))
	goto a
be:
	if base.B2i32(uint32(bj) < 1043333120)&base.F64_gt(base.F64_add(a, float64(1e+300)), float64(1)) != 0 {
		d = a
		goto a
	}
	dc = base.F64_abs(a)
	if 1072693248 <= uint32(bj) {
		goto c7
	}
	n = base.F64_mul(dc, float64(-2))
	ew = base.I64_reinterpret_f64(n)
	cr = base.I32_wrap_i64(int64(uint64(ew) >> 32))
	bl = cr & -2147483648
	aj = cr & 2147483647
	if 1078159482 <= uint32(aj) {
		goto c8
	}
	if 1071001155 <= uint32(aj) {
		goto c9
	}
	if 1016070143 < uint32(aj) {
		goto da
	}
	iv = *(*float64)(unsafe.Add(b, _consts[20]))
	gf = base.F64_add(n, iv)
	y = base.F64_sub(n, base.F64_sub(gf, gf))
i:
	bV = base.F64_div(base.F64_neg(y), base.F64_add(y, float64(2)))
	goto I
c7:
	k = base.F64_add(dc, dc)
	ev = base.I64_reinterpret_f64(k)
	cp = base.I32_wrap_i64(int64(uint64(ev) >> 32))
	bk = cp & -2147483648
	ai = cp & 2147483647
	if 1078159482 <= uint32(ai) {
		goto db
	}
	if 1071001155 <= uint32(ai) {
		goto dc
	}
	if 1016070143 < uint32(ai) {
		goto dd
	}
	is = *(*float64)(unsafe.Add(b, _consts[20]))
	fZ = base.F64_add(k, is)
	F = base.F64_sub(k, base.F64_sub(fZ, fZ))
j:
	bV = base.F64_sub(float64(1), base.F64_div(float64(2), base.F64_add(F, float64(2))))
	goto I
R:
	F = gc
	goto j
S:
	f3 = base.F64_mul(l, float64(0.5))
	O = base.F64_mul(l, f3)
	f4 = base.F64_add(base.F64_mul(O, base.F64_add(base.F64_mul(O, base.F64_add(base.F64_mul(O, base.F64_add(base.F64_mul(O, base.F64_add(base.F64_mul(O, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	f5 = base.F64_sub(float64(3), base.F64_mul(f3, f4))
	f6 = base.F64_mul(O, base.F64_div(base.F64_sub(f4, f5), base.F64_sub(float64(6), base.F64_mul(l, f5))))
	if H == 0 {
		goto de
	}
	az = base.F64_sub(base.F64_sub(base.F64_mul(l, base.F64_sub(f6, dd)), dd), O)
	switch H + 1 {
	case 0:
		goto df
	default:
	case 2:
		goto dg
	}
	dW = H << 20
	f8 = base.F64_reinterpret_i64(base.I64_extend_i32_u(dW+1072693248) << 32)
	if uint32(H-57) <= 4294967237 {
		goto dh
	}
	if uint32(H) <= 19 {
		goto di
	}
	ga = base.F64_add(az, base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-dW)<<32))
	gb = float64(1)
dj:
	gc = base.F64_mul(base.F64_add(base.F64_sub(l, ga), gb), f8)
	goto R
A:
	f2 = base.F64_sub(bS, bR)
	l = f2
	dd = base.F64_sub(base.F64_sub(bS, f2), bR)
	H = cq
	goto S
B:
	if bk != 0 {
		goto dk
	}
	f0 = float64(0.5)
dl:
	dV = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(k, float64(1.4426950408889634)), f0))
	f1 = base.F64_convert_i32_s(dV)
	bR = base.F64_mul(f1, float64(1.9082149292705877e-10))
	cq = dV
	bS = base.F64_add(k, base.F64_mul(f1, float64(-0.6931471803691238)))
	goto A
db:
	if uint32(ai) < 1082535490 {
		goto dm
	}
	if 2146435072 <= uint32(ai) {
		goto dn
	}
	if base.F64_gt(k, float64(709.782712893384)) != 0 {
		hp = 25936976
		iq = *(*float64)(unsafe.Add(b, _consts[20]))
		ir = *(*float64)(unsafe.Add(b, _consts[20]))
		F = base.F64_mul(iq, ir)
		goto j
	}
dm:
	if base.F64_lt(base.F64_add(k, float64(1e-300)), float64(0)) == 0 {
		goto B
	}
	if bk != 0 {
		gc = float64(-1)
		goto R
	}
	goto B
dn:
	if bk != 0 {
		goto do
	}
	fX = k
dp:
	if base.I32_wrap_i64(ev)|cp&1048575 != 0 {
		goto dq
	}
	fY = fX
dr:
	F = fY
	goto j
do:
	fX = float64(-1)
	goto dp
dq:
	fY = base.F64_add(k, k)
	goto dr
dc:
	if 1072734897 < uint32(ai) {
		goto B
	}
	if bk != 0 {
		bR = float64(-1.9082149292705877e-10)
		cq = -1
		bS = base.F64_add(k, float64(0.6931471803691238))
		goto A
	}
	bR = float64(1.9082149292705877e-10)
	cq = 1
	bS = base.F64_add(k, float64(-0.6931471803691238))
	goto A
dd:
	l = k
	dd = float64(0)
	H = 0
	goto S
dk:
	f0 = float64(-0.5)
	goto dl
de:
	F = base.F64_sub(l, base.F64_sub(base.F64_mul(l, f6), O))
	goto j
dg:
	if base.F64_lt(l, float64(-0.25)) != 0 {
		goto ds
	}
	f7 = base.F64_sub(l, az)
	F = base.F64_add(base.F64_add(f7, f7), float64(1))
	goto j
df:
	F = base.F64_add(base.F64_mul(base.F64_sub(l, az), float64(0.5)), float64(-0.5))
	goto j
ds:
	F = base.F64_mul(base.F64_sub(az, base.F64_add(l, float64(0.5))), float64(-2))
	goto j
dh:
	de = base.F64_add(base.F64_sub(l, az), float64(1))
	if H == 1024 {
		goto dt
	}
	f9 = base.F64_mul(de, f8)
du:
	F = base.F64_add(f9, float64(-1))
	goto j
dt:
	f9 = base.F64_mul(base.F64_add(de, de), float64(8.98846567431158e+307))
	goto du
di:
	ga = az
	gb = base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-int32(base.Ui32(int32(2097152))>>(uint(H)%32))) << 32)
	goto dj
T:
	y = gt
	goto i
U:
	gj = base.F64_mul(o, float64(0.5))
	P = base.F64_mul(o, gj)
	gk = base.F64_add(base.F64_mul(P, base.F64_add(base.F64_mul(P, base.F64_add(base.F64_mul(P, base.F64_add(base.F64_mul(P, base.F64_add(base.F64_mul(P, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	gl = base.F64_sub(float64(3), base.F64_mul(gj, gk))
	gm = base.F64_mul(P, base.F64_div(base.F64_sub(gk, gl), base.F64_sub(float64(6), base.F64_mul(o, gl))))
	if I == 0 {
		goto dv
	}
	aA = base.F64_sub(base.F64_sub(base.F64_mul(o, base.F64_sub(gm, df)), df), P)
	switch I + 1 {
	case 0:
		goto dw
	default:
	case 2:
		goto dx
	}
	dY = I << 20
	gp = base.F64_reinterpret_i64(base.I64_extend_i32_u(dY+1072693248) << 32)
	if uint32(I-57) <= 4294967237 {
		goto dy
	}
	if uint32(I) <= 19 {
		goto dz
	}
	gr = base.F64_add(aA, base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-dY)<<32))
	gs = float64(1)
dA:
	gt = base.F64_mul(base.F64_add(base.F64_sub(o, gr), gs), gp)
	goto T
C:
	gi = base.F64_sub(bU, bT)
	o = gi
	df = base.F64_sub(base.F64_sub(bU, gi), bT)
	I = cs
	goto U
D:
	if bl != 0 {
		goto dB
	}
	gg = float64(0.5)
dC:
	dX = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(n, float64(1.4426950408889634)), gg))
	gh = base.F64_convert_i32_s(dX)
	bT = base.F64_mul(gh, float64(1.9082149292705877e-10))
	cs = dX
	bU = base.F64_add(n, base.F64_mul(gh, float64(-0.6931471803691238)))
	goto C
c8:
	if uint32(aj) < 1082535490 {
		goto dD
	}
	if 2146435072 <= uint32(aj) {
		goto dE
	}
	if base.F64_gt(n, float64(709.782712893384)) != 0 {
		hq = 25936976
		it = *(*float64)(unsafe.Add(b, _consts[20]))
		iu = *(*float64)(unsafe.Add(b, _consts[20]))
		y = base.F64_mul(it, iu)
		goto i
	}
dD:
	if base.F64_lt(base.F64_add(n, float64(1e-300)), float64(0)) == 0 {
		goto D
	}
	if bl != 0 {
		gt = float64(-1)
		goto T
	}
	goto D
dE:
	if bl != 0 {
		goto dF
	}
	gd = n
dG:
	if base.I32_wrap_i64(ew)|cr&1048575 != 0 {
		goto dH
	}
	ge = gd
dI:
	y = ge
	goto i
dF:
	gd = float64(-1)
	goto dG
dH:
	ge = base.F64_add(n, n)
	goto dI
c9:
	if 1072734897 < uint32(aj) {
		goto D
	}
	if bl != 0 {
		bT = float64(-1.9082149292705877e-10)
		cs = -1
		bU = base.F64_add(n, float64(0.6931471803691238))
		goto C
	}
	bT = float64(1.9082149292705877e-10)
	cs = 1
	bU = base.F64_add(n, float64(-0.6931471803691238))
	goto C
da:
	o = n
	df = float64(0)
	I = 0
	goto U
dB:
	gg = float64(-0.5)
	goto dC
dv:
	y = base.F64_sub(o, base.F64_sub(base.F64_mul(o, gm), P))
	goto i
dx:
	if base.F64_lt(o, float64(-0.25)) != 0 {
		goto dJ
	}
	gn = base.F64_sub(o, aA)
	y = base.F64_add(base.F64_add(gn, gn), float64(1))
	goto i
dw:
	y = base.F64_add(base.F64_mul(base.F64_sub(o, aA), float64(0.5)), float64(-0.5))
	goto i
dJ:
	y = base.F64_mul(base.F64_sub(aA, base.F64_add(o, float64(0.5))), float64(-2))
	goto i
dy:
	dg = base.F64_add(base.F64_sub(o, aA), float64(1))
	if I == 1024 {
		goto dK
	}
	gq = base.F64_mul(dg, gp)
dL:
	y = base.F64_add(gq, float64(-1))
	goto i
dK:
	gq = base.F64_mul(base.F64_add(dg, dg), float64(8.98846567431158e+307))
	goto dL
dz:
	gr = aA
	gs = base.F64_reinterpret_i64(base.I64_extend_i32_u(1072693248-int32(base.Ui32(int32(2097152))>>(uint(I)%32))) << 32)
	goto dA
bf:
	gu = base.F64_neg(bV)
	goto bg
a7:
	gv = base.F64_sub(a, a)
	d = base.F64_div(gv, gv)
	goto a
a8:
	if 9218868437227405312 <= uint64(a0) {
		goto dM
	}
	cM = base.I64_reinterpret_f64(a)
	ct = base.I32_wrap_i64(int64(uint64(cM) >> 32))
	if ct <= 1048575 {
		goto dN
	}
	bW = a
	d0 = 0
	aQ = ct
dO:
	if 2146435072 <= aQ {
		goto dP
	}
	d1 = 20
	d2 = 1048575
	bm = aQ & d2
	d3 = bm + 614244
	R = aQ>>(uint(d1)%32) + d0 + int32(uint32(d3)>>(uint(d1)%32)) - 1023
	h = base.F64_add(base.F64_reinterpret_i64(base.I64_reinterpret_f64(bW)&4294967295|base.I64_extend_i32_u(d3&1048576|bm^1072693248)<<32), float64(-1))
	d4 = 2
	if uint32((aQ+d4)&d2) <= uint32(d4) {
		goto dQ
	}
	aB = base.F64_div(h, base.F64_add(h, float64(2)))
	dh = base.F64_mul(aB, aB)
	aC = base.F64_mul(dh, dh)
	bX = base.F64_add(base.F64_mul(aC, base.F64_add(base.F64_mul(aC, base.F64_add(base.F64_mul(aC, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(dh, base.F64_add(base.F64_mul(aC, base.F64_add(base.F64_mul(aC, base.F64_add(base.F64_mul(aC, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735))))
	bY = base.F64_convert_i32_s(R)
	if 0 < bm-398458|(440401-bm) {
		goto dR
	}
	if R == 0 {
		goto dS
	}
	gA = base.F64_sub(base.F64_mul(bY, float64(0.6931471803691238)), base.F64_sub(base.F64_add(base.F64_mul(aB, base.F64_sub(h, bX)), base.F64_mul(bY, float64(-1.9082149292705877e-10))), h))
dT:
	z = gA
f:
	d = base.F64_add(z, float64(0.6931471805599453))
	goto a
dM:
	d = base.F64_add(a, a)
	goto a
dN:
	if base.I32_wrap_i64(cM)|ct&2147483647 == 0 {
		goto dU
	}
	if cM < 0 {
		goto dV
	}
	gw = base.F64_mul(a, float64(1.8014398509481984e+16))
	bW = gw
	d0 = -54
	aQ = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(gw)) >> 32))
	goto dO
dU:
	ix = *(*float64)(unsafe.Add(b, _consts[26]))
	z = base.F64_div(float64(-1.8014398509481984e+16), ix)
	goto f
dV:
	z = base.F64_div(base.F64_sub(a, a), float64(0))
	goto f
dP:
	z = base.F64_add(bW, bW)
	goto f
dQ:
	if base.F64_eq(h, float64(0)) != 0 {
		goto dW
	}
	gy = base.F64_mul(base.F64_mul(h, h), base.F64_add(base.F64_mul(h, float64(-0.3333333333333333)), float64(0.5)))
	if R == 0 {
		goto dX
	}
	gz = base.F64_convert_i32_s(R)
	z = base.F64_sub(base.F64_mul(gz, float64(0.6931471803691238)), base.F64_sub(base.F64_add(gy, base.F64_mul(gz, float64(-1.9082149292705877e-10))), h))
	goto f
dW:
	if R == 0 {
		gA = float64(0)
		goto dT
	}
	gx = base.F64_convert_i32_s(R)
	z = base.F64_add(base.F64_mul(gx, float64(0.6931471803691238)), base.F64_mul(gx, float64(1.9082149292705877e-10)))
	goto f
dX:
	z = base.F64_sub(h, gy)
	goto f
dR:
	bZ = base.F64_mul(h, base.F64_mul(h, float64(0.5)))
	if R != 0 {
		z = base.F64_sub(base.F64_mul(bY, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(bZ, base.F64_add(base.F64_mul(bY, float64(1.9082149292705877e-10)), base.F64_mul(aB, base.F64_add(bZ, bX)))), h))
		goto f
	}
	z = base.F64_add(h, base.F64_sub(base.F64_mul(aB, base.F64_add(bZ, bX)), bZ))
	goto f
dS:
	z = base.F64_sub(h, base.F64_mul(aB, base.F64_sub(h, bX)))
	goto f
a9:
	dn = float64(0)
	goto E
ba:
	gB = float64(-1)
	a8 = base.F64_add(base.F64_add(a, a), base.F64_div(gB, base.F64_add(a, base.F64_sqrt(base.F64_add(base.F64_mul(a, a), gB)))))
	cN = base.I64_reinterpret_f64(a8)
	cu = base.I32_wrap_i64(int64(uint64(cN) >> 32))
	if cu <= 1048575 {
		goto dY
	}
	b0 = a8
	d5 = 0
	aR = cu
dZ:
	if 2146435072 <= aR {
		goto d0
	}
	d6 = 20
	d7 = 1048575
	bn = aR & d7
	d8 = bn + 614244
	S = aR>>(uint(d6)%32) + d5 + int32(uint32(d8)>>(uint(d6)%32)) - 1023
	i = base.F64_add(base.F64_reinterpret_i64(base.I64_reinterpret_f64(b0)&4294967295|base.I64_extend_i32_u(d8&1048576|bn^1072693248)<<32), float64(-1))
	d9 = 2
	if uint32((aR+d9)&d7) <= uint32(d9) {
		goto d1
	}
	aD = base.F64_div(i, base.F64_add(i, float64(2)))
	di = base.F64_mul(aD, aD)
	aE = base.F64_mul(di, di)
	b1 = base.F64_add(base.F64_mul(aE, base.F64_add(base.F64_mul(aE, base.F64_add(base.F64_mul(aE, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(di, base.F64_add(base.F64_mul(aE, base.F64_add(base.F64_mul(aE, base.F64_add(base.F64_mul(aE, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735))))
	b2 = base.F64_convert_i32_s(S)
	if 0 < bn-398458|(440401-bn) {
		goto d2
	}
	if S == 0 {
		goto d3
	}
	gG = base.F64_sub(base.F64_mul(b2, float64(0.6931471803691238)), base.F64_sub(base.F64_add(base.F64_mul(aD, base.F64_sub(i, b1)), base.F64_mul(b2, float64(-1.9082149292705877e-10))), i))
d4:
	A = gG
g:
	d = A
	goto a
dY:
	if base.I32_wrap_i64(cN)|cu&2147483647 == 0 {
		goto d5
	}
	if cN < 0 {
		goto d6
	}
	gC = base.F64_mul(a8, float64(1.8014398509481984e+16))
	b0 = gC
	d5 = -54
	aR = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(gC)) >> 32))
	goto dZ
d5:
	iy = *(*float64)(unsafe.Add(b, _consts[26]))
	A = base.F64_div(float64(-1.8014398509481984e+16), iy)
	goto g
d6:
	A = base.F64_div(base.F64_sub(a8, a8), float64(0))
	goto g
d0:
	A = base.F64_add(b0, b0)
	goto g
d1:
	if base.F64_eq(i, float64(0)) != 0 {
		goto d7
	}
	gE = base.F64_mul(base.F64_mul(i, i), base.F64_add(base.F64_mul(i, float64(-0.3333333333333333)), float64(0.5)))
	if S == 0 {
		goto d8
	}
	gF = base.F64_convert_i32_s(S)
	A = base.F64_sub(base.F64_mul(gF, float64(0.6931471803691238)), base.F64_sub(base.F64_add(gE, base.F64_mul(gF, float64(-1.9082149292705877e-10))), i))
	goto g
d7:
	if S == 0 {
		gG = float64(0)
		goto d4
	}
	gD = base.F64_convert_i32_s(S)
	A = base.F64_add(base.F64_mul(gD, float64(0.6931471803691238)), base.F64_mul(gD, float64(1.9082149292705877e-10)))
	goto g
d8:
	A = base.F64_sub(i, gE)
	goto g
d2:
	b3 = base.F64_mul(i, base.F64_mul(i, float64(0.5)))
	if S != 0 {
		A = base.F64_sub(base.F64_mul(b2, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(b3, base.F64_add(base.F64_mul(b2, float64(1.9082149292705877e-10)), base.F64_mul(aD, base.F64_add(b3, b1)))), i))
		goto g
	}
	A = base.F64_add(i, base.F64_sub(base.F64_mul(aD, base.F64_add(b3, b1)), b3))
	goto g
d3:
	A = base.F64_sub(i, base.F64_mul(aD, base.F64_sub(i, b1)))
	goto g
V:
	B = gR
	goto c
W:
	b6 = base.F64_div(ba, base.F64_add(ba, float64(2)))
	X = base.F64_mul(b6, b6)
	gP = base.F64_mul(X, base.F64_add(base.F64_mul(X, base.F64_add(base.F64_mul(X, base.F64_add(base.F64_mul(X, base.F64_add(base.F64_mul(X, base.F64_add(base.F64_mul(X, base.F64_add(base.F64_mul(X, float64(0.14798198605116586)), float64(0.15313837699209373))), float64(0.1818357216161805))), float64(0.22222198432149784))), float64(0.2857142874366239))), float64(0.3999999999940942))), float64(0.6666666666666735)))
	if cx == 0 {
		goto d9
	}
	gQ = base.F64_convert_i32_s(cx)
	gR = base.F64_sub(base.F64_mul(gQ, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(bb, base.F64_add(base.F64_add(gO, base.F64_mul(gQ, float64(1.9082149292705877e-10))), base.F64_mul(b6, base.F64_add(bb, gP)))), ba))
	goto V
X:
	aT = ec & 1048575
	if uint32(aT) <= 434333 {
		goto ea
	}
	ed = int32(uint32(1048576-aT) >> 2)
	ee = aT | 1071644672
	ak = cw - 1022
eb:
	W = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(ee)<<32|ex&4294967295), float64(-1))
	gK = base.F64_mul(W, base.F64_mul(W, float64(0.5)))
	if ed != 0 {
		ba = W
		cx = ak
		bb = gK
		gO = b5
		goto W
	}
	if base.F64_eq(W, float64(0)) != 0 {
		goto ec
	}
	gM = base.F64_mul(gK, base.F64_add(base.F64_mul(W, float64(-0.6666666666666666)), float64(1)))
	if ak == 0 {
		goto ed
	}
	gN = base.F64_convert_i32_s(ak)
	B = base.F64_sub(base.F64_mul(gN, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(gM, base.F64_add(b5, base.F64_mul(gN, float64(1.9082149292705877e-10)))), W))
	goto c
ee:
	cw = int32(uint32(aS) >> 20)
	ec = aS
	b5 = dj
	ex = bw
	goto X
Y:
	gI = float64(1)
	b4 = base.F64_add(f, gI)
	cO = base.I64_reinterpret_f64(b4)
	eb = base.I32_wrap_i64(cO >> 52)
	if 1023 < eb {
		goto ef
	}
	gJ = base.F64_sub(f, base.F64_add(b4, float64(-1)))
eg:
	cw = eb
	ec = base.I32_wrap_i64(int64(uint64(cO) >> 32))
	b5 = base.F64_div(gJ, b4)
	ex = cO
	goto X
bc:
	if 4845873199050653695 < uint64(bw) {
		goto ee
	}
	goto Y
eh:
	if 3218259651 < uint32(aS-1) {
		goto Y
	}
	ba = f
	cx = 0
	bb = base.F64_mul(f, base.F64_mul(f, float64(0.5)))
	gO = dj
	goto W
bb:
	cv = aS & 2147483647
	if 1072693248 <= uint32(cv) {
		goto ei
	}
	if 1042284543 < uint32(cv) {
		goto eh
	}
	ea = 0
	if base.B2i32(base.F64_gt(base.F64_add(f, float64(1.8014398509481984e+16)), float64(0)) == ea)|base.B2i32(1016070144 <= uint32(cv)) == ea {
		goto ej
	}
	B = base.F64_add(f, base.F64_mul(base.F64_mul(f, f), float64(-0.5)))
	goto c
ei:
	if base.F64_eq(f, float64(-1)) == 0 {
		gH = base.F64_sub(f, f)
		B = base.F64_div(gH, gH)
		goto c
	}
	iz = *(*float64)(unsafe.Add(b, _consts[33]))
	B = base.F64_div(float64(-1.8014398509481984e+16), iz)
	goto c
ej:
	B = f
	goto c
ef:
	gJ = base.F64_add(base.F64_sub(f, b4), gI)
	goto eg
ea:
	ed = aT
	ee = aT | 1072693248
	ak = cw - 1023
	goto eb
ec:
	if ak == 0 {
		gR = dj
		goto V
	}
	gL = base.F64_convert_i32_s(ak)
	B = base.F64_add(base.F64_mul(gL, float64(0.6931471803691238)), base.F64_add(b5, base.F64_mul(gL, float64(1.9082149292705877e-10))))
	goto c
ed:
	B = base.F64_sub(W, gM)
	goto c
d9:
	B = base.F64_sub(ba, base.F64_sub(bb, base.F64_mul(b6, base.F64_add(bb, gP))))
	goto c
aZ:
	gX = base.F64_add(a, a)
	goto a6
a0:
	gW = a
	goto a5
a1:
	m.StepsLeft = c - 1
	iA = Fn10834(m, base.F64_abs(a))
	b = m.M
	c = m.StepsLeft
	b7 = base.F64_add(iA, float64(0.6931471805599453))
	goto H
a2:
	dk = base.F64_abs(a)
	gS = float64(1)
	m.StepsLeft = c - 1
	iB = Fn10834(m, base.F64_add(base.F64_add(dk, dk), base.F64_div(gS, base.F64_add(dk, base.F64_sqrt(base.F64_add(base.F64_mul(a, a), gS))))))
	b = m.M
	c = m.StepsLeft
	b7 = iB
	goto H
a3:
	gV = b7
	goto a4
aR:
	gY = base.F64_sub(a, a)
	d = base.F64_div(gY, gY)
	goto a
aS:
	d = base.F64_div(a, float64(0))
	goto a
aT:
	e = base.F64_add(dl, base.F64_div(base.F64_mul(b8, dl), gZ))
	goto aU
Z:
	C = ha
	goto b
aa:
	cb = base.F64_div(bc, base.F64_add(bc, float64(2)))
	Z = base.F64_mul(cb, cb)
	g8 = base.F64_mul(Z, base.F64_add(base.F64_mul(Z, base.F64_add(base.F64_mul(Z, base.F64_add(base.F64_mul(Z, base.F64_add(base.F64_mul(Z, base.F64_add(base.F64_mul(Z, base.F64_add(base.F64_mul(Z, float64(0.14798198605116586)), float64(0.15313837699209373))), float64(0.1818357216161805))), float64(0.22222198432149784))), float64(0.2857142874366239))), float64(0.3999999999940942))), float64(0.6666666666666735)))
	if cA == 0 {
		goto ek
	}
	g9 = base.F64_convert_i32_s(cA)
	ha = base.F64_sub(base.F64_mul(g9, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(bd, base.F64_add(base.F64_add(g7, base.F64_mul(g9, float64(1.9082149292705877e-10))), base.F64_mul(cb, base.F64_add(bd, g8)))), bc))
	goto Z
ab:
	aV = ei & 1048575
	if uint32(aV) <= 434333 {
		goto el
	}
	ej = int32(uint32(1048576-aV) >> 2)
	ek = aV | 1071644672
	al = cz - 1022
em:
	Y = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(ek)<<32|ey&4294967295), float64(-1))
	g3 = base.F64_mul(Y, base.F64_mul(Y, float64(0.5)))
	if ej != 0 {
		bc = Y
		cA = al
		bd = g3
		g7 = ca
		goto aa
	}
	if base.F64_eq(Y, float64(0)) != 0 {
		goto en
	}
	g5 = base.F64_mul(g3, base.F64_add(base.F64_mul(Y, float64(-0.6666666666666666)), float64(1)))
	if al == 0 {
		goto eo
	}
	g6 = base.F64_convert_i32_s(al)
	C = base.F64_sub(base.F64_mul(g6, float64(0.6931471803691238)), base.F64_sub(base.F64_sub(g5, base.F64_add(ca, base.F64_mul(g6, float64(1.9082149292705877e-10)))), Y))
	goto b
ep:
	cz = int32(uint32(aU) >> 20)
	ei = aU
	ca = dm
	ey = bx
	goto ab
ac:
	g1 = float64(1)
	b9 = base.F64_add(e, g1)
	cQ = base.I64_reinterpret_f64(b9)
	eh = base.I32_wrap_i64(cQ >> 52)
	if 1023 < eh {
		goto eq
	}
	g2 = base.F64_sub(e, base.F64_add(b9, float64(-1)))
er:
	cz = eh
	ei = base.I32_wrap_i64(int64(uint64(cQ) >> 32))
	ca = base.F64_div(g2, b9)
	ey = cQ
	goto ab
aW:
	if 4845873199050653695 < uint64(bx) {
		goto ep
	}
	goto ac
es:
	if 3218259651 < uint32(aU-1) {
		goto ac
	}
	bc = e
	cA = 0
	bd = base.F64_mul(e, base.F64_mul(e, float64(0.5)))
	g7 = dm
	goto aa
aV:
	cy = aU & 2147483647
	if 1072693248 <= uint32(cy) {
		goto et
	}
	if 1042284543 < uint32(cy) {
		goto es
	}
	eg = 0
	if base.B2i32(base.F64_gt(base.F64_add(e, float64(1.8014398509481984e+16)), float64(0)) == eg)|base.B2i32(1016070144 <= uint32(cy)) == eg {
		goto eu
	}
	C = base.F64_add(e, base.F64_mul(base.F64_mul(e, e), float64(-0.5)))
	goto b
et:
	if base.F64_eq(e, float64(-1)) == 0 {
		g0 = base.F64_sub(e, e)
		C = base.F64_div(g0, g0)
		goto b
	}
	iD = *(*float64)(unsafe.Add(b, _consts[33]))
	C = base.F64_div(float64(-1.8014398509481984e+16), iD)
	goto b
eu:
	C = e
	goto b
eq:
	g2 = base.F64_add(base.F64_sub(e, b9), g1)
	goto er
el:
	ej = aV
	ek = aV | 1072693248
	al = cz - 1023
	goto em
en:
	if al == 0 {
		ha = dm
		goto Z
	}
	g4 = base.F64_convert_i32_s(al)
	C = base.F64_add(base.F64_mul(g4, float64(0.6931471803691238)), base.F64_add(ca, base.F64_mul(g4, float64(1.9082149292705877e-10))))
	goto b
eo:
	C = base.F64_sub(Y, g5)
	goto b
ek:
	C = base.F64_sub(bc, base.F64_sub(bd, base.F64_mul(cb, base.F64_add(bd, g8))))
	goto b
aX:
	hc = base.F64_neg(hb)
	goto aY
aO:
	be = base.F64_add(a, a)
	goto G
aP:
	if bq|base.I32_wrap_i64(ez) == 0 {
		be = a
		goto G
	}
	em = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(base.F64_mul(a, float64(1.8014398509481984e+16))))>>32)) & 2147483647
	en = 696219795
	goto aQ
aE:
	if uint32(cB) < 1045430272 {
		ab = a
		goto l
	}
	m.StepsLeft = c - 1
	iE = Fn1573(m, a, float64(0), 0)
	b = m.M
	c = m.StepsLeft
	ab = iE
	goto l
aF:
	ab = base.F64_sub(a, a)
	goto l
aI:
	m.StepsLeft = c - 1
	iI = Fn1571(m, ce, cd)
	b = m.M
	c = m.StepsLeft
	ab = base.F64_neg(iI)
	goto l
aH:
	m.StepsLeft = c - 1
	iH = Fn1573(m, ce, cd, 1)
	b = m.M
	c = m.StepsLeft
	ab = base.F64_neg(iH)
	goto l
aG:
	m.StepsLeft = c - 1
	iG = Fn1571(m, ce, cd)
	b = m.M
	c = m.StepsLeft
	ab = iG
	goto l
aK:
	hC = *(*int32)(unsafe.Add(b, uint32(br)+4))
	hD = *(*int32)(unsafe.Add(b, uint32(hC)+68))
	hE = m.G1
	hF = *(*int32)(unsafe.Add(b, uint32(hE+172)))
	if hD != hF {
		goto o
	}
	goto aL
F:
	if uint64(an) < 18446743571198377984 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(base.I32_wrap_i64(an)&-1048576)))
	if aZ == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(am)+12)) = aX
	hK = int32(*(*uint8)(unsafe.Add(b, uint32(aZ)+273)))
	if hK != 1 {
		goto m
	}
	hL = *(*int32)(unsafe.Add(b, uint32(aZ)+28))
	if aX == hL {
		goto ev
	}
	m.StepsLeft = c - 1
	Fn1413(m, aZ, am+12)
	b = m.M
	c = m.StepsLeft
	goto m
aM:
	hJ = *(*int32)(unsafe.Add(b, uint32(base.I32_wrap_i64(an)&-1048576)))
	if hJ != 0 {
		goto m
	}
	goto aN
ev:
	*(*int32)(unsafe.Add(b, uint32(aZ)+28)) = 0
	goto m
}
func Fn4779(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, g, b4, o, b5, e, b6, b7, u, X, aB, b8, aC, b9, Y, aD int32
	var aE, ca, cb, cc, aF, cd, aG, ce, aH, v, aI, k, cf, cg, aJ, ch int32
	var ci, cj, ck, l, aK, cl, cm, aL, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, w, aM, aN, aO, Z, cw, aP, cx, p, q, cy, cz, cA, cB, E int32
	var cC, aQ, cD, n, cE, cF, aa, cG, cH, cI, aR, ab, cJ, cK, x, cL int32
	var h, cM, F, cN, cO, aS, aT, aU, G, aV, ac, aW, H, cP, aX, ad int32
	var aY, ae, cQ, cR, cS, cT, aZ, a0, a1, r, I, a2, cU, cV, cW, a3 int32
	var a4, a5, cX, af, cY, y, cZ, c0, c1, c2, c3, a6, c4, c5, J, c6 int32
	var i, c7, K, c8, c9, a7, a8, a9, L, ba, ag, bb, N, da, bc, O int32
	var bd, ah, db, dc, dd, de, be, bf, bg, s, P, bh, df, dg, dh, bi int32
	var bj, bk, di, ai, dj, z, dk, dl, dm, dn, do, bl, dp, dq, dr, ds int32
	var dt, du, dv, dw, bm, Q, dx, j, dy, R, dz, dA, bn, bo, bp, S int32
	var bq, aj, br, T, dB, bs, ak, bt, al, dC, dD, dE, dF, bu, bv, bw int32
	var t, U, bx, dG, dH, dI, by, bz, bA, dJ, am, dK, A, dL, dM, d int32
	var an, bB, dN, dO, dP, bC, dQ, dR, dS, bD, dT, dU, ao, dV, dW, dX int32
	var bE, dY, bF, dZ, bG, d0, d1, ap, d2, d3, d4, d5, bH, d6, d7, d8 int32
	var d9, aq, bI, bJ, ea, eb, bK, bL, bM, c, V, bN, ec, ed, ee, bO int32
	var ef, eg, eh, bP, ei, ej, ar, ek, el, em, bQ, en, bR, eo, ep, eq int32
	var bS, er, es, et, bT, eu, ev, bU, ew, ex, as, ey, ez, eA, bV, eB int32
	var eC, eD, eE, f int32
	var bW, at, B, au, W, bX, bY, eF, bZ, b0, eG, eH, av, aw, b1, eI int64
	var eJ, ax, ay, b2, eK, eL, az, aA, b3 int64
	var C float64
	D = l1
	g = 0
	b4 = m.G0
	o = b4 - 16
	m.G0 = o
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bW = *(*int64)(unsafe.Add(a, uint32(b5)))
	if bW&-4294967296 != -498216206336 {
		f = g
		goto a
	}
	e = base.I32_wrap_i64(bW)
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	u = *(*int32)(unsafe.Add(a, uint32(b7)))
	if base.B2i32(base.B2i32(u == 25358440)|base.B2i32(u == 25358528) == 0)&base.B2i32(u != 25358416) != 0 {
		f = g
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if X == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aC-4)))
	if b9&-2 != 2 {
		f = g
		goto a
	}
	Y = aB
	aD = aC
s:
	B = *(*int64)(unsafe.Add(a, uint32(aD)))
	if B&-4294967296 == -541165879296 {
		goto t
	}
	if 18446743528248705023 < uint64(B) {
		f = g
		goto a
	}
	C = base.F64_reinterpret_i64(B)
	aE = 0
	if base.B2i32(base.F64_ge(C, float64(-9.223372036854776e+18)) == aE)|base.B2i32(9218868437227405311 < uint64(B&9223372036854775807))|(base.B2i32(base.F64_le(C, float64(9.223372036854775e+18)) == aE)|base.F64_ne(C, base.F64_trunc(C))) != 0 {
		f = g
		goto a
	}
	au = base.I64_trunc_sat_f64_s(C)
u:
	if X == 0 {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aF = cc
w:
	W = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	if uint32(D-9) <= 1 {
		goto x
	}
	if base.B2i32(W&-17179869184 == -532575944704)|base.B2i32(uint64(W) < 18446743536838639616) != 0 {
		goto g
	}
	bX = W & -4294967296
	if bX == -489626271744 {
		goto g
	}
	if bX != -515396075520 {
		f = g
		goto a
	}
g:
	if X == 0 {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	aG = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aG-4)))
	if 2 < uint32(ce) {
		aH = aG
		goto k
	}
z:
	if u == 25358440 {
		f = g
		goto a
	}
A:
	v = 1
	aI = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if aI != 0 {
		p = v
		q = aI
		goto c
	}
	k = 0
	cf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf-16))))
	if cg&8 != 0 {
		l = k
		goto b
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if bZ&-4294967296 == -515396075520 {
		l = k
		goto b
	}
	aJ = base.I32_wrap_i64(bZ)
	if aJ == 0 {
		l = k
		goto b
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(aJ+40)))
	if base.B2i32(b0&8 == 0) == 0 {
		goto B
	}
	if b0&16 == 0 {
		l = k
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if ch != 0 {
		l = k
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if ci != 0 {
		l = k
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if cj != 0 {
		l = 1
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	l = base.B2i32(ck != 0)
b:
	aK = l
C:
	if aK != 0 {
		goto D
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl-16))))
	if cm&8 == 0 {
		p = v
		q = k
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cn = *(*int32)(unsafe.Add(a, uint32(aL)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	if cp != 25489056 {
		p = v
		q = k
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if cq == 0 {
		p = v
		q = k
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aL+16)))
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cr)+8))))
	ct = *(*int32)(unsafe.Add(a, uint32(e+32)))
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	w = *(*int32)(unsafe.Add(a, uint32(cv)))
	if base.B2i32(uint32(w) < 25493792)|base.B2i32(25494656 <= uint32(w)) != 0 {
		goto E
	}
	aM = 25494368
	if uint32(w) < uint32(aM) {
		goto F
	}
	aN = aM
G:
	if uint32(w) < 25494080 {
		goto H
	}
	aO = aN
I:
	Z = base.I32_div_s(w-aO, int32(24))
	if base.B2i32(14 < uint32(Z))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(Z)%32))&1 == 0) != 0 {
		goto J
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[34])))
	aP = cw
K:
	cx = base.I32_div_u_s(cs-ct, aP)
	p = v
	q = cx
c:
	if au < 0 {
		f = g
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(D<<3)+uint32(_consts[35])))
	if p&base.B2i32(uint64(eG+au) <= uint64(base.I64_extend_i32_u(q))) == 0 {
		f = g
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+296))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA<<3)+uint32(_consts[36]))))
	if cB&16 != 0 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	n = Fn4823(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cE = Fn4832(m, l0, n)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	aa = Fn11174(m, cF, cE, 0)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if cI == 25358528 {
		goto N
	}
	aR = 9
O:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+306)))
	if cJ == 1 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4733(m, ab, aa, aR)
	a = m.M
	b = m.StepsLeft
Q:
	x = 3
	cL = m.G0
	h = cL - 32
	m.G0 = h
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(F)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aS = *(*int32)(unsafe.Add(a, uint32(cO)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if aT == x {
		goto R
	}
	if aS != 25455664 {
		goto l
	}
	aU = F + 16
	G = 0
S:
	av = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	if av&4294967294 == 0 {
		r = x
		I = G
		goto h
	}
	if G != 0 {
		goto T
	}
	aV = -3
U:
	ac = aV + x
	aW = base.I32_wrap_i64(av) >> 1
	if uint32(ac) < uint32(aW) {
		ae = ac
		b1 = av
		goto m
	}
	aZ = ac
	a0 = aW
	a1 = G
V:
	r = aZ - a0 + 3
	I = a1
h:
	switch aT - 1 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8587116
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return f
r:
	at = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	if at&4294967294 != 2 {
		f = g
		goto a
	}
	Y = base.I32_wrap_i64(at)
	aD = base.I32_wrap_i64(int64(uint64(at) >> 32))
	goto s
t:
	au = base.I64_extend32_s(B)
	goto u
v:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aF = ca
	goto w
x:
	if W&-4294967296 == -493921239040 {
		goto g
	}
	f = g
	goto a
k:
	if u == 25358440 {
		f = g
		goto a
	}
	eF = int64(*(*uint32)(unsafe.Add(a, uint32(aH)+20)))
	if eF<<32 != -515396075520 {
		f = g
		goto a
	}
	goto A
y:
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	if uint32(base.I32_wrap_i64(bY)) <= 2 {
		goto z
	}
	aH = base.I32_wrap_i64(int64(uint64(bY) >> 32))
	goto k
B:
	aK = 1
	goto C
D:
	p = 0
	q = k
	goto c
J:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aP = 1
	goto K
F:
	aN = 25494080
	goto G
H:
	aO = 25493792
	goto I
L:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(E)+64))
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = cC + aQ
	cD = *(*int32)(unsafe.Add(a, uint32(E)+72))
	*(*int32)(unsafe.Add(a, uint32(E)+72)) = cD + aQ
	goto M
N:
	aR = 7
	goto O
P:
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4701(m, ab, aa, cK)
	a = m.M
	b = m.StepsLeft
	goto Q
Y:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if cZ == 0 {
		goto Z
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	a6 = c3
aa:
	eI = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = eI
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c5 = Fn4731(m, c4, o+8, y, 0)
	a = m.M
	b = m.StepsLeft
	J = 4
	c6 = m.G0
	i = c6 - 32
	m.G0 = i
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(K)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c9)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if a8 == 3 {
		goto ab
	}
	if a7 != 25455664 {
		goto n
	}
	a9 = K + 16
	L = 0
ac:
	ax = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	if ax&4294967294 == 0 {
		s = J
		P = L
		goto i
	}
	if L != 0 {
		goto ad
	}
	ba = -3
ae:
	ag = ba + J
	bb = base.I32_wrap_i64(ax) >> 1
	if uint32(ag) < uint32(bb) {
		ah = ag
		b2 = ax
		goto o
	}
	be = ag
	bf = bb
	bg = L
af:
	s = be - bf + 3
	P = bg
i:
	switch a8 - 1 {
	case 0:
		goto ag
	default:
	case 2:
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8587116
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 32
	goto Y
m:
	if b1&4294967288 == 0 {
		goto ai
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cT = Fn4829(m, cS, n, ae)
	a = m.M
	b = m.StepsLeft
	y = cT
	goto d
l:
	H = 0
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aX = *(*int32)(unsafe.Add(a, uint32(cP)))
	if aX == H {
		r = x
		I = H
		goto h
	}
	aw = *(*int64)(unsafe.Add(a, uint32(aX+24)))
	if aw&4294967294 == 0 {
		r = x
		I = H
		goto h
	}
	ad = 0
	aY = base.I32_wrap_i64(aw) >> 1
	if uint32(aY) <= uint32(ad) {
		aZ = ad
		a0 = aY
		a1 = H
		goto V
	}
	ae = ad
	b1 = aw
	goto m
R:
	if aS != 25455664 {
		goto l
	}
	eH = *(*int64)(unsafe.Add(a, uint32(F+24)))
	aU = F + 16
	G = base.B2i32(eH&4294967294 != 0)
	goto S
T:
	aV = -2
	goto U
ai:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cR = Fn4759(m, cQ, n, ae<<3+40)
	a = m.M
	b = m.StepsLeft
	y = cR
	goto d
X:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I != 0 {
		goto aj
	}
	af = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = af
	m.StepsLeft = b - 1
	cY = Fn4830(m, a4, r&255, a3-af, h+16)
	a = m.M
	b = m.StepsLeft
	y = cY
	goto d
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = a2
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a2
	m.StepsLeft = b - 1
	cW = Fn4830(m, cV, r&255, cU, h+8)
	a = m.M
	b = m.StepsLeft
	y = cW
	goto d
aj:
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = a5
	m.StepsLeft = b - 1
	cX = Fn4830(m, a4, r&255, a3, h+12)
	a = m.M
	b = m.StepsLeft
	y = cX
	goto d
Z:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a6 = c0
	goto aa
ak:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if dk == 0 {
		goto al
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bl = do
am:
	eK = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = eK
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	dq = Fn4807(m, dp, z, o+8, D)
	a = m.M
	b = m.StepsLeft
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if dr == 0 {
		goto an
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(dv-4)))
	bm = dw
ao:
	if 3 <= uint32(bm) {
		goto ap
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = d + 16
	bB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bB == dN {
		goto aq
	}
	bC = bB
ar:
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dR = 67
	*(*uint8)(unsafe.Add(a, uint32(bC+dQ))) = uint8(dR)
	dS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bD = dS + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bD
	ao = bD
as:
	dV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dV == ao {
		goto at
	}
	bE = ao
au:
	dY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(bE+dY))) = uint8(bF)
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bG = dZ + bF
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bG
	ap = bG
av:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = d2 + 1
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if d3 == ap {
		goto aw
	}
	bH = ap
ax:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(bH+d6))) = uint8(d7)
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d8 + 1
ay:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aq + 1
	m.StepsLeft = b - 1
	Fn4706(m, d, aq)
	a = m.M
	b = m.StepsLeft
	bI = aq
az:
	bJ = 1
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	bK = *(*int32)(unsafe.Add(a, uint32(eb)))
	if bK == 25358440 {
		goto aA
	}
	bL = 2
aB:
	if bK != 25358528 {
		goto aC
	}
	bM = 0
aD:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = c + 16
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bN == ec {
		goto aE
	}
	bO = bN
aF:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eg = 16
	*(*uint8)(unsafe.Add(a, uint32(bO+ef))) = uint8(eg)
	eh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bP = eh + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bP
	ar = bP
aG:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ek == ar {
		goto aH
	}
	bQ = ar
aI:
	en = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ+en))) = uint8(bR)
	eo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eo + bR
aJ:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eq + 1
	m.StepsLeft = b - 1
	Fn4706(m, c, aa)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, c, c5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, c, dq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, c, bI)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	er = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bS == er {
		goto aK
	}
	bT = bS
aL:
	eu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(bT+eu))) = uint8(D)
	ev = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bU = ev + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bU
	as = bU
aM:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ey == as {
		goto aN
	}
	bV = as
aO:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(bV+eB))) = uint8(bM)
	eC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eC + 1
aP:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eE)+308)) = 8424899
	f = bJ
	goto a
e:
	m.G0 = i + 32
	goto ak
o:
	if b2&4294967288 == 0 {
		goto aQ
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	de = Fn4829(m, dd, n, ah)
	a = m.M
	b = m.StepsLeft
	z = de
	goto e
n:
	N = 0
	da = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bc = *(*int32)(unsafe.Add(a, uint32(da)))
	if bc == N {
		s = J
		P = N
		goto i
	}
	ay = *(*int64)(unsafe.Add(a, uint32(bc+24)))
	if ay&4294967294 == 0 {
		s = J
		P = N
		goto i
	}
	O = 1
	bd = base.I32_wrap_i64(ay) >> (uint(O) % 32)
	if uint32(bd) <= uint32(O) {
		be = O
		bf = bd
		bg = N
		goto af
	}
	ah = O
	b2 = ay
	goto o
ab:
	if a7 != 25455664 {
		goto n
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(K+24)))
	a9 = K + 16
	L = base.B2i32(eJ&4294967294 != 0)
	goto ac
ad:
	ba = -2
	goto ae
aQ:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	dc = Fn4759(m, db, n, ah<<3+40)
	a = m.M
	b = m.StepsLeft
	z = dc
	goto e
ah:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if P != 0 {
		goto aR
	}
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ai
	m.StepsLeft = b - 1
	dj = Fn4830(m, bj, s&255, bi-ai, i+16)
	a = m.M
	b = m.StepsLeft
	z = dj
	goto e
ag:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bh
	df = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bh
	m.StepsLeft = b - 1
	dh = Fn4830(m, dg, s&255, df, i+8)
	a = m.M
	b = m.StepsLeft
	z = dh
	goto e
aR:
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bk
	m.StepsLeft = b - 1
	di = Fn4830(m, bj, s&255, bi, i+12)
	a = m.M
	b = m.StepsLeft
	z = di
	goto e
al:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bl = dl
	goto am
an:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bm = ds
	goto ao
ap:
	Q = 5
	dx = m.G0
	j = dx - 32
	m.G0 = j
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(R)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bn = *(*int32)(unsafe.Add(a, uint32(dA)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if bo == 3 {
		goto aS
	}
	if bn != 25455664 {
		goto p
	}
	bp = R + 16
	S = 0
aT:
	az = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	if az&4294967294 == 0 {
		t = Q
		U = S
		goto j
	}
	if S != 0 {
		goto aU
	}
	bq = -3
aV:
	aj = bq + Q
	br = base.I32_wrap_i64(az) >> 1
	if uint32(aj) < uint32(br) {
		al = aj
		b3 = az
		goto q
	}
	bu = aj
	bv = br
	bw = S
aW:
	t = bu - bv + 3
	U = bw
j:
	switch bo - 1 {
	case 0:
		goto aX
	default:
	case 2:
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8587116
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	dM = Fn11174(m, dL, A, 6)
	a = m.M
	b = m.StepsLeft
	bI = dM
	goto az
f:
	m.G0 = j + 32
	goto aZ
q:
	if b3&4294967288 == 0 {
		goto a0
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	dF = Fn4829(m, dE, n, al)
	a = m.M
	b = m.StepsLeft
	A = dF
	goto f
p:
	T = 0
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bs = *(*int32)(unsafe.Add(a, uint32(dB)))
	if bs == T {
		t = Q
		U = T
		goto j
	}
	aA = *(*int64)(unsafe.Add(a, uint32(bs+24)))
	if aA&4294967294 == 0 {
		t = Q
		U = T
		goto j
	}
	ak = 2
	bt = base.I32_wrap_i64(aA) >> 1
	if uint32(bt) <= uint32(ak) {
		bu = ak
		bv = bt
		bw = T
		goto aW
	}
	al = ak
	b3 = aA
	goto q
aS:
	if bn != 25455664 {
		goto p
	}
	eL = *(*int64)(unsafe.Add(a, uint32(R+24)))
	bp = R + 16
	S = base.B2i32(eL&4294967294 != 0)
	goto aT
aU:
	bq = -2
	goto aV
a0:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	dD = Fn4759(m, dC, n, al<<3+40)
	a = m.M
	b = m.StepsLeft
	A = dD
	goto f
aY:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if U != 0 {
		goto a1
	}
	am = 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = am
	m.StepsLeft = b - 1
	dK = Fn4830(m, bz, t&255, by-am, j+16)
	a = m.M
	b = m.StepsLeft
	A = dK
	goto f
aX:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = bx
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bx
	m.StepsLeft = b - 1
	dI = Fn4830(m, dH, t&255, dG, j+8)
	a = m.M
	b = m.StepsLeft
	A = dI
	goto f
a1:
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bA
	m.StepsLeft = b - 1
	dJ = Fn4830(m, bz, t&255, by, j+12)
	a = m.M
	b = m.StepsLeft
	A = dJ
	goto f
a2:
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(dT)
	dU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = dU
	goto as
aq:
	m.StepsLeft = b - 1
	dO = Fn1773(m, an, 1)
	a = m.M
	b = m.StepsLeft
	if dO == 0 {
		goto a2
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bC = dP
	goto ar
a3:
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(d0)
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = d1
	goto av
at:
	m.StepsLeft = b - 1
	dW = Fn1773(m, an, 1)
	a = m.M
	b = m.StepsLeft
	if dW == 0 {
		goto a3
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bE = dX
	goto au
a4:
	d9 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(d9)
	goto ay
aw:
	m.StepsLeft = b - 1
	d4 = Fn1773(m, an, 1)
	a = m.M
	b = m.StepsLeft
	if d4 == 0 {
		goto a4
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bH = d5
	goto ax
aA:
	bL = bJ
	goto aB
aC:
	bM = bL
	goto aD
a5:
	ei = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ei)
	ej = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ar = ej
	goto aG
aE:
	m.StepsLeft = b - 1
	ed = Fn11088(m, V, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ed == 0 {
		goto a5
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bO = ee
	goto aF
a6:
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ep)
	goto aJ
aH:
	m.StepsLeft = b - 1
	el = Fn11088(m, V, 1, 64)
	a = m.M
	b = m.StepsLeft
	if el == 0 {
		goto a6
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bQ = em
	goto aI
a7:
	ew = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ew)
	ex = *(*int32)(unsafe.Add(a, uint32(c)+20))
	as = ex
	goto aM
aK:
	m.StepsLeft = b - 1
	es = Fn11088(m, V, 1, 64)
	a = m.M
	b = m.StepsLeft
	if es == 0 {
		goto a7
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = et
	goto aL
a8:
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(eD)
	goto aP
aN:
	m.StepsLeft = b - 1
	ez = Fn11088(m, V, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ez == 0 {
		goto a8
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bV = eA
	goto aO
}
func Fn5061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aF, b, n, aG, aH, aI, aJ, aK, J, K, L, aL, t, N, aM, O int32
	var aN, P, Q, aO, R, aP, u, aQ, v, aR, S, T, U, aS, e, aT int32
	var aU, V, aV, aW, W, aX, aY, aZ, a0, d, h, X, Y, a1, o, w int32
	var Z, x, a2, f, y, aa, ab, a3, z, a4, ac, a5, A, a6, ad, ae int32
	var a7, i, a8, a9, ba, bb, p, af, bc, bd, be, bf, bg, bh, B, ag int32
	var ah, bi, ai, aj, bj, bk, bl, ak, al, bm, bn, bo, am, bp, bq, br int32
	var an, ao, j, bs, bt, C, bu, bv, bw, bx, D, by, bz, ap, aq, bA int32
	var bB, bC, ar, as, at, bD, bE, bF, bG, bH, k, bI, bJ, au, bK, bL int32
	var bM, E, bN, bO, bP, bQ, bR, q, bS, bT, bU, F, bV, bW, av, bX int32
	var bY, bZ, b0, aw, ax, b1, b2, ay, G, b3, b4, b5, b6, b7, g, b8 int32
	var az, b9, ca int32
	var l, cb, H, r, s, cc, aA, aB, cd, I, aC, aD, aE, ce, cf int64
	aF = m.G0
	b = aF - 160
	m.G0 = b
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	if l&-4294967296 != -498216206336 {
		H = l
		goto h
	}
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	if l == cb|-498216206336 {
		H = l
		goto h
	}
	n = base.I32_wrap_i64(l)
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+6)))
	if aJ&2 != 0 {
		goto p
	}
	L = n
q:
	H = base.I64_extend_i32_u(L) | -498216206336
h:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	t = aL + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	N = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	O = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(t) < uint32(O) {
		goto r
	}
s:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if P != 0 {
		goto t
	}
u:
	u = 1
i:
	if uint32(t) < uint32(O) {
		goto v
	}
w:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1304)))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+1304)) = uint8(S)
	T = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 135, T, S)
	a = m.M
	c = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(U < 2)|base.B2i32(U == 3) == 0 {
		goto x
	}
y:
	*(*uint8)(unsafe.Add(a, uint32(v)+1304)) = uint8(aR)
	g = T
b:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = b8 - az
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	m.G0 = b + 160
	m.StepsLeft = c
	return g & az
p:
	aK = *(*int32)(unsafe.Add(a, uint32(n+56)))
	J = *(*int32)(unsafe.Add(a, uint32(aK)+840))
	if J != 0 {
		goto z
	}
	K = n
A:
	L = K
	goto q
z:
	K = J
	goto A
j:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(l4))) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25436380
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aT == 0 {
		goto B
	}
	V = 1
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	m.StepsLeft = c - 1
	W = m.T0[aW].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, e, l0, l1, l3, V, V, b+29)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(W)
	if W != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if aX&1 != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 1 < aY {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aZ == 2 {
		goto C
	}
	a0 = m.G0
	d = a0 - 32
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	X = h & 7
	if X == 0 {
		goto D
	}
	Y = 1
	if h&Y != 0 {
		r = base.I64_extend_i32_u(int32(uint32(h)>>(uint(Y)%32))) | -541165879296
		goto e
	}
	if X != 4 {
		r = -523986010112
		goto e
	}
	r = base.I64_extend_i32_u(h&-8) | -485331304448
e:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a1
	m.StepsLeft = c - 1
	o = Fn6046(m, l0, d+8)
	a = m.M
	c = m.StepsLeft
	w = 0
	if o == w {
		i = w
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if Z&16 == 0 {
		goto E
	}
	f = o
	y = Z
F:
	aa = f + 8
	ab = y & 64
	if y&1024 != 0 {
		goto G
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ab != 0 {
		goto H
	}
	A = a5
I:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A + a6<<1
	ad = d + 28
	m.StepsLeft = c - 1
	Fn6418(m, ad, l0, d+20)
	a = m.M
	c = m.StepsLeft
	ae = ad
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	i = a7
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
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
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if ba == 0 {
		goto K
	}
	p = b + 16
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	if af&7 != 4 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(af&-8)+4))
	if bc != -3 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+64))
	m.StepsLeft = c - 1
	bf = m.T0[be].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	if bf == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0 + 12
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 100
	if B == 0 {
		goto L
	}
	ah = b + 108
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 48 | 4
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25377396
	ai = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	aj = b - -64
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if ak != 0 {
		goto M
	}
N:
	m.StepsLeft = c - 1
	bm = Fn7007(m, l0, ah, l3, aj)
	a = m.M
	c = m.StepsLeft
	if bm != 0 {
		goto l
	}
	k = 0
d:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	au = k
O:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	g = au
	goto b
r:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(aN) < uint32(b) {
		goto j
	}
	goto s
t:
	Q = 2
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	R = *(*int32)(unsafe.Add(a, uint32(aO)+568))
	if R == 0 {
		u = Q
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(P)+296))
	if aP != R {
		u = Q
		goto i
	}
	goto u
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+92+u<<2)))
	if uint32(aQ) < uint32(b) {
		goto j
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto y
B:
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aU)
	goto a
C:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto a
D:
	r = base.I64_extend_i32_u(h) | -489626271744
	goto e
E:
	m.StepsLeft = c - 1
	x = Fn5955(m, o, l0)
	a = m.M
	c = m.StepsLeft
	if x == 0 {
		i = w
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	f = x
	y = a2
	goto F
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ab != 0 {
		goto P
	}
	z = a3
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z + a4
	ac = d + 28
	m.StepsLeft = c - 1
	Fn6424(m, ac, l0, d+20)
	a = m.M
	c = m.StepsLeft
	ae = ac
	goto J
P:
	z = aa
	goto Q
H:
	A = aa
	goto I
K:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	g = bb
	goto b
f:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bM != 1 {
		goto m
	}
	E = 0
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+84))
	m.StepsLeft = c - 1
	bP = m.T0[bO].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, l0, l1, l3, b+48)
	a = m.M
	c = m.StepsLeft
	if bP == E {
		g = E
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if bQ != 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0 + 12
	q = b + 120
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	F = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if F != 1 {
		goto R
	}
	m.StepsLeft = c - 1
	bV = Fn5002(m, l0, l1, q)
	a = m.M
	c = m.StepsLeft
	if bV == 0 {
		G = E
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	av = bW
S:
	if av == 0 {
		goto T
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aw = *(*int32)(unsafe.Add(a, uint32(b0)+20))
	if aw == 0 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if ax == 0 {
		goto o
	}
	m.StepsLeft = c - 1
	b1 = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, q, p, l3, l4)
	a = m.M
	c = m.StepsLeft
	ay = b1
U:
	G = ay
n:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	g = G
	goto b
L:
	ag = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 39, ag, 1)
	a = m.M
	c = m.StepsLeft
	au = ag
	goto O
l:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if bo == 0 {
		goto V
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if bp&128 != 0 {
		goto W
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cf
	k = 1
	goto d
X:
	m.StepsLeft = c - 1
	bn = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, ah, l3, aj)
	a = m.M
	c = m.StepsLeft
	if bn != 0 {
		goto l
	}
	k = 0
	goto d
M:
	al = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if al != 0 {
		goto X
	}
	goto N
V:
	am = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 40, am, 1)
	a = m.M
	c = m.StepsLeft
	k = am
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(b)+68)))
	aA = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cc | aA
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 132
	aB = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 25362008
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = br
	ao = b + 40
	j = b + 112
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	cd = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(bs-16))) = cd
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(bt-8))) = I
	if I&-4294967296 != aA {
		goto g
	}
	C = base.I32_wrap_i64(I)
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+6)))
	if bx&2 == 0 {
		goto g
	}
	aC = *(*int64)(unsafe.Add(a, uint32(ao)))
	if aC&-4294967296 != -498216206336 {
		goto c
	}
	D = base.I32_wrap_i64(aC)
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ap = *(*int32)(unsafe.Add(a, uint32(bz)))
	if base.B2i32(ap != 25515568)&base.B2i32(ap != 25515592) != 0 {
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(D+16)))
	if aD&96 != 0 {
		goto c
	}
	aq = base.I32_wrap_i64(aD)
	if aq&128|base.B2i32(aq&7 == 6) != 0 {
		goto c
	}
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(D+32))))
	if aE == 0 {
		goto c
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(aE))+8)))
	if bA&14 == 0 {
		goto g
	}
c:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	bC = *(*int32)(unsafe.Add(a, uint32(C+56)))
	ar = *(*int32)(unsafe.Add(a, uint32(bC)+840))
	if ar != 0 {
		goto Y
	}
	as = C
Z:
	*(*int64)(unsafe.Add(a, uint32(bB-8))) = base.I64_extend_i32_u(as) | -498216206336
g:
	m.StepsLeft = c - 1
	at = Fn5155(m, l0, j, 0, 3)
	a = m.M
	c = m.StepsLeft
	if at != 0 {
		goto aa
	}
ab:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	k = at
	goto d
Y:
	as = ar
	goto Z
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	ce = *(*int64)(unsafe.Add(a, uint32(bD-16)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = ce
	goto ab
m:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+56))
	m.StepsLeft = c - 1
	b7 = m.T0[b6].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, e, l0, l1, p, l3, l4)
	a = m.M
	c = m.StepsLeft
	g = b7
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	av = F
	goto S
T:
	G = 1
	goto n
o:
	m.StepsLeft = c - 1
	b2 = Fn6978(m, l0, q, p, l3, l4)
	a = m.M
	c = m.StepsLeft
	ay = b2
	goto U
}
func Fn5322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aq, ar, b, H, j, I, J, k, as, l, K, L, N, h, f, at int32
	var n, O, au, P, av, aw, ax, o, Q, ay, az, aA, R, aB, S, aC int32
	var aD, aE, p, aF, aG, aH, T, aI, U, aJ, V, aK, aL, aM, W, q int32
	var aN, aO, aP, aQ, X, r, aR, d, aS, aT, g, aU, s, Y, aV, t int32
	var aW, u, Z, aX, v, aa, ab, aY, aZ, w, a0, a1, x, ac, a2, a3 int32
	var ad, a4, ae, y, af, a5, a6, z, a7, A, ag, B, a8, C, ah, a9 int32
	var D, ai, aj, ba, bb, i, bc, bd, be, e, bf, bg, E, bh, F, ak int32
	var bi, al, bj, bk, bl, bm, bn, bo, bp, G int32
	var bq, br, am, an, bs, bt, ao, ap, bu int64
	aq = l2
	ar = m.G0
	b = ar - 112
	m.G0 = b
	H = 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(j+20))))
	if bq<<32 == -532575944704 {
		G = H
		goto b
	}
	br = *(*int64)(unsafe.Add(a, uint32(j+48)))
	if br == -539018395649 {
		G = H
		goto b
	}
	I = 56
	J = *(*int32)(unsafe.Add(a, uint32(j+I)))
	k = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	K = b + I
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(l)
	am = *(*int64)(unsafe.Add(a, uint32(J+40)))
	if am&-4294967296 != -498216206336 {
		goto a
	}
	L = base.I32_wrap_i64(am)
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(L+16)))
	if N == 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(N - -64)))
	if an&-4294967296 == -498216206336 {
		goto h
	}
	h = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	f = l0 + 1212
	at = *(*int32)(unsafe.Add(a, uint32(l0)+1212))
	if f == at {
		goto j
	}
	P = K
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1232)))
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	if aw&2 != 0 {
		goto l
	}
m:
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(az)
a:
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	R = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt | -498216206336
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if aB != aE {
		goto n
	}
	ao = *(*int64)(unsafe.Add(a, uint32(S+16)))
	p = base.I32_wrap_i64(ao)
	if ao&-4294967296 != -498216206336 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH != 25377344 {
		goto d
	}
	ap = *(*int64)(unsafe.Add(a, uint32(p+16)))
	if ap&-4294967296 != -523986010112 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8590670
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8617616
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return G
h:
	h = base.I32_wrap_i64(an)
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+1224)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1212)) = n + 3816
	O = *(*int32)(unsafe.Add(a, uint32(n)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1216)) = O
	*(*int32)(unsafe.Add(a, uint32(O))) = f
	*(*int32)(unsafe.Add(a, uint32(n)+3820)) = f
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = au
	goto k
l:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if f == ax {
		goto q
	}
r:
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1232)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l0)+1228)) = 8533280
	*(*int32)(unsafe.Add(a, uint32(l0)+1224)) = h
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+1224)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1212)) = o + 3816
	Q = *(*int32)(unsafe.Add(a, uint32(o)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1216)) = Q
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+3820)) = f
	goto r
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	V = 16
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + V
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0 + V
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	m.StepsLeft = c - 1
	aK = Fn5154(m, l0, b+80)
	a = m.M
	c = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aK != 0 {
		i = 1
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(W+20))))
	if bu<<32 != -532575944704 {
		goto s
	}
t:
	q = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+16))))
	if aO&1 != 0 {
		i = q
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if aP < 2 {
		i = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -523986010112
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	X = b + 88
	r = 0
	aR = m.G0
	d = aR - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 12
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aS
	m.StepsLeft = c - 1
	aT = Fn6741(m, l0, X)
	a = m.M
	c = m.StepsLeft
	if aT == r {
		w = r
		goto f
	}
	g = l0 + 1128
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if g == aU {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aV
	t = l0 + 1104
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if t == aW {
		goto w
	}
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if g == aX {
		goto y
	}
z:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = ab
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if aY == ab {
		w = 1
		goto f
	}
	m.StepsLeft = c - 1
	aZ = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	w = aZ
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	m.G0 = d + 16
	if w != 0 {
		goto A
	}
	aj = q
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	i = aj
c:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if be != 0 {
		goto C
	}
D:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	G = i
	goto b
d:
	aI = *(*int32)(unsafe.Add(a, uint32(p+32)))
	U = aI
	goto e
o:
	T = base.I32_wrap_i64(ap)
	if T != 0 {
		U = T
		goto e
	}
	goto p
s:
	m.StepsLeft = c - 1
	Fn6612(m, W, l0)
	a = m.M
	c = m.StepsLeft
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = s + 3816
	Y = *(*int32)(unsafe.Add(a, uint32(s)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = Y
	*(*int32)(unsafe.Add(a, uint32(Y))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+3820)) = g
	goto v
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = u + 3936
	Z = *(*int32)(unsafe.Add(a, uint32(u)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = Z
	*(*int32)(unsafe.Add(a, uint32(Z))) = t
	*(*int32)(unsafe.Add(a, uint32(u)+3940)) = t
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = v + 3816
	aa = *(*int32)(unsafe.Add(a, uint32(v)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aa
	*(*int32)(unsafe.Add(a, uint32(aa))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+3820)) = g
	goto z
A:
	x = 1
	ac = b + 76
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+16))))
	if a3&x != 0 {
		goto E
	}
	m.StepsLeft = c - 1
	a9 = Fn1950(m, l0, ac, X, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	D = a9
g:
	ai = D
F:
	aj = ai
	goto B
E:
	ad = 0
	a4 = m.G0
	ae = 16
	y = a4 - ae
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ad
	af = 1
	m.StepsLeft = c - 1
	a5 = Fn6547(m, l0, af, 681, af, ad)
	a = m.M
	c = m.StepsLeft
	m.G0 = y + ae
	if a5 != 0 {
		D = x
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if a6 < 2 {
		D = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	z = l0 + 1104
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if z == a7 {
		goto G
	}
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	B = l0 + 1128
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if B == a8 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ai = 1
	goto F
G:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = A + 3936
	ag = *(*int32)(unsafe.Add(a, uint32(A)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = ag
	*(*int32)(unsafe.Add(a, uint32(ag))) = z
	*(*int32)(unsafe.Add(a, uint32(A)+3940)) = z
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = C + 3816
	ah = *(*int32)(unsafe.Add(a, uint32(C)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ah
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+3820)) = B
	goto J
C:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+1228)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	E = e + 1212
	bh = *(*int32)(unsafe.Add(a, uint32(e)+1212))
	if E == bh {
		goto K
	}
	al = e
L:
	*(*int32)(unsafe.Add(a, uint32(e)+1224)) = bg
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	*(*uint8)(unsafe.Add(a, uint32(al)+1232)) = uint8(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	goto D
K:
	*(*int32)(unsafe.Add(a, uint32(e)+1224)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+1212)) = F + 3816
	ak = *(*int32)(unsafe.Add(a, uint32(F)+3820))
	*(*int32)(unsafe.Add(a, uint32(e)+1216)) = ak
	*(*int32)(unsafe.Add(a, uint32(ak))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+3820)) = E
	bi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	al = bi
	goto L
}
func Fn5360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var c, j, r, Y, Z, aa, ab, ac, d, k, ad, ae, C, D, af, f int32
	var ag, ah, ai, aj, ak, al, am, l, E, an, ao, F, ap, aq, n, G int32
	var ar, as, at, au, s, H, av, t, bD, aw, g, I, ax, h, ay, az int32
	var aA, i, aB, J, e, K, aC, L, u, aD, aE, v, bE, N, aF, O int32
	var aG, aH, bF, w, x, aI, aJ, P, o, aK, y, z, aL, aM, aN, Q int32
	var aO, aP, aQ, aR, p, A, aS, aT, aU, aV, R, aW, aX, aY, aZ, q int32
	var B, a0, a1, a2, a3, S, a4, a5, a6, a7, bG, a8 int32
	var bH, T, a9, ba, bb, bc, U, bd, be, bI, bf, bJ, bg, bh, V, bi int64
	var bK, bj, bk, bl, bm, bL, bM, bn, bo, bN, bO, bp, bq, W, br, bs int64
	var bP, bQ, bt, bu, bv, bw, bR, bS, bx, bT, bU, by, bz, X, bA, bV int64
	var bW, bB, bC int64
	_ = bE
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1 < uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8608995
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609287
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8593768
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8593693
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(j) <= uint32(c) {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r != j-c {
		goto j
	}
	Y = 0
k:
	if Y != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Z != c+1 {
		goto g
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = c - 1
	d = *(*int32)(unsafe.Add(a, uint32(ab+ac<<2)))
	k = base.I32_clz(d)
	if k != 0 {
		goto l
	}
	ad = aa
m:
	ae = -1
	C = int32(int64(ad) | int64((d^ae)<<(uint(k)%32)))
	D = d << (uint(k) % 32)
	af = 16
	f = int32(uint32(D) >> (uint(af) % 32))
	ag = base.I32_div_u_s(C, f)
	ah = 65535
	ai = D & ah
	aj = ae << (uint(k) % 32)
	ak = int32(uint32(aj) >> (uint(af) % 32))
	al = 2
	am = c - al
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(ab+am<<(uint(al)%32)))))
	l = ag
	E = C - f*ag
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(l) <= 65535)&base.B2i32(uint32(l*ai) <= uint32(E<<16|ak)) == 0 {
		goto o
	}
	F = l
p:
	ap = C<<16 | ak - F*D
	aq = base.I32_div_u_s(ap, f)
	n = aq
	G = ap - aq*f
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(n) <= 65535)&base.B2i32(uint32(n*ai) <= uint32(G<<16|aj&ah)) == 0 {
		goto r
	}
	at = n
s:
	au = j + (c ^ -1)
	if uint32(j) < uint32(au) {
		goto f
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	s = base.I32_wrap_i64(int64(uint64(T) >> 32))
	if uint64(T) < 4294967296 {
		goto t
	}
	H = s
u:
	av = c << 2
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	t = base.I32_wrap_i64(int64(uint64(a9) >> 32))
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = base.I32_wrap_i64(a9)
	I = 1
	ax = g & I
	h = base.I32_wrap_i64(T)
	ay = -2
	az = g & ay
	aA = g - I
	i = au
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j-i) <= uint32(c) {
		goto a
	}
	aB = i << 2
	if aw != 0 {
		goto w
	}
	J = 4
x:
	if J != 0 {
		goto y
	}
	e = 4
z:
	K = e + av
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if aC == d {
		o = -1
		goto b
	}
	ba = base.I64_extend_i32_u(aC)
	bb = ba * base.I64_extend_i32_u(at+F<<16)
	L = *(*int32)(unsafe.Add(a, uint32(e+ac<<2)))
	u = L + base.I32_wrap_i64(bb)
	aD = base.I32_wrap_i64(int64(uint64(bb)>>32) + ba + base.I64_extend_i32_u(base.B2i32(uint32(u) < uint32(L))))
	aE = aD + 1
	v = L - aE*d
	bE = base.B2i32(uint32(u) < uint32(v))
	if uint32(u) < uint32(v) {
		goto A
	}
	N = aE
B:
	if uint32(u) < uint32(v) {
		goto C
	}
	aF = 0
D:
	O = aF + v
	if uint32(d) <= uint32(O) {
		goto E
	}
	aG = O
	aH = N
F:
	bF = *(*int32)(unsafe.Add(a, uint32(e+am<<2)))
	w = aG
	x = aH
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = base.I64_extend_i32_u(x) * bH
	aI = base.I32_wrap_i64(int64(uint64(bc) >> 32))
	if base.B2i32(uint32(aI) <= uint32(w))&(base.B2i32(w != aI)|base.B2i32(uint32(base.I32_wrap_i64(bc)) <= uint32(bF))) != 0 {
		o = x
		goto b
	}
	aJ = x - 1
	P = w + d
	if uint32(P+(0-d)) <= uint32(P) {
		w = P
		x = aJ
		goto G
	}
	o = aJ
b:
	if uint32(h) < uint32(g) {
		goto a
	}
	if g != 0 {
		goto H
	}
	aQ = 0
I:
	if uint32(h) <= uint32(c) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s+av))) = aQ
	if uint32(Z) < uint32(h) {
		goto a
	}
	bl = 0
	aR = 0
	if h != 1 {
		goto J
	}
	aW = aR
	bs = bl
K:
	aX = aW << 2
	aY = e + aX
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(aY))))
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(s+aX))))
	bt = bP - (bQ + bs&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(aY))) = uint32(bt)
	bu = bt
L:
	if 4294967296 <= uint64(bu) {
		goto M
	}
	a8 = o
N:
	if r != 0 {
		goto O
	}
P:
	if i != 0 {
		i = i - 1
		goto v
	}
	m.StepsLeft = b
	return
j:
	Y = r
	goto k
l:
	ad = int32(base.Ui32(int32(-1)) >> (uint(aa-k) % 32))
	goto m
o:
	an = l - 1
	ao = E + f
	if uint32(ao) < 65536 {
		l = an
		E = ao
		goto n
	}
	F = an
	goto p
r:
	ar = n - 1
	as = G + f
	if uint32(as) < 65536 {
		n = ar
		G = as
		goto q
	}
	at = ar
	goto s
t:
	H = 4
	goto u
w:
	J = aw + aB
	goto x
y:
	e = J
	goto z
A:
	N = aD
	goto B
C:
	aF = d
	goto D
E:
	aG = O - d
	aH = N + 1
	goto F
H:
	U = base.I64_extend_i32_u(o)
	bd = 0
	aK = 0
	if aA != 0 {
		goto Q
	}
	aO = aK
	bi = bd
R:
	aP = aO << 2
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(t+aP))))
	bj = bK*U + bi
	*(*uint32)(unsafe.Add(a, uint32(H+aP))) = uint32(bj)
	bk = int64(uint64(bj) >> 32)
S:
	aQ = base.I32_wrap_i64(bk)
	goto I
Q:
	y = H
	z = t
	aL = aK
	be = bd
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	bf = bI*U + be
	*(*uint32)(unsafe.Add(a, uint32(y))) = uint32(bf)
	aM = 4
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(z+aM))))
	bg = 32
	bh = bJ*U + int64(uint64(bf)>>(uint(bg)%64))
	*(*uint32)(unsafe.Add(a, uint32(y+aM))) = uint32(bh)
	V = int64(uint64(bh) >> (uint(bg) % 64))
	aN = 8
	Q = aL + 2
	if az != Q {
		y = y + aN
		z = z + aN
		aL = Q
		be = V
		goto T
	}
	if ax == 0 {
		bk = V
		goto S
	}
	aO = Q
	bi = V
	goto R
J:
	p = e
	A = s
	aS = aR
	bm = bl
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	bn = 4294967295
	bo = bL - (bM + bm&bn)
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(bo)
	aT = 4
	aU = p + aT
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(aU))))
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(A+aT))))
	bp = 0
	bq = 32
	W = bN - (bO + (bp-int64(uint64(bo)>>(uint(bq)%64)))&bn)
	*(*uint32)(unsafe.Add(a, uint32(aU))) = uint32(W)
	br = bp - int64(uint64(W)>>(uint(bq)%64))
	aV = 8
	R = aS + 2
	if h&ay != R {
		p = p + aV
		A = A + aV
		aS = R
		bm = br
		goto U
	}
	if h&I == 0 {
		bu = W
		goto L
	}
	aW = R
	bs = br
	goto K
M:
	if g != 0 {
		goto V
	}
	a7 = 0
W:
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = a7 + bG
	a8 = o - 1
	goto N
V:
	bv = 0
	aZ = 0
	if aA != 0 {
		goto X
	}
	a4 = aZ
	bA = bv
Y:
	a5 = a4 << 2
	a6 = e + a5
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(t+a5))))
	bW = int64(*(*uint32)(unsafe.Add(a, uint32(a6))))
	bB = bV + (bA + bW)
	*(*uint32)(unsafe.Add(a, uint32(a6))) = uint32(bB)
	bC = int64(uint64(bB) >> 32)
Z:
	a7 = base.I32_wrap_i64(bC)
	goto W
X:
	q = e
	B = t
	a0 = aZ
	bw = bv
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	bx = bR + (bw + bS)
	*(*uint32)(unsafe.Add(a, uint32(q))) = uint32(bx)
	a1 = 4
	a2 = q + a1
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(B+a1))))
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(a2))))
	by = 32
	bz = bT + (bU + int64(uint64(bx)>>(uint(by)%64)))
	*(*uint32)(unsafe.Add(a, uint32(a2))) = uint32(bz)
	X = int64(uint64(bz) >> (uint(by) % 64))
	a3 = 8
	S = a0 + 2
	if az != S {
		q = q + a3
		B = B + a3
		a0 = S
		bw = X
		goto aa
	}
	if ax == 0 {
		bC = X
		goto Z
	}
	a4 = S
	bA = X
	goto Y
O:
	if uint32(r) <= uint32(i) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bD+aB))) = a8
	goto P
}
func Fn5494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bh, b, bi, ak, u, v, i, n, p, K, w, o, x, e, L, bj int32
	var y, N, al, bk, bl, bm, bn, am, k, q, bo, l, z, bp, an, ao int32
	var O, bq, ap, aq, br, ar, as, P, bs, at, au, Q, A, av, B, aw int32
	var bt, bu, bv, bw, bx, R, by, bz, ax, bA, ay, bB, bC, bD, bE, bF int32
	var C, az, aA, bG, S, aB, bH, aC, bI, r, bJ, bK, aD, bL, d, bM int32
	var bN, bO, bP, aE, aF, T, bQ, bR, bS, bT, bU, aG, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, D, b3, b4, U, b5, b6, b7, b8, V, b9, aH, ca int32
	var f, cb, cc, E, aI, cd, ce, cf, F, cg, aJ, ch, g, ci, cj, G int32
	var ck, cl, cm, W, cn, co, aK, cp, aL, X, cq, aM, Y, aN, Z, aO int32
	var aP, cr, aa, cs, ct, ab, cu, cv, cw, cx, cy, aQ, cz, aR, s, cA int32
	var cB, aS, aT, cC, cD, cE, aU, cF, h, cG, cH, H, cI, cJ, cK, ac int32
	var cL, cM, aV, cN, aW, ad, cO, aX, ae, aY, af, aZ, a0, cP, ag, cQ int32
	var cR, ah, cS, cT, cU, cV, cW, a1, cX, a2, t, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, ai, c7, c8, c9, da, a3, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, a4, dl, a5, dm, dn, do, dp, a6, a7, dq, dr, I int32
	var ds, dt int32
	var a8, J, a9, du, j, ba, bb, bc, dv, bd, be, bf, dw, dx int64
	var aj, bg float64
	bh = m.G0
	b = bh - 128
	m.G0 = b
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ak == 0 {
		goto p
	}
	u = b + 28
	v = l0 + 12
	i = l0 + 24
	n = l0 + 52
	p = b + 120
	K = b + 40
	w = b + 60
	o = b + 96
	x = b + 108
	e = l2
	L = ak
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	bj = m.G0
	y = bj - 16
	m.G0 = y
	N = *(*int32)(unsafe.Add(a, uint32(b+12)))
	al = N - 1
	if uint32(al) <= 14 {
		goto r
	}
	m.StepsLeft = c - 1
	bn = Fn1018(m, N)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	am = 0
	m.StepsLeft = c - 1
	k = Fn6707(m, l0, N, bn, y+8)
	a = m.M
	c = m.StepsLeft
	if k == am {
		aw = am
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if q&512 == 0 {
		B = k
		goto g
	}
	if q&2048 != 0 {
		goto t
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if q&64 != 0 {
		goto u
	}
	l = bo
v:
	z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if q&1024 != 0 {
		goto w
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	ar = (br + 208) & 255
	if uint32(z) < 2 {
		A = ar
		goto h
	}
	as = ar
	P = l + 2
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	at = as*10 + (bs+208)&255
	au = P + 2
	if uint32(au) < uint32(l+z<<1) {
		as = at
		P = au
		goto x
	}
	Q = at
y:
	if Q < 0 {
		B = k
		goto g
	}
	A = Q
h:
	av = 1
	B = A<<(uint(av)%32) | av
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = B
	aw = 1
s:
	m.G0 = y + 16
	if aw == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+45)))
	if bz == 0 {
		goto z
	}
A:
	if int32(uint32(bx)>>25) == 80 {
		goto B
	}
C:
	C = 0
i:
	if C != 0 {
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	aA = 1
	if uint32((az-aA)&255) <= uint32(aA) {
		goto D
	}
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dj
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	switch dk {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599886
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt
	m.G0 = b + 128
	m.StepsLeft = c
	return I
p:
	I = 1
	goto d
b:
	I = 0
	goto d
H:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr
	goto b
I:
	I = 1
	goto d
r:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[7])))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+al<<2)))
	B = bm | 4
	goto g
t:
	A = int32(uint32(q) >> 16)
	goto h
u:
	l = k + 8
	goto v
w:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	an = (bp - 48) & 255
	if uint32(z) < 2 {
		A = an
		goto h
	}
	ao = an
	O = l + 1
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ap = ao*10 + (bq-48)&255
	aq = O + 1
	if uint32(aq) < uint32(l+z) {
		ao = ap
		O = aq
		goto J
	}
	Q = ap
	goto y
z:
	ax = 1
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[8])))
	bB = *(*int32)(unsafe.Add(a, uint32(ay)+1832))
	if R == bB {
		C = ax
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ay)+1900))
	if R == bC {
		C = ax
		goto i
	}
	goto A
B:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[8])))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+184))
	if R == bF {
		C = 1
		goto i
	}
	goto C
c:
	a6 = e + 24
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 != 0 {
		e = a6
		L = a7
		goto q
	}
	goto I
D:
	if az == 1 {
		goto K
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	m.StepsLeft = c - 1
	di = Fn5489(m, l0, l1, u, e+8, e+16, dh)
	a = m.M
	c = m.StepsLeft
	if di != 0 {
		goto c
	}
	goto b
K:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	S = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aB = *(*int32)(unsafe.Add(a, uint32(e+12)))
	m.StepsLeft = c - 1
	bH = Fn1018(m, aB)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	m.StepsLeft = c - 1
	aC = Fn6707(m, l0, aB, bH, b+112)
	a = m.M
	c = m.StepsLeft
	if aC == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch r & 7 {
	case 0:
		E = r
		goto k
	default:
	case 4:
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bK
	aD = 1
	if r&aD != 0 {
		goto M
	}
	a8 = -523986010112
N:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	bL = m.G0
	d = bL - 16
	m.G0 = d
	J = *(*int64)(unsafe.Add(a, uint32(p)))
	a9 = J & -4294967296
	if a9 != -489626271744 {
		goto O
	}
	V = base.I32_wrap_i64(J)
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if b9&8 != 0 {
		f = V
		goto a
	}
	aH = V
P:
	m.StepsLeft = c - 1
	ca = Fn6706(m, l0, aH)
	a = m.M
	c = m.StepsLeft
	f = ca
a:
	m.G0 = d + 16
	cb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	E = f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	if E == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -523986010112
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	F = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aJ = cg + 72
	ch = m.G0
	g = ch - 16
	m.G0 = g
	ci = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+56)))
	G = *(*int32)(unsafe.Add(a, uint32(cj)+844))
	ck = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = c - 1
	Fn6985(m, g, G, l0, ck)
	a = m.M
	c = m.StepsLeft
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if cl != 0 {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1304)))
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+1304)) = uint8(ct)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cu = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = c - 1
	Fn5688(m, g, ab, cu)
	a = m.M
	c = m.StepsLeft
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if cv == 0 {
		goto S
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ab)+376))
	cx = *(*int32)(unsafe.Add(a, uint32(ab)+372))
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = c - 1
	aQ = Fn3241(m, cw, l0, cx+8, cy, o)
	a = m.M
	c = m.StepsLeft
	if aQ != 0 {
		goto T
	}
	aR = 0
U:
	*(*uint8)(unsafe.Add(a, uint32(aa)+1304)) = uint8(cs)
	s = aR
e:
	m.G0 = g + 16
	if s != 0 {
		goto V
	}
	a3 = F
W:
	db = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	de = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	df = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	if a3 != 0 {
		goto c
	}
	I = F
	goto d
L:
	m.StepsLeft = c - 1
	bJ = Fn6772(m, l0, r&-8, 0)
	a = m.M
	c = m.StepsLeft
	E = bJ
	goto k
M:
	a8 = base.I64_extend_i32_u(int32(uint32(r)>>(uint(aD)%32))) | -541165879296
	goto N
O:
	if a9 == -498216206336 {
		goto X
	}
	j = J
Y:
	aE = 0
	if 18446743528248705024 <= uint64(j) {
		goto Z
	}
	aF = aE
aa:
	switch aF {
	case 0:
		goto ab
	default:
	case 2:
		goto ac
	case 4:
		goto ad
	case 6:
		goto ae
	case 8:
		goto af
	case 13:
		goto ag
	case 14:
		goto ah
	case 15:
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599886
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	f = 0
	goto a
X:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bM
	m.StepsLeft = c - 1
	bN = Fn6869(m, l0, 3, d+8)
	a = m.M
	c = m.StepsLeft
	if bN == 0 {
		goto aj
	}
	du = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	j = du
	goto Y
ag:
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(j)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b2
	m.StepsLeft = c - 1
	D = Fn5390(m, l0, d+8, 10)
	a = m.M
	c = m.StepsLeft
	if D == 0 {
		goto ak
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if b3&8 != 0 {
		U = D
		goto l
	}
	m.StepsLeft = c - 1
	b4 = Fn6706(m, l0, D)
	a = m.M
	c = m.StepsLeft
	U = b4
l:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	f = U
	goto a
ai:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, 0)
	a = m.M
	c = m.StepsLeft
	f = aE
	goto a
ae:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[8])))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+2112))
	f = b1
	goto a
ad:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[8])))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+1300))
	f = bY
	goto a
af:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[8])))
	if base.I32_wrap_i64(j) != 0 {
		goto al
	}
	aG = 544
am:
	bV = *(*int32)(unsafe.Add(a, uint32(bU+aG)))
	f = bV
	goto a
ab:
	m.StepsLeft = c - 1
	bS = Fn1794(m, l0, base.F64_reinterpret_i64(j))
	a = m.M
	c = m.StepsLeft
	f = bS
	goto a
ac:
	m.StepsLeft = c - 1
	bR = Fn1780(m, l0, base.I32_wrap_i64(j))
	a = m.M
	c = m.StepsLeft
	f = bR
	goto a
ah:
	T = base.I32_wrap_i64(j)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bQ&8 == 0 {
		aH = T
		goto P
	}
	f = T
	goto a
Z:
	aF = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto aa
al:
	aG = 1876
	goto am
ak:
	U = 0
	goto l
Q:
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	cd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	goto b
S:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	W = int32(uint32(cm) >> 8)
	cn = *(*int32)(unsafe.Add(a, uint32(G)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	aK = int32(uint32(co)>>6) & 31
	if uint32(W) < uint32(aK) {
		goto an
	}
	cp = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aL = cp + (W-aK)<<3
ao:
	ba = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(p))) = ba
	X = base.I32_wrap_i64(ba)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(X+17))))
	if cq&24 == 0 {
		goto ap
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if aN != 0 {
		Z = aN
		aO = 0
		goto m
	}
	s = 1
	goto e
an:
	aL = G + W<<3 + 16
	goto ao
m:
	aP = 1
	cr = *(*int32)(unsafe.Add(a, uint32(x)))
	if aO != cr {
		s = aP
		goto e
	}
	if Z != 0 {
		goto aq
	}
	bc = -523986010112
ar:
	*(*int64)(unsafe.Add(a, uint32(g))) = bc
	m.StepsLeft = c - 1
	Fn1121(m, X, 3, g)
	a = m.M
	c = m.StepsLeft
	s = aP
	goto e
ap:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	bb = *(*int64)(unsafe.Add(a, uint32(X+40)))
	if bb&-4294967296 != -523986010112 {
		goto as
	}
	Y = 0
at:
	if aM != Y {
		Z = aM
		aO = Y
		goto m
	}
	s = 1
	goto e
as:
	Y = base.I32_wrap_i64(bb)
	goto at
aq:
	bc = base.I64_extend_i32_u(Z) | -489626271744
	goto ar
T:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(aQ) | -498216206336
	m.StepsLeft = c - 1
	cz = Fn6639(m, l0, aJ, x, p)
	a = m.M
	c = m.StepsLeft
	aR = cz
	goto U
V:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*uint32)(unsafe.Add(a, uint32(b)+84)) = uint32(dv)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 76
	if S != 0 {
		goto au
	}
av:
	m.StepsLeft = c - 1
	c2 = Fn6865(m, l0, l1, u, b+84, b+72, bG&253)
	a = m.M
	c = m.StepsLeft
	ai = c2
n:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	da = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	a3 = ai
	goto W
aw:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	ai = F
	goto n
au:
	m.StepsLeft = c - 1
	cB = Fn1018(m, S)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	aS = b + 32
	m.StepsLeft = c - 1
	aT = Fn6707(m, l0, S, cB, aS)
	a = m.M
	c = m.StepsLeft
	if aT == 0 {
		ai = F
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aU = cE + 72
	cF = m.G0
	h = cF - 16
	m.G0 = h
	cG = *(*int32)(unsafe.Add(a, uint32(aU)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+56)))
	H = *(*int32)(unsafe.Add(a, uint32(cH)+844))
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = c - 1
	Fn6985(m, h, H, l0, cI)
	a = m.M
	c = m.StepsLeft
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if cJ != 0 {
		goto ax
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1304)))
	cR = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+1304)) = uint8(cR)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = c - 1
	Fn5688(m, h, ah, cS)
	a = m.M
	c = m.StepsLeft
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if cT == 0 {
		goto ay
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ah)+376))
	cV = *(*int32)(unsafe.Add(a, uint32(ah)+372))
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = c - 1
	a1 = Fn3241(m, cU, l0, cV+8, cW, o)
	a = m.M
	c = m.StepsLeft
	if a1 != 0 {
		goto az
	}
	a2 = 0
aA:
	*(*uint8)(unsafe.Add(a, uint32(ag)+1304)) = uint8(cQ)
	t = a2
f:
	m.G0 = h + 16
	if t == 0 {
		goto aw
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*uint32)(unsafe.Add(a, uint32(b)+72)) = uint32(dw)
	cY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	goto av
ay:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = int32(uint32(cK) >> 8)
	cL = *(*int32)(unsafe.Add(a, uint32(H)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	aV = int32(uint32(cM)>>6) & 31
	if uint32(ac) < uint32(aV) {
		goto aB
	}
	cN = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aW = cN + (ac-aV)<<3
aC:
	bd = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(K))) = bd
	ad = base.I32_wrap_i64(bd)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ad+17))))
	if cO&24 == 0 {
		goto aD
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if aY != 0 {
		af = aY
		aZ = 0
		goto o
	}
	t = 1
	goto f
aB:
	aW = H + ac<<3 + 16
	goto aC
o:
	a0 = 1
	cP = *(*int32)(unsafe.Add(a, uint32(w)))
	if aZ != cP {
		t = a0
		goto f
	}
	if af != 0 {
		goto aE
	}
	bf = -523986010112
aF:
	*(*int64)(unsafe.Add(a, uint32(h))) = bf
	m.StepsLeft = c - 1
	Fn1121(m, ad, 3, h)
	a = m.M
	c = m.StepsLeft
	t = a0
	goto f
aD:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	be = *(*int64)(unsafe.Add(a, uint32(ad+40)))
	if be&-4294967296 != -523986010112 {
		goto aG
	}
	ae = 0
aH:
	if aX != ae {
		af = aX
		aZ = ae
		goto o
	}
	t = 1
	goto f
aG:
	ae = base.I32_wrap_i64(be)
	goto aH
aE:
	bf = base.I64_extend_i32_u(af) | -489626271744
	goto aF
az:
	*(*int64)(unsafe.Add(a, uint32(K))) = base.I64_extend_i32_u(a1) | -498216206336
	m.StepsLeft = c - 1
	cX = Fn6639(m, l0, aU, w, K)
	a = m.M
	c = m.StepsLeft
	a2 = cX
	goto aA
j:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	m.StepsLeft = c - 1
	dn = Fn6838(m, l0, l1, u, p, dm)
	a = m.M
	c = m.StepsLeft
	do = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(do))) = dp
	if dn == 0 {
		goto b
	}
	goto c
F:
	dx = int64(*(*uint32)(unsafe.Add(a, uint32(e+16))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dx | -541165879296
	goto j
G:
	aj = *(*float64)(unsafe.Add(a, uint32(e+16)))
	if base.F64_ne(aj, aj) != 0 {
		goto aI
	}
	bg = aj
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+120)) = bg
	goto j
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = c - 1
	dl = Fn1018(m, a4)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	m.StepsLeft = c - 1
	a5 = Fn6707(m, l0, a4, dl, b+32)
	a = m.M
	c = m.StepsLeft
	if a5 == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(a5) | -489626271744
	goto j
aI:
	bg = math.Float64frombits(uint64(0x7ff8000000000000))
	goto aJ
}
func Fn5553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, a5, a6, a7, a8, a9, ba, i, bb, p, X, Y, bc, Z, aa, bd int32
	var be, ab, bf, z, bg, q, r, s, bh, g, ac, A, ad, ae, af, bi int32
	var t, u, B, ag, f, k, l, ah, C, D, ai, aj, ak, E, F, al int32
	var am, G, v, bj, an, H, ao, bk, w, bl, ap, I, bm, aq, bn, e int32
	var h, ar, as, at, bo, au, av, bp, bq, d, aw, ax, J, br, ay, K int32
	var x, az, aA, j, aB, bs, aC, bt, bu, aD, L, N, O, aE, aF, aG int32
	var aH, bv, P, aI, aJ, bw, Q, R, S, aK, aL, aM, aN, n, y, T int32
	var bx, aO, by, bz, bA, aP, bB, bC, bD, bE, bF, bG, aQ, bH, bI, bJ int32
	var bK, bL, aR, bM, bN, bO, aS, bP, bQ, bR, bS, bT, bU, aT, bV, bW int32
	var bX, bY, bZ, aU, b0, b1, b2, aV, b3, b4, b5, b6, b7, b8, aW, b9 int32
	var ca, cb, cc, cd, aX, ce, cf, cg, aY, ch, ci, cj, ck, cl, cm, aZ int32
	var cn, co, cp, cq, cr, a0, cs, ct, cu, a1, cv, cw, cx, cy, cz, cA int32
	var a2, cB, a3, U, V, W, cC, cD, a4, c int32
	var cE, cF int64
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+30)))
	switch a5 {
	case 0:
		goto j
	default:
		i = o
	case 2:
		goto w
	}
k:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+29)))
	if bb&1 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if X&1024 == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(Y) <= uint32(l3) {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if X&64 != 0 {
		goto x
	}
	Z = bc
y:
	aa = Z + l3
	if uint32(Y) < uint32(l3+4) {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)+36))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if be == ab&bf {
		z = ab
		goto l
	}
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return c
b:
	c = -1
	goto a
j:
	m.StepsLeft = b - 1
	a9 = Fn3878(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = ba
	goto k
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(o+(int32(uint32(a7)>>7)&8^12))+4))
	if a8 != 0 {
		i = o
		goto k
	}
	goto j
e:
	q = *(*int32)(unsafe.Add(a, uint32(i)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if uint32(r) < uint32(q) {
		goto A
	}
	H = q
B:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = H
	if H != 0 {
		goto C
	}
	ao = 0
	bk = m.G0
	w = bk - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	m.StepsLeft = b - 1
	bl = Fn10873(m, 8584077, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = bl
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Z = p + 8
	goto y
l:
	bg = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(z)>>3)&28)+40))
	if int32(uint32(bg)>>(uint(z)%32))&1 == 0 {
		goto e
	}
	m.StepsLeft = b
	return 0
z:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	z = bd
	goto l
C:
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	ap = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ap
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(I)+30)))
	if bm != 1 {
		goto D
	}
	e = *(*int32)(unsafe.Add(a, uint32(I+20)))
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(I+28))))
	if as&144 == 0 {
		d = l3
		goto c
	}
	if l3 == 0 {
		goto E
	}
	if uint32(ar) <= uint32(l3) {
		d = l3
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if at&1024 != 0 {
		d = l3
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if at&64 != 0 {
		goto F
	}
	au = bo
G:
	av = l3<<1 + au
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if bp&64512 != 56320 {
		d = l3
		goto c
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(av-2))))
	d = l3 - base.B2i32(bq&64512 == 55296)
c:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if as&8 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	T = Fn2007(m, h, e, d)
	a = m.M
	b = m.StepsLeft
	if T == -1 {
		goto I
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(bx))) = T
	aO = aw + T
J:
	by = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = aO
	m.StepsLeft = b
	return 1
K:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto b
A:
	s = q - r
	bh = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if uint32(bh-r) < uint32(s) {
		goto L
	}
	an = r
M:
	H = an + s
	goto B
L:
	g = l4 + 8
	if s != 1 {
		goto N
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if t == l4+20 {
		f = t
		k = 16
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if u == 0 {
		f = t
		k = 1
		goto g
	}
	if 134217727 < uint32(u) {
		goto O
	}
	B = 1
	ag = u << 4
	f = t
	k = u<<(uint(B)%32) | base.B2i32(7 < uint32(B<<(uint(0-base.I32_clz(ag-B))%32)-ag))
g:
	m.StepsLeft = b - 1
	l = Fn1061(m, k<<3)
	a = m.M
	b = m.StepsLeft
	if l4+20 == f {
		goto P
	}
	if l == 0 {
		goto Q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ak != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	G = 1
n:
	v = G
h:
	if v == 0 {
		goto K
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	an = bj
	goto M
N:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = s + ac
	if base.B2i32(uint32(A) < uint32(ac))|base.B2i32(134217727 < uint32(A)) != 0 {
		G = 0
		goto n
	}
	ad = 0
	ae = 3
	af = (ad - base.I32_clz(A<<(uint(ae)%32)-1)) & 31
	if uint32(af) < uint32(ae) {
		G = ad
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	f = bi
	k = int32(uint32(int32(1)<<(uint(af)%32)) >> 3)
	goto g
O:
	v = 0
	goto h
P:
	if l == 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ah == 0 {
		goto m
	}
	C = l
	D = f
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(C))) = cE
	ai = 8
	aj = D + ai
	if uint32(aj) < uint32(f+ah<<3) {
		C = C + ai
		D = aj
		goto U
	}
	goto m
T:
	v = 0
	goto h
Q:
	v = 0
	goto h
R:
	E = l
	F = f
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(E))) = cF
	al = 8
	am = F + al
	if uint32(am) < uint32(f+ak<<3) {
		E = E + al
		F = am
		goto V
	}
	goto S
d:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1144)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1304)))
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+1304)) = uint8(cD)
	m.StepsLeft = b - 1
	Fn1069(m, l0, 135, V)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(a4 < 2)|base.B2i32(a4 == 3) == V {
		goto W
	}
X:
	*(*uint8)(unsafe.Add(a, uint32(W)+1304)) = uint8(cC)
	goto b
Y:
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if bz == 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if bA <= 1 {
		goto Z
	}
aa:
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if bF != 0 {
		goto ab
	}
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+30)))
	switch bH {
	case 0:
		goto o
	default:
	case 2:
		goto ad
	}
p:
	m.StepsLeft = b - 1
	aR = Fn3883(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if aR != -1 {
		c = aR
		goto a
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1144)))
	if bM != 0 {
		goto d
	}
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if bN == 0 {
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if bO <= 1 {
		goto ae
	}
af:
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if bT != 0 {
		goto ag
	}
ah:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+30)))
	switch bV {
	case 0:
		goto q
	default:
	case 2:
		goto ai
	}
r:
	m.StepsLeft = b - 1
	aU = Fn3883(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if aU != -1 {
		c = aU
		goto a
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1144)))
	if b0 != 0 {
		goto d
	}
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if b1 == 0 {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if b2 <= 1 {
		goto aj
	}
ak:
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if b7 != 0 {
		goto al
	}
am:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+30)))
	switch b9 {
	case 0:
		goto s
	default:
	case 2:
		goto an
	}
t:
	m.StepsLeft = b - 1
	aX = Fn3883(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if aX != -1 {
		c = aX
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1144)))
	if ce != 0 {
		goto d
	}
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if cf == 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if cg <= 1 {
		goto ao
	}
ap:
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if cl != 0 {
		goto aq
	}
ar:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+30)))
	switch cn {
	case 0:
		goto u
	default:
	case 2:
		goto as
	}
v:
	m.StepsLeft = b - 1
	a0 = Fn3883(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if a0 != -1 {
		c = a0
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1144)))
	if cs != 0 {
		goto d
	}
	ct = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if ct == 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if cu <= 1 {
		goto at
	}
au:
	cz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if cz != 0 {
		goto av
	}
aw:
	a2 = 0
	cB = m.G0
	a3 = 16
	U = cB - a3
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = a2
	m.StepsLeft = b - 1
	Fn6549(m, l0, 8407602, 1, a2)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + a3
	goto b
D:
	m.StepsLeft = b - 1
	aq = Fn3883(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if aq != -1 {
		c = aq
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1144)))
	if bn != 1 {
		goto Y
	}
	goto d
E:
	d = 0
	goto c
F:
	au = h + 8
	goto G
H:
	ax = 0
	J = aw + d
	if base.B2i32(uint32(J) < uint32(d))|base.B2i32(uint32(ar) < uint32(J)) != 0 {
		c = ax
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if ay&64 != 0 {
		goto ax
	}
	K = br
ay:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	az = 1024
	aA = x & az
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ay&az != 0 {
		goto az
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x&64 != 0 {
		goto aA
	}
	P = bv
aB:
	aI = 1
	aJ = K + d<<(uint(aI)%32)
	if aA == 0 {
		goto aC
	}
	if j == 0 {
		n = aI
		goto f
	}
	Q = P
	R = aJ
	S = j - 1
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aM = base.B2i32(aK == aL)
	if aK != aL {
		n = aM
		goto f
	}
	aN = 1
	if S != 0 {
		Q = Q + aN
		R = R + 2
		S = S - aN
		goto aD
	}
	n = aM
f:
	y = n
i:
	if y == 0 {
		c = ax
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = d
	aO = J
	goto J
ax:
	K = h + 8
	goto ay
az:
	aB = d + K
	if aA != 0 {
		goto aE
	}
	if j == 0 {
		goto aF
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x&64 != 0 {
		goto aG
	}
	aD = bu
aH:
	L = aB
	N = aD
	O = j - 1
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aG = base.B2i32(aE == aF)
	if aE != aF {
		n = aG
		goto f
	}
	aH = 1
	if O != 0 {
		L = L + aH
		N = N + 2
		O = O - aH
		goto aI
	}
	n = aG
	goto f
aE:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x&64 != 0 {
		goto aJ
	}
	aC = bs
aK:
	m.StepsLeft = b - 1
	bt = Fn1011(m, aB, aC, j)
	a = m.M
	b = m.StepsLeft
	y = base.B2i32(bt == 0)
	goto i
aJ:
	aC = e + 8
	goto aK
aF:
	y = 1
	goto i
aG:
	aD = e + 8
	goto aH
aA:
	P = e + 8
	goto aB
aC:
	m.StepsLeft = b - 1
	bw = Fn1011(m, aJ, P, j<<1)
	a = m.M
	b = m.StepsLeft
	y = base.B2i32(bw == 0)
	goto i
I:
	m.StepsLeft = b
	return 0
Z:
	aP = -1
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(l2)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bB+int32(uint32(bD^aP)>>7)&8)+4))
	if bE != 0 {
		c = aP
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	bG = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if bG == 0 {
		goto b
	}
	goto ac
o:
	m.StepsLeft = b - 1
	bL = Fn3878(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		c = -1
		goto a
	}
	goto p
ad:
	bI = *(*int32)(unsafe.Add(a, uint32(l2)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(aQ+(int32(uint32(bJ)>>7)&8^12))+4))
	if bK != 0 {
		goto p
	}
	goto o
ae:
	aS = -1
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bP+int32(uint32(bR^aS)>>7)&8)+4))
	if bS != 0 {
		c = aS
		goto a
	}
	goto af
ag:
	m.StepsLeft = b - 1
	bU = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if bU == 0 {
		goto b
	}
	goto ah
q:
	m.StepsLeft = b - 1
	bZ = Fn3878(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		c = -1
		goto a
	}
	goto r
ai:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(aT+(int32(uint32(bX)>>7)&8^12))+4))
	if bY != 0 {
		goto r
	}
	goto q
aj:
	aV = -1
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b3+int32(uint32(b5^aV)>>7)&8)+4))
	if b6 != 0 {
		c = aV
		goto a
	}
	goto ak
al:
	m.StepsLeft = b - 1
	b8 = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if b8 == 0 {
		goto b
	}
	goto am
s:
	m.StepsLeft = b - 1
	cd = Fn3878(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	if cd == 0 {
		c = -1
		goto a
	}
	goto t
an:
	ca = *(*int32)(unsafe.Add(a, uint32(l2)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(aW+(int32(uint32(cb)>>7)&8^12))+4))
	if cc != 0 {
		goto t
	}
	goto s
ao:
	aY = -1
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(ch+int32(uint32(cj^aY)>>7)&8)+4))
	if ck != 0 {
		c = aY
		goto a
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	cm = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if cm == 0 {
		goto b
	}
	goto ar
u:
	m.StepsLeft = b - 1
	cr = Fn3878(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	if cr == 0 {
		c = -1
		goto a
	}
	goto v
as:
	co = *(*int32)(unsafe.Add(a, uint32(l2)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(aZ+(int32(uint32(cp)>>7)&8^12))+4))
	if cq != 0 {
		goto v
	}
	goto u
at:
	a1 = -1
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(l2)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cv+int32(uint32(cx^a1)>>7)&8)+4))
	if cy != 0 {
		c = a1
		goto a
	}
	goto au
av:
	m.StepsLeft = b - 1
	cA = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		goto b
	}
	goto aw
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto X
}
func Fn5885(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, a0, b, af, ag, ah, ai, aj, ak, l, n, al, g, I, J, am int32
	var an, ao, o, ap, aq, K, p, a1, ar, a2, a3, as, at, au, L, N int32
	var O, av, aw, a4, P, h, Q, ax, q, ay, az, R, a5, r, a6, a7 int32
	var aA, a8, a9, ba, bb, bc, aB, e, s, f, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, aC, bm, bn, aD, aE, bo, aF, t, bp, bq, u, aG, br int32
	var bs, bt, bu, bv, v, w, aH, d, aI, aJ, aK, x, aL, aM, S, y int32
	var bw, z, bx, by, aN, bz, bA, bB, bC, bD, i, aO, aP, aQ, T, U int32
	var V, aR, aS, bE, W, j, X, aT, A, aU, aV, Y, bF, B, bG, bH int32
	var aW, bI, bJ, bK, bL, bM, aX, Z, aa, k int32
	var aY, bN, bO, bP, ab, ac, bQ, bR, C, D, bS, E, aZ, bT, bU, bV int64
	var ad, ae, bW, bX, F, G, bY int64
	_ = bp
	H = 0
	a0 = m.G0
	b = a0 - 16
	m.G0 = b
	af = -2
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = -1640531527
	n = 5
	al = (ag ^ base.I32_rotl((ah^base.I32_rotl((ai^base.I32_rotl((aj^base.I32_rotl(ak*l, n))*l, n))*l, n))*l, n)) * -480352335
	if uint32(al) <= 1 {
		goto l
	}
	g = al & af
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if I == 0 {
		Z = H
		aa = H
		goto g
	}
	J = l1 + 16
	aY = *(*int64)(unsafe.Add(a, uint32(J)))
	am = base.I32_wrap_i64(aY) & 255
	an = int32(uint32(g) >> (uint(am) % 32))
	ao = 2
	o = I + an<<(uint(ao)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	ap = 32 - am
	aq = o + int32(1)<<(uint(ap)%32)<<(uint(ao)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if K == 0 {
		goto n
	}
	if K&-2 != g {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(aq)))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if ak != a1 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ah != int32(uint32(ar)>>6)&31 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(aj != a2)|base.B2i32(ai != ar&15) != 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ag != a3 {
		goto c
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	E = bO
h:
	e = base.I32_wrap_i64(int64(uint64(E) >> 32))
	s = base.I32_wrap_i64(E)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if f == 0 {
		goto d
	}
	if s == 0 {
		Z = e
		aa = H
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bd) < 2 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bf)
	if be == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	m.StepsLeft = c - 1
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, f, s, 8487296)
	a = m.M
	c = m.StepsLeft
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bk)
	if bj != 0 {
		goto d
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bl&1 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
q:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aD = 1
	aE = bn - aD
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aE
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if aF != 0 {
		goto r
	}
	t = 0
s:
	if base.B2i32(uint32(t) < 5)|base.B2i32(uint32(int32(uint32(t)>>2)) < uint32(aE)) == 0 {
		goto t
	}
	u = aF
u:
	aG = -2
	br = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = -1640531527
	w = 5
	aH = (br ^ base.I32_rotl((bs^base.I32_rotl((bt^base.I32_rotl((bu^base.I32_rotl(bv*v, w))*v, w))*v, w))*v, w)) * -480352335
	if uint32(aH) <= 1 {
		goto v
	}
	d = aH & aG
w:
	if u == 0 {
		goto x
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(J)))
	aI = base.I32_wrap_i64(aZ) & 255
	aJ = int32(uint32(d) >> (uint(aI) % 32))
	aK = 2
	x = u + aJ<<(uint(aK)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	aL = 32 - aI
	aM = x + int32(1)<<(uint(aL)%32)<<(uint(aK)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if S == 0 {
		goto y
	}
	if S&-2 != d {
		goto i
	}
	y = 0
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(aM)))
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if bw != bx {
		i = y
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if by != int32(uint32(aN)>>6)&31 {
		i = y
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bz != bA {
		i = y
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bB != aN&15 {
		i = y
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	i = base.B2i32(bC == bD)
e:
	if i == 0 {
		goto i
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bU
	k = d
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	m.G0 = b + 16
	m.StepsLeft = c
	return
l:
	g = af
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	k = g
	goto f
n:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	E = bN
	goto h
c:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(as)
	at = -1
	bP = *(*int64)(unsafe.Add(a, uint32(b)))
	au = o
	L = I
	N = K
	O = 1
	av = as
	aw = an
	ab = aY
	ac = bP
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if av != 0 {
		P = b
		h = L
		C = ab
		D = ac
		Q = 1
		goto j
	}
	if N == 1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = N | 1
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	P = b + 8
	h = a4
	C = bR
	D = ac
	Q = 0
j:
	ax = (O + aw) & int32(int64(at<<(uint(ap)%32))^int64(at))
	q = h + ax<<2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	if h != 0 {
		goto B
	}
	ay = 0
C:
	az = q + ay<<2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if R != 0 {
		goto D
	}
	aB = P
E:
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	bS = *(*int64)(unsafe.Add(a, uint32(aB)))
	E = bS
	goto h
A:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	P = b
	h = L
	C = ab
	D = bQ
	Q = 1
	goto j
B:
	ay = int32(1) << (uint(32-base.I32_wrap_i64(C)&255) % 32)
	goto C
a:
	au = q
	L = h
	N = R
	O = O + 1
	av = Q
	aw = ax
	ab = C
	ac = D
	goto z
D:
	if R&-2 != g {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(az)))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a5 != a6 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if a7 != int32(uint32(aA)>>6)&31 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a8 != a9 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ba != aA&15 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bb != bc {
		goto a
	}
	aB = b + 8
	goto E
d:
	Z = e
	aa = s
	goto g
o:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bg)
	goto d
p:
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bm + aC
	goto q
r:
	t = aD << (uint(32-bo) % 32)
	goto s
t:
	m.StepsLeft = c - 1
	bp = Fn3768(m, J, int32(uint32(t)>>1))
	a = m.M
	c = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	u = bq
	goto u
v:
	d = aG
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	k = d
	goto f
y:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bT
	k = d
	goto f
i:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aO)
	aP = -1
	bV = *(*int64)(unsafe.Add(a, uint32(b)))
	aQ = x
	T = u
	U = S
	V = 1
	aR = aO
	aS = aJ
	ad = aZ
	ae = bV
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aR != 0 {
		W = b
		j = T
		F = ad
		G = ae
		X = 1
		goto k
	}
	if U == 1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = U | 1
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	W = b + 8
	j = bE
	F = bX
	G = ae
	X = 0
k:
	aT = (V + aS) & int32(int64(aP<<(uint(aL)%32))^int64(aP))
	A = j + aT<<2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	if j != 0 {
		goto H
	}
	aU = 0
I:
	aV = A + aU<<2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if Y != 0 {
		goto J
	}
	aX = W
K:
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	bY = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	k = d
	goto f
G:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	W = b
	j = T
	F = ad
	G = bW
	X = 1
	goto k
H:
	aU = int32(1) << (uint(32-base.I32_wrap_i64(F)&255) % 32)
	goto I
b:
	aQ = A
	T = j
	U = Y
	V = V + 1
	aR = X
	aS = aT
	ad = F
	ae = G
	goto F
J:
	if Y&-2 != d {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(aV)))
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if bF != bG {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if bH != int32(uint32(aW)>>6)&31 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bI != bJ {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bK != aW&15 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if bL != bM {
		goto b
	}
	aX = b + 8
	goto K
}
func Fn5888(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, a6, b, A, a7, a8, B, aj, ak, al, am, an, ao, ap, i, C int32
	var D, aq, ar, as, n, at, au, E, av, F, a9, ba, bb, bc, bd, aw int32
	var ax, ay, G, H, I, az, aA, be, J, j, K, aB, o, aC, aD, L int32
	var bf, aE, N, bg, bh, bi, bj, bk, bl, bm, aF, bn, d, O, bo, g int32
	var p, h, bp, bq, br, bs, bt, bu, bv, bw, bx, aG, by, bz, aH, aI int32
	var aJ, bA, bB, q, bC, P, bD, bE, Q, aK, bF, bG, bH, aL, aM, aN int32
	var e, R, aO, aP, aQ, r, aR, aS, S, T, bI, aT, U, bJ, bK, bL int32
	var bM, bN, bO, bP, s, aU, aV, aW, V, W, X, aX, aY, bQ, Y, k int32
	var Z, aZ, t, a0, a1, aa, bR, a2, ab, bS, bT, bU, bV, bW, bX, bY int32
	var a3, bZ, f, ac, b0, ad, ae, l int32
	var a4, b1, b2, b3, af, ag, b4, b5, u, v, b6, w, a5, b7, b8, b9 int64
	var ah, ai, ca, cb, x, y, cc int64
	_ = bC
	z = 0
	a6 = m.G0
	b = a6 - 16
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 1 {
		B = 32
		goto h
	}
	if uint32(A) < 2 {
		B = 0
		goto h
	}
	m.StepsLeft = c - 1
	a7 = Fn1423(m, A, b+8)
	a = m.M
	c = m.StepsLeft
	if a7 == 0 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = base.I32_rotl(a8, int32(5))
h:
	aj = -2
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	an = -1640531527
	ao = 5
	ap = (ak ^ base.I32_rotl((al^base.I32_rotl((B^am)*an, ao))*an, ao)) * -480352335
	if uint32(ap) <= 1 {
		goto o
	}
	i = ap & aj
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if C == 0 {
		ad = z
		ae = z
		goto f
	}
	D = l1 + 16
	a4 = *(*int64)(unsafe.Add(a, uint32(D)))
	aq = base.I32_wrap_i64(a4) & 255
	ar = int32(uint32(i) >> (uint(aq) % 32))
	as = 2
	n = C + ar<<(uint(as)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	at = 32 - aq
	au = n + int32(1)<<(uint(at)%32)<<(uint(as)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if E == 0 {
		goto q
	}
	if E&-2 != i {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	F = *(*int32)(unsafe.Add(a, uint32(av)))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if am != a9 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if al != ba {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bb != bc {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if ak != bd {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	w = b2
i:
	g = base.I32_wrap_i64(int64(uint64(w) >> 32))
	p = base.I32_wrap_i64(w)
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if h == 0 {
		goto d
	}
	if p == 0 {
		ad = g
		ae = z
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bp) < 2 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(br)
	if bq == 0 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	m.StepsLeft = c - 1
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, h, p, 8487296)
	a = m.M
	c = m.StepsLeft
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(bw)
	if bv != 0 {
		goto d
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bx&1 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
t:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aH = 1
	aI = bz - aH
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aI
	aJ = 32
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bB != 0 {
		goto u
	}
	q = 0
v:
	if base.B2i32(uint32(q) < 5)|base.B2i32(uint32(int32(uint32(q)>>2)) < uint32(aI)) == 0 {
		goto w
	}
x:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 1 {
		Q = aJ
		goto j
	}
	if uint32(P) < 2 {
		Q = 0
		goto j
	}
	m.StepsLeft = c - 1
	bD = Fn1423(m, P, b+8)
	a = m.M
	c = m.StepsLeft
	if bD == 0 {
		goto y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = base.I32_rotl(bE, int32(5))
j:
	aK = -2
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	aL = -1640531527
	aM = 5
	aN = (bF ^ base.I32_rotl((bG^base.I32_rotl((Q^bH)*aL, aM))*aL, aM)) * -480352335
	if uint32(aN) <= 1 {
		goto z
	}
	e = aN & aK
A:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if R == 0 {
		goto B
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(D)))
	aO = base.I32_wrap_i64(a5) & 255
	aP = int32(uint32(e) >> (uint(aO) % 32))
	aQ = 2
	r = R + aP<<(uint(aQ)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	aR = 32 - aO
	aS = r + int32(1)<<(uint(aR)%32)<<(uint(aQ)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if S == 0 {
		goto C
	}
	if S&-2 != e {
		goto k
	}
	T = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l2)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	U = *(*int32)(unsafe.Add(a, uint32(aT)))
	bJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if bI != bJ {
		s = T
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if bK != bL {
		s = T
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if bM != bN {
		s = T
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	s = base.B2i32(bO == bP)
g:
	if s == 0 {
		goto k
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	l = e
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	m.G0 = b + 16
	m.StepsLeft = c
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	l = i
	goto e
n:
	bn = m.G0
	d = bn - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8524949
	O = d + 32
	m.StepsLeft = c - 1
	Fn3720(m, O, 8452071, d+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	bo = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = c - 1
	Fn973(m, bo, 8631474, d)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = O
	base.Wasm_trap_unreachable()
	for {
	}
o:
	i = aj
	goto p
q:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	w = b1
	goto i
a:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aw)
	ax = -1
	b3 = *(*int64)(unsafe.Add(a, uint32(b)))
	ay = n
	G = E
	H = 1
	I = C
	az = aw
	aA = ar
	af = a4
	ag = b3
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if az != 0 {
		J = b
		j = I
		u = af
		v = ag
		K = 1
		goto l
	}
	if G == 1 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = G | 1
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = b + 8
	j = be
	u = b5
	v = ag
	K = 0
l:
	aB = (H + aA) & int32(int64(ax<<(uint(at)%32))^int64(ax))
	o = j + aB<<2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	if j != 0 {
		goto F
	}
	aC = 0
G:
	aD = o + aC<<2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if L != 0 {
		goto H
	}
	aF = J
I:
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	b6 = *(*int64)(unsafe.Add(a, uint32(aF)))
	w = b6
	goto i
E:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	J = b
	j = I
	u = af
	v = b4
	K = 1
	goto l
F:
	aC = int32(1) << (uint(32-base.I32_wrap_i64(u)&255) % 32)
	goto G
b:
	ay = o
	G = L
	H = H + 1
	I = j
	az = K
	aA = aB
	af = u
	ag = v
	goto D
H:
	if L&-2 != i {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	N = *(*int32)(unsafe.Add(a, uint32(aE)))
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	if bf != bg {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if bh != bi {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if bj != bk {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if bl != bm {
		goto b
	}
	aF = b + 8
	goto I
d:
	ad = g
	ae = p
	goto f
r:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(bs)
	goto d
s:
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	by = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = by + aG
	goto t
u:
	q = aH << (uint(aJ-bA) % 32)
	goto v
w:
	m.StepsLeft = c - 1
	bC = Fn3768(m, D, int32(uint32(q)>>1))
	a = m.M
	c = m.StepsLeft
	goto x
y:
	bZ = m.G0
	f = bZ - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8524949
	ac = f + 32
	m.StepsLeft = c - 1
	Fn3720(m, ac, 8452071, f+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	b0 = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = c - 1
	Fn973(m, b0, 8631474, f)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = ac
	base.Wasm_trap_unreachable()
	for {
	}
z:
	e = aK
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	l = e
	goto e
C:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
	l = e
	goto e
k:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aU)
	aV = -1
	b9 = *(*int64)(unsafe.Add(a, uint32(b)))
	aW = r
	V = S
	W = 1
	X = R
	aX = aU
	aY = aP
	ah = a5
	ai = b9
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aX != 0 {
		Y = b
		k = X
		x = ah
		y = ai
		Z = 1
		goto m
	}
	if V == 1 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = V | 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Y = b + 8
	k = bQ
	x = cb
	y = ai
	Z = 0
m:
	aZ = (W + aY) & int32(int64(aV<<(uint(aR)%32))^int64(aV))
	t = k + aZ<<2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	if k != 0 {
		goto L
	}
	a0 = 0
M:
	a1 = t + a0<<2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa != 0 {
		goto N
	}
	a3 = Y
O:
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	cc = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cc
	l = e
	goto e
K:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Y = b
	k = X
	x = ah
	y = ca
	Z = 1
	goto m
L:
	a0 = int32(1) << (uint(32-base.I32_wrap_i64(x)&255) % 32)
	goto M
c:
	aW = t
	V = aa
	W = W + 1
	X = k
	aX = Z
	aY = aZ
	ah = x
	ai = y
	goto J
N:
	if aa&-2 != e {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	ab = *(*int32)(unsafe.Add(a, uint32(a2)))
	bS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bR != bS {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if bT != bU {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if bV != bW {
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if bX != bY {
		goto c
	}
	a3 = b + 8
	goto O
}
func Fn5930(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var B uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ca, c, e, aB, o, aC, aD, cb, cc, aE, aF, aG, C, aH, aI int32
	var cd, aJ, ce, aK, aL, aM, aN, D, aO, aP, aQ, aR, aS, E, aT, aU int32
	var cf, cg, aV, aW, F, aX, aY, aZ, a0, ch, a1, p, i, a2, a3, ci int32
	var G, H, a4, q, a5, cj, ck, a6, a7, a8, a9, ba, k, d, bb, bc int32
	var bd, j, be, I, bf, bg, bh, r, bi, bj, J, bk, cl, bl, K, L int32
	var N, bm, bn, bo, O, bp, P, cm, bq, br, Q, bs, R, S, bt, bu int32
	var cn, l, T, U, bv, s, bw, bx, V, by, co, bz, bA, W, X, Y int32
	var bB, bC, bD, Z, bE, aa, ab, bF, cp, cq, g, bG, cr, f, ac, cs int32
	var bH, ct, bI, cu, bJ, ad, ae, cv, af, t, bK, cw, bL, bM, u, cx int32
	var bN, bO, bP, bQ, ag, ah, ai, aj, ak, cy, al, v, cz, am, an, ao int32
	var w, bR, cA, bS, bT, x, cB, bU, bV, bW, bX, ap, aq, ar, as, at int32
	var cC, au, y, cD, av, aw, cE, bY, bZ, cF, cG, b0, cH, cI, b1, cJ int32
	var cK, cL, cM, ax, cN, cO, b2, cP, b3, cQ, b4, b5, cR, cS, b6, cT int32
	var cU, b7, cV, cW, cX, cY, ay, cZ, c0, b8, c1 int32
	var b9, c2, c3, c4, az, aA, c5, c6, z, A, c7, n int64
	_, _, _, _, _, _ = cz, cD, cN, cP, cZ, c1
	h = 0
	ca = m.G0
	c = ca - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if 8193 <= uint32(l2) {
		goto s
	}
	D = l2 & 16380
	if D == 0 {
		goto t
	}
	aP = int32(uint32(D-1) >> 2)
	if aP == 0 {
		goto u
	}
	aQ = 1
	aR = aP + aQ
	aS = 0
	E = h
	aT = aR & 2147483646
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = E + e
	cf = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = 5
	aW = -1640531527
	F = (cf ^ base.I32_rotl((cg^base.I32_rotl(aS, aV))*aW, aV)) * aW
	aX = E + 8
	aY = aT - 2
	if aY != 0 {
		aS = F
		E = aX
		aT = aY
		goto v
	}
	if aR&aQ == 0 {
		a1 = F
		goto w
	}
	aZ = F
	a0 = aX
x:
	ch = *(*int32)(unsafe.Add(a, uint32(a0+e)))
	a1 = (ch ^ base.I32_rotl(aZ, int32(5))) * -1640531527
w:
	p = a1
	i = (D-1)&-4 + 4
y:
	if uint32(l2) <= uint32(i) {
		k = p
		goto b
	}
	a2 = 1
	a3 = i + a2
	if (l2-i)&a2 != 0 {
		goto z
	}
	G = p
	H = i
A:
	if l2 == a3 {
		k = G
		goto b
	}
	a4 = G
	q = H + e
	a5 = l2 - H
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	a6 = 5
	a7 = -1640531527
	a8 = (cj ^ base.I32_rotl((ck^base.I32_rotl(a4, a6))*a7, a6)) * a7
	a9 = 2
	ba = a5 - a9
	if ba != 0 {
		a4 = a8
		q = q + a9
		a5 = ba
		goto B
	}
	k = a8
b:
	d = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	bb = Fn1044(m, d)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		goto C
	}
	cE = m.G1
	bY = 40
	*(*int32)(unsafe.Add(a, uint32(cE+bY))) = bb
	bZ = 8530256
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF+bY)))
	m.StepsLeft = b - 1
	b0 = Fn927(m, cG)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, _consts[38]))
	if cH < 0 {
		goto D
	}
	m.StepsLeft = b - 1
	cI = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	b1 = cI
E:
	cJ = *(*int32)(unsafe.Add(a, _consts[39]))
	cK = *(*int32)(unsafe.Add(a, _consts[40]))
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if cL == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	cM = Fn1018(m, bZ)
	a = m.M
	b = m.StepsLeft
	ax = 25925896
	m.StepsLeft = b - 1
	cN = Fn985(m, bZ, cM, 1, ax)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ax)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ax)
	a = m.M
	b = m.StepsLeft
F:
	m.StepsLeft = b - 1
	cO = Fn1018(m, b0)
	a = m.M
	b = m.StepsLeft
	b2 = 25925896
	m.StepsLeft = b - 1
	cP = Fn985(m, b0, cO, 1, b2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, b2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[40])) = cK
	*(*int32)(unsafe.Add(a, _consts[39])) = cJ
	if base.B2i32(b1 == 0) == 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aB = 0
	o = h
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = o + e
	aD = 4
	cb = *(*int32)(unsafe.Add(a, uint32(aC+aD)))
	cc = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = 5
	aF = -1640531527
	aG = (cb ^ base.I32_rotl((cc^base.I32_rotl(aB, aE))*aF, aE)) * aF
	if uint32(o+aD) < 4092 {
		aB = aG
		o = o + 8
		goto I
	}
	C = -4
	aH = h
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = C + (l2 + e)
	cd = *(*int32)(unsafe.Add(a, uint32(aI-4088)))
	aJ = 4092
	ce = *(*int32)(unsafe.Add(a, uint32(aI-aJ)))
	aK = 5
	aL = -1640531527
	aM = (cd ^ base.I32_rotl((ce^base.I32_rotl(aH, aK))*aL, aK)) * aL
	aN = C + 8
	if uint32(aN) < uint32(aJ) {
		C = aN
		aH = aM
		goto J
	}
	k = (aM ^ base.I32_rotl(aG, int32(5))) * -1640531527
	goto b
t:
	aO = 0
	p = aO
	i = aO
	goto y
u:
	aZ = 0
	a0 = h
	goto x
z:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i+e))))
	G = (ci ^ base.I32_rotl(p, int32(5))) * -1640531527
	H = a3
	goto A
j:
	cQ = m.G1
	b4 = 40
	*(*int32)(unsafe.Add(a, uint32(cQ+b4))) = b3
	b5 = 8530192
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR+b4)))
	m.StepsLeft = b - 1
	b6 = Fn927(m, cS)
	a = m.M
	b = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, _consts[38]))
	if cT < 0 {
		goto K
	}
	m.StepsLeft = b - 1
	cU = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	b7 = cU
L:
	cV = *(*int32)(unsafe.Add(a, _consts[39]))
	cW = *(*int32)(unsafe.Add(a, _consts[40]))
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if cX == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	cY = Fn1018(m, b5)
	a = m.M
	b = m.StepsLeft
	ay = 25925896
	m.StepsLeft = b - 1
	cZ = Fn985(m, b5, cY, 1, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ay)
	a = m.M
	b = m.StepsLeft
M:
	m.StepsLeft = b - 1
	c0 = Fn1018(m, b6)
	a = m.M
	b = m.StepsLeft
	b8 = 25925896
	m.StepsLeft = b - 1
	c1 = Fn985(m, b6, c0, 1, b8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, b8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[40])) = cW
	*(*int32)(unsafe.Add(a, _consts[39])) = cV
	if base.B2i32(b7 == 0) == 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
P:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623068
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623068
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bc = -2
	bd = k * -1640531527
	if uint32(bd) <= 1 {
		goto R
	}
	j = bd & bc
S:
	be = d + 24
	I = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if I == 0 {
		goto T
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(be)))
	bf = base.I32_wrap_i64(b9) & 255
	bg = int32(uint32(j) >> (uint(bf) % 32))
	bh = 2
	r = I + bg<<(uint(bh)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	bi = 32 - bf
	bj = r + int32(1)<<(uint(bi)%32)<<(uint(bh)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bj
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if J == 0 {
		goto U
	}
	if J&-2 != j {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	cl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if cl != l2 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if e != bl {
		goto V
	}
W:
	c3 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	n = c3
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	bF = base.I32_wrap_i64(n)
	if bF == 0 {
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(n)>>32)))))
	if 1 < uint32(cp) {
		bJ = bF
		ad = e
		goto X
	}
l:
	if e == 0 {
		goto Y
	}
	cq = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	g = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto Z
	}
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	m.StepsLeft = b - 1
	cr = Fn5931(m, be, c, c+24)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cr == bG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	if f != 0 {
		goto ab
	}
ac:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = cu
	ad = 0
X:
	ae = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	cv = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = cv + 1
	af = 0
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	bK = t & 128
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bL = t & 15
	if bL == af {
		ah = af
		ai = af
		goto e
	}
	bM = m.G1
	u = bM + 52
	cx = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cx != bN&1073741823 {
		am = 63
		goto f
	}
	if t&3 != 1 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bO == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bO - 1
	an = 0
ad:
	if an != 0 {
		b3 = an
		goto j
	}
	if ad == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto c
R:
	j = bc
	goto S
a:
	ao = 0
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = w & 128
	cA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bS = w & 15
	if bS == ao {
		aq = ao
		ar = ao
		goto g
	}
	bT = m.G1
	x = bT + 52
	cB = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cB != bU&1073741823 {
		av = 63
		goto h
	}
	if w&3 != 1 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bV == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bV - 1
	aw = 0
ae:
	if aw == 0 {
		goto c
	}
	b3 = aw
	goto j
Z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	goto l
U:
	c2 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	n = c2
	goto k
d:
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(cm)
	bq = -1
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	br = r
	Q = 1
	bs = bg
	R = J
	S = I
	bt = h
	az = c4
	aA = b9
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = c + 16
	if bt != 0 {
		l = S
		T = bu
		z = az
		A = aA
		U = 1
		goto o
	}
	if R == 1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = R | 1
	c6 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	l = cn
	T = c + 24
	z = az
	A = c6
	U = 0
o:
	bv = (Q + bs) & int32(int64(bq<<(uint(bi)%32))^int64(bq))
	s = l + bv<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	if l != 0 {
		goto ah
	}
	bw = 0
ai:
	bx = s + bw<<2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bx
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if V == 0 {
		ab = T
		goto i
	}
	if V&-2 != j {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	co = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if co != l2 {
		goto p
	}
	bz = c + 24
	bA = *(*int32)(unsafe.Add(a, uint32(by)))
	if bA == e {
		ab = bz
		goto i
	}
	W = 0
	if l2 == W {
		aa = W
		goto q
	}
	X = bA
	Y = e
	bB = l2
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bC == bD {
		goto ak
	}
	aa = bC - bD
q:
	if aa == 0 {
		ab = bz
		goto i
	}
p:
	br = s
	Q = Q + 1
	bs = bv
	R = V
	S = l
	bt = U
	az = z
	aA = A
	goto af
V:
	K = 0
	if l2 == K {
		P = K
		goto r
	}
	L = bl
	N = e
	bm = l2
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bn == bo {
		goto am
	}
	P = bn - bo
r:
	if P != 0 {
		goto d
	}
	goto W
am:
	O = 1
	bp = bm - O
	if bp != 0 {
		L = L + O
		N = N + O
		bm = bp
		goto al
	}
	P = K
	goto r
an:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	c7 = *(*int64)(unsafe.Add(a, uint32(ab)))
	n = c7
	goto k
ag:
	c5 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	l = S
	T = bu
	z = c5
	A = aA
	U = 1
	goto o
ah:
	bw = int32(1) << (uint(32-base.I32_wrap_i64(A)&255) % 32)
	goto ai
i:
	goto an
ak:
	Z = 1
	bE = bB - Z
	if bE != 0 {
		X = X + Z
		Y = Y + Z
		bB = bE
		goto aj
	}
	aa = W
	goto q
Y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aa:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	if f == ac {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cs != 0 {
		goto Q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if bH != 0 {
		goto ao
	}
ap:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto a
ao:
	m.StepsLeft = b - 1
	Fn1062(m, bH)
	a = m.M
	b = m.StepsLeft
	goto ap
ab:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ct != 0 {
		goto P
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if bI != 0 {
		goto aq
	}
ar:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto ac
aq:
	m.StepsLeft = b - 1
	Fn1062(m, bI)
	a = m.M
	b = m.StepsLeft
	goto ar
f:
	an = am
	goto ad
e:
	aj = d + 4
as:
	B++
	if B&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	cy = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aj))), base.Ui32(ak), base.Ui32(ah)))
	if ak != cy {
		goto as
	}
	al = 0
	if base.B2i32(bL == al)|base.B2i32(bK == al) == al {
		goto at
	}
au:
	v = 0
	if base.B2i32(cw == v)&base.B2i32(v <= ak) != 0 {
		am = v
		goto f
	}
	cz = base.AtomicNotify(m, aj, int32(0), int32(1))
	am = v
	goto f
m:
	if bK != 0 {
		goto av
	}
aw:
	bP = bN << 1 & (t << 29) >> 31 & 2147483647
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ag
	if ag == bM+124 {
		ah = bP
		ai = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ag-4))) = bQ
	ah = bP
	ai = u
	goto e
av:
	*(*int32)(unsafe.Add(a, uint32(u)+80)) = d + 16
	goto aw
at:
	*(*int32)(unsafe.Add(a, uint32(ai)+80)) = 0
	goto au
h:
	aw = av
	goto ae
g:
	as = d + 4
ax:
	B++
	if B&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	cC = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(as))), base.Ui32(at), base.Ui32(aq)))
	if at != cC {
		goto ax
	}
	au = 0
	if base.B2i32(bS == au)|base.B2i32(bR == au) == au {
		goto ay
	}
az:
	y = 0
	if base.B2i32(cA == y)&base.B2i32(y <= at) != 0 {
		av = y
		goto h
	}
	cD = base.AtomicNotify(m, as, int32(0), int32(1))
	av = y
	goto h
n:
	if bR != 0 {
		goto aA
	}
aB:
	bW = bU << 1 & (w << 29) >> 31 & 2147483647
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bX))) = ap
	if ap == bT+124 {
		aq = bW
		ar = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ap-4))) = bX
	aq = bW
	ar = x
	goto g
aA:
	*(*int32)(unsafe.Add(a, uint32(x)+80)) = d + 16
	goto aB
ay:
	*(*int32)(unsafe.Add(a, uint32(ar)+80)) = 0
	goto az
D:
	b1 = 0
	goto E
G:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto H
K:
	b7 = 0
	goto L
N:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto O
}
func Fn5932(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var C uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cb, c, e, f, aC, p, aD, aE, cc, cd, aF, aG, aH, aI, D int32
	var aJ, ce, aK, cf, aL, aM, aN, aO, E, aP, aQ, aR, aS, aT, aU, F int32
	var aV, cg, ch, aW, aX, G, aY, aZ, a0, a1, ci, a2, q, i, a3, a4 int32
	var cj, H, I, a5, a6, r, ck, cl, a7, a8, a9, ba, bb, l, d, bc int32
	var bd, be, j, bf, J, bg, bh, bi, s, bj, bk, K, bl, cm, bm, L int32
	var N, O, bn, bo, bp, P, bq, Q, cn, br, R, bs, S, T, bt, bu int32
	var bv, co, U, n, V, bw, t, bx, by, W, bz, cp, bA, bB, X, Y int32
	var Z, bC, bD, bE, aa, bF, ab, ac, bG, cq, cr, h, bH, cs, g, ad int32
	var ct, bI, cu, bJ, cv, bK, ae, af, cw, ag, u, bL, cx, bM, bN, v int32
	var cy, bO, bP, bQ, bR, ah, ai, aj, ak, al, cz, am, w, cA, an, ao int32
	var ap, x, bS, cB, bT, bU, y, cC, bV, bW, bX, bY, aq, ar, as, at int32
	var au, cD, av, z, cE, aw, ax, cF, bZ, b0, cG, cH, b1, cI, cJ, b2 int32
	var cK, cL, cM, cN, ay, cO, cP, b3, cQ, b4, cR, b5, b6, cS, cT, b7 int32
	var cU, cV, b8, cW, cX, cY, cZ, az, c0, c1, b9, c2 int32
	var ca, c3, c4, c5, aA, aB, c6, c7, A, B, c8, o int64
	_, _, _, _, _, _ = cA, cE, cO, cQ, c0, c2
	k = 0
	cb = m.G0
	c = cb - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	f = l2 << 1
	if 8193 <= uint32(f) {
		goto s
	}
	E = f & 16380
	if E == 0 {
		goto t
	}
	aQ = int32(uint32(E-1) >> 2)
	if aQ == 0 {
		goto u
	}
	aR = 1
	aS = aQ + aR
	aT = 0
	aU = aS & 2147483646
	F = k
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = F + e
	cg = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	ch = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = 5
	aX = -1640531527
	G = (cg ^ base.I32_rotl((ch^base.I32_rotl(aT, aW))*aX, aW)) * aX
	aY = F + 8
	aZ = aU - 2
	if aZ != 0 {
		aT = G
		aU = aZ
		F = aY
		goto v
	}
	if aS&aR == 0 {
		a2 = G
		goto w
	}
	a0 = G
	a1 = aY
x:
	ci = *(*int32)(unsafe.Add(a, uint32(a1+e)))
	a2 = (ci ^ base.I32_rotl(a0, int32(5))) * -1640531527
w:
	q = a2
	i = (E-1)&-4 + 4
y:
	if uint32(f) <= uint32(i) {
		l = q
		goto b
	}
	a3 = 1
	a4 = i + a3
	if i&a3 != 0 {
		goto z
	}
	H = q
	I = i
A:
	if a4 == f {
		l = H
		goto b
	}
	a5 = H
	a6 = I - f
	r = I + e
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	a7 = 5
	a8 = -1640531527
	a9 = (ck ^ base.I32_rotl((cl^base.I32_rotl(a5, a7))*a8, a7)) * a8
	ba = 2
	bb = a6 + ba
	if bb != 0 {
		a5 = a9
		a6 = bb
		r = r + ba
		goto B
	}
	l = a9
b:
	d = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	bc = Fn1044(m, d)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		goto C
	}
	cF = m.G1
	bZ = 40
	*(*int32)(unsafe.Add(a, uint32(cF+bZ))) = bc
	b0 = 8530256
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG+bZ)))
	m.StepsLeft = b - 1
	b1 = Fn927(m, cH)
	a = m.M
	b = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, _consts[38]))
	if cI < 0 {
		goto D
	}
	m.StepsLeft = b - 1
	cJ = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	b2 = cJ
E:
	cK = *(*int32)(unsafe.Add(a, _consts[39]))
	cL = *(*int32)(unsafe.Add(a, _consts[40]))
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if cM == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	cN = Fn1018(m, b0)
	a = m.M
	b = m.StepsLeft
	ay = 25925896
	m.StepsLeft = b - 1
	cO = Fn985(m, b0, cN, 1, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ay)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ay)
	a = m.M
	b = m.StepsLeft
F:
	m.StepsLeft = b - 1
	cP = Fn1018(m, b1)
	a = m.M
	b = m.StepsLeft
	b3 = 25925896
	m.StepsLeft = b - 1
	cQ = Fn985(m, b1, cP, 1, b3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, b3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[40])) = cL
	*(*int32)(unsafe.Add(a, _consts[39])) = cK
	if base.B2i32(b2 == 0) == 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aC = 0
	p = k
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = p + e
	aE = 4
	cc = *(*int32)(unsafe.Add(a, uint32(aD+aE)))
	cd = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = 5
	aG = -1640531527
	aH = (cc ^ base.I32_rotl((cd^base.I32_rotl(aC, aF))*aG, aF)) * aG
	if uint32(p+aE) < 4092 {
		aC = aH
		p = p + 8
		goto I
	}
	aI = 0
	D = -4
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = D + (e + f)
	ce = *(*int32)(unsafe.Add(a, uint32(aJ-4088)))
	aK = 4092
	cf = *(*int32)(unsafe.Add(a, uint32(aJ-aK)))
	aL = 5
	aM = -1640531527
	aN = (ce ^ base.I32_rotl((cf^base.I32_rotl(aI, aL))*aM, aL)) * aM
	aO = D + 8
	if uint32(aO) < uint32(aK) {
		aI = aN
		D = aO
		goto J
	}
	l = (aN ^ base.I32_rotl(aH, int32(5))) * -1640531527
	goto b
t:
	aP = 0
	q = aP
	i = aP
	goto y
u:
	a0 = 0
	a1 = k
	goto x
z:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(i+e))))
	H = (cj ^ base.I32_rotl(q, int32(5))) * -1640531527
	I = a4
	goto A
j:
	cR = m.G1
	b5 = 40
	*(*int32)(unsafe.Add(a, uint32(cR+b5))) = b4
	b6 = 8530192
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS+b5)))
	m.StepsLeft = b - 1
	b7 = Fn927(m, cT)
	a = m.M
	b = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, _consts[38]))
	if cU < 0 {
		goto K
	}
	m.StepsLeft = b - 1
	cV = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	b8 = cV
L:
	cW = *(*int32)(unsafe.Add(a, _consts[39]))
	cX = *(*int32)(unsafe.Add(a, _consts[40]))
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if cY == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	cZ = Fn1018(m, b6)
	a = m.M
	b = m.StepsLeft
	az = 25925896
	m.StepsLeft = b - 1
	c0 = Fn985(m, b6, cZ, 1, az)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, az)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, az)
	a = m.M
	b = m.StepsLeft
M:
	m.StepsLeft = b - 1
	c1 = Fn1018(m, b7)
	a = m.M
	b = m.StepsLeft
	b9 = 25925896
	m.StepsLeft = b - 1
	c2 = Fn985(m, b7, c1, 1, b9)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, b9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[40])) = cX
	*(*int32)(unsafe.Add(a, _consts[39])) = cW
	if base.B2i32(b8 == 0) == 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
P:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623068
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623068
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bd = -2
	be = l * -1640531527
	if uint32(be) <= 1 {
		goto R
	}
	j = be & bd
S:
	bf = d + 24
	J = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if J == 0 {
		goto T
	}
	ca = *(*int64)(unsafe.Add(a, uint32(bf)))
	bg = base.I32_wrap_i64(ca) & 255
	bh = int32(uint32(j) >> (uint(bg) % 32))
	bi = 2
	s = J + bh<<(uint(bi)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	bj = 32 - bg
	bk = s + int32(1)<<(uint(bj)%32)<<(uint(bi)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bk
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if K == 0 {
		goto U
	}
	if K&-2 != j {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	cm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if cm != f {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if e != bm {
		goto V
	}
W:
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	o = c4
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	bG = base.I32_wrap_i64(o)
	if bG == 0 {
		goto l
	}
	cq = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(o)>>32)))))
	if 1 < uint32(cq) {
		bK = bG
		ae = e
		goto X
	}
l:
	if e == 0 {
		goto Y
	}
	cr = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	h = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto Z
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bH
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	m.StepsLeft = b - 1
	cs = Fn5931(m, bf, c, c+24)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cs == bH {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	if g != 0 {
		goto ab
	}
ac:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = cv
	ae = 0
X:
	af = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	cw = *(*int32)(unsafe.Add(a, uint32(af)+16))
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = cw + 1
	ag = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	bL = u & 128
	cx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bM = u & 15
	if bM == ag {
		ai = ag
		aj = ag
		goto e
	}
	bN = m.G1
	v = bN + 52
	cy = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cy != bO&1073741823 {
		an = 63
		goto f
	}
	if u&3 != 1 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bP == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bP - 1
	ao = 0
ad:
	if ao != 0 {
		b4 = ao
		goto j
	}
	if ae == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto c
R:
	j = bd
	goto S
a:
	ap = 0
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	bS = x & 128
	cB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bT = x & 15
	if bT == ap {
		ar = ap
		as = ap
		goto g
	}
	bU = m.G1
	y = bU + 52
	cC = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cC != bV&1073741823 {
		aw = 63
		goto h
	}
	if x&3 != 1 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bW == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bW - 1
	ax = 0
ae:
	if ax == 0 {
		goto c
	}
	b4 = ax
	goto j
Z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	goto l
U:
	c3 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	o = c3
	goto k
d:
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(cn)
	br = -1
	c5 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	R = 1
	bs = s
	S = K
	T = J
	bt = bh
	bu = k
	aA = ca
	aB = c5
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = c + 16
	if bu != 0 {
		U = bv
		n = T
		A = aA
		B = aB
		V = 1
		goto o
	}
	if S == 1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = S | 1
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	co = *(*int32)(unsafe.Add(a, uint32(d)+32))
	U = c + 24
	n = co
	A = c7
	B = aB
	V = 0
o:
	bw = (R + bt) & int32(int64(br<<(uint(bj)%32))^int64(br))
	t = n + bw<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	if n != 0 {
		goto ah
	}
	bx = 0
ai:
	by = t + bx<<2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = by
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	if W == 0 {
		ac = U
		goto i
	}
	if W&-2 != j {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	cp = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if cp != f {
		goto p
	}
	bA = c + 24
	bB = *(*int32)(unsafe.Add(a, uint32(bz)))
	if bB == e {
		ac = bA
		goto i
	}
	X = 0
	if f == X {
		ab = X
		goto q
	}
	Y = bB
	Z = e
	bC = f
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bD == bE {
		goto ak
	}
	ab = bD - bE
q:
	if ab == 0 {
		ac = bA
		goto i
	}
p:
	R = R + 1
	bs = t
	S = W
	T = n
	bt = bw
	bu = V
	aA = A
	aB = B
	goto af
V:
	L = 0
	if f == L {
		Q = L
		goto r
	}
	N = bm
	O = e
	bn = f
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bo == bp {
		goto am
	}
	Q = bo - bp
r:
	if Q != 0 {
		goto d
	}
	goto W
am:
	P = 1
	bq = bn - P
	if bq != 0 {
		N = N + P
		O = O + P
		bn = bq
		goto al
	}
	Q = L
	goto r
an:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	c8 = *(*int64)(unsafe.Add(a, uint32(ac)))
	o = c8
	goto k
ag:
	c6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	U = bv
	n = T
	A = aA
	B = c6
	V = 1
	goto o
ah:
	bx = int32(1) << (uint(32-base.I32_wrap_i64(A)&255) % 32)
	goto ai
i:
	goto an
ak:
	aa = 1
	bF = bC - aa
	if bF != 0 {
		Y = Y + aa
		Z = Z + aa
		bC = bF
		goto aj
	}
	ab = X
	goto q
Y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aa:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	if g == ad {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ct != 0 {
		goto Q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	if bI != 0 {
		goto ao
	}
ap:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto a
ao:
	m.StepsLeft = b - 1
	Fn1062(m, bI)
	a = m.M
	b = m.StepsLeft
	goto ap
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cu != 0 {
		goto P
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	if bJ != 0 {
		goto aq
	}
ar:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto ac
aq:
	m.StepsLeft = b - 1
	Fn1062(m, bJ)
	a = m.M
	b = m.StepsLeft
	goto ar
f:
	ao = an
	goto ad
e:
	ak = d + 4
as:
	C++
	if C&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	cz = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ak))), base.Ui32(al), base.Ui32(ai)))
	if al != cz {
		goto as
	}
	am = 0
	if base.B2i32(bM == am)|base.B2i32(bL == am) == am {
		goto at
	}
au:
	w = 0
	if base.B2i32(cx == w)&base.B2i32(w <= al) != 0 {
		an = w
		goto f
	}
	cA = base.AtomicNotify(m, ak, int32(0), int32(1))
	an = w
	goto f
m:
	if bL != 0 {
		goto av
	}
aw:
	bQ = bO << 1 & (u << 29) >> 31 & 2147483647
	bR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ah
	if ah == bN+124 {
		ai = bQ
		aj = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ah-4))) = bR
	ai = bQ
	aj = v
	goto e
av:
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = d + 16
	goto aw
at:
	*(*int32)(unsafe.Add(a, uint32(aj)+80)) = 0
	goto au
h:
	ax = aw
	goto ae
g:
	at = d + 4
ax:
	C++
	if C&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	cD = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(at))), base.Ui32(au), base.Ui32(ar)))
	if au != cD {
		goto ax
	}
	av = 0
	if base.B2i32(bT == av)|base.B2i32(bS == av) == av {
		goto ay
	}
az:
	z = 0
	if base.B2i32(cB == z)&base.B2i32(z <= au) != 0 {
		aw = z
		goto h
	}
	cE = base.AtomicNotify(m, at, int32(0), int32(1))
	aw = z
	goto h
n:
	if bS != 0 {
		goto aA
	}
aB:
	bX = bV << 1 & (x << 29) >> 31 & 2147483647
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aq
	if aq == bU+124 {
		ar = bX
		as = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aq-4))) = bY
	ar = bX
	as = y
	goto g
aA:
	*(*int32)(unsafe.Add(a, uint32(y)+80)) = d + 16
	goto aB
ay:
	*(*int32)(unsafe.Add(a, uint32(as)+80)) = 0
	goto az
D:
	b2 = 0
	goto E
G:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto H
K:
	b8 = 0
	goto L
N:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto O
}
func Fn5977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c3, c, k, aZ, f, y, c4, U, a0, c5, a1, a2, c6, V, c7, z int32
	var a3, W, a4, a5, c8, c9, a6, da, db, dc, dd, o, de, X, a7, a8 int32
	var df, a9, dg, Y, ba, bb, dh, di, bc, bd, dj, I, Z, be, dk, aa int32
	var dl, v, dm, g, A, dn, ab, bf, do, bg, bh, dp, ac, dq, B, bi int32
	var ad, bj, bk, dr, ds, bl, dt, du, dv, dw, p, dx, ae, bm, bn, dy int32
	var bo, dz, af, bp, bq, dA, dB, br, bs, dC, J, ag, bt, dD, ah, dE int32
	var w, dF, C, dG, dH, ai, x, dI, bu, bv, dJ, bw, bx, dK, by, bz int32
	var bA, bB, aj, dL, dM, dN, dO, dP, dQ, dR, dS, K, ak, al, dT, bC int32
	var dU, D, bD, bE, bF, am, an, bG, bH, ao, ap, aq, bI, bJ, ar, bK int32
	var bL, bM, bN, E, dV, as, F, dW, at, bO, dX, bP, bQ, dY, dZ, d0 int32
	var e, r, G, d1, bR, d2, au, bS, bT, d3, d4, av, d5, d6, h, d7 int32
	var i, bU, bV, d8, bW, d9, bX, aw, ax, bY, ay, bZ, b0, ea, eb, b1 int32
	var b2, b3, b4, b5, az, b6, b7, L, b8, b9, N, aA, ca, cb, aB, cc int32
	var cd, ce, aC, cf, aD, aE, aF, ec, cg, ch, ci, cj, ck, ed, cl, cm int32
	var ee, ef, cn, eg, co, eh, cp, ei, ej, ek, el, em, aG, cq, en, eo int32
	var ep, aH, eq, er, d, s, cr, cs, es, t, O, aI, ct, P, H, cu int32
	var aJ, aK, cv, cw, cx, aL, aM, cy, cz, Q, et, cA, aN, eu, cB, cC int32
	var cD, ev, ew, ex, cE, ey, cF, ez, eA, eB, eC, eD, aO, cG, eE, eF int32
	var eG, aP, eH, eI, eJ, eK, eL, eM, l, eN, eO, eP, eQ, cH, cI, eR int32
	var cJ, cK, aQ, n, eS, eT, aR, eU, eV, eW, cL, cM, eX, aS, eY, eZ int32
	var e0, cN, R, e1, cO, aT, cP, aU, cQ, aV, cR, e2, cS, cT, cU, cV int32
	var j, e3, q, e4, e5, e6, e7, e8, e9, fa, cW, fb, fc, fd, fe, ff int32
	var aW, fg, fh, cX, aX, fi, fj, S, cY, cZ, fk, fl, fm, aY, c0, fn int32
	var fo, c1, u, c2, fp, T, fq int32
	var fr, fs int64
	_, _, _, _, _, _, _, _, _ = eq, eH, eN, eO, eP, e1, fb, fg, fo
	c3 = m.G0
	c = c3 - 32
	m.G0 = c
	if uint32(l2) <= 24 {
		goto B
	}
	if l3 != 0 {
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+1308)))
	if dH != 1 {
		goto c
	}
	ai = (l2 + 7) & -8
	if 1024 < uint32(ai) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	bv = bu + ai
	if uint32(dI) < uint32(bv) {
		goto C
	}
	by = bv
	bz = bu
D:
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	bG = 1
	bH = bz
E:
	ao = bG
	ap = bH
	aq = 0
o:
	bI = l2
	bJ = ao
	ar = ap
	bK = aq
F:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bJ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(c))) = 25380888
	bM = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bL
	bN = 0
	if bK == bN {
		goto G
	}
	S = bN
	cY = bM
	cZ = bL
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25380888
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	fk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	switch fk - 2 {
	case 0:
		goto I
	case 1:
		goto J
	default:
		u = S
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return u
K:
	c2 = 0
	fp = m.G0
	T = fp - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(T))) = c2
	m.StepsLeft = b - 1
	fq = Fn10873(m, 8584077, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = fq
	base.Wasm_trap_unreachable()
	for {
	}
B:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1312)))
	if uint32(l2) <= 8 {
		goto L
	}
	if uint32(l3) < uint32(aZ) {
		goto M
	}
	m.StepsLeft = b - 1
	dE = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	w = dE
h:
	if w == 0 {
		goto N
	}
	dF = 1232
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w))), uint32(dF))
	C = w
O:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l2
	if l2 == 0 {
		u = C
		goto b
	}
	base.MemoryCopy(m, C+8, l1, l2)
	u = C
	goto b
L:
	if uint32(l3) < uint32(aZ) {
		goto P
	}
	m.StepsLeft = b - 1
	dl = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	v = dl
i:
	if v == 0 {
		goto Q
	}
	dm = 1104
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(dm))
	C = v
	goto O
P:
	f = k + 1448
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	a0 = U + 24
	if uint32(a0) <= uint32(c4) {
		goto R
	}
	V = 2
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	a3 = Fn3680(m, z)
	a = m.M
	b = m.StepsLeft
	if a3 == 99 {
		goto S
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if da != 0 {
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, db+832, a3)
	a = m.M
	b = m.StepsLeft
	dc = *(*int32)(unsafe.Add(a, _consts[43]))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c7+dc))))
	if dd != 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	de = *(*int32)(unsafe.Add(a, uint32(o)+4))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = X + 8
	a8 = X + 24
	if uint32(a8) <= uint32(de) {
		goto T
	}
	m.StepsLeft = b - 1
	dg = Fn3680(m, o)
	a = m.M
	b = m.StepsLeft
	if dg != 99 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = Y + 8
	bb = Y + 24
	dh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(dh) < uint32(bb) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	*(*int32)(unsafe.Add(a, uint32(Y))) = V | f
	di = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bc = di + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bc
	if bc != 200 {
		I = ba
		goto e
	}
	bd = ba
U:
	Z = o
	be = bd
V:
	dk = *(*int32)(unsafe.Add(a, uint32(Z)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(Z)+156)) = f
	aa = be
p:
	v = aa
	goto i
R:
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	*(*int32)(unsafe.Add(a, uint32(U))) = f | 2
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+1464))
	a1 = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+1464)) = a1
	a2 = U + 8
	if a1 != 200 {
		v = a2
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+156))
	*(*int32)(unsafe.Add(a, uint32(k)+1456)) = c6
	*(*int32)(unsafe.Add(a, uint32(y)+156)) = f
	v = a2
	goto i
e:
	aa = I
	goto p
S:
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	a4 = W + 8
	a5 = W + 24
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(c8) < uint32(a5) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	*(*int32)(unsafe.Add(a, uint32(W))) = V | f
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a6 = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a6
	if a6 != 200 {
		I = a4
		goto e
	}
	Z = z
	be = a4
	goto V
W:
	aa = 0
	goto p
d:
	m.StepsLeft = b - 1
	dj = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	I = dj
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	*(*int32)(unsafe.Add(a, uint32(X))) = V | f
	df = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a9 = df + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a9
	if a9 == 200 {
		bd = a7
		goto U
	}
	I = a7
	goto e
Q:
	u = 0
	goto b
M:
	g = k + 1448
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	bf = ab + 40
	if uint32(bf) <= uint32(dn) {
		goto X
	}
	ac = 2
	dq = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	bi = Fn3680(m, B)
	a = m.M
	b = m.StepsLeft
	if bi == 99 {
		goto Y
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if dt != 0 {
		goto f
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, du+832, bi)
	a = m.M
	b = m.StepsLeft
	dv = *(*int32)(unsafe.Add(a, _consts[43]))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dq+dv))))
	if dw != 1 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	bm = ae + 8
	bn = ae + 40
	if uint32(bn) <= uint32(dx) {
		goto Z
	}
	m.StepsLeft = b - 1
	dz = Fn3680(m, p)
	a = m.M
	b = m.StepsLeft
	if dz != 99 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	bp = af + 8
	bq = af + 40
	dA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(dA) < uint32(bq) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	*(*int32)(unsafe.Add(a, uint32(af))) = ac | g
	dB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	br = dB + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = br
	if br != 200 {
		J = bp
		goto g
	}
	bs = bp
aa:
	ag = p
	bt = bs
ab:
	dD = *(*int32)(unsafe.Add(a, uint32(ag)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(ag)+156)) = g
	ah = bt
q:
	w = ah
	goto h
X:
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	*(*int32)(unsafe.Add(a, uint32(ab))) = g | 2
	do = *(*int32)(unsafe.Add(a, uint32(k)+1464))
	bg = do + 1
	*(*int32)(unsafe.Add(a, uint32(k)+1464)) = bg
	bh = ab + 8
	if bg != 200 {
		w = bh
		goto h
	}
	dp = *(*int32)(unsafe.Add(a, uint32(A)+156))
	*(*int32)(unsafe.Add(a, uint32(k)+1456)) = dp
	*(*int32)(unsafe.Add(a, uint32(A)+156)) = g
	w = bh
	goto h
g:
	ah = J
	goto q
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	bj = ad + 8
	bk = ad + 40
	dr = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(dr) < uint32(bk) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac | g
	ds = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bl = ds + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bl
	if bl != 200 {
		J = bj
		goto g
	}
	ag = B
	bt = bj
	goto ab
ac:
	ah = 0
	goto q
f:
	m.StepsLeft = b - 1
	dC = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	J = dC
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	*(*int32)(unsafe.Add(a, uint32(ae))) = ac | g
	dy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bo = dy + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bo
	if bo == 200 {
		bs = bm
		goto aa
	}
	J = bm
	goto g
N:
	u = 0
	goto b
c:
	if uint32(l2) <= 513 {
		goto ad
	}
	if 4294967287 <= uint32(l2) {
		goto ae
	}
	m.StepsLeft = b - 1
	D = Fn1061(m, l2+9)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
	bD = 1
	bE = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(D))), uint32(bD))
	bF = D + 8
	*(*uint8)(unsafe.Add(a, uint32(bF+l2))) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l2 + bD
	ao = 3
	ap = bF
	aq = bE
	goto o
C:
	m.StepsLeft = b - 1
	dJ = Fn3680(m, x)
	a = m.M
	b = m.StepsLeft
	if dJ != 99 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	bx = bw + ai
	dK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(dK) < uint32(bx) {
		goto c
	}
	by = bx
	bz = bw
	goto D
j:
	bI = am
	bJ = 0
	ar = an
	bK = 1
	goto F
ad:
	bA = 2
	m.StepsLeft = b - 1
	bB = Fn1061(m, l2)
	a = m.M
	b = m.StepsLeft
	if bB != 0 {
		ao = bA
		ap = bB
		aq = 0
		goto o
	}
	aj = 0
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM+172)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+112))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+968))
	if dP != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3511(m, dL+832)
	a = m.M
	b = m.StepsLeft
	switch aj {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if ak != 0 {
		bG = bA
		bH = ak
		goto E
	}
	am = aj
	an = 1
	goto j
r:
	goto aj
k:
	ak = 0
	goto r
l:
	if K != 0 {
		ak = K
		goto r
	}
	if l0 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto k
ag:
	m.StepsLeft = b - 1
	dS = Fn1061(m, l2)
	a = m.M
	b = m.StepsLeft
	K = dS
	goto l
ai:
	m.StepsLeft = b - 1
	dR = Fn1064(m, aj, l2)
	a = m.M
	b = m.StepsLeft
	K = dR
	goto l
ah:
	m.StepsLeft = b - 1
	dQ = Fn1063(m, l2, 1)
	a = m.M
	b = m.StepsLeft
	K = dQ
	goto l
ae:
	al = 1
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dT + al
	bC = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, bC, al)
	a = m.M
	b = m.StepsLeft
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dU - 1
	am = bC
	an = al
	goto j
af:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	am = 0
	an = 1
	goto j
G:
	if l2 != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 12
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1312)))
	if uint32(l3) < uint32(dV) {
		goto am
	}
	m.StepsLeft = b - 1
	d0 = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	e = d0
m:
	if e != 0 {
		goto an
	}
ao:
	if e == 0 {
		goto ap
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if d4 != 0 {
		goto aq
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eN = 48
	eO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	eP = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l)+48)), base.Ui32(eM)))
	eQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	cH = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if uint32(eQ) < uint32(cH) {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	eR = *(*int32)(unsafe.Add(a, uint32(cI)+968))
	if eR != 0 {
		goto a
	}
	cJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	cK = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if cK == -1 {
		goto ar
	}
	aQ = cK
as:
	if uint32(cJ) < uint32(aQ) {
		goto a
	}
	n = cI + 832
	eS = 5
	eT = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(eT+172)))
	eU = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+968))
	if eV != 0 {
		goto a
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	cL = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+2349)) = uint16(cL)
	cM = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2348)) = uint8(cM)
	*(*uint8)(unsafe.Add(a, uint32(n)+2351)) = uint8(cL)
	*(*int64)(unsafe.Add(a, uint32(n)+2340)) = base.I64_extend_i32_u(cJ) | base.I64_extend_i32_u(aQ)<<32
	if eW == cM {
		goto at
	}
	fd = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+2316)) = uint8(fd)
	fe = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+3196))))
	if fe != 99 {
		goto a
	}
au:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+3196)), uint32(eS))
	ff = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = *(*int32)(unsafe.Add(a, uint32(ff)+68))
	fg = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aW)+1260)), base.Ui32(int32(2))))
	fh = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aW)+1276)), uint32(fh))
	m.StepsLeft = b - 1
	Fn7353(m, aW)
	a = m.M
	b = m.StepsLeft
a:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(cX)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	aX = e
s:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = aX
	cY = fj
	cZ = fi
	goto H
ak:
	base.MemoryCopy(m, ar, l1, l2)
	goto al
am:
	as = E + 1448
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	bO = at + 24
	if !(uint32(bO) <= uint32(dW)) {
		m.StepsLeft = b - 1
		dZ = Fn3395(m, l0, 2, 44, 16, as)
		a = m.M
		b = m.StepsLeft
		e = dZ
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bO
	*(*int32)(unsafe.Add(a, uint32(at))) = as | 2
	dX = *(*int32)(unsafe.Add(a, uint32(E)+1464))
	bP = dX + 1
	*(*int32)(unsafe.Add(a, uint32(E)+1464)) = bP
	bQ = at + 8
	if bP != 200 {
		e = bQ
		goto m
	}
	dY = *(*int32)(unsafe.Add(a, uint32(F)+156))
	*(*int32)(unsafe.Add(a, uint32(E)+1456)) = dY
	*(*int32)(unsafe.Add(a, uint32(F)+156)) = as
	e = bQ
	goto m
av:
	m.StepsLeft = b - 1
	Fn6691(m, 8467171)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
an:
	r = *(*int32)(unsafe.Add(a, uint32(c+24)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	d1 = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	bR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if d1|base.B2i32(bR != 1) == 0 {
		goto aw
	}
	if bR == 3 {
		goto ax
	}
	bS = 1040
ay:
	bT = bS
az:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(bT))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d3
	goto ao
aw:
	d2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	au = Fn1061(m, G)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto av
	}
	if G != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	bT = 1040
	goto az
aA:
	base.MemoryCopy(m, au, d2, G)
	goto aB
ax:
	bS = 5136
	goto ay
ap:
	aX = 0
	goto s
aq:
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d5 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	switch d5 - 2 {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
		goto a
	}
t:
	eJ = 1040
	eK = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(eJ))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aX = eK
	goto s
aD:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	s = d + 868
	cr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+872))
	es = *(*int32)(unsafe.Add(a, uint32(d)+876))
	if cs == es {
		goto aE
	}
	cA = cs
aF:
	aN = cA + 1
	*(*int32)(unsafe.Add(a, uint32(d)+872)) = aN
	if aN == 0 {
		goto K
	}
	eu = *(*int32)(unsafe.Add(a, uint32(s)))
	cB = eu + aN<<3
	cC = 8
	cD = cr - cC
	*(*int32)(unsafe.Add(a, uint32(cB-4))) = cD
	*(*int32)(unsafe.Add(a, uint32(cB-cC))) = e
	ev = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cD)))))
	if 1 < uint32(ev) {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(cr-4)))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cE = ew + ex + 8
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cE
	ey = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if uint32(cE) <= uint32(ey<<3) {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+144))
	ez = *(*int32)(unsafe.Add(a, uint32(cF)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+968))
	if eA == 3 {
		goto u
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if eB != 99 {
		goto u
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aO = eD - 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(cG) <= uint32(aO) {
		goto aG
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+aO<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(d))) = eF - -1048576
	eG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aP = *(*int32)(unsafe.Add(a, uint32(eG)+68))
	eH = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aP)+1260)), base.Ui32(int32(1))))
	eI = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aP)+1276)), uint32(eI))
	m.StepsLeft = b - 1
	Fn7353(m, aP)
	a = m.M
	b = m.StepsLeft
u:
	goto a
aC:
	d6 = *(*int32)(unsafe.Add(a, uint32(av)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d7 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d7
	i = h + 40
	bU = c + 28
	bV = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aw = 32 - bX
	ax = int32(1) << (uint(aw) % 32)
	bY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bY != 0 {
		goto aH
	}
	ay = bV
aI:
	if uint32(int32(uint32(ay*3)>>2)) <= uint32(bW+d9) {
		goto aJ
	}
	b3 = bX
	b4 = aw
	b5 = ax
	az = bY
aK:
	b6 = -2
	b7 = d8 * -480352335
	if uint32(b7) <= 1 {
		goto aL
	}
	L = b7 & b6
aM:
	b8 = int32(uint32(L) >> (uint(b3) % 32))
	b9 = 2
	N = az + b8<<(uint(b9)%32)
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(aA) < uint32(b9) {
		goto aN
	}
	cb = -1
	aB = 1
	cc = N
	cd = b8
	ce = aA
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce | aC
	cf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = (aB + cd) & int32(int64(cb<<(uint(b4)%32))^int64(cb))
	aE = cf + aD<<2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(aC) < uint32(aF) {
		aB = aB + aC
		cc = aE
		cd = aD
		ce = aF
		goto aO
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	cg = 2
	ch = aE
	ci = aF
	cj = cf + int32(1)<<(uint(32-ec)%32)<<(uint(cg)%32) + aD<<(uint(cg)%32)
aP:
	ck = 1
	if ci == ck {
		goto aQ
	}
	cm = L
aR:
	*(*int32)(unsafe.Add(a, uint32(ch))) = cm
	ee = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ef + 1
	cn = ck
aS:
	if cn == 0 {
		goto t
	}
	eg = *(*int32)(unsafe.Add(a, uint32(h)+64))
	co = eg + d6
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = co
	eh = *(*int32)(unsafe.Add(a, uint32(h)+148))
	if uint32(co) <= uint32(eh<<3) {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)+144))
	ei = *(*int32)(unsafe.Add(a, uint32(cp)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+968))
	if ej == 3 {
		goto v
	}
	ek = *(*int32)(unsafe.Add(a, uint32(h)+204))
	if ek != 99 {
		goto v
	}
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = el
	em = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aG = em - 1
	cq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(cq) <= uint32(aG) {
		goto aT
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(en+aG<<2)))
	*(*int32)(unsafe.Add(a, uint32(h)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(h))) = eo - -1048576
	ep = *(*int32)(unsafe.Add(a, uint32(cp)))
	aH = *(*int32)(unsafe.Add(a, uint32(ep)+68))
	eq = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aH)+1260)), base.Ui32(int32(1))))
	er = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aH)+1276)), uint32(er))
	m.StepsLeft = b - 1
	Fn7353(m, aH)
	a = m.M
	b = m.StepsLeft
v:
	goto a
aH:
	ay = ax
	goto aI
aJ:
	bZ = 2
	if uint32(bW) < uint32(int32(uint32(ay)>>(uint(bZ)%32))) {
		goto aU
	}
	b0 = ax
aV:
	m.StepsLeft = b - 1
	ea = Fn1135(m, i, b0)
	a = m.M
	b = m.StepsLeft
	if ea == 2 {
		cn = bV
		goto aS
	}
	eb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	b2 = 32 - b1
	b3 = b1
	b4 = b2
	b5 = int32(1) << (uint(b2) % 32)
	az = eb
	goto aK
aU:
	b0 = bZ << (uint(aw) % 32)
	goto aV
aL:
	L = b6
	goto aM
aN:
	if az != 0 {
		goto aW
	}
	ca = 0
aX:
	ch = N
	ci = aA
	cj = N + ca<<2
	goto aP
aW:
	ca = b5
	goto aX
aQ:
	ed = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cl = 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ed - cl
	cm = L | cl
	goto aR
aT:
	m.StepsLeft = b - 1
	Fn10874(m, aG, cq)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == d+880 {
		P = 16
		goto w
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if O == 0 {
		P = 1
		goto w
	}
	if 134217727 < uint32(O) {
		goto aY
	}
	aI = 1
	ct = O << 4
	P = O<<(uint(aI)%32) | base.B2i32(7 < uint32(aI<<(uint(0-base.I32_clz(ct-aI))%32)-ct))
w:
	m.StepsLeft = b - 1
	H = Fn1061(m, P<<3)
	a = m.M
	b = m.StepsLeft
	if d+880 == t {
		goto aZ
	}
	if H == 0 {
		goto a0
	}
	cx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cx != 0 {
		goto a1
	}
a2:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
x:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	Q = 1
n:
	if Q == 0 {
		goto t
	}
	et = *(*int32)(unsafe.Add(a, uint32(d)+872))
	cA = et
	goto aF
aY:
	Q = 0
	goto n
aZ:
	if H == 0 {
		goto a3
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cu == 0 {
		goto x
	}
	aJ = H
	aK = t
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = fr
	cv = 8
	cw = aK + cv
	if uint32(cw) < uint32(t+cu<<3) {
		aJ = aJ + cv
		aK = cw
		goto a4
	}
	goto x
a3:
	Q = 0
	goto n
a0:
	Q = 0
	goto n
a1:
	aL = H
	aM = t
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = fs
	cy = 8
	cz = aM + cy
	if uint32(cz) < uint32(t+cx<<3) {
		aL = aL + cy
		aM = cz
		goto a5
	}
	goto a2
aG:
	m.StepsLeft = b - 1
	Fn10874(m, aO, cG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	aQ = cH
	goto as
at:
	eX = *(*int32)(unsafe.Add(a, uint32(n)))
	aS = *(*int32)(unsafe.Add(a, uint32(eX)+68))
	if aS != aR {
		goto y
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+968))
	if eZ&-2 == 2 {
		goto y
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(e0)+3668)) = uint8(cN)
	R = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	e1 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(R)+4020)), base.Ui32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(R)+944))
	if cO == 0 {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(R)+940))
	cP = cO << 2
	aU = cP - 4
	cQ = 28
	if aU&cQ != cQ {
		goto a6
	}
	cV = aT
a7:
	if uint32(aU) < 28 {
		goto z
	}
	j = cV
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(j)))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(e3)+2316)) = uint8(q)
	e4 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*uint8)(unsafe.Add(a, uint32(e4)+2316)) = uint8(q)
	e5 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*uint8)(unsafe.Add(a, uint32(e5)+2316)) = uint8(q)
	e6 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*uint8)(unsafe.Add(a, uint32(e6)+2316)) = uint8(q)
	e7 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*uint8)(unsafe.Add(a, uint32(e7)+2316)) = uint8(q)
	e8 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*uint8)(unsafe.Add(a, uint32(e8)+2316)) = uint8(q)
	e9 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*uint8)(unsafe.Add(a, uint32(e9)+2316)) = uint8(q)
	fa = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*uint8)(unsafe.Add(a, uint32(fa)+2316)) = uint8(q)
	cW = j + 32
	if cW != aT+cP {
		j = cW
		goto a8
	}
z:
	fb = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(R)+4020)), base.Ui32(int32(1))))
	fc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+3196))))
	if fc == 99 {
		goto au
	}
	goto a
y:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	aV = aT
	cR = 0 - (int32(uint32(aU)>>2)+1)&7
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(e2)+2316)) = uint8(cS)
	cT = aV + 4
	cU = cR + cS
	if cU != 0 {
		aV = cT
		cR = cU
		goto a9
	}
	cV = cT
	goto a7
A:
	m.StepsLeft = b - 1
	Fn1062(m, c1)
	a = m.M
	b = m.StepsLeft
	u = S
	goto b
J:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = fm - 8
	c0 = 1
	fn = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aY))), base.Ui32(c0)))
	if fn != c0 {
		u = S
		goto b
	}
	fo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY)))))
	c1 = aY
	goto A
I:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c1 = fl
	goto A
}
func Fn6007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, b4, aR, d, aS, b5, al, b6, k, am, h, b7, aT, aU, b8, b9 int32
	var c, x, y, aV, ca, o, aW, z, cb, an, ao, aX, p, aY, A, cc int32
	var cd, B, ce, cf, cg, aZ, ch, ap, C, ci, cj, q, a0, ck, a1, cl int32
	var a2, cm, a3, e, l, D, a4, aq, a5, E, ar, cn, a6, a7, a8, a9 int32
	var as, F, ba, co, cp, bb, bc, at, bd, be, bf, au, G, H, bg, cq int32
	var av, bh, bi, bj, aw, I, bk, cr, cs, bl, ct, ax, ay, az, bm, J int32
	var cu, bn, aA, bo, cv, K, cw, cx, cy, aB, aC, cz, cA, cB, f, cC int32
	var cD, aD, L, bp, bq, cE, br, cF, cG, bs, N, bt, bu, cH, bv, cI int32
	var bw, cJ, bx, aE, by, cK, g, cL, cM, aF, O, bz, bA, cN, bB, cO int32
	var cP, bC, bD, aG, P, bE, bF, cQ, bG, cR, Q, i, aH, cS, cT, cU int32
	var R, cV, r, S, T, cW, aI, aJ, bH, s, U, cX, j, V, aK, bI int32
	var W, t, bJ, X, Y, cY, bK, bL, bM, Z, aa, cZ, bN, bO, ab, c0 int32
	var bP, c1, aL, ac, c2, c3, bQ, ad, bR, c4, ae, bS, bT, bU, c5, c6 int32
	var bV, bW, aM, af, ag, bX, c7, u, bY, ah, c8, aN, aO, bZ, v, b0 int32
	var ai, c9, da, aj, db, dc, dd, b1, de, aP, ak, df, dg, w, b2, dh int32
	var b3, di, dj, dk, n int32
	var dl, dm int64
	_, _, _ = cp, cs, cA
	aQ = 0
	b4 = m.G0
	aR = 16
	d = b4 - aR
	m.G0 = d
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aS&aR == aQ {
		goto v
	}
	k = l2
	am = aS
w:
	h = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aT = int32(uint32(am)>>12) & base.B2i32(b7 == 1)
	if aT != 0 {
		goto x
	}
	aU = 0
y:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(h|(am<<21&-2147483648|aU)) | base.I64_extend_i32_u(l1)<<32
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if b8 != 0 {
		goto z
	}
g:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return n
b:
	n = 0
	goto a
v:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	al = Fn5955(m, l2, b5)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(al)))
	k = al
	am = b6
	goto w
x:
	aU = 1073741824
	goto y
A:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, dk)
	a = m.M
	b = m.StepsLeft
	goto b
z:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b9 == 0 {
		goto c
	}
	c = l0 + 4
	x = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 8 - x
	aV = d + 12
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ca != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if aT != 0 {
		goto F
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if bx&64 != 0 {
		goto G
	}
	aE = cJ
H:
	if bx&1024 != 0 {
		goto I
	}
	if h == 0 {
		goto J
	}
	i = l0 + 8
	aH = aQ
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(aE+aH<<1))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cS)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cT == 0 {
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if cU == 0 {
		goto c
	}
	R = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cV == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto c
	}
	S = 2 - R
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if T != 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	U = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cX == T {
		goto O
	}
	bP = T
P:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = c1 + bP*12
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = r
	if uint32(r) < uint32(S) {
		goto Q
	}
	ac = S
R:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(aL))) = U
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c2 + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c3 + ac
	ae = ac
	bS = U
S:
	if ae != 0 {
		goto T
	}
U:
	bT = R + ae
	if uint32(bT) < 2 {
		R = bT
		goto L
	}
	bU = aH + 1
	if bU != h {
		aH = bU
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if c5 == 0 {
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if c6 == 0 {
		goto c
	}
	bV = 1
	bW = 6
	aM = h * bW & bW
	if aM == 0 {
		n = bV
		goto a
	}
	af = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = aM - af
	bX = d + 12
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if c7 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if q == 0 {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a0 != 0 {
		goto X
	}
Y:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = ck + x
	if uint32(a1) < 8 {
		x = a1
		goto C
	}
	goto E
Z:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	q = 0
	goto d
aa:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
D:
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if o == 0 {
		goto ab
	}
	aW = l0 + 8
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z == 0 {
		goto l
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aW)))
	an = cb + z*12
	ao = *(*int32)(unsafe.Add(a, uint32(an-4)))
	aX = an - 8
	p = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(ao) < uint32(p) {
		goto aa
	}
	if p == ao {
		goto l
	}
	aY = ao - p
	if uint32(aY) < uint32(y) {
		goto ac
	}
	A = y
ad:
	*(*int32)(unsafe.Add(a, uint32(aX))) = A + p
	cc = *(*int32)(unsafe.Add(a, uint32(an-12)))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cd + A
	*(*int32)(unsafe.Add(a, uint32(aV))) = A
	q = cc + p
	goto d
l:
	m.StepsLeft = b - 1
	B = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto ae
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ce == z {
		goto af
	}
	aZ = z
ag:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = ch + aZ*12
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = o
	if uint32(o) < uint32(y) {
		goto ah
	}
	C = y
ai:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(ap))) = B
	ci = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ci + 1
	cj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cj + C
	*(*int32)(unsafe.Add(a, uint32(aV))) = C
	q = B
	goto d
ac:
	A = aY
	goto ad
ae:
	q = 0
	goto d
af:
	m.StepsLeft = b - 1
	cf = Fn2399(m, aW)
	a = m.M
	b = m.StepsLeft
	if cf == 0 {
		goto Z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = cg
	goto ag
ah:
	C = o
	goto ai
X:
	base.MemoryCopy(m, q, x+d, a0)
	goto Y
F:
	cl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if a2 == cm {
		goto aj
	}
	bn = a2
ak:
	aA = bn + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aA
	if aA != 0 {
		goto al
	}
	bo = 0
	cv = m.G0
	K = cv - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	m.StepsLeft = b - 1
	cw = Fn10873(m, 8584077, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = cw
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aB = 4
	aC = cl - 8
	*(*int32)(unsafe.Add(a, uint32(cy+aA<<2-aB))) = aC
	cz = 0
	cA = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aC))), base.Ui32(int32(1))))
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	cB = m.G0
	f = cB - 16
	m.G0 = f
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cC != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
an:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, cx)
	a = m.M
	b = m.StepsLeft
	goto b
aj:
	a3 = 0
	e = l0 + 68
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != l0+80 {
		goto ao
	}
	a4 = 0
	m.StepsLeft = b - 1
	aq = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if aq == a4 {
		J = a4
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a5 == 0 {
		goto m
	}
	E = l
	ar = aq
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = cn
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	a6 = 4
	a7 = E + a6
	if uint32(a7) < uint32(l+a5<<2) {
		E = a7
		ar = ar + a6
		goto ap
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a8 == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	as = a9
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(as)))
	if F == 0 {
		goto n
	}
	ba = 1
	co = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(F))), base.Ui32(ba)))
	if co != ba {
		goto n
	}
	cp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
n:
	bb = as + 4
	if uint32(bb) < uint32(a9+a8<<2) {
		as = bb
		goto aq
	}
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
ar:
	bm = 1
as:
	J = bm
i:
	if J == 0 {
		goto an
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bn = cu
	goto ak
j:
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	goto ar
at:
	at = 1
	bd = 0
	be = 3
	bf = D << (uint(be) % 32)
	au = D<<(uint(at)%32) | base.B2i32(uint32(be) < uint32(at<<(uint(bd-base.I32_clz(bf-at))%32)-bf))
	m.StepsLeft = b - 1
	G = Fn1061(m, au<<2)
	a = m.M
	b = m.StepsLeft
	if G == bd {
		bm = a3
		goto as
	}
	H = a3
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = l + H
	cq = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(H+G))) = cq
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = av + bh<<2
	bj = H + 4
	if uint32(l+bj) < uint32(bi) {
		H = bj
		goto au
	}
	if bh == 0 {
		goto av
	}
	aw = av
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(aw)))
	if I == 0 {
		goto o
	}
	bk = 1
	cr = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(I))), base.Ui32(bk)))
	if cr != bk {
		goto o
	}
	cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
o:
	bl = aw + 4
	if uint32(bl) < uint32(bi) {
		aw = bl
		goto aw
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = ct
	ay = au
	az = G
	goto j
ax:
	m.StepsLeft = b - 1
	bc = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if bc != 0 {
		ax = l
		ay = 1
		az = bc
		goto j
	}
	J = 0
	goto i
ao:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D == 0 {
		goto ax
	}
	if uint32(D) < 268435456 {
		goto at
	}
	J = 0
	goto i
av:
	ax = av
	ay = au
	az = G
	goto j
ay:
	n = bw
	goto a
p:
	m.G0 = f + 16
	goto ay
q:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, cI)
	a = m.M
	b = m.StepsLeft
	bw = 0
	goto p
az:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
am:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if cD == 0 {
		goto aB
	}
	aD = l0 + 4
	L = cz
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bp = Fn2400(m, aD, aB-L, f)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if bq != 0 {
		goto aD
	}
aE:
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	br = cE + L
	if uint32(br) < uint32(aB) {
		L = br
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if cF == 0 {
		goto aA
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if cG == 0 {
		goto az
	}
	bs = 4
	N = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bt = Fn2400(m, aD, bs-N, f+12)
	a = m.M
	b = m.StepsLeft
	if bt != 0 {
		goto aG
	}
	goto q
aD:
	base.MemoryCopy(m, bp, d+L, bq)
	goto aE
aG:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bu != 0 {
		goto aH
	}
aI:
	cH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bv = cH + N
	if uint32(bv) < uint32(bs) {
		N = bv
		goto aF
	}
	bw = 1
	goto p
aH:
	base.MemoryCopy(m, bt, f+N, bu)
	goto aI
G:
	aE = k + 8
	goto H
I:
	by = 0
	cK = m.G0
	g = cK - 16
	m.G0 = g
	if h == by {
		goto aJ
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cL != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	n = Q
	goto a
e:
	m.G0 = g + 16
	goto aL
aJ:
	Q = 1
	goto e
r:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, cR)
	a = m.M
	b = m.StepsLeft
	Q = 0
	goto e
aM:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if cM == 0 {
		goto aO
	}
	aF = l0 + 4
	O = by
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bz = Fn2400(m, aF, h-O, g)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if bA != 0 {
		goto aQ
	}
aR:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	bB = cN + O
	if uint32(bB) < uint32(h) {
		O = bB
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cO == 0 {
		goto aN
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if cP == 0 {
		goto aM
	}
	bC = 1
	bD = 0
	aG = (bD - h) & 7
	if aG == bD {
		Q = bC
		goto e
	}
	P = 0
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bE = Fn2400(m, aF, aG-P, g+12)
	a = m.M
	b = m.StepsLeft
	if bE != 0 {
		goto aT
	}
	goto r
aQ:
	base.MemoryCopy(m, bz, aE+O, bA)
	goto aR
aT:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bF != 0 {
		goto aU
	}
aV:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bG = cQ + P
	if uint32(bG) < uint32(aG) {
		P = bG
		goto aS
	}
	Q = bC
	goto e
aU:
	base.MemoryCopy(m, bE, g+P, bF)
	goto aV
J:
	n = 1
	goto a
aW:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, dj)
	a = m.M
	b = m.StepsLeft
	goto b
h:
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, di)
	a = m.M
	b = m.StepsLeft
	goto b
aX:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto h
aY:
	bQ = aJ - s
	if uint32(bQ) < uint32(S) {
		goto aZ
	}
	ad = S
a0:
	*(*int32)(unsafe.Add(a, uint32(bH))) = ad + s
	bR = *(*int32)(unsafe.Add(a, uint32(aI-12)))
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c4 + ad
	if bR == 0 {
		goto h
	}
	ae = ad
	bS = bR + s
	goto S
M:
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = cW + T*12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI-4)))
	bH = aI - 8
	s = *(*int32)(unsafe.Add(a, uint32(bH)))
	if uint32(aJ) < uint32(s) {
		goto A
	}
	if s != aJ {
		goto aY
	}
	goto N
O:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == l0+20 {
		W = 2
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if V == 0 {
		W = 1
		goto s
	}
	if 89478485 < uint32(V) {
		goto a1
	}
	aK = 1
	bI = V * 24
	W = V<<(uint(aK)%32) | base.B2i32(11 < uint32(aK<<(uint(0-base.I32_clz(bI-aK))%32)-bI))
s:
	m.StepsLeft = b - 1
	t = Fn1061(m, W*12)
	a = m.M
	b = m.StepsLeft
	if l0+20 == j {
		goto a2
	}
	if t == 0 {
		goto a3
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bM != 0 {
		goto a4
	}
a5:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	ab = 1
k:
	if ab == 0 {
		goto aX
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bP = c0
	goto P
a1:
	ab = 0
	goto k
a2:
	if t == 0 {
		goto a6
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bJ == 0 {
		goto t
	}
	X = t
	Y = j
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cY
	dl = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(X))) = dl
	bK = 12
	bL = Y + bK
	if uint32(bL) < uint32(j+bJ*12) {
		X = X + bK
		Y = bL
		goto a7
	}
	goto t
a6:
	ab = 0
	goto k
a3:
	ab = 0
	goto k
a4:
	Z = j
	aa = t
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cZ
	dm = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = dm
	bN = 12
	bO = Z + bN
	if uint32(bO) < uint32(j+bM*12) {
		Z = bO
		aa = aa + bN
		goto a8
	}
	goto a5
Q:
	ac = r
	goto R
aZ:
	ad = bQ
	goto a0
T:
	base.MemoryCopy(m, bS, R+d, ae)
	goto U
a9:
	n = bV
	goto a
f:
	if w == 0 {
		goto aW
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b2 != 0 {
		goto ba
	}
bb:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b3 = dh + af
	if uint32(b3) < uint32(aM) {
		af = b3
		goto V
	}
	goto a9
bc:
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	w = 0
	goto f
bd:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
be:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
W:
	u = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if u == 0 {
		goto be
	}
	bY = l0 + 8
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah == 0 {
		goto u
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bY)))
	aN = c8 + ah*12
	aO = *(*int32)(unsafe.Add(a, uint32(aN-4)))
	bZ = aN - 8
	v = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if uint32(aO) < uint32(v) {
		goto bd
	}
	if v == aO {
		goto u
	}
	b0 = aO - v
	if uint32(b0) < uint32(ag) {
		goto bf
	}
	ai = ag
bg:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ai + v
	c9 = *(*int32)(unsafe.Add(a, uint32(aN-12)))
	da = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = da + ai
	*(*int32)(unsafe.Add(a, uint32(bX))) = ai
	w = c9 + v
	goto f
u:
	m.StepsLeft = b - 1
	aj = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto bh
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if db == ah {
		goto bi
	}
	b1 = ah
bj:
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = de + b1*12
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = u
	if uint32(u) < uint32(ag) {
		goto bk
	}
	ak = ag
bl:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(aP))) = aj
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = df + 1
	dg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dg + ak
	*(*int32)(unsafe.Add(a, uint32(bX))) = ak
	w = aj
	goto f
bf:
	ai = b0
	goto bg
bh:
	w = 0
	goto f
bi:
	m.StepsLeft = b - 1
	dc = Fn2399(m, bY)
	a = m.M
	b = m.StepsLeft
	if dc == 0 {
		goto bc
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b1 = dd
	goto bj
bk:
	ak = u
	goto bl
ba:
	base.MemoryCopy(m, w, af+d, b2)
	goto bb
}
func Fn6192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var t, aH, b, aI, aJ, f, E, aK, F, aL, aM, aN, aO, G, aP, aQ int32
	var H, u, I, aR, aS, aT, aU, aV, c, J, K, L, i, aW, aX, N int32
	var aY, aZ, a0, a1, g, O, s, a2, a3, P, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, p, Q, R, S, v, bd, T, be, q, bf, bg, w, U int32
	var V, W, x, bh, X, Y, bi, bj, bk, bl, j, bm, bn, Z, aa, bo int32
	var ab, bp, bq, br, bs, ac, bt, bu, ad, y, ae, bv, bw, bx, by, bz int32
	var d, af, ag, k, bA, bB, ah, bC, bD, bE, bF, h, ai, bG, bH, aj int32
	var bI, bJ, bK, ak, bL, bM, bN, bO, bP, bQ, r, al, am, an, z, bR int32
	var ao, bS, l, ap, bT, bU, bV, bW, n, bX, bY, aq, bZ, b0, A, B int32
	var b1, b2, C, b3, ar, as, at, b4, D, b5, b6, au, av, b7, aw, b8 int32
	var b9, ca, cb, cc, cd, ax, ay, ce, o int32
	var az, aA, aB, aC, aD, aE, aF, aG, cf int64
	t = 0
	aH = m.G0
	b = aH - 32
	m.G0 = b
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	f = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(uint32(f) < 25493792)|base.B2i32(25494656 <= uint32(f)) == t {
		goto i
	}
	Z = 0
	if base.B2i32(base.B2i32(f == 25358440)|base.B2i32(f == 25358528) == Z)&base.B2i32(f != 25358416) == Z {
		goto j
	}
	aq = 0
	if base.B2i32(base.B2i32(f == 25454080)|base.B2i32(f == 25454032) == aq)&base.B2i32(f != 25454056) == aq {
		goto k
	}
	if base.B2i32(f != 25489056)&base.B2i32(f != 25489032) != 0 {
		o = t
		goto c
	}
	au = l1 + 16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if b7 != 0 {
		goto l
	}
	aw = 24
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = av + aw
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ca == 25489056 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ax = cd
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ax
	ay = 1
	if l4 == 0 {
		o = ay
		goto c
	}
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(ce)
	o = ay
c:
	m.G0 = b + 32
	m.StepsLeft = e
	return o
p:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	E = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL-16))))
	if aM&F == 0 {
		goto q
	}
	c = l1
r:
	J = 0
	aA = *(*int64)(unsafe.Add(a, uint32(c+40)))
	if aA&-4294967296 != -523986010112 {
		goto s
	}
	K = J
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	L = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if L != 0 {
		q = L
		goto g
	}
	i = 0
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW-16))))
	if aX&8 != 0 {
		g = i
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if aB&-4294967296 == -515396075520 {
		g = i
		goto a
	}
	N = base.I32_wrap_i64(aB)
	if N == 0 {
		g = i
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(N+40)))
	if base.B2i32(aC&8 == 0) == 0 {
		goto u
	}
	if aC&16 == 0 {
		g = i
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aY != 0 {
		g = i
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if aZ != 0 {
		g = i
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if a0 != 0 {
		g = 1
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	g = base.B2i32(a1 != 0)
a:
	O = g
v:
	if O != 0 {
		X = J
		goto w
	}
	s = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2-16))))
	if a3&8 == s {
		q = s
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a4 = *(*int32)(unsafe.Add(a, uint32(P)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 != 25489056 {
		q = s
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if a7 == 0 {
		q = s
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(P+16)))
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8)+8))))
	ba = *(*int32)(unsafe.Add(a, uint32(c+32)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	p = *(*int32)(unsafe.Add(a, uint32(bc)))
	if base.B2i32(uint32(p) < 25493792)|base.B2i32(25494656 <= uint32(p)) != 0 {
		goto x
	}
	Q = 25494368
	if uint32(p) < uint32(Q) {
		goto y
	}
	R = Q
z:
	if uint32(p) < 25494080 {
		goto A
	}
	S = R
B:
	v = base.I32_div_s(p-S, int32(24))
	if base.B2i32(14 < uint32(v))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(v)%32))&1 == 0) != 0 {
		goto C
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[34])))
	T = bd
D:
	be = base.I32_div_u_s(a9-ba, T)
	q = be
g:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	w = *(*int32)(unsafe.Add(a, uint32(bg)))
	U = 25494368
	if uint32(w) < uint32(U) {
		goto E
	}
	V = U
F:
	if uint32(w) < 25494080 {
		goto G
	}
	W = V
H:
	x = base.I32_div_s(w-W, int32(24))
	if base.B2i32(14 < uint32(x))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(x)%32))&1 == 0) != 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[44])))
	X = bh * q
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = X
	if l4 == 0 {
		goto I
	}
	Y = 1
	bi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj-16))))
	bl = int32(uint32(bk)>>3) & Y
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bl)
	j = Y
d:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	o = j
	goto c
q:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	G = *(*int32)(unsafe.Add(a, uint32(aO)))
	if base.B2i32(uint32(G) < 25493792)|base.B2i32(25494656 <= uint32(G)) == 0 {
		goto J
	}
	H = l1
K:
	u = 0
	az = *(*int64)(unsafe.Add(a, uint32(H+16)))
	if az&-4294967296 == -515396075520 {
		j = u
		goto d
	}
	I = base.I32_wrap_i64(az)
	if I == 0 {
		j = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	m.StepsLeft = e - 1
	aS = Fn5306(m, l0, b+28)
	a = m.M
	e = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	if aS == 0 {
		j = u
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = aV
	goto r
J:
	m.StepsLeft = e - 1
	aP = Fn6050(m, l0, b+16)
	a = m.M
	e = m.StepsLeft
	if aP != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
		H = aQ
		goto K
	}
	j = 0
	goto d
s:
	K = base.I32_wrap_i64(aA)
	goto t
u:
	O = 1
	goto v
C:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
x:
	T = 1
	goto D
y:
	R = 25494080
	goto z
A:
	S = 25493792
	goto B
E:
	V = 25494080
	goto F
G:
	W = 25493792
	goto H
I:
	j = 1
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	aa = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + ab
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp-16))))
	if bq&ab == 0 {
		goto L
	}
	d = l1
M:
	aE = *(*int64)(unsafe.Add(a, uint32(d+40)))
	if aE&-4294967296 != -523986010112 {
		goto N
	}
	af = 0
O:
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if ag != 0 {
		l = ag
		goto e
	}
	k = 0
	bA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA-16))))
	if bB&8 != 0 {
		h = k
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if aF&-4294967296 == -515396075520 {
		h = k
		goto b
	}
	ah = base.I32_wrap_i64(aF)
	if ah == 0 {
		h = k
		goto b
	}
	aG = *(*int64)(unsafe.Add(a, uint32(ah+40)))
	if base.B2i32(aG&8 == 0) == 0 {
		goto P
	}
	if aG&16 == 0 {
		h = k
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if bC != 0 {
		h = k
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bD != 0 {
		h = k
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if bE != 0 {
		h = 1
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	h = base.B2i32(bF != 0)
b:
	ai = h
Q:
	if ai != 0 {
		goto R
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG-16))))
	if bH&8 == 0 {
		goto S
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bI = *(*int32)(unsafe.Add(a, uint32(aj)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bK != 25489056 {
		goto T
	}
	ak = 0
	bL = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bL == ak {
		l = ak
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bM)+8))))
	bO = *(*int32)(unsafe.Add(a, uint32(d+32)))
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	r = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto U
	}
	al = 25494368
	if uint32(r) < uint32(al) {
		goto V
	}
	am = al
W:
	if uint32(r) < 25494080 {
		goto X
	}
	an = am
Y:
	z = base.I32_div_s(r-an, int32(24))
	if base.B2i32(14 < uint32(z))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(z)%32))&1 == 0) != 0 {
		goto Z
	}
	bR = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[34])))
	ao = bR
aa:
	bS = base.I32_div_u_s(bN-bO, ao)
	l = bS
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	if l4 == 0 {
		goto ab
	}
	ap = 1
	bT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU-16))))
	bW = int32(uint32(bV)>>3) & ap
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bW)
	n = ap
f:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	o = n
	goto c
L:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ac = *(*int32)(unsafe.Add(a, uint32(bs)))
	if base.B2i32(uint32(ac) < 25493792)|base.B2i32(25494656 <= uint32(ac)) == 0 {
		goto ac
	}
	ad = l1
ad:
	y = 0
	aD = *(*int64)(unsafe.Add(a, uint32(ad+16)))
	if aD&-4294967296 == -515396075520 {
		n = y
		goto f
	}
	ae = base.I32_wrap_i64(aD)
	if ae == 0 {
		n = y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bv
	m.StepsLeft = e - 1
	bw = Fn5306(m, l0, b+28)
	a = m.M
	e = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	by = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	if bw == 0 {
		n = y
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = bz
	goto M
ac:
	m.StepsLeft = e - 1
	bt = Fn6050(m, l0, b+16)
	a = m.M
	e = m.StepsLeft
	if bt != 0 {
		bu = *(*int32)(unsafe.Add(a, uint32(b)+16))
		ad = bu
		goto ad
	}
	n = 0
	goto f
N:
	af = base.I32_wrap_i64(aE)
	goto O
P:
	ai = 1
	goto Q
R:
	l = 0
	goto e
S:
	l = 0
	goto e
T:
	l = 0
	goto e
Z:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ao = 1
	goto aa
V:
	am = 25494080
	goto W
X:
	an = 25493792
	goto Y
ab:
	n = 1
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bZ
	m.StepsLeft = e - 1
	b0 = Fn5306(m, l0, b+28)
	a = m.M
	e = m.StepsLeft
	if b0 == 0 {
		D = t
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	B = *(*int32)(unsafe.Add(a, uint32(A+16)))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	C = *(*int32)(unsafe.Add(a, uint32(b2)))
	if base.B2i32(C == 25454080)|base.B2i32(C == 25454032)|base.B2i32(C == 25454056) != 0 {
		goto ae
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if b3 != 0 {
		goto af
	}
	ar = 24
ag:
	as = B + ar
ah:
	*(*int32)(unsafe.Add(a, uint32(l2))) = as
	cf = *(*int64)(unsafe.Add(a, uint32(A+24)))
	*(*uint32)(unsafe.Add(a, uint32(l3))) = uint32(cf)
	at = 1
	if l4 == 0 {
		D = at
		goto h
	}
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(b4)
	D = at
h:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	o = D
	goto c
ae:
	as = B
	goto ah
af:
	ar = 96
	goto ag
l:
	aw = 96
	goto m
n:
	cb = *(*int32)(unsafe.Add(a, uint32(au)))
	cc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cb)+8))))
	ax = cc
	goto o
}
func Fn6508(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b8, l, b9, B, aq, t, j, ca, cb, cc, cd, ar, as, ce, at, au int32
	var I, k, cf, cg, J, ch, ci, cj, av, aw, ck, K, cl, cm, cn, ax int32
	var C, co, ay, L, az, N, aA, O, aB, cp, aC, aD, aE, aF, f, cq int32
	var n, cr, cs, ct, cu, cv, cw, cx, aG, cy, cz, cA, cB, cC, P, cD int32
	var cE, aH, aI, c, g, aJ, o, aK, aL, aM, aN, aO, aP, aQ, aR, u int32
	var Q, aS, aT, aU, cF, aV, aW, v, e, aX, aY, aZ, a0, R, a1, S int32
	var a2, T, a3, a4, a5, U, a6, a7, a8, V, a9, W, X, ba, cG, bb int32
	var p, Y, bc, w, cH, cI, h, cJ, x, bd, Z, be, D, bf, bg, bh int32
	var bi, aa, bj, bk, bl, cK, bm, bn, bo, bp, bq, ab, ac, ad, br, cL int32
	var bs, bt, bu, ae, af, bv, cM, cN, bw, bx, cO, cP, E, cQ, r, s int32
	var by, cR, bz, F, bA, cS, ag, bB, cT, bC, bD, bE, cU, ah, bF, cV int32
	var bG, bH, cW, cX, cY, cZ, c0, c1, c2, c3, q, y, c4, c5, bI, c6 int32
	var c7, c8, bJ, c9, da, db, dc, dd, de, df, bK, z, dg, dh, i, di int32
	var A, bL, ai, bM, G, bN, bO, bP, bQ, aj, bR, bS, bT, dj, bU, bV int32
	var bW, bX, bY, ak, al, am, bZ, dk, b0, b1, b2, an, ao, b3, dl, dm int32
	var b4, b5, dn, do, H, dp, b6, dq, dr int32
	var b7, d, ap, ds, dt int64
	_, _, _, _, _, _, _, _, _ = ca, cb, cc, co, cy, cD, cQ, dp, dr
	b8 = m.G0
	l = b8 - 16
	m.G0 = l
	if 1073741824 < uint32(l1) {
		goto d
	}
	b7 = base.I64_extend_i32_u(l1) * 28
	if base.I32_wrap_i64(int64(uint64(b7)>>32)) != 0 {
		goto d
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = base.I32_wrap_i64(b7)
	m.StepsLeft = b - 1
	t = Fn1061(m, aq)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	ca = 48
	cb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	cc = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j)+48)), base.Ui32(aq)))
	cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if uint32(cd) < uint32(ar) {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	ce = *(*int32)(unsafe.Add(a, uint32(as)+968))
	if ce != 0 {
		goto c
	}
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	au = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if au == -1 {
		goto m
	}
	I = au
n:
	if uint32(at) < uint32(I) {
		goto c
	}
	k = as + 832
	cf = 5
	cg = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(cg+172)))
	ch = *(*int32)(unsafe.Add(a, uint32(J)+112))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+968))
	if ci != 0 {
		goto c
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	av = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+2349)) = uint16(av)
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2348)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(k)+2351)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(k)+2340)) = base.I64_extend_i32_u(at) | base.I64_extend_i32_u(I)<<32
	if cj == aw {
		goto o
	}
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2316)) = uint8(cA)
	cB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+3196))))
	if cB != 99 {
		goto c
	}
p:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+3196)), uint32(cf))
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	P = *(*int32)(unsafe.Add(a, uint32(cC)+68))
	cD = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(P)+1260)), base.Ui32(int32(2))))
	cE = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P)+1276)), uint32(cE))
	m.StepsLeft = b - 1
	Fn7353(m, P)
	a = m.M
	b = m.StepsLeft
c:
	if l1 == 0 {
		goto g
	}
	aH = l1 & 7
	aI = t + l1<<2
	if uint32(l1) < 8 {
		goto q
	}
	c = aI
	g = t
	aJ = l1 & 2147483640
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(g+4))) = o
	*(*int64)(unsafe.Add(a, uint32(c+40))) = d
	aK = 32
	*(*int64)(unsafe.Add(a, uint32(c+aK))) = d
	aL = 24
	*(*int64)(unsafe.Add(a, uint32(c+aL))) = d
	aM = 8
	*(*int32)(unsafe.Add(a, uint32(g+aM))) = o
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = d
	*(*int64)(unsafe.Add(a, uint32(c+56))) = d
	*(*int64)(unsafe.Add(a, uint32(c+48))) = d
	*(*int32)(unsafe.Add(a, uint32(g+12))) = o
	*(*int64)(unsafe.Add(a, uint32(c+88))) = d
	*(*int64)(unsafe.Add(a, uint32(c+80))) = d
	*(*int64)(unsafe.Add(a, uint32(c+72))) = d
	*(*int32)(unsafe.Add(a, uint32(g+16))) = o
	*(*int64)(unsafe.Add(a, uint32(c+112))) = d
	*(*int64)(unsafe.Add(a, uint32(c+104))) = d
	*(*int64)(unsafe.Add(a, uint32(c+96))) = d
	*(*int32)(unsafe.Add(a, uint32(g+20))) = o
	*(*int64)(unsafe.Add(a, uint32(c+136))) = d
	*(*int64)(unsafe.Add(a, uint32(c+128))) = d
	*(*int64)(unsafe.Add(a, uint32(c+120))) = d
	*(*int32)(unsafe.Add(a, uint32(g+aL))) = o
	*(*int64)(unsafe.Add(a, uint32(c+160))) = d
	*(*int64)(unsafe.Add(a, uint32(c+152))) = d
	*(*int64)(unsafe.Add(a, uint32(c+144))) = d
	*(*int32)(unsafe.Add(a, uint32(g+28))) = o
	*(*int64)(unsafe.Add(a, uint32(c+184))) = d
	*(*int64)(unsafe.Add(a, uint32(c+176))) = d
	*(*int64)(unsafe.Add(a, uint32(c+168))) = d
	aN = g + aK
	aO = c + 192
	aP = aJ - aM
	if aP != 0 {
		c = aO
		g = aN
		aJ = aP
		goto r
	}
	if aH == 0 {
		goto g
	}
	aQ = aO
	aR = aN
s:
	u = aQ
	Q = aR
	aS = aH
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(u))) = ap
	aT = aS - 1
	if aT != 0 {
		u = u + 24
		Q = Q + 4
		aS = aT
		goto t
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	if uint32(l1) < 2 {
		goto u
	}
	aU = base.I32_clz(l1 - 1)
v:
	ds = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(aU) | ds&-256 + 256
	if B == 0 {
		goto d
	}
	cF = m.G1
	aV = 32 - b9
	aW = int32(1) << (uint(aV) % 32)
	v = B
	e = B + aW<<2
	aX = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aY) < 2 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	a0 = 32 - aZ
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a1 = aY & -2
	S = int32(uint32(a1) >> (uint(aZ) % 32))
	a2 = 2
	T = R + S<<(uint(a2)%32)
	a3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(a3) < uint32(a2) {
		goto x
	}
	a5 = -1
	U = 1
	a6 = T
	a7 = S
	a8 = a3
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 | V
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = (U + a7) & int32(int64(a5<<(uint(a0)%32))^int64(a5))
	X = a9 + W<<2
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(V) < uint32(ba) {
		U = U + V
		a6 = X
		a7 = W
		a8 = ba
		goto y
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bb = X
	p = a9 + int32(1)<<(uint(32-cG)%32)<<2 + W*24
z:
	*(*int32)(unsafe.Add(a, uint32(bb))) = a1
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	if Y != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
h:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c2
	dt = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = dt
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(c3) < 2 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q == 0 {
		goto e
	}
	y = q & -1048576
	c4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c4 == 0 {
		goto B
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(q-8)))
	bI = c5 & -4
C:
	c6 = *(*int32)(unsafe.Add(a, uint32(bI)))
	c7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c6)+8))))
	if c7 == 0 {
		goto e
	}
	c8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(c8)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+32))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+16)))
	if c9 == 1 {
		goto D
	}
E:
	dd = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	df = *(*int32)(unsafe.Add(a, uint32(de<<2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	Fn3508(m, dd, q, df)
	a = m.M
	b = m.StepsLeft
e:
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if bK == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(bK&-1048576)))
	if z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if dg != 1 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(z)+156))
	if e == dh {
		goto F
	}
	i = z + 128
	di = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if di == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bL = -2
	ai = *(*int32)(unsafe.Add(a, uint32(l+12)))
	bM = ai * -480352335
	if uint32(bM) <= 1 {
		goto G
	}
	G = bM & bL
H:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bO = int32(uint32(G) >> (uint(bN) % 32))
	bP = bO << 2
	bQ = A + bP
	aj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if aj == 0 {
		goto a
	}
	bR = 32 - bN
	if A != 0 {
		goto I
	}
	bS = 0
J:
	bT = A + bS<<2
	if G == aj&-2 {
		goto K
	}
L:
	bU = -1
	bV = int32(int64(bU<<(uint(bR)%32)) ^ int64(bU))
	bW = bV & (bO + 1)
	bX = A + bW<<2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if bY == 0 {
		goto a
	}
	ak = 2
	al = bY
	am = bW
	bZ = bX
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == al&-2 {
		goto N
	}
O:
	b0 = (ak + am) & bV
	b1 = A + b0<<2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b2 != 0 {
		ak = ak + 1
		al = b2
		am = b0
		bZ = b1
		goto M
	}
a:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	b6 = aX + 1
	if b6 != aW {
		v = v + 4
		e = e + 24
		aX = b6
		goto w
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	dr = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dq)+48)), base.Ui32(int32(28)<<(uint(aV)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = l + 16
	m.StepsLeft = b
	return
m:
	I = ar
	goto n
o:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(ck)+68))
	if K != J {
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(J)+112))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+968))
	if cm&-2 == 2 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(K)+112))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(cn)+3668)) = uint8(ax)
	C = *(*int32)(unsafe.Add(a, uint32(K)+112))
	co = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(C)+4020)), base.Ui32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(C)+944))
	if ay == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(C)+940))
	az = ay << 2
	N = az - 4
	aA = 28
	if N&aA != aA {
		goto P
	}
	aF = L
Q:
	if uint32(N) < 28 {
		goto j
	}
	f = aF
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(cq)+2316)) = uint8(n)
	cr = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*uint8)(unsafe.Add(a, uint32(cr)+2316)) = uint8(n)
	cs = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*uint8)(unsafe.Add(a, uint32(cs)+2316)) = uint8(n)
	ct = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*uint8)(unsafe.Add(a, uint32(ct)+2316)) = uint8(n)
	cu = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*uint8)(unsafe.Add(a, uint32(cu)+2316)) = uint8(n)
	cv = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*uint8)(unsafe.Add(a, uint32(cv)+2316)) = uint8(n)
	cw = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*uint8)(unsafe.Add(a, uint32(cw)+2316)) = uint8(n)
	cx = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*uint8)(unsafe.Add(a, uint32(cx)+2316)) = uint8(n)
	aG = f + 32
	if aG != L+az {
		f = aG
		goto R
	}
j:
	cy = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(C)+4020)), base.Ui32(int32(1))))
	cz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+3196))))
	if cz == 99 {
		goto p
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
P:
	O = L
	aB = 0 - (int32(uint32(N)>>2)+1)&7
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(O)))
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(cp)+2316)) = uint8(aC)
	aD = O + 4
	aE = aB + aC
	if aE != 0 {
		O = aD
		aB = aE
		goto S
	}
	aF = aD
	goto Q
q:
	aQ = aI
	aR = t
	goto s
u:
	aU = 32
	goto v
x:
	if R != 0 {
		goto T
	}
	a4 = 0
U:
	bb = T
	p = R + a4<<2 + S*24
	goto z
T:
	a4 = int32(1) << (uint(a0) % 32)
	goto U
A:
	bc = Y & -1048576
	w = *(*int32)(unsafe.Add(a, uint32(bc)))
	if w == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+273)))
	if cH != 1 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(w)+156))
	if e == cI {
		goto V
	}
	h = w + 128
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cJ == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bd = -2
	Z = *(*int32)(unsafe.Add(a, uint32(l+4)))
	be = Z * -480352335
	if uint32(be) <= 1 {
		goto W
	}
	D = be & bd
X:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bg = int32(uint32(D) >> (uint(bf) % 32))
	bh = bg << 2
	bi = x + bh
	aa = *(*int32)(unsafe.Add(a, uint32(bi)))
	if aa == 0 {
		goto b
	}
	bj = 32 - bf
	if x != 0 {
		goto Y
	}
	bk = 0
Z:
	bl = x + bk<<2
	if D == aa&-2 {
		goto aa
	}
ab:
	bm = -1
	bn = int32(int64(bm<<(uint(bj)%32)) ^ int64(bm))
	bo = bn & (bg + 1)
	bp = x + bo<<2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bq == 0 {
		goto b
	}
	ab = 2
	ac = bq
	ad = bo
	br = bp
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == ac&-2 {
		goto ad
	}
ae:
	bs = (ab + ad) & bn
	bt = x + bs<<2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if bu != 0 {
		ab = ab + 1
		ac = bu
		ad = bs
		br = bt
		goto ac
	}
b:
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	r = *(*int32)(unsafe.Add(a, uint32(bc)))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	s = r + 128
	by = l + 8
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if cR != 1 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	F = *(*int32)(unsafe.Add(a, uint32(r)+256))
	bA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bA != 0 {
		goto af
	}
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(F)+84))
	if bE != 0 {
		goto ah
	}
ai:
	cW = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if cW != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if uint32(cZ) < uint32(c0) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, r, 20)
	a = m.M
	b = m.StepsLeft
f:
	goto h
V:
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = 0
	goto b
W:
	D = bd
	goto X
Y:
	bk = int32(1) << (uint(bj) % 32)
	goto Z
k:
	if uint32(ae) < 2 {
		goto b
	}
	if ae&1 != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
am:
	cN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bw = 1
	bx = cN - bw
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bx
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cP != 0 {
		goto an
	}
	E = 0
ao:
	if base.B2i32(uint32(E) < 5)|base.B2i32(uint32(int32(uint32(E)>>2)) < uint32(bx)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	cQ = Fn1135(m, h, int32(uint32(E)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
aa:
	cK = *(*int32)(unsafe.Add(a, uint32(bh+bl)))
	if cK == Z {
		ae = aa
		af = bi
		goto k
	}
	goto ab
ad:
	cL = *(*int32)(unsafe.Add(a, uint32(bl+ad<<2)))
	if cL == Z {
		ae = ac
		af = br
		goto k
	}
	goto ae
al:
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(af))) = bv
	cM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cM + bv
	goto am
an:
	E = bw << (uint(32-cO) % 32)
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ag = cS
	bB = bA << 2
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(bz-cT) <= 1048575 {
		goto f
	}
	bC = 4
	bD = bB - bC
	if bD != 0 {
		ag = ag + bC
		bB = bD
		goto aq
	}
	goto ag
ah:
	cU = *(*int32)(unsafe.Add(a, uint32(F)+80))
	ah = cU
	bF = bE << 2
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(bz-cV) <= 1048575 {
		goto f
	}
	bG = 4
	bH = bF - bG
	if bH != 0 {
		ah = ah + bG
		bF = bH
		goto ar
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	cX = Fn1535(m, s, r+156)
	a = m.M
	b = m.StepsLeft
	if cX == 0 {
		goto ap
	}
	goto ak
B:
	bI = y + 32
	goto C
D:
	da = *(*int32)(unsafe.Add(a, uint32(y)+4))
	db = *(*int32)(unsafe.Add(a, uint32(da)+68))
	dc = *(*int32)(unsafe.Add(a, uint32(cF+172)))
	if db != dc {
		goto e
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = 0
	goto a
G:
	G = bL
	goto H
I:
	bS = int32(1) << (uint(bR) % 32)
	goto J
l:
	if uint32(an) < 2 {
		goto a
	}
	if an&1 != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
at:
	dm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b4 = 1
	b5 = dm - b4
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b5
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	do = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if do != 0 {
		goto au
	}
	H = 0
av:
	if base.B2i32(uint32(H) < 5)|base.B2i32(uint32(int32(uint32(H)>>2)) < uint32(b5)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dp = Fn1135(m, i, int32(uint32(H)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
K:
	dj = *(*int32)(unsafe.Add(a, uint32(bP+bT)))
	if dj == ai {
		an = aj
		ao = bQ
		goto l
	}
	goto L
N:
	dk = *(*int32)(unsafe.Add(a, uint32(bT+am<<2)))
	if dk == ai {
		an = al
		ao = bZ
		goto l
	}
	goto O
as:
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b3
	dl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dl + b3
	goto at
au:
	H = b4 << (uint(32-dn) % 32)
	goto av
}
func Fn6647(m *base.Module, l0 int32, l1 int32) {
	var am uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cg, ch, an, aM, ci, cj, ck, ao, aN, cl, cm, cn, aO, co, aP, cp int32
	var cq, v, aQ, w, o, B, cr, cs, ct, cu, cv, aR, aS, cw, cx, cy int32
	var aT, cz, cA, cB, cC, aU, cD, aV, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, n, aW, p, aX, aY, cP, aZ, cQ, C, a0, cR, a1, cS int32
	var ap, a2, D, a3, x, c, aq, ar, cT, a4, as, cU, cV, cW, E, F int32
	var a5, G, at, H, I, cX, cY, J, K, cZ, c0, a6, a7, a8, g, au int32
	var c1, av, a9, ba, c2, c3, bb, bc, c4, bd, be, bf, bg, bh, c5, bi int32
	var L, c6, c7, c8, aw, c9, N, bj, da, db, dc, dd, bk, bl, bm, bn int32
	var bo, de, bp, q, bq, ax, br, O, df, e, bs, dg, dh, di, dj, dk int32
	var bt, dl, bu, bv, dm, dn, bw, do, ay, r, P, dp, bx, dq, dr, Q int32
	var k, by, R, S, az, ds, dt, du, bz, dv, dw, dx, dy, bA, dz, bB int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, s, bC, bD, bE, dL int32
	var bF, dM, T, bG, dN, bH, dO, aA, bI, aB, bJ, y, U, bK, dP, dQ int32
	var dR, dS, bL, bM, bN, bO, bP, dT, bQ, V, bR, dU, dV, dW, t, z int32
	var bS, bT, dX, dY, bU, bV, dZ, W, bW, d0, bX, d1, aC, bY, u, X int32
	var d, aD, Y, d2, bZ, b0, aE, d3, d4, d5, Z, aa, b1, ab, aF, ac int32
	var ad, d6, d7, ae, af, d8, d9, b2, b3, b4, h, ag, aG, ea, eb, ec int32
	var ed, ee, f, i, ef, b5, eg, j, eh, aH, ei, ej, ek, aI, b6, el int32
	var b7, em, en, eo, b8, ep, ah, ai, aJ, b9, ca, A, cb, aK, eq, cc int32
	var cd, aj, er, ce, es, et, eu, ak, ev, ew, l, aL, ex, cf, ey, al int32
	var ez int32
	_, _, _, _, _, _, _, _, _, _, _ = cE, c8, df, dh, di, dj, dk, dl, dm, dA, dW
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ch) <= uint32(cg) {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if an == l0+300 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(aM) <= uint32(ci) {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aM == cj {
		goto e
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if ck != 0 {
		goto e
	}
	i = an
x:
	ef = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = b5
	eg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(i))) = i
	j = i - 4
p:
	if j == 0 {
		goto o
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	aH = eh + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = aH
	if aH == 0 {
		goto d
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(ei+aH<<2-4))) = j
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	m.StepsLeft = b - 1
	aI = m.T0[ek].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	if 15 <= uint32(aI) {
		goto y
	}
	b6 = l0 + aI<<2
	el = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = el + b7
	em = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = em + b7
	en = *(*int32)(unsafe.Add(a, uint32(j)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+20))
	m.StepsLeft = b - 1
	m.T0[eo].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b8 == ep {
		goto z
	}
	ce = b8
A:
	es = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(es+ce<<2))) = j
	et = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = et + 1
o:
	m.StepsLeft = b
	return
d:
	cf = 0
	ey = m.G0
	al = ey - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(al))) = cf
	m.StepsLeft = b - 1
	ez = Fn10873(m, 8584077, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = ez
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ew = m.G0
	l = ew - 1056
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 8490366
	aL = l + 32
	m.StepsLeft = b - 1
	Fn3720(m, aL, 8452071, l+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	ex = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn973(m, ex, 8631474, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = aL
	base.Wasm_trap_unreachable()
	for {
	}
y:
	eu = m.G0
	ak = eu - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI
	m.StepsLeft = b - 1
	ev = Fn10873(m, 8584077, ak)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = ev
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ao == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(aN) <= uint32(cl) {
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aN == cm {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(cn+ao<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ao - 1
	if aO != 0 {
		f = aO
		goto a
	}
j:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if co == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(aP) <= uint32(cp) {
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aP == cq {
		goto k
	}
	v = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if aQ == v {
		D = v
		goto q
	}
	w = aQ
	o = v
	B = v
C:
	am++
	if am&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+B)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+28))
	cu = 0
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ct)))))
	if cv == cu {
		n = w
		goto r
	}
	if uint32(w) <= uint32(o) {
		goto D
	}
E:
	n = o
r:
	aW = o + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(aW) < uint32(p) {
		w = n
		o = aW
		B = B + 4
		goto C
	}
	if n == p {
		D = v
		goto q
	}
	if uint32(p) <= uint32(n) {
		goto F
	}
	aX = 2
	aY = n << (uint(aX) % 32)
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aZ = aY + cP
	cQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if uint32(aY+4) < uint32(p<<(uint(aX)%32)) {
		goto G
	}
	a2 = p
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = a2 - 1
	D = cQ
q:
	if D != 0 {
		f = D
		goto a
	}
k:
	x = 0
	c = l0 + 160
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aq == 0 {
		g = x
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(ar) <= 1 {
		goto I
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 20 < uint32(cT) {
		g = x
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a4) < uint32(ar) {
		goto J
	}
	as = ar
K:
	if as == 0 {
		g = x
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0+8)+16))
	if uint32(as) <= uint32(cU) {
		g = x
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cV == cW {
		g = x
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E+aq<<2-4)))
	a5 = aq - 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a5
	if a5 != 0 {
		g = F
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G == 0 {
		g = F
		goto b
	}
	at = 4
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E != at {
		goto L
	}
	if H == 4 {
		I = at
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
M:
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	I = H
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	cX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cX
	if G == 1 {
		g = F
		goto b
	}
	J = I
	K = I + G<<2 - 4
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(J)))
	c0 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = c0
	*(*int32)(unsafe.Add(a, uint32(K))) = cZ
	a6 = 4
	a7 = J + a6
	a8 = K - a6
	if uint32(a7) < uint32(a8) {
		J = a7
		K = a8
		goto N
	}
	g = F
b:
	if g != 0 {
		f = g
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if au == 0 {
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(av) < uint32(a9) {
		goto O
	}
	ba = a9
P:
	if uint32(ba) <= uint32(c1) {
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(av-c2) < 2 {
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	bb = *(*int32)(unsafe.Add(a, uint32(c3+au<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = au - 1
	if bb == 0 {
		goto f
	}
	j = bb + 32
	goto p
a:
	j = f
	goto p
Q:
	a3 = 0
	m.StepsLeft = b - 1
	Fn10874(m, a3, a3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn10874(m, n, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn10874(m, o, aR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(aR) <= uint32(o) {
		goto R
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	cw = *(*int32)(unsafe.Add(a, uint32(aS+w<<2)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(cy)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(aS+B)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(cC)+28))
	cD = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = -4
	cE = 124
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cD&aV)+124))))
	cG = *(*int32)(unsafe.Add(a, uint32(aU)+52))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	cJ = base.I32_div_u_s(cF, cI)
	cK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cz&aV)+124))))
	cL = *(*int32)(unsafe.Add(a, uint32(aT)+52))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	cO = base.I32_div_u_s(cK, cN)
	if uint32(cJ) <= uint32(cO) {
		n = w
		goto r
	}
	goto E
G:
	C = aZ + 4
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 4
	cR = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C-a0))) = cR
	a1 = C + a0
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(a1) < uint32(cS+ap<<2) {
		C = a1
		goto S
	}
	if ap == 0 {
		goto Q
	}
	a2 = ap
	goto H
I:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609046
	base.Wasm_trap_unreachable()
	for {
	}
J:
	as = a4
	goto K
T:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	goto M
L:
	if H != 4 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	I = at
	goto s
f:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if bc != 0 {
		goto U
	}
V:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if aw == l0+248 {
		goto t
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if c9 != 0 {
		goto t
	}
	i = aw
	goto x
O:
	ba = av
	goto P
U:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	bd = c4 + bc<<2 - 4
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if bg == bf {
		goto d
	}
	bh = bg - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = bh
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	bi = c5 + bh<<2
	L = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	if L != 0 {
		goto W
	}
X:
	if be != 0 {
		f = be
		goto a
	}
	goto V
W:
	c6 = *(*int32)(unsafe.Add(a, uint32(L)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	m.StepsLeft = b - 1
	c8 = m.T0[c7].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto X
t:
	N = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if bj == N {
		r = N
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if da != 0 {
		r = N
		goto g
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if db == dc {
		r = N
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	bk = dd + bj<<2 - 4
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if bn == bm {
		goto d
	}
	bo = bn - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = bo
	de = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	bp = de + bo<<2
	q = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	if q == bq {
		r = bl
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)+8))
	br = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if br != 0 {
		goto Y
	}
	ay = ax
Z:
	if q+20 != ay {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	r = bl
g:
	if r != 0 {
		f = r
		goto a
	}
	P = 0
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if dp == P {
		y = P
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(bx) <= uint32(dq) {
		y = P
		goto l
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bx == dr {
		y = P
		goto l
	}
	Q = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if k == Q {
		aB = Q
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	R = k
	S = Q
	az = by
ac:
	am++
	if am&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R) <= uint32(S) {
		goto ad
	}
ae:
	s = S
af:
	bC = S + 1
	if bC != k {
		R = s
		S = bC
		az = az + 4
		goto ac
	}
	if s == k {
		aB = Q
		goto u
	}
	if uint32(k) <= uint32(s) {
		goto ag
	}
	bD = 2
	bE = s << (uint(bD) % 32)
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bF = bE + dL
	dM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uint32(bE+4) < uint32(k<<(uint(bD)%32)) {
		goto ah
	}
	bI = k
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bI - 1
	aB = dM
u:
	y = aB
l:
	if y != 0 {
		f = y
		goto a
	}
	U = 0
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if bK == U {
		t = U
		goto h
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if dP != 0 {
		t = U
		goto h
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if dQ == dR {
		t = U
		goto h
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	bL = dS + bK<<2 - 4
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if bO == bN {
		goto d
	}
	bP = bO - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bP
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	bQ = dT + bP<<2
	V = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	if V == bR {
		t = bM
		goto h
	}
	dU = *(*int32)(unsafe.Add(a, uint32(V)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	m.StepsLeft = b - 1
	dW = m.T0[dV].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	t = bM
h:
	if t != 0 {
		f = t
		goto a
	}
	z = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if bS == z {
		u = z
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bT == 0 {
		u = z
		goto i
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if dX != 0 {
		u = z
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bT == dY {
		u = z
		goto i
	}
	bU = 1
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	dZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if bS != bU {
		goto aj
	}
	bY = bU
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = bY - 1
	u = dZ
i:
	if u != 0 {
		f = u
		goto a
	}
	X = 0
	d = l0 + 184
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aD == 0 {
		h = X
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(Y) <= 1 {
		goto al
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if uint32(d2) < 21 {
		aE = base.I32_trunc_sat_f64_u(base.F64_ceil(base.F64_div(base.F64_convert_i32_u(Y), float64(3))))
		goto am
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bZ) < uint32(Y) {
		goto an
	}
	b0 = Y
ao:
	aE = b0
am:
	if aE == 0 {
		h = X
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+12)+16))
	if uint32(aE) <= uint32(d3) {
		h = X
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if d4 == d5 {
		h = X
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+aD<<2-4)))
	b1 = aD - 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b1
	if b1 != 0 {
		h = aa
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ab == 0 {
		h = aa
		goto c
	}
	aF = 4
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z != aF {
		goto ap
	}
	if ac == 4 {
		ad = aF
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4
aq:
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	ad = ac
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d7
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d6
	if ab == 1 {
		h = aa
		goto c
	}
	ae = ad
	af = ad + ab<<2 - 4
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	d9 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = d9
	*(*int32)(unsafe.Add(a, uint32(af))) = d8
	b2 = 4
	b3 = ae + b2
	b4 = af - b2
	if uint32(b3) < uint32(b4) {
		ae = b3
		af = b4
		goto ar
	}
	h = aa
c:
	if h != 0 {
		f = h
		goto a
	}
	ag = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if aG == ag {
		f = ag
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ea != 0 {
		f = ag
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(eb-ec) < 2 {
		f = ag
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+aG<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = aG - 1
	f = ee
	goto a
Y:
	O = ax
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	df = Fn5928(m, O+4)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(O)))
	if e == 0 {
		goto m
	}
	bs = 1
	dg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(bs)))
	if dg != bs {
		goto m
	}
	m.StepsLeft = b - 1
	dh = Fn5928(m, e+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	di = Fn5928(m, e+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dj = Fn5928(m, e+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dk = Fn5928(m, e+60)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if bt != 0 {
		goto at
	}
au:
	m.StepsLeft = b - 1
	bu = Fn932(m, e+20)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		goto av
	}
	dn = m.G1
	*(*int32)(unsafe.Add(a, uint32(dn+40))) = bu
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	do = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ay = do
	goto Z
m:
	bw = O + 8
	if uint32(bw) < uint32(ax+br<<3) {
		O = bw
		goto as
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto m
at:
	if uint32(bt) <= 2 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	goto au
ay:
	m.StepsLeft = b - 1
	dl = Fn5928(m, e+48)
	a = m.M
	b = m.StepsLeft
	goto az
av:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if 8 <= uint32(bv) {
		goto aA
	}
	m.StepsLeft = b - 1
	dm = Fn5928(m, e+8)
	a = m.M
	b = m.StepsLeft
aB:
	goto ax
aA:
	if uint32(bv) < 11 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	goto ab
aC:
	bJ = 0
	m.StepsLeft = b - 1
	Fn10874(m, bJ, bJ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn10874(m, s, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ds = *(*int32)(unsafe.Add(a, uint32(by+R<<2)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+16))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(du)+28))
	dv = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(az)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(dy)+28))
	dz = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	bB = -4
	dA = 124
	dB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dz&bB)+124))))
	dC = *(*int32)(unsafe.Add(a, uint32(bA)+52))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	dF = base.I32_div_u_s(dB, dE)
	dG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dv&bB)+124))))
	dH = *(*int32)(unsafe.Add(a, uint32(bz)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	dK = base.I32_div_u_s(dG, dJ)
	if uint32(dF) <= uint32(dK) {
		s = R
		goto af
	}
	goto ae
ah:
	T = bF + 4
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 4
	dN = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T-bG))) = dN
	bH = T + bG
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(bH) < uint32(dO+aA<<2) {
		T = bH
		goto aD
	}
	if aA == 0 {
		goto aC
	}
	bI = aA
	goto ai
aj:
	W = bV + 4
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = 4
	d0 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W-bW))) = d0
	bX = W + bW
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if uint32(bX) < uint32(d1+aC<<2) {
		W = bX
		goto aE
	}
	if aC == 0 {
		goto d
	}
	bY = aC
	goto ak
al:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8609046
	base.Wasm_trap_unreachable()
	for {
	}
an:
	b0 = bZ
	goto ao
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
	goto aq
ap:
	if ac != 4 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
	ad = aF
	goto v
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ah == l1+12 {
		A = 2
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ai == 0 {
		A = 1
		goto w
	}
	if 268435455 < uint32(ai) {
		goto aG
	}
	aJ = 1
	b9 = 3
	ca = ai << (uint(b9) % 32)
	A = ai<<(uint(aJ)%32) | base.B2i32(uint32(b9) < uint32(aJ<<(uint(0-base.I32_clz(ca-aJ))%32)-ca))
w:
	cb = A << 2
	if l1+12 == ah {
		goto aH
	}
	m.StepsLeft = b - 1
	cd = Fn1064(m, ah, cb)
	a = m.M
	b = m.StepsLeft
	if cd == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l1))) = cd
aJ:
	aj = 1
n:
	if aj == 0 {
		goto B
	}
	er = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ce = er
	goto A
aG:
	aj = 0
	goto n
aH:
	m.StepsLeft = b - 1
	aK = Fn1061(m, cb)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		goto aK
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = eq << 2
	if cc != 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l1))) = aK
	goto aJ
aK:
	aj = 0
	goto n
aL:
	base.MemoryCopy(m, aK, ah, cc)
	goto aM
aI:
	aj = 0
	goto n
}
func Fn6674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aI, r, V, aJ, W, X, aK, j, s, C, Y, t, k, Z, aa int32
	var c, e, aL, aM, ab, u, D, E, aN, aO, F, aP, l, ac, v, ad int32
	var ae, aQ, af, aR, ag, ah, ai, aj, h, ak, aS, n, G, H, aT, aU int32
	var al, am, aV, d, f, aW, aX, an, w, I, J, aY, aZ, K, a0, o int32
	var ao, x, ap, aq, a1, ar, a2, L, as, N, at, au, i, av, a3, p int32
	var O, P, a4, a5, aw, a6, Q, y, a7, ax, R, a8, ay, g, S, az int32
	var aA, z, aB, aC, T, aD, a9, aE, aF, aG, ba, A, bb, aH, bc, B int32
	var bd int32
	var be, bf, U int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q != 0 {
		goto i
	}
j:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == aK {
		goto k
	}
	ax = q
l:
	R = ax + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	if R == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = 48
	g = a8 + R*ay
	*(*int32)(unsafe.Add(a, uint32(g-ay))) = l2
	S = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(g-32))) = uint8(az)
	aA = g - 36
	z = g - 40
	*(*int32)(unsafe.Add(a, uint32(aA))) = z
	aB = g - 44
	*(*int32)(unsafe.Add(a, uint32(aB))) = 25457524
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 7144
	aC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC
	*(*int32)(unsafe.Add(a, uint32(aC))) = z
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[45]))) = z
	T = g - 24
	U = 0
	*(*int64)(unsafe.Add(a, uint32(T))) = U
	*(*int32)(unsafe.Add(a, uint32(aB))) = 25405036
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(g-28))) = g - 16
	*(*int32)(unsafe.Add(a, uint32(g-20))) = 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aD == az {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = 48
	aF = a9 + aD*aE - aE
o:
	m.StepsLeft = b
	return aF
n:
	aH = 0
	bc = m.G0
	B = bc - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	m.StepsLeft = b - 1
	bd = Fn10873(m, 8584077, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = bd
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aG = 0
	ba = m.G0
	A = ba - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	m.StepsLeft = b - 1
	bb = Fn10873(m, 8584077, A)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[2])) = bb
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = aI
	V = q * 48
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if aJ == l2 {
		aF = r
		goto o
	}
	W = 48
	X = V - W
	if X != 0 {
		r = r + W
		V = X
		goto p
	}
	goto j
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == l0+12 {
		t = 2
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s == 0 {
		t = 1
		goto c
	}
	if 22369621 < uint32(s) {
		y = 0
		goto a
	}
	C = 1
	Y = s * 96
	t = s<<(uint(C)%32) | base.B2i32(47 < uint32(C<<(uint(0-base.I32_clz(Y-C))%32)-Y))
c:
	m.StepsLeft = b - 1
	k = Fn1061(m, t*48)
	a = m.M
	b = m.StepsLeft
	if l0+12 == j {
		goto q
	}
	am = 0
	if k == am {
		y = am
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aV == 0 {
		Q = j
		goto d
	}
	d = k
	f = j
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aX)
	an = 8
	w = d + an
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = f + an
	if I == J {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = w
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
t:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25405036
	K = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a0
	o = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ao = f + 32
	if o == ao {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ao
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4294967296
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a2
	L = 48
	as = f + L
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = N + at*L
	if uint32(as) < uint32(au) {
		d = d + L
		f = as
		goto r
	}
	if at == 0 {
		goto v
	}
	i = N
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 25405036
	av = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if av != i+32 {
		goto x
	}
y:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if a3 != 0 {
		goto f
	}
	p = i + 8
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if p == O {
		goto f
	}
	P = i + 12
	a4 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = O
	a5 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(P))) = p
	*(*int32)(unsafe.Add(a, uint32(p))) = p
f:
	aw = i + 48
	if uint32(aw) < uint32(au) {
		i = aw
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = a6
d:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	y = 1
a:
	if y == 0 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = a7
	goto l
q:
	Z = 0
	if k == Z {
		y = Z
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aa == 0 {
		goto b
	}
	c = k
	e = j
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aM)
	ab = 8
	u = c + ab
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = e + ab
	if D == E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = u
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aO))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
C:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25405036
	F = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	aP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aP
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ac = e + 32
	if l == ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ac
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4294967296
g:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aR
	ag = 48
	ah = e + ag
	if uint32(ah) < uint32(j+aa*48) {
		c = c + ag
		e = ah
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ai == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = aj
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 25405036
	ak = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if ak != h+32 {
		goto F
	}
G:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	if aS != 0 {
		goto h
	}
	n = h + 8
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if n == G {
		goto h
	}
	H = h + 12
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = G
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(H))) = n
	*(*int32)(unsafe.Add(a, uint32(n))) = n
h:
	al = h + 48
	if uint32(al) < uint32(aj+ai*48) {
		h = al
		goto E
	}
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 32
	if F == 0 {
		goto g
	}
	v = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = c + v
	ae = v + l
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(ad+40))) = aQ
	be = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(ad+32))) = be
	af = v + 12
	if uint32(l+af) < uint32(l+F*12) {
		v = af
		goto H
	}
	goto g
F:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto G
s:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 32
	if K == 0 {
		goto e
	}
	x = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = d + x
	aq = x + o
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(ap+40))) = a1
	bf = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(ap+32))) = bf
	ar = x + 12
	if uint32(o+ar) < uint32(o+K*12) {
		x = ar
		goto I
	}
	goto e
v:
	Q = N
	goto d
x:
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	m.StepsLeft = b
	return 0
}
func Fn6733(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var g uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, cW, c, cX, bk, bl, bm, cY, bn, U, I, V, cZ, bo, c0, bp int32
	var W, c1, bq, br, c2, bs, c3, bt, X, c4, s, bu, c5, bv, Y, c6 int32
	var bw, c7, bx, Z, c8, f, c9, t, by, bz, da, A, aa, bA, db, dc int32
	var bB, J, dd, bC, bD, de, ab, bE, df, dg, ac, bF, bG, K, dh, bH int32
	var bI, di, ad, L, dj, dk, ae, bJ, bK, h, i, B, dl, l, k, n int32
	var af, N, u, o, C, v, bL, bM, bN, bO, bP, dm, ag, ah, ai, dn int32
	var bQ, bR, do, dp, aj, j, w, x, bS, dq, ak, dr, al, ds, p, q int32
	var dt, bT, am, du, d, an, dv, e, D, E, O, dw, dx, dy, ao, bU int32
	var P, ap, dz, dA, bV, dB, aq, dC, dD, dE, dF, bW, dG, ar, dH, dI int32
	var as, at, dJ, dK, dL, bX, bY, dM, bZ, au, dN, dO, b0, dP, av, dQ int32
	var dR, dS, dT, b1, dU, aw, dV, dW, ax, ay, dX, dY, dZ, d0, d1, b2 int32
	var b3, y, az, d2, b4, b5, b6, b7, aA, d3, d4, b8, d5, aB, d6, d7 int32
	var d8, d9, b9, ea, aC, eb, ec, aD, aE, ed, ee, ef, ca, cb, aF, eg int32
	var eh, cc, ei, aG, ej, ek, el, em, cd, en, aH, eo, ep, aI, aJ, eq int32
	var er, es, aK, ce, cf, aL, et, eu, cg, ev, aM, ew, ex, ey, ez, ch int32
	var eA, aN, eB, eC, aO, aP, eD, eE, eF, ci, aQ, eG, eH, cj, eI, aR int32
	var eJ, eK, eL, eM, ck, eN, aS, eO, eP, aT, aU, eQ, eR, eS, eT, aV int32
	var cl, cm, aW, z, cn, co, eU, cp, aX, Q, aY, cq, cr, eV, cs, eW int32
	var ct, aZ, eX, eY, cu, eZ, cv, a0, e0, F, e1, cw, a1, e2, a2, cx int32
	var e3, a3, e4, r, G, cy, cz, e5, H, a4, cA, e6, e7, cB, R, e8 int32
	var cC, cD, e9, a5, a6, fa, fb, fc, fd, cE, a7, fe, ff, cF, fg, a8 int32
	var fh, fi, fj, fk, cG, fl, a9, fm, fn, ba, bb, fo, fp, fq, fr, bc int32
	var cH, cI, S, fs, cJ, cK, ft, bd, be, fu, fv, cL, bf, fw, fx, cM int32
	var fy, bg, fz, fA, fB, fC, cN, fD, bh, fE, fF, bi, bj, fG, fH, fI int32
	var fJ, cO int32
	var cP, cQ, cR, cS, cT, cU, cV int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dc, dd, dg, dh, dk, dw, dy, dD, dF, dI, dL, dR, dT, dW, dZ, d1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d7, d9, ec, ef, ek, em, ep, es, ex, ez, eC, eF, eK, eM, eP, eS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eT, e7, e8, fb, fd, fi, fk, fn, fq, fr, fs, fv, fA, fC, fF, fI
	_ = fJ
	T = 0
	cW = m.G0
	c = cW - 160
	m.G0 = c
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+50)))
	bk = cX & 2
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bl != 0 {
		goto T
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bq != 0 {
		br = bq
		goto h
	}
	if bk != 0 {
		goto i
	}
	f = T
b:
	if l1 == 0 {
		goto U
	}
	t = l1
V:
	by = 10
	m.StepsLeft = b - 1
	bz = Fn1014(m, t, by)
	a = m.M
	b = m.StepsLeft
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if da == by {
		goto W
	}
	A = 0
X:
	if f != 0 {
		goto Y
	}
	if A == 0 {
		L = t
		goto j
	}
	ac = t
	bF = A
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 1
	K = bF + bG
	m.StepsLeft = b - 1
	dh = Fn985(m, ac, bG, K-ac, l0)
	a = m.M
	b = m.StepsLeft
	bH = 10
	m.StepsLeft = b - 1
	bI = Fn1014(m, K, bH)
	a = m.M
	b = m.StepsLeft
	di = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if di == bH {
		goto aa
	}
	ad = 0
ab:
	if ad != 0 {
		ac = K
		bF = ad
		goto Z
	}
	L = K
j:
	m.StepsLeft = b - 1
	dj = Fn1018(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dk = Fn985(m, L, 1, dj, l0)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if ae == 0 {
		goto c
	}
	bJ = 21
	bK = 25514688
	h = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	cP = base.I64_extend_i32_u(h) * 3
	if base.I32_wrap_i64(int64(uint64(cP)>>32)) != 0 {
		D = bK
		E = bJ
		O = T
		goto d
	}
	i = base.I32_wrap_i64(cP)
	m.StepsLeft = b - 1
	B = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		D = bK
		E = bJ
		O = T
		goto d
	}
	dl = m.G0
	l = dl - 16
	m.G0 = l
	if uint32(h*3) <= uint32(i) {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn197(m, 21521968, 89, 21522012)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 8494800
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = s
	bw = c + 96
	c7 = m.G0
	bx = 16
	Z = c7 - bx
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bw
	m.StepsLeft = b - 1
	c8 = Fn5133(m, 8628951, bw)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + bx
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	f = c8
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 8494800
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8637602
	bu = c + 80
	c5 = m.G0
	bv = 16
	Y = c5 - bv
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bu
	m.StepsLeft = b - 1
	c6 = Fn5133(m, 8628951, bu)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + bv
	f = c6
	goto b
e:
	if bk == 0 {
		goto ae
	}
	if s != 0 {
		goto ad
	}
	goto i
h:
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c2
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8637602
	bs = c + 112
	c3 = m.G0
	bt = 16
	X = c3 - bt
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bs
	m.StepsLeft = b - 1
	c4 = Fn5133(m, 8628215, bs)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + bt
	s = c4
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bl
	bm = c + 144
	cY = m.G0
	bn = 16
	U = cY - bn
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bm
	m.StepsLeft = b - 1
	I = Fn5133(m, 8573292, bm)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + bn
	V = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if V == 0 {
		goto af
	}
	if I == 0 {
		br = V
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = cZ
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = I
	bo = c + 128
	c0 = m.G0
	bp = 16
	W = c0 - bp
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bo
	m.StepsLeft = b - 1
	c1 = Fn5133(m, 8628215, bo)
	a = m.M
	b = m.StepsLeft
	m.G0 = W + bp
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	s = c1
	goto e
af:
	s = I
	goto e
ae:
	f = s
	goto b
U:
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = c9
	goto V
W:
	A = bz
	goto X
Y:
	if A != 0 {
		goto ag
	}
	bE = t
ah:
	m.StepsLeft = b - 1
	df = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dg = Fn985(m, f, 1, df, l0)
	a = m.M
	b = m.StepsLeft
	L = bE
	goto j
ag:
	aa = t
	bA = A
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	db = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dc = Fn985(m, f, 1, db, l0)
	a = m.M
	b = m.StepsLeft
	bB = 1
	J = bA + bB
	m.StepsLeft = b - 1
	dd = Fn985(m, aa, bB, J-aa, l0)
	a = m.M
	b = m.StepsLeft
	bC = 10
	m.StepsLeft = b - 1
	bD = Fn1014(m, J, bC)
	a = m.M
	b = m.StepsLeft
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if de == bC {
		goto aj
	}
	ab = 0
ak:
	if ab != 0 {
		aa = J
		bA = ab
		goto ai
	}
	bE = J
	goto ah
aj:
	ab = bD
	goto ak
aa:
	ad = bI
	goto ab
c:
	ci = 10
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 0 <= aQ {
		goto al
	}
am:
	cj = 10
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if cj == eI {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aR == eJ {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aR + 1
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(ci)
l:
	m.StepsLeft = b - 1
	eT = Fn965(m, l0)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto an
	}
ao:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if aV == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if cl == 0 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cm
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(aW)))
	cn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if cn != 0 {
		goto aq
	}
	cq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if cq != 0 {
		cr = cq
		goto n
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8502183
	*(*int32)(unsafe.Add(a, uint32(c))) = 8637602
	e1 = m.G0
	cw = 16
	a1 = e1 - cw
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = c
	m.StepsLeft = b - 1
	e2 = Fn5133(m, 8628951, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = a1 + cw
	r = e2
as:
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	cy = 10
	m.StepsLeft = b - 1
	cz = Fn1014(m, G, cy)
	a = m.M
	b = m.StepsLeft
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if e5 == cy {
		goto at
	}
	H = 0
au:
	if r != 0 {
		goto av
	}
	if H != 0 {
		goto aw
	}
	be = G
ax:
	m.StepsLeft = b - 1
	fu = Fn1018(m, be)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fv = Fn985(m, be, 1, fu, l0)
	a = m.M
	b = m.StepsLeft
	cL = 10
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 0 <= bf {
		goto ay
	}
az:
	cM = 10
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if cM == fy {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bg == fz {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bg + 1
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(cL)
p:
	m.StepsLeft = b - 1
	fJ = Fn965(m, l0)
	a = m.M
	b = m.StepsLeft
aA:
	cO = aW + 4
	if cO != cm+cl<<2 {
		aW = cO
		goto ap
	}
m:
	m.G0 = c + 160
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	dw = Fn985(m, 8634523, 2, 1, l0)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto aB
	}
aC:
	if E != 0 {
		goto aD
	}
aE:
	bZ = 10
	au = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 0 <= au {
		goto aF
	}
aG:
	b0 = 10
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if b0 == dP {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if av == dQ {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = av + 1
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bZ)
f:
	if f != 0 {
		goto aH
	}
aI:
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if b2 != 0 {
		goto aJ
	}
aK:
	cf = 94
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 0 <= aL {
		goto aL
	}
aM:
	cg = 94
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if cg == ev {
		goto r
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aM == ew {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aM + 1
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(cf)
s:
	if O == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto c
aN:
	D = B
	E = bT
	O = B
	goto d
aO:
	an = 21522396
	dv = m.G0
	e = dv - 32
	m.G0 = e
	if uint32(k) <= uint32(i) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	cU = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | cU
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | cU
	m.StepsLeft = b - 1
	Fn197(m, 8389200, e+16, an)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	am = 21522412
	du = m.G0
	d = du - 32
	m.G0 = d
	if uint32(n) <= uint32(h) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	cR = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | cR
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | cR
	m.StepsLeft = b - 1
	Fn197(m, 8389200, d+16, am)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn322(m, l+8, ae, h, B, i)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n != h {
		goto aS
	}
	bT = k
aT:
	m.G0 = l + 16
	goto aN
aS:
	if uint32(h) < uint32(n) {
		goto aQ
	}
	if uint32(i) < uint32(k) {
		goto aO
	}
	af = ae + n<<1
	N = h - n
	u = B + k
	o = i - k
	C = 0
	if N != 0 {
		goto aU
	}
	bL = 0
	m.StepsLeft = b - 1
	Fn237(m, bL, bL, 21522492)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	dt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bT = dt + k
	goto aT
a:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	goto aV
aW:
	aj = af + 2
	j = C
	w = v
	x = C
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 128 <= uint32(w) {
		goto aY
	}
	if uint32(o) <= uint32(j) {
		p = j
		q = x
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(u+j))) = uint8(w)
	al = j + 1
aZ:
	if x != N-1 {
		goto a0
	}
	p = al
	q = N
	goto a
a1:
	if uint32(o) < 3 {
		p = C
		q = C
		goto a
	}
	bM = v + 10240
	if 2047 < uint32(bM&65535) {
		goto a2
	}
	bN = 15
	bO = 255
	bP = 253
	if base.B2i32(N == 1)|base.B2i32(1023 < uint32(bM&65535)) != 0 {
		ag = bN
		ah = bP
		ai = bO
		goto t
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(af)+2)))
	if dm&64512 == 56320 {
		p = C
		q = 0
		goto a
	}
	ag = bN
	ah = bP
	ai = bO
t:
	dn = ag | 224
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(dn)
	bQ = 63
	bR = 128
	do = ah&bQ | bR
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(do)
	dp = ai&bQ | bR
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(dp)
	p = 3
	q = 1
	goto a
aU:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if 2047 < uint32(v) {
		goto a1
	}
	goto aW
a2:
	ag = int32(uint32(v) >> 12)
	ah = v
	ai = int32(uint32(v) >> 6)
	goto t
a3:
	m.StepsLeft = b - 1
	Fn237(m, ak, o, 21522524)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	m.StepsLeft = b - 1
	Fn237(m, j, o, 21522508)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	if 2047 < uint32(w) {
		p = j
		q = x
		goto a
	}
	bS = j + 2
	if uint32(o) < uint32(bS) {
		p = j
		q = x
		goto a
	}
	if uint32(o) <= uint32(j) {
		goto a4
	}
	dq = int32(uint32(w)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(u+j))) = uint8(dq)
	ak = j + 1
	if uint32(o) <= uint32(ak) {
		goto a3
	}
	dr = w&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(u+ak))) = uint8(dr)
	al = bS
	goto aZ
a0:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	aj = aj + 2
	j = al
	w = ds
	x = x + 1
	goto aX
a5:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	cS = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | cS
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | cS
	m.StepsLeft = b - 1
	Fn197(m, 8389257, d+16, am)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	if base.B2i32(uint32(n) <= uint32(h))|base.B2i32(uint32(h) < uint32(h)) != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	cQ = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | cQ
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | cQ
	m.StepsLeft = b - 1
	Fn197(m, 8389105, d+16, am)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	cV = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | cV
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | cV
	m.StepsLeft = b - 1
	Fn197(m, 8389257, e+16, an)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	if base.B2i32(uint32(k) <= uint32(i))|base.B2i32(uint32(i) < uint32(i)) != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	cT = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | cT
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | cT
	m.StepsLeft = b - 1
	Fn197(m, 8389105, e+16, an)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	dx = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dy = Fn985(m, f, 1, dx, l0)
	a = m.M
	b = m.StepsLeft
	goto aC
aD:
	ao = D
	bU = E
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 0 <= ap {
		goto a8
	}
a9:
	bV = P & 255
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bV == dB {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aq == dC {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq + 1
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(P)
v:
	bX = 1
	bY = bU - bX
	if bY != 0 {
		ao = ao + bX
		bU = bY
		goto a7
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(D+E-1))))
	if dM == 10 {
		goto f
	}
	goto aE
w:
	dE = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+68)), base.Ui32(int32(0)), base.Ui32(int32(1073741823))))
	if dE != 0 {
		goto ba
	}
bb:
	bW = P & 255
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bW == dG {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ar == dH {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ar + 1
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(P)
bc:
	as = l0 + 68
bd:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	dJ = 0
	dK = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(as))), base.Ui32(at), base.Ui32(dJ)))
	if at != dK {
		goto bd
	}
	if at&1073741824 != 0 {
		goto be
	}
bf:
	goto v
a8:
	if ap == 0 {
		goto w
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz+52)+20))
	if dA != ap&1073741823 {
		goto w
	}
	goto a9
u:
	m.StepsLeft = b - 1
	dD = Fn975(m, l0, bV)
	a = m.M
	b = m.StepsLeft
	goto v
ba:
	m.StepsLeft = b - 1
	dF = Fn1027(m, l0)
	a = m.M
	b = m.StepsLeft
	goto bb
x:
	m.StepsLeft = b - 1
	dI = Fn975(m, l0, bW)
	a = m.M
	b = m.StepsLeft
	goto bc
be:
	dL = base.AtomicNotify(m, as, int32(0), int32(1))
	goto bf
y:
	dS = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+68)), base.Ui32(int32(0)), base.Ui32(int32(1073741823))))
	if dS != 0 {
		goto bg
	}
bh:
	b1 = 10
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if b1 == dU {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw == dV {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw + 1
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bZ)
bi:
	ax = l0 + 68
bj:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	dX = 0
	dY = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ax))), base.Ui32(ay), base.Ui32(dX)))
	if ay != dY {
		goto bj
	}
	if ay&1073741824 != 0 {
		goto bk
	}
bl:
	goto f
aF:
	if au == 0 {
		goto y
	}
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN+52)+20))
	if dO != au&1073741823 {
		goto y
	}
	goto aG
q:
	m.StepsLeft = b - 1
	dR = Fn975(m, l0, b0)
	a = m.M
	b = m.StepsLeft
	goto f
bg:
	m.StepsLeft = b - 1
	dT = Fn1027(m, l0)
	a = m.M
	b = m.StepsLeft
	goto bh
z:
	m.StepsLeft = b - 1
	dW = Fn975(m, l0, b1)
	a = m.M
	b = m.StepsLeft
	goto bi
bk:
	dZ = base.AtomicNotify(m, ax, int32(0), int32(1))
	goto bl
aH:
	m.StepsLeft = b - 1
	d0 = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d1 = Fn985(m, f, 1, d0, l0)
	a = m.M
	b = m.StepsLeft
	goto aI
aJ:
	b3 = 0
	y = b3
	az = b3
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(az+D))))
	if d2 == 9 {
		goto bn
	}
	cb = 46
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 0 <= aF {
		goto bo
	}
bp:
	cc = 46
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if cc == ei {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aG == ej {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aG + 1
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(cb)
B:
	aK = y + 1
C:
	ce = az + 1
	if ce != b2 {
		y = aK
		az = ce
		goto bm
	}
	goto aK
bn:
	b4 = y & -8
	b5 = b4 + 8
	if uint32(b5) <= uint32(y) {
		aK = y
		goto C
	}
	b6 = y - b4 - 8
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = 46
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 0 <= aA {
		goto br
	}
bs:
	b8 = 46
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if b8 == d5 {
		goto D
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB == d6 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aB + 1
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(b7)
E:
	ca = b6 + 1
	if ca != 0 {
		b6 = ca
		goto bq
	}
	aK = b5
	goto C
F:
	d8 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+68)), base.Ui32(int32(0)), base.Ui32(int32(1073741823))))
	if d8 != 0 {
		goto bt
	}
bu:
	b9 = 46
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if b9 == ea {
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aC == eb {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC + 1
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(b7)
bv:
	aD = l0 + 68
bw:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	ed = 0
	ee = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aD))), base.Ui32(aE), base.Ui32(ed)))
	if aE != ee {
		goto bw
	}
	if aE&1073741824 != 0 {
		goto bx
	}
by:
	goto E
br:
	if aA == 0 {
		goto F
	}
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+52)+20))
	if d4 != aA&1073741823 {
		goto F
	}
	goto bs
D:
	m.StepsLeft = b - 1
	d7 = Fn975(m, l0, b8)
	a = m.M
	b = m.StepsLeft
	goto E
bt:
	m.StepsLeft = b - 1
	d9 = Fn1027(m, l0)
	a = m.M
	b = m.StepsLeft
	goto bu
G:
	m.StepsLeft = b - 1
	ec = Fn975(m, l0, b9)
	a = m.M
	b = m.StepsLeft
	goto bv
bx:
	ef = base.AtomicNotify(m, aD, int32(0), int32(1))
	goto by
H:
	el = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+68)), base.Ui32(int32(0)), base.Ui32(int32(1073741823))))
	if el != 0 {
		goto bz
	}
bA:
	cd = 46
	en = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if cd == en {
		goto I
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aH == eo {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH + 1
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(cb)
bB:
	aI = l0 + 68
bC:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	eq = 0
	er = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aI))), base.Ui32(aJ), base.Ui32(eq)))
	if aJ != er {
		goto bC
	}
	if aJ&1073741824 != 0 {
		goto bD
	}
bE:
	goto B
bo:
	if aF == 0 {
		goto H
	}
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg+52)+20))
	if eh != aF&1073741823 {
		goto H
	}
	goto bp
A:
	m.StepsLeft = b - 1
	ek = Fn975(m, l0, cc)
	a = m.M
	b = m.StepsLeft
	goto B
bz:
	m.StepsLeft = b - 1
	em = Fn1027(m, l0)
	a = m.M
	b = m.StepsLeft
	goto bA
I:
	m.StepsLeft = b - 1
	ep = Fn975(m, l0, cd)
	a = m.M
	b = m.StepsLeft
	goto bB
bD:
	es = base.AtomicNotify(m, aI, int32(0), int32(1))
	goto bE
J:
	ey = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+68)), base.Ui32(int32(0)), base.Ui32(int32(1073741823))))
	if ey != 0 {
		goto bF
	}
bG:
	ch = 94
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ch == eA {
		goto K
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aN == eB {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aN + 1
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(cf)
bH:
	aO = l0 + 68
bI:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	eD = 0
	eE = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aO))), base.Ui32(aP), base.Ui32(eD)))
	if aP != eE {
		goto bI
	}
	if aP&1073741824 != 0 {
		goto bJ
	}
bK:
	goto s
aL:
	if aL == 0 {
		goto J
	}
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et+52)+20))
	if eu != aL&1073741823 {
		goto J
	}
	goto aM
r:
	m.StepsLeft = b - 1
	ex = Fn975(m, l0, cg)
	a = m.M
	b = m.StepsLeft
	goto s
bF:
	m.StepsLeft = b - 1
	ez = Fn1027(m, l0)
	a = m.M
	b = m.StepsLeft
	goto bG
K:
	m.StepsLeft = b - 1
	eC = Fn975(m, l0, ch)
	a = m.M
	b = m.StepsLeft
	goto bH
bJ:
	eF = base.AtomicNotify(m, aO, int32(0), int32(1))
	goto bK
L:
	eL = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+68)), base.Ui32(int32(0)), base.Ui32(int32(1073741823))))
	if eL != 0 {
		goto bL
	}
bM:
	ck = 10
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ck == eN {
		goto M
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aS == eO {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aS + 1
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(ci)
bN:
	aT = l0 + 68
bO:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	eQ = 0
	eR = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aT))), base.Ui32(aU), base.Ui32(eQ)))
	if aU != eR {
		goto bO
	}
	if aU&1073741824 != 0 {
		goto bP
	}
bQ:
	goto l
al:
	if aQ == 0 {
		goto L
	}
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG+52)+20))
	if eH != aQ&1073741823 {
		goto L
	}
	goto am
k:
	m.StepsLeft = b - 1
	eK = Fn975(m, l0, cj)
	a = m.M
	b = m.StepsLeft
	goto l
bL:
	m.StepsLeft = b - 1
	eM = Fn1027(m, l0)
	a = m.M
	b = m.StepsLeft
	goto bM
M:
	m.StepsLeft = b - 1
	eP = Fn975(m, l0, ck)
	a = m.M
	b = m.StepsLeft
	goto bN
bP:
	eS = base.AtomicNotify(m, aT, int32(0), int32(1))
	goto bQ
an:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto ao
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8502183
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	a2 = 16
	cx = c + a2
	e3 = m.G0
	a3 = e3 - a2
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = cx
	m.StepsLeft = b - 1
	e4 = Fn5133(m, 8628951, cx)
	a = m.M
	b = m.StepsLeft
	m.G0 = a3 + a2
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	r = e4
	goto as
g:
	if F != 0 {
		goto bR
	}
	goto ar
bS:
	eY = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eY
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	cu = c + 48
	eZ = m.G0
	cv = 16
	a0 = eZ - cv
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = cu
	m.StepsLeft = b - 1
	e0 = Fn5133(m, 8628215, cu)
	a = m.M
	b = m.StepsLeft
	m.G0 = a0 + cv
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	F = e0
	goto g
n:
	eV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eV
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cr
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8637602
	cs = c + 32
	eW = m.G0
	ct = 16
	aZ = eW - ct
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = cs
	m.StepsLeft = b - 1
	eX = Fn5133(m, 8628215, cs)
	a = m.M
	b = m.StepsLeft
	m.G0 = aZ + ct
	F = eX
	goto g
bT:
	if Q != 0 {
		goto bS
	}
	cr = aY
	goto n
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cn
	co = c - -64
	eU = m.G0
	cp = 16
	aX = eU - cp
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = co
	m.StepsLeft = b - 1
	Q = Fn5133(m, 8573292, co)
	a = m.M
	b = m.StepsLeft
	m.G0 = aX + cp
	aY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aY != 0 {
		goto bT
	}
	F = Q
	goto g
at:
	H = cz
	goto au
av:
	if H != 0 {
		goto bU
	}
	a6 = G
bV:
	m.StepsLeft = b - 1
	fa = Fn1018(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fb = Fn985(m, r, 1, fa, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fc = Fn1018(m, a6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fd = Fn985(m, a6, 1, fc, l0)
	a = m.M
	b = m.StepsLeft
	cE = 10
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 0 <= a7 {
		goto bW
	}
bX:
	cF = 10
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if cF == fg {
		goto N
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a8 == fh {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a8 + 1
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(cE)
O:
	m.StepsLeft = b - 1
	fr = Fn965(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto aA
bU:
	a4 = G
	cA = H
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	e6 = Fn1018(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e7 = Fn985(m, r, 1, e6, l0)
	a = m.M
	b = m.StepsLeft
	cB = 1
	R = cA + cB
	m.StepsLeft = b - 1
	e8 = Fn985(m, a4, cB, R-a4, l0)
	a = m.M
	b = m.StepsLeft
	cC = 10
	m.StepsLeft = b - 1
	cD = Fn1014(m, R, cC)
	a = m.M
	b = m.StepsLeft
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if e9 == cC {
		goto bZ
	}
	a5 = 0
b0:
	if a5 != 0 {
		a4 = R
		cA = a5
		goto bY
	}
	a6 = R
	goto bV
bZ:
	a5 = cD
	goto b0
P:
	fj = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+68)), base.Ui32(int32(0)), base.Ui32(int32(1073741823))))
	if fj != 0 {
		goto b1
	}
b2:
	cG = 10
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if cG == fl {
		goto Q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a9 == fm {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a9 + 1
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cE)
b3:
	ba = l0 + 68
b4:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	fo = 0
	fp = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ba))), base.Ui32(bb), base.Ui32(fo)))
	if bb != fp {
		goto b4
	}
	if bb&1073741824 != 0 {
		goto b5
	}
b6:
	goto O
bW:
	if a7 == 0 {
		goto P
	}
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe+52)+20))
	if ff != a7&1073741823 {
		goto P
	}
	goto bX
N:
	m.StepsLeft = b - 1
	fi = Fn975(m, l0, cF)
	a = m.M
	b = m.StepsLeft
	goto O
b1:
	m.StepsLeft = b - 1
	fk = Fn1027(m, l0)
	a = m.M
	b = m.StepsLeft
	goto b2
Q:
	m.StepsLeft = b - 1
	fn = Fn975(m, l0, cG)
	a = m.M
	b = m.StepsLeft
	goto b3
b5:
	fq = base.AtomicNotify(m, ba, int32(0), int32(1))
	goto b6
aw:
	bc = G
	cH = H
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = 1
	S = cH + cI
	m.StepsLeft = b - 1
	fs = Fn985(m, bc, cI, S-bc, l0)
	a = m.M
	b = m.StepsLeft
	cJ = 10
	m.StepsLeft = b - 1
	cK = Fn1014(m, S, cJ)
	a = m.M
	b = m.StepsLeft
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if ft == cJ {
		goto b8
	}
	bd = 0
b9:
	if bd != 0 {
		bc = S
		cH = bd
		goto b7
	}
	be = S
	goto ax
b8:
	bd = cK
	goto b9
R:
	fB = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l0)+68)), base.Ui32(int32(0)), base.Ui32(int32(1073741823))))
	if fB != 0 {
		goto ca
	}
cb:
	cN = 10
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if cN == fD {
		goto S
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bh == fE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bh + 1
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(cL)
cc:
	bi = l0 + 68
cd:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	fG = 0
	fH = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bi))), base.Ui32(bj), base.Ui32(fG)))
	if bj != fH {
		goto cd
	}
	if bj&1073741824 != 0 {
		goto ce
	}
cf:
	goto p
ay:
	if bf == 0 {
		goto R
	}
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw+52)+20))
	if fx != bf&1073741823 {
		goto R
	}
	goto az
o:
	m.StepsLeft = b - 1
	fA = Fn975(m, l0, cM)
	a = m.M
	b = m.StepsLeft
	goto p
ca:
	m.StepsLeft = b - 1
	fC = Fn1027(m, l0)
	a = m.M
	b = m.StepsLeft
	goto cb
S:
	m.StepsLeft = b - 1
	fF = Fn975(m, l0, cN)
	a = m.M
	b = m.StepsLeft
	goto cc
ce:
	fI = base.AtomicNotify(m, bi, int32(0), int32(1))
	goto cf
}
func Fn6802(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, cn, c, co, l, aV, cp, cq, aW, u, aX, aY, cr, cs, ct, cu int32
	var aZ, a0, cv, a1, a2, cw, cx, cy, cz, a3, cA, Z, aa, s, a4, cB int32
	var o, cC, cD, ab, cE, a5, ac, ad, cF, a6, ae, a7, cG, cH, j, cI int32
	var C, cJ, cK, cL, af, a8, ag, cM, cN, cO, ah, cP, cQ, D, cR, cS int32
	var a9, cT, cU, cV, v, cW, cX, ba, bb, ai, bc, cY, cZ, bd, c0, be int32
	var e, bf, c1, c2, c3, c4, bg, aj, c5, c6, E, c7, c8, bh, bi, ak int32
	var c9, da, bj, db, bk, al, bl, dc, dd, de, am, bm, an, df, dg, dh int32
	var ao, di, dj, F, dk, dl, bn, dm, dn, G, do, dp, dq, dr, ap, aq int32
	var bo, ds, p, bp, dt, du, dv, dw, dx, dy, dz, H, w, bq, br, dA int32
	var dB, dC, dD, dE, bs, dF, dG, dH, dI, dJ, dK, dL, I, J, ar, h int32
	var bt, dM, dN, dO, K, dP, dQ, dR, as, bu, at, dS, dT, dU, au, dV int32
	var dW, L, dX, dY, bv, dZ, d0, d1, x, d2, d3, bw, bx, av, by, d4 int32
	var d5, bz, d6, d7, d, bA, bB, d8, d9, bC, ea, N, eb, ec, ed, aw int32
	var bD, ax, ee, ef, eg, ay, eh, ei, O, ej, ek, bE, el, em, en, y int32
	var eo, ep, bF, bG, az, bH, eq, er, bI, es, bJ, et, eu, ev, ew, aA int32
	var bK, aB, ex, ey, ez, aC, eA, eB, P, eC, eD, bL, eE, eF, eG, Q int32
	var eH, aD, i, bM, eI, eJ, eK, R, eL, eM, eN, aE, bN, aF, eO, eP int32
	var eQ, aG, eR, eS, S, eT, eU, bO, eV, eW, eX, z, eY, eZ, bP, bQ int32
	var aH, bR, e0, e1, bS, e2, e3, bT, e4, e5, e6, e7, bU, aI, e8, e9 int32
	var T, fa, fb, bV, bW, aJ, fc, fd, bX, fe, bY, aK, bZ, ff, fg, fh int32
	var aL, b0, aM, fi, fj, fk, aN, fl, fm, U, fn, fo, b1, fp, fq, V int32
	var fr, fs, ft, fu, aO, aP, fv, fw, q, fx, b2, fy, fz, fA, fB, fC int32
	var fD, fE, fF, fG, W, fH, b3, fI, fJ, fK, fL, k, b4, fM, b5, fN int32
	var fO, fP, fQ, fR, fS, g, aQ, fT, b6, fU, b7, b8, fV, fW, b9, ca int32
	var fX, fY, r, f, fZ, f0, f1, f2, cb, f3, cc, f4, cd, A, f5, f6 int32
	var ce, cf, f7, cg, ch, f8, f9, ga, aR, gb, gc, aS, gd, ge, aT, gf int32
	var gg, gh, ci, gi, gj int32
	var B, cj, n, t, X, ck, cl, gk, aU, cm, gl int64
	_, _, _, _, _, _, _, _ = cH, cZ, dN, d5, d9, er, eJ, e1
	Y = 0
	cn = m.G0
	c = cn - 432
	m.G0 = c
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(co-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = l
	aV = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = aV
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 420
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = cp
	cq = m.G0
	aW = 16
	u = cq - aW
	m.G0 = u
	B = *(*int64)(unsafe.Add(a, uint32(l+aW)))
	if B&7 != 0 {
		s = Y
		goto b
	}
	aX = base.I32_wrap_i64(B)
	if base.B2i32(aX&96 == 0)|aX&16 != 0 {
		s = Y
		goto b
	}
	if base.B2i32(B&32 == 0) == 0 {
		goto S
	}
	if B&64 == 0 {
		goto T
	}
	if B&8 == 0 {
		goto U
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	cj = *(*int64)(unsafe.Add(a, uint32(l+48)))
	if cj&-4294967296 == -489626271744 {
		goto V
	}
	a0 = 0
W:
	m.StepsLeft = b - 1
	Fn5688(m, u+4, aZ, a0)
	a = m.M
	b = m.StepsLeft
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	if cv == 0 {
		goto X
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(aZ)+376))
	cw = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	if uint32(cw) <= uint32(a1) {
		goto Y
	}
	cx = *(*int32)(unsafe.Add(a, uint32(a2)+88))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx+a1*36)+1)))
	if cy&128 != 0 {
		s = 0
		goto b
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
	a3 = base.B2i32(cz&32 == 0)
Z:
	cA = *(*int32)(unsafe.Add(a, uint32(l+32)))
	Z = *(*int32)(unsafe.Add(a, uint32(cA)+40))
	if a3 != 0 {
		aa = Z
		goto z
	}
	if Z&16384 != 0 {
		s = 0
		goto b
	}
	aa = Z
z:
	s = base.B2i32(aa&256 == 0)
b:
	m.G0 = u + 16
	if s == 0 {
		goto aa
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c + 148
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = n
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = o
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o
	cC = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+156)) = uint8(cC)
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25432296
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = o
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = cB
	ab = c + 208
	cE = m.G0
	a5 = cE - 16
	m.G0 = a5
	*(*int64)(unsafe.Add(a, uint32(ab))) = n
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = n
	m.G0 = a5 + 16
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+252)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+244)) = t
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = ac
	ad = c + 304
	cF = m.G0
	a6 = cF - 16
	m.G0 = a6
	*(*int64)(unsafe.Add(a, uint32(ad))) = t
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = t
	m.G0 = a6 + 16
	X = 0
	*(*int64)(unsafe.Add(a, uint32(c)+348)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+340)) = X
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+412)) = uint8(ae)
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = ae
	m.StepsLeft = b - 1
	Fn4940(m, c+144, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6591(m, c+24)
	a = m.M
	b = m.StepsLeft
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if base.B2i32(a7 == 0)|base.B2i32(a7 != 2) != 0 {
		goto A
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if cG != 2 {
		goto A
	}
	m.StepsLeft = b - 1
	cH = Fn6593(m, c+24)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
B:
	gi = *(*int32)(unsafe.Add(a, uint32(c)+420))
	gj = *(*int32)(unsafe.Add(a, uint32(c)+424))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj
	m.G0 = c + 432
	m.StepsLeft = b
	return ci
Y:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8620896
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aY = 0
	cr = *(*int32)(unsafe.Add(a, uint32(l+32)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+41)))
	if cs&128 == aY {
		a3 = aY
		goto Z
	}
	s = Y
	goto b
T:
	ct = *(*int32)(unsafe.Add(a, uint32(l+32)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+40))
	aa = cu
	goto z
V:
	a0 = base.I32_wrap_i64(cj)
	goto W
aa:
	a4 = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 68, a4, 1)
	a = m.M
	b = m.StepsLeft
	ci = a4
	goto B
ad:
	j = c + 24
	cI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	C = cI
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch C {
	case 0:
		goto C
	case 1:
		goto ae
	default:
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if cJ == 0 {
		goto af
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j)+44))
	af = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a8 = af & 3
	if 2 <= uint32(a8) {
		goto ag
	}
	ah = af & -4
	cP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	if cP&1 != 0 {
		goto ah
	}
	D = ah
ai:
	cR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if cR&1 != 0 {
		goto aj
	}
	a9 = D
ak:
	cT = *(*int32)(unsafe.Add(a, uint32(a9+32)))
	v = cT
c:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(v)+40)))
	if cW&8 == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	cX = Fn6593(m, j)
	a = m.M
	b = m.StepsLeft
	ba = 0
	bb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bb == ba {
		C = ba
		goto k
	}
	ai = bb
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = 2
	cY = *(*int32)(unsafe.Add(a, uint32(j)+108))
	if base.B2i32(ai != bc)|base.B2i32(cY != bc) != 0 {
		C = ai
		goto k
	}
	m.StepsLeft = b - 1
	cZ = Fn6593(m, cX)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bd != 0 {
		ai = bd
		goto al
	}
	C = 0
	goto k
A:
	goto ad
am:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if c0 != 0 {
		goto an
	}
ao:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d7-16))) = -532575944704
	aT = 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25432296
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+412)))
	if 3 <= uint32(gf) {
		goto ac
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)+152))
	gh = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gh
	ci = aT
	goto B
C:
	goto am
ae:
	cU = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	v = cV
	goto c
af:
	cK = *(*int32)(unsafe.Add(a, uint32(j)+360))
	v = cK
	goto c
ap:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if a8 == 3 {
		goto ap
	}
	ag = af & -4
	cM = 0
	cN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)))))
	if cN&1 == cM {
		v = ag
		goto c
	}
	cO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)))))
	v = cO & -8
	goto c
ah:
	cQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	D = cQ & -8
	goto ai
aj:
	cS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	a9 = cS & -8
	goto ak
aq:
	m.StepsLeft = b - 1
	d = Fn6593(m, c+24)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bA == 0 {
		goto l
	}
	bB = bA
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bB != 2 {
		goto l
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if d8 != 2 {
		goto l
	}
	m.StepsLeft = b - 1
	d9 = Fn6593(m, d)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bC != 0 {
		bB = bC
		goto ar
	}
l:
	ea = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = ea
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch N {
	case 0:
		goto E
	case 1:
		goto as
	default:
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if eb == 0 {
		goto at
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aw = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	bD = aw & 3
	if 2 <= uint32(bD) {
		goto au
	}
	ay = aw & -4
	eh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)))))
	if eh&1 != 0 {
		goto av
	}
	O = ay
aw:
	ej = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	if ej&1 != 0 {
		goto ax
	}
	bE = O
ay:
	el = *(*int32)(unsafe.Add(a, uint32(bE+32)))
	y = el
d:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(y)+40)))
	if eo&8 == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	ep = Fn6593(m, d)
	a = m.M
	b = m.StepsLeft
	bF = 0
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bG == bF {
		N = bF
		goto m
	}
	az = bG
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = 2
	eq = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if base.B2i32(az != bH)|base.B2i32(eq != bH) != 0 {
		N = az
		goto m
	}
	m.StepsLeft = b - 1
	er = Fn6593(m, ep)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bI != 0 {
		az = bI
		goto az
	}
	N = 0
	goto m
an:
	be = c + 428
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = c + 24
	bf = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch c1 - 1 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	goto ao
n:
	if aq != 0 {
		goto aE
	}
aF:
	m.StepsLeft = b - 1
	h = Fn6593(m, c+24)
	a = m.M
	b = m.StepsLeft
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if base.B2i32(bt == 0)|base.B2i32(bt != 2) != 0 {
		goto F
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if dM != 2 {
		goto F
	}
	m.StepsLeft = b - 1
	dN = Fn6593(m, h)
	a = m.M
	b = m.StepsLeft
	goto aG
G:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aq = ap
	goto n
aB:
	dp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+40)))
	ap = int32(uint32(dr&4) >> 2)
	goto o
aC:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if c2 != 1 {
		ap = bf
		goto o
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	switch c3 {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
	de = *(*int32)(unsafe.Add(a, uint32(e)+44))
	am = *(*int32)(unsafe.Add(a, uint32(de)+12))
	bm = am & 3
	if 2 <= uint32(bm) {
		goto aJ
	}
	ao = am & -4
	di = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	if di&1 != 0 {
		goto aK
	}
	F = ao
aL:
	dk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	if dk&1 != 0 {
		goto aM
	}
	bn = F
aN:
	dm = *(*int32)(unsafe.Add(a, uint32(bn+32)))
	G = dm
p:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(G)+40)))
	aq = int32(uint32(do&4) >> 2)
	goto n
aH:
	dn = *(*int32)(unsafe.Add(a, uint32(e)+360))
	G = dn
	goto p
aI:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bg = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	if bg&2 != 0 {
		ap = bf
		goto o
	}
	aj = bg & -4
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)))))
	if c5&1 != 0 {
		goto aO
	}
	E = aj
aP:
	c7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	if c7&1 != 0 {
		goto aQ
	}
	bh = E
aR:
	bi = *(*int32)(unsafe.Add(a, uint32(bh+32)))
	ak = *(*int32)(unsafe.Add(a, uint32(bi)+48))
	if ak == 0 {
		goto G
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bi)+52))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(da)+20))
	db = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(db) <= uint32(bj) {
		goto G
	}
	bk = ak + 8
	if bk != 0 {
		goto aS
	}
	al = 4
aT:
	if al != 0 {
		goto aU
	}
	bl = 4
aV:
	dc = *(*int32)(unsafe.Add(a, uint32(bj<<2+bl)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(dc&-8)+4)))
	aq = base.B2i32(dd != 14)
	goto n
aO:
	c6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)))))
	E = c6 & -8
	goto aP
aQ:
	c8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	bh = c8 & -8
	goto aR
aS:
	al = bk
	goto aT
aU:
	bl = al
	goto aV
aW:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	if bm == 3 {
		goto aW
	}
	an = am & -4
	df = 0
	dg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)))))
	if dg&1 == df {
		G = an
		goto p
	}
	dh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)))))
	G = dh & -8
	goto p
aK:
	dj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	F = dj & -8
	goto aL
aM:
	dl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	bn = dl & -8
	goto aN
aE:
	bo = 0
	ds = m.G0
	p = ds - 16
	m.G0 = p
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch bp - 1 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	if ar != 0 {
		goto aq
	}
	goto aF
q:
	w = *(*int32)(unsafe.Add(a, uint32(be)))
	bq = 16
	ck = *(*int64)(unsafe.Add(a, uint32(w+bq)))
	cl = *(*int64)(unsafe.Add(a, uint32(H+bq)))
	if (ck^cl)&4294935319 != 0 {
		ar = bo
		goto H
	}
	if base.B2i32(ck&cl&32 == 0) == 0 {
		goto a0
	}
a1:
	if bp != 2 {
		goto a2
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dF = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if dF == 1 {
		goto a3
	}
	if bs != 1 {
		goto I
	}
a4:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	I = dK & -4
	J = w
r:
	ar = base.B2i32(I == J)
H:
	m.G0 = p + 16
	goto aZ
aX:
	dx = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+44))
	dz = *(*int32)(unsafe.Add(a, uint32(dy-16)))
	H = dz
	goto q
aY:
	dt = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if dt != 1 {
		dw = *(*int32)(unsafe.Add(a, uint32(e)+344))
		H = dw
		goto q
	}
	du = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+12))
	H = dv & -4
	goto q
a0:
	br = 32
	dA = *(*int32)(unsafe.Add(a, uint32(H+br)))
	dB = *(*int32)(unsafe.Add(a, uint32(w+br)))
	if dA != dB {
		ar = bo
		goto H
	}
	goto a1
a2:
	dC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+44))
	dE = *(*int32)(unsafe.Add(a, uint32(dD-16)))
	I = dE
	J = w
	goto r
I:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+344))
	I = dL
	J = w
	goto r
a3:
	switch bs {
	case 0, 7:
	case 1:
		goto a4
	default:
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = l0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c + 68
	dG = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = dG
	m.StepsLeft = b - 1
	dH = Fn4959(m, c+144, p)
	a = m.M
	b = m.StepsLeft
	dI = *(*int32)(unsafe.Add(a, uint32(be)))
	I = dH
	J = dI
	goto r
a5:
	dO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	K = dO
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch K {
	case 0:
		goto J
	case 1:
		goto a6
	default:
	}
	dP = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if dP == 0 {
		goto a7
	}
	dR = *(*int32)(unsafe.Add(a, uint32(h)+44))
	as = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	bu = as & 3
	if 2 <= uint32(bu) {
		goto a8
	}
	au = as & -4
	dV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)))))
	if dV&1 != 0 {
		goto a9
	}
	L = au
ba:
	dX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	if dX&1 != 0 {
		goto bb
	}
	bv = L
bc:
	dZ = *(*int32)(unsafe.Add(a, uint32(bv+32)))
	x = dZ
e:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+40)))
	if d2&8 == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	d3 = Fn6593(m, h)
	a = m.M
	b = m.StepsLeft
	bw = 0
	bx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bx == bw {
		K = bw
		goto s
	}
	av = bx
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 2
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if base.B2i32(av != by)|base.B2i32(d4 != by) != 0 {
		K = av
		goto s
	}
	m.StepsLeft = b - 1
	d5 = Fn6593(m, d3)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bz != 0 {
		av = bz
		goto bd
	}
	K = 0
	goto s
F:
	goto a5
be:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if d6 != 0 {
		goto aA
	}
	goto aD
J:
	goto be
a6:
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	x = d1
	goto e
a7:
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+360))
	x = dQ
	goto e
bf:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	if bu == 3 {
		goto bf
	}
	at = as & -4
	dS = 0
	dT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at)))))
	if dT&1 == dS {
		x = at
		goto e
	}
	dU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at)))))
	x = dU & -8
	goto e
a9:
	dW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)))))
	L = dW & -8
	goto ba
bb:
	dY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	bv = dY & -8
	goto bc
bg:
	es = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if es == 0 {
		goto f
	}
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = 0
	et = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch et - 1 {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	goto bg
E:
	goto bk
as:
	em = *(*int32)(unsafe.Add(a, uint32(d)+24))
	en = *(*int32)(unsafe.Add(a, uint32(em)+8))
	y = en
	goto d
at:
	ec = *(*int32)(unsafe.Add(a, uint32(d)+360))
	y = ec
	goto d
bl:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
au:
	if bD == 3 {
		goto bl
	}
	ax = aw & -4
	ee = 0
	ef = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)))))
	if ef&1 == ee {
		y = ax
		goto d
	}
	eg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)))))
	y = eg & -8
	goto d
av:
	ei = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)))))
	O = ei & -8
	goto aw
ax:
	ek = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	bE = ek & -8
	goto ay
bm:
	fw = m.G0
	q = fw - 16
	m.G0 = q
	fx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch fx - 1 {
	case 0:
		goto bn
	case 1:
		goto bo
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fv = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(fv-16))) = -532575944704
	aT = 1
	goto D
bp:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e3 == 0 {
		goto f
	}
	bT = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch e4 - 1 {
	case 0:
		goto bq
	case 1:
		goto br
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if aD != 0 {
		goto bs
	}
	goto bp
g:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+40)))
	aD = eH & 1
	goto t
bi:
	eF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	Q = eG
	goto g
bj:
	eu = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if eu != 1 {
		aD = bJ
		goto t
	}
	ev = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if ev != 1 {
		aD = bJ
		goto t
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aA = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	bK = aA & 3
	if 2 <= uint32(bK) {
		goto bt
	}
	aC = aA & -4
	eA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC)))))
	if eA&1 != 0 {
		goto bu
	}
	P = aC
bv:
	eC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if eC&1 != 0 {
		goto bw
	}
	bL = P
bx:
	eE = *(*int32)(unsafe.Add(a, uint32(bL+32)))
	Q = eE
	goto g
by:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	if bK == 3 {
		goto by
	}
	aB = aA & -4
	ex = 0
	ey = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB)))))
	if ey&1 == ex {
		Q = aB
		goto g
	}
	ez = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB)))))
	Q = ez & -8
	goto g
bu:
	eB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC)))))
	P = eB & -8
	goto bv
bw:
	eD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	bL = eD & -8
	goto bx
bs:
	m.StepsLeft = b - 1
	i = Fn6593(m, d)
	a = m.M
	b = m.StepsLeft
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if base.B2i32(bM == 0)|base.B2i32(bM != 2) != 0 {
		goto K
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if eI != 2 {
		goto K
	}
	m.StepsLeft = b - 1
	eJ = Fn6593(m, i)
	a = m.M
	b = m.StepsLeft
	goto bz
bA:
	eK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	R = eK
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch R {
	case 0:
		goto L
	case 1:
		goto bB
	default:
	}
	eL = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if eL == 0 {
		goto bC
	}
	eN = *(*int32)(unsafe.Add(a, uint32(i)+44))
	aE = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	bN = aE & 3
	if 2 <= uint32(bN) {
		goto bD
	}
	aG = aE & -4
	eR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)))))
	if eR&1 != 0 {
		goto bE
	}
	S = aG
bF:
	eT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	if eT&1 != 0 {
		goto bG
	}
	bO = S
bH:
	eV = *(*int32)(unsafe.Add(a, uint32(bO+32)))
	z = eV
h:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(z)+40)))
	if eY&8 == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	eZ = Fn6593(m, i)
	a = m.M
	b = m.StepsLeft
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bQ == bP {
		R = bP
		goto u
	}
	aH = bQ
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = 2
	e0 = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if base.B2i32(aH != bR)|base.B2i32(e0 != bR) != 0 {
		R = aH
		goto u
	}
	m.StepsLeft = b - 1
	e1 = Fn6593(m, eZ)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bS != 0 {
		aH = bS
		goto bI
	}
	R = 0
	goto u
K:
	goto bA
bJ:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e2 != 0 {
		goto bh
	}
	goto f
L:
	goto bJ
bB:
	eW = *(*int32)(unsafe.Add(a, uint32(i)+24))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	z = eX
	goto h
bC:
	eM = *(*int32)(unsafe.Add(a, uint32(i)+360))
	z = eM
	goto h
bK:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	if bN == 3 {
		goto bK
	}
	aF = aE & -4
	eO = 0
	eP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF)))))
	if eP&1 == eO {
		z = aF
		goto h
	}
	eQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF)))))
	z = eQ & -8
	goto h
bE:
	eS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)))))
	S = eS & -8
	goto bF
bG:
	eU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	bO = eU & -8
	goto bH
v:
	if aP != 0 {
		goto bm
	}
	goto f
M:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aP = aO
	goto v
bq:
	fs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+8))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+40)))
	aO = int32(uint32(fu&4) >> 2)
	goto w
br:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if e5 != 1 {
		aO = bT
		goto w
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	switch e6 {
	case 0:
		goto bL
	case 1:
		goto bM
	default:
	}
	fh = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aL = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	b0 = aL & 3
	if 2 <= uint32(b0) {
		goto bN
	}
	aN = aL & -4
	fl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)))))
	if fl&1 != 0 {
		goto bO
	}
	U = aN
bP:
	fn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	if fn&1 != 0 {
		goto bQ
	}
	b1 = U
bR:
	fp = *(*int32)(unsafe.Add(a, uint32(b1+32)))
	V = fp
x:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(V)+40)))
	aP = int32(uint32(fr&4) >> 2)
	goto v
bL:
	fq = *(*int32)(unsafe.Add(a, uint32(d)+360))
	V = fq
	goto x
bM:
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bU = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	if bU&2 != 0 {
		aO = bT
		goto w
	}
	aI = bU & -4
	e8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI)))))
	if e8&1 != 0 {
		goto bS
	}
	T = aI
bT:
	fa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	if fa&1 != 0 {
		goto bU
	}
	bV = T
bV:
	bW = *(*int32)(unsafe.Add(a, uint32(bV+32)))
	aJ = *(*int32)(unsafe.Add(a, uint32(bW)+48))
	if aJ == 0 {
		goto M
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bW)+52))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(fd)+20))
	fe = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(fe) <= uint32(bX) {
		goto M
	}
	bY = aJ + 8
	if bY != 0 {
		goto bW
	}
	aK = 4
bX:
	if aK != 0 {
		goto bY
	}
	bZ = 4
bZ:
	ff = *(*int32)(unsafe.Add(a, uint32(bX<<2+bZ)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff&-8)+4)))
	aP = base.B2i32(fg != 14)
	goto v
bS:
	e9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI)))))
	T = e9 & -8
	goto bT
bU:
	fb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	bV = fb & -8
	goto bV
bW:
	aK = bY
	goto bX
bY:
	bZ = aK
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	if b0 == 3 {
		goto b0
	}
	aM = aL & -4
	fi = 0
	fj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)))))
	if fj&1 == fi {
		V = aM
		goto x
	}
	fk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)))))
	V = fk & -8
	goto x
bO:
	fm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)))))
	U = fm & -8
	goto bP
bQ:
	fo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	b1 = fo & -8
	goto bR
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fH
	b3 = 0
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	m.StepsLeft = b - 1
	fK = Fn6436(m, fJ, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if fK == b3 {
		aS = b3
		goto N
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = fL
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+4)))
	if fM&48 != 0 {
		goto b3
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if fN != 25437567 {
		goto b4
	}
	fO = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+672))
	fQ = *(*int32)(unsafe.Add(a, uint32(b4)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if fP == fR {
		goto b5
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+9)))
	if fS != 0 {
		r = 0
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if g == 0 {
		r = g
		goto a
	}
	aQ = g & -1048576
	fT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if fT != 0 {
		r = g
		goto a
	}
	b6 = aQ - -64
	fU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b6+int32(uint32(g)>>6)&16380-256)))))
	b7 = int32(uint32(g) >> 3)
	if int32(uint32(fU)>>(uint(b7)%32))&1 != 0 {
		r = g
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	fV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b8)+8))))
	if fV != 0 {
		goto b6
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if fW == 1 {
		r = g
		goto a
	}
	b9 = 1
	ca = b7&131071 + b9
	fX = 0
	fY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b6+int32(uint32(ca)>>3)&32764-256)))))
	if int32(uint32(fY)>>(uint(ca)%32))&b9 == fX {
		r = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, g)
	a = m.M
	b = m.StepsLeft
	r = g
a:
	f = r
i:
	if f != 0 {
		goto b7
	}
b8:
	if f == 0 {
		goto b9
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(f)))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0)+4)))
	if f1&48 != 0 {
		goto O
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if f2 != 25436536 {
		goto O
	}
	cb = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 123, cb, 1)
	a = m.M
	b = m.StepsLeft
	aS = cb
N:
	gd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(gd))) = ge
	aT = aS
	goto D
j:
	m.G0 = q + 16
	goto b1
bn:
	fE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+44))
	fG = *(*int32)(unsafe.Add(a, uint32(fF-16)))
	W = fG
	goto j
bo:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	fy = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if fy == 1 {
		goto ca
	}
	if b2 != 1 {
		goto P
	}
cb:
	fB = *(*int32)(unsafe.Add(a, uint32(d)+44))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	W = fC & -4
	goto j
P:
	fD = *(*int32)(unsafe.Add(a, uint32(d)+344))
	W = fD
	goto j
ca:
	switch b2 {
	case 0, 7:
	case 1:
		goto cb
	default:
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = l0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d + 44
	fz = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = fz
	m.StepsLeft = b - 1
	fA = Fn4959(m, d+120, q)
	a = m.M
	b = m.StepsLeft
	W = fA
	goto j
b3:
	f = k
	goto i
b4:
	f = k
	goto i
b5:
	f = k
	goto i
b6:
	m.StepsLeft = b - 1
	Fn3537(m, g)
	a = m.M
	b = m.StepsLeft
	f = g
	goto i
b7:
	if k != f {
		k = f
		goto b2
	}
	goto b8
y:
	aS = 1
	goto N
b9:
	fZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(fZ-16))) = -532575944704
	goto y
O:
	f3 = *(*int32)(unsafe.Add(a, uint32(f+32)))
	cc = *(*int32)(unsafe.Add(a, uint32(f3)+40))
	if cc&256 != 0 {
		goto Q
	}
	if cc&16384 != 0 {
		goto cc
	}
cd:
	f4 = m.G0
	cd = 16
	A = f4 - cd
	m.G0 = A
	aU = *(*int64)(unsafe.Add(a, uint32(f+cd)))
	if base.B2i32(aU&32 == 0) == 0 {
		goto ce
	}
	if aU&64 == 0 {
		aR = 0
		goto R
	}
	if aU&8 == 0 {
		goto cf
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	cm = *(*int64)(unsafe.Add(a, uint32(f+48)))
	if cm&-4294967296 == -489626271744 {
		goto cg
	}
	cf = 0
ch:
	m.StepsLeft = b - 1
	Fn5688(m, A+4, ce, cf)
	a = m.M
	b = m.StepsLeft
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if f7 == 0 {
		goto ci
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ce)+376))
	f8 = *(*int32)(unsafe.Add(a, uint32(ch)+84))
	if uint32(f8) <= uint32(cg) {
		goto cj
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ch)+88))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9+cg*36)+1)))
	aR = int32(uint32(ga) >> 7)
R:
	m.G0 = A + 16
	if aR == 0 {
		goto ck
	}
Q:
	gb = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(gb-16))) = -532575944704
	goto y
ck:
	gc = *(*int32)(unsafe.Add(a, uint32(l1)))
	gl = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	*(*int64)(unsafe.Add(a, uint32(gc-16))) = gl | -498216206336
	goto y
cc:
	gk = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if gk&32 != 0 {
		goto Q
	}
	goto cd
cj:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8620896
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	f5 = *(*int32)(unsafe.Add(a, uint32(f+32)))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+41)))
	aR = int32(uint32(f6) >> 7)
	goto R
cg:
	cf = base.I32_wrap_i64(cm)
	goto ch
}
func Fn7188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aM, b, R, aN, e, S, T, U, B, aO, aP, aQ, i, V, aR, W int32
	var aS, aT, aU, aV, aW, aX, f, C, aY, X, aZ, Y, Z, a0, a1, aa int32
	var ab, a2, a3, k, h, a4, a5, a6, D, a7, ac, a8, a9, q, g, l int32
	var ba, j, r, ad, ae, af, ag, ah, n, bb, bc, E, bd, ai, aj, ak int32
	var o, d, al, be, v, am, F, an, ao, G, ap, aq, H, p, I, bf int32
	var bg, J, w, ar, bh, x, as, y, at, z, K, au, bi, bj, L, bk int32
	var N, av, A, s, bl, aw, bm, bn, ax, bo, bp, ay, bq, br, bs, bt int32
	var az, bu, bv, bw, bx, by, t, aA, bz, aB, bA, bB, aC, bC, aD, bD int32
	var bE, bF, bG, bH, aE, aF, O, bI, bJ, aG, bK, bL, aH, bM, bN, aI int32
	var u, bO, bP, aJ, P, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, aK int32
	var b0, b1, Q int32
	var aL, b2, b3 int64
	aM = m.G0
	b = aM - 368
	m.G0 = b
	if l1 == 0 {
		goto n
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if aL&-4294967296 != -498216206336 {
		goto o
	}
	B = base.I32_wrap_i64(aL)
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ == 25520392 {
		goto p
	}
	i = B
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if aR&48 != 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aS != 25437567 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+672))
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aU == aW {
		goto t
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(W)+9)))
	if aX != 0 {
		k = 0
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if f == 0 {
		k = f
		goto a
	}
	C = f & -1048576
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if aY != 0 {
		k = f
		goto a
	}
	X = C - -64
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(f)>>6)&16380-256)))))
	Y = int32(uint32(f) >> 3)
	if int32(uint32(aZ)>>(uint(Y)%32))&1 != 0 {
		k = f
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(C)+32))
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)+8))))
	if a0 != 0 {
		goto u
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if a1 == 1 {
		k = f
		goto a
	}
	aa = 1
	ab = Y&131071 + aa
	a2 = 0
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(ab)>>3)&32764-256)))))
	if int32(uint32(a3)>>(uint(ab)%32))&aa == a2 {
		k = f
		goto a
	}
	m.StepsLeft = c - 1
	Fn3593(m, f)
	a = m.M
	c = m.StepsLeft
	k = f
a:
	h = k
d:
	if h != 0 {
		goto v
	}
w:
	if h != 0 {
		goto x
	}
y:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = l0 + 12
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 356
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = a7
	m.StepsLeft = c - 1
	Fn11038(m, l0, 384, D, 3)
	a = m.M
	c = m.StepsLeft
	aK = D
z:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	Q = aK
g:
	m.G0 = b + 368
	m.StepsLeft = c
	return Q
n:
	R = 0
	aN = m.G0
	e = aN - 144
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1
	S = e + 96
	m.StepsLeft = c - 1
	Fn1068(m, S, e+32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	T = e + 48
	m.StepsLeft = c - 1
	Fn1068(m, T, e+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(e))) = 8431788
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	m.StepsLeft = c - 1
	Fn1069(m, l0, 2, e)
	a = m.M
	c = m.StepsLeft
	m.G0 = e + 144
	Q = R
	goto g
o:
	U = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 384, U, 3)
	a = m.M
	c = m.StepsLeft
	Q = U
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = l0 + 12
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 356
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 344
	q = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = q
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = b + 308
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = b + 320
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = b + 332
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = a9
	l = b + 296
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l
	ba = m.G0
	j = ba - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	r = j + 8
	m.StepsLeft = c - 1
	ad = Fn6707(m, l0, 8523187, 4, r)
	a = m.M
	c = m.StepsLeft
	if ad == g {
		n = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	m.StepsLeft = c - 1
	ae = Fn6707(m, l0, 8514814, 5, r)
	a = m.M
	c = m.StepsLeft
	if ae == 0 {
		n = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ae
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	m.StepsLeft = c - 1
	af = Fn6707(m, l0, 8396298, 6, r)
	a = m.M
	c = m.StepsLeft
	if af == 0 {
		n = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	m.StepsLeft = c - 1
	ag = Fn6707(m, l0, 8497014, 3, r)
	a = m.M
	c = m.StepsLeft
	if ag == 0 {
		n = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = ag
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	m.StepsLeft = c - 1
	ah = Fn6707(m, l0, 8508224, 4, r)
	a = m.M
	c = m.StepsLeft
	if ah == 0 {
		n = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = ah
	n = 1
b:
	m.G0 = j + 16
	if n == 0 {
		P = g
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+364))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+16)))
	E = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 192 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	ai = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ai
	aj = b + 232
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aj
	ak = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bd
	o = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if 9 <= uint32(o) {
		goto A
	}
	N = o
B:
	if N != 0 {
		goto C
	}
D:
	O = 0
	bI = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	m.StepsLeft = c - 1
	aG = Fn1191(m, l0, bI, bJ, O)
	a = m.M
	c = m.StepsLeft
	if aG == O {
		u = O
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aG) | -498216206336
	u = 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 8637672
	bO = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aJ == aj {
		P = u
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, aJ)
	a = m.M
	c = m.StepsLeft
	P = u
i:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+344))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(b)+320))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(b)+308))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(b)+296))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	aK = P
	goto z
p:
	ac = B
	goto h
r:
	h = i
	goto d
s:
	h = i
	goto d
t:
	h = i
	goto d
u:
	m.StepsLeft = c - 1
	Fn3537(m, f)
	a = m.M
	c = m.StepsLeft
	h = f
	goto d
v:
	if h != i {
		i = h
		goto q
	}
	goto w
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 == 25520392 {
		ac = h
		goto h
	}
	goto y
A:
	d = b + 208
	al = b + 232
	if o == 1 {
		goto E
	}
F:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = 1
	if o == am {
		goto G
	}
	G = o + v
	if base.B2i32(uint32(G) < uint32(o))|base.B2i32(134217727 < uint32(G)) != 0 {
		H = 0
		goto j
	}
	ap = 1
	aq = 3
	H = int32(uint32(ap<<(uint(0-base.I32_clz(G<<(uint(aq)%32)-ap))%32)) >> (uint(aq) % 32))
j:
	p = H
k:
	if p == 0 {
		goto H
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bg != al {
		goto I
	}
	J = p
J:
	m.StepsLeft = c - 1
	w = Fn163(m, d, J)
	a = m.M
	c = m.StepsLeft
	if w != 0 {
		goto K
	}
L:
	L = base.B2i32(w != 0)
l:
	if L == 0 {
		u = g
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)+28))
	N = bk
	goto B
I:
	m.StepsLeft = c - 1
	y = Fn163(m, d, p)
	a = m.M
	c = m.StepsLeft
	if y != 0 {
		goto M
	}
N:
	L = base.B2i32(y != 0)
	goto l
E:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if be == al {
		J = 16
		goto J
	}
	goto F
G:
	if v == 0 {
		H = am
		goto j
	}
	if 134217727 < uint32(v) {
		p = 0
		goto k
	}
	F = 1
	an = v << (uint(F) % 32)
	ao = an << 3
	p = base.B2i32(7 < uint32(F<<(uint(0-base.I32_clz(ao-F))%32)-ao)) | an
	goto k
H:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I&1 != 0 {
		goto O
	}
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+74)) = uint8(bf)
P:
	L = 0
	goto l
O:
	m.StepsLeft = c - 1
	Fn6732(m, I&-2)
	a = m.M
	c = m.StepsLeft
	goto P
K:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = 0
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	as = x + ar
	if !(uint32(as) < uint32(ar+bh<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
		goto L
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(x+w))) = b2
	x = x + 8
	goto Q
M:
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = 0
	K = at
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	au = z + at
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(au) < uint32(K+bi<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, K)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
		goto N
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(z+y))) = b3
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = z + 8
	K = bj
	goto R
e:
	u = 0
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25362088
	bM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aI == A {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, aI)
	a = m.M
	c = m.StepsLeft
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25362088
	bK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	aH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aH == A {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, aH)
	a = m.M
	c = m.StepsLeft
	goto e
C:
	av = *(*int32)(unsafe.Add(a, uint32(E)+24))
	A = b - -64
	s = av
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25362088
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	bn = *(*int32)(unsafe.Add(a, uint32(s+4)))
	m.StepsLeft = c - 1
	ax = Fn6724(m, l0, bm, bn)
	a = m.M
	c = m.StepsLeft
	if ax == aw {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ay = bo + bp<<4
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[8])))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+1212))
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(ay))) = base.I64_extend_i32_u(ax) | -489626271744
	bt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	az = bt + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	bu = *(*int32)(unsafe.Add(a, uint32(s+12)))
	switch bu {
	case 0:
		goto U
	case 1:
		t = b + 316
		goto c
	case 2:
		goto V
	case 3:
		goto W
	case 4:
		goto X
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8604752
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	goto D
c:
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if aA == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aB = bz + az<<4
	bA = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(aB))) = base.I64_extend_i32_u(aA) | -489626271744
	bB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bB + 1
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	bC = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bC)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	m.StepsLeft = c - 1
	aD = Fn5438(m, l0, b+40, b+8)
	a = m.M
	c = m.StepsLeft
	if aD == aC {
		goto S
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+212))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(bD+bE<<3))) = base.I64_extend_i32_u(aD) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25362088
	bF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bF + 1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A != aE {
		goto Z
	}
aa:
	aF = s + 20
	if aF != av+N*20 {
		s = aF
		goto T
	}
	goto Y
U:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[8])))
	t = by + 2120
	goto c
X:
	t = b + 340
	goto c
W:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[8])))
	t = bw + 732
	goto c
V:
	t = b + 328
	goto c
Z:
	m.StepsLeft = c - 1
	Fn1062(m, aE)
	a = m.M
	c = m.StepsLeft
	goto aa
}
func Fn7733(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, a7, b, a8, a9, ba, ah, bb, bc, ai, aj, bd, g, ak, J, al int32
	var d, q, am, be, bf, bg, K, bh, bi, bj, an, bk, ao, bl, L, ap int32
	var N, bm, bn, aq, bo, bp, O, ar, bq, br, bs, bt, y, P, bu, as int32
	var Q, e, r, bv, bw, bx, R, by, bz, bA, at, bB, au, bC, S, bD int32
	var av, bE, bF, T, bG, bH, bI, bJ, i, bK, bL, z, bM, bN, bO, bP int32
	var bQ, U, bR, aw, bS, j, bT, bU, bV, V, W, ax, f, k, bW, n int32
	var bX, bY, bZ, X, b0, b1, b2, ay, b3, az, b4, A, b5, b6, b7, b8 int32
	var b9, aA, Y, ca, cb, cc, aB, aC, cd, ce, aD, cf, cg, l, s, h int32
	var B, aE, t, aF, aG, ch, aH, ci, cj, ck, Z, aa, aI, aJ, ab, aK int32
	var aL, cl, aM, aN, aO, C, cm, aP, aQ, aR, aS, aT, aU, cn, co, aV int32
	var cp, aW, cq, cr, D, aX, aY, aZ, cs, ct, cu, ac, E, ad, a0, cv int32
	var F, cw, cx, cy, cz int32
	var cA, u, G, cB, cC, a1, cD, x, o, ae, a2, a3, cE, cF, p, a4 int64
	var af, ag, cG, a5, cH, cI, a6 int64
	var v, H, w float64
	_ = b5
	I = 0
	a7 = m.G0
	b = a7 - 224
	m.G0 = b
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cA = *(*int64)(unsafe.Add(a, uint32(a8-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+92)) = uint32(cA)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0 + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ah = 56
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + ah | 4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25531660
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + ah
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bc != 0 {
		goto p
	}
	ai = 8637704
q:
	aj = b + 72
	m.StepsLeft = c - 1
	bd = Fn7571(m, l0, ai, aj)
	a = m.M
	c = m.StepsLeft
	if bd == 0 {
		F = I
		goto g
	}
	m.StepsLeft = c - 1
	g = Fn7693(m, l0, b+92)
	a = m.M
	c = m.StepsLeft
	if g == 0 {
		F = I
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 34359738368
	ak = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if uint64(u) <= 18446743536838639615 {
		goto r
	}
	if u&-4294967296 != -493921239040 {
		goto h
	}
	y = base.I32_wrap_i64(u)
	P = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if 2 < uint32(P) {
		goto h
	}
	if P == 0 {
		goto s
	}
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(y)+8)))
	if P == 2 {
		goto t
	}
	x = a1
u:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bu&8 != 0 {
		goto v
	}
	if x < 0 {
		goto h
	}
	o = x
n:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = as
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = b + 208
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if bv <= as {
		goto w
	}
e:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if 0 < bE {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	if T != 0 {
		goto y
	}
z:
	bH = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(bH)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
a:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	switch cd {
	case 0:
		goto A
	default:
	case 2:
		goto B
	case 4:
		goto C
	case 6:
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	m.G0 = b + 224
	m.StepsLeft = c
	return F
p:
	ai = bb
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint64(u) < 18446743528248705024 {
		goto E
	}
	v = base.F64_convert_i32_s(base.I32_wrap_i64(u))
F:
	al = base.F64_eq(v, v)
	if al != 0 {
		goto G
	}
	H = math.Float64frombits(uint64(0x7ff0000000000001))
H:
	d = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = b + 208
	am = 0
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if be <= am {
		goto I
	}
f:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if 0 < bo {
		goto J
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+217)) = ar
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(bq)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = v
	if O != 0 {
		goto K
	}
L:
	bs = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(bs)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	goto a
E:
	v = base.F64_reinterpret_i64(u)
	goto F
G:
	H = v
	goto H
I:
	if J == 0 {
		goto M
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if bf != 1313231360 {
		goto N
	}
	if d == 0 {
		goto O
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg != 1178881536 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(d)+348)) = 0
	K = 0
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = K
	*(*uint8)(unsafe.Add(a, uint32(d)+328)) = uint8(K)
	bh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bi = base.I32_div_s(bh, int32(2))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if bj != 0 {
		goto Q
	}
	an = 20
R:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = an
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+368)))
	if bk == 1 {
		goto S
	}
T:
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+328)) = uint16(L)
	G = 0
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+336)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+356)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = L
	if base.I64_reinterpret_f64(H) < G {
		goto U
	}
	w = H
	N = am
V:
	if base.F64_ne(w, w) != 0 {
		goto W
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(w)&9223372036854775807) {
		goto X
	}
	if base.F64_eq(w, float64(0)) != 0 {
		goto i
	}
	aq = d + 312
	m.StepsLeft = c - 1
	Fn9530(m, aq, w)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9517(m, aq)
	a = m.M
	c = m.StepsLeft
i:
	m.StepsLeft = c - 1
	Fn9548(m, J+8, d+24, q)
	a = m.M
	c = m.StepsLeft
	goto f
M:
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto f
N:
	*(*int32)(unsafe.Add(a, uint32(q))) = 3
	goto f
O:
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(q))) = 3
	goto f
Q:
	an = bi
	goto R
S:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if ao != 25542640 {
		goto Y
	}
Z:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(bl)
	goto T
Y:
	m.StepsLeft = c - 1
	Fn1062(m, ao)
	a = m.M
	c = m.StepsLeft
	goto Z
U:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+328)) = uint8(ap)
	w = base.F64_neg(H)
	N = ap
	goto V
W:
	bm = N | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+328)) = uint8(bm)
	goto i
X:
	bn = N | 2
	*(*uint8)(unsafe.Add(a, uint32(d)+328)) = uint8(bn)
	goto i
J:
	bp = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(bp)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	goto a
aa:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cC
	m.StepsLeft = c - 1
	Fn2211(m, b+96, O, b+8, al&base.B2i32(base.I64_reinterpret_f64(v) < 0), bt&1, b+108)
	a = m.M
	c = m.StepsLeft
	goto a
K:
	br = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if br == 1178881536 {
		goto aa
	}
	goto L
h:
	bJ = m.G0
	i = bJ - 16
	m.G0 = i
	p = *(*int64)(unsafe.Add(a, uint32(aj)))
	a4 = p & -4294967296
	if a4 == -541165879296 {
		goto ab
	}
	if uint64(p) <= 18446743528248705023 {
		goto ac
	}
	if a4 == -493921239040 {
		goto ad
	}
	U = base.I32_wrap_i64(p)
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bR&16 != 0 {
		j = U
		goto c
	}
	aw = U
ae:
	m.StepsLeft = c - 1
	bS = Fn5955(m, aw, l0)
	a = m.M
	c = m.StepsLeft
	j = bS
c:
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	if j == 0 {
		goto af
	}
	m.StepsLeft = c - 1
	Fn7570(m, b+184, b+204, l0)
	a = m.M
	c = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bU == 0 {
		goto ag
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = base.I32_wrap_i64(af)
	f = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = b + 208
	bW = m.G0
	n = bW - 16
	m.G0 = n
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if V < bX {
		goto d
	}
	if W == 0 {
		goto ah
	}
	bY = *(*int32)(unsafe.Add(a, uint32(W)))
	if bY != 1313231360 {
		goto ai
	}
	if f == 0 {
		goto aj
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bZ != 1178881536 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(f)+348)) = 0
	X = 0
	*(*int32)(unsafe.Add(a, uint32(f)+304)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = X
	*(*uint8)(unsafe.Add(a, uint32(f)+328)) = uint8(X)
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b1 = base.I32_div_s(b0, int32(2))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if b2 != 0 {
		goto al
	}
	ay = 20
am:
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = ay
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+368)))
	if b3 == 1 {
		goto an
	}
ao:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(f)+356)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = A
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(f)+336)) = ag
	*(*uint8)(unsafe.Add(a, uint32(f)+329)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(f)+320)) = ag
	*(*int64)(unsafe.Add(a, uint32(f)+360)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = base.I32_wrap_i64(int64(uint64(af) >> 32))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ax
	cG = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = cG
	m.StepsLeft = c - 1
	b5 = Fn9532(m, f+312, n, k)
	a = m.M
	c = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if A < b6 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn9548(m, W+8, f+24, k)
	a = m.M
	c = m.StepsLeft
d:
	m.G0 = n + 16
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if 0 < b7 {
		goto ap
	}
	if 4294967296 <= uint64(af) {
		goto aq
	}
	aA = V
ar:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	if Y != 0 {
		goto as
	}
at:
	cb = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(cb)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
j:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aC
	if aB == aC {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, aB)
	a = m.M
	c = m.StepsLeft
	goto a
s:
	o = 0
	goto n
t:
	cD = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	x = cD<<32 | a1
	goto u
v:
	if 9223372036854775808 < uint64(x) {
		goto h
	}
	o = 0 - x
	goto n
w:
	if Q == 0 {
		goto au
	}
	bw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bw != 1313231360 {
		goto av
	}
	if e == 0 {
		goto aw
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bx != 1178881536 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(e)+348)) = 0
	R = 0
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = R
	*(*uint8)(unsafe.Add(a, uint32(e)+328)) = uint8(R)
	by = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bz = base.I32_div_s(by, int32(2))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if bA != 0 {
		goto ay
	}
	at = 20
az:
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = at
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+368)))
	if bB == 1 {
		goto aA
	}
aB:
	S = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+328)) = uint16(S)
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(e)+320)) = ae
	*(*int64)(unsafe.Add(a, uint32(e)+336)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = S
	*(*int64)(unsafe.Add(a, uint32(e)+356)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+364)) = S
	if 9223372036854775809 <= uint64(o) {
		goto aC
	}
	if o == 0 {
		goto aD
	}
	a2 = o
aE:
	av = e + 312
	m.StepsLeft = c - 1
	Fn9518(m, av, a2)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9517(m, av)
	a = m.M
	c = m.StepsLeft
aD:
	m.StepsLeft = c - 1
	Fn9548(m, Q+8, e+24, r)
	a = m.M
	c = m.StepsLeft
	goto e
au:
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	goto e
av:
	*(*int32)(unsafe.Add(a, uint32(r))) = 3
	goto e
aw:
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	goto e
ax:
	*(*int32)(unsafe.Add(a, uint32(r))) = 3
	goto e
ay:
	at = bz
	goto az
aA:
	au = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if au != 25542640 {
		goto aF
	}
aG:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+368)) = uint8(bC)
	goto aB
aF:
	m.StepsLeft = c - 1
	Fn1062(m, au)
	a = m.M
	c = m.StepsLeft
	goto aG
aC:
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+328)) = uint8(bD)
	a2 = 0 - o
	goto aE
x:
	bF = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(bF)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	goto a
aH:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	cE = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cF
	m.StepsLeft = c - 1
	Fn2211(m, b+96, T, b+24, base.I32_wrap_i64(int64(uint64(o)>>63)), bI&1, b+108)
	a = m.M
	c = m.StepsLeft
	goto a
y:
	bG = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if bG == 1178881536 {
		goto aH
	}
	goto z
ab:
	m.StepsLeft = c - 1
	bK = Fn1778(m, l0, base.I32_wrap_i64(p), 0)
	a = m.M
	c = m.StepsLeft
	j = bK
	goto c
ac:
	if p == int64(-9223372036854775807-1) {
		goto aI
	}
	m.StepsLeft = c - 1
	z = Fn1790(m, l0, base.F64_reinterpret_i64(p), 10)
	a = m.M
	c = m.StepsLeft
	if z == 0 {
		goto aJ
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bM&16 == 0 {
		aw = z
		goto ae
	}
	j = z
	goto c
aI:
	m.StepsLeft = c - 1
	bL = Fn5977(m, l0, 8578956, 2, 0)
	a = m.M
	c = m.StepsLeft
	j = bL
	goto c
aJ:
	j = 0
	goto c
ad:
	*(*uint32)(unsafe.Add(a, uint32(i)+12)) = uint32(p)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l0 + 32
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bN
	m.StepsLeft = c - 1
	bO = Fn5390(m, l0, i+12, 10)
	a = m.M
	c = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	j = bO
	goto c
af:
	bT = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(bT)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	goto a
ag:
	bV = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(bV)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	goto j
ah:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(k))) = 3
	goto d
aj:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto d
ak:
	*(*int32)(unsafe.Add(a, uint32(k))) = 3
	goto d
al:
	ay = b1
	goto am
an:
	az = *(*int32)(unsafe.Add(a, uint32(f)+360))
	if az != 25542640 {
		goto aK
	}
aL:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+368)) = uint8(b4)
	goto ao
aK:
	m.StepsLeft = c - 1
	Fn1062(m, az)
	a = m.M
	c = m.StepsLeft
	goto aL
ap:
	b8 = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(b8)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	goto j
aq:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	aA = base.B2i32(b9 == 45)
	goto ar
aM:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	cH = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cI
	m.StepsLeft = c - 1
	Fn2211(m, b+96, Y, b+40, aA, cc&1, b+108)
	a = m.M
	c = m.StepsLeft
	goto j
as:
	ca = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if ca == 1178881536 {
		goto aM
	}
	goto at
k:
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ak != a0 {
		goto aN
	}
aO:
	if E == 0 {
		F = I
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(cv-16))) = base.I64_extend_i32_u(E) | -498216206336
	F = 1
	goto g
A:
	l = 0
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	s = base.I32_wrap_i64(a6)
	h = base.I32_wrap_i64(int64(uint64(a6) >> 32))
	if s != 0 {
		goto aP
	}
	B = 2
aQ:
	if uint32(h) <= 15 {
		goto aR
	}
	m.StepsLeft = c - 1
	cn = Fn330(m, B, h)
	a = m.M
	c = m.StepsLeft
	if cn != 0 {
		goto l
	}
	if uint32(h) < 1073741823 {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = co + aV
	m.StepsLeft = c - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	c = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cp - aV
	aW = l
aS:
	D = aW
o:
	aX = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = D
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aY
	if D == 0 {
		ac = aY
		E = l
		ad = aX
		goto k
	}
	aZ = 0
	m.StepsLeft = c - 1
	cs = Fn7692(m, l0, b+216, b+108, aZ, aZ, 0)
	a = m.M
	c = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, uint32(b)+208))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ac = cu
	E = cs
	ad = ct
	goto k
m:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 208
	ac = cg
	E = 0
	ad = l0 + 24
	goto k
B:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	goto m
D:
	if l0 != 0 {
		goto aT
	}
aU:
	goto m
C:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto m
aT:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ce + aD
	m.StepsLeft = c - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	c = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cf - aD
	goto aU
aP:
	B = s
	goto aQ
l:
	m.StepsLeft = c - 1
	cr = Fn5975(m, l0, s, h, l)
	a = m.M
	c = m.StepsLeft
	D = cr
	goto o
b:
	m.StepsLeft = c - 1
	cq = Fn5976(m, l0, s, h, l)
	a = m.M
	c = m.StepsLeft
	D = cq
	goto o
aR:
	if h == 0 {
		goto l
	}
	aE = h & 3
	if 4 <= uint32(h) {
		goto aV
	}
	aI = l
	aJ = l
aW:
	ab = B + aJ<<1
	aK = aI
	aL = aE
aX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	aM = cl | aK
	aN = aL - 1
	if aN != 0 {
		ab = ab + 2
		aK = aM
		aL = aN
		goto aX
	}
	aO = aM
aY:
	if uint32(aO&65535) <= 255 {
		goto l
	}
	if 2 < uint32(h) {
		goto b
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[9])))
	if h == 1 {
		goto aZ
	}
	if 127 < uint32(C) {
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[46]))))
	if aQ == 255 {
		goto b
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	if 127 < uint32(aR) {
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[46]))))
	if aS == 255 {
		goto b
	}
	aT = aP + aQ<<8 + aS<<2
a0:
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU != 0 {
		aW = aU
		goto aS
	}
	goto b
aV:
	t = B
	aF = l
	aG = l
a1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(t+6))))
	aH = 4
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(t+aH))))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(t+2))))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	Z = ch | (ci | (cj | (ck | aF)))
	aa = aG + aH
	if h&12 != aa {
		t = t + 8
		aF = Z
		aG = aa
		goto a1
	}
	if aE == 0 {
		aO = Z
		goto aY
	}
	aI = Z
	aJ = aa
	goto aW
aZ:
	if 255 < uint32(C) {
		goto b
	}
	aT = aP + C<<2 + 16384
	goto a0
aN:
	m.StepsLeft = c - 1
	Fn1062(m, a0)
	a = m.M
	c = m.StepsLeft
	goto aO
}
func Fn7781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, l, f, v, aY, W, w, X, Y, aZ, D, a0, a1, a2, n, Z int32
	var h, aa, x, ab, y, E, a3, o, ac, F, a4, z, G, ad, ae, af int32
	var a5, a6, ag, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, r, A, d int32
	var H, c, bh, bi, bj, ah, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, ai, e, bz, aj, I, bA, bB, bC, bD, ak, bE int32
	var bF, bG, B, al, am, bH, J, an, k, s, ao, ap, aq, ar, as, at int32
	var au, bI, bJ, i, j, K, L, N, av, aw, ax, O, ay, P, az, aA int32
	var aB, aC, bK, aD, bL, bM, bN, aE, bO, bP, aF, p, aG, aH, aI, aJ int32
	var bQ, g, aK, bR, Q, t, aL, aM, R, aN, aO, aP, aQ, aR, bS, aS int32
	var aT, bT, aU, bU, S, T, U, bV, aV, bW, bX, u int32
	var bY, C, bZ, b0, aW, aX int64
	var q float64
	V = 0
	l = m.G0
	f = l + -64
	m.G0 = f
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(v-5) < 11 {
		goto j
	}
	switch v {
	case 0:
		goto o
	case 1, 3:
		goto j
	case 2, 4:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = f - -64
	m.StepsLeft = b
	return u
f:
	U = 0
	if h == U {
		u = U
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = 1
	bW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bV))), base.Ui32(aV)))
	if bW == aV {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	u = U
	goto e
k:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606891
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8606891
	base.Wasm_trap_unreachable()
	for {
	}
g:
	u = 1
	goto e
j:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aY < 1873 {
		goto t
	}
	W = 13
u:
	if v == 13 {
		goto v
	}
	w = v
w:
	X = base.I32_extend8_s(w)
	Y = X << 2
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[47])))
	bY = *(*int64)(unsafe.Add(a, uint32(aZ)))
	if 8589934592 <= uint64(bY) {
		goto x
	}
	p = V
y:
	switch w {
	case 0, 2, 4:
		g = 25534840
		goto b
	case 1:
		goto z
	case 3:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	case 8:
		goto E
	case 9:
		goto F
	case 10, 11, 12:
		goto G
	case 13:
		goto H
	case 14:
		goto I
	case 15:
		goto J
	default:
		goto k
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l3))) = -523986010112
	goto g
o:
	*(*int64)(unsafe.Add(a, uint32(l3))) = -523986010112
	goto g
t:
	W = 7
	goto u
v:
	w = W
	goto w
x:
	D = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[48])))
	a0 = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[49])))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[50]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[51]))))
	m.StepsLeft = b - 1
	n = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = x >> 31
	if 300001 <= uint32(x^ab-ab) {
		goto M
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b - 1
	Fn362(m, l+-48, x, be, bf, h)
	a = m.M
	b = m.StepsLeft
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if bg == 0 {
		goto N
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if r == 0 {
		goto f
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = A
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	d = l + -48
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 53
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 54
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l + -16
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 7
	H = m.G0
	c = H + -64
	m.G0 = c
	bh = *(*int32)(unsafe.Add(a, uint32(r)+16))
	m.StepsLeft = b - 1
	Fn348(m, H+-28, bh+8, r)
	a = m.M
	b = m.StepsLeft
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	if bi == 2 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bj
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b0
	aW = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aW
	ah = 0
	if base.I32_wrap_i64(aW)&255 == ah {
		e = ah
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if bk == 0 {
		e = 1
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if bl == 0 {
		e = 2
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if bm == 0 {
		e = 3
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if bn == 0 {
		e = 4
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if bo == 0 {
		e = 5
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if bp == 0 {
		e = 6
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if bq == 0 {
		e = 7
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if br == 0 {
		e = 8
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if bs == 0 {
		e = 9
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if bt == 0 {
		e = 10
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if bu == 0 {
		e = 11
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if bv == 0 {
		e = 12
		goto a
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if bw == 0 {
		e = 13
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if bx == 0 {
		e = 14
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if by != 0 {
		goto O
	}
	ai = 15
P:
	e = ai
a:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bz != 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = aj + e
	bA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bA) < uint32(I) {
		goto Q
	}
	ak = aj
R:
	if e != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
h:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	m.T0[bG].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = c - -64
	B = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = B
	al = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[47])))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if am != 0 {
		goto U
	}
V:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, 0, 1)
	a = m.M
	b = m.StepsLeft
	aB = V
	aC = 0
W:
	bK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aD = 1
	bL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bK))), base.Ui32(aD)))
	if bL == aD {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto Z
	}
aa:
	aF = 0
	if aC == aF {
		u = aF
		goto e
	}
	p = aB
	goto y
ab:
	aa = 4
	m.StepsLeft = b - 1
	Fn193(m, aa, aa)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = a0
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Z
	*(*uint8)(unsafe.Add(a, uint32(n)+9)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(n))) = 4294967297
	m.StepsLeft = b - 1
	h = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if h == Z {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	goto L
M:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = C
	y = l + -48
	q = base.F64_convert_i32_s(x)
	E = 0
	a3 = m.G0
	o = a3 - 16
	m.G0 = o
	if base.B2i32(base.F64_ge(q, float64(-2.147483648e+09)) == E)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(q)&9223372036854775807))|(base.B2i32(base.F64_le(q, float64(2.147483647e+09)) == E)|base.F64_ne(q, base.F64_trunc(q))) == E {
		goto ac
	}
	a8 = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if a8&1 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	a9 = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, _consts[52])) = 6
	*(*int64)(unsafe.Add(a, _consts[53])) = 94489280506
	ba = 101
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(ba)
	*(*int32)(unsafe.Add(a, _consts[55])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[56])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[57])) = 9
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
l:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	m.StepsLeft = b - 1
	Fn10886(m, q, o+4)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(bb+bc))) = uint8(bd)
ad:
	m.G0 = o + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f))) = 8464644
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, f, 1)
	a = m.M
	b = m.StepsLeft
	goto f
ac:
	ac = l + -17
	F = base.I32_trunc_sat_f64_s(q)
	if 0 <= F {
		goto ae
	}
	a4 = 45
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(a4)
	z = 0 - F
	G = l + -47
af:
	ad = ac - G
	if ad <= 9 {
		goto ag
	}
ah:
	m.StepsLeft = b - 1
	a6 = Fn622(m, G, z)
	a = m.M
	b = m.StepsLeft
	ag = a6
ai:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(a7)
	goto ad
ae:
	z = F
	G = y
	goto af
ag:
	ae = 1
	af = int32(uint32((32-base.I32_clz(z|ae))*1233) >> 12)
	a5 = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[59])))
	if ad < af-base.B2i32(uint32(z) < uint32(a5))+ae {
		ag = ac
		goto ai
	}
	goto ah
N:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto f
O:
	ai = 16
	goto P
aj:
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bF)
	goto h
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	bC = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, d, I)
	a = m.M
	b = m.StepsLeft
	if bC == 0 {
		goto aj
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = bD
	goto R
S:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, bE+ak, H+-56, e)
	goto T
U:
	bH = *(*int32)(unsafe.Add(a, uint32(al)))
	J = bH
	an = am << 2
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(J)))
	s = 2
	switch w - 1 {
	case 0:
		i = 8521379
		j = s
		goto c
	case 1, 3:
		goto al
	case 2, 7:
		goto am
	case 4:
		goto an
	case 5:
		goto ao
	case 6:
		goto ap
	case 8:
		goto aq
	case 9, 10, 11:
		goto ar
	case 12:
		goto as
	case 13:
		goto at
	default:
	}
	if k != 0 {
		goto au
	}
	as = 3
av:
	if k != 0 {
		goto aw
	}
	at = 8533223
ax:
	i = at
	j = as
c:
	if j != B {
		goto m
	}
	K = 0
	if B == K {
		P = K
		goto n
	}
	L = l + -16
	N = i
	av = B
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aw == ax {
		goto az
	}
	P = aw - ax
n:
	if P != 0 {
		goto m
	}
	aB = k
	aC = 1
	goto W
as:
	if 7 <= uint32(k) {
		goto s
	}
	au = k << 2
	bI = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[60])))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[61])))
	i = bI
	j = bJ
	goto c
at:
	i = 8467428
	j = s
	goto c
ar:
	if k != 0 {
		goto aA
	}
	ar = 8491920
aB:
	i = ar
	j = s
	goto c
aq:
	i = 8537290
	j = 5
	goto c
ap:
	if k != 0 {
		goto aC
	}
	ap = 2
aD:
	if k != 0 {
		goto aE
	}
	aq = 8521376
aF:
	i = aq
	j = ap
	goto c
ao:
	i = 8537648
	j = s
	goto c
an:
	if k != 0 {
		goto aG
	}
	ao = 8478639
aH:
	i = ao
	j = s
	goto c
am:
	i = 8478639
	j = s
	goto c
al:
	i = 8637602
	j = 0
	goto c
aG:
	ao = 8537648
	goto aH
aC:
	ap = 3
	goto aD
aE:
	aq = 8521045
	goto aF
aA:
	ar = 8491894
	goto aB
au:
	as = 4
	goto av
aw:
	at = 8533208
	goto ax
m:
	az = 4
	aA = an - az
	if aA != 0 {
		J = J + az
		an = aA
		goto ak
	}
	goto V
az:
	O = 1
	ay = av - O
	if ay != 0 {
		L = L + O
		N = N + O
		av = ay
		goto ay
	}
	P = K
	goto n
X:
	bM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	m.StepsLeft = b - 1
	Fn349(m, bM)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = 1
	bO = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bN))), base.Ui32(aE)))
	if bO == aE {
		goto aI
	}
aJ:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto aa
aI:
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn349(m, bP)
	a = m.M
	b = m.StepsLeft
	goto aJ
b:
	aK = 0
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int64)(unsafe.Add(a, uint32(bR)))
	Q = base.I32_wrap_i64(aX)
	t = base.I32_wrap_i64(int64(uint64(aX) >> 32))
	if uint32(t) <= 2 {
		goto aK
	}
	if uint32(t) < 1073741823 {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bS + aS
	aT = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, aT)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bT - aS
	T = aT
aL:
	if T == 0 {
		u = aK
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(T) | -489626271744
	goto g
H:
	if 7 <= uint32(p) {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[62])))
	g = bQ
	goto b
J:
	if p != 0 {
		goto aM
	}
	aJ = 25534976
aN:
	g = aJ
	goto b
G:
	if p != 0 {
		goto aO
	}
	aI = 25534920
aP:
	g = aI
	goto b
D:
	if p != 0 {
		goto aQ
	}
	aH = 25534904
aR:
	g = aH
	goto b
I:
	g = 25534896
	goto b
F:
	g = 25534888
	goto b
E:
	g = 25534880
	goto b
C:
	g = 25534872
	goto b
B:
	if p != 0 {
		goto aS
	}
	aG = 25534864
aT:
	g = aG
	goto b
A:
	g = 25534856
	goto b
z:
	g = 25534848
	goto b
aS:
	aG = 25534872
	goto aT
aQ:
	aH = 25534912
	goto aR
aO:
	aI = 25534928
	goto aP
aM:
	aJ = 25534984
	goto aN
i:
	T = S
	goto aL
d:
	m.StepsLeft = b - 1
	bU = Fn5977(m, l0, Q, t, aK)
	a = m.M
	b = m.StepsLeft
	S = bU
	goto i
aU:
	aU = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[63])))
	if aU != 0 {
		S = aU
		goto i
	}
	goto d
aK:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if t == 0 {
		goto aU
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[9])))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if t == 1 {
		goto aV
	}
	if base.I32_extend8_s(R) < 0 {
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[46]))))
	if aN == 255 {
		goto d
	}
	aO = int32(*(*int8)(unsafe.Add(a, uint32(Q)+1)))
	if aO < 0 {
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[46]))))
	if aP == 255 {
		goto d
	}
	aQ = aM + aN<<8 + aP<<2
aW:
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR == 0 {
		goto d
	}
	S = aR
	goto i
aV:
	aQ = aM + R<<2 + 16384
	goto aW
q:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn349(m, bX)
	a = m.M
	b = m.StepsLeft
	goto r
}
func Fn7855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, bG, b, ai, aj, bH, ak, al, bI, am, bJ, an, A, f, bK, ao int32
	var bL, ap, aq, ar, bM, bN, bO, as, B, C, bP, t, bQ, D, E, at int32
	var au, F, av, G, u, aw, bR, d, H, I, bS, bT, h, bU, ax, ay int32
	var bV, i, az, bW, bX, bY, aA, aB, J, bZ, aC, aD, K, aE, aF, aG int32
	var b0, b1, L, b2, j, b3, aH, aI, aJ, b4, aK, aL, b5, v, w, aM int32
	var b6, e, N, O, b7, b8, k, b9, aN, aO, ca, l, aP, cb, cc, cd int32
	var aQ, aR, P, ce, aS, aT, Q, aU, aV, aW, cf, cg, R, ch, n, ci int32
	var aX, aY, aZ, cj, a0, a1, ck, x, S, a2, T, cl, U, a3, a4, a5 int32
	var a6, V, a7, W, cm, X, a8, a9, ba, y, bb, bc, Y, bd, be, bf int32
	var g, cn, co, cp, cq, Z int32
	var o, bg, bh, bi, cr, cs, ct, cu, cv, cw, cx, cy, cz, aa, ab, bj int64
	var bk, bl, bm, bn, cA, bo, bp, bq, br, bs, cB, cC, cD, bt, ac, bu int64
	var p, ad, bv, bw, q, bx, cE, cF, by, ae, bz, r, af, bA, bB, s int64
	var bC, ag, ah int64
	var bD, bE, bF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS float64
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 float64
	var c9, da, db, dc, dd float64
	z = 0
	bG = m.G0
	b = bG - 416
	m.G0 = b
	ai = b + 336
	base.MemoryFill(m, ai, z, int32(80))
	if l1 != 0 {
		goto n
	}
	aj = 8637704
o:
	m.StepsLeft = c - 1
	bH = Fn7833(m, l0, aj, ai)
	a = m.M
	c = m.StepsLeft
	if bH == 0 {
		Z = z
		goto g
	}
	ak = b + 256
	base.MemoryFill(m, ak, int32(0), int32(80))
	if uint32(l1) <= 1 {
		goto p
	}
	al = l2 + 24
q:
	m.StepsLeft = c - 1
	bI = Fn7833(m, l0, al, ak)
	a = m.M
	c = m.StepsLeft
	if bI == 0 {
		Z = z
		goto g
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 25536256
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	bg = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	am = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = am
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bJ
	an = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 160 | an
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25536176
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b + 216 | an
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = am
	A = b + 176
	f = b + 232
	if uint32(l1) < 3 {
		goto h
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	bi = bh & -4294967296
	if bi == -523986010112 {
		goto h
	}
	if bi != -498216206336 {
		goto r
	}
	ap = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	aq = base.I32_wrap_i64(bh)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	if aq == 0 {
		be = ap
		bf = ar
		goto i
	}
	m.StepsLeft = c - 1
	bM = Fn7856(m, l0, b+120, f, A)
	a = m.M
	c = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	as = 0
	if bM == as {
		g = as
		goto a
	}
h:
	bD = *(*float64)(unsafe.Add(a, uint32(b)+352))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+344))
	bF = *(*float64)(unsafe.Add(a, uint32(b)+336))
	cG = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_ne(bF, cG) != 0 {
		goto b
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+264))
	if base.F64_ne(bE, cH) != 0 {
		goto b
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_ne(bD, cI) != 0 {
		goto b
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+360))
	cK = *(*float64)(unsafe.Add(a, uint32(b)+280))
	if base.F64_ne(cJ, cK) != 0 {
		goto b
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+368))
	cM = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_ne(cL, cM) != 0 {
		goto b
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+376))
	cO = *(*float64)(unsafe.Add(a, uint32(b)+296))
	if base.F64_ne(cN, cO) != 0 {
		goto b
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+384))
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+304))
	if base.F64_ne(cP, cQ) != 0 {
		goto b
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+392))
	cS = *(*float64)(unsafe.Add(a, uint32(b)+312))
	if base.F64_ne(cR, cS) != 0 {
		goto b
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+400))
	cU = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_ne(cT, cU) != 0 {
		goto b
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+408))
	cW = *(*float64)(unsafe.Add(a, uint32(b)+328))
	if base.F64_ne(cV, cW) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -541165879296
	g = 1
a:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+164))
	co = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(b)+220))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	Z = g
g:
	m.G0 = b + 416
	m.StepsLeft = c
	return Z
n:
	aj = l2 + 16
	goto o
p:
	al = 8637704
	goto q
i:
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	g = 0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	m.StepsLeft = c - 1
	bK = Fn6542(m, l0, l2+32, b - -64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8506073
	*(*int32)(unsafe.Add(a, uint32(b))) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if ao != 0 {
		goto s
	}
t:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = l0 + 12
	bf = bL
	goto i
s:
	m.StepsLeft = c - 1
	Fn1062(m, ao)
	a = m.M
	c = m.StepsLeft
	goto t
b:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_trunc_sat_f64_s(bD)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_trunc_sat_f64_s(bE)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_trunc_sat_f64_s(bF)
	cX = *(*float64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_trunc_sat_f64_s(cX)
	B = b + 144
	cY = *(*float64)(unsafe.Add(a, uint32(b)+368))
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+376))
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+392))
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+408))
	m.StepsLeft = c - 1
	Fn7823(m, B, cY, cZ, c0, c1, c2, c3)
	a = m.M
	c = m.StepsLeft
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_trunc_sat_f64_s(c4)
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_trunc_sat_f64_s(c5)
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_trunc_sat_f64_s(c6)
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_trunc_sat_f64_s(c7)
	C = b + 96
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+296))
	da = *(*float64)(unsafe.Add(a, uint32(b)+304))
	db = *(*float64)(unsafe.Add(a, uint32(b)+312))
	dc = *(*float64)(unsafe.Add(a, uint32(b)+320))
	dd = *(*float64)(unsafe.Add(a, uint32(b)+328))
	m.StepsLeft = c - 1
	Fn7823(m, C, c8, c9, da, db, dc, dd)
	a = m.M
	c = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bP == 0 {
		goto d
	}
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(b)+204)))
	if cr<<32 == -523986010112 {
		goto d
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if cs != 0 {
		goto c
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if ct != 0 {
		goto c
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if cu != 0 {
		goto c
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if cv != 0 {
		goto c
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if cw != 0 {
		goto c
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if cx != 0 {
		goto c
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if cy != 0 {
		goto c
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if cz == 0 {
		goto d
	}
c:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	m.StepsLeft = c - 1
	bQ = Fn8308(m, l0, A, b+112, t, b+48)
	a = m.M
	c = m.StepsLeft
	if bQ == t {
		g = t
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	m.StepsLeft = c - 1
	E = Fn8308(m, l0, A, b - -64, D, b+32)
	a = m.M
	c = m.StepsLeft
	if E == D {
		g = E
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if aa == ab {
		goto u
	}
	F = base.B2i32(ab < aa) - base.B2i32(aa < ab)
v:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(av < F)-base.B2i32(F < av)) | -541165879296
	g = E
	goto a
d:
	G = 0
	u = b + 112
	aw = b + 24
	bj = 0
	bR = m.G0
	d = bR - 48
	m.G0 = d
	bk = *(*int64)(unsafe.Add(a, uint32(u)+24))
	bl = *(*int64)(unsafe.Add(a, uint32(u)))
	bm = *(*int64)(unsafe.Add(a, uint32(u)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bn
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bm
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bl
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bj
	if bl|bm|bn == bj {
		goto w
	}
	cA = int64(*(*uint32)(unsafe.Add(a, uint32(f)+20)))
	if cA<<32 == -523986010112 {
		goto x
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = c - 1
	I = Fn7809(m, l0, b+248, f, d+16, H, d+4)
	a = m.M
	c = m.StepsLeft
	if I == H {
		v = I
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = base.I32_rem_s(h, int32(100))
	if bU != 0 {
		goto y
	}
	ax = 15
z:
	if ax&h != 0 {
		goto A
	}
	ay = 25534708
B:
	bV = *(*int32)(unsafe.Add(a, uint32(bT<<2+ay-4)))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	az = i - 1601
	bW = base.I32_div_s(az, int32(-400))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = base.I32_rem_s(i, int32(100))
	if bY != 0 {
		goto C
	}
	aA = 15
D:
	if aA&i != 0 {
		goto E
	}
	aB = 25534708
F:
	J = 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bX<<2+aB-J)))
	aC = 1901
	aD = i - aC
	K = 100
	aE = base.I32_div_s(aD, K)
	aF = 1969
	aG = i - aF
	b0 = base.I32_div_s(aG, int32(-4))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = 400
	b2 = base.I32_rem_s(az, L)
	j = 31
	b3 = base.I32_rem_s(aG, J)
	aH = h - 1601
	aI = base.I32_div_s(aH, L)
	aJ = h - aC
	b4 = base.I32_div_s(aJ, int32(-100))
	aK = h - aF
	aL = base.I32_div_s(aK, J)
	b5 = base.I32_rem_s(aJ, K)
	*(*int64)(unsafe.Add(a, uint32(aw))) = bk + base.I64_extend_i32_s(bS+(bV+(bW-bZ+aE+b0-b1+int32(uint32(b2)>>(uint(j)%32))+(aD-aE*K)>>(uint(j)%32)+int32(uint32(b3)>>(uint(j)%32)))+aI+b4+aL+(h-i)*365)+(aH-aI*L)>>(uint(j)%32)+int32(uint32(b5)>>(uint(j)%32))+(aK-aL<<2)>>(uint(j)%32))
	v = I
e:
	m.G0 = d + 48
	if v == 0 {
		g = G
		goto a
	}
	w = b - -64
	aM = b + 16
	bo = 0
	b6 = m.G0
	e = b6 - 48
	m.G0 = e
	bp = *(*int64)(unsafe.Add(a, uint32(w)+24))
	bq = *(*int64)(unsafe.Add(a, uint32(w)))
	br = *(*int64)(unsafe.Add(a, uint32(w)+8))
	bs = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bs
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = br
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bq
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bo
	if bq|br|bs == bo {
		goto G
	}
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(f)+20)))
	if cB<<32 == -523986010112 {
		goto H
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	m.StepsLeft = c - 1
	O = Fn7809(m, l0, b+248, f, e+16, N, e+4)
	a = m.M
	c = m.StepsLeft
	if O == N {
		x = O
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b9 = base.I32_rem_s(k, int32(100))
	if b9 != 0 {
		goto I
	}
	aN = 15
J:
	if aN&k != 0 {
		goto K
	}
	aO = 25534708
L:
	ca = *(*int32)(unsafe.Add(a, uint32(b8<<2+aO-4)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = l - 1601
	cb = base.I32_div_s(aP, int32(-400))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cd = base.I32_rem_s(l, int32(100))
	if cd != 0 {
		goto M
	}
	aQ = 15
N:
	if aQ&l != 0 {
		goto O
	}
	aR = 25534708
P:
	P = 4
	ce = *(*int32)(unsafe.Add(a, uint32(cc<<2+aR-P)))
	aS = 1901
	aT = l - aS
	Q = 100
	aU = base.I32_div_s(aT, Q)
	aV = 1969
	aW = l - aV
	cf = base.I32_div_s(aW, int32(-4))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = 400
	ch = base.I32_rem_s(aP, R)
	n = 31
	ci = base.I32_rem_s(aW, P)
	aX = k - 1601
	aY = base.I32_div_s(aX, R)
	aZ = k - aS
	cj = base.I32_div_s(aZ, int32(-100))
	a0 = k - aV
	a1 = base.I32_div_s(a0, P)
	ck = base.I32_rem_s(aZ, Q)
	*(*int64)(unsafe.Add(a, uint32(aM))) = bp + base.I64_extend_i32_s(b7+(ca+(cb-ce+aU+cf-cg+int32(uint32(ch)>>(uint(n)%32))+(aT-aU*Q)>>(uint(n)%32)+int32(uint32(ci)>>(uint(n)%32)))+aY+cj+a1+(k-l)*365)+(aX-aY*R)>>(uint(n)%32)+int32(uint32(ck)>>(uint(n)%32))+(a0-a1<<2)>>(uint(n)%32))
	x = O
f:
	m.G0 = e + 48
	if x == 0 {
		g = G
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cD
	bt = *(*int64)(unsafe.Add(a, uint32(b)+144))
	S = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a2 = b + 48
	if base.B2i32(ac <= -104249991375)|base.B2i32(104249991375 <= ac) != 0 {
		goto j
	}
	bu = ac * 86400
	p = bt + bu
	T = base.B2i32(bu < 0) ^ base.B2i32(p < bt)
	if 1000000000 <= S {
		goto Q
	}
	if T != 0 {
		goto k
	}
	U = S
	q = p
R:
	bx = -9007199254740992
	if q == bx {
		goto S
	}
	a3 = base.B2i32(bx < q)
T:
	if a3 != 0 {
		goto U
	}
	a4 = 0
V:
	if a4 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(a2))) = q
	a6 = 1
W:
	if a6 == 0 {
		g = G
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cF
	by = *(*int64)(unsafe.Add(a, uint32(b)+96))
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	a7 = b + 32
	if base.B2i32(ae <= -104249991375)|base.B2i32(104249991375 <= ae) != 0 {
		goto l
	}
	bz = ae * 86400
	r = by + bz
	W = base.B2i32(bz < 0) ^ base.B2i32(r < by)
	if 1000000000 <= V {
		goto X
	}
	if W != 0 {
		goto m
	}
	X = V
	s = r
Y:
	bC = -9007199254740992
	if s == bC {
		goto Z
	}
	a8 = base.B2i32(bC < s)
aa:
	if a8 != 0 {
		goto ab
	}
	a9 = 0
ac:
	if a9 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(a7))) = s
	y = 1
ad:
	if y == 0 {
		g = y
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if ag == ah {
		goto ae
	}
	Y = base.B2i32(ah < ag) - base.B2i32(ag < ah)
af:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(bd < Y)-base.B2i32(Y < bd)) | -541165879296
	g = y
	goto a
u:
	F = base.B2i32(au < at) - base.B2i32(at < au)
	goto v
w:
	*(*int64)(unsafe.Add(a, uint32(aw))) = bk
	v = 1
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8469294
	m.StepsLeft = c - 1
	Fn1069(m, l0, 743, d)
	a = m.M
	c = m.StepsLeft
	v = 0
	goto e
y:
	ax = 3
	goto z
A:
	ay = 25534656
	goto B
C:
	aA = 3
	goto D
E:
	aB = 25534656
	goto F
G:
	*(*int64)(unsafe.Add(a, uint32(aM))) = bp
	x = 1
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8469294
	m.StepsLeft = c - 1
	Fn1069(m, l0, 743, e)
	a = m.M
	c = m.StepsLeft
	x = 0
	goto f
I:
	aN = 3
	goto J
K:
	aO = 25534656
	goto L
M:
	aQ = 3
	goto N
O:
	aR = 25534656
	goto P
j:
	a5 = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 739, a5)
	a = m.M
	c = m.StepsLeft
	a6 = a5
	goto W
k:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ad = p + 1
	cl = base.B2i32(ad < p)
	if T|cl != 0 {
		goto k
	}
	if ad < p {
		goto ag
	}
	bv = ad
ah:
	if T != 0 {
		goto ai
	}
	bw = bv
aj:
	U = S - 1000000000
	q = bw
	goto R
ag:
	bv = 0
	goto ah
ai:
	bw = 1
	goto aj
S:
	a3 = U
	goto T
U:
	a4 = base.B2i32(q <= 9007199254740991)
	goto V
l:
	ba = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 739, ba)
	a = m.M
	c = m.StepsLeft
	y = ba
	goto ad
m:
	*(*int32)(unsafe.Add(a, _consts[2])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
X:
	af = r + 1
	cm = base.B2i32(af < r)
	if W|cm != 0 {
		goto m
	}
	if af < r {
		goto ak
	}
	bA = af
al:
	if W != 0 {
		goto am
	}
	bB = bA
an:
	X = V - 1000000000
	s = bB
	goto Y
ak:
	bA = 0
	goto al
am:
	bB = 1
	goto an
Z:
	a8 = X
	goto aa
ab:
	a9 = base.B2i32(s <= 9007199254740991)
	goto ac
ae:
	Y = base.B2i32(bc < bb) - base.B2i32(bb < bc)
	goto af
}
func Fn8616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cN, d, cO, aX, aY, aZ, W, cP, cQ, a0, a1, cR, a2, cS, a3 int32
	var e, cT, g, cU, cV, cW, cX, cY, a4, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, a5, X, a6, c7, a7, c8, Y, c9, da, v, db, dc, dd, a8, u int32
	var de, df, a9, dg, dh, ba, di, dj, bb, dk, dl, bc, dm, dn, bd, do int32
	var dp, be, dq, dr, bf, ds, dt, bg, du, dv, s, dw, dx, Z, bh, bi int32
	var bj, dy, aa, l, dz, dA, dB, bk, dC, dD, i, ab, ac, bl, ad, ae int32
	var I, bm, af, dE, dF, J, bn, dG, bo, bp, dH, bq, dI, dJ, ag, br int32
	var bs, bt, dK, ah, bu, bv, bw, A, dL, c, ai, dM, bx, by, k, dN int32
	var dO, bz, bA, aj, t, dP, bB, bC, bD, ak, bE, bF, bG, al, bH, am int32
	var bI, an, bJ, bK, y, B, K, bL, bM, bN, ao, bO, bP, ap, L, bQ int32
	var aq, N, O, ar, bR, bS, bT, bU, as, at, bV, dQ, C, au, av, dR int32
	var bW, bX, P, dS, dT, bY, bZ, b0, dU, aw, F, b1, dV, b2, dW, dX int32
	var dY, dZ, d0, d1, d2, b3, G, d3, b4, d4, b5, d5, d6, b6, d7, d8 int32
	var d9, ea, f, eb, h, ec, ed, ee, ef, eg, b7, eh, ei, ej, ek, el int32
	var em, en, eo, b8, ax, b9, ep, ca, eq, ay, er, es, n, cb, et, eu int32
	var ev, cc, ew, ex, j, az, aA, cd, aB, aC, Q, ce, aD, ey, ez, H int32
	var cf, eA, cg, eB, ch, eC, aE, p, w, eD, ci, eE, aF, cj, ck, cl int32
	var eF, aG, o, eG, cm, cn, aH, q, eH, co, cp, cq, aI, cr, cs, ct int32
	var aJ, cu, aK, cv, aL, cw, cx, z, D, R, cy, cz, cA, aM, cB, cC int32
	var aN, S, cD, aO, T, U, aP, cE, cF, cG, cH, aQ, V, aR, cI, cJ int32
	var eI, eJ, x, aS, eK, cK, eL, cL, eM, cM, r int32
	var aT, aU, aV, eN, eO, eP, aW, eQ, eR, eS int64
	_, _, _ = d2, d4, d7
	E = 0
	cN = m.G0
	d = cN - 240
	m.G0 = d
	cO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E < cO {
		r = E
		goto c
	}
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(d)+224)) = aT
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = aT
	*(*int64)(unsafe.Add(a, uint32(d)+208)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = -1
	if 0 <= l1 {
		goto K
	}
	m.StepsLeft = b - 1
	dx = Fn1018(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = dx + 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = 0
	if Z == bh {
		aa = bh
		goto M
	}
	bi = Z - 1
	bj = bi + l0
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if dy != 47 {
		Z = bi
		goto L
	}
	aa = bj
M:
	if aa != 0 {
		goto N
	}
	l = l0
O:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if dz == 0 {
		goto P
	}
	dA = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if dA == 0 {
		goto Q
	}
	bq = *(*int32)(unsafe.Add(a, _consts[65]))
	if bq <= 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bq
	r = E
c:
	m.G0 = d + 240
	m.StepsLeft = b
	return r
K:
	if 9 < uint32(l1) {
		r = E
		goto c
	}
	aX = l1 << 2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[66])))
	if aY != 0 {
		r = aY
		goto c
	}
	if l1 == 0 {
		goto p
	}
	aZ = l1
	W = 25955488
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(W)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if cQ != 8637904 {
		goto S
	}
	r = 0
	goto c
p:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aU
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = -1
	a1 = 8637912
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if cR == 39 {
		goto T
	}
	a2 = a1
U:
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if cS != 218 {
		goto V
	}
	a3 = a2
W:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a3
	e = d + 8
	cT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cT {
		goto i
	}
	if e != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
q:
	da = *(*int32)(unsafe.Add(a, uint32(l2)))
	if da <= 0 {
		goto Y
	}
n:
	dw = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[66])))
	r = dw
	goto c
S:
	a0 = aZ - 1
	if a0 != 0 {
		aZ = a0
		W = W + 4
		goto R
	}
	goto p
T:
	a2 = 8637904
	goto U
V:
	a3 = a1
	goto W
i:
	goto q
r:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if Y != 0 {
		goto Z
	}
aa:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if c9 != 0 {
		goto ab
	}
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aV
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(e))) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = -1
	goto i
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	goto r
X:
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if g == 0 {
		goto a
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if cU != 218 {
		goto a
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if cV != 39 {
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if cW != 0 {
		goto a
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if cX != 0 {
		goto a
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	a4 = cY - 67
	if a4 != 0 {
		goto ac
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	if cZ != 109 {
		goto a
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	if c0 != 110 {
		goto a
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if c1 != 68 {
		goto a
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if c2 != 1 {
		goto a
	}
	a5 = 25799464
ad:
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	X = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	a6 = 8
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if c7 != 0 {
		goto ae
	}
	a7 = X
af:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g + a7&65535
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < c8 {
		goto r
	}
	goto i
ag:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	if c3 != 111 {
		goto a
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	if c4 != 67 {
		goto a
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if c5 != 80 {
		goto a
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if c6 != 1 {
		goto a
	}
	a5 = 25799472
	goto ad
ac:
	if a4 == 17 {
		goto ag
	}
	goto a
ae:
	a7 = X<<(uint(a6)%32) | int32(uint32(X)>>(uint(a6)%32))
	goto af
Z:
	if Y != 25542640 {
		goto ah
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto aa
ah:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto ai
ab:
	if e == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto q
Y:
	m.StepsLeft = b - 1
	v = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto aj
	}
	eN = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = eN
	db = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = db
	eO = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(v))) = eP
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(dc)
	dd = 25955488
	a8 = *(*int32)(unsafe.Add(a, _consts[66]))
	if a8 == 0 {
		s = dd
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if u == de {
		goto d
	}
	df = 25955492
	a9 = *(*int32)(unsafe.Add(a, _consts[69]))
	if a9 == 0 {
		s = df
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if dg == u {
		goto d
	}
	dh = 25955496
	ba = *(*int32)(unsafe.Add(a, _consts[70]))
	if ba == 0 {
		s = dh
		goto e
	}
	di = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if di == u {
		goto d
	}
	dj = 25955500
	bb = *(*int32)(unsafe.Add(a, _consts[71]))
	if bb == 0 {
		s = dj
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if dk == u {
		goto d
	}
	dl = 25955504
	bc = *(*int32)(unsafe.Add(a, _consts[72]))
	if bc == 0 {
		s = dl
		goto e
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if dm == u {
		goto d
	}
	dn = 25955508
	bd = *(*int32)(unsafe.Add(a, _consts[73]))
	if bd == 0 {
		s = dn
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if do == u {
		goto d
	}
	dp = 25955512
	be = *(*int32)(unsafe.Add(a, _consts[74]))
	if be == 0 {
		s = dp
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if dq == u {
		goto d
	}
	dr = 25955516
	bf = *(*int32)(unsafe.Add(a, _consts[75]))
	if bf == 0 {
		s = dr
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if ds == u {
		goto d
	}
	dt = 25955520
	bg = *(*int32)(unsafe.Add(a, _consts[76]))
	if bg == 0 {
		s = dt
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if du == u {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, _consts[77]))
	if dv != 0 {
		goto d
	}
	s = 25955524
e:
	*(*int32)(unsafe.Add(a, _consts[78])) = 4788
	*(*int32)(unsafe.Add(a, uint32(s))) = v
	goto n
aj:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto n
d:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto n
N:
	l = aa + 1
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
	r = E
	goto c
o:
	dI = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	dJ = Fn1018(m, l)
	a = m.M
	b = m.StepsLeft
	ag = dJ + 1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 0
	if ag == br {
		ah = br
		goto al
	}
	bs = ag - 1
	bt = bs + l
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if dK != 47 {
		ag = bs
		goto ak
	}
	ah = bt
al:
	if ah != 0 {
		goto am
	}
	bu = l
an:
	m.StepsLeft = b - 1
	bv = Fn8593(m, dI, bu)
	a = m.M
	b = m.StepsLeft
	if bv != 0 {
		goto ao
	}
ap:
	A = 0
	dL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A < dL {
		r = A
		goto c
	}
	c = d + 8
	ai = *(*int32)(unsafe.Add(a, _consts[80]))
	dM = *(*int32)(unsafe.Add(a, _consts[81]))
	if dM != 0 {
		aj = ai
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 1
	if ai != 0 {
		aj = ai
		goto s
	}
	bx = 8637602
	m.StepsLeft = b - 1
	by = Fn926(m, 8572509)
	a = m.M
	b = m.StepsLeft
	if by != 0 {
		goto aq
	}
	k = bx
ar:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if dN == 0 {
		as = bx
		goto t
	}
	m.StepsLeft = b - 1
	dO = Fn1018(m, k)
	a = m.M
	b = m.StepsLeft
	bz = dO + 2
	if bz == 0 {
		goto as
	}
	m.StepsLeft = b - 1
	bA = Fn1061(m, bz)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		t = bA
		goto u
	}
	aj = 0
s:
	at = aj
at:
	bV = 8430553
	dQ = 1
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = C
	au = 40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = au
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = au
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(C)
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + 41
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d + 97
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = d + 153
	if at != 0 {
		F = at
		goto j
	}
	av = *(*int32)(unsafe.Add(a, _consts[80]))
	dR = *(*int32)(unsafe.Add(a, _consts[81]))
	if dR != 0 {
		F = av
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 1
	if av != 0 {
		F = av
		goto j
	}
	bW = 8637602
	m.StepsLeft = b - 1
	bX = Fn926(m, 8572509)
	a = m.M
	b = m.StepsLeft
	if bX != 0 {
		goto au
	}
	P = bW
av:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dS != 0 {
		goto aw
	}
	aw = bW
ax:
	*(*int32)(unsafe.Add(a, _consts[82])) = 3712
	*(*int32)(unsafe.Add(a, _consts[80])) = aw
	F = aw
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if l != 0 {
		goto ay
	}
az:
	m.StepsLeft = b - 1
	b3 = Fn1022(m, l0, 47)
	a = m.M
	b = m.StepsLeft
	if b3 != 0 {
		goto aA
	}
	G = l0
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	m.StepsLeft = b - 1
	d3 = Fn1018(m, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d3
	if G != l0 {
		goto aC
	}
	b5 = c
aD:
	d5 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d5
	m.StepsLeft = b - 1
	d6 = Fn1018(m, bV)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(dQ)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = base.I64_extend_i32_u(bV) | base.I64_extend_i32_u(d6)<<32
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	b6 = Fn8610(m, c, l2)
	a = m.M
	b = m.StepsLeft
	if b6 != 0 {
		goto aF
	}
aG:
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < d9 {
		aS = A
		goto v
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if ea == 0 {
		goto aH
	}
	f = d + 208
	eb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < eb {
		goto k
	}
	if f != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
w:
	es = m.G0
	n = es - 32
	m.G0 = n
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = cb
	et = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cb < et {
		x = A
		goto f
	}
	eu = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if eu == 0 {
		goto aJ
	}
	ch = *(*int32)(unsafe.Add(a, _consts[65]))
	if 0 < ch {
		goto aK
	}
	eC = *(*int32)(unsafe.Add(a, _consts[79]))
	aE = eC
aL:
	m.StepsLeft = b - 1
	p = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	w = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto aN
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = w
	eR = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(w))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = eS
	eD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = eD
	ci = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(ci)
	m.StepsLeft = b - 1
	eE = Fn1018(m, l)
	a = m.M
	b = m.StepsLeft
	aF = eE + ci
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = 0
	if aF == cj {
		aG = cj
		goto aP
	}
	ck = aF - 1
	cl = ck + l
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if eF != 47 {
		aF = ck
		goto aO
	}
	aG = cl
aP:
	if aG != 0 {
		goto aQ
	}
	o = l
aR:
	m.StepsLeft = b - 1
	eG = Fn1018(m, o)
	a = m.M
	b = m.StepsLeft
	cm = eG + 1
	if cm == 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	aH = Fn1061(m, cm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		q = aH
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
aT:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	x = 0
f:
	m.G0 = n + 32
	aS = x
v:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	if eK == 0 {
		goto y
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if cK == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, cK)
	a = m.M
	b = m.StepsLeft
y:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if eL == 0 {
		goto z
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if cL == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
z:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if eM == 0 {
		goto A
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cM == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, cM)
	a = m.M
	b = m.StepsLeft
A:
	r = aS
	goto c
Q:
	dB = 1
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(dB)
	bk = 0
	dC = 4
	dD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dD <= bk {
		goto aU
	}
aV:
	J = 0
B:
	*(*int32)(unsafe.Add(a, _consts[79])) = J
	bn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bn <= 0 {
		goto aW
	}
	bo = bn
aX:
	bp = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = bo
	dH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bp < dH {
		r = bp
		goto c
	}
	goto o
aU:
	m.StepsLeft = b - 1
	i = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4738
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(dC)
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1056964608
	ab = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ab
	ac = ab * 12
	if ac == 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	ad = Fn1061(m, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad == 0 {
		goto a0
	}
	ae = ad
a1:
	I = ae
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(I))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(I+8))) = 0
	bm = I + 12
	if uint32(bm) < uint32(ac+ae) {
		I = bm
		goto a2
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = af
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+49)) = uint8(dE)
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(ab), float32(0.5)))
	dF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if af < dF {
		goto C
	}
	J = i
	goto B
aY:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	J = 0
	goto B
C:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto aV
a0:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto C
aZ:
	bl = 25542640
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	ae = bl
	goto a1
aW:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 4789
	*(*int32)(unsafe.Add(a, _consts[78])) = 4788
	dG = *(*int32)(unsafe.Add(a, uint32(l2)))
	bo = dG
	goto aX
am:
	bu = ah + 1
	goto an
ao:
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if bw != 0 {
		r = bw
		goto c
	}
	goto ap
t:
	*(*int32)(unsafe.Add(a, _consts[82])) = 3712
	*(*int32)(unsafe.Add(a, _consts[80])) = as
	at = as
	goto at
u:
	if (k^t)&3 != 0 {
		goto a3
	}
	if k&3 == 0 {
		y = k
		B = t
		goto l
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bB)
	if bB == 0 {
		goto g
	}
	bC = 1
	bD = t + bC
	ak = k + bC
	if ak&3 == 0 {
		goto a4
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(bE)
	if bE == 0 {
		goto g
	}
	bF = 2
	bG = t + bF
	al = k + bF
	if al&3 == 0 {
		goto a5
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(bH)
	if bH == 0 {
		goto g
	}
	am = 3
	bI = t + am
	an = k + am
	if an&am == 0 {
		goto a6
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(bJ)
	if bJ == 0 {
		goto g
	}
	bK = 4
	y = k + bK
	B = t + bK
l:
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	bL = -2139062144
	if (16843008-K|K)&bL != bL {
		aq = y
		N = K
		O = B
		goto D
	}
	bM = y
	bN = K
	ao = B
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bN
	bO = 4
	bP = ao + bO
	ap = bM + bO
	L = *(*int32)(unsafe.Add(a, uint32(ap)))
	bQ = -2139062144
	if (16843008-L|L)&bQ == bQ {
		bM = ap
		bN = L
		ao = bP
		goto a7
	}
	aq = ap
	N = L
	O = bP
D:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(N)
	if N&255 == 0 {
		goto g
	}
	ar = aq + 1
	bR = O
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = 1
	bT = bR + bS
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(bU)
	if bU != 0 {
		ar = ar + bS
		bR = bT
		goto a8
	}
g:
	as = t
	goto t
aq:
	k = by
	goto ar
as:
	t = 25542640
	goto u
a3:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aq = k
	N = dP
	O = t
	goto D
a4:
	y = ak
	B = bD
	goto l
a5:
	y = al
	B = bG
	goto l
a6:
	y = an
	B = bI
	goto l
au:
	P = bX
	goto av
aw:
	m.StepsLeft = b - 1
	dT = Fn1018(m, P)
	a = m.M
	b = m.StepsLeft
	bY = dT + 2
	if bY == 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	bZ = Fn1061(m, bY)
	a = m.M
	b = m.StepsLeft
	if bZ != 0 {
		b0 = bZ
		goto E
	}
	F = 0
	goto j
E:
	m.StepsLeft = b - 1
	dU = Fn1016(m, b0, P)
	a = m.M
	b = m.StepsLeft
	aw = dU
	goto ax
a9:
	b0 = 25542640
	goto E
ay:
	b1 = d + 144
	m.StepsLeft = b - 1
	dV = Fn8438(m, b1, 2, 0, l2)
	a = m.M
	b = m.StepsLeft
	if dV != 0 {
		goto ba
	}
bb:
	m.StepsLeft = b - 1
	d1 = Fn1018(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d2 = Fn8440(m, b1, l, d1, l2)
	a = m.M
	b = m.StepsLeft
	goto az
ba:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = b2 + 1
	dW = *(*int32)(unsafe.Add(a, uint32(c)+136))
	dX = 47
	*(*uint8)(unsafe.Add(a, uint32(b2+dW))) = uint8(dX)
	dY = *(*int32)(unsafe.Add(a, uint32(c)+136))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+188))
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(dY+dZ))) = uint8(d0)
	goto bb
aA:
	G = b3 + 1
	goto aB
aC:
	b4 = d + 32
	m.StepsLeft = b - 1
	d4 = Fn8440(m, b4, l0, G-l0, l2)
	a = m.M
	b = m.StepsLeft
	b5 = b4
	goto aD
aF:
	m.StepsLeft = b - 1
	d7 = Fn8664(m, d+208, b6, l2)
	a = m.M
	b = m.StepsLeft
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if d8 == 0 {
		goto aE
	}
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
	aS = A
	goto v
k:
	goto w
F:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ay != 0 {
		goto bc
	}
bd:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if er != 0 {
		goto be
	}
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(f))) = aW
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -1
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	goto F
aI:
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if h == 0 {
		goto b
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if ec != 218 {
		goto b
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if ed != 39 {
		goto b
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ee != 0 {
		goto b
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if ef != 0 {
		goto b
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	b7 = eg - 67
	if b7 != 0 {
		goto bf
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	if eh != 109 {
		goto b
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	if ei != 110 {
		goto b
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	if ej != 68 {
		goto b
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if ek != 1 {
		goto b
	}
	b8 = 25799464
bg:
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	b9 = 8
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ep != 0 {
		goto bh
	}
	ca = ax
bi:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h + ca&65535
	eq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < eq {
		goto F
	}
	goto k
bj:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(h)+13)))
	if el != 111 {
		goto b
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	if em != 67 {
		goto b
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	if en != 80 {
		goto b
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if eo != 1 {
		goto b
	}
	b8 = 25799472
	goto bg
bf:
	if b7 == 17 {
		goto bj
	}
	goto b
bh:
	ca = ax<<(uint(b9)%32) | int32(uint32(ax)>>(uint(b9)%32))
	goto bi
bc:
	if ay != 25542640 {
		goto bk
	}
bl:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto bd
bk:
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	goto bl
be:
	if f == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	if (o^q)&3 != 0 {
		goto bm
	}
	if o&3 == 0 {
		z = o
		D = q
		goto m
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(co)
	if co == 0 {
		goto h
	}
	cp = 1
	cq = q + cp
	aI = o + cp
	if aI&3 == 0 {
		goto bn
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(cr)
	if cr == 0 {
		goto h
	}
	cs = 2
	ct = q + cs
	aJ = o + cs
	if aJ&3 == 0 {
		goto bo
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(cu)
	if cu == 0 {
		goto h
	}
	aK = 3
	cv = q + aK
	aL = o + aK
	if aL&aK == 0 {
		goto bp
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(cw)
	if cw == 0 {
		goto h
	}
	cx = 4
	z = o + cx
	D = q + cx
m:
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	cy = -2139062144
	if (16843008-R|R)&cy != cy {
		aO = z
		T = R
		U = D
		goto G
	}
	cz = z
	cA = R
	aM = D
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cA
	cB = 4
	cC = aM + cB
	aN = cz + cB
	S = *(*int32)(unsafe.Add(a, uint32(aN)))
	cD = -2139062144
	if (16843008-S|S)&cD == cD {
		cz = aN
		cA = S
		aM = cC
		goto bq
	}
	aO = aN
	T = S
	U = cC
G:
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(T)
	if T&255 == 0 {
		goto h
	}
	aP = aO + 1
	cE = U
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 1
	cG = cE + cF
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(cH)
	if cH != 0 {
		aP = aP + cF
		cE = cG
		goto br
	}
h:
	m.StepsLeft = b - 1
	aQ = Fn8593(m, aE, l)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		aR = -127
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = p
	m.StepsLeft = b - 1
	Fn8594(m, n+28, aE, n+12, n+8, 3, n+16)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if V == -127 {
		aR = V
		goto H
	}
	if V <= 0 {
		goto bs
	}
	aR = V
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aR
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if cI != 25542640 {
		goto bt
	}
bu:
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cJ != 25542640 {
		goto bv
	}
bw:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		goto bx
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	x = eI
	goto f
aK:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ch
	x = 0
	goto f
aJ:
	ev = 1
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(ev)
	cc = 0
	ew = 4
	ex = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ex <= cc {
		goto by
	}
bz:
	H = 0
I:
	*(*int32)(unsafe.Add(a, _consts[79])) = H
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cf <= 0 {
		goto bA
	}
	cg = cf
bB:
	*(*int32)(unsafe.Add(a, _consts[65])) = cg
	eB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if eB <= 0 {
		aE = H
		goto aL
	}
	x = A
	goto f
by:
	m.StepsLeft = b - 1
	j = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4738
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(j)+48)) = uint8(ew)
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 1056964608
	az = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = az
	aA = az * 12
	if aA == 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	aB = Fn1061(m, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB == 0 {
		goto bE
	}
	aC = aB
bF:
	Q = aC
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(Q))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = 0
	ce = Q + 12
	if uint32(ce) < uint32(aA+aC) {
		Q = ce
		goto bG
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aD
	ey = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+49)) = uint8(ey)
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(az), float32(0.5)))
	ez = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aD < ez {
		goto J
	}
	H = j
	goto I
bC:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	H = 0
	goto I
J:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto bz
bE:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto J
bD:
	cd = 25542640
	*(*int32)(unsafe.Add(a, uint32(j))) = cd
	aC = cd
	goto bF
bA:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 4789
	*(*int32)(unsafe.Add(a, _consts[78])) = 4788
	eA = *(*int32)(unsafe.Add(a, uint32(l2)))
	cg = eA
	goto bB
aM:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	x = 0
	goto f
aN:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto aT
aQ:
	o = aG + 1
	goto aR
aS:
	cn = 25542640
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	q = cn
	goto x
bm:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aO = o
	T = eH
	U = q
	goto G
bn:
	z = aI
	D = cq
	goto m
bo:
	z = aJ
	D = ct
	goto m
bp:
	z = aL
	D = cv
	goto m
bs:
	eJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	x = eJ
	goto f
bt:
	m.StepsLeft = b - 1
	Fn1062(m, cI)
	a = m.M
	b = m.StepsLeft
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn1062(m, cJ)
	a = m.M
	b = m.StepsLeft
	goto bw
bx:
	x = 0
	goto f
}
func Fn8868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, bF, c, bG, bH, bI, aF, aG, r, bJ, aH, A, aI, V, bK, bL int32
	var N, bM, W, bN, bO, B, s, aJ, X, aK, bP, aL, bQ, bR, aM, bS int32
	var bT, bU, aN, C, bV, bW, bX, D, bY, bZ, b0, aO, aP, b1, b2, Y int32
	var k, b3, E, e, Z, g, b4, aQ, aR, b5, h, aa, F, aS, b6, aT int32
	var b7, b8, ab, b9, ca, cb, cc, cd, aU, aV, ce, cf, cg, ch, aW, ci int32
	var cj, aX, ck, cl, cm, aY, ac, cn, ad, co, d, cp, o, aZ, cq, w int32
	var ae, O, x, af, ag, ah, cr, cs, a0, a1, ai, aj, ak, ct, cu, a2 int32
	var a3, al, am, a4, a5, a6, cv, cw, an, a7, a8, P, t, G, a9, ao int32
	var ap, ba, cx, y, bb, cy, bc, u, p, Q, cz, aq, cA, H, cB, cC int32
	var bd, cD, v, I, cE, cF, ar, cG, be, cH, cI, cJ, bf, cK, as, bg int32
	var cL, bh, q, J, cM, l, bi, z, cN, at, cO, n, cP, K, f, au int32
	var i, cQ, bj, bk, cR, j, av, L, bl, cS, bm, cT, cU, aw, cV, cW int32
	var cX, cY, cZ, bn, bo, c0, c1, c2, c3, bp, c4, c5, bq, br, ax, ay int32
	var bs, c6, c7, c8, az, aA, aB, c9, bt, da, bu, bv, R, db, bw, aC int32
	var bx, S, by, dc, dd, de, bz, bA, T, df, bB, aD, bC, U, bD, dg int32
	var dh, bE, di, dj, dk int32
	_, _, _, _ = b9, cc, cV, cY
	aE = 0
	bF = m.G0
	c = bF - 288
	m.G0 = c
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+44))
	m.StepsLeft = b - 1
	m.T0[bH].(func(*base.Module, int32, int32, int32))(m, c+264, l2, l4)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aE < bI {
		goto d
	}
	aF = c + 172
	aG = c + 29
	r = aE
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if bJ <= r {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if aH != 0 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+268))
	W = *(*int32)(unsafe.Add(a, uint32(bM+r<<2)))
	if 0 <= W {
		goto B
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N)+12))
	B = N
	s = bO + W&2147483647
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if aJ != 0 {
		goto C
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+276))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+r<<2)))
	aM = bR
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aM
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	m.StepsLeft = b - 1
	bU = m.T0[bT].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if bU == 3 {
		goto E
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	di = *(*int32)(unsafe.Add(a, uint32(bE)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+12))
	m.StepsLeft = b - 1
	m.T0[dj].(func(*base.Module, int32, int32, int32, int32, int32))(m, bE, s, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
h:
	dk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dk <= 0 {
		r = r + 1
		goto z
	}
d:
	m.G0 = c + 288
	m.StepsLeft = b
	return
A:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(A)+20))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(aH+r<<1))))
	if !(V < aI) {
		bL = *(*int32)(unsafe.Add(a, uint32(A)+12))
		B = A
		s = bL + V - aI
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = A
	s = bK + V
	goto g
B:
	bN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	B = N
	s = bN + W
	goto g
C:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+r<<1))))
	aK = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if aK <= X {
		goto F
	}
	aL = X
G:
	aM = aL | 1610612736
	goto D
F:
	bP = *(*int32)(unsafe.Add(a, uint32(B)+28))
	aL = bP + (X - aK)
	goto G
E:
	aN = c + 152
	C = 0
	base.MemoryFill(m, aN, C, int32(112))
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	D = Fn8867(m, bV, bW, C, -1, bX, C, C, aN, l4)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if C < bY {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 25856216
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(D)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = bZ + 20
	if int32(1)<<(uint(int32(uint32(aO)>>28))%32)&52 == 0 {
		goto H
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = c + 85
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(Y)
	k = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if k != 0 {
		goto I
	}
	E = Y
J:
	e = c + 76
	Z = m.G0
	g = Z + -64
	m.G0 = g
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < b4 {
		goto a
	}
	aQ = 0
	if k|base.B2i32(E == aQ) != 0 {
		goto K
	}
	aR = aQ
L:
	if aR == 0 {
		goto M
	}
	if E < 0 {
		goto N
	}
	h = E
O:
	if h <= 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+52))
	aS = aa + F
	if aS == k {
		goto P
	}
	if base.B2i32(uint32(k) < uint32(aa))|base.B2i32(uint32(aS) <= uint32(k)) != 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h < b8-F {
		goto j
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z + -47
	m.StepsLeft = b - 1
	b9 = Fn8440(m, Z+-56, k, h, l4)
	a = m.M
	b = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+60))
	m.StepsLeft = b - 1
	cc = Fn8440(m, e, ca, cb, l4)
	a = m.M
	b = m.StepsLeft
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if cd == ab {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aU == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = g - -64
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(aX)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	m.StepsLeft = b - 1
	m.T0[cl].(func(*base.Module, int32, int32, int32, int32, int32))(m, aX, s, c+132, l3, l4)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aY = 2
	ac = cm
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY != 2 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if cn == 0 {
		goto k
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aG
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ad)
	co = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ad < co {
		an = aG
		goto l
	}
	d = c + 20
	cp = *(*int32)(unsafe.Add(a, uint32(c)+128))
	o = cp + 1
	aZ = 0
	cq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aZ < cq {
		al = aZ
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o <= w {
		al = 1
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+52))
	O = ae + 1
	x = o + w
	if base.B2i32(x <= o)|base.B2i32(x <= 0) != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	af = Fn1061(m, x)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		goto m
	}
	if ae < 0 {
		goto n
	}
	if O < w {
		goto R
	}
	ag = w
S:
	if ag < x {
		goto T
	}
	ah = x
U:
	if ah == 0 {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, af, cr, ah)
n:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cs == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0 == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
o:
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	am = a1
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if am == 0 {
		an = a4
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a5
	a6 = a5 + 1
	if a6 != 0 {
		goto V
	}
W:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	an = cw
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an
	a7 = 1
	a8 = 2
	P = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	t = P + 20
	G = *(*int32)(unsafe.Add(a, uint32(P)+36))
	a9 = 16
	ao = c + a9
	ap = c + 12
	ba = 0
	cx = m.G0
	y = cx - a9
	m.G0 = y
	bb = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ba
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cy == ba {
		l = G
		goto f
	}
	bc = int32(uint32(G) >> 28)
	if base.B2i32(bc == 2)|base.B2i32(G < -1610612736)|base.B2i32(G&-536870912 == 1073741824) == 0 {
		goto X
	}
	u = G
	p = bb
	Q = bc
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(cz == 0)|base.B2i32(u == -1) != 0 {
		l = u
		goto f
	}
	aq = Q & 14
	cA = base.B2i32(Q == 2)
	if Q == 2 {
		goto q
	}
	switch aq - 4 {
	case 0, 4:
		goto q
	default:
		l = u
	}
f:
	m.G0 = y + 16
	if l == -1 {
		az = a8
		aA = P
		aB = a7
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l
	bi = int32(uint32(l) >> 28)
	if bi == 3 {
		goto Z
	}
	ax = P
	ay = bi
aa:
	if int32(1)<<(uint(ay)%32)&52 != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(ay)+uint32(_consts[84]))))
	az = c8
	aA = ax
	aB = 0
r:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if c9 == 0 {
		goto s
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bt == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, bt)
	a = m.M
	b = m.StepsLeft
s:
	if aB != 0 {
		aY = az
		ac = aA
		goto Q
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if da == 0 {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bu == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, bu)
	a = m.M
	b = m.StepsLeft
t:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if bv != 0 {
		goto ac
	}
ad:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+160))
	bx = 0
	if base.B2i32(aC == bx)|base.B2i32(aC == 25542640) == bx {
		goto ae
	}
af:
	S = *(*int32)(unsafe.Add(a, uint32(c)+168))
	by = 0
	if base.B2i32(S == 25542640)|base.B2i32(S == by)|base.B2i32(S == aF) == by {
		goto ag
	}
ah:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if dc != 19700503 {
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if dd != 19641227 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, c+152)
	a = m.M
	b = m.StepsLeft
	goto d
e:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if bA != 0 {
		goto ai
	}
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+160))
	bC = 0
	if base.B2i32(aD == bC)|base.B2i32(aD == 25542640) == bC {
		goto ak
	}
al:
	U = *(*int32)(unsafe.Add(a, uint32(c)+168))
	bD = 0
	if base.B2i32(U == 25542640)|base.B2i32(U == bD)|base.B2i32(U == aF) == bD {
		goto am
	}
an:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if dg != 19700503 {
		goto h
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if dh != 19641227 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, c+152)
	a = m.M
	b = m.StepsLeft
	goto h
H:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	m.StepsLeft = b - 1
	m.T0[b2].(func(*base.Module, int32, int32, int32, int32, int32))(m, aP, s, c+132, l3, l4)
	a = m.M
	b = m.StepsLeft
	goto e
I:
	m.StepsLeft = b - 1
	b3 = Fn1018(m, k)
	a = m.M
	b = m.StepsLeft
	E = b3
	goto J
K:
	aR = base.B2i32(-1 <= E)
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
N:
	m.StepsLeft = b - 1
	b5 = Fn1018(m, k)
	a = m.M
	b = m.StepsLeft
	h = b5
	goto O
P:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(b6-F <= h) {
		aT = h + F
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = aT
		b7 = 0
		*(*uint8)(unsafe.Add(a, uint32(aT+aa))) = uint8(b7)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto a
j:
	aV = 0
	m.StepsLeft = b - 1
	ce = Fn8438(m, e, h+F+1, aV, l4)
	a = m.M
	b = m.StepsLeft
	if ce == aV {
		goto a
	}
	if h != 0 {
		goto ao
	}
ap:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+52))
	aW = ch + h
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aW
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(ci+aW))) = uint8(cj)
	goto a
ao:
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, cf+cg, k, h)
	goto ap
k:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if de == 0 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bz == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, bz)
	a = m.M
	b = m.StepsLeft
	goto e
i:
	am = al
	goto p
m:
	if o <= 0 {
		goto u
	}
	m.StepsLeft = b - 1
	ai = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		goto u
	}
	if ae < 0 {
		goto v
	}
	if O < w {
		goto aq
	}
	aj = w
ar:
	if aj < o {
		goto as
	}
	ak = o
at:
	if ak == 0 {
		goto v
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, ai, ct, ak)
v:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cu == 0 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a2 == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
w:
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	am = a3
	goto p
R:
	ag = O
	goto S
T:
	ah = ag
	goto U
u:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	al = 0
	goto i
aq:
	aj = O
	goto ar
as:
	ak = aj
	goto at
V:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+76))
	base.MemoryCopy(m, a4, cv, a6)
	goto W
X:
	l = -1
	goto f
au:
	l = J
	goto f
q:
	m.StepsLeft = b - 1
	H = Fn1013(m, p, 47)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	cC = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	bd = cC + p
aw:
	*(*int32)(unsafe.Add(a, uint32(ao))) = bd
	if base.B2i32(aq == 4)|cA != 0 {
		goto ax
	}
	v = -1
	if aq != 8 {
		J = v
		goto x
	}
	m.StepsLeft = b - 1
	I = Fn1009(m, p, y+12, 10)
	a = m.M
	b = m.StepsLeft
	if I < 0 {
		q = v
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if cF != 0 {
		q = v
		goto c
	}
	ar = u & 268435455
	switch int32(uint32(u)>>28) - 8 {
	case 0:
		goto ay
	case 1:
		goto az
	default:
		q = v
	}
c:
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	J = q
x:
	cM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if H != 0 {
		u = J
		p = cM
		Q = int32(uint32(J) >> 28)
		goto Y
	}
	goto au
av:
	if p != H {
		cB = 0
		*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(cB)
		bd = H + 1
		goto aw
	}
	l = -1
	goto f
ax:
	*(*int32)(unsafe.Add(a, uint32(ap))) = p
	m.StepsLeft = b - 1
	cD = Fn8891(m, t, u, y+8, ap)
	a = m.M
	b = m.StepsLeft
	J = cD
	goto x
az:
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bf = cJ + ar<<1
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if uint32(cK) <= uint32(I) {
		q = v
		goto c
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(bf+I<<1)+2)))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if bg <= as {
		goto aA
	}
	bh = as
aB:
	q = bh | 1610612736
	goto c
ay:
	if ar == 0 {
		q = v
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = cG + ar<<2
	cH = *(*int32)(unsafe.Add(a, uint32(be)))
	if cH <= I {
		q = v
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(be+I<<2)+4))
	q = cI
	goto c
aA:
	cL = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bh = cL + (as - bg)
	goto aB
Z:
	z = 0
	cN = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	at = Fn8867(m, t, l, z, -1, cN, z, z, c+152, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = z
	cO = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(z)
	n = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if n != 0 {
		goto aC
	}
	K = z
aD:
	f = c + 76
	au = m.G0
	i = au + -64
	m.G0 = i
	cQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cQ {
		goto b
	}
	bj = 0
	if n|base.B2i32(K == bj) != 0 {
		goto aE
	}
	bk = bj
aF:
	if bk == 0 {
		goto aG
	}
	if K < 0 {
		goto aH
	}
	j = K
aI:
	if j <= 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bl = av + L
	if bl == n {
		goto aJ
	}
	if base.B2i32(uint32(n) < uint32(av))|base.B2i32(uint32(bl) <= uint32(n)) != 0 {
		goto y
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if j < cU-L {
		goto y
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = aw
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = au + -47
	m.StepsLeft = b - 1
	cV = Fn8440(m, au+-56, n, j, l4)
	a = m.M
	b = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+60))
	m.StepsLeft = b - 1
	cY = Fn8440(m, f, cW, cX, l4)
	a = m.M
	b = m.StepsLeft
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if cZ == aw {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bn == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bn)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = i - -64
	bq = *(*int32)(unsafe.Add(a, uint32(at)+4))
	br = *(*int32)(unsafe.Add(a, uint32(at)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = bq + 20
	ax = bq
	ay = int32(uint32(br) >> 28)
	goto aa
aC:
	m.StepsLeft = b - 1
	cP = Fn1018(m, n)
	a = m.M
	b = m.StepsLeft
	K = cP
	goto aD
aE:
	bk = base.B2i32(-1 <= K)
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
aH:
	m.StepsLeft = b - 1
	cR = Fn1018(m, n)
	a = m.M
	b = m.StepsLeft
	j = cR
	goto aI
aJ:
	cS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(cS-L <= j) {
		bm = j + L
		*(*int32)(unsafe.Add(a, uint32(f)+52)) = bm
		cT = 0
		*(*uint8)(unsafe.Add(a, uint32(bm+av))) = uint8(cT)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	goto b
y:
	bo = 0
	m.StepsLeft = b - 1
	c0 = Fn8438(m, f, j+L+1, bo, l4)
	a = m.M
	b = m.StepsLeft
	if c0 == bo {
		goto b
	}
	if j != 0 {
		goto aK
	}
aL:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bp = c3 + j
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bp
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c4+bp))) = uint8(c5)
	goto b
aK:
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	base.MemoryCopy(m, c1+c2, n, j)
	goto aL
ab:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(bs)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	m.StepsLeft = b - 1
	m.T0[c7].(func(*base.Module, int32, int32, int32, int32, int32))(m, bs, s, c+132, l3, l4)
	a = m.M
	b = m.StepsLeft
	az = a8
	aA = ax
	aB = a7
	goto r
ac:
	R = bv
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(R)+64))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = db - 1
	bw = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if bw != 0 {
		R = bw
		goto aM
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto ah
ai:
	T = bA
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = *(*int32)(unsafe.Add(a, uint32(T)+64))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = df - 1
	bB = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if bB != 0 {
		T = bB
		goto aN
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto al
am:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto an
}
func Fn9282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a6, c, Z, e, aa, D, E, j, a7, a8, a9, F, ba, G, ab int32
	var ac, bb, ad, z, ae, af, H, ag, ah, ai, aj, bc, ak, f, bd, be int32
	var al, bf, am, bg, an, I, J, ao, bh, ap, bi, aq, bj, ar, bk, bl int32
	var bm, as, bn, k, l, bo, K, n, bp, L, o, at, g, au, A, av int32
	var aw, N, B, bq, O, p, br, P, bs, ax, ay, bt, t, az, q, aA int32
	var C, bu, Q, d, bv, u, bw, aB, h, bx, R, aC, aD, by, aE, bz int32
	var aF, aG, bA, aH, bB, S, r, bC, aI, aJ, aK, bD, aL, aM, bE, aN int32
	var aO, bF, v, aP, T, bG, bH, aQ, bI, aR, bJ, aS, bK, aT, U, bL int32
	var aU, i, aV, V, aW, aX, bM, w, bN, bO, W, bP, aY, aZ, a0, a1 int32
	var x, X, bQ, bR, bS, bT, a2, a3, bU, a4, bV, Y, a5, y, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int64
	var cd int64
	_, _, _, _, _, _ = bc, bt, bA, bD, bE, bF
	s = 0
	a6 = m.G0
	c = a6 - 80
	m.G0 = c
	Z = 4
	e = l3 + Z
	base.MemoryFill(m, e, s, int32(129))
	*(*int32)(unsafe.Add(a, uint32(l2)+3204)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = s
	aa = l2 + Z
	D = l3 + 100
	E = l3 + 68
	j = s
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	m.StepsLeft = b - 1
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, l1, j, c+76)
	a = m.M
	b = m.StepsLeft
	if a9 != 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	F = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ab = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ab)
	ac = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if F&ab != 0 {
		goto o
	}
	ad = bb
p:
	if F < 0 {
		goto q
	}
	z = F >> 5
r:
	if j < z {
		goto s
	}
	ae = z
t:
	af = 0
	if af <= j {
		goto u
	}
	H = af
v:
	ag = z - H
	if G < ag {
		goto w
	}
	ah = ag
x:
	ai = 0
	if ai <= G {
		goto y
	}
	aj = ai
z:
	m.StepsLeft = b - 1
	bc = Fn8759(m, c+12, ac, ac, ad, H, aj)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+3204))
	*(*int32)(unsafe.Add(a, uint32(l2)+3204)) = ak + 1
	f = aa + ak<<6
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bd&4 == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+16))
	al = be - 4
	bf = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bf - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = bg - 4
	if an == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
c:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(I)
	J = base.I32_extend16_s(I)
	if I&2 != 0 {
		goto A
	}
	bX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = bX
	if 0 <= J {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bk
a:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+3204))
	if bm < 50 {
		j = bl + j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
B:
	k = s
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = aa + k<<6
	bo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if K < 0 {
		goto D
	}
	n = K >> 5
E:
	if n == 0 {
		x = k
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if K&2 != 0 {
		goto F
	}
	L = bp
G:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if o == 39 {
		goto H
	}
	if 2 <= n {
		goto I
	}
J:
	i = 25869328
	aV = 71
	V = 85
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = i + 16
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if o != aV&65535 {
		goto L
	}
	if aX&65535 == o {
		goto M
	}
N:
	w = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*uint8)(unsafe.Add(a, uint32(l3+84+w))) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(w+E))) = uint8(o)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(w+D))) = uint8(bN)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(i+10))))
	*(*uint8)(unsafe.Add(a, uint32(w+(l3+116)))) = uint8(bO)
	W = int32(*(*int16)(unsafe.Add(a, uint32(i+8))))
	if 0 < W {
		goto O
	}
	a0 = W
P:
	*(*int32)(unsafe.Add(a, uint32(e+w<<2))) = base.I32_extend16_s(a0)
	x = k
b:
	X = x + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+3204))
	if X < bQ {
		k = X
		goto C
	}
Q:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+96)))
	if bR == 0 {
		goto d
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+98)))
	if bS == 0 {
		goto d
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+97)))
	if bT != 0 {
		goto d
	}
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+129)) = uint8(a2)
	a3 = 115
	*(*uint8)(unsafe.Add(a, uint32(l3)+113)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(l3)+97)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(l3)+81)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = 257
d:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+95)))
	if bU == 0 {
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+79)))
	if base.B2i32(a4 != 104)&base.B2i32(a4 != 75) == 0 {
		goto R
	}
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+126)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(l3)+110)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(l3)+94)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(l3)+78)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = y
e:
	bY = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+92))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = cd
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+132)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+136)) = uint8(bW)
	m.G0 = c + 80
	m.StepsLeft = b
	return
n:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+3204))
	if bn <= as {
		goto Q
	}
	goto B
o:
	ad = l1 + 6
	goto p
q:
	z = ba
	goto r
s:
	ae = j
	goto t
u:
	H = ae
	goto v
w:
	ah = G
	goto x
y:
	aj = ah
	goto z
A:
	if f == c+12 {
		goto h
	}
	ao = J >> 5 << 1
	if ao == 0 {
		goto h
	}
	base.MemoryCopy(m, f+6, c+18, ao)
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	if J&4 == 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ap = bh - 4
	bi = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bi - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	if aq != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = bj - 4
	if ar == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	n = bo
	goto E
F:
	L = l + 6
	goto G
H:
	at = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	g = c + 12
	au = c + 8
	A = *(*int32)(unsafe.Add(a, uint32(au)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if av&1 != 0 {
		goto S
	}
	aw = av & 30
T:
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(aw)
	N = l2 + 4
	B = N + A<<6
	bq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(B)+4)))
	if O < 0 {
		goto U
	}
	p = O >> 5
V:
	if p == 0 {
		t = A
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if O&2 != 0 {
		goto W
	}
	P = br
X:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if bs != 39 {
		t = A
		goto i
	}
	ax = 0
	if ax < p {
		goto Y
	}
	ay = ax
Z:
	m.StepsLeft = b - 1
	bt = Fn8749(m, g, P, p>>31&p, ay)
	a = m.M
	b = m.StepsLeft
	t = A + 1
i:
	az = *(*int32)(unsafe.Add(a, uint32(l2)+3204))
	if az <= t {
		T = t
		goto j
	}
	q = t
	aA = az
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = N + q<<6
	bu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(C)+4)))
	if Q < 0 {
		goto ab
	}
	d = Q >> 5
ac:
	if d != 0 {
		goto ad
	}
ae:
	v = q + 1
k:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+3204))
	if v < aP {
		q = v
		aA = aP
		goto aa
	}
	T = v
j:
	*(*int32)(unsafe.Add(a, uint32(au))) = T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bG&4 == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aQ = bH - 4
	bI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = bI - 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if aR != 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aS = bJ - 4
	if aS == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
f:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = bK
	goto b
S:
	aw = at
	goto T
U:
	p = bq
	goto V
W:
	P = B + 6
	goto X
Y:
	ay = p
	goto Z
g:
	aN = 0
	if aN < d {
		goto af
	}
	aO = aN
ag:
	m.StepsLeft = b - 1
	bF = Fn8749(m, g, u, d>>31&d, aO)
	a = m.M
	b = m.StepsLeft
	T = q
	goto j
ab:
	d = bu
	goto ac
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if Q&2 != 0 {
		goto ah
	}
	u = bv
ai:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if bw == 39 {
		goto aj
	}
	aL = 0
	if aL < d {
		goto ak
	}
	aM = aL
al:
	m.StepsLeft = b - 1
	bE = Fn8749(m, g, u, d>>31&d, aM)
	a = m.M
	b = m.StepsLeft
	goto ae
ah:
	u = C + 6
	goto ai
aj:
	aB = q + 1
	if aA <= aB {
		goto g
	}
	h = N + aB<<6
	bx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if R < 0 {
		goto am
	}
	aC = R >> 5
an:
	if aC == 0 {
		goto g
	}
	aD = h + 6
	by = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if R&2 != 0 {
		goto ao
	}
	aE = by
ap:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if bz != 39 {
		goto g
	}
	aF = 0
	if aF < d {
		goto aq
	}
	aG = aF
ar:
	m.StepsLeft = b - 1
	bA = Fn8749(m, g, u, d>>31&d, aG)
	a = m.M
	b = m.StepsLeft
	aH = q + 2
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	S = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if S < 0 {
		goto as
	}
	r = S >> 5
at:
	if r == 0 {
		v = aH
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if S&2 != 0 {
		goto au
	}
	aI = bC
av:
	aJ = 0
	if aJ < r {
		goto aw
	}
	aK = aJ
ax:
	m.StepsLeft = b - 1
	bD = Fn8749(m, g, aI, r>>31&r, aK)
	a = m.M
	b = m.StepsLeft
	v = aH
	goto k
am:
	aC = bx
	goto an
ao:
	aE = aD
	goto ap
aq:
	aG = d
	goto ar
as:
	r = bB
	goto at
au:
	aI = aD
	goto av
aw:
	aK = r
	goto ax
ak:
	aM = d
	goto al
af:
	aO = d
	goto ag
I:
	aT = n - 1
	U = L + 2
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if o != bL {
		x = k
		goto b
	}
	aU = aT - 1
	if aU != 0 {
		aT = aU
		U = U + 2
		goto ay
	}
	goto J
l:
	i = aW
	aV = a1
	V = V - 1
	goto K
L:
	if V == 0 {
		x = k
		goto b
	}
	a1 = aX
	goto l
M:
	bM = int32(*(*int16)(unsafe.Add(a, uint32(i+26))))
	if bM <= n {
		a1 = o
		goto l
	}
	goto N
O:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if aY < 0 {
		goto az
	}
	aZ = aY >> 5
aA:
	a0 = W + aZ
	goto P
az:
	aZ = bP
	goto aA
R:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+94)))
	if bV != 0 {
		goto e
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+126)) = uint8(Y)
	a5 = 97
	*(*uint8)(unsafe.Add(a, uint32(l3)+110)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(l3)+94)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(l3)+78)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(l3)+132)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = -259
	goto e
}
func Fn9308(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, a0, c, a1, a2, G, H, d, I, a3, J, K, a4, L, a5, N int32
	var O, h, a6, a7, a8, P, Q, i, a9, ba, bb, R, S, j, bc, bd int32
	var be, T, U, k, bf, bg, bh, V, W, l, bi, bj, bk, X, Y, n int32
	var bl, bm, bn, Z, aa, o, bo, bp, bq, ab, ac, p, br, bs, bt, ad int32
	var ae, q, bu, bv, bw, af, ag, r, bx, by, bz, ah, ai, s, bA, bB int32
	var bC, aj, ak, t, bD, bE, bF, al, am, u, bG, bH, bI, an, ao, v int32
	var bJ, bK, bL, ap, aq, w, bM, bN, bO, ar, as, at, bP, e, f, x int32
	var bQ, au, bR, av, bS, aw, bT, bU, bV, ax, bW, ay, bX, az, bY, bZ int32
	var aA, b0, aB, b1, aC, b2, b3, aD, b4, aE, aF, y, b5, b6, b7, aG int32
	var aH, z, b8, b9, ca, aI, aJ, A, cb, cc, cd, aK, aL, B, ce, cf int32
	var cg, aM, aN, C, ch, ci, cj, aO, aP, D, ck, cl, cm, aQ, aR, aS int32
	var cn, aT, aU, co, aV, cp, aW, aX, E, cq, cr, cs, aY, aZ, g, ct int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a3, a6, a9, bc, bf, bi, bl, bo, br, bu, bx, bA, bD, bG, bJ, bM
	_, _, _, _, _, _, _, _, _, _ = bP, b5, b8, cb, ce, ch, ck, cn, cq, ct
	F = 0
	a0 = m.G0
	c = a0 - 16
	m.G0 = c
	a1 = 46
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if G < F {
		goto e
	}
	H = G >> 5
f:
	d = c + 14
	I = 1
	m.StepsLeft = b - 1
	a3 = Fn8759(m, l0+4, F, H, d, 0, I)
	a = m.M
	b = m.StepsLeft
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	if J&I != 0 {
		goto g
	}
	K = J & 30
h:
	*(*uint16)(unsafe.Add(a, uint32(l0)+72)) = uint16(K)
	a4 = 59
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(a4)
	L = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	N = int32(*(*int16)(unsafe.Add(a, uint32(l0)+136)))
	if N < L {
		goto i
	}
	O = N >> 5
j:
	h = 0
	m.StepsLeft = b - 1
	a6 = Fn8759(m, l0+132, L, O, d, h, 1)
	a = m.M
	b = m.StepsLeft
	a7 = 37
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	P = int32(*(*int16)(unsafe.Add(a, uint32(l0)+200)))
	if P < h {
		goto k
	}
	Q = P >> 5
l:
	i = 0
	m.StepsLeft = b - 1
	a9 = Fn8759(m, l0+196, h, Q, d, i, 1)
	a = m.M
	b = m.StepsLeft
	ba = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	R = int32(*(*int16)(unsafe.Add(a, uint32(l0)+264)))
	if R < i {
		goto m
	}
	S = R >> 5
n:
	j = 0
	m.StepsLeft = b - 1
	bc = Fn8759(m, l0+260, i, S, d, j, 1)
	a = m.M
	b = m.StepsLeft
	bd = 49
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bd)
	be = *(*int32)(unsafe.Add(a, uint32(l0)+1164))
	T = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1160)))
	if T < j {
		goto o
	}
	U = T >> 5
p:
	k = 0
	m.StepsLeft = b - 1
	bf = Fn8759(m, l0+1156, j, U, d, k, 1)
	a = m.M
	b = m.StepsLeft
	bg = 50
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+1228))
	V = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1224)))
	if V < k {
		goto q
	}
	W = V >> 5
r:
	l = 0
	m.StepsLeft = b - 1
	bi = Fn8759(m, l0+1220, k, W, d, l, 1)
	a = m.M
	b = m.StepsLeft
	bj = 51
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+1292))
	X = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1288)))
	if X < l {
		goto s
	}
	Y = X >> 5
t:
	n = 0
	m.StepsLeft = b - 1
	bl = Fn8759(m, l0+1284, l, Y, d, n, 1)
	a = m.M
	b = m.StepsLeft
	bm = 52
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+1356))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1352)))
	if Z < n {
		goto u
	}
	aa = Z >> 5
v:
	o = 0
	m.StepsLeft = b - 1
	bo = Fn8759(m, l0+1348, n, aa, d, o, 1)
	a = m.M
	b = m.StepsLeft
	bp = 53
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bp)
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+1420))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1416)))
	if ab < o {
		goto w
	}
	ac = ab >> 5
x:
	p = 0
	m.StepsLeft = b - 1
	br = Fn8759(m, l0+1412, o, ac, d, p, 1)
	a = m.M
	b = m.StepsLeft
	bs = 54
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+1484))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1480)))
	if ad < p {
		goto y
	}
	ae = ad >> 5
z:
	q = 0
	m.StepsLeft = b - 1
	bu = Fn8759(m, l0+1476, p, ae, d, q, 1)
	a = m.M
	b = m.StepsLeft
	bv = 55
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+1548))
	af = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1544)))
	if af < q {
		goto A
	}
	ag = af >> 5
B:
	r = 0
	m.StepsLeft = b - 1
	bx = Fn8759(m, l0+1540, q, ag, d, r, 1)
	a = m.M
	b = m.StepsLeft
	by = 56
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(by)
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+1612))
	ah = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1608)))
	if ah < r {
		goto C
	}
	ai = ah >> 5
D:
	s = 0
	m.StepsLeft = b - 1
	bA = Fn8759(m, l0+1604, r, ai, d, s, 1)
	a = m.M
	b = m.StepsLeft
	bB = 57
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+1676))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1672)))
	if aj < s {
		goto E
	}
	ak = aj >> 5
F:
	t = 0
	m.StepsLeft = b - 1
	bD = Fn8759(m, l0+1668, s, ak, d, t, 1)
	a = m.M
	b = m.StepsLeft
	bE = 35
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	al = int32(*(*int16)(unsafe.Add(a, uint32(l0)+328)))
	if al < t {
		goto G
	}
	am = al >> 5
H:
	u = 0
	m.StepsLeft = b - 1
	bG = Fn8759(m, l0+324, t, am, d, u, 1)
	a = m.M
	b = m.StepsLeft
	bH = 43
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bH)
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	an = int32(*(*int16)(unsafe.Add(a, uint32(l0)+456)))
	if an < u {
		goto I
	}
	ao = an >> 5
J:
	v = 0
	m.StepsLeft = b - 1
	bJ = Fn8759(m, l0+452, u, ao, d, v, 1)
	a = m.M
	b = m.StepsLeft
	bK = 45
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(l0)+392)))
	if ap < v {
		goto K
	}
	aq = ap >> 5
L:
	w = 0
	m.StepsLeft = b - 1
	bM = Fn8759(m, l0+388, v, aq, d, w, 1)
	a = m.M
	b = m.StepsLeft
	bN = 164
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	ar = int32(*(*int16)(unsafe.Add(a, uint32(l0)+520)))
	if ar < w {
		goto M
	}
	as = ar >> 5
N:
	at = 0
	m.StepsLeft = b - 1
	bP = Fn8759(m, l0+516, w, as, d, at, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25871568
	e = l0 + 580
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if f&16 == at {
		goto O
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25871568
	b3 = 46
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(b3)
	aD = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(l0)+648)))
	if aE < aD {
		goto P
	}
	aF = aE >> 5
Q:
	y = 0
	m.StepsLeft = b - 1
	b5 = Fn8759(m, l0+644, aD, aF, d, y, 1)
	a = m.M
	b = m.StepsLeft
	b6 = 69
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(b6)
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(l0)+712)))
	if aG < y {
		goto R
	}
	aH = aG >> 5
S:
	z = 0
	m.StepsLeft = b - 1
	b8 = Fn8759(m, l0+708, y, aH, d, z, 1)
	a = m.M
	b = m.StepsLeft
	b9 = 8240
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(l0)+776)))
	if aI < z {
		goto T
	}
	aJ = aI >> 5
U:
	A = 0
	m.StepsLeft = b - 1
	cb = Fn8759(m, l0+772, z, aJ, d, A, 1)
	a = m.M
	b = m.StepsLeft
	cc = 42
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+844))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(l0)+840)))
	if aK < A {
		goto V
	}
	aL = aK >> 5
W:
	B = 0
	m.StepsLeft = b - 1
	ce = Fn8759(m, l0+836, A, aL, d, B, 1)
	a = m.M
	b = m.StepsLeft
	cf = 8734
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(cf)
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(l0)+904)))
	if aM < B {
		goto X
	}
	aN = aM >> 5
Y:
	C = 0
	m.StepsLeft = b - 1
	ch = Fn8759(m, l0+900, B, aN, d, C, 1)
	a = m.M
	b = m.StepsLeft
	ci = 65533
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(ci)
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+972))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(l0)+968)))
	if aO < C {
		goto Z
	}
	aP = aO >> 5
aa:
	D = 0
	m.StepsLeft = b - 1
	ck = Fn8759(m, l0+964, C, aP, d, D, 1)
	a = m.M
	b = m.StepsLeft
	cl = 64
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(cl)
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+1036))
	aQ = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1032)))
	if aQ < D {
		goto ab
	}
	aR = aQ >> 5
ac:
	aS = 1
	m.StepsLeft = b - 1
	cn = Fn8759(m, l0+1028, D, aR, d, 0, aS)
	a = m.M
	b = m.StepsLeft
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1096)))
	if aT&aS != 0 {
		goto ad
	}
	aU = aT & 30
ae:
	*(*uint16)(unsafe.Add(a, uint32(l0)+1096)) = uint16(aU)
	co = 215
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(co)
	aV = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+1740))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1736)))
	if aW < aV {
		goto af
	}
	aX = aW >> 5
ag:
	E = 0
	m.StepsLeft = b - 1
	cq = Fn8759(m, l0+1732, aV, aX, d, E, 1)
	a = m.M
	b = m.StepsLeft
	cr = 126
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(cr)
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+1804))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1800)))
	if aY < E {
		goto ah
	}
	aZ = aY >> 5
ai:
	g = 0
	m.StepsLeft = b - 1
	ct = Fn8759(m, l0+1796, E, aZ, d, g, 1)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+2426)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2036)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+1924)) = 48
	*(*uint16)(unsafe.Add(a, uint32(l0)+2424)) = uint16(g)
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	H = a2
	goto f
g:
	K = 2
	goto h
i:
	O = a5
	goto j
k:
	Q = a8
	goto l
m:
	S = bb
	goto n
o:
	U = be
	goto p
q:
	W = bh
	goto r
s:
	Y = bk
	goto t
u:
	aa = bn
	goto v
w:
	ac = bq
	goto x
y:
	ae = bt
	goto z
A:
	ag = bw
	goto B
C:
	ai = bz
	goto D
E:
	ak = bC
	goto F
G:
	am = bF
	goto H
I:
	ao = bI
	goto J
K:
	aq = bL
	goto L
M:
	as = bO
	goto N
O:
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if x == 0 {
		goto aj
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(x+4))))
	if bU == 0 {
		goto ak
	}
	if f&4 == 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ax = bV - 4
	bW = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bW - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	az = bX - 4
	if az == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
b:
	bY = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bY)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto a
aj:
	if f&4 == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = bQ - 4
	bR = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bR - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aw = bS - 4
	if aw == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
c:
	bT = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bT)
	goto a
ak:
	if f&4 == 0 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = bZ - 4
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = b1 - 4
	if aC == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
d:
	b2 = 72
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(b2)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 3
	goto a
P:
	aF = b4
	goto Q
R:
	aH = b7
	goto S
T:
	aJ = ca
	goto U
V:
	aL = cd
	goto W
X:
	aN = cg
	goto Y
Z:
	aP = cj
	goto aa
ab:
	aR = cm
	goto ac
ad:
	aU = 2
	goto ae
af:
	aX = cp
	goto ag
ah:
	aZ = cs
	goto ai
}
func Fn9895(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, i, ae, af, a9, ba, ag, ah, ai, z, aj, ak, K, A, bb int32
	var bc, bd, al, f, am, r, an, s, ao, B, be, bf, p, bg, ap, bh int32
	var L, bi, bj, C, aq, de, df, D, ar, dg, dh, di, bk, bl, bm, bn int32
	var dj, bo, as, N, dk, dl, t, O, at, bp, bq, br, bs, bt, bu, au int32
	var E, av, bv, dm, bw, bx, by, aw, bz, bA, bB, bC, ax, F, bD, bE int32
	var ay, az, bF, bG, bH, bI, bJ, aA, aB, aC, bK, bL, bM, bN, aD, bO int32
	var aE, aF, aG, aH, aI, aJ, bP, k, P, u, Q, bQ, dn, R, S, do int32
	var aK, bR, c, G, dp, dq, bS, aL, e, T, bT, bU, aM, U, aN, bV int32
	var dr, bW, bX, bY, bZ, d, l, V, v, aO, b0, aP, aQ, b1, ds, aR int32
	var b2, b3, b4, b5, b6, b7, g, h, b8, dt, b9, du, ca, dv, cb, dw int32
	var cc, dx, cd, dy, ce, dz, cf, dA, W, cg, dB, dC, dD, dE, ch, X int32
	var Y, ci, cj, ck, aS, cl, dF, aT, cm, dG, dH, w, cn, co, dI, cp int32
	var cq, dJ, cr, cs, dK, ct, cu, dL, cv, Z, cw, cx, cy, cz, cA, cB int32
	var aU, cC, dM, cD, aV, cE, cF, cG, cH, H, aW, cI, I, J, aX, cJ int32
	var cK, cL, x, cM, cN, cO, aY, cP, aZ, a0, dN, cQ, cR, cS, cT, cU int32
	var cV, aa, n, o, cW, dO, cX, dP, cY, dQ, cZ, dR, c0, dS, c1, dT int32
	var c2, dU, ab, dV, c3, c4, dW, a1, dX, c5, a2, dY, ac, c6, c7, c8 int32
	var dZ, c9, d0, d1, a3, da, a4, a5, db, a6, d2, a7, dc, dd, d3, d4 int32
	var d5, d6, d7, y, ad, d8, a8, d9 int32
	j = 0
	q = m.G0
	i = q + -64
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((ae-48)&255) < 10 {
		ag = 1
		ah = l1
		ai = j
		z = j
		aj = l1
		goto g
	}
	af = 0
	switch ae - 43 {
	case 0:
		goto u
	default:
		p = l1
		bg = ae
		ap = af
		bh = j
		L = j
	case 2:
		goto v
	case 3:
		goto w
	}
x:
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bi
	if base.B2i32(bg == 0)|bh != 0 {
		ad = bi
		goto c
	}
	bj = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bj)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	C = bj
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(p+C))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[85]))))
	if aq == de {
		goto l
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[86]))))
	if aq == df {
		goto l
	}
	D = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p+D))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[87]))))
	if ar != dg {
		goto A
	}
B:
	if ar == 0 {
		goto m
	}
	D = D + 1
	goto z
d:
	m.G0 = i - -64
	m.StepsLeft = b
	return
h:
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = d9 | a8
	goto d
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	d8 = 32
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(d8)
	a8 = ad
	goto h
a:
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if y == 0 {
		goto d
	}
	if y&221 == 0 {
		a8 = y
		goto h
	}
	if y&1073741824 == 0 {
		ad = y
		goto c
	}
	a8 = y & -1073741825
	goto h
n:
	if uint32(k) <= uint32(u) {
		c = P
		G = u
		goto i
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if dn != 48 {
		c = P
		G = u
		goto i
	}
	R = P
	S = u
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	switch do - 46 {
	case 0:
		aK = R
		goto o
	default:
		c = R
		G = S
	case 2:
		goto D
	}
i:
	dp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c <= dp {
		goto E
	}
	if c <= 49 {
		goto F
	}
	bS = c
G:
	m.StepsLeft = b - 1
	aL = Fn1061(m, bS)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		e = aL
		T = aL
		goto j
	}
	ad = 16
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	bP = aJ
	k = aE
	P = aF
	u = aG
	Q = aH
	bQ = aI
	goto n
H:
	if B == 0 {
		goto I
	}
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bw
	if B|32 != 101 {
		ad = bw
		goto c
	}
	bx = 1
	by = f + bx
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	bz = base.B2i32(aw == 45) | base.B2i32(aw == 43)
	if bz != 0 {
		goto J
	}
	bA = bx
K:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f+bA))))
	if bB == 0 {
		goto a
	}
	if bz != 0 {
		goto L
	}
	bC = by
M:
	ax = bB
	F = bC + 1
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax&255 != 48 {
		goto O
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bD != 0 {
		ax = bD
		F = F + 1
		goto N
	}
O:
	bE = 0
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(F-1))))
	if uint32((ay-58)&255) < 246 {
		goto P
	}
	az = bE
	bF = 0
	bG = ay
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = 255
	bI = bF*10 + bG&bH - 48
	bJ = az + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+F))))
	if 245 < uint32((aA-58)&bH) {
		az = bJ
		bF = bI
		bG = aA
		goto Q
	}
	aB = bJ
	aC = bI
	bK = aA
R:
	if bK&255 != 0 {
		goto a
	}
	bL = 1999999998
	if aB != 10 {
		goto S
	}
	bM = aC
T:
	if 49 < base.I32_extend8_s(ax) {
		goto U
	}
	bN = bM
V:
	if uint32(aB) < 10 {
		goto W
	}
	aD = bN
X:
	if aw == 45 {
		goto Y
	}
	bO = aD
Z:
	aE = K
	aF = A
	aG = r
	aH = s
	aI = z
	aJ = bO
	goto k
g:
	ak = l1
	K = aj
	A = ag
	bb = ah
	bc = ai
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = ak
	am = ak + 1
	an = bb
	ao = bc
	bd = al
	f = am
	r = an
	s = ao
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((B-48)&255) <= 9 {
		goto ac
	}
	if base.B2i32(B != 46)|s == 0 {
		goto ad
	}
	if K != 0 {
		goto H
	}
	p = f
	bg = B
	ap = A
	bh = s
	L = z
	goto x
p:
	ag = af
	ah = ba
	ai = a9
	z = j
	aj = 0
	goto g
w:
	a9 = l1
	ba = l1 + 1
	goto p
v:
	ag = af
	ah = l1 + 1
	ai = j
	z = 128
	aj = 0
	goto g
u:
	a9 = j
	ba = l1 + 1
	goto p
ac:
	ak = f
	K = f
	A = A + 1
	bb = r
	bc = s
	goto aa
ad:
	be = 1
	bf = bd + be
	al = bf
	am = f + be
	an = r + base.B2i32(f == r)
	ao = bf
	bd = al
	f = am
	r = an
	s = ao
	goto ab
ae:
	bk = 32
	bl = L | bk
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bl)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bm|bk != 115 {
		goto af
	}
	bn = L | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bn)
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	bo = dj
	as = bn
	N = p + 1
ag:
	if (bo|32)&255 != 110 {
		goto a
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if dk|32 != 97 {
		goto a
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	if dl|32 != 110 {
		goto a
	}
	t = N + 3
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if O != 48 {
		goto ai
	}
	t = t + 1
	goto ah
aj:
	di = L | 64
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(di)
	goto d
m:
	goto aj
l:
	if aq == 0 {
		goto m
	}
	C = C + 1
	goto y
A:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[88]))))
	if ar != dh {
		goto ae
	}
	goto B
af:
	bo = bm
	as = bl
	N = p
	goto ag
ai:
	if O == 0 {
		goto d
	}
	if 246 <= uint32((O-58)&255) {
		goto ak
	}
	bu = O
	au = 0
	E = ap
al:
	if bu&255 != 0 {
		goto a
	}
	av = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E < bv {
		aE = au
		aF = E
		aG = t
		aH = av
		aI = as
		aJ = av
		goto k
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if dm != 0 {
		goto a
	}
	if E <= bv {
		aE = au
		aF = E
		aG = t
		aH = av
		aI = as
		aJ = 0
		goto k
	}
	goto a
ak:
	at = t - 1
	bp = ap
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = 1
	br = at + bq
	bs = bp + bq
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(at+2))))
	if 245 < uint32((bt-58)&255) {
		at = br
		bp = bs
		goto am
	}
	bu = bt
	au = br
	E = bs
	goto al
I:
	bP = 0
	k = K
	P = A
	u = r
	Q = s
	bQ = z
	goto n
J:
	bA = 2
	goto K
L:
	bC = f + 2
	goto M
P:
	aB = bE
	aC = 0
	bK = ay
	goto R
S:
	bM = bL
	goto T
U:
	bN = bL
	goto V
W:
	aD = aC
	goto X
Y:
	bO = 0 - aD
	goto Z
an:
	c = aK
	G = k
	goto i
o:
	bR = S + 1
	if bR != k {
		R = aK
		S = bR
		goto C
	}
	goto an
D:
	aK = R - 1
	goto o
j:
	if uint32(Q) < uint32(k) {
		goto ao
	}
	bT = 0
ap:
	if Q != 0 {
		goto aq
	}
	bU = 0
ar:
	aM = bU + bP
	if uint32(G) <= uint32(k) {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aM
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	bY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bY < c {
		goto au
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d6-c < aM {
		goto av
	}
q:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
aw:
	m.StepsLeft = b - 1
	Fn9897(m, l0, l2, q+-52, q+-56)
	a = m.M
	b = m.StepsLeft
ax:
	if T == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto a
E:
	e = l0 + 9
	T = 0
	goto j
F:
	if c < 46 {
		e = q + -48
		T = 0
		goto j
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))))
	bS = dq
	goto G
ao:
	bT = Q - k
	goto ap
aq:
	bU = bT
	goto ar
as:
	U = e
	aN = k
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bV != 46 {
		goto az
	}
	bW = U
aA:
	bX = aN - 1
	if uint32(G) <= uint32(bX) {
		U = bW
		aN = bX
		goto ay
	}
	goto at
az:
	dr = bV - 48
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(dr)
	bW = U + 1
	goto aA
au:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bZ
	d = q + -52
	l = q + -56
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = c - V
	if v <= bZ {
		goto aB
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dD + v
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = dE | 2048
	ch = 1
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X <= ch {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	if V < 0 {
		goto e
	}
	Y = ch
aD:
	if v == 1 {
		H = e
		aW = Y
		cI = 0
		goto aE
	}
	ci = c + (V ^ -1)
	cj = 3
	ck = ci & cj
	if uint32(cj) <= uint32(v-2) {
		goto aF
	}
	cz = e
	cA = Y
aG:
	cB = ck
	aU = cz
	cC = cA
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if dM != 0 {
		goto aI
	}
	aV = cC
aJ:
	cE = 1
	cF = cB - cE
	if cF != 0 {
		cB = cF
		aU = aU + cE
		cC = aV
		goto aH
	}
	cG = aV
aK:
	cH = v - 1
	H = e + cH
	aW = cG
	cI = cH
aE:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	J = v - cI
	aX = J - 1
	if aX == 0 {
		goto aL
	}
	c4 = aX << 2
	dW = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[90])))
	a1 = int32(uint32(dW*int32(uint32(I)>>(uint(aX)%32))) >> 17)
	dX = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[91])))
	if I != a1*dX {
		goto aM
	}
	c5 = aW
aN:
	a2 = int32(uint32(a1*6554) >> 16)
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(a1+a2*-10)+uint32(_consts[92]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = c5 + dY
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac <= 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	c6 = 1 - J
	if ac-c6 <= 0 {
		goto b
	}
	c7 = 1
	c8 = 2
	dZ = *(*int32)(unsafe.Add(a, uint32(c6<<(uint(c8)%32))+uint32(_consts[91])))
	c9 = J << (uint(c8) % 32)
	d0 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[91])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[90])))
	a3 = H + c7
	da = a2
	a4 = l0 + 9
	a5 = ac - c7
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a6 = int32(uint32(int32(uint32(db)>>(uint(J)%32))*d1) >> 17)
	d2 = da + (db-a6*d0)*dZ
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(d2)
	if a5 <= 0 {
		goto b
	}
	a7 = 1
	dc = a4 + a7
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(a6)
	dd = a5 - a7
	if 0 < J+dd {
		a3 = a3 + a7
		da = a6
		a4 = dc
		a5 = dd
		goto aO
	}
b:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d4 == 0 {
		goto f
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d5 | 32
f:
	goto aw
aB:
	aO = l0 + 9
	if e != aO {
		goto aP
	}
aQ:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if dB == 0 {
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = dC | 2080
	goto f
aP:
	if c <= 0 {
		goto s
	}
	b0 = c & 7
	if b0 == 0 {
		goto aR
	}
	aP = e
	aQ = aO
	b1 = b0
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(ds)
	aR = 1
	b2 = aP + aR
	b3 = aQ + aR
	b4 = b1 - aR
	if b4 != 0 {
		aP = b2
		aQ = b3
		b1 = b4
		goto aS
	}
	b5 = b2
	b6 = b3
	b7 = c & -8
aT:
	if uint32(c) < 8 {
		goto s
	}
	g = b5
	h = b6
	b8 = b7 + 8
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(dt)
	b9 = 1
	du = int32(*(*uint8)(unsafe.Add(a, uint32(g+b9))))
	*(*uint8)(unsafe.Add(a, uint32(h+b9))) = uint8(du)
	ca = 2
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(g+ca))))
	*(*uint8)(unsafe.Add(a, uint32(h+ca))) = uint8(dv)
	cb = 3
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(g+cb))))
	*(*uint8)(unsafe.Add(a, uint32(h+cb))) = uint8(dw)
	cc = 4
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(g+cc))))
	*(*uint8)(unsafe.Add(a, uint32(h+cc))) = uint8(dx)
	cd = 5
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(g+cd))))
	*(*uint8)(unsafe.Add(a, uint32(h+cd))) = uint8(dy)
	ce = 6
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(g+ce))))
	*(*uint8)(unsafe.Add(a, uint32(h+ce))) = uint8(dz)
	cf = 7
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(g+cf))))
	*(*uint8)(unsafe.Add(a, uint32(h+cf))) = uint8(dA)
	W = 8
	cg = b8 - W
	if W < cg {
		g = g + W
		h = h + W
		b8 = cg
		goto aU
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto aQ
aR:
	b5 = e
	b6 = aO
	b7 = c
	goto aT
aF:
	w = e
	cn = Y
	co = ci & -4
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if dI != 0 {
		goto aW
	}
	cq = cn
aX:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	if dJ != 0 {
		goto aY
	}
	cs = cq
aZ:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	if dK != 0 {
		goto a0
	}
	cu = cs
a1:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(w+3))))
	if dL != 0 {
		goto a2
	}
	Z = cu
a3:
	cw = 4
	cx = w + cw
	cy = co - cw
	if cy != 0 {
		w = cx
		cn = Z
		co = cy
		goto aV
	}
	if ck == 0 {
		cG = Z
		goto aK
	}
	cz = cx
	cA = Z
	goto aG
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(dH)
	goto f
e:
	dG = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = dG | 32
	goto t
a4:
	if X == 1 {
		goto e
	}
	if 0 < c {
		goto a5
	}
a6:
	if X == 0 {
		goto t
	}
	goto e
aC:
	if V < 0 {
		goto a4
	}
	Y = X
	goto aD
a5:
	aS = e
	cl = c + 1
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if dF != 0 {
		goto a8
	}
	aT = 1
	cm = cl - aT
	if aT < cm {
		aS = aS + aT
		cl = cm
		goto a7
	}
	goto a6
a8:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto e
aW:
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	cq = cp
	goto aX
aY:
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	cs = cr
	goto aZ
a0:
	ct = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	cu = ct
	goto a1
a2:
	cv = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	Z = cv
	goto a3
aI:
	cD = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	aV = cD
	goto aJ
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(d3)
	goto b
aL:
	if 5 <= uint32(I) {
		goto a9
	}
	if I == 0 {
		goto ba
	}
	cL = 3
bb:
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
ba:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x <= 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	cM = l0 + 9
	cN = x & 7
	if cN == 0 {
		goto bc
	}
	cO = H
	aY = cM
	cP = cN
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 1
	a0 = cO + aZ
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(dN)
	cQ = aY + aZ
	cR = cP - aZ
	if cR != 0 {
		cO = a0
		aY = cQ
		cP = cR
		goto bd
	}
	cS = a0
	cT = cQ
	cU = x & -8
be:
	if uint32(x) < 8 {
		goto b
	}
	cV = cU + 8
	aa = 0
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = cT + aa
	o = cS + aa
	cW = 1
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(o+cW))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dO)
	cX = 2
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(o+cX))))
	*(*uint8)(unsafe.Add(a, uint32(n+cW))) = uint8(dP)
	cY = 3
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(o+cY))))
	*(*uint8)(unsafe.Add(a, uint32(n+cX))) = uint8(dQ)
	cZ = 4
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(o+cZ))))
	*(*uint8)(unsafe.Add(a, uint32(n+cY))) = uint8(dR)
	c0 = 5
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(o+c0))))
	*(*uint8)(unsafe.Add(a, uint32(n+cZ))) = uint8(dS)
	c1 = 6
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(o+c1))))
	*(*uint8)(unsafe.Add(a, uint32(n+c0))) = uint8(dT)
	c2 = 7
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(o+c2))))
	*(*uint8)(unsafe.Add(a, uint32(n+c1))) = uint8(dU)
	ab = 8
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(o+ab))))
	*(*uint8)(unsafe.Add(a, uint32(n+c2))) = uint8(dV)
	c3 = cV - ab
	if ab < c3 {
		cV = c3
		aa = aa + ab
		goto bf
	}
	goto b
a9:
	cJ = 5
	if I != cJ {
		goto bg
	}
	cK = aW + cJ
bh:
	cL = cK
	goto bb
bg:
	cK = 7
	goto bh
bc:
	cS = H
	cT = cM
	cU = x
	goto be
aM:
	c5 = 1
	goto aN
av:
	d7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aM-1 <= d7-bY {
		goto ax
	}
	goto q
	goto q
}
func Fn9939(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aK, c, aL, aM, P, r, Q, l, R, S, s, aN, aO, aP, aQ int32
	var aR, T, t, aS, aT, aU, aV, aW, aX, aY, aZ, U, a0, a1, a2, V int32
	var n, W, u, a3, a4, a5, a6, a7, X, v, a8, a9, ba, bb, bc, w int32
	var bd, h, o, Y, Z, aa, ab, ac, e, ad, ae, x, af, ag, ah, p int32
	var ai, y, be, bf, bg, bh, bi, aj, z, bj, bk, bl, bm, bn, bo, ak int32
	var bp, al, i, bq, j, am, A, an, ao, ap, aq, ar, f, g, as, br int32
	var at, bs, B, C, bt, D, au, bu, av, bv, aw, ax, E, F, G, ay int32
	var az, aA, H, aB, I, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, J int32
	var bG, bH, bI, bJ, bK, K, bL, bM, k, bN, bO, aC, bP, aD, bQ, aE int32
	var bR, bS, aF, bT, aG, bU, aH, d int32
	var L, bV, aI, bW, aJ float64
	var bX, bY, bZ, b0, b1, N, b2, b3, b4, b5, b6, O int64
	q = 0
	aK = m.G0
	c = aK - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = q
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if aL != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 1
	m.StepsLeft = b - 1
	Fn9937(m, l0, c+140)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = P
	if 0 < P {
		d = q
		goto a
	}
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if r == 0 {
		goto d
	}
	Q = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	L = *(*float64)(unsafe.Add(a, uint32(l)+8))
	if base.B2i32(l2 == Q)|base.F64_ne(L, l1) == Q {
		goto j
	}
	if base.F64_gt(l1, L) == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+36))
	m.StepsLeft = b - 1
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		goto k
	}
	V = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if l3 == n {
		d = V
		goto a
	}
	bV = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = bV
	W = *(*int32)(unsafe.Add(a, uint32(n)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if u != 0 {
		goto l
	}
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(W)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	m.StepsLeft = b - 1
	a7 = m.T0[a6].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = a7
	X = *(*int32)(unsafe.Add(a, uint32(n)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if v != 0 {
		goto n
	}
o:
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = bc
	d = V
a:
	m.G0 = c + 144
	m.StepsLeft = b
	return d
h:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if aM <= 0 {
		goto i
	}
	d = q
	goto a
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if w == 0 {
		goto p
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l0)+128)))
	ac = bd + (h + o)
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = base.I32_extend16_s(ac - 1)
	if e < ab {
		goto r
	}
	ad = base.B2i32(o <= e)
	if ad == 0 {
		goto s
	}
	x = base.I32_extend16_s(e - o)
	if x < h {
		goto t
	}
	af = aa + base.I32_extend16_s(x-h)<<3
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(af))))
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(af+4))))
	N = b0<<32 | b1
e:
	aI = base.F64_mul(base.F64_convert_i64_s(N), float64(1000))
	ag = 0
	if base.B2i32(base.F64_gt(l1, aI) == ag)&(base.B2i32(l2 == ag)|base.F64_ne(l1, aI)) != 0 {
		ac = e
		goto q
	}
	if e == ab {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ak = bo + e
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	al = 2
	i = *(*int32)(unsafe.Add(a, uint32(w+bp<<(uint(al)%32))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ak-1))))
	j = *(*int32)(unsafe.Add(a, uint32(w+bq<<(uint(al)%32))))
	if ad == 0 {
		goto v
	}
	A = base.I32_extend16_s(e - o)
	if A < h {
		goto w
	}
	an = aa + base.I32_extend16_s(A-h)<<3
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(an))))
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(an+4))))
	O = b5<<32 | b6
f:
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(ao)
	ap = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ap
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	aJ = base.F64_mul(base.F64_convert_i64_s(O), float64(1000))
	aq = 4
	ar = 0
	m.StepsLeft = b - 1
	f = Fn8750(m, c+76, j+aq, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn8750(m, c+12, i+aq, ar)
	a = m.M
	b = m.StepsLeft
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c)+80)))
	if as&1 != 0 {
		goto x
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if at&1 != 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = base.I32_extend16_s(as)
	if B < 0 {
		goto y
	}
	C = B >> 5
z:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	D = base.I32_extend16_s(at)
	if D < 0 {
		goto A
	}
	au = D >> 5
B:
	if C != au {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if B&2 != 0 {
		goto C
	}
	av = bu
D:
	bv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if D&2 != 0 {
		goto E
	}
	aw = bv
F:
	ax = C << 1
	E = 0
	if ax == E {
		I = E
		goto g
	}
	F = av
	G = aw
	ay = ax
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if az == aA {
		goto H
	}
	I = az - aA
g:
	if I != 0 {
		goto b
	}
I:
	bw = *(*int32)(unsafe.Add(a, uint32(j)+68))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if bw != bx {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(j)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if by != bz {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+60))
	m.StepsLeft = b - 1
	bC = m.T0[bB].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, aJ, 0, l3)
	a = m.M
	b = m.StepsLeft
	k = bC
J:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bN&4 == 0 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aC = bO - 4
	bP = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bP - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aE = bQ - 4
	if aE == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if bR&4 == 0 {
		d = k
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aF = bS - 4
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = bT - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		d = k
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aH = bU - 4
	if aH == 25542640 {
		d = k
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	d = k
	goto a
j:
	R = 1
	if l3 == l {
		d = R
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = L
	S = *(*int32)(unsafe.Add(a, uint32(l)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if s != 0 {
		goto K
	}
L:
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	m.StepsLeft = b - 1
	aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = aR
	T = *(*int32)(unsafe.Add(a, uint32(l)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if t != 0 {
		goto M
	}
N:
	aU = *(*int32)(unsafe.Add(a, uint32(T)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = aW
	d = R
	goto a
K:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	goto N
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	a0 = *(*int32)(unsafe.Add(a, uint32(U)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+60))
	m.StepsLeft = b - 1
	a2 = m.T0[a1].(func(*base.Module, int32, float64, int32, int32) int32)(m, U, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	d = a2
	goto a
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	m.StepsLeft = b - 1
	m.T0[a4].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	goto m
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	d = 0
	goto a
r:
	d = 0
	goto a
s:
	ae = Y + e<<3
	bX = int64(*(*uint32)(unsafe.Add(a, uint32(ae))))
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(ae+4))))
	N = bX<<32 | bY
	goto e
t:
	bZ = int64(*(*int32)(unsafe.Add(a, uint32(Z+x<<2))))
	N = bZ
	goto e
u:
	ah = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if l3 == p {
		d = ah
		goto a
	}
	bW = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = bW
	ai = *(*int32)(unsafe.Add(a, uint32(p)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if y != 0 {
		goto O
	}
P:
	bg = *(*int32)(unsafe.Add(a, uint32(ai)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = bi
	aj = *(*int32)(unsafe.Add(a, uint32(p)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if z != 0 {
		goto Q
	}
R:
	bl = *(*int32)(unsafe.Add(a, uint32(aj)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	m.StepsLeft = b - 1
	bn = m.T0[bm].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = bn
	d = ah
	goto a
O:
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	m.StepsLeft = b - 1
	m.T0[bf].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	m.StepsLeft = b - 1
	m.T0[bk].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	goto R
v:
	am = Y + e<<3
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(am+4))))
	O = b2<<32 | b3
	goto f
w:
	b4 = int64(*(*int32)(unsafe.Add(a, uint32(Z+A<<2))))
	O = b4
	goto f
b:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = aJ
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	m.StepsLeft = b - 1
	bF = m.T0[bE].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if J != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = bF
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	m.StepsLeft = b - 1
	bK = m.T0[bJ].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if K != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = bK
	k = 1
	goto J
x:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if br&1 != 0 {
		goto I
	}
	goto b
y:
	C = bs
	goto z
A:
	au = bt
	goto B
C:
	av = f + 6
	goto D
E:
	aw = g + 6
	goto F
H:
	H = 1
	aB = ay - H
	if aB != 0 {
		F = F + H
		G = G + H
		ay = aB
		goto G
	}
	I = E
	goto g
S:
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	m.StepsLeft = b - 1
	m.T0[bH].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	m.StepsLeft = b - 1
	m.T0[bM].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	goto V
}
func Fn10473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ac, c, ba, j, bb, ad, bc, ae, af, bd, be, bf, d, bg, bh int32
	var bi, bj, bk, ag, ah, bl, bm, ai, aj, bn, F, bo, bp, ak, bq, br int32
	var al, G, bs, bt, bu, bv, bw, am, H, an, bx, by, bz, u, ao, v int32
	var bA, bB, k, bC, bD, bE, ap, bF, bG, e, bH, I, bI, aq, bJ, ar int32
	var bK, J, K, bL, L, as, bM, at, bN, au, bO, N, av, bP, bQ, aw int32
	var bR, ax, bS, ay, az, bT, bU, aA, bV, aB, bW, aC, bX, bY, bZ, O int32
	var l, b0, aD, aE, b1, P, Q, w, aF, b2, R, aG, aH, aI, aJ, S int32
	var b3, aK, aL, aM, aN, T, aO, f, n, b4, b5, b6, b7, b8, b9, aP int32
	var ca, cb, aQ, aR, aS, cc, cd, o, U, aT, V, aU, ce, cf, cg, ch int32
	var aV, x, ci, aW, aX, g, p, y, q, cj, W, aY, ck, aZ, cl, z int32
	var a0, A, X, a1, r, B, cm, Y, a2, cn, a3, co, cp, cq, cr, cs int32
	var C, s, h, D, a4, ct, a5, cu, cv, cw, t, Z, a6, aa, a7 int32
	var a8, E, a9, ab float64
	_, _, _, _, _ = bI, cc, cg, cq, cs
	i = 0
	ac = m.G0
	c = ac + -64
	m.G0 = c
	ba = *(*int32)(unsafe.Add(a, uint32(l4)))
	if i < ba {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if j != l1 {
		goto u
	}
	am = l1
	H = j
	an = i
v:
	if H == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	by = *(*int32)(unsafe.Add(a, uint32(bx-4)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	u = am
	ao = bz
	v = an
w:
	if ao != 25879572 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+338)))
	if bA == 0 {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+288)))
	switch bB {
	case 0:
		k = 8637602
		goto d
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
z:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return l2
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25543456
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cw != 2 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if t == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a6 = 0
	if base.B2i32(Z == a6)|base.B2i32(Z == 25542640) == a6 {
		goto B
	}
C:
	aa = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a7 = 0
	if base.B2i32(aa == a7)|base.B2i32(aa == 25542640) == a7 {
		goto D
	}
E:
	if t == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
e:
	goto c
m:
	m.StepsLeft = b - 1
	Fn893(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if j == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = 4
	bc = *(*int32)(unsafe.Add(a, uint32(bb-ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	bd = *(*int32)(unsafe.Add(a, uint32(af-ad)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if ae == be {
		u = l1
		ao = ae
		v = i
		goto w
	}
	bf = *(*int32)(unsafe.Add(a, uint32(af)+12))
	m.StepsLeft = b - 1
	d = m.T0[bf].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto c
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	bq = *(*int32)(unsafe.Add(a, uint32(ak)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+48))
	m.StepsLeft = b - 1
	al = m.T0[br].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		goto G
	}
H:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	am = d
	H = bw
	an = d
	goto v
F:
	bg = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bg {
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if bh&1 == 0 {
		goto I
	}
J:
	a8 = float64(1.838821689216e+17)
	E = *(*float64)(unsafe.Add(a, uint32(l1)+128))
	if base.F64_gt(E, a8) != 0 {
		goto K
	}
	a9 = float64(-1.84303902528e+17)
	if base.F64_lt(E, a9) != 0 {
		goto L
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(E)&9223372036854775807) {
		goto M
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	F = bn
	ab = E
n:
	*(*float64)(unsafe.Add(a, uint32(d)+128)) = ab
	bo = F&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(bo)
	base.MemoryFill(m, d+4, int32(0), int32(120))
	bp = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(bp)
	goto b
I:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+124))
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32, int32))(m, l1, l4)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bk {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if ag&20 == 4 {
		goto N
	}
	ah = -12
O:
	bl = ah&ag | 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+140)) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bm {
		goto b
	}
	goto J
N:
	ah = -10
	goto O
M:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
K:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if ai&16 != 0 {
		F = ai
		ab = a8
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
L:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if aj&16 != 0 {
		F = aj
		ab = a9
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
G:
	G = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if G != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = al
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	bv = bu & 253
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(bv)
	goto H
P:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	m.StepsLeft = b - 1
	m.T0[bt].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	goto Q
a:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+104))
	m.StepsLeft = b - 1
	cg = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, l4)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if aV < 0 {
		goto R
	}
	x = aV >> 5
S:
	if x <= 0 {
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ci {
		goto f
	}
	aW = l0 + 98
	aX = 0
	g = aX
	p = aX
	y = i
	q = i
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	W = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if W < 0 {
		goto U
	}
	aY = W >> 5
V:
	if uint32(g) < uint32(aY) {
		goto W
	}
	z = 65535
X:
	a0 = 65535
	A = z & a0
	X = p & a0
	a1 = 0
	if base.B2i32(A == X)|base.B2i32(y <= a1) == a1 {
		goto Y
	}
	r = y
Z:
	if A == 39 {
		goto aa
	}
	if q|base.B2i32(127 < uint32(A)) != 0 {
		goto o
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[93]))))
	if cr == 0 {
		goto o
	}
	C = g
	s = z
	h = r + 1
	D = 0
g:
	a4 = C + 1
	if a4 < x {
		goto ab
	}
ac:
	if h <= 0 {
		goto f
	}
	a5 = s & 65535
	m.StepsLeft = b - 1
	Fn10474(m, l0, l2, a5, h, a5, l3, u, l4)
	a = m.M
	b = m.StepsLeft
f:
	if v == 0 {
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	m.StepsLeft = b - 1
	m.T0[cv].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	goto c
h:
	w = l0 + 284
	aF = 8637602
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	switch b2 {
	case 0:
		T = aF
		goto i
	case 1:
		goto ad
	case 2:
		goto ae
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	P = l0 + 289
	Q = l0 + 307
	goto h
ag:
	P = l0 + 289
	Q = l0 + 298
	goto h
d:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bC != 106 {
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bD != 97 {
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if bE != 0 {
		goto a
	}
	ap = 0
	m.StepsLeft = b - 1
	bF = Fn8968(m, u, ap, l4)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ap < bG {
		goto c
	}
	e = l0 + 156
	if uint32(bF) <= 1 {
		goto ah
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+160)))
	if bY&1 == 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if bZ == 0 {
		goto ai
	}
aj:
	aE = 8637602
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+288)))
	switch b1 {
	case 0:
		P = aE
		Q = aE
		goto h
	case 1:
		goto ag
	case 2:
		goto af
	default:
		goto z
	}
x:
	k = l0 + 289
	goto d
y:
	k = l0 + 289
	goto d
ah:
	bH = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bH)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	I = 0
	m.StepsLeft = b - 1
	bI = Fn8749(m, c, 25903392, I, 10)
	a = m.M
	b = m.StepsLeft
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aq&1 != 0 {
		goto ak
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if ar&1 != 0 {
		N = I
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = base.I32_extend16_s(aq)
	if J < 0 {
		goto al
	}
	K = J >> 5
am:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = base.I32_extend16_s(ar)
	if L < 0 {
		goto an
	}
	as = L >> 5
ao:
	if K != as {
		N = I
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if J&2 != 0 {
		goto ap
	}
	at = bM
aq:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if L&2 != 0 {
		goto ar
	}
	au = bN
as:
	m.StepsLeft = b - 1
	bO = Fn1011(m, at, au, K<<1)
	a = m.M
	b = m.StepsLeft
	N = base.B2i32(bO == 0)
p:
	av = N
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bP&4 == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = bQ - 4
	bR = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bR - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	if ax != 0 {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = bS - 4
	if ay == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
j:
	if av == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if az != 0 {
		goto au
	}
av:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bT&4 == 0 {
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = bU - 4
	bV = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bV - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = bW - 4
	if aC == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
k:
	bX = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bX)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto a
ak:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	av = bJ & 1
	goto at
al:
	K = bK
	goto am
an:
	as = bL
	goto ao
ap:
	at = l0 + 162
	goto aq
ar:
	au = ac + -58
	goto as
au:
	m.StepsLeft = b - 1
	Fn10461(m, az)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = 0
	goto av
ai:
	O = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(152)))
	m.StepsLeft = b - 1
	l = Fn1061(m, O)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto q
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l-4))))
	aD = 0
	if base.B2i32(b0&3 == aD)|base.B2i32(O == aD) != 0 {
		goto q
	}
	base.MemoryFill(m, l, int32(0), O)
q:
	if l != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = 0
	goto a
r:
	m.StepsLeft = b - 1
	f = Fn8485(m, c, P, Q, aO, 8464560)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn10465(m, f, l4)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < b4 {
		goto A
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	m.StepsLeft = b - 1
	Fn10469(m, n, b5+4)
	a = m.M
	b = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if b6 != 0 {
		goto s
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if b7 != 0 {
		goto s
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	m.StepsLeft = b - 1
	m.T0[b9].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
s:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aP&1 != 0 {
		goto aw
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = base.I32_extend16_s(aP)
	if aQ < 0 {
		goto ax
	}
	aR = aQ >> 5
ay:
	aS = aR
az:
	m.StepsLeft = b - 1
	cc = Fn8759(m, e, 0, aS, 25903392, 0, -1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = 25543456
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cd != 2 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if o == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aT = 0
	if base.B2i32(U == aT)|base.B2i32(U == 25542640) == aT {
		goto aA
	}
aB:
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aU = 0
	if base.B2i32(V == aU)|base.B2i32(V == 25542640) == aU {
		goto aC
	}
aD:
	if o == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
l:
	goto a
i:
	aO = T
	goto r
ad:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(w)+18)))
	if aM != 0 {
		goto aE
	}
	aN = 8637602
aF:
	T = aN
	goto i
ae:
	R = *(*int32)(unsafe.Add(a, uint32(w)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aG == 0 {
		T = aF
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if aH != 0 {
		goto aG
	}
	aI = 8637602
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aJ != 0 {
		goto aH
	}
	S = aI
aI:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if b3 == 64 {
		goto aJ
	}
	aK = S
aK:
	aL = aK
aL:
	aO = aL + aG
	goto r
aG:
	aL = aH
	goto aL
aH:
	S = aJ
	goto aI
aJ:
	aK = aI
	goto aK
aE:
	aN = w + aM + 19
	goto aF
aw:
	ca = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ca)
	aS = 0
	goto az
ax:
	aR = cb
	goto ay
aA:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto aD
R:
	x = ch
	goto S
U:
	aY = cj
	goto V
W:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if W&2 != 0 {
		goto aM
	}
	aZ = ck
aN:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1+aZ))))
	z = cl
	goto X
aM:
	aZ = aW
	goto aN
Y:
	m.StepsLeft = b - 1
	Fn10474(m, l0, l2, X, y, X, l3, u, l4)
	a = m.M
	b = m.StepsLeft
	r = 0
	goto Z
aa:
	B = g + 1
	if x <= B {
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if Y < 0 {
		goto aO
	}
	a2 = Y >> 5
aP:
	if uint32(a2) <= uint32(B) {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if Y&2 != 0 {
		goto aQ
	}
	a3 = cn
aR:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1+a3))))
	if co == 39 {
		cp = 39
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cp)
		m.StepsLeft = b - 1
		cq = Fn8749(m, l2, c, 0, 1)
		a = m.M
		b = m.StepsLeft
		C = B
		s = p
		h = r
		D = q
		goto g
	}
t:
	C = g
	s = p
	h = r
	D = base.B2i32(q == 0)
	goto g
aO:
	a2 = cm
	goto aP
aQ:
	a3 = aW
	goto aR
o:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(z)
	m.StepsLeft = b - 1
	cs = Fn8749(m, l2, c, 0, 1)
	a = m.M
	b = m.StepsLeft
	C = g
	s = p
	h = r
	D = q
	goto g
ab:
	ct = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ct <= 0 {
		g = a4
		p = s
		y = h
		q = D
		goto T
	}
	goto ac
B:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	goto E
}
func Fn10636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, a3, j, a4, ae, c, k, E, h, i, a5, af, a6, s, P, Q int32
	var a7, x, t, a8, F, ag, a9, R, ah, n, ai, aj, ak, ba, G, S int32
	var bb, al, am, u, bc, y, bd, an, ao, be, ap, aq, bf, T, z, bg int32
	var ar, as, at, au, bh, A, bi, av, U, V, aw, ax, bj, ay, az, aA int32
	var W, B, bk, aB, aC, aD, aE, bl, C, bm, aF, X, Y, aG, aH, bn int32
	var aI, aJ, aK, d, e, f, g, q, H, v, w, r, aL, bo, D, aM int32
	var o, l, bp, I, aN, aO, Z, aP, aQ, aR, aa, J, bq, aS, aT, ab int32
	var br, ac, aU, bs, aV, ad, K, L, N, aW, aX, bt, aY, aZ, a0, a1 int32
	var O, a2 int32
	p = 0
	a3 = m.G0
	j = a3 - 16
	m.G0 = j
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if a4 <= p {
		goto j
	}
	ae = l1 + 6
	c = l2
	k = p
	E = p
	h = p
	i = p
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	af = *(*int32)(unsafe.Add(a, uint32(a5+E<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	switch a6 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	case 4:
		goto o
	}
d:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l7))) = O
	*(*int32)(unsafe.Add(a, uint32(l6))) = O
	*(*int32)(unsafe.Add(a, uint32(l5))) = O
	a2 = O
p:
	m.G0 = j + 16
	m.StepsLeft = b
	return a2
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = aZ
	*(*int32)(unsafe.Add(a, uint32(l6))) = a0
	*(*int32)(unsafe.Add(a, uint32(l7))) = a1
	a2 = aY - l2
	goto p
j:
	aY = l2
	aZ = p
	a0 = p
	a1 = p
	goto h
q:
	aY = aW
	aZ = K
	a0 = L
	a1 = N
	goto h
g:
	aW = ad + c
	aX = E + 1
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if aX < bt {
		c = aW
		k = K
		E = aX
		h = L
		i = N
		goto k
	}
	goto q
b:
	if t&1 != 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t < 0 {
		goto r
	}
	I = t >> 5
s:
	if c < I {
		goto t
	}
	aN = I
u:
	aO = 0
	if aO <= c {
		goto v
	}
	Z = aO
w:
	aP = I - Z
	if l < aP {
		goto x
	}
	aQ = aP
y:
	aR = 0
	if aR <= l {
		goto z
	}
	aa = aR
A:
	if o != 0 {
		goto B
	}
	J = 0
C:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t&2 != 0 {
		goto D
	}
	aS = bq
E:
	aT = Z<<1 + aS
	if o != aT {
		goto F
	}
	if J < 0 {
		goto G
	}
	aV = J
H:
	if aV != aa {
		goto d
	}
	ad = l
	K = k
	L = h
	N = i
	goto g
e:
	if H == 0 {
		goto I
	}
	if x <= 0 {
		goto J
	}
	v = s
	w = x
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if r&63488 == 55296 {
		goto L
	}
	if 255 < uint32(r) {
		D = r
		goto f
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[94]))))
	if bo&4 != 0 {
		goto i
	}
	o = v
	l = w
	goto b
c:
	if 27 < uint32(q-8206) {
		H = ag
		goto e
	}
	H = base.B2i32(uint32(q-8208) < 24)
	goto e
a:
	if d == 0 {
		goto d
	}
	ad = d
	K = e
	L = f
	N = g
	goto g
o:
	W = 0
	B = -1
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aB < W {
		goto M
	}
	aC = aB >> 5
N:
	if aC <= c {
		d = W
		e = k
		f = h
		g = B
		goto a
	}
	aD = j + 12
	m.StepsLeft = b - 1
	aE = Fn10637(m, l0, l1, c, aD)
	a = m.M
	b = m.StepsLeft
	if aE < 0 {
		d = W
		e = k
		f = h
		g = B
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	C = bl + c
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aF < 0 {
		goto O
	}
	X = aF >> 5
P:
	if C < X {
		goto Q
	}
	aI = B
	aJ = C
R:
	if C < X {
		goto S
	}
	aK = 0
T:
	d = aK
	e = k
	f = h
	g = aI
	goto a
n:
	T = 0
	z = -1
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ar < T {
		goto U
	}
	as = ar >> 5
V:
	if as <= c {
		d = T
		e = k
		f = z
		g = i
		goto a
	}
	at = j + 8
	m.StepsLeft = b - 1
	au = Fn10637(m, l0, l1, c, at)
	a = m.M
	b = m.StepsLeft
	if au < 0 {
		d = T
		e = k
		f = z
		g = i
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	A = bh + c
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if av < 0 {
		goto W
	}
	U = av >> 5
X:
	if A < U {
		goto Y
	}
	ay = z
	az = A
Z:
	if A < U {
		goto aa
	}
	aA = 0
ab:
	d = aA
	e = k
	f = ay
	g = i
	goto a
m:
	G = 0
	S = -1
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if al < G {
		goto ac
	}
	am = al >> 5
ad:
	if am <= c {
		d = G
		e = S
		f = h
		g = i
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn10637(m, l0, l1, c, j+4)
	a = m.M
	b = m.StepsLeft
	if l4 == 0 {
		goto ae
	}
	if 23 < uint32(u) {
		d = G
		e = S
		f = h
		g = i
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = be + c - c
	e = u
	f = h
	g = i
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(af)+4))
	P = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P + 2
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(s+P))))
	if a7 != 0 {
		P = Q
		goto af
	}
	x = (Q - 2) >> 1
	t = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if E != 0 {
		goto ag
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t < 0 {
		goto ah
	}
	F = t >> 5
ai:
	if F <= c {
		goto aj
	}
	ag = 1
	if uint32(F) <= uint32(c) {
		H = ag
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t&2 != 0 {
		goto ak
	}
	R = a9
al:
	ah = R + c<<1
	n = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if n&63488 == 55296 {
		goto am
	}
	if 255 < uint32(n) {
		q = n
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[94]))))
	H = base.B2i32(ba&4 == 0)
	goto e
ag:
	o = s
	l = x
	goto b
ah:
	F = a8
	goto ai
aj:
	o = s
	l = x
	goto b
ak:
	R = ae
	goto al
am:
	if n&1024 == 0 {
		goto an
	}
	if c <= 0 {
		q = n
		goto c
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(ah-2))))
	if ak&64512 != 55296 {
		q = n
		goto c
	}
	q = n + ak<<10 - 56613888
	goto c
an:
	ai = c + 1
	if F == ai {
		q = n
		goto c
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(R+ai<<1))))
	if aj&64512 != 56320 {
		q = n
		goto c
	}
	q = n<<10 + aj - 56613888
	goto c
ac:
	am = bb
	goto ad
ao:
	m.StepsLeft = b - 1
	ap = Fn10637(m, l0, l1, y, j+4)
	a = m.M
	b = m.StepsLeft
	if ap < 0 {
		goto ap
	}
	aq = ap + u*10
	if 23 < uint32(aq) {
		goto aq
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = bf + y - c
	e = aq
	f = h
	g = i
	goto a
ae:
	if u < 0 {
		d = G
		e = S
		f = h
		g = i
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = bc + c
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if an < 0 {
		goto ar
	}
	ao = an >> 5
as:
	if y < ao {
		goto ao
	}
	d = y - c
	e = u
	f = h
	g = i
	goto a
ar:
	ao = bd
	goto as
ap:
	d = y - c
	e = u
	f = h
	g = i
	goto a
aq:
	d = y - c
	e = u
	f = h
	g = i
	goto a
U:
	as = bg
	goto V
W:
	U = bi
	goto X
Y:
	V = 0
	m.StepsLeft = b - 1
	aw = Fn10637(m, l0, l1, A, at)
	a = m.M
	b = m.StepsLeft
	if aw < V {
		d = V
		e = k
		f = z
		g = i
		goto a
	}
	ax = aw + au*10
	if 59 < uint32(ax) {
		d = V
		e = k
		f = z
		g = i
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = ax
	az = bj + A
	goto Z
aa:
	aA = az - c
	goto ab
M:
	aC = bk
	goto N
O:
	X = bm
	goto P
Q:
	Y = 0
	m.StepsLeft = b - 1
	aG = Fn10637(m, l0, l1, C, aD)
	a = m.M
	b = m.StepsLeft
	if aG < Y {
		d = Y
		e = k
		f = h
		g = B
		goto a
	}
	aH = aG + aE*10
	if 59 < uint32(aH) {
		d = Y
		e = k
		f = h
		g = B
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = aH
	aJ = bn + C
	goto R
S:
	aK = aJ - c
	goto T
I:
	o = s
	l = x
	goto b
J:
	o = s
	l = x
	goto b
at:
	o = s + Q - 2
	l = 0
	goto b
i:
	aM = 1
	if aM < w {
		v = v + 2
		w = w - aM
		goto K
	}
	goto at
f:
	if uint32(D-8234) < 4294967268 {
		goto au
	}
	if 24 <= uint32(D-8208) {
		goto i
	}
	o = v
	l = w
	goto b
L:
	if r&1024|base.B2i32(w == 1) != 0 {
		D = r
		goto f
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(v+2))))
	if aL&64512 != 56320 {
		D = r
		goto f
	}
	D = r<<10 + aL - 56613888
	goto f
au:
	o = v
	l = w
	goto b
r:
	I = bp
	goto s
t:
	aN = c
	goto u
v:
	Z = aN
	goto w
x:
	aQ = l
	goto y
z:
	aa = aQ
	goto A
B:
	J = l
	goto C
D:
	aS = ae
	goto E
F:
	ab = 0
	m.StepsLeft = b - 1
	br = Fn8901(m, aT, aa, o, J, 65536, ab, ab)
	a = m.M
	b = m.StepsLeft
	if br == ab {
		ad = l
		K = k
		L = h
		N = i
		goto g
	}
	goto d
G:
	ac = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = ac + 2
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(o+ac))))
	if bs != 0 {
		ac = aU
		goto av
	}
	aV = (aU - 2) >> 1
	goto H
}
func Fn10885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	a := m.M
	var r, aF, aG, s, aH, aI, t, u, v, w, c, aJ, d, x, aK, y int32
	var aL, z, aM, A, B, C, D, aN, aO, E, aP, aQ, aR, o, F, G int32
	var H, e, aS, f, I, aT, J, aU, K, aV, L, N, O, P, aW, aX int32
	var Q, aY, aZ, R, a0, p, S, T, U, g, a1, h, V, a2, W, a3 int32
	var X, a4, Y, Z, aa, ab, a5, a6, ac, ad, a7, a8, ae, af, ag, i int32
	var a9, j, ah, ba, ai, bb, aj, bc, ak, al, am, an, bd, be, ao, bf int32
	var ap, bg, bh, k, bi, bj, bk, q, aq, ar, as, l, bl, n, at, bm int32
	var au, bn, av, bo, aw, ax, ay, az, bp, bq, aA, aB, aC, br, bs, bt int32
	var aD, aE, bu, bv int32
	if l3 <= 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l5)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	R = aY + aZ
	if l2 <= l3 {
		goto f
	}
	if l3 != 0 {
		goto g
	}
h:
	bf = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	ap = bf + l3
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = ap + 1
	bg = *(*int32)(unsafe.Add(a, uint32(l5)))
	bh = 46
	*(*uint8)(unsafe.Add(a, uint32(bg+ap))) = uint8(bh)
	k = l2 - l3
	if k != 0 {
		goto i
	}
j:
	bk = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = bk + k
	q = l4 - k
	if q <= 0 {
		goto b
	}
	aq = q & 3
	if uint32(l2-(l3+l4)) <= 4294967292 {
		goto k
	}
l:
	ax = aq
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = ay + az
	bp = *(*int32)(unsafe.Add(a, uint32(l5)))
	bq = 48
	*(*uint8)(unsafe.Add(a, uint32(ay+bp))) = uint8(bq)
	aA = ax - az
	if aA != 0 {
		ax = aA
		goto m
	}
b:
	if l4 != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aB&2 != 0 {
		goto n
	}
	aD = aB
o:
	if aD&4 == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = aE + 1
	bu = *(*int32)(unsafe.Add(a, uint32(l5)))
	bv = 48
	*(*uint8)(unsafe.Add(a, uint32(aE+bu))) = uint8(bv)
a:
	m.StepsLeft = b
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = r + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l5)))
	aG = 48
	*(*uint8)(unsafe.Add(a, uint32(r+aF))) = uint8(aG)
	if l4 <= 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = s + 1
	aH = *(*int32)(unsafe.Add(a, uint32(l5)))
	aI = 46
	*(*uint8)(unsafe.Add(a, uint32(s+aH))) = uint8(aI)
	if l3 == 0 {
		goto c
	}
	t = 0 - l3
	u = t & 3
	if uint32(l3) <= 4294967292 {
		goto p
	}
q:
	B = u
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = C + D
	aN = *(*int32)(unsafe.Add(a, uint32(l5)))
	aO = 48
	*(*uint8)(unsafe.Add(a, uint32(C+aN))) = uint8(aO)
	E = B - D
	if E != 0 {
		B = E
		goto r
	}
c:
	if l2 != 0 {
		goto s
	}
t:
	aR = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = aR + l2
	o = l3 - l2 + l4
	if o <= 0 {
		goto a
	}
	F = o & 3
	if uint32(l2-(l3+l4)) <= 4294967292 {
		goto u
	}
v:
	N = F
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = O + P
	aW = *(*int32)(unsafe.Add(a, uint32(l5)))
	aX = 48
	*(*uint8)(unsafe.Add(a, uint32(O+aW))) = uint8(aX)
	Q = N - P
	if Q != 0 {
		N = Q
		goto w
	}
	goto a
p:
	v = t & -4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = w + c
	aJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	d = 48
	*(*uint8)(unsafe.Add(a, uint32(w+aJ))) = uint8(d)
	x = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = x + c
	aK = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*uint8)(unsafe.Add(a, uint32(x+aK))) = uint8(d)
	y = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = y + c
	aL = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*uint8)(unsafe.Add(a, uint32(y+aL))) = uint8(d)
	z = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = z + c
	aM = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*uint8)(unsafe.Add(a, uint32(z+aM))) = uint8(d)
	A = v - 4
	if A != 0 {
		v = A
		goto x
	}
	if u == 0 {
		goto c
	}
	goto q
s:
	aP = *(*int32)(unsafe.Add(a, uint32(l5)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	base.MemoryCopy(m, aP+aQ, l1, l2)
	goto t
u:
	G = o & 2147483644
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = H + e
	aS = *(*int32)(unsafe.Add(a, uint32(l5)))
	f = 48
	*(*uint8)(unsafe.Add(a, uint32(H+aS))) = uint8(f)
	I = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = I + e
	aT = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*uint8)(unsafe.Add(a, uint32(I+aT))) = uint8(f)
	J = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = J + e
	aU = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*uint8)(unsafe.Add(a, uint32(J+aU))) = uint8(f)
	K = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = K + e
	aV = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*uint8)(unsafe.Add(a, uint32(K+aV))) = uint8(f)
	L = G - 4
	if L != 0 {
		G = L
		goto y
	}
	if F == 0 {
		goto a
	}
	goto v
f:
	if l2 != 0 {
		goto z
	}
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = a0 + l2
	p = l3 - l2
	if p <= 0 {
		goto d
	}
	S = p & 3
	if uint32(l2-l3) <= 4294967292 {
		goto B
	}
C:
	Z = S
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = aa + ab
	a5 = *(*int32)(unsafe.Add(a, uint32(l5)))
	a6 = 48
	*(*uint8)(unsafe.Add(a, uint32(aa+a5))) = uint8(a6)
	ac = Z - ab
	if ac != 0 {
		Z = ac
		goto D
	}
d:
	if l4 <= 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = ad + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l5)))
	a8 = 46
	*(*uint8)(unsafe.Add(a, uint32(ad+a7))) = uint8(a8)
	ae = l4 & 3
	if 4 <= uint32(l4) {
		goto E
	}
F:
	al = ae
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = am + an
	bd = *(*int32)(unsafe.Add(a, uint32(l5)))
	be = 48
	*(*uint8)(unsafe.Add(a, uint32(am+bd))) = uint8(be)
	ao = al - an
	if ao != 0 {
		al = ao
		goto G
	}
	goto a
z:
	base.MemoryCopy(m, R, l1, l2)
	goto A
B:
	T = p & 2147483644
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = U + g
	a1 = *(*int32)(unsafe.Add(a, uint32(l5)))
	h = 48
	*(*uint8)(unsafe.Add(a, uint32(U+a1))) = uint8(h)
	V = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = V + g
	a2 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*uint8)(unsafe.Add(a, uint32(V+a2))) = uint8(h)
	W = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = W + g
	a3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*uint8)(unsafe.Add(a, uint32(W+a3))) = uint8(h)
	X = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = X + g
	a4 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*uint8)(unsafe.Add(a, uint32(X+a4))) = uint8(h)
	Y = T - 4
	if Y != 0 {
		T = Y
		goto H
	}
	if S == 0 {
		goto d
	}
	goto C
E:
	af = l4 & 2147483644
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = ag + i
	a9 = *(*int32)(unsafe.Add(a, uint32(l5)))
	j = 48
	*(*uint8)(unsafe.Add(a, uint32(ag+a9))) = uint8(j)
	ah = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = ah + i
	ba = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*uint8)(unsafe.Add(a, uint32(ah+ba))) = uint8(j)
	ai = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = ai + i
	bb = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*uint8)(unsafe.Add(a, uint32(ai+bb))) = uint8(j)
	aj = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = aj + i
	bc = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*uint8)(unsafe.Add(a, uint32(aj+bc))) = uint8(j)
	ak = af - 4
	if ak != 0 {
		af = ak
		goto I
	}
	if ae == 0 {
		goto a
	}
	goto F
g:
	base.MemoryCopy(m, R, l1, l3)
	goto h
i:
	bi = *(*int32)(unsafe.Add(a, uint32(l5)))
	bj = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	base.MemoryCopy(m, bi+bj, l1+l3, k)
	goto j
k:
	ar = q & 2147483644
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = as + l
	bl = *(*int32)(unsafe.Add(a, uint32(l5)))
	n = 48
	*(*uint8)(unsafe.Add(a, uint32(as+bl))) = uint8(n)
	at = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = at + l
	bm = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*uint8)(unsafe.Add(a, uint32(at+bm))) = uint8(n)
	au = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = au + l
	bn = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*uint8)(unsafe.Add(a, uint32(au+bn))) = uint8(n)
	av = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = av + l
	bo = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*uint8)(unsafe.Add(a, uint32(av+bo))) = uint8(n)
	aw = ar - 4
	if aw != 0 {
		ar = aw
		goto J
	}
	if aq == 0 {
		goto b
	}
	goto l
n:
	aC = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = aC + 1
	br = *(*int32)(unsafe.Add(a, uint32(l5)))
	bs = 46
	*(*uint8)(unsafe.Add(a, uint32(aC+br))) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = bt
	goto o
}
