//go:build !arm64 && !amd64

package p85

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p84"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var B, aQ, r, ak, C, s, j, al, am, p, D, an, ao, ap, b, w int32
	var aq, c, aR, f, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, ar, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, as, g, h, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, at, V, bp, e, au, av, aw int32
	var ax, W, X, Y, Z, ay, az, aA, aB, aa, aC, k, i, x, aD, t int32
	var aE, aF, aG, bq, br, ab, y, ac, ad, bs, ae, bt, aH, bu, bv, aI int32
	var bw, bx, af, aJ, aK, by, bz, bA, aL, bB, bC, u, q, ag, ah, l int32
	var v, ai, z, aM, A, aj, n, o int32
	var aN, aO, aP int64
	B = 0
	aQ = m.G0
	r = aQ - 16
	m.G0 = r
	if uint32(l4) < 4 {
		n = B
		o = B
		goto b
	}
	ak = l4 - 3
	if uint32(ak) <= uint32(l4) {
		goto h
	}
	C = 0
i:
	s = B
	j = 0
j:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(j) <= uint32(l2) {
		goto k
	}
	V = 21522556
	bp = m.G0
	e = bp - 32
	m.G0 = e
	if uint32(j) <= uint32(l2) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	aO = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | aO
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | aO
	m.StepsLeft = d - 1
	Fn197(m, 8389200, e+16, V)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = r + 16
	m.StepsLeft = d
	return
h:
	C = ak
	goto i
m:
	m.StepsLeft = d - 1
	Fn301(m, 21519933, 43, 21522540)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aC = s + aa
	if uint32(aC) <= 4294967291 {
		goto n
	}
o:
	goto m
d:
	av = p & 15
	if av != 0 {
		goto p
	}
q:
	n = s + p
	o = j + p
	goto b
k:
	al = C - s
	am = l2 - j
	if uint32(al) < uint32(am) {
		goto r
	}
	p = am
s:
	D = p & 1073741808
	an = l3 + s
	ao = l1 + j<<1
	ap = int32(uint32(p) >> 4)
	if ap == 0 {
		goto t
	}
	b = ao
	w = 0
	aq = ap
u:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c = w + an
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	f = 128
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	if base.B2i32(uint32(aR) < uint32(f))&base.B2i32(uint32(aS) < uint32(f))&base.B2i32(uint32(aT) < uint32(f))&base.B2i32(uint32(aU) < uint32(f))&base.B2i32(uint32(aV) < uint32(f))&base.B2i32(uint32(aW) < uint32(f))&base.B2i32(uint32(aX) < uint32(f))&base.B2i32(uint32(aY) < uint32(f))&base.B2i32(uint32(aZ) < uint32(f))&base.B2i32(uint32(a0) < uint32(f))&base.B2i32(uint32(a1) < uint32(f))&base.B2i32(uint32(a2) < uint32(f))&base.B2i32(uint32(a3) < uint32(f))&base.B2i32(uint32(a4) < uint32(f))&base.B2i32(uint32(a5) < uint32(f))&base.B2i32(uint32(a6) < uint32(f)) == 0 {
		goto v
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a9)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ba)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bb)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bc)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bd)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(be)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(bf)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(bg)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(bi)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(bj)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(bk)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bl)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(bm)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(bo)
	at = aq - 1
	if at != 0 {
		b = b + 32
		w = w + 16
		aq = at
		goto u
	}
	au = D
	goto d
r:
	p = al
	goto s
t:
	au = 0
	goto d
v:
	ar = r + 8
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if uint32(E) < 128 {
		goto w
	}
	as = E
x:
	g = as
	h = 0
a:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = h
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(g)
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+8)))
	aB = a8
	aa = a7 + w
	goto c
w:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if 127 < uint32(F) {
		g = F
		h = 1
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if 127 < uint32(G) {
		g = G
		h = 2
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if 127 < uint32(H) {
		g = H
		h = 3
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if 127 < uint32(I) {
		g = I
		h = 4
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if 127 < uint32(J) {
		g = J
		h = 5
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if 127 < uint32(K) {
		g = K
		h = 6
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(K)
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	if 127 < uint32(L) {
		g = L
		h = 7
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(L)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if 127 < uint32(N) {
		g = N
		h = 8
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(N)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	if 127 < uint32(O) {
		g = O
		h = 9
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(O)
	P = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	if 127 < uint32(P) {
		g = P
		h = 10
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(P)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if 127 < uint32(Q) {
		g = Q
		h = 11
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(Q)
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if 127 < uint32(R) {
		g = R
		h = 12
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if 127 < uint32(S) {
		g = S
		h = 13
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(S)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	if 127 < uint32(T) {
		g = T
		h = 14
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	if 127 < uint32(U) {
		g = U
		h = 15
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(U)
	as = 0
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	aP = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | aP
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | aP
	m.StepsLeft = d - 1
	Fn197(m, 8389257, e+16, V)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if base.B2i32(uint32(j) <= uint32(l2))|base.B2i32(uint32(l2) < uint32(l2)) != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	aN = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | aN
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | aN
	m.StepsLeft = d - 1
	Fn197(m, 8389105, e+16, V)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aw = 1
	ax = av << (uint(aw) % 32)
	W = au
	X = ao + D<<(uint(aw)%32)
	Y = D + an
z:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if 127 < uint32(Z) {
		aB = Z
		aa = W
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(Z)
	ay = 2
	az = 1
	aA = ax - ay
	if aA != 0 {
		ax = aA
		W = W + az
		X = X + ay
		Y = Y + az
		goto z
	}
	goto q
n:
	k = aB
	i = aC
	x = j + aa
A:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aD = i + 4
	if uint32(l4) < uint32(aD) {
		n = i
		o = x
		goto b
	}
	t = x + 1
	aE = k & 65535
	if 2048 <= uint32(aE) {
		goto B
	}
	aI = l3 + i
	bw = k&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(aI+1))) = uint8(bw)
	bx = int32(uint32(k)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(bx)
	u = i + 2
	q = t
e:
	if uint32(l4) < uint32(u) {
		goto C
	}
	ag = l4
D:
	if uint32(l2) < uint32(q) {
		goto E
	}
	ah = l2
F:
	l = u
	v = q
	ai = l1 + q<<1
G:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if v == ah {
		goto H
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if 127 < uint32(z) {
		goto I
	}
	if ag == l {
		goto J
	}
	*(*uint8)(unsafe.Add(a, uint32(l3+l))) = uint8(z)
	aM = 1
	A = l + aM
	aj = v + aM
	if uint32(z) < 60 {
		l = A
		v = aj
		ai = ai + 2
		goto G
	}
	if uint32(C) <= uint32(A) {
		n = A
		o = aj
		goto b
	}
	s = A
	j = aj
	goto j
f:
	u = i + 3
	q = t
	goto e
g:
	aL = l3 + i
	bB = 49135
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(bB)
	bC = 189
	*(*uint8)(unsafe.Add(a, uint32(aL+2))) = uint8(bC)
	goto f
K:
	af = l3 + i
	aJ = 63
	aK = 128
	by = k&aJ | aK
	*(*uint8)(unsafe.Add(a, uint32(af+2))) = uint8(by)
	bz = int32(uint32(k)>>6)&aJ | aK
	*(*uint8)(unsafe.Add(a, uint32(af+1))) = uint8(bz)
	bA = int32(uint32(k&61440)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bA)
	goto f
B:
	aF = (k + 10240) & 65535
	if 2047 < uint32(aF) {
		goto K
	}
	if 1024 <= uint32(aF) {
		goto g
	}
	if uint32(l2) <= uint32(t) {
		goto L
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l1+t<<1))))
	if ab&64512 != 56320 {
		goto g
	}
	y = l3 + i
	ac = 63
	ad = 128
	bs = ab&ac | ad
	*(*uint8)(unsafe.Add(a, uint32(y+3))) = uint8(bs)
	ae = aE<<10 + ab - 56613888
	bt = int32(uint32(ae)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bt)
	aH = 2
	bu = int32(uint32(ae)>>6)&ac | ad
	*(*uint8)(unsafe.Add(a, uint32(y+aH))) = uint8(bu)
	bv = int32(uint32(ae)>>12)&ac | ad
	*(*uint8)(unsafe.Add(a, uint32(y+1))) = uint8(bv)
	u = aD
	q = x + aH
	goto e
L:
	aG = l3 + i
	bq = 49135
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(bq)
	br = 189
	*(*uint8)(unsafe.Add(a, uint32(aG+2))) = uint8(br)
	n = i + 3
	o = t
	goto b
C:
	ag = u
	goto D
E:
	ah = q
	goto F
I:
	if uint32(l) <= 4294967291 {
		k = z
		i = l
		x = v
		goto A
	}
	goto o
J:
	n = ag
	o = v
	goto b
H:
	n = l
	o = ah
	goto b
}
func Fn410(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aV, bQ, p, bR, bS, bT, B, bU, C, bV, f, Y, Z, bW, aW, u int32
	var v, aa, ab, aX, bX, aY, bY, D, bZ, aZ, a0, ac, E, b0, ad, F int32
	var g, ae, af, G, b1, H, b2, h, i, b3, a1, q, b4, ag, a2, ah int32
	var ai, I, aj, ak, b5, J, b6, j, k, b7, a3, r, b8, al, a4, am int32
	var an, K, ao, ap, L, aq, ar, as, at, au, a5, a6, b9, N, av, a7 int32
	var ca, a8, a9, ba, cb, s, bb, O, aw, ax, ay, az, aA, bc, bd, cc int32
	var P, aB, be, cd, bf, bg, bh, y, ce, aC, bi, bj, cf, bk, cg, z int32
	var aD, o, w, A, Q, R, bl, aE, x, bm, bn, bo, bp, bq, br, bs int32
	var S, bt, T, ch, ci, bu, aF, bv, bw, cj, aG, ck, c, aH, cl, d int32
	var cm, U, cn, l, co, bx, by, aI, bz, n, t, cp, aJ, bA, aK, aL int32
	var V, aM, aN, W, aO, aP, aQ, aR, aS, bB, bC, cq, X, aT, bD, cr int32
	var bE, bF, bG, cs, aU, ct, e int32
	var cu, cv, cw, cx, bH, bI, bJ, bK, bL, bM, cy, cz, bN, bO, bP int64
	_, _, _, _, _, _ = bU, bZ, b2, b6, ce, cn
	aV = 0
	bQ = m.G0
	p = bQ - 96
	m.G0 = p
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+203)))
	if bR != 0 {
		goto a
	}
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+203)) = uint8(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	bU = base.B2i32(10 < uint32(B))
	if 10 < uint32(B) {
		goto q
	}
	C = B
r:
	if C == 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	f = l0 + 116
	if 10 < uint32(B) {
		goto s
	}
	Y = f
t:
	Z = C - 1
	bW = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+4))
	if bW&1073741312 != 55296 {
		goto u
	}
	aW = C
v:
	u = l0 + 120
	v = l0 + 196
	aa = aW << 3
	ab = Y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 0 {
		goto a
	}
	aX = 8
	bX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if bX&1073741822 == 0 {
		aa = aa - aX
		ab = ab + aX
		goto w
	}
	aY = p + 12
	base.MemoryCopy(m, aY, f, int32(84))
	bY = *(*int32)(unsafe.Add(a, uint32(p)+16))
	D = *(*int32)(unsafe.Add(a, uint32(p)+92))
	bZ = base.B2i32(10 < uint32(D))
	if 10 < uint32(D) {
		goto x
	}
	aZ = 80
y:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(aY+aZ))) = a0
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	ac = *(*int32)(unsafe.Add(a, uint32(p)+92))
	if 10 < uint32(D) {
		goto z
	}
	E = D
A:
	if E == 0 {
		goto B
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if 10 < uint32(ac) {
		goto C
	}
	ad = p + 12
D:
	F = ad
	g = aV
	ae = E - 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if G&1073741312 == 55296 {
		goto F
	}
	if ae != 0 {
		goto G
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	b6 = base.B2i32(10 < uint32(J))
	if 10 < uint32(J) {
		goto H
	}
	j = J
I:
	if uint32(j) < uint32(g) {
		goto J
	}
	k = j - g
	if uint32(k) < 2 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 10 < uint32(J) {
		goto K
	}
	a3 = f
L:
	r = g<<3 + a3
	if uint32(k) < 21 {
		goto M
	}
	b8 = m.G0
	al = b8 - 4096
	m.G0 = al
	a4 = 1000000
	if uint32(a4) <= uint32(k) {
		goto N
	}
	am = k
O:
	an = k - int32(uint32(k)>>1)
	if uint32(an) < uint32(am) {
		goto P
	}
	K = an
Q:
	if 513 <= uint32(K) {
		goto R
	}
	m.StepsLeft = b - 1
	Fn431(m, r, k, al, 512, base.B2i32(uint32(k) < 65))
	a = m.M
	b = m.StepsLeft
S:
	m.G0 = al + 4096
g:
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	ce = base.B2i32(10 < uint32(y))
	if 10 < uint32(y) {
		goto T
	}
	aC = v
U:
	bi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 10 < uint32(y) {
		goto V
	}
	bj = 10
W:
	if bi != bj {
		goto X
	}
	cg = m.G0
	z = cg - 16
	m.G0 = z
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if 10 < uint32(o) {
		goto Y
	}
	w = o
Z:
	if w == -1 {
		goto h
	}
	if w != 0 {
		goto aa
	}
	A = 0
ab:
	if A == -1 {
		goto h
	}
	Q = A + 1
	if uint32(Q) < uint32(w) {
		goto ac
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = 10
	if uint32(o) <= uint32(bl) {
		goto ad
	}
	aE = o
ae:
	if 10 <= uint32(A) {
		goto af
	}
	if 11 <= uint32(o) {
		goto ag
	}
d:
	m.G0 = z + 16
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	bu = ch
	aF = u
	bv = ci
ah:
	bw = bv + bu<<3
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(bw))) = af
	cj = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cj + 1
	if 10 < uint32(ac) {
		goto i
	}
a:
	m.G0 = p + 96
	m.StepsLeft = b
	return
ai:
	aU = 21663892
	ct = m.G0
	e = ct - 32
	m.G0 = e
	if uint32(s) <= uint32(l) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	bO = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | bO
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | bO
	m.StepsLeft = b - 1
	Fn197(m, 8389200, e+16, aU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	C = bT
	goto r
s:
	Y = bV
	goto t
u:
	if Z == 0 {
		goto a
	}
	aW = Z
	goto v
x:
	aZ = 4
	goto y
i:
	cs = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	n = by - aI
	if uint32(n) < 2 {
		goto k
	}
	t = bz + aI<<3
	if 21 <= uint32(n) {
		goto ak
	}
	aO = t
	aQ = t + 8
	aS = 0
	W = aO
	aP = aQ
	aR = aS
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bC = int32(uint32(bB) >> 24)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(W)+3)))
	if uint32(bC) < uint32(cq) {
		goto am
	}
an:
	bF = 8
	bG = aP + bF
	if bG != t+n<<3 {
		aO = aP
		aQ = bG
		aS = aR + bF
		W = aO
		aP = aQ
		aR = aS
		goto al
	}
k:
	if uint32(ac) < 11 {
		goto a
	}
	goto i
z:
	E = bY
	goto A
B:
	by = 0
	aI = aV
	bz = f
	goto j
C:
	ad = b0
	goto D
ao:
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	cn = base.B2i32(10 < uint32(U))
	if 10 < uint32(U) {
		goto ap
	}
	l = U
aq:
	if uint32(l) < uint32(s) {
		goto ai
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if 10 < uint32(U) {
		goto ar
	}
	bx = f
as:
	by = l
	aI = s
	bz = bx
	goto j
J:
	aH = 21663924
	cl = m.G0
	d = cl - 32
	m.G0 = d
	if uint32(g) <= uint32(j) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	bL = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | bL
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | bL
	m.StepsLeft = b - 1
	Fn197(m, 8389200, d+16, aH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aG = 21663908
	ck = m.G0
	c = ck - 32
	m.G0 = c
	if uint32(g) <= uint32(h) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	bI = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | bI
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | bI
	m.StepsLeft = b - 1
	Fn197(m, 8389200, c+16, aG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aw = r
	ay = r + 8
	aA = 0
	O = aw
	ax = ay
	az = aA
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bd = int32(uint32(bc) >> 24)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(O)+3)))
	if uint32(bd) < uint32(cc) {
		goto ax
	}
ay:
	bg = 8
	bh = ax + bg
	if bh != r+k<<3 {
		aw = ax
		ay = bh
		aA = az + bg
		O = aw
		ax = ay
		az = aA
		goto aw
	}
	goto g
l:
	bb = F + 8
	if ad+E<<3 != bb {
		F = bb
		g = s
		ae = ae - 1
		goto E
	}
	goto ao
F:
	m.StepsLeft = b - 1
	Fn419(m, l0, af, G)
	a = m.M
	b = m.StepsLeft
	s = g
	goto l
e:
	m.StepsLeft = b - 1
	cb = Fn421(m, l0, af, G)
	a = m.M
	b = m.StepsLeft
	s = cb
	goto l
az:
	aq = q
	as = q + 8
	au = 0
	L = aq
	ar = as
	at = au
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a6 = int32(uint32(a5) >> 24)
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	if uint32(a6) < uint32(b9) {
		goto aB
	}
aC:
	a9 = 8
	ba = ar + a9
	if ba != q+i<<3 {
		aq = ar
		as = ba
		au = at + a9
		L = aq
		ar = as
		at = au
		goto aA
	}
	goto e
G:
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	b2 = base.B2i32(10 < uint32(H))
	if 10 < uint32(H) {
		goto aD
	}
	h = H
aE:
	if uint32(h) < uint32(g) {
		goto au
	}
	i = h - g
	if uint32(i) < 2 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 10 < uint32(H) {
		goto aF
	}
	a1 = f
aG:
	q = g<<3 + a1
	if uint32(i) < 21 {
		goto az
	}
	b4 = m.G0
	ag = b4 - 4096
	m.G0 = ag
	a2 = 1000000
	if uint32(a2) <= uint32(i) {
		goto aH
	}
	ah = i
aI:
	ai = i - int32(uint32(i)>>1)
	if uint32(ai) < uint32(ah) {
		goto aJ
	}
	I = ai
aK:
	if 513 <= uint32(I) {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn430(m, q, i, ag, 512, base.B2i32(uint32(i) < 65))
	a = m.M
	b = m.StepsLeft
aM:
	m.G0 = ag + 4096
	goto e
aD:
	h = b1
	goto aE
aF:
	a1 = b3
	goto aG
aN:
	m.StepsLeft = b - 1
	Fn193(m, 4, aj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	ah = a2
	goto aI
aJ:
	I = ah
	goto aK
aL:
	if 536870911 < uint32(ai) {
		goto m
	}
	aj = I << 3
	if 2147483645 <= uint32(aj) {
		goto m
	}
	m.StepsLeft = b - 1
	ak = Fn1061(m, aj)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn430(m, q, i, ak, I, base.B2i32(uint32(i) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto aM
H:
	j = b5
	goto I
K:
	a3 = b7
	goto L
aO:
	m.StepsLeft = b - 1
	Fn193(m, 4, ao)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	am = a4
	goto O
P:
	K = am
	goto Q
R:
	if 536870911 < uint32(an) {
		goto n
	}
	ao = K << 3
	if 2147483645 <= uint32(ao) {
		goto n
	}
	m.StepsLeft = b - 1
	ap = Fn1061(m, ao)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn431(m, r, k, ap, K, base.B2i32(uint32(k) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	goto S
aB:
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(L)+12)))
	N = at
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = q + N
	cv = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(av+8))) = cv
	if N == 0 {
		a8 = q
		goto aQ
	}
	a7 = N - 8
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(av-5))))
	if uint32(a6) < uint32(ca) {
		N = a7
		goto aP
	}
	a8 = q + a7 + 8
aQ:
	*(*int64)(unsafe.Add(a, uint32(a8))) = base.I64_extend_i32_u(a5) | cu<<32
	goto aC
ax:
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(O)+12)))
	P = az
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = r + P
	cx = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(aB+8))) = cx
	if P == 0 {
		bf = r
		goto aS
	}
	be = P - 8
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aB-5))))
	if uint32(bd) < uint32(cd) {
		P = be
		goto aR
	}
	bf = r + be + 8
aS:
	*(*int64)(unsafe.Add(a, uint32(bf))) = base.I64_extend_i32_u(bc) | cw<<32
	goto ay
T:
	aC = u
	goto U
V:
	bj = y
	goto W
X:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 10 < uint32(y) {
		goto aT
	}
	bk = f
aU:
	bu = bi
	aF = aC
	bv = bk
	goto ah
aT:
	bk = cf
	goto aU
b:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	goto d
o:
	bt = o << 3
	if bt == 0 {
		T = S
		goto b
	}
	base.MemoryCopy(m, S, f, bt)
	T = S
	goto b
ag:
	br = aD << 3
	if br != 0 {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = aD
	bs = aE << 3
	if base.B2i32(536870911 < uint32(o))|base.B2i32(2147483645 <= uint32(bs)) == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, z+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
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
Y:
	w = aD
	goto Z
aa:
	A = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(w)) % 32))
	goto ab
ad:
	aE = bl
	goto ae
af:
	if o == Q {
		goto d
	}
	if 536870910 < uint32(A) {
		goto f
	}
	x = Q << 3
	if 2147483644 < uint32(x) {
		goto f
	}
	if uint32(o) < 11 {
		goto aY
	}
	if 536870911 < uint32(o) {
		goto f
	}
	if uint32(aE<<3) < 2147483645 {
		goto aZ
	}
f:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn193(m, 4, x)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.StepsLeft = b - 1
	bq = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		S = bq
		goto o
	}
	goto c
aZ:
	if x == 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	bp = Fn1064(m, R, x)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto c
	}
	T = bp
	goto b
aY:
	if x == 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	bm = Fn1061(m, x)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		goto c
	}
	S = bm
	goto o
a1:
	bn = 0
	m.StepsLeft = b - 1
	bo = Fn10868(m, 4, bn)
	a = m.M
	b = m.StepsLeft
	if bo == bn {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	T = bo
	goto b
aV:
	base.MemoryCopy(m, f, R, br)
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto d
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	bJ = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | bJ
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | bJ
	m.StepsLeft = b - 1
	Fn197(m, 8389257, c+16, aG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
av:
	if base.B2i32(uint32(g) <= uint32(h))|base.B2i32(uint32(h) < uint32(h)) != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	bH = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | bH
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | bH
	m.StepsLeft = b - 1
	Fn197(m, 8389105, c+16, aG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	bM = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | bM
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | bM
	m.StepsLeft = b - 1
	Fn197(m, 8389257, d+16, aH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if base.B2i32(uint32(g) <= uint32(j))|base.B2i32(uint32(j) < uint32(j)) != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	bK = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | bK
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | bK
	m.StepsLeft = b - 1
	Fn197(m, 8389105, d+16, aH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	l = cm
	goto aq
ar:
	bx = co
	goto as
ak:
	cp = m.G0
	aJ = cp - 4096
	m.G0 = aJ
	bA = 1000000
	if uint32(bA) <= uint32(n) {
		goto a4
	}
	aK = n
a5:
	aL = n - int32(uint32(n)>>1)
	if uint32(aL) < uint32(aK) {
		goto a6
	}
	V = aL
a7:
	if 513 <= uint32(V) {
		goto a8
	}
	m.StepsLeft = b - 1
	Fn429(m, t, n, aJ, 512, base.B2i32(uint32(n) < 65))
	a = m.M
	b = m.StepsLeft
a9:
	m.G0 = aJ + 4096
	goto k
ba:
	m.StepsLeft = b - 1
	Fn193(m, 4, aM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	aK = bA
	goto a5
a6:
	V = aK
	goto a7
a8:
	if 536870911 < uint32(aL) {
		goto p
	}
	aM = V << 3
	if 2147483645 <= uint32(aM) {
		goto p
	}
	m.StepsLeft = b - 1
	aN = Fn1061(m, aM)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn429(m, t, n, aN, V, base.B2i32(uint32(n) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aN)
	a = m.M
	b = m.StepsLeft
	goto a9
am:
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(W)+12)))
	X = aR
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = t + X
	cz = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(aT+8))) = cz
	if X == 0 {
		bE = t
		goto bc
	}
	bD = X - 8
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aT-5))))
	if uint32(bC) < uint32(cr) {
		X = bD
		goto bb
	}
	bE = t + bD + 8
bc:
	*(*int64)(unsafe.Add(a, uint32(bE))) = base.I64_extend_i32_u(bB) | cy<<32
	goto an
bd:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	bP = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | bP
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | bP
	m.StepsLeft = b - 1
	Fn197(m, 8389257, e+16, aU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if base.B2i32(uint32(s) <= uint32(l))|base.B2i32(uint32(l) < uint32(l)) != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	bN = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | bN
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | bN
	m.StepsLeft = b - 1
	Fn197(m, 8389105, e+16, aU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn444(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aV, bQ, p, bR, bS, bT, B, bU, C, bV, f, Y, Z, bW, aW, u int32
	var v, aa, ab, aX, bX, aY, bY, D, bZ, aZ, a0, ac, E, b0, ad, F int32
	var g, ae, af, G, b1, H, b2, h, i, b3, a1, q, b4, ag, a2, ah int32
	var ai, I, aj, ak, b5, J, b6, j, k, b7, a3, r, b8, al, a4, am int32
	var an, K, ao, ap, L, aq, ar, as, at, au, a5, a6, b9, N, av, a7 int32
	var ca, a8, a9, ba, cb, s, bb, O, aw, ax, ay, az, aA, bc, bd, cc int32
	var P, aB, be, cd, bf, bg, bh, y, ce, aC, bi, bj, cf, bk, cg, z int32
	var aD, o, w, A, Q, R, bl, aE, x, bm, bn, bo, bp, bq, br, bs int32
	var S, bt, T, ch, ci, bu, aF, bv, bw, cj, aG, ck, c, aH, cl, d int32
	var cm, U, cn, l, co, bx, by, aI, bz, n, t, cp, aJ, bA, aK, aL int32
	var V, aM, aN, W, aO, aP, aQ, aR, aS, bB, bC, cq, X, aT, bD, cr int32
	var bE, bF, bG, cs, aU, ct, e int32
	var cu, cv, cw, cx, bH, bI, bJ, bK, bL, bM, cy, cz, bN, bO, bP int64
	_, _, _, _, _, _ = bU, bZ, b2, b6, ce, cn
	aV = 0
	bQ = m.G0
	p = bQ - 96
	m.G0 = p
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+203)))
	if bR != 0 {
		goto a
	}
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+203)) = uint8(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	bU = base.B2i32(10 < uint32(B))
	if 10 < uint32(B) {
		goto q
	}
	C = B
r:
	if C == 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	f = l0 + 116
	if 10 < uint32(B) {
		goto s
	}
	Y = f
t:
	Z = C - 1
	bW = *(*int32)(unsafe.Add(a, uint32(Y+Z<<3)+4))
	if bW&1073741312 != 55296 {
		goto u
	}
	aW = C
v:
	u = l0 + 120
	v = l0 + 196
	aa = aW << 3
	ab = Y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 0 {
		goto a
	}
	aX = 8
	bX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if bX&1073741822 == 0 {
		aa = aa - aX
		ab = ab + aX
		goto w
	}
	aY = p + 12
	base.MemoryCopy(m, aY, f, int32(84))
	bY = *(*int32)(unsafe.Add(a, uint32(p)+16))
	D = *(*int32)(unsafe.Add(a, uint32(p)+92))
	bZ = base.B2i32(10 < uint32(D))
	if 10 < uint32(D) {
		goto x
	}
	aZ = 80
y:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(aY+aZ))) = a0
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	ac = *(*int32)(unsafe.Add(a, uint32(p)+92))
	if 10 < uint32(D) {
		goto z
	}
	E = D
A:
	if E == 0 {
		goto B
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if 10 < uint32(ac) {
		goto C
	}
	ad = p + 12
D:
	F = ad
	g = aV
	ae = E - 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if G&1073741312 == 55296 {
		goto F
	}
	if ae != 0 {
		goto G
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	b6 = base.B2i32(10 < uint32(J))
	if 10 < uint32(J) {
		goto H
	}
	j = J
I:
	if uint32(j) < uint32(g) {
		goto J
	}
	k = j - g
	if uint32(k) < 2 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 10 < uint32(J) {
		goto K
	}
	a3 = f
L:
	r = g<<3 + a3
	if uint32(k) < 21 {
		goto M
	}
	b8 = m.G0
	al = b8 - 4096
	m.G0 = al
	a4 = 1000000
	if uint32(a4) <= uint32(k) {
		goto N
	}
	am = k
O:
	an = k - int32(uint32(k)>>1)
	if uint32(an) < uint32(am) {
		goto P
	}
	K = an
Q:
	if 513 <= uint32(K) {
		goto R
	}
	m.StepsLeft = b - 1
	Fn456(m, r, k, al, 512, base.B2i32(uint32(k) < 65))
	a = m.M
	b = m.StepsLeft
S:
	m.G0 = al + 4096
g:
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	ce = base.B2i32(10 < uint32(y))
	if 10 < uint32(y) {
		goto T
	}
	aC = v
U:
	bi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 10 < uint32(y) {
		goto V
	}
	bj = 10
W:
	if bi != bj {
		goto X
	}
	cg = m.G0
	z = cg - 16
	m.G0 = z
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if 10 < uint32(o) {
		goto Y
	}
	w = o
Z:
	if w == -1 {
		goto h
	}
	if w != 0 {
		goto aa
	}
	A = 0
ab:
	if A == -1 {
		goto h
	}
	Q = A + 1
	if uint32(Q) < uint32(w) {
		goto ac
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = 10
	if uint32(o) <= uint32(bl) {
		goto ad
	}
	aE = o
ae:
	if 10 <= uint32(A) {
		goto af
	}
	if 11 <= uint32(o) {
		goto ag
	}
d:
	m.G0 = z + 16
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	bu = ch
	aF = u
	bv = ci
ah:
	bw = bv + bu<<3
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(bw))) = af
	cj = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = cj + 1
	if 10 < uint32(ac) {
		goto i
	}
a:
	m.G0 = p + 96
	m.StepsLeft = b
	return
ai:
	aU = 21663892
	ct = m.G0
	e = ct - 32
	m.G0 = e
	if uint32(s) <= uint32(l) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	bO = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | bO
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | bO
	m.StepsLeft = b - 1
	Fn197(m, 8389200, e+16, aU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	C = bT
	goto r
s:
	Y = bV
	goto t
u:
	if Z == 0 {
		goto a
	}
	aW = Z
	goto v
x:
	aZ = 4
	goto y
i:
	cs = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	n = by - aI
	if uint32(n) < 2 {
		goto k
	}
	t = bz + aI<<3
	if 21 <= uint32(n) {
		goto ak
	}
	aO = t
	aQ = t + 8
	aS = 0
	W = aO
	aP = aQ
	aR = aS
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bC = int32(uint32(bB) >> 24)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(W)+3)))
	if uint32(bC) < uint32(cq) {
		goto am
	}
an:
	bF = 8
	bG = aP + bF
	if bG != t+n<<3 {
		aO = aP
		aQ = bG
		aS = aR + bF
		W = aO
		aP = aQ
		aR = aS
		goto al
	}
k:
	if uint32(ac) < 11 {
		goto a
	}
	goto i
z:
	E = bY
	goto A
B:
	by = 0
	aI = aV
	bz = f
	goto j
C:
	ad = b0
	goto D
ao:
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	cn = base.B2i32(10 < uint32(U))
	if 10 < uint32(U) {
		goto ap
	}
	l = U
aq:
	if uint32(l) < uint32(s) {
		goto ai
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if 10 < uint32(U) {
		goto ar
	}
	bx = f
as:
	by = l
	aI = s
	bz = bx
	goto j
J:
	aH = 21663924
	cl = m.G0
	d = cl - 32
	m.G0 = d
	if uint32(g) <= uint32(j) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	bL = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | bL
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | bL
	m.StepsLeft = b - 1
	Fn197(m, 8389200, d+16, aH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aG = 21663908
	ck = m.G0
	c = ck - 32
	m.G0 = c
	if uint32(g) <= uint32(h) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	bI = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | bI
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | bI
	m.StepsLeft = b - 1
	Fn197(m, 8389200, c+16, aG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aw = r
	ay = r + 8
	aA = 0
	O = aw
	ax = ay
	az = aA
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bd = int32(uint32(bc) >> 24)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(O)+3)))
	if uint32(bd) < uint32(cc) {
		goto ax
	}
ay:
	bg = 8
	bh = ax + bg
	if bh != r+k<<3 {
		aw = ax
		ay = bh
		aA = az + bg
		O = aw
		ax = ay
		az = aA
		goto aw
	}
	goto g
l:
	bb = F + 8
	if ad+E<<3 != bb {
		F = bb
		g = s
		ae = ae - 1
		goto E
	}
	goto ao
F:
	m.StepsLeft = b - 1
	Fn419(m, l0, af, G)
	a = m.M
	b = m.StepsLeft
	s = g
	goto l
e:
	m.StepsLeft = b - 1
	cb = Fn421(m, l0, af, G)
	a = m.M
	b = m.StepsLeft
	s = cb
	goto l
az:
	aq = q
	as = q + 8
	au = 0
	L = aq
	ar = as
	at = au
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a6 = int32(uint32(a5) >> 24)
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	if uint32(a6) < uint32(b9) {
		goto aB
	}
aC:
	a9 = 8
	ba = ar + a9
	if ba != q+i<<3 {
		aq = ar
		as = ba
		au = at + a9
		L = aq
		ar = as
		at = au
		goto aA
	}
	goto e
G:
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	b2 = base.B2i32(10 < uint32(H))
	if 10 < uint32(H) {
		goto aD
	}
	h = H
aE:
	if uint32(h) < uint32(g) {
		goto au
	}
	i = h - g
	if uint32(i) < 2 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 10 < uint32(H) {
		goto aF
	}
	a1 = f
aG:
	q = g<<3 + a1
	if uint32(i) < 21 {
		goto az
	}
	b4 = m.G0
	ag = b4 - 4096
	m.G0 = ag
	a2 = 1000000
	if uint32(a2) <= uint32(i) {
		goto aH
	}
	ah = i
aI:
	ai = i - int32(uint32(i)>>1)
	if uint32(ai) < uint32(ah) {
		goto aJ
	}
	I = ai
aK:
	if 513 <= uint32(I) {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn455(m, q, i, ag, 512, base.B2i32(uint32(i) < 65))
	a = m.M
	b = m.StepsLeft
aM:
	m.G0 = ag + 4096
	goto e
aD:
	h = b1
	goto aE
aF:
	a1 = b3
	goto aG
aN:
	m.StepsLeft = b - 1
	Fn193(m, 4, aj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	ah = a2
	goto aI
aJ:
	I = ah
	goto aK
aL:
	if 536870911 < uint32(ai) {
		goto m
	}
	aj = I << 3
	if 2147483645 <= uint32(aj) {
		goto m
	}
	m.StepsLeft = b - 1
	ak = Fn1061(m, aj)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn455(m, q, i, ak, I, base.B2i32(uint32(i) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto aM
H:
	j = b5
	goto I
K:
	a3 = b7
	goto L
aO:
	m.StepsLeft = b - 1
	Fn193(m, 4, ao)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	am = a4
	goto O
P:
	K = am
	goto Q
R:
	if 536870911 < uint32(an) {
		goto n
	}
	ao = K << 3
	if 2147483645 <= uint32(ao) {
		goto n
	}
	m.StepsLeft = b - 1
	ap = Fn1061(m, ao)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn456(m, r, k, ap, K, base.B2i32(uint32(k) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	goto S
aB:
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(L)+12)))
	N = at
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = q + N
	cv = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(av+8))) = cv
	if N == 0 {
		a8 = q
		goto aQ
	}
	a7 = N - 8
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(av-5))))
	if uint32(a6) < uint32(ca) {
		N = a7
		goto aP
	}
	a8 = q + a7 + 8
aQ:
	*(*int64)(unsafe.Add(a, uint32(a8))) = base.I64_extend_i32_u(a5) | cu<<32
	goto aC
ax:
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(O)+12)))
	P = az
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = r + P
	cx = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(aB+8))) = cx
	if P == 0 {
		bf = r
		goto aS
	}
	be = P - 8
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aB-5))))
	if uint32(bd) < uint32(cd) {
		P = be
		goto aR
	}
	bf = r + be + 8
aS:
	*(*int64)(unsafe.Add(a, uint32(bf))) = base.I64_extend_i32_u(bc) | cw<<32
	goto ay
T:
	aC = u
	goto U
V:
	bj = y
	goto W
X:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 10 < uint32(y) {
		goto aT
	}
	bk = f
aU:
	bu = bi
	aF = aC
	bv = bk
	goto ah
aT:
	bk = cf
	goto aU
b:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	goto d
o:
	bt = o << 3
	if bt == 0 {
		T = S
		goto b
	}
	base.MemoryCopy(m, S, f, bt)
	T = S
	goto b
ag:
	br = aD << 3
	if br != 0 {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = aD
	bs = aE << 3
	if base.B2i32(536870911 < uint32(o))|base.B2i32(2147483645 <= uint32(bs)) == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, z+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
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
Y:
	w = aD
	goto Z
aa:
	A = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(w)) % 32))
	goto ab
ad:
	aE = bl
	goto ae
af:
	if o == Q {
		goto d
	}
	if 536870910 < uint32(A) {
		goto f
	}
	x = Q << 3
	if 2147483644 < uint32(x) {
		goto f
	}
	if uint32(o) < 11 {
		goto aY
	}
	if 536870911 < uint32(o) {
		goto f
	}
	if uint32(aE<<3) < 2147483645 {
		goto aZ
	}
f:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn193(m, 4, x)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.StepsLeft = b - 1
	bq = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		S = bq
		goto o
	}
	goto c
aZ:
	if x == 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	bp = Fn1064(m, R, x)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto c
	}
	T = bp
	goto b
aY:
	if x == 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	bm = Fn1061(m, x)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		goto c
	}
	S = bm
	goto o
a1:
	bn = 0
	m.StepsLeft = b - 1
	bo = Fn10868(m, 4, bn)
	a = m.M
	b = m.StepsLeft
	if bo == bn {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	T = bo
	goto b
aV:
	base.MemoryCopy(m, f, R, br)
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto d
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	bJ = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | bJ
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | bJ
	m.StepsLeft = b - 1
	Fn197(m, 8389257, c+16, aG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
av:
	if base.B2i32(uint32(g) <= uint32(h))|base.B2i32(uint32(h) < uint32(h)) != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	bH = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | bH
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | bH
	m.StepsLeft = b - 1
	Fn197(m, 8389105, c+16, aG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	bM = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | bM
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | bM
	m.StepsLeft = b - 1
	Fn197(m, 8389257, d+16, aH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if base.B2i32(uint32(g) <= uint32(j))|base.B2i32(uint32(j) < uint32(j)) != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	bK = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | bK
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | bK
	m.StepsLeft = b - 1
	Fn197(m, 8389105, d+16, aH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	l = cm
	goto aq
ar:
	bx = co
	goto as
ak:
	cp = m.G0
	aJ = cp - 4096
	m.G0 = aJ
	bA = 1000000
	if uint32(bA) <= uint32(n) {
		goto a4
	}
	aK = n
a5:
	aL = n - int32(uint32(n)>>1)
	if uint32(aL) < uint32(aK) {
		goto a6
	}
	V = aL
a7:
	if 513 <= uint32(V) {
		goto a8
	}
	m.StepsLeft = b - 1
	Fn454(m, t, n, aJ, 512, base.B2i32(uint32(n) < 65))
	a = m.M
	b = m.StepsLeft
a9:
	m.G0 = aJ + 4096
	goto k
ba:
	m.StepsLeft = b - 1
	Fn193(m, 4, aM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	aK = bA
	goto a5
a6:
	V = aK
	goto a7
a8:
	if 536870911 < uint32(aL) {
		goto p
	}
	aM = V << 3
	if 2147483645 <= uint32(aM) {
		goto p
	}
	m.StepsLeft = b - 1
	aN = Fn1061(m, aM)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn454(m, t, n, aN, V, base.B2i32(uint32(n) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aN)
	a = m.M
	b = m.StepsLeft
	goto a9
am:
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(W)+12)))
	X = aR
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = t + X
	cz = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(aT+8))) = cz
	if X == 0 {
		bE = t
		goto bc
	}
	bD = X - 8
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aT-5))))
	if uint32(bC) < uint32(cr) {
		X = bD
		goto bb
	}
	bE = t + bD + 8
bc:
	*(*int64)(unsafe.Add(a, uint32(bE))) = base.I64_extend_i32_u(bB) | cy<<32
	goto an
bd:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	bP = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | bP
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | bP
	m.StepsLeft = b - 1
	Fn197(m, 8389257, e+16, aU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if base.B2i32(uint32(s) <= uint32(l))|base.B2i32(uint32(l) < uint32(l)) != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	bN = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | bN
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | bN
	m.StepsLeft = b - 1
	Fn197(m, 8389105, e+16, aU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, c, H, aG, aH, aI, I, aJ, J, d, K, aK, aL, aM, L, aN int32
	var N, h, aO, aP, O, aQ, aR, aS, P, Q, e, R, y, aT, aU, aV int32
	var aW, aX, S, T, aY, aZ, a0, a1, U, l, j, n, V, W, X, o int32
	var a2, Y, z, f, g, p, a3, Z, aa, a4, a5, a6, a7, ab, ac, q int32
	var r, a8, a9, ad, ae, af, ba, bb, bc, ag, A, s, i, ah, ai, B int32
	var bd, aj, be, ak, bf, al, am, bg, an, ao, C, D, bh, bi, bj, bk int32
	var ap, aq, ar, as, bl, k, E, at, t, u, bm, bn, au, av, aw, v int32
	var w, ax, bo, bp, bq, ay, az, br, bs, bt, aA, aB, F, x, G, bu int32
	var bv, bw, bx, aC, aD, aE, by, bz int32
	_, _, _ = a6, bd, bw
	aF = m.G0
	c = aF - 32
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l6)))
	aG = 25946920
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aG
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	if aH != -1 {
		goto i
	}
j:
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	I = aI - 1
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32((aJ-J)>>2) <= uint32(I) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(J+I<<2)))
	if d == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l6)))
	aK = 25946992
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aK
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[2]))))
	if aL != -1 {
		goto k
	}
l:
	aM = *(*int32)(unsafe.Add(a, _consts[3]))
	L = aM - 1
	aN = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32((aN-N)>>2) <= uint32(L) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(N+L<<2)))
	if h == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	m.StepsLeft = b - 1
	m.T0[aP].(func(*base.Module, int32, int32))(m, c+12, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l5))) = l3
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch O - 43 {
	case 0, 2:
		goto m
	default:
		e = l0
		R = l3
	}
n:
	y = l2 - e
	if y < 2 {
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aT != 48 {
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aU|32 != 120 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, d, 48)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aX
	T = 4
	*(*int32)(unsafe.Add(a, uint32(l5))) = S + T
	aY = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
	m.StepsLeft = b - 1
	a1 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, aY)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(U))) = a1
	l = U + T
	*(*int32)(unsafe.Add(a, uint32(l5))) = l
	j = e + 2
	if uint32(l2) <= uint32(j) {
		goto o
	}
	n = j
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	W = 255
	if base.B2i32(10 <= uint32((V-48)&W))&base.B2i32(5 < uint32((V|32-97)&W)) != 0 {
		f = n
		g = j
		p = l
		goto c
	}
	X = n + 1
	if X != l2 {
		n = X
		goto p
	}
	f = e + y
	g = j
	p = l
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+23)))
	if Z < 0 {
		goto q
	}
	aa = Z
r:
	if aa == 0 {
		goto s
	}
	if f == g {
		goto e
	}
	ac = f - 1
	if uint32(ac) <= uint32(g) {
		goto e
	}
	q = ac
	r = g
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(a8)
	ad = 1
	ae = r + ad
	af = q - ad
	if uint32(ae) < uint32(af) {
		q = af
		r = ae
		goto t
	}
e:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	if uint32(f) <= uint32(g) {
		goto u
	}
	ag = 0
	A = g
	s = ag
	i = ag
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = c + 12
	B = int32(*(*int8)(unsafe.Add(a, uint32(c)+23)))
	bd = base.B2i32(B < 0)
	if B < 0 {
		goto w
	}
	aj = ai
x:
	be = int32(*(*int8)(unsafe.Add(a, uint32(aj+i))))
	if be <= 0 {
		C = s
		D = i
		goto f
	}
	if B < 0 {
		goto y
	}
	ak = ai
z:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(ak+i))))
	if s != bf {
		C = s
		D = i
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bc
	*(*int32)(unsafe.Add(a, uint32(l5))) = al + 4
	am = 0
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = int32(*(*int8)(unsafe.Add(a, uint32(c)+23)))
	if an < am {
		goto A
	}
	ao = an
B:
	C = am
	D = i + base.B2i32(uint32(i) < uint32(ao-1))
f:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+44))
	m.StepsLeft = b - 1
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, d, bh)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bk
	aq = ap + 4
	*(*int32)(unsafe.Add(a, uint32(l5))) = aq
	ar = 1
	as = A + ar
	if as != f {
		A = as
		s = C + ar
		i = D
		goto v
	}
	k = aq
C:
	E = l3 + (g-l0)<<2
	if k == E {
		v = k
		goto d
	}
	at = k - 4
	if uint32(at) <= uint32(E) {
		v = k
		goto d
	}
	t = E
	u = at
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	au = 4
	av = t + au
	aw = u - au
	if uint32(av) < uint32(aw) {
		t = av
		u = aw
		goto D
	}
	v = k
d:
	if uint32(l2) <= uint32(f) {
		x = f
		G = v
		goto g
	}
	w = f
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if ax == 46 {
		goto F
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+44))
	m.StepsLeft = b - 1
	bt = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bt
	aB = aA + 4
	*(*int32)(unsafe.Add(a, uint32(l5))) = aB
	F = w + 1
	if F != l2 {
		w = F
		goto E
	}
	x = F
	G = aB
g:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+48))
	m.StepsLeft = b - 1
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, x, l2, G)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(l5)))
	aC = 2
	aD = bx + (l2-x)<<(uint(aC)%32)
	*(*int32)(unsafe.Add(a, uint32(l5))) = aD
	if l1 == l2 {
		goto G
	}
	aE = l3 + (l1-l0)<<(uint(aC)%32)
H:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aE
	by = int32(*(*int8)(unsafe.Add(a, uint32(c)+23)))
	if by < 0 {
		goto I
	}
J:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946920, c+28, 186)
	a = m.M
	b = m.StepsLeft
	goto j
u:
	bl = *(*int32)(unsafe.Add(a, uint32(l5)))
	k = bl
	goto C
a:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946992, c+28, 186)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+44))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, d, base.I32_extend8_s(O))
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aS
	Q = P + 4
	*(*int32)(unsafe.Add(a, uint32(l5))) = Q
	e = l0 + 1
	R = Q
	goto n
b:
	if uint32(l2) <= uint32(e) {
		goto K
	}
	o = e
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 9 < uint32((a2-48)&255) {
		z = o
		goto h
	}
	Y = o + 1
	if Y != l2 {
		o = Y
		goto L
	}
	z = e + y
h:
	f = z
	g = e
	p = R
	goto c
o:
	f = j
	g = j
	p = l
	goto c
K:
	z = e
	goto h
q:
	aa = a3
	goto r
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+48))
	m.StepsLeft = b - 1
	a6 = m.T0[a5].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, g, f, p)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(l5)))
	ab = a7 + (f-g)<<2
	*(*int32)(unsafe.Add(a, uint32(l5))) = ab
	v = ab
	goto d
w:
	aj = ah
	goto x
y:
	ak = ah
	goto z
A:
	ao = bg
	goto B
F:
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bq
	az = ay + 4
	*(*int32)(unsafe.Add(a, uint32(l5))) = az
	x = w + 1
	G = az
	goto g
G:
	aE = aD
	goto H
I:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1062(m, bz)
	a = m.M
	b = m.StepsLeft
	goto J
}
func Fn788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a3, c, a4, X, a5, a6, a7, Y, a8, Z, l, a9, aa, ba, bb, bc int32
	var bd, ab, ac, be, bf, bg, bh, r, ad, bi, ae, bj, af, f, C, bk int32
	var ag, s, bl, D, ah, ai, t, E, aj, F, ak, al, am, G, bm, an int32
	var ao, ap, bn, bo, bp, H, I, aq, u, bq, J, h, br, e, ar, as int32
	var o, bs, i, bt, d, j, k, at, v, au, K, L, bu, av, w, bv int32
	var N, aw, ax, x, O, ay, P, az, aA, aB, bw, bx, aC, aD, aE, aF int32
	var aG, by, bz, aH, aI, Q, y, bA, n, bB, R, bC, g, S, bD, aJ int32
	var z, bE, T, aK, aL, A, p, aM, U, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, bF, aW, V, bG, bH, W, bI, aX, q, aY, bJ, bK, bL, bM int32
	var bN, aZ, bO, B, a0, bP, bQ, bR, bS, bT, a1, bU, bV, a2, bW int32
	_, _, _, _, _, _ = a4, bl, bs, bv, bB, bE
	a3 = m.G0
	c = a3 - 432
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 187
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 16
	m.StepsLeft = b - 1
	a4 = Fn805(m, c+4, l4+28)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = 25946920
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = a5
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	if a6 != -1 {
		goto p
	}
q:
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = a7 - 1
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32((a8-Z)>>2) <= uint32(Y) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(Z+Y<<2)))
	if l == 0 {
		goto b
	}
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+424)) = uint8(a9)
	aa = c + 416
	ba = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	m.StepsLeft = b - 1
	bb = Fn787(m, aa, l2, l3, c+4, ba, l5, c+424, l, c+8, c+428, aa)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		goto r
	}
s:
	aX = 1
	q = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if q == 0 {
		B = aX
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aY == bJ {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = bN
u:
	if aZ != -1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = 0
	B = aX
c:
	if l2 == 0 {
		goto w
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if a0 == bP {
		goto x
	}
	bT = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = bT
y:
	if B^base.B2i32(a1 == -1) != 0 {
		goto d
	}
z:
	bU = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bU | 2
d:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+416))
	m.StepsLeft = b - 1
	Fn806(m, c+4)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	if a2 != 0 {
		goto A
	}
B:
	m.G0 = c + 432
	m.StepsLeft = b
	return bV
p:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = c + 420
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = c + 428
	m.StepsLeft = b - 1
	Fn605(m, 25946920, c+424, 186)
	a = m.M
	b = m.StepsLeft
	goto q
b:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(l6)+11)))
	if bc < 0 {
		goto C
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l6)+11)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(l6))) = ac
D:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+424)))
	if be == 1 {
		goto E
	}
F:
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+44))
	m.StepsLeft = b - 1
	bp = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, l, 48)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+428))
	aq = I - 4
	if uint32(aq) <= uint32(H) {
		h = H
		goto e
	}
	u = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if bq != bp {
		h = u
		goto e
	}
	J = u + 4
	if uint32(J) < uint32(aq) {
		u = J
		goto G
	}
	h = J
e:
	br = m.G0
	e = br - 16
	m.G0 = e
	if h == I {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	as = 1
	o = int32(*(*int8)(unsafe.Add(a, uint32(l6)+11)))
	bs = base.B2i32(o < 0)
	if o < 0 {
		goto H
	}
	i = as
I:
	bt = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	if o < 0 {
		goto J
	}
	d = o
K:
	j = I - h
	k = j >> 2
	at = *(*int32)(unsafe.Add(a, uint32(l6)))
	if o < 0 {
		goto L
	}
	v = l6
M:
	if uint32(v) <= uint32(h) {
		goto N
	}
O:
	K = d + k
	if uint32(k) <= uint32(i-d) {
		goto P
	}
	L = i + (K - i)
	if uint32(L) < 1073741815 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bd = *(*int32)(unsafe.Add(a, uint32(l6)))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = ab
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = ab
	goto D
E:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+44))
	m.StepsLeft = b - 1
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, l, 45)
	a = m.M
	b = m.StepsLeft
	r = int32(*(*int8)(unsafe.Add(a, uint32(l6)+11)))
	if 0 <= r {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	af = bj&2147483647 - 1
	if ae != af {
		G = ae
		goto f
	}
	f = af
S:
	C = f + 1
	if uint32(C) < 1073741815 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ap = ao + an<<2
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = bh
	goto F
f:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = G + 1
	bm = *(*int32)(unsafe.Add(a, uint32(l6)))
	an = G
	ao = bm
	goto g
R:
	ad = 1
	if r == ad {
		f = ad
		goto S
	}
	bi = (r + 1) & 127
	*(*uint8)(unsafe.Add(a, uint32(l6)+11)) = uint8(bi)
	an = r
	ao = l6
	goto g
U:
	G = f
	goto f
V:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bk = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	ag = 1
	s = int32(*(*int8)(unsafe.Add(a, uint32(l6)+11)))
	bl = base.B2i32(s < 0)
	if s < 0 {
		goto W
	}
	D = ag
X:
	ah = D << 1
	if uint32(ah) < uint32(C) {
		goto Y
	}
	ai = ah
Z:
	if 536870899 < uint32(D) {
		goto aa
	}
	t = ai&2147483646 + 2
ab:
	if 1073741824 <= uint32(t) {
		goto V
	}
	m.StepsLeft = b - 1
	E = Fn909(m, t<<2)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(l6)))
	if s < 0 {
		goto ac
	}
	F = l6
ad:
	if f == 0 {
		goto h
	}
	ak = f << 2
	if ak == 0 {
		goto h
	}
	base.MemoryCopy(m, E, F, ak)
h:
	if f == f {
		goto i
	}
	al = (f - f) << 2
	if al == 0 {
		goto i
	}
	am = f << 2
	base.MemoryCopy(m, am+E, am+F, al)
i:
	if s < 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = E
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = t | -2147483648
	goto U
W:
	D = bk&2147483647 - ag
	goto X
Y:
	ai = C
	goto Z
aa:
	t = 1073741816
	goto ab
ac:
	F = aj
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	m.StepsLeft = b - 1
	Fn155(m, 8493326)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 16
	goto s
H:
	i = ar&2147483647 - as
	goto I
J:
	d = bt
	goto K
ah:
	if 1073741815 <= uint32(k) {
		goto ag
	}
	if uint32(k) <= 1 {
		goto ai
	}
	aH = k & 1073741822
	m.StepsLeft = b - 1
	aI = Fn909(m, aH<<2+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aH - 2147483646
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aI
	Q = aI
aj:
	if j != 0 {
		goto ak
	}
al:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(Q+j))) = y
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = int32(*(*int8)(unsafe.Add(a, uint32(e)+15)))
	bB = base.B2i32(n < y)
	if n < y {
		goto am
	}
	R = e + 4
an:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n < y {
		goto ao
	}
	g = n
ap:
	if uint32(i-d) < uint32(g) {
		goto aq
	}
	if g == 0 {
		W = n
		goto j
	}
	aW = g << 2
	if aW != 0 {
		goto ar
	}
as:
	V = g + d
	bG = int32(*(*int8)(unsafe.Add(a, uint32(l6)+11)))
	if bG < 0 {
		goto at
	}
	bH = V & 127
	*(*uint8)(unsafe.Add(a, uint32(l6)+11)) = uint8(bH)
au:
	*(*int32)(unsafe.Add(a, uint32(v+V<<2))) = 0
	W = n
j:
	if 0 <= base.I32_extend8_s(W) {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn1062(m, bI)
	a = m.M
	b = m.StepsLeft
	goto a
L:
	v = at
	goto M
N:
	au = v + d<<2
	if uint32(h) < uint32(au+4) {
		goto ah
	}
	goto O
P:
	aC = at
	aD = int32(uint32(ar) >> 24)
av:
	if base.I32_extend8_s(aD) < 0 {
		goto aw
	}
	aE = l6
ax:
	aF = d<<2 + aE
	if j != 0 {
		goto ay
	}
az:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(aF+j))) = aG
	by = int32(*(*int8)(unsafe.Add(a, uint32(l6)+11)))
	if by < aG {
		goto aA
	}
	bz = K & 127
	*(*uint8)(unsafe.Add(a, uint32(l6)+11)) = uint8(bz)
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = d
	bw = *(*int32)(unsafe.Add(a, uint32(l6)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+11)))
	aC = bw
	aD = bx
	goto av
aC:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	av = 1
	w = int32(*(*int8)(unsafe.Add(a, uint32(l6)+11)))
	bv = base.B2i32(w < 0)
	if w < 0 {
		goto aD
	}
	N = av
aE:
	aw = N << 1
	if uint32(aw) < uint32(L) {
		goto aF
	}
	ax = aw
aG:
	if 536870899 < uint32(N) {
		goto aH
	}
	x = ax&2147483646 + 2
aI:
	if 1073741824 <= uint32(x) {
		goto aC
	}
	m.StepsLeft = b - 1
	O = Fn909(m, x<<2)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(l6)))
	if w < 0 {
		goto aJ
	}
	P = l6
aK:
	if d == 0 {
		goto k
	}
	az = d << 2
	if az == 0 {
		goto k
	}
	base.MemoryCopy(m, O, P, az)
k:
	if d == d {
		goto l
	}
	aA = (d - d) << 2
	if aA == 0 {
		goto l
	}
	aB = d << 2
	base.MemoryCopy(m, aB+O, aB+P, aA)
l:
	if w < 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = O
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = x | -2147483648
	goto aB
aD:
	N = bu&2147483647 - av
	goto aE
aF:
	ax = L
	goto aG
aH:
	x = 1073741816
	goto aI
aJ:
	P = ay
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	goto aM
aw:
	aE = aC
	goto ax
ay:
	base.MemoryCopy(m, aF, h, j)
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = K
	goto a
ai:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(k)
	Q = e + 4
	goto aj
ak:
	base.MemoryCopy(m, Q, h, j)
	goto al
am:
	R = bA
	goto an
ao:
	g = bC
	goto ap
aq:
	S = i + (d - i + g)
	if uint32(S) < 1073741815 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	W = bF
	goto j
aP:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bD = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	aJ = 1
	z = int32(*(*int8)(unsafe.Add(a, uint32(l6)+11)))
	bE = base.B2i32(z < 0)
	if z < 0 {
		goto aQ
	}
	T = aJ
aR:
	aK = T << 1
	if uint32(aK) < uint32(S) {
		goto aS
	}
	aL = aK
aT:
	if 536870899 < uint32(T) {
		goto aU
	}
	A = aL&2147483646 + 2
aV:
	if 1073741824 <= uint32(A) {
		goto aP
	}
	m.StepsLeft = b - 1
	p = Fn909(m, A<<2)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(l6)))
	if z < 0 {
		goto aW
	}
	U = l6
aX:
	if d == 0 {
		goto m
	}
	aN = d << 2
	if aN == 0 {
		goto m
	}
	base.MemoryCopy(m, p, U, aN)
m:
	if g == 0 {
		goto n
	}
	aO = g << 2
	if aO == 0 {
		goto n
	}
	base.MemoryCopy(m, p+d<<2, R, aO)
n:
	aP = d + 0
	aQ = d - aP
	if d == aP {
		goto o
	}
	aR = aQ << 2
	if aR == 0 {
		goto o
	}
	aS = 2
	aT = d << (uint(aS) % 32)
	base.MemoryCopy(m, p+aT+g<<(uint(aS)%32), aT+U+0, aR)
o:
	aU = d + g + aQ
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(p+aU<<2))) = aV
	if z < aV {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(l6))) = p
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = A | -2147483648
	goto aO
aQ:
	T = bD&2147483647 - aJ
	goto aR
aS:
	aL = S
	goto aT
aU:
	A = 1073741816
	goto aV
aW:
	U = aM
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	goto aZ
ar:
	base.MemoryCopy(m, au, R, aW)
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = V
	goto au
t:
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+36))
	m.StepsLeft = b - 1
	bM = m.T0[bL].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	aZ = bM
	goto u
v:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+416))
	B = base.B2i32(bO == 0)
	goto c
w:
	if B != 0 {
		goto z
	}
	goto d
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+36))
	m.StepsLeft = b - 1
	bS = m.T0[bR].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	a1 = bS
	goto y
A:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	m.T0[bW].(func(*base.Module, int32))(m, a2)
	a = m.M
	b = m.StepsLeft
	goto B
}
func Fn1023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, al, am, aR, b8, c, an, ao, aS, b9, aT, aU, aV, ap, aW, aX int32
	var aq, aY, aZ, a0, ca, a1, a2, cb, a3, a4, a5, ar, a6, a7, as, a8 int32
	var a9, cc, cd, at, au, ba, bb, ce, cf, bc, cg, bd, be, bf, bg, bh int32
	var bi, bj, Q, av, bk, bl, bm, R, S, bn, ch, f, bo, bp, T, U int32
	var ci, bq, k, br, cj, bs, bt, bu, aw, v, V, W, o, w, bv, bw int32
	var ax, x, y, z, A, bx, ay, B, X, Y, p, C, by, bz, az, D int32
	var E, F, G, bA, g, H, bB, I, bC, q, ck, Z, r, J, aA, aB int32
	var aC, bD, bE, bF, aD, bG, aE, bH, bI, bJ, bK, bL, h, i, e, d int32
	var K, cl, bM, aa, aF, ab, cm, bN, ac, aG, ad, cn, aH, ae, aI, af int32
	var co, bO, bP, l, n, L, bQ, cp, ag, aJ, cq, bR, bS, bT, bU, aK int32
	var bV, aL, s, t, ah, bW, cr, bX, bY, N, aM, u, aN, bZ, b0, aO int32
	var cs, b1, b2, b3, ai, b4, b5, aj, aP, ct, b6, b7, O, cu, cv, aQ int32
	var P int32
	var ak int64
	_ = ck
	j = 0
	al = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	am = al & 255
	if am == j {
		goto l
	}
	m.StepsLeft = a - 1
	aR = Fn1014(m, l0, al)
	b = m.M
	a = m.StepsLeft
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	if b8 == al&255 {
		goto m
	}
	c = 0
n:
	if c == 0 {
		P = j
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if an == 0 {
		goto o
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if ao == 0 {
		P = j
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+2)))
	if aS == 0 {
		goto p
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if a0 == 0 {
		P = j
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+3)))
	if ca == 0 {
		goto q
	}
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	if cc == 0 {
		P = j
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if cd == 0 {
		goto r
	}
	ch = m.G0
	f = ch - 1056
	m.G0 = f
	ak = 0
	*(*int64)(unsafe.Add(b, uint32(f)+1048)) = ak
	*(*int64)(unsafe.Add(b, uint32(f)+1040)) = ak
	*(*int64)(unsafe.Add(b, uint32(f)+1032)) = ak
	*(*int64)(unsafe.Add(b, uint32(f)+1024)) = ak
	bo = -1
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if bp != 0 {
		goto s
	}
	bt = j
t:
	bu = 1
	g = bt
	H = -1
	bB = bu
	I = bo
	bC = bu
u:
	q = 1
	ck = base.B2i32(uint32(I+q) < uint32(H+q))
	if uint32(I+q) < uint32(H+q) {
		goto v
	}
	Z = bC
w:
	if uint32(I+q) < uint32(H+q) {
		goto x
	}
	r = I
y:
	J = r + 1
	aA = 0
	if J == aA {
		aE = aA
		goto i
	}
	aB = l1
	aC = l1 + Z
	bD = J
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if bE == bF {
		goto A
	}
	aE = bE - bF
i:
	if aE != 0 {
		goto B
	}
	bJ = Z
	bK = g - Z
C:
	bL = 1
	h = g | 63
	i = 0
	e = c
	d = c
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) <= uint32(d-e) {
		u = d
		goto j
	}
	K = 0
	if base.B2i32(d&3 == K)|base.B2i32(h == K) == K {
		goto D
	}
	l = d
	n = h
	L = base.B2i32(h != K)
d:
	if L == 0 {
		goto k
	}
	bQ = 0
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if base.B2i32(bQ == cp)|base.B2i32(uint32(n) < 4) == bQ {
		goto E
	}
	bV = l
	aL = n
F:
	if aL == 0 {
		goto k
	}
	s = bV
	t = aL
b:
	ah = s
	bW = t
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if 0 == cr {
		goto H
	}
	bX = 1
	bY = bW - bX
	if bY != 0 {
		ah = ah + bX
		bW = bY
		goto G
	}
k:
	N = 0
I:
	if N != 0 {
		goto J
	}
	aM = d + h
K:
	if N == 0 {
		u = aM
		goto j
	}
	if uint32(N-e) < uint32(g) {
		aQ = K
		goto e
	}
	u = aM
j:
	aN = 0
	bZ = e + g
	b0 = 1
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(bZ-b0))))
	cs = *(*int32)(unsafe.Add(b, uint32(f+1024+int32(uint32(aO)>>3)&28)))
	if int32(uint32(cs)>>(uint(aO)%32))&b0 == aN {
		i = aN
		e = bZ
		d = u
		goto c
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(f+aO<<2)))
	if b1 != g {
		goto L
	}
	if uint32(i) < uint32(J) {
		goto M
	}
	ai = i
N:
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(l1+ai))))
	if b4 != 0 {
		goto O
	}
P:
	O = r
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(O+1) <= uint32(i) {
		goto R
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(O+l1))))
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(O+e))))
	if cu == cv {
		O = O - 1
		goto Q
	}
	i = bK
	e = e + bJ
	d = u
	goto c
l:
	m.StepsLeft = a
	return l0
a:
	m.StepsLeft = a
	return P
m:
	c = aR
	goto n
o:
	m.StepsLeft = a
	return c
p:
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	aT = 8
	aU = b9<<(uint(aT)%32) | ao
	aV = am<<(uint(aT)%32) | an
	if aU == aV {
		goto S
	}
	ap = c
	aW = aU
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = ap + 1
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(ap+2))))
	if aq == 0 {
		goto U
	}
	aY = aW<<8&65280 | aq
	if aY != aV {
		ap = aX
		aW = aY
		goto T
	}
U:
	if aq != 0 {
		goto V
	}
	aZ = 0
W:
	m.StepsLeft = a
	return aZ
S:
	m.StepsLeft = a
	return c
V:
	aZ = aX
	goto W
q:
	a1 = 8
	a2 = 16
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	a3 = 24
	a4 = a0<<(uint(a1)%32) | ao<<(uint(a2)%32) | cb<<(uint(a3)%32)
	a5 = an<<(uint(a2)%32) | am<<(uint(a3)%32) | aS<<(uint(a1)%32)
	if a4 == a5 {
		goto X
	}
	ar = c
	a6 = a4
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a7 = ar + 1
	as = int32(*(*uint8)(unsafe.Add(b, uint32(ar+3))))
	if as == 0 {
		goto Z
	}
	a8 = (a6 | as) << 8
	if a8 != a5 {
		ar = a7
		a6 = a8
		goto Y
	}
Z:
	if as != 0 {
		goto aa
	}
	a9 = 0
ab:
	m.StepsLeft = a
	return a9
X:
	m.StepsLeft = a
	return c
aa:
	a9 = a7
	goto ab
r:
	at = c + 3
	au = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	ba = 0
	bb = base.B2i32(au != ba)
	if au == ba {
		R = bb
		S = at
		goto f
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	bc = 24
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	bd = 8
	be = ce<<16 | cf<<(uint(bc)%32) | cg<<(uint(bd)%32) | au
	bf = *(*int32)(unsafe.Add(b, uint32(l1)))
	bg = 16711935
	bh = base.I32_rotr(bf&bg, bd) | base.I32_rotr(bf, bc)&bg
	if be == bh {
		R = bb
		S = at
		goto f
	}
	bi = be
	bj = at
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = bj + 1
	av = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	bk = 0
	bl = base.B2i32(av != bk)
	if av == bk {
		R = bl
		S = Q
		goto f
	}
	bm = bi<<8 | av
	if bm != bh {
		bi = bm
		bj = Q
		goto ac
	}
	R = bl
	S = Q
f:
	if R != 0 {
		goto ad
	}
	bn = 0
ae:
	m.StepsLeft = a
	return bn
ad:
	bn = S - 3
	goto ae
e:
	m.G0 = f + 1056
	P = aQ
	goto a
af:
	aw = 1
	v = 0
	V = aw
	W = aw
	o = bo
	w = aw
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(o+l1+V))))
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(W+l1))))
	if bv == bw {
		goto ah
	}
	if uint32(bw) < uint32(bv) {
		goto ai
	}
	ax = 1
	x = v + ax
	y = v
	z = ax
	A = ax
g:
	bx = A + x
	if uint32(bx) < uint32(k) {
		v = x
		V = A
		W = bx
		o = y
		w = z
		goto ag
	}
	ay = 1
	B = 0
	X = ay
	Y = ay
	p = -1
	C = ay
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = int32(*(*uint8)(unsafe.Add(b, uint32(p+l1+X))))
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(Y+l1))))
	if by == bz {
		goto ak
	}
	if uint32(by) < uint32(bz) {
		goto al
	}
	az = 1
	D = B + az
	E = B
	F = az
	G = az
h:
	bA = G + D
	if uint32(bA) < uint32(k) {
		B = D
		X = G
		Y = bA
		p = E
		C = F
		goto aj
	}
	g = k
	H = E
	bB = F
	I = y
	bC = z
	goto u
s:
	T = 0
	U = bp
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(T+c))))
	if ci == 0 {
		aQ = j
		goto e
	}
	bq = 1
	k = T + bq
	*(*int32)(unsafe.Add(b, uint32(f+U&255<<2))) = k
	br = f + 1024 + int32(uint32(U)>>3)&28
	cj = *(*int32)(unsafe.Add(b, uint32(br)))
	*(*int32)(unsafe.Add(b, uint32(br))) = int32(int64(cj) | int64(bq<<(uint(U)%32)))
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(T+(l1+1)))))
	if bs != 0 {
		T = k
		U = bs
		goto am
	}
	if 2 <= uint32(k) {
		goto af
	}
	bt = k
	goto t
ah:
	if V != w {
		x = v
		y = o
		z = w
		A = V + 1
		goto g
	}
	x = v + w
	y = o
	z = w
	A = 1
	goto g
ai:
	x = W
	y = o
	z = W - o
	A = 1
	goto g
ak:
	if X != C {
		D = B
		E = p
		F = C
		G = X + 1
		goto h
	}
	D = B + C
	E = p
	F = C
	G = 1
	goto h
al:
	D = Y
	E = p
	F = Y - p
	G = 1
	goto h
v:
	Z = bB
	goto w
x:
	r = H
	goto y
A:
	aD = 1
	bG = bD - aD
	if bG != 0 {
		aB = aB + aD
		aC = aC + aD
		bD = bG
		goto z
	}
	aE = aA
	goto i
B:
	bH = g + (r ^ -1)
	if uint32(bH) < uint32(r) {
		goto an
	}
	bI = bH
ao:
	bJ = bI + 1
	bK = 0
	goto C
an:
	bI = r
	goto ao
D:
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if cl == 0 {
		goto ap
	}
	bM = 1
	aa = h - bM
	aF = 0
	ab = d + bM
	if base.B2i32(ab&3 == aF)|base.B2i32(aa == aF) != 0 {
		l = ab
		n = aa
		L = base.B2i32(aa != aF)
		goto d
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if cm == 0 {
		s = ab
		t = aa
		goto b
	}
	bN = 2
	ac = h - bN
	aG = 0
	ad = d + bN
	if base.B2i32(ad&3 == aG)|base.B2i32(ac == aG) != 0 {
		l = ad
		n = ac
		L = base.B2i32(ac != aG)
		goto d
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if cn == 0 {
		s = ad
		t = ac
		goto b
	}
	aH = 3
	ae = h - aH
	aI = 0
	af = d + aH
	if base.B2i32(af&aH == aI)|base.B2i32(ae == aI) != 0 {
		l = af
		n = ae
		L = base.B2i32(ae != aI)
		goto d
	}
	co = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if co == 0 {
		s = af
		t = ae
		goto b
	}
	bO = 4
	bP = h - bO
	l = d + bO
	n = bP
	L = base.B2i32(bP != 0)
	goto d
ap:
	s = d
	t = h
	goto b
E:
	ag = l
	aJ = n
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cq = *(*int32)(unsafe.Add(b, uint32(ag)))
	bR = cq ^ 0
	bS = -2139062144
	if (16843008-bR|bR)&bS != bS {
		s = ag
		t = aJ
		goto b
	}
	bT = 4
	bU = ag + bT
	aK = aJ - bT
	if 3 < uint32(aK) {
		ag = bU
		aJ = aK
		goto aq
	}
	bV = bU
	aL = aK
	goto F
H:
	N = ah
	goto I
J:
	aM = N
	goto K
L:
	b2 = g - b1
	if uint32(i) < uint32(b2) {
		goto ar
	}
	b3 = i
as:
	i = aN
	e = e + b3
	d = u
	goto c
ar:
	b3 = b2
	goto as
at:
	i = 0
	e = aj + (bL - J)
	d = u
	goto c
M:
	ai = J
	goto N
O:
	b5 = b4
	aj = e + ai
	aP = ai + (l1 + bL)
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if ct != b5&255 {
		goto at
	}
	b6 = 1
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if b7 != 0 {
		b5 = b7
		aj = aj + b6
		aP = aP + b6
		goto au
	}
	goto P
R:
	aQ = e
	goto e
}
func Fn1191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, d, af, a5, E, ag, a6, a7, ah, a8, a9, ba, bb, ai, aj, bc int32
	var F, G, bd, c, be, bf, k, bg, bh, bi, bj, bk, bl, ak, bm, bn int32
	var bo, bp, al, am, an, bq, ao, br, bs, bt, bu, bv, H, bw, bx, by int32
	var bz, bA, o, bB, bC, bD, bE, bF, r, bG, bH, ap, aq, bI, s, ar int32
	var t, bJ, g, u, bK, as, I, y, at, bL, au, bM, J, bN, v, av int32
	var aw, K, ax, bO, bP, ay, bQ, bR, bS, bT, j, bU, az, L, aA, bV int32
	var aB, bW, aC, N, aD, bX, bY, aE, aF, bZ, z, O, aG, b0, P, b1 int32
	var e, Q, b2, b3, R, b4, b5, aH, b6, b7, aI, aJ, b8, b9, A, ca int32
	var B, cb, cc, cd, ce, S, cf, cg, h, ch, ci, T, aK, cj, i, ck int32
	var aL, aM, w, cl, U, l, V, cm, cn, aN, aO, co, cp, cq, cr, cs int32
	var ct, W, cu, cv, cw, aP, aQ, cx, aR, X, cy, x, C, cz, Y, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, aS, cJ, aT, aU, cK, cL, aV, D int32
	var Z, f, cM, n, aa, aW, ab, p, aX, cN, cO, aY, ac, ad, ae, aZ int32
	var cP, cQ, cR, cS, cT, a0, q int32
	var a1, a2, a3 int64
	a4 = m.G0
	d = a4 - 32
	m.G0 = d
	af = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(af)+72))
	E = *(*int32)(unsafe.Add(a, uint32(a5+56)))
	ag = *(*int32)(unsafe.Add(a, uint32(E)+872))
	if ag != 0 {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if a7 != 0 {
		goto u
	}
	ah = af + 72
	m.StepsLeft = b - 1
	a8 = Fn6632(m, l0, ah, 4, 1)
	a = m.M
	b = m.StepsLeft
	if a8 == 0 {
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ah)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+56)))
	ai = bb
w:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 12
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bc
	F = 0
	if aj == F {
		r = F
		goto f
	}
	G = 0
	bd = m.G0
	c = bd - 48
	m.G0 = c
	be = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bf = *(*int32)(unsafe.Add(a, uint32(d+28)))
	m.StepsLeft = b - 1
	k = Fn5881(m, l0, 25358736, be, bf, G, 512)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bg
	if k == G {
		o = G
		goto g
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bh&15 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 48
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+1004))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 36
	ak = 44
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + ak
	bm = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bo & 15
	bp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bp
	al = 0
	am = c + 32
	an = 20
	m.StepsLeft = b - 1
	bq = Fn5466(m, l0, am, c+an, c+ak, an, c+16)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		goto y
	}
	H = al
z:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	if H == 0 {
		o = al
		goto g
	}
	m.StepsLeft = b - 1
	Fn5903(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = bA
g:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	m.G0 = c + 48
	if o == 0 {
		r = F
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+56)))
	*(*int32)(unsafe.Add(a, uint32(bF)+872)) = o
	r = o
f:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	ap = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	if r != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	q = 0
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return q
A:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if l1 == 0 {
		s = 17
		goto l
	}
	if 14 < uint32(l1) {
		s = 5
		goto l
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[6]))))
	s = bI
l:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	ar = s & 255
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1311)))
	if uint32(base.B2i32(l3 != 0)) < uint32(bJ) {
		goto B
	}
	m.StepsLeft = b - 1
	b1 = Fn3396(m, l0, ar)
	a = m.M
	b = m.StepsLeft
	e = b1
h:
	Q = 0
	if e == Q {
		h = Q
		goto m
	}
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = a1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b3 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(b2))
	R = s & 255
	if base.B2i32(28 <= uint32(R))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(R)%32))&1 == b3) != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 32
	*(*int32)(unsafe.Add(a, uint32(e+28))) = l1
	b4 = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(e+24))) = b4
	if l1 < 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25516624
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)+796))
	if b6 != 0 {
		goto E
	}
F:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(b7-8)))
	if uint32(aI) < uint32(l1) {
		goto G
	}
H:
	h = e
m:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+796))
	if ci != 0 {
		goto I
	}
J:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	if h == 0 {
		goto K
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aP = cw - 16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if uint32(l1) < uint32(aQ) {
		goto L
	}
	aT = aP
M:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = l1
	aU = l1 << 3
	if aU != 0 {
		goto N
	}
O:
	if l1 == 0 {
		q = h
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if cL != 0 {
		q = h
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = 0
	Z = aV
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(Z)))
	if uint64(a3) < 18446743571198377984 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a3)&-1048576)))
	if f == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aV-16)))
	n = int32(uint32(cM)>>21) + D
	aa = l1 - D
	aW = *(*int32)(unsafe.Add(a, uint32(f)+188))
	ab = h | 1
	if aW != ab {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(n) < uint32(p) {
		goto Q
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aY = cO + p
	if uint32(aY) < uint32(n) {
		goto i
	}
	ac = n + aa
	ad = aY
R:
	if uint32(n) < uint32(p) {
		goto S
	}
	ae = p
T:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = ae
	if uint32(ac) < uint32(ad) {
		goto U
	}
	aZ = ac
V:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aZ - ae
W:
	q = h
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 20
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a6
	goto k
u:
	ai = E
	goto w
v:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a9
	r = 0
	goto f
x:
	o = k
	goto g
y:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ao)))
	bs = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bv = Fn5880(m, l0, br, int32(uint32(bs)>>6)&31, am, bt, bu, 0)
	a = m.M
	b = m.StepsLeft
	H = bv
	goto z
B:
	g = t + 1400
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	I = as + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[8]))))
	at = I + y
	if uint32(at) <= uint32(bK) {
		goto X
	}
	J = 0
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	av = Fn3680(m, v)
	a = m.M
	b = m.StepsLeft
	if av == 99 {
		goto Y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if bQ != 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, bR+832, av)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, _consts[9]))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bN+bS))))
	if bT != 1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	L = az + 8
	aA = L + y
	if uint32(aA) <= uint32(bU) {
		goto Z
	}
	m.StepsLeft = b - 1
	bW = Fn3680(m, j)
	a = m.M
	b = m.StepsLeft
	if bW != 99 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	N = aC + 8
	aD = y + N
	bX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(bX) < uint32(aD) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	*(*int32)(unsafe.Add(a, uint32(aC))) = J | g
	bY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aE = bY + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aE
	if aE != 200 {
		z = N
		goto d
	}
	aF = N
aa:
	O = j
	aG = aF
ab:
	b0 = *(*int32)(unsafe.Add(a, uint32(O)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(O)+156)) = g
	P = aG
o:
	e = P
	goto h
X:
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	*(*int32)(unsafe.Add(a, uint32(as))) = g
	bL = *(*int32)(unsafe.Add(a, uint32(t)+1416))
	au = bL + 1
	*(*int32)(unsafe.Add(a, uint32(t)+1416)) = au
	if au != 200 {
		e = I
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u)+156))
	*(*int32)(unsafe.Add(a, uint32(t)+1408)) = bM
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = g
	e = I
	goto h
d:
	P = z
	goto o
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	K = aw + 8
	ax = K + y
	bO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(bO) < uint32(ax) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	*(*int32)(unsafe.Add(a, uint32(aw))) = J | g
	bP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ay = bP + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ay
	if ay != 200 {
		z = K
		goto d
	}
	O = v
	aG = K
	goto ab
ac:
	P = 0
	goto o
c:
	m.StepsLeft = b - 1
	bZ = Fn3396(m, l0, s&255)
	a = m.M
	b = m.StepsLeft
	z = bZ
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	*(*int32)(unsafe.Add(a, uint32(az))) = J | g
	bV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = bV + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aB
	if aB == 200 {
		aF = L
		goto aa
	}
	z = L
	goto d
C:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn6676(m, b5+24248, l0)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(aH)+248)) = e
	goto F
G:
	if aI != 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+9)))
	if b8&64 == 0 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	A = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(A)+72))
	B = *(*int32)(unsafe.Add(a, uint32(ca+56)))
	cb = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if cb != e {
		goto ad
	}
	S = A + 1140
p:
	cf = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if cf != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6407(m, l0, e)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b - 1
	cg = Fn6989(m, e, l0, l1)
	a = m.M
	b = m.StepsLeft
	if cg == 0 {
		h = Q
		goto m
	}
	goto H
ae:
	S = A + 1148
	goto p
ad:
	cc = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if cc != 0 {
		goto af
	}
ag:
	ce = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if e != ce {
		goto e
	}
	S = A + 1156
	goto p
af:
	cd = *(*int32)(unsafe.Add(a, uint32(B)+36))
	if e == cd {
		goto ae
	}
	goto ag
I:
	T = d + 20
	aK = 0
	cj = m.G0
	i = cj - 16
	m.G0 = i
	ck = *(*int32)(unsafe.Add(a, uint32(T)))
	aL = *(*int32)(unsafe.Add(a, uint32(ck)+88))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+248))
	*(*int32)(unsafe.Add(a, uint32(aL)+248)) = aK
	if aM == aK {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(T)))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+1100))
	if 1 < cl {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(w)+160))
	*(*int32)(unsafe.Add(a, uint32(w)+160)) = U + 1
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(l)+84))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1304)))
	if cm != 0 {
		W = U
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l)+1100))
	if cn == 4 {
		W = U
		goto r
	}
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+1304)) = uint8(aN)
	aO = 12
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l + aO
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aM
	co = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(l)+88))
	m.StepsLeft = b - 1
	Fn5501(m, cp, l, i+aO)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(V)+1304)) = uint8(cs)
	ct = *(*int32)(unsafe.Add(a, uint32(w)+160))
	W = ct - aN
r:
	*(*int32)(unsafe.Add(a, uint32(w)+160)) = W
q:
	m.G0 = i + 16
	goto J
K:
	q = 0
	goto a
L:
	cx = m.G1
	aR = aQ - l1
	X = l1 << 3
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a2 = *(*int64)(unsafe.Add(a, uint32(cy+X)))
	if uint64(a2) < 18446743571198377984 {
		goto b
	}
	x = base.I32_wrap_i64(a2)
	C = x & -1048576
	cz = *(*int32)(unsafe.Add(a, uint32(C)))
	if cz != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C)+32))
	cA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)+8))))
	if cA == 0 {
		goto b
	}
	cB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(x)>>6)&16380-192)))))
	if int32(uint32(cB)>>(uint(int32(uint32(x)>>3))%32))&1 != 0 {
		goto b
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if cC == 1 {
		goto ai
	}
aj:
	cG = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(x&-4096)+4)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH<<2)+uint32(_consts[10])))
	m.StepsLeft = b - 1
	Fn3508(m, cG, x, cI)
	a = m.M
	b = m.StepsLeft
b:
	aS = aR - 1
	if aS != 0 {
		aR = aS
		X = X + 8
		goto ah
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = cJ - 16
	goto M
ai:
	cD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+68))
	cF = *(*int32)(unsafe.Add(a, uint32(cx+172)))
	if cE != cF {
		goto b
	}
	goto aj
N:
	cK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	base.MemoryCopy(m, cK, l2, aU)
	goto O
ak:
	q = h
	goto a
n:
	a0 = D + 1
	if l1 != a0 {
		D = a0
		Z = Z + 8
		goto P
	}
	goto ak
i:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if cP != 1 {
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ab&-1048576)))
	if cQ != 0 {
		goto j
	}
	if aW != 0 {
		goto al
	}
s:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = ab
	cS = *(*int32)(unsafe.Add(a, uint32(f)+172))
	cT = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(cS) < uint32(cT) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
j:
	goto W
Q:
	aX = n + aa
	if uint32(aX) < uint32(p) {
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ac = aX
	ad = cN + p
	goto R
S:
	ae = n
	goto T
U:
	aZ = ad
	goto V
am:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	cR = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if cR == 0 {
		goto am
	}
	goto s
	goto s
}
func Fn1425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bv, l, G, H, n, bw, af, bx, by, bz, y, ag, z, ah, I, J int32
	var bA, ai, bB, bC, bD, bE, bF, bG, bH, A, aj, bI, bJ, K, s, ak int32
	var al, g, c, am, j, an, ao, ap, aq, ar, as, at, L, o, au, av int32
	var aw, ax, t, h, ay, az, aA, aB, N, aC, O, aD, P, aE, aF, aG int32
	var aH, Q, aI, aJ, R, aK, S, T, aL, bK, aM, p, aN, e, bL, bM int32
	var bN, u, aO, U, aP, B, aQ, aR, aS, aT, V, aU, aV, aW, bO, aX int32
	var aY, aZ, a0, a1, W, X, Y, a2, bP, a3, a4, a5, Z, aa, a6, bQ int32
	var bR, a7, a8, bS, bT, C, bU, f, a9, bV, ba, D, bb, bW, ab, bc int32
	var bX, bd, be, bf, bY, ac, bg, bZ, bh, bi, b0, b1, b2, b3, b4, bj int32
	var v, i, b5, q, b6, b7, b8, bk, bl, bm, bn, bo, r, w, ad, bp int32
	var x, b9, ca, ae, bq, br, cb, cc, bs, k int32
	var bt, bu, d, E, cd, F int64
	_, _ = bU, cc
	bv = m.G0
	l = bv - 16
	m.G0 = l
	if 1073741825 <= uint32(l1) {
		goto o
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 != 0 {
		goto p
	}
	bu = base.I64_extend_i32_u(l1) * 36
	if base.B2i32(int64(uint64(bu)>>32) == 0) == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	bJ = Fn1061(m, base.I32_wrap_i64(bu))
	a = m.M
	b = m.StepsLeft
	K = bJ
r:
	if K != 0 {
		s = K
		goto g
	}
	k = 2
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return k
o:
	G = 2
	if l2 == 0 {
		k = G
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H&1 == 0 {
		by = 1
		*(*uint8)(unsafe.Add(a, uint32(H)+74)) = uint8(by)
		k = G
		goto b
	}
	n = H & -2
	if n != 0 {
		goto s
	}
t:
	k = G
	goto b
s:
	bw = *(*int32)(unsafe.Add(a, uint32(n)+160))
	af = 1
	*(*int32)(unsafe.Add(a, uint32(n)+160)) = bw + af
	m.StepsLeft = b - 1
	Fn1069(m, n, 129, 0)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(n)+160))
	*(*int32)(unsafe.Add(a, uint32(n)+160)) = bx - af
	goto t
g:
	if l1 == 0 {
		goto h
	}
	ak = l1 & 7
	al = s + l1<<2
	if uint32(l1) < 8 {
		goto u
	}
	g = s
	c = al
	am = l1 & 2147483640
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(g+4))) = j
	*(*int64)(unsafe.Add(a, uint32(c+56))) = d
	*(*int64)(unsafe.Add(a, uint32(c+48))) = d
	*(*int64)(unsafe.Add(a, uint32(c+40))) = d
	an = 32
	*(*int64)(unsafe.Add(a, uint32(c+an))) = d
	ao = 8
	*(*int32)(unsafe.Add(a, uint32(g+ao))) = j
	*(*int64)(unsafe.Add(a, uint32(c+88))) = d
	*(*int64)(unsafe.Add(a, uint32(c+80))) = d
	*(*int64)(unsafe.Add(a, uint32(c+72))) = d
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = d
	*(*int32)(unsafe.Add(a, uint32(g+12))) = j
	*(*int64)(unsafe.Add(a, uint32(c+120))) = d
	*(*int64)(unsafe.Add(a, uint32(c+112))) = d
	*(*int64)(unsafe.Add(a, uint32(c+104))) = d
	*(*int64)(unsafe.Add(a, uint32(c+96))) = d
	*(*int32)(unsafe.Add(a, uint32(g+16))) = j
	*(*int64)(unsafe.Add(a, uint32(c+152))) = d
	*(*int64)(unsafe.Add(a, uint32(c+144))) = d
	*(*int64)(unsafe.Add(a, uint32(c+136))) = d
	*(*int64)(unsafe.Add(a, uint32(c+128))) = d
	*(*int32)(unsafe.Add(a, uint32(g+20))) = j
	*(*int64)(unsafe.Add(a, uint32(c+184))) = d
	*(*int64)(unsafe.Add(a, uint32(c+176))) = d
	*(*int64)(unsafe.Add(a, uint32(c+168))) = d
	*(*int64)(unsafe.Add(a, uint32(c+160))) = d
	*(*int32)(unsafe.Add(a, uint32(g+24))) = j
	*(*int64)(unsafe.Add(a, uint32(c+216))) = d
	*(*int64)(unsafe.Add(a, uint32(c+208))) = d
	*(*int64)(unsafe.Add(a, uint32(c+200))) = d
	*(*int64)(unsafe.Add(a, uint32(c+192))) = d
	*(*int32)(unsafe.Add(a, uint32(g+28))) = j
	*(*int64)(unsafe.Add(a, uint32(c+248))) = d
	*(*int64)(unsafe.Add(a, uint32(c+240))) = d
	*(*int64)(unsafe.Add(a, uint32(c+232))) = d
	*(*int64)(unsafe.Add(a, uint32(c+224))) = d
	ap = g + an
	aq = c + 256
	ar = am - ao
	if ar != 0 {
		g = ap
		c = aq
		am = ar
		goto v
	}
	if ak == 0 {
		goto h
	}
	as = ap
	at = aq
w:
	L = as
	o = at
	au = ak
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(o))) = E
	av = au - 1
	if av != 0 {
		L = L + 4
		o = o + 32
		au = av
		goto x
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	if uint32(l1) < 2 {
		goto y
	}
	aw = base.I32_clz(l1 - 1)
z:
	cd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(aw) | cd&-256 + 256
	if y != 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	k = 1
	goto b
p:
	ag = 2
	bt = base.I64_extend_i32_u(l1) * 36
	if base.I32_wrap_i64(int64(uint64(bt)>>32)) != 0 {
		k = ag
		goto b
	}
	z = base.I32_wrap_i64(bt)
	m.StepsLeft = b - 1
	ah = Fn1061(m, z)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		s = ah
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I&1 == 0 {
		bI = 1
		*(*uint8)(unsafe.Add(a, uint32(I)+73)) = uint8(bI)
		k = ag
		goto b
	}
	J = I & -2
	bA = *(*int32)(unsafe.Add(a, uint32(J)+112))
	ai = 0
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB+172)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+112))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+968))
	if bE != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3511(m, bA+832)
	a = m.M
	b = m.StepsLeft
	switch ai {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
F:
	K = aj
	goto r
i:
	goto F
d:
	aj = 0
	goto i
e:
	if A != 0 {
		aj = A
		goto i
	}
	if J == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6684(m, J)
	a = m.M
	b = m.StepsLeft
	goto d
C:
	m.StepsLeft = b - 1
	bH = Fn1061(m, z)
	a = m.M
	b = m.StepsLeft
	A = bH
	goto e
E:
	m.StepsLeft = b - 1
	bG = Fn1064(m, ai, z)
	a = m.M
	b = m.StepsLeft
	A = bG
	goto e
D:
	m.StepsLeft = b - 1
	bF = Fn1063(m, z, 1)
	a = m.M
	b = m.StepsLeft
	A = bF
	goto e
q:
	k = 2
	goto b
u:
	as = s
	at = al
	goto w
y:
	aw = 32
	goto z
A:
	ax = int32(1) << (uint(32-bz) % 32)
	t = y
	h = y + ax<<2
	ay = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(az) < 2 {
		goto j
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aB = 32 - aA
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = az & -2
	O = int32(uint32(aC) >> (uint(aA) % 32))
	aD = 2
	P = N + O<<(uint(aD)%32)
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(aE) < uint32(aD) {
		goto H
	}
	aG = -1
	aH = P
	Q = 1
	aI = O
	aJ = aE
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ | R
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = (Q + aI) & int32(int64(aG<<(uint(aB)%32))^int64(aG))
	T = aK + S<<2
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(R) < uint32(aL) {
		aH = T
		Q = Q + R
		aI = S
		aJ = aL
		goto I
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aM = T
	p = aK + int32(1)<<(uint(32-bK)%32)<<2 + S<<5
J:
	*(*int32)(unsafe.Add(a, uint32(aM))) = aC
	F = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h))) = -523986010112
	if 18446743571198377984 <= uint64(F) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = F
k:
	bj = 8
	v = p + bj
	i = h + bj
	b5 = m.G0
	q = b5 - 16
	m.G0 = q
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b6
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b8
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bl = h + 24
	if bk == bl {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bl
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4294967296
l:
	m.G0 = q + 16
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(cb) < 2 {
		goto j
	}
	m.StepsLeft = b - 1
	cc = Fn1414(m, h)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	bs = ay + 1
	if bs != ax {
		t = t + 4
		h = h + 32
		ay = bs
		goto G
	}
	goto B
H:
	if N != 0 {
		goto M
	}
	aF = 0
N:
	aM = P
	p = N + aF<<2 + O<<5
	goto J
M:
	aF = int32(1) << (uint(aB) % 32)
	goto N
K:
	aN = base.I32_wrap_i64(F) & -1048576
	e = *(*int32)(unsafe.Add(a, uint32(aN)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = h
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bL != 1 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if h == bM {
		goto O
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bN == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = -2
	U = *(*int32)(unsafe.Add(a, uint32(l+8)))
	aP = U * -480352335
	if uint32(aP) <= 1 {
		goto P
	}
	B = aP & aO
Q:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aR = int32(uint32(B) >> (uint(aQ) % 32))
	aS = aR << 2
	aT = u + aS
	V = *(*int32)(unsafe.Add(a, uint32(aT)))
	if V == 0 {
		goto a
	}
	aU = 32 - aQ
	if u != 0 {
		goto R
	}
	aV = 0
S:
	aW = u + aV<<2
	if B == V&-2 {
		goto T
	}
U:
	aX = -1
	aY = int32(int64(aX<<(uint(aU)%32)) ^ int64(aX))
	aZ = aY & (aR + 1)
	a0 = u + aZ<<2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 == 0 {
		goto a
	}
	W = 2
	X = a1
	Y = aZ
	a2 = a0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == X&-2 {
		goto W
	}
X:
	a3 = (W + Y) & aY
	a4 = u + a3<<2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 != 0 {
		W = W + 1
		X = a5
		Y = a3
		a2 = a4
		goto V
	}
a:
	*(*int64)(unsafe.Add(a, uint32(p))) = F
	f = *(*int32)(unsafe.Add(a, uint32(aN)))
	if f == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = p
	a9 = l + 12
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if bV != 1 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+256))
	bb = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bb != 0 {
		goto Y
	}
Z:
	bf = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if bf != 0 {
		goto aa
	}
ab:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if b0 != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(b3) < uint32(b4) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 19)
	a = m.M
	b = m.StepsLeft
c:
	goto k
O:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	goto a
P:
	B = aO
	goto Q
R:
	aV = int32(1) << (uint(aU) % 32)
	goto S
m:
	if uint32(Z) < 2 {
		goto a
	}
	if Z&1 != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
af:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a7 = 1
	a8 = bR - a7
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a8
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bT != 0 {
		goto ag
	}
	C = 0
ah:
	if base.B2i32(uint32(C) < 5)|base.B2i32(uint32(int32(uint32(C)>>2)) < uint32(a8)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bU = Fn1135(m, e, int32(uint32(C)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
T:
	bO = *(*int32)(unsafe.Add(a, uint32(aS+aW)))
	if bO == U {
		Z = V
		aa = aT
		goto m
	}
	goto U
W:
	bP = *(*int32)(unsafe.Add(a, uint32(aW+Y<<2)))
	if bP == U {
		Z = X
		aa = a2
		goto m
	}
	goto X
ae:
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a6
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bQ + a6
	goto af
ag:
	C = a7 << (uint(32-bS) % 32)
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bW = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ab = bW
	bc = bb << 2
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(ba-bX) <= 1048575 {
		goto c
	}
	bd = 4
	be = bc - bd
	if be != 0 {
		ab = ab + bd
		bc = be
		goto aj
	}
	goto Z
aa:
	bY = *(*int32)(unsafe.Add(a, uint32(D)+80))
	ac = bY
	bg = bf << 2
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(ba-bZ) <= 1048575 {
		goto c
	}
	bh = 4
	bi = bg - bh
	if bi != 0 {
		ac = ac + bh
		bg = bi
		goto ak
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	b1 = Fn1535(m, f, f+28)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		goto ai
	}
	goto ad
L:
	bm = p + 24
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bn == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	r = bo
	w = bm
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	if ad != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
n:
	bq = 4
	br = r + bq
	if uint32(br) < uint32(bo+bn<<2) {
		r = br
		w = w + bq
		goto al
	}
	goto l
am:
	bp = ad & -1048576
	x = *(*int32)(unsafe.Add(a, uint32(bp)))
	if x == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+273)))
	if b9 != 1 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(x)+156))
	if ca == r {
		goto an
	}
	m.StepsLeft = b - 1
	Fn1413(m, x+128, q+8)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(w))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(bp)))
	if ae == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = w
	m.StepsLeft = b - 1
	Fn1422(m, ae, ae+128, q+12, 20)
	a = m.M
	b = m.StepsLeft
	goto n
an:
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = 0
	goto f
}
func Fn1435(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dU, c, dV, bb, j, bc, dW, dX, bd, be, dY, ag, bf, bg, dZ, bh int32
	var ah, bi, bj, p, bk, d0, P, bl, bm, d1, bn, d2, bo, d3, bp, Q int32
	var bq, d4, br, bs, bt, bu, q, bv, r, bw, bx, s, by, ai, aj, bz int32
	var ak, bA, bB, bC, al, bD, bE, am, bF, bG, an, ao, bH, bI, bJ, bK int32
	var d, e, bL, f, d5, d6, d7, B, bM, ap, bN, R, bO, bP, bQ, bR int32
	var aq, bS, bT, bU, d8, bV, bW, bX, bY, bZ, ar, as, at, b0, d9, b1 int32
	var b2, b3, au, av, b4, ea, eb, b5, b6, ec, ed, S, ee, k, b7, ef int32
	var b8, T, b9, eg, aw, ca, eh, cb, cc, cd, ei, ax, ce, ej, cf, cg int32
	var ek, el, em, en, eo, ch, g, ep, eq, er, C, ci, ay, cj, U, ck int32
	var cl, cm, cn, az, co, cp, cq, es, cr, cs, ct, cu, cv, aA, aB, aC int32
	var cw, et, cx, cy, cz, aD, aE, cA, eu, ev, cB, cC, ew, ex, V, ey int32
	var l, cD, ez, cE, W, cF, eA, aF, cG, eB, cH, cI, cJ, eC, aG, cK int32
	var eD, cL, cM, eE, eF, eG, eH, eI, cN, D, o, eJ, t, eK, eL, eM int32
	var cO, cP, cQ, cR, cS, u, E, aH, cT, F, eN, eO, aI, cU, cV, eP int32
	var n, eQ, v, eR, eS, eT, cW, cX, cY, cZ, c0, w, G, aJ, c1, H int32
	var eU, eV, aK, c2, c3, h, eW, eX, eY, I, c4, aL, c5, X, c6, c7 int32
	var c8, c9, aM, da, db, dc, eZ, dd, de, df, dg, dh, aN, aO, aP, di int32
	var e0, dj, dk, dl, aQ, aR, dm, e1, e2, dn, do, e3, e4, Y, e5, e6 int32
	var x, J, Z, e7, aS, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, aT int32
	var fi, K, fj, fk, dp, i, fl, dq, fm, fn, L, dr, aU, ds, aa, dt int32
	var du, dv, dw, aV, dx, dy, dz, fo, dA, dB, dC, dD, dE, aW, aX, aY int32
	var dF, fp, dG, dH, dI, aZ, a0, dJ, fq, fr, dK, dL, fs, ft, ab, fu int32
	var fv, y, N, ac, fw, a1, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG int32
	var a2, fH, O, fI, fJ, fK, fL, fM, fN, a3, a4, dM, dN, dO, fO, ad int32
	var fP, dP, dQ, fQ, a5, fR, fS, fT int32
	var fU, dR, dS, dT, ae, af, a6, z, a7, a8, A, a9, fV, ba int64
	_, _, _, _, _, _, _ = ee, ey, eP, e5, fu, fK, fT
	dU = m.G0
	c = dU - 48
	m.G0 = c
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if dV != 1 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fU = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = fU + 256
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dW = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	bd = 32 - dX
	be = int32(1) << (uint(bd) % 32)
	dY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if dY != 0 {
		goto A
	}
	ag = 0
B:
	if uint32(bc+dW) < uint32(int32(uint32(ag*3)>>2)) {
		goto e
	}
	bf = 2
	if uint32(bc) < uint32(int32(uint32(ag)>>(uint(bf)%32))) {
		goto C
	}
	bg = be
D:
	m.StepsLeft = b - 1
	dZ = Fn1425(m, j, bg, 0)
	a = m.M
	b = m.StepsLeft
	if dZ != 2 {
		goto e
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bh
	dR = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dR + 256
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ah == bh {
		goto e
	}
	bi = 32 - base.I32_wrap_i64(dR)&255
	bj = int32(1) << (uint(bi) % 32)
	if 2 <= uint32(bi) {
		goto E
	}
	Q = ah
	bq = bj
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = d4 & -2
	br = bq - 1
	if br != 0 {
		Q = Q + 4
		bq = br
		goto F
	}
G:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bs == 0 {
		goto e
	}
	dS = *(*int64)(unsafe.Add(a, uint32(j)+8))
	bt = base.I32_wrap_i64(dS) & 255
	bu = 32 - bt
	q = c + 16
	bv = bu
	r = bs
	bw = bt
	bx = int32(1) << (uint(bu) % 32)
	s = 0
	dT = dS
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 2
	ai = r + s<<(uint(by)%32)
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	bz = 0
	if base.B2i32(uint32(by) <= uint32(aj))&base.B2i32(aj&1 == bz) == bz {
		goto I
	}
	ak = int32(uint32(aj) >> (uint(bw) % 32))
	bA = r + ak<<2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bB&1 != 0 {
		goto J
	}
	an = ak
	ao = bA
	bH = bB
K:
	if an == s {
		goto p
	}
	bI = 2
	bJ = r + bx<<(uint(bI)%32)
	bK = 5
	d = bJ + s<<(uint(bK)%32)
	e = bJ + an<<(uint(bK)%32)
	if uint32(bI) <= uint32(bH) {
		goto L
	}
	af = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = -523986010112
	if uint64(af) < 18446743571198377984 {
		goto M
	}
	ch = base.I32_wrap_i64(af) & -1048576
	g = *(*int32)(unsafe.Add(a, uint32(ch)))
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if ep != 1 {
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if d == eq {
		goto N
	}
	er = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if er == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ci = -2
	ay = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cj = ay * -480352335
	if uint32(cj) <= 1 {
		goto O
	}
	U = cj & ci
P:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cl = int32(uint32(U) >> (uint(ck) % 32))
	cm = cl << 2
	cn = C + cm
	az = *(*int32)(unsafe.Add(a, uint32(cn)))
	if az == 0 {
		goto c
	}
	co = 32 - ck
	if C != 0 {
		goto Q
	}
	cp = 0
R:
	cq = C + cp<<2
	if U == az&-2 {
		goto S
	}
T:
	cr = -1
	cs = int32(int64(cr<<(uint(co)%32)) ^ int64(cr))
	ct = cs & (cl + 1)
	cu = C + ct<<2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if cv == 0 {
		goto c
	}
	aA = 2
	aB = cv
	aC = ct
	cw = cu
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == aB&-2 {
		goto V
	}
W:
	cx = (aA + aC) & cs
	cy = C + cx<<2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cz != 0 {
		aA = aA + 1
		aB = cz
		aC = cx
		cw = cy
		goto U
	}
c:
	*(*int64)(unsafe.Add(a, uint32(e))) = af
	l = *(*int32)(unsafe.Add(a, uint32(ch)))
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	cD = c + 8
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if ez != 1 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	W = *(*int32)(unsafe.Add(a, uint32(l)+256))
	cF = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if cF != 0 {
		goto X
	}
Y:
	cJ = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if cJ != 0 {
		goto Z
	}
aa:
	eE = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if eE != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(eH) < uint32(eI) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, l, 19)
	a = m.M
	b = m.StepsLeft
f:
	cN = 8
	D = e + cN
	o = d + cN
	eJ = m.G0
	t = eJ - 16
	m.G0 = t
	eK = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(D))) = eK
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = eM
	cO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cP = d + 24
	if cO == cP {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cP
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4294967296
q:
	m.G0 = t + 16
	m.StepsLeft = b - 1
	eP = Fn1414(m, d)
	a = m.M
	b = m.StepsLeft
p:
	fL = *(*int32)(unsafe.Add(a, uint32(ai)))
	fM = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = fM
	*(*int32)(unsafe.Add(a, uint32(ao))) = fL | 1
	fV = *(*int64)(unsafe.Add(a, uint32(j)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a3 = fN
	a4 = s
	ba = fV
ae:
	if a3 == 0 {
		goto e
	}
	dM = base.I32_wrap_i64(ba) & 255
	dN = 32 - dM
	dO = int32(1) << (uint(dN) % 32)
	if uint32(a4) < uint32(dO) {
		bv = dN
		r = a3
		bw = dM
		bx = dO
		s = a4
		dT = ba
		goto H
	}
e:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if fO != 1 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	dP = fP << 2
	if 12 <= uint32(dP) {
		goto af
	}
	a5 = 4
ag:
	fR = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if fR == 0 {
		goto l
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if int32(uint32(a5)>>(uint(32-fS)%32)) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	fT = Fn1425(m, ad, a5, 0)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = c + 48
	m.StepsLeft = b
	return
A:
	ag = be
	goto B
C:
	bg = bf << (uint(bd) % 32)
	goto D
E:
	p = ah
	bk = bj & -4
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(p)))
	P = -2
	*(*int32)(unsafe.Add(a, uint32(p))) = d0 & P
	bl = 4
	bm = p + bl
	d1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = d1 & P
	bn = p + 8
	d2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = d2 & P
	bo = p + 12
	d3 = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = d3 & P
	bp = bk - bl
	if bp != 0 {
		p = p + 16
		bk = bp
		goto ah
	}
	goto G
I:
	a3 = r
	a4 = s + 1
	ba = dT
	goto ae
J:
	bC = -1
	al = 1
	bD = ak
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = 1
	am = (al + bD) & int32(int64(bC<<(uint(bv)%32))^int64(bC))
	bF = r + am<<2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if bG&bE != 0 {
		al = al + bE
		bD = am
		goto ai
	}
	an = am
	ao = bF
	bH = bG
	goto K
m:
	n = d + 8
	eQ = m.G0
	v = eQ - 16
	m.G0 = v
	eR = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(q))) = eR
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	eS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = eT
	cW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cX = d + 24
	if cW == cX {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cX
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 4294967296
r:
	m.G0 = v + 16
	a6 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = -523986010112
	if uint64(a6) < 18446743571198377984 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a6)&-1048576)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if eW != 1 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if e == eX {
		goto ak
	}
	eY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eY == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c4 = -2
	aL = *(*int32)(unsafe.Add(a, uint32(c+40)))
	c5 = aL * -480352335
	if uint32(c5) <= 1 {
		goto al
	}
	X = c5 & c4
am:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	c7 = int32(uint32(X) >> (uint(c6) % 32))
	c8 = c7 << 2
	c9 = I + c8
	aM = *(*int32)(unsafe.Add(a, uint32(c9)))
	if aM == 0 {
		goto a
	}
	da = 32 - c6
	if I != 0 {
		goto an
	}
	db = 0
ao:
	dc = I + db<<2
	if X == aM&-2 {
		goto ap
	}
aq:
	dd = -1
	de = int32(int64(dd<<(uint(da)%32)) ^ int64(dd))
	df = de & (c7 + 1)
	dg = I + df<<2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if dh == 0 {
		goto a
	}
	aN = 2
	aO = dh
	aP = df
	di = dg
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == aO&-2 {
		goto as
	}
at:
	dj = (aN + aP) & de
	dk = I + dj<<2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if dl != 0 {
		aN = aN + 1
		aO = dl
		aP = dj
		di = dk
		goto ar
	}
a:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a6
	e6 = m.G0
	x = e6 - 16
	m.G0 = x
	z = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(z) < 18446743571198377984 {
		goto i
	}
	J = base.I32_wrap_i64(z)
	Z = J & -1048576
	e7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if e7 != 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	e8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aS)+8))))
	if e8 == 0 {
		goto i
	}
	e9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z+int32(uint32(J)>>6)&16380-192)))))
	if int32(uint32(e9)>>(uint(int32(uint32(J)>>3))%32))&1 != 0 {
		goto i
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+16)))
	if fa == 1 {
		goto au
	}
av:
	ff = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(J&-4096)+4)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg<<2)+uint32(_consts[10])))
	m.StepsLeft = b - 1
	Fn3508(m, ff, J, fh)
	a = m.M
	b = m.StepsLeft
i:
	a7 = *(*int64)(unsafe.Add(a, uint32(c+40)))
	*(*int64)(unsafe.Add(a, uint32(d))) = a7
	if uint64(a7) < 18446743571198377984 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a7)&-1048576)))
	if aT == 0 {
		goto s
	}
	if 18446743571198377984 <= uint64(z) {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d
	m.StepsLeft = b - 1
	Fn1422(m, aT, aT, x+8, 19)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = x + 16
	dp = e + 8
	m.StepsLeft = b - 1
	Fn1437(m, n, dp)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	if uint64(a8) < 18446743571198377984 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a8)&-1048576)))
	if i == 0 {
		goto b
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	dq = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dq
	if fl != 1 {
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if dq == fm {
		goto ay
	}
	fn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if fn == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dr = -2
	aU = *(*int32)(unsafe.Add(a, uint32(c+40)))
	ds = aU * -480352335
	if uint32(ds) <= 1 {
		goto az
	}
	aa = ds & dr
aA:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	du = int32(uint32(aa) >> (uint(dt) % 32))
	dv = du << 2
	dw = L + dv
	aV = *(*int32)(unsafe.Add(a, uint32(dw)))
	if aV == 0 {
		goto b
	}
	dx = 32 - dt
	if L != 0 {
		goto aB
	}
	dy = 0
aC:
	dz = L + dy<<2
	if aa == aV&-2 {
		goto aD
	}
aE:
	dA = -1
	dB = int32(int64(dA<<(uint(dx)%32)) ^ int64(dA))
	dC = dB & (du + 1)
	dD = L + dC<<2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	if dE == 0 {
		goto b
	}
	aW = 2
	aX = dE
	aY = dC
	dF = dD
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == aX&-2 {
		goto aG
	}
aH:
	dG = (aW + aY) & dB
	dH = L + dG<<2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if dI != 0 {
		aW = aW + 1
		aX = dI
		aY = dG
		dF = dH
		goto aF
	}
b:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a8
	fv = m.G0
	y = fv - 16
	m.G0 = y
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(A) < 18446743571198377984 {
		goto j
	}
	N = base.I32_wrap_i64(A)
	ac = N & -1048576
	fw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if fw != 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	fx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)+8))))
	if fx == 0 {
		goto j
	}
	fy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac+int32(uint32(N)>>6)&16380-192)))))
	if int32(uint32(fy)>>(uint(int32(uint32(N)>>3))%32))&1 != 0 {
		goto j
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+16)))
	if fz == 1 {
		goto aI
	}
aJ:
	fE = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(N&-4096)+4)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF<<2)+uint32(_consts[10])))
	m.StepsLeft = b - 1
	Fn3508(m, fE, N, fG)
	a = m.M
	b = m.StepsLeft
j:
	a9 = *(*int64)(unsafe.Add(a, uint32(c+40)))
	*(*int64)(unsafe.Add(a, uint32(e))) = a9
	if uint64(a9) < 18446743571198377984 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a9)&-1048576)))
	if a2 == 0 {
		goto t
	}
	if 18446743571198377984 <= uint64(A) {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = e
	m.StepsLeft = b - 1
	Fn1422(m, a2, a2, y+8, 19)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = y + 16
	m.StepsLeft = b - 1
	Fn1437(m, dp, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fK = Fn1414(m, c+8)
	a = m.M
	b = m.StepsLeft
	goto p
M:
	*(*int64)(unsafe.Add(a, uint32(e))) = af
	goto f
aM:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ae
	goto m
L:
	ae = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = -523986010112
	if uint64(ae) < 18446743571198377984 {
		goto aM
	}
	bL = base.I32_wrap_i64(ae) & -1048576
	f = *(*int32)(unsafe.Add(a, uint32(bL)))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if d5 != 1 {
		goto d
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if d == d6 {
		goto aN
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d7 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bM = -2
	ap = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bN = ap * -480352335
	if uint32(bN) <= 1 {
		goto aO
	}
	R = bN & bM
aP:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bP = int32(uint32(R) >> (uint(bO) % 32))
	bQ = bP << 2
	bR = B + bQ
	aq = *(*int32)(unsafe.Add(a, uint32(bR)))
	if aq == 0 {
		goto d
	}
	bS = 32 - bO
	if B != 0 {
		goto aQ
	}
	bT = 0
aR:
	bU = B + bT<<2
	if R == aq&-2 {
		goto aS
	}
aT:
	bV = -1
	bW = int32(int64(bV<<(uint(bS)%32)) ^ int64(bV))
	bX = bW & (bP + 1)
	bY = B + bX<<2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ == 0 {
		goto d
	}
	ar = 2
	as = bZ
	at = bX
	b0 = bY
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == as&-2 {
		goto aV
	}
aW:
	b1 = (ar + at) & bW
	b2 = B + b1<<2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if b3 != 0 {
		ar = ar + 1
		as = b3
		at = b1
		b0 = b2
		goto aU
	}
d:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ae
	k = *(*int32)(unsafe.Add(a, uint32(bL)))
	if k == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 8
	b7 = c + 40
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if ef != 1 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	T = *(*int32)(unsafe.Add(a, uint32(k)+256))
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if b9 != 0 {
		goto aX
	}
aY:
	cd = *(*int32)(unsafe.Add(a, uint32(T)+84))
	if cd != 0 {
		goto aZ
	}
a0:
	ek = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if ek != 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
	em = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = em
	en = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if uint32(en) < uint32(eo) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 19)
	a = m.M
	b = m.StepsLeft
k:
	goto m
aN:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	goto d
aO:
	R = bM
	goto aP
aQ:
	bT = int32(1) << (uint(bS) % 32)
	goto aR
u:
	if uint32(au) < 2 {
		goto d
	}
	if au&1 != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
a4:
	eb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b5 = 1
	b6 = eb - b5
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b6
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ed = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ed != 0 {
		goto a5
	}
	S = 0
a6:
	if base.B2i32(uint32(S) < 5)|base.B2i32(uint32(int32(uint32(S)>>2)) < uint32(b6)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ee = Fn1135(m, f, int32(uint32(S)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
aS:
	d8 = *(*int32)(unsafe.Add(a, uint32(bQ+bU)))
	if d8 == ap {
		au = aq
		av = bR
		goto u
	}
	goto aT
aV:
	d9 = *(*int32)(unsafe.Add(a, uint32(bU+at<<2)))
	if d9 == ap {
		au = as
		av = b0
		goto u
	}
	goto aW
a3:
	b4 = 1
	*(*int32)(unsafe.Add(a, uint32(av))) = b4
	ea = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ea + b4
	goto a4
a5:
	S = b5 << (uint(32-ec) % 32)
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	eg = *(*int32)(unsafe.Add(a, uint32(T)+8))
	aw = eg
	ca = b9 << 2
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(b8-eh) <= 1048575 {
		goto k
	}
	cb = 4
	cc = ca - cb
	if cc != 0 {
		aw = aw + cb
		ca = cc
		goto a8
	}
	goto aY
aZ:
	ei = *(*int32)(unsafe.Add(a, uint32(T)+80))
	ax = ei
	ce = cd << 2
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(b8-ej) <= 1048575 {
		goto k
	}
	cf = 4
	cg = ce - cf
	if cg != 0 {
		ax = ax + cf
		ce = cg
		goto a9
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	el = Fn1535(m, k, k+28)
	a = m.M
	b = m.StepsLeft
	if el == 0 {
		goto a7
	}
	goto a2
N:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	goto c
O:
	U = ci
	goto P
Q:
	cp = int32(1) << (uint(co) % 32)
	goto R
v:
	if uint32(aD) < 2 {
		goto c
	}
	if aD&1 != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
bb:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cB = 1
	cC = ev - cB
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cC
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ex = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ex != 0 {
		goto bc
	}
	V = 0
bd:
	if base.B2i32(uint32(V) < 5)|base.B2i32(uint32(int32(uint32(V)>>2)) < uint32(cC)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ey = Fn1135(m, g, int32(uint32(V)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
S:
	es = *(*int32)(unsafe.Add(a, uint32(cm+cq)))
	if es == ay {
		aD = az
		aE = cn
		goto v
	}
	goto T
V:
	et = *(*int32)(unsafe.Add(a, uint32(cq+aC<<2)))
	if et == ay {
		aD = aB
		aE = cw
		goto v
	}
	goto W
ba:
	cA = 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cA
	eu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = eu + cA
	goto bb
bc:
	V = cB << (uint(32-ew) % 32)
	goto bd
be:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	eA = *(*int32)(unsafe.Add(a, uint32(W)+8))
	aF = eA
	cG = cF << 2
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(cE-eB) <= 1048575 {
		goto f
	}
	cH = 4
	cI = cG - cH
	if cI != 0 {
		aF = aF + cH
		cG = cI
		goto bf
	}
	goto Y
Z:
	eC = *(*int32)(unsafe.Add(a, uint32(W)+80))
	aG = eC
	cK = cJ << 2
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(cE-eD) <= 1048575 {
		goto f
	}
	cL = 4
	cM = cK - cL
	if cM != 0 {
		aG = aG + cL
		cK = cM
		goto bg
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	eF = Fn1535(m, l, l+28)
	a = m.M
	b = m.StepsLeft
	if eF == 0 {
		goto be
	}
	goto ac
ad:
	cQ = e + 24
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cR == 0 {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	u = cS
	E = cQ
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	if aH != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
w:
	cU = 4
	cV = u + cU
	if uint32(cV) < uint32(cS+cR<<2) {
		u = cV
		E = E + cU
		goto bh
	}
	goto q
bi:
	cT = aH & -1048576
	F = *(*int32)(unsafe.Add(a, uint32(cT)))
	if F == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(F)+273)))
	if eN != 1 {
		goto n
	}
	eO = *(*int32)(unsafe.Add(a, uint32(F)+156))
	if eO == u {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn1413(m, F+128, t+8)
	a = m.M
	b = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(cT)))
	if aI == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = E
	m.StepsLeft = b - 1
	Fn1422(m, aI, aI+128, t+12, 20)
	a = m.M
	b = m.StepsLeft
	goto w
bj:
	*(*int32)(unsafe.Add(a, uint32(F)+156)) = 0
	goto n
aj:
	cY = c + 32
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cZ == 0 {
		goto r
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	w = c0
	G = cY
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	if aJ != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
x:
	c2 = 4
	c3 = w + c2
	if uint32(c3) < uint32(c0+cZ<<2) {
		w = c3
		G = G + c2
		goto bk
	}
	goto r
bl:
	c1 = aJ & -1048576
	H = *(*int32)(unsafe.Add(a, uint32(c1)))
	if H == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(H)+273)))
	if eU != 1 {
		goto o
	}
	eV = *(*int32)(unsafe.Add(a, uint32(H)+156))
	if eV == w {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn1413(m, H+128, v+8)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c1)))
	if aK == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = G
	m.StepsLeft = b - 1
	Fn1422(m, aK, aK+128, v+12, 20)
	a = m.M
	b = m.StepsLeft
	goto x
bm:
	*(*int32)(unsafe.Add(a, uint32(H)+156)) = 0
	goto o
ak:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	goto a
al:
	X = c4
	goto am
an:
	db = int32(1) << (uint(da) % 32)
	goto ao
y:
	if uint32(aQ) < 2 {
		goto a
	}
	if aQ&1 != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
bo:
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dn = 1
	do = e2 - dn
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = do
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e4 != 0 {
		goto bp
	}
	Y = 0
bq:
	if base.B2i32(uint32(Y) < 5)|base.B2i32(uint32(int32(uint32(Y)>>2)) < uint32(do)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e5 = Fn1135(m, h, int32(uint32(Y)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
ap:
	eZ = *(*int32)(unsafe.Add(a, uint32(c8+dc)))
	if eZ == aL {
		aQ = aM
		aR = c9
		goto y
	}
	goto aq
as:
	e0 = *(*int32)(unsafe.Add(a, uint32(dc+aP<<2)))
	if e0 == aL {
		aQ = aO
		aR = di
		goto y
	}
	goto at
bn:
	dm = 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dm
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e1 + dm
	goto bo
bp:
	Y = dn << (uint(32-e3) % 32)
	goto bq
au:
	fb = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+68))
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd+172)))
	if fc != fe {
		goto i
	}
	goto av
s:
	if uint64(z) < 18446743571198377984 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z)&-1048576)))
	if K == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(K)+273)))
	if fj != 1 {
		goto g
	}
	fk = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if d == fk {
		goto br
	}
	m.StepsLeft = b - 1
	Fn1413(m, K, x+12)
	a = m.M
	b = m.StepsLeft
	goto g
aw:
	fi = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z)&-1048576)))
	if fi != 0 {
		goto g
	}
	goto ax
br:
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = 0
	goto g
ay:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto b
az:
	aa = dr
	goto aA
aB:
	dy = int32(1) << (uint(dx) % 32)
	goto aC
z:
	if uint32(aZ) < 2 {
		goto b
	}
	if aZ&1 != 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
bt:
	fr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dK = 1
	dL = fr - dK
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dL
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ft = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ft != 0 {
		goto bu
	}
	ab = 0
bv:
	if base.B2i32(uint32(ab) < 5)|base.B2i32(uint32(int32(uint32(ab)>>2)) < uint32(dL)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	fu = Fn1135(m, i, int32(uint32(ab)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
aD:
	fo = *(*int32)(unsafe.Add(a, uint32(dv+dz)))
	if fo == aU {
		aZ = aV
		a0 = dw
		goto z
	}
	goto aE
aG:
	fp = *(*int32)(unsafe.Add(a, uint32(dz+aY<<2)))
	if fp == aU {
		aZ = aX
		a0 = dF
		goto z
	}
	goto aH
bs:
	dJ = 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dJ
	fq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = fq + dJ
	goto bt
bu:
	ab = dK << (uint(32-fs) % 32)
	goto bv
aI:
	fA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+68))
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC+172)))
	if fB != fD {
		goto j
	}
	goto aJ
t:
	if uint64(A) < 18446743571198377984 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(A)&-1048576)))
	if O == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = e
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(O)+273)))
	if fI != 1 {
		goto h
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(O)+28))
	if e == fJ {
		goto bw
	}
	m.StepsLeft = b - 1
	Fn1413(m, O, y+12)
	a = m.M
	b = m.StepsLeft
	goto h
aK:
	fH = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(A)&-1048576)))
	if fH != 0 {
		goto h
	}
	goto aL
bw:
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = 0
	goto h
af:
	dQ = 1
	fQ = base.I32_div_u_s(dP|2, int32(3))
	a5 = dQ << (uint(0-base.I32_clz(fQ-dQ)) % 32)
	goto ag
}
func Fn1885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, c, j, aE, aF, aG, R, aH, aI, aJ, v, aK, aL, aM, aN, aO int32
	var x, S, aP, aQ, aR, aS, aT, h, T, aU, U, aV, aW, aX, aY, aZ int32
	var a0, e, D, a1, V, a2, W, X, a3, a4, Y, Z, a5, a6, l, f int32
	var aa, a7, a8, a9, ab, ac, ba, bb, bc, bd, i, ad, ae, af, ag, ah int32
	var be, bf, bg, bh, ai, y, r, bi, n, aj, E, bj, z, F, ak, al int32
	var am, bk, bl, an, bm, bn, bo, bp, bq, br, bs, bt, bu, G, bv, s int32
	var bw, bx, H, ao, by, bz, I, J, bA, bB, ap, bC, K, bD, bE, k int32
	var bF, bG, bH, bI, bJ, bK, bL, t, bM, aq, L, ar, as, N, at, au int32
	var av, aw, ax, bN, ay, az, bO, aA, bP, O, A, aB, bQ, bR, g, P int32
	var bS, bT, bU int32
	var o, bV, u, bW, B, w, Q, bX, bY, bZ, C int64
	var p, b0, q, aC, d float64
	_, _, _, _ = aI, aL, bz, bS
	aD = m.G0
	c = aD - 192
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	if j != 0 {
		goto m
	}
n:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 18446743536838639616 <= uint64(o) {
		goto o
	}
	B = o
p:
	if uint64(B) < 18446743528248705024 {
		goto q
	}
	p = base.F64_convert_i32_s(base.I32_wrap_i64(B))
r:
	if l1 != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	af = Fn1790(m, l0, p, 10)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(af) | -489626271744
	g = 1
a:
	P = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if P != 0 {
		goto v
	}
w:
	m.G0 = c + 192
	m.StepsLeft = b
	return g
m:
	aE = 8506806
	aF = 8475645
	aG = c + 48
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aH) <= uint32(R) {
		goto x
	}
y:
	aI = 4
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+4))))
	v = aJ + R*40
	aK = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(aE))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v)+4)), uint32(aF))
	aL = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v)+8)), uint32(aG))
	aM = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v)+32)), uint32(aM))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v)+24)), uint32(aK))
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	aO = aN + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(aO))
	goto n
x:
	m.StepsLeft = b - 1
	Fn5250(m, j)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8594781
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if o&-4294967296 != -498216206336 {
		u = o
		goto g
	}
	x = base.I32_wrap_i64(o)
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ == 25377272 {
		goto A
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if aR&48 != 0 {
		u = o
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if aT != 25437567 {
		u = o
		goto g
	}
	h = x
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if aU&48 != 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if aV != 25437567 {
		goto D
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+672))
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aX == aZ {
		goto E
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+9)))
	if a0 != 0 {
		l = 0
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if e == 0 {
		l = e
		goto d
	}
	D = e & -1048576
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a1 != 0 {
		l = e
		goto d
	}
	V = D - -64
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V+int32(uint32(e)>>6)&16380-256)))))
	W = int32(uint32(e) >> 3)
	if int32(uint32(a2)>>(uint(W)%32))&1 != 0 {
		l = e
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(D)+32))
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	if a3 != 0 {
		goto F
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if a4 == 1 {
		l = e
		goto d
	}
	Y = 1
	Z = W&131071 + Y
	a5 = 0
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V+int32(uint32(Z)>>3)&32764-256)))))
	if int32(uint32(a6)>>(uint(Z)%32))&Y == a5 {
		l = e
		goto d
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
	l = e
d:
	f = l
e:
	if f != 0 {
		goto G
	}
H:
	if f == 0 {
		goto I
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 == 25377272 {
		ad = f
		goto j
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = bV
g:
	ab = 0
	if 18446743528248705024 <= uint64(u) {
		goto J
	}
	ac = ab
K:
	switch ac {
	case 0, 2:
		i = 8463970
		goto b
	default:
	case 4:
		goto L
	case 6:
		goto M
	case 8:
		goto N
	case 10:
		goto O
	case 12:
		goto P
	case 13:
		goto Q
	case 14:
		goto R
	case 15:
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bW = *(*int64)(unsafe.Add(a, uint32(ad+16)))
	B = bW
	goto p
A:
	ad = x
	goto j
C:
	f = h
	goto e
D:
	f = h
	goto e
E:
	f = h
	goto e
F:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	f = e
	goto e
G:
	if h != f {
		h = f
		goto B
	}
	goto H
I:
	aa = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, aa, 1)
	a = m.M
	b = m.StepsLeft
	g = aa
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8475645
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8464366
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c+16, 2)
	a = m.M
	b = m.StepsLeft
	g = ab
	goto a
N:
	i = 8477382
	goto b
O:
	i = 8534366
	goto b
P:
	ba = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	i = bd
	goto b
Q:
	i = 8411591
	goto b
S:
	i = 8479425
	goto b
R:
	i = 8493787
	goto b
L:
	i = 8480040
	goto b
M:
	i = 8529440
	goto b
J:
	ac = base.I32_wrap_i64(int64(uint64(u)>>32)) & 15
	goto K
q:
	p = base.F64_reinterpret_i64(B)
	goto r
T:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	if Q == -541165879296 {
		d = base.F64_convert_i32_s(base.I32_wrap_i64(w))
		goto f
	}
	if uint64(w) < 18446743528248705024 {
		goto U
	}
	if Q != -489626271744 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w))))
	if ag&2048 == 0 {
		goto k
	}
	d = base.F64_convert_i32_u(int32(uint32(ag) >> 16))
f:
	if base.F64_ne(p, p) != 0 {
		goto V
	}
	if base.F64_eq(base.F64_abs(p), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto W
	}
	if base.F64_le(d, float64(100))&base.F64_ge(d, float64(1)) == 0 {
		goto X
	}
	bt = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if bt&1 != 0 {
		goto h
	}
	bu = 25959620
	G = 0
	bv = m.G0
	s = bv - 32
	m.G0 = s
	bw = base.AtomicLoad32_8u(m, bu, G)
	if bw == G {
		goto Y
	}
	ap = G
Z:
	m.G0 = s + 32
	if ap == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, _consts[11])) = 6
	*(*int64)(unsafe.Add(a, _consts[12])) = 94489280506
	bC = 101
	*(*uint8)(unsafe.Add(a, _consts[13])) = uint8(bC)
	*(*int32)(unsafe.Add(a, _consts[14])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[15])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[16])) = 9
	K = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = K
	bD = 25959620
	bE = m.G0
	k = bE - 48
	m.G0 = k
	bF = 1
	base.AtomicStore32_8(m, bD, K, bF)
	m.StepsLeft = b - 1
	bG = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bG == K {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, k+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ae = l2 + 16
	w = *(*int64)(unsafe.Add(a, uint32(ae)))
	Q = w & -4294967296
	if Q != -523986010112 {
		goto T
	}
	goto t
u:
	g = 0
	goto a
U:
	q = base.F64_reinterpret_i64(w)
ab:
	if base.F64_eq(q, float64(0)) != 0 {
		d = float64(0)
		goto f
	}
	if base.F64_eq(q, q) != 0 {
		goto ac
	}
	aC = float64(0)
ad:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(q)&9223372036854775807) {
		d = aC
		goto f
	}
	d = base.F64_add(base.F64_trunc(q), float64(0))
	goto f
k:
	ah = 0
	m.StepsLeft = b - 1
	be = Fn1672(m, l0, ae, c+40)
	a = m.M
	b = m.StepsLeft
	if be == ah {
		g = ah
		goto a
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	q = b0
	goto ab
ac:
	aC = q
	goto ad
V:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[4])))
	bX = int64(*(*uint32)(unsafe.Add(a, uint32(bg)+1220)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bX | -489626271744
	g = 1
	goto a
W:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ai = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[4])))
	if base.F64_gt(p, float64(0)) == 0 {
		bZ = int64(*(*uint32)(unsafe.Add(a, uint32(ai)+1236)))
		*(*int64)(unsafe.Add(a, uint32(l2))) = bZ | -489626271744
		g = 1
		goto a
	}
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(ai)+856)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bY | -489626271744
	g = 1
	goto a
X:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = C
	y = 0
	r = c - -64
	bi = m.G0
	n = bi - 16
	m.G0 = n
	if base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == y)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(d)&9223372036854775807))|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == y)|base.F64_ne(d, base.F64_trunc(d))) == y {
		goto ae
	}
	bn = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if bn&1 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	bo = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, _consts[11])) = 6
	*(*int64)(unsafe.Add(a, _consts[12])) = 94489280506
	bp = 101
	*(*uint8)(unsafe.Add(a, _consts[13])) = uint8(bp)
	*(*int32)(unsafe.Add(a, _consts[14])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[15])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[16])) = 9
	*(*int32)(unsafe.Add(a, _consts[17])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
l:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	m.StepsLeft = b - 1
	Fn10886(m, d, n+4)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	br = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(bq+br))) = uint8(bs)
af:
	m.G0 = n + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn11038(m, l0, 113, c, 1)
	a = m.M
	b = m.StepsLeft
	g = y
	goto a
ae:
	aj = r + 31
	E = base.I32_trunc_sat_f64_s(d)
	if 0 <= E {
		goto ag
	}
	bj = 45
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bj)
	z = 0 - E
	F = r + 1
ah:
	ak = aj - F
	if ak <= 9 {
		goto ai
	}
aj:
	m.StepsLeft = b - 1
	bl = Fn622(m, F, z)
	a = m.M
	b = m.StepsLeft
	an = bl
ak:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bm)
	goto af
ag:
	z = E
	F = r
	goto ah
ai:
	al = 1
	am = int32(uint32((32-base.I32_clz(z|al))*1233) >> 12)
	bk = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[18])))
	if ak < am-base.B2i32(uint32(z) < uint32(bk))+al {
		an = aj
		goto ak
	}
	goto aj
h:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 128
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c - -64
	m.StepsLeft = b - 1
	bL = Fn10890(m, 25959584, p, base.I32_trunc_sat_f64_s(d), c+52)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		goto z
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(t+bM))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = -1
	L = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(t) <= 2 {
		goto al
	}
	if uint32(t) < 1073741823 {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bN + ay
	az = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, az)
	a = m.M
	b = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bO - ay
	A = az
am:
	if A != 0 {
		goto an
	}
ao:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 0 <= aB {
		goto ap
	}
aq:
	g = base.B2i32(A != 0)
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(s))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, s+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	bx = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto as
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if H&2 != 0 {
		goto at
	}
	J = H
au:
	if J != 1 {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	bB = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bB != 0 {
		goto ar
	}
	ap = base.B2i32(J != 1)
	goto Z
at:
	ao = H
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = ao | 4
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(by)
	m.StepsLeft = b - 1
	bz = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if I&2 != 0 {
		ao = I
		goto ax
	}
	J = I
	goto au
av:
	bA = 2
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(bA)
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(k))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, k+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	bI = 1
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(bI)
	m.StepsLeft = b - 1
	bJ = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bJ != 0 {
		goto az
	}
	if bH&4 != 0 {
		goto aA
	}
aB:
	m.G0 = k + 48
	goto h
aA:
	m.StepsLeft = b - 1
	bK = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		goto ay
	}
	goto aB
i:
	A = O
	goto am
c:
	m.StepsLeft = b - 1
	bP = Fn5977(m, l0, L, t, aq)
	a = m.M
	b = m.StepsLeft
	O = bP
	goto i
aC:
	aA = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[20])))
	if aA != 0 {
		O = aA
		goto i
	}
	goto c
al:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if t == 0 {
		goto aC
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[21])))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if t == 1 {
		goto aD
	}
	if base.I32_extend8_s(N) < 0 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[22]))))
	if at == 255 {
		goto c
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(L)+1)))
	if au < 0 {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[22]))))
	if av == 255 {
		goto c
	}
	aw = as + at<<8 + av<<2
aE:
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		goto c
	}
	O = ax
	goto i
aD:
	aw = as + N<<2 + 16384
	goto aE
an:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(A) | -489626271744
	goto ao
ap:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(bQ+aB))) = uint8(bR)
	goto aq
v:
	bS = 8
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+8))))
	bU = bT - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P)+8)), uint32(bU))
	goto w
}
func Fn2029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, r, w, aN, P, s, x, aO, Q, i, o, aP, R, y, z int32
	var S, aQ, T, U, V, A, W, aR, X, Y, aS, Z, aT, aU, aa, B int32
	var aV, aW, ab, ac, aX, C, ad, ae, af, ag, k, ah, ai, aY, aj, ak int32
	var aZ, D, al, a0, p, t, a1, E, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, am, bb, an, ao, ap, aq, e, u, bc, j, ar, F, l, as, bd int32
	var be, at, G, H, I, au, bf, bg, bh, bi, bj, J, bk, bl, bm, av int32
	var aw, n, bn, bo, ax, bp, ay, d, az, v, bq, br, aA, K, aB, aC int32
	var aD, bs, bt, bu, bv, bw, bx, aE, by, bz, g, aF, bA, bB, bC, bD int32
	var bE, L, aG, bF, bG, bH, N, bI, bJ, bK, bL, aH, aI, bM, bN, aJ int32
	var aK, aL, bO, h, O, bP, q, bQ, bR, bS, bT int32
	var aM, bU int64
	_, _ = bz, bI
	f = m.G0
	c = f + -64
	m.G0 = c
	if l1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	m.G0 = c - -64
	m.StepsLeft = b
	return q
d:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	q = 1
	goto a
j:
	bO = m.G0
	h = bO - 1056
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8579281
	O = h + 32
	m.StepsLeft = b - 1
	Fn3720(m, O, 8452071, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	bP = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	Fn973(m, bP, 8631474, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = O
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
i:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	w = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = f + -36
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aN
	if l1 == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	s = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(w))) = f + -48
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aO&16 == x {
		goto l
	}
	i = s
m:
	o = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 256 < uint32(o) {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R&64 != 0 {
		goto n
	}
	y = aP
o:
	if R&1024 != 0 {
		goto p
	}
	if o != 0 {
		goto q
	}
r:
	Y = 0
s:
	if Y != 0 {
		goto d
	}
t:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aS&16 == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	aa = Fn2007(m, r, i, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	B = aa
v:
	if B < 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(aW+56)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+924))
	if ac != 0 {
		goto x
	}
	C = 0
	m.StepsLeft = b - 1
	ad = Fn5554(m, ab+920, l0, C)
	a = m.M
	b = m.StepsLeft
	ae = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ad
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = af
	if ad == C {
		aJ = af
		aK = ae
		aL = C
		goto y
	}
	ag = f + -4
z:
	m.StepsLeft = b - 1
	k = Fn1193(m, l0, 1, ag)
	a = m.M
	b = m.StepsLeft
	ah = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + -24
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ai
	if k != 0 {
		goto A
	}
	aH = ai
	aI = ah
B:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	bM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aJ = bN
	aK = bM
	aL = base.B2i32(k != 0)
y:
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ
	q = aL
	goto a
l:
	m.StepsLeft = b - 1
	Q = Fn5955(m, s, l0)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		q = x
		goto a
	}
	i = Q
	goto m
n:
	y = i + 8
	goto o
p:
	if o != 0 {
		goto C
	}
D:
	V = 0
E:
	if V == 0 {
		goto t
	}
	goto d
C:
	z = y
	S = o
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	switch aQ - 36 {
	case 0, 4, 5, 6, 7, 10, 27, 55, 56, 57, 58, 87, 88, 89:
		V = 1
		goto E
	default:
	}
	T = 1
	U = S - T
	if U != 0 {
		z = z + T
		S = U
		goto F
	}
	goto D
q:
	A = y
	W = o
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	switch aR - 36 {
	case 0, 4, 5, 6, 7, 10, 27, 55, 56, 57, 58, 87, 88, 89:
		Y = 1
		goto s
	default:
	}
	X = W - 1
	if X != 0 {
		A = A + 2
		W = X
		goto G
	}
	goto r
u:
	Z = 0
	m.StepsLeft = b - 1
	aT = Fn2014(m, l0, r, i, f+-52)
	a = m.M
	b = m.StepsLeft
	if aT == Z {
		q = Z
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = aU
	goto v
w:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -532575944704
	q = 1
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + 20
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aX
	ag = f + -4
	goto z
A:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aj = aY - 16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if 2 <= uint32(ak) {
		goto H
	}
	an = aj
I:
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 1
	ao = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(ap))) = base.I64_extend_i32_u(aq) | -489626271744
	e = *(*int32)(unsafe.Add(a, uint32(aq&-1048576)))
	if e != 0 {
		goto J
	}
K:
	J = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk)+4)))
	if bl&1984 != 0 {
		goto L
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)+8))
	av = bm
M:
	*(*int64)(unsafe.Add(a, uint32(av))) = base.I64_extend_i32_u(B) | -541165879296
	aw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	n = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ax = int32(uint32(bo)>>6) & 31
	if 2 <= uint32(ax) {
		goto N
	}
	bp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ay = bp + (1-ax)<<3
O:
	*(*int64)(unsafe.Add(a, uint32(ay))) = base.I64_extend_i32_u(aw) | -489626271744
	d = *(*int32)(unsafe.Add(a, uint32(aw&-1048576)))
	if d == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if az != n {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if 2 <= uint32(v) {
		goto P
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+196))
	aA = br + v
	if aA == 0 {
		goto e
	}
	K = aA
Q:
	aB = base.B2i32(v != 0)
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = aB
	aC = 2
	if uint32(K) <= uint32(aC) {
		goto R
	}
	aD = K
S:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aD - aB
b:
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bU | -498216206336
	bK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aH = bL
	aI = bK
	goto B
H:
	aZ = m.G1
	D = 8
	al = ak - 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aM = *(*int64)(unsafe.Add(a, uint32(a0+D)))
	if uint64(aM) < 18446743571198377984 {
		goto c
	}
	p = base.I32_wrap_i64(aM)
	t = p & -1048576
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a1 != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)+32))
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if a2 == 0 {
		goto c
	}
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(a3)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if a4 == 1 {
		goto U
	}
V:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[10])))
	m.StepsLeft = b - 1
	Fn3508(m, a8, p, ba)
	a = m.M
	b = m.StepsLeft
c:
	am = al - 1
	if am != 0 {
		D = D + 8
		al = am
		goto T
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	an = bb - 16
	goto I
U:
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+68))
	a7 = *(*int32)(unsafe.Add(a, uint32(aZ+172)))
	if a6 != a7 {
		goto c
	}
	goto V
J:
	u = 1
	bc = *(*int32)(unsafe.Add(a, uint32(ap-16)))
	j = int32(uint32(bc) >> 21)
	ar = *(*int32)(unsafe.Add(a, uint32(e)+188))
	F = ao | u
	if ar != F {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(j) < uint32(l) {
		goto W
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+196))
	at = be + l
	if uint32(at) < uint32(j) {
		goto f
	}
	G = j + u
	H = at
X:
	if uint32(j) < uint32(l) {
		goto Y
	}
	I = l
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = I
	if uint32(G) < uint32(H) {
		goto aa
	}
	au = G
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = au - I
ac:
	goto K
f:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bf != 1 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F&-1048576)))
	if bg != 0 {
		goto g
	}
	if ar != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = F
	bi = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bi) < uint32(bj) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
g:
	goto ac
W:
	as = j + u
	if uint32(as) < uint32(l) {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+196))
	G = as
	H = bd + l
	goto X
Y:
	I = j
	goto Z
aa:
	au = H
	goto ab
af:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	bh = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto af
	}
	goto ae
L:
	av = J + 16
	goto M
N:
	ay = n + 24
	goto O
e:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bs != 1 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if bt != 0 {
		goto b
	}
	if az != 0 {
		goto ag
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = n
	bv = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bv) < uint32(bw) {
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	if bx == 0 {
		goto ai
	}
aj:
	g = *(*int32)(unsafe.Add(a, uint32(d)+256))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+144))
	bA = *(*int32)(unsafe.Add(a, uint32(aF)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+968))
	if bB == 3 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)+204))
	if bC != 99 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(g)+20))
	L = bE - 1
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(aG) <= uint32(L) {
		goto ak
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+L<<2)))
	*(*int32)(unsafe.Add(a, uint32(g)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(g))) = bG - -1048576
	bH = *(*int32)(unsafe.Add(a, uint32(aF)))
	N = *(*int32)(unsafe.Add(a, uint32(bH)+68))
	bI = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(N)+1260)), base.Ui32(int32(1))))
	bJ = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(N)+1276)), uint32(bJ))
	m.StepsLeft = b - 1
	Fn7353(m, N)
	a = m.M
	b = m.StepsLeft
h:
	goto b
P:
	if v != 2 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+196))
	K = bq + 2
	goto Q
R:
	aD = aC
	goto S
ag:
	m.StepsLeft = b - 1
	bu = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		goto j
	}
	goto ah
ai:
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(aE)
	by = *(*int32)(unsafe.Add(a, uint32(d)+252))
	bz = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(by)+2284)), base.Ui32(aE)))
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn10874(m, L, aG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, aG, b, t, aH, aI, u, v, S, h, T, e, d, U, aJ, j int32
	var V, w, W, X, x, Y, Z, y, f, z, aK, aL, A, k, aa, aM int32
	var l, ab, n, ac, o, B, ad, aN, aO, C, aP, aQ, ae, af, ag, ah int32
	var D, ai, aj, aR, aS, p, q, aT, aU, ak, al, am, aV, an, E, i int32
	var ao, aW, aX, F, aY, aZ, a0, a1, G, a2, a3, ap, aq, a4, a5, a6 int32
	var ar, as, at, a7, a8, a9, ba, au, bb, g, bc, H, av, bd, I, be int32
	var J, aw, bf, K, ax, r, bg, bh, bi, L, ay, bj, bk, N, bl, bm int32
	var s, bn, bo, bp, bq, O, br, az, bs, bt, P, bu, bv, aA, bw, bx int32
	var aB int32
	var aC, by, bz, bA, bB, Q, aD, aE, aF, bC, bD int64
	R = 0
	aG = m.G0
	b = aG - 208
	m.G0 = b
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aC&-4294967296 != -498216206336 {
		goto i
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+204)) = uint32(aC)
	t = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = t
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 196
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 92
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0 | 1
	v = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	S = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 8
	h = l1 - base.B2i32(l1 != u)
	if 500001 <= uint32(h) {
		goto j
	}
	e = h + 2
	if 7 <= uint32(h) {
		goto k
	}
	ae = v
	af = R
l:
	ag = 3
	ah = ae + af<<(uint(ag)%32)
	D = ah
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(D))) = -523986010112
	ai = D + 8
	if uint32(ai) < uint32(ah+e<<(uint(ag)%32)) {
		D = ai
		goto m
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	aR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aR + e
	aS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS + 16
	if 2 <= uint32(l1) {
		goto n
	}
o:
	al = b + 204
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = -523986010112
	am = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	an = 0
	if l1 != 0 {
		goto p
	}
	E = 8637704
q:
	i = b + 72
	ao = b - -64
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	bB = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(aW-16))) = bB
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(aX-8))) = Q
	if Q&-4294967296 != -498216206336 {
		goto b
	}
	F = base.I32_wrap_i64(Q)
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+6)))
	if a1&2 == 0 {
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(E)))
	if aD&-4294967296 != -498216206336 {
		goto a
	}
	G = base.I32_wrap_i64(aD)
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	ap = *(*int32)(unsafe.Add(a, uint32(a3)))
	if base.B2i32(ap != 25515568)&base.B2i32(ap != 25515592) != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(G+16)))
	if aE&96 != 0 {
		goto a
	}
	aq = base.I32_wrap_i64(aE)
	if aq&128|base.B2i32(aq&7 == 6) != 0 {
		goto a
	}
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(G+32))))
	if aF == 0 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(aF))+8)))
	if a4&14 == 0 {
		goto b
	}
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	a6 = *(*int32)(unsafe.Add(a, uint32(F+56)))
	ar = *(*int32)(unsafe.Add(a, uint32(a6)+840))
	if ar != 0 {
		goto r
	}
	as = F
s:
	*(*int64)(unsafe.Add(a, uint32(a5-8))) = base.I64_extend_i32_u(as) | -498216206336
b:
	m.StepsLeft = c - 1
	at = Fn5155(m, l0, i, 0, 0)
	a = m.M
	c = m.StepsLeft
	if at != 0 {
		goto t
	}
u:
	if at == 0 {
		goto v
	}
	m.StepsLeft = c - 1
	O = Fn1976(m, l0, al, ao)
	a = m.M
	c = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	az = base.B2i32(O != 0)
y:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	P = az
d:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 8637672
	bu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v != aA {
		goto z
	}
A:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	aB = P
B:
	m.G0 = b + 208
	m.StepsLeft = c
	return aB
C:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8480432
	m.StepsLeft = c - 1
	Fn11038(m, l0, 55, b, 1)
	a = m.M
	c = m.StepsLeft
	aB = R
	goto B
j:
	T = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 118, T, 1)
	a = m.M
	c = m.StepsLeft
	P = T
	goto d
k:
	d = b + 104
	U = b + 128
	if e == 1 {
		goto E
	}
F:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = 1
	if e == V {
		goto G
	}
	x = e + j
	if base.B2i32(uint32(x) < uint32(e))|base.B2i32(134217727 < uint32(x)) != 0 {
		y = 0
		goto e
	}
	Y = 1
	Z = 3
	y = int32(uint32(Y<<(uint(0-base.I32_clz(x<<(uint(Z)%32)-Y))%32)) >> (uint(Z) % 32))
e:
	f = y
f:
	if f == 0 {
		goto H
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aL != U {
		goto I
	}
	A = f
J:
	m.StepsLeft = c - 1
	k = Fn163(m, d, A)
	a = m.M
	c = m.StepsLeft
	if k != 0 {
		goto K
	}
L:
	C = base.B2i32(k != 0)
g:
	if C == 0 {
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ae = aQ
	af = aP
	goto l
I:
	m.StepsLeft = c - 1
	n = Fn163(m, d, f)
	a = m.M
	c = m.StepsLeft
	if n != 0 {
		goto N
	}
O:
	C = base.B2i32(n != 0)
	goto g
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aJ == U {
		A = 16
		goto J
	}
	goto F
G:
	if j == 0 {
		y = V
		goto e
	}
	if 134217727 < uint32(j) {
		f = 0
		goto f
	}
	w = 1
	W = j << (uint(w) % 32)
	X = W << 3
	f = base.B2i32(7 < uint32(w<<(uint(0-base.I32_clz(X-w))%32)-X)) | W
	goto f
H:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z&1 != 0 {
		goto P
	}
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+74)) = uint8(aK)
Q:
	C = 0
	goto g
P:
	m.StepsLeft = c - 1
	Fn6732(m, z&-2)
	a = m.M
	c = m.StepsLeft
	goto Q
K:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = 0
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ab = l + aa
	if !(uint32(ab) < uint32(aa+aM<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
		goto L
	}
	by = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(l+k))) = by
	l = l + 8
	goto R
N:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = 0
	B = ac
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ad = o + ac
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(ad) < uint32(B+aN<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, B)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
		goto O
	}
	bz = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(o+n))) = bz
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = o + 8
	B = aO
	goto S
M:
	P = 0
	goto d
n:
	p = aj
	q = 0
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(aT) <= uint32(q) {
		goto D
	}
	if q == l1-1 {
		goto C
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bA = *(*int64)(unsafe.Add(a, uint32(p+(l2+24))))
	*(*int64)(unsafe.Add(a, uint32(aU+p))) = bA
	ak = q + 1
	if uint32(ak) < uint32(h) {
		p = p + 8
		q = ak
		goto T
	}
	goto o
p:
	E = l2 + 16
	goto q
r:
	as = ar
	goto s
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	bC = *(*int64)(unsafe.Add(a, uint32(a7-16)))
	*(*int64)(unsafe.Add(a, uint32(ao))) = bC
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if ba < 2 {
		s = an
		goto c
	}
	au = b + 48
	m.StepsLeft = c - 1
	bb = Fn6741(m, l0, au)
	a = m.M
	c = m.StepsLeft
	if bb == 0 {
		s = an
		goto c
	}
	g = l0 + 1128
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if g == bc {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd
	I = l0 + 1104
	be = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if I == be {
		goto W
	}
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if g == bf {
		goto Y
	}
Z:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = r
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if bg != 0 {
		goto aa
	}
ab:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25380696
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	ay = b + 16
	m.StepsLeft = c - 1
	bj = Fn1967(m, l0, al, ay, L)
	a = m.M
	c = m.StepsLeft
	if bj == L {
		N = r
		goto h
	}
	m.StepsLeft = c - 1
	bk = Fn1948(m, l0, b+24, au, ay, b+36, 1)
	a = m.M
	c = m.StepsLeft
	if bk == 0 {
		N = r
		goto h
	}
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bD | -498216206336
	N = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25380696
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	s = N
c:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	az = s
	goto y
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = H + 3816
	av = *(*int32)(unsafe.Add(a, uint32(H)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = av
	*(*int32)(unsafe.Add(a, uint32(av))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+3820)) = g
	goto V
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	J = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = J + 3936
	aw = *(*int32)(unsafe.Add(a, uint32(J)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aw
	*(*int32)(unsafe.Add(a, uint32(aw))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+3940)) = I
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = K + 3816
	ax = *(*int32)(unsafe.Add(a, uint32(K)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ax
	*(*int32)(unsafe.Add(a, uint32(ax))) = g
	*(*int32)(unsafe.Add(a, uint32(K)+3820)) = g
	goto Z
aa:
	m.StepsLeft = c - 1
	bh = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if bh == 0 {
		s = r
		goto c
	}
	goto ab
w:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(O) | -498216206336
	goto x
z:
	m.StepsLeft = c - 1
	Fn1062(m, aA)
	a = m.M
	c = m.StepsLeft
	goto A
}
func Fn2221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, r, i, aV, T, j, k, l, U, V, aW, aX, W, X int32
	var Y, z, aY, Z, aa, aZ, A, b1, B, C, b2, ab, D, E, s, ac int32
	var ad, ae, a0, a1, af, ag, ah, F, a2, ai, aj, G, b3, a3, ak, a4 int32
	var a5, a6, H, I, J, a7, a8, al, a9, am, an, ba, bb, ao, ap, aq int32
	var K, bc, n, o, b4, bd, be, ar, as, bf, bg, b5, bh, bi, bj, bk int32
	var bl, at, au, av, bm, bn, aw, bo, bp, ax, ay, az, L, bq, t, u int32
	var b6, N, aA, br, bs, bt, bu, bv, bw, bx, aB, aC, aD, by, bz, aE int32
	var bA, bB, aF, aG, aH, O, bC, v, w, b7, P, aI, bD, bE, bF, e int32
	var d, x, y, bG, b8, aJ, bH, aK, aL, bI, b9, bJ, aM, bK, Q, bL int32
	var bM, R, aN, ca, aO, cb, bN, S, aP, bO, aQ, bP, bQ, p, cc, q int32
	var aR, bR, aS, cd, bS, bT, aT, h, bU, bV, bW, bX, bY, bZ, aU, b0 int32
	_, _, _, _ = b3, b4, b6, b7
	if l4 == 0 {
		goto a
	}
	f = l0
	c = l1
	g = l2
	r = l3
	i = l4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(r <= l6)|base.B2i32(i <= l6) == 0 {
		goto i
	}
	if r <= i {
		goto j
	}
	if c == g {
		goto a
	}
	C = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(c+C)))
	*(*int32)(unsafe.Add(b, uint32(l5+C))) = b2
	ab = C + 4
	if c+ab != g {
		C = ab
		goto k
	}
	H = c
	I = g - 4
	J = l5 + ab
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != H {
		goto m
	}
	as = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = as - 4
	bg = J + bf
	b5 = *(*int32)(unsafe.Add(b, uint32(bg)))
	*(*int32)(unsafe.Add(b, uint32(as+I))) = b5
	if bg != l5 {
		as = bf
		goto n
	}
a:
	m.StepsLeft = a
	return
o:
	bh = 0 - k
	if bh < i {
		goto p
	}
	if k == -1 {
		goto q
	}
	bu = 2
	bv = base.I32_div_s(bh, bu)
	bw = f + bv<<(uint(bu)%32) + j
	if c == g {
		goto r
	}
	bx = *(*int32)(unsafe.Add(b, uint32(bw)))
	aB = (g - c) >> 2
	aC = c
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(uint32(aB) >> 1)
	by = aC + aD<<2
	bz = *(*int32)(unsafe.Add(b, uint32(by)))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(bz))))
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(bx))))
	if base.B2i32(aE == 0)|base.B2i32(aE != bA) != 0 {
		v = aE
		w = bA
		goto c
	}
	bB = 1
	aF = bz + bB
	aG = bx + bB
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if O == 0 {
		v = O
		w = aH
		goto c
	}
	bC = 1
	if O == aH {
		aF = aF + bC
		aG = aG + bC
		goto t
	}
	v = O
	w = aH
c:
	b7 = base.B2i32(v-w < 0)
	if v-w < 0 {
		goto u
	}
	P = aC
v:
	if v-w < 0 {
		goto w
	}
	aI = aD
x:
	if aI != 0 {
		aB = aI
		aC = P
		goto s
	}
	bD = P
	bE = P
	bF = c
y:
	e = bE
	d = bw
	x = (bD - bF) >> 2
	y = bv
z:
	if c == d {
		h = e
		goto b
	}
	if c == e {
		h = d
		goto b
	}
	bG = d + 4
	if c == bG {
		goto A
	}
	if e == c+4 {
		goto B
	}
	aM = c - d
	bK = 2
	Q = aM >> (uint(bK) % 32)
	bL = e - c
	bM = bL >> (uint(bK) % 32)
	if bM == Q {
		goto C
	}
	aP = bM
	aQ = Q
	S = aP
	bO = aQ
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bP = base.I32_rem_s(bO, S)
	if bP != 0 {
		aP = bP
		aQ = S
		S = aP
		bO = aQ
		goto D
	}
	bQ = d + S<<2
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = bQ - 4
	cc = *(*int32)(unsafe.Add(b, uint32(p)))
	aR = p + aM
	aS = p
	q = aR
	bR = aS
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cd = *(*int32)(unsafe.Add(b, uint32(q)))
	*(*int32)(unsafe.Add(b, uint32(bR))) = cd
	bS = 2
	bT = (e - q) >> (uint(bS) % 32)
	if Q < bT {
		goto G
	}
	aT = d + (Q-bT)<<(uint(bS)%32)
H:
	if aT != p {
		aR = aT
		aS = q
		q = aR
		bR = aS
		goto F
	}
	*(*int32)(unsafe.Add(b, uint32(q))) = cc
	if p != d {
		bQ = p
		goto E
	}
	h = d + bL
b:
	bU = i - x
	bV = 0 - (y + k)
	bW = x + y
	if bW < i-bW-k {
		goto I
	}
	m.StepsLeft = a - 1
	Fn2221(m, h, e, g, bV, bU, l5, l6)
	b = m.M
	a = m.StepsLeft
	bX = d
	bY = h
	bZ = y
	aU = x
	b0 = l
J:
	if aU != 0 {
		f = b0
		c = bX
		g = bY
		r = bZ
		i = aU
		goto h
	}
	goto a
i:
	if r == 0 {
		goto a
	}
	aV = 0
	T = *(*int32)(unsafe.Add(b, uint32(c)))
	j = aV
	k = aV - r
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = f + j
	U = *(*int32)(unsafe.Add(b, uint32(l)))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if base.B2i32(V == 0)|base.B2i32(V != aW) != 0 {
		Z = V
		aa = aW
		goto d
	}
	aX = 1
	W = T + aX
	X = U + aX
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if z == 0 {
		Z = z
		aa = Y
		goto d
	}
	aY = 1
	if z == Y {
		W = W + aY
		X = X + aY
		goto L
	}
	Z = z
	aa = Y
d:
	if Z-aa < 0 {
		goto o
	}
	aZ = k + 1
	if aZ != 0 {
		j = j + 4
		k = aZ
		goto K
	}
	goto a
M:
	D = f
	E = c
	s = l5
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E != g {
		goto O
	}
	a6 = l5 - s + B
	if a6 == 0 {
		goto a
	}
	base.MemoryCopy(m, D, s, a6)
	m.StepsLeft = a
	return
j:
	if f == c {
		goto a
	}
	A = 0
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(f+A)))
	*(*int32)(unsafe.Add(b, uint32(l5+A))) = b1
	B = A + 4
	if f+B != c {
		A = B
		goto P
	}
	goto M
O:
	ac = *(*int32)(unsafe.Add(b, uint32(E)))
	ad = *(*int32)(unsafe.Add(b, uint32(s)))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if base.B2i32(ae == 0)|base.B2i32(ae != a0) != 0 {
		ai = ae
		aj = a0
		goto e
	}
	a1 = 1
	af = ac + a1
	ag = ad + a1
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if F == 0 {
		ai = F
		aj = ah
		goto e
	}
	a2 = 1
	if F == ah {
		af = af + a2
		ag = ag + a2
		goto Q
	}
	ai = F
	aj = ah
e:
	G = ai - aj
	b3 = base.B2i32(G < 0)
	if G < 0 {
		goto R
	}
	a3 = ad
S:
	*(*int32)(unsafe.Add(b, uint32(D))) = a3
	ak = 4
	if G < 0 {
		goto T
	}
	a4 = ak
U:
	a5 = s + a4
	if a5 != l5+B {
		D = D + ak
		E = E + int32(uint32(G)>>29)&ak
		s = a5
		goto N
	}
	goto a
R:
	a3 = ac
	goto S
T:
	a4 = 0
	goto U
m:
	a7 = 4
	a8 = H - a7
	al = *(*int32)(unsafe.Add(b, uint32(a8)))
	a9 = J - a7
	am = *(*int32)(unsafe.Add(b, uint32(a9)))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if base.B2i32(an == 0)|base.B2i32(an != ba) != 0 {
		n = an
		o = ba
		goto f
	}
	bb = 1
	ao = am + bb
	ap = al + bb
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if K == 0 {
		n = K
		o = aq
		goto f
	}
	bc = 1
	if K == aq {
		ao = ao + bc
		ap = ap + bc
		goto V
	}
	n = K
	o = aq
f:
	b4 = base.B2i32(n-o < 0)
	if n-o < 0 {
		goto W
	}
	bd = am
X:
	*(*int32)(unsafe.Add(b, uint32(I))) = bd
	if n-o < 0 {
		goto Y
	}
	be = H
Z:
	if n-o < 0 {
		goto aa
	}
	ar = a9
ab:
	if l5 != ar {
		H = be
		I = I - 4
		J = ar
		goto l
	}
	goto a
W:
	bd = al
	goto X
Y:
	be = a8
	goto Z
aa:
	ar = J
	goto ab
p:
	bi = 2
	bj = base.I32_div_s(i, bi)
	bk = c + bj<<(uint(bi)%32)
	if c == l {
		goto ac
	}
	bl = *(*int32)(unsafe.Add(b, uint32(bk)))
	at = (c - f - j) >> 2
	au = l
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = int32(uint32(at) >> 1)
	bm = au + av<<2
	bn = *(*int32)(unsafe.Add(b, uint32(bm)))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(bl))))
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(bn))))
	if base.B2i32(aw == 0)|base.B2i32(aw != bo) != 0 {
		t = aw
		u = bo
		goto g
	}
	bp = 1
	ax = bl + bp
	ay = bn + bp
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if L == 0 {
		t = L
		u = az
		goto g
	}
	bq = 1
	if L == az {
		ax = ax + bq
		ay = ay + bq
		goto ae
	}
	t = L
	u = az
g:
	b6 = base.B2i32(t-u < 0)
	if t-u < 0 {
		goto af
	}
	N = bm + 4
ag:
	if t-u < 0 {
		goto ah
	}
	aA = at + (av ^ -1)
ai:
	if aA != 0 {
		at = aA
		au = N
		goto ad
	}
	br = f + j
	bs = N
	bt = N
aj:
	e = bk
	d = bt
	x = bj
	y = (bs - br) >> 2
	goto z
ac:
	br = c
	bs = c
	bt = l
	goto aj
af:
	N = au
	goto ag
ah:
	aA = av
	goto ai
q:
	*(*int32)(unsafe.Add(b, uint32(f+j))) = T
	*(*int32)(unsafe.Add(b, uint32(c))) = U
	m.StepsLeft = a
	return
r:
	bD = g
	bE = c
	bF = g
	goto y
u:
	P = by + 4
	goto v
w:
	aI = aB + (aD ^ -1)
	goto x
A:
	b8 = *(*int32)(unsafe.Add(b, uint32(d)))
	aJ = e - c
	if aJ != 0 {
		goto ak
	}
al:
	bH = aJ + d
	*(*int32)(unsafe.Add(b, uint32(bH))) = b8
	h = bH
	goto b
ak:
	base.MemoryCopy(m, d, bG, aJ)
	goto al
B:
	aK = e - 4
	aL = aK - d
	bI = e - aL
	b9 = *(*int32)(unsafe.Add(b, uint32(aK)))
	bJ = 0
	if base.B2i32(aL == bJ)|base.B2i32(aK == d) == bJ {
		goto am
	}
an:
	*(*int32)(unsafe.Add(b, uint32(d))) = b9
	h = bI
	goto b
am:
	base.MemoryCopy(m, bI, d, aL)
	goto an
C:
	R = 0
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aN = R + d
	ca = *(*int32)(unsafe.Add(b, uint32(aN)))
	aO = c + R
	cb = *(*int32)(unsafe.Add(b, uint32(aO)))
	*(*int32)(unsafe.Add(b, uint32(aN))) = cb
	*(*int32)(unsafe.Add(b, uint32(aO))) = ca
	if c == aN+4 {
		goto ap
	}
	bN = 4
	if aO+bN != e {
		R = R + bN
		goto ao
	}
	h = c
	goto b
ap:
	h = c
	goto b
G:
	aT = q + aM
	goto H
I:
	m.StepsLeft = a - 1
	Fn2221(m, l, d, h, y, x, l5, l6)
	b = m.M
	a = m.StepsLeft
	bX = e
	bY = g
	bZ = bV
	aU = bU
	b0 = h
	goto J
}
func Fn2396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, aj, b, ak, v, e, w, h, x, al, am, an, ao, y, ap, z int32
	var i, aq, A, ar, as, f, B, at, au, av, aw, ax, ay, az, aA, C int32
	var n, aB, aC, D, aD, E, o, aE, aF, F, aG, aH, g, G, p, aI int32
	var aJ, q, aK, aL, aM, H, aN, aO, r, aP, aQ, I, aR, aS, aT, aU int32
	var aV, aW, J, aX, K, L, s, aY, aZ, a0, N, a1, a2, a3, a4, a5 int32
	var a6, O, P, a7, a8, a9, Q, R, S, ba, T, U, bb, bc, V, W int32
	var X, bd, d, be, Y, bf, bg, j, bh, Z, bi, bj, t, bk, bl, aa int32
	var bm, ab, ac, bn, bo, ad, bp, bq, br, bs, bt, bu, bv, ae, k, bw int32
	var bx, af, by, bz, ag int32
	var bA, bB, ah, ai, bC, u, bD, bE, bF int64
	l = 0
	aj = m.G0
	b = aj - 112
	m.G0 = b
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bA != -506806140923 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = b + 100
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	e = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	w = b + 108
	h = l2 + 16
	x = *(*int32)(unsafe.Add(a, uint32(h+l1<<3)))
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x != al {
		goto d
	}
e:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	ap = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	z = b + 32
	m.StepsLeft = c - 1
	i = Fn6851(m, l0, 25394816, w, z)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	if i == y {
		k = l
		goto b
	}
	if l1 != 0 {
		goto f
	}
	A = 8637704
g:
	bB = *(*int64)(unsafe.Add(a, uint32(A)))
	if bB&-17179869184 != -532575944704 {
		goto h
	}
	ae = i
i:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(ae) | -498216206336
	k = 1
b:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	af = k
j:
	by = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	ag = af
k:
	m.G0 = b + 112
	m.StepsLeft = c
	return ag
l:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8424963
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b, 1)
	a = m.M
	c = m.StepsLeft
	ag = l
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	m.StepsLeft = c - 1
	am = Fn6852(m, l0, b+40, 60, w)
	a = m.M
	c = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	if am == 0 {
		af = l
		goto j
	}
	goto e
f:
	A = h
	goto g
h:
	if l1 == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	f = *(*int32)(unsafe.Add(a, uint32(as)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	at = *(*int32)(unsafe.Add(a, uint32(B)+72))
	au = *(*int32)(unsafe.Add(a, uint32(at+56)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+484))
	if f != av {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(B)+1136))
	if aw != 0 {
		goto m
	}
n:
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	if ai&-4294967296 != -498216206336 {
		goto a
	}
	g = base.I32_wrap_i64(ai)
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(G)))
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if aI != 25358736 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	q = aJ - 16
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aK != aL {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aM&128 != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(H)+968))
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(H)+72))
	r = *(*int32)(unsafe.Add(a, uint32(aO+56)))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+872))
	if G != aP {
		goto o
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 52
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = *(*int32)(unsafe.Add(a, uint32(aX-12)))
	if K != 0 {
		goto q
	}
	O = J
	P = e
r:
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
s:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ae = bv
	goto i
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = 52
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + Q
	u = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25362028
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	S = 56
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 80
	bD = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	T = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + T
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE | -498216206336
	U = l0 + Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	V = bc + 2020
	W = 24
	X = 32
	bd = m.G0
	d = bd - X
	m.G0 = d
	be = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = be
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bf = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+S)))
	j = *(*int32)(unsafe.Add(a, uint32(bg)+844))
	bh = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = c - 1
	Fn6985(m, d+W, j, l0, bh)
	a = m.M
	c = m.StepsLeft
	Z = d + T
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if bi != 0 {
		goto t
	}
	ac = 0
	m.StepsLeft = c - 1
	bn = Fn6640(m, l0, Y+72, V, Z)
	a = m.M
	c = m.StepsLeft
	if bn == ac {
		ad = ac
		goto u
	}
v:
	m.StepsLeft = c - 1
	bo = Fn5157(m, l0, Z, b+W, b+X, b - -64, 0)
	a = m.M
	c = m.StepsLeft
	ad = bo
u:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	m.G0 = d + 32
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	if ad == 0 {
		k = R
		goto b
	}
	goto s
m:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[4])))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	m.StepsLeft = c - 1
	Fn6985(m, z, f, l0, az)
	a = m.M
	c = m.StepsLeft
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if aA == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if C&24 != 0 {
		goto a
	}
	n = int32(uint32(C) >> 8)
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	D = int32(uint32(aC)>>6) & 31
	if uint32(n) < uint32(D) {
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = aD + (n-D)<<3
x:
	ah = *(*int64)(unsafe.Add(a, uint32(E)))
	if ah&-4294967296 != -498216206336 {
		goto a
	}
	o = base.I32_wrap_i64(ah)
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	F = *(*int32)(unsafe.Add(a, uint32(aF)))
	if base.B2i32(F != 25515568)&base.B2i32(F != 25515592) != 0 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if aG&96 != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o+24)))
	if aH != 1315 {
		goto a
	}
	goto n
w:
	E = f + n<<3 + 16
	goto x
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if aQ == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+36))
	if I == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aR != I {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[25])))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = c - 1
	Fn6986(m, b+32, g, aU|4)
	a = m.M
	c = m.StepsLeft
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if aV != 0 {
		goto a
	}
	goto p
q:
	L = K
	s = 0
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	bC = *(*int64)(unsafe.Add(a, uint32(aZ+s)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bC
	m.StepsLeft = c - 1
	a0 = Fn2389(m, l0, b+96, b+40)
	a = m.M
	c = m.StepsLeft
	if a0 == 0 {
		goto z
	}
	N = L - 1
	if N != 0 {
		L = N
		s = s + 8
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = a6
	P = a5
	goto r
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	k = 0
	goto b
t:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	t = int32(uint32(bj) >> 8)
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	aa = int32(uint32(bl)>>6) & 31
	if uint32(t) < uint32(aa) {
		goto A
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ab = bm + (t-aa)<<3
B:
	bF = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bF
	goto v
A:
	ab = j + t<<3 + 16
	goto B
}
func Fn2503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bz, B, ak, x, i, bA, bB, bC, bD, al, am, bE, an, ao, H int32
	var j, bF, bG, I, bH, bI, bJ, ap, aq, bK, J, bL, bM, bN, ar, C int32
	var bO, as, K, at, L, au, N, av, bP, aw, ax, ay, az, d, bQ, l int32
	var bR, bS, bT, bU, bV, bW, bX, aA, bY, bZ, b0, b1, b2, O, b3, b4 int32
	var t, y, e, b5, b6, b7, b8, aB, aC, b9, aD, aE, P, k, ca, cb int32
	var Q, cc, cd, ce, aF, aG, cf, R, cg, ch, ci, aH, D, cj, aI, S int32
	var aJ, T, aK, U, aL, ck, aM, aN, aO, aP, f, cl, n, cm, cn, co int32
	var cp, cq, cr, cs, aQ, ct, cu, cv, cw, cx, V, cy, cz, E, cA, aR int32
	var aS, cB, cC, cD, cE, cF, cG, W, F, o, cH, cI, cJ, cK, aT, aU int32
	var cL, aV, aW, X, c, aX, aY, g, h, aZ, p, Y, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, Z, aa, a8, a9, ba, cM, bb, bc, bd, z, q, be int32
	var bf, bg, bh, ab, bi, ac, bj, ad, bk, bl, bm, ae, bn, bo, bp, af int32
	var bq, ag, ah, br, cN, bs, ai, cO, bt, cP, cQ, u, G, cR, aj, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, s, A, c1, c2, bu, c3, c4, c5 int32
	var bv, c6, c7, c8, c9, da, db, dc, bw, dd, de, v int32
	var bx, by, r, df int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bA, bB, bC, bO, bY, b3, b5, b6, b7, cj, ct, cy, cH, cI, cJ, de
	w = 2
	if 1073741824 < uint32(l1) {
		v = w
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 == 0 {
		goto p
	}
	by = base.I64_extend_i32_u(l1) * 12
	if base.I32_wrap_i64(int64(uint64(by)>>32)) != 0 {
		v = w
		goto b
	}
	t = base.I32_wrap_i64(by)
	m.StepsLeft = b - 1
	y = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y != 0 {
		goto q
	}
	E = 0
	cA = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cA+172)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	cB = *(*int32)(unsafe.Add(a, uint32(aS)+68))
	if aR != cB {
		W = E
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+968))
	if cD != 0 {
		W = E
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, aS+832)
	a = m.M
	b = m.StepsLeft
	switch E {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return v
a:
	if l1 == 0 {
		goto j
	}
	aX = l1 & 7
	aY = c + l1<<2
	if uint32(l1) < 8 {
		goto u
	}
	g = aY
	h = c
	aZ = l1 & 2147483640
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	r = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(h+4))) = p
	Y = 8
	*(*int64)(unsafe.Add(a, uint32(g+Y))) = r
	*(*int32)(unsafe.Add(a, uint32(h+Y))) = p
	a0 = 16
	*(*int64)(unsafe.Add(a, uint32(g+a0))) = r
	*(*int32)(unsafe.Add(a, uint32(h+12))) = p
	a1 = 24
	*(*int64)(unsafe.Add(a, uint32(g+a1))) = r
	*(*int32)(unsafe.Add(a, uint32(h+a0))) = p
	a2 = 32
	*(*int64)(unsafe.Add(a, uint32(g+a2))) = r
	*(*int32)(unsafe.Add(a, uint32(h+20))) = p
	*(*int64)(unsafe.Add(a, uint32(g+40))) = r
	*(*int32)(unsafe.Add(a, uint32(h+a1))) = p
	*(*int64)(unsafe.Add(a, uint32(g+48))) = r
	*(*int32)(unsafe.Add(a, uint32(h+28))) = p
	*(*int64)(unsafe.Add(a, uint32(g+56))) = r
	a3 = h + a2
	a4 = g - -64
	a5 = aZ - Y
	if a5 != 0 {
		g = a4
		h = a3
		aZ = a5
		goto v
	}
	if aX == 0 {
		goto j
	}
	a6 = a4
	a7 = a3
w:
	Z = a6
	aa = a7
	a8 = aX
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	*(*int64)(unsafe.Add(a, uint32(Z))) = 0
	a9 = a8 - 1
	if a9 != 0 {
		Z = Z + 8
		aa = aa + 4
		a8 = a9
		goto x
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	if uint32(l1) < 2 {
		goto y
	}
	ba = base.I32_clz(l1 - 1)
z:
	df = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(ba) | df&-256 + 256
	if B != 0 {
		goto A
	}
B:
	v = 1
	goto b
p:
	bx = base.I64_extend_i32_u(l1) * 12
	if base.I32_wrap_i64(int64(uint64(bx)>>32)) != 0 {
		v = w
		goto b
	}
	ak = base.I32_wrap_i64(bx)
	m.StepsLeft = b - 1
	x = Fn1061(m, ak)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		v = w
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = 48
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bC = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(ak)))
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	al = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(bD) < uint32(al) {
		c = x
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	bE = *(*int32)(unsafe.Add(a, uint32(am)+968))
	if bE != 0 {
		c = x
		goto a
	}
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if ao == -1 {
		goto C
	}
	H = ao
D:
	if uint32(an) < uint32(H) {
		c = x
		goto a
	}
	j = am + 832
	bF = 5
	bG = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bG+172)))
	bH = *(*int32)(unsafe.Add(a, uint32(I)+112))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+968))
	if bI != 0 {
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	ap = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+2349)) = uint16(ap)
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2348)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(j)+2351)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(j)+2340)) = base.I64_extend_i32_u(an) | base.I64_extend_i32_u(H)<<32
	if bJ == aq {
		goto E
	}
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2316)) = uint8(b0)
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if b1 != 99 {
		goto f
	}
F:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+3196)), uint32(bF))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	O = *(*int32)(unsafe.Add(a, uint32(b2)+68))
	b3 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(O)+1260)), base.Ui32(int32(2))))
	b4 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(O)+1276)), uint32(b4))
	m.StepsLeft = b - 1
	Fn7353(m, O)
	a = m.M
	b = m.StepsLeft
f:
	c = x
	goto a
C:
	H = al
	goto D
E:
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	J = *(*int32)(unsafe.Add(a, uint32(bK)+68))
	if J != I {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(I)+112))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+968))
	if bM&-2 == 2 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(J)+112))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(bN)+3668)) = uint8(ar)
	C = *(*int32)(unsafe.Add(a, uint32(J)+112))
	bO = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(C)+4020)), base.Ui32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(C)+944))
	if as == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(C)+940))
	at = as << 2
	L = at - 4
	au = 28
	if L&au != au {
		goto G
	}
	az = K
H:
	if uint32(L) < 28 {
		goto l
	}
	d = az
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ)+2316)) = uint8(l)
	bR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*uint8)(unsafe.Add(a, uint32(bR)+2316)) = uint8(l)
	bS = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*uint8)(unsafe.Add(a, uint32(bS)+2316)) = uint8(l)
	bT = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*uint8)(unsafe.Add(a, uint32(bT)+2316)) = uint8(l)
	bU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*uint8)(unsafe.Add(a, uint32(bU)+2316)) = uint8(l)
	bV = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*uint8)(unsafe.Add(a, uint32(bV)+2316)) = uint8(l)
	bW = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*uint8)(unsafe.Add(a, uint32(bW)+2316)) = uint8(l)
	bX = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*uint8)(unsafe.Add(a, uint32(bX)+2316)) = uint8(l)
	aA = d + 32
	if aA != K+at {
		d = aA
		goto I
	}
l:
	bY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(C)+4020)), base.Ui32(int32(1))))
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if bZ == 99 {
		goto F
	}
	goto f
k:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
G:
	N = K
	av = 0 - (int32(uint32(L)>>2)+1)&7
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(bP)+2316)) = uint8(aw)
	ax = N + 4
	ay = av + aw
	if ay != 0 {
		N = ax
		av = ay
		goto J
	}
	az = ax
	goto H
q:
	b5 = 48
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	b7 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e)+48)), base.Ui32(t)))
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if uint32(b8) < uint32(aB) {
		c = y
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aC)+968))
	if b9 != 0 {
		c = y
		goto a
	}
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if aE == -1 {
		goto K
	}
	P = aE
L:
	if uint32(aD) < uint32(P) {
		c = y
		goto a
	}
	k = aC + 832
	ca = 5
	cb = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cb+172)))
	cc = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+968))
	if cd != 0 {
		goto g
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aF = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+2349)) = uint16(aF)
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2348)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(k)+2351)) = uint8(aF)
	*(*int64)(unsafe.Add(a, uint32(k)+2340)) = base.I64_extend_i32_u(aD) | base.I64_extend_i32_u(P)<<32
	if ce == aG {
		goto M
	}
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2316)) = uint8(cv)
	cw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+3196))))
	if cw != 99 {
		goto g
	}
N:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+3196)), uint32(ca))
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(cx)+68))
	cy = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(V)+1260)), base.Ui32(int32(2))))
	cz = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(V)+1276)), uint32(cz))
	m.StepsLeft = b - 1
	Fn7353(m, V)
	a = m.M
	b = m.StepsLeft
g:
	c = y
	goto a
K:
	P = aB
	goto L
M:
	cf = *(*int32)(unsafe.Add(a, uint32(k)))
	R = *(*int32)(unsafe.Add(a, uint32(cf)+68))
	if R != Q {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+968))
	if ch&-2 == 2 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)+112))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(ci)+3668)) = uint8(aH)
	D = *(*int32)(unsafe.Add(a, uint32(R)+112))
	cj = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(D)+4020)), base.Ui32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(D)+944))
	if aI == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(D)+940))
	aJ = aI << 2
	T = aJ - 4
	aK = 28
	if T&aK != aK {
		goto O
	}
	aP = S
P:
	if uint32(T) < 28 {
		goto n
	}
	f = aP
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(cl)+2316)) = uint8(n)
	cm = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*uint8)(unsafe.Add(a, uint32(cm)+2316)) = uint8(n)
	cn = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*uint8)(unsafe.Add(a, uint32(cn)+2316)) = uint8(n)
	co = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*uint8)(unsafe.Add(a, uint32(co)+2316)) = uint8(n)
	cp = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*uint8)(unsafe.Add(a, uint32(cp)+2316)) = uint8(n)
	cq = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*uint8)(unsafe.Add(a, uint32(cq)+2316)) = uint8(n)
	cr = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*uint8)(unsafe.Add(a, uint32(cr)+2316)) = uint8(n)
	cs = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*uint8)(unsafe.Add(a, uint32(cs)+2316)) = uint8(n)
	aQ = f + 32
	if aQ != S+aJ {
		f = aQ
		goto Q
	}
n:
	ct = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(D)+4020)), base.Ui32(int32(1))))
	cu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+3196))))
	if cu == 99 {
		goto N
	}
	goto g
m:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
O:
	U = S
	aL = 0 - (int32(uint32(T)>>2)+1)&7
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(U)))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(ck)+2316)) = uint8(aM)
	aN = U + 4
	aO = aL + aM
	if aO != 0 {
		U = aN
		aL = aO
		goto R
	}
	aP = aN
	goto P
h:
	if F == 0 {
		v = w
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	cH = 48
	cI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+48))))
	cJ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+48)), base.Ui32(t)))
	cK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+48))))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if uint32(cK) < uint32(aT) {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	cL = *(*int32)(unsafe.Add(a, uint32(aU)+968))
	if cL != 0 {
		goto i
	}
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+48))))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if aW == -1 {
		goto S
	}
	X = aW
T:
	if uint32(aV) < uint32(X) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3485(m, aU+832, o, 5, aV, X)
	a = m.M
	b = m.StepsLeft
i:
	c = F
	goto a
e:
	F = W
	goto h
r:
	m.StepsLeft = b - 1
	cG = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	W = cG
	goto e
t:
	m.StepsLeft = b - 1
	cF = Fn1064(m, E, t)
	a = m.M
	b = m.StepsLeft
	F = cF
	goto h
s:
	m.StepsLeft = b - 1
	cE = Fn1063(m, t, 1)
	a = m.M
	b = m.StepsLeft
	F = cE
	goto h
S:
	X = aT
	goto T
u:
	a6 = aY
	a7 = c
	goto w
y:
	ba = 32
	goto z
A:
	cM = m.G1
	bb = cM + 172
	bc = 32 - bz
	bd = int32(1) << (uint(bc) % 32)
	z = B
	q = B + bd<<2
	be = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bf) < 2 {
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bh = 32 - bg
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = bf & -2
	ac = int32(uint32(bi) >> (uint(bg) % 32))
	bj = 2
	ad = ab + ac<<(uint(bj)%32)
	bk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(bk) < uint32(bj) {
		goto V
	}
	bm = -1
	ae = 1
	bn = ad
	bo = ac
	bp = bk
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp | af
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = (ae + bo) & int32(int64(bm<<(uint(bh)%32))^int64(bm))
	ah = bq + ag<<2
	br = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(af) < uint32(br) {
		ae = ae + af
		bn = ah
		bo = ag
		bp = br
		goto W
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bs = ah
	ai = bq + int32(1)<<(uint(32-cN)%32)<<2 + ag<<3
X:
	*(*int32)(unsafe.Add(a, uint32(bs))) = bi
	cO = *(*int32)(unsafe.Add(a, uint32(q)))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	*(*int32)(unsafe.Add(a, uint32(ai))) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(cQ) < 2 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if u == 0 {
		goto d
	}
	G = u & -1048576
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	if cR != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G)+32))
	cS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)+8))))
	if cS == 0 {
		goto d
	}
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(u)>>6)&16380-192)))))
	if int32(uint32(cT)>>(uint(int32(uint32(u)>>3))%32))&1 != 0 {
		goto d
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	if cU == 1 {
		goto Y
	}
Z:
	cY = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ<<2)+uint32(_consts[10])))
	m.StepsLeft = b - 1
	Fn3508(m, cY, u, c0)
	a = m.M
	b = m.StepsLeft
d:
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if s == 0 {
		goto c
	}
	A = s & -1048576
	c1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if c1 == 0 {
		goto aa
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(s-8)))
	bu = c2 & -4
ab:
	c3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	c4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c3)+8))))
	if c4 == 0 {
		goto c
	}
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(c5)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(A)+32))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+16)))
	if c6 == 1 {
		goto ac
	}
o:
	da = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(db<<2)+uint32(_consts[10])))
	m.StepsLeft = b - 1
	Fn3508(m, da, s, dc)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	bw = be + 1
	if bw != bd {
		z = z + 4
		q = q + 8
		be = bw
		goto U
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	de = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dd)+48)), base.Ui32(int32(12)<<(uint(bc)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto B
V:
	if ab != 0 {
		goto ad
	}
	bl = 0
ae:
	bs = ad
	ai = ab + bl<<2 + ac<<3
	goto X
ad:
	bl = int32(1) << (uint(bh) % 32)
	goto ae
Y:
	cV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+68))
	cX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cW != cX {
		goto d
	}
	goto Z
aa:
	bu = A + 32
	goto ab
ac:
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+68))
	c9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if c8 != c9 {
		goto c
	}
	goto o
	goto o
}
func Fn2685(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, c, v, N, O, P, Q, aw, ax, R, S, ay, T, az, w, U int32
	var V, W, X, Y, aA, Z, aB, aC, aa, aD, aE, ab, aF, aG, aH, aI int32
	var ac, x, aJ, aK, ad, aL, aM, ae, y, aN, af, z, aO, aP, e, ag int32
	var ah, ai, g, aj, aQ, aR, aS, A, aT, B, aU, aV, aW, aX, aY, k int32
	var aZ, a0, a1, a2, a3, l, a4, ak, n, a5, C, i, D, o, a6, a7 int32
	var p, E, F, G, a8, a9, H, ba, bb, d, bc, bd, be, bf, al, am int32
	var an, ao, ap, aq, bg, bh, bi, q, r, bj, bk, s, I, J, K, bl int32
	var bm, L, bn, bo, f, bp, bq, br, bs, h, ar, t, bt, bu, bv, as int32
	var u, bw, bx, by, bz, bA, bB, bC, bD, j int32
	var at, au, bE int64
	av = m.G0
	c = av - 96
	m.G0 = c
	v = l0 + 948
	N = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if N != 0 {
		goto k
	}
	Q = 0
	m.StepsLeft = b - 1
	aw = Fn3324(m, v, c+87, 1)
	a = m.M
	b = m.StepsLeft
	if aw == Q {
		j = Q
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	R = 1
	S = ax + R
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = S
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	T = (ay - R) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = T
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	w = S
	U = az
	V = T
l:
	if U&255 == 29 {
		goto m
	}
	m.StepsLeft = b - 1
	bD = Fn2680(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	j = bD
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return j
k:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(O+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+87)) = uint8(P)
	w = N
	U = P
	V = O
	goto l
m:
	if w != 0 {
		goto n
	}
	Y = c + 40
	m.StepsLeft = b - 1
	aA = Fn3324(m, v, Y, 1)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto c
	}
	Z = Y
o:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aB == 29 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aC + aa
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aD - aa) & 3
c:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	if aF&1 == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8440814
	m.StepsLeft = b - 1
	Fn11114(m, l0, 220, c, 1)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto b
n:
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = w - W
	X = (V + W) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = X
	Z = l0 + X<<5 + 624
	goto o
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aH != 0 {
		goto s
	}
	x = 0
	m.StepsLeft = b - 1
	aJ = Fn3324(m, v, c+86, x)
	a = m.M
	b = m.StepsLeft
	if aJ == x {
		j = x
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aK + ad
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aL - ad) & 3
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+86)))
	ae = aM
t:
	if ae&255 == 101 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = y + 16
	aN = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aN
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(af)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = c + 40
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(aP)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	ai = ah + af
	*(*int32)(unsafe.Add(a, uint32(ag)+36)) = ai
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z + 20
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai == g {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if A == 0 {
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+140))
	l = *(*int32)(unsafe.Add(a, uint32(a3+A<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = A - 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+392)))
	if a4 == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ak == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
d:
	base.MemoryFill(m, l, int32(0), int32(393))
	n = l
e:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = n
	if n == 0 {
		h = g
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	at = *(*int64)(unsafe.Add(a, uint32(l0+a5<<5+628)))
	C = 0
	m.StepsLeft = b - 1
	i = Fn2660(m, l0, base.I32_wrap_i64(at), l1, C, C)
	a = m.M
	b = m.StepsLeft
	if i == C {
		h = g
		goto a
	}
	D = l0 + 920
	o = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if uint32(a6) <= 31 {
		goto x
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+4))
	F = (0-E)&7 + E
	G = F + 32
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if base.B2i32(uint32(a8) < uint32(G))|base.B2i32(uint32(G) < uint32(E)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = G
	if F != 0 {
		d = F
		goto g
	}
f:
	m.StepsLeft = b - 1
	a9 = Fn2611(m, o, 32)
	a = m.M
	b = m.StepsLeft
	H = a9
y:
	if H != 0 {
		d = H
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(ba)+73)) = uint8(bb)
	h = g
a:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ar != 0 {
		goto z
	}
A:
	as = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if as != 0 {
		goto B
	}
C:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	j = h
	goto b
p:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+33)))
	if aG&64 == 0 {
		goto r
	}
	goto q
s:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(aI+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+86)) = uint8(ac)
	ae = ac
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8440785
	m.StepsLeft = b - 1
	Fn11114(m, l0, 220, c+16, 1)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto b
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, aQ, 133, c+32, 2)
	a = m.M
	b = m.StepsLeft
	h = g
	goto a
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = aT + 1
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(aU) < uint32(B) {
		goto D
	}
E:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if uint32(aW) < uint32(B) {
		goto F
	}
G:
	m.StepsLeft = b - 1
	k = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		base.MemoryFill(m, k, int32(0), int32(400))
		aZ = *(*int32)(unsafe.Add(a, uint32(e)))
		a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(aZ+a0<<2))) = k
		a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = a1 + 1
		n = k
		goto e
	}
h:
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(aS)+73)) = uint8(a2)
	n = 0
	goto e
D:
	m.StepsLeft = b - 1
	aV = Fn2953(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto h
	}
	goto E
F:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+144))
	m.StepsLeft = b - 1
	aY = Fn2953(m, e+140, B-aX)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		goto h
	}
	goto G
g:
	bc = 1025
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bc)
	au = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 16
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	be = bd & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bf
	al = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if al == 1026 {
		goto H
	}
	ap = al
I:
	if ap == 1047 {
		goto J
	}
K:
	aq = c + 40
	m.StepsLeft = b - 1
	bg = Fn2617(m, l0, aq)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		h = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn2678(m, c+88, l0, aq)
	a = m.M
	b = m.StepsLeft
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if bh == 0 {
		h = g
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+88))
	q = 28
	r = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if uint32(bj) < uint32(q) {
		goto L
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)+4))
	J = (0-I)&7 + I
	K = J + q
	bl = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if base.B2i32(uint32(bl) < uint32(K))|base.B2i32(uint32(K) < uint32(I)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = K
	if J != 0 {
		f = J
		goto j
	}
i:
	m.StepsLeft = b - 1
	bm = Fn2611(m, r, q)
	a = m.M
	b = m.StepsLeft
	L = bm
M:
	if L != 0 {
		f = L
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(bn)+73)) = uint8(bo)
	f = 0
j:
	if f == 0 {
		h = g
		goto a
	}
	bp = 1077
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	br = bq & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(br)
	bE = *(*int64)(unsafe.Add(a, uint32(d)+4))
	bs = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = bE
	h = f
	goto a
x:
	m.StepsLeft = b - 1
	a7 = Fn2612(m, o, 32)
	a = m.M
	b = m.StepsLeft
	H = a7
	goto y
H:
	am = i
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if ao == 1026 {
		am = an
		goto N
	}
	ap = ao
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 1
	goto K
L:
	m.StepsLeft = b - 1
	bk = Fn2612(m, r, q)
	a = m.M
	b = m.StepsLeft
	L = bk
	goto M
z:
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+700))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+704))
	*(*int32)(unsafe.Add(a, uint32(bt+bu<<2))) = ar
	bv = *(*int32)(unsafe.Add(a, uint32(t)+704))
	*(*int32)(unsafe.Add(a, uint32(t)+704)) = bv + 1
	goto A
B:
	u = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+140))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+144))
	*(*int32)(unsafe.Add(a, uint32(bw+bx<<2))) = as
	by = *(*int32)(unsafe.Add(a, uint32(u)+144))
	*(*int32)(unsafe.Add(a, uint32(u)+144)) = by + 1
	goto C
}
func Fn2870(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, c, v, N, O, P, Q, aw, ax, R, S, ay, T, az, w, U int32
	var V, W, X, Y, aA, Z, aB, aC, aa, aD, aE, ab, aF, aG, aH, aI int32
	var ac, x, aJ, aK, ad, aL, aM, ae, y, aN, af, z, aO, aP, e, ag int32
	var ah, ai, g, aj, aQ, aR, aS, A, aT, B, aU, aV, aW, aX, aY, k int32
	var aZ, a0, a1, a2, a3, l, a4, ak, n, a5, C, i, D, o, a6, a7 int32
	var p, E, F, G, a8, a9, H, ba, bb, d, bc, bd, be, bf, al, am int32
	var an, ao, ap, aq, bg, bh, bi, q, r, bj, bk, s, I, J, K, bl int32
	var bm, L, bn, bo, f, bp, bq, br, bs, h, ar, t, bt, bu, bv, as int32
	var u, bw, bx, by, bz, bA, bB, bC, bD, j int32
	var at, au, bE int64
	av = m.G0
	c = av - 96
	m.G0 = c
	v = l0 + 948
	N = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if N != 0 {
		goto k
	}
	Q = 0
	m.StepsLeft = b - 1
	aw = Fn3351(m, v, c+87, 1)
	a = m.M
	b = m.StepsLeft
	if aw == Q {
		j = Q
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	R = 1
	S = ax + R
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = S
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	T = (ay - R) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = T
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	w = S
	U = az
	V = T
l:
	if U&255 == 29 {
		goto m
	}
	m.StepsLeft = b - 1
	bD = Fn2866(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	j = bD
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return j
k:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(O+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+87)) = uint8(P)
	w = N
	U = P
	V = O
	goto l
m:
	if w != 0 {
		goto n
	}
	Y = c + 40
	m.StepsLeft = b - 1
	aA = Fn3351(m, v, Y, 1)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto c
	}
	Z = Y
o:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aB == 29 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aC + aa
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aD - aa) & 3
c:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	if aF&1 == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8440814
	m.StepsLeft = b - 1
	Fn11114(m, l0, 220, c, 1)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto b
n:
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = w - W
	X = (V + W) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = X
	Z = l0 + X<<5 + 624
	goto o
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aH != 0 {
		goto s
	}
	x = 0
	m.StepsLeft = b - 1
	aJ = Fn3351(m, v, c+86, x)
	a = m.M
	b = m.StepsLeft
	if aJ == x {
		j = x
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aK + ad
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aL - ad) & 3
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+86)))
	ae = aM
t:
	if ae&255 == 101 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = y + 16
	aN = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aN
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(af)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = c + 40
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(aP)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	ai = ah + af
	*(*int32)(unsafe.Add(a, uint32(ag)+36)) = ai
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z + 20
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai == g {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if A == 0 {
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+140))
	l = *(*int32)(unsafe.Add(a, uint32(a3+A<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = A - 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+392)))
	if a4 == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ak == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
d:
	base.MemoryFill(m, l, int32(0), int32(393))
	n = l
e:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = n
	if n == 0 {
		h = g
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	at = *(*int64)(unsafe.Add(a, uint32(l0+a5<<5+628)))
	C = 0
	m.StepsLeft = b - 1
	i = Fn2848(m, l0, base.I32_wrap_i64(at), l1, C, C)
	a = m.M
	b = m.StepsLeft
	if i == C {
		h = g
		goto a
	}
	D = l0 + 920
	o = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if uint32(a6) <= 31 {
		goto x
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+4))
	F = (0-E)&7 + E
	G = F + 32
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if base.B2i32(uint32(a8) < uint32(G))|base.B2i32(uint32(G) < uint32(E)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = G
	if F != 0 {
		d = F
		goto g
	}
f:
	m.StepsLeft = b - 1
	a9 = Fn2611(m, o, 32)
	a = m.M
	b = m.StepsLeft
	H = a9
y:
	if H != 0 {
		d = H
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(ba)+73)) = uint8(bb)
	h = g
a:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ar != 0 {
		goto z
	}
A:
	as = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if as != 0 {
		goto B
	}
C:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	j = h
	goto b
p:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+33)))
	if aG&64 == 0 {
		goto r
	}
	goto q
s:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(aI+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+86)) = uint8(ac)
	ae = ac
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8440785
	m.StepsLeft = b - 1
	Fn11114(m, l0, 220, c+16, 1)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto b
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, aQ, 133, c+32, 2)
	a = m.M
	b = m.StepsLeft
	h = g
	goto a
w:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = aT + 1
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(aU) < uint32(B) {
		goto D
	}
E:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if uint32(aW) < uint32(B) {
		goto F
	}
G:
	m.StepsLeft = b - 1
	k = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		base.MemoryFill(m, k, int32(0), int32(400))
		aZ = *(*int32)(unsafe.Add(a, uint32(e)))
		a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(aZ+a0<<2))) = k
		a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = a1 + 1
		n = k
		goto e
	}
h:
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(aS)+73)) = uint8(a2)
	n = 0
	goto e
D:
	m.StepsLeft = b - 1
	aV = Fn2953(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto h
	}
	goto E
F:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+144))
	m.StepsLeft = b - 1
	aY = Fn2953(m, e+140, B-aX)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		goto h
	}
	goto G
g:
	bc = 1025
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bc)
	au = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 16
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	be = bd & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bf
	al = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if al == 1026 {
		goto H
	}
	ap = al
I:
	if ap == 1047 {
		goto J
	}
K:
	aq = c + 40
	m.StepsLeft = b - 1
	bg = Fn2617(m, l0, aq)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		h = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn2678(m, c+88, l0, aq)
	a = m.M
	b = m.StepsLeft
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if bh == 0 {
		h = g
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+88))
	q = 28
	r = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if uint32(bj) < uint32(q) {
		goto L
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)+4))
	J = (0-I)&7 + I
	K = J + q
	bl = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if base.B2i32(uint32(bl) < uint32(K))|base.B2i32(uint32(K) < uint32(I)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = K
	if J != 0 {
		f = J
		goto j
	}
i:
	m.StepsLeft = b - 1
	bm = Fn2611(m, r, q)
	a = m.M
	b = m.StepsLeft
	L = bm
M:
	if L != 0 {
		f = L
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(bn)+73)) = uint8(bo)
	f = 0
j:
	if f == 0 {
		h = g
		goto a
	}
	bp = 1077
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	br = bq & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(br)
	bE = *(*int64)(unsafe.Add(a, uint32(d)+4))
	bs = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = bE
	h = f
	goto a
x:
	m.StepsLeft = b - 1
	a7 = Fn2612(m, o, 32)
	a = m.M
	b = m.StepsLeft
	H = a7
	goto y
H:
	am = i
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if ao == 1026 {
		am = an
		goto N
	}
	ap = ao
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 1
	goto K
L:
	m.StepsLeft = b - 1
	bk = Fn2612(m, r, q)
	a = m.M
	b = m.StepsLeft
	L = bk
	goto M
z:
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+700))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+704))
	*(*int32)(unsafe.Add(a, uint32(bt+bu<<2))) = ar
	bv = *(*int32)(unsafe.Add(a, uint32(t)+704))
	*(*int32)(unsafe.Add(a, uint32(t)+704)) = bv + 1
	goto A
B:
	u = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+140))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+144))
	*(*int32)(unsafe.Add(a, uint32(bw+bx<<2))) = as
	by = *(*int32)(unsafe.Add(a, uint32(u)+144))
	*(*int32)(unsafe.Add(a, uint32(u)+144)) = by + 1
	goto C
}
func Fn3014(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, br, b, e, an, ao, ap, g, aq, i, ar, y, as, z, at, au int32
	var A, bs, bt, av, B, C, aw, D, ax, ay, az, bu, f, E, F, G int32
	var H, aA, aB, I, bv, aC, aD, J, j, aE, bw, aF, aG, k, K, bx int32
	var L, N, O, aH, by, aI, l, n, o, P, bz, aJ, Q, aK, bA, aL int32
	var aM, bB, bC, p, bD, aN, R, aO, aP, bE, aQ, aR, bF, bG, S, bH int32
	var bI, bJ, aS, T, bK, d, bL, U, V, bM, bN, aT, aU, aV, bO, aW int32
	var bP, aX, W, X, aY, Y, aZ, a0, bQ, a1, a2, bR, a3, q, a4, a5 int32
	var a6, a7, r, Z, a8, aa, ab, a9, ba, ac, bb, bc, bd, ad, be, ae int32
	var af, ag, bS, bf, bg, ah, bh, bT, bi, bj, bU, bV, bW, bk, bX, bY int32
	var bZ, b0, b1, b2, b3, s, b4, bl, b5, t, b6, b7, bm, ai, bn, b8 int32
	var b9, ca, cb, cc, bo, cd, bp, ce, aj, cf, ak, cg, h int32
	var bq, ch, ci, cj, al, am, ck, cl, u, v, cm, w, cn int64
	x = 0
	br = m.G0
	b = br - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+392)))
	if an != 0 {
		goto m
	}
	aD = e + 8
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if J != 0 {
		goto n
	}
o:
	k = aD + J<<4
	K = 0
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(K)
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if K != 0 {
		aJ = k
		Q = L
		goto f
	}
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN
	if l1&-268435456 == 268435456 {
		goto q
	}
	S = aN
r:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if S == bH {
		goto s
	}
	aS = S
t:
	T = aS + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = T
	if T == 0 {
		goto u
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	*(*int32)(unsafe.Add(a, uint32(bK+T<<2-4))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	if an == 0 {
		goto v
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+392)))
	if bZ == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	b0 = Fn3013(m, d, b+12, b+40, b+32)
	a = m.M
	c = m.StepsLeft
	if b0 != 0 {
		goto c
	}
h:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b1)+73)) = uint8(b2)
w:
	h = 0
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return h
a:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bn = ai + 5
	if bn < 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(ca-ai) <= 4 {
		goto y
	}
	bo = bn
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bo
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bp = cd + ai
	*(*int32)(unsafe.Add(a, uint32(bp)+1)) = bm
	ce = 12
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(ce)
	aj = 1
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ak = cf + aj
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ak
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ak) <= uint32(cg) {
		h = aj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ak
	h = aj
	goto b
f:
	if l1&-268435456 == 268435456 {
		goto A
	}
B:
	if Q != 0 {
		goto C
	}
	aM = aJ
D:
	bB = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	bm = bB
	goto i
d:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if n == P {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(bz) < 2 {
		goto g
	}
	aJ = 0
	Q = o
	goto f
e:
	N = base.I32_wrap_i64(int64(uint64(w) >> 32))
	O = base.I32_wrap_i64(w)
	if O == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1 < uint32(by) {
		goto F
	}
	aI = 0
G:
	l = N
	n = O
	o = aI
	goto d
m:
	ao = -2
	ap = l1 * -1640531527
	if uint32(ap) <= 1 {
		goto H
	}
	g = ap & ao
I:
	aq = 0
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i == aq {
		l = x
		n = x
		o = aq
		goto d
	}
	bq = *(*int64)(unsafe.Add(a, uint32(e)))
	ar = base.I32_wrap_i64(bq) & 255
	y = int32(uint32(g) >> (uint(ar) % 32))
	as = 2
	z = i + y<<(uint(as)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	at = 32 - ar
	au = i + int32(1)<<(uint(at)%32)<<(uint(as)%32) + y<<4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto J
	}
	if A&-2 != g {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(au)))
	if l1 != bs {
		goto j
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+40))
	w = ci
	goto e
H:
	g = ao
	goto I
J:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+40))
	w = ch
	goto e
j:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bt)
	av = -1
	cj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	B = i
	C = A
	aw = y
	D = 1
	ax = z
	ay = x
	al = bq
	am = cj
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	az = b + 32
	if ay != 0 {
		f = B
		E = az
		u = al
		v = am
		F = 1
		goto k
	}
	if C == 1 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = C | 1
	cl = *(*int64)(unsafe.Add(a, uint32(e)))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = bu
	E = b + 40
	u = cl
	v = am
	F = 0
k:
	G = (aw + D) & int32(int64(av<<(uint(at)%32))^int64(av))
	H = f + G<<2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	if f != 0 {
		goto M
	}
	aA = 0
N:
	aB = f + aA<<2 + G<<4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		goto O
	}
	aC = E
P:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	cm = *(*int64)(unsafe.Add(a, uint32(aC)))
	w = cm
	goto e
L:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+40))
	f = B
	E = az
	u = al
	v = ck
	F = 1
	goto k
M:
	aA = int32(1) << (uint(32-base.I32_wrap_i64(u)&255) % 32)
	goto N
l:
	B = f
	C = I
	aw = G
	D = D + 1
	ax = H
	ay = F
	al = u
	am = v
	goto K
O:
	if I&-2 != g {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if l1 != bv {
		goto l
	}
	aC = b + 40
	goto P
n:
	j = aD
	aE = J << 4
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if bw == l1 {
		k = j
		K = 1
		goto p
	}
	aF = 16
	aG = aE - aF
	if aG != 0 {
		j = j + aF
		aE = aG
		goto Q
	}
	goto o
E:
	aH = 0
	l = N
	n = aH
	o = aH
	goto d
F:
	aI = O
	goto G
R:
	bC = m.G0
	p = bC - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	m.StepsLeft = c - 1
	bD = Fn10873(m, 8584077, p)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = bD
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aK = l1 & 268435455
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	aL = *(*int32)(unsafe.Add(a, uint32(bA)+276))
	if uint32(aL) <= uint32(aK) {
		goto R
	}
	goto B
C:
	aM = Q
	goto D
c:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bm = b7
	goto i
u:
	bl = 0
	b5 = m.G0
	t = b5 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	m.StepsLeft = c - 1
	b6 = Fn10873(m, 8584077, t)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = b6
	base.Wasm_trap_unreachable()
	for {
	}
S:
	b3 = m.G0
	s = b3 - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(s))) = R
	m.StepsLeft = c - 1
	b4 = Fn10873(m, 8584077, s)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = b4
	base.Wasm_trap_unreachable()
	for {
	}
q:
	R = l1 & 268435455
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+276))
	if uint32(aP) <= uint32(R) {
		goto S
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aO)+272))
	aQ = 2
	aR = *(*int32)(unsafe.Add(a, uint32(bE+R<<(uint(aQ)%32))))
	bF = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bF | aQ
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	S = bG
	goto r
s:
	m.StepsLeft = c - 1
	bI = Fn1084(m, l0+312, 1)
	a = m.M
	c = m.StepsLeft
	if bI == 0 {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	aS = bJ
	goto t
v:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+392)))
	if bL != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = d + 392
	if U == V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = l1
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = cn
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bY + 1
	goto c
T:
	m.StepsLeft = c - 1
	bM = Fn2773(m, d)
	a = m.M
	c = m.StepsLeft
	if bM == 0 {
		goto h
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bN == 0 {
		goto a
	}
	aT = b + 40
	aU = 32
	aV = 0
	bO = *(*int32)(unsafe.Add(a, uint32(aT)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	W = aU - aX
	X = int32(1) << (uint(W) % 32)
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aY != 0 {
		goto U
	}
	Y = aV
V:
	if uint32(int32(uint32(Y*3)>>2)) <= uint32(aW+bP) {
		goto W
	}
	a3 = aX
	q = aY
	a4 = W
	a5 = X
X:
	a6 = -2
	a7 = bO * -1640531527
	if uint32(a7) <= 1 {
		goto Y
	}
	r = a7 & a6
Z:
	Z = int32(uint32(r) >> (uint(a3) % 32))
	a8 = 2
	aa = q + Z<<(uint(a8)%32)
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(ab) < uint32(a8) {
		goto aa
	}
	ba = -1
	ac = 1
	bb = Z
	bc = aa
	bd = ab
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd | ad
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = (ac + bb) & int32(int64(ba<<(uint(a4)%32))^int64(ba))
	af = be + ae<<2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(ad) < uint32(ag) {
		ac = ac + ad
		bb = ae
		bc = af
		bd = ag
		goto ab
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bf = af
	bg = ag
	ah = be + int32(1)<<(uint(32-bS)%32)<<2 + ae<<4
ac:
	bh = 1
	if bg == bh {
		goto ad
	}
	bj = r
ae:
	*(*int32)(unsafe.Add(a, uint32(bf))) = bj
	bU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(b+aU)))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bW + 1
	bk = bh
af:
	if bk != 0 {
		goto c
	}
	goto h
U:
	Y = X
	goto V
W:
	aZ = 2
	if uint32(aW) < uint32(int32(uint32(Y)>>(uint(aZ)%32))) {
		goto ag
	}
	a0 = X
ah:
	m.StepsLeft = c - 1
	bQ = Fn2954(m, d, a0)
	a = m.M
	c = m.StepsLeft
	if bQ == 2 {
		bk = aV
		goto af
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	a2 = 32 - a1
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = a1
	q = bR
	a4 = a2
	a5 = int32(1) << (uint(a2) % 32)
	goto X
ag:
	a0 = aZ << (uint(W) % 32)
	goto ah
Y:
	r = a6
	goto Z
aa:
	if q != 0 {
		goto ai
	}
	a9 = 0
aj:
	bf = aa
	bg = ab
	ah = q + a9<<2 + Z<<4
	goto ac
ai:
	a9 = a5
	goto aj
ad:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bT - bi
	bj = r | bi
	goto ae
x:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(b8)+74)) = uint8(b9)
	h = 0
	goto b
y:
	m.StepsLeft = c - 1
	cb = Fn11124(m, l0+12, 5, 128)
	a = m.M
	c = m.StepsLeft
	if cb != 0 {
		cc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bo = cc + 5
		goto z
	}
	h = 0
	goto b
}
func Fn3143(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, U, aI, c, V, W, aJ, X, aK, h, aL, j, Y, aM, aN, aO int32
	var aP, aQ, Z, w, aR, aS, aT, aa, ab, aU, x, k, aV, aW, y, aX int32
	var z, ac, ad, ae, aY, af, aZ, ag, a0, a1, d, a2, ah, l, A, a3 int32
	var ai, aj, B, n, a4, o, ak, a5, a6, a7, a8, a9, al, C, ba, bb int32
	var bc, am, an, bd, D, p, be, bf, E, bg, F, bh, bi, bj, ao, ap int32
	var bk, bl, bm, bn, g, q, aq, bo, bp, bq, br, ar, bs, bt, as, bu int32
	var bv, G, at, bw, bx, by, bz, H, au, e, r, av, bA, bB, bC, aw int32
	var bD, bE, bF, ax, I, bG, bH, bI, ay, bJ, bK, J, bL, bM, az, bN int32
	var aA, aB, bO, bP, bQ, K, s, L, aC, bR, bS, bT, bU, bV, bW, i int32
	var t, f, u, aD, bX, N, bY, bZ, aE, b0, b1, b2, b3, aF, O, b4 int32
	var b5, b6, aG, b7, b8, P, b9, ca, Q, cb, R, aH, cc, cd, ce, S int32
	var T, cf, cg int32
	_ = a3
	v = 0
	U = l0 + 20
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	switch aI {
	case 0, 8:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	case 9:
		goto w
	default:
	}
a:
	S = 1
h:
	m.StepsLeft = b
	return S
b:
	m.StepsLeft = b
	return 0
c:
	cf = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(cf)+74)) = uint8(cg)
	goto b
v:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8605318
	base.Wasm_trap_unreachable()
	for {
	}
u:
	K = 207
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if 8 < uint32(s) {
		i = K
		t = v
		goto d
	}
	if int32(1)<<(uint(s)%32)&440 == 0 {
		goto x
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bT == 8 {
		goto y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bW = Fn3020(m, bU, bV, U, 1)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		goto b
	}
	if s&254 == 4 {
		goto z
	}
	i = K
	t = v
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aD = u + 6
	if 0 <= aD {
		goto A
	}
	T = f
	goto c
t:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if 8 < uint32(G) {
		goto i
	}
	at = 1
	if at<<(uint(G)%32)&440 == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bw == 8 {
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bz = Fn3020(m, bx, by, U, 1)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		goto b
	}
	if G&254 == 4 {
		goto C
	}
i:
	H = 206
	au = 0
D:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	av = r + 4
	if 0 <= av {
		goto E
	}
	T = e
	goto c
s:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aq = q + 3
	if aq < 0 {
		T = g
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(bp-q) <= 2 {
		goto F
	}
	ar = aq
G:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ar
	bs = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bt = 205
	*(*uint8)(unsafe.Add(a, uint32(bs+q))) = uint8(bt)
	as = *(*int32)(unsafe.Add(a, uint32(g)+184))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(bu) < uint32(as) {
		goto H
	}
I:
	bv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*uint16)(unsafe.Add(a, uint32(bv+q)+1)) = uint16(bo)
	goto a
r:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+5)))
	if bk&1 == 0 {
		goto J
	}
K:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bn = Fn3011(m, ao, 171, bm)
	a = m.M
	b = m.StepsLeft
	if bn != 0 {
		goto a
	}
	goto b
q:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bj = Fn3011(m, bh, 208, bi)
	a = m.M
	b = m.StepsLeft
	if bj != 0 {
		goto a
	}
	goto b
p:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if a2 != 1 {
		B = 179
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+33)))
	a3 = base.B2i32(l&256|A&64 != 0)
	if l&256|A&64 != 0 {
		goto L
	}
	ai = -55
M:
	if l&32 != 0 {
		B = ai
		goto j
	}
	if l&256|A&64 != 0 {
		goto N
	}
	aj = -53
O:
	B = aj
j:
	n = B & 255
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ak = o + 5
	if ak < 0 {
		goto P
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(a7-o) <= 4 {
		goto Q
	}
	al = ak
R:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = al
	C = n << 3
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[26]))))
	if ba&1 != 0 {
		goto S
	}
T:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = bc + o
	*(*int32)(unsafe.Add(a, uint32(am)+1)) = a4
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(n)
	an = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[27]))))
	if 0 <= an {
		p = an
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(bd+o)+1)))
	if 3 <= uint32(n-131) {
		goto U
	}
	p = D + 3
e:
	be = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[28]))))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+184))
	E = be + (bf - p)
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = E
	bg = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(bg) < uint32(E) {
		goto V
	}
W:
	F = 1
k:
	if F != 0 {
		goto a
	}
	goto b
w:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = 202
	ae = *(*int32)(unsafe.Add(a, uint32(ac)))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+33)))
	if int32(uint32(aY&64)>>6) != 0 {
		goto X
	}
	af = 201
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if int32(uint32(aZ&256)>>8) != 0 {
		goto Z
	}
	ag = af
aa:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	a1 = Fn3011(m, ac, ag, a0)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto a
	}
	goto b
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = 202
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(W)+33)))
	if int32(uint32(aJ&64)>>6) != 0 {
		goto ab
	}
	X = 201
ac:
	aK = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if int32(uint32(aK&256)>>8) != 0 {
		goto ad
	}
	h = X
ae:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = j + 5
	if Y < 0 {
		goto af
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(aO-j) <= 4 {
		goto ag
	}
	Z = Y
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z
	w = h << 3
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[26]))))
	if aR&1 != 0 {
		goto ai
	}
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = aT + j
	*(*int32)(unsafe.Add(a, uint32(aa)+1)) = aL
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(h)
	ab = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[27]))))
	if 0 <= ab {
		k = ab
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(aU+j)+1)))
	if 3 <= uint32(h-131) {
		goto ak
	}
	k = x + 3
f:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[28]))))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+184))
	y = aV + (aW - k)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = y
	aX = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(aX) < uint32(y) {
		goto al
	}
am:
	z = 1
l:
	if z != 0 {
		goto a
	}
	goto b
ab:
	X = V
	goto ac
ad:
	h = V
	goto ae
af:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(aM)+74)) = uint8(aN)
	z = 0
	goto l
ag:
	m.StepsLeft = b - 1
	aP = Fn2959(m, c+12, 5)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
		Z = aQ + 5
		goto ah
	}
	z = 0
	goto l
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = aS + 1
	goto aj
ak:
	if h == 227 {
		k = x
		goto f
	}
	k = x + 2
	goto f
al:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = y
	goto am
X:
	af = ad
	goto Y
Z:
	ag = ad
	goto aa
L:
	ai = -54
	goto M
N:
	aj = -52
	goto O
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(a5)+74)) = uint8(a6)
	F = 0
	goto k
Q:
	m.StepsLeft = b - 1
	a8 = Fn2959(m, d+12, 5)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
		al = a9 + 5
		goto R
	}
	F = 0
	goto k
S:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+300))
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = bb + 1
	goto T
U:
	if n == 227 {
		p = D
		goto e
	}
	p = D + 2
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = E
	goto W
J:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+33)))
	if bl&64 == 0 {
		goto a
	}
	goto K
F:
	m.StepsLeft = b - 1
	bq = Fn11124(m, g+12, 3, 128)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ar = br + 3
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = as
	goto I
E:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(bD-r) <= 3 {
		goto an
	}
	ax = av
ao:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ax
	I = H << 3
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[26]))))
	if bG&1 != 0 {
		goto ap
	}
aq:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*uint8)(unsafe.Add(a, uint32(bI+r))) = uint8(H)
	ay = int32(*(*int8)(unsafe.Add(a, uint32(I)+uint32(_consts[27]))))
	if ay < 0 {
		goto m
	}
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(I)+uint32(_consts[28]))))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+184))
	J = bJ + (bK - ay)
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = J
	bL = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(J) <= uint32(bL) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = J
m:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	az = bM + r
	*(*uint16)(unsafe.Add(a, uint32(az)+1)) = uint16(aw)
	bN = int32(uint32(aw) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(az+3))) = uint8(bN)
	if au == 0 {
		goto a
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = *(*int32)(unsafe.Add(a, uint32(aB)+424))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bQ = Fn3262(m, bO, aB, bP, aA)
	a = m.M
	b = m.StepsLeft
	if bQ != 0 {
		goto a
	}
	S = aA
	goto h
C:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bC = Fn3011(m, bA, 171, bB)
	a = m.M
	b = m.StepsLeft
	if bC != 0 {
		goto a
	}
	goto b
B:
	H = 178
	au = at
	goto D
an:
	m.StepsLeft = b - 1
	bE = Fn11124(m, e+12, 4, 128)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ax = bF + 4
	goto ao
ap:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+300))
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = bH + 1
	goto aq
A:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(b1-u) <= 5 {
		goto ar
	}
	aF = aD
as:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aF
	O = i << 3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[26]))))
	if b4&1 != 0 {
		goto at
	}
au:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*uint8)(unsafe.Add(a, uint32(b6+u))) = uint8(i)
	aG = int32(*(*int8)(unsafe.Add(a, uint32(O)+uint32(_consts[27]))))
	if aG < 0 {
		goto n
	}
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(O)+uint32(_consts[28]))))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+184))
	P = b7 + (b8 - aG)
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = P
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(P) <= uint32(b9) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = P
n:
	ca = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Q = ca + u
	*(*uint16)(unsafe.Add(a, uint32(Q)+3)) = uint16(aE)
	*(*uint16)(unsafe.Add(a, uint32(Q)+1)) = uint16(b0)
	cb = int32(uint32(aE) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(Q+5))) = uint8(cb)
	if t == 0 {
		goto a
	}
	R = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	cc = *(*int32)(unsafe.Add(a, uint32(aH)+424))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	ce = Fn3262(m, cc, aH, cd, R)
	a = m.M
	b = m.StepsLeft
	if ce == R {
		S = R
		goto h
	}
	goto a
g:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bZ = Fn3011(m, N, 171, bY)
	a = m.M
	b = m.StepsLeft
	if bZ != 0 {
		goto a
	}
	goto b
z:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = bX
	goto g
x:
	if s != 6 {
		i = K
		t = v
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+5)))
	if bR&1 != 0 {
		N = L
		goto g
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+33)))
	if bS&64 != 0 {
		N = L
		goto g
	}
	goto a
y:
	i = 180
	t = 1
	goto d
ar:
	m.StepsLeft = b - 1
	b2 = Fn11124(m, f+12, 6, 128)
	a = m.M
	b = m.StepsLeft
	if b2 == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aF = b3 + 6
	goto as
at:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+300))
	*(*int32)(unsafe.Add(a, uint32(f)+300)) = b5 + 1
	goto au
}
func Fn3174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a3, c, n, o, ae, y, af, ag, g, z, ah, A, ai, B, aj, ak int32
	var al, p, a4, j, f, am, h, a5, an, ao, C, D, ap, E, a6, a7 int32
	var F, aq, ar, as, G, H, at, I, a8, a9, q, au, r, av, aw, ax int32
	var J, K, ay, az, aA, L, N, O, P, Q, ba, aB, aC, aD, bb, bc int32
	var bd, be, aE, aF, bf, aG, R, aH, bg, aI, bh, bi, bj, s, bk, S int32
	var bl, bm, t, u, bn, bo, v, T, U, V, bp, bq, W, br, i, X int32
	var aJ, aK, aL, Y, Z, bs, aa, aM, aN, aO, aP, aQ, d, e, bt, aR int32
	var bu, aS, bv, aT, bw, aU, bx, aV, by, aW, bz, aX, bA, aY, aZ, ab int32
	var ac, a0, bB, a1, bC, bD, k, bE, w, bF int32
	var bG, a2, bH, bI, ad, bJ, x, bK, l int64
	a3 = m.G0
	c = a3 - 48
	m.G0 = c
	n = l2 + 12
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = n + o
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25396988
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	af = -2
	ag = y * -1640531527
	if uint32(ag) <= 1 {
		goto k
	}
	g = ag & af
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto m
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	A = int32(uint32(g) >> (uint(ah) % 32))
	ai = 2
	B = z + A<<(uint(ai)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = B
	aj = 32 - ah
	ak = z + int32(1)<<(uint(aj)%32)<<(uint(ai)%32) + A<<3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	if al == 0 {
		goto n
	}
	if al&-2 != g {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(ak)))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a4 != y {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	j = base.I32_wrap_i64(int64(uint64(a2) >> 32))
	f = base.I32_wrap_i64(a2)
	am = p + 12
	h = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if a5&1 != 0 {
		goto o
	}
	if h == 0 {
		r = f
		goto c
	}
	ar = j - f
	if uint32(ar) <= uint32(j) {
		goto p
	}
	as = 0
q:
	G = f
	H = am
	at = h
	I = as
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a8 != a9 {
		goto a
	}
	q = 1
	au = at - q
	if au != 0 {
		G = G + q
		H = H + q
		at = au
		I = I - q
		goto r
	}
	r = f + h
c:
	if uint32(r) < uint32(j) {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(c)+40))
	l = bH
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	aF = base.I32_wrap_i64(l)
	if aF == 0 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(l)>>32)))))
	if uint32(bf) < 2 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	R = aG & 268435455
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(R) < uint32(aH) {
		goto s
	}
	bj = m.G0
	s = bj - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(s))) = R
	m.StepsLeft = b - 1
	bk = Fn10873(m, 8584077, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = bk
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g = af
	goto l
t:
	bE = m.G0
	w = bE - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(w))) = ac
	m.StepsLeft = b - 1
	bF = Fn10873(m, 8584077, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = bF
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return k
d:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 1073741823 <= uint32(S) {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = S + 12
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if uint32(bn) < uint32(t) {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(v)+4))
	U = (0-T)&7 + T
	V = U + t
	bp = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if base.B2i32(uint32(bp) < uint32(V))|base.B2i32(uint32(V) < uint32(T)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = V
	if U != 0 {
		i = U
		goto g
	}
f:
	m.StepsLeft = b - 1
	bq = Fn2611(m, u, t)
	a = m.M
	b = m.StepsLeft
	W = bq
w:
	if W != 0 {
		i = W
		goto g
	}
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(br)
	k = 0
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	goto d
n:
	bG = *(*int64)(unsafe.Add(a, uint32(c)+40))
	l = bG
	goto e
a:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(av)
	aw = -1
	bI = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ax = A
	J = 1
	K = B
	ay = av
	ad = bI
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = c + 8
	if ay != 0 {
		L = az
		x = ad
		N = 1
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if aA == 1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aA | 1
	L = c + 40
	x = ad
	N = 0
h:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = (ax + J) & int32(int64(aw<<(uint(aj)%32))^int64(aw))
	Q = O + P<<2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Q
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if O != 0 {
		goto z
	}
	aB = 0
A:
	aC = O + aB<<2 + P<<3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aD != 0 {
		goto B
	}
	aE = L
C:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	bK = *(*int64)(unsafe.Add(a, uint32(aE)))
	l = bK
	goto e
o:
	if h == 0 {
		r = f
		goto c
	}
	an = j - f
	if uint32(an) <= uint32(j) {
		goto D
	}
	ao = 0
E:
	C = f
	D = am
	ap = h
	E = ao
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto a
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if a6 != a7 {
		goto a
	}
	F = 1
	aq = ap - F
	if aq != 0 {
		C = C + F
		D = D + 2
		ap = aq
		E = E - F
		goto F
	}
	r = f + h
	goto c
D:
	ao = an
	goto E
p:
	as = ar
	goto q
y:
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+40))
	L = az
	x = bJ
	N = 1
	goto h
z:
	aB = int32(1) << (uint(32-ba) % 32)
	goto A
i:
	ax = P
	J = J + 1
	K = Q
	ay = N
	ad = x
	goto x
B:
	if aD&-2 != g {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(aC)))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.StepsLeft = b - 1
	be = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, c+24, bb)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		goto i
	}
	aE = c + 40
	goto C
s:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(bg+R<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bh | bi
	k = aG
	goto b
u:
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+74)) = uint8(bl)
	k = 0
	goto b
g:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if o == X {
		goto j
	}
	aJ = i + 12
	aK = o & 7
	if aK != 0 {
		goto G
	}
	aP = aJ
	aQ = n
H:
	if uint32(o) < 8 {
		goto j
	}
	d = aP
	e = aQ
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bt)
	aR = 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e+aR))))
	*(*uint8)(unsafe.Add(a, uint32(d+aR))) = uint8(bu)
	aS = 2
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e+aS))))
	*(*uint8)(unsafe.Add(a, uint32(d+aS))) = uint8(bv)
	aT = 3
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e+aT))))
	*(*uint8)(unsafe.Add(a, uint32(d+aT))) = uint8(bw)
	aU = 4
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e+aU))))
	*(*uint8)(unsafe.Add(a, uint32(d+aU))) = uint8(bx)
	aV = 5
	by = int32(*(*uint8)(unsafe.Add(a, uint32(e+aV))))
	*(*uint8)(unsafe.Add(a, uint32(d+aV))) = uint8(by)
	aW = 6
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e+aW))))
	*(*uint8)(unsafe.Add(a, uint32(d+aW))) = uint8(bz)
	aX = 7
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(e+aX))))
	*(*uint8)(unsafe.Add(a, uint32(d+aX))) = uint8(bA)
	aY = 8
	aZ = e + aY
	if aZ != ae {
		d = d + aY
		e = aZ
		goto I
	}
j:
	m.StepsLeft = b - 1
	ab = Fn3172(m, l0, l1, c+8, i)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		k = X
		goto b
	}
	ac = ab & 268435455
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(a0) <= uint32(ac) {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(bB+ac<<2)))
	bC = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = bC | bD
	k = ab
	goto b
v:
	m.StepsLeft = b - 1
	bo = Fn2612(m, u, t)
	a = m.M
	b = m.StepsLeft
	W = bo
	goto w
G:
	aL = aK
	Y = aJ
	Z = n
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(bs)
	aa = 1
	aM = Y + aa
	aN = Z + aa
	aO = aL - aa
	if aO != 0 {
		aL = aO
		Y = aM
		Z = aN
		goto J
	}
	aP = aM
	aQ = aN
	goto H
}
func Fn3181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var a, v, I, ae, e, g, n, af, ag, J, K, w, L, ah, N, o int32
	var i, O, x, y, ai, P, z, A, p, B, Q, aj, R, q, S, T int32
	var r, j, U, C, D, V, E, F, s, G, W, H, X, k, Y, Z int32
	var aa, l, h, ab, t, ac, ad, ak, u, al, f, c int32
	a = 0
	if l1&-268435456 == 268435456 {
		goto g
	}
	H = l1 & -268238848
	if H == 536870912 {
		c = a
		goto a
	}
	if H != 537001984 {
		goto h
	}
	k = int32(uint32(l1) >> 6)
	Y = k & 255
	if uint32(Y) <= 9 {
		goto i
	}
	if uint32(Y) <= 35 {
		l = k + 87
		goto c
	}
	Z = k & 255
	if uint32(Z) <= 61 {
		l = k + 29
		goto c
	}
	if Z == 62 {
		goto j
	}
	aa = 95
k:
	l = aa
c:
	h = l1 & 63
	if uint32(h) <= 9 {
		goto l
	}
	if uint32(h) <= 35 {
		t = h + 87
		goto d
	}
	if uint32(h) <= 61 {
		t = h + 29
		goto d
	}
	if h == 62 {
		goto m
	}
	ab = 95
n:
	t = ab
d:
	if l&255 == 48 {
		c = a
		goto a
	}
	ac = l - 48
	if 9 < uint32(ac&255) {
		c = a
		goto a
	}
	ad = t - 48
	if 9 < uint32(ad&255) {
		c = a
		goto a
	}
	f = (ad + ac*10) & 255
b:
	*(*int32)(unsafe.Add(b, uint32(l2))) = f
	c = 1
a:
	m.StepsLeft = d
	return c
o:
	if g != 1 {
		c = a
		goto a
	}
	f = 0
	goto b
p:
	if g == 1 {
		f = 0
		goto b
	}
	c = a
	goto a
q:
	ak = m.G0
	u = ak - 16
	m.G0 = u
	*(*int32)(unsafe.Add(b, uint32(u)+4)) = I
	*(*int32)(unsafe.Add(b, uint32(u))) = v
	m.StepsLeft = d - 1
	al = Fn10873(m, 8584077, u)
	b = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[5])) = al
	base.Wasm_trap_unreachable()
	for {
	}
g:
	v = l1 & 268435455
	I = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if uint32(I) <= uint32(v) {
		goto q
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(b, uint32(ae+v<<2)))
	g = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if uint32(g-11) < 4294967286 {
		c = a
		goto a
	}
	n = e + 12
	af = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if af&1 == 0 {
		goto r
	}
	aj = int32(*(*uint16)(unsafe.Add(b, uint32(n))))
	R = aj - 48
	if 9 < uint32(R&65535) {
		c = a
		goto a
	}
	q = R & 255
	if q == 0 {
		goto o
	}
	if uint32(g) < 2 {
		f = q
		goto b
	}
	S = n + g<<1
	T = int32(*(*uint16)(unsafe.Add(b, uint32(e)+14)))
	if 9 < uint32((T-48)&65535) {
		goto s
	}
	r = q
	j = e + 16
	U = T
t:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	C = U & 15
	D = C + r*10
	if uint32(S) <= uint32(j) {
		E = j
		F = D
		s = r
		G = C
		goto e
	}
	V = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	if uint32((V-48)&65535) <= 9 {
		r = D
		j = j + 2
		U = V
		goto t
	}
	E = j
	F = D
	s = r
	G = C
e:
	if E != S {
		c = a
		goto a
	}
	W = 429496729
	if base.B2i32(s == W)&base.B2i32(uint32(G) < 5)|base.B2i32(uint32(s) < uint32(W)) != 0 {
		f = F
		goto b
	}
	c = a
	goto a
r:
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	J = ag - 48
	K = J & 255
	if 9 < uint32(K) {
		c = a
		goto a
	}
	if K == 0 {
		goto p
	}
	w = J & 255
	if uint32(g) < 2 {
		f = w
		goto b
	}
	L = g + n
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(e)+13)))
	N = ah - 48
	if 9 < uint32(N&255) {
		goto u
	}
	o = w
	i = e + 14
	O = N
v:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	x = O & 255
	y = x + o*10
	if uint32(L) <= uint32(i) {
		z = i
		A = y
		p = o
		B = x
		goto f
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	P = ai - 48
	if uint32(P&255) <= 9 {
		o = y
		i = i + 1
		O = P
		goto v
	}
	z = i
	A = y
	p = o
	B = x
f:
	if z != L {
		c = a
		goto a
	}
	Q = 429496729
	if base.B2i32(p == Q)&base.B2i32(uint32(B) < 5)|base.B2i32(uint32(p) < uint32(Q)) != 0 {
		f = A
		goto b
	}
	c = a
	goto a
u:
	z = e + 13
	A = w
	p = 0
	B = a
	goto f
s:
	E = e + 14
	F = q
	s = 0
	G = a
	goto e
w:
	f = l1 & 255
	goto b
h:
	if H != 536936448 {
		goto w
	}
	X = (l1 - 48) & 255
	if uint32(X) <= 9 {
		f = X
		goto b
	}
	c = a
	goto a
i:
	l = k | 48
	goto c
j:
	aa = 36
	goto k
l:
	t = h | 48
	goto d
m:
	ab = 36
	goto n
}
func Fn3799(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, c, k, l, J, K, n, L, o, N, O, P, f, Q, R int32
	var S, T, g, U, V, W, X, Y, Z, aa, ab, ac, p, ad, ae, q int32
	var af, r, ag, ah, ai, aj, ak, al, am, an, h, s, t, u, i, v int32
	var w, x, e, ao, ap, aq, y, ar, as, at, z, au, av, aw, ax, A int32
	var ay, az, aA, aB, aC, B, aD, aE, aF, C, aG, aH, aI, j, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, D, aS, aT, aU, aV, aW, aX, E, aY int32
	var aZ, a0, a1, F, a2, a3, a4, a5, a6, a7, a8, a9, ba, G, bb, bc int32
	var bd, H, be, bf, bg, bh, bi int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = P, Z, ac, ai, al, aq, at, ax, aC, aF, aI, aN, aQ, aX, a1, a4
	_, _, _, _ = a7, ba, bd, bi
	I = m.G0
	d = I - 16
	m.G0 = d
	c = l1 & -8
	k = 7
	l = l1 & k
	if l == k {
		goto d
	}
	n = l
e:
	switch n {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	default:
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	case 11:
		goto p
	case 12:
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8611737
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn6880(m, c, l0)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	m.StepsLeft = b - 1
	Fn3446(m, c, l0)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+8, 8457397)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if H == be {
		goto b
	}
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(H))
b:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bf == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+4, 8457179)
	a = m.M
	b = m.StepsLeft
	goto a
p:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+8, 8519920)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != aY {
		goto s
	}
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+24))
	m.StepsLeft = b - 1
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+20, 8477795)
	a = m.M
	b = m.StepsLeft
	F = 8519358
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+4, F)
	a = m.M
	b = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	m.StepsLeft = b - 1
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, F)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	m.StepsLeft = b - 1
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+96, 8502719)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(aR) < 3 {
		goto a
	}
	D = 8
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+48))
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32, int32, int32, int32))(m, d+D, l0, c+D, 8538090)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)+32))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+16)))
	if aK != 1 {
		goto u
	}
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	m.StepsLeft = b - 1
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+8, 8470205)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B&32 != 0 {
		goto v
	}
	if B&16 != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+24))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+8, 8524488)
	a = m.M
	b = m.StepsLeft
	C = 8524476
w:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+24))
	m.StepsLeft = b - 1
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, C)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+8, 8505363)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if A != ay {
		goto x
	}
y:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if az&16 == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+44))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+16, 8467042)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	r = 8
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+r, 8471142)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	m.StepsLeft = b - 1
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8429445)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+48))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32, int32, int32, int32))(m, d+r, l0, c+48, 8536707)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s == 0 {
		goto c
	}
	t = h + 8
	if t != 0 {
		goto z
	}
	u = 4
A:
	i = u
	v = s
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3526(m, l0, i)
	a = m.M
	b = m.StepsLeft
	w = v - 1
	if w != 0 {
		i = i + 4
		v = w
		goto B
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = x & -4
	switch x&3 - 1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto a
	default:
	}
	m.StepsLeft = b - 1
	Fn4975(m, e, l0)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+20))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+8, 8508814)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, 8493045)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	if p == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+48))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32, int32, int32, int32))(m, d+8, l0, d+4, 8536499)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if q != af {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	m.StepsLeft = b - 1
	Fn3447(m, c, d+8)
	a = m.M
	b = m.StepsLeft
	goto a
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if U&1 != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if V != 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if W == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
l:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(L)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	if o != 0 {
		goto G
	}
H:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(f) < 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+8, 8468096)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S != 0 {
		goto I
	}
	g = 0
J:
	if g == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	goto a
d:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-4096)+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[10])))
	n = K
	goto e
G:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+4, 8483336)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	g = T
	goto J
E:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(q))
	goto F
z:
	u = t
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+8, 8508424)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z | 2
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+8, 8409743)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y | 1
	goto a
x:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(A))
	goto y
v:
	C = 8505363
	goto w
u:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+28))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+8, 8479317)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(E))
	goto t
}
func Fn3925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cY, d, c, cZ, G, an, e, j, w, aW, k, c0, ao, H, ap int32
	var I, x, aX, aY, aZ, a0, a1, J, a2, c1, aq, a3, a4, a5, c2, c3 int32
	var a6, a7, c4, c5, c6, c7, c8, c9, a8, K, a9, ba, y, bb, bc, bd int32
	var be, f, bf, bg, bh, ar, L, da, N, db, dc, O, as, at, au, dd int32
	var de, av, s, df, dg, dh, bi, di, bj, dj, dk, bk, bl, bm, bn, bo int32
	var bp, dl, dm, dn, bq, l, do, aw, P, ax, Q, z, br, bs, bt, bu int32
	var bv, R, bw, dp, ay, bx, by, bz, dq, dr, bA, bB, ds, dt, du, dv int32
	var dw, dx, bC, S, bD, bE, A, bF, bG, bH, bI, g, bJ, bK, bL, az int32
	var T, dy, U, dz, dA, V, aA, aB, aC, dB, dC, aD, t, dD, dE, dF int32
	var bM, dG, bN, dH, dI, bO, bP, bQ, bR, bS, bT, dJ, dK, dL, bU, n int32
	var dM, aE, W, aF, X, B, bV, bW, bX, bY, bZ, Y, b0, dN, aG, b1 int32
	var b2, b3, dO, dP, b4, b5, dQ, dR, dS, dT, dU, dV, b6, Z, b7, b8 int32
	var C, b9, ca, cb, cc, h, cd, ce, cf, aH, aa, dW, ab, dX, dY, ac int32
	var aI, aJ, aK, dZ, d0, aL, u, d1, d2, d3, cg, d4, ch, d5, d6, ci int32
	var cj, ck, cl, cm, cn, d7, d8, d9, ea, ad, aM, i, o, co, p, eb int32
	var aN, ae, aO, af, D, cp, cq, cr, cs, ct, ag, cu, ec, aP, cv, cw int32
	var cx, ed, ee, cy, cz, ef, eg, eh, ei, cA, q, ej, aQ, ah, aR, ai int32
	var E, cB, cC, cD, cE, cF, aj, cG, ek, aS, cH, cI, cJ, el, em, cK int32
	var cL, en, eo, ep, eq, cM, r, er, aT, ak, aU, al, F, cN, cO, cP int32
	var cQ, cR, am, cS, es, aV, cT, cU, cV, et, eu, cW, cX, ev, ew, ex int32
	var ey int32
	var ez, eA, eB, eC, eD, eE int64
	v = l1
	cY = m.G0
	d = cY - 16
	m.G0 = d
	if uint32(v+32767) < 65535 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8612568
	base.Wasm_trap_unreachable()
	for {
	}
w:
	c = l0 + 32
	if l3 != 0 {
		goto x
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aM = ea - ad
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = i + 4
	switch l4 - 2 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	}
	if uint32(aM) < uint32(o) {
		goto A
	}
	cW = ad
	cX = i
B:
	ev = 37
	*(*uint8)(unsafe.Add(a, uint32(cX+cW))) = uint8(ev)
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(ew+ex+2))) = uint16(v)
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ey + 4
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
x:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	an = cZ - G
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = e + 12
	if l2 != 0 {
		goto C
	}
	w = l0 + 72
D:
	switch l4 - 2 {
	case 0:
		goto E
	default:
	case 2:
		goto F
	}
	if uint32(an) < uint32(j) {
		goto G
	}
	b4 = G
	b5 = e
H:
	dQ = 17
	*(*uint8)(unsafe.Add(a, uint32(b5+b4))) = uint8(dQ)
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(dR+dS+2))) = uint16(v)
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(dT+dU+4))) = l5
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b6 = dV + 8
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b6
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if Z&1 != 0 {
		goto I
	}
	cl = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = b6 << (uint(cl) % 32)
	if uint32(Z) < 4294967294 {
		goto J
	}
	cm = 0
K:
	cn = cm
L:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d7+d8+8))) = cn
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d9 + 12
	goto a
C:
	w = l2
	goto D
E:
	if uint32(an) < uint32(j) {
		goto M
	}
	bA = G
	bB = e
N:
	ds = 39
	*(*uint8)(unsafe.Add(a, uint32(bB+bA))) = uint8(ds)
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	du = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(dt+du+2))) = uint16(v)
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(dv+dw+4))) = l5
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bC = dx + 8
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bC
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if S&1 != 0 {
		goto O
	}
	bR = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = bC << (uint(bR) % 32)
	if uint32(S) < 4294967294 {
		goto P
	}
	bS = 0
Q:
	bT = bS
R:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(dJ+dK+8))) = bT
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = dL + 12
	goto a
F:
	if uint32(an) < uint32(j) {
		goto S
	}
	a6 = G
	a7 = e
T:
	c4 = 41
	*(*uint8)(unsafe.Add(a, uint32(a7+a6))) = uint8(c4)
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(c5+c6+2))) = uint16(v)
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c7+c8+4))) = l5
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a8 = c9 + 8
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a8
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if K&1 != 0 {
		goto U
	}
	bn = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8 << (uint(bn) % 32)
	if uint32(K) < 4294967294 {
		goto V
	}
	bo = 0
W:
	bp = bo
X:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(dl+dm+8))) = bp
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = dn + 12
	goto a
S:
	aW = 1024
	if uint32(j) < uint32(aW) {
		k = aW
		goto h
	}
	if uint32(j) <= 1048576 {
		k = int32(1) << (uint(0-base.I32_clz(e+11)) % 32)
		goto h
	}
	k = (e + 1048587) & -1048576
h:
	c0 = m.G0
	ao = c0 - 32
	m.G0 = ao
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = H - ap
	if uint32(I) < uint32(k) {
		goto Y
	}
	if uint32(I) <= uint32(k) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k + ap
b:
	m.G0 = ao + 32
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a6 = c2
	a7 = c3
	goto T
Z:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	x = k - I
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(x) <= uint32(aX-H) {
		goto aa
	}
	if k < 0 {
		goto Z
	}
	aY = aX - ap
	aZ = aY << 1
	if uint32(k) < uint32(aZ) {
		goto ab
	}
	a0 = k
ac:
	if 1073741823 <= uint32(aY) {
		goto ad
	}
	a1 = a0
ae:
	m.StepsLeft = b - 1
	J = Fn3894(m, ao+12, a1, I, l0+48)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if x != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a2 + x
	c1 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = c1 + (aq - a3)
	a5 = a3 - aq
	if a5 != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a4
	ez = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ez
	goto b
aa:
	if x != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H + x
	goto b
aj:
	base.MemoryFill(m, H, int32(0), x)
	goto ak
ab:
	a0 = aZ
	goto ac
ad:
	a1 = 2147483647
	goto ae
af:
	base.MemoryFill(m, a2, int32(0), x)
	goto ag
ah:
	base.MemoryCopy(m, a4, aq, a5)
	goto ai
U:
	a9 = int32(uint32(K) >> 1)
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	ba = d + 8
	y = l0 + 56
	bb = d + 4
	bc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if bc == 0 {
		goto al
	}
	be = *(*int32)(unsafe.Add(a, uint32(bb)))
	f = bc
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if be < bf {
		goto am
	}
	if be <= bf {
		goto an
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bh != 0 {
		f = bh
		goto i
	}
	ar = f
	L = f + 4
j:
	da = *(*int32)(unsafe.Add(a, uint32(y)+8))
	N = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(N)+32))
	if uint32(db) <= 23 {
		goto ao
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(O)+4))
	at = (0-as)&7 + as
	au = at + 24
	dd = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if base.B2i32(uint32(dd) < uint32(au))|base.B2i32(uint32(au) < uint32(as)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = au
	if at != 0 {
		s = at
		goto ap
	}
k:
	m.StepsLeft = b - 1
	de = Fn2611(m, N, 24)
	a = m.M
	b = m.StepsLeft
	av = de
aq:
	if av == 0 {
		goto ar
	}
	s = av
ap:
	df = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = dg
	*(*int32)(unsafe.Add(a, uint32(L))) = s
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	bi = *(*int32)(unsafe.Add(a, uint32(dh)))
	if bi != 0 {
		goto as
	}
	bj = s
at:
	dj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	Fn3977(m, dj, bj)
	a = m.M
	b = m.StepsLeft
	dk = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = dk + bk
	bl = s
	bm = bk
au:
	*(*uint8)(unsafe.Add(a, uint32(ba)+4)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(ba))) = bl
	bp = a9
	goto X
ar:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bd = l0 + 60
	ar = bd
	L = bd
	goto j
am:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if bg != 0 {
		f = bg
		goto i
	}
	ar = f
	L = f
	goto j
an:
	bl = f
	bm = 0
	goto au
ao:
	m.StepsLeft = b - 1
	dc = Fn2612(m, N, 24)
	a = m.M
	b = m.StepsLeft
	av = dc
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	di = *(*int32)(unsafe.Add(a, uint32(L)))
	bj = di
	goto at
V:
	bo = int32(uint32(K) >> (uint(bn) % 32))
	goto W
M:
	bq = 1024
	if uint32(j) < uint32(bq) {
		l = bq
		goto l
	}
	if uint32(j) <= 1048576 {
		l = int32(1) << (uint(0-base.I32_clz(e+11)) % 32)
		goto l
	}
	l = (e + 1048587) & -1048576
l:
	do = m.G0
	aw = do - 32
	m.G0 = aw
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = P - ax
	if uint32(Q) < uint32(l) {
		goto av
	}
	if uint32(Q) <= uint32(l) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l + ax
c:
	m.G0 = aw + 32
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bA = dq
	bB = dr
	goto N
aw:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
av:
	z = l - Q
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(z) <= uint32(br-P) {
		goto ax
	}
	if l < 0 {
		goto aw
	}
	bs = br - ax
	bt = bs << 1
	if uint32(l) < uint32(bt) {
		goto ay
	}
	bu = l
az:
	if 1073741823 <= uint32(bs) {
		goto aA
	}
	bv = bu
aB:
	m.StepsLeft = b - 1
	R = Fn3894(m, aw+12, bv, Q, l0+48)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if z != 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bw + z
	dp = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = dp + (ay - bx)
	bz = bx - ay
	if bz != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = by
	eA = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eA
	goto c
ax:
	if z != 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P + z
	goto c
aG:
	base.MemoryFill(m, P, int32(0), z)
	goto aH
ay:
	bu = bt
	goto az
aA:
	bv = 2147483647
	goto aB
aC:
	base.MemoryFill(m, bw, int32(0), z)
	goto aD
aE:
	base.MemoryCopy(m, by, ay, bz)
	goto aF
O:
	bD = int32(uint32(S) >> 1)
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	bE = d + 8
	A = l0 + 56
	bF = d + 4
	bG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if bG == 0 {
		goto aI
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bF)))
	g = bG
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bI < bJ {
		goto aJ
	}
	if bI <= bJ {
		goto aK
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bL != 0 {
		g = bL
		goto m
	}
	az = g
	T = g + 4
n:
	dy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	U = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(U)+32))
	if uint32(dz) <= 23 {
		goto aL
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if V == 0 {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aB = (0-aA)&7 + aA
	aC = aB + 24
	dB = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if base.B2i32(uint32(dB) < uint32(aC))|base.B2i32(uint32(aC) < uint32(aA)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aC
	if aB != 0 {
		t = aB
		goto aM
	}
o:
	m.StepsLeft = b - 1
	dC = Fn2611(m, U, 24)
	a = m.M
	b = m.StepsLeft
	aD = dC
aN:
	if aD == 0 {
		goto aO
	}
	t = aD
aM:
	dD = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = dE
	*(*int32)(unsafe.Add(a, uint32(T))) = t
	dF = *(*int32)(unsafe.Add(a, uint32(A)))
	bM = *(*int32)(unsafe.Add(a, uint32(dF)))
	if bM != 0 {
		goto aP
	}
	bN = t
aQ:
	dH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	Fn3977(m, dH, bN)
	a = m.M
	b = m.StepsLeft
	dI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bO = 1
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = dI + bO
	bP = t
	bQ = bO
aR:
	*(*uint8)(unsafe.Add(a, uint32(bE)+4)) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(bE))) = bP
	bT = bD
	goto R
aO:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	bH = l0 + 60
	az = bH
	T = bH
	goto n
aJ:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if bK != 0 {
		g = bK
		goto m
	}
	az = g
	T = g
	goto n
aK:
	bP = g
	bQ = 0
	goto aR
aL:
	m.StepsLeft = b - 1
	dA = Fn2612(m, U, 24)
	a = m.M
	b = m.StepsLeft
	aD = dA
	goto aN
aP:
	*(*int32)(unsafe.Add(a, uint32(A))) = bM
	dG = *(*int32)(unsafe.Add(a, uint32(T)))
	bN = dG
	goto aQ
P:
	bS = int32(uint32(S) >> (uint(bR) % 32))
	goto Q
G:
	bU = 1024
	if uint32(j) < uint32(bU) {
		n = bU
		goto p
	}
	if uint32(j) <= 1048576 {
		n = int32(1) << (uint(0-base.I32_clz(e+11)) % 32)
		goto p
	}
	n = (e + 1048587) & -1048576
p:
	dM = m.G0
	aE = dM - 32
	m.G0 = aE
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = W - aF
	if uint32(X) < uint32(n) {
		goto aS
	}
	if uint32(X) <= uint32(n) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n + aF
d:
	m.G0 = aE + 32
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b4 = dO
	b5 = dP
	goto H
aT:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	B = n - X
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(B) <= uint32(bV-W) {
		goto aU
	}
	if n < 0 {
		goto aT
	}
	bW = bV - aF
	bX = bW << 1
	if uint32(n) < uint32(bX) {
		goto aV
	}
	bY = n
aW:
	if 1073741823 <= uint32(bW) {
		goto aX
	}
	bZ = bY
aY:
	m.StepsLeft = b - 1
	Y = Fn3894(m, aE+12, bZ, X, l0+48)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if B != 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = b0 + B
	dN = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b2 = dN + (aG - b1)
	b3 = b1 - aG
	if b3 != 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b2
	eB = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eB
	goto d
aU:
	if B != 0 {
		goto a3
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W + B
	goto d
a3:
	base.MemoryFill(m, W, int32(0), B)
	goto a4
aV:
	bY = bX
	goto aW
aX:
	bZ = 2147483647
	goto aY
aZ:
	base.MemoryFill(m, b0, int32(0), B)
	goto a0
a1:
	base.MemoryCopy(m, b2, aG, b3)
	goto a2
I:
	b7 = int32(uint32(Z) >> 1)
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	b8 = d + 8
	C = l0 + 56
	b9 = d + 4
	ca = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ca == 0 {
		goto a5
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b9)))
	h = ca
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cc < cd {
		goto a6
	}
	if cc <= cd {
		goto a7
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cf != 0 {
		h = cf
		goto q
	}
	aH = h
	aa = h + 4
r:
	dW = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	if uint32(dX) <= 23 {
		goto a8
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if ac == 0 {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aJ = (0-aI)&7 + aI
	aK = aJ + 24
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if base.B2i32(uint32(dZ) < uint32(aK))|base.B2i32(uint32(aK) < uint32(aI)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aK
	if aJ != 0 {
		u = aJ
		goto a9
	}
s:
	m.StepsLeft = b - 1
	d0 = Fn2611(m, ab, 24)
	a = m.M
	b = m.StepsLeft
	aL = d0
ba:
	if aL == 0 {
		goto bb
	}
	u = aL
a9:
	d1 = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = d2
	*(*int32)(unsafe.Add(a, uint32(aa))) = u
	d3 = *(*int32)(unsafe.Add(a, uint32(C)))
	cg = *(*int32)(unsafe.Add(a, uint32(d3)))
	if cg != 0 {
		goto bc
	}
	ch = u
bd:
	d5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	Fn3977(m, d5, ch)
	a = m.M
	b = m.StepsLeft
	d6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = d6 + ci
	cj = u
	ck = ci
be:
	*(*uint8)(unsafe.Add(a, uint32(b8)+4)) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(b8))) = cj
	cn = b7
	goto L
bb:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	cb = l0 + 60
	aH = cb
	aa = cb
	goto r
a6:
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if ce != 0 {
		h = ce
		goto q
	}
	aH = h
	aa = h
	goto r
a7:
	cj = h
	ck = 0
	goto be
a8:
	m.StepsLeft = b - 1
	dY = Fn2612(m, ab, 24)
	a = m.M
	b = m.StepsLeft
	aL = dY
	goto ba
bc:
	*(*int32)(unsafe.Add(a, uint32(C))) = cg
	d4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ch = d4
	goto bd
J:
	cm = int32(uint32(Z) >> (uint(cl) % 32))
	goto K
y:
	if uint32(aM) < uint32(o) {
		goto bf
	}
	cK = ad
	cL = i
bg:
	en = 40
	*(*uint8)(unsafe.Add(a, uint32(cL+cK))) = uint8(en)
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(eo+ep+2))) = uint16(v)
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = eq + 4
	goto a
z:
	if uint32(aM) < uint32(o) {
		goto bh
	}
	cy = ad
	cz = i
bi:
	ef = 42
	*(*uint8)(unsafe.Add(a, uint32(cz+cy))) = uint8(ef)
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(eg+eh+2))) = uint16(v)
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ei + 4
	goto a
bh:
	co = 1024
	if uint32(o) < uint32(co) {
		p = co
		goto t
	}
	if uint32(o) <= 1048576 {
		p = int32(1) << (uint(0-base.I32_clz(i+3)) % 32)
		goto t
	}
	p = (i + 1048579) & -1048576
t:
	eb = m.G0
	aN = eb - 32
	m.G0 = aN
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = ae - aO
	if uint32(af) < uint32(p) {
		goto bj
	}
	if uint32(af) <= uint32(p) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p + aO
e:
	m.G0 = aN + 32
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cy = ed
	cz = ee
	goto bi
bk:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	D = p - af
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(D) <= uint32(cp-ae) {
		goto bl
	}
	if p < 0 {
		goto bk
	}
	cq = cp - aO
	cr = cq << 1
	if uint32(p) < uint32(cr) {
		goto bm
	}
	cs = p
bn:
	if 1073741823 <= uint32(cq) {
		goto bo
	}
	ct = cs
bp:
	m.StepsLeft = b - 1
	ag = Fn3894(m, aN+12, ct, af, l0+48)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if D != 0 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = cu + D
	ec = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cw = ec + (aP - cv)
	cx = cv - aP
	if cx != 0 {
		goto bs
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cw
	eC = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eC
	goto e
bl:
	if D != 0 {
		goto bu
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae + D
	goto e
bu:
	base.MemoryFill(m, ae, int32(0), D)
	goto bv
bm:
	cs = cr
	goto bn
bo:
	ct = 2147483647
	goto bp
bq:
	base.MemoryFill(m, cu, int32(0), D)
	goto br
bs:
	base.MemoryCopy(m, cw, aP, cx)
	goto bt
bf:
	cA = 1024
	if uint32(o) < uint32(cA) {
		q = cA
		goto u
	}
	if uint32(o) <= 1048576 {
		q = int32(1) << (uint(0-base.I32_clz(i+3)) % 32)
		goto u
	}
	q = (i + 1048579) & -1048576
u:
	ej = m.G0
	aQ = ej - 32
	m.G0 = aQ
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = ah - aR
	if uint32(ai) < uint32(q) {
		goto bw
	}
	if uint32(ai) <= uint32(q) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q + aR
f:
	m.G0 = aQ + 32
	el = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	em = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cK = el
	cL = em
	goto bg
bx:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	E = q - ai
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(E) <= uint32(cB-ah) {
		goto by
	}
	if q < 0 {
		goto bx
	}
	cC = cB - aR
	cD = cC << 1
	if uint32(q) < uint32(cD) {
		goto bz
	}
	cE = q
bA:
	if 1073741823 <= uint32(cC) {
		goto bB
	}
	cF = cE
bC:
	m.StepsLeft = b - 1
	aj = Fn3894(m, aQ+12, cF, ai, l0+48)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if E != 0 {
		goto bD
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = cG + E
	ek = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cI = ek + (aS - cH)
	cJ = cH - aS
	if cJ != 0 {
		goto bF
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cI
	eD = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eD
	goto f
by:
	if E != 0 {
		goto bH
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah + E
	goto f
bH:
	base.MemoryFill(m, ah, int32(0), E)
	goto bI
bz:
	cE = cD
	goto bA
bB:
	cF = 2147483647
	goto bC
bD:
	base.MemoryFill(m, cG, int32(0), E)
	goto bE
bF:
	base.MemoryCopy(m, cI, aS, cJ)
	goto bG
A:
	cM = 1024
	if uint32(o) < uint32(cM) {
		r = cM
		goto v
	}
	if uint32(o) <= 1048576 {
		r = int32(1) << (uint(0-base.I32_clz(i+3)) % 32)
		goto v
	}
	r = (i + 1048579) & -1048576
v:
	er = m.G0
	aT = er - 32
	m.G0 = aT
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = ak - aU
	if uint32(al) < uint32(r) {
		goto bJ
	}
	if uint32(al) <= uint32(r) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + aU
g:
	m.G0 = aT + 32
	et = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cW = et
	cX = eu
	goto B
bK:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	F = r - al
	cN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(F) <= uint32(cN-ak) {
		goto bL
	}
	if r < 0 {
		goto bK
	}
	cO = cN - aU
	cP = cO << 1
	if uint32(r) < uint32(cP) {
		goto bM
	}
	cQ = r
bN:
	if 1073741823 <= uint32(cO) {
		goto bO
	}
	cR = cQ
bP:
	m.StepsLeft = b - 1
	am = Fn3894(m, aT+12, cR, al, l0+48)
	a = m.M
	b = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if F != 0 {
		goto bQ
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = cS + F
	es = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cU = es + (aV - cT)
	cV = cT - aV
	if cV != 0 {
		goto bS
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cU
	eE = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eE
	goto g
bL:
	if F != 0 {
		goto bU
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak + F
	goto g
bU:
	base.MemoryFill(m, ak, int32(0), F)
	goto bV
bM:
	cQ = cP
	goto bN
bO:
	cR = 2147483647
	goto bP
bQ:
	base.MemoryFill(m, cS, int32(0), F)
	goto bR
bS:
	base.MemoryCopy(m, cU, aV, cV)
	goto bT
}
func Fn4074(m *base.Module, l0 int32, l1 int32) {
	f := m.StepsLeft
	a := m.M
	var ac, ad, I, ae, u, af, ay, J, K, ag, b, x, v, ah, az, aA int32
	var aB, aC, aD, w, L, aE, y, aF, ai, N, aG, aj, O, P, g, e int32
	var ak, Q, aH, aI, aJ, h, o, R, z, aK, al, am, aL, S, c, T int32
	var aM, an, aN, aO, A, aP, aQ, ao, aR, aS, aT, i, U, B, aU, p int32
	var ap, aV, aq, aW, j, q, V, C, aX, aY, aZ, k, r, W, D, a0 int32
	var ar, as, a1, X, d, E, a2, Y, a3, a4, F, a5, a6, a7, a8, a9 int32
	var l, Z, G, ba, s, at, bb, au, bc, n, t, aa, H, bd, av, ab int32
	var aw, be, ax, bf, bg int32
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac != 0 {
		goto j
	}
	u = l1
k:
	af = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if af != 0 {
		J = u
		K = af
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b = u
	x = ay
	v = 0
	ah = 1
l:
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if az == b {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	w = l0
	L = aD
b:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if l1 != b {
		goto n
	}
	O = w
o:
	P = 0
	if base.B2i32(O == P)|base.B2i32(aE&1 == P) == P {
		goto p
	}
q:
	m.StepsLeft = f
	return
a:
	ag = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ag
	b = J
	x = ag
	v = K
	ah = 0
	goto l
j:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ad == 0 {
		J = l1
		K = ac
		goto a
	}
	I = ad
r:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if ae != 0 {
		I = ae
		goto r
	}
	u = I
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(x))) = v
	if l0 != b {
		aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
		aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
		w = l0
		L = aB
		goto b
	}
	w = v
	L = 0
	goto b
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if aF == l1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b
t:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = b
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if N != 0 {
		goto u
	}
v:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aG)
	if w == l1 {
		goto w
	}
	aj = w
x:
	O = aj
	goto o
s:
	*(*int32)(unsafe.Add(a, uint32(y))) = b
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b
	goto v
w:
	aj = b
	goto x
p:
	if ah == 0 {
		bg = 1
		*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(bg)
		goto q
	}
	g = O
	e = L
y:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aH != e {
		goto z
	}
	if ak&1 == 0 {
		goto A
	}
	X = g
	d = e
B:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E == 0 {
		goto c
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+12)))
	if a2 == 1 {
		goto c
	}
	s = d
d:
	at = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(at)+12)))
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(bb)
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(at)+12)) = uint8(au)
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*uint8)(unsafe.Add(a, uint32(bc)+12)) = uint8(au)
	n = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto C
	}
D:
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = H
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if bd == n {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = t
F:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	m.StepsLeft = f
	return
e:
	aw = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	be = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ab == be {
		goto G
	}
	ax = 0
H:
	bf = *(*int32)(unsafe.Add(a, uint32(aw+ax)))
	g = av
	e = bf
	goto y
z:
	if ak&1 == 0 {
		goto I
	}
	S = g
	c = e
J:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T != 0 {
		goto K
	}
L:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if an == 0 {
		goto f
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(an)+12)))
	if aN == 1 {
		goto f
	}
	p = c
g:
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+12)))
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(aV)
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap)+12)) = uint8(aq)
	aW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*uint8)(unsafe.Add(a, uint32(aW)+12)) = uint8(aq)
	j = *(*int32)(unsafe.Add(a, uint32(p)+8))
	q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = V
	if V != 0 {
		goto M
	}
N:
	C = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = C
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if aX == j {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = q
P:
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	m.StepsLeft = f
	return
I:
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aI)
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+12)) = uint8(aJ)
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = R
	if R != 0 {
		goto Q
	}
R:
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if aK == h {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
T:
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == al {
		goto U
	}
	am = g
V:
	aL = *(*int32)(unsafe.Add(a, uint32(al)+4))
	S = am
	c = aL
	goto J
Q:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = h
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	goto T
U:
	am = e
	goto V
W:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ao == 0 {
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+12)))
	if aR == 1 {
		goto h
	}
	p = c
	goto g
K:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(T)+12)))
	if aM != 1 {
		goto W
	}
	goto L
f:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aO)
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S != A {
		goto X
	}
Y:
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+12)) = uint8(aQ)
	m.StepsLeft = f
	return
X:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if aP != 0 {
		av = S
		ab = A
		goto e
	}
	goto Y
h:
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+12)) = uint8(aS)
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aT)
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto Z
	}
aa:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if aU == c {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
ac:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	p = i
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = c
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	goto ac
M:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = j
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(C))) = q
	goto P
A:
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aY)
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+12)) = uint8(aZ)
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto ad
	}
ae:
	D = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a0 == k {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r
ag:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if g == ar {
		goto ah
	}
	as = g
ai:
	a1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	X = as
	d = a1
	goto B
ad:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = k
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	goto ag
ah:
	as = e
	goto ai
c:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Y != 0 {
		goto aj
	}
ak:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(a4)
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+12)))
	if base.B2i32(a5 == 1)&base.B2i32(X != F) != 0 {
		av = X
		ab = F
		goto e
	}
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+12)) = uint8(a6)
	m.StepsLeft = f
	return
al:
	if E == 0 {
		goto i
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+12)))
	if a7 == 1 {
		goto i
	}
	s = d
	goto d
aj:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+12)))
	if a3 != 1 {
		goto al
	}
	goto ak
i:
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+12)) = uint8(a8)
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(a9)
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	if Z != 0 {
		goto am
	}
an:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if ba == d {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l
ap:
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	s = l
	goto d
am:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = d
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(G))) = l
	goto ap
C:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = n
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(H))) = t
	goto F
G:
	ax = 4
	goto H
}
func Fn4326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a0, c, E, ah, F, a1, h, i, a2, e, u, a3, ai, aj, G, a4 int32
	var ak, al, a5, am, an, H, a6, ao, ap, I, v, aq, ar, as, q, a7 int32
	var J, a8, K, at, L, a9, N, au, ba, av, aw, bb, bc, bd, be, bf int32
	var j, O, bg, d, bh, ax, bi, P, ay, Q, bj, k, l, bk, f, w int32
	var bl, az, aA, R, bm, aB, aC, bn, aD, aE, S, bo, aF, aG, T, x int32
	var aH, U, aI, V, bp, n, bq, br, W, aJ, X, bs, o, p, bt, g int32
	var y, bu, aK, aL, Y, bv, aM, aN, bw, aO, aP, Z, bx, aQ, aR, aa int32
	var z, aS, aT, aU, by, r, aV, bz, bA, ab, aW, aX, bB, bC, bD, ac int32
	var ad, ae, A, bE, bF, aY int32
	var bG, B, s, C, t, bH, D, af, ag, aZ int64
	a0 = m.G0
	c = a0 - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 2
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	if bG<<32 != -498216206336 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	s = B & -4294967296
	if s <= -489626271745 {
		goto o
	}
	if s == -485331304448 {
		goto p
	}
	if s != -489626271744 {
		goto e
	}
	E = base.I32_wrap_i64(B)
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	if ah&8 == 0 {
		goto q
	}
	h = ah
	i = E
r:
	if h&512 == 0 {
		q = i
		goto c
	}
	if h&2048 != 0 {
		goto s
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if h&64 != 0 {
		goto t
	}
	e = a2
u:
	u = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if h&1024 != 0 {
		goto v
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	am = (a5 + 208) & 255
	if uint32(u) < 2 {
		v = am
		goto f
	}
	an = am
	H = e + 2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	ao = an*10 + (a6+208)&255
	ap = H + 2
	if uint32(ap) < uint32(e+u<<1) {
		an = ao
		H = ap
		goto w
	}
	I = ao
x:
	if I < 0 {
		q = i
		goto c
	}
	v = I
f:
	aq = 1
	q = v<<(uint(aq)%32) | aq
c:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
y:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(aw)
	bb = *(*int32)(unsafe.Add(a, uint32(av)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if bc&16 == aw {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	m.StepsLeft = b - 1
	bd = Fn6998(m, l0, c+20, c+44, c+32)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(base.B2i32(be != 0))
	aY = 1
z:
	m.G0 = c + 48
	m.StepsLeft = b
	return aY
a:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bf
	j = c + 40
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	t = C & -4294967296
	if t <= -489626271745 {
		goto A
	}
	if t == -485331304448 {
		goto B
	}
	if t != -489626271744 {
		goto g
	}
	W = base.I32_wrap_i64(C)
	aJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if aJ&8 == 0 {
		goto C
	}
	o = aJ
	p = W
D:
	if o&512 == 0 {
		r = p
		goto d
	}
	if o&2048 != 0 {
		goto E
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if o&64 != 0 {
		goto F
	}
	g = bt
G:
	y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if o&1024 != 0 {
		goto H
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	aO = (bw + 208) & 255
	if uint32(y) < 2 {
		z = aO
		goto h
	}
	aP = aO
	Z = g + 2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	aQ = aP*10 + (bx+208)&255
	aR = Z + 2
	if uint32(aR) < uint32(g+y<<1) {
		aP = aQ
		Z = aR
		goto I
	}
	aa = aQ
J:
	if aa < 0 {
		r = p
		goto d
	}
	z = aa
h:
	aS = 1
	r = z<<(uint(aS)%32) | aS
d:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
k:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	aZ = ag & -4294967296
	if aZ == -498216206336 {
		goto K
	}
	if ag&-17179869184 == -532575944704 {
		goto L
	}
	m.StepsLeft = b - 1
	bA = Fn6871(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ab = bA
M:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ab
	aW = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX
	if ab == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	bB = Fn6849(m, l0, c+28, j, l3)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = bD
	ad = bB
	ae = bC
l:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ac
	A = ad
i:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	aY = A
	goto z
e:
	m.StepsLeft = b - 1
	ba = Fn6728(m, l0, l2, c+44)
	a = m.M
	b = m.StepsLeft
	if ba == 0 {
		goto a
	}
	goto y
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= a7 {
		goto P
	}
Q:
	goto a
p:
	q = base.I32_wrap_i64(B) | 4
	goto c
R:
	ar = base.I32_wrap_i64(B)
	if ar < 0 {
		goto e
	}
	as = 1
	q = ar<<(uint(as)%32) | as
	goto c
o:
	if s == -541165879296 {
		goto R
	}
	if s == -498216206336 {
		goto a
	}
	goto e
q:
	m.StepsLeft = b - 1
	F = Fn6706(m, l0, E)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	h = a1
	i = F
	goto r
s:
	v = int32(uint32(h) >> 16)
	goto f
t:
	e = i + 8
	goto u
v:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ai = (a3 - 48) & 255
	if uint32(u) < 2 {
		v = ai
		goto f
	}
	aj = ai
	G = e + 1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ak = aj*10 + (a4-48)&255
	al = G + 1
	if uint32(al) < uint32(e+u) {
		aj = ak
		G = al
		goto S
	}
	I = ak
	goto x
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	J = l0 + 1104
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if J == a8 {
		goto T
	}
U:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	L = l0 + 1128
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if L == a9 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto Q
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	K = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = K + 3936
	at = *(*int32)(unsafe.Add(a, uint32(K)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = at
	*(*int32)(unsafe.Add(a, uint32(at))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+3940)) = J
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = N + 3816
	au = *(*int32)(unsafe.Add(a, uint32(N)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = au
	*(*int32)(unsafe.Add(a, uint32(au))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+3820)) = L
	goto W
B:
	r = base.I32_wrap_i64(C) | 4
	goto d
g:
	m.StepsLeft = b - 1
	by = Fn6727(m, l0, l2, j)
	a = m.M
	b = m.StepsLeft
	if by != 0 {
		goto k
	}
	A = 0
	goto i
X:
	aT = base.I32_wrap_i64(C)
	if aT < 0 {
		goto g
	}
	aU = 1
	r = aT<<(uint(aU)%32) | aU
	goto d
A:
	if t == -541165879296 {
		goto X
	}
	if t != -498216206336 {
		goto g
	}
	O = 0
	bg = m.G0
	d = bg - 16
	m.G0 = d
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bh
	ax = d + 8
	m.StepsLeft = b - 1
	bi = Fn6869(m, l0, 3, ax)
	a = m.M
	b = m.StepsLeft
	if bi == O {
		n = O
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(d)+8))
	af = D & -4294967296
	if af != -541165879296 {
		goto Y
	}
	aI = base.I32_wrap_i64(D)
	if aI < 0 {
		goto m
	}
	V = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI<<(uint(V)%32) | V
	n = V
b:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	m.G0 = d + 16
	if n != 0 {
		goto k
	}
	A = 0
	goto i
m:
	m.StepsLeft = b - 1
	bp = Fn6727(m, l0, ax, j)
	a = m.M
	b = m.StepsLeft
	n = bp
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(j))) = base.I32_wrap_i64(D) | 4
	n = 1
	goto b
Y:
	if af == -485331304448 {
		goto Z
	}
	if af != -489626271744 {
		goto m
	}
	P = base.I32_wrap_i64(D)
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	if ay&8 == 0 {
		goto aa
	}
	k = ay
	l = P
ab:
	if k&512 == 0 {
		U = l
		goto n
	}
	if k&2048 != 0 {
		goto ac
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if k&64 != 0 {
		goto ad
	}
	f = bk
ae:
	w = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if k&1024 != 0 {
		goto af
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	aD = (bn + 208) & 255
	if uint32(w) < 2 {
		x = aD
		goto j
	}
	aE = aD
	S = f + 2
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	aF = aE*10 + (bo+208)&255
	aG = S + 2
	if uint32(aG) < uint32(f+w<<1) {
		aE = aF
		S = aG
		goto ag
	}
	T = aF
ah:
	if T < 0 {
		U = l
		goto n
	}
	x = T
j:
	aH = 1
	U = x<<(uint(aH)%32) | aH
n:
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	n = 1
	goto b
aa:
	m.StepsLeft = b - 1
	Q = Fn6706(m, l0, P)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		n = O
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	k = bj
	l = Q
	goto ab
ac:
	x = int32(uint32(k) >> 16)
	goto j
ad:
	f = l + 8
	goto ae
af:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	az = (bl - 48) & 255
	if uint32(w) < 2 {
		x = az
		goto j
	}
	aA = az
	R = f + 1
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aB = aA*10 + (bm-48)&255
	aC = R + 1
	if uint32(aC) < uint32(f+w) {
		aA = aB
		R = aC
		goto ai
	}
	T = aB
	goto ah
C:
	m.StepsLeft = b - 1
	X = Fn6706(m, l0, W)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		bs = *(*int32)(unsafe.Add(a, uint32(X)))
		o = bs
		p = X
		goto D
	}
	A = 0
	goto i
E:
	z = int32(uint32(o) >> 16)
	goto h
F:
	g = p + 8
	goto G
H:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aK = (bu - 48) & 255
	if uint32(y) < 2 {
		z = aK
		goto h
	}
	aL = aK
	Y = g + 1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aM = aL*10 + (bv-48)&255
	aN = Y + 1
	if uint32(aN) < uint32(g+y) {
		aL = aM
		Y = aN
		goto aj
	}
	aa = aM
	goto J
K:
	ab = base.I32_wrap_i64(ag)
	goto M
L:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8428180
	if aZ == -532575944704 {
		goto ak
	}
	aV = 8529440
al:
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c, 1)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	ac = bz
	ad = 0
	ae = l0 + 12
	goto l
ak:
	aV = 8480040
	goto al
N:
	ac = aX
	ad = 0
	ae = aW
	goto l
}
func Fn5096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aM, b, J, aN, aO, K, L, aP, aQ, e, N, aR, aS, o, aT, d int32
	var aU, aV, aW, aX, O, P, aY, t, aZ, f, a0, p, Q, a1, a2, a3 int32
	var R, a4, S, a5, T, a6, U, V, W, X, a7, a8, Y, Z, aa, u int32
	var a9, ba, bb, ab, bc, ac, bd, be, bf, bg, bh, ad, bi, bj, bk, g int32
	var bl, k, ae, af, bm, bn, bo, ag, ah, ai, aj, ak, bp, al, v, l int32
	var am, an, bq, br, w, bs, bt, bu, bv, x, bw, bx, ao, ap, by, bz int32
	var bA, aq, ar, y, bB, bC, bD, bE, bF, z, A, bG, bH, bI, bJ, bK int32
	var B, bL, bM, bN, bO, as, h, bP, bQ, bR, bS, bT, bU, at, bV, C int32
	var bW, bX, bY, bZ, q, D, au, b0, av, b1, b2, b3, aw, b4, b5, r int32
	var E, n, b6, b7, i, b8, b9, ca, cb, ax, cc, cd int32
	var ce, cf, ay, az, aA, aB, cg, aC, aD, aE, aF, aG, ch, F, aH, aI int64
	var aJ, ci, j, G, H, I, s int64
	var aK, aL float64
	aM = m.G0
	b = aM - 176
	m.G0 = b
	J = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = *(*int32)(unsafe.Add(a, uint32(aO+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 84
	if K == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	ce = *(*int64)(unsafe.Add(a, uint32(aP+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(ce)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 84
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 56
	e = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	N = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[4])))
	o = b - -64
	m.StepsLeft = c - 1
	aT = Fn5083(m, l1, b+92, aS+336, o)
	a = m.M
	c = m.StepsLeft
	if aT == N {
		i = N
		goto b
	}
	d = b + 80
	cf = int64(*(*uint32)(unsafe.Add(a, uint32(b)+68)))
	if cf<<32 == -523986010112 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k&1 != 0 {
		goto k
	}
	ag = k & 6
	if ag != 0 {
		goto l
	}
	ah = k
m:
	if ag != 0 {
		goto n
	}
	az = -489626271744
o:
	ai = ah
	aA = az
	aj = b + 40
p:
	aB = aA | base.I64_extend_i32_u(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+80)))
	aC = -498216206336
	aD = cg | aC
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+92)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	if aE == 0 {
		goto q
	}
	aF = aE | aC
r:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 160
	ak = 8
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b + ak
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 116
	aG = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25358400
	al = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	l = b + 96
	am = 16
	an = b + am
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	ch = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(bq-am))) = ch
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	F = *(*int64)(unsafe.Add(a, uint32(b+168)))
	*(*int64)(unsafe.Add(a, uint32(br-ak))) = F
	if F&-4294967296 != -498216206336 {
		goto f
	}
	w = base.I32_wrap_i64(F)
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+6)))
	if bv&2 == 0 {
		goto f
	}
	aH = *(*int64)(unsafe.Add(a, uint32(o)))
	if aH&-4294967296 != -498216206336 {
		goto d
	}
	x = base.I32_wrap_i64(aH)
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ao = *(*int32)(unsafe.Add(a, uint32(bx)))
	if base.B2i32(ao != 25515568)&base.B2i32(ao != 25515592) != 0 {
		goto d
	}
	aI = *(*int64)(unsafe.Add(a, uint32(x+16)))
	if aI&96 != 0 {
		goto d
	}
	ap = base.I32_wrap_i64(aI)
	if ap&128|base.B2i32(ap&7 == 6) != 0 {
		goto d
	}
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(x+32))))
	if aJ == 0 {
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(aJ))+8)))
	if by&14 == 0 {
		goto f
	}
d:
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	bA = *(*int32)(unsafe.Add(a, uint32(w+56)))
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+840))
	if aq != 0 {
		goto s
	}
	ar = w
t:
	*(*int64)(unsafe.Add(a, uint32(bz-8))) = base.I64_extend_i32_u(ar) | -498216206336
f:
	m.StepsLeft = c - 1
	y = Fn5155(m, l1, l, 0, v)
	a = m.M
	c = m.StepsLeft
	if y != 0 {
		goto u
	}
v:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	if y == 0 {
		h = o
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+16))
	G = j & -4294967296
	if G != -541165879296 {
		goto w
	}
	h = base.B2i32(base.I32_wrap_i64(j) != 0)
c:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	if y == 0 {
		i = v
		goto b
	}
	at = 1
	if h&at == 0 {
		goto x
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 96 | 4
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25377396
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bV
	C = 0
	m.StepsLeft = c - 1
	bW = Fn6846(m, l1, d, l3, b+112)
	a = m.M
	c = m.StepsLeft
	if bW == C {
		n = C
		goto e
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if bX != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	n = 1
e:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	i = n
b:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	ax = i
A:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	m.G0 = b + 176
	m.StepsLeft = c
	return ax
i:
	L = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 469, L, 1)
	a = m.M
	c = m.StepsLeft
	ax = L
	goto A
j:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	O = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if O == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if P != 0 {
		m.StepsLeft = c - 1
		aY = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, l3, l4)
		a = m.M
		c = m.StepsLeft
		i = aY
		goto b
	}
B:
	t = 0
	aZ = m.G0
	f = aZ - 16
	m.G0 = f
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(t)
	m.StepsLeft = c - 1
	a0 = Fn6997(m, l1, d, l3, f+8)
	a = m.M
	c = m.StepsLeft
	if a0 == t {
		g = t
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if Q == 0 {
		goto C
	}
	T = 1
	ay = *(*int64)(unsafe.Add(a, uint32(f)+8))
	switch base.I32_wrap_i64(int64(uint64(ay)>>32))&255 - 3 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	u = base.I32_wrap_i64(ay)
g:
	if u&1 == 0 {
		goto F
	}
	if Q == 4 {
		goto G
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ab = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if ab != 0 {
		goto H
	}
	ac = 0
I:
	m.StepsLeft = c - 1
	bd = Fn7018(m, l1, ac, d, l3, l4)
	a = m.M
	c = m.StepsLeft
	if bd == 0 {
		g = 0
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l4)))
	if be != 0 {
		g = 1
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if bf == 3 {
		goto J
	}
	ad = 0
	m.StepsLeft = c - 1
	bi = Fn5900(m, l1, d, l3)
	a = m.M
	c = m.StepsLeft
	if bi == ad {
		g = ad
		goto a
	}
K:
	bj = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	bk = Fn6704(m, l1, d, bj)
	a = m.M
	c = m.StepsLeft
	g = bk
a:
	m.G0 = f + 16
	i = g
	goto b
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	R = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if R != 0 {
		goto L
	}
	S = 0
M:
	m.StepsLeft = c - 1
	a5 = Fn7018(m, l1, S, d, l3, l4)
	a = m.M
	c = m.StepsLeft
	g = a5
	goto a
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = a4
	goto M
E:
	X = 7
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	Y = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(Y) < 25494368 {
		goto N
	}
	Z = X
O:
	if uint32(Y) < 25494080 {
		goto P
	}
	aa = Z
Q:
	u = aa
	goto g
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	U = *(*int32)(unsafe.Add(a, uint32(a6-16)))
	if U&32 != 0 {
		goto R
	}
	V = 7
S:
	if U&64 != 0 {
		goto T
	}
	W = V
U:
	u = W
	goto g
R:
	V = 6
	goto S
T:
	W = 2
	goto U
N:
	Z = 2
	goto O
P:
	aa = X
	goto Q
F:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 10
	g = T
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 10
	g = T
	goto a
H:
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = bc
	goto I
J:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = c - 1
	Fn1165(m, bg, bh)
	a = m.M
	c = m.StepsLeft
	goto K
k:
	ae = 0
	m.StepsLeft = c - 1
	af = Fn1778(m, l1, int32(uint32(k)>>1), ae)
	a = m.M
	c = m.StepsLeft
	if af == 0 {
		bn = *(*int32)(unsafe.Add(a, uint32(b)+40))
		bo = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, uint32(bn))) = bo
		i = ae
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = af
	aA = -489626271744
	aj = bm
	goto p
l:
	ah = k ^ 4
	goto m
n:
	az = -485331304448
	goto o
q:
	aF = -532575944704
	goto r
s:
	ar = aq
	goto t
u:
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	ci = *(*int64)(unsafe.Add(a, uint32(bB-16)))
	*(*int64)(unsafe.Add(a, uint32(an))) = ci
	goto v
V:
	if j&-17179869184 == -532575944704 {
		goto W
	}
	if uint64(j) <= 18446743528248705023 {
		goto X
	}
	if G == -485331304448 {
		goto Y
	}
	H = *(*int64)(unsafe.Add(a, uint32(an)))
	I = H & -4294967296
	if I != -493921239040 {
		goto Z
	}
aa:
	bO = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(H))+4))
	as = base.B2i32(bO != 0)
ab:
	h = as
	goto c
w:
	if G != -515396075520 {
		goto V
	}
	h = base.B2i32(base.I32_wrap_i64(j) != 0)
	goto c
W:
	h = 0
	goto c
X:
	aK = base.F64_reinterpret_i64(j)
	aL = float64(0)
	h = base.F64_gt(aK, aL) | base.F64_lt(aK, aL)
	goto c
Y:
	h = 1
	goto c
ac:
	z = base.I32_wrap_i64(H)
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if bG&48 != 0 {
		B = A
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if bI != 25437567 {
		B = A
		goto h
	}
	m.StepsLeft = c - 1
	bJ = Fn5119(m, z)
	a = m.M
	c = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	B = bK
h:
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+4)))
	as = base.B2i32(bN&64 == 0)
	goto ab
Z:
	if I == -489626271744 {
		goto aa
	}
	if I == -498216206336 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 447
	i = at
	goto b
y:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if bY&2 == 0 {
		goto ad
	}
	au = b + 160
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if b1&48 == 0 {
		goto ae
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(base.B2i32(b3&2 == 0))
	aw = 1
af:
	if aw == 0 {
		n = C
		goto e
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if b4 == 0 {
		goto ag
	}
	goto z
ad:
	bZ = m.G0
	q = bZ - 32
	m.G0 = q
	m.StepsLeft = c - 1
	D = Fn5995(m, l1, l3, 1)
	a = m.M
	c = m.StepsLeft
	if D != 0 {
		goto ah
	}
ai:
	m.G0 = q + 32
	n = 0
	goto e
ah:
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	m.StepsLeft = c - 1
	Fn1071(m, l1, 10, q)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, D)
	a = m.M
	c = m.StepsLeft
	goto ai
ae:
	m.StepsLeft = c - 1
	b2 = Fn5034(m, l1, d, au)
	a = m.M
	c = m.StepsLeft
	aw = b2
	goto af
ag:
	b5 = m.G0
	r = b5 - 32
	m.G0 = r
	m.StepsLeft = c - 1
	E = Fn5995(m, l1, l3, 1)
	a = m.M
	c = m.StepsLeft
	if E != 0 {
		goto aj
	}
ak:
	m.G0 = r + 32
	n = 0
	goto e
aj:
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	m.StepsLeft = c - 1
	Fn1071(m, l1, 451, r)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, E)
	a = m.M
	c = m.StepsLeft
	goto ak
}
func Fn5287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, cl, i, v, Q, aN, R, cm, cn, co, cp, aO, aP, cq, cr, cs int32
	var aQ, S, ct, G, cu, g, cv, cw, cx, n, T, cy, f, cz, cA, aR int32
	var aS, aT, H, I, aU, aV, aW, aX, aY, U, J, K, aZ, V, a0, cB int32
	var cC, a1, cD, w, a2, a3, a4, a5, a6, a7, W, a8, X, a9, ba, L int32
	var bb, Y, bc, Z, aa, bd, cE, cF, cG, x, be, bf, ab, bg, ac, bh int32
	var o, p, cH, bi, y, bj, cI, bk, ad, ae, cJ, cK, z, bl, bm, bn int32
	var af, cL, ag, ah, q, bo, ai, aj, cM, bp, bq, br, bs, N, cN, cO int32
	var A, bt, bu, bv, ak, cP, al, am, r, bw, an, ao, cQ, bx, by, cR int32
	var bz, cS, j, cT, cU, cV, cW, cX, bA, bB, cY, bC, cZ, bD, ap, c0 int32
	var c, aq, B, d, bE, t, bF, c1, c2, bG, ar, as, at, bH, c3, c4 int32
	var c5, c6, c7, c8, c9, au, bI, da, h, db, bJ, bK, C, dc, av, s int32
	var aw, dd, de, bL, bM, df, dg, dh, di, dj, dk, ax, ay, dl, az, bN int32
	var aA, dm, aB, bO, bP, bQ, dn, O, bR, D, do, dp, bS, bT, bU, bV int32
	var bW, bX, dq, dr, ds, aC, E, e, bY, u, bZ, dt, du, b0, aD, aE int32
	var aF, b1, dv, dw, dx, dy, dz, b2, dA, k, dB, dC, dD, dE, dF, b3 int32
	var b4, dG, b5, dH, b6, aG, l int32
	var P, F, dI, dJ, aH, b7, dK, b8, dL, dM, b9, ca, cb, dN, dO, dP int64
	var aI, cc, cd, ce, cf, cg, ch, ci, cj, aJ, dQ, dR, ck, aK, dS, aL int64
	var dT int64
	_, _, _, _, _, _, _, _ = cs, cT, cU, cV, ds, dB, dC, dD
	aM = 0
	cl = m.G0
	i = cl - 16
	m.G0 = i
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, uint32(v+40)))
	if P&64 != 0 {
		l = aM
		goto a
	}
	if P&7 != 4 {
		goto f
	}
	Q = v + 16
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(aN-40)))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if R != cm {
		goto w
	}
	F = *(*int64)(unsafe.Add(a, uint32(l0)))
	dI = *(*int64)(unsafe.Add(a, uint32(aN-48)))
	if uint64(dI) < uint64(F) {
		l = aM
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	if cp == 25454056 {
		goto x
	}
	if 4294967295 < uint64(F) {
		goto j
	}
	cj = base.I64_extend_i32_u(int32(1)<<(uint(R)%32)) * (F & 4294967295)
	if base.I32_wrap_i64(int64(uint64(cj)>>32)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l2
	m.StepsLeft = b - 1
	c = Fn11186(m, l2, 8637760, 8, 4, 25454032)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto y
	}
z:
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+796))
	if c9 != 0 {
		goto A
	}
B:
	if c == 0 {
		goto C
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	dR = *(*int64)(unsafe.Add(a, uint32(bQ+40)))
	if dR&7 != 4 {
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bQ+16)))
	O = base.I32_wrap_i64(cj)
	*(*int32)(unsafe.Add(a, uint32(dn-4))) = O
	bR = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int64)(unsafe.Add(a, uint32(D+40)))
	aK = ck & 7
	if aK == 6 {
		goto D
	}
	bS = bR
	bT = bR
E:
	*(*int64)(unsafe.Add(a, uint32(D+40))) = ck&4294967288 | -541165879294
	bU = D + 16
	dS = int64(*(*uint32)(unsafe.Add(a, uint32(bU))))
	*(*int64)(unsafe.Add(a, uint32(bU))) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+24)))
	if bW == 0 {
		goto k
	}
	bX = bV & -1048576
	dq = *(*int32)(unsafe.Add(a, uint32(bX)))
	if dq != 0 {
		goto k
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bX)+32))
	ds = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dr)+48)), base.Ui32(bW)))
k:
	m.StepsLeft = b - 1
	Fn5281(m, l2, l1)
	a = m.M
	b = m.StepsLeft
	aC = c + 40
	*(*int64)(unsafe.Add(a, uint32(aC))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(c+24))) = base.I64_extend_i32_u(O)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -532575944704
	E = 2
	aL = *(*int64)(unsafe.Add(a, uint32(i+8)))
	*(*int64)(unsafe.Add(a, uint32(c+32))) = aL
	if uint64(aL) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aL)&-1048576)))
	if e == 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if bY != c {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(E) < uint32(u) {
		goto F
	}
	du = *(*int32)(unsafe.Add(a, uint32(e)+196))
	b0 = du + u
	if uint32(b0) < uint32(E) {
		goto g
	}
	aD = 3
	aE = b0
G:
	if uint32(E) < uint32(u) {
		goto H
	}
	aF = u
I:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = aF
	if uint32(aD) < uint32(aE) {
		goto J
	}
	b1 = aD
K:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = b1 - aF
L:
	*(*int64)(unsafe.Add(a, uint32(c+16))) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = aK | dT&4294967288 | -541165879296
	if aK == 6 {
		goto M
	}
N:
	if O == 0 {
		l = c
		goto a
	}
	b2 = c & -1048576
	dA = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dA != 0 {
		l = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	dB = 48
	dC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	dD = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k)+48)), base.Ui32(O)))
	dE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	dF = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if uint32(dE) < uint32(dF) {
		l = c
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	b4 = k + 60
	dG = *(*int32)(unsafe.Add(a, uint32(b3)+968))
	if dG != 0 {
		goto l
	}
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+48)))))
	dH = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	if b6 == -1 {
		goto O
	}
	aG = b6
P:
	if uint32(b5) < uint32(aG) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3485(m, b3+832, k, 5, b5, aG)
	a = m.M
	b = m.StepsLeft
l:
	l = c
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return l
f:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8607926
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8607159
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aO = *(*int32)(unsafe.Add(a, uint32(v+24)))
	if aO == 0 {
		S = Q
		aH = P
		goto n
	}
	aP = v & -1048576
	cq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if cq != 0 {
		S = Q
		aH = P
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	cs = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cr)+48)), base.Ui32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	dJ = *(*int64)(unsafe.Add(a, uint32(aQ+40)))
	S = aQ + 16
	aH = dJ
n:
	if aH&7 != 4 {
		goto f
	}
	if 4294967295 < uint64(F) {
		goto m
	}
	b7 = base.I64_extend_i32_u(int32(1)<<(uint(R)%32)) * (F & 4294967295)
	if base.I32_wrap_i64(int64(uint64(b7)>>32)) != 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	G = base.I32_wrap_i64(b7)
	*(*int32)(unsafe.Add(a, uint32(ct-4))) = G
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(cu+24))) = base.I64_extend_i32_u(G)
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	n = cx + 104
	T = 0
	cy = m.G0
	f = cy - 16
	m.G0 = f
	cz = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if cz == T {
		y = T
		goto o
	}
	if g != 0 {
		goto Q
	}
	H = -2
R:
	I = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b8 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	aU = base.I32_wrap_i64(b8) & 255
	aV = 32 - aU
	aW = int32(1) << (uint(aV) % 32)
	if I != 0 {
		goto S
	}
	aX = 0
T:
	aY = 2
	U = int32(uint32(H) >> (uint(aU) % 32))
	J = I + aX<<(uint(aY)%32) + U*28
	K = I + U<<(uint(aY)%32)
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if aZ == 0 {
		o = J
		p = K
		goto c
	}
	if H == aZ&-2 {
		goto U
	}
	w = I
	a2 = aV
	a3 = aW
	ca = b8
V:
	if w != 0 {
		goto W
	}
	a4 = 0
X:
	a5 = 2
	a6 = -1
	a7 = int32(int64(a6<<(uint(a2)%32)) ^ int64(a6))
	W = a7 & (U + 1)
	a8 = w + a4<<(uint(a5)%32) + W*28
	X = w + W<<(uint(a5)%32)
	a9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if a9 == 0 {
		o = a8
		p = X
		goto c
	}
	ba = w
	L = a8
	bb = W
	Y = 2
	bc = a9
	Z = X
	cb = ca
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == bc&-2 {
		goto Z
	}
	x = ba
	aI = cb
aa:
	if x != 0 {
		goto ab
	}
	be = 0
ac:
	bf = 2
	ab = (bb + Y) & a7
	bg = x + be<<(uint(bf)%32) + ab*28
	ac = x + ab<<(uint(bf)%32)
	bh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bh != 0 {
		ba = x
		L = bg
		bb = ab
		Y = Y + 1
		bc = bh
		Z = ac
		cb = aI
		goto Y
	}
	o = bg
	p = ac
c:
	cH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1 < uint32(cH) {
		goto ad
	}
	bi = 0
ae:
	y = bi
o:
	m.G0 = f + 16
	if y == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if bj == 0 {
		goto p
	}
	cI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bk = bj << 2
	ad = cI
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	z = *(*int32)(unsafe.Add(a, uint32(cK)))
	if base.B2i32(uint32(z) < 25493792)|base.B2i32(25494656 <= uint32(z)) == 0 {
		goto ag
	}
	ag = 1
ah:
	ah = 16
	q = ae + ah
	cc = *(*int64)(unsafe.Add(a, uint32(q)))
	if cc&-4294967296 == -515396075520 {
		goto ai
	}
	bo = base.I32_wrap_i64(cc) + ah
aj:
	ai = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	cd = *(*int64)(unsafe.Add(a, uint32(ae - -64)))
	aj = base.I32_wrap_i64(cd)
	if uint32(ai) < uint32(aj) {
		goto ak
	}
	cM = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if cM != 0 {
		goto al
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if uint32(aj+ag*bp) <= uint32(ai) {
		bq = bp
		goto q
	}
ak:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ce
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ce
am:
	br = 4
	bs = bk - br
	if bs != 0 {
		bk = bs
		ad = ad + br
		goto af
	}
p:
	cf = *(*int64)(unsafe.Add(a, uint32(g+32)))
	if cf&-4294967296 != -498216206336 {
		goto h
	}
	N = base.I32_wrap_i64(cf)
	if N == 0 {
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	A = *(*int32)(unsafe.Add(a, uint32(cO)))
	if base.B2i32(uint32(A) < 25493792)|base.B2i32(25494656 <= uint32(A)) == 0 {
		goto an
	}
	al = 1
ao:
	am = 16
	r = N + am
	cg = *(*int64)(unsafe.Add(a, uint32(r)))
	if cg&-4294967296 == -515396075520 {
		goto ap
	}
	bw = base.I32_wrap_i64(cg) + am
aq:
	an = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	ch = *(*int64)(unsafe.Add(a, uint32(N - -64)))
	ao = base.I32_wrap_i64(ch)
	if uint32(an) < uint32(ao) {
		goto ar
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if cQ != 0 {
		goto as
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)+40))
	if uint32(ao+al*bx) <= uint32(an) {
		by = bx
		goto r
	}
ar:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = ci
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ci
h:
	if G == 0 {
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = cR & -1048576
	cS = *(*int32)(unsafe.Add(a, uint32(bz)))
	if cS != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(bz)+32))
	cT = 48
	cU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	cV = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j)+48)), base.Ui32(G)))
	cW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	cX = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if uint32(cW) < uint32(cX) {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	bB = j + 60
	cY = *(*int32)(unsafe.Add(a, uint32(bA)+968))
	if cY != 0 {
		goto e
	}
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+48)))))
	cZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if bD == -1 {
		goto at
	}
	ap = bD
au:
	if uint32(bC) < uint32(ap) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3485(m, bA+832, j, 5, bC, ap)
	a = m.M
	b = m.StepsLeft
e:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = c0
	goto a
av:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	Fn6691(m, 8524949)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	cA = Fn1424(m, g, f+8)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		y = T
		goto o
	}
	aR = -2
	dK = *(*int64)(unsafe.Add(a, uint32(f)+8))
	aS = base.I32_wrap_i64(dK) * -1640531527
	if uint32(aS) <= 1 {
		goto ax
	}
	aT = aS & aR
ay:
	H = aT
	goto R
ax:
	aT = aR
	goto ay
S:
	aX = aW
	goto T
U:
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if V == g {
		o = J
		p = K
		goto c
	}
	a0 = 0
	if base.B2i32(g == a0)|base.B2i32(V == a0) != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	cB = Fn1424(m, V, f)
	a = m.M
	b = m.StepsLeft
	if cB == 0 {
		goto s
	}
	dL = *(*int64)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	cC = Fn1423(m, g, f+8)
	a = m.M
	b = m.StepsLeft
	if cC == 0 {
		goto aw
	}
	dM = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if dL == dM {
		o = J
		p = K
		goto c
	}
s:
	b9 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	a1 = 32 - base.I32_wrap_i64(b9)&255
	cD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	w = cD
	a2 = a1
	a3 = int32(1) << (uint(a1) % 32)
	ca = b9
	goto V
W:
	a4 = a3
	goto X
Z:
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if aa == g {
		o = L
		p = Z
		goto c
	}
	bd = 0
	if base.B2i32(g == bd)|base.B2i32(aa == bd) != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	cE = Fn1424(m, aa, f)
	a = m.M
	b = m.StepsLeft
	if cE == 0 {
		goto t
	}
	dN = *(*int64)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	cF = Fn1423(m, g, f+8)
	a = m.M
	b = m.StepsLeft
	if cF == 0 {
		goto av
	}
	dO = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if dN == dO {
		o = L
		p = Z
		goto c
	}
t:
	dP = *(*int64)(unsafe.Add(a, uint32(n)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(n)+16))
	x = cG
	aI = dP
	goto aa
ab:
	be = int32(1) << (uint(32-base.I32_wrap_i64(aI)&255) % 32)
	goto ac
ad:
	bi = o + 4
	goto ae
q:
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = cd & 4294967295
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(bq)
	goto am
az:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bl = 25494368
	if uint32(z) < uint32(bl) {
		goto aA
	}
	bm = bl
aB:
	if uint32(z) < 25494080 {
		goto aC
	}
	bn = bm
aD:
	af = base.I32_div_s(z-bn, int32(24))
	if base.B2i32(14 < uint32(af))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(af)%32))&1 == 0) != 0 {
		goto az
	}
	cL = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[29])))
	ag = cL
	goto ah
aA:
	bm = 25494080
	goto aB
aC:
	bn = 25493792
	goto aD
ai:
	bo = ah
	goto aj
al:
	bq = int32(uint32(ai-aj) >> (uint(base.I32_ctz(ag)) % 32))
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = ch & 4294967295
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(by)
	goto h
aE:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bt = 25494368
	if uint32(A) < uint32(bt) {
		goto aF
	}
	bu = bt
aG:
	if uint32(A) < 25494080 {
		goto aH
	}
	bv = bu
aI:
	ak = base.I32_div_s(A-bv, int32(24))
	if base.B2i32(14 < uint32(ak))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ak)%32))&1 == 0) != 0 {
		goto aE
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[29])))
	al = cP
	goto ao
aF:
	bu = 25494080
	goto aG
aH:
	bv = 25493792
	goto aI
ap:
	bw = am
	goto aq
as:
	by = int32(uint32(an-ao) >> (uint(base.I32_ctz(al)) % 32))
	goto r
at:
	ap = cZ
	goto au
y:
	aq = c + 40
	*(*int64)(unsafe.Add(a, uint32(aq))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(c+24))) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -532575944704
	B = 2
	aJ = *(*int64)(unsafe.Add(a, uint32(i+8)))
	*(*int64)(unsafe.Add(a, uint32(c+32))) = aJ
	if uint64(aJ) < 18446743571198377984 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aJ)&-1048576)))
	if d == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if bE != c {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(B) < uint32(t) {
		goto aJ
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	bG = c2 + t
	if uint32(bG) < uint32(B) {
		goto i
	}
	ar = 3
	as = bG
aK:
	if uint32(B) < uint32(t) {
		goto aL
	}
	at = t
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = at
	if uint32(ar) < uint32(as) {
		goto aN
	}
	bH = ar
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = bH - at
aP:
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	dQ = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = dQ&4294967288 | -541165879294
	goto z
aQ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto aP
i:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if c3 != 1 {
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if c4 != 0 {
		goto d
	}
	if bE != 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = c
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(c6) < uint32(c7) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
	goto d
aJ:
	bF = 3
	if uint32(bF) < uint32(t) {
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ar = bF
	as = c1 + t
	goto aK
aL:
	at = B
	goto aM
aN:
	bH = as
	goto aO
aR:
	m.StepsLeft = b - 1
	c5 = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if c5 == 0 {
		goto aQ
	}
	goto aS
A:
	au = i + 4
	bI = 0
	da = m.G0
	h = da - 16
	m.G0 = h
	db = *(*int32)(unsafe.Add(a, uint32(au)))
	bJ = *(*int32)(unsafe.Add(a, uint32(db)+88))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+248))
	*(*int32)(unsafe.Add(a, uint32(bJ)+248)) = bI
	if bK == bI {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(au)))
	dc = *(*int32)(unsafe.Add(a, uint32(C)+1100))
	if 1 < dc {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(C)+160))
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = av + 1
	s = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+84))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1304)))
	if dd != 0 {
		ax = av
		goto v
	}
	de = *(*int32)(unsafe.Add(a, uint32(s)+1100))
	if de == 4 {
		ax = av
		goto v
	}
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(aw)+1304)) = uint8(bL)
	bM = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s + bM
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bK
	df = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(s)+88))
	m.StepsLeft = b - 1
	Fn5501(m, dg, s, h+bM)
	a = m.M
	b = m.StepsLeft
	dh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	di = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(aw)+1304)) = uint8(dj)
	dk = *(*int32)(unsafe.Add(a, uint32(C)+160))
	ax = dk - bL
v:
	*(*int32)(unsafe.Add(a, uint32(C)+160)) = ax
u:
	m.G0 = h + 16
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l2)+1100)) = 0
	ay = l2 + 1104
	dl = *(*int32)(unsafe.Add(a, uint32(l2)+1104))
	if ay == dl {
		goto aT
	}
aU:
	*(*int64)(unsafe.Add(a, uint32(l2)+1120)) = -523986010112
	aA = l2 + 1128
	dm = *(*int32)(unsafe.Add(a, uint32(l2)+1128))
	if aA == dm {
		goto aV
	}
aW:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+1140)) = bP
	l = bP
	goto a
aT:
	*(*int64)(unsafe.Add(a, uint32(l2)+1120)) = -523986010112
	az = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	*(*int32)(unsafe.Add(a, uint32(l2)+1104)) = az + 3936
	bN = *(*int32)(unsafe.Add(a, uint32(az)+3940))
	*(*int32)(unsafe.Add(a, uint32(l2)+1108)) = bN
	*(*int32)(unsafe.Add(a, uint32(bN))) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+3940)) = ay
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(l2)+1140)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	*(*int32)(unsafe.Add(a, uint32(l2)+1128)) = aB + 3816
	bO = *(*int32)(unsafe.Add(a, uint32(aB)+3820))
	*(*int32)(unsafe.Add(a, uint32(l2)+1132)) = bO
	*(*int32)(unsafe.Add(a, uint32(bO))) = aA
	*(*int32)(unsafe.Add(a, uint32(aB)+3820)) = aA
	goto aW
D:
	do = *(*int32)(unsafe.Add(a, uint32(D+52)))
	dp = *(*int32)(unsafe.Add(a, uint32(D+48)))
	bS = dp
	bT = do
	goto E
aX:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto L
g:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if dv != 1 {
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if dw != 0 {
		goto b
	}
	if bY != 0 {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = c
	dy = *(*int32)(unsafe.Add(a, uint32(e)+172))
	dz = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(dy) < uint32(dz) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto b
F:
	bZ = 3
	if uint32(bZ) < uint32(u) {
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aD = bZ
	aE = dt + u
	goto G
H:
	aF = E
	goto I
J:
	b1 = aE
	goto K
aY:
	m.StepsLeft = b - 1
	dx = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if dx == 0 {
		goto aX
	}
	goto aZ
M:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = bT
	*(*int32)(unsafe.Add(a, uint32(c+48))) = bS
	goto N
O:
	aG = dH
	goto P
}
func Fn5375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, q, w, aD, cc, U, r, aE, h, cd, aF, ce, c, cf, aG, cg int32
	var aH, aI, ch, x, ci, V, y, cj, W, aJ, aK, ck, aL, aM, cl, cm int32
	var cn, d, aN, co, aO, I, t, cp, aP, aQ, cq, aR, aS, cr, aT, aU int32
	var aV, X, aW, j, Y, Z, cs, z, aa, u, ct, ab, aX, s, ac, aY int32
	var cu, aZ, J, a0, cv, a1, a2, K, ad, a3, ae, a4, a5, cw, cx, a6 int32
	var cy, cz, af, a7, a8, a9, ba, cA, cB, bb, cC, bc, bd, L, cD, be int32
	var cE, ag, bf, ah, bg, bh, cF, N, bi, cG, bj, bk, bl, O, P, cH int32
	var bm, bn, cI, A, cJ, ai, B, cK, aj, bo, bp, cL, bq, br, cM, cN int32
	var cO, e, cP, cQ, bs, Q, v, cR, bt, bu, cS, bv, bw, cT, bx, by int32
	var bz, ak, bA, k, bB, cU, al, am, an, ao, C, i, bC, cV, f, D int32
	var cW, ap, bD, bE, cX, bF, bG, cY, aq, cZ, E, bH, ar, bI, bJ, c0 int32
	var c1, bK, c2, c3, c4, c5, l, c6, as, bL, bM, c7, bN, c8, at, bO int32
	var bP, c9, da, bQ, bR, db, R, au, bS, dc, av, dd, n, bT, de, g int32
	var F, df, aw, bU, bV, dg, bW, bX, dh, ax, di, G, bY, ay, bZ, b0 int32
	var dj, dk, b1, dl, dm, dn, do, o, dp, az, b2, b3, dq, b4, dr, aA int32
	var b5, b6, ds, dt, b7, b8, du, S, aB, b9, dv, aC, dw, p, ca, cb int32
	var T int32
	H = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if w == H {
		C = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	cc = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	switch cc {
	case 0:
		C = q
		goto a
	case 1:
		goto v
	default:
	}
q:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1313)))
	cV = *(*int32)(unsafe.Add(a, uint32(q)))
	if int32(uint32(cV&8)>>3) != 0 {
		goto w
	}
	if bC != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	dw = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	p = dw
f:
	ca = 0
	if p == ca {
		T = ca
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	cb = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(cb))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = cb
	T = p
g:
	m.StepsLeft = b
	return T
h:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return C
v:
	U = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if 1048576 <= uint32(U) {
		goto q
	}
	r = int32(uint32(U) >> 5)
	if uint32(r) < uint32(w) {
		goto z
	}
A:
	goto q
B:
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = 0
	if 32769 <= uint32(c) {
		goto C
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1313)))
	if uint32(aG) < uint32(ci) {
		goto D
	}
	m.StepsLeft = b - 1
	cn = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	d = cn
i:
	if d != 0 {
		goto E
	}
F:
	aW = 0
G:
	j = aW
j:
	if j == 0 {
		C = aG
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if uint32(r) <= uint32(Z) {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aE = w - r
	h = U & 31
	if h != 0 {
		goto I
	}
	c = aE
J:
	if c != 0 {
		goto B
	}
	goto A
I:
	cd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(w) < 3 {
		goto K
	}
	aF = cd
L:
	ce = *(*int32)(unsafe.Add(a, uint32(w<<2+aF-4)))
	c = aE - base.B2i32(int32(uint32(ce)>>(uint(h)%32)) == 0)
	goto J
K:
	aF = q + 8
	goto L
C:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cg + aH
	aI = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, aI)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ch - aH
	j = aI
	goto j
D:
	V = x + 1424
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	aJ = W + 24
	if !(uint32(aJ) <= uint32(cj)) {
		m.StepsLeft = b - 1
		cm = Fn3395(m, l0, 1, 42, 16, V)
		a = m.M
		b = m.StepsLeft
		d = cm
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = V | aK
	ck = *(*int32)(unsafe.Add(a, uint32(x)+1440))
	aL = ck + aK
	*(*int32)(unsafe.Add(a, uint32(x)+1440)) = aL
	aM = W + 8
	if aL != 200 {
		d = aM
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)+156))
	*(*int32)(unsafe.Add(a, uint32(x)+1432)) = cl
	*(*int32)(unsafe.Add(a, uint32(y)+156)) = V
	d = aM
	goto i
E:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	if int32(uint32(cf&8)>>3) != 0 {
		goto M
	}
	aN = 0
N:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(aN))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	if uint32(c) < 3 {
		aW = d
		goto G
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aO = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	I = (c<<2 + 7) & 524280
	if base.B2i32(aO == 0)|base.B2i32(1024 < uint32(I)) != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	aQ = aP + I
	if uint32(cp) < uint32(aQ) {
		goto O
	}
	aT = aP
	aU = aQ
P:
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	j = d
	goto j
M:
	aN = 8
	goto N
k:
	m.StepsLeft = b - 1
	aV = Fn3406(m, co+996, I, base.B2i32(aO != 0))
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(X))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	goto F
O:
	m.StepsLeft = b - 1
	cq = Fn3680(m, t)
	a = m.M
	b = m.StepsLeft
	if cq != 99 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	aS = aR + I
	cr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(cr) < uint32(aS) {
		goto k
	}
	aT = aR
	aU = aS
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aV
	j = d
	goto j
r:
	bl = 0
	O = c & 134217727
	P = O + 1
	if 32769 <= uint32(P) {
		goto R
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1313)))
	if uint32(bl) < uint32(cJ) {
		goto S
	}
	m.StepsLeft = b - 1
	cO = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	e = cO
l:
	if e != 0 {
		goto T
	}
U:
	bA = 0
V:
	k = bA
m:
	if k == 0 {
		C = bl
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(bB) <= uint32(O) {
		goto y
	}
	cU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(bB) < 3 {
		goto W
	}
	al = cU
X:
	if al != 0 {
		goto Y
	}
	am = 4
Z:
	an = O << 2
	*(*int32)(unsafe.Add(a, uint32(am+an))) = 1
	ao = 0
	if base.B2i32(O == ao)|base.B2i32(an == ao) == ao {
		goto aa
	}
ab:
	m.StepsLeft = b
	return k
ac:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(z) < 3 {
		goto ad
	}
	aa = cs
ae:
	if aa != 0 {
		goto af
	}
	u = 4
ag:
	ct = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(Z) < 3 {
		goto ah
	}
	ab = ct
ai:
	if ab != 0 {
		goto aj
	}
	aX = 4
ak:
	s = r<<2 + aX
	ac = Z - r
	if h == 0 {
		goto al
	}
	if uint32(c) < uint32(ac) {
		goto am
	}
	aZ = H
an:
	if base.B2i32(uint32(ac) < uint32(c))|base.B2i32(uint32(z) < uint32(c)) != 0 {
		goto h
	}
	J = 32 - h
	a0 = 1
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if c == a0 {
		goto s
	}
	if c != 2 {
		goto ao
	}
	a7 = a0
	a8 = H
ap:
	a9 = 2
	ba = a8 << (uint(a9) % 32)
	cA = *(*int32)(unsafe.Add(a, uint32(s+a7<<(uint(a9)%32))))
	cB = *(*int32)(unsafe.Add(a, uint32(s+ba)))
	*(*int32)(unsafe.Add(a, uint32(u+ba))) = int32(int64(cA<<(uint(J)%32)) | int64(int32(uint32(cB)>>(uint(h)%32))))
s:
	bb = c<<2 - 4
	cC = *(*int32)(unsafe.Add(a, uint32(bb+s)))
	*(*int32)(unsafe.Add(a, uint32(u+bb))) = int32(int64(aZ<<(uint(J)%32)) | int64(int32(uint32(cC)>>(uint(h)%32))))
	bc = -1
	bd = base.B2i32(cv&int32(int64(bc<<(uint(h)%32))^int64(bc)) != 0)
aq:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cD&8 == 0 {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if uint32(be) < uint32(r) {
		goto h
	}
	if bd == 0 {
		goto ar
	}
as:
	N = u
	bi = z
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	bj = cG + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto n
	}
	bk = bi - 1
	if bk != 0 {
		N = N + 4
		bi = bk
		goto at
	}
	goto r
ad:
	aa = j + 8
	goto ae
af:
	u = aa
	goto ag
ah:
	ab = Y + 8
	goto ai
aj:
	aX = ab
	goto ak
al:
	if uint32(z) < uint32(c) {
		goto h
	}
	if ac != c {
		goto ac
	}
	aY = c << 2
	if aY != 0 {
		goto au
	}
av:
	bd = 0
	goto aq
au:
	base.MemoryCopy(m, u, s, aY)
	goto av
am:
	cu = *(*int32)(unsafe.Add(a, uint32(s+c<<2)))
	aZ = cu
	goto an
ao:
	a1 = 1
	a2 = c - a1
	K = 0
	ad = H
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = K + u
	ae = K + s
	a4 = 4
	a5 = ae + a4
	cw = *(*int32)(unsafe.Add(a, uint32(a5)))
	cx = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = int32(int64(cw<<(uint(J)%32)) | int64(int32(uint32(cx)>>(uint(h)%32))))
	a6 = 8
	cy = *(*int32)(unsafe.Add(a, uint32(ae+a6)))
	cz = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a3+a4))) = int32(int64(cy<<(uint(J)%32)) | int64(int32(uint32(cz)>>(uint(h)%32))))
	af = ad + 2
	if a2&-2 != af {
		K = K + a6
		ad = af
		goto aw
	}
	if a2&a1 == 0 {
		goto s
	}
	a7 = ad + 3
	a8 = af
	goto ap
n:
	C = j
	goto a
ar:
	cE = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(be) < 3 {
		goto ax
	}
	ag = cE
ay:
	if ag != 0 {
		goto az
	}
	bf = 4
aA:
	ah = bf
	bg = r + 1
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = bg - 1
	if bh == 0 {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cF == 0 {
		ah = ah + 4
		bg = bh
		goto aB
	}
	if z == 0 {
		goto r
	}
	goto as
ax:
	ag = L + 8
	goto ay
az:
	bf = ag
	goto aA
R:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cH + bm
	bn = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, bn)
	a = m.M
	b = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cI - bm
	k = bn
	goto m
S:
	ai = A + 1424
	B = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	bo = aj + 24
	if !(uint32(bo) <= uint32(cK)) {
		m.StepsLeft = b - 1
		cN = Fn3395(m, l0, 1, 42, 16, ai)
		a = m.M
		b = m.StepsLeft
		e = cN
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai | bp
	cL = *(*int32)(unsafe.Add(a, uint32(A)+1440))
	bq = cL + bp
	*(*int32)(unsafe.Add(a, uint32(A)+1440)) = bq
	br = aj + 8
	if bq != 200 {
		e = br
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(B)+156))
	*(*int32)(unsafe.Add(a, uint32(A)+1432)) = cM
	*(*int32)(unsafe.Add(a, uint32(B)+156)) = ai
	e = br
	goto l
T:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	cP = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(cP))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	if uint32(P) < 3 {
		bA = e
		goto V
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bs = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	Q = (P<<2 + 7) & 524280
	if base.B2i32(bs == 0)|base.B2i32(1024 < uint32(Q)) != 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	bu = bt + Q
	if uint32(cR) < uint32(bu) {
		goto aC
	}
	bx = bt
	by = bu
aD:
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bx
	k = e
	goto m
o:
	m.StepsLeft = b - 1
	bz = Fn3406(m, cQ+996, Q, base.B2i32(bs != 0))
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(ak))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ak
	goto U
aC:
	m.StepsLeft = b - 1
	cS = Fn3680(m, v)
	a = m.M
	b = m.StepsLeft
	if cS != 99 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	bw = bv + Q
	cT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(cT) < uint32(bw) {
		goto o
	}
	bx = bv
	by = bw
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bz
	k = e
	goto m
W:
	al = k + 8
	goto X
Y:
	am = al
	goto Z
aa:
	base.MemoryFill(m, am, int32(0), an)
	goto ab
w:
	if bC != 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	dd = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	n = dd
p:
	bT = 0
	if n == bT {
		T = bT
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	de = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n))), uint32(de))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 4294967297
	T = n
	goto g
aF:
	f = i + 1424
	D = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	bD = ap + 24
	if uint32(bD) <= uint32(cW) {
		goto aG
	}
	aq = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	bH = Fn3680(m, E)
	a = m.M
	b = m.StepsLeft
	if bH == 99 {
		goto aH
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if c2 != 0 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, c3+832, bH)
	a = m.M
	b = m.StepsLeft
	c4 = *(*int32)(unsafe.Add(a, _consts[30]))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+c4))))
	if c5 != 1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	bL = as + 8
	bM = as + 24
	if uint32(bM) <= uint32(c6) {
		goto aI
	}
	m.StepsLeft = b - 1
	c8 = Fn3680(m, l)
	a = m.M
	b = m.StepsLeft
	if c8 != 99 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	bO = at + 8
	bP = at + 24
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(c9) < uint32(bP) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	*(*int32)(unsafe.Add(a, uint32(at))) = aq | f
	da = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bQ = da + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bQ
	if bQ != 200 {
		R = bO
		goto c
	}
	bR = bO
aJ:
	au = l
	bS = bR
aK:
	dc = *(*int32)(unsafe.Add(a, uint32(au)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(au)+156)) = f
	av = bS
t:
	n = av
	goto p
aG:
	*(*int32)(unsafe.Add(a, uint32(D))) = bD
	bE = 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f | bE
	cX = *(*int32)(unsafe.Add(a, uint32(i)+1440))
	bF = cX + bE
	*(*int32)(unsafe.Add(a, uint32(i)+1440)) = bF
	bG = ap + 8
	if bF != 200 {
		n = bG
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(D)+156))
	*(*int32)(unsafe.Add(a, uint32(i)+1432)) = cY
	*(*int32)(unsafe.Add(a, uint32(D)+156)) = f
	n = bG
	goto p
c:
	av = R
	goto t
aH:
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	bI = ar + 8
	bJ = ar + 24
	c0 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(c0) < uint32(bJ) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq | f
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bK = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bK
	if bK != 200 {
		R = bI
		goto c
	}
	au = E
	bS = bI
	goto aK
aL:
	av = 0
	goto t
b:
	m.StepsLeft = b - 1
	db = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	R = db
	goto c
aI:
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	*(*int32)(unsafe.Add(a, uint32(as))) = aq | f
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bN = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bN
	if bN == 200 {
		bR = bL
		goto aJ
	}
	R = bL
	goto c
x:
	g = i + 1424
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	df = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	bU = aw + 24
	if uint32(bU) <= uint32(df) {
		goto aM
	}
	ax = 1
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	bY = Fn3680(m, G)
	a = m.M
	b = m.StepsLeft
	if bY == 99 {
		goto aN
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if dl != 0 {
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, dm+832, bY)
	a = m.M
	b = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, _consts[30]))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(di+dn))))
	if do != 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	b2 = az + 8
	b3 = az + 24
	if uint32(b3) <= uint32(dp) {
		goto aO
	}
	m.StepsLeft = b - 1
	dr = Fn3680(m, o)
	a = m.M
	b = m.StepsLeft
	if dr != 99 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	b5 = aA + 8
	b6 = aA + 24
	ds = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(ds) < uint32(b6) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	*(*int32)(unsafe.Add(a, uint32(aA))) = ax | g
	dt = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b7 = dt + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b7
	if b7 != 200 {
		S = b5
		goto e
	}
	b8 = b5
aP:
	aB = o
	b9 = b8
aQ:
	dv = *(*int32)(unsafe.Add(a, uint32(aB)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = dv
	*(*int32)(unsafe.Add(a, uint32(aB)+156)) = g
	aC = b9
u:
	p = aC
	goto f
aM:
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g | bV
	dg = *(*int32)(unsafe.Add(a, uint32(i)+1440))
	bW = dg + bV
	*(*int32)(unsafe.Add(a, uint32(i)+1440)) = bW
	bX = aw + 8
	if bW != 200 {
		p = bX
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(F)+156))
	*(*int32)(unsafe.Add(a, uint32(i)+1432)) = dh
	*(*int32)(unsafe.Add(a, uint32(F)+156)) = g
	p = bX
	goto f
e:
	aC = S
	goto u
aN:
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	bZ = ay + 8
	b0 = ay + 24
	dj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if uint32(dj) < uint32(b0) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b0
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax | g
	dk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b1 = dk + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b1
	if b1 != 200 {
		S = bZ
		goto e
	}
	aB = G
	b9 = bZ
	goto aQ
aR:
	aC = 0
	goto u
d:
	m.StepsLeft = b - 1
	du = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	S = du
	goto e
aO:
	*(*int32)(unsafe.Add(a, uint32(o))) = b3
	*(*int32)(unsafe.Add(a, uint32(az))) = ax | g
	dq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b4 = dq + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b4
	if b4 == 200 {
		b8 = b2
		goto aP
	}
	S = b2
	goto e
}
func Fn5884(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, aW, b, z, aX, aY, A, ah, ai, aj, ak, i, B, C, al, am int32
	var an, o, ao, ap, D, E, aZ, a0, a1, a2, a3, aq, ar, F, G, H int32
	var as, at, a4, I, j, J, au, p, av, aw, K, a5, L, a6, a7, a8 int32
	var a9, ba, ax, bb, d, N, bc, g, q, h, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, ay, bm, bn, az, aA, aB, bo, bp, r, bq, O, br, bs int32
	var P, aC, aD, aE, aF, e, Q, aG, aH, aI, s, aJ, aK, R, S, bt int32
	var bu, bv, bw, aL, aM, aN, T, U, V, aO, aP, bx, W, k, X, aQ int32
	var t, aR, aS, Y, by, Z, bz, bA, bB, bC, bD, aT, bE, f, aa, bF int32
	var ab, ac, l int32
	var aU, bG, bH, bI, ad, ae, bJ, bK, u, v, bL, w, aV, bM, bN, bO int64
	var af, ag, bP, bQ, x, y, bR int64
	_ = bq
	n = 0
	aW = m.G0
	b = aW - 16
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 1 {
		A = 32
		goto h
	}
	if uint32(z) < 2 {
		A = 0
		goto h
	}
	m.StepsLeft = c - 1
	aX = Fn1423(m, z, b+8)
	a = m.M
	c = m.StepsLeft
	if aX == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = base.I32_rotl(aY, int32(5))
h:
	ah = -2
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = (ai ^ base.I32_rotl((A^aj)*-1640531527, int32(5))) * -480352335
	if uint32(ak) <= 1 {
		goto n
	}
	i = ak & ah
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if B == 0 {
		ab = n
		ac = n
		goto g
	}
	C = l1 + 16
	aU = *(*int64)(unsafe.Add(a, uint32(C)))
	al = base.I32_wrap_i64(aU) & 255
	am = int32(uint32(i) >> (uint(al) % 32))
	an = 2
	o = B + am<<(uint(an)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	ao = 32 - al
	ap = o + int32(1)<<(uint(ao)%32)<<(uint(an)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D == 0 {
		goto p
	}
	if D&-2 != i {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(ap)))
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if aj != aZ {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if a0 != ai {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a1 != a2 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	w = bH
i:
	g = base.I32_wrap_i64(int64(uint64(w) >> 32))
	q = base.I32_wrap_i64(w)
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if h == 0 {
		goto b
	}
	if q == 0 {
		ab = g
		ac = n
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bd) < 2 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(bf)
	if be == 0 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.StepsLeft = c - 1
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, h, q, 8487296)
	a = m.M
	c = m.StepsLeft
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(bk)
	if bj != 0 {
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bl&1 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
s:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	az = 1
	aA = bn - az
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aA
	aB = 32
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bp != 0 {
		goto t
	}
	r = 0
u:
	if base.B2i32(uint32(r) < 5)|base.B2i32(uint32(int32(uint32(r)>>2)) < uint32(aA)) == 0 {
		goto v
	}
w:
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 1 {
		P = aB
		goto j
	}
	if uint32(O) < 2 {
		P = 0
		goto j
	}
	m.StepsLeft = c - 1
	br = Fn1423(m, O, b+8)
	a = m.M
	c = m.StepsLeft
	if br == 0 {
		goto x
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = base.I32_rotl(bs, int32(5))
j:
	aC = -2
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	aF = (aD ^ base.I32_rotl((P^aE)*-1640531527, int32(5))) * -480352335
	if uint32(aF) <= 1 {
		goto y
	}
	e = aF & aC
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if Q == 0 {
		goto A
	}
	aV = *(*int64)(unsafe.Add(a, uint32(C)))
	aG = base.I32_wrap_i64(aV) & 255
	aH = int32(uint32(e) >> (uint(aG) % 32))
	aI = 2
	s = Q + aH<<(uint(aI)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	aJ = 32 - aG
	aK = s + int32(1)<<(uint(aJ)%32)<<(uint(aI)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if R == 0 {
		goto B
	}
	if R&-2 != e {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(aK)))
	bt = *(*int32)(unsafe.Add(a, uint32(S)))
	if aE != bt {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bu != aD {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bv != bw {
		goto c
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	l = e
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	m.G0 = b + 16
	m.StepsLeft = c
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	l = i
	goto d
m:
	bb = m.G0
	d = bb - 1056
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8524949
	N = d + 32
	m.StepsLeft = c - 1
	Fn3720(m, N, 8452071, d+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	bc = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = c - 1
	Fn973(m, bc, 8631474, d)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = N
	base.Wasm_trap_unreachable()
	for {
	}
n:
	i = ah
	goto o
p:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	w = bG
	goto i
a:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a3)
	aq = -1
	bI = *(*int64)(unsafe.Add(a, uint32(b)))
	ar = o
	F = D
	G = 1
	H = B
	as = am
	at = n
	ad = aU
	ae = bI
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if at != 0 {
		I = b
		j = H
		u = ad
		v = ae
		J = 1
		goto k
	}
	if F == 1 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = F | 1
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = b + 8
	j = a4
	u = bK
	v = ae
	J = 0
k:
	au = (G + as) & int32(int64(aq<<(uint(ao)%32))^int64(aq))
	p = j + au<<2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	if j != 0 {
		goto E
	}
	av = 0
F:
	aw = p + av<<2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if K != 0 {
		goto G
	}
	ax = I
H:
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	bL = *(*int64)(unsafe.Add(a, uint32(ax)))
	w = bL
	goto i
D:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	I = b
	j = H
	u = ad
	v = bJ
	J = 1
	goto k
E:
	av = int32(1) << (uint(32-base.I32_wrap_i64(u)&255) % 32)
	goto F
e:
	ar = p
	F = K
	G = G + 1
	H = j
	as = au
	at = J
	ad = u
	ae = v
	goto C
G:
	if K&-2 != i {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(aw)))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a5 != a6 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if a7 != a8 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a9 != ba {
		goto e
	}
	ax = b + 8
	goto H
b:
	ab = g
	ac = q
	goto g
q:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(bg)
	goto b
r:
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bm + ay
	goto s
t:
	r = az << (uint(aB-bo) % 32)
	goto u
v:
	m.StepsLeft = c - 1
	bq = Fn3768(m, C, int32(uint32(r)>>1))
	a = m.M
	c = m.StepsLeft
	goto w
x:
	bE = m.G0
	f = bE - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8524949
	aa = f + 32
	m.StepsLeft = c - 1
	Fn3720(m, aa, 8452071, f+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	bF = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = c - 1
	Fn973(m, bF, 8631474, f)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = aa
	base.Wasm_trap_unreachable()
	for {
	}
y:
	e = aC
	goto z
A:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	l = e
	goto d
B:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	l = e
	goto d
c:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aL)
	aM = -1
	bO = *(*int64)(unsafe.Add(a, uint32(b)))
	aN = s
	T = R
	U = 1
	V = Q
	aO = aH
	aP = aL
	af = aV
	ag = bO
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aP != 0 {
		W = b
		k = V
		x = af
		y = ag
		X = 1
		goto l
	}
	if T == 1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = T | 1
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	W = b + 8
	k = bx
	x = bQ
	y = ag
	X = 0
l:
	aQ = (U + aO) & int32(int64(aM<<(uint(aJ)%32))^int64(aM))
	t = k + aQ<<2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	if k != 0 {
		goto K
	}
	aR = 0
L:
	aS = t + aR<<2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if Y != 0 {
		goto M
	}
	aT = W
N:
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	bR = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
	l = e
	goto d
J:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	W = b
	k = V
	x = af
	y = bP
	X = 1
	goto l
K:
	aR = int32(1) << (uint(32-base.I32_wrap_i64(x)&255) % 32)
	goto L
f:
	aN = t
	T = Y
	U = U + 1
	V = k
	aO = aQ
	aP = X
	af = x
	ag = y
	goto I
M:
	if Y&-2 != e {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = *(*int32)(unsafe.Add(a, uint32(aS)))
	bz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if by != bz {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bA != bB {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bC != bD {
		goto f
	}
	aT = b + 8
	goto N
}
func Fn5973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cJ, c, aP, I, aQ, aR, aS, aT, aU, aV, y, cK, f, z, cL, U int32
	var aW, cM, aX, aY, cN, V, cO, A, aZ, W, a0, a1, cP, cQ, a2, cR int32
	var cS, cT, cU, n, cV, X, a3, a4, cW, a5, cX, Y, a6, a7, cY, cZ int32
	var a8, a9, c0, J, Z, ba, c1, aa, c2, u, c3, c4, bb, bc, c5, bd int32
	var be, c6, B, c7, ab, C, c8, ac, bf, c9, bg, bh, da, db, dc, e int32
	var q, K, dd, bi, de, ad, ae, bj, bk, df, dg, af, dh, di, h, dj int32
	var i, bl, bm, dk, bn, dl, bo, ag, ah, bp, ai, bq, br, dm, dn, bs int32
	var bt, bu, bv, bw, aj, bx, by, L, bz, bA, N, ak, bB, bC, al, bD int32
	var bE, bF, am, bG, an, ao, ap, do, bH, bI, bJ, bK, bL, dp, bM, bN int32
	var dq, dr, bO, ds, bP, dt, bQ, du, dv, dw, dx, dy, aq, bR, dz, dA int32
	var dB, ar, dC, dD, d, r, bS, bT, dE, s, O, as, bU, P, D, bV int32
	var at, au, bW, bX, bY, av, aw, bZ, b0, Q, dF, b1, ax, dG, b2, b3 int32
	var b4, dH, dI, dJ, b5, dK, b6, dL, dM, dN, dO, dP, ay, b7, dQ, dR int32
	var dS, az, dT, dU, dV, dW, dX, dY, k, dZ, d0, d1, d2, b8, b9, d3 int32
	var ca, cb, aA, l, d4, d5, aB, d6, d7, d8, cc, cd, d9, aC, ea, eb int32
	var ec, ce, R, ed, cf, aD, cg, aE, ch, aF, ci, ee, cj, ck, cl, cm int32
	var j, ef, o, eg, eh, ei, ej, ek, el, em, cn, en, eo, ep, eq, er int32
	var aG, es, et, co, t, eu, ev, ew, ex, ey, aH, cp, ez, eA, cq, cr int32
	var eB, S, eC, E, eD, g, F, eE, aI, cs, eF, ct, cu, eG, aJ, eH int32
	var G, cv, aK, cw, cx, eI, eJ, cy, eK, eL, eM, eN, p, eO, aL, cz int32
	var cA, eP, cB, eQ, aM, cC, cD, eR, eS, cE, cF, eT, T, aN, cG, eU int32
	var aO, eV, v, eW, H, cH, w, cI, x int32
	var eX, eY int64
	_, _, _, _, _, _, _, _, _ = dC, dT, dZ, d0, d1, ed, en, es, eA
	cJ = m.G0
	c = cJ - 32
	m.G0 = c
	if uint32(l2) <= 2 {
		goto z
	}
	if uint32(l2) <= 12 {
		goto A
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 25380908
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c4
	bb = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bb
	if l1 != 0 {
		goto B
	}
	bc = bb
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	if 1073741823 <= uint32(l2) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 12
	B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1312)))
	if 0 < uint32(c7) {
		goto E
	}
	m.StepsLeft = b - 1
	dc = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	e = dc
i:
	if e != 0 {
		goto F
	}
G:
	if e == 0 {
		goto H
	}
	dg = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if dg != 0 {
		goto I
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dZ = 48
	d0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	d1 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k)+48)), base.Ui32(dY<<1)))
	d2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if uint32(d2) < uint32(b8) {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	d3 = *(*int32)(unsafe.Add(a, uint32(b9)+968))
	if d3 != 0 {
		goto a
	}
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	cb = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if cb == -1 {
		goto J
	}
	aA = cb
K:
	if uint32(ca) < uint32(aA) {
		goto a
	}
	l = b9 + 832
	d4 = 5
	d5 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(d5+172)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aB)+112))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+968))
	if d7 != 0 {
		goto a
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	cc = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+2349)) = uint16(cc)
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+2348)) = uint8(cd)
	*(*uint8)(unsafe.Add(a, uint32(l)+2351)) = uint8(cc)
	*(*int64)(unsafe.Add(a, uint32(l)+2340)) = base.I64_extend_i32_u(ca) | base.I64_extend_i32_u(aA)<<32
	if d8 == cd {
		goto L
	}
	ep = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2316)) = uint8(ep)
	eq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3196))))
	if eq != 99 {
		goto a
	}
M:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+3196)), uint32(d4))
	er = *(*int32)(unsafe.Add(a, uint32(l)))
	aG = *(*int32)(unsafe.Add(a, uint32(er)+68))
	es = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aG)+1260)), base.Ui32(int32(2))))
	et = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aG)+1276)), uint32(et))
	m.StepsLeft = b - 1
	Fn7353(m, aG)
	a = m.M
	b = m.StepsLeft
a:
	co = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(co)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	t = e
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25380908
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(c)+20))
	switch ew - 2 {
	case 0:
		goto N
	case 1:
		goto O
	default:
		x = t
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return x
n:
	m.StepsLeft = b - 1
	Fn1062(m, l1)
	a = m.M
	b = m.StepsLeft
	x = cI
	goto c
d:
	if l1 == 0 {
		x = w
		goto c
	}
	cI = w
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l2
	cH = l2 << 1
	if cH == 0 {
		w = H
		goto d
	}
	base.MemoryCopy(m, H+8, l1, cH)
	w = H
	goto d
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1312)))
	if eD != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	eV = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	v = eV
k:
	if v == 0 {
		goto Q
	}
	eW = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(eW))
	H = v
	goto o
R:
	cr = 0
	eB = m.G0
	S = eB - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(S))) = cr
	m.StepsLeft = b - 1
	eC = Fn10873(m, 8584077, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = eC
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cq = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[20])))
	if cq == 0 {
		goto b
	}
	w = cq
	goto d
z:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l2 == 0 {
		goto S
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[21])))
	if l2 == 1 {
		goto T
	}
	if 127 < uint32(I) {
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[22]))))
	if aR == 255 {
		goto b
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if 127 < uint32(aS) {
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[22]))))
	if aT == 255 {
		goto b
	}
	aU = aQ + aR<<8 + aT<<2
U:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 0 {
		goto b
	}
	cI = aV
	goto n
T:
	if 255 < uint32(I) {
		goto b
	}
	aU = aQ + I<<2 + 16384
	goto U
A:
	if uint32(l2) <= 4 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1312)))
	if cK != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	c2 = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	u = c2
l:
	if u == 0 {
		goto W
	}
	c3 = 208
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u))), uint32(c3))
	H = u
	goto o
V:
	f = y + 1448
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	aW = U + 40
	if uint32(aW) <= uint32(cL) {
		goto X
	}
	V = 2
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	aZ = Fn3680(m, A)
	a = m.M
	b = m.StepsLeft
	if aZ == 99 {
		goto Y
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if cR != 0 {
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, cS+832, aZ)
	a = m.M
	b = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, _consts[31]))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cO+cT))))
	if cU != 1 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	a3 = X + 8
	a4 = X + 40
	if uint32(a4) <= uint32(cV) {
		goto Z
	}
	m.StepsLeft = b - 1
	cX = Fn3680(m, n)
	a = m.M
	b = m.StepsLeft
	if cX != 99 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	a6 = Y + 8
	a7 = Y + 40
	cY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(cY) < uint32(a7) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	*(*int32)(unsafe.Add(a, uint32(Y))) = V | f
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a8 = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a8
	if a8 != 200 {
		J = a6
		goto f
	}
	a9 = a6
aa:
	Z = n
	ba = a9
ab:
	c1 = *(*int32)(unsafe.Add(a, uint32(Z)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(Z)+156)) = f
	aa = ba
p:
	u = aa
	goto l
X:
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	*(*int32)(unsafe.Add(a, uint32(U))) = f | 2
	cM = *(*int32)(unsafe.Add(a, uint32(y)+1464))
	aX = cM + 1
	*(*int32)(unsafe.Add(a, uint32(y)+1464)) = aX
	aY = U + 8
	if aX != 200 {
		u = aY
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(z)+156))
	*(*int32)(unsafe.Add(a, uint32(y)+1456)) = cN
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = f
	u = aY
	goto l
f:
	aa = J
	goto p
Y:
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	a0 = W + 8
	a1 = W + 40
	cP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(cP) < uint32(a1) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	*(*int32)(unsafe.Add(a, uint32(W))) = V | f
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a2 = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a2
	if a2 != 200 {
		J = a0
		goto f
	}
	Z = A
	ba = a0
	goto ab
ac:
	aa = 0
	goto p
e:
	m.StepsLeft = b - 1
	c0 = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	J = c0
	goto f
Z:
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	*(*int32)(unsafe.Add(a, uint32(X))) = V | f
	cW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a5 = cW + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a5
	if a5 == 200 {
		a9 = a3
		goto aa
	}
	J = a3
	goto f
W:
	w = 0
	goto d
B:
	bc = l1
	goto C
D:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c5 + bd
	be = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, be, bd)
	a = m.M
	b = m.StepsLeft
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c6 - 1
	t = be
	goto j
E:
	ab = B + 1448
	C = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	bf = ac + 24
	if !(uint32(bf) <= uint32(c8)) {
		m.StepsLeft = b - 1
		db = Fn3395(m, l0, 2, 44, 16, ab)
		a = m.M
		b = m.StepsLeft
		e = db
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab | 2
	c9 = *(*int32)(unsafe.Add(a, uint32(B)+1464))
	bg = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(B)+1464)) = bg
	bh = ac + 8
	if bg != 200 {
		e = bh
		goto i
	}
	da = *(*int32)(unsafe.Add(a, uint32(C)+156))
	*(*int32)(unsafe.Add(a, uint32(B)+1456)) = da
	*(*int32)(unsafe.Add(a, uint32(C)+156)) = ab
	e = bh
	goto i
q:
	m.StepsLeft = b - 1
	Fn6691(m, 8467171)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	q = *(*int32)(unsafe.Add(a, uint32(c+24)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	dd = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dd|base.B2i32(bi != 1) == 0 {
		goto ad
	}
	if bi == 3 {
		goto ae
	}
	bj = 16
af:
	bk = bj
ag:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(bk))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	df = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = df
	goto G
ad:
	if K < 0 {
		goto q
	}
	de = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ad = K << 1
	m.StepsLeft = b - 1
	ae = Fn1061(m, ad)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto q
	}
	if ad != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	bk = 16
	goto ag
ah:
	base.MemoryCopy(m, ae, de, ad)
	goto ai
ae:
	bj = 4112
	goto af
H:
	t = 0
	goto j
I:
	af = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(af)+8))
	switch dh - 2 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
		goto a
	}
r:
	dV = 1040
	dW = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(dV))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	t = dW
	goto j
ak:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	r = d + 868
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+872))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+876))
	if bT == dE {
		goto al
	}
	b1 = bT
am:
	ax = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+872)) = ax
	if ax == 0 {
		goto R
	}
	dG = *(*int32)(unsafe.Add(a, uint32(r)))
	b2 = dG + ax<<3
	b3 = 8
	b4 = bS - b3
	*(*int32)(unsafe.Add(a, uint32(b2-4))) = b4
	*(*int32)(unsafe.Add(a, uint32(b2-b3))) = e
	dH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4)))))
	if 1 < uint32(dH) {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bS-4)))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+64))
	b5 = dI + dJ + 8
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = b5
	dK = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if uint32(b5) <= uint32(dK<<3) {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+144))
	dL = *(*int32)(unsafe.Add(a, uint32(b6)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+968))
	if dM == 3 {
		goto s
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if dN != 99 {
		goto s
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ay = dP - 1
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(b7) <= uint32(ay) {
		goto an
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+ay<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(d))) = dR - -1048576
	dS = *(*int32)(unsafe.Add(a, uint32(b6)))
	az = *(*int32)(unsafe.Add(a, uint32(dS)+68))
	dT = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(az)+1260)), base.Ui32(int32(1))))
	dU = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(az)+1276)), uint32(dU))
	m.StepsLeft = b - 1
	Fn7353(m, az)
	a = m.M
	b = m.StepsLeft
s:
	goto a
aj:
	di = *(*int32)(unsafe.Add(a, uint32(af)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dj = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dj
	i = h + 40
	bl = c + 28
	bm = 0
	dk = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ag = 32 - bo
	ah = int32(1) << (uint(ag) % 32)
	bp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bp != 0 {
		goto ao
	}
	ai = bm
ap:
	if uint32(int32(uint32(ai*3)>>2)) <= uint32(bn+dl) {
		goto aq
	}
	bu = bo
	bv = ag
	bw = ah
	aj = bp
ar:
	bx = -2
	by = dk * -480352335
	if uint32(by) <= 1 {
		goto as
	}
	L = by & bx
at:
	bz = int32(uint32(L) >> (uint(bu) % 32))
	bA = 2
	N = aj + bz<<(uint(bA)%32)
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(ak) < uint32(bA) {
		goto au
	}
	bC = -1
	al = 1
	bD = N
	bE = bz
	bF = ak
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF | am
	bG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = (al + bE) & int32(int64(bC<<(uint(bv)%32))^int64(bC))
	ao = bG + an<<2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(am) < uint32(ap) {
		al = al + am
		bD = ao
		bE = an
		bF = ap
		goto av
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bH = 2
	bI = ao
	bJ = ap
	bK = bG + int32(1)<<(uint(32-do)%32)<<(uint(bH)%32) + an<<(uint(bH)%32)
aw:
	bL = 1
	if bJ == bL {
		goto ax
	}
	bN = L
ay:
	*(*int32)(unsafe.Add(a, uint32(bI))) = bN
	dq = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dr + 1
	bO = bL
az:
	if bO == 0 {
		goto r
	}
	ds = *(*int32)(unsafe.Add(a, uint32(h)+64))
	bP = ds + di<<1
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = bP
	dt = *(*int32)(unsafe.Add(a, uint32(h)+148))
	if uint32(bP) <= uint32(dt<<3) {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+144))
	du = *(*int32)(unsafe.Add(a, uint32(bQ)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+968))
	if dv == 3 {
		goto t
	}
	dw = *(*int32)(unsafe.Add(a, uint32(h)+204))
	if dw != 99 {
		goto t
	}
	dx = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aq = dy - 1
	bR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(bR) <= uint32(aq) {
		goto aA
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+aq<<2)))
	*(*int32)(unsafe.Add(a, uint32(h)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(h))) = dA - -1048576
	dB = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ar = *(*int32)(unsafe.Add(a, uint32(dB)+68))
	dC = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ar)+1260)), base.Ui32(int32(1))))
	dD = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ar)+1276)), uint32(dD))
	m.StepsLeft = b - 1
	Fn7353(m, ar)
	a = m.M
	b = m.StepsLeft
t:
	goto a
ao:
	ai = ah
	goto ap
aq:
	bq = 2
	if uint32(bn) < uint32(int32(uint32(ai)>>(uint(bq)%32))) {
		goto aB
	}
	br = ah
aC:
	m.StepsLeft = b - 1
	dm = Fn1135(m, i, br)
	a = m.M
	b = m.StepsLeft
	if dm == 2 {
		bO = bm
		goto az
	}
	dn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bt = 32 - bs
	bu = bs
	bv = bt
	bw = int32(1) << (uint(bt) % 32)
	aj = dn
	goto ar
aB:
	br = bq << (uint(ag) % 32)
	goto aC
as:
	L = bx
	goto at
au:
	if aj != 0 {
		goto aD
	}
	bB = 0
aE:
	bI = N
	bJ = ak
	bK = N + bB<<2
	goto aw
aD:
	bB = bw
	goto aE
ax:
	dp = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dp - bM
	bN = L | bM
	goto ay
aA:
	m.StepsLeft = b - 1
	Fn10874(m, aq, bR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
al:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == d+880 {
		P = 16
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if O == 0 {
		P = 1
		goto u
	}
	if 134217727 < uint32(O) {
		goto aF
	}
	as = 1
	bU = O << 4
	P = O<<(uint(as)%32) | base.B2i32(7 < uint32(as<<(uint(0-base.I32_clz(bU-as))%32)-bU))
u:
	m.StepsLeft = b - 1
	D = Fn1061(m, P<<3)
	a = m.M
	b = m.StepsLeft
	if d+880 == s {
		goto aG
	}
	if D == 0 {
		goto aH
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bY != 0 {
		goto aI
	}
aJ:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	Q = 1
m:
	if Q == 0 {
		goto r
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+872))
	b1 = dF
	goto am
aF:
	Q = 0
	goto m
aG:
	if D == 0 {
		goto aK
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bV == 0 {
		goto v
	}
	at = D
	au = s
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(at))) = eX
	bW = 8
	bX = au + bW
	if uint32(bX) < uint32(s+bV<<3) {
		at = at + bW
		au = bX
		goto aL
	}
	goto v
aK:
	Q = 0
	goto m
aH:
	Q = 0
	goto m
aI:
	av = D
	aw = s
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(av))) = eY
	bZ = 8
	b0 = aw + bZ
	if uint32(b0) < uint32(s+bY<<3) {
		av = av + bZ
		aw = b0
		goto aM
	}
	goto aJ
an:
	m.StepsLeft = b - 1
	Fn10874(m, ay, b7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aA = b8
	goto K
L:
	d9 = *(*int32)(unsafe.Add(a, uint32(l)))
	aC = *(*int32)(unsafe.Add(a, uint32(d9)+68))
	if aC != aB {
		goto w
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aB)+112))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+968))
	if eb&-2 == 2 {
		goto w
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(ec)+3668)) = uint8(ce)
	R = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	ed = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(R)+4020)), base.Ui32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(R)+944))
	if cf == 0 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(R)+940))
	cg = cf << 2
	aE = cg - 4
	ch = 28
	if aE&ch != ch {
		goto aN
	}
	cm = aD
aO:
	if uint32(aE) < 28 {
		goto x
	}
	j = cm
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(j)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(ef)+2316)) = uint8(o)
	eg = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*uint8)(unsafe.Add(a, uint32(eg)+2316)) = uint8(o)
	eh = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*uint8)(unsafe.Add(a, uint32(eh)+2316)) = uint8(o)
	ei = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*uint8)(unsafe.Add(a, uint32(ei)+2316)) = uint8(o)
	ej = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*uint8)(unsafe.Add(a, uint32(ej)+2316)) = uint8(o)
	ek = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*uint8)(unsafe.Add(a, uint32(ek)+2316)) = uint8(o)
	el = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*uint8)(unsafe.Add(a, uint32(el)+2316)) = uint8(o)
	em = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*uint8)(unsafe.Add(a, uint32(em)+2316)) = uint8(o)
	cn = j + 32
	if cn != aD+cg {
		j = cn
		goto aP
	}
x:
	en = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(R)+4020)), base.Ui32(int32(1))))
	eo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3196))))
	if eo == 99 {
		goto M
	}
	goto a
w:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	aF = aD
	ci = 0 - (int32(uint32(aE)>>2)+1)&7
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aF)))
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(ee)+2316)) = uint8(cj)
	ck = aF + 4
	cl = ci + cj
	if cl != 0 {
		aF = ck
		ci = cl
		goto aQ
	}
	cm = ck
	goto aO
O:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = ey - 8
	cp = 1
	ez = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aH))), base.Ui32(cp)))
	if ez != cp {
		x = t
		goto c
	}
	eA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)))))
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	x = t
	goto c
N:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn1062(m, ex)
	a = m.M
	b = m.StepsLeft
	x = t
	goto c
P:
	g = E + 1448
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(F)))
	cs = aI + 24
	if uint32(cs) <= uint32(eE) {
		goto aR
	}
	aJ = 2
	eH = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	cv = Fn3680(m, G)
	a = m.M
	b = m.StepsLeft
	if cv == 99 {
		goto aS
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if eK != 0 {
		goto g
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, eL+832, cv)
	a = m.M
	b = m.StepsLeft
	eM = *(*int32)(unsafe.Add(a, _consts[31]))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eH+eM))))
	if eN != 1 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	cz = aL + 8
	cA = aL + 24
	if uint32(cA) <= uint32(eO) {
		goto aT
	}
	m.StepsLeft = b - 1
	eQ = Fn3680(m, p)
	a = m.M
	b = m.StepsLeft
	if eQ != 99 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	cC = aM + 8
	cD = aM + 24
	eR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(eR) < uint32(cD) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cD
	*(*int32)(unsafe.Add(a, uint32(aM))) = aJ | g
	eS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cE = eS + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cE
	if cE != 200 {
		T = cC
		goto h
	}
	cF = cC
aU:
	aN = p
	cG = cF
aV:
	eU = *(*int32)(unsafe.Add(a, uint32(aN)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = eU
	*(*int32)(unsafe.Add(a, uint32(aN)+156)) = g
	aO = cG
y:
	v = aO
	goto k
aR:
	*(*int32)(unsafe.Add(a, uint32(F))) = cs
	*(*int32)(unsafe.Add(a, uint32(aI))) = g | 2
	eF = *(*int32)(unsafe.Add(a, uint32(E)+1464))
	ct = eF + 1
	*(*int32)(unsafe.Add(a, uint32(E)+1464)) = ct
	cu = aI + 8
	if ct != 200 {
		v = cu
		goto k
	}
	eG = *(*int32)(unsafe.Add(a, uint32(F)+156))
	*(*int32)(unsafe.Add(a, uint32(E)+1456)) = eG
	*(*int32)(unsafe.Add(a, uint32(F)+156)) = g
	v = cu
	goto k
h:
	aO = T
	goto y
aS:
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	cw = aK + 8
	cx = aK + 24
	eI = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if uint32(eI) < uint32(cx) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cx
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ | g
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cy = eJ + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cy
	if cy != 200 {
		T = cw
		goto h
	}
	aN = G
	cG = cw
	goto aV
aW:
	aO = 0
	goto y
g:
	m.StepsLeft = b - 1
	eT = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	T = eT
	goto h
aT:
	*(*int32)(unsafe.Add(a, uint32(p))) = cA
	*(*int32)(unsafe.Add(a, uint32(aL))) = aJ | g
	eP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cB = eP + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cB
	if cB == 200 {
		cF = cz
		goto aU
	}
	T = cz
	goto h
Q:
	w = 0
	goto d
}
func Fn5974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cG, c, aO, aP, T, aQ, aR, aS, aT, aU, y, cH, f, z, cI, U int32
	var aV, cJ, aW, aX, cK, V, cL, A, aY, W, aZ, a0, cM, cN, a1, cO int32
	var cP, cQ, cR, n, cS, X, a2, a3, cT, a4, cU, Y, a5, a6, cV, cW int32
	var a7, a8, cX, J, Z, a9, cY, aa, cZ, u, c0, c1, ba, c2, bb, bc int32
	var c3, B, c4, ab, C, c5, ac, bd, c6, be, bf, c7, c8, c9, e, q int32
	var D, da, bg, db, ad, bh, bi, dc, dd, ae, de, df, h, dg, i, bj int32
	var bk, dh, bl, di, bm, af, ag, bn, ah, bo, bp, dj, dk, bq, br, bs int32
	var bt, bu, ai, bv, bw, K, bx, by, L, aj, bz, bA, ak, bB, bC, bD int32
	var al, bE, am, an, ao, dl, bF, bG, bH, bI, bJ, dm, bK, bL, dn, do int32
	var bM, dp, bN, dq, bO, dr, ds, dt, du, dv, ap, bP, dw, dx, dy, aq int32
	var dz, dA, d, r, bQ, bR, dB, s, N, ar, bS, O, E, bT, as, at int32
	var bU, bV, bW, au, av, bX, bY, P, dC, bZ, aw, dD, b0, b1, b2, dE int32
	var dF, dG, b3, dH, b4, dI, dJ, dK, dL, dM, ax, b5, dN, dO, dP, ay int32
	var dQ, dR, dS, dT, dU, dV, k, dW, dX, dY, dZ, b6, b7, d0, b8, b9 int32
	var az, l, d1, d2, aA, d3, d4, d5, ca, cb, d6, aB, d7, d8, d9, cc int32
	var Q, ea, cd, aC, ce, aD, cf, aE, cg, eb, ch, ci, cj, ck, j, ec int32
	var o, ed, ee, ef, eg, eh, ei, ej, cl, ek, el, em, en, eo, aF, ep int32
	var eq, cm, t, er, es, et, eu, ev, aG, cn, ew, ex, co, cp, ey, R int32
	var ez, F, eA, g, G, eB, aH, cq, eC, cr, cs, eD, aI, eE, H, ct int32
	var aJ, cu, cv, eF, eG, cw, eH, eI, eJ, eK, p, eL, aK, cx, cy, eM int32
	var cz, eN, aL, cA, cB, eO, eP, cC, cD, eQ, S, aM, cE, eR, aN, eS int32
	var v, eT, I, w, cF, x int32
	var eU, eV int64
	_, _, _, _, _, _, _, _, _ = dz, dQ, dW, dX, dY, ea, ek, ep, ex
	cG = m.G0
	c = cG - 32
	m.G0 = c
	if uint32(l2) <= 2 {
		goto y
	}
	if uint32(l2) <= 24 {
		goto z
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = 25380888
	if l1 != 0 {
		goto A
	}
	ba = 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	if 1073741823 <= uint32(l2) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 12
	B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1312)))
	if 0 < uint32(c4) {
		goto D
	}
	m.StepsLeft = b - 1
	c9 = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	e = c9
i:
	if e != 0 {
		goto E
	}
F:
	if e == 0 {
		goto G
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if dd != 0 {
		goto H
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dW = 48
	dX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	dY = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k)+48)), base.Ui32(dV)))
	dZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if uint32(dZ) < uint32(b6) {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	d0 = *(*int32)(unsafe.Add(a, uint32(b7)+968))
	if d0 != 0 {
		goto a
	}
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if b9 == -1 {
		goto I
	}
	az = b9
J:
	if uint32(b8) < uint32(az) {
		goto a
	}
	l = b7 + 832
	d1 = 5
	d2 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(d2+172)))
	d3 = *(*int32)(unsafe.Add(a, uint32(aA)+112))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+968))
	if d4 != 0 {
		goto a
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	ca = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+2349)) = uint16(ca)
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+2348)) = uint8(cb)
	*(*uint8)(unsafe.Add(a, uint32(l)+2351)) = uint8(ca)
	*(*int64)(unsafe.Add(a, uint32(l)+2340)) = base.I64_extend_i32_u(b8) | base.I64_extend_i32_u(az)<<32
	if d5 == cb {
		goto K
	}
	em = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2316)) = uint8(em)
	en = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3196))))
	if en != 99 {
		goto a
	}
L:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+3196)), uint32(d1))
	eo = *(*int32)(unsafe.Add(a, uint32(l)))
	aF = *(*int32)(unsafe.Add(a, uint32(eo)+68))
	ep = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aF)+1260)), base.Ui32(int32(2))))
	eq = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aF)+1276)), uint32(eq))
	m.StepsLeft = b - 1
	Fn7353(m, aF)
	a = m.M
	b = m.StepsLeft
a:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(cm)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	t = e
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25380888
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	es = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(er))) = es
	et = *(*int32)(unsafe.Add(a, uint32(c)+20))
	switch et - 2 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		x = t
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return x
n:
	m.StepsLeft = b - 1
	Fn1062(m, l1)
	a = m.M
	b = m.StepsLeft
	x = cF
	goto c
d:
	if l1 == 0 {
		x = w
		goto c
	}
	cF = w
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l2
	if l2 == 0 {
		w = I
		goto d
	}
	base.MemoryCopy(m, I+8, l1, l2)
	w = I
	goto d
b:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1312)))
	if eA != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	eS = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	v = eS
k:
	if v == 0 {
		goto P
	}
	eT = 1104
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(eT))
	I = v
	goto o
Q:
	cp = 0
	ey = m.G0
	R = ey - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(R))) = cp
	m.StepsLeft = b - 1
	ez = Fn10873(m, 8584077, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = ez
	base.Wasm_trap_unreachable()
	for {
	}
R:
	co = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[20])))
	if co == 0 {
		goto b
	}
	w = co
	goto d
y:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l2 == 0 {
		goto R
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[21])))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l2 == 1 {
		goto S
	}
	if base.I32_extend8_s(T) < 0 {
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[22]))))
	if aQ == 255 {
		goto b
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if aR < 0 {
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[22]))))
	if aS == 255 {
		goto b
	}
	aT = aP + aQ<<8 + aS<<2
T:
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU == 0 {
		goto b
	}
	cF = aU
	goto n
S:
	aT = aP + T<<2 + 16384
	goto T
z:
	if uint32(l2) <= 8 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1312)))
	if cH != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	cZ = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	u = cZ
l:
	if u == 0 {
		goto V
	}
	c0 = 1232
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u))), uint32(c0))
	I = u
	goto o
U:
	f = y + 1448
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	aV = U + 40
	if uint32(aV) <= uint32(cI) {
		goto W
	}
	V = 2
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	aY = Fn3680(m, A)
	a = m.M
	b = m.StepsLeft
	if aY == 99 {
		goto X
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if cO != 0 {
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, cP+832, aY)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, _consts[31]))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cL+cQ))))
	if cR != 1 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	a2 = X + 8
	a3 = X + 40
	if uint32(a3) <= uint32(cS) {
		goto Y
	}
	m.StepsLeft = b - 1
	cU = Fn3680(m, n)
	a = m.M
	b = m.StepsLeft
	if cU != 99 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	a5 = Y + 8
	a6 = Y + 40
	cV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(cV) < uint32(a6) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	*(*int32)(unsafe.Add(a, uint32(Y))) = V | f
	cW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a7 = cW + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a7
	if a7 != 200 {
		J = a5
		goto f
	}
	a8 = a5
Z:
	Z = n
	a9 = a8
aa:
	cY = *(*int32)(unsafe.Add(a, uint32(Z)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(Z)+156)) = f
	aa = a9
p:
	u = aa
	goto l
W:
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	*(*int32)(unsafe.Add(a, uint32(U))) = f | 2
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+1464))
	aW = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(y)+1464)) = aW
	aX = U + 8
	if aW != 200 {
		u = aX
		goto l
	}
	cK = *(*int32)(unsafe.Add(a, uint32(z)+156))
	*(*int32)(unsafe.Add(a, uint32(y)+1456)) = cK
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = f
	u = aX
	goto l
f:
	aa = J
	goto p
X:
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = W + 8
	a0 = W + 40
	cM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(cM) < uint32(a0) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	*(*int32)(unsafe.Add(a, uint32(W))) = V | f
	cN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a1 = cN + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a1
	if a1 != 200 {
		J = aZ
		goto f
	}
	Z = A
	a9 = aZ
	goto aa
ab:
	aa = 0
	goto p
e:
	m.StepsLeft = b - 1
	cX = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	J = cX
	goto f
Y:
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	*(*int32)(unsafe.Add(a, uint32(X))) = V | f
	cT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = cT + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a4
	if a4 == 200 {
		a8 = a2
		goto Z
	}
	J = a2
	goto f
V:
	w = 0
	goto d
A:
	ba = l1
	goto B
C:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c2 + bb
	bc = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, bc, bb)
	a = m.M
	b = m.StepsLeft
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c3 - 1
	t = bc
	goto j
D:
	ab = B + 1448
	C = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	bd = ac + 24
	if !(uint32(bd) <= uint32(c5)) {
		m.StepsLeft = b - 1
		c8 = Fn3395(m, l0, 2, 44, 16, ab)
		a = m.M
		b = m.StepsLeft
		e = c8
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab | 2
	c6 = *(*int32)(unsafe.Add(a, uint32(B)+1464))
	be = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(B)+1464)) = be
	bf = ac + 8
	if be != 200 {
		e = bf
		goto i
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+156))
	*(*int32)(unsafe.Add(a, uint32(B)+1456)) = c7
	*(*int32)(unsafe.Add(a, uint32(C)+156)) = ab
	e = bf
	goto i
ac:
	m.StepsLeft = b - 1
	Fn6691(m, 8467171)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	q = *(*int32)(unsafe.Add(a, uint32(c+24)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	da = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	bg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if da|base.B2i32(bg != 1) == 0 {
		goto ad
	}
	if bg == 3 {
		goto ae
	}
	bh = 1040
af:
	bi = bh
ag:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(bi))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	dc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dc
	goto F
ad:
	db = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	ad = Fn1061(m, D)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto ac
	}
	if D != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	bi = 1040
	goto ag
ah:
	base.MemoryCopy(m, ad, db, D)
	goto ai
ae:
	bh = 5136
	goto af
G:
	t = 0
	goto j
H:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	de = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	switch de - 2 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
		goto a
	}
q:
	dS = 1040
	dT = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(dS))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	t = dT
	goto j
ak:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	r = d + 868
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+872))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+876))
	if bR == dB {
		goto al
	}
	bZ = bR
am:
	aw = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+872)) = aw
	if aw == 0 {
		goto Q
	}
	dD = *(*int32)(unsafe.Add(a, uint32(r)))
	b0 = dD + aw<<3
	b1 = 8
	b2 = bQ - b1
	*(*int32)(unsafe.Add(a, uint32(b0-4))) = b2
	*(*int32)(unsafe.Add(a, uint32(b0-b1))) = e
	dE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b2)))))
	if 1 < uint32(dE) {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bQ-4)))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+64))
	b3 = dF + dG + 8
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = b3
	dH = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if uint32(b3) <= uint32(dH<<3) {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+144))
	dI = *(*int32)(unsafe.Add(a, uint32(b4)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+968))
	if dJ == 3 {
		goto r
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if dK != 99 {
		goto r
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ax = dM - 1
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(b5) <= uint32(ax) {
		goto an
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+ax<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(d))) = dO - -1048576
	dP = *(*int32)(unsafe.Add(a, uint32(b4)))
	ay = *(*int32)(unsafe.Add(a, uint32(dP)+68))
	dQ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ay)+1260)), base.Ui32(int32(1))))
	dR = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ay)+1276)), uint32(dR))
	m.StepsLeft = b - 1
	Fn7353(m, ay)
	a = m.M
	b = m.StepsLeft
r:
	goto a
aj:
	df = *(*int32)(unsafe.Add(a, uint32(ae)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dg = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dg
	i = h + 40
	bj = c + 28
	bk = 0
	dh = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	di = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	af = 32 - bm
	ag = int32(1) << (uint(af) % 32)
	bn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bn != 0 {
		goto ao
	}
	ah = bk
ap:
	if uint32(int32(uint32(ah*3)>>2)) <= uint32(bl+di) {
		goto aq
	}
	bs = bm
	bt = af
	bu = ag
	ai = bn
ar:
	bv = -2
	bw = dh * -480352335
	if uint32(bw) <= 1 {
		goto as
	}
	K = bw & bv
at:
	bx = int32(uint32(K) >> (uint(bs) % 32))
	by = 2
	L = ai + bx<<(uint(by)%32)
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(aj) < uint32(by) {
		goto au
	}
	bA = -1
	ak = 1
	bB = L
	bC = bx
	bD = aj
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD | al
	bE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	am = (ak + bC) & int32(int64(bA<<(uint(bt)%32))^int64(bA))
	an = bE + am<<2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(al) < uint32(ao) {
		ak = ak + al
		bB = an
		bC = am
		bD = ao
		goto av
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bF = 2
	bG = an
	bH = ao
	bI = bE + int32(1)<<(uint(32-dl)%32)<<(uint(bF)%32) + am<<(uint(bF)%32)
aw:
	bJ = 1
	if bH == bJ {
		goto ax
	}
	bL = K
ay:
	*(*int32)(unsafe.Add(a, uint32(bG))) = bL
	dn = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = do + 1
	bM = bJ
az:
	if bM == 0 {
		goto q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(h)+64))
	bN = dp + df
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = bN
	dq = *(*int32)(unsafe.Add(a, uint32(h)+148))
	if uint32(bN) <= uint32(dq<<3) {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)+144))
	dr = *(*int32)(unsafe.Add(a, uint32(bO)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+968))
	if ds == 3 {
		goto s
	}
	dt = *(*int32)(unsafe.Add(a, uint32(h)+204))
	if dt != 99 {
		goto s
	}
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ap = dv - 1
	bP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(bP) <= uint32(ap) {
		goto aA
	}
	dw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(dw+ap<<2)))
	*(*int32)(unsafe.Add(a, uint32(h)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(h))) = dx - -1048576
	dy = *(*int32)(unsafe.Add(a, uint32(bO)))
	aq = *(*int32)(unsafe.Add(a, uint32(dy)+68))
	dz = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aq)+1260)), base.Ui32(int32(1))))
	dA = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aq)+1276)), uint32(dA))
	m.StepsLeft = b - 1
	Fn7353(m, aq)
	a = m.M
	b = m.StepsLeft
s:
	goto a
ao:
	ah = ag
	goto ap
aq:
	bo = 2
	if uint32(bl) < uint32(int32(uint32(ah)>>(uint(bo)%32))) {
		goto aB
	}
	bp = ag
aC:
	m.StepsLeft = b - 1
	dj = Fn1135(m, i, bp)
	a = m.M
	b = m.StepsLeft
	if dj == 2 {
		bM = bk
		goto az
	}
	dk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	br = 32 - bq
	bs = bq
	bt = br
	bu = int32(1) << (uint(br) % 32)
	ai = dk
	goto ar
aB:
	bp = bo << (uint(af) % 32)
	goto aC
as:
	K = bv
	goto at
au:
	if ai != 0 {
		goto aD
	}
	bz = 0
aE:
	bG = L
	bH = aj
	bI = L + bz<<2
	goto aw
aD:
	bz = bu
	goto aE
ax:
	dm = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dm - bK
	bL = K | bK
	goto ay
aA:
	m.StepsLeft = b - 1
	Fn10874(m, ap, bP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
al:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == d+880 {
		O = 16
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if N == 0 {
		O = 1
		goto t
	}
	if 134217727 < uint32(N) {
		goto aF
	}
	ar = 1
	bS = N << 4
	O = N<<(uint(ar)%32) | base.B2i32(7 < uint32(ar<<(uint(0-base.I32_clz(bS-ar))%32)-bS))
t:
	m.StepsLeft = b - 1
	E = Fn1061(m, O<<3)
	a = m.M
	b = m.StepsLeft
	if d+880 == s {
		goto aG
	}
	if E == 0 {
		goto aH
	}
	bW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bW != 0 {
		goto aI
	}
aJ:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
u:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	P = 1
m:
	if P == 0 {
		goto q
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+872))
	bZ = dC
	goto am
aF:
	P = 0
	goto m
aG:
	if E == 0 {
		goto aK
	}
	bT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bT == 0 {
		goto u
	}
	as = E
	at = s
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(as))) = eU
	bU = 8
	bV = at + bU
	if uint32(bV) < uint32(s+bT<<3) {
		as = as + bU
		at = bV
		goto aL
	}
	goto u
aK:
	P = 0
	goto m
aH:
	P = 0
	goto m
aI:
	au = E
	av = s
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(au))) = eV
	bX = 8
	bY = av + bX
	if uint32(bY) < uint32(s+bW<<3) {
		au = au + bX
		av = bY
		goto aM
	}
	goto aJ
an:
	m.StepsLeft = b - 1
	Fn10874(m, ax, b5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	az = b6
	goto J
K:
	d6 = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = *(*int32)(unsafe.Add(a, uint32(d6)+68))
	if aB != aA {
		goto v
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aA)+112))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+968))
	if d8&-2 == 2 {
		goto v
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aB)+112))
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(d9)+3668)) = uint8(cc)
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+112))
	ea = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(Q)+4020)), base.Ui32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(Q)+944))
	if cd == 0 {
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+940))
	ce = cd << 2
	aD = ce - 4
	cf = 28
	if aD&cf != cf {
		goto aN
	}
	ck = aC
aO:
	if uint32(aD) < 28 {
		goto w
	}
	j = ck
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = *(*int32)(unsafe.Add(a, uint32(j)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(ec)+2316)) = uint8(o)
	ed = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*uint8)(unsafe.Add(a, uint32(ed)+2316)) = uint8(o)
	ee = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*uint8)(unsafe.Add(a, uint32(ee)+2316)) = uint8(o)
	ef = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*uint8)(unsafe.Add(a, uint32(ef)+2316)) = uint8(o)
	eg = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*uint8)(unsafe.Add(a, uint32(eg)+2316)) = uint8(o)
	eh = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*uint8)(unsafe.Add(a, uint32(eh)+2316)) = uint8(o)
	ei = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*uint8)(unsafe.Add(a, uint32(ei)+2316)) = uint8(o)
	ej = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*uint8)(unsafe.Add(a, uint32(ej)+2316)) = uint8(o)
	cl = j + 32
	if cl != aC+ce {
		j = cl
		goto aP
	}
w:
	ek = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Q)+4020)), base.Ui32(int32(1))))
	el = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3196))))
	if el == 99 {
		goto L
	}
	goto a
v:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	aE = aC
	cg = 0 - (int32(uint32(aD)>>2)+1)&7
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aE)))
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(eb)+2316)) = uint8(ch)
	ci = aE + 4
	cj = cg + ch
	if cj != 0 {
		aE = ci
		cg = cj
		goto aQ
	}
	ck = ci
	goto aO
N:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = ev - 8
	cn = 1
	ew = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aG))), base.Ui32(cn)))
	if ew != cn {
		x = t
		goto c
	}
	ex = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)))))
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	x = t
	goto c
M:
	eu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn1062(m, eu)
	a = m.M
	b = m.StepsLeft
	x = t
	goto c
O:
	g = F + 1448
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	cq = aH + 24
	if uint32(cq) <= uint32(eB) {
		goto aR
	}
	aI = 2
	eE = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	ct = Fn3680(m, H)
	a = m.M
	b = m.StepsLeft
	if ct == 99 {
		goto aS
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if eH != 0 {
		goto g
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, eI+832, ct)
	a = m.M
	b = m.StepsLeft
	eJ = *(*int32)(unsafe.Add(a, _consts[31]))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eE+eJ))))
	if eK != 1 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	cx = aK + 8
	cy = aK + 24
	if uint32(cy) <= uint32(eL) {
		goto aT
	}
	m.StepsLeft = b - 1
	eN = Fn3680(m, p)
	a = m.M
	b = m.StepsLeft
	if eN != 99 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	cA = aL + 8
	cB = aL + 24
	eO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(eO) < uint32(cB) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cB
	*(*int32)(unsafe.Add(a, uint32(aL))) = aI | g
	eP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cC = eP + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cC
	if cC != 200 {
		S = cA
		goto h
	}
	cD = cA
aU:
	aM = p
	cE = cD
aV:
	eR = *(*int32)(unsafe.Add(a, uint32(aM)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = eR
	*(*int32)(unsafe.Add(a, uint32(aM)+156)) = g
	aN = cE
x:
	v = aN
	goto k
aR:
	*(*int32)(unsafe.Add(a, uint32(G))) = cq
	*(*int32)(unsafe.Add(a, uint32(aH))) = g | 2
	eC = *(*int32)(unsafe.Add(a, uint32(F)+1464))
	cr = eC + 1
	*(*int32)(unsafe.Add(a, uint32(F)+1464)) = cr
	cs = aH + 8
	if cr != 200 {
		v = cs
		goto k
	}
	eD = *(*int32)(unsafe.Add(a, uint32(G)+156))
	*(*int32)(unsafe.Add(a, uint32(F)+1456)) = eD
	*(*int32)(unsafe.Add(a, uint32(G)+156)) = g
	v = cs
	goto k
h:
	aN = S
	goto x
aS:
	aJ = *(*int32)(unsafe.Add(a, uint32(H)))
	cu = aJ + 8
	cv = aJ + 24
	eF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if uint32(eF) < uint32(cv) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cv
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI | g
	eG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cw = eG + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cw
	if cw != 200 {
		S = cu
		goto h
	}
	aM = H
	cE = cu
	goto aV
aW:
	aN = 0
	goto x
g:
	m.StepsLeft = b - 1
	eQ = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	S = eQ
	goto h
aT:
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	*(*int32)(unsafe.Add(a, uint32(aK))) = aI | g
	eM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cz = eM + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cz
	if cz == 200 {
		cD = cx
		goto aU
	}
	S = cx
	goto h
P:
	w = 0
	goto d
}
func Fn6025(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c8, a0, c, V, y, W, a1, X, H, a2, Y, c9, Z, k, da, a3 int32
	var db, dc, a4, aa, dd, ab, ac, de, ad, df, dg, dh, di, dj, dk, dl int32
	var I, ae, dm, af, ag, a5, l, h, ah, a6, z, dn, do, d, dp, A int32
	var a7, ai, a8, J, a9, ba, bb, bc, aj, bd, be, bf, dq, bg, bh, bi int32
	var bj, bk, ak, al, am, bl, dr, bm, bn, bo, an, ao, bp, ds, dt, bq int32
	var br, du, dv, K, dw, n, o, bs, dx, bt, L, bu, dy, ap, bv, dz int32
	var bw, bx, by, dA, aq, bz, dB, bA, bB, dC, dD, dE, dF, dG, bC, dH int32
	var bD, bE, bF, bG, dI, p, q, r, bH, ar, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, bI, as, bJ, B, dS, dT, e, dU, C, bK, at, bL, N int32
	var bM, bN, bO, bP, au, bQ, bR, bS, dV, bT, bU, bV, bW, bX, av, aw int32
	var ax, bY, dW, bZ, b0, b1, ay, az, b2, dX, dY, b3, b4, dZ, d0, O int32
	var d1, b5, aA, aB, d2, d3, d4, d5, d6, d7, d8, d9, P, aC, ea, eb int32
	var b6, aD, aE, s, i, aF, b7, D, ec, ed, f, ee, E, b8, aG, b9 int32
	var Q, ca, cb, cc, cd, aH, ce, cf, cg, ef, ch, ci, cj, ck, cl, aI int32
	var aJ, aK, cm, eg, cn, co, cp, aL, aM, cq, eh, ei, cr, cs, ej, ek int32
	var R, el, t, u, ct, em, cu, S, cv, en, aN, cw, eo, cx, cy, cz int32
	var ep, aO, cA, eq, cB, cC, er, es, et, eu, ev, cD, ew, cE, cF, aP int32
	var cG, cH, ex, v, w, x, cI, aQ, ey, ez, eA, eB, eC, eD, eE, eF int32
	var eG, cJ, aR, cK, F, eH, eI, g, eJ, G, cL, aS, cM, T, cN, cO int32
	var cP, cQ, aT, cR, cS, cT, eK, cU, cV, cW, cX, cY, aU, aV, aW, cZ int32
	var eL, c0, c1, c2, aX, aY, c3, eM, eN, c4, c5, eO, eP, U, eQ, c6 int32
	var eR, aZ, c7, j int32
	_, _, _, _ = dw, d1, el, eQ
	c8 = m.G0
	a0 = 16
	c = c8 - a0
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if V != l0+a0 {
		goto y
	}
	m.StepsLeft = b - 1
	a4 = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto z
	}
	af = V
	ag = a4
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a5 == 0 {
		goto l
	}
	l = ag
	h = af
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if ah != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
m:
	bC = 4
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(h+bC))))
	*(*uint8)(unsafe.Add(a, uint32(l+bC))) = uint8(dH)
	bD = 8
	bE = h + bD
	if uint32(bE) < uint32(af+a5<<3) {
		l = l + bD
		h = bE
		goto B
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bF == 0 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dI = m.G1
	p = bG
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto a
	}
	r = q & -1048576
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if bH == 0 {
		goto E
	}
	B = bH
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(B)+273)))
	if dS != 1 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(B)+156))
	if dT == p {
		goto G
	}
	e = B + 128
	dU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dU == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bK = -2
	at = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bL = at * -480352335
	if uint32(bL) <= 1 {
		goto H
	}
	N = bL & bK
I:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bN = int32(uint32(N) >> (uint(bM) % 32))
	bO = bN << 2
	bP = C + bO
	au = *(*int32)(unsafe.Add(a, uint32(bP)))
	if au == 0 {
		goto a
	}
	bQ = 32 - bM
	if C != 0 {
		goto J
	}
	bR = 0
K:
	bS = C + bR<<2
	if N == au&-2 {
		goto L
	}
M:
	bT = -1
	bU = int32(int64(bT<<(uint(bQ)%32)) ^ int64(bT))
	bV = bU & (bN + 1)
	bW = C + bV<<2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bX == 0 {
		goto a
	}
	av = 2
	aw = bX
	ax = bV
	bY = bW
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == aw&-2 {
		goto O
	}
P:
	bZ = (av + ax) & bU
	b0 = C + bZ<<2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if b1 != 0 {
		av = av + 1
		aw = b1
		ax = bZ
		bY = b0
		goto N
	}
a:
	b5 = p + 8
	if uint32(b5) < uint32(bG+bF<<3) {
		p = b5
		goto D
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 16
	c7 = ag
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c7
	j = 1
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
n:
	if b6 == 0 {
		aZ = aD
		goto o
	}
	s = aE
	i = aD
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	if aF != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
p:
	cD = 4
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(i+cD))))
	*(*uint8)(unsafe.Add(a, uint32(s+cD))) = uint8(ew)
	cE = 8
	cF = i + cE
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cH = aP + cG<<3
	if uint32(cF) < uint32(cH) {
		s = s + cE
		i = cF
		goto R
	}
	if cG == 0 {
		goto T
	}
	ex = m.G1
	v = aP
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto b
	}
	x = w & -1048576
	cI = *(*int32)(unsafe.Add(a, uint32(x)))
	if cI == 0 {
		goto V
	}
	F = cI
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(F)+273)))
	if eH != 1 {
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(F)+156))
	if eI == v {
		goto X
	}
	g = F + 128
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eJ == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cL = -2
	aS = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cM = aS * -480352335
	if uint32(cM) <= 1 {
		goto Y
	}
	T = cM & cL
Z:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cO = int32(uint32(T) >> (uint(cN) % 32))
	cP = cO << 2
	cQ = G + cP
	aT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if aT == 0 {
		goto b
	}
	cR = 32 - cN
	if G != 0 {
		goto aa
	}
	cS = 0
ab:
	cT = G + cS<<2
	if T == aT&-2 {
		goto ac
	}
ad:
	cU = -1
	cV = int32(int64(cU<<(uint(cR)%32)) ^ int64(cU))
	cW = cV & (cO + 1)
	cX = G + cW<<2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if cY == 0 {
		goto b
	}
	aU = 2
	aV = cY
	aW = cW
	cZ = cX
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == aV&-2 {
		goto af
	}
ag:
	c0 = (aU + aW) & cV
	c1 = G + c0<<2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if c2 != 0 {
		aU = aU + 1
		aV = c2
		aW = c0
		cZ = c1
		goto ae
	}
b:
	c6 = v + 8
	if uint32(c6) < uint32(cH) {
		v = c6
		goto U
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = eR
o:
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X
	c7 = aE
	goto Q
ah:
	aA = 0
	aB = Y & -2
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)+112))
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+172)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+112))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+968))
	if d6 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3511(m, d2+832)
	a = m.M
	b = m.StepsLeft
	switch aA {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
y:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y != 0 {
		goto al
	}
	X = 1
am:
	H = X << 3
	m.StepsLeft = b - 1
	a2 = Fn1061(m, H)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		b6 = y
		aD = V
		aE = a2
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y&1 != 0 {
		goto ah
	}
	c9 = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+73)) = uint8(c9)
	j = 0
	goto e
an:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z&1 != 0 {
		goto ao
	}
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+74)) = uint8(dc)
	j = 0
	goto e
al:
	if 134217727 < uint32(y) {
		goto an
	}
	W = 1
	a1 = y << 4
	X = y<<(uint(W)%32) | base.B2i32(7 < uint32(W<<(uint(0-base.I32_clz(a1-W))%32)-a1))
	goto am
ao:
	k = Z & -2
	if k != 0 {
		goto ap
	}
aq:
	j = 0
	goto e
ap:
	da = *(*int32)(unsafe.Add(a, uint32(k)+160))
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = da + a3
	m.StepsLeft = b - 1
	Fn1069(m, k, 129, 0)
	a = m.M
	b = m.StepsLeft
	db = *(*int32)(unsafe.Add(a, uint32(k)+160))
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = db - a3
	goto aq
z:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa&1 == 0 {
		goto ar
	}
	ab = 0
	ac = aa & -2
	de = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	ad = 128
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df+172)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+112))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+968))
	if di != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3511(m, de+832)
	a = m.M
	b = m.StepsLeft
	switch ab {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+73)) = uint8(dd)
	j = 0
	goto e
av:
	if ae == 0 {
		j = ab
		goto e
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = dm
	ag = ae
	goto A
q:
	goto av
i:
	ae = 0
	goto q
j:
	if I != 0 {
		ae = I
		goto q
	}
	if ac == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn6684(m, ac)
	a = m.M
	b = m.StepsLeft
	goto i
as:
	m.StepsLeft = b - 1
	dl = Fn1061(m, ad)
	a = m.M
	b = m.StepsLeft
	I = dl
	goto j
au:
	m.StepsLeft = b - 1
	dk = Fn1064(m, ab, ad)
	a = m.M
	b = m.StepsLeft
	I = dk
	goto j
at:
	m.StepsLeft = b - 1
	dj = Fn1063(m, ad, 1)
	a = m.M
	b = m.StepsLeft
	I = dj
	goto j
C:
	a6 = ah & -1048576
	z = *(*int32)(unsafe.Add(a, uint32(a6)))
	if z == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if dn != 1 {
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)+156))
	if do == h {
		goto aw
	}
	d = z + 128
	dp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dp == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a7 = -2
	ai = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a8 = ai * -480352335
	if uint32(a8) <= 1 {
		goto ax
	}
	J = a8 & a7
ay:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ba = int32(uint32(J) >> (uint(a9) % 32))
	bb = ba << 2
	bc = A + bb
	aj = *(*int32)(unsafe.Add(a, uint32(bc)))
	if aj == 0 {
		goto c
	}
	bd = 32 - a9
	if A != 0 {
		goto az
	}
	be = 0
aA:
	bf = A + be<<2
	if J == aj&-2 {
		goto aB
	}
aC:
	bg = -1
	bh = int32(int64(bg<<(uint(bd)%32)) ^ int64(bg))
	bi = bh & (ba + 1)
	bj = A + bi<<2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk == 0 {
		goto c
	}
	ak = 2
	al = bk
	am = bi
	bl = bj
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == al&-2 {
		goto aE
	}
aF:
	bm = (ak + am) & bh
	bn = A + bm<<2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo != 0 {
		ak = ak + 1
		al = bo
		am = bm
		bl = bn
		goto aD
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	n = *(*int32)(unsafe.Add(a, uint32(a6)))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	o = n + 128
	bs = c + 12
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if dx != 1 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	L = *(*int32)(unsafe.Add(a, uint32(n)+256))
	bu = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bu != 0 {
		goto aG
	}
aH:
	by = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if by != 0 {
		goto aI
	}
aJ:
	dC = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if dC != 0 {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if uint32(dF) < uint32(dG) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, n, 20)
	a = m.M
	b = m.StepsLeft
f:
	goto m
aw:
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = 0
	goto c
ax:
	J = a7
	goto ay
az:
	be = int32(1) << (uint(bd) % 32)
	goto aA
r:
	if uint32(an) < 2 {
		goto c
	}
	if an&1 != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
aN:
	dt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = 1
	br = dt - bq
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = br
	du = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dv != 0 {
		goto aO
	}
	K = 0
aP:
	if base.B2i32(uint32(K) < 5)|base.B2i32(uint32(int32(uint32(K)>>2)) < uint32(br)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	dw = Fn1135(m, d, int32(uint32(K)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
aB:
	dq = *(*int32)(unsafe.Add(a, uint32(bb+bf)))
	if dq == ai {
		an = aj
		ao = bc
		goto r
	}
	goto aC
aE:
	dr = *(*int32)(unsafe.Add(a, uint32(bf+am<<2)))
	if dr == ai {
		an = al
		ao = bl
		goto r
	}
	goto aF
aM:
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bp
	ds = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ds + bp
	goto aN
aO:
	K = bq << (uint(32-du) % 32)
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	dy = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ap = dy
	bv = bu << 2
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(bt-dz) <= 1048575 {
		goto f
	}
	bw = 4
	bx = bv - bw
	if bx != 0 {
		ap = ap + bw
		bv = bx
		goto aR
	}
	goto aH
aI:
	dA = *(*int32)(unsafe.Add(a, uint32(L)+80))
	aq = dA
	bz = by << 2
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(bt-dB) <= 1048575 {
		goto f
	}
	bA = 4
	bB = bz - bA
	if bB != 0 {
		aq = aq + bA
		bz = bB
		goto aS
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	dD = Fn1535(m, o, n+156)
	a = m.M
	b = m.StepsLeft
	if dD == 0 {
		goto aQ
	}
	goto aL
E:
	ar = *(*int32)(unsafe.Add(a, uint32(r)+32))
	dJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)+8))))
	if dJ == 0 {
		goto a
	}
	dK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(dK)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		as = r
		goto s
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	if dL == 1 {
		goto aT
	}
aU:
	dP = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ<<2)+uint32(_consts[10])))
	m.StepsLeft = b - 1
	Fn3508(m, dP, q, dR)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if bI == 0 {
		goto a
	}
	as = bI & -1048576
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if bJ == 0 {
		goto a
	}
	B = bJ
	goto F
aT:
	dM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+68))
	dO = *(*int32)(unsafe.Add(a, uint32(dI+172)))
	if dN != dO {
		as = r
		goto s
	}
	goto aU
G:
	*(*int32)(unsafe.Add(a, uint32(B)+156)) = 0
	goto a
H:
	N = bK
	goto I
J:
	bR = int32(1) << (uint(bQ) % 32)
	goto K
t:
	if uint32(ay) < 2 {
		goto a
	}
	if ay&1 != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
aW:
	dY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b3 = 1
	b4 = dY - b3
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b4
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if d0 != 0 {
		goto aX
	}
	O = 0
aY:
	if base.B2i32(uint32(O) < 5)|base.B2i32(uint32(int32(uint32(O)>>2)) < uint32(b4)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d1 = Fn1135(m, e, int32(uint32(O)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
L:
	dV = *(*int32)(unsafe.Add(a, uint32(bO+bS)))
	if dV == at {
		ay = au
		az = bP
		goto t
	}
	goto M
O:
	dW = *(*int32)(unsafe.Add(a, uint32(bS+ax<<2)))
	if dW == at {
		ay = aw
		az = bY
		goto t
	}
	goto P
aV:
	b2 = 1
	*(*int32)(unsafe.Add(a, uint32(az))) = b2
	dX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dX + b2
	goto aW
aX:
	O = b3 << (uint(32-dZ) % 32)
	goto aY
aZ:
	if aC == 0 {
		j = aA
		goto e
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b6 = ea
	aD = eb
	aE = aC
	goto n
u:
	goto aZ
h:
	aC = 0
	goto u
k:
	if P != 0 {
		aC = P
		goto u
	}
	if aB == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn6684(m, aB)
	a = m.M
	b = m.StepsLeft
	goto h
ai:
	m.StepsLeft = b - 1
	d9 = Fn1061(m, H)
	a = m.M
	b = m.StepsLeft
	P = d9
	goto k
ak:
	m.StepsLeft = b - 1
	d8 = Fn1064(m, aA, H)
	a = m.M
	b = m.StepsLeft
	P = d8
	goto k
aj:
	m.StepsLeft = b - 1
	d7 = Fn1063(m, H, 1)
	a = m.M
	b = m.StepsLeft
	P = d7
	goto k
S:
	b7 = aF & -1048576
	D = *(*int32)(unsafe.Add(a, uint32(b7)))
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(D)+273)))
	if ec != 1 {
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(D)+156))
	if ed == i {
		goto a0
	}
	f = D + 128
	ee = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ee == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b8 = -2
	aG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b9 = aG * -480352335
	if uint32(b9) <= 1 {
		goto a1
	}
	Q = b9 & b8
a2:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	cb = int32(uint32(Q) >> (uint(ca) % 32))
	cc = cb << 2
	cd = E + cc
	aH = *(*int32)(unsafe.Add(a, uint32(cd)))
	if aH == 0 {
		goto d
	}
	ce = 32 - ca
	if E != 0 {
		goto a3
	}
	cf = 0
a4:
	cg = E + cf<<2
	if Q == aH&-2 {
		goto a5
	}
a6:
	ch = -1
	ci = int32(int64(ch<<(uint(ce)%32)) ^ int64(ch))
	cj = ci & (cb + 1)
	ck = E + cj<<2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if cl == 0 {
		goto d
	}
	aI = 2
	aJ = cl
	aK = cj
	cm = ck
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == aJ&-2 {
		goto a8
	}
a9:
	cn = (aI + aK) & ci
	co = E + cn<<2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	if cp != 0 {
		aI = aI + 1
		aJ = cp
		aK = cn
		cm = co
		goto a7
	}
d:
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	t = *(*int32)(unsafe.Add(a, uint32(b7)))
	if t == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	u = t + 128
	ct = c + 12
	em = int32(*(*uint8)(unsafe.Add(a, uint32(t)+273)))
	if em != 1 {
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	S = *(*int32)(unsafe.Add(a, uint32(t)+256))
	cv = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if cv != 0 {
		goto ba
	}
bb:
	cz = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if cz != 0 {
		goto bc
	}
bd:
	er = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if er != 0 {
		goto be
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if uint32(eu) < uint32(ev) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, t, 20)
	a = m.M
	b = m.StepsLeft
g:
	goto p
a0:
	*(*int32)(unsafe.Add(a, uint32(D)+156)) = 0
	goto d
a1:
	Q = b8
	goto a2
a3:
	cf = int32(1) << (uint(ce) % 32)
	goto a4
v:
	if uint32(aL) < 2 {
		goto d
	}
	if aL&1 != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
bh:
	ei = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cr = 1
	cs = ei - cr
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cs
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ek = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ek != 0 {
		goto bi
	}
	R = 0
bj:
	if base.B2i32(uint32(R) < 5)|base.B2i32(uint32(int32(uint32(R)>>2)) < uint32(cs)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	el = Fn1135(m, f, int32(uint32(R)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
a5:
	ef = *(*int32)(unsafe.Add(a, uint32(cc+cg)))
	if ef == aG {
		aL = aH
		aM = cd
		goto v
	}
	goto a6
a8:
	eg = *(*int32)(unsafe.Add(a, uint32(cg+aK<<2)))
	if eg == aG {
		aL = aJ
		aM = cm
		goto v
	}
	goto a9
bg:
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cq
	eh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eh + cq
	goto bh
bi:
	R = cr << (uint(32-ej) % 32)
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	en = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aN = en
	cw = cv << 2
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(cu-eo) <= 1048575 {
		goto g
	}
	cx = 4
	cy = cw - cx
	if cy != 0 {
		aN = aN + cx
		cw = cy
		goto bl
	}
	goto bb
bc:
	ep = *(*int32)(unsafe.Add(a, uint32(S)+80))
	aO = ep
	cA = cz << 2
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if uint32(cu-eq) <= 1048575 {
		goto g
	}
	cB = 4
	cC = cA - cB
	if cC != 0 {
		aO = aO + cB
		cA = cC
		goto bm
	}
	goto bd
be:
	m.StepsLeft = b - 1
	es = Fn1535(m, u, t+156)
	a = m.M
	b = m.StepsLeft
	if es == 0 {
		goto bk
	}
	goto bf
T:
	aZ = aP
	goto o
V:
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+32))
	ey = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)+8))))
	if ey == 0 {
		goto b
	}
	ez = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(ez)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		aR = x
		goto w
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+16)))
	if eA == 1 {
		goto bn
	}
bo:
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF<<2)+uint32(_consts[10])))
	m.StepsLeft = b - 1
	Fn3508(m, eE, w, eG)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if cJ == 0 {
		goto b
	}
	aR = cJ & -1048576
w:
	cK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cK == 0 {
		goto b
	}
	F = cK
	goto W
bn:
	eB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+68))
	eD = *(*int32)(unsafe.Add(a, uint32(ex+172)))
	if eC != eD {
		aR = x
		goto w
	}
	goto bo
X:
	*(*int32)(unsafe.Add(a, uint32(F)+156)) = 0
	goto b
Y:
	T = cL
	goto Z
aa:
	cS = int32(1) << (uint(cR) % 32)
	goto ab
x:
	if uint32(aX) < 2 {
		goto b
	}
	if aX&1 != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
bq:
	eN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c4 = 1
	c5 = eN - c4
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c5
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	eP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eP != 0 {
		goto br
	}
	U = 0
bs:
	if base.B2i32(uint32(U) < 5)|base.B2i32(uint32(int32(uint32(U)>>2)) < uint32(c5)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	eQ = Fn1135(m, g, int32(uint32(U)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
ac:
	eK = *(*int32)(unsafe.Add(a, uint32(cP+cT)))
	if eK == aS {
		aX = aT
		aY = cQ
		goto x
	}
	goto ad
af:
	eL = *(*int32)(unsafe.Add(a, uint32(cT+aW<<2)))
	if eL == aS {
		aX = aV
		aY = cZ
		goto x
	}
	goto ag
bp:
	c3 = 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = c3
	eM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = eM + c3
	goto bq
br:
	U = c4 << (uint(32-eO) % 32)
	goto bs
}
func Fn6216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var C, bE, b, bF, bG, bH, f, ag, h, bI, bJ, ah, bK, bL, bM, bN int32
	var j, ai, bO, bP, aj, bQ, bR, bS, bT, bU, bV, bW, bX, bY, q, ak int32
	var al, am, D, bZ, an, b0, l, b1, ao, ap, v, b2, b3, E, F, G int32
	var w, H, b4, I, b5, aq, ar, x, n, y, b6, J, as, K, at, au int32
	var av, d, L, N, b7, b8, c, b9, ca, aw, O, cb, cc, cd, ax, ce int32
	var cf, P, cg, ay, az, aA, aB, ch, ci, Q, cj, aC, aD, aE, aF, ck int32
	var cl, R, cm, aG, aH, aI, S, cn, aJ, aK, aL, aM, co, cp, z, cq int32
	var aN, aO, aP, cr, aQ, aR, aS, aT, cs, ct, T, cu, aU, aV, aW, A int32
	var cv, aX, aY, aZ, cw, a0, a1, a2, a3, cx, cy, r, cz, a4, a5, a6 int32
	var cA, a7, a8, a9, cB, ba, bb, bc, bd, cC, cD, i, be, cE, cF, cG int32
	var cH, bf, bg, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, B, U, cS int32
	var V, cT, s, W, cU, X, cV, g, bh, o, cW, cX, bi, cY, cZ, c0 int32
	var c1, k, bj, c2, c3, bk, c4, c5, c6, c7, c8, c9, da, db, dc, t int32
	var bl, bm, bn, Y, dd, bo, de, bp, df, dg, bq, br, dh, di, dj, dk int32
	var p, dl, dm, bs int32
	var bt, bu, Z, aa, bv, dn, ab, bw, ac, do, ad, bx, by, dp, ae, bz int64
	var bA, dq, af, bB, u, bC, bD int64
	C = 0
	bE = m.G0
	b = bE - 80
	m.G0 = b
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+4)))
	if bH&16 == C {
		n = C
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if ag != 0 {
		l = ag
		goto d
	}
	h = 0
	bI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI-16))))
	if bJ&8 != 0 {
		j = h
		goto b
	}
	bt = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if bt&-4294967296 == -515396075520 {
		j = h
		goto b
	}
	ah = base.I32_wrap_i64(bt)
	if ah == 0 {
		j = h
		goto b
	}
	bu = *(*int64)(unsafe.Add(a, uint32(ah+40)))
	if base.B2i32(bu&8 == 0) == 0 {
		goto l
	}
	if bu&16 == 0 {
		j = h
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if bK != 0 {
		j = h
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if bL != 0 {
		j = h
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if bM != 0 {
		j = 1
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	j = base.B2i32(bN != 0)
b:
	ai = j
m:
	if ai != 0 {
		l = h
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO-16))))
	if bP&8 == 0 {
		l = h
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS != 25489056 {
		l = h
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if bT == 0 {
		l = h
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	bV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bU)+8))))
	bW = *(*int32)(unsafe.Add(a, uint32(f+32)))
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	q = *(*int32)(unsafe.Add(a, uint32(bY)))
	if base.B2i32(uint32(q) < 25493792)|base.B2i32(25494656 <= uint32(q)) != 0 {
		goto n
	}
	ak = 25494368
	if uint32(q) < uint32(ak) {
		goto o
	}
	al = ak
p:
	if uint32(q) < 25494080 {
		goto q
	}
	am = al
r:
	D = base.I32_div_s(q-am, int32(24))
	if base.B2i32(14 < uint32(D))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(D)%32))&1 == 0) != 0 {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[29])))
	an = bZ
t:
	b0 = base.I32_div_u_s(bV-bW, an)
	l = b0
d:
	if base.B2i32(uint32(l-l4) < uint32(l3))|base.B2i32(uint32(l) < uint32(l4)) != 0 {
		n = C
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ao = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(ao-12)))
	if uint32(l3) < uint32(ap) {
		goto u
	}
	v = ap
v:
	if v == 0 {
		goto w
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+40)))
	E = 0
	F = ao
	G = b3 + l4<<3
x:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	Z = *(*int64)(unsafe.Add(a, uint32(F)))
	aa = Z & -4294967296
	if base.B2i32(aa != -493921239040)&base.B2i32(aa != -515396075520) != 0 {
		x = E
		goto i
	}
	if aa == -493921239040 {
		goto y
	}
	ac = base.I64_extend_i32_u(base.B2i32(base.I32_wrap_i64(Z) != 0))
j:
	*(*int64)(unsafe.Add(a, uint32(G))) = ac
	aq = 8
	ar = E + 1
	if v != ar {
		E = ar
		F = F + aq
		G = G + aq
		goto x
	}
	x = v
i:
	if l3 == x {
		bs = 1
		goto z
	}
	n = x
h:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	y = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b6
	if uint32(l3) <= uint32(n) {
		goto A
	}
	J = b + 16
	as = 3
	K = l0 + 48
	at = 1
	au = b + 52
	av = b + 32
	d = n
	L = n<<(uint(as)%32) + l4<<(uint(as)%32)
	N = n<<(uint(at)%32) | at
B:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	do = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = do | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	b8 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b8
	if 0 <= d {
		goto C
	}
	c = b + 70
	if uint32(d) <= 999999 {
		goto D
	}
	if uint32(d) <= 99999999 {
		goto E
	}
	T = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto F
	}
	r = 1
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(r)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cz)
	a4 = d - T*100000000
	a5 = 1000000
	a6 = base.I32_div_u_s(a4, a5)
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<(uint(r)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cA)
	a7 = a4 - a6*a5
	a8 = 10000
	a9 = base.I32_div_u_s(a7, a8)
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<(uint(r)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cB)
	ba = a7 - a9*a8
	bb = 65535
	bc = 100
	bd = base.I32_div_u_s(ba&bb, bc)
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<(uint(r)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cC)
	cD = int32(*(*uint16)(unsafe.Add(a, uint32((ba-bd*bc)&bb<<(uint(r)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cD)
	i = b + 80
a:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	m.StepsLeft = e - 1
	be = Fn6707(m, l0, c, i-c, b+56)
	a = m.M
	e = m.StepsLeft
	if be == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
H:
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	bf = *(*int32)(unsafe.Add(a, uint32(cH)+20))
	if bf != 0 {
		goto I
	}
J:
	m.StepsLeft = e - 1
	cI = Fn6978(m, l0, l2, av, au, J)
	a = m.M
	e = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	if cI != 0 {
		goto k
	}
	p = 0
e:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	bs = p
z:
	m.G0 = b + 80
	m.StepsLeft = e
	return bs
l:
	ai = 1
	goto m
s:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
n:
	an = 1
	goto t
o:
	al = 25494080
	goto p
q:
	am = 25493792
	goto r
u:
	v = l3
	goto v
w:
	x = 0
	goto i
y:
	w = base.I32_wrap_i64(Z)
	H = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if H == 0 {
		ac = 0
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(H) < 3 {
		goto K
	}
	I = b4
L:
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	if H != 1 {
		goto M
	}
	ab = bv
N:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if b5&8 != 0 {
		goto O
	}
	bw = ab
P:
	ac = bw
	goto j
K:
	I = w + 8
	goto L
M:
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(I)+4)))
	ab = dn<<32 | bv
	goto N
O:
	bw = 0 - ab
	goto P
A:
	p = 1
	goto e
G:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	di = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	dj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	p = 0
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto H
D:
	if uint32(d) <= 9999 {
		goto Q
	}
	P = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto R
	}
	Q = 1
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(P<<(uint(Q)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cj)
	aC = d - P*10000
	aD = 65535
	aE = 100
	aF = base.I32_div_u_s(aC&aD, aE)
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<(uint(Q)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(ck)
	cl = int32(*(*uint16)(unsafe.Add(a, uint32((aC-aF*aE)&aD<<(uint(Q)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cl)
	i = b + 76
	goto a
Q:
	if uint32(d) <= 99 {
		goto S
	}
	aw = d & 65535
	O = base.I32_div_u_s(aw, int32(100))
	if uint32(d) <= 999 {
		goto T
	}
	ax = 1
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(O<<(uint(ax)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ce)
	cf = int32(*(*uint16)(unsafe.Add(a, uint32((d-O*100)&65535<<(uint(ax)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cf)
	i = b + 74
	goto a
S:
	if !(uint32(d) <= 9) {
		ca = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[32]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ca)
		i = b + 72
		goto a
	}
	b9 = d | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b9)
	i = b + 71
	goto a
T:
	cb = O | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cb)
	cc = base.I32_rem_u_s(aw, int32(100))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(cc<<1)+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cd)
	i = b + 73
	goto a
R:
	cg = P | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cg)
	ay = base.I32_rem_u_s(d, int32(10000))
	az = 100
	aA = base.I32_div_u_s(ay, az)
	aB = 1
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<(uint(aB)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(ch)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32((ay-aA*az)&65535<<(uint(aB)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(ci)
	i = b + 75
	goto a
E:
	R = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		z = 1
		cq = int32(*(*uint16)(unsafe.Add(a, uint32(R<<(uint(z)%32))+uint32(_consts[32]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cq)
		aN = d - R*1000000
		aO = 10000
		aP = base.I32_div_u_s(aN, aO)
		cr = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<(uint(z)%32))+uint32(_consts[32]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cr)
		aQ = aN - aP*aO
		aR = 65535
		aS = 100
		aT = base.I32_div_u_s(aQ&aR, aS)
		cs = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<(uint(z)%32))+uint32(_consts[32]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cs)
		ct = int32(*(*uint16)(unsafe.Add(a, uint32((aQ-aT*aS)&aR<<(uint(z)%32))+uint32(_consts[32]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(ct)
		i = b + 78
		goto a
	}
	cm = R + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cm)
	aG = base.I32_rem_u_s(d, int32(1000000))
	aH = 10000
	aI = base.I32_div_u_s(aG, aH)
	S = 1
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<(uint(S)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cn)
	aJ = aG - aI*aH
	aK = 65535
	aL = 100
	aM = base.I32_div_u_s(aJ&aK, aL)
	co = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<(uint(S)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(co)
	cp = int32(*(*uint16)(unsafe.Add(a, uint32((aJ-aM*aL)&aK<<(uint(S)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cp)
	i = b + 77
	goto a
F:
	cu = T | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cu)
	aU = base.I32_rem_u_s(d, int32(100000000))
	aV = 1000000
	aW = base.I32_div_u_s(aU, aV)
	A = 1
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<(uint(A)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cv)
	aX = aU - aW*aV
	aY = 10000
	aZ = base.I32_div_u_s(aX, aY)
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<(uint(A)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cw)
	a0 = aX - aZ*aY
	a1 = 65535
	a2 = 100
	a3 = base.I32_div_u_s(a0&a1, a2)
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<(uint(A)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cx)
	cy = int32(*(*uint16)(unsafe.Add(a, uint32((a0-a3*a2)&a1<<(uint(A)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(cy)
	i = b + 79
	goto a
k:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bx = ad & -4294967296
	if bx != -515396075520 {
		goto U
	}
	u = base.I64_extend_i32_u(base.B2i32(base.I32_wrap_i64(ad) != 0))
g:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if bh != 0 {
		goto V
	}
	o = 0
	cW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW-16))))
	if cX&8 != 0 {
		k = o
		goto c
	}
	bC = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if bC&-4294967296 == -515396075520 {
		k = o
		goto c
	}
	bi = base.I32_wrap_i64(bC)
	if bi == 0 {
		k = o
		goto c
	}
	bD = *(*int64)(unsafe.Add(a, uint32(bi+40)))
	if base.B2i32(bD&8 == 0) == 0 {
		goto W
	}
	if bD&16 == 0 {
		k = o
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if cY != 0 {
		k = o
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if cZ != 0 {
		k = o
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if c0 != 0 {
		k = 1
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	k = base.B2i32(c1 != 0)
c:
	bj = k
X:
	if bj != 0 {
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2-16))))
	if c3&8 == 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g+16)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if c6 != 25489056 {
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if c7 == 0 {
		goto f
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bk+16)))
	c9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c8)+8))))
	da = *(*int32)(unsafe.Add(a, uint32(g+32)))
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	t = *(*int32)(unsafe.Add(a, uint32(dc)))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494656 <= uint32(t)) != 0 {
		goto Y
	}
	bl = 25494368
	if uint32(t) < uint32(bl) {
		goto Z
	}
	bm = bl
aa:
	if uint32(t) < 25494080 {
		goto ab
	}
	bn = bm
ac:
	Y = base.I32_div_s(t-bn, int32(24))
	if base.B2i32(14 < uint32(Y))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(Y)%32))&1 == 0) != 0 {
		goto ad
	}
	dd = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[29])))
	bo = dd
ae:
	de = base.I32_div_u_s(c9-da, bo)
	bp = de
af:
	if uint32(bp) <= uint32(l4+d) {
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	dg = *(*int32)(unsafe.Add(a, uint32(df+40)))
	*(*int64)(unsafe.Add(a, uint32(dg+L))) = u
f:
	bq = 1
	br = d + bq
	if l3 != br {
		d = br
		L = L + 8
		N = N + 2
		goto B
	}
	p = bq
	goto e
ag:
	m.StepsLeft = e - 1
	cN = m.T0[bg].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, av, au, J)
	a = m.M
	e = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	if cN != 0 {
		goto k
	}
	p = 0
	goto e
I:
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if bg != 0 {
		goto ag
	}
	goto J
ah:
	m.StepsLeft = e - 1
	s = Fn5385(m, l0, J)
	a = m.M
	e = m.StepsLeft
	if s == 0 {
		goto ai
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if W == 0 {
		u = 0
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(W) < 3 {
		goto aj
	}
	X = cU
ak:
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(X))))
	if W != 1 {
		goto al
	}
	af = bA
am:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cV&8 != 0 {
		goto an
	}
	bB = af
ao:
	u = bB
	goto g
U:
	if bx != -493921239040 {
		goto ah
	}
	B = base.I32_wrap_i64(ad)
	U = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if U == 0 {
		u = 0
		goto g
	}
	cS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(U) < 3 {
		goto ap
	}
	V = cS
aq:
	by = int64(*(*uint32)(unsafe.Add(a, uint32(V))))
	if U != 1 {
		goto ar
	}
	ae = by
as:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cT&8 != 0 {
		goto at
	}
	bz = ae
au:
	u = bz
	goto g
ap:
	V = B + 8
	goto aq
ar:
	dp = int64(*(*uint32)(unsafe.Add(a, uint32(V)+4)))
	ae = dp<<32 | by
	goto as
at:
	bz = 0 - ae
	goto au
ai:
	p = 0
	goto e
aj:
	X = s + 8
	goto ak
al:
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(X)+4)))
	af = dq<<32 | bA
	goto am
an:
	bB = 0 - af
	goto ao
V:
	bp = bh
	goto af
W:
	bj = 1
	goto X
ad:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bo = 1
	goto ae
Z:
	bm = 25494080
	goto aa
ab:
	bn = 25493792
	goto ac
}
func Fn6261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var Q, c, R, d, S, T, U, V, W, X, Y, Z, s, t, aa, ab int32
	var ac, e, ad, f, bp, u, bq, ae, br, af, bs, ag, ah, ai, aj, ak int32
	var al, v, w, am, bt, an, ao, ap, g, aq, h, bu, x, bv, ar, bw int32
	var as, bx, at, au, av, aw, ax, ay, y, z, az, by, aA, aB, aC, i int32
	var aD, j, bz, A, bA, aE, bB, bC, aF, aG, aH, aI, aJ, B, C, aK int32
	var bD, aL, aM, k, aN, l, bE, D, bF, aO, bG, bH, aP, aQ, aR, aS int32
	var aT, E, F, aU, bI, aV, aW, n, aX, o, bJ, G, bK, bL, bM, aY int32
	var aZ, a0, a1, a2, H, I, a3, bN, a4, a5, J, K, L, a6, bO, a7 int32
	var a8, a9, ba, bb, bc, bd, p, q, be, bP, N, bQ, bR, bS, bf, O int32
	var P, bg, bh, bi, r, bj, bk, bl, bm, bn, bo int32
	var bT, bU, bV, bW, bX float64
	switch l1 {
	case 0:
		goto b
	case 1, 8:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto a
	case 7:
		goto h
	default:
	case 11:
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
i:
	O = l0
	P = l2
	bg = l3
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	bi = bh << 16 & -2147483648
	r = bh & 32767
	if r != 0 {
		goto k
	}
	bn = bi
l:
	*(*float32)(unsafe.Add(a, uint32(O))) = base.F32_demote_f64(base.F64_reinterpret_i64(base.I64_extend_i32_u(bn) << 32))
	bo = bg - 1
	if bo != 0 {
		O = O + 4
		P = P + 2
		bg = bo
		goto j
	}
	goto a
b:
	J = (l3 - l1) & 3
	if J == 0 {
		goto m
	}
	K = l0
	L = l2
	a6 = J
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	*(*float32)(unsafe.Add(a, uint32(K))) = base.F32_convert_i32_s(bO)
	a7 = 1
	a8 = L + a7
	a9 = K + 4
	ba = a6 - a7
	if ba != 0 {
		K = a9
		L = a8
		a6 = ba
		goto n
	}
	bb = a9
	bc = a8
	bd = l1 + J
o:
	if 4294967292 < uint32(l1-l3) {
		goto a
	}
	p = bb
	q = bc
	be = l3 - bd
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	*(*float32)(unsafe.Add(a, uint32(p))) = base.F32_convert_i32_s(bP)
	N = 4
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(q+1))))
	*(*float32)(unsafe.Add(a, uint32(p+N))) = base.F32_convert_i32_s(bQ)
	bR = int32(*(*int8)(unsafe.Add(a, uint32(q+2))))
	*(*float32)(unsafe.Add(a, uint32(p+8))) = base.F32_convert_i32_s(bR)
	bS = int32(*(*int8)(unsafe.Add(a, uint32(q+3))))
	*(*float32)(unsafe.Add(a, uint32(p+12))) = base.F32_convert_i32_s(bS)
	bf = be - N
	if bf != 0 {
		p = p + 16
		q = q + N
		be = bf
		goto p
	}
	goto a
c:
	aW = l3 & 3
	if 4 <= uint32(l3) {
		goto q
	}
	a1 = l0
	a2 = l2
r:
	H = a1
	I = a2
	a3 = aW
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*float32)(unsafe.Add(a, uint32(H))) = base.F32_convert_i32_u(bN)
	a4 = 1
	a5 = a3 - a4
	if a5 != 0 {
		H = H + 4
		I = I + a4
		a3 = a5
		goto s
	}
	goto a
d:
	aM = l3 & 3
	if 4 <= uint32(l3) {
		goto t
	}
	aS = l0
	aT = l2
u:
	E = aS
	F = aT
	aU = aM
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*int16)(unsafe.Add(a, uint32(F))))
	*(*float32)(unsafe.Add(a, uint32(E))) = base.F32_convert_i32_s(bI)
	aV = aU - 1
	if aV != 0 {
		E = E + 4
		F = F + 2
		aU = aV
		goto v
	}
	goto a
e:
	aC = l3 & 3
	if 4 <= uint32(l3) {
		goto w
	}
	aI = l0
	aJ = l2
x:
	B = aI
	C = aJ
	aK = aC
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	*(*float32)(unsafe.Add(a, uint32(B))) = base.F32_convert_i32_u(bD)
	aL = aK - 1
	if aL != 0 {
		B = B + 4
		C = C + 2
		aK = aL
		goto y
	}
	goto a
f:
	ap = l3 & 3
	if 4 <= uint32(l3) {
		goto z
	}
	ax = l0
	ay = l2
A:
	y = ax
	z = ay
	az = ap
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*float32)(unsafe.Add(a, uint32(y))) = base.F32_convert_i32_s(by)
	aA = 4
	aB = az - 1
	if aB != 0 {
		y = y + aA
		z = z + aA
		az = aB
		goto B
	}
	goto a
g:
	ac = l3 & 3
	if 4 <= uint32(l3) {
		goto C
	}
	ak = l0
	al = l2
D:
	v = ak
	w = al
	am = ac
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*float32)(unsafe.Add(a, uint32(v))) = base.F32_convert_i32_u(bt)
	an = 4
	ao = am - 1
	if ao != 0 {
		v = v + an
		w = w + an
		am = ao
		goto E
	}
	goto a
h:
	Q = l3 & 3
	if 4 <= uint32(l3) {
		goto F
	}
	Y = l0
	Z = l2
G:
	s = Y
	t = Z
	aa = Q
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*float64)(unsafe.Add(a, uint32(t)))
	*(*float32)(unsafe.Add(a, uint32(s))) = base.F32_demote_f64(bX)
	ab = aa - 1
	if ab != 0 {
		s = s + 4
		t = t + 8
		aa = ab
		goto H
	}
	goto a
F:
	c = l0
	R = l3 & -4
	d = l2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float32)(unsafe.Add(a, uint32(c))) = base.F32_demote_f64(bT)
	S = 4
	T = 8
	bU = *(*float64)(unsafe.Add(a, uint32(d+T)))
	*(*float32)(unsafe.Add(a, uint32(c+S))) = base.F32_demote_f64(bU)
	U = 16
	bV = *(*float64)(unsafe.Add(a, uint32(d+U)))
	*(*float32)(unsafe.Add(a, uint32(c+T))) = base.F32_demote_f64(bV)
	bW = *(*float64)(unsafe.Add(a, uint32(d+24)))
	*(*float32)(unsafe.Add(a, uint32(c+12))) = base.F32_demote_f64(bW)
	V = c + U
	W = d + 32
	X = R - S
	if X != 0 {
		c = V
		R = X
		d = W
		goto I
	}
	if Q == 0 {
		goto a
	}
	Y = V
	Z = W
	goto G
C:
	e = l0
	ad = l3 & -4
	f = l2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float32)(unsafe.Add(a, uint32(e))) = base.F32_convert_i32_u(bp)
	u = 4
	bq = *(*int32)(unsafe.Add(a, uint32(f+u)))
	*(*float32)(unsafe.Add(a, uint32(e+u))) = base.F32_convert_i32_u(bq)
	ae = 8
	br = *(*int32)(unsafe.Add(a, uint32(f+ae)))
	*(*float32)(unsafe.Add(a, uint32(e+ae))) = base.F32_convert_i32_u(br)
	af = 12
	bs = *(*int32)(unsafe.Add(a, uint32(f+af)))
	*(*float32)(unsafe.Add(a, uint32(e+af))) = base.F32_convert_i32_u(bs)
	ag = 16
	ah = e + ag
	ai = f + ag
	aj = ad - u
	if aj != 0 {
		e = ah
		ad = aj
		f = ai
		goto J
	}
	if ac == 0 {
		goto a
	}
	ak = ah
	al = ai
	goto D
z:
	g = l0
	aq = l3 & -4
	h = l2
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float32)(unsafe.Add(a, uint32(g))) = base.F32_convert_i32_s(bu)
	x = 4
	bv = *(*int32)(unsafe.Add(a, uint32(h+x)))
	*(*float32)(unsafe.Add(a, uint32(g+x))) = base.F32_convert_i32_s(bv)
	ar = 8
	bw = *(*int32)(unsafe.Add(a, uint32(h+ar)))
	*(*float32)(unsafe.Add(a, uint32(g+ar))) = base.F32_convert_i32_s(bw)
	as = 12
	bx = *(*int32)(unsafe.Add(a, uint32(h+as)))
	*(*float32)(unsafe.Add(a, uint32(g+as))) = base.F32_convert_i32_s(bx)
	at = 16
	au = g + at
	av = h + at
	aw = aq - x
	if aw != 0 {
		g = au
		aq = aw
		h = av
		goto K
	}
	if ap == 0 {
		goto a
	}
	ax = au
	ay = av
	goto A
w:
	i = l0
	aD = l3 & -4
	j = l2
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	*(*float32)(unsafe.Add(a, uint32(i))) = base.F32_convert_i32_u(bz)
	A = 4
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(j+2))))
	*(*float32)(unsafe.Add(a, uint32(i+A))) = base.F32_convert_i32_u(bA)
	aE = 8
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(j+A))))
	*(*float32)(unsafe.Add(a, uint32(i+aE))) = base.F32_convert_i32_u(bB)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(j+6))))
	*(*float32)(unsafe.Add(a, uint32(i+12))) = base.F32_convert_i32_u(bC)
	aF = i + 16
	aG = j + aE
	aH = aD - A
	if aH != 0 {
		i = aF
		aD = aH
		j = aG
		goto L
	}
	if aC == 0 {
		goto a
	}
	aI = aF
	aJ = aG
	goto x
t:
	k = l0
	aN = l3 & -4
	l = l2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*int16)(unsafe.Add(a, uint32(l))))
	*(*float32)(unsafe.Add(a, uint32(k))) = base.F32_convert_i32_s(bE)
	D = 4
	bF = int32(*(*int16)(unsafe.Add(a, uint32(l+2))))
	*(*float32)(unsafe.Add(a, uint32(k+D))) = base.F32_convert_i32_s(bF)
	aO = 8
	bG = int32(*(*int16)(unsafe.Add(a, uint32(l+D))))
	*(*float32)(unsafe.Add(a, uint32(k+aO))) = base.F32_convert_i32_s(bG)
	bH = int32(*(*int16)(unsafe.Add(a, uint32(l+6))))
	*(*float32)(unsafe.Add(a, uint32(k+12))) = base.F32_convert_i32_s(bH)
	aP = k + 16
	aQ = l + aO
	aR = aN - D
	if aR != 0 {
		k = aP
		aN = aR
		l = aQ
		goto M
	}
	if aM == 0 {
		goto a
	}
	aS = aP
	aT = aQ
	goto u
q:
	n = l0
	aX = l3 & -4
	o = l2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*float32)(unsafe.Add(a, uint32(n))) = base.F32_convert_i32_u(bJ)
	G = 4
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	*(*float32)(unsafe.Add(a, uint32(n+G))) = base.F32_convert_i32_u(bK)
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	*(*float32)(unsafe.Add(a, uint32(n+8))) = base.F32_convert_i32_u(bL)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	*(*float32)(unsafe.Add(a, uint32(n+12))) = base.F32_convert_i32_u(bM)
	aY = n + 16
	aZ = o + G
	a0 = aX - G
	if a0 != 0 {
		n = aY
		aX = a0
		o = aZ
		goto N
	}
	if aW == 0 {
		goto a
	}
	a1 = aY
	a2 = aZ
	goto r
m:
	bb = l0
	bc = l2
	bd = l1
	goto o
k:
	bj = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(r)))%32)) | int64(bi))
	if uint32(r) <= 1023 {
		goto O
	}
	bl = bj
	bm = r
P:
	bn = bl + bm<<10
	goto l
O:
	bk = base.I32_clz(r) - 21
	bl = bj - bk<<20
	bm = r << (uint(bk) % 32)
	goto P
}
func Fn6262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var J, c, K, d, L, N, O, P, Q, R, S, T, s, t, U, V int32
	var W, e, X, f, bl, Y, Z, bm, aa, bn, bo, ab, ac, ad, ae, af int32
	var u, v, ag, bp, ah, ai, g, aj, h, bq, ak, al, br, am, bs, bt int32
	var an, ao, ap, aq, ar, w, x, as, bu, at, au, i, av, j, bv, aw int32
	var bw, ax, bx, by, ay, az, aA, aB, aC, y, z, aD, bz, aE, aF, k int32
	var aG, l, bA, aH, bB, aI, bC, bD, aJ, aK, aL, aM, aN, A, B, aO int32
	var bE, aP, aQ, n, aR, o, bF, bG, bH, bI, aS, aT, aU, aV, aW, aX int32
	var C, D, aY, bJ, aZ, a0, E, F, G, a1, bK, a2, a3, a4, a5, a6 int32
	var a7, a8, p, q, a9, bL, bM, bN, bO, ba, bb, H, I, bc, bd, be int32
	var r, bf, bg, bh, bi, bj, bk int32
	var bP, bQ, bR, bS, bT float32
	switch l1 {
	case 0:
		goto b
	case 1, 8:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto a
	default:
	case 11:
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
i:
	H = l0
	I = l2
	bc = l3
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	be = bd << 16 & -2147483648
	r = bd & 32767
	if r != 0 {
		goto k
	}
	bj = be
l:
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(bj) << 32
	bk = bc - 1
	if bk != 0 {
		H = H + 8
		I = I + 2
		bc = bk
		goto j
	}
	goto a
b:
	E = (l3 - l1) & 3
	if E == 0 {
		goto m
	}
	F = l0
	G = l2
	a1 = E
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_convert_i32_s(bK)
	a2 = 1
	a3 = G + a2
	a4 = F + 8
	a5 = a1 - a2
	if a5 != 0 {
		F = a4
		G = a3
		a1 = a5
		goto n
	}
	a6 = a4
	a7 = a3
	a8 = l1 + E
o:
	if 4294967292 < uint32(l1-l3) {
		goto a
	}
	p = a6
	q = a7
	a9 = l3 - a8
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_s(bL)
	bM = int32(*(*int8)(unsafe.Add(a, uint32(q+1))))
	*(*float64)(unsafe.Add(a, uint32(p+8))) = base.F64_convert_i32_s(bM)
	bN = int32(*(*int8)(unsafe.Add(a, uint32(q+2))))
	*(*float64)(unsafe.Add(a, uint32(p+16))) = base.F64_convert_i32_s(bN)
	bO = int32(*(*int8)(unsafe.Add(a, uint32(q+3))))
	*(*float64)(unsafe.Add(a, uint32(p+24))) = base.F64_convert_i32_s(bO)
	ba = 4
	bb = a9 - ba
	if bb != 0 {
		p = p + 32
		q = q + ba
		a9 = bb
		goto p
	}
	goto a
c:
	aQ = l3 & 3
	if 4 <= uint32(l3) {
		goto q
	}
	aW = l0
	aX = l2
r:
	C = aW
	D = aX
	aY = aQ
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(bJ)
	aZ = 1
	a0 = aY - aZ
	if a0 != 0 {
		C = C + 8
		D = D + aZ
		aY = a0
		goto s
	}
	goto a
d:
	aF = l3 & 3
	if 4 <= uint32(l3) {
		goto t
	}
	aM = l0
	aN = l2
u:
	A = aM
	B = aN
	aO = aF
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*int16)(unsafe.Add(a, uint32(B))))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_s(bE)
	aP = aO - 1
	if aP != 0 {
		A = A + 8
		B = B + 2
		aO = aP
		goto v
	}
	goto a
e:
	au = l3 & 3
	if 4 <= uint32(l3) {
		goto w
	}
	aB = l0
	aC = l2
x:
	y = aB
	z = aC
	aD = au
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(bz)
	aE = aD - 1
	if aE != 0 {
		y = y + 8
		z = z + 2
		aD = aE
		goto y
	}
	goto a
f:
	ai = l3 & 3
	if 4 <= uint32(l3) {
		goto z
	}
	aq = l0
	ar = l2
A:
	w = aq
	x = ar
	as = ai
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_s(bu)
	at = as - 1
	if at != 0 {
		w = w + 8
		x = x + 4
		as = at
		goto B
	}
	goto a
g:
	W = l3 & 3
	if 4 <= uint32(l3) {
		goto C
	}
	ae = l0
	af = l2
D:
	u = ae
	v = af
	ag = W
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(bp)
	ah = ag - 1
	if ah != 0 {
		u = u + 8
		v = v + 4
		ag = ah
		goto E
	}
	goto a
h:
	J = l3 & 3
	if 4 <= uint32(l3) {
		goto F
	}
	S = l0
	T = l2
G:
	s = S
	t = T
	U = J
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*float32)(unsafe.Add(a, uint32(t)))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_promote_f32(bT)
	V = U - 1
	if V != 0 {
		s = s + 8
		t = t + 4
		U = V
		goto H
	}
	goto a
F:
	c = l0
	K = l3 & -4
	d = l2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*float32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_promote_f32(bP)
	L = 8
	N = 4
	bQ = *(*float32)(unsafe.Add(a, uint32(d+N)))
	*(*float64)(unsafe.Add(a, uint32(c+L))) = base.F64_promote_f32(bQ)
	O = 16
	bR = *(*float32)(unsafe.Add(a, uint32(d+L)))
	*(*float64)(unsafe.Add(a, uint32(c+O))) = base.F64_promote_f32(bR)
	bS = *(*float32)(unsafe.Add(a, uint32(d+12)))
	*(*float64)(unsafe.Add(a, uint32(c+24))) = base.F64_promote_f32(bS)
	P = c + 32
	Q = d + O
	R = K - N
	if R != 0 {
		c = P
		K = R
		d = Q
		goto I
	}
	if J == 0 {
		goto a
	}
	S = P
	T = Q
	goto G
C:
	e = l0
	X = l3 & -4
	f = l2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(bl)
	Y = 8
	Z = 4
	bm = *(*int32)(unsafe.Add(a, uint32(f+Z)))
	*(*float64)(unsafe.Add(a, uint32(e+Y))) = base.F64_convert_i32_u(bm)
	aa = 16
	bn = *(*int32)(unsafe.Add(a, uint32(f+Y)))
	*(*float64)(unsafe.Add(a, uint32(e+aa))) = base.F64_convert_i32_u(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*float64)(unsafe.Add(a, uint32(e+24))) = base.F64_convert_i32_u(bo)
	ab = e + 32
	ac = f + aa
	ad = X - Z
	if ad != 0 {
		e = ab
		X = ad
		f = ac
		goto J
	}
	if W == 0 {
		goto a
	}
	ae = ab
	af = ac
	goto D
z:
	g = l0
	aj = l3 & -4
	h = l2
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_s(bq)
	ak = 8
	al = 4
	br = *(*int32)(unsafe.Add(a, uint32(h+al)))
	*(*float64)(unsafe.Add(a, uint32(g+ak))) = base.F64_convert_i32_s(br)
	am = 16
	bs = *(*int32)(unsafe.Add(a, uint32(h+ak)))
	*(*float64)(unsafe.Add(a, uint32(g+am))) = base.F64_convert_i32_s(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*float64)(unsafe.Add(a, uint32(g+24))) = base.F64_convert_i32_s(bt)
	an = g + 32
	ao = h + am
	ap = aj - al
	if ap != 0 {
		g = an
		aj = ap
		h = ao
		goto K
	}
	if ai == 0 {
		goto a
	}
	aq = an
	ar = ao
	goto A
w:
	i = l0
	av = l3 & -4
	j = l2
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(bv)
	aw = 8
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(j+2))))
	*(*float64)(unsafe.Add(a, uint32(i+aw))) = base.F64_convert_i32_u(bw)
	ax = 4
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(j+ax))))
	*(*float64)(unsafe.Add(a, uint32(i+16))) = base.F64_convert_i32_u(bx)
	by = int32(*(*uint16)(unsafe.Add(a, uint32(j+6))))
	*(*float64)(unsafe.Add(a, uint32(i+24))) = base.F64_convert_i32_u(by)
	ay = i + 32
	az = j + aw
	aA = av - ax
	if aA != 0 {
		i = ay
		av = aA
		j = az
		goto L
	}
	if au == 0 {
		goto a
	}
	aB = ay
	aC = az
	goto x
t:
	k = l0
	aG = l3 & -4
	l = l2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(*(*int16)(unsafe.Add(a, uint32(l))))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_s(bA)
	aH = 8
	bB = int32(*(*int16)(unsafe.Add(a, uint32(l+2))))
	*(*float64)(unsafe.Add(a, uint32(k+aH))) = base.F64_convert_i32_s(bB)
	aI = 4
	bC = int32(*(*int16)(unsafe.Add(a, uint32(l+aI))))
	*(*float64)(unsafe.Add(a, uint32(k+16))) = base.F64_convert_i32_s(bC)
	bD = int32(*(*int16)(unsafe.Add(a, uint32(l+6))))
	*(*float64)(unsafe.Add(a, uint32(k+24))) = base.F64_convert_i32_s(bD)
	aJ = k + 32
	aK = l + aH
	aL = aG - aI
	if aL != 0 {
		k = aJ
		aG = aL
		l = aK
		goto M
	}
	if aF == 0 {
		goto a
	}
	aM = aJ
	aN = aK
	goto u
q:
	n = l0
	aR = l3 & -4
	o = l2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(bF)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	*(*float64)(unsafe.Add(a, uint32(n+8))) = base.F64_convert_i32_u(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	*(*float64)(unsafe.Add(a, uint32(n+16))) = base.F64_convert_i32_u(bH)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	*(*float64)(unsafe.Add(a, uint32(n+24))) = base.F64_convert_i32_u(bI)
	aS = n + 32
	aT = 4
	aU = o + aT
	aV = aR - aT
	if aV != 0 {
		n = aS
		aR = aV
		o = aU
		goto N
	}
	if aQ == 0 {
		goto a
	}
	aW = aS
	aX = aU
	goto r
m:
	a6 = l0
	a7 = l2
	a8 = l1
	goto o
k:
	bf = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(r)))%32)) | int64(be))
	if uint32(r) <= 1023 {
		goto O
	}
	bh = bf
	bi = r
P:
	bj = bh + bi<<10
	goto l
O:
	bg = base.I32_clz(r) - 21
	bh = bf - bg<<20
	bi = r << (uint(bg) % 32)
	goto P
}
func Fn6611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bR, l, aM, bS, c, E, y, aa, aN, aO, bT, bU, F, bV, G, bW int32
	var bX, bY, bZ, ab, b0, b1, b2, ac, aP, aQ, ad, aR, ae, af, aS, aT int32
	var aU, aV, aW, aX, aY, g, h, aZ, a0, a1, a2, a3, a4, a5, a6, H int32
	var b3, ag, I, d, b4, n, ah, a7, ai, q, a8, b5, b6, a9, aj, ak int32
	var al, ba, b7, b8, b9, ca, cb, cc, bb, z, am, bc, bd, cd, ce, J int32
	var cf, K, cg, ch, ci, cj, an, ck, cl, cm, ao, be, bf, ap, aq, bg int32
	var bh, bi, bj, bk, ar, bl, r, s, bm, bn, bo, bp, bq, br, L, cn int32
	var as, N, e, co, o, at, bs, au, t, bt, cp, cq, bu, av, aw, ax int32
	var bv, cr, cs, ct, cu, cv, cw, bw, j, k, cx, bx, cy, ay, cz, az int32
	var cA, cB, A, O, by, cC, bz, i, bA, bB, bC, u, B, P, cD, cE int32
	var cF, bD, Q, cG, R, aA, C, p, S, cH, cI, aB, aC, cJ, cK, T int32
	var cL, U, cM, V, aD, v, W, cN, aE, aF, bE, bF, aG, bG, bH, X int32
	var cO, cP, cQ, cR, cS, cT, cU, Y, w, bI, D, Z, cV, aH, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, f, bJ, x, bK, c6, c7, bL, aI int32
	var aJ, aK, bM, c8, c9, da, db, dc, bN int32
	var dd, de, df, dg, dh, di, dj, dk, dl, bO, dm, dn, do, dp, dq, bP int64
	var dr, bQ, aL int64
	_, _, _, _ = cF, cJ, cK, cN
	bR = m.G0
	l = bR - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l2
	if l4 != 0 {
		goto v
	}
	az = l2
w:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(cA+48))) = base.I64_extend_i32_u(int32(uint32(cB)>>8)) | -541165879296
	A = az & -4
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch az&3 - 1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	Y = A + 12
g:
	dr = int64(*(*uint32)(unsafe.Add(a, uint32(Y))))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = dr | -498216206336
	w = 1
	bI = O + 24
	bQ = *(*int64)(unsafe.Add(a, uint32(bI)))
	if uint64(bQ) < 18446743571198377984 {
		goto c
	}
	D = base.I32_wrap_i64(bQ)
	Z = D & -1048576
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cV != 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	cW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)+8))))
	if cW == 0 {
		goto c
	}
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z+int32(uint32(D)>>6)&16380-192)))))
	if int32(uint32(cX)>>(uint(int32(uint32(D)>>3))%32))&1 != 0 {
		goto c
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+16)))
	if cY == 1 {
		goto A
	}
B:
	c3 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(D&-4096)+4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4<<2)+uint32(_consts[10])))
	m.StepsLeft = b - 1
	Fn3508(m, c3, D, c5)
	a = m.M
	b = m.StepsLeft
c:
	aL = *(*int64)(unsafe.Add(a, uint32(l+8)))
	*(*int64)(unsafe.Add(a, uint32(bI))) = aL
	if uint64(aL) < 18446743571198377984 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aL)&-1048576)))
	if f == 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if bJ != O {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(w) < uint32(x) {
		goto C
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bL = c7 + x
	if uint32(bL) < uint32(w) {
		goto h
	}
	aI = 2
	aJ = bL
D:
	if uint32(w) < uint32(x) {
		goto E
	}
	aK = x
F:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = aK
	if uint32(aI) < uint32(aJ) {
		goto G
	}
	bM = aI
H:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = bM - aK
I:
	bN = w
J:
	m.G0 = l + 16
	m.StepsLeft = b
	return bN
v:
	aM = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(bS+40)))
	E = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if E&3 == aM {
		goto K
	}
	z = c + 12
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(am-8)))
	if uint32(bc) < uint32(l4) {
		goto L
	}
	if l4 != 0 {
		ao = am
		goto n
	}
	j = am
	k = z
a:
	*(*int32)(unsafe.Add(a, uint32(j-12))) = l4
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	bx = cx - 16
	cy = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = cy
	ay = 1
o:
	if ay == 0 {
		bN = aM
		goto J
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	az = cz
	goto w
K:
	y = c + 12
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aa-8)))
	if uint32(aN) < uint32(l4) {
		goto M
	}
	if l4 != 0 {
		ac = aa
		goto p
	}
	j = aa
	k = y
	goto a
p:
	aP = E - -64
	aQ = l4 << 3
	ad = aQ - 8
	aR = 56
	if ad&aR != aR {
		goto N
	}
	aX = aP
	aY = ac
O:
	if 56 <= uint32(ad) {
		goto P
	}
Q:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if b3 != 0 {
		j = H
		k = y
		goto a
	}
	ag = H
	I = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int64)(unsafe.Add(a, uint32(ag)))
	if uint64(bO) < 18446743571198377984 {
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bO)&-1048576)))
	if d == 0 {
		goto q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(H-16)))
	n = int32(uint32(b4)>>21) + I
	ah = l4 - I
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+188))
	ai = c | 1
	if a7 != ai {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(n) < uint32(q) {
		goto S
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	a9 = b6 + q
	if uint32(a9) < uint32(n) {
		goto i
	}
	aj = n + ah
	ak = a9
T:
	if uint32(n) < uint32(q) {
		goto U
	}
	al = q
V:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = al
	if uint32(aj) < uint32(ak) {
		goto W
	}
	ba = aj
X:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ba - al
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = cc
	k = y
	goto a
Z:
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	ac = b2
	goto p
M:
	if aN != 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+9)))
	if bT&64 == 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aO)))
	F = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(F)+72))
	G = *(*int32)(unsafe.Add(a, uint32(bV+56)))
	bW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if bW != c {
		goto aa
	}
	ab = F + 1140
r:
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if b0 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6407(m, l0, c)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	b1 = Fn6989(m, c, l0, l4)
	a = m.M
	b = m.StepsLeft
	if b1 != 0 {
		goto Z
	}
	ay = 0
	goto o
ab:
	ab = F + 1148
	goto r
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if bX != 0 {
		goto ac
	}
ad:
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if c != bZ {
		goto d
	}
	ab = F + 1156
	goto r
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(G)+36))
	if c == bY {
		goto ab
	}
	goto ad
N:
	ae = aP
	af = ac
	aS = 0 - (int32(uint32(ad)>>3)+1)&7
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(af))) = dd
	aT = 8
	aU = ae + aT
	aV = af + aT
	aW = aS + 1
	if aW != 0 {
		ae = aU
		af = aV
		aS = aW
		goto ae
	}
	aX = aU
	aY = aV
	goto O
P:
	g = aX
	h = aY
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(h))) = de
	aZ = 8
	df = *(*int64)(unsafe.Add(a, uint32(g+aZ)))
	*(*int64)(unsafe.Add(a, uint32(h+aZ))) = df
	a0 = 16
	dg = *(*int64)(unsafe.Add(a, uint32(g+a0)))
	*(*int64)(unsafe.Add(a, uint32(h+a0))) = dg
	a1 = 24
	dh = *(*int64)(unsafe.Add(a, uint32(g+a1)))
	*(*int64)(unsafe.Add(a, uint32(h+a1))) = dh
	a2 = 32
	di = *(*int64)(unsafe.Add(a, uint32(g+a2)))
	*(*int64)(unsafe.Add(a, uint32(h+a2))) = di
	a3 = 40
	dj = *(*int64)(unsafe.Add(a, uint32(g+a3)))
	*(*int64)(unsafe.Add(a, uint32(h+a3))) = dj
	a4 = 48
	dk = *(*int64)(unsafe.Add(a, uint32(g+a4)))
	*(*int64)(unsafe.Add(a, uint32(h+a4))) = dk
	a5 = 56
	dl = *(*int64)(unsafe.Add(a, uint32(g+a5)))
	*(*int64)(unsafe.Add(a, uint32(h+a5))) = dl
	a6 = -64
	if g != E+aQ {
		g = g - a6
		h = h - a6
		goto af
	}
	goto Q
ag:
	j = H
	k = y
	goto a
q:
	bb = I + 1
	if l4 != bb {
		ag = ag + 8
		I = bb
		goto R
	}
	goto ag
i:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if b7 != 1 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ai&-1048576)))
	if b8 != 0 {
		goto j
	}
	if a7 != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = ai
	ca = *(*int32)(unsafe.Add(a, uint32(d)+172))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(ca) < uint32(cb) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
j:
	goto Y
S:
	a8 = n + ah
	if uint32(a8) < uint32(q) {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	aj = a8
	ak = b5 + q
	goto T
U:
	al = n
	goto V
W:
	ba = ak
	goto X
aj:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	b9 = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if b9 == 0 {
		goto aj
	}
	goto ai
n:
	be = E & -4
	bf = l4 & 3
	if bf == 0 {
		goto ak
	}
	ap = be - 8
	aq = ao
	bg = bf
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = dm
	bh = 8
	bi = aq + bh
	bj = bg - 1
	if bj != 0 {
		ap = ap - bh
		aq = bi
		bg = bj
		goto al
	}
	bk = bi
	ar = l4 & -4
am:
	if 3 <= uint32(l4-1) {
		goto an
	}
ao:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if cn != 0 {
		j = L
		k = z
		goto a
	}
	as = L
	N = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int64)(unsafe.Add(a, uint32(as)))
	if uint64(bP) < 18446743571198377984 {
		goto s
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bP)&-1048576)))
	if e == 0 {
		goto s
	}
	co = *(*int32)(unsafe.Add(a, uint32(L-16)))
	o = int32(uint32(co)>>21) + N
	at = l4 - N
	bs = *(*int32)(unsafe.Add(a, uint32(e)+188))
	au = c | 1
	if bs != au {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(o) < uint32(t) {
		goto aq
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+196))
	bu = cq + t
	if uint32(bu) < uint32(o) {
		goto k
	}
	av = o + at
	aw = bu
ar:
	if uint32(o) < uint32(t) {
		goto as
	}
	ax = t
at:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = ax
	if uint32(av) < uint32(aw) {
		goto au
	}
	bv = av
av:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = bv - ax
aw:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = cw
	k = z
	goto a
ax:
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	ao = cm
	goto n
L:
	if bc != 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+9)))
	if cd&64 == 0 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(bd)))
	J = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(J)+72))
	K = *(*int32)(unsafe.Add(a, uint32(cf+56)))
	cg = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if cg != c {
		goto ay
	}
	an = J + 1140
t:
	ck = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ck != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6407(m, l0, c)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b - 1
	cl = Fn6989(m, c, l0, l4)
	a = m.M
	b = m.StepsLeft
	if cl != 0 {
		goto ax
	}
	ay = 0
	goto o
az:
	an = J + 1148
	goto t
ay:
	ch = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if ch != 0 {
		goto aA
	}
aB:
	cj = *(*int32)(unsafe.Add(a, uint32(K)+84))
	if c != cj {
		goto e
	}
	an = J + 1156
	goto t
aA:
	ci = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if c == ci {
		goto az
	}
	goto aB
ak:
	bk = ao
	ar = l4
	goto am
an:
	bl = 3
	r = ar<<(uint(bl)%32) - l4<<(uint(bl)%32) + be - 32
	s = bk
	bm = ar
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = 24
	dn = *(*int64)(unsafe.Add(a, uint32(r+bn)))
	*(*int64)(unsafe.Add(a, uint32(s))) = dn
	bo = 8
	bp = 16
	do = *(*int64)(unsafe.Add(a, uint32(r+bp)))
	*(*int64)(unsafe.Add(a, uint32(s+bo))) = do
	dp = *(*int64)(unsafe.Add(a, uint32(r+bo)))
	*(*int64)(unsafe.Add(a, uint32(s+bp))) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(s+bn))) = dq
	bq = 32
	br = bm - 4
	if br != 0 {
		r = r - bq
		s = s + bq
		bm = br
		goto aC
	}
	goto ao
aD:
	j = L
	k = z
	goto a
s:
	bw = N + 1
	if l4 != bw {
		as = as + 8
		N = bw
		goto ap
	}
	goto aD
k:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if cr != 1 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(au&-1048576)))
	if cs != 0 {
		goto l
	}
	if bs != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = au
	cu = *(*int32)(unsafe.Add(a, uint32(e)+172))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(cu) < uint32(cv) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
l:
	goto aw
aq:
	bt = o + at
	if uint32(bt) < uint32(t) {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+196))
	av = bt
	aw = cp + t
	goto ar
as:
	ax = o
	goto at
au:
	bv = aw
	goto av
aG:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	ct = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if ct == 0 {
		goto aG
	}
	goto aF
y:
	Y = A + 28
	goto g
z:
	by = 0
	cC = m.G0
	bz = 32
	i = cC - bz
	m.G0 = i
	bA = *(*int32)(unsafe.Add(a, uint32(A)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = by
	bB = A + bz
	m.StepsLeft = b - 1
	bC = Fn7352(m, bA, i+8)
	a = m.M
	b = m.StepsLeft
	if bC == by {
		X = bB
		goto m
	}
	u = bA
	B = bC
	P = bB
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+24)))
	if uint32((cE-1)&255) < 2 {
		X = P
		goto m
	}
	cF = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(B)+280)), base.Ui32(int32(1))))
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+276))))
	Q = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if Q != 0 {
		goto aI
	}
aJ:
	cJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(B)+280)), base.Ui32(int32(1))))
f:
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	bG = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = b - 1
	bH = Fn7352(m, bG, i+8)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		u = bG
		B = bH
		P = aG
		goto aH
	}
	X = aG
m:
	cO = *(*int32)(unsafe.Add(a, uint32(X+8)))
	m.StepsLeft = b - 1
	cP = Fn7170(m, cO)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	m.G0 = i + 32
	cU = *(*int32)(unsafe.Add(a, uint32(cT+56)))
	Y = cU + 836
	goto g
x:
	Y = A + 12
	goto g
aK:
	m.StepsLeft = b - 1
	Fn10874(m, v, T)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	m.StepsLeft = b - 1
	Fn10874(m, C, Q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	cK = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(B)+280)), base.Ui32(int32(1))))
	T = *(*int32)(unsafe.Add(a, uint32(p)+132))
	if T == 0 {
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	U = u - cL
	cM = *(*int32)(unsafe.Add(a, uint32(p)+128))
	V = 0
	aD = T
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(uint32(aD-V)>>1) + V
	if uint32(T) <= uint32(v) {
		goto aK
	}
	W = *(*int32)(unsafe.Add(a, uint32(cM+v<<2)))
	if W != U {
		goto aO
	}
	bE = 12
	m.StepsLeft = b - 1
	Fn7090(m, i+bE, p+104, v, p+84)
	a = m.M
	b = m.StepsLeft
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	if uint32(bE) < uint32(bF) {
		goto f
	}
	if int32(1)<<(uint(bF)%32)&4246 != 0 {
		X = P
		goto m
	}
	goto f
aI:
	cG = *(*int32)(unsafe.Add(a, uint32(bD)))
	R = 0
	aA = Q
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(uint32(aA-R)>>1) + R
	if uint32(Q) <= uint32(C) {
		goto aL
	}
	p = *(*int32)(unsafe.Add(a, uint32(cG+C<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cH = base.B2i32(uint32(u) < uint32(S))
	if cH == 0 {
		goto aQ
	}
aR:
	if uint32(u) < uint32(S) {
		goto aS
	}
	aB = aA
aT:
	if uint32(u) < uint32(S) {
		goto aU
	}
	aC = C + 1
aV:
	if aB != aC {
		R = aC
		aA = aB
		goto aP
	}
	goto aJ
aQ:
	cI = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(u) < uint32(S+cI) {
		goto aM
	}
	goto aR
aS:
	aB = C
	goto aT
aU:
	aC = R
	goto aV
aO:
	cN = base.B2i32(uint32(U) < uint32(W))
	if uint32(U) < uint32(W) {
		goto aW
	}
	aE = aD
aX:
	if uint32(U) < uint32(W) {
		goto aY
	}
	aF = v + 1
aZ:
	if aE != aF {
		V = aF
		aD = aE
		goto aN
	}
	goto f
aW:
	aE = v
	goto aX
aY:
	aF = V
	goto aZ
A:
	cZ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+68))
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+172)))
	if c0 != c2 {
		goto c
	}
	goto B
a0:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto I
h:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if c8 != 1 {
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(O&-1048576)))
	if c9 != 0 {
		goto b
	}
	if bJ != 0 {
		goto a1
	}
u:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = O
	db = *(*int32)(unsafe.Add(a, uint32(f)+172))
	dc = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(db) < uint32(dc) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto b
C:
	bK = 2
	if uint32(bK) < uint32(x) {
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aI = bK
	aJ = c6 + x
	goto D
E:
	aK = w
	goto F
G:
	bM = aJ
	goto H
a1:
	m.StepsLeft = b - 1
	da = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if da == 0 {
		goto a0
	}
	goto u
	goto u
}
func Fn6643(m *base.Module, l0 int32, l1 int32) int32 {
	var d uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, bR, k, aC, q, bS, aD, bT, aE, L, N, aF, aG, aH, aI, aJ int32
	var O, w, x, aK, aL, y, P, z, Q, A, R, bU, aM, aN, S, aO int32
	var aP, B, l, aQ, bV, bW, r, T, bX, U, V, bY, aR, aS, bZ, aT int32
	var aU, aV, b0, aW, b1, W, X, aX, Y, aY, aZ, Z, C, b2, a0, a1 int32
	var a2, a3, D, n, a4, b3, b4, s, aa, b5, ab, ac, b6, a5, a6, b7 int32
	var a7, a8, a9, b8, ba, ad, E, bb, ae, c, bc, bd, af, be, h, b9 int32
	var ag, t, ah, ca, bf, cb, e, bg, cc, i, cd, ce, f, cf, o, bh int32
	var cg, F, ch, j, ci, bi, g, cj, ck, cl, ai, bj, bk, bl, cm, aj int32
	var G, bm, cn, bn, bo, H, co, bp, bq, br, bs, ak, al, am, an, ao int32
	var cp, ap, I, cq, aq, ar, as, cr, bt, cs, bu, bv, ct, cu, bw, cv int32
	var cw, bx, cx, cy, cz, cA, at, cB, cC, by, cD, cE, bz, bA, cF, cG int32
	var bB, cH, cI, bC, cJ, cK, cL, cM, au, cN, cO, bD, cP, cQ, bE, bF int32
	var cR, cS, bG, cT, cU, bH, cV, cW, cX, cY, av, cZ, c0, bI, c1, bJ int32
	var c2, aw, bK, c3, J, c4, c5, c6, u, ax, c7, ay, az, c8, bL, bM int32
	var c9, bN, bO, bP, da, db, dc, bQ, v int32
	var p, dd, de, df, dg, dh, di, aA, dj, dk, dl, K, dm, dn, do, dp int64
	_, _, _, _, _, _, _, _, _, _, _ = bZ, b7, cq, cr, cB, cD, cN, cP, cZ, c1, c9
	aB = 0
	bR = m.G0
	k = bR - 16
	m.G0 = k
	aC = 32
	if uint32(aC) <= uint32(l1) {
		goto r
	}
	q = l1
s:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(q) <= uint32(bS) {
		goto i
	}
	aD = 1
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = q - bT
	if aE != aD {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == 4 {
		X = aD
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w == 0 {
		y = O
		P = aB
		z = 1
		goto k
	}
	if 268435455 < uint32(w) {
		E = 0
		goto b
	}
	x = 1
	aK = 3
	aL = w << (uint(aK) % 32)
	y = O
	P = x
	z = w<<(uint(x)%32) | base.B2i32(uint32(aK) < uint32(x<<(uint(0-base.I32_clz(aL-x))%32)-aL))
k:
	m.StepsLeft = b - 1
	Q = Fn1061(m, z<<2)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		E = 0
		goto b
	}
	if P == 0 {
		W = y
		goto l
	}
	A = y
	R = Q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = bU
	aM = 4
	aN = A + aM
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = S + aO<<2
	if uint32(aN) < uint32(aP) {
		A = aN
		R = R + aM
		goto u
	}
	if aO == 0 {
		goto v
	}
	B = S
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	if l != 0 {
		goto x
	}
y:
	aW = B + 4
	if uint32(aW) < uint32(aP) {
		B = aW
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = b1
l:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
z:
	ad = 1
m:
	E = ad
b:
	if E != 0 {
		goto i
	}
	v = aB
a:
	m.G0 = k + 16
	m.StepsLeft = b
	return v
c:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8620037
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) <= uint32(bb) {
		goto A
	}
	ae = bb
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	c = Fn1061(m, 72)
	a = m.M
	b = m.StepsLeft
	bc = 0
	bd = base.B2i32(c != bc)
	if c == bc {
		v = bd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2088960
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(af)
	be = 12
	h = c + be
	b9 = m.G0
	ag = b9 - 16
	m.G0 = ag
	t = ag + be
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	ah = *(*int32)(unsafe.Add(a, _consts[33]))
	if base.B2i32(ah < af)|base.B2i32(ah&2147483646 == 2) != 0 {
		goto C
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ca&-2147483648 | ah
	bf = 0
D:
	if bf == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8609022
	base.Wasm_trap_unreachable()
	for {
	}
r:
	q = aC
	goto s
j:
	aX = 0
	m.StepsLeft = b - 1
	Y = Fn1061(m, X<<2)
	a = m.M
	b = m.StepsLeft
	if Y == aX {
		E = aX
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aY == 0 {
		goto n
	}
	aZ = 4
	Z = Y
	C = aZ
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = b2
	a0 = 4
	a1 = C + a0
	if uint32(a1) < uint32(aY<<2+aZ) {
		Z = Z + a0
		C = a1
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a2 == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = a3
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	if n != 0 {
		goto H
	}
I:
	ba = D + 4
	if uint32(ba) < uint32(a3+a2<<2) {
		D = ba
		goto G
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	goto z
t:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = L + aE
	if base.B2i32(uint32(N) < uint32(L))|base.B2i32(268435455 < uint32(N)) != 0 {
		ad = 0
		goto m
	}
	aF = 0
	aG = 2
	aH = (aF - base.I32_clz(N<<(uint(aG)%32)-1)) & 31
	if uint32(aH) < uint32(aG) {
		ad = aF
		goto m
	}
	aI = int32(uint32(int32(1)<<(uint(aH)%32)) >> 2)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aJ != 4 {
		y = aJ
		P = L
		z = aI
		goto k
	}
	X = aI
	goto j
v:
	W = S
	goto l
x:
	aQ = l + 12
	bV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if bV == 0 {
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if bW == 0 {
		goto d
	}
	r = l + 24
J:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	bX = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(r))), base.Ui32(T), base.Ui32(T|-2147483648)))
	if T != bX {
		goto J
	}
	U = l + 20
K:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	bY = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(U))), base.Ui32(V), base.Ui32(V+1)))
	if V != bY {
		goto K
	}
	aR = 2147483647
	aS = 0
	bZ = base.AtomicNotify(m, U, aS, aR)
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if aT&aR == aS {
		goto d
	}
	aU = aT
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, r, 0, aU)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if aV&2147483647 != 0 {
		aU = aV
		goto L
	}
d:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if b0 == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto y
H:
	a4 = n + 12
	b3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if b3 == 0 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if b4 == 0 {
		goto e
	}
	s = n + 24
M:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	b5 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(s))), base.Ui32(aa), base.Ui32(aa|-2147483648)))
	if aa != b5 {
		goto M
	}
	ab = n + 20
N:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	b6 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ab))), base.Ui32(ac), base.Ui32(ac+1)))
	if ac != b6 {
		goto N
	}
	a5 = 2147483647
	a6 = 0
	b7 = base.AtomicNotify(m, ab, a6, a5)
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a7&a5 == a6 {
		goto e
	}
	a8 = a7
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, s, 0, a8)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a9&2147483647 != 0 {
		a8 = a9
		goto O
	}
e:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if b8 == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto I
A:
	v = 1
	goto a
P:
	v = bd
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cc != 1 {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8620929
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bf = 28
	goto D
E:
	cb = m.G0
	e = cb - 48
	p = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = p
	dd = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(h))) = dd
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	de = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = de
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = p
	df = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = df
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = p
	dg = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dg
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = p
	dh = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = dh
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = p
	di = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = di
	if t == 0 {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bg & 2147483647
	if 0 <= bg {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
o:
	m.G0 = ag + 16
	goto Q
S:
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(db+aw<<2-4))) = c
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = int32(int64(dc) | int64(int32(1)<<(uint(ae)%32)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bQ) < uint32(q) {
		ae = bQ
		goto B
	}
	goto P
p:
	if bJ != 0 {
		goto T
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if c5 == 0 {
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if c6 == 0 {
		goto f
	}
	u = c + 24
U:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	c7 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(u))), base.Ui32(ax), base.Ui32(ax|-2147483648)))
	if ax != c7 {
		goto U
	}
	ay = c + 20
V:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	c8 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ay))), base.Ui32(az), base.Ui32(az+1)))
	if az != c8 {
		goto V
	}
	bL = 2147483647
	bM = 0
	c9 = base.AtomicNotify(m, ay, bM, bL)
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if bN&bL == bM {
		goto f
	}
	bO = bN
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, u, 0, bO)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if bP&2147483647 != 0 {
		bO = bP
		goto W
	}
f:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if da == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	v = 0
	goto a
X:
	cQ = m.G1
	bE = 40
	*(*int32)(unsafe.Add(a, uint32(cQ+bE))) = bt
	bF = 8529987
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR+bE)))
	m.StepsLeft = b - 1
	bG = Fn927(m, cS)
	a = m.M
	b = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, _consts[34]))
	if cT < 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	cU = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bH = cU
Z:
	cV = *(*int32)(unsafe.Add(a, _consts[35]))
	cW = *(*int32)(unsafe.Add(a, _consts[36]))
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if cX == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	cY = Fn1018(m, bF)
	a = m.M
	b = m.StepsLeft
	av = 25925896
	m.StepsLeft = b - 1
	cZ = Fn985(m, bF, cY, 1, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, av)
	a = m.M
	b = m.StepsLeft
aa:
	m.StepsLeft = b - 1
	c0 = Fn1018(m, bG)
	a = m.M
	b = m.StepsLeft
	bI = 25925896
	m.StepsLeft = b - 1
	c1 = Fn985(m, bG, c0, 1, bI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[36])) = cW
	*(*int32)(unsafe.Add(a, _consts[35])) = cV
	if base.B2i32(bH == 0) == 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	cE = m.G1
	bz = 40
	*(*int32)(unsafe.Add(a, uint32(cE+bz))) = ar
	bA = 8530192
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF+bz)))
	m.StepsLeft = b - 1
	bB = Fn927(m, cG)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, _consts[34]))
	if cH < 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	cI = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bC = cI
af:
	cJ = *(*int32)(unsafe.Add(a, _consts[35]))
	cK = *(*int32)(unsafe.Add(a, _consts[36]))
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if cL == 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	cM = Fn1018(m, bA)
	a = m.M
	b = m.StepsLeft
	au = 25925896
	m.StepsLeft = b - 1
	cN = Fn985(m, bA, cM, 1, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, au)
	a = m.M
	b = m.StepsLeft
ag:
	m.StepsLeft = b - 1
	cO = Fn1018(m, bB)
	a = m.M
	b = m.StepsLeft
	bD = 25925896
	m.StepsLeft = b - 1
	cP = Fn985(m, bB, cO, 1, bD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[36])) = cK
	*(*int32)(unsafe.Add(a, _consts[35])) = cJ
	if base.B2i32(bC == 0) == 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cs = m.G1
	bu = 40
	*(*int32)(unsafe.Add(a, uint32(cs+bu))) = bh
	bv = 8530256
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct+bu)))
	m.StepsLeft = b - 1
	bw = Fn927(m, cu)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, _consts[34]))
	if cv < 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	cw = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bx = cw
al:
	cx = *(*int32)(unsafe.Add(a, _consts[35]))
	cy = *(*int32)(unsafe.Add(a, _consts[36]))
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if cz == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	cA = Fn1018(m, bv)
	a = m.M
	b = m.StepsLeft
	at = 25925896
	m.StepsLeft = b - 1
	cB = Fn985(m, bv, cA, 1, at)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, at)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, at)
	a = m.M
	b = m.StepsLeft
am:
	m.StepsLeft = b - 1
	cC = Fn1018(m, bw)
	a = m.M
	b = m.StepsLeft
	by = 25925896
	m.StepsLeft = b - 1
	cD = Fn985(m, bw, cC, 1, by)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, by)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[36])) = cy
	*(*int32)(unsafe.Add(a, _consts[35])) = cx
	if base.B2i32(bx == 0) == 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	i = Fn1061(m, 36)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto ap
	}
aq:
	bJ = 0
	goto p
ap:
	*(*int32)(unsafe.Add(a, uint32(i))) = 3710
	cd = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ce
	f = i + 12
	cf = m.G0
	o = cf - 32
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aA
	dj = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = dj
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aA
	dk = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dk
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aA
	dl = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dl
	m.StepsLeft = b - 1
	bh = Fn1044(m, f)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		goto aj
	}
	cg = m.G0
	F = cg - 48
	m.G0 = F
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ch != 1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8620037
	base.Wasm_trap_unreachable()
	for {
	}
as:
	aj = 0
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	bm = G & 128
	cn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bn = G & 15
	if bn == aj {
		al = aj
		am = aj
		goto g
	}
	bo = m.G1
	H = bo + 52
	co = *(*int32)(unsafe.Add(a, uint32(H)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if co != bp&1073741823 {
		aq = 63
		goto h
	}
	if G&3 != 1 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bq == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bq - 1
	ar = 0
at:
	if ar != 0 {
		goto ad
	}
	if bl == 0 {
		bJ = 1
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	cr = base.B2i32(128 < as)
	if 128 < as {
		goto au
	}
	bt = 0
av:
	if 128 < as {
		goto X
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto aq
aw:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8591647
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	j = F + 12
	ci = m.G0
	bi = 48
	g = ci - bi
	m.G0 = g
	K = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = K
	dm = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = dm
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = K
	dn = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dn
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = K
	do = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = do
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = K
	dp = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dp
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = cj
	ck = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(j))) = ck
	cl = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cl
	m.G0 = g + bi
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai != 0 {
		goto ax
	}
ay:
	m.StepsLeft = b - 1
	bl = Fn1041(m, c, F+12, 3711, i)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto az
	}
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(cm)
aA:
	m.G0 = F + 48
	goto as
ax:
	if 3221225472 <= uint32(ai-1073743872) {
		goto aB
	}
	bk = 28
aC:
	if bk != 0 {
		goto aw
	}
	goto ay
aB:
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bj
	bk = bj
	goto aC
az:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	goto aA
h:
	ar = aq
	goto at
g:
	an = i + 16
aD:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	cp = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(an))), base.Ui32(ao), base.Ui32(al)))
	if ao != cp {
		goto aD
	}
	ap = 0
	if base.B2i32(bn == ap)|base.B2i32(bm == ap) == ap {
		goto aE
	}
aF:
	I = 0
	if base.B2i32(cn == I)&base.B2i32(I <= ao) != 0 {
		aq = I
		goto h
	}
	cq = base.AtomicNotify(m, an, int32(0), int32(1))
	aq = I
	goto h
q:
	if bm != 0 {
		goto aG
	}
aH:
	br = bp << 1 & (G << 29) >> 31 & 2147483647
	bs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ak
	if ak == bo+124 {
		al = br
		am = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ak-4))) = bs
	al = br
	am = H
	goto g
aG:
	*(*int32)(unsafe.Add(a, uint32(H)+80)) = i + 28
	goto aH
aE:
	*(*int32)(unsafe.Add(a, uint32(am)+80)) = 0
	goto aF
au:
	bt = 28
	goto av
ak:
	bx = 0
	goto al
an:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ao
ae:
	bC = 0
	goto af
ah:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ai
Y:
	bH = 0
	goto Z
ab:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ac
T:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = c2 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	if aw != 0 {
		goto S
	}
	bK = 0
	c3 = m.G0
	J = c3 - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(J))) = bK
	m.StepsLeft = b - 1
	c4 = Fn10873(m, 8584077, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = c4
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7115(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var R uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, bv, w, aw, ax, ay, az, aA, aB, bw, bx, f, d, aC, by, l int32
	var aD, aE, x, aF, S, T, aG, aH, aI, bz, aJ, aK, aL, aM, U, V int32
	var W, bA, aN, aO, X, Y, g, bB, Z, aP, aa, y, bC, n, o, bD int32
	var z, p, bE, bF, bG, aQ, ab, aR, bH, h, aS, e, bI, bJ, bK, aT int32
	var bL, c, ac, bM, bN, aU, q, ad, i, r, bO, s, aV, aW, A, aX int32
	var B, ae, aY, aZ, af, bP, a0, a1, a2, a3, C, ag, ah, bQ, a4, a5 int32
	var a6, a7, bR, D, bS, bT, j, k, a8, a9, ba, bb, bU, bV, bW, bX int32
	var bY, bZ, ai, b0, b1, aj, bc, b2, t, bd, E, b3, F, be, bf, u int32
	var G, b4, b5, ak, H, al, bg, b6, I, b7, J, b8, K, bh, bi, am int32
	var an, b9, ca, ao, L, ap, cb, N, v, O, cc, bj, cd, bk, ce, bl int32
	var bm, bn, bo, P, bp, cf, bq, cg, br, ch, bs, ci, bt, aq, ar, cj int32
	var bu, ck, cl, as, cm, cn, co, at, au, cp, Q, cq int32
	_, _ = b2, b6
	av = 0
	bv = m.G0
	w = bv - 32
	m.G0 = w
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l2 != 0 {
		goto k
	}
	ax = -1
l:
	ay = aw + ax
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ay
	if ay != 0 {
		goto m
	}
	az = 0
n:
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+288))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+288))
	if aB == bx {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8621305
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ax = 1
	goto l
c:
	cp = m.G0
	Q = cp - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(Q))) = at
	m.StepsLeft = b - 1
	cq = Fn10873(m, 8584077, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = cq
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = w + 32
	m.StepsLeft = b
	return
m:
	az = aw
	goto n
p:
	if f != 0 {
		goto q
	}
	as = aA
r:
	cm = *(*int32)(unsafe.Add(a, uint32(as)+296))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	co = *(*int32)(unsafe.Add(a, uint32(as)+384))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cn + co
	goto a
s:
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	goto a
o:
	f = *(*int32)(unsafe.Add(a, uint32(aB)+40))
	if l2 != 0 {
		goto p
	}
	if f == 0 {
		goto t
	}
	d = av
	aC = av
f:
	R++
	if R&511 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if by != 0 {
		goto u
	}
	Y = 0
v:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if g != 0 {
		goto w
	}
	Z = 0
x:
	aP = Z << 2
	aa = g + aP
	y = aa + Z<<3
	if g == 0 {
		goto y
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1 < uint32(bC) {
		z = g
		p = aa
		goto d
	}
	n = g + 4
	o = g + aP + 8
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) <= uint32(o) {
		z = n
		p = o
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bD) < 2 {
		n = n + 4
		o = o + 8
		goto z
	}
	z = n
	p = o
d:
	if Y|base.B2i32(p == y) == 0 {
		goto A
	}
	bj = Y
B:
	if bj != 0 {
		goto C
	}
D:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	bk = cd + int32(uint32(d)>>3)&536870908
	ce = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ce & base.I32_rotl(int32(-2), d)
	bl = d + 1
	if bl == f {
		goto s
	}
	d = bl
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	goto a
u:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aD = -2
	aE = d * -1640531527
	if uint32(aE) <= 1 {
		goto E
	}
	x = aE & aD
F:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	S = int32(uint32(x) >> (uint(aF) % 32))
	T = *(*int32)(unsafe.Add(a, uint32(l+S<<2)))
	if T == 0 {
		goto g
	}
	aG = 32 - aF
	if l != 0 {
		goto G
	}
	aH = 0
H:
	aI = l + aH<<2
	if x == T&-2 {
		goto I
	}
J:
	aJ = -1
	aK = int32(int64(aJ<<(uint(aG)%32)) ^ int64(aJ))
	aL = aK & (S + 1)
	aM = *(*int32)(unsafe.Add(a, uint32(l+aL<<2)))
	if aM == 0 {
		goto g
	}
	U = 2
	V = aM
	W = aL
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == V&-2 {
		goto L
	}
M:
	aN = (U + W) & aK
	aO = *(*int32)(unsafe.Add(a, uint32(l+aN<<2)))
	if aO != 0 {
		U = U + 1
		V = aO
		W = aN
		goto K
	}
g:
	X = 0
h:
	Y = base.B2i32(1 < uint32(X))
	goto v
E:
	x = aD
	goto F
G:
	aH = int32(1) << (uint(aG) % 32)
	goto H
I:
	bz = *(*int32)(unsafe.Add(a, uint32(aI+S<<3)))
	if bz == d {
		X = T
		goto h
	}
	goto J
L:
	bA = *(*int32)(unsafe.Add(a, uint32(aI+W<<3)))
	if bA == d {
		X = V
		goto h
	}
	goto M
w:
	Z = int32(1) << (uint(32-bB) % 32)
	goto x
y:
	z = 0
	p = aa
	goto d
C:
	bm = 1
	bn = d + bm
	if bn != f {
		d = bn
		aC = bm
		goto f
	}
	goto a
A:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+300))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+108))
	if bG == 0 {
		goto D
	}
	aQ = z
	ab = p
N:
	R++
	if R&1023 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 0
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(bH)+300))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if aS == aR {
		N = aR
		goto i
	}
	e = h + 104
	bI = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+116))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+120))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+104))
	c = 0
	ac = bK
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c+bL))))
	if bM == 13 {
		goto P
	}
Q:
	aU = c + 1
	if aS != aU {
		c = aU
		ac = ac + 4
		goto O
	}
	N = 0
i:
	v = ab + 8
	O = aQ + 4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) <= uint32(v) {
		goto S
	}
	cc = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(cc) < 2 {
		v = v + 8
		O = O + 4
		goto R
	}
S:
	if N|base.B2i32(v == y) == 0 {
		aQ = O
		ab = v
		goto N
	}
	bj = N
	goto B
T:
	q = w + 12
	ad = h + 84
	i = 0
	r = -1
	bO = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if bO == i {
		j = r
		k = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aV = -2
	aW = c * -1640531527
	if uint32(aW) <= 1 {
		goto U
	}
	A = aW & aV
V:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	B = int32(uint32(A) >> (uint(aX) % 32))
	ae = *(*int32)(unsafe.Add(a, uint32(s+B<<2)))
	if ae == 0 {
		j = r
		k = i
		goto b
	}
	aY = 32 - aX
	if s != 0 {
		goto W
	}
	aZ = 0
X:
	af = s + aZ<<2
	if A == ae&-2 {
		goto Y
	}
Z:
	a0 = -1
	a1 = int32(int64(a0<<(uint(aY)%32)) ^ int64(a0))
	a2 = a1 & (B + 1)
	a3 = *(*int32)(unsafe.Add(a, uint32(s+a2<<2)))
	if a3 == 0 {
		j = r
		k = i
		goto b
	}
	C = a2
	ag = a3
	ah = 2
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == ag&-2 {
		goto ab
	}
ac:
	a4 = (C + ah) & a1
	a5 = *(*int32)(unsafe.Add(a, uint32(s+a4<<2)))
	if a5 != 0 {
		C = a4
		ag = a5
		ah = ah + 1
		goto aa
	}
	j = r
	k = i
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(a8) <= uint32(c) {
		ai = a8
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(a9) <= uint32(c) {
		ai = a9
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(ba) <= uint32(c) {
		ai = ba
		goto e
	}
	bb = c << 2
	bU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(bb+bU)))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(bb+bW)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+c))))
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(bZ)
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = 1
	b2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aj)+280)), base.Ui32(bc)))
	t = b1 + b0
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)+276))))
	E = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	F = int32(uint32(E) >> (uint(bc) % 32))
	be = 0
	bf = E
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(b3+F<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b4 = base.B2i32(uint32(t) < uint32(G))
	if b4 == 0 {
		goto ae
	}
af:
	if uint32(t) < uint32(G) {
		goto ag
	}
	ak = bf
ah:
	if uint32(t) < uint32(G) {
		goto ai
	}
	H = F + 1
aj:
	al = int32(uint32(ak-H)>>1) + H
	if uint32(al) < uint32(E) {
		F = al
		be = H
		bf = ak
		goto ad
	}
	at = al
	au = E
	goto c
P:
	if uint32(aT) <= uint32(c) {
		at = c
		au = aT
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bN == bJ {
		goto T
	}
	goto Q
e:
	m.StepsLeft = b - 1
	Fn10874(m, c, ai)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8618556
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619786
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8607314
	base.Wasm_trap_unreachable()
	for {
	}
U:
	A = aV
	goto V
W:
	aZ = int32(1) << (uint(aY) % 32)
	goto X
j:
	if uint32(a7) < 2 {
		j = r
		k = i
		goto b
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+12)))
	if bR == 1 {
		goto am
	}
	D = *(*int32)(unsafe.Add(a, uint32(af+a6<<3)+4))
	if D == -1 {
		goto al
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if uint32(bS) <= uint32(D) {
		goto ak
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ad)))
	j = D
	k = bT + D*28
	goto b
Y:
	bP = *(*int32)(unsafe.Add(a, uint32(af+B<<3)))
	if bP == c {
		a6 = B
		a7 = ae
		goto j
	}
	goto Z
ab:
	bQ = *(*int32)(unsafe.Add(a, uint32(af+C<<3)))
	if bQ == c {
		a6 = C
		a7 = ag
		goto j
	}
	goto ac
an:
	bg = 1
	b6 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aj)+280)), base.Ui32(bg)))
	I = *(*int32)(unsafe.Add(a, uint32(u)+76))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	J = t - b7
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+72))
	K = int32(uint32(I) >> (uint(bg) % 32))
	bh = 0
	bi = I
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = b8 + K*28
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	b9 = base.B2i32(uint32(J) < uint32(an))
	if b9 == 0 {
		goto ap
	}
aq:
	if uint32(J) < uint32(an) {
		goto ar
	}
	ao = bi
as:
	if uint32(J) < uint32(an) {
		goto at
	}
	L = K + 1
au:
	ap = int32(uint32(ao-L)>>1) + L
	if uint32(ap) < uint32(I) {
		K = ap
		bh = L
		bi = ao
		goto ao
	}
	at = ap
	au = I
	goto c
ae:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if uint32(t) < uint32(G+b5) {
		goto an
	}
	goto af
ag:
	ak = F
	goto ah
ai:
	H = be
	goto aj
av:
	cb = *(*int32)(unsafe.Add(a, uint32(am)+12))
	N = base.B2i32(cb == d)
	goto i
ap:
	ca = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(J) < uint32(ca) {
		goto av
	}
	goto aq
ar:
	ao = K
	goto as
at:
	L = bh
	goto au
q:
	bo = 0
	if f != 1 {
		goto aw
	}
	ar = bo
ax:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	bu = cj + int32(uint32(ar)>>3)&536870908
	ck = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = int32(int64(ck) | int64(int32(1)<<(uint(ar)%32)))
ay:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = cl
	goto r
aw:
	P = bo
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(uint32(P)>>3) & 536870908
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	bq = bp + cf
	cg = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = P & 30
	*(*int32)(unsafe.Add(a, uint32(bq))) = int32(int64(cg) | int64(int32(1)<<(uint(br)%32)))
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	bs = ch + bp
	ci = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = 2
	*(*int32)(unsafe.Add(a, uint32(bs))) = int32(int64(ci) | int64(bt<<(uint(br)%32)))
	aq = P + bt
	if f&-2 != aq {
		P = aq
		goto az
	}
	if f&1 == 0 {
		goto ay
	}
	ar = aq
	goto ax
}
func Fn7417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var by, b, s, bz, t, q, i, f, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, y, z, A, B, au, bA, bB int32
	var av, bC, bD, bE, bF, k, l, bG, bH, C, aw, ax, ay, D, bI, bJ int32
	var bK, u, r, j, g, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, E, F, G, H, aQ, bL, bM, aR, bN, bO int32
	var bP, bQ, n, o, bR, bS, I, aS, aT, aU, J, aV, bT, bU, O, bV int32
	var aW, bW, p, bX, bY, bZ, b0, b1, b2, P, b3, b4, b5, Q, aX, b6 int32
	var R, aY, aZ, a0, b7, b8, a1, b9, v, ca, h, a2, S, cb, cc, K int32
	var a3, a4, a5, w, T, a6, U, cd, ce, L, a7, a8, a9, e, x, cf int32
	var cg, ba, ch, bb, V, bc, bd, be, ci, bf, W, bg, cj, ck, bh, cl int32
	var bi, X, bj, bk, bl, cm, cn, bm, co, bn, Y, bo, bp, bq, Z, cp int32
	var cq, cr, cs, ct, aa, cu, br, ab, bs, bt, bu, cv, d int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, ac, cI, cJ, cK int64
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, N, bv, bw, cU, bx, cV, cW int64
	var cX int64
	_ = bJ
	by = m.G0
	b = by - 176
	m.G0 = b
	switch l1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	default:
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8523063
	*(*int32)(unsafe.Add(a, uint32(b))) = cs + ct - cr
	aa = 0
	cu = m.G0
	br = 16
	ab = cu - br
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = b
	m.StepsLeft = c - 1
	bs = Fn5133(m, 8452102, b)
	a = m.M
	c = m.StepsLeft
	m.G0 = ab + br
	if bs == 0 {
		d = aa
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs
	if bu == 0 {
		d = aa
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, bu)
	a = m.M
	c = m.StepsLeft
	d = aa
a:
	m.G0 = b + 176
	m.StepsLeft = c
	return d
j:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	d = 1
	goto a
s:
	m.StepsLeft = c - 1
	cp = Fn7422(m, l0, l2, b+72)
	a = m.M
	c = m.StepsLeft
	if cp == 0 {
		goto t
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(l3))) = 4
	d = 1
	goto a
r:
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(b8)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 510
	a1 = 32
	b9 = *(*int32)(unsafe.Add(a, uint32(l2+a1)))
	v = b + 72
	ca = m.G0
	h = ca - a1
	m.G0 = h
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a2 == S {
		goto u
	}
	w = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	a6 = S + w
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a6
	N = base.I64_extend_i32_u(T)
	switch T - 99 {
	case 0, 1:
		goto v
	default:
	case 6, 17:
		goto w
	case 7, 8, 9, 10, 11, 14, 15, 16:
		goto x
	case 12, 13:
		goto y
	case 25, 26, 27, 28:
		goto z
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 8508164
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ce + a6 - cd
	L = 0
	m.StepsLeft = c - 1
	a7 = Fn5132(m, 8452102, h+16)
	a = m.M
	c = m.StepsLeft
	if a7 == L {
		e = L
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7
	if a9 == 0 {
		e = L
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, a9)
	a = m.M
	c = m.StepsLeft
	e = L
b:
	m.G0 = h + 32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto A
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x != ci {
		goto B
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8443968
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + cn - cm
	bm = b + 32
	co = m.G0
	bn = 16
	Y = co - bn
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bm
	m.StepsLeft = c - 1
	bo = Fn5133(m, 8452102, bm)
	a = m.M
	c = m.StepsLeft
	m.G0 = Y + bn
	if bo == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo
	if bq == 0 {
		goto e
	}
	Z = bq
k:
	m.StepsLeft = c - 1
	Fn1062(m, Z)
	a = m.M
	c = m.StepsLeft
e:
	d = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 16
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(p)
	m.StepsLeft = c - 1
	bX = Fn7421(m, l0, p, b+128)
	a = m.M
	c = m.StepsLeft
	if bX == p {
		d = p
		goto a
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if bY != 0 {
		goto C
	}
	ac = 65536
D:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if uint64(ac) < uint64(cI) {
		P = 8496351
		goto l
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if bZ == 0 {
		goto m
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if uint64(cJ) <= uint64(ac) {
		goto m
	}
	P = 8496323
l:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b4 + b5 - b3
	Q = 16
	aX = b + Q
	b6 = m.G0
	R = b6 - Q
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aX
	m.StepsLeft = c - 1
	aY = Fn5133(m, 8452102, aX)
	a = m.M
	c = m.StepsLeft
	m.G0 = R + Q
	if aY == 0 {
		d = p
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY
	if a0 == 0 {
		d = p
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, a0)
	a = m.M
	c = m.StepsLeft
	d = p
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 16
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(O)
	m.StepsLeft = c - 1
	bV = Fn7420(m, l0, l2, 1, b+128, b+127)
	a = m.M
	c = m.StepsLeft
	if bV == O {
		d = O
		goto a
	}
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = aW
	cw = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l3)+28)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l3)+36)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l3)+44)) = cH
	bW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l3)+52)) = bW
	d = aW
	goto a
o:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	if s == 0 {
		goto E
	}
	bI = 0
	bJ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(s))), base.Ui32(int32(1))))
	bK = m.G0
	u = bK - 16
	m.G0 = u
	r = 8400518
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == g {
		n = j
		o = r
		goto c
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	aA = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = az & 255
	if 0 <= az {
		goto F
	}
	if j == aA {
		n = j
		o = r
		goto c
	}
	aC = aB & 127
	aD = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	aE = g + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = aD & 255
	if 0 <= aD {
		goto G
	}
	if j == aE {
		n = j
		o = r
		goto c
	}
	aG = aF<<7&16256 | aC
	aH = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	aI = g + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
	aJ = aH & 255
	if 0 <= aH {
		goto H
	}
	if j == aI {
		n = j
		o = r
		goto c
	}
	aK = aJ<<14&2080768 | aG
	aL = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	aM = g + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = aL & 255
	if 0 <= aL {
		goto I
	}
	if j == aM {
		n = j
		o = r
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	aP = g + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aP
	if 15 < uint32(aO) {
		n = aP
		o = r
		goto c
	}
	H = aN<<21&266338304 | aO<<28 | aK
J:
	*(*int32)(unsafe.Add(a, uint32(b+72))) = H
	aQ = *(*int32)(unsafe.Add(a, uint32(b+128)))
	bL = *(*int32)(unsafe.Add(a, uint32(aQ)+24))
	if uint32(bL) <= uint32(H) {
		goto K
	}
	aR = 1
	bN = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+H<<2)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+15)))
	if bP == aR {
		J = aR
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = bQ
	o = 8505670
c:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u))) = bS + n - bR
	I = 0
	m.StepsLeft = c - 1
	aS = Fn5132(m, 8452102, u)
	a = m.M
	c = m.StepsLeft
	if aS == I {
		J = I
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	if aU == 0 {
		J = I
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, aU)
	a = m.M
	c = m.StepsLeft
	J = I
h:
	m.G0 = u + 16
	aV = 1
	bT = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s))), base.Ui32(aV)))
	if bT == aV {
		goto L
	}
M:
	if J != 0 {
		goto j
	}
N:
	d = 0
	goto a
E:
	bz = m.G0
	t = bz - 16
	m.G0 = t
	q = 8400518
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == f {
		k = i
		l = q
		goto d
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	ae = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = ad & 255
	if 0 <= ad {
		goto O
	}
	if i == ae {
		k = i
		l = q
		goto d
	}
	ag = af & 127
	ah = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	ai = f + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = ah & 255
	if 0 <= ah {
		goto P
	}
	if i == ai {
		k = i
		l = q
		goto d
	}
	ak = aj<<7&16256 | ag
	al = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	am = f + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
	an = al & 255
	if 0 <= al {
		goto Q
	}
	if i == am {
		k = i
		l = q
		goto d
	}
	ao = an<<14&2080768 | ak
	ap = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	aq = f + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = ap & 255
	if 0 <= ap {
		goto R
	}
	if i == aq {
		k = i
		l = q
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	at = f + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = at
	if 15 < uint32(as) {
		k = at
		l = q
		goto d
	}
	B = ar<<21&266338304 | as<<28 | ao
S:
	*(*int32)(unsafe.Add(a, uint32(b+72))) = B
	au = *(*int32)(unsafe.Add(a, uint32(b+128)))
	bA = *(*int32)(unsafe.Add(a, uint32(au)+24))
	if uint32(bA) <= uint32(B) {
		goto T
	}
	av = 1
	bC = *(*int32)(unsafe.Add(a, uint32(au)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+B<<2)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+15)))
	if bE == av {
		D = av
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = bF
	l = 8505670
d:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t))) = bH + k - bG
	C = 0
	m.StepsLeft = c - 1
	aw = Fn5132(m, 8452102, t)
	a = m.M
	c = m.StepsLeft
	if aw == C {
		D = C
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	if ay == 0 {
		D = C
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, ay)
	a = m.M
	c = m.StepsLeft
	D = C
i:
	m.G0 = t + 16
	if D == 0 {
		goto N
	}
	goto j
f:
	B = int32(int64(z<<(uint(y)%32)) | int64(A))
	goto S
O:
	y = 0
	z = af
	A = 0
	goto f
P:
	y = 7
	z = aj
	A = ag
	goto f
Q:
	y = 14
	z = an
	A = ak
	goto f
R:
	y = 21
	z = ar
	A = ao
	goto f
T:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = bB
	l = 8517048
	goto d
g:
	H = int32(int64(F<<(uint(E)%32)) | int64(G))
	goto J
F:
	E = 0
	F = aB
	G = bI
	goto g
G:
	E = 7
	F = aF
	G = aC
	goto g
H:
	E = 14
	F = aJ
	G = aG
	goto g
I:
	E = 21
	F = aN
	G = aK
	goto g
K:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = bM
	o = 8517048
	goto c
L:
	m.StepsLeft = c - 1
	bU = Fn7358(m, s)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, bU)
	a = m.M
	c = m.StepsLeft
	goto M
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	cK = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l3)+28)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l3)+36)) = cT
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = b7
	d = 1
	goto a
C:
	ac = 137438953471
	goto D
m:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if b0 != 1 {
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+40))
	if b2 != 0 {
		goto n
	}
	P = 8530760
	goto l
u:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8518957
	*(*int32)(unsafe.Add(a, uint32(h))) = cc + a2 - cb
	K = 0
	m.StepsLeft = c - 1
	a3 = Fn5132(m, 8452102, h)
	a = m.M
	c = m.StepsLeft
	if a3 == K {
		e = K
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3
	if a5 == 0 {
		e = K
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, a5)
	a = m.M
	c = m.StepsLeft
	e = K
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(v))) = N << 1
	e = w
	goto b
x:
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(v))) = N<<(uint(bx)%64) | bx
	e = w
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 510
	m.StepsLeft = c - 1
	U = Fn7080(m, l0, b9, base.B2i32(T == 99), h+24)
	a = m.M
	c = m.StepsLeft
	if U == 0 {
		e = U
		goto b
	}
	cU = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(v))) = cU
	e = U
	goto b
w:
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(v))) = N<<(uint(bw)%64) | bw
	e = w
	goto b
y:
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(v))) = N<<(uint(bv)%64) | bv
	e = w
	goto b
U:
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	cV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = cW
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(W)
	cX = *(*int64)(unsafe.Add(a, uint32(b)+133))
	*(*int64)(unsafe.Add(a, uint32(l3)+9)) = cX
	d = bf
	goto a
A:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8507747
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x + cg - cf
	ba = b - -64
	ch = m.G0
	bb = 16
	V = ch - bb
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ba
	m.StepsLeft = c - 1
	bc = Fn5133(m, 8452102, ba)
	a = m.M
	c = m.StepsLeft
	m.G0 = V + bb
	if bc == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc
	if be != 0 {
		Z = be
		goto k
	}
	goto e
B:
	bf = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bg = x + bf
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bg
	if uint32(W) < 2 {
		goto U
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8443932
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg + ck - cj
	bh = b + 48
	cl = m.G0
	bi = 16
	X = cl - bi
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bh
	m.StepsLeft = c - 1
	bj = Fn5133(m, 8452102, bh)
	a = m.M
	c = m.StepsLeft
	m.G0 = X + bi
	if bj == 0 {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj
	if bl != 0 {
		Z = bl
		goto k
	}
	goto e
t:
	d = 0
	goto a
}
func Fn7754(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, bh, b, bi, bj, bk, bl, bm, ai, aj, bn, A, G, S, bo, bp int32
	var H, I, j, bq, g, T, d, t, ak, br, bs, bt, U, bu, bv, bw int32
	var al, bx, am, by, V, an, W, bz, bA, ao, bB, bC, X, bD, bE, bF int32
	var ap, aq, bG, ar, as, bH, bI, at, au, bJ, av, aw, B, bK, ax, bL int32
	var bM, bN, bO, bP, ay, az, C, bQ, h, bR, bS, J, bT, bU, bV, bW int32
	var bX, Y, bY, aA, bZ, k, b0, b1, K, aB, aC, o, b2, Z, f, aa int32
	var e, i, b3, p, b4, b5, b6, ab, b7, b8, b9, aD, ca, aE, cb, L int32
	var cc, cd, ac, ce, aF, ad, cf, cg, aG, ch, ci, aH, aI, aJ, u, v int32
	var ae, cj, af, ck, aK, aL, D, cl, aM, cm, cn, co, cp, cq, aN, aO int32
	var E, N, O, aP, aQ, w, x, cr, aR, cs, ct, cu, cv, aS, cw, q int32
	var cx, cy, cz, cA int32
	var cB, y, aT, cC, F, ag, aU, P, cD, cE, l, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, r, a4, a5, a6, ah, cF, cG, cH, n, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf int64
	var bg, Q, R, z float64
	_, _ = cc, cg
	s = 0
	bh = m.G0
	b = bh - 128
	m.G0 = b
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int64)(unsafe.Add(a, uint32(bi-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+60)) = uint32(cB)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 12
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25531660
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bm != 0 {
		goto o
	}
	ai = 8637704
p:
	aj = b + 40
	m.StepsLeft = c - 1
	bn = Fn7571(m, l0, ai, aj)
	a = m.M
	c = m.StepsLeft
	if bn == 0 {
		q = s
		goto a
	}
	m.StepsLeft = c - 1
	A = Fn7759(m, l0, b+60)
	a = m.M
	c = m.StepsLeft
	if A == 0 {
		q = s
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if uint64(y) <= 18446743536838639615 {
		goto q
	}
	if y&-4294967296 != -493921239040 {
		goto d
	}
	G = base.I32_wrap_i64(y)
	S = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if 2 < uint32(S) {
		goto d
	}
	if S == 0 {
		goto r
	}
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(G)+8)))
	if S == 2 {
		goto s
	}
	F = aT
t:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bo&8 != 0 {
		goto u
	}
	if F < 0 {
		goto d
	}
	ag = F
v:
	if 18014398509481982 < uint64(ag+9007199254740991) {
		goto d
	}
	aU = ag
w:
	Q = base.F64_convert_i64_s(aU)
x:
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	H = *(*int32)(unsafe.Add(a, uint32(A)+4))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	j = b + 72
	bq = m.G0
	g = bq - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	T = *(*int32)(unsafe.Add(a, uint32(H)))
	if base.F64_ne(Q, Q) != 0 {
		goto y
	}
	R = Q
z:
	d = *(*int32)(unsafe.Add(a, uint32(H)+4))
	t = g + 4
	ak = 0
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if br <= ak {
		goto A
	}
e:
	bB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 0 < bB {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if X != 0 {
		goto C
	}
D:
	bE = 4
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
k:
	m.G0 = g + 16
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if as != 0 {
		w = as
		x = I
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.StepsLeft = c - 1
	bI = Fn10814(m, bp, bH, b+118, b+96)
	a = m.M
	c = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if 0 < at {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 118
	cD = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b))) = cD
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	switch bJ - 3 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
H:
	C = 3
h:
	w = 0
	x = C
f:
	switch w {
	case 0:
		goto I
	default:
	case 2:
		goto J
	case 4:
		goto K
	case 6:
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	m.G0 = b + 128
	m.StepsLeft = c
	return q
o:
	ai = bl
	goto p
d:
	bQ = m.G0
	h = bQ - 16
	m.G0 = h
	r = *(*int64)(unsafe.Add(a, uint32(aj)))
	a4 = r & -4294967296
	if a4 == -541165879296 {
		goto M
	}
	if uint64(r) <= 18446743528248705023 {
		goto N
	}
	if a4 == -493921239040 {
		goto O
	}
	Y = base.I32_wrap_i64(r)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bY&16 != 0 {
		k = Y
		goto b
	}
	aA = Y
P:
	m.StepsLeft = c - 1
	bZ = Fn5955(m, aA, l0)
	a = m.M
	c = m.StepsLeft
	k = bZ
b:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	if k == 0 {
		goto Q
	}
	m.StepsLeft = c - 1
	Fn7570(m, b+72, b+68, l0)
	a = m.M
	c = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if b0 == 0 {
		goto R
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	K = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5
	aB = b + 108
	aC = b + 118
	o = 0
	b2 = m.G0
	Z = 16
	f = b2 - Z
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	a6 = *(*int64)(unsafe.Add(a, uint32(b+Z)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	e = *(*int32)(unsafe.Add(a, uint32(K)+4))
	i = f + 12
	b3 = m.G0
	p = b3 - Z
	m.G0 = p
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if o < b4 {
		goto c
	}
	if aa == 0 {
		goto S
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if b5 != 1313231360 {
		goto T
	}
	if e == 0 {
		goto U
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b6 != 1178881536 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(e)+348)) = 0
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = ab
	*(*uint8)(unsafe.Add(a, uint32(e)+328)) = uint8(ab)
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b8 = base.I32_div_s(b7, int32(2))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if b9 != 0 {
		goto W
	}
	aD = 20
X:
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = aD
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(e)+368)))
	if ca == 1 {
		goto Y
	}
Z:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = L
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(e)+336)) = ah
	*(*uint8)(unsafe.Add(a, uint32(e)+329)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(e)+320)) = ah
	*(*int64)(unsafe.Add(a, uint32(e)+360)) = ah
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = base.I32_wrap_i64(int64(uint64(a6) >> 32))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = base.I32_wrap_i64(a6)
	cF = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = cF
	m.StepsLeft = c - 1
	cc = Fn9532(m, e+312, p, i)
	a = m.M
	c = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	if L < cd {
		goto c
	}
	m.StepsLeft = c - 1
	Fn9548(m, aa+8, e+24, i)
	a = m.M
	c = m.StepsLeft
c:
	m.G0 = p + 16
	ac = 4
	ce = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 0 < ce {
		u = o
		v = ac
		goto g
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aF
	ad = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if ad == aF {
		u = o
		v = ac
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if cf != 1178881536 {
		u = o
		v = ac
		goto g
	}
	m.StepsLeft = c - 1
	cg = Fn9347(m, ad, f+8, i)
	a = m.M
	c = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aG <= 0 {
		goto aa
	}
	if aG == 7 {
		goto ab
	}
	aI = 4
ac:
	u = o
	v = aI
g:
	*(*uint8)(unsafe.Add(a, uint32(aB)+4)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(aB))) = u
	m.G0 = f + 16
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if ae != 0 {
		N = ae
		O = 0
		goto l
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	cG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cG
	af = b + 8
	ck = *(*int32)(unsafe.Add(a, uint32(af)))
	switch ck - 3 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
af:
	E = 3
i:
	N = ae
	O = E
l:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	if aP == aQ {
		w = N
		x = O
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, aP)
	a = m.M
	c = m.StepsLeft
	w = N
	x = O
	goto f
q:
	if uint64(y) < 18446743528248705024 {
		goto ag
	}
	bg = base.F64_convert_i32_s(base.I32_wrap_i64(y))
ah:
	Q = bg
	goto x
ag:
	bg = base.F64_reinterpret_i64(y)
	goto ah
r:
	aU = 0
	goto w
s:
	cC = int64(*(*uint32)(unsafe.Add(a, uint32(G)+12)))
	F = cC<<32 | aT
	goto t
u:
	if 9223372036854775808 < uint64(F) {
		goto d
	}
	ag = 0 - F
	goto v
y:
	R = math.Float64frombits(uint64(0x7ff0000000000001))
	goto z
A:
	if T == 0 {
		goto ai
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if bs != 1313231360 {
		goto aj
	}
	if d == 0 {
		goto ak
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bt != 1178881536 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(d)+348)) = 0
	U = 0
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = U
	*(*uint8)(unsafe.Add(a, uint32(d)+328)) = uint8(U)
	bu = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bv = base.I32_div_s(bu, int32(2))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if bw != 0 {
		goto am
	}
	al = 20
an:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = al
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+368)))
	if bx == 1 {
		goto ao
	}
ap:
	V = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+328)) = uint16(V)
	P = 0
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+336)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = V
	*(*int64)(unsafe.Add(a, uint32(d)+356)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = V
	if base.I64_reinterpret_f64(R) < P {
		goto aq
	}
	z = R
	W = ak
ar:
	if base.F64_ne(z, z) != 0 {
		goto as
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(z)&9223372036854775807) {
		goto at
	}
	if base.F64_eq(z, float64(0)) != 0 {
		goto j
	}
	ao = d + 312
	m.StepsLeft = c - 1
	Fn9530(m, ao, z)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9517(m, ao)
	a = m.M
	c = m.StepsLeft
j:
	m.StepsLeft = c - 1
	Fn9548(m, T+8, d+24, t)
	a = m.M
	c = m.StepsLeft
	goto e
ai:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto e
aj:
	*(*int32)(unsafe.Add(a, uint32(t))) = 3
	goto e
ak:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto e
al:
	*(*int32)(unsafe.Add(a, uint32(t))) = 3
	goto e
am:
	al = bv
	goto an
ao:
	am = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if am != 25542640 {
		goto au
	}
av:
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+368)) = uint8(by)
	goto ap
au:
	m.StepsLeft = c - 1
	Fn1062(m, am)
	a = m.M
	c = m.StepsLeft
	goto av
aq:
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+328)) = uint8(an)
	z = base.F64_neg(R)
	W = an
	goto ar
as:
	bz = W | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+328)) = uint8(bz)
	goto j
at:
	bA = W | 2
	*(*uint8)(unsafe.Add(a, uint32(d)+328)) = uint8(bA)
	goto j
B:
	bC = 4
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(bC)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto k
aw:
	m.StepsLeft = c - 1
	bF = Fn9347(m, X, g+8, g+12)
	a = m.M
	c = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 0 < ap {
		goto ax
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	ar = 0
ay:
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(ar)
	goto k
C:
	bD = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if bD == 1178881536 {
		goto aw
	}
	goto D
ax:
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	if ap == 7 {
		goto az
	}
	aq = 4
aA:
	ar = aq
	goto ay
az:
	aq = 2
	goto aA
E:
	if at == 7 {
		goto aB
	}
	au = 4
aC:
	w = au
	x = I
	goto f
aB:
	au = 2
	goto aC
m:
	C = az
	goto h
aD:
	l = *(*int64)(unsafe.Add(a, uint32(av)))
	aV = 56
	aW = 65280
	aX = 40
	aY = 16711680
	aZ = 24
	a0 = 4278190080
	a1 = 8
	a2 = l<<(uint(aV)%64) | l&aW<<(uint(aX)%64) | (l&aY<<(uint(aZ)%64) | l&a0<<(uint(a1)%64)) | (int64(uint64(l)>>(uint(a1)%64))&a0 | int64(uint64(l)>>(uint(aZ)%64))&aY | (int64(uint64(l)>>(uint(aX)%64))&aW | int64(uint64(l)>>(uint(aV)%64))))
	a3 = 7854384404607564032
	if base.B2i32(uint64(a3) < uint64(a2))-base.B2i32(uint64(a2) < uint64(a3)) != 0 {
		goto aE
	}
	ay = 1
aF:
	az = ay
	goto m
F:
	aw = 4
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	ax = B + aw
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if bK^7209071|(bL^101) == 0 {
		goto aG
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if bM^7798900|(bN^111) == 0 {
		az = aw
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(B)))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(B+4))))
	if bO^6619238|(bP^119) != 0 {
		goto H
	}
	C = 0
	goto h
G:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cE = *(*int64)(unsafe.Add(a, uint32(av)))
	if cE != 31244212047773818 {
		goto aD
	}
	C = 5
	goto h
aG:
	C = 2
	goto h
aE:
	ay = 3
	goto aF
M:
	m.StepsLeft = c - 1
	bR = Fn1778(m, l0, base.I32_wrap_i64(r), 0)
	a = m.M
	c = m.StepsLeft
	k = bR
	goto b
N:
	if r == int64(-9223372036854775807-1) {
		goto aH
	}
	m.StepsLeft = c - 1
	J = Fn1790(m, l0, base.F64_reinterpret_i64(r), 10)
	a = m.M
	c = m.StepsLeft
	if J == 0 {
		goto aI
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bT&16 == 0 {
		aA = J
		goto P
	}
	k = J
	goto b
aH:
	m.StepsLeft = c - 1
	bS = Fn5977(m, l0, 8578956, 2, 0)
	a = m.M
	c = m.StepsLeft
	k = bS
	goto b
aI:
	k = 0
	goto b
O:
	*(*uint32)(unsafe.Add(a, uint32(h)+12)) = uint32(r)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0 + 32
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bU
	m.StepsLeft = c - 1
	bV = Fn5390(m, l0, h+12, 10)
	a = m.M
	c = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	k = bV
	goto b
Q:
	w = 2
	x = 0
	goto f
R:
	N = 2
	O = 0
	goto l
S:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(i))) = 3
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(i))) = 3
	goto c
W:
	aD = b8
	goto X
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if aE != 25542640 {
		goto aJ
	}
aK:
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+368)) = uint8(cb)
	goto Z
aJ:
	m.StepsLeft = c - 1
	Fn1062(m, aE)
	a = m.M
	c = m.StepsLeft
	goto aK
aL:
	if aH == 7 {
		goto aM
	}
	aJ = 4
aN:
	u = 0
	v = aJ
	goto g
aa:
	ch = *(*int32)(unsafe.Add(a, uint32(K)+4))
	m.StepsLeft = c - 1
	ci = Fn10814(m, b1, ch, aC, f+4)
	a = m.M
	c = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 0 < aH {
		goto aL
	}
	u = ci
	v = 0
	goto g
ab:
	aI = 2
	goto ac
aM:
	aJ = 2
	goto aN
n:
	E = aO
	goto i
aO:
	n = *(*int64)(unsafe.Add(a, uint32(aK)))
	a7 = 56
	a8 = 65280
	a9 = 40
	ba = 16711680
	bb = 24
	bc = 4278190080
	bd = 8
	be = n<<(uint(a7)%64) | n&a8<<(uint(a9)%64) | (n&ba<<(uint(bb)%64) | n&bc<<(uint(bd)%64)) | (int64(uint64(n)>>(uint(bd)%64))&bc | int64(uint64(n)>>(uint(bb)%64))&ba | (int64(uint64(n)>>(uint(a9)%64))&a8 | int64(uint64(n)>>(uint(a7)%64))))
	bf = 7854384404607564032
	if base.B2i32(uint64(bf) < uint64(be))-base.B2i32(uint64(be) < uint64(bf)) != 0 {
		goto aP
	}
	aN = 1
aQ:
	aO = aN
	goto n
ad:
	aL = 4
	D = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(D)))
	aM = D + aL
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if cl^7209071|(cm^101) == 0 {
		goto aR
	}
	cn = *(*int32)(unsafe.Add(a, uint32(D)))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if cn^7798900|(co^111) == 0 {
		aO = aL
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(D+4))))
	if cp^6619238|(cq^119) != 0 {
		goto af
	}
	E = 0
	goto i
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cH = *(*int64)(unsafe.Add(a, uint32(aK)))
	if cH != 31244212047773818 {
		goto aO
	}
	E = 5
	goto i
aR:
	E = 2
	goto i
aP:
	aN = 3
	goto aQ
I:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[4])))
	cv = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[42])))
	aS = *(*int32)(unsafe.Add(a, uint32(cu+cv)))
	if aS == 0 {
		q = s
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(cw-16))) = base.I64_extend_i32_u(aS) | -489626271744
	q = 1
	goto a
L:
	if l0 != 0 {
		goto aS
	}
aT:
	q = s
	goto a
K:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	c = m.StepsLeft
	q = s
	goto a
J:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	q = s
	goto a
aS:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cr + aR
	m.StepsLeft = c - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	c = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cs - aR
	goto aT
}
func Fn7963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, af, b, ag, s, t, k, ah, u, ai, aj, v, ak, l, n, al int32
	var w, e, am, x, an, y, z, ao, A, B, C, ap, aq, ar, D, as int32
	var o, E, at, f, F, G, H, au, av, I, aw, h, J, ax, ay, az int32
	var i, K, L, j, aA, aB int32
	var aC, N, O, g, p, P, Q, q, aD, R, S, aE int64
	var aF, aG, aH, aI, aJ, aK, d, aL, T, aM, U, aN, V, aO, W, aP float64
	var X, aQ, Y, aR, aS, aT, aU, Z, aa, ab, ac, ad, ae, aV, aW, aX float64
	var aY float64
	r = 0
	af = m.G0
	b = af - 208
	m.G0 = b
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = 8
	t = *(*int32)(unsafe.Add(a, uint32(ag-s)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 25536256
	k = *(*int32)(unsafe.Add(a, uint32(t+16)))
	aC = *(*int64)(unsafe.Add(a, uint32(t+24)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 152 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = k & 255
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k >> 12
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = int32(uint32(k)>>(uint(s)%32)) & 15
	u = b + 72
	base.MemoryFill(m, u, r, int32(80))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aj != 0 {
		goto h
	}
	v = 8637704
i:
	m.StepsLeft = c - 1
	ak = Fn7833(m, l0, v, u)
	a = m.M
	c = m.StepsLeft
	if ak == 0 {
		j = r
		goto c
	}
	if l1 == 0 {
		goto j
	}
	d = float64(0)
	aL = *(*float64)(unsafe.Add(a, uint32(b)+144))
	T = base.F64_sub(d, aL)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = T
	aM = *(*float64)(unsafe.Add(a, uint32(b)+136))
	U = base.F64_sub(d, aM)
	*(*float64)(unsafe.Add(a, uint32(b)+136)) = U
	aN = *(*float64)(unsafe.Add(a, uint32(b)+128))
	V = base.F64_sub(d, aN)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = V
	aO = *(*float64)(unsafe.Add(a, uint32(b)+120))
	W = base.F64_sub(d, aO)
	*(*float64)(unsafe.Add(a, uint32(b)+120)) = W
	aP = *(*float64)(unsafe.Add(a, uint32(b)+112))
	X = base.F64_sub(d, aP)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = X
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+104))
	Y = base.F64_sub(d, aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = Y
	aR = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_sub(d, aR)
	aS = *(*float64)(unsafe.Add(a, uint32(b)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = base.F64_sub(d, aS)
	aT = *(*float64)(unsafe.Add(a, uint32(b)+80))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_sub(d, aT)
	aU = *(*float64)(unsafe.Add(a, uint32(b)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = base.F64_sub(d, aU)
	Z = T
	aa = U
	ab = V
	ac = W
	ad = X
	ae = Y
k:
	m.StepsLeft = c - 1
	Fn7823(m, b+192, ae, ad, ac, ab, aa, Z)
	a = m.M
	c = m.StepsLeft
	aV = *(*float64)(unsafe.Add(a, uint32(b)+96))
	N = base.I64_trunc_sat_f64_s(aV) * 86400
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	g = O + N
	l = base.B2i32(N < 0) ^ base.B2i32(g < O)
	n = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 1000000000 <= n {
		goto l
	}
	if l != 0 {
		goto e
	}
	w = n
	q = g
m:
	aW = *(*float64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_trunc_sat_f64_s(aW)
	aX = *(*float64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_trunc_sat_f64_s(aX)
	aY = *(*float64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_trunc_sat_f64_s(aY)
	e = 0
	aD = base.I64_div_s(q+base.I64_extend_i32_u(base.B2i32(e < w)&base.B2i32(q < 0)), int64(86400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	am = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(am) < 2 {
		o = e
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = *(*int64)(unsafe.Add(a, uint32(x)+8))
	S = R & -4294967296
	if S == -523986010112 {
		o = 0
		goto f
	}
	if S != -498216206336 {
		goto n
	}
	A = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = A
	B = base.I32_wrap_i64(R)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = C
	if B == 0 {
		K = A
		L = C
		goto g
	}
	m.StepsLeft = c - 1
	ap = Fn8036(m, l0, b+200, b+36)
	a = m.M
	c = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	D = 0
	if ap == D {
		j = D
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	o = as
f:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	m.StepsLeft = c - 1
	at = Fn7809(m, l0, b+184, b+168, b+40, o, b+24)
	a = m.M
	c = m.StepsLeft
	if at == E {
		i = e
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(f+271820) < 547580 {
		goto a
	}
	if f < 0 {
		goto o
	}
	if f != 275760 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if G == 9 {
		goto p
	}
	H = base.B2i32(G < 10)
q:
	if H != 0 {
		goto a
	}
b:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 753, 0, 1)
	a = m.M
	c = m.StepsLeft
	i = e
d:
	j = i
c:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	m.G0 = b + 208
	m.StepsLeft = c
	return j
h:
	v = ai
	goto i
j:
	aF = *(*float64)(unsafe.Add(a, uint32(b)+144))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+136))
	aH = *(*float64)(unsafe.Add(a, uint32(b)+128))
	aI = *(*float64)(unsafe.Add(a, uint32(b)+120))
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+112))
	aK = *(*float64)(unsafe.Add(a, uint32(b)+104))
	Z = aF
	aa = aG
	ab = aH
	ac = aI
	ad = aJ
	ae = aK
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	j = 0
	goto c
a:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = I
	aw = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	m.StepsLeft = c - 1
	h = Fn6851(m, l0, 25536320, 8637760, b+192)
	a = m.M
	c = m.StepsLeft
	if h == I {
		i = e
		goto d
	}
	J = 16
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(h+J))) = base.I64_extend_i32_u(ax|(ay<<8|f<<12)) | -541165879296
	aE = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(h+24))) = aE
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(az-J))) = base.I64_extend_i32_u(h) | -498216206336
	i = 1
	goto d
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 14 <= av {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
l:
	p = g + 1
	al = base.B2i32(p < g)
	if l|al != 0 {
		goto e
	}
	if p < g {
		goto r
	}
	P = p
s:
	if l != 0 {
		goto t
	}
	Q = P
u:
	w = n - 1000000000
	q = Q
	goto m
r:
	P = 0
	goto s
t:
	Q = 1
	goto u
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	m.StepsLeft = c - 1
	an = Fn6542(m, l0, x+8, b+24)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	if l1 != 0 {
		goto v
	}
	y = 8531878
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if z != 0 {
		goto x
	}
y:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = l0 + 12
	L = ao
	goto g
v:
	y = 8430072
	goto w
x:
	m.StepsLeft = c - 1
	Fn1062(m, z)
	a = m.M
	c = m.StepsLeft
	goto y
z:
	au = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if au <= 18 {
		goto b
	}
	goto a
o:
	if f != -271821 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 4 {
		goto z
	}
	H = base.B2i32(3 < F)
	goto q
}
func Fn8058(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aT, c, d, aU, aV, aW, s, P, aX, Q, aY, aZ, a0, a1, a2, a3 int32
	var e, G, a4, R, a5, S, T, a6, a7, U, V, a8, a9, y, l, ba int32
	var bb, bc, bd, be, bf, t, W, bg, X, bh, bi, bj, bk, bl, bm, f int32
	var H, bn, Y, bo, Z, aa, bp, bq, ab, ac, br, bs, z, n, bt, bu int32
	var bv, bw, bx, by, u, ad, bz, ae, bA, bB, bC, bD, bE, bF, g, I int32
	var bG, af, bH, ag, ah, bI, bJ, ai, aj, bK, bL, A, o, bM, bN, bO int32
	var bP, bQ, bR, v, ak, bS, al, bT, bU, bV, bW, bX, bY, h, J, bZ int32
	var am, b0, an, ao, b1, b2, ap, aq, b3, b4, B, p, b5, b6, b7, b8 int32
	var b9, ca, w, ar, cb, as, cc, cd, ce, cf, cg, ch, i, K, ci, at int32
	var cj, au, av, ck, cl, aw, ax, cm, cn, C, q, co, cp, cq, cr, cs int32
	var ct, x, ay, cu, az, cv, cw, cx, cy, cz, cA, j, L, cB, aA, cC int32
	var aB, aC, cD, cE, aD, aE, cF, cG, D, r, cH, cI, cJ, k, cK, cL int32
	var cM, cN, cO, aF, N, cP, cQ, cR, aG, O, cS, cT, cU, aH, cV, aI int32
	var aJ, aK, F, cW, cX, cY, cZ, aL, aM, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, aN, aO, df, dg, dh, di, aP, aQ int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, aR, E, dt, du, aS int32
	var dv, dw, dx, dy, dz int64
	aT = m.G0
	c = aT - 80
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == 25536320 {
		goto s
	}
	s = d
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if aX&48 != 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aY != 25437567 {
		goto v
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s&-1048576)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+672))
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a0 == a2 {
		goto w
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if a3 != 0 {
		y = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if e == 0 {
		y = e
		goto b
	}
	G = e & -1048576
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a4 != 0 {
		y = e
		goto b
	}
	R = G - -64
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R+int32(uint32(e)>>6)&16380-256)))))
	S = int32(uint32(e) >> 3)
	if int32(uint32(a5)>>(uint(S)%32))&1 != 0 {
		y = e
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(G)+32))
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)+8))))
	if a6 != 0 {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if a7 == 1 {
		y = e
		goto b
	}
	U = 1
	V = S&131071 + U
	a8 = 0
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R+int32(uint32(V)>>3)&32764-256)))))
	if int32(uint32(a9)>>(uint(V)%32))&U == a8 {
		y = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
	y = e
b:
	l = y
i:
	if l != 0 {
		goto y
	}
z:
	if l != 0 {
		goto A
	}
B:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if bf == 25540488 {
		goto C
	}
	t = d
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if bg&48 != 0 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if bh != 25437567 {
		goto F
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t&-1048576)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+672))
	bk = *(*int32)(unsafe.Add(a, uint32(W)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bj == bl {
		goto G
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(X)+9)))
	if bm != 0 {
		z = 0
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if f == 0 {
		z = f
		goto c
	}
	H = f & -1048576
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if bn != 0 {
		z = f
		goto c
	}
	Y = H - -64
	bo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y+int32(uint32(f)>>6)&16380-256)))))
	Z = int32(uint32(f) >> 3)
	if int32(uint32(bo)>>(uint(Z)%32))&1 != 0 {
		z = f
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(H)+32))
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)+8))))
	if bp != 0 {
		goto H
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if bq == 1 {
		z = f
		goto c
	}
	ab = 1
	ac = Z&131071 + ab
	br = 0
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y+int32(uint32(ac)>>3)&32764-256)))))
	if int32(uint32(bs)>>(uint(ac)%32))&ab == br {
		z = f
		goto c
	}
	m.StepsLeft = b - 1
	Fn3593(m, f)
	a = m.M
	b = m.StepsLeft
	z = f
c:
	n = z
j:
	if n != 0 {
		goto I
	}
J:
	if n != 0 {
		goto K
	}
L:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if by == 25540512 {
		goto M
	}
	u = d
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if bz&48 != 0 {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bA != 25437567 {
		goto P
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u&-1048576)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+672))
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bC == bE {
		goto Q
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+9)))
	if bF != 0 {
		A = 0
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if g == 0 {
		A = g
		goto d
	}
	I = g & -1048576
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if bG != 0 {
		A = g
		goto d
	}
	af = I - -64
	bH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af+int32(uint32(g)>>6)&16380-256)))))
	ag = int32(uint32(g) >> 3)
	if int32(uint32(bH)>>(uint(ag)%32))&1 != 0 {
		A = g
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(I)+32))
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)+8))))
	if bI != 0 {
		goto R
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if bJ == 1 {
		A = g
		goto d
	}
	ai = 1
	aj = ag&131071 + ai
	bK = 0
	bL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af+int32(uint32(aj)>>3)&32764-256)))))
	if int32(uint32(bL)>>(uint(aj)%32))&ai == bK {
		A = g
		goto d
	}
	m.StepsLeft = b - 1
	Fn3593(m, g)
	a = m.M
	b = m.StepsLeft
	A = g
d:
	o = A
k:
	if o != 0 {
		goto S
	}
T:
	if o != 0 {
		goto U
	}
V:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR == 25540560 {
		goto W
	}
	v = d
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if bS&48 != 0 {
		goto Y
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if bT != 25437567 {
		goto Z
	}
	bU = *(*int32)(unsafe.Add(a, uint32(v&-1048576)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+672))
	bW = *(*int32)(unsafe.Add(a, uint32(ak)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bV == bX {
		goto aa
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(al)+9)))
	if bY != 0 {
		B = 0
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if h == 0 {
		B = h
		goto e
	}
	J = h & -1048576
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if bZ != 0 {
		B = h
		goto e
	}
	am = J - -64
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am+int32(uint32(h)>>6)&16380-256)))))
	an = int32(uint32(h) >> 3)
	if int32(uint32(b0)>>(uint(an)%32))&1 != 0 {
		B = h
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(J)+32))
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)+8))))
	if b1 != 0 {
		goto ab
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if b2 == 1 {
		B = h
		goto e
	}
	ap = 1
	aq = an&131071 + ap
	b3 = 0
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am+int32(uint32(aq)>>3)&32764-256)))))
	if int32(uint32(b4)>>(uint(aq)%32))&ap == b3 {
		B = h
		goto e
	}
	m.StepsLeft = b - 1
	Fn3593(m, h)
	a = m.M
	b = m.StepsLeft
	B = h
e:
	p = B
l:
	if p != 0 {
		goto ac
	}
ad:
	if p != 0 {
		goto ae
	}
af:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ca == 25540536 {
		goto ag
	}
	w = d
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if cb&48 != 0 {
		goto ai
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if cc != 25437567 {
		goto aj
	}
	cd = *(*int32)(unsafe.Add(a, uint32(w&-1048576)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+672))
	cf = *(*int32)(unsafe.Add(a, uint32(ar)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if ce == cg {
		goto ak
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(as)+9)))
	if ch != 0 {
		C = 0
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if i == 0 {
		C = i
		goto f
	}
	K = i & -1048576
	ci = *(*int32)(unsafe.Add(a, uint32(K)))
	if ci != 0 {
		C = i
		goto f
	}
	at = K - -64
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at+int32(uint32(i)>>6)&16380-256)))))
	au = int32(uint32(i) >> 3)
	if int32(uint32(cj)>>(uint(au)%32))&1 != 0 {
		C = i
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(K)+32))
	ck = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av)+8))))
	if ck != 0 {
		goto al
	}
	cl = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if cl == 1 {
		C = i
		goto f
	}
	aw = 1
	ax = au&131071 + aw
	cm = 0
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at+int32(uint32(ax)>>3)&32764-256)))))
	if int32(uint32(cn)>>(uint(ax)%32))&aw == cm {
		C = i
		goto f
	}
	m.StepsLeft = b - 1
	Fn3593(m, i)
	a = m.M
	b = m.StepsLeft
	C = i
f:
	q = C
m:
	if q != 0 {
		goto am
	}
an:
	if q != 0 {
		goto ao
	}
ap:
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if ct == 25542440 {
		goto aq
	}
	x = d
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	if cu&48 != 0 {
		goto as
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if cv != 25437567 {
		goto at
	}
	cw = *(*int32)(unsafe.Add(a, uint32(x&-1048576)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+672))
	cy = *(*int32)(unsafe.Add(a, uint32(ay)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cx == cz {
		goto au
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+9)))
	if cA != 0 {
		D = 0
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if j == 0 {
		D = j
		goto g
	}
	L = j & -1048576
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	if cB != 0 {
		D = j
		goto g
	}
	aA = L - -64
	cC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA+int32(uint32(j)>>6)&16380-256)))))
	aB = int32(uint32(j) >> 3)
	if int32(uint32(cC)>>(uint(aB)%32))&1 != 0 {
		D = j
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(L)+32))
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC)+8))))
	if cD != 0 {
		goto av
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if cE == 1 {
		D = j
		goto g
	}
	aD = 1
	aE = aB&131071 + aD
	cF = 0
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA+int32(uint32(aE)>>3)&32764-256)))))
	if int32(uint32(cG)>>(uint(aE)%32))&aD == cF {
		D = j
		goto g
	}
	m.StepsLeft = b - 1
	Fn3593(m, j)
	a = m.M
	b = m.StepsLeft
	D = j
g:
	r = D
n:
	if r != 0 {
		goto aw
	}
ax:
	if r == 0 {
		goto o
	}
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if cJ != 25542440 {
		goto o
	}
	k = r
a:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0 + 52
	dv = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cK
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dv | -498216206336
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aF = 0
	m.StepsLeft = b - 1
	N = Fn6416(m, l0, aF, c+56, 25355324)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto ay
	}
az:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	aS = aF
aA:
	m.G0 = c + 80
	m.StepsLeft = b
	return aS
o:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aG = c + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aG
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	O = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[4])))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = O
	dw = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aH = 48
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + aH
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dw | -498216206336
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aG
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 68
	aI = l0 + aH
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cU
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cV
	aJ = c + 76
	aK = c + 56
	F = c + 40
	cW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	aL = *(*int32)(unsafe.Add(a, uint32(cZ)+20))
	if aL != 0 {
		goto aB
	}
aC:
	m.StepsLeft = b - 1
	c0 = Fn6978(m, l0, l1, aK, aJ, F)
	a = m.M
	b = m.StepsLeft
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	if c0 != 0 {
		goto p
	}
	E = 0
h:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	du = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	aS = E
	goto aA
s:
	k = d
	goto a
u:
	l = s
	goto i
v:
	l = s
	goto i
w:
	l = s
	goto i
x:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	l = e
	goto i
y:
	if l != s {
		s = l
		goto t
	}
	goto z
A:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc == 25536320 {
		k = l
		goto a
	}
	goto B
C:
	k = d
	goto a
E:
	n = t
	goto j
F:
	n = t
	goto j
G:
	n = t
	goto j
H:
	m.StepsLeft = b - 1
	Fn3537(m, f)
	a = m.M
	b = m.StepsLeft
	n = f
	goto j
I:
	if n != t {
		t = n
		goto D
	}
	goto J
K:
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv == 25540488 {
		k = n
		goto a
	}
	goto L
M:
	k = d
	goto a
O:
	o = u
	goto k
P:
	o = u
	goto k
Q:
	o = u
	goto k
R:
	m.StepsLeft = b - 1
	Fn3537(m, g)
	a = m.M
	b = m.StepsLeft
	o = g
	goto k
S:
	if o != u {
		u = o
		goto N
	}
	goto T
U:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if bO == 25540512 {
		k = o
		goto a
	}
	goto V
W:
	k = d
	goto a
Y:
	p = v
	goto l
Z:
	p = v
	goto l
aa:
	p = v
	goto l
ab:
	m.StepsLeft = b - 1
	Fn3537(m, h)
	a = m.M
	b = m.StepsLeft
	p = h
	goto l
ac:
	if p != v {
		v = p
		goto X
	}
	goto ad
ae:
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7 == 25540560 {
		k = p
		goto a
	}
	goto af
ag:
	k = d
	goto a
ai:
	q = w
	goto m
aj:
	q = w
	goto m
ak:
	q = w
	goto m
al:
	m.StepsLeft = b - 1
	Fn3537(m, i)
	a = m.M
	b = m.StepsLeft
	q = i
	goto m
am:
	if q != w {
		w = q
		goto ah
	}
	goto an
ao:
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if cq == 25540536 {
		k = q
		goto a
	}
	goto ap
aq:
	k = d
	goto a
as:
	r = x
	goto n
at:
	r = x
	goto n
au:
	r = x
	goto n
av:
	m.StepsLeft = b - 1
	Fn3537(m, j)
	a = m.M
	b = m.StepsLeft
	r = j
	goto n
aw:
	if r != x {
		x = r
		goto ar
	}
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	m.StepsLeft = b - 1
	Fn11038(m, l0, 53, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto az
p:
	dx = int64(*(*uint32)(unsafe.Add(a, uint32(c)+44)))
	if dx<<32 != -523986010112 {
		goto aD
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[4])))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+1800))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = O
	dy = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dd
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dy | -498216206336
	de = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dc
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = de
	aN = c + 76
	aO = c + 56
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aP = *(*int32)(unsafe.Add(a, uint32(di)+20))
	if aP != 0 {
		goto aE
	}
q:
	m.StepsLeft = b - 1
	dj = Fn6978(m, l0, l1, aO, aN, F)
	a = m.M
	b = m.StepsLeft
	dk = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	if dj != 0 {
		goto r
	}
	E = 0
	goto h
aF:
	m.StepsLeft = b - 1
	c5 = m.T0[aM].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, aK, aJ, F)
	a = m.M
	b = m.StepsLeft
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	if c5 != 0 {
		goto p
	}
	E = 0
	goto h
aB:
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if aM != 0 {
		goto aF
	}
	goto aC
aG:
	E = 1
	goto h
aD:
	aR = 8465092
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR
	m.StepsLeft = b - 1
	Fn11038(m, l0, 728, c+16, 1)
	a = m.M
	b = m.StepsLeft
	E = 0
	goto h
r:
	dz = int64(*(*uint32)(unsafe.Add(a, uint32(c)+44)))
	if dz<<32 == -523986010112 {
		goto aG
	}
	aR = 8509552
	goto aH
aI:
	m.StepsLeft = b - 1
	do = m.T0[aQ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, aO, aN, F)
	a = m.M
	b = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ds
	if do != 0 {
		goto r
	}
	E = 0
	goto h
aE:
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if aQ != 0 {
		goto aI
	}
	goto q
	goto q
}
func Fn8149(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var U, b, V, y, z, s, W, j, X, Y, t, A, Z, B, aa, g int32
	var C, ab, h, D, ac, i, ad, k, ae, u, v, af, ag, E, l, ah int32
	var F, G, ai, d, aj, H, ak, I, J, al, am, an, K, ao, w, ap int32
	var aq, L, ar, n, N, as, at, au, av, x, aw, ax, O, o, ay, az int32
	var P, aA, aB, p, aC, aD, aE, aF int32
	var aG, Q, q, e, r, f, R, S, T, aH int64
	U = m.G0
	b = U - 464
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = 8
	z = *(*int32)(unsafe.Add(a, uint32(V-y)))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 25536136
	s = *(*int32)(unsafe.Add(a, uint32(z+16)))
	aG = *(*int64)(unsafe.Add(a, uint32(z+24)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 408 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	j = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = s & 255
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = s >> 12
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = int32(uint32(s)>>(uint(y)%32)) & 15
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Y != 0 {
		goto f
	}
	t = 8637704
g:
	Q = *(*int64)(unsafe.Add(a, uint32(t)))
	if Q&-4294967296 != -498216206336 {
		goto h
	}
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = g
	C = base.I32_wrap_i64(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 396
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ab
	h = 0
	if C == h {
		p = h
		goto a
	}
	D = b + 404
	m.StepsLeft = c - 1
	ac = Fn8058(m, l0, D)
	a = m.M
	c = m.StepsLeft
	if ac == 0 {
		p = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 25536196
	i = b + 280
	base.MemoryFill(m, i, int32(0), int32(112))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 264 | 4
	q = -1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ad
	k = b + 440
	m.StepsLeft = c - 1
	ae = Fn7794(m, l0, k, b+424, 2, i)
	a = m.M
	c = m.StepsLeft
	if ae != 0 {
		goto i
	}
	P = h
j:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+268))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	p = P
a:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+396))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	m.G0 = b + 464
	m.StepsLeft = c
	return p
f:
	t = X
	goto g
h:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = A
	m.StepsLeft = c - 1
	Z = Fn6542(m, l0, t, b+264)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8488466
	*(*int32)(unsafe.Add(a, uint32(b))) = 8515928
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	if B != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = l0 + 12
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 396
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = aa
	p = A
	goto a
k:
	m.StepsLeft = c - 1
	Fn1062(m, B)
	a = m.M
	c = m.StepsLeft
	goto l
i:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25536196
	u = b + 152
	v = 0
	base.MemoryFill(m, u, v, int32(112))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 136 | 4
	r = -1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = af
	m.StepsLeft = c - 1
	ag = Fn7820(m, l0, k, D, 8577, v, 1, u)
	a = m.M
	c = m.StepsLeft
	if ag == v {
		o = h
		goto b
	}
	E = b + 24
	m.StepsLeft = c - 1
	Fn7822(m, E, k, i, u)
	a = m.M
	c = m.StepsLeft
	base.MemoryCopy(m, i, E, int32(108))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ah) < 2 {
		w = l
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(F)+8))
	S = R & -4294967296
	if S == -523986010112 {
		w = 0
		goto c
	}
	if S != -498216206336 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	I = base.I32_wrap_i64(R)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	if I == 0 {
		O = J
		goto d
	}
	m.StepsLeft = c - 1
	al = Fn8036(m, l0, b+32, b+20)
	a = m.M
	c = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	K = 0
	if al == K {
		o = K
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = ao
c:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24 | 4
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25536136
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	m.StepsLeft = c - 1
	aq = Fn7805(m, l0, k, i, w, b+40)
	a = m.M
	c = m.StepsLeft
	if aq == 0 {
		x = l
		goto e
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = L
	ar = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+456)) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 0
	m.StepsLeft = c - 1
	n = Fn6851(m, l0, 25540512, 8637760, b+448)
	a = m.M
	c = m.StepsLeft
	if n == L {
		x = l
		goto e
	}
	N = 16
	as = *(*int32)(unsafe.Add(a, uint32(b)+48))
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(n+N))) = base.I64_extend_i32_u(as|(at<<8|au<<12)) | -541165879296
	aH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(n+24))) = aH
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(av-N))) = base.I64_extend_i32_u(n) | -498216206336
	x = 1
e:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	o = x
b:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+140))
	az = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	P = o
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	o = 0
	goto b
m:
	G = 0
	ai = m.G0
	d = ai - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	m.StepsLeft = c - 1
	aj = Fn6542(m, l0, F+8, d+12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8488466
	*(*int32)(unsafe.Add(a, uint32(d))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, d)
	a = m.M
	c = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	if H != 0 {
		goto n
	}
o:
	m.G0 = d + 16
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = ak
	goto d
n:
	m.StepsLeft = c - 1
	Fn1062(m, H)
	a = m.M
	c = m.StepsLeft
	goto o
}
func Fn8182(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aa, b, o, ab, p, q, v, w, r, h, ac, ad, x, y, z, ae int32
	var A, af, ag, g, ah, ai, aj, B, ak, C, al, s, am, an, ao, ap int32
	var aq, ar, i, as, at, au, D, av, aw, E, F, ax, ay, az, e, aA int32
	var f, G, t, aB, d, H, aC, I, J, K, aD, j, u, L, N, O int32
	var aE, aF, P, Q, R, aG, aH, aI, S, T, U, aJ, k, aK, aL, aM int32
	var aN, aO, l int32
	var n, V, W, aP, aQ, aR, aS, aT, aU, X, Y int64
	var Z float64
	aa = m.G0
	b = aa - 160
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(o-8)))
	n = *(*int64)(unsafe.Add(a, uint32(ab+16)))
	p = base.I32_wrap_i64(n)
	q = 1023
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p & q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = int32(uint32(p)>>10) & q
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = int32(uint32(p)>>20) & q
	v = 63
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = base.I32_wrap_i64(int64(uint64(n)>>30)) & v
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = base.I32_wrap_i64(int64(uint64(n)>>36)) & v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = base.I32_wrap_i64(int64(uint64(n)>>42)) & 31
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w != 0 {
		goto h
	}
	r = 8637704
i:
	V = *(*int64)(unsafe.Add(a, uint32(r)))
	W = V & -4294967296
	if W == -489626271744 {
		goto j
	}
	if W != -498216206336 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0 + 12
	C = base.I32_wrap_i64(V)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = C
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = al
	if C == 0 {
		goto a
	}
	s = b + 152
	m.StepsLeft = c - 1
	am = Fn8042(m, l0, s, b+108)
	a = m.M
	c = m.StepsLeft
	if am == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	an = Fn8050(m, l0, s, b+112)
	a = m.M
	c = m.StepsLeft
	if an == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[4])))
	m.StepsLeft = c - 1
	ar = Fn8046(m, l0, s, aq+1688, b+80)
	a = m.M
	c = m.StepsLeft
	if ar != 0 {
		goto l
	}
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
a:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
n:
	l = 0
c:
	m.G0 = b + 160
	m.StepsLeft = c
	return l
o:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	goto n
e:
	m.StepsLeft = c - 1
	Fn8026(m, b+72, b+120, T, S, U)
	a = m.M
	c = m.StepsLeft
	aJ = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	m.StepsLeft = c - 1
	k = Fn6851(m, l0, 25540560, 8637760, b+144)
	a = m.M
	c = m.StepsLeft
	if k != 0 {
		goto q
	}
r:
	l = base.B2i32(k != 0)
	goto c
h:
	r = o
	goto i
j:
	if w == 0 {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ad&16 == 0 {
		goto s
	}
	y = h
t:
	z = 0
	m.StepsLeft = c - 1
	ae = Fn8047(m, l0, y, z, b+116)
	a = m.M
	c = m.StepsLeft
	if ae == z {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+116))
	switch A {
	case 0, 6, 7, 8, 9, 10, 11:
		goto u
	case 1:
		g = 8468080
		goto b
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = c - 1
	x = Fn5955(m, h, l0)
	a = m.M
	c = m.StepsLeft
	if x == 0 {
		goto d
	}
	y = x
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = 8422299
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, b, 1)
	a = m.M
	c = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	l = 0
	goto c
v:
	g = 8464644
	goto b
u:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	S = A
	T = 1
	U = 6
	goto e
y:
	g = 8399302
	goto b
x:
	g = 8484506
	goto b
w:
	g = 8488334
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	m.StepsLeft = c - 1
	aj = Fn6542(m, l0, r, b+72)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8522300
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8469305
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+48, 2)
	a = m.M
	c = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if B != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0 + 12
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ak
	goto a
z:
	m.StepsLeft = c - 1
	Fn1062(m, B)
	a = m.M
	c = m.StepsLeft
	goto A
B:
	if uint32(e-12) <= 4294967289 {
		goto C
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if uint32(e) < 9 {
		goto D
	}
	G = 1000
E:
	if e == 6 {
		goto F
	}
	t = G
G:
	aB = m.G0
	d = aB - 32
	m.G0 = d
	H = 1
	if uint64(base.I64_extend_i32_u(f)) <= uint64(base.I64_extend_i32_u(t)-base.I64_extend_i32_u(H)) {
		goto H
	}
I:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	J = d + 27
	K = d + 16
	if f < I {
		goto J
	}
	j = f
	u = K
K:
	L = J - u
	if L <= 9 {
		goto L
	}
M:
	m.StepsLeft = c - 1
	aF = Fn622(m, u, j)
	a = m.M
	c = m.StepsLeft
	P = aF
N:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(d))) = 8413265
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 16
	m.StepsLeft = c - 1
	Fn1069(m, l0, 540, d)
	a = m.M
	c = m.StepsLeft
	R = Q
O:
	m.G0 = d + 32
	aG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	if R == 0 {
		l = 0
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	S = e
	T = f
	U = aI
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8422299
	m.StepsLeft = c - 1
	Fn11038(m, l0, 726, b+16, 1)
	a = m.M
	c = m.StepsLeft
	goto a
g:
	F = 0
	m.StepsLeft = c - 1
	ax = Fn8047(m, l0, E, F, b+116)
	a = m.M
	c = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if ax == F {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if e != 0 {
		goto B
	}
	goto f
l:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto P
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if au&16 != 0 {
		E = i
		goto g
	}
	m.StepsLeft = c - 1
	D = Fn5955(m, i, l0)
	a = m.M
	c = m.StepsLeft
	if D != 0 {
		E = D
		goto g
	}
	goto m
P:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	goto f
C:
	if 6 <= uint32(e) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8422299
	aA = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, b+32, 1)
	a = m.M
	c = m.StepsLeft
	goto a
D:
	G = 60
	goto E
F:
	t = 24
	goto G
H:
	aC = base.I32_rem_u_s(t, f)
	if aC == 0 {
		R = H
		goto O
	}
	goto I
J:
	aD = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aD)
	j = 0 - f
	u = K | 1
	goto K
L:
	N = 1
	O = int32(uint32((32-base.I32_clz(j|N))*1233) >> 12)
	aE = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[18])))
	if L < O-base.B2i32(uint32(j) < uint32(aE))+N {
		P = J
		goto N
	}
	goto M
q:
	aP = int64(*(*int32)(unsafe.Add(a, uint32(b)+100)))
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+84)))
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+80)))
	aS = int64(*(*int32)(unsafe.Add(a, uint32(b)+88)))
	aT = int64(*(*int32)(unsafe.Add(a, uint32(b)+92)))
	aU = int64(*(*int32)(unsafe.Add(a, uint32(b)+96)))
	X = aP | (aQ<<36 | aR<<42 | aS<<30 | aT<<20 | aU<<10)
	Z = base.F64_reinterpret_i64(X)
	if base.F64_ne(Z, Z) != 0 {
		goto Q
	}
	Y = X
R:
	*(*int64)(unsafe.Add(a, uint32(k+16))) = Y
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aK-16))) = base.I64_extend_i32_u(k) | -498216206336
	goto r
Q:
	Y = 9221120237041090560
	goto R
}
func Fn8208(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var U, b, V, y, z, s, W, j, X, Y, t, A, Z, B, aa, g int32
	var C, ab, h, D, ac, i, ad, k, ae, u, v, af, ag, E, l, ah int32
	var F, G, ai, d, aj, H, ak, I, J, al, am, an, K, ao, w, ap int32
	var aq, L, ar, n, N, as, at, au, av, x, aw, ax, O, o, ay, az int32
	var P, aA, aB, p, aC, aD, aE, aF int32
	var aG, Q, q, e, r, f, R, S, T, aH int64
	U = m.G0
	b = U - 464
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = 8
	z = *(*int32)(unsafe.Add(a, uint32(V-y)))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 25536156
	s = *(*int32)(unsafe.Add(a, uint32(z+16)))
	aG = *(*int64)(unsafe.Add(a, uint32(z+24)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 408 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	j = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = s & 255
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = s >> 12
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = int32(uint32(s)>>(uint(y)%32)) & 15
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Y != 0 {
		goto f
	}
	t = 8637704
g:
	Q = *(*int64)(unsafe.Add(a, uint32(t)))
	if Q&-4294967296 != -498216206336 {
		goto h
	}
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = g
	C = base.I32_wrap_i64(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 396
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ab
	h = 0
	if C == h {
		p = h
		goto a
	}
	D = b + 404
	m.StepsLeft = c - 1
	ac = Fn8058(m, l0, D)
	a = m.M
	c = m.StepsLeft
	if ac == 0 {
		p = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 25536196
	i = b + 280
	base.MemoryFill(m, i, int32(0), int32(112))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 264 | 4
	q = -1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ad
	k = b + 440
	m.StepsLeft = c - 1
	ae = Fn7794(m, l0, k, b+424, 1, i)
	a = m.M
	c = m.StepsLeft
	if ae != 0 {
		goto i
	}
	P = h
j:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+268))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	p = P
a:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+396))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	m.G0 = b + 464
	m.StepsLeft = c
	return p
f:
	t = X
	goto g
h:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = A
	m.StepsLeft = c - 1
	Z = Fn6542(m, l0, t, b+264)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8488466
	*(*int32)(unsafe.Add(a, uint32(b))) = 8515970
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	if B != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = l0 + 12
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 396
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = aa
	p = A
	goto a
k:
	m.StepsLeft = c - 1
	Fn1062(m, B)
	a = m.M
	c = m.StepsLeft
	goto l
i:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25536196
	u = b + 152
	v = 0
	base.MemoryFill(m, u, v, int32(112))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 136 | 4
	r = -1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = af
	m.StepsLeft = c - 1
	ag = Fn7820(m, l0, k, D, 8576, v, 1, u)
	a = m.M
	c = m.StepsLeft
	if ag == v {
		o = h
		goto b
	}
	E = b + 24
	m.StepsLeft = c - 1
	Fn7822(m, E, k, i, u)
	a = m.M
	c = m.StepsLeft
	base.MemoryCopy(m, i, E, int32(108))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ah) < 2 {
		w = l
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(F)+8))
	S = R & -4294967296
	if S == -523986010112 {
		w = 0
		goto c
	}
	if S != -498216206336 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	I = base.I32_wrap_i64(R)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	if I == 0 {
		O = J
		goto d
	}
	m.StepsLeft = c - 1
	al = Fn8036(m, l0, b+32, b+20)
	a = m.M
	c = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	K = 0
	if al == K {
		o = K
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = ao
c:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24 | 4
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25536156
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	m.StepsLeft = c - 1
	aq = Fn7803(m, l0, k, i, w, b+40)
	a = m.M
	c = m.StepsLeft
	if aq == 0 {
		x = l
		goto e
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = L
	ar = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+456)) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 0
	m.StepsLeft = c - 1
	n = Fn6851(m, l0, 25540536, 8637760, b+448)
	a = m.M
	c = m.StepsLeft
	if n == L {
		x = l
		goto e
	}
	N = 16
	as = *(*int32)(unsafe.Add(a, uint32(b)+48))
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(n+N))) = base.I64_extend_i32_u(as|(at<<8|au<<12)) | -541165879296
	aH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(n+24))) = aH
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(av-N))) = base.I64_extend_i32_u(n) | -498216206336
	x = 1
e:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	o = x
b:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+140))
	az = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	P = o
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	o = 0
	goto b
m:
	G = 0
	ai = m.G0
	d = ai - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	m.StepsLeft = c - 1
	aj = Fn6542(m, l0, F+8, d+12)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8488466
	*(*int32)(unsafe.Add(a, uint32(d))) = 8440396
	m.StepsLeft = c - 1
	Fn1101(m, l0, 56, d)
	a = m.M
	c = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	if H != 0 {
		goto n
	}
o:
	m.G0 = d + 16
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = ak
	goto d
n:
	m.StepsLeft = c - 1
	Fn1062(m, H)
	a = m.M
	c = m.StepsLeft
	goto o
}
func Fn9524(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, U, a4, E, V, F, W, X, Y, Z, aa, ab, ac, G, ad int64
	var ae, af, ag, ah, ai, s, aj, a5, H, ak, I, al, am, an, ao, ap int64
	var aq, ar, J, as, at, au, av, aw, ax, i, ay, az, aA, t, aB, a6 int64
	var K, u, j, aC, aD, aE, v, aF, a7, L, w, k, l, aG, aH, aI int64
	var aJ, a8, N float64
	var aK, O, a9, ba, c, g, e, bb, bc, n, aL, aM, x, y, aN, bd int32
	var o, aO, aP, z, A, aQ, aR, h, B, aS, P, be, Q, C, bf, p int32
	var aT, f, aU, R, bg, S, D, bh, q, aV, bi, aW, aX, aY, aZ, a0 int32
	var a1, T, bj, bk, a2, a3, bl, bm int32
	d = 0
	aJ = float64(0)
	switch l1 - 1 {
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
	m.StepsLeft = a - 1
	a8 = Fn9525(m, l0)
	b = m.M
	a = m.StepsLeft
	N = base.F64_abs(a8)
d:
	m.StepsLeft = a
	return N
o:
	bm = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a
	return base.F64_convert_i32_s(bm)
n:
	bl = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a
	return base.F64_convert_i32_s(bl)
m:
	T = 0
	bj = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	bk = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	a2 = T - (bj + bk)
	if T < a2 {
		goto p
	}
	a3 = T
q:
	m.StepsLeft = a
	return base.F64_convert_i32_u(a3)
l:
	bi = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	aW = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	aX = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if aW < aX {
		goto r
	}
	aY = aX
s:
	aZ = 0 - (bi + aY)
	a0 = 0
	if a0 < aZ {
		goto t
	}
	a1 = a0
u:
	m.StepsLeft = a
	return base.F64_convert_i32_u(a1)
k:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	aU = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	R = aU ^ -1
	if R < f {
		N = aJ
		goto d
	}
	aC = *(*int64)(unsafe.Add(b, uint32(l0)+48))
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bg == 0 {
		goto v
	}
	bh = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	q = R
	aF = d
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = q + (0 - f)
	if aV < 0 {
		L = 0
		goto e
	}
	if bh <= aV {
		L = 0
		goto e
	}
	a7 = int64(*(*int8)(unsafe.Add(b, uint32(q+(base.I32_wrap_i64(aC)-f)))))
	L = a7
e:
	w = L + aF*10
	if q <= f {
		k = w
		goto c
	}
	if uint64(w) < 1000000000000000001 {
		q = q - 1
		aF = w
		goto w
	}
	k = w
c:
	if k == 0 {
		N = aJ
		goto d
	}
	l = k
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = 10
	aH = base.I64_div_u_s(l, aG)
	if l != aH*aG {
		aI = l
		goto y
	}
	if 9 < uint64(l) {
		l = aH
		goto x
	}
	aI = 0
y:
	m.StepsLeft = a
	return base.F64_convert_i64_u(aI)
j:
	aR = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if aR < h {
		goto z
	}
	B = h
A:
	aS = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	P = aS ^ -1
	if P < B {
		j = d
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(l0)+48))
	be = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if be == 0 {
		goto B
	}
	bf = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	p = P
	aB = d
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = p + (0 - h)
	if aT < 0 {
		K = 0
		goto f
	}
	if bf <= aT {
		K = 0
		goto f
	}
	a6 = int64(*(*int8)(unsafe.Add(b, uint32(p+(base.I32_wrap_i64(ay)-h)))))
	K = a6
f:
	u = K + aB*10
	if p <= B {
		j = u
		goto a
	}
	if uint64(u) < 1000000000000000001 {
		p = p - 1
		aB = u
		goto C
	}
	j = u
a:
	m.StepsLeft = a
	return base.F64_convert_i64_u(j)
i:
	aK = 17
	O = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	ba = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	c = a9 + ba
	g = O + c - 1
	if aK <= g {
		goto D
	}
	e = g
E:
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if bb&1 != 0 {
		goto F
	}
	if g < 0 {
		goto G
	}
	s = *(*int64)(unsafe.Add(b, uint32(l0)+48))
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bd == 1 {
		goto H
	}
	I = base.I64_extend_i32_u(e)
	if g != 0 {
		goto I
	}
	av = d
	aw = I
J:
	aQ = base.I32_wrap_i64(aw) - c
	if uint32(aQ) <= 15 {
		goto K
	}
	ax = 0
L:
	i = av*10 + ax
b:
	m.StepsLeft = a
	return base.F64_convert_i64_s(i)
D:
	e = aK
	goto E
F:
	if g < 0 {
		goto M
	}
	r = *(*int64)(unsafe.Add(b, uint32(l0)+48))
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bc == 1 {
		goto N
	}
	F = base.I64_extend_i32_u(e)
	if g != 0 {
		goto O
	}
	ag = d
	ah = F
P:
	aN = base.I32_wrap_i64(ah) - c
	if uint32(aN) <= 15 {
		goto Q
	}
	ai = 0
R:
	m.StepsLeft = a
	return base.F64_convert_i64_s(ag*10 + ai)
M:
	m.StepsLeft = a
	return float64(0)
N:
	n = e
	U = d
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = 0 - c + n
	if aL < 0 {
		E = 0
		goto g
	}
	if O <= aL {
		E = 0
		goto g
	}
	a4 = int64(*(*int8)(unsafe.Add(b, uint32(n+(base.I32_wrap_i64(r)-c)))))
	E = a4
g:
	V = E + U*10
	if 0 < n {
		n = n - 1
		U = V
		goto S
	}
	i = V
	goto b
O:
	W = 1
	X = F + W
	aM = 2
	x = e<<(uint(aM)%32) - c<<(uint(aM)%32)
	y = e - c
	Y = 0
	Z = F
	aa = X & 62
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(y) <= 15 {
		goto U
	}
	ab = 0
V:
	if uint32(y-1) <= 15 {
		goto W
	}
	ac = 0
X:
	G = (Y*10+ab)*10 + ac
	ad = 2
	ae = Z - ad
	af = aa - ad
	if base.B2i32(af == 0) == 0 {
		x = x - 8
		y = y - 2
		Y = G
		Z = ae
		aa = af
		goto T
	}
	if X&W == 0 {
		i = G
		goto b
	}
	ag = G
	ah = ae
	goto P
U:
	ab = int64(uint64(r)>>(uint(base.I64_extend_i32_u(x))%64)) & 15
	goto V
W:
	ac = int64(uint64(r)>>(uint(base.I64_extend_i32_u(x-4))%64)) & 15
	goto X
Q:
	ai = int64(uint64(r)>>(uint(base.I64_extend_i32_u(aN<<2))%64)) & 15
	goto R
G:
	m.StepsLeft = a
	return float64(0)
H:
	o = e
	aj = d
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = 0 - c + o
	if aO < 0 {
		H = 0
		goto h
	}
	if O <= aO {
		H = 0
		goto h
	}
	a5 = int64(*(*int8)(unsafe.Add(b, uint32(o+(base.I32_wrap_i64(s)-c)))))
	H = a5
h:
	ak = H + aj*10
	if 0 < o {
		o = o - 1
		aj = ak
		goto Y
	}
	i = ak
	goto b
I:
	al = 1
	am = I + al
	aP = 2
	z = e<<(uint(aP)%32) - c<<(uint(aP)%32)
	A = e - c
	an = 0
	ao = I
	ap = am & 62
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(A) <= 15 {
		goto aa
	}
	aq = 0
ab:
	if uint32(A-1) <= 15 {
		goto ac
	}
	ar = 0
ad:
	J = (an*10+aq)*10 + ar
	as = 2
	at = ao - as
	au = ap - as
	if au != 0 {
		z = z - 8
		A = A - 2
		an = J
		ao = at
		ap = au
		goto Z
	}
	if am&al == 0 {
		i = J
		goto b
	}
	av = J
	aw = at
	goto J
aa:
	aq = int64(uint64(s)>>(uint(base.I64_extend_i32_u(z))%64)) & 15
	goto ab
ac:
	ar = int64(uint64(s)>>(uint(base.I64_extend_i32_u(z-4))%64)) & 15
	goto ad
K:
	ax = int64(uint64(s)>>(uint(base.I64_extend_i32_u(aQ<<2))%64)) & 15
	goto L
z:
	B = aR
	goto A
B:
	Q = (aS + h ^ -1) << 2
	C = P
	az = d
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(C+(0-h)) <= 15 {
		goto af
	}
	aA = 0
ag:
	t = az*10 + aA
	if C <= B {
		j = t
		goto a
	}
	if uint64(t) < 1000000000000000001 {
		Q = Q - 4
		C = C - 1
		az = t
		goto ae
	}
	j = t
	goto a
af:
	aA = int64(uint64(ay)>>(uint(base.I64_extend_i32_u(Q))%64)) & 15
	goto ag
v:
	S = (f + aU ^ -1) << 2
	D = R
	aD = d
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(D+(0-f)) <= 15 {
		goto ai
	}
	aE = 0
aj:
	v = aD*10 + aE
	if D <= f {
		k = v
		goto c
	}
	if uint64(v) < 1000000000000000001 {
		S = S - 4
		D = D - 1
		aD = v
		goto ah
	}
	k = v
	goto c
ai:
	aE = int64(uint64(aC)>>(uint(base.I64_extend_i32_u(S))%64)) & 15
	goto aj
r:
	aY = aW
	goto s
t:
	a1 = aZ
	goto u
p:
	a3 = a2
	goto q
}
func Fn9759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cq, k, cr, cs, ct, cu, aZ, a0, a1, h, a2, cv, a3, a4, c int32
	var a5, H, ak, a6, al, cw, cx, cy, am, cz, I, J, a7, cA, K, a8 int32
	var a9, an, cB, L, N, ba, O, bb, cC, ao, y, cD, bc, z, bd, s int32
	var cE, cF, ap, cG, cH, cI, cJ, be, cK, bf, cL, u, cM, cN, bg, aq int32
	var cO, P, ar, cP, bh, cQ, as, Q, l, cR, cS, at, cT, cU, cV, cW int32
	var bi, cX, bj, cY, A, cZ, au, av, aw, ax, c0, c1, bk, c2, ay, bl int32
	var c3, bm, c4, bn, c5, c6, bo, bp, bq, br, e, c7, c8, c9, da, bs int32
	var B, bt, az, bu, db, aA, dc, aB, R, n, bv, dd, bw, bx, d, by int32
	var S, aC, bz, aD, de, df, dg, aE, dh, T, U, bA, di, V, bB, bC int32
	var aF, dj, W, X, bD, Y, bE, f, dk, aG, C, dl, bF, D, bG, t int32
	var dm, dn, aH, do, dp, dq, dr, bH, ds, bI, dt, v, du, dv, bJ, aI int32
	var dw, Z, aJ, dx, bK, dy, aK, aa, o, dz, dA, aL, dB, dC, dD, dE int32
	var bL, dF, bM, dG, E, dH, aM, aN, aO, aP, dI, dJ, bN, dK, aQ, bO int32
	var dL, bP, dM, bQ, dN, dO, bR, bS, bT, bU, aR, w, bV, p, ab, dP int32
	var i, dQ, aS, dR, dS, dT, dU, bW, dV, bX, dW, ac, dX, ad, ae, dY int32
	var dZ, bY, d0, d1, d2, bZ, d3, d4, d5, b0, d6, d7, d8, b1, d9, b2 int32
	var aT, F, ea, eb, q, b3, g, ec, ed, b4, ee, ef, eg, eh, b5, ei int32
	var ej, b6, ek, b7, b8, af, aU, el, em, b9, ca, en, aV, cb, eo, ep int32
	var cc, cd, eq, ce, er, es, cf, et, cg, eu, ch, aW, G, r, ag, ev int32
	var j, ew, aX, ex, ey, ez, eA, ci, eB, cj, eC, ah, eD, ai, aj, eE int32
	var eF, ck, eG, eH, eI, cl, eJ, eK, eL, cm, eM, eN, eO, cn, eP, co int32
	var aY, cp int32
	_, _, _ = cB, dj, ej
	x = 0
	cq = m.G0
	k = cq + -64
	m.G0 = k
	if l3 <= l2 {
		w = x
		goto d
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if cr&1 != 0 {
		e = x
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cu != 0 {
		goto D
	}
	aZ = l1 + 4
E:
	a0 = cs<<1 + aZ
	a1 = a0 + l2<<1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if h&63488 != 55296 {
		c = h
		goto a
	}
	if h&1024 == 0 {
		goto F
	}
	if l2 <= 0 {
		c = h
		goto a
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a1-2))))
	if a4&64512 != 55296 {
		c = h
		goto a
	}
	c = h + a4<<10 - 56613888
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if a5 == 0 {
		goto G
	}
	al = a5
H:
	cw = *(*int32)(unsafe.Add(a, uint32(al)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	m.StepsLeft = b - 1
	cy = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, al, c)
	a = m.M
	b = m.StepsLeft
	bb = cy
I:
	if bb == 0 {
		e = x
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(l0)+440)))
	if ao < 0 {
		goto J
	}
	y = ao >> 5
K:
	switch y {
	case 0:
		e = y
		goto c
	case 1:
		goto L
	default:
	}
	as = l0 + 436
	Q = 0
	l = y - Q
	cR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Q < cR {
		A = l
		goto f
	}
	if l2 != 0 {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	at = cS - l
	if at < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = at
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = cT + l
	A = at
f:
	if l <= 0 {
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cZ {
		goto l
	}
	au = 0
	av = Q
	aw = A << 1
	ax = A
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c1 != 0 {
		goto N
	}
	bk = l1 + 4
O:
	c2 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(as)+4)))
	if ay < 0 {
		goto P
	}
	bl = ay >> 5
Q:
	if uint32(av) < uint32(bl) {
		goto R
	}
	bn = 65535
S:
	*(*uint16)(unsafe.Add(a, uint32(bk+aw))) = uint16(bn)
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c6 != 0 {
		goto T
	}
	bo = l1 + 84
U:
	*(*uint8)(unsafe.Add(a, uint32(bo+ax))) = uint8(Q)
	bp = 2
	bq = 1
	br = av + bq
	if y != br {
		au = au + bp
		av = br
		aw = aw + bp
		ax = ax + bq
		goto M
	}
l:
	e = l
c:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+520)))
	if c7&1 != 0 {
		w = e
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if da != 0 {
		goto V
	}
	bs = l1 + 4
W:
	B = c8<<1 + bs
	bt = 1
	az = l3 - bt
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(B+az<<(uint(bt)%32)))))
	if base.B2i32(bu&64512 != 56320)|base.B2i32(l3 < 2) == 0 {
		goto X
	}
	aB = bu
	R = az
Y:
	n = aB & 65535
	if aB&63488 != 55296 {
		d = n
		goto b
	}
	if n&1024 == 0 {
		goto Z
	}
	if R <= 0 {
		d = n
		goto b
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(B+R<<1-2))))
	if bx&64512 != 55296 {
		d = n
		goto b
	}
	d = n + bx<<10 - 56613888
b:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if by == 0 {
		goto aa
	}
	aD = by
ab:
	de = *(*int32)(unsafe.Add(a, uint32(aD)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+8))
	m.StepsLeft = b - 1
	dg = m.T0[df].(func(*base.Module, int32, int32) int32)(m, aD, d)
	a = m.M
	b = m.StepsLeft
	bE = dg
ac:
	if bE == 0 {
		w = e
		goto d
	}
	f = l3 + e
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(l0)+656)))
	if aG < 0 {
		goto ad
	}
	C = aG >> 5
ae:
	switch C {
	case 0:
		aR = C
		goto m
	case 1:
		goto af
	default:
	}
	aK = l0 + 652
	aa = 0
	o = C - aa
	dz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aa < dz {
		E = o
		goto g
	}
	if f != 0 {
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	aL = dA - o
	if aL < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = aL
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = dB + o
	E = aL
g:
	if o <= 0 {
		goto o
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dH {
		goto o
	}
	aM = 0
	aN = aa
	aO = E << 1
	aP = E
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dJ != 0 {
		goto ah
	}
	bN = l1 + 4
ai:
	dK = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	aQ = int32(*(*int16)(unsafe.Add(a, uint32(aK)+4)))
	if aQ < 0 {
		goto aj
	}
	bO = aQ >> 5
ak:
	if uint32(aN) < uint32(bO) {
		goto al
	}
	bQ = 65535
am:
	*(*uint16)(unsafe.Add(a, uint32(bN+aO))) = uint16(bQ)
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dO != 0 {
		goto an
	}
	bR = l1 + 84
ao:
	*(*uint8)(unsafe.Add(a, uint32(bR+aP))) = uint8(aa)
	bS = 2
	bT = 1
	bU = aN + bT
	if C != bU {
		aM = aM + bS
		aN = bU
		aO = aO + bS
		aP = aP + bT
		goto ag
	}
o:
	aR = o
m:
	w = aR + e
d:
	bV = l3 + w
	p = l0 + 4
	ab = 0
	dP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ab < dP {
		aT = ab
		goto p
	}
	if l1 == p {
		goto ap
	}
	i = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if i == 0 {
		aT = ab
		goto p
	}
	if l2 != 0 {
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	aS = dQ - i
	if aS < 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = aS
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = dR + i
	ac = aS
r:
	if i <= 0 {
		goto s
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dX {
		goto s
	}
	ad = 0
	ae = ab
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dZ != 0 {
		goto ar
	}
	bY = l1 + 4
as:
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+124))
	d1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if d2 != 0 {
		goto at
	}
	bZ = l0 + 8
au:
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(d0<<1+bZ+ae))))
	*(*uint16)(unsafe.Add(a, uint32(bY+ac<<1+ae))) = uint16(d3)
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d5 != 0 {
		goto av
	}
	b0 = l1 + 84
aw:
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+124))
	d7 = *(*int32)(unsafe.Add(a, uint32(p)+84))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if d8 != 0 {
		goto ax
	}
	b1 = l0 + 88
ay:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d6+b1+ad))))
	*(*uint8)(unsafe.Add(a, uint32(b0+ac+ad))) = uint8(d9)
	b2 = ad + 1
	if i != b2 {
		ad = b2
		ae = ae + 2
		goto aq
	}
s:
	aT = i
p:
	F = aT
az:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+268)))
	if ea == 1 {
		goto aA
	}
	aW = F
aB:
	G = bV + aW
	r = l0 + 136
	ag = 0
	ev = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ag < ev {
		aY = ag
		goto t
	}
	if l1 == r {
		goto aC
	}
	j = *(*int32)(unsafe.Add(a, uint32(r)+128))
	if j == 0 {
		aY = ag
		goto t
	}
	if G != 0 {
		goto u
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	aX = ew - j
	if aX < 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = aX
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = ex + j
	ah = aX
v:
	if j <= 0 {
		goto w
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < eD {
		goto w
	}
	ai = 0
	aj = ag
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if eF != 0 {
		goto aE
	}
	ck = l1 + 4
aF:
	eG = *(*int32)(unsafe.Add(a, uint32(r)+124))
	eH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if eI != 0 {
		goto aG
	}
	cl = l0 + 140
aH:
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(eG<<1+cl+aj))))
	*(*uint16)(unsafe.Add(a, uint32(ck+ah<<1+aj))) = uint16(eJ)
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if eL != 0 {
		goto aI
	}
	cm = l1 + 84
aJ:
	eM = *(*int32)(unsafe.Add(a, uint32(r)+124))
	eN = *(*int32)(unsafe.Add(a, uint32(r)+84))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if eO != 0 {
		goto aK
	}
	cn = l0 + 220
aL:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eM+cn+ai))))
	*(*uint8)(unsafe.Add(a, uint32(cm+ah+ai))) = uint8(eP)
	co = ai + 1
	if j != co {
		ai = co
		aj = aj + 2
		goto aD
	}
w:
	aY = j
t:
	cp = aY
aM:
	m.G0 = k - -64
	m.StepsLeft = b
	return cp + (aW + w)
D:
	aZ = ct
	goto E
F:
	a2 = l2 + 1
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if a2 == cv {
		c = h
		goto a
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a0+a2<<1))))
	if a3&64512 != 56320 {
		c = h
		goto a
	}
	c = h<<10 + a3 - 56613888
	goto a
aN:
	if 1114111 < c {
		e = x
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(am)))
	if c < cz {
		O = x
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	J = I - 1
	a7 = 2
	if base.B2i32(I == a7)|base.B2i32(I < a7) != 0 {
		O = J
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(am+I<<2-8)))
	if cA <= c {
		O = J
		goto h
	}
	K = int32(uint32(J) >> 1)
	a8 = 0
	a9 = J
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(am+K<<2)))
	cB = base.B2i32(c < an)
	if c < an {
		goto aP
	}
	L = K
aQ:
	if c < an {
		goto aR
	}
	N = a9
aS:
	ba = int32(uint32(L+N) >> 1)
	if L != ba {
		K = ba
		a8 = L
		a9 = N
		goto aO
	}
	O = N
h:
	bb = O & 1
	goto I
G:
	H = l0 + 284
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(H)+48))
	if ak == 0 {
		goto aN
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	if a6 == 0 {
		H = ak + 4
		goto aT
	}
	al = a6
	goto H
aP:
	L = a8
	goto aQ
aR:
	N = K
	goto aS
L:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	if ao&2 != 0 {
		goto aU
	}
	bc = cD
aV:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	bd = 0
	if uint32(z) < 65536 {
		goto aW
	}
	s = 2
aX:
	cE = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cE {
		goto x
	}
	if l2 != 0 {
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	ap = cF - s
	if ap < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = ap
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = cG + s
	u = ap
z:
	cM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cM {
		goto x
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bg != 0 {
		goto aY
	}
	aq = l1 + 84
aZ:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bg != 0 {
		goto a0
	}
	P = l1 + 4
a1:
	if uint32(z) <= 65535 {
		goto a2
	}
	ar = 1
	cP = int32(uint32(z)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(P+u<<(uint(ar)%32)))) = uint16(cP)
	bh = u + ar
	cQ = z&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(P+bh<<(uint(ar)%32)))) = uint16(cQ)
	*(*uint8)(unsafe.Add(a, uint32(aq+bh))) = uint8(bd)
a3:
	*(*uint8)(unsafe.Add(a, uint32(aq+u))) = uint8(bd)
x:
	e = s
	goto c
J:
	y = cC
	goto K
aU:
	bc = l0 + 442
	goto aV
aW:
	s = 1
	goto aX
y:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if l2 != cH {
		goto a4
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cJ != 0 {
		goto a5
	}
	be = 40
a6:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	bf = cK + l2
	if !(be-bf < s) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = l2 + s
		u = bf
		goto z
	}
a4:
	m.StepsLeft = b - 1
	cL = Fn9499(m, l1, l2, s, l4)
	a = m.M
	b = m.StepsLeft
	u = cL
	goto z
a5:
	be = cI
	goto a6
aY:
	aq = cN
	goto aZ
a0:
	P = cO
	goto a1
a2:
	*(*uint16)(unsafe.Add(a, uint32(P+u<<1))) = uint16(z)
	goto a3
k:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if l2 != cU {
		goto a7
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cW != 0 {
		goto a8
	}
	bi = 40
a9:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	bj = cX + l2
	if !(bi-bj < l) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = l2 + l
		A = bj
		goto f
	}
a7:
	m.StepsLeft = b - 1
	cY = Fn9499(m, l1, l2, l, l4)
	a = m.M
	b = m.StepsLeft
	A = cY
	goto f
a8:
	bi = cV
	goto a9
N:
	bk = c0
	goto O
P:
	bl = c2
	goto Q
R:
	c3 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if ay&2 != 0 {
		goto ba
	}
	bm = c3
bb:
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(bm+au))))
	bn = c4
	goto S
ba:
	bm = l0 + 442
	goto bb
T:
	bo = c5
	goto U
V:
	bs = c9
	goto W
X:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(B+l3<<1-4))))
	if db&64512 == 55296 {
		goto bc
	}
	aA = az
bd:
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(B+aA<<1))))
	aB = dc
	R = aA
	goto Y
bc:
	aA = l3 - 2
	goto bd
Z:
	bv = R + 1
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if bv == dd {
		d = n
		goto b
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(B+bv<<1))))
	if bw&64512 != 56320 {
		d = n
		goto b
	}
	d = n<<10 + bw - 56613888
	goto b
be:
	if 1114111 < d {
		w = e
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if d < dh {
		Y = 0
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = T - 1
	bA = 2
	if base.B2i32(T == bA)|base.B2i32(T < bA) != 0 {
		Y = U
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(aE+T<<2-8)))
	if di <= d {
		Y = U
		goto i
	}
	V = int32(uint32(U) >> 1)
	bB = 0
	bC = U
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE+V<<2)))
	dj = base.B2i32(d < aF)
	if d < aF {
		goto bg
	}
	W = V
bh:
	if d < aF {
		goto bi
	}
	X = bC
bj:
	bD = int32(uint32(W+X) >> 1)
	if W != bD {
		V = bD
		bB = W
		bC = X
		goto bf
	}
	Y = X
i:
	bE = Y & 1
	goto ac
aa:
	S = l0 + 500
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(S)+48))
	if aC == 0 {
		goto be
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	if bz == 0 {
		S = aC + 4
		goto bk
	}
	aD = bz
	goto ab
bg:
	W = bB
	goto bh
bi:
	X = V
	goto bj
af:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	if aG&2 != 0 {
		goto bl
	}
	bF = dl
bm:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	bG = 0
	if uint32(D) < 65536 {
		goto bn
	}
	t = 2
bo:
	dm = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dm {
		goto A
	}
	if f != 0 {
		goto B
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	aH = dn - t
	if aH < 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = aH
	do = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = do + t
	v = aH
C:
	du = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < du {
		goto A
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bJ != 0 {
		goto bp
	}
	aI = l1 + 84
bq:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bJ != 0 {
		goto br
	}
	Z = l1 + 4
bs:
	if uint32(D) <= 65535 {
		goto bt
	}
	aJ = 1
	dx = int32(uint32(D)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(Z+v<<(uint(aJ)%32)))) = uint16(dx)
	bK = v + aJ
	dy = D&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(Z+bK<<(uint(aJ)%32)))) = uint16(dy)
	*(*uint8)(unsafe.Add(a, uint32(aI+bK))) = uint8(bG)
bu:
	*(*uint8)(unsafe.Add(a, uint32(aI+v))) = uint8(bG)
A:
	aR = t
	goto m
ad:
	C = dk
	goto ae
bl:
	bF = l0 + 658
	goto bm
bn:
	t = 1
	goto bo
B:
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if f != dp {
		goto bv
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dr != 0 {
		goto bw
	}
	bH = 40
bx:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	bI = ds + f
	if !(bH-bI < t) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = f + t
		v = bI
		goto C
	}
bv:
	m.StepsLeft = b - 1
	dt = Fn9499(m, l1, f, t, l4)
	a = m.M
	b = m.StepsLeft
	v = dt
	goto C
bw:
	bH = dq
	goto bx
bp:
	aI = dv
	goto bq
br:
	Z = dw
	goto bs
bt:
	*(*uint16)(unsafe.Add(a, uint32(Z+v<<1))) = uint16(D)
	goto bu
n:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if f != dC {
		goto by
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dE != 0 {
		goto bz
	}
	bL = 40
bA:
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	bM = dF + f
	if !(bL-bM < o) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = f + o
		E = bM
		goto g
	}
by:
	m.StepsLeft = b - 1
	dG = Fn9499(m, l1, f, o, l4)
	a = m.M
	b = m.StepsLeft
	E = dG
	goto g
bz:
	bL = dD
	goto bA
ah:
	bN = dI
	goto ai
aj:
	bO = dK
	goto ak
al:
	dL = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if aQ&2 != 0 {
		goto bB
	}
	bP = dL
bC:
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(bP+aM))))
	bQ = dM
	goto am
bB:
	bP = l0 + 658
	goto bC
an:
	bR = dN
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	F = 0
	goto az
q:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if l2 != dS {
		goto bD
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dU != 0 {
		goto bE
	}
	bW = 40
bF:
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	bX = dV + l2
	if !(bW-bX < i) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = l2 + i
		ac = bX
		goto r
	}
bD:
	m.StepsLeft = b - 1
	dW = Fn9499(m, l1, l2, i, l4)
	a = m.M
	b = m.StepsLeft
	ac = dW
	goto r
bE:
	bW = dT
	goto bF
ar:
	bY = dY
	goto as
at:
	bZ = d1
	goto au
av:
	b0 = d4
	goto aw
ax:
	b1 = d7
	goto ay
aA:
	eb = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(eb)
	*(*int32)(unsafe.Add(a, uint32(k))) = 25837860
	q = l2 + F
	b3 = 0
	g = b3 + (q - (bV + F))
	ec = *(*int32)(unsafe.Add(a, uint32(l4)))
	if b3 < ec {
		goto e
	}
	if 0 < g {
		goto bG
	}
	b6 = 0 - g
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	b7 = ek + q
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	af = q - g
	aU = (b8 - af) << 1
	if aU != 0 {
		goto bH
	}
	aV = b8
bI:
	if af != aV {
		goto bJ
	}
	ce = af
bK:
	*(*int32)(unsafe.Add(a, uint32(l1)+128)) = ce + g
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = 25837860
	er = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if er&4 == 0 {
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cf = es - 4
	et = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = et - 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	if cg != 0 {
		goto j
	}
	eu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ch = eu - 4
	if ch == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, ch)
	a = m.M
	b = m.StepsLeft
j:
	aW = g + F
	goto aB
bG:
	if q != 0 {
		goto bL
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	b4 = ed - g
	if !(b4 < 0) {
		*(*int32)(unsafe.Add(a, uint32(l1)+124)) = b4
		ee = *(*int32)(unsafe.Add(a, uint32(l1)+128))
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = ee + g
		goto e
	}
bL:
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if q != ef {
		goto bM
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if eh != 0 {
		goto bN
	}
	b5 = 40
bO:
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if !(b5-(ei+q) < g) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = q + g
		goto e
	}
bM:
	m.StepsLeft = b - 1
	ej = Fn9499(m, l1, q, g, l4)
	a = m.M
	b = m.StepsLeft
	goto e
bN:
	b5 = eg
	goto bO
bH:
	if aU != 0 {
		goto bP
	}
bQ:
	en = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	aV = en
	goto bI
bP:
	el = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if em != 0 {
		goto bR
	}
	b9 = l1 + 4
bS:
	ca = b7<<1 + b9
	base.MemoryCopy(m, ca, ca+b6<<1, aU)
	goto bQ
bR:
	b9 = el
	goto bS
bJ:
	cb = aV - af
	if cb != 0 {
		goto bT
	}
bU:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	ce = eq
	goto bK
bT:
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ep != 0 {
		goto bV
	}
	cc = l1 + 84
bW:
	cd = cc + b7
	base.MemoryCopy(m, cd, cd+b6, cb)
	goto bU
bV:
	cc = eo
	goto bW
aC:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	cp = 0
	goto aM
u:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if G != ey {
		goto bX
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if eA != 0 {
		goto bY
	}
	ci = 40
bZ:
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	cj = eB + G
	if !(ci-cj < j) {
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = G + j
		ah = cj
		goto v
	}
bX:
	m.StepsLeft = b - 1
	eC = Fn9499(m, l1, G, j, l4)
	a = m.M
	b = m.StepsLeft
	ah = eC
	goto v
bY:
	ci = ez
	goto bZ
aE:
	ck = eE
	goto aF
aG:
	cl = eH
	goto aH
aI:
	cm = eK
	goto aJ
aK:
	cn = eN
	goto aL
}
func Fn10060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, r, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, A, ag, h, c, B, ah, d, ai, s, t, aj, ak, i, e int32
	var al, C, am, D, an, j, f, ao, E, ap, F, aq, ar, as, k, u int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, G, aF, l, v int32
	var aG, H, aH, aI, aJ, g, aK, aL, aM, aN, n, w, aO, I, aP, o int32
	var x, aQ, J, K, aR, p, y, aS, L, N, aT, q, z, aU, O, aV int32
	var aW, aX, aY int32
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < P {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if r == 0 {
		goto q
	}
	switch l1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto e
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto f
	case 7:
		goto w
	case 8:
		goto x
	case 9:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	case 13:
		goto C
	case 14:
		goto D
	case 15:
		goto E
	case 16:
		goto F
	case 17:
		goto G
	case 18:
		goto H
	case 19:
		goto I
	case 20:
		goto J
	case 21:
		goto K
	case 22:
		goto L
	case 23:
		goto M
	default:
	}
	switch l1 - 4096 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
d:
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return l0
f:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+116))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+108))
	m.StepsLeft = b - 1
	m.T0[aW].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto a
N:
	N = base.I32_extend8_s(l2)
	aT = m.G0
	q = aT - 16
	m.G0 = q
	z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if z == 0 {
		goto g
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(z)+56)))
	if aU == N&255 {
		goto g
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+56)) = uint8(base.B2i32(N != O))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = O
	m.StepsLeft = b - 1
	Fn10059(m, l0, q+12)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = q + 16
	goto a
R:
	K = base.I32_extend8_s(l2)
	aR = m.G0
	p = aR - 16
	m.G0 = p
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if y == 0 {
		goto h
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(y)+740)))
	if aS == K&255 {
		goto h
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+740)) = uint8(base.B2i32(K != L))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	m.StepsLeft = b - 1
	Fn10059(m, l0, p+12)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = p + 16
	goto a
Q:
	I = base.I32_extend8_s(l2)
	aP = m.G0
	o = aP - 16
	m.G0 = o
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if x == 0 {
		goto i
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+444)))
	if aQ == I&255 {
		goto i
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+444)) = uint8(base.B2i32(I != J))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = J
	m.StepsLeft = b - 1
	Fn10059(m, l0, o+12)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = o + 16
	goto a
L:
	aN = m.G0
	n = aN - 16
	m.G0 = n
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if w == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)+96))
	if l2 == aO {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(w)+96)) = l2
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	m.StepsLeft = b - 1
	Fn10059(m, l0, n+12)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = n + 16
	goto a
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aJ {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if g == 0 {
		goto S
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if aK == 0 {
		goto T
	}
k:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = l2
	m.StepsLeft = b - 1
	Fn10059(m, l0, l3)
	a = m.M
	b = m.StepsLeft
c:
	goto a
P:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+268))
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32, int32))(m, l0, base.I32_extend8_s(l2))
	a = m.M
	b = m.StepsLeft
	goto a
O:
	G = base.I32_extend8_s(l2)
	aF = m.G0
	l = aF - 16
	m.G0 = l
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if v == 0 {
		goto l
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+456)))
	if aG == G&255 {
		goto l
	}
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+456)) = uint8(base.B2i32(G != H))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	m.StepsLeft = b - 1
	Fn10059(m, l0, l+12)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = l + 16
	goto a
J:
	aE = *(*int32)(unsafe.Add(a, uint32(r)+460))
	if l2 == aE {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r)+460)) = l2
	goto a
E:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+260))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+228))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+212))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+140))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	goto a
z:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+256))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	goto a
K:
	as = m.G0
	k = as - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if u == 0 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)+112))
	if l2 == at {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u)+112)) = l2
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	m.StepsLeft = b - 1
	Fn10059(m, l0, k+12)
	a = m.M
	b = m.StepsLeft
m:
	m.G0 = k + 16
	goto a
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+196))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	goto a
G:
	an = m.G0
	j = an - 16
	m.G0 = j
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if f == 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if l2 == ao {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if base.B2i32(E < 0)|base.B2i32(l2 <= E) != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = l2
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	F = ap
V:
	*(*int32)(unsafe.Add(a, uint32(F)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	m.StepsLeft = b - 1
	Fn10059(m, l0, j+12)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = j + 16
	goto a
H:
	ak = m.G0
	i = ak - 16
	m.G0 = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if l2 == al {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if base.B2i32(C < 0)|base.B2i32(C <= l2) != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = l2
	am = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	D = am
X:
	*(*int32)(unsafe.Add(a, uint32(D)+84)) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	m.StepsLeft = b - 1
	Fn10059(m, l0, i+12)
	a = m.M
	b = m.StepsLeft
o:
	m.G0 = i + 16
	goto a
F:
	A = 0
	ag = m.G0
	h = ag - 16
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == A {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if l2 != A {
		goto Y
	}
	d = -1
	if B != d {
		s = d
		t = d
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if ai == -1 {
		goto b
	}
	s = d
	t = d
p:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = s
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(aj)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	m.StepsLeft = b - 1
	Fn10059(m, l0, h+12)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = h + 16
	goto a
x:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+120))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	goto f
w:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+120))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+112))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	goto e
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+112))
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	goto a
t:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+264))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32, int32))(m, l0, base.B2i32(l2 != 0))
	a = m.M
	b = m.StepsLeft
	goto a
s:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+104))
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32, int32))(m, l0, base.B2i32(l2 != 0))
	a = m.M
	b = m.StepsLeft
	goto a
r:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+92))
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32, int32))(m, l0, base.B2i32(l2 != 0))
	a = m.M
	b = m.StepsLeft
	goto a
I:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+96))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32, int32))(m, l0, base.B2i32(l2 != 0))
	a = m.M
	b = m.StepsLeft
	goto a
Y:
	if B != -1 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if ah != -1 {
		goto b
	}
	s = 1
	t = 6
	goto p
W:
	D = e
	goto X
U:
	F = f
	goto V
S:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto c
T:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if l2 == aL {
		goto c
	}
	goto k
	goto k
}
func Fn10780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, T, x, c, as, bq, j, br, U, at, au, av, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, aw, q, bE, k, bF, V, ax, ay int32
	var az, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, t, aA, aB int32
	var n, aC, bS, l, bT, W, aD, aE, aF, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, u, b6, D, d, e, b7, o, X, aG, E, r int32
	var b8, F, b9, ca, A, cb, cc, cd, ce, cf, cg, ch, ci, cj, g, v int32
	var aH, s, G, ck, aI, aJ, aK, aL, aM, H, aN, I, J, cl, aO, K int32
	var cm, aP, Y, aQ, aR, cn, aS, co, aT, h, aU, cp, aV, cq, L, aW int32
	var aX, cr, Z, aa, ab, cs, ac, ad, B, N, aY, ae, af, ag, aZ, ct int32
	var ah, ai, aj, a0, a1, a2, ak, a3, al, a4, i, am, cu, cv, C, a5 int32
	var an, a6, a7, ao, a8, y, a9, cw, ba, p, bb, O, cx, bc, ap, bd int32
	var P, be, bf, cy, cz, bg, Q, cA, bh, aq, bi, R, bj, bk, cB, cC int32
	var ar, cD, w, bl, z, bm, cE, bn, cF, cG, S, cH, bo int32
	var bp, cI, cJ, cK int64
	_, _ = bz, bD
	f = 0
	T = m.G0
	x = T + -64
	m.G0 = x
	m.StepsLeft = b - 1
	Fn8518(m, T+-56, l0, 1, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn8848(m, f, f, 8536756, 2, l2)
	a = m.M
	b = m.StepsLeft
	as = 8536838
	bq = m.G0
	j = bq - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as
	if l2 == f {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < br {
		goto c
	}
	if c == 0 {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(U&-268435456 != 536870912)&base.B2i32(U&-536870912 != 1073741824) == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
c:
	m.G0 = j + 16
	aw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	q = 0
	bE = m.G0
	k = bE - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aw
	if l2 == q {
		t = q
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bF {
		t = q
		goto d
	}
	if c == 0 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(V&-268435456 != 536870912)&base.B2i32(V&-536870912 != 1073741824) == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	t = q
d:
	m.G0 = k + 16
	aA = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(c == aA)|base.B2i32(aB != 2) == aA {
		goto A
	}
	D = aB
	d = t
B:
	if 0 < D {
		p = f
		goto f
	}
	m.StepsLeft = b - 1
	e = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto C
	}
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(e))) = bp
	if d == 0 {
		Z = f
		aa = D
		ab = f
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if b7 <= 0 {
		Z = f
		aa = D
		ab = f
		goto j
	}
	o = f
	X = f
	aG = f
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = T + -60
	r = 0
	b8 = m.G0
	F = b8 - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = r
	if l2 == r {
		g = r
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < b9 {
		g = r
		goto a
	}
	if d == 0 {
		goto E
	}
	if o < 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if ca <= o {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+88))
	switch int32(uint32(A) >> 28) {
	case 0, 6:
		goto F
	case 1, 7, 14:
		goto G
	case 2, 4, 5:
		goto H
	case 3:
		goto I
	case 8, 9:
		goto J
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	g = r
a:
	m.G0 = F + 16
	v = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aH = v + 1
	if aH != 0 {
		goto K
	}
	co = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < co {
		goto b
	}
	m.StepsLeft = b - 1
	aT = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto l
	}
	h = aT
	aU = 25542640
L:
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aV
	if aG == aV {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	cq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = cq + 1
N:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aW {
		goto b
	}
	aX = o + 1
	cr = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if aX < cr {
		o = aX
		X = h
		aG = L
		goto D
	}
	Z = h
	aa = aW
	ab = L
j:
	if l1 == 0 {
		goto O
	}
P:
	p = e
f:
	if d == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bb != 0 {
		goto Q
	}
R:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = 0
	if base.B2i32(ap == bd)|base.B2i32(ap == 25542640) == bd {
		goto S
	}
T:
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	be = 0
	if base.B2i32(P == 25542640)|base.B2i32(P == be)|base.B2i32(P == d+20) == be {
		goto U
	}
V:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bf
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bf
	cy = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(cy != 19700503) != 0 {
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if cz != 19641227 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
g:
	if c == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bg != 0 {
		goto W
	}
X:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = 0
	if base.B2i32(aq == bi)|base.B2i32(aq == 25542640) == bi {
		goto Y
	}
Z:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bj = 0
	if base.B2i32(R == 25542640)|base.B2i32(R == bj)|base.B2i32(R == c+20) == bj {
		goto aa
	}
ab:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bk
	cB = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(cB != 19700503) != 0 {
		goto h
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if cC != 19641227 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
h:
	ar = 0
	if p == ar {
		S = ar
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cD {
		S = ar
		goto i
	}
	m.StepsLeft = b - 1
	w = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto ac
	}
	cI = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(w))) = cI
	cF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p))) = cF
	cJ = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cJ
	cK = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cK
	cG = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = cG
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p
	S = w
i:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if cH == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bo == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
m:
	m.G0 = x - -64
	m.StepsLeft = b
	return S
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
x:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = j + 8
	m.StepsLeft = b - 1
	av = Fn8891(m, at+20, U, j+4, au)
	a = m.M
	b = m.StepsLeft
	if av == -1 {
		goto ad
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	bD = Fn8846(m, at, av, bA, -1, bB, bC, 0, c, l2)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto c
ad:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if bs == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	bt = Fn8856(m, c, au, j+12, l2)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bu {
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(c+12)))
	by = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	bz = Fn8846(m, bt, bv, bw, -1, bx, by, 0, c, l2)
	a = m.M
	b = m.StepsLeft
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	t = q
	goto d
z:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = k + 8
	m.StepsLeft = b - 1
	az = Fn8891(m, ax+20, V, k+4, ay)
	a = m.M
	b = m.StepsLeft
	if az == -1 {
		goto ae
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	bR = Fn8846(m, ax, az, bO, -1, bP, bQ, 0, q, l2)
	a = m.M
	b = m.StepsLeft
	t = bR
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	t = q
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aw
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if bG == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	bH = Fn8856(m, c, ay, k+12, l2)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bI {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	bN = Fn8846(m, bH, bJ, bK, -1, bL, bM, 0, q, l2)
	a = m.M
	b = m.StepsLeft
	t = bN
	goto d
A:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	aC = 8578618
	bS = m.G0
	l = bS - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aC
	if l2 == n {
		u = n
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bT {
		u = n
		goto e
	}
	if c == 0 {
		goto af
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if base.B2i32(W&-268435456 != 536870912)&base.B2i32(W&-536870912 != 1073741824) == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	u = n
e:
	m.G0 = l + 16
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = b6
	d = u
	goto B
af:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	u = n
	goto e
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = l + 8
	m.StepsLeft = b - 1
	aF = Fn8891(m, aD+20, W, l+4, aE)
	a = m.M
	b = m.StepsLeft
	if aF == -1 {
		goto ah
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	b5 = Fn8846(m, aD, aF, b2, -1, b3, b4, 0, n, l2)
	a = m.M
	b = m.StepsLeft
	u = b5
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	u = n
	goto e
ah:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aC
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if bU == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	bV = Fn8856(m, c, aE, l+12, l2)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bW {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b0 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	b1 = Fn8846(m, bV, bX, bY, -1, bZ, b0, 0, n, l2)
	a = m.M
	b = m.StepsLeft
	u = b1
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	p = f
	goto f
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a8 != 0 {
		goto ai
	}
aj:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	p = 0
	goto f
ak:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
l:
	goto ak
E:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	g = r
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	g = r
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	g = r
	goto a
I:
	m.StepsLeft = b - 1
	cj = Fn8843(m, d, A, o, E, l2)
	a = m.M
	b = m.StepsLeft
	g = cj
	goto a
J:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	ch = Fn8894(m, cg+20, A, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ci = Fn8843(m, d, ch, o, E, l2)
	a = m.M
	b = m.StepsLeft
	g = ci
	goto a
H:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	ce = Fn8892(m, cd+20, A, o, F+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cf = Fn8843(m, d, ce, o, E, l2)
	a = m.M
	b = m.StepsLeft
	g = cf
	goto a
F:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	cc = Fn8876(m, cb+20, A, E)
	a = m.M
	b = m.StepsLeft
	g = cc
	goto a
K:
	m.StepsLeft = b - 1
	s = Fn1061(m, aH)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto al
	}
	if v <= 0 {
		goto q
	}
	if v&1 == 0 {
		goto am
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(G) <= 127 {
		goto an
	}
ao:
	aI = 0
ap:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aI)
	aJ = 1
	aK = g + 2
	aL = v - aJ
	aM = s + aJ
aq:
	if v == 1 {
		goto q
	}
	H = aK
	aN = aL + 2
	I = aM
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if uint32(J) <= 127 {
		goto as
	}
at:
	aO = 0
au:
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aO)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(H+2))))
	if uint32(K) <= 127 {
		goto av
	}
aw:
	aP = 0
ax:
	*(*uint8)(unsafe.Add(a, uint32(I+1))) = uint8(aP)
	Y = 2
	aQ = aN - Y
	if Y < aQ {
		H = H + 4
		aN = aQ
		I = I + Y
		goto ar
	}
q:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(s+v))) = uint8(aR)
	cn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aR < cn {
		goto ay
	}
	m.StepsLeft = b - 1
	aS = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		h = aS
		aU = s
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto l
al:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
am:
	aK = g
	aL = v
	aM = s
	goto aq
an:
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>3)&8188)+uint32(_consts[48])))
	if int32(uint32(ck)>>(uint(G)%32))&1 != 0 {
		aI = G
		goto ap
	}
	goto ao
as:
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>3)&8188)+uint32(_consts[48])))
	if int32(uint32(cl)>>(uint(J)%32))&1 != 0 {
		aO = J
		goto au
	}
	goto at
av:
	cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>3)&8188)+uint32(_consts[48])))
	if int32(uint32(cm)>>(uint(K)%32))&1 != 0 {
		aP = K
		goto ax
	}
	goto aw
ay:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	L = 1
	goto N
O:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = Z
	ad = aa
	B = 0
	N = cs
	aY = ab
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[49])))
	m.StepsLeft = b - 1
	af = Fn1018(m, ae)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto az
	}
aA:
	m.StepsLeft = b - 1
	i = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto aB
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = am
	if aY == am {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	cu = *(*int32)(unsafe.Add(a, uint32(l2)))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = cu
	a5 = N
	an = cv + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	if 0 < C {
		ao = C
		goto s
	}
	a6 = B + 1
	if a6 != 18 {
		ac = i
		ad = C
		B = a6
		N = a5
		aY = an
		goto r
	}
	ao = C
s:
	if 0 < ao {
		goto b
	}
	goto P
aE:
	a7 = B + 1
	if a7 != 18 {
		B = a7
		goto r
	}
	ao = ad
	goto s
az:
	ag = N
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	ct = Fn1018(m, aZ)
	a = m.M
	b = m.StepsLeft
	if ct == af {
		goto aG
	}
aH:
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if a4 != 0 {
		ag = a4
		goto aF
	}
	goto aA
aG:
	ah = 0
	if af == ah {
		al = ah
		goto t
	}
	ai = ae
	aj = aZ
	a0 = af
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if a1 == a2 {
		goto aJ
	}
	al = a1 - a2
t:
	if al == 0 {
		goto aE
	}
	goto aH
aJ:
	ak = 1
	a3 = a0 - ak
	if a3 != 0 {
		ai = ai + ak
		aj = aj + ak
		a0 = a3
		goto aI
	}
	al = ah
	goto t
aB:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
aC:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	C = ad
	a5 = i
	an = 1
	goto aD
ai:
	y = a8
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+12)))
	if cw == 0 {
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if ba == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, ba)
	a = m.M
	b = m.StepsLeft
u:
	if y != 25542640 {
		goto aL
	}
aM:
	if a9 != 0 {
		y = a9
		goto aK
	}
	goto aj
aL:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto aM
Q:
	O = bb
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(O)+64))
	*(*int32)(unsafe.Add(a, uint32(O)+64)) = cx - 1
	bc = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if bc != 0 {
		O = bc
		goto aN
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	Q = bg
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Q)+64))
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = cA - 1
	bh = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if bh != 0 {
		Q = bh
		goto aO
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	bl = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bl != 0 {
		goto aP
	}
aQ:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	S = 0
	goto i
aP:
	z = bl
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(z)+12)))
	if cE == 0 {
		goto v
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if bn == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, bn)
	a = m.M
	b = m.StepsLeft
v:
	if z != 25542640 {
		goto aS
	}
aT:
	if bm != 0 {
		z = bm
		goto aR
	}
	goto aQ
aS:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto aT
}
func Fn10829(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var aj, ak, c, d, al, am, an, ao, g, B, r, F, ap, aq, ar, G int64
	var H, a1, a2, I, as, h, s, at, au, J, K, a3, a4, L, av, N int64
	var aw, i, j, ax, O, P, ay, Q, R, a5, a6, a7, a8, C, k, az int64
	var S, aA, T, D, U, l, n, aB, aC, V, W, a9, ba, aD, X, Y int64
	var e, f, aE, Z, aa, aF, ab, ac, bb, bc, bd, be, ad, ae, aG, t int64
	var af, aH, aI, ag, ah int64
	var bf, b, aJ, aK, aL, aM, u, aN, aO, aP, aQ, aR, v, o, aS, aT int32
	var w, ai, p, aU, aV, x, aW, aX, q, E, y, aY, z, A, aZ, a0 int32
	aj = 0
	bf = m.G0
	b = bf - 112
	m.G0 = b
	ak = 9223372036854775807
	c = l4 & ak
	d = l2 & ak
	if d == aj {
		goto o
	}
	aJ = base.B2i32(uint64(d-9223090561878065152) < 9223653511831486464)
p:
	if aJ == 0 {
		goto q
	}
r:
	an = 9223090561878065152
	if d == an {
		goto s
	}
	aL = base.B2i32(uint64(an) < uint64(d))
t:
	if aL == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d | 140737488355328
a:
	m.G0 = b + 112
	return
c:
	if c == d {
		goto v
	}
	u = base.B2i32(uint64(d) < uint64(c))
w:
	if u != 0 {
		goto x
	}
	g = l1
y:
	if u != 0 {
		goto z
	}
	B = l2
A:
	r = B & 281474976710655
	if u != 0 {
		goto B
	}
	F = l4
C:
	ap = 48
	aN = 32767
	aO = base.I32_wrap_i64(int64(uint64(F)>>(uint(ap)%64))) & aN
	aP = base.I32_wrap_i64(int64(uint64(B)>>(uint(ap)%64))) & aN
	if aP == 0 {
		goto D
	}
	I = g
	as = r
	o = aP
E:
	if u != 0 {
		goto F
	}
	h = l3
G:
	s = F & 281474976710655
	if aO != 0 {
		goto H
	}
	aS = b + 80
	if s != 0 {
		goto I
	}
	at = base.I64_clz(h) - -64
J:
	aT = base.I32_wrap_i64(at)
	w = (aT + 113) & 127
	if w&64 == 0 {
		goto K
	}
	J = 0
	K = h << (uint(base.I64_extend_i32_u(w)) % 64)
d:
	*(*int64)(unsafe.Add(a, uint32(aS))) = J
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = K
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	L = a3
	ai = 16 - aT
	av = a4
L:
	N = 3
	aw = 61
	i = av<<(uint(N)%64) | int64(uint64(L)>>(uint(aw)%64)) | 2251799813685248
	j = L << (uint(N) % 64)
	if o == ai {
		C = i
		k = j
		goto e
	}
	p = o - ai
	if 128 <= uint32(p) {
		goto M
	}
	aU = b - -64
	aV = 0
	x = (aV - p) & 127
	if x&64 == aV {
		goto N
	}
	O = 0
	P = j << (uint(base.I64_extend_i32_u(x)) % 64)
f:
	*(*int64)(unsafe.Add(a, uint32(aU))) = O
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = P
	aW = b + 48
	if p&64 == 0 {
		goto O
	}
	Q = int64(uint64(i) >> (uint(base.I64_extend_i32_u(p)) % 64))
	R = 0
g:
	*(*int64)(unsafe.Add(a, uint32(aW))) = Q
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = R
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	C = a5
	k = a6 | base.I64_extend_i32_u(base.B2i32(a7|a8 != 0))
e:
	az = as<<(uint(N)%64) | int64(uint64(I)>>(uint(aw)%64)) | 2251799813685248
	S = I << 3
	aA = B & int64(-9223372036854775807-1)
	if 0 <= l2^l4 {
		goto P
	}
	l = S - k
	n = az - C - base.I64_extend_i32_u(base.B2i32(uint64(S) < uint64(k)))
	if base.B2i32(l|n == 0) == 0 {
		goto Q
	}
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto a
o:
	aJ = base.B2i32(l1 == aj)
	goto p
q:
	al = c - 9223090561878065152
	am = -9223090561878065152
	if al == am {
		goto R
	}
	aK = base.B2i32(uint64(al) < uint64(am))
S:
	if aK == 0 {
		goto c
	}
	goto r
R:
	aK = base.B2i32(l3 == 0)
	goto S
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l2
	goto a
T:
	*(*int64)(unsafe.Add(a, uint32(l0))) = l3
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c | 140737488355328
	goto a
s:
	aL = base.B2i32(l1 != 0)
	goto t
u:
	ao = 9223090561878065152
	if c == ao {
		goto U
	}
	aM = base.B2i32(uint64(ao) < uint64(c))
V:
	if aM != 0 {
		goto T
	}
	if base.B2i32(l1|(d^9223090561878065152) == 0) == 0 {
		goto W
	}
	if base.B2i32(l1^l3|(l2^l4^int64(-9223372036854775807-1)) == 0) == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 9223231299366420480
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
U:
	aM = base.B2i32(l3 != 0)
	goto V
W:
	if base.B2i32(l3|(c^9223090561878065152) == 0) == 0 {
		goto X
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = l3
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l4
	goto a
Z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = l1 & l3
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l2 & l4
	goto a
X:
	if base.B2i32(l1|d == 0) == 0 {
		goto aa
	}
	if l3|c == 0 {
		goto Z
	}
	goto Y
aa:
	if base.B2i32(l3|c == 0) == 0 {
		goto c
	}
	goto h
v:
	u = base.B2i32(uint64(l1) < uint64(l3))
	goto w
x:
	g = l3
	goto y
z:
	B = l4
	goto A
B:
	F = l2
	goto C
D:
	aQ = b + 96
	if r != 0 {
		goto ab
	}
	aq = base.I64_clz(g) - -64
ac:
	aR = base.I32_wrap_i64(aq)
	v = (aR + 113) & 127
	if v&64 == 0 {
		goto ad
	}
	G = 0
	H = g << (uint(base.I64_extend_i32_u(v)) % 64)
i:
	*(*int64)(unsafe.Add(a, uint32(aQ))) = G
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = H
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	I = a2
	as = a1
	o = 16 - aR
	goto E
ab:
	aq = base.I64_clz(r)
	goto ac
ad:
	if v == 0 {
		G = g
		H = r
		goto i
	}
	ar = base.I64_extend_i32_u(v)
	G = g << (uint(ar) % 64)
	H = r<<(uint(ar)%64) | int64(uint64(g)>>(uint(base.I64_extend_i32_u(0-v))%64))
	goto i
F:
	h = l1
	goto G
H:
	L = h
	ai = aO
	av = s
	goto L
I:
	at = base.I64_clz(s)
	goto J
K:
	if w == 0 {
		J = h
		K = s
		goto d
	}
	au = base.I64_extend_i32_u(w)
	J = h << (uint(au) % 64)
	K = s<<(uint(au)%64) | int64(uint64(h)>>(uint(base.I64_extend_i32_u(0-w))%64))
	goto d
M:
	C = 0
	k = 1
	goto e
N:
	if x == 0 {
		O = j
		P = i
		goto f
	}
	ax = base.I64_extend_i32_u(x)
	O = j << (uint(ax) % 64)
	P = i<<(uint(ax)%64) | int64(uint64(j)>>(uint(base.I64_extend_i32_u(0-x))%64))
	goto f
O:
	if p == 0 {
		Q = j
		R = i
		goto g
	}
	ay = base.I64_extend_i32_u(p)
	Q = i<<(uint(base.I64_extend_i32_u(0-p))%64) | int64(uint64(j)>>(uint(ay)%64))
	R = int64(uint64(i) >> (uint(ay) % 64))
	goto g
j:
	if y <= 0 {
		goto ae
	}
	ad = e
	ae = f
	aZ = y
af:
	aG = 3
	t = ae<<61 | int64(uint64(ad)>>(uint(aG)%64))
	af = int64(uint64(ae)>>(uint(aG)%64))&281474976710655 | base.I64_extend_i32_u(aZ)<<48 | aA
	a0 = base.I32_wrap_i64(ad) & 7
	if uint32(a0) <= 4 {
		goto ag
	}
	aH = t + 1
	ag = aH
	ah = af + base.I64_extend_i32_u(base.B2i32(aH == 0))
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	goto a
b:
	if E <= 32766 {
		e = X
		f = Y
		y = E
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA | 9223090561878065152
	goto a
P:
	T = k + S
	D = base.I64_extend_i32_u(base.B2i32(uint64(T) < uint64(k))) + (C + az)
	if D&4503599627370496 == 0 {
		X = T
		Y = D
		E = o
		goto b
	}
	U = 1
	X = k&U | (D<<63 | int64(uint64(T)>>(uint(U)%64)))
	Y = int64(uint64(D) >> (uint(U) % 64))
	E = o + 1
	goto b
Q:
	if 2251799813685248 <= uint64(n) {
		X = l
		Y = n
		E = o
		goto b
	}
	aX = b + 32
	if n != 0 {
		goto ah
	}
	aB = base.I64_clz(l) - -64
ai:
	q = base.I32_wrap_i64(aB) - 12
	if q&64 == 0 {
		goto aj
	}
	V = 0
	W = l << (uint(base.I64_extend_i32_u(q)) % 64)
l:
	*(*int64)(unsafe.Add(a, uint32(aX))) = V
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = W
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+32))
	e = ba
	f = a9
	y = o - q
	goto j
ah:
	aB = base.I64_clz(n)
	goto ai
aj:
	if q == 0 {
		V = l
		W = n
		goto l
	}
	aC = base.I64_extend_i32_u(q)
	V = l << (uint(aC) % 64)
	W = n<<(uint(aC)%64) | int64(uint64(l)>>(uint(base.I64_extend_i32_u(0-q))%64))
	goto l
ae:
	aY = b + 16
	z = (y - 1) & 127
	if z&64 == 0 {
		goto ak
	}
	Z = 0
	aa = e << (uint(base.I64_extend_i32_u(z)) % 64)
m:
	*(*int64)(unsafe.Add(a, uint32(aY))) = Z
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = aa
	A = (1 - y) & 127
	if A&64 == 0 {
		goto al
	}
	ab = int64(uint64(f) >> (uint(base.I64_extend_i32_u(A)) % 64))
	ac = 0
n:
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	bb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(b)))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	be = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ad = bc | base.I64_extend_i32_u(base.B2i32(bd|be != 0))
	ae = bb
	aZ = 0
	goto af
ak:
	if z == 0 {
		Z = e
		aa = f
		goto m
	}
	aE = base.I64_extend_i32_u(z)
	Z = e << (uint(aE) % 64)
	aa = f<<(uint(aE)%64) | int64(uint64(e)>>(uint(base.I64_extend_i32_u(0-z))%64))
	goto m
al:
	if A == 0 {
		ab = e
		ac = f
		goto n
	}
	aF = base.I64_extend_i32_u(A)
	ab = f<<(uint(base.I64_extend_i32_u(0-A))%64) | int64(uint64(e)>>(uint(aF)%64))
	ac = int64(uint64(f) >> (uint(aF) % 64))
	goto n
am:
	aI = t + t&1
	ag = aI
	ah = af + base.I64_extend_i32_u(base.B2i32(uint64(aI) < uint64(t)))
	goto k
ag:
	if a0 == 4 {
		goto am
	}
	ag = t
	ah = af
	goto k
}
func Fn10830(m *base.Module, l0 float64, l1 float64) float64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, d, ae, H, Q, af, x, ag, ah, aW, y, ai, aj, aX, z, ak int32
	var aY, j, al, am, u, an, A, ao, k, ap, aq, B, ar, as, C, at int32
	var au, l, av, aw, D, ax, R int32
	var S, ay, I, az, n, aZ, a0, J, K, a1, a2, T, aA, o, a3, a4 int64
	var L, N, a5, a6, a7, a8, e, U, q, aB, v, aC, V, W, aD, X int64
	var Y, a9, aE, O, ba, bb, aF, Z, aG, aH, p, aa, ab int64
	var aI, r, f, ac, g, aJ, aK, bc, bd, aL, aM, aN, E, be, bf, aO float64
	var P, bg, bh, aP, bi, t, aQ, s, h, ad, i, aR, aS, bj, bk, aT float64
	var aU, aV, F, w, bl, bm, b float64
	G = m.G0
	d = G + -64
	m.G0 = d
	S = base.I64_reinterpret_f64(l1)
	ay = int64(uint64(S) >> 32)
	ae = base.I32_wrap_i64(ay)
	H = ae & 2147483647
	Q = base.I32_wrap_i64(S)
	if uint32(H|base.B2i32(Q != 0)) <= 2146435072 {
		goto l
	}
m:
	ah = G + -16
	aW = m.G0
	y = aW - 16
	m.G0 = y
	az = base.I64_reinterpret_f64(l1)
	n = az & 9223372036854775807
	if 9214364837600034816 <= uint64(n-4503599627370496) {
		goto n
	}
	J = n << 60
	K = int64(uint64(n)>>4) + 4323455642275676160
g:
	*(*int64)(unsafe.Add(a, uint32(ah))) = J
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = K | az&int64(-9223372036854775807-1)
	m.G0 = y + 16
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+48))
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+56))
	T = 0
	m.StepsLeft = c - 1
	Fn10829(m, G+-32, a1, a2, T, T)
	a = m.M
	c = m.StepsLeft
	aj = G + -48
	aX = m.G0
	z = aX - 16
	m.G0 = z
	aA = base.I64_reinterpret_f64(base.F64_add(l0, float64(0)))
	o = aA & 9223372036854775807
	if 9214364837600034816 <= uint64(o-4503599627370496) {
		goto o
	}
	L = o << 60
	N = int64(uint64(o)>>4) + 4323455642275676160
h:
	*(*int64)(unsafe.Add(a, uint32(aj))) = L
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = N | aA&int64(-9223372036854775807-1)
	m.G0 = z + 16
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = c - 1
	Fn10829(m, d, a5, a6, a7, a8)
	a = m.M
	c = m.StepsLeft
	e = *(*int64)(unsafe.Add(a, uint32(d)))
	U = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aY = m.G0
	j = aY - 32
	m.G0 = j
	q = U & 9223372036854775807
	if uint64(q-4899634919602388992) <= uint64(q-4323737117252386816) {
		goto p
	}
	Z = q<<4 | int64(uint64(e)>>60)
	aG = e & 1152921504606846975
	if 576460752303423488 < uint64(aG) {
		goto q
	}
	aH = Z - -4611686018427387904
	if aG != 576460752303423488 {
		p = aH
		goto b
	}
	p = aH + Z&1
b:
	m.G0 = j + 32
	b = base.F64_reinterpret_i64(p | U&int64(-9223372036854775807-1))
a:
	m.G0 = d - -64
	m.StepsLeft = c
	return b
r:
	if base.B2i32(ay != 1072693248)|Q == 0 {
		goto s
	}
	as = int32(uint32(af) >> 31)
	C = as | int32(uint32(ae)>>30)&2
	if x|ag == 0 {
		goto t
	}
	if H|Q == 0 {
		goto u
	}
	if H == 2146435072 {
		goto v
	}
	if x == 2146435072 {
		goto w
	}
	at = (x - H) >> 20
	if 61 <= at {
		goto x
	}
	if base.B2i32(-60 <= at)|base.B2i32(0 <= S) == 0 {
		R = C
		w = float64(0)
		goto i
	}
	t = base.F64_abs(base.F64_div(l0, l1))
	ab = base.I64_reinterpret_f64(t)
	au = base.I32_wrap_i64(int64(uint64(ab) >> 32))
	l = au & 2147483647
	if 1141899264 <= uint32(l) {
		goto y
	}
	if uint32(l) <= 1071382527 {
		goto z
	}
	s = base.F64_abs(t)
	if uint32(l) <= 1072889855 {
		goto A
	}
	if uint32(l) <= 1073971199 {
		goto B
	}
	h = base.F64_div(float64(-1), s)
	D = 3
c:
	ad = base.F64_mul(h, h)
	i = base.F64_mul(ad, ad)
	aR = base.F64_mul(i, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	aS = base.F64_mul(ad, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(l) <= 1071382527 {
		goto C
	}
	ax = D << 3
	bj = *(*float64)(unsafe.Add(a, uint32(ax)+uint32(_consts[51])))
	bk = *(*float64)(unsafe.Add(a, uint32(ax)+uint32(_consts[52])))
	aT = base.F64_sub(bj, base.F64_sub(base.F64_sub(base.F64_mul(h, base.F64_add(aR, aS)), bk), h))
	if ab < 0 {
		goto D
	}
	aU = aT
E:
	aV = aU
F:
	F = aV
d:
	R = C
	w = F
i:
	switch R {
	case 0:
		b = w
		goto a
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
	bm = *(*float64)(unsafe.Add(a, _consts[53]))
	b = base.F64_add(base.F64_sub(w, bm), float64(-3.141592653589793))
	goto a
l:
	I = base.I64_reinterpret_f64(l0)
	af = base.I32_wrap_i64(int64(uint64(I) >> 32))
	x = af & 2147483647
	ag = base.I32_wrap_i64(I)
	if uint32(x|base.B2i32(ag != 0)) < 2146435073 {
		goto r
	}
	goto m
n:
	if uint64(n) <= 9218868437227405311 {
		goto I
	}
	J = n << 60
	K = int64(uint64(n)>>4) | 9223090561878065152
	goto g
J:
	ai = base.I32_wrap_i64(base.I64_clz(n))
	m.StepsLeft = c - 1
	Fn579(m, y, n, 0, ai+49)
	a = m.M
	c = m.StepsLeft
	aZ = *(*int64)(unsafe.Add(a, uint32(y)))
	a0 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	J = aZ
	K = a0 ^ 281474976710656 | base.I64_extend_i32_u(15372-ai)<<48
	goto g
I:
	if base.B2i32(n == 0) == 0 {
		goto J
	}
	J = 0
	K = 0
	goto g
o:
	if uint64(o) <= 9218868437227405311 {
		goto K
	}
	L = o << 60
	N = int64(uint64(o)>>4) | 9223090561878065152
	goto h
L:
	ak = base.I32_wrap_i64(base.I64_clz(o))
	m.StepsLeft = c - 1
	Fn579(m, z, o, 0, ak+49)
	a = m.M
	c = m.StepsLeft
	a3 = *(*int64)(unsafe.Add(a, uint32(z)))
	a4 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	L = a3
	N = a4 ^ 281474976710656 | base.I64_extend_i32_u(15372-ak)<<48
	goto h
K:
	if base.B2i32(o == 0) == 0 {
		goto L
	}
	L = T
	N = 0
	goto h
q:
	p = Z + 4611686018427387905
	goto b
M:
	p = O + 1
	goto b
p:
	aB = 9223090561878065152
	if q == aB {
		goto N
	}
	al = base.B2i32(uint64(aB) < uint64(q))
O:
	if al == 0 {
		goto P
	}
	p = (q<<4|int64(uint64(e)>>60))&2251799813685247 | 9221120237041090560
	goto b
Q:
	am = base.I32_wrap_i64(int64(uint64(q) >> 48))
	u = 15361 - am
	if 112 < uint32(u) {
		goto R
	}
	an = j + 16
	v = U&281474976710655 | 281474976710656
	A = (am - 1) & 127
	if A&64 == 0 {
		goto S
	}
	V = 0
	W = e << (uint(base.I64_extend_i32_u(A)) % 64)
j:
	*(*int64)(unsafe.Add(a, uint32(an))) = V
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = W
	if u&64 == 0 {
		goto T
	}
	X = int64(uint64(v) >> (uint(base.I64_extend_i32_u(u)) % 64))
	Y = 0
k:
	*(*int64)(unsafe.Add(a, uint32(j))) = X
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = Y
	a9 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(j)))
	O = a9<<4 | int64(uint64(aE)>>60)
	ba = *(*int64)(unsafe.Add(a, uint32(j)+16))
	bb = *(*int64)(unsafe.Add(a, uint32(j)+24))
	aF = base.I64_extend_i32_u(base.B2i32(ba|bb != 0)) | aE&1152921504606846975
	if 576460752303423488 < uint64(aF) {
		goto M
	}
	if aF != 576460752303423488 {
		p = O
		goto b
	}
	p = O&1 + O
	goto b
N:
	al = base.B2i32(e != 0)
	goto O
P:
	if uint64(q) <= 4899634919602388991 {
		goto Q
	}
	p = 9218868437227405312
	goto b
R:
	p = 0
	goto b
S:
	if A == 0 {
		V = e
		W = v
		goto j
	}
	aC = base.I64_extend_i32_u(A)
	V = e << (uint(aC) % 64)
	W = v<<(uint(aC)%64) | int64(uint64(e)>>(uint(base.I64_extend_i32_u(0-A))%64))
	goto j
T:
	if u == 0 {
		X = e
		Y = v
		goto k
	}
	aD = base.I64_extend_i32_u(u)
	X = v<<(uint(base.I64_extend_i32_u(0-u))%64) | int64(uint64(e)>>(uint(aD)%64))
	Y = int64(uint64(v) >> (uint(aD) % 64))
	goto k
s:
	aa = base.I64_reinterpret_f64(l0)
	ao = base.I32_wrap_i64(int64(uint64(aa) >> 32))
	k = ao & 2147483647
	if 1141899264 <= uint32(k) {
		goto U
	}
	if uint32(k) <= 1071382527 {
		goto V
	}
	r = base.F64_abs(l0)
	if uint32(k) <= 1072889855 {
		goto W
	}
	if uint32(k) <= 1073971199 {
		goto X
	}
	f = base.F64_div(float64(-1), r)
	B = 3
e:
	ac = base.F64_mul(f, f)
	g = base.F64_mul(ac, ac)
	aJ = base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	aK = base.F64_mul(ac, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(k) <= 1071382527 {
		goto Y
	}
	ar = B << 3
	bc = *(*float64)(unsafe.Add(a, uint32(ar)+uint32(_consts[51])))
	bd = *(*float64)(unsafe.Add(a, uint32(ar)+uint32(_consts[52])))
	aL = base.F64_sub(bc, base.F64_sub(base.F64_sub(base.F64_mul(f, base.F64_add(aJ, aK)), bd), f))
	if aa < 0 {
		goto Z
	}
	aM = aL
aa:
	aN = aM
ab:
	E = aN
f:
	b = E
	goto a
U:
	ap = 0
	aq = 2146435072
	if (base.B2i32(base.I32_wrap_i64(aa) == ap)|base.B2i32(k != aq))&base.B2i32(uint32(k) <= uint32(aq)) == ap {
		goto ac
	}
	aI = *(*float64)(unsafe.Add(a, _consts[50]))
	if 0 < ao {
		goto ad
	}
	E = base.F64_sub(float64(-1.5707963267948966), aI)
	goto f
ac:
	E = base.F64_add(l0, l0)
	goto f
ad:
	E = base.F64_add(aI, float64(1.5707963267948966))
	goto f
V:
	if base.B2i32(base.F64_gt(base.F64_add(l0, float64(1e+300)), float64(1)) == 0)|base.B2i32(1044381696 <= uint32(k)) != 0 {
		f = l0
		B = -1
		goto e
	}
	aN = l0
	goto ab
W:
	if !(uint32(k) <= 1072037887) {
		f = base.F64_div(base.F64_add(r, float64(-1)), base.F64_add(r, float64(1)))
		B = 1
		goto e
	}
	f = base.F64_div(base.F64_add(base.F64_add(r, r), float64(-1)), base.F64_add(r, float64(2)))
	B = 0
	goto e
X:
	f = base.F64_div(base.F64_add(r, float64(-1.5)), base.F64_add(base.F64_mul(r, float64(1.5)), float64(1)))
	B = 2
	goto e
Y:
	E = base.F64_sub(f, base.F64_mul(f, base.F64_add(aJ, aK)))
	goto f
Z:
	aM = base.F64_neg(aL)
	goto aa
t:
	switch C - 2 {
	case 0:
		goto ae
	case 1:
	default:
		b = l0
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, _consts[54]))
	b = base.F64_sub(float64(-3.141592653589793), bf)
	goto a
ae:
	be = *(*float64)(unsafe.Add(a, _consts[54]))
	b = base.F64_add(be, float64(3.141592653589793))
	goto a
u:
	aO = *(*float64)(unsafe.Add(a, _consts[54]))
	if !(I < 0) {
		b = base.F64_add(aO, float64(1.5707963267948966))
		goto a
	}
	b = base.F64_sub(float64(-1.5707963267948966), aO)
	goto a
v:
	if x == 2146435072 {
		goto af
	}
	switch C - 1 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
		b = float64(0)
		goto a
	}
af:
	P = *(*float64)(unsafe.Add(a, _consts[54]))
	switch C - 1 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
	}
	b = base.F64_add(P, float64(0.7853981633974483))
	goto a
al:
	b = base.F64_sub(float64(-2.356194490192345), P)
	goto a
ak:
	b = base.F64_add(P, float64(2.356194490192345))
	goto a
aj:
	b = base.F64_sub(float64(-0.7853981633974483), P)
	goto a
ai:
	bh = *(*float64)(unsafe.Add(a, _consts[54]))
	b = base.F64_sub(float64(-3.141592653589793), bh)
	goto a
ah:
	bg = *(*float64)(unsafe.Add(a, _consts[54]))
	b = base.F64_add(bg, float64(3.141592653589793))
	goto a
ag:
	b = math.Float64frombits(uint64(0x8000000000000000))
	goto a
w:
	aP = *(*float64)(unsafe.Add(a, _consts[54]))
	if !(I < 0) {
		b = base.F64_add(aP, float64(1.5707963267948966))
		goto a
	}
	b = base.F64_sub(float64(-1.5707963267948966), aP)
	goto a
x:
	bi = *(*float64)(unsafe.Add(a, _consts[53]))
	R = as
	w = base.F64_add(base.F64_mul(bi, float64(0.5)), float64(1.5707963267948966))
	goto i
y:
	av = 0
	aw = 2146435072
	if (base.B2i32(base.I32_wrap_i64(ab) == av)|base.B2i32(l != aw))&base.B2i32(uint32(l) <= uint32(aw)) == av {
		goto am
	}
	aQ = *(*float64)(unsafe.Add(a, _consts[50]))
	if 0 < au {
		goto an
	}
	F = base.F64_sub(float64(-1.5707963267948966), aQ)
	goto d
am:
	F = base.F64_add(t, t)
	goto d
an:
	F = base.F64_add(aQ, float64(1.5707963267948966))
	goto d
z:
	if base.B2i32(base.F64_gt(base.F64_add(t, float64(1e+300)), float64(1)) == 0)|base.B2i32(1044381696 <= uint32(l)) != 0 {
		h = t
		D = -1
		goto c
	}
	aV = t
	goto F
A:
	if !(uint32(l) <= 1072037887) {
		h = base.F64_div(base.F64_add(s, float64(-1)), base.F64_add(s, float64(1)))
		D = 1
		goto c
	}
	h = base.F64_div(base.F64_add(base.F64_add(s, s), float64(-1)), base.F64_add(s, float64(2)))
	D = 0
	goto c
B:
	h = base.F64_div(base.F64_add(s, float64(-1.5)), base.F64_add(base.F64_mul(s, float64(1.5)), float64(1)))
	D = 2
	goto c
C:
	F = base.F64_sub(h, base.F64_mul(h, base.F64_add(aR, aS)))
	goto d
D:
	aU = base.F64_neg(aT)
	goto E
H:
	bl = *(*float64)(unsafe.Add(a, _consts[53]))
	b = base.F64_add(base.F64_sub(bl, w), float64(3.141592653589793))
	goto a
G:
	b = base.F64_neg(w)
	goto a
}
