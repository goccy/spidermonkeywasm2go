//go:build !arm64 && !amd64

package p81

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p80"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn244(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bR, c, aA, aB, bS, s, bT, bU, e, t, aC, u, aD, v, aE, w int32
	var A, F, G, k, aF, H, aG, aH, aI, q, aJ, I, bV, aK, bW, aL int32
	var aM, aN, bX, bY, bZ, aO, aP, x, V, aQ, aR, J, aS, b0, b1, aT int32
	var aU, aV, aW, K, aX, b2, b3, aY, L, B, C, W, X, Y, Z, aZ int32
	var N, a0, aa, a1, a2, ab, a3, a4, a5, a6, b4, b5, a7, D, b6, ac int32
	var a8, b7, ad, b8, a9, ba, b9, ca, ae, bb, h, O, cb, af, bc, ag int32
	var bd, P, ah, ai, be, d, bf, E, y, bg, aj, bh, ak, bi, al, am int32
	var cc, cd, ce, an, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, l, n, Q, R, S, ao, ap, aq, ar, as, at, au, cf int32
	var f, z, by, bz, bA, av, aw, bB, bC, bD, bE, bF, bG, bH, bI, o int32
	var p, cg, g, bJ, bK, bL, ax, ch, i int32
	var ci, cj, ck, bM, T, bN, cl, cm, r, j, cn, co, cp, ay, cq, bO int64
	var bP, U, cr, cs, ct, bQ, cu, cv, az int64
	bR = m.G0
	c = bR - 480
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	if aB != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 25338848)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(c)+260)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = ax
	ch = m.G0
	i = ch - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(i))) = 21517992
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 21518028
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c + 256
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(i+8) | 158913789952
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(i) | 163208757248
	m.StepsLeft = b - 1
	Fn197(m, 8389312, i+16, 21518044)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if B == 0 {
		goto i
	}
	bb = B + 9
	if bb == 0 {
		goto i
	}
	base.MemoryFill(m, C, int32(255), bb)
i:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = ae
	base.MemoryCopy(m, c+48, c+272, int32(204))
	h = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(h) < 2 {
		goto j
	}
	O = c + 52
	if 21 <= uint32(h) {
		goto s
	}
	be = 11
	d = c + 63
	bf = h*be - be
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	y = d - 11
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bg != E {
		al = E
		am = bg
		goto k
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d-10))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aj != bh {
		al = bh
		am = aj
		goto k
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d-9))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ak == bi {
		goto u
	}
	al = bi
	am = ak
k:
	if uint32(al) <= uint32(am) {
		goto g
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	Q = ce
	R = cd
	S = cc
v:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	cu = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cu
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+7))
	*(*int32)(unsafe.Add(a, uint32(d)+7)) = cf
	if O == y {
		goto w
	}
	f = y
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = f - 11
	by = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if E != by {
		av = E
		aw = by
		goto l
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f-10))))
	if bz != Q&255 {
		av = Q
		aw = bz
		goto l
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f-9))))
	if R == bA {
		goto y
	}
	av = R
	aw = bA
l:
	if uint32(aw) < uint32(av&255) {
		goto m
	}
	g = f
d:
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(E)
g:
	bJ = 11
	bK = bf - bJ
	if bK != 0 {
		d = d + bJ
		bf = bK
		goto t
	}
j:
	base.MemoryCopy(m, c+272, c+48, int32(204))
	if B == 0 {
		goto n
	}
	bL = (B*11 + 18) & -8
	if B+bL == -9 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, C-bL)
	a = m.M
	b = m.StepsLeft
n:
	base.MemoryCopy(m, aB, c+272, int32(204))
	m.G0 = c + 480
	m.StepsLeft = b
	return
r:
	bS = m.G1
	s = bS + 16
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if bT == 1 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn192(m, c+272)
	a = m.M
	b = m.StepsLeft
	ck = *(*int64)(unsafe.Add(a, uint32(c)+272))
	bM = *(*int64)(unsafe.Add(a, uint32(c)+280))
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(bU)
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bM
	T = ck
	bN = bM
A:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(s))) = T + 1
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bN
	cl = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cm
	e = c + 272
	m.StepsLeft = b - 1
	t = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	Fn193(m, 4, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ci = *(*int64)(unsafe.Add(a, uint32(s)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(s)))
	T = cj
	bN = ci
	goto A
D:
	r = T
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn246(m, c+48, c+272)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aF != 2 {
		goto E
	}
	x = c + 272
	V = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if V == -2147483647 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn250(m, c+320)
	a = m.M
	b = m.StepsLeft
	if V == -2147483648 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if aR != 0 {
		goto F
	}
G:
	if V == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
h:
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if aU == -2147483648 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aW != 0 {
		goto H
	}
I:
	if aU == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, aV)
	a = m.M
	b = m.StepsLeft
o:
	L = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cn = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cn
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	co = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = L
	if W == L {
		ae = L
		goto f
	}
	X = C
	Y = C + 8
	Z = L
	aZ = W
	N = 4
	ay = (cp ^ -1) & -9187201950435737472
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay == 0 {
		goto K
	}
	ab = X
	a3 = Y
	U = ay
L:
	a4 = ab + int32(uint32(base.I32_wrap_i64(base.I64_ctz(U)))>>3)*-11
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4-11))))
	if a5 == 128 {
		ae = Z
		goto f
	}
	a6 = a4 - 10
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+8)))
	cr = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = cr
	*(*uint16)(unsafe.Add(a, uint32(c)+264)) = uint16(b4)
	if N == 202 {
		goto M
	}
	ad = c + 272 + N
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(a5)
	ct = *(*int64)(unsafe.Add(a, uint32(c)+256))
	*(*int64)(unsafe.Add(a, uint32(ad)+1)) = ct
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+264)))
	*(*uint16)(unsafe.Add(a, uint32(ad)+9)) = uint16(b8)
	a9 = 1
	ba = aZ - a9
	if ba != 0 {
		X = ab
		Y = a3
		Z = Z + a9
		aZ = ba
		N = N + 11
		ay = (U - 1) & U
		goto J
	}
	ae = W
	goto f
B:
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 717
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 21664052
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(t))) = 4294967296
	m.StepsLeft = b - 1
	u = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if u == aC {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 807
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 21664808
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967296
	m.StepsLeft = b - 1
	v = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if v == aD {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 316
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 22679236
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(v))) = 4294967296
	m.StepsLeft = b - 1
	w = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if w != aE {
		*(*int64)(unsafe.Add(a, uint32(w)+16)) = 19
		*(*int32)(unsafe.Add(a, uint32(w)+12)) = 22688180
		A = 0
		*(*int32)(unsafe.Add(a, uint32(w)+8)) = A
		*(*int64)(unsafe.Add(a, uint32(w))) = 4294967296
		F = 39
		*(*int32)(unsafe.Add(a, uint32(e)+92)) = F
		G = 40
		*(*int32)(unsafe.Add(a, uint32(e)+88)) = G
		*(*uint8)(unsafe.Add(a, uint32(e)+84)) = uint8(A)
		k = 1
		*(*int32)(unsafe.Add(a, uint32(e)+80)) = k
		*(*int32)(unsafe.Add(a, uint32(e)+76)) = u
		*(*int32)(unsafe.Add(a, uint32(e)+72)) = k
		*(*int32)(unsafe.Add(a, uint32(e)+68)) = F
		*(*int32)(unsafe.Add(a, uint32(e)+64)) = G
		*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(A)
		*(*int32)(unsafe.Add(a, uint32(e)+56)) = k
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = t
		*(*int32)(unsafe.Add(a, uint32(e)+48)) = k
		*(*int32)(unsafe.Add(a, uint32(e)+44)) = F
		*(*int32)(unsafe.Add(a, uint32(e)+40)) = G
		*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(A)
		*(*int32)(unsafe.Add(a, uint32(e)+32)) = k
		*(*int32)(unsafe.Add(a, uint32(e)+28)) = v
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
		*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(A)
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
		*(*int32)(unsafe.Add(a, uint32(e))) = k
		goto D
	}
p:
	goto C
N:
	if bW != 1768841544 {
		r = j
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+51)) = j
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(b9)
	ca = int32(*(*uint16)(unsafe.Add(a, _consts[3])))
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(ca)
	m.StepsLeft = b - 1
	Fn247(m, c+8, c+48)
	a = m.M
	b = m.StepsLeft
	r = j
	goto c
E:
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(H) <= 8 {
		goto O
	}
	ax = 0
	az = base.I64_extend_i32_u(H)<<32 | 8
	goto e
P:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto c
O:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 0
	if H == 0 {
		goto P
	}
	aH = H - 1
	aI = 0
	q = aI
	aJ = aI
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(q+aG))))
	if I != 0 {
		goto R
	}
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c+256+q))) = uint8(bZ)
	aO = 1
	if q == aH {
		ax = aO
		az = r
		goto e
	}
	aP = aO
S:
	q = q + 1
	aJ = aP
	goto Q
R:
	bV = base.B2i32(I < 0)
	if (aJ|bV)&1 != 0 {
		goto T
	}
	*(*uint8)(unsafe.Add(a, uint32(c+256+q))) = uint8(I)
	if q != aH {
		aP = 0
		goto S
	}
	j = *(*int64)(unsafe.Add(a, uint32(c)+256))
	if aF != 0 {
		goto U
	}
V:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j
	if j&255 == 0 {
		r = j
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+63))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if base.I64_clz(j)&120 == 16 {
		goto W
	}
X:
	if base.B2i32(base.B2i32(aN != 117)|base.B2i32(aM != 110) == 0)&base.B2i32(aL == 100) != 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(c)+51)) = j
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aN)
	m.StepsLeft = b - 1
	Fn247(m, c+8, c+48)
	a = m.M
	b = m.StepsLeft
	r = j
	goto c
T:
	if I < 0 {
		goto Y
	}
	aK = 1
Z:
	ax = aK
	az = r
	goto e
Y:
	aK = 2
	goto Z
U:
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	if bX^1918985587|(bY^26723) == 0 {
		r = j
		goto c
	}
	goto X
F:
	J = aQ
	aS = aR
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if b0 != 0 {
		goto ab
	}
ac:
	aT = aS - 1
	if aT != 0 {
		J = J + 24
		aS = aT
		goto aa
	}
	goto G
ab:
	b1 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	m.StepsLeft = b - 1
	Fn1062(m, b1)
	a = m.M
	b = m.StepsLeft
	goto ac
H:
	K = aV
	aX = aW
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if b2 != 0 {
		goto ae
	}
af:
	aY = aX - 1
	if aY != 0 {
		K = K + 24
		aX = aY
		goto ad
	}
	goto I
ae:
	b3 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	m.StepsLeft = b - 1
	Fn1062(m, b3)
	a = m.M
	b = m.StepsLeft
	goto af
K:
	a0 = X
	aa = Y
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = aa + 8
	a2 = a0 - 88
	cq = *(*int64)(unsafe.Add(a, uint32(aa)))
	bO = -9187201950435737472
	bP = cq & bO
	if bP == bO {
		a0 = a2
		aa = a1
		goto ag
	}
	ab = a2
	a3 = a1
	U = bP ^ -9187201950435737472
	goto L
M:
	b5 = m.G0
	a7 = 16
	D = b5 - a7
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 21517976
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 47
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 21517616
	b6 = m.G0
	ac = b6 - a7
	m.G0 = ac
	a8 = D + 4
	cs = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = cs
	b7 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	m.StepsLeft = b - 1
	Fn535(m, ac+8, 25335076, b7, 1, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cb = m.G0
	af = cb - 4096
	m.G0 = af
	bc = 727272
	if uint32(bc) <= uint32(h) {
		goto ah
	}
	ag = h
ai:
	bd = h - int32(uint32(h)>>1)
	if uint32(bd) < uint32(ag) {
		goto aj
	}
	P = bd
ak:
	if 373 <= uint32(P) {
		goto al
	}
	m.StepsLeft = b - 1
	Fn223(m, O, h, af, 372, base.B2i32(uint32(h) < 65))
	a = m.M
	b = m.StepsLeft
am:
	m.G0 = af + 4096
	goto j
an:
	m.StepsLeft = b - 1
	Fn193(m, 1, ah)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ag = bc
	goto ai
aj:
	P = ag
	goto ak
al:
	bQ = base.I64_extend_i32_u(P) * 11
	if base.I32_wrap_i64(int64(uint64(bQ)>>32)) != 0 {
		goto q
	}
	ah = base.I32_wrap_i64(bQ)
	if ah < 0 {
		goto q
	}
	m.StepsLeft = b - 1
	ai = Fn1061(m, ah)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn223(m, O, h, ai, P, base.B2i32(uint32(h) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto am
u:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d-8))))
	if bj != an {
		l = an
		n = bj
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d-7))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bk != bl {
		l = bl
		n = bk
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d-6))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if bm != bn {
		l = bn
		n = bm
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d-5))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if bo != bp {
		l = bp
		n = bo
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if bq != br {
		l = br
		n = bq
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d-3))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bs != bt {
		l = bt
		n = bs
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d-2))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if bu != bv {
		l = bv
		n = bu
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if bw == bx {
		goto g
	}
	l = bx
	n = bw
b:
	if uint32(l) <= uint32(n) {
		goto g
	}
	Q = aj
	R = ak
	S = an
	goto v
w:
	g = y
	goto d
ao:
	g = z
	goto d
m:
	cg = *(*int32)(unsafe.Add(a, uint32(z)+7))
	*(*int32)(unsafe.Add(a, uint32(f)+7)) = cg
	cv = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cv
	if O != z {
		f = z
		goto x
	}
	goto ao
y:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f-8))))
	if S != bB {
		o = S
		p = bB
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f-7))))
	if ar != bC {
		o = ar
		p = bC
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f-6))))
	if aq != bD {
		o = aq
		p = bD
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(f-5))))
	if ap != bE {
		o = ap
		p = bE
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f-4))))
	if ao != bF {
		o = ao
		p = bF
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f-3))))
	if au != bG {
		o = au
		p = bG
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f-2))))
	if at != bH {
		o = at
		p = bH
		goto a
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f-1))))
	if as != bI {
		o = as
		p = bI
		goto a
	}
	g = f
	goto d
a:
	if uint32(p) < uint32(o&255) {
		goto m
	}
	g = f
	goto d
}
func Fn705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aB, bp, b, e, F, aC, v, bq, G, br, q, bs, aD, H, aE, aF int32
	var Y, Z, aG, aH, I, aa, bt, bu, bv, bw, bx, ab, by, bz, n, t int32
	var ac, i, aI, bA, bB, bC, bD, aJ, bE, aK, z, d, ad, bF, bG, bH int32
	var bI, aL, bJ, ae, u, bK, bL, af, h, f, aM, w, bM, J, bN, r int32
	var bO, aN, K, aO, aP, ag, ah, aQ, aR, L, ai, bP, bQ, bR, aj, bS int32
	var bT, aS, bU, bV, aT, A, bW, N, bX, ak, g, x, aU, y, bY, O int32
	var bZ, s, b0, aV, P, aW, aX, al, am, aY, aZ, Q, an, b1, b2, b3 int32
	var b4, b5, a0, b6, b7, b8, ao, j, a1, b9, ca, cb, cc, cd, a2, ce int32
	var cf, cg, R, ch, a3, ap, a4, a5, o, a6, ci, cj, ck, cl, p, k int32
	var cm, a7, a8, cn, aq, ar, co, as, at, cp, B, cq, S, cr, a9, cs int32
	var ct, cu, ba, cv, l, cw, cx, cy, bb, cz, cA, au, cB, av, bc, aw int32
	var C, T, U, cC, cD, bd, be, bf, cE, D, cF, cG, V, bg, cH, bh int32
	var W, ax, bi, cI, bj, bk, bl, bm, cJ, cK, cL, cM, cN, bn, cO, bo int32
	var E, ay, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ float64
	var az, aA, X float32
	_, _, _, _, _, _ = bq, bM, bW, bY, cl, cG
	aB = 0
	bp = m.G0
	b = bp - 256
	m.G0 = b
	m.StepsLeft = c - 1
	Fn706(m, b+208, l3, b+224, b+223, b+222)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	e = b + 192
	F = 10
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	bq = base.B2i32(v < 0)
	if v < 0 {
		goto n
	}
	G = 10
o:
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v < 0 {
		goto p
	}
	q = v
q:
	if uint32(F) <= uint32(G-q) {
		goto r
	}
	H = F + q
	if 2147483639 <= uint32(H) {
		goto s
	}
	aE = G << 1
	if uint32(aE) < uint32(H) {
		goto t
	}
	aF = aE
u:
	if 1073741811 < uint32(G) {
		goto v
	}
	Y = aF&2147483640 + 8
w:
	m.StepsLeft = c - 1
	Z = Fn909(m, Y)
	a = m.M
	c = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if q != 0 {
		goto x
	}
y:
	if v < 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y | -2147483648
	I = H
	aa = Z
B:
	base.MemoryFill(m, q+aa, int32(0), F)
	bt = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if bt < 0 {
		goto C
	}
	bu = I & 127
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(bu)
D:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(I+aa))) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bx = int32(*(*int8)(unsafe.Add(a, uint32(b)+203)))
	if bx < 0 {
		goto E
	}
	ab = e
F:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(by)
	bz = 69
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(bz)
	n = l1
	t = ab
	ac = aB
	i = l2
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aI = 0
	if n == aI {
		z = 1
		d = aI
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bA != bB {
		z = 0
		d = n
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+36))
	m.StepsLeft = c - 1
	aJ = m.T0[bD].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	c = m.StepsLeft
	bE = base.B2i32(aJ == -1)
	if aJ == -1 {
		goto G
	}
	aK = n
H:
	z = bE
	d = aK
g:
	if i == 0 {
		goto I
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bF != bG {
		goto J
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+36))
	m.StepsLeft = c - 1
	aL = m.T0[bI].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	c = m.StepsLeft
	bJ = base.B2i32(aL == -1)
	if aL == -1 {
		goto K
	}
	ae = i
L:
	if bJ == z {
		p = t
		k = ae
		goto b
	}
	u = ae
h:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+196))
	af = int32(*(*int8)(unsafe.Add(a, uint32(b)+203)))
	if af < 0 {
		goto M
	}
	h = af
N:
	if bK == t+h {
		goto O
	}
	j = t
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a1 == b9 {
		goto Q
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a2 = cd
R:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(b)+223)))
	cf = int32(*(*int8)(unsafe.Add(a, uint32(b)+222)))
	m.StepsLeft = c - 1
	cg = Fn707(m, base.I32_extend8_s(a2), b+7, b+6, j, b+188, ce, cf, b+208, b+16, b+12, b+8, b+224)
	a = m.M
	c = m.StepsLeft
	if cg != 0 {
		p = j
		k = u
		goto b
	}
	if ac != 0 {
		goto S
	}
	R = 0
	ch = *(*int32)(unsafe.Add(a, uint32(b)+188))
	a3 = ch - j
	if a3 <= R {
		o = R
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	a4 = ap - 43
	switch a4 {
	case 0, 2:
		goto T
	default:
	}
	if ap == 46 {
		goto U
	}
	if 10 <= uint32((ap-48)&255) {
		p = j
		k = u
		goto b
	}
	o = 1
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a6 == ci {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a6 + 1
	n = d
	t = j
	ac = o
	i = u
	goto f
s:
	m.StepsLeft = c - 1
	Fn608(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	G = aC&2147483647 - 1
	goto o
p:
	q = br
	goto q
r:
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC < 0 {
		goto W
	}
	aD = e
X:
	I = F + q
	aa = aD
	goto B
W:
	aD = bs
	goto X
t:
	aF = H
	goto u
v:
	Y = 2147483640
	goto w
x:
	if v < 0 {
		goto Y
	}
	aH = e
Z:
	base.MemoryCopy(m, Z, aH, q)
	goto y
Y:
	aH = aG
	goto Z
z:
	m.StepsLeft = c - 1
	Fn1062(m, aG)
	a = m.M
	c = m.StepsLeft
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	goto D
E:
	ab = bw
	goto F
aa:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+212))
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(b)+219)))
	if a7 < 0 {
		goto ab
	}
	a8 = a7
ac:
	if a8 != 0 {
		goto ad
	}
ae:
	as = b + 16
i:
	at = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cp = m.G0
	B = cp - 16
	m.G0 = B
	if p != at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	X = float32(0)
d:
	m.G0 = B + 16
	*(*float32)(unsafe.Add(a, uint32(l5))) = X
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if au-as < 5 {
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	av = int32(*(*int8)(unsafe.Add(a, uint32(b)+219)))
	if av < 0 {
		goto ag
	}
	bc = av
ah:
	if bc == 0 {
		goto c
	}
	aw = b + 16
	C = au - 4
	if base.B2i32(aw == au)|base.B2i32(uint32(C) <= uint32(aw)) == 0 {
		goto ai
	}
	D = av
aj:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+208))
	cG = base.B2i32(base.I32_extend8_s(D) < 0)
	if base.I32_extend8_s(D) < 0 {
		goto ak
	}
	V = b + 208
al:
	bg = b + 16
	if uint32(bg) < uint32(C) {
		goto am
	}
	bl = V
an:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if 125 < uint32((bm-1)&255) {
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(cJ-1) < uint32(bm) {
		goto c
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
c:
	if d == 0 {
		goto ap
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cK != cL {
		goto aq
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+36))
	m.StepsLeft = c - 1
	bn = m.T0[cN].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	cO = base.B2i32(bn == -1)
	if bn == -1 {
		goto ar
	}
	bo = d
as:
	E = cO
	ay = bo
j:
	if k == 0 {
		goto at
	}
	cP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if cP != cQ {
		goto au
	}
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+36))
	m.StepsLeft = c - 1
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	c = m.StepsLeft
	if E^base.B2i32(cT == -1) != 0 {
		goto e
	}
k:
	cU = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = cU | 2
e:
	cV = int32(*(*int8)(unsafe.Add(a, uint32(b)+203)))
	if cV < 0 {
		goto av
	}
aw:
	cX = int32(*(*int8)(unsafe.Add(a, uint32(b)+219)))
	if cX < 0 {
		goto ax
	}
ay:
	m.G0 = b + 256
	m.StepsLeft = c
	return ay
G:
	aK = 0
	goto H
b:
	goto aa
I:
	ad = 0
	if z == ad {
		u = ad
		goto h
	}
	p = t
	k = ad
	goto b
J:
	if z == 0 {
		p = t
		k = i
		goto b
	}
	u = i
	goto h
K:
	ae = 0
	goto L
M:
	h = bL
	goto N
O:
	if 0 < h {
		goto az
	}
	aj = h << 1
	if af < 0 {
		goto aA
	}
	bT = aj & 126
	*(*uint8)(unsafe.Add(a, uint32(b)+203)) = uint8(bT)
	aS = b + 192
aB:
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+aj))) = uint8(bU)
aC:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aT = bV&2147483647 - 1
	A = int32(*(*int8)(unsafe.Add(a, uint32(b)+203)))
	bW = base.B2i32(A < 0)
	if A < 0 {
		goto aD
	}
	N = 10
aE:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if A < 0 {
		goto aF
	}
	ak = A
aG:
	if uint32(ak) < uint32(N) {
		goto aH
	}
	if A < 0 {
		goto aI
	}
	b5 = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+203)) = uint8(b5)
	a0 = b + 192
aJ:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+N))) = uint8(b6)
aK:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(b)+203)))
	if b8 < 0 {
		goto aL
	}
	ao = b + 192
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ao + h
	j = ao
	goto P
az:
	f = b + 192
	if h != 0 {
		goto aN
	}
aO:
	goto aC
aP:
	m.StepsLeft = c - 1
	Fn608(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	bM = base.B2i32(w < 0)
	if w < 0 {
		goto aQ
	}
	J = 10
aR:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w < 0 {
		goto aS
	}
	r = w
aT:
	if uint32(h) <= uint32(J-r) {
		goto aU
	}
	K = h + r
	if 2147483639 <= uint32(K) {
		goto aP
	}
	aO = J << 1
	if uint32(aO) < uint32(K) {
		goto aV
	}
	aP = aO
aW:
	if 1073741811 < uint32(J) {
		goto aX
	}
	ag = aP&2147483640 + 8
aY:
	m.StepsLeft = c - 1
	ah = Fn909(m, ag)
	a = m.M
	c = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if r != 0 {
		goto aZ
	}
a0:
	if w < 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ag | -2147483648
	L = K
	ai = ah
a3:
	if h != 0 {
		goto a4
	}
a5:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if bP < 0 {
		goto a6
	}
	bQ = L & 127
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(bQ)
a7:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(L+ai))) = uint8(bR)
	goto aO
aQ:
	J = aM&2147483647 - 1
	goto aR
aS:
	r = bN
	goto aT
aU:
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM < 0 {
		goto a8
	}
	aN = f
a9:
	L = h + r
	ai = aN
	goto a3
a8:
	aN = bO
	goto a9
aV:
	aP = K
	goto aW
aX:
	ag = 2147483640
	goto aY
aZ:
	if w < 0 {
		goto ba
	}
	aR = f
bb:
	base.MemoryCopy(m, ah, aR, r)
	goto a0
ba:
	aR = aQ
	goto bb
a1:
	m.StepsLeft = c - 1
	Fn1062(m, aQ)
	a = m.M
	c = m.StepsLeft
	goto a2
a4:
	base.MemoryFill(m, r+ai, int32(0), h)
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L
	goto a7
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aj
	bS = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aS = bS
	goto aB
aD:
	N = aT
	goto aE
aF:
	ak = bX
	goto aG
aH:
	g = b + 192
	x = N - ak
	if x != 0 {
		goto bc
	}
bd:
	goto aK
be:
	m.StepsLeft = c - 1
	Fn608(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	bY = base.B2i32(y < 0)
	if y < 0 {
		goto bf
	}
	O = 10
bg:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y < 0 {
		goto bh
	}
	s = y
bi:
	if uint32(x) <= uint32(O-s) {
		goto bj
	}
	P = x + s
	if 2147483639 <= uint32(P) {
		goto be
	}
	aW = O << 1
	if uint32(aW) < uint32(P) {
		goto bk
	}
	aX = aW
bl:
	if 1073741811 < uint32(O) {
		goto bm
	}
	al = aX&2147483640 + 8
bn:
	m.StepsLeft = c - 1
	am = Fn909(m, al)
	a = m.M
	c = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if s != 0 {
		goto bo
	}
bp:
	if y < 0 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = al | -2147483648
	Q = P
	an = am
bs:
	if x != 0 {
		goto bt
	}
bu:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if b1 < 0 {
		goto bv
	}
	b2 = Q & 127
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(b2)
bw:
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+an))) = uint8(b3)
	goto bd
bf:
	O = aU&2147483647 - 1
	goto bg
bh:
	s = bZ
	goto bi
bj:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if aU < 0 {
		goto bx
	}
	aV = g
by:
	Q = x + s
	an = aV
	goto bs
bx:
	aV = b0
	goto by
bk:
	aX = P
	goto bl
bm:
	al = 2147483640
	goto bn
bo:
	if y < 0 {
		goto bz
	}
	aZ = g
bA:
	base.MemoryCopy(m, am, aZ, s)
	goto bp
bz:
	aZ = aY
	goto bA
bq:
	m.StepsLeft = c - 1
	Fn1062(m, aY)
	a = m.M
	c = m.StepsLeft
	goto br
bt:
	base.MemoryFill(m, s+an, int32(0), x)
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Q
	goto bw
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aT
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	a0 = b4
	goto aJ
aL:
	ao = b7
	goto aM
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+36))
	m.StepsLeft = c - 1
	cc = m.T0[cb].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	a2 = cc
	goto R
S:
	o = 1
	goto a
T:
	if a3 == 1 {
		o = R
		goto a
	}
	switch a4 {
	case 0, 2:
		goto bB
	default:
		o = R
		goto a
	}
U:
	o = 1
	goto a
bB:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if a5 == 46 {
		goto bC
	}
	if 9 < uint32((a5-48)&255) {
		p = j
		k = u
		goto b
	}
	o = 1
	goto a
bC:
	o = 1
	goto a
V:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+40))
	m.StepsLeft = c - 1
	cl = m.T0[ck].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	n = d
	t = j
	ac = o
	i = u
	goto f
bD:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = b + 16
	if 159 < aq-ar {
		as = ar
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aq))) = co
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 4
	as = ar
	goto i
ab:
	a8 = cm
	goto ac
ad:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if cn&1 != 0 {
		goto bD
	}
	goto ae
af:
	cq = m.G1
	S = cq + 40
	cr = *(*int32)(unsafe.Add(a, uint32(S)))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = a9
	cs = base.AtomicLoad32_8u(m, int32(25946740), a9)
	if cs&1 != 0 {
		goto l
	}
	m.StepsLeft = c - 1
	ct = Fn894(m, 25946740)
	a = m.M
	c = m.StepsLeft
	if ct == 0 {
		goto l
	}
	m.StepsLeft = c - 1
	cu = Fn952(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = cu
	m.StepsLeft = c - 1
	Fn895(m, 25946740)
	a = m.M
	c = m.StepsLeft
l:
	ba = B + 12
	cv = m.G0
	l = cv - 128
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = -1
	m.StepsLeft = c - 1
	Fn1005(m, l, 0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	cZ = Fn1057(m, l, 0, 1)
	a = m.M
	c = m.StepsLeft
	if ba != 0 {
		goto bE
	}
bF:
	m.G0 = l + 128
	az = base.F32_demote_f64(cZ)
	bb = *(*int32)(unsafe.Add(a, uint32(S)))
	if bb != 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cr
	cA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if cA == at {
		X = az
		goto d
	}
	aA = float32(0)
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	X = aA
	goto d
bE:
	cw = *(*int32)(unsafe.Add(a, uint32(l)+104))
	cx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(ba))) = cw + (p + (cx - cy))
	goto bF
bH:
	if bb != 68 {
		X = az
		goto d
	}
	aA = az
	goto m
bG:
	cz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if cz == at {
		goto bH
	}
	aA = float32(0)
	goto m
ag:
	bc = cB
	goto ah
ai:
	T = aw
	U = C
bI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(T)))
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = cD
	*(*int32)(unsafe.Add(a, uint32(U))) = cC
	bd = 4
	be = T + bd
	bf = U - bd
	if uint32(be) < uint32(bf) {
		T = be
		U = bf
		goto bI
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+219)))
	D = cE
	goto aj
ak:
	V = cF
	goto al
am:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if base.I32_extend8_s(D) < 0 {
		goto bJ
	}
	bh = D & 255
bK:
	W = V
	ax = bg
bL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if uint32((bi-1)&255) <= 125 {
		goto bM
	}
bN:
	bj = W + base.B2i32(1 < V+bh-W)
	bk = ax + 4
	if uint32(bk) < uint32(C) {
		W = bj
		ax = bk
		goto bL
	}
	bl = bj
	goto an
bJ:
	bh = cH
	goto bK
bM:
	cI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cI != bi {
		goto ao
	}
	goto bN
ap:
	E = 1
	ay = 0
	goto j
aq:
	E = 0
	ay = d
	goto j
ar:
	bo = 0
	goto as
at:
	if E != 0 {
		goto k
	}
	goto e
au:
	if E == 0 {
		goto k
	}
	goto e
av:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	m.StepsLeft = c - 1
	Fn1062(m, cW)
	a = m.M
	c = m.StepsLeft
	goto aw
ax:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+208))
	m.StepsLeft = c - 1
	Fn1062(m, cY)
	a = m.M
	c = m.StepsLeft
	goto ay
}
func Fn709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aA, bn, b, e, E, aB, u, bo, F, bp, o, bq, aC, G, aD, aE int32
	var X, Y, aF, aG, H, Z, br, bs, bt, bu, bv, aa, bw, bx, l, r int32
	var ab, i, aH, by, bz, bA, bB, aI, bC, aJ, y, d, ac, bD, bE, bF int32
	var bG, aK, bH, ad, s, bI, bJ, ae, h, f, aL, v, bK, I, bL, p int32
	var bM, aM, J, aN, aO, af, ag, aP, aQ, K, ah, bN, bO, bP, ai, bQ int32
	var bR, aR, bS, bT, aS, z, bU, L, bV, aj, g, w, aT, x, bW, N int32
	var bX, q, bY, aU, O, aV, aW, ak, al, aX, aY, P, am, bZ, b0, b1 int32
	var b2, b3, aZ, b4, b5, b6, an, j, a0, b7, b8, b9, ca, cb, a1, cc int32
	var cd, ce, Q, cf, a2, ao, a3, a4, n, a5, cg, ch, ci, cj, t, k int32
	var ck, a6, a7, cl, ap, aq, cm, ar, as, cn, A, co, R, cp, a8, cq int32
	var cr, cs, a9, ct, cu, at, cv, au, ba, av, B, S, T, cw, cx, bb int32
	var bc, bd, cy, C, cz, cA, U, be, cB, bf, V, aw, bg, cC, bh, bi int32
	var bj, bk, cD, cE, cF, cG, cH, bl, cI, bm, D, ax, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS int32
	var ay, az, W float64
	_, _, _, _, _, _ = bo, bK, bU, bW, cj, cA
	aA = 0
	bn = m.G0
	b = bn - 256
	m.G0 = b
	m.StepsLeft = c - 1
	Fn706(m, b+208, l3, b+224, b+223, b+222)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	e = b + 192
	E = 10
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	bo = base.B2i32(u < 0)
	if u < 0 {
		goto n
	}
	F = 10
o:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u < 0 {
		goto p
	}
	o = u
q:
	if uint32(E) <= uint32(F-o) {
		goto r
	}
	G = E + o
	if 2147483639 <= uint32(G) {
		goto s
	}
	aD = F << 1
	if uint32(aD) < uint32(G) {
		goto t
	}
	aE = aD
u:
	if 1073741811 < uint32(F) {
		goto v
	}
	X = aE&2147483640 + 8
w:
	m.StepsLeft = c - 1
	Y = Fn909(m, X)
	a = m.M
	c = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if o != 0 {
		goto x
	}
y:
	if u < 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = X | -2147483648
	H = G
	Z = Y
B:
	base.MemoryFill(m, o+Z, int32(0), E)
	br = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if br < 0 {
		goto C
	}
	bs = H & 127
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(bs)
D:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(H+Z))) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bv = int32(*(*int8)(unsafe.Add(a, uint32(b)+203)))
	if bv < 0 {
		goto E
	}
	aa = e
F:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(bw)
	bx = 69
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(bx)
	l = l1
	r = aa
	ab = aA
	i = l2
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aH = 0
	if l == aH {
		y = 1
		d = aH
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if by != bz {
		y = 0
		d = l
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+36))
	m.StepsLeft = c - 1
	aI = m.T0[bB].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	c = m.StepsLeft
	bC = base.B2i32(aI == -1)
	if aI == -1 {
		goto G
	}
	aJ = l
H:
	y = bC
	d = aJ
g:
	if i == 0 {
		goto I
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bD != bE {
		goto J
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+36))
	m.StepsLeft = c - 1
	aK = m.T0[bG].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	c = m.StepsLeft
	bH = base.B2i32(aK == -1)
	if aK == -1 {
		goto K
	}
	ad = i
L:
	if bH == y {
		t = r
		k = ad
		goto b
	}
	s = ad
h:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(b)+203)))
	if ae < 0 {
		goto M
	}
	h = ae
N:
	if bI == r+h {
		goto O
	}
	j = r
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a0 == b7 {
		goto Q
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	a1 = cb
R:
	cc = int32(*(*int8)(unsafe.Add(a, uint32(b)+223)))
	cd = int32(*(*int8)(unsafe.Add(a, uint32(b)+222)))
	m.StepsLeft = c - 1
	ce = Fn707(m, base.I32_extend8_s(a1), b+7, b+6, j, b+188, cc, cd, b+208, b+16, b+12, b+8, b+224)
	a = m.M
	c = m.StepsLeft
	if ce != 0 {
		t = j
		k = s
		goto b
	}
	if ab != 0 {
		goto S
	}
	Q = 0
	cf = *(*int32)(unsafe.Add(a, uint32(b)+188))
	a2 = cf - j
	if a2 <= Q {
		n = Q
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	a3 = ao - 43
	switch a3 {
	case 0, 2:
		goto T
	default:
	}
	if ao == 46 {
		goto U
	}
	if 10 <= uint32((ao-48)&255) {
		t = j
		k = s
		goto b
	}
	n = 1
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a5 == cg {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a5 + 1
	l = d
	r = j
	ab = n
	i = s
	goto f
s:
	m.StepsLeft = c - 1
	Fn608(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	F = aB&2147483647 - 1
	goto o
p:
	o = bp
	goto q
r:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aB < 0 {
		goto W
	}
	aC = e
X:
	H = E + o
	Z = aC
	goto B
W:
	aC = bq
	goto X
t:
	aE = G
	goto u
v:
	X = 2147483640
	goto w
x:
	if u < 0 {
		goto Y
	}
	aG = e
Z:
	base.MemoryCopy(m, Y, aG, o)
	goto y
Y:
	aG = aF
	goto Z
z:
	m.StepsLeft = c - 1
	Fn1062(m, aF)
	a = m.M
	c = m.StepsLeft
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	goto D
E:
	aa = bu
	goto F
aa:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+212))
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(b)+219)))
	if a6 < 0 {
		goto ab
	}
	a7 = a6
ac:
	if a7 != 0 {
		goto ad
	}
ae:
	ar = b + 16
i:
	as = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cn = m.G0
	A = cn - 16
	m.G0 = A
	if t != as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	W = float64(0)
d:
	m.G0 = A + 16
	*(*float64)(unsafe.Add(a, uint32(l5))) = W
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if at-ar < 5 {
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+212))
	au = int32(*(*int8)(unsafe.Add(a, uint32(b)+219)))
	if au < 0 {
		goto ag
	}
	ba = au
ah:
	if ba == 0 {
		goto c
	}
	av = b + 16
	B = at - 4
	if base.B2i32(av == at)|base.B2i32(uint32(B) <= uint32(av)) == 0 {
		goto ai
	}
	C = au
aj:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+208))
	cA = base.B2i32(base.I32_extend8_s(C) < 0)
	if base.I32_extend8_s(C) < 0 {
		goto ak
	}
	U = b + 208
al:
	be = b + 16
	if uint32(be) < uint32(B) {
		goto am
	}
	bj = U
an:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if 125 < uint32((bk-1)&255) {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(cD-1) < uint32(bk) {
		goto c
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
c:
	if d == 0 {
		goto ap
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cE != cF {
		goto aq
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+36))
	m.StepsLeft = c - 1
	bl = m.T0[cH].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	cI = base.B2i32(bl == -1)
	if bl == -1 {
		goto ar
	}
	bm = d
as:
	D = cI
	ax = bm
j:
	if k == 0 {
		goto at
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if cJ != cK {
		goto au
	}
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+36))
	m.StepsLeft = c - 1
	cN = m.T0[cM].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	c = m.StepsLeft
	if D^base.B2i32(cN == -1) != 0 {
		goto e
	}
k:
	cO = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = cO | 2
e:
	cP = int32(*(*int8)(unsafe.Add(a, uint32(b)+203)))
	if cP < 0 {
		goto av
	}
aw:
	cR = int32(*(*int8)(unsafe.Add(a, uint32(b)+219)))
	if cR < 0 {
		goto ax
	}
ay:
	m.G0 = b + 256
	m.StepsLeft = c
	return ax
G:
	aJ = 0
	goto H
b:
	goto aa
I:
	ac = 0
	if y == ac {
		s = ac
		goto h
	}
	t = r
	k = ac
	goto b
J:
	if y == 0 {
		t = r
		k = i
		goto b
	}
	s = i
	goto h
K:
	ad = 0
	goto L
M:
	h = bJ
	goto N
O:
	if 0 < h {
		goto az
	}
	ai = h << 1
	if ae < 0 {
		goto aA
	}
	bR = ai & 126
	*(*uint8)(unsafe.Add(a, uint32(b)+203)) = uint8(bR)
	aR = b + 192
aB:
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(aR+ai))) = uint8(bS)
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aS = bT&2147483647 - 1
	z = int32(*(*int8)(unsafe.Add(a, uint32(b)+203)))
	bU = base.B2i32(z < 0)
	if z < 0 {
		goto aD
	}
	L = 10
aE:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if z < 0 {
		goto aF
	}
	aj = z
aG:
	if uint32(aj) < uint32(L) {
		goto aH
	}
	if z < 0 {
		goto aI
	}
	b3 = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+203)) = uint8(b3)
	aZ = b + 192
aJ:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ+L))) = uint8(b4)
aK:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(b)+203)))
	if b6 < 0 {
		goto aL
	}
	an = b + 192
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = an + h
	j = an
	goto P
az:
	f = b + 192
	if h != 0 {
		goto aN
	}
aO:
	goto aC
aP:
	m.StepsLeft = c - 1
	Fn608(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	bK = base.B2i32(v < 0)
	if v < 0 {
		goto aQ
	}
	I = 10
aR:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if v < 0 {
		goto aS
	}
	p = v
aT:
	if uint32(h) <= uint32(I-p) {
		goto aU
	}
	J = h + p
	if 2147483639 <= uint32(J) {
		goto aP
	}
	aN = I << 1
	if uint32(aN) < uint32(J) {
		goto aV
	}
	aO = aN
aW:
	if 1073741811 < uint32(I) {
		goto aX
	}
	af = aO&2147483640 + 8
aY:
	m.StepsLeft = c - 1
	ag = Fn909(m, af)
	a = m.M
	c = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if p != 0 {
		goto aZ
	}
a0:
	if v < 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = af | -2147483648
	K = J
	ah = ag
a3:
	if h != 0 {
		goto a4
	}
a5:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if bN < 0 {
		goto a6
	}
	bO = K & 127
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(bO)
a7:
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(K+ah))) = uint8(bP)
	goto aO
aQ:
	I = aL&2147483647 - 1
	goto aR
aS:
	p = bL
	goto aT
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aL < 0 {
		goto a8
	}
	aM = f
a9:
	K = h + p
	ah = aM
	goto a3
a8:
	aM = bM
	goto a9
aV:
	aO = J
	goto aW
aX:
	af = 2147483640
	goto aY
aZ:
	if v < 0 {
		goto ba
	}
	aQ = f
bb:
	base.MemoryCopy(m, ag, aQ, p)
	goto a0
ba:
	aQ = aP
	goto bb
a1:
	m.StepsLeft = c - 1
	Fn1062(m, aP)
	a = m.M
	c = m.StepsLeft
	goto a2
a4:
	base.MemoryFill(m, p+ah, int32(0), h)
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = K
	goto a7
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ai
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aR = bQ
	goto aB
aD:
	L = aS
	goto aE
aF:
	aj = bV
	goto aG
aH:
	g = b + 192
	w = L - aj
	if w != 0 {
		goto bc
	}
bd:
	goto aK
be:
	m.StepsLeft = c - 1
	Fn608(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	bW = base.B2i32(x < 0)
	if x < 0 {
		goto bf
	}
	N = 10
bg:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if x < 0 {
		goto bh
	}
	q = x
bi:
	if uint32(w) <= uint32(N-q) {
		goto bj
	}
	O = w + q
	if 2147483639 <= uint32(O) {
		goto be
	}
	aV = N << 1
	if uint32(aV) < uint32(O) {
		goto bk
	}
	aW = aV
bl:
	if 1073741811 < uint32(N) {
		goto bm
	}
	ak = aW&2147483640 + 8
bn:
	m.StepsLeft = c - 1
	al = Fn909(m, ak)
	a = m.M
	c = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if q != 0 {
		goto bo
	}
bp:
	if x < 0 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ak | -2147483648
	P = O
	am = al
bs:
	if w != 0 {
		goto bt
	}
bu:
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if bZ < 0 {
		goto bv
	}
	b0 = P & 127
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(b0)
bw:
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(P+am))) = uint8(b1)
	goto bd
bf:
	N = aT&2147483647 - 1
	goto bg
bh:
	q = bX
	goto bi
bj:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT < 0 {
		goto bx
	}
	aU = g
by:
	P = w + q
	am = aU
	goto bs
bx:
	aU = bY
	goto by
bk:
	aW = O
	goto bl
bm:
	ak = 2147483640
	goto bn
bo:
	if x < 0 {
		goto bz
	}
	aY = g
bA:
	base.MemoryCopy(m, al, aY, q)
	goto bp
bz:
	aY = aX
	goto bA
bq:
	m.StepsLeft = c - 1
	Fn1062(m, aX)
	a = m.M
	c = m.StepsLeft
	goto br
bt:
	base.MemoryFill(m, q+am, int32(0), w)
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	goto bw
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aS
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aZ = b2
	goto aJ
aL:
	an = b5
	goto aM
Q:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+36))
	m.StepsLeft = c - 1
	ca = m.T0[b9].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	a1 = ca
	goto R
S:
	n = 1
	goto a
T:
	if a2 == 1 {
		n = Q
		goto a
	}
	switch a3 {
	case 0, 2:
		goto bB
	default:
		n = Q
		goto a
	}
U:
	n = 1
	goto a
bB:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if a4 == 46 {
		goto bC
	}
	if 9 < uint32((a4-48)&255) {
		t = j
		k = s
		goto b
	}
	n = 1
	goto a
bC:
	n = 1
	goto a
V:
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+40))
	m.StepsLeft = c - 1
	cj = m.T0[ci].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	l = d
	r = j
	ab = n
	i = s
	goto f
bD:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aq = b + 16
	if 159 < ap-aq {
		ar = aq
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ap))) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 4
	ar = aq
	goto i
ab:
	a7 = ck
	goto ac
ad:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if cl&1 != 0 {
		goto bD
	}
	goto ae
af:
	co = m.G1
	R = co + 40
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = a8
	cq = base.AtomicLoad32_8u(m, int32(25946740), a8)
	if cq&1 != 0 {
		goto l
	}
	m.StepsLeft = c - 1
	cr = Fn894(m, 25946740)
	a = m.M
	c = m.StepsLeft
	if cr == 0 {
		goto l
	}
	m.StepsLeft = c - 1
	cs = Fn952(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = cs
	m.StepsLeft = c - 1
	Fn895(m, 25946740)
	a = m.M
	c = m.StepsLeft
l:
	m.StepsLeft = c - 1
	ay = Fn1059(m, t, A+12)
	a = m.M
	c = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a9 != 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cp
	cu = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if cu == as {
		W = ay
		goto d
	}
	az = float64(0)
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	W = az
	goto d
bF:
	if a9 != 68 {
		W = ay
		goto d
	}
	az = ay
	goto m
bE:
	ct = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if ct == as {
		goto bF
	}
	az = float64(0)
	goto m
ag:
	ba = cv
	goto ah
ai:
	S = av
	T = B
bG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(S)))
	cx = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = cx
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	bb = 4
	bc = S + bb
	bd = T - bb
	if uint32(bc) < uint32(bd) {
		S = bc
		T = bd
		goto bG
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+219)))
	C = cy
	goto aj
ak:
	U = cz
	goto al
am:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if base.I32_extend8_s(C) < 0 {
		goto bH
	}
	bf = C & 255
bI:
	V = U
	aw = be
bJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if uint32((bg-1)&255) <= 125 {
		goto bK
	}
bL:
	bh = V + base.B2i32(1 < U+bf-V)
	bi = aw + 4
	if uint32(bi) < uint32(B) {
		V = bh
		aw = bi
		goto bJ
	}
	bj = bh
	goto an
bH:
	bf = cB
	goto bI
bK:
	cC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cC != bg {
		goto ao
	}
	goto bL
ap:
	D = 1
	ax = 0
	goto j
aq:
	D = 0
	ax = d
	goto j
ar:
	bm = 0
	goto as
at:
	if D != 0 {
		goto k
	}
	goto e
au:
	if D == 0 {
		goto k
	}
	goto e
av:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	m.StepsLeft = c - 1
	Fn1062(m, cQ)
	a = m.M
	c = m.StepsLeft
	goto aw
ax:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+208))
	m.StepsLeft = c - 1
	Fn1062(m, cS)
	a = m.M
	c = m.StepsLeft
	goto ay
}
func Fn724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aD, bt, b, e, D, aE, t, bu, E, bv, n, bw, aF, F, aG, aH int32
	var W, X, aI, aJ, G, Y, bx, by, bz, bA, bB, Z, bC, bD, o, u int32
	var p, aa, aK, bE, bF, bG, bH, bI, ab, bJ, aL, d, ac, ad, aM, bK int32
	var bL, bM, bN, bO, ae, bP, af, v, bQ, bR, ag, h, f, aN, w, bS int32
	var H, bT, q, bU, aO, I, aP, aQ, ah, ai, aR, aS, J, aj, bV, bW int32
	var bX, ak, bY, bZ, aT, b0, b1, aU, z, b2, K, b3, al, g, x, aV int32
	var y, b4, L, b5, r, b6, aW, N, aX, aY, am, an, aZ, a0, O, ao int32
	var b7, b8, b9, ca, cb, a1, cc, cd, ce, ap, i, a2, cf, cg, ch, ci int32
	var cj, a3, ck, cl, cm, P, cn, a4, aq, a5, a6, k, a7, co, cp, cq int32
	var cr, s, l, cs, a8, a9, ct, ar, as, cu, at, au, cv, A, cw, Q int32
	var cx, ba, cy, cz, cA, bb, cB, j, cC, cD, cE, bc, cF, cG, av, cH int32
	var aw, bd, ax, B, R, S, cI, cJ, be, bf, bg, cK, C, cL, cM, T int32
	var bh, cN, bi, U, ay, bj, cO, bk, bl, bm, bn, cP, bo, cQ, cR, cS int32
	var cT, cU, az, cV, bp, aA, bq, br, cW, cX, cY, cZ, c0, bs, c1, c2 int32
	var c3, c4, c5 int32
	var c6 float64
	var aB, aC, V float32
	_, _, _, _, _, _ = bu, bS, b2, b4, cr, cM
	aD = 0
	bt = m.G0
	b = bt - 336
	m.G0 = b
	m.StepsLeft = c - 1
	Fn725(m, b+204, l3, b+224, b+220, b+216)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	e = b + 192
	D = 10
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	bu = base.B2i32(t < 0)
	if t < 0 {
		goto j
	}
	E = 10
k:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t < 0 {
		goto l
	}
	n = t
m:
	if uint32(D) <= uint32(E-n) {
		goto n
	}
	F = D + n
	if 2147483639 <= uint32(F) {
		goto o
	}
	aG = E << 1
	if uint32(aG) < uint32(F) {
		goto p
	}
	aH = aG
q:
	if 1073741811 < uint32(E) {
		goto r
	}
	W = aH&2147483640 + 8
s:
	m.StepsLeft = c - 1
	X = Fn909(m, W)
	a = m.M
	c = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != 0 {
		goto t
	}
u:
	if t < 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W | -2147483648
	G = F
	Y = X
x:
	base.MemoryFill(m, n+Y, int32(0), D)
	bx = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if bx < 0 {
		goto y
	}
	by = G & 127
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(by)
z:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(G+Y))) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bB = int32(*(*int8)(unsafe.Add(a, uint32(b)+203)))
	if bB < 0 {
		goto A
	}
	Z = e
B:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(bC)
	bD = 69
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(bD)
	o = l1
	u = Z
	p = l2
	aa = aD
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if o != 0 {
		goto C
	}
	d = 0
	ac = 1
D:
	if p == 0 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aM == bK {
		goto F
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aM)))
	ae = bO
G:
	bP = base.B2i32(ae == -1)
	if ae == -1 {
		goto H
	}
	af = p
I:
	if bP == ac {
		s = u
		l = af
		goto b
	}
	v = af
J:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(b)+203)))
	if ag < 0 {
		goto K
	}
	h = ag
L:
	if bQ == u+h {
		goto M
	}
	i = u
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a2 == cf {
		goto O
	}
	cj = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cj
P:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+220))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+216))
	m.StepsLeft = c - 1
	cm = Fn726(m, a3, b+7, b+6, i, b+188, ck, cl, b+204, b+16, b+12, b+8, b+224)
	a = m.M
	c = m.StepsLeft
	if cm != 0 {
		s = i
		l = v
		goto b
	}
	if aa != 0 {
		goto Q
	}
	P = 0
	cn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	a4 = cn - i
	if a4 <= P {
		k = P
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	a5 = aq - 43
	switch a5 {
	case 0, 2:
		goto R
	default:
	}
	if aq == 46 {
		goto S
	}
	if 10 <= uint32((aq-48)&255) {
		s = i
		l = v
		goto b
	}
	k = 1
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	co = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a7 == co {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a7 + 4
	o = d
	u = i
	p = v
	aa = k
	goto e
o:
	m.StepsLeft = c - 1
	Fn608(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	E = aE&2147483647 - 1
	goto k
l:
	n = bv
	goto m
n:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if aE < 0 {
		goto U
	}
	aF = e
V:
	G = D + n
	Y = aF
	goto x
U:
	aF = bw
	goto V
p:
	aH = F
	goto q
r:
	W = 2147483640
	goto s
t:
	if t < 0 {
		goto W
	}
	aJ = e
X:
	base.MemoryCopy(m, X, aJ, n)
	goto u
W:
	aJ = aI
	goto X
v:
	m.StepsLeft = c - 1
	Fn1062(m, aI)
	a = m.M
	c = m.StepsLeft
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	goto z
A:
	Z = bA
	goto B
Y:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+208))
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(b)+215)))
	if a8 < 0 {
		goto Z
	}
	a9 = a8
aa:
	if a9 != 0 {
		goto ab
	}
ac:
	at = b + 16
f:
	au = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cv = m.G0
	A = cv - 16
	m.G0 = A
	if s != au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	V = float32(0)
d:
	m.G0 = A + 16
	*(*float32)(unsafe.Add(a, uint32(l5))) = V
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if av-at < 5 {
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aw = int32(*(*int8)(unsafe.Add(a, uint32(b)+215)))
	if aw < 0 {
		goto ae
	}
	bd = aw
af:
	if bd == 0 {
		goto c
	}
	ax = b + 16
	B = av - 4
	if base.B2i32(ax == av)|base.B2i32(uint32(B) <= uint32(ax)) == 0 {
		goto ag
	}
	C = aw
ah:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+204))
	cM = base.B2i32(base.I32_extend8_s(C) < 0)
	if base.I32_extend8_s(C) < 0 {
		goto ai
	}
	T = b + 204
aj:
	bh = b + 16
	if uint32(bh) < uint32(B) {
		goto ak
	}
	bm = T
al:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if 125 < uint32((bn-1)&255) {
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(cP-1) < uint32(bn) {
		goto c
	}
am:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
c:
	if d == 0 {
		goto an
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bo == cQ {
		goto ao
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bo)))
	az = cU
ap:
	cV = base.B2i32(az == -1)
	if az == -1 {
		goto aq
	}
	bp = d
ar:
	aA = cV
	bq = bp
as:
	if l == 0 {
		goto at
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if br == cW {
		goto au
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = c0
av:
	if aA^base.B2i32(bs == -1) != 0 {
		goto g
	}
aw:
	c1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = c1 | 2
g:
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(b)+203)))
	if c2 < 0 {
		goto ax
	}
ay:
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(b)+215)))
	if c4 < 0 {
		goto az
	}
aA:
	m.G0 = b + 336
	m.StepsLeft = c
	return bq
C:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aK == bE {
		goto aB
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aK)))
	ab = bI
aC:
	bJ = base.B2i32(ab == -1)
	if ab == -1 {
		goto aD
	}
	aL = o
aE:
	d = aL
	ac = bJ
	goto D
aB:
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+36))
	m.StepsLeft = c - 1
	bH = m.T0[bG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	c = m.StepsLeft
	ab = bH
	goto aC
aD:
	aL = 0
	goto aE
b:
	goto Y
E:
	ad = 0
	if ac == ad {
		v = ad
		goto J
	}
	s = u
	l = ad
	goto b
F:
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+36))
	m.StepsLeft = c - 1
	bN = m.T0[bM].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	c = m.StepsLeft
	ae = bN
	goto G
H:
	af = 0
	goto I
K:
	h = bR
	goto L
M:
	if 0 < h {
		goto aF
	}
	ak = h << 1
	if ag < 0 {
		goto aG
	}
	bZ = ak & 126
	*(*uint8)(unsafe.Add(a, uint32(b)+203)) = uint8(bZ)
	aT = b + 192
aH:
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(aT+ak))) = uint8(b0)
aI:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aU = b1&2147483647 - 1
	z = int32(*(*int8)(unsafe.Add(a, uint32(b)+203)))
	b2 = base.B2i32(z < 0)
	if z < 0 {
		goto aJ
	}
	K = 10
aK:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if z < 0 {
		goto aL
	}
	al = z
aM:
	if uint32(al) < uint32(K) {
		goto aN
	}
	if z < 0 {
		goto aO
	}
	cb = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+203)) = uint8(cb)
	a1 = b + 192
aP:
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(a1+K))) = uint8(cc)
aQ:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ce = int32(*(*int8)(unsafe.Add(a, uint32(b)+203)))
	if ce < 0 {
		goto aR
	}
	ap = b + 192
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ap + h
	i = ap
	goto N
aF:
	f = b + 192
	if h != 0 {
		goto aT
	}
aU:
	goto aI
aV:
	m.StepsLeft = c - 1
	Fn608(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	bS = base.B2i32(w < 0)
	if w < 0 {
		goto aW
	}
	H = 10
aX:
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w < 0 {
		goto aY
	}
	q = w
aZ:
	if uint32(h) <= uint32(H-q) {
		goto a0
	}
	I = h + q
	if 2147483639 <= uint32(I) {
		goto aV
	}
	aP = H << 1
	if uint32(aP) < uint32(I) {
		goto a1
	}
	aQ = aP
a2:
	if 1073741811 < uint32(H) {
		goto a3
	}
	ah = aQ&2147483640 + 8
a4:
	m.StepsLeft = c - 1
	ai = Fn909(m, ah)
	a = m.M
	c = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if q != 0 {
		goto a5
	}
a6:
	if w < 0 {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ah | -2147483648
	J = I
	aj = ai
a9:
	if h != 0 {
		goto ba
	}
bb:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if bV < 0 {
		goto bc
	}
	bW = J & 127
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(bW)
bd:
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(J+aj))) = uint8(bX)
	goto aU
aW:
	H = aN&2147483647 - 1
	goto aX
aY:
	q = bT
	goto aZ
a0:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aN < 0 {
		goto be
	}
	aO = f
bf:
	J = h + q
	aj = aO
	goto a9
be:
	aO = bU
	goto bf
a1:
	aQ = I
	goto a2
a3:
	ah = 2147483640
	goto a4
a5:
	if w < 0 {
		goto bg
	}
	aS = f
bh:
	base.MemoryCopy(m, ai, aS, q)
	goto a6
bg:
	aS = aR
	goto bh
a7:
	m.StepsLeft = c - 1
	Fn1062(m, aR)
	a = m.M
	c = m.StepsLeft
	goto a8
ba:
	base.MemoryFill(m, q+aj, int32(0), h)
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	goto bd
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ak
	bY = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aT = bY
	goto aH
aJ:
	K = aU
	goto aK
aL:
	al = b3
	goto aM
aN:
	g = b + 192
	x = K - al
	if x != 0 {
		goto bi
	}
bj:
	goto aQ
bk:
	m.StepsLeft = c - 1
	Fn608(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	b4 = base.B2i32(y < 0)
	if y < 0 {
		goto bl
	}
	L = 10
bm:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y < 0 {
		goto bn
	}
	r = y
bo:
	if uint32(x) <= uint32(L-r) {
		goto bp
	}
	N = x + r
	if 2147483639 <= uint32(N) {
		goto bk
	}
	aX = L << 1
	if uint32(aX) < uint32(N) {
		goto bq
	}
	aY = aX
br:
	if 1073741811 < uint32(L) {
		goto bs
	}
	am = aY&2147483640 + 8
bt:
	m.StepsLeft = c - 1
	an = Fn909(m, am)
	a = m.M
	c = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if r != 0 {
		goto bu
	}
bv:
	if y < 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = am | -2147483648
	O = N
	ao = an
by:
	if x != 0 {
		goto bz
	}
bA:
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if b7 < 0 {
		goto bB
	}
	b8 = O & 127
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(b8)
bC:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(O+ao))) = uint8(b9)
	goto bj
bl:
	L = aV&2147483647 - 1
	goto bm
bn:
	r = b5
	goto bo
bp:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if aV < 0 {
		goto bD
	}
	aW = g
bE:
	O = x + r
	ao = aW
	goto by
bD:
	aW = b6
	goto bE
bq:
	aY = N
	goto br
bs:
	am = 2147483640
	goto bt
bu:
	if y < 0 {
		goto bF
	}
	a0 = g
bG:
	base.MemoryCopy(m, an, a0, r)
	goto bv
bF:
	a0 = aZ
	goto bG
bw:
	m.StepsLeft = c - 1
	Fn1062(m, aZ)
	a = m.M
	c = m.StepsLeft
	goto bx
bz:
	base.MemoryFill(m, r+ao, int32(0), x)
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	goto bC
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aU
	ca = *(*int32)(unsafe.Add(a, uint32(b)+192))
	a1 = ca
	goto aP
aR:
	ap = cd
	goto aS
O:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+36))
	m.StepsLeft = c - 1
	ci = m.T0[ch].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	a3 = ci
	goto P
Q:
	k = 1
	goto a
R:
	if a4 == 1 {
		k = P
		goto a
	}
	switch a5 {
	case 0, 2:
		goto bH
	default:
		k = P
		goto a
	}
S:
	k = 1
	goto a
bH:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if a6 == 46 {
		goto bI
	}
	if 9 < uint32((a6-48)&255) {
		s = i
		l = v
		goto b
	}
	k = 1
	goto a
bI:
	k = 1
	goto a
T:
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+40))
	m.StepsLeft = c - 1
	cr = m.T0[cq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	o = d
	u = i
	p = v
	aa = k
	goto e
bJ:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = b + 16
	if 159 < ar-as {
		at = as
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ar))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 4
	at = as
	goto f
Z:
	a9 = cs
	goto aa
ab:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if ct&1 != 0 {
		goto bJ
	}
	goto ac
ad:
	cw = m.G1
	Q = cw + 40
	cx = *(*int32)(unsafe.Add(a, uint32(Q)))
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = ba
	cy = base.AtomicLoad32_8u(m, int32(25946740), ba)
	if cy&1 != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	cz = Fn894(m, 25946740)
	a = m.M
	c = m.StepsLeft
	if cz == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	cA = Fn952(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = cA
	m.StepsLeft = c - 1
	Fn895(m, 25946740)
	a = m.M
	c = m.StepsLeft
h:
	bb = A + 12
	cB = m.G0
	j = cB - 128
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = -1
	m.StepsLeft = c - 1
	Fn1005(m, j, 0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	c6 = Fn1057(m, j, 0, 1)
	a = m.M
	c = m.StepsLeft
	if bb != 0 {
		goto bK
	}
bL:
	m.G0 = j + 128
	aB = base.F32_demote_f64(c6)
	bc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bc != 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	cG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if cG == au {
		V = aB
		goto d
	}
	aC = float32(0)
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	V = aC
	goto d
bK:
	cC = *(*int32)(unsafe.Add(a, uint32(j)+104))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cC + (s + (cD - cE))
	goto bL
bN:
	if bc != 68 {
		V = aB
		goto d
	}
	aC = aB
	goto i
bM:
	cF = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if cF == au {
		goto bN
	}
	aC = float32(0)
	goto i
ae:
	bd = cH
	goto af
ag:
	R = ax
	S = B
bO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(R)))
	cJ = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = cJ
	*(*int32)(unsafe.Add(a, uint32(S))) = cI
	be = 4
	bf = R + be
	bg = S - be
	if uint32(bf) < uint32(bg) {
		R = bf
		S = bg
		goto bO
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+215)))
	C = cK
	goto ah
ai:
	T = cL
	goto aj
ak:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if base.I32_extend8_s(C) < 0 {
		goto bP
	}
	bi = C & 255
bQ:
	U = T
	ay = bh
bR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if uint32((bj-1)&255) <= 125 {
		goto bS
	}
bT:
	bk = U + base.B2i32(1 < T+bi-U)
	bl = ay + 4
	if uint32(bl) < uint32(B) {
		U = bk
		ay = bl
		goto bR
	}
	bm = bk
	goto al
bP:
	bi = cN
	goto bQ
bS:
	cO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cO != bj {
		goto am
	}
	goto bT
an:
	aA = 1
	bq = 0
	goto as
ao:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+36))
	m.StepsLeft = c - 1
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	az = cT
	goto ap
aq:
	bp = 0
	goto ar
at:
	if aA != 0 {
		goto aw
	}
	goto g
au:
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+36))
	m.StepsLeft = c - 1
	cZ = m.T0[cY].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	c = m.StepsLeft
	bs = cZ
	goto av
ax:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	m.StepsLeft = c - 1
	Fn1062(m, c3)
	a = m.M
	c = m.StepsLeft
	goto ay
az:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.StepsLeft = c - 1
	Fn1062(m, c5)
	a = m.M
	c = m.StepsLeft
	goto aA
}
func Fn727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aC, br, b, e, C, aD, r, bs, D, bt, l, bu, aE, E, aF, aG int32
	var V, W, aH, aI, F, X, bv, bw, bx, by, bz, Y, bA, bB, n, s int32
	var o, Z, aJ, bC, bD, bE, bF, bG, aa, bH, aK, d, ab, ac, aL, bI int32
	var bJ, bK, bL, bM, ad, bN, ae, t, bO, bP, af, h, f, aM, u, bQ int32
	var G, bR, p, bS, aN, H, aO, aP, ag, ah, aQ, aR, I, ai, bT, bU int32
	var bV, aj, bW, bX, aS, bY, bZ, aT, y, b0, J, b1, ak, g, v, aU int32
	var w, b2, K, b3, q, b4, aV, L, aW, aX, al, am, aY, aZ, N, an int32
	var b5, b6, b7, b8, b9, a0, ca, cb, cc, ao, i, a1, cd, ce, cf, cg int32
	var ch, a2, ci, cj, ck, O, cl, a3, ap, a4, a5, j, a6, cm, cn, co int32
	var cp, x, k, cq, a7, a8, cr, aq, ar, cs, as, at, ct, z, cu, P int32
	var cv, a9, cw, cx, cy, ba, cz, cA, au, cB, av, bb, aw, A, Q, R int32
	var cC, cD, bc, bd, be, cE, B, cF, cG, S, bf, cH, bg, T, ax, bh int32
	var cI, bi, bj, bk, bl, cJ, bm, cK, cL, cM, cN, cO, ay, cP, bn, az int32
	var bo, bp, cQ, cR, cS, cT, cU, bq, cV, cW, cX, cY, cZ int32
	var aA, aB, U float64
	_, _, _, _, _, _ = bs, bQ, b0, b2, cp, cG
	aC = 0
	br = m.G0
	b = br - 336
	m.G0 = b
	m.StepsLeft = c - 1
	Fn725(m, b+204, l3, b+224, b+220, b+216)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	e = b + 192
	C = 10
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	bs = base.B2i32(r < 0)
	if r < 0 {
		goto j
	}
	D = 10
k:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if r < 0 {
		goto l
	}
	l = r
m:
	if uint32(C) <= uint32(D-l) {
		goto n
	}
	E = C + l
	if 2147483639 <= uint32(E) {
		goto o
	}
	aF = D << 1
	if uint32(aF) < uint32(E) {
		goto p
	}
	aG = aF
q:
	if 1073741811 < uint32(D) {
		goto r
	}
	V = aG&2147483640 + 8
s:
	m.StepsLeft = c - 1
	W = Fn909(m, V)
	a = m.M
	c = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != 0 {
		goto t
	}
u:
	if r < 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V | -2147483648
	F = E
	X = W
x:
	base.MemoryFill(m, l+X, int32(0), C)
	bv = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if bv < 0 {
		goto y
	}
	bw = F & 127
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(bw)
z:
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(F+X))) = uint8(bx)
	by = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bz = int32(*(*int8)(unsafe.Add(a, uint32(b)+203)))
	if bz < 0 {
		goto A
	}
	Y = e
B:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(bA)
	bB = 69
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(bB)
	n = l1
	s = Y
	o = l2
	Z = aC
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n != 0 {
		goto C
	}
	d = 0
	ab = 1
D:
	if o == 0 {
		goto E
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aL == bI {
		goto F
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aL)))
	ad = bM
G:
	bN = base.B2i32(ad == -1)
	if ad == -1 {
		goto H
	}
	ae = o
I:
	if bN == ab {
		x = s
		k = ae
		goto b
	}
	t = ae
J:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+196))
	af = int32(*(*int8)(unsafe.Add(a, uint32(b)+203)))
	if af < 0 {
		goto K
	}
	h = af
L:
	if bO == s+h {
		goto M
	}
	i = s
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a1 == cd {
		goto O
	}
	ch = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = ch
P:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+220))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+216))
	m.StepsLeft = c - 1
	ck = Fn726(m, a2, b+7, b+6, i, b+188, ci, cj, b+204, b+16, b+12, b+8, b+224)
	a = m.M
	c = m.StepsLeft
	if ck != 0 {
		x = i
		k = t
		goto b
	}
	if Z != 0 {
		goto Q
	}
	O = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+188))
	a3 = cl - i
	if a3 <= O {
		j = O
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	a4 = ap - 43
	switch a4 {
	case 0, 2:
		goto R
	default:
	}
	if ap == 46 {
		goto S
	}
	if 10 <= uint32((ap-48)&255) {
		x = i
		k = t
		goto b
	}
	j = 1
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a6 == cm {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a6 + 4
	n = d
	s = i
	o = t
	Z = j
	goto e
o:
	m.StepsLeft = c - 1
	Fn608(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	D = aD&2147483647 - 1
	goto k
l:
	l = bt
	goto m
n:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if aD < 0 {
		goto U
	}
	aE = e
V:
	F = C + l
	X = aE
	goto x
U:
	aE = bu
	goto V
p:
	aG = E
	goto q
r:
	V = 2147483640
	goto s
t:
	if r < 0 {
		goto W
	}
	aI = e
X:
	base.MemoryCopy(m, W, aI, l)
	goto u
W:
	aI = aH
	goto X
v:
	m.StepsLeft = c - 1
	Fn1062(m, aH)
	a = m.M
	c = m.StepsLeft
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	goto z
A:
	Y = by
	goto B
Y:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+208))
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(b)+215)))
	if a7 < 0 {
		goto Z
	}
	a8 = a7
aa:
	if a8 != 0 {
		goto ab
	}
ac:
	as = b + 16
f:
	at = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ct = m.G0
	z = ct - 16
	m.G0 = z
	if x != at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	U = float64(0)
d:
	m.G0 = z + 16
	*(*float64)(unsafe.Add(a, uint32(l5))) = U
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if au-as < 5 {
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+208))
	av = int32(*(*int8)(unsafe.Add(a, uint32(b)+215)))
	if av < 0 {
		goto ae
	}
	bb = av
af:
	if bb == 0 {
		goto c
	}
	aw = b + 16
	A = au - 4
	if base.B2i32(aw == au)|base.B2i32(uint32(A) <= uint32(aw)) == 0 {
		goto ag
	}
	B = av
ah:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+204))
	cG = base.B2i32(base.I32_extend8_s(B) < 0)
	if base.I32_extend8_s(B) < 0 {
		goto ai
	}
	S = b + 204
aj:
	bf = b + 16
	if uint32(bf) < uint32(A) {
		goto ak
	}
	bk = S
al:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if 125 < uint32((bl-1)&255) {
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(cJ-1) < uint32(bl) {
		goto c
	}
am:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
c:
	if d == 0 {
		goto an
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bm == cK {
		goto ao
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bm)))
	ay = cO
ap:
	cP = base.B2i32(ay == -1)
	if ay == -1 {
		goto aq
	}
	bn = d
ar:
	az = cP
	bo = bn
as:
	if k == 0 {
		goto at
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bp == cQ {
		goto au
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = cU
av:
	if az^base.B2i32(bq == -1) != 0 {
		goto g
	}
aw:
	cV = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = cV | 2
g:
	cW = int32(*(*int8)(unsafe.Add(a, uint32(b)+203)))
	if cW < 0 {
		goto ax
	}
ay:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(b)+215)))
	if cY < 0 {
		goto az
	}
aA:
	m.G0 = b + 336
	m.StepsLeft = c
	return bo
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aJ == bC {
		goto aB
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aa = bG
aC:
	bH = base.B2i32(aa == -1)
	if aa == -1 {
		goto aD
	}
	aK = n
aE:
	d = aK
	ab = bH
	goto D
aB:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+36))
	m.StepsLeft = c - 1
	bF = m.T0[bE].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	c = m.StepsLeft
	aa = bF
	goto aC
aD:
	aK = 0
	goto aE
b:
	goto Y
E:
	ac = 0
	if ab == ac {
		t = ac
		goto J
	}
	x = s
	k = ac
	goto b
F:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+36))
	m.StepsLeft = c - 1
	bL = m.T0[bK].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	c = m.StepsLeft
	ad = bL
	goto G
H:
	ae = 0
	goto I
K:
	h = bP
	goto L
M:
	if 0 < h {
		goto aF
	}
	aj = h << 1
	if af < 0 {
		goto aG
	}
	bX = aj & 126
	*(*uint8)(unsafe.Add(a, uint32(b)+203)) = uint8(bX)
	aS = b + 192
aH:
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+aj))) = uint8(bY)
aI:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aT = bZ&2147483647 - 1
	y = int32(*(*int8)(unsafe.Add(a, uint32(b)+203)))
	b0 = base.B2i32(y < 0)
	if y < 0 {
		goto aJ
	}
	J = 10
aK:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if y < 0 {
		goto aL
	}
	ak = y
aM:
	if uint32(ak) < uint32(J) {
		goto aN
	}
	if y < 0 {
		goto aO
	}
	b9 = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+203)) = uint8(b9)
	a0 = b + 192
aP:
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+J))) = uint8(ca)
aQ:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+192))
	cc = int32(*(*int8)(unsafe.Add(a, uint32(b)+203)))
	if cc < 0 {
		goto aR
	}
	ao = b + 192
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ao + h
	i = ao
	goto N
aF:
	f = b + 192
	if h != 0 {
		goto aT
	}
aU:
	goto aI
aV:
	m.StepsLeft = c - 1
	Fn608(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	bQ = base.B2i32(u < 0)
	if u < 0 {
		goto aW
	}
	G = 10
aX:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if u < 0 {
		goto aY
	}
	p = u
aZ:
	if uint32(h) <= uint32(G-p) {
		goto a0
	}
	H = h + p
	if 2147483639 <= uint32(H) {
		goto aV
	}
	aO = G << 1
	if uint32(aO) < uint32(H) {
		goto a1
	}
	aP = aO
a2:
	if 1073741811 < uint32(G) {
		goto a3
	}
	ag = aP&2147483640 + 8
a4:
	m.StepsLeft = c - 1
	ah = Fn909(m, ag)
	a = m.M
	c = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if p != 0 {
		goto a5
	}
a6:
	if u < 0 {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ag | -2147483648
	I = H
	ai = ah
a9:
	if h != 0 {
		goto ba
	}
bb:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if bT < 0 {
		goto bc
	}
	bU = I & 127
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(bU)
bd:
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(I+ai))) = uint8(bV)
	goto aU
aW:
	G = aM&2147483647 - 1
	goto aX
aY:
	p = bR
	goto aZ
a0:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM < 0 {
		goto be
	}
	aN = f
bf:
	I = h + p
	ai = aN
	goto a9
be:
	aN = bS
	goto bf
a1:
	aP = H
	goto a2
a3:
	ag = 2147483640
	goto a4
a5:
	if u < 0 {
		goto bg
	}
	aR = f
bh:
	base.MemoryCopy(m, ah, aR, p)
	goto a6
bg:
	aR = aQ
	goto bh
a7:
	m.StepsLeft = c - 1
	Fn1062(m, aQ)
	a = m.M
	c = m.StepsLeft
	goto a8
ba:
	base.MemoryFill(m, p+ai, int32(0), h)
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	goto bd
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aj
	bW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aS = bW
	goto aH
aJ:
	J = aT
	goto aK
aL:
	ak = b1
	goto aM
aN:
	g = b + 192
	v = J - ak
	if v != 0 {
		goto bi
	}
bj:
	goto aQ
bk:
	m.StepsLeft = c - 1
	Fn608(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	b2 = base.B2i32(w < 0)
	if w < 0 {
		goto bl
	}
	K = 10
bm:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w < 0 {
		goto bn
	}
	q = w
bo:
	if uint32(v) <= uint32(K-q) {
		goto bp
	}
	L = v + q
	if 2147483639 <= uint32(L) {
		goto bk
	}
	aW = K << 1
	if uint32(aW) < uint32(L) {
		goto bq
	}
	aX = aW
br:
	if 1073741811 < uint32(K) {
		goto bs
	}
	al = aX&2147483640 + 8
bt:
	m.StepsLeft = c - 1
	am = Fn909(m, al)
	a = m.M
	c = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if q != 0 {
		goto bu
	}
bv:
	if w < 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = al | -2147483648
	N = L
	an = am
by:
	if v != 0 {
		goto bz
	}
bA:
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if b5 < 0 {
		goto bB
	}
	b6 = N & 127
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(b6)
bC:
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(N+an))) = uint8(b7)
	goto bj
bl:
	K = aU&2147483647 - 1
	goto bm
bn:
	q = b3
	goto bo
bp:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if aU < 0 {
		goto bD
	}
	aV = g
bE:
	N = v + q
	an = aV
	goto by
bD:
	aV = b4
	goto bE
bq:
	aX = L
	goto br
bs:
	al = 2147483640
	goto bt
bu:
	if w < 0 {
		goto bF
	}
	aZ = g
bG:
	base.MemoryCopy(m, am, aZ, q)
	goto bv
bF:
	aZ = aY
	goto bG
bw:
	m.StepsLeft = c - 1
	Fn1062(m, aY)
	a = m.M
	c = m.StepsLeft
	goto bx
bz:
	base.MemoryFill(m, q+an, int32(0), v)
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	goto bC
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aT
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	a0 = b8
	goto aP
aR:
	ao = cb
	goto aS
O:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+36))
	m.StepsLeft = c - 1
	cg = m.T0[cf].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	a2 = cg
	goto P
Q:
	j = 1
	goto a
R:
	if a3 == 1 {
		j = O
		goto a
	}
	switch a4 {
	case 0, 2:
		goto bH
	default:
		j = O
		goto a
	}
S:
	j = 1
	goto a
bH:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if a5 == 46 {
		goto bI
	}
	if 9 < uint32((a5-48)&255) {
		x = i
		k = t
		goto b
	}
	j = 1
	goto a
bI:
	j = 1
	goto a
T:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+40))
	m.StepsLeft = c - 1
	cp = m.T0[co].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	n = d
	s = i
	o = t
	Z = j
	goto e
bJ:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = b + 16
	if 159 < aq-ar {
		as = ar
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aq))) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 4
	as = ar
	goto f
Z:
	a8 = cq
	goto aa
ab:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if cr&1 != 0 {
		goto bJ
	}
	goto ac
ad:
	cu = m.G1
	P = cu + 40
	cv = *(*int32)(unsafe.Add(a, uint32(P)))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = a9
	cw = base.AtomicLoad32_8u(m, int32(25946740), a9)
	if cw&1 != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	cx = Fn894(m, 25946740)
	a = m.M
	c = m.StepsLeft
	if cx == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	cy = Fn952(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = cy
	m.StepsLeft = c - 1
	Fn895(m, 25946740)
	a = m.M
	c = m.StepsLeft
h:
	m.StepsLeft = c - 1
	aA = Fn1059(m, x, z+12)
	a = m.M
	c = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(P)))
	if ba != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cv
	cA = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if cA == at {
		U = aA
		goto d
	}
	aB = float64(0)
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	U = aB
	goto d
bL:
	if ba != 68 {
		U = aA
		goto d
	}
	aB = aA
	goto i
bK:
	cz = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if cz == at {
		goto bL
	}
	aB = float64(0)
	goto i
ae:
	bb = cB
	goto af
ag:
	Q = aw
	R = A
bM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Q)))
	cD = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = cD
	*(*int32)(unsafe.Add(a, uint32(R))) = cC
	bc = 4
	bd = Q + bc
	be = R - bc
	if uint32(bd) < uint32(be) {
		Q = bd
		R = be
		goto bM
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+215)))
	B = cE
	goto ah
ai:
	S = cF
	goto aj
ak:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if base.I32_extend8_s(B) < 0 {
		goto bN
	}
	bg = B & 255
bO:
	T = S
	ax = bf
bP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if uint32((bh-1)&255) <= 125 {
		goto bQ
	}
bR:
	bi = T + base.B2i32(1 < S+bg-T)
	bj = ax + 4
	if uint32(bj) < uint32(A) {
		T = bi
		ax = bj
		goto bP
	}
	bk = bi
	goto al
bN:
	bg = cH
	goto bO
bQ:
	cI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cI != bh {
		goto am
	}
	goto bR
an:
	az = 1
	bo = 0
	goto as
ao:
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+36))
	m.StepsLeft = c - 1
	cN = m.T0[cM].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	ay = cN
	goto ap
aq:
	bn = 0
	goto ar
at:
	if az != 0 {
		goto aw
	}
	goto g
au:
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+36))
	m.StepsLeft = c - 1
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	c = m.StepsLeft
	bq = cT
	goto av
ax:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	m.StepsLeft = c - 1
	Fn1062(m, cX)
	a = m.M
	c = m.StepsLeft
	goto ay
az:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.StepsLeft = c - 1
	Fn1062(m, cZ)
	a = m.M
	c = m.StepsLeft
	goto aA
}
func Fn1156(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a6, b, a7, D, a8, T, v, E, U, a9, V, W, ba, f, q, w int32
	var F, X, Y, G, bb, r, Z, aa, H, bc, x, ab, bd, ac, be, I int32
	var ad, bf, ae, af, ag, J, bg, ah, bh, ai, aj, ak, al, l, bi, bj int32
	var bk, am, an, ao, bl, ap, aq, bm, K, bn, bo, bp, ar, bq, br, bs int32
	var bt, as, bu, n, bv, at, bw, bx, by, bz, bA, bB, au, y, bC, bD int32
	var av, g, d, L, bE, aw, bF, bG, ax, s, bH, bI, ay, bJ, az, bK int32
	var bL, bM, aA, z, i, e, bN, bO, bP, aB, N, A, aC, aD, aE, O int32
	var P, bQ, aF, bR, bS, bT, aG, aH, bU, bV, h, o, bW, bX, bY, bZ int32
	var aI, b0, b1, b2, b3, b4, b5, aJ, aK, aL, aM, b6, aN, B, b7, b8 int32
	var b9, aO, ca, cb, cc, cd, aP, ce, cf, cg, aQ, C, ch, ci, cj, aR int32
	var ck, cl, cm, cn, aS, co, cp, cq, Q, aT, cr, cs, ct, cu, t, cv int32
	var aU, aV, cw, aW, cx, cy, cz, j, cA, cB, p, cC, aX, aY, aZ, u int32
	var cD, k, a0, a1, a2, cE, cF int32
	var a3, cG, a4, R, S, a5 int64
	a6 = m.G0
	b = a6 - 176
	m.G0 = b
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l0
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a7
	T = *(*int32)(unsafe.Add(a, uint32(l0)+1164))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+1168))
	if v == 0 {
		goto h
	}
	E = T
	U = v << 2
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a9 != D {
		goto q
	}
	aq = 1
r:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 80
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25954168
	bm = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(bm)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	K = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 | 1
	if aq != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 9
	bp = 91
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(bp)
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(ar)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs == 25358736 {
		goto t
	}
	as = 0
	m.StepsLeft = c - 1
	bu = Fn1138(m, l0, l1, b+32)
	a = m.M
	c = m.StepsLeft
	if bu == as {
		p = as
		goto i
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	a4 = cG
u:
	n = b + 44
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 52
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv
	if base.B2i32(a4 == 0) == 0 {
		goto v
	}
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ch == 1 {
		goto x
	}
	if aQ == C {
		goto y
	}
	aS = C
z:
	co = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cp = 93
	*(*uint16)(unsafe.Add(a, uint32(co+aS<<1))) = uint16(cp)
A:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q = cq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if aT == Q {
		goto B
	}
	if 1073741823 <= uint32(Q-aT) {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cx == 1 {
		goto D
	}
	m.StepsLeft = c - 1
	cz = Fn5138(m, b+40, aW, 0)
	a = m.M
	c = m.StepsLeft
	j = cz
c:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	p = j
i:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	switch cC - 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		u = p
	}
e:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	if cD != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+1168))
	if 2 <= uint32(a0) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k)+1168)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+1164))
	a2 = k + 1176
	if a1 == a2 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, a1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+1172)) = 8
	*(*int32)(unsafe.Add(a, uint32(k)+1164)) = a2
f:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	m.G0 = b + 176
	m.StepsLeft = c
	return u
h:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+1172))
	if ba == v {
		goto H
	}
	am = T
	an = v
	ao = D
I:
	*(*int32)(unsafe.Add(a, uint32(am+an<<2))) = ao
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+1168))
	*(*int32)(unsafe.Add(a, uint32(l0)+1168)) = bl + 1
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(ap)
	aq = ap
	goto r
q:
	V = 4
	W = U - V
	if W != 0 {
		E = E + V
		U = W
		goto p
	}
	goto h
H:
	f = l0 + 1160
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q == l0+1176 {
		r = 16
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if w == 0 {
		goto J
	}
	if 268435455 < uint32(w) {
		goto K
	}
	F = 1
	X = 3
	Y = w << (uint(X) % 32)
	r = w<<(uint(F)%32) | base.B2i32(uint32(X) < uint32(F<<(uint(0-base.I32_clz(Y-F))%32)-Y))
j:
	if l0+1176 == q {
		goto L
	}
	af = r << 2
	m.StepsLeft = c - 1
	ag = Fn1064(m, q, af)
	a = m.M
	c = m.StepsLeft
	if ag != 0 {
		aj = ag
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J&1 == 0 {
		goto M
	}
	ah = J & -2
	bh = *(*int32)(unsafe.Add(a, uint32(ah)+112))
	m.StepsLeft = c - 1
	ai = Fn5610(m, bh, 2, af, q, ah)
	a = m.M
	c = m.StepsLeft
	if ai != 0 {
		aj = ai
		goto k
	}
	l = 0
d:
	if l == 0 {
		goto N
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+1168))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+1164))
	am = bk
	an = bi
	ao = bj
	goto I
K:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if G&1 != 0 {
		goto O
	}
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+74)) = uint8(bb)
	l = 0
	goto d
J:
	r = 1
	goto j
O:
	m.StepsLeft = c - 1
	Fn6732(m, G&-2)
	a = m.M
	c = m.StepsLeft
	l = 0
	goto d
l:
	l = al
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ak
	al = 1
	goto l
L:
	Z = r << 2
	m.StepsLeft = c - 1
	aa = Fn1061(m, Z)
	a = m.M
	c = m.StepsLeft
	if aa == 0 {
		goto P
	}
	I = aa
	ad = q
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = bf << 2
	if ae != 0 {
		goto R
	}
S:
	ak = I
	goto m
P:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H&1 == 0 {
		goto T
	}
	x = 0
	ab = H & -2
	bd = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	m.StepsLeft = c - 1
	ac = Fn5610(m, bd, x, Z, x, ab)
	a = m.M
	c = m.StepsLeft
	if ac == x {
		al = x
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = ac
	ad = be
	goto Q
T:
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+73)) = uint8(bc)
	l = 0
	goto d
R:
	base.MemoryCopy(m, I, ad, ae)
	goto S
k:
	ak = aj
	goto m
M:
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+73)) = uint8(bg)
	l = 0
	goto d
N:
	u = 0
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 10
	bn = 23899
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(bn)
	m.StepsLeft = c - 1
	bo = Fn5137(m, b+40, l0, 0)
	a = m.M
	c = m.StepsLeft
	p = bo
	goto i
t:
	bt = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(bt-4))))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = a3
	goto u
a:
	j = 0
	goto c
U:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
v:
	at = b + 24
	R = 0
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if bw != 0 {
		goto W
	}
X:
	m.StepsLeft = c - 1
	by = Fn1139(m, l0, l1, l1, R, b+15, at)
	a = m.M
	c = m.StepsLeft
	if by == 0 {
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if bz == 1 {
		goto Y
	}
	m.StepsLeft = c - 1
	au = Fn6046(m, l0, at)
	a = m.M
	c = m.StepsLeft
	if au == 0 {
		goto a
	}
	y = au
Z:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bC&16 == 0 {
		goto aa
	}
	g = y
ab:
	d = b + 40
	L = b + 44
	bE = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if bE != 1 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw&1024 != 0 {
		goto ac
	}
	m.StepsLeft = c - 1
	bL = Fn5134(m, d)
	a = m.M
	c = m.StepsLeft
	if bL != 0 {
		goto n
	}
	h = 0
b:
	if h == 0 {
		goto a
	}
	S = R + 1
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if S != a5 {
		goto ad
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if b6 != 1 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b7 == 1 {
		goto ae
	}
	if B == aN {
		goto af
	}
	aP = B
ag:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cf = 44
	*(*uint16)(unsafe.Add(a, uint32(ce+aP<<1))) = uint16(cf)
ah:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg + 1
g:
	if uint64(S) < uint64(a5) {
		R = S
		goto V
	}
	goto w
W:
	m.StepsLeft = c - 1
	bx = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if bx == 0 {
		goto a
	}
	goto X
Y:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[6])))
	y = bB
	goto Z
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	av = Fn5955(m, y, bD)
	a = m.M
	c = m.StepsLeft
	if av == 0 {
		goto a
	}
	g = av
	goto ab
n:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if aA&64 != 0 {
		goto ai
	}
	z = bM
aj:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aA&1024 != 0 {
		goto ak
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(bR) < uint32(e+i) {
		goto al
	}
	aG = i
am:
	aH = e << 1
	if aH != 0 {
		goto an
	}
ao:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bV + e
ap:
	h = 1
	goto b
ac:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(bG) < uint32(ax+s) {
		goto aq
	}
	ay = ax
ar:
	if s != 0 {
		goto as
	}
at:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bK + s
	h = 1
	goto b
aq:
	m.StepsLeft = c - 1
	bH = Fn1105(m, L, s)
	a = m.M
	c = m.StepsLeft
	if bH != 0 {
		bI = *(*int32)(unsafe.Add(a, uint32(d)+16))
		ay = bI
		goto ar
	}
	h = 0
	goto b
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aw&64 != 0 {
		goto au
	}
	az = bF
av:
	base.MemoryCopy(m, bJ+ay, az, s)
	goto at
au:
	az = g + 8
	goto av
ai:
	z = g + 8
	goto aj
aw:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(bN-i) < uint32(e) {
		goto ax
	}
	aB = i
ay:
	N = aB + e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = N
	if uint32(N) < uint32(i) {
		goto aw
	}
	if z != 0 {
		goto az
	}
	A = 1
aA:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aC != 0 {
		goto aB
	}
	aD = 2
aC:
	aE = i<<1 + aD
	if uint32(e) <= 15 {
		goto aD
	}
	m.StepsLeft = c - 1
	Fn315(m, A, e, aE, N-i)
	a = m.M
	c = m.StepsLeft
	h = 1
	goto b
ax:
	m.StepsLeft = c - 1
	bO = Fn1106(m, L, e)
	a = m.M
	c = m.StepsLeft
	if bO != 0 {
		bP = *(*int32)(unsafe.Add(a, uint32(d)+16))
		aB = bP
		goto ay
	}
	h = 0
	goto b
az:
	A = z
	goto aA
aB:
	aD = aC
	goto aC
aD:
	if e == 0 {
		goto aE
	}
	O = aE
	P = A
aF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(bQ)
	aF = P + 1
	if uint32(aF) < uint32(A+e) {
		O = O + 2
		P = aF
		goto aF
	}
	goto ap
aE:
	h = 1
	goto b
al:
	m.StepsLeft = c - 1
	bS = Fn1106(m, L, e)
	a = m.M
	c = m.StepsLeft
	if bS != 0 {
		bT = *(*int32)(unsafe.Add(a, uint32(d)+16))
		aG = bT
		goto am
	}
	h = 0
	goto b
an:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, bU+aG<<1, z, aH)
	goto ao
ad:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bW == 1 {
		goto aG
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(b3-o) <= 1 {
		goto aH
	}
	aJ = o
aI:
	aK = aJ + 2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	if uint32(aK) < uint32(o) {
		goto U
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aL != 0 {
		goto aJ
	}
	aM = 2
aK:
	*(*int32)(unsafe.Add(a, uint32(o<<1+aM))) = 2097196
	goto g
aG:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(bX) < uint32(o+2) {
		goto aL
	}
	aI = o
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b1 = 8236
	*(*uint16)(unsafe.Add(a, uint32(aI+b0))) = uint16(b1)
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2 + 2
	goto g
aL:
	m.StepsLeft = c - 1
	bY = Fn1105(m, n, 2)
	a = m.M
	c = m.StepsLeft
	if bY == 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aI = bZ
	goto aM
aH:
	m.StepsLeft = c - 1
	b4 = Fn1106(m, n, 2)
	a = m.M
	c = m.StepsLeft
	if b4 == 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJ = b5
	goto aI
aJ:
	aM = aL
	goto aK
ae:
	if B == aN {
		goto aN
	}
	aO = B
aO:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cb = 44
	*(*uint8)(unsafe.Add(a, uint32(aO+ca))) = uint8(cb)
	goto ah
aN:
	m.StepsLeft = c - 1
	b8 = Fn1105(m, n, 1)
	a = m.M
	c = m.StepsLeft
	if b8 == 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aO = b9
	goto aO
af:
	m.StepsLeft = c - 1
	cc = Fn1106(m, n, 1)
	a = m.M
	c = m.StepsLeft
	if cc == 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aP = cd
	goto ag
x:
	if aQ == C {
		goto aP
	}
	aR = C
aQ:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cl = 93
	*(*uint8)(unsafe.Add(a, uint32(aR+ck))) = uint8(cl)
	goto A
aP:
	m.StepsLeft = c - 1
	ci = Fn1105(m, n, 1)
	a = m.M
	c = m.StepsLeft
	if ci != 0 {
		cj = *(*int32)(unsafe.Add(a, uint32(b)+56))
		aR = cj
		goto aQ
	}
	j = 0
	goto c
y:
	m.StepsLeft = c - 1
	cm = Fn1106(m, n, 1)
	a = m.M
	c = m.StepsLeft
	if cm != 0 {
		cn = *(*int32)(unsafe.Add(a, uint32(b)+56))
		aS = cn
		goto z
	}
	j = 0
	goto c
B:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+112))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[7])))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+448))
	j = cu
	goto c
C:
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+160))
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(t)+160)) = cv + aU
	aV = 0
	m.StepsLeft = c - 1
	Fn11038(m, t, 129, aV, aU)
	a = m.M
	c = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(t)+160))
	*(*int32)(unsafe.Add(a, uint32(t)+160)) = cw - 1
	j = aV
	goto c
D:
	m.StepsLeft = c - 1
	cy = Fn5137(m, b+40, aW, 0)
	a = m.M
	c = m.StepsLeft
	j = cy
	goto c
o:
	m.StepsLeft = c - 1
	Fn1062(m, aZ)
	a = m.M
	c = m.StepsLeft
	u = p
	goto e
F:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aY == K {
		u = p
		goto e
	}
	aZ = aY
	goto o
E:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aX != K {
		aZ = aX
		goto o
	}
	u = p
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(k)+1168)) = a0 - 1
	goto f
}
func Fn1501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, s, K, aw, ax, ay, az, aA, f, L, aB, N, aC, aD, aE int32
	var aF, aG, aH, d, A, aI, O, aJ, P, Q, aK, aL, R, S, aM, aN int32
	var h, e, aO, aP, aQ, T, aR, aS, aT, aU, g, aV, B, aW, U, C int32
	var V, aX, W, aY, X, aZ, i, t, a0, a1, Y, Z, aa int32
	var o, a2, k, u, v, w, ab, a3, x, ac, ad, ae, af, ag, ah, D int64
	var p, ai, aj, ak, al, am, an, l int64
	var n, ao, ap, aq, a4, y, E, F, G, ar, H, as, I, at, q, au float64
	var z, av, r, J float64
	j = m.G0
	c = j + -64
	m.G0 = c
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o&-4294967296 != -498216206336 {
		k = o
		goto d
	}
	s = base.I32_wrap_i64(o)
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 25361976 {
		goto n
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if ay&48 != 0 {
		k = o
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if aA != 25437567 {
		k = o
		goto d
	}
	f = s
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if aB&48 != 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aC != 25437567 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+672))
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aE == aG {
		goto r
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if aH != 0 {
		h = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d == 0 {
		h = d
		goto b
	}
	A = d & -1048576
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if aI != 0 {
		h = d
		goto b
	}
	O = A - -64
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O+int32(uint32(d)>>6)&16380-256)))))
	P = int32(uint32(d) >> 3)
	if int32(uint32(aJ)>>(uint(P)%32))&1 != 0 {
		h = d
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(A)+32))
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)+8))))
	if aK != 0 {
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if aL == 1 {
		h = d
		goto b
	}
	R = 1
	S = P&131071 + R
	aM = 0
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O+int32(uint32(S)>>3)&32764-256)))))
	if int32(uint32(aN)>>(uint(S)%32))&R == aM {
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
		goto t
	}
u:
	if e == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ == 25361976 {
		B = e
		goto g
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k = a2
d:
	if 18446743528248705024 <= uint64(k) {
		goto w
	}
	T = 0
x:
	switch T {
	case 0, 2:
		g = 8463970
		goto a
	default:
	case 4:
		goto y
	case 6:
		goto z
	case 8:
		goto A
	case 10:
		goto B
	case 12:
		goto C
	case 13:
		goto D
	case 14:
		goto E
	case 15:
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	m.G0 = c - -64
	m.StepsLeft = b
	return Y
g:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + 12
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = B
	U = 16
	n = *(*float64)(unsafe.Add(a, uint32(B+U)))
	if l1 != 0 {
		goto G
	}
	C = 8637704
H:
	u = *(*int64)(unsafe.Add(a, uint32(C)))
	if uint64(u) <= 18446743536838639615 {
		goto I
	}
	V = 0
	m.StepsLeft = b - 1
	aX = Fn1672(m, l0, C, j+-24)
	a = m.M
	b = m.StepsLeft
	if aX == V {
		t = V
		goto e
	}
J:
	if uint32(l1) <= 1 {
		goto i
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if uint64(v) <= 18446743536838639615 {
		goto K
	}
	W = 0
	m.StepsLeft = b - 1
	aY = Fn1672(m, l0, l2+24, j+-32)
	a = m.M
	b = m.StepsLeft
	if aY == W {
		t = W
		goto e
	}
L:
	if l1 == 2 {
		goto M
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	if uint64(w) <= 18446743536838639615 {
		goto N
	}
	X = 0
	m.StepsLeft = b - 1
	aZ = Fn1672(m, l0, l2+32, j+-40)
	a = m.M
	b = m.StepsLeft
	if aZ == X {
		t = X
		goto e
	}
i:
	if base.F64_eq(n, n) != 0 {
		goto O
	}
P:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
Q:
	t = 1
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Y = t
	Z = a0
	aa = a1
	goto h
j:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + -12
	Y = 0
	Z = aV
	aa = l0 + 12
	goto h
n:
	B = s
	goto g
p:
	e = f
	goto c
q:
	e = f
	goto c
r:
	e = f
	goto c
s:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	e = d
	goto c
t:
	if f != e {
		f = e
		goto o
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto j
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8444982
	*(*int32)(unsafe.Add(a, uint32(c))) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 2)
	a = m.M
	b = m.StepsLeft
	goto j
A:
	g = 8477382
	goto a
B:
	g = 8534366
	goto a
C:
	aR = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	g = aU
	goto a
D:
	g = 8411591
	goto a
F:
	g = 8479425
	goto a
E:
	g = 8493787
	goto a
y:
	g = 8480040
	goto a
z:
	g = 8529440
	goto a
w:
	T = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto x
G:
	C = l2 + U
	goto H
I:
	if uint64(u) < 18446743528248705024 {
		goto R
	}
	ao = base.F64_convert_i32_s(base.I32_wrap_i64(u))
S:
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ao
	goto J
R:
	ao = base.F64_reinterpret_i64(u)
	goto S
k:
	ai = 86400000
	aj = base.I64_div_s(p, ai)
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(y)&9223372036854775807) {
		q = math.Float64frombits(uint64(0x7ff8000000000000))
		goto f
	}
	E = *(*float64)(unsafe.Add(a, uint32(c)+40))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(E)&9223372036854775807) {
		q = math.Float64frombits(uint64(0x7ff8000000000000))
		goto f
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+32))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(F)&9223372036854775807) {
		q = math.Float64frombits(uint64(0x7ff8000000000000))
		goto f
	}
	G = float64(0)
	if base.F64_eq(y, G) != 0 {
		goto T
	}
	ar = base.F64_add(base.F64_trunc(y), G)
U:
	H = float64(0)
	if base.F64_eq(F, H) != 0 {
		goto V
	}
	as = base.F64_mul(base.F64_add(base.F64_trunc(F), H), float64(1000))
W:
	I = float64(0)
	if base.F64_eq(E, I) != 0 {
		goto X
	}
	at = base.F64_mul(base.F64_add(base.F64_trunc(E), I), float64(60000))
Y:
	ak = 3600000
	al = base.I64_div_s(p, ak)
	am = 63
	an = base.I64_rem_s((p-al*ak)>>(uint(am)%64)+al, int64(24))
	q = base.F64_add(ar, base.F64_add(as, base.F64_add(at, base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64(an>>(uint(am)%64))&24+base.I32_wrap_i64(an)), float64(3.6e+06)))))
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)+60))
	l = -523986010112
	*(*int64)(unsafe.Add(a, uint32(i+72))) = l
	*(*int64)(unsafe.Add(a, uint32(i - -64))) = l
	*(*int64)(unsafe.Add(a, uint32(i+56))) = l
	*(*int64)(unsafe.Add(a, uint32(i+48))) = l
	*(*int64)(unsafe.Add(a, uint32(i+40))) = l
	*(*int64)(unsafe.Add(a, uint32(i+32))) = l
	au = math.Float64frombits(uint64(0x7ff8000000000000))
	if uint64(base.I64_reinterpret_f64(q)&9223372036854775807) < 9218868437227405312 {
		goto Z
	}
	z = au
aa:
	if base.F64_le(base.F64_abs(z), float64(8.64e+15)) == 0 {
		r = math.Float64frombits(uint64(0xffffffffffffffff))
		goto l
	}
	av = float64(0)
	if base.F64_eq(z, av) != 0 {
		r = av
		goto l
	}
	r = base.F64_add(base.F64_trunc(z), float64(0))
l:
	if base.F64_ne(r, r) != 0 {
		goto ab
	}
	J = r
ac:
	*(*float64)(unsafe.Add(a, uint32(i+16))) = J
	*(*float64)(unsafe.Add(a, uint32(l2))) = J
	goto Q
ad:
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	p = x
	y = a4
	goto k
m:
	p = ah
	y = base.F64_convert_i32_s(base.I32_wrap_i64(D) + base.I32_wrap_i64(D>>63)&1000)
	goto k
O:
	x = base.I64_trunc_sat_f64_s(n)
	if 1 < uint32(l1) {
		goto ad
	}
	ac = 1000
	ad = base.I64_div_s(x, ac)
	ae = x - ad*ac
	af = 63
	ag = base.I64_rem_s(ae>>(uint(af)%64)+ad, int64(60))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_s(base.I32_wrap_i64(ag>>(uint(af)%64))&60 + base.I32_wrap_i64(ag))
	ah = x
	D = ae
	goto m
M:
	if base.F64_ne(n, n) != 0 {
		goto P
	}
	ab = base.I64_trunc_sat_f64_s(n)
	a3 = base.I64_rem_s(ab, int64(1000))
	ah = ab
	D = a3
	goto m
K:
	if uint64(v) < 18446743528248705024 {
		goto ae
	}
	ap = base.F64_convert_i32_s(base.I32_wrap_i64(v))
af:
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ap
	goto L
ae:
	ap = base.F64_reinterpret_i64(v)
	goto af
N:
	if uint64(w) < 18446743528248705024 {
		goto ag
	}
	aq = base.F64_convert_i32_s(base.I32_wrap_i64(w))
ah:
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aq
	goto i
ag:
	aq = base.F64_reinterpret_i64(w)
	goto ah
T:
	ar = G
	goto U
V:
	as = H
	goto W
X:
	at = I
	goto Y
Z:
	z = base.F64_add(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64((p-aj*ai)>>63+aj)), float64(8.64e+07)), q)
	goto aa
ab:
	J = au
	goto ac
}
func Fn2155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, k, bb, bc, bd, aq, be, bf, bg, w, bh, bi, bj, bk, bl int32
	var E, bm, bn, bo, bp, bq, br, ar, x, U, bs, bt, V, bu, W, bv int32
	var as, bw, bx, by, bz, bA, X, at, au, bB, bC, bD, bE, bF, F, G int32
	var bG, l, bH, bI, H, y, bJ, bK, Y, bL, bM, av, bN, aw, I, Z int32
	var bO, bP, ax, bQ, bR, bS, ay, bT, bU, d, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, az, b3, aA, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, g, J, h, cg, K, L, ch, ci, cj, ck, cl, cm, e, cn, co int32
	var cp, cq, cr, cs, ct, cu, aB, cv, aC, cw, cx, cy, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, i, s, aD, cI, cJ, cK, cL, cM, N, aE, O int32
	var cN, P, aF, aG, aH, aa, aI, aJ, cO, cP, z, t, aK, aL, ab, cQ int32
	var aM, aN, cR, Q, j, cS, aO, ac, R, aP, aQ, u, aR, cT, aS, cU int32
	var cV, aT, ad, ae, af, aU, aV, aW, aX, cW, ag, aY, aZ, cX, ah, ai int32
	var aj, a0, a1, a2, a3, A, S, B, cY, cZ, C, c0, c1, ak, c2, c3 int32
	var c4 int32
	var T, al, a4, c5, c6, a5, am, c7, n, p, a6, c8, an, ao, c9, o int64
	var q, D, ap int64
	var da, r, a7, v, a8, a9, ba float64
	_, _, _ = bf, bi, c2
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
	E = base.I32_wrap_i64(T)
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo != 25380952 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[8])))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+32))
	ar = br | 4
	x = E
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if bs&16 == 0 {
		goto d
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if bt&8 != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	bu = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if W == 0 {
		X = V
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if bv == 0 {
		X = V
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if as == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	by = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, bx, ar, x)
	a = m.M
	b = m.StepsLeft
	if by != 0 {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	X = bA
l:
	at = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if at != 0 {
		x = at
		goto w
	}
x:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[7])))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+1836))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	F = f + -24
	G = 0
	bG = m.G0
	l = bG - 16
	m.G0 = l
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(G)
	m.StepsLeft = b - 1
	bH = Fn6859(m, l0, E, bF, l+12, l)
	a = m.M
	b = m.StepsLeft
	if bH == G {
		I = G
		goto h
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bI == 0 {
		goto y
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l)))
	H = base.I32_wrap_i64(a4)
	y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	switch base.I32_wrap_i64(int64(uint64(a4)>>32))&255 - 3 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	if H&24 != 0 {
		I = G
		goto h
	}
	Y = int32(uint32(H) >> 8)
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	av = int32(uint32(bM)>>6) & 31
	if uint32(Y) < uint32(av) {
		goto B
	}
	bN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aw = bN + (Y-av)<<3
C:
	c6 = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(F))) = c6
m:
	I = 1
h:
	m.G0 = l + 16
	if I == 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if a5&-4294967296 != -498216206336 {
		goto a
	}
	Z = base.I32_wrap_i64(a5)
	bO = *(*int32)(unsafe.Add(a, uint32(Z)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	ax = *(*int32)(unsafe.Add(a, uint32(bP)))
	if base.B2i32(ax != 25515568)&base.B2i32(ax != 25515592) != 0 {
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if bQ&96 != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	if bR != 1021 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(E+16)))
	J = bS
n:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = J
	h = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + -24
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cg
	K = 0
	if J == K {
		C = K
		goto e
	}
	if l1 != 0 {
		goto D
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[7])))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+2112))
	N = cl
	aE = f + -24
E:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(h))) = f + -36
	if N != 0 {
		O = N
		goto o
	}
	B = 0
f:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	C = B
e:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	ak = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ak != 0 {
		goto F
	}
G:
	m.G0 = c - -64
	m.StepsLeft = b
	return C
t:
	bb = 8506935
	bc = 8488494
	bd = f + -12
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(be) <= uint32(aq) {
		goto H
	}
I:
	bf = 4
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+4))))
	w = bg + aq*40
	bh = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w))), uint32(bb))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w)+4)), uint32(bc))
	bi = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w)+8)), uint32(bd))
	bj = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w)+32)), uint32(bj))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w)+24)), uint32(bh))
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	bl = bk + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+8)), uint32(bl))
	goto u
H:
	m.StepsLeft = b - 1
	Fn5250(m, k)
	a = m.M
	b = m.StepsLeft
	goto I
a:
	bU = m.G0
	d = bU - 16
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
	bZ = Fn1778(m, l0, base.I32_wrap_i64(n), 0)
	a = m.M
	b = m.StepsLeft
	g = bZ
b:
	m.G0 = d + 16
	J = g
	goto n
M:
	if T&-17179869184 != -532575944704 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8488494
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
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + -24
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bT
	C = 0
	goto e
v:
	if al != -489626271744 {
		goto M
	}
	J = base.I32_wrap_i64(T)
	goto n
P:
	au = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(au)
	m.StepsLeft = b - 1
	bB = Fn6859(m, l0, x, ar, f+-36, f+-24)
	a = m.M
	b = m.StepsLeft
	if bB == au {
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if bC != 0 {
		goto a
	}
	goto x
d:
	goto P
y:
	*(*int64)(unsafe.Add(a, uint32(F))) = -523986010112
	goto m
A:
	m.StepsLeft = b - 1
	bK = Fn6155(m, y, H, F)
	a = m.M
	b = m.StepsLeft
	I = bK
	goto h
z:
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c5 = *(*int64)(unsafe.Add(a, uint32(bJ+H<<3)))
	*(*int64)(unsafe.Add(a, uint32(F))) = c5
	goto m
B:
	aw = y + Y<<3 + 16
	goto C
N:
	ay = 8480040
	goto O
Q:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[7])))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+1300))
	g = cf
	goto b
R:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	g = 0
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bV
	m.StepsLeft = b - 1
	bW = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		goto R
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	n = c7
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
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b4
	m.StepsLeft = b - 1
	b5 = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	g = b5
	goto b
L:
	if p != -489626271744 {
		goto S
	}
	g = base.I32_wrap_i64(n)
	goto b
T:
	m.StepsLeft = b - 1
	b0 = Fn1790(m, l0, base.F64_reinterpret_i64(n), 10)
	a = m.M
	b = m.StepsLeft
	g = b0
	goto b
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[7])))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+2112))
	g = ca
	goto b
U:
	if p == -532575944704 {
		goto Q
	}
	if p != -515396075520 {
		goto p
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[7])))
	if base.I32_wrap_i64(n) != 0 {
		goto W
	}
	az = 544
X:
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+az)))
	g = b3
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
	cN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	P = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	aF = 0
	if uint32(l1) < 2 {
		z = O
		t = aF
		goto i
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	ap = D & -4294967296
	if ap == -523986010112 {
		z = O
		t = aF
		goto i
	}
	if ap == -541165879296 {
		goto Y
	}
	if uint64(D) < 18446743528248705024 {
		goto Z
	}
	if ap != -489626271744 {
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(D))))
	if aJ&2048 == 0 {
		goto q
	}
	v = base.F64_convert_i32_u(int32(uint32(aJ) >> 16))
j:
	a8 = base.F64_convert_i32_u(P)
	if base.F64_gt(v, a8) != 0 {
		goto aa
	}
	a9 = v
ab:
	if base.F64_lt(v, float64(0)) != 0 {
		goto ac
	}
	ba = a9
ad:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = cP
	t = base.I32_trunc_sat_f64_u(ba)
i:
	aK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aL = aK + t
	if base.B2i32(uint32(aK) <= uint32(aL))&base.B2i32(uint32(aL) <= uint32(P)) == 0 {
		goto ae
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cQ&16 == 0 {
		goto af
	}
	Q = ab
	j = z
ag:
	cS = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aO&64 != 0 {
		goto ah
	}
	ac = cS
ai:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	aP = 1024
	aQ = R & aP
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aO&aP != 0 {
		goto aj
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if R&64 != 0 {
		goto ak
	}
	ag = cW
al:
	aY = 1
	aZ = ac + t<<(uint(aY)%32)
	if aQ == 0 {
		goto am
	}
	if u == 0 {
		A = aY
		goto g
	}
	ah = ag
	ai = aZ
	aj = u - 1
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	a2 = base.B2i32(a0 == a1)
	if a0 != a1 {
		A = a2
		goto g
	}
	a3 = 1
	if aj != 0 {
		ah = ah + a3
		ai = ai + 2
		aj = aj - a3
		goto an
	}
	A = a2
g:
	S = A
k:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(S) | -515396075520
ao:
	B = 1
	goto f
r:
	if an&-4294967296 == -489626271744 {
		goto ap
	}
	cm = m.G0
	e = cm - 16
	m.G0 = e
	ao = *(*int64)(unsafe.Add(a, uint32(L)))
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
	cr = Fn1778(m, l0, base.I32_wrap_i64(o), 0)
	a = m.M
	b = m.StepsLeft
	i = cr
c:
	m.G0 = e + 16
	s = i
at:
	if s == 0 {
		goto au
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cJ&16 != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	cL = Fn5955(m, s, l0)
	a = m.M
	b = m.StepsLeft
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = cL
	aE = cM
	goto E
aw:
	c8 = *(*int64)(unsafe.Add(a, uint32(L)))
	an = c8
	goto r
D:
	L = l2 + 16
	a6 = *(*int64)(unsafe.Add(a, uint32(L)))
	if a6&-4294967296 != -498216206336 {
		an = a6
		goto r
	}
	m.StepsLeft = b - 1
	ch = Fn2282(m, l0, L, f+-36)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		C = K
		goto e
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if ci != 1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8475314
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8407693
	m.StepsLeft = b - 1
	Fn11038(m, l0, 77, f+-48, 1)
	a = m.M
	b = m.StepsLeft
	C = K
	goto e
ap:
	s = base.I32_wrap_i64(an)
	goto at
ax:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[7])))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+1300))
	i = cH
	goto c
ay:
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	i = 0
	goto c
aq:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cn
	m.StepsLeft = b - 1
	co = Fn6869(m, l0, 3, e+8)
	a = m.M
	b = m.StepsLeft
	if co == 0 {
		goto ay
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	o = c9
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
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cw
	m.StepsLeft = b - 1
	cx = Fn5390(m, l0, e+8, 10)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	i = cx
	goto c
as:
	if q != -489626271744 {
		goto az
	}
	i = base.I32_wrap_i64(o)
	goto c
aA:
	m.StepsLeft = b - 1
	cs = Fn1790(m, l0, base.F64_reinterpret_i64(o), 10)
	a = m.M
	b = m.StepsLeft
	i = cs
	goto c
s:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[7])))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+2112))
	i = cC
	goto c
aB:
	if q == -532575944704 {
		goto ax
	}
	if q != -515396075520 {
		goto s
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[7])))
	if base.I32_wrap_i64(o) != 0 {
		goto aD
	}
	aB = 544
aE:
	cv = *(*int32)(unsafe.Add(a, uint32(cu+aB)))
	i = cv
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
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f + -36
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cI
	B = aD
	goto f
av:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f + -36
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cK
	O = s
	goto o
aF:
	B = 0
	goto f
Y:
	aG = base.I32_wrap_i64(D)
	aH = 0
	if aH < aG {
		goto aG
	}
	aa = aH
aH:
	if uint32(P) < uint32(aa) {
		goto aI
	}
	aI = aa
aJ:
	z = O
	t = aI
	goto i
aG:
	aa = aG
	goto aH
aI:
	aI = P
	goto aJ
Z:
	r = base.F64_reinterpret_i64(D)
aK:
	if base.F64_eq(r, float64(0)) != 0 {
		v = float64(0)
		goto j
	}
	if base.F64_eq(r, r) != 0 {
		goto aL
	}
	a7 = float64(0)
aM:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(r)&9223372036854775807) {
		v = a7
		goto j
	}
	v = base.F64_add(base.F64_trunc(r), float64(0))
	goto j
q:
	m.StepsLeft = b - 1
	cO = Fn1672(m, l0, l2+24, f+-8)
	a = m.M
	b = m.StepsLeft
	if cO == 0 {
		goto aF
	}
	da = *(*float64)(unsafe.Add(a, uint32(c)+56))
	r = da
	goto aK
aL:
	a7 = r
	goto aM
aa:
	a9 = a8
	goto ab
ac:
	ba = float64(0)
	goto ad
ae:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -515396075520
	goto ao
af:
	aM = 0
	m.StepsLeft = b - 1
	aN = Fn5955(m, ab, l0)
	a = m.M
	b = m.StepsLeft
	if aN == aM {
		B = aM
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = aN
	j = cR
	goto ag
ah:
	ac = Q + 8
	goto ai
aj:
	aR = t + ac
	if aQ != 0 {
		goto aN
	}
	if u == 0 {
		goto aO
	}
	cV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if R&64 != 0 {
		goto aP
	}
	aT = cV
aQ:
	ad = aR
	ae = aT
	af = u - 1
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aW = base.B2i32(aU == aV)
	if aU != aV {
		A = aW
		goto g
	}
	aX = 1
	if af != 0 {
		ad = ad + aX
		ae = ae + 2
		af = af - aX
		goto aR
	}
	A = aW
	goto g
aN:
	cT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if R&64 != 0 {
		goto aS
	}
	aS = cT
aT:
	m.StepsLeft = b - 1
	cU = Fn1011(m, aR, aS, u)
	a = m.M
	b = m.StepsLeft
	S = base.B2i32(cU == 0)
	goto k
aS:
	aS = j + 8
	goto aT
aO:
	S = 1
	goto k
aP:
	aT = j + 8
	goto aQ
ak:
	ag = j + 8
	goto al
am:
	m.StepsLeft = b - 1
	cX = Fn1011(m, aZ, ag, u<<1)
	a = m.M
	b = m.StepsLeft
	S = base.B2i32(cX == 0)
	goto k
F:
	c2 = 8
	c3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)+8))))
	c4 = c3 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ak)+8)), uint32(c4))
	goto G
}
func Fn2442(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, Q, R, e, S, aH, p, T, U, aI, V, aJ, W, aK, X int32
	var q, Y, aL, Z, aa, aM, f, ab, ac, ad, g, ae, af, h, ag, z int32
	var A, ah, B, ai, aj, ak, C, al, am, D, an, ao, E, ap, F, aq int32
	var ar, as, d, c, i, r, aN, G, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, j, s, aX, H, aY, aZ, a0, a1, a2, a3, a4, a5, a6, k, t int32
	var a7, I, a8, a9, ba, bb, bc, bd, be, bf, bg, l, u, bh, J, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, n, v, br, K, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, o, w, bB, L, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, N, O, at, au, av int32
	var aw, ax, ay, az, bO, aA, bP, aB, bQ, aC, aD, aE, bR, aF, aG, bS int64
	var P int64
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw + 256
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == x {
		goto g
	}
	Q = 32 - base.I32_wrap_i64(aw)&255
	R = int32(1) << (uint(Q) % 32)
	if 2 <= uint32(Q) {
		goto i
	}
	q = y
	Y = R
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aL & -2
	Z = Y - 1
	if Z != 0 {
		q = q + 4
		Y = Z
		goto j
	}
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto g
	}
	aM = m.G1
	f = aM + 172
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ab = base.I32_wrap_i64(ax) & 255
	ac = 32 - ab
	ad = ac
	g = aa
	ae = ab
	af = int32(1) << (uint(ac) % 32)
	h = x
	ay = ax
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 2
	z = g + h<<(uint(ag)%32)
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	ah = 0
	if base.B2i32(uint32(ag) <= uint32(A))&base.B2i32(A&1 == ah) == ah {
		goto m
	}
	B = int32(uint32(A) >> (uint(ae) % 32))
	ai = g + B<<2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj&1 != 0 {
		goto n
	}
	E = B
	ap = aj
	F = ai
o:
	if E == h {
		goto a
	}
	aq = 2
	ar = g + af<<(uint(aq)%32)
	as = 4
	d = ar + E<<(uint(as)%32)
	c = ar + h<<(uint(as)%32)
	az = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = -523986010112
	if uint32(aq) <= uint32(ap) {
		goto p
	}
	bR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(d))) = az
	aF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(aF) < 18446743571198377984 {
		goto b
	}
	n = base.I32_wrap_i64(aF)
	v = n & -1048576
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if br != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	if bs == 0 {
		goto b
	}
	bt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(bt)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if bu == 1 {
		goto q
	}
r:
	by = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, by, n, bA)
	a = m.M
	b = m.StepsLeft
b:
	aG = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(aG) < 18446743571198377984 {
		goto a
	}
	o = base.I32_wrap_i64(aG)
	w = o & -1048576
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if bB != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+32))
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if bC == 0 {
		goto a
	}
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(bD)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if bE == 1 {
		goto s
	}
h:
	bI = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, bI, o, bK)
	a = m.M
	b = m.StepsLeft
a:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	*(*int32)(unsafe.Add(a, uint32(F))) = bL | 1
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = bN
	O = h
	P = bS
t:
	if N == 0 {
		goto g
	}
	at = base.I32_wrap_i64(P) & 255
	au = 32 - at
	av = int32(1) << (uint(au) % 32)
	if uint32(O) < uint32(av) {
		ad = au
		g = N
		ae = at
		af = av
		h = O
		ay = P
		goto l
	}
g:
	m.StepsLeft = b
	return
i:
	e = y
	S = R & -4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	p = -2
	*(*int32)(unsafe.Add(a, uint32(e))) = aH & p
	T = 4
	U = e + T
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aI & p
	V = e + 8
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ & p
	W = e + 12
	aK = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aK & p
	X = S - T
	if X != 0 {
		e = e + 16
		S = X
		goto u
	}
	goto k
m:
	N = g
	O = h + 1
	P = ay
	goto t
n:
	ak = -1
	C = 1
	al = B
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 1
	D = (C + al) & int32(int64(ak<<(uint(ad)%32))^int64(ak))
	an = g + D<<2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao&am != 0 {
		C = C + am
		al = D
		goto v
	}
	E = D
	ap = ao
	F = an
	goto o
p:
	bO = *(*int64)(unsafe.Add(a, uint32(d)))
	aA = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d))) = aA
	bP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(aB) < 18446743571198377984 {
		goto c
	}
	i = base.I32_wrap_i64(aB)
	r = i & -1048576
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if aN != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)+32))
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	if aO == 0 {
		goto c
	}
	aP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(aP)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if aQ == 1 {
		goto w
	}
x:
	aU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, aU, i, aW)
	a = m.M
	b = m.StepsLeft
c:
	bQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c))) = bO
	aC = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(aC) < 18446743571198377984 {
		goto d
	}
	j = base.I32_wrap_i64(aC)
	s = j & -1048576
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if aX != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+8))))
	if aY == 0 {
		goto d
	}
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(aZ)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto d
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if a0 == 1 {
		goto y
	}
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, a4, j, a6)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bQ
	aD = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(aD) < 18446743571198377984 {
		goto e
	}
	k = base.I32_wrap_i64(aD)
	t = k & -1048576
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a7 != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)+32))
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)+8))))
	if a8 == 0 {
		goto e
	}
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(a9)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto e
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if ba == 1 {
		goto A
	}
B:
	be = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, be, k, bg)
	a = m.M
	b = m.StepsLeft
e:
	*(*int64)(unsafe.Add(a, uint32(d))) = az
	aE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(aE) < 18446743571198377984 {
		goto f
	}
	l = base.I32_wrap_i64(aE)
	u = l & -1048576
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if bh != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)+32))
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+8))))
	if bi == 0 {
		goto f
	}
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(bj)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto f
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if bk == 1 {
		goto C
	}
D:
	bo = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, bo, l, bq)
	a = m.M
	b = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bP
	goto a
w:
	aR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+68))
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if aS != aT {
		goto c
	}
	goto x
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+68))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a2 != a3 {
		goto d
	}
	goto z
A:
	bb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+68))
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if bc != bd {
		goto e
	}
	goto B
C:
	bl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if bm != bn {
		goto f
	}
	goto D
q:
	bv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+68))
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if bw != bx {
		goto b
	}
	goto r
s:
	bF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+68))
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if bG != bH {
		goto a
	}
	goto h
	goto h
}
func Fn2551(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b6, c, b7, F, aA, f, e, v, b8, w, aB, aC, G, aD, S, T int32
	var aE, aF, aG, aH, b9, aI, aJ, aK, aL, U, V, W, aM, ca, aN, aO int32
	var aP, aQ, cb, cc, cd, ce, x, cf, y, H, aR, X, Y, aS, aT, aU int32
	var aV, cg, aW, aX, aY, aZ, Z, aa, ab, a0, ch, a1, a2, a3, a4, z int32
	var ci, cj, ck, a5, cl, a6, cm, ac, cn, co, cp, cq, g, ad, cr, a7 int32
	var a8, a9, ba, bb, bc, l, cs, I, A, ae, ct, J, B, cu, K, cv int32
	var cw, d, p, q, cx, cy, cz, bd, cA, be, cB, cC, j, C, cD, cE int32
	var bf, cF, cG, cH, bg, cI, cJ, cK, cL, cM, cN, cO, bh, af, bi, cP int32
	var L, h, bj, cQ, cR, bk, bl, ag, bm, cS, bn, N, ah, bo, ai, aj int32
	var bp, bq, br, ak, bs, bt, al, bu, am, an, ao, cT, bv, bw, ap, cU int32
	var bx, by, cV, bz, cW, aq, cX, cY, ar, D, i, cZ, c0, c1, c2, bA int32
	var bB, c3, bC, bD, as, at, bE, O, au, bF, bG, r, av, bH, n, bI int32
	var bJ, k, c4, c5, c6, c7, bK, bL, c8, bM, bN, aw, c9, P, bO, o int32
	var s, da, bP, db, bQ, ax, dc, bR, dd, de, bS, df, dg, bT, t, Q int32
	var dh, E, di, bU, u, bV, dj, dk, bW, bX, dl, ay, bY, bZ, dm, dn int32
	var R, do, b0, b1, dp, az, dq, dr, ds, dt, b2, du, b3, b4 int32
	var b5, dv int64
	_, _, _, _, _, _, _, _, _, _, _ = ck, co, cz, cC, cZ, c0, c1, c4, c5, c6, ds
	b6 = m.G0
	c = b6 - 32
	m.G0 = c
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if b7 == 1 {
		goto p
	}
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bc)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if l != 0 {
		goto q
	}
	I = 0
r:
	A = l + I<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	ae = A + I<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	if l == 0 {
		K = A
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1 < uint32(ct) {
		K = A
		goto h
	}
	J = l + 4
	B = I<<2 + l + 8
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ae) <= uint32(B) {
		goto t
	}
	cu = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(cu) < 2 {
		J = J + 4
		B = B + 8
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	K = B
h:
	cv = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 32
	if K != ae {
		goto u
	}
v:
	E = c + 8
	di = int32(*(*uint8)(unsafe.Add(a, uint32(E)+20)))
	if di != 1 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dv = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = dv + 256
	u = *(*int32)(unsafe.Add(a, uint32(E)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(u)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	bW = 32 - dk
	bX = int32(1) << (uint(bW) % 32)
	dl = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if dl != 0 {
		goto w
	}
	ay = 0
x:
	if uint32(bV+dj) < uint32(int32(uint32(ay*3)>>2)) {
		goto f
	}
	bY = 2
	if uint32(bV) < uint32(int32(uint32(ay)>>(uint(bY)%32))) {
		goto y
	}
	bZ = bX
z:
	m.StepsLeft = b - 1
	dm = Fn2503(m, u, bZ, 0)
	a = m.M
	b = m.StepsLeft
	if dm != 2 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2583(m, u)
	a = m.M
	b = m.StepsLeft
f:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(E)+21)))
	if dn != 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(E)+16))
	do = *(*int32)(unsafe.Add(a, uint32(R)+20))
	b0 = do << 2
	if 12 <= uint32(b0) {
		goto A
	}
	az = 4
B:
	dq = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if dq == 0 {
		goto g
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if int32(uint32(az)>>(uint(32-dr)%32)) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ds = Fn2503(m, R, az, 0)
	a = m.M
	b = m.StepsLeft
g:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	b2 = dt
C:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	b3 = 1
	b4 = du ^ b3 | base.B2i32(b2 != 0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(b4)
	m.G0 = c + 32
	m.StepsLeft = b
	return (b4 ^ -1) & b3
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aA == 0 {
		goto D
	}
	f = F
	e = F
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b8 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aB = -2
	aC = v * -480352335
	if uint32(aC) <= 1 {
		goto F
	}
	G = aC & aB
G:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	S = int32(uint32(G) >> (uint(aD) % 32))
	T = *(*int32)(unsafe.Add(a, uint32(w+S<<2)))
	if T == 0 {
		goto d
	}
	aE = 32 - aD
	if w != 0 {
		goto H
	}
	aF = 0
I:
	aG = w + aF<<2
	if G == T&-2 {
		goto J
	}
K:
	aI = -1
	aJ = int32(int64(aI<<(uint(aE)%32)) ^ int64(aI))
	aK = aJ & (S + 1)
	aL = *(*int32)(unsafe.Add(a, uint32(w+aK<<2)))
	if aL == 0 {
		goto d
	}
	U = aK
	V = aL
	W = 2
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == V&-2 {
		goto M
	}
N:
	aN = (U + W) & aJ
	aO = *(*int32)(unsafe.Add(a, uint32(w+aN<<2)))
	if aO != 0 {
		U = aN
		V = aO
		W = W + 1
		goto L
	}
d:
	cb = 0
	cc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if cc&1 == cb {
		g = e
		goto a
	}
	cd = 0
	ce = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	x = ce & -8
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cf == cd {
		g = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x != 0 {
		goto O
	}
	H = -2
P:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	X = int32(uint32(H) >> (uint(aR) % 32))
	Y = *(*int32)(unsafe.Add(a, uint32(y+X<<2)))
	if Y == 0 {
		g = e
		goto a
	}
	aS = 32 - aR
	if y != 0 {
		goto Q
	}
	aT = 0
R:
	aU = y + aT<<2
	if H == Y&-2 {
		goto S
	}
T:
	aW = -1
	aX = int32(int64(aW<<(uint(aS)%32)) ^ int64(aW))
	aY = aX & (X + 1)
	aZ = *(*int32)(unsafe.Add(a, uint32(y+aY<<2)))
	if aZ == 0 {
		g = e
		goto a
	}
	Z = aY
	aa = aZ
	ab = 2
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == aa&-2 {
		goto V
	}
W:
	a1 = (Z + ab) & aX
	a2 = *(*int32)(unsafe.Add(a, uint32(y+a1<<2)))
	if a2 != 0 {
		Z = a1
		aa = a2
		ab = ab + 1
		goto U
	}
	g = e
a:
	ad = f + 4
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ad != cr+a7<<2 {
		f = ad
		e = g
		goto E
	}
	a8 = ad
	a9 = a7
	ba = g
X:
	bb = a9 - (a8-ba)>>2
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bb
	b2 = bb
	goto C
D:
	a8 = F + aA<<2
	a9 = 0
	ba = F
	goto X
i:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	m.StepsLeft = b - 1
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, l1, z+4, 8500852)
	a = m.M
	b = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if a5 != 0 {
		goto Y
	}
	a6 = 0
Z:
	cm = 0
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)))))
	if cn&1 != 0 {
		goto aa
	}
ab:
	cp = *(*int32)(unsafe.Add(a, uint32(z)))
	if ac != cp {
		goto ac
	}
ad:
	if a6 == cm {
		g = e
		goto a
	}
	if f != e {
		goto ae
	}
af:
	g = e + 4
	goto a
F:
	G = aB
	goto G
H:
	aF = int32(1) << (uint(aE) % 32)
	goto I
j:
	if 1 < uint32(aP) {
		z = aQ
		goto i
	}
	goto d
J:
	aH = aG + S<<3
	b9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if b9 == v {
		aP = T
		aQ = aH
		goto j
	}
	goto K
M:
	aM = aG + U<<3
	ca = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ca == v {
		aP = V
		aQ = aM
		goto j
	}
	goto N
O:
	H = x * -480352335
	goto P
Q:
	aT = int32(1) << (uint(aS) % 32)
	goto R
k:
	if uint32(a3) < 2 {
		g = e
		goto a
	}
	z = a4
	goto i
S:
	aV = aU + X<<3
	cg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cg == x {
		a3 = Y
		a4 = aV
		goto k
	}
	goto T
V:
	a0 = aU + Z<<3
	ch = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ch == x {
		a3 = aa
		a4 = a0
		goto k
	}
	goto W
Y:
	cl = *(*int32)(unsafe.Add(a, uint32(a5&-1048576)))
	a6 = cl
	goto Z
aa:
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)))))
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2552(m, l0+32, z, f, f)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	goto af
q:
	I = bc << (uint(32-cs) % 32)
	goto r
u:
	cw = m.G1
	d = l0 - -64
	p = K
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	m.StepsLeft = b - 1
	cz = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, l1, p+4, 8500852)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bd != 0 {
		goto ah
	}
	be = 0
ai:
	cB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if cB&1 != 0 {
		goto aj
	}
ak:
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != j {
		goto al
	}
am:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if be&cW != 1 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(cX)>>1)) <= uint32(aq) {
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cY == aq {
		goto an
	}
	bR = aq
ao:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(dd+bR<<2))) = q
	de = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = de + 1
l:
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = df + 8
	Q = dg + 4
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bT) <= uint32(t) {
		goto aq
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(dh) < 2 {
		t = t + 8
		Q = Q + 4
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	if t != bT {
		p = t
		goto ag
	}
	goto v
ah:
	cA = *(*int32)(unsafe.Add(a, uint32(bd&-1048576)))
	be = base.B2i32(cA != 0)
	goto ai
aj:
	cC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	goto ak
al:
	if j == 0 {
		goto e
	}
	C = j & -1048576
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	if cD == 0 {
		goto ar
	}
	cE = *(*int32)(unsafe.Add(a, uint32(j-8)))
	bf = cE & -4
as:
	cF = *(*int32)(unsafe.Add(a, uint32(bf)))
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cF)+8))))
	if cG == 0 {
		goto e
	}
	cH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(cH)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)+32))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+16)))
	if cI == 1 {
		goto at
	}
au:
	cM = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, cM, j, cO)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	bh = 8
	af = c + bh
	bi = c + 4
	cP = m.G0
	L = cP - 16
	m.G0 = L
	h = *(*int32)(unsafe.Add(a, uint32(af)+16))
	b5 = *(*int64)(unsafe.Add(a, uint32(af)))
	bj = base.I32_wrap_i64(b5)
	cQ = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	*(*int64)(unsafe.Add(a, uint32(bj))) = 0
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = b5
	cR = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.StepsLeft = b - 1
	Fn2547(m, h, L+bh)
	a = m.M
	b = m.StepsLeft
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bl = 32 - bk
	ag = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bm = -2
	cS = *(*int32)(unsafe.Add(a, uint32(bi)))
	bn = cS * -480352335
	if uint32(bn) <= 1 {
		goto av
	}
	N = bn & bm
aw:
	ah = int32(uint32(N) >> (uint(bk) % 32))
	bo = 2
	ai = ag + ah<<(uint(bo)%32)
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(aj) < uint32(bo) {
		goto ax
	}
	bq = -1
	br = ah
	ak = 1
	bs = ai
	bt = aj
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt | al
	bu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	am = (br + ak) & int32(int64(bq<<(uint(bl)%32))^int64(bq))
	an = bu + am<<2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(al) < uint32(ao) {
		br = am
		ak = ak + al
		bs = an
		bt = ao
		goto ay
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bv = an
	bw = ao
	ap = bu + int32(1)<<(uint(32-cT)%32)<<2 + am<<3
az:
	if bw == 1 {
		goto aA
	}
	by = N
aB:
	*(*int32)(unsafe.Add(a, uint32(bv))) = by
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(ap))) = cR
	cV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bz = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cV + bz
	*(*uint8)(unsafe.Add(a, uint32(af)+20)) = uint8(bz)
	m.G0 = L + 16
	goto am
ar:
	bf = C + 32
	goto as
at:
	cJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+68))
	cL = *(*int32)(unsafe.Add(a, uint32(cw+172)))
	if cK != cL {
		goto e
	}
	goto au
av:
	N = bm
	goto aw
ax:
	if ag != 0 {
		goto aC
	}
	bp = 0
aD:
	bv = ai
	bw = aj
	ap = ag + bp<<2 + ah<<3
	goto az
aC:
	bp = int32(1) << (uint(bl) % 32)
	goto aD
aA:
	cU = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = cU - bx
	by = N | bx
	goto aB
m:
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bS)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bS
	goto l
an:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ar == 4 {
		goto aE
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O != 0 {
		goto aF
	}
	r = 1
aG:
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bH = r << 2
	m.StepsLeft = b - 1
	n = Fn1064(m, ar, bH)
	a = m.M
	b = m.StepsLeft
	bI = base.B2i32(uint32(r) <= uint32(av))
	bJ = 0
	if bI|base.B2i32(n == bJ) == bJ {
		goto aH
	}
	if n != 0 {
		o = n
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	P = Fn3834(m, c9, 2, bH, ar)
	a = m.M
	b = m.StepsLeft
	bO = 0
	if bI|base.B2i32(P == bO) == bO {
		goto aI
	}
	if P != 0 {
		o = P
		goto b
	}
n:
	ax = 0
o:
	if ax == 0 {
		goto m
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bR = dc
	goto ao
c:
	da = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bP = da << 2
	if bP != 0 {
		goto aJ
	}
aK:
	bQ = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	ax = bQ
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	ax = 1
	goto o
aE:
	m.StepsLeft = b - 1
	D = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if D != 0 {
		goto aL
	}
	at = 0
	m.StepsLeft = b - 1
	bE = Fn3834(m, i, at, 4, at)
	a = m.M
	b = m.StepsLeft
	if bE == at {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1132(m, d, 4)
	a = m.M
	b = m.StepsLeft
	s = bE
	goto c
aL:
	cZ = 48
	c0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	c1 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(int32(4))))
	c2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(c2) < uint32(bA) {
		s = D
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bB)+968))
	if c3 != 0 {
		s = D
		goto c
	}
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if bD == -1 {
		goto aM
	}
	as = bD
aN:
	if uint32(bC) < uint32(as) {
		s = D
		goto c
	}
	m.StepsLeft = b - 1
	Fn3485(m, bB+832, i, 5, bC, as)
	a = m.M
	b = m.StepsLeft
	s = D
	goto c
aM:
	as = bA
	goto aN
aF:
	if 268435455 < uint32(O) {
		goto n
	}
	au = 1
	bF = 3
	bG = O << (uint(bF) % 32)
	r = O<<(uint(au)%32) | base.B2i32(uint32(bF) < uint32(au<<(uint(0-base.I32_clz(bG-au))%32)-bG))
	goto aG
aH:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	c4 = 48
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	c6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k)+48)), base.Ui32((r-av)<<2)))
	c7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	bK = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if uint32(c7) < uint32(bK) {
		o = n
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bL)+968))
	if c8 != 0 {
		o = n
		goto b
	}
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if bN == -1 {
		goto aO
	}
	aw = bN
aP:
	if uint32(bM) < uint32(aw) {
		o = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn3485(m, bL+832, k, 5, bM, aw)
	a = m.M
	b = m.StepsLeft
	o = n
	goto b
aO:
	aw = bK
	goto aP
aI:
	m.StepsLeft = b - 1
	Fn1132(m, d, (r-av)<<2)
	a = m.M
	b = m.StepsLeft
	o = P
	goto b
aJ:
	db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, s, db, bP)
	goto aK
w:
	ay = bX
	goto x
y:
	bZ = bY << (uint(bW) % 32)
	goto z
A:
	b1 = 1
	dp = base.I32_div_u_s(b0|2, int32(3))
	az = b1 << (uint(0-base.I32_clz(dp-b1)) % 32)
	goto B
}
func Fn2583(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, O, P, e, Q, aG, s, R, S, aH, T, aI, U, aJ, V int32
	var t, W, aK, X, Y, aL, i, Z, aa, ab, j, ac, ad, k, ae, z int32
	var A, af, B, ag, ah, ai, C, aj, ak, D, al, am, E, an, F, ao int32
	var ap, aq, d, c, ar, aM, G, aN, f, p, aO, aP, as, aQ, aR, aS int32
	var at, aT, aU, aV, aW, aX, aY, aZ, a0, au, l, u, a1, H, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, g, q, bb, bc, av, bd, be, bf, aw int32
	var bg, bh, bi, bj, bk, bl, bm, n, v, bn, I, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, ax, o, w, by, J, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, h, r, bI, bJ, ay, bK, bL, bM, az, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, K, L, aA, aB, aC int32
	var aD, aE, aF, bX, N int64
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD + 256
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == x {
		goto g
	}
	O = 32 - base.I32_wrap_i64(aD)&255
	P = int32(1) << (uint(O) % 32)
	if 2 <= uint32(O) {
		goto i
	}
	t = y
	W = P
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aK & -2
	X = W - 1
	if X != 0 {
		t = t + 4
		W = X
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y == 0 {
		goto g
	}
	aL = m.G1
	i = aL + 172
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	Z = base.I32_wrap_i64(aE) & 255
	aa = 32 - Z
	ab = aa
	j = Y
	ac = Z
	ad = int32(1) << (uint(aa) % 32)
	k = x
	aF = aE
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 2
	z = j + k<<(uint(ae)%32)
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	af = 0
	if base.B2i32(uint32(ae) <= uint32(A))&base.B2i32(A&1 == af) == af {
		goto m
	}
	B = int32(uint32(A) >> (uint(ac) % 32))
	ag = j + B<<2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah&1 != 0 {
		goto n
	}
	E = B
	an = ah
	F = ag
o:
	if E == k {
		goto a
	}
	ao = 2
	ap = j + ad<<(uint(ao)%32)
	aq = 3
	d = ap + E<<(uint(aq)%32)
	c = ap + k<<(uint(aq)%32)
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if uint32(ao) <= uint32(an) {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == ax {
		goto b
	}
	w = o & -1048576
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if by != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(w)+32))
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+8))))
	if bz == 0 {
		goto b
	}
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(bA)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if bB == 1 {
		goto q
	}
r:
	bF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, bF, o, bH)
	a = m.M
	b = m.StepsLeft
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto a
	}
	r = h & -1048576
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if bI == 0 {
		goto s
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h-8)))
	ay = bJ & -4
t:
	bK = *(*int32)(unsafe.Add(a, uint32(ay)))
	bL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bK)+8))))
	if bL == 0 {
		goto a
	}
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(bM)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)+32))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	if bN == 1 {
		goto u
	}
h:
	bR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, bR, h, bT)
	a = m.M
	b = m.StepsLeft
a:
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bV
	*(*int32)(unsafe.Add(a, uint32(F))) = bU | 1
	bX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = bW
	L = k
	N = bX
v:
	if K == 0 {
		goto g
	}
	aA = base.I32_wrap_i64(N) & 255
	aB = 32 - aA
	aC = int32(1) << (uint(aB) % 32)
	if uint32(L) < uint32(aC) {
		ab = aB
		j = K
		ac = aA
		ad = aC
		k = L
		aF = N
		goto l
	}
g:
	m.StepsLeft = b
	return
i:
	e = y
	Q = P & -4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	s = -2
	*(*int32)(unsafe.Add(a, uint32(e))) = aG & s
	R = 4
	S = e + R
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aH & s
	T = e + 8
	aI = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aI & s
	U = e + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aJ & s
	V = Q - R
	if V != 0 {
		e = e + 16
		Q = V
		goto w
	}
	goto k
m:
	K = j
	L = k + 1
	N = aF
	goto v
n:
	ai = -1
	C = 1
	aj = B
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 1
	D = (C + aj) & int32(int64(ai<<(uint(ab)%32))^int64(ai))
	al = j + D<<2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am&ak != 0 {
		C = C + ak
		aj = D
		goto x
	}
	E = D
	an = am
	F = al
	goto o
p:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == G {
		goto e
	}
	p = f & -1048576
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if aO == 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f-8)))
	as = aP & -4
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(as)))
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)+8))))
	if aR == 0 {
		goto e
	}
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(aS)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	if aT == 1 {
		goto A
	}
B:
	aX = *(*int32)(unsafe.Add(a, uint32(at)+4))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, aX, f, aZ)
	a = m.M
	b = m.StepsLeft
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l == au {
		goto c
	}
	u = l & -1048576
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a1 != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)+32))
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+8))))
	if a2 == 0 {
		goto c
	}
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(a3)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if a4 == 1 {
		goto C
	}
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, a8, l, ba)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a0
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto f
	}
	q = g & -1048576
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if bb == 0 {
		goto E
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g-8)))
	av = bc & -4
F:
	bd = *(*int32)(unsafe.Add(a, uint32(av)))
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bd)+8))))
	if be == 0 {
		goto f
	}
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(bf)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)+32))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	if bg == 1 {
		goto G
	}
H:
	bk = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, bk, g, bm)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n == 0 {
		goto d
	}
	v = n & -1048576
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if bn != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)+8))))
	if bo == 0 {
		goto d
	}
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(bp)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto d
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if bq == 1 {
		goto I
	}
J:
	bu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, bu, n, bw)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aN
	goto a
y:
	as = p + 32
	goto z
A:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+68))
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if aV != aW {
		goto e
	}
	goto B
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+68))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a6 != a7 {
		goto c
	}
	goto D
E:
	av = q + 32
	goto F
G:
	bh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+68))
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if bi != bj {
		goto f
	}
	goto H
I:
	br = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+68))
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if bs != bt {
		goto d
	}
	goto J
q:
	bC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+68))
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if bD != bE {
		goto b
	}
	goto r
s:
	ay = r + 32
	goto t
u:
	bO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+68))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if bP != bQ {
		goto a
	}
	goto h
	goto h
}
func Fn2720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cA, h, cB, a7, W, cC, X, t, Y, Z, cD, cE, cF, a8, a9, cG int32
	var ba, aa, p, bb, c, ab, bc, bd, be, bf, r, cH, C, cI, cJ, D int32
	var ac, ad, ae, cK, cL, af, cM, cN, i, cO, cP, cQ, j, ag, ah, E int32
	var cR, cS, F, ai, aj, ak, cT, cU, al, cV, cW, g, cX, cY, cZ, bg int32
	var c0, c1, bh, c2, c3, bi, bj, bk, bl, bm, c4, k, u, c5, am, bn int32
	var bo, c6, d, bp, an, ao, c7, f, q, c8, G, bq, H, br, ap, bs int32
	var aq, bt, bu, ar, c9, da, bv, as, bw, at, au, bx, by, db, s, av int32
	var aw, ax, ay, bz, bA, az, dc, bB, bC, bD, bE, v, dd, de, bF, bG int32
	var bH, df, bI, bJ, aA, aB, bK, dg, bL, aC, aD, aE, bM, dh, di, dj int32
	var dk, dl, dm, bN, dn, do, bO, bP, bQ, dp, n, dq, I, dr, ds, J int32
	var aF, aG, aH, dt, du, aI, dv, dw, o, dx, aJ, dy, dz, dA, K, bR int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, aK, dM, L, dN, dO int32
	var w, dP, dQ, bS, dR, dS, dT, bT, N, dU, aL, dV, x, aM, dW, aN int32
	var y, dX, dY, z, bU, aO, bV, bW, bX, bY, bZ, dZ, b0, b1, b2, b3 int32
	var aP, aQ, b4, b5, d0, b6, b7, aR, b8, d1, d2, d3, d4, d5, d6, b9 int32
	var ca, cb, cc, aS, d7, O, A, aT, d8, aU, P, d9, ea, B, cd, aV int32
	var ce, cf, cg, ch, ci, eb, cj, ck, cl, cm, aW, aX, cn, co, ec, cp int32
	var cq, aY, cr, ed, ee, ef, eg, eh, cs, ct, cu, cv, aZ, ei, Q, a0 int32
	var ej, cw, ek, el, em, R, en, eo, S, a1, a2, a3, ep, eq, a4, er int32
	var es, l, et, eu, ev, ew, ex, ey, e int32
	var ez, cx, cy, eA, cz, eB, eC, eD, a5, a6, eE, eF, T, U, eG, V int64
	var eH, eI, eJ int64
	cA = m.G0
	h = cA - 32
	m.G0 = h
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	W = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if l4 == 0 {
		goto K
	}
	r = 0
	if base.B2i32(W&6 == r)|base.B2i32(W&16384 == r) == r {
		goto L
	}
	j = r
M:
	ag = 0
	m.StepsLeft = b - 1
	ah = Fn2650(m, l0, l1, l2, 1, ag, ag)
	a = m.M
	b = m.StepsLeft
	if ah == ag {
		e = r
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cR = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if uint32(cR) <= 19 {
		goto N
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aj = (0-ai)&7 + ai
	ak = aj + 20
	cT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if base.B2i32(uint32(cT) < uint32(ak))|base.B2i32(uint32(ak) < uint32(ai)) != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ak
	if aj != 0 {
		g = aj
		goto q
	}
p:
	m.StepsLeft = b - 1
	cU = Fn2611(m, E, 20)
	a = m.M
	b = m.StepsLeft
	al = cU
O:
	if al != 0 {
		g = al
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	cW = 1
	*(*uint8)(unsafe.Add(a, uint32(cV)+73)) = uint8(cW)
	e = r
b:
	m.G0 = h + 32
	m.StepsLeft = b
	return e
f:
	ex = *(*int32)(unsafe.Add(a, uint32(Y)+148))
	ey = 1
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(ey)
	e = X
	goto b
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	bn = 32772
	bo = 0
	if base.B2i32(am&bn != bn)&(base.B2i32(am&6 == bo)|base.B2i32(am&16384 == bo)) != 0 {
		w = u
		goto i
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+92)))
	if c6 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+33)))
	X = 0
	m.StepsLeft = b - 1
	t = Fn2641(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if t == X {
		e = X
		goto b
	}
	if W&256|cC&64 != 0 {
		k = t
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+5)))
	if cD&1 == 0 {
		goto Q
	}
R:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+88)))
	if cF&32 != 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+104))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if a9 == 0 {
		k = t
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = a9 << 2
	aa = cG
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(aa)))
	if p <= 537002839 {
		goto T
	}
	switch p - 537003151 {
	case 0:
		goto U
	case 1, 2, 3, 4, 5, 6, 7:
		goto g
	case 8:
		goto V
	default:
	}
	if p == 537002840 {
		goto W
	}
	if p != 537003535 {
		goto g
	}
	c = 25398120
a:
	if c == 0 {
		goto r
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ab == 126 {
		goto r
	}
	bc = ab - 63
	if int32(1)<<(uint(bc)%32)&273 != 0 {
		goto X
	}
	bd = 0
Y:
	if bd != 0 {
		goto f
	}
	if uint32((ab-79)&255) < 250 {
		goto s
	}
	goto f
Q:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+33)))
	if cE&64 == 0 {
		k = t
		goto c
	}
	goto R
Z:
	k = t
	goto c
s:
	be = 4
	bf = ba - be
	if bf != 0 {
		ba = bf
		aa = aa + be
		goto S
	}
	goto Z
r:
	if base.B2i32(p == 536870925)|base.B2i32(p == 536871040) != 0 {
		goto f
	}
	goto s
aa:
	c = 25398056
	goto a
t:
	c = bb
	goto a
g:
	bb = 0
	goto t
ab:
	if p == 537002652 {
		goto aa
	}
	goto g
ac:
	c = 25398160
	goto a
ad:
	c = 25398152
	goto a
ae:
	c = 25398144
	goto a
af:
	c = 25398136
	goto a
ag:
	c = 25398128
	goto a
ah:
	c = 25398112
	goto a
ai:
	c = 25398104
	goto a
aj:
	c = 25398096
	goto a
ak:
	c = 25398088
	goto a
al:
	c = 25398080
	goto a
am:
	c = 25398072
	goto a
an:
	c = 25398064
	goto a
ao:
	c = 25398048
	goto a
ap:
	c = 25398040
	goto a
aq:
	c = 25398032
	goto a
ar:
	c = 25398024
	goto a
as:
	c = 25398016
	goto a
at:
	c = 25398008
	goto a
au:
	c = 25398000
	goto a
av:
	c = 25397992
	goto a
aw:
	c = 25397984
	goto a
ax:
	c = 25397976
	goto a
ay:
	c = 25397968
	goto a
az:
	c = 25397960
	goto a
aA:
	c = 25397952
	goto a
aB:
	c = 25397944
	goto a
aC:
	c = 25397936
	goto a
aD:
	c = 25397928
	goto a
aE:
	c = 25397920
	goto a
aF:
	c = 25397912
	goto a
aG:
	c = 25397904
	goto a
aH:
	c = 25397896
	goto a
aI:
	c = 25397888
	goto a
aJ:
	c = 25397880
	goto a
aK:
	c = 25397872
	goto a
aL:
	c = 25397864
	goto a
aM:
	c = 25397856
	goto a
V:
	c = 25397848
	goto a
U:
	c = 25397840
	goto a
aN:
	c = 25397832
	goto a
aO:
	c = 25397824
	goto a
aP:
	c = 25397816
	goto a
aQ:
	c = 25397808
	goto a
W:
	c = 25397800
	goto a
aR:
	c = 25397792
	goto a
aS:
	c = 25397784
	goto a
aT:
	c = 25397776
	goto a
aU:
	c = 25397768
	goto a
aV:
	c = 25397760
	goto a
aW:
	c = 25397752
	goto a
aX:
	c = 25397744
	goto a
aY:
	c = 25397736
	goto a
aZ:
	c = 25397728
	goto a
a0:
	c = 25397720
	goto a
T:
	switch p - 536870934 {
	case 0:
		goto an
	case 1, 2, 3, 5, 6, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 54, 55, 56, 59, 60, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 90, 91, 92, 93, 94, 95, 96, 97, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 113, 115, 116, 117, 119, 120, 121, 122, 123, 124, 125, 126, 127, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 167, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 187, 188, 189, 190, 191, 192, 193, 194, 195, 196, 198, 200, 201, 202, 203, 204, 205, 206, 207, 208, 209, 210, 211, 212, 213, 214, 215, 216, 217, 218, 219, 220, 221, 222, 223, 224, 225, 226, 227, 228, 229, 231, 232, 233, 234, 235, 236, 237, 238, 239, 240, 241, 242, 243, 244, 245, 246, 247, 248, 249, 250, 251, 253, 254, 255, 256, 257, 258, 259, 260, 261, 262, 263, 264, 265, 266, 267, 268, 269, 270, 271, 272, 273, 274, 275, 276, 277, 278, 279, 280, 281, 282, 283, 284, 285, 286, 287, 289, 290, 291, 292, 293, 294, 295, 296, 297, 298, 299, 300, 301, 302, 304, 305, 306, 307, 308, 309, 310, 311, 312, 313, 314, 315, 316, 317, 318, 319, 320, 321, 322, 323, 324, 325, 326, 327, 328, 329, 330, 331, 333, 334, 335, 336, 337, 338, 339, 340, 341, 342, 343, 345, 347, 348, 349, 351, 352, 353, 354, 355, 356, 357, 358, 359, 360, 361, 362, 363, 364, 365, 366, 367, 368, 369, 370, 371, 372, 373, 375, 376, 377, 378, 379, 380, 381, 382, 383, 384, 385, 386, 388, 389, 390, 391, 392, 393, 394, 395, 396, 397, 398, 399, 400, 402, 403, 404, 405, 406, 407, 409, 410, 411, 412, 413, 414, 416, 419, 420, 421, 424, 425, 426, 427, 428, 429, 430, 431, 432, 433, 434, 435, 436, 437, 438, 439, 440, 441, 442, 443, 444, 445, 446, 449, 450, 452, 453, 454, 455, 456, 457, 458, 459, 460, 461, 462, 463, 464, 465, 466, 467, 468, 469, 471, 472, 473, 474, 476, 478, 479, 480, 481, 482, 483, 484, 485, 486, 487, 488, 490, 492, 493, 494, 495, 496, 497, 498, 499, 500, 501, 503, 504, 505, 506, 507:
		goto g
	case 4:
		goto am
	case 7:
		goto aY
	case 18:
		goto aX
	case 20:
		goto aW
	case 23:
		goto ax
	case 34:
		goto aV
	case 38:
		goto aU
	case 53:
		goto aT
	case 57:
		goto aS
	case 58:
		goto al
	case 61:
		goto aR
	case 89:
		goto aQ
	case 98:
		goto au
	case 111:
		goto ay
	case 112:
		goto aw
	case 114:
		bb = 25397712
		goto t
	case 118:
		goto aP
	case 128:
		goto aO
	case 136:
		goto ak
	case 142:
		goto aj
	case 185:
		goto at
	case 186:
		goto az
	case 197:
		goto aM
	case 199:
		goto as
	case 230:
		goto ai
	case 252:
		goto ah
	case 288:
		goto aL
	case 303:
		goto aZ
	case 332:
		goto ar
	case 344:
		goto aq
	case 346:
		goto ap
	case 350:
		goto ao
	case 374:
		goto aK
	case 387:
		goto ag
	case 401:
		goto ae
	case 408:
		goto af
	case 415:
		goto av
	case 417:
		goto aJ
	case 418:
		goto ad
	case 422:
		goto aI
	case 423:
		goto aH
	case 447:
		goto a0
	case 448:
		goto aG
	case 451:
		goto aF
	case 470:
		goto aE
	case 475:
		goto aD
	case 477:
		goto aC
	case 489:
		goto aB
	case 491:
		goto aA
	case 502:
		goto ac
	case 508:
		goto aN
	default:
		goto ab
	}
X:
	bd = base.B2i32(uint32(bc) <= 8)
	goto Y
L:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ez = *(*int64)(unsafe.Add(a, uint32(l0+cH<<5+628)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cI = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if uint32(cI) <= 31 {
		goto a1
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ad = (0-ac)&7 + ac
	ae = ad + 32
	cK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if base.B2i32(uint32(cK) < uint32(ae))|base.B2i32(uint32(ae) < uint32(ac)) != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ae
	if ad != 0 {
		i = ad
		goto v
	}
u:
	m.StepsLeft = b - 1
	cL = Fn2611(m, C, 32)
	a = m.M
	b = m.StepsLeft
	af = cL
a2:
	if af != 0 {
		i = af
		goto v
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(cM)+73)) = uint8(cN)
	e = r
	goto b
v:
	cO = 1025
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cO)
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cx
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = cx
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 16
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	cQ = cP & 248
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(cQ)
	j = i
	goto M
a1:
	m.StepsLeft = b - 1
	cJ = Fn2612(m, C, 32)
	a = m.M
	b = m.StepsLeft
	af = cJ
	goto a2
q:
	cX = 1062
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(cX)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	cZ = cY & 248
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(cZ)
	cy = *(*int64)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ah
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bg
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = cy
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if bh&6 == bg {
		goto a3
	}
	if bh&16384 == 0 {
		goto a4
	}
	eA = int64(uint64(cy) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(j)+8)) = uint32(eA)
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(c2))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = g + 12
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = c3 + 1
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if bi == 1026 {
		goto a5
	}
	bm = bi
a6:
	if bm != 1047 {
		k = j
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = c4 | 1
	k = j
	goto c
N:
	m.StepsLeft = b - 1
	cS = Fn2612(m, E, 20)
	a = m.M
	b = m.StepsLeft
	al = cS
	goto O
a3:
	k = g
	goto c
a4:
	k = g
	goto c
a5:
	bj = g
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+24))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	if bl == 1026 {
		bj = bk
		goto a7
	}
	bm = bl
	goto a6
i:
	dP = base.B2i32(l3 == 2)
	if dP == 0 {
		goto a8
	}
a9:
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(bS)+33)))
	dS = dR & 65023
	*(*uint16)(unsafe.Add(a, uint32(bS)+33)) = uint16(dS)
	if l3 == 2 {
		goto ba
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bT = dT
bb:
	N = 0
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	m.StepsLeft = b - 1
	dV = Fn3164(m, bT, dU, aL)
	a = m.M
	b = m.StepsLeft
	if dV == N {
		e = N
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dW = m.G0
	aN = dW - 32
	m.G0 = aN
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aL != 0 {
		goto bc
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if dY == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	aO = int32(base.Ui32(int32(2107560900)) >> (uint(bU) % 32))
	bV = *(*int32)(unsafe.Add(a, uint32(z+aO<<2)))
	if bV == 0 {
		goto d
	}
	bW = 32 - bU
	if z != 0 {
		goto bd
	}
	bX = 0
be:
	bY = z + bX<<2
	if bV&-2 == 2107560900 {
		goto bf
	}
bg:
	b0 = -1
	b1 = int32(int64(b0<<(uint(bW)%32)) ^ int64(b0))
	b2 = b1 & (aO + 1)
	b3 = *(*int32)(unsafe.Add(a, uint32(z+b2<<2)))
	if b3 == 0 {
		goto d
	}
	aP = 2
	aQ = b2
	b4 = b3
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b4&-2 == 2107560900 {
		goto bi
	}
bj:
	b6 = (aP + aQ) & b1
	b7 = *(*int32)(unsafe.Add(a, uint32(z+b6<<2)))
	if b7 != 0 {
		aP = aP + 1
		aQ = b6
		b4 = b7
		goto bh
	}
d:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	if d4&16 != 0 {
		goto h
	}
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(y)+68)))
	if d5&7 == 3 {
		goto h
	}
	O = 1
j:
	m.G0 = aN + 32
	if O == 0 {
		e = N
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d8 = m.G0
	aU = d8 - 32
	m.G0 = aU
	P = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aL != 0 {
		goto bk
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	if ea == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+8)))
	aV = int32(base.Ui32(int32(79752416)) >> (uint(cd) % 32))
	ce = *(*int32)(unsafe.Add(a, uint32(B+aV<<2)))
	if ce == 0 {
		goto e
	}
	cf = 32 - cd
	if B != 0 {
		goto bl
	}
	cg = 0
bm:
	ch = B + cg<<2
	if ce&-2 == 79752416 {
		goto bn
	}
bo:
	cj = -1
	ck = int32(int64(cj<<(uint(cf)%32)) ^ int64(cj))
	cl = ck & (aV + 1)
	cm = *(*int32)(unsafe.Add(a, uint32(B+cl<<2)))
	if cm == 0 {
		goto e
	}
	aW = 2
	aX = cl
	cn = cm
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn&-2 == 79752416 {
		goto bq
	}
br:
	cp = (aW + aX) & ck
	cq = *(*int32)(unsafe.Add(a, uint32(B+cp<<2)))
	if cq != 0 {
		aW = aW + 1
		aX = cp
		cn = cq
		goto bp
	}
e:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(P)+5)))
	if eg&16 != 0 {
		goto k
	}
	Q = 1
l:
	m.G0 = aU + 32
	if Q == 0 {
		e = N
		goto b
	}
ba:
	a0 = 0
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(ej)+96))
	m.StepsLeft = b - 1
	ek = Fn2617(m, l0, cw)
	a = m.M
	b = m.StepsLeft
	if ek == a0 {
		e = a0
		goto b
	}
	m.StepsLeft = b - 1
	Fn2678(m, h+4, l0, cw)
	a = m.M
	b = m.StepsLeft
	el = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if el == 0 {
		e = a0
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	en = *(*int32)(unsafe.Add(a, uint32(R)+32))
	if uint32(en) <= 27 {
		goto bs
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if S == 0 {
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	a2 = (0-a1)&7 + a1
	a3 = a2 + 28
	ep = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if base.B2i32(uint32(ep) < uint32(a3))|base.B2i32(uint32(a3) < uint32(a1)) != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = a3
	if a2 != 0 {
		l = a2
		goto x
	}
w:
	m.StepsLeft = b - 1
	eq = Fn2611(m, R, 28)
	a = m.M
	b = m.StepsLeft
	a4 = eq
bt:
	if a4 != 0 {
		l = a4
		goto x
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	es = 1
	*(*uint8)(unsafe.Add(a, uint32(er)+73)) = uint8(es)
	e = 0
	goto b
m:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	bO = 32772
	if do&bO != bO {
		w = bN
		goto i
	}
	bP = 0
	bQ = 536871015
	dp = m.G0
	n = dp - 32
	m.G0 = n
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eH = *(*int64)(unsafe.Add(a, uint32(l0+dq<<5+628)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	dr = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if uint32(dr) <= 23 {
		goto bu
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J == 0 {
		goto y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aG = (0-aF)&7 + aF
	aH = aG + 24
	dt = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if base.B2i32(uint32(dt) < uint32(aH))|base.B2i32(uint32(aH) < uint32(aF)) != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aH
	if aG != 0 {
		o = aG
		goto z
	}
y:
	m.StepsLeft = b - 1
	du = Fn2611(m, I, 24)
	a = m.M
	b = m.StepsLeft
	aI = du
bv:
	if aI != 0 {
		o = aI
		goto z
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	dw = 1
	*(*uint8)(unsafe.Add(a, uint32(dv)+73)) = uint8(dw)
	L = 0
A:
	m.G0 = n + 32
	if L == 0 {
		e = bP
		goto b
	}
	m.StepsLeft = b - 1
	dN = Fn2727(m, l0+920, k, L)
	a = m.M
	b = m.StepsLeft
	if dN == 0 {
		e = bP
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = dO
	goto i
P:
	d = h + 4
	bp = u + 60
	an = 536871015
	ao = 0
	c7 = m.G0
	f = c7 - 16
	q = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+392)))
	if c8 != 0 {
		goto bw
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	bD = bC << 4
	if bC != 0 {
		goto bx
	}
by:
	df = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(df)
	bI = bD + q + 8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bI
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
B:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if dh == 1 {
		goto bz
	}
	dj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dj == 0 {
		goto C
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1 < uint32(dl) {
		goto m
	}
C:
	m.StepsLeft = b - 1
	dm = Fn2726(m, bp, u, h+4, 536871015, 3, -1, 1)
	a = m.M
	b = m.StepsLeft
	if dm != 0 {
		goto m
	}
	e = 0
	goto b
n:
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(bM)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	goto B
o:
	aA = base.I32_wrap_i64(int64(uint64(V) >> 32))
	aB = base.I32_wrap_i64(V)
	if aB == 0 {
		goto bA
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1 < uint32(dg) {
		goto bB
	}
	bL = 0
bC:
	aC = aB
	aD = aA
	aE = bL
	goto n
bw:
	G = -934151826
	bq = 0
	H = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if H == bq {
		aC = ao
		aD = ao
		aE = bq
		goto n
	}
	cz = *(*int64)(unsafe.Add(a, uint32(q)))
	br = base.I32_wrap_i64(cz) & 255
	ap = int32(uint32(G) >> (uint(br) % 32))
	bs = 2
	aq = H + ap<<(uint(bs)%32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aq
	bt = 32 - br
	bu = H + int32(1)<<(uint(bt)%32)<<(uint(bs)%32) + ap<<4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bu
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar == 0 {
		goto bD
	}
	if ar&-2 != G {
		goto D
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if an != c9 {
		goto D
	}
	eC = *(*int64)(unsafe.Add(a, uint32(f)+8))
	V = eC
	goto o
bD:
	eB = *(*int64)(unsafe.Add(a, uint32(f)+8))
	V = eB
	goto o
D:
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(da)
	bv = -1
	eD = *(*int64)(unsafe.Add(a, uint32(f)))
	as = H
	bw = ap
	at = 1
	au = ar
	bx = aq
	by = ao
	a5 = cz
	a6 = eD
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if by != 0 {
		s = as
		av = f
		T = a5
		U = a6
		aw = 1
		goto E
	}
	if au == 1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = au | 1
	eF = *(*int64)(unsafe.Add(a, uint32(q)))
	db = *(*int32)(unsafe.Add(a, uint32(q)+8))
	s = db
	av = f + 8
	T = eF
	U = a6
	aw = 0
E:
	ax = (bw + at) & int32(int64(bv<<(uint(bt)%32))^int64(bv))
	ay = s + ax<<2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ay
	if s != 0 {
		goto bG
	}
	bz = 0
bH:
	bA = s + bz<<2 + ax<<4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bA
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az != 0 {
		goto bI
	}
	bB = av
bJ:
	*(*int64)(unsafe.Add(a, uint32(f))) = U
	eG = *(*int64)(unsafe.Add(a, uint32(bB)))
	V = eG
	goto o
bF:
	eE = *(*int64)(unsafe.Add(a, uint32(f)+8))
	s = as
	av = f
	T = a5
	U = eE
	aw = 1
	goto E
bG:
	bz = int32(1) << (uint(32-base.I32_wrap_i64(T)&255) % 32)
	goto bH
F:
	as = s
	bw = ax
	at = at + 1
	au = az
	bx = ay
	by = aw
	a5 = T
	a6 = U
	goto bE
bI:
	if az&-2 != G {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bA)))
	if an != dc {
		goto F
	}
	bB = f + 8
	goto bJ
bx:
	bE = bD
	v = q + 8
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(v)))
	if dd == an {
		goto bL
	}
	bG = 16
	bH = bE - bG
	if bH != 0 {
		bE = bH
		v = v + bG
		goto bK
	}
	goto by
bL:
	de = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(de)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bF
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	goto B
bA:
	bK = 0
	aC = bK
	aD = aA
	aE = bK
	goto n
bB:
	bL = aB
	goto bC
bz:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(h)+29)))
	if di == 0 {
		goto C
	}
	goto m
z:
	dx = 1030
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(dx)
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+20)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aJ
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = eH
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	dz = dy & 248
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(dz)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aJ
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if dA != 0 {
		goto G
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(K)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+4)))
	if dC&7 != 0 {
		goto H
	}
	dD = *(*int32)(unsafe.Add(a, uint32(K)+96))
	if bR != dD {
		goto H
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+460))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+32))
	if dG == 0 {
		goto G
	}
H:
	dH = *(*int32)(unsafe.Add(a, uint32(bR)+24))
	dI = *(*int32)(unsafe.Add(a, uint32(K)+160))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dL
	eI = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = eI
	aK = 0
	m.StepsLeft = b - 1
	dM = Fn3150(m, dK, dJ, bQ, aK, dI, dH, n)
	a = m.M
	b = m.StepsLeft
	if dM == aK {
		L = aK
		goto A
	}
G:
	L = o
	goto A
bu:
	m.StepsLeft = b - 1
	ds = Fn2612(m, I, 24)
	a = m.M
	b = m.StepsLeft
	aI = ds
	goto bv
a8:
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+168))
	if dQ == 0 {
		bT = w
		goto bb
	}
	goto a9
bM:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+92)))
	if d6 == 0 {
		goto bM
	}
	b9 = aN + 4
	ca = x + 60
	cb = 536871021
	m.StepsLeft = b - 1
	Fn2725(m, b9, ca, cb)
	a = m.M
	b = m.StepsLeft
	cc = 0
	m.StepsLeft = b - 1
	aS = Fn2726(m, ca, x, b9, cb, 3, -1, cc)
	a = m.M
	b = m.StepsLeft
	if aS == cc {
		O = aS
		goto j
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = d7 | 131072
	O = aS
	goto j
bc:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	if dX&2 != 0 {
		goto h
	}
	O = 1
	goto j
bd:
	bX = int32(1) << (uint(bW) % 32)
	goto be
I:
	b8 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if b8 == 0 {
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+b8<<3-8)))
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+160))
	if uint32(d3) <= uint32(d2) {
		goto h
	}
	goto d
bf:
	bZ = bY + aO*84
	dZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if dZ == 536871021 {
		aR = bZ
		goto I
	}
	goto bg
bi:
	b5 = bY + aQ*84
	d0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if d0 == 536871021 {
		aR = b5
		goto I
	}
	goto bj
bN:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(A)+92)))
	if eh == 0 {
		goto bN
	}
	cs = aU + 4
	ct = A + 60
	cu = 536871017
	m.StepsLeft = b - 1
	Fn2725(m, cs, ct, cu)
	a = m.M
	b = m.StepsLeft
	cv = 0
	m.StepsLeft = b - 1
	aZ = Fn2726(m, ct, A, cs, cu, 3, -1, cv)
	a = m.M
	b = m.StepsLeft
	if aZ == cv {
		Q = aZ
		goto l
	}
	ei = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ei | 536870912
	Q = aZ
	goto l
bk:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+7)))
	if d9&32 != 0 {
		goto k
	}
	Q = 1
	goto l
bl:
	cg = int32(1) << (uint(cf) % 32)
	goto bm
J:
	cr = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if cr == 0 {
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+cr<<3-8)))
	ef = *(*int32)(unsafe.Add(a, uint32(A)+160))
	if uint32(ef) <= uint32(ee) {
		goto k
	}
	goto e
bn:
	ci = ch + aV*84
	eb = *(*int32)(unsafe.Add(a, uint32(ci)))
	if eb == 536871017 {
		aY = ci
		goto J
	}
	goto bo
bq:
	co = ch + aX*84
	ec = *(*int32)(unsafe.Add(a, uint32(co)))
	if ec == 536871017 {
		aY = co
		goto J
	}
	goto br
x:
	et = 1077
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(et)
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	ev = eu & 248
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(ev)
	eJ = *(*int64)(unsafe.Add(a, uint32(k)+4))
	ew = 7
	*(*uint8)(unsafe.Add(a, uint32(l)+24)) = uint8(ew)
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = em
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = eJ
	e = l
	goto b
bs:
	m.StepsLeft = b - 1
	eo = Fn2612(m, R, 28)
	a = m.M
	b = m.StepsLeft
	a4 = eo
	goto bt
}
func Fn2885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cA, h, cB, a7, W, cC, X, t, Y, Z, cD, cE, cF, a8, a9, cG int32
	var ba, aa, p, bb, c, ab, bc, bd, be, bf, r, cH, C, cI, cJ, D int32
	var ac, ad, ae, cK, cL, af, cM, cN, i, cO, cP, cQ, j, ag, ah, E int32
	var cR, cS, F, ai, aj, ak, cT, cU, al, cV, cW, g, cX, cY, cZ, bg int32
	var c0, c1, bh, c2, c3, bi, bj, bk, bl, bm, c4, k, u, c5, am, bn int32
	var bo, c6, d, bp, an, ao, c7, f, q, c8, G, bq, H, br, ap, bs int32
	var aq, bt, bu, ar, c9, da, bv, as, bw, at, au, bx, by, db, s, av int32
	var aw, ax, ay, bz, bA, az, dc, bB, bC, bD, bE, v, dd, de, bF, bG int32
	var bH, df, bI, bJ, aA, aB, bK, dg, bL, aC, aD, aE, bM, dh, di, dj int32
	var dk, dl, dm, bN, dn, do, bO, bP, bQ, dp, n, dq, I, dr, ds, J int32
	var aF, aG, aH, dt, du, aI, dv, dw, o, dx, aJ, dy, dz, dA, K, bR int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, aK, dM, L, dN, dO int32
	var w, dP, dQ, bS, dR, dS, dT, bT, N, dU, aL, dV, x, aM, dW, aN int32
	var y, dX, dY, z, bU, aO, bV, bW, bX, bY, bZ, dZ, b0, b1, b2, b3 int32
	var aP, aQ, b4, b5, d0, b6, b7, aR, b8, d1, d2, d3, d4, d5, d6, b9 int32
	var ca, cb, cc, aS, d7, O, A, aT, d8, aU, P, d9, ea, B, cd, aV int32
	var ce, cf, cg, ch, ci, eb, cj, ck, cl, cm, aW, aX, cn, co, ec, cp int32
	var cq, aY, cr, ed, ee, ef, eg, eh, cs, ct, cu, cv, aZ, ei, Q, a0 int32
	var ej, cw, ek, el, em, R, en, eo, S, a1, a2, a3, ep, eq, a4, er int32
	var es, l, et, eu, ev, ew, ex, ey, e int32
	var ez, cx, cy, eA, cz, eB, eC, eD, a5, a6, eE, eF, T, U, eG, V int64
	var eH, eI, eJ int64
	cA = m.G0
	h = cA - 32
	m.G0 = h
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	W = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if l4 == 0 {
		goto K
	}
	r = 0
	if base.B2i32(W&6 == r)|base.B2i32(W&16384 == r) == r {
		goto L
	}
	j = r
M:
	ag = 0
	m.StepsLeft = b - 1
	ah = Fn2839(m, l0, l1, l2, 1, ag, ag)
	a = m.M
	b = m.StepsLeft
	if ah == ag {
		e = r
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cR = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if uint32(cR) <= 19 {
		goto N
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aj = (0-ai)&7 + ai
	ak = aj + 20
	cT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if base.B2i32(uint32(cT) < uint32(ak))|base.B2i32(uint32(ak) < uint32(ai)) != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ak
	if aj != 0 {
		g = aj
		goto q
	}
p:
	m.StepsLeft = b - 1
	cU = Fn2611(m, E, 20)
	a = m.M
	b = m.StepsLeft
	al = cU
O:
	if al != 0 {
		g = al
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	cW = 1
	*(*uint8)(unsafe.Add(a, uint32(cV)+73)) = uint8(cW)
	e = r
b:
	m.G0 = h + 32
	m.StepsLeft = b
	return e
f:
	ex = *(*int32)(unsafe.Add(a, uint32(Y)+148))
	ey = 1
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(ey)
	e = X
	goto b
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	bn = 32772
	bo = 0
	if base.B2i32(am&bn != bn)&(base.B2i32(am&6 == bo)|base.B2i32(am&16384 == bo)) != 0 {
		w = u
		goto i
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+92)))
	if c6 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+33)))
	X = 0
	m.StepsLeft = b - 1
	t = Fn2833(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if t == X {
		e = X
		goto b
	}
	if W&256|cC&64 != 0 {
		k = t
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+5)))
	if cD&1 == 0 {
		goto Q
	}
R:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+88)))
	if cF&32 != 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+104))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if a9 == 0 {
		k = t
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = a9 << 2
	aa = cG
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(aa)))
	if p <= 537002839 {
		goto T
	}
	switch p - 537003151 {
	case 0:
		goto U
	case 1, 2, 3, 4, 5, 6, 7:
		goto g
	case 8:
		goto V
	default:
	}
	if p == 537002840 {
		goto W
	}
	if p != 537003535 {
		goto g
	}
	c = 25398120
a:
	if c == 0 {
		goto r
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ab == 126 {
		goto r
	}
	bc = ab - 63
	if int32(1)<<(uint(bc)%32)&273 != 0 {
		goto X
	}
	bd = 0
Y:
	if bd != 0 {
		goto f
	}
	if uint32((ab-79)&255) < 250 {
		goto s
	}
	goto f
Q:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+33)))
	if cE&64 == 0 {
		k = t
		goto c
	}
	goto R
Z:
	k = t
	goto c
s:
	be = 4
	bf = ba - be
	if bf != 0 {
		ba = bf
		aa = aa + be
		goto S
	}
	goto Z
r:
	if base.B2i32(p == 536870925)|base.B2i32(p == 536871040) != 0 {
		goto f
	}
	goto s
aa:
	c = 25398056
	goto a
t:
	c = bb
	goto a
g:
	bb = 0
	goto t
ab:
	if p == 537002652 {
		goto aa
	}
	goto g
ac:
	c = 25398160
	goto a
ad:
	c = 25398152
	goto a
ae:
	c = 25398144
	goto a
af:
	c = 25398136
	goto a
ag:
	c = 25398128
	goto a
ah:
	c = 25398112
	goto a
ai:
	c = 25398104
	goto a
aj:
	c = 25398096
	goto a
ak:
	c = 25398088
	goto a
al:
	c = 25398080
	goto a
am:
	c = 25398072
	goto a
an:
	c = 25398064
	goto a
ao:
	c = 25398048
	goto a
ap:
	c = 25398040
	goto a
aq:
	c = 25398032
	goto a
ar:
	c = 25398024
	goto a
as:
	c = 25398016
	goto a
at:
	c = 25398008
	goto a
au:
	c = 25398000
	goto a
av:
	c = 25397992
	goto a
aw:
	c = 25397984
	goto a
ax:
	c = 25397976
	goto a
ay:
	c = 25397968
	goto a
az:
	c = 25397960
	goto a
aA:
	c = 25397952
	goto a
aB:
	c = 25397944
	goto a
aC:
	c = 25397936
	goto a
aD:
	c = 25397928
	goto a
aE:
	c = 25397920
	goto a
aF:
	c = 25397912
	goto a
aG:
	c = 25397904
	goto a
aH:
	c = 25397896
	goto a
aI:
	c = 25397888
	goto a
aJ:
	c = 25397880
	goto a
aK:
	c = 25397872
	goto a
aL:
	c = 25397864
	goto a
aM:
	c = 25397856
	goto a
V:
	c = 25397848
	goto a
U:
	c = 25397840
	goto a
aN:
	c = 25397832
	goto a
aO:
	c = 25397824
	goto a
aP:
	c = 25397816
	goto a
aQ:
	c = 25397808
	goto a
W:
	c = 25397800
	goto a
aR:
	c = 25397792
	goto a
aS:
	c = 25397784
	goto a
aT:
	c = 25397776
	goto a
aU:
	c = 25397768
	goto a
aV:
	c = 25397760
	goto a
aW:
	c = 25397752
	goto a
aX:
	c = 25397744
	goto a
aY:
	c = 25397736
	goto a
aZ:
	c = 25397728
	goto a
a0:
	c = 25397720
	goto a
T:
	switch p - 536870934 {
	case 0:
		goto an
	case 1, 2, 3, 5, 6, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 54, 55, 56, 59, 60, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 90, 91, 92, 93, 94, 95, 96, 97, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 113, 115, 116, 117, 119, 120, 121, 122, 123, 124, 125, 126, 127, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 167, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 187, 188, 189, 190, 191, 192, 193, 194, 195, 196, 198, 200, 201, 202, 203, 204, 205, 206, 207, 208, 209, 210, 211, 212, 213, 214, 215, 216, 217, 218, 219, 220, 221, 222, 223, 224, 225, 226, 227, 228, 229, 231, 232, 233, 234, 235, 236, 237, 238, 239, 240, 241, 242, 243, 244, 245, 246, 247, 248, 249, 250, 251, 253, 254, 255, 256, 257, 258, 259, 260, 261, 262, 263, 264, 265, 266, 267, 268, 269, 270, 271, 272, 273, 274, 275, 276, 277, 278, 279, 280, 281, 282, 283, 284, 285, 286, 287, 289, 290, 291, 292, 293, 294, 295, 296, 297, 298, 299, 300, 301, 302, 304, 305, 306, 307, 308, 309, 310, 311, 312, 313, 314, 315, 316, 317, 318, 319, 320, 321, 322, 323, 324, 325, 326, 327, 328, 329, 330, 331, 333, 334, 335, 336, 337, 338, 339, 340, 341, 342, 343, 345, 347, 348, 349, 351, 352, 353, 354, 355, 356, 357, 358, 359, 360, 361, 362, 363, 364, 365, 366, 367, 368, 369, 370, 371, 372, 373, 375, 376, 377, 378, 379, 380, 381, 382, 383, 384, 385, 386, 388, 389, 390, 391, 392, 393, 394, 395, 396, 397, 398, 399, 400, 402, 403, 404, 405, 406, 407, 409, 410, 411, 412, 413, 414, 416, 419, 420, 421, 424, 425, 426, 427, 428, 429, 430, 431, 432, 433, 434, 435, 436, 437, 438, 439, 440, 441, 442, 443, 444, 445, 446, 449, 450, 452, 453, 454, 455, 456, 457, 458, 459, 460, 461, 462, 463, 464, 465, 466, 467, 468, 469, 471, 472, 473, 474, 476, 478, 479, 480, 481, 482, 483, 484, 485, 486, 487, 488, 490, 492, 493, 494, 495, 496, 497, 498, 499, 500, 501, 503, 504, 505, 506, 507:
		goto g
	case 4:
		goto am
	case 7:
		goto aY
	case 18:
		goto aX
	case 20:
		goto aW
	case 23:
		goto ax
	case 34:
		goto aV
	case 38:
		goto aU
	case 53:
		goto aT
	case 57:
		goto aS
	case 58:
		goto al
	case 61:
		goto aR
	case 89:
		goto aQ
	case 98:
		goto au
	case 111:
		goto ay
	case 112:
		goto aw
	case 114:
		bb = 25397712
		goto t
	case 118:
		goto aP
	case 128:
		goto aO
	case 136:
		goto ak
	case 142:
		goto aj
	case 185:
		goto at
	case 186:
		goto az
	case 197:
		goto aM
	case 199:
		goto as
	case 230:
		goto ai
	case 252:
		goto ah
	case 288:
		goto aL
	case 303:
		goto aZ
	case 332:
		goto ar
	case 344:
		goto aq
	case 346:
		goto ap
	case 350:
		goto ao
	case 374:
		goto aK
	case 387:
		goto ag
	case 401:
		goto ae
	case 408:
		goto af
	case 415:
		goto av
	case 417:
		goto aJ
	case 418:
		goto ad
	case 422:
		goto aI
	case 423:
		goto aH
	case 447:
		goto a0
	case 448:
		goto aG
	case 451:
		goto aF
	case 470:
		goto aE
	case 475:
		goto aD
	case 477:
		goto aC
	case 489:
		goto aB
	case 491:
		goto aA
	case 502:
		goto ac
	case 508:
		goto aN
	default:
		goto ab
	}
X:
	bd = base.B2i32(uint32(bc) <= 8)
	goto Y
L:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ez = *(*int64)(unsafe.Add(a, uint32(l0+cH<<5+628)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cI = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if uint32(cI) <= 31 {
		goto a1
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ad = (0-ac)&7 + ac
	ae = ad + 32
	cK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if base.B2i32(uint32(cK) < uint32(ae))|base.B2i32(uint32(ae) < uint32(ac)) != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ae
	if ad != 0 {
		i = ad
		goto v
	}
u:
	m.StepsLeft = b - 1
	cL = Fn2611(m, C, 32)
	a = m.M
	b = m.StepsLeft
	af = cL
a2:
	if af != 0 {
		i = af
		goto v
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(cM)+73)) = uint8(cN)
	e = r
	goto b
v:
	cO = 1025
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cO)
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cx
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = cx
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 16
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	cQ = cP & 248
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(cQ)
	j = i
	goto M
a1:
	m.StepsLeft = b - 1
	cJ = Fn2612(m, C, 32)
	a = m.M
	b = m.StepsLeft
	af = cJ
	goto a2
q:
	cX = 1062
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(cX)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	cZ = cY & 248
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(cZ)
	cy = *(*int64)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ah
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bg
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = cy
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if bh&6 == bg {
		goto a3
	}
	if bh&16384 == 0 {
		goto a4
	}
	eA = int64(uint64(cy) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(j)+8)) = uint32(eA)
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(c2))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = g + 12
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = c3 + 1
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if bi == 1026 {
		goto a5
	}
	bm = bi
a6:
	if bm != 1047 {
		k = j
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = c4 | 1
	k = j
	goto c
N:
	m.StepsLeft = b - 1
	cS = Fn2612(m, E, 20)
	a = m.M
	b = m.StepsLeft
	al = cS
	goto O
a3:
	k = g
	goto c
a4:
	k = g
	goto c
a5:
	bj = g
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+24))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	if bl == 1026 {
		bj = bk
		goto a7
	}
	bm = bl
	goto a6
i:
	dP = base.B2i32(l3 == 2)
	if dP == 0 {
		goto a8
	}
a9:
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(bS)+33)))
	dS = dR & 65023
	*(*uint16)(unsafe.Add(a, uint32(bS)+33)) = uint16(dS)
	if l3 == 2 {
		goto ba
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bT = dT
bb:
	N = 0
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	m.StepsLeft = b - 1
	dV = Fn3164(m, bT, dU, aL)
	a = m.M
	b = m.StepsLeft
	if dV == N {
		e = N
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dW = m.G0
	aN = dW - 32
	m.G0 = aN
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aL != 0 {
		goto bc
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if dY == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	aO = int32(base.Ui32(int32(2107560900)) >> (uint(bU) % 32))
	bV = *(*int32)(unsafe.Add(a, uint32(z+aO<<2)))
	if bV == 0 {
		goto d
	}
	bW = 32 - bU
	if z != 0 {
		goto bd
	}
	bX = 0
be:
	bY = z + bX<<2
	if bV&-2 == 2107560900 {
		goto bf
	}
bg:
	b0 = -1
	b1 = int32(int64(b0<<(uint(bW)%32)) ^ int64(b0))
	b2 = b1 & (aO + 1)
	b3 = *(*int32)(unsafe.Add(a, uint32(z+b2<<2)))
	if b3 == 0 {
		goto d
	}
	aP = 2
	aQ = b2
	b4 = b3
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b4&-2 == 2107560900 {
		goto bi
	}
bj:
	b6 = (aP + aQ) & b1
	b7 = *(*int32)(unsafe.Add(a, uint32(z+b6<<2)))
	if b7 != 0 {
		aP = aP + 1
		aQ = b6
		b4 = b7
		goto bh
	}
d:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	if d4&16 != 0 {
		goto h
	}
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(y)+68)))
	if d5&7 == 3 {
		goto h
	}
	O = 1
j:
	m.G0 = aN + 32
	if O == 0 {
		e = N
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d8 = m.G0
	aU = d8 - 32
	m.G0 = aU
	P = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aL != 0 {
		goto bk
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	if ea == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+8)))
	aV = int32(base.Ui32(int32(79752416)) >> (uint(cd) % 32))
	ce = *(*int32)(unsafe.Add(a, uint32(B+aV<<2)))
	if ce == 0 {
		goto e
	}
	cf = 32 - cd
	if B != 0 {
		goto bl
	}
	cg = 0
bm:
	ch = B + cg<<2
	if ce&-2 == 79752416 {
		goto bn
	}
bo:
	cj = -1
	ck = int32(int64(cj<<(uint(cf)%32)) ^ int64(cj))
	cl = ck & (aV + 1)
	cm = *(*int32)(unsafe.Add(a, uint32(B+cl<<2)))
	if cm == 0 {
		goto e
	}
	aW = 2
	aX = cl
	cn = cm
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn&-2 == 79752416 {
		goto bq
	}
br:
	cp = (aW + aX) & ck
	cq = *(*int32)(unsafe.Add(a, uint32(B+cp<<2)))
	if cq != 0 {
		aW = aW + 1
		aX = cp
		cn = cq
		goto bp
	}
e:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(P)+5)))
	if eg&16 != 0 {
		goto k
	}
	Q = 1
l:
	m.G0 = aU + 32
	if Q == 0 {
		e = N
		goto b
	}
ba:
	a0 = 0
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(ej)+96))
	m.StepsLeft = b - 1
	ek = Fn2617(m, l0, cw)
	a = m.M
	b = m.StepsLeft
	if ek == a0 {
		e = a0
		goto b
	}
	m.StepsLeft = b - 1
	Fn2678(m, h+4, l0, cw)
	a = m.M
	b = m.StepsLeft
	el = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if el == 0 {
		e = a0
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	en = *(*int32)(unsafe.Add(a, uint32(R)+32))
	if uint32(en) <= 27 {
		goto bs
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if S == 0 {
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	a2 = (0-a1)&7 + a1
	a3 = a2 + 28
	ep = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if base.B2i32(uint32(ep) < uint32(a3))|base.B2i32(uint32(a3) < uint32(a1)) != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = a3
	if a2 != 0 {
		l = a2
		goto x
	}
w:
	m.StepsLeft = b - 1
	eq = Fn2611(m, R, 28)
	a = m.M
	b = m.StepsLeft
	a4 = eq
bt:
	if a4 != 0 {
		l = a4
		goto x
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	es = 1
	*(*uint8)(unsafe.Add(a, uint32(er)+73)) = uint8(es)
	e = 0
	goto b
m:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	bO = 32772
	if do&bO != bO {
		w = bN
		goto i
	}
	bP = 0
	bQ = 536871015
	dp = m.G0
	n = dp - 32
	m.G0 = n
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eH = *(*int64)(unsafe.Add(a, uint32(l0+dq<<5+628)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	dr = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if uint32(dr) <= 23 {
		goto bu
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J == 0 {
		goto y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aG = (0-aF)&7 + aF
	aH = aG + 24
	dt = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if base.B2i32(uint32(dt) < uint32(aH))|base.B2i32(uint32(aH) < uint32(aF)) != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aH
	if aG != 0 {
		o = aG
		goto z
	}
y:
	m.StepsLeft = b - 1
	du = Fn2611(m, I, 24)
	a = m.M
	b = m.StepsLeft
	aI = du
bv:
	if aI != 0 {
		o = aI
		goto z
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	dw = 1
	*(*uint8)(unsafe.Add(a, uint32(dv)+73)) = uint8(dw)
	L = 0
A:
	m.G0 = n + 32
	if L == 0 {
		e = bP
		goto b
	}
	m.StepsLeft = b - 1
	dN = Fn2727(m, l0+920, k, L)
	a = m.M
	b = m.StepsLeft
	if dN == 0 {
		e = bP
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = dO
	goto i
P:
	d = h + 4
	bp = u + 60
	an = 536871015
	ao = 0
	c7 = m.G0
	f = c7 - 16
	q = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+392)))
	if c8 != 0 {
		goto bw
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	bD = bC << 4
	if bC != 0 {
		goto bx
	}
by:
	df = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(df)
	bI = bD + q + 8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bI
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
B:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if dh == 1 {
		goto bz
	}
	dj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dj == 0 {
		goto C
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1 < uint32(dl) {
		goto m
	}
C:
	m.StepsLeft = b - 1
	dm = Fn2726(m, bp, u, h+4, 536871015, 3, -1, 1)
	a = m.M
	b = m.StepsLeft
	if dm != 0 {
		goto m
	}
	e = 0
	goto b
n:
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(bM)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	goto B
o:
	aA = base.I32_wrap_i64(int64(uint64(V) >> 32))
	aB = base.I32_wrap_i64(V)
	if aB == 0 {
		goto bA
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1 < uint32(dg) {
		goto bB
	}
	bL = 0
bC:
	aC = aB
	aD = aA
	aE = bL
	goto n
bw:
	G = -934151826
	bq = 0
	H = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if H == bq {
		aC = ao
		aD = ao
		aE = bq
		goto n
	}
	cz = *(*int64)(unsafe.Add(a, uint32(q)))
	br = base.I32_wrap_i64(cz) & 255
	ap = int32(uint32(G) >> (uint(br) % 32))
	bs = 2
	aq = H + ap<<(uint(bs)%32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aq
	bt = 32 - br
	bu = H + int32(1)<<(uint(bt)%32)<<(uint(bs)%32) + ap<<4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bu
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar == 0 {
		goto bD
	}
	if ar&-2 != G {
		goto D
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if an != c9 {
		goto D
	}
	eC = *(*int64)(unsafe.Add(a, uint32(f)+8))
	V = eC
	goto o
bD:
	eB = *(*int64)(unsafe.Add(a, uint32(f)+8))
	V = eB
	goto o
D:
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(da)
	bv = -1
	eD = *(*int64)(unsafe.Add(a, uint32(f)))
	as = H
	bw = ap
	at = 1
	au = ar
	bx = aq
	by = ao
	a5 = cz
	a6 = eD
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if by != 0 {
		s = as
		av = f
		T = a5
		U = a6
		aw = 1
		goto E
	}
	if au == 1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = au | 1
	eF = *(*int64)(unsafe.Add(a, uint32(q)))
	db = *(*int32)(unsafe.Add(a, uint32(q)+8))
	s = db
	av = f + 8
	T = eF
	U = a6
	aw = 0
E:
	ax = (bw + at) & int32(int64(bv<<(uint(bt)%32))^int64(bv))
	ay = s + ax<<2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ay
	if s != 0 {
		goto bG
	}
	bz = 0
bH:
	bA = s + bz<<2 + ax<<4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bA
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az != 0 {
		goto bI
	}
	bB = av
bJ:
	*(*int64)(unsafe.Add(a, uint32(f))) = U
	eG = *(*int64)(unsafe.Add(a, uint32(bB)))
	V = eG
	goto o
bF:
	eE = *(*int64)(unsafe.Add(a, uint32(f)+8))
	s = as
	av = f
	T = a5
	U = eE
	aw = 1
	goto E
bG:
	bz = int32(1) << (uint(32-base.I32_wrap_i64(T)&255) % 32)
	goto bH
F:
	as = s
	bw = ax
	at = at + 1
	au = az
	bx = ay
	by = aw
	a5 = T
	a6 = U
	goto bE
bI:
	if az&-2 != G {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bA)))
	if an != dc {
		goto F
	}
	bB = f + 8
	goto bJ
bx:
	bE = bD
	v = q + 8
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(v)))
	if dd == an {
		goto bL
	}
	bG = 16
	bH = bE - bG
	if bH != 0 {
		bE = bH
		v = v + bG
		goto bK
	}
	goto by
bL:
	de = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(de)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bF
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	goto B
bA:
	bK = 0
	aC = bK
	aD = aA
	aE = bK
	goto n
bB:
	bL = aB
	goto bC
bz:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(h)+29)))
	if di == 0 {
		goto C
	}
	goto m
z:
	dx = 1030
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(dx)
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+20)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aJ
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = eH
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	dz = dy & 248
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(dz)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aJ
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+940)))
	if dA != 0 {
		goto G
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(K)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+4)))
	if dC&7 != 0 {
		goto H
	}
	dD = *(*int32)(unsafe.Add(a, uint32(K)+96))
	if bR != dD {
		goto H
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+460))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+32))
	if dG == 0 {
		goto G
	}
H:
	dH = *(*int32)(unsafe.Add(a, uint32(bR)+24))
	dI = *(*int32)(unsafe.Add(a, uint32(K)+160))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dL
	eI = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = eI
	aK = 0
	m.StepsLeft = b - 1
	dM = Fn3150(m, dK, dJ, bQ, aK, dI, dH, n)
	a = m.M
	b = m.StepsLeft
	if dM == aK {
		L = aK
		goto A
	}
G:
	L = o
	goto A
bu:
	m.StepsLeft = b - 1
	ds = Fn2612(m, I, 24)
	a = m.M
	b = m.StepsLeft
	aI = ds
	goto bv
a8:
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+168))
	if dQ == 0 {
		bT = w
		goto bb
	}
	goto a9
bM:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+92)))
	if d6 == 0 {
		goto bM
	}
	b9 = aN + 4
	ca = x + 60
	cb = 536871021
	m.StepsLeft = b - 1
	Fn2725(m, b9, ca, cb)
	a = m.M
	b = m.StepsLeft
	cc = 0
	m.StepsLeft = b - 1
	aS = Fn2726(m, ca, x, b9, cb, 3, -1, cc)
	a = m.M
	b = m.StepsLeft
	if aS == cc {
		O = aS
		goto j
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = d7 | 131072
	O = aS
	goto j
bc:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	if dX&2 != 0 {
		goto h
	}
	O = 1
	goto j
bd:
	bX = int32(1) << (uint(bW) % 32)
	goto be
I:
	b8 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if b8 == 0 {
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+b8<<3-8)))
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+160))
	if uint32(d3) <= uint32(d2) {
		goto h
	}
	goto d
bf:
	bZ = bY + aO*84
	dZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if dZ == 536871021 {
		aR = bZ
		goto I
	}
	goto bg
bi:
	b5 = bY + aQ*84
	d0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if d0 == 536871021 {
		aR = b5
		goto I
	}
	goto bj
bN:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(A)+92)))
	if eh == 0 {
		goto bN
	}
	cs = aU + 4
	ct = A + 60
	cu = 536871017
	m.StepsLeft = b - 1
	Fn2725(m, cs, ct, cu)
	a = m.M
	b = m.StepsLeft
	cv = 0
	m.StepsLeft = b - 1
	aZ = Fn2726(m, ct, A, cs, cu, 3, -1, cv)
	a = m.M
	b = m.StepsLeft
	if aZ == cv {
		Q = aZ
		goto l
	}
	ei = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ei | 536870912
	Q = aZ
	goto l
bk:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+7)))
	if d9&32 != 0 {
		goto k
	}
	Q = 1
	goto l
bl:
	cg = int32(1) << (uint(cf) % 32)
	goto bm
J:
	cr = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if cr == 0 {
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+cr<<3-8)))
	ef = *(*int32)(unsafe.Add(a, uint32(A)+160))
	if uint32(ef) <= uint32(ee) {
		goto k
	}
	goto e
bn:
	ci = ch + aV*84
	eb = *(*int32)(unsafe.Add(a, uint32(ci)))
	if eb == 536871017 {
		aY = ci
		goto J
	}
	goto bo
bq:
	co = ch + aX*84
	ec = *(*int32)(unsafe.Add(a, uint32(co)))
	if ec == 536871017 {
		aY = co
		goto J
	}
	goto br
x:
	et = 1077
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(et)
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	ev = eu & 248
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(ev)
	eJ = *(*int64)(unsafe.Add(a, uint32(k)+4))
	ew = 7
	*(*uint8)(unsafe.Add(a, uint32(l)+24)) = uint8(ew)
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = em
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = eJ
	e = l
	goto b
bs:
	m.StepsLeft = b - 1
	eo = Fn2612(m, R, 28)
	a = m.M
	b = m.StepsLeft
	a4 = eo
	goto bt
}
func Fn3060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, t, u, ay, I, az, aA, aB, J, aC, K, aD, e, aE, aF, aG int32
	var L, v, aH, N, n, aI, aJ, aK, O, w, aL, P, aM, Q, aN, aO int32
	var aP, R, aQ, aR, aS, f, aT, aU, aV, S, x, T, aW, U, aX, aY int32
	var aZ, V, a0, a1, a2, g, a3, a4, a5, W, y, X, a6, Y, a7, a8 int32
	var a9, Z, ba, aa, bb, h, bc, bd, be, ab, z, ac, bf, ad, bg, bh int32
	var bi, ae, bj, bk, bl, i, bm, bn, bo, af, A, ag, B, C, bp, D int32
	var ah, bq, ai, aj, br, ak, bs, bt, bu, al, bv, bw, bx, j, by, bz int32
	var bA, am, E, bB, an, bC, o, bD, bE, ao, F, bF, bG, k, l, bH int32
	var q, bI, c, bJ, G, H, bK, r, bL, s, bM, ap int32
	var d, aq float64
	var ar, as, at, au, av, bN, bO, bP, bQ, aw, p int64
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	switch ax - 1034 {
	case 0:
		goto e
	default:
	case 2, 4:
		goto f
	case 8:
		goto g
	case 9:
		goto h
	case 10:
		goto i
	case 11:
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8602293
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p&-4294967296 == 8589934592 {
		goto k
	}
	ap = 0
l:
	*(*int32)(unsafe.Add(a, uint32(bM+s))) = base.I32_wrap_i64(p) | ap
	m.StepsLeft = b
	return 1
d:
	bK = m.G0
	r = bK - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	m.StepsLeft = b - 1
	bL = Fn10873(m, 8584077, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = bL
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+73)) = uint8(bJ)
	m.StepsLeft = b
	return 0
b:
	bH = m.G0
	q = bH - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	m.StepsLeft = b - 1
	bI = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = bI
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+73)) = uint8(bG)
	m.StepsLeft = b
	return 0
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bp + 1
	if C&-268435456 == 268435456 {
		goto n
	}
o:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ak == bs {
		goto p
	}
	al = ak
q:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = 2
	*(*uint8)(unsafe.Add(a, uint32(al+bv))) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = bx + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(by-j) <= 3 {
		goto r
	}
	am = j
s:
	E = am + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = E
	if uint32(E) <= uint32(j) {
		G = j
		H = E
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aw&-4294967296 == 8589934592 {
		goto t
	}
	an = 0
u:
	*(*int32)(unsafe.Add(a, uint32(bB+j))) = base.I32_wrap_i64(aw) | an
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bC-o) <= 3 {
		goto v
	}
	ao = o
w:
	F = ao + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = F
	if uint32(F) <= uint32(o) {
		G = o
		H = F
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(bF+o))) = C
	m.StepsLeft = b
	return 1
j:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bf + 1
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ad == bg {
		goto x
	}
	ae = ad
y:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = 4
	*(*uint8)(unsafe.Add(a, uint32(ae+bj))) = uint8(bk)
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = bl + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(bm-i) <= 3 {
		goto z
	}
	af = i
A:
	A = af + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	if uint32(A) <= uint32(i) {
		k = A
		l = i
		goto b
	}
	s = i
	p = bQ
	goto c
i:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = a6 + 1
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == a7 {
		goto B
	}
	Z = Y
C:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = 3
	*(*uint8)(unsafe.Add(a, uint32(Z+ba))) = uint8(aa)
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = bb + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(bc-h) <= uint32(aa) {
		goto D
	}
	ab = h
E:
	z = ab + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
	if uint32(z) <= uint32(h) {
		k = z
		l = h
		goto b
	}
	s = h
	p = bP
	goto c
h:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = aW + 1
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U == aX {
		goto F
	}
	V = U
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = 6
	*(*uint8)(unsafe.Add(a, uint32(V+a0))) = uint8(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(a3-g) <= 3 {
		goto H
	}
	W = g
I:
	y = W + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	if uint32(y) <= uint32(g) {
		k = y
		l = g
		goto b
	}
	s = g
	p = bO
	goto c
g:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = aM + 1
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q == aN {
		goto J
	}
	R = Q
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = 5
	*(*uint8)(unsafe.Add(a, uint32(R+aQ))) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = aS + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aT-f) <= 3 {
		goto L
	}
	S = f
M:
	x = S + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = x
	if uint32(x) <= uint32(f) {
		k = x
		l = f
		goto b
	}
	s = f
	p = bN
	goto c
e:
	d = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	ar = base.I64_reinterpret_f64(d)
	as = ar & 9223372036854775807
	at = 9218868437227405312
	t = 0
	if base.B2i32(ar == int64(-9223372036854775807-1))|base.B2i32(as == at)|base.B2i32(uint64(at) < uint64(as))|base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == t)|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == t)|base.F64_ne(d, base.F64_trunc(d))) == t {
		goto N
	}
	if base.F64_ne(d, d) != 0 {
		goto O
	}
	aq = d
P:
	au = base.I64_reinterpret_f64(aq)
Q:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = ay + 1
	av = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I == az {
		goto R
	}
	J = I
S:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(J+aC))) = uint8(K)
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = aD + K
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aE-e) <= 3 {
		goto T
	}
	L = e
U:
	v = L + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = v
	if uint32(v) <= uint32(e) {
		k = v
		l = e
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if av&-4294967296 == 8589934592 {
		goto V
	}
	N = 0
W:
	*(*int32)(unsafe.Add(a, uint32(aH+e))) = base.I32_wrap_i64(av) | N
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aI-n) <= 7 {
		goto X
	}
	O = n
Y:
	w = O + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
	if uint32(w) <= uint32(n) {
		k = w
		l = n
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(aL+n))) = au
	m.StepsLeft = b
	return 1
N:
	au = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(d)) | -541165879296
	goto Q
O:
	aq = math.Float64frombits(uint64(0x7ff8000000000000))
	goto P
R:
	m.StepsLeft = b - 1
	aA = Fn11088(m, l1, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		c = u
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = aB
	goto S
T:
	m.StepsLeft = b - 1
	aF = Fn11088(m, l1, 4, 128)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		c = u
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = aG
	goto U
V:
	N = -2147483648
	goto W
X:
	m.StepsLeft = b - 1
	aJ = Fn11088(m, l1, 8, 128)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		c = u
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = aK
	goto Y
J:
	m.StepsLeft = b - 1
	aO = Fn11088(m, l1, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		c = P
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = aP
	goto K
L:
	m.StepsLeft = b - 1
	aU = Fn11088(m, l1, 4, 128)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		c = P
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = aV
	goto M
F:
	m.StepsLeft = b - 1
	aY = Fn11088(m, l1, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		c = T
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = aZ
	goto G
H:
	m.StepsLeft = b - 1
	a4 = Fn11088(m, l1, 4, 128)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		c = T
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = a5
	goto I
B:
	m.StepsLeft = b - 1
	a8 = Fn11088(m, l1, 1, 128)
	a = m.M
	b = m.StepsLeft
	if a8 == 0 {
		c = X
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = a9
	goto C
D:
	m.StepsLeft = b - 1
	bd = Fn11088(m, l1, 4, 128)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		c = X
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = be
	goto E
x:
	m.StepsLeft = b - 1
	bh = Fn11088(m, l1, 1, 128)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		c = ac
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = bi
	goto y
z:
	m.StepsLeft = b - 1
	bn = Fn11088(m, l1, 4, 128)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		c = ac
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = bo
	goto A
n:
	D = C & 268435455
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+276))
	if uint32(ah) <= uint32(D) {
		G = D
		H = ah
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ag)+272))
	ai = 2
	aj = *(*int32)(unsafe.Add(a, uint32(bq+D<<(uint(ai)%32))))
	br = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = br | ai
	goto o
p:
	m.StepsLeft = b - 1
	bt = Fn11088(m, l1, 1, 128)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = bu
	goto q
r:
	m.StepsLeft = b - 1
	bz = Fn11088(m, l1, 4, 128)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		c = B
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = bA
	goto s
t:
	an = -2147483648
	goto u
v:
	m.StepsLeft = b - 1
	bD = Fn11088(m, l1, 4, 128)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		c = B
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = bE
	goto w
k:
	ap = -2147483648
	goto l
}
func Fn3431(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, C, b, ah, D, f, d, E, ai, h, s, aj, F, G, t, H int32
	var u, v, I, ak, al, am, J, l, K, L, N, O, P, n, Q, o int32
	var R, w, an, S, ao, T, g, e, ap, aq, i, x, ar, U, V, y int32
	var W, z, A, X, as, at, au, Y, p, Z, aa, ab, ac, ad, q, ae int32
	var r, af, B, av, ag, j int32
	k = 0
	if l1 != 0 {
		goto f
	}
	C = 96
g:
	b = l0 + C
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	D = ah & -1024
	if D == 0 {
		j = k
		goto a
	}
	f = base.I32_ctz(D)
	if 16 < uint32(f) {
		j = k
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+f<<2)))
	m.StepsLeft = c - 1
	E = Fn3434(m, d, b)
	a = m.M
	c = m.StepsLeft
	if E != 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+68))
	T = ao & -2048
	if T == 0 {
		j = k
		goto a
	}
	g = base.I32_ctz(T)
	if 16 < uint32(g) {
		j = k
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+g<<2)))
	m.StepsLeft = c - 1
	ap = Fn3434(m, e, b)
	a = m.M
	c = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = e - aq + 16
	if int32(uint32(i)>>(uint(g-base.B2i32(7 < uint32(g))+5)%32)) != 0 {
		goto b
	}
	if 17 <= uint32(g) {
		goto i
	}
	x = b + g<<2
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if ar == e {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = -2
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(y&W))) = z | y&A
	*(*int32)(unsafe.Add(a, uint32(z&W)+4)) = y | z&A
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	X = A << (uint(g) % 32)
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if as != 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Y = au & int32(int64(X)^int64(int32(-1)))
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	if uint32(i) < 32 {
		goto b
	}
	if 8 <= uint32(g) {
		goto n
	}
o:
	p = 26 - base.I32_clz(i|1)
	if uint32(g) <= 7 {
		goto p
	}
	ab = 16
	if uint32(ab) <= uint32(p) {
		goto q
	}
	ac = p
r:
	ad = ac + 1
	if 2097152 <= uint32(i) {
		goto s
	}
	q = ad
c:
	ae = b + q<<2
	r = *(*int32)(unsafe.Add(a, uint32(ae)))
	if r == 0 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(B&-2))) = B&1 | e
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
u:
	*(*int32)(unsafe.Add(a, uint32(ae))) = e
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = int32(int64(av) | int64(int32(1)<<(uint(q)%32)))
b:
	j = ap
a:
	m.StepsLeft = c
	return j
f:
	C = 24
	goto g
h:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = d - ai + 16
	if int32(uint32(h)>>(uint(f-base.B2i32(7 < uint32(f))+5)%32)) != 0 {
		goto d
	}
	if 17 <= uint32(f) {
		goto v
	}
	s = b + f<<2
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if aj == d {
		goto w
	}
x:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = -2
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(t&H))) = u | t&v
	*(*int32)(unsafe.Add(a, uint32(u&H)+4)) = t | u&v
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	I = v << (uint(f) % 32)
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if ak != 0 {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	J = am & int32(int64(I)^int64(int32(-1)))
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	if uint32(h) < 32 {
		goto d
	}
	if 8 <= uint32(f) {
		goto A
	}
B:
	l = 26 - base.I32_clz(h|1)
	if uint32(f) <= 7 {
		goto C
	}
	N = 16
	if uint32(N) <= uint32(l) {
		goto D
	}
	O = l
E:
	P = O + 1
	if 2097152 <= uint32(h) {
		goto F
	}
	n = P
e:
	Q = b + n<<2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	if o == 0 {
		goto G
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(w&-2))) = w&1 | d
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
H:
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = int32(int64(an) | int64(int32(1)<<(uint(n)%32)))
d:
	m.StepsLeft = c
	return E
F:
	m.StepsLeft = c - 1
	Fn10874(m, P, 17)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	S = 17
	m.StepsLeft = c - 1
	Fn10874(m, S, S)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&1 != 0 {
		goto I
	}
	G = F & -2
J:
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	goto x
I:
	G = 0
	goto J
y:
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	J = int32(int64(al) | int64(I))
	goto z
A:
	if 1044479 < uint32(h) {
		n = 16
		goto e
	}
	goto B
C:
	K = 7
	if uint32(K) <= uint32(l) {
		goto K
	}
	L = l
L:
	n = L
	goto e
K:
	L = K
	goto L
D:
	O = N
	goto E
G:
	R = d | 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	goto H
s:
	m.StepsLeft = c - 1
	Fn10874(m, ad, 17)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ag = 17
	m.StepsLeft = c - 1
	Fn10874(m, ag, ag)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if U&1 != 0 {
		goto M
	}
	V = U & -2
N:
	*(*int32)(unsafe.Add(a, uint32(x))) = V
	goto k
M:
	V = 0
	goto N
l:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Y = int32(int64(at) | int64(X))
	goto m
n:
	if 1044479 < uint32(i) {
		q = 16
		goto c
	}
	goto o
p:
	Z = 7
	if uint32(Z) <= uint32(p) {
		goto O
	}
	aa = p
P:
	q = aa
	goto c
O:
	aa = Z
	goto P
q:
	ac = ab
	goto r
t:
	af = e | 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	goto u
}
func Fn4047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, T, l, n, i, U, V, W, X, d, o, p, Y, q, Z int32
	var aa, ab, ac, r, s, ad, t, u, ae, af, ag, ah, v, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, w, x, at, au, av, j, y, g int32
	var h, z, aw, ax, A, ay, B, az, aA, aB, C, D, aC, aD, aE, E int32
	var aF, F, aG, aH, aI, aJ, aK, aL, aM, aN, aO, G, aP, aQ, aR, aS int32
	var H, I, aT, aU, aV, aW, J, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, K, L, a8, a9, ba, N, bb, bc, bd, f, be, bf, O, P int32
	var Q, bg, bh, bi, bj, bk, bl, bm, bn, bo, R, bp, bq, br, e, bs int32
	var k int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ int64
	_, _ = W, X
	S = m.G0
	c = S - 112
	m.G0 = c
	T = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if T == 1 {
		goto j
	}
k:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	o = Fn3991(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	switch o {
	case 0:
		k = o
		goto f
	default:
	case 2:
		goto l
	}
	p = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Y + p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	switch q {
	case 0, 1, 2, 3, 8:
		goto m
	case 4, 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 9:
		goto q
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
j:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l)+20))
	m.StepsLeft = b - 1
	U = Fn3887(m, i, 8628560, 13)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	V = Fn3887(m, U, 8472128, 6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	W = Fn3887(m, V, 8629114, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4071(m, n, l0)
	a = m.M
	b = m.StepsLeft
	if l2 != 0 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn3986(m, i)
	a = m.M
	b = m.StepsLeft
	goto k
r:
	m.StepsLeft = b - 1
	X = Fn3887(m, i, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4072(m, n, l2)
	a = m.M
	b = m.StepsLeft
	goto s
f:
	m.G0 = c + 112
	m.StepsLeft = b
	return k
l:
	k = 1
	goto f
a:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bs - 1
	k = e
	goto f
b:
	e = 0
	goto a
q:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	m.StepsLeft = b - 1
	br = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, R, l1, l2)
	a = m.M
	b = m.StepsLeft
	if br == 1 {
		e = p
		goto a
	}
	goto b
o:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aW != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if base.B2i32(J&3 != 2)|J&4 != 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aX != 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if aY != 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if aZ != 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if a0 == 0 {
		goto t
	}
c:
	m.StepsLeft = b - 1
	a1 = Fn3985(m, l2, l1, l0, 1)
	a = m.M
	b = m.StepsLeft
	e = a1
	goto a
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = l2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+44))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if uint32(aw-z) < uint32(y-z) {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+64))
	if ax&-2 != 2 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+92))
	B = *(*int32)(unsafe.Add(a, uint32(ay)))
	if base.B2i32(j != -1)|base.B2i32(A != B) == 0 {
		goto v
	}
	if A <= B {
		goto g
	}
	C = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	m.StepsLeft = b - 1
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, D, l1, l2)
	a = m.M
	b = m.StepsLeft
	if aE != C {
		goto b
	}
	e = C
	goto a
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if ah != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if base.B2i32(v&3 != 2)|v&4 != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ai != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if aj != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if ak != 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if al == 0 {
		goto w
	}
d:
	m.StepsLeft = b - 1
	am = Fn3985(m, l2, l1, l0, 0)
	a = m.M
	b = m.StepsLeft
	e = am
	goto a
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(aa)
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = bB
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = l2
	r = ac | 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	if q != 2 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if s == 0 {
		goto h
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s)+24)))
	if ad != 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r & -25
h:
	t = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, u, l1, c+16)
	a = m.M
	b = m.StepsLeft
	if ag != t {
		goto b
	}
	e = t
	goto a
w:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+248))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32, int32, int32))(m, d, an, 0)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+256))
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32, int32))(m, d, aq)
	a = m.M
	b = m.StepsLeft
	w = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	m.StepsLeft = b - 1
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, x, l1, l2)
	a = m.M
	b = m.StepsLeft
	if av != w {
		goto b
	}
	e = w
	goto a
x:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aF != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if base.B2i32(F&3 != 2)|F&4 != 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aG != 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if aH != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if aI != 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if aJ == 0 {
		goto y
	}
e:
	m.StepsLeft = b - 1
	aK = Fn3985(m, l2, l1, l0, 0)
	a = m.M
	b = m.StepsLeft
	e = aK
	goto a
g:
	goto x
i:
	E = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if E != 0 {
		g = E
		goto u
	}
	goto g
v:
	az = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+188))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32, int32))(m, d, az)
	a = m.M
	b = m.StepsLeft
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -2
	if j == -1 {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+196))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32, int32, int32, int32))(m, d, j, aL, c+16)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	G = aO
A:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+200))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32, int32, int32))(m, d, y, G)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+28))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32, int32))(m, d, c+16)
	a = m.M
	b = m.StepsLeft
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, I, l1, l2)
	a = m.M
	b = m.StepsLeft
	if aV != H {
		goto b
	}
	e = H
	goto a
z:
	G = 0
	goto A
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+228))
	m.StepsLeft = b - 1
	m.T0[a4].(func(*base.Module, int32, int32))(m, d, a2)
	a = m.M
	b = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+232))
	m.StepsLeft = b - 1
	m.T0[a7].(func(*base.Module, int32, int32))(m, d, a5)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if K == 0 {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bb
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bd
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bC
	f = l2 + 32
	bD = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = bJ
	be = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bf & -25
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = l2
	O = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	P = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(Q)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, Q, l1, c+16)
	a = m.M
	b = m.StepsLeft
	if bi == P {
		e = P
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+28))
	m.StepsLeft = b - 1
	m.T0[bk].(func(*base.Module, int32, int32))(m, d, O)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+252))
	m.StepsLeft = b - 1
	m.T0[bm].(func(*base.Module, int32, int32, int32))(m, d, N, N+K-1)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+24))
	m.StepsLeft = b - 1
	m.T0[bo].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
B:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	m.StepsLeft = b - 1
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, L, l1, l2)
	a = m.M
	b = m.StepsLeft
	e = ba
	goto a
}
func Fn4775(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aY, X, aZ, a0, Y, a1, a2, a3, Z, aa, ab, ac, w, g, h int32
	var a4, a5, a6, a7, o, a8, ad, a9, ba, ae, af, d, x, bb, y, ag int32
	var z, bc, A, ah, B, C, bd, ai, be, D, bf, aj, bg, E, F, G int32
	var ak, H, al, I, bh, bi, bj, J, bk, bl, p, bm, bn, am, bo, bp int32
	var bq, i, an, br, ao, bs, K, ap, L, bt, bu, bv, N, bw, bx, q int32
	var by, bz, aq, bA, O, bB, ar, bC, as, at, bD, au, av, bE, bF, bG int32
	var r, bH, aw, bI, ax, bJ, bK, bL, bM, bN, bO, ay, l, bP, e, bQ int32
	var s, bR, bS, az, aA, aB, t, aC, P, aD, u, bT, aE, Q, aF, R int32
	var bU, bV, bW, bX, aG, aH, aI, j, v, aJ, bY, bZ, b0, aK, aL, aM int32
	var b1, S, b2, n, b3, b4, b5, b6, aN, c, aO, aP, b7, b8, b9, aQ int32
	var ca, cb, cc, aR, cd, ce, T, cf, cg, ch, aS, ci, cj, ck, cl, aT int32
	var cm, cn, f int32
	var U, aU, co, aV, cp, aW, cq, V, W, aX int64
	k = 0
	aY = m.G0
	X = aY - 16
	m.G0 = X
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+296))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	switch Y - 58 {
	case 0, 1, 48, 53, 59, 60, 61, 62, 63, 64, 73, 74:
		goto f
	default:
	}
	if 251 <= uint32((Y+120)&255) {
		goto f
	}
	f = k
a:
	m.G0 = X + 16
	m.StepsLeft = b
	return f
k:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if a1 == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	Z = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z-4)))
	if uint32(aa) <= 1 {
		goto m
	}
	f = 0
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+88))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	o = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+792))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(o)+792)) = a8 + ad
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = o
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = 0
	m.StepsLeft = b - 1
	af = Fn1181(m, ba, w, ad, ae)
	a = m.M
	b = m.StepsLeft
	if af == ae {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = h
	if h != 0 {
		goto o
	}
	aj = 0
p:
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = aj
	if D != 0 {
		goto q
	}
r:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E)+300))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(G)+92))
	if ak == 0 {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	i = bq
d:
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if an&3 != 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(an)+24))
	ao = base.B2i32(br != 0)
u:
	if ao|ak == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(F)+60))
	ap = K & 3
	if 2 <= uint32(ap) {
		goto w
	}
	N = K & -4
	bw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	if bw&1 != 0 {
		goto x
	}
	q = N
y:
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if by&1 != 0 {
		goto z
	}
	aq = q
A:
	bA = *(*int32)(unsafe.Add(a, uint32(aq+32)))
	O = bA
g:
	bB = *(*int32)(unsafe.Add(a, uint32(E)+296))
	ar = *(*int32)(unsafe.Add(a, uint32(O)+52))
	if ar != 0 {
		goto B
	}
	as = 0
C:
	m.StepsLeft = b - 1
	at = Fn4983(m, G, i, bB-as)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		f = 0
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = bD
	av = at
D:
	bE = *(*int32)(unsafe.Add(a, uint32(au)+296))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF<<3)+uint32(_consts[11]))))
	if bG&16 != 0 {
		goto E
	}
F:
	m.StepsLeft = b - 1
	ax = Fn4823(m, l0)
	a = m.M
	b = m.StepsLeft
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if bJ == 0 {
		goto G
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(bN-4)))
	ay = bO
H:
	if ay == 1 {
		goto I
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	b6 = Fn11179(m, b5, 64)
	a = m.M
	b = m.StepsLeft
	aN = b6
J:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = c + 16
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aP == b7 {
		goto K
	}
	aQ = aP
L:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cb = 170
	*(*uint8)(unsafe.Add(a, uint32(aQ+ca))) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aR = cc + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aR
	T = aR
M:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cf == T {
		goto N
	}
	aS = T
O:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+ci))) = uint8(cj)
	ck = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ck + 1
P:
	aT = 1
	cm = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cm + aT
	m.StepsLeft = b - 1
	Fn4707(m, c, base.I64_extend_i32_u(af), 5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, c, aN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, c, base.I64_extend_i32_u(av), 12)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cn)+308)) = 8453713
	f = aT
	goto a
h:
	ac = base.I32_wrap_i64(aW)
	if uint32(ac) <= 65533 {
		w = ac
		goto c
	}
	f = 0
	goto a
Q:
	cp = *(*int64)(unsafe.Add(a, uint32(ab)))
	aW = cp
	goto h
m:
	if aa != 1 {
		w = k
		goto c
	}
	aV = *(*int64)(unsafe.Add(a, uint32(Z)))
	if aV&-4294967296 == -541165879296 {
		aW = aV
		goto h
	}
	f = 0
	goto a
R:
	if U&1 == 0 {
		w = k
		goto c
	}
	aU = 32
	ab = base.I32_wrap_i64(int64(uint64(U) >> (uint(aU) % 64)))
	co = int64(*(*uint32)(unsafe.Add(a, uint32(ab)+4)))
	if co<<(uint(aU)%64) == -541165879296 {
		goto Q
	}
	f = k
	goto a
l:
	U = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	if U&4294967294 == 0 {
		goto R
	}
	f = k
	goto a
n:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = 0
	x = d + 1104
	bb = *(*int32)(unsafe.Add(a, uint32(d)+1104))
	if x == bb {
		goto S
	}
T:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	z = d + 1128
	bc = *(*int32)(unsafe.Add(a, uint32(d)+1128))
	if z == bc {
		goto U
	}
V:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = B
	C = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = h
	if h != 0 {
		goto W
	}
	ai = 0
X:
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = ai
	if C == 0 {
		f = B
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)+792))
	*(*int32)(unsafe.Add(a, uint32(C)+792)) = be - 1
	f = B
	goto a
S:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	y = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1104)) = y + 3936
	ag = *(*int32)(unsafe.Add(a, uint32(y)+3940))
	*(*int32)(unsafe.Add(a, uint32(d)+1108)) = ag
	*(*int32)(unsafe.Add(a, uint32(ag))) = x
	*(*int32)(unsafe.Add(a, uint32(y)+3940)) = x
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1128)) = A + 3816
	ah = *(*int32)(unsafe.Add(a, uint32(A)+3820))
	*(*int32)(unsafe.Add(a, uint32(d)+1132)) = ah
	*(*int32)(unsafe.Add(a, uint32(ah))) = z
	*(*int32)(unsafe.Add(a, uint32(A)+3820)) = z
	goto V
W:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ai = bd
	goto X
o:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = bf
	goto p
q:
	bg = *(*int32)(unsafe.Add(a, uint32(D)+792))
	*(*int32)(unsafe.Add(a, uint32(D)+792)) = bg - 1
	goto r
s:
	H = *(*int32)(unsafe.Add(a, uint32(F)+60))
	al = H & 3
	if 2 <= uint32(al) {
		goto Y
	}
	J = H & -4
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	if bk&1 != 0 {
		goto Z
	}
	p = J
aa:
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	if bm&1 != 0 {
		goto ab
	}
	am = p
ac:
	bo = *(*int32)(unsafe.Add(a, uint32(am+32)))
	i = bo
	goto d
ad:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if al == 3 {
		goto ad
	}
	I = H & -4
	bh = 0
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	if bi&1 == bh {
		i = I
		goto d
	}
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	i = bj & -8
	goto d
Z:
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	p = bl & -8
	goto aa
ab:
	bn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)))))
	am = bn & -8
	goto ac
t:
	ao = 0
	goto u
v:
	bs = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+32))
	au = E
	av = bs + 1400
	goto D
w:
	if ap == 3 {
		goto k
	}
	L = K & -4
	bt = 0
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	if bu&1 == bt {
		O = L
		goto g
	}
	bv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	O = bv & -8
	goto g
x:
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	q = bx & -8
	goto y
z:
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	aq = bz & -8
	goto A
B:
	bC = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	as = bC + 33
	goto C
E:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+64))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = bH + aw
	bI = *(*int32)(unsafe.Add(a, uint32(r)+72))
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = bI + aw
	goto F
G:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ay = bK
	goto H
I:
	l = 3
	bP = m.G0
	e = bP - 32
	m.G0 = e
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	az = *(*int32)(unsafe.Add(a, uint32(bS)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if aA == l {
		goto ae
	}
	if az != 25455664 {
		goto i
	}
	aB = s + 16
	t = 0
af:
	V = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	if V&4294967294 == 0 {
		j = l
		v = t
		goto e
	}
	if t != 0 {
		goto ag
	}
	aC = -3
ah:
	P = aC + l
	aD = base.I32_wrap_i64(V) >> 1
	if uint32(P) < uint32(aD) {
		R = P
		aX = V
		goto j
	}
	aG = P
	aH = aD
	aI = t
ai:
	j = aG - aH + 3
	v = aI
e:
	switch aA - 1 {
	case 0:
		goto aj
	default:
	case 2:
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8587116
	base.Wasm_trap_unreachable()
	for {
	}
al:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	b4 = Fn11174(m, b3, n, 11)
	a = m.M
	b = m.StepsLeft
	aN = b4
	goto J
b:
	m.G0 = e + 32
	goto al
j:
	if aX&4294967288 == 0 {
		goto am
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bX = Fn4829(m, bW, ax, R)
	a = m.M
	b = m.StepsLeft
	n = bX
	goto b
i:
	u = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if aE == u {
		j = l
		v = u
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(aE+24)))
	if W&4294967294 == 0 {
		j = l
		v = u
		goto e
	}
	Q = 0
	aF = base.I32_wrap_i64(W) >> 1
	if uint32(aF) <= uint32(Q) {
		aG = Q
		aH = aF
		aI = u
		goto ai
	}
	R = Q
	aX = W
	goto j
ae:
	if az != 25455664 {
		goto i
	}
	cq = *(*int64)(unsafe.Add(a, uint32(s+24)))
	aB = s + 16
	t = base.B2i32(cq&4294967294 != 0)
	goto af
ag:
	aC = -2
	goto ah
am:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bV = Fn4759(m, bU, ax, R<<3+40)
	a = m.M
	b = m.StepsLeft
	n = bV
	goto b
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v != 0 {
		goto an
	}
	S = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S
	m.StepsLeft = b - 1
	b2 = Fn4830(m, aL, j&255, aK-S, e+16)
	a = m.M
	b = m.StepsLeft
	n = b2
	goto b
aj:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aJ
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aJ
	m.StepsLeft = b - 1
	b0 = Fn4830(m, bZ, j&255, bY, e+8)
	a = m.M
	b = m.StepsLeft
	n = b0
	goto b
an:
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aM
	m.StepsLeft = b - 1
	b1 = Fn4830(m, aL, j&255, aK, e+12)
	a = m.M
	b = m.StepsLeft
	n = b1
	goto b
ao:
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(c)+20))
	T = ce
	goto M
K:
	m.StepsLeft = b - 1
	b8 = Fn11088(m, aO, 1, 64)
	a = m.M
	b = m.StepsLeft
	if b8 == 0 {
		goto ao
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = b9
	goto L
ap:
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cl)
	goto P
N:
	m.StepsLeft = b - 1
	cg = Fn11088(m, aO, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cg == 0 {
		goto ap
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = ch
	goto O
}
func Fn4778(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, j, bL, y, bM, e, bN, bO, P, am, Q, an, bP, ao, bQ, ap int32
	var aq, ar, bR, as, bS, at, au, h, bT, bU, av, bV, bW, bX, bY, k int32
	var aw, bZ, b0, ax, b1, b2, b3, b4, b5, b6, b7, b8, b9, q, ay, az int32
	var aA, R, ca, aB, cb, l, cc, cd, ce, aC, cf, aD, cg, z, ch, n int32
	var ci, cj, aE, aF, A, aG, ck, cl, cm, cn, B, co, aH, cp, r, cq int32
	var cr, S, cs, ct, aI, aJ, aK, T, cu, cv, s, cw, f, cx, C, cy int32
	var cz, aL, aM, aN, D, aO, U, aP, E, cA, aQ, V, aR, W, cB, cC int32
	var cD, cE, aS, aT, aU, o, F, aV, cF, cG, cH, aW, aX, aY, cI, X int32
	var cJ, t, cK, cL, cM, cN, cO, aZ, cP, a0, cQ, cR, cS, cT, cU, cV int32
	var cW, a1, G, cX, g, cY, H, cZ, c0, a2, a3, a4, I, a5, Y, a6 int32
	var J, c1, a7, K, a8, Z, c2, c3, c4, c5, a9, ba, bb, p, L, bc int32
	var c6, c7, c8, bd, be, bf, c9, aa, da, u, db, dc, d, ab, bg, dd int32
	var de, df, bh, dg, dh, di, bi, dj, dk, ac, dl, dm, dn, bj, do, bk int32
	var dp, bl, dq, dr, ad, ds, dt, du, dv, bm, dw, dx, dy, dz, ae, bn int32
	var bo, dA, dB, bp, bq, br, c, v, bs, dC, dD, dE, bt, dF, dG, dH int32
	var bu, dI, dJ, af, dK, dL, dM, bv, dN, bw, dO, dP, dQ, bx, dR, dS int32
	var dT, by, dU, dV, bz, dW, dX, ag, dY, dZ, d0, bA, d1, d2, bB, d3 int32
	var d4, ah, d5, d6, d7, bC, d8, d9, ea, eb, i int32
	var bD, bE, w, N, bF, ec, bG, bH, ed, bI, ee, ai, aj, bJ, ef, eg int64
	var ak, al, bK int64
	var x float64
	O = l1
	j = 0
	bL = m.G0
	y = bL - 16
	m.G0 = y
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bD = *(*int64)(unsafe.Add(a, uint32(bM)))
	if bD&-4294967296 != -498216206336 {
		i = j
		goto a
	}
	e = base.I32_wrap_i64(bD)
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	P = *(*int32)(unsafe.Add(a, uint32(bO)))
	if base.B2i32(base.B2i32(P == 25358440)|base.B2i32(P == 25358528) == 0)&base.B2i32(P != 25358416) != 0 {
		i = j
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if am == 0 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(ao-4)))
	if uint32(bQ-3) < 4294967294 {
		i = j
		goto a
	}
	ap = ao
	aq = an
q:
	w = *(*int64)(unsafe.Add(a, uint32(ap)))
	if w&-4294967296 == -541165879296 {
		goto r
	}
	if 18446743528248705023 < uint64(w) {
		i = j
		goto a
	}
	x = base.F64_reinterpret_i64(w)
	ar = 0
	if base.B2i32(base.F64_ge(x, float64(-9.223372036854776e+18)) == ar)|base.B2i32(9218868437227405311 < uint64(w&9223372036854775807))|(base.B2i32(base.F64_le(x, float64(9.223372036854775e+18)) == ar)|base.F64_ne(x, base.F64_trunc(x))) != 0 {
		i = j
		goto a
	}
	N = base.I64_trunc_sat_f64_s(x)
s:
	if am == 0 {
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(as-4)))
	if uint32(bS) <= 1 {
		goto i
	}
	at = as
u:
	ec = int64(*(*uint32)(unsafe.Add(a, uint32(at)+12)))
	if ec<<32 != -515396075520 {
		i = j
		goto a
	}
i:
	au = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if au != 0 {
		l = au
		goto c
	}
	h = 0
	bT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT-16))))
	if bU&8 != 0 {
		k = h
		goto b
	}
	bG = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if bG&-4294967296 == -515396075520 {
		k = h
		goto b
	}
	av = base.I32_wrap_i64(bG)
	if av == 0 {
		k = h
		goto b
	}
	bH = *(*int64)(unsafe.Add(a, uint32(av+40)))
	if base.B2i32(bH&8 == 0) == 0 {
		goto v
	}
	if bH&16 == 0 {
		k = h
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if bV != 0 {
		k = h
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if bW != 0 {
		k = h
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if bX != 0 {
		k = 1
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	k = base.B2i32(bY != 0)
b:
	aw = k
w:
	if aw != 0 {
		l = h
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ-16))))
	if b0&8 == 0 {
		l = h
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+16)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if b3 != 25489056 {
		l = h
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if b4 == 0 {
		l = h
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b5)+8))))
	b7 = *(*int32)(unsafe.Add(a, uint32(e+32)))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	q = *(*int32)(unsafe.Add(a, uint32(b9)))
	if base.B2i32(uint32(q) < 25493792)|base.B2i32(25494656 <= uint32(q)) != 0 {
		goto x
	}
	ay = 25494368
	if uint32(q) < uint32(ay) {
		goto y
	}
	az = ay
z:
	if uint32(q) < 25494080 {
		goto A
	}
	aA = az
B:
	R = base.I32_div_s(q-aA, int32(24))
	if base.B2i32(14 < uint32(R))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(R)%32))&1 == 0) != 0 {
		goto C
	}
	ca = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[12])))
	aB = ca
D:
	cb = base.I32_div_u_s(b6-b7, aB)
	l = cb
c:
	if N < 0 {
		i = j
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(O<<3)+uint32(_consts[13])))
	if uint64(base.I64_extend_i32_u(l)) < uint64(ed+N) {
		i = j
		goto a
	}
	if O == 5 {
		goto E
	}
	aG = 0
F:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+296))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm<<3)+uint32(_consts[11]))))
	if cn&16 != 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	r = Fn4823(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cq = Fn4832(m, l0, r)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	S = Fn11174(m, cr, cq, 0)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aI = *(*int32)(unsafe.Add(a, uint32(ct)))
	if aI == 25358440 {
		goto I
	}
	aJ = 9
J:
	if aI == 25358528 {
		goto K
	}
	aK = aJ
L:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(T)+306)))
	if cu == 1 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn4733(m, T, S, aK)
	a = m.M
	b = m.StepsLeft
N:
	s = 3
	cw = m.G0
	f = cw - 32
	m.G0 = f
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(C)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aL = *(*int32)(unsafe.Add(a, uint32(cz)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if aM == s {
		goto O
	}
	if aL != 25455664 {
		goto j
	}
	aN = C + 16
	D = 0
P:
	ai = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	if ai&4294967294 == 0 {
		o = s
		F = D
		goto f
	}
	if D != 0 {
		goto Q
	}
	aO = -3
R:
	U = aO + s
	aP = base.I32_wrap_i64(ai) >> 1
	if uint32(U) < uint32(aP) {
		W = U
		bJ = ai
		goto k
	}
	aS = U
	aT = aP
	aU = D
S:
	o = aS - aT + 3
	F = aU
f:
	switch aM - 1 {
	case 0:
		goto T
	default:
	case 2:
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8587116
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = y + 16
	m.StepsLeft = b
	return i
p:
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	Q = base.I32_wrap_i64(bE)
	if base.B2i32(Q == 0)|base.B2i32(2 < uint32(Q)) != 0 {
		i = j
		goto a
	}
	ap = base.I32_wrap_i64(int64(uint64(bE) >> 32))
	aq = Q
	goto q
r:
	N = base.I64_extend32_s(w)
	goto s
t:
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	if bF&4294967294 == 0 {
		goto i
	}
	at = base.I32_wrap_i64(int64(uint64(bF) >> 32))
	goto u
v:
	aw = 1
	goto w
C:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aB = 1
	goto D
y:
	az = 25494080
	goto z
A:
	aA = 25493792
	goto B
E:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if cc == 0 {
		goto V
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aC = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aC-4)))
	if 1 < uint32(cf) {
		aD = aC
		goto l
	}
	z = 0
m:
	ch = *(*int32)(unsafe.Add(a, uint32(e+40)))
	n = *(*int32)(unsafe.Add(a, uint32(ch+base.I32_wrap_i64(N))))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci-16))))
	if cj&8 != 0 {
		goto W
	}
	if z != 0 {
		A = n
		goto g
	}
	aF = 16711935
	A = base.I32_rotr(n, int32(24))&aF | base.I32_rotr(n&aF, int32(8))
g:
	aG = int32(uint32(A) >> 31)
	goto F
l:
	cg = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	z = base.B2i32(cg != 0)
	goto m
X:
	aD = base.I32_wrap_i64(int64(uint64(bI) >> 32))
	goto l
V:
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	if base.B2i32(bI&4294967294 == 0) == 0 {
		goto X
	}
	z = 0
	goto m
W:
	if z != 0 {
		A = n
		goto g
	}
	aE = 16711935
	A = base.I32_rotr(n, int32(24))&aE | base.I32_rotr(n&aE, int32(8))
	goto g
G:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	co = *(*int32)(unsafe.Add(a, uint32(B)+64))
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = co + aH
	cp = *(*int32)(unsafe.Add(a, uint32(B)+72))
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = cp + aH
	goto H
I:
	aJ = 8
	goto J
K:
	aK = 7
	goto L
M:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4701(m, T, S, cv)
	a = m.M
	b = m.StepsLeft
	goto N
Y:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if cK == 0 {
		goto Z
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	aZ = cO
aa:
	ef = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ef
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a0 = 0
	m.StepsLeft = b - 1
	cQ = Fn4731(m, cP, y+8, t, a0)
	a = m.M
	b = m.StepsLeft
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if cR == a0 {
		goto ab
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(cV-4)))
	a1 = cW
ac:
	if 2 <= uint32(a1) {
		goto ad
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = d + 16
	bg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bg == dd {
		goto ae
	}
	bh = bg
af:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dh = 67
	*(*uint8)(unsafe.Add(a, uint32(bh+dg))) = uint8(dh)
	di = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bi = di + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bi
	ac = bi
ag:
	dl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dl == ac {
		goto ah
	}
	bj = ac
ai:
	do = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(bj+do))) = uint8(bk)
	dp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bl = dp + bk
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bl
	ad = bl
aj:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ds + 1
	dt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dt == ad {
		goto ak
	}
	bm = ad
al:
	dw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dx = 0
	*(*uint8)(unsafe.Add(a, uint32(bm+dw))) = uint8(dx)
	dy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dy + 1
am:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ae + 1
	m.StepsLeft = b - 1
	Fn4706(m, d, ae)
	a = m.M
	b = m.StepsLeft
	bn = ae
an:
	bo = 1
	dA = *(*int32)(unsafe.Add(a, uint32(e)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bp = *(*int32)(unsafe.Add(a, uint32(dB)))
	if bp == 25358440 {
		goto ao
	}
	bq = 2
ap:
	if bp != 25358528 {
		goto aq
	}
	br = 0
ar:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = c + 16
	bs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bs == dC {
		goto as
	}
	bt = bs
at:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dG = 15
	*(*uint8)(unsafe.Add(a, uint32(bt+dF))) = uint8(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bu = dH + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bu
	af = bu
au:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dK == af {
		goto av
	}
	bv = af
aw:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(bv+dN))) = uint8(bw)
	dO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dO + bw
ax:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dQ + 1
	m.StepsLeft = b - 1
	Fn4706(m, c, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, c, cQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, c, bn)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bx == dR {
		goto ay
	}
	by = bx
az:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(by+dU))) = uint8(O)
	dV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bz = dV + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bz
	ag = bz
aA:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dY == ag {
		goto aB
	}
	bA = ag
aC:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(bA+d1))) = uint8(aG)
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bB = d2 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bB
	ah = bB
aD:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d5 == ah {
		goto aE
	}
	bC = ah
aF:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(bC+d8))) = uint8(br)
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d9 + 1
aG:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eb)+308)) = 8424980
	i = bo
	goto a
d:
	m.G0 = f + 32
	goto Y
k:
	if bJ&4294967288 == 0 {
		goto aH
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cE = Fn4829(m, cD, r, W)
	a = m.M
	b = m.StepsLeft
	t = cE
	goto d
j:
	E = 0
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aQ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if aQ == E {
		o = s
		F = E
		goto f
	}
	aj = *(*int64)(unsafe.Add(a, uint32(aQ+24)))
	if aj&4294967294 == 0 {
		o = s
		F = E
		goto f
	}
	V = 0
	aR = base.I32_wrap_i64(aj) >> 1
	if uint32(aR) <= uint32(V) {
		aS = V
		aT = aR
		aU = E
		goto S
	}
	W = V
	bJ = aj
	goto k
O:
	if aL != 25455664 {
		goto j
	}
	ee = *(*int64)(unsafe.Add(a, uint32(C+24)))
	aN = C + 16
	D = base.B2i32(ee&4294967294 != 0)
	goto P
Q:
	aO = -2
	goto R
aH:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cC = Fn4759(m, cB, r, W<<3+40)
	a = m.M
	b = m.StepsLeft
	t = cC
	goto d
U:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != 0 {
		goto aI
	}
	X = 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = X
	m.StepsLeft = b - 1
	cJ = Fn4830(m, aX, o&255, aW-X, f+16)
	a = m.M
	b = m.StepsLeft
	t = cJ
	goto d
T:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aV
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aV
	m.StepsLeft = b - 1
	cH = Fn4830(m, cG, o&255, cF, f+8)
	a = m.M
	b = m.StepsLeft
	t = cH
	goto d
aI:
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aY
	m.StepsLeft = b - 1
	cI = Fn4830(m, aX, o&255, aW, f+12)
	a = m.M
	b = m.StepsLeft
	t = cI
	goto d
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aZ = cL
	goto aa
ab:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a1 = cS
	goto ac
ad:
	G = 4
	cX = m.G0
	g = cX - 32
	m.G0 = g
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(H)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c0)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if a3 == 3 {
		goto aJ
	}
	if a2 != 25455664 {
		goto n
	}
	a4 = H + 16
	I = 0
aK:
	ak = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	if ak&4294967294 == 0 {
		p = G
		L = I
		goto h
	}
	if I != 0 {
		goto aL
	}
	a5 = -3
aM:
	Y = a5 + G
	a6 = base.I32_wrap_i64(ak) >> 1
	if uint32(Y) < uint32(a6) {
		Z = Y
		bK = ak
		goto o
	}
	a9 = Y
	ba = a6
	bb = I
aN:
	p = a9 - ba + 3
	L = bb
h:
	switch a3 - 1 {
	case 0:
		goto aO
	default:
	case 2:
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8587116
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	dc = Fn11174(m, db, u, 6)
	a = m.M
	b = m.StepsLeft
	bn = dc
	goto an
e:
	m.G0 = g + 32
	goto aQ
o:
	if bK&4294967288 == 0 {
		goto aR
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	c5 = Fn4829(m, c4, r, Z)
	a = m.M
	b = m.StepsLeft
	u = c5
	goto e
n:
	J = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a7 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if a7 == J {
		p = G
		L = J
		goto h
	}
	al = *(*int64)(unsafe.Add(a, uint32(a7+24)))
	if al&4294967294 == 0 {
		p = G
		L = J
		goto h
	}
	K = 1
	a8 = base.I32_wrap_i64(al) >> (uint(K) % 32)
	if uint32(a8) <= uint32(K) {
		a9 = K
		ba = a8
		bb = J
		goto aN
	}
	Z = K
	bK = al
	goto o
aJ:
	if a2 != 25455664 {
		goto n
	}
	eg = *(*int64)(unsafe.Add(a, uint32(H+24)))
	a4 = H + 16
	I = base.B2i32(eg&4294967294 != 0)
	goto aK
aL:
	a5 = -2
	goto aM
aR:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	c3 = Fn4759(m, c2, r, Z<<3+40)
	a = m.M
	b = m.StepsLeft
	u = c3
	goto e
aP:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if L != 0 {
		goto aS
	}
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aa
	m.StepsLeft = b - 1
	da = Fn4830(m, be, p&255, bd-aa, g+16)
	a = m.M
	b = m.StepsLeft
	u = da
	goto e
aO:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bc
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bc
	m.StepsLeft = b - 1
	c8 = Fn4830(m, c7, p&255, c6, g+8)
	a = m.M
	b = m.StepsLeft
	u = c8
	goto e
aS:
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bf
	m.StepsLeft = b - 1
	c9 = Fn4830(m, be, p&255, bd, g+12)
	a = m.M
	b = m.StepsLeft
	u = c9
	goto e
aT:
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(dj)
	dk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ac = dk
	goto ag
ae:
	m.StepsLeft = b - 1
	de = Fn1773(m, ab, 1)
	a = m.M
	b = m.StepsLeft
	if de == 0 {
		goto aT
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bh = df
	goto af
aU:
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ad = dr
	goto aj
ah:
	m.StepsLeft = b - 1
	dm = Fn1773(m, ab, 1)
	a = m.M
	b = m.StepsLeft
	if dm == 0 {
		goto aU
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bj = dn
	goto ai
aV:
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(dz)
	goto am
ak:
	m.StepsLeft = b - 1
	du = Fn1773(m, ab, 1)
	a = m.M
	b = m.StepsLeft
	if du == 0 {
		goto aV
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bm = dv
	goto al
ao:
	bq = bo
	goto ap
aq:
	br = bq
	goto ar
aW:
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(dI)
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	af = dJ
	goto au
as:
	m.StepsLeft = b - 1
	dD = Fn11088(m, v, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dD == 0 {
		goto aW
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bt = dE
	goto at
aX:
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(dP)
	goto ax
av:
	m.StepsLeft = b - 1
	dL = Fn11088(m, v, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dL == 0 {
		goto aX
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bv = dM
	goto aw
aY:
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(dW)
	dX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = dX
	goto aA
ay:
	m.StepsLeft = b - 1
	dS = Fn11088(m, v, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dS == 0 {
		goto aY
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	by = dT
	goto az
aZ:
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(d3)
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ah = d4
	goto aD
aB:
	m.StepsLeft = b - 1
	dZ = Fn11088(m, v, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dZ == 0 {
		goto aZ
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bA = d0
	goto aC
a0:
	ea = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ea)
	goto aG
aE:
	m.StepsLeft = b - 1
	d6 = Fn11088(m, v, 1, 64)
	a = m.M
	b = m.StepsLeft
	if d6 == 0 {
		goto a0
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bC = d7
	goto aF
}
func Fn5138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ck, c, ay, az, aA, j, cl, S, T, d, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, U, aK, w, cm, f, x, cn, V, aL, co, aM, aN, cp int32
	var W, cq, y, aO, X, aP, aQ, cr, cs, aR, ct, cu, cv, cw, l, cx int32
	var Y, aS, aT, cy, aU, cz, Z, aV, aW, cA, cB, aX, aY, cC, K, aa int32
	var aZ, cD, ab, cE, r, cF, z, cG, g, A, cH, ac, a0, cI, a1, a2 int32
	var cJ, ad, cK, B, a3, ae, a4, a5, cL, cM, a6, cN, cO, cP, cQ, n int32
	var cR, af, a7, a8, cS, a9, cT, ag, ba, bb, cU, cV, bc, bd, cW, L int32
	var ah, be, cX, ai, cY, s, cZ, C, bf, bg, N, bh, bi, bj, bk, bl int32
	var bm, c0, bn, bo, c1, bp, c2, aj, bq, c3, br, c4, h, c5, c6, c7 int32
	var c8, bs, bt, D, bu, c9, E, bv, t, O, P, bw, bx, ak, by, da int32
	var bz, db, al, bA, dc, dd, am, an, bB, u, bC, bD, bE, de, bF, df int32
	var bG, F, p, dg, bH, G, dh, di, ao, bI, bJ, bK, ap, bL, bM, bN int32
	var bO, dj, bP, bQ, dk, bR, dl, bS, bT, dm, H, dn, aq, I, do, ar int32
	var bU, dp, bV, bW, dq, dr, ds, e, q, Q, dt, bX, du, as, at, bY int32
	var bZ, dv, dw, au, dx, J, dy, dz, dA, R, b0, b1, dB, b2, dC, k int32
	var b3, b4, b5, dD, dE, dF, b6, av, dG, b7, b8, b9, dH, dI, dJ, ca int32
	var dK, cb, cc, dL, dM, dN, dO, o, dP, dQ, dR, dS, dT, cd, ce, dU int32
	var cf, dV, cg, aw, ch, v, dW, dX, dY, dZ, d0, ax, ci, d1, d2, cj int32
	var i int32
	var d3 int64
	_, _, _, _ = dP, dQ, dR, d2
	ck = m.G0
	c = ck - 32
	m.G0 = c
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	aA = 1
	j = ay + az<<(uint(aA)%32)
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	S = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[14])))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = T - az
	switch d - aA {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	if 12 < uint32(d) {
		goto C
	}
	if 4 < uint32(d) {
		goto D
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1312)))
	if cm != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	cE = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	r = cE
j:
	if r == 0 {
		goto F
	}
	cF = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r))), uint32(cF))
	C = r
G:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = d
	bf = d << 1
	if bf == 0 {
		i = C
		goto a
	}
	base.MemoryCopy(m, C+8, j, bf)
	i = C
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
C:
	if uint32(d) <= 256 {
		goto H
	}
	if 2147483643 <= uint32(d) {
		goto I
	}
	h = l0 + 4
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c5 == T {
		goto J
	}
	bs = T
	bt = ay
K:
	D = 0
	bu = 1
	*(*uint16)(unsafe.Add(a, uint32(bt+bs<<(uint(bu)%32)))) = uint16(D)
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c9 + bu
	d3 = *(*int64)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	t = base.I32_wrap_i64(d3)
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	P = l0 + 24
	if O != P {
		goto L
	}
	if E < 0 {
		F = D
		goto e
	}
	bw = O
	bx = E
M:
	ak = bx << 1
	m.StepsLeft = b - 1
	by = Fn1061(m, ak)
	a = m.M
	b = m.StepsLeft
	if by != 0 {
		goto N
	}
	if t&1 == 0 {
		goto O
	}
	bz = t & -2
	db = *(*int32)(unsafe.Add(a, uint32(bz)+112))
	al = 0
	m.StepsLeft = b - 1
	bA = Fn5610(m, db, al, ak, al, bz)
	a = m.M
	b = m.StepsLeft
	if bA == al {
		F = D
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = bA
	an = dc << 1
	bB = dd
P:
	if an != 0 {
		goto Q
	}
R:
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 171798691840
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	u = am
S:
	bC = bv - E
	if uint32(bC) < 40 {
		goto T
	}
	if uint32(bC) <= uint32(int32(uint32(bv)>>2)) {
		goto U
	}
	if E < 0 {
		goto p
	}
	bD = E << 1
	m.StepsLeft = b - 1
	bE = Fn1064(m, u, bD)
	a = m.M
	b = m.StepsLeft
	if bE != 0 {
		F = bE
		goto e
	}
	if t&1 == 0 {
		goto V
	}
	bF = t & -2
	df = *(*int32)(unsafe.Add(a, uint32(bF)+112))
	m.StepsLeft = b - 1
	bG = Fn5610(m, df, 2, bD, u, bF)
	a = m.M
	b = m.StepsLeft
	if bG != 0 {
		F = bG
		goto e
	}
p:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
W:
	F = 0
e:
	p = F
q:
	if p == 0 {
		i = D
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	if uint32(dg) < uint32(bH+G) {
		goto X
	}
	ao = bH
Y:
	if G != 0 {
		goto Z
	}
	bP = ao
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bP + G
ab:
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	bQ = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(bQ))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d<<(uint(bQ)%32) + 2
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bR = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c + bR
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p + bR
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25380908
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dk
	if 1073741823 <= uint32(d) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 16
	H = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1312)))
	if uint32(l2) < uint32(dn) {
		goto ad
	}
	m.StepsLeft = b - 1
	ds = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	e = ds
k:
	if e != 0 {
		goto ae
	}
af:
	if e == 0 {
		goto ag
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if dw != 0 {
		goto ah
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	dP = 48
	dQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+48))))
	dR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+48)), base.Ui32(dO<<1)))
	dS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+48))))
	dT = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if uint32(dS) < uint32(dT) {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	ce = o + 60
	dU = *(*int32)(unsafe.Add(a, uint32(cd)+968))
	if dU != 0 {
		goto d
	}
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+48)))))
	dV = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	if cg == -1 {
		goto ai
	}
	aw = cg
aj:
	if uint32(cf) < uint32(aw) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3485(m, cd+832, o, 5, cf, aw)
	a = m.M
	b = m.StepsLeft
d:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(ch)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	v = e
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25380908
	dW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch dY - 2 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
		i = v
		goto a
	}
D:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1312)))
	if cG != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	cY = Fn3396(m, l1, 43)
	a = m.M
	b = m.StepsLeft
	s = cY
m:
	if s == 0 {
		goto an
	}
	cZ = 208
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s))), uint32(cZ))
	C = s
	goto G
n:
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	if aK == 0 {
		goto b
	}
	i = aK
	goto a
B:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if 1 < uint32((aG-49)&65535) {
		goto b
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if 9 < uint32((aH-48)&65535) {
		goto b
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if 9 < uint32((aI-48)&65535) {
		goto b
	}
	aJ = aH*10 + aG*100 + aI
	if 5583 < uint32(aJ&65535) {
		goto b
	}
	U = S + aJ&65535<<2 - 3904
	goto n
A:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if 127 < uint32(aC) {
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[15]))))
	if aD == 255 {
		goto b
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if 127 < uint32(aE) {
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[15]))))
	if aF == 255 {
		goto b
	}
	U = S + aD<<8 + aF<<2
	goto n
z:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if 255 < uint32(aB) {
		goto b
	}
	U = S + aB<<2 + 16384
	goto n
E:
	f = w + 1448
	x = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	aL = V + 24
	if uint32(aL) <= uint32(cn) {
		goto ao
	}
	W = 2
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	m.StepsLeft = b - 1
	aO = Fn3680(m, y)
	a = m.M
	b = m.StepsLeft
	if aO == 99 {
		goto ap
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if ct != 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = b - 1
	Fn3483(m, cu+832, aO)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, _consts[16]))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cq+cv))))
	if cw != 1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	aS = Y + 8
	aT = Y + 24
	if uint32(aT) <= uint32(cx) {
		goto aq
	}
	m.StepsLeft = b - 1
	cz = Fn3680(m, l)
	a = m.M
	b = m.StepsLeft
	if cz != 99 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	aV = Z + 8
	aW = Z + 24
	cA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(cA) < uint32(aW) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	*(*int32)(unsafe.Add(a, uint32(Z))) = W | f
	cB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = cB + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aX
	if aX != 200 {
		K = aV
		goto g
	}
	aY = aV
ar:
	aa = l
	aZ = aY
as:
	cD = *(*int32)(unsafe.Add(a, uint32(aa)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(aa)+156)) = f
	ab = aZ
r:
	r = ab
	goto j
ao:
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	*(*int32)(unsafe.Add(a, uint32(V))) = f | 2
	co = *(*int32)(unsafe.Add(a, uint32(w)+1464))
	aM = co + 1
	*(*int32)(unsafe.Add(a, uint32(w)+1464)) = aM
	aN = V + 8
	if aM != 200 {
		r = aN
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(x)+156))
	*(*int32)(unsafe.Add(a, uint32(w)+1456)) = cp
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = f
	r = aN
	goto j
g:
	ab = K
	goto r
ap:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	aP = X + 8
	aQ = X + 24
	cr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(cr) < uint32(aQ) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	*(*int32)(unsafe.Add(a, uint32(X))) = W | f
	cs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aR = cs + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aR
	if aR != 200 {
		K = aP
		goto g
	}
	aa = y
	aZ = aP
	goto as
at:
	ab = 0
	goto r
f:
	m.StepsLeft = b - 1
	cC = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	K = cC
	goto g
aq:
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	*(*int32)(unsafe.Add(a, uint32(Y))) = W | f
	cy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aU = cy + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aU
	if aU == 200 {
		aY = aS
		goto ar
	}
	K = aS
	goto g
F:
	i = 0
	goto a
am:
	g = z + 1448
	A = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	a0 = ac + 40
	if uint32(a0) <= uint32(cH) {
		goto au
	}
	ad = 2
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	m.StepsLeft = b - 1
	a3 = Fn3680(m, B)
	a = m.M
	b = m.StepsLeft
	if a3 == 99 {
		goto av
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if cN != 0 {
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = b - 1
	Fn3483(m, cO+832, a3)
	a = m.M
	b = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, _consts[16]))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cK+cP))))
	if cQ != 1 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	a7 = af + 8
	a8 = af + 40
	if uint32(a8) <= uint32(cR) {
		goto aw
	}
	m.StepsLeft = b - 1
	cT = Fn3680(m, n)
	a = m.M
	b = m.StepsLeft
	if cT != 99 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ba = ag + 8
	bb = ag + 40
	cU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(cU) < uint32(bb) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad | g
	cV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bc = cV + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bc
	if bc != 200 {
		L = ba
		goto i
	}
	bd = ba
ax:
	ah = n
	be = bd
ay:
	cX = *(*int32)(unsafe.Add(a, uint32(ah)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(ah)+156)) = g
	ai = be
s:
	s = ai
	goto m
au:
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	*(*int32)(unsafe.Add(a, uint32(ac))) = g | 2
	cI = *(*int32)(unsafe.Add(a, uint32(z)+1464))
	a1 = cI + 1
	*(*int32)(unsafe.Add(a, uint32(z)+1464)) = a1
	a2 = ac + 8
	if a1 != 200 {
		s = a2
		goto m
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+156))
	*(*int32)(unsafe.Add(a, uint32(z)+1456)) = cJ
	*(*int32)(unsafe.Add(a, uint32(A)+156)) = g
	s = a2
	goto m
i:
	ai = L
	goto s
av:
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	a4 = ae + 8
	a5 = ae + 40
	cL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(cL) < uint32(a5) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad | g
	cM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a6 = cM + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a6
	if a6 != 200 {
		L = a4
		goto i
	}
	ah = B
	be = a4
	goto ay
az:
	ai = 0
	goto s
h:
	m.StepsLeft = b - 1
	cW = Fn3396(m, l1, 43)
	a = m.M
	b = m.StepsLeft
	L = cW
	goto i
aw:
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	*(*int32)(unsafe.Add(a, uint32(af))) = ad | g
	cS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a9 = cS + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a9
	if a9 == 200 {
		bd = a7
		goto ax
	}
	L = a7
	goto i
an:
	i = 0
	goto a
H:
	if uint32(d) <= 2 {
		goto aA
	}
	if uint32(d) < 1073741823 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	bn = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = c0 + bn
	bo = 0
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, bo)
	a = m.M
	b = m.StepsLeft
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = c1 - bn
	bq = bo
aB:
	i = bq
	goto a
o:
	bq = aj
	goto aB
c:
	m.StepsLeft = b - 1
	c2 = Fn5976(m, l1, j, d, l2)
	a = m.M
	b = m.StepsLeft
	aj = c2
	goto o
aC:
	bp = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[6])))
	if bp != 0 {
		aj = bp
		goto o
	}
	goto c
aA:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if d == 0 {
		goto aC
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[14])))
	if d == 1 {
		goto aD
	}
	if 127 < uint32(N) {
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[15]))))
	if bi == 255 {
		goto c
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if 127 < uint32(bj) {
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[15]))))
	if bk == 255 {
		goto c
	}
	bl = bh + bi<<8 + bk<<2
aE:
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bm == 0 {
		goto c
	}
	aj = bm
	goto o
aD:
	if 255 < uint32(N) {
		goto c
	}
	bl = bh + N<<2 + 16384
	goto aE
I:
	if l1 != 0 {
		goto aF
	}
aG:
	i = 0
	goto a
aF:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	br = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = c3 + br
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, 0)
	a = m.M
	b = m.StepsLeft
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = c4 - br
	goto aG
J:
	m.StepsLeft = b - 1
	c6 = Fn1106(m, h, 1)
	a = m.M
	b = m.StepsLeft
	if c6 != 0 {
		c7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		c8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		bs = c8
		bt = c7
		goto K
	}
	i = 0
	goto a
L:
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 171798691840
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	if O != 0 {
		u = O
		goto S
	}
	bw = P
	bx = D
	goto M
N:
	am = by
	an = ak
	bB = bw
	goto P
O:
	da = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+73)) = uint8(da)
	goto W
Q:
	base.MemoryCopy(m, am, bB, an)
	goto R
T:
	p = u
	goto q
U:
	p = u
	goto q
V:
	de = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+73)) = uint8(de)
	goto p
X:
	m.StepsLeft = b - 1
	dh = Fn1106(m, h, G)
	a = m.M
	b = m.StepsLeft
	if dh == 0 {
		goto ab
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = di
	goto Y
Z:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bJ = 1
	bK = ao << (uint(bJ) % 32)
	ap = bK + bI
	bL = ap + G<<(uint(bJ)%32)
	bM = ap + 2
	if uint32(bM) < uint32(bL) {
		goto aH
	}
	bN = bM
aI:
	bO = (bI^-1-bK+bN)&-2 + 2
	if bO != 0 {
		goto aJ
	}
aK:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bP = dj
	goto aa
aH:
	bN = bL
	goto aI
aJ:
	base.MemoryFill(m, ap, int32(0), bO)
	goto aK
ac:
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = dl + bS
	bT = 0
	m.StepsLeft = b - 1
	Fn11038(m, l1, 129, bT, bS)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = dm - 1
	v = bT
	goto l
ad:
	aq = H + 1448
	I = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	do = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	bU = ar + 24
	if !(uint32(bU) <= uint32(do)) {
		m.StepsLeft = b - 1
		dr = Fn3395(m, l1, 2, 44, 16, aq)
		a = m.M
		b = m.StepsLeft
		e = dr
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bU
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq | 2
	dp = *(*int32)(unsafe.Add(a, uint32(H)+1464))
	bV = dp + 1
	*(*int32)(unsafe.Add(a, uint32(H)+1464)) = bV
	bW = ar + 8
	if bV != 200 {
		e = bW
		goto k
	}
	dq = *(*int32)(unsafe.Add(a, uint32(I)+156))
	*(*int32)(unsafe.Add(a, uint32(H)+1456)) = dq
	*(*int32)(unsafe.Add(a, uint32(I)+156)) = aq
	e = bW
	goto k
t:
	m.StepsLeft = b - 1
	Fn6691(m, 8467171)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	q = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	dt = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	bX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dt|base.B2i32(bX != 1) == 0 {
		goto aL
	}
	if bX == 3 {
		goto aM
	}
	bY = 16
aN:
	bZ = bY
aO:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(bZ))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	dv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dv
	goto af
aL:
	if Q < 0 {
		goto t
	}
	du = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = Q << 1
	m.StepsLeft = b - 1
	at = Fn1061(m, as)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		goto t
	}
	if as != 0 {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	bZ = 16
	goto aO
aP:
	base.MemoryCopy(m, at, du, as)
	goto aQ
aM:
	bY = 4112
	goto aN
ag:
	v = 0
	goto l
ah:
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dx = *(*int32)(unsafe.Add(a, uint32(au)+8))
	switch dx - 2 {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
		goto d
	}
u:
	dL = 1040
	dM = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(dL))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	v = dM
	goto l
aS:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	b3 = k + 868
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+872))
	dD = *(*int32)(unsafe.Add(a, uint32(k)+876))
	if b5 == dD {
		goto aT
	}
	b6 = b5
aU:
	av = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+872)) = av
	if av != 0 {
		goto aV
	}
	cb = 0
	m.StepsLeft = b - 1
	Fn10874(m, cb, cb)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	dy = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(au)))
	dA = m.G0
	R = dA - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = dy
	b0 = R + 12
	m.StepsLeft = b - 1
	b1 = Fn3682(m, J+40, b0, b0)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		goto v
	}
	dB = *(*int32)(unsafe.Add(a, uint32(J)+64))
	b2 = dB + dz<<1
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = b2
	dC = *(*int32)(unsafe.Add(a, uint32(J)+148))
	if uint32(b2) <= uint32(dC<<3) {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3683(m, J)
	a = m.M
	b = m.StepsLeft
v:
	m.G0 = R + 16
	if b1 == 0 {
		goto u
	}
	goto d
w:
	if cc != 0 {
		goto d
	}
	goto u
aT:
	m.StepsLeft = b - 1
	dE = Fn2418(m, b3, 1)
	a = m.M
	b = m.StepsLeft
	if dE != 0 {
		dF = *(*int32)(unsafe.Add(a, uint32(k)+872))
		b6 = dF
		goto aU
	}
	cc = 0
	goto w
aV:
	dG = *(*int32)(unsafe.Add(a, uint32(b3)))
	b7 = dG + av<<3
	b8 = 8
	b9 = b4 - b8
	*(*int32)(unsafe.Add(a, uint32(b7-4))) = b9
	*(*int32)(unsafe.Add(a, uint32(b7-b8))) = e
	dH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b9)))))
	if 1 < uint32(dH) {
		goto x
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b4-4)))
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+64))
	ca = dI + dJ + 8
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = ca
	dK = *(*int32)(unsafe.Add(a, uint32(k)+148))
	if uint32(ca) <= uint32(dK<<3) {
		goto x
	}
	m.StepsLeft = b - 1
	Fn3683(m, k)
	a = m.M
	b = m.StepsLeft
x:
	cc = 1
	goto w
ai:
	aw = dV
	goto aj
y:
	m.StepsLeft = b - 1
	Fn1062(m, cj)
	a = m.M
	b = m.StepsLeft
	i = v
	goto a
al:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = d0 - 8
	ci = 1
	d1 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ax))), base.Ui32(ci)))
	if d1 != ci {
		i = v
		goto a
	}
	d2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)))))
	cj = ax
	goto y
ak:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cj = dZ
	goto y
}
func Fn5297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, aq, e, v, n, ar, I, f, s, w, J, x int64
	var as, b, K, y, L, at, t, N, au, O, av, P, aw, Q, R, ax int32
	var ay, az, S, aA, T, U, z, V, aB, aC, aD, W, X, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, Y, aP, aQ, aR, aS, aT, Z, aU int32
	var aa, o, ab, A, ac, aV, aW, aX, aY, B, C, aZ, g, ad, ae, af int32
	var ag, a0, a1, a2, p, D, ah, a3, a4, a5, ai, a6, d, a7, aj, ak int32
	var r, a8, E, h, F, a9, ba, al, am, bb, bc, bd, be, bf, bg, G int32
	var an, q, bh, bi, bj, bk, bl, bm, u int32
	var bn, i, ao, j, bo, k, ap, l float64
	_ = au
	H = 0
	as = m.G0
	b = as - 80
	m.G0 = b
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aq != -506806140923 {
		goto o
	}
	K = l2 + 16
	if l1 != 0 {
		goto p
	}
	y = 8637704
q:
	e = *(*int64)(unsafe.Add(a, uint32(y)))
	if e&-2147483648 == -541165879296 {
		goto r
	}
	v = e & -4294967296
	if v == -523986010112 {
		n = 0
		goto g
	}
	if v == -541165879296 {
		j = base.F64_convert_i32_s(base.I32_wrap_i64(e))
		goto c
	}
	if uint64(e) < 18446743528248705024 {
		goto s
	}
	if v != -489626271744 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e))))
	if L&2048 == 0 {
		goto h
	}
	j = base.F64_convert_i32_u(int32(uint32(L) >> 16))
c:
	if base.F64_lt(j, float64(0))|base.F64_ge(j, float64(9.007199254740992e+15)) != 0 {
		goto t
	}
	n = base.I64_trunc_sat_f64_u(j)
g:
	t = 1
	N = l2 + 24
	au = base.B2i32(uint32(l1) <= uint32(t))
	if uint32(l1) <= uint32(t) {
		goto u
	}
	O = N
v:
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(O)+4)))
	if ar<<32 == -498216206336 {
		goto w
	}
	Z = t
	x = H
x:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = b + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	ab = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	A = b + 24
	ac = *(*int32)(unsafe.Add(a, uint32(K+l1<<3)))
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac != aV {
		goto y
	}
z:
	if 2147483648 <= uint64(n) {
		goto A
	}
	if Z == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	D = b + 68
	m.StepsLeft = c - 1
	Fn5282(m, b+48, l0, base.I32_wrap_i64(n), A)
	a = m.M
	c = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+796))
	if a5 != 0 {
		goto C
	}
i:
	if ah == 0 {
		q = o
		goto a
	}
	an = ah
D:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(an) | -498216206336
	q = 1
a:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	u = q
f:
	m.G0 = b + 80
	m.StepsLeft = c
	return u
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8463164
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b, 1)
	a = m.M
	c = m.StepsLeft
	u = 0
	goto f
j:
	u = 0
	goto f
p:
	y = K
	goto q
r:
	n = e & 2147483647
	goto g
s:
	i = base.F64_reinterpret_i64(e)
E:
	if base.F64_eq(i, float64(0)) != 0 {
		j = float64(0)
		goto c
	}
	if base.F64_eq(i, i) != 0 {
		goto F
	}
	ao = float64(0)
G:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(i)&9223372036854775807) {
		j = ao
		goto c
	}
	j = base.F64_add(base.F64_trunc(i), float64(0))
	goto c
h:
	m.StepsLeft = c - 1
	at = Fn1672(m, l0, y, b+48)
	a = m.M
	c = m.StepsLeft
	if at == 0 {
		goto j
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+48))
	i = bn
	goto E
F:
	ao = i
	goto G
t:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	c = m.StepsLeft
	u = 0
	goto f
b:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	goto j
H:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
u:
	O = 8637704
	goto v
w:
	if uint32(l1) <= uint32(t) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 12
	I = *(*int64)(unsafe.Add(a, uint32(N)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av
	P = base.I32_wrap_i64(I)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Q = b + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = Q
	R = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[7])))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+1060))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I&4294967295 | -498216206336
	S = 48
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + S
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + S
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	T = b + 76
	U = b + 56
	z = b + 24
	V = b + 44
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	W = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if W != 0 {
		goto I
	}
J:
	m.StepsLeft = c - 1
	aE = Fn6978(m, l0, V, U, T, z)
	a = m.M
	c = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if aE == 0 {
		goto b
	}
K:
	f = *(*int64)(unsafe.Add(a, uint32(b)+24))
	s = f & -4294967296
	aO = base.B2i32(s == -523986010112)
	if s == -523986010112 {
		J = H
		goto k
	}
	if f&-2147483648 == -541165879296 {
		goto L
	}
	if s == -541165879296 {
		l = base.F64_convert_i32_s(base.I32_wrap_i64(f))
		goto d
	}
	if uint64(f) < 18446743528248705024 {
		goto M
	}
	if s != -489626271744 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f))))
	if Y&2048 == 0 {
		goto l
	}
	l = base.F64_convert_i32_u(int32(uint32(Y) >> 16))
d:
	if base.F64_lt(l, float64(0))|base.F64_ge(l, float64(9.007199254740992e+15)) != 0 {
		goto N
	}
	w = base.I64_trunc_sat_f64_u(l)
O:
	if uint64(n) <= uint64(w) {
		J = w
		goto k
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 625, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto b
P:
	m.StepsLeft = c - 1
	aJ = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, V, U, T, z)
	a = m.M
	c = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aJ == 0 {
		goto b
	}
	goto K
I:
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if X != 0 {
		goto P
	}
	goto J
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	Z = aO
	x = J
	goto x
L:
	w = f & 2147483647
	goto O
M:
	k = base.F64_reinterpret_i64(f)
Q:
	if base.F64_eq(k, float64(0)) != 0 {
		l = float64(0)
		goto d
	}
	if base.F64_eq(k, k) != 0 {
		goto R
	}
	ap = float64(0)
S:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(k)&9223372036854775807) {
		l = ap
		goto d
	}
	l = base.F64_add(base.F64_trunc(k), float64(0))
	goto d
l:
	m.StepsLeft = c - 1
	aP = Fn1672(m, l0, z, b+48)
	a = m.M
	c = m.StepsLeft
	if aP == 0 {
		goto b
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+48))
	k = bo
	goto Q
R:
	ap = k
	goto S
N:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	m.StepsLeft = c - 1
	aW = Fn6852(m, l0, b+56, 27, A)
	a = m.M
	c = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aW == 0 {
		q = o
		goto a
	}
	goto z
A:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	q = o
	goto a
B:
	if 2147483648 <= uint64(x) {
		goto T
	}
	B = base.I32_wrap_i64(n)
	C = base.I32_wrap_i64(x)
	aZ = m.G0
	g = aZ - 16
	m.G0 = g
	if B < 0 {
		goto U
	}
	if C < 0 {
		goto V
	}
	if uint32(C) < uint32(B) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0
	m.StepsLeft = c - 1
	Fn5299(m, g+4, l0, B, C, A)
	a = m.M
	c = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+796))
	if a2 == 0 {
		p = ag
		goto e
	}
	m.StepsLeft = c - 1
	Fn5496(m, g+12)
	a = m.M
	c = m.StepsLeft
	p = ag
e:
	m.G0 = g + 16
	if p == 0 {
		q = o
		goto a
	}
	an = p
	goto D
T:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	q = o
	goto a
U:
	ad = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 33, ad)
	a = m.M
	c = m.StepsLeft
	p = ad
	goto e
V:
	ae = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 33, ae)
	a = m.M
	c = m.StepsLeft
	p = ae
	goto e
W:
	af = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 625, af)
	a = m.M
	c = m.StepsLeft
	p = af
	goto e
C:
	ai = 0
	a6 = m.G0
	d = a6 - 16
	m.G0 = d
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	aj = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+248))
	*(*int32)(unsafe.Add(a, uint32(aj)+248)) = ai
	if ak == ai {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(D)))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+1100))
	if 1 < a8 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)+160))
	*(*int32)(unsafe.Add(a, uint32(r)+160)) = E + 1
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(h)+84))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1304)))
	if a9 != 0 {
		G = E
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+1100))
	if ba == 4 {
		G = E
		goto n
	}
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+1304)) = uint8(al)
	am = 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h + am
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	bb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(h)+88))
	m.StepsLeft = c - 1
	Fn5501(m, bc, h, d+am)
	a = m.M
	c = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+1304)) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(r)+160))
	G = bg - al
n:
	*(*int32)(unsafe.Add(a, uint32(r)+160)) = G
m:
	m.G0 = d + 16
	goto i
	goto i
}
func Fn5309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bz, A, aj, x, l, bA, bB, bC, bD, ak, al, bE, am, an, G int32
	var n, bF, bG, H, bH, bI, bJ, ao, ap, bK, I, bL, bM, bN, aq, B int32
	var bO, ar, J, as, K, at, L, au, bP, av, aw, ax, ay, h, bQ, q int32
	var bR, bS, bT, bU, bV, bW, bX, az, bY, bZ, b0, b1, b2, N, b3, b4 int32
	var t, y, i, b5, b6, b7, b8, aA, aB, b9, aC, aD, O, o, ca, cb int32
	var P, cc, cd, ce, aE, aF, cf, Q, cg, ch, ci, aG, C, cj, aH, R int32
	var aI, S, aJ, T, aK, ck, aL, aM, aN, aO, j, cl, r, cm, cn, co int32
	var cp, cq, cr, cs, aP, ct, cu, cv, cw, cx, U, cy, cz, D, cA, aQ int32
	var aR, cB, cC, cD, cE, cF, cG, V, E, s, cH, cI, cJ, cK, aS, aT int32
	var cL, aU, aV, W, g, aW, aX, c, k, aY, f, aZ, a0, a1, a2, a3 int32
	var a4, a5, u, X, a6, a7, a8, a9, ba, bb, e, z, bc, bd, be, bf int32
	var Y, bg, Z, bh, aa, bi, bj, bk, ab, bl, bm, bn, ac, bo, ad, ae int32
	var bp, cM, bq, p, cN, br, cO, cP, cQ, bs, af, bt, bu, bv, F, ag int32
	var cR, bw, bx, cS, cT, ah, cU, cV, cW, by, cX, cY, v int32
	var d, ai, cZ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bA, bB, bC, bO, bY, b3, b5, b6, b7, cj, ct, cy, cH, cI, cJ, cW
	_ = cY
	w = 2
	if 1073741824 < uint32(l1) {
		v = w
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 == 0 {
		goto o
	}
	if 134217727 < uint32(l1) {
		v = w
		goto b
	}
	t = l1 << 5
	m.StepsLeft = b - 1
	y = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y != 0 {
		goto p
	}
	D = 0
	cA = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cA+172)))
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	cB = *(*int32)(unsafe.Add(a, uint32(aR)+68))
	if aQ != cB {
		V = D
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+968))
	if cD != 0 {
		V = D
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, aR+832)
	a = m.M
	b = m.StepsLeft
	switch D {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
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
	aW = l1 & 7
	aX = g + l1<<2
	if uint32(l1) < 8 {
		goto t
	}
	c = aX
	k = g
	aY = l1 & 2147483640
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(k+4))) = f
	*(*int32)(unsafe.Add(a, uint32(c+52))) = f
	*(*int64)(unsafe.Add(a, uint32(c+44))) = d
	*(*int64)(unsafe.Add(a, uint32(c+36))) = d
	aZ = 28
	*(*int64)(unsafe.Add(a, uint32(c+aZ))) = d
	a0 = 8
	*(*int32)(unsafe.Add(a, uint32(k+a0))) = f
	*(*int32)(unsafe.Add(a, uint32(c+80))) = f
	*(*int64)(unsafe.Add(a, uint32(c+72))) = d
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = d
	*(*int64)(unsafe.Add(a, uint32(c+56))) = d
	*(*int32)(unsafe.Add(a, uint32(k+12))) = f
	*(*int32)(unsafe.Add(a, uint32(c+108))) = f
	*(*int64)(unsafe.Add(a, uint32(c+100))) = d
	*(*int64)(unsafe.Add(a, uint32(c+92))) = d
	*(*int64)(unsafe.Add(a, uint32(c+84))) = d
	*(*int32)(unsafe.Add(a, uint32(k+16))) = f
	*(*int32)(unsafe.Add(a, uint32(c+136))) = f
	*(*int64)(unsafe.Add(a, uint32(c+128))) = d
	*(*int64)(unsafe.Add(a, uint32(c+120))) = d
	*(*int64)(unsafe.Add(a, uint32(c+112))) = d
	*(*int32)(unsafe.Add(a, uint32(k+20))) = f
	*(*int32)(unsafe.Add(a, uint32(c+164))) = f
	*(*int64)(unsafe.Add(a, uint32(c+156))) = d
	*(*int64)(unsafe.Add(a, uint32(c+148))) = d
	*(*int64)(unsafe.Add(a, uint32(c+140))) = d
	*(*int32)(unsafe.Add(a, uint32(k+24))) = f
	*(*int32)(unsafe.Add(a, uint32(c+192))) = f
	*(*int64)(unsafe.Add(a, uint32(c+184))) = d
	*(*int64)(unsafe.Add(a, uint32(c+176))) = d
	*(*int64)(unsafe.Add(a, uint32(c+168))) = d
	*(*int32)(unsafe.Add(a, uint32(k+aZ))) = f
	*(*int32)(unsafe.Add(a, uint32(c+220))) = f
	*(*int64)(unsafe.Add(a, uint32(c+212))) = d
	*(*int64)(unsafe.Add(a, uint32(c+204))) = d
	*(*int64)(unsafe.Add(a, uint32(c+196))) = d
	a1 = k + 32
	a2 = c + 224
	a3 = aY - a0
	if a3 != 0 {
		c = a2
		k = a1
		aY = a3
		goto u
	}
	if aW == 0 {
		goto j
	}
	a4 = a2
	a5 = a1
v:
	u = a4
	X = a5
	a6 = aW
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = a7
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = a7
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(u))) = ai
	a8 = a6 - 1
	if a8 != 0 {
		u = u + 28
		X = X + 4
		a6 = a8
		goto w
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	if uint32(l1) < 2 {
		goto x
	}
	a9 = base.I32_clz(l1 - 1)
y:
	cZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(a9) | cZ&-256 + 256
	if A != 0 {
		goto z
	}
A:
	v = 1
	goto b
o:
	if 134217727 < uint32(l1) {
		v = w
		goto b
	}
	aj = l1 << 5
	m.StepsLeft = b - 1
	x = Fn1061(m, aj)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		v = w
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = 48
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	bC = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l)+48)), base.Ui32(aj)))
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if uint32(bD) < uint32(ak) {
		g = x
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	bE = *(*int32)(unsafe.Add(a, uint32(al)+968))
	if bE != 0 {
		g = x
		goto a
	}
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	an = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if an == -1 {
		goto B
	}
	G = an
C:
	if uint32(am) < uint32(G) {
		g = x
		goto a
	}
	n = al + 832
	bF = 5
	bG = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bG+172)))
	bH = *(*int32)(unsafe.Add(a, uint32(H)+112))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+968))
	if bI != 0 {
		goto d
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	ao = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+2349)) = uint16(ao)
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2348)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(n)+2351)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(n)+2340)) = base.I64_extend_i32_u(am) | base.I64_extend_i32_u(G)<<32
	if bJ == ap {
		goto D
	}
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+2316)) = uint8(b0)
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+3196))))
	if b1 != 99 {
		goto d
	}
E:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+3196)), uint32(bF))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)))
	N = *(*int32)(unsafe.Add(a, uint32(b2)+68))
	b3 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(N)+1260)), base.Ui32(int32(2))))
	b4 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(N)+1276)), uint32(b4))
	m.StepsLeft = b - 1
	Fn7353(m, N)
	a = m.M
	b = m.StepsLeft
d:
	g = x
	goto a
B:
	G = ak
	goto C
D:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	I = *(*int32)(unsafe.Add(a, uint32(bK)+68))
	if I != H {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(H)+112))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+968))
	if bM&-2 == 2 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(I)+112))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(bN)+3668)) = uint8(aq)
	B = *(*int32)(unsafe.Add(a, uint32(I)+112))
	bO = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(B)+4020)), base.Ui32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(B)+944))
	if ar == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(B)+940))
	as = ar << 2
	K = as - 4
	at = 28
	if K&at != at {
		goto F
	}
	ay = J
G:
	if uint32(K) < 28 {
		goto l
	}
	h = ay
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ)+2316)) = uint8(q)
	bR = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*uint8)(unsafe.Add(a, uint32(bR)+2316)) = uint8(q)
	bS = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*uint8)(unsafe.Add(a, uint32(bS)+2316)) = uint8(q)
	bT = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*uint8)(unsafe.Add(a, uint32(bT)+2316)) = uint8(q)
	bU = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*uint8)(unsafe.Add(a, uint32(bU)+2316)) = uint8(q)
	bV = *(*int32)(unsafe.Add(a, uint32(h+20)))
	*(*uint8)(unsafe.Add(a, uint32(bV)+2316)) = uint8(q)
	bW = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*uint8)(unsafe.Add(a, uint32(bW)+2316)) = uint8(q)
	bX = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*uint8)(unsafe.Add(a, uint32(bX)+2316)) = uint8(q)
	az = h + 32
	if az != J+as {
		h = az
		goto H
	}
l:
	bY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(B)+4020)), base.Ui32(int32(1))))
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+3196))))
	if bZ == 99 {
		goto E
	}
	goto d
k:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
F:
	L = J
	au = 0 - (int32(uint32(K)>>2)+1)&7
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(bP)+2316)) = uint8(av)
	aw = L + 4
	ax = au + av
	if ax != 0 {
		L = aw
		au = ax
		goto I
	}
	ay = aw
	goto G
p:
	b5 = 48
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	b7 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(t)))
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(b8) < uint32(aA) {
		g = y
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aB)+968))
	if b9 != 0 {
		g = y
		goto a
	}
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if aD == -1 {
		goto J
	}
	O = aD
K:
	if uint32(aC) < uint32(O) {
		g = y
		goto a
	}
	o = aB + 832
	ca = 5
	cb = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(cb+172)))
	cc = *(*int32)(unsafe.Add(a, uint32(P)+112))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+968))
	if cd != 0 {
		goto e
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	aE = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+2349)) = uint16(aE)
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+2348)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(o)+2351)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(o)+2340)) = base.I64_extend_i32_u(aC) | base.I64_extend_i32_u(O)<<32
	if ce == aF {
		goto L
	}
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2316)) = uint8(cv)
	cw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+3196))))
	if cw != 99 {
		goto e
	}
M:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+3196)), uint32(ca))
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	U = *(*int32)(unsafe.Add(a, uint32(cx)+68))
	cy = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(U)+1260)), base.Ui32(int32(2))))
	cz = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(U)+1276)), uint32(cz))
	m.StepsLeft = b - 1
	Fn7353(m, U)
	a = m.M
	b = m.StepsLeft
e:
	g = y
	goto a
J:
	O = aA
	goto K
L:
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = *(*int32)(unsafe.Add(a, uint32(cf)+68))
	if Q != P {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(P)+112))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+968))
	if ch&-2 == 2 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(ci)+3668)) = uint8(aG)
	C = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	cj = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(C)+4020)), base.Ui32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(C)+944))
	if aH == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(C)+940))
	aI = aH << 2
	S = aI - 4
	aJ = 28
	if S&aJ != aJ {
		goto N
	}
	aO = R
O:
	if uint32(S) < 28 {
		goto n
	}
	j = aO
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(cl)+2316)) = uint8(r)
	cm = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*uint8)(unsafe.Add(a, uint32(cm)+2316)) = uint8(r)
	cn = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*uint8)(unsafe.Add(a, uint32(cn)+2316)) = uint8(r)
	co = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*uint8)(unsafe.Add(a, uint32(co)+2316)) = uint8(r)
	cp = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*uint8)(unsafe.Add(a, uint32(cp)+2316)) = uint8(r)
	cq = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*uint8)(unsafe.Add(a, uint32(cq)+2316)) = uint8(r)
	cr = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*uint8)(unsafe.Add(a, uint32(cr)+2316)) = uint8(r)
	cs = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*uint8)(unsafe.Add(a, uint32(cs)+2316)) = uint8(r)
	aP = j + 32
	if aP != R+aI {
		j = aP
		goto P
	}
n:
	ct = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(C)+4020)), base.Ui32(int32(1))))
	cu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+3196))))
	if cu == 99 {
		goto M
	}
	goto e
m:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
N:
	T = R
	aK = 0 - (int32(uint32(S)>>2)+1)&7
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(T)))
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(ck)+2316)) = uint8(aL)
	aM = T + 4
	aN = aK + aL
	if aN != 0 {
		T = aM
		aK = aN
		goto Q
	}
	aO = aM
	goto O
f:
	if E == 0 {
		v = w
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	cH = 48
	cI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	cJ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(s)+48)), base.Ui32(t)))
	cK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	aS = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if uint32(cK) < uint32(aS) {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	cL = *(*int32)(unsafe.Add(a, uint32(aT)+968))
	if cL != 0 {
		goto g
	}
	aU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+68))
	if aV == -1 {
		goto R
	}
	W = aV
S:
	if uint32(aU) < uint32(W) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3485(m, aT+832, s, 5, aU, W)
	a = m.M
	b = m.StepsLeft
g:
	g = E
	goto a
c:
	E = V
	goto f
q:
	m.StepsLeft = b - 1
	cG = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	V = cG
	goto c
s:
	m.StepsLeft = b - 1
	cF = Fn1064(m, D, t)
	a = m.M
	b = m.StepsLeft
	E = cF
	goto f
r:
	m.StepsLeft = b - 1
	cE = Fn1063(m, t, 1)
	a = m.M
	b = m.StepsLeft
	E = cE
	goto f
R:
	W = aS
	goto S
t:
	a4 = aX
	a5 = g
	goto v
x:
	a9 = 32
	goto y
z:
	ba = 32 - bz
	bb = int32(1) << (uint(ba) % 32)
	e = A + bb<<2
	z = A
	bc = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bd) < 2 {
		goto h
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bf = 32 - be
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bg = bd & -2
	Z = int32(uint32(bg) >> (uint(be) % 32))
	bh = 2
	aa = Y + Z<<(uint(bh)%32)
	bi = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(bi) < uint32(bh) {
		goto U
	}
	bk = -1
	ab = 1
	bl = aa
	bm = Z
	bn = bi
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn | ac
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = (ab + bm) & int32(int64(bk<<(uint(bf)%32))^int64(bk))
	ae = bo + ad<<2
	bp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(ac) < uint32(bp) {
		ab = ab + ac
		bl = ae
		bm = ad
		bn = bp
		goto V
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bq = ae
	p = bo + int32(1)<<(uint(32-cM)%32)<<2 + ad*28
W:
	*(*int32)(unsafe.Add(a, uint32(bq))) = bg
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	*(*int32)(unsafe.Add(a, uint32(p))) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = br
	cP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cQ
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = e + 20
	if bs == af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967296
i:
	cS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(cT) < 2 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(ah == af)|base.B2i32(ah == 0) != 0 {
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cU)+48)), base.Ui32(cV<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	by = bc + 1
	if by != bb {
		e = e + 28
		z = z + 4
		bc = by
		goto T
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cX)+48)), base.Ui32(int32(32)<<(uint(ba)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto A
U:
	if Y != 0 {
		goto Y
	}
	bj = 0
Z:
	bq = aa
	p = Y + bj<<2 + Z*28
	goto W
Y:
	bj = int32(1) << (uint(bf) % 32)
	goto Z
X:
	bt = p + 20
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bu == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = bv
	ag = bt
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	bw = 4
	bx = F + bw
	if uint32(bx) < uint32(bv+bu<<2) {
		F = bx
		ag = ag + bw
		goto aa
	}
	goto i
	goto i
}
func Fn5344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bM, c, W, bN, bO, bP, o, aG, bQ, aH, bR, bS, bT, bU, bV, bW int32
	var f, X, bX, aI, bY, aJ, aK, bZ, b0, aL, aM, b1, b2, v, p, b3 int32
	var b4, b5, aN, Y, b6, d, b7, E, b8, aO, aP, aQ, b9, ca, cb, Z int32
	var cc, cd, ce, cf, cg, aR, F, aS, aa, ch, ci, cj, ck, ab, ac, G int32
	var aT, aU, aV, cl, aW, cm, ad, ae, cn, co, aX, aY, aZ, cp, g, cq int32
	var a0, cr, cs, H, ct, a1, cu, cv, af, cw, cx, a2, cy, a3, a4, cz int32
	var cA, a5, cB, cC, cD, cE, cF, ag, cG, cH, cI, cJ, z, cK, cL, cM int32
	var a6, cN, w, a7, cO, cP, cQ, cR, cS, cT, i, ah, cU, a8, cV, a9 int32
	var ai, cW, cX, ba, bb, cY, cZ, bc, c0, bd, be, c1, c2, bf, c3, I int32
	var J, K, c4, bg, bh, c5, c6, c7, x, aj, bi, A, u, c8, L, c9 int32
	var bj, da, db, dc, dd, de, df, q, B, bk, ak, dg, e, dh, N, di int32
	var bl, bm, bn, dj, dk, dl, al, dm, dn, do, dp, dq, bo, O, bp, am int32
	var dr, ds, dt, du, an, ao, P, dv, r, bq, br, bs, dw, dx, dy, dz int32
	var dA, j, bt, bu, dB, h, bv, ap, dC, C, Q, R, bw, aq, dD, l int32
	var bx, by, dE, dF, dG, S, dH, ar, dI, dJ, dK, dL, D, dM, dN, dO int32
	var as, dP, dQ, s, dR, dS, dT, dU, at, bz, dV, dW, dX, dY, dZ, T int32
	var d0, d1, au, d2, d3, d4, bA, av, d5, t, d6, d7, y, d8, aw, bB int32
	var d9, ax, ea, ay, bC, eb, az, bD, bE, ec, ed, aA, ee, ef, eg, eh int32
	var ei, aB, ej, bF, ek, el, em, en, eo, ep, n, k, eq, er, es, et int32
	var aC, U, aD, eu, bG, ev, aE, ew, ex, aF int32
	var bH, V, ey, ez, eA, bI, bJ, eB, eC, bK, eD, bL, eE, eF, eG, eH int64
	_ = c9
	bM = m.G0
	c = bM - 112
	m.G0 = c
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bH&-4294967296 != -498216206336 {
		goto m
	}
	W = base.I32_wrap_i64(bH)
	bN = *(*int32)(unsafe.Add(a, uint32(W)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if bP == 25455592 {
		J = W
		goto f
	}
	o = W
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	if bQ&48 != 0 {
		goto x
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if bR != 25437567 {
		goto y
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o&-1048576)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+672))
	bU = *(*int32)(unsafe.Add(a, uint32(aG)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bT == bV {
		goto z
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+9)))
	if bW != 0 {
		v = 0
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if f == 0 {
		v = f
		goto b
	}
	X = f & -1048576
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if bX != 0 {
		v = f
		goto b
	}
	aI = X - -64
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI+int32(uint32(f)>>6)&16380-256)))))
	aJ = int32(uint32(f) >> 3)
	if int32(uint32(bY)>>(uint(aJ)%32))&1 != 0 {
		v = f
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(X)+32))
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)+8))))
	if bZ != 0 {
		goto A
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if b0 == 1 {
		v = f
		goto b
	}
	aL = 1
	aM = aJ&131071 + aL
	b1 = 0
	b2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI+int32(uint32(aM)>>3)&32764-256)))))
	if int32(uint32(b2)>>(uint(aM)%32))&aL == b1 {
		v = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, f)
	a = m.M
	b = m.StepsLeft
	v = f
b:
	p = v
d:
	if p != 0 {
		goto B
	}
C:
	if p == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b5 == 25455592 {
		goto D
	}
m:
	aN = 32
	Y = 0
	b6 = m.G0
	d = b6 - aN
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Y
	b7 = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(b7)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	m.StepsLeft = b - 1
	E = Fn6851(m, l0, 25380976, 8637760, d+16)
	a = m.M
	b = m.StepsLeft
	if E == Y {
		goto E
	}
	aO = E + 16
	*(*int64)(unsafe.Add(a, uint32(aO))) = -541165879296
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if aP&512 != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 12
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cb
	aa = aO
H:
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(aN|ch) | -541165879288
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = cj
	ac = ci
	G = ck
n:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	m.G0 = d + 32
	aT = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = G
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aU
	if G == 0 {
		goto I
	}
	V = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = V
	aV = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aV
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aW = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + aW
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 76
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25362028
	ad = 56
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l0 + ad
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = -541165878612
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[7])))
	aX = co + 724
	aY = 32
	aZ = c + aY
	cp = m.G0
	g = cp - aY
	m.G0 = g
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g + 8
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cq
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cr = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+ad)))
	H = *(*int32)(unsafe.Add(a, uint32(cs)+844))
	ct = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.StepsLeft = b - 1
	Fn6985(m, g+aW, H, l0, ct)
	a = m.M
	b = m.StepsLeft
	a1 = g + 16
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if cu != 0 {
		goto J
	}
	a4 = 0
	m.StepsLeft = b - 1
	cz = Fn6640(m, l0, a0+72, aX, a1)
	a = m.M
	b = m.StepsLeft
	if cz == a4 {
		a5 = a4
		goto K
	}
L:
	m.StepsLeft = b - 1
	cA = Fn5157(m, l0, a1, 25355312, c+ad, aZ, 0)
	a = m.M
	b = m.StepsLeft
	a5 = cA
K:
	cB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	m.G0 = g + 32
	cD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	if a5 == 0 {
		ag = ae
		goto o
	}
	m.StepsLeft = b - 1
	cF = Fn1950(m, l0, c+52, aZ, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	if cF == 0 {
		ag = ae
		goto o
	}
	ez = int64(*(*uint32)(unsafe.Add(a, uint32(c)+52)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ez | -498216206336
	ag = 1
o:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	aF = ag
p:
	m.G0 = c + 112
	m.StepsLeft = b
	return aF
f:
	K = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = K
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = J
	bg = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bg
	if l1 != 0 {
		goto M
	}
	bh = 8637704
N:
	eA = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = eA
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(J)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	x = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	bi = 0
	A = c - -64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if u != 0 {
		goto O
	}
	L = 0
P:
	c9 = base.B2i32(L == aj)
	if L == aj {
		q = bi
		B = bi
		goto q
	}
	bj = 1
	da = *(*int32)(unsafe.Add(a, uint32(x)+792))
	*(*int32)(unsafe.Add(a, uint32(x)+792)) = da + bj
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = x
	db = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	dd = Fn1079(m, dc, l0, A)
	a = m.M
	b = m.StepsLeft
	if dd != 0 {
		q = bj
		B = l0
		goto q
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+56))
	df = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	aC = 0
	U = l0
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(U)+88))
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = u
	if u != 0 {
		goto R
	}
	bG = 0
S:
	*(*int32)(unsafe.Add(a, uint32(U)+84)) = bG
	if aD == 0 {
		aE = aC
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aD)+792))
	*(*int32)(unsafe.Add(a, uint32(aD)+792)) = ev - 1
	aE = aC
r:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ex
	aF = aE
	goto p
D:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(z)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if cM == 25455592 {
		J = z
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+4)))
	if cN&48 != 0 {
		I = z
		goto g
	}
	w = z
	a7 = a6
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if cP != 25437567 {
		I = w
		goto g
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w&-1048576)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+672))
	cS = *(*int32)(unsafe.Add(a, uint32(a7)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if cR == cT {
		I = w
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if i == 0 {
		goto c
	}
	ah = i & -1048576
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cU != 0 {
		goto c
	}
	a8 = ah - -64
	cV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8+int32(uint32(i)>>6)&16380-256)))))
	a9 = int32(uint32(i) >> 3)
	if int32(uint32(cV)>>(uint(a9)%32))&1 != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	cW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)+8))))
	if cW != 0 {
		goto U
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if c0 == 1 {
		goto c
	}
	bd = 1
	be = a9&131071 + bd
	c1 = 0
	c2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8+int32(uint32(be)>>3)&32764-256)))))
	if int32(uint32(c2)>>(uint(be)%32))&bd == c1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3593(m, i)
	a = m.M
	b = m.StepsLeft
c:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+4)))
	if c3&48 == 0 {
		w = i
		a7 = bf
		goto T
	}
	I = i
g:
	J = I
	goto f
x:
	p = o
	goto d
y:
	p = o
	goto d
z:
	p = o
	goto d
A:
	m.StepsLeft = b - 1
	Fn3537(m, f)
	a = m.M
	b = m.StepsLeft
	p = f
	goto d
B:
	if o != p {
		o = p
		goto w
	}
	goto C
E:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	ab = b8
	ac = l0 + 12
	G = Y
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	Z = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cc
	m.StepsLeft = b - 1
	cd = Fn1962(m, l0, d+24)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	aR = 0
	if cd != 0 {
		goto V
	}
	F = aR
W:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aS
	if F == 0 {
		ab = aS
		ac = Z
		G = aR
		goto n
	}
	aa = F + 16
	goto H
F:
	if aP&1024 == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+832)))
	if b9&1 != 0 {
		goto h
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+961)))
	if ca != 0 {
		goto h
	}
	goto G
V:
	F = ce
	goto W
I:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	aF = 0
	goto p
J:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+24))
	af = int32(uint32(cv) >> 8)
	cw = *(*int32)(unsafe.Add(a, uint32(H)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	a2 = int32(uint32(cx)>>6) & 31
	if uint32(af) < uint32(a2) {
		goto X
	}
	cy = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a3 = cy + (af-a2)<<3
Y:
	ey = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ey
	goto L
X:
	a3 = H + af<<3 + 16
	goto Y
U:
	cX = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ba = 7
	bb = i & ba
	if bb == ba {
		goto Z
	}
	bc = bb
aa:
	m.StepsLeft = b - 1
	Fn3508(m, cX, i&-8, bc)
	a = m.M
	b = m.StepsLeft
	goto c
Z:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY<<2)+uint32(_consts[9])))
	bc = cZ
	goto aa
M:
	bh = l2 + 16
	goto N
q:
	bk = 32
	ak = 0
	dg = m.G0
	e = dg - bk
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ak
	dh = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(dh)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	m.StepsLeft = b - 1
	N = Fn6851(m, l0, 25380976, 8637760, e+16)
	a = m.M
	b = m.StepsLeft
	if N == ak {
		goto ab
	}
	bl = N + 16
	*(*int64)(unsafe.Add(a, uint32(bl))) = -541165879296
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if bm&512 != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 12
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dl
	am = bl
ae:
	dr = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(am))) = base.I64_extend_i32_u(bk|dr) | -541165879288
	ds = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	du = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = dt
	ao = ds
	P = du
s:
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dv
	r = 0
	if P == r {
		n = q
		k = r
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	br = *(*int32)(unsafe.Add(a, uint32(bq+56)))
	if base.B2i32(6 < uint32(br))|base.B2i32(int32(1)<<(uint(br)%32)&67 == 0) != 0 {
		goto i
	}
	bI = *(*int64)(unsafe.Add(a, uint32(bq - -64)))
	if bI&-4294967296 == -532575944704 {
		goto i
	}
	bs = base.I32_wrap_i64(bI)
	dw = *(*int32)(unsafe.Add(a, uint32(bs)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if dy != 25454256 {
		goto af
	}
ag:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 686, 0, 1)
	a = m.M
	b = m.StepsLeft
	n = q
	k = r
a:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	er = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(eq))) = er
	es = *(*int32)(unsafe.Add(a, uint32(c)+56))
	et = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(es))) = et
	if n == 0 {
		aE = k
		goto r
	}
	aC = k
	U = B
	goto Q
O:
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	L = c8
	goto P
ab:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	an = di
	ao = l0 + 12
	P = ak
	goto s
j:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = N
	al = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = al
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dm
	m.StepsLeft = b - 1
	dn = Fn1962(m, l0, e+24)
	a = m.M
	b = m.StepsLeft
	do = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq
	bo = 0
	if dn != 0 {
		goto ah
	}
	O = bo
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bp
	if O == 0 {
		an = bp
		ao = al
		P = bo
		goto s
	}
	am = O + 16
	goto ae
ac:
	if bm&1024 == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+832)))
	if dj&1 != 0 {
		goto j
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+961)))
	if dk != 0 {
		goto j
	}
	goto ad
ah:
	O = do
	goto ai
i:
	j = c + 52
	bt = 1
	bu = c + 20
	dB = m.G0
	h = dB - 16
	m.G0 = h
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	bJ = *(*int64)(unsafe.Add(a, uint32(bv+72)))
	if bJ&-4294967296 != -498216206336 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = -532575944704
	m.StepsLeft = b - 1
	Fn1121(m, bv, 7, h)
	a = m.M
	b = m.StepsLeft
	eC = int64(*(*uint32)(unsafe.Add(a, uint32(bu))))
	Q = base.I32_wrap_i64(bJ)
	*(*int64)(unsafe.Add(a, uint32(Q+16))) = base.I64_extend_i32_u(bt) | -541165879296
	m.StepsLeft = b - 1
	Fn1121(m, Q, 1, A)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(h))) = eC | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, Q, 2, h)
	a = m.M
	b = m.StepsLeft
	R = Q
t:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bw
	if R == 0 {
		goto ak
	}
	aq = c + 32
	dD = m.G0
	l = dD - 16
	m.G0 = l
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	bK = *(*int64)(unsafe.Add(a, uint32(bx - -64)))
	if bK&-4294967296 != -532575944704 {
		goto al
	}
	eG = int64(*(*uint32)(unsafe.Add(a, uint32(aq))))
	*(*int64)(unsafe.Add(a, uint32(l))) = eG | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, bx, 6, l)
	a = m.M
	b = m.StepsLeft
	D = 1
e:
	m.G0 = l + 16
	dM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	if D == 0 {
		n = q
		k = r
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	as = dO + 56
	dP = *(*int32)(unsafe.Add(a, uint32(as)))
	switch dP {
	case 0, 6:
		goto am
	case 1:
		goto an
	default:
	}
k:
	eH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eH | -498216206336
	if L == aj {
		goto ao
	}
	aB = *(*int32)(unsafe.Add(a, uint32(B)+88))
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = u
	if u != 0 {
		goto ap
	}
	bF = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(B)+84)) = bF
	if aB != 0 {
		goto ar
	}
as:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	m.StepsLeft = b - 1
	en = Fn1079(m, em, l0, l2)
	a = m.M
	b = m.StepsLeft
	n = 0
	k = en
	goto a
af:
	dz = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(dz-12)))
	if dA == 0 {
		goto i
	}
	goto ag
aj:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ap
	dC = 45
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(dC)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	m.StepsLeft = b - 1
	C = Fn6850(m, l0, 25454256, 8637760, h)
	a = m.M
	b = m.StepsLeft
	if C == ap {
		R = ap
		goto t
	}
	eB = int64(*(*uint32)(unsafe.Add(a, uint32(bu))))
	*(*int64)(unsafe.Add(a, uint32(C+16))) = base.I64_extend_i32_u(bt) | -541165879296
	m.StepsLeft = b - 1
	Fn1121(m, C, 1, A)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(h))) = eB | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, C, 2, h)
	a = m.M
	b = m.StepsLeft
	R = C
	goto t
ak:
	*(*int32)(unsafe.Add(a, uint32(K))) = bw
	n = q
	k = r
	goto a
al:
	by = base.I32_wrap_i64(bK)
	dE = *(*int32)(unsafe.Add(a, uint32(by)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if dG != 25454256 {
		eF = int64(*(*uint32)(unsafe.Add(a, uint32(aq))))
		m.StepsLeft = b - 1
		dL = Fn1734(m, by, l0, eF|-498216206336)
		a = m.M
		b = m.StepsLeft
		D = dL
		goto e
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = S
	dH = 45
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(dH)
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	m.StepsLeft = b - 1
	ar = Fn6850(m, l0, 25516024, 8637760, l)
	a = m.M
	b = m.StepsLeft
	if ar == S {
		D = S
		goto e
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	eD = int64(*(*uint32)(unsafe.Add(a, uint32(dI - -64))))
	bL = -498216206336
	eE = int64(*(*uint32)(unsafe.Add(a, uint32(aq))))
	m.StepsLeft = b - 1
	dJ = Fn4700(m, ar, l0, eD|bL, eE|bL)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		D = S
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(ar) | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, dK, 6, l)
	a = m.M
	b = m.StepsLeft
	D = 1
	goto e
at:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(eo))) = ep
	n = q
	k = r
	goto a
an:
	*(*int64)(unsafe.Add(a, uint32(as))) = -541165879293
	m.StepsLeft = b - 1
	d2 = Fn1982(m, l0, j, A, 8, 9)
	a = m.M
	b = m.StepsLeft
	if d2 != 0 {
		goto k
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if d3 < 2 {
		n = q
		k = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -523986010112
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d4
	bA = c + 32
	av = 0
	d5 = m.G0
	t = d5 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l0 + 12
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + 4
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d6
	m.StepsLeft = b - 1
	d7 = Fn6741(m, l0, bA)
	a = m.M
	b = m.StepsLeft
	if d7 == av {
		aA = av
		goto u
	}
	y = l0 + 1128
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if y == d8 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d9
	ax = l0 + 1104
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ax == ea {
		goto aw
	}
ax:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if y == eb {
		goto ay
	}
az:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = bE
	ec = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if ec == bE {
		aA = 1
		goto u
	}
	m.StepsLeft = b - 1
	ed = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	aA = ed
u:
	ee = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ee))) = ef
	m.G0 = t + 16
	if aA == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	eg = Fn5340(m, l0, j, 2, bA)
	a = m.M
	b = m.StepsLeft
	eh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei
	if eg == 0 {
		n = q
		k = r
		goto a
	}
	goto k
am:
	*(*int64)(unsafe.Add(a, uint32(as))) = -541165879292
	dQ = m.G0
	s = dQ - 16
	m.G0 = s
	dR = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(dR+56))) = -541165879291
	m.StepsLeft = b - 1
	dS = Fn1982(m, l0, j, A, 6, 7)
	a = m.M
	b = m.StepsLeft
	if dS != 0 {
		goto aA
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if dT < 2 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(s))) = l0 + 52
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = dU
	at = 0
	bz = s + 8
	m.StepsLeft = b - 1
	dV = Fn5187(m, l0, bz)
	a = m.M
	b = m.StepsLeft
	if dV == at {
		T = at
		goto l
	}
	m.StepsLeft = b - 1
	dW = Fn5341(m, l0, j, bz)
	a = m.M
	b = m.StepsLeft
	if dW == 0 {
		T = at
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(j)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+56)))
	if dY == 5 {
		T = 1
		goto l
	}
	m.StepsLeft = b - 1
	dZ = Fn5342(m, l0, j)
	a = m.M
	b = m.StepsLeft
	T = dZ
l:
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	d1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1
	au = T
v:
	m.G0 = s + 16
	if au != 0 {
		goto k
	}
	n = q
	k = r
	goto a
aA:
	au = 1
	goto v
aB:
	au = 0
	goto v
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aw + 3816
	bB = *(*int32)(unsafe.Add(a, uint32(aw)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bB
	*(*int32)(unsafe.Add(a, uint32(bB))) = y
	*(*int32)(unsafe.Add(a, uint32(aw)+3820)) = y
	goto av
aw:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ay + 3936
	bC = *(*int32)(unsafe.Add(a, uint32(ay)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bC
	*(*int32)(unsafe.Add(a, uint32(bC))) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+3940)) = ax
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = az + 3816
	bD = *(*int32)(unsafe.Add(a, uint32(az)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bD
	*(*int32)(unsafe.Add(a, uint32(bD))) = y
	*(*int32)(unsafe.Add(a, uint32(az)+3820)) = y
	goto az
ao:
	n = 0
	k = 1
	goto a
ap:
	ej = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bF = ej
	goto aq
ar:
	ek = *(*int32)(unsafe.Add(a, uint32(aB)+792))
	*(*int32)(unsafe.Add(a, uint32(aB)+792)) = ek - 1
	goto as
R:
	eu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bG = eu
	goto S
}
func Fn5545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ad, br, c, bs, bt, r, bu, bv, e, k, bw, bx, ae, by, bz int32
	var bA, bB, bC, bD, bE, bF, af, bG, ag, ah, ai, bH, bI, aj, bJ, ak int32
	var al, E, F, bK, f, bL, am, G, an, ao, ap, H, bM, bN, aq, bO int32
	var bP, ar, bQ, bR, bS, bT, as, I, bU, bV, bW, at, bX, d, bY, au int32
	var bZ, b0, l, av, J, aw, ax, ay, s, az, aA, K, aB, b1, b2, b3 int32
	var aC, L, aD, N, O, aE, aF, aG, b4, P, n, Q, aH, t, aI, aJ int32
	var R, aK, b5, b6, aL, u, v, aM, g, b7, aN, aO, b8, S, aP, aQ int32
	var aR, aS, b9, aT, aU, aV, aW, aX, w, aY, aZ, a0, a1, T, a2, a3 int32
	var U, a4, V, W, a5, ca, a6, a7, x, a8, cb, a9, ba, bb, bc, bd int32
	var y, be, bf, bg, bh, X, bi, bj, Y, bk, Z, aa, bl, cc, bm, h int32
	var i, j, cd, o int32
	var bn, z, ce, p, cf, bo, cg, ch, ab, ac, ci, cj, A, q, bp, ck int64
	var B, C, bq int64
	_ = bU
	D = l3
	ad = 0
	br = m.G0
	c = br - 48
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(D)
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bs
	m.StepsLeft = b - 1
	Fn5548(m, c+8, l0, c+40)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bn = *(*int64)(unsafe.Add(a, uint32(bt)+4048))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bn
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r == ad {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if uint32(bv) < 2 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	if e == 0 {
		goto c
	}
	k = e & -1048576
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if bw == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e-8)))
	ae = bx & -4
l:
	by = *(*int32)(unsafe.Add(a, uint32(ae)))
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(by)+8))))
	if bz != 0 {
		goto m
	}
	af = k - -64
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af+int32(uint32(e)>>6)&16380-256)))))
	ag = int32(uint32(e) >> 3)
	if int32(uint32(bG)>>(uint(ag)%32))&1 != 0 {
		goto c
	}
	ah = 1
	ai = ag&131071 + ah
	bH = 0
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af+int32(uint32(ai)>>3)&32764-256)))))
	if int32(uint32(bI)>>(uint(ai)%32))&ah == bH {
		goto c
	}
	aj = 7
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(bJ<<2)+uint32(_consts[9])))
	if uint32(aj) <= uint32(ak) {
		goto n
	}
	al = ak
o:
	E = e | al
	F = 0
	bK = m.G0
	f = bK - 16
	m.G0 = f
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(F)
	bL = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bL+172)))
	if am != 0 {
		goto p
	}
	ap = F
q:
	H = E & -1048576
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	if bM == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(E&-8-8)))
	aq = bN & -4
s:
	bO = *(*int32)(unsafe.Add(a, uint32(aq)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	if bP != 1 {
		goto t
	}
	as = ap
u:
	if as == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if I == 0 {
		goto h
	}
	bU = 8
	bV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)+8))))
	bW = bV - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(I)+8)), uint32(bW))
h:
	m.G0 = f + 16
c:
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	o = bX
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return o
g:
	m.StepsLeft = b - 1
	d = Fn3396(m, l1, 41)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto v
	}
w:
	o = 0
	goto d
k:
	ae = k + 32
	goto l
m:
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(bA)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD<<2)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	Fn3508(m, bC, e, bE)
	a = m.M
	b = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	o = bF
	goto d
n:
	al = aj
	goto o
p:
	G = *(*int32)(unsafe.Add(a, uint32(am)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	if G != 0 {
		goto x
	}
y:
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(ao)
	ap = ao
	goto q
x:
	an = 0
	m.StepsLeft = b - 1
	Fn1154(m, G, 8495374, an, f+8, 31, an)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	at = 0
	m.StepsLeft = b - 1
	Fn10874(m, at, at)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aq = H + 32
	goto s
t:
	ar = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(ar)+3444))
	if bQ == 0 {
		goto z
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ar)+3440))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.StepsLeft = b - 1
	Fn3524(m, bS, E)
	a = m.M
	b = m.StepsLeft
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	as = bT
	goto u
v:
	bY = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(bY))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = z
	*(*uint16)(unsafe.Add(a, uint32(d)+29)) = uint16(au)
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(D)
	base.MemoryFill(m, d+32, au, int32(68))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(D)
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ce = *(*int64)(unsafe.Add(a, uint32(b0)+4048))
	if ce != bn {
		goto A
	}
B:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(l) < 2 {
		goto b
	}
	av = l0 + 16
	p = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if J != 0 {
		goto C
	}
	x = l
	bq = p
D:
	a8 = 1
	m.StepsLeft = b - 1
	cb = Fn2285(m, av, a8<<(uint(32-base.I32_wrap_i64(bq)&255)%32), a8)
	a = m.M
	b = m.StepsLeft
	if cb == 2 {
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	ba = 32 - a9
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bc = int32(uint32(x) >> (uint(a9) % 32))
	bd = 2
	y = bb + bc<<(uint(bd)%32)
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(be) < uint32(bd) {
		goto E
	}
	bg = -1
	bh = y
	X = 1
	bi = bc
	bj = be
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj | Y
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = int32(int64(bg<<(uint(ba)%32))^int64(bg)) & (X + bi)
	aa = bk + Z<<2
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(Y) < uint32(bl) {
		bh = aa
		X = X + Y
		bi = Z
		bj = bl
		goto F
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	bm = 2
	h = aa
	i = bk + int32(1)<<(uint(32-cc)%32)<<(uint(bm)%32) + Z<<(uint(bm)%32)
	j = x
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cd + 1
	o = d
	goto d
A:
	m.StepsLeft = b - 1
	Fn5548(m, c+8, l0, c)
	a = m.M
	b = m.StepsLeft
	goto B
b:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto w
C:
	aw = base.I32_wrap_i64(p) & 255
	ax = int32(uint32(l) >> (uint(aw) % 32))
	ay = 2
	s = J + ax<<(uint(ay)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	az = 32 - aw
	aA = s + int32(1)<<(uint(az)%32)<<(uint(ay)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aA
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if K == 0 {
		goto G
	}
	if K&-2 != l {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	bo = *(*int64)(unsafe.Add(a, uint32(c)))
	if b1 != base.I32_wrap_i64(bo) {
		goto e
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+28)))
	if b2 != base.I32_wrap_i64(int64(uint64(bo)>>32))&255 {
		goto e
	}
	cg = *(*int64)(unsafe.Add(a, uint32(c)+40))
	B = cg
	C = p
i:
	u = base.I32_wrap_i64(B)
	if u != 0 {
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(a7) <= 1 {
		goto b
	}
	x = a7
	bq = C
	goto D
G:
	cf = *(*int64)(unsafe.Add(a, uint32(c)+40))
	B = cf
	C = p
	goto i
e:
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(b3)
	aC = -1
	ch = *(*int64)(unsafe.Add(a, uint32(c)+32))
	L = 1
	aD = s
	N = K
	O = J
	aE = ax
	aF = ad
	ab = ch
	ac = p
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = c + 32
	if aF != 0 {
		P = aG
		n = O
		A = ab
		q = ac
		Q = 1
		goto j
	}
	if N == 1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = N | 1
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = c + 40
	n = b4
	A = ab
	q = cj
	Q = 0
j:
	aH = (L + aE) & int32(int64(aC<<(uint(az)%32))^int64(aC))
	t = n + aH<<2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	if n != 0 {
		goto K
	}
	aI = 0
L:
	aJ = t + aI<<2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aJ
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if R != 0 {
		goto M
	}
	aL = P
N:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = A
	ck = *(*int64)(unsafe.Add(a, uint32(aL)))
	B = ck
	C = q
	goto i
J:
	ci = *(*int64)(unsafe.Add(a, uint32(c)+40))
	P = aG
	n = O
	A = ci
	q = ac
	Q = 1
	goto j
K:
	aI = int32(1) << (uint(32-base.I32_wrap_i64(q)&255) % 32)
	goto L
f:
	L = L + 1
	aD = t
	N = R
	O = n
	aE = aH
	aF = Q
	ab = A
	ac = q
	goto I
M:
	if R&-2 != l {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	bp = *(*int64)(unsafe.Add(a, uint32(c)))
	if b5 != base.I32_wrap_i64(bp) {
		goto f
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+28)))
	if b6 != base.I32_wrap_i64(int64(uint64(bp)>>32))&255 {
		goto f
	}
	aL = c + 40
	goto N
H:
	v = base.I32_wrap_i64(int64(uint64(B) >> 32))
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 2 <= uint32(aM) {
		o = d
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(g) <= 1 {
		goto b
	}
	if aM == 1 {
		goto O
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	S = 32 - base.I32_wrap_i64(C)&255
	if uint32(aO+b8) < uint32(int32(uint32(int32(3)<<(uint(S)%32))>>2)) {
		h = v
		i = u
		j = g
		goto a
	}
	aP = 2
	aQ = int32(1) << (uint(S) % 32)
	if uint32(aO) < uint32(int32(uint32(aQ)>>(uint(aP)%32))) {
		goto P
	}
	aR = aQ
Q:
	aS = 1
	m.StepsLeft = b - 1
	b9 = Fn2285(m, av, aR, aS)
	a = m.M
	b = m.StepsLeft
	switch b9 - aS {
	case 0:
		goto R
	case 1:
		goto b
	default:
		h = v
		i = u
		j = g
		goto a
	}
O:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b7 - aN
	h = v
	i = u
	j = g | aN
	goto a
R:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	aU = 32 - aT
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aW = int32(uint32(g) >> (uint(aT) % 32))
	aX = 2
	w = aV + aW<<(uint(aX)%32)
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aY) < uint32(aX) {
		goto S
	}
	a0 = -1
	a1 = w
	T = 1
	a2 = aW
	a3 = aY
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 | U
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	V = int32(int64(a0<<(uint(aU)%32))^int64(a0)) & (T + a2)
	W = a4 + V<<2
	a5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(U) < uint32(a5) {
		a1 = W
		T = T + U
		a2 = V
		a3 = a5
		goto T
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	a6 = 2
	h = W
	i = a4 + int32(1)<<(uint(32-ca)%32)<<(uint(a6)%32) + V<<(uint(a6)%32)
	j = g
	goto a
P:
	aR = aP << (uint(S) % 32)
	goto Q
S:
	if aV != 0 {
		goto U
	}
	aZ = 0
V:
	h = w
	i = w + aZ<<2
	j = g
	goto a
U:
	aZ = int32(1) << (uint(aU) % 32)
	goto V
E:
	if bb != 0 {
		goto W
	}
	bf = 0
X:
	h = y
	i = y + bf<<2
	j = x
	goto a
W:
	bf = int32(1) << (uint(ba) % 32)
	goto X
}
func Fn5976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c5, c, k, a3, f, y, c6, ac, a4, c7, a5, a6, c8, ad, c9, z int32
	var a7, ae, a8, a9, da, db, ba, dc, dd, de, df, o, dg, af, bb, bc int32
	var dh, bd, di, ag, be, bf, dj, dk, bg, bh, dl, I, ah, bi, dm, ai int32
	var dn, v, do, g, A, dp, aj, bj, dq, bk, bl, dr, ak, ds, B, bm int32
	var al, bn, bo, dt, du, bp, dv, dw, dx, dy, p, dz, am, bq, br, dA int32
	var bs, dB, an, bt, bu, dC, dD, bv, bw, dE, J, ao, bx, dF, ap, dG int32
	var w, dH, C, by, dI, dJ, aq, x, dK, bz, bA, dL, bB, bC, dM, bD int32
	var bE, bF, K, bG, ar, dN, dO, dP, dQ, dR, dS, dT, dU, L, as, at int32
	var dV, bH, dW, bI, au, D, bJ, dX, bK, bL, N, O, P, Q, R, E int32
	var S, bM, bN, bO, bP, F, dY, av, G, dZ, aw, bQ, d0, bR, bS, d1 int32
	var d2, d3, e, r, T, d4, bT, d5, ax, ay, bU, bV, d6, d7, az, d8 int32
	var d9, h, ea, i, bW, bX, eb, bY, ec, bZ, aA, aB, b0, aC, b1, b2 int32
	var ed, ee, b3, b4, b5, b6, b7, aD, b8, b9, U, ca, cb, V, aE, cc int32
	var cd, aF, ce, cf, cg, aG, ch, aH, aI, aJ, ef, ci, cj, ck, cl, cm int32
	var eg, cn, co, eh, ei, cp, ej, cq, ek, cr, el, em, en, eo, ep, aK int32
	var cs, eq, er, es, aL, et, eu, d, s, ct, cu, ev, t, W, aM, cv int32
	var X, H, cw, aN, aO, cx, cy, cz, aP, aQ, cA, cB, Y, ew, cC, aR int32
	var ex, cD, cE, cF, ey, ez, eA, cG, eB, cH, eC, eD, eE, eF, eG, aS int32
	var cI, eH, eI, eJ, aT, eK, eL, eM, eN, eO, eP, l, eQ, eR, eS, eT int32
	var cJ, cK, eU, cL, cM, aU, n, eV, eW, aV, eX, eY, eZ, cN, cO, e0 int32
	var aW, e1, e2, e3, cP, Z, e4, cQ, aX, cR, aY, cS, aZ, cT, e5, cU int32
	var cV, cW, cX, j, e6, q, e7, e8, e9, fa, fb, fc, fd, cY, fe, ff int32
	var fg, fh, fi, a0, fj, fk, cZ, a1, fl, fm, aa, c0, c1, fn, fo, fp int32
	var a2, c2, fq, fr, c3, u, c4, fs, ab, ft int32
	var fu, fv int64
	_, _, _, _, _, _, _, _, _ = et, eK, eQ, eR, eS, e4, fe, fj, fr
	c5 = m.G0
	c = c5 - 32
	m.G0 = c
	if uint32(l2) <= 12 {
		goto C
	}
	if l3 != 0 {
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+1308)))
	if dJ != 1 {
		goto c
	}
	aq = (l2<<1 + 7) & -8
	if 1024 < uint32(aq) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	bA = bz + aq
	if uint32(dK) < uint32(bA) {
		goto D
	}
	bD = bA
	bE = bz
E:
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	N = bE
	O = 0
	P = 1
h:
	Q = P
	R = l2
	E = N
	S = O
i:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(c))) = 25380908
	bN = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bM
	bO = 0
	if S == bO {
		goto F
	}
	aa = bO
	c0 = bN
	c1 = bM
G:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25380908
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	fn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	switch fn - 2 {
	case 0:
		goto H
	case 1:
		goto I
	default:
		u = aa
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return u
J:
	c4 = 0
	fs = m.G0
	ab = fs - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(ab))) = c4
	m.StepsLeft = b - 1
	ft = Fn10873(m, 8584077, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = ft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1312)))
	if uint32(l2) <= 4 {
		goto K
	}
	if uint32(l3) < uint32(a3) {
		goto L
	}
	m.StepsLeft = b - 1
	dG = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	w = dG
j:
	if w == 0 {
		goto M
	}
	dH = 208
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w))), uint32(dH))
	C = w
N:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l2
	by = l2 << 1
	if by == 0 {
		u = C
		goto b
	}
	base.MemoryCopy(m, C+8, l1, by)
	u = C
	goto b
K:
	if uint32(l3) < uint32(a3) {
		goto O
	}
	m.StepsLeft = b - 1
	dn = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	v = dn
k:
	if v == 0 {
		goto P
	}
	do = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(do))
	C = v
	goto N
O:
	f = k + 1448
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	a4 = ac + 24
	if uint32(a4) <= uint32(c6) {
		goto Q
	}
	ad = 2
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	a7 = Fn3680(m, z)
	a = m.M
	b = m.StepsLeft
	if a7 == 99 {
		goto R
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if dc != 0 {
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, dd+832, a7)
	a = m.M
	b = m.StepsLeft
	de = *(*int32)(unsafe.Add(a, _consts[16]))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c9+de))))
	if df != 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	bb = af + 8
	bc = af + 24
	if uint32(bc) <= uint32(dg) {
		goto S
	}
	m.StepsLeft = b - 1
	di = Fn3680(m, o)
	a = m.M
	b = m.StepsLeft
	if di != 99 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	be = ag + 8
	bf = ag + 24
	dj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(dj) < uint32(bf) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad | f
	dk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bg = dk + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bg
	if bg != 200 {
		I = be
		goto e
	}
	bh = be
T:
	ah = o
	bi = bh
U:
	dm = *(*int32)(unsafe.Add(a, uint32(ah)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(ah)+156)) = f
	ai = bi
p:
	v = ai
	goto k
Q:
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	*(*int32)(unsafe.Add(a, uint32(ac))) = f | 2
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+1464))
	a5 = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+1464)) = a5
	a6 = ac + 8
	if a5 != 200 {
		v = a6
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+156))
	*(*int32)(unsafe.Add(a, uint32(k)+1456)) = c8
	*(*int32)(unsafe.Add(a, uint32(y)+156)) = f
	v = a6
	goto k
e:
	ai = I
	goto p
R:
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	a8 = ae + 8
	a9 = ae + 24
	da = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(da) < uint32(a9) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad | f
	db = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ba = db + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ba
	if ba != 200 {
		I = a8
		goto e
	}
	ah = z
	bi = a8
	goto U
V:
	ai = 0
	goto p
d:
	m.StepsLeft = b - 1
	dl = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	I = dl
	goto e
S:
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	*(*int32)(unsafe.Add(a, uint32(af))) = ad | f
	dh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bd = dh + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bd
	if bd == 200 {
		bh = bb
		goto T
	}
	I = bb
	goto e
P:
	u = 0
	goto b
L:
	g = k + 1448
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	bj = aj + 40
	if uint32(bj) <= uint32(dp) {
		goto W
	}
	ak = 2
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	bm = Fn3680(m, B)
	a = m.M
	b = m.StepsLeft
	if bm == 99 {
		goto X
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if dv != 0 {
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, dw+832, bm)
	a = m.M
	b = m.StepsLeft
	dx = *(*int32)(unsafe.Add(a, _consts[16]))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ds+dx))))
	if dy != 1 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	bq = am + 8
	br = am + 40
	if uint32(br) <= uint32(dz) {
		goto Y
	}
	m.StepsLeft = b - 1
	dB = Fn3680(m, p)
	a = m.M
	b = m.StepsLeft
	if dB != 99 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	bt = an + 8
	bu = an + 40
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(dC) < uint32(bu) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	*(*int32)(unsafe.Add(a, uint32(an))) = ak | g
	dD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bv = dD + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bv
	if bv != 200 {
		J = bt
		goto g
	}
	bw = bt
Z:
	ao = p
	bx = bw
aa:
	dF = *(*int32)(unsafe.Add(a, uint32(ao)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(ao)+156)) = g
	ap = bx
q:
	w = ap
	goto j
W:
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	*(*int32)(unsafe.Add(a, uint32(aj))) = g | 2
	dq = *(*int32)(unsafe.Add(a, uint32(k)+1464))
	bk = dq + 1
	*(*int32)(unsafe.Add(a, uint32(k)+1464)) = bk
	bl = aj + 8
	if bk != 200 {
		w = bl
		goto j
	}
	dr = *(*int32)(unsafe.Add(a, uint32(A)+156))
	*(*int32)(unsafe.Add(a, uint32(k)+1456)) = dr
	*(*int32)(unsafe.Add(a, uint32(A)+156)) = g
	w = bl
	goto j
g:
	ap = J
	goto q
X:
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	bn = al + 8
	bo = al + 40
	dt = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(dt) < uint32(bo) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	*(*int32)(unsafe.Add(a, uint32(al))) = ak | g
	du = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bp = du + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bp
	if bp != 200 {
		J = bn
		goto g
	}
	ao = B
	bx = bn
	goto aa
ab:
	ap = 0
	goto q
f:
	m.StepsLeft = b - 1
	dE = Fn3396(m, l0, 43)
	a = m.M
	b = m.StepsLeft
	J = dE
	goto g
Y:
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	*(*int32)(unsafe.Add(a, uint32(am))) = ak | g
	dA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bs = dA + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bs
	if bs == 200 {
		bw = bq
		goto Z
	}
	J = bq
	goto g
M:
	u = 0
	goto b
c:
	if uint32(l2) <= 256 {
		goto ac
	}
	if 2147483643 <= uint32(l2) {
		goto ad
	}
	bI = 1
	au = l2 << (uint(bI) % 32)
	m.StepsLeft = b - 1
	D = Fn1061(m, au+10)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
	dX = 1
	bK = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(D))), uint32(dX))
	bL = D + 8
	*(*uint16)(unsafe.Add(a, uint32(bL+au))) = uint16(bK)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = au + 2
	N = bL
	O = bK
	P = 3
	goto h
D:
	m.StepsLeft = b - 1
	dL = Fn3680(m, x)
	a = m.M
	b = m.StepsLeft
	if dL != 99 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	bC = bB + aq
	dM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(dM) < uint32(bC) {
		goto c
	}
	bD = bC
	bE = bB
	goto E
ac:
	bF = 0
	K = l2 << 1
	m.StepsLeft = b - 1
	bG = Fn1061(m, K)
	a = m.M
	b = m.StepsLeft
	if bG != 0 {
		N = bG
		O = bF
		P = 2
		goto h
	}
	ar = 0
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO+172)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+112))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+968))
	if dR != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3511(m, dN+832)
	a = m.M
	b = m.StepsLeft
	switch ar {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if as == 0 {
		goto aj
	}
	N = as
	O = bF
	P = 2
	goto h
r:
	goto ai
l:
	as = 0
	goto r
m:
	if L != 0 {
		as = L
		goto r
	}
	if l0 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto l
af:
	m.StepsLeft = b - 1
	dU = Fn1061(m, K)
	a = m.M
	b = m.StepsLeft
	L = dU
	goto m
ah:
	m.StepsLeft = b - 1
	dT = Fn1064(m, ar, K)
	a = m.M
	b = m.StepsLeft
	L = dT
	goto m
ag:
	m.StepsLeft = b - 1
	dS = Fn1063(m, K, 1)
	a = m.M
	b = m.StepsLeft
	L = dS
	goto m
aj:
	Q = 0
	R = ar
	E = 2
	S = 1
	goto i
ad:
	at = 1
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dV + at
	bH = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, bH, at)
	a = m.M
	b = m.StepsLeft
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dW - 1
	Q = 0
	R = bH
	E = 2
	S = at
	goto i
ae:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bJ = 0
	Q = bJ
	R = bJ
	E = 2
	S = bI
	goto i
F:
	bP = l2 << 1
	if bP != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 12
	F = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1312)))
	if uint32(l3) < uint32(dY) {
		goto am
	}
	m.StepsLeft = b - 1
	d3 = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	e = d3
n:
	if e != 0 {
		goto an
	}
ao:
	if e == 0 {
		goto ap
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if d7 != 0 {
		goto aq
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eQ = 48
	eR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	eS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l)+48)), base.Ui32(eP<<1)))
	eT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if uint32(eT) < uint32(cJ) {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	eU = *(*int32)(unsafe.Add(a, uint32(cK)+968))
	if eU != 0 {
		goto a
	}
	cL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+48))))
	cM = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if cM == -1 {
		goto ar
	}
	aU = cM
as:
	if uint32(cL) < uint32(aU) {
		goto a
	}
	n = cK + 832
	eV = 5
	eW = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(eW+172)))
	eX = *(*int32)(unsafe.Add(a, uint32(aV)+112))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+968))
	if eY != 0 {
		goto a
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	cN = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+2349)) = uint16(cN)
	cO = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2348)) = uint8(cO)
	*(*uint8)(unsafe.Add(a, uint32(n)+2351)) = uint8(cN)
	*(*int64)(unsafe.Add(a, uint32(n)+2340)) = base.I64_extend_i32_u(cL) | base.I64_extend_i32_u(aU)<<32
	if eZ == cO {
		goto at
	}
	fg = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+2316)) = uint8(fg)
	fh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+3196))))
	if fh != 99 {
		goto a
	}
au:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+3196)), uint32(eV))
	fi = *(*int32)(unsafe.Add(a, uint32(n)))
	a0 = *(*int32)(unsafe.Add(a, uint32(fi)+68))
	fj = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(a0)+1260)), base.Ui32(int32(2))))
	fk = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a0)+1276)), uint32(fk))
	m.StepsLeft = b - 1
	Fn7353(m, a0)
	a = m.M
	b = m.StepsLeft
a:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(cZ)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	a1 = e
s:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = a1
	c0 = fm
	c1 = fl
	goto G
ak:
	base.MemoryCopy(m, E, l1, bP)
	goto al
am:
	av = F + 1448
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	bQ = aw + 24
	if !(uint32(bQ) <= uint32(dZ)) {
		m.StepsLeft = b - 1
		d2 = Fn3395(m, l0, 2, 44, 16, av)
		a = m.M
		b = m.StepsLeft
		e = d2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bQ
	*(*int32)(unsafe.Add(a, uint32(aw))) = av | 2
	d0 = *(*int32)(unsafe.Add(a, uint32(F)+1464))
	bR = d0 + 1
	*(*int32)(unsafe.Add(a, uint32(F)+1464)) = bR
	bS = aw + 8
	if bR != 200 {
		e = bS
		goto n
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(G)+156))
	*(*int32)(unsafe.Add(a, uint32(F)+1456)) = d1
	*(*int32)(unsafe.Add(a, uint32(G)+156)) = av
	e = bS
	goto n
t:
	m.StepsLeft = b - 1
	Fn6691(m, 8467171)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
an:
	r = *(*int32)(unsafe.Add(a, uint32(c+24)))
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	d4 = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if d4|base.B2i32(bT != 1) == 0 {
		goto av
	}
	if bT == 3 {
		goto aw
	}
	bU = 16
ax:
	bV = bU
ay:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(bV))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	d6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d6
	goto ao
av:
	if T < 0 {
		goto t
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ax = T << 1
	m.StepsLeft = b - 1
	ay = Fn1061(m, ax)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto t
	}
	if ax != 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	bV = 16
	goto ay
az:
	base.MemoryCopy(m, ay, d5, ax)
	goto aA
aw:
	bU = 4112
	goto ax
ap:
	a1 = 0
	goto s
aq:
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	switch d8 - 2 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
		goto a
	}
u:
	eM = 1040
	eN = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(eM))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	a1 = eN
	goto s
aC:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	s = d + 868
	ct = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+872))
	ev = *(*int32)(unsafe.Add(a, uint32(d)+876))
	if cu == ev {
		goto aD
	}
	cC = cu
aE:
	aR = cC + 1
	*(*int32)(unsafe.Add(a, uint32(d)+872)) = aR
	if aR == 0 {
		goto J
	}
	ex = *(*int32)(unsafe.Add(a, uint32(s)))
	cD = ex + aR<<3
	cE = 8
	cF = ct - cE
	*(*int32)(unsafe.Add(a, uint32(cD-4))) = cF
	*(*int32)(unsafe.Add(a, uint32(cD-cE))) = e
	ey = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cF)))))
	if 1 < uint32(ey) {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ct-4)))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cG = ez + eA + 8
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cG
	eB = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if uint32(cG) <= uint32(eB<<3) {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+144))
	eC = *(*int32)(unsafe.Add(a, uint32(cH)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+968))
	if eD == 3 {
		goto v
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if eE != 99 {
		goto v
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = eG - 1
	cI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(cI) <= uint32(aS) {
		goto aF
	}
	eH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(eH+aS<<2)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(d))) = eI - -1048576
	eJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	aT = *(*int32)(unsafe.Add(a, uint32(eJ)+68))
	eK = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aT)+1260)), base.Ui32(int32(1))))
	eL = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aT)+1276)), uint32(eL))
	m.StepsLeft = b - 1
	Fn7353(m, aT)
	a = m.M
	b = m.StepsLeft
v:
	goto a
aB:
	d9 = *(*int32)(unsafe.Add(a, uint32(az)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ea = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ea
	i = h + 40
	bW = c + 28
	bX = 0
	eb = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aA = 32 - bZ
	aB = int32(1) << (uint(aA) % 32)
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b0 != 0 {
		goto aG
	}
	aC = bX
aH:
	if uint32(int32(uint32(aC*3)>>2)) <= uint32(bY+ec) {
		goto aI
	}
	b5 = bZ
	b6 = aA
	b7 = aB
	aD = b0
aJ:
	b8 = -2
	b9 = eb * -480352335
	if uint32(b9) <= 1 {
		goto aK
	}
	U = b9 & b8
aL:
	ca = int32(uint32(U) >> (uint(b5) % 32))
	cb = 2
	V = aD + ca<<(uint(cb)%32)
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(aE) < uint32(cb) {
		goto aM
	}
	cd = -1
	aF = 1
	ce = V
	cf = ca
	cg = aE
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg | aG
	ch = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aH = (aF + cf) & int32(int64(cd<<(uint(b6)%32))^int64(cd))
	aI = ch + aH<<2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(aG) < uint32(aJ) {
		aF = aF + aG
		ce = aI
		cf = aH
		cg = aJ
		goto aN
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ci = 2
	cj = aI
	ck = aJ
	cl = ch + int32(1)<<(uint(32-ef)%32)<<(uint(ci)%32) + aH<<(uint(ci)%32)
aO:
	cm = 1
	if ck == cm {
		goto aP
	}
	co = U
aQ:
	*(*int32)(unsafe.Add(a, uint32(cj))) = co
	eh = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ei + 1
	cp = cm
aR:
	if cp == 0 {
		goto u
	}
	ej = *(*int32)(unsafe.Add(a, uint32(h)+64))
	cq = ej + d9<<1
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = cq
	ek = *(*int32)(unsafe.Add(a, uint32(h)+148))
	if uint32(cq) <= uint32(ek<<3) {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(h)+144))
	el = *(*int32)(unsafe.Add(a, uint32(cr)))
	em = *(*int32)(unsafe.Add(a, uint32(el)+968))
	if em == 3 {
		goto w
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)+204))
	if en != 99 {
		goto w
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aK = ep - 1
	cs = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(cs) <= uint32(aK) {
		goto aS
	}
	eq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	er = *(*int32)(unsafe.Add(a, uint32(eq+aK<<2)))
	*(*int32)(unsafe.Add(a, uint32(h)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(h))) = er - -1048576
	es = *(*int32)(unsafe.Add(a, uint32(cr)))
	aL = *(*int32)(unsafe.Add(a, uint32(es)+68))
	et = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aL)+1260)), base.Ui32(int32(1))))
	eu = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aL)+1276)), uint32(eu))
	m.StepsLeft = b - 1
	Fn7353(m, aL)
	a = m.M
	b = m.StepsLeft
w:
	goto a
aG:
	aC = aB
	goto aH
aI:
	b1 = 2
	if uint32(bY) < uint32(int32(uint32(aC)>>(uint(b1)%32))) {
		goto aT
	}
	b2 = aB
aU:
	m.StepsLeft = b - 1
	ed = Fn1135(m, i, b2)
	a = m.M
	b = m.StepsLeft
	if ed == 2 {
		cp = bX
		goto aR
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	b4 = 32 - b3
	b5 = b3
	b6 = b4
	b7 = int32(1) << (uint(b4) % 32)
	aD = ee
	goto aJ
aT:
	b2 = b1 << (uint(aA) % 32)
	goto aU
aK:
	U = b8
	goto aL
aM:
	if aD != 0 {
		goto aV
	}
	cc = 0
aW:
	cj = V
	ck = aE
	cl = V + cc<<2
	goto aO
aV:
	cc = b7
	goto aW
aP:
	eg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cn = 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = eg - cn
	co = U | cn
	goto aQ
aS:
	m.StepsLeft = b - 1
	Fn10874(m, aK, cs)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == d+880 {
		X = 16
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if W == 0 {
		X = 1
		goto x
	}
	if 134217727 < uint32(W) {
		goto aX
	}
	aM = 1
	cv = W << 4
	X = W<<(uint(aM)%32) | base.B2i32(7 < uint32(aM<<(uint(0-base.I32_clz(cv-aM))%32)-cv))
x:
	m.StepsLeft = b - 1
	H = Fn1061(m, X<<3)
	a = m.M
	b = m.StepsLeft
	if d+880 == t {
		goto aY
	}
	if H == 0 {
		goto aZ
	}
	cz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cz != 0 {
		goto a0
	}
a1:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	Y = 1
o:
	if Y == 0 {
		goto u
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+872))
	cC = ew
	goto aE
aX:
	Y = 0
	goto o
aY:
	if H == 0 {
		goto a2
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cw == 0 {
		goto y
	}
	aN = H
	aO = t
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(aN))) = fu
	cx = 8
	cy = aO + cx
	if uint32(cy) < uint32(t+cw<<3) {
		aN = aN + cx
		aO = cy
		goto a3
	}
	goto y
a2:
	Y = 0
	goto o
aZ:
	Y = 0
	goto o
a0:
	aP = H
	aQ = t
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = fv
	cA = 8
	cB = aQ + cA
	if uint32(cB) < uint32(t+cz<<3) {
		aP = aP + cA
		aQ = cB
		goto a4
	}
	goto a1
aF:
	m.StepsLeft = b - 1
	Fn10874(m, aS, cI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	aU = cJ
	goto as
at:
	e0 = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = *(*int32)(unsafe.Add(a, uint32(e0)+68))
	if aW != aV {
		goto z
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aV)+112))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+968))
	if e2&-2 == 2 {
		goto z
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aW)+112))
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(e3)+3668)) = uint8(cP)
	Z = *(*int32)(unsafe.Add(a, uint32(aW)+112))
	e4 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(Z)+4020)), base.Ui32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)+944))
	if cQ == 0 {
		goto A
	}
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+940))
	cR = cQ << 2
	aY = cR - 4
	cS = 28
	if aY&cS != cS {
		goto a5
	}
	cX = aX
a6:
	if uint32(aY) < 28 {
		goto A
	}
	j = cX
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(j)))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(e6)+2316)) = uint8(q)
	e7 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*uint8)(unsafe.Add(a, uint32(e7)+2316)) = uint8(q)
	e8 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*uint8)(unsafe.Add(a, uint32(e8)+2316)) = uint8(q)
	e9 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*uint8)(unsafe.Add(a, uint32(e9)+2316)) = uint8(q)
	fa = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*uint8)(unsafe.Add(a, uint32(fa)+2316)) = uint8(q)
	fb = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*uint8)(unsafe.Add(a, uint32(fb)+2316)) = uint8(q)
	fc = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*uint8)(unsafe.Add(a, uint32(fc)+2316)) = uint8(q)
	fd = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*uint8)(unsafe.Add(a, uint32(fd)+2316)) = uint8(q)
	cY = j + 32
	if cY != aX+cR {
		j = cY
		goto a7
	}
A:
	fe = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Z)+4020)), base.Ui32(int32(1))))
	ff = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+3196))))
	if ff == 99 {
		goto au
	}
	goto a
z:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	aZ = aX
	cT = 0 - (int32(uint32(aY)>>2)+1)&7
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(e5)+2316)) = uint8(cU)
	cV = aZ + 4
	cW = cT + cU
	if cW != 0 {
		aZ = cV
		cT = cW
		goto a8
	}
	cX = cV
	goto a6
B:
	m.StepsLeft = b - 1
	Fn1062(m, c3)
	a = m.M
	b = m.StepsLeft
	u = aa
	goto b
I:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a2 = fp - 8
	c2 = 1
	fq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(a2))), base.Ui32(c2)))
	if fq != c2 {
		u = aa
		goto b
	}
	fr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)))))
	c3 = a2
	goto B
H:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c3 = fo
	goto B
}
func Fn6142(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var eH, f, eI, e, eJ, bb, l, eK, eL, bc, eM, eN, eO, eP, g, bd int32
	var x, eQ, eR, be, eS, eT, eU, eV, eW, eX, eY, eZ, e0, r, bf, bg int32
	var bh, a5, e1, bi, e2, d, b, e3, e4, s, bj, bk, e5, e6, bl, e7 int32
	var bm, bn, bo, bp, e8, y, e9, fa, fb, fc, fd, bq, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, br, z, bs, A, B, fn, fo, bt, bu, bv, fp int32
	var fq, fr, bw, fs, ft, fu, fv, fw, fx, fy, fz, fA, bx, C, by, D int32
	var E, fB, fC, bz, bA, bB, F, fD, fE, fF, fG, fH, bC, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, fQ, bD, G, bE, H, I, fR, fS, bF, bG, bH int32
	var fT, fU, fV, bI, fW, fX, fY, fZ, f0, f1, f2, f3, f4, bJ, J, bK int32
	var K, L, f5, f6, bL, bM, bN, N, f7, f8, f9, ga, gb, bO, gc, gd int32
	var ge, gf, gg, gh, gi, gj, gk, bP, O, bQ, P, Q, gl, gm, bR, bS int32
	var bT, gn, gp, gq, bU, gr, gs, gt, gu, gv, gw, gx, gy, gz, bV, R int32
	var bW, S, T, gA, gB, bX, bY, bZ, U, gC, gD, gE, gF, gG, b0, gH int32
	var gI, gJ, gK, gL, gM, gN, gO, gP, b1, V, b2, W, X, gQ, gR, b3 int32
	var b4, b5, gS, gT, gU, b6, gV, gW, gX, gY, gZ, g0, g1, g2, g3, b7 int32
	var Y, b8, Z, aa, g4, g5, b9, ca, cb, ab, g6, g7, g8, g9, ha, cc int32
	var hb, hc, hd, he, hf, hg, hh, hi, hj, cd, ac, ce, ad, ae, hk, hl int32
	var cf, cg, ch, hm, hn, ho, ci, hp, hq, hr, hs, ht, hu, hv, hw, hx int32
	var cj, af, ck, ag, ah, hy, hz, cl, cm, cn, ai, hA, hB, n, hC, hD int32
	var co, hE, hF, hG, hH, h, cp, hI, hJ, cq, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, t, cr, cs, ct, a6, hT, cu, hU, cv, aj, cw, ak, al int32
	var cx, cy, cz, o, hV, hW, cA, hX, hY, hZ, h0, i, cB, h1, h2, cC int32
	var h3, h4, h5, h6, h7, h8, h9, ia, ib, u, cD, cE, cF, a7, ic, cG int32
	var id, cH, am, cI, an, ao, cJ, cK, cL, ap, ie, ig, p, ih, ii, cM int32
	var ij, ik, il, im, j, cN, in, io, cO, ip, iq, ir, is, it, iu, iv int32
	var iw, ix, v, cP, cQ, cR, a8, iy, cS, iz, cT, aq, cU, ar, as, cV int32
	var cW, cX, q, iA, iB, cY, iC, iD, iE, iF, k, cZ, iG, iH, c0, iI int32
	var iJ, iK, iL, iM, iN, iO, iP, iQ, w, c1, c2, c3, a9, iR, c4, iS int32
	var c5, at, c6, au, av, c7, c8, c9, aw, iT, iU, iV, iW, iX, da, iY int32
	var iZ, i0, i1, i2, i3, i4, i5, i6, db, ax, dc, ay, az, i7, i8, dd int32
	var de, df, i9, ja, jb, dg, jc, jd, je, jf, jg, jh, ji, jj, jk, dh int32
	var aA, di, aB, aC, jl, jm, dj, dk, dl, aD, jn, jo, jp, jq, jr, dm int32
	var js, jt, ju, jv, jw, jx, jy, jz, jA, dn, aE, do, aF, aG, dp, dq int32
	var dr, jB, jC, jD, ds, jE, jF, jG, jH, jI, jJ, jK, jL, jM, dt, aH int32
	var du, aI, aJ, dv, dw, dx, aK, jN, jO, jP, jQ, jR, dy, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, dz, aL, dA, aM, aN, dB, dC, dD, j1, j2 int32
	var j3, dE, j4, j5, j6, j7, j8, j9, ka, kb, kc, dF, aO, dG, aP, aQ int32
	var dH, dI, dJ, aR, kd, ke, kf, kg, kh, dK, ki, kj, kk, kl, km, kn int32
	var ko, kp, kq, dL, aS, dM, aT, aU, kr, ks, dN, dO, dP, kt, ku, kv int32
	var dQ, kw, kx, ky, kz, kA, kB, kC, kD, kE, dR, aV, dS, aW, aX, kF int32
	var kG, dT, dU, dV, aY, kH, kI, kJ, kK, kL, dW, kM, kN, kO, kP, kQ int32
	var kR, kS, kT, kU, dX, aZ, dY, a0, a1, kV, kW, dZ, d0, d1, kX, kY int32
	var kZ, d2, k0, k1, k2, k3, k4, k5, k6, k7, k8, d3, a2, d4, a3, a4 int32
	var k9, la, d5, d6, d7, lb, ba, lc, ld int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en int64
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, le, lf, eA, lg int64
	var lh, eB, li, lj, eC, lk, ll, eD, eE, eF, eG, lm int64
	var ln, lo, lp, lq float32
	var lr, ls, lt, lu float64
	eH = m.G0
	f = eH - 16
	m.G0 = f
	eI = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(eI-8)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eJ
	bb = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if bb != 0 {
		d = bb
		goto B
	}
	l = 0
	eK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK-16))))
	if eL&8 != 0 {
		g = l
		goto c
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if d8&-4294967296 == -515396075520 {
		g = l
		goto c
	}
	bc = base.I32_wrap_i64(d8)
	if bc == 0 {
		g = l
		goto c
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(bc+40)))
	if base.B2i32(d9&8 == 0) == 0 {
		goto Q
	}
	if d9&16 == 0 {
		g = l
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if eM != 0 {
		g = l
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if eN != 0 {
		g = l
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if eO != 0 {
		g = 1
		goto c
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	g = base.B2i32(eP != 0)
c:
	bd = g
R:
	if bd != 0 {
		goto S
	}
	x = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(eQ-16))))
	if eR&8 == x {
		d = x
		goto B
	}
	be = *(*int32)(unsafe.Add(a, uint32(e+16)))
	eS = *(*int32)(unsafe.Add(a, uint32(be)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	if eU != 25489056 {
		d = x
		goto B
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if eV == 0 {
		d = x
		goto B
	}
	eW = *(*int32)(unsafe.Add(a, uint32(be+16)))
	eX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eW)+8))))
	eY = *(*int32)(unsafe.Add(a, uint32(e+32)))
	eZ = *(*int32)(unsafe.Add(a, uint32(e)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	r = *(*int32)(unsafe.Add(a, uint32(e0)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto T
	}
	bf = 25494368
	if uint32(r) < uint32(bf) {
		goto U
	}
	bg = bf
V:
	if uint32(r) < 25494080 {
		goto W
	}
	bh = bg
X:
	a5 = base.I32_div_s(r-bh, int32(24))
	if base.B2i32(14 < uint32(a5))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a5)%32))&1 == 0) != 0 {
		goto Y
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a5<<2)+uint32(_consts[12])))
	bi = e1
Z:
	e2 = base.I32_div_u_s(eX-eY, bi)
	d = e2
B:
	b = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	s = *(*int32)(unsafe.Add(a, uint32(e4)))
	if base.B2i32(uint32(s) < 25494080)|base.B2i32(25494368 <= uint32(s)) != 0 {
		goto aa
	}
	bj = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 603, bj, 1)
	a = m.M
	c = m.StepsLeft
	ba = bj
P:
	lc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ld = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(lc))) = ld
	m.G0 = f + 16
	m.StepsLeft = c
	return ba
a:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	if uint32(d) < 2 {
		goto b
	}
	bn = 25494368
	if uint32(s) < uint32(bn) {
		goto ab
	}
	bo = bn
ac:
	if uint32(s) < 25494080 {
		goto ad
	}
	bp = bo
ae:
	e8 = base.I32_div_s(s-bp, int32(24))
	switch e8 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto aj
	case 5:
		goto ak
	case 6:
		goto al
	case 7:
		goto am
	case 8:
		goto an
	case 9:
		goto ao
	case 10:
		goto ap
	case 11:
		goto aq
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e5-16))))
	if e6&8 != 0 {
		goto C
	}
	ea = *(*int64)(unsafe.Add(a, uint32(bk+16)))
	if ea&-4294967296 == -515396075520 {
		goto C
	}
	bl = base.I32_wrap_i64(ea)
	if bl == 0 {
		goto C
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+40))))
	if e7&8 != 0 {
		bm = 602
		goto ar
	}
C:
	bm = 605
ar:
	m.StepsLeft = c - 1
	Fn11038(m, l0, bm, 0, 1)
	a = m.M
	c = m.StepsLeft
	ba = 0
	goto P
Q:
	bd = 1
	goto R
Y:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bi = 1
	goto Z
U:
	bg = 25494080
	goto V
W:
	bh = 25493792
	goto X
b:
	lb = *(*int32)(unsafe.Add(a, uint32(l1)))
	lm = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	*(*int64)(unsafe.Add(a, uint32(lb-16))) = lm | -498216206336
	ba = 1
	goto P
af:
	aY = *(*int32)(unsafe.Add(a, uint32(b+24)))
	kH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(kH-16))))
	if kI&8 != 0 {
		goto as
	}
	if aY != 0 {
		goto at
	}
	m.StepsLeft = c - 1
	kX = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if kX != 0 {
		goto h
	}
	kY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(kY-16))))
	if kZ&8 == 0 {
		goto h
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	k0 = *(*int32)(unsafe.Add(a, uint32(d2)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	if k2 != 25489056 {
		goto h
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if k3 == 0 {
		goto h
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(d2+16)))
	k5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k4)+8))))
	k6 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	k7 = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	k8 = base.I32_div_u_s(k5-k6, k7)
	d3 = k8
au:
	if uint32(d3) < uint32(d) {
		goto h
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if eG&-4294967296 != -523986010112 {
		goto av
	}
	a2 = 0
aw:
	d4 = a2 + d - 1
	if uint32(d4) <= uint32(a2) {
		goto D
	}
	a3 = a2
	a4 = d4
ax:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(la)
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(k9)
	d5 = 1
	d6 = a3 + d5
	d7 = a4 - d5
	if uint32(d6) < uint32(d7) {
		a3 = d6
		a4 = d7
		goto ax
	}
D:
	goto b
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(b+24)))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(kd-16))))
	if ke&8 != 0 {
		goto ay
	}
	if aR != 0 {
		goto az
	}
	m.StepsLeft = c - 1
	kt = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if kt != 0 {
		goto i
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ku-16))))
	if kv&8 == 0 {
		goto i
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	kw = *(*int32)(unsafe.Add(a, uint32(dQ)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	if ky != 25489056 {
		goto i
	}
	kz = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if kz == 0 {
		goto i
	}
	kA = *(*int32)(unsafe.Add(a, uint32(dQ+16)))
	kB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kA)+8))))
	kC = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	kD = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	kE = base.I32_div_u_s(kB-kC, kD)
	dR = kE
aA:
	if uint32(dR) < uint32(d) {
		goto i
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if eE&-4294967296 != -523986010112 {
		goto aB
	}
	aV = 0
aC:
	dS = aV + d<<1 - 2
	if uint32(dS) <= uint32(aV) {
		goto E
	}
	aW = aV
	aX = dS
aD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kF = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	kG = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(kG)
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(kF)
	dT = 2
	dU = aW + dT
	dV = aX - dT
	if uint32(dU) < uint32(dV) {
		aW = dU
		aX = dV
		goto aD
	}
E:
	goto b
ap:
	aK = *(*int32)(unsafe.Add(a, uint32(b+24)))
	jN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(jN-16))))
	if jO&8 != 0 {
		goto aE
	}
	if aK != 0 {
		goto aF
	}
	m.StepsLeft = c - 1
	j1 = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if j1 != 0 {
		goto j
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(j2-16))))
	if j3&8 == 0 {
		goto j
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b+16)))
	j4 = *(*int32)(unsafe.Add(a, uint32(dE)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	if j6 != 25489056 {
		goto j
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if j7 == 0 {
		goto j
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(dE+16)))
	j9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j8)+8))))
	ka = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	kb = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	kc = base.I32_div_u_s(j9-ka, kb)
	dF = kc
aG:
	if uint32(dF) < uint32(d) {
		goto j
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if eC&-4294967296 != -523986010112 {
		goto aH
	}
	aO = 0
aI:
	dG = aO + d<<3 - 8
	if uint32(dG) <= uint32(aO) {
		goto F
	}
	aP = aO
	aQ = dG
aJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lk = *(*int64)(unsafe.Add(a, uint32(aP)))
	ll = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = ll
	*(*int64)(unsafe.Add(a, uint32(aQ))) = lk
	dH = 8
	dI = aP + dH
	dJ = aQ - dH
	if uint32(dI) < uint32(dJ) {
		aP = dI
		aQ = dJ
		goto aJ
	}
F:
	goto b
ao:
	aD = *(*int32)(unsafe.Add(a, uint32(b+24)))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(jn-16))))
	if jo&8 != 0 {
		goto aK
	}
	if aD != 0 {
		goto aL
	}
	m.StepsLeft = c - 1
	jB = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if jB != 0 {
		goto k
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(jC-16))))
	if jD&8 == 0 {
		goto k
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b+16)))
	jE = *(*int32)(unsafe.Add(a, uint32(ds)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	if jG != 25489056 {
		goto k
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if jH == 0 {
		goto k
	}
	jI = *(*int32)(unsafe.Add(a, uint32(ds+16)))
	jJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jI)+8))))
	jK = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	jL = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	jM = base.I32_div_u_s(jJ-jK, jL)
	dt = jM
aM:
	if uint32(dt) < uint32(d) {
		goto k
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if eA&-4294967296 != -523986010112 {
		goto aN
	}
	aH = 0
aO:
	du = aH + d<<3 - 8
	if uint32(du) <= uint32(aH) {
		goto G
	}
	aI = aH
	aJ = du
aP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lg = *(*int64)(unsafe.Add(a, uint32(aI)))
	lh = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = lh
	*(*int64)(unsafe.Add(a, uint32(aJ))) = lg
	dv = 8
	dw = aI + dv
	dx = aJ - dv
	if uint32(dw) < uint32(dx) {
		aI = dw
		aJ = dx
		goto aP
	}
G:
	goto b
an:
	aw = *(*int32)(unsafe.Add(a, uint32(b+24)))
	iT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(iT-16))))
	if iU&8 != 0 {
		goto aQ
	}
	if aw != 0 {
		goto aR
	}
	m.StepsLeft = c - 1
	i9 = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if i9 != 0 {
		goto l
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(ja-16))))
	if jb&8 == 0 {
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b+16)))
	jc = *(*int32)(unsafe.Add(a, uint32(dg)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	if je != 25489056 {
		goto l
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if jf == 0 {
		goto l
	}
	jg = *(*int32)(unsafe.Add(a, uint32(dg+16)))
	jh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jg)+8))))
	ji = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	jj = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	jk = base.I32_div_u_s(jh-ji, jj)
	dh = jk
aS:
	if uint32(dh) < uint32(d) {
		goto l
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if ey&-4294967296 != -523986010112 {
		goto aT
	}
	aA = 0
aU:
	di = aA + d - 1
	if uint32(di) <= uint32(aA) {
		goto H
	}
	aB = aA
	aC = di
aV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(jm)
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(jl)
	dj = 1
	dk = aB + dj
	dl = aC - dj
	if uint32(dk) < uint32(dl) {
		aB = dk
		aC = dl
		goto aV
	}
H:
	goto b
am:
	ap = *(*int32)(unsafe.Add(a, uint32(b+24)))
	ie = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ie-16))))
	if ig&8 != 0 {
		goto aW
	}
	if ap != 0 {
		goto aX
	}
	q = 0
	iA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(iA-16))))
	if iB&8 != 0 {
		k = q
		goto d
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if eu&-4294967296 == -515396075520 {
		k = q
		goto d
	}
	cY = base.I32_wrap_i64(eu)
	if cY == 0 {
		k = q
		goto d
	}
	ev = *(*int64)(unsafe.Add(a, uint32(cY+40)))
	if base.B2i32(ev&8 == 0) == 0 {
		goto aY
	}
	if ev&16 == 0 {
		k = q
		goto d
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if iC != 0 {
		k = q
		goto d
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if iD != 0 {
		k = q
		goto d
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if iE != 0 {
		k = 1
		goto d
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	k = base.B2i32(iF != 0)
d:
	cZ = k
aZ:
	if cZ != 0 {
		goto a
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(iG-16))))
	if iH&8 == 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	iI = *(*int32)(unsafe.Add(a, uint32(c0)))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if iK != 25489056 {
		goto a
	}
	iL = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if iL == 0 {
		goto a
	}
	iM = *(*int32)(unsafe.Add(a, uint32(c0+16)))
	iN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iM)+8))))
	iO = *(*int32)(unsafe.Add(a, uint32(b+32)))
	iP = *(*int32)(unsafe.Add(a, uint32(b)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	w = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if base.B2i32(uint32(w) < 25493792)|base.B2i32(25494656 <= uint32(w)) != 0 {
		goto a0
	}
	c1 = 25494368
	if uint32(w) < uint32(c1) {
		goto a1
	}
	c2 = c1
a2:
	if uint32(w) < 25494080 {
		goto a3
	}
	c3 = c2
a4:
	a9 = base.I32_div_s(w-c3, int32(24))
	if base.B2i32(14 < uint32(a9))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a9)%32))&1 == 0) != 0 {
		goto a5
	}
	iR = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[12])))
	c4 = iR
a6:
	iS = base.I32_div_u_s(iN-iO, c4)
	c5 = iS
a7:
	if uint32(c5) < uint32(d) {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if ew&-4294967296 != -523986010112 {
		goto a8
	}
	at = 0
a9:
	c6 = at + d<<3 - 8
	if uint32(c6) <= uint32(at) {
		goto I
	}
	au = at
	av = c6
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lt = *(*float64)(unsafe.Add(a, uint32(au)))
	lu = *(*float64)(unsafe.Add(a, uint32(av)))
	*(*float64)(unsafe.Add(a, uint32(au))) = lu
	*(*float64)(unsafe.Add(a, uint32(av))) = lt
	c7 = 8
	c8 = au + c7
	c9 = av - c7
	if uint32(c8) < uint32(c9) {
		au = c8
		av = c9
		goto ba
	}
I:
	goto b
al:
	ai = *(*int32)(unsafe.Add(a, uint32(b+24)))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(hA-16))))
	if hB&8 != 0 {
		goto bb
	}
	if ai != 0 {
		goto bc
	}
	o = 0
	hV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(hV-16))))
	if hW&8 != 0 {
		i = o
		goto e
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if eo&-4294967296 == -515396075520 {
		i = o
		goto e
	}
	cA = base.I32_wrap_i64(eo)
	if cA == 0 {
		i = o
		goto e
	}
	ep = *(*int64)(unsafe.Add(a, uint32(cA+40)))
	if base.B2i32(ep&8 == 0) == 0 {
		goto bd
	}
	if ep&16 == 0 {
		i = o
		goto e
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if hX != 0 {
		i = o
		goto e
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if hY != 0 {
		i = o
		goto e
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if hZ != 0 {
		i = 1
		goto e
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	i = base.B2i32(h0 != 0)
e:
	cB = i
be:
	if cB != 0 {
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h1-16))))
	if h2&8 == 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b+16)))
	h3 = *(*int32)(unsafe.Add(a, uint32(cC)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	if h5 != 25489056 {
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if h6 == 0 {
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(cC+16)))
	h8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h7)+8))))
	h9 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ia = *(*int32)(unsafe.Add(a, uint32(b)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	u = *(*int32)(unsafe.Add(a, uint32(ib)))
	if base.B2i32(uint32(u) < 25493792)|base.B2i32(25494656 <= uint32(u)) != 0 {
		goto bf
	}
	cD = 25494368
	if uint32(u) < uint32(cD) {
		goto bg
	}
	cE = cD
bh:
	if uint32(u) < 25494080 {
		goto bi
	}
	cF = cE
bj:
	a7 = base.I32_div_s(u-cF, int32(24))
	if base.B2i32(14 < uint32(a7))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a7)%32))&1 == 0) != 0 {
		goto bk
	}
	ic = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[12])))
	cG = ic
bl:
	id = base.I32_div_u_s(h8-h9, cG)
	cH = id
bm:
	if uint32(cH) < uint32(d) {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if eq&-4294967296 != -523986010112 {
		goto bn
	}
	am = 0
bo:
	cI = am + d<<2 - 4
	if uint32(cI) <= uint32(am) {
		goto J
	}
	an = am
	ao = cI
bp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lp = *(*float32)(unsafe.Add(a, uint32(an)))
	lq = *(*float32)(unsafe.Add(a, uint32(ao)))
	*(*float32)(unsafe.Add(a, uint32(an))) = lq
	*(*float32)(unsafe.Add(a, uint32(ao))) = lp
	cJ = 4
	cK = an + cJ
	cL = ao - cJ
	if uint32(cK) < uint32(cL) {
		an = cK
		ao = cL
		goto bp
	}
J:
	goto b
ak:
	ab = *(*int32)(unsafe.Add(a, uint32(b+24)))
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g6-16))))
	if g7&8 != 0 {
		goto bq
	}
	if ab != 0 {
		goto br
	}
	m.StepsLeft = c - 1
	hm = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if hm != 0 {
		goto m
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(hn-16))))
	if ho&8 == 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b+16)))
	hp = *(*int32)(unsafe.Add(a, uint32(ci)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	if hr != 25489056 {
		goto m
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if hs == 0 {
		goto m
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ci+16)))
	hu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ht)+8))))
	hv = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	hw = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	hx = base.I32_div_u_s(hu-hv, hw)
	cj = hx
bs:
	if uint32(cj) < uint32(d) {
		goto m
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if ek&-4294967296 != -523986010112 {
		goto bt
	}
	af = 0
bu:
	ck = af + d<<2 - 4
	if uint32(ck) <= uint32(af) {
		goto K
	}
	ag = af
	ah = ck
bv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ag)))
	hz = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = hz
	*(*int32)(unsafe.Add(a, uint32(ah))) = hy
	cl = 4
	cm = ag + cl
	cn = ah - cl
	if uint32(cm) < uint32(cn) {
		ag = cm
		ah = cn
		goto bv
	}
K:
	goto b
aj:
	U = *(*int32)(unsafe.Add(a, uint32(b+24)))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC-16))))
	if gD&8 != 0 {
		goto bw
	}
	if U != 0 {
		goto bx
	}
	m.StepsLeft = c - 1
	gS = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if gS != 0 {
		goto n
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(gT-16))))
	if gU&8 == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	gV = *(*int32)(unsafe.Add(a, uint32(b6)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	if gX != 25489056 {
		goto n
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if gY == 0 {
		goto n
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b6+16)))
	g0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gZ)+8))))
	g1 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	g2 = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	g3 = base.I32_div_u_s(g0-g1, g2)
	b7 = g3
by:
	if uint32(b7) < uint32(d) {
		goto n
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if ei&-4294967296 != -523986010112 {
		goto bz
	}
	Y = 0
bA:
	b8 = Y + d<<2 - 4
	if uint32(b8) <= uint32(Y) {
		goto L
	}
	Z = Y
	aa = b8
bB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	g5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = g5
	*(*int32)(unsafe.Add(a, uint32(aa))) = g4
	b9 = 4
	ca = Z + b9
	cb = aa - b9
	if uint32(ca) < uint32(cb) {
		Z = ca
		aa = cb
		goto bB
	}
L:
	goto b
ai:
	N = *(*int32)(unsafe.Add(a, uint32(b+24)))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7-16))))
	if f8&8 != 0 {
		goto bC
	}
	if N != 0 {
		goto bD
	}
	m.StepsLeft = c - 1
	gn = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if gn != 0 {
		goto o
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(gp-16))))
	if gq&8 == 0 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+16)))
	gr = *(*int32)(unsafe.Add(a, uint32(bU)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	if gt != 25489056 {
		goto o
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if gu == 0 {
		goto o
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bU+16)))
	gw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gv)+8))))
	gx = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	gy = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	gz = base.I32_div_u_s(gw-gx, gy)
	bV = gz
bE:
	if uint32(bV) < uint32(d) {
		goto o
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if eg&-4294967296 != -523986010112 {
		goto bF
	}
	R = 0
bG:
	bW = R + d<<1 - 2
	if uint32(bW) <= uint32(R) {
		goto M
	}
	S = R
	T = bW
bH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(gB)
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(gA)
	bX = 2
	bY = S + bX
	bZ = T - bX
	if uint32(bY) < uint32(bZ) {
		S = bY
		T = bZ
		goto bH
	}
M:
	goto b
ah:
	F = *(*int32)(unsafe.Add(a, uint32(b+24)))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD-16))))
	if fE&8 != 0 {
		goto bI
	}
	if F != 0 {
		goto bJ
	}
	m.StepsLeft = c - 1
	fT = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if fT != 0 {
		goto p
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU-16))))
	if fV&8 == 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b+16)))
	fW = *(*int32)(unsafe.Add(a, uint32(bI)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	if fY != 25489056 {
		goto p
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if fZ == 0 {
		goto p
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bI+16)))
	f1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f0)+8))))
	f2 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	f3 = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	f4 = base.I32_div_u_s(f1-f2, f3)
	bJ = f4
bK:
	if uint32(bJ) < uint32(d) {
		goto p
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if ee&-4294967296 != -523986010112 {
		goto bL
	}
	J = 0
bM:
	bK = J + d<<1 - 2
	if uint32(bK) <= uint32(J) {
		goto N
	}
	K = J
	L = bK
bN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(f6)
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(f5)
	bL = 2
	bM = K + bL
	bN = L - bL
	if uint32(bM) < uint32(bN) {
		K = bM
		L = bN
		goto bN
	}
N:
	goto b
ag:
	y = *(*int32)(unsafe.Add(a, uint32(b+24)))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9-16))))
	if fa&8 != 0 {
		goto bO
	}
	if y != 0 {
		goto bP
	}
	m.StepsLeft = c - 1
	fp = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if fp != 0 {
		goto q
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(fq-16))))
	if fr&8 == 0 {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+16)))
	fs = *(*int32)(unsafe.Add(a, uint32(bw)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if fu != 25489056 {
		goto q
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if fv == 0 {
		goto q
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bw+16)))
	fx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fw)+8))))
	fy = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	fz = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	fA = base.I32_div_u_s(fx-fy, fz)
	bx = fA
bQ:
	if uint32(bx) < uint32(d) {
		goto q
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if ec&-4294967296 != -523986010112 {
		goto bR
	}
	C = 0
bS:
	by = C + d - 1
	if uint32(by) <= uint32(C) {
		goto O
	}
	D = C
	E = by
bT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(fC)
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(fB)
	bz = 1
	bA = D + bz
	bB = E - bz
	if uint32(bA) < uint32(bB) {
		D = bA
		E = bB
		goto bT
	}
O:
	goto b
ab:
	bo = 25494080
	goto ac
ad:
	bp = 25493792
	goto ae
q:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	if y != 0 {
		goto bU
	}
	m.StepsLeft = c - 1
	fb = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if fb != 0 {
		goto r
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc-16))))
	if fd&8 == 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b+16)))
	fe = *(*int32)(unsafe.Add(a, uint32(bq)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	if fg != 25489056 {
		goto r
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if fh == 0 {
		goto r
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bq+16)))
	fj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fi)+8))))
	fk = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	fl = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	fm = base.I32_div_u_s(fj-fk, fl)
	br = fm
bV:
	if uint32(br) < uint32(d) {
		goto r
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if eb&-4294967296 != -523986010112 {
		goto bW
	}
	z = 0
bX:
	bs = z + d - 1
	if uint32(bs) <= uint32(z) {
		goto O
	}
	A = z
	B = bs
bY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(fo)
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(fn)
	bt = 1
	bu = A + bt
	bv = B - bt
	if uint32(bu) < uint32(bv) {
		A = bu
		B = bv
		goto bY
	}
	goto O
bU:
	br = y
	goto bV
bW:
	z = base.I32_wrap_i64(eb)
	goto bX
bP:
	bx = y
	goto bQ
bR:
	C = base.I32_wrap_i64(ec)
	goto bS
p:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	if F != 0 {
		goto bZ
	}
	m.StepsLeft = c - 1
	fF = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if fF != 0 {
		goto s
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(fG-16))))
	if fH&8 == 0 {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b+16)))
	fI = *(*int32)(unsafe.Add(a, uint32(bC)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if fK != 25489056 {
		goto s
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if fL == 0 {
		goto s
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bC+16)))
	fN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fM)+8))))
	fO = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	fP = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	fQ = base.I32_div_u_s(fN-fO, fP)
	bD = fQ
b0:
	if uint32(bD) < uint32(d) {
		goto s
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if ed&-4294967296 != -523986010112 {
		goto b1
	}
	G = 0
b2:
	bE = G + d<<1 - 2
	if uint32(bE) <= uint32(G) {
		goto N
	}
	H = G
	I = bE
b3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(fS)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(fR)
	bF = 2
	bG = H + bF
	bH = I - bF
	if uint32(bG) < uint32(bH) {
		H = bG
		I = bH
		goto b3
	}
	goto N
bZ:
	bD = F
	goto b0
b1:
	G = base.I32_wrap_i64(ed)
	goto b2
bJ:
	bJ = F
	goto bK
bL:
	J = base.I32_wrap_i64(ee)
	goto bM
o:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	if N != 0 {
		goto b4
	}
	m.StepsLeft = c - 1
	f9 = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if f9 != 0 {
		goto t
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga-16))))
	if gb&8 == 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b+16)))
	gc = *(*int32)(unsafe.Add(a, uint32(bO)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	if ge != 25489056 {
		goto t
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if gf == 0 {
		goto t
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bO+16)))
	gh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gg)+8))))
	gi = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	gj = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	gk = base.I32_div_u_s(gh-gi, gj)
	bP = gk
b5:
	if uint32(bP) < uint32(d) {
		goto t
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if ef&-4294967296 != -523986010112 {
		goto b6
	}
	O = 0
b7:
	bQ = O + d<<1 - 2
	if uint32(bQ) <= uint32(O) {
		goto M
	}
	P = O
	Q = bQ
b8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(gm)
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(gl)
	bR = 2
	bS = P + bR
	bT = Q - bR
	if uint32(bS) < uint32(bT) {
		P = bS
		Q = bT
		goto b8
	}
	goto M
b4:
	bP = N
	goto b5
b6:
	O = base.I32_wrap_i64(ef)
	goto b7
bD:
	bV = N
	goto bE
bF:
	R = base.I32_wrap_i64(eg)
	goto bG
n:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	if U != 0 {
		goto b9
	}
	m.StepsLeft = c - 1
	gE = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if gE != 0 {
		goto u
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF-16))))
	if gG&8 == 0 {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	gH = *(*int32)(unsafe.Add(a, uint32(b0)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	if gJ != 25489056 {
		goto u
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if gK == 0 {
		goto u
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b0+16)))
	gM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gL)+8))))
	gN = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	gO = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	gP = base.I32_div_u_s(gM-gN, gO)
	b1 = gP
ca:
	if uint32(b1) < uint32(d) {
		goto u
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if eh&-4294967296 != -523986010112 {
		goto cb
	}
	V = 0
cc:
	b2 = V + d<<2 - 4
	if uint32(b2) <= uint32(V) {
		goto L
	}
	W = V
	X = b2
cd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(W)))
	gR = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = gR
	*(*int32)(unsafe.Add(a, uint32(X))) = gQ
	b3 = 4
	b4 = W + b3
	b5 = X - b3
	if uint32(b4) < uint32(b5) {
		W = b4
		X = b5
		goto cd
	}
	goto L
b9:
	b1 = U
	goto ca
cb:
	V = base.I32_wrap_i64(eh)
	goto cc
bx:
	b7 = U
	goto by
bz:
	Y = base.I32_wrap_i64(ei)
	goto bA
m:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	if ab != 0 {
		goto ce
	}
	m.StepsLeft = c - 1
	g8 = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if g8 != 0 {
		goto v
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9-16))))
	if ha&8 == 0 {
		goto v
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b+16)))
	hb = *(*int32)(unsafe.Add(a, uint32(cc)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	if hd != 25489056 {
		goto v
	}
	he = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if he == 0 {
		goto v
	}
	hf = *(*int32)(unsafe.Add(a, uint32(cc+16)))
	hg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hf)+8))))
	hh = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	hi = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	hj = base.I32_div_u_s(hg-hh, hi)
	cd = hj
cf:
	if uint32(cd) < uint32(d) {
		goto v
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if ej&-4294967296 != -523986010112 {
		goto cg
	}
	ac = 0
ch:
	ce = ac + d<<2 - 4
	if uint32(ce) <= uint32(ac) {
		goto K
	}
	ad = ac
	ae = ce
ci:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ad)))
	hl = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = hl
	*(*int32)(unsafe.Add(a, uint32(ae))) = hk
	cf = 4
	cg = ad + cf
	ch = ae - cf
	if uint32(cg) < uint32(ch) {
		ad = cg
		ae = ch
		goto ci
	}
	goto K
ce:
	cd = ab
	goto cf
cg:
	ac = base.I32_wrap_i64(ej)
	goto ch
br:
	cj = ab
	goto bs
bt:
	af = base.I32_wrap_i64(ek)
	goto bu
bb:
	if ai != 0 {
		goto cj
	}
	n = 0
	hC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(hC-16))))
	if hD&8 != 0 {
		h = n
		goto f
	}
	el = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if el&-4294967296 == -515396075520 {
		h = n
		goto f
	}
	co = base.I32_wrap_i64(el)
	if co == 0 {
		h = n
		goto f
	}
	em = *(*int64)(unsafe.Add(a, uint32(co+40)))
	if base.B2i32(em&8 == 0) == 0 {
		goto ck
	}
	if em&16 == 0 {
		h = n
		goto f
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if hE != 0 {
		h = n
		goto f
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if hF != 0 {
		h = n
		goto f
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if hG != 0 {
		h = 1
		goto f
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	h = base.B2i32(hH != 0)
f:
	cp = h
cl:
	if cp != 0 {
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(hI-16))))
	if hJ&8 == 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b+16)))
	hK = *(*int32)(unsafe.Add(a, uint32(cq)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	if hM != 25489056 {
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if hN == 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(cq+16)))
	hP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hO)+8))))
	hQ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	hR = *(*int32)(unsafe.Add(a, uint32(b)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	t = *(*int32)(unsafe.Add(a, uint32(hS)))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494656 <= uint32(t)) != 0 {
		goto cm
	}
	cr = 25494368
	if uint32(t) < uint32(cr) {
		goto cn
	}
	cs = cr
co:
	if uint32(t) < 25494080 {
		goto cp
	}
	ct = cs
cq:
	a6 = base.I32_div_s(t-ct, int32(24))
	if base.B2i32(14 < uint32(a6))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a6)%32))&1 == 0) != 0 {
		goto cr
	}
	hT = *(*int32)(unsafe.Add(a, uint32(a6<<2)+uint32(_consts[12])))
	cu = hT
cs:
	hU = base.I32_div_u_s(hP-hQ, cu)
	cv = hU
ct:
	if uint32(cv) < uint32(d) {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if en&-4294967296 != -523986010112 {
		goto cu
	}
	aj = 0
cv:
	cw = aj + d<<2 - 4
	if uint32(cw) <= uint32(aj) {
		goto J
	}
	ak = aj
	al = cw
cw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ln = *(*float32)(unsafe.Add(a, uint32(ak)))
	lo = *(*float32)(unsafe.Add(a, uint32(al)))
	*(*float32)(unsafe.Add(a, uint32(ak))) = lo
	*(*float32)(unsafe.Add(a, uint32(al))) = ln
	cx = 4
	cy = ak + cx
	cz = al - cx
	if uint32(cy) < uint32(cz) {
		ak = cy
		al = cz
		goto cw
	}
	goto J
cj:
	cv = ai
	goto ct
ck:
	cp = 1
	goto cl
cr:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	cu = 1
	goto cs
cn:
	cs = 25494080
	goto co
cp:
	ct = 25493792
	goto cq
cu:
	aj = base.I32_wrap_i64(en)
	goto cv
bc:
	cH = ai
	goto bm
bd:
	cB = 1
	goto be
bk:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	cG = 1
	goto bl
bg:
	cE = 25494080
	goto bh
bi:
	cF = 25493792
	goto bj
bn:
	am = base.I32_wrap_i64(eq)
	goto bo
aW:
	if ap != 0 {
		goto cx
	}
	p = 0
	ih = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ih-16))))
	if ii&8 != 0 {
		j = p
		goto g
	}
	er = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if er&-4294967296 == -515396075520 {
		j = p
		goto g
	}
	cM = base.I32_wrap_i64(er)
	if cM == 0 {
		j = p
		goto g
	}
	es = *(*int64)(unsafe.Add(a, uint32(cM+40)))
	if base.B2i32(es&8 == 0) == 0 {
		goto cy
	}
	if es&16 == 0 {
		j = p
		goto g
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if ij != 0 {
		j = p
		goto g
	}
	ik = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if ik != 0 {
		j = p
		goto g
	}
	il = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if il != 0 {
		j = 1
		goto g
	}
	im = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	j = base.B2i32(im != 0)
g:
	cN = j
cz:
	if cN != 0 {
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(b)+12))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(in-16))))
	if io&8 == 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ip = *(*int32)(unsafe.Add(a, uint32(cO)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	if ir != 25489056 {
		goto a
	}
	is = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if is == 0 {
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(cO+16)))
	iu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(it)+8))))
	iv = *(*int32)(unsafe.Add(a, uint32(b+32)))
	iw = *(*int32)(unsafe.Add(a, uint32(b)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	v = *(*int32)(unsafe.Add(a, uint32(ix)))
	if base.B2i32(uint32(v) < 25493792)|base.B2i32(25494656 <= uint32(v)) != 0 {
		goto cA
	}
	cP = 25494368
	if uint32(v) < uint32(cP) {
		goto cB
	}
	cQ = cP
cC:
	if uint32(v) < 25494080 {
		goto cD
	}
	cR = cQ
cE:
	a8 = base.I32_div_s(v-cR, int32(24))
	if base.B2i32(14 < uint32(a8))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a8)%32))&1 == 0) != 0 {
		goto cF
	}
	iy = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[12])))
	cS = iy
cG:
	iz = base.I32_div_u_s(iu-iv, cS)
	cT = iz
cH:
	if uint32(cT) < uint32(d) {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if et&-4294967296 != -523986010112 {
		goto cI
	}
	aq = 0
cJ:
	cU = aq + d<<3 - 8
	if uint32(cU) <= uint32(aq) {
		goto I
	}
	ar = aq
	as = cU
cK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lr = *(*float64)(unsafe.Add(a, uint32(ar)))
	ls = *(*float64)(unsafe.Add(a, uint32(as)))
	*(*float64)(unsafe.Add(a, uint32(ar))) = ls
	*(*float64)(unsafe.Add(a, uint32(as))) = lr
	cV = 8
	cW = ar + cV
	cX = as - cV
	if uint32(cW) < uint32(cX) {
		ar = cW
		as = cX
		goto cK
	}
	goto I
cx:
	cT = ap
	goto cH
cy:
	cN = 1
	goto cz
cF:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	cS = 1
	goto cG
cB:
	cQ = 25494080
	goto cC
cD:
	cR = 25493792
	goto cE
cI:
	aq = base.I32_wrap_i64(et)
	goto cJ
aX:
	c5 = ap
	goto a7
aY:
	cZ = 1
	goto aZ
a5:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	c4 = 1
	goto a6
a1:
	c2 = 25494080
	goto a2
a3:
	c3 = 25493792
	goto a4
a8:
	at = base.I32_wrap_i64(ew)
	goto a9
l:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	if aw != 0 {
		goto cL
	}
	m.StepsLeft = c - 1
	iV = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if iV != 0 {
		goto w
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(iW-16))))
	if iX&8 == 0 {
		goto w
	}
	da = *(*int32)(unsafe.Add(a, uint32(b+16)))
	iY = *(*int32)(unsafe.Add(a, uint32(da)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if i0 != 25489056 {
		goto w
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if i1 == 0 {
		goto w
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(da+16)))
	i3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i2)+8))))
	i4 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	i5 = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	i6 = base.I32_div_u_s(i3-i4, i5)
	db = i6
cM:
	if uint32(db) < uint32(d) {
		goto w
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if ex&-4294967296 != -523986010112 {
		goto cN
	}
	ax = 0
cO:
	dc = ax + d - 1
	if uint32(dc) <= uint32(ax) {
		goto H
	}
	ay = ax
	az = dc
cP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(i8)
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(i7)
	dd = 1
	de = ay + dd
	df = az - dd
	if uint32(de) < uint32(df) {
		ay = de
		az = df
		goto cP
	}
	goto H
cL:
	db = aw
	goto cM
cN:
	ax = base.I32_wrap_i64(ex)
	goto cO
aR:
	dh = aw
	goto aS
aT:
	aA = base.I32_wrap_i64(ey)
	goto aU
k:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	if aD != 0 {
		goto cQ
	}
	m.StepsLeft = c - 1
	jp = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if jp != 0 {
		goto x
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq-16))))
	if jr&8 == 0 {
		goto x
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b+16)))
	js = *(*int32)(unsafe.Add(a, uint32(dm)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	if ju != 25489056 {
		goto x
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if jv == 0 {
		goto x
	}
	jw = *(*int32)(unsafe.Add(a, uint32(dm+16)))
	jx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jw)+8))))
	jy = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	jz = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	jA = base.I32_div_u_s(jx-jy, jz)
	dn = jA
cR:
	if uint32(dn) < uint32(d) {
		goto x
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if ez&-4294967296 != -523986010112 {
		goto cS
	}
	aE = 0
cT:
	do = aE + d<<3 - 8
	if uint32(do) <= uint32(aE) {
		goto G
	}
	aF = aE
	aG = do
cU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	le = *(*int64)(unsafe.Add(a, uint32(aF)))
	lf = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = lf
	*(*int64)(unsafe.Add(a, uint32(aG))) = le
	dp = 8
	dq = aF + dp
	dr = aG - dp
	if uint32(dq) < uint32(dr) {
		aF = dq
		aG = dr
		goto cU
	}
	goto G
cQ:
	dn = aD
	goto cR
cS:
	aE = base.I32_wrap_i64(ez)
	goto cT
aL:
	dt = aD
	goto aM
aN:
	aH = base.I32_wrap_i64(eA)
	goto aO
j:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	if aK != 0 {
		goto cV
	}
	m.StepsLeft = c - 1
	jP = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if jP != 0 {
		goto y
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(jQ-16))))
	if jR&8 == 0 {
		goto y
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b+16)))
	jS = *(*int32)(unsafe.Add(a, uint32(dy)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	if jU != 25489056 {
		goto y
	}
	jV = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if jV == 0 {
		goto y
	}
	jW = *(*int32)(unsafe.Add(a, uint32(dy+16)))
	jX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jW)+8))))
	jY = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	jZ = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	j0 = base.I32_div_u_s(jX-jY, jZ)
	dz = j0
cW:
	if uint32(dz) < uint32(d) {
		goto y
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if eB&-4294967296 != -523986010112 {
		goto cX
	}
	aL = 0
cY:
	dA = aL + d<<3 - 8
	if uint32(dA) <= uint32(aL) {
		goto F
	}
	aM = aL
	aN = dA
cZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	li = *(*int64)(unsafe.Add(a, uint32(aM)))
	lj = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = lj
	*(*int64)(unsafe.Add(a, uint32(aN))) = li
	dB = 8
	dC = aM + dB
	dD = aN - dB
	if uint32(dC) < uint32(dD) {
		aM = dC
		aN = dD
		goto cZ
	}
	goto F
cV:
	dz = aK
	goto cW
cX:
	aL = base.I32_wrap_i64(eB)
	goto cY
aF:
	dF = aK
	goto aG
aH:
	aO = base.I32_wrap_i64(eC)
	goto aI
i:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if aR != 0 {
		goto c0
	}
	m.StepsLeft = c - 1
	kf = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if kf != 0 {
		goto z
	}
	kg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(kg-16))))
	if kh&8 == 0 {
		goto z
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ki = *(*int32)(unsafe.Add(a, uint32(dK)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	if kk != 25489056 {
		goto z
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if kl == 0 {
		goto z
	}
	km = *(*int32)(unsafe.Add(a, uint32(dK+16)))
	kn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(km)+8))))
	ko = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	kp = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	kq = base.I32_div_u_s(kn-ko, kp)
	dL = kq
c1:
	if uint32(dL) < uint32(d) {
		goto z
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if eD&-4294967296 != -523986010112 {
		goto c2
	}
	aS = 0
c3:
	dM = aS + d<<1 - 2
	if uint32(dM) <= uint32(aS) {
		goto E
	}
	aT = aS
	aU = dM
c4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	ks = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(ks)
	*(*uint16)(unsafe.Add(a, uint32(aU))) = uint16(kr)
	dN = 2
	dO = aT + dN
	dP = aU - dN
	if uint32(dO) < uint32(dP) {
		aT = dO
		aU = dP
		goto c4
	}
	goto E
c0:
	dL = aR
	goto c1
c2:
	aS = base.I32_wrap_i64(eD)
	goto c3
az:
	dR = aR
	goto aA
aB:
	aV = base.I32_wrap_i64(eE)
	goto aC
h:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if aY != 0 {
		goto c5
	}
	m.StepsLeft = c - 1
	kJ = Fn5319(m, b)
	a = m.M
	c = m.StepsLeft
	if kJ != 0 {
		goto A
	}
	kK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(kK-16))))
	if kL&8 == 0 {
		goto A
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b+16)))
	kM = *(*int32)(unsafe.Add(a, uint32(dW)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	if kO != 25489056 {
		goto A
	}
	kP = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if kP == 0 {
		goto A
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(dW+16)))
	kR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kQ)+8))))
	kS = *(*int32)(unsafe.Add(a, uint32(b+32)))
	m.StepsLeft = c - 1
	kT = Fn5317(m, b)
	a = m.M
	c = m.StepsLeft
	kU = base.I32_div_u_s(kR-kS, kT)
	dX = kU
c6:
	if uint32(dX) < uint32(d) {
		goto A
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b+40)))
	if eF&-4294967296 != -523986010112 {
		goto c7
	}
	aZ = 0
c8:
	dY = aZ + d - 1
	if uint32(dY) <= uint32(aZ) {
		goto D
	}
	a0 = aZ
	a1 = dY
c9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(kW)
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(kV)
	dZ = 1
	d0 = a0 + dZ
	d1 = a1 - dZ
	if uint32(d0) < uint32(d1) {
		a0 = d0
		a1 = d1
		goto c9
	}
	goto D
c5:
	dX = aY
	goto c6
c7:
	aZ = base.I32_wrap_i64(eF)
	goto c8
at:
	d3 = aY
	goto au
av:
	a2 = base.I32_wrap_i64(eG)
	goto aw
}
func Fn6159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, bC, j, Z, w, aa, y, ab, ac, z, ad, G, bD, aw, ax, A int64
	var ay int64
	var d, c, n, bE, bF, bG, az, bH, bI, bJ, B, bK, bL, bM, bN, bO int32
	var H, aA, bP, bQ, ae, af, C, aB, aC, bR, bS, bT, bU, bV, aD, I int32
	var ag, aE, bW, bX, bY, aF, bZ, k, b0, aG, aH, D, b1, ah, o, ai int32
	var b2, b3, aI, aJ, b4, b5, b6, b7, b8, b9, aj, aK, ca, h, cb, aL int32
	var ak, aM, cc, J, aN, aO, cd, aP, aQ, aR, aS, aT, ce, cf, cg, aU int32
	var aV, aW, ch, K, ci, cj, aX, aY, ck, cl, al, cm, cn, aZ, am, a0 int32
	var co, a1, a2, a3, cp, l, cq, cr, cs, ct, L, e, a4, cu, x, a5 int32
	var cv, cw, cx, cy, cz, cA, i, an, cB, a6, cC, a7, ao, cD, cE, a8 int32
	var a9, cF, cG, ba, cH, bb, bc, cI, cJ, bd, cK, N, cL, cM, E, cN int32
	var O, be, cO, P, bf, bg, cP, bh, ap, Q, bi, cQ, R, bj, bk, cR int32
	var bl, aq, cS, cT, cU, F, bm, cV, f, cW, cX, bn, cY, cZ, c0, ar int32
	var bo, bp, S, c1, bq, c2, c3, T, br, c4, c5, c6, c7, c8, c9, da int32
	var U, bs, db, dc, g, dd, de, bt, df, dg, dh, as, bu, bv, V, di int32
	var bw, dj, dk, W, bx, dl, dm, dn, do, dp, dq, dr, X, by, ds, dt int32
	var p, du, dv, at, dw, dx, Y, au, dy, dz, dA int32
	var dB, q, bz, r, dC, s, bA, t, dD, u, bB, v float64
	_, _, _ = bI, bL, dy
	av = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	if n != 0 {
		goto C
	}
D:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bC != -506806140923 {
		goto E
	}
	H = l2 + 16
	if l1 == 0 {
		w = av
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(H)))
	if j&-4294967296 == -498216206336 {
		goto F
	}
	if j&-2147483648 == -541165879296 {
		goto G
	}
	Z = j & -4294967296
	if Z == -523986010112 {
		w = av
		goto c
	}
	if Z == -541165879296 {
		r = base.F64_convert_i32_s(base.I32_wrap_i64(j))
		goto d
	}
	if uint64(j) < 18446743528248705024 {
		goto H
	}
	if Z != -489626271744 {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	if aA&2048 == 0 {
		goto o
	}
	r = base.F64_convert_i32_u(int32(uint32(aA) >> 16))
d:
	if base.F64_lt(r, float64(0))|base.F64_ge(r, float64(9.007199254740992e+15)) == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
J:
	Y = 0
g:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au != 0 {
		goto K
	}
L:
	m.G0 = c - -64
	m.StepsLeft = b
	return Y
C:
	bE = 8539366
	bF = 8453647
	bG = d + -52
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bH) <= uint32(az) {
		goto M
	}
N:
	bI = 4
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+4))))
	B = bJ + az*40
	bK = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B))), uint32(bE))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+4)), uint32(bF))
	bL = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+8)), uint32(bG))
	bM = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+32)), uint32(bM))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+24)), uint32(bK))
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bO = bN + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(bO))
	goto D
M:
	m.StepsLeft = b - 1
	Fn5250(m, n)
	a = m.M
	b = m.StepsLeft
	goto N
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8397887
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, c, 1)
	a = m.M
	b = m.StepsLeft
	Y = 0
	goto g
p:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	if at == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(at) | -498216206336
	Y = 1
	goto g
F:
	am = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = am
	a0 = base.I32_wrap_i64(j)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a0
	co = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = co
	a1 = d + -40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = am
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(H+l1<<3)))
	cp = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -28
	l = d + -32
	if a3 != cp {
		goto P
	}
	L = a0
Q:
	e = d + -20
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+4)))
	if cu&48 != 0 {
		N = L
		goto h
	}
	x = L
	a5 = a4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if cw != 25437567 {
		N = x
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x&-1048576)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+672))
	cz = *(*int32)(unsafe.Add(a, uint32(a5)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cy == cA {
		N = x
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if i == 0 {
		goto a
	}
	an = i & -1048576
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if cB != 0 {
		goto a
	}
	a6 = an - -64
	cC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6+int32(uint32(i)>>6)&16380-256)))))
	a7 = int32(uint32(i) >> 3)
	if int32(uint32(cC)>>(uint(a7)%32))&1 != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+32))
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)+8))))
	if cD != 0 {
		goto S
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if cH == 1 {
		goto a
	}
	bb = 1
	bc = a7&131071 + bb
	cI = 0
	cJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6+int32(uint32(bc)>>3)&32764-256)))))
	if int32(uint32(cJ)>>(uint(bc)%32))&bb == cI {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, i)
	a = m.M
	b = m.StepsLeft
a:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+4)))
	if cK&48 == 0 {
		x = i
		a5 = bd
		goto R
	}
	N = i
h:
	cL = *(*int32)(unsafe.Add(a, uint32(N)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	E = *(*int32)(unsafe.Add(a, uint32(cM)))
	if base.B2i32(E == 25454080)|base.B2i32(E == 25454032)|(base.B2i32(E == 25454056)|base.B2i32(E == 25489032))|base.B2i32(E == 25489056) == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	if l1 == 1 {
		goto U
	}
	O = l2 + 24
V:
	aa = *(*int64)(unsafe.Add(a, uint32(O)))
	if aa&-4294967296 == -523986010112 {
		goto i
	}
	if aa&-2147483648 == -541165879296 {
		goto W
	}
	be = d + -16
	cO = m.G0
	P = cO - 16
	m.G0 = P
	y = *(*int64)(unsafe.Add(a, uint32(O)))
	ab = y & -4294967296
	if ab == -523986010112 {
		goto X
	}
	if ab == -541165879296 {
		t = base.F64_convert_i32_s(base.I32_wrap_i64(y))
		goto e
	}
	if uint64(y) < 18446743528248705024 {
		goto Y
	}
	if ab != -489626271744 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(y))))
	if bf&2048 == 0 {
		goto q
	}
	t = base.F64_convert_i32_u(int32(uint32(bf) >> 16))
e:
	if base.F64_lt(t, float64(0))|base.F64_ge(t, float64(9.007199254740992e+15)) != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(be))) = base.I64_trunc_sat_f64_u(t)
aa:
	ap = 1
r:
	m.G0 = P + 16
	if ap != 0 {
		goto i
	}
	p = 0
b:
	du = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(du))) = dv
	at = p
	goto p
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = d + -28
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ae
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = af
	C = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bQ
	aB = d + -20
	aC = *(*int32)(unsafe.Add(a, uint32(H+l1<<3)))
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aC != bR {
		goto ab
	}
	aD = ae
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = d + -16
	if 2147483648 <= uint64(w) {
		goto ad
	}
	I = base.I32_wrap_i64(w)
	if 97 <= uint64(w) {
		goto ae
	}
af:
	aK = d + -8
	ca = m.G0
	h = ca - 16
	m.G0 = h
	cb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cb != 0 {
		J = 9
		goto s
	}
	aL = 1
	if uint32(I) <= uint32(aL) {
		goto ag
	}
	ak = I
ah:
	aM = (0-ak)&7 + ak
	if 103 < uint32(aM) {
		J = 25
		goto s
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aM)>>3))+uint32(_consts[17]))))
	J = cc
s:
	*(*int32)(unsafe.Add(a, uint32(h))) = l0
	aN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aN != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	ch = Fn6089(m, l0, J, 0)
	a = m.M
	b = m.StepsLeft
	K = ch
aj:
	if K != 0 {
		goto ak
	}
	aY = 0
al:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+796))
	if cl != 0 {
		goto am
	}
an:
	m.G0 = h + 16
	al = aY
t:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	aZ = al
ao:
	at = aZ
	goto p
G:
	w = j & 2147483647
	goto c
I:
	w = base.I64_trunc_sat_f64_u(r)
	goto c
H:
	q = base.F64_reinterpret_i64(j)
ap:
	if base.F64_eq(q, float64(0)) != 0 {
		r = float64(0)
		goto d
	}
	if base.F64_eq(q, q) != 0 {
		goto aq
	}
	bz = float64(0)
ar:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(q)&9223372036854775807) {
		r = bz
		goto d
	}
	r = base.F64_add(base.F64_trunc(q), float64(0))
	goto d
o:
	m.StepsLeft = b - 1
	bP = Fn1672(m, l0, H, d+-16)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		goto J
	}
	dB = *(*float64)(unsafe.Add(a, uint32(c)+48))
	q = dB
	goto ap
aq:
	bz = q
	goto ar
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	m.StepsLeft = b - 1
	bS = Fn6852(m, l0, d+-8, 36, aB)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	if bS == 0 {
		aZ = af
		goto ao
	}
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	aD = bV
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
	al = af
	goto t
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	ag = d + -48
	m.StepsLeft = b - 1
	Fn5282(m, d+-40, l0, I, 8637760)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+796))
	if bY != 0 {
		goto as
	}
at:
	if aE == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aE
	goto af
as:
	aF = 0
	bZ = m.G0
	k = bZ - 16
	m.G0 = k
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	aG = *(*int32)(unsafe.Add(a, uint32(b0)+88))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+248))
	*(*int32)(unsafe.Add(a, uint32(aG)+248)) = aF
	if aH == aF {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(ag)))
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+1100))
	if 1 < b1 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(D)+160))
	*(*int32)(unsafe.Add(a, uint32(D)+160)) = ah + 1
	o = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+84))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1304)))
	if b2 != 0 {
		aj = ah
		goto v
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+1100))
	if b3 == 4 {
		aj = ah
		goto v
	}
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(aI)
	aJ = 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o + aJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aH
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	m.StepsLeft = b - 1
	Fn5501(m, b5, o, k+aJ)
	a = m.M
	b = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+160))
	aj = b9 - aI
v:
	*(*int32)(unsafe.Add(a, uint32(D)+160)) = aj
u:
	m.G0 = k + 16
	goto at
au:
	al = 0
	goto t
ag:
	ak = aL
	goto ah
ai:
	aO = 0
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aP = 4
	m.StepsLeft = b - 1
	aQ = Fn5881(m, l0, 25493984, cd, aN, aP, aO)
	a = m.M
	b = m.StepsLeft
	aR = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aQ
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + aP
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aS
	if aQ != 0 {
		goto av
	}
	aU = aO
	aV = aS
	aW = aR
aw:
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	K = aU
	goto aj
av:
	aT = 0
	m.StepsLeft = b - 1
	ce = Fn1633(m, l0, (J+2)&255, aT, h+12, aT)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aU = ce
	aV = cg
	aW = cf
	goto aw
ak:
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.StepsLeft = b - 1
	cj = Fn5318(m, K, l0, ci, 0, I, 1)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		goto ax
	}
	aX = 0
ay:
	aY = aX
	goto al
ax:
	aX = K
	goto ay
am:
	m.StepsLeft = b - 1
	Fn5496(m, h)
	a = m.M
	b = m.StepsLeft
	goto an
P:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
	m.StepsLeft = b - 1
	cq = Fn6852(m, l0, d+-8, 36, l)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	if cq == 0 {
		p = a2
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+44))
	L = ct
	goto Q
S:
	cE = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a8 = 7
	a9 = i & a8
	if a9 == a8 {
		goto az
	}
	ba = a9
aA:
	m.StepsLeft = b - 1
	Fn3508(m, cE, i&-8, ba)
	a = m.M
	b = m.StepsLeft
	goto a
az:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF<<2)+uint32(_consts[9])))
	ba = cG
	goto aA
T:
	m.StepsLeft = b - 1
	cN = Fn6064(m, l0, e, l)
	a = m.M
	b = m.StepsLeft
	p = cN
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -1
	if uint32(l1) <= 2 {
		goto aB
	}
	Q = l2 + 32
aC:
	ac = *(*int64)(unsafe.Add(a, uint32(Q)))
	if ac&-4294967296 == -523986010112 {
		goto j
	}
	if ac&-2147483648 == -541165879296 {
		goto aD
	}
	bi = d + -48
	cQ = m.G0
	R = cQ - 16
	m.G0 = R
	z = *(*int64)(unsafe.Add(a, uint32(Q)))
	ad = z & -4294967296
	if ad == -523986010112 {
		goto aE
	}
	if ad == -541165879296 {
		v = base.F64_convert_i32_s(base.I32_wrap_i64(z))
		goto f
	}
	if uint64(z) < 18446743528248705024 {
		goto aF
	}
	if ad != -489626271744 {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z))))
	if bj&2048 == 0 {
		goto w
	}
	v = base.F64_convert_i32_u(int32(uint32(bj) >> 16))
f:
	if base.F64_lt(v, float64(0))|base.F64_ge(v, float64(9.007199254740992e+15)) != 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(bi))) = base.I64_trunc_sat_f64_u(v)
aH:
	aq = 1
x:
	m.G0 = R + 16
	if aq != 0 {
		goto j
	}
	p = 0
	goto b
U:
	O = 8637704
	goto V
W:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aa & 2147483647
	goto i
X:
	*(*int64)(unsafe.Add(a, uint32(be))) = 0
	goto aa
Y:
	s = base.F64_reinterpret_i64(y)
aI:
	if base.F64_eq(s, float64(0)) != 0 {
		t = float64(0)
		goto e
	}
	if base.F64_eq(s, s) != 0 {
		goto aJ
	}
	bA = float64(0)
aK:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(s)&9223372036854775807) {
		t = bA
		goto e
	}
	t = base.F64_add(base.F64_trunc(s), float64(0))
	goto e
q:
	bg = 0
	m.StepsLeft = b - 1
	cP = Fn1672(m, l0, O, P+8)
	a = m.M
	b = m.StepsLeft
	if cP == bg {
		ap = bg
		goto r
	}
	dC = *(*float64)(unsafe.Add(a, uint32(P)+8))
	s = dC
	goto aI
aJ:
	bA = s
	goto aK
Z:
	bh = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bh)
	a = m.M
	b = m.StepsLeft
	ap = bh
	goto r
j:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	F = *(*int32)(unsafe.Add(a, uint32(cU)))
	bm = 0
	if base.B2i32(base.B2i32(F == 25454080)|base.B2i32(F == 25454032) == bm)&base.B2i32(F != 25454056) == bm {
		goto aL
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)+16))
	A = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if base.B2i32(F != 25489032)&base.B2i32(F != 25489056) == 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	dt = Fn6185(m, l0, e, A, ax, l)
	a = m.M
	b = m.StepsLeft
	p = dt
	goto b
aB:
	Q = 8637704
	goto aC
aD:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac & 2147483647
	goto j
aE:
	*(*int64)(unsafe.Add(a, uint32(bi))) = 0
	goto aH
aF:
	u = base.F64_reinterpret_i64(z)
aN:
	if base.F64_eq(u, float64(0)) != 0 {
		v = float64(0)
		goto f
	}
	if base.F64_eq(u, u) != 0 {
		goto aO
	}
	bB = float64(0)
aP:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(u)&9223372036854775807) {
		v = bB
		goto f
	}
	v = base.F64_add(base.F64_trunc(u), float64(0))
	goto f
w:
	bk = 0
	m.StepsLeft = b - 1
	cR = Fn1672(m, l0, Q, R+8)
	a = m.M
	b = m.StepsLeft
	if cR == bk {
		aq = bk
		goto x
	}
	dD = *(*float64)(unsafe.Add(a, uint32(R)+8))
	u = dD
	goto aN
aO:
	bB = u
	goto aP
aG:
	bl = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bl)
	a = m.M
	b = m.StepsLeft
	aq = bl
	goto x
aL:
	G = *(*int64)(unsafe.Add(a, uint32(c)+48))
	bD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	cV = m.G0
	f = cV - 32
	m.G0 = f
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+968))
	if cX&-2 == 2 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if bn == 0 {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bn)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(c0)))
	if ar == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bo == 0 {
		bs = 0
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if ar != bp {
		bs = bp
		goto y
	}
k:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(S)
	m.StepsLeft = b - 1
	c1 = Fn6286(m, l0, e, G, bD, f+28, f+27)
	a = m.M
	b = m.StepsLeft
	if c1 == S {
		U = S
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	T = *(*int32)(unsafe.Add(a, uint32(c3)))
	br = 0
	if base.B2i32(base.B2i32(T == 25454080)|base.B2i32(T == 25454032) == br)&base.B2i32(T != 25454056) == br {
		goto aQ
	}
	if T != 25489056 {
		goto z
	}
aR:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	m.StepsLeft = b - 1
	c8 = Fn6288(m, l0, e, base.I32_wrap_i64(G), c6, c7, l)
	a = m.M
	b = m.StepsLeft
	U = c8
l:
	m.G0 = f + 32
	p = U
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	m.StepsLeft = b - 1
	db = Fn10873(m, 8532912, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = db
	base.Wasm_trap_unreachable()
	for {
	}
z:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	da = Fn6184(m, l0, e, base.I32_wrap_i64(G), c9, l)
	a = m.M
	b = m.StepsLeft
	U = da
	goto l
aQ:
	aw = *(*int64)(unsafe.Add(a, uint32(bq+40)))
	if base.B2i32(aw&16 == 0) == 0 {
		goto aR
	}
	if aw&128 == 0 {
		goto z
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	c5 = Fn6287(m, l0, e, base.I32_wrap_i64(G), c4, l)
	a = m.M
	b = m.StepsLeft
	U = c5
	goto l
aM:
	dc = m.G0
	g = dc - 32
	m.G0 = g
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+968))
	if de&-2 == 2 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if bt == 0 {
		goto m
	}
	df = *(*int32)(unsafe.Add(a, uint32(bt)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	as = *(*int32)(unsafe.Add(a, uint32(dh)))
	if as == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bu == 0 {
		by = 0
		goto A
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if as != bv {
		by = bv
		goto A
	}
m:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = V
	*(*uint8)(unsafe.Add(a, uint32(g)+27)) = uint8(V)
	m.StepsLeft = b - 1
	di = Fn6286(m, l0, e, A, ax, g+28, g+27)
	a = m.M
	b = m.StepsLeft
	if di == V {
		X = V
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	dj = *(*int32)(unsafe.Add(a, uint32(bw)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	W = *(*int32)(unsafe.Add(a, uint32(dk)))
	bx = 0
	if base.B2i32(base.B2i32(W == 25454080)|base.B2i32(W == 25454032) == bx)&base.B2i32(W != 25454056) == bx {
		goto aS
	}
	if W != 25489056 {
		goto B
	}
aT:
	dn = *(*int32)(unsafe.Add(a, uint32(g)+28))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(g)+27)))
	m.StepsLeft = b - 1
	dp = Fn6288(m, l0, e, base.I32_wrap_i64(A), dn, do, l)
	a = m.M
	b = m.StepsLeft
	X = dp
n:
	m.G0 = g + 32
	p = X
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	m.StepsLeft = b - 1
	ds = Fn10873(m, 8532912, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = ds
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dq = *(*int32)(unsafe.Add(a, uint32(g)+28))
	m.StepsLeft = b - 1
	dr = Fn6184(m, l0, e, base.I32_wrap_i64(A), dq, l)
	a = m.M
	b = m.StepsLeft
	X = dr
	goto n
aS:
	ay = *(*int64)(unsafe.Add(a, uint32(bw+40)))
	if base.B2i32(ay&16 == 0) == 0 {
		goto aT
	}
	if ay&128 == 0 {
		goto B
	}
	dl = *(*int32)(unsafe.Add(a, uint32(g)+28))
	m.StepsLeft = b - 1
	dm = Fn6287(m, l0, e, base.I32_wrap_i64(A), dl, l)
	a = m.M
	b = m.StepsLeft
	X = dm
	goto n
O:
	Y = 0
	goto g
K:
	dy = 8
	dz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)+8))))
	dA = dz - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(au)+8)), uint32(dA))
	goto L
}
func Fn6166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, bC, j, Z, w, aa, y, ab, ac, z, ad, G, bD, aw, ax, A int64
	var ay int64
	var d, c, n, bE, bF, bG, az, bH, bI, bJ, B, bK, bL, bM, bN, bO int32
	var H, aA, bP, bQ, ae, af, C, aB, aC, bR, bS, bT, bU, bV, aD, I int32
	var ag, aE, bW, bX, bY, aF, bZ, k, b0, aG, aH, D, b1, ah, o, ai int32
	var b2, b3, aI, aJ, b4, b5, b6, b7, b8, b9, aj, aK, ca, h, cb, aL int32
	var ak, aM, cc, J, aN, aO, cd, aP, aQ, aR, aS, aT, ce, cf, cg, aU int32
	var aV, aW, ch, K, ci, cj, aX, aY, ck, cl, al, cm, cn, aZ, am, a0 int32
	var co, a1, a2, a3, cp, l, cq, cr, cs, ct, L, e, a4, cu, x, a5 int32
	var cv, cw, cx, cy, cz, cA, i, an, cB, a6, cC, a7, ao, cD, cE, a8 int32
	var a9, cF, cG, ba, cH, bb, bc, cI, cJ, bd, cK, N, cL, cM, E, cN int32
	var O, be, cO, P, bf, bg, cP, bh, ap, Q, bi, cQ, R, bj, bk, cR int32
	var bl, aq, cS, cT, cU, F, bm, cV, f, cW, cX, bn, cY, cZ, c0, ar int32
	var bo, bp, S, c1, bq, c2, c3, T, br, c4, c5, c6, c7, c8, c9, da int32
	var U, bs, db, dc, g, dd, de, bt, df, dg, dh, as, bu, bv, V, di int32
	var bw, dj, dk, W, bx, dl, dm, dn, do, dp, dq, dr, X, by, ds, dt int32
	var p, du, dv, at, dw, dx, Y, au, dy, dz, dA int32
	var dB, q, bz, r, dC, s, bA, t, dD, u, bB, v float64
	_, _, _ = bI, bL, dy
	av = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	if n != 0 {
		goto C
	}
D:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bC != -506806140923 {
		goto E
	}
	H = l2 + 16
	if l1 == 0 {
		w = av
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(H)))
	if j&-4294967296 == -498216206336 {
		goto F
	}
	if j&-2147483648 == -541165879296 {
		goto G
	}
	Z = j & -4294967296
	if Z == -523986010112 {
		w = av
		goto c
	}
	if Z == -541165879296 {
		r = base.F64_convert_i32_s(base.I32_wrap_i64(j))
		goto d
	}
	if uint64(j) < 18446743528248705024 {
		goto H
	}
	if Z != -489626271744 {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	if aA&2048 == 0 {
		goto o
	}
	r = base.F64_convert_i32_u(int32(uint32(aA) >> 16))
d:
	if base.F64_lt(r, float64(0))|base.F64_ge(r, float64(9.007199254740992e+15)) == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
J:
	Y = 0
g:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au != 0 {
		goto K
	}
L:
	m.G0 = c - -64
	m.StepsLeft = b
	return Y
C:
	bE = 8539366
	bF = 8453647
	bG = d + -52
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bH) <= uint32(az) {
		goto M
	}
N:
	bI = 4
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+4))))
	B = bJ + az*40
	bK = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B))), uint32(bE))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+4)), uint32(bF))
	bL = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+8)), uint32(bG))
	bM = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+32)), uint32(bM))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+24)), uint32(bK))
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bO = bN + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(bO))
	goto D
M:
	m.StepsLeft = b - 1
	Fn5250(m, n)
	a = m.M
	b = m.StepsLeft
	goto N
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8397887
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, c, 1)
	a = m.M
	b = m.StepsLeft
	Y = 0
	goto g
p:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	if at == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(at) | -498216206336
	Y = 1
	goto g
F:
	am = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = am
	a0 = base.I32_wrap_i64(j)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a0
	co = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = co
	a1 = d + -40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = am
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(H+l1<<3)))
	cp = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -28
	l = d + -32
	if a3 != cp {
		goto P
	}
	L = a0
Q:
	e = d + -20
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+4)))
	if cu&48 != 0 {
		N = L
		goto h
	}
	x = L
	a5 = a4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if cw != 25437567 {
		N = x
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x&-1048576)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+672))
	cz = *(*int32)(unsafe.Add(a, uint32(a5)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cy == cA {
		N = x
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if i == 0 {
		goto a
	}
	an = i & -1048576
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if cB != 0 {
		goto a
	}
	a6 = an - -64
	cC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6+int32(uint32(i)>>6)&16380-256)))))
	a7 = int32(uint32(i) >> 3)
	if int32(uint32(cC)>>(uint(a7)%32))&1 != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+32))
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)+8))))
	if cD != 0 {
		goto S
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if cH == 1 {
		goto a
	}
	bb = 1
	bc = a7&131071 + bb
	cI = 0
	cJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6+int32(uint32(bc)>>3)&32764-256)))))
	if int32(uint32(cJ)>>(uint(bc)%32))&bb == cI {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, i)
	a = m.M
	b = m.StepsLeft
a:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+4)))
	if cK&48 == 0 {
		x = i
		a5 = bd
		goto R
	}
	N = i
h:
	cL = *(*int32)(unsafe.Add(a, uint32(N)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	E = *(*int32)(unsafe.Add(a, uint32(cM)))
	if base.B2i32(E == 25454080)|base.B2i32(E == 25454032)|(base.B2i32(E == 25454056)|base.B2i32(E == 25489032))|base.B2i32(E == 25489056) == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	if l1 == 1 {
		goto U
	}
	O = l2 + 24
V:
	aa = *(*int64)(unsafe.Add(a, uint32(O)))
	if aa&-4294967296 == -523986010112 {
		goto i
	}
	if aa&-2147483648 == -541165879296 {
		goto W
	}
	be = d + -16
	cO = m.G0
	P = cO - 16
	m.G0 = P
	y = *(*int64)(unsafe.Add(a, uint32(O)))
	ab = y & -4294967296
	if ab == -523986010112 {
		goto X
	}
	if ab == -541165879296 {
		t = base.F64_convert_i32_s(base.I32_wrap_i64(y))
		goto e
	}
	if uint64(y) < 18446743528248705024 {
		goto Y
	}
	if ab != -489626271744 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(y))))
	if bf&2048 == 0 {
		goto q
	}
	t = base.F64_convert_i32_u(int32(uint32(bf) >> 16))
e:
	if base.F64_lt(t, float64(0))|base.F64_ge(t, float64(9.007199254740992e+15)) != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(be))) = base.I64_trunc_sat_f64_u(t)
aa:
	ap = 1
r:
	m.G0 = P + 16
	if ap != 0 {
		goto i
	}
	p = 0
b:
	du = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(du))) = dv
	at = p
	goto p
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = d + -28
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ae
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = af
	C = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bQ
	aB = d + -20
	aC = *(*int32)(unsafe.Add(a, uint32(H+l1<<3)))
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aC != bR {
		goto ab
	}
	aD = ae
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = d + -16
	if 2147483648 <= uint64(w) {
		goto ad
	}
	I = base.I32_wrap_i64(w)
	if 97 <= uint64(w) {
		goto ae
	}
af:
	aK = d + -8
	ca = m.G0
	h = ca - 16
	m.G0 = h
	cb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cb != 0 {
		J = 9
		goto s
	}
	aL = 1
	if uint32(I) <= uint32(aL) {
		goto ag
	}
	ak = I
ah:
	aM = (0-ak)&7 + ak
	if 103 < uint32(aM) {
		J = 25
		goto s
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aM)>>3))+uint32(_consts[17]))))
	J = cc
s:
	*(*int32)(unsafe.Add(a, uint32(h))) = l0
	aN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aN != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	ch = Fn6081(m, l0, J, 0)
	a = m.M
	b = m.StepsLeft
	K = ch
aj:
	if K != 0 {
		goto ak
	}
	aY = 0
al:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+796))
	if cl != 0 {
		goto am
	}
an:
	m.G0 = h + 16
	al = aY
t:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	aZ = al
ao:
	at = aZ
	goto p
G:
	w = j & 2147483647
	goto c
I:
	w = base.I64_trunc_sat_f64_u(r)
	goto c
H:
	q = base.F64_reinterpret_i64(j)
ap:
	if base.F64_eq(q, float64(0)) != 0 {
		r = float64(0)
		goto d
	}
	if base.F64_eq(q, q) != 0 {
		goto aq
	}
	bz = float64(0)
ar:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(q)&9223372036854775807) {
		r = bz
		goto d
	}
	r = base.F64_add(base.F64_trunc(q), float64(0))
	goto d
o:
	m.StepsLeft = b - 1
	bP = Fn1672(m, l0, H, d+-16)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		goto J
	}
	dB = *(*float64)(unsafe.Add(a, uint32(c)+48))
	q = dB
	goto ap
aq:
	bz = q
	goto ar
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	m.StepsLeft = b - 1
	bS = Fn6852(m, l0, d+-8, 28, aB)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	if bS == 0 {
		aZ = af
		goto ao
	}
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	aD = bV
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
	al = af
	goto t
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	ag = d + -48
	m.StepsLeft = b - 1
	Fn5282(m, d+-40, l0, I, 8637760)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+796))
	if bY != 0 {
		goto as
	}
at:
	if aE == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aE
	goto af
as:
	aF = 0
	bZ = m.G0
	k = bZ - 16
	m.G0 = k
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	aG = *(*int32)(unsafe.Add(a, uint32(b0)+88))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+248))
	*(*int32)(unsafe.Add(a, uint32(aG)+248)) = aF
	if aH == aF {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(ag)))
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+1100))
	if 1 < b1 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(D)+160))
	*(*int32)(unsafe.Add(a, uint32(D)+160)) = ah + 1
	o = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+84))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1304)))
	if b2 != 0 {
		aj = ah
		goto v
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+1100))
	if b3 == 4 {
		aj = ah
		goto v
	}
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(aI)
	aJ = 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o + aJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aH
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	m.StepsLeft = b - 1
	Fn5501(m, b5, o, k+aJ)
	a = m.M
	b = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+160))
	aj = b9 - aI
v:
	*(*int32)(unsafe.Add(a, uint32(D)+160)) = aj
u:
	m.G0 = k + 16
	goto at
au:
	al = 0
	goto t
ag:
	ak = aL
	goto ah
ai:
	aO = 0
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aP = 4
	m.StepsLeft = b - 1
	aQ = Fn5881(m, l0, 25493792, cd, aN, aP, aO)
	a = m.M
	b = m.StepsLeft
	aR = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aQ
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + aP
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aS
	if aQ != 0 {
		goto av
	}
	aU = aO
	aV = aS
	aW = aR
aw:
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	K = aU
	goto aj
av:
	aT = 0
	m.StepsLeft = b - 1
	ce = Fn1633(m, l0, (J+2)&255, aT, h+12, aT)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aU = ce
	aV = cg
	aW = cf
	goto aw
ak:
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.StepsLeft = b - 1
	cj = Fn5318(m, K, l0, ci, 0, I, 1)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		goto ax
	}
	aX = 0
ay:
	aY = aX
	goto al
ax:
	aX = K
	goto ay
am:
	m.StepsLeft = b - 1
	Fn5496(m, h)
	a = m.M
	b = m.StepsLeft
	goto an
P:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
	m.StepsLeft = b - 1
	cq = Fn6852(m, l0, d+-8, 28, l)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	if cq == 0 {
		p = a2
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+44))
	L = ct
	goto Q
S:
	cE = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a8 = 7
	a9 = i & a8
	if a9 == a8 {
		goto az
	}
	ba = a9
aA:
	m.StepsLeft = b - 1
	Fn3508(m, cE, i&-8, ba)
	a = m.M
	b = m.StepsLeft
	goto a
az:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF<<2)+uint32(_consts[9])))
	ba = cG
	goto aA
T:
	m.StepsLeft = b - 1
	cN = Fn6068(m, l0, e, l)
	a = m.M
	b = m.StepsLeft
	p = cN
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -1
	if uint32(l1) <= 2 {
		goto aB
	}
	Q = l2 + 32
aC:
	ac = *(*int64)(unsafe.Add(a, uint32(Q)))
	if ac&-4294967296 == -523986010112 {
		goto j
	}
	if ac&-2147483648 == -541165879296 {
		goto aD
	}
	bi = d + -48
	cQ = m.G0
	R = cQ - 16
	m.G0 = R
	z = *(*int64)(unsafe.Add(a, uint32(Q)))
	ad = z & -4294967296
	if ad == -523986010112 {
		goto aE
	}
	if ad == -541165879296 {
		v = base.F64_convert_i32_s(base.I32_wrap_i64(z))
		goto f
	}
	if uint64(z) < 18446743528248705024 {
		goto aF
	}
	if ad != -489626271744 {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z))))
	if bj&2048 == 0 {
		goto w
	}
	v = base.F64_convert_i32_u(int32(uint32(bj) >> 16))
f:
	if base.F64_lt(v, float64(0))|base.F64_ge(v, float64(9.007199254740992e+15)) != 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(bi))) = base.I64_trunc_sat_f64_u(v)
aH:
	aq = 1
x:
	m.G0 = R + 16
	if aq != 0 {
		goto j
	}
	p = 0
	goto b
U:
	O = 8637704
	goto V
W:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aa & 2147483647
	goto i
X:
	*(*int64)(unsafe.Add(a, uint32(be))) = 0
	goto aa
Y:
	s = base.F64_reinterpret_i64(y)
aI:
	if base.F64_eq(s, float64(0)) != 0 {
		t = float64(0)
		goto e
	}
	if base.F64_eq(s, s) != 0 {
		goto aJ
	}
	bA = float64(0)
aK:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(s)&9223372036854775807) {
		t = bA
		goto e
	}
	t = base.F64_add(base.F64_trunc(s), float64(0))
	goto e
q:
	bg = 0
	m.StepsLeft = b - 1
	cP = Fn1672(m, l0, O, P+8)
	a = m.M
	b = m.StepsLeft
	if cP == bg {
		ap = bg
		goto r
	}
	dC = *(*float64)(unsafe.Add(a, uint32(P)+8))
	s = dC
	goto aI
aJ:
	bA = s
	goto aK
Z:
	bh = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bh)
	a = m.M
	b = m.StepsLeft
	ap = bh
	goto r
j:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	F = *(*int32)(unsafe.Add(a, uint32(cU)))
	bm = 0
	if base.B2i32(base.B2i32(F == 25454080)|base.B2i32(F == 25454032) == bm)&base.B2i32(F != 25454056) == bm {
		goto aL
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)+16))
	A = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if base.B2i32(F != 25489032)&base.B2i32(F != 25489056) == 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	dt = Fn6169(m, l0, e, A, ax, l)
	a = m.M
	b = m.StepsLeft
	p = dt
	goto b
aB:
	Q = 8637704
	goto aC
aD:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac & 2147483647
	goto j
aE:
	*(*int64)(unsafe.Add(a, uint32(bi))) = 0
	goto aH
aF:
	u = base.F64_reinterpret_i64(z)
aN:
	if base.F64_eq(u, float64(0)) != 0 {
		v = float64(0)
		goto f
	}
	if base.F64_eq(u, u) != 0 {
		goto aO
	}
	bB = float64(0)
aP:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(u)&9223372036854775807) {
		v = bB
		goto f
	}
	v = base.F64_add(base.F64_trunc(u), float64(0))
	goto f
w:
	bk = 0
	m.StepsLeft = b - 1
	cR = Fn1672(m, l0, Q, R+8)
	a = m.M
	b = m.StepsLeft
	if cR == bk {
		aq = bk
		goto x
	}
	dD = *(*float64)(unsafe.Add(a, uint32(R)+8))
	u = dD
	goto aN
aO:
	bB = u
	goto aP
aG:
	bl = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bl)
	a = m.M
	b = m.StepsLeft
	aq = bl
	goto x
aL:
	G = *(*int64)(unsafe.Add(a, uint32(c)+48))
	bD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	cV = m.G0
	f = cV - 32
	m.G0 = f
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+968))
	if cX&-2 == 2 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if bn == 0 {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bn)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(c0)))
	if ar == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bo == 0 {
		bs = 0
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if ar != bp {
		bs = bp
		goto y
	}
k:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(S)
	m.StepsLeft = b - 1
	c1 = Fn6265(m, l0, e, G, bD, f+28, f+27)
	a = m.M
	b = m.StepsLeft
	if c1 == S {
		U = S
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	T = *(*int32)(unsafe.Add(a, uint32(c3)))
	br = 0
	if base.B2i32(base.B2i32(T == 25454080)|base.B2i32(T == 25454032) == br)&base.B2i32(T != 25454056) == br {
		goto aQ
	}
	if T != 25489056 {
		goto z
	}
aR:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	m.StepsLeft = b - 1
	c8 = Fn6267(m, l0, e, base.I32_wrap_i64(G), c6, c7, l)
	a = m.M
	b = m.StepsLeft
	U = c8
l:
	m.G0 = f + 32
	p = U
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	m.StepsLeft = b - 1
	db = Fn10873(m, 8532912, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = db
	base.Wasm_trap_unreachable()
	for {
	}
z:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	da = Fn6168(m, l0, e, base.I32_wrap_i64(G), c9, l)
	a = m.M
	b = m.StepsLeft
	U = da
	goto l
aQ:
	aw = *(*int64)(unsafe.Add(a, uint32(bq+40)))
	if base.B2i32(aw&16 == 0) == 0 {
		goto aR
	}
	if aw&128 == 0 {
		goto z
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	c5 = Fn6266(m, l0, e, base.I32_wrap_i64(G), c4, l)
	a = m.M
	b = m.StepsLeft
	U = c5
	goto l
aM:
	dc = m.G0
	g = dc - 32
	m.G0 = g
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+968))
	if de&-2 == 2 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if bt == 0 {
		goto m
	}
	df = *(*int32)(unsafe.Add(a, uint32(bt)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	as = *(*int32)(unsafe.Add(a, uint32(dh)))
	if as == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bu == 0 {
		by = 0
		goto A
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if as != bv {
		by = bv
		goto A
	}
m:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = V
	*(*uint8)(unsafe.Add(a, uint32(g)+27)) = uint8(V)
	m.StepsLeft = b - 1
	di = Fn6265(m, l0, e, A, ax, g+28, g+27)
	a = m.M
	b = m.StepsLeft
	if di == V {
		X = V
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	dj = *(*int32)(unsafe.Add(a, uint32(bw)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	W = *(*int32)(unsafe.Add(a, uint32(dk)))
	bx = 0
	if base.B2i32(base.B2i32(W == 25454080)|base.B2i32(W == 25454032) == bx)&base.B2i32(W != 25454056) == bx {
		goto aS
	}
	if W != 25489056 {
		goto B
	}
aT:
	dn = *(*int32)(unsafe.Add(a, uint32(g)+28))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(g)+27)))
	m.StepsLeft = b - 1
	dp = Fn6267(m, l0, e, base.I32_wrap_i64(A), dn, do, l)
	a = m.M
	b = m.StepsLeft
	X = dp
n:
	m.G0 = g + 32
	p = X
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	m.StepsLeft = b - 1
	ds = Fn10873(m, 8532912, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = ds
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dq = *(*int32)(unsafe.Add(a, uint32(g)+28))
	m.StepsLeft = b - 1
	dr = Fn6168(m, l0, e, base.I32_wrap_i64(A), dq, l)
	a = m.M
	b = m.StepsLeft
	X = dr
	goto n
aS:
	ay = *(*int64)(unsafe.Add(a, uint32(bw+40)))
	if base.B2i32(ay&16 == 0) == 0 {
		goto aT
	}
	if ay&128 == 0 {
		goto B
	}
	dl = *(*int32)(unsafe.Add(a, uint32(g)+28))
	m.StepsLeft = b - 1
	dm = Fn6266(m, l0, e, base.I32_wrap_i64(A), dl, l)
	a = m.M
	b = m.StepsLeft
	X = dm
	goto n
O:
	Y = 0
	goto g
K:
	dy = 8
	dz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)+8))))
	dA = dz - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(au)+8)), uint32(dA))
	goto L
}
func Fn6167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, bC, j, Z, w, aa, y, ab, ac, z, ad, G, bD, aw, ax, A int64
	var ay int64
	var d, c, n, bE, bF, bG, az, bH, bI, bJ, B, bK, bL, bM, bN, bO int32
	var H, aA, bP, bQ, ae, af, C, aB, aC, bR, bS, bT, bU, bV, aD, I int32
	var ag, aE, bW, bX, bY, aF, bZ, k, b0, aG, aH, D, b1, ah, o, ai int32
	var b2, b3, aI, aJ, b4, b5, b6, b7, b8, b9, aj, aK, ca, h, cb, aL int32
	var ak, aM, cc, J, aN, aO, cd, aP, aQ, aR, aS, aT, ce, cf, cg, aU int32
	var aV, aW, ch, K, ci, cj, aX, aY, ck, cl, al, cm, cn, aZ, am, a0 int32
	var co, a1, a2, a3, cp, l, cq, cr, cs, ct, L, e, a4, cu, x, a5 int32
	var cv, cw, cx, cy, cz, cA, i, an, cB, a6, cC, a7, ao, cD, cE, a8 int32
	var a9, cF, cG, ba, cH, bb, bc, cI, cJ, bd, cK, N, cL, cM, E, cN int32
	var O, be, cO, P, bf, bg, cP, bh, ap, Q, bi, cQ, R, bj, bk, cR int32
	var bl, aq, cS, cT, cU, F, bm, cV, f, cW, cX, bn, cY, cZ, c0, ar int32
	var bo, bp, S, c1, bq, c2, c3, T, br, c4, c5, c6, c7, c8, c9, da int32
	var U, bs, db, dc, g, dd, de, bt, df, dg, dh, as, bu, bv, V, di int32
	var bw, dj, dk, W, bx, dl, dm, dn, do, dp, dq, dr, X, by, ds, dt int32
	var p, du, dv, at, dw, dx, Y, au, dy, dz, dA int32
	var dB, q, bz, r, dC, s, bA, t, dD, u, bB, v float64
	_, _, _ = bI, bL, dy
	av = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	if n != 0 {
		goto C
	}
D:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bC != -506806140923 {
		goto E
	}
	H = l2 + 16
	if l1 == 0 {
		w = av
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(H)))
	if j&-4294967296 == -498216206336 {
		goto F
	}
	if j&-2147483648 == -541165879296 {
		goto G
	}
	Z = j & -4294967296
	if Z == -523986010112 {
		w = av
		goto c
	}
	if Z == -541165879296 {
		r = base.F64_convert_i32_s(base.I32_wrap_i64(j))
		goto d
	}
	if uint64(j) < 18446743528248705024 {
		goto H
	}
	if Z != -489626271744 {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	if aA&2048 == 0 {
		goto o
	}
	r = base.F64_convert_i32_u(int32(uint32(aA) >> 16))
d:
	if base.F64_lt(r, float64(0))|base.F64_ge(r, float64(9.007199254740992e+15)) == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
J:
	Y = 0
g:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au != 0 {
		goto K
	}
L:
	m.G0 = c - -64
	m.StepsLeft = b
	return Y
C:
	bE = 8539366
	bF = 8453647
	bG = d + -52
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bH) <= uint32(az) {
		goto M
	}
N:
	bI = 4
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+4))))
	B = bJ + az*40
	bK = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B))), uint32(bE))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+4)), uint32(bF))
	bL = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+8)), uint32(bG))
	bM = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+32)), uint32(bM))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+24)), uint32(bK))
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	bO = bN + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+8)), uint32(bO))
	goto D
M:
	m.StepsLeft = b - 1
	Fn5250(m, n)
	a = m.M
	b = m.StepsLeft
	goto N
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8397887
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, c, 1)
	a = m.M
	b = m.StepsLeft
	Y = 0
	goto g
p:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	if at == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(at) | -498216206336
	Y = 1
	goto g
F:
	am = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = am
	a0 = base.I32_wrap_i64(j)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a0
	co = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = co
	a1 = d + -40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = am
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(H+l1<<3)))
	cp = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -28
	l = d + -32
	if a3 != cp {
		goto P
	}
	L = a0
Q:
	e = d + -20
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+4)))
	if cu&48 != 0 {
		N = L
		goto h
	}
	x = L
	a5 = a4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if cw != 25437567 {
		N = x
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x&-1048576)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+672))
	cz = *(*int32)(unsafe.Add(a, uint32(a5)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cy == cA {
		N = x
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if i == 0 {
		goto a
	}
	an = i & -1048576
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if cB != 0 {
		goto a
	}
	a6 = an - -64
	cC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6+int32(uint32(i)>>6)&16380-256)))))
	a7 = int32(uint32(i) >> 3)
	if int32(uint32(cC)>>(uint(a7)%32))&1 != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+32))
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)+8))))
	if cD != 0 {
		goto S
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if cH == 1 {
		goto a
	}
	bb = 1
	bc = a7&131071 + bb
	cI = 0
	cJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a6+int32(uint32(bc)>>3)&32764-256)))))
	if int32(uint32(cJ)>>(uint(bc)%32))&bb == cI {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, i)
	a = m.M
	b = m.StepsLeft
a:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+4)))
	if cK&48 == 0 {
		x = i
		a5 = bd
		goto R
	}
	N = i
h:
	cL = *(*int32)(unsafe.Add(a, uint32(N)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	E = *(*int32)(unsafe.Add(a, uint32(cM)))
	if base.B2i32(E == 25454080)|base.B2i32(E == 25454032)|(base.B2i32(E == 25454056)|base.B2i32(E == 25489032))|base.B2i32(E == 25489056) == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	if l1 == 1 {
		goto U
	}
	O = l2 + 24
V:
	aa = *(*int64)(unsafe.Add(a, uint32(O)))
	if aa&-4294967296 == -523986010112 {
		goto i
	}
	if aa&-2147483648 == -541165879296 {
		goto W
	}
	be = d + -16
	cO = m.G0
	P = cO - 16
	m.G0 = P
	y = *(*int64)(unsafe.Add(a, uint32(O)))
	ab = y & -4294967296
	if ab == -523986010112 {
		goto X
	}
	if ab == -541165879296 {
		t = base.F64_convert_i32_s(base.I32_wrap_i64(y))
		goto e
	}
	if uint64(y) < 18446743528248705024 {
		goto Y
	}
	if ab != -489626271744 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(y))))
	if bf&2048 == 0 {
		goto q
	}
	t = base.F64_convert_i32_u(int32(uint32(bf) >> 16))
e:
	if base.F64_lt(t, float64(0))|base.F64_ge(t, float64(9.007199254740992e+15)) != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(be))) = base.I64_trunc_sat_f64_u(t)
aa:
	ap = 1
r:
	m.G0 = P + 16
	if ap != 0 {
		goto i
	}
	p = 0
b:
	du = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(du))) = dv
	at = p
	goto p
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = d + -28
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ae
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = af
	C = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bQ
	aB = d + -20
	aC = *(*int32)(unsafe.Add(a, uint32(H+l1<<3)))
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aC != bR {
		goto ab
	}
	aD = ae
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = d + -16
	if 2147483648 <= uint64(w) {
		goto ad
	}
	I = base.I32_wrap_i64(w)
	if 97 <= uint64(w) {
		goto ae
	}
af:
	aK = d + -8
	ca = m.G0
	h = ca - 16
	m.G0 = h
	cb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cb != 0 {
		J = 9
		goto s
	}
	aL = 1
	if uint32(I) <= uint32(aL) {
		goto ag
	}
	ak = I
ah:
	aM = (0-ak)&7 + ak
	if 103 < uint32(aM) {
		J = 25
		goto s
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aM)>>3))+uint32(_consts[17]))))
	J = cc
s:
	*(*int32)(unsafe.Add(a, uint32(h))) = l0
	aN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aN != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	ch = Fn6082(m, l0, J, 0)
	a = m.M
	b = m.StepsLeft
	K = ch
aj:
	if K != 0 {
		goto ak
	}
	aY = 0
al:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+796))
	if cl != 0 {
		goto am
	}
an:
	m.G0 = h + 16
	al = aY
t:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	aZ = al
ao:
	at = aZ
	goto p
G:
	w = j & 2147483647
	goto c
I:
	w = base.I64_trunc_sat_f64_u(r)
	goto c
H:
	q = base.F64_reinterpret_i64(j)
ap:
	if base.F64_eq(q, float64(0)) != 0 {
		r = float64(0)
		goto d
	}
	if base.F64_eq(q, q) != 0 {
		goto aq
	}
	bz = float64(0)
ar:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(q)&9223372036854775807) {
		r = bz
		goto d
	}
	r = base.F64_add(base.F64_trunc(q), float64(0))
	goto d
o:
	m.StepsLeft = b - 1
	bP = Fn1672(m, l0, H, d+-16)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		goto J
	}
	dB = *(*float64)(unsafe.Add(a, uint32(c)+48))
	q = dB
	goto ap
aq:
	bz = q
	goto ar
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	m.StepsLeft = b - 1
	bS = Fn6852(m, l0, d+-8, 29, aB)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	if bS == 0 {
		aZ = af
		goto ao
	}
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	aD = bV
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
	al = af
	goto t
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	ag = d + -48
	m.StepsLeft = b - 1
	Fn5282(m, d+-40, l0, I, 8637760)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+796))
	if bY != 0 {
		goto as
	}
at:
	if aE == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aE
	goto af
as:
	aF = 0
	bZ = m.G0
	k = bZ - 16
	m.G0 = k
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	aG = *(*int32)(unsafe.Add(a, uint32(b0)+88))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+248))
	*(*int32)(unsafe.Add(a, uint32(aG)+248)) = aF
	if aH == aF {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(ag)))
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+1100))
	if 1 < b1 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(D)+160))
	*(*int32)(unsafe.Add(a, uint32(D)+160)) = ah + 1
	o = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+84))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1304)))
	if b2 != 0 {
		aj = ah
		goto v
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+1100))
	if b3 == 4 {
		aj = ah
		goto v
	}
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(aI)
	aJ = 12
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o + aJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aH
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k + 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	m.StepsLeft = b - 1
	Fn5501(m, b5, o, k+aJ)
	a = m.M
	b = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+1304)) = uint8(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+160))
	aj = b9 - aI
v:
	*(*int32)(unsafe.Add(a, uint32(D)+160)) = aj
u:
	m.G0 = k + 16
	goto at
au:
	al = 0
	goto t
ag:
	ak = aL
	goto ah
ai:
	aO = 0
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aP = 4
	m.StepsLeft = b - 1
	aQ = Fn5881(m, l0, 25493816, cd, aN, aP, aO)
	a = m.M
	b = m.StepsLeft
	aR = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aQ
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + aP
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aS
	if aQ != 0 {
		goto av
	}
	aU = aO
	aV = aS
	aW = aR
aw:
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	K = aU
	goto aj
av:
	aT = 0
	m.StepsLeft = b - 1
	ce = Fn1633(m, l0, (J+2)&255, aT, h+12, aT)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aU = ce
	aV = cg
	aW = cf
	goto aw
ak:
	ci = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.StepsLeft = b - 1
	cj = Fn5318(m, K, l0, ci, 0, I, 1)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		goto ax
	}
	aX = 0
ay:
	aY = aX
	goto al
ax:
	aX = K
	goto ay
am:
	m.StepsLeft = b - 1
	Fn5496(m, h)
	a = m.M
	b = m.StepsLeft
	goto an
P:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
	m.StepsLeft = b - 1
	cq = Fn6852(m, l0, d+-8, 29, l)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	if cq == 0 {
		p = a2
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+44))
	L = ct
	goto Q
S:
	cE = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a8 = 7
	a9 = i & a8
	if a9 == a8 {
		goto az
	}
	ba = a9
aA:
	m.StepsLeft = b - 1
	Fn3508(m, cE, i&-8, ba)
	a = m.M
	b = m.StepsLeft
	goto a
az:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF<<2)+uint32(_consts[9])))
	ba = cG
	goto aA
T:
	m.StepsLeft = b - 1
	cN = Fn6057(m, l0, e, l)
	a = m.M
	b = m.StepsLeft
	p = cN
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -1
	if uint32(l1) <= 2 {
		goto aB
	}
	Q = l2 + 32
aC:
	ac = *(*int64)(unsafe.Add(a, uint32(Q)))
	if ac&-4294967296 == -523986010112 {
		goto j
	}
	if ac&-2147483648 == -541165879296 {
		goto aD
	}
	bi = d + -48
	cQ = m.G0
	R = cQ - 16
	m.G0 = R
	z = *(*int64)(unsafe.Add(a, uint32(Q)))
	ad = z & -4294967296
	if ad == -523986010112 {
		goto aE
	}
	if ad == -541165879296 {
		v = base.F64_convert_i32_s(base.I32_wrap_i64(z))
		goto f
	}
	if uint64(z) < 18446743528248705024 {
		goto aF
	}
	if ad != -489626271744 {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(z))))
	if bj&2048 == 0 {
		goto w
	}
	v = base.F64_convert_i32_u(int32(uint32(bj) >> 16))
f:
	if base.F64_lt(v, float64(0))|base.F64_ge(v, float64(9.007199254740992e+15)) != 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(bi))) = base.I64_trunc_sat_f64_u(v)
aH:
	aq = 1
x:
	m.G0 = R + 16
	if aq != 0 {
		goto j
	}
	p = 0
	goto b
U:
	O = 8637704
	goto V
W:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aa & 2147483647
	goto i
X:
	*(*int64)(unsafe.Add(a, uint32(be))) = 0
	goto aa
Y:
	s = base.F64_reinterpret_i64(y)
aI:
	if base.F64_eq(s, float64(0)) != 0 {
		t = float64(0)
		goto e
	}
	if base.F64_eq(s, s) != 0 {
		goto aJ
	}
	bA = float64(0)
aK:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(s)&9223372036854775807) {
		t = bA
		goto e
	}
	t = base.F64_add(base.F64_trunc(s), float64(0))
	goto e
q:
	bg = 0
	m.StepsLeft = b - 1
	cP = Fn1672(m, l0, O, P+8)
	a = m.M
	b = m.StepsLeft
	if cP == bg {
		ap = bg
		goto r
	}
	dC = *(*float64)(unsafe.Add(a, uint32(P)+8))
	s = dC
	goto aI
aJ:
	bA = s
	goto aK
Z:
	bh = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bh)
	a = m.M
	b = m.StepsLeft
	ap = bh
	goto r
j:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	F = *(*int32)(unsafe.Add(a, uint32(cU)))
	bm = 0
	if base.B2i32(base.B2i32(F == 25454080)|base.B2i32(F == 25454032) == bm)&base.B2i32(F != 25454056) == bm {
		goto aL
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)+16))
	A = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if base.B2i32(F != 25489032)&base.B2i32(F != 25489056) == 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	dt = Fn6171(m, l0, e, A, ax, l)
	a = m.M
	b = m.StepsLeft
	p = dt
	goto b
aB:
	Q = 8637704
	goto aC
aD:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac & 2147483647
	goto j
aE:
	*(*int64)(unsafe.Add(a, uint32(bi))) = 0
	goto aH
aF:
	u = base.F64_reinterpret_i64(z)
aN:
	if base.F64_eq(u, float64(0)) != 0 {
		v = float64(0)
		goto f
	}
	if base.F64_eq(u, u) != 0 {
		goto aO
	}
	bB = float64(0)
aP:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(u)&9223372036854775807) {
		v = bB
		goto f
	}
	v = base.F64_add(base.F64_trunc(u), float64(0))
	goto f
w:
	bk = 0
	m.StepsLeft = b - 1
	cR = Fn1672(m, l0, Q, R+8)
	a = m.M
	b = m.StepsLeft
	if cR == bk {
		aq = bk
		goto x
	}
	dD = *(*float64)(unsafe.Add(a, uint32(R)+8))
	u = dD
	goto aN
aO:
	bB = u
	goto aP
aG:
	bl = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, bl)
	a = m.M
	b = m.StepsLeft
	aq = bl
	goto x
aL:
	G = *(*int64)(unsafe.Add(a, uint32(c)+48))
	bD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	cV = m.G0
	f = cV - 32
	m.G0 = f
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+968))
	if cX&-2 == 2 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if bn == 0 {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bn)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(c0)))
	if ar == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bo == 0 {
		bs = 0
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if ar != bp {
		bs = bp
		goto y
	}
k:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(S)
	m.StepsLeft = b - 1
	c1 = Fn6300(m, l0, e, G, bD, f+28, f+27)
	a = m.M
	b = m.StepsLeft
	if c1 == S {
		U = S
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	T = *(*int32)(unsafe.Add(a, uint32(c3)))
	br = 0
	if base.B2i32(base.B2i32(T == 25454080)|base.B2i32(T == 25454032) == br)&base.B2i32(T != 25454056) == br {
		goto aQ
	}
	if T != 25489056 {
		goto z
	}
aR:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	m.StepsLeft = b - 1
	c8 = Fn6302(m, l0, e, base.I32_wrap_i64(G), c6, c7, l)
	a = m.M
	b = m.StepsLeft
	U = c8
l:
	m.G0 = f + 32
	p = U
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	m.StepsLeft = b - 1
	db = Fn10873(m, 8532912, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = db
	base.Wasm_trap_unreachable()
	for {
	}
z:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	da = Fn6170(m, l0, e, base.I32_wrap_i64(G), c9, l)
	a = m.M
	b = m.StepsLeft
	U = da
	goto l
aQ:
	aw = *(*int64)(unsafe.Add(a, uint32(bq+40)))
	if base.B2i32(aw&16 == 0) == 0 {
		goto aR
	}
	if aw&128 == 0 {
		goto z
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	c5 = Fn6301(m, l0, e, base.I32_wrap_i64(G), c4, l)
	a = m.M
	b = m.StepsLeft
	U = c5
	goto l
aM:
	dc = m.G0
	g = dc - 32
	m.G0 = g
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+968))
	if de&-2 == 2 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if bt == 0 {
		goto m
	}
	df = *(*int32)(unsafe.Add(a, uint32(bt)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	as = *(*int32)(unsafe.Add(a, uint32(dh)))
	if as == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bu == 0 {
		by = 0
		goto A
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if as != bv {
		by = bv
		goto A
	}
m:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = V
	*(*uint8)(unsafe.Add(a, uint32(g)+27)) = uint8(V)
	m.StepsLeft = b - 1
	di = Fn6300(m, l0, e, A, ax, g+28, g+27)
	a = m.M
	b = m.StepsLeft
	if di == V {
		X = V
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	dj = *(*int32)(unsafe.Add(a, uint32(bw)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	W = *(*int32)(unsafe.Add(a, uint32(dk)))
	bx = 0
	if base.B2i32(base.B2i32(W == 25454080)|base.B2i32(W == 25454032) == bx)&base.B2i32(W != 25454056) == bx {
		goto aS
	}
	if W != 25489056 {
		goto B
	}
aT:
	dn = *(*int32)(unsafe.Add(a, uint32(g)+28))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(g)+27)))
	m.StepsLeft = b - 1
	dp = Fn6302(m, l0, e, base.I32_wrap_i64(A), dn, do, l)
	a = m.M
	b = m.StepsLeft
	X = dp
n:
	m.G0 = g + 32
	p = X
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	m.StepsLeft = b - 1
	ds = Fn10873(m, 8532912, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = ds
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dq = *(*int32)(unsafe.Add(a, uint32(g)+28))
	m.StepsLeft = b - 1
	dr = Fn6170(m, l0, e, base.I32_wrap_i64(A), dq, l)
	a = m.M
	b = m.StepsLeft
	X = dr
	goto n
aS:
	ay = *(*int64)(unsafe.Add(a, uint32(bw+40)))
	if base.B2i32(ay&16 == 0) == 0 {
		goto aT
	}
	if ay&128 == 0 {
		goto B
	}
	dl = *(*int32)(unsafe.Add(a, uint32(g)+28))
	m.StepsLeft = b - 1
	dm = Fn6301(m, l0, e, base.I32_wrap_i64(A), dl, l)
	a = m.M
	b = m.StepsLeft
	X = dm
	goto n
O:
	Y = 0
	goto g
K:
	dy = 8
	dz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)+8))))
	dA = dz - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(au)+8)), uint32(dA))
	goto L
}
func Fn6518(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, d, A, d3, d4, d5, aG, d6, d7, d8, bT, d9, ea, V, w int32
	var eb, aH, ec, bU, aI, bV, ed, aJ, ee, ef, eg, bW, bX, bY, eh, bZ int32
	var b0, b1, b2, ei, W, b3, b4, ej, b5, p, b6, b7, b8, B, G, X int32
	var ek, el, em, b9, Y, en, Z, aK, H, x, aa, eo, ep, aL, aM, eq int32
	var er, ab, es, ac, et, ad, aN, C, ae, eu, aO, aP, ca, cb, aQ, cc int32
	var cd, af, ev, ew, ex, ey, ez, eA, eB, eC, I, ag, J, ah, eD, eE int32
	var ce, eF, cf, n, eG, eH, aR, eI, cg, aS, ch, eJ, ci, eK, eL, cj int32
	var q, eM, eN, eO, eP, eQ, eR, j, aT, aU, eS, eT, eU, eV, ck, cl int32
	var ai, eW, eX, aj, eY, eZ, cm, cn, aV, e0, e1, co, e2, aW, e3, e4 int32
	var e5, cp, aX, cq, e6, e7, K, t, e8, aY, e9, cr, aZ, cs, fa, a0 int32
	var fb, fc, fd, fe, ff, fg, ak, fh, ct, a1, fi, fj, cu, fk, cv, a2 int32
	var cw, fl, cx, cy, cz, fm, fn, a3, cA, a4, fo, fp, fq, a5, fr, fs int32
	var al, ft, fu, cB, fv, fw, L, a6, fx, fy, cC, a7, cD, fz, cE, fA int32
	var cF, g, fB, cG, am, k, a8, a9, fC, fD, fE, fF, cH, cI, an, fG int32
	var fH, ao, fI, fJ, cJ, cK, ba, fK, fL, cL, fM, bb, fN, fO, fP, cM int32
	var bc, cN, fQ, fR, N, u, fS, bd, fT, cO, be, cP, fU, bf, fV, fW int32
	var fX, fY, fZ, f0, ap, f1, cQ, bg, f2, f3, cR, f4, cS, bh, cT, f5 int32
	var cU, cV, cW, f6, f7, bi, cX, bj, f8, f9, ga, bk, gb, gc, aq, gd int32
	var ge, cY, gf, gg, O, bl, gh, gi, cZ, bm, c0, gj, c1, gk, c2, h int32
	var gl, ar, l, bn, bo, gm, gn, gp, gq, c3, c4, as, gr, gs, at, gt int32
	var gu, c5, c6, bp, gv, gw, c7, gx, bq, gy, gz, gA, c8, br, c9, gB int32
	var gC, P, v, gD, bs, gE, da, bt, db, gF, bu, gG, gH, gI, gJ, gK int32
	var gL, au, gM, dc, bv, gN, gO, dd, gP, de, bw, df, gQ, dg, dh, di int32
	var gR, gS, bx, dj, by, gT, gU, gV, bz, gW, gX, av, gY, gZ, dk, g0 int32
	var g1, Q, bA, g2, g3, dl, bB, dm, g4, dn, g5, do, i, g6, R, dp int32
	var g7, dq, bC, g8, g9, dr, ha, ds, bD, dt, hb, du, dv, dw, hc, hd int32
	var dx, he, hf, hg, hh, dy, hi, hj, dz, hk, dA, r, dB, dC, dD, D int32
	var S, aw, hl, hm, hn, dE, ax, ho, ay, bE, T, y, az, hp, hq, bF int32
	var bG, hr, hs, aA, ht, aB, hu, aC, bH, E, aD, hv, bI, bJ, dF, dG int32
	var bK, dH, dI, aE, hw, hx, hy, hz, hA, hB, hC, dJ, hD, dK, hE, hF int32
	var bL, bM, aF, hG, hH, dL, hI, s, dM, bN, hJ, hK, dN, hL, dO, bO int32
	var dP, hM, hN, dQ, hO, dR, hP, dS, o, dT, hQ, hR, U, f, dU, F int32
	var dV, hS, hT, dW, bP, bQ, bR, dX, hU, hV, hW, hX, hY, hZ, h0, h1 int32
	var h2, h3, h4, h5, h6, h7, z, h8, h9, dY int32
	var dZ, ia, ib, ic, d0, id, d1, ie, d2, ig, ih, ii, bS int64
	_, _, _, _, _, _, _, _ = em, eq, er, eu, hn, hr, hs, hv
	e = m.G0
	c = e + -64
	m.G0 = c
	d = l1 & -4
	A = l1 & 3
	switch A {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aG = d5
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 12
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -60
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d6
	V = aG
	w = 0
I:
	dZ = *(*int64)(unsafe.Add(a, uint32(V+40)))
	if base.B2i32(dZ&-4294967296 == -523986010112)|base.B2i32(dZ&4294967295 == 0) != 0 {
		goto d
	}
	ia = *(*int64)(unsafe.Add(a, uint32(V+16)))
	if ia&6656 != 512 {
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(V+32)))
	aH = *(*int32)(unsafe.Add(a, uint32(eb)+48))
	if aH == 0 {
		goto s
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aH)))
	if ec == 0 {
		goto s
	}
	bU = aH + 8
	if bU != 0 {
		goto J
	}
	aI = 4
K:
	if aI != 0 {
		goto L
	}
	bV = 4
M:
	ed = *(*int32)(unsafe.Add(a, uint32(bV)))
	aJ = ed & -8
	if aJ == 0 {
		goto d
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+4)))
	if uint32((ee-7)&255) < 254 {
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if ef == 0 {
		goto d
	}
	switch A {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ei
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -12
	W = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e + -60
	b3 = e + -4
	if A != 2 {
		goto P
	}
	I = W
	ag = d + 28
	J = b3
	ah = e + -12
o:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = I
	eD = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eD
	*(*int32)(unsafe.Add(a, uint32(I))) = e + -24
	if w != 0 {
		goto Q
	}
	ce = 0
R:
	eF = m.G0
	cf = 32
	n = eF - cf
	m.G0 = n
	eG = *(*int32)(unsafe.Add(a, uint32(J)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+cf)))
	aR = *(*int32)(unsafe.Add(a, uint32(eH)+48))
	if aR == 0 {
		goto t
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if eI == 0 {
		goto t
	}
	cg = aR + 8
	if cg != 0 {
		goto S
	}
	aS = 4
T:
	if aS != 0 {
		goto U
	}
	ch = 4
V:
	eJ = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = l0 + 8
	ci = eJ & -8
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+4)))
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n + 20
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = eL
	if uint32((eK-5)&255) < 2 {
		goto W
	}
	cj = 0
X:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = cj
	m.StepsLeft = b - 1
	q = Fn6491(m, l0, n+28, e+-16, ce, w)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto Y
	}
Z:
	eM = *(*int32)(unsafe.Add(a, uint32(n)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eN
	m.G0 = n + 32
	eO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eR
	if q == 0 {
		z = 0
		goto h
	}
	switch A {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	ar = d | 2
	l = 0
	bn = ar & 3
	switch bn - 1 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		i = l
		goto a
	default:
	}
	bo = ar & -4
	gm = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+40)))
	if gn&4 == 0 {
		i = l
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bo)+44))
	gq = *(*int32)(unsafe.Add(a, uint32(gp-16)))
	P = gq
	v = bo
u:
	d2 = *(*int64)(unsafe.Add(a, uint32(P+40)))
	if base.B2i32(d2&-4294967296 == -523986010112)|base.B2i32(d2&4294967295 == 0) != 0 {
		i = l
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(P+16)))
	if ig&6656 != 512 {
		i = l
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(P+32)))
	bs = *(*int32)(unsafe.Add(a, uint32(gD)+48))
	if bs == 0 {
		goto e
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bs)))
	if gE == 0 {
		goto e
	}
	da = bs + 8
	if da != 0 {
		goto ae
	}
	bt = 4
af:
	if bt != 0 {
		goto ag
	}
	db = 4
ah:
	gF = *(*int32)(unsafe.Add(a, uint32(db)))
	bu = gF & -8
	if bu == 0 {
		i = l
		goto a
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+4)))
	if uint32((gG-7)&255) < 254 {
		i = l
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if gH == 0 {
		i = l
		goto a
	}
	switch bn {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
	gL = *(*int32)(unsafe.Add(a, uint32(v)+32))
	au = gL
v:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(au+16))))
	if gM&96 != 0 {
		goto ak
	}
al:
	switch bn {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	Q = g1
j:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)+48))
	if bA == 0 {
		goto e
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if g2 == 0 {
		goto e
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(q+32)))
	dl = bA + 8
	if dl != 0 {
		goto ao
	}
	bB = 4
ap:
	if bB != 0 {
		goto aq
	}
	dm = 4
ar:
	g4 = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = g4 & -8
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+4)))
	if uint32((g5-5)&255) < 2 {
		goto as
	}
	do = 0
at:
	i = base.B2i32(g3 == do)
a:
	if i == 0 {
		goto d
	}
	g6 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(g6)
d:
	R = 1
	dp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(dp+16))))
	if g7&96 == 0 {
		z = R
		goto h
	}
	dq = *(*int32)(unsafe.Add(a, uint32(dp+32)))
	bC = *(*int32)(unsafe.Add(a, uint32(dq)+48))
	if bC == 0 {
		goto w
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(dq)+52))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(g9)+20))
	ha = *(*int32)(unsafe.Add(a, uint32(bC)))
	if uint32(ha) <= uint32(dr) {
		goto w
	}
	ds = bC + 8
	if ds != 0 {
		goto au
	}
	bD = 4
av:
	if bD != 0 {
		goto aw
	}
	dt = 4
ax:
	hb = *(*int32)(unsafe.Add(a, uint32(dr<<2+dt)))
	du = hb & -8
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(du)+4)))
	if int32(1)<<(uint(dv)%32)&12800 != 0 {
		goto ay
	}
	dw = 0
az:
	if dw == 0 {
		goto aA
	}
aB:
	switch A - 1 {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	default:
	}
	hd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hd
	dx = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dx
	he = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(d)+44))
	hg = *(*int32)(unsafe.Add(a, uint32(hf-16)))
	bL = e + -4
	bM = dx
	aF = hg
x:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bM
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -24
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e + -12
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 16
	ih = *(*int64)(unsafe.Add(a, uint32(aF+32)))
	*(*uint32)(unsafe.Add(a, uint32(c)+36)) = uint32(ih)
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + -36
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hG
	if w != 0 {
		goto aF
	}
	dL = 0
aG:
	hI = m.G0
	s = hI - 16
	m.G0 = s
	dM = *(*int32)(unsafe.Add(a, uint32(e+-28)))
	bN = *(*int32)(unsafe.Add(a, uint32(dM)+48))
	if bN == 0 {
		goto y
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(dM)+52))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(hK)+20))
	hL = *(*int32)(unsafe.Add(a, uint32(bN)))
	if uint32(hL) <= uint32(dN) {
		goto y
	}
	dO = bN + 8
	if dO != 0 {
		goto aH
	}
	bO = 4
aI:
	if bO != 0 {
		goto aJ
	}
	dP = 4
aK:
	hM = *(*int32)(unsafe.Add(a, uint32(dN<<2+dP)))
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = hN
	dQ = *(*int32)(unsafe.Add(a, uint32(hM&-8)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dQ
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s + 4
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l0 + 20
	hO = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	dR = int32(uint32(hO)>>6) & 31
	if uint32(dR) <= 16 {
		goto aL
	}
	dS = 25
aM:
	m.StepsLeft = b - 1
	o = Fn1633(m, l0, dS&255, dL, s+12, w)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto z
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bL)))
	if dT == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn6482(m, o, dT)
	a = m.M
	b = m.StepsLeft
z:
	hQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hR
	m.G0 = s + 16
	if o != 0 {
		goto aN
	}
aO:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h4
	if o == 0 {
		goto aP
	}
	switch A {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
	}
	h7 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(h7)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	z = R
h:
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h8))) = h9
	m.G0 = c - -64
	m.StepsLeft = b
	return z
G:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -60
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d8
	bT = d7 & -4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bT
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	V = bT
	w = ea
	goto I
F:
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3-16)))
	aG = d4
	goto H
w:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aI = bU
	goto K
L:
	bV = aI
	goto M
O:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bZ = -4
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eh & bZ
	b0 = e + -12
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b0
	b1 = 12
	b2 = l0 + b1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e + -60
	I = b2
	ag = d + b1
	J = e + bZ
	ah = b0
	goto o
N:
	eg = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ib = *(*int64)(unsafe.Add(a, uint32(eg-16)))
	*(*uint32)(unsafe.Add(a, uint32(c)+60)) = uint32(ib)
	bW = e + -12
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bW
	bX = 12
	bY = l0 + bX
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e + -60
	I = bY
	ag = d + bX
	J = e + -4
	ah = bW
	goto o
P:
	b4 = 0
	ej = m.G0
	b5 = 32
	p = ej - b5
	m.G0 = p
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b4
	b7 = d + b5
	m.StepsLeft = b - 1
	b8 = Fn7352(m, b6, p+8)
	a = m.M
	b = m.StepsLeft
	if b8 == b4 {
		af = b7
		goto p
	}
	B = b6
	G = b8
	X = b7
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = *(*int32)(unsafe.Add(a, uint32(p)+8))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+24)))
	if uint32((el-1)&255) < 2 {
		af = X
		goto p
	}
	em = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(G)+280)), base.Ui32(int32(1))))
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+276))))
	Y = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if Y != 0 {
		goto aT
	}
aU:
	eq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(G)+280)), base.Ui32(int32(1))))
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	cc = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	m.StepsLeft = b - 1
	cd = Fn7352(m, cc, p+8)
	a = m.M
	b = m.StepsLeft
	if cd != 0 {
		B = cc
		G = cd
		X = aQ
		goto aS
	}
	af = aQ
p:
	ev = *(*int32)(unsafe.Add(a, uint32(af+8)))
	m.StepsLeft = b - 1
	ew = Fn7170(m, ev)
	a = m.M
	b = m.StepsLeft
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	m.G0 = p + 32
	eB = *(*int32)(unsafe.Add(a, uint32(eA+56)))
	eC = *(*int32)(unsafe.Add(a, uint32(W)))
	I = W
	ag = eB + 836
	J = b3
	ah = eC
	goto o
aV:
	m.StepsLeft = b - 1
	Fn10874(m, C, ab)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	m.StepsLeft = b - 1
	Fn10874(m, H, Y)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	er = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(G)+280)), base.Ui32(int32(1))))
	ab = *(*int32)(unsafe.Add(a, uint32(x)+132))
	if ab == 0 {
		goto k
	}
	es = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ac = B - es
	et = *(*int32)(unsafe.Add(a, uint32(x)+128))
	ad = 0
	aN = ab
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(uint32(aN-ad)>>1) + ad
	if uint32(ab) <= uint32(C) {
		goto aV
	}
	ae = *(*int32)(unsafe.Add(a, uint32(et+C<<2)))
	if ae != ac {
		goto aZ
	}
	ca = 12
	m.StepsLeft = b - 1
	Fn7090(m, p+ca, x+104, C, x+84)
	a = m.M
	b = m.StepsLeft
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(p)+20)))
	if uint32(ca) < uint32(cb) {
		goto k
	}
	if int32(1)<<(uint(cb)%32)&4246 != 0 {
		af = X
		goto p
	}
	goto k
aT:
	en = *(*int32)(unsafe.Add(a, uint32(b9)))
	Z = 0
	aK = Y
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(uint32(aK-Z)>>1) + Z
	if uint32(Y) <= uint32(H) {
		goto aW
	}
	x = *(*int32)(unsafe.Add(a, uint32(en+H<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)+16))
	eo = base.B2i32(uint32(B) < uint32(aa))
	if eo == 0 {
		goto a1
	}
a2:
	if uint32(B) < uint32(aa) {
		goto a3
	}
	aL = aK
a4:
	if uint32(B) < uint32(aa) {
		goto a5
	}
	aM = H + 1
a6:
	if aL != aM {
		Z = aM
		aK = aL
		goto a0
	}
	goto aU
a1:
	ep = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if uint32(B) < uint32(aa+ep) {
		goto aX
	}
	goto a2
a3:
	aL = H
	goto a4
a5:
	aM = Z
	goto a6
aZ:
	eu = base.B2i32(uint32(ac) < uint32(ae))
	if uint32(ac) < uint32(ae) {
		goto a7
	}
	aO = aN
a8:
	if uint32(ac) < uint32(ae) {
		goto a9
	}
	aP = C + 1
ba:
	if aO != aP {
		ad = aP
		aN = aO
		goto aY
	}
	goto k
a7:
	aO = C
	goto a8
a9:
	aP = ad
	goto ba
Q:
	eE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ce = eE & 1
	goto R
t:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aS = cg
	goto T
U:
	ch = aS
	goto V
W:
	cj = ci
	goto X
Y:
	ic = int64(*(*uint32)(unsafe.Add(a, uint32(J))))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ic | -498216206336
	m.StepsLeft = b - 1
	Fn1206(m, q, 4, n+8)
	a = m.M
	b = m.StepsLeft
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	cG = 1
	am = d | cG
	k = 0
	a8 = am & 3
	switch a8 - cG {
	case 0:
		goto bb
	case 1:
		goto bc
	case 2:
		h = k
		goto b
	default:
	}
	a9 = am & -4
	fC = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(fC)+40)))
	if fD&4 == 0 {
		h = k
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(a9)+44))
	fF = *(*int32)(unsafe.Add(a, uint32(fE-16)))
	N = fF
	u = a9
A:
	d1 = *(*int64)(unsafe.Add(a, uint32(N+40)))
	if base.B2i32(d1&-4294967296 == -523986010112)|base.B2i32(d1&4294967295 == 0) != 0 {
		h = k
		goto b
	}
	ie = *(*int64)(unsafe.Add(a, uint32(N+16)))
	if ie&6656 != 512 {
		h = k
		goto b
	}
	fS = *(*int32)(unsafe.Add(a, uint32(N+32)))
	bd = *(*int32)(unsafe.Add(a, uint32(fS)+48))
	if bd == 0 {
		goto f
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if fT == 0 {
		goto f
	}
	cO = bd + 8
	if cO != 0 {
		goto bd
	}
	be = 4
be:
	if be != 0 {
		goto bf
	}
	cP = 4
bg:
	fU = *(*int32)(unsafe.Add(a, uint32(cP)))
	bf = fU & -8
	if bf == 0 {
		h = k
		goto b
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+4)))
	if uint32((fV-7)&255) < 254 {
		h = k
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if fW == 0 {
		h = k
		goto b
	}
	switch a8 {
	case 0:
		goto bh
	case 1:
		goto bi
	default:
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+32))
	ap = f0
B:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+16))))
	if f1&96 != 0 {
		goto bj
	}
bk:
	switch a8 {
	case 0:
		goto bl
	case 1:
		goto bm
	default:
	}
	gg = *(*int32)(unsafe.Add(a, uint32(u)+24))
	O = gg
l:
	bl = *(*int32)(unsafe.Add(a, uint32(O)+48))
	if bl == 0 {
		goto f
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bl)))
	if gh == 0 {
		goto f
	}
	gi = *(*int32)(unsafe.Add(a, uint32(q+32)))
	cZ = bl + 8
	if cZ != 0 {
		goto bn
	}
	bm = 4
bo:
	if bm != 0 {
		goto bp
	}
	c0 = 4
bq:
	gj = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = gj & -8
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+4)))
	if uint32((gk-5)&255) < 2 {
		goto br
	}
	c2 = 0
bs:
	h = base.B2i32(gi == c2)
b:
	if h == 0 {
		goto d
	}
	gl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = gl | 4
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	j = 0
	aT = d & 3
	switch aT - 1 {
	case 0:
		goto bt
	case 1:
		goto bu
	case 2:
		g = j
		goto c
	default:
	}
	aU = d & -4
	eS = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+40)))
	if eT&4 == 0 {
		g = j
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aU)+44))
	eV = *(*int32)(unsafe.Add(a, uint32(eU-16)))
	K = eV
	t = aU
C:
	d0 = *(*int64)(unsafe.Add(a, uint32(K+40)))
	if base.B2i32(d0&-4294967296 == -523986010112)|base.B2i32(d0&4294967295 == 0) != 0 {
		g = j
		goto c
	}
	id = *(*int64)(unsafe.Add(a, uint32(K+16)))
	if id&6656 != 512 {
		g = j
		goto c
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(K+32)))
	aY = *(*int32)(unsafe.Add(a, uint32(e8)+48))
	if aY == 0 {
		goto g
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if e9 == 0 {
		goto g
	}
	cr = aY + 8
	if cr != 0 {
		goto bv
	}
	aZ = 4
bw:
	if aZ != 0 {
		goto bx
	}
	cs = 4
by:
	fa = *(*int32)(unsafe.Add(a, uint32(cs)))
	a0 = fa & -8
	if a0 == 0 {
		g = j
		goto c
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+4)))
	if uint32((fb-7)&255) < 254 {
		g = j
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if fc == 0 {
		g = j
		goto c
	}
	switch aT {
	case 0:
		goto bz
	case 1:
		goto bA
	default:
	}
	fg = *(*int32)(unsafe.Add(a, uint32(t)+32))
	ak = fg
D:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(ak+16))))
	if fh&96 != 0 {
		goto bB
	}
bC:
	switch aT {
	case 0:
		goto bD
	case 1:
		goto bE
	default:
	}
	fw = *(*int32)(unsafe.Add(a, uint32(t)+24))
	L = fw
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+48))
	if a6 == 0 {
		goto g
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a6)))
	if fx == 0 {
		goto g
	}
	fy = *(*int32)(unsafe.Add(a, uint32(q+32)))
	cC = a6 + 8
	if cC != 0 {
		goto bF
	}
	a7 = 4
bG:
	if a7 != 0 {
		goto bH
	}
	cD = 4
bI:
	fz = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = fz & -8
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+4)))
	if uint32((fA-5)&255) < 2 {
		goto bJ
	}
	cF = 0
bK:
	g = base.B2i32(fy == cF)
c:
	if g == 0 {
		goto d
	}
	fB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = fB | 4
	goto d
g:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	cp = aV + 8
	if cp != 0 {
		goto bM
	}
	aX = 4
bN:
	if aX != 0 {
		goto bO
	}
	cq = 4
bP:
	e6 = *(*int32)(unsafe.Add(a, uint32(co<<2+cq)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6&-8)+4)))
	if e7 == 14 {
		g = j
		goto c
	}
	K = ai
	t = ck
	goto C
bu:
	aW = d & -4
	e3 = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(e3)+40)))
	if e4&4 == 0 {
		g = j
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aW)+32))
	K = e5
	t = aW
	goto C
bt:
	ck = d & -4
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+60))
	if cl&2 != 0 {
		g = j
		goto c
	}
	ai = cl & -4
	eW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	if eW&1 != 0 {
		goto bQ
	}
	aj = ai
bR:
	eY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)))))
	if eY&1 != 0 {
		goto bS
	}
	cm = aj
bT:
	cn = *(*int32)(unsafe.Add(a, uint32(cm+32)))
	aV = *(*int32)(unsafe.Add(a, uint32(cn)+48))
	if aV != 0 {
		goto bU
	}
bV:
	goto g
bQ:
	eX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	aj = eX & -8
	goto bR
bS:
	eZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)))))
	cm = eZ & -8
	goto bT
bU:
	e0 = *(*int32)(unsafe.Add(a, uint32(cn)+52))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+8))
	co = *(*int32)(unsafe.Add(a, uint32(e1)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(co) < uint32(e2) {
		goto bL
	}
	goto bV
bM:
	aX = cp
	goto bN
bO:
	cq = aX
	goto bP
bv:
	aZ = cr
	goto bw
bx:
	cs = aZ
	goto by
bA:
	ff = *(*int32)(unsafe.Add(a, uint32(t)+60))
	ak = ff & -4
	goto D
bz:
	fd = *(*int32)(unsafe.Add(a, uint32(t)+44))
	fe = *(*int32)(unsafe.Add(a, uint32(fd-16)))
	ak = fe
	goto D
bB:
	ct = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ct)+48))
	if a1 == 0 {
		goto g
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ct)+52))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(fj)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(a1)))
	if uint32(fk) <= uint32(cu) {
		goto g
	}
	cv = a1 + 8
	if cv != 0 {
		goto bW
	}
	a2 = 4
bX:
	if a2 != 0 {
		goto bY
	}
	cw = 4
bZ:
	fl = *(*int32)(unsafe.Add(a, uint32(cu<<2+cw)))
	cx = fl & -8
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+4)))
	if int32(1)<<(uint(cy)%32)&12800 != 0 {
		goto b0
	}
	cz = 0
b1:
	if cz != 0 {
		g = j
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if fm != 0 {
		g = j
		goto c
	}
	goto bC
bW:
	a2 = cv
	goto bX
bY:
	cw = a2
	goto bZ
b0:
	cz = base.B2i32(uint32(cy) <= 13)
	goto b1
bE:
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+60))
	cA = a3 & 3
	if 2 <= uint32(cA) {
		goto b2
	}
	a5 = a3 & -4
	fr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a5)))))
	if fr&1 != 0 {
		goto b3
	}
	al = a5
b4:
	ft = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)))))
	if ft&1 != 0 {
		goto b5
	}
	cB = al
b6:
	fv = *(*int32)(unsafe.Add(a, uint32(cB+32)))
	L = fv
	goto m
bD:
	fn = *(*int32)(unsafe.Add(a, uint32(t)+8))
	L = fn
	goto m
b7:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	if cA == 3 {
		goto b7
	}
	a4 = a3 & -4
	fo = 0
	fp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4)))))
	if fp&1 == fo {
		L = a4
		goto m
	}
	fq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4)))))
	L = fq & -8
	goto m
b3:
	fs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a5)))))
	al = fs & -8
	goto b4
b5:
	fu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)))))
	cB = fu & -8
	goto b6
bF:
	a7 = cC
	goto bG
bH:
	cD = a7
	goto bI
bJ:
	cF = cE
	goto bK
f:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	cM = ba + 8
	if cM != 0 {
		goto b9
	}
	bc = 4
ca:
	if bc != 0 {
		goto cb
	}
	cN = 4
cc:
	fQ = *(*int32)(unsafe.Add(a, uint32(cL<<2+cN)))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(fQ&-8)+4)))
	if fR == 14 {
		h = k
		goto b
	}
	N = an
	u = cH
	goto A
bc:
	bb = am & -4
	fN = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+40)))
	if fO&4 == 0 {
		h = k
		goto b
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bb)+32))
	N = fP
	u = bb
	goto A
bb:
	cH = am & -4
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+60))
	if cI&2 != 0 {
		h = k
		goto b
	}
	an = cI & -4
	fG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)))))
	if fG&1 != 0 {
		goto cd
	}
	ao = an
ce:
	fI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	if fI&1 != 0 {
		goto cf
	}
	cJ = ao
cg:
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+32)))
	ba = *(*int32)(unsafe.Add(a, uint32(cK)+48))
	if ba != 0 {
		goto ch
	}
ci:
	goto f
cd:
	fH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)))))
	ao = fH & -8
	goto ce
cf:
	fJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	cJ = fJ & -8
	goto cg
ch:
	fK = *(*int32)(unsafe.Add(a, uint32(cK)+52))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(fL)+20))
	fM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(cL) < uint32(fM) {
		goto b8
	}
	goto ci
b9:
	bc = cM
	goto ca
cb:
	cN = bc
	goto cc
bd:
	be = cO
	goto be
bf:
	cP = be
	goto bg
bi:
	fZ = *(*int32)(unsafe.Add(a, uint32(u)+60))
	ap = fZ & -4
	goto B
bh:
	fX = *(*int32)(unsafe.Add(a, uint32(u)+44))
	fY = *(*int32)(unsafe.Add(a, uint32(fX-16)))
	ap = fY
	goto B
bj:
	cQ = *(*int32)(unsafe.Add(a, uint32(ap+32)))
	bg = *(*int32)(unsafe.Add(a, uint32(cQ)+48))
	if bg == 0 {
		goto f
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(cQ)+52))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(f3)+20))
	f4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(f4) <= uint32(cR) {
		goto f
	}
	cS = bg + 8
	if cS != 0 {
		goto cj
	}
	bh = 4
ck:
	if bh != 0 {
		goto cl
	}
	cT = 4
cm:
	f5 = *(*int32)(unsafe.Add(a, uint32(cR<<2+cT)))
	cU = f5 & -8
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+4)))
	if int32(1)<<(uint(cV)%32)&12800 != 0 {
		goto cn
	}
	cW = 0
co:
	if cW != 0 {
		h = k
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if f6 != 0 {
		h = k
		goto b
	}
	goto bk
cj:
	bh = cS
	goto ck
cl:
	cT = bh
	goto cm
cn:
	cW = base.B2i32(uint32(cV) <= 13)
	goto co
bm:
	bi = *(*int32)(unsafe.Add(a, uint32(u)+60))
	cX = bi & 3
	if 2 <= uint32(cX) {
		goto cp
	}
	bk = bi & -4
	gb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk)))))
	if gb&1 != 0 {
		goto cq
	}
	aq = bk
cr:
	gd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)))))
	if gd&1 != 0 {
		goto cs
	}
	cY = aq
ct:
	gf = *(*int32)(unsafe.Add(a, uint32(cY+32)))
	O = gf
	goto l
bl:
	f7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	O = f7
	goto l
cu:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	if cX == 3 {
		goto cu
	}
	bj = bi & -4
	f8 = 0
	f9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)))))
	if f9&1 == f8 {
		O = bj
		goto l
	}
	ga = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj)))))
	O = ga & -8
	goto l
cq:
	gc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk)))))
	aq = gc & -8
	goto cr
cs:
	ge = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)))))
	cY = ge & -8
	goto ct
bn:
	bm = cZ
	goto bo
bp:
	c0 = bm
	goto bq
br:
	c2 = c1
	goto bs
e:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	c8 = bp + 8
	if c8 != 0 {
		goto cw
	}
	br = 4
cx:
	if br != 0 {
		goto cy
	}
	c9 = 4
cz:
	gB = *(*int32)(unsafe.Add(a, uint32(c7<<2+c9)))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB&-8)+4)))
	if gC == 14 {
		i = l
		goto a
	}
	P = as
	v = c3
	goto u
ad:
	bq = ar & -4
	gy = *(*int32)(unsafe.Add(a, uint32(bq)+24))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(gy)+40)))
	if gz&4 == 0 {
		i = l
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bq)+32))
	P = gA
	v = bq
	goto u
ac:
	c3 = ar & -4
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+60))
	if c4&2 != 0 {
		i = l
		goto a
	}
	as = c4 & -4
	gr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)))))
	if gr&1 != 0 {
		goto cA
	}
	at = as
cB:
	gt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at)))))
	if gt&1 != 0 {
		goto cC
	}
	c5 = at
cD:
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+32)))
	bp = *(*int32)(unsafe.Add(a, uint32(c6)+48))
	if bp != 0 {
		goto cE
	}
cF:
	goto e
cA:
	gs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)))))
	at = gs & -8
	goto cB
cC:
	gu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at)))))
	c5 = gu & -8
	goto cD
cE:
	gv = *(*int32)(unsafe.Add(a, uint32(c6)+52))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(gw)+20))
	gx = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(c7) < uint32(gx) {
		goto cv
	}
	goto cF
cw:
	br = c8
	goto cx
cy:
	c9 = br
	goto cz
ae:
	bt = da
	goto af
ag:
	db = bt
	goto ah
aj:
	gK = *(*int32)(unsafe.Add(a, uint32(v)+60))
	au = gK & -4
	goto v
ai:
	gI = *(*int32)(unsafe.Add(a, uint32(v)+44))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI-16)))
	au = gJ
	goto v
ak:
	dc = *(*int32)(unsafe.Add(a, uint32(au+32)))
	bv = *(*int32)(unsafe.Add(a, uint32(dc)+48))
	if bv == 0 {
		goto e
	}
	gN = *(*int32)(unsafe.Add(a, uint32(dc)+52))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(gO)+20))
	gP = *(*int32)(unsafe.Add(a, uint32(bv)))
	if uint32(gP) <= uint32(dd) {
		goto e
	}
	de = bv + 8
	if de != 0 {
		goto cG
	}
	bw = 4
cH:
	if bw != 0 {
		goto cI
	}
	df = 4
cJ:
	gQ = *(*int32)(unsafe.Add(a, uint32(dd<<2+df)))
	dg = gQ & -8
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+4)))
	if int32(1)<<(uint(dh)%32)&12800 != 0 {
		goto cK
	}
	di = 0
cL:
	if di != 0 {
		i = l
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	if gR != 0 {
		i = l
		goto a
	}
	goto al
cG:
	bw = de
	goto cH
cI:
	df = bw
	goto cJ
cK:
	di = base.B2i32(uint32(dh) <= 13)
	goto cL
an:
	bx = *(*int32)(unsafe.Add(a, uint32(v)+60))
	dj = bx & 3
	if 2 <= uint32(dj) {
		goto cM
	}
	bz = bx & -4
	gW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bz)))))
	if gW&1 != 0 {
		goto cN
	}
	av = bz
cO:
	gY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av)))))
	if gY&1 != 0 {
		goto cP
	}
	dk = av
cQ:
	g0 = *(*int32)(unsafe.Add(a, uint32(dk+32)))
	Q = g0
	goto j
am:
	gS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	Q = gS
	goto j
cR:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	if dj == 3 {
		goto cR
	}
	by = bx & -4
	gT = 0
	gU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(by)))))
	if gU&1 == gT {
		Q = by
		goto j
	}
	gV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(by)))))
	Q = gV & -8
	goto j
cN:
	gX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bz)))))
	av = gX & -8
	goto cO
cP:
	gZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av)))))
	dk = gZ & -8
	goto cQ
ao:
	bB = dl
	goto ap
aq:
	dm = bB
	goto ar
as:
	do = dn
	goto at
au:
	bD = ds
	goto av
aw:
	dt = bD
	goto ax
ay:
	dw = base.B2i32(uint32(dv) <= 13)
	goto az
aA:
	hc = *(*int32)(unsafe.Add(a, uint32(du)+8))
	if hc == 0 {
		z = R
		goto h
	}
	goto aB
E:
	hD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hD
	dK = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dK
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bL = e + -4
	bM = dK
	aF = hF
	goto x
aE:
	dz = 0
	hk = m.G0
	dA = 32
	r = hk - dA
	m.G0 = r
	dB = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dz
	dC = d + dA
	m.StepsLeft = b - 1
	dD = Fn7352(m, dB, r+8)
	a = m.M
	b = m.StepsLeft
	if dD == dz {
		aE = dC
		goto q
	}
	D = dB
	S = dD
	aw = dC
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(hl)+24)))
	if uint32((hm-1)&255) < 2 {
		aE = aw
		goto q
	}
	hn = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(S)+280)), base.Ui32(int32(1))))
	dE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)+276))))
	ax = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if ax != 0 {
		goto cT
	}
cU:
	hr = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(S)+280)), base.Ui32(int32(1))))
n:
	bK = *(*int32)(unsafe.Add(a, uint32(aw)))
	dH = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	m.StepsLeft = b - 1
	dI = Fn7352(m, dH, r+8)
	a = m.M
	b = m.StepsLeft
	if dI != 0 {
		D = dH
		S = dI
		aw = bK
		goto cS
	}
	aE = bK
q:
	hw = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	m.StepsLeft = b - 1
	hx = Fn7170(m, hw)
	a = m.M
	b = m.StepsLeft
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	m.G0 = r + 32
	hC = *(*int32)(unsafe.Add(a, uint32(hB+56)))
	dJ = hC + 836
	goto E
aC:
	hh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hh
	dy = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dy
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hi
	dY = -4
	hj = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bL = e + dY
	bM = dy
	aF = hj & dY
	goto x
aD:
	dJ = d + 28
	goto E
cV:
	m.StepsLeft = b - 1
	Fn10874(m, E, aA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	m.StepsLeft = b - 1
	Fn10874(m, T, ax)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	hs = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(S)+280)), base.Ui32(int32(1))))
	aA = *(*int32)(unsafe.Add(a, uint32(y)+132))
	if aA == 0 {
		goto n
	}
	ht = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aB = D - ht
	hu = *(*int32)(unsafe.Add(a, uint32(y)+128))
	aC = 0
	bH = aA
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(uint32(bH-aC)>>1) + aC
	if uint32(aA) <= uint32(E) {
		goto cV
	}
	aD = *(*int32)(unsafe.Add(a, uint32(hu+E<<2)))
	if aD != aB {
		goto cZ
	}
	dF = 12
	m.StepsLeft = b - 1
	Fn7090(m, r+dF, y+104, E, y+84)
	a = m.M
	b = m.StepsLeft
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+20)))
	if uint32(dF) < uint32(dG) {
		goto n
	}
	if int32(1)<<(uint(dG)%32)&4246 != 0 {
		aE = aw
		goto q
	}
	goto n
cT:
	ho = *(*int32)(unsafe.Add(a, uint32(dE)))
	ay = 0
	bE = ax
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(uint32(bE-ay)>>1) + ay
	if uint32(ax) <= uint32(T) {
		goto cW
	}
	y = *(*int32)(unsafe.Add(a, uint32(ho+T<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(y)+16))
	hp = base.B2i32(uint32(D) < uint32(az))
	if hp == 0 {
		goto c1
	}
c2:
	if uint32(D) < uint32(az) {
		goto c3
	}
	bF = bE
c4:
	if uint32(D) < uint32(az) {
		goto c5
	}
	bG = T + 1
c6:
	if bF != bG {
		ay = bG
		bE = bF
		goto c0
	}
	goto cU
c1:
	hq = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if uint32(D) < uint32(az+hq) {
		goto cX
	}
	goto c2
c3:
	bF = T
	goto c4
c5:
	bG = ay
	goto c6
cZ:
	hv = base.B2i32(uint32(aB) < uint32(aD))
	if uint32(aB) < uint32(aD) {
		goto c7
	}
	bI = bH
c8:
	if uint32(aB) < uint32(aD) {
		goto c9
	}
	bJ = E + 1
da:
	if bI != bJ {
		aC = bJ
		bH = bI
		goto cY
	}
	goto n
c7:
	bI = E
	goto c8
c9:
	bJ = aC
	goto da
aF:
	hH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dL = hH & 1
	goto aG
y:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	bO = dO
	goto aI
aJ:
	dP = bO
	goto aK
aL:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+uint32(_consts[18]))))
	dS = hP
	goto aM
aN:
	ii = int64(*(*uint32)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ii | -498216206336
	U = 1
	bS = *(*int64)(unsafe.Add(a, uint32(e+-48)))
	*(*int64)(unsafe.Add(a, uint32(o+24))) = bS
	if uint64(bS) < 18446743571198377984 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bS)&-1048576)))
	if f == 0 {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if dU != o {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(U) < uint32(F) {
		goto db
	}
	hT = *(*int32)(unsafe.Add(a, uint32(f)+196))
	dW = hT + F
	if uint32(dW) < uint32(U) {
		goto r
	}
	bP = 2
	bQ = dW
dc:
	if uint32(U) < uint32(F) {
		goto dd
	}
	bR = F
de:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = bR
	if uint32(bP) < uint32(bQ) {
		goto df
	}
	dX = bP
dg:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = dX - bR
dh:
	goto aO
di:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto dh
r:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if hU != 1 {
		goto i
	}
	hV = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if hV != 0 {
		goto i
	}
	if dU != 0 {
		goto dj
	}
dk:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = o
	hX = *(*int32)(unsafe.Add(a, uint32(f)+172))
	hY = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(hX) < uint32(hY) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto i
db:
	dV = 2
	if uint32(dV) < uint32(F) {
		goto r
	}
	hS = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bP = dV
	bQ = hS + F
	goto dc
dd:
	bR = U
	goto de
df:
	dX = bQ
	goto dg
dj:
	m.StepsLeft = b - 1
	hW = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if hW == 0 {
		goto di
	}
	goto dk
aP:
	z = 0
	goto h
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h6 | 4
	z = R
	goto h
aQ:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	h5 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h5 | 4
	z = R
	goto h
}
func Fn6539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var L, bb, b, bc, ah, ai, bd, aj, be, bf, bg, l, k, bh, bi, n int32
	var v, bj, ak, al, bk, N, w, am, an, g, e, bl, x, O, y, ao int32
	var bm, bn, ap, aq, ar, z, bo, as, at, h, bp, o, p, d, P, A int32
	var au, bq, br, bs, av, aw, Q, R, ax, ay, B, az, S, aA, T, C int32
	var bt, D, q, aB, aC, aD, bu, bv, bw, bx, by, bz, bA, bB, aE, bC int32
	var bD, bE, E, F, bF, f, bG, bH, G, r, bI, bJ, U, bK, bL, aF int32
	var bM, aG, H, I, i, j, aH, aI, s, bN, aJ, bO, aK, aL, aM, bP int32
	var t, aN, bQ, bR, aO, bS, bT, V, aP, aQ, W, bU, bV, bW, J, bX int32
	var bY, bZ, aR, X, b0, aS, b1, b2, b3, aT, Y, b4, aU, Z, b5, b6 int32
	var b7, aV, b8, b9, ca, cb, cc, cd, aW, aX, ce, aa, ab, cf, ac, aY int32
	var cg, aZ, ad, ch, ae, a0, ci, cj, ck, cl, af, cm, cn, ag, co, cp int32
	var a1, cq, cr, cs, ct, a2, a3, a4, cu, a5 int32
	var a6, cv, cw, u, a7, cx, a8 int64
	var K, a9, ba float64
	_ = bU
	L = 0
	bb = m.G0
	b = bb - 80
	m.G0 = b
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l2 != 0 {
		goto o
	}
	ah = 470
p:
	m.StepsLeft = c - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, L, bc)
	a = m.M
	c = m.StepsLeft
	if ai != 0 {
		goto q
	}
	aj = L
r:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1156)))
	if be == 0 {
		goto s
	}
	a5 = L
t:
	m.G0 = b + 80
	m.StepsLeft = c
	return a5
o:
	ah = l2
	goto p
q:
	bd = int32(*(*int16)(unsafe.Add(a, uint32(ai)+10)))
	aj = bd
	goto r
u:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8617304
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1156)) = uint8(bf)
	bg = m.G0
	l = bg - 16
	m.G0 = l
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto x
	}
	m.StepsLeft = c - 1
	n = Fn1018(m, k)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k + n
	m.StepsLeft = c - 1
	v = Fn313(m, k, n)
	a = m.M
	c = m.StepsLeft
	if v != n {
		goto y
	}
	al = 0
z:
	m.StepsLeft = c - 1
	bk = Fn5985(m, l0, l+8, al)
	a = m.M
	c = m.StepsLeft
	N = bk
A:
	m.G0 = l + 16
	w = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	if N == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 36
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g != 0 {
		goto C
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
D:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+56)))
	aE = *(*int32)(unsafe.Add(a, uint32(bB)+96))
	if aE == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[7])))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+1700))
	E = b + 48
	F = 0
	bF = m.G0
	f = bF - 16
	m.G0 = f
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(F)
	m.StepsLeft = c - 1
	bG = Fn6859(m, l0, aE, bE, f+12, f)
	a = m.M
	c = m.StepsLeft
	if bG == F {
		H = F
		goto c
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bH == 0 {
		goto F
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(f)))
	G = base.I32_wrap_i64(a6)
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch base.I32_wrap_i64(int64(uint64(a6)>>32))&255 - 3 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	if G&24 != 0 {
		H = F
		goto c
	}
	U = int32(uint32(G) >> 8)
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	aF = int32(uint32(bL)>>6) & 31
	if uint32(U) < uint32(aF) {
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aG = bM + (U-aF)<<3
J:
	cw = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(E))) = cw
h:
	H = 1
c:
	m.G0 = f + 16
	if H == 0 {
		goto K
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if u&-4294967296 == -523986010112 {
		goto L
	}
	I = 0
	if 18446743536838639615 < uint64(u) {
		i = I
		j = I
		goto a
	}
	if uint64(u) < 18446743528248705024 {
		goto M
	}
	K = base.F64_convert_i32_s(base.I32_wrap_i64(u))
N:
	if base.F64_ge(K, float64(0)) == 0 {
		i = I
		j = 0
		goto a
	}
	a9 = float64(128)
	if base.F64_gt(K, a9) != 0 {
		goto O
	}
	ba = K
P:
	i = I
	j = base.I32_trunc_sat_f64_u(ba)
a:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	aI = 12
	s = l0 + aI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = b + aI
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bN
	if i|base.B2i32(j == aH) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(bO)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aK == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	aL = aK + 664
	aM = b + 76
	bP = m.G0
	t = bP - 16
	m.G0 = t
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aN != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8617304
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[6])))
	N = bi
	goto A
y:
	if uint32(n) < uint32(v) {
		goto R
	}
	m.StepsLeft = c - 1
	bj = Fn331(m, k+v, n-v)
	a = m.M
	c = m.StepsLeft
	if bj != 0 {
		goto S
	}
	ak = 2
T:
	al = ak
	goto z
S:
	ak = 1
	goto T
j:
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1156)) = uint8(cu)
	a5 = a3
	goto t
B:
	a2 = w
	a3 = 0
	a4 = am
	goto j
k:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a2 = cs
	a3 = a1
	a4 = ct
	goto j
C:
	m.StepsLeft = c - 1
	e = Fn1018(m, g)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g + e
	bl = m.G0
	x = bl - 16
	m.G0 = x
	O = e & 2147483632
	if O != 0 {
		goto U
	}
V:
	aq = e & 15
	if aq == 0 {
		h = e
		goto d
	}
	ar = aq
	z = O
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(g+z))))
	if bo < 0 {
		goto X
	}
	as = 1
	at = ar - as
	if at != 0 {
		ar = at
		z = z + as
		goto W
	}
	h = e
d:
	m.G0 = x + 16
	if h != e {
		goto Y
	}
	aC = an
Z:
	m.StepsLeft = c - 1
	aD = Fn5985(m, l0, b+48, aC)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	if aD != 0 {
		goto D
	}
	a1 = 0
	goto k
U:
	y = 0
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ao = g + y
	m.StepsLeft = c - 1
	bm = Fn311(m, ao)
	a = m.M
	c = m.StepsLeft
	if bm == 0 {
		goto ab
	}
	ap = y + 16
	if O != ap {
		y = ap
		goto aa
	}
	goto V
ab:
	m.StepsLeft = c - 1
	Fn312(m, x+8, ao)
	a = m.M
	c = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	h = bn + y
	goto d
X:
	h = z
	goto d
Y:
	if uint32(e) < uint32(h) {
		goto w
	}
	bp = m.G0
	o = bp - 16
	m.G0 = o
	p = g + h
	d = e - h
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = d & -16
	if P != 0 {
		goto ad
	}
ae:
	aw = d & 15
	if aw != 0 {
		goto af
	}
	q = 1
b:
	m.G0 = o + 16
	if q != 0 {
		goto ag
	}
	aB = 2
ah:
	aC = aB
	goto Z
ai:
	m.StepsLeft = c - 1
	Fn237(m, C, d, 21522108)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = c - 1
	Fn226(m, D, d, d, 21522124)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	T = 0
	if aA&254 != 194 {
		q = T
		goto b
	}
	C = S + 1
	if C == d {
		q = T
		goto b
	}
	if uint32(d) <= uint32(C) {
		goto ai
	}
	bt = int32(*(*int8)(unsafe.Add(a, uint32(p+C))))
	if -64 <= bt {
		q = T
		goto b
	}
	D = S + 2
	if uint32(D) <= uint32(d) {
		goto ak
	}
	goto aj
ad:
	A = 0
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	au = p + A
	m.StepsLeft = c - 1
	bq = Fn311(m, au)
	a = m.M
	c = m.StepsLeft
	if bq == 0 {
		goto am
	}
	av = A + 16
	if P != av {
		A = av
		goto al
	}
	goto ae
am:
	m.StepsLeft = c - 1
	Fn312(m, o+8, au)
	a = m.M
	c = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	S = br + A
	aA = bs
	goto l
af:
	Q = p + d&2147483632
	R = P
	ax = aw
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	if ay < 0 {
		S = R
		aA = ay
		goto l
	}
	B = 1
	az = ax - B
	if az != 0 {
		Q = Q + B
		R = R + B
		ax = az
		goto an
	}
	q = B
	goto b
ak:
	p = p + D
	d = d - D
	goto ac
ag:
	aB = 1
	goto ah
E:
	i = 0
	j = 128
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(E))) = -523986010112
	goto h
H:
	m.StepsLeft = c - 1
	bJ = Fn6155(m, r, G, E)
	a = m.M
	c = m.StepsLeft
	H = bJ
	goto c
G:
	bI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cv = *(*int64)(unsafe.Add(a, uint32(bI+G<<3)))
	*(*int64)(unsafe.Add(a, uint32(E))) = cv
	goto h
I:
	aG = r + U<<3 + 16
	goto J
K:
	i = 0
	j = 128
	goto a
L:
	i = 1
	j = 0
	goto a
M:
	K = base.F64_reinterpret_i64(u)
	goto N
O:
	ba = a9
	goto P
e:
	co = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	a1 = ag
	goto k
i:
	m.StepsLeft = c - 1
	aT = Fn6533(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if aT == 0 {
		goto ao
	}
	m.StepsLeft = c - 1
	Y = Fn6532(m, l0, aj, b+20, b+32, by, bx, bw, aT, b+44, 25494920, 8637760)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = b + 68
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	Z = 0
	if Y == Z {
		af = Z
		goto m
	}
	if i != 0 {
		goto ap
	}
	aW = Y
	aX = aU
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0 + 52
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ce
	a7 = base.I64_extend_i32_u(aW) | -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aa != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 2
	ab = l0 + 1104
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ab == cf {
		goto at
	}
	aZ = aa
	a8 = a7
au:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = a8
	ad = l0 + 1128
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if ad == ch {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = aZ
	ci = *(*int32)(unsafe.Add(a, uint32(b)))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	af = 1
m:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	ag = af
	goto e
ax:
	if J != 0 {
		goto ay
	}
az:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if uint32(aR) < 2 {
		goto f
	}
	if aR != 2 {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X == 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aS = 1
	b1 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(X)+4)), base.Ui32(aS)))
	if b1 != aS {
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+348))
	m.StepsLeft = c - 1
	m.T0[b3].(func(*base.Module, int32))(m, X)
	a = m.M
	c = m.StepsLeft
f:
	if J != 0 {
		goto i
	}
	ag = 0
	goto e
Q:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+72)))
	if bQ != 0 {
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 1 < bR {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if aO == 0 {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aO+56)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if bT != 0 {
		goto aA
	}
g:
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	J = 1
n:
	m.G0 = t + 16
	goto ax
aA:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = V
	if V != 0 {
		goto aB
	}
aC:
	m.StepsLeft = c - 1
	aQ = Fn5648(m, aL, l0, aM, b+48, 8637760)
	a = m.M
	c = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if W == 0 {
		J = aQ
		goto n
	}
	bU = 8
	bV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)+8))))
	bW = bV - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(W)+8)), uint32(bW))
	J = aQ
	goto n
aB:
	aP = 0
	m.StepsLeft = c - 1
	Fn1154(m, V, 8485822, aP, t+12, 13, aP)
	a = m.M
	c = m.StepsLeft
	goto aC
ay:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bX
	goto az
ao:
	ag = 0
	goto e
ap:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[7])))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+1696))
	aV = 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0 + aV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + aV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b8
	m.StepsLeft = c - 1
	b9 = Fn6838(m, l0, b+76, b+56, 8637704, 1)
	a = m.M
	c = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	if b9 == 0 {
		af = Z
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aW = cd
	aX = cc
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	goto as
at:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ac + 3936
	aY = *(*int32)(unsafe.Add(a, uint32(ac)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aY
	*(*int32)(unsafe.Add(a, uint32(aY))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+3940)) = ab
	cx = *(*int64)(unsafe.Add(a, uint32(b)+56))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aZ = cg
	a8 = cx
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ae + 3816
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = a0
	*(*int32)(unsafe.Add(a, uint32(a0))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+3820)) = ad
	goto aw
}
func Fn6582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aH, b, J, aI, d, K, L, N, O, aJ, P, aK, i, Q, R, k int32
	var S, aL, x, aM, T, aN, aO, aP, aQ, U, aR, y, f, V, aS, W int32
	var aT, aU, aV, aW, aX, aY, e, z, aZ, X, a0, Y, Z, a1, a2, aa int32
	var ab, a3, a4, j, g, ac, ad, a5, a6, ae, a7, a8, a9, q, r, ba int32
	var h, bb, bc, s, l, bd, be, A, bf, bg, af, bh, ag, t, ah, n int32
	var bi, ai, bj, aj, ak, al, bk, bl, bm, bn, am, an, ao, ap, aq, bo int32
	var o, ar, bp, bq, as, br, bs, B, at, au, C, bt, bu, bv, u, bw int32
	var bx, by, av, D, bz, aw, bA, bB, bC, ax, ay, bD, E, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, az, bS, bT, bU, bV int32
	var F, bW, bX, bY, v, bZ, b0, aA, b1, b2, b3, b4, G, H, I, aB int32
	var aC, aD, aE, b5, b6, p, b7 int64
	var w, aF, aG float64
	_ = bt
	aH = m.G0
	b = aH - 96
	m.G0 = b
	if l1 == 0 {
		goto o
	}
	N = l2 + 16
	aC = *(*int64)(unsafe.Add(a, uint32(N)))
	if aC&-4294967296 != -498216206336 {
		goto p
	}
	i = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	Q = base.I32_wrap_i64(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	if Q == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 72
	if l1 == 1 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if aD&-4294967296 != -498216206336 {
		goto a
	}
	k = base.I32_wrap_i64(aD)
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	x = *(*int32)(unsafe.Add(a, uint32(aL)))
	if base.B2i32(x == 25515568)|base.B2i32(x == 25515592) != 0 {
		y = k
		goto i
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if aM&48 == 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if U == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(U)+28))
	if aR == 0 {
		goto a
	}
	y = k
i:
	f = y
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if aS&48 != 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aT != 25437567 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+672))
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aV == aX {
		goto v
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(W)+9)))
	if aY != 0 {
		j = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if e == 0 {
		j = e
		goto b
	}
	z = e & -1048576
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aZ != 0 {
		j = e
		goto b
	}
	X = z - -64
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(e)>>6)&16380-256)))))
	Y = int32(uint32(e) >> 3)
	if int32(uint32(a0)>>(uint(Y)%32))&1 != 0 {
		j = e
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z)+32))
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)+8))))
	if a1 != 0 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if a2 == 1 {
		j = e
		goto b
	}
	aa = 1
	ab = Y&131071 + aa
	a3 = 0
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(ab)>>3)&32764-256)))))
	if int32(uint32(a4)>>(uint(ab)%32))&aa == a3 {
		j = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	j = e
b:
	g = j
c:
	if g != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	if g != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, ac, 1)
	a = m.M
	c = m.StepsLeft
	aA = ac
z:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = aA
	H = b4
	I = b3
j:
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	aB = G
A:
	m.G0 = b + 96
	m.StepsLeft = c
	return aB
o:
	J = 0
	aI = m.G0
	d = aI - 144
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	K = d + 96
	m.StepsLeft = c - 1
	Fn1068(m, K, d+32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	L = d + 48
	m.StepsLeft = c - 1
	Fn1068(m, L, d+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(d))) = 8521075
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	m.StepsLeft = c - 1
	Fn1069(m, l0, 2, d)
	a = m.M
	c = m.StepsLeft
	m.G0 = d + 144
	aB = J
	goto A
p:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	m.StepsLeft = c - 1
	aJ = Fn6542(m, l0, N, b+40)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8521075
	*(*int32)(unsafe.Add(a, uint32(b))) = 8537657
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if P != 0 {
		goto B
	}
C:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 72
	G = O
	H = aK
	I = l0 + 12
	goto j
B:
	m.StepsLeft = c - 1
	Fn1062(m, P)
	a = m.M
	c = m.StepsLeft
	goto C
q:
	G = 0
	H = R
	I = i
	goto j
a:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+56)))
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+96))
	if ae != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0 + 52
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 128
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bn)
	am = ad
	an = b + 48
	ao = b + 36
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 28
	ap = am + 664
	aq = b + 92
	bo = m.G0
	o = bo - 16
	m.G0 = o
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ar != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8617304
	base.Wasm_trap_unreachable()
	for {
	}
r:
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+132))
	m.StepsLeft = c - 1
	aP = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, T, k)
	a = m.M
	c = m.StepsLeft
	if aP == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = aQ
	goto i
t:
	g = f
	goto c
u:
	g = f
	goto c
v:
	g = f
	goto c
w:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	g = e
	goto c
x:
	if g != f {
		f = g
		goto s
	}
	goto y
d:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	aA = v
	goto z
k:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[7])))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+1696))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bV
	F = 0
	m.StepsLeft = c - 1
	bW = Fn6838(m, l0, b+80, b+20, az, F)
	a = m.M
	c = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	if bW == F {
		v = F
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	v = 1
	goto d
G:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bR
	az = b + 48
	goto k
I:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	v = E
	goto d
J:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	v = 0
	goto d
l:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 12
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+296))
	m.StepsLeft = c - 1
	bG = Fn5629(m, l0, bF, ay, b+20)
	a = m.M
	c = m.StepsLeft
	if bG == E {
		goto I
	}
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b7 | -489626271744
	bH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	az = ax
	goto k
D:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[7])))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+1700))
	q = b + 40
	r = 0
	ba = m.G0
	h = ba - 16
	m.G0 = h
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(r)
	m.StepsLeft = c - 1
	bb = Fn6859(m, l0, ae, a9, h+12, h)
	a = m.M
	c = m.StepsLeft
	if bb == r {
		t = r
		goto e
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bc == 0 {
		goto K
	}
	aE = *(*int64)(unsafe.Add(a, uint32(h)))
	s = base.I32_wrap_i64(aE)
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	switch base.I32_wrap_i64(int64(uint64(aE)>>32))&255 - 3 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	if s&24 != 0 {
		t = r
		goto e
	}
	A = int32(uint32(s) >> 8)
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	af = int32(uint32(bg)>>6) & 31
	if uint32(A) < uint32(af) {
		goto N
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ag = bh + (A-af)<<3
O:
	b6 = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(q))) = b6
m:
	t = 1
e:
	m.G0 = h + 16
	if t == 0 {
		n = 128
		goto f
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if p&-4294967296 == -523986010112 {
		goto H
	}
	ah = 0
	if 18446743536838639615 < uint64(p) {
		n = ah
		goto f
	}
	if uint64(p) < 18446743528248705024 {
		goto P
	}
	w = base.F64_convert_i32_s(base.I32_wrap_i64(p))
Q:
	if base.F64_ge(w, float64(0)) == 0 {
		n = ah
		goto f
	}
	aF = float64(128)
	if base.F64_gt(w, aF) != 0 {
		goto R
	}
	aG = w
S:
	n = base.I32_trunc_sat_f64_u(aG)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj
	aj = b + 36
	ak = b + 48
	if n == ai {
		ax = ak
		ay = aj
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bk)
	if al != 0 {
		am = al
		an = ak
		ao = aj
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8617304
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int64)(unsafe.Add(a, uint32(q))) = -523986010112
	goto m
M:
	m.StepsLeft = c - 1
	be = Fn6155(m, l, s, q)
	a = m.M
	c = m.StepsLeft
	t = be
	goto e
L:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b5 = *(*int64)(unsafe.Add(a, uint32(bd+s<<3)))
	*(*int64)(unsafe.Add(a, uint32(q))) = b5
	goto m
N:
	ag = l + A<<3 + 16
	goto O
P:
	w = base.F64_reinterpret_i64(p)
	goto Q
R:
	aG = aF
	goto S
T:
	if u != 0 {
		goto U
	}
V:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+84))
	by = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if uint32(av) < 2 {
		goto g
	}
	if av != 2 {
		goto G
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if D == 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = 1
	bA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(D)+4)), base.Ui32(aw)))
	if bA != aw {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bz)+112))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+348))
	m.StepsLeft = c - 1
	m.T0[bC].(func(*base.Module, int32))(m, D)
	a = m.M
	c = m.StepsLeft
g:
	if u == 0 {
		goto J
	}
	ax = an
	ay = ao
	goto l
F:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+72)))
	if bp != 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 1 < bq {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if as == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(as+56)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if bs != 0 {
		goto W
	}
h:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	u = 1
n:
	m.G0 = o + 16
	goto T
W:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B
	if B != 0 {
		goto X
	}
Y:
	m.StepsLeft = c - 1
	au = Fn5648(m, ap, l0, aq, b+12, b+68)
	a = m.M
	c = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if C == 0 {
		u = au
		goto n
	}
	bt = 8
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	bv = bu - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C)+8)), uint32(bv))
	u = au
	goto n
X:
	at = 0
	m.StepsLeft = c - 1
	Fn1154(m, B, 8485822, at, o+12, 13, at)
	a = m.M
	c = m.StepsLeft
	goto Y
U:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	goto V
}
func Fn7011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var bK, e, ai, C, b, aj, bL, ak, bM, al, am, bN, an, D, bO, ao int32
	var n, ap, bP, bQ, E, aq, bR, ar, p, bS, bT, as, bU, bV, bW, bX int32
	var l, at, x, bY, bZ, au, b0, b1, b2, b3, b4, b5, b6, b7, b8, s int32
	var av, aw, ax, F, b9, ay, ca, t, h, cb, cc, G, az, aA, aB, cd int32
	var ce, cf, aC, cg, aD, ch, ci, H, cj, ck, cl, cm, aE, aF, q, aG int32
	var aH, aI, aJ, aK, cn, aL, I, co, y, cp, i, c, cq, aM, cr, aN int32
	var g, cs, ct, aO, aP, cu, u, aQ, aR, aS, J, aT, cv, cw, aU, aV int32
	var cx, K, aW, z, aX, aY, L, N, aZ, a0, cy, a1, a2, a3, a4, a5 int32
	var O, a6, P, Q, a7, a8, a9, ba, cz, bb, bc, bd, R, be, v, w int32
	var S, bf, cA, cB, T, bg, cC, cD, cE, U, V, bh, cF, W, cG, X int32
	var bi, Y, cH, Z, bj, bk, cI, cJ, cK, cL, cM, cN, cO, cP, aa, cQ int32
	var f, cR, cS, cT, cU, cV, cW, cX, cY, bl, bm, bn, bo, bp, bq, br int32
	var j, k, A, ab, cZ, c0, c1, r, ac, c2, c3, bs, c4, bt, bu, ad int32
	var c5, c6, bv, c7, bw, c8, c9, da, bx, db, by, dc, B, dd, de, df int32
	var bz, dg, o int32
	var bA, ae, bB, dh, af, bC, bD, di, dj, dk, dl, bE, dm, bF, bG, dn int64
	var do, bH, dp int64
	var ag float32
	var ah, bI, bJ float64
	bK = m.G0
	e = bK - 32
	m.G0 = e
	ai = 1
	C = int32(uint32(l2) >> (uint(ai) % 32))
	bA = base.I64_extend_i32_u(C)
	b = l1
n:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if l2&ai != 0 {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	bN = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(bN)))
	if base.B2i32(uint32(an) < 25493792)|base.B2i32(25494656 <= uint32(an)) != 0 {
		y = am
		goto k
	}
	if l2&6 != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if D == 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ao&64 != 0 {
		goto D
	}
	n = bO
E:
	ap = ao & 1024
	if ap != 0 {
		goto F
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	E = bQ
G:
	if uint32((E-48)&65535) < 10 {
		goto o
	}
	aq = E & 65535
	switch aq - 73 {
	case 0, 5:
		goto o
	case 1, 2, 3, 4:
		goto g
	default:
	}
	if aq != 45 {
		goto g
	}
o:
	if ap != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n + D<<1
	m.StepsLeft = d - 1
	Fn6193(m, e, e+16)
	a = m.M
	d = m.StepsLeft
I:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bR == 0 {
		goto g
	}
	dh = *(*int64)(unsafe.Add(a, uint32(e)))
	af = dh
J:
	ar = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if ar != 0 {
		t = ar
		goto h
	}
	p = 0
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS-16))))
	if bT&8 != 0 {
		l = p
		goto c
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if bC&-4294967296 == -515396075520 {
		l = p
		goto c
	}
	as = base.I32_wrap_i64(bC)
	if as == 0 {
		l = p
		goto c
	}
	bD = *(*int64)(unsafe.Add(a, uint32(as+40)))
	if base.B2i32(bD&8 == 0) == 0 {
		goto K
	}
	if bD&16 == 0 {
		l = p
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if bU != 0 {
		l = p
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if bV != 0 {
		l = p
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if bW != 0 {
		l = 1
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	l = base.B2i32(bX != 0)
c:
	at = l
L:
	if at != 0 {
		goto l
	}
	x = 0
	bY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY-16))))
	if bZ&8 == x {
		t = x
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+16)))
	b0 = *(*int32)(unsafe.Add(a, uint32(au)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b2 != 25489056 {
		t = x
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if b3 == 0 {
		t = x
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(au+16)))
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b4)+8))))
	b6 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	s = *(*int32)(unsafe.Add(a, uint32(b8)))
	if base.B2i32(uint32(s) < 25493792)|base.B2i32(25494656 <= uint32(s)) != 0 {
		goto M
	}
	av = 25494368
	if uint32(s) < uint32(av) {
		goto N
	}
	aw = av
O:
	if uint32(s) < 25494080 {
		goto P
	}
	ax = aw
Q:
	F = base.I32_div_s(s-ax, int32(24))
	if base.B2i32(14 < uint32(F))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(F)%32))&1 == 0) != 0 {
		goto R
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[12])))
	ay = b9
S:
	ca = base.I32_div_u_s(b5-b6, ay)
	t = ca
h:
	if uint64(base.I64_extend_i32_u(t)) <= uint64(af) {
		goto l
	}
	h = base.I32_wrap_i64(af)
	cb = *(*int32)(unsafe.Add(a, uint32(b)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	G = *(*int32)(unsafe.Add(a, uint32(cc)))
	az = 25494368
	if uint32(G) < uint32(az) {
		goto T
	}
	aA = az
U:
	if uint32(G) < 25494080 {
		goto V
	}
	aB = aA
W:
	cd = base.I32_div_s(G-aB, int32(24))
	switch cd {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	case 7:
		goto ae
	case 8:
		goto af
	case 9, 10:
		aL = 0
		goto p
	case 11:
		goto ag
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599220
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = e + 32
	m.StepsLeft = d
	return o
ah:
	o = 0
	goto d
i:
	goto ah
ai:
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bz = *(*int32)(unsafe.Add(a, uint32(df)+20))
	if bz == 0 {
		b = B
		goto n
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	if dg == 0 {
		b = B
		goto n
	}
	goto i
l:
	*(*int64)(unsafe.Add(a, uint32(l3))) = -523986010112
	o = 1
	goto d
e:
	da = *(*int32)(unsafe.Add(a, uint32(b)))
	bx = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(db)+8))
	if by != 0 {
		goto aj
	}
q:
	B = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if B != 0 {
		goto ai
	}
	goto l
r:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if cZ&8 != 0 {
		goto ak
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(A+ab<<2)+44))
	r = c1
al:
	if r&24 == 0 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = -523986010112
	if r&16 != 0 {
		goto i
	}
	bu = 1
	if r&8 == 0 {
		o = bu
		goto d
	}
	ad = int32(uint32(r) >> 8)
	c5 = *(*int32)(unsafe.Add(a, uint32(b)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	bv = int32(uint32(c6)>>6) & 31
	if uint32(ad) < uint32(bv) {
		goto an
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bw = c7 + (ad-bv)<<3
ao:
	c8 = *(*int32)(unsafe.Add(a, uint32(bw)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if c9 != 0 {
		goto i
	}
	o = bu
	goto d
a:
	A = j
	ab = k
	goto r
s:
	j = br
	k = 1
	goto a
t:
	j = bq
	k = 2
	goto a
u:
	j = bp
	k = 3
	goto a
v:
	j = bo
	k = 4
	goto a
w:
	j = bn
	k = 5
	goto a
x:
	j = bm
	k = 6
	goto a
ap:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int64)(unsafe.Add(a, uint32(l3))) = ae
	o = 1
	goto d
k:
	cp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = cp & 15
	if i == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cq&64 != 0 {
		goto ar
	}
as:
	bk = 0
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cI == l2 {
		j = c
		k = bk
		goto a
	}
	if i == 1 {
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cJ == l2 {
		br = c
		goto s
	}
	if uint32(i) < 3 {
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cK == l2 {
		bq = c
		goto t
	}
	if i == 3 {
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cL == l2 {
		bp = c
		goto u
	}
	if uint32(i) < 5 {
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cM == l2 {
		bo = c
		goto v
	}
	if i == 5 {
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cN == l2 {
		bn = c
		goto w
	}
	if uint32(i) < 7 {
		goto f
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cO == l2 {
		bm = c
		goto x
	}
	if i == 7 {
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cP == l2 {
		bl = c
		goto at
	}
f:
	aa = c
au:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cQ&16 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cR == l2 {
		j = f
		k = bk
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cS == l2 {
		br = f
		goto s
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cT == l2 {
		bq = f
		goto t
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cU == l2 {
		bp = f
		goto u
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if cV == l2 {
		bo = f
		goto v
	}
	cW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if cW == l2 {
		bn = f
		goto w
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if cX == l2 {
		bm = f
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if cY != l2 {
		aa = f
		goto au
	}
	bl = f
at:
	j = bl
	k = 7
	goto a
g:
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	y = co
	goto k
C:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aj-12)))
	if uint32(C) < uint32(bL) {
		goto av
	}
aw:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	bM = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(bM)))
	if base.B2i32(uint32(al) < 25493792)|base.B2i32(25494656 <= uint32(al)) != 0 {
		y = ak
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = bA
	af = bA
	goto J
av:
	ae = *(*int64)(unsafe.Add(a, uint32(aj+C<<3)))
	bB = ae & -4294967296
	if base.B2i32(base.I32_wrap_i64(ae) != 1)&base.B2i32(bB == -506806140928) != 0 {
		goto ap
	}
	if bB != -506806140928 {
		goto aq
	}
	goto aw
D:
	n = l2 + 8
	goto E
F:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	E = bP
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n + D
	m.StepsLeft = d - 1
	Fn6195(m, e, e+24)
	a = m.M
	d = m.StepsLeft
	goto I
K:
	at = 1
	goto L
R:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ay = 1
	goto S
N:
	aw = 25494080
	goto O
P:
	ax = 25493792
	goto Q
m:
	o = I
	goto d
p:
	I = aL
	goto m
b:
	aL = 1
	goto p
X:
	cn = *(*int32)(unsafe.Add(a, uint32(b+40)))
	dn = int64(*(*int8)(unsafe.Add(a, uint32(cn+h))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dn&4294967295 | -541165879296
	goto b
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(cm+h<<1))))
	aF = aE << 16 & -2147483648
	q = aE & 32767
	if q != 0 {
		goto ax
	}
	aK = aF
ay:
	bF = base.I64_extend_i32_u(aK) << 32
	bJ = base.F64_reinterpret_i64(bF)
	if base.F64_ne(bJ, bJ) != 0 {
		goto az
	}
	bG = bF
aA:
	*(*int64)(unsafe.Add(a, uint32(l3))) = bG
	goto b
af:
	cl = *(*int32)(unsafe.Add(a, uint32(b+40)))
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(cl+h))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dm | -541165879296
	goto b
ae:
	ck = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ah = *(*float64)(unsafe.Add(a, uint32(ck+h<<3)))
	if base.F64_ne(ah, ah) != 0 {
		goto aB
	}
	bI = ah
aC:
	*(*float64)(unsafe.Add(a, uint32(l3))) = bI
	goto b
ad:
	cj = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ag = *(*float32)(unsafe.Add(a, uint32(cj+h<<2)))
	if base.F32_eq(ag, ag) != 0 {
		goto aD
	}
	*(*float64)(unsafe.Add(a, uint32(l3))) = math.Float64frombits(uint64(0x7ff8000000000000))
	goto b
ac:
	ci = *(*int32)(unsafe.Add(a, uint32(b+40)))
	H = *(*int32)(unsafe.Add(a, uint32(ci+h<<2)))
	if H < 0 {
		goto aE
	}
	bE = base.I64_extend_i32_u(H) | -541165879296
aF:
	*(*int64)(unsafe.Add(a, uint32(l3))) = bE
	goto b
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(b+40)))
	dl = int64(*(*uint32)(unsafe.Add(a, uint32(ch+h<<2))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dl | -541165879296
	goto b
aa:
	cg = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aD = 1
	dk = int64(*(*uint16)(unsafe.Add(a, uint32(cg+h<<(uint(aD)%32)))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dk | -541165879296
	I = aD
	goto m
Z:
	cf = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aC = 1
	dj = int64(*(*int16)(unsafe.Add(a, uint32(cf+h<<(uint(aC)%32)))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dj&4294967295 | -541165879296
	I = aC
	goto m
Y:
	ce = *(*int32)(unsafe.Add(a, uint32(b+40)))
	di = int64(*(*uint8)(unsafe.Add(a, uint32(ce+h))))
	*(*int64)(unsafe.Add(a, uint32(l3))) = di | -541165879296
	goto b
T:
	aA = 25494080
	goto U
V:
	aB = 25493792
	goto W
aE:
	bE = base.I64_reinterpret_f64(base.F64_convert_i32_u(H))
	goto aF
aD:
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_promote_f32(ag)
	goto b
aB:
	bI = math.Float64frombits(uint64(0x7ff8000000000000))
	goto aC
ax:
	aG = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(q)))%32)) | int64(aF))
	if uint32(q) <= 1023 {
		goto aG
	}
	aI = aG
	aJ = q
aH:
	aK = aI + aJ<<10
	goto ay
aG:
	aH = base.I32_clz(q) - 21
	aI = aG - aH<<20
	aJ = q << (uint(aH) % 32)
	goto aH
az:
	bG = 9221120237041090560
	goto aA
ar:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aM == 0 {
		goto aI
	}
	g = aM
aJ:
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if l2 != cs {
		goto aK
	}
	aO = g
aL:
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if aP != 0 {
		U = aP
		goto y
	}
	goto e
z:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= cF {
		goto aM
	}
aN:
	goto as
aI:
	m.StepsLeft = d - 1
	cr = Fn5470(m, c, l0)
	a = m.M
	d = m.StepsLeft
	if cr == 0 {
		goto z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aN == 0 {
		goto z
	}
	g = aN
	goto aJ
y:
	V = U & -8
	if V == 0 {
		goto e
	}
	bh = U & 7
	if base.B2i32(V == c)&base.B2i32(uint32(i) <= uint32(bh)) != 0 {
		goto e
	}
	A = V
	ab = bh
	goto r
aO:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if cu == 0 {
		goto aP
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	aR = 32 - aQ
	if u != 0 {
		goto aQ
	}
	aS = 0
aR:
	J = u + aS<<2
	aT = l2 & 7
	if aT != 0 {
		goto aS
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l2)))
	aU = 192
	if cw&aU == aU {
		goto aT
	}
	aV = 20
aU:
	cx = *(*int32)(unsafe.Add(a, uint32(l2+aV)))
	K = cx
A:
	aW = K * -1640531527
	if uint32(aW) <= 1 {
		goto aV
	}
	z = aW & -2
aW:
	aX = int32(uint32(z) >> (uint(aQ) % 32))
	aY = aX << 2
	L = J + aY
	N = aY + u
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if aZ == 0 {
		v = L
		w = N
		goto j
	}
	if z == aZ&-2 {
		goto aX
	}
aY:
	a1 = -1
	a2 = int32(int64(a1<<(uint(aR)%32)) ^ int64(a1))
	a3 = a2 & (aX + 1)
	a4 = a3 << 2
	a5 = J + a4
	O = a4 + u
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a6 == 0 {
		v = a5
		w = O
		goto j
	}
	P = 2
	Q = a5
	a7 = a6
	a8 = O
	a9 = a3
aZ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if z == a7&-2 {
		goto a0
	}
a1:
	bb = (P + a9) & a2
	bc = bb << 2
	bd = J + bc
	R = bc + u
	be = *(*int32)(unsafe.Add(a, uint32(R)))
	if be != 0 {
		P = P + 1
		Q = bd
		a7 = be
		a8 = R
		a9 = bb
		goto aZ
	}
	v = bd
	w = R
j:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(e))) = v
a2:
	do = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = do
	bH = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	S = 0
	bf = base.I32_wrap_i64(bH)
	if bf == S {
		T = S
		goto B
	}
	cA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bH)>>32)))))
	if uint32(cA) < 2 {
		T = S
		goto B
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bf)))
	T = cB
B:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if bg == 0 {
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if uint32(cD) < 2 {
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bg)))
	U = cE
	goto y
aK:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ct != l2 {
		goto aO
	}
	aO = g + 8
	goto aL
aP:
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto a2
aQ:
	aS = int32(1) << (uint(aR) % 32)
	goto aR
aS:
	if aT != 4 {
		K = l2 * -1640531527
		goto A
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l2^4)+8))
	K = cv
	goto A
aT:
	aV = 28
	goto aU
aV:
	z = -2
	goto aW
aX:
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	cy = *(*int32)(unsafe.Add(a, uint32(a0&-8+a0&7<<2)+4))
	if cy == l2 {
		v = L
		w = N
		goto j
	}
	goto aY
a0:
	ba = *(*int32)(unsafe.Add(a, uint32(Q)))
	cz = *(*int32)(unsafe.Add(a, uint32(ba&-8+ba&7<<2)+4))
	if cz == l2 {
		v = Q
		w = a8
		goto j
	}
	goto a1
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	W = l0 + 1104
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if W == cG {
		goto a3
	}
a4:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	Y = l0 + 1128
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if Y == cH {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto aN
a3:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = X + 3936
	bi = *(*int32)(unsafe.Add(a, uint32(X)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bi
	*(*int32)(unsafe.Add(a, uint32(bi))) = W
	*(*int32)(unsafe.Add(a, uint32(X)+3940)) = W
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = Z + 3816
	bj = *(*int32)(unsafe.Add(a, uint32(Z)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bj
	*(*int32)(unsafe.Add(a, uint32(bj))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+3820)) = Y
	goto a6
ak:
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(A+ab<<1)+36)))
	r = c0
	goto al
am:
	ac = int32(uint32(r) >> 8)
	c2 = *(*int32)(unsafe.Add(a, uint32(b)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	bs = int32(uint32(c3)>>6) & 31
	if uint32(ac) < uint32(bs) {
		goto a7
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bt = c4 + (ac-bs)<<3
a8:
	dp = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = dp
	o = 1
	goto d
a7:
	bt = b + ac<<3 + 16
	goto a8
an:
	bw = b + ad<<3 + 16
	goto ao
aj:
	dc = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if dc != 0 {
		goto i
	}
	goto q
	goto q
}
func Fn7406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cf, c, af, cg, ag, w, ax, ch, ci, cj, ay, ck, x, y, az, cl int32
	var cm, cn, aA, co, o, q, l, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, z, aR, cp, cq, cr, aS, cs, A, B int32
	var C, aT, ct, aU, d, D, E, cu, g, F, cv, cw, cx, G, aV, aW int32
	var aX, r, aY, aZ, H, a0, cy, cz, I, a1, a2, a3, cA, ah, a4, cB int32
	var s, cC, cD, cE, a5, a6, a7, cF, h, J, a8, cG, cH, cI, a9, cJ int32
	var cK, ba, e, K, cL, i, L, cM, cN, cO, N, bb, bc, bd, t, be int32
	var bf, O, bg, cP, cQ, P, bh, bi, bj, cR, ai, bk, cS, u, cT, cU int32
	var cV, bl, bm, bn, cW, j, Q, bo, cX, cY, cZ, bp, c0, c1, R, bq int32
	var c2, c3, c4, br, c5, S, bs, c6, c7, c8, bt, c9, bu, T, aj, da int32
	var bv, ak, bw, db, bx, dc, by, bz, dd, de, df, bA, bB, bC, U, bD int32
	var dg, dh, di, bE, dj, dk, bF, V, dl, W, bG, dm, dn, do, bH, X int32
	var dp, al, dq, n, bI, Y, dr, bJ, ds, dt, du, dv, dw, dx, bK, bL int32
	var dy, dz, Z, bM, dA, dB, dC, bN, dD, aa, bO, dE, dF, dG, bP, bQ int32
	var f, bR, bS, dH, dI, dJ, bT, dK, dL, bU, bV, bW, dM, bX, v, dN int32
	var dO, am, bY, dP, an, ao, bZ, b0, dQ, b1, ab, b2, dR, dS, dT, dU int32
	var ap, b3, dV, ac, dW, ad, b4, dX, dY, dZ, b5, d0, d1, ae, d2, k int32
	var d3, d4, b6, b7, b8, b9, aq, d5, d6, p, d7, ar, as, at, ca, d8 int64
	var au, cb, d9, cc, cd, av, ce, ea, eb, aw int64
	_ = d0
	cf = m.G0
	c = cf - 224
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if cg == ag {
		goto o
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ag + 1
	if 4 <= uint32(x) {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	l = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if q == l {
		goto d
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	aC = l + 1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aC
	aD = aB & 255
	if 0 <= aB {
		goto q
	}
	if q == aC {
		goto d
	}
	aE = aD & 127
	aF = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	aG = l + 2
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aG
	aH = aF & 255
	if 0 <= aF {
		goto r
	}
	if q == aG {
		goto d
	}
	aI = aH<<7&16256 | aE
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	aK = l + 3
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aK
	aL = aJ & 255
	if 0 <= aJ {
		goto s
	}
	if q == aK {
		goto d
	}
	aM = aL<<14&2080768 | aI
	aN = int32(*(*int8)(unsafe.Add(a, uint32(l)+3)))
	aO = l + 4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aO
	aP = aN & 255
	if 0 <= aN {
		goto t
	}
	if q == aO {
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l + 5
	if 15 < uint32(aQ) {
		goto d
	}
	aT = aP<<21&266338304 | aQ<<28 | aM
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aT
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 510
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(ct)+32))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = x & 1
	E = c + 208
	cu = m.G0
	g = cu - 48
	m.G0 = g
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F == cv {
		goto v
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if r&192 == 64 {
		goto w
	}
	m.StepsLeft = b - 1
	cA = Fn7081(m, d, g+44)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(g)+44))
	a4 = 0
	cB = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	s = cA & base.B2i32(a4 <= ah) & base.B2i32(uint32(ah) < uint32(cB))
	if s == a4 {
		goto x
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	d3 = int64(*(*uint32)(unsafe.Add(a, uint32(cF+ah<<2))))
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(D) | d3<<9 | 200
	h = s
a:
	m.G0 = g + 48
	if h == 0 {
		goto y
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(cK)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = base.B2i32(1 < uint32(x))
	cL = m.G0
	i = cL - 48
	m.G0 = i
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if L == cM {
		goto z
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if t&192 == 64 {
		goto A
	}
	m.StepsLeft = b - 1
	cR = Fn7081(m, e, i+44)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(i)+44))
	bk = 0
	cS = *(*int32)(unsafe.Add(a, uint32(ba)+24))
	u = cR & base.B2i32(bk <= ai) & base.B2i32(uint32(ai) < uint32(cS))
	if u == bk {
		goto B
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	d4 = int64(*(*uint32)(unsafe.Add(a, uint32(cW+ai<<2))))
	*(*int64)(unsafe.Add(a, uint32(l4))) = base.I64_extend_i32_u(K) | d4<<9 | 200
	j = u
b:
	m.G0 = i + 48
	if j == 0 {
		goto C
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+208))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if bq == 0 {
		goto D
	}
	br = bq
E:
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = b7
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b6
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b6
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b7
	m.StepsLeft = b - 1
	c5 = Fn7388(m, R, c1, br, c+40, c+32)
	a = m.M
	b = m.StepsLeft
	if c5 == 0 {
		goto F
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if uint32(bu) < uint32(T) {
		goto G
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if b4 != 0 {
		goto H
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	b5 = dX + dY - dZ
I:
	m.StepsLeft = b - 1
	d0 = Fn7050(m, ad, b5, 8481756)
	a = m.M
	b = m.StepsLeft
	k = 0
c:
	m.G0 = c + 224
	m.StepsLeft = b
	return k
o:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if ax != 0 {
		goto J
	}
	ch = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	ay = ch + ci - cj
K:
	m.StepsLeft = b - 1
	ck = Fn7050(m, w, ay, 8443900)
	a = m.M
	b = m.StepsLeft
	k = ck
	goto c
J:
	ay = ax
	goto K
p:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if az != 0 {
		goto L
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	aA = cl + cm - cn
M:
	m.StepsLeft = b - 1
	co = Fn7050(m, y, aA, 8443875)
	a = m.M
	b = m.StepsLeft
	k = co
	goto c
L:
	aA = az
	goto M
f:
	aT = int32(int64(A<<(uint(B)%32)) | int64(C))
	goto u
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aR != 0 {
		goto N
	}
	cp = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	aS = cp + cq - cr
O:
	m.StepsLeft = b - 1
	cs = Fn7050(m, z, aS, 8487996)
	a = m.M
	b = m.StepsLeft
	k = cs
	goto c
q:
	A = aD
	B = 0
	C = 0
	goto f
r:
	A = aH
	B = 7
	C = aE
	goto f
s:
	A = aL
	B = 14
	C = aI
	goto f
t:
	A = aP
	B = 21
	C = aM
	goto f
N:
	aS = aR
	goto O
v:
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8518933
	*(*int32)(unsafe.Add(a, uint32(g))) = cx + F - cw
	G = 0
	m.StepsLeft = b - 1
	aV = Fn5132(m, 8452102, g)
	a = m.M
	b = m.StepsLeft
	if aV == G {
		h = G
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	if aX == 0 {
		h = G
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
	h = G
	goto a
w:
	aY = F + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aY
	aZ = r - 105
	if uint32(aZ) <= 11 {
		goto P
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 8507669
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aY + cz - cy
	I = 0
	m.StepsLeft = b - 1
	a1 = Fn5132(m, 8452102, g+16)
	a = m.M
	b = m.StepsLeft
	if a1 == I {
		h = I
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1
	if a3 == 0 {
		h = I
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, a3)
	a = m.M
	b = m.StepsLeft
	h = I
	goto a
P:
	H = 1
	a0 = H << (uint(aZ) % 32)
	if a0&1854 != 0 {
		*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(r<<1|D) & 255
		h = H
		goto a
	}
	if a0&192 == 0 {
		*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(r<<1|D) & 255
		h = H
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(r<<1|D) & 255
	h = H
	goto a
x:
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 8400594
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = cD + cE - cC
	m.StepsLeft = b - 1
	a5 = Fn5132(m, 8452102, g+32)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		h = s
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5
	if a7 == 0 {
		h = s
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
	h = s
	goto a
y:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if a8 != 0 {
		goto Q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	a9 = cG + cH - cI
R:
	m.StepsLeft = b - 1
	cJ = Fn7050(m, J, a9, 8507943)
	a = m.M
	b = m.StepsLeft
	k = cJ
	goto c
Q:
	a9 = a8
	goto R
z:
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8518933
	*(*int32)(unsafe.Add(a, uint32(i))) = cO + L - cN
	N = 0
	m.StepsLeft = b - 1
	bb = Fn5132(m, 8452102, i)
	a = m.M
	b = m.StepsLeft
	if bb == N {
		j = N
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb
	if bd == 0 {
		j = N
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
	j = N
	goto b
A:
	be = L + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = be
	bf = t - 105
	if uint32(bf) <= 11 {
		goto S
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 8507669
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = be + cQ - cP
	P = 0
	m.StepsLeft = b - 1
	bh = Fn5132(m, 8452102, i+16)
	a = m.M
	b = m.StepsLeft
	if bh == P {
		j = P
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh
	if bj == 0 {
		j = P
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
	j = P
	goto b
S:
	O = 1
	bg = O << (uint(bf) % 32)
	if bg&1854 != 0 {
		*(*int64)(unsafe.Add(a, uint32(l4))) = base.I64_extend_i32_u(t<<1|K) & 255
		j = O
		goto b
	}
	if bg&192 == 0 {
		*(*int64)(unsafe.Add(a, uint32(l4))) = base.I64_extend_i32_u(t<<1|K) & 255
		j = O
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = base.I64_extend_i32_u(t<<1|K) & 255
	j = O
	goto b
B:
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 8400594
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = cU + cV - cT
	m.StepsLeft = b - 1
	bl = Fn5132(m, 8452102, i+32)
	a = m.M
	b = m.StepsLeft
	if bl == 0 {
		j = u
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl
	if bn == 0 {
		j = u
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bn)
	a = m.M
	b = m.StepsLeft
	j = u
	goto b
C:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if bo != 0 {
		goto T
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	bp = cX + cY - cZ
U:
	m.StepsLeft = b - 1
	c0 = Fn7050(m, Q, bp, 8507333)
	a = m.M
	b = m.StepsLeft
	k = c0
	goto c
T:
	bp = bo
	goto U
D:
	c2 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(R)))
	br = c2 + c3 - c4
	goto E
F:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if bs != 0 {
		goto V
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(S)))
	bt = c6 + c7 - c8
W:
	m.StepsLeft = b - 1
	c9 = Fn7050(m, S, bt, 8513624)
	a = m.M
	b = m.StepsLeft
	k = c9
	goto c
V:
	bt = bs
	goto W
X:
	d1 = m.G0
	ae = d1 - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(ae))) = V
	m.StepsLeft = b - 1
	d2 = Fn10873(m, 8584077, ae)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = d2
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aj = T + (bu ^ -1)
	if uint32(aj) < uint32(T) {
		goto Y
	}
	dV = m.G0
	ac = dV - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(ac))) = aj
	m.StepsLeft = b - 1
	dW = Fn10873(m, 8584077, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = dW
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+208))
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	da = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	bv = da + aj<<4
	aq = *(*int64)(unsafe.Add(a, uint32(bv)))
	ak = base.I32_wrap_i64(aq)
	bw = ak & 3
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+13)))
	if db == 2 {
		goto Z
	}
	switch bw - 1 {
	case 0:
		goto aa
	case 1, 2:
		goto ab
	default:
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if bD != 0 {
		goto ac
	}
	dg = *(*int32)(unsafe.Add(a, uint32(U)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(U)+8))
	di = *(*int32)(unsafe.Add(a, uint32(U)))
	bE = dg + dh - di
ad:
	m.StepsLeft = b - 1
	dj = Fn7050(m, U, bE, 8445555)
	a = m.M
	b = m.StepsLeft
	k = dj
	goto c
l:
	if 1 < uint32(x) {
		goto ae
	}
	as = b8
af:
	if l1 != 0 {
		goto ag
	}
	at = as
ah:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if bG == 0 {
		goto ai
	}
	bH = bG
aj:
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar
	X = 0
	m.StepsLeft = b - 1
	dp = Fn7388(m, W, dl, bH, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	if dp == X {
		k = X
		goto c
	}
	ca = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = ca
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ca
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = 510
	al = c + 216
	dq = m.G0
	n = dq - 32
	m.G0 = n
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if bI != 0 {
		goto ak
	}
m:
	bO = 0
	m.StepsLeft = b - 1
	Fn10874(m, bO, bO)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
al:
	dk = *(*int32)(unsafe.Add(a, uint32(bB)))
	bF = bC - 1
	d7 = *(*int64)(unsafe.Add(a, uint32(dk+bF<<3)))
	V = bF
	ar = d7
	goto l
am:
	V = 0
	ar = int64(uint64(p) >> 2)
	goto l
e:
	*(*int64)(unsafe.Add(a, uint32(l5))) = p
	bA = base.I32_wrap_i64(p)
	switch bA&3 - 1 {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	default:
		goto k
	}
ap:
	df = *(*int32)(unsafe.Add(a, uint32(bx)))
	d6 = *(*int64)(unsafe.Add(a, uint32(df)))
	p = d6<<2 | 1
	goto e
Z:
	if bw != 2 {
		goto i
	}
	bx = ak & -4
	dc = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	switch dc {
	case 0:
		goto i
	case 1:
		goto ap
	default:
	}
	p = aq & 4294967295
	goto e
ab:
	by = ak & -4
	bz = by + 144
	dd = *(*int32)(unsafe.Add(a, uint32(by)+148))
	switch dd {
	case 0:
		goto i
	case 1:
		goto aq
	default:
	}
	p = base.I64_extend_i32_u(bz | 2)
	goto e
aa:
	p = aq&-4 | 1
	goto e
aq:
	de = *(*int32)(unsafe.Add(a, uint32(bz)))
	d5 = *(*int64)(unsafe.Add(a, uint32(de)))
	p = d5<<2 | 1
	goto e
an:
	bB = bA & -4
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if bC != 0 {
		goto al
	}
	goto k
ao:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bE = bD
	goto ad
ae:
	as = b8 & -2
	goto af
ag:
	at = b9
	goto ah
ai:
	dm = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(W)+8))
	do = *(*int32)(unsafe.Add(a, uint32(W)))
	bH = dm + dn - do
	goto aj
ar:
	if aa == 0 {
		k = X
		goto c
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(c)+208))
	cc = *(*int64)(unsafe.Add(a, uint32(c)+216))
	if cc&510 == 256 {
		goto as
	}
	cd = cc
at:
	*(*int64)(unsafe.Add(a, uint32(l3))) = cd
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 != 0 {
		goto au
	}
	av = b9
av:
	*(*int64)(unsafe.Add(a, uint32(dE+dF<<3))) = av
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dG + bP
	bQ = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bQ
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 68719476736
	f = c + 48
	ce = *(*int64)(unsafe.Add(a, uint32(l5)))
	bR = base.I32_wrap_i64(ce)
	switch bR&3 - bP {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	default:
	}
az:
	ab = 1
j:
	if ab != 0 {
		goto aA
	}
	ap = X
aB:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if b3 == bQ {
		k = ap
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, b3)
	a = m.M
	b = m.StepsLeft
	k = ap
	goto c
g:
	m.G0 = n + 32
	goto ar
h:
	au = *(*int64)(unsafe.Add(a, uint32(al)))
	if au&510 == 256 {
		aa = 1
		goto g
	}
	cb = *(*int64)(unsafe.Add(a, uint32(c+8)))
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if bM == 0 {
		goto aC
	}
	bN = bM
aD:
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cb
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(n))) = cb
	m.StepsLeft = b - 1
	dD = Fn7388(m, Z, dz, bN, n+8, n)
	a = m.M
	b = m.StepsLeft
	aa = dD
	goto g
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	bJ = dr + bI<<4
	ds = *(*int32)(unsafe.Add(a, uint32(bJ-8)))
	if Y == ds {
		goto aE
	}
	if Y == 0 {
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d8 = *(*int64)(unsafe.Add(a, uint32(dx+Y<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(al))) = d8
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bK == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bK - 1
	goto h
aF:
	if Y != 0 {
		goto aG
	}
	bL = 8485692
aH:
	m.StepsLeft = b - 1
	dy = Fn7124(m, l0, bL)
	a = m.M
	b = m.StepsLeft
	if dy != 0 {
		goto h
	}
	aa = 0
	goto g
aE:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bJ-4))))
	if dt != 1 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(al))) = 256
	du = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(dv+1) <= uint32(du) {
		goto h
	}
	m.StepsLeft = b - 1
	dw = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if dw != 0 {
		goto h
	}
	aa = 0
	goto g
aG:
	bL = 8484990
	goto aH
aC:
	dA = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(Z)))
	bN = dA + dB - dC
	goto aD
as:
	cd = d9
	goto at
au:
	av = as
	goto av
ay:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bV = bR & -4
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	dM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if uint32(dM) < uint32(bX+v) {
		goto aI
	}
	am = bX
aJ:
	if v != 0 {
		goto aK
	}
	b1 = am
aL:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b1 + v
	goto az
aw:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bS == dH {
		goto aM
	}
	bT = bS
aN:
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(dK+bT<<3))) = int64(uint64(ce) >> 2)
	dL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dL + bU
	ab = bU
	goto j
aM:
	m.StepsLeft = b - 1
	dI = Fn7060(m, f, 1)
	a = m.M
	b = m.StepsLeft
	if dI != 0 {
		dJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
		bT = dJ
		goto aN
	}
	ab = 0
	goto j
aI:
	m.StepsLeft = b - 1
	dN = Fn7060(m, f, v)
	a = m.M
	b = m.StepsLeft
	if dN != 0 {
		dO = *(*int32)(unsafe.Add(a, uint32(f)+4))
		am = dO
		goto aJ
	}
	ab = 0
	goto j
aK:
	bY = 3
	dP = *(*int32)(unsafe.Add(a, uint32(f)))
	an = bW
	ao = dP + am<<(uint(bY)%32)
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(ao))) = ea
	bZ = 8
	b0 = an + bZ
	if uint32(b0) < uint32(bW+v<<(uint(bY)%32)) {
		an = b0
		ao = ao + bZ
		goto aO
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b1 = dQ
	goto aL
aA:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(b2) <= uint32(V) {
		goto X
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(dR+V<<3))) = av
	dS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	switch dS {
	case 0:
		aw = 0
		goto n
	case 1:
		goto aP
	default:
	}
	aw = base.I64_extend_i32_u(c + 48 | 2)
n:
	m.StepsLeft = b - 1
	dU = Fn7123(m, l0, aw, 1)
	a = m.M
	b = m.StepsLeft
	ap = dU
	goto aB
aP:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eb = *(*int64)(unsafe.Add(a, uint32(dT)))
	aw = eb<<2 | 1
	goto n
H:
	b5 = b4
	goto I
}
func Fn7442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aX, b, aY, Z, j, aZ, A, a0, h, a1, aa, ab, u, a2, B, ac int32
	var a3, o, v, a4, C, a5, a6, a7, a8, a9, ba, bb, bc, bd, ad, be int32
	var ae, bf, D, E, F, G, af, bg, bh, ag, ah, ai, aj, bi, H, bj int32
	var bk, ak, w, p, al, q, x, bl, I, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, d, am, k, an, bw, bx, ao, J, K, L, ap, by, bz int32
	var bA, bB, bC, aq, ar, bD, bE, N, as, at, bF, bG, i, bH, au, bI int32
	var bJ, av, bK, O, bL, bM, aw, y, r, ax, s, z, bN, P, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, e, ay, l, az, bY, bZ, aA, Q int32
	var R, S, aB, b0, b1, b2, b3, b4, t, b5, b6, b7, aC, aD, b8, b9 int32
	var T, ca, f, aE, aF, cb, cc, cd, ce, cf, cg, aG, ch, ci, U, cj int32
	var g, aH, aI, ck, cl, cm, cn, co, cp, aJ, cq, cr, cs, aK, ct, cu int32
	var cv, cw, aL, aM, aN, aO, cx, cy, cz, aP, aQ, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, n int32
	var aR, aS, V, aT, W, X, cW, cX, aU, cY, aV, Y, cZ, c0, aW int64
	aX = m.G0
	b = aX - 128
	m.G0 = b
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 68
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25380808
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 | 1
	Z = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	j = b + 76
	m.StepsLeft = c - 1
	aZ = Fn7583(m, l0, l2, j)
	a = m.M
	c = m.StepsLeft
	if aZ != 0 {
		goto n
	}
	H = 0
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25380808
	bj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Z != ak {
		goto p
	}
q:
	if H == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(H) | -498216206336
	p = 0
	al = w + 16
	aS = *(*int64)(unsafe.Add(a, uint32(al)))
	if uint64(aS) < 18446743571198377984 {
		goto d
	}
	q = base.I32_wrap_i64(aS)
	x = q & -1048576
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if bl != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(x)+32))
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)+8))))
	if bm == 0 {
		goto d
	}
	bn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(bn)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if bo == 1 {
		goto r
	}
s:
	bt = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu<<2)+uint32(_consts[9])))
	m.StepsLeft = c - 1
	Fn3508(m, bt, q, bv)
	a = m.M
	c = m.StepsLeft
d:
	V = *(*int64)(unsafe.Add(a, uint32(b - -64)))
	*(*int64)(unsafe.Add(a, uint32(al))) = V
	if uint64(V) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(V)&-1048576)))
	if d == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if am != w {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(p) < uint32(k) {
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ao = bx + k
	if uint32(ao) < uint32(p) {
		goto h
	}
	J = 1
	K = ao
u:
	if uint32(p) < uint32(k) {
		goto v
	}
	L = k
w:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = L
	if uint32(J) < uint32(K) {
		goto x
	}
	ap = J
y:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ap - L
z:
	aT = -541165879296
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	X = W & -4294967296
	if X != -523986010112 {
		goto A
	}
	aW = aT
B:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(cx+32))) = aW
	n = 1
e:
	m.G0 = b + 128
	m.StepsLeft = c
	return n
n:
	A = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = c - 1
	h = Fn1181(m, l0, a0, A, A)
	a = m.M
	c = m.StepsLeft
	if h == A {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = a1 - 16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(u) < uint32(ab) {
		goto C
	}
	ae = aa
D:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = u
	bf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bf == 0 {
		goto l
	}
	D = 0
	E = D
	F = D
	G = D
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(af-16)))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bh+E)))
	*(*int64)(unsafe.Add(a, uint32(af+F))) = base.I64_extend_i32_u(ag) | -489626271744
	ah = *(*int32)(unsafe.Add(a, uint32(ag&-1048576)))
	if ah != 0 {
		goto F
	}
G:
	aj = G + 1
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(aj) < uint32(bi) {
		E = E + 4
		F = F + 8
		G = aj
		goto E
	}
l:
	H = h
	goto o
C:
	a2 = m.G1
	B = u << 3
	ac = ab - u
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aR = *(*int64)(unsafe.Add(a, uint32(a3+B)))
	if uint64(aR) < 18446743571198377984 {
		goto f
	}
	o = base.I32_wrap_i64(aR)
	v = o & -1048576
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a4 != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(v)+32))
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	if a5 == 0 {
		goto f
	}
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(a6)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto f
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if a7 == 1 {
		goto I
	}
J:
	bb = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[9])))
	m.StepsLeft = c - 1
	Fn3508(m, bb, o, bd)
	a = m.M
	c = m.StepsLeft
f:
	ad = ac - 1
	if ad != 0 {
		B = B + 8
		ac = ad
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = be - 16
	goto D
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+68))
	ba = *(*int32)(unsafe.Add(a, uint32(a2+172)))
	if a9 != ba {
		goto f
	}
	goto J
F:
	ai = 1
	m.StepsLeft = c - 1
	Fn1174(m, ah, h, ai, G+int32(uint32(bg)>>21), ai)
	a = m.M
	c = m.StepsLeft
	goto G
p:
	m.StepsLeft = c - 1
	Fn1062(m, ak)
	a = m.M
	c = m.StepsLeft
	goto q
c:
	n = 0
	goto e
r:
	bp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+68))
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br+172)))
	if bq != bs {
		goto d
	}
	goto s
K:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto z
h:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if by != 1 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if bz != 0 {
		goto a
	}
	if am != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = w
	bB = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bB) < uint32(bC) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto a
t:
	an = 1
	if uint32(an) < uint32(k) {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+196))
	J = an
	K = bw + k
	goto u
v:
	L = p
	goto w
x:
	ap = K
	goto y
L:
	m.StepsLeft = c - 1
	bA = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if bA == 0 {
		goto K
	}
	goto M
N:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	goto c
O:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	n = t
	goto e
P:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	n = t
	goto e
Q:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	n = t
	goto e
R:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	n = O
	goto e
S:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP
	goto c
T:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aP = cz
	aQ = cy
	goto m
A:
	if X == -498216206336 {
		goto U
	}
	if W&-17179869184 == -532575944704 {
		goto V
	}
	m.StepsLeft = c - 1
	bE = Fn6871(m, l0, l3)
	a = m.M
	c = m.StepsLeft
	N = bE
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	as = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	if N == 0 {
		aP = at
		aQ = as
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25523500
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2
	cW = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cW
	i = b + 72
	m.StepsLeft = c - 1
	bH = Fn7685(m, l0, i, bG+1956, b+8, 540, b+56)
	a = m.M
	c = m.StepsLeft
	if bH == 0 {
		goto T
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(au) <= 1 {
		goto X
	}
	aU = aT
Y:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25530196
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2
	cY = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b))) = cY
	av = b + 56
	m.StepsLeft = c - 1
	bK = Fn7685(m, l0, i, bJ+1032, b, 540, av)
	a = m.M
	c = m.StepsLeft
	if bK == 0 {
		goto S
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 24
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	m.StepsLeft = c - 1
	bM = Fn7687(m, l0, i, 1, b+52)
	a = m.M
	c = m.StepsLeft
	if bM == O {
		goto R
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw != 0 {
		goto Z
	}
aa:
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(t)
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	b7 = Fn7701(m, l0, i, b6+1308, b+56)
	a = m.M
	c = m.StepsLeft
	if b7 == t {
		goto Q
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	aD = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(aD)
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[7])))
	T = b + 42
	ca = m.G0
	f = ca - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 25523520
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 3
	cZ = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cZ
	m.StepsLeft = c - 1
	aE = Fn7685(m, l0, i, b9+164, f+8, 540, f+28)
	a = m.M
	c = m.StepsLeft
	if aE == aD {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if uint32(aF) <= 2 {
		goto ab
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if cd == 0 {
		goto i
	}
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+1)) = uint8(ce)
i:
	m.G0 = f + 32
	if aE == 0 {
		goto P
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	aG = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(aG)
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[7])))
	U = b + 40
	cj = m.G0
	g = cj - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 25523548
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 4
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = c0
	m.StepsLeft = c - 1
	aH = Fn7685(m, l0, i, ci+1632, g+8, 540, g+28)
	a = m.M
	c = m.StepsLeft
	if aH == aG {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if uint32(aI) <= 3 {
		goto ac
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if cm == 0 {
		goto j
	}
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(U)+1)) = uint8(cn)
j:
	m.G0 = g + 32
	if aH == 0 {
		goto O
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	aJ = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+38)) = uint16(aJ)
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	cs = Fn7701(m, l0, i, cr+820, b+38)
	a = m.M
	c = m.StepsLeft
	if cs == aJ {
		goto N
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	if 256 <= uint32(aK) {
		goto ad
	}
	aL = 0
ae:
	if 256 <= uint32(aC) {
		goto af
	}
	aM = 0
ag:
	if cg != 0 {
		goto ah
	}
	aN = 0
ai:
	if cp != 0 {
		goto aj
	}
	aO = 0
ak:
	aW = base.I64_extend_i32_u(aL) | (aU | base.I64_extend_i32_u(aM) | base.I64_extend_i32_u(aN)&255<<7 | base.I64_extend_i32_u(aO)&255<<1)
	goto B
U:
	N = base.I32_wrap_i64(W)
	goto W
V:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8428180
	if X == -532575944704 {
		goto al
	}
	aq = 8529440
am:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = 16
	m.StepsLeft = c - 1
	Fn11038(m, l0, ar, b+ar, 1)
	a = m.M
	c = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = bD
	goto c
al:
	aq = 8480040
	goto am
X:
	cX = int64(*(*int8)(unsafe.Add(a, uint32(au)+uint32(_consts[19]))))
	aU = cX&4294967295 | -541165879296
	goto Y
Z:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(aw) | -489626271744
	r = 1
	ax = y + 24
	aV = *(*int64)(unsafe.Add(a, uint32(ax)))
	if uint64(aV) < 18446743571198377984 {
		goto g
	}
	s = base.I32_wrap_i64(aV)
	z = s & -1048576
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if bN != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(z)+32))
	bO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+8))))
	if bO == 0 {
		goto g
	}
	bP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(bP)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto g
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if bQ == 1 {
		goto an
	}
ao:
	bV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW<<2)+uint32(_consts[9])))
	m.StepsLeft = c - 1
	Fn3508(m, bV, s, bX)
	a = m.M
	c = m.StepsLeft
g:
	Y = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(ax))) = Y
	if uint64(Y) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Y)&-1048576)))
	if e == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if ay != y {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(r) < uint32(l) {
		goto ap
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aA = bZ + l
	if uint32(aA) < uint32(r) {
		goto k
	}
	Q = 2
	R = aA
aq:
	if uint32(r) < uint32(l) {
		goto ar
	}
	S = l
as:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = S
	if uint32(Q) < uint32(R) {
		goto at
	}
	aB = Q
au:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = aB - S
av:
	goto aa
an:
	bR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+68))
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT+172)))
	if bS != bU {
		goto g
	}
	goto ao
aw:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto av
k:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if b0 != 1 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(y&-1048576)))
	if b1 != 0 {
		goto b
	}
	if ay != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = y
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(b3) < uint32(b4) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto b
ap:
	az = 2
	if uint32(az) < uint32(l) {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+196))
	Q = az
	R = bY + l
	goto aq
ar:
	S = r
	goto as
at:
	aB = R
	goto au
ax:
	m.StepsLeft = c - 1
	b2 = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if b2 == 0 {
		goto aw
	}
	goto ay
ab:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[20]))))
	cc = cb | 256
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(cc)
	goto i
ac:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[21]))))
	cl = ck | 256
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(cl)
	goto j
ad:
	aL = (16 - aK<<3) & 2040
	goto ae
af:
	aM = (64 - aC<<5) & 8160
	goto ag
ah:
	aN = cf
	goto ai
aj:
	aO = co
	goto ak
}
func Fn8028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ar, b, f, g, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, n, w, x, y, aI, aJ, aK, aL, aM, aN, z, aO int32
	var o, A, B, C, aP, aQ, aR, aS, aT, aU, D, aV, E, p, aW, aX int32
	var aY, F, aZ, a0, d, a1, a2, G, H, I, a3, J, K, L, N, a4 int32
	var O, P, q, a5, Q, R, a6, a7, S, T, r, U, k, a8, V, a9 int32
	var e, ba, bb, W, X, Y, bc, Z, aa, ab, ac, bd, ad, ae, s, be int32
	var af, ag, bf, bg, ah, ai, t, aj, l, bh, ak, bi, bj, bk, bl, bm int32
	var bn, bo, bp, h int32
	var i, j, bq, br, bs, bt, bu, bv, bw, bx, by, bz, al, am, an, u int64
	var bA, bB, bC, bD, ao, ap, aq, v int64
	ar = m.G0
	b = ar - 96
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f != g {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if as != at {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if au != av {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aw != ax {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if ay != az {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if aA != aB {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if aC != aD {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if aE != aF {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if aG != aH {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+40)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l5)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(l5)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(l5)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l5))) = i
	h = 1
e:
	m.G0 = b + 96
	m.StepsLeft = c
	return h
c:
	if uint32(f+271820) < 547580 {
		goto d
	}
	if f < 0 {
		goto g
	}
	if f != 275760 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z == 9 {
		goto h
	}
	if 9 < z {
		goto a
	}
d:
	if uint32(g+271820) < 547580 {
		goto b
	}
	if g < 0 {
		goto i
	}
	if g != 275760 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if D == 9 {
		goto j
	}
	if D < 10 {
		goto b
	}
a:
	E = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 755, E, 1)
	a = m.M
	c = m.StepsLeft
	h = E
	goto e
b:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	aW = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	m.StepsLeft = c - 1
	aX = Fn8029(m, l0, l1, l2, l3, aW, b+48)
	a = m.M
	c = m.StepsLeft
	if aX == p {
		h = p
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aY != 11 {
		goto f
	}
	F = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if aZ != F {
		goto f
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l5)+40)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l5)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l5)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l5)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bv
	h = F
	goto e
g:
	if f != -271821 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if base.B2i32(n == 4)&base.B2i32(w == 19) == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aI != 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aJ != 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aK != 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if aL != 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if aM != 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aN != 0 {
		goto d
	}
	goto a
k:
	x = 4
	if n == x {
		goto l
	}
	y = base.B2i32(x < n)
m:
	if y != 0 {
		goto d
	}
	goto a
l:
	y = base.B2i32(19 < w)
	goto m
h:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aO < 14 {
		goto d
	}
	goto a
i:
	if g != -271821 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if base.B2i32(o == 4)&base.B2i32(A == 19) == 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aP != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aQ != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if aR != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if aS != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if aT != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if aU != 0 {
		goto b
	}
	goto a
n:
	B = 4
	if o == B {
		goto o
	}
	C = base.B2i32(B < o)
p:
	if C != 0 {
		goto b
	}
	goto a
o:
	C = base.B2i32(19 < A)
	goto p
j:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 14 <= aV {
		goto a
	}
	goto b
f:
	bw = int64(*(*int32)(unsafe.Add(a, uint32(l1)+24)))
	bx = int64(*(*int32)(unsafe.Add(a, uint32(l1)+16)))
	by = int64(*(*int32)(unsafe.Add(a, uint32(l1)+12)))
	bz = int64(*(*int32)(unsafe.Add(a, uint32(l1)+20)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = base.I32_rem_s(d, int32(100))
	if a2 != 0 {
		goto q
	}
	G = 15
r:
	if G&d != 0 {
		goto s
	}
	H = 25534708
t:
	I = 4
	a3 = *(*int32)(unsafe.Add(a, uint32(a1<<2+H-I)))
	J = d - 1601
	K = 400
	L = base.I32_div_s(J, K)
	N = d - 1901
	a4 = base.I32_div_s(N, int32(-100))
	O = d - 1969
	P = base.I32_div_s(O, I)
	q = 31
	a5 = base.I32_rem_s(N, int32(100))
	al = bw + (bx*60000 + by*3600000 + bz*1000) + base.I64_extend_i32_s(a0+(d*365+a3+L+a4+P)+(J-L*K)>>(uint(q)%32)+int32(uint32(a5)>>(uint(q)%32))+(O-P<<2)>>(uint(q)%32)-719051)*86400000
	am = 1000
	an = base.I64_div_s(al, am)
	u = al - an*am
	Q = base.I32_wrap_i64(u)
	if u < 0 {
		goto u
	}
	R = Q
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	S = a6 + a7*1000
	T = 0
	if T < S {
		goto w
	}
	r = T
x:
	if 999999 <= r {
		goto y
	}
	U = r
z:
	k = R*1000000 + U
	a8 = base.B2i32(999999999 < uint32(k))
	if 999999999 < uint32(k) {
		goto A
	}
	V = k
B:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(a8) + (u>>63 + an)
	bA = int64(*(*int32)(unsafe.Add(a, uint32(l2)+24)))
	bB = int64(*(*int32)(unsafe.Add(a, uint32(l2)+16)))
	bC = int64(*(*int32)(unsafe.Add(a, uint32(l2)+12)))
	bD = int64(*(*int32)(unsafe.Add(a, uint32(l2)+20)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bb = base.I32_rem_s(e, int32(100))
	if bb != 0 {
		goto C
	}
	W = 15
D:
	if W&e != 0 {
		goto E
	}
	X = 25534708
F:
	Y = 4
	bc = *(*int32)(unsafe.Add(a, uint32(ba<<2+X-Y)))
	Z = e - 1601
	aa = 400
	ab = base.I32_div_s(Z, aa)
	ac = e - 1901
	bd = base.I32_div_s(ac, int32(-100))
	ad = e - 1969
	ae = base.I32_div_s(ad, Y)
	s = 31
	be = base.I32_rem_s(ac, int32(100))
	ao = bA + (bB*60000 + bC*3600000 + bD*1000) + base.I64_extend_i32_s(a9+(e*365+bc+ab+bd+ae)+(Z-ab*aa)>>(uint(s)%32)+int32(uint32(be)>>(uint(s)%32))+(ad-ae<<2)>>(uint(s)%32)-719051)*86400000
	ap = 1000
	aq = base.I64_div_s(ao, ap)
	v = ao - aq*ap
	af = base.I32_wrap_i64(v)
	if v < 0 {
		goto G
	}
	ag = af
H:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ah = bf + bg*1000
	ai = 0
	if ai < ah {
		goto I
	}
	t = ai
J:
	if 999999 <= t {
		goto K
	}
	aj = t
L:
	l = ag*1000000 + aj
	bh = base.B2i32(999999999 < uint32(l))
	if 999999999 < uint32(l) {
		goto M
	}
	ak = l
N:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(bh) + (v>>63 + aq)
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 25536236
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(l4)))
	bm = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = c - 1
	bn = Fn7838(m, l0, b+48, b+32, b+16, l1, b+12, l3, bj, bk, bl, bm, l5)
	a = m.M
	c = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	h = bn
	goto e
q:
	G = 3
	goto r
s:
	H = 25534656
	goto t
u:
	R = Q + 1000
	goto v
w:
	r = S
	goto x
y:
	U = 999999
	goto z
A:
	V = k - 1000000000
	goto B
C:
	W = 3
	goto D
E:
	X = 25534656
	goto F
G:
	ag = af + 1000
	goto H
I:
	t = ah
	goto J
K:
	aj = 999999
	goto L
M:
	ak = l - 1000000000
	goto N
}
func Fn8312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aI, b, S, T, U, o, aJ, V, W, p, X, Y, aK, Z, aa, aL int32
	var z, q, A, ab, aM, aN, j, ac, r, aO, aP, k, B, aQ, e, aR int32
	var aS, ad, C, ae, aT, af, ag, aU, aV, aW, aX, ah, D, aY, aZ, a0 int32
	var a1, E, a2, ai, aj, a3, h, F, a4, a5, a6, a7, s, a8, d, a9 int32
	var ak, al, am, G, ba, an, bb, ao, bc, bd, be, bf, ap, bg, g, t int32
	var bh, aq, H, u, bi, l, f, ar, i, as, bj, bk, at, I, J, K int32
	var au, bl, bm, bn, bo, bp, bq, v, br, bs, w, bt, bu, av, bv, bw int32
	var aw, bx, by, bz, bA, n, bB, bC, ax int32
	var bD, bE, bF, ay, az, x, bG, aA, bH, aB, bI, L, aC, y, aD, aE int64
	var aF, aG, N, O, aH, P, Q, bJ, R int64
	aI = m.G0
	b = aI - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	S = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	T = base.B2i32(bD == -506806140923)
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(T)
	if T == 0 {
		goto o
	}
	if l1 != 0 {
		goto p
	}
	U = 8637704
q:
	m.StepsLeft = c - 1
	o = Fn5385(m, l0, U)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	if o == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(V) < 3 {
		goto b
	}
	if V != 3 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if W != 0 {
		goto s
	}
	p = 4
t:
	X = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(X) < 468 {
		goto b
	}
	if X != 468 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(Y) < 1612066641 {
		goto b
	}
	if Y != 1612066641 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(aK) < 1862270977 {
		goto b
	}
d:
	Z = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 730, Z, 1)
	a = m.M
	c = m.StepsLeft
	n = Z
c:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	ax = n
u:
	m.G0 = b + 128
	m.StepsLeft = c
	return ax
v:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8510998
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b+16, 1)
	a = m.M
	c = m.StepsLeft
	ax = 0
	goto u
p:
	U = S
	goto q
r:
	n = 0
	goto c
b:
	aa = l2 + 24
	aL = base.B2i32(1 < uint32(l1))
	if 1 < uint32(l1) {
		goto w
	}
	z = 8637704
x:
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(z)+4)))
	if bE<<32 != -489626271744 {
		goto y
	}
	if aL == 0 {
		goto v
	}
	bF = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*uint32)(unsafe.Add(a, uint32(b)+100)) = uint32(bF)
	ab = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 76
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25542424
	j = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	ac = 0
	r = b + 84
	m.StepsLeft = c - 1
	aO = Fn8263(m, l0, b+100, r)
	a = m.M
	c = m.StepsLeft
	if aO != 0 {
		goto z
	}
	aw = ac
A:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	n = aw
	goto c
s:
	p = W
	goto t
w:
	z = aa
	goto x
y:
	q = 0
	m.StepsLeft = c - 1
	A = Fn6416(m, l0, q, z, 25355324)
	a = m.M
	c = m.StepsLeft
	if A == q {
		n = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	m.StepsLeft = c - 1
	Fn11038(m, l0, 53, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, A)
	a = m.M
	c = m.StepsLeft
	n = q
	goto c
z:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25536236
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	B = b + 68
	aQ = m.G0
	e = aQ - 32
	m.G0 = e
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if aR == k {
		goto B
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	ae = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 20
	af = e + 28
	ag = e + 16
	m.StepsLeft = c - 1
	aU = Fn8287(m, l0, r, af, ag)
	a = m.M
	c = m.StepsLeft
	if aU == C {
		D = k
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+56)))
	m.StepsLeft = c - 1
	ah = Fn7483(m, aX+936, l0, af, ag)
	a = m.M
	c = m.StepsLeft
	if ah == 0 {
		D = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ah
	D = 1
h:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	E = D
i:
	m.G0 = e + 32
	if E != 0 {
		goto C
	}
	av = ac
D:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	aw = av
	goto A
B:
	aS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = c - 1
	ad = Fn8286(m, l0, aS)
	a = m.M
	c = m.StepsLeft
	if ad == 0 {
		E = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad
	E = 1
	goto i
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 32 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	ai = b + 48
	if l1 == 2 {
		goto e
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	az = ay & -4294967296
	if az == -523986010112 {
		goto e
	}
	if az != -489626271744 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(ay)
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a4
	m.StepsLeft = c - 1
	a5 = Fn7777(m, l0, b+28, ai)
	a = m.M
	c = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	if a5 != 0 {
		goto e
	}
	w = 0
f:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	av = w
	goto D
e:
	x = 0
	s = 0
	a8 = m.G0
	d = a8 - 32
	m.G0 = d
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = d + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	al = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a9
	am = d + 28
	G = b + 116
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if ba&1 == s {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	bb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an+bb<<3)))
	bc = *(*int32)(unsafe.Add(a, uint32(an-16)))
	if ao == bc {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	m.StepsLeft = c - 1
	bd = Fn6852(m, l0, d+8, 96, am)
	a = m.M
	c = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	if bd == 0 {
		v = s
		goto k
	}
j:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap
	bg = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bg)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = c - 1
	g = Fn6851(m, l0, 25542440, am, d)
	a = m.M
	c = m.StepsLeft
	if g == ap {
		v = s
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+112)))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(aq) < 3 {
		goto F
	}
	H = bh
G:
	if H != 0 {
		goto H
	}
	u = 4
I:
	switch aq - 1 {
	case 0:
		aB = x
		goto l
	case 1:
		aA = x
		goto m
	case 2:
		goto J
	default:
		L = x
		aC = x
	}
K:
	y = 1000000000
	aD = base.I64_div_u_s(L, y)
	aE = 32
	aF = (L-aD*y)<<(uint(aE)%64) | aC
	aG = base.I64_div_u_s(aF, y)
	N = aG + aD<<(uint(aE)%64)
	O = aF - aG*y
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bi&8 == 0 {
		P = N
		Q = O
		goto n
	}
	if O == 0 {
		goto L
	}
	P = N ^ -1
	Q = 1000000000 - O
n:
	*(*int64)(unsafe.Add(a, uint32(g+24))) = Q | -541165879296
	*(*float64)(unsafe.Add(a, uint32(g+16))) = base.F64_convert_i64_s(P)
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	*(*int64)(unsafe.Add(a, uint32(d))) = bJ | -498216206336
	l = 2
	R = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g+32))) = R
	if uint64(R) < 18446743571198377984 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(R)&-1048576)))
	if f == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if ar != g {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(l) < uint32(i) {
		goto M
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)+196))
	at = bk + i
	if uint32(at) < uint32(l) {
		goto g
	}
	I = 3
	J = at
N:
	if uint32(l) < uint32(i) {
		goto O
	}
	K = i
P:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = K
	if uint32(I) < uint32(J) {
		goto Q
	}
	au = I
R:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = au - K
S:
	bq = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	*(*int64)(unsafe.Add(a, uint32(g+40))) = base.I64_extend_i32_u(bq) | -539018395648
	v = g
k:
	br = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	m.G0 = d + 32
	if v == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(v) | -498216206336
	w = 1
	goto f
E:
	aj = 0
	a3 = m.G0
	h = a3 - 16
	m.G0 = h
	m.StepsLeft = c - 1
	F = Fn6416(m, l0, aj, l2+32, 25355324)
	a = m.M
	c = m.StepsLeft
	if F != 0 {
		goto U
	}
V:
	m.G0 = h + 16
	w = aj
	goto f
U:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	m.StepsLeft = c - 1
	Fn1071(m, l0, 53, h)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, F)
	a = m.M
	c = m.StepsLeft
	goto V
F:
	H = t + 8
	goto G
H:
	u = H
	goto I
l:
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	L = aB
	aC = bI
	goto K
m:
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(u)+4)))
	aB = aA | bH
	goto l
J:
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(u)+8)))
	aA = bG << 32
	goto m
L:
	aH = 0
	P = aH - N
	Q = aH
	goto n
W:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto S
g:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if bl != 1 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if bm != 0 {
		goto a
	}
	if ar != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = g
	bo = *(*int32)(unsafe.Add(a, uint32(f)+172))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(bo) < uint32(bp) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, f, 21)
	a = m.M
	c = m.StepsLeft
	goto a
M:
	as = 3
	if uint32(as) < uint32(i) {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+196))
	I = as
	J = bj + i
	goto N
O:
	K = l
	goto P
Q:
	au = J
	goto R
X:
	m.StepsLeft = c - 1
	bn = Fn1126(m, f+160, f+188)
	a = m.M
	c = m.StepsLeft
	if bn == 0 {
		goto W
	}
	goto Y
T:
	w = 0
	goto f
}
func Fn8805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, d, I, t, J, K, L, e, u, N, O, v, P, Q, R, f int32
	var S, T, w, U, V, W, g, k, X, x, Y, y, Z, aa, ab, h int32
	var l, ac, z, ad, A, ae, af, ag, i, ah, ai, B, aj, ak, al, j int32
	var C, am, D, an, E, F, ao, n, ap, o, p, q, aq, r, G, ar int32
	var s, as, c int32
	H = m.G0
	d = H - 16
	m.G0 = d
	switch l2 - 22 {
	case 0:
		if uint32(l1) <= 55295 {
			I = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[22]))))
			e = l1&31 + I<<2
		} else {
			if uint32(l1) <= 65535 {
				if uint32(l1) < 56320 {
					t = 640
				} else {
					t = 0
				}
				J = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+t)+uint32(_consts[22]))))
				e = l1&31 + J<<2
			} else {
				if 1114111 < uint32(l1) {
					e = 3596
				} else {
					if 919551 < uint32(l1) {
						e = 13540
					} else {
						K = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[23]))))
						L = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+K<<1)+uint32(_consts[22]))))
						e = l1&31 + L<<2
					}
				}
			}
		}
		u = 1
		N = int32(*(*uint16)(unsafe.Add(a, uint32(e<<(uint(u)%32))+uint32(_consts[22]))))
		c = base.B2i32(N&3 == u)
	default:
		c = 0
	case 5:
		if uint32(l1) <= 55295 {
			T = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[22]))))
			g = l1&31 + T<<2
		} else {
			if uint32(l1) <= 65535 {
				if uint32(l1) < 56320 {
					w = 640
				} else {
					w = 0
				}
				U = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+w)+uint32(_consts[22]))))
				g = l1&31 + U<<2
			} else {
				if 1114111 < uint32(l1) {
					g = 3596
				} else {
					if 919551 < uint32(l1) {
						g = 13540
					} else {
						V = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[23]))))
						W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+V<<1)+uint32(_consts[22]))))
						g = l1&31 + W<<2
					}
				}
			}
		}
		k = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[22]))))
		if k&8 == 0 {
			x = k & 96
		} else {
			X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8190)+uint32(_consts[24]))))
			x = int32(uint32(X)>>7) & 96
		}
		c = base.B2i32(x == 32)
	case 8:
		if uint32(l1) <= 55295 {
			O = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[22]))))
			f = l1&31 + O<<2
		} else {
			if uint32(l1) <= 65535 {
				if uint32(l1) < 56320 {
					v = 640
				} else {
					v = 0
				}
				P = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+v)+uint32(_consts[22]))))
				f = l1&31 + P<<2
			} else {
				if 1114111 < uint32(l1) {
					f = 3596
				} else {
					if 919551 < uint32(l1) {
						f = 13540
					} else {
						Q = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[23]))))
						R = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+Q<<1)+uint32(_consts[22]))))
						f = l1&31 + R<<2
					}
				}
			}
		}
		S = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[22]))))
		c = base.B2i32(S&3 == 2)
	case 12:
		if uint32(l1) <= 55295 {
			Y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[22]))))
			h = l1&31 + Y<<2
		} else {
			if uint32(l1) <= 65535 {
				if uint32(l1) < 56320 {
					y = 640
				} else {
					y = 0
				}
				Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+y)+uint32(_consts[22]))))
				h = l1&31 + Z<<2
			} else {
				if 1114111 < uint32(l1) {
					h = 3596
				} else {
					if 919551 < uint32(l1) {
						h = 13540
					} else {
						aa = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[23]))))
						ab = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+aa<<1)+uint32(_consts[22]))))
						h = l1&31 + ab<<2
					}
				}
			}
		}
		l = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[22]))))
		if l&8 == 0 {
			z = int32(uint32(l&240) >> 4)
		} else {
			ac = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l)>>3)&8190)+uint32(_consts[24]))))
			z = int32(uint32(ac) >> 11)
		}
		c = z & 1
	case 27:
		if uint32(l1) <= 55295 {
			ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[22]))))
			i = l1&31 + ad<<2
		} else {
			if uint32(l1) <= 65535 {
				if uint32(l1) < 56320 {
					A = 640
				} else {
					A = 0
				}
				ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+A)+uint32(_consts[22]))))
				i = l1&31 + ae<<2
			} else {
				if 1114111 < uint32(l1) {
					i = 3596
				} else {
					if 919551 < uint32(l1) {
						i = 13540
					} else {
						af = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[23]))))
						ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+af<<1)+uint32(_consts[22]))))
						i = l1&31 + ag<<2
					}
				}
			}
		}
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[22]))))
		c = base.B2i32(ah&3 != 0)
	case 28:
		if uint32(l1) <= 55295 {
			ai = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[22]))))
			j = l1&31 + ai<<2
		} else {
			if uint32(l1) <= 65535 {
				if uint32(l1) < 56320 {
					B = 640
				} else {
					B = 0
				}
				aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+B)+uint32(_consts[22]))))
				j = l1&31 + aj<<2
			} else {
				if 1114111 < uint32(l1) {
					j = 3596
				} else {
					if 919551 < uint32(l1) {
						j = 13540
					} else {
						ak = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[23]))))
						al = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+ak<<1)+uint32(_consts[22]))))
						j = l1&31 + al<<2
					}
				}
			}
		}
		C = 1
		am = int32(*(*uint16)(unsafe.Add(a, uint32(j<<(uint(C)%32))+uint32(_consts[22]))))
		c = int32(uint32(am)>>2) & C
	case 29:
		D = 0
		m.StepsLeft = b - 1
		an = Fn8552(m, l1, D, D, d+12, 1)
		a = m.M
		b = m.StepsLeft
		c = int32(uint32(an^-1) >> 31)
	case 30:
		E = 0
		F = 1
		m.StepsLeft = b - 1
		ao = Fn8554(m, l1, E, E, d+12, F, F)
		a = m.M
		b = m.StepsLeft
		c = int32(uint32(ao^-1) >> 31)
	case 31:
		n = 0
		m.StepsLeft = b - 1
		ap = Fn8554(m, l1, n, n, d+12, 1, n)
		a = m.M
		b = m.StepsLeft
		c = int32(uint32(ap^-1) >> 31)
	case 33:
		o = 1
		p = 0
		q = d + 12
		m.StepsLeft = b - 1
		aq = Fn8552(m, l1, p, p, q, o)
		a = m.M
		b = m.StepsLeft
		if p <= aq {
			c = o
		} else {
			r = 0
			G = 1
			m.StepsLeft = b - 1
			ar = Fn8554(m, l1, r, r, q, G, G)
			a = m.M
			b = m.StepsLeft
			if r <= ar {
				c = o
			} else {
				s = 0
				m.StepsLeft = b - 1
				as = Fn8554(m, l1, s, s, q, 1, s)
				a = m.M
				b = m.StepsLeft
				c = int32(uint32(as^-1) >> 31)
			}
		}
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return base.I32_extend8_s(c)
}
func Fn8915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var k, q, z, f, Q, A, r, R, S, T, U, V, B, aI, aJ, aK int32
	var W, X, Y, C, Z, D, aa, aL, o, c, ab, ac, ad, ae, E, af int32
	var ag, ah, ai, F, aj, ak, al, am, an, G, l, ao, s, aM, aN, ap int32
	var H, aq, p, g, t, ar, aO, as, at, h, I, au, u, av, aw, j int32
	var J, K, L, v, ax, aP, ay, aQ, aR, aS, w, az, aA, aB, aC, aD int32
	var i, aT, aU, aE, aV, N, aF, aG, e, O, P, aW, x, aX, aY, aH int32
	var y, aZ, a0, a1, d, n int32
	if base.B2i32(l2 == 0)|base.B2i32(l3 < -1) != 0 {
		n = l0
		goto d
	}
	if base.B2i32(l0 == 0)|base.B2i32(l1 < -1) != 0 {
		goto a
	}
	if l1&l3 < 0 {
		goto o
	}
	if l3 < 0 {
		goto p
	}
	o = l3
q:
	if o == 0 {
		n = l0
		goto d
	}
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l2))))
	if base.B2i32(c&-2048 == 55296)|base.B2i32(o != 1) == 0 {
		goto r
	}
	h = o << 1
	if l1 < 0 {
		goto s
	}
	if l1 < o {
		goto a
	}
	aF = l1 << 1
	if aF == h-2 {
		goto a
	}
	aG = l0 + aF
	e = l0
	O = l0 + h
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = e + 2
	aW = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if aW != c {
		goto f
	}
	if h != 2 {
		goto u
	}
	y = P
v:
	if base.B2i32(c&64512 != 56320)|base.B2i32(l0 == e) == 0 {
		goto w
	}
i:
	if y == aG {
		d = e
		goto b
	}
	a0 = int32(*(*uint16)(unsafe.Add(b, uint32(y-2))))
	if a0&-1024 != 55296 {
		d = e
		goto b
	}
	a1 = int32(*(*uint16)(unsafe.Add(b, uint32(y))))
	if a1&64512 != 56320 {
		d = e
		goto b
	}
f:
	if P != aG-h+2 {
		e = P
		O = O + 2
		goto t
	}
a:
	d = 0
b:
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a
	return n
o:
	k = int32(*(*uint16)(unsafe.Add(b, uint32(l2))))
	if k == 0 {
		n = l0
		goto d
	}
	q = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	z = int32(*(*uint16)(unsafe.Add(b, uint32(l2)+2)))
	if z|base.B2i32(k&63488 == 55296) == 0 {
		goto x
	}
	if q&65535 == 0 {
		goto a
	}
	f = l0
	Q = q
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = f + 2
	if Q&65535 != k {
		goto g
	}
	if z != 0 {
		goto z
	}
	B = A
A:
	if base.B2i32(k&64512 != 56320)|base.B2i32(l0 == f) == 0 {
		goto B
	}
C:
	aJ = int32(*(*uint16)(unsafe.Add(b, uint32(B-2))))
	if aJ&64512 != 55296 {
		d = f
		goto b
	}
	aK = int32(*(*uint16)(unsafe.Add(b, uint32(B))))
	if aK&64512 != 56320 {
		d = f
		goto b
	}
g:
	W = int32(*(*uint16)(unsafe.Add(b, uint32(A))))
	if W != 0 {
		f = A
		Q = W
		goto y
	}
	goto a
D:
	X = l0
	Y = q
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Y&65535 == 0 {
		goto a
	}
	C = X + 2
	Z = int32(*(*uint16)(unsafe.Add(b, uint32(C))))
	if Z != k {
		X = C
		Y = Z
		goto E
	}
	d = C
	goto b
x:
	if q&65535 != k {
		goto D
	}
	n = l0
	goto d
z:
	r = 2
	R = z
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint16)(unsafe.Add(b, uint32(f+r))))
	if S == 0 {
		goto a
	}
	if S != R&65535 {
		goto g
	}
	T = 2
	U = r + T
	V = int32(*(*uint16)(unsafe.Add(b, uint32(l2+r+T))))
	if V != 0 {
		r = U
		R = V
		goto F
	}
	B = f + U
	goto A
B:
	aI = int32(*(*uint16)(unsafe.Add(b, uint32(f-2))))
	if aI&64512 == 55296 {
		goto g
	}
	goto C
p:
	D = 0
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = D + 2
	aL = int32(*(*uint16)(unsafe.Add(b, uint32(l2+D))))
	if aL != 0 {
		D = aa
		goto G
	}
	o = (aa - 2) >> 1
	goto q
r:
	if l1 < 0 {
		goto H
	}
	if l1 == 0 {
		goto a
	}
	t = l0
	ar = l1 << 1
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = int32(*(*uint16)(unsafe.Add(b, uint32(t))))
	if c == aO {
		n = t
		goto d
	}
	as = 2
	at = ar - as
	if at != 0 {
		t = t + as
		ar = at
		goto I
	}
	goto a
H:
	if c&63488 != 55296 {
		goto J
	}
	ag = 0
	if l0 == ag {
		g = ag
		goto c
	}
	ah = 0
	ai = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if ai == ah {
		g = ah
		goto c
	}
	F = l0 + 2
	if ai == c {
		goto K
	}
	al = 0
	am = int32(*(*uint16)(unsafe.Add(b, uint32(F))))
	if am == al {
		g = al
		goto c
	}
	an = am
	G = c & 56320
L:
	l = l0
	ao = an
	s = F
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ao != c {
		goto j
	}
	if G == 55296 {
		goto N
	}
	if G != 56320 {
		g = s
		goto c
	}
	aM = int32(*(*uint16)(unsafe.Add(b, uint32(l))))
	if aM&64512 == 55296 {
		goto j
	}
	g = s
c:
	m.StepsLeft = a
	return g
e:
	g = p
	goto c
J:
	ab = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if ab == c {
		p = l0
		goto e
	}
	ac = l0
	ad = ab
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = 0
	if ad == ae {
		g = ae
		goto c
	}
	E = ac + 2
	af = int32(*(*uint16)(unsafe.Add(b, uint32(E))))
	if af != c {
		ac = E
		ad = af
		goto O
	}
	p = E
	goto e
K:
	aj = 55296
	if c&56320 != aj {
		p = l0
		goto e
	}
	ak = int32(*(*uint16)(unsafe.Add(b, uint32(F))))
	if ak&64512 == 56320 {
		an = ak
		G = aj
		goto L
	}
	p = l0
	goto e
P:
	g = 0
	goto c
k:
	aq = 2
	if H != 0 {
		l = l + aq
		ao = H
		s = s + aq
		goto M
	}
	goto P
N:
	ap = int32(*(*uint16)(unsafe.Add(b, uint32(l+4))))
	if ap&64512 == 56320 {
		H = ap
		goto k
	}
	p = l + 2
	goto e
j:
	aN = int32(*(*uint16)(unsafe.Add(b, uint32(l+4))))
	H = aN
	goto k
s:
	I = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if I == 0 {
		goto a
	}
	au = 2
	u = l0 + au
	if h != au {
		goto Q
	}
	if I == c {
		goto R
	}
	aA = int32(*(*uint16)(unsafe.Add(b, uint32(u))))
	if aA != 0 {
		aC = aA
		goto l
	}
	goto a
Q:
	av = l0 + h
	aw = I
	j = l0
	J = u
	K = av
	L = av - 2
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aw&65535 != c {
		goto h
	}
	v = 2
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = int32(*(*uint16)(unsafe.Add(b, uint32(j+v))))
	if ax == 0 {
		goto a
	}
	aP = int32(*(*uint16)(unsafe.Add(b, uint32(l2+v))))
	if ax != aP {
		goto h
	}
	ay = v + 2
	if h != ay {
		v = ay
		goto T
	}
	if base.B2i32(l0 == j)|base.B2i32(c&64512 != 56320) == 0 {
		goto U
	}
V:
	aR = int32(*(*uint16)(unsafe.Add(b, uint32(L))))
	if aR&64512 != 55296 {
		d = j
		goto b
	}
	aS = int32(*(*uint16)(unsafe.Add(b, uint32(K))))
	if aS&64512 != 56320 {
		d = j
		goto b
	}
h:
	w = 2
	az = int32(*(*uint16)(unsafe.Add(b, uint32(J))))
	if az != 0 {
		aw = az
		j = j + w
		J = J + w
		K = K + w
		L = L + w
		goto S
	}
	goto a
U:
	aQ = int32(*(*uint16)(unsafe.Add(b, uint32(j-2))))
	if aQ&64512 == 55296 {
		goto h
	}
	goto V
l:
	aD = aC
	i = u
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aD&65535 != c {
		goto m
	}
	if base.B2i32(c&64512 != 56320) == 0 {
		goto X
	}
Y:
	aU = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
	if aU&64512 != 55296 {
		goto Z
	}
	aE = int32(*(*uint16)(unsafe.Add(b, uint32(i+2))))
	if aE&64512 == 56320 {
		N = aE
		goto n
	}
	m.StepsLeft = a
	return i
aa:
	aB = int32(*(*uint16)(unsafe.Add(b, uint32(u))))
	if aB&64512 != 56320 {
		d = l0
		goto b
	}
	aC = aB
	goto l
R:
	if c&64512 == 55296 {
		goto aa
	}
	n = l0
	goto d
n:
	if N&65535 != 0 {
		aD = N
		i = i + 2
		goto W
	}
	goto a
m:
	aV = int32(*(*uint16)(unsafe.Add(b, uint32(i+2))))
	N = aV
	goto n
X:
	aT = int32(*(*uint16)(unsafe.Add(b, uint32(i-2))))
	if aT&64512 == 55296 {
		goto m
	}
	goto Y
Z:
	m.StepsLeft = a
	return i
u:
	x = 2
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = int32(*(*uint16)(unsafe.Add(b, uint32(e+x))))
	aY = int32(*(*uint16)(unsafe.Add(b, uint32(l2+x))))
	if aX != aY {
		goto f
	}
	aH = x + 2
	if h != aH {
		x = aH
		goto ab
	}
	y = O
	goto v
w:
	aZ = int32(*(*uint16)(unsafe.Add(b, uint32(e-2))))
	if aZ&64512 == 55296 {
		goto f
	}
	goto i
	goto i
}
func Fn9003(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cV, cW, cX, cY, cZ, c0, c1, c2, e, c3, aY, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, S, aZ, a0, dd, de, df, c, a1, dg, dh, a2 int32
	var di, dj, dk, dl, T, a3, a4, a5, dm, a6, dn, a7, a8, U, V, do int32
	var dp, a9, W, X, ba, bb, l, B, Y, Z, r, dq, bc, bd, aa, be int32
	var ab, ac, ad, bf, C, ae, af, bg, bh, bi, n, ag, bj, bk, bl, bm int32
	var bn, ah, ai, bo, bp, s, bq, aj, ak, al, dr, br, bs, bt, bu, am int32
	var an, bv, bw, D, ao, bx, by, t, E, bz, bA, u, bB, bC, bD, bE int32
	var bF, F, bG, bH, ds, bI, bJ, bK, bL, bM, ap, bN, aq, bO, bP, v int32
	var dt, bQ, ar, as, f, G, i, o, du, H, bR, at, bS, bT, bU, dv int32
	var dw, dx, dy, dz, dA, dB, bV, bW, bX, bY, bZ, dC, b0, b1, au, av int32
	var dD, dE, b2, aw, ax, b3, b4, p, I, ay, az, w, dF, b5, b6, aA int32
	var b7, aB, aC, aD, b8, J, aE, aF, b9, ca, cb, q, aG, cc, cd, ce int32
	var cf, cg, aH, aI, ch, ci, x, cj, aJ, aK, aL, dG, ck, cl, cm, cn int32
	var aM, aN, co, cp, K, aO, cq, cr, y, L, cs, ct, z, cu, cv, cw int32
	var cx, cy, N, cz, aP, O, dH, dI, dJ, cA, cB, aQ, A, dK, dL, dM int32
	var dN, dO, aR, cC, aS, cD, cE, P, dP, dQ, dR, cF, aT, aU, j, k int32
	var g, cG, cH, cI, dS, aV, cJ, Q, R, cK, d int32
	var cL, cM, cN, aW, cO, cP, cQ, cR, cS, cT, cU, aX int64
	h = 0
	cV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < cV {
		goto h
	}
	if l1 != 3 {
		goto i
	}
	cW = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	cX = int32(*(*int8)(unsafe.Add(a, uint32(l0)+117)))
	if cX < cW {
		goto i
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = cY
q:
	c3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(c3)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = e
	if 5368709 < e {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if c4&8 != 0 {
		goto j
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	if c5 != 0 {
		goto j
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	if c6 == 0 {
		goto r
	}
j:
	c7 = *(*int32)(unsafe.Add(a, uint32(aY)+140))
	m.StepsLeft = b - 1
	c8 = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c9 <= 0 {
		S = c8
		goto k
	}
h:
	d = 0
b:
	m.StepsLeft = b
	return d
i:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+172))
	m.StepsLeft = b - 1
	c1 = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < c2 {
		d = h
		goto b
	}
	e = c1
	goto q
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto h
k:
	aZ = base.B2i32(l1 == 8) | base.B2i32(l1&-2 == 4)
	if aZ != 0 {
		goto s
	}
	a0 = 0
t:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+160))
	m.StepsLeft = b - 1
	cL = m.T0[de].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, e, a0, aZ, l2)
	a = m.M
	b = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < df {
		d = h
		goto b
	}
	c = base.I32_wrap_i64(cL)
	switch l1 - 5 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	cM = 32
	cN = base.I64_rem_s((cL<<(uint(cM)%64)+4294967296)>>(uint(cM)%64)+1, int64(7))
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	a6 = 0
	dn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dn <= a6 {
		goto w
	}
	bP = 0
x:
	v = bP
l:
	dt = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dt {
		d = h
		goto b
	}
	if cN < 0 {
		goto y
	}
	bQ = 1
z:
	ar = int32(uint32(dm)>>3) & 15
	as = (base.I32_wrap_i64(cN)+bQ)&255 - ar
	if as < 0 {
		goto A
	}
	f = as
B:
	G = v - f
	i = G + 1
	if l1 == 8 {
		goto C
	}
	if l1 != 3 {
		j = f
		k = c
		g = i
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bZ|dC&8 != 0 {
		goto D
	}
E:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = 0
	dH = *(*int32)(unsafe.Add(a, uint32(l0)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+160))
	m.StepsLeft = b - 1
	cO = m.T0[dI].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, e+1, O, O, l2)
	a = m.M
	b = m.StepsLeft
	dJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if O < dJ {
		d = O
		goto b
	}
	cA = base.I32_wrap_i64(cO)
	if aP == 1 {
		goto F
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+80))
	m.StepsLeft = b - 1
	dN = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	if aP < dN {
		j = f
		k = c
		g = i
		goto c
	}
	cR = base.I64_extend_i32_s(aP-1) * 7
	if 4294967295 < uint64(cR+2147483648) {
		goto a
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	if 7-f < dO {
		goto G
	}
	aR = i
H:
	cC = base.I32_wrap_i64(cR)
	aS = cC + aR
	if base.B2i32(aR < 0)^base.B2i32(aS < cC) != 0 {
		goto a
	}
	cD = c + aS
	if base.B2i32(aS < 0)^base.B2i32(cD < c) != 0 {
		goto a
	}
	if cD <= cA {
		j = f
		k = c
		g = i
		goto c
	}
	cE = e - 1
	if e <= cE {
		goto a
	}
	P = 0
	dP = *(*int32)(unsafe.Add(a, uint32(l0)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+160))
	m.StepsLeft = b - 1
	cS = m.T0[dQ].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, cE, P, P, l2)
	a = m.M
	b = m.StepsLeft
	dR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if P < dR {
		d = P
		goto b
	}
	cT = 32
	cU = base.I64_rem_s((cS<<(uint(cT)%64)+4294967296)>>(uint(cT)%64)+1, int64(7))
	if cU < 0 {
		goto I
	}
	cF = 1
J:
	aT = (cF+base.I32_wrap_i64(cU))&255 - ar
	if aT < 0 {
		goto K
	}
	aU = aT
L:
	j = aU
	k = base.I32_wrap_i64(cS)
	g = v - aU + 1
c:
	cG = *(*int32)(unsafe.Add(a, uint32(l0+4+l1<<2)))
	cH = cG - 1
	if cG <= cH {
		goto a
	}
	aX = base.I64_extend_i32_s(cH) * 7
	if 4294967295 < uint64(aX+2147483648) {
		goto a
	}
	cI = 7
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	if cI-j < dS {
		goto M
	}
	aV = g
N:
	cJ = aV + base.I32_wrap_i64(aX)
	if base.B2i32(cJ < aV)^base.B2i32(aX < 0) != 0 {
		goto a
	}
	Q = cJ
	R = k
m:
	cK = Q + R
	if base.B2i32(Q < 0) == base.B2i32(cK < R) {
		d = cK
		goto b
	}
	goto a
r:
	da = *(*int32)(unsafe.Add(a, uint32(aY)+196))
	m.StepsLeft = b - 1
	db = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, l2)
	a = m.M
	b = m.StepsLeft
	dc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dc {
		d = h
		goto b
	}
	S = db
	goto k
s:
	a0 = S
	goto t
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a5 = a4 + c
	if base.B2i32(c < 0)^base.B2i32(a5 < a4) != 0 {
		goto a
	}
	d = a5
	goto b
u:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a1|dg&8 != 0 {
		goto O
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+200))
	m.StepsLeft = b - 1
	dk = m.T0[dj].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, S, l2)
	a = m.M
	b = m.StepsLeft
	dl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dl {
		d = h
		goto b
	}
	T = dk
P:
	a3 = T + c
	if base.B2i32(c < 0)^base.B2i32(a3 < T) != 0 {
		goto a
	}
	d = a3
	goto b
O:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if base.I32_extend8_s(a1) <= 0 {
		goto Q
	}
	a2 = dh
R:
	T = a2
	goto P
Q:
	a2 = 1
	goto R
w:
	a7 = 25859424
	a8 = 0
	U = *(*int32)(unsafe.Add(a, _consts[25]))
	if U == -1 {
		goto S
	}
	V = l0 + 100
	do = int32(*(*int8)(unsafe.Add(a, uint32(l0)+104)))
	dp = int32(*(*int8)(unsafe.Add(a, uint32(l0)+105)))
	if dp <= do {
		goto T
	}
	bn = U
	ah = a8
	ai = 25859428
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = a7 + ah*384
	bp = 0
	s = bn
	bq = 24
	aj = ai
	ak = bp
	al = bp
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = base.B2i32(31 < s)
	br = dr << 2
	bs = *(*int32)(unsafe.Add(a, uint32(br+(bo+ak<<5))))
	if bs == -1 {
		goto W
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+V))))
	if bt == 0 {
		goto X
	}
	am = 0
	an = br + aj
	bv = bt
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = base.I32_extend8_s(bv)
	if bw < am {
		goto Z
	}
	D = bw
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	bx = base.B2i32(ao == -1)
	if ao == -1 {
		t = D
		E = bx
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ao+V))))
	if by != 0 {
		am = D
		an = an + 4
		bv = by
		goto Y
	}
	t = D
	E = bx
d:
	if 31 < s {
		goto ab
	}
	bz = s
ac:
	bA = E & base.B2i32(al < t)
	if bA != 0 {
		goto ad
	}
	u = bq
ae:
	if bA != 0 {
		goto af
	}
	bB = al
ag:
	bC = ak + 1
	bD = *(*int32)(unsafe.Add(a, uint32(bo+bC<<5)))
	if bD != -1 {
		s = bD
		bq = u
		aj = aj + 32
		ak = bC
		al = bB
		goto V
	}
	bE = ah + 1
	bF = *(*int32)(unsafe.Add(a, uint32(bE*384)+uint32(_consts[25])))
	if bF == -1 {
		F = u
		goto e
	}
	if u == 24 {
		bn = bF
		ah = bE
		ai = ai + 384
		goto U
	}
	F = u
e:
	bG = F
ah:
	switch bG - 7 {
	case 0:
		goto ai
	default:
		ap = a6
	case 11:
		goto aj
	}
n:
	bN = 7
	aq = base.I32_rem_s(ap, bN)
	if aq < 0 {
		goto ak
	}
	bO = aq
al:
	bP = bO
	goto x
aj:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bM = bL - 1
	if bM < bL {
		ap = bM
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	v = 0
	goto l
ai:
	bH = 0
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	bI = int32(uint32(ds)>>3) & 15
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bK = bJ - bI
	if base.B2i32(bH-bI < bH) == base.B2i32(bK < bJ) {
		ap = bK
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	v = 0
	goto l
S:
	bG = 24
	goto ah
T:
	a9 = U
	W = 25859428
	X = a8
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = a7 + X*384
	bb = 0
	l = a9
	B = 24
	Y = W
	Z = bb
	r = bb
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = base.B2i32(31 < l)
	bc = dq << 2
	bd = *(*int32)(unsafe.Add(a, uint32(bc+(ba+Z<<5))))
	if bd == -1 {
		goto ao
	}
	aa = 0
	be = bd
	ab = bc + Y
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(be+V))))
	if ac == 0 {
		n = B
		ag = r
		goto o
	}
	if ac < aa {
		goto aq
	}
	ad = ac
ar:
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bf != -1 {
		aa = ad
		be = bf
		ab = ab + 4
		goto ap
	}
	C = ad
as:
	if C <= r {
		n = B
		ag = r
		goto o
	}
	ae = l & 31
	if ae == 5 {
		goto at
	}
	af = ae
au:
	if 31 < l {
		goto av
	}
	bg = l
aw:
	if af != ae {
		goto ax
	}
	bh = C
ay:
	if 31 < l {
		goto az
	}
	bi = C
aA:
	n = bg
	ag = bi
o:
	bj = Z + 1
	bk = *(*int32)(unsafe.Add(a, uint32(ba+bj<<5)))
	if bk != -1 {
		l = bk
		B = n
		Y = Y + 32
		Z = bj
		r = ag
		goto an
	}
	bl = X + 1
	bm = *(*int32)(unsafe.Add(a, uint32(bl*384)+uint32(_consts[25])))
	if bm == -1 {
		F = n
		goto e
	}
	if n == 24 {
		a9 = bm
		W = W + 384
		X = bl
		goto am
	}
	F = n
	goto e
ao:
	C = 0
	goto as
aq:
	ad = aa
	goto ar
at:
	af = B
	goto au
av:
	bg = af
	goto aw
ax:
	bh = r
	goto ay
az:
	bi = bh
	goto aA
W:
	t = 0
	E = 1
	goto d
X:
	bu = 0
	t = bu
	E = bu
	goto d
Z:
	D = am
	goto aa
ab:
	bz = s & 31
	goto ac
ad:
	u = bz
	goto ae
af:
	bB = t
	goto ag
ak:
	bO = aq + bN
	goto al
y:
	bQ = 8
	goto z
A:
	f = as + 7
	goto B
C:
	if 2147483646 < uint32(G) {
		goto aB
	}
	o = i
aC:
	du = int32(*(*int8)(unsafe.Add(a, uint32(l0)+108)))
	if 0 < du {
		goto aD
	}
	at = h
aE:
	bS = 0
	bT = o + at
	if base.B2i32(at < bS)^base.B2i32(bT < o) == bS {
		Q = bT
		R = c
		goto m
	}
	goto a
aB:
	o = G + 8
	goto aC
aF:
	bU = 0
	dv = *(*int32)(unsafe.Add(a, uint32(l0)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+144))
	m.StepsLeft = b - 1
	dx = m.T0[dw].(func(*base.Module, int32, int32, int32) int32)(m, l0, bU, l2)
	a = m.M
	b = m.StepsLeft
	dy = *(*int32)(unsafe.Add(a, uint32(l0)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+164))
	m.StepsLeft = b - 1
	dA = m.T0[dz].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, dx, l2)
	a = m.M
	b = m.StepsLeft
	dB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bU < dB {
		d = h
		goto b
	}
	bV = H + 1
	bW = base.I32_div_s(dA-o, int32(7))
	bX = bW + bV
	if base.B2i32(bV < 0)^base.B2i32(bX < bW) != 0 {
		goto a
	}
	aW = base.I64_extend_i32_s(bX) * 7
	if 4294967295 < uint64(aW+2147483648) {
		goto a
	}
	bY = o + base.I32_wrap_i64(aW)
	if base.B2i32(bY < o)^base.B2i32(aW < 0) == 0 {
		Q = bY
		R = c
		goto m
	}
	goto a
aD:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if H < 0 {
		goto aF
	}
	if 306783379 < H {
		goto a
	}
	bR = 7
	at = H*bR - bR
	goto aE
D:
	b0 = 25860192
	b1 = 0
	au = *(*int32)(unsafe.Add(a, _consts[26]))
	if au == -1 {
		goto aG
	}
	av = l0 + 100
	dD = int32(*(*int8)(unsafe.Add(a, uint32(l0)+104)))
	dE = int32(*(*int8)(unsafe.Add(a, uint32(l0)+105)))
	if dE <= dD {
		goto aH
	}
	cg = au
	aH = b1
	aI = 25860196
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = b0 + aH*384
	ci = 0
	x = cg
	cj = 24
	aJ = aI
	aK = ci
	aL = ci
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = base.B2i32(31 < x)
	ck = dG << 2
	cl = *(*int32)(unsafe.Add(a, uint32(ck+(ch+aK<<5))))
	if cl == -1 {
		goto aK
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl+av))))
	if cm == 0 {
		goto aL
	}
	aM = 0
	aN = ck + aJ
	co = cm
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = base.I32_extend8_s(co)
	if cp < aM {
		goto aN
	}
	K = cp
aO:
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	cq = base.B2i32(aO == -1)
	if aO == -1 {
		y = K
		L = cq
		goto f
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aO+av))))
	if cr != 0 {
		aM = K
		aN = aN + 4
		co = cr
		goto aM
	}
	y = K
	L = cq
f:
	if 31 < x {
		goto aP
	}
	cs = x
aQ:
	ct = L & base.B2i32(aL < y)
	if ct != 0 {
		goto aR
	}
	z = cj
aS:
	if ct != 0 {
		goto aT
	}
	cu = aL
aU:
	cv = aK + 1
	cw = *(*int32)(unsafe.Add(a, uint32(ch+cv<<5)))
	if cw != -1 {
		x = cw
		cj = z
		aJ = aJ + 32
		aK = cv
		aL = cu
		goto aJ
	}
	cx = aH + 1
	cy = *(*int32)(unsafe.Add(a, uint32(cx*384)+uint32(_consts[26])))
	if cy == -1 {
		N = z
		goto g
	}
	if z == 24 {
		cg = cy
		aH = cx
		aI = aI + 384
		goto aI
	}
	N = z
g:
	cz = N
aV:
	if base.B2i32(cz == 17)|base.B2i32(bZ == 1) != 0 {
		j = f
		k = c
		g = i
		goto c
	}
	goto E
aG:
	cz = 24
	goto aV
aH:
	b2 = au
	aw = 25860196
	ax = b1
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = b0 + ax*384
	b4 = 0
	p = b2
	I = 24
	ay = aw
	az = b4
	w = b4
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = base.B2i32(31 < p)
	b5 = dF << 2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+(b3+az<<5))))
	if b6 == -1 {
		goto aY
	}
	aA = 0
	b7 = b6
	aB = b5 + ay
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(b7+av))))
	if aC == 0 {
		q = I
		aG = w
		goto p
	}
	if aC < aA {
		goto a0
	}
	aD = aC
a1:
	b8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if b8 != -1 {
		aA = aD
		b7 = b8
		aB = aB + 4
		goto aZ
	}
	J = aD
a2:
	if J <= w {
		q = I
		aG = w
		goto p
	}
	aE = p & 31
	if aE == 5 {
		goto a3
	}
	aF = aE
a4:
	if 31 < p {
		goto a5
	}
	b9 = p
a6:
	if aF != aE {
		goto a7
	}
	ca = J
a8:
	if 31 < p {
		goto a9
	}
	cb = J
ba:
	q = b9
	aG = cb
p:
	cc = az + 1
	cd = *(*int32)(unsafe.Add(a, uint32(b3+cc<<5)))
	if cd != -1 {
		p = cd
		I = q
		ay = ay + 32
		az = cc
		w = aG
		goto aX
	}
	ce = ax + 1
	cf = *(*int32)(unsafe.Add(a, uint32(ce*384)+uint32(_consts[26])))
	if cf == -1 {
		N = q
		goto g
	}
	if q == 24 {
		b2 = cf
		aw = aw + 384
		ax = ce
		goto aW
	}
	N = q
	goto g
aY:
	J = 0
	goto a2
a0:
	aD = aA
	goto a1
a3:
	aF = I
	goto a4
a5:
	b9 = aF
	goto a6
a7:
	ca = w
	goto a8
a9:
	cb = ca
	goto ba
aK:
	y = 0
	L = 1
	goto f
aL:
	cn = 0
	y = cn
	L = cn
	goto f
aN:
	K = aM
	goto aO
aP:
	cs = x & 31
	goto aQ
aR:
	z = cs
	goto aS
aT:
	cu = y
	goto aU
F:
	cP = 32
	cQ = base.I64_rem_s((cO<<(uint(cP)%64)+4294967296)>>(uint(cP)%64)+1, int64(7))
	if cQ < 0 {
		goto bb
	}
	cB = 1
bc:
	aQ = (base.I32_wrap_i64(cQ)+cB)&255 - ar
	if aQ < 0 {
		goto bd
	}
	A = aQ
be:
	if A <= 0 {
		j = f
		k = c
		g = i
		goto c
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	if 7-A < dK {
		j = f
		k = c
		g = i
		goto c
	}
	j = A
	k = cA
	g = v - A + 1
	goto c
bb:
	cB = 8
	goto bc
bd:
	A = aQ + 7
	goto be
G:
	aR = G + 8
	goto H
I:
	cF = 8
	goto J
K:
	aU = aT + 7
	goto L
M:
	aV = g + cI
	goto N
}
func Fn9217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, a9, c, ba, I, J, n, bb, K, k, bc, L, bd, N, O, be int32
	var P, Q, R, S, T, d, U, V, s, f, bf, W, t, bg, X, e int32
	var Y, u, Z, v, aa, l, bh, ab, w, bi, ac, ad, ae, af, ag, bj int32
	var ah, ai, bk, x, aj, bl, o, y, z, ak, al, am, an, bm, bn, ao int32
	var ap, bo, aq, ar, bp, as, at, bq, A, h, br, au, av, aw, bs, bt int32
	var B, i, bu, ax, ay, az, bv, aA, aB, C, p, bw, bx, D, aC, by int32
	var E, bz, aD, g, aE, aF, aG, aH, F, aI, q, aJ, bA, aK, aL, r int32
	var bB, bC, aM, bD, aN, bE, aO, bF, bG, aP, bH, aQ, bI, aR, aS, bJ int32
	var aT, aU, bK, aV, aW, bL, aX, aY, bM, G, j, bN, aZ, a0, a1, bO int32
	var a2, bP, bQ, bR, a3, bS, a4, bT, a5, bU, bV, a6, bW, a7, bX, a8 int32
	_, _, _, _, _, _, _ = bj, bm, bs, bv, bw, bO, bP
	H = 0
	a9 = m.G0
	c = a9 - 256
	m.G0 = c
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	J = base.I32_extend16_s(I)
	if J < H {
		goto i
	}
	n = J >> 5
j:
	if n <= 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I&2 != 0 {
		goto k
	}
	K = bb
l:
	k = H
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(k+K))))
	if bc != 39 {
		goto n
	}
	if k != -2 {
		goto o
	}
f:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if N < 0 {
		goto p
	}
	O = N >> 5
q:
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	P = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if P < 0 {
		goto r
	}
	Q = P >> 5
s:
	m.StepsLeft = b - 1
	Fn8777(m, l0, n, l1, O, l2, Q)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 256
	m.StepsLeft = b
	return
o:
	R = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+196)) = uint16(R)
	S = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = S
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = S
	T = 0
	m.StepsLeft = b - 1
	d = Fn8750(m, c+128, l0, T)
	a = m.M
	b = m.StepsLeft
	U = k >> 1
	if U < T {
		goto g
	}
	V = 6
	s = d + V
	f = U
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if W&2 != 0 {
		goto u
	}
	t = bf
v:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = base.I32_extend16_s(W)
	if X < 0 {
		goto w
	}
	e = X >> 5
x:
	Y = f + 1
	if Y < e {
		goto y
	}
	u = e
z:
	Z = 0
	if Z < u {
		goto A
	}
	v = Z
B:
	if e <= v {
		goto b
	}
	aa = 1
	l = v << (uint(aa) % 32)
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(l+t))))
	if bh != 39 {
		goto D
	}
	if l == -2 {
		goto b
	}
	w = l >> 1
E:
	bi = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25837860
	ac = c - -64
	ad = 0
	ae = e >> 31 & e
	af = e - ae
	if f < af {
		goto F
	}
	ag = af
G:
	m.StepsLeft = b - 1
	bj = Fn8759(m, ac, ad, ad, t, ae, ag)
	a = m.M
	b = m.StepsLeft
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	ai = 0
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = int32(*(*int16)(unsafe.Add(a, uint32(c)+132)))
	if x&ah != 0 {
		goto H
	}
	aj = bk
I:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x < 0 {
		goto J
	}
	o = x >> 5
K:
	if f < o {
		goto L
	}
	y = o
M:
	z = w - f + 1
	ak = o - y
	if z < ak {
		goto N
	}
	al = ak
O:
	am = 0
	if am <= z {
		goto P
	}
	an = am
Q:
	m.StepsLeft = b - 1
	bm = Fn8759(m, c, ai, ai, aj, y, an)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if ao < 0 {
		goto R
	}
	ap = ao >> 5
S:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aq < 0 {
		goto T
	}
	ar = aq >> 5
U:
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	as = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if as < 0 {
		goto V
	}
	at = as >> 5
W:
	m.StepsLeft = b - 1
	Fn8777(m, ac, ap, l1, ar, l2, at)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	A = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if A < 0 {
		goto X
	}
	h = A >> 5
Y:
	if h != 0 {
		goto Z
	}
aa:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if B < 0 {
		goto ab
	}
	i = B >> 5
ac:
	if i != 0 {
		goto ad
	}
ae:
	aA = w + 1
	if aA == 2147483647 {
		goto af
	}
	p = 0
	m.StepsLeft = b - 1
	bw = Fn8759(m, d, p, aA, p, p, p)
	a = m.M
	b = m.StepsLeft
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	D = bx
ag:
	aC = 0
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D&2 != 0 {
		goto ah
	}
	E = by
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = base.I32_extend16_s(D)
	if aD < 0 {
		goto aj
	}
	g = aD >> 5
ak:
	aE = g & (g >> 31)
	aF = g - aE
	if g < aF {
		goto al
	}
	aG = aF
am:
	aH = 0
	if aH <= g {
		goto an
	}
	F = aH
ao:
	if F <= 0 {
		r = aC
		goto h
	}
	aI = 1
	q = E + aE<<(uint(aI)%32)
	aJ = F << (uint(aI) % 32)
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if bA == 39 {
		goto aq
	}
	aK = 2
	aL = aJ - aK
	if aL != 0 {
		q = q + aK
		aJ = aL
		goto ap
	}
	r = aC
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bB&4 == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = bC - 4
	bD = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = bD - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = bE - 4
	if aO == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25837860
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if bF&4 == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aP = bG - 4
	bH = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = bH - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ != 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aR = bI - 4
	if aR == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
d:
	if r == 0 {
		goto g
	}
	aS = (r - E) >> 1
	if 0 <= aS {
		f = aS
		goto t
	}
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aT = int32(*(*int16)(unsafe.Add(a, uint32(c)+132)))
	if aT < 0 {
		goto ar
	}
	aU = aT >> 5
as:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aV < 0 {
		goto at
	}
	aW = aV >> 5
au:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aX = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if aX < 0 {
		goto av
	}
	aY = aX >> 5
aw:
	m.StepsLeft = b - 1
	Fn8777(m, d, aU, l1, aW, l2, aY)
	a = m.M
	b = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(c)+132)))
	if G < 0 {
		goto ax
	}
	j = G >> 5
ay:
	if j != 0 {
		goto az
	}
aA:
	a2 = 0
	m.StepsLeft = b - 1
	bP = Fn8750(m, l0, c+192, a2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if bQ&4 == a2 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = bR - 4
	bS = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = bS - 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	if a4 != 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = bT - 4
	if a5 == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, a5)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 25837860
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if bU&4 == 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+208))
	a6 = bV - 4
	bW = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = bW - 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	if a7 != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+208))
	a8 = bX - 4
	if a8 == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, a8)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	n = ba
	goto j
k:
	K = l0 + 6
	goto l
n:
	L = k + 2
	if n<<1 != L {
		k = L
		goto m
	}
	goto f
p:
	O = bd
	goto q
r:
	Q = be
	goto s
u:
	t = s
	goto v
b:
	w = e - 1
	goto E
w:
	e = bg
	goto x
y:
	u = Y
	goto z
A:
	v = u
	goto B
D:
	ab = l + 2
	if e<<(uint(aa)%32) != ab {
		l = ab
		goto C
	}
	goto b
F:
	ag = f
	goto G
H:
	aj = s
	goto I
J:
	o = bl
	goto K
L:
	y = f
	goto M
N:
	al = z
	goto O
P:
	an = al
	goto Q
R:
	ap = bn
	goto S
T:
	ar = bo
	goto U
V:
	at = bp
	goto W
X:
	h = bq
	goto Y
Z:
	br = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if A&2 != 0 {
		goto aB
	}
	au = br
aC:
	av = 0
	if av < h {
		goto aD
	}
	aw = av
aE:
	m.StepsLeft = b - 1
	bs = Fn8749(m, c+192, au, h>>31&h, aw)
	a = m.M
	b = m.StepsLeft
	goto aa
aB:
	au = c + 70
	goto aC
aD:
	aw = h
	goto aE
ab:
	i = bt
	goto ac
ad:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B&2 != 0 {
		goto aF
	}
	ax = bu
aG:
	ay = 0
	if ay < i {
		goto aH
	}
	az = ay
aI:
	m.StepsLeft = b - 1
	bv = Fn8749(m, c+192, ax, i>>31&i, az)
	a = m.M
	b = m.StepsLeft
	goto ae
aF:
	ax = c + V
	goto aG
aH:
	az = i
	goto aI
af:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if aB&1 != 0 {
		goto aJ
	}
	C = aB & 30
aK:
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(C)
	D = C
	goto ag
aJ:
	C = 2
	goto aK
ah:
	E = s
	goto ai
aj:
	g = bz
	goto ak
al:
	aG = g
	goto am
an:
	F = aG
	goto ao
aq:
	r = q
	goto h
ar:
	aU = bJ
	goto as
at:
	aW = bK
	goto au
av:
	aY = bL
	goto aw
ax:
	j = bM
	goto ay
az:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if G&2 != 0 {
		goto aL
	}
	aZ = bN
aM:
	a0 = 0
	if a0 < j {
		goto aN
	}
	a1 = a0
aO:
	m.StepsLeft = b - 1
	bO = Fn8749(m, c+192, aZ, j>>31&j, a1)
	a = m.M
	b = m.StepsLeft
	goto aA
aL:
	aZ = d + 6
	goto aM
aN:
	a1 = j
	goto aO
}
func Fn9631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, bO, c, ar, bP, bQ, bR, i, bS, U, as, bT, at, au, V, p int32
	var av, W, aw, bU, bV, bW, ax, bX, bY, q, D, ay, v, bZ, w, az int32
	var aA, E, F, aB, b0, aC, aD, aE, aF, b1, b2, b3, b4, b5, b6, b7 int32
	var G, b8, b9, aG, aH, ca, cb, cc, d, aI, cd, e, ce, f, aJ, cf int32
	var aK, aL, aM, aN, cg, H, ch, ci, aO, cj, X, r, ck, aP, Y, cl int32
	var cm, cn, x, co, cp, cq, aQ, cr, Z, j, cs, aR, I, ct, cu, cv int32
	var aS, cw, aa, k, cx, aT, J, cy, cz, cA, aU, cB, s, cC, cD, cE int32
	var cF, aV, cG, ab, h, cH, aW, y, cI, cJ, cK, cL, cM, l, cN, cO int32
	var cP, cQ, cR, z, n, aX, cS, cT, aY, cU, aZ, cV, a0, a1, ac, a2 int32
	var a3, a4, a5, cW, K, A, cX, a6, cY, ad, a7, cZ, ae, af, a8, ag int32
	var a9, ba, c0, c1, g, c2, bb, ah, L, c3, c4, c5, c6, bc, c7, c8 int32
	var t, o, ai, B, aj, bd, c9, be, da, db, bf, ak, bg, al, bh, bi int32
	var dc, dd, bj, bk, de, df, N, O, P, Q, bl, dg, dh, bm, di, bn int32
	var dj, bo, bp, dk, bq, dl, dm, br, dn, do, dp, dq, bs, bt, bu, bv int32
	var bw, bx, by, u, dr, ds int32
	var am, R, bz, dt, an, bA, ao, bB, bC, bD, bE, bF, bG, bH, ap, bI int64
	var bJ, bK, bL, bM, bN, C, aq, S int64
	_, _, _ = cc, c5, c7
	T = 0
	am = 0
	bO = m.G0
	c = bO - 80
	m.G0 = c
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(ar)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	m.StepsLeft = b - 1
	m.T0[bQ].(func(*base.Module, int32, int32, int32, int32))(m, ar, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bR <= T {
		goto E
	}
F:
	m.G0 = c + 80
	m.StepsLeft = b
	return
E:
	i = l2 + 96
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bS == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	U = Fn9840(m, i, l1, l0+124, l3)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if as != 0 {
		goto H
	}
	at = 0
I:
	au = at - U
	if au < 0 {
		u = U
		goto c
	}
	V = au
	p = U
J:
	av = int32(*(*int8)(unsafe.Add(a, uint32(l0)+821)))
	if V < av {
		goto K
	}
	W = av
L:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+20))
	m.StepsLeft = b - 1
	bW = m.T0[bV].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	q = bX + bY
	D = ax + q - 1
	if D < 0 {
		C = am
		goto m
	}
	ay = 17
	if ay <= D {
		goto M
	}
	v = D
N:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if bZ == 1 {
		goto O
	}
	ao = base.I64_extend_i32_u(v)
	if D != 0 {
		goto P
	}
	bL = am
	bM = ao
Q:
	aB = base.I32_wrap_i64(bM) - q
	if uint32(aB) <= 15 {
		goto R
	}
	bN = 0
S:
	C = bL*10 + bN
m:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if b0&1 != 0 {
		goto T
	}
	aq = C
U:
	if 1 < uint64(aq) {
		goto u
	}
	if base.I32_wrap_i64(aq) == 1 {
		goto V
	}
	aC = 24
W:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+W<<5+aC+128)))
	if aD != 0 {
		A = aD
		goto X
	}
u:
	if aw != 0 {
		goto Y
	}
	ac = 5
Z:
	a2 = 5
	a3 = W << (uint(a2) % 32)
	a4 = l0 + 128
	a5 = *(*int32)(unsafe.Add(a, uint32(a3+(a4+ac<<2))))
	if a5|base.B2i32(ac == a2) == 0 {
		goto aa
	}
	K = a5
ab:
	if base.B2i32(K == 0)|base.B2i32(K == 25884694) != 0 {
		u = p
		goto c
	}
	A = K
X:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1236)))
	if cX != 0 {
		goto ac
	}
	c1 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(c1)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	g = l0 + 824
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if c2 == 0 {
		goto n
	}
	bb = 0
	ah = A + 2
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = bb + 1
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if c3 != 0 {
		bb = L
		ah = ah + 2
		goto ad
	}
	if L == 0 {
		goto n
	}
	if L < 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	c5 = Fn8749(m, c+16, A, 0, L)
	a = m.M
	b = m.StepsLeft
n:
	c6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < c6 {
		goto h
	}
	bc = 0
	m.StepsLeft = b - 1
	c7 = Fn8750(m, l0+828, c+16, bc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+400)) = l0 + 896
	m.StepsLeft = b - 1
	Fn9813(m, g, l3)
	a = m.M
	b = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bc < c8 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+396))
	o = *(*int32)(unsafe.Add(a, uint32(g)+392))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	aj = B >> 5
	if B < 0 {
		goto af
	}
	bd = aj
ag:
	if uint32(bd) <= uint32(t) {
		N = B
		O = t
		P = ai
		Q = aj
		goto o
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if B&2 != 0 {
		goto ah
	}
	be = c9
ai:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1+be))))
	if da != 59 {
		N = B
		O = t
		P = ai
		Q = aj
		goto o
	}
	m.StepsLeft = b - 1
	db = Fn8768(m, o, t)
	a = m.M
	b = m.StepsLeft
	if uint32(db) < 65536 {
		goto aj
	}
	bf = 2
ak:
	ak = bf + t
	*(*int32)(unsafe.Add(a, uint32(g)+396)) = ak
	bg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	al = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	bh = al >> 5
	if al < 0 {
		goto al
	}
	bi = bh
am:
	if ak == bi {
		N = al
		O = ak
		P = bg
		Q = bh
		goto o
	}
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+404)) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(g)+400)) = l0 + 1056
	m.StepsLeft = b - 1
	Fn9813(m, g, l3)
	a = m.M
	b = m.StepsLeft
	dd = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dd {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)+392))
	bk = int32(*(*int16)(unsafe.Add(a, uint32(bj)+4)))
	de = *(*int32)(unsafe.Add(a, uint32(g)+396))
	df = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	N = bk
	O = de
	P = df
	Q = bk >> 5
o:
	if N < 0 {
		goto an
	}
	bl = Q
ao:
	if O == bl {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65555
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if dg&4 == 0 {
		goto p
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bm = dh - 4
	di = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = di - 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	if bn != 0 {
		goto p
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bo = dj - 4
	if bo == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
p:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+1232))
	dk = 44
	*(*uint8)(unsafe.Add(a, uint32(bp)+20)) = uint8(dk)
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = g
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+1232))
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if dl != 0 {
		goto ap
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+16))
	m.StepsLeft = b - 1
	dp = m.T0[do].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	bs = dq & 1
	if bs != 0 {
		goto aq
	}
	bt = 3
ar:
	if bs != 0 {
		goto as
	}
	bu = 2
at:
	if dp != 0 {
		goto au
	}
	bv = bu
av:
	bw = bv
aw:
	*(*int32)(unsafe.Add(a, uint32(bq)+256)) = 8
	*(*int32)(unsafe.Add(a, uint32(bq)+252)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+1232))
	if bx != 0 {
		goto ax
	}
	by = 0
ay:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = by
	u = p
c:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = dr - u
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	S = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(i))) = S
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+132)) = uint8(ds)
	goto F
G:
	m.StepsLeft = b - 1
	Fn9841(m, i, l1, l3)
	a = m.M
	b = m.StepsLeft
	V = T
	p = T
	goto J
H:
	at = as + bT - 1
	goto I
K:
	W = V
	goto L
M:
	v = ay
	goto N
O:
	w = v
	bz = am
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = 0 - q + w
	if az < 0 {
		an = 0
		goto v
	}
	if ax <= az {
		an = 0
		goto v
	}
	dt = int64(*(*int8)(unsafe.Add(a, uint32(base.I32_wrap_i64(R)-q+w))))
	an = dt
v:
	bA = an + bz*10
	if 0 < w {
		w = w - 1
		bz = bA
		goto az
	}
	C = bA
	goto m
P:
	bB = 1
	bC = ao + bB
	aA = 2
	E = v - q
	F = v<<(uint(aA)%32) - q<<(uint(aA)%32)
	bD = 0
	bE = ao
	bF = bC & 62
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(E) <= 15 {
		goto aB
	}
	bG = 0
aC:
	if uint32(E-1) <= 15 {
		goto aD
	}
	bH = 0
aE:
	ap = (bD*10+bG)*10 + bH
	bI = 2
	bJ = bE - bI
	bK = bF - bI
	if bK != 0 {
		E = E - 2
		F = F - 8
		bD = ap
		bE = bJ
		bF = bK
		goto aA
	}
	if bC&bB == 0 {
		C = ap
		goto m
	}
	bL = ap
	bM = bJ
	goto Q
aB:
	bG = int64(uint64(R)>>(uint(base.I64_extend_i32_u(F))%64)) & 15
	goto aC
aD:
	bH = int64(uint64(R)>>(uint(base.I64_extend_i32_u(F-4))%64)) & 15
	goto aE
R:
	bN = int64(uint64(R)>>(uint(base.I64_extend_i32_u(aB<<2))%64)) & 15
	goto S
T:
	aq = 0 - C
	goto U
V:
	aC = 28
	goto W
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if aE == 0 {
		goto aF
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	m.StepsLeft = b - 1
	b4 = m.T0[b3].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	if b4 != 0 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	m.StepsLeft = b - 1
	b7 = m.T0[b6].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	if b7 != 0 {
		goto w
	}
	G = aE
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(G)+72))
	m.StepsLeft = b - 1
	b9 = Fn9976(m, b8, l1)
	a = m.M
	b = m.StepsLeft
	if b9 != 0 {
		goto aH
	}
	aG = *(*int32)(unsafe.Add(a, uint32(G)+68))
	if aG != 0 {
		G = aG
		goto aG
	}
w:
	aH = 25893106
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aH
	ca = 168
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(ca)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH
x:
	d = c + 16
	aI = 0
	cd = m.G0
	e = cd + -64
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if f < aI {
		goto aI
	}
	aJ = f >> 5
aJ:
	switch aJ - 1 {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	default:
	}
a:
	z = -1
i:
	n = z
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	aX = 0
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if cS&4 == aX {
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aY = cT - 4
	cU = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = cU - 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	if aZ != 0 {
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a0 = cV - 4
	if a0 == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
q:
	if aX <= n {
		goto aP
	}
	a1 = 5
aQ:
	ac = a1
	goto Z
aF:
	aF = 25893088
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aF
	b1 = 264
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(b1)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF
	goto x
aH:
	cb = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(cb)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	m.StepsLeft = b - 1
	cc = Fn8750(m, c+16, G+4, 0)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 25905956
	n = 4
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25905932
	n = 1
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25905920
	n = 6
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25905926
	if r == 2 {
		z = 7
		goto i
	}
	goto a
aO:
	if f&1 != 0 {
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f&2 != 0 {
		goto aR
	}
	l = cM
aS:
	if l == 25905976 {
		goto B
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if cN != 111 {
		goto e
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if cO != 116 {
		goto e
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if cP != 104 {
		goto e
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if cQ != 101 {
		goto e
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	if cR == 114 {
		goto B
	}
e:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 25905976
	goto a
aN:
	if f&1 != 0 {
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f&2 != 0 {
		goto aT
	}
	s = cB
aU:
	if s == 25905956 {
		goto y
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if cC != 109 {
		goto k
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	if cD != 97 {
		goto k
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if cE != 110 {
		goto k
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	if cF == 121 {
		goto y
	}
k:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 25905956
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aV&1 != 0 {
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = base.I32_extend16_s(aV)
	if ab < 0 {
		goto aV
	}
	h = ab >> 5
aW:
	if h <= 0 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ab&2 != 0 {
		goto aX
	}
	aW = cH
aY:
	y = h>>31&h<<1 + aW
	if y == 25905966 {
		goto b
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if cI != 122 {
		goto l
	}
	if uint32(h) < 2 {
		goto b
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	if cJ != 101 {
		goto l
	}
	if h == 2 {
		goto b
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if cK != 114 {
		goto l
	}
	if uint32(h) < 4 {
		goto b
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(y)+6)))
	if cL == 111 {
		goto b
	}
l:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 25905966
	goto a
aM:
	if f&1 != 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f&2 != 0 {
		goto aZ
	}
	x = cn
a0:
	if x == 25905932 {
		goto z
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if co != 111 {
		goto r
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(x)+2)))
	if cp != 110 {
		goto r
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if cq == 101 {
		goto z
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 25905932
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aQ&1 != 0 {
		goto s
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = base.I32_extend16_s(aQ)
	if Z < 0 {
		goto a1
	}
	j = Z >> 5
a2:
	if j <= 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if Z&2 != 0 {
		goto a3
	}
	aR = cs
a4:
	I = j>>31&j<<1 + aR
	if I == 25905940 {
		goto f
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if ct != 116 {
		goto s
	}
	if uint32(j) < 2 {
		goto f
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(I)+2)))
	if cu != 119 {
		goto s
	}
	if j == 2 {
		goto f
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	if cv == 111 {
		goto f
	}
s:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 25905940
a5:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aS&1 != 0 {
		goto t
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = base.I32_extend16_s(aS)
	if aa < 0 {
		goto a6
	}
	k = aa >> 5
a7:
	if k <= 0 {
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aa&2 != 0 {
		goto a8
	}
	aT = cx
a9:
	J = k>>31&k<<1 + aT
	if J == 25905948 {
		goto g
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if cy != 102 {
		goto t
	}
	if uint32(k) < 2 {
		goto g
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(J)+2)))
	if cz != 101 {
		goto t
	}
	if k == 2 {
		goto g
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(J)+4)))
	if cA == 119 {
		goto g
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 25905948
	goto a
aL:
	if f&1 != 0 {
		goto C
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f&2 != 0 {
		goto ba
	}
	H = cg
bb:
	if H == 25905920 {
		goto A
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if ch != 61 {
		goto C
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(H)+2)))
	if ci == 48 {
		goto A
	}
C:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 25905920
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aO&1 != 0 {
		goto D
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = base.I32_extend16_s(aO)
	if X < 0 {
		goto bc
	}
	r = X >> 5
bd:
	if r <= 0 {
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if X&2 != 0 {
		goto be
	}
	aP = ck
bf:
	Y = r>>31&r<<1 + aP
	if Y == 25905926 {
		goto j
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if cl != 61 {
		goto D
	}
	if uint32(r) < 2 {
		goto j
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+2)))
	if cm == 49 {
		goto j
	}
D:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25905926
	goto a
aK:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f&2 != 0 {
		goto bg
	}
	aK = cf
bh:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if aL == 49 {
		goto bi
	}
	aM = -1
bj:
	if aL == 48 {
		goto bk
	}
	aN = aM
bl:
	n = aN
	goto d
aI:
	aJ = ce
	goto aJ
bg:
	aK = c + 22
	goto bh
bi:
	aM = 7
	goto bj
bk:
	aN = 6
	goto bl
ba:
	H = c + 22
	goto bb
bc:
	r = cj
	goto bd
be:
	aP = c + 22
	goto bf
aZ:
	x = c + 22
	goto a0
f:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 25905940
	if j == 3 {
		z = 2
		goto i
	}
	goto a5
a1:
	j = cr
	goto a2
a3:
	aR = c + 22
	goto a4
g:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 25905948
	aU = 3
	if k != aU {
		goto a
	}
	z = aU
	goto i
a6:
	k = cw
	goto a7
a8:
	aT = c + 22
	goto a9
aT:
	s = c + 22
	goto aU
b:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 25905966
	if h != 4 {
		goto a
	}
	z = aI
	goto i
aV:
	h = cG
	goto aW
aX:
	aW = c + 22
	goto aY
B:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 25905976
	n = 5
	goto d
aR:
	l = c + 22
	goto aS
aP:
	a1 = n
	goto aQ
aa:
	cW = *(*int32)(unsafe.Add(a, uint32(a3+a4+20)))
	K = cW
	goto ab
ac:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if a6 <= 0 {
		u = p
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = 0
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = cY + ad<<3
	cZ = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	ae = A
	af = cZ
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if ag == 0 {
		goto bo
	}
	a9 = 2
	if a8 == ag {
		ae = ae + a9
		af = af + a9
		goto bn
	}
bo:
	if a8 == ag {
		c0 = *(*int32)(unsafe.Add(a, uint32(a7)))
		m.StepsLeft = b - 1
		Fn9787(m, c0, l2, l1, l3)
		a = m.M
		b = m.StepsLeft
		u = p
		goto c
	}
	ba = ad + 1
	if ba == a6 {
		u = p
		goto c
	}
	ad = ba
	goto bm
ae:
	c4 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(c4)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	goto n
af:
	bd = ai
	goto ag
ah:
	be = o + 6
	goto ai
aj:
	bf = 1
	goto ak
al:
	bi = bg
	goto am
an:
	bl = P
	goto ao
ap:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if dm&1 != 0 {
		goto bp
	}
	br = 3
bq:
	bw = br
	goto aw
bp:
	br = 0
	goto bq
aq:
	bt = 0
	goto ar
as:
	bu = 1
	goto at
au:
	bv = bt
	goto av
ax:
	by = bx + 4
	goto ay
}
func Fn9680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bR, c, bS, bT, bU, aO, bV, bW, s, bX, G, T, aP, bY, bZ int32
	var b0, b1, b2, b3, n, h, i, b4, aQ, t, aR, U, b5, b6, H, b7 int32
	var V, b8, b9, u, g, W, X, aS, ca, Y, cb, cc, aT, aU, cd, ce int32
	var Z, aV, aa, ab, ac, I, aW, ad, ae, af, aX, ag, ah, ai, J, aY int32
	var aj, ak, al, aZ, am, an, ao, K, a0, ap, aq, d, cf, cg, ch, ci int32
	var cj, a1, ck, cl, v, cm, L, ar, a2, cn, co, cp, a3, cq, cr, w int32
	var p, a4, as, a5, cs, a6, a7, ct, q, a8, at, au, N, O, r, a9 int32
	var o, j, cu, cv, ba, cw, bb, cx, bc, bd, av, cy, be, x, bf, aw int32
	var bg, cz, ax, y, cA, k, bh, bi, ay, z, bj, az, bk, P, cB, bl int32
	var bm, bn, aA, bo, aB, bp, A, bq, br, aC, aD, bs, Q, cC, bt, aE int32
	var bu, cD, cE, cF, cG, bv, cH, bw, cI, bx, e, f, cJ, B, by, aF int32
	var bz, cK, aG, C, cL, l, bA, bB, aH, D, bC, aI, bD, R, cM, bE int32
	var bF, bG, aJ, bH, aK, bI, E, bJ, bK, aL, aM, bL, S, cN, bM, aN int32
	var bN, cO, cP, cQ, cR, bO, cS, bP, cT, bQ int32
	F = 0
	bR = m.G0
	c = bR - 176
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+260)) = uint8(F)
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	m.StepsLeft = b - 1
	bU = m.T0[bT].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if bU == 3 {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
	m.StepsLeft = b - 1
	m.T0[b2].(func(*base.Module, int32, int32, int32))(m, c+20, l2, l4)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < b3 {
		goto b
	}
	n = F
	h = F
	i = F
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if b4 <= n {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aQ != 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = *(*int32)(unsafe.Add(a, uint32(b7+n<<2)))
	if 0 <= V {
		goto x
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	u = H
	g = b9 + V&2147483647
c:
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if W != 0 {
		goto y
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+n<<2)))
	aT = W
	aU = cc
z:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aU
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cd == 50 {
		goto A
	}
B:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if base.B2i32(Z == 0)|base.B2i32(Z != aV) != 0 {
		ad = Z
		ae = aV
		goto j
	}
	aa = g + 1
	ab = 8523507
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if I == 0 {
		ad = I
		ae = ac
		goto j
	}
	aW = 1
	if I == ac {
		aa = aa + aW
		ab = ab + aW
		goto C
	}
	ad = I
	ae = ac
j:
	if ad-ae == 0 {
		d = l0 + 196
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if base.B2i32(af == 0)|base.B2i32(af != aX) != 0 {
		aj = af
		ak = aX
		goto k
	}
	ag = g + 1
	ah = 8513361
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if J == 0 {
		aj = J
		ak = ai
		goto k
	}
	aY = 1
	if J == ai {
		ag = ag + aY
		ah = ah + aY
		goto D
	}
	aj = J
	ak = ai
k:
	if aj-ak == 0 {
		d = l0 + 132
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if base.B2i32(al == 0)|base.B2i32(al != aZ) != 0 {
		ap = al
		aq = aZ
		goto l
	}
	am = g + 1
	an = 8409140
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if K == 0 {
		ap = K
		aq = ao
		goto l
	}
	a0 = 1
	if K == ao {
		am = am + a0
		an = an + a0
		goto E
	}
	ap = K
	aq = ao
l:
	if ap-aq != 0 {
		e = h
		f = i
		goto a
	}
	d = l0 + 68
d:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if 31 < uint32(cf) {
		e = h
		f = i
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l2)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	m.StepsLeft = b - 1
	ci = m.T0[ch].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if ci == 3 {
		goto F
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = a3
	cq = *(*int32)(unsafe.Add(a, uint32(l2)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	m.StepsLeft = b - 1
	w = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, l2, c+172, l4)
	a = m.M
	b = m.StepsLeft
	if w == a3 {
		goto G
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if p < -1 {
		goto H
	}
	if p == -1 {
		goto I
	}
	a6 = 1
	a7 = 0
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(w+p<<(uint(a6)%32)))))
	if ct != 0 {
		at = a6
		au = p
		N = a7
		O = a7
		goto m
	}
	q = p
J:
	if q <= 1023 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+110)) = q
	a8 = 65512
L:
	at = a8
	au = q
	N = q + 1
	O = w
m:
	*(*int32)(unsafe.Add(a, uint32(c)+114)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+118)) = O
	r = at
	a9 = au
	o = N
	j = O
M:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cu&4 == 0 {
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ba = cv - 4
	cw = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = cw - 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	if bb != 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bc = cx - 4
	if bc == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(r)
	if r&2 == 0 {
		goto N
	}
	bd = base.I32_extend16_s(r) >> 5 << 1
	if bd != 0 {
		goto O
	}
P:
	if r&4 == 0 {
		e = o
		f = j
		goto a
	}
	av = j - 4
	cy = *(*int32)(unsafe.Add(a, uint32(av)))
	be = cy - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = be
	if be != 0 {
		e = o
		f = j
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
	e = o
	f = j
a:
	cJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cJ <= 0 {
		n = n + 1
		h = e
		i = f
		goto v
	}
b:
	m.G0 = c + 176
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	aF = c + 44
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+4)))
	if bz&1 != 0 {
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	aG = base.I32_extend16_s(bz)
	if aG&2 != 0 {
		goto Q
	}
	C = cK
R:
	cL = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if aG < 0 {
		goto S
	}
	l = aG >> 5
T:
	m.StepsLeft = b - 1
	bA = Fn8915(m, C, l, 25885920, 12)
	a = m.M
	b = m.StepsLeft
	if bA == 0 {
		goto g
	}
	bB = (bA - C) >> 1
	if bB < 0 {
		goto g
	}
	aH = bB + 12
	if aH < l {
		goto U
	}
	D = l
V:
	bC = 0
	if bC < D {
		goto W
	}
	aI = bC
X:
	if l <= aI {
		goto n
	}
	bD = 1
	R = aI << (uint(bD) % 32)
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(R+C))))
	if cM != 47 {
		goto Z
	}
	bF = R >> 1
	if 0 <= bF {
		bG = bF
		goto aa
	}
n:
	bG = l
aa:
	aJ = bG - aH
	bH = l - D
	if aJ < bH {
		goto ab
	}
	aK = bH
ac:
	bI = 0
	if bI <= aJ {
		goto ad
	}
	E = bI
ae:
	if 25 < E {
		goto o
	}
	bJ = l0 + 260
	if 0 < E {
		goto af
	}
ag:
	if 24 < uint32(E) {
		goto o
	}
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ+E))) = uint8(cO)
o:
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+284)) = uint8(cP)
g:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 25837860
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if cQ&4 == 0 {
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bO = cR - 4
	cS = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = cS - 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	if bP != 0 {
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bQ = cT - 4
	if bQ == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bQ)
	a = m.M
	b = m.StepsLeft
	goto b
p:
	if B <= 1023 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B
	by = 65512
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = s
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = B + 1
	goto f
u:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aO
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	m.StepsLeft = b - 1
	s = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, l2, c+108, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 25837860
	if s == aO {
		goto aj
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if -1 <= G {
		goto ak
	}
al:
	b0 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(b0)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	goto f
aj:
	bX = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(bX)
	goto f
ak:
	if G == -1 {
		goto am
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(s+G<<1))))
	if bZ == 0 {
		B = G
		goto p
	}
	goto al
am:
	T = 0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = T + 2
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(s+T))))
	if bY != 0 {
		T = aP
		goto an
	}
	B = (aP - 2) >> 1
	goto p
w:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(t)+20))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+n<<1))))
	if !(U < aR) {
		b6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
		u = t
		g = b6 + U - aR
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = t
	g = b5 + U
	goto c
x:
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	u = H
	g = b8 + V
	goto c
y:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W+n<<1))))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if aS <= X {
		goto ao
	}
	Y = X
ap:
	aT = Y
	aU = Y | 1610612736
	goto z
ao:
	ca = *(*int32)(unsafe.Add(a, uint32(u)+28))
	Y = ca + (X - aS)
	goto ap
A:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ce == 0 {
		d = l0 + 4
		goto d
	}
	goto B
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	aw = c + 108
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+4)))
	if bg&1 != 0 {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	ax = base.I32_extend16_s(bg)
	if ax&2 != 0 {
		goto aq
	}
	y = cz
ar:
	cA = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if ax < 0 {
		goto as
	}
	k = ax >> 5
at:
	m.StepsLeft = b - 1
	bh = Fn8915(m, y, k, 25885920, 12)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto i
	}
	bi = (bh - y) >> 1
	if bi < 0 {
		goto i
	}
	ay = bi + 12
	if ay < k {
		goto au
	}
	z = k
av:
	bj = 0
	if bj < z {
		goto aw
	}
	az = bj
ax:
	if k <= az {
		goto q
	}
	bk = 1
	P = az << (uint(bk) % 32)
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(P+y))))
	if cB != 47 {
		goto az
	}
	bm = P >> 1
	if 0 <= bm {
		bn = bm
		goto aA
	}
q:
	bn = k
aA:
	aA = bn - ay
	bo = k - z
	if aA < bo {
		goto aB
	}
	aB = bo
aC:
	bp = 0
	if bp <= aA {
		goto aD
	}
	A = bp
aE:
	if 25 < A {
		goto r
	}
	bq = l0 + 260
	if 0 < A {
		goto aF
	}
aG:
	if 24 < uint32(A) {
		goto r
	}
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(bq+A))) = uint8(cD)
r:
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+284)) = uint8(cE)
i:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 25837860
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if cF&4 == 0 {
		e = h
		f = i
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bv = cG - 4
	cH = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = cH - 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	if bw != 0 {
		e = h
		f = i
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bx = cI - 4
	if bx == 25542640 {
		e = h
		f = i
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
	e = h
	f = i
	goto a
s:
	if x <= 1023 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = x
	bf = 65512
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = v
	*(*uint16)(unsafe.Add(a, uint32(c)+112)) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = x + 1
	goto h
F:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
	if cj != 0 {
		e = h
		f = i
		goto a
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = a1
	ck = *(*int32)(unsafe.Add(a, uint32(l2)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+20))
	m.StepsLeft = b - 1
	v = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, l2, c+172, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 25837860
	if v == a1 {
		goto aJ
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if -1 <= L {
		goto aK
	}
aL:
	cp = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+112)) = uint16(cp)
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 0
	goto h
aJ:
	cm = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+112)) = uint16(cm)
	goto h
aK:
	if L == -1 {
		goto aM
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(v+L<<1))))
	if co == 0 {
		x = L
		goto s
	}
	goto aL
aM:
	ar = 0
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = ar + 2
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(v+ar))))
	if cn != 0 {
		ar = a2
		goto aN
	}
	x = (a2 - 2) >> 1
	goto s
G:
	r = 2
	a9 = aT
	o = h
	j = i
	goto M
H:
	a4 = 0
	at = 1
	au = p
	N = a4
	O = a4
	goto m
I:
	as = 0
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = as + 2
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(as+w))))
	if cs != 0 {
		as = a5
		goto aO
	}
	q = (a5 - 2) >> 1
	goto J
K:
	a8 = q<<5 | 8
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	if 0 <= base.I32_extend16_s(r) {
		e = o
		f = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	e = o
	f = j
	goto a
O:
	base.MemoryCopy(m, d+6, c+108, bd)
	goto P
aH:
	bf = x<<5 | 8
	goto aI
aq:
	y = c + 114
	goto ar
as:
	k = cA
	goto at
au:
	z = ay
	goto av
aw:
	az = z
	goto ax
az:
	bl = P + 2
	if k<<(uint(bk)%32) != bl {
		P = bl
		goto ay
	}
	goto q
aB:
	aB = aA
	goto aC
aD:
	A = aB
	goto aE
aF:
	br = 1
	aC = bq
	aD = y + z<<(uint(br)%32)
	bs = aB + br
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if uint32(Q) <= 127 {
		goto aQ
	}
aR:
	bt = 0
aS:
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(bt)
	aE = 1
	bu = bs - aE
	if aE < bu {
		aC = aC + aE
		aD = aD + 2
		bs = bu
		goto aP
	}
	goto aG
aQ:
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(cC)>>(uint(Q)%32))&1 != 0 {
		bt = Q
		goto aS
	}
	goto aR
ah:
	by = B<<5 | 8
	goto ai
Q:
	C = c + 50
	goto R
S:
	l = cL
	goto T
U:
	D = aH
	goto V
W:
	aI = D
	goto X
Z:
	bE = R + 2
	if l<<(uint(bD)%32) != bE {
		R = bE
		goto Y
	}
	goto n
ab:
	aK = aJ
	goto ac
ad:
	E = aK
	goto ae
af:
	bK = 1
	aL = bJ
	aM = C + D<<(uint(bK)%32)
	bL = aK + bK
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if uint32(S) <= 127 {
		goto aU
	}
t:
	bM = 0
aV:
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(bM)
	aN = 1
	bN = bL - aN
	if aN < bN {
		aL = aL + aN
		aM = aM + 2
		bL = bN
		goto aT
	}
	goto ag
aU:
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(cN)>>(uint(S)%32))&1 != 0 {
		bM = S
		goto aV
	}
	goto t
	goto t
}
func Fn10223(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bj, d6, c, d7, y, g, bk, d8, bl, bm, bn, bo, bp, bq, d9, aw int32
	var ea, d, br, bs, l, eb, B, T, ax, q, bt, ay, U, bu, bv, bw int32
	var bx, az, ec, ed, ee, by, bz, bA, aA, bB, aB, bC, ef, V, h, bD int32
	var bE, bF, bG, aC, bH, bI, bJ, bK, aD, bL, bM, bN, bO, bP, aE, C int32
	var bQ, W, eg, eh, bR, aF, bS, J, r, X, bT, ei, bU, bV, s, aG int32
	var bW, Y, bX, bY, z, aH, aI, aJ, Z, bZ, ej, b0, ek, el, em, aa int32
	var b1, b2, b3, b4, b5, t, en, eo, b6, ep, aK, b7, b8, n, aL, aM int32
	var eq, ab, er, es, b9, ac, et, eu, ev, j, K, D, ad, ca, cb, L int32
	var cc, cd, ce, cf, aN, ae, e, cg, ch, ci, o, ew, E, af, aO, u int32
	var cj, aP, ag, ck, cl, cm, cn, aQ, ex, ey, ez, co, cp, cq, aR, cr int32
	var aS, cs, eA, ah, i, ct, cu, cv, cw, aT, cx, cy, cz, cA, aU, cB int32
	var cC, cD, cE, cF, aV, F, cG, ai, eB, eC, cH, aW, cI, N, v, aj int32
	var cJ, eD, cK, cL, w, aX, cM, ak, cN, cO, A, aY, aZ, a0, al, cP int32
	var eE, cQ, eF, eG, eH, am, cR, cS, cT, cU, cV, x, eI, eJ, cW, eK int32
	var a1, cX, cY, p, a2, a3, eL, an, eM, eN, cZ, ao, eO, eP, eQ, k int32
	var O, G, c0, ap, P, c1, eR, c2, c3, aq, H, c4, c5, a4, c6, c7 int32
	var c8, a5, c9, a6, da, a7, db, dc, Q, dd, de, eS, eT, eU, df, eV int32
	var dg, eW, dh, eX, di, a8, a9, dj, ar, ba, dk, eY, f, bb, as, dl int32
	var eZ, e0, e1, e2, e3, dm, e4, dn, e5, do, e6, e7, dp, e8, dq, e9 int32
	var dr, fa, ds, dt, fb, du, R, dv, dw, fc, fd, fe, dx, ff, dy, fg int32
	var dz, dA, fh, dB, bc, at, bd, dC, dD, be, dE, I, dF, fi, dG, dH int32
	var dI, dJ, dK, fj, dL, dM, fk, dN, S, dO, dP, fl, fm, fn, dQ, fo int32
	var dR, fp, dS, fq, dT, dU, fr, dV, dW, bf, bg, au, fs, dX, ft, fu int32
	var av, fv, dY, fw, fx int32
	var dZ, bh, bi, d0, d1, d2, d3, d4, fy, d5 int64
	_, _, _, _, _, _, _ = d9, eb, ew, eS, e1, fc, fl
	bj = 0
	d6 = m.G0
	c = d6 - 80
	m.G0 = c
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if y < bj {
		goto L
	}
	g = y >> 5
M:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bk == 0 {
		goto N
	}
	aw = -1
	if y&1 == 0 {
		goto O
	}
	ap = aw
	P = aw
P:
	c1 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	eR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap < g-1 {
		goto Q
	}
	di = bk
R:
	dZ = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if a8&1 != 0 {
		goto S
	}
	bh = 1
T:
	if 2 <= uint32(a8) {
		goto U
	}
	d4 = bh
V:
	ar = 0
	ba = c + 16
	fy = base.I64_div_u_s(l1, d4)
	dk = base.I32_wrap_i64(fy)
	eY = m.G0
	f = eY - 176
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+172)) = ar
	*(*int64)(unsafe.Add(a, uint32(f)+164)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = 25872676
	bb = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+100)) = uint16(bb)
	as = 25837860
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = as
	dl = 25872580
	*(*int32)(unsafe.Add(a, uint32(f))) = dl
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bb
	eZ = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+32)) = uint16(eZ)
	d5 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = d5
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = d5
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_s(dk)
	m.StepsLeft = b - 1
	e0 = Fn10286(m, di, f, base.F64_convert_i32_s(dk), f+96, f+160, l5)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(ba)+4)) = uint16(bb)
	*(*int32)(unsafe.Add(a, uint32(ba))) = as
	m.StepsLeft = b - 1
	e1 = Fn8750(m, ba, e0, ar)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = dl
	m.StepsLeft = b - 1
	Fn9332(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = as
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if e2&4 == ar {
		goto n
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	dm = e3 - 4
	e4 = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = e4 - 1
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	if dn != 0 {
		goto n
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	do = e5 - 4
	if do == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, do)
	a = m.M
	b = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = 25837860
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+100)))
	if e6&4 == 0 {
		goto o
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	dp = e7 - 4
	e8 = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = e8 - 1
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq
	if dq != 0 {
		goto o
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	dr = e9 - 4
	if dr == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, dr)
	a = m.M
	b = m.StepsLeft
o:
	m.G0 = f + 176
	fa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if ds&2 != 0 {
		goto W
	}
	dt = fa
X:
	fb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	du = base.I32_extend16_s(ds)
	if du < 0 {
		goto Y
	}
	R = du >> 5
Z:
	dv = 0
	if dv < R {
		goto aa
	}
	dw = dv
ab:
	m.StepsLeft = b - 1
	fc = Fn8759(m, l2, l3, 0, dt, R>>31&R, dw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if fd&4 == 0 {
		goto p
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dx = fe - 4
	ff = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = ff - 1
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	if dy != 0 {
		goto p
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dz = fg - 4
	if dz == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, dz)
	a = m.M
	b = m.StepsLeft
p:
	if c1 < ar {
		goto ac
	}
	dA = c1 >> 5
ad:
	if P <= 0 {
		goto k
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	bc = base.I32_extend16_s(dB)
	if bc < 0 {
		goto ae
	}
	at = bc >> 5
af:
	bd = at >> 31 & at
	if dB&17 == 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	dF = l0 + bd<<1 + 22
ai:
	fi = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(fi)
	dG = 0
	dI = dF
	dJ = dG
	dK = dG
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dJ
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dK
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dI
	fj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if dL&2 != 0 {
		goto ak
	}
	dM = fj
al:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dN = base.I32_extend16_s(dL)
	if dN < 0 {
		goto am
	}
	S = dN >> 5
an:
	dO = 0
	if dO < S {
		goto ao
	}
	dP = dO
ap:
	m.StepsLeft = b - 1
	fl = Fn8759(m, l2, l3, 0, dM, S>>31&S, dP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if fm&4 == 0 {
		goto k
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dQ = fn - 4
	fo = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = fo - 1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR
	if dR != 0 {
		goto k
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dS = fp - 4
	if dS == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, dS)
	a = m.M
	b = m.StepsLeft
k:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	dT = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if dT < 0 {
		goto aq
	}
	dU = dT >> 5
ar:
	fr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dV = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if dV < 0 {
		goto as
	}
	dW = dV >> 5
at:
	bf = dU + dA - dW
	bg = P
au:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if au != 0 {
		goto av
	}
aw:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if av != 0 {
		goto ax
	}
ay:
	m.G0 = c + 80
	m.StepsLeft = b
	return
L:
	g = d7
	goto M
N:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if y&2 != 0 {
		goto az
	}
	bl = d8
aA:
	bm = g >> 31 & g
	bn = g - bm
	if g < bn {
		goto aB
	}
	bo = bn
aC:
	bp = 0
	if bp <= g {
		goto aD
	}
	bq = bp
aE:
	m.StepsLeft = b - 1
	d9 = Fn8759(m, l2, l3, 0, bl, bm, bq)
	a = m.M
	b = m.StepsLeft
	bf = bj
	bg = g
	goto au
az:
	bl = l0 + 22
	goto aA
aB:
	bo = g
	goto aC
aD:
	bq = bo
	goto aE
O:
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if y&2 != 0 {
		goto aF
	}
	d = ea
aG:
	br = g >> 31 & g
	bs = g - br
	if bs < g {
		goto aH
	}
	l = g
aI:
	eb = 25896698
	if base.B2i32(d == 0)|base.B2i32(l < -1) != 0 {
		goto a
	}
	if l&-1 < 0 {
		goto aJ
	}
	aB = 0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = aB + 2
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+uint32(_consts[31]))))
	if ef != 0 {
		aB = bC
		goto aK
	}
	V = (bC - 2) >> 1
	if V == 0 {
		K = d
		goto g
	}
	h = int32(*(*uint16)(unsafe.Add(a, _consts[31])))
	if base.B2i32(h&-2048 == 55296)|base.B2i32(V != 1) == 0 {
		goto aL
	}
	s = V << 1
	if l < 0 {
		goto aM
	}
	if l < V {
		goto a
	}
	b7 = l << 1
	if b7 == s-2 {
		goto a
	}
	b8 = d + b7
	n = d
	aL = d + s
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = n + 2
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if eq != h {
		goto q
	}
	if s != 2 {
		goto aO
	}
	ac = aM
aP:
	if base.B2i32(h&64512 != 56320)|base.B2i32(d == n) == 0 {
		goto aQ
	}
aR:
	if ac == b8 {
		j = n
		goto c
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(ac-2))))
	if eu&-1024 != 55296 {
		j = n
		goto c
	}
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if ev&64512 != 56320 {
		j = n
		goto c
	}
q:
	if aM != b8-s+2 {
		n = aM
		aL = aL + 2
		goto aN
	}
a:
	j = 0
c:
	D = j
l:
	if D != 0 {
		goto aS
	}
	cf = aw
	aN = br
	ae = g
aT:
	e = d + aN<<1
	cg = g - aN
	if ae < cg {
		goto aU
	}
	ch = cg
aV:
	ci = 0
	if ci <= ae {
		goto aW
	}
	o = ci
aX:
	ew = 25896704
	if base.B2i32(e == 0)|base.B2i32(o < -1) != 0 {
		goto b
	}
	if o&-1 < 0 {
		goto aY
	}
	aS = 0
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = aS + 2
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+uint32(_consts[32]))))
	if eA != 0 {
		aS = cs
		goto aZ
	}
	ah = (cs - 2) >> 1
	if ah == 0 {
		O = e
		goto h
	}
	i = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	if base.B2i32(i&-2048 == 55296)|base.B2i32(ah != 1) == 0 {
		goto a0
	}
	w = ah << 1
	if o < 0 {
		goto a1
	}
	if o < ah {
		goto b
	}
	cX = o << 1
	if cX == w-2 {
		goto b
	}
	cY = e + cX
	p = e
	a2 = e + w
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = p + 2
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if eL != i {
		goto r
	}
	if w != 2 {
		goto a3
	}
	ao = a3
a4:
	if base.B2i32(i&64512 != 56320)|base.B2i32(e == p) == 0 {
		goto a5
	}
a6:
	if ao == cY {
		k = p
		goto d
	}
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(ao-2))))
	if eP&-1024 != 55296 {
		k = p
		goto d
	}
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if eQ&64512 != 56320 {
		k = p
		goto d
	}
r:
	if a3 != cY-w+2 {
		p = a3
		a2 = a2 + 2
		goto a2
	}
b:
	k = 0
d:
	G = k
m:
	if G != 0 {
		goto a7
	}
	c0 = -1
a8:
	ap = c0
	P = cf
	goto P
aF:
	d = l0 + 22
	goto aG
aH:
	l = bs
	goto aI
g:
	D = K
	goto l
aJ:
	B = int32(*(*uint16)(unsafe.Add(a, _consts[31])))
	if B == 0 {
		K = d
		goto g
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	ax = int32(*(*uint16)(unsafe.Add(a, _consts[33])))
	if ax|base.B2i32(B&63488 == 55296) == 0 {
		goto a9
	}
	if T&65535 == 0 {
		goto a
	}
	q = d
	bt = T
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = q + 2
	if bt&65535 != B {
		goto s
	}
	if ax != 0 {
		goto bb
	}
	az = ay
bc:
	if base.B2i32(B&64512 != 56320)|base.B2i32(d == q) == 0 {
		goto bd
	}
be:
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(az-2))))
	if ed&64512 != 55296 {
		j = q
		goto c
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if ee&64512 != 56320 {
		j = q
		goto c
	}
s:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if by != 0 {
		q = ay
		bt = by
		goto ba
	}
	goto a
bf:
	bz = d
	bA = T
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bA&65535 == 0 {
		goto a
	}
	aA = bz + 2
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if bB != B {
		bz = aA
		bA = bB
		goto bg
	}
	j = aA
	goto c
a9:
	if T&65535 != B {
		goto bf
	}
	K = d
	goto g
bb:
	U = 2
	bu = ax
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(q+U))))
	if bv == 0 {
		goto a
	}
	if bv != bu&65535 {
		goto s
	}
	bw = U + 2
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(U)+uint32(_consts[33]))))
	if bx != 0 {
		U = bw
		bu = bx
		goto bh
	}
	az = q + bw
	goto bc
bd:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(q-2))))
	if ec&64512 == 55296 {
		goto s
	}
	goto be
aL:
	if l < 0 {
		goto bi
	}
	if l == 0 {
		goto a
	}
	X = d
	bT = l << 1
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if h == ei {
		K = X
		goto g
	}
	bU = 2
	bV = bT - bU
	if bV != 0 {
		X = X + bU
		bT = bV
		goto bj
	}
	goto a
bi:
	if h&63488 != 55296 {
		goto bk
	}
	bI = 0
	if d == bI {
		r = bI
		goto e
	}
	bJ = 0
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bK == bJ {
		r = bJ
		goto e
	}
	aD = d + 2
	if bK == h {
		goto bl
	}
	bN = 0
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if bO == bN {
		r = bN
		goto e
	}
	bP = bO
	aE = h & 56320
bm:
	C = d
	bQ = bP
	W = aD
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bQ != h {
		goto x
	}
	if aE == 55296 {
		goto bo
	}
	if aE != 56320 {
		r = W
		goto e
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if eg&64512 == 55296 {
		goto x
	}
	r = W
e:
	D = r
	goto l
i:
	r = J
	goto e
bk:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bD == h {
		J = d
		goto i
	}
	bE = d
	bF = bD
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 0
	if bF == bG {
		r = bG
		goto e
	}
	aC = bE + 2
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if bH != h {
		bE = aC
		bF = bH
		goto bp
	}
	J = aC
	goto i
bl:
	bL = 55296
	if h&56320 != bL {
		J = d
		goto i
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if bM&64512 == 56320 {
		bP = bM
		aE = bL
		goto bm
	}
	J = d
	goto i
bq:
	r = 0
	goto e
y:
	bS = 2
	if aF != 0 {
		C = C + bS
		bQ = aF
		W = W + bS
		goto bn
	}
	goto bq
bo:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(C+4))))
	if bR&64512 == 56320 {
		aF = bR
		goto y
	}
	J = C + 2
	goto i
x:
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(C+4))))
	aF = eh
	goto y
aM:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if aG == 0 {
		goto a
	}
	bW = 2
	Y = d + bW
	if s != bW {
		goto br
	}
	if aG == h {
		goto bs
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if b2 != 0 {
		b4 = b2
		goto z
	}
	goto a
br:
	bX = d + s
	bY = aG
	z = d
	aH = Y
	aI = bX
	aJ = bX - 2
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bY&65535 != h {
		goto t
	}
	Z = 2
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(z+Z))))
	if bZ == 0 {
		goto a
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[31]))))
	if bZ != ej {
		goto t
	}
	b0 = Z + 2
	if s != b0 {
		Z = b0
		goto bu
	}
	if base.B2i32(d == z)|base.B2i32(h&64512 != 56320) == 0 {
		goto bv
	}
bw:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	if el&64512 != 55296 {
		j = z
		goto c
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if em&64512 != 56320 {
		j = z
		goto c
	}
t:
	aa = 2
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if b1 != 0 {
		bY = b1
		z = z + aa
		aH = aH + aa
		aI = aI + aa
		aJ = aJ + aa
		goto bt
	}
	goto a
bv:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(z-2))))
	if ek&64512 == 55296 {
		goto t
	}
	goto bw
z:
	b5 = b4
	t = Y
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b5&65535 != h {
		goto A
	}
	if base.B2i32(h&64512 != 56320) == 0 {
		goto by
	}
bz:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if eo&64512 != 55296 {
		goto bA
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(t+2))))
	if b6&64512 == 56320 {
		aK = b6
		goto B
	}
	D = t
	goto l
bB:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if b3&64512 != 56320 {
		j = d
		goto c
	}
	b4 = b3
	goto z
bs:
	if h&64512 == 55296 {
		goto bB
	}
	K = d
	goto g
B:
	if aK&65535 != 0 {
		b5 = aK
		t = t + 2
		goto bx
	}
	goto a
A:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(t+2))))
	aK = ep
	goto B
by:
	en = int32(*(*uint16)(unsafe.Add(a, uint32(t-2))))
	if en&64512 == 55296 {
		goto A
	}
	goto bz
bA:
	D = t
	goto l
aO:
	ab = 2
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(n+ab))))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+uint32(_consts[31]))))
	if er != es {
		goto q
	}
	b9 = ab + 2
	if s != b9 {
		ab = b9
		goto bC
	}
	ac = aL
	goto aP
aQ:
	et = int32(*(*uint16)(unsafe.Add(a, uint32(n-2))))
	if et&64512 == 55296 {
		goto q
	}
	goto aR
aS:
	ad = (D - d) >> 1
	if ad < g {
		goto bD
	}
	ca = g
bE:
	cb = 0
	if cb <= ad {
		goto bF
	}
	L = cb
bG:
	if L < g {
		goto bH
	}
	cc = g
bI:
	cd = 0
	if cd <= L {
		goto bJ
	}
	ce = cd
bK:
	cf = ad
	aN = ce
	ae = g - L
	goto aT
bD:
	ca = ad
	goto bE
bF:
	L = ca
	goto bG
bH:
	cc = L
	goto bI
bJ:
	ce = cc
	goto bK
aU:
	ch = ae
	goto aV
aW:
	o = ch
	goto aX
h:
	G = O
	goto m
aY:
	E = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	if E == 0 {
		O = e
		goto h
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	aO = int32(*(*uint16)(unsafe.Add(a, _consts[34])))
	if aO|base.B2i32(E&63488 == 55296) == 0 {
		goto bL
	}
	if af&65535 == 0 {
		goto b
	}
	u = e
	cj = af
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = u + 2
	if cj&65535 != E {
		goto u
	}
	if aO != 0 {
		goto bN
	}
	aQ = aP
bO:
	if base.B2i32(E&64512 != 56320)|base.B2i32(e == u) == 0 {
		goto bP
	}
bQ:
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(aQ-2))))
	if ey&64512 != 55296 {
		k = u
		goto d
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if ez&64512 != 56320 {
		k = u
		goto d
	}
u:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if co != 0 {
		u = aP
		cj = co
		goto bM
	}
	goto b
bR:
	cp = e
	cq = af
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cq&65535 == 0 {
		goto b
	}
	aR = cp + 2
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if cr != E {
		cp = aR
		cq = cr
		goto bS
	}
	k = aR
	goto d
bL:
	if af&65535 != E {
		goto bR
	}
	O = e
	goto h
bN:
	ag = 2
	ck = aO
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(u+ag))))
	if cl == 0 {
		goto b
	}
	if cl != ck&65535 {
		goto u
	}
	cm = ag + 2
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+uint32(_consts[34]))))
	if cn != 0 {
		ag = cm
		ck = cn
		goto bT
	}
	aQ = u + cm
	goto bO
bP:
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(u-2))))
	if ex&64512 == 55296 {
		goto u
	}
	goto bQ
a0:
	if o < 0 {
		goto bU
	}
	if o == 0 {
		goto b
	}
	aj = e
	cJ = o << 1
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if i == eD {
		O = aj
		goto h
	}
	cK = 2
	cL = cJ - cK
	if cL != 0 {
		aj = aj + cK
		cJ = cL
		goto bV
	}
	goto b
bU:
	if i&63488 != 55296 {
		goto bW
	}
	cy = 0
	if e == cy {
		v = cy
		goto f
	}
	cz = 0
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if cA == cz {
		v = cz
		goto f
	}
	aU = e + 2
	if cA == i {
		goto bX
	}
	cD = 0
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if cE == cD {
		v = cD
		goto f
	}
	cF = cE
	aV = i & 56320
bY:
	F = e
	cG = cF
	ai = aU
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cG != i {
		goto C
	}
	if aV == 55296 {
		goto b0
	}
	if aV != 56320 {
		v = ai
		goto f
	}
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if eB&64512 == 55296 {
		goto C
	}
	v = ai
f:
	G = v
	goto m
j:
	v = N
	goto f
bW:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if ct == i {
		N = e
		goto j
	}
	cu = e
	cv = ct
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = 0
	if cv == cw {
		v = cw
		goto f
	}
	aT = cu + 2
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if cx != i {
		cu = aT
		cv = cx
		goto b1
	}
	N = aT
	goto j
bX:
	cB = 55296
	if i&56320 != cB {
		N = e
		goto j
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if cC&64512 == 56320 {
		cF = cC
		aV = cB
		goto bY
	}
	N = e
	goto j
b2:
	v = 0
	goto f
D:
	cI = 2
	if aW != 0 {
		F = F + cI
		cG = aW
		ai = ai + cI
		goto bZ
	}
	goto b2
b0:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(F+4))))
	if cH&64512 == 56320 {
		aW = cH
		goto D
	}
	N = F + 2
	goto j
C:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(F+4))))
	aW = eC
	goto D
a1:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if aX == 0 {
		goto b
	}
	cM = 2
	ak = e + cM
	if w != cM {
		goto b3
	}
	if aX == i {
		goto b4
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if cS != 0 {
		cU = cS
		goto E
	}
	goto b
b3:
	cN = e + w
	cO = aX
	A = e
	aY = ak
	aZ = cN
	a0 = cN - 2
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cO&65535 != i {
		goto v
	}
	al = 2
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(A+al))))
	if cP == 0 {
		goto b
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(al)+uint32(_consts[32]))))
	if cP != eE {
		goto v
	}
	cQ = al + 2
	if w != cQ {
		al = cQ
		goto b6
	}
	if base.B2i32(e == A)|base.B2i32(i&64512 != 56320) == 0 {
		goto b7
	}
b8:
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	if eG&64512 != 55296 {
		k = A
		goto d
	}
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	if eH&64512 != 56320 {
		k = A
		goto d
	}
v:
	am = 2
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	if cR != 0 {
		cO = cR
		A = A + am
		aY = aY + am
		aZ = aZ + am
		a0 = a0 + am
		goto b5
	}
	goto b
b7:
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(A-2))))
	if eF&64512 == 55296 {
		goto v
	}
	goto b8
E:
	cV = cU
	x = ak
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cV&65535 != i {
		goto F
	}
	if base.B2i32(i&64512 != 56320) == 0 {
		goto ca
	}
cb:
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if eJ&64512 != 55296 {
		goto cc
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(x+2))))
	if cW&64512 == 56320 {
		a1 = cW
		goto G
	}
	G = x
	goto m
cd:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if cT&64512 != 56320 {
		k = e
		goto d
	}
	cU = cT
	goto E
b4:
	if i&64512 == 55296 {
		goto cd
	}
	O = e
	goto h
G:
	if a1&65535 != 0 {
		cV = a1
		x = x + 2
		goto b9
	}
	goto b
F:
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(x+2))))
	a1 = eK
	goto G
ca:
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(x-2))))
	if eI&64512 == 55296 {
		goto F
	}
	goto cb
cc:
	G = x
	goto m
a3:
	an = 2
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(p+an))))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(an)+uint32(_consts[32]))))
	if eM != eN {
		goto r
	}
	cZ = an + 2
	if w != cZ {
		an = cZ
		goto ce
	}
	ao = a2
	goto a4
a5:
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(p-2))))
	if eO&64512 == 55296 {
		goto r
	}
	goto a6
a7:
	c0 = (G - d) >> 1
	goto a8
Q:
	c2 = ap + 2
	if c2 < g {
		goto cf
	}
	c3 = g
cg:
	if -2 <= ap {
		goto ch
	}
	aq = 0
ci:
	H = g - aq
	if y&17 == 0 {
		goto cj
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	c6 = l0 + aq<<1 + 22
cl:
	c7 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(c7)
	c8 = 0
	c9 = c8
	a6 = c7
	da = c6
	a7 = c8
cm:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c9
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a7
	if a6&2 != 0 {
		goto cn
	}
	db = a7
co:
	dc = base.I32_extend16_s(a6)
	if dc < 0 {
		goto cp
	}
	Q = dc >> 5
cq:
	dd = 0
	if dd < Q {
		goto cr
	}
	de = dd
cs:
	m.StepsLeft = b - 1
	eS = Fn8759(m, l2, l3, 0, db, Q>>31&Q, de)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if eT&4 == 0 {
		goto w
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	df = eU - 4
	eV = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = eV - 1
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	if dg != 0 {
		goto w
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dh = eW - 4
	if dh == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, dh)
	a = m.M
	b = m.StepsLeft
w:
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	di = eX
	goto R
cf:
	c3 = c2
	goto cg
ch:
	aq = c3
	goto ci
H:
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(a5)
	c9 = H
	a6 = a5
	da = a4
	a7 = a4
	goto cm
ct:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	a5 = 65512
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	a4 = c5 + aq<<1
	if H < 0 {
		c6 = a4
		goto cl
	}
	if 1023 < uint32(H) {
		goto ct
	}
	a5 = H<<5 | 8
	goto H
cj:
	if y&2 != 0 {
		goto cu
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c4 != 0 {
		c5 = c4
		goto I
	}
	goto ck
cu:
	c5 = l0 + 22
	goto I
cn:
	db = c + 22
	goto co
cp:
	Q = H
	goto cq
cr:
	de = Q
	goto cs
S:
	bh = dZ
	goto T
U:
	a9 = a8
	bi = dZ
	d0 = bh
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = bi * bi
	if a9&2 != 0 {
		goto cw
	}
	d2 = 1
cx:
	d3 = d2 * d0
	dj = a9 & 65535
	if 3 < uint32(dj) {
		a9 = int32(uint32(dj) >> 1)
		bi = d1
		d0 = d3
		goto cv
	}
	d4 = d3
	goto V
cw:
	d2 = d1
	goto cx
W:
	dt = c + 22
	goto X
Y:
	R = fb
	goto Z
aa:
	dw = R
	goto ab
ac:
	dA = eR
	goto ad
ae:
	at = fh
	goto af
J:
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(dH)
	dI = be
	dJ = I
	dK = be
	goto aj
cy:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	dH = 65512
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	be = dD + bd<<1
	dE = at - bd
	if P < dE {
		goto cz
	}
	I = dE
cA:
	if I < 0 {
		dF = be
		goto ai
	}
	if 1023 < uint32(I) {
		goto cy
	}
	dH = I<<5 | 8
	goto J
ag:
	if bc&2 != 0 {
		goto cB
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if dC != 0 {
		dD = dC
		goto K
	}
	goto ah
cB:
	dD = l0 + 22
	goto K
cz:
	I = P
	goto cA
ak:
	dM = c + 22
	goto al
am:
	S = fk
	goto an
ao:
	dP = S
	goto ap
aq:
	dU = fq
	goto ar
as:
	dW = fr
	goto at
av:
	fs = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bg < fs {
		goto cC
	}
	dX = 0
cD:
	ft = *(*int32)(unsafe.Add(a, uint32(au)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+24))
	m.StepsLeft = b - 1
	m.T0[fu].(func(*base.Module, int32, int64, int32, int32, int32, int32))(m, au, l1, l2, l3-dX, l4, l5)
	a = m.M
	b = m.StepsLeft
	goto aw
cC:
	dX = bf
	goto cD
ax:
	fv = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bg < fv {
		goto cE
	}
	dY = 0
cF:
	fw = *(*int32)(unsafe.Add(a, uint32(av)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+24))
	m.StepsLeft = b - 1
	m.T0[fx].(func(*base.Module, int32, int64, int32, int32, int32, int32))(m, av, l1, l2, l3-dY, l4, l5)
	a = m.M
	b = m.StepsLeft
	goto ay
cE:
	dY = bf
	goto cF
}
func Fn10595(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bs, c, e, aj, bt, i, bu, O, ak, al, am, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, d, bH, an, P, ao, ap, r, aq int32
	var ar, f, j, bI, k, y, bJ, z, bK, bL, u, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, h, bV, g, v, A, B, bW, as, bX, at, bY, au int32
	var bZ, av, aw, b0, b1, ax, b2, ay, b3, az, b4, b5, aA, b6, aB, b7 int32
	var aC, Q, aD, b8, w, aE, b9, ca, aF, cb, aG, cc, aH, cd, ce, aI int32
	var cf, R, p, cg, aJ, aK, aL, aM, aN, C, ch, ci, aO, aP, D, S int32
	var aQ, T, aR, cj, aS, E, U, ck, aT, aU, q, F, cl, cm, aV, cn int32
	var aW, co, aX, cp, cq, V, cr, aY, aZ, cs, a0, W, ct, X, a1, a2 int32
	var a3, cu, a4, a5, Y, Z, aa, a6, a7, a8, ab, a9, ac, ad, cv, ba int32
	var cw, s, ae, G, cx, cy, cz, cA, bb, bc, cB, H, bd, af, cC, ag int32
	var cD, be, l, cE, cF, bf, cG, bg, cH, bh, bi, cI, cJ, bj, cK, bk int32
	var cL, bl, n, cM, I, ah, cN, cO, bm, J, x, t, K, bn, L, cP int32
	var bo, ai, bp, N, bq, br, cQ, cR int32
	_ = cy
	o = 0
	bs = m.G0
	c = bs - 160
	m.G0 = c
	*(*int32)(unsafe.Add(a, _consts[35])) = 1364
	*(*int32)(unsafe.Add(a, _consts[36])) = 1363
	m.StepsLeft = b - 1
	e = Fn8848(m, o, o, 8575778, 2, l1)
	a = m.M
	b = m.StepsLeft
	aj = 8445920
	bt = m.G0
	i = bt - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aj
	if l1 == o {
		d = e
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bu {
		d = e
		goto c
	}
	if e == 0 {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(O&-268435456 != 536870912)&base.B2i32(O&-536870912 != 1073741824) == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	d = e
c:
	m.G0 = i + 16
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bH {
		goto d
	}
	if d == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+108))
	ao = P << 2
	if ao == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	ap = Fn1061(m, ao)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto E
	}
	r = ap
F:
	if P <= 0 {
		n = o
		goto e
	}
	aq = c + 98
	ar = 1
	f = o
	j = o
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(bI)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 25837860
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	y = c + 28
	bJ = m.G0
	z = bJ - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	if l1 == k {
		h = k
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bK {
		h = k
		goto a
	}
	if d == 0 {
		goto H
	}
	if j < 0 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if bL <= j {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+88))
	switch int32(uint32(u) >> 28) {
	case 0, 6:
		goto I
	case 1, 7, 14:
		goto J
	case 2, 4, 5:
		goto K
	case 3:
		goto L
	case 8, 9:
		goto M
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	h = k
a:
	m.G0 = z + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bV <= 0 {
		goto N
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if b9&4 == 0 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aF = ca - 4
	cb = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = cb - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aH = cc - 4
	if aH == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
f:
	cd = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(cd)
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
O:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ce {
		goto g
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+96)))
	if aI&1 != 0 {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+100))
	R = base.I32_extend16_s(aI)
	if R < 0 {
		goto P
	}
	p = R >> 5
Q:
	if p <= 0 {
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if R&2 != 0 {
		goto R
	}
	aJ = cg
S:
	aK = p>>31&p<<1 + aJ
	if aK == 25906352 {
		goto r
	}
	aL = 11
	if uint32(aL) <= uint32(p) {
		goto T
	}
	aM = p
U:
	aN = aM + 1
	C = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(C+aK))))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(C)+uint32(_consts[37]))))
	if ch != ci {
		goto q
	}
	aO = 1
	aP = aN - aO
	if aO < aP {
		aN = aP
		C = C + 2
		goto V
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25906352
	if p != 11 {
		goto s
	}
	l = f
b:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 25837860
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if cE&4 == 0 {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bf = cF - 4
	cG = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = cG - 1
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	if bg != 0 {
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bh = cH - 4
	if bh == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, bh)
	a = m.M
	b = m.StepsLeft
h:
	bi = j + 1
	if bi != P {
		f = l
		j = bi
		goto G
	}
	n = l
e:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cM {
		goto d
	}
	I = n << 2
	ah = 25542640
	if r == ah {
		goto W
	}
	if I == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	cO = Fn1064(m, r, I)
	a = m.M
	b = m.StepsLeft
	bm = cO
Y:
	J = r
	x = bm
	t = n
i:
	if x != 0 {
		goto Z
	}
	K = J
aa:
	switch l0 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	default:
	}
d:
	if d == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bn != 0 {
		goto ae
	}
af:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bp = 0
	if base.B2i32(ai == bp)|base.B2i32(ai == 25542640) == bp {
		goto ag
	}
ah:
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bq = 0
	if base.B2i32(N == 25542640)|base.B2i32(N == bq)|base.B2i32(N == d+20) == bq {
		goto ai
	}
aj:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = br
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = br
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(cQ != 19700503) != 0 {
		goto j
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if cR != 19641227 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = c + 160
	m.StepsLeft = b
	return
A:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = e
	goto c
B:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = i + 8
	m.StepsLeft = b - 1
	am = Fn8891(m, ak+20, O, i+4, al)
	a = m.M
	b = m.StepsLeft
	if am == -1 {
		goto ak
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bF = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	bG = Fn8846(m, ak, am, bD, -1, bE, bF, 0, e, l1)
	a = m.M
	b = m.StepsLeft
	d = bG
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	d = e
	goto c
ak:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aj
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if bv == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bw = Fn8856(m, e, al, i+12, l1)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bx {
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bB = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	bC = Fn8846(m, bw, by, bz, -1, bA, bB, 0, e, l1)
	a = m.M
	b = m.StepsLeft
	d = bC
	goto c
C:
	an = 25542640
	J = an
	x = an
	t = o
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 25837860
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if cI&4 == 0 {
		n = f
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bj = cJ - 4
	cK = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = cK - 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	if bk != 0 {
		n = f
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bl = cL - 4
	if bl == 25542640 {
		n = f
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, bl)
	a = m.M
	b = m.StepsLeft
	n = f
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto d
D:
	r = 25542640
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	h = k
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	h = k
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17
	h = k
	goto a
L:
	m.StepsLeft = b - 1
	bU = Fn8843(m, d, u, j, y, l1)
	a = m.M
	b = m.StepsLeft
	h = bU
	goto a
M:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	bS = Fn8894(m, bR+20, u, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bT = Fn8843(m, d, bS, j, y, l1)
	a = m.M
	b = m.StepsLeft
	h = bT
	goto a
K:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	bP = Fn8892(m, bO+20, u, j, z+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bQ = Fn8843(m, d, bP, j, y, l1)
	a = m.M
	b = m.StepsLeft
	h = bQ
	goto a
I:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	bN = Fn8876(m, bM+20, u, y)
	a = m.M
	b = m.StepsLeft
	h = bN
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = h
	g = c + 92
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if A&16 == 0 {
		goto al
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	goto O
al:
	B = *(*int32)(unsafe.Add(a, uint32(c+156)))
	if B == 0 {
		goto am
	}
	av = -1
	aw = base.B2i32(v == av)
	if aw&0|base.B2i32(v < av) == 0 {
		goto an
	}
ao:
	if A&4 == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ax = b1 - 4
	b2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	az = b3 - 4
	if az == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
l:
	b4 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(b4)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	goto k
am:
	if A&4 == 0 {
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	as = bW - 4
	bX = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bX - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if at != 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	au = bY - 4
	if au == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
m:
	bZ = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(bZ)
	goto k
u:
	if A&4 == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aA = b5 - 4
	b6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aC = b7 - 4
	if aC == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
n:
	if v == -1 {
		goto ap
	}
	w = v
aq:
	if w <= 1023 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	aE = 65512
as:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w + 1
	goto k
an:
	if aw|0 != 0 {
		goto u
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(B+v<<1))))
	if b0 == 0 {
		goto u
	}
	goto ao
ap:
	Q = 0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = Q + 2
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(B+Q))))
	if b8 != 0 {
		Q = aD
		goto at
	}
	w = (aD - 2) >> 1
	goto aq
ar:
	aE = w<<5 | 8
	goto as
s:
	if uint32(ar) < uint32(l0-ar) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25837860
	m.StepsLeft = b - 1
	D = Fn10816(m, c+92, l1)
	a = m.M
	b = m.StepsLeft
	S = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(D == S)|base.B2i32(S < aQ) == S {
		goto au
	}
	aT = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(aT)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	aU = aQ
	q = aT
av:
	if 0 < aU {
		goto aw
	}
	if q&1 != 0 {
		goto ax
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+96)))
	if aZ&1 != 0 {
		goto w
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a0 = base.I32_extend16_s(q)
	if a0 < 0 {
		goto ay
	}
	W = a0 >> 5
az:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+100))
	X = base.I32_extend16_s(aZ)
	if X < 0 {
		goto aA
	}
	a1 = X >> 5
aB:
	if W != a1 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if q&2 != 0 {
		goto aC
	}
	a3 = a2
aD:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if X&2 != 0 {
		goto aE
	}
	a4 = cu
aF:
	a5 = W << 1
	Y = 0
	if a5 == Y {
		ac = Y
		goto x
	}
	Z = a3
	aa = a4
	a6 = a5
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if a7 == a8 {
		goto aH
	}
	ac = a7 - a8
x:
	if q&4 == 0 {
		goto y
	}
	ad = a2 - 4
	cv = *(*int32)(unsafe.Add(a, uint32(ad)))
	ba = cv - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ba
	if ba != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
y:
	if ac != 0 {
		l = f
		goto b
	}
aI:
	if l0 != 2 {
		goto v
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cw <= 0 {
		goto aJ
	}
	bc = 0
aK:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cB {
		goto g
	}
	H = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(H)+uint32(_consts[38]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(H+bc))))
	if af == 0 {
		goto aM
	}
	if bd == af {
		H = H + 2
		goto aL
	}
aM:
	if bd == af {
		l = f
		goto b
	}
v:
	*(*int32)(unsafe.Add(a, uint32(r+f<<2))) = j
	l = f + 1
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25906352
	goto s
P:
	p = cf
	goto Q
R:
	aJ = aq
	goto S
T:
	aM = aL
	goto U
w:
	if q&4 == 0 {
		l = f
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ag = cC - 4
	cD = *(*int32)(unsafe.Add(a, uint32(ag)))
	be = cD - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = be
	if be != 0 {
		l = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	l = f
	goto b
au:
	T = 0
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = T + 2
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(T+D))))
	if cj != 0 {
		T = aR
		goto aN
	}
	aS = 1
	E = (aR - 2) >> (uint(aS) % 32)
	if E <= 1023 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	U = 65512
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E + aS
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	ck = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = ck
	q = U
	goto av
aO:
	U = E<<5 | 8
	goto aP
aw:
	F = c + 28
	*(*int32)(unsafe.Add(a, uint32(F))) = 25837860
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if cl&4 == 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aV = cm - 4
	cn = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cn - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	if aW != 0 {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aX = co - 4
	if aX == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
o:
	goto g
ax:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+96)))
	if q&4 == 0 {
		goto z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	V = cq - 4
	cr = *(*int32)(unsafe.Add(a, uint32(V)))
	aY = cr - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = aY
	if aY != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
z:
	if cp&1 != 0 {
		goto aI
	}
	l = f
	goto b
ay:
	W = cs
	goto az
aA:
	a1 = ct
	goto aB
aC:
	a3 = c + 34
	goto aD
aE:
	a4 = aq
	goto aF
aH:
	ab = 1
	a9 = a6 - ab
	if a9 != 0 {
		Z = Z + ab
		aa = aa + ab
		a6 = a9
		goto aG
	}
	ac = Y
	goto x
aJ:
	s = 0
	m.StepsLeft = b - 1
	ae = Fn8848(m, s, s, 8575778, 2, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	G = Fn8855(m, ae, 8445920, s, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cx = Fn10597(m, G, c+92, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cy = Fn8855(m, ae, 8441290, G, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cz = Fn8847(m, G, cx, s, l1)
	a = m.M
	b = m.StepsLeft
	cA = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn8838(m, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8838(m, ae)
	a = m.M
	b = m.StepsLeft
	if cA <= s {
		goto aQ
	}
	bb = s
aR:
	bc = bb
	goto aK
aQ:
	bb = cz
	goto aR
W:
	if I != 0 {
		m.StepsLeft = b - 1
		cN = Fn1061(m, I)
		a = m.M
		b = m.StepsLeft
		J = ah
		x = cN
		t = n
		goto i
	}
	J = ah
	x = 25542640
	t = n
	goto i
X:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	bm = 25542640
	goto Y
Z:
	K = x
	goto aa
ad:
	*(*int32)(unsafe.Add(a, _consts[39])) = t
	*(*int32)(unsafe.Add(a, _consts[40])) = K
	goto d
ac:
	*(*int32)(unsafe.Add(a, _consts[41])) = t
	*(*int32)(unsafe.Add(a, _consts[42])) = K
	goto d
ab:
	*(*int32)(unsafe.Add(a, _consts[43])) = t
	*(*int32)(unsafe.Add(a, _consts[44])) = K
	goto d
ae:
	L = bn
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(L)+64))
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = cP - 1
	bo = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if bo != 0 {
		L = bo
		goto aS
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto aj
}
func Fn10804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ap, bO, b, h, bP, k, i, bQ, aq, ar, as, at, au, l, av, bR int32
	var aw, e, d, j, f, bS, bT, bU, bV, bW, bX, bY, bZ, ax, b0, b1 int32
	var n, o, p, ay, az, aA, q, aB, r, b2, aC, b3, b4, s, t, u int32
	var aD, aE, aF, v, aG, w, b5, b6, b7, x, y, z, aH, aI, aJ, A int32
	var aK, B, b8, b9, ca, C, D, E, aL, aM, aN, F, aO, G, cb, aP int32
	var aQ, H, cc, aR, I, cd, aS, ce, cf, J, aT, cg, aU, aV, K, ch int32
	var aW, L, ci, aX, cj, ck, N, aY, cl, aZ, a0, O, cm, a1, P, cn int32
	var a2, co, cp, Q, a3, cq, a4, a5, R, cr, a6, S, cs, a7, ct, cu int32
	var T, a8, cv, a9, ba, U, cw, bb, V, cx, bc, cy, cz, W, bd, cA int32
	var be, bf, X, cB, bg, Y, cC, bh, cD, cE, Z, bi, cF, bj, bk, aa int32
	var cG, bl, ab, cH, bm, cI, cJ, ac, bn, cK, bo, bp, ad, cL, bq, ae int32
	var cM, br, cN, cO, af, bs, cP, bt, bu, ag, cQ, bv, ah, cR, bw, cS int32
	var cT, ai, bx, cU, by, bz, aj, cV, bA, ak, cW, bB, cX, cY, al, bC int32
	var cZ, bD, bE, am, c0, bF, an, c1, bG, c2, c3, ao, bH, c4, c5, g int32
	var bI, bJ, c6 int32
	var bK, c7, c8, c9, bL int64
	var da, db, dc, dd, bM, de, df, dg, dh, bN, di, dj float64
	ap = 0
	bO = m.G0
	b = bO - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h <= ap {
		goto u
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = ap
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(k+i))))
	if bQ != 94 {
		goto w
	}
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(as)
	at = 8637602
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	au = i + 1
	if au < h {
		goto x
	}
	l = h
y:
	av = h - l
	m.StepsLeft = c - 1
	da = Fn10893(m, b, k+l, av, b+40)
	a = m.M
	c = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if av != bR {
		goto z
	}
A:
	if i < h {
		goto B
	}
	aw = h
C:
	e = k
	d = base.I32_trunc_sat_f64_s(da)
	j = aw
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	f = j - 1
	switch base.I32_rotl(f, int32(31)) {
	case 0:
		goto D
	default:
	case 3:
		goto E
	case 4:
		goto F
	case 6:
		goto G
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(b))) = 8496208
	aP = b + 40
	aQ = 0
	H = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if H != cc {
		J = aQ
		goto d
	}
	if H == 0 {
		goto H
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aP)))
	I = H - 1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aR+I))))
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aS+I))))
	if cd != ce {
		J = aQ
		goto d
	}
	m.StepsLeft = c - 1
	cf = Fn1011(m, aR, aS, I)
	a = m.M
	c = m.StepsLeft
	J = base.B2i32(cf == 0)
d:
	aT = J
I:
	if aT != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 18
	*(*int32)(unsafe.Add(a, uint32(b))) = 8434638
	aU = b + 40
	aV = 0
	K = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if K != ch {
		N = aV
		goto e
	}
	if K == 0 {
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aU)))
	L = K - 1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aW+L))))
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aX+L))))
	if ci != cj {
		N = aV
		goto e
	}
	m.StepsLeft = c - 1
	ck = Fn1011(m, aW, aX, L)
	a = m.M
	c = m.StepsLeft
	N = base.B2i32(ck == 0)
e:
	aY = N
L:
	if aY != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 8512729
	aZ = b + 40
	a0 = 0
	O = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O != cm {
		Q = a0
		goto f
	}
	if O == 0 {
		goto N
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	P = O - 1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a1+P))))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a2+P))))
	if cn != co {
		Q = a0
		goto f
	}
	m.StepsLeft = c - 1
	cp = Fn1011(m, a1, a2, P)
	a = m.M
	c = m.StepsLeft
	Q = base.B2i32(cp == 0)
f:
	a3 = Q
O:
	if a3 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 8542830
	a4 = b + 40
	a5 = 0
	R = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if R != cr {
		T = a5
		goto g
	}
	if R == 0 {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	S = R - 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a6+S))))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(a7+S))))
	if cs != ct {
		T = a5
		goto g
	}
	m.StepsLeft = c - 1
	cu = Fn1011(m, a6, a7, S)
	a = m.M
	c = m.StepsLeft
	T = base.B2i32(cu == 0)
g:
	a8 = T
R:
	if a8 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = 8558708
	a9 = b + 40
	ba = 0
	U = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U != cw {
		W = ba
		goto h
	}
	if U == 0 {
		goto T
	}
	bb = *(*int32)(unsafe.Add(a, uint32(a9)))
	V = U - 1
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bb+V))))
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(bc+V))))
	if cx != cy {
		W = ba
		goto h
	}
	m.StepsLeft = c - 1
	cz = Fn1011(m, bb, bc, V)
	a = m.M
	c = m.StepsLeft
	W = base.B2i32(cz == 0)
h:
	bd = W
U:
	if bd != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(b))) = 8464577
	be = b + 40
	bf = 0
	X = *(*int32)(unsafe.Add(a, uint32(be)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if X != cB {
		Z = bf
		goto i
	}
	if X == 0 {
		goto W
	}
	bg = *(*int32)(unsafe.Add(a, uint32(be)))
	Y = X - 1
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(bg+Y))))
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bh+Y))))
	if cC != cD {
		Z = bf
		goto i
	}
	m.StepsLeft = c - 1
	cE = Fn1011(m, bg, bh, Y)
	a = m.M
	c = m.StepsLeft
	Z = base.B2i32(cE == 0)
i:
	bi = Z
X:
	if bi != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 32
	*(*int32)(unsafe.Add(a, uint32(b))) = 8522651
	bj = b + 40
	bk = 0
	aa = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aa != cG {
		ac = bk
		goto j
	}
	if aa == 0 {
		goto Z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bj)))
	ab = aa - 1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bl+ab))))
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bm+ab))))
	if cH != cI {
		ac = bk
		goto j
	}
	m.StepsLeft = c - 1
	cJ = Fn1011(m, bl, bm, ab)
	a = m.M
	c = m.StepsLeft
	ac = base.B2i32(cJ == 0)
j:
	bn = ac
aa:
	if bn != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(b))) = 8576610
	bo = b + 40
	bp = 0
	ad = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ad != cL {
		af = bp
		goto k
	}
	if ad == 0 {
		goto ac
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bo)))
	ae = ad - 1
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bq+ae))))
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(br+ae))))
	if cM != cN {
		af = bp
		goto k
	}
	m.StepsLeft = c - 1
	cO = Fn1011(m, bq, br, ae)
	a = m.M
	c = m.StepsLeft
	af = base.B2i32(cO == 0)
k:
	bs = af
ad:
	if bs != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(b))) = 8576976
	bt = b + 40
	bu = 0
	ag = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ag != cQ {
		ai = bu
		goto l
	}
	if ag == 0 {
		goto af
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bt)))
	ah = ag - 1
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bv+ah))))
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(bw+ah))))
	if cR != cS {
		ai = bu
		goto l
	}
	m.StepsLeft = c - 1
	cT = Fn1011(m, bv, bw, ah)
	a = m.M
	c = m.StepsLeft
	ai = base.B2i32(cT == 0)
l:
	bx = ai
ag:
	if bx != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(b))) = 8478642
	by = b + 40
	bz = 0
	aj = *(*int32)(unsafe.Add(a, uint32(by)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aj != cV {
		al = bz
		goto m
	}
	if aj == 0 {
		goto ai
	}
	bA = *(*int32)(unsafe.Add(a, uint32(by)))
	ak = aj - 1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(bA+ak))))
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(bB+ak))))
	if cW != cX {
		al = bz
		goto m
	}
	m.StepsLeft = c - 1
	cY = Fn1011(m, bA, bB, ak)
	a = m.M
	c = m.StepsLeft
	al = base.B2i32(cY == 0)
m:
	bC = al
aj:
	if bC != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = 8542787
	bD = b + 40
	bE = 0
	am = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if am != c0 {
		ao = bE
		goto n
	}
	if am == 0 {
		goto al
	}
	bF = *(*int32)(unsafe.Add(a, uint32(bD)))
	an = am - 1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bF+an))))
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bG+an))))
	if c1 != c2 {
		ao = bE
		goto n
	}
	m.StepsLeft = c - 1
	c3 = Fn1011(m, bF, bG, an)
	a = m.M
	c = m.StepsLeft
	ao = base.B2i32(c3 == 0)
n:
	bH = ao
am:
	if bH != 0 {
		goto an
	}
	c5 = m.G0
	g = c5 - 48
	m.G0 = g
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bL
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bI
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bL
	*(*uint16)(unsafe.Add(a, uint32(g)+40)) = uint16(bI)
	bJ = 8637602
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bJ
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bJ
	m.StepsLeft = c - 1
	dh = Fn10893(m, g+8, e, j, g+4)
	a = m.M
	c = m.StepsLeft
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if j != c6 {
		goto ao
	}
ap:
	m.G0 = g + 48
	m.StepsLeft = c - 1
	bN = Fn1579(m, dh, base.F64_convert_i32_s(d))
	a = m.M
	c = m.StepsLeft
	if l2 == -1 {
		goto aq
	}
	dj = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(bN, dj)
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return
u:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = bP
	d = 1
	j = h
	goto c
w:
	aq = 1
	ar = i + aq
	if h != ar {
		i = ar
		goto v
	}
	e = k
	d = aq
	j = h
	goto c
x:
	l = au
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	goto A
B:
	aw = i
	goto C
o:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[45]))))
	if b9 != ca {
		goto b
	}
	C = 0
	if f == C {
		G = C
		goto p
	}
	D = e
	E = 8395343
	aL = f
ar:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aM == aN {
		goto as
	}
	G = aM - aN
p:
	if G != 0 {
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cb + l2*d
	goto a
D:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[46]))))
	if b6 != b7 {
		goto b
	}
	x = 0
	if f == x {
		B = x
		goto q
	}
	y = e
	z = 8560933
	aH = f
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aI == aJ {
		goto au
	}
	B = aI - aJ
q:
	if B != 0 {
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b8 + l2*d
	goto a
G:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))))
	if b3 != b4 {
		goto b
	}
	s = 0
	if f == s {
		w = s
		goto r
	}
	t = e
	u = 8576596
	aD = f
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aE == aF {
		goto aw
	}
	w = aE - aF
r:
	if w != 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b5 + l2*d
	goto a
F:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch bW - 50 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
s:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))))
	if b0 != b1 {
		goto b
	}
	n = 0
	if f == n {
		r = n
		goto t
	}
	o = e
	p = 8576620
	ay = f
az:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if az == aA {
		goto aA
	}
	r = az - aA
t:
	if r != 0 {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aC = l2 * d
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b2 + aC*3
	dd = *(*float64)(unsafe.Add(a, uint32(l0)))
	bM = base.F64_convert_i32_s(aC)
	m.StepsLeft = c - 1
	de = Fn1579(m, float64(231), bM)
	a = m.M
	c = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(dd, de)
	df = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = c - 1
	dg = Fn1579(m, float64(1728), bM)
	a = m.M
	c = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_mul(df, dg)
	goto a
E:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if bS != 109 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(e+4))))
	if bT^1952412774|(bU^24431) != 0 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bV + l2*d
	goto a
ay:
	c8 = *(*int64)(unsafe.Add(a, uint32(e)))
	if c8 == 7881140418525754470 {
		goto aB
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(e)))
	if c9 != 7881140418525752937 {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ax = l2 * d
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bZ + ax*3
	db = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = c - 1
	dc = Fn1579(m, float64(1728), base.F64_convert_i32_s(ax))
	a = m.M
	c = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_mul(db, dc)
	goto a
ax:
	c7 = *(*int64)(unsafe.Add(a, uint32(e)))
	if c7 != 7881140418525688934 {
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bX + l2*d<<1
	goto a
aB:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bY + l2*d*3
	goto a
aA:
	q = 1
	aB = ay - q
	if aB != 0 {
		o = o + q
		p = p + q
		ay = aB
		goto az
	}
	r = n
	goto t
aw:
	v = 1
	aG = aD - v
	if aG != 0 {
		t = t + v
		u = u + v
		aD = aG
		goto av
	}
	w = s
	goto r
au:
	A = 1
	aK = aH - A
	if aK != 0 {
		y = y + A
		z = z + A
		aH = aK
		goto at
	}
	B = x
	goto q
as:
	F = 1
	aO = aL - F
	if aO != 0 {
		D = D + F
		E = E + F
		aL = aO
		goto ar
	}
	G = C
	goto p
H:
	aT = 1
	goto I
J:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cg + l2*d
	goto a
K:
	aY = 1
	goto L
M:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cl + l2*d
	goto a
N:
	a3 = 1
	goto O
P:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cq + l2*d
	goto a
Q:
	a8 = 1
	goto R
S:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cv + l2*d
	goto a
T:
	bd = 1
	goto U
V:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = cA + l2*d
	goto a
W:
	bi = 1
	goto X
Y:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cF + l2*d
	goto a
Z:
	bn = 1
	goto aa
ab:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cK + l2*d
	goto a
ac:
	bs = 1
	goto ad
ae:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cP + l2*d
	goto a
af:
	bx = 1
	goto ag
ah:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = cU + l2*d
	goto a
ai:
	bC = 1
	goto aj
ak:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = cZ + l2*d
	goto a
al:
	bH = 1
	goto am
an:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c4 + l2*d
	goto a
ao:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	goto ap
aq:
	di = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_mul(bN, di)
	goto a
}
func Fn10866(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var p, q, O, P, Q, r, e, s, t, b, u, R, S, f, k, T int32
	var a5, a6, U, V, l, W, v, w, X, Y, a7, Z, a8, a9, aa, ab int32
	var ac, ad, x, ae, n, c, af, ag, y, z, ah, ai, ba, aj, bb, bc int32
	var ak, al, A, am, o, an, ao, ap, B, C, aq, ar, bd, as, be, bf int32
	var at, au, D, g, E, av, aw, ax, bg, ay, bh, bi, az, bj, bk, aA int32
	var F, G, aB, aC, bl, aD, bm, bn, aE, aF, H, h, I, aG, aH, aI int32
	var bo, aJ, bp, bq, aK, br, bs, aL, J, K, aM, aN, bt, aO, bu, bv int32
	var aP, aQ, L, i, N, aR, aS, aT, bw, aU, bx, by, aV, bz, bA, j int32
	var aW, bB, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	_ = bB
	p = 0
	if p <= l2 {
		q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
		if q != 0 {
			O = 4
		} else {
			O = 3
		}
		if q != 0 {
			P = 7
		} else {
			P = 138
		}
		Q = l0 + 2684
		r = P
		e = p
		s = -1
		t = O
		b = q
		u = p
		for {
			d--
			if d < 0 {
				d = base.StepsOut(m, d)
			}
			R = 1
			S = u + R
			f = int32(*(*uint16)(unsafe.Add(a, uint32(l1+S<<2)+2)))
			k = e + R
			if base.B2i32(b != f)|base.B2i32(r <= k) == 0 {
				a1 = r
				a2 = k
				a3 = s
				a4 = t
			} else {
				if k < t {
					T = Q + b<<2
					a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))))
					a6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50])))
					U = k
					V = a5
					l = a6
					for {
						d--
						if d < 0 {
							d = base.StepsOut(m, d)
						}
						W = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
						v = int32(int64(V) | int64(W<<(uint(l)%32)))
						*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(v)
						w = int32(*(*uint16)(unsafe.Add(a, uint32(T)+2)))
						if 16-w < l {
							X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							Y = 1
							*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X + Y
							a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							*(*uint8)(unsafe.Add(a, uint32(X+a7))) = uint8(v)
							Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Z + Y
							a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))))
							*(*uint8)(unsafe.Add(a, uint32(Z+a8))) = uint8(a9)
							aa = 16
							ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50])))
							ac = int32(uint32(W) >> (uint(aa-ab) % 32))
							*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(ac)
							ad = ac
							x = ab + w - aa
						} else {
							ad = v
							x = l + w
						}
						*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = x
						ae = U - 1
						if ae != 0 {
							U = ae
							V = ad
							l = x
							continue
						}
						break
						break
					}
				} else {
					n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))))
					c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50])))
					if b != 0 {
						if s == b {
							o = c
							an = k
							ao = n
						} else {
							af = Q + b<<2
							ag = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
							y = int32(int64(n) | int64(ag<<(uint(c)%32)))
							*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(y)
							z = int32(*(*uint16)(unsafe.Add(a, uint32(af)+2)))
							if 16-z < c {
								ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								ai = 1
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah + ai
								ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								*(*uint8)(unsafe.Add(a, uint32(ah+ba))) = uint8(y)
								aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aj + ai
								bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))))
								*(*uint8)(unsafe.Add(a, uint32(aj+bb))) = uint8(bc)
								ak = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50])))
								al = 16
								A = z + ak - al
								am = int32(uint32(ag) >> (uint(al-ak) % 32))
							} else {
								A = c + z
								am = y
							}
							*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = A
							o = A
							an = e
							ao = am
						}
						ap = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
						B = int32(int64(ao) | int64(ap<<(uint(o)%32)))
						C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
						if 16-C < o {
							*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(B)
							aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							ar = 1
							*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq + ar
							bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							*(*uint8)(unsafe.Add(a, uint32(aq+bd))) = uint8(B)
							as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + ar
							be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))))
							*(*uint8)(unsafe.Add(a, uint32(as+be))) = uint8(bf)
							at = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50])))
							au = 16
							D = int32(uint32(ap) >> (uint(au-at) % 32))
							g = C + at - au
						} else {
							D = B
							g = o + C
						}
						*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = g
						E = an + 65533
						if 15 <= g {
							av = int32(int64(D) | int64(E<<(uint(g)%32)))
							*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(av)
							aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							ax = 1
							*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw + ax
							bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							*(*uint8)(unsafe.Add(a, uint32(aw+bg))) = uint8(av)
							ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ay + ax
							bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))))
							*(*uint8)(unsafe.Add(a, uint32(ay+bh))) = uint8(bi)
							az = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50])))
							bj = int32(uint32(E&65535) >> (uint(16-az) % 32))
							*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(bj)
							j = az - 14
						} else {
							bk = int32(int64(D) | int64(E<<(uint(g)%32)))
							*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(bk)
							j = g + 2
						}
					} else {
						if e <= 9 {
							aA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
							F = int32(int64(n) | int64(aA<<(uint(c)%32)))
							G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
							if 16-G < c {
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(F)
								aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								aC = 1
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aB + aC
								bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								*(*uint8)(unsafe.Add(a, uint32(aB+bl))) = uint8(F)
								aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aD + aC
								bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))))
								*(*uint8)(unsafe.Add(a, uint32(aD+bm))) = uint8(bn)
								aE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50])))
								aF = 16
								H = int32(uint32(aA) >> (uint(aF-aE) % 32))
								h = G + aE - aF
							} else {
								H = F
								h = c + G
							}
							*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = h
							I = e + 65534
							if 14 <= h {
								aG = int32(int64(H) | int64(I<<(uint(h)%32)))
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(aG)
								aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								aI = 1
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH + aI
								bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								*(*uint8)(unsafe.Add(a, uint32(aH+bo))) = uint8(aG)
								aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aJ + aI
								bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))))
								*(*uint8)(unsafe.Add(a, uint32(aJ+bp))) = uint8(bq)
								aK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50])))
								br = int32(uint32(I&65535) >> (uint(16-aK) % 32))
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(br)
								j = aK - 13
							} else {
								bs = int32(int64(H) | int64(I<<(uint(h)%32)))
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(bs)
								j = h + 3
							}
						} else {
							aL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
							J = int32(int64(n) | int64(aL<<(uint(c)%32)))
							K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
							if 16-K < c {
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(J)
								aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								aN = 1
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aM + aN
								bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								*(*uint8)(unsafe.Add(a, uint32(aM+bt))) = uint8(J)
								aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aO + aN
								bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))))
								*(*uint8)(unsafe.Add(a, uint32(aO+bu))) = uint8(bv)
								aP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50])))
								aQ = 16
								L = int32(uint32(aL) >> (uint(aQ-aP) % 32))
								i = K + aP - aQ
							} else {
								L = J
								i = c + K
							}
							*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = i
							N = e + 65526
							if 10 <= i {
								aR = int32(int64(L) | int64(N<<(uint(i)%32)))
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(aR)
								aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								aT = 1
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aS + aT
								bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								*(*uint8)(unsafe.Add(a, uint32(aS+bw))) = uint8(aR)
								aU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aU + aT
								bx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))))
								*(*uint8)(unsafe.Add(a, uint32(aU+bx))) = uint8(by)
								aV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50])))
								bz = int32(uint32(N&65535) >> (uint(16-aV) % 32))
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(bz)
								j = aV - 9
							} else {
								bA = int32(int64(L) | int64(N<<(uint(i)%32)))
								*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(bA)
								j = i + 7
							}
						}
					}
					*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = j
				}
				aW = 0
				if f == aW {
					aZ = 138
					a0 = 3
				} else {
					bB = base.B2i32(b == f)
					if b == f {
						aX = 6
					} else {
						aX = 7
					}
					if b == f {
						aY = 3
					} else {
						aY = 4
					}
					aZ = aX
					a0 = aY
				}
				a1 = aZ
				a2 = aW
				a3 = b
				a4 = a0
			}
			if l2 != u {
				r = a1
				e = a2
				s = a3
				t = a4
				b = f
				u = S
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = d
	return
}
